package p21

import (
	base "github.com/syumai/go-php/internal/internal/wasm2go/base"
	_ "github.com/syumai/go-php/internal/internal/wasm2go/p20"
	"unsafe"
)

func Fn43(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, k, f, e, l, n, o, p, g, c, q, r, s, t, d, h int32
	var i int32
	var u int64
	_, _ = l, q
	j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	switch j {
	case 0:
		goto b
	case 1:
		goto c
	case 2:
		goto d
	default:
	case 5:
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = t
a:
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	h = d
f:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(h) <= uint32(i) {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = i
g:
	m.StepsLeft = b
	return
e:
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = s + 4
	goto a
d:
	p = m.G0
	g = 16
	c = p - g
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	m.StepsLeft = b - 1
	q = Fn48(m, l0, c+8)
	a = m.M
	b = m.StepsLeft
	u = *(*int64)(unsafe.Add(a, uint32(c)+8))
	m.G0 = c + g
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = r + base.I32_wrap_i64(u)
	goto a
c:
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = o + 8
	goto a
b:
	k = m.G0
	f = 16
	e = k - f
	m.G0 = e
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 0
	m.StepsLeft = b - 1
	l = Fn48(m, l0, e+8)
	a = m.M
	b = m.StepsLeft
	m.G0 = e + f
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = n
	goto f
}
func Fn237(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ae, af, a5, a6, a7, a8, a9, ba, ag, bb, bc, bd, be, bf, bg, bh int32
	var bi, bj, bk, bl, bm, bn, bo, bp, bq, ah, br, bs, bt, bu, bv, bw int32
	var bx, by, bz, ai, bA, bB, bC, bD, aj, bE, bF, ak, bG, bH, bI, bJ int32
	var al, bK, bL, am, bM, bN, bO, bP, an, bQ, bR, bS, n, bT, ao, ap int32
	var bU, aq, bV, i, bW, u, bX, bY, bZ, ar, y, z, f, c, r, as int32
	var j, b0, b1, b2, b3, b4, b5, b6, b7, o, b8, at, A, b9, au, B int32
	var ca, av, C, cb, aw, D, cc, ax, E, cd, ay, az, ce, F, aA, cf int32
	var aB, aC, v, cg, G, ch, ci, H, cj, aD, aE, aF, I, J, g, d int32
	var s, aG, k, ck, cl, cm, cn, co, cp, cq, cr, p, cs, aH, K, ct int32
	var aI, L, cu, aJ, N, cv, aK, O, cw, aL, P, cx, aM, aN, cy, Q int32
	var aO, cz, aP, aQ, w, cA, R, cB, cC, S, cD, aR, T, aS, U, V int32
	var h, e, t, aT, l, cE, cF, cG, cH, cI, cJ, cK, cL, q, cM, aU int32
	var W, cN, aV, X, cO, aW, Y, cP, aX, Z, cQ, aY, aa, cR, aZ, a0 int32
	var cS, ab, a1, cT, a2, a3, x, cU, ac, cV, cW, ad, cX, a4 int32
	var cY, cZ, c0 int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = a5, a7, a9, bb, bd, bf, bh, bj, bl, bn, bp, bs, bu, bw, by, bA
	_, _, _, _, _, _, _ = bC, bE, bG, bI, bK, bM, bO
	ae = 0
	af = 1
	m.StepsLeft = b - 1
	a5 = Fn238(m, 8524373, 7, af, af, ae)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	a7 = Fn238(m, 8530093, 9, 2, 1, 0)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	a9 = Fn238(m, 8531202, 7, 4, 1, 0)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	ag = 8
	m.StepsLeft = b - 1
	bb = Fn238(m, 8532377, ag, ag, 1, 0)
	a = m.M
	b = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	bd = Fn238(m, 8524332, 12, 16, 1, 0)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	bf = Fn238(m, 8530070, 14, 32, 1, 0)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	bh = Fn238(m, 8524345, 15, 64, 1, 0)
	a = m.M
	b = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	bj = Fn238(m, 8530085, 17, 128, 1, 0)
	a = m.M
	b = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	bl = Fn238(m, 8524236, 12, 256, 1, 0)
	a = m.M
	b = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	bn = Fn238(m, 8530043, 14, 512, 1, 0)
	a = m.M
	b = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	bp = Fn238(m, 8532352, 13, 1024, 1, 0)
	a = m.M
	b = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ah = Fn238(m, 8521799, 8, 2048, 5, 0)
	a = m.M
	b = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	bs = Fn238(m, 8524361, 19, 4096, 1, 0)
	a = m.M
	b = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	bu = Fn238(m, 8533195, 12, 8192, 1, 0)
	a = m.M
	b = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	bw = Fn238(m, 8533177, 17, 16384, 1, 0)
	a = m.M
	b = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	by = Fn238(m, 8528137, 5, 30719, 1, 0)
	a = m.M
	b = m.StepsLeft
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	ai = 1
	m.StepsLeft = b - 1
	bA = Fn238(m, 8521903, 30, ai, ai, 0)
	a = m.M
	b = m.StepsLeft
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	bC = Fn238(m, 8522726, 27, 2, 1, 0)
	a = m.M
	b = m.StepsLeft
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	aj = 0
	m.StepsLeft = b - 1
	bE = Fn239(m, 8532252, 16, aj, 1, aj)
	a = m.M
	b = m.StepsLeft
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	ak = 0
	m.StepsLeft = b - 1
	bG = Fn239(m, 8532855, 16, ak, 1, ak)
	a = m.M
	b = m.StepsLeft
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	bI = Fn240(m, 8532751, 12, 8528163, 1, 0)
	a = m.M
	b = m.StepsLeft
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	al = 1
	m.StepsLeft = b - 1
	bK = Fn239(m, 8530932, 4, al, al, 0)
	a = m.M
	b = m.StepsLeft
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	am = 0
	m.StepsLeft = b - 1
	bM = Fn239(m, 8531266, 5, am, 1, am)
	a = m.M
	b = m.StepsLeft
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	bO = Fn241(m, 8528024, 4, 1, 0)
	a = m.M
	b = m.StepsLeft
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	an = 0
	bQ = *(*int32)(unsafe.Add(a, _consts[0]))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)+312))
	bS = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	m.StepsLeft = b - 1
	n = Fn222(m, ah+24, bR, 2, base.B2i32(bS&-256 != 2147483392), an, an)
	a = m.M
	b = m.StepsLeft
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, _consts[0]))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+344))
	*(*int32)(unsafe.Add(a, uint32(n)+40)) = ap
	bU = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	if bU&64 != 0 {
		goto z
	}
	aq = 262
A:
	*(*int32)(unsafe.Add(a, uint32(n)+48)) = aq
	bV = *(*int32)(unsafe.Add(a, uint32(ao)+316))
	*(*int32)(unsafe.Add(a, uint32(n)+32)) = bV
	m.StepsLeft = b - 1
	i = Fn5420(m, 48)
	a = m.M
	b = m.StepsLeft
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 115964116992
	*(*int64)(unsafe.Add(a, uint32(i))) = 644245094401
	u = 0
	*(*uint8)(unsafe.Add(a, uint32(i)+43)) = uint8(u)
	cY = *(*int64)(unsafe.Add(a, _consts[1]))
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = cY
	cZ = *(*int64)(unsafe.Add(a, _consts[2]))
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = cZ
	c0 = *(*int64)(unsafe.Add(a, _consts[3]))
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = c0
	bX = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(i)+39)) = bX
	*(*int32)(unsafe.Add(a, uint32(n)+64)) = i
	*(*int32)(unsafe.Add(a, uint32(n)+72)) = 262
	bY = *(*int32)(unsafe.Add(a, _consts[0]))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)+108))
	*(*int32)(unsafe.Add(a, uint32(n)+56)) = bZ
	ar = *(*int32)(unsafe.Add(a, _consts[5]))
	y = 8530932
	z = 4
	f = 5381
	c = u
	r = u
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	as = z + r
	if uint32(as) < 8 {
		goto C
	}
	j = 33
	b0 = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[6]))))
	b1 = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[7]))))
	b2 = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[8]))))
	b3 = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[9]))))
	b4 = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[10]))))
	b5 = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[11]))))
	b6 = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[12]))))
	b7 = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[13]))))
	f = (((((((f*j+b0)*j+b1)*j+b2)*j+b3)*j+b4)*j+b5)*j+b6)*j + b7
	c = c + 8
	r = r + -8
	goto B
a:
	m.StepsLeft = b
	return
z:
	aq = 6
	goto A
e:
	aE = 0
	*(*int32)(unsafe.Add(a, _consts[14])) = aD
	aF = *(*int32)(unsafe.Add(a, _consts[5]))
	I = 8531266
	J = 5
	g = 5381
	d = aE
	s = aE
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aG = J + s
	if uint32(aG) < 8 {
		goto E
	}
	k = 33
	ck = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[15]))))
	cl = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[16]))))
	cm = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[17]))))
	cn = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[18]))))
	co = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[19]))))
	cp = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[20]))))
	cq = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[21]))))
	cr = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[22]))))
	g = (((((((g*k+ck)*k+cl)*k+cm)*k+cn)*k+co)*k+cp)*k+cq)*k + cr
	d = d + 8
	s = s + -8
	goto D
F:
	if H == 0 {
		aD = u
		goto e
	}
	cj = *(*int32)(unsafe.Add(a, uint32(H)))
	aD = cj
	goto e
C:
	o = y - r
	switch as {
	default:
		F = f
	case 1:
		goto G
	case 2:
		ax = f
		E = o
		goto f
	case 3:
		goto H
	case 4:
		av = f
		C = o
		goto g
	case 5:
		goto I
	case 6:
		at = f
		A = o
		goto h
	case 7:
		goto J
	}
K:
	aA = *(*int32)(unsafe.Add(a, uint32(ar)+16))
	cf = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	aB = aA + (cf|F)<<2
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	if aC != -1 {
		goto M
	}
	H = 0
N:
	goto F
i:
	ce = int32(*(*int8)(unsafe.Add(a, uint32(az))))
	F = ay*33 + ce
	goto K
f:
	cd = int32(*(*int8)(unsafe.Add(a, uint32(E))))
	ay = ax*33 + cd
	az = E + 1
	goto i
j:
	cc = int32(*(*int8)(unsafe.Add(a, uint32(D))))
	ax = aw*33 + cc
	E = D + 1
	goto f
g:
	cb = int32(*(*int8)(unsafe.Add(a, uint32(C))))
	aw = av*33 + cb
	D = C + 1
	goto j
k:
	ca = int32(*(*int8)(unsafe.Add(a, uint32(B))))
	av = au*33 + ca
	C = B + 1
	goto g
h:
	b9 = int32(*(*int8)(unsafe.Add(a, uint32(A))))
	au = at*33 + b9
	B = A + 1
	goto k
J:
	b8 = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[6]))))
	at = f*33 + b8
	A = y - r + 1
	goto h
G:
	ay = f
	az = o
	goto i
H:
	aw = f
	D = o
	goto j
I:
	au = f
	B = o
	goto k
M:
	v = aA + aC
	cg = *(*int32)(unsafe.Add(a, uint32(v)+16))
	if cg != F|-2147483648 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(v)+20))
	if G == 0 {
		goto b
	}
	ch = *(*int32)(unsafe.Add(a, uint32(G)+12))
	if ch != z {
		goto b
	}
	m.StepsLeft = b - 1
	ci = Fn7207(m, G+16, y, z)
	a = m.M
	b = m.StepsLeft
	if ci == 0 {
		H = v
		goto N
	}
b:
	aB = v + 12
	goto L
l:
	T = 0
	*(*int32)(unsafe.Add(a, _consts[23])) = aR
	aS = *(*int32)(unsafe.Add(a, _consts[5]))
	U = 8528024
	V = 4
	h = 5381
	e = T
	t = T
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aT = V + t
	if uint32(aT) < 8 {
		goto P
	}
	l = 33
	cE = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[24]))))
	cF = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[25]))))
	cG = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[26]))))
	cH = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[27]))))
	cI = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[28]))))
	cJ = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[29]))))
	cK = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[30]))))
	cL = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[31]))))
	h = (((((((h*l+cE)*l+cF)*l+cG)*l+cH)*l+cI)*l+cJ)*l+cK)*l + cL
	e = e + 8
	t = t + -8
	goto O
Q:
	if S == 0 {
		aR = ae
		goto l
	}
	cD = *(*int32)(unsafe.Add(a, uint32(S)))
	aR = cD
	goto l
E:
	p = I - s
	switch aG {
	default:
		Q = g
	case 1:
		goto R
	case 2:
		aL = g
		P = p
		goto m
	case 3:
		goto S
	case 4:
		aJ = g
		N = p
		goto n
	case 5:
		goto T
	case 6:
		aH = g
		K = p
		goto o
	case 7:
		goto U
	}
V:
	aO = *(*int32)(unsafe.Add(a, uint32(aF)+16))
	cz = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	aP = aO + (cz|Q)<<2
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	if aQ != -1 {
		goto X
	}
	S = 0
Y:
	goto Q
p:
	cy = int32(*(*int8)(unsafe.Add(a, uint32(aN))))
	Q = aM*33 + cy
	goto V
m:
	cx = int32(*(*int8)(unsafe.Add(a, uint32(P))))
	aM = aL*33 + cx
	aN = P + 1
	goto p
q:
	cw = int32(*(*int8)(unsafe.Add(a, uint32(O))))
	aL = aK*33 + cw
	P = O + 1
	goto m
n:
	cv = int32(*(*int8)(unsafe.Add(a, uint32(N))))
	aK = aJ*33 + cv
	O = N + 1
	goto q
r:
	cu = int32(*(*int8)(unsafe.Add(a, uint32(L))))
	aJ = aI*33 + cu
	N = L + 1
	goto n
o:
	ct = int32(*(*int8)(unsafe.Add(a, uint32(K))))
	aI = aH*33 + ct
	L = K + 1
	goto r
U:
	cs = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[15]))))
	aH = g*33 + cs
	K = I - s + 1
	goto o
R:
	aM = g
	aN = p
	goto p
S:
	aK = g
	O = p
	goto q
T:
	aI = g
	L = p
	goto r
X:
	w = aO + aQ
	cA = *(*int32)(unsafe.Add(a, uint32(w)+16))
	if cA != Q|-2147483648 {
		goto c
	}
	R = *(*int32)(unsafe.Add(a, uint32(w)+20))
	if R == 0 {
		goto c
	}
	cB = *(*int32)(unsafe.Add(a, uint32(R)+12))
	if cB != J {
		goto c
	}
	m.StepsLeft = b - 1
	cC = Fn7207(m, R+16, I, J)
	a = m.M
	b = m.StepsLeft
	if cC == 0 {
		S = w
		goto Y
	}
c:
	aP = w + 12
	goto W
s:
	*(*int32)(unsafe.Add(a, _consts[32])) = a4
	m.StepsLeft = b
	return
Z:
	if ad == 0 {
		a4 = T
		goto s
	}
	cX = *(*int32)(unsafe.Add(a, uint32(ad)))
	a4 = cX
	goto s
P:
	q = U - t
	switch aT {
	default:
		ab = h
	case 1:
		goto aa
	case 2:
		aY = h
		aa = q
		goto t
	case 3:
		goto ab
	case 4:
		aW = h
		Y = q
		goto u
	case 5:
		goto ac
	case 6:
		aU = h
		W = q
		goto v
	case 7:
		goto ad
	}
ae:
	a1 = *(*int32)(unsafe.Add(a, uint32(aS)+16))
	cT = *(*int32)(unsafe.Add(a, uint32(aS)+12))
	a2 = a1 + (cT|ab)<<2
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	if a3 != -1 {
		goto ag
	}
	ad = 0
ah:
	goto Z
w:
	cS = int32(*(*int8)(unsafe.Add(a, uint32(a0))))
	ab = aZ*33 + cS
	goto ae
t:
	cR = int32(*(*int8)(unsafe.Add(a, uint32(aa))))
	aZ = aY*33 + cR
	a0 = aa + 1
	goto w
x:
	cQ = int32(*(*int8)(unsafe.Add(a, uint32(Z))))
	aY = aX*33 + cQ
	aa = Z + 1
	goto t
u:
	cP = int32(*(*int8)(unsafe.Add(a, uint32(Y))))
	aX = aW*33 + cP
	Z = Y + 1
	goto x
y:
	cO = int32(*(*int8)(unsafe.Add(a, uint32(X))))
	aW = aV*33 + cO
	Y = X + 1
	goto u
v:
	cN = int32(*(*int8)(unsafe.Add(a, uint32(W))))
	aV = aU*33 + cN
	X = W + 1
	goto y
ad:
	cM = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[24]))))
	aU = h*33 + cM
	W = U - t + 1
	goto v
aa:
	aZ = h
	a0 = q
	goto w
ab:
	aX = h
	Z = q
	goto x
ac:
	aV = h
	X = q
	goto y
ag:
	x = a1 + a3
	cU = *(*int32)(unsafe.Add(a, uint32(x)+16))
	if cU != ab|-2147483648 {
		goto d
	}
	ac = *(*int32)(unsafe.Add(a, uint32(x)+20))
	if ac == 0 {
		goto d
	}
	cV = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	if cV != V {
		goto d
	}
	m.StepsLeft = b - 1
	cW = Fn7207(m, ac+16, U, V)
	a = m.M
	b = m.StepsLeft
	if cW == 0 {
		ad = x
		goto ah
	}
d:
	a2 = x + 12
	goto af
}
func Fn242(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var af, f, E, F, v, w, x, ag, G, n, H, ah, ai, aj, ak, g int32
	var I, J, t, al, am, o, an, ao, ap, K, aq, ar, L, i, h, N int32
	var O, y, z, as, at, P, j, au, av, A, B, C, Q, R, S, T int32
	var U, V, c, k, p, aw, ax, ay, az, aA, aB, aC, aD, q, aE, aF int32
	var aG, aH, aI, d, D, aJ, aK, aL, aM, aN, aO, e, W, aP, aQ, aR int32
	var aS, aT, r, X, aU, Y, aV, l, Z, aW, aa, aX, u, aY, ab, aZ int32
	var ac, a0, a1, s, ad, a2, ae, a3 int32
	var a4, a5, a6, a7 int64
	af = m.G0
	f = af - 32
	m.G0 = f
	E = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	F = 1
	v = E & F
	w = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	x = w + 16
	m.StepsLeft = b - 1
	ag = Fn7221(m, x)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	G = Fn7208(m, x, 92, ag+F)
	a = m.M
	b = m.StepsLeft
	if G != 0 {
		goto n
	}
	L = E
	i = w
	h = 0
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 0
	if L&-256 != 2147483392 {
		goto k
	}
	N = *(*int32)(unsafe.Add(a, _consts[33]))
	if N != 0 {
		P = N
		goto l
	}
	O = 11252760
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = *(*int32)(unsafe.Add(a, uint32(O)))
	if y != 0 {
		goto q
	}
	j = 0
r:
	if j == 0 {
		goto k
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if au&64 != 0 {
		goto s
	}
	av = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = av + 1
s:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = j
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
	A = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if A != 24 {
		goto t
	}
	B = i + 16
	C = 8582496
	Q = 24
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if R != S {
		goto v
	}
	T = 1
	U = Q + -1
	if U != 0 {
		B = B + T
		C = C + T
		Q = U
		goto u
	}
	V = 0
w:
	if V != 0 {
		goto d
	}
f:
	*(*int32)(unsafe.Add(a, uint32(f))) = i + 16
	m.StepsLeft = b - 1
	Fn5342(m, 2, 8551160, f)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	X = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if X&64 != 0 {
		goto g
	}
	aU = *(*int32)(unsafe.Add(a, uint32(r)))
	Y = aU + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = Y
	if Y != 0 {
		goto g
	}
	if X&128 == 0 {
		goto x
	}
	m.StepsLeft = b - 1
	Fn7239(m, r)
	a = m.M
	b = m.StepsLeft
g:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if l == 0 {
		goto y
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if Z&64 != 0 {
		goto h
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l)))
	aa = aW + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aa
	if aa != 0 {
		goto h
	}
	if Z&128 == 0 {
		goto z
	}
	m.StepsLeft = b - 1
	Fn7239(m, l)
	a = m.M
	b = m.StepsLeft
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 0
y:
	u = 0
	if v != 0 {
		s = u
		goto e
	}
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if aY == 0 {
		s = u
		goto e
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)))
	aZ = *(*int32)(unsafe.Add(a, uint32(ab)))
	ac = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = ac
	if ac != 0 {
		s = u
		goto e
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn5094(m, a0)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	s = u
e:
	if h == 0 {
		goto c
	}
	ad = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if ad&64 != 0 {
		goto c
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(h)))
	ae = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ae
	if ae != 0 {
		goto c
	}
	if ad&128 == 0 {
		goto A
	}
	m.StepsLeft = b - 1
	Fn7239(m, h)
	a = m.M
	b = m.StepsLeft
c:
	m.G0 = f + 32
	m.StepsLeft = b
	return s
n:
	n = *(*int32)(unsafe.Add(a, uint32(w)+12))
	H = n&-8 + 24
	if v == 0 {
		goto B
	}
	m.StepsLeft = b - 1
	ah = Fn5420(m, H)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	g = ah
	I = 150
C:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = n
	J = 0
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(g))) = 1
	t = g + 16
	if n == J {
		goto D
	}
	base.MemoryCopy(m, t, x, n)
D:
	al = 0
	*(*uint8)(unsafe.Add(a, uint32(t+n))) = uint8(al)
	am = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	o = t
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(t+(G-am+-16)) <= uint32(o) {
		goto F
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(an)+uint32(_consts[34]))))
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(ao)
	o = o + 1
	goto E
B:
	m.StepsLeft = b - 1
	aj = Fn5415(m, H)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak == 0 {
		g = aj
		I = 22
		goto C
	}
a:
	m.StepsLeft = b
	return 0
F:
	ap = *(*int32)(unsafe.Add(a, _consts[35]))
	m.StepsLeft = b - 1
	K = m.T0[ap].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	L = ar
	i = K
	h = K
	goto o
l:
	j = P
	goto r
G:
	at = *(*int32)(unsafe.Add(a, uint32(z)+100))
	P = at
	goto l
q:
	z = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if z == 0 {
		goto H
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if as != 1 {
		goto G
	}
H:
	O = y + 32
	goto p
d:
	aJ = *(*int32)(unsafe.Add(a, _consts[5]))
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if aK&1 == 0 {
		goto I
	}
	m.StepsLeft = b - 1
	aL = Fn5420(m, 32)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	e = aL
J:
	a4 = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(e))) = a7
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 13
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = e
	m.StepsLeft = b - 1
	W = Fn5225(m, aJ, i, f+16)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if W != 0 {
		goto K
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if aQ&1 == 0 {
		goto L
	}
	m.StepsLeft = b - 1
	Fn7239(m, e)
	a = m.M
	b = m.StepsLeft
	goto f
t:
	if v != 0 {
		goto d
	}
	if A&-2 != 4 {
		goto d
	}
	c = i + 16
	k = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if A != 4 {
		goto M
	}
	p = 0
	if k == 78 {
		goto N
	}
	if k == 84 {
		goto i
	}
	if k == 116 {
		goto i
	}
	if k != 110 {
		d = p
		goto b
	}
N:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if aw|32 != 117 {
		goto j
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if ax|32 != 108 {
		goto j
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	if ay|32 != 108 {
		goto j
	}
	az = *(*int32)(unsafe.Add(a, _consts[32]))
	D = az
m:
	if D != 0 {
		goto f
	}
	goto d
v:
	V = R - S
	goto w
b:
	D = d
	goto m
M:
	q = 0
	if k|32 != 102 {
		d = q
		goto b
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if aE|32 != 97 {
		d = q
		goto b
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if aF|32 != 108 {
		d = q
		goto b
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	if aG|32 != 115 {
		d = q
		goto b
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if aH|32 != 101 {
		d = q
		goto b
	}
	aI = *(*int32)(unsafe.Add(a, _consts[23]))
	d = aI
	goto b
i:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if aA|32 != 114 {
		d = p
		goto b
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if aB|32 != 117 {
		d = p
		goto b
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	if aC|32 != 101 {
		d = p
		goto b
	}
	aD = *(*int32)(unsafe.Add(a, _consts[14]))
	D = aD
	goto m
j:
	if k != 84 {
		d = p
		goto b
	}
	goto i
I:
	m.StepsLeft = b - 1
	aN = Fn5391(m)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	e = aN
	goto J
L:
	m.StepsLeft = b - 1
	Fn5416(m, e)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	goto f
K:
	aR = *(*int32)(unsafe.Add(a, uint32(W)))
	s = aR
	goto e
x:
	m.StepsLeft = b - 1
	Fn5416(m, r)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	goto g
z:
	m.StepsLeft = b - 1
	Fn5416(m, l)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	goto h
A:
	m.StepsLeft = b - 1
	Fn5416(m, h)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn289(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var V, aO, e, C, W, X, aP, Y, D, aQ, Z, aR, aS, aT, f, aU int32
	var j, aV, t, aW, u, aX, v, aY, E, k, aa, ab, ac, ad, F, ae int32
	var af, ag, G, ah, ai, aZ, o, aj, ak, a0, al, am, an, a1, a2, ao int32
	var ap, aq, ar, w, x, y, z, a3, a4, a5, a6, as, at, a7, H, p int32
	var a8, a9, ba, bb, bc, bd, I, be, bf, bg, J, i, bh, q, bi, au int32
	var av, bj, c, bk, aw, l, bl, ax, ay, az, bm, r, K, aA, d, L int32
	var s, g, aB, h, bn, bo, bp, bq, br, bs, bt, bu, n, bv, aC, N int32
	var bw, aD, O, bx, aE, P, by, aF, Q, bz, aG, R, bA, aH, aI, bB int32
	var S, aJ, bC, aK, aL, A, bD, T, bE, bF, B, U, aM, bG, bH, bI int32
	var aN, bJ, bK, bL, bM, bN, bO, bP, bQ, bR int32
	_, _, _, _ = ba, bK, bM, bQ
	V = 0
	aO = m.G0
	e = aO - 16
	m.G0 = e
	*(*uint8)(unsafe.Add(a, uint32(e)+11)) = uint8(V)
	C = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	W = -4
	if uint32(W) < uint32(C+W) {
		goto v
	}
	X = 1
	m.StepsLeft = b - 1
	Fn3420(m, X, 3)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	Y = 0
	w = V
	x = X
	y = Y
	z = Y
d:
	m.StepsLeft = b - 1
	Fn3421(m, x, z, 0, w, y)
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
	p = Fn2969(m, f+16, 8446267, 776, 0, H)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	if p != 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto e
g:
	as = *(*int32)(unsafe.Add(a, _consts[36]))
	if as != 0 {
		H = as
		goto f
	}
	m.StepsLeft = b - 1
	at = Fn2973(m)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[36])) = at
	H = at
	goto f
x:
	a4 = *(*int32)(unsafe.Add(a, _consts[37]))
	m.StepsLeft = b - 1
	a5 = Fn4848(m, ap, 8398149, a4)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	H = a5
	goto f
v:
	D = l0 + 48
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if aQ != 6 {
		goto y
	}
	Z = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = Z
	f = Z
z:
	if f == 0 {
		goto j
	}
	aU = *(*int32)(unsafe.Add(a, uint32(f)+12))
	j = f + 16
	if j&3 == 0 {
		k = j
		goto b
	}
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if aV != 0 {
		goto A
	}
	aj = j - j
B:
	if aU == aj {
		goto j
	}
C:
	w = 16
	x = 9
	y = D
	z = 1
	goto d
a:
	m.StepsLeft = b
	return
j:
	ak = 1
	if C == ak {
		goto g
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	switch a0 + -2 {
	case 0:
		goto D
	case 1:
		al = ak
		goto k
	default:
	}
	am = 2
	an = l0 + 64
	m.StepsLeft = b - 1
	a1 = Fn3443(m, an, e+11, am)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	if a1 != 0 {
		goto l
	}
	w = am
	x = 9
	y = an
	z = 2
	goto d
y:
	m.StepsLeft = b - 1
	aR = Fn3453(m, D, e+12, 1)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if aR == 0 {
		goto C
	}
	aT = *(*int32)(unsafe.Add(a, uint32(e)+12))
	f = aT
	goto z
c:
	aj = o - j
	goto B
b:
	aa = k + -5
	ab = k + -4
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ac = 4
	ad = aa + ac
	F = ab + ac
	ae = *(*int32)(unsafe.Add(a, uint32(F)))
	af = -2139062144
	if (16843008-ae|ae)&af == af {
		aa = ad
		ab = F
		goto E
	}
	ag = ad
	G = F
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ah = 1
	ai = ag + ah
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if aZ != 0 {
		ag = ai
		G = G + ah
		goto F
	}
	o = ai
	goto c
A:
	t = f + 17
	if t&3 == 0 {
		k = t
		goto b
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if aW == 0 {
		o = t
		goto c
	}
	u = f + 18
	if u&3 == 0 {
		k = u
		goto b
	}
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if aX == 0 {
		o = u
		goto c
	}
	v = f + 19
	if v&3 == 0 {
		k = v
		goto b
	}
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if aY == 0 {
		o = v
		goto c
	}
	E = f + 20
	if E&3 != 0 {
		o = E
		goto c
	}
	k = E
	goto b
l:
	ao = 3
	if C != ao {
		goto g
	}
	ap = l0 + 80
	aq = 9
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if ar == aq {
		goto x
	}
	if ar == 1 {
		goto g
	}
	w = 15
	x = aq
	y = ap
	z = ao
	goto d
k:
	*(*uint8)(unsafe.Add(a, uint32(e)+11)) = uint8(al)
	goto l
D:
	al = 0
	goto k
w:
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(p)+48)))
	if a9 == 7 {
		goto G
	}
	m.StepsLeft = b - 1
	ba = Fn2924(m, p, 3)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto e
G:
	m.StepsLeft = b - 1
	bc = Fn5200(m)
	a = m.M
	b = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = bc
	I = *(*int32)(unsafe.Add(a, uint32(p)+40))
	be = *(*int32)(unsafe.Add(a, uint32(I)+8))
	bf = *(*int32)(unsafe.Add(a, uint32(I)+16))
	bg = *(*int32)(unsafe.Add(a, uint32(I)+20))
	J = bg
	i = bf
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if J == 0 {
		goto I
	}
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if bh != 6 {
		goto h
	}
	q = *(*int32)(unsafe.Add(a, uint32(i)))
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(e)+11)))
	if bi == 0 {
		goto m
	}
	au = 58
	m.StepsLeft = b - 1
	av = Fn7212(m, q+16, au)
	a = m.M
	b = m.StepsLeft
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	if bj == au {
		goto J
	}
	c = 0
K:
	if c == 0 {
		goto m
	}
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	aw = 0
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(aw)
	l = aw
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(c+1+l))))
	ax = bl + -9
	if 23 < uint32(ax) {
		goto n
	}
	if int32(1)<<(uint(ax)%32)&8388639 == 0 {
		goto n
	}
	l = l + 1
	goto L
h:
	J = J + -1
	i = i + (be<<1&8 ^ 24)
	goto H
m:
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(q)+4)))
	if bO&64 != 0 {
		goto M
	}
	bP = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = bP + 1
M:
	m.StepsLeft = b - 1
	bQ = Fn3492(m, l1, q)
	a = m.M
	b = m.StepsLeft
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	goto h
I:
	m.StepsLeft = b - 1
	bM = Fn2924(m, p, 3)
	a = m.M
	b = m.StepsLeft
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	goto e
J:
	c = av
	goto K
n:
	ay = c + l + 1
	az = *(*int32)(unsafe.Add(a, uint32(l1)))
	bm = *(*int32)(unsafe.Add(a, uint32(i)))
	r = bm + 16
	K = c - r
	aA = 0
	d = 5381
	L = aA
	s = aA
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = r + L
	aB = K + s
	if uint32(aB) < 8 {
		goto O
	}
	h = 33
	bn = int32(*(*int8)(unsafe.Add(a, uint32(g))))
	bo = int32(*(*int8)(unsafe.Add(a, uint32(g+1))))
	bp = int32(*(*int8)(unsafe.Add(a, uint32(g+2))))
	bq = int32(*(*int8)(unsafe.Add(a, uint32(g+3))))
	br = int32(*(*int8)(unsafe.Add(a, uint32(g+4))))
	bs = int32(*(*int8)(unsafe.Add(a, uint32(g+5))))
	bt = int32(*(*int8)(unsafe.Add(a, uint32(g+6))))
	bu = int32(*(*int8)(unsafe.Add(a, uint32(g+7))))
	d = (((((((d*h+bn)*h+bo)*h+bp)*h+bq)*h+br)*h+bs)*h+bt)*h + bu
	L = L + 8
	s = s + -8
	goto N
o:
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(bk)
	goto h
P:
	m.StepsLeft = b - 1
	Fn5119(m, B)
	a = m.M
	b = m.StepsLeft
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(i)))
	bJ = *(*int32)(unsafe.Add(a, uint32(aN)+12))
	m.StepsLeft = b - 1
	bK = Fn3494(m, B, ay, bJ+aN-c-l+15)
	a = m.M
	b = m.StepsLeft
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	goto o
Q:
	if B != 0 {
		goto P
	}
	U = *(*int32)(unsafe.Add(a, uint32(i)))
	aM = U + 16
	bG = *(*int32)(unsafe.Add(a, uint32(U)+12))
	m.StepsLeft = b - 1
	Fn3482(m, l1, aM, c-aM, ay, bG+U-c-l+15)
	a = m.M
	b = m.StepsLeft
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	goto o
O:
	n = r - s
	switch aB {
	default:
		S = d
	case 1:
		goto R
	case 2:
		aG = d
		R = n
		goto p
	case 3:
		goto S
	case 4:
		aE = d
		P = n
		goto q
	case 5:
		goto T
	case 6:
		aC = d
		N = n
		goto r
	case 7:
		goto U
	}
V:
	aJ = *(*int32)(unsafe.Add(a, uint32(az)+16))
	bC = *(*int32)(unsafe.Add(a, uint32(az)+12))
	aK = aJ + (bC|S)<<2
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	if aL != -1 {
		goto X
	}
	B = 0
Y:
	goto Q
s:
	bB = int32(*(*int8)(unsafe.Add(a, uint32(aI))))
	S = aH*33 + bB
	goto V
p:
	bA = int32(*(*int8)(unsafe.Add(a, uint32(R))))
	aH = aG*33 + bA
	aI = R + 1
	goto s
t:
	bz = int32(*(*int8)(unsafe.Add(a, uint32(Q))))
	aG = aF*33 + bz
	R = Q + 1
	goto p
q:
	by = int32(*(*int8)(unsafe.Add(a, uint32(P))))
	aF = aE*33 + by
	Q = P + 1
	goto t
u:
	bx = int32(*(*int8)(unsafe.Add(a, uint32(O))))
	aE = aD*33 + bx
	P = O + 1
	goto q
r:
	bw = int32(*(*int8)(unsafe.Add(a, uint32(N))))
	aD = aC*33 + bw
	O = N + 1
	goto u
U:
	bv = int32(*(*int8)(unsafe.Add(a, uint32(g))))
	aC = d*33 + bv
	N = r - s + 1
	goto r
R:
	aH = d
	aI = n
	goto s
S:
	aF = d
	Q = n
	goto t
T:
	aD = d
	O = n
	goto u
X:
	A = aJ + aL
	bD = *(*int32)(unsafe.Add(a, uint32(A)+16))
	if bD != S|-2147483648 {
		goto i
	}
	T = *(*int32)(unsafe.Add(a, uint32(A)+20))
	if T == 0 {
		goto i
	}
	bE = *(*int32)(unsafe.Add(a, uint32(T)+12))
	if bE != K {
		goto i
	}
	m.StepsLeft = b - 1
	bF = Fn7207(m, T+16, r, K)
	a = m.M
	b = m.StepsLeft
	if bF == 0 {
		B = A
		goto Y
	}
i:
	aK = A + 12
	goto W
}
func Fn299(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aF, c, s, aG, aH, V, aI, W, aJ, aK, aL, aM, X, aN, Y, aO int32
	var aP, E, aQ, aR, Z, aS, aa, aT, aU, F, aV, ab, aW, aX, aY, i int32
	var aZ, a0, j, t, ac, G, a1, k, a2, ad, a3, H, a4, a5, u, l int32
	var n, ae, af, a6, f, a7, I, o, J, d, a8, ag, ah, a9, ba, ai int32
	var e, bb, v, bc, w, bd, aj, x, be, K, g, ak, al, am, an, L int32
	var ao, ap, aq, N, ar, as, bf, p, O, bg, bh, y, bi, bj, bk, bl int32
	var z, bm, A, bn, at, B, bo, P, h, au, av, aw, ax, Q, ay, az int32
	var aA, R, aB, aC, bp, q, aD, bq, br, bs, bt, bu, bv, bw, bx, by int32
	var S, C, T, bz, r, bA, aE, bB, U, bC, bD, D int32
	var bE int64
	_, _, _ = a0, a7, bq
	aF = m.G0
	c = aF - 48
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 0
	if 2 < uint32(l0) {
		goto r
	}
	m.StepsLeft = b - 1
	s = Fn5200(m)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 775
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = s
	switch l0 {
	default:
	case 1:
		goto s
	case 2:
		goto t
	}
	aH = int32(*(*uint8)(unsafe.Add(a, _consts[38])))
	if aH == 0 {
		goto j
	}
	V = *(*int32)(unsafe.Add(a, _consts[39]))
	aI = *(*int32)(unsafe.Add(a, uint32(V)))
	W = aI + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = W
	if W != 0 {
		goto j
	}
	aJ = *(*int32)(unsafe.Add(a, _consts[39]))
	m.StepsLeft = b - 1
	Fn5094(m, aJ)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
j:
	*(*int32)(unsafe.Add(a, _consts[40])) = 775
	*(*int32)(unsafe.Add(a, _consts[39])) = s
	m.StepsLeft = b - 1
	Fn2780(m, c+24)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
b:
	m.G0 = c + 48
	m.StepsLeft = b
	return
k:
	if i == 0 {
		goto b
	}
	aZ = *(*int32)(unsafe.Add(a, _consts[41]))
	a0 = base.B2i32(l0 == 2)
	if l0 == 2 {
		goto u
	}
	j = aZ + 16
v:
	t = c + 20
	if i != 0 {
		G = i
		goto l
	}
	ac = *(*int32)(unsafe.Add(a, uint32(t)))
	if ac != 0 {
		G = ac
		goto l
	}
	u = 0
g:
	l = u
	n = 0
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l == 0 {
		goto x
	}
	ae = 61
	m.StepsLeft = b - 1
	af = Fn7212(m, l, ae)
	a = m.M
	b = m.StepsLeft
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	if a6 == ae {
		goto y
	}
	f = 0
z:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = f
	a7 = base.B2i32(l0 != 2)
	if l0 != 2 {
		d = l
		goto A
	}
	I = l + -1
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = I + 1
	J = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if J == 32 {
		I = o
		goto m
	}
	if 4294967290 < uint32(base.I32_extend8_s(J)+-14) {
		I = o
		goto m
	}
	if o == f {
		S = n
		goto h
	}
	if J == 0 {
		S = n
		goto h
	}
	d = o
A:
	a8 = int32(*(*uint8)(unsafe.Add(a, _consts[42])))
	if a8 != 0 {
		goto B
	}
	ag = 11257388
C:
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	if n < ah {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ah
	m.StepsLeft = b - 1
	Fn6840(m, 0, 2, 8557102, c)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
x:
	m.StepsLeft = b - 1
	Fn5416(m, i)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	goto b
r:
	aY = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aY
	bE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = bE
	if l0 != 3 {
		goto b
	}
	i = l1
	goto k
a:
	m.StepsLeft = b
	return
n:
	m.StepsLeft = b - 1
	aW = Fn5425(m, ab)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	i = aW
	goto k
t:
	aR = int32(*(*uint8)(unsafe.Add(a, _consts[43])))
	if aR == 0 {
		goto o
	}
	Z = *(*int32)(unsafe.Add(a, _consts[44]))
	aS = *(*int32)(unsafe.Add(a, uint32(Z)))
	aa = aS + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = aa
	if aa != 0 {
		goto o
	}
	aT = *(*int32)(unsafe.Add(a, _consts[44]))
	m.StepsLeft = b - 1
	Fn5094(m, aT)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
o:
	*(*int32)(unsafe.Add(a, _consts[45])) = 775
	*(*int32)(unsafe.Add(a, _consts[44])) = s
	F = *(*int32)(unsafe.Add(a, _consts[46]))
	if F == 0 {
		goto b
	}
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if aV == 0 {
		goto b
	}
	ab = F
	goto n
s:
	aM = int32(*(*uint8)(unsafe.Add(a, _consts[47])))
	if aM == 0 {
		goto p
	}
	X = *(*int32)(unsafe.Add(a, _consts[48]))
	aN = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = aN + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = Y
	if Y != 0 {
		goto p
	}
	aO = *(*int32)(unsafe.Add(a, _consts[48]))
	m.StepsLeft = b - 1
	Fn5094(m, aO)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
p:
	*(*int32)(unsafe.Add(a, _consts[49])) = 775
	*(*int32)(unsafe.Add(a, _consts[48])) = s
	E = *(*int32)(unsafe.Add(a, _consts[50]))
	if E == 0 {
		goto b
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if aQ != 0 {
		ab = E
		goto n
	}
	goto b
u:
	j = 8582545
	goto v
l:
	m.StepsLeft = b - 1
	a1 = Fn7229(m, G, j)
	a = m.M
	b = m.StepsLeft
	k = G + a1
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if a2 == 0 {
		ad = 0
		*(*int32)(unsafe.Add(a, uint32(t))) = ad
		u = ad
		goto g
	}
	m.StepsLeft = b - 1
	a3 = Fn7216(m, k, j)
	a = m.M
	b = m.StepsLeft
	H = k + a3
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if a4 != 0 {
		a5 = 0
		*(*uint8)(unsafe.Add(a, uint32(H))) = uint8(a5)
		*(*int32)(unsafe.Add(a, uint32(t))) = H + 1
		u = k
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = 0
	u = k
	goto g
h:
	C = c + 20
	T = *(*int32)(unsafe.Add(a, uint32(C)))
	if T != 0 {
		goto E
	}
	D = 0
i:
	l = D
	n = S
	goto w
D:
	if f == 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = f + 1
	ai = 0
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(ai)
	e = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if e&3 == ai {
		g = e
		goto c
	}
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if bb != 0 {
		goto G
	}
	O = e - e
H:
	if l0 != 2 {
		goto I
	}
	m.StepsLeft = b - 1
	bg = Fn287(m, e, e, O)
	a = m.M
	b = m.StepsLeft
	y = bg
q:
	bi = *(*int32)(unsafe.Add(a, uint32(c)+44))
	m.StepsLeft = b - 1
	bj = Fn5426(m, bi, y)
	a = m.M
	b = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = bj
	if l0 == 2 {
		goto J
	}
	if d&3 == 0 {
		h = d
		goto d
	}
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if bl != 0 {
		goto K
	}
	aD = d - d
L:
	m.StepsLeft = b - 1
	bq = Fn279(m, d, d, aD)
	a = m.M
	b = m.StepsLeft
J:
	br = *(*int32)(unsafe.Add(a, _consts[51]))
	m.StepsLeft = b - 1
	bs = m.T0[br].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, d, c+44, y, c+16)
	a = m.M
	b = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	if bs == 0 {
		goto M
	}
	bu = *(*int32)(unsafe.Add(a, uint32(c)+44))
	bv = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	Fn293(m, d, bu, bv, c+24)
	a = m.M
	b = m.StepsLeft
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
M:
	bx = *(*int32)(unsafe.Add(a, uint32(c)+44))
	m.StepsLeft = b - 1
	Fn5416(m, bx)
	a = m.M
	b = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	S = n + 1
	goto h
y:
	f = af
	goto z
B:
	ag = 11249148
	goto C
F:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = 8581403
	y = 0
	goto q
e:
	O = p - e
	goto H
c:
	ak = g + -5
	al = g + -4
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	am = 4
	an = ak + am
	L = al + am
	ao = *(*int32)(unsafe.Add(a, uint32(L)))
	ap = -2139062144
	if (16843008-ao|ao)&ap == ap {
		ak = an
		al = L
		goto N
	}
	aq = an
	N = L
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ar = 1
	as = aq + ar
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if bf != 0 {
		aq = as
		N = N + ar
		goto O
	}
	p = as
	goto e
G:
	v = e + 1
	if v&3 == 0 {
		g = v
		goto c
	}
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if bc == 0 {
		p = v
		goto e
	}
	w = e + 2
	if w&3 == 0 {
		g = w
		goto c
	}
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if bd == 0 {
		p = w
		goto e
	}
	aj = 3
	x = e + aj
	if x&aj == 0 {
		g = x
		goto c
	}
	be = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if be == 0 {
		p = x
		goto e
	}
	K = e + 4
	if K&3 != 0 {
		p = K
		goto e
	}
	g = K
	goto c
I:
	m.StepsLeft = b - 1
	bh = Fn279(m, e, e, O)
	a = m.M
	b = m.StepsLeft
	y = bh
	goto q
f:
	aD = q - d
	goto L
d:
	au = h + -5
	av = h + -4
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aw = 4
	ax = au + aw
	Q = av + aw
	ay = *(*int32)(unsafe.Add(a, uint32(Q)))
	az = -2139062144
	if (16843008-ay|ay)&az == az {
		au = ax
		av = Q
		goto P
	}
	aA = ax
	R = Q
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aB = 1
	aC = aA + aB
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if bp != 0 {
		aA = aC
		R = R + aB
		goto Q
	}
	q = aC
	goto f
K:
	z = d + 1
	if z&3 == 0 {
		h = z
		goto d
	}
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if bm == 0 {
		q = z
		goto f
	}
	A = d + 2
	if A&3 == 0 {
		h = A
		goto d
	}
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if bn == 0 {
		q = A
		goto f
	}
	at = 3
	B = d + at
	if B&at == 0 {
		h = B
		goto d
	}
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if bo == 0 {
		q = B
		goto f
	}
	P = d + 4
	if P&3 != 0 {
		q = P
		goto f
	}
	h = P
	goto d
E:
	m.StepsLeft = b - 1
	bz = Fn7229(m, T, j)
	a = m.M
	b = m.StepsLeft
	r = T + bz
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if bA == 0 {
		aE = 0
		*(*int32)(unsafe.Add(a, uint32(C))) = aE
		D = aE
		goto i
	}
	m.StepsLeft = b - 1
	bB = Fn7216(m, r, j)
	a = m.M
	b = m.StepsLeft
	U = r + bB
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if bC != 0 {
		bD = 0
		*(*uint8)(unsafe.Add(a, uint32(U))) = uint8(bD)
		*(*int32)(unsafe.Add(a, uint32(C))) = U + 1
		D = r
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = 0
	D = r
	goto i
}
func Fn409(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, Z, c, aa, p, ab, q, ac, r, ad, s, j, ae, af, t, ag int32
	var ah, u, v, w, x, ai, aj, y, z, ak, A, al, B, am, k, l int32
	var an, ao, C, ap, aq, D, E, F, G, ar, H, as, I, at, n, g int32
	var au, J, K, L, av, aw, N, O, P, Q, ax, ay, R, az, S, aA int32
	var aB, h, aC, aD, aE, aF, i, d, T, aG, U, e, V, aH, W, aI int32
	var aJ, f, X, aK, Y, aL, aM int32
	o = 0
	Z = m.G0
	c = Z - 16
	m.G0 = c
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	p = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = o
	ab = *(*int32)(unsafe.Add(a, uint32(p)+304))
	if ab != 4 {
		goto j
	}
	q = 1
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if ac == q {
		goto k
	}
	r = 1
	m.StepsLeft = b - 1
	Fn3420(m, r, r)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	s = 0
	u = s
	v = q
	w = s
l:
	x = 0
	m.StepsLeft = b - 1
	Fn3421(m, v, u, x, x, w)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
g:
	aC = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	aE = Fn403(m, c+4, p, aC, aD, l2)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if aE == -1 {
		goto m
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if i != 0 {
		goto n
	}
	if h == 0 {
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	T = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if T&64 != 0 {
		goto d
	}
	aG = *(*int32)(unsafe.Add(a, uint32(d)))
	U = aG + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = U
	if U != 0 {
		goto d
	}
	if T&128 == 0 {
		goto o
	}
	m.StepsLeft = b - 1
	Fn7239(m, d)
	a = m.M
	b = m.StepsLeft
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto b
c:
	h = 0
	goto g
j:
	aj = *(*int32)(unsafe.Add(a, _consts[52]))
	y = *(*int32)(unsafe.Add(a, uint32(aj)+32))
	if y == 0 {
		goto f
	}
	z = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if z == 0 {
		goto f
	}
	ak = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if -1 < ak {
		goto f
	}
	A = 1
	al = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if al == A {
		goto p
	}
	B = 1
	m.StepsLeft = b - 1
	Fn3420(m, B, B)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	k = 0
	D = k
	E = k
	F = A
	G = k
q:
	m.StepsLeft = b - 1
	Fn3421(m, F, D, 0, E, G)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto b
k:
	j = l0 + 48
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if ae != 4 {
		goto r
	}
	af = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = af
	goto c
a:
	m.StepsLeft = b
	return
r:
	t = 1
	m.StepsLeft = b - 1
	ag = Fn3446(m, j, c+8, t)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag != 0 {
		goto c
	}
	u = t
	v = 9
	w = j
	goto l
f:
	H = 1
	as = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if as == H {
		goto s
	}
	I = 1
	m.StepsLeft = b - 1
	Fn3420(m, I, I)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	n = 0
	N = n
	O = H
	P = n
	Q = n
t:
	m.StepsLeft = b - 1
	Fn3421(m, O, Q, 0, N, P)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto b
p:
	l = l0 + 48
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if an == 6 {
		ao = *(*int32)(unsafe.Add(a, uint32(l)))
		*(*int32)(unsafe.Add(a, uint32(c)+12)) = ao
		goto c
	}
	C = 1
	m.StepsLeft = b - 1
	ap = Fn3453(m, l, c+12, C)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if ap != 0 {
		goto c
	}
	D = C
	E = 4
	F = 9
	G = l
	goto q
h:
	m.StepsLeft = b - 1
	aA = Fn5115(m, S)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aA
	h = 1
	goto g
i:
	if R != 0 {
		goto c
	}
	az = *(*int32)(unsafe.Add(a, uint32(c)+8))
	S = az
	goto h
u:
	ay = *(*int32)(unsafe.Add(a, uint32(c)+12))
	R = ay
	goto i
s:
	g = l0 + 48
	au = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	switch au + -4 {
	case 0:
		goto v
	default:
	case 2:
		goto w
	}
	L = 1
	m.StepsLeft = b - 1
	av = Fn3455(m, g, c+12, c+8, L)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if av != 0 {
		goto u
	}
	N = 28
	O = 9
	P = g
	Q = L
	goto t
v:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	K = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = K
	S = K
	goto h
w:
	J = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = J
	R = J
	goto i
o:
	m.StepsLeft = b - 1
	Fn5416(m, d)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	goto d
m:
	if h == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+12))
	X = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if X&64 != 0 {
		goto b
	}
	aK = *(*int32)(unsafe.Add(a, uint32(f)))
	Y = aK + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Y
	if Y != 0 {
		goto b
	}
	if X&128 == 0 {
		goto x
	}
	m.StepsLeft = b - 1
	Fn7239(m, f)
	a = m.M
	b = m.StepsLeft
	goto b
n:
	if h == 0 {
		goto e
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+12))
	V = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if V&64 != 0 {
		goto e
	}
	aH = *(*int32)(unsafe.Add(a, uint32(e)))
	W = aH + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = W
	if W != 0 {
		goto e
	}
	if V&128 == 0 {
		goto y
	}
	m.StepsLeft = b - 1
	Fn7239(m, e)
	a = m.M
	b = m.StepsLeft
e:
	aJ = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = aJ + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l1))) = i
	goto b
y:
	m.StepsLeft = b - 1
	Fn5416(m, e)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	goto e
x:
	m.StepsLeft = b - 1
	Fn5416(m, f)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn731(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var a6, cm, a7, f, I, z, cn, U, a8, a9, V, co, W, ba, bb, X int32
	var cp, Y, bc, bd, Z, cq, be, E, r, s, cr, ap, aI, cs, bf, bg int32
	var bh, aJ, aK, aq, J, K, ar, bi, ct, bj, bk, cu, cv, cw, cx, cy int32
	var as, aa, cz, aL, cA, cB, L, cC, bl, ab, cD, bm, aM, cE, at, bn int32
	var bo, h, A, t, bp, cF, ac, bq, br, ad, cG, ae, bs, bt, af, cH int32
	var ag, bu, bv, bw, ah, cI, bx, F, u, v, cJ, au, aN, cK, by, bz int32
	var bA, aO, aP, av, N, O, aw, bB, cL, bC, e, aQ, g, ax, bD, o int32
	var bE, cM, cN, d, B, bF, bG, p, aR, cO, bH, bI, C, bJ, cP, ai int32
	var bK, bL, aj, cQ, ak, bM, bN, al, cR, am, bO, bP, an, cS, bQ, G int32
	var w, x, cT, ay, aS, cU, bR, bS, bT, aT, aU, az, P, Q, aA, bU int32
	var cV, bV, R, aB, bW, y, aV, ao, D, bX, H, cW, cX, cY, cZ, c0 int32
	var c1, c2, c3, S, c4, bY, aW, c5, bZ, aX, c6, b0, aY, c7, b1, aZ int32
	var c8, b2, a0, c9, b3, b4, da, b5, db, dc, dd, de, T, b6, df, dg int32
	var dh, di, b7, dj, dk, dl, dm, b8, b9, c, aC, dn, k, ca, cb, aD int32
	var aE, cc, i, l, do, dp, n, j, dq, dr, cd, ce, ds, dt, du, a1 int32
	var a2, dv, dw, dx, dy, cf, aF, q, dz, dA, cg, ch, dB, dC, dD, a3 int32
	var a4, dE, dF, dG, dH, ci, aG, cj, dI, a5, aH, dJ, ck, cl int32
	a6 = 0
	cm = m.G0
	a7 = 16
	f = cm - a7
	m.G0 = f
	I = l0 + a7
	z = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if I&3 == a6 {
		goto t
	}
	if z == 0 {
		goto t
	}
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if cn != 38 {
		goto M
	}
	J = I
	K = z
h:
	ar = J
	bi = K
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	if ct != 38 {
		goto O
	}
	bk = ar
P:
	if bk != 0 {
		goto Q
	}
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if cu&64 != 0 {
		goto m
	}
	cv = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = cv + 1
m:
	ck = l0
R:
	m.G0 = f + 16
	m.StepsLeft = b
	return ck
Q:
	if l1 != 0 {
		goto S
	}
	as = z
	aa = 1
T:
	cz = base.I32_div_u_s(as, int32(5))
	aL = as + cz + 2
	if uint32(as) <= uint32(aL) {
		goto U
	}
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if cA&64 != 0 {
		goto m
	}
	cB = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = cB + 1
	goto m
n:
	bk = 0
	goto P
e:
	if E == 0 {
		goto n
	}
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if cr == 38 {
		aK = r
		aq = s
		goto u
	}
	if uint32(s) < 4 {
		aK = r
		aq = s
		goto u
	}
	ap = r
	aI = s
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cs = *(*int32)(unsafe.Add(a, uint32(ap)))
	bf = cs ^ 640034342
	bg = -2139062144
	if (16843008-bf|bf)&bg != bg {
		J = ap
		K = aI
		goto h
	}
	bh = ap + 4
	aJ = aI + -4
	if 3 < uint32(aJ) {
		ap = bh
		aI = aJ
		goto V
	}
	aK = bh
	aq = aJ
u:
	if aq == 0 {
		goto n
	}
	J = aK
	K = aq
	goto h
t:
	E = base.B2i32(z != a6)
	r = I
	s = z
	goto e
M:
	U = z + -1
	a8 = 0
	a9 = base.B2i32(U != a8)
	V = l0 + 17
	if V&3 == a8 {
		E = a9
		r = V
		s = U
		goto e
	}
	if U == 0 {
		E = a9
		r = V
		s = U
		goto e
	}
	co = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if co == 38 {
		J = V
		K = U
		goto h
	}
	W = z + -2
	ba = 0
	bb = base.B2i32(W != ba)
	X = l0 + 18
	if X&3 == ba {
		E = bb
		r = X
		s = W
		goto e
	}
	if W == 0 {
		E = bb
		r = X
		s = W
		goto e
	}
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if cp == 38 {
		J = X
		K = W
		goto h
	}
	Y = z + -3
	bc = 0
	bd = base.B2i32(Y != bc)
	Z = l0 + 19
	if Z&3 == bc {
		E = bd
		r = Z
		s = Y
		goto e
	}
	if Y == 0 {
		E = bd
		r = Z
		s = Y
		goto e
	}
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	if cq == 38 {
		J = Z
		K = Y
		goto h
	}
	be = z + -4
	E = base.B2i32(be != 0)
	r = l0 + 20
	s = be
	goto e
O:
	bj = bi + -1
	if bj != 0 {
		ar = ar + 1
		bi = bj
		goto N
	}
	goto n
S:
	m.StepsLeft = b - 1
	cw = Fn732(m, l3, 0)
	a = m.M
	b = m.StepsLeft
	cx = m.ExcPending
	if cx == 0 {
		cy = *(*int32)(unsafe.Add(a, uint32(l0)+12))
		as = cy
		aa = cw
		goto T
	}
v:
	m.StepsLeft = b
	return 0
U:
	m.StepsLeft = b - 1
	L = Fn5415(m, aL&-8+24)
	a = m.M
	b = m.StepsLeft
	cC = m.ExcPending
	if cC != 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = aL
	bl = 0
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = bl
	*(*int64)(unsafe.Add(a, uint32(L))) = 94489280513
	ab = l2 & 48
	if l1 == bl {
		goto W
	}
	cD = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ab)>>2))+uint32(_consts[53])))
	aM = cD
X:
	cE = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	at = I + cE
	bn = 0
	bo = L + 16
	h = I
	A = bo
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(at) <= uint32(h) {
		aH = A
		goto w
	}
	t = at - h
	bp = 0
	if h&3 == bp {
		goto x
	}
	if t == 0 {
		goto x
	}
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if cF != 38 {
		goto Y
	}
	N = h
	O = t
i:
	aw = N
	bB = O
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	if cL != 38 {
		goto aa
	}
	e = aw
ab:
	if e != 0 {
		goto ac
	}
	if t == 0 {
		goto ad
	}
	base.MemoryCopy(m, A, h, t)
ad:
	aH = A + t
w:
	dJ = 0
	*(*uint8)(unsafe.Add(a, uint32(aH))) = uint8(dJ)
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = aH - bo
	ck = L
	goto R
W:
	if ab != 0 {
		goto ae
	}
	bm = 9008724
af:
	aM = bm
	goto X
ae:
	bm = 9008716
	goto af
ac:
	if e == h {
		g = A
		goto ag
	}
	aQ = e - h
	if aQ == 0 {
		goto ah
	}
	base.MemoryCopy(m, A, h, aQ)
ah:
	g = A + aQ
ag:
	ax = at - e
	if 3 < ax {
		goto ai
	}
	if ax == 0 {
		goto aj
	}
	base.MemoryCopy(m, g, e, ax)
aj:
	aH = g + ax
	goto w
p:
	e = 0
	goto ab
f:
	if F == 0 {
		goto p
	}
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if cJ == 38 {
		aP = u
		av = v
		goto y
	}
	if uint32(v) < 4 {
		aP = u
		av = v
		goto y
	}
	au = u
	aN = v
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cK = *(*int32)(unsafe.Add(a, uint32(au)))
	by = cK ^ 640034342
	bz = -2139062144
	if (16843008-by|by)&bz != bz {
		N = au
		O = aN
		goto i
	}
	bA = au + 4
	aO = aN + -4
	if 3 < uint32(aO) {
		au = bA
		aN = aO
		goto ak
	}
	aP = bA
	av = aO
y:
	if av == 0 {
		goto p
	}
	N = aP
	O = av
	goto i
x:
	F = base.B2i32(t != bp)
	u = h
	v = t
	goto f
Y:
	ac = t + -1
	bq = 0
	br = base.B2i32(ac != bq)
	ad = h + 1
	if ad&3 == bq {
		F = br
		u = ad
		v = ac
		goto f
	}
	if ac == 0 {
		F = br
		u = ad
		v = ac
		goto f
	}
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	if cG == 38 {
		N = ad
		O = ac
		goto i
	}
	ae = t + -2
	bs = 0
	bt = base.B2i32(ae != bs)
	af = h + 2
	if af&3 == bs {
		F = bt
		u = af
		v = ae
		goto f
	}
	if ae == 0 {
		F = bt
		u = af
		v = ae
		goto f
	}
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	if cH == 38 {
		N = af
		O = ae
		goto i
	}
	ag = t + -3
	bu = 0
	bv = base.B2i32(ag != bu)
	bw = 3
	ah = h + bw
	if ah&bw == bu {
		F = bv
		u = ah
		v = ag
		goto f
	}
	if ag == 0 {
		F = bv
		u = ah
		v = ag
		goto f
	}
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	if cI == 38 {
		N = ah
		O = ag
		goto i
	}
	bx = t + -4
	F = base.B2i32(bx != 0)
	u = h + 4
	v = bx
	goto f
aa:
	bC = bB + -1
	if bC != 0 {
		aw = aw + 1
		bB = bC
		goto Z
	}
	goto p
ai:
	bD = 0
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = bD
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = bD
	o = e + 1
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if bE != 35 {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = e + 2
	m.StepsLeft = b - 1
	cM = Fn734(m, f+4, f+12)
	a = m.M
	b = m.StepsLeft
	cN = m.ExcPending
	if cN != 0 {
		goto v
	}
	if cM == -1 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if l1 != 0 {
		goto am
	}
	if 63 < uint32(d) {
		goto b
	}
	if int64(1)<<(uint(base.I64_extend_i32_u(d))%64)&-5764608364847824897 != 0 {
		goto b
	}
am:
	B = 1
	switch base.I32_rotl(ab, int32(28)) {
	case 0:
		goto an
	case 1, 2:
		goto ao
	case 3:
		goto ap
	default:
		p = B
	}
d:
	aR = p
z:
	if base.B2i32(ab == 48)&base.B2i32(d == 13) != 0 {
		goto b
	}
	if aR == 0 {
		goto b
	}
	cO = *(*int32)(unsafe.Add(a, uint32(f)+4))
	c = d
	aC = cO
aq:
	if base.B2i32(l2&1 == bn)&base.B2i32(c == 39) != 0 {
		goto k
	}
	if base.B2i32(l2&2 == bn)&base.B2i32(c == 34) != 0 {
		goto k
	}
	if aa != 0 {
		goto ar
	}
	dn = *(*int32)(unsafe.Add(a, uint32(f)+8))
	n = c
	j = dn
as:
	switch aa {
	case 0:
		goto at
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13:
		goto A
	default:
		cf = 0
	}
au:
	aF = cf
q:
	q = g + aF
	if j == 0 {
		cj = q
		goto av
	}
	switch aa {
	case 0:
		goto aw
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13:
		goto B
	default:
		ci = 0
	}
ax:
	aG = ci
r:
	cj = q + aG
av:
	h = aC + 1
	A = cj
	goto o
k:
	a5 = aC - e
	if a5 == 0 {
		goto ay
	}
	base.MemoryCopy(m, g, e, a5)
ay:
	h = aC
	A = g + a5
	goto o
b:
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(dI)
	h = o
	A = g + 1
	goto o
al:
	bH = at - o
	bI = 32
	if bH < bI {
		goto az
	}
	C = bI
aA:
	bJ = 0
	if o&3 == bJ {
		goto C
	}
	if C == 0 {
		goto C
	}
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if cP != 59 {
		goto aB
	}
	P = o
	Q = C
j:
	aA = P
	bU = Q
aC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(aA))))
	if cV != 59 {
		goto aD
	}
	R = aA
aE:
	if R == 0 {
		goto b
	}
	if R == o {
		goto b
	}
	aB = R - o
	bW = 0
	y = 5381
	aV = bW
	ao = bW
aF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = o + aV
	bX = aB + ao
	if uint32(bX) < 8 {
		goto aG
	}
	H = 33
	cW = int32(*(*int8)(unsafe.Add(a, uint32(D))))
	cX = int32(*(*int8)(unsafe.Add(a, uint32(D+1))))
	cY = int32(*(*int8)(unsafe.Add(a, uint32(D+2))))
	cZ = int32(*(*int8)(unsafe.Add(a, uint32(D+3))))
	c0 = int32(*(*int8)(unsafe.Add(a, uint32(D+4))))
	c1 = int32(*(*int8)(unsafe.Add(a, uint32(D+5))))
	c2 = int32(*(*int8)(unsafe.Add(a, uint32(D+6))))
	c3 = int32(*(*int8)(unsafe.Add(a, uint32(D+7))))
	y = (((((((y*H+cW)*H+cX)*H+cY)*H+cZ)*H+c0)*H+c1)*H+c2)*H + c3
	aV = aV + 8
	ao = ao + -8
	goto aF
ao:
	if uint32(d+-32) < 55264 {
		p = B
		goto d
	}
	if 13 < uint32(d) {
		goto aH
	}
	if int32(1)<<(uint(d)%32)&9728 != 0 {
		p = B
		goto d
	}
aH:
	p = base.B2i32(uint32(d+-65536) < 4294967294) & base.B2i32(uint32(d+-57344) < 1056768)
	goto d
ap:
	if uint32(d+-32) < 95 {
		p = B
		goto d
	}
	if uint32(d+-160) < 55136 {
		p = B
		goto d
	}
	if base.B2i32(d != 11)&base.B2i32(uint32(d+-9) < 5) != 0 {
		p = B
		goto d
	}
	bF = 0
	if uint32(d+-1114112) < 4293910528 {
		p = bF
		goto d
	}
	bG = 65534
	if d&bG == bG {
		p = bF
		goto d
	}
	aR = base.B2i32(uint32(d+-65008) < 4294967264)
	goto z
an:
	if uint32(d+-32) < 95 {
		p = B
		goto d
	}
	if 13 < uint32(d) {
		goto aI
	}
	if int32(1)<<(uint(d)%32)&9728 != 0 {
		p = B
		goto d
	}
aI:
	if uint32(d+-160) < 55136 {
		p = B
		goto d
	}
	aR = base.B2i32(uint32(d+-57344) < 1056768)
	goto z
az:
	C = bH
	goto aA
s:
	R = 0
	goto aE
g:
	if G == 0 {
		goto s
	}
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if cT == 59 {
		aU = w
		az = x
		goto D
	}
	if uint32(x) < 4 {
		aU = w
		az = x
		goto D
	}
	ay = w
	aS = x
aJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cU = *(*int32)(unsafe.Add(a, uint32(ay)))
	bR = cU ^ 993737531
	bS = -2139062144
	if (16843008-bR|bR)&bS != bS {
		P = ay
		Q = aS
		goto j
	}
	bT = ay + 4
	aT = aS + -4
	if 3 < uint32(aT) {
		ay = bT
		aS = aT
		goto aJ
	}
	aU = bT
	az = aT
D:
	if az == 0 {
		goto s
	}
	P = aU
	Q = az
	goto j
C:
	G = base.B2i32(C != bJ)
	w = o
	x = C
	goto g
aB:
	ai = C + -1
	bK = 0
	bL = base.B2i32(ai != bK)
	aj = e + 2
	if aj&3 == bK {
		G = bL
		w = aj
		x = ai
		goto g
	}
	if ai == 0 {
		G = bL
		w = aj
		x = ai
		goto g
	}
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	if cQ == 59 {
		P = aj
		Q = ai
		goto j
	}
	ak = C + -2
	bM = 0
	bN = base.B2i32(ak != bM)
	cl = 3
	al = e + cl
	if al&cl == bM {
		G = bN
		w = al
		x = ak
		goto g
	}
	if ak == 0 {
		G = bN
		w = al
		x = ak
		goto g
	}
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	if cR == 59 {
		P = al
		Q = ak
		goto j
	}
	am = C + -3
	bO = 0
	bP = base.B2i32(am != bO)
	an = e + 4
	if an&3 == bO {
		G = bP
		w = an
		x = am
		goto g
	}
	if am == 0 {
		G = bP
		w = an
		x = am
		goto g
	}
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	if cS == 59 {
		P = an
		Q = am
		goto j
	}
	bQ = C + -4
	G = base.B2i32(bQ != 0)
	w = e + 5
	x = bQ
	goto g
aD:
	bV = bU + -1
	if bV != 0 {
		aA = aA + 1
		bU = bV
		goto aC
	}
	goto s
E:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = R
	c = b9
	aC = R
	goto aq
aK:
	if bE != 97 {
		goto b
	}
	if ab != 32 {
		goto b
	}
	if aB != 4 {
		goto b
	}
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	if dk != 112 {
		goto b
	}
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(e)+3)))
	if dl != 111 {
		goto b
	}
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if dm != 115 {
		goto b
	}
	b8 = 39
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = b8
	b9 = b8
	goto E
F:
	if b7 == -1 {
		goto aK
	}
	dj = *(*int32)(unsafe.Add(a, uint32(f)+12))
	b9 = dj
	goto E
aG:
	S = o - ao
	switch bX {
	default:
		b5 = y
	case 1:
		goto aL
	case 2:
		b2 = y
		a0 = S
		goto G
	case 3:
		goto aM
	case 4:
		b0 = y
		aY = S
		goto H
	case 5:
		goto aN
	case 6:
		bY = y
		aW = S
		goto I
	case 7:
		goto aO
	}
aP:
	db = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	dc = *(*int32)(unsafe.Add(a, uint32(aM)))
	dd = base.I32_rem_u_s(b5|-2147483648, dc)
	de = *(*int32)(unsafe.Add(a, uint32(db+dd<<2)))
	T = de
aQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(T)))
	if b6 != 0 {
		goto aR
	}
	b7 = -1
	goto F
J:
	da = int32(*(*int8)(unsafe.Add(a, uint32(b4))))
	b5 = b3*33 + da
	goto aP
G:
	c9 = int32(*(*int8)(unsafe.Add(a, uint32(a0))))
	b3 = b2*33 + c9
	b4 = a0 + 1
	goto J
K:
	c8 = int32(*(*int8)(unsafe.Add(a, uint32(aZ))))
	b2 = b1*33 + c8
	a0 = aZ + 1
	goto G
H:
	c7 = int32(*(*int8)(unsafe.Add(a, uint32(aY))))
	b1 = b0*33 + c7
	aZ = aY + 1
	goto K
L:
	c6 = int32(*(*int8)(unsafe.Add(a, uint32(aX))))
	b0 = bZ*33 + c6
	aY = aX + 1
	goto H
I:
	c5 = int32(*(*int8)(unsafe.Add(a, uint32(aW))))
	bZ = bY*33 + c5
	aX = aW + 1
	goto L
aO:
	c4 = int32(*(*int8)(unsafe.Add(a, uint32(D))))
	bY = y*33 + c4
	aW = o - ao + 1
	goto I
aL:
	b3 = y
	b4 = S
	goto J
aM:
	b1 = y
	aZ = S
	goto K
aN:
	bZ = y
	aX = S
	goto L
aR:
	df = int32(*(*uint16)(unsafe.Add(a, uint32(T+4))))
	if aB != df {
		goto aS
	}
	m.StepsLeft = b - 1
	dg = Fn7207(m, o, b6, aB)
	a = m.M
	b = m.StepsLeft
	if dg == 0 {
		dh = *(*int32)(unsafe.Add(a, uint32(T+8)))
		*(*int32)(unsafe.Add(a, uint32(f+12))) = dh
		di = *(*int32)(unsafe.Add(a, uint32(T+12)))
		*(*int32)(unsafe.Add(a, uint32(f+8))) = di
		b7 = 0
		goto F
	}
aS:
	T = T + 16
	goto aQ
ar:
	k = -1
	switch aa + k {
	case 0:
		goto aT
	case 1:
		goto aU
	case 2:
		goto aV
	case 3:
		aD = 127
		aE = 9097088
		goto l
	case 4:
		goto aW
	case 5:
		goto aX
	case 6:
		goto aY
	case 7:
		goto aZ
	case 8, 9, 10:
		goto a0
	case 11, 12:
		goto a1
	default:
		l = k
	}
c:
	if l == -1 {
		goto k
	}
	do = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if do != 0 {
		goto k
	}
	dp = *(*int32)(unsafe.Add(a, uint32(f)+12))
	n = dp
	j = 0
	goto as
a:
	*(*int32)(unsafe.Add(a, uint32(f+12))) = i
	l = 0
	goto c
a0:
	if 93 < uint32(c+-32) {
		l = k
		goto c
	}
	i = c
	goto a
a1:
	if c == 92 {
		l = k
		goto c
	}
	if 4294967202 <= uint32(c+-126) {
		i = c
		goto a
	}
	l = k
	goto c
l:
	if uint32(c) < 128 {
		i = c
		goto a
	}
	m.StepsLeft = b - 1
	cc = Fn748(m, aE, c, aD)
	a = m.M
	b = m.StepsLeft
	if cc != 0 {
		i = cc
		goto a
	}
	l = k
	goto c
aX:
	aD = 128
	aE = 9098112
	goto l
aZ:
	aD = 128
	aE = 9097600
	goto l
aY:
	if c == 127 {
		l = k
		goto c
	}
	aD = 128
	aE = 9096576
	goto l
aU:
	if uint32(c) < 128 {
		i = c
		goto a
	}
	if uint32(c+-160) < 96 {
		i = c
		goto a
	}
	m.StepsLeft = b - 1
	cb = Fn748(m, 9096464, c, 27)
	a = m.M
	b = m.StepsLeft
	if cb != 0 {
		i = cb
		goto a
	}
	l = k
	goto c
aV:
	if uint32(c) < 164 {
		i = c
		goto a
	}
	if uint32(c+-191) < 65 {
		i = c
		goto a
	}
	m.StepsLeft = b - 1
	ca = Fn748(m, 9096352, c, 27)
	a = m.M
	b = m.StepsLeft
	if ca != 0 {
		i = ca
		goto a
	}
	l = k
	goto c
aW:
	if uint32(c) < 161 {
		i = c
		goto a
	}
	if c == 173 {
		i = c
		goto a
	}
	if c != 8470 {
		goto a2
	}
	i = 240
	goto a
aT:
	if uint32(c) <= 255 {
		i = c
		goto a
	}
	l = k
	goto c
a2:
	if c == 167 {
		i = 253
		goto a
	}
	if 94 < uint32(c+-1025) {
		l = k
		goto c
	}
	if c == 1037 {
		l = k
		goto c
	}
	if c == 1104 {
		l = k
		goto c
	}
	if c == 1117 {
		l = k
		goto c
	}
	i = c + -864
	goto a
A:
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(n)
	cf = 1
	goto au
at:
	if uint32(n) <= 127 {
		goto A
	}
	if !(2047 < uint32(n)) {
		dq = n&63 | 128
		*(*uint8)(unsafe.Add(a, uint32(g)+1)) = uint8(dq)
		dr = int32(uint32(n)>>6) | 192
		*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(dr)
		aF = 2
		goto q
	}
	if !(65535 < uint32(n)) {
		cd = 63
		ce = 128
		ds = n&cd | ce
		*(*uint8)(unsafe.Add(a, uint32(g)+2)) = uint8(ds)
		dt = int32(uint32(n)>>12) | 224
		*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(dt)
		du = int32(uint32(n)>>6)&cd | ce
		*(*uint8)(unsafe.Add(a, uint32(g)+1)) = uint8(du)
		aF = 3
		goto q
	}
	a1 = 63
	a2 = 128
	dv = n&a1 | a2
	*(*uint8)(unsafe.Add(a, uint32(g)+3)) = uint8(dv)
	dw = int32(uint32(n)>>18) | 240
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(dw)
	dx = int32(uint32(n)>>6)&a1 | a2
	*(*uint8)(unsafe.Add(a, uint32(g)+2)) = uint8(dx)
	dy = int32(uint32(n)>>12)&a1 | a2
	*(*uint8)(unsafe.Add(a, uint32(g)+1)) = uint8(dy)
	aF = 4
	goto q
B:
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(j)
	ci = 1
	goto ax
aw:
	if uint32(j) <= 127 {
		goto B
	}
	if !(2047 < uint32(j)) {
		dz = j&63 | 128
		*(*uint8)(unsafe.Add(a, uint32(q)+1)) = uint8(dz)
		dA = int32(uint32(j)>>6) | 192
		*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(dA)
		aG = 2
		goto r
	}
	if !(65535 < uint32(j)) {
		cg = 63
		ch = 128
		dB = j&cg | ch
		*(*uint8)(unsafe.Add(a, uint32(q)+2)) = uint8(dB)
		dC = int32(uint32(j)>>12) | 224
		*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(dC)
		dD = int32(uint32(j)>>6)&cg | ch
		*(*uint8)(unsafe.Add(a, uint32(q)+1)) = uint8(dD)
		aG = 3
		goto r
	}
	a3 = 63
	a4 = 128
	dE = j&a3 | a4
	*(*uint8)(unsafe.Add(a, uint32(q)+3)) = uint8(dE)
	dF = int32(uint32(j)>>18) | 240
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(dF)
	dG = int32(uint32(j)>>6)&a3 | a4
	*(*uint8)(unsafe.Add(a, uint32(q)+2)) = uint8(dG)
	dH = int32(uint32(j)>>12)&a3 | a4
	*(*uint8)(unsafe.Add(a, uint32(q)+1)) = uint8(dH)
	aG = 4
	goto r
}
func Fn765(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var a0, t, c, a1, X, Y, a2, a3, a4, a5, Z, a6, a7, G, H, a8 int32
	var aa, I, ab, u, v, a9, ac, ba, bb, ad, J, ae, K, o, af, ag int32
	var bc, ah, ai, L, bd, be, aj, d, N, w, ak, bf, bg, bh, al, e int32
	var am, an, bi, bj, bk, bl, bm, bn, bo, bp, bq, x, br, y, bs, ao int32
	var z, bt, O, i, ap, aq, ar, as, P, at, au, av, Q, aw, ax, bu int32
	var p, ay, bv, bw, bx, by, f, bz, bA, bB, bC, A, bD, B, bE, C int32
	var bF, R, j, az, aA, aB, aC, S, aD, aE, aF, T, aG, aH, bG, q int32
	var aI, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, aJ, aK, bR, r, aL int32
	var bS, k, bT, bU, bV, bW, bX, bY, bZ, b0, b1, aM, b2, b3, b4, aN int32
	var b5, g, l, b6, aO, b7, b8, b9, h, ca, D, cb, E, cc, F, cd int32
	var U, n, aP, aQ, aR, aS, V, aT, aU, aV, W, aW, aX, ce, s, aY int32
	var cf, cg, ch, ci, aZ, cj, ck, cl, cm, cn, co, cp int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = a3, a5, a6, bk, bm, bo, bv, bx, bH, bK, bN, bP, bU, bY, b7, cf
	_, _ = cl, cn
	a0 = m.G0
	t = a0 - 16
	m.G0 = t
	m.StepsLeft = a - 1
	c = Fn5415(m, l1&8+24)
	b = m.M
	a = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = l1
	X = 0
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = X
	*(*int64)(unsafe.Add(b, uint32(c))) = 94489280513
	Y = c + 16
	if l1 == X {
		goto p
	}
	base.MemoryCopy(m, Y, l0, l1)
p:
	a2 = 0
	*(*uint8)(unsafe.Add(b, uint32(Y+l1))) = uint8(a2)
	m.StepsLeft = a - 1
	a3 = Fn4908(m, c)
	b = m.M
	a = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	a5 = 11252608
	Z = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if Z != 0 {
		G = Z
		goto q
	}
	m.StepsLeft = a - 1
	a6 = Fn5285(m, c)
	b = m.M
	a = m.StepsLeft
	a7 = *(*int32)(unsafe.Add(b, uint32(c)+8))
	G = a7
q:
	H = *(*int32)(unsafe.Add(b, _consts[54]))
	a8 = *(*int32)(unsafe.Add(b, _consts[55]))
	aa = *(*int32)(unsafe.Add(b, uint32(H+(a8|G)<<2)))
	if aa == -1 {
		goto l
	}
	I = H + aa
	ab = *(*int32)(unsafe.Add(b, uint32(I)+20))
	if ab == c {
		K = I
		goto m
	}
	u = I
	v = ab
r:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	a9 = *(*int32)(unsafe.Add(b, uint32(u)+16))
	if a9 != G {
		goto i
	}
	if v == 0 {
		goto i
	}
	ac = *(*int32)(unsafe.Add(b, uint32(v)+12))
	ba = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if ac != ba {
		goto i
	}
	m.StepsLeft = a - 1
	bb = Fn7207(m, v+16, c+16, ac)
	b = m.M
	a = m.StepsLeft
	if bb == 0 {
		K = u
		goto m
	}
i:
	ad = *(*int32)(unsafe.Add(b, uint32(u)+12))
	if ad == -1 {
		goto l
	}
	J = H + ad
	ae = *(*int32)(unsafe.Add(b, uint32(J)+20))
	if ae != c {
		u = J
		v = ae
		goto r
	}
	K = J
m:
	o = K
s:
	if o == 0 {
		goto j
	}
	af = int32(*(*uint8)(unsafe.Add(b, uint32(o)+8)))
	if af != 10 {
		ah = o
		ai = af
		goto t
	}
	ag = *(*int32)(unsafe.Add(b, uint32(o)))
	bc = int32(*(*uint8)(unsafe.Add(b, uint32(ag)+16)))
	ah = ag + 8
	ai = bc
t:
	if ai&255 != 7 {
		goto j
	}
	L = *(*int32)(unsafe.Add(b, uint32(ah)))
	bd = *(*int32)(unsafe.Add(b, uint32(L)+20))
	be = *(*int32)(unsafe.Add(b, uint32(L)+16))
	aj = 0
	d = be
	N = bd
	w = aj
	ak = aj
u:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if N == 0 {
		goto j
	}
	bf = int32(*(*uint8)(unsafe.Add(b, uint32(L)+8)))
	if bf&4 == 0 {
		goto v
	}
	al = w
	e = ak
	am = w + 1
	an = d + 16
w:
	bi = int32(*(*uint8)(unsafe.Add(b, uint32(d)+8)))
	if bi == 0 {
		goto k
	}
	bj = *(*int32)(unsafe.Add(b, _consts[56]))
	if bj != 0 {
		goto x
	}
	m.StepsLeft = a - 1
	bk = Fn2725(m, 8534696, 4)
	b = m.M
	a = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	bm = Fn2725(m, 8549957, 14)
	b = m.M
	a = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
x:
	m.StepsLeft = a - 1
	bo = Fn2725(m, 8564967, 1)
	b = m.M
	a = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	if l0&3 == 0 {
		i = l0
		goto c
	}
	bq = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if bq != 0 {
		goto y
	}
	ay = l0 - l0
z:
	m.StepsLeft = a - 1
	bv = Fn2725(m, l0, ay)
	b = m.M
	a = m.StepsLeft
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	bx = Fn2725(m, 8564719, 2)
	b = m.M
	a = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	if e == 0 {
		goto A
	}
	f = e + 16
	bz = *(*int32)(unsafe.Add(b, _consts[56]))
	if bz != 0 {
		goto B
	}
	bA = *(*int32)(unsafe.Add(b, uint32(e)+12))
	m.StepsLeft = a - 1
	Fn766(m, f, bA)
	b = m.M
	a = m.StepsLeft
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
n:
	m.StepsLeft = a - 1
	bK = Fn2725(m, 8519223, 2)
	b = m.M
	a = m.StepsLeft
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	bM = *(*int32)(unsafe.Add(b, _consts[56]))
	if bM != 0 {
		goto C
	}
	m.StepsLeft = a - 1
	bN = Fn2725(m, 8549807, 19)
	b = m.M
	a = m.StepsLeft
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
D:
	aJ = int32(*(*uint8)(unsafe.Add(b, uint32(d)+8)))
	if aJ != 10 {
		r = d
		aL = aJ
		goto E
	}
	aK = *(*int32)(unsafe.Add(b, uint32(d)))
	bR = int32(*(*uint8)(unsafe.Add(b, uint32(aK)+16)))
	r = aK + 8
	aL = bR
E:
	switch aL&255 + -6 {
	case 0:
		goto F
	case 1:
		goto G
	default:
	}
	m.StepsLeft = a - 1
	aN = Fn5123(m, r)
	b = m.M
	a = m.StepsLeft
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	g = aN
	l = aN
H:
	b6 = *(*int32)(unsafe.Add(b, _consts[56]))
	if b6 != 0 {
		goto I
	}
	aO = *(*int32)(unsafe.Add(b, uint32(g)+12))
	if aO != 0 {
		goto J
	}
	m.StepsLeft = a - 1
	b7 = Fn2725(m, 8534797, 15)
	b = m.M
	a = m.StepsLeft
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
o:
	if l == 0 {
		goto b
	}
	ch = int32(*(*uint8)(unsafe.Add(b, uint32(l)+4)))
	if ch&64 != 0 {
		goto b
	}
	ci = *(*int32)(unsafe.Add(b, uint32(l)))
	aZ = ci + -1
	*(*int32)(unsafe.Add(b, uint32(l))) = aZ
	if aZ != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn5416(m, l)
	b = m.M
	a = m.StepsLeft
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
b:
	ck = *(*int32)(unsafe.Add(b, _consts[56]))
	if ck != 0 {
		goto K
	}
	m.StepsLeft = a - 1
	cl = Fn2725(m, 8573426, 11)
	b = m.M
	a = m.StepsLeft
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
k:
	d = an
	N = N + -1
	w = am
	ak = e
	goto u
a:
	m.StepsLeft = a
	return
j:
	m.StepsLeft = a - 1
	Fn5416(m, c)
	b = m.M
	a = m.StepsLeft
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	m.G0 = t + 16
	m.StepsLeft = a
	return
l:
	o = 0
	goto s
v:
	bg = *(*int32)(unsafe.Add(b, uint32(d)+20))
	bh = *(*int32)(unsafe.Add(b, uint32(d)+16))
	al = bh
	e = bg
	am = w
	an = d + 24
	goto w
d:
	ay = p - l0
	goto z
c:
	ap = i + -5
	aq = i + -4
L:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ar = 4
	as = ap + ar
	P = aq + ar
	at = *(*int32)(unsafe.Add(b, uint32(P)))
	au = -2139062144
	if (16843008-at|at)&au == au {
		ap = as
		aq = P
		goto L
	}
	av = as
	Q = P
M:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aw = 1
	ax = av + aw
	bu = int32(*(*uint8)(unsafe.Add(b, uint32(Q))))
	if bu != 0 {
		av = ax
		Q = Q + aw
		goto M
	}
	p = ax
	goto d
y:
	x = l0 + 1
	if x&3 == 0 {
		i = x
		goto c
	}
	br = int32(*(*uint8)(unsafe.Add(b, uint32(x))))
	if br == 0 {
		p = x
		goto d
	}
	y = l0 + 2
	if y&3 == 0 {
		i = y
		goto c
	}
	bs = int32(*(*uint8)(unsafe.Add(b, uint32(y))))
	if bs == 0 {
		p = y
		goto d
	}
	ao = 3
	z = l0 + ao
	if z&ao == 0 {
		i = z
		goto c
	}
	bt = int32(*(*uint8)(unsafe.Add(b, uint32(z))))
	if bt == 0 {
		p = z
		goto d
	}
	O = l0 + 4
	if O&3 != 0 {
		p = O
		goto d
	}
	i = O
	goto c
A:
	*(*int32)(unsafe.Add(b, uint32(t))) = al
	m.StepsLeft = a - 1
	Fn750(m, 8397432, t)
	b = m.M
	a = m.StepsLeft
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	goto n
B:
	if f&3 == 0 {
		j = f
		goto e
	}
	bC = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	if bC != 0 {
		goto N
	}
	aI = f - f
O:
	m.StepsLeft = a - 1
	bH = Fn2725(m, f, aI)
	b = m.M
	a = m.StepsLeft
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	goto n
f:
	aI = q - f
	goto O
e:
	az = j + -5
	aA = j + -4
P:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aB = 4
	aC = az + aB
	S = aA + aB
	aD = *(*int32)(unsafe.Add(b, uint32(S)))
	aE = -2139062144
	if (16843008-aD|aD)&aE == aE {
		az = aC
		aA = S
		goto P
	}
	aF = aC
	T = S
Q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aG = 1
	aH = aF + aG
	bG = int32(*(*uint8)(unsafe.Add(b, uint32(T))))
	if bG != 0 {
		aF = aH
		T = T + aG
		goto Q
	}
	q = aH
	goto f
N:
	A = e + 17
	if A&3 == 0 {
		j = A
		goto e
	}
	bD = int32(*(*uint8)(unsafe.Add(b, uint32(A))))
	if bD == 0 {
		q = A
		goto f
	}
	B = e + 18
	if B&3 == 0 {
		j = B
		goto e
	}
	bE = int32(*(*uint8)(unsafe.Add(b, uint32(B))))
	if bE == 0 {
		q = B
		goto f
	}
	C = e + 19
	if C&3 == 0 {
		j = C
		goto e
	}
	bF = int32(*(*uint8)(unsafe.Add(b, uint32(C))))
	if bF == 0 {
		q = C
		goto f
	}
	R = e + 20
	if R&3 != 0 {
		q = R
		goto f
	}
	j = R
	goto e
C:
	m.StepsLeft = a - 1
	bP = Fn2725(m, 8570093, 4)
	b = m.M
	a = m.StepsLeft
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	goto D
F:
	b4 = *(*int32)(unsafe.Add(b, uint32(r)))
	g = b4
	l = 0
	goto H
G:
	bS = *(*int32)(unsafe.Add(b, _consts[56]))
	if bS != 0 {
		goto R
	}
	m.StepsLeft = a - 1
	k = Fn5316(m, r, 0)
	b = m.M
	a = m.StepsLeft
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	bU = Fn2725(m, 8535092, 5)
	b = m.M
	a = m.StepsLeft
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	bW = *(*int32)(unsafe.Add(b, uint32(k)+12))
	m.StepsLeft = a - 1
	Fn766(m, k+16, bW)
	b = m.M
	a = m.StepsLeft
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	bY = Fn2725(m, 8535105, 6)
	b = m.M
	a = m.StepsLeft
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	b0 = int32(*(*uint8)(unsafe.Add(b, uint32(k)+4)))
	if b0&64 != 0 {
		goto b
	}
	b1 = *(*int32)(unsafe.Add(b, uint32(k)))
	aM = b1 + -1
	*(*int32)(unsafe.Add(b, uint32(k))) = aM
	if aM != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn5416(m, k)
	b = m.M
	a = m.StepsLeft
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	goto b
R:
	m.StepsLeft = a - 1
	Fn5319(m, r, 0)
	b = m.M
	a = m.StepsLeft
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	goto b
I:
	h = g + 16
	if h&3 == 0 {
		n = h
		goto g
	}
	ca = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if ca != 0 {
		goto S
	}
	aY = h - h
T:
	m.StepsLeft = a - 1
	cf = Fn2725(m, h, aY)
	b = m.M
	a = m.StepsLeft
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	goto o
J:
	m.StepsLeft = a - 1
	Fn766(m, g+16, aO)
	b = m.M
	a = m.StepsLeft
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	goto o
h:
	aY = s - h
	goto T
g:
	aP = n + -5
	aQ = n + -4
U:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aR = 4
	aS = aP + aR
	V = aQ + aR
	aT = *(*int32)(unsafe.Add(b, uint32(V)))
	aU = -2139062144
	if (16843008-aT|aT)&aU == aU {
		aP = aS
		aQ = V
		goto U
	}
	aV = aS
	W = V
V:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aW = 1
	aX = aV + aW
	ce = int32(*(*uint8)(unsafe.Add(b, uint32(W))))
	if ce != 0 {
		aV = aX
		W = W + aW
		goto V
	}
	s = aX
	goto h
S:
	D = g + 17
	if D&3 == 0 {
		n = D
		goto g
	}
	cb = int32(*(*uint8)(unsafe.Add(b, uint32(D))))
	if cb == 0 {
		s = D
		goto h
	}
	E = g + 18
	if E&3 == 0 {
		n = E
		goto g
	}
	cc = int32(*(*uint8)(unsafe.Add(b, uint32(E))))
	if cc == 0 {
		s = E
		goto h
	}
	F = g + 19
	if F&3 == 0 {
		n = F
		goto g
	}
	cd = int32(*(*uint8)(unsafe.Add(b, uint32(F))))
	if cd == 0 {
		s = F
		goto h
	}
	U = g + 20
	if U&3 != 0 {
		s = U
		goto h
	}
	n = U
	goto g
K:
	m.StepsLeft = a - 1
	cn = Fn2725(m, 8581385, 1)
	b = m.M
	a = m.StepsLeft
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	goto k
	goto k
}
func Fn880(m *base.Module, l0 int32, l1 int64, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var ai, e, b, aj, o, D, E, ak, al, am, an, ao, ap, aq, j, ar int32
	var as, at, au, av, aw, ax, h, ay, az, aA, aB, F, aC, p, G, H int32
	var q, I, J, aD, K, L, aE, aF, aG, aH, aI, i, r, k, N, l int32
	var s, O, P, t, g, Q, u, aJ, aK, R, v, aL, aM, S, w, x int32
	var aN, aO, aP, aQ, aR, T, U, aS, aT, V, aU, W, aV, aW, aX, aY int32
	var aZ, a0, d, y, a1, z, a2 int32
	var X, Y, Z, aa, a3, f, A, ab, a4, a5, n, a6, a7, a8, ac, ad int64
	var ae, a9, af, ag, ba, bb, bc, bd, be, bf, bg, bh, B, bi, bj, bk int64
	var bl, bm, C, bn, bo, bp, bq, br, bs, ah, bt int64
	_ = aE
	ai = m.G0
	e = ai - 32
	m.G0 = e
	m.StepsLeft = c - 1
	b = Fn643(m)
	a = m.M
	c = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto b
	}
	if l2 == 0 {
		goto m
	}
	o = 0
	m.StepsLeft = c - 1
	Fn605(m, l1, b, b+8, b+16)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+204)) = 4294967297
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = o
	X = 86400
	Y = base.I64_rem_s(l1, X)
	Z = Y>>63&X + Y
	D = base.I32_wrap_i64(Z)
	E = 60
	ak = base.I32_rem_u_s(D, E)
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = base.I64_extend_i32_u(ak)
	al = base.I32_div_u_s(D, int32(3600))
	aa = base.I64_extend_i32_u(al)
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aa
	am = base.I32_div_s(base.I32_wrap_i64(aa*4294963696+Z), E)
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = base.I64_extend_i32_s(am)
	i = 0
c:
	f = *(*int64)(unsafe.Add(a, uint32(b)))
	A = *(*int64)(unsafe.Add(a, uint32(b)+8))
	ab = *(*int64)(unsafe.Add(a, uint32(b)+16))
	r = e + 24
	k = e + 16
	N = 0
	if f&3 != 0 {
		l = N
		goto d
	}
	a4 = base.I64_rem_s(f, int64(100))
	if a4 != 0 {
		l = 1
		goto d
	}
	a5 = base.I64_rem_s(f, int64(400))
	l = base.B2i32(a5 == 0)
d:
	n = f + -1
	if n&3 != 0 {
		s = N
		goto e
	}
	a6 = base.I64_rem_s(n, int64(100))
	if a6 != 0 {
		s = 1
		goto e
	}
	a7 = base.I64_rem_s(n, int64(400))
	s = base.B2i32(a7 == 0)
e:
	m.StepsLeft = c - 1
	a8 = Fn598(m, f, A, ab)
	a = m.M
	c = m.StepsLeft
	ac = 1
	m.StepsLeft = c - 1
	ad = Fn595(m, f, ac, ac)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	ae = Fn595(m, f, A, ab)
	a = m.M
	c = m.StepsLeft
	if l != 0 {
		goto n
	}
	O = 1
o:
	if 2 < A {
		goto p
	}
	P = 1
q:
	t = P + base.I32_wrap_i64(a8)
	if ad == 0 {
		goto r
	}
	g = base.I32_wrap_i64(ad)
s:
	if g < 5 {
		goto f
	}
	if 8-g < t {
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(k))) = n
	if g == 5 {
		goto t
	}
	if s&base.B2i32(g == 6) == 0 {
		goto u
	}
t:
	*(*int64)(unsafe.Add(a, uint32(r))) = 53
g:
	a9 = *(*int64)(unsafe.Add(a, uint32(k)))
	if a9 != f {
		goto v
	}
	if l != 0 {
		goto w
	}
	Q = 365
x:
	if ae == 0 {
		goto y
	}
	u = base.I32_wrap_i64(ae)
z:
	if 4-u <= Q-t {
		goto A
	}
	af = 1
	*(*int64)(unsafe.Add(a, uint32(k))) = f + af
	ag = af
B:
	*(*int64)(unsafe.Add(a, uint32(r))) = ag
v:
	switch l0 + -66 {
	case 0:
		goto C
	default:
		d = -1
	case 5, 6:
		goto D
	case 7:
		goto E
	case 10:
		goto F
	case 12:
		goto G
	case 19:
		goto H
	case 21:
		goto I
	case 23:
		goto J
	case 24:
		goto K
	case 34, 40:
		goto L
	case 37, 38:
		goto M
	case 39:
		goto N
	case 43, 44:
		goto O
	case 45:
		goto P
	case 49:
		goto Q
	case 50:
		goto R
	case 53:
		goto S
	case 55:
		goto T
	case 56:
		goto U
	}
a:
	if l2 != 0 {
		z = d
		goto h
	}
	y = d
i:
	m.StepsLeft = c - 1
	Fn652(m, i)
	a = m.M
	c = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto b
	}
	z = y
h:
	m.StepsLeft = c - 1
	Fn644(m, b)
	a = m.M
	c = m.StepsLeft
	a2 = m.ExcPending
	if a2 == 0 {
		m.G0 = e + 32
		m.StepsLeft = c
		return z
	}
b:
	m.StepsLeft = c
	return 0
m:
	m.StepsLeft = c - 1
	an = Fn873(m)
	a = m.M
	c = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = 3
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = an
	m.StepsLeft = c - 1
	Fn608(m, b, l1)
	a = m.M
	c = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto b
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)+216))
	switch aq + -1 {
	case 0:
		goto V
	case 1:
		goto W
	default:
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+176))
	aG = *(*int32)(unsafe.Add(a, uint32(b)+64))
	m.StepsLeft = c - 1
	aH = Fn634(m, a3, aG)
	a = m.M
	c = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto b
	}
	i = aH
	goto c
V:
	m.StepsLeft = c - 1
	h = Fn651(m)
	a = m.M
	c = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto b
	}
	az = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aA = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(h))) = az + aA*3600
	aB = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = aB
	m.StepsLeft = c - 1
	F = Fn5389(m)
	a = m.M
	c = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = F
	p = *(*int32)(unsafe.Add(a, uint32(h)))
	if p < 0 {
		goto X
	}
	G = 43
Y:
	*(*int32)(unsafe.Add(a, uint32(e))) = G
	H = 3600
	q = base.I32_div_s(p, H)
	I = 31
	J = q >> (uint(I) % 32)
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = q ^ J - J
	aD = base.I32_div_s(base.I32_extend16_s(p-q*H), int32(60))
	K = base.I32_extend16_s(aD)
	L = K >> (uint(I) % 32)
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = K ^ L - L
	m.StepsLeft = c - 1
	aE = Fn536(m, F, 9, 8512465, e)
	a = m.M
	c = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto b
	}
	i = h
	goto c
W:
	m.StepsLeft = c - 1
	j = Fn651(m)
	a = m.M
	c = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
	as = *(*int32)(unsafe.Add(a, uint32(b)+56))
	at = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(j))) = as + at*3600
	au = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = au
	av = *(*int32)(unsafe.Add(a, uint32(b)+60))
	m.StepsLeft = c - 1
	aw = Fn5425(m, av)
	a = m.M
	c = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = aw
	i = j
	goto c
X:
	G = 45
	goto Y
n:
	O = 2
	goto o
p:
	P = O
	goto q
f:
	*(*int64)(unsafe.Add(a, uint32(k))) = f
	goto g
r:
	g = 7
	goto s
u:
	*(*int64)(unsafe.Add(a, uint32(r))) = 52
	goto g
A:
	aJ = base.I32_div_s(t+g-u+6, int32(7))
	ag = base.I64_extend_i32_s(aJ) - base.I64_extend_i32_u(base.B2i32(4 < g))
	goto B
w:
	Q = 367
	goto x
y:
	u = 7
	goto z
j:
	z = 0
	goto h
H:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+176))
	d = a0
	goto a
K:
	if l2 != 0 {
		goto j
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(i)))
	y = aZ
	goto i
E:
	if l2 != 0 {
		goto j
	}
	aY = *(*int32)(unsafe.Add(a, uint32(i)+8))
	y = aY
	goto i
Q:
	aX = *(*int32)(unsafe.Add(a, uint32(b)+40))
	d = aX
	goto a
N:
	aW = *(*int32)(unsafe.Add(a, uint32(b)+32))
	d = aW
	goto a
D:
	aV = *(*int32)(unsafe.Add(a, uint32(b)+24))
	d = aV
	goto a
M:
	V = 12
	ah = *(*int64)(unsafe.Add(a, uint32(b)+24))
	aU = base.I32_rem_s(base.I32_wrap_i64(ah), V)
	bt = base.I64_rem_s(ah, int64(12))
	if bt == 0 {
		goto Z
	}
	W = aU
aa:
	d = W
	goto a
C:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+176))
	T = base.I32_rem_s(aR, int32(86400))
	if T < -3600 {
		goto ab
	}
	U = 36000
ac:
	aS = base.I32_div_u_s(U+T*10, int32(864))
	aT = base.I32_rem_u_s(aS, int32(1000))
	d = aT
	goto a
P:
	aQ = *(*int32)(unsafe.Add(a, uint32(e)+16))
	d = aQ
	goto a
J:
	aP = *(*int32)(unsafe.Add(a, uint32(b)))
	d = aP
	goto a
T:
	br = *(*int64)(unsafe.Add(a, uint32(b)))
	bs = base.I64_rem_s(br, int64(100))
	d = base.I32_wrap_i64(bs)
	goto a
F:
	x = *(*int32)(unsafe.Add(a, uint32(b)))
	if x&3 == 0 {
		goto ad
	}
	d = 0
	goto a
R:
	C = *(*int64)(unsafe.Add(a, uint32(b)))
	bn = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if C&3 != 0 {
		goto ae
	}
	bo = base.I64_rem_s(C, int64(400))
	S = 8643552
	bp = base.I64_rem_s(C, int64(100))
	if bp != 0 {
		w = S
		goto k
	}
	if bo == 0 {
		w = S
		goto k
	}
ae:
	w = 8643616
k:
	bq = int64(*(*int32)(unsafe.Add(a, uint32(w+base.I32_wrap_i64(bn)<<2))))
	d = base.I32_wrap_i64(bq)
	goto a
O:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+8))
	d = aM
	goto a
I:
	aL = *(*int32)(unsafe.Add(a, uint32(e)+24))
	d = aL
	goto a
U:
	B = *(*int64)(unsafe.Add(a, uint32(b)))
	bi = *(*int64)(unsafe.Add(a, uint32(b)+8))
	bj = *(*int64)(unsafe.Add(a, uint32(b)+16))
	if B&3 != 0 {
		goto af
	}
	bk = base.I64_rem_s(B, int64(400))
	R = 8643424
	bl = base.I64_rem_s(B, int64(100))
	if bl != 0 {
		v = R
		goto l
	}
	if bk == 0 {
		v = R
		goto l
	}
af:
	v = 8643488
l:
	bm = int64(*(*int32)(unsafe.Add(a, uint32(v+base.I32_wrap_i64(bi)<<2))))
	d = base.I32_wrap_i64(bj + bm + -1)
	goto a
S:
	be = *(*int64)(unsafe.Add(a, uint32(b)))
	bf = *(*int64)(unsafe.Add(a, uint32(b)+8))
	bg = *(*int64)(unsafe.Add(a, uint32(b)+16))
	m.StepsLeft = c - 1
	bh = Fn596(m, be, bf, bg, 0)
	a = m.M
	c = m.StepsLeft
	d = base.I32_wrap_i64(bh)
	goto a
G:
	ba = *(*int64)(unsafe.Add(a, uint32(b)))
	bb = *(*int64)(unsafe.Add(a, uint32(b)+8))
	bc = *(*int64)(unsafe.Add(a, uint32(b)+16))
	m.StepsLeft = c - 1
	bd = Fn596(m, ba, bb, bc, 1)
	a = m.M
	c = m.StepsLeft
	d = base.I32_wrap_i64(bd)
	goto a
L:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+16))
	d = aK
	goto a
ad:
	aN = base.I32_rem_s(x, int32(100))
	if aN != 0 {
		d = 1
		goto a
	}
	aO = base.I32_rem_s(x, int32(400))
	d = base.B2i32(aO == 0)
	goto a
ab:
	U = 900000
	goto ac
Z:
	W = V
	goto aa
}
func Fn1003(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var cn, e, ae, a1, co, a2, af, a3, ag, cp, cq, a4, cr, cs, ah, a5 int32
	var a6, ct, cu, cv, a7, a8, a9, ba, bb, bc, bd, cw, cx, s, cy, t int32
	var v, cz, cA, cB, be, u, cC, cD, bf, cE, cF, f, ai, cG, d, cH int32
	var cI, bg, cJ, cK, cL, cM, cN, c, bh, bi, aj, g, ak, al, w, am int32
	var cO, cP, bj, bk, bl, bm, x, y, cQ, cR, cS, bn, bo, an, h, ao int32
	var ap, z, aq, cT, cU, bp, bq, br, bs, A, B, cV, cW, cX, bt, bu int32
	var ar, i, as, at, C, au, cY, cZ, bv, bw, bx, by, D, E, c0, c1 int32
	var c2, bz, bA, av, j, aw, ax, F, ay, c3, c4, bB, bC, bD, bE, G int32
	var H, c5, c6, c7, bF, bG, az, k, aA, aB, I, aC, c8, c9, bH, bI int32
	var bJ, bK, J, K, da, db, dc, bL, bM, aD, l, aE, aF, L, aG, dd int32
	var de, bN, bO, bP, bQ, N, O, df, dg, dh, bR, bS, aH, n, aI, aJ int32
	var P, aK, di, dj, bT, bU, bV, bW, Q, R, dk, dl, dm, bX, bY, aL int32
	var o, aM, aN, S, aO, dn, do, bZ, b0, b1, b2, T, U, dp, dq, dr int32
	var b3, b4, aP, p, aQ, aR, V, aS, ds, dt, b5, b6, b7, b8, W, X int32
	var du, dv, dw, b9, ca, aT, q, aU, aV, Y, aW, dx, dy, cb, cc, cd int32
	var ce, Z, aa, dz, dA, dB, cf, cg, aX, r, aY, aZ, ab, a0, dC, dD int32
	var ch, ci, cj, ck, ac, ad, dE, dF, dG, dH, cl, dI, dJ, cm, dK, dL int32
	_ = dK
	cn = m.G0
	e = cn - 16
	m.G0 = e
	*(*int32)(unsafe.Add(b, uint32(e)+4)) = 2047
	ae = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if uint32(ae) < 3 {
		goto u
	}
	a1 = 0
	m.StepsLeft = a - 1
	Fn3420(m, a1, 2)
	b = m.M
	a = m.StepsLeft
	co = m.ExcPending
	if co != 0 {
		goto b
	}
	a2 = 0
	ba = a2
	bb = 1
	bc = a1
	bd = a2
v:
	m.StepsLeft = a - 1
	Fn3421(m, bb, bc, 0, ba, bd)
	b = m.M
	a = m.StepsLeft
	cw = m.ExcPending
	if cw != 0 {
		goto b
	}
r:
	m.G0 = e + 16
	m.StepsLeft = a
	return
d:
	cz = *(*int32)(unsafe.Add(b, uint32(e)+4))
	if cz != 4096 {
		goto s
	}
	if v == 0 {
		goto s
	}
	m.StepsLeft = a - 1
	Fn3433(m, 2, 8519338, 0)
	b = m.M
	a = m.StepsLeft
	cA = m.ExcPending
	if cA != 0 {
		goto b
	}
	goto r
e:
	if s != 0 {
		goto w
	}
	t = 0
	v = 1
	goto d
x:
	cx = *(*int32)(unsafe.Add(b, uint32(ah)))
	s = cx
	goto e
u:
	af = 0
	a3 = 1
	if ae == af {
		t = af
		v = a3
		goto d
	}
	ag = l0 + 48
	cp = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if cp != 4 {
		goto y
	}
	cq = *(*int32)(unsafe.Add(b, uint32(ag)))
	*(*int32)(unsafe.Add(b, uint32(e)+4)) = cq
z:
	if ae != 2 {
		t = af
		v = a3
		goto d
	}
	ah = l0 + 64
	a5 = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	if a5 == 6 {
		goto x
	}
	if a5 == 1 {
		s = 0
		goto e
	}
	a6 = 2
	m.StepsLeft = a - 1
	ct = Fn3453(m, ah, e+12, a6)
	b = m.M
	a = m.StepsLeft
	cu = m.ExcPending
	if cu != 0 {
		goto b
	}
	if ct == 0 {
		goto A
	}
	cv = *(*int32)(unsafe.Add(b, uint32(e)+12))
	s = cv
	goto e
b:
	m.StepsLeft = a
	return
t:
	ba = a7
	bb = 9
	bc = a8
	bd = a9
	goto v
y:
	a4 = 1
	m.StepsLeft = a - 1
	cr = Fn3446(m, ag, e+4, a4)
	b = m.M
	a = m.StepsLeft
	cs = m.ExcPending
	if cs != 0 {
		goto b
	}
	if cr != 0 {
		goto z
	}
	a7 = 0
	a8 = a4
	a9 = ag
	goto t
A:
	a7 = 5
	a8 = a6
	a9 = ah
	goto t
w:
	cy = *(*int32)(unsafe.Add(b, uint32(s)+12))
	t = s + 16
	v = base.B2i32(cy != 2)
	goto d
s:
	cB = 0
	be = *(*int32)(unsafe.Add(b, _consts[57]))
	if be != 0 {
		u = be
		goto B
	}
	u = 9004296
B:
	cC = *(*int32)(unsafe.Add(b, uint32(u)+4))
	*(*int32)(unsafe.Add(b, uint32(e+8))) = cC
	cD = *(*int32)(unsafe.Add(b, uint32(u)+8))
	m.StepsLeft = a - 1
	bf = Fn5200(m)
	b = m.M
	a = m.StepsLeft
	cE = m.ExcPending
	if cE != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(b, uint32(l1))) = bf
	m.StepsLeft = a - 1
	Fn5205(m, bf)
	b = m.M
	a = m.StepsLeft
	cF = m.ExcPending
	if cF != 0 {
		goto b
	}
	f = cD
	ai = cB
C:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cG = *(*int32)(unsafe.Add(b, uint32(e)+8))
	if cG <= ai {
		goto r
	}
	d = *(*int32)(unsafe.Add(b, uint32(e)+4))
	switch d + -4095 {
	case 0:
		goto f
	case 1:
		goto D
	default:
	}
	c = *(*int32)(unsafe.Add(b, uint32(f)))
	if d&1 == 0 {
		goto E
	}
	bh = 8556117
	bi = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if bi == 0 {
		bm = bh
		goto F
	}
	aj = c + 1
	g = bh
	ak = 6
	al = bi
G:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	w = al & 255
	am = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if am == 0 {
		x = g
		y = w
		goto g
	}
	if ak == 0 {
		x = g
		y = w
		goto g
	}
	if al&255 == am {
		goto H
	}
	m.StepsLeft = a - 1
	cO = Fn7086(m, w)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	cP = Fn7086(m, am)
	b = m.M
	a = m.StepsLeft
	if cO != cP {
		x = g
		y = w
		goto g
	}
H:
	bj = 1
	bk = g + bj
	bl = int32(*(*uint8)(unsafe.Add(b, uint32(aj))))
	if bl != 0 {
		aj = aj + bj
		g = bk
		ak = ak + -1
		al = bl
		goto G
	}
	bm = bk
F:
	x = bm
	y = 0
g:
	m.StepsLeft = a - 1
	cQ = Fn7086(m, y)
	b = m.M
	a = m.StepsLeft
	cR = int32(*(*uint8)(unsafe.Add(b, uint32(x))))
	m.StepsLeft = a - 1
	cS = Fn7086(m, cR)
	b = m.M
	a = m.StepsLeft
	if cQ-cS == 0 {
		goto a
	}
E:
	if d&2 == 0 {
		goto I
	}
	bn = 8556125
	bo = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if bo == 0 {
		bs = bn
		goto J
	}
	an = c + 1
	h = bn
	ao = 7
	ap = bo
K:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	z = ap & 255
	aq = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if aq == 0 {
		A = h
		B = z
		goto h
	}
	if ao == 0 {
		A = h
		B = z
		goto h
	}
	if ap&255 == aq {
		goto L
	}
	m.StepsLeft = a - 1
	cT = Fn7086(m, z)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	cU = Fn7086(m, aq)
	b = m.M
	a = m.StepsLeft
	if cT != cU {
		A = h
		B = z
		goto h
	}
L:
	bp = 1
	bq = h + bp
	br = int32(*(*uint8)(unsafe.Add(b, uint32(an))))
	if br != 0 {
		an = an + bp
		h = bq
		ao = ao + -1
		ap = br
		goto K
	}
	bs = bq
J:
	A = bs
	B = 0
h:
	m.StepsLeft = a - 1
	cV = Fn7086(m, B)
	b = m.M
	a = m.StepsLeft
	cW = int32(*(*uint8)(unsafe.Add(b, uint32(A))))
	m.StepsLeft = a - 1
	cX = Fn7086(m, cW)
	b = m.M
	a = m.StepsLeft
	if cV-cX == 0 {
		goto a
	}
I:
	if d&4 == 0 {
		goto M
	}
	bt = 8556105
	bu = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if bu == 0 {
		by = bt
		goto N
	}
	ar = c + 1
	i = bt
	as = 10
	at = bu
O:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	C = at & 255
	au = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if au == 0 {
		D = i
		E = C
		goto i
	}
	if as == 0 {
		D = i
		E = C
		goto i
	}
	if at&255 == au {
		goto P
	}
	m.StepsLeft = a - 1
	cY = Fn7086(m, C)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	cZ = Fn7086(m, au)
	b = m.M
	a = m.StepsLeft
	if cY != cZ {
		D = i
		E = C
		goto i
	}
P:
	bv = 1
	bw = i + bv
	bx = int32(*(*uint8)(unsafe.Add(b, uint32(ar))))
	if bx != 0 {
		ar = ar + bv
		i = bw
		as = as + -1
		at = bx
		goto O
	}
	by = bw
N:
	D = by
	E = 0
i:
	m.StepsLeft = a - 1
	c0 = Fn7086(m, E)
	b = m.M
	a = m.StepsLeft
	c1 = int32(*(*uint8)(unsafe.Add(b, uint32(D))))
	m.StepsLeft = a - 1
	c2 = Fn7086(m, c1)
	b = m.M
	a = m.StepsLeft
	if c0-c2 == 0 {
		goto a
	}
M:
	if d&8 == 0 {
		goto Q
	}
	bz = 8556071
	bA = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if bA == 0 {
		bE = bz
		goto R
	}
	av = c + 1
	j = bz
	aw = 6
	ax = bA
S:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	F = ax & 255
	ay = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if ay == 0 {
		G = j
		H = F
		goto j
	}
	if aw == 0 {
		G = j
		H = F
		goto j
	}
	if ax&255 == ay {
		goto T
	}
	m.StepsLeft = a - 1
	c3 = Fn7086(m, F)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	c4 = Fn7086(m, ay)
	b = m.M
	a = m.StepsLeft
	if c3 != c4 {
		G = j
		H = F
		goto j
	}
T:
	bB = 1
	bC = j + bB
	bD = int32(*(*uint8)(unsafe.Add(b, uint32(av))))
	if bD != 0 {
		av = av + bB
		j = bC
		aw = aw + -1
		ax = bD
		goto S
	}
	bE = bC
R:
	G = bE
	H = 0
j:
	m.StepsLeft = a - 1
	c5 = Fn7086(m, H)
	b = m.M
	a = m.StepsLeft
	c6 = int32(*(*uint8)(unsafe.Add(b, uint32(G))))
	m.StepsLeft = a - 1
	c7 = Fn7086(m, c6)
	b = m.M
	a = m.StepsLeft
	if c5-c7 == 0 {
		goto a
	}
Q:
	if d&16 == 0 {
		goto U
	}
	bF = 8556088
	bG = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if bG == 0 {
		bK = bF
		goto V
	}
	az = c + 1
	k = bF
	aA = 4
	aB = bG
W:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	I = aB & 255
	aC = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	if aC == 0 {
		J = k
		K = I
		goto k
	}
	if aA == 0 {
		J = k
		K = I
		goto k
	}
	if aB&255 == aC {
		goto X
	}
	m.StepsLeft = a - 1
	c8 = Fn7086(m, I)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	c9 = Fn7086(m, aC)
	b = m.M
	a = m.StepsLeft
	if c8 != c9 {
		J = k
		K = I
		goto k
	}
X:
	bH = 1
	bI = k + bH
	bJ = int32(*(*uint8)(unsafe.Add(b, uint32(az))))
	if bJ != 0 {
		az = az + bH
		k = bI
		aA = aA + -1
		aB = bJ
		goto W
	}
	bK = bI
V:
	J = bK
	K = 0
k:
	m.StepsLeft = a - 1
	da = Fn7086(m, K)
	b = m.M
	a = m.StepsLeft
	db = int32(*(*uint8)(unsafe.Add(b, uint32(J))))
	m.StepsLeft = a - 1
	dc = Fn7086(m, db)
	b = m.M
	a = m.StepsLeft
	if da-dc == 0 {
		goto a
	}
U:
	if d&32 == 0 {
		goto Y
	}
	bL = 8556061
	bM = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if bM == 0 {
		bQ = bL
		goto Z
	}
	aD = c + 1
	l = bL
	aE = 8
	aF = bM
aa:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	L = aF & 255
	aG = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	if aG == 0 {
		N = l
		O = L
		goto l
	}
	if aE == 0 {
		N = l
		O = L
		goto l
	}
	if aF&255 == aG {
		goto ab
	}
	m.StepsLeft = a - 1
	dd = Fn7086(m, L)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	de = Fn7086(m, aG)
	b = m.M
	a = m.StepsLeft
	if dd != de {
		N = l
		O = L
		goto l
	}
ab:
	bN = 1
	bO = l + bN
	bP = int32(*(*uint8)(unsafe.Add(b, uint32(aD))))
	if bP != 0 {
		aD = aD + bN
		l = bO
		aE = aE + -1
		aF = bP
		goto aa
	}
	bQ = bO
Z:
	N = bQ
	O = 0
l:
	m.StepsLeft = a - 1
	df = Fn7086(m, O)
	b = m.M
	a = m.StepsLeft
	dg = int32(*(*uint8)(unsafe.Add(b, uint32(N))))
	m.StepsLeft = a - 1
	dh = Fn7086(m, dg)
	b = m.M
	a = m.StepsLeft
	if df-dh == 0 {
		goto a
	}
Y:
	if d&64 == 0 {
		goto ac
	}
	bR = 8556094
	bS = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if bS == 0 {
		bW = bR
		goto ad
	}
	aH = c + 1
	n = bR
	aI = 9
	aJ = bS
ae:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	P = aJ & 255
	aK = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	if aK == 0 {
		Q = n
		R = P
		goto m
	}
	if aI == 0 {
		Q = n
		R = P
		goto m
	}
	if aJ&255 == aK {
		goto af
	}
	m.StepsLeft = a - 1
	di = Fn7086(m, P)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	dj = Fn7086(m, aK)
	b = m.M
	a = m.StepsLeft
	if di != dj {
		Q = n
		R = P
		goto m
	}
af:
	bT = 1
	bU = n + bT
	bV = int32(*(*uint8)(unsafe.Add(b, uint32(aH))))
	if bV != 0 {
		aH = aH + bT
		n = bU
		aI = aI + -1
		aJ = bV
		goto ae
	}
	bW = bU
ad:
	Q = bW
	R = 0
m:
	m.StepsLeft = a - 1
	dk = Fn7086(m, R)
	b = m.M
	a = m.StepsLeft
	dl = int32(*(*uint8)(unsafe.Add(b, uint32(Q))))
	m.StepsLeft = a - 1
	dm = Fn7086(m, dl)
	b = m.M
	a = m.StepsLeft
	if dk-dm == 0 {
		goto a
	}
ac:
	if d&128 == 0 {
		goto ag
	}
	bX = 8556049
	bY = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if bY == 0 {
		b2 = bX
		goto ah
	}
	aL = c + 1
	o = bX
	aM = 6
	aN = bY
ai:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	S = aN & 255
	aO = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	if aO == 0 {
		T = o
		U = S
		goto n
	}
	if aM == 0 {
		T = o
		U = S
		goto n
	}
	if aN&255 == aO {
		goto aj
	}
	m.StepsLeft = a - 1
	dn = Fn7086(m, S)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	do = Fn7086(m, aO)
	b = m.M
	a = m.StepsLeft
	if dn != do {
		T = o
		U = S
		goto n
	}
aj:
	bZ = 1
	b0 = o + bZ
	b1 = int32(*(*uint8)(unsafe.Add(b, uint32(aL))))
	if b1 != 0 {
		aL = aL + bZ
		o = b0
		aM = aM + -1
		aN = b1
		goto ai
	}
	b2 = b0
ah:
	T = b2
	U = 0
n:
	m.StepsLeft = a - 1
	dp = Fn7086(m, U)
	b = m.M
	a = m.StepsLeft
	dq = int32(*(*uint8)(unsafe.Add(b, uint32(T))))
	m.StepsLeft = a - 1
	dr = Fn7086(m, dq)
	b = m.M
	a = m.StepsLeft
	if dp-dr == 0 {
		goto a
	}
ag:
	if d&256 == 0 {
		goto ak
	}
	b3 = 8556041
	b4 = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if b4 == 0 {
		b8 = b3
		goto al
	}
	aP = c + 1
	p = b3
	aQ = 6
	aR = b4
am:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	V = aR & 255
	aS = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	if aS == 0 {
		W = p
		X = V
		goto o
	}
	if aQ == 0 {
		W = p
		X = V
		goto o
	}
	if aR&255 == aS {
		goto an
	}
	m.StepsLeft = a - 1
	ds = Fn7086(m, V)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	dt = Fn7086(m, aS)
	b = m.M
	a = m.StepsLeft
	if ds != dt {
		W = p
		X = V
		goto o
	}
an:
	b5 = 1
	b6 = p + b5
	b7 = int32(*(*uint8)(unsafe.Add(b, uint32(aP))))
	if b7 != 0 {
		aP = aP + b5
		p = b6
		aQ = aQ + -1
		aR = b7
		goto am
	}
	b8 = b6
al:
	W = b8
	X = 0
o:
	m.StepsLeft = a - 1
	du = Fn7086(m, X)
	b = m.M
	a = m.StepsLeft
	dv = int32(*(*uint8)(unsafe.Add(b, uint32(W))))
	m.StepsLeft = a - 1
	dw = Fn7086(m, dv)
	b = m.M
	a = m.StepsLeft
	if du-dw == 0 {
		goto a
	}
ak:
	if d&512 == 0 {
		goto ao
	}
	b9 = 8556079
	ca = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if ca == 0 {
		ce = b9
		goto ap
	}
	aT = c + 1
	q = b9
	aU = 7
	aV = ca
aq:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	Y = aV & 255
	aW = int32(*(*uint8)(unsafe.Add(b, uint32(q))))
	if aW == 0 {
		Z = q
		aa = Y
		goto p
	}
	if aU == 0 {
		Z = q
		aa = Y
		goto p
	}
	if aV&255 == aW {
		goto ar
	}
	m.StepsLeft = a - 1
	dx = Fn7086(m, Y)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	dy = Fn7086(m, aW)
	b = m.M
	a = m.StepsLeft
	if dx != dy {
		Z = q
		aa = Y
		goto p
	}
ar:
	cb = 1
	cc = q + cb
	cd = int32(*(*uint8)(unsafe.Add(b, uint32(aT))))
	if cd != 0 {
		aT = aT + cb
		q = cc
		aU = aU + -1
		aV = cd
		goto aq
	}
	ce = cc
ap:
	Z = ce
	aa = 0
p:
	m.StepsLeft = a - 1
	dz = Fn7086(m, aa)
	b = m.M
	a = m.StepsLeft
	dA = int32(*(*uint8)(unsafe.Add(b, uint32(Z))))
	m.StepsLeft = a - 1
	dB = Fn7086(m, dA)
	b = m.M
	a = m.StepsLeft
	if dz-dB == 0 {
		goto a
	}
ao:
	if d&1024 == 0 {
		goto c
	}
	cf = 8533576
	cg = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if cg == 0 {
		ck = cf
		goto as
	}
	aX = c + 1
	r = cf
	aY = 2
	aZ = cg
at:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ab = aZ & 255
	a0 = int32(*(*uint8)(unsafe.Add(b, uint32(r))))
	if a0 == 0 {
		ac = r
		ad = ab
		goto q
	}
	if aY == 0 {
		ac = r
		ad = ab
		goto q
	}
	if aZ&255 == a0 {
		goto au
	}
	m.StepsLeft = a - 1
	dC = Fn7086(m, ab)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	dD = Fn7086(m, a0)
	b = m.M
	a = m.StepsLeft
	if dC != dD {
		ac = r
		ad = ab
		goto q
	}
au:
	ch = 1
	ci = r + ch
	cj = int32(*(*uint8)(unsafe.Add(b, uint32(aX))))
	if cj != 0 {
		aX = aX + ch
		r = ci
		aY = aY + -1
		aZ = cj
		goto at
	}
	ck = ci
as:
	ac = ck
	ad = 0
q:
	m.StepsLeft = a - 1
	dE = Fn7086(m, ad)
	b = m.M
	a = m.StepsLeft
	dF = int32(*(*uint8)(unsafe.Add(b, uint32(ac))))
	m.StepsLeft = a - 1
	dG = Fn7086(m, dF)
	b = m.M
	a = m.StepsLeft
	if dE-dG != 0 {
		goto c
	}
a:
	dH = *(*int32)(unsafe.Add(b, uint32(u)+12))
	cl = 4
	dI = *(*int32)(unsafe.Add(b, uint32(f+cl)))
	dJ = int32(*(*uint8)(unsafe.Add(b, uint32(dH+dI+cl))))
	if dJ != 1 {
		goto c
	}
	cm = c
av:
	m.StepsLeft = a - 1
	dK = Fn3493(m, l1, cm)
	b = m.M
	a = m.StepsLeft
	dL = m.ExcPending
	if dL != 0 {
		goto b
	}
c:
	f = f + 8
	ai = ai + 1
	goto C
f:
	cN = *(*int32)(unsafe.Add(b, uint32(f)))
	cm = cN
	goto av
D:
	cH = *(*int32)(unsafe.Add(b, uint32(u)+12))
	cI = *(*int32)(unsafe.Add(b, uint32(f+4)))
	bg = cH + cI
	cJ = int32(*(*uint8)(unsafe.Add(b, uint32(bg+5))))
	cK = int32(*(*int8)(unsafe.Add(b, uint32(t))))
	if cJ != cK {
		goto c
	}
	cL = int32(*(*uint8)(unsafe.Add(b, uint32(bg+6))))
	cM = int32(*(*int8)(unsafe.Add(b, uint32(t)+1)))
	if cL != cM {
		goto c
	}
	goto f
	goto f
}
func Fn1109(m *base.Module, l0 float64, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ah, c, ai, z, h, d, aj, ak, L, A, al, N, am, q, an, B int32
	var r, i, O, C, ao, D, s, E, F, e, ap, G, H, P, t, Q int32
	var u, R, S, T, j, U, aq, V, W, I, v, J, w, x, X, f int32
	var g, k, l, Y, ar, y, Z, n, as, o, K, at, au, av, aa, aw int32
	var p, ax, ab, ay int32
	var ac, ad, ae float64
	var af, ag int64
	ah = m.G0
	c = ah - 48
	m.G0 = c
	if base.F64_lt(l0, float64(0)) != 0 {
		goto h
	}
	ac = l0
i:
	m.StepsLeft = b - 1
	ad = Fn1065(m, ac, l1, 1)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = ad
	z = 0
	if z < l1 {
		goto j
	}
	h = z
k:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = h
	m.StepsLeft = b - 1
	d = Fn5314(m, 0, 8530540, c+32)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if d == 0 {
		p = z
		goto b
	}
	ak = int32(*(*int8)(unsafe.Add(a, uint32(d)+16)))
	if uint32(ak+-48) <= 9 {
		goto l
	}
	p = d
b:
	m.G0 = c + 48
	m.StepsLeft = b
	return p
h:
	ac = base.F64_neg(l0)
	goto i
a:
	m.StepsLeft = b
	return 0
j:
	h = l1
	goto k
m:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l3
	ab = 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ab
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(c))) = 8471129
	m.StepsLeft = b - 1
	Fn5345(m, ab, 8558695, c)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = l5
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = O
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 8471129
	m.StepsLeft = b - 1
	Fn5345(m, 1, 8558695, c+16)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	L = 1
	if l1 < L {
		goto e
	}
	A = d + 16
	m.StepsLeft = b - 1
	al = Fn7216(m, A, 8558090)
	a = m.M
	b = m.StepsLeft
	N = A + al
	am = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if am != 0 {
		goto o
	}
	q = 0
p:
	if q == 0 {
		goto e
	}
	B = 0
	r = q
	i = q - A
q:
	if l4 == 0 {
		C = i
		goto r
	}
	O = base.I32_div_u_s(i+-1, int32(3))
	af = base.I64_extend_i32_u(O)*base.I64_extend_i32_u(l5) + base.I64_extend_i32_u(i)
	if 4294967296 <= uint64(af) {
		goto n
	}
	C = base.I32_wrap_i64(af)
r:
	ao = base.B2i32(l1 < 1)
	if l1 < 1 {
		s = C
		goto f
	}
	D = C + h
	if l2 == 0 {
		s = D
		goto f
	}
	ag = base.I64_extend_i32_u(D) + base.I64_extend_i32_u(l3)
	if 4294967296 <= uint64(ag) {
		goto m
	}
	s = base.I32_wrap_i64(ag)
f:
	ae = float64(0)
	E = base.F64_lt(l0, ae) & base.F64_ne(ad, ae)
	F = s + E
	m.StepsLeft = b - 1
	e = Fn5415(m, F&-8+24)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	G = 0
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = G
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	H = e + F
	*(*uint8)(unsafe.Add(a, uint32(H)+16)) = uint8(G)
	P = *(*int32)(unsafe.Add(a, uint32(d)+12))
	t = P + 15
	if ao == G {
		goto s
	}
	w = H + 15
	x = t
d:
	X = 0
	f = w
	g = x
	k = X
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = 0
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Y = f + l
	if g+l < 16 {
		goto g
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(d+g+l))))
	*(*uint8)(unsafe.Add(a, uint32(Y))) = uint8(ar)
	y = l + -1
	if l4 == 0 {
		l = y
		goto t
	}
	Z = f + y
	n = k + 1
	as = base.I32_rem_u_s(n, int32(3))
	o = g + y
	if o == 15 {
		f = Z
		g = o
		k = n
		goto c
	}
	if as != 0 {
		f = Z
		g = o
		k = n
		goto c
	}
	K = f + (X - l5) + y
	if l5 == 0 {
		f = K
		g = o
		k = n
		goto c
	}
	base.MemoryCopy(m, K+1, l4, l5)
	f = K
	g = o
	k = n
	goto c
e:
	an = *(*int32)(unsafe.Add(a, uint32(d)+12))
	B = L
	r = 0
	i = an
	goto q
o:
	q = N
	goto p
s:
	Q = 0
	u = d + t - r
	R = h - u
	if uint32(h) < uint32(R) {
		goto u
	}
	S = R
v:
	if B != 0 {
		goto w
	}
	T = S
x:
	j = 0
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	U = H + j
	if Q-T == j {
		goto z
	}
	aq = 48
	*(*uint8)(unsafe.Add(a, uint32(U+15))) = uint8(aq)
	j = j + -1
	goto y
u:
	S = Q
	goto v
w:
	T = h
	goto x
z:
	if B == 0 {
		goto A
	}
	I = U + 15
	v = t
B:
	if l2 == 0 {
		w = I
		x = v
		goto d
	}
	J = I - l3
	if l3 == 0 {
		w = J
		x = v
		goto d
	}
	base.MemoryCopy(m, J+1, l2, l3)
	w = J
	x = v
	goto d
A:
	V = e + (s + r + E - P - d) + j
	if u == 0 {
		goto C
	}
	W = 1
	base.MemoryCopy(m, V+W, r+W, u)
C:
	I = V
	v = t + (u ^ -1)
	goto B
g:
	if E == 0 {
		goto D
	}
	at = 45
	*(*uint8)(unsafe.Add(a, uint32(Y))) = uint8(at)
D:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = F
	au = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if au&64 != 0 {
		p = e
		goto b
	}
	av = *(*int32)(unsafe.Add(a, uint32(d)))
	aa = av + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aa
	if aa != 0 {
		p = e
		goto b
	}
	m.StepsLeft = b - 1
	Fn5416(m, d)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	p = e
	goto b
	goto g
}
func Fn1335(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var g, W, b, r, A, B, X, j, s, C, Y, Z, t, D, E, aa int32
	var ab, u, F, G, ac, v, ad, ae, H, af, ag, ah, k, l, n, o int32
	var p, ai, aj, ak, al, am, I, an, h, w, ao, ap, J, d, x, q int32
	var K, aq, ar, as, L, N, e, y, at, O, au, P, Q, av, aw, ax int32
	var ay, az, aA, aB, aC, aD, aE, R, aF, aG, aH, aI, f, aJ, i, S int32
	var aK, z, aL, T, aM, U, V int32
	_ = ay
	g = 0
	W = m.G0
	b = W - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = g
	base.MemoryFill(m, b+24, g, int32(48))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = g
	A = -4
	if uint32(A) < uint32(r+A) {
		goto j
	}
	B = 1
	m.StepsLeft = c - 1
	Fn3420(m, B, 3)
	a = m.M
	c = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	j = 0
	k = j
	l = j
	n = B
	o = j
	p = j
c:
	m.StepsLeft = c - 1
	Fn3421(m, n, k, l, p, o)
	a = m.M
	c = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
d:
	m.G0 = b + 128
	m.StepsLeft = c
	return
b:
	aj = *(*int32)(unsafe.Add(a, uint32(s)))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+24))
	if ak != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(l1))) = 10170688
	goto d
j:
	s = l0 + 48
	C = 9
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if Y == 7 {
		goto l
	}
	k = 1
	l = g
	n = C
	o = s
	p = 6
	goto c
a:
	m.StepsLeft = c
	return
l:
	if r == 1 {
		goto b
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if Z != 1 {
		goto m
	}
	t = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = t
n:
	m.StepsLeft = c - 1
	Fn3458(m, b+4)
	a = m.M
	c = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if r != 3 {
		goto b
	}
	v = l0 + 80
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if ad != 4 {
		goto o
	}
	ae = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ae
	goto b
m:
	D = l0 + 64
	E = 0
	m.StepsLeft = c - 1
	aa = Fn3457(m, D, E, b+24, b+4, E, b+96)
	a = m.M
	c = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa == 0 {
		goto n
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if u != 0 {
		goto p
	}
	F = 13
q:
	if u != 0 {
		goto r
	}
	G = 9
s:
	k = 2
	l = u
	n = G
	o = D
	p = F
	goto c
p:
	F = 0
	goto q
r:
	G = 12
	goto s
o:
	H = 3
	m.StepsLeft = c - 1
	af = Fn3446(m, v, b+76, H)
	a = m.M
	c = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af != 0 {
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(b)+96))
	k = H
	l = ah
	n = C
	o = v
	p = 0
	goto c
k:
	m.StepsLeft = c - 1
	al = Fn5200(m)
	a = m.M
	c = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = al
	I = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if I != 0 {
		goto t
	}
	h = g
f:
	w = *(*int32)(unsafe.Add(a, uint32(s)))
	ao = *(*int32)(unsafe.Add(a, uint32(w)+20))
	ap = *(*int32)(unsafe.Add(a, uint32(w)+16))
	J = 0
	d = ap
	x = ao
	q = J
	K = J
u:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if x == 0 {
		goto d
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(w)+8)))
	if aq&4 == 0 {
		goto v
	}
	L = d + 16
	N = q + 1
	e = K
	y = q
w:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if at == 0 {
		goto e
	}
	if I == 0 {
		goto x
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if O == 0 {
		goto y
	}
	if e != 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = y
	Q = 4
A:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = Q
	if O == 2 {
		goto B
	}
y:
	av = *(*int32)(unsafe.Add(a, uint32(d)))
	aw = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = av
B:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = b + 96
	m.StepsLeft = c - 1
	ay = Fn4816(m, b+24, b+4)
	a = m.M
	c = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, _consts[58]))
	if aA != 0 {
		goto d
	}
	m.StepsLeft = c - 1
	aB = Fn1336(m, b+80)
	a = m.M
	c = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if aB != 0 {
		goto g
	}
e:
	d = L
	x = x + -1
	q = N
	K = e
	goto u
t:
	an = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b + 80
	if an == 1 {
		*(*int32)(unsafe.Add(a, uint32(b)+60)) = 2
		h = b + 112
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 1
	h = b + 96
	goto f
v:
	ar = *(*int32)(unsafe.Add(a, uint32(d)+20))
	as = *(*int32)(unsafe.Add(a, uint32(d)+16))
	L = d + 24
	N = q
	e = ar
	y = as
	goto w
g:
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	if e == 0 {
		goto C
	}
	m.StepsLeft = c - 1
	aF = Fn5228(m, R, e, d)
	a = m.M
	c = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	f = aF
D:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	if aJ == 0 {
		goto h
	}
	i = *(*int32)(unsafe.Add(a, uint32(f)))
	S = *(*int32)(unsafe.Add(a, uint32(i)))
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if aK != 10 {
		goto i
	}
	if S != 1 {
		goto i
	}
	z = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(i)+12))
	T = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = T
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = aL
	*(*int32)(unsafe.Add(a, uint32(f))) = z
	if T&65280 == 0 {
		goto h
	}
	aM = *(*int32)(unsafe.Add(a, uint32(z)))
	U = aM
	V = z
E:
	*(*int32)(unsafe.Add(a, uint32(V))) = U + 1
h:
	goto e
x:
	m.StepsLeft = c - 1
	aD = Fn5140(m, d)
	a = m.M
	c = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if aD == 0 {
		goto e
	}
	goto g
z:
	*(*int32)(unsafe.Add(a, uint32(h))) = e
	au = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if au&64 != 0 {
		goto F
	}
	P = 262
G:
	Q = P
	goto A
F:
	P = 6
	goto G
C:
	m.StepsLeft = c - 1
	aH = Fn5239(m, R, y, d)
	a = m.M
	c = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	f = aH
	goto D
i:
	U = S
	V = i
	goto E
}
func Fn1360(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var P, c, A, Q, h, R, t, S, B, T, U, u, V, C, W, X int32
	var i, Y, f, Z, v, j, aa, D, E, w, x, F, G, ab, ac, H int32
	var k, I, l, J, ad, g, ae, af, y, ag, K, ah, n, L, ai, aj int32
	var ak, al, am, an, ao, ap, aq, ar, as, N, O, o, p, q, r, s int32
	var at int32
	var au, av, d, e, aw, ax, z, ay float64
	var az, aA, aB, aC int64
	P = m.G0
	c = P - 48
	m.G0 = c
	A = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if A&-2 == 2 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn3420(m, 2, 3)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	h = 0
	o = 1
	p = h
	q = h
	r = h
	s = h
d:
	m.StepsLeft = b - 1
	Fn3421(m, o, s, q, p, r)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
b:
	m.G0 = c + 48
	m.StepsLeft = b
	return
h:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	t = l0 + 48
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if S != 5 {
		goto i
	}
	au = *(*float64)(unsafe.Add(a, uint32(t)))
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = au
j:
	u = l0 + 64
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if V != 5 {
		goto k
	}
	av = *(*float64)(unsafe.Add(a, uint32(u)))
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = av
l:
	if A != 2 {
		goto m
	}
	g = 0
e:
	d = *(*float64)(unsafe.Add(a, uint32(c)+40))
	if base.I64_reinterpret_f64(d)&9223372036854775807 < 9218868437227405312 {
		goto n
	}
	m.StepsLeft = b - 1
	Fn3433(m, 1, 8480497, 0)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return
f:
	o = 9
	p = 20
	q = 0
	r = N
	s = O
	goto d
i:
	B = 1
	m.StepsLeft = b - 1
	T = Fn3449(m, t, c+40, B)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T == 0 {
		N = t
		O = B
		goto f
	}
	goto j
k:
	C = 2
	m.StepsLeft = b - 1
	W = Fn3449(m, u, c+32, C)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W == 0 {
		N = u
		O = C
		goto f
	}
	goto l
n:
	e = *(*float64)(unsafe.Add(a, uint32(c)+32))
	if base.I64_reinterpret_f64(e)&9223372036854775807 < 9218868437227405312 {
		goto o
	}
	m.StepsLeft = b - 1
	Fn3433(m, 2, 8480497, 0)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto b
g:
	if y != 0 {
		goto p
	}
	o = 9
	p = 18
	q = Y
	r = i
	s = 3
	goto d
q:
	af = *(*int32)(unsafe.Add(a, _consts[59]))
	y = af
	goto g
m:
	i = l0 + 80
	Y = 0
	f = *(*int32)(unsafe.Add(a, _consts[59]))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if Z != 8 {
		y = f
		goto g
	}
	v = *(*int32)(unsafe.Add(a, uint32(i)))
	if f == 0 {
		g = v
		goto e
	}
	j = *(*int32)(unsafe.Add(a, uint32(v)+16))
	if j == f {
		g = v
		goto e
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	if aa&1 == 0 {
		goto r
	}
	D = *(*int32)(unsafe.Add(a, uint32(j)+268))
	if D != 0 {
		goto s
	}
	J = 0
t:
	if J == 0 {
		goto q
	}
	ad = *(*int32)(unsafe.Add(a, uint32(i)))
	g = ad
	goto e
c:
	J = l
	goto t
r:
	H = j
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = *(*int32)(unsafe.Add(a, uint32(H)+8))
	I = base.B2i32(k == f)
	if k == f {
		l = I
		goto c
	}
	if k != 0 {
		H = k
		goto u
	}
	l = I
	goto c
s:
	E = D + 1
	w = 0
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = E + -1
	F = 0
	G = base.B2i32(x != F)
	if x == F {
		l = G
		goto c
	}
	ab = *(*int32)(unsafe.Add(a, uint32(j)+284))
	ac = *(*int32)(unsafe.Add(a, uint32(ab+w)))
	if ac != f {
		E = x
		w = w + 4
		goto v
	}
	l = G
	goto c
p:
	ag = *(*int32)(unsafe.Add(a, uint32(y)+4))
	K = 3
	o = K
	p = 0
	q = ag + 16
	r = i
	s = K
	goto d
o:
	n = R + -16
	if g == 0 {
		goto w
	}
	L = *(*int32)(unsafe.Add(a, uint32(g)+32))
	ai = int32(*(*int8)(unsafe.Add(a, uint32(L)+16)))
	aj = *(*int32)(unsafe.Add(a, uint32(L)+12))
	switch base.I32_rotl(ai+aj+-77, int32(31)) {
	default:
	case 1:
		goto x
	case 2, 3, 4:
		goto y
	case 5:
		goto z
	case 6:
		goto A
	}
w:
	if base.F64_le(e, d) == 0 {
		goto B
	}
	m.StepsLeft = b - 1
	Fn3433(m, 2, 8560690, 0)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto b
B:
	aC = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(c))) = aC
	m.StepsLeft = b - 1
	ay = Fn1168(m, c, d, e)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(l1))) = ay
	goto b
y:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	if base.F64_le(e, d) == 0 {
		goto C
	}
	m.StepsLeft = b - 1
	Fn3433(m, 2, 8560690, 0)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto b
A:
	if base.F64_le(e, d) == 0 {
		goto D
	}
	m.StepsLeft = b - 1
	Fn3433(m, 2, 8560690, 0)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto b
x:
	if base.F64_lt(e, d) == 0 {
		goto E
	}
	m.StepsLeft = b - 1
	Fn3433(m, 2, 8560638, 0)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto b
E:
	az = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = az
	m.StepsLeft = b - 1
	aw = Fn1171(m, c+8, d, e)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(l1))) = aw
	goto b
D:
	aA = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aA
	m.StepsLeft = b - 1
	ax = Fn1172(m, c+16, d, e)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(l1))) = ax
	goto b
C:
	aB = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aB
	m.StepsLeft = b - 1
	z = Fn1173(m, c+24, d, e)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(l1))) = z
	if base.F64_eq(z, z) != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn5355(m, 8558459, 0)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn1418(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var X, c, n, Y, t, Z, aa, ab, E, ac, F, G, H, ad, ae, af int32
	var u, g, ag, v, ah, ai, aj, I, J, ak, al, am, w, o, K, L int32
	var d, x, e, N, O, P, p, Q, an, ao, q, y, ap, aq, r, h int32
	var ar, as, R, at, au, i, z, A, av, s, j, B, f, aw, ax, ay int32
	var k, az, S, T, aA, l, aB, U, C, V, W, aC, D, aD int32
	X = m.G0
	c = X - 304
	m.G0 = c
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if Y == 6 {
		F = l1
		G = n
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = n
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = t
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = Z
	if t&65280 == 0 {
		E = t
		goto f
	}
	aa = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = aa + 1
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(c)+40)))
	E = ab
f:
	if E&255 != 6 {
		goto g
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)+32))
	F = c + 32
	G = ac
e:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = G
	u = F
h:
	g = *(*int32)(unsafe.Add(a, uint32(l2)))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if ag != 6 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
	w = l2
	o = g
c:
	K = 16
	L = o + K
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	x = d + K
	e = *(*int32)(unsafe.Add(a, uint32(d)+12))
	N = x + e
	O = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if O != 1 {
		goto j
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	p = 0
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if e != p {
		goto l
	}
	i = N
m:
	z = e + d + 17
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A = z + -1
	if A != i {
		goto o
	}
	s = i
	j = i
	B = e
d:
	f = s - j
	if B != f {
		goto p
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if aw&64 != 0 {
		l = d
		goto b
	}
	ax = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = ax + 1
	l = d
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l
	aB = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if aB&64 != 0 {
		goto q
	}
	U = 262
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = U
	C = w
s:
	if u != c+32 {
		D = C
		goto t
	}
	V = u
	W = C
u:
	m.StepsLeft = b - 1
	Fn5095(m, V)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	D = W
t:
	if D != c+16 {
		goto v
	}
	m.StepsLeft = b - 1
	Fn5095(m, D)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
v:
	m.G0 = c + 304
	m.StepsLeft = b
	return
g:
	H = c + 32
	m.StepsLeft = b - 1
	ad = Fn3454(m, H, c+12, 1)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad != 0 {
		u = H
		goto h
	}
	m.StepsLeft = b - 1
	Fn3429(m, 1, 4, c+32)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af == 0 {
		V = c + 32
		W = l2
		goto u
	}
a:
	m.StepsLeft = b
	return
w:
	m.StepsLeft = b - 1
	Fn3429(m, 2, 4, c+16)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	C = c + 16
	goto s
i:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = g
	v = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = v
	ah = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ah
	if v&65280 == 0 {
		I = v
		goto x
	}
	ai = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = ai + 1
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	I = aj
x:
	if I&255 == 6 {
		J = *(*int32)(unsafe.Add(a, uint32(c)+16))
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = J
		w = c + 16
		o = J
		goto c
	}
	m.StepsLeft = b - 1
	ak = Fn3454(m, c+16, c+8, 2)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak == 0 {
		goto w
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)+8))
	w = c + 16
	o = am
	goto c
j:
	m.StepsLeft = b - 1
	Fn1415(m, L, O, c+48)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	q = x
	y = e
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if y != 0 {
		goto z
	}
	r = N
A:
	h = e + d + 15
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if h+1 != r {
		goto C
	}
	R = r
D:
	at = *(*int32)(unsafe.Add(a, uint32(d)+12))
	s = R
	j = r
	B = at
	goto d
l:
	Q = x + p
	an = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if an != P&255 {
		i = Q
		goto m
	}
	p = p + 1
	goto k
E:
	q = q + 1
	y = y + -1
	goto y
z:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(c+48+ap))))
	if aq != 0 {
		goto E
	}
	r = q
	goto A
F:
	R = h + 1
	goto D
C:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(ar+(c+48)))))
	if as != 0 {
		h = h + -1
		goto B
	}
	goto F
G:
	s = A
	j = i
	B = e
	goto d
o:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(z+-2))))
	if av == P&255 {
		z = A
		goto n
	}
	goto G
p:
	if s == j {
		ay = *(*int32)(unsafe.Add(a, _consts[60]))
		l = ay
		goto b
	}
	m.StepsLeft = b - 1
	k = Fn5415(m, f&-8+24)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = f
	S = 0
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = S
	*(*int64)(unsafe.Add(a, uint32(k))) = 94489280513
	T = k + 16
	if f == S {
		goto H
	}
	base.MemoryCopy(m, T, j, f)
H:
	aA = 0
	*(*uint8)(unsafe.Add(a, uint32(T+f))) = uint8(aA)
	l = k
	goto b
q:
	U = 6
	goto r
}
func Fn1440(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aB, c, J, K, L, aC, N, w, aD, O, P, aE, aF, Q, R, f int32
	var x, aG, aH, S, aI, aJ, T, U, V, W, X, Y, Z, aK, o, aL int32
	var aM, aN, aa, aO, d, aP, y, z, ab, ac, aQ, p, ad, aR, q, ae int32
	var aS, aT, aU, aV, aW, aX, aY, aZ, af, i, a0, a1, a2, a3, a4, ag int32
	var a5, ah, a6, a7, k, ai, aj, A, ak, al, a8, r, a9, e, ba, am int32
	var bb, bc, l, an, B, ao, C, ap, aq, bd, D, ar, be, n, bf, bg int32
	var as, bh, bi, at, g, E, j, F, bj, au, s, G, bk, bl, t, H int32
	var bm, bn, u, av, h, aw, ax, ay, bo, I, az, bp, v, bq, br, aA int32
	var bs int32
	var bt, bu int64
	aB = m.G0
	c = aB - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 15
	J = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	K = -3
	if uint32(K) < uint32(J+K) {
		goto n
	}
	L = 1
	m.StepsLeft = b - 1
	Fn3420(m, L, 2)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	N = 0
	T = L
	U = N
	V = N
o:
	W = T
	X = 0
	Y = U
	Z = V
p:
	m.StepsLeft = b - 1
	Fn3421(m, W, Y, 0, X, Z)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
g:
	m.G0 = c + 32
	m.StepsLeft = b
	return
c:
	o = R + 16
	aL = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	aM = Fn5200(m)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 775
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aM
	aa = aL & 2
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if aO&1 == 0 {
		goto q
	}
	m.StepsLeft = b - 1
	d = Fn5426(m, o, f)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if f != 0 {
		goto r
	}
b:
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if aX == 0 {
		goto s
	}
	m.StepsLeft = b - 1
	Fn3481(m, c+16, 8486422, 7, d)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
s:
	m.StepsLeft = b - 1
	Fn5416(m, d)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
q:
	if aa == 0 {
		goto t
	}
	af = 0
	m.StepsLeft = b - 1
	i = Fn1434(m, o, f, af, af)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if a1&64 != 0 {
		goto u
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = a2 + 1
u:
	m.StepsLeft = b - 1
	Fn3480(m, c+16, 8486530, 8, i)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if a4&4 != 0 {
		k = i
		goto h
	}
	e = i
d:
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if ba&8 == 0 {
		goto v
	}
	if aa != 0 {
		l = e
		goto i
	}
	if e != 0 {
		l = e
		goto i
	}
	am = 0
	m.StepsLeft = b - 1
	bb = Fn1434(m, o, f, am, am)
	a = m.M
	b = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	l = bb
i:
	an = 16
	B = l + an
	ao = *(*int32)(unsafe.Add(a, uint32(l)+12))
	C = ao
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if C != 0 {
		goto x
	}
	D = 0
y:
	if D != 0 {
		goto z
	}
	ar = ao
A:
	m.StepsLeft = b - 1
	Fn3482(m, c+an, 8486586, 8, B, ar)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	n = l
B:
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(n)+4)))
	if bf&64 != 0 {
		goto j
	}
	bg = *(*int32)(unsafe.Add(a, uint32(n)))
	as = bg + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = as
	if as != 0 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn5416(m, n)
	a = m.M
	b = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
j:
	bi = *(*int32)(unsafe.Add(a, uint32(c)+12))
	at = base.B2i32(bi == 15)
C:
	g = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if at == 0 {
		goto D
	}
	bt = *(*int64)(unsafe.Add(a, uint32(c)+20))
	*(*int64)(unsafe.Add(a, uint32(l1)+4)) = bt
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	goto g
n:
	w = l0 + 48
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if aD != 6 {
		goto E
	}
	Q = w
F:
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	f = *(*int32)(unsafe.Add(a, uint32(R)+12))
	if J == 1 {
		goto c
	}
	x = l0 + 64
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if aG != 4 {
		goto G
	}
	aH = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aH
	goto c
a:
	m.StepsLeft = b
	return
E:
	O = c + 16
	P = 1
	m.StepsLeft = b - 1
	aE = Fn3453(m, w, O, P)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if aE != 0 {
		Q = O
		goto F
	}
	W = 9
	X = 4
	Y = P
	Z = w
	goto p
G:
	S = 2
	m.StepsLeft = b - 1
	aI = Fn3446(m, x, c+12, S)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if aI != 0 {
		goto c
	}
	T = 9
	U = S
	V = x
	goto o
r:
	y = d + f
	z = 0
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ab = y + -1 + z
	if uint32(ab) < uint32(d) {
		goto I
	}
	ac = z + -1
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if aQ == 47 {
		z = ac
		goto H
	}
	p = ac
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ad = y + p
	if uint32(ad) < uint32(d) {
		goto K
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	if aR != 47 {
		goto L
	}
	q = p
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ae = y + q
	if uint32(ae) < uint32(d) {
		goto N
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	if aS != 47 {
		goto O
	}
	q = q + -1
	goto M
I:
	aW = 47
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(aW)
	goto b
O:
	aV = 0
	*(*uint8)(unsafe.Add(a, uint32(f+q+d+1))) = uint8(aV)
	goto b
N:
	aU = 47
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(aU)
	goto b
K:
	aT = 46
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(aT)
	goto b
L:
	p = p + -1
	goto J
h:
	ai = k + 16
	aj = *(*int32)(unsafe.Add(a, uint32(k)+12))
	A = aj
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if A != 0 {
		goto Q
	}
	r = 0
R:
	if r == 0 {
		e = k
		goto d
	}
	m.StepsLeft = b - 1
	Fn3482(m, c+16, 8455573, 9, r+1, aj+(r-ai^-1))
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	e = k
	goto d
t:
	ag = 0
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if a5&4 == ag {
		e = ag
		goto d
	}
	ah = 0
	m.StepsLeft = b - 1
	a6 = Fn1434(m, o, f, ah, ah)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	k = a6
	goto h
S:
	r = al
	goto R
Q:
	ak = A + -1
	al = ak + ai
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	if a8 != 46 {
		A = ak
		goto P
	}
	goto S
v:
	if e != 0 {
		n = e
		goto B
	}
	at = 0
	goto C
T:
	D = aq
	goto y
x:
	ap = C + -1
	aq = ap + B
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	if bd != 46 {
		C = ap
		goto w
	}
	goto T
z:
	ar = D - B
	goto A
D:
	E = *(*int32)(unsafe.Add(a, uint32(g)+20))
	j = *(*int32)(unsafe.Add(a, uint32(g+32)))
	if uint32(j) < uint32(E) {
		goto U
	}
	F = j
V:
	bj = *(*int32)(unsafe.Add(a, uint32(g)+8))
	au = bj & 4
	if au == 0 {
		goto W
	}
	s = j
	G = j<<4 | 8
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if F == s {
		goto e
	}
	bk = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(bk+G))))
	if bl != 0 {
		u = s
		goto k
	}
	s = s + 1
	G = G + 16
	goto X
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aA
	m.StepsLeft = b - 1
	Fn5095(m, c+16)
	a = m.M
	b = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	goto g
Y:
	br = *(*int32)(unsafe.Add(a, _consts[60]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = br
	aA = 6
	goto l
f:
	if h == 0 {
		goto Y
	}
	aw = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if aw&65280 == 0 {
		v = h
		goto m
	}
	if aw&255 != 10 {
		I = h
		goto Z
	}
	ax = *(*int32)(unsafe.Add(a, uint32(h)))
	ay = ax + 8
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(ax)+17)))
	if bo == 0 {
		v = ay
		goto m
	}
	I = ay
Z:
	az = *(*int32)(unsafe.Add(a, uint32(I)))
	bp = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(az))) = bp + 1
	v = I
m:
	bq = *(*int32)(unsafe.Add(a, uint32(v)+8))
	bu = *(*int64)(unsafe.Add(a, uint32(v)))
	*(*int64)(unsafe.Add(a, uint32(l1))) = bu
	aA = bq
	goto l
U:
	F = E
	goto V
e:
	h = 0
	goto f
k:
	if uint32(E) <= uint32(u) {
		goto e
	}
	av = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if au == 0 {
		goto aa
	}
	h = av + u<<4
	goto f
W:
	t = j
	H = j*24 + 8
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if F == t {
		goto e
	}
	bm = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(bm+H))))
	if bn != 0 {
		u = t
		goto k
	}
	t = t + 1
	H = H + 24
	goto ab
aa:
	h = av + u*24
	goto f
}
func Fn1514(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var ag, bG, c, ah, bH, aI, ai, bI, aJ, aK, bJ, bK, aL, aj, aM, S int32
	var bL, aN, aO, bM, bN, aP, ak, d, aQ, al, bO, bP, aR, bQ, bR, am int32
	var bS, bT, aS, aT, an, bU, bV, T, bW, aU, U, ao, V, bX, y, z int32
	var ap, aV, W, bY, aq, A, p, j, ar, k, aW, bZ, B, aX, aY, C int32
	var b0, D, aZ, a0, E, b1, F, a1, a2, a3, G, b2, a4, l, e, f int32
	var b3, X, as, b4, a5, a6, a7, at, au, Y, s, t, Z, a8, b5, a9 int32
	var av, ba, bb, bc, aa, bd, H, u, be, b6, g, q, n, bf, b7, I int32
	var bg, bh, J, b8, K, bi, bj, L, b9, N, bk, bl, bm, O, ca, bn int32
	var o, h, i, cb, ab, aw, cc, bo, bp, bq, ax, ay, ac, v, w, ad int32
	var br, cd, bs, x, ce, az, aA, aB, bt, bu, bv, bw, bx, aC, cf, P int32
	var ae, aD, af, cg, by, r, Q, ch, ci, cj, ck, aE, bz, R, bA, bB int32
	var aF, aG, aH, bC, bD, bE, bF, cl int32
	ag = 0
	bG = m.G0
	c = bG - 16
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = ag
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = ag
	ah = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if 4294967292 < uint32(ah+-5) {
		goto x
	}
	m.StepsLeft = a - 1
	Fn3420(m, 2, 4)
	b = m.M
	a = m.StepsLeft
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	aI = 0
	bC = 1
	bD = ag
	bE = aI
	bF = aI
y:
	m.StepsLeft = a - 1
	Fn3421(m, bC, bF, 0, bD, bE)
	b = m.M
	a = m.StepsLeft
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
g:
	m.G0 = c + 16
	m.StepsLeft = a
	return
x:
	ai = l0 + 48
	bI = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if bI != 6 {
		goto z
	}
	aL = ai
A:
	aj = l0 + 64
	aM = *(*int32)(unsafe.Add(b, uint32(aL)))
	S = *(*int32)(unsafe.Add(b, uint32(aM)+12))
	bL = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	if bL != 6 {
		goto B
	}
	aP = aj
C:
	ak = *(*int32)(unsafe.Add(b, uint32(aP)))
	d = *(*int32)(unsafe.Add(b, uint32(ak)+12))
	aQ = 1
	if ah == 2 {
		T = aQ
		goto h
	}
	al = l0 + 80
	bO = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+88)))
	if bO != 4 {
		goto D
	}
	bP = *(*int32)(unsafe.Add(b, uint32(al)))
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = bP
E:
	if ah != 4 {
		T = aQ
		goto h
	}
	am = l0 + 96
	bS = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+104)))
	switch bS + -1 {
	case 0:
		aS = 1
		aT = 0
		goto l
	default:
	case 3:
		goto F
	}
	an = 4
	m.StepsLeft = a - 1
	bU = Fn3446(m, am, c+an, an)
	b = m.M
	a = m.StepsLeft
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	if bU != 0 {
		goto G
	}
	aF = 1
	aG = am
	aH = an
m:
	bC = 9
	bD = aF
	bE = aG
	bF = aH
	goto y
a:
	m.StepsLeft = a
	return
n:
	aF = 4
	aG = bA
	aH = bB
	goto m
z:
	aJ = c + 12
	aK = 1
	m.StepsLeft = a - 1
	bJ = Fn3453(m, ai, aJ, aK)
	b = m.M
	a = m.StepsLeft
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	if bJ == 0 {
		bA = ai
		bB = aK
		goto n
	}
	aL = aJ
	goto A
B:
	aN = c + 12
	aO = 2
	m.StepsLeft = a - 1
	bM = Fn3453(m, aj, aN, aO)
	b = m.M
	a = m.StepsLeft
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	if bM == 0 {
		bA = aj
		bB = aO
		goto n
	}
	aP = aN
	goto C
h:
	if d != 0 {
		goto H
	}
	m.StepsLeft = a - 1
	Fn3436(m, 2)
	b = m.M
	a = m.StepsLeft
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	goto g
D:
	aR = 3
	m.StepsLeft = a - 1
	bQ = Fn3446(m, al, c+8, aR)
	b = m.M
	a = m.StepsLeft
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	if bQ != 0 {
		goto E
	}
	aF = 0
	aG = al
	aH = aR
	goto m
l:
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = aT
	T = aS
	goto h
F:
	bT = *(*int32)(unsafe.Add(b, uint32(am)))
	aS = 0
	aT = bT
	goto l
G:
	T = 0
	goto h
H:
	aU = aM + 16
	U = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if U == 0 {
		y = aU
		z = S
		goto o
	}
	if -1 < U {
		V = U
		goto I
	}
	ao = U + S
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = ao
	if ao < 0 {
		goto J
	}
	V = ao
I:
	if uint32(V) <= uint32(S) {
		goto K
	}
J:
	m.StepsLeft = a - 1
	Fn3433(m, 3, 8560744, 0)
	b = m.M
	a = m.StepsLeft
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	goto g
o:
	if T != 0 {
		goto L
	}
	ap = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if -1 < ap {
		W = ap
		goto M
	}
	aV = ap + z
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = aV
	W = aV
M:
	if W < 0 {
		goto N
	}
	if uint32(W) <= uint32(z) {
		aq = W
		goto p
	}
N:
	m.StepsLeft = a - 1
	Fn3433(m, 4, 8560744, 0)
	b = m.M
	a = m.StepsLeft
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	goto g
K:
	y = aU + V
	z = S - V
	goto o
p:
	A = ak + 16
	if d != 1 {
		goto O
	}
	p = int32(*(*int8)(unsafe.Add(b, uint32(A))))
	j = y
	ar = 0
P:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	k = y + aq - j
	aW = 0
	if j&3 == aW {
		goto q
	}
	if k == 0 {
		goto q
	}
	bZ = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if bZ != p&255 {
		goto Q
	}
	s = j
	t = k
d:
	Z = s
	a8 = t
R:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b5 = int32(*(*uint8)(unsafe.Add(b, uint32(Z))))
	if b5 != p&255 {
		goto S
	}
	av = Z
T:
	if av == 0 {
		R = ar
		goto e
	}
	ba = 1
	j = av + ba
	ar = ar + ba
	goto P
L:
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = z
	aq = z
	goto p
e:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(b, uint32(l1))) = R
	goto g
O:
	bb = d + -2
	bc = d + -1
	aa = y + aq
	bd = aa - d
	H = y
	u = 0
U:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	be = aa - H
	if uint32(be) < uint32(d) {
		R = u
		goto e
	}
	if uint32(d) < 9 {
		goto V
	}
	if 1023 < uint32(be) {
		goto W
	}
V:
	b6 = int32(*(*uint8)(unsafe.Add(b, uint32(A+bc))))
	g = H
X:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(bd) < uint32(g) {
		R = u
		goto e
	}
	q = int32(*(*int8)(unsafe.Add(b, uint32(A))))
	n = bd + 1 - g
	bf = 0
	if g&3 == bf {
		goto r
	}
	if n == 0 {
		goto r
	}
	b7 = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if b7 != q&255 {
		goto Y
	}
	v = g
	w = n
f:
	ad = v
	br = w
Z:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cd = int32(*(*uint8)(unsafe.Add(b, uint32(ad))))
	if cd != q&255 {
		goto aa
	}
	x = ad
ab:
	if x == 0 {
		R = u
		goto e
	}
	ce = int32(*(*uint8)(unsafe.Add(b, uint32(x+bc))))
	if b6&255 != ce {
		goto ac
	}
	az = 0
	if bb == az {
		aC = az
		goto s
	}
	aA = ak + 17
	aB = x + 1
	bt = bb
ad:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bu = int32(*(*uint8)(unsafe.Add(b, uint32(aA))))
	bv = int32(*(*uint8)(unsafe.Add(b, uint32(aB))))
	if bu != bv {
		goto ae
	}
	bw = 1
	bx = bt + -1
	if bx != 0 {
		aA = aA + bw
		aB = aB + bw
		bt = bx
		goto ad
	}
	aC = az
s:
	if aC == 0 {
		bz = x
		goto t
	}
ac:
	g = x + 1
	goto X
i:
	av = 0
	goto T
b:
	if l == 0 {
		goto i
	}
	b3 = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if b3 == p&255 {
		au = e
		Y = f
		goto u
	}
	if uint32(f) < 4 {
		au = e
		Y = f
		goto u
	}
	X = e
	as = f
af:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b4 = *(*int32)(unsafe.Add(b, uint32(X)))
	a5 = b4 ^ p&255*16843009
	a6 = -2139062144
	if (16843008-a5|a5)&a6 != a6 {
		s = X
		t = as
		goto d
	}
	a7 = X + 4
	at = as + -4
	if 3 < uint32(at) {
		X = a7
		as = at
		goto af
	}
	au = a7
	Y = at
u:
	if Y == 0 {
		goto i
	}
	s = au
	t = Y
	goto d
q:
	l = base.B2i32(k != aW)
	e = j
	f = k
	goto b
Q:
	B = k + -1
	aX = 0
	aY = base.B2i32(B != aX)
	C = j + 1
	if C&3 == aX {
		l = aY
		e = C
		f = B
		goto b
	}
	if B == 0 {
		l = aY
		e = C
		f = B
		goto b
	}
	b0 = int32(*(*uint8)(unsafe.Add(b, uint32(C))))
	if b0 == p&255 {
		s = C
		t = B
		goto d
	}
	D = k + -2
	aZ = 0
	a0 = base.B2i32(D != aZ)
	E = j + 2
	if E&3 == aZ {
		l = a0
		e = E
		f = D
		goto b
	}
	if D == 0 {
		l = a0
		e = E
		f = D
		goto b
	}
	b1 = int32(*(*uint8)(unsafe.Add(b, uint32(E))))
	if b1 == p&255 {
		s = E
		t = D
		goto d
	}
	F = k + -3
	a1 = 0
	a2 = base.B2i32(F != a1)
	a3 = 3
	G = j + a3
	if G&a3 == a1 {
		l = a2
		e = G
		f = F
		goto b
	}
	if F == 0 {
		l = a2
		e = G
		f = F
		goto b
	}
	b2 = int32(*(*uint8)(unsafe.Add(b, uint32(G))))
	if b2 == p&255 {
		s = G
		t = F
		goto d
	}
	a4 = k + -4
	l = base.B2i32(a4 != 0)
	e = j + 4
	f = a4
	goto b
S:
	a9 = a8 + -1
	if a9 != 0 {
		Z = Z + 1
		a8 = a9
		goto R
	}
	goto i
t:
	H = bz + d
	u = u + 1
	goto U
W:
	cf = m.G0
	P = cf - 1024
	m.G0 = P
	if uint32(aa-H) <= uint32(d+-1) {
		goto j
	}
	ae = 0
ag:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if ae != 1024 {
		goto ah
	}
	aD = A
	af = d
ai:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if af == 0 {
		goto aj
	}
	cg = int32(*(*uint8)(unsafe.Add(b, uint32(aD))))
	*(*int32)(unsafe.Add(b, uint32(P+cg<<2))) = af
	aD = aD + 1
	af = af + -1
	goto ai
k:
	x = 0
	goto ab
c:
	if o == 0 {
		goto k
	}
	cb = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if cb == q&255 {
		ay = h
		ac = i
		goto v
	}
	if uint32(i) < 4 {
		ay = h
		ac = i
		goto v
	}
	ab = h
	aw = i
ak:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cc = *(*int32)(unsafe.Add(b, uint32(ab)))
	bo = cc ^ q&255*16843009
	bp = -2139062144
	if (16843008-bo|bo)&bp != bp {
		v = ab
		w = aw
		goto f
	}
	bq = ab + 4
	ax = aw + -4
	if 3 < uint32(ax) {
		ab = bq
		aw = ax
		goto ak
	}
	ay = bq
	ac = ax
v:
	if ac == 0 {
		goto k
	}
	v = ay
	w = ac
	goto f
r:
	o = base.B2i32(n != bf)
	h = g
	i = n
	goto c
Y:
	I = n + -1
	bg = 0
	bh = base.B2i32(I != bg)
	J = g + 1
	if J&3 == bg {
		o = bh
		h = J
		i = I
		goto c
	}
	if I == 0 {
		o = bh
		h = J
		i = I
		goto c
	}
	b8 = int32(*(*uint8)(unsafe.Add(b, uint32(J))))
	if b8 == q&255 {
		v = J
		w = I
		goto f
	}
	K = n + -2
	bi = 0
	bj = base.B2i32(K != bi)
	L = g + 2
	if L&3 == bi {
		o = bj
		h = L
		i = K
		goto c
	}
	if K == 0 {
		o = bj
		h = L
		i = K
		goto c
	}
	b9 = int32(*(*uint8)(unsafe.Add(b, uint32(L))))
	if b9 == q&255 {
		v = L
		w = K
		goto f
	}
	N = n + -3
	bk = 0
	bl = base.B2i32(N != bk)
	bm = 3
	O = g + bm
	if O&bm == bk {
		o = bl
		h = O
		i = N
		goto c
	}
	if N == 0 {
		o = bl
		h = O
		i = N
		goto c
	}
	ca = int32(*(*uint8)(unsafe.Add(b, uint32(O))))
	if ca == q&255 {
		v = O
		w = N
		goto f
	}
	bn = n + -4
	o = base.B2i32(bn != 0)
	h = g + 4
	i = bn
	goto c
aa:
	bs = br + -1
	if bs != 0 {
		ad = ad + 1
		br = bs
		goto Z
	}
	goto k
ae:
	aC = bu - bv
	goto s
al:
	if aE == 0 {
		R = u
		goto e
	}
	bz = aE
	goto t
w:
	m.G0 = P + 1024
	goto al
j:
	aE = 0
	goto w
ah:
	*(*int32)(unsafe.Add(b, uint32(P+ae))) = d + 1
	ae = ae + 4
	goto ag
aj:
	by = aa - d
	r = H
am:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(by) < uint32(r) {
		goto j
	}
	Q = 0
an:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if d == Q {
		aE = r
		goto w
	}
	ch = int32(*(*uint8)(unsafe.Add(b, uint32(A+Q))))
	ci = int32(*(*uint8)(unsafe.Add(b, uint32(r+Q))))
	if ch == ci {
		Q = Q + 1
		goto an
	}
	if r == by {
		goto j
	}
	cj = int32(*(*uint8)(unsafe.Add(b, uint32(r+d))))
	ck = *(*int32)(unsafe.Add(b, uint32(P+cj<<2)))
	r = r + ck
	goto am
}
func Fn1529(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ae, c, x, af, ag, i, g, y, z, h, n, o, ah, d, ai, A int32
	var B, p, aj, C, ak, e, D, al, am, q, r, an, E, s, F, j int32
	var k, ao, G, ap, aq, H, t, I, u, v, ar, J, K, as, at, au int32
	var av, aw, ax, L, N, ay, az, aA, aB, O, aC, w, aD, P, aE, aF int32
	var aG, Q, R, S, T, aH, U, aI, V, W, aJ, aK, aL, aM, X, aN int32
	var l, aO, f, aP, Y, aQ, Z, aR, aa, aS, ab, ac, aT, aU, aV, aW int32
	var ad, aX, aY, aZ, a0, a1, a2 int32
	_, _, _, _, _ = al, at, az, aF, aK
	ae = m.G0
	c = ae - 96
	m.G0 = c
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	af = *(*int32)(unsafe.Add(a, uint32(x)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(x)+32))
	i = ag
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if i != 0 {
		goto i
	}
	g = af
	y = 0
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if g == 0 {
		goto k
	}
	z = 0
	h = y
	n = z
	o = z
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ah = *(*int32)(unsafe.Add(a, uint32(g)))
	if ah <= o {
		goto m
	}
	d = g + n
	ai = *(*int32)(unsafe.Add(a, uint32(d+20)))
	switch ai + -1 {
	case 0:
		goto n
	case 1:
		goto o
	default:
		l = h
	}
c:
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(d+17))))
	if aO == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(d+8)))
	aP = *(*int32)(unsafe.Add(a, uint32(f)))
	Y = aP + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Y
	if Y != 0 {
		goto p
	}
	m.StepsLeft = b - 1
	Fn5094(m, f)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
b:
	h = l
	n = n + 16
	o = o + 1
	goto l
i:
	a1 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	m.StepsLeft = b - 1
	Fn5414(m, i, 4080)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	i = a1
	goto h
k:
	aW = *(*int32)(unsafe.Add(a, uint32(l0)))
	ad = *(*int32)(unsafe.Add(a, uint32(aW)+16))
	if ad == 0 {
		goto q
	}
	m.StepsLeft = b - 1
	Fn5251(m, ad)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l0)))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)+16))
	m.StepsLeft = b - 1
	Fn5411(m, aZ)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
q:
	m.G0 = c + 96
	m.StepsLeft = b
	return
m:
	aU = *(*int32)(unsafe.Add(a, uint32(g)+4))
	m.StepsLeft = b - 1
	Fn5414(m, g, 4088)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	g = aU
	y = h
	goto j
e:
	l = 1
	goto c
o:
	if h&1 != 0 {
		goto r
	}
	w = *(*int32)(unsafe.Add(a, uint32(d+24)))
	aD = *(*int32)(unsafe.Add(a, uint32(d+28)))
	P = *(*int32)(unsafe.Add(a, uint32(d+32)))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = P
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = aD
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = w
	if P&65280 == 0 {
		goto s
	}
	aE = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = aE + 1
s:
	aF = 756
	aG = *(*int32)(unsafe.Add(a, _consts[61]))
	Q = 1
	*(*int32)(unsafe.Add(a, _consts[61])) = aG + Q
	R = d + 8
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	T = *(*int32)(unsafe.Add(a, uint32(S)+16))
	aH = *(*int32)(unsafe.Add(a, uint32(T)+232))
	U = 0
	m.StepsLeft = b - 1
	Fn4818(m, aH, S, T, U, Q, c+32, U)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, _consts[58]))
	if V == 0 {
		goto t
	}
	W = *(*int32)(unsafe.Add(a, uint32(R)))
	aJ = *(*int32)(unsafe.Add(a, uint32(W)+4))
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = aJ | 256
t:
	aK = 756
	aL = *(*int32)(unsafe.Add(a, _consts[61]))
	*(*int32)(unsafe.Add(a, _consts[61])) = aL + -1
	m.StepsLeft = b - 1
	Fn5095(m, c+32)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	l = base.B2i32(V != 0)
	goto c
n:
	if h&1 != 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 48
	A = d + 8
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = B
	*(*int64)(unsafe.Add(a, uint32(c)+68)) = 0
	p = 0
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = c + 80
	aj = *(*int32)(unsafe.Add(a, uint32(B)+16))
	C = aj + 40
	ak = *(*int32)(unsafe.Add(a, _consts[0]))
	e = *(*int32)(unsafe.Add(a, uint32(ak)+268))
	D = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if D != 0 {
		q = D
		goto v
	}
	m.StepsLeft = b - 1
	al = Fn5285(m, e)
	a = m.M
	b = m.StepsLeft
	am = *(*int32)(unsafe.Add(a, uint32(e)+8))
	q = am
v:
	r = *(*int32)(unsafe.Add(a, uint32(C)+16))
	an = *(*int32)(unsafe.Add(a, uint32(C)+12))
	E = *(*int32)(unsafe.Add(a, uint32(r+(an|q)<<2)))
	if E == -1 {
		goto f
	}
	s = r + E
	F = *(*int32)(unsafe.Add(a, uint32(s)+20))
	if F == e {
		u = s
		goto g
	}
	j = s
	k = F
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ao = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if ao != q {
		goto d
	}
	if k == 0 {
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(k)+12))
	ap = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if G != ap {
		goto d
	}
	m.StepsLeft = b - 1
	aq = Fn7207(m, k+16, e+16, G)
	a = m.M
	b = m.StepsLeft
	if aq == 0 {
		u = j
		goto g
	}
d:
	H = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if H == -1 {
		goto f
	}
	t = r + H
	I = *(*int32)(unsafe.Add(a, uint32(t)+20))
	if I != e {
		j = t
		k = I
		goto w
	}
	u = t
g:
	v = u
x:
	if v == 0 {
		J = p
		goto y
	}
	ar = *(*int32)(unsafe.Add(a, uint32(v)))
	J = ar
y:
	K = *(*int32)(unsafe.Add(a, uint32(c)+64))
	as = *(*int32)(unsafe.Add(a, uint32(K)+16))
	at = 756
	au = *(*int32)(unsafe.Add(a, _consts[61]))
	*(*int32)(unsafe.Add(a, _consts[61])) = au + 1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = J
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = K
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = as
	m.StepsLeft = b - 1
	av = Fn4816(m, c+32, c+12)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(c)+88)))
	L = base.B2i32(av == -1) | base.B2i32(ax&255 == 0)
	if L != 1 {
		goto z
	}
	N = *(*int32)(unsafe.Add(a, uint32(A)))
	ay = *(*int32)(unsafe.Add(a, uint32(N)+4))
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = ay | 256
z:
	az = 756
	aA = *(*int32)(unsafe.Add(a, _consts[61]))
	*(*int32)(unsafe.Add(a, _consts[61])) = aA + -1
	m.StepsLeft = b - 1
	Fn5095(m, c+80)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	l = L
	goto c
u:
	O = *(*int32)(unsafe.Add(a, uint32(d+8)))
	aC = *(*int32)(unsafe.Add(a, uint32(O)+4))
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = aC | 256
	goto e
f:
	v = 0
	goto x
a:
	m.StepsLeft = b
	return
r:
	X = *(*int32)(unsafe.Add(a, uint32(d+8)))
	aN = *(*int32)(unsafe.Add(a, uint32(X)+4))
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = aN | 256
	goto e
p:
	Z = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if Z != 26 {
		ab = f
		ac = Z
		goto A
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(f)+17)))
	if aR&2 == 0 {
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aS = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	ab = aa
	ac = aS
A:
	if ac&-1008 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn5072(m, ab)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn1656(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bz, d, v, bA, j, bB, bC, h, bD, G, bE, H, bF, ar, I, bG int32
	var Y, k, as, at, au, av, Z, aw, ax, ay, aa, az, aA, bH, w, l int32
	var x, bI, aB, aC, bJ, bK, f, bL, bM, bN, bO, bP, J, bQ, K, bR int32
	var aD, L, bS, ab, n, aE, aF, aG, aH, ac, aI, aJ, aK, ad, aL, aM int32
	var bT, y, o, z, bU, aN, aO, bV, bW, bX, g, bY, bZ, b0, b1, b2 int32
	var N, b3, O, b4, aP, P, b5, ae, p, aQ, aR, aS, aT, af, aU, aV int32
	var aW, ag, aX, aY, b6, A, q, B, b7, aZ, a0, b8, b9, ca, cb, Q int32
	var R, cc, c, a1, a2, cd, ce, a3, cf, a4, ah, ai, cg, ch, aj, a5 int32
	var a6, ci, cj, ck, cl, a7, cm, S, cn, T, co, a8, U, cp, ak, r int32
	var a9, ba, bb, bc, al, bd, be, bf, am, bg, bh, cq, C, s, D, cr int32
	var bi, bj, cs, bk, bl, bm, an, ct, cu, i, cv, cw, cx, V, cy, W int32
	var cz, bn, X, cA, ao, t, bo, bp, bq, br, ap, bs, bt, bu, aq, bv int32
	var bw, cB, E, u, F, cC, bx, by, cD, e int32
	var cE, cF, cG, cH int64
	bz = m.G0
	d = bz - 432
	m.G0 = d
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if v != 42 {
		goto r
	}
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+1)))
	if bA&254 != 48 {
		goto o
	}
	e = 0
a:
	m.G0 = d + 432
	m.StepsLeft = b
	return e
n:
	an = 0
	base.MemoryFill(m, d+132, an, int32(300))
	ct = int32(*(*uint8)(unsafe.Add(a, _consts[62])))
	if ct != 0 {
		goto s
	}
	cu = 1
	*(*uint8)(unsafe.Add(a, _consts[62])) = uint8(cu)
	m.StepsLeft = b - 1
	Fn1630(m)
	a = m.M
	b = m.StepsLeft
s:
	m.StepsLeft = b - 1
	i = Fn1631(m, l0, l2, d+132)
	a = m.M
	b = m.StepsLeft
	if i == 0 {
		e = an
		goto a
	}
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if cv != 42 {
		goto t
	}
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+1)))
	if cw == 48 {
		e = an
		goto a
	}
t:
	if i&3 == 0 {
		t = i
		goto c
	}
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if cx != 0 {
		goto u
	}
	u = i - i
v:
	m.StepsLeft = b - 1
	F = Fn5415(m, u&-8+24)
	a = m.M
	b = m.StepsLeft
	cC = m.ExcPending
	if cC != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = u
	bx = 0
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = bx
	*(*int64)(unsafe.Add(a, uint32(F))) = 94489280513
	by = F + 16
	if u == bx {
		goto w
	}
	base.MemoryCopy(m, by, i, u)
w:
	cD = 0
	*(*uint8)(unsafe.Add(a, uint32(by+u))) = uint8(cD)
	e = F
	goto a
x:
	bl = 0
	if uint32((v+-46)&255) < 12 {
		goto y
	}
	if 25 < uint32((v&223+-65)&255) {
		e = bl
		goto a
	}
y:
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+1)))
	if uint32((bm+-46)&255) < 12 {
		goto n
	}
	if 25 < uint32((bm&-33+-65)&255) {
		e = bl
		goto a
	}
	goto n
z:
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+2)))
	if ca == 0 {
		e = j
		goto a
	}
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+3)))
	if cb != 36 {
		e = j
		goto a
	}
	Q = 0
	R = 124
	base.MemoryFill(m, d, Q, R)
	cc = m.G0
	c = cc - 416
	m.G0 = c
	m.StepsLeft = b - 1
	Fn1650(m, l2, d, R)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	a1 = Fn1651(m, l0, l2, d, R, 16)
	a = m.M
	b = m.StepsLeft
	cE = *(*int64)(unsafe.Add(a, _consts[63]))
	*(*int64)(unsafe.Add(a, uint32(c)+320)) = cE
	cF = *(*int64)(unsafe.Add(a, _consts[64]))
	*(*int64)(unsafe.Add(a, uint32(c)+328)) = cF
	cG = *(*int64)(unsafe.Add(a, _consts[65]))
	*(*int64)(unsafe.Add(a, uint32(c)+336)) = cG
	cH = *(*int64)(unsafe.Add(a, _consts[66]))
	*(*int64)(unsafe.Add(a, uint32(c)+342)) = cH
	if a1 != 0 {
		goto A
	}
	a3 = 9200552
B:
	cf = 0
	a4 = *(*int32)(unsafe.Add(a, _consts[67]))
	ah = c + 350
	base.MemoryFill(m, ah, int32(85), int32(62))
	*(*uint8)(unsafe.Add(a, uint32(c)+412)) = uint8(cf)
	m.StepsLeft = b - 1
	ai = Fn1651(m, 8388608, c+320, ah, 61, 1)
	a = m.M
	b = m.StepsLeft
	if ai != ah {
		aj = Q
		goto p
	}
	m.StepsLeft = b - 1
	cg = Fn7207(m, ai, c+320, 29)
	a = m.M
	b = m.StepsLeft
	if cg != 0 {
		aj = Q
		goto p
	}
	m.StepsLeft = b - 1
	ch = Fn7207(m, ai+29, a3, 34)
	a = m.M
	b = m.StepsLeft
	aj = base.B2i32(ch == 0)
p:
	a5 = 8552408
	m.StepsLeft = b - 1
	Fn1652(m, a5, c+240, c+160, 2)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1652(m, a5, c+80, c, 4)
	a = m.M
	b = m.StepsLeft
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+160))
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = a6 ^ 65536
	if aj == 0 {
		goto m
	}
	if a6 != -610444868 {
		goto m
	}
	ci = *(*int32)(unsafe.Add(a, uint32(c)+148))
	if ci != 859059456 {
		goto m
	}
	m.StepsLeft = b - 1
	cj = Fn7207(m, c+240, c+80, 72)
	a = m.M
	b = m.StepsLeft
	if cj != 0 {
		goto m
	}
	m.StepsLeft = b - 1
	ck = Fn7207(m, c+160, c, 72)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[67])) = a4
	if ck != 0 {
		goto q
	}
	a7 = a1
C:
	m.G0 = c + 416
	if a7 == 0 {
		bk = Q
		goto D
	}
	if d&3 == 0 {
		r = d
		goto d
	}
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if cm != 0 {
		goto E
	}
	s = d - d
F:
	m.StepsLeft = b - 1
	D = Fn5415(m, s&-8+24)
	a = m.M
	b = m.StepsLeft
	cr = m.ExcPending
	if cr != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = s
	bi = 0
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = bi
	*(*int64)(unsafe.Add(a, uint32(D))) = 94489280513
	bj = D + 16
	if s == bi {
		goto G
	}
	base.MemoryCopy(m, bj, d, s)
G:
	cs = 0
	*(*uint8)(unsafe.Add(a, uint32(bj+s))) = uint8(cs)
	bk = D
D:
	base.MemoryFill(m, d, int32(0), int32(124))
	e = bk
	goto a
H:
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+2)))
	if bX != 36 {
		e = j
		goto a
	}
	m.StepsLeft = b - 1
	g = Fn5398(m)
	a = m.M
	b = m.StepsLeft
	bY = m.ExcPending
	if bY != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	bZ = Fn1641(m, l0, l2, g, 123)
	a = m.M
	b = m.StepsLeft
	b0 = m.ExcPending
	if b0 != 0 {
		goto b
	}
	if bZ != 0 {
		goto I
	}
	base.MemoryFill(m, g, int32(0), int32(123))
	m.StepsLeft = b - 1
	Fn5416(m, g)
	a = m.M
	b = m.StepsLeft
	b1 = m.ExcPending
	if b1 != 0 {
		goto b
	}
	e = j
	goto a
J:
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+2)))
	if bK != 36 {
		e = j
		goto a
	}
	m.StepsLeft = b - 1
	f = Fn5398(m)
	a = m.M
	b = m.StepsLeft
	bL = m.ExcPending
	if bL != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	bM = Fn1645(m, l0, l2, f, 123)
	a = m.M
	b = m.StepsLeft
	bN = m.ExcPending
	if bN != 0 {
		goto b
	}
	if bM != 0 {
		goto K
	}
	base.MemoryFill(m, f, int32(0), int32(123))
	m.StepsLeft = b - 1
	Fn5416(m, f)
	a = m.M
	b = m.StepsLeft
	bO = m.ExcPending
	if bO != 0 {
		goto b
	}
	e = j
	goto a
L:
	if h&3 == 0 {
		k = h
		goto e
	}
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if bD != 0 {
		goto M
	}
	l = h - h
N:
	m.StepsLeft = b - 1
	x = Fn5415(m, l&-8+24)
	a = m.M
	b = m.StepsLeft
	bI = m.ExcPending
	if bI != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = l
	aB = 0
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = aB
	*(*int64)(unsafe.Add(a, uint32(x))) = 94489280513
	aC = x + 16
	if l == aB {
		goto O
	}
	base.MemoryCopy(m, aC, h, l)
O:
	bJ = 0
	*(*uint8)(unsafe.Add(a, uint32(aC+l))) = uint8(bJ)
	e = x
	goto a
o:
	e = 0
	goto a
r:
	if v == 95 {
		goto n
	}
	if v != 36 {
		goto x
	}
	j = 0
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+1)))
	switch bB + -49 {
	case 0:
	case 1:
		goto z
	default:
		e = j
		goto a
	case 4:
		goto H
	case 5:
		goto J
	}
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+2)))
	if bC != 36 {
		e = j
		goto a
	}
	m.StepsLeft = b - 1
	h = Fn1638(m, l0, l2, d)
	a = m.M
	b = m.StepsLeft
	if h != 0 {
		goto L
	}
	goto o
f:
	l = w - h
	goto N
e:
	as = k + -5
	at = k + -4
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	au = 4
	av = as + au
	Z = at + au
	aw = *(*int32)(unsafe.Add(a, uint32(Z)))
	ax = -2139062144
	if (16843008-aw|aw)&ax == ax {
		as = av
		at = Z
		goto P
	}
	ay = av
	aa = Z
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	az = 1
	aA = ay + az
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	if bH != 0 {
		ay = aA
		aa = aa + az
		goto Q
	}
	w = aA
	goto f
M:
	G = h + 1
	if G&3 == 0 {
		k = G
		goto e
	}
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if bE == 0 {
		w = G
		goto f
	}
	H = h + 2
	if H&3 == 0 {
		k = H
		goto e
	}
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if bF == 0 {
		w = H
		goto f
	}
	ar = 3
	I = h + ar
	if I&ar == 0 {
		k = I
		goto e
	}
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if bG == 0 {
		w = I
		goto f
	}
	Y = h + 4
	if Y&3 != 0 {
		w = Y
		goto f
	}
	k = Y
	goto e
b:
	m.StepsLeft = b
	return 0
K:
	if f&3 == 0 {
		n = f
		goto g
	}
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if bP != 0 {
		goto R
	}
	o = f - f
S:
	m.StepsLeft = b - 1
	z = Fn5415(m, o&-8+24)
	a = m.M
	b = m.StepsLeft
	bU = m.ExcPending
	if bU != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = o
	aN = 0
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = aN
	*(*int64)(unsafe.Add(a, uint32(z))) = 94489280513
	aO = z + 16
	if o == aN {
		goto T
	}
	base.MemoryCopy(m, aO, f, o)
T:
	bV = 0
	*(*uint8)(unsafe.Add(a, uint32(aO+o))) = uint8(bV)
	base.MemoryFill(m, f, int32(0), int32(123))
	m.StepsLeft = b - 1
	Fn5416(m, f)
	a = m.M
	b = m.StepsLeft
	bW = m.ExcPending
	if bW != 0 {
		goto b
	}
	e = z
	goto a
h:
	o = y - f
	goto S
g:
	aE = n + -5
	aF = n + -4
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aG = 4
	aH = aE + aG
	ac = aF + aG
	aI = *(*int32)(unsafe.Add(a, uint32(ac)))
	aJ = -2139062144
	if (16843008-aI|aI)&aJ == aJ {
		aE = aH
		aF = ac
		goto U
	}
	aK = aH
	ad = ac
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aL = 1
	aM = aK + aL
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	if bT != 0 {
		aK = aM
		ad = ad + aL
		goto V
	}
	y = aM
	goto h
R:
	J = f + 1
	if J&3 == 0 {
		n = J
		goto g
	}
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if bQ == 0 {
		y = J
		goto h
	}
	K = f + 2
	if K&3 == 0 {
		n = K
		goto g
	}
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if bR == 0 {
		y = K
		goto h
	}
	aD = 3
	L = f + aD
	if L&aD == 0 {
		n = L
		goto g
	}
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if bS == 0 {
		y = L
		goto h
	}
	ab = f + 4
	if ab&3 != 0 {
		y = ab
		goto h
	}
	n = ab
	goto g
I:
	if g&3 == 0 {
		p = g
		goto i
	}
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if b2 != 0 {
		goto W
	}
	q = g - g
X:
	m.StepsLeft = b - 1
	B = Fn5415(m, q&-8+24)
	a = m.M
	b = m.StepsLeft
	b7 = m.ExcPending
	if b7 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = q
	aZ = 0
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = aZ
	*(*int64)(unsafe.Add(a, uint32(B))) = 94489280513
	a0 = B + 16
	if q == aZ {
		goto Y
	}
	base.MemoryCopy(m, a0, g, q)
Y:
	b8 = 0
	*(*uint8)(unsafe.Add(a, uint32(a0+q))) = uint8(b8)
	base.MemoryFill(m, g, int32(0), int32(123))
	m.StepsLeft = b - 1
	Fn5416(m, g)
	a = m.M
	b = m.StepsLeft
	b9 = m.ExcPending
	if b9 != 0 {
		goto b
	}
	e = B
	goto a
j:
	q = A - g
	goto X
i:
	aQ = p + -5
	aR = p + -4
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aS = 4
	aT = aQ + aS
	af = aR + aS
	aU = *(*int32)(unsafe.Add(a, uint32(af)))
	aV = -2139062144
	if (16843008-aU|aU)&aV == aV {
		aQ = aT
		aR = af
		goto Z
	}
	aW = aT
	ag = af
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aX = 1
	aY = aW + aX
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	if b6 != 0 {
		aW = aY
		ag = ag + aX
		goto aa
	}
	A = aY
	goto j
W:
	N = g + 1
	if N&3 == 0 {
		p = N
		goto i
	}
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if b3 == 0 {
		A = N
		goto j
	}
	O = g + 2
	if O&3 == 0 {
		p = O
		goto i
	}
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if b4 == 0 {
		A = O
		goto j
	}
	aP = 3
	P = g + aP
	if P&aP == 0 {
		p = P
		goto i
	}
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if b5 == 0 {
		A = P
		goto j
	}
	ae = g + 4
	if ae&3 != 0 {
		A = ae
		goto j
	}
	p = ae
	goto i
A:
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+2)))
	*(*uint8)(unsafe.Add(a, uint32(c)+322)) = uint8(a2)
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(a2)+uint32(_consts[68]))))
	ce = *(*int32)(unsafe.Add(a, uint32(cd&1<<2)+uint32(_consts[69])))
	a3 = ce
	goto B
q:
	m.StepsLeft = b - 1
	Fn1650(m, l2, d, R)
	a = m.M
	b = m.StepsLeft
	cl = 0
	*(*int32)(unsafe.Add(a, _consts[67])) = 28
	a7 = cl
	goto C
m:
	*(*int32)(unsafe.Add(a, _consts[67])) = a4
	goto q
k:
	s = C - d
	goto F
d:
	a9 = r + -5
	ba = r + -4
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bb = 4
	bc = a9 + bb
	al = ba + bb
	bd = *(*int32)(unsafe.Add(a, uint32(al)))
	be = -2139062144
	if (16843008-bd|bd)&be == be {
		a9 = bc
		ba = al
		goto ab
	}
	bf = bc
	am = al
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bg = 1
	bh = bf + bg
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	if cq != 0 {
		bf = bh
		am = am + bg
		goto ac
	}
	C = bh
	goto k
E:
	S = d + 1
	if S&3 == 0 {
		r = S
		goto d
	}
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if cn == 0 {
		C = S
		goto k
	}
	T = d + 2
	if T&3 == 0 {
		r = T
		goto d
	}
	co = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if co == 0 {
		C = T
		goto k
	}
	a8 = 3
	U = d + a8
	if U&a8 == 0 {
		r = U
		goto d
	}
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if cp == 0 {
		C = U
		goto k
	}
	ak = d + 4
	if ak&3 != 0 {
		C = ak
		goto k
	}
	r = ak
	goto d
l:
	u = E - i
	goto v
c:
	bo = t + -5
	bp = t + -4
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bq = 4
	br = bo + bq
	ap = bp + bq
	bs = *(*int32)(unsafe.Add(a, uint32(ap)))
	bt = -2139062144
	if (16843008-bs|bs)&bt == bt {
		bo = br
		bp = ap
		goto ad
	}
	bu = br
	aq = ap
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bv = 1
	bw = bu + bv
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	if cB != 0 {
		bu = bw
		aq = aq + bv
		goto ae
	}
	E = bw
	goto l
u:
	V = i + 1
	if V&3 == 0 {
		t = V
		goto c
	}
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if cy == 0 {
		E = V
		goto l
	}
	W = i + 2
	if W&3 == 0 {
		t = W
		goto c
	}
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	if cz == 0 {
		E = W
		goto l
	}
	bn = 3
	X = i + bn
	if X&bn == 0 {
		t = X
		goto c
	}
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if cA == 0 {
		E = X
		goto l
	}
	ao = i + 4
	if ao&3 != 0 {
		E = ao
		goto l
	}
	t = ao
	goto c
}
func Fn1660(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var K, bi, l, y, n, bj, z, ap, aq, A, bk, B, ar, as, C, bl int32
	var D, at, au, E, bm, av, o, c, d, bn, L, S, bo, aw, ax, ay int32
	var T, U, N, s, t, O, az, bp, aA, aB, bq, aC, V, W, aD, i int32
	var e, F, aE, p, br, bs, bt, bu, bv, bw, bx, by, u, bz, aF, X int32
	var bA, aG, Y, bB, aH, Z, bC, aI, aa, bD, aJ, ab, bE, aK, aL, bF int32
	var ac, aM, bG, aN, aO, P, bH, ad, bI, bJ, G, bK, bL, bM, bN, Q int32
	var bO, ae, bP, bQ, af, ag, aP, j, f, H, aQ, q, bR, bS, bT, bU int32
	var bV, bW, bX, bY, v, bZ, aR, ah, b0, aS, ai, b1, aT, aj, b2, aU int32
	var ak, b3, aV, al, b4, aW, aX, b5, am, aY, b6, aZ, a0, R, b7, an int32
	var b8, b9, a1, a2, ca, r, cb, a3, cc, cd, a4, ce, cf, g, cg, a5 int32
	var a6, h, ch, ci, a7, a8, I, ao, a9, ba, bb, cj, ck, bc, bd, w int32
	var cl, cm, cn, be, co, cp, cq, x, cr, cs, ct, bf, cu, J, cv, bg int32
	var cw, cx, cy, bh, cz, cA, cB, cC, k int32
	K = 0
	bi = m.G0
	l = bi - 32
	m.G0 = l
	y = l0 + 16
	n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if y&3 == K {
		goto k
	}
	if n == 0 {
		goto k
	}
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if bj != 0 {
		goto D
	}
	s = y
	t = n
d:
	O = s
	az = t
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if bp != 0 {
		goto F
	}
	aB = O
G:
	if aB == 0 {
		goto H
	}
	m.StepsLeft = b - 1
	Fn5355(m, 8441738, 0)
	a = m.M
	b = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	k = K
b:
	m.G0 = l + 32
	m.StepsLeft = b
	return k
H:
	aC = 12
	if l1 == 0 {
		ae = aC
		goto f
	}
	V = 8398918
	W = 4
	aD = 0
	i = 5381
	e = aD
	F = aD
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aE = W + F
	if uint32(aE) < 8 {
		goto J
	}
	p = 33
	br = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[70]))))
	bs = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[71]))))
	bt = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[72]))))
	bu = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[73]))))
	bv = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[74]))))
	bw = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[75]))))
	bx = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[76]))))
	by = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[77]))))
	i = (((((((i*p+br)*p+bs)*p+bt)*p+bu)*p+bv)*p+bw)*p+bx)*p + by
	e = e + 8
	F = F + -8
	goto I
g:
	aB = 0
	goto G
c:
	if o == 0 {
		goto g
	}
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if bn == 0 {
		U = c
		N = d
		goto l
	}
	if uint32(d) < 4 {
		U = c
		N = d
		goto l
	}
	L = c
	S = d
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bo = *(*int32)(unsafe.Add(a, uint32(L)))
	aw = bo ^ 0
	ax = -2139062144
	if (16843008-aw|aw)&ax != ax {
		s = L
		t = S
		goto d
	}
	ay = L + 4
	T = S + -4
	if 3 < uint32(T) {
		L = ay
		S = T
		goto K
	}
	U = ay
	N = T
l:
	if N == 0 {
		goto g
	}
	s = U
	t = N
	goto d
k:
	o = base.B2i32(n != K)
	c = y
	d = n
	goto c
D:
	z = n + -1
	ap = 0
	aq = base.B2i32(z != ap)
	A = l0 + 17
	if A&3 == ap {
		o = aq
		c = A
		d = z
		goto c
	}
	if z == 0 {
		o = aq
		c = A
		d = z
		goto c
	}
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if bk == 0 {
		s = A
		t = z
		goto d
	}
	B = n + -2
	ar = 0
	as = base.B2i32(B != ar)
	C = l0 + 18
	if C&3 == ar {
		o = as
		c = C
		d = B
		goto c
	}
	if B == 0 {
		o = as
		c = C
		d = B
		goto c
	}
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if bl == 0 {
		s = C
		t = B
		goto d
	}
	D = n + -3
	at = 0
	au = base.B2i32(D != at)
	E = l0 + 19
	if E&3 == at {
		o = au
		c = E
		d = D
		goto c
	}
	if D == 0 {
		o = au
		c = E
		d = D
		goto c
	}
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if bm == 0 {
		s = E
		t = D
		goto d
	}
	av = n + -4
	o = base.B2i32(av != 0)
	c = l0 + 20
	d = av
	goto c
F:
	aA = az + -1
	if aA != 0 {
		O = O + 1
		az = aA
		goto E
	}
	goto g
a:
	m.StepsLeft = b
	return 0
f:
	*(*int32)(unsafe.Add(a, uint32(l))) = ae
	m.StepsLeft = b - 1
	bP = Fn536(m, l+22, 10, 8564939, l)
	a = m.M
	b = m.StepsLeft
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	if l1 == 0 {
		goto h
	}
	af = 8405805
	ag = 4
	aP = 0
	j = 5381
	f = aP
	H = aP
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aQ = ag + H
	if uint32(aQ) < 8 {
		goto M
	}
	q = 33
	bR = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[78]))))
	bS = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[79]))))
	bT = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[80]))))
	bU = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[81]))))
	bV = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[82]))))
	bW = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[83]))))
	bX = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[84]))))
	bY = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[85]))))
	j = (((((((j*q+bR)*q+bS)*q+bT)*q+bU)*q+bV)*q+bW)*q+bX)*q + bY
	f = f + 8
	H = H + -8
	goto L
N:
	if G == 0 {
		ae = aC
		goto f
	}
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(G)+8)))
	if bK != 4 {
		goto O
	}
	bL = *(*int32)(unsafe.Add(a, uint32(G)))
	Q = bL
P:
	if 4294967267 < uint32(Q+-32) {
		ae = Q
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = Q
	m.StepsLeft = b - 1
	Fn5355(m, 8513717, l+16)
	a = m.M
	b = m.StepsLeft
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	k = K
	goto b
J:
	u = V - F
	switch aE {
	default:
		ac = i
	case 1:
		goto Q
	case 2:
		aJ = i
		ab = u
		goto m
	case 3:
		goto R
	case 4:
		aH = i
		Z = u
		goto n
	case 5:
		goto S
	case 6:
		aF = i
		X = u
		goto o
	case 7:
		goto T
	}
U:
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bG = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aN = aM + (bG|ac)<<2
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	if aO != -1 {
		goto W
	}
	G = 0
X:
	goto N
p:
	bF = int32(*(*int8)(unsafe.Add(a, uint32(aL))))
	ac = aK*33 + bF
	goto U
m:
	bE = int32(*(*int8)(unsafe.Add(a, uint32(ab))))
	aK = aJ*33 + bE
	aL = ab + 1
	goto p
q:
	bD = int32(*(*int8)(unsafe.Add(a, uint32(aa))))
	aJ = aI*33 + bD
	ab = aa + 1
	goto m
n:
	bC = int32(*(*int8)(unsafe.Add(a, uint32(Z))))
	aI = aH*33 + bC
	aa = Z + 1
	goto q
r:
	bB = int32(*(*int8)(unsafe.Add(a, uint32(Y))))
	aH = aG*33 + bB
	Z = Y + 1
	goto n
o:
	bA = int32(*(*int8)(unsafe.Add(a, uint32(X))))
	aG = aF*33 + bA
	Y = X + 1
	goto r
T:
	bz = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[70]))))
	aF = i*33 + bz
	X = V - F + 1
	goto o
Q:
	aK = i
	aL = u
	goto p
R:
	aI = i
	aa = u
	goto q
S:
	aG = i
	Y = u
	goto r
W:
	P = aM + aO
	bH = *(*int32)(unsafe.Add(a, uint32(P)+16))
	if bH != ac|-2147483648 {
		goto i
	}
	ad = *(*int32)(unsafe.Add(a, uint32(P)+20))
	if ad == 0 {
		goto i
	}
	bI = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	if bI != W {
		goto i
	}
	m.StepsLeft = b - 1
	bJ = Fn7207(m, ad+16, V, W)
	a = m.M
	b = m.StepsLeft
	if bJ == 0 {
		G = P
		goto X
	}
i:
	aN = P + 12
	goto V
O:
	m.StepsLeft = b - 1
	bM = Fn5109(m, G, 0)
	a = m.M
	b = m.StepsLeft
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	Q = bM
	goto P
h:
	m.StepsLeft = b - 1
	r = Fn5392(m)
	a = m.M
	b = m.StepsLeft
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = 73014444032
	*(*int64)(unsafe.Add(a, uint32(r))) = 94489280513
	a3 = r + 16
	m.StepsLeft = b - 1
	cc = Fn1122(m, a3, 17, 1)
	a = m.M
	b = m.StepsLeft
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	if cc != -1 {
		goto Y
	}
	a4 = 0
	m.StepsLeft = b - 1
	Fn5355(m, 8405786, a4)
	a = m.M
	b = m.StepsLeft
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5416(m, r)
	a = m.M
	b = m.StepsLeft
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	k = a4
	goto b
Z:
	if a1 == 0 {
		goto h
	}
	a2 = 0
	m.StepsLeft = b - 1
	Fn6840(m, a2, 2, 8501469, a2)
	a = m.M
	b = m.StepsLeft
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	goto h
M:
	v = af - H
	switch aQ {
	default:
		am = j
	case 1:
		goto aa
	case 2:
		aV = j
		al = v
		goto s
	case 3:
		goto ab
	case 4:
		aT = j
		aj = v
		goto t
	case 5:
		goto ac
	case 6:
		aR = j
		ah = v
		goto u
	case 7:
		goto ad
	}
ae:
	aY = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	b6 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aZ = aY + (b6|am)<<2
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if a0 != -1 {
		goto ag
	}
	a1 = 0
ah:
	goto Z
v:
	b5 = int32(*(*int8)(unsafe.Add(a, uint32(aX))))
	am = aW*33 + b5
	goto ae
s:
	b4 = int32(*(*int8)(unsafe.Add(a, uint32(al))))
	aW = aV*33 + b4
	aX = al + 1
	goto v
w:
	b3 = int32(*(*int8)(unsafe.Add(a, uint32(ak))))
	aV = aU*33 + b3
	al = ak + 1
	goto s
t:
	b2 = int32(*(*int8)(unsafe.Add(a, uint32(aj))))
	aU = aT*33 + b2
	ak = aj + 1
	goto w
x:
	b1 = int32(*(*int8)(unsafe.Add(a, uint32(ai))))
	aT = aS*33 + b1
	aj = ai + 1
	goto t
u:
	b0 = int32(*(*int8)(unsafe.Add(a, uint32(ah))))
	aS = aR*33 + b0
	ai = ah + 1
	goto x
ad:
	bZ = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[78]))))
	aR = j*33 + bZ
	ah = af - H + 1
	goto u
aa:
	aW = j
	aX = v
	goto v
ab:
	aU = j
	ak = v
	goto w
ac:
	aS = j
	ai = v
	goto x
ag:
	R = aY + a0
	b7 = *(*int32)(unsafe.Add(a, uint32(R)+16))
	if b7 != am|-2147483648 {
		goto j
	}
	an = *(*int32)(unsafe.Add(a, uint32(R)+20))
	if an == 0 {
		goto j
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(an)+12))
	if b8 != ag {
		goto j
	}
	m.StepsLeft = b - 1
	b9 = Fn7207(m, an+16, af, ag)
	a = m.M
	b = m.StepsLeft
	if b9 == 0 {
		a1 = R
		goto ah
	}
j:
	aZ = R + 12
	goto af
Y:
	m.StepsLeft = b - 1
	g = Fn5392(m)
	a = m.M
	b = m.StepsLeft
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 94489280512
	*(*int64)(unsafe.Add(a, uint32(g))) = 94489280513
	a5 = 0
	a6 = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if a6 < a5 {
		goto e
	}
	m.StepsLeft = b - 1
	h = Fn569(m, a3, a6, 0)
	a = m.M
	b = m.StepsLeft
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	ci = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if uint32(ci) < 22 {
		goto ai
	}
	a7 = 16
	a8 = g + a7
	I = a7
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if I == 38 {
		goto ak
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(h+I))))
	if ao == 43 {
		ba = 46
		goto y
	}
	if ao != 61 {
		goto al
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if a9&64 != 0 {
		goto e
	}
	if a9&128 == 0 {
		goto z
	}
	m.StepsLeft = b - 1
	Fn7239(m, h)
	a = m.M
	b = m.StepsLeft
e:
	m.StepsLeft = b - 1
	Fn5355(m, 8401466, 0)
	a = m.M
	b = m.StepsLeft
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5416(m, r)
	a = m.M
	b = m.StepsLeft
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5416(m, g)
	a = m.M
	b = m.StepsLeft
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	k = a5
	goto b
z:
	m.StepsLeft = b - 1
	Fn5416(m, h)
	a = m.M
	b = m.StepsLeft
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	goto e
ai:
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if cx&64 != 0 {
		goto e
	}
	cy = *(*int32)(unsafe.Add(a, uint32(h)))
	bh = cy + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bh
	if bh != 0 {
		goto e
	}
	goto z
ak:
	bb = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if bb&64 != 0 {
		goto A
	}
	if bb&128 == 0 {
		goto am
	}
	m.StepsLeft = b - 1
	Fn7239(m, h)
	a = m.M
	b = m.StepsLeft
A:
	m.StepsLeft = b - 1
	Fn5416(m, r)
	a = m.M
	b = m.StepsLeft
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	bc = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+38)) = uint8(bc)
	bd = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*uint8)(unsafe.Add(a, uint32(a8+bd))) = uint8(bc)
	m.StepsLeft = b - 1
	w = Fn5300(m, l+22, bP, a8, bd)
	a = m.M
	b = m.StepsLeft
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if cm&64 != 0 {
		goto B
	}
	cn = *(*int32)(unsafe.Add(a, uint32(g)))
	be = cn + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = be
	if be != 0 {
		goto B
	}
	m.StepsLeft = b - 1
	Fn5416(m, g)
	a = m.M
	b = m.StepsLeft
	co = m.ExcPending
	if co != 0 {
		goto a
	}
B:
	cp = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	cq = *(*int32)(unsafe.Add(a, uint32(w)+12))
	m.StepsLeft = b - 1
	x = Fn1656(m, y, cp, w+16, cq, 1)
	a = m.M
	b = m.StepsLeft
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(w)+4)))
	if cs&64 != 0 {
		goto C
	}
	ct = *(*int32)(unsafe.Add(a, uint32(w)))
	bf = ct + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bf
	if bf != 0 {
		goto C
	}
	m.StepsLeft = b - 1
	Fn5416(m, w)
	a = m.M
	b = m.StepsLeft
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
C:
	J = 0
	if x == J {
		k = J
		goto b
	}
	cv = *(*int32)(unsafe.Add(a, uint32(x)+12))
	if uint32(cv) <= 12 {
		goto an
	}
	k = x
	goto b
y:
	*(*uint8)(unsafe.Add(a, uint32(g+I))) = uint8(ba)
	I = I + 1
	goto aj
al:
	ba = ao
	goto y
am:
	m.StepsLeft = b - 1
	Fn5416(m, h)
	a = m.M
	b = m.StepsLeft
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	goto A
an:
	bg = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if bg&64 != 0 {
		k = J
		goto b
	}
	if bg&128 != 0 {
		m.StepsLeft = b - 1
		Fn7239(m, x)
		a = m.M
		b = m.StepsLeft
		k = J
		goto b
	}
	m.StepsLeft = b - 1
	Fn5416(m, x)
	a = m.M
	b = m.StepsLeft
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	k = J
	goto b
}
func Fn1734(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var L, aL, c, N, O, P, aM, v, aN, Q, aO, aP, aQ, e, aR, R int32
	var g, aS, p, aT, q, aU, r, aV, w, h, S, T, U, V, x, W int32
	var X, Y, y, Z, aa, aW, k, ab, ac, z, aX, aY, ad, aZ, a0, ae int32
	var af, ag, ah, ai, aj, ak, a1, a2, al, am, a3, an, ao, a4, a5, a6 int32
	var a7, a8, a9, A, l, B, C, ba, ap, bb, bc, bd, be, bf, bg, aq int32
	var bh, bi, bj, D, ar, as, bk, bl, bm, at, bn, bo, d, bp, s, bq int32
	var t, br, au, u, bs, E, i, av, aw, ax, ay, F, az, aA, aB, G int32
	var aC, aD, bt, n, j, o, bu, aE, aF, bv, bw, bx, by, aG, f, aH int32
	var bz, bA, H, I, bB, bC, bD, aI, J, K, aJ, bE, bF, aK, bG, bH int32
	_ = bx
	L = 0
	aL = m.G0
	c = aL - 224
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+220)) = L
	N = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	O = -3
	if uint32(O) < uint32(N+O) {
		goto n
	}
	P = 1
	m.StepsLeft = b - 1
	Fn3420(m, P, 2)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	ae = P
	af = L
	ag = 0
o:
	ah = ae
	ai = af
	aj = ag
	ak = 0
p:
	m.StepsLeft = b - 1
	Fn3421(m, ah, ai, 0, ak, aj)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
b:
	m.G0 = c + 224
	m.StepsLeft = b
	return
g:
	if uint32(ac) < 4096 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 4096
	m.StepsLeft = b - 1
	Fn6840(m, 0, 2, 8417049, c)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
n:
	v = l0 + 48
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if aN != 6 {
		goto r
	}
	Q = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = Q
	e = Q
s:
	if e != 0 {
		goto t
	}
	aR = *(*int32)(unsafe.Add(a, 12))
	ac = aR
u:
	if N == 1 {
		goto g
	}
	z = l0 + 64
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if aX != 4 {
		goto v
	}
	aY = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(c)+220)) = aY
	goto g
a:
	m.StepsLeft = b
	return
i:
	ah = 9
	ai = 1
	aj = v
	ak = 16
	goto p
r:
	m.StepsLeft = b - 1
	aO = Fn3453(m, v, c+8, 1)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if aO == 0 {
		goto i
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	e = aQ
	goto s
t:
	R = *(*int32)(unsafe.Add(a, uint32(e)+12))
	g = e + 16
	if g&3 == 0 {
		h = g
		goto c
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if aS != 0 {
		goto w
	}
	ab = g - g
x:
	if R == ab {
		ac = R
		goto u
	}
	goto i
d:
	ab = k - g
	goto x
c:
	S = h + -5
	T = h + -4
y:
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
		goto y
	}
	Y = V
	y = x
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Z = 1
	aa = Y + Z
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if aW != 0 {
		Y = aa
		y = y + Z
		goto z
	}
	k = aa
	goto d
w:
	p = e + 17
	if p&3 == 0 {
		h = p
		goto c
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if aT == 0 {
		k = p
		goto d
	}
	q = e + 18
	if q&3 == 0 {
		h = q
		goto c
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if aU == 0 {
		k = q
		goto d
	}
	r = e + 19
	if r&3 == 0 {
		h = r
		goto c
	}
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if aV == 0 {
		k = r
		goto d
	}
	w = e + 20
	if w&3 != 0 {
		k = w
		goto d
	}
	h = w
	goto c
v:
	ad = 2
	m.StepsLeft = b - 1
	aZ = Fn3446(m, z, c+220, ad)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	if aZ != 0 {
		goto g
	}
	ae = 9
	af = ad
	ag = z
	goto o
q:
	al = *(*int32)(unsafe.Add(a, uint32(c)+220))
	if al&-1073746109 == 0 {
		goto A
	}
	am = 0
	m.StepsLeft = b - 1
	Fn6840(m, am, 2, 8461217, am)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
A:
	an = c + 172
	ao = 0
	base.MemoryFill(m, an, ao, int32(48))
	m.StepsLeft = b - 1
	a4 = Fn1706(m, e+16, al&4284, ao, an)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	switch a4 + 3 {
	case 0:
		goto h
	default:
	case 3:
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
C:
	m.StepsLeft = b - 1
	a8 = Fn5200(m)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = a8
	A = 0
	l = A
	B = A
	C = A
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ba = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if uint32(ba) <= uint32(B) {
		goto E
	}
	ap = *(*int32)(unsafe.Add(a, _consts[86]))
	if ap == 0 {
		goto j
	}
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	if bb == 0 {
		goto j
	}
	bc = *(*int32)(unsafe.Add(a, uint32(c)+188))
	bd = *(*int32)(unsafe.Add(a, uint32(bc+l)))
	m.StepsLeft = b - 1
	be = Fn2810(m, bd, 0)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	if be != 0 {
		aG = 1
		goto F
	}
j:
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(c)+223)))
	if bg&64 == 0 {
		goto G
	}
	aq = c + 8
	base.MemoryFill(m, aq, int32(0), int32(144))
	bh = *(*int32)(unsafe.Add(a, uint32(c)+188))
	bi = *(*int32)(unsafe.Add(a, uint32(bh+l)))
	bj = m.G0
	D = bj - 16
	m.G0 = D
	m.StepsLeft = b - 1
	ar = Fn7001(m, bi, D+12, 28034728, 28034732, 1)
	a = m.M
	b = m.StepsLeft
	as = -1
	if ar != as {
		goto H
	}
	*(*int32)(unsafe.Add(a, _consts[67])) = 44
	at = as
I:
	m.G0 = D + 16
	if at != 0 {
		goto k
	}
	bn = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if bn&61440 != 16384 {
		goto k
	}
G:
	bo = *(*int32)(unsafe.Add(a, uint32(c)+188))
	d = *(*int32)(unsafe.Add(a, uint32(bo+l)))
	if d&3 == 0 {
		i = d
		goto e
	}
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if bp != 0 {
		goto J
	}
	j = d - d
K:
	m.StepsLeft = b - 1
	o = Fn5415(m, j&-8+24)
	a = m.M
	b = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = j
	aE = 0
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = aE
	*(*int64)(unsafe.Add(a, uint32(o))) = 94489280513
	aF = o + 16
	if j == aE {
		goto L
	}
	base.MemoryCopy(m, aF, d, j)
L:
	bv = 0
	*(*uint8)(unsafe.Add(a, uint32(aF+j))) = uint8(bv)
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = 262
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = o
	bw = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	bx = Fn5241(m, bw, c+152)
	a = m.M
	b = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto a
	}
k:
	aG = C
F:
	l = l + 4
	B = B + 1
	C = aG
	goto D
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(l1))) = 10170688
	goto b
B:
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if a6 == 0 {
		goto h
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+188))
	if a7 != 0 {
		goto C
	}
	goto h
E:
	f = c + 172
	aH = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if aH == 0 {
		goto l
	}
	bz = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bA = *(*int32)(unsafe.Add(a, uint32(f)))
	H = bA
	I = aH + bz<<2
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if H == 0 {
		goto N
	}
	bB = *(*int32)(unsafe.Add(a, uint32(I)))
	m.StepsLeft = b - 1
	Fn7238(m, bB)
	a = m.M
	b = m.StepsLeft
	H = H + -1
	I = I + 4
	goto M
H:
	bk = 0
	bl = *(*int32)(unsafe.Add(a, _consts[87]))
	m.StepsLeft = b - 1
	bm = Fn6992(m, ar, bl, aq, bk)
	a = m.M
	b = m.StepsLeft
	at = bm
	goto I
f:
	j = n - d
	goto K
e:
	av = i + -5
	aw = i + -4
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ax = 4
	ay = av + ax
	F = aw + ax
	az = *(*int32)(unsafe.Add(a, uint32(F)))
	aA = -2139062144
	if (16843008-az|az)&aA == aA {
		av = ay
		aw = F
		goto O
	}
	aB = ay
	G = F
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aC = 1
	aD = aB + aC
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if bt != 0 {
		aB = aD
		G = G + aC
		goto P
	}
	n = aD
	goto f
J:
	s = d + 1
	if s&3 == 0 {
		i = s
		goto e
	}
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if bq == 0 {
		n = s
		goto f
	}
	t = d + 2
	if t&3 == 0 {
		i = t
		goto e
	}
	br = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if br == 0 {
		n = t
		goto f
	}
	au = 3
	u = d + au
	if u&au == 0 {
		i = u
		goto e
	}
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if bs == 0 {
		n = u
		goto f
	}
	E = d + 4
	if E&3 != 0 {
		n = E
		goto f
	}
	i = E
	goto e
Q:
	if C&1 == 0 {
		goto b
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l1)))
	bG = *(*int32)(unsafe.Add(a, uint32(aK)+24))
	if bG != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn5253(m, aK)
	a = m.M
	b = m.StepsLeft
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	bD = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if bD == 0 {
		goto m
	}
	aI = 0
	J = aI
	K = aI
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(f)+20))
	bE = *(*int32)(unsafe.Add(a, uint32(f)))
	if uint32(bE) <= uint32(J) {
		goto S
	}
	bF = *(*int32)(unsafe.Add(a, uint32(aJ+K)))
	m.StepsLeft = b - 1
	Fn7238(m, bF)
	a = m.M
	b = m.StepsLeft
	J = J + 1
	K = K + 4
	goto R
N:
	bC = *(*int32)(unsafe.Add(a, uint32(f)+16))
	m.StepsLeft = b - 1
	Fn7238(m, bC)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 0
	goto l
m:
	goto Q
S:
	m.StepsLeft = b - 1
	Fn7238(m, aJ)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = 0
	goto m
}
func Fn1761(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aR, aS, aT, q, c, ae, cL, D, ft, fu, fv, fw, fx, fy, fz, fA int32
	var R, fB, cM, aU, fC, cN, aV, fD, cO, aW, fE, cP, aX, fF, cQ, aY int32
	var fG, cR, cS, fH, aZ, cT, fI, cU, cV, aE, fJ, a0, fK, fL, af, fM int32
	var fN, fO, fP, cW, a1, a2, cX, r, d, ag, cY, E, fQ, fR, fS, fT int32
	var fU, fV, fW, fX, S, fY, cZ, a3, fZ, c0, a4, f0, c1, a5, f1, c2 int32
	var a6, f2, c3, a7, f3, c4, c5, f4, a8, c6, f5, c7, c8, aF, f6, a9 int32
	var f7, f8, ah, f9, ga, gb, gc, c9, ba, bb, da, s, e, ai, db, F int32
	var gd, ge, gf, gg, gh, gi, gj, gk, T, gl, dc, bc, gm, dd, bd, gn int32
	var de, be, gp, df, bf, gq, dg, bg, gr, dh, di, gs, bh, dj, gt, dk int32
	var dl, aG, gu, bi, gv, gw, aj, gx, gy, gz, gA, dm, bj, bk, dn, t int32
	var f, ak, do, G, gB, gC, gD, gE, gF, gG, gH, gI, U, gJ, dp, bl int32
	var gK, dq, bm, gL, dr, bn, gM, ds, bo, gN, dt, bp, gO, du, dv, gP int32
	var bq, dw, gQ, dx, dy, aH, gR, br, gS, gT, al, gU, gV, gW, gX, dz int32
	var bs, bt, dA, u, g, am, dB, H, gY, gZ, g0, g1, g2, g3, g4, g5 int32
	var V, g6, dC, bu, g7, dD, bv, g8, dE, bw, g9, dF, bx, ha, dG, by int32
	var hb, dH, dI, hc, bz, dJ, hd, dK, dL, aI, he, bA, hf, hg, an, hh int32
	var hi, hj, hk, dM, bB, bC, dN, v, h, ao, dO, I, hl, hm, hn, ho int32
	var hp, hq, hr, hs, W, ht, dP, bD, hu, dQ, bE, hv, dR, bF, hw, dS int32
	var bG, hx, dT, bH, hy, dU, dV, hz, bI, dW, hA, dX, dY, aJ, hB, bJ int32
	var hC, hD, ap, hE, hF, hG, hH, dZ, bK, bL, d0, w, i, aq, d1, J int32
	var hI, hJ, hK, hL, hM, hN, hO, hP, X, hQ, d2, bM, hR, d3, bN, hS int32
	var d4, bO, hT, d5, bP, hU, d6, bQ, hV, d7, d8, hW, bR, d9, hX, ea int32
	var eb, aK, hY, bS, hZ, h0, ar, h1, h2, h3, h4, ec, bT, bU, ed, x int32
	var j, as, ee, K, h5, h6, h7, h8, h9, ia, ib, ic, Y, id, ef, bV int32
	var ie, eg, bW, ig, eh, bX, ih, ei, bY, ii, ej, bZ, ij, ek, el, ik int32
	var b0, em, il, en, eo, aL, im, b1, in, io, at, ip, iq, ir, is, ep int32
	var b2, b3, eq, y, k, au, er, L, it, iu, iv, iw, ix, iy, iz, iA int32
	var Z, iB, es, b4, iC, et, b5, iD, eu, b6, iE, ev, b7, iF, ew, b8 int32
	var iG, ex, ey, iH, b9, ez, iI, eA, eB, aM, iJ, ca, iK, iL, av, iM int32
	var iN, iO, iP, eC, cb, cc, eD, z, l, aw, eE, N, iQ, iR, iS, iT int32
	var iU, iV, iW, iX, aa, iY, eF, cd, iZ, eG, ce, i0, eH, cf, i1, eI int32
	var cg, i2, eJ, ch, i3, eK, eL, i4, ci, eM, i5, eN, eO, aN, i6, cj int32
	var i7, i8, ax, i9, ja, jb, jc, eP, ck, cl, eQ, A, n, ay, eR, O int32
	var jd, je, jf, jg, jh, ji, jj, jk, ab, jl, eS, cm, jm, eT, cn, jn int32
	var eU, co, jo, eV, cp, jp, eW, cq, jq, eX, eY, jr, cr, eZ, js, e0 int32
	var e1, aO, jt, cs, ju, jv, az, jw, jx, jy, jz, e2, ct, cu, e3, B int32
	var o, aA, e4, P, jA, jB, jC, jD, jE, jF, jG, jH, ac, jI, e5, cv int32
	var jJ, e6, cw, jK, e7, cx, jL, e8, cy, jM, e9, cz, jN, fa, fb, jO int32
	var cA, fc, jP, fd, fe, aP, jQ, cB, jR, jS, aB, jT, jU, jV, jW, ff int32
	var cC, cD, fg, C, p, aC, fh, Q, jX, jY, jZ, j0, j1, j2, j3, j4 int32
	var ad, j5, fi, cE, j6, fj, cF, j7, fk, cG, j8, fl, cH, j9, fm, cI int32
	var ka, fn, fo, kb, cJ, fp, kc, fq, fr, aQ, kd, cK, ke, kf, aD, kg int32
	var kh, ki, kj, fs int32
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
	if uint32(cL) < 8 {
		goto a2
	}
	D = 33
	ft = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[88]))))
	fu = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[89]))))
	fv = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[90]))))
	fw = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[91]))))
	fx = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[92]))))
	fy = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[93]))))
	fz = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[94]))))
	fA = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[95]))))
	q = (((((((q*D+ft)*D+fu)*D+fv)*D+fw)*D+fx)*D+fy)*D+fz)*D + fA
	c = c + 8
	ae = ae + -8
	goto a1
o:
	a1 = 8448629
	a2 = 3
	cX = 0
	r = 5381
	d = cX
	ag = cX
a3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cY = a2 + ag
	if uint32(cY) < 8 {
		goto a4
	}
	E = 33
	fQ = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[96]))))
	fR = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[97]))))
	fS = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[98]))))
	fT = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[99]))))
	fU = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[100]))))
	fV = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[101]))))
	fW = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[102]))))
	fX = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[103]))))
	r = (((((((r*E+fQ)*E+fR)*E+fS)*E+fT)*E+fU)*E+fV)*E+fW)*E + fX
	d = d + 8
	ag = ag + -8
	goto a3
a5:
	if af == 0 {
		goto o
	}
	fM = int32(*(*uint8)(unsafe.Add(a, uint32(af)+8)))
	if fM != 4 {
		goto a6
	}
	fN = *(*int32)(unsafe.Add(a, uint32(af)))
	cW = fN
a7:
	*(*int64)(unsafe.Add(a, uint32(l1))) = base.I64_extend_i32_s(cW)
	goto o
a2:
	R = aS - ae
	switch cL {
	default:
		aZ = q
	case 1:
		goto a8
	case 2:
		cQ = q
		aY = R
		goto p
	case 3:
		goto a9
	case 4:
		cO = q
		aW = R
		goto q
	case 5:
		goto ba
	case 6:
		cM = q
		aU = R
		goto r
	case 7:
		goto bb
	}
bc:
	cT = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	fI = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	cU = cT + (fI|aZ)<<2
bd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	if cV != -1 {
		goto be
	}
	af = 0
bf:
	goto a5
s:
	fH = int32(*(*int8)(unsafe.Add(a, uint32(cS))))
	aZ = cR*33 + fH
	goto bc
p:
	fG = int32(*(*int8)(unsafe.Add(a, uint32(aY))))
	cR = cQ*33 + fG
	cS = aY + 1
	goto s
t:
	fF = int32(*(*int8)(unsafe.Add(a, uint32(aX))))
	cQ = cP*33 + fF
	aY = aX + 1
	goto p
q:
	fE = int32(*(*int8)(unsafe.Add(a, uint32(aW))))
	cP = cO*33 + fE
	aX = aW + 1
	goto t
u:
	fD = int32(*(*int8)(unsafe.Add(a, uint32(aV))))
	cO = cN*33 + fD
	aW = aV + 1
	goto q
r:
	fC = int32(*(*int8)(unsafe.Add(a, uint32(aU))))
	cN = cM*33 + fC
	aV = aU + 1
	goto u
bb:
	fB = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[88]))))
	cM = q*33 + fB
	aU = aS - ae + 1
	goto r
a8:
	cR = q
	cS = R
	goto s
a9:
	cP = q
	aX = R
	goto t
ba:
	cN = q
	aV = R
	goto u
be:
	aE = cT + cV
	fJ = *(*int32)(unsafe.Add(a, uint32(aE)+16))
	if fJ != aZ|-2147483648 {
		goto b
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(aE)+20))
	if a0 == 0 {
		goto b
	}
	fK = *(*int32)(unsafe.Add(a, uint32(a0)+12))
	if fK != aT {
		goto b
	}
	m.StepsLeft = b - 1
	fL = Fn7207(m, a0+16, aS, aT)
	a = m.M
	b = m.StepsLeft
	if fL == 0 {
		af = aE
		goto bf
	}
b:
	cU = aE + 12
	goto bd
a6:
	m.StepsLeft = b - 1
	fO = Fn5109(m, af, 0)
	a = m.M
	b = m.StepsLeft
	fP = m.ExcPending
	if fP == 0 {
		cW = fO
		goto a7
	}
a:
	m.StepsLeft = b
	return
v:
	ba = 8491970
	bb = 4
	da = 0
	s = 5381
	e = da
	ai = da
bg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	db = bb + ai
	if uint32(db) < 8 {
		goto bh
	}
	F = 33
	gd = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[104]))))
	ge = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[105]))))
	gf = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[106]))))
	gg = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[107]))))
	gh = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[108]))))
	gi = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[109]))))
	gj = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[110]))))
	gk = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[111]))))
	s = (((((((s*F+gd)*F+ge)*F+gf)*F+gg)*F+gh)*F+gi)*F+gj)*F + gk
	e = e + 8
	ai = ai + -8
	goto bg
bi:
	if ah == 0 {
		goto v
	}
	f9 = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+8)))
	if f9 != 4 {
		goto bj
	}
	ga = *(*int32)(unsafe.Add(a, uint32(ah)))
	c9 = ga
bk:
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = base.I64_extend_i32_s(c9)
	goto v
a4:
	S = a1 - ag
	switch cY {
	default:
		a8 = r
	case 1:
		goto bl
	case 2:
		c3 = r
		a7 = S
		goto w
	case 3:
		goto bm
	case 4:
		c1 = r
		a5 = S
		goto x
	case 5:
		goto bn
	case 6:
		cZ = r
		a3 = S
		goto y
	case 7:
		goto bo
	}
bp:
	c6 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f5 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	c7 = c6 + (f5|a8)<<2
bq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	if c8 != -1 {
		goto br
	}
	ah = 0
bs:
	goto bi
z:
	f4 = int32(*(*int8)(unsafe.Add(a, uint32(c5))))
	a8 = c4*33 + f4
	goto bp
w:
	f3 = int32(*(*int8)(unsafe.Add(a, uint32(a7))))
	c4 = c3*33 + f3
	c5 = a7 + 1
	goto z
A:
	f2 = int32(*(*int8)(unsafe.Add(a, uint32(a6))))
	c3 = c2*33 + f2
	a7 = a6 + 1
	goto w
x:
	f1 = int32(*(*int8)(unsafe.Add(a, uint32(a5))))
	c2 = c1*33 + f1
	a6 = a5 + 1
	goto A
B:
	f0 = int32(*(*int8)(unsafe.Add(a, uint32(a4))))
	c1 = c0*33 + f0
	a5 = a4 + 1
	goto x
y:
	fZ = int32(*(*int8)(unsafe.Add(a, uint32(a3))))
	c0 = cZ*33 + fZ
	a4 = a3 + 1
	goto B
bo:
	fY = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[96]))))
	cZ = r*33 + fY
	a3 = a1 - ag + 1
	goto y
bl:
	c4 = r
	c5 = S
	goto z
bm:
	c2 = r
	a6 = S
	goto A
bn:
	c0 = r
	a4 = S
	goto B
br:
	aF = c6 + c8
	f6 = *(*int32)(unsafe.Add(a, uint32(aF)+16))
	if f6 != a8|-2147483648 {
		goto c
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(aF)+20))
	if a9 == 0 {
		goto c
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(a9)+12))
	if f7 != a2 {
		goto c
	}
	m.StepsLeft = b - 1
	f8 = Fn7207(m, a9+16, a1, a2)
	a = m.M
	b = m.StepsLeft
	if f8 == 0 {
		ah = aF
		goto bs
	}
c:
	c7 = aF + 12
	goto bq
bj:
	m.StepsLeft = b - 1
	gb = Fn5109(m, ah, 0)
	a = m.M
	b = m.StepsLeft
	gc = m.ExcPending
	if gc != 0 {
		goto a
	}
	c9 = gb
	goto bk
C:
	bj = 8467006
	bk = 5
	dn = 0
	t = 5381
	f = dn
	ak = dn
bt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	do = bk + ak
	if uint32(do) < 8 {
		goto bu
	}
	G = 33
	gB = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[112]))))
	gC = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[113]))))
	gD = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[114]))))
	gE = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[115]))))
	gF = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[116]))))
	gG = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[117]))))
	gH = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[118]))))
	gI = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[119]))))
	t = (((((((t*G+gB)*G+gC)*G+gD)*G+gE)*G+gF)*G+gG)*G+gH)*G + gI
	f = f + 8
	ak = ak + -8
	goto bt
bv:
	if aj == 0 {
		goto C
	}
	gx = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+8)))
	if gx != 4 {
		goto bw
	}
	gy = *(*int32)(unsafe.Add(a, uint32(aj)))
	dm = gy
bx:
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = dm
	goto C
bh:
	T = ba - ai
	switch db {
	default:
		bh = s
	case 1:
		goto by
	case 2:
		dg = s
		bg = T
		goto D
	case 3:
		goto bz
	case 4:
		de = s
		be = T
		goto E
	case 5:
		goto bA
	case 6:
		dc = s
		bc = T
		goto F
	case 7:
		goto bB
	}
bC:
	dj = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	gt = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	dk = dj + (gt|bh)<<2
bD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	if dl != -1 {
		goto bE
	}
	aj = 0
bF:
	goto bv
G:
	gs = int32(*(*int8)(unsafe.Add(a, uint32(di))))
	bh = dh*33 + gs
	goto bC
D:
	gr = int32(*(*int8)(unsafe.Add(a, uint32(bg))))
	dh = dg*33 + gr
	di = bg + 1
	goto G
H:
	gq = int32(*(*int8)(unsafe.Add(a, uint32(bf))))
	dg = df*33 + gq
	bg = bf + 1
	goto D
E:
	gp = int32(*(*int8)(unsafe.Add(a, uint32(be))))
	df = de*33 + gp
	bf = be + 1
	goto H
I:
	gn = int32(*(*int8)(unsafe.Add(a, uint32(bd))))
	de = dd*33 + gn
	be = bd + 1
	goto E
F:
	gm = int32(*(*int8)(unsafe.Add(a, uint32(bc))))
	dd = dc*33 + gm
	bd = bc + 1
	goto I
bB:
	gl = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[104]))))
	dc = s*33 + gl
	bc = ba - ai + 1
	goto F
by:
	dh = s
	di = T
	goto G
bz:
	df = s
	bf = T
	goto H
bA:
	dd = s
	bd = T
	goto I
bE:
	aG = dj + dl
	gu = *(*int32)(unsafe.Add(a, uint32(aG)+16))
	if gu != bh|-2147483648 {
		goto d
	}
	bi = *(*int32)(unsafe.Add(a, uint32(aG)+20))
	if bi == 0 {
		goto d
	}
	gv = *(*int32)(unsafe.Add(a, uint32(bi)+12))
	if gv != bb {
		goto d
	}
	m.StepsLeft = b - 1
	gw = Fn7207(m, bi+16, ba, bb)
	a = m.M
	b = m.StepsLeft
	if gw == 0 {
		aj = aG
		goto bF
	}
d:
	dk = aG + 12
	goto bD
bw:
	m.StepsLeft = b - 1
	gz = Fn5109(m, aj, 0)
	a = m.M
	b = m.StepsLeft
	gA = m.ExcPending
	if gA != 0 {
		goto a
	}
	dm = gz
	goto bx
J:
	bs = 8498846
	bt = 3
	dA = 0
	u = 5381
	g = dA
	am = dA
bG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dB = bt + am
	if uint32(dB) < 8 {
		goto bH
	}
	H = 33
	gY = int32(*(*int8)(unsafe.Add(a, uint32(g)+uint32(_consts[120]))))
	gZ = int32(*(*int8)(unsafe.Add(a, uint32(g)+uint32(_consts[121]))))
	g0 = int32(*(*int8)(unsafe.Add(a, uint32(g)+uint32(_consts[122]))))
	g1 = int32(*(*int8)(unsafe.Add(a, uint32(g)+uint32(_consts[123]))))
	g2 = int32(*(*int8)(unsafe.Add(a, uint32(g)+uint32(_consts[124]))))
	g3 = int32(*(*int8)(unsafe.Add(a, uint32(g)+uint32(_consts[125]))))
	g4 = int32(*(*int8)(unsafe.Add(a, uint32(g)+uint32(_consts[126]))))
	g5 = int32(*(*int8)(unsafe.Add(a, uint32(g)+uint32(_consts[127]))))
	u = (((((((u*H+gY)*H+gZ)*H+g0)*H+g1)*H+g2)*H+g3)*H+g4)*H + g5
	g = g + 8
	am = am + -8
	goto bG
bI:
	if al == 0 {
		goto J
	}
	gU = int32(*(*uint8)(unsafe.Add(a, uint32(al)+8)))
	if gU != 4 {
		goto bJ
	}
	gV = *(*int32)(unsafe.Add(a, uint32(al)))
	dz = gV
bK:
	*(*int64)(unsafe.Add(a, uint32(l1)+16)) = base.I64_extend_i32_s(dz)
	goto J
bu:
	U = bj - ak
	switch do {
	default:
		bq = t
	case 1:
		goto bL
	case 2:
		dt = t
		bp = U
		goto K
	case 3:
		goto bM
	case 4:
		dr = t
		bn = U
		goto L
	case 5:
		goto bN
	case 6:
		dp = t
		bl = U
		goto M
	case 7:
		goto bO
	}
bP:
	dw = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	gQ = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	dx = dw + (gQ|bq)<<2
bQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	if dy != -1 {
		goto bR
	}
	al = 0
bS:
	goto bI
N:
	gP = int32(*(*int8)(unsafe.Add(a, uint32(dv))))
	bq = du*33 + gP
	goto bP
K:
	gO = int32(*(*int8)(unsafe.Add(a, uint32(bp))))
	du = dt*33 + gO
	dv = bp + 1
	goto N
O:
	gN = int32(*(*int8)(unsafe.Add(a, uint32(bo))))
	dt = ds*33 + gN
	bp = bo + 1
	goto K
L:
	gM = int32(*(*int8)(unsafe.Add(a, uint32(bn))))
	ds = dr*33 + gM
	bo = bn + 1
	goto O
P:
	gL = int32(*(*int8)(unsafe.Add(a, uint32(bm))))
	dr = dq*33 + gL
	bn = bm + 1
	goto L
M:
	gK = int32(*(*int8)(unsafe.Add(a, uint32(bl))))
	dq = dp*33 + gK
	bm = bl + 1
	goto P
bO:
	gJ = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[112]))))
	dp = t*33 + gJ
	bl = bj - ak + 1
	goto M
bL:
	du = t
	dv = U
	goto N
bM:
	ds = t
	bo = U
	goto O
bN:
	dq = t
	bm = U
	goto P
bR:
	aH = dw + dy
	gR = *(*int32)(unsafe.Add(a, uint32(aH)+16))
	if gR != bq|-2147483648 {
		goto e
	}
	br = *(*int32)(unsafe.Add(a, uint32(aH)+20))
	if br == 0 {
		goto e
	}
	gS = *(*int32)(unsafe.Add(a, uint32(br)+12))
	if gS != bk {
		goto e
	}
	m.StepsLeft = b - 1
	gT = Fn7207(m, br+16, bj, bk)
	a = m.M
	b = m.StepsLeft
	if gT == 0 {
		al = aH
		goto bS
	}
e:
	dx = aH + 12
	goto bQ
bJ:
	m.StepsLeft = b - 1
	gW = Fn5109(m, al, 0)
	a = m.M
	b = m.StepsLeft
	gX = m.ExcPending
	if gX != 0 {
		goto a
	}
	dz = gW
	goto bK
Q:
	bB = 8499174
	bC = 3
	dN = 0
	v = 5381
	h = dN
	ao = dN
bT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dO = bC + ao
	if uint32(dO) < 8 {
		goto bU
	}
	I = 33
	hl = int32(*(*int8)(unsafe.Add(a, uint32(h)+uint32(_consts[128]))))
	hm = int32(*(*int8)(unsafe.Add(a, uint32(h)+uint32(_consts[129]))))
	hn = int32(*(*int8)(unsafe.Add(a, uint32(h)+uint32(_consts[130]))))
	ho = int32(*(*int8)(unsafe.Add(a, uint32(h)+uint32(_consts[131]))))
	hp = int32(*(*int8)(unsafe.Add(a, uint32(h)+uint32(_consts[132]))))
	hq = int32(*(*int8)(unsafe.Add(a, uint32(h)+uint32(_consts[133]))))
	hr = int32(*(*int8)(unsafe.Add(a, uint32(h)+uint32(_consts[134]))))
	hs = int32(*(*int8)(unsafe.Add(a, uint32(h)+uint32(_consts[135]))))
	v = (((((((v*I+hl)*I+hm)*I+hn)*I+ho)*I+hp)*I+hq)*I+hr)*I + hs
	h = h + 8
	ao = ao + -8
	goto bT
bV:
	if an == 0 {
		goto Q
	}
	hh = int32(*(*uint8)(unsafe.Add(a, uint32(an)+8)))
	if hh != 4 {
		goto bW
	}
	hi = *(*int32)(unsafe.Add(a, uint32(an)))
	dM = hi
bX:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = dM
	goto Q
bH:
	V = bs - am
	switch dB {
	default:
		bz = u
	case 1:
		goto bY
	case 2:
		dG = u
		by = V
		goto R
	case 3:
		goto bZ
	case 4:
		dE = u
		bw = V
		goto S
	case 5:
		goto b0
	case 6:
		dC = u
		bu = V
		goto T
	case 7:
		goto b1
	}
b2:
	dJ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	hd = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	dK = dJ + (hd|bz)<<2
b3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	if dL != -1 {
		goto b4
	}
	an = 0
b5:
	goto bV
U:
	hc = int32(*(*int8)(unsafe.Add(a, uint32(dI))))
	bz = dH*33 + hc
	goto b2
R:
	hb = int32(*(*int8)(unsafe.Add(a, uint32(by))))
	dH = dG*33 + hb
	dI = by + 1
	goto U
V:
	ha = int32(*(*int8)(unsafe.Add(a, uint32(bx))))
	dG = dF*33 + ha
	by = bx + 1
	goto R
S:
	g9 = int32(*(*int8)(unsafe.Add(a, uint32(bw))))
	dF = dE*33 + g9
	bx = bw + 1
	goto V
W:
	g8 = int32(*(*int8)(unsafe.Add(a, uint32(bv))))
	dE = dD*33 + g8
	bw = bv + 1
	goto S
T:
	g7 = int32(*(*int8)(unsafe.Add(a, uint32(bu))))
	dD = dC*33 + g7
	bv = bu + 1
	goto W
b1:
	g6 = int32(*(*int8)(unsafe.Add(a, uint32(g)+uint32(_consts[120]))))
	dC = u*33 + g6
	bu = bs - am + 1
	goto T
bY:
	dH = u
	dI = V
	goto U
bZ:
	dF = u
	bx = V
	goto V
b0:
	dD = u
	bv = V
	goto W
b4:
	aI = dJ + dL
	he = *(*int32)(unsafe.Add(a, uint32(aI)+16))
	if he != bz|-2147483648 {
		goto f
	}
	bA = *(*int32)(unsafe.Add(a, uint32(aI)+20))
	if bA == 0 {
		goto f
	}
	hf = *(*int32)(unsafe.Add(a, uint32(bA)+12))
	if hf != bt {
		goto f
	}
	m.StepsLeft = b - 1
	hg = Fn7207(m, bA+16, bs, bt)
	a = m.M
	b = m.StepsLeft
	if hg == 0 {
		an = aI
		goto b5
	}
f:
	dK = aI + 12
	goto b3
bW:
	m.StepsLeft = b - 1
	hj = Fn5109(m, an, 0)
	a = m.M
	b = m.StepsLeft
	hk = m.ExcPending
	if hk != 0 {
		goto a
	}
	dM = hj
	goto bX
X:
	bK = 8396796
	bL = 4
	d0 = 0
	w = 5381
	i = d0
	aq = d0
b6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d1 = bL + aq
	if uint32(d1) < 8 {
		goto b7
	}
	J = 33
	hI = int32(*(*int8)(unsafe.Add(a, uint32(i)+uint32(_consts[136]))))
	hJ = int32(*(*int8)(unsafe.Add(a, uint32(i)+uint32(_consts[88]))))
	hK = int32(*(*int8)(unsafe.Add(a, uint32(i)+uint32(_consts[89]))))
	hL = int32(*(*int8)(unsafe.Add(a, uint32(i)+uint32(_consts[90]))))
	hM = int32(*(*int8)(unsafe.Add(a, uint32(i)+uint32(_consts[91]))))
	hN = int32(*(*int8)(unsafe.Add(a, uint32(i)+uint32(_consts[92]))))
	hO = int32(*(*int8)(unsafe.Add(a, uint32(i)+uint32(_consts[93]))))
	hP = int32(*(*int8)(unsafe.Add(a, uint32(i)+uint32(_consts[94]))))
	w = (((((((w*J+hI)*J+hJ)*J+hK)*J+hL)*J+hM)*J+hN)*J+hO)*J + hP
	i = i + 8
	aq = aq + -8
	goto b6
b8:
	if ap == 0 {
		goto X
	}
	hE = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+8)))
	if hE != 4 {
		goto b9
	}
	hF = *(*int32)(unsafe.Add(a, uint32(ap)))
	dZ = hF
ca:
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = dZ
	goto X
bU:
	W = bB - ao
	switch dO {
	default:
		bI = v
	case 1:
		goto cb
	case 2:
		dT = v
		bH = W
		goto Y
	case 3:
		goto cc
	case 4:
		dR = v
		bF = W
		goto Z
	case 5:
		goto cd
	case 6:
		dP = v
		bD = W
		goto aa
	case 7:
		goto ce
	}
cf:
	dW = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	hA = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	dX = dW + (hA|bI)<<2
cg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	if dY != -1 {
		goto ch
	}
	ap = 0
ci:
	goto b8
ab:
	hz = int32(*(*int8)(unsafe.Add(a, uint32(dV))))
	bI = dU*33 + hz
	goto cf
Y:
	hy = int32(*(*int8)(unsafe.Add(a, uint32(bH))))
	dU = dT*33 + hy
	dV = bH + 1
	goto ab
ac:
	hx = int32(*(*int8)(unsafe.Add(a, uint32(bG))))
	dT = dS*33 + hx
	bH = bG + 1
	goto Y
Z:
	hw = int32(*(*int8)(unsafe.Add(a, uint32(bF))))
	dS = dR*33 + hw
	bG = bF + 1
	goto ac
ad:
	hv = int32(*(*int8)(unsafe.Add(a, uint32(bE))))
	dR = dQ*33 + hv
	bF = bE + 1
	goto Z
aa:
	hu = int32(*(*int8)(unsafe.Add(a, uint32(bD))))
	dQ = dP*33 + hu
	bE = bD + 1
	goto ad
ce:
	ht = int32(*(*int8)(unsafe.Add(a, uint32(h)+uint32(_consts[128]))))
	dP = v*33 + ht
	bD = bB - ao + 1
	goto aa
cb:
	dU = v
	dV = W
	goto ab
cc:
	dS = v
	bG = W
	goto ac
cd:
	dQ = v
	bE = W
	goto ad
ch:
	aJ = dW + dY
	hB = *(*int32)(unsafe.Add(a, uint32(aJ)+16))
	if hB != bI|-2147483648 {
		goto g
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(aJ)+20))
	if bJ == 0 {
		goto g
	}
	hC = *(*int32)(unsafe.Add(a, uint32(bJ)+12))
	if hC != bC {
		goto g
	}
	m.StepsLeft = b - 1
	hD = Fn7207(m, bJ+16, bB, bC)
	a = m.M
	b = m.StepsLeft
	if hD == 0 {
		ap = aJ
		goto ci
	}
g:
	dX = aJ + 12
	goto cg
b9:
	m.StepsLeft = b - 1
	hG = Fn5109(m, ap, 0)
	a = m.M
	b = m.StepsLeft
	hH = m.ExcPending
	if hH != 0 {
		goto a
	}
	dZ = hG
	goto ca
ae:
	bT = 8476533
	bU = 4
	ed = 0
	x = 5381
	j = ed
	as = ed
cj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ee = bU + as
	if uint32(ee) < 8 {
		goto ck
	}
	K = 33
	h5 = int32(*(*int8)(unsafe.Add(a, uint32(j)+uint32(_consts[137]))))
	h6 = int32(*(*int8)(unsafe.Add(a, uint32(j)+uint32(_consts[138]))))
	h7 = int32(*(*int8)(unsafe.Add(a, uint32(j)+uint32(_consts[139]))))
	h8 = int32(*(*int8)(unsafe.Add(a, uint32(j)+uint32(_consts[140]))))
	h9 = int32(*(*int8)(unsafe.Add(a, uint32(j)+uint32(_consts[141]))))
	ia = int32(*(*int8)(unsafe.Add(a, uint32(j)+uint32(_consts[142]))))
	ib = int32(*(*int8)(unsafe.Add(a, uint32(j)+uint32(_consts[143]))))
	ic = int32(*(*int8)(unsafe.Add(a, uint32(j)+uint32(_consts[144]))))
	x = (((((((x*K+h5)*K+h6)*K+h7)*K+h8)*K+h9)*K+ia)*K+ib)*K + ic
	j = j + 8
	as = as + -8
	goto cj
cl:
	if ar == 0 {
		goto ae
	}
	h1 = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+8)))
	if h1 != 4 {
		goto cm
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(ar)))
	ec = h2
cn:
	*(*int64)(unsafe.Add(a, uint32(l1)+40)) = base.I64_extend_i32_s(ec)
	goto ae
b7:
	X = bK - aq
	switch d1 {
	default:
		bR = w
	case 1:
		goto co
	case 2:
		d6 = w
		bQ = X
		goto af
	case 3:
		goto cp
	case 4:
		d4 = w
		bO = X
		goto ag
	case 5:
		goto cq
	case 6:
		d2 = w
		bM = X
		goto ah
	case 7:
		goto cr
	}
cs:
	d9 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	hX = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ea = d9 + (hX|bR)<<2
ct:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	if eb != -1 {
		goto cu
	}
	ar = 0
cv:
	goto cl
ai:
	hW = int32(*(*int8)(unsafe.Add(a, uint32(d8))))
	bR = d7*33 + hW
	goto cs
af:
	hV = int32(*(*int8)(unsafe.Add(a, uint32(bQ))))
	d7 = d6*33 + hV
	d8 = bQ + 1
	goto ai
aj:
	hU = int32(*(*int8)(unsafe.Add(a, uint32(bP))))
	d6 = d5*33 + hU
	bQ = bP + 1
	goto af
ag:
	hT = int32(*(*int8)(unsafe.Add(a, uint32(bO))))
	d5 = d4*33 + hT
	bP = bO + 1
	goto aj
ak:
	hS = int32(*(*int8)(unsafe.Add(a, uint32(bN))))
	d4 = d3*33 + hS
	bO = bN + 1
	goto ag
ah:
	hR = int32(*(*int8)(unsafe.Add(a, uint32(bM))))
	d3 = d2*33 + hR
	bN = bM + 1
	goto ak
cr:
	hQ = int32(*(*int8)(unsafe.Add(a, uint32(i)+uint32(_consts[136]))))
	d2 = w*33 + hQ
	bM = bK - aq + 1
	goto ah
co:
	d7 = w
	d8 = X
	goto ai
cp:
	d5 = w
	bP = X
	goto aj
cq:
	d3 = w
	bN = X
	goto ak
cu:
	aK = d9 + eb
	hY = *(*int32)(unsafe.Add(a, uint32(aK)+16))
	if hY != bR|-2147483648 {
		goto h
	}
	bS = *(*int32)(unsafe.Add(a, uint32(aK)+20))
	if bS == 0 {
		goto h
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(bS)+12))
	if hZ != bL {
		goto h
	}
	m.StepsLeft = b - 1
	h0 = Fn7207(m, bS+16, bK, bL)
	a = m.M
	b = m.StepsLeft
	if h0 == 0 {
		ar = aK
		goto cv
	}
h:
	ea = aK + 12
	goto ct
cm:
	m.StepsLeft = b - 1
	h3 = Fn5109(m, ar, 0)
	a = m.M
	b = m.StepsLeft
	h4 = m.ExcPending
	if h4 != 0 {
		goto a
	}
	ec = h3
	goto cn
al:
	b2 = 8485911
	b3 = 5
	eq = 0
	y = 5381
	k = eq
	au = eq
cw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	er = b3 + au
	if uint32(er) < 8 {
		goto cx
	}
	L = 33
	it = int32(*(*int8)(unsafe.Add(a, uint32(k)+uint32(_consts[145]))))
	iu = int32(*(*int8)(unsafe.Add(a, uint32(k)+uint32(_consts[146]))))
	iv = int32(*(*int8)(unsafe.Add(a, uint32(k)+uint32(_consts[147]))))
	iw = int32(*(*int8)(unsafe.Add(a, uint32(k)+uint32(_consts[148]))))
	ix = int32(*(*int8)(unsafe.Add(a, uint32(k)+uint32(_consts[149]))))
	iy = int32(*(*int8)(unsafe.Add(a, uint32(k)+uint32(_consts[150]))))
	iz = int32(*(*int8)(unsafe.Add(a, uint32(k)+uint32(_consts[151]))))
	iA = int32(*(*int8)(unsafe.Add(a, uint32(k)+uint32(_consts[152]))))
	y = (((((((y*L+it)*L+iu)*L+iv)*L+iw)*L+ix)*L+iy)*L+iz)*L + iA
	k = k + 8
	au = au + -8
	goto cw
cy:
	if at == 0 {
		goto al
	}
	ip = int32(*(*uint8)(unsafe.Add(a, uint32(at)+8)))
	if ip != 4 {
		goto cz
	}
	iq = *(*int32)(unsafe.Add(a, uint32(at)))
	ep = iq
cA:
	*(*int64)(unsafe.Add(a, uint32(l1)+48)) = base.I64_extend_i32_s(ep)
	goto al
ck:
	Y = bT - as
	switch ee {
	default:
		b0 = x
	case 1:
		goto cB
	case 2:
		ej = x
		bZ = Y
		goto am
	case 3:
		goto cC
	case 4:
		eh = x
		bX = Y
		goto an
	case 5:
		goto cD
	case 6:
		ef = x
		bV = Y
		goto ao
	case 7:
		goto cE
	}
cF:
	em = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	il = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	en = em + (il|b0)<<2
cG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	if eo != -1 {
		goto cH
	}
	at = 0
cI:
	goto cy
ap:
	ik = int32(*(*int8)(unsafe.Add(a, uint32(el))))
	b0 = ek*33 + ik
	goto cF
am:
	ij = int32(*(*int8)(unsafe.Add(a, uint32(bZ))))
	ek = ej*33 + ij
	el = bZ + 1
	goto ap
aq:
	ii = int32(*(*int8)(unsafe.Add(a, uint32(bY))))
	ej = ei*33 + ii
	bZ = bY + 1
	goto am
an:
	ih = int32(*(*int8)(unsafe.Add(a, uint32(bX))))
	ei = eh*33 + ih
	bY = bX + 1
	goto aq
ar:
	ig = int32(*(*int8)(unsafe.Add(a, uint32(bW))))
	eh = eg*33 + ig
	bX = bW + 1
	goto an
ao:
	ie = int32(*(*int8)(unsafe.Add(a, uint32(bV))))
	eg = ef*33 + ie
	bW = bV + 1
	goto ar
cE:
	id = int32(*(*int8)(unsafe.Add(a, uint32(j)+uint32(_consts[137]))))
	ef = x*33 + id
	bV = bT - as + 1
	goto ao
cB:
	ek = x
	el = Y
	goto ap
cC:
	ei = x
	bY = Y
	goto aq
cD:
	eg = x
	bW = Y
	goto ar
cH:
	aL = em + eo
	im = *(*int32)(unsafe.Add(a, uint32(aL)+16))
	if im != b0|-2147483648 {
		goto i
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(aL)+20))
	if b1 == 0 {
		goto i
	}
	in = *(*int32)(unsafe.Add(a, uint32(b1)+12))
	if in != bU {
		goto i
	}
	m.StepsLeft = b - 1
	io = Fn7207(m, b1+16, bT, bU)
	a = m.M
	b = m.StepsLeft
	if io == 0 {
		at = aL
		goto cI
	}
i:
	en = aL + 12
	goto cG
cz:
	m.StepsLeft = b - 1
	ir = Fn5109(m, at, 0)
	a = m.M
	b = m.StepsLeft
	is = m.ExcPending
	if is != 0 {
		goto a
	}
	ep = ir
	goto cA
as:
	cb = 8485823
	cc = 5
	eD = 0
	z = 5381
	l = eD
	aw = eD
cJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eE = cc + aw
	if uint32(eE) < 8 {
		goto cK
	}
	N = 33
	iQ = int32(*(*int8)(unsafe.Add(a, uint32(l)+uint32(_consts[153]))))
	iR = int32(*(*int8)(unsafe.Add(a, uint32(l)+uint32(_consts[154]))))
	iS = int32(*(*int8)(unsafe.Add(a, uint32(l)+uint32(_consts[155]))))
	iT = int32(*(*int8)(unsafe.Add(a, uint32(l)+uint32(_consts[156]))))
	iU = int32(*(*int8)(unsafe.Add(a, uint32(l)+uint32(_consts[157]))))
	iV = int32(*(*int8)(unsafe.Add(a, uint32(l)+uint32(_consts[158]))))
	iW = int32(*(*int8)(unsafe.Add(a, uint32(l)+uint32(_consts[159]))))
	iX = int32(*(*int8)(unsafe.Add(a, uint32(l)+uint32(_consts[160]))))
	z = (((((((z*N+iQ)*N+iR)*N+iS)*N+iT)*N+iU)*N+iV)*N+iW)*N + iX
	l = l + 8
	aw = aw + -8
	goto cJ
cL:
	if av == 0 {
		goto as
	}
	iM = int32(*(*uint8)(unsafe.Add(a, uint32(av)+8)))
	if iM != 4 {
		goto cM
	}
	iN = *(*int32)(unsafe.Add(a, uint32(av)))
	eC = iN
cN:
	*(*int64)(unsafe.Add(a, uint32(l1)+72)) = base.I64_extend_i32_s(eC)
	goto as
cx:
	Z = b2 - au
	switch er {
	default:
		b9 = y
	case 1:
		goto cO
	case 2:
		ew = y
		b8 = Z
		goto at
	case 3:
		goto cP
	case 4:
		eu = y
		b6 = Z
		goto au
	case 5:
		goto cQ
	case 6:
		es = y
		b4 = Z
		goto av
	case 7:
		goto cR
	}
cS:
	ez = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	iI = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	eA = ez + (iI|b9)<<2
cT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	if eB != -1 {
		goto cU
	}
	av = 0
cV:
	goto cL
aw:
	iH = int32(*(*int8)(unsafe.Add(a, uint32(ey))))
	b9 = ex*33 + iH
	goto cS
at:
	iG = int32(*(*int8)(unsafe.Add(a, uint32(b8))))
	ex = ew*33 + iG
	ey = b8 + 1
	goto aw
ax:
	iF = int32(*(*int8)(unsafe.Add(a, uint32(b7))))
	ew = ev*33 + iF
	b8 = b7 + 1
	goto at
au:
	iE = int32(*(*int8)(unsafe.Add(a, uint32(b6))))
	ev = eu*33 + iE
	b7 = b6 + 1
	goto ax
ay:
	iD = int32(*(*int8)(unsafe.Add(a, uint32(b5))))
	eu = et*33 + iD
	b6 = b5 + 1
	goto au
av:
	iC = int32(*(*int8)(unsafe.Add(a, uint32(b4))))
	et = es*33 + iC
	b5 = b4 + 1
	goto ay
cR:
	iB = int32(*(*int8)(unsafe.Add(a, uint32(k)+uint32(_consts[145]))))
	es = y*33 + iB
	b4 = b2 - au + 1
	goto av
cO:
	ex = y
	ey = Z
	goto aw
cP:
	ev = y
	b7 = Z
	goto ax
cQ:
	et = y
	b5 = Z
	goto ay
cU:
	aM = ez + eB
	iJ = *(*int32)(unsafe.Add(a, uint32(aM)+16))
	if iJ != b9|-2147483648 {
		goto j
	}
	ca = *(*int32)(unsafe.Add(a, uint32(aM)+20))
	if ca == 0 {
		goto j
	}
	iK = *(*int32)(unsafe.Add(a, uint32(ca)+12))
	if iK != b3 {
		goto j
	}
	m.StepsLeft = b - 1
	iL = Fn7207(m, ca+16, b2, b3)
	a = m.M
	b = m.StepsLeft
	if iL == 0 {
		av = aM
		goto cV
	}
j:
	eA = aM + 12
	goto cT
cM:
	m.StepsLeft = b - 1
	iO = Fn5109(m, av, 0)
	a = m.M
	b = m.StepsLeft
	iP = m.ExcPending
	if iP != 0 {
		goto a
	}
	eC = iO
	goto cN
az:
	ck = 8485901
	cl = 5
	eQ = 0
	A = 5381
	n = eQ
	ay = eQ
cW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eR = cl + ay
	if uint32(eR) < 8 {
		goto cX
	}
	O = 33
	jd = int32(*(*int8)(unsafe.Add(a, uint32(n)+uint32(_consts[161]))))
	je = int32(*(*int8)(unsafe.Add(a, uint32(n)+uint32(_consts[162]))))
	jf = int32(*(*int8)(unsafe.Add(a, uint32(n)+uint32(_consts[163]))))
	jg = int32(*(*int8)(unsafe.Add(a, uint32(n)+uint32(_consts[164]))))
	jh = int32(*(*int8)(unsafe.Add(a, uint32(n)+uint32(_consts[165]))))
	ji = int32(*(*int8)(unsafe.Add(a, uint32(n)+uint32(_consts[166]))))
	jj = int32(*(*int8)(unsafe.Add(a, uint32(n)+uint32(_consts[167]))))
	jk = int32(*(*int8)(unsafe.Add(a, uint32(n)+uint32(_consts[168]))))
	A = (((((((A*O+jd)*O+je)*O+jf)*O+jg)*O+jh)*O+ji)*O+jj)*O + jk
	n = n + 8
	ay = ay + -8
	goto cW
cY:
	if ax == 0 {
		goto az
	}
	i9 = int32(*(*uint8)(unsafe.Add(a, uint32(ax)+8)))
	if i9 != 4 {
		goto cZ
	}
	ja = *(*int32)(unsafe.Add(a, uint32(ax)))
	eP = ja
c0:
	*(*int64)(unsafe.Add(a, uint32(l1)+88)) = base.I64_extend_i32_s(eP)
	goto az
cK:
	aa = cb - aw
	switch eE {
	default:
		ci = z
	case 1:
		goto c1
	case 2:
		eJ = z
		ch = aa
		goto aA
	case 3:
		goto c2
	case 4:
		eH = z
		cf = aa
		goto aB
	case 5:
		goto c3
	case 6:
		eF = z
		cd = aa
		goto aC
	case 7:
		goto c4
	}
c5:
	eM = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	i5 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	eN = eM + (i5|ci)<<2
c6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	if eO != -1 {
		goto c7
	}
	ax = 0
c8:
	goto cY
aD:
	i4 = int32(*(*int8)(unsafe.Add(a, uint32(eL))))
	ci = eK*33 + i4
	goto c5
aA:
	i3 = int32(*(*int8)(unsafe.Add(a, uint32(ch))))
	eK = eJ*33 + i3
	eL = ch + 1
	goto aD
aE:
	i2 = int32(*(*int8)(unsafe.Add(a, uint32(cg))))
	eJ = eI*33 + i2
	ch = cg + 1
	goto aA
aB:
	i1 = int32(*(*int8)(unsafe.Add(a, uint32(cf))))
	eI = eH*33 + i1
	cg = cf + 1
	goto aE
aF:
	i0 = int32(*(*int8)(unsafe.Add(a, uint32(ce))))
	eH = eG*33 + i0
	cf = ce + 1
	goto aB
aC:
	iZ = int32(*(*int8)(unsafe.Add(a, uint32(cd))))
	eG = eF*33 + iZ
	ce = cd + 1
	goto aF
c4:
	iY = int32(*(*int8)(unsafe.Add(a, uint32(l)+uint32(_consts[153]))))
	eF = z*33 + iY
	cd = cb - aw + 1
	goto aC
c1:
	eK = z
	eL = aa
	goto aD
c2:
	eI = z
	cg = aa
	goto aE
c3:
	eG = z
	ce = aa
	goto aF
c7:
	aN = eM + eO
	i6 = *(*int32)(unsafe.Add(a, uint32(aN)+16))
	if i6 != ci|-2147483648 {
		goto k
	}
	cj = *(*int32)(unsafe.Add(a, uint32(aN)+20))
	if cj == 0 {
		goto k
	}
	i7 = *(*int32)(unsafe.Add(a, uint32(cj)+12))
	if i7 != cc {
		goto k
	}
	m.StepsLeft = b - 1
	i8 = Fn7207(m, cj+16, cb, cc)
	a = m.M
	b = m.StepsLeft
	if i8 == 0 {
		ax = aN
		goto c8
	}
k:
	eN = aN + 12
	goto c6
cZ:
	m.StepsLeft = b - 1
	jb = Fn5109(m, ax, 0)
	a = m.M
	b = m.StepsLeft
	jc = m.ExcPending
	if jc != 0 {
		goto a
	}
	eP = jb
	goto c0
aG:
	ct = 8476365
	cu = 7
	e3 = 0
	B = 5381
	o = e3
	aA = e3
c9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e4 = cu + aA
	if uint32(e4) < 8 {
		goto da
	}
	P = 33
	jA = int32(*(*int8)(unsafe.Add(a, uint32(o)+uint32(_consts[169]))))
	jB = int32(*(*int8)(unsafe.Add(a, uint32(o)+uint32(_consts[170]))))
	jC = int32(*(*int8)(unsafe.Add(a, uint32(o)+uint32(_consts[171]))))
	jD = int32(*(*int8)(unsafe.Add(a, uint32(o)+uint32(_consts[172]))))
	jE = int32(*(*int8)(unsafe.Add(a, uint32(o)+uint32(_consts[173]))))
	jF = int32(*(*int8)(unsafe.Add(a, uint32(o)+uint32(_consts[174]))))
	jG = int32(*(*int8)(unsafe.Add(a, uint32(o)+uint32(_consts[175]))))
	jH = int32(*(*int8)(unsafe.Add(a, uint32(o)+uint32(_consts[176]))))
	B = (((((((B*P+jA)*P+jB)*P+jC)*P+jD)*P+jE)*P+jF)*P+jG)*P + jH
	o = o + 8
	aA = aA + -8
	goto c9
db:
	if az == 0 {
		goto aG
	}
	jw = int32(*(*uint8)(unsafe.Add(a, uint32(az)+8)))
	if jw != 4 {
		goto dc
	}
	jx = *(*int32)(unsafe.Add(a, uint32(az)))
	e2 = jx
dd:
	*(*int64)(unsafe.Add(a, uint32(l1)+104)) = base.I64_extend_i32_s(e2)
	goto aG
cX:
	ab = ck - ay
	switch eR {
	default:
		cr = A
	case 1:
		goto de
	case 2:
		eW = A
		cq = ab
		goto aH
	case 3:
		goto df
	case 4:
		eU = A
		co = ab
		goto aI
	case 5:
		goto dg
	case 6:
		eS = A
		cm = ab
		goto aJ
	case 7:
		goto dh
	}
di:
	eZ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	js = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	e0 = eZ + (js|cr)<<2
dj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	if e1 != -1 {
		goto dk
	}
	az = 0
dl:
	goto db
aK:
	jr = int32(*(*int8)(unsafe.Add(a, uint32(eY))))
	cr = eX*33 + jr
	goto di
aH:
	jq = int32(*(*int8)(unsafe.Add(a, uint32(cq))))
	eX = eW*33 + jq
	eY = cq + 1
	goto aK
aL:
	jp = int32(*(*int8)(unsafe.Add(a, uint32(cp))))
	eW = eV*33 + jp
	cq = cp + 1
	goto aH
aI:
	jo = int32(*(*int8)(unsafe.Add(a, uint32(co))))
	eV = eU*33 + jo
	cp = co + 1
	goto aL
aM:
	jn = int32(*(*int8)(unsafe.Add(a, uint32(cn))))
	eU = eT*33 + jn
	co = cn + 1
	goto aI
aJ:
	jm = int32(*(*int8)(unsafe.Add(a, uint32(cm))))
	eT = eS*33 + jm
	cn = cm + 1
	goto aM
dh:
	jl = int32(*(*int8)(unsafe.Add(a, uint32(n)+uint32(_consts[161]))))
	eS = A*33 + jl
	cm = ck - ay + 1
	goto aJ
de:
	eX = A
	eY = ab
	goto aK
df:
	eV = A
	cp = ab
	goto aL
dg:
	eT = A
	cn = ab
	goto aM
dk:
	aO = eZ + e1
	jt = *(*int32)(unsafe.Add(a, uint32(aO)+16))
	if jt != cr|-2147483648 {
		goto l
	}
	cs = *(*int32)(unsafe.Add(a, uint32(aO)+20))
	if cs == 0 {
		goto l
	}
	ju = *(*int32)(unsafe.Add(a, uint32(cs)+12))
	if ju != cl {
		goto l
	}
	m.StepsLeft = b - 1
	jv = Fn7207(m, cs+16, ck, cl)
	a = m.M
	b = m.StepsLeft
	if jv == 0 {
		az = aO
		goto dl
	}
l:
	e0 = aO + 12
	goto dj
dc:
	m.StepsLeft = b - 1
	jy = Fn5109(m, az, 0)
	a = m.M
	b = m.StepsLeft
	jz = m.ExcPending
	if jz != 0 {
		goto a
	}
	e2 = jy
	goto dd
aN:
	cC = 8420455
	cD = 6
	fg = 0
	C = 5381
	p = fg
	aC = fg
dm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fh = cD + aC
	if uint32(fh) < 8 {
		goto dn
	}
	Q = 33
	jX = int32(*(*int8)(unsafe.Add(a, uint32(p)+uint32(_consts[177]))))
	jY = int32(*(*int8)(unsafe.Add(a, uint32(p)+uint32(_consts[178]))))
	jZ = int32(*(*int8)(unsafe.Add(a, uint32(p)+uint32(_consts[179]))))
	j0 = int32(*(*int8)(unsafe.Add(a, uint32(p)+uint32(_consts[180]))))
	j1 = int32(*(*int8)(unsafe.Add(a, uint32(p)+uint32(_consts[181]))))
	j2 = int32(*(*int8)(unsafe.Add(a, uint32(p)+uint32(_consts[182]))))
	j3 = int32(*(*int8)(unsafe.Add(a, uint32(p)+uint32(_consts[183]))))
	j4 = int32(*(*int8)(unsafe.Add(a, uint32(p)+uint32(_consts[184]))))
	C = (((((((C*Q+jX)*Q+jY)*Q+jZ)*Q+j0)*Q+j1)*Q+j2)*Q+j3)*Q + j4
	p = p + 8
	aC = aC + -8
	goto dm
do:
	if aB == 0 {
		goto aN
	}
	jT = int32(*(*uint8)(unsafe.Add(a, uint32(aB)+8)))
	if jT != 4 {
		goto dp
	}
	jU = *(*int32)(unsafe.Add(a, uint32(aB)))
	ff = jU
dq:
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = ff
	goto aN
da:
	ac = ct - aA
	switch e4 {
	default:
		cA = B
	case 1:
		goto dr
	case 2:
		e9 = B
		cz = ac
		goto aO
	case 3:
		goto ds
	case 4:
		e7 = B
		cx = ac
		goto aP
	case 5:
		goto dt
	case 6:
		e5 = B
		cv = ac
		goto aQ
	case 7:
		goto du
	}
dv:
	fc = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	jP = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	fd = fc + (jP|cA)<<2
dw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	if fe != -1 {
		goto dx
	}
	aB = 0
dy:
	goto do
aR:
	jO = int32(*(*int8)(unsafe.Add(a, uint32(fb))))
	cA = fa*33 + jO
	goto dv
aO:
	jN = int32(*(*int8)(unsafe.Add(a, uint32(cz))))
	fa = e9*33 + jN
	fb = cz + 1
	goto aR
aS:
	jM = int32(*(*int8)(unsafe.Add(a, uint32(cy))))
	e9 = e8*33 + jM
	cz = cy + 1
	goto aO
aP:
	jL = int32(*(*int8)(unsafe.Add(a, uint32(cx))))
	e8 = e7*33 + jL
	cy = cx + 1
	goto aS
aT:
	jK = int32(*(*int8)(unsafe.Add(a, uint32(cw))))
	e7 = e6*33 + jK
	cx = cw + 1
	goto aP
aQ:
	jJ = int32(*(*int8)(unsafe.Add(a, uint32(cv))))
	e6 = e5*33 + jJ
	cw = cv + 1
	goto aT
du:
	jI = int32(*(*int8)(unsafe.Add(a, uint32(o)+uint32(_consts[169]))))
	e5 = B*33 + jI
	cv = ct - aA + 1
	goto aQ
dr:
	fa = B
	fb = ac
	goto aR
ds:
	e8 = B
	cy = ac
	goto aS
dt:
	e6 = B
	cw = ac
	goto aT
dx:
	aP = fc + fe
	jQ = *(*int32)(unsafe.Add(a, uint32(aP)+16))
	if jQ != cA|-2147483648 {
		goto m
	}
	cB = *(*int32)(unsafe.Add(a, uint32(aP)+20))
	if cB == 0 {
		goto m
	}
	jR = *(*int32)(unsafe.Add(a, uint32(cB)+12))
	if jR != cu {
		goto m
	}
	m.StepsLeft = b - 1
	jS = Fn7207(m, cB+16, ct, cu)
	a = m.M
	b = m.StepsLeft
	if jS == 0 {
		aB = aP
		goto dy
	}
m:
	fd = aP + 12
	goto dw
dp:
	m.StepsLeft = b - 1
	jV = Fn5109(m, aB, 0)
	a = m.M
	b = m.StepsLeft
	jW = m.ExcPending
	if jW != 0 {
		goto a
	}
	ff = jV
	goto dq
aU:
	m.StepsLeft = b
	return
dz:
	if aD == 0 {
		goto aU
	}
	kg = int32(*(*uint8)(unsafe.Add(a, uint32(aD)+8)))
	if kg != 4 {
		goto dA
	}
	kh = *(*int32)(unsafe.Add(a, uint32(aD)))
	fs = kh
dB:
	*(*int64)(unsafe.Add(a, uint32(l1)+64)) = base.I64_extend_i32_s(fs)
	goto aU
dn:
	ad = cC - aC
	switch fh {
	default:
		cJ = C
	case 1:
		goto dC
	case 2:
		fm = C
		cI = ad
		goto aV
	case 3:
		goto dD
	case 4:
		fk = C
		cG = ad
		goto aW
	case 5:
		goto dE
	case 6:
		fi = C
		cE = ad
		goto aX
	case 7:
		goto dF
	}
dG:
	fp = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	kc = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	fq = fp + (kc|cJ)<<2
dH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	if fr != -1 {
		goto dI
	}
	aD = 0
dJ:
	goto dz
aY:
	kb = int32(*(*int8)(unsafe.Add(a, uint32(fo))))
	cJ = fn*33 + kb
	goto dG
aV:
	ka = int32(*(*int8)(unsafe.Add(a, uint32(cI))))
	fn = fm*33 + ka
	fo = cI + 1
	goto aY
aZ:
	j9 = int32(*(*int8)(unsafe.Add(a, uint32(cH))))
	fm = fl*33 + j9
	cI = cH + 1
	goto aV
aW:
	j8 = int32(*(*int8)(unsafe.Add(a, uint32(cG))))
	fl = fk*33 + j8
	cH = cG + 1
	goto aZ
a0:
	j7 = int32(*(*int8)(unsafe.Add(a, uint32(cF))))
	fk = fj*33 + j7
	cG = cF + 1
	goto aW
aX:
	j6 = int32(*(*int8)(unsafe.Add(a, uint32(cE))))
	fj = fi*33 + j6
	cF = cE + 1
	goto a0
dF:
	j5 = int32(*(*int8)(unsafe.Add(a, uint32(p)+uint32(_consts[177]))))
	fi = C*33 + j5
	cE = cC - aC + 1
	goto aX
dC:
	fn = C
	fo = ad
	goto aY
dD:
	fl = C
	cH = ad
	goto aZ
dE:
	fj = C
	cF = ad
	goto a0
dI:
	aQ = fp + fr
	kd = *(*int32)(unsafe.Add(a, uint32(aQ)+16))
	if kd != cJ|-2147483648 {
		goto n
	}
	cK = *(*int32)(unsafe.Add(a, uint32(aQ)+20))
	if cK == 0 {
		goto n
	}
	ke = *(*int32)(unsafe.Add(a, uint32(cK)+12))
	if ke != cD {
		goto n
	}
	m.StepsLeft = b - 1
	kf = Fn7207(m, cK+16, cC, cD)
	a = m.M
	b = m.StepsLeft
	if kf == 0 {
		aD = aQ
		goto dJ
	}
n:
	fq = aQ + 12
	goto dH
dA:
	m.StepsLeft = b - 1
	ki = Fn5109(m, aD, 0)
	a = m.M
	b = m.StepsLeft
	kj = m.ExcPending
	if kj != 0 {
		goto a
	}
	fs = ki
	goto dB
}
func Fn1802(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, c, w, x, e, k, y, z, d, g, l, h, A, n, B, i int32
	var o, p, C, q, D, E, f, F, G, r, s, t int32
	var H, I, J, K, u, L, N, j int64
	_ = y
	v = m.G0
	c = v - 128
	m.G0 = c
	m.StepsLeft = b - 1
	w = Fn1790(m, l0, c, c+124, l5)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto c
	}
	if w != 0 {
		goto f
	}
	t = -1
g:
	m.G0 = c + 128
	m.StepsLeft = b
	return t
f:
	if l4 == 0 {
		goto d
	}
	H = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+112)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(c)+104)) = I
	e = c + 88
	k = c + 104
	m.StepsLeft = b - 1
	y = Fn6931(m, e, 0)
	a = m.M
	b = m.StepsLeft
	J = *(*int64)(unsafe.Add(a, uint32(e)))
	K = *(*int64)(unsafe.Add(a, uint32(k)))
	u = J + K
	*(*int64)(unsafe.Add(a, uint32(e))) = u
	L = *(*int64)(unsafe.Add(a, uint32(e)+8))
	N = *(*int64)(unsafe.Add(a, uint32(k)+8))
	j = L + N
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = j
	if j < 1000000 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(e))) = u + 1
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = j + -1000000
d:
	z = *(*int32)(unsafe.Add(a, uint32(c)+124))
	d = l7
	g = z
	l = 0
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l != 0 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if h == 0 {
		goto e
	}
	A = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	if A == 1 {
		goto i
	}
	r = 0
	s = d
j:
	d = s
	g = g + 4
	l = r
	goto h
c:
	m.StepsLeft = b
	return 0
e:
	F = *(*int32)(unsafe.Add(a, uint32(c)+124))
	m.StepsLeft = b - 1
	Fn1789(m, F)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto c
	}
	t = -1
	goto g
i:
	n = 8
	B = (l1<<(uint(n)%32) | int32(uint32(l1)>>(uint(n)%32))) & 65535
	*(*uint16)(unsafe.Add(a, uint32(h)+2)) = uint16(B)
	i = 0
	if d == i {
		f = i
		goto a
	}
	o = 58
	m.StepsLeft = b - 1
	p = Fn7212(m, d, o)
	a = m.M
	b = m.StepsLeft
	C = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if C == o {
		goto k
	}
	q = 0
l:
	if q != 0 {
		goto b
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if D == 48 {
		goto m
	}
	f = d
a:
	*(*int32)(unsafe.Add(a, _consts[67])) = 52
	r = i
	s = f
	goto j
b:
	f = 0
	goto a
k:
	q = p
	goto l
m:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if E != 0 {
		f = d
		goto a
	}
	goto b
	goto b
}
func Fn2210(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var I, ar, c, as, J, K, e, at, L, au, s, x, av, aw, N, n int32
	var o, ax, O, P, y, Q, ay, R, S, k, z, l, T, U, d, V int32
	var i, t, az, W, X, aA, aB, Y, aC, aD, A, aE, aF, u, p, j int32
	var aG, aH, Z, aa, ab, ac, B, aI, ad, aJ, aK, g, q, aL, C, h int32
	var ae, f, v, aM, aN, af, ag, ah, aO, aP, r, aQ, aR, ai, aS, aT int32
	var aU, aV, D, aW, aX, aj, aY, E, F, ak, al, am, G, an, aZ, a0 int32
	var a1, H, ao, a2, a3, a4, a5, ap, aq, a6, w int32
	var a7, a8 int64
	_ = az
	I = 0
	ar = m.G0
	c = ar - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l1
	as = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(c))) = as
	J = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = J
	if l6 != 0 {
		goto r
	}
	K = I
s:
	e = int32(int64(l1) + int64(l2<<(uint(K)%32)))
	if l6 != 0 {
		goto g
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+32)))
	if at&255 == 0 {
		goto g
	}
	L = c + 12
	au = m.G0
	s = au - 16
	m.G0 = s
	x = l0 + 28
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = x
	av = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+32)))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	m.StepsLeft = b - 1
	N = Fn2181(m, aw)
	a = m.M
	b = m.StepsLeft
	n = l1
	o = av
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(N) <= uint32(o) {
		goto h
	}
	if uint32(e) <= uint32(n) {
		goto h
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	*(*uint8)(unsafe.Add(a, uint32(x+o))) = uint8(ax)
	O = 1
	n = n + O
	o = o + O
	goto t
r:
	K = 2
	goto s
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return w
c:
	w = 0
	goto b
i:
	k = l1
	z = R
	l = J
	T = S
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	switch z {
	case 0:
		goto u
	default:
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	ad = m.T0[aI].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, T, c+4, c)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if ad == 0 {
		goto v
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	g = aK
	q = ad
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(q) <= uint32(g) {
		goto w
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if aL == 0 {
		goto x
	}
	E = g
	F = q
l:
	ak = E + 8
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ak
	g = ak
	q = F
	goto k
y:
	R = 1
	S = ay
	goto i
g:
	R = 0
	S = I
	goto i
z:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = y
	if y == 0 {
		goto c
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c)+12))
	goto y
h:
	m.StepsLeft = b - 1
	P = Fn2179(m, s+12, x+N)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(L))) = P
	if P != 2097151 {
		goto m
	}
	if l5 != 0 {
		goto A
	}
	y = 0
	Q = o
B:
	*(*uint8)(unsafe.Add(a, uint32(l0)+32)) = uint8(Q)
	m.G0 = s + 16
	goto z
m:
	y = n
	Q = 0
	goto B
A:
	*(*int32)(unsafe.Add(a, uint32(L))) = 65533
	goto m
w:
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	k = a6
	z = 0
	l = g
	goto j
C:
	if l5 == 0 {
		goto D
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if G == 0 {
		H = l
		goto n
	}
	an = l + -8
	if G == an {
		H = l
		goto n
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	m.T0[aZ].(func(*base.Module, int32, int32, int32))(m, G, an, l)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	H = a1
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = H
	ao = *(*int32)(unsafe.Add(a, uint32(l3)))
	if l6 != 0 {
		goto E
	}
	m.StepsLeft = b - 1
	a2 = Fn2208(m, l0, ao, l4)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	ap = a2
F:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = aq
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aq
	w = ap
	goto b
u:
	if uint32(e) <= uint32(k) {
		goto C
	}
	if l6 != 0 {
		goto G
	}
	U = c + 8
	d = *(*int32)(unsafe.Add(a, uint32(U)))
	V = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	i = V & 255
	if V < 0 {
		goto H
	}
	t = 1
	az = base.B2i32(e-d < t)
	if e-d < t {
		goto I
	}
	W = d + t
J:
	if e-d < t {
		goto K
	}
	X = i
L:
	p = W
	j = X
d:
	*(*int32)(unsafe.Add(a, uint32(U))) = p
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = j
	if j != 2097151 {
		B = j
		goto f
	}
	if l5 != 0 {
		goto o
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(aG) < uint32(e) {
		goto o
	}
	aH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aH
	Z = e - k
	*(*uint8)(unsafe.Add(a, uint32(l0)+32)) = uint8(Z)
	aa = Z & 255
	if aa == 0 {
		goto c
	}
	base.MemoryCopy(m, l0+28, k, aa)
	goto c
f:
	z = 1
	T = B
	goto j
G:
	ac = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ac
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = k + 4
	B = ac
	goto f
H:
	if i&224 != 192 {
		goto M
	}
	if e-d < 2 {
		u = e
		goto e
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	p = d + 2
	j = i<<6&1984 | aA&127
	goto d
I:
	W = e
	goto J
K:
	X = 2097151
	goto L
e:
	p = u
	j = 2097151
	goto d
M:
	if i&240 != 224 {
		goto N
	}
	if e-d < 3 {
		u = e
		goto e
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	Y = 127
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	p = d + 3
	j = aB&Y<<6 | i<<12&61440 | aC&Y
	goto d
N:
	if i&248 != 240 {
		goto O
	}
	if e-d < 4 {
		u = e
		goto e
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	A = 127
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	p = d + 4
	j = aD&A<<12 | i<<18&1835008 | aE&A<<6 | aF&A
	goto d
O:
	u = d + 1
	goto e
o:
	ab = 65533
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ab
	B = ab
	goto f
v:
	al = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = al
	*(*uint16)(unsafe.Add(a, uint32(l0)+32)) = uint16(al)
	am = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = am
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = am
	w = 2
	goto b
a:
	m.StepsLeft = b
	return 0
x:
	C = g + -8
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if ae != 0 {
		goto P
	}
	f = C
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(f) <= uint32(h) {
		goto Q
	}
	v = f + -8
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(f+-4))))
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if uint32(aM) <= uint32(aN) {
		f = v
		goto p
	}
	a7 = *(*int64)(unsafe.Add(a, uint32(f)))
	a8 = *(*int64)(unsafe.Add(a, uint32(v)))
	*(*int64)(unsafe.Add(a, uint32(f))) = a8
	*(*int64)(unsafe.Add(a, uint32(v))) = a7
	if uint32(f) < uint32(C) {
		goto R
	}
	af = v
S:
	f = af
	goto p
P:
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	m.T0[aO].(func(*base.Module, int32, int32, int32))(m, ae, C, g+8)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(r)))
	if aQ == 2097151 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = r
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = r
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if uint32((r-h)>>3) < uint32(aR) {
		goto q
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l3)))
	if l6 != 0 {
		goto T
	}
	m.StepsLeft = b - 1
	aS = Fn2208(m, l0, ai, l4)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	D = aS
U:
	if D != 0 {
		w = D
		goto b
	}
	aW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(h))) = aX
	aj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+4)))
	*(*uint8)(unsafe.Add(a, uint32(h)+4)) = uint8(aY)
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = h
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = h
	E = h
	F = h + (q - aj)
	goto l
Q:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ag
	ah = ag + 8
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ah
	g = ah
	goto k
R:
	af = f + 8
	goto S
q:
	E = r
	F = q
	goto l
T:
	m.StepsLeft = b - 1
	aU = Fn2209(m, l0, ai, l4)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	D = aU
	goto U
D:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = l
	goto c
E:
	m.StepsLeft = b - 1
	a4 = Fn2209(m, l0, ao, l4)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	ap = a4
	goto F
}
func Fn2433(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, av, c, n, o, f, aw, i, A, B, ax, ay, az, aA, aB, C int32
	var aC, aD, aE, aF, D, E, aG, aH, aI, aJ, aK, j, p, s, F, G int32
	var aL, H, I, J, K, t, L, N, O, P, aM, Q, u, R, S, T int32
	var aN, aO, aP, aQ, q, U, aR, aS, aT, aU, V, aV, aW, aX, W, aY int32
	var aZ, k, a0, r, a1, a2, g, a3, d, X, Y, Z, a4, aa, a5, ab int32
	var ac, a6, a7, a8, h, a9, e, ad, ae, af, ba, ag, bb, ah, ai, bc int32
	var bd, be, bf, l int32
	var aj, ak, bg, bh, bi, bj, al, am, an, ao, v, bk, bl, bm, bn, bo int64
	var bp, bq, ap, aq, ar, as, at, w, br, bs, bt, bu, bv, bw, bx, au int64
	var x, y, by, bz int64
	_, _, _, _, _, _, _ = ax, aC, aG, aN, aT, a0, bd
	z = 0
	av = m.G0
	c = av - 704
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+700)) = z
	n = -1
	if l3 == z {
		l = n
		goto b
	}
	o = 0
	m.StepsLeft = b - 1
	f = Fn2428(m, l0, l1, o, l4, o, c+700, o, o)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+700))
	if f == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+24)) = 420
	A = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if A != 0 {
		goto k
	}
	B = 8556314
l:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = B
	m.StepsLeft = b - 1
	ax = Fn2942(m, f, 8581083, c+64)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	az = Fn2429(m, f, c+176)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	if uint32(az+-300) < 4294967196 {
		goto m
	}
	C = 16457
n:
	*(*int32)(unsafe.Add(a, uint32(l3)+24)) = aB | C
	m.StepsLeft = b - 1
	aC = Fn2934(m, f, 8581259, 8)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aE = Fn2429(m, f, c+176)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if uint32(aE+-300) < 4294967196 {
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if D != 0 {
		goto o
	}
	E = 8556314
p:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = E
	m.StepsLeft = b - 1
	aG = Fn2942(m, f, 8581063, c+48)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aI = Fn2429(m, f, c+176)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if 4294967195 < uint32(aI+-300) {
		goto q
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+25)))
	if aK&64 != 0 {
		aj = 0
		goto e
	}
d:
	m.StepsLeft = b - 1
	Fn2348(m, i)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if f == 0 {
		l = n
		goto b
	}
	m.StepsLeft = b - 1
	aT = Fn2924(m, f, 3)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	l = n
b:
	m.G0 = c + 704
	m.StepsLeft = b
	return l
a:
	m.StepsLeft = b
	return 0
f:
	x = 0
	*(*int64)(unsafe.Add(a, uint32(l3))) = x
	*(*int64)(unsafe.Add(a, uint32(l3)+28)) = x
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = x
	y = -1
	*(*int64)(unsafe.Add(a, uint32(l3)+104)) = y
	*(*int64)(unsafe.Add(a, uint32(l3)+72)) = y
	*(*int32)(unsafe.Add(a, uint32(l3)+56)) = 4096
	*(*int64)(unsafe.Add(a, uint32(l3)+40)) = y
	*(*int64)(unsafe.Add(a, uint32(l3)+16)) = 1
	by = *(*int64)(unsafe.Add(a, uint32(l3)+48))
	bz = base.I64_div_s(by+4095, int64(4096))
	*(*int64)(unsafe.Add(a, uint32(l3)+64)) = base.I64_extend32_s(bz)
	m.StepsLeft = b - 1
	bd = Fn2924(m, f, 3)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn2348(m, i)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	l = 0
	goto b
c:
	*(*int64)(unsafe.Add(a, uint32(l3)+88)) = -1
	goto f
g:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = c + 132
	*(*int32)(unsafe.Add(a, uint32(c+20))) = c + 128
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c + 136
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 140
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 144
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 148
	m.StepsLeft = b - 1
	aV = Fn7184(m, V, 8512582, c)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if aV != 6 {
		goto c
	}
	aX = *(*int32)(unsafe.Add(a, uint32(c)+148))
	*(*int32)(unsafe.Add(a, uint32(c)+148)) = aX + -1900
	W = -1
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = W
	aY = *(*int32)(unsafe.Add(a, uint32(c)+144))
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = aY + W
	aZ = m.G0
	k = aZ - 16
	m.G0 = k
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 0
	ak = 1000000000
	m.StepsLeft = b - 1
	a0 = Fn6949(m, 0, ak, k+8)
	a = m.M
	b = m.StepsLeft
	bg = *(*int64)(unsafe.Add(a, uint32(k)+8))
	bh = base.I64_div_u_s(bg, ak)
	m.G0 = k + 16
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = bh
	r = c + 80
	bi = *(*int64)(unsafe.Add(a, uint32(c+72)))
	m.StepsLeft = b - 1
	a1 = Fn7057(m, bi, r)
	a = m.M
	b = m.StepsLeft
	if -1 < a1 {
		goto r
	}
	a2 = 0
	*(*int32)(unsafe.Add(a, _consts[67])) = 61
	g = a2
s:
	if g == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = -1
	bj = *(*int64)(unsafe.Add(a, uint32(c)+72))
	al = 0
	a3 = m.G0
	d = a3 - 64
	m.G0 = d
	m.StepsLeft = b - 1
	am = Fn7064(m, g)
	a = m.M
	b = m.StepsLeft
	X = d + 48
	Y = d + 52
	Z = d + 56
	m.StepsLeft = b - 1
	Fn7058(m, am, 1, X, Y, d+12, Z)
	a = m.M
	b = m.StepsLeft
	a4 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(d)+52))
	a5 = *(*int32)(unsafe.Add(a, uint32(d)+48))
	ab = *(*int32)(unsafe.Add(a, uint32(g)+32))
	if a5 == ab {
		goto t
	}
	an = base.I64_extend_i32_s(a4 - aa)
u:
	if ab < 0 {
		goto v
	}
	ao = an
w:
	v = am - (ao + base.I64_extend_i32_s(aa))
	ac = 0
	m.StepsLeft = b - 1
	Fn7058(m, v, ac, X, Y, d+12, Z)
	a = m.M
	b = m.StepsLeft
	bk = int64(*(*int32)(unsafe.Add(a, uint32(d)+52)))
	m.StepsLeft = b - 1
	a6 = Fn7057(m, v+bk, d+16)
	a = m.M
	b = m.StepsLeft
	if a6 < ac {
		goto x
	}
	bl = *(*int64)(unsafe.Add(a, uint32(d)+56))
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(d)+48))
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(g))) = bq
	ap = v
y:
	m.G0 = d + 64
	a7 = *(*int32)(unsafe.Add(a, uint32(g)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+128))
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = a8 + base.I32_wrap_i64(bj-ap)
	h = c + 128
	aq = 0
	a9 = m.G0
	e = a9 - 64
	m.G0 = e
	m.StepsLeft = b - 1
	ar = Fn7064(m, h)
	a = m.M
	b = m.StepsLeft
	ad = e + 48
	ae = e + 52
	af = e + 56
	m.StepsLeft = b - 1
	Fn7058(m, ar, 1, ad, ae, e+12, af)
	a = m.M
	b = m.StepsLeft
	ba = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ag = *(*int32)(unsafe.Add(a, uint32(e)+52))
	bb = *(*int32)(unsafe.Add(a, uint32(e)+48))
	ah = *(*int32)(unsafe.Add(a, uint32(h)+32))
	if bb == ah {
		goto z
	}
	as = base.I64_extend_i32_s(ba - ag)
A:
	if ah < 0 {
		goto B
	}
	at = as
C:
	w = ar - (at + base.I64_extend_i32_s(ag))
	ai = 0
	m.StepsLeft = b - 1
	Fn7058(m, w, ai, ad, ae, e+12, af)
	a = m.M
	b = m.StepsLeft
	br = int64(*(*int32)(unsafe.Add(a, uint32(e)+52)))
	m.StepsLeft = b - 1
	bc = Fn7057(m, w+br, e+16)
	a = m.M
	b = m.StepsLeft
	if bc < ai {
		goto D
	}
	bs = *(*int64)(unsafe.Add(a, uint32(e)+56))
	*(*int64)(unsafe.Add(a, uint32(h)+40)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(e)+48))
	*(*int64)(unsafe.Add(a, uint32(h)+32)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(e)+40))
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(h))) = bx
	au = w
E:
	m.G0 = e + 64
	*(*int64)(unsafe.Add(a, uint32(l3)+88)) = au
	goto f
j:
	if i == 0 {
		l = n
		goto b
	}
	goto d
k:
	B = A + 16
	goto l
m:
	C = 32768
	goto n
o:
	E = D + 16
	goto p
e:
	*(*int64)(unsafe.Add(a, uint32(l3)+48)) = aj
	S = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if S != 0 {
		goto F
	}
	T = 8556314
G:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = T
	m.StepsLeft = b - 1
	aN = Fn2942(m, f, 8581053, c+32)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aP = Fn2429(m, f, c+176)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	if aP != 213 {
		goto c
	}
	q = 4
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(q) <= 511 {
		goto I
	}
	V = c + 688
	goto g
q:
	j = c + 176 | 4
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = j + 1
	s = int32(*(*int8)(unsafe.Add(a, uint32(j))))
	F = s & 255
	if F == 32 {
		j = p
		goto h
	}
	if 4294967290 < uint32(s+-14) {
		j = p
		goto h
	}
	switch F + -43 {
	case 0:
		G = 1
		goto i
	default:
	case 2:
		goto J
	}
	H = j + 0
	I = s
	J = 1
K:
	K = I + -48
	if 9 < uint32(K) {
		u = 0
		goto L
	}
	t = H + 1
	L = K
	N = 0
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = 10
	P = N*O - L
	aM = int32(*(*int8)(unsafe.Add(a, uint32(t))))
	Q = aM + -48
	if uint32(Q) < uint32(O) {
		t = t + 1
		L = Q
		N = P
		goto M
	}
	u = P
L:
	if J != 0 {
		goto N
	}
	R = u
O:
	aj = base.I64_extend_i32_s(R)
	goto e
i:
	aL = int32(*(*int8)(unsafe.Add(a, uint32(p))))
	H = p
	I = aL
	J = G
	goto K
J:
	G = 0
	goto i
N:
	R = 0 - u
	goto O
F:
	T = S + 16
	goto G
I:
	U = c + 176 + q
	aR = int32(*(*int8)(unsafe.Add(a, uint32(U))))
	if 4294967285 < uint32(aR+-58) {
		V = U
		goto g
	}
	q = q + 1
	goto H
r:
	*(*int32)(unsafe.Add(a, uint32(r)+40)) = 10415750
	*(*int64)(unsafe.Add(a, uint32(r)+32)) = 0
	g = r
	goto s
t:
	an = al
	goto u
v:
	ao = al
	goto w
x:
	*(*int32)(unsafe.Add(a, _consts[67])) = 61
	ap = -1
	goto y
z:
	as = aq
	goto A
B:
	at = aq
	goto C
D:
	*(*int32)(unsafe.Add(a, _consts[67])) = 61
	au = -1
	goto E
}
func Fn2552(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, ae, c, n, A, B, af, C, f, o, D, E, F, r, ag, G int32
	var H, ah, ai, I, J, aj, s, K, L, ak, al, am, N, t, an, ao int32
	var O, ap, aq, h, i, j, k, ar, as, P, Q, R, u, at, au, S int32
	var T, av, U, V, W, aw, ax, ay, az, X, p, aA, aB, aC, aD, aE int32
	var aF, aG, Y, v, w, aH, aI, aJ, x, aK, aL, aM, d, e, aN, aO int32
	var l, aP, aQ, g, aR, Z, aa, ab, ac, aS, aT, y, aU, q, aV, ad int32
	z = 0
	ae = m.G0
	c = ae - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = z
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 1
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	A = -5
	if uint32(A) < uint32(n+A) {
		goto n
	}
	B = 1
	m.StepsLeft = b - 1
	Fn3420(m, B, 4)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	C = 0
	h = C
	i = z
	j = B
	k = C
b:
	m.StepsLeft = b - 1
	Fn3421(m, j, i, 0, h, k)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
e:
	m.G0 = c + 32
	m.StepsLeft = b
	return
f:
	switch P&255 + -7 {
	case 0:
		goto o
	case 1:
		goto p
	default:
		v = 0
		w = E
	}
g:
	aH = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aI = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	Fn2551(m, v, c+16, Q, R, 0, w, aH, aI)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if x == 0 {
		goto q
	}
	aK = *(*int32)(unsafe.Add(a, uint32(x)+12))
	aL = 0
	*(*uint8)(unsafe.Add(a, uint32(x+aK)+16)) = uint8(aL)
	aM = *(*int32)(unsafe.Add(a, uint32(c)+20))
	d = *(*int32)(unsafe.Add(a, uint32(c)+16))
	e = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(e) < uint32(aM) {
		goto r
	}
	q = d
h:
	*(*int32)(unsafe.Add(a, uint32(l1))) = q
	aV = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if aV&64 != 0 {
		goto s
	}
	ad = 262
t:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = ad
	goto e
c:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	P = as
	Q = J + 16
	R = aj
	goto f
n:
	f = l0 + 48
	o = 9
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if uint32((D+-7)&255) <= 1 {
		goto u
	}
	h = 6
	i = 1
	j = o
	k = f
	goto b
a:
	m.StepsLeft = b
	return
u:
	E = 0
	if n == 1 {
		F = 0
		P = D
		Q = F
		R = F
		goto f
	}
	r = l0 + 64
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if ag != 6 {
		goto v
	}
	I = r
w:
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	aj = *(*int32)(unsafe.Add(a, uint32(J)+12))
	if uint32(n) < 3 {
		goto c
	}
	s = l0 + 80
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if K == 6 {
		goto x
	}
	if K == 1 {
		N = 0
		goto i
	}
	L = 3
	m.StepsLeft = b - 1
	ak = Fn3453(m, s, c+24, L)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak != 0 {
		goto j
	}
	h = 5
	i = L
	j = o
	k = s
	goto b
v:
	G = c + 28
	H = 2
	m.StepsLeft = b - 1
	ah = Fn3453(m, r, G, H)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if ah != 0 {
		I = G
		goto w
	}
	h = 4
	i = H
	j = o
	k = r
	goto b
j:
	if n != 4 {
		goto c
	}
	t = l0 + 96
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if an != 4 {
		goto y
	}
	ao = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ao
	goto c
i:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = N
	goto j
x:
	am = *(*int32)(unsafe.Add(a, uint32(s)))
	N = am
	goto i
y:
	O = 4
	m.StepsLeft = b - 1
	ap = Fn3446(m, t, c+12, O)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if ap != 0 {
		goto c
	}
	h = 0
	i = O
	j = o
	k = t
	goto b
z:
	aC = *(*int32)(unsafe.Add(a, uint32(u)+20))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+56))
	m.StepsLeft = b - 1
	aE = m.T0[aD].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if aG&255 == 8 {
		goto A
	}
	Y = 0
B:
	v = aE
	w = Y
	goto g
o:
	aB = *(*int32)(unsafe.Add(a, uint32(f)))
	v = aB
	w = E
	goto g
p:
	u = *(*int32)(unsafe.Add(a, uint32(f)))
	at = *(*int32)(unsafe.Add(a, uint32(u)+16))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(at)+19)))
	if au&16 == 0 {
		goto z
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if S != 10 {
		U = f
		V = S
		goto C
	}
	T = *(*int32)(unsafe.Add(a, uint32(f)))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(T)+16)))
	U = T + 8
	V = av
C:
	W = V & 255
	switch W {
	case 0:
		X = 8464064
		goto k
	default:
	case 2:
		goto D
	case 3:
		goto E
	case 8:
		goto F
	}
	m.StepsLeft = b - 1
	az = Fn3416(m, W)
	a = m.M
	b = m.StepsLeft
	p = az
d:
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	m.StepsLeft = b - 1
	Fn3432(m, 1, 8458238, c)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto e
k:
	p = X
	goto d
E:
	X = 8477836
	goto k
D:
	p = 8481809
	goto d
F:
	aw = *(*int32)(unsafe.Add(a, uint32(U)))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+16))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	p = ay + 16
	goto d
A:
	Y = f
	goto B
q:
	aU = *(*int32)(unsafe.Add(a, _consts[60]))
	q = aU
	goto h
r:
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if aN&64 != 0 {
		goto l
	}
	aO = *(*int32)(unsafe.Add(a, uint32(d)))
	if aO != 1 {
		goto l
	}
	m.StepsLeft = b - 1
	l = Fn5417(m, d, e&-8+24)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = e
	aQ = *(*int32)(unsafe.Add(a, uint32(l)+4))
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = aQ & -513
	y = l
m:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = e
	q = y
	goto h
l:
	m.StepsLeft = b - 1
	g = Fn5415(m, e&-8+24)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(g))) = 94489280513
	Z = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(e) < uint32(Z) {
		goto G
	}
	aa = Z
H:
	ab = aa + 1
	if ab == 0 {
		goto I
	}
	ac = 16
	base.MemoryCopy(m, g+ac, d+ac, ab)
I:
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if aS&64 != 0 {
		y = g
		goto m
	}
	aT = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = aT + -1
	y = g
	goto m
G:
	aa = e
	goto H
s:
	ad = 6
	goto t
}
func Fn2581(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, U, c, h, t, u, V, v, w, W, j, X, Y, Z, aa, ab int32
	var x, y, z, A, ac, k, ad, B, ae, af, l, n, o, p, ag, C int32
	var D, ah, E, q, r, F, G, ai, aj, d, ak, e, al, am, an, ao int32
	var H, ap, I, s, aq, ar, as, J, at, K, au, L, N, av, f, aw int32
	var ax, O, ay, az int32
	var P, aA, Q, i float64
	var R, S, T int64
	_ = am
	g = 0
	U = m.G0
	c = U - 48
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	t = -4
	if uint32(t) < uint32(h+t) {
		goto l
	}
	u = 1
	m.StepsLeft = b - 1
	Fn3420(m, u, 3)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	v = 0
	l = u
	n = g
	o = v
	p = v
d:
	m.StepsLeft = b - 1
	Fn3421(m, l, p, 0, n, o)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
b:
	m.G0 = c + 48
	m.StepsLeft = b
	return
m:
	m.StepsLeft = b - 1
	Fn3433(m, 2, 8479137, 0)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto b
e:
	if base.F64_lt(i, float64(0)) != 0 {
		r = 0
		goto f
	}
	if base.F64_ge(i, float64(1.844674407370955e+13)) != 0 {
		r = 0
		goto f
	}
	R = base.I64_trunc_sat_f64_u(base.F64_mul(i, float64(1e+06)))
	S = 1000000
	T = base.I64_div_u_s(R, S)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = T
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = R - T*S
	r = c + 16
f:
	if q != 0 {
		goto n
	}
	F = 0
o:
	G = 0
	m.StepsLeft = b - 1
	ai = Fn702(m, ac, c+12, F, G, G, r, c+8)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if ai != 0 {
		goto g
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if ak == 0 {
		goto g
	}
	if d == 0 {
		goto h
	}
	e = *(*int32)(unsafe.Add(a, uint32(q)))
	al = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if al == 0 {
		goto p
	}
	m.StepsLeft = b - 1
	am = Fn3548(m, e, d)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
h:
	s = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aq = *(*int32)(unsafe.Add(a, uint32(s)+80))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 265
	*(*int32)(unsafe.Add(a, uint32(l1))) = aq
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(s)+56)))
	as = ar | 16
	*(*uint16)(unsafe.Add(a, uint32(s)+56)) = uint16(as)
q:
	f = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if f == 0 {
		goto b
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if aw&64 != 0 {
		goto b
	}
	ax = *(*int32)(unsafe.Add(a, uint32(f)))
	O = ax + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = O
	if O != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn5416(m, f)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto b
i:
	Q = *(*float64)(unsafe.Add(a, uint32(c)+40))
	if 9218868437227405312 <= base.I64_reinterpret_f64(Q)&9223372036854775807 {
		goto m
	}
	if h == 3 {
		goto r
	}
	E = 0
s:
	q = E
	i = Q
	goto e
t:
	aA = *(*float64)(unsafe.Add(a, uint32(k)))
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = aA
	goto i
j:
	ah = *(*int32)(unsafe.Add(a, _consts[186]))
	P = base.F64_convert_i32_s(ah)
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = P
	q = D
	i = P
	goto e
u:
	if h == 3 {
		goto v
	}
	C = 0
w:
	D = C
	goto j
l:
	w = l0 + 48
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if W != 9 {
		goto x
	}
	j = *(*int32)(unsafe.Add(a, uint32(w)))
	X = *(*int32)(unsafe.Add(a, uint32(j)+12))
	Y = *(*int32)(unsafe.Add(a, _consts[185]))
	if X == Y {
		goto k
	}
	Z = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aa = *(*int32)(unsafe.Add(a, _consts[187]))
	if Z == aa {
		goto k
	}
	m.StepsLeft = b - 1
	Fn3432(m, 1, 8493292, 0)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
x:
	x = *(*int32)(unsafe.Add(a, _consts[58]))
	if x != 0 {
		goto y
	}
	y = 14
z:
	z = 1
	if x != 0 {
		goto A
	}
	A = 9
B:
	l = A
	n = y
	o = w
	p = z
	goto d
a:
	m.StepsLeft = b
	return
k:
	ac = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if h != 1 {
		goto C
	}
	D = 0
	goto j
y:
	y = 0
	goto z
A:
	A = z
	goto B
C:
	k = l0 + 64
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	switch ad + -1 {
	case 0:
		goto u
	default:
	case 4:
		goto t
	}
	B = 2
	m.StepsLeft = b - 1
	ae = Fn3449(m, k, c+40, B)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae != 0 {
		goto i
	}
	l = 9
	n = 21
	o = k
	p = B
	goto d
v:
	C = l0 + 80
	goto w
r:
	E = l0 + 80
	goto s
n:
	F = c + 36
	goto o
g:
	if d == 0 {
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if J&64 != 0 {
		goto c
	}
	at = *(*int32)(unsafe.Add(a, uint32(d)))
	K = at + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = K
	if K != 0 {
		goto c
	}
	if J&128 == 0 {
		goto D
	}
	m.StepsLeft = b - 1
	Fn7239(m, d)
	a = m.M
	b = m.StepsLeft
c:
	L = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if L != 0 {
		goto E
	}
	N = 8439109
F:
	*(*int32)(unsafe.Add(a, uint32(c))) = N
	m.StepsLeft = b - 1
	Fn6840(m, 0, 2, 8434457, c)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto q
p:
	m.StepsLeft = b - 1
	Fn5096(m, e+8)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = H
	ap = *(*int32)(unsafe.Add(a, uint32(H)+4))
	if ap&64 != 0 {
		goto G
	}
	I = 262
H:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = I
	goto h
G:
	I = 6
	goto H
D:
	m.StepsLeft = b - 1
	Fn5416(m, d)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto c
E:
	N = L + 16
	goto F
}
func Fn2627(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, u, c, k, d, v, l, w, x, y, z, A, B, n, i, C int32
	var D, g, E, j, F, G, H, o, I, p, J, K, L, N, O, P int32
	var Q, R, q, S, T, r, f, U, V, W, X, Y, Z, aa, ab, ac int32
	var ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as int32
	var at, au, av, aw, ax, s, t, ay, az, aA, aB, aC, aD, aE, aF, aG int32
	var aH, aI, aJ, aK, aL, e int32
	_, _, _, _, _, _, _, _ = G, K, aA, aC, aE, aG, aI, aK
	h = 0
	u = m.G0
	c = u - 336
	m.G0 = c
	base.MemoryFill(m, int32(11247344), h, int32(1064))
	k = 1
	*(*int32)(unsafe.Add(b, _consts[188])) = k
	d = -1
	*(*int32)(unsafe.Add(b, _consts[189])) = d
	m.StepsLeft = a - 1
	Fn5199(m, 11248212, h, h, k)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	l = 0
	m.StepsLeft = a - 1
	Fn5199(m, 11248348, l, l, 1)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, _consts[190])) = -1
	m.StepsLeft = a - 1
	Fn2628(m, l1)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = 0
	base.MemoryFill(m, c+8, y, int32(328))
	z = *(*int32)(unsafe.Add(b, _consts[191]))
	m.StepsLeft = a - 1
	A = m.T0[z].(func(*base.Module, int32, int32, int32) int32)(m, 8416189, 22, 1)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	n = 0
	*(*int32)(unsafe.Add(b, uint32(c)+324)) = n
	*(*int32)(unsafe.Add(b, uint32(c)+244)) = 10147600
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = A
	m.StepsLeft = a - 1
	i = Fn3526(m, c+8, n, 32800)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(b, _consts[191]))
	m.StepsLeft = a - 1
	g = m.T0[D].(func(*base.Module, int32, int32, int32) int32)(m, 8424487, 22, 1)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	j = 0
	F = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	m.StepsLeft = a - 1
	G = Fn222(m, i+300, g, j, base.B2i32(F != 2), j, j)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(b, uint32(g)+4))
	if o&64 != 0 {
		goto c
	}
	I = *(*int32)(unsafe.Add(b, uint32(g)))
	p = I + -1
	*(*int32)(unsafe.Add(b, uint32(g))) = p
	if p != 0 {
		goto c
	}
	if o&128 == 0 {
		goto d
	}
	m.StepsLeft = a - 1
	Fn7239(m, g)
	b = m.M
	a = m.StepsLeft
c:
	K = 0
	*(*int32)(unsafe.Add(b, _consts[192])) = i
	base.MemoryCopy(m, int32(11165468), int32(10147600), int32(104))
	*(*int32)(unsafe.Add(b, _consts[193])) = 294
	*(*int32)(unsafe.Add(b, _consts[194])) = 295
	*(*int32)(unsafe.Add(b, _consts[195])) = 296
	*(*int32)(unsafe.Add(b, _consts[196])) = 297
	*(*int32)(unsafe.Add(b, _consts[197])) = 298
	*(*int32)(unsafe.Add(b, _consts[198])) = 299
	L = *(*int32)(unsafe.Add(b, _consts[192]))
	*(*int32)(unsafe.Add(b, uint32(L)+248)) = 300
	N = 0
	O = *(*int32)(unsafe.Add(b, _consts[199]))
	base.MemoryFill(m, c+8, N, int32(328))
	P = *(*int32)(unsafe.Add(b, _consts[191]))
	m.StepsLeft = a - 1
	Q = m.T0[P].(func(*base.Module, int32, int32, int32) int32)(m, 8439328, 14, 1)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	q = 0
	*(*int32)(unsafe.Add(b, uint32(c)+324)) = q
	*(*int32)(unsafe.Add(b, uint32(c)+244)) = 10147600
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = Q
	m.StepsLeft = a - 1
	S = Fn3526(m, c+8, O, q)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, _consts[200])) = S
	r = 0
	m.StepsLeft = a - 1
	f = Fn411(m, 8492684, r, r)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn413(m, f, 8448592, 0)
	b = m.M
	a = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn413(m, f, 8448562, 0)
	b = m.M
	a = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn413(m, f, 8459744, 0)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn413(m, f, 8509184, 0)
	b = m.M
	a = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn413(m, f, 8448566, 0)
	b = m.M
	a = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn413(m, f, 8448596, 0)
	b = m.M
	a = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn413(m, f, 8389850, 0)
	b = m.M
	a = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn413(m, f, 8389833, 0)
	b = m.M
	a = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, _consts[201])) = f
	m.StepsLeft = a - 1
	ad = Fn1570(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad != 0 {
		e = d
		goto b
	}
	m.StepsLeft = a - 1
	af = Fn2856(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af != 0 {
		e = d
		goto b
	}
	m.StepsLeft = a - 1
	ah = Fn1573(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if ah != 0 {
		e = d
		goto b
	}
	m.StepsLeft = a - 1
	aj = Fn1584(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj != 0 {
		e = d
		goto b
	}
	m.StepsLeft = a - 1
	al = Fn1616(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if al != 0 {
		e = d
		goto b
	}
	m.StepsLeft = a - 1
	an = Fn1665(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if an != 0 {
		e = d
		goto b
	}
	m.StepsLeft = a - 1
	ap = Fn1701(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if ap != 0 {
		e = d
		goto b
	}
	m.StepsLeft = a - 1
	Fn1635(m)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	ar = Fn1718(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if ar != 0 {
		e = d
		goto b
	}
	*(*int64)(unsafe.Add(b, _consts[202])) = 0
	m.StepsLeft = a - 1
	at = Fn1054(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if at != 0 {
		e = d
		goto b
	}
	m.StepsLeft = a - 1
	av = Fn2699(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if av != 0 {
		e = d
		goto b
	}
	ax = 0
	m.StepsLeft = a - 1
	s = Fn7072(m, ax)
	b = m.M
	a = m.StepsLeft
	if s == -1 {
		goto e
	}
	t = s
f:
	*(*int32)(unsafe.Add(b, _consts[203])) = t
	m.StepsLeft = a - 1
	ay = Fn1749(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if ay != 0 {
		e = d
		goto b
	}
	m.StepsLeft = a - 1
	aA = Fn2955(m, 8447549, 9205888)
	b = m.M
	a = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	aC = Fn2955(m, 8488336, 11157616)
	b = m.M
	a = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	aE = Fn2955(m, 8515707, 9206052)
	b = m.M
	a = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	aG = Fn2955(m, 8516785, 8643400)
	b = m.M
	a = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	aI = Fn2955(m, 8446967, 10114220)
	b = m.M
	a = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	aK = Fn2955(m, 8446972, 10114276)
	b = m.M
	a = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	e = 0
b:
	m.G0 = c + 336
	m.StepsLeft = a
	return e
a:
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a - 1
	Fn5416(m, g)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto c
e:
	t = 4096
	goto f
}
func Fn2841(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aP, g, d, I, J, K, aQ, e, A, L, aR, n, N, t, aS, O int32
	var h, P, Q, aT, o, R, u, aU, S, j, T, f, aV, aW, aX, aY int32
	var U, aZ, V, W, X, Y, a0, a1, Z, aa, a2, ab, ac, ad, ae, v int32
	var B, af, k, ag, ah, C, r, ai, aj, ak, p, D, w, x, s, a3 int32
	var E, al, i, am, a4, F, a5, a6, an, ao, ap, aq, a7, a8, ar, a9 int32
	var ba, as, at, au, av, aw, ax, ay, az, aA, aB, aC, bb, q, aD, y int32
	var bc, aE, l, bd, be, aF, bf, bg, c int32
	var aG, aH, aI, aJ, G, bh, H, aK, z, aL, aM, aN, aO int64
	aP = m.G0
	g = aP - 48
	m.G0 = g
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	if I == 0 {
		goto o
	}
	J = *(*int32)(unsafe.Add(a, uint32(I)+56))
	if -1 < J {
		K = J
		goto p
	}
	*(*int32)(unsafe.Add(a, _consts[67])) = 8
	K = -1
p:
	e = K
q:
	A = -2
	switch l1 + -1 {
	case 0:
		goto r
	default:
		c = A
	case 2:
		goto s
	case 5:
		goto t
	case 8:
		goto u
	case 9:
		goto v
	case 10:
		goto w
	case 13:
		goto x
	}
a:
	m.G0 = g + 48
	m.StepsLeft = b
	return c
o:
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	e = aQ
	goto q
h:
	c = 0
	goto a
w:
	aA = -1
	if e == aA {
		c = aA
		goto a
	}
	aB = 0
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = aB
	aC = 32
	bb = m.G0
	q = bb - aC
	m.G0 = q
	switch int32(2) {
	case 0:
		l = 3
		goto b
	case 1:
		goto y
	case 2:
		goto z
	case 3:
		goto A
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[67])) = 28
j:
	l = -1
b:
	m.G0 = q + 32
	m.StepsLeft = b - 1
	Fn3478(m, l3, 8398436, 9, 0)
	a = m.M
	b = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn3478(m, l3, 8507734, 7, base.B2i32(l&4 == 0))
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto f
	}
	aF = 3
	bf = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+56)))
	m.StepsLeft = b - 1
	Fn3478(m, l3, 8475152, aF, int32(uint32(bf&8)>>(uint(aF)%32)))
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto f
	}
	c = aB
	goto a
v:
	switch l2 {
	case 0:
		goto B
	case 1:
		goto C
	default:
		c = A
		goto a
	}
x:
	switch l2 {
	case 0:
		goto D
	case 1:
		goto E
	case 2:
		goto F
	default:
		c = -1
		goto a
	}
G:
	F = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if F == 0 {
		c = -1
		goto a
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	a6 = *(*int32)(unsafe.Add(a, uint32(F+-8)))
	if a6 == a5 {
		goto H
	}
	*(*int32)(unsafe.Add(a, _consts[67])) = 28
I:
	an = 0
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = an
	c = an
	goto a
J:
	G = *(*int64)(unsafe.Add(a, uint32(d)+80))
	ad = *(*int32)(unsafe.Add(a, uint32(l3)))
	if base.I64_extend_i32_u(ad) <= G {
		v = ad
		H = G
		goto K
	}
	ae = base.I32_wrap_i64(G)
	*(*int32)(unsafe.Add(a, uint32(l3))) = ae
	bh = *(*int64)(unsafe.Add(a, uint32(d)+80))
	v = ae
	H = bh
K:
	B = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if B == 0 {
		goto L
	}
	if base.I64_extend_i32_u(B) <= H-base.I64_extend_i32_u(v) {
		k = B
		goto M
	}
L:
	af = base.I32_wrap_i64(H) - v
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = af
	k = af
M:
	ag = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if 3 < uint32(ag) {
		c = -1
		goto a
	}
	ah = ag << 2
	C = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[204])))
	r = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[205])))
	aK = base.I64_extend_i32_u(v)
	if r&1327360 != 0 {
		goto i
	}
	ai = 3
	aj = r & ai
	if aj == ai {
		goto i
	}
	if aj == 0 {
		goto i
	}
	if r&16 == 0 {
		goto N
	}
i:
	*(*int32)(unsafe.Add(a, _consts[67])) = 28
	i = -1
e:
	*(*int32)(unsafe.Add(a, uint32(l3)+12)) = i
	am = -1
	if i != am {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+12)) = 0
	c = am
	goto a
k:
	c = -1
	goto a
u:
	switch l2 {
	case 0:
		goto P
	case 1:
		goto Q
	case 2:
		goto G
	default:
		c = A
		goto a
	}
t:
	U = -1
	if e == U {
		c = U
		goto a
	}
	if l3 == 1 {
		goto h
	}
	aZ = 0
	*(*int32)(unsafe.Add(a, _consts[67])) = aZ
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l2
	goto h
s:
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	if f == 0 {
		goto k
	}
	if l3 == 0 {
	}
	switch l2 {
	case 0:
		goto R
	case 1:
		goto S
	case 2:
		goto T
	default:
		c = -1
		goto a
	}
r:
	L = -1
	if e == L {
		c = L
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 0
	aR = m.G0
	n = aR - 32
	m.G0 = n
	switch int32(2) {
	case 0:
		h = 3
		goto c
	case 1:
		goto U
	case 2:
		goto V
	case 3:
		goto W
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[67])) = 28
l:
	h = -1
c:
	m.G0 = n + 32
	if l2 != 0 {
		goto X
	}
	P = 4
Y:
	*(*int32)(unsafe.Add(a, uint32(g))) = h&-5 | P
	Q = -1
	aT = m.G0
	o = aT - 32
	m.G0 = o
	switch int32(3) {
	case 0:
		j = 4
		goto d
	case 1:
		goto Z
	case 2:
		goto aa
	case 3:
		goto ab
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[67])) = 28
m:
	j = -1
d:
	m.G0 = o + 32
	if j == -1 {
		goto ac
	}
	T = int32(uint32(h^Q)>>2) & 1
ad:
	c = T
	goto a
W:
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = g + 20
	aS = *(*int32)(unsafe.Add(a, uint32(g+16)))
	m.StepsLeft = b - 1
	O = Fn6953(m, e, aS&4095)
	a = m.M
	b = m.StepsLeft
	if O != 0 {
		goto ae
	}
	h = 0
	goto c
V:
	m.StepsLeft = b - 1
	N = Fn6952(m, e, n+8)
	a = m.M
	b = m.StepsLeft
	if N == 0 {
		goto af
	}
	*(*int32)(unsafe.Add(a, _consts[67])) = N
	goto l
U:
	h = 0
	goto c
af:
	aG = *(*int64)(unsafe.Add(a, uint32(n)+16))
	aH = aG & 64
	t = int32(*(*uint16)(unsafe.Add(a, uint32(n)+10)))
	if aG&16386 == 0 {
		goto ag
	}
	if aH == 0 {
		goto ah
	}
	h = t | 335544320
	goto c
ag:
	if aH == 0 {
		goto ai
	}
	h = t | 268435456
	goto c
ah:
	h = t | 67108864
	goto c
ai:
	h = t | 134217728
	goto c
ae:
	*(*int32)(unsafe.Add(a, _consts[67])) = O
	goto l
X:
	P = 0
	goto Y
ab:
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = g + 4
	aU = *(*int32)(unsafe.Add(a, uint32(g)))
	m.StepsLeft = b - 1
	S = Fn6953(m, e, aU&4095)
	a = m.M
	b = m.StepsLeft
	if S != 0 {
		goto aj
	}
	j = 0
	goto d
aa:
	m.StepsLeft = b - 1
	R = Fn6952(m, e, o+8)
	a = m.M
	b = m.StepsLeft
	if R == 0 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, _consts[67])) = R
	goto m
Z:
	j = 0
	goto d
ak:
	aI = *(*int64)(unsafe.Add(a, uint32(o)+16))
	aJ = aI & 64
	u = int32(*(*uint16)(unsafe.Add(a, uint32(o)+10)))
	if aI&16386 == 0 {
		goto al
	}
	if aJ == 0 {
		goto am
	}
	j = u | 335544320
	goto d
al:
	if aJ == 0 {
		goto an
	}
	j = u | 268435456
	goto d
am:
	j = u | 67108864
	goto d
an:
	j = u | 134217728
	goto d
aj:
	*(*int32)(unsafe.Add(a, _consts[67])) = S
	goto m
ac:
	T = Q
	goto ad
T:
	*(*int32)(unsafe.Add(a, uint32(f)+64)) = -1
	aY = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = aY | 64
	c = 0
	goto a
S:
	*(*int32)(unsafe.Add(a, uint32(f)+64)) = -1
	aW = *(*int32)(unsafe.Add(a, uint32(f)+44))
	if aW == 0 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(f)+64)) = 10
ao:
	aX = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = aX | 64
	c = 0
	goto a
R:
	*(*int32)(unsafe.Add(a, uint32(f)+64)) = -1
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = 0
	aV = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = aV | 64
	c = 0
	goto a
Q:
	X = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if X&4 == 0 {
		goto ap
	}
	if X&16 != 0 {
		ac = 0
		goto aq
	}
ap:
	Y = *(*int32)(unsafe.Add(a, uint32(d)))
	if Y == 0 {
		goto ar
	}
	m.StepsLeft = b - 1
	a0 = Fn7160(m, Y)
	a = m.M
	b = m.StepsLeft
	Z = a0
as:
	m.StepsLeft = b - 1
	aa = Fn6930(m, Z, d+32)
	a = m.M
	b = m.StepsLeft
	a2 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aa != 0 {
		goto at
	}
	ab = 4
au:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = a2&-5 | ab
	ac = aa
aq:
	if ac == 0 {
		goto J
	}
	goto k
P:
	V = -1
	if e == V {
		goto av
	}
	W = 0
aw:
	c = W
	goto a
av:
	W = V
	goto aw
ar:
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Z = a1
	goto as
at:
	ab = 0
	goto au
N:
	if C == 0 {
		goto ax
	}
	if C&4 == 0 {
		goto ay
	}
ax:
	*(*int32)(unsafe.Add(a, _consts[67])) = 28
	i = -1
	goto e
ay:
	if k == 0 {
		*(*int32)(unsafe.Add(a, _consts[67])) = 28
		i = -1
		goto e
	}
	ak = k + 24
	if !(uint32(k) <= uint32(ak)) {
		*(*int32)(unsafe.Add(a, _consts[67])) = 48
		i = -1
		goto e
	}
	m.StepsLeft = b - 1
	p = Fn7235(m, ak)
	a = m.M
	b = m.StepsLeft
	if p == 0 {
		*(*int32)(unsafe.Add(a, _consts[67])) = 48
		i = -1
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = k
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = aK
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(p))) = C
	D = p + 24
	if r&32 != 0 {
		goto az
	}
	w = k
	x = D
	z = aK
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	s = Fn6940(m, e, x, w, z)
	a = m.M
	b = m.StepsLeft
	if -1 < s {
		goto aB
	}
	a3 = *(*int32)(unsafe.Add(a, _consts[67]))
	if a3 == 27 {
		E = w
		al = x
		aL = z
		goto n
	}
	i = -1
	goto e
g:
	i = D
	goto e
az:
	if k == 0 {
		goto g
	}
	base.MemoryFill(m, D, int32(0), k)
	goto g
n:
	if E != 0 {
		w = E
		x = al
		z = aL
		goto aA
	}
	goto g
aB:
	if s == 0 {
		goto g
	}
	E = w - s
	al = x + s
	aL = z + base.I64_extend_i32_u(s)
	goto n
O:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = i
	a4 = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = a4
	goto h
H:
	m.StepsLeft = b - 1
	Fn7238(m, F+-24)
	a = m.M
	b = m.StepsLeft
	goto I
F:
	m.StepsLeft = b - 1
	a9 = Fn2842(m, l0, 1)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto f
	}
	if a9 != 0 {
		goto aC
	}
	as = 0
aD:
	c = as
	goto a
E:
	aq = 0
	m.StepsLeft = b - 1
	a7 = Fn2842(m, l0, aq)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto f
	}
	if a7 != 0 {
		goto aE
	}
	ar = aq
aF:
	c = ar
	goto a
D:
	ao = -1
	if e == ao {
		goto aG
	}
	ap = 0
aH:
	c = ap
	goto a
aG:
	ap = ao
	goto aH
f:
	m.StepsLeft = b
	return 0
aE:
	ar = -1
	goto aF
aC:
	as = -1
	goto aD
C:
	av = *(*int32)(unsafe.Add(a, uint32(l3)))
	if av < 0 {
		c = -1
		goto a
	}
	aM = base.I64_extend_i32_u(av)
	if 0 <= aM {
		goto aI
	}
	ax = 28
aJ:
	*(*int32)(unsafe.Add(a, _consts[67])) = ax
	ay = -1
aK:
	if ay != 0 {
		goto aL
	}
	az = 0
aM:
	c = az
	goto a
B:
	at = -1
	if e == at {
		goto aN
	}
	au = 0
aO:
	c = au
	goto a
aN:
	au = at
	goto aO
aI:
	m.StepsLeft = b - 1
	aw = Fn6955(m, e, aM)
	a = m.M
	b = m.StepsLeft
	if aw != 0 {
		ax = aw
		goto aJ
	}
	ay = 0
	goto aK
aL:
	az = -1
	goto aM
A:
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = g + 36
	bc = *(*int32)(unsafe.Add(a, uint32(g+aC)))
	m.StepsLeft = b - 1
	aE = Fn6953(m, e, bc&4095)
	a = m.M
	b = m.StepsLeft
	if aE != 0 {
		goto aP
	}
	l = 0
	goto b
z:
	m.StepsLeft = b - 1
	aD = Fn6952(m, e, q+8)
	a = m.M
	b = m.StepsLeft
	if aD == 0 {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, _consts[67])) = aD
	goto j
y:
	l = 0
	goto b
aQ:
	aN = *(*int64)(unsafe.Add(a, uint32(q)+16))
	aO = aN & 64
	y = int32(*(*uint16)(unsafe.Add(a, uint32(q)+10)))
	if aN&16386 == 0 {
		goto aR
	}
	if aO == 0 {
		goto aS
	}
	l = y | 335544320
	goto b
aR:
	if aO == 0 {
		goto aT
	}
	l = y | 268435456
	goto b
aS:
	l = y | 67108864
	goto b
aT:
	l = y | 134217728
	goto b
aP:
	*(*int32)(unsafe.Add(a, _consts[67])) = aE
	goto j
}
func Fn2863(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, aq, c, h, F, G, ar, v, as, H, at, au, av, d, aw, f int32
	var ax, q, ay, r, az, s, aA, w, g, I, J, K, L, x, N, O int32
	var P, y, Q, R, aB, i, S, T, U, aC, V, W, X, aD, aE, Y int32
	var Z, t, aa, j, z, ab, aF, aG, ac, aH, aI, ad, ae, af, A, aJ int32
	var ag, aK, aL, k, l, n, o, aM, ah, p, aN, ai, aO, B, aP, aQ int32
	var aR, aj, ak, aS, C, aT, e, aU, aV, al, aW, aX, D, am, an, aY int32
	var aZ, a0, a1, a2, a3, a4, E, a5, a6, ao, a7, ap, a8, a9 int32
	_, _, _ = aW, a2, a8
	u = 0
	aq = m.G0
	c = aq - 16
	m.G0 = c
	*(*uint8)(unsafe.Add(a, uint32(c)+11)) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = u
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	F = -6
	if uint32(F) < uint32(h+F) {
		goto o
	}
	G = 1
	m.StepsLeft = b - 1
	Fn3420(m, G, 5)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	ad = u
	ae = G
	af = 0
p:
	k = 0
	l = ad
	n = ae
	o = af
e:
	m.StepsLeft = b - 1
	Fn3421(m, n, l, 0, k, o)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
f:
	m.G0 = c + 16
	m.StepsLeft = b
	return
g:
	if B == 0 {
		goto q
	}
	aP = *(*int32)(unsafe.Add(a, _consts[37]))
	m.StepsLeft = b - 1
	aQ = Fn4848(m, B, 8398149, aP)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	C = aQ
h:
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(c)+11)))
	m.StepsLeft = b - 1
	e = Fn2969(m, d+16, 8515694, aT|8, 0, C)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if e != 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto f
i:
	if -1 < ai {
		B = j
		goto g
	}
	m.StepsLeft = b - 1
	Fn3433(m, 5, 8555421, 0)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto f
s:
	aN = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ai = aN
	goto i
b:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = -1
	B = p
	goto g
t:
	ah = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ah
	ai = ah
	goto i
j:
	if h != 5 {
		p = j
		goto b
	}
	A = l0 + 112
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	switch aJ + -1 {
	case 0:
		p = j
		goto b
	default:
	case 3:
		goto t
	}
	ag = 5
	m.StepsLeft = b - 1
	aK = Fn3446(m, A, c+12, ag)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if aK != 0 {
		goto s
	}
	k = 1
	l = ag
	n = t
	o = A
	goto e
o:
	v = l0 + 48
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if as != 6 {
		goto u
	}
	H = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = H
	d = H
v:
	if d == 0 {
		goto k
	}
	aw = *(*int32)(unsafe.Add(a, uint32(d)+12))
	f = d + 16
	if f&3 == 0 {
		g = f
		goto c
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if ax != 0 {
		goto w
	}
	S = f - f
x:
	if aw == S {
		goto k
	}
y:
	k = 16
	l = 1
	n = 9
	o = v
	goto e
a:
	m.StepsLeft = b
	return
k:
	T = 1
	U = 0
	if h == T {
		p = U
		goto b
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	switch aC + -2 {
	case 0:
		goto z
	case 1:
		V = T
		goto l
	default:
	}
	W = 2
	X = l0 + 64
	m.StepsLeft = b - 1
	aD = Fn3443(m, X, c+11, W)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if aD != 0 {
		goto m
	}
	k = 2
	l = W
	n = 9
	o = X
	goto e
u:
	m.StepsLeft = b - 1
	at = Fn3453(m, v, c+12, 1)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if at == 0 {
		goto y
	}
	av = *(*int32)(unsafe.Add(a, uint32(c)+12))
	d = av
	goto v
d:
	S = i - f
	goto x
c:
	I = g + -5
	J = g + -4
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K = 4
	L = I + K
	x = J + K
	N = *(*int32)(unsafe.Add(a, uint32(x)))
	O = -2139062144
	if (16843008-N|N)&O == O {
		I = L
		J = x
		goto A
	}
	P = L
	y = x
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Q = 1
	R = P + Q
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if aB != 0 {
		P = R
		y = y + Q
		goto B
	}
	i = R
	goto d
w:
	q = d + 17
	if q&3 == 0 {
		g = q
		goto c
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if ay == 0 {
		i = q
		goto d
	}
	r = d + 18
	if r&3 == 0 {
		g = r
		goto c
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if az == 0 {
		i = r
		goto d
	}
	s = d + 19
	if s&3 == 0 {
		g = s
		goto c
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if aA == 0 {
		i = s
		goto d
	}
	w = d + 20
	if w&3 != 0 {
		i = w
		goto d
	}
	g = w
	goto c
m:
	Y = 3
	if uint32(h) < uint32(Y) {
		p = U
		goto b
	}
	Z = l0 + 80
	t = 9
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if aa != t {
		goto C
	}
	j = Z
D:
	if h == 3 {
		p = j
		goto b
	}
	z = l0 + 96
	ab = 4
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if aF != ab {
		goto E
	}
	aG = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aG
	goto j
l:
	*(*uint8)(unsafe.Add(a, uint32(c)+11)) = uint8(V)
	goto m
z:
	V = 0
	goto l
C:
	if aa != 1 {
		k = 15
		l = Y
		n = t
		o = Z
		goto e
	}
	j = 0
	goto D
E:
	ac = 4
	m.StepsLeft = b - 1
	aH = Fn3446(m, z, c+ac, ac)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if aH != 0 {
		goto j
	}
	ad = ab
	ae = t
	af = z
	goto p
q:
	aj = *(*int32)(unsafe.Add(a, _consts[36]))
	if aj != 0 {
		C = aj
		goto h
	}
	m.StepsLeft = b - 1
	ak = Fn2973(m)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[36])) = ak
	C = ak
	goto h
r:
	aV = *(*int32)(unsafe.Add(a, uint32(e)))
	if aV != 11157628 {
		goto F
	}
	al = 0
	m.StepsLeft = b - 1
	aW = Fn2933(m, e, 2, al, al)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
F:
	D = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if D == 0 {
		goto n
	}
	am = 0
	if am < D {
		goto G
	}
	an = 2
H:
	m.StepsLeft = b - 1
	aY = Fn2944(m, e, D, an)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	if -1 < aY {
		goto n
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = a0
	m.StepsLeft = b - 1
	Fn6840(m, 0, 2, 8462480, c)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	a2 = Fn2924(m, e, 3)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto f
n:
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	E = Fn2948(m, e, a4, 0)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	if E == 0 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = E
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(E)+4)))
	if a6&64 != 0 {
		goto J
	}
	ao = 262
K:
	ap = ao
L:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = ap
	m.StepsLeft = b - 1
	a8 = Fn2924(m, e, 3)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	goto f
G:
	an = am
	goto H
I:
	a7 = *(*int32)(unsafe.Add(a, _consts[60]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = a7
	ap = 6
	goto L
J:
	ao = 6
	goto K
}
func Fn2891(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var f, b, g, h, e, i, d, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w, x, y, z, A, B, C, D, E, F, G, H, I int32
	var J, K, L, N, O, P, Q, R, S, T, U, V, W, X, Y, Z int32
	var aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap int32
	var aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF int32
	var aG, aH, aI, aJ, aK, aL, aM, aN int32
	var aO, aP, aQ, aR, aS, aT, aU, aV, aW int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = o, r, u, x, A, D, G, J, N, Q, T, W, Z, ac, af, ai
	_, _, _, _, _, _, _, _, _, _ = al, ao, ar, au, ax, aA, aD, aG, aJ, aM
	f = m.G0
	b = f - 352
	m.G0 = b
	m.StepsLeft = c - 1
	g = Fn2937(m, l0, b+208)
	a = m.M
	c = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
c:
	m.G0 = b + 352
	m.StepsLeft = c
	return
b:
	m.StepsLeft = c - 1
	e = Fn5200(m)
	a = m.M
	c = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	d = 4
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = d
	aO = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*uint32)(unsafe.Add(a, uint32(b)+192)) = uint32(aO)
	aP = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*uint32)(unsafe.Add(a, uint32(b)+176)) = uint32(aP)
	j = *(*int32)(unsafe.Add(a, uint32(b)+232))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = j
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*uint32)(unsafe.Add(a, uint32(b)+144)) = uint32(aQ)
	k = *(*int32)(unsafe.Add(a, uint32(b)+236))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = k
	l = *(*int32)(unsafe.Add(a, uint32(b)+240))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	aR = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*uint32)(unsafe.Add(a, uint32(b)+96)) = uint32(aR)
	aS = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*uint32)(unsafe.Add(a, uint32(b)+80)) = uint32(aS)
	aT = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*uint32)(unsafe.Add(a, uint32(b)+64)) = uint32(aT)
	aU = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*uint32)(unsafe.Add(a, uint32(b)+48)) = uint32(aU)
	aV = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*uint32)(unsafe.Add(a, uint32(b)+32)) = uint32(aV)
	n = *(*int32)(unsafe.Add(a, uint32(b)+264))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = n
	aW = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	*(*uint32)(unsafe.Add(a, uint32(b))) = uint32(aW)
	m.StepsLeft = c - 1
	o = Fn5240(m, e, b+192)
	a = m.M
	c = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = c - 1
	r = Fn5240(m, q, b+176)
	a = m.M
	c = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = c - 1
	u = Fn5240(m, t, b+160)
	a = m.M
	c = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = c - 1
	x = Fn5240(m, w, b+144)
	a = m.M
	c = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = c - 1
	A = Fn5240(m, z, b+128)
	a = m.M
	c = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = c - 1
	D = Fn5240(m, C, b+112)
	a = m.M
	c = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = c - 1
	G = Fn5240(m, F, b+96)
	a = m.M
	c = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = c - 1
	J = Fn5240(m, I, b+80)
	a = m.M
	c = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = c - 1
	N = Fn5240(m, L, b+64)
	a = m.M
	c = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = c - 1
	Q = Fn5240(m, P, b+48)
	a = m.M
	c = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = c - 1
	T = Fn5240(m, S, b+32)
	a = m.M
	c = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = c - 1
	W = Fn5240(m, V, b+16)
	a = m.M
	c = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = c - 1
	Z = Fn5240(m, Y, b)
	a = m.M
	c = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = c - 1
	ac = Fn5234(m, ab, 8396797, 3, b+192)
	a = m.M
	c = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = c - 1
	af = Fn5234(m, ae, 8448629, 3, b+176)
	a = m.M
	c = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = c - 1
	ai = Fn5234(m, ah, 8491970, 4, b+160)
	a = m.M
	c = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = c - 1
	al = Fn5234(m, ak, 8467006, 5, b+144)
	a = m.M
	c = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = c - 1
	ao = Fn5234(m, an, 8498846, 3, b+128)
	a = m.M
	c = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = c - 1
	ar = Fn5234(m, aq, 8499174, 3, b+112)
	a = m.M
	c = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = c - 1
	au = Fn5234(m, at, 8396796, 4, b+96)
	a = m.M
	c = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = c - 1
	ax = Fn5234(m, aw, 8476533, 4, b+80)
	a = m.M
	c = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = c - 1
	aA = Fn5234(m, az, 8485911, 5, b+64)
	a = m.M
	c = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = c - 1
	aD = Fn5234(m, aC, 8485823, 5, b+48)
	a = m.M
	c = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = c - 1
	aG = Fn5234(m, aF, 8485901, 5, b+32)
	a = m.M
	c = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = c - 1
	aJ = Fn5234(m, aI, 8476365, 7, b+16)
	a = m.M
	c = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = c - 1
	aM = Fn5234(m, aL, 8420455, 6, b)
	a = m.M
	c = m.StepsLeft
	aN = m.ExcPending
	if aN == 0 {
		goto c
	}
a:
	m.StepsLeft = c
	return
}
func Fn2901(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, ah, c, d, x, y, ai, z, A, aj, j, ak, al, am, an, ao int32
	var B, C, D, E, F, k, l, G, n, ap, aq, H, I, J, ar, as int32
	var o, p, at, K, L, au, av, N, O, P, q, aw, Q, R, ax, ay int32
	var S, T, az, r, aA, aB, U, aC, aD, V, W, X, Y, Z, e, f int32
	var g, h, aE, aF, aG, aH, aa, aI, s, t, u, aJ, ab, aK, v, aL int32
	var ac, ad, aM, w, aN, aO, aP, aQ, aR, ae, aS, af, aT, aU, aV, ag int32
	i = 0
	ah = m.G0
	c = ah - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = i
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	x = -6
	if uint32(x) < uint32(d+x) {
		goto m
	}
	y = 1
	m.StepsLeft = b - 1
	Fn3420(m, y, 5)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	z = 0
	e = y
	f = i
	g = z
	h = z
c:
	m.StepsLeft = b - 1
	Fn3421(m, e, f, 0, g, h)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
d:
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	ab = Fn2898(m, aJ, 5)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if ab == -500 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if s|base.B2i32(v == 0) != 0 {
		goto n
	}
	if uint32(v) < 2147483647 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 2147483646
	m.StepsLeft = b - 1
	Fn3433(m, 2, 8513692, c)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	goto b
f:
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(O)+16)))
	s = o
	t = aa
	u = aI
	goto d
p:
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(T)+16)))
	aa = aH
	goto f
g:
	m.StepsLeft = b - 1
	Fn3433(m, 3, 8441848, 0)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto b
e:
	if P != 1 {
		goto g
	}
	if az == 1 {
		goto p
	}
	m.StepsLeft = b - 1
	Fn3433(m, 4, 8441848, 0)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto b
m:
	A = l0 + 48
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if aj != 9 {
		goto q
	}
	j = *(*int32)(unsafe.Add(a, uint32(A)))
	ak = *(*int32)(unsafe.Add(a, uint32(j)+12))
	al = *(*int32)(unsafe.Add(a, _consts[185]))
	if ak == al {
		goto h
	}
	am = *(*int32)(unsafe.Add(a, uint32(j)+12))
	an = *(*int32)(unsafe.Add(a, _consts[187]))
	if am == an {
		goto h
	}
	m.StepsLeft = b - 1
	Fn3432(m, 1, 8493292, 0)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
q:
	B = 1
	C = *(*int32)(unsafe.Add(a, _consts[58]))
	if C != 0 {
		goto r
	}
	D = 9
s:
	if C != 0 {
		goto t
	}
	E = 14
u:
	e = D
	f = B
	g = E
	h = A
	goto c
a:
	m.StepsLeft = b
	return
h:
	F = 1
	k = *(*int32)(unsafe.Add(a, uint32(j)+16))
	l = 34
	G = 44
	if d == F {
		s = F
		t = l
		u = G
		goto d
	}
	n = l0 + 64
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	switch ap + -1 {
	case 0:
		H = 0
		I = 1
		goto i
	default:
	case 3:
		goto v
	}
	J = 2
	m.StepsLeft = b - 1
	ar = Fn3446(m, n, c+8, J)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if ar != 0 {
		goto w
	}
	X = J
	Y = 1
	Z = n
x:
	e = 9
	f = X
	g = Y
	h = Z
	goto c
r:
	D = B
	goto s
t:
	E = 0
	goto u
j:
	if uint32(d) < 3 {
		s = o
		t = l
		u = G
		goto d
	}
	p = l0 + 80
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if at != 6 {
		goto y
	}
	N = p
z:
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	P = *(*int32)(unsafe.Add(a, uint32(O)+12))
	if d == 3 {
		goto A
	}
	q = l0 + 96
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if aw != 6 {
		goto B
	}
	S = q
C:
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	az = *(*int32)(unsafe.Add(a, uint32(T)+12))
	if d != 5 {
		goto e
	}
	r = l0 + 112
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if aA != 6 {
		goto D
	}
	aB = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aB
	goto e
i:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = H
	o = I
	goto j
v:
	aq = *(*int32)(unsafe.Add(a, uint32(n)))
	H = aq
	I = 0
	goto i
w:
	o = 0
	goto j
k:
	X = V
	Y = 4
	Z = W
	goto x
y:
	K = c + 12
	L = 3
	m.StepsLeft = b - 1
	au = Fn3453(m, p, K, L)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if au == 0 {
		V = L
		W = p
		goto k
	}
	N = K
	goto z
A:
	if P == 1 {
		aa = l
		goto f
	}
	goto g
B:
	Q = c + 12
	R = 4
	m.StepsLeft = b - 1
	ax = Fn3453(m, q, Q, R)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if ax != 0 {
		S = Q
		goto C
	}
	e = 9
	f = R
	g = 4
	h = q
	goto c
D:
	U = 5
	m.StepsLeft = b - 1
	aC = Fn3453(m, r, c+4, U)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if aC != 0 {
		goto e
	}
	V = U
	W = r
	goto k
l:
	aS = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	af = Fn2902(m, k, base.I32_extend8_s(u), base.I32_extend8_s(t), ab, aS, ae)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if af != 0 {
		ag = af
		goto E
	}
	m.StepsLeft = b - 1
	aU = Fn2903(m)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	ag = aU
E:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = ag
	goto b
o:
	m.StepsLeft = b - 1
	w = Fn5415(m, v+1)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	aP = Fn2939(m, k, w, aO+1, c+12)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	if aP != 0 {
		ae = w
		goto l
	}
	m.StepsLeft = b - 1
	Fn5416(m, w)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
n:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = -1
	ac = 0
	m.StepsLeft = b - 1
	ad = Fn2939(m, k, ac, ac, c+12)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if ad != 0 {
		ae = ad
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
}
func Fn3031(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var W, X, Y, b, Z, aa, ab, z, d, A, ac, ad, o, ae, af, p int32
	var ag, q, ah, ai, f, B, C, aj, ak, D, i, al, E, am, g, r int32
	var an, ao, s, ap, aq, F, G, ar, j, h, H, t, I, J, u, e int32
	var as, K, k, L, at, au, av, N, aw, O, v, ax, ay, P, Q, R int32
	var az, aA, aB, aC, S, l, T, w, x, n, U, V, aD, y, aE int32
	_ = X
	W = *(*int32)(unsafe.Add(a, _consts[206]))
	m.StepsLeft = c - 1
	X = Fn3473(m, l0, W)
	a = m.M
	c = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if l2 != 0 {
		d = l2
		goto e
	}
	if l4 == 0 {
		d = l2
		goto e
	}
	Z = 0
	aa = *(*int32)(unsafe.Add(a, _consts[206]))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+8)))
	if ab != 0 {
		goto h
	}
	z = Z
i:
	d = z
e:
	A = b + 48
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if ac != 2 {
		goto j
	}
	base.MemoryCopy(m, A, l1, int32(152))
	ad = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ad&-4194433 | 4194304
	o = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(o)+4)))
	if ae&64 != 0 {
		goto k
	}
	af = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = af + 1
k:
	p = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if p == 0 {
		goto l
	}
	ag = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = ag + 1
l:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+68))
	if q&1 == 0 {
		f = q
		goto m
	}
	ah = *(*int32)(unsafe.Add(a, _consts[207]))
	ai = *(*int32)(unsafe.Add(a, uint32(ah+q)))
	f = ai
m:
	if l5 != 0 {
		goto n
	}
	if f != 0 {
		C = f
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if B != 0 {
		C = B
		goto f
	}
	g = 0
b:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = g
o:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if r&1 == 0 {
		s = r
		goto p
	}
	an = *(*int32)(unsafe.Add(a, _consts[207]))
	ao = *(*int32)(unsafe.Add(a, uint32(an+r)))
	s = ao
p:
	if s == 0 {
		goto q
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if ap != d {
		goto d
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+7)))
	if aq&4 == 0 {
		w = s
		goto g
	}
d:
	az = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	m.StepsLeft = c - 1
	aA = Fn5415(m, az)
	a = m.M
	c = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(b)+52))
	S = aC | 67108864
	l = aA
r:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = S
	T = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	if T == 0 {
		w = l
		goto g
	}
	base.MemoryFill(m, l, int32(0), T)
	w = l
g:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = w
	x = d
	n = l4
s:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = x
	U = 0
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = U
	if x == U {
		goto c
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = V | 1
	if n == 0 {
		goto c
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if aD != 8 {
		goto c
	}
	if V&16 != 0 {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(n)))
	aE = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = aE + 1
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = 776
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = y
c:
	m.StepsLeft = c
	return
a:
	m.StepsLeft = c
	return
h:
	z = aa
	goto i
j:
	base.MemoryCopy(m, A, l1, int32(88))
	av = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = av | 4194304
	N = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if N != 1453 {
		O = N
		goto t
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	O = aw
t:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 1453
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = O
	v = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(v)+4)))
	if ax&64 != 0 {
		goto u
	}
	ay = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = ay + 1
u:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if P != 0 {
		goto v
	}
	Q = 0
w:
	if P != 0 {
		goto x
	}
	R = 0
y:
	x = Q
	n = R
	goto s
n:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	if D == 0 {
		goto o
	}
	if f != 0 {
		g = f
		goto b
	}
	m.StepsLeft = c - 1
	i = Fn5221(m, D)
	a = m.M
	c = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)+68))
	if E&1 == 0 {
		goto z
	}
	am = *(*int32)(unsafe.Add(a, _consts[207]))
	*(*int32)(unsafe.Add(a, uint32(am+E))) = i
	g = i
	goto b
f:
	m.StepsLeft = c - 1
	aj = Fn5221(m, C)
	a = m.M
	c = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	g = aj
	goto b
z:
	*(*int32)(unsafe.Add(a, uint32(l1)+68)) = i
	g = i
	goto b
q:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if F&4194304 == 0 {
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if F&128 == 0 {
		goto A
	}
	if G != d {
		goto d
	}
A:
	if G == d {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = d
B:
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	j = (ar + 7) & -8
	h = *(*int32)(unsafe.Add(a, _consts[208]))
	H = *(*int32)(unsafe.Add(a, uint32(h)+4))
	t = *(*int32)(unsafe.Add(a, uint32(h)))
	if uint32(H-t) < uint32(j) {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = t + j
	k = t
D:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if L&1 == 0 {
		goto E
	}
	at = *(*int32)(unsafe.Add(a, _consts[207]))
	*(*int32)(unsafe.Add(a, uint32(at+L))) = k
F:
	au = *(*int32)(unsafe.Add(a, uint32(b)+52))
	S = au & -67108865
	l = k
	goto r
C:
	I = j + 16
	J = H - h
	if uint32(J) < uint32(I) {
		goto G
	}
	u = J
H:
	m.StepsLeft = c - 1
	e = Fn5415(m, u)
	a = m.M
	c = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = h
	*(*int32)(unsafe.Add(a, _consts[208])) = e
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = e + u
	K = e + 16
	*(*int32)(unsafe.Add(a, uint32(e))) = K + j
	k = K
	goto D
G:
	u = I
	goto H
E:
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = k
	goto F
v:
	Q = d
	goto w
x:
	R = l4
	goto y
}
func Fn3460(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, ab, c, I, C, i, d, f, g, j, k, J, ac, ad, K, ae int32
	var q, r, s, t, u, D, L, w, h, af, l, ag, N, O, P, E int32
	var Q, ah, R, x, ai, S, aj, ak, y, F, n, o, G, z, T, U int32
	var al, V, W, A, B, X, Y, v, Z, am, an, ao, H, ap, aa, aq int32
	var ar, as, e int32
	_ = af
	p = 0
	ab = m.G0
	c = ab - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = l1
	I = *(*int32)(unsafe.Add(a, _consts[52]))
	C = l1
	i = p
	d = p
	f = p
	g = p
	j = p
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	switch k + -90 {
	case 0, 7, 8, 10, 12, 14, 18, 20, 21, 22, 24, 25, 32:
		goto h
	case 1, 2, 3, 4, 5, 6, 9, 11, 13, 15, 16, 17, 19, 23, 26, 27, 28, 29, 30, 31, 33:
		goto d
	case 34:
		goto i
	default:
	}
	J = k + -65
	if 18 < uint32(J) {
		goto e
	}
	if int32(1)<<(uint(J)%32)&313509 == 0 {
		goto e
	}
h:
	q = i
	r = d + 1
	s = f
	t = g
	u = j
c:
	C = C + 1
	i = q
	d = r
	f = s
	g = t
	j = u
	goto g
a:
	m.G0 = c + 32
	m.StepsLeft = b
	return e
j:
	m.StepsLeft = b - 1
	Fn3461(m, 8500849)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	D = -1
	L = g & 1
	if L != 0 {
		goto l
	}
	w = d
m:
	if j&1 != 0 {
		goto n
	}
	h = d
o:
	af = base.B2i32(uint32(l0) < uint32(h))
	if uint32(l0) < uint32(h) {
		goto p
	}
	if uint32(l0) <= uint32(w) {
		goto q
	}
p:
	if l3&2 != 0 {
		e = D
		goto a
	}
	m.StepsLeft = b - 1
	l = Fn4805(m)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
	N = 16
	*(*int32)(unsafe.Add(a, uint32(c+N))) = l0
	*(*int32)(unsafe.Add(a, uint32(c))) = l + N
	if uint32(l0) < uint32(h) {
		goto r
	}
	O = 8398604
s:
	if h == w {
		goto t
	}
	P = O
u:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = P
	if uint32(l0) < uint32(h) {
		goto v
	}
	E = w
w:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = E
	if E == 1 {
		goto x
	}
	Q = 8435482
y:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = Q
	m.StepsLeft = b - 1
	Fn5354(m, 8459350, c)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if R&64 != 0 {
		e = D
		goto a
	}
	x = -1
	ai = *(*int32)(unsafe.Add(a, uint32(l)))
	S = ai + x
	*(*int32)(unsafe.Add(a, uint32(l))) = S
	if S != 0 {
		e = x
		goto a
	}
	if R&128 == 0 {
		goto z
	}
	m.StepsLeft = b - 1
	Fn7239(m, l)
	a = m.M
	b = m.StepsLeft
	e = x
	goto a
A:
	if g&1 != 0 {
		goto j
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(I)+27)))
	if ad&8 != 0 {
		goto B
	}
	K = d + base.B2i32(k == 43)
	q = i
	r = K
	s = K
	t = 1
	u = j
	goto c
d:
	m.StepsLeft = b - 1
	Fn3461(m, 8416735)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	switch k + -42 {
	case 0, 1:
		goto A
	case 2, 3, 4:
		goto d
	case 5:
		q = i
		r = d
		s = f
		t = g
		u = j
		goto c
	default:
	}
	if k == 33 {
		q = i
		r = d
		s = f
		t = g
		u = j
		goto c
	}
	if k == 0 {
		goto k
	}
	goto d
i:
	q = d
	r = d
	s = f
	t = g
	u = 1
	goto c
b:
	m.StepsLeft = b
	return 0
B:
	m.StepsLeft = b - 1
	Fn3430(m)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	e = -1
	goto a
l:
	w = D
	goto m
q:
	ak = *(*int32)(unsafe.Add(a, uint32(I)+28))
	if uint32(ak) < uint32(l0) {
		goto C
	}
	if L != 0 {
		goto D
	}
	y = f
E:
	F = 0
	n = l0
	o = F
	G = F
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if n == 0 {
		e = F
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)+28))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if T == 124 {
		goto F
	}
	V = T
	W = z
G:
	if V&254 != 42 {
		v = G
		goto H
	}
	A = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = A + 4
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = A + 8
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = W + 1
	X = *(*int32)(unsafe.Add(a, uint32(A)+4))
	if n != y {
		goto I
	}
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(B))) = Y
	*(*int32)(unsafe.Add(a, uint32(X))) = Y
	v = B
H:
	Z = o + 1
	am = *(*int32)(unsafe.Add(a, _consts[52]))
	m.StepsLeft = b - 1
	an = Fn3456(m, Z, o<<4+am+48, l2, c+28, l3)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
	if an != -1 {
		n = n + -1
		o = Z
		G = v
		goto f
	}
	H = -1
	if v == 0 {
		e = H
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(v)))
	if ap == 0 {
		e = H
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = 0
	e = H
	goto a
n:
	h = i
	goto o
r:
	O = 8400869
	goto s
t:
	P = 8391458
	goto u
v:
	E = h
	goto w
x:
	Q = 8581403
	goto y
z:
	m.StepsLeft = b - 1
	Fn5416(m, l)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto b
	}
	e = x
	goto a
C:
	m.StepsLeft = b - 1
	Fn3461(m, 8471304)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	y = d - f
	goto E
F:
	U = z + 1
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = U
	al = int32(*(*uint8)(unsafe.Add(a, uint32(z)+1)))
	V = al
	W = U
	goto G
I:
	aa = n - y
	*(*int32)(unsafe.Add(a, uint32(X))) = aa
	aq = *(*int32)(unsafe.Add(a, _consts[52]))
	*(*int32)(unsafe.Add(a, uint32(B))) = aq + o<<4 + 48
	n = y
	o = aa + o
	G = B
	goto f
}
func Fn3655(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aG, e, aH, f, d, z, q, aI, j, A, U, B, k, C, D, aJ int32
	var E, F, G, V, W, X, Y, Z, H, aK, aL, I, l, aM, c, aN int32
	var r, aO, s, aP, aa, t, aQ, J, i, ab, ac, ad, ae, K, af, ag int32
	var ah, L, ai, aj, aR, n, u, N, O, P, ak, al, am, an, ao, Q int32
	var aS, v, aT, ap, h, aq, aU, g, aV, ar, aW, as, aX, at, au, aY int32
	var av, aw, aZ, w, x, a0, ax, y, a1, a2, ay, a3, o, az, aA, aB int32
	var aC, R, aD, a4, aE, a5, S, T, aF, a6, p int32
	aG = m.G0
	e = aG - 48
	m.G0 = e
	aH = *(*int32)(unsafe.Add(a, uint32(l3)))
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = *(*int32)(unsafe.Add(a, uint32(f)+12))
	z = *(*int32)(unsafe.Add(a, uint32(d)+28))
	q = z | 1
	if aH != q {
		goto o
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	h = aI
b:
	if h != -1 {
		g = h
		goto g
	}
p:
	*(*int32)(unsafe.Add(a, uint32(e))) = l1 + 16
	aq = 0
	m.StepsLeft = b - 1
	Fn5351(m, aq, 8428849, e)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	p = aq
e:
	m.G0 = e + 48
	m.StepsLeft = b
	return p
g:
	aV = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if g != aV {
		goto q
	}
	ar = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if ar&134217728 == 0 {
		goto r
	}
	aW = *(*int32)(unsafe.Add(a, uint32(f)+44))
	at = aW
s:
	m.StepsLeft = b - 1
	au = Fn5237(m, at, l1)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	if au != 0 {
		goto t
	}
	av = 16
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = l1 + av
	aw = 0
	m.StepsLeft = b - 1
	Fn5351(m, aw, 8403801, e+av)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	p = aw
	goto e
o:
	j = *(*int32)(unsafe.Add(a, uint32(d)+20))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if A == 2 {
		goto u
	}
	U = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if U&67108864 == 0 {
		goto v
	}
u:
	B = z
	k = 0
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if j == k {
		goto x
	}
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	if l1 == C {
		goto y
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aJ = *(*int32)(unsafe.Add(a, uint32(C)+12))
	if D != aJ {
		goto h
	}
	E = 0
	if D == E {
		H = E
		goto i
	}
	F = l1 + 16
	G = C + 16
	V = D
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if W != X {
		goto A
	}
	Y = 1
	Z = V + -1
	if Z != 0 {
		F = F + Y
		G = G + Y
		V = Z
		goto z
	}
	H = E
i:
	if H != 0 {
		goto h
	}
y:
	if A != 2 {
		goto j
	}
	aK = *(*int32)(unsafe.Add(a, uint32(d)+80))
	if aK == 0 {
		goto B
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(d)+6)))
	if aL&64 != 0 {
		goto j
	}
B:
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(l3))) = q
j:
	h = k
	goto b
k:
	if v&16384 == 0 {
		goto p
	}
	switch A + -1 {
	case 0:
		goto C
	case 1:
		goto D
	default:
		h = j
		goto b
	}
x:
	aS = *(*int32)(unsafe.Add(a, uint32(d)+4))
	v = aS
	goto k
v:
	I = z
	l = 0
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if j == l {
		v = U
		goto k
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	c = *(*int32)(unsafe.Add(a, uint32(I)))
	if c&3 == 0 {
		i = c
		goto c
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if aN != 0 {
		goto F
	}
	u = c - c
G:
	if aM != u {
		goto l
	}
	N = 0
	if u == N {
		Q = N
		goto m
	}
	O = l1 + 16
	P = c
	ak = u
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if al != am {
		goto I
	}
	an = 1
	ao = ak + -1
	if ao != 0 {
		O = O + an
		P = P + an
		ak = ao
		goto H
	}
	Q = N
m:
	if Q != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(l3))) = q
	g = l
	goto g
h:
	B = B + 16
	k = k + 1
	goto w
A:
	H = W - X
	goto i
l:
	I = I + 16
	l = l + 1
	goto E
d:
	u = n - c
	goto G
c:
	ab = i + -5
	ac = i + -4
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ad = 4
	ae = ab + ad
	K = ac + ad
	af = *(*int32)(unsafe.Add(a, uint32(K)))
	ag = -2139062144
	if (16843008-af|af)&ag == ag {
		ab = ae
		ac = K
		goto J
	}
	ah = ae
	L = K
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ai = 1
	aj = ah + ai
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if aR != 0 {
		ah = aj
		L = L + ai
		goto K
	}
	n = aj
	goto d
F:
	r = c + 1
	if r&3 == 0 {
		i = r
		goto c
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if aO == 0 {
		n = r
		goto d
	}
	s = c + 2
	if s&3 == 0 {
		i = s
		goto c
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if aP == 0 {
		n = s
		goto d
	}
	aa = 3
	t = c + aa
	if t&aa == 0 {
		i = t
		goto c
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if aQ == 0 {
		n = t
		goto d
	}
	J = c + 4
	if J&3 != 0 {
		n = J
		goto d
	}
	i = J
	goto c
I:
	Q = al - am
	goto m
f:
	*(*int32)(unsafe.Add(a, uint32(l3))) = q
	ap = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = ap
	h = ap
	goto b
C:
	if v&67108864 != 0 {
		h = j
		goto b
	}
	goto f
D:
	if v&4194304 == 0 {
		goto f
	}
	aT = *(*int32)(unsafe.Add(a, uint32(d)+80))
	if aT == 0 {
		goto f
	}
	h = j
	goto b
a:
	m.StepsLeft = b
	return 0
q:
	w = *(*int32)(unsafe.Add(a, uint32(f)+28))
	if uint32(g) < uint32(w) {
		goto L
	}
	x = g + 1
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = x
	a0 = *(*int32)(unsafe.Add(a, _consts[209]))
	ax = *(*int32)(unsafe.Add(a, _consts[210]))
	y = x - w
	if uint32((a0-ax)>>4) <= uint32(y) {
		goto M
	}
	*(*int32)(unsafe.Add(a, _consts[210])) = ax + y<<4
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = a1
N:
	az = g << 4
	aA = o + az + 48
	if uint32(y) < 2 {
		S = aA
		T = x
		goto n
	}
	aB = w << 4
	aC = az - aB
	R = aB + o + 56
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = 0
	aD = aC + -16
	if aD != 0 {
		aC = aD
		R = R + 16
		goto O
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(o)+24))
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = a4 | 67108864
	S = aA
	T = x
n:
	*(*int32)(unsafe.Add(a, uint32(l2))) = T
	p = S
	goto e
r:
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = ar | 134217728
	m.StepsLeft = b - 1
	as = Fn5200(m)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = as
	at = as
	goto s
t:
	*(*int32)(unsafe.Add(a, uint32(l2))) = g + 1
	p = au
	goto e
P:
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = l1 + 16
	aF = 0
	m.StepsLeft = b - 1
	Fn5351(m, aF, 8403801, e+32)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	p = aF
	goto e
L:
	aE = f + g<<4
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(aE+56))))
	if a5 != 0 {
		goto P
	}
	S = aE + 48
	T = g + 1
	goto n
M:
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	ay = Fn3648(m, a2, w, y)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = ay
	o = ay
	goto N
}
func Fn3851(m *base.Module, l0 int32, l1 int32) int32 {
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
	if u != 12 {
		h = k
		i = u
		goto l
	}
	v = *(*int32)(unsafe.Add(a, uint32(k)))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(v)+8)))
	h = v
	i = T
l:
	w = i & 255
	if w != 7 {
		goto m
	}
	d = h
c:
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	aD = *(*int32)(unsafe.Add(a, uint32(g)))
	if 2 <= uint32(aD) {
		goto n
	}
	p = g
e:
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	m.StepsLeft = b - 1
	j = Fn5240(m, p, l0+aI)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if j != 0 {
		goto o
	}
	m.StepsLeft = b - 1
	Fn3615(m)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
f:
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	s = l0 + aP
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(s)+9)))
	if aQ == 0 {
		goto g
	}
	O = *(*int32)(unsafe.Add(a, uint32(s)))
	aR = *(*int32)(unsafe.Add(a, uint32(O)))
	P = aR + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = P
	if P != 0 {
		goto g
	}
	aS = *(*int32)(unsafe.Add(a, uint32(s)))
	m.StepsLeft = b - 1
	Fn5094(m, aS)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
g:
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
		goto h
	}
	Q = *(*int32)(unsafe.Add(a, uint32(t)))
	aY = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = aY + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = R
	if R != 0 {
		goto h
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(t)))
	m.StepsLeft = b - 1
	Fn5094(m, aZ)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
h:
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return a1 + 56
m:
	if w != 10 {
		c = h
		A = i
		goto p
	}
	x = *(*int32)(unsafe.Add(a, uint32(h)))
	y = x + 8
	z = int32(*(*uint8)(unsafe.Add(a, uint32(x)+16)))
	if z == 7 {
		d = y
		goto c
	}
	c = y
	A = z
p:
	B = A & 255
	switch B + -6 {
	case 0:
		goto q
	default:
	case 2:
		goto r
	}
	if 2 < uint32(B) {
		goto s
	}
	if i&255 != 10 {
		goto d
	}
	H = *(*int32)(unsafe.Add(a, uint32(h)))
	am = *(*int32)(unsafe.Add(a, uint32(H)+24))
	if am == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	an = Fn3623(m, H)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if an != 0 {
		goto d
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	o = l0 + ap
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(o)+9)))
	if aq == 0 {
		goto i
	}
	I = *(*int32)(unsafe.Add(a, uint32(o)))
	ar = *(*int32)(unsafe.Add(a, uint32(I)))
	J = ar + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = J
	if J != 0 {
		goto i
	}
	as = *(*int32)(unsafe.Add(a, uint32(o)))
	m.StepsLeft = b - 1
	Fn5094(m, as)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
i:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if au&6 == 0 {
		goto b
	}
	av = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+av)+8)) = 0
	goto b
q:
	m.StepsLeft = b - 1
	Fn3850(m)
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
		goto j
	}
	F = *(*int32)(unsafe.Add(a, uint32(n)))
	ah = *(*int32)(unsafe.Add(a, uint32(F)))
	G = ah + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = G
	if G != 0 {
		goto j
	}
	ai = *(*int32)(unsafe.Add(a, uint32(n)))
	m.StepsLeft = b - 1
	Fn5094(m, ai)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
j:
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
	Fn3837(m, e, 0, l0+V, l1, l0)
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
		goto k
	}
	C = *(*int32)(unsafe.Add(a, uint32(l)))
	Z = *(*int32)(unsafe.Add(a, uint32(C)))
	D = Z + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = D
	if D != 0 {
		goto k
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l)))
	m.StepsLeft = b - 1
	Fn5094(m, aa)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
k:
	ac = *(*int32)(unsafe.Add(a, uint32(e)))
	E = ac + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = E
	if E != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn3232(m, e)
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
	m.StepsLeft = b - 1
	Fn3839(m)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto f
d:
	m.StepsLeft = b - 1
	f = Fn5200(m)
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
	Fn3607(m)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(f)))
	K = aA + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = K
	if K != 0 {
		d = c
		goto c
	}
	m.StepsLeft = b - 1
	Fn5253(m, f)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto f
n:
	m.StepsLeft = b - 1
	L = Fn5221(m, g)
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
		goto e
	}
	aG = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = aG + -1
	aH = *(*int32)(unsafe.Add(a, uint32(d)))
	p = aH
	goto e
o:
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
}
func Fn3853(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var R, n, t, u, S, i, l, v, w, x, y, d, z, A, f, T int32
	var B, o, C, U, V, W, X, D, Y, Z, aa, ab, ac, g, ad, ae int32
	var af, ag, ah, E, ai, aj, ak, p, al, am, F, an, c, j, ao, ap int32
	var aq, ar, as, G, H, at, e, au, av, aw, I, ax, J, ay, az, K int32
	var aA, k, aB, aC, L, aD, h, aE, aF, aG, N, aH, aI, q, aJ, aK int32
	var r, O, aL, aM, aN, aO, s, aP, P, aQ, Q, aR, aS, aT int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	R = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	n = l0 + R
	t = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if t != 12 {
		i = n
		l = t
		goto j
	}
	u = *(*int32)(unsafe.Add(a, uint32(n)))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(u)+8)))
	i = u
	l = S
j:
	v = l & 255
	if v != 7 {
		goto k
	}
	c = i
c:
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	ao = *(*int32)(unsafe.Add(a, uint32(j)))
	if uint32(ao) < 2 {
		goto h
	}
	m.StepsLeft = b - 1
	ap = Fn5221(m, j)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(c))) = ap
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if ar&64 != 0 {
		goto h
	}
	as = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = as + -1
h:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	H = l0 + G
	at = int32(*(*uint8)(unsafe.Add(a, uint32(H)+8)))
	if at != 0 {
		k = H
		goto d
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if au&64 != 0 {
		I = G
		goto l
	}
	av = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = av + 1
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	I = aw
l:
	m.StepsLeft = b - 1
	Fn3627(m, I, l0)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	J = 11252440
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if ay&64 != 0 {
		k = J
		goto d
	}
	az = *(*int32)(unsafe.Add(a, uint32(e)))
	K = az + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = K
	if K != 0 {
		k = J
		goto d
	}
	m.StepsLeft = b - 1
	Fn5253(m, e)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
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
	s = l0 + aO
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(s)+9)))
	if aP == 0 {
		goto i
	}
	P = *(*int32)(unsafe.Add(a, uint32(s)))
	aQ = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = Q
	if Q != 0 {
		goto i
	}
	aR = *(*int32)(unsafe.Add(a, uint32(s)))
	m.StepsLeft = b - 1
	Fn5094(m, aR)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
i:
	aT = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return aT + 56
k:
	if v != 10 {
		d = i
		z = l
		goto m
	}
	w = *(*int32)(unsafe.Add(a, uint32(i)))
	x = w + 8
	y = int32(*(*uint8)(unsafe.Add(a, uint32(w)+16)))
	if y == 7 {
		c = x
		goto c
	}
	d = x
	z = y
m:
	A = z & 255
	switch A + -6 {
	case 0:
		goto n
	default:
	case 2:
		goto o
	}
	if 2 < uint32(A) {
		goto p
	}
	if l&255 != 10 {
		goto f
	}
	D = *(*int32)(unsafe.Add(a, uint32(i)))
	Y = *(*int32)(unsafe.Add(a, uint32(D)+24))
	if Y == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Z = Fn3623(m, D)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z != 0 {
		goto f
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ab&6 == 0 {
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+ac)+8)) = 0
	goto b
g:
	m.StepsLeft = b - 1
	Fn3837(m, f, 0, p, l1, l0)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(f)))
	F = am + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = F
	if F != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn3232(m, f)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto b
q:
	m.StepsLeft = b - 1
	Fn3627(m, B, l0)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	p = 11252440
	goto g
n:
	m.StepsLeft = b - 1
	Fn3850(m)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if W&6 == 0 {
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+X)+8)) = 0
	goto b
o:
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	T = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = T + 1
	B = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	o = l0 + B
	C = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	if C == 0 {
		goto q
	}
	if C != 10 {
		p = o
		goto g
	}
	U = *(*int32)(unsafe.Add(a, uint32(o)))
	p = U + 8
	goto g
a:
	m.StepsLeft = b
	return 0
p:
	m.StepsLeft = b - 1
	Fn3839(m)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto e
f:
	m.StepsLeft = b - 1
	g = Fn5200(m)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = g
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 775
	if ae != 2 {
		c = d
		goto c
	}
	af = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = af + 1
	m.StepsLeft = b - 1
	Fn3607(m)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(g)))
	E = ah + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = E
	if E != 0 {
		c = d
		goto c
	}
	m.StepsLeft = b - 1
	Fn5253(m, g)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto e
d:
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if aB != 10 {
		L = k
		goto r
	}
	aC = *(*int32)(unsafe.Add(a, uint32(k)))
	L = aC + 8
r:
	aD = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	h = Fn5240(m, aD, L)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if h != 0 {
		goto s
	}
	m.StepsLeft = b - 1
	Fn3615(m)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto e
s:
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(h)+9)))
	if aG == 0 {
		goto t
	}
	N = *(*int32)(unsafe.Add(a, uint32(h)))
	aH = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(N))) = aH + 1
t:
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aI == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(h)))
	aJ = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	r = l0 + aK
	O = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = aJ
	*(*int32)(unsafe.Add(a, uint32(r))) = q
	if O&65280 == 0 {
		goto b
	}
	aL = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = aL + 1
	goto b
}
func Fn3862(m *base.Module, l0 int32, l1 int32) int32 {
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
	if o != 7 {
		goto l
	}
	d = l
c:
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	aj = *(*int32)(unsafe.Add(a, uint32(j)))
	if 2 <= uint32(aj) {
		goto m
	}
	r = j
g:
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	e = Fn3845(m, r, l0+ao, l0)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if e == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if aq == 0 {
		f = e
		goto e
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if ar != 10 {
		t = e
		goto h
	}
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	as = *(*int32)(unsafe.Add(a, uint32(s)+24))
	if as == 0 {
		goto n
	}
	at = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	au = *(*int32)(unsafe.Add(a, uint32(at)+4))
	m.StepsLeft = b - 1
	av = Fn3635(m, e, p, 1, int32(uint32(au)>>31), g+12)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	n = av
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
	I = aF + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = I
	if I != 0 {
		goto o
	}
	m.StepsLeft = b - 1
	Fn5094(m, k)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
b:
	aL = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	x = l0 + aL
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(x)+9)))
	if aM == 0 {
		goto k
	}
	J = *(*int32)(unsafe.Add(a, uint32(x)))
	aN = *(*int32)(unsafe.Add(a, uint32(J)))
	K = aN + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = K
	if K != 0 {
		goto k
	}
	aO = *(*int32)(unsafe.Add(a, uint32(x)))
	m.StepsLeft = b - 1
	Fn5094(m, aO)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
k:
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = g + 16
	m.StepsLeft = b
	return aQ + 56
d:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aJ == 0 {
		goto b
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aK)+8)) = 1
	goto b
l:
	if o != 10 {
		c = l
		q = o
		goto p
	}
	y = *(*int32)(unsafe.Add(a, uint32(l)))
	z = y + 8
	A = int32(*(*uint8)(unsafe.Add(a, uint32(y)+16)))
	if A == 7 {
		d = z
		goto c
	}
	c = z
	q = A
p:
	switch q + -6 {
	case 0:
		goto q
	default:
	case 2:
		goto r
	}
	if 2 < uint32(q) {
		goto s
	}
	if o != 10 {
		goto f
	}
	C = *(*int32)(unsafe.Add(a, uint32(l)))
	X = *(*int32)(unsafe.Add(a, uint32(C)+24))
	if X == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Y = Fn3623(m, C)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y != 0 {
		goto f
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aa&6 == 0 {
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+ab)+8)) = 0
	goto b
q:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	V = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	m.StepsLeft = b - 1
	Fn3838(m, c, l0+U, V, l1, l0)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto b
r:
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	O = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = O + 1
	P = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	m.StepsLeft = b - 1
	Fn3837(m, h, l0+P, Q, l1, l0)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(h)))
	B = S + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = B
	if B != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn3232(m, h)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return 0
s:
	m.StepsLeft = b - 1
	Fn3839(m)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto d
f:
	m.StepsLeft = b - 1
	i = Fn5200(m)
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
	Fn3607(m)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(i)))
	D = ag + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = D
	if D != 0 {
		d = c
		goto c
	}
	m.StepsLeft = b - 1
	Fn5253(m, i)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto d
m:
	m.StepsLeft = b - 1
	E = Fn5221(m, j)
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
	*(*int32)(unsafe.Add(a, uint32(j))) = am + -1
	an = *(*int32)(unsafe.Add(a, uint32(d)))
	r = an
	goto g
e:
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
	goto i
h:
	ay = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = ay
	f = t
	goto e
n:
	F = s + 8
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(s)+17)))
	if ax == 0 {
		f = F
		goto e
	}
	t = F
	goto h
o:
	aH = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if aH&-1008 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn5072(m, k)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn3868(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Q, h, j, v, w, x, c, l, e, R, S, n, T, U, y, V int32
	var W, o, X, z, Y, A, Z, aa, ab, B, ac, ad, ae, p, af, C int32
	var ag, D, ah, ai, aj, ak, E, al, am, an, ao, q, ap, F, aq, G int32
	var ar, as, at, au, f, av, aw, ax, ay, az, H, aA, aB, d, i, aC int32
	var aD, aE, aF, aG, aH, r, aI, aJ, I, aK, g, aL, aM, aN, k, aO int32
	var aP, J, aQ, aR, K, aS, L, aT, aU, aV, s, aW, aX, t, N, aY int32
	var aZ, u, a0, O, a1, P, a2, a3, a4, a5, a6 int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = l0 + Q
	j = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if j != 7 {
		goto l
	}
	d = h
c:
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	aC = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(aC) < 2 {
		goto f
	}
	m.StepsLeft = b - 1
	aD = Fn5221(m, i)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(d))) = aD
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if aF&64 != 0 {
		goto f
	}
	aG = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = aG + -1
f:
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	r = l0 + aH
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(r)+8)))
	if aI != 10 {
		I = r
		goto m
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(r)))
	I = aJ + 8
m:
	aK = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	g = Fn5240(m, aK, I)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if g != 0 {
		goto n
	}
	m.StepsLeft = b - 1
	Fn3615(m)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
g:
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	u = l0 + aZ
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(u)+9)))
	if a0 == 0 {
		goto h
	}
	O = *(*int32)(unsafe.Add(a, uint32(u)))
	a1 = *(*int32)(unsafe.Add(a, uint32(O)))
	P = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = P
	if P != 0 {
		goto h
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(u)))
	m.StepsLeft = b - 1
	Fn5094(m, a2)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
h:
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if a4 == 0 {
		goto b
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+a5)+8)) = 1
b:
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return a6 + 56
l:
	if j != 10 {
		c = h
		l = j
		goto o
	}
	v = *(*int32)(unsafe.Add(a, uint32(h)))
	w = v + 8
	x = int32(*(*uint8)(unsafe.Add(a, uint32(v)+16)))
	if x == 7 {
		d = w
		goto c
	}
	c = w
	l = x
o:
	switch l + -6 {
	case 0:
		goto p
	default:
	case 2:
		goto q
	}
	if 2 < uint32(l) {
		goto r
	}
	if j != 10 {
		goto d
	}
	E = *(*int32)(unsafe.Add(a, uint32(h)))
	al = *(*int32)(unsafe.Add(a, uint32(E)+24))
	if al == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	am = Fn3623(m, E)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am != 0 {
		goto d
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	q = l0 + ao
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(q)+9)))
	if ap == 0 {
		goto i
	}
	F = *(*int32)(unsafe.Add(a, uint32(q)))
	aq = *(*int32)(unsafe.Add(a, uint32(F)))
	G = aq + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = G
	if G != 0 {
		goto i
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
i:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if at&6 == 0 {
		goto b
	}
	au = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+au)+8)) = 0
	goto b
p:
	m.StepsLeft = b - 1
	Fn3850(m)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	p = l0 + ae
	af = int32(*(*uint8)(unsafe.Add(a, uint32(p)+9)))
	if af == 0 {
		goto j
	}
	C = *(*int32)(unsafe.Add(a, uint32(p)))
	ag = *(*int32)(unsafe.Add(a, uint32(C)))
	D = ag + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = D
	if D != 0 {
		goto j
	}
	ah = *(*int32)(unsafe.Add(a, uint32(p)))
	m.StepsLeft = b - 1
	Fn5094(m, ah)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
j:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aj&6 == 0 {
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+ak)+8)) = 0
	goto b
q:
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	R = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = R + 1
	S = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	n = l0 + S
	T = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if T != 10 {
		y = n
		goto s
	}
	U = *(*int32)(unsafe.Add(a, uint32(n)))
	y = U + 8
s:
	m.StepsLeft = b - 1
	Fn3837(m, e, 0, y, l1, l0)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	o = l0 + W
	X = int32(*(*uint8)(unsafe.Add(a, uint32(o)+9)))
	if X == 0 {
		goto k
	}
	z = *(*int32)(unsafe.Add(a, uint32(o)))
	Y = *(*int32)(unsafe.Add(a, uint32(z)))
	A = Y + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = A
	if A != 0 {
		goto k
	}
	Z = *(*int32)(unsafe.Add(a, uint32(o)))
	m.StepsLeft = b - 1
	Fn5094(m, Z)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
k:
	ab = *(*int32)(unsafe.Add(a, uint32(e)))
	B = ab + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = B
	if B != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn3232(m, e)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return 0
r:
	m.StepsLeft = b - 1
	Fn3839(m)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto g
d:
	m.StepsLeft = b - 1
	f = Fn5200(m)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	if aw != 2 {
		d = c
		goto c
	}
	ax = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = ax + 1
	m.StepsLeft = b - 1
	Fn3607(m)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(f)))
	H = az + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = H
	if H != 0 {
		d = c
		goto c
	}
	m.StepsLeft = b - 1
	Fn5253(m, f)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto g
n:
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	k = l0 + aN
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if aO != 10 {
		goto e
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(g)+9)))
	if aP == 0 {
		goto t
	}
	J = *(*int32)(unsafe.Add(a, uint32(g)))
	aQ = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(J))) = aQ + 1
t:
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(k)+9)))
	if aR == 0 {
		goto e
	}
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	aS = *(*int32)(unsafe.Add(a, uint32(K)))
	L = aS + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = L
	if L != 0 {
		goto e
	}
	aT = *(*int32)(unsafe.Add(a, uint32(k)))
	m.StepsLeft = b - 1
	Fn5094(m, aT)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
e:
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aV == 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(g)))
	aW = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	t = l0 + aX
	N = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = aW
	*(*int32)(unsafe.Add(a, uint32(t))) = s
	if N&65280 == 0 {
		goto b
	}
	aY = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = aY + 1
	goto b
}
func Fn3870(m *base.Module, l0 int32, l1 int32) int32 {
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
	if o != 7 {
		goto k
	}
	d = l
d:
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	aq = *(*int32)(unsafe.Add(a, uint32(j)))
	if 2 <= uint32(aq) {
		goto l
	}
	r = j
g:
	av = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	e = Fn3845(m, r, l0+av, l0)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if e == 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if ax == 0 {
		f = e
		goto e
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if ay != 10 {
		t = e
		goto h
	}
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	az = *(*int32)(unsafe.Add(a, uint32(s)+24))
	if az == 0 {
		goto m
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	m.StepsLeft = b - 1
	aC = Fn3635(m, e, p, 1, int32(uint32(aB)>>31), g+12)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	n = aC
i:
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aI == 0 {
		goto j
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
		goto j
	}
	aL = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = aL + 1
j:
	k = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if k == 0 {
		goto b
	}
	aM = *(*int32)(unsafe.Add(a, uint32(k)))
	L = aM + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = L
	if L != 0 {
		goto n
	}
	m.StepsLeft = b - 1
	Fn5094(m, k)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
b:
	aS = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = g + 16
	m.StepsLeft = b
	return aS + 56
c:
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aQ == 0 {
		goto b
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aR)+8)) = 1
	goto b
k:
	if o != 10 {
		c = l
		q = o
		goto o
	}
	x = *(*int32)(unsafe.Add(a, uint32(l)))
	y = x + 8
	z = int32(*(*uint8)(unsafe.Add(a, uint32(x)+16)))
	if z == 7 {
		d = y
		goto d
	}
	c = y
	q = z
o:
	switch q + -6 {
	case 0:
		goto p
	default:
	case 2:
		goto q
	}
	if 2 < uint32(q) {
		goto r
	}
	if o != 10 {
		goto f
	}
	D = *(*int32)(unsafe.Add(a, uint32(l)))
	aa = *(*int32)(unsafe.Add(a, uint32(D)+24))
	if aa == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	ab = Fn3623(m, D)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab != 0 {
		goto f
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l0+E)+8)))
	if ad != 0 {
		goto s
	}
	m.StepsLeft = b - 1
	Fn3627(m, E, l0)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
s:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if af&6 == 0 {
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+ag)+8)) = 0
	goto b
p:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	m.StepsLeft = b - 1
	Fn3838(m, c, l0+X, Y, l1, l0)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto b
q:
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	P = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = P + 1
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	A = l0 + Q
	R = int32(*(*uint8)(unsafe.Add(a, uint32(A)+8)))
	if R != 0 {
		B = A
		goto t
	}
	m.StepsLeft = b - 1
	Fn3619(m, l0)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	B = 11252440
t:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	m.StepsLeft = b - 1
	Fn3837(m, h, B, T, l1, l0)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(h)))
	C = V + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = C
	if C != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn3232(m, h)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return 0
r:
	m.StepsLeft = b - 1
	Fn3839(m)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l0+G)+8)))
	if ao != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn3627(m, G, l0)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto c
f:
	m.StepsLeft = b - 1
	i = Fn5200(m)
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
		goto d
	}
	aj = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = aj + 1
	m.StepsLeft = b - 1
	Fn3607(m)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(i)))
	F = al + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = F
	if F != 0 {
		d = c
		goto d
	}
	m.StepsLeft = b - 1
	Fn5253(m, i)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto c
l:
	m.StepsLeft = b - 1
	H = Fn5221(m, j)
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
		goto g
	}
	at = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = at + -1
	au = *(*int32)(unsafe.Add(a, uint32(d)))
	r = au
	goto g
e:
	u = *(*int32)(unsafe.Add(a, uint32(p)))
	aG = *(*int32)(unsafe.Add(a, uint32(p)+4))
	J = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = aG
	*(*int32)(unsafe.Add(a, uint32(f))) = u
	if J&65280 == 0 {
		n = f
		goto i
	}
	aH = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = aH + 1
	n = f
	goto i
h:
	aF = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = aF
	f = t
	goto e
m:
	I = s + 8
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(s)+17)))
	if aE == 0 {
		f = I
		goto e
	}
	t = I
	goto h
n:
	aO = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if aO&-1008 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn5072(m, k)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn3927(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var S, o, z, A, T, i, p, B, C, D, d, q, U, V, W, c int32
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
	if z != 12 {
		i = o
		p = z
		goto l
	}
	A = *(*int32)(unsafe.Add(a, uint32(o)))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(A)+8)))
	i = A
	p = T
l:
	switch p&255 + -7 {
	case 0:
		g = i
		goto g
	default:
		d = i
		q = p
	case 3:
		goto m
	}
n:
	if q&255 != 8 {
		goto o
	}
	U = *(*int32)(unsafe.Add(a, uint32(d)))
	V = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Fn3924(m, U, l0+V, l1, l0)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
b:
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	x = l0 + aN
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(x)+9)))
	if aO == 0 {
		goto h
	}
	O = *(*int32)(unsafe.Add(a, uint32(x)))
	aP = *(*int32)(unsafe.Add(a, uint32(O)))
	P = aP + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = P
	if P != 0 {
		goto h
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(x)))
	m.StepsLeft = b - 1
	Fn5094(m, aQ)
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
	R = aU + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = R
	if R != 0 {
		goto i
	}
	aV = *(*int32)(unsafe.Add(a, uint32(y)))
	m.StepsLeft = b - 1
	Fn5094(m, aV)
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
e:
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	if aF&6 == 0 {
		goto f
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	w = l0 + aG
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(w)+9)))
	if aH == 0 {
		goto f
	}
	L = *(*int32)(unsafe.Add(a, uint32(w)))
	aI = *(*int32)(unsafe.Add(a, uint32(L)))
	N = aI + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = N
	if N != 0 {
		goto f
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(w)))
	m.StepsLeft = b - 1
	Fn5094(m, aJ)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
f:
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aL == 0 {
		goto b
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aM)+8)) = 1
	goto b
c:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	j = Fn3928(m, h, l0+ak, l0)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if j == 0 {
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	if r&6 == 0 {
		goto p
	}
	f = l0 + k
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
	Fn3917(m, s, f, l1, l0)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	n = H
q:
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
	K = aC + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = K
	if K != 0 {
		goto b
	}
	aD = *(*int32)(unsafe.Add(a, uint32(v)))
	m.StepsLeft = b - 1
	Fn5094(m, aD)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto b
g:
	e = *(*int32)(unsafe.Add(a, uint32(g)))
	af = *(*int32)(unsafe.Add(a, uint32(e)))
	if 2 <= uint32(af) {
		goto r
	}
	h = e
	goto c
m:
	B = *(*int32)(unsafe.Add(a, uint32(i)))
	C = B + 8
	D = int32(*(*uint8)(unsafe.Add(a, uint32(B)+16)))
	if D == 7 {
		g = C
		goto g
	}
	d = C
	q = D
	goto n
o:
	if 2 < uint32(q&255) {
		goto s
	}
	m.StepsLeft = b - 1
	c = Fn5200(m)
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
	Fn3607(m)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	E = ab + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	if E != 0 {
		h = c
		goto c
	}
	m.StepsLeft = b - 1
	Fn5253(m, c)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac == 0 {
		goto e
	}
a:
	m.StepsLeft = b
	return 0
s:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Fn3925(m, d, l0+ad, l1, l0)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto e
r:
	m.StepsLeft = b - 1
	F = Fn5221(m, e)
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
	*(*int32)(unsafe.Add(a, uint32(e))) = ai + -1
	aj = *(*int32)(unsafe.Add(a, uint32(g)))
	h = aj
	goto c
p:
	if r == 8 {
		goto t
	}
	if r != 1 {
		f = 0
		goto d
	}
	f = k
	goto d
t:
	G = l0 + k
	am = int32(*(*uint8)(unsafe.Add(a, uint32(G)+8)))
	if am != 0 {
		f = G
		goto d
	}
	m.StepsLeft = b - 1
	Fn3627(m, k, l0)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	f = 11252440
	goto d
j:
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	as = *(*int32)(unsafe.Add(a, uint32(ar<<2)+uint32(_consts[211])))
	m.StepsLeft = b - 1
	at = m.T0[as].(func(*base.Module, int32, int32, int32) int32)(m, l, l, f)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	n = l
	goto q
}
func Fn4037(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, W, k, X, e, c, n, Y, s, Z, aa, t, ab, ac, u, v int32
	var ad, w, ae, af, x, g, ag, y, ah, z, ai, A, B, aj, C, ak int32
	var D, i, al, E, F, p, am, G, an, H, ao, ap, I, aq, l, ar int32
	var as, at, au, d, f, J, av, aw, ax, K, ay, L, az, aA, N, aB int32
	var O, j, aC, P, Q, q, aD, R, aE, aF, aG, S, aH, aI, T, aJ int32
	var aK, r, aL, U, aM, V, aN, aO, aP, aQ, h int32
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k = l0 + W
	X = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if X != 6 {
		goto h
	}
	e = *(*int32)(unsafe.Add(a, uint32(o)))
	c = *(*int32)(unsafe.Add(a, uint32(k)))
	n = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if n != 0 {
		goto i
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	s = l0 + Y
	*(*int32)(unsafe.Add(a, uint32(s))) = e
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if Z&64 != 0 {
		t = 6
		goto j
	}
	aa = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = aa + 1
	t = 262
j:
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = t
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if ab&64 != 0 {
		h = l1
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	u = ac + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = u
	if u != 0 {
		h = l1
		goto b
	}
k:
	m.StepsLeft = b - 1
	Fn5416(m, c)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	h = l1
b:
	m.StepsLeft = b
	return h + 28
h:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if aq != 6 {
		goto l
	}
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	if ar&64 != 0 {
		d = l
		goto d
	}
	as = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = as + 1
	d = l
d:
	f = *(*int32)(unsafe.Add(a, uint32(o)))
	J = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if J != 0 {
		goto m
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(o)+9)))
	if av == 0 {
		goto n
	}
	aw = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = aw + 1
n:
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	K = l0 + ax
	*(*int32)(unsafe.Add(a, uint32(K))) = f
	ay = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if ay&64 != 0 {
		goto o
	}
	L = 262
p:
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = L
	az = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if az&64 != 0 {
		goto c
	}
	aA = *(*int32)(unsafe.Add(a, uint32(d)))
	N = aA + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = N
	if N == 0 {
		goto e
	}
c:
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r = l0 + aK
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(r)+9)))
	if aL == 0 {
		goto f
	}
	U = *(*int32)(unsafe.Add(a, uint32(r)))
	aM = *(*int32)(unsafe.Add(a, uint32(U)))
	V = aM + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = V
	if V != 0 {
		goto f
	}
	aN = *(*int32)(unsafe.Add(a, uint32(r)))
	m.StepsLeft = b - 1
	Fn5094(m, aN)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
f:
	aP = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = aP
	goto b
i:
	v = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(e)+4))
	w = v & ad & 512
	if v&64 != 0 {
		goto g
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if ae != 1 {
		goto g
	}
	af = *(*int32)(unsafe.Add(a, uint32(e)+12))
	x = af + n
	m.StepsLeft = b - 1
	g = Fn5417(m, c, x&-8+24)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	y = 0
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = x
	ah = *(*int32)(unsafe.Add(a, uint32(g)+4))
	z = ah & -513
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = z
	ai = *(*int32)(unsafe.Add(a, uint32(e)+12))
	A = ai + 1
	if A == y {
		goto q
	}
	B = 16
	base.MemoryCopy(m, g+n+B, e+B, A)
q:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = z | w
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	C = l0 + aj
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(C))) = g
	h = l1
	goto b
g:
	ak = *(*int32)(unsafe.Add(a, uint32(e)+12))
	D = ak + n
	m.StepsLeft = b - 1
	i = Fn5415(m, D&-8+24)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = D
	E = 0
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(i))) = 1
	F = i + 16
	p = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if p == E {
		goto r
	}
	base.MemoryCopy(m, F, c+16, p)
r:
	am = *(*int32)(unsafe.Add(a, uint32(e)+12))
	G = am + 1
	if G == 0 {
		goto s
	}
	base.MemoryCopy(m, F+p, e+16, G)
s:
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = w | 22
	an = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	H = l0 + an
	*(*int32)(unsafe.Add(a, uint32(H))) = i
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = 262
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if ao&64 != 0 {
		h = l1
		goto b
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	I = ap + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = I
	if I == 0 {
		goto k
	}
	h = l1
	goto b
a:
	m.StepsLeft = b
	return 0
l:
	m.StepsLeft = b - 1
	at = Fn5123(m, k)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	d = at
	goto d
e:
	m.StepsLeft = b - 1
	Fn5416(m, d)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto c
m:
	aB = *(*int32)(unsafe.Add(a, uint32(f)+12))
	O = aB + J
	m.StepsLeft = b - 1
	j = Fn5415(m, O&-8+24)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = O
	P = 0
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(j))) = 1
	Q = j + 16
	q = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if q == P {
		goto t
	}
	base.MemoryCopy(m, Q, d+16, q)
t:
	aD = *(*int32)(unsafe.Add(a, uint32(f)+12))
	R = aD + 1
	if R == 0 {
		goto u
	}
	base.MemoryCopy(m, Q+q, f+16, R)
u:
	aE = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	S = l0 + aG
	*(*int32)(unsafe.Add(a, uint32(S))) = j
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = aF&aE&512 | 22
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if aH&64 != 0 {
		goto c
	}
	aI = *(*int32)(unsafe.Add(a, uint32(d)))
	T = aI + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = T
	if T != 0 {
		goto c
	}
	goto e
o:
	L = 6
	goto p
}
func Fn4042(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var W, i, X, j, Y, Z, e, f, t, aa, n, ab, ac, u, ad, o int32
	var ae, af, ag, ah, v, g, ai, w, x, p, aj, y, ak, z, q, A int32
	var al, am, an, k, ao, ap, c, B, aq, ar, as, l, at, au, d, C int32
	var av, D, aw, E, ax, ay, F, G, az, H, aA, I, aB, aC, J, K int32
	var h, aD, L, N, r, aE, O, aF, aG, aH, P, aI, aJ, Q, aK, aL int32
	var aM, R, s, aN, aO, S, T, U, V int32
	W = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	i = l0 + W
	X = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = l0 + X
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if Y != 6 {
		goto d
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if Z != 6 {
		goto d
	}
	e = *(*int32)(unsafe.Add(a, uint32(i)))
	f = *(*int32)(unsafe.Add(a, uint32(j)))
	t = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if t != 0 {
		goto j
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	n = l0 + aa
	*(*int32)(unsafe.Add(a, uint32(n))) = e
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if ab&64 != 0 {
		S = n
		goto e
	}
	ac = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = ac + 1
	q = n
f:
	T = q
	U = 262
k:
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = U
	V = l1
l:
	m.StepsLeft = b
	return V + 28
e:
	T = S
	U = 6
	goto k
d:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	A = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if A == 6 {
		goto m
	}
	if A != 0 {
		goto n
	}
	m.StepsLeft = b - 1
	Fn3620(m, l0)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
n:
	m.StepsLeft = b - 1
	am = Fn5123(m, j)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	c = am
g:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if B == 6 {
		goto o
	}
	if B != 0 {
		goto p
	}
	m.StepsLeft = b - 1
	Fn3619(m, l0)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
p:
	m.StepsLeft = b - 1
	ar = Fn5123(m, i)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	d = ar
h:
	C = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if C != 0 {
		goto q
	}
	av = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	D = l0 + av
	*(*int32)(unsafe.Add(a, uint32(D))) = d
	aw = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if aw&64 != 0 {
		goto r
	}
	E = 262
s:
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = E
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if ax&64 != 0 {
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	F = ay + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = F
	if F == 0 {
		s = c
		goto c
	}
b:
	aO = *(*int32)(unsafe.Add(a, uint32(l0)))
	V = aO
	goto l
j:
	u = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if u != 0 {
		goto t
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	o = l0 + ad
	*(*int32)(unsafe.Add(a, uint32(o))) = f
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if ae&64 != 0 {
		S = o
		goto e
	}
	af = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = af + 1
	q = o
	goto f
t:
	ag = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(e)+4))
	v = u + t
	m.StepsLeft = b - 1
	g = Fn5415(m, v&-8+24)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = v
	w = 0
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(g))) = 1
	x = g + 16
	p = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if p == w {
		goto u
	}
	base.MemoryCopy(m, x, f+16, p)
u:
	aj = *(*int32)(unsafe.Add(a, uint32(e)+12))
	y = aj + 1
	if y == 0 {
		goto v
	}
	base.MemoryCopy(m, x+p, e+16, y)
v:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = ag&ah&512 | 22
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	z = l0 + ak
	*(*int32)(unsafe.Add(a, uint32(z))) = g
	q = z
	goto f
a:
	m.StepsLeft = b
	return 0
m:
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if ao&64 != 0 {
		c = k
		goto g
	}
	ap = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = ap + 1
	c = k
	goto g
o:
	l = *(*int32)(unsafe.Add(a, uint32(i)))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	if at&64 != 0 {
		d = l
		goto h
	}
	au = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = au + 1
	d = l
	goto h
c:
	m.StepsLeft = b - 1
	Fn5416(m, s)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	goto b
q:
	G = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if G != 0 {
		goto w
	}
	az = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	H = l0 + az
	*(*int32)(unsafe.Add(a, uint32(H))) = c
	aA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if aA&64 != 0 {
		goto x
	}
	I = 262
y:
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = I
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if aB&64 != 0 {
		goto b
	}
	aC = *(*int32)(unsafe.Add(a, uint32(d)))
	J = aC + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = J
	if J == 0 {
		s = d
		goto c
	}
	goto b
r:
	E = 6
	goto s
w:
	K = G + C
	m.StepsLeft = b - 1
	h = Fn5415(m, K&-8+24)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = K
	L = 0
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(h))) = 1
	N = h + 16
	r = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if r == L {
		goto z
	}
	base.MemoryCopy(m, N, c+16, r)
z:
	aE = *(*int32)(unsafe.Add(a, uint32(d)+12))
	O = aE + 1
	if O == 0 {
		goto A
	}
	base.MemoryCopy(m, N+r, d+16, O)
A:
	aF = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	P = l0 + aH
	*(*int32)(unsafe.Add(a, uint32(P))) = h
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = aG&aF&512 | 22
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if aI&64 != 0 {
		goto i
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(c)))
	Q = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Q
	if Q != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn5416(m, c)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
i:
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if aL&64 != 0 {
		goto b
	}
	aM = *(*int32)(unsafe.Add(a, uint32(d)))
	R = aM + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = R
	if R != 0 {
		goto b
	}
	s = d
	goto c
x:
	I = 6
	goto y
}
func Fn4106(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, j, I, k, o, J, t, K, e, u, v, L, l, N, O, P int32
	var p, Q, w, R, x, S, T, g, U, y, V, W, q, X, z, Y int32
	var c, h, Z, aa, ab, n, r, ac, ad, ae, af, ag, A, ah, ai, aj int32
	var ak, al, i, am, an, ao, ap, aq, ar, B, as, C, at, au, D, av int32
	var aw, ax, ay, az, f, aA, aB, aC, aD, aE, E int32
	var aF, aG int64
	var d, F, s, G float64
	_, _ = ay, aC
	H = m.G0
	j = H - 16
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k = l0 + I
	o = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if J&1 == 0 {
		goto h
	}
	if o&255 != 12 {
		e = k
		u = o
		goto i
	}
	t = *(*int32)(unsafe.Add(a, uint32(k)))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(t)+8)))
	e = t
	u = K
i:
	if u&255 != 10 {
		goto j
	}
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	L = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = L + 1
k:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	p = l0 + P
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(p)+9)))
	if Q == 0 {
		c = e
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(p)))
	R = *(*int32)(unsafe.Add(a, uint32(w)))
	x = R + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = x
	if x != 0 {
		c = e
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(p)))
	m.StepsLeft = b - 1
	Fn5094(m, S)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	c = e
c:
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	switch Z + -1 {
	case 0:
		goto l
	case 1:
		f = 0
		goto b
	case 2:
		goto m
	case 3:
		goto n
	case 4:
		goto o
	case 5:
		D = h
		goto e
	default:
	case 8:
		goto p
	}
	m.StepsLeft = b - 1
	Fn4125(m, h)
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
	C = as + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = C
	if C != 0 {
		goto d
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn5094(m, at)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
d:
	aE = *(*int32)(unsafe.Add(a, uint32(l0)))
	E = aE + 28
q:
	m.G0 = j + 16
	m.StepsLeft = b
	return E
h:
	if o&255 != 10 {
		c = k
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(k)))
	U = *(*int32)(unsafe.Add(a, uint32(g)))
	y = U + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = y
	if y != 0 {
		goto r
	}
	aG = *(*int64)(unsafe.Add(a, uint32(g)+8))
	V = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = V
	*(*int64)(unsafe.Add(a, uint32(j))) = aG
	m.StepsLeft = b - 1
	Fn5410(m, g)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	c = j
	goto c
j:
	m.StepsLeft = b - 1
	l = Fn5391(m)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N == 0 {
		*(*int64)(unsafe.Add(a, uint32(l))) = 111669149698
		aF = *(*int64)(unsafe.Add(a, uint32(e)))
		O = *(*int32)(unsafe.Add(a, uint32(e)+8))
		*(*int32)(unsafe.Add(a, uint32(l)+24)) = 0
		*(*int32)(unsafe.Add(a, uint32(l)+16)) = O
		*(*int64)(unsafe.Add(a, uint32(l)+8)) = aF
		*(*int32)(unsafe.Add(a, uint32(e)+8)) = 778
		*(*int32)(unsafe.Add(a, uint32(e))) = l
		goto k
	}
a:
	m.StepsLeft = b
	return 0
r:
	q = g + 8
	X = int32(*(*uint8)(unsafe.Add(a, uint32(g)+17)))
	if X == 0 {
		c = q
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(q)))
	Y = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = Y + 1
	c = q
	goto c
b:
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aB = *(*int32)(unsafe.Add(a, uint32(l0+aA)))
	m.StepsLeft = b - 1
	aC = Fn5242(m, aB, f, c)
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
	ay = Fn5226(m, aw, ax, c)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto d
p:
	m.StepsLeft = b - 1
	Fn3616(m, h)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(h)))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	f = ap
	goto b
o:
	d = *(*float64)(unsafe.Add(a, uint32(h)))
	if base.I64_reinterpret_f64(d)&9223372036854775807 < 9218868437227405312 {
		goto s
	}
	m.StepsLeft = b - 1
	Fn5104(m, d)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	i = 0
f:
	if base.F64_lt(d, float64(-2.147483648e+09)) != 0 {
		f = i
		goto b
	}
	if base.F64_gt(d, float64(2.147483647e+09)) != 0 {
		f = i
		goto b
	}
	if base.F64_eq(d, base.F64_convert_i32_s(i)) != 0 {
		f = i
		goto b
	}
	m.StepsLeft = b - 1
	Fn5105(m, d)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	f = i
	goto b
l:
	ab = *(*int32)(unsafe.Add(a, uint32(c)+4))
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	r = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if r&65280 == 0 {
		goto t
	}
	ac = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = ac + 1
t:
	m.StepsLeft = b - 1
	Fn5342(m, 8192, 8509937, 0)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5095(m, c)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	af = *(*int32)(unsafe.Add(a, _consts[58]))
	if af == 0 {
		D = 11253836
		goto e
	}
	if r&65280 == 0 {
		goto g
	}
	ag = *(*int32)(unsafe.Add(a, uint32(n)))
	A = ag + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = A
	if A != 0 {
		goto g
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn5094(m, ah)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
g:
	aj = *(*int32)(unsafe.Add(a, uint32(l0)))
	E = aj
	goto q
m:
	f = 1
	goto b
n:
	aa = *(*int32)(unsafe.Add(a, uint32(h)))
	f = aa
	goto b
s:
	if base.F64_gt(d, float64(2.147483647e+09)) != 0 {
		goto u
	}
	if base.F64_lt(d, float64(-2.147483648e+09)) == 0 {
		goto v
	}
u:
	m.StepsLeft = b - 1
	Fn5104(m, d)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	F = float64(4.294967296e+09)
	s = base.F64_copysign(base.F64_sub(d, base.F64_mul(base.F64_trunc(base.F64_mul(d, float64(2.3283064365386963e-10))), F)), d)
	if base.F64_lt(s, float64(0)) != 0 {
		goto w
	}
	G = s
x:
	i = base.I32_trunc_sat_f64_u(G)
	goto f
v:
	i = base.I32_trunc_sat_f64_s(d)
	goto f
w:
	G = base.F64_add(base.F64_ceil(s), F)
	goto x
}
func Fn4140(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Z, h, aa, C, ab, p, D, E, F, G, H, t, ac, ad, I, u int32
	var J, K, ae, af, ag, L, ah, N, ai, aj, k, i, ak, O, al, am int32
	var an, ao, d, e, ap, f, v, w, aq, q, P, r, ar, x, y, Q int32
	var s, j, as, R, S, at, T, g, au, av, aw, ax, ay, az, aA, l int32
	var aB, aC, aD, U, aE, aF, aG, n, aH, aI, aJ, aK, aL, aM, o, z int32
	var aN, aO, aP, A, aQ, V, aR, W, aS, aT, aU int32
	var c, X, B, Y float64
	_, _ = aH, aN
	Z = m.G0
	h = Z - 16
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	C = l0 + aa
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	p = l0 + ab
	D = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	switch D + -7 {
	case 0:
		k = p
		goto h
	default:
		H = p
		t = D
	case 3:
		goto m
	}
n:
	if t != 0 {
		I = H
		u = t
		goto o
	}
	m.StepsLeft = b - 1
	Fn3620(m, l0)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = int32(*(*uint8)(unsafe.Add(a, _consts[212])))
	I = 11252440
	u = ad
o:
	J = u & 255
	switch J + -6 {
	case 0:
		goto p
	default:
	case 2:
		goto q
	}
	if uint32(J) < 3 {
		goto r
	}
	N = 0
	m.StepsLeft = b - 1
	Fn5351(m, N, 8489875, N)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
b:
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	A = l0 + aP
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(A)+9)))
	if aQ == 0 {
		goto i
	}
	V = *(*int32)(unsafe.Add(a, uint32(A)))
	aR = *(*int32)(unsafe.Add(a, uint32(V)))
	W = aR + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = W
	if W != 0 {
		goto i
	}
	aS = *(*int32)(unsafe.Add(a, uint32(A)))
	m.StepsLeft = b - 1
	Fn5094(m, aS)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
i:
	aU = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = h + 16
	m.StepsLeft = b
	return aU + 28
h:
	i = *(*int32)(unsafe.Add(a, uint32(k)))
	ak = *(*int32)(unsafe.Add(a, uint32(i)))
	if 2 <= uint32(ak) {
		goto s
	}
	d = i
j:
	e = C
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	switch ap + -1 {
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
	Fn4136(m, e)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	goto b
m:
	E = *(*int32)(unsafe.Add(a, uint32(p)))
	F = E + 8
	G = int32(*(*uint8)(unsafe.Add(a, uint32(E)+16)))
	if G == 7 {
		k = F
		goto h
	}
	H = F
	t = G
	goto n
a:
	m.StepsLeft = b
	return 0
p:
	L = 0
	m.StepsLeft = b - 1
	Fn5351(m, L, 8414674, L)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto b
q:
	K = *(*int32)(unsafe.Add(a, uint32(I)))
	ae = *(*int32)(unsafe.Add(a, uint32(K)+20))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+52))
	m.StepsLeft = b - 1
	m.T0[af].(func(*base.Module, int32, int32))(m, K, C)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto b
r:
	if u&255 != 2 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn3607(m)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto b
s:
	m.StepsLeft = b - 1
	O = Fn5221(m, i)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(k))) = O
	am = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if am&64 != 0 {
		d = O
		goto j
	}
	an = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = an + -1
	ao = *(*int32)(unsafe.Add(a, uint32(k)))
	d = ao
	goto j
f:
	m.StepsLeft = b - 1
	aN = Fn5250(m, d, z)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = o
	z = o
	goto f
A:
	m.StepsLeft = b - 1
	Fn3616(m, e)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(e)))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+8))
	o = aL
	goto e
w:
	o = 1
	goto e
v:
	o = 0
	goto e
d:
	m.StepsLeft = b - 1
	aH = Fn5247(m, d, n)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	goto b
u:
	aG = *(*int32)(unsafe.Add(a, _consts[60]))
	n = aG
	goto d
y:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if ax&64 != 0 {
		goto C
	}
	ay = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = ay + 1
C:
	c = *(*float64)(unsafe.Add(a, uint32(e)))
	if base.I64_reinterpret_f64(c)&9223372036854775807 < 9218868437227405312 {
		goto D
	}
	m.StepsLeft = b - 1
	Fn5104(m, c)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	l = 0
k:
	if base.F64_lt(c, float64(-2.147483648e+09)) != 0 {
		goto g
	}
	if base.F64_gt(c, float64(2.147483647e+09)) != 0 {
		goto g
	}
	if base.F64_eq(c, base.F64_convert_i32_s(l)) != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn5105(m, c)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = l
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if aC&64 != 0 {
		goto l
	}
	aD = *(*int32)(unsafe.Add(a, uint32(d)))
	U = aD + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = U
	if U != 0 {
		goto l
	}
	m.StepsLeft = b - 1
	Fn5253(m, d)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto b
B:
	aw = *(*int32)(unsafe.Add(a, uint32(e)))
	e = aw + 8
	goto t
x:
	av = *(*int32)(unsafe.Add(a, uint32(e)))
	o = av
	goto e
z:
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	v = int32(*(*int8)(unsafe.Add(a, uint32(f)+16)))
	if 57 < v {
		n = f
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if 47 < v {
		goto E
	}
	if v != 45 {
		n = f
		goto d
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(f)+17)))
	if uint32((aq+-58)&255) < 246 {
		n = f
		goto d
	}
E:
	q = f + 16
	P = h + 12
	r = 0
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	x = base.B2i32(ar == 45)
	y = int32(*(*int8)(unsafe.Add(a, uint32(q+x))))
	if uint32(w) < 2 {
		goto F
	}
	if y == 48 {
		g = r
		goto c
	}
F:
	Q = w - x
	if 10 < Q {
		g = r
		goto c
	}
	if y < 51 {
		goto G
	}
	if Q == 10 {
		g = r
		goto c
	}
G:
	s = x + 1
	j = y + -48
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = j
	if w != s {
		goto I
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if as != 45 {
		goto J
	}
	R = 0
	if j+-1 < R {
		g = R
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = 0 - j
K:
	g = 1
c:
	if g == 0 {
		n = f
		goto d
	}
	au = *(*int32)(unsafe.Add(a, uint32(h)+12))
	z = au
	goto f
I:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(q+s))))
	T = (at + -48) & 255
	if 9 < uint32(T) {
		g = r
		goto c
	}
	s = s + 1
	j = j*10 + T
	goto H
J:
	S = 0
	if j < S {
		g = S
		goto c
	}
	goto K
D:
	if base.F64_gt(c, float64(2.147483647e+09)) != 0 {
		goto L
	}
	if base.F64_lt(c, float64(-2.147483648e+09)) == 0 {
		goto M
	}
L:
	m.StepsLeft = b - 1
	Fn5104(m, c)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	X = float64(4.294967296e+09)
	B = base.F64_copysign(base.F64_sub(c, base.F64_mul(base.F64_trunc(base.F64_mul(c, float64(2.3283064365386963e-10))), X)), c)
	if base.F64_lt(B, float64(0)) != 0 {
		goto N
	}
	Y = B
O:
	l = base.I32_trunc_sat_f64_u(Y)
	goto k
M:
	l = base.I32_trunc_sat_f64_s(c)
	goto k
N:
	Y = base.F64_add(base.F64_ceil(B), X)
	goto O
l:
	aF = *(*int32)(unsafe.Add(a, _consts[58]))
	if aF == 0 {
		z = l
		goto f
	}
	goto b
	goto b
}
func Fn4141(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var W, h, X, t, Y, p, C, D, E, F, G, H, Z, u, aa, ab int32
	var I, v, J, ac, ad, ae, K, af, L, ag, ah, l, i, ai, N, aj int32
	var ak, al, am, d, e, an, f, w, x, ao, q, O, r, ap, y, z int32
	var P, s, j, aq, Q, R, ar, S, g, as, at, au, av, aw, ax, ay int32
	var n, az, aA, aB, T, aC, aD, aE, aF, aG, aH, aI, aJ, k, aK, aL int32
	var aM, o, A, aN, aO, aP int32
	var c, U, B, V float64
	_, _ = aK, aN
	W = m.G0
	h = W - 16
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	X = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	t = l0 + X
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	p = l0 + Y
	C = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	switch C + -7 {
	case 0:
		l = p
		goto h
	default:
		G = p
		H = C
	case 3:
		goto l
	}
m:
	if H != 0 {
		u = G
		goto n
	}
	m.StepsLeft = b - 1
	Fn3620(m, l0)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	u = 11252440
n:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(t)+8)))
	if aa != 0 {
		I = t
		goto o
	}
	m.StepsLeft = b - 1
	Fn3619(m, l0)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	I = 11252440
o:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(u)+8)))
	switch v + -6 {
	case 0:
		goto p
	default:
	case 2:
		goto q
	}
	if uint32(v) < 3 {
		goto r
	}
	L = 0
	m.StepsLeft = b - 1
	Fn5351(m, L, 8489875, L)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
b:
	aP = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = h + 16
	m.StepsLeft = b
	return aP + 28
h:
	i = *(*int32)(unsafe.Add(a, uint32(l)))
	ai = *(*int32)(unsafe.Add(a, uint32(i)))
	if 2 <= uint32(ai) {
		goto s
	}
	d = i
i:
	e = t
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	switch an {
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
	case 6:
		goto A
	default:
	case 9:
		goto B
	case 10:
		goto C
	}
	m.StepsLeft = b - 1
	Fn4136(m, e)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	goto b
l:
	D = *(*int32)(unsafe.Add(a, uint32(p)))
	E = D + 8
	F = int32(*(*uint8)(unsafe.Add(a, uint32(D)+16)))
	if F == 7 {
		l = E
		goto h
	}
	G = E
	H = F
	goto m
a:
	m.StepsLeft = b
	return 0
p:
	K = 0
	m.StepsLeft = b - 1
	Fn5351(m, K, 8414674, K)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto b
q:
	J = *(*int32)(unsafe.Add(a, uint32(u)))
	ac = *(*int32)(unsafe.Add(a, uint32(J)+20))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+52))
	m.StepsLeft = b - 1
	m.T0[ad].(func(*base.Module, int32, int32))(m, J, I)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto b
r:
	if v != 2 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn3607(m)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto b
s:
	m.StepsLeft = b - 1
	N = Fn5221(m, i)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l))) = N
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if ak&64 != 0 {
		d = N
		goto i
	}
	al = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = al + -1
	am = *(*int32)(unsafe.Add(a, uint32(l)))
	d = am
	goto i
f:
	m.StepsLeft = b - 1
	aN = Fn5250(m, d, A)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = o
	A = o
	goto f
c:
	m.StepsLeft = b - 1
	aK = Fn5247(m, d, k)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	goto b
u:
	m.StepsLeft = b - 1
	Fn3619(m, l0)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, _consts[60]))
	k = aJ
	goto c
B:
	m.StepsLeft = b - 1
	Fn3616(m, e)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(e)))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+8))
	o = aH
	goto e
x:
	o = 1
	goto e
w:
	o = 0
	goto e
v:
	aE = *(*int32)(unsafe.Add(a, _consts[60]))
	k = aE
	goto c
z:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if av&64 != 0 {
		goto D
	}
	aw = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = aw + 1
D:
	c = *(*float64)(unsafe.Add(a, uint32(e)))
	if base.I64_reinterpret_f64(c)&9223372036854775807 < 9218868437227405312 {
		goto E
	}
	m.StepsLeft = b - 1
	Fn5104(m, c)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	n = 0
j:
	if base.F64_lt(c, float64(-2.147483648e+09)) != 0 {
		goto g
	}
	if base.F64_gt(c, float64(2.147483647e+09)) != 0 {
		goto g
	}
	if base.F64_eq(c, base.F64_convert_i32_s(n)) != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn5105(m, c)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = n
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if aA&64 != 0 {
		goto k
	}
	aB = *(*int32)(unsafe.Add(a, uint32(d)))
	T = aB + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = T
	if T != 0 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn5253(m, d)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto b
C:
	au = *(*int32)(unsafe.Add(a, uint32(e)))
	e = au + 8
	goto t
y:
	at = *(*int32)(unsafe.Add(a, uint32(e)))
	o = at
	goto e
A:
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	w = int32(*(*int8)(unsafe.Add(a, uint32(f)+16)))
	if 57 < w {
		k = f
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if 47 < w {
		goto F
	}
	if w != 45 {
		k = f
		goto c
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(f)+17)))
	if uint32((ao+-58)&255) < 246 {
		k = f
		goto c
	}
F:
	q = f + 16
	O = h + 12
	r = 0
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	y = base.B2i32(ap == 45)
	z = int32(*(*int8)(unsafe.Add(a, uint32(q+y))))
	if uint32(x) < 2 {
		goto G
	}
	if z == 48 {
		g = r
		goto d
	}
G:
	P = x - y
	if 10 < P {
		g = r
		goto d
	}
	if z < 51 {
		goto H
	}
	if P == 10 {
		g = r
		goto d
	}
H:
	s = y + 1
	j = z + -48
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = j
	if x != s {
		goto J
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if aq != 45 {
		goto K
	}
	Q = 0
	if j+-1 < Q {
		g = Q
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = 0 - j
L:
	g = 1
d:
	if g == 0 {
		k = f
		goto c
	}
	as = *(*int32)(unsafe.Add(a, uint32(h)+12))
	A = as
	goto f
J:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(q+s))))
	S = (ar + -48) & 255
	if 9 < uint32(S) {
		g = r
		goto d
	}
	s = s + 1
	j = j*10 + S
	goto I
K:
	R = 0
	if j < R {
		g = R
		goto d
	}
	goto L
E:
	if base.F64_gt(c, float64(2.147483647e+09)) != 0 {
		goto M
	}
	if base.F64_lt(c, float64(-2.147483648e+09)) == 0 {
		goto N
	}
M:
	m.StepsLeft = b - 1
	Fn5104(m, c)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	U = float64(4.294967296e+09)
	B = base.F64_copysign(base.F64_sub(c, base.F64_mul(base.F64_trunc(base.F64_mul(c, float64(2.3283064365386963e-10))), U)), c)
	if base.F64_lt(B, float64(0)) != 0 {
		goto O
	}
	V = B
P:
	n = base.I32_trunc_sat_f64_u(V)
	goto j
N:
	n = base.I32_trunc_sat_f64_s(c)
	goto j
O:
	V = base.F64_add(base.F64_ceil(B), U)
	goto P
k:
	aD = *(*int32)(unsafe.Add(a, _consts[58]))
	if aD == 0 {
		A = n
		goto f
	}
	goto b
	goto b
}
func Fn4199(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ah, q, J, K, ai, l, L, aj, c, r, ak, s, N, al, O, d int32
	var am, f, an, t, g, ao, e, P, Q, ap, u, aq, ar, as, at, au int32
	var v, av, w, aw, R, ax, ay, az, aA, S, aB, h, T, aC, aD, U int32
	var V, aE, x, j, y, aF, W, X, z, Y, n, o, aG, Z, aH, aI int32
	var aa, A, ab, B, C, ac, aJ, aK, D, aL, aM, aN, i, aO, aP, p int32
	var aQ, aR, aS, aT, aU, E, ad, F, aV, aW, aX, aY, ae, aZ, G, a0 int32
	var af, a1, k, a2, H, I, a3, ag, a4, a5, a6 int32
	var a7 int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	q = l0 + ah
	J = int32(*(*uint8)(unsafe.Add(a, uint32(q)+8)))
	if J != 12 {
		l = q
		L = J
		goto m
	}
	K = *(*int32)(unsafe.Add(a, uint32(q)))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(K)+8)))
	l = K
	L = ai
m:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	c = l0 + aj
	r = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	switch L&255 + -8 {
	case 0:
		O = l
		goto e
	default:
	case 2:
		goto n
	}
o:
	m.StepsLeft = b - 1
	Fn3875(m, l, s, l1, l0)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 15
a:
	aY = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ae = l0 + aY
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+9)))
	if aZ == 0 {
		goto f
	}
	G = *(*int32)(unsafe.Add(a, uint32(ae)))
	a0 = *(*int32)(unsafe.Add(a, uint32(G)))
	af = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = af
	if af != 0 {
		goto f
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	k = l0 + a1
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if a2 != 12 {
		goto g
	}
	H = *(*int32)(unsafe.Add(a, uint32(k)))
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	a3 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(H)+8))
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = a3
	*(*int32)(unsafe.Add(a, uint32(k))) = I
	if ag&65280 == 0 {
		goto g
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(I))) = a4 + 1
g:
	m.StepsLeft = b - 1
	Fn5094(m, G)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto b
	}
f:
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return a6 + 28
e:
	d = *(*int32)(unsafe.Add(a, uint32(O)))
	am = *(*int32)(unsafe.Add(a, uint32(d)+16))
	f = ak + r&-4
	an = *(*int32)(unsafe.Add(a, uint32(f)))
	if am != an {
		goto p
	}
	t = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if t < 16 {
		goto q
	}
	g = d + t
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if ao == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 12
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	e = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if e == 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if P&7296 == 0 {
		goto h
	}
	if P&128 != 0 {
		goto r
	}
	Q = *(*int32)(unsafe.Add(a, _consts[213]))
	if Q != 0 {
		u = Q
		goto s
	}
	m.StepsLeft = b - 1
	ap = Fn4812(m)
	a = m.M
	b = m.StepsLeft
	u = ap
s:
	aq = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if aq != u {
		goto t
	}
	v = 1
i:
	if v != 0 {
		goto h
	}
r:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if av != 8 {
		goto u
	}
	w = *(*int32)(unsafe.Add(a, uint32(g)))
	aw = *(*int32)(unsafe.Add(a, uint32(g)+4))
	R = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aw
	*(*int32)(unsafe.Add(a, uint32(c))) = w
	if R&65280 == 0 {
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = ax + 1
	goto a
n:
	N = *(*int32)(unsafe.Add(a, uint32(l)))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(N)+16)))
	if al != 8 {
		goto o
	}
	O = N + 8
	goto e
c:
	ac = *(*int32)(unsafe.Add(a, uint32(s)))
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+36))
	m.StepsLeft = b - 1
	D = m.T0[aK].(func(*base.Module, int32, int32, int32, int32) int32)(m, d, ac, 1, f)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto b
	}
	if D != 0 {
		goto v
	}
	aM = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+20))
	m.StepsLeft = b - 1
	i = m.T0[aN].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, d, ac, 1, f, c)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto b
	}
	if i != c {
		goto w
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if aP != 10 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(i)))
	aQ = *(*int32)(unsafe.Add(a, uint32(p)))
	if aQ != 1 {
		goto a
	}
	a7 = *(*int64)(unsafe.Add(a, uint32(p)+8))
	aR = *(*int32)(unsafe.Add(a, uint32(p)+16))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = aR
	*(*int64)(unsafe.Add(a, uint32(i))) = a7
	m.StepsLeft = b - 1
	Fn5410(m, p)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto b
	}
	goto a
p:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 0
	goto c
q:
	if 0 < t {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if h == 0 {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(h)))
	if uint32(T) < 2 {
		x = h
		goto x
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if aC&64 != 0 {
		U = h
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = T + -1
	aD = *(*int32)(unsafe.Add(a, uint32(d)+24))
	U = aD
y:
	m.StepsLeft = b - 1
	V = Fn5221(m, U)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = V
	x = V
x:
	j = *(*int32)(unsafe.Add(a, uint32(s)))
	y = *(*int32)(unsafe.Add(a, uint32(x)+16))
	aF = *(*int32)(unsafe.Add(a, uint32(x)+12))
	W = *(*int32)(unsafe.Add(a, uint32(j)+8))
	X = *(*int32)(unsafe.Add(a, uint32(y+(aF|W)<<2)))
	if X == -1 {
		goto j
	}
	z = y + X
	Y = *(*int32)(unsafe.Add(a, uint32(z)+20))
	if Y == j {
		B = z
		goto k
	}
	n = z
	o = Y
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aG = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if aG != W {
		goto d
	}
	if o == 0 {
		goto d
	}
	Z = *(*int32)(unsafe.Add(a, uint32(o)+12))
	aH = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if Z != aH {
		goto d
	}
	m.StepsLeft = b - 1
	aI = Fn7207(m, o+16, j+16, Z)
	a = m.M
	b = m.StepsLeft
	if aI == 0 {
		B = n
		goto k
	}
d:
	aa = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if aa == -1 {
		goto j
	}
	A = y + aa
	ab = *(*int32)(unsafe.Add(a, uint32(A)+20))
	if ab != j {
		n = A
		o = ab
		goto z
	}
	B = A
k:
	C = B
A:
	if C == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 12
	*(*int32)(unsafe.Add(a, uint32(c))) = C
	goto a
h:
	S = r & 3
	if S == 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn3626(m, c, g, e, S)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto b
	}
	goto a
t:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(e)+5)))
	if ar&8 == 0 {
		v = 0
		goto i
	}
	as = *(*int32)(unsafe.Add(a, uint32(e)+32))
	at = *(*int32)(unsafe.Add(a, uint32(as)+20))
	m.StepsLeft = b - 1
	au = Fn3122(m, at, u)
	a = m.M
	b = m.StepsLeft
	v = au
	goto i
u:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if ay&128 == 0 {
		goto B
	}
	m.StepsLeft = b - 1
	Fn3586(m, e)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto b
	}
C:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 15
	goto a
B:
	m.StepsLeft = b - 1
	Fn3589(m, e, 8392362)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA == 0 {
		goto C
	}
b:
	m.StepsLeft = b
	return 0
j:
	C = 0
	goto A
l:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 12
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	ad = r & 3
	if ad == 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if F == 0 {
		goto a
	}
	aV = *(*int32)(unsafe.Add(a, uint32(F)+28))
	if aV&33554431 == 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn3626(m, c, E, F, ad)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto b
	}
	goto a
v:
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(D)+8)))
	if aU != 15 {
		E = D
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 15
	goto a
w:
	aT = *(*int32)(unsafe.Add(a, _consts[58]))
	if aT == 0 {
		E = i
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 15
	goto a
}
func Fn4359(m *base.Module, l0 int32, l1 int32) int32 {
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
	switch ad + -6 {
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
	Fn5351(m, w, 8472805, w)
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
	y = ai + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = y
	if y != 0 {
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, uint32(k)))
	m.StepsLeft = b - 1
	Fn5094(m, aj)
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
	if c != 0 {
		goto l
	}
	aC = *(*int32)(unsafe.Add(a, _consts[58]))
	if aC != 0 {
		goto m
	}
	aD = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aE = *(*int32)(unsafe.Add(a, uint32(f)))
	m.StepsLeft = b - 1
	Fn3612(m, aD, aE)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
m:
	aG = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	o = l0 + aG
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(o)+9)))
	if aH == 0 {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(o)))
	aI = *(*int32)(unsafe.Add(a, uint32(N)))
	O = aI + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = O
	if O != 0 {
		goto b
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(o)))
	m.StepsLeft = b - 1
	Fn5094(m, aJ)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	goto b
e:
	if E != 0 {
		H = D
		goto f
	}
	m.StepsLeft = b - 1
	Fn3620(m, l0)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = *(*int32)(unsafe.Add(a, _consts[58]))
	if am == 0 {
		H = 11252440
		goto f
	}
	an = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	l = l0 + an
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l)+9)))
	if ao == 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(l)))
	ap = *(*int32)(unsafe.Add(a, uint32(F)))
	G = ap + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = G
	if G != 0 {
		goto b
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l)))
	m.StepsLeft = b - 1
	Fn5094(m, aq)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto b
n:
	z = *(*int32)(unsafe.Add(a, uint32(g)))
	A = 8
	B = z + A
	C = int32(*(*uint8)(unsafe.Add(a, uint32(z)+16)))
	if C == A {
		K = B
		goto d
	}
	D = B
	E = C
	goto e
c:
	g = l0 + ab
	v = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	switch v + -8 {
	case 0:
		K = g
		goto d
	default:
		D = g
		E = v
		goto e
	case 2:
		goto n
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
f:
	m.StepsLeft = b - 1
	Fn4349(m, H, f)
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
	J = av + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = J
	if J != 0 {
		goto b
	}
	aw = *(*int32)(unsafe.Add(a, uint32(n)))
	m.StepsLeft = b - 1
	Fn5094(m, aw)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto b
l:
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if aL != 2 {
		goto g
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if p&1 == 0 {
		P = p
		goto o
	}
	aM = *(*int32)(unsafe.Add(a, _consts[207]))
	aN = *(*int32)(unsafe.Add(a, uint32(aM+p)))
	P = aN
o:
	if P != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn3646(m, c)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
g:
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	q = l0 + aP
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(q)+9)))
	if aQ == 0 {
		goto h
	}
	Q = *(*int32)(unsafe.Add(a, uint32(q)))
	aR = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = aR + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = R
	if R != 0 {
		goto h
	}
	aS = *(*int32)(unsafe.Add(a, uint32(q)))
	m.StepsLeft = b - 1
	Fn5094(m, aS)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
h:
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if aU&16 == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = L
	T = L
	r = 0
q:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aX = *(*int32)(unsafe.Add(a, uint32(c)+44))
	U = i + aX + 3
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if aY == 1 {
		X = U
		goto r
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+56))
	V = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(V) < uint32(i) {
		goto s
	}
	W = i
t:
	X = aZ + U - W
r:
	s = X << 4
	a0 = *(*int32)(unsafe.Add(a, _consts[209]))
	t = *(*int32)(unsafe.Add(a, _consts[210]))
	if uint32(s) <= uint32(a0-t) {
		goto u
	}
	m.StepsLeft = b - 1
	a1 = Fn3574(m, s)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	e = a1
	Y = r | 262144
v:
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = Y
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = T
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = c
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = a3
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
	Z = l1 + 28
	goto k
p:
	S = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aV = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(S))) = aV + 1
	aW = *(*int32)(unsafe.Add(a, uint32(d)+12))
	T = aW
	r = 2097928
	goto q
s:
	W = V
	goto t
u:
	*(*int32)(unsafe.Add(a, _consts[210])) = t + s
	e = t
	Y = r
	goto v
}
func Fn4384(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var at, n, au, w, av, p, aw, N, O, ax, x, ay, az, aA, aB, aC int32
	var P, f, k, aD, c, y, z, aE, q, Q, r, aF, A, B, R, s int32
	var l, aG, S, T, aH, U, h, aI, V, o, aJ, aK, aL, W, aM, X int32
	var aN, Y, Z, t, aO, aP, C, aQ, aR, aS, aT, aa, aU, aV, D, E int32
	var aW, ab, F, ac, u, v, aX, ad, aY, aZ, ae, G, af, H, ag, i int32
	var ah, a0, I, ai, a1, a2, d, a3, a4, a5, aj, ak, J, a6, a7, a8 int32
	var a9, ba, bb, bc, bd, be, bf, bg, g, e, bh, K, bi, al, bj, am int32
	var bk, bl, bm, bn, an, bo, ao, ap, bp, aq, bq, ar, br, bs, j int32
	var L, bt, as float64
	_ = aU
	at = m.G0
	n = at - 16
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	au = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	w = l0 + au
	av = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	p = l0 + av
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	switch aw + -7 {
	case 0:
		P = p
		goto j
	default:
		x = p
	case 3:
		goto r
	}
s:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if ay&1 != 0 {
		goto t
	}
	m.StepsLeft = b - 1
	az = Fn4378(m, x, w, l0)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto c
	}
	e = az
a:
	bh = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = l0 + bh
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(K)+9)))
	if bi == 0 {
		goto k
	}
	al = *(*int32)(unsafe.Add(a, uint32(K)))
	bj = *(*int32)(unsafe.Add(a, uint32(al)))
	am = bj + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = am
	if am != 0 {
		goto k
	}
	bk = *(*int32)(unsafe.Add(a, uint32(K)))
	m.StepsLeft = b - 1
	Fn5094(m, bk)
	a = m.M
	b = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto c
	}
k:
	bm = *(*int32)(unsafe.Add(a, _consts[58]))
	if bm == 0 {
		goto u
	}
	bn = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = bn
d:
	m.G0 = n + 16
	m.StepsLeft = b
	return j
j:
	f = *(*int32)(unsafe.Add(a, uint32(P)))
	k = w
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	switch aD + -4 {
	case 0:
		goto w
	default:
	case 2:
		goto x
	case 6:
		goto y
	}
	m.StepsLeft = b - 1
	aR = Fn4377(m, f, k, l0)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto c
	}
	aT = *(*int32)(unsafe.Add(a, _consts[58]))
	if aT == 0 {
		i = aR
		goto h
	}
	e = 0
	goto a
r:
	N = *(*int32)(unsafe.Add(a, uint32(p)))
	O = N + 8
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(N)+16)))
	if ax == 7 {
		P = O
		goto j
	}
	x = O
	goto s
t:
	m.StepsLeft = b - 1
	aB = Fn4379(m, x, w, l0)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC == 0 {
		e = aB
		goto a
	}
c:
	m.StepsLeft = b
	return 0
h:
	ah = 1
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if a0&ah != 0 {
		goto z
	}
	I = 0
	if i == I {
		e = I
		goto a
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if uint32(ai) < 2 {
		e = I
		goto a
	}
	if ai != 10 {
		e = 1
		goto a
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(i)))
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(a1)+16)))
	e = base.B2i32(a2 != 1)
	goto a
g:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aa != 0 {
		D = aa
		goto A
	}
	m.StepsLeft = b - 1
	aU = Fn5285(m, c)
	a = m.M
	b = m.StepsLeft
	aV = *(*int32)(unsafe.Add(a, uint32(c)+8))
	D = aV
A:
	E = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aW = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(E+(aW|D)<<2)))
	if ab == -1 {
		goto l
	}
	F = E + ab
	ac = *(*int32)(unsafe.Add(a, uint32(F)+20))
	if ac == c {
		H = F
		goto m
	}
	u = F
	v = ac
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aX = *(*int32)(unsafe.Add(a, uint32(u)+16))
	if aX != D {
		goto i
	}
	if v == 0 {
		goto i
	}
	ad = *(*int32)(unsafe.Add(a, uint32(v)+12))
	aY = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if ad != aY {
		goto i
	}
	m.StepsLeft = b - 1
	aZ = Fn7207(m, v+16, c+16, ad)
	a = m.M
	b = m.StepsLeft
	if aZ == 0 {
		H = u
		goto m
	}
i:
	ae = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if ae == -1 {
		goto l
	}
	G = E + ae
	af = *(*int32)(unsafe.Add(a, uint32(G)+20))
	if af != c {
		u = G
		v = af
		goto B
	}
	H = G
m:
	ag = H
C:
	i = ag
	goto h
y:
	aQ = *(*int32)(unsafe.Add(a, uint32(k)))
	k = aQ + 8
	goto v
n:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if aJ&4 == 0 {
		goto D
	}
	aK = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if uint32(aK) <= uint32(o) {
		goto o
	}
	aL = *(*int32)(unsafe.Add(a, uint32(f)+16))
	W = aL + o<<4
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(W)+8)))
	if aM != 0 {
		C = W
		goto p
	}
o:
	C = 0
p:
	i = C
	goto h
w:
	V = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = V
	o = V
	goto n
x:
	c = *(*int32)(unsafe.Add(a, uint32(k)))
	y = int32(*(*int8)(unsafe.Add(a, uint32(c)+16)))
	if 57 < y {
		goto g
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if 47 < y {
		goto E
	}
	if y != 45 {
		goto g
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(c)+17)))
	if uint32((aE+-58)&255) < 246 {
		goto g
	}
E:
	q = c + 16
	Q = n + 12
	r = 0
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	A = base.B2i32(aF == 45)
	B = int32(*(*int8)(unsafe.Add(a, uint32(q+A))))
	if uint32(z) < 2 {
		goto F
	}
	if B == 48 {
		h = r
		goto e
	}
F:
	R = z - A
	if 10 < R {
		h = r
		goto e
	}
	if B < 51 {
		goto G
	}
	if R == 10 {
		h = r
		goto e
	}
G:
	s = A + 1
	l = B + -48
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = l
	if z != s {
		goto I
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if aG != 45 {
		goto J
	}
	S = 0
	if l+-1 < S {
		h = S
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = 0 - l
K:
	h = 1
e:
	if h == 0 {
		goto g
	}
	aI = *(*int32)(unsafe.Add(a, uint32(n)+12))
	o = aI
	goto n
I:
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(q+s))))
	U = (aH + -48) & 255
	if 9 < uint32(U) {
		h = r
		goto e
	}
	s = s + 1
	l = l*10 + U
	goto H
J:
	T = 0
	if l < T {
		h = T
		goto e
	}
	goto K
D:
	X = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aN = *(*int32)(unsafe.Add(a, uint32(f)+12))
	Y = X + (aN|o)<<2
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	if Z == -1 {
		goto o
	}
	t = X + Z
	aO = *(*int32)(unsafe.Add(a, uint32(t)+16))
	if aO != o {
		goto M
	}
	aP = *(*int32)(unsafe.Add(a, uint32(t)+20))
	if aP == 0 {
		C = t
		goto p
	}
M:
	Y = t + 12
	goto L
l:
	ag = 0
	goto C
z:
	if i == 0 {
		e = ah
		goto a
	}
	d = i
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch a3 + -3 {
	case 0:
		goto f
	case 1:
		goto O
	case 2:
		goto P
	case 3:
		goto Q
	case 4:
		goto R
	case 5:
		goto S
	case 6:
		goto T
	case 7:
		goto U
	default:
	}
V:
	g = 0
b:
	e = g ^ 1
	goto a
f:
	g = 1
	goto b
U:
	bg = *(*int32)(unsafe.Add(a, uint32(d)))
	d = bg + 8
	goto N
T:
	be = *(*int32)(unsafe.Add(a, uint32(d)))
	bf = *(*int32)(unsafe.Add(a, uint32(be)+8))
	g = base.B2i32(bf != 0)
	goto b
S:
	a9 = *(*int32)(unsafe.Add(a, uint32(d)))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+20))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+72))
	if bb == 50 {
		goto f
	}
	m.StepsLeft = b - 1
	bc = Fn5141(m, d)
	a = m.M
	b = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto c
	}
	g = bc
	goto b
R:
	a7 = *(*int32)(unsafe.Add(a, uint32(d)))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)+24))
	g = base.B2i32(a8 != 0)
	goto b
Q:
	aj = *(*int32)(unsafe.Add(a, uint32(d)))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	if 1 < uint32(ak) {
		goto f
	}
	J = 0
	if ak == J {
		g = J
		goto b
	}
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+16)))
	if a6 == 48 {
		g = J
		goto b
	}
	goto f
P:
	L = *(*float64)(unsafe.Add(a, uint32(d)))
	if base.F64_eq(L, L) != 0 {
		as = L
		goto W
	}
	m.StepsLeft = b - 1
	Fn5112(m, 18)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto c
	}
	bt = *(*float64)(unsafe.Add(a, uint32(d)))
	as = bt
W:
	if base.F64_ne(as, float64(0)) != 0 {
		goto f
	}
	goto V
O:
	a4 = *(*int32)(unsafe.Add(a, uint32(d)))
	g = base.B2i32(a4 != 0)
	goto b
u:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if an == 18 {
		goto X
	}
	if an == 34 {
		goto Y
	}
	bo = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if e != 0 {
		goto Z
	}
	ao = 2
aa:
	*(*int32)(unsafe.Add(a, uint32(l0+bo)+8)) = ao
	j = l1 + 28
	goto d
q:
	m.StepsLeft = b - 1
	br = Fn3659(m, l0, ar)
	a = m.M
	b = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto c
	}
	j = br
	goto d
Y:
	if e != 0 {
		goto ab
	}
	j = l1 + 56
	goto d
X:
	if e == 0 {
		goto ac
	}
	j = l1 + 56
	goto d
Z:
	ao = 3
	goto aa
ac:
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	bp = int32(*(*uint8)(unsafe.Add(a, _consts[214])))
	if bp != 1 {
		j = ap
		goto d
	}
	ar = ap
	goto q
ab:
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	bq = int32(*(*uint8)(unsafe.Add(a, _consts[214])))
	if bq != 1 {
		j = aq
		goto d
	}
	ar = aq
	goto q
}
func Fn4417(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Q, aF, z, R, S, aG, c, A, T, U, aH, V, h, B, aI, n int32
	var i, aJ, W, aK, aL, C, aM, X, aN, Y, d, l, D, aO, Z, E int32
	var aa, aP, j, aQ, aR, aS, aT, aU, aV, o, aW, ab, aX, aY, ac, ad int32
	var aZ, ae, a0, e, a1, p, a2, af, ag, F, G, ah, ai, a3, a4, aj int32
	var q, ak, r, al, s, a5, am, a6, a7, an, ao, a8, ap, a9, f, ba int32
	var t, bb, aq, ar, H, I, as, at, bc, bd, au, u, av, v, aw, J int32
	var ax, be, bf, bg, bh, k, K, bi, bj, L, bk, bl, bm, N, g, bn int32
	var w, bo, ay, az, O, P, aA, aB, bp, bq, aC, x, aD, y, aE, br int32
	var bs, bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bD int32
	var bE int64
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	z = l0 + aF
	R = int32(*(*uint8)(unsafe.Add(a, uint32(z)+8)))
	if R != 12 {
		c = z
		A = R
		goto o
	}
	S = *(*int32)(unsafe.Add(a, uint32(z)))
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(S)+8)))
	c = S
	A = aG
o:
	T = *(*int32)(unsafe.Add(a, uint32(Q)+28))
	if A&255 != 10 {
		V = A
		h = c
		goto p
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(U)+16)))
	V = aH
	h = U + 8
p:
	B = T + -8
	aI = *(*int32)(unsafe.Add(a, uint32(B)))
	if int32(uint32(aI)>>(uint(V&255)%32))&1 != 0 {
		m.StepsLeft = b
		return l1 + 28
	}
	n = 0
	if c == h {
		Y = n
		goto q
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+5)))
	if aJ&16 == 0 {
		goto r
	}
	Y = i
q:
	d = h
	l = Y
h:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	D = *(*int32)(unsafe.Add(a, uint32(B)))
	if D&29360128 == 0 {
		goto c
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if aO != 8 {
		goto c
	}
	Z = T + -12
	if D&4194304 == 0 {
		goto s
	}
	E = *(*int32)(unsafe.Add(a, uint32(Z)))
	if D&524288 != 0 {
		goto t
	}
	aa = E + 4
	aP = *(*int32)(unsafe.Add(a, uint32(E)))
	j = aa
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(aa+aP<<3) <= uint32(j) {
		goto c
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(j+6))))
	if aQ&8 == 0 {
		goto v
	}
	aR = *(*int32)(unsafe.Add(a, uint32(j)))
	aS = *(*int32)(unsafe.Add(a, uint32(d)))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+16))
	m.StepsLeft = b - 1
	aU = Fn3592(m, aR, aT)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if aU == 0 {
		goto d
	}
b:
	m.StepsLeft = b
	return l1 + 28
r:
	W = *(*int32)(unsafe.Add(a, uint32(i)))
	if W != 1 {
		goto w
	}
	bE = *(*int64)(unsafe.Add(a, uint32(i)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aK
	*(*int64)(unsafe.Add(a, uint32(c))) = bE
	m.StepsLeft = b - 1
	Fn5410(m, i)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	d = c
	l = n
	goto h
w:
	*(*int32)(unsafe.Add(a, uint32(i))) = W + -1
	C = *(*int32)(unsafe.Add(a, uint32(h)))
	aM = *(*int32)(unsafe.Add(a, uint32(h)+4))
	X = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = X
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aM
	*(*int32)(unsafe.Add(a, uint32(c))) = C
	if X&65280 == 0 {
		d = c
		l = n
		goto h
	}
	aN = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(C))) = aN + 1
	d = c
	l = n
	goto h
a:
	m.StepsLeft = b
	return 0
i:
	bB = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	Fn3594(m, bB, d)
	a = m.M
	b = m.StepsLeft
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	bD = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return bD
t:
	bx = *(*int32)(unsafe.Add(a, uint32(d)))
	by = *(*int32)(unsafe.Add(a, uint32(bx)+16))
	m.StepsLeft = b - 1
	bz = Fn3592(m, E, by)
	a = m.M
	b = m.StepsLeft
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	if bz == 0 {
		goto i
	}
	goto b
c:
	J = *(*int32)(unsafe.Add(a, uint32(B)))
	if J&4096 == 0 {
		goto x
	}
	ax = 0
	m.StepsLeft = b - 1
	be = Fn3538(m, d, ax, ax)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	if be != 0 {
		goto b
	}
x:
	if J&32768 == 0 {
		goto j
	}
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if bg != 8 {
		goto j
	}
	bh = *(*int32)(unsafe.Add(a, _consts[52]))
	k = bh
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if k == 0 {
		goto m
	}
	K = *(*int32)(unsafe.Add(a, uint32(k)+16))
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(k)+24)))
	if bi != 8 {
		goto z
	}
	bj = *(*int32)(unsafe.Add(a, uint32(K)+16))
	N = bj
n:
	g = N
A:
	if g == 0 {
		goto j
	}
	bn = *(*int32)(unsafe.Add(a, uint32(d)))
	w = *(*int32)(unsafe.Add(a, uint32(bn)+16))
	if w == g {
		goto b
	}
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	if bo&1 == 0 {
		goto B
	}
	ay = *(*int32)(unsafe.Add(a, uint32(w)+268))
	if ay != 0 {
		goto C
	}
	aE = 0
D:
	if aE != 0 {
		goto b
	}
j:
	if l == 0 {
		goto E
	}
	br = *(*int32)(unsafe.Add(a, uint32(l)+24))
	if br != 0 {
		goto i
	}
E:
	bs = *(*int32)(unsafe.Add(a, _consts[52]))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)+12))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)+4))
	m.StepsLeft = b - 1
	bv = Fn3578(m, J, d, int32(uint32(bu)>>31), 0)
	a = m.M
	b = m.StepsLeft
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	if bv != 0 {
		goto b
	}
	goto i
s:
	s = *(*int32)(unsafe.Add(a, uint32(Z)))
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(s)+4)))
	if a5&32 == 0 {
		goto F
	}
	am = *(*int32)(unsafe.Add(a, uint32(s)))
	a6 = *(*int32)(unsafe.Add(a, _consts[215]))
	if uint32(a6) <= uint32(int32(uint32(am+-1)>>2)) {
		goto G
	}
	a7 = *(*int32)(unsafe.Add(a, _consts[207]))
	an = *(*int32)(unsafe.Add(a, uint32(a7+am)))
	if an != 0 {
		f = an
		goto k
	}
G:
	m.StepsLeft = b - 1
	ao = Fn4822(m, s, 0, 128)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	if ao != 0 {
		f = ao
		goto k
	}
	goto c
d:
	j = j + 8
	goto u
v:
	o = *(*int32)(unsafe.Add(a, uint32(j)))
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(o)+4)))
	if aW&32 == 0 {
		goto H
	}
	ab = *(*int32)(unsafe.Add(a, uint32(o)))
	aX = *(*int32)(unsafe.Add(a, _consts[215]))
	if uint32(aX) <= uint32(int32(uint32(ab+-1)>>2)) {
		goto I
	}
	aY = *(*int32)(unsafe.Add(a, _consts[207]))
	ac = *(*int32)(unsafe.Add(a, uint32(aY+ab)))
	if ac != 0 {
		e = ac
		goto l
	}
I:
	m.StepsLeft = b - 1
	ad = Fn4822(m, o, 0, 128)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	if ad != 0 {
		e = ad
		goto l
	}
	goto d
l:
	a1 = *(*int32)(unsafe.Add(a, uint32(d)))
	p = *(*int32)(unsafe.Add(a, uint32(a1)+16))
	if p == e {
		goto b
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if a2&1 == 0 {
		goto J
	}
	af = *(*int32)(unsafe.Add(a, uint32(p)+268))
	if af != 0 {
		goto K
	}
	al = 0
L:
	if al != 0 {
		goto b
	}
	goto d
H:
	m.StepsLeft = b - 1
	ae = Fn4831(m, o, 388)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	if ae == 0 {
		goto d
	}
	e = ae
	goto l
e:
	al = r
	goto L
J:
	aj = p
M:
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
		goto M
	}
	r = ak
	goto e
K:
	ag = af + 1
	F = 0
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G = ag + -1
	ah = 0
	ai = base.B2i32(G != ah)
	if G == ah {
		r = ai
		goto e
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(p)+284))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3+F)))
	if a4 != e {
		ag = G
		F = F + 4
		goto N
	}
	r = ai
	goto e
k:
	ba = *(*int32)(unsafe.Add(a, uint32(d)))
	t = *(*int32)(unsafe.Add(a, uint32(ba)+16))
	if t == f {
		goto b
	}
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	if bb&1 == 0 {
		goto O
	}
	aq = *(*int32)(unsafe.Add(a, uint32(t)+268))
	if aq != 0 {
		goto P
	}
	aw = 0
Q:
	if aw != 0 {
		goto b
	}
	goto c
F:
	m.StepsLeft = b - 1
	ap = Fn4831(m, s, 388)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	if ap == 0 {
		goto c
	}
	f = ap
	goto k
f:
	aw = v
	goto Q
O:
	au = t
R:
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
		goto R
	}
	v = av
	goto f
P:
	ar = aq + 1
	H = 0
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = ar + -1
	as = 0
	at = base.B2i32(I != as)
	if I == as {
		v = at
		goto f
	}
	bc = *(*int32)(unsafe.Add(a, uint32(t)+284))
	bd = *(*int32)(unsafe.Add(a, uint32(bc+H)))
	if bd != f {
		ar = I
		H = H + 4
		goto S
	}
	v = at
	goto f
m:
	g = 0
	goto A
z:
	if K != 0 {
		N = K
		goto n
	}
	L = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if L == 0 {
		goto T
	}
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if bk != 1 {
		goto m
	}
	bl = *(*int32)(unsafe.Add(a, uint32(L)+12))
	if bl != 0 {
		N = 0
		goto n
	}
T:
	bm = *(*int32)(unsafe.Add(a, uint32(k)+32))
	k = bm
	goto y
g:
	aE = y
	goto D
B:
	aC = w
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	aD = base.B2i32(x == g)
	if x == g {
		y = aD
		goto g
	}
	if x != 0 {
		aC = x
		goto U
	}
	y = aD
	goto g
C:
	az = ay + 1
	O = 0
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	P = az + -1
	aA = 0
	aB = base.B2i32(P != aA)
	if P == aA {
		y = aB
		goto g
	}
	bp = *(*int32)(unsafe.Add(a, uint32(w)+284))
	bq = *(*int32)(unsafe.Add(a, uint32(bp+O)))
	if bq != g {
		az = P
		O = O + 4
		goto V
	}
	y = aB
	goto g
}
func Fn4421(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var L, j, N, c, O, P, e, Q, f, t, R, o, S, T, U, p int32
	var V, W, X, k, Y, Z, aa, ab, ac, ad, ae, g, af, h, i, u int32
	var ag, ah, ai, v, aj, ak, al, am, l, an, ao, w, ap, aq, ar, as int32
	var x, at, au, av, aw, ax, ay, az, aA, aB, aC, q, aD, y, aE, z int32
	var aF, aG, aH, A, aI, B, C, aJ, D, E, F, aK, aL, aM, aN, G int32
	var n, aO, aP, H, aQ, aR, r, aS, I, aT, J, aU, aV, aW, K, aX int32
	var s, aY, aZ, a0, d int32
	var a1, a2 int64
	_ = ab
	L = m.G0
	j = L - 16
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + N
	O = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch O + -7 {
	case 0:
		goto k
	case 1:
		goto l
	default:
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if B != 10 {
		D = c
		E = B
		goto m
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(C)+16)))
	D = C + 8
	E = aJ
m:
	F = E & 255
	switch F {
	case 0:
		G = 8464064
		goto e
	default:
	case 2:
		goto n
	case 3:
		goto o
	case 8:
		goto p
	}
	m.StepsLeft = b - 1
	aN = Fn3416(m, F)
	a = m.M
	b = m.StepsLeft
	n = aN
d:
	*(*int32)(unsafe.Add(a, uint32(j))) = n
	m.StepsLeft = b - 1
	Fn5342(m, 2, 8457563, j)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	H = 0
	*(*int32)(unsafe.Add(a, uint32(l0+aP)+8)) = H
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aQ)+12)) = -1
	aR = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r = l0 + aR
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(r)+9)))
	if aS == H {
		goto f
	}
	I = *(*int32)(unsafe.Add(a, uint32(r)))
	aT = *(*int32)(unsafe.Add(a, uint32(I)))
	J = aT + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = J
	if J != 0 {
		goto f
	}
	aU = *(*int32)(unsafe.Add(a, uint32(r)))
	m.StepsLeft = b - 1
	Fn5094(m, aU)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
f:
	aW = *(*int32)(unsafe.Add(a, _consts[58]))
	if aW != 0 {
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aX = int32(*(*uint8)(unsafe.Add(a, _consts[214])))
	if aX != 1 {
		d = K
		goto b
	}
	s = K
g:
	m.StepsLeft = b - 1
	aY = Fn3659(m, l0, s)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	d = aY
b:
	m.G0 = j + 16
	m.StepsLeft = b
	return d
c:
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = a0
	goto b
l:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	Y = *(*int32)(unsafe.Add(a, uint32(k)+16))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+252))
	if Z != 0 {
		goto q
	}
	aa = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if uint32(aa) < 1073741824 {
		g = k
		goto r
	}
	m.StepsLeft = b - 1
	ab = Fn118(m, k)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, _consts[58]))
	if ad != 0 {
		goto s
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	g = ae
r:
	af = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	h = l0 + af
	a2 = *(*int64)(unsafe.Add(a, uint32(c)+4))
	*(*int64)(unsafe.Add(a, uint32(h)+4)) = a2
	*(*int32)(unsafe.Add(a, uint32(h))) = g
	i = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if i == 0 {
		l = g
		goto h
	}
	u = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(u) < 2 {
		l = g
		goto h
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if ag&64 != 0 {
		v = i
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = u + -1
	ah = *(*int32)(unsafe.Add(a, uint32(h)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+24))
	v = ai
t:
	m.StepsLeft = b - 1
	aj = Fn5221(m, v)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(al)+24)) = aj
	am = *(*int32)(unsafe.Add(a, uint32(h)))
	l = am
h:
	an = *(*int32)(unsafe.Add(a, uint32(l)+20))
	ao = *(*int32)(unsafe.Add(a, uint32(an)+56))
	m.StepsLeft = b - 1
	w = m.T0[ao].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(w)+24))
	if aq != 0 {
		goto u
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+ar)+12)) = -1
	as = *(*int32)(unsafe.Add(a, _consts[58]))
	if as != 0 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	at = int32(*(*uint8)(unsafe.Add(a, _consts[214])))
	if at == 1 {
		s = x
		goto g
	}
	d = x
	goto b
k:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.StepsLeft = b - 1
	e = Fn5391(m)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(e))) = 111669149697
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 0
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	a1 = *(*int64)(unsafe.Add(a, uint32(c)+4))
	t = l0 + P
	*(*int32)(unsafe.Add(a, uint32(t))) = e
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = 778
	*(*int64)(unsafe.Add(a, uint32(e)+12)) = a1
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = f
	R = *(*int32)(unsafe.Add(a, uint32(f)))
	if 2 <= uint32(R) {
		goto v
	}
	p = f
i:
	m.StepsLeft = b - 1
	V = Fn5217(m, p, 0)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W == 0 {
		X = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		*(*int32)(unsafe.Add(a, uint32(l0+X)+12)) = V
		d = l1 + 28
		goto b
	}
a:
	m.StepsLeft = b
	return 0
v:
	m.StepsLeft = b - 1
	o = Fn5221(m, f)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 775
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = o
	T = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if T&64 != 0 {
		p = o
		goto i
	}
	U = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = U + -1
	p = o
	goto i
q:
	m.StepsLeft = b - 1
	aA = Fn4153(m, c, 1, l1, l0)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	q = l0 + aC
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(q)+9)))
	if aD == 0 {
		goto j
	}
	y = *(*int32)(unsafe.Add(a, uint32(q)))
	aE = *(*int32)(unsafe.Add(a, uint32(y)))
	z = aE + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = z
	if z != 0 {
		goto j
	}
	aF = *(*int32)(unsafe.Add(a, uint32(q)))
	m.StepsLeft = b - 1
	Fn5094(m, aF)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
j:
	aH = *(*int32)(unsafe.Add(a, _consts[58]))
	if aH != 0 {
		goto c
	}
	if aA == 0 {
		goto w
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aI = int32(*(*uint8)(unsafe.Add(a, _consts[214])))
	if aI == 1 {
		s = A
		goto g
	}
	d = A
	goto b
u:
	m.StepsLeft = b - 1
	aw = Fn5217(m, w, 0)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+ay)+12)) = aw
	az = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = az + 28
	goto b
s:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if au&6 == 0 {
		goto c
	}
	av = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+av)+8)) = 0
	goto c
w:
	d = l1 + 28
	goto b
e:
	n = G
	goto d
o:
	G = 8477836
	goto e
n:
	n = 8481809
	goto d
p:
	aK = *(*int32)(unsafe.Add(a, uint32(D)))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+16))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	n = aM + 16
	goto d
}
func Fn4438(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ad, e, c, d, ae, n, af, ag, x, o, ah, ai, p, aj, ak, al int32
	var y, g, am, q, k, h, an, ao, z, ap, aq, A, r, B, ar, C int32
	var D, i, E, F, G, H, I, J, K, L, as, at, N, s, O, P int32
	var t, au, av, Q, aw, ax, ay, az, aA, R, j, S, aB, T, aC, U int32
	var aD, aE, V, u, aF, aG, aH, W, v, aI, aJ, aK, aL, f, aM, X int32
	var aN, Y, aO, Z, aP, aa, ab, aQ, aR, w, aS, ac, l int32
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
		goto e
	}
	if n&2048 == 0 {
		x = n
		goto j
	}
	m.StepsLeft = b - 1
	Fn3601(m, d)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(d)+4))
	x = ag
j:
	o = *(*int32)(unsafe.Add(a, _consts[58]))
	if x&536870912 == 0 {
		p = o
		goto f
	}
	if o != 0 {
		p = o
		goto f
	}
	m.StepsLeft = b - 1
	Fn3603(m, d)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, _consts[58]))
	p = ai
f:
	if p == 0 {
		goto e
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aj&6 == 0 {
		goto k
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+ak)+8)) = 0
k:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
l:
	R = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if R == 0 {
		goto m
	}
	j = c + 48
	S = R
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(j+9))))
	if aB == 0 {
		goto g
	}
	T = *(*int32)(unsafe.Add(a, uint32(j)))
	aC = *(*int32)(unsafe.Add(a, uint32(T)))
	U = aC + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = U
	if U != 0 {
		goto g
	}
	aD = *(*int32)(unsafe.Add(a, uint32(j)))
	m.StepsLeft = b - 1
	Fn5094(m, aD)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
g:
	V = S + -1
	if V != 0 {
		j = j + 16
		S = V
		goto n
	}
m:
	u = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if u&134479872 == 0 {
		goto o
	}
	if u&134217728 == 0 {
		goto p
	}
	aF = *(*int32)(unsafe.Add(a, uint32(c)+44))
	m.StepsLeft = b - 1
	Fn3653(m, aF)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
p:
	if u&262144 == 0 {
		goto q
	}
	aH = 312
	W = *(*int32)(unsafe.Add(a, _consts[216]))
	v = *(*int32)(unsafe.Add(a, uint32(W)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, _consts[210])) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(v)+4))
	*(*int32)(unsafe.Add(a, _consts[209])) = aJ
	*(*int32)(unsafe.Add(a, _consts[216])) = v
	m.StepsLeft = b - 1
	Fn5416(m, W)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
h:
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if aL == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	aM = *(*int32)(unsafe.Add(a, uint32(f)))
	X = aM + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = X
	if X != 0 {
		goto r
	}
	m.StepsLeft = b - 1
	Fn5094(m, f)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
b:
	aR = *(*int32)(unsafe.Add(a, _consts[58]))
	if aR == 0 {
		goto s
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(w)+24)))
	if aS == 149 {
		l = w
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[217])) = w
	ac = 11253092
	*(*int32)(unsafe.Add(a, uint32(l0))) = ac
	l = ac
d:
	m.G0 = e + 16
	m.StepsLeft = b
	return l
e:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if al != 2 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l0
	y = *(*int32)(unsafe.Add(a, uint32(d)+64))
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	g = *(*int32)(unsafe.Add(a, uint32(c)+28))
	am = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(g) <= uint32(am) {
		goto u
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+28))
	k = *(*int32)(unsafe.Add(a, uint32(c)+12))
	h = *(*int32)(unsafe.Add(a, uint32(k)+20))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(k)+5)))
	if an&1 != 0 {
		goto v
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = ao + h*28
v:
	z = q << 4
	ap = *(*int32)(unsafe.Add(a, uint32(k)+44))
	aq = *(*int32)(unsafe.Add(a, uint32(k)+56))
	A = ap + aq
	if A != h {
		goto w
	}
	r = c + z + 41
	B = h - q
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if ar != 0 {
		goto i
	}
	C = B + 1
	if C != 0 {
		r = r + -16
		B = C
		goto x
	}
c:
	N = *(*int32)(unsafe.Add(a, uint32(d)+56))
	if uint32(N) <= uint32(g) {
		goto y
	}
	s = g<<4 + c + 56
	O = g - N
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = 0
	P = O + 1
	if P != 0 {
		s = s + 16
		O = P
		goto z
	}
y:
	t = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if t&1 == 0 {
		Q = t
		goto A
	}
	au = *(*int32)(unsafe.Add(a, _consts[207]))
	av = *(*int32)(unsafe.Add(a, uint32(au+t)))
	Q = av
A:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = Q
	*(*int32)(unsafe.Add(a, _consts[52])) = c
	aw = *(*int32)(unsafe.Add(a, uint32(c)))
	l = aw | 1
	goto d
a:
	m.StepsLeft = b
	return 0
t:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l0
	*(*int32)(unsafe.Add(a, _consts[52])) = c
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
	az = int32(*(*uint8)(unsafe.Add(a, _consts[214])))
	if az != 1 {
		goto B
	}
	m.StepsLeft = b - 1
	Fn3642(m, c)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
B:
	*(*int32)(unsafe.Add(a, _consts[52])) = l0
	goto l
u:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	if at&1 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = y + g*28
	goto c
i:
	as = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = as | 524288
	goto c
w:
	D = h - q
	i = c + z
	E = 0
C:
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
	K = I | E
	L = D + 1
	if L != 0 {
		D = L
		i = i + -16
		E = K
		goto C
	}
	if K&65280 == 0 {
		goto c
	}
	goto i
o:
	*(*int32)(unsafe.Add(a, _consts[210])) = c
	goto h
q:
	*(*int32)(unsafe.Add(a, _consts[210])) = c
	goto h
r:
	Y = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if Y != 26 {
		aa = f
		ab = Y
		goto D
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(f)+17)))
	if aO&2 == 0 {
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aP = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	aa = Z
	ab = aP
D:
	if ab&-1008 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn5072(m, aa)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	goto b
s:
	l = l1 + 28
	goto d
}
func Fn4546(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, h, f, p, q, I, J, r, K, s, L, N, O, d, P, Q int32
	var c, i, t, R, S, T, u, U, V, W, X, Y, Z, v, aa, g int32
	var w, x, y, j, ab, ac, ad, k, z, ae, af, ag, ah, ai, l, aj int32
	var ak, n, A, al, e, am, B, an, ao, ap, aq, C, ar, D, as, at int32
	var au, E, av, aw, ax, ay, az, F, aA, aB, aC, aD, aE, aF, G, aG int32
	var aH, aI, aJ, o int32
	var aK int64
	H = m.G0
	h = H - 16
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	q = l0 + p
	I = int32(*(*uint8)(unsafe.Add(a, uint32(q)+8)))
	if I != 0 {
		r = q
		goto i
	}
	m.StepsLeft = b - 1
	Fn3627(m, p, l0)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	r = 11252440
i:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(f)+196)))
	if K&2 != 0 {
		goto j
	}
	d = r
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch P + -7 {
	case 0:
		goto l
	case 1:
		goto m
	default:
	case 3:
		goto n
	}
o:
	F = 0
	m.StepsLeft = b - 1
	Fn5351(m, F, 8423900, F)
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
b:
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = aJ
e:
	m.G0 = h + 16
	m.StepsLeft = b
	return o
a:
	m.StepsLeft = b
	return 0
j:
	s = 0
	m.StepsLeft = b - 1
	Fn5351(m, s, 8438557, s)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if N&6 == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+O)+8)) = 0
	goto b
c:
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aH == 0 {
		goto p
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aI)+8)) = 1
p:
	*(*int32)(unsafe.Add(a, uint32(f)+104)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	o = 1
	goto e
l:
	aK = *(*int64)(unsafe.Add(a, uint32(d)))
	aE = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+120)) = aE
	*(*int64)(unsafe.Add(a, uint32(f)+112)) = aK
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if aF == 0 {
		goto q
	}
	G = *(*int32)(unsafe.Add(a, uint32(d)))
	aG = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(G))) = aG + 1
q:
	*(*int32)(unsafe.Add(a, uint32(f)+124)) = 0
	goto c
r:
	m.StepsLeft = b - 1
	Fn3241(m, f, c)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto c
m:
	c = *(*int32)(unsafe.Add(a, uint32(d)))
	i = *(*int32)(unsafe.Add(a, uint32(c)+16))
	t = *(*int32)(unsafe.Add(a, uint32(i)+252))
	if t == 0 {
		goto o
	}
	R = *(*int32)(unsafe.Add(a, _consts[218]))
	if i != R {
		goto s
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = S + 1
	T = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if T != 0 {
		goto t
	}
	u = 0
	m.StepsLeft = b - 1
	Fn5351(m, u, 8477891, u)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5095(m, d)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if W&6 == 0 {
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+X)+8)) = 0
	goto b
n:
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	d = Q + 8
	goto k
s:
	m.StepsLeft = b - 1
	e = m.T0[t].(func(*base.Module, int32, int32, int32) int32)(m, i, d, 0)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, _consts[58]))
	if e == 0 {
		goto u
	}
	if B == 0 {
		goto v
	}
u:
	if B != 0 {
		goto w
	}
	an = *(*int32)(unsafe.Add(a, uint32(i)+4))
	*(*int32)(unsafe.Add(a, uint32(h))) = an + 16
	m.StepsLeft = b - 1
	Fn5351(m, 0, 8438233, h)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
w:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ap&6 == 0 {
		goto b
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aq)+8)) = 0
	goto b
t:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+96)))
	if Y != 0 {
		goto x
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)+128))
	if Z == 0 {
		k = c
		goto f
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+140))
	if v != 0 {
		j = v
		goto y
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)+128))
	g = aa
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = *(*int32)(unsafe.Add(a, uint32(g)+128))
	if w != 0 {
		g = w
		goto z
	}
	x = *(*int32)(unsafe.Add(a, uint32(g)+140))
	if x == 0 {
		goto A
	}
	y = 0
	*(*int32)(unsafe.Add(a, uint32(x)+140)) = y
	*(*int32)(unsafe.Add(a, uint32(g)+140)) = y
A:
	*(*int32)(unsafe.Add(a, uint32(g)+140)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = g
	j = g
y:
	ab = *(*int32)(unsafe.Add(a, uint32(j)+48))
	if ab != 0 {
		k = j
		goto f
	}
	m.StepsLeft = b - 1
	ac = Fn3243(m, c)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	k = ac
f:
	if k != f {
		goto r
	}
	z = 0
	m.StepsLeft = b - 1
	Fn5351(m, z, 8449952, z)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5095(m, d)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ag&6 == 0 {
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+ah)+8)) = 0
	goto b
x:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ai == 0 {
		goto g
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+88))
	aj = *(*int32)(unsafe.Add(a, uint32(c)+92))
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	n = l0 + ak
	A = *(*int32)(unsafe.Add(a, uint32(c)+96))
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = aj
	*(*int32)(unsafe.Add(a, uint32(n))) = l
	if A&65280 == 0 {
		goto g
	}
	al = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = al + 1
g:
	o = l1 + 28
	goto e
v:
	C = 0
	*(*int32)(unsafe.Add(a, uint32(e)+68)) = C
	ar = *(*int32)(unsafe.Add(a, uint32(e)+64))
	D = *(*int32)(unsafe.Add(a, uint32(ar)+20))
	if D == C {
		goto h
	}
	m.StepsLeft = b - 1
	m.T0[D].(func(*base.Module, int32))(m, e)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	at = *(*int32)(unsafe.Add(a, _consts[58]))
	if at == 0 {
		goto h
	}
	au = *(*int32)(unsafe.Add(a, uint32(e)))
	E = au + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = E
	if E != 0 {
		goto B
	}
	m.StepsLeft = b - 1
	Fn3232(m, e)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
d:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ay&6 == 0 {
		goto b
	}
	az = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+az)+8)) = 0
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(f)+120)) = 776
	*(*int32)(unsafe.Add(a, uint32(f)+112)) = e
	goto c
B:
	aw = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if aw&-1008 != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn5072(m, e)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn4575(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Y, e, Z, aa, x, ab, ac, d, ad, y, z, ae, af, ag, f, ah int32
	var A, ai, B, C, aj, ak, i, p, al, D, E, q, F, j, k, am int32
	var G, an, ao, H, r, I, s, t, c, ap, J, K, L, aq, ar, as int32
	var N, O, P, Q, R, at, S, au, av, aw, u, ax, v, ay, az, aA int32
	var w, T, aB, aC, aD, aE, aF, aG, aH, aI, l, aJ, aK, aL, aM, aN int32
	var aO, aP, aQ, aR, aS, aT, aU, aV, aW, U, h, n, aX, aY, o, V int32
	var W, aZ, a0, a1, a2, a3, X, a4, a5, a6, g int32
	Y = m.G0
	e = Y - 48
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	x = Z + aa
	ab = *(*int32)(unsafe.Add(a, uint32(x)))
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = *(*int32)(unsafe.Add(a, uint32(l0+ac)))
	if ab != d {
		goto m
	}
	ad = *(*int32)(unsafe.Add(a, uint32(x+4)))
	h = ad
f:
	n = *(*int32)(unsafe.Add(a, uint32(h)))
	aX = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	o = l0 + aY
	V = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = V
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = aX
	*(*int32)(unsafe.Add(a, uint32(o))) = n
	if V&65280 == 0 {
		goto d
	}
	W = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if W&128 == 0 {
		goto n
	}
	if W&15 != 8 {
		goto o
	}
n:
	aZ = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = aZ + 1
d:
	g = l1 + 28
b:
	m.G0 = e + 48
	m.StepsLeft = b
	return g
p:
	a3 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	X = 16
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = f + X
	*(*int32)(unsafe.Add(a, uint32(e))) = a3 + X
	m.StepsLeft = b - 1
	Fn5351(m, 0, 8427248, e)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+a5)+8)) = 0
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = a6
	goto b
q:
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+a1)+8)) = 0
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = a2
	goto b
m:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(y)+8)))
	if z == 6 {
		goto r
	}
	m.StepsLeft = b - 1
	Fn3587(m, z)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+af)+8)) = 0
	ag = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = ag
	goto b
r:
	f = *(*int32)(unsafe.Add(a, uint32(y)))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(d)+19)))
	if ah&1 == 0 {
		goto g
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if A == 0 {
		goto g
	}
	ai = *(*int32)(unsafe.Add(a, _consts[207]))
	B = *(*int32)(unsafe.Add(a, uint32(ai+A)))
	if B == 0 {
		goto s
	}
	C = *(*int32)(unsafe.Add(a, uint32(B)+4))
	if C != 0 {
		i = C
		goto h
	}
s:
	m.StepsLeft = b - 1
	aj = Fn3464(m, d)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	i = aj
h:
	p = *(*int32)(unsafe.Add(a, uint32(i)+16))
	al = *(*int32)(unsafe.Add(a, uint32(i)+12))
	D = *(*int32)(unsafe.Add(a, uint32(f)+8))
	E = *(*int32)(unsafe.Add(a, uint32(p+(al|D)<<2)))
	if E == -1 {
		goto i
	}
	q = p + E
	F = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if F == f {
		s = q
		goto j
	}
	j = q
	k = F
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	am = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if am != D {
		goto e
	}
	if k == 0 {
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(k)+12))
	an = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if G != an {
		goto e
	}
	m.StepsLeft = b - 1
	ao = Fn7207(m, k+16, f+16, G)
	a = m.M
	b = m.StepsLeft
	if ao == 0 {
		s = j
		goto j
	}
e:
	H = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if H == -1 {
		goto i
	}
	r = p + H
	I = *(*int32)(unsafe.Add(a, uint32(r)+20))
	if I != f {
		j = r
		k = I
		goto t
	}
	s = r
j:
	t = s
u:
	if t == 0 {
		goto p
	}
	c = *(*int32)(unsafe.Add(a, uint32(t)))
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	J = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	K = 1
	L = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if L&K != 0 {
		N = K
		goto k
	}
	if L&4 == 0 {
		goto v
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c)+24))
	O = base.B2i32(aq == J)
w:
	if O != 0 {
		goto x
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if P&4 != 0 {
		goto y
	}
	Q = 8502116
z:
	if P&1 != 0 {
		goto A
	}
	R = Q
B:
	at = *(*int32)(unsafe.Add(a, uint32(d)+4))
	S = 16
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = f + S
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = R
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = at + S
	m.StepsLeft = b - 1
	Fn5351(m, 0, 8427122, e+32)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au == 0 {
		av = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		*(*int32)(unsafe.Add(a, uint32(l0+av)+8)) = 0
		aw = *(*int32)(unsafe.Add(a, uint32(l0)))
		g = aw
		goto b
	}
a:
	m.StepsLeft = b
	return 0
g:
	i = d + 128
	goto h
i:
	t = 0
	goto u
x:
	u = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if u&2 == 0 {
		goto C
	}
	ax = *(*int32)(unsafe.Add(a, uint32(d)+4))
	v = 16
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = f + v
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = ax + v
	m.StepsLeft = b - 1
	Fn5351(m, 0, 8391413, e+v)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+az)+8)) = 0
	aA = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = aA
	goto b
k:
	O = N
	goto w
v:
	ar = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	as = Fn3151(m, ar, J)
	a = m.M
	b = m.StepsLeft
	N = as
	goto k
y:
	Q = 8480924
	goto z
A:
	R = 8514846
	goto B
C:
	w = *(*int32)(unsafe.Add(a, uint32(c)+12))
	T = w & 2048
	if T == 0 {
		l = u
		goto l
	}
	if w&16 != 0 {
		l = u
		goto l
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	if aC != 2 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = w | 16
D:
	m.StepsLeft = b - 1
	Fn3604(m, c, f)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(aE))))
	if aF != 2 {
		goto E
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aG & -17
E:
	aH = *(*int32)(unsafe.Add(a, _consts[58]))
	if aH != 0 {
		goto q
	}
	aI = *(*int32)(unsafe.Add(a, uint32(d)+16))
	l = aI
l:
	if l&268435456 == 0 {
		goto c
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+304))
	if aJ == 0 {
		goto c
	}
	if l&4096 != 0 {
		goto c
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if aK&255 != 2 {
		goto c
	}
	m.StepsLeft = b - 1
	aL = Fn3467(m, d)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if aL == -1 {
		aN = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		*(*int32)(unsafe.Add(a, uint32(l0+aN)+8)) = 0
		aO = *(*int32)(unsafe.Add(a, uint32(l0)))
		g = aO
		goto b
	}
c:
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if aP != 11 {
		goto F
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	aR = Fn3466(m, c, f, aQ)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if aR != 0 {
		aT = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		*(*int32)(unsafe.Add(a, uint32(l0+aT)+8)) = 0
		aU = *(*int32)(unsafe.Add(a, uint32(l0)))
		g = aU
		goto b
	}
F:
	if T != 0 {
		h = c
		goto f
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	aW = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	U = aV + aW
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(U))) = d
	h = c
	goto f
o:
	m.StepsLeft = b - 1
	Fn5099(m, o)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn4590(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aq, f, ar, d, j, t, g, u, as, F, G, v, H, k, l, at int32
	var I, au, av, J, w, K, x, n, L, aw, N, O, ax, P, ay, az int32
	var o, aA, aB, aC, Q, aD, R, aE, S, T, p, aF, aG, h, U, aH int32
	var V, W, aI, X, aJ, i, y, aK, Y, Z, z, aa, q, r, aL, ab int32
	var aM, aN, ac, A, ad, B, s, ae, aO, af, ag, aP, ah, aQ, aR, ai int32
	var C, D, E, aS, aj, aT, ak, aU, aV, aW, al, am, aX, aY, an, aZ int32
	var ao, ap, a0, a1, a2, e, a3, a4, c int32
	aq = m.G0
	f = aq - 16
	m.G0 = f
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d = *(*int32)(unsafe.Add(a, uint32(ar)))
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if t != 6 {
		goto o
	}
	g = *(*int32)(unsafe.Add(a, uint32(j)))
	u = *(*int32)(unsafe.Add(a, uint32(d)+16))
	as = *(*int32)(unsafe.Add(a, uint32(d)+12))
	F = *(*int32)(unsafe.Add(a, uint32(g)+8))
	G = *(*int32)(unsafe.Add(a, uint32(u+(as|F)<<2)))
	if G == -1 {
		goto e
	}
	v = u + G
	H = *(*int32)(unsafe.Add(a, uint32(v)+20))
	if H == g {
		x = v
		goto f
	}
	k = v
	l = H
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	at = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if at != F {
		goto c
	}
	if l == 0 {
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(l)+12))
	au = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if I != au {
		goto c
	}
	m.StepsLeft = b - 1
	av = Fn7207(m, l+16, g+16, I)
	a = m.M
	b = m.StepsLeft
	if av == 0 {
		x = k
		goto f
	}
c:
	J = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if J == -1 {
		goto e
	}
	w = u + J
	K = *(*int32)(unsafe.Add(a, uint32(w)+20))
	if K != g {
		k = w
		l = K
		goto p
	}
	x = w
f:
	n = x
q:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if L == 18 {
		goto r
	}
	if L == 34 {
		goto s
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if n != 0 {
		goto t
	}
	N = 2
u:
	*(*int32)(unsafe.Add(a, uint32(l0+aw)+8)) = N
	c = l1 + 28
a:
	m.G0 = f + 16
	m.StepsLeft = b
	return c
b:
	m.StepsLeft = b - 1
	a3 = Fn3659(m, l0, e)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto g
	}
	c = a3
	goto a
o:
	az = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if az == 0 {
		goto v
	}
	if t != 4 {
		goto w
	}
	o = *(*int32)(unsafe.Add(a, uint32(j)))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if aA&4 == 0 {
		goto x
	}
	aB = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(aB) <= uint32(o) {
		goto h
	}
	aC = *(*int32)(unsafe.Add(a, uint32(d)+16))
	Q = aC + o<<4
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+8)))
	if aD != 0 {
		h = Q
		goto i
	}
h:
	h = 0
i:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if U == 18 {
		goto y
	}
	if U == 34 {
		goto z
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if h != 0 {
		goto A
	}
	V = 2
B:
	*(*int32)(unsafe.Add(a, uint32(l0+aH)+8)) = V
	c = l1 + 28
	goto a
e:
	n = 0
	goto q
s:
	if n != 0 {
		goto C
	}
	c = l1 + 56
	goto a
r:
	if n == 0 {
		goto D
	}
	c = l1 + 56
	goto a
t:
	N = 3
	goto u
D:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	ax = int32(*(*uint8)(unsafe.Add(a, _consts[214])))
	if ax != 1 {
		c = O
		goto a
	}
	e = O
	goto b
C:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	ay = int32(*(*uint8)(unsafe.Add(a, _consts[214])))
	if ay == 1 {
		e = P
		goto b
	}
	c = P
	goto a
j:
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = a2
	goto a
k:
	aZ = *(*int32)(unsafe.Add(a, _consts[58]))
	if aZ != 0 {
		goto j
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ao == 18 {
		goto E
	}
	if ao != 34 {
		goto F
	}
	c = l1 + 56
	goto a
w:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	goto k
v:
	if 2 < uint32(t) {
		goto G
	}
	i = *(*int32)(unsafe.Add(a, _consts[60]))
	y = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aK = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(i)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(y+(aK|Y)<<2)))
	if Z == -1 {
		goto l
	}
	z = y + Z
	aa = *(*int32)(unsafe.Add(a, uint32(z)+20))
	if aa == i {
		B = z
		goto m
	}
	q = z
	r = aa
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aL = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if aL != Y {
		goto d
	}
	if r == 0 {
		goto d
	}
	ab = *(*int32)(unsafe.Add(a, uint32(r)+12))
	aM = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if ab != aM {
		goto d
	}
	m.StepsLeft = b - 1
	aN = Fn7207(m, r+16, i+16, ab)
	a = m.M
	b = m.StepsLeft
	if aN == 0 {
		B = q
		goto m
	}
d:
	ac = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if ac == -1 {
		goto l
	}
	A = y + ac
	ad = *(*int32)(unsafe.Add(a, uint32(A)+20))
	if ad != i {
		q = A
		r = ad
		goto H
	}
	B = A
m:
	s = B
I:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ae == 18 {
		goto J
	}
	if ae == 34 {
		goto K
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if s != 0 {
		goto L
	}
	af = 2
M:
	*(*int32)(unsafe.Add(a, uint32(l0+aO)+8)) = af
	c = l1 + 28
	goto a
x:
	R = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aE = *(*int32)(unsafe.Add(a, uint32(d)+12))
	S = R + (aE|o)<<2
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	if T == -1 {
		goto h
	}
	p = R + T
	aF = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if aF != o {
		goto O
	}
	aG = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if aG == 0 {
		h = p
		goto i
	}
O:
	S = p + 12
	goto N
z:
	if h != 0 {
		goto P
	}
	c = l1 + 56
	goto a
y:
	if h == 0 {
		goto Q
	}
	c = l1 + 56
	goto a
A:
	V = 3
	goto B
Q:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	aI = int32(*(*uint8)(unsafe.Add(a, _consts[214])))
	if aI == 1 {
		e = W
		goto b
	}
	c = W
	goto a
P:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	aJ = int32(*(*uint8)(unsafe.Add(a, _consts[214])))
	if aJ == 1 {
		e = X
		goto b
	}
	c = X
	goto a
G:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	aR = *(*int32)(unsafe.Add(a, uint32(d)+20))
	ai = *(*int32)(unsafe.Add(a, uint32(d)+16))
	C = ai
	D = aR * 24
	E = ai + 20
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if D == 0 {
		goto k
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(C)+8)))
	if aS == 0 {
		goto n
	}
	aj = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(f))) = aj
	aT = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	if aT&64 != 0 {
		goto S
	}
	ak = 262
T:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = ak
	m.StepsLeft = b - 1
	aU = Fn5157(m, j, f)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto g
	}
	if aU != 0 {
		goto n
	}
	aW = *(*int32)(unsafe.Add(a, _consts[58]))
	if aW != 0 {
		goto j
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if al == 18 {
		goto U
	}
	if al != 34 {
		goto V
	}
	am = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	aX = int32(*(*uint8)(unsafe.Add(a, _consts[214])))
	if aX == 1 {
		e = am
		goto b
	}
	c = am
	goto a
l:
	s = 0
	goto I
K:
	if s != 0 {
		goto W
	}
	c = l1 + 56
	goto a
J:
	if s == 0 {
		goto X
	}
	c = l1 + 56
	goto a
L:
	af = 3
	goto M
X:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	aP = int32(*(*uint8)(unsafe.Add(a, _consts[214])))
	if aP == 1 {
		e = ag
		goto b
	}
	c = ag
	goto a
W:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	aQ = int32(*(*uint8)(unsafe.Add(a, _consts[214])))
	if aQ == 1 {
		e = ah
		goto b
	}
	c = ah
	goto a
U:
	c = l1 + 56
	goto a
n:
	an = 24
	C = C + an
	D = D + -24
	E = E + an
	goto R
S:
	ak = 6
	goto T
g:
	m.StepsLeft = b
	return 0
V:
	aY = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aY)+8)) = 3
	c = l1 + 28
	goto a
F:
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+a1)+8)) = 2
	c = l1 + 28
	goto a
E:
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	a0 = int32(*(*uint8)(unsafe.Add(a, _consts[214])))
	if a0 == 1 {
		e = ap
		goto b
	}
	c = ap
	goto a
}
func Fn5015(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ah, c, ai, q, aj, r, s, ak, J, al, am, t, K, an, k, e int32
	var g, h, u, f, ao, v, w, x, ap, aq, L, N, O, y, i, ar int32
	var as, at, P, Q, au, av, aw, l, R, ax, ay, az, z, A, aA, S int32
	var aB, aC, B, T, C, aD, U, aE, aF, d, aG, aH, n, aI, j, V int32
	var aJ, D, E, F, G, W, X, Y, Z, aa, H, ab, ac, aK, aL, aM int32
	var I, ad, aN, aO, aP, ae, aQ, aR, aS, aT, aU, af, ag, o, p int32
	ah = m.G0
	c = ah - 48
	m.G0 = c
	ai = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	if ai != 1 {
		goto m
	}
	q = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+2)))
	if q != 15 {
		goto h
	}
	aj = *(*int32)(unsafe.Add(a, _consts[219]))
	if aj != 0 {
		goto h
	}
	r = 0
	s = *(*int32)(unsafe.Add(a, _consts[220]))
	if s == r {
		t = r
		goto d
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(s)+6)))
	if ak&64 != 0 {
		t = r
		goto d
	}
	J = *(*int32)(unsafe.Add(a, _consts[219]))
	if J != 0 {
		goto n
	}
	al = *(*int32)(unsafe.Add(a, uint32(s)+8))
	K = base.B2i32(al != 0)
o:
	if K != 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	af = 15
	ag = l0 + 4
q:
	o = ag
	p = int32(1) << (uint(af) % 32)
e:
	*(*int32)(unsafe.Add(a, uint32(o))) = p
f:
	m.G0 = c + 48
	m.StepsLeft = b
	return
m:
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	g = e + 16
	h = 10169760
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = *(*int32)(unsafe.Add(a, uint32(h)))
	if u == 0 {
		goto i
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if f != ao {
		goto s
	}
	if g != u {
		goto t
	}
	y = 0
j:
	if y == 0 {
		goto u
	}
s:
	h = h + 12
	goto r
h:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	k = l0 + 4
	switch q + -13 {
	case 0:
		goto v
	default:
		af = q
		ag = k
		goto q
	case 3:
		goto w
	case 5:
		o = k
		p = 12
		goto e
	}
p:
	m.StepsLeft = b - 1
	Fn5345(m, 64, 8477434, 0)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	K = t
	goto o
n:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(J)+16)))
	t = base.B2i32(am&2 == 0)
	goto d
a:
	m.StepsLeft = b
	return
w:
	o = k
	p = 1022
	goto e
v:
	o = k
	p = 2097152
	goto e
x:
	m.StepsLeft = b - 1
	aS = Fn5184(m, e, 0)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aS + 16
	m.StepsLeft = b - 1
	Fn5345(m, 64, 8507878, c+32)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	au = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+2)))
	if au != 0 {
		goto y
	}
	l = 0
z:
	if l != 0 {
		goto A
	}
	m.StepsLeft = b - 1
	R = Fn4940(m, l1)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4867(m, R, 8487411)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	n = R
k:
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+2)))
	if aI != 1 {
		goto b
	}
	j = 10169920
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	V = *(*int32)(unsafe.Add(a, uint32(j)))
	if V == 0 {
		goto b
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(e)+12))
	D = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if aJ != D {
		goto C
	}
	E = 0
	if D == E {
		H = E
		goto l
	}
	F = g
	G = V
	W = D
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if X != Y {
		goto E
	}
	Z = 1
	aa = W + -1
	if aa != 0 {
		F = F + Z
		G = G + Z
		W = aa
		goto D
	}
	H = E
l:
	if H == 0 {
		goto F
	}
C:
	j = j + 12
	goto B
u:
	i = int32(*(*uint8)(unsafe.Add(a, uint32(h+8))))
	if i == 0 {
		goto i
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	if ar&1 == 0 {
		goto x
	}
	if i != 13 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 18874496
	as = *(*int32)(unsafe.Add(a, _consts[0]))
	at = *(*int32)(unsafe.Add(a, uint32(as)+252))
	*(*int32)(unsafe.Add(a, uint32(l0))) = at
	goto f
t:
	v = g
	w = u
	x = f
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if x == 0 {
		goto I
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	L = 1
	N = int32(*(*uint8)(unsafe.Add(a, uint32(aq)+uint32(_consts[34]))))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+uint32(_consts[34]))))
	if N == O {
		v = v + L
		w = w + L
		x = x + -1
		goto H
	}
	y = N - O
	goto j
I:
	y = base.B2i32(uint32(f) < uint32(f)) - base.B2i32(uint32(f) < uint32(f))
	goto j
G:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	if i == 16 {
		goto J
	}
	P = int32(1) << (uint(i) % 32)
K:
	if i == 18 {
		goto L
	}
	Q = P
M:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = Q
	goto f
J:
	P = 1022
	goto K
L:
	Q = 12
	goto M
A:
	m.StepsLeft = b - 1
	Fn5020(m, l)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	z = 0
	A = *(*int32)(unsafe.Add(a, _consts[220]))
	if A == z {
		B = z
		goto g
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(A)+6)))
	if aA&64 != 0 {
		B = z
		goto g
	}
	S = *(*int32)(unsafe.Add(a, _consts[219]))
	if S != 0 {
		goto N
	}
	aB = *(*int32)(unsafe.Add(a, uint32(A)+8))
	T = base.B2i32(aB != 0)
O:
	if T == 0 {
		d = e
		goto c
	}
	C = *(*int32)(unsafe.Add(a, _consts[219]))
	aD = *(*int32)(unsafe.Add(a, uint32(C)+16))
	U = aD & 4
	if l != 1 {
		goto P
	}
	if U != 0 {
		d = e
		goto c
	}
	aE = *(*int32)(unsafe.Add(a, uint32(C)+4))
	d = aE
c:
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if aG&64 != 0 {
		n = d
		goto k
	}
	aH = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = aH + 1
	n = d
	goto k
y:
	av = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	aw = Fn4907(m, av)
	a = m.M
	b = m.StepsLeft
	l = aw
	goto z
g:
	T = B
	goto O
N:
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(S)+16)))
	B = base.B2i32(aC&2 == 0)
	goto g
P:
	if U != 0 {
		d = e
		goto c
	}
	aF = *(*int32)(unsafe.Add(a, uint32(C)+8))
	d = aF
	goto c
b:
	aP = *(*int32)(unsafe.Add(a, _consts[35]))
	m.StepsLeft = b - 1
	ae = m.T0[aP].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5360(m, ae)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 16777216
	*(*int32)(unsafe.Add(a, uint32(l0))) = ae
	goto f
F:
	ab = *(*int32)(unsafe.Add(a, uint32(j+8)))
	ac = *(*int32)(unsafe.Add(a, _consts[221]))
	if ac == 0 {
		goto Q
	}
	m.StepsLeft = b - 1
	aK = Fn5197(m, ac, e)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if aK != 0 {
		goto b
	}
Q:
	aM = *(*int32)(unsafe.Add(a, _consts[222]))
	if aM != 0 {
		goto R
	}
	I = 8581403
S:
	ad = n + 16
	if ab == 0 {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = I
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ad
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ab
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = g
	m.StepsLeft = b - 1
	Fn5342(m, 128, 8473125, c+16)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	goto b
E:
	H = X - Y
	goto l
R:
	I = 8565886
	goto S
T:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	m.StepsLeft = b - 1
	Fn5342(m, 128, 8473225, c)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn5144(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	if p == 4 {
		goto l
	}
	if p != 10 {
		c = l1
		goto h
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = K + 8
h:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if P != 10 {
		d = l2
		goto m
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l2)))
	d = Q + 8
m:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch q + -4 {
	case 0:
		goto n
	default:
	case 2:
		goto o
	}
	if q != 8 {
		goto d
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+20))
	v = *(*int32)(unsafe.Add(a, uint32(aa)+92))
	if v == 0 {
		goto d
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
d:
	m.StepsLeft = b - 1
	ad = Fn5103(m, c, g+15)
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
	Fn5128(m, 8388841, c, d)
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
b:
	m.G0 = g + 16
	m.StepsLeft = b
	return f
c:
	f = 0
	goto b
l:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if L != 4 {
		c = l1
		goto h
	}
	N = *(*int32)(unsafe.Add(a, uint32(l2)))
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l0))) = N | O
	goto c
e:
	m.StepsLeft = b - 1
	h = Fn5415(m, k&-8+24)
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
	if uint32(at) <= uint32(e) {
		goto q
	}
	o = 16
	au = int32(*(*uint8)(unsafe.Add(a, uint32(D+e+o))))
	av = *(*int32)(unsafe.Add(a, uint32(j)))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(av+e+o))))
	ax = au | aw
	*(*uint8)(unsafe.Add(a, uint32(h+e+o))) = uint8(ax)
	e = e + 1
	goto p
i:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if y == 4 {
		goto r
	}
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
	am = Fn5103(m, d, g+14)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(g)+14)))
	if ao != 1 {
		B = am
		goto k
	}
	m.StepsLeft = b - 1
	Fn5128(m, 8388841, c, d)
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
n:
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	x = ah
	goto i
o:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if R != 6 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	i = *(*int32)(unsafe.Add(a, uint32(r)+12))
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	l = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if !(uint32(l) <= uint32(i)) {
		j = d
		k = l
		n = c
		goto e
	}
	if i != 1 {
		j = c
		k = i
		n = d
		goto e
	}
	if l != 1 {
		j = c
		k = i
		n = d
		goto e
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(s)+16)))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(r)+16)))
	if l0 != c {
		goto f
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if U == 0 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	V = *(*int32)(unsafe.Add(a, uint32(t)))
	u = V + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = u
	if u != 0 {
		goto f
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn5416(m, W)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
f:
	Y = *(*int32)(unsafe.Add(a, uint32((S|T)&255<<2)+uint32(_consts[223])))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 6
	*(*int32)(unsafe.Add(a, uint32(l0))) = Y
	goto c
a:
	m.StepsLeft = b
	return 0
k:
	if c != l0 {
		goto s
	}
	m.StepsLeft = b - 1
	Fn5095(m, l0)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
s:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l0))) = B | x
	goto c
r:
	aq = *(*int32)(unsafe.Add(a, uint32(d)))
	B = aq
	goto k
q:
	E = *(*int32)(unsafe.Add(a, uint32(j)))
	ay = *(*int32)(unsafe.Add(a, uint32(E)+12))
	F = ay - e + 1
	if F == 0 {
		goto t
	}
	G = 16
	base.MemoryCopy(m, h+e+G, E+e+G, F)
t:
	if l0 != c {
		goto g
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if az == 0 {
		goto g
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)))
	aA = *(*int32)(unsafe.Add(a, uint32(H)))
	I = aA + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = I
	if I != 0 {
		goto g
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn5416(m, aB)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l0))) = h
	goto c
}
func Fn5177(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var F, d, b, G, i, j, k, H, I, J, K, L, N, O, l, P int32
	var n, Q, R, o, S, p, T, q, U, V, e, W, X, Y, Z, r int32
	var g, aa, s, ab, ac, ad, t, ae, af, ag, ah, ai, aj, ak, al, am int32
	var u, v, an, ao, ap, aq, ar, as, w, at, x, y, au, av, aw, ax int32
	var ay, z, A, az, B, C, D, aA, aB, aC, aD, E, h, aE, f int32
	var aF, aG float64
	var aH, aI, aJ int64
	F = m.G0
	d = F - 32
	m.G0 = d
	b = l0
f:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	switch G + -1 {
	default:
	case 1, 2:
		goto k
	case 3:
		goto l
	case 4:
		goto m
	case 5:
		goto n
	case 6, 8:
		goto g
	case 7:
		goto o
	case 9:
		goto p
	}
	aH = *(*int64)(unsafe.Add(a, uint32(b)))
	ae = *(*int32)(unsafe.Add(a, uint32(b)+8))
	m.StepsLeft = c - 1
	Fn5342(m, 2, 8526142, 0)
	a = m.M
	c = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn5095(m, b)
	a = m.M
	c = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ae
	*(*int64)(unsafe.Add(a, uint32(b))) = aH
	ah = *(*int32)(unsafe.Add(a, _consts[58]))
	if ah != 0 {
		goto c
	}
b:
	f = 0
d:
	m.G0 = d + 32
	m.StepsLeft = c
	return f
c:
	f = -1
	goto d
q:
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	goto b
g:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if z != 10 {
		B = b
		C = z
		goto r
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(A)+16)))
	B = A + 8
	C = az
r:
	D = C & 255
	switch D {
	case 0:
		E = 8464064
		goto h
	default:
	case 2:
		goto s
	case 3:
		goto t
	case 8:
		goto u
	}
	m.StepsLeft = c - 1
	aD = Fn3416(m, D)
	a = m.M
	c = m.StepsLeft
	h = aD
e:
	*(*int32)(unsafe.Add(a, uint32(d))) = h
	m.StepsLeft = c - 1
	Fn5353(m, 8428963, d)
	a = m.M
	c = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto c
o:
	u = *(*int32)(unsafe.Add(a, uint32(b)))
	v = *(*int32)(unsafe.Add(a, uint32(u)+20))
	an = *(*int32)(unsafe.Add(a, uint32(v)+92))
	if an == 0 {
		x = u
		y = v
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 4
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 1
	ao = *(*int32)(unsafe.Add(a, uint32(b)))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+20))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+92))
	m.StepsLeft = c - 1
	ar = m.T0[aq].(func(*base.Module, int32, int32, int32, int32) int32)(m, 2, b, b, d+8)
	a = m.M
	c = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if ar == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	at = *(*int32)(unsafe.Add(a, uint32(w)+20))
	x = w
	y = at
v:
	au = *(*int32)(unsafe.Add(a, uint32(y)+72))
	m.StepsLeft = c - 1
	av = m.T0[au].(func(*base.Module, int32, int32, int32) int32)(m, x, d+8, 19)
	a = m.M
	c = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if av != 0 {
		goto g
	}
	m.StepsLeft = c - 1
	Fn5095(m, b)
	a = m.M
	c = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ay
	aJ = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(b))) = aJ
	goto f
p:
	am = *(*int32)(unsafe.Add(a, uint32(b)))
	b = am + 8
	goto f
k:
	aI = *(*int64)(unsafe.Add(a, uint32(b)))
	ai = *(*int32)(unsafe.Add(a, uint32(b)+8))
	m.StepsLeft = c - 1
	Fn5342(m, 2, 8526054, 0)
	a = m.M
	c = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn5095(m, b)
	a = m.M
	c = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ai
	*(*int64)(unsafe.Add(a, uint32(b))) = aI
	al = *(*int32)(unsafe.Add(a, _consts[58]))
	if al != 0 {
		goto c
	}
	goto b
n:
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	H = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if H != 0 {
		goto w
	}
	m.StepsLeft = c - 1
	Fn5342(m, 8192, 8514648, 0)
	a = m.M
	c = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, _consts[58]))
	if J != 0 {
		goto c
	}
	m.StepsLeft = c - 1
	Fn5095(m, b)
	a = m.M
	c = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(b))) = -1
	goto b
m:
	aF = *(*float64)(unsafe.Add(a, uint32(b)))
	*(*float64)(unsafe.Add(a, uint32(b))) = base.F64_add(aF, float64(-1))
	goto b
l:
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	j = i + -1
	if j < i {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 5
	*(*int64)(unsafe.Add(a, uint32(b))) = -4476578029604175872
	goto b
w:
	m.StepsLeft = c - 1
	L = Fn5176(m, k, d+28, d+8)
	a = m.M
	c = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	switch L + -4 {
	case 0:
		goto x
	case 1:
		goto y
	default:
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if W&64 != 0 {
		goto z
	}
	X = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = X + 1
z:
	m.StepsLeft = c - 1
	Fn5342(m, 8192, 8504162, 0)
	a = m.M
	c = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, _consts[58]))
	if Z == 0 {
		goto A
	}
	r = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if r&64 != 0 {
		goto c
	}
	g = -1
	aa = *(*int32)(unsafe.Add(a, uint32(e)))
	s = aa + g
	*(*int32)(unsafe.Add(a, uint32(e))) = s
	if s != 0 {
		f = g
		goto d
	}
	if r&128 == 0 {
		goto B
	}
	m.StepsLeft = c - 1
	Fn7239(m, e)
	a = m.M
	c = m.StepsLeft
	f = g
	goto d
a:
	m.StepsLeft = c
	return 0
y:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if S == 0 {
		goto i
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	T = *(*int32)(unsafe.Add(a, uint32(p)))
	q = T + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = q
	if q != 0 {
		goto i
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)))
	m.StepsLeft = c - 1
	Fn5416(m, U)
	a = m.M
	c = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
i:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 5
	aG = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b))) = base.F64_add(aG, float64(-1))
	goto b
x:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if O == 0 {
		goto j
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	P = *(*int32)(unsafe.Add(a, uint32(l)))
	n = P + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = n
	if n != 0 {
		goto j
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)))
	m.StepsLeft = c - 1
	Fn5416(m, Q)
	a = m.M
	c = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
j:
	o = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if o == -2147483648 {
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = 5
		*(*int64)(unsafe.Add(a, uint32(b))) = -4476578029604175872
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(b))) = o + -1
	goto b
A:
	m.StepsLeft = c - 1
	Fn5095(m, b)
	a = m.M
	c = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	ad = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if ad&64 != 0 {
		goto C
	}
	t = 262
D:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = t
	goto b
B:
	m.StepsLeft = c - 1
	Fn5416(m, e)
	a = m.M
	c = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	f = g
	goto d
C:
	t = 6
	goto D
h:
	h = E
	goto e
t:
	E = 8477836
	goto h
s:
	h = 8481809
	goto e
u:
	aA = *(*int32)(unsafe.Add(a, uint32(B)))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+16))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	h = aC + 16
	goto e
}
func Fn5208(m *base.Module, l0 int32) {
	b := m.StepsLeft
	a := m.M
	var aA, aB, y, aC, O, P, aD, Q, aE, aF, aG, o, z, aH, R, aI int32
	var S, T, aJ, U, A, aK, V, p, d, B, e, aL, aM, f, W, i int32
	var X, Y, l, Z, q, C, aa, ab, aN, aO, aP, ac, aQ, aR, ad, aS int32
	var aT, aU, aV, D, j, r, aW, E, ae, af, ag, g, k, h, ah, s int32
	var t, n, F, ai, aj, aX, aY, aZ, ak, a0, a1, al, G, a2, a3, a4 int32
	var H, u, a5, am, a6, a7, a8, a9, I, c, v, ba, J, an, ao, ap int32
	var aq, bb, bc, bd, be, ar, bf, bg, as, K, L, at, bh, bi, bj, N int32
	var w, bk, au, bl, av, x, aw, ax, bm, bn, bo, ay, bp, bq, az, br int32
	var bs, bt int64
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if aA != 0 {
		goto k
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if aB&8 != 0 {
		goto a
	}
	y = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = y
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	O = aC << 2
	P = y - O
	if P == y {
		goto l
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	base.MemoryFill(m, aD+O, int32(255), P)
l:
	Q = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = Q
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+10)))
	if aE == Q {
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, _consts[224]))
	aG = *(*int32)(unsafe.Add(a, _consts[225]))
	o = aG
	z = aF * 12
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if z == 0 {
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(o)))
	if aH != l0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(o+4))) = 0
n:
	o = o + 12
	z = z + -12
	goto m
a:
	m.StepsLeft = b
	return
k:
	R = 0
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	S = aI << 2
	T = R - S
	if T == R {
		goto o
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	base.MemoryFill(m, aJ+S, int32(255), T)
o:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	A = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if A == aK {
		goto p
	}
	V = 0
	p = V
	d = V
	B = A
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e = U + p
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(e+8))))
	if aL != 0 {
		goto r
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+10)))
	if aM != 0 {
		goto s
	}
	f = e
	W = e
	i = d
	X = B
	Y = d
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = W
	Z = Y
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = Z + 1
	if uint32(X) <= uint32(q) {
		L = i
		goto b
	}
	C = l + 24
	aa = *(*int32)(unsafe.Add(a, uint32(l+32)))
	if aa == 0 {
		l = C
		Z = q
		goto u
	}
	bs = *(*int64)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = aa
	*(*int64)(unsafe.Add(a, uint32(f))) = bs
	ab = *(*int32)(unsafe.Add(a, uint32(l+40)))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = ab
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aO = *(*int32)(unsafe.Add(a, uint32(l+44)))
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ac = (aN | ab) << 2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP+ac)))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(aR+ac))) = i * 24
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if uint32(ad) <= uint32(i) {
		goto c
	}
	if uint32(q) < uint32(ad) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = i
c:
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	f = f + 24
	W = C
	i = i + 1
	X = aS
	Y = q
	goto t
p:
	av = 0
	x = av
	aw = av
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ax = U + x
	bm = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bn = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bo = *(*int32)(unsafe.Add(a, uint32(ax+16)))
	ay = (bn | bo) << 2
	bp = *(*int32)(unsafe.Add(a, uint32(bm+ay)))
	*(*int32)(unsafe.Add(a, uint32(ax+12))) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(bq+ay))) = x
	az = aw + 1
	br = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(az) < uint32(br) {
		x = x + 24
		aw = az
		goto v
	}
	goto a
d:
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+10)))
	if bh == 0 {
		goto a
	}
	bi = *(*int32)(unsafe.Add(a, _consts[224]))
	bj = *(*int32)(unsafe.Add(a, _consts[225]))
	N = bi * 12
	w = bj
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if N == 0 {
		goto a
	}
	bk = *(*int32)(unsafe.Add(a, uint32(w)))
	if bk != l0 {
		goto e
	}
	au = w + 4
	bl = *(*int32)(unsafe.Add(a, uint32(au)))
	if bl != A {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = at
e:
	N = N + -12
	w = w + 12
	goto w
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = L
	at = L
	goto d
r:
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	be = *(*int32)(unsafe.Add(a, uint32(e+16)))
	ar = (bd | be) << 2
	bf = *(*int32)(unsafe.Add(a, uint32(bc+ar)))
	*(*int32)(unsafe.Add(a, uint32(e+12))) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(bg+ar))) = p
	as = d + 1
	K = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(as) < uint32(K) {
		p = p + 24
		d = as
		B = K
		goto q
	}
	at = K
	goto d
s:
	aT = *(*int32)(unsafe.Add(a, _consts[224]))
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aV = *(*int32)(unsafe.Add(a, _consts[225]))
	D = aT * 12
	j = aU
	r = aV
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if D == 0 {
		goto y
	}
	aW = *(*int32)(unsafe.Add(a, uint32(r)))
	if aW != l0 {
		ag = j
		goto z
	}
	E = *(*int32)(unsafe.Add(a, uint32(r+4)))
	if uint32(E) < uint32(j) {
		goto A
	}
	ae = j
B:
	if uint32(E) < uint32(d+1) {
		goto C
	}
	af = ae
D:
	ag = af
z:
	D = D + -12
	j = ag
	r = r + 12
	goto x
y:
	g = e
	k = e
	h = d
	ah = B
	s = d
	t = j
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = s + 1
	if uint32(ah) <= uint32(n) {
		L = h
		goto b
	}
	F = k + 24
	ai = *(*int32)(unsafe.Add(a, uint32(k+32)))
	if ai == 0 {
		k = F
		s = n
		goto f
	}
	bt = *(*int64)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = ai
	*(*int64)(unsafe.Add(a, uint32(g))) = bt
	aj = *(*int32)(unsafe.Add(a, uint32(k+40)))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = aj
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aY = *(*int32)(unsafe.Add(a, uint32(k+44)))
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ak = (aX | aj) << 2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ+ak)))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(a1+ak))) = h * 24
	al = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if uint32(al) <= uint32(h) {
		goto g
	}
	if uint32(n) < uint32(al) {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = h
g:
	if uint32(n) < uint32(t) {
		aq = t
		goto h
	}
	G = t
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+10)))
	if a2 == 0 {
		goto i
	}
	a3 = *(*int32)(unsafe.Add(a, _consts[224]))
	a4 = *(*int32)(unsafe.Add(a, _consts[225]))
	H = a3 * 12
	u = a4
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if H == 0 {
		goto i
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(u)))
	if a5 != l0 {
		goto j
	}
	am = u + 4
	a6 = *(*int32)(unsafe.Add(a, uint32(am)))
	if a6 != G {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = h
j:
	H = H + -12
	u = u + 12
	goto F
A:
	ae = E
	goto B
C:
	af = j
	goto D
h:
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	g = g + 24
	k = F
	h = h + 1
	ah = bb
	s = n
	t = aq
	goto f
G:
	aq = c
	goto h
i:
	a7 = *(*int32)(unsafe.Add(a, _consts[224]))
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	a9 = *(*int32)(unsafe.Add(a, _consts[225]))
	I = a7 * 12
	c = a8
	v = a9
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if I == 0 {
		goto I
	}
	ba = *(*int32)(unsafe.Add(a, uint32(v)))
	if ba != l0 {
		ap = c
		goto J
	}
	J = *(*int32)(unsafe.Add(a, uint32(v+4)))
	if uint32(J) < uint32(c) {
		goto K
	}
	an = c
L:
	if uint32(J) < uint32(G+1) {
		goto M
	}
	ao = an
N:
	ap = ao
J:
	I = I + -12
	c = ap
	v = v + 12
	goto H
I:
	if uint32(c) <= uint32(s+0) {
		G = c
		goto E
	}
	goto G
K:
	an = J
	goto L
M:
	ao = c
	goto N
	goto a
}
func Fn5249(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, aj, j, d, n, k, e, E, f, ak, al, am, an, ao, ap, aq int32
	var ar, i, as, F, o, at, G, p, au, H, q, av, I, r, aw, J int32
	var s, ax, K, L, ay, t, N, az, O, u, P, v, c, aA, g, aB int32
	var w, x, y, Q, R, S, T, U, z, V, aC, W, aD, X, Y, aE int32
	var aF, aG, aH, Z, aa, ab, aI, h, A, aJ, aK, ac, ad, aL, aM, aN int32
	var B, l, aO, ae, af, ag, aP, aQ, ah, aR, aS, ai, C int32
	var aT int64
	D = 0
	aj = m.G0
	j = aj - 16
	m.G0 = j
	d = 5381
	n = D
	k = D
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e = l1 + n
	E = l2 + k
	if !(uint32(E) < 8) {
		f = 33
		ak = int32(*(*int8)(unsafe.Add(a, uint32(e))))
		al = int32(*(*int8)(unsafe.Add(a, uint32(e+1))))
		am = int32(*(*int8)(unsafe.Add(a, uint32(e+2))))
		an = int32(*(*int8)(unsafe.Add(a, uint32(e+3))))
		ao = int32(*(*int8)(unsafe.Add(a, uint32(e+4))))
		ap = int32(*(*int8)(unsafe.Add(a, uint32(e+5))))
		aq = int32(*(*int8)(unsafe.Add(a, uint32(e+6))))
		ar = int32(*(*int8)(unsafe.Add(a, uint32(e+7))))
		d = (((((((d*f+ak)*f+al)*f+am)*f+an)*f+ao)*f+ap)*f+aq)*f + ar
		n = n + 8
		k = k + -8
		goto l
	}
	i = l1 - k
	switch E {
	default:
		t = d
	case 1:
		goto m
	case 2:
		J = d
		s = i
		goto e
	case 3:
		goto n
	case 4:
		H = d
		q = i
		goto f
	case 5:
		goto o
	case 6:
		F = d
		o = i
		goto g
	case 7:
		goto p
	}
q:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	az = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	O = N + (t|az)<<2
	u = 0
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	P = -1
	v = *(*int32)(unsafe.Add(a, uint32(O)))
	if v == P {
		C = P
		goto b
	}
	c = N + v
	aA = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if aA != t|-2147483648 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if g == 0 {
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if aB != l2 {
		goto a
	}
	w = 0
	if l2 == w {
		z = w
		goto h
	}
	x = g + 16
	y = l1
	Q = l2
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if R != S {
		goto t
	}
	T = 1
	U = Q + -1
	if U != 0 {
		x = x + T
		y = y + T
		Q = U
		goto s
	}
	z = w
h:
	if z != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if V&64 != 0 {
		goto c
	}
	aC = *(*int32)(unsafe.Add(a, uint32(g)))
	W = aC + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = W
	if W != 0 {
		goto c
	}
	if V&128 == 0 {
		goto u
	}
	m.StepsLeft = b - 1
	Fn7239(m, g)
	a = m.M
	b = m.StepsLeft
c:
	X = 0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = X
	Y = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if u == X {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = Y
w:
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	Z = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = aH + Z
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ab = aa + Z
	aI = base.I32_div_u_s(v, int32(24))
	if ab != aI {
		goto d
	}
	h = ab
	A = aa*24 + -40
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = h
	if h == 0 {
		goto y
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(aJ+A))))
	if aK == 0 {
		h = h + -1
		A = A + -24
		goto x
	}
y:
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if uint32(ac) < uint32(h) {
		goto z
	}
	ad = h
A:
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = ad
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+10)))
	if aL == 0 {
		goto d
	}
	aM = *(*int32)(unsafe.Add(a, _consts[224]))
	aN = *(*int32)(unsafe.Add(a, _consts[225]))
	B = aM * 12
	l = aN
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if B == 0 {
		goto d
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l)))
	if aO != l0 {
		goto C
	}
	ae = l + 4
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	if uint32(af) < uint32(h) {
		goto D
	}
	ag = h
E:
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag
C:
	B = B + -12
	l = l + 12
	goto B
i:
	ay = int32(*(*int8)(unsafe.Add(a, uint32(L))))
	t = K*33 + ay
	goto q
e:
	ax = int32(*(*int8)(unsafe.Add(a, uint32(s))))
	K = J*33 + ax
	L = s + 1
	goto i
j:
	aw = int32(*(*int8)(unsafe.Add(a, uint32(r))))
	J = I*33 + aw
	s = r + 1
	goto e
f:
	av = int32(*(*int8)(unsafe.Add(a, uint32(q))))
	I = H*33 + av
	r = q + 1
	goto j
k:
	au = int32(*(*int8)(unsafe.Add(a, uint32(p))))
	H = G*33 + au
	q = p + 1
	goto f
g:
	at = int32(*(*int8)(unsafe.Add(a, uint32(o))))
	G = F*33 + at
	p = o + 1
	goto k
p:
	as = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	F = d*33 + as
	o = l1 - k + 1
	goto g
m:
	K = d
	L = i
	goto i
n:
	I = d
	r = i
	goto j
o:
	G = d
	p = i
	goto k
b:
	m.G0 = j + 16
	m.StepsLeft = b
	return C
F:
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ai
	C = ai
	goto b
a:
	O = c + 12
	u = c
	goto r
t:
	z = R - S
	goto h
u:
	m.StepsLeft = b - 1
	Fn5416(m, g)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD == 0 {
		goto c
	}
G:
	m.StepsLeft = b
	return 0
v:
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aG = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(aE+(aF|aG)<<2))) = Y
	goto w
d:
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if aP == 0 {
		goto F
	}
	aT = *(*int64)(unsafe.Add(a, uint32(c)))
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = aQ
	*(*int64)(unsafe.Add(a, uint32(j))) = aT
	ah = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ah
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	m.StepsLeft = b - 1
	m.T0[aR].(func(*base.Module, int32))(m, j)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto G
	}
	C = ah
	goto b
z:
	ad = ac
	goto A
D:
	ag = af
	goto E
}
func Fn5278(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, W, X, Y, k, y, z, c, l, n, f, o, A, Z, p, q int32
	var aa, B, ab, C, D, r, s, e, ac, ad, E, t, ae, F, af, G int32
	var H, ag, ah, u, I, ai, J, g, v, aj, w, d, K, ak, L, al int32
	var am, N, an, O, ao, ap, aq, ar, P, as, Q, at, au, av, aw, ax int32
	var R, S, T, ay, h, x, i, az, U, aA, aB, aC, aD, V, aE int32
	var aF, aG, aH, aI int64
	j = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if 1 < uint32(j) {
		goto f
	}
	if l3&base.B2i32(j == 1) == 0 {
		goto b
	}
f:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if W&4 == 0 {
		k = j
		goto g
	}
	m.StepsLeft = b - 1
	Fn5207(m, l0)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	k = Y
g:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if y == k {
		goto h
	}
	z = 0
	c = z
	l = y
	n = 8
	f = z
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(l) <= uint32(f) {
		goto j
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	A = o + n
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if Z == 0 {
		C = c
		D = l
		goto k
	}
	if f == c {
		B = o
		goto l
	}
	p = o + c*24
	q = A + -8
	aF = *(*int64)(unsafe.Add(a, uint32(q)+16))
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(q)+8))
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(p))) = aH
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	B = aa
l:
	*(*int32)(unsafe.Add(a, uint32(B+c*24)+12)) = c
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	C = c + 1
	D = ab
k:
	c = C
	l = D
	n = n + 24
	f = f + 1
	goto i
b:
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
d:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if ae&4 != 0 {
		u = E
		goto m
	}
	F = 0
	af = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	G = af << 2
	H = F - G
	if H == F {
		goto n
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	base.MemoryFill(m, ag+G, int32(255), H)
n:
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	u = ah
m:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if l3 == 0 {
		goto o
	}
	m.StepsLeft = b - 1
	m.T0[l1].(func(*base.Module, int32, int32, int32, int32, int32))(m, I, u, 24, l2, 2698)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	J = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = J
	g = J
	v = 20
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if t == g {
		goto q
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	w = aj + v
	*(*int32)(unsafe.Add(a, uint32(w+-4))) = g
	d = *(*int32)(unsafe.Add(a, uint32(w)))
	if d == 0 {
		goto r
	}
	K = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if K&64 != 0 {
		goto c
	}
	ak = *(*int32)(unsafe.Add(a, uint32(d)))
	L = ak + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = L
	if L != 0 {
		goto c
	}
	if K&128 == 0 {
		goto s
	}
	m.StepsLeft = b - 1
	Fn7239(m, d)
	a = m.M
	b = m.StepsLeft
c:
	*(*int32)(unsafe.Add(a, uint32(w))) = 0
r:
	g = g + 1
	v = v + 24
	goto p
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = c
	E = c
	t = c
	goto d
h:
	r = k
	s = 12
	e = 0
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(r) <= uint32(e) {
		E = r
		t = e
		goto d
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(ac+s))) = e
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	r = ad
	s = s + 24
	e = e + 1
	goto t
u:
	m.StepsLeft = b - 1
	Fn5208(m, l0)
	a = m.M
	b = m.StepsLeft
	goto b
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = t
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if aq&4 != 0 {
		goto b
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	P = ar<<4 | 8
	as = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if at&128 == 0 {
		goto v
	}
	m.StepsLeft = b - 1
	au = Fn5420(m, P)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	R = au
w:
	S = Q + as<<2
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = -2
	T = R + 8
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = T
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ay | 20
	h = Q
	x = 0
	i = T
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	az = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(az) <= uint32(x) {
		goto y
	}
	aI = *(*int64)(unsafe.Add(a, uint32(h)))
	U = 8
	aA = *(*int32)(unsafe.Add(a, uint32(h+U)))
	*(*int32)(unsafe.Add(a, uint32(i+U))) = aA
	*(*int64)(unsafe.Add(a, uint32(i))) = aI
	h = h + 24
	x = x + 1
	i = i + 16
	goto x
o:
	am = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if am&4 != 0 {
		goto z
	}
	N = 376
A:
	m.StepsLeft = b - 1
	m.T0[l1].(func(*base.Module, int32, int32, int32, int32, int32))(m, I, u, 24, l2, N)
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
		goto u
	}
	m.StepsLeft = b - 1
	Fn5207(m, l0)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	m.StepsLeft = b
	return
s:
	m.StepsLeft = b - 1
	Fn5416(m, d)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto c
z:
	N = 2699
	goto A
v:
	m.StepsLeft = b - 1
	aw = Fn5415(m, P)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	R = aw
	goto w
y:
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if aB&128 == 0 {
		goto B
	}
	m.StepsLeft = b - 1
	Fn7239(m, S)
	a = m.M
	b = m.StepsLeft
e:
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	V = -1
	*(*int32)(unsafe.Add(a, uint32(aD+-8))) = V
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(aE+-4))) = V
	m.StepsLeft = b
	return
B:
	m.StepsLeft = b - 1
	Fn5416(m, S)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn5308(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var n, aX, ac, aY, r, c, f, aZ, a0, ad, a1, a2, a3, a4, a5, o int32
	var C, a6, s, i, a7, a8, a9, ba, D, E, F, ae, af, bb, ag, G int32
	var t, H, I, ah, bc, ai, aj, ak, J, bd, al, be, am, an, ao, ap int32
	var bf, d, g, u, bg, bh, aq, bi, bj, bk, bl, bm, p, K, bn, v int32
	var j, bo, bp, bq, br, L, N, O, ar, as, bs, at, P, w, Q, R int32
	var au, bt, av, aw, ax, S, ay, bu, az, aA, aB, aC, bv, e, bw, x int32
	var aD, bx, by, aE, bz, bA, bB, bC, bD, q, T, bE, y, k, bF, bG int32
	var bH, bI, U, V, W, aF, aG, bJ, aH, X, z, Y, Z, aI, bK, aJ int32
	var aK, aL, aa, aM, bL, aN, aO, aP, aQ, bM, h, aR, aS, ab, aT, aU int32
	var A, aV, B, aW, l int32
	n = 1612824704
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+25)))
	if aX != 0 {
		l = n
		goto d
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if ac == 2 {
		goto i
	}
	if l1 == 0 {
		l = n
		goto d
	}
	if ac == 3 {
		goto e
	}
	l = n
d:
	m.StepsLeft = b
	return l
e:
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
	ad = 0
k:
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(r)+25)))
	if a1 != 1 {
		goto l
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+7)))
	if a2&2 == 0 {
		goto m
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	o = a3
n:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	switch C + -7 {
	case 0:
		goto o
	default:
	case 4:
		d = -521143298
		g = f
		goto a
	}
	al = int32(1) << (uint(C) % 32)
	be = int32(*(*uint8)(unsafe.Add(a, uint32(o)+9)))
	if be != 0 {
		d = al
		g = f
		goto a
	}
	if C == 6 {
		goto p
	}
	am = al
q:
	d = am
	g = f
a:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if g != 0 {
		goto r
	}
	aq = 0
s:
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(u)+25)))
	if bi != 1 {
		goto t
	}
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(c)+7)))
	if bj&2 == 0 {
		goto u
	}
	bk = *(*int32)(unsafe.Add(a, uint32(u)+4))
	p = bk
v:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	switch K + -7 {
	case 0:
		goto w
	default:
	case 4:
		e = -521143298
		goto b
	}
	ay = int32(1) << (uint(K) % 32)
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(p)+9)))
	if bu != 0 {
		e = ay
		goto b
	}
	if K == 6 {
		goto x
	}
	az = ay
y:
	e = az
b:
	bw = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if bw != 3 {
		aR = 0
		goto z
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if aD != 0 {
		goto A
	}
	aE = 0
B:
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(x)+25)))
	if bz != 1 {
		goto C
	}
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(c)+7)))
	if bA&2 == 0 {
		goto D
	}
	bB = *(*int32)(unsafe.Add(a, uint32(x)+4))
	q = bB
E:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(q)+8)))
	switch T + -7 {
	case 0:
		goto F
	default:
	case 4:
		h = -521143298
		goto c
	}
	aM = int32(1) << (uint(T) % 32)
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(q)+9)))
	if bL != 0 {
		h = aM
		goto c
	}
	if T == 6 {
		goto G
	}
	aN = aM
H:
	h = aN
c:
	aR = base.B2i32(h&96 != 0)
z:
	if e&64 != 0 {
		goto I
	}
	aS = 1073741952
J:
	if d&64 != 0 {
		goto K
	}
	ab = 1073741952
L:
	aT = ab | 32768
	if aR&1 != 0 {
		goto M
	}
	aU = ab
N:
	if (d|e)&96 != 0 {
		goto O
	}
	A = aU
P:
	if e&991 != 0 {
		goto Q
	}
	aV = A
R:
	if d&991 != 0 {
		goto S
	}
	B = A
T:
	if B&114688 != 0 {
		goto U
	}
	aW = B
V:
	l = aW
	goto d
i:
	if l1 == 0 {
		l = n
		goto d
	}
	goto e
j:
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+64))
	a0 = base.I32_div_s(r-aZ, int32(28))
	ad = f + a0*36
	goto k
l:
	an = -486539265
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if ao == 0 {
		d = an
		g = f
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(ad)))
	if ap < 0 {
		d = an
		g = f
		goto a
	}
	bf = *(*int32)(unsafe.Add(a, uint32(ao+ap*24)))
	d = bf
	g = f
	goto a
m:
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+120))
	a5 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	o = a4 + a5<<4
	goto n
o:
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(o)+9)))
	if a6 != 0 {
		goto W
	}
	s = -2147483520
X:
	i = *(*int32)(unsafe.Add(a, uint32(o)))
	a7 = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if a7 != 0 {
		goto Y
	}
	J = s | 536870912
f:
	bd = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	d = J
	g = bd
	goto a
W:
	s = -1073741696
	goto X
Y:
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if a8&4 == 0 {
		goto Z
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(i)+20))
	ba = *(*int32)(unsafe.Add(a, uint32(i)+16))
	D = a9 << 4
	E = s | 2097152
	F = ba
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if D == 0 {
		J = E
		goto f
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(F)+8)))
	if ae != 0 {
		goto ab
	}
	af = 0
ac:
	D = D + -16
	E = af | E
	F = F + 16
	goto aa
Z:
	bb = *(*int32)(unsafe.Add(a, uint32(i)+20))
	ag = *(*int32)(unsafe.Add(a, uint32(i)+16))
	G = bb * 24
	t = s
	H = ag
	I = ag + 20
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if G == 0 {
		J = t
		goto f
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(H)+8)))
	if ah == 0 {
		aj = t
		goto ae
	}
	bc = *(*int32)(unsafe.Add(a, uint32(I)))
	if bc != 0 {
		goto af
	}
	ai = 4194304
ag:
	aj = int32(int64(int32(1024)<<(uint(ah)%32))|int64(ai)) | t
ae:
	ak = 24
	G = G + -24
	t = aj
	H = H + ak
	I = I + ak
	goto ad
ab:
	af = int32(1024) << (uint(ae) % 32)
	goto ac
af:
	ai = 8388608
	goto ag
p:
	am = -2147483584
	goto q
r:
	bg = *(*int32)(unsafe.Add(a, uint32(c)+64))
	bh = base.I32_div_s(u-bg, int32(28))
	aq = g + bh*36
	goto s
t:
	aA = -486539265
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if aB == 0 {
		e = aA
		goto b
	}
	aC = *(*int32)(unsafe.Add(a, uint32(aq)))
	if aC < 0 {
		e = aA
		goto b
	}
	bv = *(*int32)(unsafe.Add(a, uint32(aB+aC*24)))
	e = bv
	goto b
u:
	bl = *(*int32)(unsafe.Add(a, uint32(c)+120))
	bm = *(*int32)(unsafe.Add(a, uint32(u)+4))
	p = bl + bm<<4
	goto v
w:
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(p)+9)))
	if bn != 0 {
		goto ah
	}
	v = -2147483520
ai:
	j = *(*int32)(unsafe.Add(a, uint32(p)))
	bo = *(*int32)(unsafe.Add(a, uint32(j)+24))
	if bo != 0 {
		goto aj
	}
	S = v | 536870912
g:
	e = S
	goto b
ah:
	v = -1073741696
	goto ai
aj:
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if bp&4 == 0 {
		goto ak
	}
	bq = *(*int32)(unsafe.Add(a, uint32(j)+20))
	br = *(*int32)(unsafe.Add(a, uint32(j)+16))
	L = bq << 4
	N = v | 2097152
	O = br
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if L == 0 {
		S = N
		goto g
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(O)+8)))
	if ar != 0 {
		goto am
	}
	as = 0
an:
	L = L + -16
	N = as | N
	O = O + 16
	goto al
ak:
	bs = *(*int32)(unsafe.Add(a, uint32(j)+20))
	at = *(*int32)(unsafe.Add(a, uint32(j)+16))
	P = bs * 24
	w = v
	Q = at
	R = at + 20
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if P == 0 {
		S = w
		goto g
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+8)))
	if au == 0 {
		aw = w
		goto ap
	}
	bt = *(*int32)(unsafe.Add(a, uint32(R)))
	if bt != 0 {
		goto aq
	}
	av = 4194304
ar:
	aw = int32(int64(int32(1024)<<(uint(au)%32))|int64(av)) | w
ap:
	ax = 24
	P = P + -24
	w = aw
	Q = Q + ax
	R = R + ax
	goto ao
am:
	as = int32(1024) << (uint(ar) % 32)
	goto an
aq:
	av = 8388608
	goto ar
x:
	az = -2147483584
	goto y
A:
	bx = *(*int32)(unsafe.Add(a, uint32(c)+64))
	by = base.I32_div_s(x-bx, int32(28))
	aE = aD + by*36
	goto B
C:
	aO = -486539265
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if aP == 0 {
		h = aO
		goto c
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(aE)))
	if aQ < 0 {
		h = aO
		goto c
	}
	bM = *(*int32)(unsafe.Add(a, uint32(aP+aQ*24)))
	h = bM
	goto c
D:
	bC = *(*int32)(unsafe.Add(a, uint32(c)+120))
	bD = *(*int32)(unsafe.Add(a, uint32(x)+4))
	q = bC + bD<<4
	goto E
F:
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(q)+9)))
	if bE != 0 {
		goto as
	}
	y = -2147483520
at:
	k = *(*int32)(unsafe.Add(a, uint32(q)))
	bF = *(*int32)(unsafe.Add(a, uint32(k)+24))
	if bF != 0 {
		goto au
	}
	aa = y | 536870912
h:
	h = aa
	goto c
as:
	y = -1073741696
	goto at
au:
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if bG&4 == 0 {
		goto av
	}
	bH = *(*int32)(unsafe.Add(a, uint32(k)+20))
	bI = *(*int32)(unsafe.Add(a, uint32(k)+16))
	U = bH << 4
	V = y | 2097152
	W = bI
aw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if U == 0 {
		aa = V
		goto h
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(W)+8)))
	if aF != 0 {
		goto ax
	}
	aG = 0
ay:
	U = U + -16
	V = aG | V
	W = W + 16
	goto aw
av:
	bJ = *(*int32)(unsafe.Add(a, uint32(k)+20))
	aH = *(*int32)(unsafe.Add(a, uint32(k)+16))
	X = bJ * 24
	z = y
	Y = aH
	Z = aH + 20
az:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if X == 0 {
		aa = z
		goto h
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+8)))
	if aI == 0 {
		aK = z
		goto aA
	}
	bK = *(*int32)(unsafe.Add(a, uint32(Z)))
	if bK != 0 {
		goto aB
	}
	aJ = 4194304
aC:
	aK = int32(int64(int32(1024)<<(uint(aI)%32))|int64(aJ)) | z
aA:
	aL = 24
	X = X + -24
	z = aK
	Y = Y + aL
	Z = Z + aL
	goto az
ax:
	aG = int32(1024) << (uint(aF) % 32)
	goto ay
aB:
	aJ = 8388608
	goto aC
G:
	aN = -2147483584
	goto H
I:
	aS = 1073856640
	goto J
K:
	ab = aS
	goto L
M:
	aU = aT
	goto N
O:
	A = aT
	goto P
Q:
	aV = A | 16384
	goto R
S:
	B = aV
	goto T
U:
	aW = B | 2097152
	goto V
}
func Fn5371(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, D, j, E, F, k, d, h, G, H, o, p, q, I, J, K int32
	var L, N, O, r, s, P, Q, R, S, e, T, U, V, W, t, X int32
	var f, u, Y, Z, aa, ab, ac, l, ad, ae, af, ag, ah, ai, v, i int32
	var aj, ak, al, w, g, x, c, n, am, y, an, ao int32
	var ap, z, A, aq float64
	var B int64
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	if C == 0 {
		goto f
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+200))
	if D != 2724 {
		goto c
	}
	if l2 == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	E = *(*int32)(unsafe.Add(a, uint32(j)+20))
	F = *(*int32)(unsafe.Add(a, uint32(j)+16))
	k = E
	d = F
	h = 0
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if k == 0 {
		goto d
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if G&4 == 0 {
		goto h
	}
	o = h
	p = h + 1
	q = d + 16
i:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if I != 0 {
		m.StepsLeft = b - 1
		Fn7239(m, o<<3)
		a = m.M
		b = m.StepsLeft
	}
	k = k + -1
	d = q
	h = p
	goto g
b:
	m.StepsLeft = b
	return
f:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	*(*int32)(unsafe.Add(a, uint32(l0)+156)) = 0
	e = S
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if e == 0 {
		goto k
	}
	T = *(*int32)(unsafe.Add(a, uint32(e)+8))
	U = *(*int32)(unsafe.Add(a, uint32(e)))
	V = *(*int32)(unsafe.Add(a, uint32(e)+4))
	m.StepsLeft = b - 1
	Fn5370(m, l0, U, V)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	e = T
	goto j
c:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+216))
	if l1 == 0 {
		goto l
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+204))
	m.StepsLeft = b - 1
	m.T0[P].(func(*base.Module, int32))(m, l0)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
l:
	if s == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	m.T0[s].(func(*base.Module, int32, int32))(m, l1, l2)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	m.StepsLeft = b
	return
d:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	m.StepsLeft = b - 1
	Fn5254(m, J)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if l1 == 0 {
		goto m
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	m.StepsLeft = b - 1
	Fn5251(m, L)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	m.StepsLeft = b - 1
	Fn7239(m, O)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+204)) = 2725
m:
	r = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+140)) = r
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = r
	goto c
h:
	H = *(*int32)(unsafe.Add(a, uint32(d)+16))
	o = H
	p = h
	q = d + 24
	goto i
a:
	m.StepsLeft = b
	return
k:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	X = *(*int32)(unsafe.Add(a, uint32(t)+4))
	f = X
	u = t
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if f != u {
		Y = *(*int32)(unsafe.Add(a, uint32(f)+4))
		Z = *(*int32)(unsafe.Add(a, uint32(l0)+164))
		*(*int32)(unsafe.Add(a, uint32(f)+4)) = Z
		*(*int32)(unsafe.Add(a, uint32(l0)+164)) = f
		aa = *(*int32)(unsafe.Add(a, uint32(l0)+168))
		*(*int32)(unsafe.Add(a, uint32(l0)+168)) = aa + -1
		ab = *(*int32)(unsafe.Add(a, uint32(l0)+176))
		*(*int32)(unsafe.Add(a, uint32(l0)+176)) = ab + 1
		ac = *(*int32)(unsafe.Add(a, uint32(l0)+160))
		f = Y
		u = ac
		goto n
	}
	if l1 == 0 {
		goto o
	}
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	if l == 0 {
		goto q
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = ad
	m.StepsLeft = b - 1
	Fn5370(m, l0, l, 2097152)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto p
o:
	ap = *(*float64)(unsafe.Add(a, uint32(l0)+184))
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	z = base.F64_mul(base.F64_add(ap, base.F64_convert_i32_s(ah)), float64(0.5))
	*(*float64)(unsafe.Add(a, uint32(l0)+184)) = z
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	v = ai
	A = z
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	if base.F64_gt(base.F64_add(base.F64_convert_i32_s(v), float64(0.9)), A) == 0 {
		goto e
	}
	if i == 0 {
		goto e
	}
	aj = *(*int32)(unsafe.Add(a, uint32(i)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = aj
	m.StepsLeft = b - 1
	Fn5370(m, l0, i, 2097152)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	w = al + -1
	*(*int32)(unsafe.Add(a, uint32(l0)+176)) = w
	aq = *(*float64)(unsafe.Add(a, uint32(l0)+184))
	v = w
	A = aq
	goto r
q:
	af = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	m.StepsLeft = b - 1
	Fn5370(m, l0, af, 2097152)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	m.StepsLeft = b
	return
e:
	g = i
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if g != 0 {
		x = *(*int32)(unsafe.Add(a, uint32(g)+4))
		base.MemoryFill(m, g, int32(0), int32(2464))
		*(*int32)(unsafe.Add(a, uint32(g)+4)) = x
		g = x
		goto s
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	n = 0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = n
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = 4294967807
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 64
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c
	B = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = B
	base.MemoryFill(m, l0+20, n, int32(120))
	*(*int64)(unsafe.Add(a, uint32(l0)+192)) = B
	*(*int64)(unsafe.Add(a, uint32(l0)+168)) = 4294967297
	am = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	y = am<<21 + 2097152
	*(*int32)(unsafe.Add(a, uint32(l0)+144)) = y
	*(*int32)(unsafe.Add(a, uint32(l0)+140)) = y
	base.MemoryFill(m, c+352, n, int32(2112))
	*(*int32)(unsafe.Add(a, uint32(c)+416)) = 1073741825
	*(*int32)(unsafe.Add(a, uint32(c)+352)) = 1
	an = *(*int32)(unsafe.Add(a, _consts[226]))
	m.StepsLeft = b - 1
	m.T0[an].(func(*base.Module, int32, int32, int32))(m, l0+240, l0+16, 4)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn5671(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	a := m.M
	var aL, c, H, I, J, K, h, aM, n, L, g, N, O, P, o, Q int32
	var p, R, S, T, q, U, i, V, r, W, j, X, Y, Z, s, aa int32
	var ab, ac, d, ad, t, ae, u, af, v, ag, w, ah, x, ai, y, aj int32
	var ak, al, z, am, an, ao, e, ap, k, aq, A, ar, B, as, C, at int32
	var D, au, av, aw, E, ax, F, ay, az, aA, l, aB, G, aC, f, aD int32
	var aN, aE, aO, aH, aP, aQ, aR, aS, aT, aU, aV, aF, aW, aI, aX, aY int32
	var aZ, a0, a1, a2, a3, aG, a4, aJ, a5, a6, a7, a8, a9, ba, bb, aK int32
	var bc, bd, be, bf, bg int32
	aL = m.G0
	c = aL - 64
	m.G0 = c
	H = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	I = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	J = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	K = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = 0
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		if h == 64 {
			break
		}
		aM = *(*int32)(unsafe.Add(a, uint32(l1+h)))
		*(*int32)(unsafe.Add(a, uint32(c+h))) = aM
		h = h + 4
		continue
		break
	}
	L = H
	N = -16
	P = K
	Q = J
	R = I
	T = K
	U = J
	V = I
	W = H
	n = L
	g = N
	O = P
	o = Q
	p = R
	S = T
	q = U
	i = V
	r = W
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		if g != 0 {
			bb = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[227]))))
			aK = 2
			bc = *(*int32)(unsafe.Add(a, uint32(c+bb<<(uint(aK)%32))))
			bd = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[228]))))
			be = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[229]))))
			bf = *(*int32)(unsafe.Add(a, uint32(c+be<<(uint(aK)%32))))
			bg = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[230]))))
			L = p
			N = g + 1
			P = n
			Q = base.I32_rotl(p^o^n+O+bc, bd)
			R = o
			T = r
			U = base.I32_rotl(S+((q^i)&r^i)+bf+1352829926, bg)
			V = q
			W = i
			n = L
			g = N
			O = P
			o = Q
			p = R
			S = T
			q = U
			i = V
			r = W
			continue
		}
		break
		break
	}
	X = n
	Z = O
	aa = o
	ac = S
	ad = 16
	ae = q
	af = r
	ag = i
	ah = p
	j = X
	Y = Z
	s = aa
	ab = ac
	d = ad
	t = ae
	u = af
	v = ag
	w = ah
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		if d != 32 {
			a3 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[231]))))
			aG = 2
			a4 = *(*int32)(unsafe.Add(a, uint32(c+a3<<(uint(aG)%32))))
			aJ = int32(uint32(d)>>(uint(aG)%32)) & 1073741820
			a5 = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[232])))
			a6 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[233]))))
			a7 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[234]))))
			a8 = *(*int32)(unsafe.Add(a, uint32(c+a7<<(uint(aG)%32))))
			a9 = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[235])))
			ba = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[236]))))
			X = w
			Z = j
			aa = base.I32_rotl((w^j)&s^j+Y+a8+a9, ba)
			ac = u
			ad = d + 1
			ae = base.I32_rotl(t|(v^-1)^u+ab+a4+a5, a6)
			af = v
			ag = t
			ah = s
			j = X
			Y = Z
			s = aa
			ab = ac
			d = ad
			t = ae
			u = af
			v = ag
			w = ah
			continue
		}
		break
		break
	}
	ai = j
	aj = v
	al = Y
	am = w
	ao = ab
	ap = 32
	aq = u
	ar = t
	as = s
	x = ai
	y = aj
	ak = al
	z = am
	an = ao
	e = ap
	k = aq
	A = ar
	B = as
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		if e != 48 {
			aV = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[231]))))
			aF = 2
			aW = *(*int32)(unsafe.Add(a, uint32(c+aV<<(uint(aF)%32))))
			aI = int32(uint32(e)>>(uint(aF)%32)) & 1073741820
			aX = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[232])))
			aY = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[233]))))
			aZ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[234]))))
			a0 = *(*int32)(unsafe.Add(a, uint32(c+aZ<<(uint(aF)%32))))
			a1 = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[235])))
			a2 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[236]))))
			ai = z
			aj = A
			al = x
			am = B
			ao = k
			ap = e + 1
			aq = y
			ar = base.I32_rotl((y^k)&A^k+an+aW+aX, aY)
			as = base.I32_rotl(B|(z^-1)^x+ak+a0+a1, a2)
			x = ai
			y = aj
			ak = al
			z = am
			an = ao
			e = ap
			k = aq
			A = ar
			B = as
			continue
		}
		break
		break
	}
	at = x
	au = A
	aw = ak
	ax = B
	ay = y
	aA = an
	aB = z
	aC = k
	aD = 48
	C = at
	D = au
	av = aw
	E = ax
	F = ay
	az = aA
	l = aB
	G = aC
	f = aD
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		if f == 64 {
			break
		}
		aN = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[231]))))
		aE = 2
		aO = *(*int32)(unsafe.Add(a, uint32(c+aN<<(uint(aE)%32))))
		aH = int32(uint32(f)>>(uint(aE)%32)) & 1073741820
		aP = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[232])))
		aQ = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[233]))))
		aR = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[234]))))
		aS = *(*int32)(unsafe.Add(a, uint32(c+aR<<(uint(aE)%32))))
		aT = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[235])))
		aU = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[236]))))
		at = l
		au = base.I32_rotl(F^D^G+az+aO+aP, aQ)
		aw = C
		ax = base.I32_rotl((E^l)&C^l+av+aS+aT, aU)
		ay = D
		aA = G
		aB = E
		aC = F
		aD = f + 1
		C = at
		D = au
		av = aw
		E = ax
		F = ay
		az = aA
		l = aB
		G = aC
		f = aD
		continue
		break
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = E + K + F
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = av + H + D
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = C + I + az
	*(*int32)(unsafe.Add(a, uint32(l0))) = l + J + G
	base.MemoryFill(m, c, int32(0), int32(64))
	m.G0 = c + 64
	m.StepsLeft = b
	return
}
func Fn5887(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, j, c, k, l, n, d, o, p, q, r, s, t, e, u, v int32
	var f, w, x, y, z, A, B, C, D, E, F, G, H, I, J, K int32
	var L, N, O, P, Q, R, S, T, U, g, V, W, X, Y, Z, aa int32
	var ab, ac, ad, ae, af, ag, h, ah, ai, aj, ak, al, am, an, ao, ap int32
	var aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = w, y, A, C, E, G, I, K, N, P, R, T, V, X, Z, ab
	_, _, _, _, _, _, _, _, _, _, _, _, _ = ad, af, ah, aj, al, an, ap, ar, at, av, ax, az, aB
	i = 0
	j = m.G0
	c = j - 336
	m.G0 = c
	base.MemoryFill(m, c+8, i, int32(328))
	k = *(*int32)(unsafe.Add(b, _consts[191]))
	m.StepsLeft = a - 1
	l = m.T0[k].(func(*base.Module, int32, int32, int32) int32)(m, 8488827, 16, 1)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+324)) = 10377888
	*(*int32)(unsafe.Add(b, uint32(c)+244)) = 10147600
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = l
	m.StepsLeft = a - 1
	d = Fn3530(m, c+8)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, _consts[237])) = d
	*(*int32)(unsafe.Add(b, uint32(d)+248)) = 2969
	p = 0
	q = *(*int32)(unsafe.Add(b, _consts[238]))
	base.MemoryFill(m, c+8, p, int32(328))
	r = *(*int32)(unsafe.Add(b, _consts[191]))
	m.StepsLeft = a - 1
	s = m.T0[r].(func(*base.Module, int32, int32, int32) int32)(m, 8451789, 13, 1)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	e = 0
	*(*int32)(unsafe.Add(b, uint32(c)+324)) = e
	*(*int32)(unsafe.Add(b, uint32(c)+244)) = 10147600
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = s
	m.StepsLeft = a - 1
	u = Fn3526(m, c+8, q, e)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, _consts[239])) = u
	f = 1
	m.StepsLeft = a - 1
	w = Fn238(m, 8530215, 12, f, f, l1)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	y = Fn238(m, 8525709, 12, 2, 1, l1)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	A = Fn238(m, 8522533, 13, 4, 1, l1)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	C = Fn238(m, 8520689, 13, 8, 1, l1)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	E = Fn238(m, 8521934, 17, 16, 1, l1)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	G = Fn238(m, 8528841, 18, 32, 1, l1)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	I = Fn238(m, 8522946, 22, 64, 1, l1)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	K = Fn238(m, 8520743, 17, 128, 1, l1)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	N = Fn238(m, 8532282, 22, 256, 1, l1)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	P = Fn238(m, 8524283, 28, 512, 1, l1)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	R = Fn238(m, 8527044, 27, 1024, 1, l1)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	T = Fn238(m, 8522440, 31, 2048, 1, l1)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	g = 1
	m.StepsLeft = a - 1
	V = Fn238(m, 8519751, 20, g, g, l1)
	b = m.M
	a = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	X = Fn238(m, 8529880, 21, 2, 1, l1)
	b = m.M
	a = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Z = Fn238(m, 8531398, 24, 1048576, 1, l1)
	b = m.M
	a = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	ab = Fn238(m, 8530963, 28, 2097152, 1, l1)
	b = m.M
	a = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	ad = Fn238(m, 8524263, 19, 4194304, 1, l1)
	b = m.M
	a = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	af = Fn238(m, 8531558, 15, 0, 1, l1)
	b = m.M
	a = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	h = 1
	m.StepsLeft = a - 1
	ah = Fn238(m, 8529228, 16, h, h, l1)
	b = m.M
	a = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	aj = Fn238(m, 8529555, 25, 2, 1, l1)
	b = m.M
	a = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	al = Fn238(m, 8525491, 20, 3, 1, l1)
	b = m.M
	a = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	an = Fn238(m, 8519897, 17, 4, 1, l1)
	b = m.M
	a = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	ap = Fn238(m, 8551233, 15, 5, 1, l1)
	b = m.M
	a = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	ar = Fn238(m, 8527091, 20, 6, 1, l1)
	b = m.M
	a = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	at = Fn238(m, 8527388, 21, 7, 1, l1)
	b = m.M
	a = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	av = Fn238(m, 8531470, 27, 8, 1, l1)
	b = m.M
	a = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	ax = Fn238(m, 8531731, 32, 9, 1, l1)
	b = m.M
	a = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	az = Fn238(m, 8552227, 16, 10, 1, l1)
	b = m.M
	a = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	aB = Fn238(m, 8527449, 26, 11, 1, l1)
	b = m.M
	a = m.StepsLeft
	aC = m.ExcPending
	if aC == 0 {
		m.G0 = c + 336
		m.StepsLeft = a
		return 0
	}
a:
	m.StepsLeft = a
	return 0
}
func Fn5997(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ab, c, s, d, t, ac, ad, u, ae, v, af, ag, ah, w, ai, aj int32
	var ak, al, j, x, am, k, y, z, A, B, C, an, ao, D, E, ap int32
	var aq, ar, F, l, G, H, I, as, at, au, J, av, aw, ax, ay, az int32
	var g, e, aA, K, L, n, o, N, O, aB, aC, P, h, Q, i, R int32
	var aD, aE, aF, aG, aH, aI, aJ, S, aK, T, aL, aM, aN, U, aO, aP int32
	var aQ, aR, p, aS, aT, aU, aV, f, V, aW, aX, q, r, W, aY, aZ int32
	var a0, X, Y, Z, aa, a1 int32
	var a2, a3 int64
	_, _, _, _ = ak, ax, aG, aU
	ab = m.G0
	c = ab - 80
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 0
	s = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(a, uint32(s+-16)))
	if d != 0 {
		goto i
	}
	t = *(*int32)(unsafe.Add(a, _consts[58]))
	if t == 0 {
		goto j
	}
	ac = *(*int32)(unsafe.Add(a, uint32(t)+16))
	ad = *(*int32)(unsafe.Add(a, _consts[240]))
	if ac == ad {
		goto b
	}
j:
	u = 0
	m.StepsLeft = b - 1
	Fn5351(m, u, 8408976, u)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
b:
	m.G0 = c + 80
	m.StepsLeft = b
	return
i:
	v = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if v&64 == 0 {
		goto k
	}
	af = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(d)+8))
	w = 16
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = ah + w
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = ag + w
	ai = 0
	aj = *(*int32)(unsafe.Add(a, _consts[240]))
	m.StepsLeft = b - 1
	ak = Fn3405(m, aj, ai, 8563084, c+48)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return
k:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if l2 == 0 {
		goto l
	}
	if j != 0 {
		goto m
	}
	x = 1
	m.StepsLeft = b - 1
	Fn3420(m, x, -1)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	k = 0
	X = x
	Y = k
	Z = k
	aa = k
n:
	m.StepsLeft = b - 1
	Fn3421(m, X, Y, 0, Z, aa)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	goto b
e:
	if G&16 == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = 0
f:
	m.StepsLeft = b - 1
	aI = Fn5938(m, d)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if S != 0 {
		goto p
	}
	T = 0
q:
	aL = *(*int32)(unsafe.Add(a, uint32(s+-12)))
	aM = *(*int32)(unsafe.Add(a, uint32(c)+56))
	m.StepsLeft = b - 1
	Fn4818(m, aI, T, aL, c+64, H, l, aM)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(c)+72)))
	if U != 0 {
		goto g
	}
	aO = *(*int32)(unsafe.Add(a, _consts[58]))
	if aO != 0 {
		goto g
	}
	aP = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(d)+8))
	p = 16
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aR + p
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aQ + p
	aS = 0
	aT = *(*int32)(unsafe.Add(a, _consts[240]))
	m.StepsLeft = b - 1
	aU = Fn3405(m, aT, aS, 8507346, c+p)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	goto b
l:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = c + 56
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = c + 60
	m.StepsLeft = b - 1
	ap = Fn3462(m, j, 8470410, c+32)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if ap == -1 {
		goto b
	}
	ar = *(*int32)(unsafe.Add(a, uint32(d)+4))
	F = 0
	l = F
	G = ar
	H = F
	goto e
m:
	y = l0 + 48
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if z == 8 {
		A = y
		goto h
	}
	if z == 1 {
		goto r
	}
	X = 9
	Y = 1
	Z = 19
	aa = y
	goto n
h:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = A
	B = j + -1
	C = 0
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+27)))
	if an&8 == C {
		D = C
		goto s
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	D = ao
s:
	if B != 0 {
		goto t
	}
	E = 0
u:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = D
	l = E
	G = v
	H = B
	goto e
r:
	A = 0
	goto h
t:
	E = l0 + 64
	goto u
o:
	I = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if I != 0 {
		goto v
	}
	as = *(*int32)(unsafe.Add(a, uint32(d)+12))
	at = *(*int32)(unsafe.Add(a, uint32(as)+4))
	au = *(*int32)(unsafe.Add(a, uint32(d)+8))
	J = 16
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = au + J
	*(*int32)(unsafe.Add(a, uint32(c))) = at + J
	av = 0
	aw = *(*int32)(unsafe.Add(a, _consts[240]))
	m.StepsLeft = b - 1
	ax = Fn3405(m, aw, av, 8409033, c)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto b
v:
	az = *(*int32)(unsafe.Add(a, uint32(I)))
	g = *(*int32)(unsafe.Add(a, uint32(az)+16))
	e = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if g == e {
		goto f
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if aA&1 == 0 {
		goto w
	}
	K = *(*int32)(unsafe.Add(a, uint32(g)+268))
	if K != 0 {
		goto x
	}
	R = 0
y:
	if R != 0 {
		goto f
	}
	if l2 != 0 {
		goto z
	}
	m.StepsLeft = b - 1
	Fn5416(m, l)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
z:
	aE = 0
	aF = *(*int32)(unsafe.Add(a, _consts[240]))
	m.StepsLeft = b - 1
	aG = Fn3385(m, aF, 8456713, aE)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto b
c:
	R = i
	goto y
w:
	P = g
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = *(*int32)(unsafe.Add(a, uint32(P)+8))
	Q = base.B2i32(h == e)
	if h == e {
		i = Q
		goto c
	}
	if h != 0 {
		P = h
		goto A
	}
	i = Q
	goto c
x:
	L = K + 1
	n = 0
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = L + -1
	N = 0
	O = base.B2i32(o != N)
	if o == N {
		i = O
		goto c
	}
	aB = *(*int32)(unsafe.Add(a, uint32(g)+284))
	aC = *(*int32)(unsafe.Add(a, uint32(aB+n)))
	if aC != e {
		L = o
		n = n + 4
		goto B
	}
	i = O
	goto c
p:
	aK = *(*int32)(unsafe.Add(a, uint32(S)))
	T = aK
	goto q
g:
	if U != 10 {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+64))
	V = *(*int32)(unsafe.Add(a, uint32(f)))
	if V != 1 {
		goto C
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(f)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = aW
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = a2
	m.StepsLeft = b - 1
	Fn5410(m, f)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
d:
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+72))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = a0
	a3 = *(*int64)(unsafe.Add(a, uint32(c)+64))
	*(*int64)(unsafe.Add(a, uint32(l1))) = a3
	goto b
C:
	*(*int32)(unsafe.Add(a, uint32(f))) = V + -1
	q = *(*int32)(unsafe.Add(a, uint32(c)+64))
	r = *(*int32)(unsafe.Add(a, uint32(q)+8))
	W = *(*int32)(unsafe.Add(a, uint32(q)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = W
	aY = *(*int32)(unsafe.Add(a, uint32(q)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = aY
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = r
	if W&65280 == 0 {
		goto d
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = aZ + 1
	goto d
}
func Fn6025(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var am, c, an, ao, ap, aq, x, y, z, ar, as, g, at, A, B, au int32
	var C, h, D, av, aw, ax, ay, i, d, E, F, G, H, az, I, aA int32
	var aB, j, J, k, aC, l, aD, K, aE, L, N, O, P, aF, aG, aH int32
	var aI, n, Q, o, aJ, p, aK, R, aL, S, T, U, V, aM, aN, aO int32
	var aP, aQ, W, aR, q, e, f, r, X, s, aS, t, aT, Y, aU, Z int32
	var aa, ab, ac, aV, aW, aX, ad, aY, u, ae, v, aZ, w, a0, af, a1 int32
	var ag, ah, ai, aj, a2, a3, a4, a5, ak, a6, al, a7 int32
	var a8 int64
	_, _, _ = aF, aM, a2
	am = m.G0
	c = am - 48
	m.G0 = c
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if an != 11 {
		goto f
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	m.StepsLeft = b - 1
	ap = Fn3466(m, l2, l1, ao)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if ap == -1 {
		goto b
	}
f:
	x = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if x&4 != 0 {
		goto g
	}
	y = 8502116
h:
	if x&1 != 0 {
		goto i
	}
	z = y
j:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+12)))
	as = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	if as&33554431 == 0 {
		goto d
	}
	a8 = *(*int64)(unsafe.Add(a, uint32(l2)+28))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = a8
	m.StepsLeft = b - 1
	g = Fn4904(m, c+40)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if g == 0 {
		goto d
	}
	d = g
	E = g + 16
	F = 0
k:
	if ar&32 != 0 {
		goto l
	}
	G = 8581403
m:
	H = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if H == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = H + 16
	m.StepsLeft = b - 1
	Fn5450(m, l0, 8572788, c+32)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
n:
	I = 16
	*(*int32)(unsafe.Add(a, uint32(c+I))) = l1 + I
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(c))) = l3
	m.StepsLeft = b - 1
	Fn5450(m, l0, 8569102, c)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	switch aB + -6 {
	case 0:
		goto o
	case 1:
		goto p
	case 2:
		goto q
	default:
	}
	m.StepsLeft = b - 1
	W = Fn5123(m, l2)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	q = W
	e = W
r:
	f = *(*int32)(unsafe.Add(a, uint32(q)+12))
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	if r == 0 {
		t = f
		goto s
	}
	X = *(*int32)(unsafe.Add(a, uint32(r)+12))
	s = X + f
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(s) < uint32(aS) {
		Z = r
		aa = s
		ab = X
		goto t
	}
	t = s
s:
	m.StepsLeft = b - 1
	Fn5447(m, l0, t)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)))
	aU = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	Z = Y
	aa = t
	ab = aU
t:
	if f == 0 {
		goto u
	}
	ac = 16
	base.MemoryCopy(m, Z+ab+ac, q+ac, f)
u:
	aV = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(aV)+12)) = aa
	if e == 0 {
		goto c
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if aW&64 != 0 {
		goto c
	}
	aX = *(*int32)(unsafe.Add(a, uint32(e)))
	ad = aX + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ad
	if ad != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn5416(m, e)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
c:
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	if u != 0 {
		goto v
	}
	w = 3
w:
	m.StepsLeft = b - 1
	Fn5447(m, l0, w)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0)))
	a1 = *(*int32)(unsafe.Add(a, uint32(af)+12))
	ag = a1
	ah = af
	ai = w
x:
	aj = ah + ag
	a2 = 0
	a3 = int32(*(*uint8)(unsafe.Add(a, _consts[241])))
	*(*uint8)(unsafe.Add(a, uint32(aj)+18)) = uint8(a3)
	a4 = int32(*(*uint16)(unsafe.Add(a, _consts[242])))
	*(*uint16)(unsafe.Add(a, uint32(aj)+16)) = uint16(a4)
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(a5)+12)) = ai
	if F != 0 {
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if ak&64 != 0 {
		goto b
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(d)))
	al = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = al
	if al != 0 {
		goto b
	}
	if ak&128 == 0 {
		goto y
	}
	m.StepsLeft = b - 1
	Fn7239(m, d)
	a = m.M
	b = m.StepsLeft
b:
	m.G0 = c + 48
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
g:
	y = 8480924
	goto h
i:
	z = 8514846
	goto j
d:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if A != 10 {
		C = l2
		h = A
		goto z
	}
	B = *(*int32)(unsafe.Add(a, uint32(l2)))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(B)+16)))
	C = B + 8
	h = au
z:
	D = h & 255
	if D != 0 {
		goto A
	}
	i = 8464064
e:
	d = 0
	E = i
	F = 1
	goto k
A:
	if D == 8 {
		av = *(*int32)(unsafe.Add(a, uint32(C)))
		aw = *(*int32)(unsafe.Add(a, uint32(av)+16))
		ax = *(*int32)(unsafe.Add(a, uint32(aw)+4))
		i = ax + 16
		goto e
	}
	m.StepsLeft = b - 1
	ay = Fn3416(m, h&255)
	a = m.M
	b = m.StepsLeft
	i = ay
	goto e
l:
	G = 8569550
	goto m
o:
	aQ = *(*int32)(unsafe.Add(a, uint32(l2)))
	q = aQ
	e = 0
	goto r
q:
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	if n != 0 {
		goto B
	}
	p = 6
C:
	m.StepsLeft = b - 1
	Fn5447(m, l0, p)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)))
	aL = *(*int32)(unsafe.Add(a, uint32(R)+12))
	S = aL
	T = R
	U = p
D:
	V = T + S
	aM = 0
	aN = int32(*(*uint16)(unsafe.Add(a, _consts[243])))
	*(*uint16)(unsafe.Add(a, uint32(V)+20)) = uint16(aN)
	aO = *(*int32)(unsafe.Add(a, _consts[244]))
	*(*int32)(unsafe.Add(a, uint32(V)+16)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(aP)+12)) = U
	goto c
p:
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	if j != 0 {
		goto E
	}
	l = 5
F:
	m.StepsLeft = b - 1
	Fn5447(m, l0, l)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)))
	aE = *(*int32)(unsafe.Add(a, uint32(K)+12))
	L = aE
	N = K
	O = l
G:
	P = N + L
	aF = 0
	aG = int32(*(*uint8)(unsafe.Add(a, _consts[245])))
	*(*uint8)(unsafe.Add(a, uint32(P)+20)) = uint8(aG)
	aH = *(*int32)(unsafe.Add(a, _consts[246]))
	*(*int32)(unsafe.Add(a, uint32(P)+16)) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(aI)+12)) = O
	goto c
E:
	J = *(*int32)(unsafe.Add(a, uint32(j)+12))
	k = J + 5
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(k) < uint32(aC) {
		L = J
		N = j
		O = k
		goto G
	}
	l = k
	goto F
B:
	Q = *(*int32)(unsafe.Add(a, uint32(n)+12))
	o = Q + 6
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(o) < uint32(aJ) {
		S = Q
		T = n
		U = o
		goto D
	}
	p = o
	goto C
v:
	ae = *(*int32)(unsafe.Add(a, uint32(u)+12))
	v = ae + 3
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(v) < uint32(aZ) {
		ag = ae
		ah = u
		ai = v
		goto x
	}
	w = v
	goto w
y:
	m.StepsLeft = b - 1
	Fn5416(m, d)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn6067(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var by, c, bz, bA, bB, G, f, al, bC, bD, am, bE, an, o, ao, bF int32
	var bG, H, I, bH, ap, J, aq, w, x, bI, ar, bJ, bK, as, K, at int32
	var L, N, O, bL, bM, bN, bO, bP, au, bQ, bR, av, bS, p, aw, bT int32
	var bU, P, Q, bV, ax, R, ay, y, z, bW, az, bX, bY, aA, S, aB int32
	var T, aC, bZ, b0, b1, A, aD, aE, U, t, d, V, W, aF, b2, aG int32
	var aH, aI, X, aJ, aK, aL, aM, aN, aO, aP, b3, aQ, aR, b4, aS, aT int32
	var aU, Y, aV, aW, aX, aY, aZ, a0, b5, b6, b7, b8, u, h, r, e int32
	var b9, a1, a2, B, ca, a3, C, a4, cb, cc, cd, ce, cf, cg, g, ch int32
	var ci, cj, ck, cl, cm, cn, a5, co, cp, cq, a6, cr, q, cs, a7, a8 int32
	var Z, aa, a9, ba, ct, cu, bb, D, bc, E, bd, cv, cw, be, cx, cy int32
	var cz, bf, l, bg, i, ab, v, k, bh, n, cA, cB, cC, cD, cE, cF int32
	var cG, cH, s, cI, bi, ac, cJ, bj, ad, cK, bk, ae, cL, bl, af, cM int32
	var bm, ag, cN, bn, bo, cO, ah, bp, cP, bq, br, F, cQ, ai, cR, cS int32
	var aj, ak, cT, cU, j, cV, bs, bt, cW, cX, bu, cY, bv, cZ, bw, bx int32
	var c0, c1, c2, c3, c4 int32
	_, _, _, _, _ = bF, bT, ck, cy, c3
	by = m.G0
	c = by - 64
	m.G0 = c
	bz = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = c + 60
	m.StepsLeft = b - 1
	bA = Fn3462(m, bz, 8523688, c+48)
	a = m.M
	b = m.StepsLeft
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	if bA == -1 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = *(*int32)(unsafe.Add(a, uint32(G+-16)))
	if f != 0 {
		goto x
	}
	al = *(*int32)(unsafe.Add(a, _consts[58]))
	if al == 0 {
		goto y
	}
	bC = *(*int32)(unsafe.Add(a, uint32(al)+16))
	bD = *(*int32)(unsafe.Add(a, _consts[240]))
	if bC == bD {
		goto b
	}
y:
	am = 0
	m.StepsLeft = b - 1
	Fn5351(m, am, 8408976, am)
	a = m.M
	b = m.StepsLeft
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
b:
	m.G0 = c + 64
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
x:
	an = f + 84
	o = *(*int32)(unsafe.Add(a, uint32(c)+60))
	ao = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if ao != 0 {
		H = ao
		goto z
	}
	m.StepsLeft = b - 1
	bF = Fn5285(m, o)
	a = m.M
	b = m.StepsLeft
	bG = *(*int32)(unsafe.Add(a, uint32(o)+8))
	H = bG
z:
	I = *(*int32)(unsafe.Add(a, uint32(an)+16))
	bH = *(*int32)(unsafe.Add(a, uint32(an)+12))
	ap = *(*int32)(unsafe.Add(a, uint32(I+(bH|H)<<2)))
	if ap == -1 {
		goto j
	}
	J = I + ap
	aq = *(*int32)(unsafe.Add(a, uint32(J)+20))
	if aq == o {
		L = J
		goto k
	}
	w = J
	x = aq
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bI = *(*int32)(unsafe.Add(a, uint32(w)+16))
	if bI != H {
		goto f
	}
	if x == 0 {
		goto f
	}
	ar = *(*int32)(unsafe.Add(a, uint32(x)+12))
	bJ = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if ar != bJ {
		goto f
	}
	m.StepsLeft = b - 1
	bK = Fn7207(m, x+16, o+16, ar)
	a = m.M
	b = m.StepsLeft
	if bK == 0 {
		L = w
		goto k
	}
f:
	as = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if as == -1 {
		goto j
	}
	K = I + as
	at = *(*int32)(unsafe.Add(a, uint32(K)+20))
	if at != o {
		w = K
		x = at
		goto A
	}
	L = K
k:
	N = L
B:
	if N == 0 {
		goto C
	}
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(O)+4)))
	if bL&4 == 0 {
		goto D
	}
	bM = *(*int32)(unsafe.Add(a, uint32(O)+20))
	if bM != f {
		goto g
	}
D:
	bN = *(*int32)(unsafe.Add(a, uint32(c)+60))
	m.StepsLeft = b - 1
	Fn6068(m, f, bN, O, l1)
	a = m.M
	b = m.StepsLeft
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	goto b
g:
	b1 = *(*int32)(unsafe.Add(a, uint32(c)+60))
	A = b1 + 16
	aD = 8550478
	aE = int32(*(*int8)(unsafe.Add(a, _consts[247])))
	U = aE & 255
	if U != 0 {
		goto E
	}
	h = A
c:
	if h == 0 {
		bw = f
		bx = A
		goto l
	}
	r = h - A
	m.StepsLeft = b - 1
	e = Fn5415(m, r&-8+24)
	a = m.M
	b = m.StepsLeft
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = r
	a1 = 0
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = a1
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	a2 = 16
	B = e + a2
	ca = *(*int32)(unsafe.Add(a, uint32(c)+60))
	a3 = ca + a2
	C = a1
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a4 = a3 + C
	if uint32(a3+r) <= uint32(a4) {
		goto G
	}
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(a4))))
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(cb)+uint32(_consts[34]))))
	*(*uint8)(unsafe.Add(a, uint32(B+C))) = uint8(cc)
	C = C + 1
	goto F
C:
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(G+-24))))
	if bP == 0 {
		goto g
	}
	au = *(*int32)(unsafe.Add(a, uint32(G+-32)))
	bQ = *(*int32)(unsafe.Add(a, uint32(au)+20))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)+56))
	m.StepsLeft = b - 1
	av = m.T0[bR].(func(*base.Module, int32) int32)(m, au)
	a = m.M
	b = m.StepsLeft
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+60))
	aw = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if aw != 0 {
		P = aw
		goto H
	}
	m.StepsLeft = b - 1
	bT = Fn5285(m, p)
	a = m.M
	b = m.StepsLeft
	bU = *(*int32)(unsafe.Add(a, uint32(p)+8))
	P = bU
H:
	Q = *(*int32)(unsafe.Add(a, uint32(av)+16))
	bV = *(*int32)(unsafe.Add(a, uint32(av)+12))
	ax = *(*int32)(unsafe.Add(a, uint32(Q+(bV|P)<<2)))
	if ax == -1 {
		goto m
	}
	R = Q + ax
	ay = *(*int32)(unsafe.Add(a, uint32(R)+20))
	if ay == p {
		T = R
		goto n
	}
	y = R
	z = ay
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bW = *(*int32)(unsafe.Add(a, uint32(y)+16))
	if bW != P {
		goto h
	}
	if z == 0 {
		goto h
	}
	az = *(*int32)(unsafe.Add(a, uint32(z)+12))
	bX = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if az != bX {
		goto h
	}
	m.StepsLeft = b - 1
	bY = Fn7207(m, z+16, p+16, az)
	a = m.M
	b = m.StepsLeft
	if bY == 0 {
		T = y
		goto n
	}
h:
	aA = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if aA == -1 {
		goto m
	}
	S = Q + aA
	aB = *(*int32)(unsafe.Add(a, uint32(S)+20))
	if aB != p {
		y = S
		z = aB
		goto I
	}
	T = S
n:
	aC = T
J:
	if aC == 0 {
		goto g
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+60))
	m.StepsLeft = b - 1
	Fn6068(m, f, bZ, 0, l1)
	a = m.M
	b = m.StepsLeft
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	goto b
j:
	N = 0
	goto B
m:
	aC = 0
	goto J
l:
	c0 = *(*int32)(unsafe.Add(a, uint32(bw)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bx
	*(*int32)(unsafe.Add(a, uint32(c))) = c0 + 16
	c1 = 0
	c2 = *(*int32)(unsafe.Add(a, _consts[240]))
	m.StepsLeft = b - 1
	c3 = Fn3405(m, c2, c1, 8399179, c)
	a = m.M
	b = m.StepsLeft
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	goto b
E:
	t = 0
	m.StepsLeft = b - 1
	d = Fn7211(m, A, aE)
	a = m.M
	b = m.StepsLeft
	if d == t {
		u = t
		goto d
	}
	V = int32(*(*uint8)(unsafe.Add(a, _consts[248])))
	if V != 0 {
		goto K
	}
	h = d
	goto c
d:
	h = u
	goto c
K:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if W == 0 {
		u = t
		goto d
	}
	aF = int32(*(*uint8)(unsafe.Add(a, _consts[249])))
	if aF != 0 {
		goto L
	}
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	aG = 8
	aH = b2<<(uint(aG)%32) | W
	aI = U<<(uint(aG)%32) | V
	if aH != aI {
		goto M
	}
	h = d
	goto c
L:
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if aP == 0 {
		u = t
		goto d
	}
	b3 = int32(*(*uint8)(unsafe.Add(a, _consts[250])))
	if b3 != 0 {
		goto N
	}
	aQ = 8
	aR = 16
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	aS = 24
	aT = aP<<(uint(aQ)%32) | W<<(uint(aR)%32) | b4<<(uint(aS)%32)
	aU = V<<(uint(aR)%32) | U<<(uint(aS)%32) | aF<<(uint(aQ)%32)
	if aT != aU {
		goto O
	}
	h = d
	goto c
M:
	X = d
	aJ = aH
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aK = X + 1
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(X+2))))
	aM = aL & 255
	if aM == 0 {
		goto Q
	}
	aN = aJ<<8&65280 | aM
	if aN != aI {
		X = aK
		aJ = aN
		goto P
	}
Q:
	if aL&255 != 0 {
		goto R
	}
	aO = 0
S:
	h = aO
	goto c
R:
	aO = aK
	goto S
N:
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	if b5 == 0 {
		u = t
		goto d
	}
	b6 = int32(*(*uint8)(unsafe.Add(a, _consts[251])))
	if b6 != 0 {
		goto T
	}
	m.StepsLeft = b - 1
	b7 = Fn7231(m, d, aD)
	a = m.M
	b = m.StepsLeft
	h = b7
	goto c
O:
	Y = d
	aV = aT
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aW = Y + 1
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(Y+3))))
	aY = aX & 255
	if aY == 0 {
		goto V
	}
	aZ = (aV | aY) << 8
	if aZ != aU {
		Y = aW
		aV = aZ
		goto U
	}
V:
	if aX&255 != 0 {
		goto W
	}
	a0 = 0
X:
	h = a0
	goto c
W:
	a0 = aW
	goto X
T:
	m.StepsLeft = b - 1
	b8 = Fn7232(m, d, aD)
	a = m.M
	b = m.StepsLeft
	u = b8
	goto d
Y:
	ce = 0
	*(*uint8)(unsafe.Add(a, uint32(B+r))) = uint8(ce)
	cf = *(*int32)(unsafe.Add(a, uint32(c)+60))
	cg = *(*int32)(unsafe.Add(a, uint32(cf)+12))
	m.StepsLeft = b - 1
	g = Fn4823(m, e)
	a = m.M
	b = m.StepsLeft
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	if g != 0 {
		goto Z
	}
	ci = *(*int32)(unsafe.Add(a, _consts[58]))
	if ci != 0 {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = B
	cj = *(*int32)(unsafe.Add(a, _consts[240]))
	m.StepsLeft = b - 1
	ck = Fn3405(m, cj, -1, 8399538, c+16)
	a = m.M
	b = m.StepsLeft
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
aa:
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if cm&64 != 0 {
		goto b
	}
	cn = *(*int32)(unsafe.Add(a, uint32(e)))
	a5 = cn + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a5
	if a5 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn5416(m, e)
	a = m.M
	b = m.StepsLeft
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	goto b
G:
	cd = 0
	*(*uint8)(unsafe.Add(a, uint32(B+r))) = uint8(cd)
	goto Y
Z:
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if cp&64 != 0 {
		goto o
	}
	cq = *(*int32)(unsafe.Add(a, uint32(e)))
	a6 = cq + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a6
	if a6 != 0 {
		goto o
	}
	m.StepsLeft = b - 1
	Fn5416(m, e)
	a = m.M
	b = m.StepsLeft
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
o:
	q = h + 2
	if f == g {
		goto p
	}
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	if cs&1 == 0 {
		goto ab
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(f)+268))
	if a7 != 0 {
		goto ac
	}
	bd = 0
ad:
	if bd != 0 {
		goto p
	}
	cv = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cw = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = q
	be = 16
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = cw + be
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = cv + be
	cx = *(*int32)(unsafe.Add(a, _consts[240]))
	m.StepsLeft = b - 1
	cy = Fn3405(m, cx, -1, 8431841, c+32)
	a = m.M
	b = m.StepsLeft
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	goto b
p:
	bf = g + 84
	l = cg - r + -2
	bg = 0
	i = 5381
	ab = bg
	v = bg
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = q + ab
	bh = l + v
	if uint32(bh) < 8 {
		goto af
	}
	n = 33
	cA = int32(*(*int8)(unsafe.Add(a, uint32(k))))
	cB = int32(*(*int8)(unsafe.Add(a, uint32(k+1))))
	cC = int32(*(*int8)(unsafe.Add(a, uint32(k+2))))
	cD = int32(*(*int8)(unsafe.Add(a, uint32(k+3))))
	cE = int32(*(*int8)(unsafe.Add(a, uint32(k+4))))
	cF = int32(*(*int8)(unsafe.Add(a, uint32(k+5))))
	cG = int32(*(*int8)(unsafe.Add(a, uint32(k+6))))
	cH = int32(*(*int8)(unsafe.Add(a, uint32(k+7))))
	i = (((((((i*n+cA)*n+cB)*n+cC)*n+cD)*n+cE)*n+cF)*n+cG)*n + cH
	ab = ab + 8
	v = v + -8
	goto ae
e:
	bd = E
	goto ad
ab:
	bb = f
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = *(*int32)(unsafe.Add(a, uint32(bb)+8))
	bc = base.B2i32(D == g)
	if D == g {
		E = bc
		goto e
	}
	if D != 0 {
		bb = D
		goto ag
	}
	E = bc
	goto e
ac:
	a8 = a7 + 1
	Z = 0
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aa = a8 + -1
	a9 = 0
	ba = base.B2i32(aa != a9)
	if aa == a9 {
		E = ba
		goto e
	}
	ct = *(*int32)(unsafe.Add(a, uint32(f)+284))
	cu = *(*int32)(unsafe.Add(a, uint32(ct+Z)))
	if cu != g {
		a8 = aa
		Z = Z + 4
		goto ah
	}
	E = ba
	goto e
q:
	bw = g
	bx = q
	goto l
ai:
	if aj == 0 {
		goto q
	}
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+4)))
	if cT&4 == 0 {
		goto aj
	}
	cU = *(*int32)(unsafe.Add(a, uint32(ak)+20))
	if cU != g {
		goto q
	}
aj:
	m.StepsLeft = b - 1
	j = Fn5415(m, l&-8+24)
	a = m.M
	b = m.StepsLeft
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = l
	bs = 0
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = bs
	*(*int64)(unsafe.Add(a, uint32(j))) = 94489280513
	bt = j + 16
	if l == bs {
		goto ak
	}
	base.MemoryCopy(m, bt, q, l)
ak:
	cW = 0
	*(*uint8)(unsafe.Add(a, uint32(bt+l))) = uint8(cW)
	m.StepsLeft = b - 1
	Fn6068(m, g, j, ak, l1)
	a = m.M
	b = m.StepsLeft
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	bu = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if bu&64 != 0 {
		goto b
	}
	cY = *(*int32)(unsafe.Add(a, uint32(j)))
	bv = cY + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bv
	if bv != 0 {
		goto b
	}
	if bu&128 == 0 {
		goto al
	}
	m.StepsLeft = b - 1
	Fn7239(m, j)
	a = m.M
	b = m.StepsLeft
	goto b
af:
	s = q - v
	switch bh {
	default:
		ah = i
	case 1:
		goto am
	case 2:
		bm = i
		ag = s
		goto r
	case 3:
		goto an
	case 4:
		bk = i
		ae = s
		goto s
	case 5:
		goto ao
	case 6:
		bi = i
		ac = s
		goto t
	case 7:
		goto ap
	}
aq:
	bp = *(*int32)(unsafe.Add(a, uint32(bf)+16))
	cP = *(*int32)(unsafe.Add(a, uint32(bf)+12))
	bq = bp + (cP|ah)<<2
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	if br != -1 {
		goto as
	}
	aj = 0
at:
	goto ai
u:
	cO = int32(*(*int8)(unsafe.Add(a, uint32(bo))))
	ah = bn*33 + cO
	goto aq
r:
	cN = int32(*(*int8)(unsafe.Add(a, uint32(ag))))
	bn = bm*33 + cN
	bo = ag + 1
	goto u
v:
	cM = int32(*(*int8)(unsafe.Add(a, uint32(af))))
	bm = bl*33 + cM
	ag = af + 1
	goto r
s:
	cL = int32(*(*int8)(unsafe.Add(a, uint32(ae))))
	bl = bk*33 + cL
	af = ae + 1
	goto v
w:
	cK = int32(*(*int8)(unsafe.Add(a, uint32(ad))))
	bk = bj*33 + cK
	ae = ad + 1
	goto s
t:
	cJ = int32(*(*int8)(unsafe.Add(a, uint32(ac))))
	bj = bi*33 + cJ
	ad = ac + 1
	goto w
ap:
	cI = int32(*(*int8)(unsafe.Add(a, uint32(k))))
	bi = i*33 + cI
	ac = q - v + 1
	goto t
am:
	bn = i
	bo = s
	goto u
an:
	bl = i
	af = s
	goto v
ao:
	bj = i
	ad = s
	goto w
as:
	F = bp + br
	cQ = *(*int32)(unsafe.Add(a, uint32(F)+16))
	if cQ != ah|-2147483648 {
		goto i
	}
	ai = *(*int32)(unsafe.Add(a, uint32(F)+20))
	if ai == 0 {
		goto i
	}
	cR = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	if cR != l {
		goto i
	}
	m.StepsLeft = b - 1
	cS = Fn7207(m, ai+16, q, l)
	a = m.M
	b = m.StepsLeft
	if cS == 0 {
		aj = F
		goto at
	}
i:
	bq = F + 12
	goto ar
al:
	m.StepsLeft = b - 1
	Fn5416(m, j)
	a = m.M
	b = m.StepsLeft
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn6090(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ao, c, ap, d, G, aq, ar, H, as, e, q, at, r, s, au, I int32
	var f, av, J, K, t, u, L, N, aw, ax, O, g, P, h, Q, ay int32
	var v, R, S, az, aA, w, T, U, V, aB, x, aC, aD, W, aE, aF int32
	var aG, X, Y, Z, aH, y, aa, ab, aI, aJ, z, ac, ad, aK, A, aL int32
	var ae, af, aM, aN, aO, B, C, D, E, F, aP, aQ, i, aR, aS, aT int32
	var aU, ag, j, k, l, n, o, aV, ah, ai, aW, aX, aY, aZ, aj, a0 int32
	var a1, a2, ak, al, a3, p, a4, a5, a6, am, an, a7 int32
	_, _ = a1, a4
	ao = m.G0
	c = ao - 80
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(a, uint32(ap+-16)))
	if d != 0 {
		goto l
	}
	G = *(*int32)(unsafe.Add(a, _consts[58]))
	if G == 0 {
		goto m
	}
	aq = *(*int32)(unsafe.Add(a, uint32(G)+16))
	ar = *(*int32)(unsafe.Add(a, _consts[240]))
	if aq == ar {
		goto b
	}
m:
	H = 0
	m.StepsLeft = b - 1
	Fn5351(m, H, 8408976, H)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
b:
	m.G0 = c + 80
	m.StepsLeft = b
	return
l:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if l3 == 0 {
		goto n
	}
	q = 0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = q
	if e&-2 == 2 {
		goto o
	}
	m.StepsLeft = b - 1
	Fn3420(m, 2, 3)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	r = 0
	j = r
	k = 1
	l = r
	n = q
	o = r
d:
	m.StepsLeft = b - 1
	Fn3421(m, k, l, j, n, o)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return
f:
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if a3 != 0 {
		am = ak
		goto p
	}
	p = 0
	m.StepsLeft = b - 1
	a4 = Fn3537(m, c+40, p, p, p, c+12, p)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	am = a6
p:
	m.StepsLeft = b - 1
	an = Fn114(m, al, d, c+40, c+12, (am|l2)&255)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	if an == 0 {
		goto b
	}
	if l3 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l1))) = an
	goto b
q:
	aZ = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if -1 < aZ {
		ak = ah
		al = v
		goto f
	}
	aj = 0
	a0 = *(*int32)(unsafe.Add(a, _consts[240]))
	m.StepsLeft = b - 1
	a1 = Fn3405(m, a0, aj, 8389032, aj)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	goto b
g:
	aW = 0
	aX = *(*int32)(unsafe.Add(a, _consts[240]))
	m.StepsLeft = b - 1
	Fn3435(m, aX, ai, 8421439, aW)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	goto b
e:
	ah = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ah&-25 == 0 {
		goto q
	}
	ai = 3
	goto g
h:
	aU = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ag = aU + 16
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ag
	j = ag
	k = 3
	l = 1
	n = q
	o = s
	goto d
n:
	X = 0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = X
	Y = -3
	if uint32(Y) < uint32(e+Y) {
		goto r
	}
	Z = 1
	m.StepsLeft = b - 1
	Fn3420(m, Z, 2)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	y = 0
	B = y
	C = y
	D = Z
	E = y
	F = X
i:
	m.StepsLeft = b - 1
	Fn3421(m, D, B, F, C, E)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	goto b
o:
	s = l0 + 48
	au = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if au != 8 {
		goto h
	}
	I = *(*int32)(unsafe.Add(a, uint32(s)))
	f = *(*int32)(unsafe.Add(a, uint32(I)+16))
	if f == d {
		v = I
		goto s
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if av&1 == 0 {
		goto t
	}
	J = *(*int32)(unsafe.Add(a, uint32(f)+268))
	if J != 0 {
		goto u
	}
	Q = 0
v:
	if Q == 0 {
		goto h
	}
	ay = *(*int32)(unsafe.Add(a, uint32(s)))
	v = ay
s:
	R = l0 + 64
	S = 0
	m.StepsLeft = b - 1
	az = Fn3457(m, R, S, c+32, c+12, S, c+4)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if az == 0 {
		goto w
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if w != 0 {
		goto x
	}
	T = 12
y:
	U = 2
	if w != 0 {
		goto z
	}
	V = 9
A:
	j = w
	k = V
	l = U
	n = T
	o = R
	goto d
c:
	Q = h
	goto v
t:
	O = f
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = *(*int32)(unsafe.Add(a, uint32(O)+8))
	P = base.B2i32(g == d)
	if g == d {
		h = P
		goto c
	}
	if g != 0 {
		O = g
		goto B
	}
	h = P
	goto c
u:
	K = J + 1
	t = 0
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = K + -1
	L = 0
	N = base.B2i32(u != L)
	if u == L {
		h = N
		goto c
	}
	aw = *(*int32)(unsafe.Add(a, uint32(f)+284))
	ax = *(*int32)(unsafe.Add(a, uint32(aw+t)))
	if ax != d {
		K = u
		t = t + 4
		goto C
	}
	h = N
	goto c
w:
	m.StepsLeft = b - 1
	Fn3458(m, c+12)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if e == 2 {
		goto e
	}
	x = l0 + 80
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if aC != 4 {
		goto D
	}
	aD = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aD
	goto e
x:
	T = 0
	goto y
z:
	V = U
	goto A
D:
	W = 3
	m.StepsLeft = b - 1
	aE = Fn3446(m, x, c+8, W)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if aE != 0 {
		goto e
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	j = aG
	k = 9
	l = W
	n = 0
	o = x
	goto d
j:
	if i&-25 == 0 {
		goto E
	}
	ai = 2
	goto g
k:
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	i = aQ
	goto j
r:
	aa = l0 + 48
	ab = 0
	m.StepsLeft = b - 1
	aI = Fn3457(m, aa, ab, c+32, c+12, ab, c+4)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if aI == 0 {
		goto F
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if z != 0 {
		goto G
	}
	ac = 9
H:
	if z != 0 {
		goto I
	}
	ad = 12
J:
	B = 1
	C = ad
	D = ac
	E = aa
	F = z
	goto i
F:
	m.StepsLeft = b - 1
	Fn3458(m, c+12)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if e == 1 {
		goto k
	}
	A = l0 + 64
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if aL != 4 {
		goto K
	}
	ae = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ae
	i = ae
	goto j
G:
	ac = 2
	goto H
I:
	ad = 0
	goto J
K:
	af = 2
	m.StepsLeft = b - 1
	aM = Fn3446(m, A, c+8, af)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if aM != 0 {
		goto k
	}
	aO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	B = af
	C = 0
	D = 9
	E = A
	F = aO
	goto i
E:
	if uint32(i) < 16 {
		ak = i
		al = 0
		goto f
	}
	aR = 0
	aS = *(*int32)(unsafe.Add(a, _consts[240]))
	m.StepsLeft = b - 1
	Fn3435(m, aS, 2, 8523985, aR)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn6136(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var am, l, C, an, D, ao, r, f, ap, E, F, G, H, aq, I, d int32
	var J, ar, as, K, at, L, g, s, h, au, N, O, t, u, P, Q int32
	var av, aw, R, n, S, o, T, U, ax, V, v, ay, W, i, az, X int32
	var Y, Z, aA, w, aa, aB, p, aC, aD, q, ab, aE, aF, ac, aG, x int32
	var j, aH, aI, aJ, aK, aL, ad, aM, aN, aO, aP, ae, aQ, aR, aS, c int32
	var aT, af, ag, ah, aU, y, ai, aV, aW, k, aj, aX, aY, z, A, aZ int32
	var ak, a0, e, a1, a2, a3, a4, al, a5, B, a6, a7, a8, a9, ba int32
	var bb, bc, bd int64
	_, _, _ = aK, aN, a9
	am = m.G0
	l = am - 16
	m.G0 = l
	C = 1
	an = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if an == C {
		goto i
	}
	D = 1
	m.StepsLeft = b - 1
	Fn3420(m, D, D)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	r = 0
	E = r
	F = r
	G = C
	H = r
j:
	m.StepsLeft = b - 1
	Fn3421(m, G, F, 0, E, H)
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
k:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(a, uint32(I+-16)))
	if d != 0 {
		goto l
	}
	J = *(*int32)(unsafe.Add(a, _consts[58]))
	if J == 0 {
		goto m
	}
	ar = *(*int32)(unsafe.Add(a, uint32(J)+16))
	as = *(*int32)(unsafe.Add(a, _consts[240]))
	if ar == as {
		goto b
	}
m:
	K = 0
	m.StepsLeft = b - 1
	Fn5351(m, K, 8408976, K)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto b
i:
	f = l0 + 48
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if ap == 8 {
		goto k
	}
	E = 18
	F = 1
	G = 9
	H = f
	goto j
a:
	m.StepsLeft = b
	return
l:
	L = *(*int32)(unsafe.Add(a, uint32(f)))
	g = *(*int32)(unsafe.Add(a, uint32(L)+16))
	s = I + -12
	h = *(*int32)(unsafe.Add(a, uint32(s)))
	if g == h {
		V = g
		v = L
		goto n
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	if au&1 == 0 {
		goto o
	}
	N = *(*int32)(unsafe.Add(a, uint32(g)+268))
	if N != 0 {
		goto p
	}
	T = 0
q:
	if T == 0 {
		goto r
	}
	U = *(*int32)(unsafe.Add(a, uint32(f)))
	ax = *(*int32)(unsafe.Add(a, uint32(U)+16))
	V = ax
	v = U
n:
	ay = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ay != V {
		goto e
	}
	W = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if W < 16 {
		goto e
	}
	i = v + W
	az = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if az == 0 {
		goto e
	}
	X = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if X&65280 == 0 {
		p = i
		goto h
	}
	if X&255 != 10 {
		w = i
		goto s
	}
	Y = *(*int32)(unsafe.Add(a, uint32(i)))
	Z = Y + 8
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+17)))
	if aA == 0 {
		p = Z
		goto h
	}
	w = Z
s:
	aa = *(*int32)(unsafe.Add(a, uint32(w)))
	aB = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = aB + 1
	p = w
h:
	bb = *(*int64)(unsafe.Add(a, uint32(p)))
	aC = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aC
	*(*int64)(unsafe.Add(a, uint32(l1))) = bb
	goto b
r:
	a7 = 0
	a8 = *(*int32)(unsafe.Add(a, _consts[240]))
	m.StepsLeft = b - 1
	a9 = Fn3385(m, a8, 8456638, a7)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	goto b
d:
	T = o
	goto q
o:
	R = g
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = *(*int32)(unsafe.Add(a, uint32(R)+8))
	S = base.B2i32(n == h)
	if n == h {
		o = S
		goto d
	}
	if n != 0 {
		R = n
		goto t
	}
	o = S
	goto d
p:
	O = N + 1
	t = 0
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = O + -1
	P = 0
	Q = base.B2i32(u != P)
	if u == P {
		o = Q
		goto d
	}
	av = *(*int32)(unsafe.Add(a, uint32(g)+284))
	aw = *(*int32)(unsafe.Add(a, uint32(av+t)))
	if aw != h {
		O = u
		t = t + 4
		goto u
	}
	o = Q
	goto d
e:
	aD = *(*int32)(unsafe.Add(a, uint32(s)))
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	ab = *(*int32)(unsafe.Add(a, uint32(v)+16))
	if aD == ab {
		x = q
		goto f
	}
	if q == 0 {
		goto v
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(q)+4)))
	if aE&4 != 0 {
		x = q
		goto f
	}
v:
	aF = *(*int32)(unsafe.Add(a, uint32(d)+4))
	m.StepsLeft = b - 1
	ac = Fn5198(m, ab+84, aF)
	a = m.M
	b = m.StepsLeft
	if ac != 0 {
		goto w
	}
	j = 0
x:
	if j == 0 {
		goto g
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if aH&16 == 0 {
		goto y
	}
	aI = 0
	aJ = *(*int32)(unsafe.Add(a, _consts[240]))
	m.StepsLeft = b - 1
	aK = Fn3385(m, aJ, 8424372, aI)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	goto b
z:
	a2 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	m.StepsLeft = b - 1
	a3 = Fn3153(m, j, 0, a2)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	a5 = *(*int32)(unsafe.Add(a, uint32(al)+16))
	B = 0
	m.StepsLeft = b - 1
	Fn4818(m, a3, al, a5, l1, B, B, B)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	goto b
g:
	aN = 324
	aO = *(*int32)(unsafe.Add(a, _consts[213]))
	aP = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, _consts[213])) = aP
	ae = *(*int32)(unsafe.Add(a, uint32(f)))
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(ae)+20))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+20))
	m.StepsLeft = b - 1
	c = m.T0[aS].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, ae, aQ, 0, d+8, l)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[213])) = aO
	if c == l {
		goto A
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if af&65280 == 0 {
		e = c
		goto c
	}
	if af&255 != 10 {
		y = c
		goto B
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	ah = ag + 8
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+17)))
	if aU == 0 {
		e = ah
		goto c
	}
	y = ah
B:
	ai = *(*int32)(unsafe.Add(a, uint32(y)))
	aV = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = aV + 1
	e = y
c:
	bd = *(*int64)(unsafe.Add(a, uint32(e)))
	a1 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = a1
	*(*int64)(unsafe.Add(a, uint32(l1))) = bd
	goto b
f:
	j = x
	goto x
w:
	aG = *(*int32)(unsafe.Add(a, uint32(ac)))
	x = aG
	goto f
y:
	ad = *(*int32)(unsafe.Add(a, uint32(j)+36))
	if ad == 0 {
		goto g
	}
	aM = *(*int32)(unsafe.Add(a, uint32(ad)))
	if aM != 0 {
		goto z
	}
	goto g
A:
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if aW != 10 {
		e = c
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	aj = *(*int32)(unsafe.Add(a, uint32(k)))
	if aj != 1 {
		goto C
	}
	bc = *(*int64)(unsafe.Add(a, uint32(k)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(k)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aX
	*(*int64)(unsafe.Add(a, uint32(c))) = bc
	m.StepsLeft = b - 1
	Fn5410(m, k)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	e = c
	goto c
C:
	*(*int32)(unsafe.Add(a, uint32(k))) = aj + -1
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	A = *(*int32)(unsafe.Add(a, uint32(z)+8))
	aZ = *(*int32)(unsafe.Add(a, uint32(z)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(z)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ak
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aZ
	*(*int32)(unsafe.Add(a, uint32(c))) = A
	if ak&65280 == 0 {
		e = c
		goto c
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = a0 + 1
	e = c
	goto c
}
func Fn6482(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, w, c, x, y, n, z, A, B, C, f, k, D, E, F, d int32
	var G, H, I, J, K, o, L, p, N, O, P, Q, R, S, T, U int32
	var g, V, W, X, e, Y, Z, aa, h, ab, ac, ad, q, ae, af, r int32
	var i, ag, ah, s, ai, aj, ak, al, am, an, ao, j, ap, aq, ar, as int32
	var at, l, au, av, aw, ax, ay, t, az, aA, aB, u, aC, aD, aE int32
	_, _, _, _ = A, N, aj, aD
	v = 0
	w = m.G0
	c = w - 64
	m.G0 = c
	*(*uint8)(unsafe.Add(a, uint32(c)+63)) = uint8(v)
	x = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if x != 1 {
		goto c
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+64)))
	if y != 0 {
		goto c
	}
	n = 0
	z = *(*int32)(unsafe.Add(a, _consts[252]))
	m.StepsLeft = b - 1
	A = Fn3405(m, z, n, 8488309, n)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
b:
	m.G0 = c + 64
	m.StepsLeft = b
	return
c:
	switch l2 {
	default:
	case 1:
		goto d
	case 2:
		goto e
	}
	if l3 != 0 {
		f = l3
		goto f
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	f = C
f:
	m.StepsLeft = b - 1
	k = Fn6483(m, f)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l4)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l4))) = k
	m.StepsLeft = b - 1
	E = Fn6479(m, l1)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E == -1 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	G = *(*int32)(unsafe.Add(a, uint32(f)+184))
	H = *(*int32)(unsafe.Add(a, uint32(G)+12))
	I = *(*int32)(unsafe.Add(a, _consts[253]))
	if H == I {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = d
	J = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if J&64 != 0 {
		o = 6
		goto h
	}
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = K + 1
	o = 262
h:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = o
	L = *(*int32)(unsafe.Add(a, uint32(l4)))
	p = 0
	m.StepsLeft = b - 1
	N = Fn349(m, L, f, f+184, 8408287, 11, p, 1, c+40, p)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5095(m, c+40)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return
d:
	u = 0
	aC = *(*int32)(unsafe.Add(a, _consts[252]))
	m.StepsLeft = b - 1
	aD = Fn3405(m, aC, u, 8501342, u)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto b
e:
	if l3 != 0 {
		g = l3
		goto i
	}
	U = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	g = U
i:
	V = *(*int32)(unsafe.Add(a, _consts[254]))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = V
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 20
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 63
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 16
	m.StepsLeft = b - 1
	W = Fn3462(m, l0, 8568153, c)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W == -1 {
		goto b
	}
	m.StepsLeft = b - 1
	e = Fn6483(m, g)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l4)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l4))) = e
	m.StepsLeft = b - 1
	Z = Fn6479(m, l1)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z == -1 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ab = *(*int32)(unsafe.Add(a, uint32(g)+184))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	ad = *(*int32)(unsafe.Add(a, _consts[255]))
	if ac == ad {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = h
	q = 6
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if ae&64 != 0 {
		r = q
		goto k
	}
	af = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = af + 1
	r = 262
k:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = r
	i = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = i
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if ag&64 != 0 {
		s = q
		goto l
	}
	ah = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = ah + 1
	s = 262
l:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = s
	ai = *(*int32)(unsafe.Add(a, uint32(l4)))
	m.StepsLeft = b - 1
	aj = Fn349(m, ai, g, g+184, 8408287, 11, 0, 2, c+40, c+24)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5095(m, c+40)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5095(m, c+24)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto b
g:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if Q&64 != 0 {
		goto m
	}
	R = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = R + 1
m:
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[256]))) = d
	m.StepsLeft = b - 1
	S = Fn6458(m, l1)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[257]))) = S
	goto b
j:
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[256]))) = h
	m.StepsLeft = b - 1
	an = Fn6458(m, l1)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[257]))) = an
	j = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if ap&64 != 0 {
		goto n
	}
	aq = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = aq + 1
n:
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[258]))) = j
	ar = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[259]))) = ar
	as = 0
	at = *(*int32)(unsafe.Add(a, _consts[252]))
	l = c + 40
	if l == as {
		goto o
	}
	au = *(*int32)(unsafe.Add(a, _consts[260]))
	*(*int32)(unsafe.Add(a, uint32(l))) = au
	av = *(*int32)(unsafe.Add(a, _consts[261]))
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = av
o:
	*(*int32)(unsafe.Add(a, _consts[261])) = at
	*(*int32)(unsafe.Add(a, _consts[260])) = 1
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(c)+63)))
	m.StepsLeft = b - 1
	ax = Fn6484(m, e+-4168, aw)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	t = c + 40
	az = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, _consts[260])) = az
	aA = *(*int32)(unsafe.Add(a, uint32(t)+4))
	*(*int32)(unsafe.Add(a, _consts[261])) = aA
	if ax != -1 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn5095(m, l4)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l4)+8)) = 1
	goto b
}
func Fn6797(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aF, c, aG, aH, aI, R, D, E, aJ, S, T, aK, e, aL, l, F int32
	var aM, aN, U, V, aO, n, G, d, aP, W, aQ, h, i, X, aR, q int32
	var Y, Z, r, aS, s, aa, ab, t, aT, u, ac, ad, ae, v, aU, af int32
	var j, f, g, aV, x, H, aW, ag, ah, ai, I, J, y, o, p, z int32
	var aj, aX, ak, A, aY, al, aZ, a0, a1, a2, K, a3, am, a4, k, an int32
	var a5, a6, a7, a8, a9, ba, w, bb, bc, ao, bd, be, bf, bg, bh, bi int32
	var bj, bk, ap, bl, aq, bm, ar, bn, as, bo, bp, at, au, bq, br, L int32
	var N, bs, av, O, aw, B, C, bt, ax, bu, bv, ay, P, az, Q, aA int32
	var aB, aC, aD, bw, aE, bx int32
	_ = bq
	aF = m.G0
	c = aF - 112
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 36
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 32
	m.StepsLeft = b - 1
	aH = Fn3462(m, aG, 8568834, c+16)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if aH == -1 {
		goto c
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if R != 0 {
		E = R
		goto j
	}
	D = *(*int32)(unsafe.Add(a, _consts[262]))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = D
	if D != 0 {
		E = D
		goto j
	}
	S = 8447543
	T = 9
q:
	aK = *(*int32)(unsafe.Add(a, uint32(c)+36))
	m.StepsLeft = b - 1
	e = Fn5184(m, aK, 0)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	l = S
	F = T
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l == 0 {
		goto e
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if aM == 0 {
		goto e
	}
	aN = *(*int32)(unsafe.Add(a, _consts[58]))
	if aN != 0 {
		goto e
	}
	U = 44
	m.StepsLeft = b - 1
	V = Fn7212(m, l, U)
	a = m.M
	b = m.StepsLeft
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if aO == U {
		goto s
	}
	n = 0
t:
	*(*int32)(unsafe.Add(a, uint32(c))) = e + 16
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l
	if n != 0 {
		goto u
	}
	G = F
v:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = G
	m.StepsLeft = b - 1
	d = Fn5314(m, 0, 8426503, c)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	W = d + 16
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	h = W
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = W + aQ - h
	X = 0
	if h&3 == X {
		goto k
	}
	if i == 0 {
		goto k
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if aR != 92 {
		goto x
	}
	o = h
	p = i
d:
	z = o
	aj = p
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if aX != 92 {
		goto z
	}
	A = z
A:
	if A == 0 {
		goto B
	}
	aY = 47
	*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(aY)
	h = A
	goto w
c:
	m.G0 = c + 112
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
j:
	aJ = *(*int32)(unsafe.Add(a, uint32(E)+12))
	S = E + 16
	T = aJ
	goto q
e:
	aD = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if aD&64 != 0 {
		goto c
	}
	bw = *(*int32)(unsafe.Add(a, uint32(e)))
	aE = bw + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aE
	if aE != 0 {
		goto c
	}
	if aD&128 == 0 {
		goto C
	}
	m.StepsLeft = b - 1
	Fn7239(m, e)
	a = m.M
	b = m.StepsLeft
	goto c
s:
	n = V
	goto t
u:
	G = n - l
	goto v
B:
	al = c + 56
	base.MemoryFill(m, al, int32(0), int32(40))
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if aZ&64 != 0 {
		goto D
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = a0 + 1
D:
	*(*int32)(unsafe.Add(a, uint32(al)+20)) = d
	m.StepsLeft = b - 1
	a1 = Fn6847(m, c+56, 129)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	if a1 != 0 {
		goto l
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)+80))
	if K == 0 {
		goto E
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(K)+4))
	k = K
	an = a3
F:
	if an&64 != 0 {
		goto G
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = a5 + 1
G:
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = 1
	m.StepsLeft = b - 1
	a6 = Fn5225(m, 11252652, k, c+96)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	if a6 != 0 {
		goto H
	}
	w = 0
I:
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if bb&64 != 0 {
		goto m
	}
	bc = *(*int32)(unsafe.Add(a, uint32(k)))
	ao = bc + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ao
	if ao != 0 {
		goto m
	}
	m.StepsLeft = b - 1
	Fn5416(m, k)
	a = m.M
	b = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
m:
	if w == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 0
	be = *(*int32)(unsafe.Add(a, _consts[263]))
	m.StepsLeft = b - 1
	Fn3660(m, w, c+40)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[263])) = be
	m.StepsLeft = b - 1
	Fn3008(m, w)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5416(m, w)
	a = m.M
	b = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	bi = *(*int32)(unsafe.Add(a, _consts[58]))
	if bi != 0 {
		goto J
	}
	m.StepsLeft = b - 1
	Fn5095(m, c+40)
	a = m.M
	b = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
J:
	m.StepsLeft = b - 1
	Fn326(m, c+56)
	a = m.M
	b = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if ap&64 != 0 {
		goto g
	}
	bl = *(*int32)(unsafe.Add(a, uint32(d)))
	aq = bl + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aq
	if aq != 0 {
		goto g
	}
	if ap&128 == 0 {
		goto K
	}
	m.StepsLeft = b - 1
	Fn7239(m, d)
	a = m.M
	b = m.StepsLeft
g:
	at = *(*int32)(unsafe.Add(a, _consts[264]))
	au = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if au != 0 {
		L = au
		goto L
	}
	m.StepsLeft = b - 1
	bq = Fn5285(m, e)
	a = m.M
	b = m.StepsLeft
	br = *(*int32)(unsafe.Add(a, uint32(e)+8))
	L = br
L:
	N = *(*int32)(unsafe.Add(a, uint32(at)+16))
	bs = *(*int32)(unsafe.Add(a, uint32(at)+12))
	av = *(*int32)(unsafe.Add(a, uint32(N+(bs|L)<<2)))
	if av == -1 {
		goto n
	}
	O = N + av
	aw = *(*int32)(unsafe.Add(a, uint32(O)+20))
	if aw == e {
		Q = O
		goto o
	}
	B = O
	C = aw
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bt = *(*int32)(unsafe.Add(a, uint32(B)+16))
	if bt != L {
		goto h
	}
	if C == 0 {
		goto h
	}
	ax = *(*int32)(unsafe.Add(a, uint32(C)+12))
	bu = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if ax != bu {
		goto h
	}
	m.StepsLeft = b - 1
	bv = Fn7207(m, C+16, e+16, ax)
	a = m.M
	b = m.StepsLeft
	if bv == 0 {
		Q = B
		goto o
	}
h:
	ay = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if ay == -1 {
		goto n
	}
	P = N + ay
	az = *(*int32)(unsafe.Add(a, uint32(P)+20))
	if az != e {
		B = P
		C = az
		goto M
	}
	Q = P
o:
	aA = Q
N:
	if aA != 0 {
		goto e
	}
f:
	if n != 0 {
		goto O
	}
	aB = 0
P:
	if n != 0 {
		goto Q
	}
	aC = 0
R:
	l = aB
	F = aC
	goto r
i:
	A = 0
	goto A
b:
	if j == 0 {
		goto i
	}
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if aV == 92 {
		J = f
		y = g
		goto p
	}
	if uint32(g) < 4 {
		J = f
		y = g
		goto p
	}
	x = f
	H = g
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aW = *(*int32)(unsafe.Add(a, uint32(x)))
	ag = aW ^ 1549556828
	ah = -2139062144
	if (16843008-ag|ag)&ah != ah {
		o = x
		p = H
		goto d
	}
	ai = x + 4
	I = H + -4
	if 3 < uint32(I) {
		x = ai
		H = I
		goto S
	}
	J = ai
	y = I
p:
	if y == 0 {
		goto i
	}
	o = J
	p = y
	goto d
k:
	j = base.B2i32(i != X)
	f = h
	g = i
	goto b
x:
	q = i + -1
	Y = 0
	Z = base.B2i32(q != Y)
	r = h + 1
	if r&3 == Y {
		j = Z
		f = r
		g = q
		goto b
	}
	if q == 0 {
		j = Z
		f = r
		g = q
		goto b
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if aS == 92 {
		o = r
		p = q
		goto d
	}
	s = i + -2
	aa = 0
	ab = base.B2i32(s != aa)
	t = h + 2
	if t&3 == aa {
		j = ab
		f = t
		g = s
		goto b
	}
	if s == 0 {
		j = ab
		f = t
		g = s
		goto b
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if aT == 92 {
		o = t
		p = s
		goto d
	}
	u = i + -3
	ac = 0
	ad = base.B2i32(u != ac)
	ae = 3
	v = h + ae
	if v&ae == ac {
		j = ad
		f = v
		g = u
		goto b
	}
	if u == 0 {
		j = ad
		f = v
		g = u
		goto b
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if aU == 92 {
		o = v
		p = u
		goto d
	}
	af = i + -4
	j = base.B2i32(af != 0)
	f = h + 4
	g = af
	goto b
z:
	ak = aj + -1
	if ak != 0 {
		z = z + 1
		aj = ak
		goto y
	}
	goto i
K:
	m.StepsLeft = b - 1
	Fn5416(m, d)
	a = m.M
	b = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	goto g
l:
	m.StepsLeft = b - 1
	Fn326(m, c+56)
	a = m.M
	b = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if ar&64 != 0 {
		goto f
	}
	bn = *(*int32)(unsafe.Add(a, uint32(d)))
	as = bn + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = as
	if as != 0 {
		goto f
	}
	if ar&128 == 0 {
		goto T
	}
	m.StepsLeft = b - 1
	Fn7239(m, d)
	a = m.M
	b = m.StepsLeft
	goto f
E:
	am = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if am&64 != 0 {
		goto U
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = a4 + 1
U:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = d
	k = d
	an = am
	goto F
H:
	a8 = *(*int32)(unsafe.Add(a, _consts[265]))
	m.StepsLeft = b - 1
	a9 = m.T0[a8].(func(*base.Module, int32, int32) int32)(m, c+56, 8)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	w = a9
	goto I
T:
	m.StepsLeft = b - 1
	Fn5416(m, d)
	a = m.M
	b = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	goto f
n:
	aA = 0
	goto N
O:
	aB = n + 1
	goto P
Q:
	aC = F + (G ^ -1)
	goto R
C:
	m.StepsLeft = b - 1
	Fn5416(m, e)
	a = m.M
	b = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn7095(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ao, q, ap, r, L, bw, bx, N, aq, O, P, by, ar, bz, as, h int32
	var s, at, i, au, t, Q, bA, bB, R, av, S, T, bC, aw, bD, ax int32
	var j, u, ay, az, aA, v, aB, w, U, bE, bF, V, aC, W, X, bG int32
	var aD, bH, aE, k, x, aF, l, g, Y, d, aG, aH, aI, aJ, aK, aL int32
	var aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1 int32
	var a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg, bh int32
	var bi, bj, bk, bl, bm, bn, c, y, Z, n, bo, bI, o, bJ, e, aa int32
	var z, ab, ac, ad, A, bp, B, C, ae, D, af, ag, ah, E, bq, F int32
	var G, ai, bK, bL, br, p, aj, H, ak, al, am, I, bs, J, K, bt int32
	var f, bM, bu, bN, bO, bv, an int32
	var bP int64
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if ao != 0 {
		l = l1
		g = ao
		goto e
	}
	q = 8528156
	m.StepsLeft = b - 1
	Fn7003(m)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	ap = Fn7212(m, q, 61)
	a = m.M
	b = m.StepsLeft
	if ap != q {
		goto m
	}
	s = 0
n:
	if s == 0 {
		goto o
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if at != 0 {
		l = s
		g = at
		goto e
	}
o:
	i = l0*12 + 10416816
	m.StepsLeft = b - 1
	Fn7003(m)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	au = Fn7212(m, i, 61)
	a = m.M
	b = m.StepsLeft
	if au != i {
		goto p
	}
	u = 0
q:
	if u == 0 {
		goto r
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if ay != 0 {
		l = u
		g = ay
		goto e
	}
r:
	az = 67
	aA = 8551391
	v = 8530177
	m.StepsLeft = b - 1
	Fn7003(m)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	aB = Fn7212(m, v, 61)
	a = m.M
	b = m.StepsLeft
	if aB != v {
		goto s
	}
	x = 0
t:
	if x == 0 {
		Y = az
		d = aA
		goto j
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if aF == 0 {
		Y = az
		d = aA
		goto j
	}
	l = x
	g = aF
e:
	if g == 47 {
		y = l
		Z = g
		n = 0
		goto u
	}
	Y = g
	d = l
j:
	aG = 1
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if aH == 0 {
		c = aG
		goto a
	}
	if aH == 47 {
		c = aG
		goto a
	}
	aI = 2
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if aJ == 0 {
		c = aI
		goto a
	}
	if aJ == 47 {
		c = aI
		goto a
	}
	aK = 3
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	if aL == 0 {
		c = aK
		goto a
	}
	if aL == 47 {
		c = aK
		goto a
	}
	aM = 4
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if aN == 0 {
		c = aM
		goto a
	}
	if aN == 47 {
		c = aM
		goto a
	}
	aO = 5
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	if aP == 0 {
		c = aO
		goto a
	}
	if aP == 47 {
		c = aO
		goto a
	}
	aQ = 6
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(d)+6)))
	if aR == 0 {
		c = aQ
		goto a
	}
	if aR == 47 {
		c = aQ
		goto a
	}
	aS = 7
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(d)+7)))
	if aT == 0 {
		c = aS
		goto a
	}
	if aT == 47 {
		c = aS
		goto a
	}
	aU = 8
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if aV == 0 {
		c = aU
		goto a
	}
	if aV == 47 {
		c = aU
		goto a
	}
	aW = 9
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if aX == 0 {
		c = aW
		goto a
	}
	if aX == 47 {
		c = aW
		goto a
	}
	aY = 10
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+10)))
	if aZ == 0 {
		c = aY
		goto a
	}
	if aZ == 47 {
		c = aY
		goto a
	}
	a0 = 11
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+11)))
	if a1 == 0 {
		c = a0
		goto a
	}
	if a1 == 47 {
		c = a0
		goto a
	}
	a2 = 12
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+12)))
	if a3 == 0 {
		c = a2
		goto a
	}
	if a3 == 47 {
		c = a2
		goto a
	}
	a4 = 13
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+13)))
	if a5 == 0 {
		c = a4
		goto a
	}
	if a5 == 47 {
		c = a4
		goto a
	}
	a6 = 14
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+14)))
	if a7 == 0 {
		c = a6
		goto a
	}
	if a7 == 47 {
		c = a6
		goto a
	}
	a8 = 15
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+15)))
	if a9 == 0 {
		c = a8
		goto a
	}
	if a9 == 47 {
		c = a8
		goto a
	}
	ba = 16
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if bb == 0 {
		c = ba
		goto a
	}
	if bb == 47 {
		c = ba
		goto a
	}
	bc = 17
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(d)+17)))
	if bd == 0 {
		c = bc
		goto a
	}
	if bd == 47 {
		c = bc
		goto a
	}
	be = 18
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(d)+18)))
	if bf == 0 {
		c = be
		goto a
	}
	if bf == 47 {
		c = be
		goto a
	}
	bg = 19
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(d)+19)))
	if bh == 0 {
		c = bg
		goto a
	}
	if bh == 47 {
		c = bg
		goto a
	}
	bi = 20
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(d)+20)))
	if bj == 0 {
		c = bi
		goto a
	}
	if bj == 47 {
		c = bi
		goto a
	}
	bk = 21
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(d)+21)))
	if bl == 0 {
		c = bk
		goto a
	}
	if bl == 47 {
		c = bk
		goto a
	}
	bm = 22
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(d)+22)))
	if bn == 0 {
		c = bm
		goto a
	}
	if bn == 47 {
		c = bm
		goto a
	}
	c = 23
a:
	y = d
	Z = Y
	n = c
u:
	bo = 8551391
	if Z == 46 {
		o = bo
		goto k
	}
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(y+n))))
	if bI != 0 {
		o = bo
		goto k
	}
	if Z != 67 {
		e = y
		goto v
	}
	o = y
k:
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	if bJ == 0 {
		ai = o
		goto l
	}
	e = o
v:
	aa = int32(*(*uint8)(unsafe.Add(a, _consts[266])))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if z == 0 {
		B = aa
		C = z
		goto f
	}
	if z != aa&255 {
		B = aa
		C = z
		goto f
	}
	ab = e + 1
	ac = 8551392
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if A == 0 {
		B = ad
		C = A
		goto f
	}
	bp = 1
	if A == ad&255 {
		ab = ab + bp
		ac = ac + bp
		goto w
	}
	B = ad
	C = A
f:
	if C-B&255 == 0 {
		ai = e
		goto l
	}
	ae = int32(*(*uint8)(unsafe.Add(a, _consts[267])))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if D == 0 {
		F = ae
		G = D
		goto g
	}
	if D != ae&255 {
		F = ae
		G = D
		goto g
	}
	af = e + 1
	ag = 8519841
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	if E == 0 {
		F = ah
		G = E
		goto g
	}
	bq = 1
	if E == ah&255 {
		af = af + bq
		ag = ag + bq
		goto x
	}
	F = ah
	G = E
g:
	if G-F&255 != 0 {
		goto y
	}
	ai = e
l:
	if l0 != 0 {
		goto z
	}
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+1)))
	if bK == 46 {
		an = 10416340
		goto h
	}
z:
	m.StepsLeft = b
	return 0
m:
	r = 0
	L = ap - q
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(L)+uint32(_consts[268]))))
	if bw != 0 {
		h = r
		goto b
	}
	bx = 0
	N = *(*int32)(unsafe.Add(a, _consts[269]))
	if N == bx {
		h = r
		goto b
	}
	aq = *(*int32)(unsafe.Add(a, uint32(N)))
	if aq == 0 {
		h = r
		goto b
	}
	O = aq
	P = N + 4
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	by = Fn7223(m, q, O, L)
	a = m.M
	b = m.StepsLeft
	if by != 0 {
		goto B
	}
	ar = O + L
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	if bz == 61 {
		goto C
	}
B:
	as = *(*int32)(unsafe.Add(a, uint32(P)))
	if as != 0 {
		O = as
		P = P + 4
		goto A
	}
	h = r
b:
	s = h
	goto n
C:
	h = ar + 1
	goto b
p:
	t = 0
	Q = au - i
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(i+Q))))
	if bA != 0 {
		j = t
		goto c
	}
	bB = 0
	R = *(*int32)(unsafe.Add(a, _consts[269]))
	if R == bB {
		j = t
		goto c
	}
	av = *(*int32)(unsafe.Add(a, uint32(R)))
	if av == 0 {
		j = t
		goto c
	}
	S = av
	T = R + 4
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	bC = Fn7223(m, i, S, Q)
	a = m.M
	b = m.StepsLeft
	if bC != 0 {
		goto E
	}
	aw = S + Q
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	if bD == 61 {
		goto F
	}
E:
	ax = *(*int32)(unsafe.Add(a, uint32(T)))
	if ax != 0 {
		S = ax
		T = T + 4
		goto D
	}
	j = t
c:
	u = j
	goto q
F:
	j = aw + 1
	goto c
s:
	w = 0
	U = aB - v
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(U)+uint32(_consts[270]))))
	if bE != 0 {
		k = w
		goto d
	}
	bF = 0
	V = *(*int32)(unsafe.Add(a, _consts[269]))
	if V == bF {
		k = w
		goto d
	}
	aC = *(*int32)(unsafe.Add(a, uint32(V)))
	if aC == 0 {
		k = w
		goto d
	}
	W = aC
	X = V + 4
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	bG = Fn7223(m, v, W, U)
	a = m.M
	b = m.StepsLeft
	if bG != 0 {
		goto H
	}
	aD = W + U
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(aD))))
	if bH == 61 {
		goto I
	}
H:
	aE = *(*int32)(unsafe.Add(a, uint32(X)))
	if aE != 0 {
		W = aE
		X = X + 4
		goto G
	}
	k = w
d:
	x = k
	goto t
I:
	k = aD + 1
	goto d
h:
	m.StepsLeft = b
	return an
y:
	bL = 0
	br = *(*int32)(unsafe.Add(a, _consts[271]))
	if br == bL {
		goto J
	}
	p = br
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(p+8))))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if H == 0 {
		J = aj
		K = H
		goto i
	}
	if H != aj&255 {
		J = aj
		K = H
		goto i
	}
	ak = e + 1
	al = p + 9
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	if I == 0 {
		J = am
		K = I
		goto i
	}
	bs = 1
	if I == am&255 {
		ak = ak + bs
		al = al + bs
		goto L
	}
	J = am
	K = I
i:
	if K-J&255 == 0 {
		an = p
		goto h
	}
	bt = *(*int32)(unsafe.Add(a, uint32(p)+32))
	if bt != 0 {
		p = bt
		goto K
	}
J:
	m.StepsLeft = b - 1
	f = Fn7236(m, 36)
	a = m.M
	b = m.StepsLeft
	if f == 0 {
		goto M
	}
	bM = 0
	bP = *(*int64)(unsafe.Add(a, _consts[272]))
	*(*int64)(unsafe.Add(a, uint32(f))) = bP
	bu = f + 8
	if n == bM {
		goto N
	}
	base.MemoryCopy(m, bu, e, n)
N:
	bN = 0
	*(*uint8)(unsafe.Add(a, uint32(bu+n))) = uint8(bN)
	bO = *(*int32)(unsafe.Add(a, _consts[271]))
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = bO
	*(*int32)(unsafe.Add(a, _consts[271])) = f
M:
	if l0|f != 0 {
		goto O
	}
	bv = 10416340
P:
	an = bv
	goto h
O:
	bv = f
	goto P
}
func Fn7197(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b := m.M
	var an, a, y, r, ao, Q, ap, R, z, aq, ar, S, k, d, h, T int32
	var A, U, s, V, as, B, W, i, at, au, av, X, Y, aw, Z, t int32
	var C, aa, u, D, l, E, F, G, v, H, ax, ab, ac, j, g, e int32
	var f, w, ad, ae, af, ag, ah, ai, I, aj, J, ay, az, ak, K, aA int32
	var aB, aC, L, N, n, x, O, al, am, o, p, q, P int32
	_ = aw
	an = m.G0
	a = an - 208
	m.G0 = a
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = 1
	y = l2 * l1
	if y == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(a)+16)) = l2
	*(*int32)(unsafe.Add(b, uint32(a)+20)) = l2
	r = a + 16
g:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ao = *(*int32)(unsafe.Add(b, uint32(r)))
	Q = r + 4
	ap = *(*int32)(unsafe.Add(b, uint32(Q)))
	R = ao + l2 + ap
	*(*int32)(unsafe.Add(b, uint32(r+8))) = R
	if uint32(R) < uint32(y) {
		r = Q
		goto g
	}
	z = y - l2
	if 1 <= z {
		goto h
	}
	G = l0
	v = 1
	H = 0
i:
	m.StepsLeft = c - 1
	Fn7199(m, G, l2, l3, l4, a+8, v, 0, a+16)
	b = m.M
	c = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(b, uint32(a)+8))
	if v != 1 {
		goto d
	}
	if ab != 1 {
		goto d
	}
	if H == 0 {
		goto c
	}
d:
	ac = 0 - l2
	j = G + ac
	g = v
	e = ab
	f = H
b:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if 1 < g {
		goto j
	}
	w = base.I32_ctz(e + -1)
	if w != 0 {
		goto k
	}
	ad = base.I32_ctz(f)
	if ad == 0 {
		goto l
	}
	L = ad + 32
m:
	N = f
	n = L + -32
	x = 0
	O = L
e:
	al = int32(uint32(x) >> (uint(n) % 32))
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = al
	am = int32(int64(x<<(uint(32-n)%32)) | int64(int32(uint32(N)>>(uint(n)%32))))
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = am
	o = O + g
	p = am
	q = al
n:
	P = j + ac
	if o != 1 {
		j = P
		g = o
		e = p
		f = q
		goto b
	}
	if p != 1 {
		j = P
		g = o
		e = p
		f = q
		goto b
	}
	if q != 0 {
		j = P
		g = o
		e = p
		f = q
		goto b
	}
c:
	m.G0 = a + 208
	m.StepsLeft = c
	return
h:
	aq = *(*int32)(unsafe.Add(b, uint32(a)+12))
	ar = *(*int32)(unsafe.Add(b, uint32(a)+8))
	S = 1
	k = l0
	d = S
	h = S
	T = aq
	A = z
	U = ar
	s = 0
o:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	V = 3
	if h&V != V {
		goto p
	}
	m.StepsLeft = c - 1
	Fn7198(m, k, l2, l3, l4, d, a+16)
	b = m.M
	c = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	B = 2
	W = int32(uint32(s) >> (uint(B) % 32))
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = W
	u = d + B
	D = s<<30 | int32(uint32(h)>>(uint(B)%32))
	l = W
f:
	E = D | 1
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = E
	F = k + l2
	if uint32(F) < uint32(l0+z) {
		k = F
		d = u
		h = E
		T = l
		A = A - l2
		U = E
		s = l
		goto o
	}
	G = F
	v = u
	H = l
	goto i
p:
	i = d + -1
	at = *(*int32)(unsafe.Add(b, uint32(a+16+i<<2)))
	if uint32(at) < uint32(A) {
		goto q
	}
	m.StepsLeft = c - 1
	Fn7199(m, k, l2, l3, l4, a+8, d, 0, a+16)
	b = m.M
	c = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
r:
	if d != 1 {
		goto s
	}
	X = 1
	Y = s<<(uint(X)%32) | int32(uint32(h)>>31)
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = Y
	u = 0
	D = h << (uint(X) % 32)
	l = Y
	goto f
a:
	m.StepsLeft = c
	return
q:
	m.StepsLeft = c - 1
	Fn7198(m, k, l2, l3, l4, d, a+16)
	b = m.M
	c = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto r
s:
	aw = base.B2i32(31 < uint32(i))
	if 31 < uint32(i) {
		goto t
	}
	Z = T
u:
	if 31 < uint32(i) {
		goto v
	}
	t = i
w:
	if 31 < uint32(i) {
		goto x
	}
	C = h
y:
	aa = int32(int64(Z<<(uint(t)%32)) | int64(int32(uint32(C)>>(uint(32-t)%32))))
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = aa
	u = 1
	D = C << (uint(t) % 32)
	l = aa
	goto f
t:
	Z = U
	goto u
v:
	t = d + -33
	goto w
x:
	C = 0
	goto y
j:
	ag = 2
	ah = int32(uint32(e) >> 30)
	ai = f<<(uint(ag)%32) | ah
	I = 1
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = int32(uint32(ai) >> (uint(I) % 32))
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = ah<<31 | e<<(uint(I)%32)&2147483646 ^ 3
	aj = a + 16
	J = g + -2
	ay = *(*int32)(unsafe.Add(b, uint32(aj+J<<(uint(ag)%32))))
	m.StepsLeft = c - 1
	Fn7199(m, j-ay, l2, l3, l4, a+8, g+-1, I, aj)
	b = m.M
	c = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(b, uint32(a)+8))
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = int32(uint32(ak)>>31) | ai&-2
	K = 1
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = ak<<(uint(K)%32) | K
	m.StepsLeft = c - 1
	Fn7199(m, j, l2, l3, l4, a+8, J, K, a+16)
	b = m.M
	c = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	aB = *(*int32)(unsafe.Add(b, uint32(a)+12))
	aC = *(*int32)(unsafe.Add(b, uint32(a)+8))
	o = J
	p = aC
	q = aB
	goto n
k:
	af = 32
	if uint32(af) <= uint32(w) {
		L = af
		goto m
	}
	N = e
	n = w
	x = f
	O = w
	goto e
l:
	ae = 0
	N = e
	n = ae
	x = f
	O = ae
	goto e
}
