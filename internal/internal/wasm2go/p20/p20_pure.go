//go:build !arm64 && !amd64

package p20

import (
	base "github.com/syumai/go-php/internal/internal/wasm2go/base"
	_ "github.com/syumai/go-php/internal/internal/wasm2go/p14"
	"math"
	"unsafe"
)

func Fn404(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aV, g, ae, af, y, z, A, aW, ag, p, ah, aX, aY, aZ, a0, ai int32
	var h, w, a1, a2, q, a3, a4, a5, aj, a6, a7, ak, c, i, al, am int32
	var B, C, a8, a9, an, k, ba, bb, D, E, j, bc, ao, F, G, H int32
	var ap, aq, ar, I, as, J, bd, at, au, K, L, N, O, be, bf, av int32
	var aw, P, bg, l, bh, ax, ay, Q, R, S, T, bi, bj, az, aA, U int32
	var bk, V, aB, W, X, aC, aD, aE, Y, aF, aG, r, bl, Z, aa, ab int32
	var aH, aI, aJ, ac, aK, aL, d, n, s, bm, bn, bo, bp, bq, br, bs int32
	var bt, t, bu, bv, bw, bx, by, e, ad, bz, bA, bB, bC, bD, bE, f int32
	var aM, bF, bG, bH, bI, bJ, u, aN, bK, aO, bL, o, aP, bM, aQ, bN int32
	var x, bO, aR, bP, aS, bQ, bR, v, aT, bS, aU, bT int32
	var bU, bV, bW, bX int64
	aV = m.G0
	g = aV - 32
	m.G0 = g
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	af = 1
	y = ae & af
	z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	A = z + 16
	m.StepsLeft = b - 1
	aW = Fn18585(m, A)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	ag = Fn18573(m, A, 92, aW+af)
	a = m.M
	b = m.StepsLeft
	if ag != 0 {
		goto t
	}
	ak = ae
	c = z
	i = 0
u:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 0
	if ak&-256 != 2147483392 {
		goto g
	}
	al = *(*int32)(unsafe.Add(a, _consts[0]))
	if al != 0 {
		goto v
	}
	am = 13689600
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = *(*int32)(unsafe.Add(a, uint32(am)))
	if B == 0 {
		goto x
	}
	C = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if C != 0 {
		goto y
	}
z:
	am = B + 32
	goto w
t:
	p = *(*int32)(unsafe.Add(a, uint32(z)+12))
	ah = p&-8 + 24
	if y != 0 {
		goto A
	}
	m.StepsLeft = b - 1
	aZ = Fn5014(m, ah)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	ai = 22
	h = aZ
B:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = ai
	*(*int32)(unsafe.Add(a, uint32(h))) = 1
	w = h + 16
	if p != 0 {
		goto C
	}
D:
	a1 = 0
	*(*uint8)(unsafe.Add(a, uint32(p+w))) = uint8(a1)
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	q = w
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(q) < uint32(w+(ag-a2-16)) {
		goto F
	}
	a5 = *(*int32)(unsafe.Add(a, _consts[1]))
	m.StepsLeft = b - 1
	aj = m.T0[a5].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ak = a7
	c = aj
	i = aj
	goto u
A:
	m.StepsLeft = b - 1
	aX = Fn4964(m, ah)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY == 0 {
		ai = 150
		h = aX
		goto B
	}
a:
	m.StepsLeft = b
	return 0
C:
	base.MemoryCopy(m, w, A, p)
	goto D
F:
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(a3)+uint32(_consts[2]))))
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(a4)
	q = q + 1
	goto E
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
	D = 8866165
	E = *(*int32)(unsafe.Add(a, _consts[3]))
	if c == E {
		r = D
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bc = *(*int32)(unsafe.Add(a, uint32(E)+12))
	if j == bc {
		goto G
	}
H:
	if uint32(j) < 2 {
		goto h
	}
	bd = int32(*(*uint16)(unsafe.Add(a, uint32(j+c)+14)))
	if bd == 24412 {
		r = D
		goto c
	}
	if j == 3 {
		goto I
	}
	l = j
J:
	if 4 <= uint32(l) {
		goto K
	}
	if l == 2 {
		goto L
	}
	V = l
M:
	if uint32(V) < 3 {
		goto h
	}
	aB = V
N:
	W = aB + c + 13
	X = 8487946
	aC = 3
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if aD == aE {
		goto P
	}
	aG = aD - aE
Q:
	if aG != 0 {
		goto h
	}
R:
	r = 8866117
c:
	m.StepsLeft = b - 1
	Fn4499(m, 8192, r, 0)
	a = m.M
	b = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
h:
	Z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if Z == 24 {
		goto S
	}
	if y|base.B2i32(Z&-2 != 4) != 0 {
		goto l
	}
	d = c + 16
	n = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if Z == 4 {
		goto T
	}
	t = 0
	if n|32 != 102 {
		e = t
		goto b
	}
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if bu|32 != 97 {
		e = t
		goto b
	}
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if bv|32 != 108 {
		e = t
		goto b
	}
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	if bw|32 != 115 {
		e = t
		goto b
	}
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if bx|32 != 101 {
		e = t
		goto b
	}
	by = *(*int32)(unsafe.Add(a, _consts[4]))
	e = by
b:
	ad = e
m:
	if ad != 0 {
		goto d
	}
l:
	bz = *(*int32)(unsafe.Add(a, _consts[5]))
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if bA&1 != 0 {
		goto U
	}
	m.StepsLeft = b - 1
	bD = Fn4990(m)
	a = m.M
	b = m.StepsLeft
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	f = bD
V:
	bU = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(f))) = bX
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = 13
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = f
	m.StepsLeft = b - 1
	aM = Fn4571(m, bz, c, g+16)
	a = m.M
	b = m.StepsLeft
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	if aM == 0 {
		goto W
	}
	bH = *(*int32)(unsafe.Add(a, uint32(aM)))
	v = bH
e:
	if i == 0 {
		goto f
	}
	aT = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if aT&64 != 0 {
		goto f
	}
	bS = *(*int32)(unsafe.Add(a, uint32(i)))
	aU = bS - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = aU
	if aU != 0 {
		goto f
	}
	if aT&128 != 0 {
		goto X
	}
	m.StepsLeft = b - 1
	Fn4966(m, i)
	a = m.M
	b = m.StepsLeft
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
f:
	m.G0 = g + 32
	m.StepsLeft = b
	return v
n:
	if k == 0 {
		goto g
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if ba&64 == 0 {
		goto Y
	}
Z:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = k
	goto g
v:
	an = al
aa:
	k = an
	goto n
ab:
	a9 = *(*int32)(unsafe.Add(a, uint32(C)+104))
	an = a9
	goto aa
x:
	k = 0
	goto n
y:
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if a8 != 1 {
		goto ab
	}
	goto z
Y:
	bb = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = bb + 1
	goto Z
G:
	ao = 16
	F = 0
	if j == F {
		J = F
		goto o
	}
	G = c + ao
	H = E + ao
	ap = j
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if aq == ar {
		goto ad
	}
	J = aq - ar
o:
	if J == 0 {
		r = D
		goto c
	}
	goto H
ad:
	I = 1
	as = ap - I
	if as != 0 {
		G = G + I
		H = H + I
		ap = as
		goto ac
	}
	J = F
	goto o
p:
	r = 8866068
	goto c
I:
	at = c + 16
	au = 8451298
	if at == au {
		goto ae
	}
	K = at
	L = au
	N = 3
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if N == 0 {
		goto ag
	}
	O = 1
	be = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(bf)+uint32(_consts[2]))))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(be)+uint32(_consts[2]))))
	if av == aw {
		K = K + O
		L = L + O
		N = N - O
		goto af
	}
	P = av - aw
q:
	if P == 0 {
		goto p
	}
	bg = *(*int32)(unsafe.Add(a, uint32(c)+12))
	l = bg
	goto J
ae:
	P = 0
	goto q
ag:
	P = 0
	goto q
K:
	bh = *(*int32)(unsafe.Add(a, uint32(l+c)+12))
	if bh == 1952803932 {
		goto p
	}
	aB = l
	goto N
L:
	ax = c + 16
	ay = 8487989
	if ax == ay {
		goto ah
	}
	Q = ax
	R = ay
	S = 2
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if S == 0 {
		goto aj
	}
	T = 1
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(bj)+uint32(_consts[2]))))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(bi)+uint32(_consts[2]))))
	if az == aA {
		Q = Q + T
		R = R + T
		S = S - T
		goto ai
	}
	U = az - aA
r:
	if U == 0 {
		goto R
	}
	bk = *(*int32)(unsafe.Add(a, uint32(c)+12))
	V = bk
	goto M
ah:
	U = 0
	goto r
aj:
	U = 0
	goto r
P:
	Y = 1
	aF = aC - Y
	if aF != 0 {
		W = W + Y
		X = X + Y
		aC = aF
		goto O
	}
	aG = 0
	goto Q
d:
	*(*int32)(unsafe.Add(a, uint32(g))) = c
	m.StepsLeft = b - 1
	Fn4499(m, 2, 8855269, g)
	a = m.M
	b = m.StepsLeft
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aN = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if aN&64 != 0 {
		goto i
	}
	bK = *(*int32)(unsafe.Add(a, uint32(u)))
	aO = bK - 1
	*(*int32)(unsafe.Add(a, uint32(u))) = aO
	if aO != 0 {
		goto i
	}
	if aN&128 != 0 {
		goto ak
	}
	m.StepsLeft = b - 1
	Fn4966(m, u)
	a = m.M
	b = m.StepsLeft
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
i:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if o != 0 {
		goto al
	}
am:
	x = 0
	if y != 0 {
		v = x
		goto e
	}
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if bO == 0 {
		v = x
		goto e
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l0)))
	bP = *(*int32)(unsafe.Add(a, uint32(aR)))
	aS = bP - 1
	*(*int32)(unsafe.Add(a, uint32(aR))) = aS
	if aS != 0 {
		v = x
		goto e
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn4681(m, bQ)
	a = m.M
	b = m.StepsLeft
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	v = x
	goto e
S:
	aa = c + 16
	ab = 8997536
	aH = 24
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if aI == aJ {
		goto ao
	}
	aL = aI - aJ
ap:
	if aL != 0 {
		goto l
	}
	goto d
ao:
	ac = 1
	aK = aH - ac
	if aK != 0 {
		aa = aa + ac
		ab = ab + ac
		aH = aK
		goto an
	}
	aL = 0
	goto ap
T:
	s = 0
	if n != 78 {
		goto aq
	}
ar:
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if bm|32 != 117 {
		goto j
	}
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if bn|32 != 108 {
		goto j
	}
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	if bo|32 != 108 {
		goto j
	}
	bp = *(*int32)(unsafe.Add(a, _consts[6]))
	ad = bp
	goto m
s:
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if bq|32 != 114 {
		e = s
		goto b
	}
	br = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if br|32 != 117 {
		e = s
		goto b
	}
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	if bs|32 != 101 {
		e = s
		goto b
	}
	bt = *(*int32)(unsafe.Add(a, _consts[7]))
	ad = bt
	goto m
aq:
	if base.B2i32(n == 84)|base.B2i32(n == 116) != 0 {
		goto s
	}
	if n != 110 {
		e = s
		goto b
	}
	goto ar
j:
	if n != 84 {
		e = s
		goto b
	}
	goto s
U:
	m.StepsLeft = b - 1
	bB = Fn4964(m, 32)
	a = m.M
	b = m.StepsLeft
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	f = bB
	goto V
as:
	m.StepsLeft = b - 1
	Fn4966(m, f)
	a = m.M
	b = m.StepsLeft
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	goto d
W:
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if bG&1 == 0 {
		goto as
	}
	m.StepsLeft = b - 1
	Fn18598(m, f)
	a = m.M
	b = m.StepsLeft
	goto d
ak:
	m.StepsLeft = b - 1
	Fn18598(m, u)
	a = m.M
	b = m.StepsLeft
	goto i
al:
	aP = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if aP&64 != 0 {
		goto k
	}
	bM = *(*int32)(unsafe.Add(a, uint32(o)))
	aQ = bM - 1
	*(*int32)(unsafe.Add(a, uint32(o))) = aQ
	if aQ != 0 {
		goto k
	}
	if aP&128 != 0 {
		goto at
	}
	m.StepsLeft = b - 1
	Fn4966(m, o)
	a = m.M
	b = m.StepsLeft
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 0
	goto am
at:
	m.StepsLeft = b - 1
	Fn18598(m, o)
	a = m.M
	b = m.StepsLeft
	goto k
X:
	m.StepsLeft = b - 1
	Fn18598(m, i)
	a = m.M
	b = m.StepsLeft
	goto f
}
func Fn1033(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, nG, c, fX, fY, fZ, B, O, du, nH, nI, nJ, nK, aO, dv, dw int32
	var nL, nM, nN, nO, ax, e, f0, dx, nP, nQ, nR, nS, f1, dy, nT, nU int32
	var nV, nW, f2, dz, nX, nY, nZ, n0, f3, f4, dA, n1, n2, n3, n4, f5 int32
	var dB, n5, n6, n7, n8, f6, dC, n9, oa, ob, oc, f7, dD, od, oe, of int32
	var og, f8, cb, cc, oh, oi, oj, ok, ol, om, ay, dE, aP, f9, ga, gb int32
	var dF, cd, ce, dG, on, oo, op, oq, gc, dH, or, os, ot, ou, gd, dI int32
	var ov, ow, ox, oy, ge, gf, oz, dJ, ab, dK, oA, oB, oC, oD, az, gg int32
	var gh, gi, oE, gj, oF, dL, gk, gl, gm, oG, oH, gn, oI, dM, oJ, oK int32
	var oL, oM, gp, gq, gr, oN, d, dN, oO, oP, oQ, oR, dO, dP, oS, oT int32
	var oU, oV, gs, aQ, dQ, oW, oX, oY, oZ, gt, dR, o0, o1, o2, o3, dS int32
	var dT, o4, o5, o6, o7, dU, gu, cf, cg, ch, F, ci, C, aA, ac, gv int32
	var o8, gw, gx, ad, gy, o9, aR, gz, gA, gB, cj, ck, dV, dW, dX, dY int32
	var dZ, pa, pb, pc, pd, d0, pe, d1, gC, gD, gE, pf, aS, gF, gG, gH int32
	var gI, aB, pg, ph, d2, gJ, gK, pi, gL, pj, aT, gM, gN, pk, aU, gO int32
	var gP, gQ, gR, d3, gS, gT, cl, aV, pl, gU, gV, d4, gW, gX, gY, cm int32
	var gZ, pm, aW, g0, g1, g2, g3, w, g4, g5, g6, g7, aX, pn, aY, g8 int32
	var g9, po, aZ, ha, hb, hc, hd, he, hf, hg, hh, hi, a0, d5, d6, pp int32
	var a1, hj, hk, pq, hl, a2, hm, hn, ho, hp, a3, hq, x, pr, j, hr int32
	var hs, ht, hu, a4, hv, ps, a5, hw, hx, hy, hz, hA, cn, d7, pt, pu int32
	var d8, hB, pv, pw, hC, hD, a6, d9, px, py, pz, pA, hE, ea, eb, ec int32
	var pB, pC, pD, pE, ed, ee, pF, pG, pH, pI, ef, hF, ae, a7, a8, co int32
	var a9, hG, hH, cp, af, hI, hJ, ba, P, bb, bc, hK, hL, pJ, hM, hN int32
	var eg, pK, hO, pL, bd, be, bf, bg, bh, eh, pM, pN, pO, pP, bi, hP int32
	var hQ, ei, cq, cr, cs, hR, ej, hS, pQ, pR, hT, hU, ek, el, em, en int32
	var pS, eo, ep, eq, er, ag, es, ct, bj, hV, pT, bk, hW, hX, hY, pU int32
	var bl, hZ, h0, h1, h2, pV, bm, h3, h4, pW, bn, h5, h6, h7, h8, pX int32
	var bo, h9, ia, ib, ic, id, ie, ig, ih, ii, ij, ik, il, im, et, in int32
	var io, ip, iq, ir, is, eu, Q, it, pY, bp, iu, iv, iw, ix, ev, pZ int32
	var bq, iy, iz, p0, br, iA, iB, iC, iD, ew, p1, bs, iE, iF, cu, p2 int32
	var bt, iG, iH, iI, iJ, cv, iK, iL, p3, bu, iM, iN, iO, iP, p4, bv int32
	var iQ, iR, cw, p5, bw, iS, iT, iU, ex, iV, aC, iW, p6, iX, ey, ez int32
	var iY, cx, eA, p7, cy, eB, cz, eC, iZ, i0, i1, i2, i3, cA, cB, eD int32
	var i4, eE, eF, eG, i5, i6, i7, i8, aD, bx, i9, cC, eH, p8, G, ja int32
	var jb, aE, jc, cD, jd, je, eI, jf, jg, eJ, jh, ji, jj, p9, qa, jk int32
	var g, jl, jm, jn, by, bz, aF, jo, jp, eK, t, H, ah, jq, cE, eL int32
	var jr, js, jt, ju, jv, qb, ai, eM, jw, cF, jx, cG, eN, jy, jz, jA int32
	var jB, aG, bA, eO, jC, jD, qc, cH, eP, jE, jF, qd, jG, jH, jI, jJ int32
	var jK, qe, aH, bB, u, aI, jL, qf, bC, jM, jN, jO, jP, eQ, jQ, eR int32
	var qg, bD, jR, jS, jT, eS, jU, eT, qh, bE, jV, jW, jX, cI, jY, eU int32
	var qi, bF, jZ, j0, qj, bG, j1, j2, j3, j4, bH, j5, j6, qk, R, j7 int32
	var y, j8, j9, ka, kb, bI, ql, bJ, kc, kd, z, ke, kf, kg, kh, bK int32
	var qm, bL, ki, kj, qn, kk, bM, kl, eV, km, qo, bN, kn, ko, qp, bO int32
	var kp, kq, qq, bP, kr, ks, qr, bQ, kt, ku, kv, kw, kx, aJ, qs, ky int32
	var qt, kz, bR, kA, kB, kC, kD, bS, eW, kE, kF, cJ, aK, qu, eX, eY int32
	var p, kG, qv, k, kH, kI, kJ, kK, bT, qw, eZ, kL, kM int32
	var f, bU, cK, kN, kO, e0, e1, qx, qy, cL, bV, kP, kQ, qz, cM, e2 int64
	var qA, kR, kS, cN, q, S, cO, I, J, T, kT, qB, kU, qC, kV, kW int64
	var qD, qE, kX, kY, qF, qG, qH, qI, qJ, qK, qL, qM, cP, cQ, cR, cS int64
	var e3, e4, e5, e6, e7, e8, qN, e9, kZ, fa, aj, fb, k0, qO, qP, cT int64
	var cU, cV, qQ, qR, k1, k2, k3, k4, k5, k6, k7, k8, k9, la, lb, qS int64
	var cW, lc, qT, fc, ld, fd, ak, fe, le, qU, qV, cX, cY, cZ, qW, qX int64
	var lf, c0, lg, qY, lh, qZ, li, lj, q0, q1, lk, ll, q2, q3, q4, q5 int64
	var lm, K, v, ln, al, ff, lo, q6, lp, q7, lq, lr, ls, lt, fg, U int64
	var D, lu, lv, q8, lw, q9, lx, ly, ra, rb, lz, fh, am, fi, lA, rc int64
	var rd, c1, c2, c3, lB, re, lC, rf, lD, lE, rg, lF, rh, ri, fj, fk int64
	var fl, fm, r, fn, lG, rj, rk, lH, lI, rl, rm, rn, ro, lJ, lK, rp int64
	var rq, rr, rs, rt, ru, rv, rw, L, A, s, fo, lL, lM, lN, rx, ry int64
	var lO, lP, rz, rA, bW, bX, rB, rC, rD, rE, lQ, rF, lR, rG, lS, lT int64
	var rH, rI, lU, lV, rJ, rK, rL, rM, aL, aM, rN, rO, rP, lW, lX, bY int64
	var bZ, b0, c4, b1, b2, lY, b3, c5, lZ, fp, rQ, fq, fr, fs, rR, ft int64
	var fu, N, fv, l4, fw, an, fx, l5, rS, rT, c6, c7, c8, rU, rV, l6 int64
	var rW, l7, rX, l8, l9, rY, rZ, ma, mb, r0, r1, r2, r3, r4, r5, mc int64
	var r6, md, r7, me, mf, r8, r9, mg, mh, sa, sb, sc, sd, mi, se, mj int64
	var sf, mk, ml, sg, sh, mm, mn, si, sj, sk, sl, mo, sm, mp, sn, mq int64
	var mr, so, sp, ms, mt, sq, sr, ss, st, su, sv, mu, sw, mv, sx, mw int64
	var mx, sy, sz, my, mz, sA, sB, sC, sD, mA, sE, mB, sF, mC, mD, sG int64
	var sH, sI, sJ, sK, sL, mE, sM, mF, sN, mG, mH, sO, sP, mI, mJ, sQ int64
	var sR, sS, sT, mK, sU, mL, sV, mM, mN, sW, sX, sY, sZ, s0, s1, s2 int64
	var c9, mO, mP, fy, s3, s4, mQ, mR, s5, s6, s7, s8, mS, mT, s9, ta int64
	var tb, tc, td, te, tf, tg, mU, mV, th, ti, tj, tk, tl, tm, tn, to int64
	var mW, mX, fz, tp, tq, tr, ts, mY, tt, mZ, tu, m0, m1, tv, tw, tx int64
	var ty, da, fA, m2, fB, ao, fC, m3, tz, tA, db, dc, dd, m4, fD, ap int64
	var fE, m5, tB, tC, de, df, dg, tD, tE, m6, m7, tF, tG, m8, tH, m9 int64
	var tI, tJ, tK, tL, aq, ar, na, nb, nc, nd, ne, fF, as, fG, nf, tM int64
	var tN, dh, di, dj, tO, tP, tQ, tR, ng, fH, at, fI, nh, tS, tT, dk int64
	var dl, dm, tU, tV, tW, tX, ni, fJ, au, fK, nj, tY, tZ, dn, do, dp int64
	var t0, t1, t2, t3, nk, fL, av, fM, nl, t4, t5, dq, dr, ds, t6, t7 int64
	var t8, t9, V, W, l, nm, ua, aN, X, fN, nn, no, np, ub, nq, nr int64
	var Y, E, uc, ud, ue, uf, dt, Z, o, fO, ns, nt, aa, aw, fP, nu int64
	var ug, fQ, uh, fR, b4, b5, nv, nw, ui, uj, nx, ny, uk, ul, b6, b7 int64
	var um, un, uo, up, fS, fT, h, i int64
	var fU, nz, nA, b8, fV, nB, nC, b9, fW, nD, nE, ca, nF float64
	_ = qs
	n = 0
	f = 0
	nG = m.G0
	c = nG - 9088
	m.G0 = c
	switch l2 {
	case 0:
		fZ = n
		B = 24
		O = -149
		goto i
	case 1:
		goto an
	case 2:
		goto ao
	default:
		h = f
		i = f
	}
b:
	*(*int64)(unsafe.Add(a, uint32(l0))) = h
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = i
	m.G0 = c + 9088
	m.StepsLeft = b
	return
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	du = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	nH = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	if du != nH {
		goto ap
	}
	m.StepsLeft = b - 1
	nJ = Fn18452(m, l1)
	a = m.M
	b = m.StepsLeft
	nK = m.ExcPending
	if nK != 0 {
		goto a
	}
	aO = nJ
aq:
	if uint32(aO-9) < 5 {
		goto i
	}
	switch aO - 32 {
	case 0:
		goto i
	default:
	case 11, 13:
		goto ar
	}
	ax = aO
	e = 1
P:
	f0 = ax & -33
	if f0 == 73 {
		goto as
	}
	if f0 != 78 {
		goto at
	}
	dG = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	on = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	if dG != on {
		goto au
	}
	m.StepsLeft = b - 1
	op = Fn18452(m, l1)
	a = m.M
	b = m.StepsLeft
	oq = m.ExcPending
	if oq != 0 {
		goto a
	}
	gc = op
av:
	if gc&-33 != 65 {
		goto d
	}
	dH = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	or = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	if dH != or {
		goto aw
	}
	m.StepsLeft = b - 1
	ot = Fn18452(m, l1)
	a = m.M
	b = m.StepsLeft
	ou = m.ExcPending
	if ou != 0 {
		goto a
	}
	gd = ot
ax:
	if gd&-33 != 78 {
		goto d
	}
	dI = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ov = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	if dI != ov {
		goto ay
	}
	m.StepsLeft = b - 1
	ox = Fn18452(m, l1)
	a = m.M
	b = m.StepsLeft
	oy = m.ExcPending
	if oy != 0 {
		goto a
	}
	ge = ox
az:
	if ge == 40 {
		goto aA
	}
	kQ = 9223231299366420480
	qz = *(*int64)(unsafe.Add(a, uint32(l1)+88))
	if qz < 0 {
		h = f
		i = kQ
		goto b
	}
	oz = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = oz - 1
	h = f
	i = kQ
	goto b
Q:
	fZ = 1
	B = fX
	O = fY
	goto i
ao:
	fX = 113
	fY = -16494
	goto Q
an:
	fX = 53
	fY = -1074
	goto Q
ar:
	if aO == 45 {
		goto aB
	}
	dv = 1
aC:
	dw = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	nL = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	if dw != nL {
		goto aD
	}
	m.StepsLeft = b - 1
	nN = Fn18452(m, l1)
	a = m.M
	b = m.StepsLeft
	nO = m.ExcPending
	if nO != 0 {
		goto a
	}
	ax = nN
	e = dv
	goto P
ap:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = du + 1
	nI = int32(*(*uint8)(unsafe.Add(a, uint32(du))))
	aO = nI
	goto aq
a:
	m.StepsLeft = b
	return
aB:
	dv = -1
	goto aC
aD:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = dw + 1
	nM = int32(*(*uint8)(unsafe.Add(a, uint32(dw))))
	ax = nM
	e = dv
	goto P
v:
	fT = 0
	*(*int64)(unsafe.Add(a, uint32(l1)+88)) = fT
	qw = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	eZ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int64)(unsafe.Add(a, uint32(l1)+96)) = base.I64_extend_i32_s(qw - eZ)
	kL = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 1|base.B2i32(base.I64_extend_i32_s(kL-eZ) <= fT) != 0 {
		goto aE
	}
	kM = eZ + base.I32_wrap_i64(fT)
aF:
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = kM
	h = fS
	i = 0
	goto b
j:
	*(*int32)(unsafe.Add(a, uint32(c)+896)) = 0
	hG = base.B2i32(ae == 46)
	hH = ae - 48
	if hG|base.B2i32(uint32(hH) <= 9) != 0 {
		goto aG
	}
	ei = ae
	cq = n
	cr = n
	cs = n
	hR = a7
	ej = a8
	lY = bY
	b3 = f
aH:
	if hR != 0 {
		goto aI
	}
	c5 = b3
aJ:
	hS = 0
	if base.B2i32(ej == hS)|base.B2i32(ei&-33 != 69) == hS {
		goto aK
	}
	hT = 0
	hU = base.B2i32(ej == hT)
	if ei < hT {
		eo = cq
		ep = hU
		eq = cr
		er = cs
		ft = c5
		fu = b3
		goto R
	}
	ek = cq
	el = hU
	em = cr
	en = cs
	fr = c5
	fs = b3
aL:
	rR = *(*int64)(unsafe.Add(a, uint32(l1)+88))
	if rR < 0 {
		eo = ek
		ep = el
		eq = em
		er = en
		ft = fr
		fu = fs
		goto R
	}
	pS = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = pS - 1
	eo = ek
	ep = el
	eq = em
	er = en
	ft = fr
	fu = fs
R:
	if ep == 0 {
		ag = eo
		es = eq
		ct = er
		N = ft
		fv = fu
		goto S
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = 28
aM:
	fS = 0
	goto v
T:
	ec = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	pB = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	if ec != pB {
		goto aN
	}
	m.StepsLeft = b - 1
	pD = Fn18452(m, l1)
	a = m.M
	b = m.StepsLeft
	pE = m.ExcPending
	if pE != 0 {
		goto a
	}
	ed = pD
aO:
	if ed != 48 {
		goto aP
	}
	lW = f
aQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ee = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	pF = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	if ee != pF {
		goto aR
	}
	m.StepsLeft = b - 1
	pH = Fn18452(m, l1)
	a = m.M
	b = m.StepsLeft
	pI = m.ExcPending
	if pI != 0 {
		goto a
	}
	ef = pH
aS:
	lX = lW - 1
	if ef == 48 {
		lW = lX
		goto aQ
	}
	hF = 1
	ae = ef
	a7 = hF
	a8 = hF
	co = ea
	a9 = eb
	bY = lX
	goto j
aT:
	*(*int32)(unsafe.Add(a, _consts[8])) = 28
	fS = f
	goto v
at:
	if ax == 48 {
		goto aU
	}
	d8 = 0 - O
	hB = d8 - B
	if ax == 46 {
		hE = n
		ea = d8
		eb = hB
		goto T
	}
	ae = ax
	a7 = n
	a8 = n
	co = d8
	a9 = hB
	bY = f
	goto j
d:
	qA = *(*int64)(unsafe.Add(a, uint32(l1)+88))
	if 0 <= qA {
		goto aV
	}
aW:
	*(*int32)(unsafe.Add(a, _consts[8])) = 28
	fS = f
	goto v
as:
	dx = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	nP = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	if dx != nP {
		goto aX
	}
	m.StepsLeft = b - 1
	nR = Fn18452(m, l1)
	a = m.M
	b = m.StepsLeft
	nS = m.ExcPending
	if nS != 0 {
		goto a
	}
	f1 = nR
aY:
	if f1&-33 != 78 {
		goto d
	}
	dy = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	nT = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	if dy != nT {
		goto aZ
	}
	m.StepsLeft = b - 1
	nV = Fn18452(m, l1)
	a = m.M
	b = m.StepsLeft
	nW = m.ExcPending
	if nW != 0 {
		goto a
	}
	f2 = nV
a0:
	if f2&-33 != 70 {
		goto d
	}
	dz = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	nX = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	if dz != nX {
		goto a1
	}
	m.StepsLeft = b - 1
	nZ = Fn18452(m, l1)
	a = m.M
	b = m.StepsLeft
	n0 = m.ExcPending
	if n0 != 0 {
		goto a
	}
	f3 = nZ
a2:
	f4 = f3 & -33
	if f4 == 73 {
		goto a3
	}
	cc = 3
a4:
	bU = *(*int64)(unsafe.Add(a, uint32(l1)+88))
	if 0 <= bU {
		goto a5
	}
a6:
	if base.B2i32(l3 == 0)|base.B2i32(f4 != 73) != 0 {
		goto e
	}
	if 0 <= bU {
		goto a7
	}
a8:
	if 4294967291 < uint32(cc-5) {
		goto e
	}
	if 0 <= bU {
		goto a9
	}
ba:
	if 4294967291 < uint32(cc-6) {
		goto e
	}
	if 0 <= bU {
		goto bb
	}
bc:
	if base.B2i32(4294967291 < uint32(cc-7))|base.B2i32(bU < 0) != 0 {
		goto e
	}
	ol = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ol - 1
e:
	om = m.G0
	ay = om - 16
	m.G0 = ay
	dE = base.I32_reinterpret_f32(base.F32_mul(base.F32_convert_i32_s(e), math.Float32frombits(uint32(0x7f800000))))
	aP = dE & 8388607
	f9 = int32(uint32(dE) >> 23)
	ga = f9 & 255
	if ga != 0 {
		goto bd
	}
	gb = 0
	if aP == gb {
		cL = 0
		bV = f
		ce = gb
		goto w
	}
	cK = base.I64_extend_i32_u(aP)
	kN = 0
	dF = base.I32_clz(aP)
	cd = dF + 81
	if cd&64 != 0 {
		goto be
	}
	if cd == 0 {
		e0 = cK
		e1 = kN
		goto U
	}
	kO = base.I64_extend_i32_u(cd)
	e0 = cK << (uint(kO) % 64)
	e1 = kN<<(uint(kO)%64) | int64(uint64(cK)>>(uint(base.I64_extend_i32_u(64-cd))%64))
U:
	*(*int64)(unsafe.Add(a, uint32(ay))) = e0
	*(*int64)(unsafe.Add(a, uint32(ay)+8)) = e1
	qx = *(*int64)(unsafe.Add(a, uint32(ay)+8))
	qy = *(*int64)(unsafe.Add(a, uint32(ay)))
	cL = qx ^ 281474976710656
	bV = qy
	ce = 16265 - dF
w:
	*(*int64)(unsafe.Add(a, uint32(c))) = bV
	kP = base.I64_extend_i32_u(ce)<<48 | base.I64_extend_i32_u(int32(uint32(dE)>>31))<<63 | cL
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = kP
	m.G0 = ay + 16
	h = bV
	i = kP
	goto b
aX:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = dx + 1
	nQ = int32(*(*uint8)(unsafe.Add(a, uint32(dx))))
	f1 = nQ
	goto aY
aZ:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = dy + 1
	nU = int32(*(*uint8)(unsafe.Add(a, uint32(dy))))
	f2 = nU
	goto a0
a1:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = dz + 1
	nY = int32(*(*uint8)(unsafe.Add(a, uint32(dz))))
	f3 = nY
	goto a2
a3:
	dA = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	n1 = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	if dA != n1 {
		goto bf
	}
	m.StepsLeft = b - 1
	n3 = Fn18452(m, l1)
	a = m.M
	b = m.StepsLeft
	n4 = m.ExcPending
	if n4 != 0 {
		goto a
	}
	f5 = n3
bg:
	if f5&-33 != 78 {
		cb = 4
		goto x
	}
	dB = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	n5 = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	if dB != n5 {
		goto bh
	}
	m.StepsLeft = b - 1
	n7 = Fn18452(m, l1)
	a = m.M
	b = m.StepsLeft
	n8 = m.ExcPending
	if n8 != 0 {
		goto a
	}
	f6 = n7
bi:
	if f6&-33 != 73 {
		cb = 5
		goto x
	}
	dC = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	n9 = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	if dC != n9 {
		goto bj
	}
	m.StepsLeft = b - 1
	ob = Fn18452(m, l1)
	a = m.M
	b = m.StepsLeft
	oc = m.ExcPending
	if oc != 0 {
		goto a
	}
	f7 = ob
bk:
	if f7&-33 != 84 {
		cb = 6
		goto x
	}
	dD = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	od = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	if dD != od {
		goto bl
	}
	m.StepsLeft = b - 1
	of = Fn18452(m, l1)
	a = m.M
	b = m.StepsLeft
	og = m.ExcPending
	if og != 0 {
		goto a
	}
	f8 = of
bm:
	if f8&-33 == 89 {
		goto e
	}
	cb = 7
x:
	if l3 == 0 {
		goto d
	}
	cc = cb
	goto a4
bf:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = dA + 1
	n2 = int32(*(*uint8)(unsafe.Add(a, uint32(dA))))
	f5 = n2
	goto bg
bh:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = dB + 1
	n6 = int32(*(*uint8)(unsafe.Add(a, uint32(dB))))
	f6 = n6
	goto bi
bj:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = dC + 1
	oa = int32(*(*uint8)(unsafe.Add(a, uint32(dC))))
	f7 = oa
	goto bk
bl:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = dD + 1
	oe = int32(*(*uint8)(unsafe.Add(a, uint32(dD))))
	f8 = oe
	goto bm
a5:
	oh = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = oh - 1
	goto a6
a7:
	oi = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = oi - 1
	goto a8
a9:
	oj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = oj - 1
	goto ba
bb:
	ok = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ok - 1
	goto bc
bd:
	if ga == 255 {
		cL = base.I64_extend_i32_u(aP) << 25
		bV = f
		ce = 32767
		goto w
	}
	cL = base.I64_extend_i32_u(aP) << 25
	bV = f
	ce = f9&255 + 16256
	goto w
be:
	e0 = 0
	e1 = cK << (uint(base.I64_extend_i32_u(dF+17)) % 64)
	goto U
au:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = dG + 1
	oo = int32(*(*uint8)(unsafe.Add(a, uint32(dG))))
	gc = oo
	goto av
aw:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = dH + 1
	os = int32(*(*uint8)(unsafe.Add(a, uint32(dH))))
	gd = os
	goto ax
bn:
	dJ = gf
	ab = gf
bo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dK = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	oA = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	if dK != oA {
		goto bp
	}
	m.StepsLeft = b - 1
	oC = Fn18452(m, l1)
	a = m.M
	b = m.StepsLeft
	oD = m.ExcPending
	if oD != 0 {
		goto a
	}
	az = oC
bq:
	gg = 26
	gh = 0
	if base.B2i32(base.B2i32(uint32(az-48) < 10)|base.B2i32(uint32(az-65) < uint32(gg))|base.B2i32(az == 95) == gh)&base.B2i32(uint32(gg) <= uint32(az-97)) == gh {
		goto br
	}
	cM = 9223231299366420480
	if az == 41 {
		h = f
		i = cM
		goto b
	}
	e2 = *(*int64)(unsafe.Add(a, uint32(l1)+88))
	if 0 <= e2 {
		goto bs
	}
bt:
	if l3 == 0 {
		goto aT
	}
	if ab == 0 {
		h = f
		i = cM
		goto b
	}
	if ab&3 != 0 {
		goto bu
	}
	gk = ab
bv:
	if uint32(ab) < 4 {
		h = f
		i = cM
		goto b
	}
	gl = gk
bw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gm = base.B2i32(e2 < 0)
	if gm == 0 {
		goto bx
	}
by:
	if gm == 0 {
		goto bz
	}
bA:
	gn = gl - 4
	if gn != 0 {
		gl = gn
		goto bw
	}
	h = f
	i = cM
	goto b
ay:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = dI + 1
	ow = int32(*(*uint8)(unsafe.Add(a, uint32(dI))))
	ge = ow
	goto az
aA:
	gf = 1
	goto bn
bp:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = dK + 1
	oB = int32(*(*uint8)(unsafe.Add(a, uint32(dK))))
	az = oB
	goto bq
br:
	gi = 1
	dJ = dJ + gi
	ab = ab + gi
	goto bo
bs:
	oE = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = oE - 1
	goto bt
bu:
	gj = 0
bB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 0 <= e2 {
		goto bC
	}
bD:
	dL = gj + 1
	if dJ&3 != dL {
		gj = dL
		goto bB
	}
	gk = ab - dL
	goto bv
bC:
	oF = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = oF - 1
	goto bD
bx:
	oG = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = oG - 3
	goto by
bz:
	oH = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = oH - 1
	goto bA
aV:
	oI = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = oI - 1
	goto aW
V:
	hD = d7 - B
	a6 = hC
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if a6 != 48 {
		goto bE
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	px = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	if d9 != px {
		goto bF
	}
	m.StepsLeft = b - 1
	pz = Fn18452(m, l1)
	a = m.M
	b = m.StepsLeft
	pA = m.ExcPending
	if pA != 0 {
		goto a
	}
	a6 = pz
	goto W
bG:
	m.StepsLeft = b - 1
	pv = Fn18452(m, l1)
	a = m.M
	b = m.StepsLeft
	pw = m.ExcPending
	if pw != 0 {
		goto a
	}
	hC = pv
	goto V
aU:
	dM = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	oJ = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	if dM != oJ {
		goto bH
	}
	m.StepsLeft = b - 1
	oL = Fn18452(m, l1)
	a = m.M
	b = m.StepsLeft
	oM = m.ExcPending
	if oM != 0 {
		goto a
	}
	gp = oL
bI:
	if gp&-33 == 88 {
		goto bJ
	}
	hz = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	rP = *(*int64)(unsafe.Add(a, uint32(l1)+88))
	if 0 <= rP {
		goto bK
	}
	cn = hz
bL:
	d7 = 0 - O
	pt = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	if cn == pt {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = cn + 1
	pu = int32(*(*uint8)(unsafe.Add(a, uint32(cn))))
	hC = pu
	goto V
bH:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = dM + 1
	oK = int32(*(*uint8)(unsafe.Add(a, uint32(dM))))
	gp = oK
	goto bI
bJ:
	gq = c + 16
	gr = 0
	oN = m.G0
	d = oN - 416
	m.G0 = d
	dN = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	oO = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	if dN != oO {
		goto bM
	}
	m.StepsLeft = b - 1
	oQ = Fn18452(m, l1)
	a = m.M
	b = m.StepsLeft
	oR = m.ExcPending
	if oR != 0 {
		goto a
	}
	dO = oQ
bN:
	switch dO - 46 {
	case 0:
		gt = 0
		goto X
	default:
		cf = dO
		cg = gr
		ch = n
		cN = f
	case 2:
		goto bO
	}
y:
	F = cf
	ci = cg
	C = gr
	aA = ch
	ac = n
	q = f
	S = 4611404543450677248
	cO = cN
	I = f
	J = f
	T = f
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gv = F - 48
	if uint32(gv) < 10 {
		gx = F
		goto Z
	}
	o8 = base.B2i32(F != 46)
	gw = F | 32
	if o8&base.B2i32(5 < uint32(gw-97)) != 0 {
		goto aa
	}
	if F != 46 {
		gx = gw
		goto Z
	}
	if aA != 0 {
		goto aa
	}
	dV = ci
	dW = C
	dX = 1
	dY = ac
	e3 = q
	e4 = S
	e5 = q
	e6 = I
	e7 = J
	e8 = T
bP:
	dZ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	pa = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	if dZ != pa {
		goto bQ
	}
	m.StepsLeft = b - 1
	pc = Fn18452(m, l1)
	a = m.M
	b = m.StepsLeft
	pd = m.ExcPending
	if pd != 0 {
		goto a
	}
	F = pc
	ci = dV
	C = dW
	aA = dX
	ac = dY
	q = e3
	S = e4
	cO = e5
	I = e6
	J = e7
	T = e8
	goto Y
bM:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = dN + 1
	oP = int32(*(*uint8)(unsafe.Add(a, uint32(dN))))
	dO = oP
	goto bN
X:
	dR = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o0 = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	if dR != o0 {
		goto bR
	}
	m.StepsLeft = b - 1
	o2 = Fn18452(m, l1)
	a = m.M
	b = m.StepsLeft
	o3 = m.ExcPending
	if o3 != 0 {
		goto a
	}
	dS = o2
bS:
	if dS != 48 {
		goto bT
	}
	kR = f
bU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dT = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o4 = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	if dT != o4 {
		goto bV
	}
	m.StepsLeft = b - 1
	o6 = Fn18452(m, l1)
	a = m.M
	b = m.StepsLeft
	o7 = m.ExcPending
	if o7 != 0 {
		goto a
	}
	dU = o6
bW:
	kS = kR - 1
	if dU == 48 {
		kR = kS
		goto bU
	}
	gu = 1
	cf = dU
	cg = gu
	ch = gu
	cN = kS
	goto y
bO:
	dP = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	oS = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	if dP != oS {
		goto bX
	}
	m.StepsLeft = b - 1
	oU = Fn18452(m, l1)
	a = m.M
	b = m.StepsLeft
	oV = m.ExcPending
	if oV != 0 {
		goto a
	}
	gs = oU
bY:
	aQ = gs
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aQ != 48 {
		goto bZ
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	oW = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	if dQ != oW {
		goto b0
	}
	m.StepsLeft = b - 1
	oY = Fn18452(m, l1)
	a = m.M
	b = m.StepsLeft
	oZ = m.ExcPending
	if oZ != 0 {
		goto a
	}
	aQ = oY
	goto ab
bX:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = dP + 1
	oT = int32(*(*uint8)(unsafe.Add(a, uint32(dP))))
	gs = oT
	goto bY
b1:
	cf = aQ
	cg = 1
	ch = n
	cN = f
	goto y
bZ:
	if aQ != 46 {
		goto b1
	}
	gt = 1
	goto X
b0:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = dQ + 1
	oX = int32(*(*uint8)(unsafe.Add(a, uint32(dQ))))
	aQ = oX
	goto ab
bR:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = dR + 1
	o1 = int32(*(*uint8)(unsafe.Add(a, uint32(dR))))
	dS = o1
	goto bS
bT:
	cf = dS
	cg = gt
	ch = 1
	cN = f
	goto y
bV:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = dT + 1
	o5 = int32(*(*uint8)(unsafe.Add(a, uint32(dT))))
	dU = o5
	goto bW
b2:
	if ci == 0 {
		goto b3
	}
	if 7 < q {
		aB = C
		goto ac
	}
	k1 = 0
	k2 = (k1 - q) & 7
	if k2 == k1 {
		goto b4
	}
	gG = C
	k3 = q
	k4 = k2
b5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k5 = 1
	k6 = k3 + k5
	gH = gG << 4
	k7 = k4 - k5
	if k7 != 0 {
		gG = gH
		k3 = k6
		k4 = k7
		goto b5
	}
	gI = gH
	k8 = k6
b6:
	if uint64(q-1) < 7 {
		aB = gI
		goto ac
	}
	k9 = k8 - 8
b7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	la = k9 + 8
	if la != 0 {
		k9 = la
		goto b7
	}
	aB = 0
ac:
	if F&-33 == 80 {
		goto b8
	}
	lc = 0
	qT = *(*int64)(unsafe.Add(a, uint32(l1)+88))
	if qT < lc {
		fc = lc
		goto ad
	}
b9:
	pi = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = pi - 1
ca:
	fc = 0
ad:
	if aB == 0 {
		goto cb
	}
	if aA != 0 {
		goto cc
	}
	lf = q
cd:
	c0 = lf<<2 + fc - 32
	if base.I64_extend_i32_u(0-O) < c0 {
		goto ce
	}
	if base.I64_extend_i32_s(O-226) <= c0 {
		goto cf
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = 68
	hv = d + 208
	ps = m.G0
	a5 = ps - 16
	m.G0 = a5
	if e != 0 {
		goto cg
	}
	lS = 0
	lT = 0
ch:
	*(*int64)(unsafe.Add(a, uint32(hv))) = lT
	*(*int64)(unsafe.Add(a, uint32(hv)+8)) = lS
	m.G0 = a5 + 16
	rH = *(*int64)(unsafe.Add(a, uint32(d)+208))
	rI = *(*int64)(unsafe.Add(a, uint32(d)+216))
	lU = 0
	lV = 281474976710656
	m.StepsLeft = b - 1
	Fn18611(m, d+192, rH, rI, lU, lV)
	a = m.M
	b = m.StepsLeft
	rJ = *(*int64)(unsafe.Add(a, uint32(d)+192))
	rK = *(*int64)(unsafe.Add(a, uint32(d)+200))
	m.StepsLeft = b - 1
	Fn18611(m, d+176, rJ, rK, lU, lV)
	a = m.M
	b = m.StepsLeft
	rL = *(*int64)(unsafe.Add(a, uint32(d)+176))
	rM = *(*int64)(unsafe.Add(a, uint32(d)+184))
	aL = rL
	aM = rM
f:
	*(*int64)(unsafe.Add(a, uint32(gq))) = aL
	*(*int64)(unsafe.Add(a, uint32(gq)+8)) = aM
	m.G0 = d + 416
	rN = *(*int64)(unsafe.Add(a, uint32(c)+24))
	rO = *(*int64)(unsafe.Add(a, uint32(c)+16))
	h = rO
	i = rN
	goto b
aa:
	goto b2
Z:
	if 57 < F {
		goto ci
	}
	ad = gv
cj:
	if q <= 7 {
		goto ck
	}
	if uint64(q) <= 28 {
		goto cl
	}
	if base.B2i32(ad == 0)|ac != 0 {
		cj = C
		ck = ac
		cP = S
		cQ = I
		cR = J
		cS = T
		goto z
	}
	m.StepsLeft = b - 1
	Fn18611(m, d+80, T, S, 0, 4611123068473966592)
	a = m.M
	b = m.StepsLeft
	qJ = *(*int64)(unsafe.Add(a, uint32(d)+80))
	qK = *(*int64)(unsafe.Add(a, uint32(d)+88))
	m.StepsLeft = b - 1
	Fn18603(m, d - -64, qJ, qK, I, J)
	a = m.M
	b = m.StepsLeft
	qL = *(*int64)(unsafe.Add(a, uint32(d)+72))
	qM = *(*int64)(unsafe.Add(a, uint32(d)+64))
	cj = C
	ck = 1
	cP = S
	cQ = qM
	cR = qL
	cS = T
z:
	dV = 1
	dW = cj
	dX = aA
	dY = ck
	e3 = q + 1
	e4 = cP
	e5 = cO
	e6 = cQ
	e7 = cR
	e8 = cS
	goto bP
ci:
	ad = gx - 87
	goto cj
ck:
	cj = ad + C<<4
	ck = ac
	cP = S
	cQ = I
	cR = J
	cS = T
	goto z
cl:
	gy = d + 48
	o9 = m.G0
	aR = o9 - 16
	m.G0 = aR
	if ad != 0 {
		goto cm
	}
	kV = 0
	kW = 0
cn:
	*(*int64)(unsafe.Add(a, uint32(gy))) = kW
	*(*int64)(unsafe.Add(a, uint32(gy)+8)) = kV
	m.G0 = aR + 16
	m.StepsLeft = b - 1
	Fn18611(m, d+32, T, S, 0, 4610278643543834624)
	a = m.M
	b = m.StepsLeft
	qD = *(*int64)(unsafe.Add(a, uint32(d)+48))
	qE = *(*int64)(unsafe.Add(a, uint32(d)+56))
	kX = *(*int64)(unsafe.Add(a, uint32(d)+32))
	kY = *(*int64)(unsafe.Add(a, uint32(d)+40))
	m.StepsLeft = b - 1
	Fn18611(m, d+16, qD, qE, kX, kY)
	a = m.M
	b = m.StepsLeft
	qF = *(*int64)(unsafe.Add(a, uint32(d)+16))
	qG = *(*int64)(unsafe.Add(a, uint32(d)+24))
	m.StepsLeft = b - 1
	Fn18603(m, d, qF, qG, I, J)
	a = m.M
	b = m.StepsLeft
	qH = *(*int64)(unsafe.Add(a, uint32(d)+8))
	qI = *(*int64)(unsafe.Add(a, uint32(d)))
	cj = C
	ck = ac
	cP = kY
	cQ = qI
	cR = qH
	cS = kX
	goto z
cm:
	gz = ad >> 31
	gA = ad ^ gz - gz
	kT = 0
	gB = base.I32_clz(gA)
	m.StepsLeft = b - 1
	Fn18614(m, aR, base.I64_extend_i32_u(gA), kT, gB+81)
	a = m.M
	b = m.StepsLeft
	qB = *(*int64)(unsafe.Add(a, uint32(aR)+8))
	if ad < 0 {
		goto co
	}
	kU = kT
cp:
	qC = *(*int64)(unsafe.Add(a, uint32(aR)))
	kV = qB ^ 281474976710656 + base.I64_extend_i32_u(16414-gB)<<48 | kU
	kW = qC
	goto cn
co:
	kU = int64(-9223372036854775807 - 1)
	goto cp
bQ:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = dZ + 1
	pb = int32(*(*uint8)(unsafe.Add(a, uint32(dZ))))
	F = pb
	ci = dV
	C = dW
	aA = dX
	ac = dY
	q = e3
	S = e4
	cO = e5
	I = e6
	J = e7
	T = e8
	goto Y
b3:
	qN = *(*int64)(unsafe.Add(a, uint32(l1)+88))
	if 0 <= qN {
		goto cq
	}
	if l3 != 0 {
		goto A
	}
cr:
	e9 = 0
	*(*int64)(unsafe.Add(a, uint32(l1)+88)) = e9
	pe = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	d1 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int64)(unsafe.Add(a, uint32(l1)+96)) = base.I64_extend_i32_s(pe - d1)
	gC = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 1|base.B2i32(base.I64_extend_i32_s(gC-d1) <= e9) != 0 {
		goto cs
	}
	gD = d1 + base.I32_wrap_i64(e9)
ct:
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = gD
A:
	gE = d + 96
	kZ = 0
	pf = m.G0
	aS = pf - 16
	m.G0 = aS
	fa = base.I64_reinterpret_f64(base.F64_copysign(float64(0), base.F64_convert_i32_s(e)))
	aj = fa & 4503599627370495
	fb = int64(uint64(fa)>>52) & 2047
	if base.B2i32(fb == kZ) == 0 {
		goto cu
	}
	if aj == 0 {
		goto cv
	}
	gF = base.I32_wrap_i64(base.I64_clz(aj))
	m.StepsLeft = b - 1
	Fn18614(m, aS, aj, 0, gF+49)
	a = m.M
	b = m.StepsLeft
	qO = *(*int64)(unsafe.Add(a, uint32(aS)+8))
	qP = *(*int64)(unsafe.Add(a, uint32(aS)))
	cT = base.I64_extend_i32_u(15372 - gF)
	cU = qO ^ 281474976710656
	cV = qP
B:
	*(*int64)(unsafe.Add(a, uint32(gE))) = cV
	*(*int64)(unsafe.Add(a, uint32(gE)+8)) = fa&int64(-9223372036854775807-1) | cT<<48 | cU
	m.G0 = aS + 16
	qQ = *(*int64)(unsafe.Add(a, uint32(d)+96))
	qR = *(*int64)(unsafe.Add(a, uint32(d)+104))
	aL = qQ
	aM = qR
	goto f
cq:
	d0 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = d0 - 1
	if l3 == 0 {
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = d0 - 2
	if aA == 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = d0 - 3
	goto A
cs:
	gD = gC
	goto ct
cu:
	if fb == 2047 {
		cT = 32767
		cU = int64(uint64(aj) >> 4)
		cV = aj << 60
		goto B
	}
	cT = fb + 15360
	cU = int64(uint64(aj) >> 4)
	cV = aj << 60
	goto B
cv:
	k0 = 0
	cT = k0
	cU = kZ
	cV = k0
	goto B
b4:
	gI = C
	k8 = q
	goto b6
b8:
	m.StepsLeft = b - 1
	lb = Fn1034(m, l1, l3)
	a = m.M
	b = m.StepsLeft
	pg = m.ExcPending
	if pg != 0 {
		goto a
	}
	if lb != int64(-9223372036854775807-1) {
		fc = lb
		goto ad
	}
	if l3 != 0 {
		goto cw
	}
	cW = 0
	*(*int64)(unsafe.Add(a, uint32(l1)+88)) = cW
	ph = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	d2 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int64)(unsafe.Add(a, uint32(l1)+96)) = base.I64_extend_i32_s(ph - d2)
	gJ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 1|base.B2i32(base.I64_extend_i32_s(gJ-d2) <= cW) != 0 {
		goto cx
	}
	gK = d2 + base.I32_wrap_i64(cW)
cy:
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = gK
	aL = cW
	aM = 0
	goto f
cw:
	qS = *(*int64)(unsafe.Add(a, uint32(l1)+88))
	if 0 <= qS {
		goto b9
	}
	goto ca
cx:
	gK = gJ
	goto cy
cb:
	gL = d + 112
	ld = 0
	pj = m.G0
	aT = pj - 16
	m.G0 = aT
	fd = base.I64_reinterpret_f64(base.F64_copysign(float64(0), base.F64_convert_i32_s(e)))
	ak = fd & 4503599627370495
	fe = int64(uint64(fd)>>52) & 2047
	if base.B2i32(fe == ld) == 0 {
		goto cz
	}
	if ak == 0 {
		goto cA
	}
	gM = base.I32_wrap_i64(base.I64_clz(ak))
	m.StepsLeft = b - 1
	Fn18614(m, aT, ak, 0, gM+49)
	a = m.M
	b = m.StepsLeft
	qU = *(*int64)(unsafe.Add(a, uint32(aT)+8))
	qV = *(*int64)(unsafe.Add(a, uint32(aT)))
	cX = base.I64_extend_i32_u(15372 - gM)
	cY = qU ^ 281474976710656
	cZ = qV
C:
	*(*int64)(unsafe.Add(a, uint32(gL))) = cZ
	*(*int64)(unsafe.Add(a, uint32(gL)+8)) = fd&int64(-9223372036854775807-1) | cX<<48 | cY
	m.G0 = aT + 16
	qW = *(*int64)(unsafe.Add(a, uint32(d)+112))
	qX = *(*int64)(unsafe.Add(a, uint32(d)+120))
	aL = qW
	aM = qX
	goto f
cz:
	if fe == 2047 {
		cX = 32767
		cY = int64(uint64(ak) >> 4)
		cZ = ak << 60
		goto C
	}
	cX = fe + 15360
	cY = int64(uint64(ak) >> 4)
	cZ = ak << 60
	goto C
cA:
	le = 0
	cX = le
	cY = ld
	cZ = le
	goto C
cc:
	lf = cO
	goto cd
ce:
	*(*int32)(unsafe.Add(a, _consts[8])) = 68
	gN = d + 160
	pk = m.G0
	aU = pk - 16
	m.G0 = aU
	if e != 0 {
		goto cB
	}
	li = 0
	lj = 0
cC:
	*(*int64)(unsafe.Add(a, uint32(gN))) = lj
	*(*int64)(unsafe.Add(a, uint32(gN)+8)) = li
	m.G0 = aU + 16
	q0 = *(*int64)(unsafe.Add(a, uint32(d)+160))
	q1 = *(*int64)(unsafe.Add(a, uint32(d)+168))
	lk = -1
	ll = 9223090561878065151
	m.StepsLeft = b - 1
	Fn18611(m, d+144, q0, q1, lk, ll)
	a = m.M
	b = m.StepsLeft
	q2 = *(*int64)(unsafe.Add(a, uint32(d)+144))
	q3 = *(*int64)(unsafe.Add(a, uint32(d)+152))
	m.StepsLeft = b - 1
	Fn18611(m, d+128, q2, q3, lk, ll)
	a = m.M
	b = m.StepsLeft
	q4 = *(*int64)(unsafe.Add(a, uint32(d)+128))
	q5 = *(*int64)(unsafe.Add(a, uint32(d)+136))
	aL = q4
	aM = q5
	goto f
cB:
	gO = e >> 31
	gP = e ^ gO - gO
	lg = 0
	gQ = base.I32_clz(gP)
	m.StepsLeft = b - 1
	Fn18614(m, aU, base.I64_extend_i32_u(gP), lg, gQ+81)
	a = m.M
	b = m.StepsLeft
	qY = *(*int64)(unsafe.Add(a, uint32(aU)+8))
	if e < 0 {
		goto cD
	}
	lh = lg
cE:
	qZ = *(*int64)(unsafe.Add(a, uint32(aU)))
	li = qY ^ 281474976710656 + base.I64_extend_i32_u(16414-gQ)<<48 | lh
	lj = qZ
	goto cC
cD:
	lh = int64(-9223372036854775807 - 1)
	goto cE
cf:
	if 0 <= aB {
		goto cF
	}
	d4 = aB
	fg = c0
	U = I
	D = J
cG:
	lu = fg + base.I64_extend_i32_u(32-O)
	gW = base.I32_wrap_i64(lu)
	gX = 0
	if gX < gW {
		goto cH
	}
	gY = gX
cI:
	if lu < base.I64_extend_i32_u(B) {
		goto cJ
	}
	cm = B
cK:
	if 113 <= uint32(cm) {
		goto cL
	}
	g3 = d + 352
	fU = float64(1)
	w = 144 - cm
	if 1024 <= w {
		goto cM
	}
	if -1023 < w {
		b8 = fU
		aX = w
		goto k
	}
	nA = base.F64_mul(fU, float64(2.004168360008973e-292))
	if 4294965304 < uint32(w) {
		goto cN
	}
	g6 = -2960
	if uint32(w) <= uint32(g6) {
		goto cO
	}
	g7 = w
cP:
	b8 = base.F64_mul(nA, float64(2.004168360008973e-292))
	aX = g7 + 1938
k:
	lz = 0
	pn = m.G0
	aY = pn - 16
	m.G0 = aY
	fh = base.I64_reinterpret_f64(base.F64_mul(b8, base.F64_reinterpret_i64(base.I64_extend_i32_u(aX+1023)<<52)))
	am = fh & 4503599627370495
	fi = int64(uint64(fh)>>52) & 2047
	if base.B2i32(fi == lz) == 0 {
		goto cQ
	}
	if am == 0 {
		goto cR
	}
	g8 = base.I32_wrap_i64(base.I64_clz(am))
	m.StepsLeft = b - 1
	Fn18614(m, aY, am, 0, g8+49)
	a = m.M
	b = m.StepsLeft
	rc = *(*int64)(unsafe.Add(a, uint32(aY)+8))
	rd = *(*int64)(unsafe.Add(a, uint32(aY)))
	c1 = base.I64_extend_i32_u(15372 - g8)
	c2 = rc ^ 281474976710656
	c3 = rd
D:
	*(*int64)(unsafe.Add(a, uint32(g3))) = c3
	*(*int64)(unsafe.Add(a, uint32(g3)+8)) = fh&int64(-9223372036854775807-1) | c1<<48 | c2
	m.G0 = aY + 16
	g9 = d + 336
	po = m.G0
	aZ = po - 16
	m.G0 = aZ
	if e != 0 {
		goto cS
	}
	lD = 0
	lE = 0
cT:
	*(*int64)(unsafe.Add(a, uint32(g9))) = lE
	*(*int64)(unsafe.Add(a, uint32(g9)+8)) = lD
	m.G0 = aZ + 16
	rg = *(*int64)(unsafe.Add(a, uint32(d)+360))
	lF = *(*int64)(unsafe.Add(a, uint32(d)+344))
	rh = *(*int64)(unsafe.Add(a, uint32(d)+336))
	ri = *(*int64)(unsafe.Add(a, uint32(d)+352))
	fj = lF
	fk = rh
	fl = rg&9223372036854775807 | lF&int64(-9223372036854775807-1)
	fm = ri
cU:
	hd = d + 320
	he = 1
	r = 0
	fn = D & 9223372036854775807
	lG = 9223090561878065152
	if fn == lG {
		goto cV
	}
	hf = base.B2i32(uint64(lG) < uint64(fn))
cW:
	if hf != 0 {
		hi = he
		goto cX
	}
	if U|r|(fn|0) == 0 {
		goto cY
	}
	if 0 <= D&r {
		goto cZ
	}
	if D == r {
		goto c0
	}
	hh = base.B2i32(r < D)
c1:
	if hh != 0 {
		goto c2
	}
	hi = base.B2i32(U^r|(D^r) != 0)
cX:
	a0 = hi
l:
	d5 = base.B2i32(d4&he == 0) & (base.B2i32(a0 != 0) & base.B2i32(uint32(cm) < 32))
	d6 = d4 | d5
	pp = m.G0
	a1 = pp - 16
	m.G0 = a1
	if d6 != 0 {
		goto c3
	}
	lH = 0
	lI = 0
c4:
	*(*int64)(unsafe.Add(a, uint32(hd))) = lI
	*(*int64)(unsafe.Add(a, uint32(hd)+8)) = lH
	m.G0 = a1 + 16
	rl = *(*int64)(unsafe.Add(a, uint32(d)+320))
	rm = *(*int64)(unsafe.Add(a, uint32(d)+328))
	m.StepsLeft = b - 1
	Fn18611(m, d+304, fk, fj, rl, rm)
	a = m.M
	b = m.StepsLeft
	rn = *(*int64)(unsafe.Add(a, uint32(d)+304))
	ro = *(*int64)(unsafe.Add(a, uint32(d)+312))
	m.StepsLeft = b - 1
	Fn18603(m, d+272, rn, ro, fm, fl)
	a = m.M
	b = m.StepsLeft
	if d5 != 0 {
		goto c5
	}
	lJ = U
c6:
	if d5 != 0 {
		goto c7
	}
	lK = D
c8:
	m.StepsLeft = b - 1
	Fn18611(m, d+288, fk, fj, lJ, lK)
	a = m.M
	b = m.StepsLeft
	rp = *(*int64)(unsafe.Add(a, uint32(d)+288))
	rq = *(*int64)(unsafe.Add(a, uint32(d)+296))
	rr = *(*int64)(unsafe.Add(a, uint32(d)+272))
	rs = *(*int64)(unsafe.Add(a, uint32(d)+280))
	m.StepsLeft = b - 1
	Fn18603(m, d+256, rp, rq, rr, rs)
	a = m.M
	b = m.StepsLeft
	hk = d + 240
	rt = *(*int64)(unsafe.Add(a, uint32(d)+256))
	ru = *(*int64)(unsafe.Add(a, uint32(d)+264))
	pq = m.G0
	hl = 16
	a2 = pq - hl
	m.G0 = a2
	m.StepsLeft = b - 1
	Fn18603(m, a2, rt, ru, fm, fl^int64(-9223372036854775807-1))
	a = m.M
	b = m.StepsLeft
	rv = *(*int64)(unsafe.Add(a, uint32(a2)+8))
	rw = *(*int64)(unsafe.Add(a, uint32(a2)))
	*(*int64)(unsafe.Add(a, uint32(hk))) = rw
	*(*int64)(unsafe.Add(a, uint32(hk)+8)) = rv
	m.G0 = a2 + hl
	L = *(*int64)(unsafe.Add(a, uint32(d)+240))
	A = *(*int64)(unsafe.Add(a, uint32(d)+248))
	s = 0
	fo = A & 9223372036854775807
	lL = 9223090561878065152
	if fo == lL {
		goto c9
	}
	hm = base.B2i32(uint64(lL) < uint64(fo))
da:
	if hm != 0 {
		hp = 1
		goto db
	}
	if L|s|(fo|0) == 0 {
		goto dc
	}
	if 0 <= A&s {
		goto dd
	}
	if A == s {
		goto de
	}
	ho = base.B2i32(s < A)
df:
	if ho != 0 {
		goto dg
	}
	hp = base.B2i32(L^s|(A^s) != 0)
db:
	a3 = hp
m:
	if a3 == 0 {
		goto dh
	}
di:
	hq = d + 224
	x = base.I32_wrap_i64(fg)
	pr = m.G0
	j = pr - 80
	m.G0 = j
	if 16384 <= x {
		goto dj
	}
	if -16383 < x {
		bW = L
		bX = A
		a4 = x
		goto n
	}
	m.StepsLeft = b - 1
	Fn18611(m, j - -64, L, A, 0, 32088147345014784)
	a = m.M
	b = m.StepsLeft
	lO = *(*int64)(unsafe.Add(a, uint32(j)+72))
	lP = *(*int64)(unsafe.Add(a, uint32(j)+64))
	if 4294934644 < uint32(x) {
		goto dk
	}
	m.StepsLeft = b - 1
	Fn18611(m, j+48, lP, lO, 0, 32088147345014784)
	a = m.M
	b = m.StepsLeft
	ht = -48920
	if uint32(x) <= uint32(ht) {
		goto dl
	}
	hu = x
dm:
	rz = *(*int64)(unsafe.Add(a, uint32(j)+56))
	rA = *(*int64)(unsafe.Add(a, uint32(j)+48))
	bW = rA
	bX = rz
	a4 = hu + 32538
n:
	m.StepsLeft = b - 1
	Fn18611(m, j, bW, bX, 0, base.I64_extend_i32_u(a4+16383)<<48)
	a = m.M
	b = m.StepsLeft
	rB = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(hq)+8)) = rB
	rC = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(hq))) = rC
	m.G0 = j + 80
	rD = *(*int64)(unsafe.Add(a, uint32(d)+224))
	rE = *(*int64)(unsafe.Add(a, uint32(d)+232))
	aL = rD
	aM = rE
	goto f
cF:
	gR = aB
	lm = c0
	K = I
	v = J
dn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ln = 0
	m.StepsLeft = b - 1
	Fn18603(m, d+400, K, v, ln, -4611967493404098560)
	a = m.M
	b = m.StepsLeft
	al = 4611123068473966592
	d3 = -1
	ff = v & 9223372036854775807
	lo = 9223090561878065152
	if ff == lo {
		goto do
	}
	gS = base.B2i32(uint64(lo) < uint64(ff))
dp:
	if gS != 0 {
		cl = d3
		goto E
	}
	if K|(ff|4611123068473966592) == 0 {
		goto dq
	}
	if 0 <= v&al {
		goto dr
	}
	if v == al {
		goto ds
	}
	gT = base.B2i32(al < v)
dt:
	if gT != 0 {
		cl = d3
		goto E
	}
	cl = base.B2i32(K|(v^al) != 0)
E:
	aV = cl
ae:
	q6 = *(*int64)(unsafe.Add(a, uint32(d)+400))
	pl = base.B2i32(0 <= aV)
	if 0 <= aV {
		goto du
	}
	lp = K
dv:
	q7 = *(*int64)(unsafe.Add(a, uint32(d)+408))
	if 0 <= aV {
		goto dw
	}
	lq = v
dx:
	m.StepsLeft = b - 1
	Fn18603(m, d+384, K, v, lp, lq)
	a = m.M
	b = m.StepsLeft
	gU = gR << 1
	gV = pl | gU
	lr = lm - 1
	ls = *(*int64)(unsafe.Add(a, uint32(d)+392))
	lt = *(*int64)(unsafe.Add(a, uint32(d)+384))
	if 0 <= gU {
		gR = gV
		lm = lr
		K = lt
		v = ls
		goto dn
	}
	d4 = gV
	fg = lr
	U = lt
	D = ls
	goto cG
do:
	gS = base.B2i32(K != ln)
	goto dp
dq:
	aV = 0
	goto ae
dr:
	if base.B2i32(v != al)&base.B2i32(v < al) != 0 {
		cl = d3
		goto E
	}
	aV = base.B2i32(K|(v^al) != 0)
	goto ae
ds:
	gT = base.B2i32(K != 0)
	goto dt
du:
	lp = q6
	goto dv
dw:
	lq = q7
	goto dx
cH:
	gY = gW
	goto cI
cJ:
	cm = gY
	goto cK
cL:
	gZ = d + 368
	pm = m.G0
	aW = pm - 16
	m.G0 = aW
	if e != 0 {
		goto dy
	}
	lx = 0
	ly = 0
dz:
	*(*int64)(unsafe.Add(a, uint32(gZ))) = ly
	*(*int64)(unsafe.Add(a, uint32(gZ)+8)) = lx
	m.G0 = aW + 16
	ra = *(*int64)(unsafe.Add(a, uint32(d)+376))
	rb = *(*int64)(unsafe.Add(a, uint32(d)+368))
	fj = ra
	fk = rb
	fl = f
	fm = 0
	goto cU
dy:
	g0 = e >> 31
	g1 = e ^ g0 - g0
	lv = 0
	g2 = base.I32_clz(g1)
	m.StepsLeft = b - 1
	Fn18614(m, aW, base.I64_extend_i32_u(g1), lv, g2+81)
	a = m.M
	b = m.StepsLeft
	q8 = *(*int64)(unsafe.Add(a, uint32(aW)+8))
	if e < 0 {
		goto dA
	}
	lw = lv
dB:
	q9 = *(*int64)(unsafe.Add(a, uint32(aW)))
	lx = q8 ^ 281474976710656 + base.I64_extend_i32_u(16414-g2)<<48 | lw
	ly = q9
	goto dz
dA:
	lw = int64(-9223372036854775807 - 1)
	goto dB
cM:
	nz = base.F64_mul(fU, float64(8.98846567431158e+307))
	if uint32(w) < 2047 {
		goto dC
	}
	g4 = 3069
	if uint32(g4) <= uint32(w) {
		goto dD
	}
	g5 = w
dE:
	b8 = base.F64_mul(nz, float64(8.98846567431158e+307))
	aX = g5 - 2046
	goto k
dC:
	b8 = nz
	aX = w - 1023
	goto k
dD:
	g5 = g4
	goto dE
cN:
	b8 = nA
	aX = w + 969
	goto k
cO:
	g7 = g6
	goto cP
cQ:
	if fi == 2047 {
		c1 = 32767
		c2 = int64(uint64(am) >> 4)
		c3 = am << 60
		goto D
	}
	c1 = fi + 15360
	c2 = int64(uint64(am) >> 4)
	c3 = am << 60
	goto D
cR:
	lA = 0
	c1 = lA
	c2 = lz
	c3 = lA
	goto D
cS:
	ha = e >> 31
	hb = e ^ ha - ha
	lB = 0
	hc = base.I32_clz(hb)
	m.StepsLeft = b - 1
	Fn18614(m, aZ, base.I64_extend_i32_u(hb), lB, hc+81)
	a = m.M
	b = m.StepsLeft
	re = *(*int64)(unsafe.Add(a, uint32(aZ)+8))
	if e < 0 {
		goto dF
	}
	lC = lB
dG:
	rf = *(*int64)(unsafe.Add(a, uint32(aZ)))
	lD = re ^ 281474976710656 + base.I64_extend_i32_u(16414-hc)<<48 | lC
	lE = rf
	goto cT
dF:
	lC = int64(-9223372036854775807 - 1)
	goto dG
cV:
	hf = base.B2i32(U != r)
	goto cW
cY:
	a0 = 0
	goto l
cZ:
	if D == r {
		goto dH
	}
	hg = base.B2i32(D < r)
dI:
	if hg != 0 {
		goto dJ
	}
	a0 = base.B2i32(U^r|(D^r) != 0)
	goto l
dH:
	hg = base.B2i32(uint64(U) < uint64(r))
	goto dI
dJ:
	a0 = -1
	goto l
c0:
	hh = base.B2i32(uint64(r) < uint64(U))
	goto c1
c2:
	a0 = -1
	goto l
c3:
	hj = base.I32_clz(d6)
	m.StepsLeft = b - 1
	Fn18614(m, a1, base.I64_extend_i32_u(d6), 0, 112-(hj^31))
	a = m.M
	b = m.StepsLeft
	rj = *(*int64)(unsafe.Add(a, uint32(a1)+8))
	rk = *(*int64)(unsafe.Add(a, uint32(a1)))
	lH = rj ^ 281474976710656 + base.I64_extend_i32_u(16414-hj)<<48
	lI = rk
	goto c4
c5:
	lJ = 0
	goto c6
c7:
	lK = 0
	goto c8
c9:
	hm = base.B2i32(L != s)
	goto da
dc:
	a3 = 0
	goto m
dd:
	if A == s {
		goto dK
	}
	hn = base.B2i32(A < s)
dL:
	if hn != 0 {
		goto dM
	}
	a3 = base.B2i32(L^s|(A^s) != 0)
	goto m
dK:
	hn = base.B2i32(uint64(L) < uint64(s))
	goto dL
dM:
	a3 = -1
	goto m
de:
	ho = base.B2i32(uint64(s) < uint64(L))
	goto df
dg:
	a3 = -1
	goto m
dh:
	*(*int32)(unsafe.Add(a, _consts[8])) = 68
	goto di
dj:
	m.StepsLeft = b - 1
	Fn18611(m, j+32, L, A, 0, 9222809086901354496)
	a = m.M
	b = m.StepsLeft
	lM = *(*int64)(unsafe.Add(a, uint32(j)+40))
	lN = *(*int64)(unsafe.Add(a, uint32(j)+32))
	if uint32(x) < 32767 {
		goto dN
	}
	m.StepsLeft = b - 1
	Fn18611(m, j+16, lN, lM, 0, 9222809086901354496)
	a = m.M
	b = m.StepsLeft
	hr = 49149
	if uint32(hr) <= uint32(x) {
		goto dO
	}
	hs = x
dP:
	rx = *(*int64)(unsafe.Add(a, uint32(j)+24))
	ry = *(*int64)(unsafe.Add(a, uint32(j)+16))
	bW = ry
	bX = rx
	a4 = hs - 32766
	goto n
dN:
	bW = lN
	bX = lM
	a4 = x - 16383
	goto n
dO:
	hs = hr
	goto dP
dk:
	bW = lP
	bX = lO
	a4 = x + 16269
	goto n
dl:
	hu = ht
	goto dm
cg:
	hw = e >> 31
	hx = e ^ hw - hw
	lQ = 0
	hy = base.I32_clz(hx)
	m.StepsLeft = b - 1
	Fn18614(m, a5, base.I64_extend_i32_u(hx), lQ, hy+81)
	a = m.M
	b = m.StepsLeft
	rF = *(*int64)(unsafe.Add(a, uint32(a5)+8))
	if e < 0 {
		goto dQ
	}
	lR = lQ
dR:
	rG = *(*int64)(unsafe.Add(a, uint32(a5)))
	lS = rF ^ 281474976710656 + base.I64_extend_i32_u(16414-hy)<<48 | lR
	lT = rG
	goto ch
dQ:
	lR = int64(-9223372036854775807 - 1)
	goto dR
bK:
	hA = hz - 1
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = hA
	cn = hA
	goto bL
dS:
	ae = a6
	a7 = n
	a8 = 1
	co = d7
	a9 = hD
	bY = f
	goto j
bE:
	if a6 != 46 {
		goto dS
	}
	hE = 1
	ea = d7
	eb = hD
	goto T
bF:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = d9 + 1
	py = int32(*(*uint8)(unsafe.Add(a, uint32(d9))))
	a6 = py
	goto W
aN:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ec + 1
	pC = int32(*(*uint8)(unsafe.Add(a, uint32(ec))))
	ed = pC
	goto aO
aP:
	ae = ed
	a7 = 1
	a8 = hE
	co = ea
	a9 = eb
	bY = f
	goto j
aR:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ee + 1
	pG = int32(*(*uint8)(unsafe.Add(a, uint32(ee))))
	ef = pG
	goto aS
S:
	bj = *(*int32)(unsafe.Add(a, uint32(c)+896))
	if bj == 0 {
		goto dT
	}
	hX = 0
	if base.B2i32(N != fv)|base.B2i32(9 < fv)|base.B2i32(fZ|base.B2i32(int32(uint32(bj)>>(uint(B)%32)) == hX) != 1) == hX {
		goto dU
	}
	if base.I64_extend_i32_u(int32(uint32(co)>>1)) < N {
		goto dV
	}
	if N < base.I64_extend_i32_s(O-226) {
		goto dW
	}
	if ag != 0 {
		goto dX
	}
	eu = ct
dY:
	Q = base.I32_wrap_i64(N)
	if base.B2i32(9 <= es)|base.B2i32(17 < N)|base.B2i32(Q < es) != 0 {
		goto af
	}
	if N == 9 {
		goto dZ
	}
	if N <= 8 {
		goto d0
	}
	iJ = B + Q*-3 + 27
	cv = *(*int32)(unsafe.Add(a, uint32(c)+896))
	if int32(uint32(cv)>>(uint(iJ)%32)) != 0 {
		goto d1
	}
	iK = 0
d2:
	if iK != 0 {
		goto af
	}
	iL = c + 384
	p3 = m.G0
	bu = p3 - 16
	m.G0 = bu
	if e != 0 {
		goto d3
	}
	mG = 0
	mH = 0
d4:
	*(*int64)(unsafe.Add(a, uint32(iL))) = mH
	*(*int64)(unsafe.Add(a, uint32(iL)+8)) = mG
	m.G0 = bu + 16
	iP = c + 368
	p4 = m.G0
	bv = p4 - 16
	m.G0 = bv
	if cv != 0 {
		goto d5
	}
	mI = 0
	mJ = 0
d6:
	*(*int64)(unsafe.Add(a, uint32(iP))) = mJ
	*(*int64)(unsafe.Add(a, uint32(iP)+8)) = mI
	m.G0 = bv + 16
	sQ = *(*int64)(unsafe.Add(a, uint32(c)+384))
	sR = *(*int64)(unsafe.Add(a, uint32(c)+392))
	sS = *(*int64)(unsafe.Add(a, uint32(c)+368))
	sT = *(*int64)(unsafe.Add(a, uint32(c)+376))
	m.StepsLeft = b - 1
	Fn18611(m, c+352, sQ, sR, sS, sT)
	a = m.M
	b = m.StepsLeft
	iR = c + 336
	cw = *(*int32)(unsafe.Add(a, uint32(Q<<2)+uint32(_consts[9])))
	p5 = m.G0
	bw = p5 - 16
	m.G0 = bw
	if cw != 0 {
		goto d7
	}
	mM = 0
	mN = 0
d8:
	*(*int64)(unsafe.Add(a, uint32(iR))) = mN
	*(*int64)(unsafe.Add(a, uint32(iR)+8)) = mM
	m.G0 = bw + 16
	sW = *(*int64)(unsafe.Add(a, uint32(c)+352))
	sX = *(*int64)(unsafe.Add(a, uint32(c)+360))
	sY = *(*int64)(unsafe.Add(a, uint32(c)+336))
	sZ = *(*int64)(unsafe.Add(a, uint32(c)+344))
	m.StepsLeft = b - 1
	Fn18611(m, c+320, sW, sX, sY, sZ)
	a = m.M
	b = m.StepsLeft
	s0 = *(*int64)(unsafe.Add(a, uint32(c)+328))
	s1 = *(*int64)(unsafe.Add(a, uint32(c)+320))
	h = s1
	i = s0
	goto b
aG:
	cp = ae
	af = n
	hI = hH
	hJ = hG
	ba = n
	P = n
	bb = a7
	bc = a8
	bZ = bY
	b0 = f
d9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if hJ&1 != 0 {
		goto ea
	}
	c4 = b0 + 1
	if P <= 2044 {
		goto eb
	}
	if cp == 48 {
		bd = af
		be = ba
		bf = P
		bg = bb
		bh = bc
		b1 = bZ
		b2 = c4
		goto F
	}
	pL = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[10]))) = pL | 1
	bd = af
	be = 18396
	bf = P
	bg = bb
	bh = bc
	b1 = bZ
	b2 = c4
F:
	eh = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	pM = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	if eh != pM {
		goto ec
	}
	m.StepsLeft = b - 1
	pO = Fn18452(m, l1)
	a = m.M
	b = m.StepsLeft
	pP = m.ExcPending
	if pP != 0 {
		goto a
	}
	bi = pO
ed:
	hP = base.B2i32(bi == 46)
	hQ = bi - 48
	if hP|base.B2i32(uint32(hQ) < 10) != 0 {
		cp = bi
		af = bd
		hI = hQ
		hJ = hP
		ba = be
		P = bf
		bb = bg
		bc = bh
		bZ = b1
		b0 = b2
		goto d9
	}
	ei = bi
	cq = bd
	cr = be
	cs = bf
	hR = bg
	ej = bh
	lY = b1
	b3 = b2
	goto aH
ea:
	if bb != 0 {
		ek = af
		el = base.B2i32(bc == 0)
		em = ba
		en = P
		fr = bZ
		fs = b0
		goto aL
	}
	bd = af
	be = ba
	bf = P
	bg = 1
	bh = bc
	b1 = b0
	b2 = b0
	goto F
eb:
	if cp == 48 {
		goto ee
	}
	hK = base.I32_wrap_i64(c4)
ef:
	hL = c + 896 + P<<2
	if af != 0 {
		goto eg
	}
	hM = hI
eh:
	*(*int32)(unsafe.Add(a, uint32(hL))) = hM
	hN = 1
	eg = af + hN
	pK = base.B2i32(eg == 9)
	if eg == 9 {
		goto ei
	}
	hO = eg
ej:
	bd = hO
	be = hK
	bf = pK + P
	bg = bb
	bh = hN
	b1 = bZ
	b2 = c4
	goto F
ee:
	hK = ba
	goto ef
eg:
	pJ = *(*int32)(unsafe.Add(a, uint32(hL)))
	hM = cp + pJ*10 - 48
	goto eh
ei:
	hO = 0
	goto ej
ec:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = eh + 1
	pN = int32(*(*uint8)(unsafe.Add(a, uint32(eh))))
	bi = pN
	goto ed
aI:
	c5 = lY
	goto aJ
aK:
	m.StepsLeft = b - 1
	lZ = Fn1034(m, l1, l3)
	a = m.M
	b = m.StepsLeft
	pQ = m.ExcPending
	if pQ != 0 {
		goto a
	}
	if lZ != int64(-9223372036854775807-1) {
		fq = lZ
		goto ag
	}
	if l3 == 0 {
		goto aM
	}
	fp = 0
	rQ = *(*int64)(unsafe.Add(a, uint32(l1)+88))
	if rQ < fp {
		fq = fp
		goto ag
	}
	pR = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = pR - 1
	fq = fp
ag:
	ag = cq
	es = cr
	ct = cs
	N = c5 + fq
	fv = b3
	goto S
dT:
	hV = c + 32
	l4 = 0
	pT = m.G0
	bk = pT - 16
	m.G0 = bk
	fw = base.I64_reinterpret_f64(base.F64_copysign(float64(0), base.F64_convert_i32_s(e)))
	an = fw & 4503599627370495
	fx = int64(uint64(fw)>>52) & 2047
	if base.B2i32(fx == l4) == 0 {
		goto ek
	}
	if an == 0 {
		goto el
	}
	hW = base.I32_wrap_i64(base.I64_clz(an))
	m.StepsLeft = b - 1
	Fn18614(m, bk, an, 0, hW+49)
	a = m.M
	b = m.StepsLeft
	rS = *(*int64)(unsafe.Add(a, uint32(bk)+8))
	rT = *(*int64)(unsafe.Add(a, uint32(bk)))
	c6 = base.I64_extend_i32_u(15372 - hW)
	c7 = rS ^ 281474976710656
	c8 = rT
G:
	*(*int64)(unsafe.Add(a, uint32(hV))) = c8
	*(*int64)(unsafe.Add(a, uint32(hV)+8)) = fw&int64(-9223372036854775807-1) | c6<<48 | c7
	m.G0 = bk + 16
	rU = *(*int64)(unsafe.Add(a, uint32(c)+40))
	rV = *(*int64)(unsafe.Add(a, uint32(c)+32))
	h = rV
	i = rU
	goto b
ek:
	if fx == 2047 {
		c6 = 32767
		c7 = int64(uint64(an) >> 4)
		c8 = an << 60
		goto G
	}
	c6 = fx + 15360
	c7 = int64(uint64(an) >> 4)
	c8 = an << 60
	goto G
el:
	l5 = 0
	c6 = l5
	c7 = l4
	c8 = l5
	goto G
dU:
	hY = c + 80
	pU = m.G0
	bl = pU - 16
	m.G0 = bl
	if e != 0 {
		goto em
	}
	l8 = 0
	l9 = 0
en:
	*(*int64)(unsafe.Add(a, uint32(hY))) = l9
	*(*int64)(unsafe.Add(a, uint32(hY)+8)) = l8
	m.G0 = bl + 16
	h2 = c - -64
	pV = m.G0
	bm = pV - 16
	m.G0 = bm
	if bj != 0 {
		goto eo
	}
	ma = 0
	mb = 0
ep:
	*(*int64)(unsafe.Add(a, uint32(h2))) = mb
	*(*int64)(unsafe.Add(a, uint32(h2)+8)) = ma
	m.G0 = bm + 16
	r0 = *(*int64)(unsafe.Add(a, uint32(c)+80))
	r1 = *(*int64)(unsafe.Add(a, uint32(c)+88))
	r2 = *(*int64)(unsafe.Add(a, uint32(c)+64))
	r3 = *(*int64)(unsafe.Add(a, uint32(c)+72))
	m.StepsLeft = b - 1
	Fn18611(m, c+48, r0, r1, r2, r3)
	a = m.M
	b = m.StepsLeft
	r4 = *(*int64)(unsafe.Add(a, uint32(c)+56))
	r5 = *(*int64)(unsafe.Add(a, uint32(c)+48))
	h = r5
	i = r4
	goto b
em:
	hZ = e >> 31
	h0 = e ^ hZ - hZ
	l6 = 0
	h1 = base.I32_clz(h0)
	m.StepsLeft = b - 1
	Fn18614(m, bl, base.I64_extend_i32_u(h0), l6, h1+81)
	a = m.M
	b = m.StepsLeft
	rW = *(*int64)(unsafe.Add(a, uint32(bl)+8))
	if e < 0 {
		goto eq
	}
	l7 = l6
er:
	rX = *(*int64)(unsafe.Add(a, uint32(bl)))
	l8 = rW ^ 281474976710656 + base.I64_extend_i32_u(16414-h1)<<48 | l7
	l9 = rX
	goto en
eq:
	l7 = int64(-9223372036854775807 - 1)
	goto er
eo:
	h3 = base.I32_clz(bj)
	m.StepsLeft = b - 1
	Fn18614(m, bm, base.I64_extend_i32_u(bj), 0, 112-(h3^31))
	a = m.M
	b = m.StepsLeft
	rY = *(*int64)(unsafe.Add(a, uint32(bm)+8))
	rZ = *(*int64)(unsafe.Add(a, uint32(bm)))
	ma = rY ^ 281474976710656 + base.I64_extend_i32_u(16414-h3)<<48
	mb = rZ
	goto ep
dV:
	*(*int32)(unsafe.Add(a, _consts[8])) = 68
	h4 = c + 128
	pW = m.G0
	bn = pW - 16
	m.G0 = bn
	if e != 0 {
		goto es
	}
	me = 0
	mf = 0
et:
	*(*int64)(unsafe.Add(a, uint32(h4))) = mf
	*(*int64)(unsafe.Add(a, uint32(h4)+8)) = me
	m.G0 = bn + 16
	r8 = *(*int64)(unsafe.Add(a, uint32(c)+128))
	r9 = *(*int64)(unsafe.Add(a, uint32(c)+136))
	mg = -1
	mh = 9223090561878065151
	m.StepsLeft = b - 1
	Fn18611(m, c+112, r8, r9, mg, mh)
	a = m.M
	b = m.StepsLeft
	sa = *(*int64)(unsafe.Add(a, uint32(c)+112))
	sb = *(*int64)(unsafe.Add(a, uint32(c)+120))
	m.StepsLeft = b - 1
	Fn18611(m, c+96, sa, sb, mg, mh)
	a = m.M
	b = m.StepsLeft
	sc = *(*int64)(unsafe.Add(a, uint32(c)+104))
	sd = *(*int64)(unsafe.Add(a, uint32(c)+96))
	h = sd
	i = sc
	goto b
es:
	h5 = e >> 31
	h6 = e ^ h5 - h5
	mc = 0
	h7 = base.I32_clz(h6)
	m.StepsLeft = b - 1
	Fn18614(m, bn, base.I64_extend_i32_u(h6), mc, h7+81)
	a = m.M
	b = m.StepsLeft
	r6 = *(*int64)(unsafe.Add(a, uint32(bn)+8))
	if e < 0 {
		goto eu
	}
	md = mc
ev:
	r7 = *(*int64)(unsafe.Add(a, uint32(bn)))
	me = r6 ^ 281474976710656 + base.I64_extend_i32_u(16414-h7)<<48 | md
	mf = r7
	goto et
eu:
	md = int64(-9223372036854775807 - 1)
	goto ev
dW:
	*(*int32)(unsafe.Add(a, _consts[8])) = 68
	h8 = c + 176
	pX = m.G0
	bo = pX - 16
	m.G0 = bo
	if e != 0 {
		goto ew
	}
	mk = 0
	ml = 0
ex:
	*(*int64)(unsafe.Add(a, uint32(h8))) = ml
	*(*int64)(unsafe.Add(a, uint32(h8)+8)) = mk
	m.G0 = bo + 16
	sg = *(*int64)(unsafe.Add(a, uint32(c)+176))
	sh = *(*int64)(unsafe.Add(a, uint32(c)+184))
	mm = 0
	mn = 281474976710656
	m.StepsLeft = b - 1
	Fn18611(m, c+160, sg, sh, mm, mn)
	a = m.M
	b = m.StepsLeft
	si = *(*int64)(unsafe.Add(a, uint32(c)+160))
	sj = *(*int64)(unsafe.Add(a, uint32(c)+168))
	m.StepsLeft = b - 1
	Fn18611(m, c+144, si, sj, mm, mn)
	a = m.M
	b = m.StepsLeft
	sk = *(*int64)(unsafe.Add(a, uint32(c)+152))
	sl = *(*int64)(unsafe.Add(a, uint32(c)+144))
	h = sl
	i = sk
	goto b
ew:
	h9 = e >> 31
	ia = e ^ h9 - h9
	mi = 0
	ib = base.I32_clz(ia)
	m.StepsLeft = b - 1
	Fn18614(m, bo, base.I64_extend_i32_u(ia), mi, ib+81)
	a = m.M
	b = m.StepsLeft
	se = *(*int64)(unsafe.Add(a, uint32(bo)+8))
	if e < 0 {
		goto ey
	}
	mj = mi
ez:
	sf = *(*int64)(unsafe.Add(a, uint32(bo)))
	mk = se ^ 281474976710656 + base.I64_extend_i32_u(16414-ib)<<48 | mj
	ml = sf
	goto ex
ey:
	mj = int64(-9223372036854775807 - 1)
	goto ez
dX:
	if ag <= 8 {
		goto eA
	}
eB:
	eu = ct + 1
	goto dY
eA:
	ic = c + 896 + ct<<2
	id = *(*int32)(unsafe.Add(a, uint32(ic)))
	ie = (1 - ag) & 7
	if ie == 0 {
		goto eC
	}
	ig = id
	ih = ag
	ii = ie
eD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ij = 1
	ik = ih + ij
	il = ig * 10
	im = ii - ij
	if im != 0 {
		ig = il
		ih = ik
		ii = im
		goto eD
	}
	et = il
	in = ik
eE:
	if 7 <= uint32(ag-2) {
		goto eF
	}
	is = et
eG:
	*(*int32)(unsafe.Add(a, uint32(ic))) = is
	goto eB
eC:
	et = id
	in = ag
	goto eE
eF:
	io = et
	ip = in - 9
eH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iq = io * 100000000
	ir = ip + 8
	if ir != 0 {
		io = iq
		ip = ir
		goto eH
	}
	is = iq
	goto eG
af:
	ex = eu<<2 + c + 900
	iV = eu + 1
eI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aC = iV - 1
	iW = ex - 4
	p6 = *(*int32)(unsafe.Add(a, uint32(ex-8)))
	if p6 == 0 {
		ex = iW
		iV = aC
		goto eI
	}
	iX = 0
	ey = base.I32_rem_s(Q, int32(9))
	if ey == iX {
		goto eJ
	}
	if N < 0 {
		goto eK
	}
	ez = ey
eL:
	if aC == 0 {
		goto eM
	}
	cx = 0
	eA = *(*int32)(unsafe.Add(a, uint32((cx-ez)<<2)+uint32(_consts[11])))
	p7 = base.I32_div_s(int32(1000000000), eA)
	cy = c + 896
	eB = cx
	cz = cx
	eC = Q
	iZ = cx
eN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i0 = *(*int32)(unsafe.Add(a, uint32(cy)))
	i1 = base.I32_div_u_s(i0, eA)
	i2 = iZ + i1
	*(*int32)(unsafe.Add(a, uint32(cy))) = i2
	i3 = base.B2i32(i2 == 0) & base.B2i32(eB == cz)
	if i3 != 0 {
		goto eO
	}
	cA = cz
eP:
	if i3 != 0 {
		goto eQ
	}
	cB = eC
eR:
	eD = (i0 - eA*i1) * p7
	i4 = eB + 1
	if aC != i4 {
		cy = cy + 4
		eB = i4
		cz = cA
		eC = cB
		iZ = eD
		goto eN
	}
	if eD == 0 {
		eE = aC
		eF = cA
		eG = cB
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(iW))) = eD
	eE = aC + 1
	eF = cA
	eG = cB
ah:
	i5 = eE
	i6 = eF
	i7 = eG - ez + 9
eS:
	i8 = i5
	aD = i6
	bx = i7
	i9 = iX
eT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cC = i8
	eH = i9
eU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if base.B2i32(bx < 36) == 0 {
		goto eV
	}
eW:
	G = cC
	ja = 0
	jb = cC + 2047
eX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aE = jb & 2047
	jc = c + 896 + aE<<2
	s2 = int64(*(*uint32)(unsafe.Add(a, uint32(jc))))
	c9 = base.I64_extend_i32_u(ja) + s2<<29
	if uint64(c9) < 1000000001 {
		goto eY
	}
	mO = 1000000000
	mP = base.I64_div_u_s(c9, mO)
	fy = c9 - mP*mO
	cD = base.I32_wrap_i64(mP)
eZ:
	*(*uint32)(unsafe.Add(a, uint32(jc))) = uint32(fy)
	if fy == 0 {
		goto e0
	}
	jd = G
e1:
	if aE == aD {
		goto e2
	}
	je = jd
e3:
	eI = (G - 1) & 2047
	if aE != eI {
		goto e4
	}
	jf = je
e5:
	if aE != aD {
		G = jf
		ja = cD
		jb = aE - 1
		goto eX
	}
	jg = eH - 29
	if cD == 0 {
		cC = G
		eH = jg
		goto eU
	}
	eJ = (aD - 1) & 2047
	if eJ == G {
		goto e6
	}
	jk = G
e7:
	*(*int32)(unsafe.Add(a, uint32(c+896+eJ<<2))) = cD
	i8 = jk
	aD = eJ
	bx = bx + 9
	i9 = jg
	goto eT
dZ:
	it = c + 224
	pY = m.G0
	bp = pY - 16
	m.G0 = bp
	if e != 0 {
		goto e8
	}
	mq = 0
	mr = 0
e9:
	*(*int64)(unsafe.Add(a, uint32(it))) = mr
	*(*int64)(unsafe.Add(a, uint32(it)+8)) = mq
	m.G0 = bp + 16
	ix = c + 208
	ev = *(*int32)(unsafe.Add(a, uint32(c)+896))
	pZ = m.G0
	bq = pZ - 16
	m.G0 = bq
	if ev != 0 {
		goto fa
	}
	ms = 0
	mt = 0
fb:
	*(*int64)(unsafe.Add(a, uint32(ix))) = mt
	*(*int64)(unsafe.Add(a, uint32(ix)+8)) = ms
	m.G0 = bq + 16
	sq = *(*int64)(unsafe.Add(a, uint32(c)+224))
	sr = *(*int64)(unsafe.Add(a, uint32(c)+232))
	ss = *(*int64)(unsafe.Add(a, uint32(c)+208))
	st = *(*int64)(unsafe.Add(a, uint32(c)+216))
	m.StepsLeft = b - 1
	Fn18611(m, c+192, sq, sr, ss, st)
	a = m.M
	b = m.StepsLeft
	su = *(*int64)(unsafe.Add(a, uint32(c)+200))
	sv = *(*int64)(unsafe.Add(a, uint32(c)+192))
	h = sv
	i = su
	goto b
e8:
	iu = e >> 31
	iv = e ^ iu - iu
	mo = 0
	iw = base.I32_clz(iv)
	m.StepsLeft = b - 1
	Fn18614(m, bp, base.I64_extend_i32_u(iv), mo, iw+81)
	a = m.M
	b = m.StepsLeft
	sm = *(*int64)(unsafe.Add(a, uint32(bp)+8))
	if e < 0 {
		goto fc
	}
	mp = mo
fd:
	sn = *(*int64)(unsafe.Add(a, uint32(bp)))
	mq = sm ^ 281474976710656 + base.I64_extend_i32_u(16414-iw)<<48 | mp
	mr = sn
	goto e9
fc:
	mp = int64(-9223372036854775807 - 1)
	goto fd
fa:
	iy = base.I32_clz(ev)
	m.StepsLeft = b - 1
	Fn18614(m, bq, base.I64_extend_i32_u(ev), 0, 112-(iy^31))
	a = m.M
	b = m.StepsLeft
	so = *(*int64)(unsafe.Add(a, uint32(bq)+8))
	sp = *(*int64)(unsafe.Add(a, uint32(bq)))
	ms = so ^ 281474976710656 + base.I64_extend_i32_u(16414-iy)<<48
	mt = sp
	goto fb
d0:
	iz = c + 304
	p0 = m.G0
	br = p0 - 16
	m.G0 = br
	if e != 0 {
		goto fe
	}
	mw = 0
	mx = 0
ff:
	*(*int64)(unsafe.Add(a, uint32(iz))) = mx
	*(*int64)(unsafe.Add(a, uint32(iz)+8)) = mw
	m.G0 = br + 16
	iD = c + 288
	ew = *(*int32)(unsafe.Add(a, uint32(c)+896))
	p1 = m.G0
	bs = p1 - 16
	m.G0 = bs
	if ew != 0 {
		goto fg
	}
	my = 0
	mz = 0
fh:
	*(*int64)(unsafe.Add(a, uint32(iD))) = mz
	*(*int64)(unsafe.Add(a, uint32(iD)+8)) = my
	m.G0 = bs + 16
	sA = *(*int64)(unsafe.Add(a, uint32(c)+304))
	sB = *(*int64)(unsafe.Add(a, uint32(c)+312))
	sC = *(*int64)(unsafe.Add(a, uint32(c)+288))
	sD = *(*int64)(unsafe.Add(a, uint32(c)+296))
	m.StepsLeft = b - 1
	Fn18611(m, c+272, sA, sB, sC, sD)
	a = m.M
	b = m.StepsLeft
	iF = c + 256
	cu = *(*int32)(unsafe.Add(a, uint32((8-Q)<<2)+uint32(_consts[12])))
	p2 = m.G0
	bt = p2 - 16
	m.G0 = bt
	if cu != 0 {
		goto fi
	}
	mC = 0
	mD = 0
fj:
	*(*int64)(unsafe.Add(a, uint32(iF))) = mD
	*(*int64)(unsafe.Add(a, uint32(iF)+8)) = mC
	m.G0 = bt + 16
	sG = *(*int64)(unsafe.Add(a, uint32(c)+272))
	sH = *(*int64)(unsafe.Add(a, uint32(c)+280))
	sI = *(*int64)(unsafe.Add(a, uint32(c)+256))
	sJ = *(*int64)(unsafe.Add(a, uint32(c)+264))
	m.StepsLeft = b - 1
	Fn18607(m, c+240, sG, sH, sI, sJ)
	a = m.M
	b = m.StepsLeft
	sK = *(*int64)(unsafe.Add(a, uint32(c)+248))
	sL = *(*int64)(unsafe.Add(a, uint32(c)+240))
	h = sL
	i = sK
	goto b
fe:
	iA = e >> 31
	iB = e ^ iA - iA
	mu = 0
	iC = base.I32_clz(iB)
	m.StepsLeft = b - 1
	Fn18614(m, br, base.I64_extend_i32_u(iB), mu, iC+81)
	a = m.M
	b = m.StepsLeft
	sw = *(*int64)(unsafe.Add(a, uint32(br)+8))
	if e < 0 {
		goto fk
	}
	mv = mu
fl:
	sx = *(*int64)(unsafe.Add(a, uint32(br)))
	mw = sw ^ 281474976710656 + base.I64_extend_i32_u(16414-iC)<<48 | mv
	mx = sx
	goto ff
fk:
	mv = int64(-9223372036854775807 - 1)
	goto fl
fg:
	iE = base.I32_clz(ew)
	m.StepsLeft = b - 1
	Fn18614(m, bs, base.I64_extend_i32_u(ew), 0, 112-(iE^31))
	a = m.M
	b = m.StepsLeft
	sy = *(*int64)(unsafe.Add(a, uint32(bs)+8))
	sz = *(*int64)(unsafe.Add(a, uint32(bs)))
	my = sy ^ 281474976710656 + base.I64_extend_i32_u(16414-iE)<<48
	mz = sz
	goto fh
fi:
	iG = cu >> 31
	iH = cu ^ iG - iG
	mA = 0
	iI = base.I32_clz(iH)
	m.StepsLeft = b - 1
	Fn18614(m, bt, base.I64_extend_i32_u(iH), mA, iI+81)
	a = m.M
	b = m.StepsLeft
	sE = *(*int64)(unsafe.Add(a, uint32(bt)+8))
	if cu < 0 {
		goto fm
	}
	mB = mA
fn:
	sF = *(*int64)(unsafe.Add(a, uint32(bt)))
	mC = sE ^ 281474976710656 + base.I64_extend_i32_u(16414-iI)<<48 | mB
	mD = sF
	goto fj
fm:
	mB = int64(-9223372036854775807 - 1)
	goto fn
d1:
	iK = base.B2i32(iJ <= 30)
	goto d2
d3:
	iM = e >> 31
	iN = e ^ iM - iM
	mE = 0
	iO = base.I32_clz(iN)
	m.StepsLeft = b - 1
	Fn18614(m, bu, base.I64_extend_i32_u(iN), mE, iO+81)
	a = m.M
	b = m.StepsLeft
	sM = *(*int64)(unsafe.Add(a, uint32(bu)+8))
	if e < 0 {
		goto fo
	}
	mF = mE
fp:
	sN = *(*int64)(unsafe.Add(a, uint32(bu)))
	mG = sM ^ 281474976710656 + base.I64_extend_i32_u(16414-iO)<<48 | mF
	mH = sN
	goto d4
fo:
	mF = int64(-9223372036854775807 - 1)
	goto fp
d5:
	iQ = base.I32_clz(cv)
	m.StepsLeft = b - 1
	Fn18614(m, bv, base.I64_extend_i32_u(cv), 0, 112-(iQ^31))
	a = m.M
	b = m.StepsLeft
	sO = *(*int64)(unsafe.Add(a, uint32(bv)+8))
	sP = *(*int64)(unsafe.Add(a, uint32(bv)))
	mI = sO ^ 281474976710656 + base.I64_extend_i32_u(16414-iQ)<<48
	mJ = sP
	goto d6
d7:
	iS = cw >> 31
	iT = cw ^ iS - iS
	mK = 0
	iU = base.I32_clz(iT)
	m.StepsLeft = b - 1
	Fn18614(m, bw, base.I64_extend_i32_u(iT), mK, iU+81)
	a = m.M
	b = m.StepsLeft
	sU = *(*int64)(unsafe.Add(a, uint32(bw)+8))
	if cw < 0 {
		goto fq
	}
	mL = mK
fr:
	sV = *(*int64)(unsafe.Add(a, uint32(bw)))
	mM = sU ^ 281474976710656 + base.I64_extend_i32_u(16414-iU)<<48 | mL
	mN = sV
	goto d8
fq:
	mL = int64(-9223372036854775807 - 1)
	goto fr
eJ:
	i5 = aC
	i6 = 0
	i7 = Q
	goto eS
eK:
	ez = ey + 9
	goto eL
eM:
	iY = 0
	eE = iY
	eF = iY
	eG = Q
	goto ah
eO:
	cA = (cz + 1) & 2047
	goto eP
eQ:
	cB = eC - 9
	goto eR
fs:
	g = cC
	jl = aD
	jm = bx
	jn = eH
ft:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	by = c + 896
	bz = 2047
	aF = 2
	jo = 1
	jp = (g-jo)&bz<<(uint(aF)%32) + by
	eK = (g + jo) & bz
	t = jl
	H = jm
	ah = jn
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jq = t & 2047
	if g != jq {
		goto fu
	}
	if H == 36 {
		jH = t
		jI = ah
		goto aj
	}
g:
	if 45 < H {
		goto fv
	}
	ai = 1
fw:
	if g != t {
		goto fx
	}
	jD = base.B2i32(H == 36)
	cH = ai + ah
fy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if base.B2i32(uint32(g) < 2048) == 0 {
		goto fz
	}
	if H == 36 {
		goto fA
	}
h:
	cH = ai + cH
	goto fy
ak:
	goto fs
eV:
	if bx != 36 {
		goto ak
	}
	p8 = *(*int32)(unsafe.Add(a, uint32(c+896+aD<<2)))
	if 10384592 < uint32(p8) {
		goto ak
	}
	goto eW
eY:
	fy = c9
	cD = 0
	goto eZ
e0:
	jd = aE
	goto e1
e2:
	je = G
	goto e3
e4:
	jf = G
	goto e5
e6:
	jh = c + 896
	ji = 2
	jj = jh + (G+2046)&2047<<(uint(ji)%32)
	p9 = *(*int32)(unsafe.Add(a, uint32(jj)))
	qa = *(*int32)(unsafe.Add(a, uint32(eI<<(uint(ji)%32)+jh)))
	*(*int32)(unsafe.Add(a, uint32(jj))) = p9 | qa
	jk = eI
	goto e7
o:
	jL = c + 880
	qf = m.G0
	bC = qf - 16
	m.G0 = bC
	if aH != 0 {
		goto fB
	}
	mQ = 0
	mR = 0
fC:
	*(*int64)(unsafe.Add(a, uint32(jL))) = mR
	*(*int64)(unsafe.Add(a, uint32(jL)+8)) = mQ
	m.G0 = bC + 16
	s5 = *(*int64)(unsafe.Add(a, uint32(c)+888))
	s6 = *(*int64)(unsafe.Add(a, uint32(c)+880))
	jN = (u + 1) & 2047
	if bB == jN {
		goto fD
	}
	eQ = bB
fE:
	jQ = c + 864
	eR = *(*int32)(unsafe.Add(a, uint32(c+896+jN<<2)))
	qg = m.G0
	bD = qg - 16
	m.G0 = bD
	if eR != 0 {
		goto fF
	}
	mS = 0
	mT = 0
fG:
	*(*int64)(unsafe.Add(a, uint32(jQ))) = mT
	*(*int64)(unsafe.Add(a, uint32(jQ)+8)) = mS
	m.G0 = bD + 16
	m.StepsLeft = b - 1
	Fn18611(m, c+848, s6, s5, 0, 4619810130798575616)
	a = m.M
	b = m.StepsLeft
	s9 = *(*int64)(unsafe.Add(a, uint32(c)+848))
	ta = *(*int64)(unsafe.Add(a, uint32(c)+856))
	tb = *(*int64)(unsafe.Add(a, uint32(c)+864))
	tc = *(*int64)(unsafe.Add(a, uint32(c)+872))
	m.StepsLeft = b - 1
	Fn18603(m, c+832, s9, ta, tb, tc)
	a = m.M
	b = m.StepsLeft
	td = *(*int64)(unsafe.Add(a, uint32(c)+840))
	te = *(*int64)(unsafe.Add(a, uint32(c)+832))
	jS = (u + 2) & 2047
	if eQ == jS {
		goto fH
	}
	eS = eQ
fI:
	jU = c + 816
	eT = *(*int32)(unsafe.Add(a, uint32(c+896+jS<<2)))
	qh = m.G0
	bE = qh - 16
	m.G0 = bE
	if eT != 0 {
		goto fJ
	}
	mU = 0
	mV = 0
fK:
	*(*int64)(unsafe.Add(a, uint32(jU))) = mV
	*(*int64)(unsafe.Add(a, uint32(jU)+8)) = mU
	m.G0 = bE + 16
	m.StepsLeft = b - 1
	Fn18611(m, c+800, te, td, 0, 4619810130798575616)
	a = m.M
	b = m.StepsLeft
	th = *(*int64)(unsafe.Add(a, uint32(c)+800))
	ti = *(*int64)(unsafe.Add(a, uint32(c)+808))
	tj = *(*int64)(unsafe.Add(a, uint32(c)+816))
	tk = *(*int64)(unsafe.Add(a, uint32(c)+824))
	m.StepsLeft = b - 1
	Fn18603(m, c+784, th, ti, tj, tk)
	a = m.M
	b = m.StepsLeft
	tl = *(*int64)(unsafe.Add(a, uint32(c)+792))
	tm = *(*int64)(unsafe.Add(a, uint32(c)+784))
	jW = (u + 3) & 2047
	if eS == jW {
		goto fL
	}
	cI = eS
fM:
	jY = c + 768
	eU = *(*int32)(unsafe.Add(a, uint32(c+896+jW<<2)))
	qi = m.G0
	bF = qi - 16
	m.G0 = bF
	if eU != 0 {
		goto fN
	}
	mW = 0
	mX = 0
fO:
	*(*int64)(unsafe.Add(a, uint32(jY))) = mX
	*(*int64)(unsafe.Add(a, uint32(jY)+8)) = mW
	m.G0 = bF + 16
	fz = 0
	m.StepsLeft = b - 1
	Fn18611(m, c+752, tm, tl, fz, 4619810130798575616)
	a = m.M
	b = m.StepsLeft
	tp = *(*int64)(unsafe.Add(a, uint32(c)+752))
	tq = *(*int64)(unsafe.Add(a, uint32(c)+760))
	tr = *(*int64)(unsafe.Add(a, uint32(c)+768))
	ts = *(*int64)(unsafe.Add(a, uint32(c)+776))
	m.StepsLeft = b - 1
	Fn18603(m, c+736, tp, tq, tr, ts)
	a = m.M
	b = m.StepsLeft
	j0 = c + 720
	qj = m.G0
	bG = qj - 16
	m.G0 = bG
	if e != 0 {
		goto fP
	}
	m0 = fz
	m1 = 0
fQ:
	*(*int64)(unsafe.Add(a, uint32(j0))) = m1
	*(*int64)(unsafe.Add(a, uint32(j0)+8)) = m0
	m.G0 = bG + 16
	tv = *(*int64)(unsafe.Add(a, uint32(c)+736))
	tw = *(*int64)(unsafe.Add(a, uint32(c)+744))
	tx = *(*int64)(unsafe.Add(a, uint32(c)+720))
	ty = *(*int64)(unsafe.Add(a, uint32(c)+728))
	m.StepsLeft = b - 1
	Fn18611(m, c+704, tv, tw, tx, ty)
	a = m.M
	b = m.StepsLeft
	da = *(*int64)(unsafe.Add(a, uint32(c)+712))
	fA = *(*int64)(unsafe.Add(a, uint32(c)+704))
	j4 = aI + 113
	bH = j4 - O
	j5 = 0
	if j5 < bH {
		goto fR
	}
	j6 = j5
fS:
	qk = base.B2i32(bH < B)
	if bH < B {
		goto fT
	}
	R = B
fU:
	if 112 < uint32(R) {
		goto fV
	}
	j7 = c + 688
	fV = float64(1)
	y = 225 - R
	if 1024 <= y {
		goto fW
	}
	if -1023 < y {
		b9 = fV
		bI = y
		goto p
	}
	nC = base.F64_mul(fV, float64(2.004168360008973e-292))
	if 4294965304 < uint32(y) {
		goto fX
	}
	ka = -2960
	if uint32(y) <= uint32(ka) {
		goto fY
	}
	kb = y
fZ:
	b9 = base.F64_mul(nC, float64(2.004168360008973e-292))
	bI = kb + 1938
p:
	m2 = 0
	ql = m.G0
	bJ = ql - 16
	m.G0 = bJ
	fB = base.I64_reinterpret_f64(base.F64_mul(b9, base.F64_reinterpret_i64(base.I64_extend_i32_u(bI+1023)<<52)))
	ao = fB & 4503599627370495
	fC = int64(uint64(fB)>>52) & 2047
	if base.B2i32(fC == m2) == 0 {
		goto f0
	}
	if ao == 0 {
		goto f1
	}
	kc = base.I32_wrap_i64(base.I64_clz(ao))
	m.StepsLeft = b - 1
	Fn18614(m, bJ, ao, 0, kc+49)
	a = m.M
	b = m.StepsLeft
	tz = *(*int64)(unsafe.Add(a, uint32(bJ)+8))
	tA = *(*int64)(unsafe.Add(a, uint32(bJ)))
	db = base.I64_extend_i32_u(15372 - kc)
	dc = tz ^ 281474976710656
	dd = tA
H:
	*(*int64)(unsafe.Add(a, uint32(j7))) = dd
	*(*int64)(unsafe.Add(a, uint32(j7)+8)) = fB&int64(-9223372036854775807-1) | db<<48 | dc
	m.G0 = bJ + 16
	kd = c + 672
	fW = float64(1)
	z = 113 - R
	if 1024 <= z {
		goto f2
	}
	if -1023 < z {
		ca = fW
		bK = z
		goto q
	}
	nE = base.F64_mul(fW, float64(2.004168360008973e-292))
	if 4294965304 < uint32(z) {
		goto f3
	}
	kg = -2960
	if uint32(z) <= uint32(kg) {
		goto f4
	}
	kh = z
f5:
	ca = base.F64_mul(nE, float64(2.004168360008973e-292))
	bK = kh + 1938
q:
	m4 = 0
	qm = m.G0
	bL = qm - 16
	m.G0 = bL
	fD = base.I64_reinterpret_f64(base.F64_mul(ca, base.F64_reinterpret_i64(base.I64_extend_i32_u(bK+1023)<<52)))
	ap = fD & 4503599627370495
	fE = int64(uint64(fD)>>52) & 2047
	if base.B2i32(fE == m4) == 0 {
		goto f6
	}
	if ap == 0 {
		goto f7
	}
	ki = base.I32_wrap_i64(base.I64_clz(ap))
	m.StepsLeft = b - 1
	Fn18614(m, bL, ap, 0, ki+49)
	a = m.M
	b = m.StepsLeft
	tB = *(*int64)(unsafe.Add(a, uint32(bL)+8))
	tC = *(*int64)(unsafe.Add(a, uint32(bL)))
	de = base.I64_extend_i32_u(15372 - ki)
	df = tB ^ 281474976710656
	dg = tC
I:
	*(*int64)(unsafe.Add(a, uint32(kd))) = dg
	*(*int64)(unsafe.Add(a, uint32(kd)+8)) = fD&int64(-9223372036854775807-1) | de<<48 | df
	m.G0 = bL + 16
	tD = *(*int64)(unsafe.Add(a, uint32(c)+672))
	tE = *(*int64)(unsafe.Add(a, uint32(c)+680))
	m.StepsLeft = b - 1
	Fn18505(m, c+656, fA, da, tD, tE)
	a = m.M
	b = m.StepsLeft
	kj = c + 640
	m6 = *(*int64)(unsafe.Add(a, uint32(c)+656))
	m7 = *(*int64)(unsafe.Add(a, uint32(c)+664))
	qn = m.G0
	kk = 16
	bM = qn - kk
	m.G0 = bM
	m.StepsLeft = b - 1
	Fn18603(m, bM, fA, da, m6, m7^int64(-9223372036854775807-1))
	a = m.M
	b = m.StepsLeft
	tF = *(*int64)(unsafe.Add(a, uint32(bM)+8))
	tG = *(*int64)(unsafe.Add(a, uint32(bM)))
	*(*int64)(unsafe.Add(a, uint32(kj))) = tG
	*(*int64)(unsafe.Add(a, uint32(kj)+8)) = tF
	m.G0 = bM + kk
	m8 = *(*int64)(unsafe.Add(a, uint32(c)+688))
	tH = *(*int64)(unsafe.Add(a, uint32(c)+696))
	m9 = tH&9223372036854775807 | da&int64(-9223372036854775807-1)
	tI = *(*int64)(unsafe.Add(a, uint32(c)+640))
	tJ = *(*int64)(unsafe.Add(a, uint32(c)+648))
	m.StepsLeft = b - 1
	Fn18603(m, c+624, m8, m9, tI, tJ)
	a = m.M
	b = m.StepsLeft
	tK = *(*int64)(unsafe.Add(a, uint32(c)+632))
	tL = *(*int64)(unsafe.Add(a, uint32(c)+624))
	aq = m6
	ar = m7
	na = tK
	nb = tL
	nc = m9
	nd = m8
f8:
	kl = (u + 4) & 2047
	if cI != kl {
		goto f9
	}
	Y = aq
	E = ar
ga:
	m.StepsLeft = b - 1
	Fn18603(m, c+448, nb, na, Y, E)
	a = m.M
	b = m.StepsLeft
	ky = c + 432
	uc = *(*int64)(unsafe.Add(a, uint32(c)+448))
	ud = *(*int64)(unsafe.Add(a, uint32(c)+456))
	qt = m.G0
	kz = 16
	bR = qt - kz
	m.G0 = bR
	m.StepsLeft = b - 1
	Fn18603(m, bR, uc, ud, nd, nc^int64(-9223372036854775807-1))
	a = m.M
	b = m.StepsLeft
	ue = *(*int64)(unsafe.Add(a, uint32(bR)+8))
	uf = *(*int64)(unsafe.Add(a, uint32(bR)))
	*(*int64)(unsafe.Add(a, uint32(ky))) = uf
	*(*int64)(unsafe.Add(a, uint32(ky)+8)) = ue
	m.G0 = bR + kz
	dt = *(*int64)(unsafe.Add(a, uint32(c)+440))
	Z = *(*int64)(unsafe.Add(a, uint32(c)+432))
	if j4&2147483647 <= a9-2 {
		p = aI
		b4 = dt
		b5 = Z
		goto al
	}
	o = 0
	m.StepsLeft = b - 1
	Fn18611(m, c+416, Z, dt, o, 4611123068473966592)
	a = m.M
	b = m.StepsLeft
	fO = E & 9223372036854775807
	ns = 9223090561878065152
	if fO == ns {
		goto gb
	}
	kA = base.B2i32(uint64(ns) < uint64(fO))
gc:
	if kA != 0 {
		kD = 1
		goto gd
	}
	if Y|o|(fO|0) == 0 {
		goto ge
	}
	if 0 <= E&o {
		goto gf
	}
	if E == o {
		goto gg
	}
	kC = base.B2i32(o < E)
gh:
	if kC != 0 {
		goto gi
	}
	kD = base.B2i32(Y^o|(E^o) != 0)
gd:
	bS = kD
r:
	nt = 9223372036854775807
	aa = dt & nt
	aw = 4643211215818981376
	eW = -1
	fP = aa & nt
	nu = 9223090561878065152
	if fP == nu {
		goto gj
	}
	kE = base.B2i32(uint64(nu) < uint64(fP))
gk:
	if kE != 0 {
		cJ = eW
		goto J
	}
	if Z|(fP|4643211215818981376) == 0 {
		goto gl
	}
	if 0 <= aa&aw {
		goto gm
	}
	if aa == aw {
		goto gn
	}
	kF = base.B2i32(aw < aa)
gp:
	if kF != 0 {
		cJ = eW
		goto J
	}
	cJ = base.B2i32(Z|(aa^aw) != 0)
J:
	aK = cJ
am:
	ug = *(*int64)(unsafe.Add(a, uint32(c)+424))
	qu = base.B2i32(0 <= aK)
	if 0 <= aK {
		goto gq
	}
	fQ = dt
gr:
	uh = *(*int64)(unsafe.Add(a, uint32(c)+416))
	if 0 <= aK {
		goto gs
	}
	fR = Z
gt:
	eX = 0
	eY = qu + aI
	if base.B2i32(qk&(base.B2i32(R != bH)|base.B2i32(aK < eX))&base.B2i32(bS != eX) == eX)&base.B2i32(eY+110 <= a9) != 0 {
		p = eY
		b4 = fQ
		b5 = fR
		goto al
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = 68
	p = eY
	b4 = fQ
	b5 = fR
al:
	kG = c + 400
	qv = m.G0
	k = qv - 80
	m.G0 = k
	if 16384 <= p {
		goto gu
	}
	if -16383 < p {
		b6 = b5
		b7 = b4
		bT = p
		goto s
	}
	m.StepsLeft = b - 1
	Fn18611(m, k - -64, b5, b4, 0, 32088147345014784)
	a = m.M
	b = m.StepsLeft
	nx = *(*int64)(unsafe.Add(a, uint32(k)+72))
	ny = *(*int64)(unsafe.Add(a, uint32(k)+64))
	if 4294934644 < uint32(p) {
		goto gv
	}
	m.StepsLeft = b - 1
	Fn18611(m, k+48, ny, nx, 0, 32088147345014784)
	a = m.M
	b = m.StepsLeft
	kJ = -48920
	if uint32(p) <= uint32(kJ) {
		goto gw
	}
	kK = p
gx:
	uk = *(*int64)(unsafe.Add(a, uint32(k)+56))
	ul = *(*int64)(unsafe.Add(a, uint32(k)+48))
	b6 = ul
	b7 = uk
	bT = kK + 32538
s:
	m.StepsLeft = b - 1
	Fn18611(m, k, b6, b7, 0, base.I64_extend_i32_u(bT+16383)<<48)
	a = m.M
	b = m.StepsLeft
	um = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(kG)+8)) = um
	un = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(kG))) = un
	m.G0 = k + 80
	uo = *(*int64)(unsafe.Add(a, uint32(c)+408))
	up = *(*int64)(unsafe.Add(a, uint32(c)+400))
	h = up
	i = uo
	goto b
aj:
	jJ = (g + 1) & 2047
	jK = 2
	*(*int32)(unsafe.Add(a, uint32(jJ<<(uint(jK)%32)+c+892))) = 0
	qe = *(*int32)(unsafe.Add(a, uint32(c+896+g<<(uint(jK)%32))))
	aH = qe
	bB = jJ
	u = jH
	aI = jI
	goto o
fu:
	cE = c + 896
	eL = *(*int32)(unsafe.Add(a, uint32(cE+jq<<2)))
	if uint32(eL) < 10384593 {
		goto c
	}
	if eL != 10384593 {
		goto g
	}
	jr = (t + 1) & 2047
	if jr == g {
		goto c
	}
	js = *(*int32)(unsafe.Add(a, uint32(jr<<2+cE)))
	if uint32(js) < 717069655 {
		goto c
	}
	if js != 717069655 {
		goto g
	}
	jt = (t + 2) & 2047
	if jt == g {
		goto c
	}
	ju = *(*int32)(unsafe.Add(a, uint32(jt<<2+cE)))
	if uint32(ju) < 257060992 {
		goto c
	}
	if ju != 257060992 {
		goto g
	}
	jv = (t + 3) & 2047
	if jv == g {
		goto c
	}
	qb = *(*int32)(unsafe.Add(a, uint32(jv<<2+cE)))
	if base.B2i32(H != 36)|base.B2i32(658440191 < uint32(qb)) != 0 {
		goto g
	}
	aH = 10384593
	bB = g
	u = t
	aI = ah
	goto o
c:
	if H != 36 {
		goto g
	}
	aH = eL
	bB = g
	u = t
	aI = ah
	goto o
fv:
	ai = 9
	goto fw
gy:
	if eK != aG {
		goto gz
	}
	qc = *(*int32)(unsafe.Add(a, uint32(jp)))
	*(*int32)(unsafe.Add(a, uint32(jp))) = qc | 1
	t = aG
	H = bA
	ah = eM
	goto ai
fx:
	eM = ai + ah
	jw = -1
	cF = t
	jx = 0
	cG = t
	eN = H
gA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jy = c + 896 + cF<<2
	jz = *(*int32)(unsafe.Add(a, uint32(jy)))
	jA = jx + int32(uint32(jz)>>(uint(ai)%32))
	*(*int32)(unsafe.Add(a, uint32(jy))) = jA
	jB = base.B2i32(jA == 0) & base.B2i32(cF == cG)
	if jB != 0 {
		goto gB
	}
	aG = cG
gC:
	if jB != 0 {
		goto gD
	}
	bA = eN
gE:
	eO = jz & int32(int64(jw<<(uint(ai)%32))^int64(jw)) * int32(base.Ui32(int32(1000000000))>>(uint(ai)%32))
	jC = (cF + 1) & 2047
	if jC != g {
		cF = jC
		jx = eO
		cG = aG
		eN = bA
		goto gA
	}
	if eO != 0 {
		goto gy
	}
	t = aG
	H = bA
	ah = eM
	goto ai
gB:
	aG = (cG + 1) & 2047
	goto gC
gD:
	bA = eN - 9
	goto gE
gz:
	*(*int32)(unsafe.Add(a, uint32(c+896+g<<2))) = eO
	g = eK
	jl = aG
	jm = bA
	jn = eM
	goto ft
fA:
	jH = g
	jI = cH
	goto aj
fz:
	eP = *(*int32)(unsafe.Add(a, uint32(by+g&bz<<(uint(aF)%32))))
	if uint32(eP) < 10384593 {
		goto K
	}
	if eP != 10384593 {
		goto h
	}
	jE = *(*int32)(unsafe.Add(a, uint32(eK<<(uint(aF)%32)+by)))
	if uint32(jE) < 717069655 {
		goto K
	}
	if jE != 717069655 {
		goto h
	}
	jF = *(*int32)(unsafe.Add(a, uint32((g+aF)&bz<<(uint(aF)%32)+by)))
	if uint32(jF) < 257060992 {
		goto K
	}
	if jF != 257060992 {
		goto h
	}
	qd = *(*int32)(unsafe.Add(a, uint32((g+3)&bz<<(uint(aF)%32)+by)))
	if base.B2i32(jD == 0)|base.B2i32(658440191 < uint32(qd)) != 0 {
		goto h
	}
	jG = 10384593
gF:
	aH = jG
	bB = g
	u = g
	aI = cH
	goto o
K:
	if jD == 0 {
		goto h
	}
	jG = eP
	goto gF
fB:
	jM = base.I32_clz(aH)
	m.StepsLeft = b - 1
	Fn18614(m, bC, base.I64_extend_i32_u(aH), 0, 112-(jM^31))
	a = m.M
	b = m.StepsLeft
	s3 = *(*int64)(unsafe.Add(a, uint32(bC)+8))
	s4 = *(*int64)(unsafe.Add(a, uint32(bC)))
	mQ = s3 ^ 281474976710656 + base.I64_extend_i32_u(16414-jM)<<48
	mR = s4
	goto fC
fD:
	jO = 2
	jP = (u + jO) & 2047
	*(*int32)(unsafe.Add(a, uint32(jP<<(uint(jO)%32)+c+892))) = 0
	eQ = jP
	goto fE
fF:
	jR = base.I32_clz(eR)
	m.StepsLeft = b - 1
	Fn18614(m, bD, base.I64_extend_i32_u(eR), 0, 112-(jR^31))
	a = m.M
	b = m.StepsLeft
	s7 = *(*int64)(unsafe.Add(a, uint32(bD)+8))
	s8 = *(*int64)(unsafe.Add(a, uint32(bD)))
	mS = s7 ^ 281474976710656 + base.I64_extend_i32_u(16414-jR)<<48
	mT = s8
	goto fG
fH:
	jT = (u + 3) & 2047
	*(*int32)(unsafe.Add(a, uint32(jT<<2+c+892))) = 0
	eS = jT
	goto fI
fJ:
	jV = base.I32_clz(eT)
	m.StepsLeft = b - 1
	Fn18614(m, bE, base.I64_extend_i32_u(eT), 0, 112-(jV^31))
	a = m.M
	b = m.StepsLeft
	tf = *(*int64)(unsafe.Add(a, uint32(bE)+8))
	tg = *(*int64)(unsafe.Add(a, uint32(bE)))
	mU = tf ^ 281474976710656 + base.I64_extend_i32_u(16414-jV)<<48
	mV = tg
	goto fK
fL:
	jX = (u + 4) & 2047
	*(*int32)(unsafe.Add(a, uint32(jX<<2+c+892))) = 0
	cI = jX
	goto fM
fN:
	jZ = base.I32_clz(eU)
	m.StepsLeft = b - 1
	Fn18614(m, bF, base.I64_extend_i32_u(eU), 0, 112-(jZ^31))
	a = m.M
	b = m.StepsLeft
	tn = *(*int64)(unsafe.Add(a, uint32(bF)+8))
	to = *(*int64)(unsafe.Add(a, uint32(bF)))
	mW = tn ^ 281474976710656 + base.I64_extend_i32_u(16414-jZ)<<48
	mX = to
	goto fO
fP:
	j1 = e >> 31
	j2 = e ^ j1 - j1
	mY = 0
	j3 = base.I32_clz(j2)
	m.StepsLeft = b - 1
	Fn18614(m, bG, base.I64_extend_i32_u(j2), mY, j3+81)
	a = m.M
	b = m.StepsLeft
	tt = *(*int64)(unsafe.Add(a, uint32(bG)+8))
	if e < 0 {
		goto gG
	}
	mZ = mY
gH:
	tu = *(*int64)(unsafe.Add(a, uint32(bG)))
	m0 = tt ^ 281474976710656 + base.I64_extend_i32_u(16414-j3)<<48 | mZ
	m1 = tu
	goto fQ
gG:
	mZ = int64(-9223372036854775807 - 1)
	goto gH
fR:
	j6 = bH
	goto fS
fT:
	R = j6
	goto fU
fV:
	aq = fz
	ar = 0
	na = da
	nb = fA
	nc = f
	nd = f
	goto f8
fW:
	nB = base.F64_mul(fV, float64(8.98846567431158e+307))
	if uint32(y) < 2047 {
		goto gI
	}
	j8 = 3069
	if uint32(j8) <= uint32(y) {
		goto gJ
	}
	j9 = y
gK:
	b9 = base.F64_mul(nB, float64(8.98846567431158e+307))
	bI = j9 - 2046
	goto p
gI:
	b9 = nB
	bI = y - 1023
	goto p
gJ:
	j9 = j8
	goto gK
fX:
	b9 = nC
	bI = y + 969
	goto p
fY:
	kb = ka
	goto fZ
f0:
	if fC == 2047 {
		db = 32767
		dc = int64(uint64(ao) >> 4)
		dd = ao << 60
		goto H
	}
	db = fC + 15360
	dc = int64(uint64(ao) >> 4)
	dd = ao << 60
	goto H
f1:
	m3 = 0
	db = m3
	dc = m2
	dd = m3
	goto H
f2:
	nD = base.F64_mul(fW, float64(8.98846567431158e+307))
	if uint32(z) < 2047 {
		goto gL
	}
	ke = 3069
	if uint32(ke) <= uint32(z) {
		goto gM
	}
	kf = z
gN:
	ca = base.F64_mul(nD, float64(8.98846567431158e+307))
	bK = kf - 2046
	goto q
gL:
	ca = nD
	bK = z - 1023
	goto q
gM:
	kf = ke
	goto gN
f3:
	ca = nE
	bK = z + 969
	goto q
f4:
	kh = kg
	goto f5
f6:
	if fE == 2047 {
		de = 32767
		df = int64(uint64(ap) >> 4)
		dg = ap << 60
		goto I
	}
	de = fE + 15360
	df = int64(uint64(ap) >> 4)
	dg = ap << 60
	goto I
f7:
	m5 = 0
	de = m5
	df = m4
	dg = m5
	goto I
f9:
	eV = *(*int32)(unsafe.Add(a, uint32(c+896+kl<<2)))
	if uint32(eV) <= 499999999 {
		goto gO
	}
	if eV != 500000000 {
		goto gP
	}
	nF = base.F64_convert_i32_s(e)
	if cI == (u+5)&2047 {
		goto gQ
	}
	ks = c + 576
	nk = 0
	qr = m.G0
	bQ = qr - 16
	m.G0 = bQ
	fL = base.I64_reinterpret_f64(base.F64_mul(nF, float64(0.75)))
	av = fL & 4503599627370495
	fM = int64(uint64(fL)>>52) & 2047
	if base.B2i32(fM == nk) == 0 {
		goto gR
	}
	if av == 0 {
		goto gS
	}
	kt = base.I32_wrap_i64(base.I64_clz(av))
	m.StepsLeft = b - 1
	Fn18614(m, bQ, av, 0, kt+49)
	a = m.M
	b = m.StepsLeft
	t4 = *(*int64)(unsafe.Add(a, uint32(bQ)+8))
	t5 = *(*int64)(unsafe.Add(a, uint32(bQ)))
	dq = base.I64_extend_i32_u(15372 - kt)
	dr = t4 ^ 281474976710656
	ds = t5
L:
	*(*int64)(unsafe.Add(a, uint32(ks))) = ds
	*(*int64)(unsafe.Add(a, uint32(ks)+8)) = fL&int64(-9223372036854775807-1) | dq<<48 | dr
	m.G0 = bQ + 16
	t6 = *(*int64)(unsafe.Add(a, uint32(c)+576))
	t7 = *(*int64)(unsafe.Add(a, uint32(c)+584))
	m.StepsLeft = b - 1
	Fn18603(m, c+560, aq, ar, t6, t7)
	a = m.M
	b = m.StepsLeft
	t8 = *(*int64)(unsafe.Add(a, uint32(c)+568))
	t9 = *(*int64)(unsafe.Add(a, uint32(c)+560))
	V = t9
	W = t8
t:
	l = 0
	nm = 4611404543450677248
	m.StepsLeft = b - 1
	Fn18505(m, c+480, V, W, l, nm)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn18603(m, c+464, V, W, l, nm)
	a = m.M
	b = m.StepsLeft
	ua = *(*int64)(unsafe.Add(a, uint32(c)+472))
	aN = *(*int64)(unsafe.Add(a, uint32(c)+480))
	X = *(*int64)(unsafe.Add(a, uint32(c)+488))
	fN = X & 9223372036854775807
	nn = 9223090561878065152
	if fN == nn {
		goto gT
	}
	ku = base.B2i32(uint64(nn) < uint64(fN))
gU:
	if ku != 0 {
		kx = 1
		goto gV
	}
	if aN|l|(fN|0) == 0 {
		goto gW
	}
	if 0 <= X&l {
		goto gX
	}
	if X == l {
		goto gY
	}
	kw = base.B2i32(l < X)
gZ:
	if kw != 0 {
		goto g0
	}
	kx = base.B2i32(aN^l|(X^l) != 0)
gV:
	aJ = kx
u:
	if aJ != 0 {
		goto g1
	}
	no = ua
g2:
	qs = base.B2i32(111 < uint32(R))
	if 111 < uint32(R) {
		goto g3
	}
	np = no
g4:
	ub = *(*int64)(unsafe.Add(a, uint32(c)+464))
	if aJ != 0 {
		goto g5
	}
	nq = ub
g6:
	if 111 < uint32(R) {
		goto g7
	}
	nr = nq
g8:
	Y = nr
	E = np
	goto ga
gO:
	if base.B2i32(eV == 0)&base.B2i32((u+5)&2047 == cI) != 0 {
		V = aq
		W = ar
		goto t
	}
	km = c + 512
	ne = 0
	qo = m.G0
	bN = qo - 16
	m.G0 = bN
	fF = base.I64_reinterpret_f64(base.F64_mul(base.F64_convert_i32_s(e), float64(0.25)))
	as = fF & 4503599627370495
	fG = int64(uint64(fF)>>52) & 2047
	if base.B2i32(fG == ne) == 0 {
		goto g9
	}
	if as == 0 {
		goto ha
	}
	kn = base.I32_wrap_i64(base.I64_clz(as))
	m.StepsLeft = b - 1
	Fn18614(m, bN, as, 0, kn+49)
	a = m.M
	b = m.StepsLeft
	tM = *(*int64)(unsafe.Add(a, uint32(bN)+8))
	tN = *(*int64)(unsafe.Add(a, uint32(bN)))
	dh = base.I64_extend_i32_u(15372 - kn)
	di = tM ^ 281474976710656
	dj = tN
M:
	*(*int64)(unsafe.Add(a, uint32(km))) = dj
	*(*int64)(unsafe.Add(a, uint32(km)+8)) = fF&int64(-9223372036854775807-1) | dh<<48 | di
	m.G0 = bN + 16
	tO = *(*int64)(unsafe.Add(a, uint32(c)+512))
	tP = *(*int64)(unsafe.Add(a, uint32(c)+520))
	m.StepsLeft = b - 1
	Fn18603(m, c+496, aq, ar, tO, tP)
	a = m.M
	b = m.StepsLeft
	tQ = *(*int64)(unsafe.Add(a, uint32(c)+504))
	tR = *(*int64)(unsafe.Add(a, uint32(c)+496))
	V = tR
	W = tQ
	goto t
g9:
	if fG == 2047 {
		dh = 32767
		di = int64(uint64(as) >> 4)
		dj = as << 60
		goto M
	}
	dh = fG + 15360
	di = int64(uint64(as) >> 4)
	dj = as << 60
	goto M
ha:
	nf = 0
	dh = nf
	di = ne
	dj = nf
	goto M
gP:
	ko = c + 608
	ng = 0
	qp = m.G0
	bO = qp - 16
	m.G0 = bO
	fH = base.I64_reinterpret_f64(base.F64_mul(base.F64_convert_i32_s(e), float64(0.75)))
	at = fH & 4503599627370495
	fI = int64(uint64(fH)>>52) & 2047
	if base.B2i32(fI == ng) == 0 {
		goto hb
	}
	if at == 0 {
		goto hc
	}
	kp = base.I32_wrap_i64(base.I64_clz(at))
	m.StepsLeft = b - 1
	Fn18614(m, bO, at, 0, kp+49)
	a = m.M
	b = m.StepsLeft
	tS = *(*int64)(unsafe.Add(a, uint32(bO)+8))
	tT = *(*int64)(unsafe.Add(a, uint32(bO)))
	dk = base.I64_extend_i32_u(15372 - kp)
	dl = tS ^ 281474976710656
	dm = tT
N:
	*(*int64)(unsafe.Add(a, uint32(ko))) = dm
	*(*int64)(unsafe.Add(a, uint32(ko)+8)) = fH&int64(-9223372036854775807-1) | dk<<48 | dl
	m.G0 = bO + 16
	tU = *(*int64)(unsafe.Add(a, uint32(c)+608))
	tV = *(*int64)(unsafe.Add(a, uint32(c)+616))
	m.StepsLeft = b - 1
	Fn18603(m, c+592, aq, ar, tU, tV)
	a = m.M
	b = m.StepsLeft
	tW = *(*int64)(unsafe.Add(a, uint32(c)+600))
	tX = *(*int64)(unsafe.Add(a, uint32(c)+592))
	V = tX
	W = tW
	goto t
hb:
	if fI == 2047 {
		dk = 32767
		dl = int64(uint64(at) >> 4)
		dm = at << 60
		goto N
	}
	dk = fI + 15360
	dl = int64(uint64(at) >> 4)
	dm = at << 60
	goto N
hc:
	nh = 0
	dk = nh
	dl = ng
	dm = nh
	goto N
gQ:
	kq = c + 544
	ni = 0
	qq = m.G0
	bP = qq - 16
	m.G0 = bP
	fJ = base.I64_reinterpret_f64(base.F64_mul(nF, float64(0.5)))
	au = fJ & 4503599627370495
	fK = int64(uint64(fJ)>>52) & 2047
	if base.B2i32(fK == ni) == 0 {
		goto hd
	}
	if au == 0 {
		goto he
	}
	kr = base.I32_wrap_i64(base.I64_clz(au))
	m.StepsLeft = b - 1
	Fn18614(m, bP, au, 0, kr+49)
	a = m.M
	b = m.StepsLeft
	tY = *(*int64)(unsafe.Add(a, uint32(bP)+8))
	tZ = *(*int64)(unsafe.Add(a, uint32(bP)))
	dn = base.I64_extend_i32_u(15372 - kr)
	do = tY ^ 281474976710656
	dp = tZ
O:
	*(*int64)(unsafe.Add(a, uint32(kq))) = dp
	*(*int64)(unsafe.Add(a, uint32(kq)+8)) = fJ&int64(-9223372036854775807-1) | dn<<48 | do
	m.G0 = bP + 16
	t0 = *(*int64)(unsafe.Add(a, uint32(c)+544))
	t1 = *(*int64)(unsafe.Add(a, uint32(c)+552))
	m.StepsLeft = b - 1
	Fn18603(m, c+528, aq, ar, t0, t1)
	a = m.M
	b = m.StepsLeft
	t2 = *(*int64)(unsafe.Add(a, uint32(c)+536))
	t3 = *(*int64)(unsafe.Add(a, uint32(c)+528))
	V = t3
	W = t2
	goto t
hd:
	if fK == 2047 {
		dn = 32767
		do = int64(uint64(au) >> 4)
		dp = au << 60
		goto O
	}
	dn = fK + 15360
	do = int64(uint64(au) >> 4)
	dp = au << 60
	goto O
he:
	nj = 0
	dn = nj
	do = ni
	dp = nj
	goto O
gR:
	if fM == 2047 {
		dq = 32767
		dr = int64(uint64(av) >> 4)
		ds = av << 60
		goto L
	}
	dq = fM + 15360
	dr = int64(uint64(av) >> 4)
	ds = av << 60
	goto L
gS:
	nl = 0
	dq = nl
	dr = nk
	ds = nl
	goto L
gT:
	ku = base.B2i32(aN != l)
	goto gU
gW:
	aJ = 0
	goto u
gX:
	if X == l {
		goto hf
	}
	kv = base.B2i32(X < l)
hg:
	if kv != 0 {
		goto hh
	}
	aJ = base.B2i32(aN^l|(X^l) != 0)
	goto u
hf:
	kv = base.B2i32(uint64(aN) < uint64(l))
	goto hg
hh:
	aJ = -1
	goto u
gY:
	kw = base.B2i32(uint64(l) < uint64(aN))
	goto gZ
g0:
	aJ = -1
	goto u
g1:
	no = W
	goto g2
g3:
	np = W
	goto g4
g5:
	nq = V
	goto g6
g7:
	nr = V
	goto g8
gb:
	kA = base.B2i32(Y != o)
	goto gc
ge:
	bS = 0
	goto r
gf:
	if E == o {
		goto hi
	}
	kB = base.B2i32(E < o)
hj:
	if kB != 0 {
		goto hk
	}
	bS = base.B2i32(Y^o|(E^o) != 0)
	goto r
hi:
	kB = base.B2i32(uint64(Y) < uint64(o))
	goto hj
hk:
	bS = -1
	goto r
gg:
	kC = base.B2i32(uint64(o) < uint64(Y))
	goto gh
gi:
	bS = -1
	goto r
gj:
	kE = base.B2i32(Z != 0)
	goto gk
gl:
	aK = 0
	goto am
gm:
	if base.B2i32(aa != aw)&base.B2i32(aa < aw) != 0 {
		cJ = eW
		goto J
	}
	aK = base.B2i32(Z|(aa^aw) != 0)
	goto am
gn:
	kF = base.B2i32(Z != 0)
	goto gp
gq:
	fQ = ug
	goto gr
gs:
	fR = uh
	goto gt
gu:
	m.StepsLeft = b - 1
	Fn18611(m, k+32, b5, b4, 0, 9222809086901354496)
	a = m.M
	b = m.StepsLeft
	nv = *(*int64)(unsafe.Add(a, uint32(k)+40))
	nw = *(*int64)(unsafe.Add(a, uint32(k)+32))
	if uint32(p) < 32767 {
		goto hl
	}
	m.StepsLeft = b - 1
	Fn18611(m, k+16, nw, nv, 0, 9222809086901354496)
	a = m.M
	b = m.StepsLeft
	kH = 49149
	if uint32(kH) <= uint32(p) {
		goto hm
	}
	kI = p
hn:
	ui = *(*int64)(unsafe.Add(a, uint32(k)+24))
	uj = *(*int64)(unsafe.Add(a, uint32(k)+16))
	b6 = uj
	b7 = ui
	bT = kI - 32766
	goto s
hl:
	b6 = nw
	b7 = nv
	bT = p - 16383
	goto s
hm:
	kI = kH
	goto hn
gv:
	b6 = ny
	b7 = nx
	bT = p + 16269
	goto s
gw:
	kK = kJ
	goto gx
aE:
	kM = kL
	goto aF
}
func Fn2870(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var bx, f0, D, cZ, c0, f1, b2, f2, f3, c1, c2, f4, by, b3, f5, c3 int32
	var c4, f6, f7, c5, c6, c7, c8, c9, da, db, f8, f9, J, ga, dc, dd int32
	var de, df, gb, gc, dg, dh, gd, ge, di, n, b4, dj, j, dk, t, bz int32
	var ax, dl, bA, gf, gg, b5, dm, b6, b7, dn, do, bB, gh, gi, bC, dp int32
	var dq, gj, dr, bD, gk, gl, bE, ds, b8, gm, b9, dt, du, bF, gn, gp int32
	var bG, dv, dw, gq, ca, bH, dx, dy, bI, gr, gs, bJ, dz, dA, gt, dB int32
	var gu, dC, bK, gv, gw, bL, dD, dE, gx, dF, bM, gy, gz, bN, dG, dH int32
	var gA, dI, bO, gB, gC, bP, dJ, dK, dL, dM, dN, z, A, B, C, E int32
	var b, d, e, o, ay, dO, K, cb, dP, F, dQ, k, cc, L, gD, gE int32
	var dR, az, gF, gG, aA, gH, dS, gI, dT, dU, gJ, gK, bQ, bR, dV, gL int32
	var cd, dW, ce, N, gM, gN, dX, aB, gO, gP, aC, gQ, dY, gR, dZ, d0 int32
	var gS, gT, cf, O, gU, gV, d1, aD, gW, gX, aE, gY, d2, gZ, d3, d4 int32
	var g0, g1, cg, P, g2, g3, d5, aF, g4, g5, aG, g6, d6, g7, d7, d8 int32
	var g8, g9, ch, Q, ha, hb, d9, aH, hc, hd, aI, he, ea, hf, eb, ec int32
	var hg, hh, bS, ed, ci, cj, hi, ck, R, hj, hk, ee, aJ, hl, hm, aK int32
	var hn, ef, ho, eg, eh, hp, hq, cl, S, hr, hs, ei, aL, ht, hu, aM int32
	var hv, ej, hw, ek, el, hx, hy, bT, bU, em, cm, cn, hz, co, en, cp int32
	var T, hA, hB, eo, aN, hC, hD, aO, hE, ep, hF, eq, er, hG, hH, cq int32
	var cr, bV, bW, es, cs, U, hI, hJ, et, aP, hK, hL, aQ, hM, eu, hN int32
	var ev, ew, hO, hP, ex, hQ, ct, V, hR, hS, ey, aR, hT, hU, aS, hV int32
	var ez, hW, eA, eB, hX, hY, cu, W, hZ, h0, eC, aT, h1, h2, aU, h3 int32
	var eD, h4, eE, eF, h5, h6, cv, cw, h7, h8, cx, X, h9, ia, eG, aV int32
	var ib, ic, aW, id, eH, ie, eI, eJ, ig, ih, cy, Y, ii, ij, eK, aX int32
	var ik, il, aY, im, eL, in, eM, eN, io, ip, cz, eO, cA, Z, iq, ir int32
	var eP, aZ, is, it, a0, iu, eQ, iv, eR, eS, iw, ix, cB, aa, iy, iz int32
	var eT, a1, iA, iB, a2, iC, eU, iD, eV, eW, iE, iF, cC, ab, iG, iH int32
	var eX, a3, iI, iJ, a4, iK, eY, iL, eZ, e0, iM, iN, bX, e1, cD, e2 int32
	var e3, cE, ac, iO, iP, e4, a5, iQ, iR, a6, iS, e5, iT, e6, e7, iU int32
	var iV, cF, ad, iW, iX, e8, a7, iY, iZ, a8, i0, e9, i1, fa, fb, i2 int32
	var i3, cG, ae, i4, i5, fc, a9, i6, i7, ba, i8, fd, i9, fe, ff, ja int32
	var jb, bb, fg, cH, fh, fi, cI, af, jc, jd, fj, bc, je, jf, bd, jg int32
	var fk, jh, fl, fm, ji, jj, cJ, ag, jk, jl, fn, be, jm, jn, bf, jo int32
	var fo, jp, fp, fq, jq, jr, cK, fr, cL, ah, js, jt, fs, bg, ju, jv int32
	var bh, jw, ft, jx, fu, fv, jy, jz, cM, ai, jA, jB, fw, bi, jC, jD int32
	var bj, jE, fx, jF, fy, fz, jG, jH, cN, cO, jI, cP, aj, jJ, jK, fA int32
	var bk, jL, jM, bl, jN, fB, jO, fC, fD, jP, jQ, H, jR, jS, bm, jT int32
	var jU, ak, jV, jW, fE, fF, jX, jY, al, u, am, fG, jZ, bY, bZ, I int32
	var j0, j1, bn, j2, j3, an, j4, j5, fH, j6, j7, cQ, cR, j8, cS, ao int32
	var j9, ka, fI, bo, kb, kc, bp, kd, fJ, ke, fK, fL, kf, kg, cT, ap int32
	var kh, ki, fM, bq, kj, kk, br, kl, fN, km, fO, fP, kn, ko, aq, kp int32
	var kq, fQ, bs, kr, ks, bt, kt, fR, ku, fS, fT, kv, kw, b0, kx, ky int32
	var bu, kz, kA, ar, kB, kC, fU, fV, kD, kE, bv, kF, bw, v, w, x int32
	var y, l, f, g, h, i, G, as, at, au, av, aw, fW, p, q, r int32
	var s, cU, cV, cW, cX, b1, fX, fY, kG, fZ, cY int32
	bx = 0
	f0 = m.G0
	D = f0 - 16
	m.G0 = D
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = bx
	cZ = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(cZ-3) <= 4294967293 {
		goto aC
	}
	b2 = l0 + 48
	f2 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if f2 == 6 {
		goto aD
	}
	c1 = 1
	m.StepsLeft = c - 1
	c2 = Fn690(m, b2, c1)
	a = m.M
	c = m.StepsLeft
	f4 = m.ExcPending
	if f4 != 0 {
		goto a
	}
	if c2 != 0 {
		by = c2
		goto n
	}
	c5 = c1
	c6 = b2
	c7 = 4
aE:
	c8 = 9
	c9 = c5
	da = c6
	db = c7
aF:
	m.StepsLeft = c - 1
	Fn673(m, c8, c9, 0, db, da)
	a = m.M
	c = m.StepsLeft
	f8 = m.ExcPending
	if f8 != 0 {
		goto a
	}
	cY = D
o:
	m.G0 = cY + 16
	m.StepsLeft = c
	return
p:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = di
	dk = 0
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = dk
	*(*int64)(unsafe.Add(a, uint32(j))) = 94489280513
	t = dk
aG:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bz = t + b4
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(bz))))
	if uint32(ax|32-123) <= 4294967269 {
		goto aH
	}
	if uint32(ax-97) < 26 {
		goto aI
	}
	b6 = ax
aJ:
	switch base.I32_extend8_s(b6) - 65 {
	case 0:
		goto aK
	default:
	case 4, 8, 14, 20:
		goto aL
	case 6, 10, 15:
		goto aM
	case 22:
		goto aN
	case 23:
		goto aO
	}
	z = t
	A = j
	B = n
	C = 0
f:
	E = z
	b = A
	d = B
	e = C
aP:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	o = E + b4
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	dO = 0
	if base.B2i32(ay == dO)|base.B2i32(uint32(dj) < uint32(e)) == dO {
		goto aQ
	}
	if d != e {
		goto aR
	}
	b0 = d + 1
	kx = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if kx&64 != 0 {
		goto q
	}
	ky = *(*int32)(unsafe.Add(a, uint32(b)))
	if ky != 1 {
		goto q
	}
	m.StepsLeft = c - 1
	bu = Fn5019(m, b, 1, b0, 24)
	a = m.M
	c = m.StepsLeft
	kz = m.ExcPending
	if kz != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(bu)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(bu)+12)) = b0
	kA = *(*int32)(unsafe.Add(a, uint32(bu)+4))
	*(*int32)(unsafe.Add(a, uint32(bu)+4)) = kA & -513
	bv = bu
j:
	kF = 0
	*(*uint8)(unsafe.Add(a, uint32(bv+e)+16)) = uint8(kF)
	b1 = bv
	fX = e
	fY = D
aS:
	*(*int32)(unsafe.Add(a, uint32(b1)+12)) = fX
	*(*int32)(unsafe.Add(a, uint32(l1))) = b1
	kG = *(*int32)(unsafe.Add(a, uint32(b1)+4))
	if kG&64 != 0 {
		goto aT
	}
	fZ = 262
aU:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = fZ
	cY = fY
	goto o
aV:
	dg = 1
	dh = J + dg
	m.StepsLeft = c - 1
	gd = Fn5014(m, dh&-8+24)
	a = m.M
	c = m.StepsLeft
	ge = m.ExcPending
	if ge != 0 {
		goto a
	}
	di = dh
	n = J
	b4 = dc
	dj = J - dg
	j = gd
	goto p
r:
	de = *(*int32)(unsafe.Add(a, uint32(by)+12))
	df = de + 1
	m.StepsLeft = c - 1
	gb = Fn5014(m, df&-8+24)
	a = m.M
	c = m.StepsLeft
	gc = m.ExcPending
	if gc != 0 {
		goto a
	}
	di = df
	n = de
	b4 = dd
	dj = -1
	j = gb
	goto p
s:
	if J < 0 {
		goto aW
	}
	dc = by + 16
	if J != 0 {
		goto aV
	}
	dd = dc
	goto r
aX:
	f9 = *(*int32)(unsafe.Add(a, uint32(D)+12))
	J = f9
	goto s
aC:
	c0 = 1
	m.StepsLeft = c - 1
	Fn672(m, c0, 2)
	a = m.M
	c = m.StepsLeft
	f1 = m.ExcPending
	if f1 == 0 {
		c8 = c0
		c9 = bx
		da = bx
		db = bx
		goto aF
	}
a:
	m.StepsLeft = c
	return
n:
	if cZ == 1 {
		goto aY
	}
	b3 = l0 - -64
	f5 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if f5 == 4 {
		goto aZ
	}
	c4 = 2
	m.StepsLeft = c - 1
	f6 = Fn697(m, b3, D+12, c4)
	a = m.M
	c = m.StepsLeft
	f7 = m.ExcPending
	if f7 != 0 {
		goto a
	}
	if f6 != 0 {
		goto aX
	}
	c5 = c4
	c6 = b3
	c7 = 0
	goto aE
aD:
	f3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	by = f3
	goto n
aY:
	dd = by + 16
	goto r
aZ:
	c3 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = c3
	J = c3
	goto s
aW:
	m.StepsLeft = c - 1
	Fn680(m, 2, 8896230, 0)
	a = m.M
	c = m.StepsLeft
	ga = m.ExcPending
	if ga != 0 {
		goto a
	}
	cY = D
	goto o
aH:
	if ax != 0 {
		goto a0
	}
	if n != 0 {
		goto a1
	}
	dl = 1
	m.StepsLeft = c - 1
	bA = Fn5019(m, j, dl, dl, 24)
	a = m.M
	c = m.StepsLeft
	gf = m.ExcPending
	if gf != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(bA)+8)) = 4294967296
	gg = *(*int32)(unsafe.Add(a, uint32(bA)+4))
	*(*int32)(unsafe.Add(a, uint32(bA)+4)) = gg & -513
	b5 = bA
a2:
	dm = 0
	*(*uint8)(unsafe.Add(a, uint32(b5)+16)) = uint8(dm)
	b1 = b5
	fX = dm
	fY = D
	goto aS
a0:
	t = t + 1
	goto aG
a1:
	b5 = j
	goto a2
t:
	z = t + 1
	A = dL
	B = dM
	C = dN
	goto f
aL:
	if n == 0 {
		goto a3
	}
	bP = j
	dJ = n
a4:
	dK = 1
	*(*int32)(unsafe.Add(a, uint32(bP)+12)) = dK
	*(*uint8)(unsafe.Add(a, uint32(bP)+16)) = uint8(b6)
	dL = bP
	dM = dJ
	dN = dK
	goto t
aO:
	if n == 0 {
		goto a5
	}
	bN = j
	dG = n
a6:
	dH = 1
	*(*int32)(unsafe.Add(a, uint32(bN)+12)) = dH
	gA = 83
	*(*uint8)(unsafe.Add(a, uint32(bN)+16)) = uint8(gA)
	dL = bN
	dM = dG
	dN = dH
	goto t
aN:
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(bz+1))))
	if uint32(ca-97) < 26 {
		goto a7
	}
	bH = ca
a8:
	dx = bH & 255
	if dx != 72 {
		goto a9
	}
ba:
	if n == 0 {
		goto bb
	}
	bL = j
	dD = n
bc:
	dE = 1
	*(*int32)(unsafe.Add(a, uint32(bL)+12)) = dE
	gx = 87
	*(*uint8)(unsafe.Add(a, uint32(bL)+16)) = uint8(gx)
	z = t + 2
	A = bL
	B = dD
	C = dE
	goto f
aM:
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(bz+1))))
	if uint32(b9-97) < 26 {
		goto bd
	}
	dt = b9
be:
	if dt != 78 {
		z = t
		A = j
		B = n
		C = 0
		goto f
	}
	if n == 0 {
		goto bf
	}
	bG = j
	dv = n
bg:
	dw = 1
	*(*int32)(unsafe.Add(a, uint32(bG)+12)) = dw
	gq = 78
	*(*uint8)(unsafe.Add(a, uint32(bG)+16)) = uint8(gq)
	z = t + 2
	A = bG
	B = dv
	C = dw
	goto f
aK:
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(bz+1))))
	if uint32(b7-97) < 26 {
		goto bh
	}
	dn = b7
bi:
	if dn == 69 {
		goto bj
	}
	if n == 0 {
		goto bk
	}
	bE = j
	ds = n
bl:
	b8 = 1
	*(*int32)(unsafe.Add(a, uint32(bE)+12)) = b8
	gm = 65
	*(*uint8)(unsafe.Add(a, uint32(bE)+16)) = uint8(gm)
	z = t + b8
	A = bE
	B = ds
	C = b8
	goto f
aI:
	b6 = ax & 95
	goto aJ
bh:
	dn = b7 & 95
	goto bi
bj:
	if n == 0 {
		goto bm
	}
	bC = j
	dp = n
bn:
	dq = 1
	*(*int32)(unsafe.Add(a, uint32(bC)+12)) = dq
	gj = 69
	*(*uint8)(unsafe.Add(a, uint32(bC)+16)) = uint8(gj)
	z = t + 2
	A = bC
	B = dp
	C = dq
	goto f
bm:
	do = 2
	m.StepsLeft = c - 1
	bB = Fn5019(m, j, 1, do, 24)
	a = m.M
	c = m.StepsLeft
	gh = m.ExcPending
	if gh != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(bB)+8)) = 8589934592
	gi = *(*int32)(unsafe.Add(a, uint32(bB)+4))
	*(*int32)(unsafe.Add(a, uint32(bB)+4)) = gi & -513
	bC = bB
	dp = do
	goto bn
bk:
	dr = 2
	m.StepsLeft = c - 1
	bD = Fn5019(m, j, 1, dr, 24)
	a = m.M
	c = m.StepsLeft
	gk = m.ExcPending
	if gk != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(bD)+8)) = 8589934592
	gl = *(*int32)(unsafe.Add(a, uint32(bD)+4))
	*(*int32)(unsafe.Add(a, uint32(bD)+4)) = gl & -513
	bE = bD
	ds = dr
	goto bl
bd:
	dt = b9 & 95
	goto be
bf:
	du = 2
	m.StepsLeft = c - 1
	bF = Fn5019(m, j, 1, du, 24)
	a = m.M
	c = m.StepsLeft
	gn = m.ExcPending
	if gn != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(bF)+8)) = 8589934592
	gp = *(*int32)(unsafe.Add(a, uint32(bF)+4))
	*(*int32)(unsafe.Add(a, uint32(bF)+4)) = gp & -513
	bG = bF
	dv = du
	goto bg
a7:
	bH = ca & 95
	goto a8
a9:
	if dx == 82 {
		goto bo
	}
	dB = 0
	if 25 < uint32((bH|32-97)&255) {
		z = t
		A = j
		B = n
		C = dB
		goto f
	}
	gu = int32(*(*uint8)(unsafe.Add(a, uint32(bH&127)+uint32(_consts[13]))))
	if gu&1 == 0 {
		z = t
		A = j
		B = n
		C = dB
		goto f
	}
	goto ba
bo:
	if n == 0 {
		goto bp
	}
	bJ = j
	dz = n
bq:
	dA = 1
	*(*int32)(unsafe.Add(a, uint32(bJ)+12)) = dA
	gt = 82
	*(*uint8)(unsafe.Add(a, uint32(bJ)+16)) = uint8(gt)
	z = t + 2
	A = bJ
	B = dz
	C = dA
	goto f
bp:
	dy = 2
	m.StepsLeft = c - 1
	bI = Fn5019(m, j, 1, dy, 24)
	a = m.M
	c = m.StepsLeft
	gr = m.ExcPending
	if gr != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(bI)+8)) = 8589934592
	gs = *(*int32)(unsafe.Add(a, uint32(bI)+4))
	*(*int32)(unsafe.Add(a, uint32(bI)+4)) = gs & -513
	bJ = bI
	dz = dy
	goto bq
bb:
	dC = 2
	m.StepsLeft = c - 1
	bK = Fn5019(m, j, 1, dC, 24)
	a = m.M
	c = m.StepsLeft
	gv = m.ExcPending
	if gv != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(bK)+8)) = 8589934592
	gw = *(*int32)(unsafe.Add(a, uint32(bK)+4))
	*(*int32)(unsafe.Add(a, uint32(bK)+4)) = gw & -513
	bL = bK
	dD = dC
	goto bc
a5:
	dF = 2
	m.StepsLeft = c - 1
	bM = Fn5019(m, j, 1, dF, 24)
	a = m.M
	c = m.StepsLeft
	gy = m.ExcPending
	if gy != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(bM)+8)) = 8589934592
	gz = *(*int32)(unsafe.Add(a, uint32(bM)+4))
	*(*int32)(unsafe.Add(a, uint32(bM)+4)) = gz & -513
	bN = bM
	dG = dF
	goto a6
a3:
	dI = 2
	m.StepsLeft = c - 1
	bO = Fn5019(m, j, 1, dI, 24)
	a = m.M
	c = m.StepsLeft
	gB = m.ExcPending
	if gB != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(bO)+8)) = 8589934592
	gC = *(*int32)(unsafe.Add(a, uint32(bO)+4))
	*(*int32)(unsafe.Add(a, uint32(bO)+4)) = gC & -513
	bP = bO
	dJ = dI
	goto a4
k:
	E = cU + 1
	b = cV
	d = cW
	e = cX
	goto aP
d:
	cU = E + s
	cV = p
	cW = q
	cX = r
	goto k
g:
	fW = au + e
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = fW
	*(*uint8)(unsafe.Add(a, uint32(G+at)+16)) = uint8(av)
	p = G
	q = as
	r = fW
	s = aw
	goto d
b:
	G = f
	as = g
	at = e
	au = h
	av = i
	aw = k
	goto g
c:
	f = b
	g = d
	h = 1
	i = l
	goto b
u:
	f = aA
	g = L
	h = dS
	i = cc
	goto b
v:
	f = aC
	g = N
	h = dY
	i = ce
	goto b
w:
	f = aE
	g = O
	h = d2
	i = cf
	goto b
e:
	G = v
	as = w
	at = e
	au = x
	av = y
	aw = 1
	goto g
h:
	v = b
	w = d
	x = 1
	y = bw
	goto e
x:
	v = aG
	w = P
	x = d6
	y = cg
	goto e
y:
	f = aI
	g = Q
	h = ea
	i = ch
	goto b
z:
	v = aK
	w = R
	x = ef
	y = ck
	goto e
A:
	f = aM
	g = S
	h = ej
	i = cl
	goto b
B:
	v = aO
	w = T
	x = ep
	y = cp
	goto e
C:
	f = aQ
	g = U
	h = eu
	i = cs
	goto b
D:
	f = aS
	g = V
	h = ez
	i = ct
	goto b
E:
	f = aU
	g = W
	h = eD
	i = cu
	goto b
F:
	f = aW
	g = X
	h = eH
	i = cx
	goto b
G:
	f = aY
	g = Y
	h = eL
	i = cy
	goto b
H:
	f = a0
	g = Z
	h = eQ
	i = cA
	goto b
I:
	f = a2
	g = aa
	h = eU
	i = cB
	goto b
J:
	f = a4
	g = ab
	h = eY
	i = cC
	goto b
K:
	f = a6
	g = ac
	h = e5
	i = cE
	goto b
L:
	v = a8
	w = ad
	x = e9
	y = cF
	goto e
M:
	f = ba
	g = ae
	h = fd
	i = cG
	goto b
N:
	f = bd
	g = af
	h = fk
	i = cI
	goto b
O:
	v = bf
	w = ag
	x = fo
	y = cJ
	goto e
P:
	f = bh
	g = ah
	h = ft
	i = cL
	goto b
Q:
	f = bj
	g = ai
	h = fx
	i = cM
	goto b
R:
	f = bl
	g = aj
	h = fB
	i = cP
	goto b
S:
	f = bp
	g = ao
	h = fJ
	i = cS
	goto b
T:
	f = br
	g = ap
	h = fN
	i = cT
	goto b
aQ:
	if 25 < uint32(ay|32-97) {
		cU = E
		cV = b
		cW = d
		cX = e
		goto k
	}
	if uint32(ay-97) < 26 {
		goto br
	}
	K = ay
bs:
	if E != 0 {
		goto bt
	}
	F = 0
bu:
	dQ = base.I32_extend8_s(K)
	if base.B2i32(K<<24 != 1124073472)&base.B2i32(base.I32_extend8_s(F) == dQ) != 0 {
		cU = E
		cV = b
		cW = d
		cX = e
		goto k
	}
	k = 0
	switch dQ - 66 {
	case 0:
		goto bv
	case 1:
		goto bw
	case 2:
		goto bx
	default:
		p = b
		q = d
		r = e
		s = k
		goto d
	case 4, 8, 10, 11, 12, 16:
		goto by
	case 5:
		goto bz
	case 6:
		goto bA
	case 9:
		goto bB
	case 14:
		goto bC
	case 15:
		goto bD
	case 17:
		goto bE
	case 18:
		goto bF
	case 20:
		goto bG
	case 21:
		goto bH
	case 22:
		goto bI
	case 23:
		goto bJ
	case 24:
		goto bK
	}
br:
	K = ay & 95
	goto bs
bt:
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(o-1))))
	if uint32(cb-97) < 26 {
		goto bL
	}
	dP = cb
bM:
	F = dP
	goto bu
bL:
	dP = cb & 95
	goto bM
by:
	if uint32(e) < uint32(d) {
		l = K
		goto c
	}
	aq = d + 2
	kp = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if kp&64 != 0 {
		goto U
	}
	kq = *(*int32)(unsafe.Add(a, uint32(b)))
	if kq != 1 {
		goto U
	}
	fQ = 1
	m.StepsLeft = c - 1
	bs = Fn5019(m, b, fQ, aq, 24)
	a = m.M
	c = m.StepsLeft
	kr = m.ExcPending
	if kr != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(bs)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(bs)+12)) = aq
	ks = *(*int32)(unsafe.Add(a, uint32(bs)+4))
	*(*int32)(unsafe.Add(a, uint32(bs)+4)) = ks & -513
	f = bs
	g = aq
	h = fQ
	i = K
	goto b
bK:
	cT = 83
	if uint32(e) < uint32(d) {
		l = cT
		goto c
	}
	ap = d + 2
	kh = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if kh&64 != 0 {
		goto V
	}
	ki = *(*int32)(unsafe.Add(a, uint32(b)))
	if ki != 1 {
		goto V
	}
	fM = 1
	m.StepsLeft = c - 1
	bq = Fn5019(m, b, fM, ap, 24)
	a = m.M
	c = m.StepsLeft
	kj = m.ExcPending
	if kj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(bq)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(bq)+12)) = ap
	kk = *(*int32)(unsafe.Add(a, uint32(bq)+4))
	*(*int32)(unsafe.Add(a, uint32(bq)+4)) = kk & -513
	f = bq
	g = ap
	h = fM
	i = cT
	goto b
bJ:
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(o+1))))
	if uint32(cQ-97) < 26 {
		goto bN
	}
	cR = cQ
bO:
	if 25 < uint32((cR|32-97)&255) {
		p = b
		q = d
		r = e
		s = k
		goto d
	}
	j8 = int32(*(*uint8)(unsafe.Add(a, uint32(cR&127)+uint32(_consts[13]))))
	if j8&1 == 0 {
		p = b
		q = d
		r = e
		s = k
		goto d
	}
	cS = 89
	if uint32(e) < uint32(d) {
		l = cS
		goto c
	}
	ao = d + 2
	j9 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if j9&64 != 0 {
		goto W
	}
	ka = *(*int32)(unsafe.Add(a, uint32(b)))
	if ka != 1 {
		goto W
	}
	fI = 1
	m.StepsLeft = c - 1
	bo = Fn5019(m, b, fI, ao, 24)
	a = m.M
	c = m.StepsLeft
	kb = m.ExcPending
	if kb != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(bo)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(bo)+12)) = ao
	kc = *(*int32)(unsafe.Add(a, uint32(bo)+4))
	*(*int32)(unsafe.Add(a, uint32(bo)+4)) = kc & -513
	f = bo
	g = ao
	h = fI
	i = cS
	goto b
bI:
	if uint32(e) < uint32(d) {
		goto bP
	}
	H = d + 2
	jR = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if jR&64 != 0 {
		goto X
	}
	jS = *(*int32)(unsafe.Add(a, uint32(b)))
	if jS != 1 {
		goto X
	}
	m.StepsLeft = c - 1
	bm = Fn5019(m, b, 1, H, 24)
	a = m.M
	c = m.StepsLeft
	jT = m.ExcPending
	if jT != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(bm)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(bm)+12)) = H
	jU = *(*int32)(unsafe.Add(a, uint32(bm)+4))
	*(*int32)(unsafe.Add(a, uint32(bm)+4)) = jU & -513
	al = H
	u = bm
l:
	am = e + 1
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = am
	fG = u + 16
	jZ = 75
	*(*uint8)(unsafe.Add(a, uint32(fG+e))) = uint8(jZ)
	bY = 83
	bZ = 2
	if uint32(am) < uint32(al) {
		goto bQ
	}
	I = al + 2
	j0 = int32(*(*uint8)(unsafe.Add(a, uint32(u)+4)))
	if j0&64 != 0 {
		goto Y
	}
	j1 = *(*int32)(unsafe.Add(a, uint32(u)))
	if j1 != 1 {
		goto Y
	}
	m.StepsLeft = c - 1
	bn = Fn5019(m, u, 1, I, 24)
	a = m.M
	c = m.StepsLeft
	j2 = m.ExcPending
	if j2 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(bn)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(bn)+12)) = I
	j3 = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	*(*int32)(unsafe.Add(a, uint32(bn)+4)) = j3 & -513
	G = bn
	as = I
	at = am
	au = bZ
	av = bY
	aw = k
	goto g
bH:
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(o+1))))
	if uint32(cN-97) < 26 {
		goto bR
	}
	cO = cN
bS:
	if 25 < uint32((cO|32-97)&255) {
		p = b
		q = d
		r = e
		s = k
		goto d
	}
	jI = int32(*(*uint8)(unsafe.Add(a, uint32(cO&127)+uint32(_consts[13]))))
	if jI&1 == 0 {
		p = b
		q = d
		r = e
		s = k
		goto d
	}
	cP = 87
	if uint32(e) < uint32(d) {
		l = cP
		goto c
	}
	aj = d + 2
	jJ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if jJ&64 != 0 {
		goto Z
	}
	jK = *(*int32)(unsafe.Add(a, uint32(b)))
	if jK != 1 {
		goto Z
	}
	fA = 1
	m.StepsLeft = c - 1
	bk = Fn5019(m, b, fA, aj, 24)
	a = m.M
	c = m.StepsLeft
	jL = m.ExcPending
	if jL != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(bk)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(bk)+12)) = aj
	jM = *(*int32)(unsafe.Add(a, uint32(bk)+4))
	*(*int32)(unsafe.Add(a, uint32(bk)+4)) = jM & -513
	f = bk
	g = aj
	h = fA
	i = cP
	goto b
bG:
	cM = 70
	if uint32(e) < uint32(d) {
		l = cM
		goto c
	}
	ai = d + 2
	jA = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if jA&64 != 0 {
		goto aa
	}
	jB = *(*int32)(unsafe.Add(a, uint32(b)))
	if jB != 1 {
		goto aa
	}
	fw = 1
	m.StepsLeft = c - 1
	bi = Fn5019(m, b, fw, ai, 24)
	a = m.M
	c = m.StepsLeft
	jC = m.ExcPending
	if jC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(bi)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(bi)+12)) = ai
	jD = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	*(*int32)(unsafe.Add(a, uint32(bi)+4)) = jD & -513
	f = bi
	g = ai
	h = fw
	i = cM
	goto b
bF:
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(o+1))))
	if uint32(bb-97) < 26 {
		goto bT
	}
	fg = bb
bU:
	switch fg&255 - 67 {
	case 0:
		goto bV
	default:
	case 5:
		goto bW
	case 6:
		goto bX
	}
i:
	cL = 84
	if uint32(e) < uint32(d) {
		l = cL
		goto c
	}
	ah = d + 2
	js = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if js&64 != 0 {
		goto ab
	}
	jt = *(*int32)(unsafe.Add(a, uint32(b)))
	if jt != 1 {
		goto ab
	}
	fs = 1
	m.StepsLeft = c - 1
	bg = Fn5019(m, b, fs, ah, 24)
	a = m.M
	c = m.StepsLeft
	ju = m.ExcPending
	if ju != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(bg)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(bg)+12)) = ah
	jv = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	*(*int32)(unsafe.Add(a, uint32(bg)+4)) = jv & -513
	f = bg
	g = ah
	h = fs
	i = cL
	goto b
bE:
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(o+1))))
	if uint32(bX-97) < 26 {
		goto bY
	}
	e1 = bX
bZ:
	switch e1&255 - 72 {
	case 0:
		goto b0
	case 1:
		goto b1
	default:
	}
ac:
	cG = 83
	if uint32(e) < uint32(d) {
		l = cG
		goto c
	}
	ae = d + 2
	i4 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if i4&64 != 0 {
		goto ad
	}
	i5 = *(*int32)(unsafe.Add(a, uint32(b)))
	if i5 != 1 {
		goto ad
	}
	fc = 1
	m.StepsLeft = c - 1
	a9 = Fn5019(m, b, fc, ae, 24)
	a = m.M
	c = m.StepsLeft
	i6 = m.ExcPending
	if i6 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(a9)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(a9)+12)) = ae
	i7 = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	*(*int32)(unsafe.Add(a, uint32(a9)+4)) = i7 & -513
	f = a9
	g = ae
	h = fc
	i = cG
	goto b
bD:
	cC = 75
	if uint32(e) < uint32(d) {
		l = cC
		goto c
	}
	ab = d + 2
	iG = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if iG&64 != 0 {
		goto ae
	}
	iH = *(*int32)(unsafe.Add(a, uint32(b)))
	if iH != 1 {
		goto ae
	}
	eX = 1
	m.StepsLeft = c - 1
	a3 = Fn5019(m, b, eX, ab, 24)
	a = m.M
	c = m.StepsLeft
	iI = m.ExcPending
	if iI != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(a3)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(a3)+12)) = ab
	iJ = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	*(*int32)(unsafe.Add(a, uint32(a3)+4)) = iJ & -513
	f = a3
	g = ab
	h = eX
	i = cC
	goto b
bC:
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(o+1))))
	if uint32(cz-97) < 26 {
		goto b2
	}
	eO = cz
b3:
	if eO == 72 {
		goto b4
	}
	cB = 80
	if uint32(e) < uint32(d) {
		l = cB
		goto c
	}
	aa = d + 2
	iy = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if iy&64 != 0 {
		goto af
	}
	iz = *(*int32)(unsafe.Add(a, uint32(b)))
	if iz != 1 {
		goto af
	}
	eT = 1
	m.StepsLeft = c - 1
	a1 = Fn5019(m, b, eT, aa, 24)
	a = m.M
	c = m.StepsLeft
	iA = m.ExcPending
	if iA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(a1)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(a1)+12)) = aa
	iB = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	*(*int32)(unsafe.Add(a, uint32(a1)+4)) = iB & -513
	f = a1
	g = aa
	h = eT
	i = cB
	goto b
bB:
	if F&255 == 67 {
		p = b
		q = d
		r = e
		s = k
		goto d
	}
	cy = 75
	if uint32(e) < uint32(d) {
		l = cy
		goto c
	}
	Y = d + 2
	ii = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if ii&64 != 0 {
		goto ag
	}
	ij = *(*int32)(unsafe.Add(a, uint32(b)))
	if ij != 1 {
		goto ag
	}
	eK = 1
	m.StepsLeft = c - 1
	aX = Fn5019(m, b, eK, Y, 24)
	a = m.M
	c = m.StepsLeft
	ik = m.ExcPending
	if ik != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aX)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(aX)+12)) = Y
	il = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	*(*int32)(unsafe.Add(a, uint32(aX)+4)) = il & -513
	f = aX
	g = Y
	h = eK
	i = cy
	goto b
bA:
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(o+1))))
	if uint32(cv-97) < 26 {
		goto b5
	}
	cw = cv
b6:
	if 25 < uint32((cw|32-97)&255) {
		p = b
		q = d
		r = e
		s = k
		goto d
	}
	h7 = int32(*(*uint8)(unsafe.Add(a, uint32(cw&127)+uint32(_consts[13]))))
	if h7&1 == 0 {
		p = b
		q = d
		r = e
		s = k
		goto d
	}
	if uint32((F|32-97)&255) <= 25 {
		goto b7
	}
b8:
	cx = 72
	if uint32(e) < uint32(d) {
		l = cx
		goto c
	}
	X = d + 2
	h9 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if h9&64 != 0 {
		goto ah
	}
	ia = *(*int32)(unsafe.Add(a, uint32(b)))
	if ia != 1 {
		goto ah
	}
	eG = 1
	m.StepsLeft = c - 1
	aV = Fn5019(m, b, eG, X, 24)
	a = m.M
	c = m.StepsLeft
	ib = m.ExcPending
	if ib != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aV)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(aV)+12)) = X
	ic = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	*(*int32)(unsafe.Add(a, uint32(aV)+4)) = ic & -513
	f = aV
	g = X
	h = eG
	i = cx
	goto b
bz:
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(o+1))))
	if uint32(bT-97) < 26 {
		goto b9
	}
	bU = bT
ca:
	em = bU & 255
	if em != 78 {
		goto cb
	}
	if bT == 0 {
		p = b
		q = d
		r = e
		s = k
		goto d
	}
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(o+2))))
	if uint32(cq-97) < 26 {
		goto cc
	}
	cr = cq
cd:
	if 25 < uint32((cr|32-97)&255) {
		p = b
		q = d
		r = e
		s = k
		goto d
	}
	if cr&255 == 69 {
		goto ce
	}
cf:
	cs = 75
	if uint32(e) < uint32(d) {
		l = cs
		goto c
	}
	U = d + 2
	hI = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if hI&64 != 0 {
		goto ai
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(b)))
	if hJ != 1 {
		goto ai
	}
	et = 1
	m.StepsLeft = c - 1
	aP = Fn5019(m, b, et, U, 24)
	a = m.M
	c = m.StepsLeft
	hK = m.ExcPending
	if hK != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aP)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(aP)+12)) = U
	hL = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	*(*int32)(unsafe.Add(a, uint32(aP)+4)) = hL & -513
	f = aP
	g = U
	h = et
	i = cs
	goto b
bx:
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(o+1))))
	if uint32(bS-97) < 26 {
		goto cg
	}
	ed = bS
ch:
	if base.B2i32(bS == 0)|base.B2i32(ed != 71) != 0 {
		goto m
	}
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(o+2))))
	if uint32(ci-97) < 26 {
		goto ci
	}
	cj = ci
cj:
	if 25 < uint32((cj|32-97)&255) {
		goto m
	}
	hi = int32(*(*uint8)(unsafe.Add(a, uint32(cj&127)+uint32(_consts[13]))))
	if hi&8 == 0 {
		goto m
	}
	ck = 74
	if uint32(e) < uint32(d) {
		bw = ck
		goto h
	}
	R = d + 2
	hj = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if hj&64 != 0 {
		goto aj
	}
	hk = *(*int32)(unsafe.Add(a, uint32(b)))
	if hk != 1 {
		goto aj
	}
	ee = 1
	m.StepsLeft = c - 1
	aJ = Fn5019(m, b, ee, R, 24)
	a = m.M
	c = m.StepsLeft
	hl = m.ExcPending
	if hl != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aJ)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(aJ)+12)) = R
	hm = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	*(*int32)(unsafe.Add(a, uint32(aJ)+4)) = hm & -513
	v = aJ
	w = R
	x = ee
	y = ck
	goto e
bw:
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(o+1))))
	if uint32(bQ-97) < 26 {
		goto ck
	}
	bR = bQ
cl:
	if 25 < uint32((bR|32-97)&255) {
		goto ak
	}
	dV = bR & 127
	gL = int32(*(*uint8)(unsafe.Add(a, uint32(dV)+uint32(_consts[13]))))
	if gL&8 == 0 {
		goto ak
	}
	if base.B2i32(bQ == 0)|base.B2i32(dV != 73) != 0 {
		goto al
	}
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(o+2))))
	if uint32(cd-97) < 26 {
		goto cm
	}
	dW = cd
cn:
	if dW != 65 {
		goto al
	}
	ce = 88
	if uint32(e) < uint32(d) {
		l = ce
		goto c
	}
	N = d + 2
	gM = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if gM&64 != 0 {
		goto am
	}
	gN = *(*int32)(unsafe.Add(a, uint32(b)))
	if gN != 1 {
		goto am
	}
	dX = 1
	m.StepsLeft = c - 1
	aB = Fn5019(m, b, dX, N, 24)
	a = m.M
	c = m.StepsLeft
	gO = m.ExcPending
	if gO != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aB)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(aB)+12)) = N
	gP = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	*(*int32)(unsafe.Add(a, uint32(aB)+4)) = gP & -513
	f = aB
	g = N
	h = dX
	i = ce
	goto b
bv:
	if F&255 == 77 {
		p = b
		q = d
		r = e
		s = k
		goto d
	}
	cc = 66
	if uint32(e) < uint32(d) {
		l = cc
		goto c
	}
	L = d + 2
	gD = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if gD&64 != 0 {
		goto an
	}
	gE = *(*int32)(unsafe.Add(a, uint32(b)))
	if gE != 1 {
		goto an
	}
	dR = 1
	m.StepsLeft = c - 1
	az = Fn5019(m, b, dR, L, 24)
	a = m.M
	c = m.StepsLeft
	gF = m.ExcPending
	if gF != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(az)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(az)+12)) = L
	gG = *(*int32)(unsafe.Add(a, uint32(az)+4))
	*(*int32)(unsafe.Add(a, uint32(az)+4)) = gG & -513
	f = az
	g = L
	h = dR
	i = cc
	goto b
an:
	m.StepsLeft = c - 1
	aA = Fn5014(m, L&-8+24)
	a = m.M
	c = m.StepsLeft
	gH = m.ExcPending
	if gH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aA)+12)) = L
	*(*int32)(unsafe.Add(a, uint32(aA)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(aA))) = 94489280513
	dS = 1
	gI = *(*int32)(unsafe.Add(a, uint32(b)+12))
	dT = gI + dS
	if dT != 0 {
		goto co
	}
cp:
	gJ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if gJ&64 != 0 {
		goto u
	}
	gK = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = gK - 1
	goto u
co:
	dU = 16
	base.MemoryCopy(m, aA+dU, b+dU, dT)
	goto cp
ak:
	if bR&255 == 72 {
		goto cq
	}
	ch = 75
	if uint32(e) < uint32(d) {
		l = ch
		goto c
	}
	Q = d + 2
	ha = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if ha&64 != 0 {
		goto ao
	}
	hb = *(*int32)(unsafe.Add(a, uint32(b)))
	if hb != 1 {
		goto ao
	}
	d9 = 1
	m.StepsLeft = c - 1
	aH = Fn5019(m, b, d9, Q, 24)
	a = m.M
	c = m.StepsLeft
	hc = m.ExcPending
	if hc != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aH)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(aH)+12)) = Q
	hd = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	*(*int32)(unsafe.Add(a, uint32(aH)+4)) = hd & -513
	f = aH
	g = Q
	h = d9
	i = ch
	goto b
ck:
	bR = bQ & 95
	goto cl
al:
	if F&255 == 83 {
		p = b
		q = d
		r = e
		s = k
		goto d
	}
	cf = 83
	if uint32(e) < uint32(d) {
		l = cf
		goto c
	}
	O = d + 2
	gU = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if gU&64 != 0 {
		goto ap
	}
	gV = *(*int32)(unsafe.Add(a, uint32(b)))
	if gV != 1 {
		goto ap
	}
	d1 = 1
	m.StepsLeft = c - 1
	aD = Fn5019(m, b, d1, O, 24)
	a = m.M
	c = m.StepsLeft
	gW = m.ExcPending
	if gW != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aD)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(aD)+12)) = O
	gX = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = gX & -513
	f = aD
	g = O
	h = d1
	i = cf
	goto b
cm:
	dW = cd & 95
	goto cn
am:
	m.StepsLeft = c - 1
	aC = Fn5014(m, N&-8+24)
	a = m.M
	c = m.StepsLeft
	gQ = m.ExcPending
	if gQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aC)+12)) = N
	*(*int32)(unsafe.Add(a, uint32(aC)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(aC))) = 94489280513
	dY = 1
	gR = *(*int32)(unsafe.Add(a, uint32(b)+12))
	dZ = gR + dY
	if dZ != 0 {
		goto cr
	}
cs:
	gS = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if gS&64 != 0 {
		goto v
	}
	gT = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = gT - 1
	goto v
cr:
	d0 = 16
	base.MemoryCopy(m, aC+d0, b+d0, dZ)
	goto cs
ap:
	m.StepsLeft = c - 1
	aE = Fn5014(m, O&-8+24)
	a = m.M
	c = m.StepsLeft
	gY = m.ExcPending
	if gY != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aE)+12)) = O
	*(*int32)(unsafe.Add(a, uint32(aE)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(aE))) = 94489280513
	d2 = 1
	gZ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	d3 = gZ + d2
	if d3 != 0 {
		goto ct
	}
cu:
	g0 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if g0&64 != 0 {
		goto w
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = g1 - 1
	goto w
ct:
	d4 = 16
	base.MemoryCopy(m, aE+d4, b+d4, d3)
	goto cu
cq:
	cg = 88
	if uint32(e) < uint32(d) {
		bw = cg
		goto h
	}
	P = d + 2
	g2 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if g2&64 != 0 {
		goto aq
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(b)))
	if g3 != 1 {
		goto aq
	}
	d5 = 1
	m.StepsLeft = c - 1
	aF = Fn5019(m, b, d5, P, 24)
	a = m.M
	c = m.StepsLeft
	g4 = m.ExcPending
	if g4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aF)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(aF)+12)) = P
	g5 = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	*(*int32)(unsafe.Add(a, uint32(aF)+4)) = g5 & -513
	v = aF
	w = P
	x = d5
	y = cg
	goto e
aq:
	m.StepsLeft = c - 1
	aG = Fn5014(m, P&-8+24)
	a = m.M
	c = m.StepsLeft
	g6 = m.ExcPending
	if g6 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aG)+12)) = P
	*(*int32)(unsafe.Add(a, uint32(aG)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(aG))) = 94489280513
	d6 = 1
	g7 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	d7 = g7 + d6
	if d7 != 0 {
		goto cv
	}
cw:
	g8 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if g8&64 != 0 {
		goto x
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = g9 - 1
	goto x
cv:
	d8 = 16
	base.MemoryCopy(m, aG+d8, b+d8, d7)
	goto cw
ao:
	m.StepsLeft = c - 1
	aI = Fn5014(m, Q&-8+24)
	a = m.M
	c = m.StepsLeft
	he = m.ExcPending
	if he != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aI)+12)) = Q
	*(*int32)(unsafe.Add(a, uint32(aI)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(aI))) = 94489280513
	ea = 1
	hf = *(*int32)(unsafe.Add(a, uint32(b)+12))
	eb = hf + ea
	if eb != 0 {
		goto cx
	}
cy:
	hg = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if hg&64 != 0 {
		goto y
	}
	hh = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = hh - 1
	goto y
cx:
	ec = 16
	base.MemoryCopy(m, aI+ec, b+ec, eb)
	goto cy
cg:
	ed = bS & 95
	goto ch
m:
	cl = 84
	if uint32(e) < uint32(d) {
		l = cl
		goto c
	}
	S = d + 2
	hr = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if hr&64 != 0 {
		goto ar
	}
	hs = *(*int32)(unsafe.Add(a, uint32(b)))
	if hs != 1 {
		goto ar
	}
	ei = 1
	m.StepsLeft = c - 1
	aL = Fn5019(m, b, ei, S, 24)
	a = m.M
	c = m.StepsLeft
	ht = m.ExcPending
	if ht != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aL)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(aL)+12)) = S
	hu = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	*(*int32)(unsafe.Add(a, uint32(aL)+4)) = hu & -513
	f = aL
	g = S
	h = ei
	i = cl
	goto b
ci:
	cj = ci & 95
	goto cj
aj:
	m.StepsLeft = c - 1
	aK = Fn5014(m, R&-8+24)
	a = m.M
	c = m.StepsLeft
	hn = m.ExcPending
	if hn != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aK)+12)) = R
	*(*int32)(unsafe.Add(a, uint32(aK)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(aK))) = 94489280513
	ef = 1
	ho = *(*int32)(unsafe.Add(a, uint32(b)+12))
	eg = ho + ef
	if eg != 0 {
		goto cz
	}
cA:
	hp = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if hp&64 != 0 {
		goto z
	}
	hq = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = hq - 1
	goto z
cz:
	eh = 16
	base.MemoryCopy(m, aK+eh, b+eh, eg)
	goto cA
ar:
	m.StepsLeft = c - 1
	aM = Fn5014(m, S&-8+24)
	a = m.M
	c = m.StepsLeft
	hv = m.ExcPending
	if hv != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aM)+12)) = S
	*(*int32)(unsafe.Add(a, uint32(aM)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(aM))) = 94489280513
	ej = 1
	hw = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ek = hw + ej
	if ek != 0 {
		goto cB
	}
cC:
	hx = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if hx&64 != 0 {
		goto A
	}
	hy = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = hy - 1
	goto A
cB:
	el = 16
	base.MemoryCopy(m, aM+el, b+el, ek)
	goto cC
cD:
	ex = 255
	if base.B2i32(F&ex == 71)|base.B2i32(25 < uint32((bU|32-97)&ex)) != 0 {
		goto as
	}
	hQ = int32(*(*uint8)(unsafe.Add(a, uint32(bU&127)+uint32(_consts[13]))))
	if hQ&8 == 0 {
		goto as
	}
	ct = 74
	if uint32(e) < uint32(d) {
		l = ct
		goto c
	}
	V = d + 2
	hR = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if hR&64 != 0 {
		goto at
	}
	hS = *(*int32)(unsafe.Add(a, uint32(b)))
	if hS != 1 {
		goto at
	}
	ey = 1
	m.StepsLeft = c - 1
	aR = Fn5019(m, b, ey, V, 24)
	a = m.M
	c = m.StepsLeft
	hT = m.ExcPending
	if hT != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aR)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(aR)+12)) = V
	hU = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	*(*int32)(unsafe.Add(a, uint32(aR)+4)) = hU & -513
	f = aR
	g = V
	h = ey
	i = ct
	goto b
b9:
	bU = bT & 95
	goto ca
cb:
	if em != 72 {
		goto cD
	}
	if uint32(E) < 3 {
		goto au
	}
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(o-3))))
	if uint32(cm-97) < 26 {
		goto cE
	}
	cn = cm
cF:
	if uint32((cn|32-97)&255) <= 25 {
		goto cG
	}
cH:
	if E == 3 {
		goto au
	}
	co = int32(*(*uint8)(unsafe.Add(a, uint32(o-4))))
	if uint32(co-97) < 26 {
		goto cI
	}
	en = co
cJ:
	if en == 72 {
		p = b
		q = d
		r = e
		s = k
		goto d
	}
au:
	cp = 70
	if uint32(e) < uint32(d) {
		bw = cp
		goto h
	}
	T = d + 2
	hA = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if hA&64 != 0 {
		goto av
	}
	hB = *(*int32)(unsafe.Add(a, uint32(b)))
	if hB != 1 {
		goto av
	}
	eo = 1
	m.StepsLeft = c - 1
	aN = Fn5019(m, b, eo, T, 24)
	a = m.M
	c = m.StepsLeft
	hC = m.ExcPending
	if hC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aN)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(aN)+12)) = T
	hD = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	*(*int32)(unsafe.Add(a, uint32(aN)+4)) = hD & -513
	v = aN
	w = T
	x = eo
	y = cp
	goto e
cE:
	cn = cm & 95
	goto cF
cG:
	hz = int32(*(*uint8)(unsafe.Add(a, uint32(cn&127)+uint32(_consts[13]))))
	if hz&16 != 0 {
		p = b
		q = d
		r = e
		s = k
		goto d
	}
	goto cH
cI:
	en = co & 95
	goto cJ
av:
	m.StepsLeft = c - 1
	aO = Fn5014(m, T&-8+24)
	a = m.M
	c = m.StepsLeft
	hE = m.ExcPending
	if hE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aO)+12)) = T
	*(*int32)(unsafe.Add(a, uint32(aO)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(aO))) = 94489280513
	ep = 1
	hF = *(*int32)(unsafe.Add(a, uint32(b)+12))
	eq = hF + ep
	if eq != 0 {
		goto cK
	}
cL:
	hG = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if hG&64 != 0 {
		goto B
	}
	hH = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = hH - 1
	goto B
cK:
	er = 16
	base.MemoryCopy(m, aO+er, b+er, eq)
	goto cL
cc:
	cr = cq & 95
	goto cd
ce:
	bV = 0
cM:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(o+bV))))
	if bW != 0 {
		goto cN
	}
cO:
	if uint32(bW-97) < 26 {
		goto cP
	}
	es = bW
cQ:
	if es == 68 {
		p = b
		q = d
		r = e
		s = k
		goto d
	}
	goto cf
cN:
	if uint32(bV) < 3 {
		bV = bV + 1
		goto cM
	}
	goto cO
cP:
	es = bW & 95
	goto cQ
ai:
	m.StepsLeft = c - 1
	aQ = Fn5014(m, U&-8+24)
	a = m.M
	c = m.StepsLeft
	hM = m.ExcPending
	if hM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aQ)+12)) = U
	*(*int32)(unsafe.Add(a, uint32(aQ)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(aQ))) = 94489280513
	eu = 1
	hN = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ev = hN + eu
	if ev != 0 {
		goto cR
	}
cS:
	hO = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if hO&64 != 0 {
		goto C
	}
	hP = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = hP - 1
	goto C
cR:
	ew = 16
	base.MemoryCopy(m, aQ+ew, b+ew, ev)
	goto cS
as:
	cu = 75
	if uint32(e) < uint32(d) {
		l = cu
		goto c
	}
	W = d + 2
	hZ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if hZ&64 != 0 {
		goto aw
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(b)))
	if h0 != 1 {
		goto aw
	}
	eC = 1
	m.StepsLeft = c - 1
	aT = Fn5019(m, b, eC, W, 24)
	a = m.M
	c = m.StepsLeft
	h1 = m.ExcPending
	if h1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aT)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(aT)+12)) = W
	h2 = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	*(*int32)(unsafe.Add(a, uint32(aT)+4)) = h2 & -513
	f = aT
	g = W
	h = eC
	i = cu
	goto b
at:
	m.StepsLeft = c - 1
	aS = Fn5014(m, V&-8+24)
	a = m.M
	c = m.StepsLeft
	hV = m.ExcPending
	if hV != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aS)+12)) = V
	*(*int32)(unsafe.Add(a, uint32(aS)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(aS))) = 94489280513
	ez = 1
	hW = *(*int32)(unsafe.Add(a, uint32(b)+12))
	eA = hW + ez
	if eA != 0 {
		goto cT
	}
cU:
	hX = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if hX&64 != 0 {
		goto D
	}
	hY = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = hY - 1
	goto D
cT:
	eB = 16
	base.MemoryCopy(m, aS+eB, b+eB, eA)
	goto cU
aw:
	m.StepsLeft = c - 1
	aU = Fn5014(m, W&-8+24)
	a = m.M
	c = m.StepsLeft
	h3 = m.ExcPending
	if h3 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aU)+12)) = W
	*(*int32)(unsafe.Add(a, uint32(aU)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(aU))) = 94489280513
	eD = 1
	h4 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	eE = h4 + eD
	if eE != 0 {
		goto cV
	}
cW:
	h5 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if h5&64 != 0 {
		goto E
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = h6 - 1
	goto E
cV:
	eF = 16
	base.MemoryCopy(m, aU+eF, b+eF, eE)
	goto cW
b5:
	cw = cv & 95
	goto b6
b7:
	h8 = int32(*(*uint8)(unsafe.Add(a, uint32(F&255)+uint32(_consts[13]))))
	if h8&4 != 0 {
		p = b
		q = d
		r = e
		s = k
		goto d
	}
	goto b8
ah:
	m.StepsLeft = c - 1
	aW = Fn5014(m, X&-8+24)
	a = m.M
	c = m.StepsLeft
	id = m.ExcPending
	if id != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aW)+12)) = X
	*(*int32)(unsafe.Add(a, uint32(aW)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(aW))) = 94489280513
	eH = 1
	ie = *(*int32)(unsafe.Add(a, uint32(b)+12))
	eI = ie + eH
	if eI != 0 {
		goto cX
	}
cY:
	ig = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if ig&64 != 0 {
		goto F
	}
	ih = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = ih - 1
	goto F
cX:
	eJ = 16
	base.MemoryCopy(m, aW+eJ, b+eJ, eI)
	goto cY
ag:
	m.StepsLeft = c - 1
	aY = Fn5014(m, Y&-8+24)
	a = m.M
	c = m.StepsLeft
	im = m.ExcPending
	if im != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aY)+12)) = Y
	*(*int32)(unsafe.Add(a, uint32(aY)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(aY))) = 94489280513
	eL = 1
	in = *(*int32)(unsafe.Add(a, uint32(b)+12))
	eM = in + eL
	if eM != 0 {
		goto cZ
	}
c0:
	io = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if io&64 != 0 {
		goto G
	}
	ip = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = ip - 1
	goto G
cZ:
	eN = 16
	base.MemoryCopy(m, aY+eN, b+eN, eM)
	goto c0
b2:
	eO = cz & 95
	goto b3
b4:
	cA = 70
	if uint32(e) < uint32(d) {
		l = cA
		goto c
	}
	Z = d + 2
	iq = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if iq&64 != 0 {
		goto ax
	}
	ir = *(*int32)(unsafe.Add(a, uint32(b)))
	if ir != 1 {
		goto ax
	}
	eP = 1
	m.StepsLeft = c - 1
	aZ = Fn5019(m, b, eP, Z, 24)
	a = m.M
	c = m.StepsLeft
	is = m.ExcPending
	if is != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aZ)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(aZ)+12)) = Z
	it = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	*(*int32)(unsafe.Add(a, uint32(aZ)+4)) = it & -513
	f = aZ
	g = Z
	h = eP
	i = cA
	goto b
ax:
	m.StepsLeft = c - 1
	a0 = Fn5014(m, Z&-8+24)
	a = m.M
	c = m.StepsLeft
	iu = m.ExcPending
	if iu != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(a0)+12)) = Z
	*(*int32)(unsafe.Add(a, uint32(a0)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(a0))) = 94489280513
	eQ = 1
	iv = *(*int32)(unsafe.Add(a, uint32(b)+12))
	eR = iv + eQ
	if eR != 0 {
		goto c1
	}
c2:
	iw = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if iw&64 != 0 {
		goto H
	}
	ix = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = ix - 1
	goto H
c1:
	eS = 16
	base.MemoryCopy(m, a0+eS, b+eS, eR)
	goto c2
af:
	m.StepsLeft = c - 1
	a2 = Fn5014(m, aa&-8+24)
	a = m.M
	c = m.StepsLeft
	iC = m.ExcPending
	if iC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(a2)+12)) = aa
	*(*int32)(unsafe.Add(a, uint32(a2)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(a2))) = 94489280513
	eU = 1
	iD = *(*int32)(unsafe.Add(a, uint32(b)+12))
	eV = iD + eU
	if eV != 0 {
		goto c3
	}
c4:
	iE = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if iE&64 != 0 {
		goto I
	}
	iF = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = iF - 1
	goto I
c3:
	eW = 16
	base.MemoryCopy(m, a2+eW, b+eW, eV)
	goto c4
ae:
	m.StepsLeft = c - 1
	a4 = Fn5014(m, ab&-8+24)
	a = m.M
	c = m.StepsLeft
	iK = m.ExcPending
	if iK != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(a4)+12)) = ab
	*(*int32)(unsafe.Add(a, uint32(a4)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(a4))) = 94489280513
	eY = 1
	iL = *(*int32)(unsafe.Add(a, uint32(b)+12))
	eZ = iL + eY
	if eZ != 0 {
		goto c5
	}
c6:
	iM = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if iM&64 != 0 {
		goto J
	}
	iN = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = iN - 1
	goto J
c5:
	e0 = 16
	base.MemoryCopy(m, a4+e0, b+e0, eZ)
	goto c6
b0:
	cF = 88
	if uint32(e) < uint32(d) {
		bw = cF
		goto h
	}
	ad = d + 2
	iW = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if iW&64 != 0 {
		goto ay
	}
	iX = *(*int32)(unsafe.Add(a, uint32(b)))
	if iX != 1 {
		goto ay
	}
	e8 = 1
	m.StepsLeft = c - 1
	a7 = Fn5019(m, b, e8, ad, 24)
	a = m.M
	c = m.StepsLeft
	iY = m.ExcPending
	if iY != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(a7)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(a7)+12)) = ad
	iZ = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	*(*int32)(unsafe.Add(a, uint32(a7)+4)) = iZ & -513
	v = a7
	w = ad
	x = e8
	y = cF
	goto e
b1:
	if bX == 0 {
		goto ac
	}
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(o+2))))
	if uint32(cD-97) < 26 {
		goto c7
	}
	e2 = cD
c8:
	e3 = e2 & 255
	if base.B2i32(e3 != 79)&base.B2i32(e3 != 65) != 0 {
		goto ac
	}
	cE = 88
	if uint32(e) < uint32(d) {
		l = cE
		goto c
	}
	ac = d + 2
	iO = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if iO&64 != 0 {
		goto az
	}
	iP = *(*int32)(unsafe.Add(a, uint32(b)))
	if iP != 1 {
		goto az
	}
	e4 = 1
	m.StepsLeft = c - 1
	a5 = Fn5019(m, b, e4, ac, 24)
	a = m.M
	c = m.StepsLeft
	iQ = m.ExcPending
	if iQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(a5)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(a5)+12)) = ac
	iR = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	*(*int32)(unsafe.Add(a, uint32(a5)+4)) = iR & -513
	f = a5
	g = ac
	h = e4
	i = cE
	goto b
bY:
	e1 = bX & 95
	goto bZ
c7:
	e2 = cD & 95
	goto c8
az:
	m.StepsLeft = c - 1
	a6 = Fn5014(m, ac&-8+24)
	a = m.M
	c = m.StepsLeft
	iS = m.ExcPending
	if iS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(a6)+12)) = ac
	*(*int32)(unsafe.Add(a, uint32(a6)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(a6))) = 94489280513
	e5 = 1
	iT = *(*int32)(unsafe.Add(a, uint32(b)+12))
	e6 = iT + e5
	if e6 != 0 {
		goto c9
	}
da:
	iU = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if iU&64 != 0 {
		goto K
	}
	iV = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = iV - 1
	goto K
c9:
	e7 = 16
	base.MemoryCopy(m, a6+e7, b+e7, e6)
	goto da
ay:
	m.StepsLeft = c - 1
	a8 = Fn5014(m, ad&-8+24)
	a = m.M
	c = m.StepsLeft
	i0 = m.ExcPending
	if i0 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(a8)+12)) = ad
	*(*int32)(unsafe.Add(a, uint32(a8)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(a8))) = 94489280513
	e9 = 1
	i1 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	fa = i1 + e9
	if fa != 0 {
		goto db
	}
dc:
	i2 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if i2&64 != 0 {
		goto L
	}
	i3 = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = i3 - 1
	goto L
db:
	fb = 16
	base.MemoryCopy(m, a8+fb, b+fb, fa)
	goto dc
ad:
	m.StepsLeft = c - 1
	ba = Fn5014(m, ae&-8+24)
	a = m.M
	c = m.StepsLeft
	i8 = m.ExcPending
	if i8 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(ba)+12)) = ae
	*(*int32)(unsafe.Add(a, uint32(ba)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(ba))) = 94489280513
	fd = 1
	i9 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	fe = i9 + fd
	if fe != 0 {
		goto dd
	}
de:
	ja = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if ja&64 != 0 {
		goto M
	}
	jb = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = jb - 1
	goto M
dd:
	ff = 16
	base.MemoryCopy(m, ba+ff, b+ff, fe)
	goto de
bV:
	if bb == 0 {
		goto i
	}
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(o+2))))
	if uint32(cK-97) < 26 {
		goto df
	}
	fr = cK
dg:
	if fr == 72 {
		p = b
		q = d
		r = e
		s = k
		goto d
	}
	goto i
bW:
	cJ = 48
	if uint32(e) < uint32(d) {
		bw = cJ
		goto h
	}
	ag = d + 2
	jk = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if jk&64 != 0 {
		goto aA
	}
	jl = *(*int32)(unsafe.Add(a, uint32(b)))
	if jl != 1 {
		goto aA
	}
	fn = 1
	m.StepsLeft = c - 1
	be = Fn5019(m, b, fn, ag, 24)
	a = m.M
	c = m.StepsLeft
	jm = m.ExcPending
	if jm != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(be)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(be)+12)) = ag
	jn = *(*int32)(unsafe.Add(a, uint32(be)+4))
	*(*int32)(unsafe.Add(a, uint32(be)+4)) = jn & -513
	v = be
	w = ag
	x = fn
	y = cJ
	goto e
bX:
	if bb == 0 {
		goto i
	}
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(o+2))))
	if uint32(cH-97) < 26 {
		goto dh
	}
	fh = cH
di:
	fi = fh & 255
	if base.B2i32(fi != 79)&base.B2i32(fi != 65) != 0 {
		goto i
	}
	cI = 88
	if uint32(e) < uint32(d) {
		l = cI
		goto c
	}
	af = d + 2
	jc = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if jc&64 != 0 {
		goto aB
	}
	jd = *(*int32)(unsafe.Add(a, uint32(b)))
	if jd != 1 {
		goto aB
	}
	fj = 1
	m.StepsLeft = c - 1
	bc = Fn5019(m, b, fj, af, 24)
	a = m.M
	c = m.StepsLeft
	je = m.ExcPending
	if je != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(bc)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(bc)+12)) = af
	jf = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	*(*int32)(unsafe.Add(a, uint32(bc)+4)) = jf & -513
	f = bc
	g = af
	h = fj
	i = cI
	goto b
bT:
	fg = bb & 95
	goto bU
dh:
	fh = cH & 95
	goto di
aB:
	m.StepsLeft = c - 1
	bd = Fn5014(m, af&-8+24)
	a = m.M
	c = m.StepsLeft
	jg = m.ExcPending
	if jg != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(bd)+12)) = af
	*(*int32)(unsafe.Add(a, uint32(bd)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(bd))) = 94489280513
	fk = 1
	jh = *(*int32)(unsafe.Add(a, uint32(b)+12))
	fl = jh + fk
	if fl != 0 {
		goto dj
	}
dk:
	ji = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if ji&64 != 0 {
		goto N
	}
	jj = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = jj - 1
	goto N
dj:
	fm = 16
	base.MemoryCopy(m, bd+fm, b+fm, fl)
	goto dk
aA:
	m.StepsLeft = c - 1
	bf = Fn5014(m, ag&-8+24)
	a = m.M
	c = m.StepsLeft
	jo = m.ExcPending
	if jo != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(bf)+12)) = ag
	*(*int32)(unsafe.Add(a, uint32(bf)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(bf))) = 94489280513
	fo = 1
	jp = *(*int32)(unsafe.Add(a, uint32(b)+12))
	fp = jp + fo
	if fp != 0 {
		goto dl
	}
dm:
	jq = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if jq&64 != 0 {
		goto O
	}
	jr = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = jr - 1
	goto O
dl:
	fq = 16
	base.MemoryCopy(m, bf+fq, b+fq, fp)
	goto dm
df:
	fr = cK & 95
	goto dg
ab:
	m.StepsLeft = c - 1
	bh = Fn5014(m, ah&-8+24)
	a = m.M
	c = m.StepsLeft
	jw = m.ExcPending
	if jw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(bh)+12)) = ah
	*(*int32)(unsafe.Add(a, uint32(bh)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(bh))) = 94489280513
	ft = 1
	jx = *(*int32)(unsafe.Add(a, uint32(b)+12))
	fu = jx + ft
	if fu != 0 {
		goto dn
	}
do:
	jy = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if jy&64 != 0 {
		goto P
	}
	jz = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = jz - 1
	goto P
dn:
	fv = 16
	base.MemoryCopy(m, bh+fv, b+fv, fu)
	goto do
aa:
	m.StepsLeft = c - 1
	bj = Fn5014(m, ai&-8+24)
	a = m.M
	c = m.StepsLeft
	jE = m.ExcPending
	if jE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(bj)+12)) = ai
	*(*int32)(unsafe.Add(a, uint32(bj)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(bj))) = 94489280513
	fx = 1
	jF = *(*int32)(unsafe.Add(a, uint32(b)+12))
	fy = jF + fx
	if fy != 0 {
		goto dp
	}
dq:
	jG = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if jG&64 != 0 {
		goto Q
	}
	jH = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = jH - 1
	goto Q
dp:
	fz = 16
	base.MemoryCopy(m, bj+fz, b+fz, fy)
	goto dq
bR:
	cO = cN & 95
	goto bS
Z:
	m.StepsLeft = c - 1
	bl = Fn5014(m, aj&-8+24)
	a = m.M
	c = m.StepsLeft
	jN = m.ExcPending
	if jN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(bl)+12)) = aj
	*(*int32)(unsafe.Add(a, uint32(bl)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(bl))) = 94489280513
	fB = 1
	jO = *(*int32)(unsafe.Add(a, uint32(b)+12))
	fC = jO + fB
	if fC != 0 {
		goto dr
	}
ds:
	jP = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if jP&64 != 0 {
		goto R
	}
	jQ = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = jQ - 1
	goto R
dr:
	fD = 16
	base.MemoryCopy(m, bl+fD, b+fD, fC)
	goto ds
bP:
	al = d
	u = b
	goto l
X:
	m.StepsLeft = c - 1
	ak = Fn5014(m, H&-8+24)
	a = m.M
	c = m.StepsLeft
	jV = m.ExcPending
	if jV != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(ak)+12)) = H
	*(*int32)(unsafe.Add(a, uint32(ak)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(ak))) = 94489280513
	jW = *(*int32)(unsafe.Add(a, uint32(b)+12))
	fE = jW + 1
	if fE != 0 {
		goto dt
	}
du:
	jX = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if jX&64 != 0 {
		al = H
		u = ak
		goto l
	}
	jY = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = jY - 1
	al = H
	u = ak
	goto l
dt:
	fF = 16
	base.MemoryCopy(m, ak+fF, b+fF, fE)
	goto du
bQ:
	G = u
	as = al
	at = am
	au = bZ
	av = bY
	aw = k
	goto g
Y:
	m.StepsLeft = c - 1
	an = Fn5014(m, I&-8+24)
	a = m.M
	c = m.StepsLeft
	j4 = m.ExcPending
	if j4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(an)+12)) = I
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(an))) = 94489280513
	j5 = *(*int32)(unsafe.Add(a, uint32(u)+12))
	fH = j5 + 1
	if fH != 0 {
		goto dv
	}
dw:
	j6 = int32(*(*uint8)(unsafe.Add(a, uint32(u)+4)))
	if j6&64 != 0 {
		G = an
		as = I
		at = am
		au = bZ
		av = bY
		aw = k
		goto g
	}
	j7 = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = j7 - 1
	G = an
	as = I
	at = am
	au = bZ
	av = bY
	aw = k
	goto g
dv:
	base.MemoryCopy(m, an+16, fG, fH)
	goto dw
bN:
	cR = cQ & 95
	goto bO
W:
	m.StepsLeft = c - 1
	bp = Fn5014(m, ao&-8+24)
	a = m.M
	c = m.StepsLeft
	kd = m.ExcPending
	if kd != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(bp)+12)) = ao
	*(*int32)(unsafe.Add(a, uint32(bp)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(bp))) = 94489280513
	fJ = 1
	ke = *(*int32)(unsafe.Add(a, uint32(b)+12))
	fK = ke + fJ
	if fK != 0 {
		goto dx
	}
dy:
	kf = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if kf&64 != 0 {
		goto S
	}
	kg = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = kg - 1
	goto S
dx:
	fL = 16
	base.MemoryCopy(m, bp+fL, b+fL, fK)
	goto dy
V:
	m.StepsLeft = c - 1
	br = Fn5014(m, ap&-8+24)
	a = m.M
	c = m.StepsLeft
	kl = m.ExcPending
	if kl != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(br)+12)) = ap
	*(*int32)(unsafe.Add(a, uint32(br)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(br))) = 94489280513
	fN = 1
	km = *(*int32)(unsafe.Add(a, uint32(b)+12))
	fO = km + fN
	if fO != 0 {
		goto dz
	}
dA:
	kn = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if kn&64 != 0 {
		goto T
	}
	ko = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = ko - 1
	goto T
dz:
	fP = 16
	base.MemoryCopy(m, br+fP, b+fP, fO)
	goto dA
U:
	m.StepsLeft = c - 1
	bt = Fn5014(m, aq&-8+24)
	a = m.M
	c = m.StepsLeft
	kt = m.ExcPending
	if kt != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(bt)+12)) = aq
	*(*int32)(unsafe.Add(a, uint32(bt)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(bt))) = 94489280513
	fR = 1
	ku = *(*int32)(unsafe.Add(a, uint32(b)+12))
	fS = ku + fR
	if fS != 0 {
		goto dB
	}
dC:
	kv = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if kv&64 == 0 {
		goto dD
	}
dE:
	f = bt
	g = aq
	h = fR
	i = K
	goto b
dB:
	fT = 16
	base.MemoryCopy(m, bt+fT, b+fT, fS)
	goto dC
dD:
	kw = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = kw - 1
	goto dE
aR:
	bv = b
	goto j
q:
	m.StepsLeft = c - 1
	ar = Fn5014(m, b0&-8+24)
	a = m.M
	c = m.StepsLeft
	kB = m.ExcPending
	if kB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(ar)+12)) = b0
	*(*int32)(unsafe.Add(a, uint32(ar)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(ar))) = 94489280513
	kC = *(*int32)(unsafe.Add(a, uint32(b)+12))
	fU = kC + 1
	if fU != 0 {
		goto dF
	}
dG:
	kD = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if kD&64 != 0 {
		bv = ar
		goto j
	}
	kE = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = kE - 1
	bv = ar
	goto j
dF:
	fV = 16
	base.MemoryCopy(m, ar+fV, b+fV, fU)
	goto dG
aT:
	fZ = 6
	goto aU
}
func Fn4850(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, hc, hd, c, he, cj, hf, hg, hh, v, aS, hi, ck, hj, hk, cl int32
	var hl, hm, cm, hn, ho, hp, aT, hq, hr, hs, cn, w, ht, hu, co, cp int32
	var cq, hv, cr, cs, hw, hx, hy, j, ct, hz, hA, aU, aV, hB, cu, aW int32
	var cv, ag, ah, hC, cw, hD, hE, cx, aX, cy, aY, aZ, a0, hF, hG, cz int32
	var hH, hI, cA, cB, cC, x, cD, hJ, cE, cF, cG, a1, a2, a3, a4, hK int32
	var hL, cH, cI, a5, hM, a6, a7, hN, cJ, hO, hP, a8, cK, cL, ai, hQ int32
	var hR, H, aj, cM, cN, ak, hS, hT, cO, cP, hU, hV, al, hW, g, cQ int32
	var hX, hY, hZ, h0, am, an, k, h1, h2, h3, h4, cR, h5, h6, cS, h7 int32
	var h8, cT, h9, ia, ib, ic, id, ie, ig, ih, cU, ii, ao, ij, ik, cV int32
	var il, im, in, io, ip, iq, cW, ir, a9, is, cX, it, iu, iv, iw, ix int32
	var iy, cY, iz, ap, iA, iB, cZ, iC, iD, iE, l, iF, iG, iH, iI, iJ int32
	var iK, c0, c1, iL, iM, iN, iO, iP, iQ, iR, iS, iT, c2, c3, iU, iV int32
	var iW, iX, c4, c5, iY, iZ, c6, i0, i1, i2, i3, i4, c7, i5, i6, i7 int32
	var c8, i8, c9, i9, da, I, ja, jb, jc, jd, je, jf, jg, jh, ji, db int32
	var ba, bb, jj, jk, jl, jm, jn, jo, jp, jq, dc, jr, js, dd, jt, ju int32
	var jv, de, jw, jx, jy, jz, jA, jB, jC, jD, jE, jF, df, jG, jH, jI int32
	var jJ, jK, dg, dh, jL, jM, di, jN, jO, jP, dj, jQ, jR, jS, dk, jT int32
	var jU, jV, jW, jX, dl, jY, jZ, j0, dm, j1, j2, dn, j3, j4, j5, j6 int32
	var j7, j8, j9, do, aq, ka, kb, dp, kc, kd, dq, ke, dr, ds, kf, dt int32
	var du, kg, kh, ki, dv, dw, kj, dx, kk, dy, kl, J, km, kn, dz, dA int32
	var ko, kp, dB, bc, dC, kq, kr, dD, bd, ks, kt, ku, dE, kv, kw, K int32
	var kx, ky, dF, kz, kA, kB, dG, kC, dH, dI, kD, kE, kF, dJ, kG, be int32
	var kH, kI, kJ, dK, kK, kL, kM, kN, dL, kO, kP, kQ, kR, kS, ar, as int32
	var kT, kU, kV, kW, dM, kX, kY, dN, kZ, k0, k1, k2, k3, k4, dO, k5 int32
	var dP, dQ, k6, dR, dS, k7, k8, k9, dT, dU, la, dV, lb, dW, lc, ld int32
	var dX, le, lf, lg, lh, li, lj, lk, dY, ll, dZ, d0, lm, d1, d2, ln int32
	var lo, lp, d3, d4, lq, lr, d5, ls, i, lt, at, lu, bf, lv, lw, bg int32
	var lx, bh, d6, ly, d7, lz, L, d8, d9, lA, ea, lB, eb, lC, lD, lE int32
	var ec, lF, lG, lH, lI, lJ, lK, lL, ed, lM, lN, lO, lP, lQ, ee, y int32
	var lR, lS, lT, ef, lU, lV, lW, eg, lX, lY, lZ, eh, l2, l3, l4, ei int32
	var ej, l5, ek, el, l6, l7, l8, em, bi, l9, ma, mb, bj, au, mc, md int32
	var me, mf, mg, en, mh, eo, mi, ep, mj, bk, mk, ml, mm, bl, av, mn int32
	var eq, mo, er, mp, mq, es, mr, ms, et, mt, mu, bm, eu, r, mv, mw int32
	var mx, ev, my, bn, ew, mz, mA, ex, mB, ey, mC, mD, mE, mF, mG, bo int32
	var mH, mI, mJ, mK, mL, mM, ez, mN, mO, mP, mQ, eA, mR, mS, mT, mU int32
	var mV, mW, N, mX, eB, mY, mZ, m0, m1, eC, eD, m2, m3, m4, eE, m5 int32
	var m6, m7, m8, m9, f, eF, eG, na, nb, nc, nd, aw, ne, bp, nf, ng int32
	var eH, nh, ni, O, nj, nk, eI, nl, nm, nn, eJ, eK, no, np, nq, nr int32
	var ns, nt, nu, nv, nw, nx, ny, nz, ax, nA, bq, nB, nC, br, nD, bs int32
	var eL, nE, eM, nF, P, eN, eO, nG, nH, eP, nI, eQ, nJ, nK, nL, nM int32
	var eR, nN, nO, eS, nP, nQ, eT, nR, nS, eU, eV, nT, nU, o, eW, nV int32
	var nW, bt, eX, nX, nY, nZ, eY, n0, n1, n2, eZ, n3, n4, n5, n6, z int32
	var n7, n8, n9, e0, oa, ob, oc, od, oe, of, og, oh, Q, oi, oj, ok int32
	var ol, R, bu, e1, S, s, T, om, ay, on, oo, op, oq, e2, or, os int32
	var bv, e3, bw, ot, e4, ou, ov, ow, e5, bx, p, ox, oy, oz, az, by int32
	var bz, oA, aA, e6, U, oB, bA, bB, e7, e8, A, aB, oC, oD, e9, B int32
	var oE, oF, n, oG, fa, oH, oI, oJ, oK, oL, fb, oM, oN, V, oO, fc int32
	var oP, oQ, oR, aC, W, oS, fd, oT, oU, X, Y, oV, oW, oX, fe, oY int32
	var oZ, aD, o0, o1, o2, o3, o4, aE, o5, o6, o7, o8, ff, o9, pa, C int32
	var fg, fh, fi, bC, fj, pb, pc, pd, Z, bD, fk, pe, fl, pf, pg, ph int32
	var aF, fm, fn, pi, fo, pj, fp, aG, fq, pk, pl, pm, pn, po, fr, bE int32
	var pp, fs, bF, h, ft, D, bG, t, bH, bI, bJ, bK, fu, pq, pr, ps int32
	var pt, pu, fv, pv, pw, px, py, pz, pA, pB, fw, pC, pD, fx, fy, pE int32
	var pF, fz, fA, pG, pH, pI, pJ, bL, aH, pK, pL, fB, pM, pN, pO, pP int32
	var pQ, fC, fD, pR, pS, pT, pU, pV, pW, aI, d, pX, pY, u, fE, pZ int32
	var p0, p1, p2, p3, fF, fG, p4, p5, p6, p7, fH, fI, p8, p9, qa, qb int32
	var qc, fJ, aa, fK, bM, E, fL, qd, fM, qe, fN, qf, qg, fO, qh, qi int32
	var qj, qk, bN, bO, bP, bQ, ql, bR, fP, fQ, qm, fR, bS, qn, qo, qp int32
	var qq, fS, aJ, qr, qs, qt, qu, qv, qw, q, qx, qy, fT, fU, qz, fV int32
	var ab, bT, F, bU, qA, fW, qB, fX, ac, ad, qC, qD, bV, bW, aK, qE int32
	var qF, fY, qG, qH, qI, fZ, qJ, f0, bX, bY, bZ, aL, b0, qK, f1, qL int32
	var qM, b1, qN, b2, qO, qP, qQ, f2, qR, f3, qS, qT, b3, qU, qV, f4 int32
	var qW, f5, f6, qX, f7, aM, aN, qY, qZ, b4, aO, b5, b6, q0, f8, q1 int32
	var q2, q3, f9, aP, q4, ga, q5, q6, q7, gb, q8, q9, ra, rb, gc, rc int32
	var gd, rd, re, rf, ge, gf, gg, rg, rh, b7, G, ae, b8, ri, b9, rj int32
	var gh, rk, gi, rl, gj, rm, gk, rn, ro, gl, ca, rp, rq, rr, rs, rt int32
	var gm, ru, gn, rv, gp, gq, aQ, gr, af, gs, gt, gu, gv, rw, cb, cc int32
	var aR, cd, rx, ce, ry, gw, rz, gx, rA, gy, rB, rC, rD, gz, rE, rF int32
	var rG, rH, rI, rJ, rK, gA, gB, rL, gC, rM, gD, rN, gE, rO, rP, cf int32
	var gF, rQ, rR, rS, gG, cg, rT, gH, rU, rV, rW, gI, rX, rY, ch, ci int32
	var rZ, r0, gJ, r1, gK, r2, gL, r3, gM, gN, r4, r5, r6, gO, r7, gP int32
	var r8, r9, sa, sb, sc, sd, gQ, se, sf, gR, sg, sh, gS, si, sj, sk int32
	var sl, sm, gT, sn, so, gU, gV, sp, gW, sq, gX, sr, ss, st, su, sv int32
	var gY, sw, sx, sy, gZ, sz, sA, sB, sC, sD, g0, sE, g1, sF, g2, sG int32
	var g3, sH, g4, g5, sI, g6, g7, sJ, sK, sL, g8, g9, sM, ha, sN, hb int32
	var sO, sP int32
	var sQ, sR, sS, sT, sU, sV, sW, sX, sY, sZ, s0, s1, s2, s3, s4 int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = hl, hz, hY, h7, ia, ig, ip, iu, ix, ja, jk, jm, jr, jA, jL, j4
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = kv, kK, k3, lf, lj, lC, lF, lK, lS, lV, lY, l3, mp, mC, mH, mO
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = nX, n0, n3, or, oH, pm, px, pH, p0, qc, qv, rG, rJ, rR, si, sA
	e = 0
	hc = *(*int32)(unsafe.Add(a, _consts[14]))
	hd = m.G0
	c = hd - 128
	m.G0 = c
	he = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	if he&65534 == 64 {
		goto aj
	}
	cj = 4
ak:
	hf = *(*int32)(unsafe.Add(a, uint32(l1+cj)))
	*(*int32)(unsafe.Add(a, _consts[15])) = hf
	hg = *(*int32)(unsafe.Add(a, _consts[16]))
	if hg != 0 {
		goto al
	}
	v = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	switch v - 512 {
	case 0, 1, 2, 3, 4, 38:
		goto n
	case 5:
		goto am
	case 6:
		goto an
	case 7:
		goto ao
	case 8:
		goto ap
	case 9:
		goto aq
	case 10, 11:
		goto ar
	case 12, 13:
		goto as
	case 14, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 36, 37:
		goto o
	case 15:
		goto at
	case 16:
		goto au
	case 17:
		goto av
	case 18:
		goto aw
	case 19:
		goto ax
	case 35:
		goto ay
	default:
	}
	switch v - 256 {
	case 0:
		goto n
	case 1:
		goto az
	case 2, 6, 20, 21, 22, 23, 24, 25, 26:
		goto o
	case 3, 4:
		goto aA
	case 5:
		goto aB
	case 7, 8:
		goto aC
	case 9:
		goto aD
	case 10:
		goto aE
	case 11:
		goto aF
	case 12:
		goto aG
	case 13:
		goto aH
	case 14, 15:
		goto aI
	case 16, 17:
		goto aJ
	case 18:
		goto aK
	case 19:
		goto aL
	case 27:
		goto aM
	default:
	}
	switch v + -64 {
	case 0:
		goto aN
	case 1:
		goto aO
	case 2, 4, 6, 7:
		goto o
	case 3:
		goto aP
	case 5, 8:
		goto aQ
	default:
	}
	switch v - 768 {
	case 0, 1, 2:
		goto n
	case 3:
		goto aR
	default:
	}
	switch v - 129 {
	case 0:
		goto aS
	case 1:
		goto aT
	default:
	}
	m.StepsLeft = b - 1
	sk = Fn4827(m, l0+8, l1)
	a = m.M
	b = m.StepsLeft
	sl = m.ExcPending
	if sl != 0 {
		goto a
	}
	if sk != 0 {
		goto aU
	}
	gT = 0
	m.StepsLeft = b - 1
	sn = Fn4867(m, l0, 157, gT, gT)
	a = m.M
	b = m.StepsLeft
	so = m.ExcPending
	if so != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(sn)+4)) = 1
b:
	m.G0 = c + 128
	m.StepsLeft = b - 1
	Fn4918(m, hc, l0, l1)
	a = m.M
	b = m.StepsLeft
	sP = m.ExcPending
	if sP != 0 {
		goto a
	}
	m.StepsLeft = b
	return
aj:
	cj = 20
	goto ak
al:
	m.StepsLeft = b - 1
	Fn4938(m, l0, l1, 0)
	a = m.M
	b = m.StepsLeft
	hh = m.ExcPending
	if hh == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return
B:
	gY = c + 56
	m.StepsLeft = b - 1
	Fn4850(m, gY, as)
	a = m.M
	b = m.StepsLeft
	sw = m.ExcPending
	if sw != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	sx = Fn4876(m, 43, gY, 0)
	a = m.M
	b = m.StepsLeft
	sy = m.ExcPending
	if sy != 0 {
		goto a
	}
	gZ = c + 32
	m.StepsLeft = b - 1
	Fn4850(m, gZ, ar)
	a = m.M
	b = m.StepsLeft
	sz = m.ExcPending
	if sz != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	sA = Fn4867(m, l0, 31, gZ, 0)
	a = m.M
	b = m.StepsLeft
	sB = m.ExcPending
	if sB != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	sC = Fn4874(m, 0)
	a = m.M
	b = m.StepsLeft
	sD = m.ExcPending
	if sD != 0 {
		goto a
	}
	g0 = *(*int32)(unsafe.Add(a, _consts[17]))
	sE = *(*int32)(unsafe.Add(a, uint32(g0)+68))
	g1 = sE + sx*28
	sF = int32(*(*uint8)(unsafe.Add(a, uint32(g1)+24)))
	if sF == 42 {
		goto aV
	}
	g2 = 8
aW:
	sG = *(*int32)(unsafe.Add(a, uint32(g0)+64))
	*(*int32)(unsafe.Add(a, uint32(g1+g2))) = sG
	g3 = c + 8
	m.StepsLeft = b - 1
	Fn4850(m, g3, kS)
	a = m.M
	b = m.StepsLeft
	sH = m.ExcPending
	if sH != 0 {
		goto a
	}
	g4 = 0
	m.StepsLeft = b - 1
	g5 = Fn4867(m, g4, 31, g3, g4)
	a = m.M
	b = m.StepsLeft
	sI = m.ExcPending
	if sI != 0 {
		goto a
	}
	g6 = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	*(*uint8)(unsafe.Add(a, uint32(g5)+27)) = uint8(g6)
	g7 = l0 + 8
	if g6 == 1 {
		goto aX
	}
	sL = *(*int32)(unsafe.Add(a, uint32(g7)))
	g8 = sL
aY:
	*(*int32)(unsafe.Add(a, uint32(g5)+12)) = g8
	g9 = *(*int32)(unsafe.Add(a, _consts[17]))
	sM = *(*int32)(unsafe.Add(a, uint32(g9)+68))
	ha = sM + sC*28
	sN = int32(*(*uint8)(unsafe.Add(a, uint32(ha)+24)))
	if sN == 42 {
		goto aZ
	}
	hb = 8
a0:
	sO = *(*int32)(unsafe.Add(a, uint32(g9)+64))
	*(*int32)(unsafe.Add(a, uint32(ha+hb))) = sO
	goto b
C:
	gV = *(*int32)(unsafe.Add(a, _consts[17]))
	sp = *(*int32)(unsafe.Add(a, uint32(gV)+68))
	gW = sp + gU*28
	sq = int32(*(*uint8)(unsafe.Add(a, uint32(gW)+24)))
	if sq == 42 {
		goto a1
	}
	gX = 8
a2:
	sr = *(*int32)(unsafe.Add(a, uint32(gV)+64))
	*(*int32)(unsafe.Add(a, uint32(gW+gX))) = sr
	ss = *(*int32)(unsafe.Add(a, _consts[18]))
	m.StepsLeft = b - 1
	Fn4598(m, ss)
	a = m.M
	b = m.StepsLeft
	st = m.ExcPending
	if st != 0 {
		goto a
	}
	su = *(*int32)(unsafe.Add(a, _consts[18]))
	m.StepsLeft = b - 1
	Fn5011(m, su)
	a = m.M
	b = m.StepsLeft
	sv = m.ExcPending
	if sv != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[16])) = 0
	*(*int32)(unsafe.Add(a, _consts[18])) = ls
	goto b
aQ:
	m.StepsLeft = b - 1
	si = Fn4836(m, l0, l1, 1)
	a = m.M
	b = m.StepsLeft
	sj = m.ExcPending
	if sj != 0 {
		goto a
	}
	goto b
aM:
	gQ = c + 104
	se = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Fn4850(m, gQ, se)
	a = m.M
	b = m.StepsLeft
	sf = m.ExcPending
	if sf != 0 {
		goto a
	}
	gR = 0
	m.StepsLeft = b - 1
	sg = Fn4812(m, gR, 108, gQ, gR)
	a = m.M
	b = m.StepsLeft
	sh = m.ExcPending
	if sh != 0 {
		goto a
	}
	if l0 == 0 {
		goto b
	}
	gS = 1
	*(*int32)(unsafe.Add(a, uint32(sg)+16)) = gS
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 3
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(gS)
	goto b
ay:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	qx = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Fn4850(m, c+104, qx)
	a = m.M
	b = m.StepsLeft
	qy = m.ExcPending
	if qy != 0 {
		goto a
	}
	fT = *(*int32)(unsafe.Add(a, _consts[17]))
	fU = *(*int32)(unsafe.Add(a, uint32(fT)+44))
	*(*int32)(unsafe.Add(a, uint32(fT)+44)) = fU + 1
	qz = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+80)) = uint8(qz)
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = fU
	fV = *(*int32)(unsafe.Add(a, uint32(q)+8))
	ab = q + 12
	bT = fV
	F = e
	bU = ab
a3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bT != 0 {
		goto a4
	}
	ac = fV
	ad = e
a5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qC = base.B2i32(uint32(ac) <= uint32(ad))
	if uint32(ac) <= uint32(ad) {
		f0 = ac
		goto D
	}
	qD = *(*int32)(unsafe.Add(a, uint32(ab+ad<<2)))
	bV = *(*int32)(unsafe.Add(a, uint32(qD)+8))
	if bV != 0 {
		goto a6
	}
	fZ = ac
a7:
	ac = fZ
	ad = ad + 1
	goto a5
o:
	base.Wasm_trap_unreachable()
	for {
	}
aP:
	s2 = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = s2
	s3 = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = s3
	s4 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0))) = s4
	goto b
a8:
	m.StepsLeft = b - 1
	qv = Fn4867(m, l0, 52, c+104, 0)
	a = m.M
	b = m.StepsLeft
	qw = m.ExcPending
	if qw != 0 {
		goto a
	}
	goto b
a9:
	m.StepsLeft = b - 1
	Fn4501(m, 64, 8487766, 0)
	a = m.M
	b = m.StepsLeft
	qu = m.ExcPending
	if qu != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ba:
	m.StepsLeft = b - 1
	Fn4501(m, 64, 8521015, 0)
	a = m.M
	b = m.StepsLeft
	qt = m.ExcPending
	if qt != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bb:
	m.StepsLeft = b - 1
	Fn4501(m, 64, 8631275, 0)
	a = m.M
	b = m.StepsLeft
	qs = m.ExcPending
	if qs != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bc:
	bR = c + 112
	fP = int32(*(*uint8)(unsafe.Add(a, uint32(bR)+8)))
	if fP == 10 {
		goto bd
	}
	fR = bR
	bS = fP
be:
	switch bS {
	case 0:
		fS = 8599186
		goto E
	default:
	case 2:
		goto bf
	case 3:
		goto bg
	case 8:
		goto bh
	}
	m.StepsLeft = b - 1
	qq = Fn668(m, bS)
	a = m.M
	b = m.StepsLeft
	aJ = qq
p:
	*(*int32)(unsafe.Add(a, uint32(c))) = aJ
	m.StepsLeft = b - 1
	Fn4501(m, 64, 8508965, c)
	a = m.M
	b = m.StepsLeft
	qr = m.ExcPending
	if qr != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aT:
	po = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+80)) = uint8(po)
	fr = c + 88
	bE = c + 112
	pp = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	fs = -1
	bF = e
	h = e
	ft = pp
	D = fs
	bG = l1 + 12
	t = fs
	bH = e
bi:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(bF) < uint32(ft) {
		goto bj
	}
	if h == 0 {
		goto bk
	}
	pS = int32(*(*uint8)(unsafe.Add(a, uint32(c)+80)))
	if pS != 1 {
		goto bl
	}
	pT = *(*int32)(unsafe.Add(a, _consts[17]))
	pU = *(*int32)(unsafe.Add(a, uint32(pT)+68))
	m.StepsLeft = b - 1
	pV = Fn4960(m, pU+t*28, l0, h, c+80)
	a = m.M
	b = m.StepsLeft
	pW = m.ExcPending
	if pW != 0 {
		goto a
	}
	aI = h + 1
	d = pV
bm:
	pX = *(*int32)(unsafe.Add(a, _consts[17]))
	pY = *(*int32)(unsafe.Add(a, uint32(pX)+68))
	u = pY + D*28
	switch aI - 1 {
	case 0:
		goto bn
	case 1:
		goto bo
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = aI
	qb = 56
	*(*uint8)(unsafe.Add(a, uint32(d)+24)) = uint8(qb)
	m.StepsLeft = b - 1
	Fn4885(m, l0, d)
	a = m.M
	b = m.StepsLeft
	qc = 13688868
	fJ = *(*int32)(unsafe.Add(a, _consts[17]))
	aa = *(*int32)(unsafe.Add(a, uint32(fJ)+44))
	*(*int32)(unsafe.Add(a, uint32(fJ)+44)) = aa + 1
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aa
	fK = *(*int32)(unsafe.Add(a, _consts[17]))
	bM = int32(uint32(aI<<2+15) >> 4)
bp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(bM) <= 1 {
		goto bq
	}
	qg = *(*int32)(unsafe.Add(a, uint32(fK)+44))
	fO = 1
	*(*int32)(unsafe.Add(a, uint32(fK)+44)) = qg + fO
	bM = bM - fO
	goto bp
aL:
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	o5 = Fn4832(m, l0+8, aE)
	a = m.M
	b = m.StepsLeft
	o6 = m.ExcPending
	if o6 != 0 {
		goto a
	}
	if o5 != 0 {
		goto br
	}
	o8 = int32(*(*uint16)(unsafe.Add(a, uint32(aE))))
	if o8 == 64 {
		goto bs
	}
	fq = c + 104
	m.StepsLeft = b - 1
	Fn4850(m, fq, aE)
	a = m.M
	b = m.StepsLeft
	pk = m.ExcPending
	if pk != 0 {
		goto a
	}
	pl = int32(*(*uint8)(unsafe.Add(a, uint32(c)+104)))
	if pl == 1 {
		goto bc
	}
	m.StepsLeft = b - 1
	pm = Fn4867(m, l0, 157, fq, 0)
	a = m.M
	b = m.StepsLeft
	pn = m.ExcPending
	if pn != 0 {
		goto a
	}
	goto b
am:
	m.StepsLeft = b - 1
	Fn4933(m, l0, l1, 0)
	a = m.M
	b = m.StepsLeft
	o4 = m.ExcPending
	if o4 != 0 {
		goto a
	}
	goto b
aO:
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	o0 = int32(*(*uint8)(unsafe.Add(a, uint32(aD)+4)))
	if o0&64 == 0 {
		goto bt
	}
bu:
	o2 = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+2)))
	m.StepsLeft = b - 1
	Fn4936(m, l0, aD, int32(uint32(o2&2048)>>11), 0)
	a = m.M
	b = m.StepsLeft
	o3 = m.ExcPending
	if o3 != 0 {
		goto a
	}
	goto b
az:
	m.StepsLeft = b - 1
	Fn4932(m, l0, l1, 0)
	a = m.M
	b = m.StepsLeft
	oZ = m.ExcPending
	if oZ != 0 {
		goto a
	}
	goto b
aS:
	Q = l0 + 8
	m.StepsLeft = b - 1
	oi = Fn4826(m, Q, l1)
	a = m.M
	b = m.StepsLeft
	oj = m.ExcPending
	if oj != 0 {
		goto a
	}
	if oi != 0 {
		goto bv
	}
	ol = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	R = e
	bu = l1 + 12
	e1 = ol
	S = -1
	s = 1
bw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(R) < uint32(e1) {
		goto bx
	}
	if s&1 != 0 {
		goto b
	}
	oW = *(*int32)(unsafe.Add(a, _consts[17]))
	oX = *(*int32)(unsafe.Add(a, uint32(oW)+68))
	fe = oX + S*28
	oY = *(*int32)(unsafe.Add(a, uint32(fe)+16))
	*(*int32)(unsafe.Add(a, uint32(fe)+16)) = oY | 2
	goto b
aE:
	n5 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Fn4499(m, 8192, 8755613, 0)
	a = m.M
	b = m.StepsLeft
	n6 = m.ExcPending
	if n6 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	z = Fn4990(m)
	a = m.M
	b = m.StepsLeft
	n7 = m.ExcPending
	if n7 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = 42949672960
	*(*int64)(unsafe.Add(a, uint32(z))) = 94489280513
	n8 = 0
	*(*uint8)(unsafe.Add(a, uint32(z)+26)) = uint8(n8)
	sZ = *(*int64)(unsafe.Add(a, _consts[19]))
	*(*int64)(unsafe.Add(a, uint32(z)+16)) = sZ
	n9 = int32(*(*uint16)(unsafe.Add(a, _consts[20])))
	*(*uint16)(unsafe.Add(a, uint32(z)+24)) = uint16(n9)
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = 262
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = z
	e0 = c + 104
	m.StepsLeft = b - 1
	oa = Fn579(m, e0)
	a = m.M
	b = m.StepsLeft
	ob = m.ExcPending
	if ob != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	oc = Fn592(m, 128, n5)
	a = m.M
	b = m.StepsLeft
	od = m.ExcPending
	if od != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	oe = Fn584(m, 516, oa, oc)
	a = m.M
	b = m.StepsLeft
	of = m.ExcPending
	if of != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4850(m, l0, oe)
	a = m.M
	b = m.StepsLeft
	og = m.ExcPending
	if og != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4682(m, e0)
	a = m.M
	b = m.StepsLeft
	oh = m.ExcPending
	if oh != 0 {
		goto a
	}
	goto b
aD:
	bt = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	eX = 0
	m.StepsLeft = b - 1
	nX = Fn4867(m, c+104, 57, eX, eX)
	a = m.M
	b = m.StepsLeft
	nY = m.ExcPending
	if nY != 0 {
		goto a
	}
	nZ = int32(*(*uint16)(unsafe.Add(a, uint32(bt))))
	if nZ == 256 {
		goto by
	}
	m.StepsLeft = b - 1
	Fn4850(m, l0, bt)
	a = m.M
	b = m.StepsLeft
	n2 = m.ExcPending
	if n2 != 0 {
		goto a
	}
bz:
	eZ = 0
	m.StepsLeft = b - 1
	n3 = Fn4812(m, eZ, 58, c+104, eZ)
	a = m.M
	b = m.StepsLeft
	n4 = m.ExcPending
	if n4 != 0 {
		goto a
	}
	goto b
aC:
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	eF = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	if base.B2i32(uint32(eF-512) < 4)|base.B2i32(eF == 256) == 0 {
		goto bA
	}
	aw = 0
	ne = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	if ne != 256 {
		O = aw
		goto h
	}
	bp = *(*int32)(unsafe.Add(a, uint32(f)+8))
	nf = int32(*(*uint16)(unsafe.Add(a, uint32(bp))))
	if nf != 64 {
		O = aw
		goto h
	}
	ng = int32(*(*uint8)(unsafe.Add(a, uint32(bp)+16)))
	if ng != 6 {
		O = aw
		goto h
	}
	eH = *(*int32)(unsafe.Add(a, uint32(bp)+8))
	nh = *(*int32)(unsafe.Add(a, uint32(eH)+12))
	if nh != 7 {
		O = aw
		goto h
	}
	m.StepsLeft = b - 1
	ni = Fn18572(m, eH+16, 8797371, 7)
	a = m.M
	b = m.StepsLeft
	O = base.B2i32(ni == 0)
h:
	if O != 0 {
		goto bB
	}
	nl = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	if nl == 512 {
		goto bC
	}
	eJ = 0
bD:
	if eJ != 0 {
		goto bE
	}
	nv = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	m.StepsLeft = b - 1
	nw = Fn4930(m, nv)
	a = m.M
	b = m.StepsLeft
	if nw != 0 {
		goto bF
	}
bG:
	nz = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	switch nz - 512 {
	case 0:
		goto bH
	case 1, 2:
		goto bI
	case 3:
		goto bJ
	default:
	}
	ax = 0
	nA = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	if nA != 256 {
		P = ax
		goto i
	}
	bq = *(*int32)(unsafe.Add(a, uint32(f)+8))
	nB = int32(*(*uint16)(unsafe.Add(a, uint32(bq))))
	if nB != 64 {
		P = ax
		goto i
	}
	nC = int32(*(*uint8)(unsafe.Add(a, uint32(bq)+16)))
	if nC != 6 {
		P = ax
		goto i
	}
	br = *(*int32)(unsafe.Add(a, uint32(bq)+8))
	nD = *(*int32)(unsafe.Add(a, _consts[21]))
	bs = *(*int32)(unsafe.Add(a, uint32(nD)+88))
	if br == bs {
		goto bK
	}
	eL = *(*int32)(unsafe.Add(a, uint32(br)+12))
	nE = *(*int32)(unsafe.Add(a, uint32(bs)+12))
	if eL != nE {
		P = ax
		goto i
	}
	eM = 16
	m.StepsLeft = b - 1
	nF = Fn18572(m, br+eM, bs+eM, eL)
	a = m.M
	b = m.StepsLeft
	P = base.B2i32(nF == 0)
i:
	eN = P
bL:
	if eN != 0 {
		goto bM
	}
	eQ = c + 104
	m.StepsLeft = b - 1
	nJ = Fn4852(m, eQ, f, 3)
	a = m.M
	b = m.StepsLeft
	nK = m.ExcPending
	if nK != 0 {
		goto a
	}
	if nJ == 0 {
		goto bN
	}
	m.StepsLeft = b - 1
	eR = Fn4859(m, l0, f, 3, 0)
	a = m.M
	b = m.StepsLeft
	nN = m.ExcPending
	if nN != 0 {
		goto a
	}
	nO = 114
	*(*uint8)(unsafe.Add(a, uint32(eR)+24)) = uint8(nO)
	o = eR
f:
	eW = 2
	*(*uint8)(unsafe.Add(a, uint32(o)+27)) = uint8(eW)
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(eW)
	nV = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	if nV == 264 {
		goto b
	}
	nW = *(*int32)(unsafe.Add(a, uint32(o)+16))
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = nW | 1
	goto b
aG:
	m3 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Fn4954(m)
	a = m.M
	b = m.StepsLeft
	m4 = m.ExcPending
	if m4 != 0 {
		goto a
	}
	eE = c + 104
	m.StepsLeft = b - 1
	Fn4850(m, eE, m3)
	a = m.M
	b = m.StepsLeft
	m5 = m.ExcPending
	if m5 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	m6 = Fn4867(m, l0, 73, eE, 0)
	a = m.M
	b = m.StepsLeft
	m7 = m.ExcPending
	if m7 != 0 {
		goto a
	}
	m8 = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+2)))
	*(*int32)(unsafe.Add(a, uint32(m6)+16)) = m8
	m.StepsLeft = b - 1
	Fn4955(m)
	a = m.M
	b = m.StepsLeft
	m9 = m.ExcPending
	if m9 != 0 {
		goto a
	}
	goto b
au:
	mQ = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	eA = c + 104
	mR = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Fn4850(m, eA, mR)
	a = m.M
	b = m.StepsLeft
	mS = m.ExcPending
	if mS != 0 {
		goto a
	}
	mT = int32(*(*uint8)(unsafe.Add(a, uint32(c)+104)))
	if mT == 1 {
		goto bO
	}
	m.StepsLeft = b - 1
	Fn4928(m, c+80, mQ, 896)
	a = m.M
	b = m.StepsLeft
	mW = m.ExcPending
	if mW != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	N = Fn4867(m, l0, 138, c+104, 0)
	a = m.M
	b = m.StepsLeft
	mX = m.ExcPending
	if mX != 0 {
		goto a
	}
	eB = int32(*(*uint8)(unsafe.Add(a, uint32(c)+80)))
	if eB == 1 {
		goto bP
	}
	*(*uint8)(unsafe.Add(a, uint32(N)+26)) = uint8(eB)
	m2 = *(*int32)(unsafe.Add(a, uint32(c)+88))
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = m2
	goto b
aK:
	mJ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Fn4905(m)
	a = m.M
	b = m.StepsLeft
	mK = m.ExcPending
	if mK != 0 {
		goto a
	}
	mL = *(*int32)(unsafe.Add(a, _consts[17]))
	mM = int32(*(*uint8)(unsafe.Add(a, uint32(mL)+5)))
	if mM&16 != 0 {
		goto ba
	}
	ez = c + 104
	m.StepsLeft = b - 1
	Fn4850(m, ez, mJ)
	a = m.M
	b = m.StepsLeft
	mN = m.ExcPending
	if mN != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	mO = Fn4867(m, l0, 166, ez, 0)
	a = m.M
	b = m.StepsLeft
	mP = m.ExcPending
	if mP != 0 {
		goto a
	}
	goto b
av:
	eu = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	mv = *(*int32)(unsafe.Add(a, _consts[17]))
	mw = *(*int32)(unsafe.Add(a, uint32(mv)+4))
	m.StepsLeft = b - 1
	Fn4905(m)
	a = m.M
	b = m.StepsLeft
	mx = m.ExcPending
	if mx != 0 {
		goto a
	}
	if eu != 0 {
		goto bQ
	}
	bn = 0
bR:
	if r != 0 {
		goto bS
	}
	m.StepsLeft = b - 1
	mH = Fn4867(m, l0, 160, 0, bn)
	a = m.M
	b = m.StepsLeft
	mI = m.ExcPending
	if mI != 0 {
		goto a
	}
	goto b
aF:
	es = c + 104
	mr = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Fn4850(m, es, mr)
	a = m.M
	b = m.StepsLeft
	ms = m.ExcPending
	if ms != 0 {
		goto a
	}
	et = 0
	m.StepsLeft = b - 1
	mt = Fn4812(m, et, 136, es, et)
	a = m.M
	b = m.StepsLeft
	mu = m.ExcPending
	if mu != 0 {
		goto a
	}
	bm = 1
	*(*int32)(unsafe.Add(a, uint32(mt)+16)) = bm
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 4
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bm
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(bm)
	goto b
ax:
	d5 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ls = *(*int32)(unsafe.Add(a, _consts[18]))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Fn4857(m, i)
	a = m.M
	b = m.StepsLeft
	lt = m.ExcPending
	if lt != 0 {
		goto a
	}
	at = 0
	lu = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	if lu != 256 {
		L = at
		goto j
	}
	bf = *(*int32)(unsafe.Add(a, uint32(i)+8))
	lv = int32(*(*uint16)(unsafe.Add(a, uint32(bf))))
	if lv != 64 {
		L = at
		goto j
	}
	lw = int32(*(*uint8)(unsafe.Add(a, uint32(bf)+16)))
	if lw != 6 {
		L = at
		goto j
	}
	bg = *(*int32)(unsafe.Add(a, uint32(bf)+8))
	lx = *(*int32)(unsafe.Add(a, _consts[21]))
	bh = *(*int32)(unsafe.Add(a, uint32(lx)+88))
	if bg == bh {
		goto bT
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(bg)+12))
	ly = *(*int32)(unsafe.Add(a, uint32(bh)+12))
	if d6 != ly {
		L = at
		goto j
	}
	d7 = 16
	m.StepsLeft = b - 1
	lz = Fn18572(m, bg+d7, bh+d7, d6)
	a = m.M
	b = m.StepsLeft
	L = base.B2i32(lz == 0)
j:
	d8 = L
bU:
	if d8 != 0 {
		goto a9
	}
	m.StepsLeft = b - 1
	d9 = Fn4992(m)
	a = m.M
	b = m.StepsLeft
	lA = m.ExcPending
	if lA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[18])) = d9
	ea = 0
	m.StepsLeft = b - 1
	Fn4539(m, d9, ea, 2820, ea)
	a = m.M
	b = m.StepsLeft
	lB = m.ExcPending
	if lB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[16])) = 1
	eb = c + 104
	m.StepsLeft = b - 1
	lC = Fn4865(m, eb, i, 3, 0)
	a = m.M
	b = m.StepsLeft
	lD = m.ExcPending
	if lD != 0 {
		goto a
	}
	lE = *(*int32)(unsafe.Add(a, _consts[17]))
	ec = *(*int32)(unsafe.Add(a, uint32(lE)+64))
	m.StepsLeft = b - 1
	lF = Fn4867(m, l0, 169, eb, 0)
	a = m.M
	b = m.StepsLeft
	lG = m.ExcPending
	if lG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[16])) = 0
	lH = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	if lH == 512 {
		goto bV
	}
	m.StepsLeft = b - 1
	Fn4850(m, c+56, d5)
	a = m.M
	b = m.StepsLeft
	lJ = m.ExcPending
	if lJ != 0 {
		goto a
	}
bW:
	*(*int32)(unsafe.Add(a, _consts[16])) = 2
	m.StepsLeft = b - 1
	lK = Fn4865(m, c+80, i, 1, 0)
	a = m.M
	b = m.StepsLeft
	lL = m.ExcPending
	if lL != 0 {
		goto a
	}
	ed = *(*int32)(unsafe.Add(a, _consts[17]))
	lM = *(*int32)(unsafe.Add(a, uint32(ed)+64))
	lN = *(*int32)(unsafe.Add(a, uint32(ed)+68))
	lO = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	if lO == 512 {
		goto bX
	}
	ee = 0
bY:
	if ee != 0 {
		goto bZ
	}
	y = lN + lM*28
	lR = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	switch lR - 512 {
	case 0:
		goto b0
	case 1, 2:
		goto b1
	case 3:
		goto b2
	default:
	}
bZ:
	m.StepsLeft = b - 1
	lS = Fn4867(m, c+32, 22, c+80, c+56)
	a = m.M
	b = m.StepsLeft
	lT = m.ExcPending
	if lT != 0 {
		goto a
	}
q:
	ei = 0
	m.StepsLeft = b - 1
	ej = Fn4867(m, ei, 31, c+32, ei)
	a = m.M
	b = m.StepsLeft
	l5 = m.ExcPending
	if l5 != 0 {
		goto a
	}
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	*(*uint8)(unsafe.Add(a, uint32(ej)+27)) = uint8(ek)
	el = l0 + 8
	if ek == 1 {
		goto b3
	}
	l8 = *(*int32)(unsafe.Add(a, uint32(el)))
	em = l8
b4:
	*(*int32)(unsafe.Add(a, uint32(ej)+12)) = em
	bi = *(*int32)(unsafe.Add(a, _consts[18]))
	l9 = *(*int32)(unsafe.Add(a, uint32(bi)+8))
	ma = *(*int32)(unsafe.Add(a, uint32(bi)+16))
	mb = *(*int32)(unsafe.Add(a, uint32(bi)+20))
	bj = mb
	au = ma
b5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bj == 0 {
		gU = ec
		goto C
	}
	mc = int32(*(*uint8)(unsafe.Add(a, uint32(au+8))))
	if mc == 0 {
		goto b6
	}
	md = *(*int32)(unsafe.Add(a, uint32(au)))
	me = int32(*(*uint8)(unsafe.Add(a, uint32(md))))
	switch me - 2 {
	case 0, 2:
		goto b7
	default:
	}
b6:
	bj = bj - 1
	au = au + (l9<<1&8 ^ 24)
	goto b5
aw:
	ld = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	dX = c + 104
	le = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	lf = Fn4865(m, dX, le, 3, 0)
	a = m.M
	b = m.StepsLeft
	lg = m.ExcPending
	if lg != 0 {
		goto a
	}
	lh = *(*int32)(unsafe.Add(a, _consts[17]))
	li = *(*int32)(unsafe.Add(a, uint32(lh)+64))
	m.StepsLeft = b - 1
	lj = Fn4867(m, l0, 169, dX, 0)
	a = m.M
	b = m.StepsLeft
	lk = m.ExcPending
	if lk != 0 {
		goto a
	}
	dY = c + 80
	m.StepsLeft = b - 1
	Fn4850(m, dY, ld)
	a = m.M
	b = m.StepsLeft
	ll = m.ExcPending
	if ll != 0 {
		goto a
	}
	dZ = 0
	m.StepsLeft = b - 1
	d0 = Fn4867(m, dZ, 31, dY, dZ)
	a = m.M
	b = m.StepsLeft
	lm = m.ExcPending
	if lm != 0 {
		goto a
	}
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	*(*uint8)(unsafe.Add(a, uint32(d0)+27)) = uint8(d1)
	d2 = l0 + 8
	if d1 == 1 {
		goto b8
	}
	lp = *(*int32)(unsafe.Add(a, uint32(d2)))
	d3 = lp
b9:
	*(*int32)(unsafe.Add(a, uint32(d0)+12)) = d3
	d4 = *(*int32)(unsafe.Add(a, _consts[17]))
	lq = *(*int32)(unsafe.Add(a, uint32(d4)+68))
	lr = *(*int32)(unsafe.Add(a, uint32(d4)+64))
	*(*int32)(unsafe.Add(a, uint32(lq+li*28)+8)) = lr
	goto b
aR:
	kS = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	as = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	kT = int32(*(*uint16)(unsafe.Add(a, uint32(as))))
	if kT != 771 {
		goto F
	}
	kU = int32(*(*uint16)(unsafe.Add(a, uint32(as)+2)))
	if kU == 1 {
		goto F
	}
	kV = *(*int32)(unsafe.Add(a, uint32(as)+12))
	if kV != 0 {
		goto ca
	}
	if ar == 0 {
		goto r
	}
	dM = 8777460
cb:
	m.StepsLeft = b - 1
	Fn4499(m, 64, dM, 0)
	a = m.M
	b = m.StepsLeft
	kX = m.ExcPending
	if kX != 0 {
		goto a
	}
	goto B
aB:
	kM = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Fn4850(m, c+104, kM)
	a = m.M
	b = m.StepsLeft
	kN = m.ExcPending
	if kN != 0 {
		goto a
	}
	dL = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+2)))
	if dL == 18 {
		goto a8
	}
	if dL == 1 {
		goto cc
	}
	m.StepsLeft = b - 1
	kP = Fn4867(m, l0, 51, c+104, 0)
	a = m.M
	b = m.StepsLeft
	kQ = m.ExcPending
	if kQ != 0 {
		goto a
	}
	kR = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+2)))
	*(*int32)(unsafe.Add(a, uint32(kP)+16)) = kR
	goto b
aI:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Fn4857(m, K)
	a = m.M
	b = m.StepsLeft
	kx = m.ExcPending
	if kx != 0 {
		goto a
	}
	ky = int32(*(*uint16)(unsafe.Add(a, uint32(K))))
	switch ky - 513 {
	case 0, 1:
		goto cd
	case 2:
		goto ce
	default:
	}
	m.StepsLeft = b - 1
	be = Fn4865(m, c+104, K, 2, 0)
	a = m.M
	b = m.StepsLeft
	kH = m.ExcPending
	if kH != 0 {
		goto a
	}
	if be == 0 {
		goto G
	}
	kI = int32(*(*uint8)(unsafe.Add(a, uint32(be)+24)))
	if kI != 87 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(be)+16)) = 4
G:
	kJ = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	if kJ == 270 {
		goto cf
	}
	dK = 35
cg:
	m.StepsLeft = b - 1
	kK = Fn4867(m, l0, dK, c+104, 0)
	a = m.M
	b = m.StepsLeft
	kL = m.ExcPending
	if kL != 0 {
		goto a
	}
	goto b
aJ:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Fn4857(m, J)
	a = m.M
	b = m.StepsLeft
	km = m.ExcPending
	if km != 0 {
		goto a
	}
	kn = int32(*(*uint16)(unsafe.Add(a, uint32(J))))
	switch kn - 513 {
	case 0, 1:
		goto ch
	case 2:
		goto ci
	default:
	}
	m.StepsLeft = b - 1
	bd = Fn4865(m, c+104, J, 2, 0)
	a = m.M
	b = m.StepsLeft
	ks = m.ExcPending
	if ks != 0 {
		goto a
	}
	if bd == 0 {
		goto H
	}
	kt = int32(*(*uint8)(unsafe.Add(a, uint32(bd)+24)))
	if kt != 87 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(bd)+16)) = 4
H:
	ku = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	if ku == 272 {
		goto cj
	}
	dE = 37
ck:
	m.StepsLeft = b - 1
	kv = Fn4867(m, l0, dE, c+104, 0)
	a = m.M
	b = m.StepsLeft
	kw = m.ExcPending
	if kw != 0 {
		goto a
	}
	goto b
as:
	di = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	jN = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Fn4850(m, c+104, jN)
	a = m.M
	b = m.StepsLeft
	jO = m.ExcPending
	if jO != 0 {
		goto a
	}
	jP = int32(*(*uint8)(unsafe.Add(a, uint32(c)+104)))
	if jP == 1 {
		goto cl
	}
	j7 = *(*int32)(unsafe.Add(a, _consts[17]))
	j8 = *(*int32)(unsafe.Add(a, uint32(j7)+64))
	j9 = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	if j9 == 524 {
		goto cm
	}
	do = 47
cn:
	m.StepsLeft = b - 1
	aq = Fn4812(m, 0, do, c+104, 0)
	a = m.M
	b = m.StepsLeft
	ka = m.ExcPending
	if ka != 0 {
		goto a
	}
	kb = int32(*(*uint8)(unsafe.Add(a, uint32(c)+104)))
	if kb == 2 {
		goto co
	}
	m.StepsLeft = b - 1
	Fn18812(m, l0, aq, 2)
	a = m.M
	b = m.StepsLeft
cp:
	dq = c + 80
	m.StepsLeft = b - 1
	Fn4850(m, dq, di)
	a = m.M
	b = m.StepsLeft
	ke = m.ExcPending
	if ke != 0 {
		goto a
	}
	dr = 0
	m.StepsLeft = b - 1
	ds = Fn4812(m, dr, 52, dq, dr)
	a = m.M
	b = m.StepsLeft
	kf = m.ExcPending
	if kf != 0 {
		goto a
	}
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	*(*uint8)(unsafe.Add(a, uint32(ds)+27)) = uint8(dt)
	du = l0 + 8
	if dt == 1 {
		goto cq
	}
	ki = *(*int32)(unsafe.Add(a, uint32(du)))
	dv = ki
cr:
	*(*int32)(unsafe.Add(a, uint32(ds)+12)) = dv
	dw = *(*int32)(unsafe.Add(a, _consts[17]))
	kj = *(*int32)(unsafe.Add(a, uint32(dw)+68))
	dx = kj + j8*28
	kk = int32(*(*uint8)(unsafe.Add(a, uint32(dx)+24)))
	if kk == 42 {
		goto cs
	}
	dy = 8
ct:
	kl = *(*int32)(unsafe.Add(a, uint32(dw)+64))
	*(*int32)(unsafe.Add(a, uint32(dx+dy))) = kl
	goto b
aA:
	jC = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Fn4850(m, c+104, jC)
	a = m.M
	b = m.StepsLeft
	jD = m.ExcPending
	if jD != 0 {
		goto a
	}
	jE = int32(*(*uint8)(unsafe.Add(a, uint32(c)+104)))
	if jE != 1 {
		goto I
	}
	jF = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	df = c + 112
	m.StepsLeft = b - 1
	jG = Fn4825(m, l0+8, jF, df)
	a = m.M
	b = m.StepsLeft
	jH = m.ExcPending
	if jH != 0 {
		goto a
	}
	if jG == 0 {
		goto I
	}
	jI = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(jI)
	m.StepsLeft = b - 1
	Fn4682(m, df)
	a = m.M
	b = m.StepsLeft
	jJ = m.ExcPending
	if jJ != 0 {
		goto a
	}
	goto b
aH:
	dd = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+2)))
	jt = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Fn4850(m, c+104, jt)
	a = m.M
	b = m.StepsLeft
	ju = m.ExcPending
	if ju != 0 {
		goto a
	}
	jv = int32(*(*uint8)(unsafe.Add(a, uint32(c)+104)))
	if jv != 1 {
		goto J
	}
	de = c + 112
	m.StepsLeft = b - 1
	jw = Fn4824(m, l0+8, dd, de)
	a = m.M
	b = m.StepsLeft
	jx = m.ExcPending
	if jx != 0 {
		goto a
	}
	if jw == 0 {
		goto J
	}
	jy = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(jy)
	m.StepsLeft = b - 1
	Fn4682(m, de)
	a = m.M
	b = m.StepsLeft
	jz = m.ExcPending
	if jz != 0 {
		goto a
	}
	goto b
ar:
	jc = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	jd = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Fn4850(m, c+104, jd)
	a = m.M
	b = m.StepsLeft
	je = m.ExcPending
	if je != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4850(m, c+80, jc)
	a = m.M
	b = m.StepsLeft
	jf = m.ExcPending
	if jf != 0 {
		goto a
	}
	jg = int32(*(*uint8)(unsafe.Add(a, uint32(c)+104)))
	if jg != 1 {
		goto K
	}
	jh = int32(*(*uint8)(unsafe.Add(a, uint32(c)+80)))
	if jh != 1 {
		goto K
	}
	ji = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(ji)
	db = l0 + 8
	ba = c + 88
	bb = c + 112
	jj = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	if jj == 522 {
		goto cu
	}
	m.StepsLeft = b - 1
	jm = Fn4751(m, db, ba, bb)
	a = m.M
	b = m.StepsLeft
	jn = m.ExcPending
	if jn != 0 {
		goto a
	}
cv:
	m.StepsLeft = b - 1
	Fn4682(m, bb)
	a = m.M
	b = m.StepsLeft
	jo = m.ExcPending
	if jo != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4682(m, ba)
	a = m.M
	b = m.StepsLeft
	jp = m.ExcPending
	if jp != 0 {
		goto a
	}
	goto b
aq:
	l = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+2)))
	iF = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	iG = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Fn4850(m, c+104, iG)
	a = m.M
	b = m.StepsLeft
	iH = m.ExcPending
	if iH != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4850(m, c+80, iF)
	a = m.M
	b = m.StepsLeft
	iI = m.ExcPending
	if iI != 0 {
		goto a
	}
	iJ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+104)))
	if iJ != 1 {
		goto s
	}
	iK = int32(*(*uint8)(unsafe.Add(a, uint32(c)+80)))
	if iK != 1 {
		goto s
	}
	c0 = c + 112
	c1 = c + 88
	m.StepsLeft = b - 1
	iL = Fn4823(m, l0+8, l, c0, c1)
	a = m.M
	b = m.StepsLeft
	iM = m.ExcPending
	if iM != 0 {
		goto a
	}
	if iL == 0 {
		goto s
	}
	iN = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(iN)
	m.StepsLeft = b - 1
	Fn4682(m, c0)
	a = m.M
	b = m.StepsLeft
	iO = m.ExcPending
	if iO != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4682(m, c1)
	a = m.M
	b = m.StepsLeft
	iP = m.ExcPending
	if iP != 0 {
		goto a
	}
	goto b
ap:
	am = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+2)))
	an = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Fn4857(m, k)
	a = m.M
	b = m.StepsLeft
	h1 = m.ExcPending
	if h1 != 0 {
		goto a
	}
	h2 = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if h2 == 512 {
		goto cw
	}
	cR = 0
cx:
	if cR != 0 {
		goto cy
	}
	h5 = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	switch h5 - 512 {
	case 0:
		goto cz
	case 1, 2:
		goto cA
	case 3:
		goto cB
	default:
	}
cy:
	h6 = *(*int32)(unsafe.Add(a, _consts[22]))
	cS = c + 104
	m.StepsLeft = b - 1
	h7 = Fn4919(m, cS, k, 2, 0)
	a = m.M
	b = m.StepsLeft
	h8 = m.ExcPending
	if h8 != 0 {
		goto a
	}
	cT = c + 80
	m.StepsLeft = b - 1
	Fn4850(m, cT, an)
	a = m.M
	b = m.StepsLeft
	h9 = m.ExcPending
	if h9 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ia = Fn4920(m, h6)
	a = m.M
	b = m.StepsLeft
	ib = m.ExcPending
	if ib != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ic = Fn4867(m, l0, 26, cS, cT)
	a = m.M
	b = m.StepsLeft
	id = m.ExcPending
	if id != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(ic)+16)) = am
	goto b
at:
	hp = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aT = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	hq = int32(*(*uint16)(unsafe.Add(a, uint32(aT))))
	if hq == 71 {
		goto cC
	}
	m.StepsLeft = b - 1
	Fn4928(m, c+104, aT, 512)
	a = m.M
	b = m.StepsLeft
	hs = m.ExcPending
	if hs != 0 {
		goto a
	}
cD:
	cn = 0
	m.StepsLeft = b - 1
	w = Fn4867(m, l0, 68, cn, cn)
	a = m.M
	b = m.StepsLeft
	ht = m.ExcPending
	if ht != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4937(m, w, c+104)
	a = m.M
	b = m.StepsLeft
	hu = m.ExcPending
	if hu != 0 {
		goto a
	}
	co = int32(*(*uint8)(unsafe.Add(a, uint32(w)+25)))
	if co == 1 {
		goto cE
	}
	cr = co
cF:
	switch cr & 255 {
	case 0:
		goto cG
	case 1:
		goto cH
	default:
		g = e
	}
c:
	cQ = c + 80
	hX = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.StepsLeft = b - 1
	hY = Fn4944(m, cQ, hp, g, hX, 0)
	a = m.M
	b = m.StepsLeft
	hZ = m.ExcPending
	if hZ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4879(m, cQ)
	a = m.M
	b = m.StepsLeft
	h0 = m.ExcPending
	if h0 != 0 {
		goto a
	}
	goto b
ao:
	m.StepsLeft = b - 1
	Fn4886(m, l0, l1, 0)
	a = m.M
	b = m.StepsLeft
	ho = m.ExcPending
	if ho != 0 {
		goto a
	}
	goto b
an:
	cm = 0
	m.StepsLeft = b - 1
	Fn4887(m, l0, l1, cm, cm)
	a = m.M
	b = m.StepsLeft
	hn = m.ExcPending
	if hn != 0 {
		goto a
	}
	goto b
n:
	cl = 0
	m.StepsLeft = b - 1
	hl = Fn4865(m, l0, l1, cl, cl)
	a = m.M
	b = m.StepsLeft
	hm = m.ExcPending
	if hm != 0 {
		goto a
	}
	goto b
aN:
	aS = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	hi = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ck = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = ck
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = hi
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aS
	if ck&65280 != 0 {
		goto cI
	}
cJ:
	hk = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(hk)
	goto b
cI:
	hj = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = hj + 1
	goto cJ
cC:
	m.StepsLeft = b - 1
	Fn4838(m, c+104, aT, 0)
	a = m.M
	b = m.StepsLeft
	hr = m.ExcPending
	if hr != 0 {
		goto a
	}
	goto cD
L:
	hQ = *(*int32)(unsafe.Add(a, uint32(ai)+240))
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)+64))
	if hR != 2746 {
		g = e
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(ai)+188))
	if H == 0 {
		g = e
		goto c
	}
	aj = 1
	cM = *(*int32)(unsafe.Add(a, uint32(H)+4))
	if cM&aj != 0 {
		al = aj
		goto t
	}
	cN = *(*int32)(unsafe.Add(a, uint32(H)+12))
	ak = *(*int32)(unsafe.Add(a, _consts[23]))
	if cN == ak {
		al = aj
		goto t
	}
	if cM&4 != 0 {
		goto u
	}
	hS = int32(*(*uint8)(unsafe.Add(a, uint32(cN)+16)))
	if hS&8 == 0 {
		goto u
	}
	if ak != 0 {
		goto cK
	}
cL:
	cO = *(*int32)(unsafe.Add(a, uint32(H)+16))
	if cO != 0 {
		goto cM
	}
	cP = H
cN:
	hU = *(*int32)(unsafe.Add(a, uint32(cP)+12))
	m.StepsLeft = b - 1
	hV = Fn4455(m, hU, ak)
	a = m.M
	b = m.StepsLeft
	if hV != 0 {
		al = aj
		goto t
	}
u:
	al = 0
t:
	if al == 0 {
		g = e
		goto c
	}
	hW = *(*int32)(unsafe.Add(a, uint32(ai)+188))
	g = hW
	goto c
M:
	cL = *(*int32)(unsafe.Add(a, _consts[23]))
	if cL == 0 {
		g = e
		goto c
	}
	ai = cL
	goto L
cG:
	hM = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if hM&15 != 1 {
		g = e
		goto c
	}
	a6 = 0
	a7 = *(*int32)(unsafe.Add(a, _consts[17]))
	if a7 == a6 {
		a8 = a6
		goto N
	}
	hN = int32(*(*uint8)(unsafe.Add(a, uint32(a7)+6)))
	if hN&64 != 0 {
		a8 = a6
		goto N
	}
	cJ = *(*int32)(unsafe.Add(a, _consts[23]))
	if cJ == 0 {
		goto cO
	}
	hP = int32(*(*uint8)(unsafe.Add(a, uint32(cJ)+16)))
	a8 = base.B2i32(hP&2 == 0)
N:
	cK = a8
cP:
	if cK == 0 {
		g = e
		goto c
	}
	goto M
cH:
	cs = *(*int32)(unsafe.Add(a, _consts[24]))
	hw = *(*int32)(unsafe.Add(a, _consts[17]))
	hx = *(*int32)(unsafe.Add(a, uint32(hw)+124))
	hy = *(*int32)(unsafe.Add(a, uint32(w)+4))
	j = *(*int32)(unsafe.Add(a, uint32(hx+hy<<4)+16))
	ct = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if ct == 0 {
		goto cQ
	}
	aU = ct
cR:
	aV = *(*int32)(unsafe.Add(a, uint32(cs)+16))
	hB = *(*int32)(unsafe.Add(a, uint32(cs)+12))
	cu = *(*int32)(unsafe.Add(a, uint32(aV+(hB|aU)<<2)))
	if cu == -1 {
		goto O
	}
	aW = cu + aV
	cv = *(*int32)(unsafe.Add(a, uint32(aW)+20))
	if cv == j {
		aY = aW
		goto P
	}
	ag = aW
	ah = cv
cS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hC = *(*int32)(unsafe.Add(a, uint32(ag)+16))
	if base.B2i32(ah == 0)|base.B2i32(hC != aU) != 0 {
		goto Q
	}
	cw = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	hD = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if cw != hD {
		goto Q
	}
	m.StepsLeft = b - 1
	hE = Fn18572(m, ah+16, j+16, cw)
	a = m.M
	b = m.StepsLeft
	if hE == 0 {
		aY = ag
		goto P
	}
Q:
	cx = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	if cx == -1 {
		goto O
	}
	aX = cx + aV
	cy = *(*int32)(unsafe.Add(a, uint32(aX)+20))
	if cy != j {
		ag = aX
		ah = cy
		goto cS
	}
	aY = aX
P:
	aZ = aY
cT:
	if aZ != 0 {
		goto cU
	}
	cC = *(*int32)(unsafe.Add(a, _consts[23]))
	if cC == 0 {
		g = e
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(j)+12))
	cD = *(*int32)(unsafe.Add(a, uint32(cC)+4))
	hJ = *(*int32)(unsafe.Add(a, uint32(cD)+12))
	if x != hJ {
		g = e
		goto c
	}
	cE = 16
	cF = cD + cE
	cG = j + cE
	if cF == cG {
		goto cV
	}
	a1 = cF
	a2 = cG
	a3 = x
cW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if a3 == 0 {
		goto cX
	}
	a4 = 1
	hK = int32(*(*uint8)(unsafe.Add(a, uint32(a2))))
	hL = int32(*(*uint8)(unsafe.Add(a, uint32(a1))))
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(hL)+uint32(_consts[2]))))
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(hK)+uint32(_consts[2]))))
	if cH == cI {
		a1 = a1 + a4
		a2 = a2 + a4
		a3 = a3 - a4
		goto cW
	}
	a5 = cH - cI
R:
	if a5 == 0 {
		goto M
	}
	g = e
	goto c
cE:
	cp = *(*int32)(unsafe.Add(a, _consts[17]))
	cq = *(*int32)(unsafe.Add(a, uint32(cp)+56))
	*(*int32)(unsafe.Add(a, uint32(cp)+56)) = cq + 4
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = cq
	hv = int32(*(*uint8)(unsafe.Add(a, uint32(w)+25)))
	cr = hv
	goto cF
cQ:
	m.StepsLeft = b - 1
	hz = Fn4520(m, j)
	a = m.M
	b = m.StepsLeft
	hA = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aU = hA
	goto cR
O:
	aZ = 0
	goto cT
cU:
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	hF = *(*int32)(unsafe.Add(a, _consts[17]))
	hG = *(*int32)(unsafe.Add(a, uint32(hF)+104))
	cz = *(*int32)(unsafe.Add(a, _consts[25]))
	hH = int32(*(*uint8)(unsafe.Add(a, uint32(a0))))
	if hH == 1 {
		goto cY
	}
	if cz&8192 != 0 {
		goto cZ
	}
	cA = 0
c0:
	cB = cA
c1:
	if cB == 0 {
		ai = a0
		goto L
	}
	g = e
	goto c
cY:
	cB = int32(uint32(cz&16) >> 4)
	goto c1
cZ:
	hI = *(*int32)(unsafe.Add(a, uint32(a0)+320))
	cA = base.B2i32(hI != hG)
	goto c0
cV:
	a5 = 0
	goto R
cX:
	a5 = base.B2i32(uint32(x) < uint32(x)) - base.B2i32(uint32(x) < uint32(x))
	goto R
cO:
	hO = *(*int32)(unsafe.Add(a, uint32(a7)+8))
	cK = base.B2i32(hO != 0)
	goto cP
cK:
	hT = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+16)))
	if hT&8 == 0 {
		goto u
	}
	goto cL
cM:
	cP = cO
	goto cN
cA:
	iw = *(*int32)(unsafe.Add(a, _consts[22]))
	m.StepsLeft = b - 1
	ix = Fn4923(m, l0, k, 2)
	a = m.M
	b = m.StepsLeft
	iy = m.ExcPending
	if iy != 0 {
		goto a
	}
	cY = c + 80
	m.StepsLeft = b - 1
	Fn4850(m, cY, an)
	a = m.M
	b = m.StepsLeft
	iz = m.ExcPending
	if iz != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ap = Fn4920(m, iw)
	a = m.M
	b = m.StepsLeft
	iA = m.ExcPending
	if iA != 0 {
		goto a
	}
	iB = 28
	*(*uint8)(unsafe.Add(a, uint32(ap)+24)) = uint8(iB)
	cZ = 2
	*(*uint8)(unsafe.Add(a, uint32(ap)+27)) = uint8(cZ)
	iC = *(*int32)(unsafe.Add(a, uint32(ap)+16))
	*(*int32)(unsafe.Add(a, uint32(ap)+16)) = am
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(cZ)
	m.StepsLeft = b - 1
	iD = Fn4890(m, cY)
	a = m.M
	b = m.StepsLeft
	iE = m.ExcPending
	if iE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(iD)+16)) = iC
	goto b
cz:
	io = *(*int32)(unsafe.Add(a, _consts[22]))
	m.StepsLeft = b - 1
	ip = Fn4921(m, l0, k, 2, 0)
	a = m.M
	b = m.StepsLeft
	iq = m.ExcPending
	if iq != 0 {
		goto a
	}
	cW = c + 80
	m.StepsLeft = b - 1
	Fn4922(m, cW, an, k)
	a = m.M
	b = m.StepsLeft
	ir = m.ExcPending
	if ir != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	a9 = Fn4920(m, io)
	a = m.M
	b = m.StepsLeft
	is = m.ExcPending
	if is != 0 {
		goto a
	}
	cX = 2
	*(*uint8)(unsafe.Add(a, uint32(a9)+27)) = uint8(cX)
	*(*int32)(unsafe.Add(a, uint32(a9)+16)) = am
	it = 27
	*(*uint8)(unsafe.Add(a, uint32(a9)+24)) = uint8(it)
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(cX)
	m.StepsLeft = b - 1
	iu = Fn4890(m, cW)
	a = m.M
	b = m.StepsLeft
	iv = m.ExcPending
	if iv != 0 {
		goto a
	}
	goto b
cB:
	ie = *(*int32)(unsafe.Add(a, _consts[22]))
	m.StepsLeft = b - 1
	ig = Fn4919(m, l0, k, 2, 0)
	a = m.M
	b = m.StepsLeft
	ih = m.ExcPending
	if ih != 0 {
		goto a
	}
	cU = c + 80
	m.StepsLeft = b - 1
	Fn4850(m, cU, an)
	a = m.M
	b = m.StepsLeft
	ii = m.ExcPending
	if ii != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ao = Fn4920(m, ie)
	a = m.M
	b = m.StepsLeft
	ij = m.ExcPending
	if ij != 0 {
		goto a
	}
	ik = 29
	*(*uint8)(unsafe.Add(a, uint32(ao)+24)) = uint8(ik)
	cV = 2
	*(*uint8)(unsafe.Add(a, uint32(ao)+27)) = uint8(cV)
	il = *(*int32)(unsafe.Add(a, uint32(ao)+16))
	*(*int32)(unsafe.Add(a, uint32(ao)+16)) = am
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(cV)
	m.StepsLeft = b - 1
	im = Fn4890(m, cU)
	a = m.M
	b = m.StepsLeft
	in = m.ExcPending
	if in != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(im)+16)) = il
	goto b
cw:
	h3 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	m.StepsLeft = b - 1
	h4 = Fn4924(m, h3)
	a = m.M
	b = m.StepsLeft
	cR = h4
	goto cx
s:
	if l&65534 == 16 {
		goto c2
	}
	if l != 8 {
		I = l
		goto k
	}
	iY = int32(*(*uint8)(unsafe.Add(a, uint32(c)+104)))
	if iY != 1 {
		goto v
	}
	iZ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+120)))
	switch iZ - 6 {
	case 0:
		goto v
	case 1:
		goto c3
	default:
	}
	m.StepsLeft = b - 1
	Fn4700(m, c+112)
	a = m.M
	b = m.StepsLeft
	i2 = m.ExcPending
	if i2 != 0 {
		goto a
	}
v:
	i3 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+80)))
	if i3 != 1 {
		goto w
	}
	i4 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+96)))
	switch i4 - 6 {
	case 0:
		goto w
	case 1:
		goto c4
	default:
	}
	m.StepsLeft = b - 1
	Fn4700(m, c+88)
	a = m.M
	b = m.StepsLeft
	i7 = m.ExcPending
	if i7 != 0 {
		goto a
	}
w:
	c8 = 8
	i8 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+80)))
	if i8 == 1 {
		goto c5
	}
	c9 = c8
c6:
	i9 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+104)))
	if i9 != 1 {
		goto c7
	}
	da = c9
c8:
	I = da
k:
	m.StepsLeft = b - 1
	ja = Fn4867(m, l0, I&255, c+104, c+80)
	a = m.M
	b = m.StepsLeft
	jb = m.ExcPending
	if jb != 0 {
		goto a
	}
	goto b
c2:
	iQ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+104)))
	if iQ == 1 {
		goto c9
	}
	iU = int32(*(*uint8)(unsafe.Add(a, uint32(c)+80)))
	if iU != 1 {
		I = l
		goto k
	}
	iV = int32(*(*uint8)(unsafe.Add(a, uint32(c)+96)))
	if uint32((iV-4)&255) < 253 {
		I = l
		goto k
	}
	m.StepsLeft = b - 1
	iW = Fn4867(m, l0, 123, c+104, 0)
	a = m.M
	b = m.StepsLeft
	iX = m.ExcPending
	if iX != 0 {
		goto a
	}
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+96)))
	if l == 16 {
		goto da
	}
	c5 = int32(int64(int32(-1)<<(uint(c4)%32)) + int64(int32(1022)))
db:
	*(*int32)(unsafe.Add(a, uint32(iW)+16)) = c5
	goto b
c9:
	iR = int32(*(*uint8)(unsafe.Add(a, uint32(c)+120)))
	if uint32((iR-4)&255) < 253 {
		I = l
		goto k
	}
	m.StepsLeft = b - 1
	iS = Fn4867(m, l0, 123, c+80, 0)
	a = m.M
	b = m.StepsLeft
	iT = m.ExcPending
	if iT != 0 {
		goto a
	}
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+120)))
	if l == 16 {
		goto dc
	}
	c3 = int32(int64(int32(-1)<<(uint(c2)%32)) + int64(int32(1022)))
dd:
	*(*int32)(unsafe.Add(a, uint32(iS)+16)) = c3
	goto b
dc:
	c3 = int32(1) << (uint(c2) % 32)
	goto dd
da:
	c5 = int32(1) << (uint(c4) % 32)
	goto db
c3:
	c6 = c + 104
	m.StepsLeft = b - 1
	i0 = Fn4867(m, c6, 51, c6, 0)
	a = m.M
	b = m.StepsLeft
	i1 = m.ExcPending
	if i1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i0)+16)) = 6
	goto v
c4:
	c7 = c + 80
	m.StepsLeft = b - 1
	i5 = Fn4867(m, c7, 51, c7, 0)
	a = m.M
	b = m.StepsLeft
	i6 = m.ExcPending
	if i6 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i5)+16)) = 6
	goto w
c5:
	c9 = 53
	goto c6
c7:
	da = c8
	goto c8
K:
	jq = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	if jq == 522 {
		goto de
	}
	dc = 21
df:
	m.StepsLeft = b - 1
	jr = Fn4867(m, l0, dc, c+80, c+104)
	a = m.M
	b = m.StepsLeft
	js = m.ExcPending
	if js != 0 {
		goto a
	}
	goto b
cu:
	m.StepsLeft = b - 1
	jk = Fn4750(m, db, ba, bb)
	a = m.M
	b = m.StepsLeft
	jl = m.ExcPending
	if jl != 0 {
		goto a
	}
	goto cv
de:
	dc = 20
	goto df
J:
	m.StepsLeft = b - 1
	jA = Fn4867(m, l0, dd&255, c+104, 0)
	a = m.M
	b = m.StepsLeft
	jB = m.ExcPending
	if jB != 0 {
		goto a
	}
	goto b
I:
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = 4
	jK = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	dg = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+80)) = uint8(dg)
	if jK == 259 {
		goto dg
	}
	dh = -1
dh:
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = dh
	m.StepsLeft = b - 1
	jL = Fn4867(m, l0, 3, c+104, c+80)
	a = m.M
	b = m.StepsLeft
	jM = m.ExcPending
	if jM != 0 {
		goto a
	}
	goto b
dg:
	dh = dg
	goto dh
cl:
	dj = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	if dj == 524 {
		goto di
	}
	dk = dj
dj:
	if dk&65535 != 525 {
		goto S
	}
	m.StepsLeft = b - 1
	jT = Fn4721(m, c+112)
	a = m.M
	b = m.StepsLeft
	jU = m.ExcPending
	if jU != 0 {
		goto a
	}
	if jT == 0 {
		goto S
	}
dk:
	jV = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(jV)
	m.StepsLeft = b - 1
	jW = Fn4721(m, c+112)
	a = m.M
	b = m.StepsLeft
	jX = m.ExcPending
	if jX != 0 {
		goto a
	}
	if jW != 0 {
		goto dl
	}
	dl = 2
dm:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = dl
T:
	m.StepsLeft = b - 1
	Fn4682(m, c+112)
	a = m.M
	b = m.StepsLeft
	j6 = m.ExcPending
	if j6 != 0 {
		goto a
	}
	goto b
S:
	m.StepsLeft = b - 1
	Fn4850(m, c+80, di)
	a = m.M
	b = m.StepsLeft
	jY = m.ExcPending
	if jY != 0 {
		goto a
	}
	jZ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+80)))
	if jZ == 1 {
		goto dn
	}
	m.StepsLeft = b - 1
	j4 = Fn4867(m, l0, 52, c+80, 0)
	a = m.M
	b = m.StepsLeft
	j5 = m.ExcPending
	if j5 != 0 {
		goto a
	}
	goto T
di:
	m.StepsLeft = b - 1
	jQ = Fn4721(m, c+112)
	a = m.M
	b = m.StepsLeft
	jR = m.ExcPending
	if jR != 0 {
		goto a
	}
	if jQ == 0 {
		goto dk
	}
	jS = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	dk = jS
	goto dj
dl:
	dl = 3
	goto dm
dn:
	j0 = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(j0)
	dm = c + 88
	m.StepsLeft = b - 1
	j1 = Fn4721(m, dm)
	a = m.M
	b = m.StepsLeft
	j2 = m.ExcPending
	if j2 != 0 {
		goto a
	}
	if j1 != 0 {
		goto do
	}
	dn = 2
dp:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = dn
	m.StepsLeft = b - 1
	Fn4682(m, dm)
	a = m.M
	b = m.StepsLeft
	j3 = m.ExcPending
	if j3 != 0 {
		goto a
	}
	goto T
do:
	dn = 3
	goto dp
cm:
	do = 46
	goto cn
co:
	dp = 2
	*(*uint8)(unsafe.Add(a, uint32(aq)+27)) = uint8(dp)
	kc = *(*int32)(unsafe.Add(a, uint32(c)+112))
	*(*int32)(unsafe.Add(a, uint32(aq)+12)) = kc
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(dp)
	kd = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = kd
	goto cp
cq:
	m.StepsLeft = b - 1
	kg = Fn4814(m, du)
	a = m.M
	b = m.StepsLeft
	kh = m.ExcPending
	if kh != 0 {
		goto a
	}
	dv = kg
	goto cr
cs:
	dy = 4
	goto ct
ci:
	bc = 0
	m.StepsLeft = b - 1
	dC = Fn4862(m, bc, J, 2, bc, bc)
	a = m.M
	b = m.StepsLeft
	kq = m.ExcPending
	if kq != 0 {
		goto a
	}
	kr = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	if kr == 272 {
		goto dq
	}
	dD = 41
dr:
	*(*uint8)(unsafe.Add(a, uint32(dC)+24)) = uint8(dD)
	m.StepsLeft = b - 1
	Fn18812(m, l0, dC, 2)
	a = m.M
	b = m.StepsLeft
	goto b
ch:
	dz = 0
	m.StepsLeft = b - 1
	dA = Fn4861(m, dz, J, 2, dz)
	a = m.M
	b = m.StepsLeft
	ko = m.ExcPending
	if ko != 0 {
		goto a
	}
	kp = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	if kp == 272 {
		goto ds
	}
	dB = -121
dt:
	*(*uint8)(unsafe.Add(a, uint32(dA)+24)) = uint8(dB)
	m.StepsLeft = b - 1
	Fn18812(m, l0, dA, 2)
	a = m.M
	b = m.StepsLeft
	goto b
ds:
	dB = -122
	goto dt
dq:
	dD = 40
	goto dr
cj:
	dE = 36
	goto ck
ce:
	dH = 0
	m.StepsLeft = b - 1
	dI = Fn4862(m, l0, K, 2, dH, dH)
	a = m.M
	b = m.StepsLeft
	kD = m.ExcPending
	if kD != 0 {
		goto a
	}
	kE = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	kF = 2
	*(*uint8)(unsafe.Add(a, uint32(dI)+27)) = uint8(kF)
	if kE == 270 {
		goto du
	}
	dJ = 39
dv:
	*(*uint8)(unsafe.Add(a, uint32(dI)+24)) = uint8(dJ)
	kG = 2
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(kG)
	goto b
cd:
	m.StepsLeft = b - 1
	dF = Fn4861(m, l0, K, 2, 0)
	a = m.M
	b = m.StepsLeft
	kz = m.ExcPending
	if kz != 0 {
		goto a
	}
	kA = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	kB = 2
	*(*uint8)(unsafe.Add(a, uint32(dF)+27)) = uint8(kB)
	if kA == 270 {
		goto dw
	}
	dG = -123
dx:
	*(*uint8)(unsafe.Add(a, uint32(dF)+24)) = uint8(dG)
	kC = 2
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(kC)
	goto b
dw:
	dG = -124
	goto dx
du:
	dJ = 38
	goto dv
cf:
	dK = 34
	goto cg
cc:
	m.StepsLeft = b - 1
	Fn4499(m, 64, 8725434, 0)
	a = m.M
	b = m.StepsLeft
	kO = m.ExcPending
	if kO != 0 {
		goto a
	}
	goto b
r:
	kY = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	dN = c + 104
	kZ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Fn4850(m, dN, kZ)
	a = m.M
	b = m.StepsLeft
	k0 = m.ExcPending
	if k0 != 0 {
		goto a
	}
	k1 = *(*int32)(unsafe.Add(a, _consts[17]))
	k2 = *(*int32)(unsafe.Add(a, uint32(k1)+64))
	m.StepsLeft = b - 1
	k3 = Fn4867(m, l0, 152, dN, 0)
	a = m.M
	b = m.StepsLeft
	k4 = m.ExcPending
	if k4 != 0 {
		goto a
	}
	dO = c + 80
	m.StepsLeft = b - 1
	Fn4850(m, dO, kY)
	a = m.M
	b = m.StepsLeft
	k5 = m.ExcPending
	if k5 != 0 {
		goto a
	}
	dP = 0
	m.StepsLeft = b - 1
	dQ = Fn4867(m, dP, 31, dO, dP)
	a = m.M
	b = m.StepsLeft
	k6 = m.ExcPending
	if k6 != 0 {
		goto a
	}
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	*(*uint8)(unsafe.Add(a, uint32(dQ)+27)) = uint8(dR)
	dS = l0 + 8
	if dR == 1 {
		goto dy
	}
	k9 = *(*int32)(unsafe.Add(a, uint32(dS)))
	dT = k9
dz:
	*(*int32)(unsafe.Add(a, uint32(dQ)+12)) = dT
	dU = *(*int32)(unsafe.Add(a, _consts[17]))
	la = *(*int32)(unsafe.Add(a, uint32(dU)+68))
	dV = la + k2*28
	lb = int32(*(*uint8)(unsafe.Add(a, uint32(dV)+24)))
	if lb == 42 {
		goto dA
	}
	dW = 8
dB:
	lc = *(*int32)(unsafe.Add(a, uint32(dU)+64))
	*(*int32)(unsafe.Add(a, uint32(dV+dW))) = lc
	goto b
F:
	if ar != 0 {
		goto B
	}
	goto r
ca:
	if ar != 0 {
		dM = 8777245
		goto cb
	}
	m.StepsLeft = b - 1
	Fn4499(m, 64, 8777357, 0)
	a = m.M
	b = m.StepsLeft
	kW = m.ExcPending
	if kW != 0 {
		goto a
	}
	goto r
dy:
	m.StepsLeft = b - 1
	k7 = Fn4814(m, dS)
	a = m.M
	b = m.StepsLeft
	k8 = m.ExcPending
	if k8 != 0 {
		goto a
	}
	dT = k7
	goto dz
dA:
	dW = 4
	goto dB
b8:
	m.StepsLeft = b - 1
	ln = Fn4814(m, d2)
	a = m.M
	b = m.StepsLeft
	lo = m.ExcPending
	if lo != 0 {
		goto a
	}
	d3 = ln
	goto b9
bT:
	d8 = 1
	goto bU
bV:
	m.StepsLeft = b - 1
	Fn4922(m, c+56, d5, i)
	a = m.M
	b = m.StepsLeft
	lI = m.ExcPending
	if lI != 0 {
		goto a
	}
	goto bW
b1:
	eh = 2
	*(*uint8)(unsafe.Add(a, uint32(y-1))) = uint8(eh)
	l2 = 24
	*(*uint8)(unsafe.Add(a, uint32(y-4))) = uint8(l2)
	*(*uint8)(unsafe.Add(a, uint32(c)+80)) = uint8(eh)
	m.StepsLeft = b - 1
	l3 = Fn4890(m, c+56)
	a = m.M
	b = m.StepsLeft
	l4 = m.ExcPending
	if l4 != 0 {
		goto a
	}
	sW = *(*int64)(unsafe.Add(a, uint32(c)+96))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = sW
	sX = *(*int64)(unsafe.Add(a, uint32(c)+88))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = sX
	sY = *(*int64)(unsafe.Add(a, uint32(c)+80))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = sY
	goto q
b0:
	eg = 2
	*(*uint8)(unsafe.Add(a, uint32(y-1))) = uint8(eg)
	lX = 23
	*(*uint8)(unsafe.Add(a, uint32(y-4))) = uint8(lX)
	*(*uint8)(unsafe.Add(a, uint32(c)+80)) = uint8(eg)
	m.StepsLeft = b - 1
	lY = Fn4890(m, c+56)
	a = m.M
	b = m.StepsLeft
	lZ = m.ExcPending
	if lZ != 0 {
		goto a
	}
	sT = *(*int64)(unsafe.Add(a, uint32(c)+96))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = sT
	sU = *(*int64)(unsafe.Add(a, uint32(c)+88))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = sU
	sV = *(*int64)(unsafe.Add(a, uint32(c)+80))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = sV
	goto q
b2:
	ef = 2
	*(*uint8)(unsafe.Add(a, uint32(y-1))) = uint8(ef)
	lU = 25
	*(*uint8)(unsafe.Add(a, uint32(y-4))) = uint8(lU)
	*(*uint8)(unsafe.Add(a, uint32(c)+80)) = uint8(ef)
	m.StepsLeft = b - 1
	lV = Fn4890(m, c+56)
	a = m.M
	b = m.StepsLeft
	lW = m.ExcPending
	if lW != 0 {
		goto a
	}
	sQ = *(*int64)(unsafe.Add(a, uint32(c)+96))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = sQ
	sR = *(*int64)(unsafe.Add(a, uint32(c)+88))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = sR
	sS = *(*int64)(unsafe.Add(a, uint32(c)+80))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = sS
	goto q
bX:
	lP = *(*int32)(unsafe.Add(a, uint32(i)+8))
	m.StepsLeft = b - 1
	lQ = Fn4924(m, lP)
	a = m.M
	b = m.StepsLeft
	ee = lQ
	goto bY
b3:
	m.StepsLeft = b - 1
	l6 = Fn4814(m, el)
	a = m.M
	b = m.StepsLeft
	l7 = m.ExcPending
	if l7 != 0 {
		goto a
	}
	em = l6
	goto b4
b7:
	m.StepsLeft = b - 1
	mf = Fn4874(m, 0)
	a = m.M
	b = m.StepsLeft
	mg = m.ExcPending
	if mg != 0 {
		goto a
	}
	en = *(*int32)(unsafe.Add(a, _consts[17]))
	mh = *(*int32)(unsafe.Add(a, uint32(en)+68))
	eo = mh + ec*28
	mi = int32(*(*uint8)(unsafe.Add(a, uint32(eo)+24)))
	if mi == 42 {
		goto dC
	}
	ep = 8
dD:
	mj = *(*int32)(unsafe.Add(a, uint32(en)+64))
	*(*int32)(unsafe.Add(a, uint32(eo+ep))) = mj
	bk = *(*int32)(unsafe.Add(a, _consts[18]))
	mk = *(*int32)(unsafe.Add(a, uint32(bk)+8))
	ml = *(*int32)(unsafe.Add(a, uint32(bk)+16))
	mm = *(*int32)(unsafe.Add(a, uint32(bk)+20))
	bl = mm
	av = ml
dE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bl == 0 {
		goto dF
	}
	mn = int32(*(*uint8)(unsafe.Add(a, uint32(av+8))))
	if mn == 0 {
		goto U
	}
	eq = *(*int32)(unsafe.Add(a, uint32(av)))
	mo = int32(*(*uint8)(unsafe.Add(a, uint32(eq))))
	switch mo - 2 {
	case 0, 2:
		goto dG
	default:
	}
U:
	bl = bl - 1
	av = av + (mk<<1&8 ^ 24)
	goto dE
dC:
	ep = 4
	goto dD
dF:
	gU = mf
	goto C
dG:
	er = 0
	m.StepsLeft = b - 1
	mp = Fn4812(m, er, 70, eq, er)
	a = m.M
	b = m.StepsLeft
	mq = m.ExcPending
	if mq != 0 {
		goto a
	}
	goto U
bQ:
	ev = c + 80
	m.StepsLeft = b - 1
	Fn4850(m, ev, eu)
	a = m.M
	b = m.StepsLeft
	my = m.ExcPending
	if my != 0 {
		goto a
	}
	bn = ev
	goto bR
bS:
	ew = mw & 4096
	if ew == 0 {
		goto V
	}
	m.StepsLeft = b - 1
	mz = Fn4870(m, r)
	a = m.M
	b = m.StepsLeft
	if mz != 0 {
		goto dH
	}
	m.StepsLeft = b - 1
	mA = Fn4869(m, r)
	a = m.M
	b = m.StepsLeft
	ex = mA
dI:
	if ex == 0 {
		goto V
	}
	m.StepsLeft = b - 1
	Fn4864(m, r)
	a = m.M
	b = m.StepsLeft
	mB = m.ExcPending
	if mB != 0 {
		goto a
	}
	ey = 1
	m.StepsLeft = b - 1
	mC = Fn4865(m, c+104, r, ey, ey)
	a = m.M
	b = m.StepsLeft
	mD = m.ExcPending
	if mD != 0 {
		goto a
	}
dJ:
	m.StepsLeft = b - 1
	mF = Fn4867(m, l0, 160, c+104, bn)
	a = m.M
	b = m.StepsLeft
	mG = m.ExcPending
	if mG != 0 {
		goto a
	}
	if ew == 0 {
		goto b
	}
	bo = int32(*(*uint16)(unsafe.Add(a, uint32(r))))
	if base.B2i32(uint32(bo-768) < 3)|base.B2i32(bo == 516)|base.B2i32(bo == 550) == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(mF)+16)) = 1
	goto b
V:
	m.StepsLeft = b - 1
	Fn4850(m, c+104, r)
	a = m.M
	b = m.StepsLeft
	mE = m.ExcPending
	if mE != 0 {
		goto a
	}
	goto dJ
dH:
	ex = 1
	goto dI
bO:
	m.StepsLeft = b - 1
	Fn4879(m, eA)
	a = m.M
	b = m.StepsLeft
	mU = m.ExcPending
	if mU != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2
	mV = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(mV)
	goto b
bP:
	mY = 1
	*(*uint8)(unsafe.Add(a, uint32(N)+26)) = uint8(mY)
	mZ = *(*int32)(unsafe.Add(a, uint32(c)+88))
	m.StepsLeft = b - 1
	m0 = Fn4898(m, mZ)
	a = m.M
	b = m.StepsLeft
	m1 = m.ExcPending
	if m1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = m0
	eC = *(*int32)(unsafe.Add(a, _consts[17]))
	eD = *(*int32)(unsafe.Add(a, uint32(eC)+56))
	*(*int32)(unsafe.Add(a, uint32(eC)+56)) = eD + 4
	*(*int32)(unsafe.Add(a, uint32(N)+16)) = eD
	goto b
bA:
	if v == 263 {
		goto dK
	}
	m.StepsLeft = b - 1
	Fn4501(m, 64, 8911704, 0)
	a = m.M
	b = m.StepsLeft
	nd = m.ExcPending
	if nd != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
dK:
	m.StepsLeft = b - 1
	eG = Fn583(m, 269, f)
	a = m.M
	b = m.StepsLeft
	na = m.ExcPending
	if na != 0 {
		goto a
	}
	nb = 14
	*(*uint16)(unsafe.Add(a, uint32(eG)+2)) = uint16(nb)
	m.StepsLeft = b - 1
	Fn4850(m, l0, eG)
	a = m.M
	b = m.StepsLeft
	nc = m.ExcPending
	if nc != 0 {
		goto a
	}
	goto b
bB:
	nj = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(nj)
	nk = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	if nk == 264 {
		goto dL
	}
	eI = 2
dM:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = eI
	goto b
dL:
	eI = 3
	goto dM
bC:
	nm = *(*int32)(unsafe.Add(a, uint32(f)+8))
	m.StepsLeft = b - 1
	nn = Fn4924(m, nm)
	a = m.M
	b = m.StepsLeft
	eJ = nn
	goto bD
bE:
	eK = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if eK == 0 {
		goto bb
	}
	m.StepsLeft = b - 1
	Fn4850(m, c+104, eK)
	a = m.M
	b = m.StepsLeft
	no = m.ExcPending
	if no != 0 {
		goto a
	}
	np = int32(*(*uint8)(unsafe.Add(a, uint32(c)+104)))
	if np != 1 {
		goto W
	}
	nq = int32(*(*uint8)(unsafe.Add(a, uint32(c)+120)))
	if nq == 6 {
		goto W
	}
	m.StepsLeft = b - 1
	Fn4700(m, c+112)
	a = m.M
	b = m.StepsLeft
	nr = m.ExcPending
	if nr != 0 {
		goto a
	}
W:
	m.StepsLeft = b - 1
	ns = Fn4867(m, l0, 114, c+104, 0)
	a = m.M
	b = m.StepsLeft
	nt = m.ExcPending
	if nt != 0 {
		goto a
	}
	nu = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	*(*int32)(unsafe.Add(a, uint32(ns)+16)) = base.B2i32(nu == 263) | 2
	goto b
bF:
	nx = int32(*(*uint16)(unsafe.Add(a, uint32(f)+2)))
	ny = nx | 32768
	*(*uint16)(unsafe.Add(a, uint32(f)+2)) = uint16(ny)
	goto bG
bJ:
	eU = 0
	m.StepsLeft = b - 1
	eV = Fn4862(m, l0, f, 3, eU, eU)
	a = m.M
	b = m.StepsLeft
	nT = m.ExcPending
	if nT != 0 {
		goto a
	}
	nU = 180
	*(*uint8)(unsafe.Add(a, uint32(eV)+24)) = uint8(nU)
	o = eV
	goto f
bI:
	m.StepsLeft = b - 1
	eT = Fn4861(m, l0, f, 3, 0)
	a = m.M
	b = m.StepsLeft
	nR = m.ExcPending
	if nR != 0 {
		goto a
	}
	nS = 148
	*(*uint8)(unsafe.Add(a, uint32(eT)+24)) = uint8(nS)
	o = eT
	goto f
bH:
	m.StepsLeft = b - 1
	eS = Fn4860(m, l0, f, 3, 0)
	a = m.M
	b = m.StepsLeft
	nP = m.ExcPending
	if nP != 0 {
		goto a
	}
	nQ = 115
	*(*uint8)(unsafe.Add(a, uint32(eS)+24)) = uint8(nQ)
	o = eS
	goto f
bK:
	eN = 1
	goto bL
bM:
	eO = 0
	m.StepsLeft = b - 1
	nG = Fn4812(m, l0, 186, eO, eO)
	a = m.M
	b = m.StepsLeft
	nH = m.ExcPending
	if nH != 0 {
		goto a
	}
	eP = *(*int32)(unsafe.Add(a, _consts[17]))
	nI = *(*int32)(unsafe.Add(a, uint32(eP)+4))
	*(*int32)(unsafe.Add(a, uint32(eP)+4)) = nI | 131072
	o = nG
	goto f
bN:
	m.StepsLeft = b - 1
	nL = Fn4812(m, l0, 154, eQ, 0)
	a = m.M
	b = m.StepsLeft
	nM = m.ExcPending
	if nM != 0 {
		goto a
	}
	o = nL
	goto f
by:
	eY = 0
	m.StepsLeft = b - 1
	n0 = Fn4859(m, l0, bt, eY, eY)
	a = m.M
	b = m.StepsLeft
	n1 = m.ExcPending
	if n1 != 0 {
		goto a
	}
	goto bz
bv:
	ok = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(ok)
	goto b
bx:
	T = *(*int32)(unsafe.Add(a, uint32(bu)))
	if T == 0 {
		goto dN
	}
dO:
	ay = *(*int32)(unsafe.Add(a, uint32(T)+8))
	on = int32(*(*uint16)(unsafe.Add(a, uint32(T))))
	if on == 258 {
		goto dP
	}
	e5 = int32(*(*uint16)(unsafe.Add(a, uint32(T)+2)))
	bx = *(*int32)(unsafe.Add(a, uint32(T)+12))
	if bx == 0 {
		goto dQ
	}
	p = c + 80
	m.StepsLeft = b - 1
	Fn4850(m, p, bx)
	a = m.M
	b = m.StepsLeft
	ox = m.ExcPending
	if ox != 0 {
		goto a
	}
	oy = int32(*(*uint8)(unsafe.Add(a, uint32(c)+80)))
	if oy != 1 {
		n = p
		goto d
	}
	oz = int32(*(*uint8)(unsafe.Add(a, uint32(c)+96)))
	if oz != 6 {
		n = p
		goto d
	}
	az = *(*int32)(unsafe.Add(a, uint32(c)+88))
	by = int32(*(*int8)(unsafe.Add(a, uint32(az)+16)))
	if 57 < by {
		n = p
		goto d
	}
	bz = *(*int32)(unsafe.Add(a, uint32(az)+12))
	if by <= 47 {
		goto dR
	}
dS:
	aA = az + 16
	e6 = c + 104
	U = 0
	oB = int32(*(*uint8)(unsafe.Add(a, uint32(aA))))
	bA = base.B2i32(oB == 45)
	bB = int32(*(*int8)(unsafe.Add(a, uint32(aA+bA))))
	if base.B2i32(bB == 48)&base.B2i32(2 <= uint32(bz)) != 0 {
		B = U
		goto e
	}
	e7 = bz - bA
	e8 = 10
	if base.B2i32(e8 < e7)|base.B2i32(e7 == e8)&base.B2i32(51 <= bB) != 0 {
		B = U
		goto e
	}
	A = bB - 48
	aB = bA + 1
dT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(e6))) = A
	if bz == aB {
		goto dU
	}
	oD = int32(*(*uint8)(unsafe.Add(a, uint32(aA+aB))))
	e9 = (oD - 48) & 255
	if 9 < uint32(e9) {
		B = U
		goto e
	}
	A = A*10 + e9
	aB = aB + 1
	goto dT
dN:
	m.StepsLeft = b - 1
	Fn4499(m, 64, 8459998, 0)
	a = m.M
	b = m.StepsLeft
	om = m.ExcPending
	if om != 0 {
		goto a
	}
	goto dO
g:
	oV = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	R = R + 1
	bu = bu + 4
	e1 = oV
	S = X
	s = Y
	goto bw
dP:
	m.StepsLeft = b - 1
	Fn4850(m, c+104, ay)
	a = m.M
	b = m.StepsLeft
	oo = m.ExcPending
	if oo != 0 {
		goto a
	}
	if R == 0 {
		goto dV
	}
	bv = S
dW:
	e3 = 0
	m.StepsLeft = b - 1
	bw = Fn4812(m, e3, 147, c+104, e3)
	a = m.M
	b = m.StepsLeft
	ot = m.ExcPending
	if ot != 0 {
		goto a
	}
	e4 = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	*(*uint8)(unsafe.Add(a, uint32(bw)+27)) = uint8(e4)
	if e4 == 1 {
		goto dX
	}
	ow = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(bw)+12)) = ow
	X = bv
	Y = s
	goto g
dV:
	op = *(*int32)(unsafe.Add(a, _consts[17]))
	oq = *(*int32)(unsafe.Add(a, uint32(op)+64))
	e2 = 0
	m.StepsLeft = b - 1
	or = Fn4867(m, l0, 71, e2, e2)
	a = m.M
	b = m.StepsLeft
	os = m.ExcPending
	if os != 0 {
		goto a
	}
	bv = oq
	goto dW
dX:
	m.StepsLeft = b - 1
	ou = Fn4814(m, Q)
	a = m.M
	b = m.StepsLeft
	ov = m.ExcPending
	if ov != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(bw)+12)) = ou
	X = bv
	Y = s
	goto g
d:
	if e5 != 0 {
		goto dY
	}
	m.StepsLeft = b - 1
	Fn4850(m, c+104, ay)
	a = m.M
	b = m.StepsLeft
	oJ = m.ExcPending
	if oJ != 0 {
		goto a
	}
dZ:
	if R == 0 {
		goto d0
	}
	m.StepsLeft = b - 1
	V = Fn4812(m, 0, 72, c+104, n)
	a = m.M
	b = m.StepsLeft
	oO = m.ExcPending
	if oO != 0 {
		goto a
	}
	fc = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	*(*uint8)(unsafe.Add(a, uint32(V)+27)) = uint8(fc)
	if fc == 1 {
		goto d1
	}
	oR = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = oR
	aC = V
	W = S
X:
	oS = *(*int32)(unsafe.Add(a, uint32(aC)+16))
	fd = 0
	*(*int32)(unsafe.Add(a, uint32(aC)+16)) = oS | base.B2i32(e5 != fd)
	if bx == fd {
		X = W
		Y = s
		goto g
	}
	oT = int32(*(*uint8)(unsafe.Add(a, uint32(c)+80)))
	if oT != 1 {
		X = W
		Y = s
		goto g
	}
	oU = int32(*(*uint8)(unsafe.Add(a, uint32(c)+96)))
	X = W
	Y = base.B2i32(oU != 6) & s
	goto g
dQ:
	n = 0
	goto d
dR:
	if by != 45 {
		n = p
		goto d
	}
	oA = int32(*(*uint8)(unsafe.Add(a, uint32(az)+17)))
	if uint32((oA-58)&255) < 246 {
		n = p
		goto d
	}
	goto dS
d2:
	if B == 0 {
		n = p
		goto d
	}
	m.StepsLeft = b - 1
	Fn4682(m, c+88)
	a = m.M
	b = m.StepsLeft
	oE = m.ExcPending
	if oE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = 4
	oF = *(*int32)(unsafe.Add(a, uint32(c)+104))
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = oF
	n = p
	goto d
e:
	goto d2
dU:
	oC = int32(*(*uint8)(unsafe.Add(a, uint32(aA))))
	if oC == 45 {
		goto d3
	}
	if A < 0 {
		B = U
		goto e
	}
d4:
	B = 1
	goto e
d3:
	if A-1 < 0 {
		B = U
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(e6))) = 0 - A
	goto d4
dY:
	m.StepsLeft = b - 1
	Fn4857(m, ay)
	a = m.M
	b = m.StepsLeft
	oG = m.ExcPending
	if oG != 0 {
		goto a
	}
	fa = 1
	m.StepsLeft = b - 1
	oH = Fn4865(m, c+104, ay, fa, fa)
	a = m.M
	b = m.StepsLeft
	oI = m.ExcPending
	if oI != 0 {
		goto a
	}
	goto dZ
d0:
	oK = *(*int32)(unsafe.Add(a, _consts[17]))
	oL = *(*int32)(unsafe.Add(a, uint32(oK)+64))
	m.StepsLeft = b - 1
	fb = Fn4867(m, l0, 71, c+104, n)
	a = m.M
	b = m.StepsLeft
	oM = m.ExcPending
	if oM != 0 {
		goto a
	}
	oN = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(fb)+16)) = oN << 2
	aC = fb
	W = oL
	goto X
d1:
	m.StepsLeft = b - 1
	oP = Fn4814(m, Q)
	a = m.M
	b = m.StepsLeft
	oQ = m.ExcPending
	if oQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = oP
	aC = V
	W = S
	goto X
bt:
	o1 = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = o1 + 1
	goto bu
br:
	o7 = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(o7)
	goto b
bs:
	ff = 0
	m.StepsLeft = b - 1
	o9 = Fn4867(m, l0, 157, ff, ff)
	a = m.M
	b = m.StepsLeft
	pa = m.ExcPending
	if pa != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(aE)+8))
	fg = *(*int32)(unsafe.Add(a, uint32(C)+12))
	fh = *(*int32)(unsafe.Add(a, _consts[21]))
	fi = *(*int32)(unsafe.Add(a, uint32(fh)+260))
	bC = *(*int32)(unsafe.Add(a, uint32(fi)+12))
	if fg == bC {
		goto d5
	}
	Z = fg
	bD = fh
d6:
	fk = *(*int32)(unsafe.Add(a, uint32(bD)+264))
	pe = *(*int32)(unsafe.Add(a, uint32(fk)+12))
	if pe == Z {
		goto d7
	}
	aF = Z
	fm = bD
d8:
	fn = *(*int32)(unsafe.Add(a, uint32(fm)+84))
	pi = *(*int32)(unsafe.Add(a, uint32(fn)+12))
	if pi != aF {
		goto d9
	}
	fo = 16
	m.StepsLeft = b - 1
	pj = Fn4731(m, C+fo, aF, fn+fo, aF)
	a = m.M
	b = m.StepsLeft
	if pj != 0 {
		goto ea
	}
	fp = 3
eb:
	aG = fp
x:
	*(*int32)(unsafe.Add(a, uint32(o9)+4)) = aG
	goto b
d5:
	fj = 16
	m.StepsLeft = b - 1
	pb = Fn4731(m, C+fj, bC, fi+fj, bC)
	a = m.M
	b = m.StepsLeft
	if pb != 0 {
		pc = *(*int32)(unsafe.Add(a, _consts[21]))
		pd = *(*int32)(unsafe.Add(a, uint32(C)+12))
		Z = pd
		bD = pc
		goto d6
	}
	aG = 1
	goto x
d7:
	fl = 16
	m.StepsLeft = b - 1
	pf = Fn4731(m, C+fl, Z, fk+fl, Z)
	a = m.M
	b = m.StepsLeft
	if pf != 0 {
		pg = *(*int32)(unsafe.Add(a, _consts[21]))
		ph = *(*int32)(unsafe.Add(a, uint32(C)+12))
		aF = ph
		fm = pg
		goto d8
	}
	aG = 2
	goto x
d9:
	aG = 0
	goto x
ea:
	fp = 0
	goto eb
y:
	ql = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bF = bF + 1
	h = bN
	ft = ql
	D = bO
	bG = bG + 4
	t = bP
	bH = bQ
	goto bi
Y:
	m.StepsLeft = b - 1
	Fn4682(m, bE)
	a = m.M
	b = m.StepsLeft
	qk = m.ExcPending
	if qk != 0 {
		goto a
	}
	bN = h
	bO = D
	bP = t
	bQ = bH
	goto y
bj:
	bI = *(*int32)(unsafe.Add(a, uint32(bG)))
	bJ = int32(*(*uint16)(unsafe.Add(a, uint32(bI)+2)))
	if bJ&3 == 0 {
		goto z
	}
	bK = int32(*(*uint16)(unsafe.Add(a, uint32(bI))))
	if base.B2i32(bK != 512)&base.B2i32(bK != 256) != 0 {
		goto z
	}
	if bJ&1 != 0 {
		goto ec
	}
	if base.B2i32(bJ&2 == 0)|base.B2i32(bK != 256) != 0 {
		goto z
	}
	fu = 8749811
ed:
	m.StepsLeft = b - 1
	Fn4499(m, 8192, fu, 0)
	a = m.M
	b = m.StepsLeft
	pq = m.ExcPending
	if pq != 0 {
		goto a
	}
z:
	m.StepsLeft = b - 1
	Fn4850(m, c+104, bI)
	a = m.M
	b = m.StepsLeft
	pr = m.ExcPending
	if pr != 0 {
		goto a
	}
	ps = int32(*(*uint8)(unsafe.Add(a, uint32(c)+104)))
	if ps == 1 {
		goto ee
	}
	fx = int32(*(*uint8)(unsafe.Add(a, uint32(c)+80)))
	if h == 0 {
		goto ef
	}
	if fx != 1 {
		bL = D
		aH = h
		goto Z
	}
	pF = *(*int32)(unsafe.Add(a, _consts[17]))
	fz = D
	fA = pF
eg:
	pG = *(*int32)(unsafe.Add(a, uint32(fA)+68))
	m.StepsLeft = b - 1
	pH = Fn4960(m, pG+t*28, l0, h, c+80)
	a = m.M
	b = m.StepsLeft
	pI = m.ExcPending
	if pI != 0 {
		goto a
	}
	pJ = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+80)) = uint8(pJ)
	bL = fz
	aH = h + 1
Z:
	m.StepsLeft = b - 1
	pK = Fn4957(m, l0, aH, c+104)
	a = m.M
	b = m.StepsLeft
	pL = m.ExcPending
	if pL != 0 {
		goto a
	}
	bN = aH + 1
	bO = bL
	bP = t
	bQ = pK
	goto y
ec:
	fu = 8749894
	goto ed
ee:
	pt = int32(*(*uint8)(unsafe.Add(a, uint32(c)+120)))
	if pt != 6 {
		goto eh
	}
ei:
	fv = *(*int32)(unsafe.Add(a, uint32(c)+112))
	pv = *(*int32)(unsafe.Add(a, uint32(fv)+12))
	if pv == 0 {
		goto Y
	}
	pw = int32(*(*uint8)(unsafe.Add(a, uint32(c)+80)))
	if pw == 1 {
		goto ej
	}
	pz = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+80)) = uint8(pz)
	s0 = *(*int64)(unsafe.Add(a, uint32(c)+116))
	*(*int64)(unsafe.Add(a, uint32(c)+92)) = s0
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = fv
	pA = *(*int32)(unsafe.Add(a, _consts[17]))
	pB = *(*int32)(unsafe.Add(a, uint32(pA)+64))
	m.StepsLeft = b - 1
	fw = Fn4813(m)
	a = m.M
	b = m.StepsLeft
	pC = m.ExcPending
	if pC != 0 {
		goto a
	}
	pD = 0
	*(*uint8)(unsafe.Add(a, uint32(fw)+24)) = uint8(pD)
	bN = h
	bO = D
	bP = pB
	bQ = fw
	goto y
eh:
	m.StepsLeft = b - 1
	Fn4700(m, bE)
	a = m.M
	b = m.StepsLeft
	pu = m.ExcPending
	if pu != 0 {
		goto a
	}
	goto ei
ej:
	m.StepsLeft = b - 1
	px = Fn4730(m, fr, fr, bE)
	a = m.M
	b = m.StepsLeft
	py = m.ExcPending
	if py != 0 {
		goto a
	}
	goto Y
ef:
	fy = *(*int32)(unsafe.Add(a, _consts[17]))
	if fx != 1 {
		pE = *(*int32)(unsafe.Add(a, uint32(fy)+64))
		bL = pE
		aH = 0
		goto Z
	}
	fz = t
	fA = fy
	goto eg
bk:
	fB = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(fB)
	pM = int32(*(*uint8)(unsafe.Add(a, uint32(c)+80)))
	if pM == fB {
		goto ek
	}
	pQ = *(*int32)(unsafe.Add(a, _consts[26]))
	fC = pQ
	fD = 6
el:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = fD
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = fC
	pR = *(*int32)(unsafe.Add(a, _consts[17]))
	*(*int32)(unsafe.Add(a, uint32(pR)+64)) = t - 1
	goto b
ek:
	pN = *(*int32)(unsafe.Add(a, uint32(c)+92))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = pN
	pO = *(*int32)(unsafe.Add(a, uint32(c)+88))
	pP = *(*int32)(unsafe.Add(a, uint32(c)+96))
	fC = pO
	fD = pP
	goto el
bl:
	aI = h
	d = bH
	goto bm
A:
	goto b
aa:
	goto A
em:
	*(*uint8)(unsafe.Add(a, uint32(d)+25)) = uint8(fE)
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 6
	qh = 51
	*(*uint8)(unsafe.Add(a, uint32(d)+24)) = uint8(qh)
	qi = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+26)) = uint8(qi)
	qj = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = -1
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = qj
	m.StepsLeft = b - 1
	Fn4885(m, l0, d)
	a = m.M
	b = m.StepsLeft
	goto aa
bo:
	fI = 0
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = fI
	p8 = 53
	*(*uint8)(unsafe.Add(a, uint32(d)+24)) = uint8(p8)
	p9 = int32(*(*uint8)(unsafe.Add(a, uint32(u)+26)))
	*(*uint8)(unsafe.Add(a, uint32(d)+25)) = uint8(p9)
	qa = *(*int32)(unsafe.Add(a, uint32(u)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = qa
	m.StepsLeft = b - 1
	Fn4885(m, l0, d)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = -1
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = fI
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = -1
	goto A
bn:
	fE = int32(*(*uint8)(unsafe.Add(a, uint32(d)+26)))
	if fE != 1 {
		goto em
	}
	pZ = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(pZ)
	p0 = 13688868
	p1 = *(*int32)(unsafe.Add(a, _consts[17]))
	p2 = *(*int32)(unsafe.Add(a, uint32(p1)+124))
	p3 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	fF = 4
	fG = p2 + p3<<(uint(fF)%32)
	s1 = *(*int64)(unsafe.Add(a, uint32(fG)))
	p4 = *(*int32)(unsafe.Add(a, uint32(fG)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = p4
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = s1
	p5 = *(*int32)(unsafe.Add(a, _consts[17]))
	p6 = *(*int32)(unsafe.Add(a, uint32(p5)+124))
	p7 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	fH = 0
	*(*int32)(unsafe.Add(a, uint32(p6+p7<<(uint(fF)%32))+8)) = fH
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = -1
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = fH
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = -1
	goto A
bq:
	E = d - 24
en:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fL = E + 24
	if fL == u {
		goto aa
	}
	qd = int32(*(*uint8)(unsafe.Add(a, uint32(fL-4))))
	switch qd - 54 {
	case 0:
		goto eo
	case 1:
		goto ep
	default:
	}
l:
	E = E - 28
	goto en
eo:
	fN = E + 8
	qf = *(*int32)(unsafe.Add(a, uint32(fN)))
	if qf != -1 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(fN))) = aa
	goto l
ep:
	fM = E + 8
	qe = *(*int32)(unsafe.Add(a, uint32(fM)))
	if qe != -1 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = aa
	*(*int32)(unsafe.Add(a, uint32(fM))) = aa
	goto l
bd:
	fQ = *(*int32)(unsafe.Add(a, uint32(bR)))
	qm = int32(*(*uint8)(unsafe.Add(a, uint32(fQ)+16)))
	fR = fQ + 8
	bS = qm
	goto be
E:
	aJ = fS
	goto p
bg:
	fS = 8641412
	goto E
bf:
	aJ = 8654103
	goto p
bh:
	qn = *(*int32)(unsafe.Add(a, uint32(fR)))
	qo = *(*int32)(unsafe.Add(a, uint32(qn)+16))
	qp = *(*int32)(unsafe.Add(a, uint32(qo)+4))
	aJ = qp + 16
	goto p
a4:
	qA = *(*int32)(unsafe.Add(a, uint32(bU)))
	fW = *(*int32)(unsafe.Add(a, uint32(qA)+8))
	if fW != 0 {
		goto eq
	}
	fX = F
er:
	bT = bT - 1
	F = fX
	bU = bU + 4
	goto a3
eq:
	qB = *(*int32)(unsafe.Add(a, uint32(fW)+8))
	fX = qB + F
	goto er
D:
	bX = qC & base.B2i32(1 < uint32(F))
	bY = ab
	bZ = f0
	aL = e
es:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bZ == 0 {
		goto et
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(bY)))
	qW = *(*int32)(unsafe.Add(a, uint32(f4)+8))
	f5 = base.B2i32(qW == 0)
	if aL&f5 != 0 {
		goto eu
	}
	bY = bY + 4
	bZ = bZ - 1
	aL = f5 | aL
	goto es
ev:
	qJ = *(*int32)(unsafe.Add(a, uint32(q)+8))
	f0 = qJ
	goto D
ab:
	goto ev
a6:
	bW = 0
	aK = bV + 12
ew:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qE = *(*int32)(unsafe.Add(a, uint32(bV)+8))
	if !(uint32(bW) < uint32(qE)) {
		qI = *(*int32)(unsafe.Add(a, uint32(q)+8))
		fZ = qI
		goto a7
	}
	m.StepsLeft = b - 1
	Fn4821(m, aK)
	a = m.M
	b = m.StepsLeft
	qF = m.ExcPending
	if qF != 0 {
		goto a
	}
	fY = *(*int32)(unsafe.Add(a, uint32(aK)))
	qG = int32(*(*uint16)(unsafe.Add(a, uint32(fY))))
	if qG != 64 {
		goto ab
	}
	qH = int32(*(*uint8)(unsafe.Add(a, uint32(fY)+16)))
	switch qH - 4 {
	case 0, 2:
	default:
		goto ab
	}
	bW = bW + 1
	aK = aK + 4
	goto ew
eu:
	sc = *(*int32)(unsafe.Add(a, uint32(f4)+4))
	*(*int32)(unsafe.Add(a, _consts[15])) = sc
	m.StepsLeft = b - 1
	Fn4501(m, 64, 8590439, 0)
	a = m.M
	b = m.StepsLeft
	sd = m.ExcPending
	if sd != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	ri = *(*int32)(unsafe.Add(a, uint32(q)+8))
	m.StepsLeft = b - 1
	b9 = Fn5017(m, 4, ri, 0)
	a = m.M
	b = m.StepsLeft
	rj = m.ExcPending
	if rj != 0 {
		goto a
	}
	if aL&1 == 0 {
		goto ex
	}
ey:
	gp = l0 + 8
	gq = 0
	aQ = gq
	gr = 1
	af = gq
ez:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gs = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if uint32(gs) <= uint32(aQ) {
		goto eA
	}
	gu = aQ << 2
	gv = *(*int32)(unsafe.Add(a, uint32(ab+gu)))
	rw = *(*int32)(unsafe.Add(a, uint32(gv)+12))
	cb = *(*int32)(unsafe.Add(a, uint32(gv)+8))
	if cb != 0 {
		goto eB
	}
	if bX == 0 {
		goto eC
	}
eD:
	if G == 0 {
		cf = af
		goto ad
	}
	gE = *(*int32)(unsafe.Add(a, _consts[17]))
	rO = *(*int32)(unsafe.Add(a, uint32(gE)+68))
	rP = *(*int32)(unsafe.Add(a, uint32(gE)+64))
	*(*int32)(unsafe.Add(a, uint32(rO+b7*28)+16)) = rP
	cf = af
ad:
	gF = c + 56
	m.StepsLeft = b - 1
	Fn4850(m, gF, rw)
	a = m.M
	b = m.StepsLeft
	rQ = m.ExcPending
	if rQ != 0 {
		goto a
	}
	if gr&1 != 0 {
		goto eE
	}
	gG = 0
	m.StepsLeft = b - 1
	cg = Fn4812(m, gG, 31, c+56, gG)
	a = m.M
	b = m.StepsLeft
	rT = m.ExcPending
	if rT != 0 {
		goto a
	}
	gH = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	*(*uint8)(unsafe.Add(a, uint32(cg)+27)) = uint8(gH)
	if gH == 1 {
		goto eF
	}
	rW = *(*int32)(unsafe.Add(a, uint32(gp)))
	*(*int32)(unsafe.Add(a, uint32(cg)+12)) = rW
ae:
	gI = 0
	m.StepsLeft = b - 1
	rX = Fn4874(m, gI)
	a = m.M
	b = m.StepsLeft
	rY = m.ExcPending
	if rY != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b9+gu))) = rX
	aQ = aQ + 1
	gr = gI
	af = cf
	goto ez
eG:
	m.StepsLeft = b - 1
	f6 = Fn5017(m, 4, F, 0)
	a = m.M
	b = m.StepsLeft
	qX = m.ExcPending
	if qX != 0 {
		goto a
	}
	f7 = 0
	aM = f7
	aN = f7
eH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qY = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if uint32(aM) < uint32(qY) {
		goto eI
	}
	gg = 0
	m.StepsLeft = b - 1
	rg = Fn4874(m, gg)
	a = m.M
	b = m.StepsLeft
	rh = m.ExcPending
	if rh != 0 {
		goto a
	}
	b7 = -1
	G = gg
	ae = f6
	b8 = rg
	goto ac
et:
	if bX == 0 {
		goto eG
	}
	m.StepsLeft = b - 1
	b0 = Fn4992(m)
	a = m.M
	b = m.StepsLeft
	qK = m.ExcPending
	if qK != 0 {
		goto a
	}
	f1 = 0
	m.StepsLeft = b - 1
	Fn4539(m, b0, F, f1, f1)
	a = m.M
	b = m.StepsLeft
	qL = m.ExcPending
	if qL != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = 775
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = b0
	qM = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+56)) = uint8(qM)
	m.StepsLeft = b - 1
	b1 = Fn4812(m, 0, 195, c+104, c+56)
	a = m.M
	b = m.StepsLeft
	qN = m.ExcPending
	if qN != 0 {
		goto a
	}
	b2 = *(*int32)(unsafe.Add(a, _consts[17]))
	qO = int32(*(*uint8)(unsafe.Add(a, uint32(b1)+25)))
	if qO != 1 {
		b3 = b2
		goto af
	}
	qP = *(*int32)(unsafe.Add(a, uint32(b2)+124))
	qQ = *(*int32)(unsafe.Add(a, uint32(b1)+4))
	f2 = qP + qQ<<4
	qR = int32(*(*uint8)(unsafe.Add(a, uint32(f2)+9)))
	if qR == 0 {
		b3 = b2
		goto af
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	qS = *(*int32)(unsafe.Add(a, uint32(f3)))
	*(*int32)(unsafe.Add(a, uint32(f3))) = qS + 1
	qT = *(*int32)(unsafe.Add(a, _consts[17]))
	b3 = qT
af:
	qU = *(*int32)(unsafe.Add(a, uint32(b3)+68))
	qV = base.I32_div_s(b1-qU, int32(28))
	b7 = qV
	G = b0
	ae = e
	b8 = 0
	goto ac
eI:
	qZ = *(*int32)(unsafe.Add(a, uint32(ab+aM<<2)))
	b4 = *(*int32)(unsafe.Add(a, uint32(qZ)+8))
	if b4 != 0 {
		goto eJ
	}
	gf = aN
eK:
	aM = aM + 1
	aN = gf
	goto eH
eJ:
	aO = 0
	b5 = f6 + aN<<2
	b6 = b4 + 12
eL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q0 = *(*int32)(unsafe.Add(a, uint32(b4)+8))
	if !(uint32(aO) < uint32(q0)) {
		gf = aO + aN
		goto eK
	}
	f8 = c + 56
	q1 = *(*int32)(unsafe.Add(a, uint32(b6)))
	m.StepsLeft = b - 1
	Fn4850(m, f8, q1)
	a = m.M
	b = m.StepsLeft
	q2 = m.ExcPending
	if q2 != 0 {
		goto a
	}
	q3 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+104)))
	if q3&6 != 0 {
		goto eM
	}
	f9 = 16
eN:
	m.StepsLeft = b - 1
	aP = Fn4812(m, 0, f9, c+104, f8)
	a = m.M
	b = m.StepsLeft
	q4 = m.ExcPending
	if q4 != 0 {
		goto a
	}
	ga = int32(*(*uint8)(unsafe.Add(a, uint32(c)+80)))
	*(*uint8)(unsafe.Add(a, uint32(aP)+27)) = uint8(ga)
	if ga == 1 {
		goto eO
	}
	q7 = *(*int32)(unsafe.Add(a, uint32(c)+88))
	gb = q7
eP:
	*(*int32)(unsafe.Add(a, uint32(aP)+12)) = gb
	q8 = int32(*(*uint8)(unsafe.Add(a, uint32(aP)+25)))
	if q8 != 1 {
		goto ag
	}
	q9 = *(*int32)(unsafe.Add(a, _consts[17]))
	ra = *(*int32)(unsafe.Add(a, uint32(q9)+124))
	rb = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	gc = ra + rb<<4
	rc = int32(*(*uint8)(unsafe.Add(a, uint32(gc)+9)))
	if rc == 0 {
		goto ag
	}
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	rd = *(*int32)(unsafe.Add(a, uint32(gd)))
	*(*int32)(unsafe.Add(a, uint32(gd))) = rd + 1
ag:
	m.StepsLeft = b - 1
	re = Fn4876(m, 44, c+80, 0)
	a = m.M
	b = m.StepsLeft
	rf = m.ExcPending
	if rf != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b5))) = re
	ge = 4
	aO = aO + 1
	b5 = b5 + ge
	b6 = b6 + ge
	goto eL
eM:
	f9 = 196
	goto eN
eO:
	m.StepsLeft = b - 1
	q5 = Fn4814(m, c+88)
	a = m.M
	b = m.StepsLeft
	q6 = m.ExcPending
	if q6 != 0 {
		goto a
	}
	gb = q5
	goto eP
ex:
	if bX == 0 {
		goto eQ
	}
eR:
	if G != 0 {
		goto eS
	}
eT:
	gl = 0
	m.StepsLeft = b - 1
	ca = Fn4812(m, gl, 197, c+104, gl)
	a = m.M
	b = m.StepsLeft
	rp = m.ExcPending
	if rp != 0 {
		goto a
	}
	rq = int32(*(*uint8)(unsafe.Add(a, uint32(ca)+25)))
	if rq != 1 {
		goto ah
	}
	rr = *(*int32)(unsafe.Add(a, _consts[17]))
	rs = *(*int32)(unsafe.Add(a, uint32(rr)+124))
	rt = *(*int32)(unsafe.Add(a, uint32(ca)+4))
	gm = rs + rt<<4
	ru = int32(*(*uint8)(unsafe.Add(a, uint32(gm)+9)))
	if ru == 0 {
		goto ah
	}
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	rv = *(*int32)(unsafe.Add(a, uint32(gn)))
	*(*int32)(unsafe.Add(a, uint32(gn))) = rv + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(ca)+16)) = 1
	goto ey
eQ:
	gh = *(*int32)(unsafe.Add(a, _consts[17]))
	rk = *(*int32)(unsafe.Add(a, uint32(gh)+68))
	gi = rk + b8*28
	rl = int32(*(*uint8)(unsafe.Add(a, uint32(gi)+24)))
	if rl == 42 {
		goto eU
	}
	gj = 8
eV:
	rm = *(*int32)(unsafe.Add(a, uint32(gh)+64))
	*(*int32)(unsafe.Add(a, uint32(gi+gj))) = rm
	goto eR
eU:
	gj = 4
	goto eV
eS:
	gk = *(*int32)(unsafe.Add(a, _consts[17]))
	rn = *(*int32)(unsafe.Add(a, uint32(gk)+68))
	ro = *(*int32)(unsafe.Add(a, uint32(gk)+64))
	*(*int32)(unsafe.Add(a, uint32(rn+b7*28)+16)) = ro
	goto eT
eW:
	ch = b9
	ci = 0
eX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rZ = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if uint32(ci) < uint32(rZ) {
		goto eY
	}
	gM = int32(*(*uint8)(unsafe.Add(a, uint32(c)+104)))
	if gM&6 != 0 {
		goto eZ
	}
	if gM != 1 {
		goto m
	}
	r6 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+121)))
	if r6 == 0 {
		goto m
	}
	gO = *(*int32)(unsafe.Add(a, uint32(c)+112))
	r7 = *(*int32)(unsafe.Add(a, uint32(gO)))
	gP = r7 - 1
	*(*int32)(unsafe.Add(a, uint32(gO))) = gP
	if gP != 0 {
		goto m
	}
	r8 = *(*int32)(unsafe.Add(a, uint32(c)+112))
	m.StepsLeft = b - 1
	Fn4681(m, r8)
	a = m.M
	b = m.StepsLeft
	r9 = m.ExcPending
	if r9 != 0 {
		goto a
	}
m:
	if ae != 0 {
		goto e0
	}
e1:
	m.StepsLeft = b - 1
	Fn4966(m, b9)
	a = m.M
	b = m.StepsLeft
	sb = m.ExcPending
	if sb != 0 {
		goto a
	}
	goto b
eA:
	if gs == 0 {
		goto e2
	}
e3:
	goto eW
e2:
	gt = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = gt
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(gt)
	goto e3
e4:
	cf = aR + af
	goto ad
eB:
	cc = cb + 12
	aR = 0
	cd = ae + af<<2
e5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rx = *(*int32)(unsafe.Add(a, uint32(cb)+8))
	if uint32(rx) <= uint32(aR) {
		goto e4
	}
	ce = *(*int32)(unsafe.Add(a, uint32(cc)))
	if ae != 0 {
		goto e6
	}
e7:
	if G == 0 {
		goto ai
	}
	rC = *(*int32)(unsafe.Add(a, _consts[17]))
	rD = *(*int32)(unsafe.Add(a, uint32(rC)+64))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = rD
	gz = 4
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = gz
	rE = int32(*(*uint8)(unsafe.Add(a, uint32(ce)+16)))
	if rE == gz {
		goto e8
	}
	rI = *(*int32)(unsafe.Add(a, uint32(ce)+8))
	m.StepsLeft = b - 1
	rJ = Fn4571(m, G, rI, c+56)
	a = m.M
	b = m.StepsLeft
	rK = m.ExcPending
	if rK != 0 {
		goto a
	}
ai:
	gA = 4
	cc = cc + gA
	aR = aR + 1
	cd = cd + gA
	goto e5
e6:
	ry = *(*int32)(unsafe.Add(a, uint32(cd)))
	gw = *(*int32)(unsafe.Add(a, _consts[17]))
	rz = *(*int32)(unsafe.Add(a, uint32(gw)+68))
	gx = rz + ry*28
	rA = int32(*(*uint8)(unsafe.Add(a, uint32(gx)+24)))
	if rA == 42 {
		goto e9
	}
	gy = 8
fa:
	rB = *(*int32)(unsafe.Add(a, uint32(gw)+64))
	*(*int32)(unsafe.Add(a, uint32(gx+gy))) = rB
	goto e7
e9:
	gy = 4
	goto fa
e8:
	rF = *(*int32)(unsafe.Add(a, uint32(ce)+8))
	m.StepsLeft = b - 1
	rG = Fn4583(m, G, rF, c+56)
	a = m.M
	b = m.StepsLeft
	rH = m.ExcPending
	if rH != 0 {
		goto a
	}
	goto ai
eC:
	gB = *(*int32)(unsafe.Add(a, _consts[17]))
	rL = *(*int32)(unsafe.Add(a, uint32(gB)+68))
	gC = rL + b8*28
	rM = int32(*(*uint8)(unsafe.Add(a, uint32(gC)+24)))
	if rM == 42 {
		goto fb
	}
	gD = 8
fc:
	rN = *(*int32)(unsafe.Add(a, uint32(gB)+64))
	*(*int32)(unsafe.Add(a, uint32(gC+gD))) = rN
	goto eD
fb:
	gD = 4
	goto fc
eE:
	m.StepsLeft = b - 1
	rR = Fn4867(m, l0, 31, gF, 0)
	a = m.M
	b = m.StepsLeft
	rS = m.ExcPending
	if rS != 0 {
		goto a
	}
	goto ae
eF:
	m.StepsLeft = b - 1
	rU = Fn4814(m, gp)
	a = m.M
	b = m.StepsLeft
	rV = m.ExcPending
	if rV != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(cg)+12)) = rU
	goto ae
eY:
	r0 = *(*int32)(unsafe.Add(a, uint32(ch)))
	gJ = *(*int32)(unsafe.Add(a, _consts[17]))
	r1 = *(*int32)(unsafe.Add(a, uint32(gJ)+68))
	gK = r1 + r0*28
	r2 = int32(*(*uint8)(unsafe.Add(a, uint32(gK)+24)))
	if r2 == 42 {
		goto fd
	}
	gL = 8
fe:
	r3 = *(*int32)(unsafe.Add(a, uint32(gJ)+64))
	*(*int32)(unsafe.Add(a, uint32(gK+gL))) = r3
	ch = ch + 4
	ci = ci + 1
	goto eX
fd:
	gL = 4
	goto fe
eZ:
	gN = 0
	m.StepsLeft = b - 1
	r4 = Fn4812(m, gN, 70, c+104, gN)
	a = m.M
	b = m.StepsLeft
	r5 = m.ExcPending
	if r5 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(r4)+16)) = 2
	goto m
e0:
	m.StepsLeft = b - 1
	Fn4966(m, ae)
	a = m.M
	b = m.StepsLeft
	sa = m.ExcPending
	if sa != 0 {
		goto a
	}
	goto e1
aU:
	sm = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(sm)
	goto b
a1:
	gX = 4
	goto a2
aV:
	g2 = 4
	goto aW
aX:
	m.StepsLeft = b - 1
	sJ = Fn4814(m, g7)
	a = m.M
	b = m.StepsLeft
	sK = m.ExcPending
	if sK != 0 {
		goto a
	}
	g8 = sJ
	goto aY
aZ:
	hb = 4
	goto a0
}
func Fn5734(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, j, u, v, w, k, x, i, g, h, c, f, y, aF, z, aG int32
	var aH, A, aI, B, aJ, C, D, aK, l, aL, aM, aN, E, aO, aP, aQ int32
	var aR, F, aS, aT, G, aU, aV, H, aW, aX, I, aY, aZ, a0, a1, a2 int32
	var a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, J, be, bf, K, bg int32
	var bh, L, bi, bj, N, bk, bl, O, bm, bn, P, bo, bp, bq, Q, br int32
	var R, bs, S, bt, bu, bv, bw, bx, by, T, bz, bA, U, bB, bC, bD int32
	var V, bE, W, X, bF, Y, bG, bH, Z, bI, bJ, aa, bK, bL, bM, bN int32
	var bO, bP, ab, bQ, bR, ac, bS, bT, bU, bV, bW, bX, bY, ad, bZ, b0 int32
	var ae, b1, b2, af, b3, b4, b5, b6, b7, b8, ag, b9, ah, ai, ca, cb int32
	var cc, aj, cd, ce, ak, cf, cg, ch, ci, al, cj, ck, am, cl, cm, cn int32
	var co, an, cp, cq, ao, cr, ap, cs, aq, ct, cu, ar, cv, n, cw, cx int32
	var cy, cz, cA, cB, cC, cD, cE, cF, d, as, o, at, au, av, aw, p int32
	var q, r, ax, ay, az, aA, s, aB, aC, aD, aE, e int32
	_, _, _ = bw, cg, cm
	if l1 == 0 {
		goto f
	}
	t = 1
	j = 2
	u = 64
	v = 32
	w = l2 & t
	k = 4
	x = 8
	i = l2 & k
	g = l2 & 16
	h = l2 & x
	c = l1
	f = 0
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	switch y {
	case 0:
		goto h
	default:
	case 2:
		goto i
	case 3:
		goto j
	case 4:
		goto k
	case 5:
		goto l
	case 7:
		goto m
	case 8:
		goto n
	case 9:
		goto o
	case 11, 13:
		goto p
	case 15, 16:
		goto q
	case 17:
		goto r
	case 18:
		goto s
	case 19:
		goto t
	}
	cD = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	cE = Fn5734(m, l0, cD, l2, y)
	a = m.M
	b = m.StepsLeft
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	d = cE
b:
	as = *(*int32)(unsafe.Add(a, uint32(c)+32))
	switch l3 - j {
	case 0:
		goto u
	default:
	case 6:
		e = 1
		goto c
	case 15:
		goto v
	case 16:
		goto w
	case 17:
		goto x
	}
	s = -1
	if base.B2i32(f == s)|base.B2i32(d == s) != 0 {
		e = s
		goto c
	}
	if f == 0 {
		goto y
	}
	if d == 0 {
		goto z
	}
	aB = -1
	aC = 2
	if d == aC {
		goto A
	}
	aD = aB
B:
	if f != 2 {
		goto C
	}
	aE = aD
D:
	e = aE
c:
	if as != 0 {
		c = as
		f = e
		goto g
	}
	m.StepsLeft = b
	return e
f:
	m.StepsLeft = b
	return 0
r:
	m.StepsLeft = b - 1
	Fn5737(m, l0, c)
	a = m.M
	b = m.StepsLeft
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	cz = *(*int32)(unsafe.Add(a, uint32(c)+24))
	cA = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	cB = Fn5734(m, l0, cz, l2, cA)
	a = m.M
	b = m.StepsLeft
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	d = cB
	goto b
h:
	if h != 0 {
		goto E
	}
F:
	if g == 0 {
		goto G
	}
	n = 0
	cw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	Fn5723(m, l0, cw, 1090, 8954353, n, n)
	a = m.M
	b = m.StepsLeft
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	d = n
	goto b
j:
	if i != 0 {
		goto H
	}
I:
	if h != 0 {
		goto J
	}
K:
	ap = 2
	if g == 0 {
		d = ap
		goto b
	}
	cs = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aq = 0
	m.StepsLeft = b - 1
	Fn5723(m, l0, cs, 1095, 8956328, aq, aq)
	a = m.M
	b = m.StepsLeft
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	d = ap
	goto b
m:
	if g != 0 {
		goto L
	}
	am = 7
M:
	cl = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	cm = Fn5734(m, l0, cl, l2, am)
	a = m.M
	b = m.StepsLeft
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	d = 1
	goto b
l:
	if g != 0 {
		goto N
	}
	ak = 5
O:
	cf = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	cg = Fn5734(m, l0, cf, l2, ak)
	a = m.M
	b = m.StepsLeft
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	d = 1
	goto b
i:
	b8 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ag = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if ag != 0 {
		goto P
	}
	ai = l2
Q:
	m.StepsLeft = b - 1
	ca = Fn5734(m, l0, b8, ai, 2)
	a = m.M
	b = m.StepsLeft
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	d = ca
	goto b
t:
	if i != 0 {
		goto R
	}
S:
	if h != 0 {
		goto T
	}
U:
	if g != 0 {
		goto V
	}
W:
	b4 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	b5 = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	b6 = Fn5734(m, l0, b4, l2<<5&u|l2, b5)
	a = m.M
	b = m.StepsLeft
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	d = b6
	goto b
s:
	if h != 0 {
		goto X
	}
Y:
	if g != 0 {
		goto Z
	}
aa:
	bT = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bU = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	bV = Fn5734(m, l0, bT, l2<<(uint(k)%32)&v|l2, bU)
	a = m.M
	b = m.StepsLeft
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5735(m, l0, c)
	a = m.M
	b = m.StepsLeft
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	d = bV
	goto b
n:
	if i != 0 {
		goto ab
	}
ac:
	if h != 0 {
		goto ad
	}
ae:
	if g != 0 {
		goto af
	}
ag:
	bL = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bM = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	bN = Fn5734(m, l0, bL, l2|k, bM)
	a = m.M
	b = m.StepsLeft
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	d = bN
	goto b
q:
	if h != 0 {
		goto ah
	}
ai:
	if g != 0 {
		goto aj
	}
ak:
	bC = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bD = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	V = Fn5734(m, l0, bC, l2|j, bD)
	a = m.M
	b = m.StepsLeft
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	if V != 0 {
		goto al
	}
	W = 0
am:
	if V == 2 {
		goto an
	}
	X = W
ao:
	d = X
	goto b
o:
	if w != 0 {
		goto ap
	}
aq:
	if i != 0 {
		goto ar
	}
as:
	if l2&v != 0 {
		goto at
	}
au:
	if l2&u != 0 {
		goto av
	}
aw:
	if h != 0 {
		goto ax
	}
ay:
	if g != 0 {
		goto az
	}
aA:
	if l2&j != 0 {
		goto d
	}
	bp = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bp != 0 {
		goto d
	}
	bq = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if bq != 0 {
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)+4))
	br = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if br == 0 {
		goto aB
	}
	S = 0
	m.StepsLeft = b - 1
	Fn5723(m, l0, Q, 1056, 8965519, S, S)
	a = m.M
	b = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
d:
	bu = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bv = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	bw = Fn5734(m, l0, bu, l2|t, bv)
	a = m.M
	b = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	d = 0
	goto b
k:
	m.StepsLeft = b - 1
	Fn5735(m, l0, c)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	if h != 0 {
		goto aC
	}
aD:
	if i != 0 {
		goto aE
	}
aF:
	if w != 0 {
		goto aG
	}
aH:
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+36))
	a0 = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	a1 = Fn5736(m, l0, aZ, a0)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	if a1 != 0 {
		goto aI
	}
aJ:
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	a7 = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	a8 = Fn5736(m, l0, a6, a7)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	if a8 != -1 {
		goto aK
	}
	ba = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	Fn5723(m, l0, ba, 1016, 8965731, bb, 0)
	a = m.M
	b = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	d = -1
	goto b
p:
	if h != 0 {
		goto aL
	}
aM:
	aH = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if aH != 0 {
		goto e
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(c)))
	if aI == 13 {
		goto aN
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if C != 0 {
		goto aO
	}
	D = 8599186
aP:
	m.StepsLeft = b - 1
	Fn5723(m, l0, A, 1101, 8963181, D, 0)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
e:
	l = int32(*(*int16)(unsafe.Add(a, uint32(c)+48)))
	if -3 <= l {
		goto aQ
	}
	if l == -4 {
		goto aR
	}
	d = base.I32_extend16_s(l + 15)
	goto b
aL:
	aF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	z = 0
	m.StepsLeft = b - 1
	Fn5723(m, l0, aF, 1076, 8968606, z, z)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG == 0 {
		goto aM
	}
a:
	m.StepsLeft = b
	return 0
aN:
	B = 0
	m.StepsLeft = b - 1
	Fn5723(m, l0, A, 1101, 8959816, B, B)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto e
aO:
	D = C
	goto aP
aQ:
	aL = 65532
	*(*uint16)(unsafe.Add(a, uint32(c)+48)) = uint16(aL)
	aM = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aN = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	E = Fn5734(m, l0, aM, l2, aN)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	aP = E - 15
	*(*uint16)(unsafe.Add(a, uint32(c)+48)) = uint16(aP)
	d = E
	goto b
aR:
	d = 2
	goto b
aC:
	aR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	F = 0
	m.StepsLeft = b - 1
	Fn5723(m, l0, aR, 1070, 8987815, F, F)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	goto aD
aE:
	aT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	G = 0
	m.StepsLeft = b - 1
	Fn5723(m, l0, aT, 1079, 8987771, G, G)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	goto aF
aG:
	aV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	H = 0
	m.StepsLeft = b - 1
	Fn5723(m, l0, aV, 1068, 8987866, H, H)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	aX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	I = 0
	m.StepsLeft = b - 1
	Fn5723(m, l0, aX, 1068, 8987866, I, I)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	goto aH
aI:
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	Fn5723(m, l0, a3, 1015, 8965768, a4, 0)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	goto aJ
aK:
	d = 2
	goto b
ap:
	bd = *(*int32)(unsafe.Add(a, uint32(c)+4))
	J = 0
	m.StepsLeft = b - 1
	Fn5723(m, l0, bd, 1067, 8969573, J, J)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	goto aq
ar:
	bf = *(*int32)(unsafe.Add(a, uint32(c)+4))
	K = 0
	m.StepsLeft = b - 1
	Fn5723(m, l0, bf, 1078, 8969331, K, K)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	goto as
at:
	bh = *(*int32)(unsafe.Add(a, uint32(c)+4))
	L = 0
	m.StepsLeft = b - 1
	Fn5723(m, l0, bh, 1086, 8969462, L, L)
	a = m.M
	b = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	goto au
av:
	bj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	N = 0
	m.StepsLeft = b - 1
	Fn5723(m, l0, bj, 1087, 8969515, N, N)
	a = m.M
	b = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	goto aw
ax:
	bl = *(*int32)(unsafe.Add(a, uint32(c)+4))
	O = 0
	m.StepsLeft = b - 1
	Fn5723(m, l0, bl, 1069, 8969414, O, O)
	a = m.M
	b = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	goto ay
az:
	bn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	P = 0
	m.StepsLeft = b - 1
	Fn5723(m, l0, bn, 1088, 8969372, P, P)
	a = m.M
	b = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	goto aA
aB:
	R = 0
	m.StepsLeft = b - 1
	Fn5723(m, l0, Q, 1000, 8965467, R, R)
	a = m.M
	b = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	goto d
ah:
	by = *(*int32)(unsafe.Add(a, uint32(c)+4))
	T = 0
	m.StepsLeft = b - 1
	Fn5723(m, l0, by, 1075, 8970247, T, T)
	a = m.M
	b = m.StepsLeft
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	goto ai
aj:
	bA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	U = 0
	m.StepsLeft = b - 1
	Fn5723(m, l0, bA, 1094, 8970205, U, U)
	a = m.M
	b = m.StepsLeft
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	goto ak
al:
	W = -1
	goto am
an:
	X = 2
	goto ao
ab:
	bF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Y = 0
	m.StepsLeft = b - 1
	Fn5723(m, l0, bF, 1081, 8956584, Y, Y)
	a = m.M
	b = m.StepsLeft
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	goto ac
ad:
	bH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Z = 0
	m.StepsLeft = b - 1
	Fn5723(m, l0, bH, 1074, 8956657, Z, Z)
	a = m.M
	b = m.StepsLeft
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	goto ae
af:
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aa = 0
	m.StepsLeft = b - 1
	Fn5723(m, l0, bJ, 1093, 8956620, aa, aa)
	a = m.M
	b = m.StepsLeft
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	goto ag
X:
	bP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ab = 0
	m.StepsLeft = b - 1
	Fn5723(m, l0, bP, 1072, 8966221, ab, ab)
	a = m.M
	b = m.StepsLeft
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	goto Y
Z:
	bR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ac = 0
	m.StepsLeft = b - 1
	Fn5723(m, l0, bR, 1091, 8966183, ac, ac)
	a = m.M
	b = m.StepsLeft
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	goto aa
R:
	bY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ad = 0
	m.StepsLeft = b - 1
	Fn5723(m, l0, bY, 1080, 8968727, ad, ad)
	a = m.M
	b = m.StepsLeft
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	goto S
T:
	b0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ae = 0
	m.StepsLeft = b - 1
	Fn5723(m, l0, b0, 1073, 8968812, ae, ae)
	a = m.M
	b = m.StepsLeft
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	goto U
V:
	b2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	af = 0
	m.StepsLeft = b - 1
	Fn5723(m, l0, b2, 1073, 8968769, af, af)
	a = m.M
	b = m.StepsLeft
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	goto W
P:
	b9 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if b9 == 5 {
		goto aS
	}
	ah = l2
aT:
	ai = ah
	goto Q
aS:
	ah = l2 | x
	goto aT
N:
	cc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aj = 0
	m.StepsLeft = b - 1
	Fn5723(m, l0, cc, 1089, 8974768, aj, aj)
	a = m.M
	b = m.StepsLeft
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	ce = *(*int32)(unsafe.Add(a, uint32(c)))
	ak = ce
	goto O
L:
	ci = *(*int32)(unsafe.Add(a, uint32(c)+4))
	al = 0
	m.StepsLeft = b - 1
	Fn5723(m, l0, ci, 1096, 8969002, al, al)
	a = m.M
	b = m.StepsLeft
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	ck = *(*int32)(unsafe.Add(a, uint32(c)))
	am = ck
	goto M
H:
	co = *(*int32)(unsafe.Add(a, uint32(c)+4))
	an = 0
	m.StepsLeft = b - 1
	Fn5723(m, l0, co, 1083, 8956292, an, an)
	a = m.M
	b = m.StepsLeft
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	goto I
J:
	cq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ao = 0
	m.StepsLeft = b - 1
	Fn5723(m, l0, cq, 1077, 8956365, ao, ao)
	a = m.M
	b = m.StepsLeft
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	goto K
E:
	cu = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ar = 0
	m.StepsLeft = b - 1
	Fn5723(m, l0, cu, 1071, 8954391, ar, ar)
	a = m.M
	b = m.StepsLeft
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	goto F
G:
	d = 0
	goto b
u:
	az = -1
	if d == az {
		goto aU
	}
	aA = 1
aV:
	e = aA
	goto c
v:
	p = -1
	if base.B2i32(f == p)|base.B2i32(d == p) != 0 {
		e = p
		goto c
	}
	q = 1
	if base.B2i32(f == q)|base.B2i32(d == q) != 0 {
		e = q
		goto c
	}
	r = 2
	if d == r {
		goto aW
	}
	ax = 0
aX:
	if f == 2 {
		goto aY
	}
	ay = ax
aZ:
	e = ay
	goto c
x:
	e = f
	goto c
w:
	o = -1
	if base.B2i32(f == o)|base.B2i32(d == o) != 0 {
		e = o
		goto c
	}
	if f == 0 {
		goto a0
	}
	if d == 0 {
		goto a1
	}
	at = -1
	au = 2
	if d == au {
		goto a2
	}
	av = at
a3:
	if f != 2 {
		goto a4
	}
	aw = av
a5:
	e = aw
	goto c
a0:
	e = d
	goto c
a1:
	e = f
	goto c
a2:
	av = au
	goto a3
a4:
	aw = at
	goto a5
aW:
	ax = r
	goto aX
aY:
	ay = r
	goto aZ
aU:
	aA = az
	goto aV
y:
	e = d
	goto c
z:
	e = f
	goto c
A:
	aD = aC
	goto B
C:
	aE = aB
	goto D
}
func Fn5736(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, f, o, g, Q, p, q, R, r, s, S, h, T, U, V, t int32
	var W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al int32
	var am, an, ao, u, ap, v, aq, w, ar, as, at, au, av, aw, x, ax int32
	var y, z, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, A, aJ, B int32
	var aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ int32
	var d, C, i, D, E, F, G, j, k, l, H, I, J, K, n, L int32
	var N, O, P, e int32
	_, _, _ = au, aN, aQ
	if l1 == 0 {
		goto f
	}
	c = l1
	f = 0
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = 2
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	switch g {
	case 0:
		goto h
	default:
	case 2:
		goto i
	case 3:
		d = o
		goto b
	case 4:
		goto j
	case 5:
		goto k
	case 7:
		goto l
	case 8:
		goto m
	case 9:
		goto n
	case 11, 13:
		goto o
	case 15, 16:
		goto p
	case 17:
		goto q
	case 18:
		goto r
	case 19:
		goto s
	}
	aX = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	aY = Fn5736(m, l0, aX, g)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	d = aY
b:
	C = *(*int32)(unsafe.Add(a, uint32(c)+32))
	switch l2 - 2 {
	case 0:
		goto t
	default:
	case 6:
		e = 1
		goto c
	case 15:
		goto u
	case 16:
		goto v
	case 17:
		goto w
	}
	n = -1
	if base.B2i32(f == n)|base.B2i32(d == n) != 0 {
		e = n
		goto c
	}
	if f == 0 {
		goto x
	}
	if d == 0 {
		goto y
	}
	L = -1
	N = 2
	if d == N {
		goto z
	}
	O = L
A:
	if f != 2 {
		goto B
	}
	P = O
C:
	e = P
c:
	if C != 0 {
		c = C
		f = e
		goto g
	}
	m.StepsLeft = b
	return e
f:
	m.StepsLeft = b
	return 0
q:
	m.StepsLeft = b - 1
	Fn5737(m, l0, c)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aU = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	aV = Fn5736(m, l0, aT, aU)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	d = aV
	goto b
h:
	d = 0
	goto b
l:
	aP = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	aQ = Fn5736(m, l0, aP, 7)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	d = 1
	goto b
k:
	aM = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	aN = Fn5736(m, l0, aM, 5)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	d = 1
	goto b
i:
	aI = *(*int32)(unsafe.Add(a, uint32(c)+24))
	A = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if A != 0 {
		goto D
	}
E:
	B = 0
F:
	m.StepsLeft = b - 1
	aK = Fn5734(m, l0, aI, B, 2)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	d = aK
	goto b
s:
	aF = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	aG = Fn5736(m, l0, aF, 19)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	d = aG
	goto b
r:
	aB = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	aC = Fn5736(m, l0, aB, 18)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5735(m, l0, c)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	d = aC
	goto b
m:
	ay = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	az = Fn5786(m, l0, ay, 8)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	d = az
	goto b
p:
	aw = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	x = Fn5785(m, l0, aw, g)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if x != 0 {
		goto G
	}
	y = 0
H:
	if x == 2 {
		goto I
	}
	z = y
J:
	d = z
	goto b
n:
	an = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if an != 0 {
		goto d
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if ao != 0 {
		goto d
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if ap == 0 {
		goto K
	}
	w = 0
	m.StepsLeft = b - 1
	Fn5723(m, l0, u, 1056, 8965519, w, w)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
d:
	as = *(*int32)(unsafe.Add(a, uint32(c)+24))
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	au = Fn5784(m, l0, as, at)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	d = 0
	goto b
j:
	m.StepsLeft = b - 1
	Fn5735(m, l0, c)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)+36))
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	ab = Fn5736(m, l0, Z, aa)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab != 0 {
		goto L
	}
M:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	ai = Fn5736(m, l0, ag, ah)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai != -1 {
		d = o
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)+4))
	al = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	Fn5723(m, l0, ak, 1016, 8965731, al, 0)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	d = -1
	goto b
o:
	Q = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if Q != 0 {
		goto e
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if g == 13 {
		goto N
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if r != 0 {
		goto O
	}
	s = 8599186
P:
	m.StepsLeft = b - 1
	Fn5723(m, l0, p, 1101, 8963181, s, 0)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
e:
	h = int32(*(*int16)(unsafe.Add(a, uint32(c)+48)))
	if -3 <= h {
		goto Q
	}
	if h == -4 {
		d = 2
		goto b
	}
	d = base.I32_extend16_s(h + 15)
	goto b
N:
	q = 0
	m.StepsLeft = b - 1
	Fn5723(m, l0, p, 1101, 8959816, q, q)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R == 0 {
		goto e
	}
a:
	m.StepsLeft = b
	return 0
O:
	s = r
	goto P
Q:
	T = 65532
	*(*uint16)(unsafe.Add(a, uint32(c)+48)) = uint16(T)
	U = *(*int32)(unsafe.Add(a, uint32(c)+24))
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	t = Fn5736(m, l0, U, V)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = t - 15
	*(*uint16)(unsafe.Add(a, uint32(c)+48)) = uint16(X)
	d = t
	goto b
L:
	ad = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	Fn5723(m, l0, ad, 1015, 8965768, ae, 0)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto M
K:
	v = 0
	m.StepsLeft = b - 1
	Fn5723(m, l0, u, 1000, 8965467, v, v)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto d
G:
	y = -1
	goto H
I:
	z = 2
	goto J
D:
	aJ = *(*int32)(unsafe.Add(a, uint32(A)))
	if aJ == 5 {
		B = 8
		goto F
	}
	goto E
t:
	J = -1
	if d == J {
		goto R
	}
	K = 1
S:
	e = K
	goto c
u:
	j = -1
	if base.B2i32(f == j)|base.B2i32(d == j) != 0 {
		e = j
		goto c
	}
	k = 1
	if base.B2i32(f == k)|base.B2i32(d == k) != 0 {
		e = k
		goto c
	}
	l = 2
	if d == l {
		goto T
	}
	H = 0
U:
	if f == 2 {
		goto V
	}
	I = H
W:
	e = I
	goto c
w:
	e = f
	goto c
v:
	i = -1
	if base.B2i32(f == i)|base.B2i32(d == i) != 0 {
		e = i
		goto c
	}
	if f == 0 {
		goto X
	}
	if d == 0 {
		goto Y
	}
	D = -1
	E = 2
	if d == E {
		goto Z
	}
	F = D
aa:
	if f != 2 {
		goto ab
	}
	G = F
ac:
	e = G
	goto c
X:
	e = d
	goto c
Y:
	e = f
	goto c
Z:
	F = E
	goto aa
ab:
	G = D
	goto ac
T:
	H = l
	goto U
V:
	I = l
	goto W
R:
	K = J
	goto S
x:
	e = d
	goto c
y:
	e = f
	goto c
z:
	O = N
	goto A
B:
	P = L
	goto C
}
func Fn5749(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, f, l, s, t, u, d, n, o, p, e, g, v, w, x, q int32
	var y, h, i, r, j, k, z int32
	c = l1
	f = 0
	l = 1
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	s = *(*int32)(unsafe.Add(b, uint32(c)))
	if s == 9 {
		goto d
	}
	o = *(*int32)(unsafe.Add(b, uint32(c)+32))
	if o != 0 {
		c = o
		l = 0
		goto b
	}
	p = f
e:
	e = l1
	g = p
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	v = *(*int32)(unsafe.Add(b, uint32(e)))
	if v != 9 {
		goto g
	}
	i = g
h:
	r = *(*int32)(unsafe.Add(b, uint32(e)+32))
	if r != 0 {
		e = r
		g = i
		goto f
	}
	j = i
c:
	m.StepsLeft = a
	return j
i:
	k = 0
	m.StepsLeft = a - 1
	Fn5742(m, l0, 6, k, k, k)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	m.StepsLeft = a
	return -1
d:
	m.StepsLeft = a - 1
	t = Fn5778(m, l0, c)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t != 0 {
		goto j
	}
	d = f
k:
	n = *(*int32)(unsafe.Add(b, uint32(c)+32))
	if n != 0 {
		c = n
		f = d
		goto b
	}
	if l != 0 {
		j = d
		goto c
	}
	p = d
	goto e
a:
	m.StepsLeft = a
	return 0
j:
	d = -1
	goto k
g:
	w = *(*int32)(unsafe.Add(b, uint32(l0)+60))
	if w == 0 {
		goto l
	}
m:
	m.StepsLeft = a - 1
	q = Fn5755(m, l0, e)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if q < 0 {
		goto n
	}
	h = g
o:
	if q == -1 {
		j = h
		goto c
	}
	i = h
	goto h
l:
	x = *(*int32)(unsafe.Add(b, uint32(l0)+64))
	if x == 0 {
		goto i
	}
	goto m
n:
	h = -1
	goto o
}
func Fn5755(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, z, X, Y, c, A, Z, aa, ab, n, ac, B, ad, ae, o, af int32
	var ag, ah, ai, C, q, f, d, r, s, aj, ak, al, am, t, an, ao int32
	var i, h, ap, aq, ar, D, as, E, u, F, G, at, au, av, aw, H int32
	var v, ax, I, J, w, K, ay, az, aA, aB, L, aC, p, aD, N, x int32
	var O, P, aE, aF, aG, Q, y, aH, R, S, aI, g, e, T, aJ, aK int32
	var aL, aM, aN, aO, U, V, aP, k, W, aQ, aR, j int32
	_, _, _ = ap, av, aA
	l = 0
	z = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if z == l {
		goto d
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if X == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn5751(m, l0, z)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 0
d:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if c != 0 {
		goto i
	}
j:
	m.StepsLeft = b - 1
	n = Fn5756(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if B != 0 {
		goto k
	}
l:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if o == 0 {
		j = n
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(o)))
	if af != 1 {
		j = n
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, uint32(o)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = ah
	m.StepsLeft = b - 1
	Fn5753(m, l0, o)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+64)) = 0
		m.StepsLeft = b
		return n
	}
a:
	m.StepsLeft = b
	return 0
b:
	m.StepsLeft = b
	return j
m:
	C = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = C
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = q | 1
	if A <= C {
		goto n
	}
	f = l
	d = l
	r = l
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = s
	aj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(aj+r<<2)))
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = ak
	m.StepsLeft = b - 1
	al = Fn5756(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if t == 0 {
		i = s
		goto e
	}
	an = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if an == 0 {
		goto p
	}
	m.StepsLeft = b - 1
	Fn5751(m, l0, t)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 0
	i = s
e:
	if al == 0 {
		goto q
	}
	if i != 0 {
		goto r
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if p == 0 {
		g = f
		e = d
		goto c
	}
	aD = *(*int32)(unsafe.Add(a, uint32(p)))
	if 0 < aD {
		goto s
	}
	R = p
t:
	S = R
u:
	m.StepsLeft = b - 1
	Fn5753(m, l0, S)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = 0
	g = f
	e = d
c:
	T = r + 1
	aJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if T < aJ {
		f = g
		d = e
		r = T
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = q
	if g != 0 {
		goto v
	}
	if 2 <= e {
		goto w
	}
	if e != 1 {
		goto f
	}
	aL = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = aM
	m.StepsLeft = b - 1
	Fn5753(m, l0, c)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
g:
	k = 0
h:
	W = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if W == 0 {
		j = k
		goto b
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if aQ == 0 {
		j = k
		goto b
	}
	m.StepsLeft = b - 1
	Fn5751(m, l0, W)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 0
	j = k
	goto b
i:
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if A != 1 {
		goto m
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = aa
	m.StepsLeft = b - 1
	Fn5753(m, l0, c)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = 0
	goto j
k:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if ad == 0 {
		j = n
		goto b
	}
	m.StepsLeft = b - 1
	Fn5751(m, l0, B)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 0
	goto l
f:
	m.StepsLeft = b - 1
	Fn5753(m, l0, c)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	U = -1
	V = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if V == 0 {
		k = U
		goto h
	}
	m.StepsLeft = b - 1
	Fn5753(m, l0, V)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = 0
	k = U
	goto h
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = q
	goto f
p:
	i = t
	goto e
q:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if h == 0 {
		goto x
	}
	if f != 0 {
		goto y
	}
	J = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = J
	if d <= J {
		goto z
	}
	w = 0
	K = d
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c)+8))
	az = *(*int32)(unsafe.Add(a, uint32(ay+w)))
	m.StepsLeft = b - 1
	aA = Fn5757(m, l0, h, az)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	L = K - 1
	if L != 0 {
		w = w + 4
		K = L
		goto A
	}
	g = h
	e = d
	goto c
x:
	if f == 0 {
		ar = *(*int32)(unsafe.Add(a, uint32(c)+8))
		*(*int32)(unsafe.Add(a, uint32(ar+d<<2))) = i
		D = 0
		*(*int32)(unsafe.Add(a, uint32(l0)+60)) = D
		g = D
		e = d + 1
		goto c
	}
	m.StepsLeft = b - 1
	ap = Fn5757(m, l0, f, i)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 0
	g = f
	e = d
	goto c
y:
	as = *(*int32)(unsafe.Add(a, uint32(h)))
	if 0 < as {
		goto B
	}
	I = h
C:
	S = I
	goto u
B:
	E = 0
	u = E
	F = h
	G = E
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	at = *(*int32)(unsafe.Add(a, uint32(F)+8))
	au = *(*int32)(unsafe.Add(a, uint32(at+u)))
	m.StepsLeft = b - 1
	av = Fn5757(m, l0, f, au)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	H = G + 1
	v = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	ax = *(*int32)(unsafe.Add(a, uint32(v)))
	if H < ax {
		u = u + 4
		F = v
		G = H
		goto D
	}
	I = v
	goto C
z:
	g = h
	e = d
	goto c
r:
	m.StepsLeft = b - 1
	Fn5751(m, l0, i)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 0
	g = f
	e = d
	goto c
s:
	N = 0
	x = N
	O = p
	P = N
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aE = *(*int32)(unsafe.Add(a, uint32(O)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(aE+x)))
	m.StepsLeft = b - 1
	Fn5751(m, l0, aF)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	Q = P + 1
	y = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	aH = *(*int32)(unsafe.Add(a, uint32(y)))
	if Q < aH {
		x = x + 4
		O = y
		P = Q
		goto E
	}
	R = y
	goto t
v:
	m.StepsLeft = b - 1
	Fn5753(m, l0, c)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = g
	goto g
w:
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = c
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	goto g
}
func Fn5756(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, bU, mN, k, mO, g, mP, fg, mQ, az, X, mR, mS, mT, mU, aA int32
	var fh, fi, mV, H, fj, fk, fl, fm, bV, bW, mW, fn, bX, mX, mY, mZ int32
	var fo, m0, fp, m1, m2, m3, m4, m5, m6, m7, m8, m9, na, l, fq, bY int32
	var p, nb, fr, t, fs, ft, nc, fu, bZ, nd, fv, aB, fw, ne, fx, nf int32
	var ng, nh, fy, fz, ni, b0, fA, u, fB, fC, nj, fD, b1, nk, fE, aC int32
	var Y, nl, Z, nm, fF, fG, nn, aa, no, fH, fI, v, fJ, fK, np, fL int32
	var b2, nq, fM, w, e, ab, nr, j, ns, nt, nu, aD, nv, aE, nw, fN int32
	var fO, fP, fQ, fR, fS, fT, b3, b4, fU, fV, fW, fX, fY, b5, fZ, f0 int32
	var b6, b7, b8, f1, nx, ny, nz, aF, q, f2, aG, aH, nA, aI, nB, f3 int32
	var f4, f5, f6, f7, f8, f9, b9, ca, ga, gb, gc, gd, aJ, cb, ge, gf int32
	var gg, gh, cc, cd, gi, gj, ce, cf, cg, gk, gl, ch, ci, cj, gm, nC int32
	var nD, nE, ac, aK, nF, nG, aL, ck, nH, aM, nI, gn, gp, gq, gr, gs int32
	var gt, gu, cl, cm, gv, gw, gx, gy, aN, cn, gz, gA, gB, gC, co, cp int32
	var gD, gE, cq, cr, cs, gF, gG, ct, cu, cv, gH, nJ, nK, nL, aO, ad int32
	var nM, aP, nN, gI, gJ, gK, gL, gM, gN, gO, cw, cx, gP, gQ, gR, gS int32
	var gT, cy, gU, gV, cz, cA, cB, gW, nO, nP, nQ, aQ, cC, aR, nR, aS int32
	var nS, aT, nT, gX, gY, gZ, g0, g1, g2, g3, cD, cE, g4, g5, g6, g7 int32
	var g8, cF, g9, ha, cG, cH, cI, hb, nU, nV, nW, aU, cJ, cK, cL, nX int32
	var cM, nY, nZ, cN, hc, cO, aV, hd, n0, n1, n2, n3, he, hf, aW, hg int32
	var hh, hi, ae, n4, hj, cP, hk, aX, cQ, hl, n5, n6, n7, hm, hn, ho int32
	var I, hp, hq, hr, aY, cR, x, hs, ht, n8, hu, cS, n9, hv, af, ag int32
	var ah, oa, aZ, a0, a1, r, hw, cT, hx, cU, ob, cV, oc, od, hy, cW int32
	var oe, cX, of, og, oh, oi, cY, hz, y, hA, hB, oj, hC, cZ, ok, hD int32
	var J, ol, c0, c1, hE, om, c2, hF, c3, c4, hG, on, hH, a2, c5, oo int32
	var op, a3, hI, oq, or, hJ, hK, c6, K, a4, z, a5, c7, hL, A, hM int32
	var hN, os, hO, c8, ot, hP, L, hQ, a6, a7, c9, hR, da, a8, hS, hT int32
	var hU, ai, a9, aj, hV, hW, db, ou, N, hX, hY, ov, ow, hZ, h0, h1 int32
	var ox, dc, h2, h3, dd, h4, h5, oy, oz, oA, h6, de, oB, h7, oC, h8 int32
	var df, oD, h9, ia, oE, ba, dg, ib, ic, oF, bb, bc, dh, oG, bd, oH int32
	var di, id, ie, dj, be, oI, oJ, oK, oL, oM, oN, dk, oO, ig, ih, dl int32
	var oP, oQ, ii, oR, bf, ij, ik, oS, dm, oT, B, il, im, oU, in, dn int32
	var oV, io, o, ip, oW, h, iq, oX, s, ir, bg, bh, oY, bi, oZ, is int32
	var it, iu, iv, iw, ix, iy, do, dp, iz, iA, iB, iC, bj, dq, iD, iE int32
	var iF, iG, dr, ds, iH, iI, dt, du, dv, iJ, iK, dw, dx, dy, iL, o0 int32
	var o1, o2, ak, o3, o4, bk, dz, o5, bl, o6, iM, iN, iO, iP, iQ, iR int32
	var iS, dA, dB, iT, iU, iV, iW, bm, dC, iX, iY, iZ, i0, dD, dE, i1 int32
	var i2, dF, dG, dH, i3, i4, dI, dJ, dK, i5, o7, o8, o9, bn, al, pa int32
	var bo, pb, i6, i7, i8, i9, ja, jb, jc, dL, dM, jd, je, jf, jg, jh int32
	var dN, ji, jj, dO, dP, dQ, jk, pc, pd, pe, bp, dR, am, an, pf, bq int32
	var pg, jl, jm, jn, jo, jp, jq, jr, dS, dT, js, jt, ju, jv, jw, dU int32
	var jx, jy, dV, dW, dX, jz, ph, pi, pj, ao, pk, jA, pl, dY, pm, pn int32
	var br, jB, jC, bs, dZ, d0, po, bt, pp, pq, pr, O, jD, ps, pt, bu int32
	var pu, jE, d1, jF, jG, pv, pw, px, py, jH, d2, pz, jI, pA, pB, pC int32
	var P, jJ, pD, jK, pE, pF, pG, jL, jM, d3, jN, pH, pI, jO, pJ, d4 int32
	var jP, pK, pL, i, pM, jQ, jR, pN, jS, d5, jT, jU, pO, pP, pQ, pR int32
	var pS, pT, jV, jW, pU, jX, pV, d6, pW, pX, pY, pZ, p0, jY, C, Q int32
	var p1, p2, jZ, d7, D, p3, j0, j1, d8, j2, j3, p4, j4, p5, d9, j5 int32
	var p6, j6, p7, p8, j7, j8, bv, p9, j9, ea, ka, kb, kc, qa, qb, qc int32
	var qd, eb, kd, ec, qe, ke, kf, qf, kg, qg, ed, qh, kh, qi, R, ki int32
	var qj, kj, ee, kk, qk, ql, kl, qm, ef, km, kn, ko, qn, qo, bw, eg int32
	var qp, kp, eh, kq, kr, ks, qq, qr, qs, qt, ei, kt, ej, qu, ek, ku int32
	var qv, kv, el, kw, kx, bx, S, qw, ky, qx, qy, qz, qA, qB, qC, kz int32
	var ap, qD, em, kA, qE, qF, qG, qH, qI, qJ, kB, qK, kC, qL, en, qM int32
	var qN, qO, eo, qP, by, T, bz, qQ, kD, ep, kE, qR, qS, kF, qT, eq int32
	var kG, kH, qU, qV, er, qW, qX, kI, qY, qZ, q0, q1, q2, q3, q4, q5 int32
	var q6, q7, kJ, q8, es, q9, kK, ra, rb, rc, et, E, kL, kM, rd, kN int32
	var eu, re, kO, f, rf, kP, rg, kQ, rh, ri, rj, ev, rk, kR, rl, rm int32
	var rn, kS, F, kT, kU, ro, kV, ew, rp, kW, bA, kX, bB, kY, ex, ey int32
	var ez, eA, kZ, rq, k0, aq, k1, rr, eB, k2, eC, eD, eE, eF, k3, rs int32
	var k4, ar, rt, ru, k5, bC, k6, k7, rv, k8, eG, U, rw, k9, rx, ry int32
	var la, rz, rA, lb, rB, eH, rC, rD, lc, rE, rF, ld, rG, le, bD, lf int32
	var eI, eJ, eK, eL, lg, rH, lh, as, li, rI, lj, eM, eN, eO, eP, eQ int32
	var lk, rJ, ll, at, rK, rL, lm, bE, ln, rM, lo, eR, V, rN, lp, rO int32
	var rP, lq, rQ, rR, lr, rS, eS, bF, ls, lt, rT, lu, rU, rV, bG, eT int32
	var lv, rW, rX, rY, lw, rZ, au, r0, eU, r1, lx, ly, lz, lA, W, r2 int32
	var lB, n, r3, r4, lC, r5, lD, eV, r6, lE, lF, r7, r8, r9, lG, lH int32
	var sa, sb, sc, sd, se, lI, lJ, lK, sf, lL, sg, lM, lN, sh, si, lO int32
	var sj, sk, sl, sm, sn, so, sp, eW, sq, lP, sr, bH, eX, ss, eY, lQ int32
	var lR, st, lS, su, sv, lT, lU, sw, sx, sy, lV, eZ, sz, lW, e0, lX int32
	var lY, sA, sB, sC, lZ, e1, sD, l2, sE, bI, bJ, e2, e3, l3, sF, sG int32
	var l4, sH, e4, l5, l6, sI, e5, sJ, e6, sK, sL, l7, sM, sN, l8, sO int32
	var av, e7, sP, e8, l9, ma, sQ, sR, sS, sT, mb, mc, sU, sV, sW, md int32
	var e9, sX, sY, bK, me, mf, sZ, s0, fa, mg, mh, s1, mi, s2, bL, mj int32
	var mk, s3, s4, fb, fc, s5, bM, bN, bO, ml, G, mm, mn, s6, mo, fd int32
	var s7, mp, bP, s8, mq, s9, ta, aw, mr, ms, bQ, ax, tb, tc, td, te int32
	var bR, mt, mu, tf, fe, tg, th, mv, ti, tj, tk, mw, tl, mx, tm, tn int32
	var to, my, tp, tq, tr, ts, bS, ay, tt, tu, tv, tw, bT, mz, mA, tx int32
	var ff, mB, ty, mC, tz, mD, tA, tB, mE, tC, mF, tD, tE, tF, mG, tG int32
	var tH, tI, mH, mI, tJ, mJ, tK, tL, mK, mL, mM, tM, c, tN int32
	var tO, tP int64
	_, _, _, _, _, _, _, _, _ = ps, px, pS, pZ, qB, qI, qU, q0, q4
	d = 0
	if l1 == d {
		goto aR
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if k != 0 {
		goto aS
	}
	g = d
aT:
	mP = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	fg = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = mP + fg
	mQ = *(*int32)(unsafe.Add(a, uint32(l1)))
	switch mQ + fg {
	case 0, 12, 13, 14, 21:
		goto aU
	default:
		c = d
	case 2, 3, 7:
		goto aV
	case 4:
		goto aW
	case 5:
		goto aX
	case 6:
		goto aY
	case 8:
		goto aZ
	case 9:
		goto a0
	case 10:
		goto a1
	case 11, 19:
		goto a2
	case 15:
		goto a3
	case 16:
		goto x
	case 17:
		goto a4
	case 18:
		goto a5
	case 20:
		goto a6
	}
b:
	tN = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = tN - 1
	m.StepsLeft = b
	return c
aR:
	bU = 0
	m.StepsLeft = b - 1
	Fn5742(m, l0, 7, bU, bU, bU)
	a = m.M
	b = m.StepsLeft
	mN = m.ExcPending
	if mN == 0 {
		m.StepsLeft = b
		return -1
	}
a:
	m.StepsLeft = b
	return 0
aS:
	mO = *(*int32)(unsafe.Add(a, uint32(k)+4))
	g = mO
	goto aT
c:
	mH = 0
	if l0 != 0 {
		goto a7
	}
	mK = mH
	mL = mH
	mM = d
a8:
	m.StepsLeft = b - 1
	Fn5520(m, mK, mM, mL, 19, 0)
	a = m.M
	b = m.StepsLeft
	tM = m.ExcPending
	if tM != 0 {
		goto a
	}
	c = -1
	goto b
aZ:
	if g != 0 {
		goto a9
	}
ba:
	m.StepsLeft = b - 1
	mA = Fn5058(m, 8993003)
	a = m.M
	b = m.StepsLeft
	tx = m.ExcPending
	if tx != 0 {
		goto a
	}
	if mA == 0 {
		goto c
	}
	ff = mA
bb:
	mB = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	ty = *(*int32)(unsafe.Add(a, uint32(mB)+20))
	*(*int32)(unsafe.Add(a, uint32(mB)+20)) = ff
	m.StepsLeft = b - 1
	mC = Fn5780(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	tz = m.ExcPending
	if tz != 0 {
		goto a
	}
	mD = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	*(*int32)(unsafe.Add(a, uint32(mD)+20)) = ty
	switch mC + 1 {
	case 0:
		goto bc
	case 1:
		goto bd
	default:
	}
ai:
	tH = *(*int32)(unsafe.Add(a, _consts[27]))
	m.StepsLeft = b - 1
	m.T0[tH].(func(*base.Module, int32))(m, ff)
	a = m.M
	b = m.StepsLeft
	tI = m.ExcPending
	if tI != 0 {
		goto a
	}
	c = mC
	goto b
aY:
	if g != 0 {
		goto be
	}
bf:
	m.StepsLeft = b - 1
	mu = Fn5058(m, 8993003)
	a = m.M
	b = m.StepsLeft
	tf = m.ExcPending
	if tf != 0 {
		goto a
	}
	if mu == 0 {
		goto c
	}
	fe = mu
bg:
	tg = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	th = *(*int32)(unsafe.Add(a, uint32(tg)+4))
	m.StepsLeft = b - 1
	mv = Fn5781(m, l0, fe, l1, th)
	a = m.M
	b = m.StepsLeft
	ti = m.ExcPending
	if ti != 0 {
		goto a
	}
	switch mv + 1 {
	case 0:
		goto bh
	case 1:
		goto bi
	default:
	}
aj:
	tr = *(*int32)(unsafe.Add(a, _consts[27]))
	m.StepsLeft = b - 1
	m.T0[tr].(func(*base.Module, int32))(m, fe)
	a = m.M
	b = m.StepsLeft
	ts = m.ExcPending
	if ts != 0 {
		goto a
	}
	c = mv
	goto b
aW:
	if g != 0 {
		goto bj
	}
bk:
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = 0
	c = d
	goto b
aX:
	et = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if g != 0 {
		goto bl
	}
bm:
	f = 0
y:
	if f == 0 {
		goto bn
	}
	rj = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if rj != 1 {
		goto bo
	}
	rn = *(*int32)(unsafe.Add(a, uint32(f)+52))
	if l1 == rn {
		goto bp
	}
	m.StepsLeft = b - 1
	rC = Fn5777(m, l0, l1, f)
	a = m.M
	b = m.StepsLeft
	rD = m.ExcPending
	if rD != 0 {
		goto a
	}
	if rC <= 0 {
		goto bq
	}
	ld = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if ld == 0 {
		goto e
	}
	if et < ld {
		goto br
	}
bs:
	le = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if le == 0 {
		goto e
	}
	bD = le
bt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lf = *(*int32)(unsafe.Add(a, uint32(bD)))
	if lf == 13 {
		goto bu
	}
	lj = bD
	eM = lf
bv:
	if eM == 19 {
		goto bw
	}
	lm = eM
bx:
	if lm&-2 != 22 {
		goto e
	}
ak:
	bE = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if bE <= 0 {
		goto by
	}
	ln = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = bE - ln
	rM = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	lo = rM + bE*24
	if bE != ln {
		goto bz
	}
	eR = 0
bA:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = eR
	V = lo - 24
	rN = int32(*(*uint8)(unsafe.Add(a, uint32(V)+4)))
	if rN&1 != 0 {
		goto bB
	}
	eS = eR
bC:
	if eS != 0 {
		bD = eS
		goto bt
	}
e:
	bF = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if bF&4 != 0 {
		goto bD
	}
bE:
	ls = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	m.StepsLeft = b - 1
	lt = Fn5748(m, l0, f)
	a = m.M
	b = m.StepsLeft
	rT = m.ExcPending
	if rT != 0 {
		goto a
	}
	if lt == 0 {
		goto bF
	}
	bG = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = lt
	eT = 0
	lv = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if lv == eT {
		au = eT
		goto al
	}
	m.StepsLeft = b - 1
	rW = Fn5749(m, l0, lv)
	a = m.M
	b = m.StepsLeft
	rX = m.ExcPending
	if rX != 0 {
		goto a
	}
	if rW == 0 {
		au = eT
		goto al
	}
	rY = *(*int32)(unsafe.Add(a, uint32(f)+8))
	lw = 0
	m.StepsLeft = b - 1
	Fn5742(m, l0, 24, rY, lw, lw)
	a = m.M
	b = m.StepsLeft
	rZ = m.ExcPending
	if rZ != 0 {
		goto a
	}
	au = -1
al:
	r0 = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	if r0 != 0 {
		goto bG
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if e2 == 0 {
		av = au
		goto am
	}
	if e2 != 0 {
		goto bH
	}
	l6 = 0
	m.StepsLeft = b - 1
	Fn5742(m, l0, 37, 8424985, l6, l6)
	a = m.M
	b = m.StepsLeft
	sI = m.ExcPending
	if sI != 0 {
		goto a
	}
	e6 = -1
an:
	if e6 == 0 {
		av = au
		goto am
	}
	sK = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if sK == 0 {
		goto bI
	}
	sN = *(*int32)(unsafe.Add(a, uint32(f)+8))
	l8 = 0
	m.StepsLeft = b - 1
	Fn5742(m, l0, 25, sN, l8, l8)
	a = m.M
	b = m.StepsLeft
	sO = m.ExcPending
	if sO != 0 {
		goto a
	}
bJ:
	av = -1
am:
	e7 = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if e7 != 0 {
		goto bK
	}
	mj = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if av == 0 {
		mk = mj
		goto ao
	}
	fb = mj
	fc = -1
ap:
	m.StepsLeft = b - 1
	Fn5751(m, l0, fb)
	a = m.M
	b = m.StepsLeft
	s5 = m.ExcPending
	if s5 != 0 {
		goto a
	}
	bM = fc
aq:
	if bM != 0 {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(f)+52)) = l1
	bN = 0
	bO = 1
z:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = bG
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = bF
	if bG != 0 {
		goto bM
	}
bN:
	if bO == 0 {
		goto bO
	}
	mq = 0
	s9 = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if s9 <= ls {
		c = mq
		goto b
	}
	m.StepsLeft = b - 1
	Fn5759(m, l0, ls)
	a = m.M
	b = m.StepsLeft
	ta = m.ExcPending
	if ta != 0 {
		goto a
	}
	c = mq
	goto b
a3:
	by = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = by | 1
	T = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	m.StepsLeft = b - 1
	bz = Fn5782(m, l0, k)
	a = m.M
	b = m.StepsLeft
	qQ = m.ExcPending
	if qQ != 0 {
		goto a
	}
	kD = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if kD != 0 {
		goto bP
	}
	kJ = 0
	m.StepsLeft = b - 1
	Fn5742(m, l0, 37, 8424985, kJ, kJ)
	a = m.M
	b = m.StepsLeft
	q8 = m.ExcPending
	if q8 != 0 {
		goto a
	}
ar:
	kK = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if kK != 0 {
		goto bQ
	}
bR:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = by
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = bz
	rb = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if rb <= T {
		c = d
		goto b
	}
	m.StepsLeft = b - 1
	Fn5759(m, l0, T)
	a = m.M
	b = m.StepsLeft
	rc = m.ExcPending
	if rc != 0 {
		goto a
	}
	c = d
	goto b
A:
	jY = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = jY | 1
	C = 0
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if Q != 0 {
		goto bS
	}
	kj = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if kj == 0 {
		goto bT
	}
	ee = kj
	kk = 0
bU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qk = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if qk == 0 {
		goto bV
	}
bW:
	m.StepsLeft = b - 1
	kl = Fn5755(m, l0, ee)
	a = m.M
	b = m.StepsLeft
	qm = m.ExcPending
	if qm != 0 {
		goto a
	}
	if kl < 0 {
		goto bX
	}
	ef = kk
bY:
	if kl != -1 {
		goto bZ
	}
b0:
	if ef != 0 {
		goto B
	}
	kn = *(*int32)(unsafe.Add(a, uint32(i)))
	ko = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if ko != 0 {
		goto b1
	}
	bw = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if bw == 0 {
		goto C
	}
	eg = 0
	qp = *(*int32)(unsafe.Add(a, uint32(bw)))
	if eg < qp {
		goto b2
	}
	ek = bw
	ku = eg
b3:
	if C == 0 {
		goto b4
	}
	m.StepsLeft = b - 1
	Fn5753(m, l0, ek)
	a = m.M
	b = m.StepsLeft
	qv = m.ExcPending
	if qv != 0 {
		goto a
	}
	kv = C
b5:
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = 0
	el = kv
	kw = ku
	kx = kn
b6:
	if kw == 0 {
		eo = el
		goto D
	}
	bx = el
	S = kx
b7:
	qw = *(*int32)(unsafe.Add(a, uint32(i)))
	ky = qw - S
	if ky == 1 {
		goto b8
	}
	if bx == 0 {
		goto b9
	}
	ap = bx
ca:
	*(*int32)(unsafe.Add(a, uint32(ap))) = 0
	qD = *(*int32)(unsafe.Add(a, uint32(i)))
	if S < qD {
		goto cb
	}
cc:
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = ap
	C = ap
	goto as
cd:
	m.StepsLeft = b - 1
	pX = Fn5782(m, l0, jQ)
	a = m.M
	b = m.StepsLeft
	pY = m.ExcPending
	if pY != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	pZ = Fn5757(m, l0, i, pX)
	a = m.M
	b = m.StepsLeft
	p0 = m.ExcPending
	if p0 != 0 {
		goto a
	}
	goto A
ce:
	d6 = 0
	m.StepsLeft = b - 1
	Fn5742(m, l0, 6, d6, d6, d6)
	a = m.M
	b = m.StepsLeft
	pW = m.ExcPending
	if pW != 0 {
		goto a
	}
	c = -1
	goto b
cf:
	jX = 0
	m.StepsLeft = b - 1
	Fn5742(m, l0, 37, 8424985, jX, jX)
	a = m.M
	b = m.StepsLeft
	pV = m.ExcPending
	if pV != 0 {
		goto a
	}
	c = -1
	goto b
x:
	m.StepsLeft = b - 1
	i = Fn5758(m, l0, 1)
	a = m.M
	b = m.StepsLeft
	pM = m.ExcPending
	if pM != 0 {
		goto a
	}
	if i == 0 {
		goto cg
	}
	jQ = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if jQ != 0 {
		goto cd
	}
	jR = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	pN = *(*int32)(unsafe.Add(a, uint32(jR)))
	if pN <= 0 {
		goto A
	}
	jS = 0
	d5 = jS
	jT = jR
	jU = jS
ch:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pO = *(*int32)(unsafe.Add(a, uint32(jT)+8))
	pP = *(*int32)(unsafe.Add(a, uint32(pO+d5)))
	m.StepsLeft = b - 1
	pQ = Fn5782(m, l0, pP)
	a = m.M
	b = m.StepsLeft
	pR = m.ExcPending
	if pR != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	pS = Fn5757(m, l0, i, pQ)
	a = m.M
	b = m.StepsLeft
	pT = m.ExcPending
	if pT != 0 {
		goto a
	}
	jV = jU + 1
	jW = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	pU = *(*int32)(unsafe.Add(a, uint32(jW)))
	if jV < pU {
		d5 = d5 + 4
		jT = jW
		jU = jV
		goto ch
	}
	goto A
a4:
	jL = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if jL == 0 {
		goto cf
	}
	jM = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	d3 = jL
	jN = 0
ci:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pH = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if pH == 0 {
		goto cj
	}
ck:
	m.StepsLeft = b - 1
	jO = Fn5755(m, l0, d3)
	a = m.M
	b = m.StepsLeft
	pJ = m.ExcPending
	if pJ != 0 {
		goto a
	}
	if jO < 0 {
		goto cl
	}
	d4 = jN
cm:
	if jO != -1 {
		goto cn
	}
co:
	if d4 != 0 {
		goto cp
	}
	pK = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if pK <= jM {
		goto x
	}
	m.StepsLeft = b - 1
	Fn5759(m, l0, jM)
	a = m.M
	b = m.StepsLeft
	pL = m.ExcPending
	if pL != 0 {
		goto a
	}
	goto x
a5:
	if g != 0 {
		goto cq
	}
cr:
	o = 0
E:
	ip = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	oW = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+50)))
	if oW&16 == 0 {
		goto at
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	iq = 0
	if base.B2i32(h == iq)|base.B2i32(o == iq) != 0 {
		goto at
	}
	oX = *(*int32)(unsafe.Add(a, uint32(o)+4))
	switch oX - 1 {
	case 0:
		goto cs
	default:
	case 2, 3:
		am = 8420205
		goto au
	}
ct:
	pk = *(*int32)(unsafe.Add(a, uint32(o)+8))
	jA = 0
	m.StepsLeft = b - 1
	Fn5742(m, l0, 38, pk, jA, jA)
	a = m.M
	b = m.StepsLeft
	pl = m.ExcPending
	if pl != 0 {
		goto a
	}
	c = -1
	goto b
a2:
	ig = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if ig != 0 {
		goto cu
	}
	ik = 0
	m.StepsLeft = b - 1
	Fn5742(m, l0, 37, 8424985, ik, ik)
	a = m.M
	b = m.StepsLeft
	oS = m.ExcPending
	if oS != 0 {
		goto a
	}
	c = -1
	goto b
a6:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if l != 0 {
		goto cv
	}
	dk = 0
	m.StepsLeft = b - 1
	Fn5742(m, l0, 10, dk, dk, dk)
	a = m.M
	b = m.StepsLeft
	oO = m.ExcPending
	if oO != 0 {
		goto a
	}
	c = -1
	goto b
a1:
	m.StepsLeft = b - 1
	m9 = Fn5778(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	na = m.ExcPending
	if na != 0 {
		goto a
	}
	c = m9
	goto b
aU:
	m6 = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	m.StepsLeft = b - 1
	m7 = Fn5755(m, l0, m6)
	a = m.M
	b = m.StepsLeft
	m8 = m.ExcPending
	if m8 != 0 {
		goto a
	}
	c = m7
	goto b
aV:
	c = -1
	goto b
a0:
	if g != 0 {
		goto cw
	}
cx:
	m.StepsLeft = b - 1
	fi = Fn5058(m, 8993003)
	a = m.M
	b = m.StepsLeft
	mV = m.ExcPending
	if mV != 0 {
		goto a
	}
	if fi == 0 {
		goto c
	}
	H = fi
cy:
	if H == 0 {
		goto cz
	}
	m.StepsLeft = b - 1
	fj = Fn18585(m, H)
	a = m.M
	b = m.StepsLeft
	fk = 0
	if fk < fj {
		goto cA
	}
	fl = fk
cB:
	fm = fl
cC:
	bV = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	tO = *(*int64)(unsafe.Add(a, uint32(bV)+20))
	*(*int32)(unsafe.Add(a, uint32(bV)+24)) = fm + H
	*(*int32)(unsafe.Add(a, uint32(bV)+20)) = H
	m.StepsLeft = b - 1
	bW = Fn5780(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	mW = m.ExcPending
	if mW != 0 {
		goto a
	}
	fn = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	*(*int64)(unsafe.Add(a, uint32(fn)+20)) = tO
	if bW != -1 {
		goto cD
	}
	bX = 0
	m.StepsLeft = b - 1
	Fn5742(m, l0, 33, bX, bX, bX)
	a = m.M
	b = m.StepsLeft
	mX = m.ExcPending
	if mX != 0 {
		goto a
	}
av:
	m4 = *(*int32)(unsafe.Add(a, _consts[27]))
	m.StepsLeft = b - 1
	m.T0[m4].(func(*base.Module, int32))(m, H)
	a = m.M
	b = m.StepsLeft
	m5 = m.ExcPending
	if m5 != 0 {
		goto a
	}
	c = bW
	goto b
cD:
	if bW|base.B2i32(g == 0) != 0 {
		goto av
	}
	m3 = *(*int32)(unsafe.Add(a, uint32(g)+24))
	*(*int32)(unsafe.Add(a, uint32(fn)+4)) = m3
	goto av
cE:
	mY = *(*int32)(unsafe.Add(a, uint32(g)+20))
	mZ = *(*int32)(unsafe.Add(a, uint32(mY)+8))
	fo = 0
	m.StepsLeft = b - 1
	Fn5742(m, l0, 30, mZ, fo, fo)
	a = m.M
	b = m.StepsLeft
	m0 = m.ExcPending
	if m0 != 0 {
		goto a
	}
	fp = -1
	if X == 0 {
		c = fp
		goto b
	}
	m1 = *(*int32)(unsafe.Add(a, _consts[27]))
	m.StepsLeft = b - 1
	m.T0[m1].(func(*base.Module, int32))(m, X)
	a = m.M
	b = m.StepsLeft
	m2 = m.ExcPending
	if m2 != 0 {
		goto a
	}
	c = fp
	goto b
cw:
	az = g
	X = 0
cF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mR = *(*int32)(unsafe.Add(a, uint32(az)+4))
	switch mR - 1 {
	case 0:
		goto cE
	default:
		aA = X
	case 2, 3:
		goto cG
	}
cH:
	fh = *(*int32)(unsafe.Add(a, uint32(az)+24))
	if fh != 0 {
		az = fh
		X = aA
		goto cF
	}
	if aA != 0 {
		H = aA
		goto cy
	}
	goto cx
cG:
	mS = *(*int32)(unsafe.Add(a, uint32(az)+40))
	m.StepsLeft = b - 1
	mT = Fn5072(m, X, mS)
	a = m.M
	b = m.StepsLeft
	mU = m.ExcPending
	if mU != 0 {
		goto a
	}
	aA = mT
	goto cH
cz:
	fm = 0
	goto cC
cA:
	fl = fj
	goto cB
cv:
	fq = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	bY = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	p = *(*int32)(unsafe.Add(a, uint32(l)))
	nb = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+50)))
	if nb&8 == 0 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = bY | 4
	if p != 2 {
		goto aw
	}
	if k != 0 {
		goto cI
	}
cJ:
	fw = *(*int32)(unsafe.Add(a, uint32(l)+12))
	ne = *(*int32)(unsafe.Add(a, uint32(fw)))
	fx = *(*int32)(unsafe.Add(a, uint32(ne)))
	nf = *(*int32)(unsafe.Add(a, uint32(fx)))
	if nf == 3 {
		goto cK
	}
	fy = fx
cL:
	m.StepsLeft = b - 1
	fz = Fn5755(m, l0, fy)
	a = m.M
	b = m.StepsLeft
	ni = m.ExcPending
	if ni != 0 {
		goto a
	}
	if fz != 0 {
		goto ax
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if b0 == 0 {
		goto ax
	}
	fA = *(*int32)(unsafe.Add(a, uint32(b0)+4))
	if fA != 0 {
		goto cM
	}
cN:
	aC = 0
F:
	*(*int32)(unsafe.Add(a, uint32(b0)+4)) = aC
ax:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = bY
	c = fz
	goto b
aw:
	Y = p << 2
	nl = *(*int32)(unsafe.Add(a, _consts[28]))
	m.StepsLeft = b - 1
	Z = m.T0[nl].(func(*base.Module, int32) int32)(m, Y)
	a = m.M
	b = m.StepsLeft
	nm = m.ExcPending
	if nm != 0 {
		goto a
	}
	if Z == 0 {
		goto c
	}
	fF = 0
	fG = base.B2i32(Y == fF)
	if fG == fF {
		goto cO
	}
cP:
	nn = *(*int32)(unsafe.Add(a, _consts[28]))
	m.StepsLeft = b - 1
	aa = m.T0[nn].(func(*base.Module, int32) int32)(m, Y)
	a = m.M
	b = m.StepsLeft
	no = m.ExcPending
	if no != 0 {
		goto a
	}
	if aa == 0 {
		goto c
	}
	if fG == 0 {
		goto cQ
	}
cR:
	fH = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	fI = *(*int32)(unsafe.Add(a, uint32(fH)+4))
	if fI != 0 {
		goto cS
	}
cT:
	w = 0
G:
	if w != 0 {
		goto cU
	}
	aZ = fH
	a0 = d
	a1 = d
cV:
	if p <= 0 {
		goto cW
	}
	r = aZ
	hw = a0
	cT = d
	hx = d
cX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	cU = Fn5782(m, l0, r)
	a = m.M
	b = m.StepsLeft
	ob = m.ExcPending
	if ob != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = cU
	if cU == 0 {
		goto ay
	}
	cV = cT << 2
	oc = *(*int32)(unsafe.Add(a, uint32(l)+12))
	od = *(*int32)(unsafe.Add(a, uint32(cV+oc)))
	hy = cV + aa
	cW = *(*int32)(unsafe.Add(a, uint32(hy)))
	if cW != 0 {
		goto cY
	}
	cX = hx
cZ:
	of = *(*int32)(unsafe.Add(a, uint32(cV+Z)))
	*(*int32)(unsafe.Add(a, uint32(cU)+4)) = of
	og = *(*int32)(unsafe.Add(a, uint32(od)))
	m.StepsLeft = b - 1
	oh = Fn5755(m, l0, og)
	a = m.M
	b = m.StepsLeft
	oi = m.ExcPending
	if oi != 0 {
		goto a
	}
	cY = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if oh != 0 {
		bb = cY
		bc = r
		dh = 1
		goto H
	}
	if cY != 0 {
		goto c0
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if a3 == 0 {
		goto ay
	}
	hI = *(*int32)(unsafe.Add(a, uint32(a3)))
	if hI <= 0 {
		goto c1
	}
	or = *(*int32)(unsafe.Add(a, uint32(a3)+8))
	hJ = 0
	hK = -1
	c6 = or
	K = hJ
	a4 = hJ
	z = hK
	a5 = hK
c2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	hL = *(*int32)(unsafe.Add(a, uint32(c7)+4))
	if hL != 0 {
		goto c3
	}
c4:
	L = 0
I:
	if L == 0 {
		goto c5
	}
	if a4 != 0 {
		goto c6
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(c7)+16))
	hS = 0
	if z == -1 {
		goto c7
	}
	if z < a8 {
		goto c8
	}
	hT = K
c9:
	if a8 < z {
		goto da
	}
	hU = z
db:
	ai = hS
	a9 = hU
	aj = hT
J:
	hV = K + 1
	if hI != hV {
		c6 = c6 + 4
		K = hV
		a4 = ai
		z = a9
		a5 = aj
		goto c2
	}
	hW = ai
	db = aj
dc:
	m.StepsLeft = b - 1
	Fn5751(m, l0, r)
	a = m.M
	b = m.StepsLeft
	ou = m.ExcPending
	if ou != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	hX = *(*int32)(unsafe.Add(a, uint32(N)+8))
	if db != -1 {
		goto dd
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(N)))
	h0 = hZ - 1
	*(*int32)(unsafe.Add(a, uint32(N))) = h0
	h1 = hX + hZ<<2 - 4
	ox = *(*int32)(unsafe.Add(a, uint32(h1)))
	*(*int32)(unsafe.Add(a, uint32(h1))) = 0
	dc = ox
	h2 = h0
de:
	if 0 < h2 {
		goto df
	}
	h7 = N
dg:
	m.StepsLeft = b - 1
	Fn5753(m, l0, h7)
	a = m.M
	b = m.StepsLeft
	oC = m.ExcPending
	if oC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = 0
	if hW != 0 {
		ba = dc
		dg = L
		goto K
	}
	h8 = dc
	df = L
dh:
	if df != 0 {
		goto di
	}
	h9 = 8671320
dj:
	ia = 0
	m.StepsLeft = b - 1
	Fn5742(m, l0, 12, h9, ia, ia)
	a = m.M
	b = m.StepsLeft
	oE = m.ExcPending
	if oE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = h8
	di = 0
az:
	id = di
	ie = -1
dk:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = bY
	if base.B2i32(a1 == 0)|base.B2i32(a1 == w) != 0 {
		goto aA
	}
	dj = a1
dl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	be = *(*int32)(unsafe.Add(a, uint32(dj)+28))
	if be == 0 {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(be)+24)) = dj
	if be != w {
		dj = be
		goto dl
	}
aA:
	if id == 0 {
		goto aB
	}
	oI = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if oI <= fq {
		goto aB
	}
	m.StepsLeft = b - 1
	Fn5759(m, l0, fq)
	a = m.M
	b = m.StepsLeft
	oJ = m.ExcPending
	if oJ != 0 {
		goto a
	}
aB:
	oK = *(*int32)(unsafe.Add(a, _consts[27]))
	m.StepsLeft = b - 1
	m.T0[oK].(func(*base.Module, int32))(m, Z)
	a = m.M
	b = m.StepsLeft
	oL = m.ExcPending
	if oL != 0 {
		goto a
	}
	oM = *(*int32)(unsafe.Add(a, _consts[27]))
	m.StepsLeft = b - 1
	m.T0[oM].(func(*base.Module, int32))(m, aa)
	a = m.M
	b = m.StepsLeft
	oN = m.ExcPending
	if oN != 0 {
		goto a
	}
	c = ie
	goto b
cI:
	fr = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if fr != 0 {
		goto dm
	}
dn:
	aB = 0
L:
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = aB
	goto cJ
dm:
	t = fr
do:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fs = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if 20 < uint32(fs) {
		aB = t
		goto L
	}
	ft = int32(1) << (uint(fs) % 32)
	if ft&1573248 != 0 {
		goto f
	}
	if ft&24 == 0 {
		aB = t
		goto L
	}
	nc = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	if nc&4 != 0 {
		goto f
	}
	fu = *(*int32)(unsafe.Add(a, uint32(t)+40))
	if fu == 0 {
		goto f
	}
	bZ = fu
dp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nd = int32(*(*uint8)(unsafe.Add(a, uint32(bZ))))
	switch nd {
	case 0:
		goto f
	default:
		aB = t
		goto L
	case 9, 10, 13, 32:
		goto dq
	}
dr:
	goto dn
f:
	fv = *(*int32)(unsafe.Add(a, uint32(t)+24))
	if fv != 0 {
		t = fv
		goto do
	}
	goto dr
dq:
	bZ = bZ + 1
	goto dp
cK:
	ng = *(*int32)(unsafe.Add(a, uint32(fw)+4))
	nh = *(*int32)(unsafe.Add(a, uint32(ng)))
	fy = nh
	goto cL
cM:
	u = fA
ds:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fB = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if 20 < uint32(fB) {
		aC = u
		goto F
	}
	fC = int32(1) << (uint(fB) % 32)
	if fC&1573248 != 0 {
		goto g
	}
	if fC&24 == 0 {
		aC = u
		goto F
	}
	nj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	if nj&4 != 0 {
		goto g
	}
	fD = *(*int32)(unsafe.Add(a, uint32(u)+40))
	if fD == 0 {
		goto g
	}
	b1 = fD
dt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nk = int32(*(*uint8)(unsafe.Add(a, uint32(b1))))
	switch nk {
	case 0:
		goto g
	default:
		aC = u
		goto F
	case 9, 10, 13, 32:
		goto du
	}
dv:
	goto cN
g:
	fE = *(*int32)(unsafe.Add(a, uint32(u)+24))
	if fE != 0 {
		u = fE
		goto ds
	}
	goto dv
du:
	b1 = b1 + 1
	goto dt
cO:
	base.MemoryFill(m, Z, int32(0), Y)
	goto cP
cQ:
	base.MemoryFill(m, aa, int32(0), Y)
	goto cR
cS:
	v = fI
dw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if 20 < uint32(fJ) {
		w = v
		goto G
	}
	fK = int32(1) << (uint(fJ) % 32)
	if fK&1573248 != 0 {
		goto h
	}
	if fK&24 == 0 {
		w = v
		goto G
	}
	np = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	if np&4 != 0 {
		goto h
	}
	fL = *(*int32)(unsafe.Add(a, uint32(v)+40))
	if fL == 0 {
		goto h
	}
	b2 = fL
dx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nq = int32(*(*uint8)(unsafe.Add(a, uint32(b2))))
	switch nq {
	case 0:
		goto h
	default:
		w = v
		goto G
	case 9, 10, 13, 32:
		goto dy
	}
dz:
	goto cT
h:
	fM = *(*int32)(unsafe.Add(a, uint32(v)+24))
	if fM != 0 {
		v = fM
		goto dw
	}
	goto dz
dy:
	b2 = b2 + 1
	goto dx
cU:
	e = w
	ab = d
dA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nr = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	*(*int32)(unsafe.Add(a, uint32(nr)+4)) = e
	j = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if j == 0 {
		goto aC
	}
	ns = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if ns&1 == 0 {
		goto aC
	}
	nt = *(*int32)(unsafe.Add(a, uint32(e)+4))
	switch nt - 1 {
	case 0:
		goto dB
	default:
		ag = e
		ah = ab
	case 2, 3:
		goto dC
	}
i:
	oa = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	aZ = oa
	a0 = ag
	a1 = ah
	goto cV
dD:
	ag = 0
	ah = cR
	goto i
d:
	if p <= I {
		ag = e
		ah = ab
		goto i
	}
	hp = I << 2
	hq = aa + hp
	hr = *(*int32)(unsafe.Add(a, uint32(hq)))
	if hr != 0 {
		goto dE
	}
	*(*int32)(unsafe.Add(a, uint32(hp+Z))) = e
dF:
	*(*int32)(unsafe.Add(a, uint32(hq))) = e
	aY = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if aY != 0 {
		goto dG
	}
	cR = e
dH:
	if aY != 0 {
		goto dI
	}
dJ:
	af = 0
M:
	if af != 0 {
		e = af
		ab = cR
		goto dA
	}
	goto dD
aC:
	hi = 0
	if p <= 0 {
		I = hi
		goto d
	}
	ae = hi
dK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n4 = *(*int32)(unsafe.Add(a, uint32(l)+12))
	hj = *(*int32)(unsafe.Add(a, uint32(n4+ae<<2)))
	if hj == 0 {
		goto N
	}
	cP = *(*int32)(unsafe.Add(a, uint32(hj)+4))
	if cP == 0 {
		goto N
	}
	hk = *(*int32)(unsafe.Add(a, uint32(cP)))
	if hk == 0 {
		goto N
	}
	aX = hk
	cQ = cP + 4
dL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hl = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if hl == 1 {
		goto dM
	}
	if 1 < uint32(hl-3) {
		goto j
	}
	hm = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 8 < uint32(hm) {
		goto j
	}
	if int32(1)<<(uint(hm)%32)&424 != 0 {
		I = ae
		goto d
	}
j:
	hn = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if hn != 0 {
		aX = hn
		cQ = cQ + 4
		goto dL
	}
N:
	ho = ae + 1
	if ho != p {
		ae = ho
		goto dK
	}
	ag = e
	ah = ab
	goto i
O:
	cL = cK - 1
	nX = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if nX&2 == 0 {
		I = cL
		goto d
	}
	cM = 0
	nY = *(*int32)(unsafe.Add(a, uint32(l)+12))
	nZ = *(*int32)(unsafe.Add(a, uint32(nY+cL<<2)))
	cN = *(*int32)(unsafe.Add(a, uint32(nZ)+4))
	if cN == cM {
		aW = cM
		goto P
	}
	hc = *(*int32)(unsafe.Add(a, uint32(cN)))
	if hc == 0 {
		aW = cM
		goto P
	}
	cO = cN + 4
	aV = hc
dN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hd = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if hd == 1 {
		goto dO
	}
	if 1 < uint32(hd-3) {
		goto k
	}
	n3 = *(*int32)(unsafe.Add(a, uint32(aV)))
	he = n3 - 3
	if base.B2i32(5 < uint32(he))|base.B2i32(int32(base.Ui32(int32(53))>>(uint(he)%32))&1 == 0) != 0 {
		goto k
	}
	aW = 1
P:
	hg = aW
dP:
	if hg != 0 {
		goto dQ
	}
	hh = p
dR:
	I = hh
	goto d
aD:
	if cJ == 0 {
		ag = e
		ah = ab
		goto i
	}
	cK = cJ
	goto O
dB:
	q = *(*int32)(unsafe.Add(a, uint32(e)+8))
	f2 = *(*int32)(unsafe.Add(a, uint32(e)+36))
	if f2 != 0 {
		goto dS
	}
	ad = 0
	nM = m.G0
	aP = nM - 16
	m.G0 = aP
	if base.B2i32(j == ad)|base.B2i32(q == ad) != 0 {
		aQ = ad
		goto Q
	}
	nN = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if nN == 0 {
		aQ = ad
		goto Q
	}
	gI = *(*int32)(unsafe.Add(a, uint32(j)+16))
	gJ = base.I32_rotl(gI, int32(15))
	gK = gI ^ 15104
	gL = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if gL != 0 {
		goto dT
	}
	gR = gJ
	gS = gK
dU:
	gT = gS * 9
	cy = 0
	gU = gT * 9
	gV = 5
	cz = base.I32_rotl(base.I32_rotl(gR+gT, int32(7))*5+gU, int32(7)) * gV
	cA = cz ^ gU + base.I32_rotl(cz, int32(14))
	cB = cA ^ cz + base.I32_rotl(cA, int32(26))
	gW = cB ^ cA + base.I32_rotl(cB, gV)
	m.StepsLeft = b - 1
	nO = Fn5143(m, j, q, ad, cy, gW^cB+base.I32_rotl(gW, int32(24)), aP+12)
	a = m.M
	b = m.StepsLeft
	nP = *(*int32)(unsafe.Add(a, uint32(aP)+12))
	if nP == cy {
		aQ = cy
		goto Q
	}
	nQ = *(*int32)(unsafe.Add(a, uint32(nO)+16))
	aQ = nQ
Q:
	m.G0 = aP + 16
	cC = aQ
dV:
	if cC != 0 {
		cK = cC
		goto O
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l)+4))
	nR = 8397910
	aS = 0
	nS = m.G0
	aT = nS - 16
	m.G0 = aT
	if base.B2i32(aR == aS)|0 != 0 {
		aU = aS
		goto R
	}
	nT = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	if nT == 0 {
		aU = aS
		goto R
	}
	gX = *(*int32)(unsafe.Add(a, uint32(aR)+16))
	gY = base.I32_rotl(gX, int32(15))
	gZ = gX ^ 15104
	g0 = int32(*(*uint8)(unsafe.Add(a, _consts[29])))
	if g0 != 0 {
		goto dW
	}
	g6 = gY
	g7 = gZ
dX:
	g8 = g7 * 9
	cF = 0
	g9 = g8 * 9
	ha = 5
	cG = base.I32_rotl(base.I32_rotl(g6+g8, int32(7))*5+g9, int32(7)) * ha
	cH = cG ^ g9 + base.I32_rotl(cG, int32(14))
	cI = cH ^ cG + base.I32_rotl(cH, int32(26))
	hb = cI ^ cH + base.I32_rotl(cI, ha)
	m.StepsLeft = b - 1
	nU = Fn5143(m, aR, nR, aS, cF, hb^cI+base.I32_rotl(hb, int32(24)), aT+12)
	a = m.M
	b = m.StepsLeft
	nV = *(*int32)(unsafe.Add(a, uint32(aT)+12))
	if nV == cF {
		aU = cF
		goto R
	}
	nW = *(*int32)(unsafe.Add(a, uint32(nU)+16))
	aU = nW
R:
	m.G0 = aT + 16
	cJ = aU
	goto aD
dC:
	nu = 8420205
	aD = 0
	nv = m.G0
	aE = nv - 16
	m.G0 = aE
	if base.B2i32(j == aD)|0 != 0 {
		aF = aD
		goto S
	}
	nw = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if nw == 0 {
		aF = aD
		goto S
	}
	fN = *(*int32)(unsafe.Add(a, uint32(j)+16))
	fO = base.I32_rotl(fN, int32(15))
	fP = fN ^ 15104
	fQ = int32(*(*uint8)(unsafe.Add(a, _consts[30])))
	if fQ != 0 {
		goto dY
	}
	fW = fO
	fX = fP
dZ:
	fY = fX * 9
	b5 = 0
	fZ = fY * 9
	f0 = 5
	b6 = base.I32_rotl(base.I32_rotl(fW+fY, int32(7))*5+fZ, int32(7)) * f0
	b7 = b6 ^ fZ + base.I32_rotl(b6, int32(14))
	b8 = b7 ^ b6 + base.I32_rotl(b7, int32(26))
	f1 = b8 ^ b7 + base.I32_rotl(b8, f0)
	m.StepsLeft = b - 1
	nx = Fn5143(m, j, nu, aD, b5, f1^b8+base.I32_rotl(f1, int32(24)), aE+12)
	a = m.M
	b = m.StepsLeft
	ny = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	if ny == b5 {
		aF = b5
		goto S
	}
	nz = *(*int32)(unsafe.Add(a, uint32(nx)+16))
	aF = nz
S:
	m.G0 = aE + 16
	cJ = aF
	goto aD
dY:
	fR = fQ
	fS = fO
	fT = fP
	b3 = 8420206
d0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b4 = (fT + fR&255) * 9
	fU = base.I32_rotl(b4+fS, int32(7)) * 5
	fV = int32(*(*uint8)(unsafe.Add(a, uint32(b3))))
	if fV != 0 {
		fR = fV
		fS = fU
		fT = b4
		b3 = b3 + 1
		goto d0
	}
	fW = fU
	fX = b4
	goto dZ
dS:
	aG = *(*int32)(unsafe.Add(a, uint32(f2)+8))
	aH = 0
	nA = m.G0
	aI = nA - 16
	m.G0 = aI
	if base.B2i32(j == aH)|base.B2i32(q == aH) != 0 {
		ac = aH
		goto T
	}
	nB = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if nB == 0 {
		ac = aH
		goto T
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(j)+16))
	f4 = base.I32_rotl(f3, int32(15))
	f5 = f3 ^ 15104
	f6 = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if f6 != 0 {
		goto d1
	}
	gc = f4
	gd = f5
d2:
	aJ = gd * 9
	cb = base.I32_rotl(gc+aJ, int32(7)) * 5
	if aG == 0 {
		ce = cb
		cf = aJ
		goto aE
	}
	ge = int32(*(*uint8)(unsafe.Add(a, uint32(aG))))
	if ge == 0 {
		ce = cb
		cf = aJ
		goto aE
	}
	gf = ge
	gg = cb
	gh = aJ
	cc = aG + 1
d3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cd = (gh + gf&255) * 9
	gi = base.I32_rotl(cd+gg, int32(7)) * 5
	gj = int32(*(*uint8)(unsafe.Add(a, uint32(cc))))
	if gj != 0 {
		gf = gj
		gg = gi
		gh = cd
		cc = cc + 1
		goto d3
	}
	ce = gi
	cf = cd
aE:
	cg = 0
	gk = cf * 9
	gl = 5
	ch = base.I32_rotl(ce+gk, int32(7)) * gl
	ci = ch ^ gk + base.I32_rotl(ch, int32(14))
	cj = ci ^ ch + base.I32_rotl(ci, int32(26))
	gm = cj ^ ci + base.I32_rotl(cj, gl)
	m.StepsLeft = b - 1
	nC = Fn5143(m, j, q, aG, cg, gm^cj+base.I32_rotl(gm, int32(24)), aI+12)
	a = m.M
	b = m.StepsLeft
	nD = *(*int32)(unsafe.Add(a, uint32(aI)+12))
	if nD == cg {
		ac = cg
		goto T
	}
	nE = *(*int32)(unsafe.Add(a, uint32(nC)+16))
	ac = nE
T:
	m.G0 = aI + 16
	if ac != 0 {
		cK = ac
		goto O
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l)+4))
	nF = 8397910
	nG = *(*int32)(unsafe.Add(a, uint32(e)+36))
	aL = *(*int32)(unsafe.Add(a, uint32(nG)+8))
	ck = 0
	nH = m.G0
	aM = nH - 16
	m.G0 = aM
	if base.B2i32(aK == ck)|0 != 0 {
		aO = ck
		goto U
	}
	nI = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	if nI == 0 {
		aO = ck
		goto U
	}
	gn = *(*int32)(unsafe.Add(a, uint32(aK)+16))
	gp = base.I32_rotl(gn, int32(15))
	gq = gn ^ 15104
	gr = int32(*(*uint8)(unsafe.Add(a, _consts[29])))
	if gr != 0 {
		goto d4
	}
	gx = gp
	gy = gq
d5:
	aN = gy * 9
	cn = base.I32_rotl(gx+aN, int32(7)) * 5
	if aL == 0 {
		cq = cn
		cr = aN
		goto aF
	}
	gz = int32(*(*uint8)(unsafe.Add(a, uint32(aL))))
	if gz == 0 {
		cq = cn
		cr = aN
		goto aF
	}
	gA = gz
	gB = cn
	gC = aN
	co = aL + 1
d6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cp = (gC + gA&255) * 9
	gD = base.I32_rotl(cp+gB, int32(7)) * 5
	gE = int32(*(*uint8)(unsafe.Add(a, uint32(co))))
	if gE != 0 {
		gA = gE
		gB = gD
		gC = cp
		co = co + 1
		goto d6
	}
	cq = gD
	cr = cp
aF:
	cs = 0
	gF = cr * 9
	gG = 5
	ct = base.I32_rotl(cq+gF, int32(7)) * gG
	cu = ct ^ gF + base.I32_rotl(ct, int32(14))
	cv = cu ^ ct + base.I32_rotl(cu, int32(26))
	gH = cv ^ cu + base.I32_rotl(cv, gG)
	m.StepsLeft = b - 1
	nJ = Fn5143(m, aK, nF, aL, cs, gH^cv+base.I32_rotl(gH, int32(24)), aM+12)
	a = m.M
	b = m.StepsLeft
	nK = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	if nK == cs {
		aO = cs
		goto U
	}
	nL = *(*int32)(unsafe.Add(a, uint32(nJ)+16))
	aO = nL
U:
	m.G0 = aM + 16
	cC = aO
	goto dV
d1:
	f7 = f6
	f8 = f4
	f9 = f5
	b9 = q + 1
d7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ca = (f9 + f7&255) * 9
	ga = base.I32_rotl(ca+f8, int32(7)) * 5
	gb = int32(*(*uint8)(unsafe.Add(a, uint32(b9))))
	if gb != 0 {
		f7 = gb
		f8 = ga
		f9 = ca
		b9 = b9 + 1
		goto d7
	}
	gc = ga
	gd = ca
	goto d2
d4:
	gs = gr
	gt = gp
	gu = gq
	cl = 8397911
d8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cm = (gu + gs&255) * 9
	gv = base.I32_rotl(cm+gt, int32(7)) * 5
	gw = int32(*(*uint8)(unsafe.Add(a, uint32(cl))))
	if gw != 0 {
		gs = gw
		gt = gv
		gu = cm
		cl = cl + 1
		goto d8
	}
	gx = gv
	gy = cm
	goto d5
dT:
	gM = gL
	gN = gJ
	gO = gK
	cw = q + 1
d9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cx = (gO + gM&255) * 9
	gP = base.I32_rotl(cx+gN, int32(7)) * 5
	gQ = int32(*(*uint8)(unsafe.Add(a, uint32(cw))))
	if gQ != 0 {
		gM = gQ
		gN = gP
		gO = cx
		cw = cw + 1
		goto d9
	}
	gR = gP
	gS = cx
	goto dU
dW:
	g1 = g0
	g2 = gY
	g3 = gZ
	cD = 8397911
ea:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cE = (g3 + g1&255) * 9
	g4 = base.I32_rotl(cE+g2, int32(7)) * 5
	g5 = int32(*(*uint8)(unsafe.Add(a, uint32(cD))))
	if g5 != 0 {
		g1 = g5
		g2 = g4
		g3 = cE
		cD = cD + 1
		goto ea
	}
	g6 = g4
	g7 = cE
	goto dX
eb:
	hg = 0
	goto dP
k:
	hf = *(*int32)(unsafe.Add(a, uint32(cO)))
	if hf != 0 {
		cO = cO + 4
		aV = hf
		goto dN
	}
	goto eb
dO:
	n0 = *(*int32)(unsafe.Add(a, uint32(aV)))
	if n0 != 4 {
		goto k
	}
	m.StepsLeft = b - 1
	n1 = Fn5777(m, 0, aV, e)
	a = m.M
	b = m.StepsLeft
	n2 = m.ExcPending
	if n2 != 0 {
		goto a
	}
	if n1 == 1 {
		aW = 1
		goto P
	}
	goto k
dQ:
	hh = cL
	goto dR
dM:
	n5 = *(*int32)(unsafe.Add(a, uint32(aX)))
	if n5 != 4 {
		goto j
	}
	m.StepsLeft = b - 1
	n6 = Fn5777(m, 0, aX, e)
	a = m.M
	b = m.StepsLeft
	n7 = m.ExcPending
	if n7 != 0 {
		goto a
	}
	if n6 == 1 {
		I = ae
		goto d
	}
	goto j
dE:
	*(*int32)(unsafe.Add(a, uint32(hr)+24)) = e
	goto dF
dG:
	cR = aY
	goto dH
dI:
	x = aY
ec:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hs = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if 20 < uint32(hs) {
		af = x
		goto M
	}
	ht = int32(1) << (uint(hs) % 32)
	if ht&1573248 != 0 {
		goto l
	}
	if ht&24 == 0 {
		af = x
		goto M
	}
	n8 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	if n8&4 != 0 {
		goto l
	}
	hu = *(*int32)(unsafe.Add(a, uint32(x)+40))
	if hu == 0 {
		goto l
	}
	cS = hu
ed:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n9 = int32(*(*uint8)(unsafe.Add(a, uint32(cS))))
	switch n9 {
	case 0:
		goto l
	default:
		af = x
		goto M
	case 9, 10, 13, 32:
		goto ee
	}
ef:
	goto dJ
l:
	hv = *(*int32)(unsafe.Add(a, uint32(x)+24))
	if hv != 0 {
		x = hv
		goto ec
	}
	goto ef
ee:
	cS = cS + 1
	goto ed
aG:
	bd = 0
	m.StepsLeft = b - 1
	Fn5742(m, l0, 11, bd, bd, bd)
	a = m.M
	b = m.StepsLeft
	oH = m.ExcPending
	if oH != 0 {
		goto a
	}
	di = bd
	goto az
H:
	if bb != 0 {
		goto eg
	}
eh:
	*(*int32)(unsafe.Add(a, uint32(bc)+4)) = a0
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = bc
	if dh != 0 {
		goto aG
	}
	id = 1
	ie = 0
	goto dk
cW:
	bb = aZ
	bc = aZ
	dh = 0
	goto H
ei:
	oF = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	bb = oF
	bc = ba
	dh = 0
	goto H
K:
	ib = *(*int32)(unsafe.Add(a, uint32(hy)))
	if ib != 0 {
		goto ej
	}
ek:
	ic = cT + 1
	if ic != p {
		r = ba
		hw = dg
		cT = ic
		hx = cX
		goto cX
	}
	goto ei
ay:
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = a0
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = r
	goto aG
cY:
	oe = *(*int32)(unsafe.Add(a, uint32(cW)+24))
	*(*int32)(unsafe.Add(a, uint32(cW)+24)) = 0
	cX = oe
	goto cZ
c0:
	hz = *(*int32)(unsafe.Add(a, uint32(cY)+4))
	if hz != 0 {
		goto el
	}
em:
	J = 0
V:
	m.StepsLeft = b - 1
	Fn5751(m, l0, r)
	a = m.M
	b = m.StepsLeft
	ol = m.ExcPending
	if ol != 0 {
		goto a
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	c1 = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = c1
	if J == c1 {
		ba = c0
		dg = c1
		goto K
	}
	hE = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	om = *(*int32)(unsafe.Add(a, uint32(hE)))
	if om != 10 {
		goto aH
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(hE)+8))
	hF = 8471850
	if c2 == hF {
		goto en
	}
	if c2 == 0 {
		goto eo
	}
	c3 = c2
	c4 = hF
ep:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hG = int32(*(*uint8)(unsafe.Add(a, uint32(c3))))
	on = int32(*(*uint8)(unsafe.Add(a, uint32(c4))))
	if hG != on {
		goto eq
	}
	hH = 1
	if hG != 0 {
		c3 = c3 + hH
		c4 = c4 + hH
		goto ep
	}
	a2 = 1
W:
	if a2 == 0 {
		goto aH
	}
	ba = c0
	dg = J
	goto K
el:
	y = hz
er:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hA = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if 20 < uint32(hA) {
		J = y
		goto V
	}
	hB = int32(1) << (uint(hA) % 32)
	if hB&1573248 != 0 {
		goto m
	}
	if hB&24 == 0 {
		J = y
		goto V
	}
	oj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	if oj&4 != 0 {
		goto m
	}
	hC = *(*int32)(unsafe.Add(a, uint32(y)+40))
	if hC == 0 {
		goto m
	}
	cZ = hC
es:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ok = int32(*(*uint8)(unsafe.Add(a, uint32(cZ))))
	switch ok {
	case 0:
		goto m
	default:
		J = y
		goto V
	case 9, 10, 13, 32:
		goto et
	}
eu:
	goto em
m:
	hD = *(*int32)(unsafe.Add(a, uint32(y)+24))
	if hD != 0 {
		y = hD
		goto er
	}
	goto eu
et:
	cZ = cZ + 1
	goto es
aH:
	c5 = 0
	oo = *(*int32)(unsafe.Add(a, uint32(J)+8))
	m.StepsLeft = b - 1
	Fn5742(m, l0, 12, oo, c5, c5)
	a = m.M
	b = m.StepsLeft
	op = m.ExcPending
	if op != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = c0
	di = c5
	goto az
en:
	a2 = 1
	goto W
eo:
	a2 = 0
	goto W
eq:
	a2 = 0
	goto W
c1:
	m.StepsLeft = b - 1
	Fn5753(m, l0, a3)
	a = m.M
	b = m.StepsLeft
	oq = m.ExcPending
	if oq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = 0
	h8 = r
	df = hw
	goto dh
c3:
	A = hL
ev:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hM = *(*int32)(unsafe.Add(a, uint32(A)+4))
	if 20 < uint32(hM) {
		L = A
		goto I
	}
	hN = int32(1) << (uint(hM) % 32)
	if hN&1573248 != 0 {
		goto n
	}
	if hN&24 == 0 {
		L = A
		goto I
	}
	os = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	if os&4 != 0 {
		goto n
	}
	hO = *(*int32)(unsafe.Add(a, uint32(A)+40))
	if hO == 0 {
		goto n
	}
	c8 = hO
ew:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ot = int32(*(*uint8)(unsafe.Add(a, uint32(c8))))
	switch ot {
	case 0:
		goto n
	default:
		L = A
		goto I
	case 9, 10, 13, 32:
		goto ex
	}
ey:
	goto c4
n:
	hP = *(*int32)(unsafe.Add(a, uint32(A)+24))
	if hP != 0 {
		A = hP
		goto ev
	}
	goto ey
ex:
	c8 = c8 + 1
	goto ew
c5:
	if a4 != 0 {
		goto ez
	}
	hQ = K
eA:
	a6 = *(*int32)(unsafe.Add(a, uint32(c7)+16))
	if a4 != 0 {
		goto eB
	}
	a7 = a6
eC:
	if a7 < a6 {
		goto eD
	}
	c9 = K
eE:
	hR = 1
	if a6 < a7 {
		goto eF
	}
	da = a7
eG:
	if da != 0 {
		ai = hR
		a9 = da
		aj = c9
		goto J
	}
	hW = hR
	db = c9
	goto dc
ez:
	hQ = a5
	goto eA
eB:
	a7 = z
	goto eC
eD:
	c9 = hQ
	goto eE
eF:
	da = a6
	goto eG
c6:
	ai = 1
	a9 = z
	aj = a5
	goto J
c7:
	ai = hS
	a9 = a8
	aj = K
	goto J
c8:
	hT = a5
	goto c9
da:
	hU = a8
	goto db
dd:
	hY = hX + db<<2
	ov = *(*int32)(unsafe.Add(a, uint32(hY)))
	*(*int32)(unsafe.Add(a, uint32(hY))) = 0
	ow = *(*int32)(unsafe.Add(a, uint32(N)))
	dc = ov
	h2 = ow
	goto de
df:
	h3 = 0
	dd = h3
	h4 = N
	h5 = h3
eH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oy = *(*int32)(unsafe.Add(a, uint32(h4)+8))
	oz = *(*int32)(unsafe.Add(a, uint32(oy+dd)))
	m.StepsLeft = b - 1
	Fn5751(m, l0, oz)
	a = m.M
	b = m.StepsLeft
	oA = m.ExcPending
	if oA != 0 {
		goto a
	}
	h6 = h5 + 1
	de = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	oB = *(*int32)(unsafe.Add(a, uint32(de)))
	if h6 < oB {
		dd = dd + 4
		h4 = de
		h5 = h6
		goto eH
	}
	h7 = de
	goto dg
di:
	oD = *(*int32)(unsafe.Add(a, uint32(df)+8))
	h9 = oD
	goto dj
ej:
	*(*int32)(unsafe.Add(a, uint32(ib)+24)) = cX
	goto ek
eg:
	m.StepsLeft = b - 1
	Fn5751(m, l0, bb)
	a = m.M
	b = m.StepsLeft
	oG = m.ExcPending
	if oG != 0 {
		goto a
	}
	goto eh
eI:
	dm = 0
	m.StepsLeft = b - 1
	Fn5742(m, l0, 6, dm, dm, dm)
	a = m.M
	b = m.StepsLeft
	oT = m.ExcPending
	if oT != 0 {
		goto a
	}
	c = -1
	goto b
cu:
	ih = d
	dl = ig
eJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oP = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if oP == 0 {
		goto eK
	}
eL:
	m.StepsLeft = b - 1
	ii = Fn5755(m, l0, dl)
	a = m.M
	b = m.StepsLeft
	oR = m.ExcPending
	if oR != 0 {
		goto a
	}
	if ii < 0 {
		goto eM
	}
	bf = ih
eN:
	if ii == -1 {
		c = bf
		goto b
	}
	ij = *(*int32)(unsafe.Add(a, uint32(dl)+32))
	if ij != 0 {
		ih = bf
		dl = ij
		goto eJ
	}
	c = bf
	goto b
eK:
	oQ = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if oQ == 0 {
		goto eI
	}
	goto eL
eM:
	bf = -1
	goto eN
cq:
	B = g
eO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	il = *(*int32)(unsafe.Add(a, uint32(B)+4))
	if 20 < uint32(il) {
		o = B
		goto E
	}
	im = int32(1) << (uint(il) % 32)
	if im&1573248 != 0 {
		goto o
	}
	if im&24 == 0 {
		o = B
		goto E
	}
	oU = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	if oU&4 != 0 {
		goto o
	}
	in = *(*int32)(unsafe.Add(a, uint32(B)+40))
	if in == 0 {
		goto o
	}
	dn = in
eP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oV = int32(*(*uint8)(unsafe.Add(a, uint32(dn))))
	switch oV {
	case 0:
		goto o
	default:
		o = B
		goto E
	case 9, 10, 13, 32:
		goto eQ
	}
eR:
	goto cr
o:
	io = *(*int32)(unsafe.Add(a, uint32(B)+24))
	if io != 0 {
		B = io
		goto eO
	}
	goto eR
eQ:
	dn = dn + 1
	goto eP
at:
	br = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = br | 1
	jB = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if jB != 0 {
		goto eS
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = 0
eT:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = br
eU:
	pF = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if pF <= ip {
		c = d
		goto b
	}
	m.StepsLeft = b - 1
	Fn5759(m, l0, ip)
	a = m.M
	b = m.StepsLeft
	pG = m.ExcPending
	if pG != 0 {
		goto a
	}
	c = d
	goto b
X:
	m.StepsLeft = b - 1
	pm = Fn5755(m, l0, dY)
	a = m.M
	b = m.StepsLeft
	pn = m.ExcPending
	if pn != 0 {
		goto a
	}
	c = pm
	goto b
au:
	an = 0
	pf = m.G0
	bq = pf - 16
	m.G0 = bq
	if base.B2i32(h == an)|base.B2i32(am == an) != 0 {
		ao = an
		goto Y
	}
	pg = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if pg == 0 {
		ao = an
		goto Y
	}
	jl = *(*int32)(unsafe.Add(a, uint32(h)+16))
	jm = base.I32_rotl(jl, int32(15))
	jn = jl ^ 15104
	jo = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	if jo != 0 {
		goto eV
	}
	ju = jm
	jv = jn
eW:
	jw = jv * 9
	dU = 0
	jx = jw * 9
	jy = 5
	dV = base.I32_rotl(base.I32_rotl(ju+jw, int32(7))*5+jx, int32(7)) * jy
	dW = dV ^ jx + base.I32_rotl(dV, int32(14))
	dX = dW ^ dV + base.I32_rotl(dW, int32(26))
	jz = dX ^ dW + base.I32_rotl(dX, jy)
	m.StepsLeft = b - 1
	ph = Fn5143(m, h, am, an, dU, jz^dX+base.I32_rotl(jz, int32(24)), bq+12)
	a = m.M
	b = m.StepsLeft
	pi = *(*int32)(unsafe.Add(a, uint32(bq)+12))
	if pi == dU {
		ao = dU
		goto Y
	}
	pj = *(*int32)(unsafe.Add(a, uint32(ph)+16))
	ao = pj
Y:
	m.G0 = bq + 16
	if ao != 0 {
		dY = ao
		goto X
	}
	goto ct
cs:
	s = *(*int32)(unsafe.Add(a, uint32(o)+8))
	ir = *(*int32)(unsafe.Add(a, uint32(o)+36))
	if ir != 0 {
		goto eX
	}
	al = 0
	pa = m.G0
	bo = pa - 16
	m.G0 = bo
	if base.B2i32(h == al)|base.B2i32(s == al) != 0 {
		bp = al
		goto Z
	}
	pb = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if pb == 0 {
		bp = al
		goto Z
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(h)+16))
	i7 = base.I32_rotl(i6, int32(15))
	i8 = i6 ^ 15104
	i9 = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if i9 != 0 {
		goto eY
	}
	jf = i7
	jg = i8
eZ:
	jh = jg * 9
	dN = 0
	ji = jh * 9
	jj = 5
	dO = base.I32_rotl(base.I32_rotl(jf+jh, int32(7))*5+ji, int32(7)) * jj
	dP = dO ^ ji + base.I32_rotl(dO, int32(14))
	dQ = dP ^ dO + base.I32_rotl(dP, int32(26))
	jk = dQ ^ dP + base.I32_rotl(dQ, jj)
	m.StepsLeft = b - 1
	pc = Fn5143(m, h, s, al, dN, jk^dQ+base.I32_rotl(jk, int32(24)), bo+12)
	a = m.M
	b = m.StepsLeft
	pd = *(*int32)(unsafe.Add(a, uint32(bo)+12))
	if pd == dN {
		bp = dN
		goto Z
	}
	pe = *(*int32)(unsafe.Add(a, uint32(pc)+16))
	bp = pe
Z:
	m.G0 = bo + 16
	dR = bp
e0:
	if dR != 0 {
		dY = dR
		goto X
	}
	am = 8397910
	goto au
eX:
	bg = *(*int32)(unsafe.Add(a, uint32(ir)+8))
	bh = 0
	oY = m.G0
	bi = oY - 16
	m.G0 = bi
	if base.B2i32(h == bh)|base.B2i32(s == bh) != 0 {
		ak = bh
		goto aa
	}
	oZ = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if oZ == 0 {
		ak = bh
		goto aa
	}
	is = *(*int32)(unsafe.Add(a, uint32(h)+16))
	it = base.I32_rotl(is, int32(15))
	iu = is ^ 15104
	iv = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if iv != 0 {
		goto e1
	}
	iB = it
	iC = iu
e2:
	bj = iC * 9
	dq = base.I32_rotl(iB+bj, int32(7)) * 5
	if bg == 0 {
		dt = dq
		du = bj
		goto aI
	}
	iD = int32(*(*uint8)(unsafe.Add(a, uint32(bg))))
	if iD == 0 {
		dt = dq
		du = bj
		goto aI
	}
	iE = iD
	iF = dq
	iG = bj
	dr = bg + 1
e3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ds = (iG + iE&255) * 9
	iH = base.I32_rotl(ds+iF, int32(7)) * 5
	iI = int32(*(*uint8)(unsafe.Add(a, uint32(dr))))
	if iI != 0 {
		iE = iI
		iF = iH
		iG = ds
		dr = dr + 1
		goto e3
	}
	dt = iH
	du = ds
aI:
	dv = 0
	iJ = du * 9
	iK = 5
	dw = base.I32_rotl(dt+iJ, int32(7)) * iK
	dx = dw ^ iJ + base.I32_rotl(dw, int32(14))
	dy = dx ^ dw + base.I32_rotl(dx, int32(26))
	iL = dy ^ dx + base.I32_rotl(dy, iK)
	m.StepsLeft = b - 1
	o0 = Fn5143(m, h, s, bg, dv, iL^dy+base.I32_rotl(iL, int32(24)), bi+12)
	a = m.M
	b = m.StepsLeft
	o1 = *(*int32)(unsafe.Add(a, uint32(bi)+12))
	if o1 == dv {
		ak = dv
		goto aa
	}
	o2 = *(*int32)(unsafe.Add(a, uint32(o0)+16))
	ak = o2
aa:
	m.G0 = bi + 16
	if ak != 0 {
		dY = ak
		goto X
	}
	o3 = 8397910
	o4 = *(*int32)(unsafe.Add(a, uint32(o)+36))
	bk = *(*int32)(unsafe.Add(a, uint32(o4)+8))
	dz = 0
	o5 = m.G0
	bl = o5 - 16
	m.G0 = bl
	if base.B2i32(h == dz)|0 != 0 {
		bn = dz
		goto ab
	}
	o6 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if o6 == 0 {
		bn = dz
		goto ab
	}
	iM = *(*int32)(unsafe.Add(a, uint32(h)+16))
	iN = base.I32_rotl(iM, int32(15))
	iO = iM ^ 15104
	iP = int32(*(*uint8)(unsafe.Add(a, _consts[29])))
	if iP != 0 {
		goto e4
	}
	iV = iN
	iW = iO
e5:
	bm = iW * 9
	dC = base.I32_rotl(iV+bm, int32(7)) * 5
	if bk == 0 {
		dF = dC
		dG = bm
		goto aJ
	}
	iX = int32(*(*uint8)(unsafe.Add(a, uint32(bk))))
	if iX == 0 {
		dF = dC
		dG = bm
		goto aJ
	}
	iY = iX
	iZ = dC
	i0 = bm
	dD = bk + 1
e6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dE = (i0 + iY&255) * 9
	i1 = base.I32_rotl(dE+iZ, int32(7)) * 5
	i2 = int32(*(*uint8)(unsafe.Add(a, uint32(dD))))
	if i2 != 0 {
		iY = i2
		iZ = i1
		i0 = dE
		dD = dD + 1
		goto e6
	}
	dF = i1
	dG = dE
aJ:
	dH = 0
	i3 = dG * 9
	i4 = 5
	dI = base.I32_rotl(dF+i3, int32(7)) * i4
	dJ = dI ^ i3 + base.I32_rotl(dI, int32(14))
	dK = dJ ^ dI + base.I32_rotl(dJ, int32(26))
	i5 = dK ^ dJ + base.I32_rotl(dK, i4)
	m.StepsLeft = b - 1
	o7 = Fn5143(m, h, o3, bk, dH, i5^dK+base.I32_rotl(i5, int32(24)), bl+12)
	a = m.M
	b = m.StepsLeft
	o8 = *(*int32)(unsafe.Add(a, uint32(bl)+12))
	if o8 == dH {
		bn = dH
		goto ab
	}
	o9 = *(*int32)(unsafe.Add(a, uint32(o7)+16))
	bn = o9
ab:
	m.G0 = bl + 16
	dR = bn
	goto e0
e1:
	iw = iv
	ix = it
	iy = iu
	do = s + 1
e7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dp = (iy + iw&255) * 9
	iz = base.I32_rotl(dp+ix, int32(7)) * 5
	iA = int32(*(*uint8)(unsafe.Add(a, uint32(do))))
	if iA != 0 {
		iw = iA
		ix = iz
		iy = dp
		do = do + 1
		goto e7
	}
	iB = iz
	iC = dp
	goto e2
e4:
	iQ = iP
	iR = iN
	iS = iO
	dA = 8397911
e8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dB = (iS + iQ&255) * 9
	iT = base.I32_rotl(dB+iR, int32(7)) * 5
	iU = int32(*(*uint8)(unsafe.Add(a, uint32(dA))))
	if iU != 0 {
		iQ = iU
		iR = iT
		iS = dB
		dA = dA + 1
		goto e8
	}
	iV = iT
	iW = dB
	goto e5
eY:
	ja = i9
	jb = i7
	jc = i8
	dL = s + 1
e9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dM = (jc + ja&255) * 9
	jd = base.I32_rotl(dM+jb, int32(7)) * 5
	je = int32(*(*uint8)(unsafe.Add(a, uint32(dL))))
	if je != 0 {
		ja = je
		jb = jd
		jc = dM
		dL = dL + 1
		goto e9
	}
	jf = jd
	jg = dM
	goto eZ
eV:
	jp = jo
	jq = jm
	jr = jn
	dS = am + 1
fa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dT = (jr + jp&255) * 9
	js = base.I32_rotl(dT+jq, int32(7)) * 5
	jt = int32(*(*uint8)(unsafe.Add(a, uint32(dS))))
	if jt != 0 {
		jp = jt
		jq = js
		jr = dT
		dS = dS + 1
		goto fa
	}
	ju = js
	jv = dT
	goto eW
eS:
	jC = k
	bs = d
	dZ = jB
fb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	d0 = Fn5782(m, l0, jC)
	a = m.M
	b = m.StepsLeft
	po = m.ExcPending
	if po != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	bt = Fn5755(m, l0, dZ)
	a = m.M
	b = m.StepsLeft
	pp = m.ExcPending
	if pp != 0 {
		goto a
	}
	if bt == 0 {
		goto fc
	}
	pB = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	m.StepsLeft = b - 1
	Fn5751(m, l0, pB)
	a = m.M
	b = m.StepsLeft
	pC = m.ExcPending
	if pC != 0 {
		goto a
	}
	P = bs
ac:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = d0
	jJ = *(*int32)(unsafe.Add(a, uint32(dZ)+32))
	if jJ != 0 {
		jC = d0
		bs = P
		dZ = jJ
		goto fb
	}
	if P != 0 {
		goto fd
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = br
	jK = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = jK
	if bt == jK {
		goto eU
	}
	if br&1 != 0 {
		goto fe
	}
	m.StepsLeft = b - 1
	Fn5745(m, l0)
	a = m.M
	b = m.StepsLeft
	pE = m.ExcPending
	if pE != 0 {
		goto a
	}
	c = bt
	goto b
fc:
	if bs == 0 {
		goto ff
	}
	O = bs
fg:
	jD = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if jD != 0 {
		goto fh
	}
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if bu == 0 {
		P = O
		goto ac
	}
	pu = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 0 < pu {
		goto fi
	}
	jI = bu
fj:
	m.StepsLeft = b - 1
	Fn5753(m, l0, jI)
	a = m.M
	b = m.StepsLeft
	pA = m.ExcPending
	if pA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = 0
	P = O
	goto ac
ff:
	m.StepsLeft = b - 1
	pq = Fn5758(m, l0, 1)
	a = m.M
	b = m.StepsLeft
	pr = m.ExcPending
	if pr != 0 {
		goto a
	}
	O = pq
	goto fg
fh:
	m.StepsLeft = b - 1
	ps = Fn5757(m, l0, O, jD)
	a = m.M
	b = m.StepsLeft
	pt = m.ExcPending
	if pt != 0 {
		goto a
	}
	P = O
	goto ac
fi:
	jE = 0
	d1 = jE
	jF = bu
	jG = jE
fk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pv = *(*int32)(unsafe.Add(a, uint32(jF)+8))
	pw = *(*int32)(unsafe.Add(a, uint32(pv+d1)))
	m.StepsLeft = b - 1
	px = Fn5757(m, l0, O, pw)
	a = m.M
	b = m.StepsLeft
	py = m.ExcPending
	if py != 0 {
		goto a
	}
	jH = jG + 1
	d2 = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	pz = *(*int32)(unsafe.Add(a, uint32(d2)))
	if jH < pz {
		d1 = d1 + 4
		jF = d2
		jG = jH
		goto fk
	}
	jI = d2
	goto fj
fd:
	m.StepsLeft = b - 1
	Fn5751(m, l0, d0)
	a = m.M
	b = m.StepsLeft
	pD = m.ExcPending
	if pD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = P
	goto eT
fe:
	c = bt
	goto b
cj:
	pI = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if pI == 0 {
		goto ce
	}
	goto ck
cl:
	d4 = -1
	goto cm
cn:
	jP = *(*int32)(unsafe.Add(a, uint32(d3)+32))
	if jP != 0 {
		d3 = jP
		jN = d4
		goto ci
	}
	goto co
cp:
	c = -1
	goto b
cg:
	c = -1
	goto b
ad:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = jY
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = i
	c = 0
	goto b
D:
	m.StepsLeft = b - 1
	Fn5753(m, l0, eo)
	a = m.M
	b = m.StepsLeft
	qP = m.ExcPending
	if qP != 0 {
		goto a
	}
	goto ad
C:
	if C == 0 {
		goto ad
	}
	eo = C
	goto D
B:
	qN = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	m.StepsLeft = b - 1
	Fn5751(m, l0, qN)
	a = m.M
	b = m.StepsLeft
	qO = m.ExcPending
	if qO != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 0
	goto C
fl:
	en = 0
	m.StepsLeft = b - 1
	Fn5742(m, l0, 6, en, en, en)
	a = m.M
	b = m.StepsLeft
	qM = m.ExcPending
	if qM != 0 {
		goto a
	}
	goto B
bT:
	kC = 0
	m.StepsLeft = b - 1
	Fn5742(m, l0, 37, 8424985, kC, kC)
	a = m.M
	b = m.StepsLeft
	qL = m.ExcPending
	if qL != 0 {
		goto a
	}
	goto B
bS:
	p1 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if p1 <= 0 {
		goto fm
	}
	p2 = *(*int32)(unsafe.Add(a, uint32(i)))
	jZ = 0
	d7 = jZ
	D = jZ
fn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = 0
	p3 = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	j0 = *(*int32)(unsafe.Add(a, uint32(p3+d7<<2)))
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = j0
	j1 = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if j1 != 0 {
		goto fo
	}
	kg = 0
	m.StepsLeft = b - 1
	Fn5742(m, l0, 37, 8424985, kg, kg)
	a = m.M
	b = m.StepsLeft
	qg = m.ExcPending
	if qg != 0 {
		goto a
	}
aK:
	kh = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if kh == 0 {
		R = D
		goto p
	}
	m.StepsLeft = b - 1
	Fn5751(m, l0, kh)
	a = m.M
	b = m.StepsLeft
	qi = m.ExcPending
	if qi != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 0
	R = D
p:
	ki = d7 + 1
	qj = *(*int32)(unsafe.Add(a, uint32(Q)))
	if ki < qj {
		d7 = ki
		D = R
		goto fn
	}
	el = Q
	kw = R
	kx = p2
	goto b6
fm:
	eo = Q
	goto D
fp:
	ed = 0
	m.StepsLeft = b - 1
	Fn5742(m, l0, 6, ed, ed, ed)
	a = m.M
	b = m.StepsLeft
	qh = m.ExcPending
	if qh != 0 {
		goto a
	}
	goto aK
fo:
	d8 = j1
	j2 = 0
	j3 = j0
fq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if j3 == 0 {
		goto fr
	}
fs:
	m.StepsLeft = b - 1
	j4 = Fn5755(m, l0, d8)
	a = m.M
	b = m.StepsLeft
	p5 = m.ExcPending
	if p5 != 0 {
		goto a
	}
	if j4 < 0 {
		goto ft
	}
	d9 = j2
fu:
	if j4 == -1 {
		goto aL
	}
	j5 = *(*int32)(unsafe.Add(a, uint32(d8)+32))
	if j5 == 0 {
		goto aL
	}
	p6 = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	d8 = j5
	j2 = d9
	j3 = p6
	goto fq
fv:
	if d9 != 0 {
		goto aK
	}
	j6 = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if j6 != 0 {
		goto fw
	}
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if bv == 0 {
		R = D
		goto p
	}
	p9 = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 0 < p9 {
		goto fx
	}
	ke = bv
	kf = D
fy:
	m.StepsLeft = b - 1
	Fn5753(m, l0, ke)
	a = m.M
	b = m.StepsLeft
	qf = m.ExcPending
	if qf != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = 0
	R = kf
	goto p
fr:
	p4 = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if p4 == 0 {
		goto fp
	}
	goto fs
ft:
	d9 = -1
	goto fu
aL:
	goto fv
fw:
	m.StepsLeft = b - 1
	p7 = Fn5757(m, l0, i, j6)
	a = m.M
	b = m.StepsLeft
	p8 = m.ExcPending
	if p8 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 0
	j7 = 1
	if p7 == j7 {
		goto fz
	}
	j8 = D
fA:
	R = j8
	goto p
fz:
	j8 = j7
	goto fA
fx:
	j9 = 0
	ea = j9
	ka = bv
	kb = j9
	kc = D
fB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qa = *(*int32)(unsafe.Add(a, uint32(ka)+8))
	qb = *(*int32)(unsafe.Add(a, uint32(qa+ea)))
	m.StepsLeft = b - 1
	qc = Fn5757(m, l0, i, qb)
	a = m.M
	b = m.StepsLeft
	qd = m.ExcPending
	if qd != 0 {
		goto a
	}
	if qc == 1 {
		goto fC
	}
	eb = kc
fD:
	kd = kb + 1
	ec = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	qe = *(*int32)(unsafe.Add(a, uint32(ec)))
	if kd < qe {
		ea = ea + 4
		ka = ec
		kb = kd
		kc = eb
		goto fB
	}
	ke = ec
	kf = eb
	goto fy
fC:
	eb = 1
	goto fD
bV:
	ql = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if ql == 0 {
		goto fl
	}
	goto bW
bX:
	ef = -1
	goto bY
bZ:
	km = *(*int32)(unsafe.Add(a, uint32(ee)+32))
	if km != 0 {
		ee = km
		kk = ef
		goto bU
	}
	goto b0
b1:
	m.StepsLeft = b - 1
	qn = Fn5757(m, l0, i, ko)
	a = m.M
	b = m.StepsLeft
	qo = m.ExcPending
	if qo != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 0
	if qn == 1 {
		bx = C
		S = kn
		goto b7
	}
	goto C
b2:
	kp = 0
	eh = kp
	kq = bw
	kr = kp
	ks = eg
fE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qq = *(*int32)(unsafe.Add(a, uint32(kq)+8))
	qr = *(*int32)(unsafe.Add(a, uint32(qq+eh)))
	m.StepsLeft = b - 1
	qs = Fn5757(m, l0, i, qr)
	a = m.M
	b = m.StepsLeft
	qt = m.ExcPending
	if qt != 0 {
		goto a
	}
	if qs == 1 {
		goto fF
	}
	ei = ks
fG:
	kt = kr + 1
	ej = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	qu = *(*int32)(unsafe.Add(a, uint32(ej)))
	if kt < qu {
		eh = eh + 4
		kq = ej
		kr = kt
		ks = ei
		goto fE
	}
	ek = ej
	ku = ei
	goto b3
fF:
	ei = 1
	goto fG
b4:
	kv = ek
	goto b5
b8:
	qx = *(*int32)(unsafe.Add(a, uint32(i)+8))
	qy = *(*int32)(unsafe.Add(a, uint32(qx+S<<2)))
	m.StepsLeft = b - 1
	qz = Fn5782(m, l0, qy)
	a = m.M
	b = m.StepsLeft
	qA = m.ExcPending
	if qA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = qz
	C = bx
	goto as
b9:
	m.StepsLeft = b - 1
	qB = Fn5758(m, l0, ky)
	a = m.M
	b = m.StepsLeft
	qC = m.ExcPending
	if qC != 0 {
		goto a
	}
	kz = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if kz == 0 {
		goto ad
	}
	ap = kz
	goto ca
cb:
	em = S << 2
	kA = S
fH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qE = *(*int32)(unsafe.Add(a, uint32(i)+8))
	qF = *(*int32)(unsafe.Add(a, uint32(qE+em)))
	m.StepsLeft = b - 1
	qG = Fn5782(m, l0, qF)
	a = m.M
	b = m.StepsLeft
	qH = m.ExcPending
	if qH != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	qI = Fn5757(m, l0, ap, qG)
	a = m.M
	b = m.StepsLeft
	qJ = m.ExcPending
	if qJ != 0 {
		goto a
	}
	kB = kA + 1
	qK = *(*int32)(unsafe.Add(a, uint32(i)))
	if kB < qK {
		em = em + 4
		kA = kB
		goto fH
	}
	goto cc
fI:
	es = 0
	m.StepsLeft = b - 1
	Fn5742(m, l0, 6, es, es, es)
	a = m.M
	b = m.StepsLeft
	q9 = m.ExcPending
	if q9 != 0 {
		goto a
	}
	goto ar
bP:
	ep = kD
	kE = 0
fJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qR = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if qR == 0 {
		goto fK
	}
fL:
	m.StepsLeft = b - 1
	kF = Fn5755(m, l0, ep)
	a = m.M
	b = m.StepsLeft
	qT = m.ExcPending
	if qT != 0 {
		goto a
	}
	if kF < 0 {
		goto fM
	}
	eq = kE
fN:
	if kF != -1 {
		goto fO
	}
fP:
	if eq != 0 {
		goto ar
	}
	kH = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if kH != 0 {
		goto fQ
	}
	m.StepsLeft = b - 1
	er = Fn5758(m, l0, 1)
	a = m.M
	b = m.StepsLeft
	qW = m.ExcPending
	if qW != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = er
	if er == 0 {
		goto fR
	}
	m.StepsLeft = b - 1
	q0 = Fn5757(m, l0, er, bz)
	a = m.M
	b = m.StepsLeft
	q1 = m.ExcPending
	if q1 != 0 {
		goto a
	}
	q2 = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	q3 = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	m.StepsLeft = b - 1
	q4 = Fn5757(m, l0, q2, q3)
	a = m.M
	b = m.StepsLeft
	q5 = m.ExcPending
	if q5 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 0
fS:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = by
	q6 = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if q6 <= T {
		c = d
		goto b
	}
	m.StepsLeft = b - 1
	Fn5759(m, l0, T)
	a = m.M
	b = m.StepsLeft
	q7 = m.ExcPending
	if q7 != 0 {
		goto a
	}
	c = d
	goto b
fK:
	qS = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if qS == 0 {
		goto fI
	}
	goto fL
fM:
	eq = -1
	goto fN
fO:
	kG = *(*int32)(unsafe.Add(a, uint32(ep)+32))
	if kG != 0 {
		ep = kG
		kE = eq
		goto fJ
	}
	goto fP
fQ:
	m.StepsLeft = b - 1
	qU = Fn5757(m, l0, kH, bz)
	a = m.M
	b = m.StepsLeft
	qV = m.ExcPending
	if qV != 0 {
		goto a
	}
	goto fS
fR:
	m.StepsLeft = b - 1
	Fn5751(m, l0, bz)
	a = m.M
	b = m.StepsLeft
	qX = m.ExcPending
	if qX != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = by
	kI = -1
	qY = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if qY <= T {
		c = kI
		goto b
	}
	m.StepsLeft = b - 1
	Fn5759(m, l0, T)
	a = m.M
	b = m.StepsLeft
	qZ = m.ExcPending
	if qZ != 0 {
		goto a
	}
	c = kI
	goto b
bQ:
	m.StepsLeft = b - 1
	Fn5751(m, l0, kK)
	a = m.M
	b = m.StepsLeft
	ra = m.ExcPending
	if ra != 0 {
		goto a
	}
	goto bR
bl:
	E = g
fT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kL = *(*int32)(unsafe.Add(a, uint32(E)+4))
	if 20 < uint32(kL) {
		f = E
		goto y
	}
	kM = int32(1) << (uint(kL) % 32)
	if kM&1573248 != 0 {
		goto q
	}
	if kM&24 == 0 {
		f = E
		goto y
	}
	rd = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	if rd&4 != 0 {
		goto q
	}
	kN = *(*int32)(unsafe.Add(a, uint32(E)+40))
	if kN == 0 {
		goto q
	}
	eu = kN
fU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	re = int32(*(*uint8)(unsafe.Add(a, uint32(eu))))
	switch re {
	case 0:
		goto q
	default:
		f = E
		goto y
	case 9, 10, 13, 32:
		goto fV
	}
fW:
	goto bm
q:
	kO = *(*int32)(unsafe.Add(a, uint32(E)+24))
	if kO != 0 {
		E = kO
		goto fT
	}
	goto fW
fV:
	eu = eu + 1
	goto fU
bn:
	rf = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	kP = 0
	m.StepsLeft = b - 1
	Fn5742(m, l0, 22, rf, kP, kP)
	a = m.M
	b = m.StepsLeft
	rg = m.ExcPending
	if rg != 0 {
		goto a
	}
	kQ = -1
	rh = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	if rh&1 != 0 {
		c = kQ
		goto b
	}
	m.StepsLeft = b - 1
	Fn5745(m, l0)
	a = m.M
	b = m.StepsLeft
	ri = m.ExcPending
	if ri != 0 {
		goto a
	}
	c = kQ
	goto b
bo:
	ev = 0
	m.StepsLeft = b - 1
	Fn5742(m, l0, 23, ev, ev, ev)
	a = m.M
	b = m.StepsLeft
	rk = m.ExcPending
	if rk != 0 {
		goto a
	}
	kR = -1
	rl = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	if rl&1 != 0 {
		c = kR
		goto b
	}
	m.StepsLeft = b - 1
	Fn5745(m, l0)
	a = m.M
	b = m.StepsLeft
	rm = m.ExcPending
	if rm != 0 {
		goto a
	}
	c = kR
	goto b
bp:
	kS = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if kS != 0 {
		goto fX
	}
fY:
	bA = 0
ae:
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = bA
	if et == 0 {
		c = d
		goto b
	}
	kX = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if kX == 0 {
		c = d
		goto b
	}
	bB = kX
fZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kY = *(*int32)(unsafe.Add(a, uint32(bB)))
	if kY == 13 {
		goto f0
	}
	eB = kY
	k2 = bB
f1:
	if eB == 19 {
		goto f2
	}
	k5 = eB
f3:
	if k5&-2 == 22 {
		goto af
	}
	c = 0
	goto b
fX:
	F = kS
f4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kT = *(*int32)(unsafe.Add(a, uint32(F)+4))
	if 20 < uint32(kT) {
		bA = F
		goto ae
	}
	kU = int32(1) << (uint(kT) % 32)
	if kU&1573248 != 0 {
		goto r
	}
	if kU&24 == 0 {
		bA = F
		goto ae
	}
	ro = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	if ro&4 != 0 {
		goto r
	}
	kV = *(*int32)(unsafe.Add(a, uint32(F)+40))
	if kV == 0 {
		goto r
	}
	ew = kV
f5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rp = int32(*(*uint8)(unsafe.Add(a, uint32(ew))))
	switch rp {
	case 0:
		goto r
	default:
		bA = F
		goto ae
	case 9, 10, 13, 32:
		goto f6
	}
f7:
	goto fY
r:
	kW = *(*int32)(unsafe.Add(a, uint32(F)+24))
	if kW != 0 {
		F = kW
		goto f4
	}
	goto f7
f6:
	ew = ew + 1
	goto f5
f8:
	c = 0
	goto b
af:
	bC = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if bC <= 0 {
		goto f9
	}
	k7 = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = bC - k7
	rv = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	k8 = rv + bC*24
	if bC != k7 {
		goto ga
	}
	eG = 0
gb:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = eG
	U = k8 - 24
	rw = int32(*(*uint8)(unsafe.Add(a, uint32(U)+4)))
	if rw&1 != 0 {
		goto gc
	}
	eH = eG
gd:
	if eH != 0 {
		bB = eH
		goto fZ
	}
	goto f8
f0:
	ex = *(*int32)(unsafe.Add(a, uint32(bB)+20))
	ey = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if ex == ey {
		goto ge
	}
	if ex == 0 {
		goto gf
	}
	if ey == 0 {
		goto gg
	}
	ez = ex
	eA = ey
gh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kZ = int32(*(*uint8)(unsafe.Add(a, uint32(ez))))
	rq = int32(*(*uint8)(unsafe.Add(a, uint32(eA))))
	if kZ != rq {
		goto gi
	}
	k0 = 1
	if kZ != 0 {
		ez = ez + k0
		eA = eA + k0
		goto gh
	}
	aq = 1
s:
	if aq != 0 {
		goto af
	}
	k1 = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	rr = *(*int32)(unsafe.Add(a, uint32(k1)))
	eB = rr
	k2 = k1
	goto f1
ge:
	aq = 1
	goto s
gf:
	aq = 0
	goto s
gg:
	aq = 0
	goto s
gi:
	aq = 0
	goto s
f2:
	eC = *(*int32)(unsafe.Add(a, uint32(k2)+16))
	eD = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if eC == eD {
		goto gj
	}
	if eC == 0 {
		goto gk
	}
	if eD == 0 {
		goto gl
	}
	eE = eC
	eF = eD
gm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k3 = int32(*(*uint8)(unsafe.Add(a, uint32(eE))))
	rs = int32(*(*uint8)(unsafe.Add(a, uint32(eF))))
	if k3 != rs {
		goto gn
	}
	k4 = 1
	if k3 != 0 {
		eE = eE + k4
		eF = eF + k4
		goto gm
	}
	ar = 1
t:
	if ar != 0 {
		goto af
	}
	rt = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	ru = *(*int32)(unsafe.Add(a, uint32(rt)))
	k5 = ru
	goto f3
gj:
	ar = 1
	goto t
gk:
	ar = 0
	goto t
gl:
	ar = 0
	goto t
gn:
	ar = 0
	goto t
f9:
	k6 = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = k6
	c = k6
	goto b
ga:
	eG = k8 - 48
	goto gb
gc:
	k9 = *(*int32)(unsafe.Add(a, uint32(U)+16))
	if k9 != 0 {
		goto gp
	}
gq:
	*(*int32)(unsafe.Add(a, uint32(U)+16)) = 0
	la = *(*int32)(unsafe.Add(a, uint32(U)+20))
	if la != 0 {
		goto gr
	}
gs:
	lb = 0
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = lb
	*(*int32)(unsafe.Add(a, uint32(U)+20)) = lb
	rB = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	eH = rB
	goto gd
gp:
	rx = *(*int32)(unsafe.Add(a, _consts[27]))
	m.StepsLeft = b - 1
	m.T0[rx].(func(*base.Module, int32))(m, k9)
	a = m.M
	b = m.StepsLeft
	ry = m.ExcPending
	if ry != 0 {
		goto a
	}
	goto gq
gr:
	rz = *(*int32)(unsafe.Add(a, _consts[27]))
	m.StepsLeft = b - 1
	m.T0[rz].(func(*base.Module, int32))(m, la)
	a = m.M
	b = m.StepsLeft
	rA = m.ExcPending
	if rA != 0 {
		goto a
	}
	goto gs
bq:
	lc = -1
	rE = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	if rE&1 != 0 {
		c = lc
		goto b
	}
	m.StepsLeft = b - 1
	Fn5745(m, l0)
	a = m.M
	b = m.StepsLeft
	rF = m.ExcPending
	if rF != 0 {
		goto a
	}
	c = lc
	goto b
br:
	m.StepsLeft = b - 1
	Fn5759(m, l0, et)
	a = m.M
	b = m.StepsLeft
	rG = m.ExcPending
	if rG != 0 {
		goto a
	}
	goto bs
bu:
	eI = *(*int32)(unsafe.Add(a, uint32(bD)+20))
	eJ = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if eI == eJ {
		goto gt
	}
	if eI == 0 {
		goto gu
	}
	if eJ == 0 {
		goto gv
	}
	eK = eI
	eL = eJ
gw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lg = int32(*(*uint8)(unsafe.Add(a, uint32(eK))))
	rH = int32(*(*uint8)(unsafe.Add(a, uint32(eL))))
	if lg != rH {
		goto gx
	}
	lh = 1
	if lg != 0 {
		eK = eK + lh
		eL = eL + lh
		goto gw
	}
	as = 1
u:
	if as != 0 {
		goto ak
	}
	li = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	rI = *(*int32)(unsafe.Add(a, uint32(li)))
	lj = li
	eM = rI
	goto bv
gt:
	as = 1
	goto u
gu:
	as = 0
	goto u
gv:
	as = 0
	goto u
gx:
	as = 0
	goto u
bw:
	eN = *(*int32)(unsafe.Add(a, uint32(lj)+16))
	eO = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if eN == eO {
		goto gy
	}
	if eN == 0 {
		goto gz
	}
	if eO == 0 {
		goto gA
	}
	eP = eN
	eQ = eO
gB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lk = int32(*(*uint8)(unsafe.Add(a, uint32(eP))))
	rJ = int32(*(*uint8)(unsafe.Add(a, uint32(eQ))))
	if lk != rJ {
		goto gC
	}
	ll = 1
	if lk != 0 {
		eP = eP + ll
		eQ = eQ + ll
		goto gB
	}
	at = 1
v:
	if at != 0 {
		goto ak
	}
	rK = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	rL = *(*int32)(unsafe.Add(a, uint32(rK)))
	lm = rL
	goto bx
gy:
	at = 1
	goto v
gz:
	at = 0
	goto v
gA:
	at = 0
	goto v
gC:
	at = 0
	goto v
by:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 0
	goto e
bz:
	eR = lo - 48
	goto bA
bB:
	lp = *(*int32)(unsafe.Add(a, uint32(V)+16))
	if lp != 0 {
		goto gD
	}
gE:
	*(*int32)(unsafe.Add(a, uint32(V)+16)) = 0
	lq = *(*int32)(unsafe.Add(a, uint32(V)+20))
	if lq != 0 {
		goto gF
	}
gG:
	lr = 0
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = lr
	*(*int32)(unsafe.Add(a, uint32(V)+20)) = lr
	rS = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	eS = rS
	goto bC
gD:
	rO = *(*int32)(unsafe.Add(a, _consts[27]))
	m.StepsLeft = b - 1
	m.T0[rO].(func(*base.Module, int32))(m, lp)
	a = m.M
	b = m.StepsLeft
	rP = m.ExcPending
	if rP != 0 {
		goto a
	}
	goto gE
gF:
	rQ = *(*int32)(unsafe.Add(a, _consts[27]))
	m.StepsLeft = b - 1
	m.T0[rQ].(func(*base.Module, int32))(m, lq)
	a = m.M
	b = m.StepsLeft
	rR = m.ExcPending
	if rR != 0 {
		goto a
	}
	goto gG
bD:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = bF - 4
	goto bE
bF:
	lu = -1
	rU = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	if rU&1 != 0 {
		c = lu
		goto b
	}
	m.StepsLeft = b - 1
	Fn5745(m, l0)
	a = m.M
	b = m.StepsLeft
	rV = m.ExcPending
	if rV != 0 {
		goto a
	}
	c = lu
	goto b
ao:
	m.StepsLeft = b - 1
	s3 = Fn5750(m, l0, 1)
	a = m.M
	b = m.StepsLeft
	s4 = m.ExcPending
	if s4 != 0 {
		goto a
	}
	fb = mk
	fc = s3
	goto ap
bG:
	tP = *(*int64)(unsafe.Add(a, uint32(l0)+60))
	m.StepsLeft = b - 1
	eU = Fn5748(m, l0, f)
	a = m.M
	b = m.StepsLeft
	r1 = m.ExcPending
	if r1 != 0 {
		goto a
	}
	lx = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = lx
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = eU
	ly = *(*int32)(unsafe.Add(a, uint32(eU)+4))
	lz = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	if lz == lx {
		eW = -1
		goto aM
	}
	lA = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	m.StepsLeft = b - 1
	W = Fn5084(m, lz, 2977, l0)
	a = m.M
	b = m.StepsLeft
	r2 = m.ExcPending
	if r2 != 0 {
		goto a
	}
	lB = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = lB
	if ly == lB {
		goto aN
	}
	n = ly
gH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r3 = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	*(*int32)(unsafe.Add(a, uint32(r3)+4)) = n
	r4 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	switch r4 - 1 {
	case 0:
		goto gI
	default:
	case 2, 3:
		goto gJ
	}
ag:
	lM = *(*int32)(unsafe.Add(a, uint32(n)+24))
	if lM != 0 {
		n = lM
		goto gH
	}
aN:
	lN = 0
	m.StepsLeft = b - 1
	sh = Fn5086(m, W, lN, lN)
	a = m.M
	b = m.StepsLeft
	si = m.ExcPending
	if si != 0 {
		goto a
	}
	switch sh {
	case 0:
		goto gK
	case 1:
		goto gL
	default:
	}
aO:
	m.StepsLeft = b - 1
	Fn5085(m, W)
	a = m.M
	b = m.StepsLeft
	sm = m.ExcPending
	if sm != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = lA
	eW = -1
aM:
	sq = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	*(*int64)(unsafe.Add(a, uint32(l0)+60)) = tP
	lP = *(*int32)(unsafe.Add(a, uint32(sq)+4))
	m.StepsLeft = b - 1
	Fn5751(m, l0, eU)
	a = m.M
	b = m.StepsLeft
	sr = m.ExcPending
	if sr != 0 {
		goto a
	}
	if eW != 0 {
		goto gM
	}
	bH = au
gN:
	eX = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if eX != 0 {
		goto gO
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if bJ != 0 {
		goto gP
	}
gQ:
	if bH == 0 {
		mk = bJ
		goto ao
	}
	fb = bJ
	fc = -1
	goto ap
aP:
	sf = *(*int32)(unsafe.Add(a, uint32(lJ)+8))
	lL = 0
	m.StepsLeft = b - 1
	Fn5742(m, l0, lK, sf, lL, lL)
	a = m.M
	b = m.StepsLeft
	sg = m.ExcPending
	if sg != 0 {
		goto a
	}
	goto aN
gI:
	lG = *(*int32)(unsafe.Add(a, uint32(n)+8))
	lH = *(*int32)(unsafe.Add(a, uint32(n)+36))
	if lH != 0 {
		goto gR
	}
	m.StepsLeft = b - 1
	sd = Fn5086(m, W, lG, l0)
	a = m.M
	b = m.StepsLeft
	se = m.ExcPending
	if se != 0 {
		goto a
	}
	lI = sd
gS:
	if 0 <= lI {
		goto ag
	}
	lJ = n
	lK = 38
	goto aP
gJ:
	if n == 0 {
		goto aQ
	}
	lC = 1
	r5 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if uint32(lC) < uint32(r5-3) {
		goto aQ
	}
	lD = *(*int32)(unsafe.Add(a, uint32(n)+40))
	if lD == 0 {
		lE = lC
		goto gT
	}
	eV = lD
gU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r6 = int32(*(*uint8)(unsafe.Add(a, uint32(eV))))
	switch r6 {
	case 0:
		goto gV
	default:
	case 9, 10, 13, 32:
		goto gW
	}
aQ:
	lE = 0
gT:
	lF = lE
gX:
	if lF != 0 {
		goto ag
	}
	m.StepsLeft = b - 1
	r7 = Fn5086(m, W, 8420205, l0)
	a = m.M
	b = m.StepsLeft
	r8 = m.ExcPending
	if r8 != 0 {
		goto a
	}
	if 0 <= r7 {
		goto ag
	}
	r9 = *(*int32)(unsafe.Add(a, uint32(n)+20))
	lJ = r9
	lK = 39
	goto aP
gV:
	lF = 1
	goto gX
gW:
	eV = eV + 1
	goto gU
gR:
	sa = *(*int32)(unsafe.Add(a, uint32(lH)+8))
	m.StepsLeft = b - 1
	sb = Fn5090(m, W, lG, sa, l0)
	a = m.M
	b = m.StepsLeft
	sc = m.ExcPending
	if sc != 0 {
		goto a
	}
	lI = sb
	goto gS
gL:
	sn = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	*(*int32)(unsafe.Add(a, uint32(sn)+4)) = 0
	m.StepsLeft = b - 1
	Fn5085(m, W)
	a = m.M
	b = m.StepsLeft
	so = m.ExcPending
	if so != 0 {
		goto a
	}
	sp = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = lA
	eW = sp
	goto aM
gK:
	lO = 0
	m.StepsLeft = b - 1
	Fn5742(m, l0, 22, 8993003, lO, lO)
	a = m.M
	b = m.StepsLeft
	sj = m.ExcPending
	if sj != 0 {
		goto a
	}
	sk = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	if sk&1 != 0 {
		goto aO
	}
	m.StepsLeft = b - 1
	Fn5745(m, l0)
	a = m.M
	b = m.StepsLeft
	sl = m.ExcPending
	if sl != 0 {
		goto a
	}
	goto aO
gM:
	bH = -1
	goto gN
gO:
	ss = *(*int32)(unsafe.Add(a, uint32(eX)))
	if ss <= 0 {
		goto gY
	}
	eY = 0
	lQ = eX
	lR = d
gZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	st = *(*int32)(unsafe.Add(a, uint32(lQ)+8))
	lS = *(*int32)(unsafe.Add(a, uint32(st+eY)))
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = lS
	*(*int32)(unsafe.Add(a, uint32(lS)+4)) = lP
	m.StepsLeft = b - 1
	su = Fn5750(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	sv = m.ExcPending
	if sv != 0 {
		goto a
	}
	if su == 0 {
		goto g0
	}
	lT = lR + 1
	lU = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	sw = *(*int32)(unsafe.Add(a, uint32(lU)))
	if lT < sw {
		eY = eY + 4
		lQ = lU
		lR = lT
		goto gZ
	}
gY:
	sx = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = sx | 1
	m.StepsLeft = b - 1
	Fn5752(m, l0)
	a = m.M
	b = m.StepsLeft
	sy = m.ExcPending
	if sy != 0 {
		goto a
	}
	lV = 1
g1:
	eZ = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	sz = *(*int32)(unsafe.Add(a, uint32(eZ)))
	if 0 < sz {
		goto g2
	}
	l2 = eZ
g3:
	m.StepsLeft = b - 1
	Fn5753(m, l0, l2)
	a = m.M
	b = m.StepsLeft
	sE = m.ExcPending
	if sE != 0 {
		goto a
	}
	bI = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = bI
	if base.B2i32(bH == bI)&lV == bI {
		bM = bH
		goto aq
	}
	bN = -1
	bO = bI
	goto z
g0:
	lV = 0
	goto g1
g2:
	lW = 0
	e0 = lW
	lX = eZ
	lY = lW
g4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	sA = *(*int32)(unsafe.Add(a, uint32(lX)+8))
	sB = *(*int32)(unsafe.Add(a, uint32(sA+e0)))
	m.StepsLeft = b - 1
	Fn5751(m, l0, sB)
	a = m.M
	b = m.StepsLeft
	sC = m.ExcPending
	if sC != 0 {
		goto a
	}
	lZ = lY + 1
	e1 = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	sD = *(*int32)(unsafe.Add(a, uint32(e1)))
	if lZ < sD {
		e0 = e0 + 4
		lX = e1
		lY = lZ
		goto g4
	}
	l2 = e1
	goto g3
gP:
	*(*int32)(unsafe.Add(a, uint32(bJ)+4)) = lP
	goto gQ
g5:
	e5 = 0
	m.StepsLeft = b - 1
	Fn5742(m, l0, 6, e5, e5, e5)
	a = m.M
	b = m.StepsLeft
	sJ = m.ExcPending
	if sJ != 0 {
		goto a
	}
	e6 = -1
	goto an
bH:
	e3 = e2
	l3 = d
g6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	sF = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if sF == 0 {
		goto g7
	}
g8:
	m.StepsLeft = b - 1
	l4 = Fn5755(m, l0, e3)
	a = m.M
	b = m.StepsLeft
	sH = m.ExcPending
	if sH != 0 {
		goto a
	}
	if l4 < 0 {
		goto g9
	}
	e4 = l3
ha:
	if l4 != -1 {
		goto hb
	}
hc:
	e6 = e4
	goto an
g7:
	sG = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if sG == 0 {
		goto g5
	}
	goto g8
g9:
	e4 = -1
	goto ha
hb:
	l5 = *(*int32)(unsafe.Add(a, uint32(e3)+32))
	if l5 != 0 {
		e3 = l5
		l3 = e4
		goto g6
	}
	goto hc
bI:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = bG
	sL = *(*int32)(unsafe.Add(a, uint32(f)+8))
	l7 = 0
	m.StepsLeft = b - 1
	Fn5742(m, l0, 25, sL, l7, l7)
	a = m.M
	b = m.StepsLeft
	sM = m.ExcPending
	if sM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 0
	goto bJ
bK:
	sP = *(*int32)(unsafe.Add(a, uint32(e7)))
	if sP <= 0 {
		goto hd
	}
	e8 = 0
	l9 = e7
	ma = d
he:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	sQ = *(*int32)(unsafe.Add(a, uint32(l9)+8))
	sR = *(*int32)(unsafe.Add(a, uint32(sQ+e8)))
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = sR
	m.StepsLeft = b - 1
	sS = Fn5750(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	sT = m.ExcPending
	if sT != 0 {
		goto a
	}
	if sS == 0 {
		goto hf
	}
	mb = ma + 1
	mc = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	sU = *(*int32)(unsafe.Add(a, uint32(mc)))
	if mb < sU {
		e8 = e8 + 4
		l9 = mc
		ma = mb
		goto he
	}
hd:
	sV = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = sV | 1
	m.StepsLeft = b - 1
	Fn5752(m, l0)
	a = m.M
	b = m.StepsLeft
	sW = m.ExcPending
	if sW != 0 {
		goto a
	}
	md = 1
hg:
	e9 = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	sX = *(*int32)(unsafe.Add(a, uint32(e9)))
	if 0 < sX {
		goto hh
	}
	mi = e9
hi:
	m.StepsLeft = b - 1
	Fn5753(m, l0, mi)
	a = m.M
	b = m.StepsLeft
	s2 = m.ExcPending
	if s2 != 0 {
		goto a
	}
	bL = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = bL
	if base.B2i32(av == bL)&md == bL {
		bM = av
		goto aq
	}
	bN = -1
	bO = bL
	goto z
hf:
	md = 0
	goto hg
hh:
	sY = *(*int32)(unsafe.Add(a, uint32(e9)+8))
	bK = 0
	me = sY
	mf = d
hj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	sZ = *(*int32)(unsafe.Add(a, uint32(bK+me)))
	m.StepsLeft = b - 1
	Fn5751(m, l0, sZ)
	a = m.M
	b = m.StepsLeft
	s0 = m.ExcPending
	if s0 != 0 {
		goto a
	}
	fa = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	mg = *(*int32)(unsafe.Add(a, uint32(fa)+8))
	*(*int32)(unsafe.Add(a, uint32(mg+bK))) = 0
	mh = mf + 1
	s1 = *(*int32)(unsafe.Add(a, uint32(fa)))
	if mh < s1 {
		bK = bK + 4
		me = mg
		mf = mh
		goto hj
	}
	mi = fa
	goto hi
bL:
	bN = bM
	bO = 0
	goto z
bM:
	ml = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if ml != 0 {
		goto hk
	}
hl:
	bP = 0
ah:
	*(*int32)(unsafe.Add(a, uint32(bG)+4)) = bP
	goto bN
hk:
	G = ml
hm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mm = *(*int32)(unsafe.Add(a, uint32(G)+4))
	if 20 < uint32(mm) {
		bP = G
		goto ah
	}
	mn = int32(1) << (uint(mm) % 32)
	if mn&1573248 != 0 {
		goto w
	}
	if mn&24 == 0 {
		bP = G
		goto ah
	}
	s6 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	if s6&4 != 0 {
		goto w
	}
	mo = *(*int32)(unsafe.Add(a, uint32(G)+40))
	if mo == 0 {
		goto w
	}
	fd = mo
hn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s7 = int32(*(*uint8)(unsafe.Add(a, uint32(fd))))
	switch s7 {
	case 0:
		goto w
	default:
		bP = G
		goto ah
	case 9, 10, 13, 32:
		goto ho
	}
hp:
	goto hl
w:
	mp = *(*int32)(unsafe.Add(a, uint32(G)+24))
	if mp != 0 {
		G = mp
		goto hm
	}
	goto hp
ho:
	fd = fd + 1
	goto hn
bO:
	if bF&1 != 0 {
		c = bN
		goto b
	}
	m.StepsLeft = b - 1
	Fn5745(m, l0)
	a = m.M
	b = m.StepsLeft
	s8 = m.ExcPending
	if s8 != 0 {
		goto a
	}
	c = 0
	goto b
bj:
	aw = g
hq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mr = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	if 8 < uint32(mr) {
		goto hr
	}
	if int32(1)<<(uint(mr)%32)&408 == 0 {
		goto hs
	}
	ms = *(*int32)(unsafe.Add(a, uint32(aw)+24))
	if ms != 0 {
		aw = ms
		goto hq
	}
	goto bk
hr:
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = aw
	c = d
	goto b
hs:
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = aw
	c = d
	goto b
bi:
	tq = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	*(*int32)(unsafe.Add(a, uint32(tq)+4)) = 0
	goto aj
bh:
	to = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	my = 0
	m.StepsLeft = b - 1
	Fn5742(m, l0, 31, to, my, my)
	a = m.M
	b = m.StepsLeft
	tp = m.ExcPending
	if tp != 0 {
		goto a
	}
	goto aj
ht:
	tj = *(*int32)(unsafe.Add(a, uint32(g)+20))
	tk = *(*int32)(unsafe.Add(a, uint32(tj)+8))
	mw = 0
	m.StepsLeft = b - 1
	Fn5742(m, l0, 28, tk, mw, mw)
	a = m.M
	b = m.StepsLeft
	tl = m.ExcPending
	if tl != 0 {
		goto a
	}
	mx = -1
	if ax == 0 {
		c = mx
		goto b
	}
	tm = *(*int32)(unsafe.Add(a, _consts[27]))
	m.StepsLeft = b - 1
	m.T0[tm].(func(*base.Module, int32))(m, ax)
	a = m.M
	b = m.StepsLeft
	tn = m.ExcPending
	if tn != 0 {
		goto a
	}
	c = mx
	goto b
be:
	bQ = g
	ax = 0
hu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	tb = *(*int32)(unsafe.Add(a, uint32(bQ)+4))
	switch tb - 1 {
	case 0:
		goto ht
	default:
		bR = ax
	case 2, 3:
		goto hv
	}
hw:
	mt = *(*int32)(unsafe.Add(a, uint32(bQ)+24))
	if mt != 0 {
		bQ = mt
		ax = bR
		goto hu
	}
	if bR != 0 {
		fe = bR
		goto bg
	}
	goto bf
hv:
	tc = *(*int32)(unsafe.Add(a, uint32(bQ)+40))
	m.StepsLeft = b - 1
	td = Fn5072(m, ax, tc)
	a = m.M
	b = m.StepsLeft
	te = m.ExcPending
	if te != 0 {
		goto a
	}
	bR = td
	goto hw
bd:
	*(*int32)(unsafe.Add(a, uint32(mD)+4)) = 0
	goto ai
bc:
	tF = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	mG = 0
	m.StepsLeft = b - 1
	Fn5742(m, l0, 32, tF, mG, mG)
	a = m.M
	b = m.StepsLeft
	tG = m.ExcPending
	if tG != 0 {
		goto a
	}
	goto ai
hx:
	tA = *(*int32)(unsafe.Add(a, uint32(g)+20))
	tB = *(*int32)(unsafe.Add(a, uint32(tA)+8))
	mE = 0
	m.StepsLeft = b - 1
	Fn5742(m, l0, 29, tB, mE, mE)
	a = m.M
	b = m.StepsLeft
	tC = m.ExcPending
	if tC != 0 {
		goto a
	}
	mF = -1
	if ay == 0 {
		c = mF
		goto b
	}
	tD = *(*int32)(unsafe.Add(a, _consts[27]))
	m.StepsLeft = b - 1
	m.T0[tD].(func(*base.Module, int32))(m, ay)
	a = m.M
	b = m.StepsLeft
	tE = m.ExcPending
	if tE != 0 {
		goto a
	}
	c = mF
	goto b
a9:
	bS = g
	ay = 0
hy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	tt = *(*int32)(unsafe.Add(a, uint32(bS)+4))
	switch tt - 1 {
	case 0:
		goto hx
	default:
		bT = ay
	case 2, 3:
		goto hz
	}
hA:
	mz = *(*int32)(unsafe.Add(a, uint32(bS)+24))
	if mz != 0 {
		bS = mz
		ay = bT
		goto hy
	}
	if bT != 0 {
		ff = bT
		goto bb
	}
	goto ba
hz:
	tu = *(*int32)(unsafe.Add(a, uint32(bS)+40))
	m.StepsLeft = b - 1
	tv = Fn5072(m, ay, tu)
	a = m.M
	b = m.StepsLeft
	tw = m.ExcPending
	if tw != 0 {
		goto a
	}
	bT = tv
	goto hA
a7:
	mI = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if mI == 0 {
		goto hB
	}
	mJ = d
hC:
	tK = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = tK + 1
	tL = *(*int32)(unsafe.Add(a, uint32(l0)))
	mK = mI
	mL = tL
	mM = mJ
	goto a8
hB:
	tJ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	mJ = tJ
	goto hC
}
func Fn5784(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, f, o, g, T, p, q, U, r, s, V, h, W, X, Y, t int32
	var Z, aa, ab, ac, u, ad, ae, v, af, ag, ah, ai, aj, ak, al, am int32
	var an, ao, ap, aq, ar, as, at, au, w, av, aw, ax, x, ay, y, az int32
	var z, aA, aB, aC, aD, aE, aF, A, aG, B, C, aH, aI, aJ, aK, aL int32
	var aM, aN, aO, aP, aQ, aR, D, aS, E, aT, aU, aV, aW, aX, aY, aZ int32
	var a0, a1, a2, a3, a4, a5, a6, a7, a8, d, F, i, G, H, I, J int32
	var j, k, l, K, L, N, O, n, P, Q, R, S, e int32
	_, _, _ = aD, aW, aZ
	if l1 == 0 {
		goto f
	}
	c = l1
	f = 0
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = 2
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	switch g {
	case 0:
		goto h
	default:
	case 2:
		goto i
	case 3:
		d = o
		goto b
	case 4:
		goto j
	case 5:
		goto k
	case 7:
		goto l
	case 8:
		goto m
	case 9:
		goto n
	case 11, 13:
		goto o
	case 15, 16:
		goto p
	case 17:
		goto q
	case 18:
		goto r
	case 19:
		goto s
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	a7 = Fn5784(m, l0, a6, g)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	d = a7
b:
	F = *(*int32)(unsafe.Add(a, uint32(c)+32))
	switch l2 - 2 {
	case 0:
		goto t
	default:
	case 6:
		e = 1
		goto c
	case 15:
		goto u
	case 16:
		goto v
	case 17:
		goto w
	}
	n = -1
	if base.B2i32(f == n)|base.B2i32(d == n) != 0 {
		e = n
		goto c
	}
	if f == 0 {
		goto x
	}
	if d == 0 {
		goto y
	}
	P = -1
	Q = 2
	if d == Q {
		goto z
	}
	R = P
A:
	if f != 2 {
		goto B
	}
	S = R
C:
	e = S
c:
	if F != 0 {
		c = F
		f = e
		goto g
	}
	m.StepsLeft = b
	return e
f:
	m.StepsLeft = b
	return 0
q:
	m.StepsLeft = b - 1
	Fn5737(m, l0, c)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	a3 = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	a4 = Fn5784(m, l0, a2, a3)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	d = a4
	goto b
h:
	d = 0
	goto b
l:
	aY = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	aZ = Fn5784(m, l0, aY, 7)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	d = 1
	goto b
k:
	aV = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	aW = Fn5784(m, l0, aV, 5)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	d = 1
	goto b
i:
	aR = *(*int32)(unsafe.Add(a, uint32(c)+24))
	D = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if D != 0 {
		goto D
	}
E:
	E = 1
F:
	m.StepsLeft = b - 1
	aT = Fn5734(m, l0, aR, E, 2)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	d = aT
	goto b
s:
	aO = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	aP = Fn5784(m, l0, aO, 19)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	d = aP
	goto b
r:
	aK = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	aL = Fn5784(m, l0, aK, 18)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5735(m, l0, c)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	d = aL
	goto b
m:
	aH = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	aI = Fn5734(m, l0, aH, 5, 8)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	d = aI
	goto b
p:
	aF = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	A = Fn5787(m, l0, aF, g)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if A != 0 {
		goto G
	}
	B = 0
H:
	if A == 2 {
		goto I
	}
	C = B
J:
	d = C
	goto b
n:
	au = *(*int32)(unsafe.Add(a, uint32(c)+4))
	w = 0
	m.StepsLeft = b - 1
	Fn5723(m, l0, au, 1067, 8969573, w, w)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aw != 0 {
		goto d
	}
	ax = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if ax != 0 {
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if ay == 0 {
		goto K
	}
	z = 0
	m.StepsLeft = b - 1
	Fn5723(m, l0, x, 1056, 8965519, z, z)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
d:
	aB = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	aD = Fn5784(m, l0, aB, aC)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	d = 0
	goto b
j:
	m.StepsLeft = b - 1
	Fn5735(m, l0, c)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)+4))
	u = 0
	m.StepsLeft = b - 1
	Fn5723(m, l0, ac, 1068, 8987866, u, u)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)+4))
	v = 0
	m.StepsLeft = b - 1
	Fn5723(m, l0, ae, 1068, 8987866, v, v)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)+36))
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	ai = Fn5736(m, l0, ag, ah)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai != 0 {
		goto L
	}
M:
	an = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	ap = Fn5736(m, l0, an, ao)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if ap != -1 {
		d = o
		goto b
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)+4))
	as = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	Fn5723(m, l0, ar, 1016, 8965731, as, 0)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	d = -1
	goto b
o:
	T = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if T != 0 {
		goto e
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if g == 13 {
		goto N
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if r != 0 {
		goto O
	}
	s = 8599186
P:
	m.StepsLeft = b - 1
	Fn5723(m, l0, p, 1101, 8963181, s, 0)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
e:
	h = int32(*(*int16)(unsafe.Add(a, uint32(c)+48)))
	if -3 <= h {
		goto Q
	}
	if h == -4 {
		d = 2
		goto b
	}
	d = base.I32_extend16_s(h + 15)
	goto b
N:
	q = 0
	m.StepsLeft = b - 1
	Fn5723(m, l0, p, 1101, 8959816, q, q)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U == 0 {
		goto e
	}
a:
	m.StepsLeft = b
	return 0
O:
	s = r
	goto P
Q:
	W = 65532
	*(*uint16)(unsafe.Add(a, uint32(c)+48)) = uint16(W)
	X = *(*int32)(unsafe.Add(a, uint32(c)+24))
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	t = Fn5784(m, l0, X, Y)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = t - 15
	*(*uint16)(unsafe.Add(a, uint32(c)+48)) = uint16(aa)
	d = t
	goto b
L:
	ak = *(*int32)(unsafe.Add(a, uint32(c)+4))
	al = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	Fn5723(m, l0, ak, 1015, 8965768, al, 0)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto M
K:
	y = 0
	m.StepsLeft = b - 1
	Fn5723(m, l0, x, 1000, 8965467, y, y)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto d
G:
	B = -1
	goto H
I:
	C = 2
	goto J
D:
	aS = *(*int32)(unsafe.Add(a, uint32(D)))
	if aS == 5 {
		E = 9
		goto F
	}
	goto E
t:
	N = -1
	if d == N {
		goto R
	}
	O = 1
S:
	e = O
	goto c
u:
	j = -1
	if base.B2i32(f == j)|base.B2i32(d == j) != 0 {
		e = j
		goto c
	}
	k = 1
	if base.B2i32(f == k)|base.B2i32(d == k) != 0 {
		e = k
		goto c
	}
	l = 2
	if d == l {
		goto T
	}
	K = 0
U:
	if f == 2 {
		goto V
	}
	L = K
W:
	e = L
	goto c
w:
	e = f
	goto c
v:
	i = -1
	if base.B2i32(f == i)|base.B2i32(d == i) != 0 {
		e = i
		goto c
	}
	if f == 0 {
		goto X
	}
	if d == 0 {
		goto Y
	}
	G = -1
	H = 2
	if d == H {
		goto Z
	}
	I = G
aa:
	if f != 2 {
		goto ab
	}
	J = I
ac:
	e = J
	goto c
X:
	e = d
	goto c
Y:
	e = f
	goto c
Z:
	I = H
	goto aa
ab:
	J = G
	goto ac
T:
	K = l
	goto U
V:
	L = l
	goto W
R:
	O = N
	goto S
x:
	e = d
	goto c
y:
	e = f
	goto c
z:
	R = Q
	goto A
B:
	S = P
	goto C
}
func Fn5785(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, f, o, g, N, p, q, O, r, s, P, h, Q, R, S, t int32
	var T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai int32
	var aj, ak, al, am, an, u, ao, v, w, ap, aq, ar, as, at, au, av int32
	var aw, ax, ay, az, x, aA, y, aB, aC, aD, aE, aF, aG, aH, aI, aJ int32
	var aK, aL, aM, aN, aO, aP, aQ, d, z, i, A, B, C, D, j, k int32
	var l, E, F, G, H, n, I, J, K, L, e int32
	_, _, _ = al, aE, aH
	if l1 == 0 {
		goto e
	}
	c = l1
	f = 0
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = 2
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	switch g {
	case 0:
		goto g
	default:
	case 2:
		goto h
	case 3:
		d = o
		goto b
	case 4:
		goto i
	case 5:
		goto j
	case 7:
		goto k
	case 8:
		goto l
	case 9:
		goto m
	case 11, 13:
		goto n
	case 15, 16:
		goto o
	case 17:
		goto p
	case 18:
		goto q
	case 19:
		goto r
	}
	aO = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	aP = Fn5785(m, l0, aO, g)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	d = aP
b:
	z = *(*int32)(unsafe.Add(a, uint32(c)+32))
	switch l2 - 2 {
	case 0:
		goto s
	default:
	case 6:
		e = 1
		goto c
	case 15:
		goto t
	case 16:
		goto u
	case 17:
		goto v
	}
	n = -1
	if base.B2i32(f == n)|base.B2i32(d == n) != 0 {
		e = n
		goto c
	}
	if f == 0 {
		goto w
	}
	if d == 0 {
		goto x
	}
	I = -1
	J = 2
	if d == J {
		goto y
	}
	K = I
z:
	if f != 2 {
		goto A
	}
	L = K
B:
	e = L
c:
	if z != 0 {
		c = z
		f = e
		goto f
	}
	m.StepsLeft = b
	return e
e:
	m.StepsLeft = b
	return 0
p:
	m.StepsLeft = b - 1
	Fn5737(m, l0, c)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aL = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	aM = Fn5785(m, l0, aK, aL)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	d = aM
	goto b
g:
	d = 0
	goto b
k:
	aG = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	aH = Fn5785(m, l0, aG, 7)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	d = 1
	goto b
j:
	aD = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	aE = Fn5785(m, l0, aD, 5)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	d = 1
	goto b
h:
	az = *(*int32)(unsafe.Add(a, uint32(c)+24))
	x = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if x != 0 {
		goto C
	}
D:
	y = 2
E:
	m.StepsLeft = b - 1
	aB = Fn5734(m, l0, az, y, 2)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	d = aB
	goto b
r:
	aw = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	ax = Fn5789(m, l0, aw, 19)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	d = ax
	goto b
q:
	as = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	at = Fn5788(m, l0, as, 18)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5735(m, l0, c)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	d = at
	goto b
l:
	ap = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	aq = Fn5734(m, l0, ap, 6, 8)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	d = aq
	goto b
o:
	an = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	u = Fn5785(m, l0, an, g)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if u != 0 {
		goto F
	}
	v = 0
G:
	if u == 2 {
		goto H
	}
	w = v
I:
	d = w
	goto b
m:
	ak = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	al = Fn5787(m, l0, ak, 9)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	d = 0
	goto b
i:
	m.StepsLeft = b - 1
	Fn5735(m, l0, c)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)+36))
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Y = Fn5736(m, l0, W, X)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y != 0 {
		goto J
	}
K:
	ad = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	af = Fn5736(m, l0, ad, ae)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af != -1 {
		d = o
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	Fn5723(m, l0, ah, 1016, 8965731, ai, 0)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	d = -1
	goto b
n:
	N = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if N != 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if g == 13 {
		goto L
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if r != 0 {
		goto M
	}
	s = 8599186
N:
	m.StepsLeft = b - 1
	Fn5723(m, l0, p, 1101, 8963181, s, 0)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
d:
	h = int32(*(*int16)(unsafe.Add(a, uint32(c)+48)))
	if -3 <= h {
		goto O
	}
	if h == -4 {
		d = 2
		goto b
	}
	d = base.I32_extend16_s(h + 15)
	goto b
L:
	q = 0
	m.StepsLeft = b - 1
	Fn5723(m, l0, p, 1101, 8959816, q, q)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O == 0 {
		goto d
	}
a:
	m.StepsLeft = b
	return 0
M:
	s = r
	goto N
O:
	Q = 65532
	*(*uint16)(unsafe.Add(a, uint32(c)+48)) = uint16(Q)
	R = *(*int32)(unsafe.Add(a, uint32(c)+24))
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	t = Fn5785(m, l0, R, S)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = t - 15
	*(*uint16)(unsafe.Add(a, uint32(c)+48)) = uint16(U)
	d = t
	goto b
J:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	Fn5723(m, l0, aa, 1015, 8965768, ab, 0)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto K
F:
	v = -1
	goto G
H:
	w = 2
	goto I
C:
	aA = *(*int32)(unsafe.Add(a, uint32(x)))
	if aA == 5 {
		y = 10
		goto E
	}
	goto D
s:
	G = -1
	if d == G {
		goto P
	}
	H = 1
Q:
	e = H
	goto c
t:
	j = -1
	if base.B2i32(f == j)|base.B2i32(d == j) != 0 {
		e = j
		goto c
	}
	k = 1
	if base.B2i32(f == k)|base.B2i32(d == k) != 0 {
		e = k
		goto c
	}
	l = 2
	if d == l {
		goto R
	}
	E = 0
S:
	if f == 2 {
		goto T
	}
	F = E
U:
	e = F
	goto c
v:
	e = f
	goto c
u:
	i = -1
	if base.B2i32(f == i)|base.B2i32(d == i) != 0 {
		e = i
		goto c
	}
	if f == 0 {
		goto V
	}
	if d == 0 {
		goto W
	}
	A = -1
	B = 2
	if d == B {
		goto X
	}
	C = A
Y:
	if f != 2 {
		goto Z
	}
	D = C
aa:
	e = D
	goto c
V:
	e = d
	goto c
W:
	e = f
	goto c
X:
	C = B
	goto Y
Z:
	D = A
	goto aa
R:
	E = l
	goto S
T:
	F = l
	goto U
P:
	H = G
	goto Q
w:
	e = d
	goto c
x:
	e = f
	goto c
y:
	K = J
	goto z
A:
	L = I
	goto B
}
func Fn5786(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, f, g, U, o, p, V, q, r, W, h, X, Y, Z, s, aa int32
	var ab, ac, ad, t, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap int32
	var aq, ar, as, at, u, au, av, aw, v, ax, w, ay, x, az, aA, aB int32
	var aC, aD, aE, y, aF, z, A, aG, B, aH, aI, aJ, aK, aL, aM, aN int32
	var aO, aP, aQ, C, aR, aS, aT, aU, aV, aW, D, aX, E, aY, aZ, a0 int32
	var a1, a2, a3, a4, a5, a6, F, a7, a8, a9, ba, bb, bc, bd, be, bf int32
	var d, G, i, H, I, J, K, j, k, l, L, N, O, P, n, Q int32
	var R, S, T, e int32
	_, _, _ = aC, a1, a4
	if l1 == 0 {
		goto f
	}
	c = l1
	f = 0
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	switch g {
	case 0:
		d = g
		goto b
	default:
	case 2:
		goto h
	case 3:
		goto i
	case 4:
		goto j
	case 5:
		goto k
	case 7:
		goto l
	case 8:
		goto m
	case 9:
		goto n
	case 11, 13:
		goto o
	case 15, 16:
		goto p
	case 17:
		goto q
	case 18:
		goto r
	case 19:
		goto s
	}
	bd = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	be = Fn5786(m, l0, bd, g)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	d = be
b:
	G = *(*int32)(unsafe.Add(a, uint32(c)+32))
	switch l2 - 2 {
	case 0:
		goto t
	default:
	case 6:
		e = 1
		goto c
	case 15:
		goto u
	case 16:
		goto v
	case 17:
		goto w
	}
	n = -1
	if base.B2i32(f == n)|base.B2i32(d == n) != 0 {
		e = n
		goto c
	}
	if f == 0 {
		goto x
	}
	if d == 0 {
		goto y
	}
	Q = -1
	R = 2
	if d == R {
		goto z
	}
	S = Q
A:
	if f != 2 {
		goto B
	}
	T = S
C:
	e = T
c:
	if G != 0 {
		c = G
		f = e
		goto g
	}
	m.StepsLeft = b
	return e
f:
	m.StepsLeft = b
	return 0
q:
	m.StepsLeft = b - 1
	Fn5737(m, l0, c)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ba = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	bb = Fn5786(m, l0, a9, ba)
	a = m.M
	b = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	d = bb
	goto b
i:
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	F = 0
	m.StepsLeft = b - 1
	Fn5723(m, l0, a6, 1083, 8956292, F, F)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	d = 2
	goto b
l:
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	a4 = Fn5786(m, l0, a3, 7)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	d = 1
	goto b
k:
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	a1 = Fn5786(m, l0, a0, 5)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	d = 1
	goto b
h:
	aW = *(*int32)(unsafe.Add(a, uint32(c)+24))
	D = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if D != 0 {
		goto D
	}
E:
	E = 4
F:
	m.StepsLeft = b - 1
	aY = Fn5734(m, l0, aW, E, 2)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	d = aY
	goto b
s:
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	C = 0
	m.StepsLeft = b - 1
	Fn5723(m, l0, aQ, 1080, 8968727, C, C)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	aS = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aT = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	aU = Fn5786(m, l0, aS, aT)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	d = aU
	goto b
r:
	aM = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	aN = Fn5786(m, l0, aM, 18)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5735(m, l0, c)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	d = aN
	goto b
m:
	aG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	B = 0
	m.StepsLeft = b - 1
	Fn5723(m, l0, aG, 1081, 8956584, B, B)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aJ = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	aK = Fn5786(m, l0, aI, aJ)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	d = aK
	goto b
p:
	aE = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	y = Fn5734(m, l0, aE, 6, g)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if y != 0 {
		goto G
	}
	z = 0
H:
	if y == 2 {
		goto I
	}
	A = z
J:
	d = A
	goto b
n:
	at = *(*int32)(unsafe.Add(a, uint32(c)+4))
	u = 0
	m.StepsLeft = b - 1
	Fn5723(m, l0, at, 1078, 8969331, u, u)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if av != 0 {
		goto d
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if aw != 0 {
		goto d
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if ax == 0 {
		goto K
	}
	x = 0
	m.StepsLeft = b - 1
	Fn5723(m, l0, v, 1056, 8965519, x, x)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
d:
	aA = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aB = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	aC = Fn5734(m, l0, aA, 5, aB)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	d = 0
	goto b
j:
	m.StepsLeft = b - 1
	Fn5735(m, l0, c)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)+4))
	t = 0
	m.StepsLeft = b - 1
	Fn5723(m, l0, ad, 1079, 8987771, t, t)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)+36))
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	ah = Fn5736(m, l0, af, ag)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if ah != 0 {
		goto L
	}
M:
	am = *(*int32)(unsafe.Add(a, uint32(c)+24))
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	ao = Fn5736(m, l0, am, an)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao != -1 {
		goto N
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	Fn5723(m, l0, aq, 1016, 8965731, ar, 0)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	d = -1
	goto b
o:
	U = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if U != 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if g == 13 {
		goto O
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if q != 0 {
		goto P
	}
	r = 8599186
Q:
	m.StepsLeft = b - 1
	Fn5723(m, l0, o, 1101, 8963181, r, 0)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
e:
	h = int32(*(*int16)(unsafe.Add(a, uint32(c)+48)))
	if -3 <= h {
		goto R
	}
	if h == -4 {
		goto S
	}
	d = base.I32_extend16_s(h + 15)
	goto b
O:
	p = 0
	m.StepsLeft = b - 1
	Fn5723(m, l0, o, 1101, 8959816, p, p)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V == 0 {
		goto e
	}
a:
	m.StepsLeft = b
	return 0
P:
	r = q
	goto Q
R:
	X = 65532
	*(*uint16)(unsafe.Add(a, uint32(c)+48)) = uint16(X)
	Y = *(*int32)(unsafe.Add(a, uint32(c)+24))
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	s = Fn5786(m, l0, Y, Z)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = s - 15
	*(*uint16)(unsafe.Add(a, uint32(c)+48)) = uint16(ab)
	d = s
	goto b
S:
	d = 2
	goto b
L:
	aj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	Fn5723(m, l0, aj, 1015, 8965768, ak, 0)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto M
N:
	d = 2
	goto b
K:
	w = 0
	m.StepsLeft = b - 1
	Fn5723(m, l0, v, 1000, 8965467, w, w)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto d
G:
	z = -1
	goto H
I:
	A = 2
	goto J
D:
	aX = *(*int32)(unsafe.Add(a, uint32(D)))
	if aX == 5 {
		E = 12
		goto F
	}
	goto E
t:
	O = -1
	if d == O {
		goto T
	}
	P = 1
U:
	e = P
	goto c
u:
	j = -1
	if base.B2i32(f == j)|base.B2i32(d == j) != 0 {
		e = j
		goto c
	}
	k = 1
	if base.B2i32(f == k)|base.B2i32(d == k) != 0 {
		e = k
		goto c
	}
	l = 2
	if d == l {
		goto V
	}
	L = 0
W:
	if f == 2 {
		goto X
	}
	N = L
Y:
	e = N
	goto c
w:
	e = f
	goto c
v:
	i = -1
	if base.B2i32(f == i)|base.B2i32(d == i) != 0 {
		e = i
		goto c
	}
	if f == 0 {
		goto Z
	}
	if d == 0 {
		goto aa
	}
	H = -1
	I = 2
	if d == I {
		goto ab
	}
	J = H
ac:
	if f != 2 {
		goto ad
	}
	K = J
ae:
	e = K
	goto c
Z:
	e = d
	goto c
aa:
	e = f
	goto c
ab:
	J = I
	goto ac
ad:
	K = H
	goto ae
V:
	L = l
	goto W
X:
	N = l
	goto Y
T:
	P = O
	goto U
x:
	e = d
	goto c
y:
	e = f
	goto c
z:
	S = R
	goto A
B:
	T = Q
	goto C
}
func Fn5787(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, f, p, g, Q, q, r, R, s, t, S, h, T, U, V, u int32
	var W, X, Y, Z, v, aa, ab, w, ac, ad, ae, af, ag, ah, ai, aj int32
	var ak, al, am, an, ao, ap, aq, i, ar, as, at, au, av, aw, ax, x int32
	var ay, y, z, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, A, aK int32
	var B, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ int32
	var a0, d, C, j, D, E, F, G, k, l, n, H, I, J, K, o int32
	var L, N, O, P, e int32
	_, _, _ = av, aO, aR
	if l1 == 0 {
		goto e
	}
	c = l1
	f = 0
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = 2
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	switch g {
	case 0:
		goto g
	default:
	case 2:
		goto h
	case 3:
		d = p
		goto b
	case 4:
		goto i
	case 5:
		goto j
	case 7:
		goto k
	case 8:
		goto l
	case 9:
		goto m
	case 11, 13:
		goto n
	case 15, 16:
		goto o
	case 17:
		goto p
	case 18:
		goto q
	case 19:
		goto r
	}
	aY = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	aZ = Fn5787(m, l0, aY, g)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	d = aZ
b:
	C = *(*int32)(unsafe.Add(a, uint32(c)+32))
	switch l2 - 2 {
	case 0:
		goto s
	default:
	case 6:
		e = 1
		goto c
	case 15:
		goto t
	case 16:
		goto u
	case 17:
		goto v
	}
	o = -1
	if base.B2i32(f == o)|base.B2i32(d == o) != 0 {
		e = o
		goto c
	}
	if f == 0 {
		goto w
	}
	if d == 0 {
		goto x
	}
	L = -1
	N = 2
	if d == N {
		goto y
	}
	O = L
z:
	if f != 2 {
		goto A
	}
	P = O
B:
	e = P
c:
	if C != 0 {
		c = C
		f = e
		goto f
	}
	m.StepsLeft = b
	return e
e:
	m.StepsLeft = b
	return 0
p:
	m.StepsLeft = b - 1
	Fn5737(m, l0, c)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	aU = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aV = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	aW = Fn5787(m, l0, aU, aV)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	d = aW
	goto b
g:
	d = 0
	goto b
k:
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	aR = Fn5787(m, l0, aQ, 7)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	d = 1
	goto b
j:
	aN = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	aO = Fn5787(m, l0, aN, 5)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	d = 1
	goto b
h:
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+24))
	A = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if A != 0 {
		goto C
	}
D:
	B = 3
E:
	m.StepsLeft = b - 1
	aL = Fn5734(m, l0, aJ, B, 2)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	d = aL
	goto b
r:
	aG = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	aH = Fn5734(m, l0, aG, 67, 19)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	d = aH
	goto b
q:
	aC = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	aD = Fn5734(m, l0, aC, 35, 18)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5735(m, l0, c)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	d = aD
	goto b
l:
	az = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	aA = Fn5734(m, l0, az, 7, 8)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	d = aA
	goto b
o:
	ax = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	x = Fn5787(m, l0, ax, g)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if x != 0 {
		goto F
	}
	y = 0
G:
	if x == 2 {
		goto H
	}
	z = y
I:
	d = z
	goto b
m:
	i = 0
	ar = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	Fn5723(m, l0, ar, 1067, 8969573, i, i)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)+24))
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	av = Fn5787(m, l0, at, au)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	d = i
	goto b
i:
	m.StepsLeft = b - 1
	Fn5735(m, l0, c)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	v = 0
	m.StepsLeft = b - 1
	Fn5723(m, l0, Z, 1068, 8987866, v, v)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)+4))
	w = 0
	m.StepsLeft = b - 1
	Fn5723(m, l0, ab, 1068, 8987866, w, w)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)+36))
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	af = Fn5736(m, l0, ad, ae)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af != 0 {
		goto J
	}
K:
	ak = *(*int32)(unsafe.Add(a, uint32(c)+24))
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	am = Fn5736(m, l0, ak, al)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am != -1 {
		d = p
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	Fn5723(m, l0, ao, 1016, 8965731, ap, 0)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	d = -1
	goto b
n:
	Q = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if Q != 0 {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if g == 13 {
		goto L
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if s != 0 {
		goto M
	}
	t = 8599186
N:
	m.StepsLeft = b - 1
	Fn5723(m, l0, q, 1101, 8963181, t, 0)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
d:
	h = int32(*(*int16)(unsafe.Add(a, uint32(c)+48)))
	if -3 <= h {
		goto O
	}
	if h == -4 {
		d = 2
		goto b
	}
	d = base.I32_extend16_s(h + 15)
	goto b
L:
	r = 0
	m.StepsLeft = b - 1
	Fn5723(m, l0, q, 1101, 8959816, r, r)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R == 0 {
		goto d
	}
a:
	m.StepsLeft = b
	return 0
M:
	t = s
	goto N
O:
	T = 65532
	*(*uint16)(unsafe.Add(a, uint32(c)+48)) = uint16(T)
	U = *(*int32)(unsafe.Add(a, uint32(c)+24))
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	u = Fn5787(m, l0, U, V)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = u - 15
	*(*uint16)(unsafe.Add(a, uint32(c)+48)) = uint16(X)
	d = u
	goto b
J:
	ah = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	Fn5723(m, l0, ah, 1015, 8965768, ai, 0)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto K
F:
	y = -1
	goto G
H:
	z = 2
	goto I
C:
	aK = *(*int32)(unsafe.Add(a, uint32(A)))
	if aK == 5 {
		B = 11
		goto E
	}
	goto D
s:
	J = -1
	if d == J {
		goto P
	}
	K = 1
Q:
	e = K
	goto c
t:
	k = -1
	if base.B2i32(f == k)|base.B2i32(d == k) != 0 {
		e = k
		goto c
	}
	l = 1
	if base.B2i32(f == l)|base.B2i32(d == l) != 0 {
		e = l
		goto c
	}
	n = 2
	if d == n {
		goto R
	}
	H = 0
S:
	if f == 2 {
		goto T
	}
	I = H
U:
	e = I
	goto c
v:
	e = f
	goto c
u:
	j = -1
	if base.B2i32(f == j)|base.B2i32(d == j) != 0 {
		e = j
		goto c
	}
	if f == 0 {
		goto V
	}
	if d == 0 {
		goto W
	}
	D = -1
	E = 2
	if d == E {
		goto X
	}
	F = D
Y:
	if f != 2 {
		goto Z
	}
	G = F
aa:
	e = G
	goto c
V:
	e = d
	goto c
W:
	e = f
	goto c
X:
	F = E
	goto Y
Z:
	G = D
	goto aa
R:
	H = n
	goto S
T:
	I = n
	goto U
P:
	K = J
	goto Q
w:
	e = d
	goto c
x:
	e = f
	goto c
y:
	O = N
	goto z
A:
	P = L
	goto B
}
func Fn5788(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, f, p, g, O, q, r, P, s, t, Q, h, R, S, T, u int32
	var U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj int32
	var ak, i, al, am, an, ao, ap, aq, ar, v, as, w, x, at, au, av int32
	var aw, ax, ay, az, aA, aB, aC, aD, y, aE, z, aF, aG, aH, aI, aJ int32
	var aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, d, A, j, B, C int32
	var D, E, k, l, n, F, G, H, I, o, J, K, L, N, e int32
	_, _, _ = ap, aI, aL
	if l1 == 0 {
		goto e
	}
	c = l1
	f = 0
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = 2
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	switch g {
	case 0:
		goto g
	default:
	case 2:
		goto h
	case 3:
		d = p
		goto b
	case 4:
		goto i
	case 5:
		goto j
	case 7:
		goto k
	case 8:
		goto l
	case 9:
		goto m
	case 11, 13:
		goto n
	case 15, 16:
		goto o
	case 17:
		goto p
	case 18:
		goto q
	case 19:
		goto r
	}
	aS = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	aT = Fn5788(m, l0, aS, g)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	d = aT
b:
	A = *(*int32)(unsafe.Add(a, uint32(c)+32))
	switch l2 - 2 {
	case 0:
		goto s
	default:
	case 6:
		e = 1
		goto c
	case 15:
		goto t
	case 16:
		goto u
	case 17:
		goto v
	}
	o = -1
	if base.B2i32(f == o)|base.B2i32(d == o) != 0 {
		e = o
		goto c
	}
	if f == 0 {
		goto w
	}
	if d == 0 {
		goto x
	}
	J = -1
	K = 2
	if d == K {
		goto y
	}
	L = J
z:
	if f != 2 {
		goto A
	}
	N = L
B:
	e = N
c:
	if A != 0 {
		c = A
		f = e
		goto f
	}
	m.StepsLeft = b
	return e
e:
	m.StepsLeft = b
	return 0
p:
	m.StepsLeft = b - 1
	Fn5737(m, l0, c)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aP = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	aQ = Fn5788(m, l0, aO, aP)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	d = aQ
	goto b
g:
	d = 0
	goto b
k:
	aK = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	aL = Fn5788(m, l0, aK, 7)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	d = 1
	goto b
j:
	aH = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	aI = Fn5788(m, l0, aH, 5)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	d = 1
	goto b
h:
	aD = *(*int32)(unsafe.Add(a, uint32(c)+24))
	y = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if y != 0 {
		goto C
	}
D:
	z = 34
E:
	m.StepsLeft = b - 1
	aF = Fn5734(m, l0, aD, z, 2)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	d = aF
	goto b
r:
	aA = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	aB = Fn5734(m, l0, aA, 98, 19)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	d = aB
	goto b
q:
	aw = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	ax = Fn5788(m, l0, aw, 18)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5735(m, l0, c)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	d = ax
	goto b
l:
	at = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	au = Fn5734(m, l0, at, 38, 8)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	d = au
	goto b
o:
	ar = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	v = Fn5788(m, l0, ar, g)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if v != 0 {
		goto F
	}
	w = 0
G:
	if v == 2 {
		goto H
	}
	x = w
I:
	d = x
	goto b
m:
	i = 0
	al = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	Fn5723(m, l0, al, 1086, 8969462, i, i)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	ap = Fn5734(m, l0, an, 35, ao)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	d = i
	goto b
i:
	m.StepsLeft = b - 1
	Fn5735(m, l0, c)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)+36))
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Z = Fn5736(m, l0, X, Y)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z != 0 {
		goto J
	}
K:
	ae = *(*int32)(unsafe.Add(a, uint32(c)+24))
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	ag = Fn5736(m, l0, ae, af)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag != -1 {
		d = p
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	Fn5723(m, l0, ai, 1016, 8965731, aj, 0)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	d = -1
	goto b
n:
	O = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if O != 0 {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if g == 13 {
		goto L
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if s != 0 {
		goto M
	}
	t = 8599186
N:
	m.StepsLeft = b - 1
	Fn5723(m, l0, q, 1101, 8963181, t, 0)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
d:
	h = int32(*(*int16)(unsafe.Add(a, uint32(c)+48)))
	if -3 <= h {
		goto O
	}
	if h == -4 {
		d = 2
		goto b
	}
	d = base.I32_extend16_s(h + 15)
	goto b
L:
	r = 0
	m.StepsLeft = b - 1
	Fn5723(m, l0, q, 1101, 8959816, r, r)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P == 0 {
		goto d
	}
a:
	m.StepsLeft = b
	return 0
M:
	t = s
	goto N
O:
	R = 65532
	*(*uint16)(unsafe.Add(a, uint32(c)+48)) = uint16(R)
	S = *(*int32)(unsafe.Add(a, uint32(c)+24))
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	u = Fn5788(m, l0, S, T)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = u - 15
	*(*uint16)(unsafe.Add(a, uint32(c)+48)) = uint16(V)
	d = u
	goto b
J:
	ab = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	Fn5723(m, l0, ab, 1015, 8965768, ac, 0)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto K
F:
	w = -1
	goto G
H:
	x = 2
	goto I
C:
	aE = *(*int32)(unsafe.Add(a, uint32(y)))
	if aE == 5 {
		z = 42
		goto E
	}
	goto D
s:
	H = -1
	if d == H {
		goto P
	}
	I = 1
Q:
	e = I
	goto c
t:
	k = -1
	if base.B2i32(f == k)|base.B2i32(d == k) != 0 {
		e = k
		goto c
	}
	l = 1
	if base.B2i32(f == l)|base.B2i32(d == l) != 0 {
		e = l
		goto c
	}
	n = 2
	if d == n {
		goto R
	}
	F = 0
S:
	if f == 2 {
		goto T
	}
	G = F
U:
	e = G
	goto c
v:
	e = f
	goto c
u:
	j = -1
	if base.B2i32(f == j)|base.B2i32(d == j) != 0 {
		e = j
		goto c
	}
	if f == 0 {
		goto V
	}
	if d == 0 {
		goto W
	}
	B = -1
	C = 2
	if d == C {
		goto X
	}
	D = B
Y:
	if f != 2 {
		goto Z
	}
	E = D
aa:
	e = E
	goto c
V:
	e = d
	goto c
W:
	e = f
	goto c
X:
	D = C
	goto Y
Z:
	E = B
	goto aa
R:
	F = n
	goto S
T:
	G = n
	goto U
P:
	I = H
	goto Q
w:
	e = d
	goto c
x:
	e = f
	goto c
y:
	L = K
	goto z
A:
	N = J
	goto B
}
func Fn5789(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, f, p, g, O, q, r, P, s, t, Q, h, R, S, T, u int32
	var U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj int32
	var ak, i, al, am, an, ao, ap, aq, ar, v, as, w, x, at, au, av int32
	var aw, ax, ay, az, aA, aB, aC, aD, y, aE, z, aF, aG, aH, aI, aJ int32
	var aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, d, A, j, B, C int32
	var D, E, k, l, n, F, G, H, I, o, J, K, L, N, e int32
	_, _, _ = ap, aI, aL
	if l1 == 0 {
		goto e
	}
	c = l1
	f = 0
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = 2
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	switch g {
	case 0:
		goto g
	default:
	case 2:
		goto h
	case 3:
		d = p
		goto b
	case 4:
		goto i
	case 5:
		goto j
	case 7:
		goto k
	case 8:
		goto l
	case 9:
		goto m
	case 11, 13:
		goto n
	case 15, 16:
		goto o
	case 17:
		goto p
	case 18:
		goto q
	case 19:
		goto r
	}
	aS = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	aT = Fn5789(m, l0, aS, g)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	d = aT
b:
	A = *(*int32)(unsafe.Add(a, uint32(c)+32))
	switch l2 - 2 {
	case 0:
		goto s
	default:
	case 6:
		e = 1
		goto c
	case 15:
		goto t
	case 16:
		goto u
	case 17:
		goto v
	}
	o = -1
	if base.B2i32(f == o)|base.B2i32(d == o) != 0 {
		e = o
		goto c
	}
	if f == 0 {
		goto w
	}
	if d == 0 {
		goto x
	}
	J = -1
	K = 2
	if d == K {
		goto y
	}
	L = J
z:
	if f != 2 {
		goto A
	}
	N = L
B:
	e = N
c:
	if A != 0 {
		c = A
		f = e
		goto f
	}
	m.StepsLeft = b
	return e
e:
	m.StepsLeft = b
	return 0
p:
	m.StepsLeft = b - 1
	Fn5737(m, l0, c)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aP = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	aQ = Fn5789(m, l0, aO, aP)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	d = aQ
	goto b
g:
	d = 0
	goto b
k:
	aK = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	aL = Fn5789(m, l0, aK, 7)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	d = 1
	goto b
j:
	aH = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	aI = Fn5789(m, l0, aH, 5)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	d = 1
	goto b
h:
	aD = *(*int32)(unsafe.Add(a, uint32(c)+24))
	y = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if y != 0 {
		goto C
	}
D:
	z = 66
E:
	m.StepsLeft = b - 1
	aF = Fn5734(m, l0, aD, z, 2)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	d = aF
	goto b
r:
	aA = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	aB = Fn5789(m, l0, aA, 19)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	d = aB
	goto b
q:
	aw = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	ax = Fn5734(m, l0, aw, 98, 18)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5735(m, l0, c)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	d = ax
	goto b
l:
	at = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	au = Fn5734(m, l0, at, 70, 8)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	d = au
	goto b
o:
	ar = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	v = Fn5789(m, l0, ar, g)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if v != 0 {
		goto F
	}
	w = 0
G:
	if v == 2 {
		goto H
	}
	x = w
I:
	d = x
	goto b
m:
	i = 0
	al = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	Fn5723(m, l0, al, 1087, 8969515, i, i)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	ap = Fn5734(m, l0, an, 67, ao)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	d = i
	goto b
i:
	m.StepsLeft = b - 1
	Fn5735(m, l0, c)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)+36))
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Z = Fn5736(m, l0, X, Y)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z != 0 {
		goto J
	}
K:
	ae = *(*int32)(unsafe.Add(a, uint32(c)+24))
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	ag = Fn5736(m, l0, ae, af)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag != -1 {
		d = p
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	Fn5723(m, l0, ai, 1016, 8965731, aj, 0)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	d = -1
	goto b
n:
	O = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if O != 0 {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if g == 13 {
		goto L
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if s != 0 {
		goto M
	}
	t = 8599186
N:
	m.StepsLeft = b - 1
	Fn5723(m, l0, q, 1101, 8963181, t, 0)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
d:
	h = int32(*(*int16)(unsafe.Add(a, uint32(c)+48)))
	if -3 <= h {
		goto O
	}
	if h == -4 {
		d = 2
		goto b
	}
	d = base.I32_extend16_s(h + 15)
	goto b
L:
	r = 0
	m.StepsLeft = b - 1
	Fn5723(m, l0, q, 1101, 8959816, r, r)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P == 0 {
		goto d
	}
a:
	m.StepsLeft = b
	return 0
M:
	t = s
	goto N
O:
	R = 65532
	*(*uint16)(unsafe.Add(a, uint32(c)+48)) = uint16(R)
	S = *(*int32)(unsafe.Add(a, uint32(c)+24))
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	u = Fn5789(m, l0, S, T)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = u - 15
	*(*uint16)(unsafe.Add(a, uint32(c)+48)) = uint16(V)
	d = u
	goto b
J:
	ab = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	Fn5723(m, l0, ab, 1015, 8965768, ac, 0)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto K
F:
	w = -1
	goto G
H:
	x = 2
	goto I
C:
	aE = *(*int32)(unsafe.Add(a, uint32(y)))
	if aE == 5 {
		z = 74
		goto E
	}
	goto D
s:
	H = -1
	if d == H {
		goto P
	}
	I = 1
Q:
	e = I
	goto c
t:
	k = -1
	if base.B2i32(f == k)|base.B2i32(d == k) != 0 {
		e = k
		goto c
	}
	l = 1
	if base.B2i32(f == l)|base.B2i32(d == l) != 0 {
		e = l
		goto c
	}
	n = 2
	if d == n {
		goto R
	}
	F = 0
S:
	if f == 2 {
		goto T
	}
	G = F
U:
	e = G
	goto c
v:
	e = f
	goto c
u:
	j = -1
	if base.B2i32(f == j)|base.B2i32(d == j) != 0 {
		e = j
		goto c
	}
	if f == 0 {
		goto V
	}
	if d == 0 {
		goto W
	}
	B = -1
	C = 2
	if d == C {
		goto X
	}
	D = B
Y:
	if f != 2 {
		goto Z
	}
	E = D
aa:
	e = E
	goto c
V:
	e = d
	goto c
W:
	e = f
	goto c
X:
	D = C
	goto Y
Z:
	E = B
	goto aa
R:
	F = n
	goto S
T:
	G = n
	goto U
P:
	I = H
	goto Q
w:
	e = d
	goto c
x:
	e = f
	goto c
y:
	L = K
	goto z
A:
	N = J
	goto B
}
func Fn5872(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j2, c, w, e7, j3, bs, j4, j5, I, e8, bt, bu, e9, j6, fa, T int32
	var j7, fb, fc, U, j8, fd, n, j9, bv, fe, J, ka, bw, ff, bx, by int32
	var fg, kb, fh, V, fi, fj, kc, bz, fk, K, kd, bA, fl, bB, bC, fm int32
	var ke, fn, W, fo, kf, kg, X, kh, bD, fp, A, ki, bE, fq, bF, bG int32
	var fr, kj, fs, Y, ft, fu, kk, kl, km, bH, kn, r, ko, kp, kq, kr int32
	var ks, kt, ku, kv, fv, bI, bJ, fw, kw, fx, Z, fy, fz, fA, bK, bL int32
	var fB, kx, fC, aa, fD, ky, B, fE, C, kz, bM, fF, bN, bO, fG, kA int32
	var fH, ab, fI, fJ, kB, kC, kD, bP, kE, s, kF, kG, kH, kI, kJ, kK int32
	var kL, kM, fK, bQ, bR, fL, kN, fM, ac, fN, fO, fP, bS, bT, fQ, kO int32
	var fR, ad, fS, kP, D, fT, E, kQ, bU, fU, bV, bW, fV, kR, fW, ae int32
	var fX, fY, kS, kT, kU, bX, kV, bY, kW, kX, kY, kZ, k0, k1, k2, k3 int32
	var bZ, k4, fZ, k5, af, f0, F, k6, b0, f1, b1, b2, f2, k7, f3, ag int32
	var f4, f5, k8, k9, la, b3, lb, b4, lc, ld, le, lf, lg, lh, li, lj int32
	var f6, b5, lk, f7, ll, l, f8, lm, b6, f9, e, h, ln, b7, ga, b8 int32
	var b9, gb, lo, gc, ah, lp, ca, gd, cb, cc, ge, lq, gf, ai, lr, cd int32
	var gg, ce, cf, gh, ls, gi, aj, lt, cg, gj, ch, ci, gk, lu, gl, ak int32
	var lv, cj, gm, ck, cl, gn, lw, gp, al, lx, cm, gq, cn, co, gr, ly int32
	var gs, am, lz, cp, gt, cq, cr, gu, lA, gv, an, lB, cs, gw, ct, cu int32
	var gx, lC, gy, ao, lD, cv, gz, cw, cx, gA, lE, gB, ap, lF, cy, gC int32
	var cz, cA, gD, lG, gE, aq, ar, lH, lI, gF, lJ, lK, cB, gG, lL, lM int32
	var lN, cC, gH, cD, cE, gI, lO, gJ, as, lP, cF, gK, cG, cH, gL, lQ int32
	var gM, at, lR, cI, gN, x, gO, cJ, gP, cK, cL, gQ, lS, gR, au, cM int32
	var gS, cN, cO, gT, lT, gU, av, cP, gV, cQ, cR, gW, lU, gX, aw, cS int32
	var gY, cT, cU, gZ, lV, g0, ax, lW, g1, lX, lY, lZ, l3, g2, l4, g3 int32
	var l5, l6, l7, l8, l9, ma, mb, g4, mc, md, me, t, mf, cV, g5, cW int32
	var cX, g6, mg, g7, ay, mh, cY, g8, cZ, c0, g9, mi, ha, az, hb, aA int32
	var hc, mj, mk, hd, he, ml, hf, mm, mn, mo, mp, G, L, c1, c2, hg int32
	var mq, hh, N, c3, mr, ms, aB, mt, mu, c4, mv, mw, c5, mx, my, mz int32
	var mA, mB, mC, mD, mE, mF, aC, mG, mH, mI, mJ, c6, aD, c7, hi, mK int32
	var O, hj, hk, mL, mM, mN, mO, mP, y, hl, mQ, c8, hm, c9, da, hn int32
	var mR, ho, aE, mS, db, hp, dc, dd, hq, mT, hr, aF, mU, aG, mV, mW int32
	var mX, mY, de, hs, df, dg, ht, mZ, hu, aH, m0, dh, hv, di, dj, hw int32
	var m1, hx, aI, m2, aJ, m3, m4, m5, d, m6, dk, hy, dl, dm, hz, m7 int32
	var hA, aK, m8, dn, hB, do, dp, hC, m9, hD, aL, na, nb, nc, dq, hE int32
	var dr, ds, hF, nd, hG, aM, ne, dt, hH, du, dv, hI, nf, hJ, aN, ng int32
	var nh, ni, dw, hK, dx, dy, hL, nj, hM, aO, nk, dz, hN, dA, dB, hO int32
	var nl, hP, aP, nm, nn, no, dC, hQ, dD, dE, hR, np, hS, aQ, nq, dF int32
	var hT, dG, dH, hU, nr, hV, aR, hW, z, ns, dI, hX, dJ, dK, hY, nt int32
	var hZ, aS, h0, h1, nu, nv, h2, h3, nw, h4, nx, ny, nz, nA, nB, nC int32
	var aT, h5, dL, dM, h6, nD, h7, aU, nE, nF, nG, nH, h8, nI, h9, nJ int32
	var aV, nK, ia, nL, nM, dN, ib, dO, dP, ic, nN, id, aW, nO, nP, ie int32
	var nQ, ig, nR, aX, nS, ih, nT, nU, nV, f, nW, nX, ii, o, ij, dQ int32
	var ik, dR, dS, il, nY, im, aY, dT, in, dU, dV, io, nZ, ip, aZ, dW int32
	var iq, dX, dY, ir, n0, is, a0, dZ, it, d0, d1, iu, n1, iv, a1, d2 int32
	var iw, d3, d4, ix, n2, iy, a2, d5, iz, d6, d7, iA, n3, iB, a3, n4 int32
	var iC, a4, d8, iD, P, n5, d9, iE, ea, eb, iF, n6, iG, a5, iH, a6 int32
	var ec, iI, n7, n8, iJ, iK, Q, n9, ed, iL, ee, ef, iM, oa, iN, a7 int32
	var iO, ob, oc, eg, od, oe, iP, of, og, oh, iQ, oi, eh, iR, H, oj int32
	var ei, iS, ej, ek, iT, ok, iU, a8, iV, ol, om, on, oo, p, op, el int32
	var iW, em, en, iX, oq, iY, a9, or, eo, iZ, ep, eq, i0, os, i1, ba int32
	var ot, ou, i2, i, ov, er, i3, es, et, i4, ow, i5, bb, ox, eu, i6 int32
	var ev, ew, i7, oy, i8, bc, oz, oA, oB, oC, i9, bd, ja, oD, oE, jb int32
	var jc, oF, jd, oG, oH, oI, ex, je, ey, ez, jf, oJ, jg, be, oK, eA int32
	var jh, eB, eC, ji, oL, jj, bf, oM, oN, eD, jk, eE, eF, jl, oO, jm int32
	var bg, oP, eG, jn, eH, eI, jo, oQ, jp, bh, oR, oS, eJ, jq, eK, eL int32
	var jr, oT, js, bi, oU, eM, jt, eN, eO, ju, oV, jv, bj, eP, oW, oX int32
	var jw, oY, oZ, o0, eQ, o1, o2, o3, u, o4, o5, o6, o7, o8, o9, pa int32
	var pb, pc, pd, pe, pf, pg, ph, pi, pj, pk, jx, R, pl, eR, jy, eS int32
	var eT, jz, pm, jA, bk, jB, pn, po, q, pp, eU, jC, eV, eW, jD, pq int32
	var jE, bl, pr, eX, jF, eY, eZ, jG, ps, jH, bm, pt, pu, jI, bn, jJ int32
	var pv, pw, jK, jL, px, jM, py, pz, pA, jN, pB, pC, jO, jP, pD, jQ int32
	var pE, pF, S, j, pG, e0, jR, e1, e2, jS, pH, jT, bo, pI, e3, jU int32
	var e4, e5, jV, pJ, jW, bp, bq, pK, pL, jX, pM, pN, e6, jY, pO, pP int32
	var br, pQ, pR, g, jZ, v, pS, j0, pT, k, pU int32
	var j1 int64
	_, _, _, _, _, _, _, _, _, _, _, _ = mj, na, ng, nm, nu, nE, n7, ob, oD, pn, pv, pB
	j2 = m.G0
	c = j2 - 144
	m.G0 = c
	w = l1 + 24
	e7 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	j3 = *(*int32)(unsafe.Add(a, uint32(e7)+16))
	bs = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if bs&511 != 0 {
		goto a7
	}
a8:
	j4 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = l1
	*(*int32)(unsafe.Add(a, uint32(e7)+16)) = l2
	j5 = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = j5
	I = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = I
	if I == 0 {
		goto aO
	}
	e8 = 8775412
	if I == e8 {
		goto a9
	}
	if I == 0 {
		goto ba
	}
	bt = I
	bu = e8
bb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e9 = int32(*(*uint8)(unsafe.Add(a, uint32(bt))))
	j6 = int32(*(*uint8)(unsafe.Add(a, uint32(bu))))
	if e9 != j6 {
		goto bc
	}
	fa = 1
	if e9 != 0 {
		bt = bt + fa
		bu = bu + fa
		goto bb
	}
	T = 1
q:
	if T == 0 {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = 1
aO:
	j7 = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	*(*int32)(unsafe.Add(a, uint32(l2)+32)) = j7 + 1
	fb = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	if fb == 0 {
		goto aP
	}
	fc = *(*int32)(unsafe.Add(a, uint32(fb)+12))
	if fc == 0 {
		goto aP
	}
	U = fc
bd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j8 = *(*int32)(unsafe.Add(a, uint32(U)+4))
	if j8 == 1 {
		goto be
	}
	fd = *(*int32)(unsafe.Add(a, uint32(U)+24))
	if fd != 0 {
		U = fd
		goto bd
	}
aP:
	n = 0
bf:
	j9 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	bv = 0
	if n == bv {
		l = bv
		goto e
	}
	fe = *(*int32)(unsafe.Add(a, uint32(n)+44))
	if fe == 0 {
		l = bv
		goto e
	}
	J = fe
bg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ka = *(*int32)(unsafe.Add(a, uint32(J)+36))
	if ka == 0 {
		goto bh
	}
bi:
	fi = *(*int32)(unsafe.Add(a, uint32(J)+24))
	if fi != 0 {
		J = fi
		goto bg
	}
	bz = 0
bj:
	fk = *(*int32)(unsafe.Add(a, uint32(n)+44))
	if fk == 0 {
		goto bk
	}
	K = fk
bl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kd = *(*int32)(unsafe.Add(a, uint32(K)+36))
	if kd == 0 {
		goto bm
	}
bn:
	fo = *(*int32)(unsafe.Add(a, uint32(K)+24))
	if fo != 0 {
		K = fo
		goto bl
	}
	bD = bz
bo:
	fp = *(*int32)(unsafe.Add(a, uint32(n)+44))
	if fp == 0 {
		l = bD
		goto e
	}
	A = fp
bp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ki = *(*int32)(unsafe.Add(a, uint32(A)+36))
	if ki == 0 {
		goto bq
	}
br:
	ft = *(*int32)(unsafe.Add(a, uint32(A)+24))
	if ft != 0 {
		A = ft
		goto bp
	}
	B = bD
k:
	fE = *(*int32)(unsafe.Add(a, uint32(n)+44))
	if fE == 0 {
		l = B
		goto e
	}
	C = fE
bs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kz = *(*int32)(unsafe.Add(a, uint32(C)+36))
	if kz == 0 {
		goto bt
	}
bu:
	fI = *(*int32)(unsafe.Add(a, uint32(C)+24))
	if fI != 0 {
		C = fI
		goto bs
	}
	D = B
l:
	fT = *(*int32)(unsafe.Add(a, uint32(n)+44))
	if fT == 0 {
		l = D
		goto e
	}
	E = fT
bv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kQ = *(*int32)(unsafe.Add(a, uint32(E)+36))
	if kQ == 0 {
		goto bw
	}
bx:
	fX = *(*int32)(unsafe.Add(a, uint32(E)+24))
	if fX != 0 {
		E = fX
		goto bv
	}
	af = D
aQ:
	f0 = *(*int32)(unsafe.Add(a, uint32(n)+44))
	if f0 == 0 {
		l = af
		goto e
	}
	F = f0
by:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k6 = *(*int32)(unsafe.Add(a, uint32(F)+36))
	if k6 == 0 {
		goto bz
	}
bA:
	f4 = *(*int32)(unsafe.Add(a, uint32(F)+24))
	if f4 != 0 {
		F = f4
		goto by
	}
	l = af
e:
	f8 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if f8 != j9 {
		goto bB
	}
	b6 = l
bC:
	if b6 != 0 {
		k = b6
		goto d
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if f9 == 0 {
		goto bD
	}
	e = f9
	h = 0
bE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ln = *(*int32)(unsafe.Add(a, uint32(e)+36))
	if ln == 0 {
		goto h
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ga = 8687181
	if b7 == ga {
		goto bF
	}
	if b7 == 0 {
		goto bG
	}
	b8 = b7
	b9 = ga
bH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gb = int32(*(*uint8)(unsafe.Add(a, uint32(b8))))
	lo = int32(*(*uint8)(unsafe.Add(a, uint32(b9))))
	if gb != lo {
		goto bI
	}
	gc = 1
	if gb != 0 {
		b8 = b8 + gc
		b9 = b9 + gc
		goto bH
	}
	ah = 1
r:
	if ah != 0 {
		goto bJ
	}
bK:
	lr = *(*int32)(unsafe.Add(a, uint32(e)+36))
	if lr == 0 {
		goto h
	}
	cd = *(*int32)(unsafe.Add(a, uint32(e)+8))
	gg = 8428604
	if cd == gg {
		goto bL
	}
	if cd == 0 {
		goto bM
	}
	ce = cd
	cf = gg
bN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gh = int32(*(*uint8)(unsafe.Add(a, uint32(ce))))
	ls = int32(*(*uint8)(unsafe.Add(a, uint32(cf))))
	if gh != ls {
		goto bO
	}
	gi = 1
	if gh != 0 {
		ce = ce + gi
		cf = cf + gi
		goto bN
	}
	aj = 1
s:
	if aj != 0 {
		goto bP
	}
bQ:
	lv = *(*int32)(unsafe.Add(a, uint32(e)+36))
	if lv == 0 {
		goto h
	}
	cj = *(*int32)(unsafe.Add(a, uint32(e)+8))
	gm = 8668770
	if cj == gm {
		goto bR
	}
	if cj == 0 {
		goto bS
	}
	ck = cj
	cl = gm
bT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gn = int32(*(*uint8)(unsafe.Add(a, uint32(ck))))
	lw = int32(*(*uint8)(unsafe.Add(a, uint32(cl))))
	if gn != lw {
		goto bU
	}
	gp = 1
	if gn != 0 {
		ck = ck + gp
		cl = cl + gp
		goto bT
	}
	al = 1
t:
	if al != 0 {
		goto bV
	}
bW:
	lz = *(*int32)(unsafe.Add(a, uint32(e)+36))
	if lz == 0 {
		goto h
	}
	cp = *(*int32)(unsafe.Add(a, uint32(e)+8))
	gt = 8566134
	if cp == gt {
		goto bX
	}
	if cp == 0 {
		goto bY
	}
	cq = cp
	cr = gt
bZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gu = int32(*(*uint8)(unsafe.Add(a, uint32(cq))))
	lA = int32(*(*uint8)(unsafe.Add(a, uint32(cr))))
	if gu != lA {
		goto b0
	}
	gv = 1
	if gu != 0 {
		cq = cq + gv
		cr = cr + gv
		goto bZ
	}
	an = 1
u:
	if an == 0 {
		goto h
	}
	lB = *(*int32)(unsafe.Add(a, uint32(e)+36))
	cs = *(*int32)(unsafe.Add(a, uint32(lB)+8))
	gw = 8775412
	if cs == gw {
		goto b1
	}
	if cs == 0 {
		goto b2
	}
	ct = cs
	cu = gw
b3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gx = int32(*(*uint8)(unsafe.Add(a, uint32(ct))))
	lC = int32(*(*uint8)(unsafe.Add(a, uint32(cu))))
	if gx != lC {
		goto b4
	}
	gy = 1
	if gx != 0 {
		ct = ct + gy
		cu = cu + gy
		goto b3
	}
	ao = 1
v:
	if ao == 0 {
		goto h
	}
w:
	lD = *(*int32)(unsafe.Add(a, uint32(e)+36))
	if lD == 0 {
		g = h
		goto c
	}
	cv = *(*int32)(unsafe.Add(a, uint32(e)+8))
	gz = 8566134
	if cv == gz {
		goto b5
	}
	if cv == 0 {
		goto b6
	}
	cw = cv
	cx = gz
b7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gA = int32(*(*uint8)(unsafe.Add(a, uint32(cw))))
	lE = int32(*(*uint8)(unsafe.Add(a, uint32(cx))))
	if gA != lE {
		goto b8
	}
	gB = 1
	if gA != 0 {
		cw = cw + gB
		cx = cx + gB
		goto b7
	}
	ap = 1
x:
	if ap == 0 {
		goto aR
	}
	lF = *(*int32)(unsafe.Add(a, uint32(e)+36))
	cy = *(*int32)(unsafe.Add(a, uint32(lF)+8))
	gC = 8775412
	if cy == gC {
		goto b9
	}
	if cy == 0 {
		goto ca
	}
	cz = cy
	cA = gC
cb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gD = int32(*(*uint8)(unsafe.Add(a, uint32(cz))))
	lG = int32(*(*uint8)(unsafe.Add(a, uint32(cA))))
	if gD != lG {
		goto cc
	}
	gE = 1
	if gD != 0 {
		cz = cz + gE
		cA = cA + gE
		goto cb
	}
	aq = 1
y:
	if aq == 0 {
		goto aR
	}
	m.StepsLeft = b - 1
	ar = Fn5881(m, l0, e, 1)
	a = m.M
	b = m.StepsLeft
	lH = m.ExcPending
	if lH != 0 {
		goto a
	}
	lI = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if lI == 0 {
		goto cd
	}
	if ar == 0 {
		g = h
		goto c
	}
	gF = *(*int32)(unsafe.Add(a, uint32(ar)))
	lJ = *(*int32)(unsafe.Add(a, _consts[27]))
	m.StepsLeft = b - 1
	m.T0[lJ].(func(*base.Module, int32))(m, ar)
	a = m.M
	b = m.StepsLeft
	lK = m.ExcPending
	if lK != 0 {
		goto a
	}
	if gF == 0 {
		g = h
		goto c
	}
	cB = gF
ce:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gG = *(*int32)(unsafe.Add(a, uint32(cB)))
	lL = *(*int32)(unsafe.Add(a, _consts[27]))
	m.StepsLeft = b - 1
	m.T0[lL].(func(*base.Module, int32))(m, cB)
	a = m.M
	b = m.StepsLeft
	lM = m.ExcPending
	if lM != 0 {
		goto a
	}
	if gG != 0 {
		cB = gG
		goto ce
	}
	g = h
c:
	jZ = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if jZ != 0 {
		e = jZ
		h = g
		goto bE
	}
	v = g
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = 0
	pS = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if f8 == pS {
		k = v
		goto d
	}
	j0 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if j0 != 0 {
		k = j0
		goto d
	}
	pT = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	k = pT
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = bs
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = j4
	pU = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(pU)+16)) = j3
	m.G0 = c + 144
	m.StepsLeft = b
	return k
a7:
	*(*int32)(unsafe.Add(a, uint32(w))) = bs & -512
	goto a8
a9:
	T = 1
	goto q
ba:
	T = 0
	goto q
bc:
	T = 0
	goto q
be:
	n = U
	goto bf
cf:
	m.StepsLeft = b - 1
	fj = Fn5877(m, l0, J)
	a = m.M
	b = m.StepsLeft
	kc = m.ExcPending
	if kc != 0 {
		goto a
	}
	if fj == -1 {
		k = -1
		goto d
	}
	bz = fj
	goto bj
bh:
	bw = *(*int32)(unsafe.Add(a, uint32(J)+8))
	ff = 8719583
	if bw == ff {
		goto cg
	}
	if bw == 0 {
		goto ch
	}
	bx = bw
	by = ff
ci:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fg = int32(*(*uint8)(unsafe.Add(a, uint32(bx))))
	kb = int32(*(*uint8)(unsafe.Add(a, uint32(by))))
	if fg != kb {
		goto cj
	}
	fh = 1
	if fg != 0 {
		bx = bx + fh
		by = by + fh
		goto ci
	}
	V = 1
z:
	if V != 0 {
		goto cf
	}
	goto bi
cg:
	V = 1
	goto z
ch:
	V = 0
	goto z
cj:
	V = 0
	goto z
a:
	m.StepsLeft = b
	return 0
bk:
	l = bz
	goto e
ck:
	m.StepsLeft = b - 1
	kf = Fn6019(m, 29)
	a = m.M
	b = m.StepsLeft
	kg = m.ExcPending
	if kg != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	X = Fn5878(m, l0, K, kf, 0)
	a = m.M
	b = m.StepsLeft
	kh = m.ExcPending
	if kh != 0 {
		goto a
	}
	switch X + 1 {
	case 0:
		k = X
		goto d
	case 1:
		bD = X
		goto bo
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = 3037
	l = X
	goto e
bm:
	bA = *(*int32)(unsafe.Add(a, uint32(K)+8))
	fl = 8706269
	if bA == fl {
		goto cl
	}
	if bA == 0 {
		goto cm
	}
	bB = bA
	bC = fl
cn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fm = int32(*(*uint8)(unsafe.Add(a, uint32(bB))))
	ke = int32(*(*uint8)(unsafe.Add(a, uint32(bC))))
	if fm != ke {
		goto co
	}
	fn = 1
	if fm != 0 {
		bB = bB + fn
		bC = bC + fn
		goto cn
	}
	W = 1
A:
	if W != 0 {
		goto ck
	}
	goto bn
cl:
	W = 1
	goto A
cm:
	W = 0
	goto A
co:
	W = 0
	goto A
cp:
	m.StepsLeft = b - 1
	fu = Fn5477(m, A)
	a = m.M
	b = m.StepsLeft
	kk = m.ExcPending
	if kk != 0 {
		goto a
	}
	if fu == 0 {
		goto cq
	}
	bH = fu
cr:
	kn = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	m.StepsLeft = b - 1
	r = Fn5542(m, kn, bH, -1)
	a = m.M
	b = m.StepsLeft
	ko = m.ExcPending
	if ko != 0 {
		goto a
	}
	kp = *(*int32)(unsafe.Add(a, _consts[27]))
	m.StepsLeft = b - 1
	m.T0[kp].(func(*base.Module, int32))(m, bH)
	a = m.M
	b = m.StepsLeft
	kq = m.ExcPending
	if kq != 0 {
		goto a
	}
	if r == 0 {
		goto cs
	}
ct:
	fv = 8745096
	if r == fv {
		goto cu
	}
	if r == 0 {
		goto cv
	}
	bI = r
	bJ = fv
cw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fw = int32(*(*uint8)(unsafe.Add(a, uint32(bI))))
	kw = int32(*(*uint8)(unsafe.Add(a, uint32(bJ))))
	if fw != kw {
		goto cx
	}
	fx = 1
	if fw != 0 {
		bI = bI + fx
		bJ = bJ + fx
		goto cw
	}
	Z = 1
B:
	if Z != 0 {
		goto cy
	}
	fA = 8745094
	if r == fA {
		goto cz
	}
	if r == 0 {
		goto cA
	}
	bK = r
	bL = fA
cB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fB = int32(*(*uint8)(unsafe.Add(a, uint32(bK))))
	kx = int32(*(*uint8)(unsafe.Add(a, uint32(bL))))
	if fB != kx {
		goto cC
	}
	fC = 1
	if fB != 0 {
		bK = bK + fC
		bL = bL + fC
		goto cB
	}
	aa = 1
C:
	if aa != 0 {
		B = 0
		goto k
	}
	fD = 0
	m.StepsLeft = b - 1
	Fn5879(m, l0, 1705, A, fD, 8911642, r, fD)
	a = m.M
	b = m.StepsLeft
	ky = m.ExcPending
	if ky != 0 {
		goto a
	}
	B = 1
	goto k
bq:
	bE = *(*int32)(unsafe.Add(a, uint32(A)+8))
	fq = 8444423
	if bE == fq {
		goto cD
	}
	if bE == 0 {
		goto cE
	}
	bF = bE
	bG = fq
cF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fr = int32(*(*uint8)(unsafe.Add(a, uint32(bF))))
	kj = int32(*(*uint8)(unsafe.Add(a, uint32(bG))))
	if fr != kj {
		goto cG
	}
	fs = 1
	if fr != 0 {
		bF = bF + fs
		bG = bG + fs
		goto cF
	}
	Y = 1
D:
	if Y != 0 {
		goto cp
	}
	goto br
cD:
	Y = 1
	goto D
cE:
	Y = 0
	goto D
cG:
	Y = 0
	goto D
cq:
	m.StepsLeft = b - 1
	kl = Fn5058(m, 8993003)
	a = m.M
	b = m.StepsLeft
	km = m.ExcPending
	if km != 0 {
		goto a
	}
	bH = kl
	goto cr
cs:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2
	kr = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = kr + 1
	ks = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	kt = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ku = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	Fn5520(m, ks, kt, ku, 16, 0)
	a = m.M
	b = m.StepsLeft
	kv = m.ExcPending
	if kv != 0 {
		goto a
	}
	goto ct
cu:
	Z = 1
	goto B
cv:
	Z = 0
	goto B
cx:
	Z = 0
	goto B
cy:
	fy = 0
	fz = *(*int32)(unsafe.Add(a, uint32(w)))
	if fz&1 != 0 {
		B = fy
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = fz | 1
	B = fy
	goto k
cz:
	aa = 1
	goto C
cA:
	aa = 0
	goto C
cC:
	aa = 0
	goto C
cH:
	m.StepsLeft = b - 1
	fJ = Fn5477(m, C)
	a = m.M
	b = m.StepsLeft
	kB = m.ExcPending
	if kB != 0 {
		goto a
	}
	if fJ == 0 {
		goto cI
	}
	bP = fJ
cJ:
	kE = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	m.StepsLeft = b - 1
	s = Fn5542(m, kE, bP, -1)
	a = m.M
	b = m.StepsLeft
	kF = m.ExcPending
	if kF != 0 {
		goto a
	}
	kG = *(*int32)(unsafe.Add(a, _consts[27]))
	m.StepsLeft = b - 1
	m.T0[kG].(func(*base.Module, int32))(m, bP)
	a = m.M
	b = m.StepsLeft
	kH = m.ExcPending
	if kH != 0 {
		goto a
	}
	if s == 0 {
		goto cK
	}
cL:
	fK = 8745096
	if s == fK {
		goto cM
	}
	if s == 0 {
		goto cN
	}
	bQ = s
	bR = fK
cO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fL = int32(*(*uint8)(unsafe.Add(a, uint32(bQ))))
	kN = int32(*(*uint8)(unsafe.Add(a, uint32(bR))))
	if fL != kN {
		goto cP
	}
	fM = 1
	if fL != 0 {
		bQ = bQ + fM
		bR = bR + fM
		goto cO
	}
	ac = 1
E:
	if ac != 0 {
		goto cQ
	}
	fP = 8745094
	if s == fP {
		goto cR
	}
	if s == 0 {
		goto cS
	}
	bS = s
	bT = fP
cT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fQ = int32(*(*uint8)(unsafe.Add(a, uint32(bS))))
	kO = int32(*(*uint8)(unsafe.Add(a, uint32(bT))))
	if fQ != kO {
		goto cU
	}
	fR = 1
	if fQ != 0 {
		bS = bS + fR
		bT = bT + fR
		goto cT
	}
	ad = 1
F:
	if ad != 0 {
		D = 0
		goto l
	}
	fS = 0
	m.StepsLeft = b - 1
	Fn5879(m, l0, 1701, C, fS, 8911642, s, fS)
	a = m.M
	b = m.StepsLeft
	kP = m.ExcPending
	if kP != 0 {
		goto a
	}
	D = 1
	goto l
bt:
	bM = *(*int32)(unsafe.Add(a, uint32(C)+8))
	fF = 8444442
	if bM == fF {
		goto cV
	}
	if bM == 0 {
		goto cW
	}
	bN = bM
	bO = fF
cX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fG = int32(*(*uint8)(unsafe.Add(a, uint32(bN))))
	kA = int32(*(*uint8)(unsafe.Add(a, uint32(bO))))
	if fG != kA {
		goto cY
	}
	fH = 1
	if fG != 0 {
		bN = bN + fH
		bO = bO + fH
		goto cX
	}
	ab = 1
G:
	if ab != 0 {
		goto cH
	}
	goto bu
cV:
	ab = 1
	goto G
cW:
	ab = 0
	goto G
cY:
	ab = 0
	goto G
cI:
	m.StepsLeft = b - 1
	kC = Fn5058(m, 8993003)
	a = m.M
	b = m.StepsLeft
	kD = m.ExcPending
	if kD != 0 {
		goto a
	}
	bP = kC
	goto cJ
cK:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2
	kI = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = kI + 1
	kJ = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	kK = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	kL = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	Fn5520(m, kJ, kK, kL, 16, 0)
	a = m.M
	b = m.StepsLeft
	kM = m.ExcPending
	if kM != 0 {
		goto a
	}
	goto cL
cM:
	ac = 1
	goto E
cN:
	ac = 0
	goto E
cP:
	ac = 0
	goto E
cQ:
	fN = 0
	fO = *(*int32)(unsafe.Add(a, uint32(w)))
	if fO&2 != 0 {
		D = fN
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = fO | 2
	D = fN
	goto l
cR:
	ad = 1
	goto F
cS:
	ad = 0
	goto F
cU:
	ad = 0
	goto F
cZ:
	m.StepsLeft = b - 1
	fY = Fn5477(m, E)
	a = m.M
	b = m.StepsLeft
	kS = m.ExcPending
	if kS != 0 {
		goto a
	}
	if fY == 0 {
		goto c0
	}
	bX = fY
c1:
	kV = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	m.StepsLeft = b - 1
	bY = Fn5542(m, kV, bX, -1)
	a = m.M
	b = m.StepsLeft
	kW = m.ExcPending
	if kW != 0 {
		goto a
	}
	kX = *(*int32)(unsafe.Add(a, _consts[27]))
	m.StepsLeft = b - 1
	m.T0[kX].(func(*base.Module, int32))(m, bX)
	a = m.M
	b = m.StepsLeft
	kY = m.ExcPending
	if kY != 0 {
		goto a
	}
	if bY == 0 {
		goto c2
	}
c3:
	m.StepsLeft = b - 1
	bZ = Fn5880(m, bY, w, 4, 8, -1, 16, 32)
	a = m.M
	b = m.StepsLeft
	k4 = m.ExcPending
	if k4 != 0 {
		goto a
	}
	switch bZ + 1 {
	case 0:
		k = bZ
		goto d
	case 1:
		af = bZ
		goto aQ
	default:
	}
	fZ = 0
	m.StepsLeft = b - 1
	Fn5879(m, l0, 3037, E, fZ, 8916779, bY, fZ)
	a = m.M
	b = m.StepsLeft
	k5 = m.ExcPending
	if k5 != 0 {
		goto a
	}
	af = 1
	goto aQ
bw:
	bU = *(*int32)(unsafe.Add(a, uint32(E)+8))
	fU = 8444463
	if bU == fU {
		goto c4
	}
	if bU == 0 {
		goto c5
	}
	bV = bU
	bW = fU
c6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fV = int32(*(*uint8)(unsafe.Add(a, uint32(bV))))
	kR = int32(*(*uint8)(unsafe.Add(a, uint32(bW))))
	if fV != kR {
		goto c7
	}
	fW = 1
	if fV != 0 {
		bV = bV + fW
		bW = bW + fW
		goto c6
	}
	ae = 1
H:
	if ae != 0 {
		goto cZ
	}
	goto bx
c4:
	ae = 1
	goto H
c5:
	ae = 0
	goto H
c7:
	ae = 0
	goto H
c0:
	m.StepsLeft = b - 1
	kT = Fn5058(m, 8993003)
	a = m.M
	b = m.StepsLeft
	kU = m.ExcPending
	if kU != 0 {
		goto a
	}
	bX = kT
	goto c1
c2:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2
	kZ = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = kZ + 1
	k0 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	k1 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k2 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	Fn5520(m, k0, k1, k2, 16, 0)
	a = m.M
	b = m.StepsLeft
	k3 = m.ExcPending
	if k3 != 0 {
		goto a
	}
	goto c3
c8:
	m.StepsLeft = b - 1
	f5 = Fn5477(m, F)
	a = m.M
	b = m.StepsLeft
	k8 = m.ExcPending
	if k8 != 0 {
		goto a
	}
	if f5 == 0 {
		goto c9
	}
	b3 = f5
da:
	lb = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	m.StepsLeft = b - 1
	b4 = Fn5542(m, lb, b3, -1)
	a = m.M
	b = m.StepsLeft
	lc = m.ExcPending
	if lc != 0 {
		goto a
	}
	ld = *(*int32)(unsafe.Add(a, _consts[27]))
	m.StepsLeft = b - 1
	m.T0[ld].(func(*base.Module, int32))(m, b3)
	a = m.M
	b = m.StepsLeft
	le = m.ExcPending
	if le != 0 {
		goto a
	}
	if b4 == 0 {
		goto db
	}
dc:
	f6 = -1
	m.StepsLeft = b - 1
	b5 = Fn5880(m, b4, w, 64, 128, 256, f6, f6)
	a = m.M
	b = m.StepsLeft
	lk = m.ExcPending
	if lk != 0 {
		goto a
	}
	switch b5 + 1 {
	case 0:
		k = b5
		goto d
	case 1:
		l = b5
		goto e
	default:
	}
	f7 = 0
	m.StepsLeft = b - 1
	Fn5879(m, l0, 3037, F, f7, 8916593, b4, f7)
	a = m.M
	b = m.StepsLeft
	ll = m.ExcPending
	if ll != 0 {
		goto a
	}
	l = 1
	goto e
bz:
	b0 = *(*int32)(unsafe.Add(a, uint32(F)+8))
	f1 = 8444476
	if b0 == f1 {
		goto dd
	}
	if b0 == 0 {
		goto de
	}
	b1 = b0
	b2 = f1
df:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f2 = int32(*(*uint8)(unsafe.Add(a, uint32(b1))))
	k7 = int32(*(*uint8)(unsafe.Add(a, uint32(b2))))
	if f2 != k7 {
		goto dg
	}
	f3 = 1
	if f2 != 0 {
		b1 = b1 + f3
		b2 = b2 + f3
		goto df
	}
	ag = 1
I:
	if ag != 0 {
		goto c8
	}
	goto bA
dd:
	ag = 1
	goto I
de:
	ag = 0
	goto I
dg:
	ag = 0
	goto I
c9:
	m.StepsLeft = b - 1
	k9 = Fn5058(m, 8993003)
	a = m.M
	b = m.StepsLeft
	la = m.ExcPending
	if la != 0 {
		goto a
	}
	b3 = k9
	goto da
db:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2
	lf = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = lf + 1
	lg = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	lh = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	li = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	Fn5520(m, lg, lh, li, 16, 0)
	a = m.M
	b = m.StepsLeft
	lj = m.ExcPending
	if lj != 0 {
		goto a
	}
	goto dc
bB:
	lm = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b6 = lm
	goto bC
bD:
	k = 0
	goto d
aS:
	pQ = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	if pQ != 0 {
		v = br
		goto g
	}
	pR = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if lR != pR {
		v = br
		goto g
	}
	g = br
	goto c
m:
	br = 0
	goto aS
h:
	d = e
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m6 = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if m6 == 0 {
		goto f
	}
	dk = *(*int32)(unsafe.Add(a, uint32(d)+8))
	hy = 8665759
	if dk == hy {
		goto dh
	}
	if dk == 0 {
		goto di
	}
	dl = dk
	dm = hy
dj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hz = int32(*(*uint8)(unsafe.Add(a, uint32(dl))))
	m7 = int32(*(*uint8)(unsafe.Add(a, uint32(dm))))
	if hz != m7 {
		goto dk
	}
	hA = 1
	if hz != 0 {
		dl = dl + hA
		dm = dm + hA
		goto dj
	}
	aK = 1
K:
	if aK == 0 {
		goto aT
	}
	m8 = *(*int32)(unsafe.Add(a, uint32(d)+36))
	dn = *(*int32)(unsafe.Add(a, uint32(m8)+8))
	hB = 8775412
	if dn == hB {
		goto dl
	}
	if dn == 0 {
		goto dm
	}
	do = dn
	dp = hB
dn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hC = int32(*(*uint8)(unsafe.Add(a, uint32(do))))
	m9 = int32(*(*uint8)(unsafe.Add(a, uint32(dp))))
	if hC != m9 {
		goto do
	}
	hD = 1
	if hC != 0 {
		do = do + hD
		dp = dp + hD
		goto dn
	}
	aL = 1
L:
	if aL == 0 {
		goto aT
	}
	m.StepsLeft = b - 1
	na = Fn5887(m, l0, l1, d, 1)
	a = m.M
	b = m.StepsLeft
	nb = m.ExcPending
	if nb != 0 {
		goto a
	}
b:
	S = d
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = *(*int32)(unsafe.Add(a, uint32(S)+24))
	if j == 0 {
		v = h
		goto g
	}
	pG = *(*int32)(unsafe.Add(a, uint32(j)+36))
	if pG == 0 {
		d = j
		goto J
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	jR = 8566134
	if e0 == jR {
		goto dp
	}
	if e0 == 0 {
		goto dq
	}
	e1 = e0
	e2 = jR
dr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jS = int32(*(*uint8)(unsafe.Add(a, uint32(e1))))
	pH = int32(*(*uint8)(unsafe.Add(a, uint32(e2))))
	if jS != pH {
		goto ds
	}
	jT = 1
	if jS != 0 {
		e1 = e1 + jT
		e2 = e2 + jT
		goto dr
	}
	bo = 1
M:
	if bo == 0 {
		d = j
		goto J
	}
	pI = *(*int32)(unsafe.Add(a, uint32(j)+36))
	e3 = *(*int32)(unsafe.Add(a, uint32(pI)+8))
	jU = 8775412
	if e3 == jU {
		goto dt
	}
	if e3 == 0 {
		goto du
	}
	e4 = e3
	e5 = jU
dv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jV = int32(*(*uint8)(unsafe.Add(a, uint32(e4))))
	pJ = int32(*(*uint8)(unsafe.Add(a, uint32(e5))))
	if jV != pJ {
		goto dw
	}
	jW = 1
	if jV != 0 {
		e4 = e4 + jW
		e5 = e5 + jW
		goto dv
	}
	bp = 1
N:
	if bp == 0 {
		d = j
		goto J
	}
	m.StepsLeft = b - 1
	bq = Fn5881(m, l0, j, 1)
	a = m.M
	b = m.StepsLeft
	pK = m.ExcPending
	if pK != 0 {
		goto a
	}
	pL = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if pL == 0 {
		goto dx
	}
	if bq == 0 {
		S = j
		goto n
	}
	jX = *(*int32)(unsafe.Add(a, uint32(bq)))
	pM = *(*int32)(unsafe.Add(a, _consts[27]))
	m.StepsLeft = b - 1
	m.T0[pM].(func(*base.Module, int32))(m, bq)
	a = m.M
	b = m.StepsLeft
	pN = m.ExcPending
	if pN != 0 {
		goto a
	}
	if jX == 0 {
		S = j
		goto n
	}
	e6 = jX
dy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jY = *(*int32)(unsafe.Add(a, uint32(e6)))
	pO = *(*int32)(unsafe.Add(a, _consts[27]))
	m.StepsLeft = b - 1
	m.T0[pO].(func(*base.Module, int32))(m, e6)
	a = m.M
	b = m.StepsLeft
	pP = m.ExcPending
	if pP != 0 {
		goto a
	}
	if jY != 0 {
		e6 = jY
		goto dy
	}
	S = j
	goto n
bF:
	ah = 1
	goto r
bG:
	ah = 0
	goto r
bI:
	ah = 0
	goto r
bJ:
	lp = *(*int32)(unsafe.Add(a, uint32(e)+36))
	ca = *(*int32)(unsafe.Add(a, uint32(lp)+8))
	gd = 8775412
	if ca == gd {
		goto dz
	}
	if ca == 0 {
		goto dA
	}
	cb = ca
	cc = gd
dB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ge = int32(*(*uint8)(unsafe.Add(a, uint32(cb))))
	lq = int32(*(*uint8)(unsafe.Add(a, uint32(cc))))
	if ge != lq {
		goto dC
	}
	gf = 1
	if ge != 0 {
		cb = cb + gf
		cc = cc + gf
		goto dB
	}
	ai = 1
O:
	if ai != 0 {
		goto w
	}
	goto bK
dz:
	ai = 1
	goto O
dA:
	ai = 0
	goto O
dC:
	ai = 0
	goto O
bL:
	aj = 1
	goto s
bM:
	aj = 0
	goto s
bO:
	aj = 0
	goto s
bP:
	lt = *(*int32)(unsafe.Add(a, uint32(e)+36))
	cg = *(*int32)(unsafe.Add(a, uint32(lt)+8))
	gj = 8775412
	if cg == gj {
		goto dD
	}
	if cg == 0 {
		goto dE
	}
	ch = cg
	ci = gj
dF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gk = int32(*(*uint8)(unsafe.Add(a, uint32(ch))))
	lu = int32(*(*uint8)(unsafe.Add(a, uint32(ci))))
	if gk != lu {
		goto dG
	}
	gl = 1
	if gk != 0 {
		ch = ch + gl
		ci = ci + gl
		goto dF
	}
	ak = 1
P:
	if ak != 0 {
		goto w
	}
	goto bQ
dD:
	ak = 1
	goto P
dE:
	ak = 0
	goto P
dG:
	ak = 0
	goto P
bR:
	al = 1
	goto t
bS:
	al = 0
	goto t
bU:
	al = 0
	goto t
bV:
	lx = *(*int32)(unsafe.Add(a, uint32(e)+36))
	cm = *(*int32)(unsafe.Add(a, uint32(lx)+8))
	gq = 8775412
	if cm == gq {
		goto dH
	}
	if cm == 0 {
		goto dI
	}
	cn = cm
	co = gq
dJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gr = int32(*(*uint8)(unsafe.Add(a, uint32(cn))))
	ly = int32(*(*uint8)(unsafe.Add(a, uint32(co))))
	if gr != ly {
		goto dK
	}
	gs = 1
	if gr != 0 {
		cn = cn + gs
		co = co + gs
		goto dJ
	}
	am = 1
Q:
	if am != 0 {
		goto w
	}
	goto bW
dH:
	am = 1
	goto Q
dI:
	am = 0
	goto Q
dK:
	am = 0
	goto Q
bX:
	an = 1
	goto u
bY:
	an = 0
	goto u
b0:
	an = 0
	goto u
b1:
	ao = 1
	goto v
b2:
	ao = 0
	goto v
b4:
	ao = 0
	goto v
aR:
	lN = *(*int32)(unsafe.Add(a, uint32(e)+36))
	if lN == 0 {
		g = h
		goto c
	}
	cC = *(*int32)(unsafe.Add(a, uint32(e)+8))
	gH = 8428604
	if cC == gH {
		goto dL
	}
	if cC == 0 {
		goto dM
	}
	cD = cC
	cE = gH
dN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gI = int32(*(*uint8)(unsafe.Add(a, uint32(cD))))
	lO = int32(*(*uint8)(unsafe.Add(a, uint32(cE))))
	if gI != lO {
		goto dO
	}
	gJ = 1
	if gI != 0 {
		cD = cD + gJ
		cE = cE + gJ
		goto dN
	}
	as = 1
R:
	if as == 0 {
		goto aU
	}
	lP = *(*int32)(unsafe.Add(a, uint32(e)+36))
	cF = *(*int32)(unsafe.Add(a, uint32(lP)+8))
	gK = 8775412
	if cF == gK {
		goto dP
	}
	if cF == 0 {
		goto dQ
	}
	cG = cF
	cH = gK
dR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gL = int32(*(*uint8)(unsafe.Add(a, uint32(cG))))
	lQ = int32(*(*uint8)(unsafe.Add(a, uint32(cH))))
	if gL != lQ {
		goto dS
	}
	gM = 1
	if gL != 0 {
		cG = cG + gM
		cH = cH + gM
		goto dR
	}
	at = 1
S:
	if at == 0 {
		goto aU
	}
	lR = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	cI = 0
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = cI
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = cI
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = cI
	gN = *(*int32)(unsafe.Add(a, uint32(e)+44))
	if gN != 0 {
		goto dT
	}
dU:
	m.StepsLeft = b - 1
	lX = Fn6019(m, 29)
	a = m.M
	b = m.StepsLeft
	lY = m.ExcPending
	if lY != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	lZ = Fn5883(m, l0, e, 8706238, lX, c+136)
	a = m.M
	b = m.StepsLeft
	l3 = m.ExcPending
	if l3 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	g2 = Fn6019(m, 29)
	a = m.M
	b = m.StepsLeft
	l4 = m.ExcPending
	if l4 != 0 {
		goto a
	}
	if lZ != 0 {
		goto dV
	}
	m.StepsLeft = b - 1
	l8 = Fn5883(m, l0, e, 8570815, g2, c+132)
	a = m.M
	b = m.StepsLeft
	l9 = m.ExcPending
	if l9 != 0 {
		goto a
	}
	if l8 != 0 {
		goto dW
	}
	t = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if t == 0 {
		goto T
	}
	mf = *(*int32)(unsafe.Add(a, uint32(t)+36))
	if mf == 0 {
		aA = t
		goto U
	}
	cV = *(*int32)(unsafe.Add(a, uint32(t)+8))
	g5 = 8566134
	if cV == g5 {
		goto dX
	}
	if cV == 0 {
		goto dY
	}
	cW = cV
	cX = g5
dZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g6 = int32(*(*uint8)(unsafe.Add(a, uint32(cW))))
	mg = int32(*(*uint8)(unsafe.Add(a, uint32(cX))))
	if g6 != mg {
		goto d0
	}
	g7 = 1
	if g6 != 0 {
		cW = cW + g7
		cX = cX + g7
		goto dZ
	}
	ay = 1
V:
	if ay == 0 {
		aA = t
		goto U
	}
	mh = *(*int32)(unsafe.Add(a, uint32(t)+36))
	cY = *(*int32)(unsafe.Add(a, uint32(mh)+8))
	g8 = 8775412
	if cY == g8 {
		goto d1
	}
	if cY == 0 {
		goto d2
	}
	cZ = cY
	c0 = g8
d3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g9 = int32(*(*uint8)(unsafe.Add(a, uint32(cZ))))
	mi = int32(*(*uint8)(unsafe.Add(a, uint32(c0))))
	if g9 != mi {
		goto d4
	}
	ha = 1
	if g9 != 0 {
		cZ = cZ + ha
		c0 = c0 + ha
		goto d3
	}
	az = 1
W:
	if az == 0 {
		aA = t
		goto U
	}
	hb = *(*int32)(unsafe.Add(a, uint32(t)+24))
	if hb == 0 {
		goto T
	}
	aA = hb
U:
	hc = 0
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = hc
	m.StepsLeft = b - 1
	mj = Fn5867(m, c+140, hc, e)
	a = m.M
	b = m.StepsLeft
	mk = m.ExcPending
	if mk != 0 {
		goto a
	}
	hd = 8915374
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = hd
	he = *(*int32)(unsafe.Add(a, uint32(c)+140))
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = he
	m.StepsLeft = b - 1
	Fn5875(m, l0, aA, 3033, 2, he, hd, 0, 8985210, c+112)
	a = m.M
	b = m.StepsLeft
	ml = m.ExcPending
	if ml != 0 {
		goto a
	}
	hf = *(*int32)(unsafe.Add(a, uint32(c)+140))
	if hf == 0 {
		goto T
	}
	mm = *(*int32)(unsafe.Add(a, _consts[27]))
	m.StepsLeft = b - 1
	m.T0[mm].(func(*base.Module, int32))(m, hf)
	a = m.M
	b = m.StepsLeft
	mn = m.ExcPending
	if mn != 0 {
		goto a
	}
T:
	mo = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	mp = *(*int32)(unsafe.Add(a, uint32(mo)+16))
	G = *(*int32)(unsafe.Add(a, uint32(mp)+12))
	L = *(*int32)(unsafe.Add(a, uint32(c)+136))
	if L != 0 {
		goto d5
	}
	if G != 0 {
		goto aV
	}
	aB = 0
	m.StepsLeft = b - 1
	Fn5884(m, l0, 3065, aB, e, 8705978, aB, aB, aB)
	a = m.M
	b = m.StepsLeft
	mt = m.ExcPending
	if mt != 0 {
		goto a
	}
	mu = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	y = mu
j:
	hl = -1
	if y == hl {
		k = hl
		goto d
	}
	br = y
	goto aS
b5:
	ap = 1
	goto x
b6:
	ap = 0
	goto x
b8:
	ap = 0
	goto x
b9:
	aq = 1
	goto y
ca:
	aq = 0
	goto y
cc:
	aq = 0
	goto y
cd:
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = ar
	g = h
	goto c
aU:
	mQ = *(*int32)(unsafe.Add(a, uint32(e)+36))
	if mQ == 0 {
		g = h
		goto c
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	hm = 8687181
	if c8 == hm {
		goto d6
	}
	if c8 == 0 {
		goto d7
	}
	c9 = c8
	da = hm
d8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hn = int32(*(*uint8)(unsafe.Add(a, uint32(c9))))
	mR = int32(*(*uint8)(unsafe.Add(a, uint32(da))))
	if hn != mR {
		goto d9
	}
	ho = 1
	if hn != 0 {
		c9 = c9 + ho
		da = da + ho
		goto d8
	}
	aE = 1
X:
	if aE == 0 {
		goto aW
	}
	mS = *(*int32)(unsafe.Add(a, uint32(e)+36))
	db = *(*int32)(unsafe.Add(a, uint32(mS)+8))
	hp = 8775412
	if db == hp {
		goto ea
	}
	if db == 0 {
		goto eb
	}
	dc = db
	dd = hp
ec:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hq = int32(*(*uint8)(unsafe.Add(a, uint32(dc))))
	mT = int32(*(*uint8)(unsafe.Add(a, uint32(dd))))
	if hq != mT {
		goto ed
	}
	hr = 1
	if hq != 0 {
		dc = dc + hr
		dd = dd + hr
		goto ec
	}
	aF = 1
Y:
	if aF == 0 {
		goto aW
	}
	mU = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	m.StepsLeft = b - 1
	aG = Fn5886(m, l0, l1, e, 2)
	a = m.M
	b = m.StepsLeft
	mV = m.ExcPending
	if mV != 0 {
		goto a
	}
	if aG == -1 {
		k = -1
		goto d
	}
	mW = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	if mW != 0 {
		v = aG
		goto g
	}
	mX = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if mU != mX {
		v = aG
		goto g
	}
	g = aG
	goto c
dL:
	as = 1
	goto R
dM:
	as = 0
	goto R
dO:
	as = 0
	goto R
dP:
	at = 1
	goto S
dQ:
	at = 0
	goto S
dS:
	at = 0
	goto S
dT:
	x = gN
ee:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gO = *(*int32)(unsafe.Add(a, uint32(x)+36))
	if gO == 0 {
		goto ef
	}
	cS = *(*int32)(unsafe.Add(a, uint32(gO)+8))
	gY = 8775412
	if cS == gY {
		goto eg
	}
	if cS == 0 {
		goto eh
	}
	cT = cS
	cU = gY
ei:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gZ = int32(*(*uint8)(unsafe.Add(a, uint32(cT))))
	lV = int32(*(*uint8)(unsafe.Add(a, uint32(cU))))
	if gZ != lV {
		goto ej
	}
	g0 = 1
	if gZ != 0 {
		cT = cT + g0
		cU = cU + g0
		goto ei
	}
	ax = 1
Z:
	if ax == 0 {
		goto o
	}
ek:
	m.StepsLeft = b - 1
	Fn5882(m, l0, x)
	a = m.M
	b = m.StepsLeft
	lW = m.ExcPending
	if lW != 0 {
		goto a
	}
o:
	g1 = *(*int32)(unsafe.Add(a, uint32(x)+24))
	if g1 != 0 {
		x = g1
		goto ee
	}
	goto dU
ef:
	cJ = *(*int32)(unsafe.Add(a, uint32(x)+8))
	gP = 8719583
	if cJ == gP {
		goto el
	}
	if cJ == 0 {
		goto em
	}
	cK = cJ
	cL = gP
en:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gQ = int32(*(*uint8)(unsafe.Add(a, uint32(cK))))
	lS = int32(*(*uint8)(unsafe.Add(a, uint32(cL))))
	if gQ != lS {
		goto eo
	}
	gR = 1
	if gQ != 0 {
		cK = cK + gR
		cL = cL + gR
		goto en
	}
	au = 1
aa:
	if au != 0 {
		goto o
	}
	cM = *(*int32)(unsafe.Add(a, uint32(x)+8))
	gS = 8706238
	if cM == gS {
		goto ep
	}
	if cM == 0 {
		goto eq
	}
	cN = cM
	cO = gS
er:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gT = int32(*(*uint8)(unsafe.Add(a, uint32(cN))))
	lT = int32(*(*uint8)(unsafe.Add(a, uint32(cO))))
	if gT != lT {
		goto es
	}
	gU = 1
	if gT != 0 {
		cN = cN + gU
		cO = cO + gU
		goto er
	}
	av = 1
ab:
	if av != 0 {
		goto o
	}
	cP = *(*int32)(unsafe.Add(a, uint32(x)+8))
	gV = 8570815
	if cP == gV {
		goto et
	}
	if cP == 0 {
		goto eu
	}
	cQ = cP
	cR = gV
ev:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gW = int32(*(*uint8)(unsafe.Add(a, uint32(cQ))))
	lU = int32(*(*uint8)(unsafe.Add(a, uint32(cR))))
	if gW != lU {
		goto ew
	}
	gX = 1
	if gW != 0 {
		cQ = cQ + gX
		cR = cR + gX
		goto ev
	}
	aw = 1
ac:
	if aw == 0 {
		goto ek
	}
	goto o
el:
	au = 1
	goto aa
em:
	au = 0
	goto aa
eo:
	au = 0
	goto aa
ep:
	av = 1
	goto ab
eq:
	av = 0
	goto ab
es:
	av = 0
	goto ab
et:
	aw = 1
	goto ac
eu:
	aw = 0
	goto ac
ew:
	aw = 0
	goto ac
eg:
	ax = 1
	goto Z
eh:
	ax = 0
	goto Z
ej:
	ax = 0
	goto Z
dV:
	g3 = 0
	l5 = *(*int32)(unsafe.Add(a, uint32(c)+136))
	m.StepsLeft = b - 1
	Fn5879(m, l0, 3037, e, g2, g3, l5, g3)
	a = m.M
	b = m.StepsLeft
	l6 = m.ExcPending
	if l6 != 0 {
		goto a
	}
	l7 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	y = l7
	goto j
dW:
	m.StepsLeft = b - 1
	ma = Fn6019(m, 29)
	a = m.M
	b = m.StepsLeft
	mb = m.ExcPending
	if mb != 0 {
		goto a
	}
	g4 = 0
	mc = *(*int32)(unsafe.Add(a, uint32(c)+132))
	m.StepsLeft = b - 1
	Fn5879(m, l0, 3037, e, ma, g4, mc, g4)
	a = m.M
	b = m.StepsLeft
	md = m.ExcPending
	if md != 0 {
		goto a
	}
	me = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	y = me
	goto j
dX:
	ay = 1
	goto V
dY:
	ay = 0
	goto V
d0:
	ay = 0
	goto V
d1:
	az = 1
	goto W
d2:
	az = 0
	goto W
d4:
	az = 0
	goto W
aV:
	c4 = *(*int32)(unsafe.Add(a, uint32(c)+132))
	if c4 == 0 {
		goto ex
	}
	mv = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	mw = *(*int32)(unsafe.Add(a, uint32(e)+32))
	m.StepsLeft = b - 1
	c5 = Fn5493(m, mw, e)
	a = m.M
	b = m.StepsLeft
	mx = m.ExcPending
	if mx != 0 {
		goto a
	}
	if c5 == 0 {
		goto ey
	}
	m.StepsLeft = b - 1
	mC = Fn5206(m, c4, c5)
	a = m.M
	b = m.StepsLeft
	mD = m.ExcPending
	if mD != 0 {
		goto a
	}
	mE = *(*int32)(unsafe.Add(a, _consts[27]))
	m.StepsLeft = b - 1
	m.T0[mE].(func(*base.Module, int32))(m, c5)
	a = m.M
	b = m.StepsLeft
	mF = m.ExcPending
	if mF != 0 {
		goto a
	}
	aC = mC
ez:
	if aC == 0 {
		goto eA
	}
	m.StepsLeft = b - 1
	mG = Fn5542(m, mv, aC, -1)
	a = m.M
	b = m.StepsLeft
	mH = m.ExcPending
	if mH != 0 {
		goto a
	}
	mI = *(*int32)(unsafe.Add(a, _consts[27]))
	m.StepsLeft = b - 1
	m.T0[mI].(func(*base.Module, int32))(m, aC)
	a = m.M
	b = m.StepsLeft
	mJ = m.ExcPending
	if mJ != 0 {
		goto a
	}
	c6 = mG
eB:
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = c6
	aD = c6
eC:
	c7 = 0
	m.StepsLeft = b - 1
	hi = Fn5871(m, l0, 1, aD, c7, c7, c7, e, G, L, c+128)
	a = m.M
	b = m.StepsLeft
	mK = m.ExcPending
	if mK != 0 {
		goto a
	}
	if hi != 0 {
		y = hi
		goto j
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)+128))
	hj = 0
	if O|base.B2i32(aD == hj) == hj {
		goto eD
	}
	if O == 0 {
		goto m
	}
	mM = *(*int32)(unsafe.Add(a, uint32(O)+20))
	if mM == 0 {
		goto m
	}
	mN = *(*int32)(unsafe.Add(a, uint32(O)+32))
	if mN != 0 {
		goto m
	}
	m.StepsLeft = b - 1
	mO = Fn5885(m, l0, l1, O)
	a = m.M
	b = m.StepsLeft
	mP = m.ExcPending
	if mP != 0 {
		goto a
	}
	y = mO
	goto j
d5:
	if G == L {
		goto eE
	}
	if G == 0 {
		goto eF
	}
	if L == 0 {
		goto eG
	}
	c1 = G
	c2 = L
eH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hg = int32(*(*uint8)(unsafe.Add(a, uint32(c1))))
	mq = int32(*(*uint8)(unsafe.Add(a, uint32(c2))))
	if hg != mq {
		goto eI
	}
	hh = 1
	if hg != 0 {
		c1 = c1 + hh
		c2 = c2 + hh
		goto eH
	}
	N = 1
p:
	if N == 0 {
		goto aV
	}
	c3 = 0
	m.StepsLeft = b - 1
	Fn5884(m, l0, 3064, c3, e, 8775009, G, c3, c3)
	a = m.M
	b = m.StepsLeft
	mr = m.ExcPending
	if mr != 0 {
		goto a
	}
	ms = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	y = ms
	goto j
eE:
	N = 1
	goto p
eF:
	N = 0
	goto p
eG:
	N = 0
	goto p
eI:
	N = 0
	goto p
ex:
	aD = 0
	goto eC
ey:
	my = *(*int32)(unsafe.Add(a, uint32(e)+32))
	mz = *(*int32)(unsafe.Add(a, uint32(my)+72))
	m.StepsLeft = b - 1
	mA = Fn5206(m, c4, mz)
	a = m.M
	b = m.StepsLeft
	mB = m.ExcPending
	if mB != 0 {
		goto a
	}
	aC = mA
	goto ez
eA:
	c6 = 0
	goto eB
eD:
	hk = 0
	m.StepsLeft = b - 1
	Fn5874(m, l0, 3084, e, 8428547, aD, hk, hk)
	a = m.M
	b = m.StepsLeft
	mL = m.ExcPending
	if mL != 0 {
		goto a
	}
	goto m
aW:
	mY = *(*int32)(unsafe.Add(a, uint32(e)+36))
	if mY == 0 {
		g = h
		goto c
	}
	de = *(*int32)(unsafe.Add(a, uint32(e)+8))
	hs = 8668770
	if de == hs {
		goto eJ
	}
	if de == 0 {
		goto eK
	}
	df = de
	dg = hs
eL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ht = int32(*(*uint8)(unsafe.Add(a, uint32(df))))
	mZ = int32(*(*uint8)(unsafe.Add(a, uint32(dg))))
	if ht != mZ {
		goto eM
	}
	hu = 1
	if ht != 0 {
		df = df + hu
		dg = dg + hu
		goto eL
	}
	aH = 1
ad:
	if aH == 0 {
		g = h
		goto c
	}
	m0 = *(*int32)(unsafe.Add(a, uint32(e)+36))
	dh = *(*int32)(unsafe.Add(a, uint32(m0)+8))
	hv = 8775412
	if dh == hv {
		goto eN
	}
	if dh == 0 {
		goto eO
	}
	di = dh
	dj = hv
eP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hw = int32(*(*uint8)(unsafe.Add(a, uint32(di))))
	m1 = int32(*(*uint8)(unsafe.Add(a, uint32(dj))))
	if hw != m1 {
		goto eQ
	}
	hx = 1
	if hw != 0 {
		di = di + hx
		dj = dj + hx
		goto eP
	}
	aI = 1
ae:
	if aI == 0 {
		g = h
		goto c
	}
	m2 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	m.StepsLeft = b - 1
	aJ = Fn5886(m, l0, l1, e, 3)
	a = m.M
	b = m.StepsLeft
	m3 = m.ExcPending
	if m3 != 0 {
		goto a
	}
	if aJ == -1 {
		k = -1
		goto d
	}
	m4 = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	if m4 != 0 {
		v = aJ
		goto g
	}
	m5 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if m2 != m5 {
		v = aJ
		goto g
	}
	g = aJ
	goto c
d6:
	aE = 1
	goto X
d7:
	aE = 0
	goto X
d9:
	aE = 0
	goto X
ea:
	aF = 1
	goto Y
eb:
	aF = 0
	goto Y
ed:
	aF = 0
	goto Y
eJ:
	aH = 1
	goto ad
eK:
	aH = 0
	goto ad
eM:
	aH = 0
	goto ad
eN:
	aI = 1
	goto ae
eO:
	aI = 0
	goto ae
eQ:
	aI = 0
	goto ae
f:
	pA = *(*int32)(unsafe.Add(a, uint32(d)+20))
	jN = 0
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = jN
	m.StepsLeft = b - 1
	pB = Fn5867(m, c+140, jN, pA)
	a = m.M
	b = m.StepsLeft
	pC = m.ExcPending
	if pC != 0 {
		goto a
	}
	jO = 8916443
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = jO
	jP = *(*int32)(unsafe.Add(a, uint32(c)+140))
	*(*int32)(unsafe.Add(a, uint32(c))) = jP
	m.StepsLeft = b - 1
	Fn5875(m, l0, d, 3033, 2, jP, jO, 0, 8985210, c)
	a = m.M
	b = m.StepsLeft
	pD = m.ExcPending
	if pD != 0 {
		goto a
	}
	jQ = *(*int32)(unsafe.Add(a, uint32(c)+140))
	if jQ == 0 {
		goto b
	}
	pE = *(*int32)(unsafe.Add(a, _consts[27]))
	m.StepsLeft = b - 1
	m.T0[pE].(func(*base.Module, int32))(m, jQ)
	a = m.M
	b = m.StepsLeft
	pF = m.ExcPending
	if pF != 0 {
		goto a
	}
	goto b
aT:
	nc = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if nc == 0 {
		goto f
	}
	dq = *(*int32)(unsafe.Add(a, uint32(d)+8))
	hE = 8666560
	if dq == hE {
		goto eR
	}
	if dq == 0 {
		goto eS
	}
	dr = dq
	ds = hE
eT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hF = int32(*(*uint8)(unsafe.Add(a, uint32(dr))))
	nd = int32(*(*uint8)(unsafe.Add(a, uint32(ds))))
	if hF != nd {
		goto eU
	}
	hG = 1
	if hF != 0 {
		dr = dr + hG
		ds = ds + hG
		goto eT
	}
	aM = 1
af:
	if aM == 0 {
		goto aX
	}
	ne = *(*int32)(unsafe.Add(a, uint32(d)+36))
	dt = *(*int32)(unsafe.Add(a, uint32(ne)+8))
	hH = 8775412
	if dt == hH {
		goto eV
	}
	if dt == 0 {
		goto eW
	}
	du = dt
	dv = hH
eX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hI = int32(*(*uint8)(unsafe.Add(a, uint32(du))))
	nf = int32(*(*uint8)(unsafe.Add(a, uint32(dv))))
	if hI != nf {
		goto eY
	}
	hJ = 1
	if hI != 0 {
		du = du + hJ
		dv = dv + hJ
		goto eX
	}
	aN = 1
ag:
	if aN == 0 {
		goto aX
	}
	m.StepsLeft = b - 1
	ng = Fn5888(m, l0, l1, d, 1)
	a = m.M
	b = m.StepsLeft
	nh = m.ExcPending
	if nh != 0 {
		goto a
	}
	goto b
dh:
	aK = 1
	goto K
di:
	aK = 0
	goto K
dk:
	aK = 0
	goto K
dl:
	aL = 1
	goto L
dm:
	aL = 0
	goto L
do:
	aL = 0
	goto L
aX:
	ni = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if ni == 0 {
		goto f
	}
	dw = *(*int32)(unsafe.Add(a, uint32(d)+8))
	hK = 8442084
	if dw == hK {
		goto eZ
	}
	if dw == 0 {
		goto e0
	}
	dx = dw
	dy = hK
e1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hL = int32(*(*uint8)(unsafe.Add(a, uint32(dx))))
	nj = int32(*(*uint8)(unsafe.Add(a, uint32(dy))))
	if hL != nj {
		goto e2
	}
	hM = 1
	if hL != 0 {
		dx = dx + hM
		dy = dy + hM
		goto e1
	}
	aO = 1
ah:
	if aO == 0 {
		goto aY
	}
	nk = *(*int32)(unsafe.Add(a, uint32(d)+36))
	dz = *(*int32)(unsafe.Add(a, uint32(nk)+8))
	hN = 8775412
	if dz == hN {
		goto e3
	}
	if dz == 0 {
		goto e4
	}
	dA = dz
	dB = hN
e5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hO = int32(*(*uint8)(unsafe.Add(a, uint32(dA))))
	nl = int32(*(*uint8)(unsafe.Add(a, uint32(dB))))
	if hO != nl {
		goto e6
	}
	hP = 1
	if hO != 0 {
		dA = dA + hP
		dB = dB + hP
		goto e5
	}
	aP = 1
ai:
	if aP == 0 {
		goto aY
	}
	m.StepsLeft = b - 1
	nm = Fn5889(m, l0, l1, d, 0, 1)
	a = m.M
	b = m.StepsLeft
	nn = m.ExcPending
	if nn != 0 {
		goto a
	}
	goto b
eR:
	aM = 1
	goto af
eS:
	aM = 0
	goto af
eU:
	aM = 0
	goto af
eV:
	aN = 1
	goto ag
eW:
	aN = 0
	goto ag
eY:
	aN = 0
	goto ag
aY:
	no = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if no == 0 {
		goto f
	}
	dC = *(*int32)(unsafe.Add(a, uint32(d)+8))
	hQ = 8645937
	if dC == hQ {
		goto e7
	}
	if dC == 0 {
		goto e8
	}
	dD = dC
	dE = hQ
e9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hR = int32(*(*uint8)(unsafe.Add(a, uint32(dD))))
	np = int32(*(*uint8)(unsafe.Add(a, uint32(dE))))
	if hR != np {
		goto fa
	}
	hS = 1
	if hR != 0 {
		dD = dD + hS
		dE = dE + hS
		goto e9
	}
	aQ = 1
aj:
	if aQ == 0 {
		goto aZ
	}
	nq = *(*int32)(unsafe.Add(a, uint32(d)+36))
	dF = *(*int32)(unsafe.Add(a, uint32(nq)+8))
	hT = 8775412
	if dF == hT {
		goto fb
	}
	if dF == 0 {
		goto fc
	}
	dG = dF
	dH = hT
fd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hU = int32(*(*uint8)(unsafe.Add(a, uint32(dG))))
	nr = int32(*(*uint8)(unsafe.Add(a, uint32(dH))))
	if hU != nr {
		goto fe
	}
	hV = 1
	if hU != 0 {
		dG = dG + hV
		dH = dH + hV
		goto fd
	}
	aR = 1
ak:
	if aR == 0 {
		goto aZ
	}
	hW = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if hW != 0 {
		goto ff
	}
fg:
	h1 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = h1
	m.StepsLeft = b - 1
	nu = Fn5867(m, c+140, h1, d)
	a = m.M
	b = m.StepsLeft
	nv = m.ExcPending
	if nv != 0 {
		goto a
	}
	h2 = 8674312
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = h2
	h3 = *(*int32)(unsafe.Add(a, uint32(c)+140))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = h3
	m.StepsLeft = b - 1
	Fn5875(m, l0, d, 3036, 2, h3, h2, 0, 8985854, c+48)
	a = m.M
	b = m.StepsLeft
	nw = m.ExcPending
	if nw != 0 {
		goto a
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(c)+140))
	if h4 == 0 {
		goto b
	}
	nx = *(*int32)(unsafe.Add(a, _consts[27]))
	m.StepsLeft = b - 1
	m.T0[nx].(func(*base.Module, int32))(m, h4)
	a = m.M
	b = m.StepsLeft
	ny = m.ExcPending
	if ny != 0 {
		goto a
	}
	goto b
eZ:
	aO = 1
	goto ah
e0:
	aO = 0
	goto ah
e2:
	aO = 0
	goto ah
e3:
	aP = 1
	goto ai
e4:
	aP = 0
	goto ai
e6:
	aP = 0
	goto ai
aZ:
	oI = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if oI == 0 {
		goto f
	}
	ex = *(*int32)(unsafe.Add(a, uint32(d)+8))
	je = 8544155
	if ex == je {
		goto fh
	}
	if ex == 0 {
		goto fi
	}
	ey = ex
	ez = je
fj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jf = int32(*(*uint8)(unsafe.Add(a, uint32(ey))))
	oJ = int32(*(*uint8)(unsafe.Add(a, uint32(ez))))
	if jf != oJ {
		goto fk
	}
	jg = 1
	if jf != 0 {
		ey = ey + jg
		ez = ez + jg
		goto fj
	}
	be = 1
al:
	if be == 0 {
		goto a0
	}
	oK = *(*int32)(unsafe.Add(a, uint32(d)+36))
	eA = *(*int32)(unsafe.Add(a, uint32(oK)+8))
	jh = 8775412
	if eA == jh {
		goto fl
	}
	if eA == 0 {
		goto fm
	}
	eB = eA
	eC = jh
fn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ji = int32(*(*uint8)(unsafe.Add(a, uint32(eB))))
	oL = int32(*(*uint8)(unsafe.Add(a, uint32(eC))))
	if ji != oL {
		goto fo
	}
	jj = 1
	if ji != 0 {
		eB = eB + jj
		eC = eC + jj
		goto fn
	}
	bf = 1
am:
	if bf == 0 {
		goto a0
	}
	m.StepsLeft = b - 1
	Fn5895(m, l0, l1, d)
	a = m.M
	b = m.StepsLeft
	oM = m.ExcPending
	if oM != 0 {
		goto a
	}
	goto b
e7:
	aQ = 1
	goto aj
e8:
	aQ = 0
	goto aj
fa:
	aQ = 0
	goto aj
fb:
	aR = 1
	goto ak
fc:
	aR = 0
	goto ak
fe:
	aR = 0
	goto ak
fp:
	m.StepsLeft = b - 1
	nz = Fn6019(m, 22)
	a = m.M
	b = m.StepsLeft
	nA = m.ExcPending
	if nA != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	nB = Fn5878(m, l0, z, nz, c+136)
	a = m.M
	b = m.StepsLeft
	nC = m.ExcPending
	if nC != 0 {
		goto a
	}
	if nB != 0 {
		goto b
	}
	aT = *(*int32)(unsafe.Add(a, uint32(c)+136))
	h5 = 8482406
	if aT == h5 {
		goto fq
	}
	if aT == 0 {
		goto fr
	}
	dL = aT
	dM = h5
fs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h6 = int32(*(*uint8)(unsafe.Add(a, uint32(dL))))
	nD = int32(*(*uint8)(unsafe.Add(a, uint32(dM))))
	if h6 != nD {
		goto ft
	}
	h7 = 1
	if h6 != 0 {
		dL = dL + h7
		dM = dM + h7
		goto fs
	}
	aU = 1
an:
	if aU != 0 {
		goto fu
	}
	dN = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	ib = 8704370
	if dN == ib {
		goto fv
	}
	if dN == 0 {
		goto fw
	}
	dO = dN
	dP = ib
fx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ic = int32(*(*uint8)(unsafe.Add(a, uint32(dO))))
	nN = int32(*(*uint8)(unsafe.Add(a, uint32(dP))))
	if ic != nN {
		goto fy
	}
	id = 1
	if ic != 0 {
		dO = dO + id
		dP = dP + id
		goto fx
	}
	aW = 1
ao:
	if aW == 0 {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = 0
	m.StepsLeft = b - 1
	Fn5868(m, c+140, l0, d)
	a = m.M
	b = m.StepsLeft
	nO = m.ExcPending
	if nO != 0 {
		goto a
	}
	nP = *(*int32)(unsafe.Add(a, uint32(c)+140))
	m.StepsLeft = b - 1
	ie = Fn5072(m, nP, 8926560)
	a = m.M
	b = m.StepsLeft
	nQ = m.ExcPending
	if nQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = ie
	m.StepsLeft = b - 1
	ig = Fn5072(m, ie, 8987272)
	a = m.M
	b = m.StepsLeft
	nR = m.ExcPending
	if nR != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = ig
	aX = 0
	m.StepsLeft = b - 1
	Fn5859(m, l0, 2, 3057, d, aX, ig, 8704370, aX, aX, aX)
	a = m.M
	b = m.StepsLeft
	nS = m.ExcPending
	if nS != 0 {
		goto a
	}
	ih = *(*int32)(unsafe.Add(a, uint32(c)+140))
	if ih == 0 {
		goto a1
	}
	nT = *(*int32)(unsafe.Add(a, _consts[27]))
	m.StepsLeft = b - 1
	m.T0[nT].(func(*base.Module, int32))(m, ih)
	a = m.M
	b = m.StepsLeft
	nU = m.ExcPending
	if nU != 0 {
		goto a
	}
a1:
	nV = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	m.StepsLeft = b - 1
	f = Fn5890(m, l0, aT, nV, d, 1)
	a = m.M
	b = m.StepsLeft
	nW = m.ExcPending
	if nW != 0 {
		goto a
	}
	if f == 0 {
		goto b
	}
	nX = *(*int32)(unsafe.Add(a, uint32(f)+60))
	*(*int32)(unsafe.Add(a, uint32(f)+60)) = nX | 1
	ii = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if ii == 0 {
		goto fz
	}
	o = ii
fA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ij = *(*int32)(unsafe.Add(a, uint32(o)+36))
	if ij == 0 {
		goto fB
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(ij)+8))
	iz = 8775412
	if d5 == iz {
		goto fC
	}
	if d5 == 0 {
		goto fD
	}
	d6 = d5
	d7 = iz
fE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iA = int32(*(*uint8)(unsafe.Add(a, uint32(d6))))
	n3 = int32(*(*uint8)(unsafe.Add(a, uint32(d7))))
	if iA != n3 {
		goto fF
	}
	iB = 1
	if iA != 0 {
		d6 = d6 + iB
		d7 = d7 + iB
		goto fE
	}
	a3 = 1
ap:
	if a3 == 0 {
		goto i
	}
fG:
	m.StepsLeft = b - 1
	Fn5882(m, l0, o)
	a = m.M
	b = m.StepsLeft
	n4 = m.ExcPending
	if n4 != 0 {
		goto a
	}
i:
	iC = *(*int32)(unsafe.Add(a, uint32(o)+24))
	if iC != 0 {
		o = iC
		goto fA
	}
	a4 = f + 24
	d8 = f + 28
	iD = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if iD == 0 {
		a6 = a4
		ec = d8
		goto a2
	}
	P = iD
fH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n5 = *(*int32)(unsafe.Add(a, uint32(P)+36))
	if n5 == 0 {
		goto fI
	}
fJ:
	iH = *(*int32)(unsafe.Add(a, uint32(P)+24))
	if iH != 0 {
		P = iH
		goto fH
	}
	a6 = a4
	ec = d8
a2:
	iI = 0
	*(*int32)(unsafe.Add(a, uint32(ec))) = iI
	*(*int32)(unsafe.Add(a, uint32(a6))) = iI
	iJ = a6
fK:
	iK = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if iK == 0 {
		goto a3
	}
	Q = iK
fL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n9 = *(*int32)(unsafe.Add(a, uint32(Q)+36))
	if n9 == 0 {
		goto fM
	}
fN:
	iO = *(*int32)(unsafe.Add(a, uint32(Q)+24))
	if iO != 0 {
		Q = iO
		goto fL
	}
a3:
	m.StepsLeft = b - 1
	eg = Fn5507(m, d, 8720612)
	a = m.M
	b = m.StepsLeft
	od = m.ExcPending
	if od != 0 {
		goto a
	}
	if eg == 0 {
		goto fO
	}
	oe = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	m.StepsLeft = b - 1
	iP = Fn5542(m, oe, eg, -1)
	a = m.M
	b = m.StepsLeft
	of = m.ExcPending
	if of != 0 {
		goto a
	}
	og = *(*int32)(unsafe.Add(a, _consts[27]))
	m.StepsLeft = b - 1
	m.T0[og].(func(*base.Module, int32))(m, eg)
	a = m.M
	b = m.StepsLeft
	oh = m.ExcPending
	if oh != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = iP
	iQ = f + 44
	if iP == 0 {
		eh = iQ
		goto a4
	}
	oi = *(*int32)(unsafe.Add(a, uint32(f)+60))
	*(*int32)(unsafe.Add(a, uint32(f)+60)) = oi | 512
	eh = iQ
a4:
	iR = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if iR == 0 {
		goto aq
	}
	H = iR
fP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oj = *(*int32)(unsafe.Add(a, uint32(H)+36))
	if oj == 0 {
		goto fQ
	}
fR:
	iV = *(*int32)(unsafe.Add(a, uint32(H)+24))
	if iV != 0 {
		H = iV
		goto fP
	}
aq:
	p = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if p == 0 {
		goto b
	}
	op = *(*int32)(unsafe.Add(a, uint32(p)+36))
	if op == 0 {
		i = p
		goto ar
	}
	el = *(*int32)(unsafe.Add(a, uint32(p)+8))
	iW = 8566134
	if el == iW {
		goto fS
	}
	if el == 0 {
		goto fT
	}
	em = el
	en = iW
fU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iX = int32(*(*uint8)(unsafe.Add(a, uint32(em))))
	oq = int32(*(*uint8)(unsafe.Add(a, uint32(en))))
	if iX != oq {
		goto fV
	}
	iY = 1
	if iX != 0 {
		em = em + iY
		en = en + iY
		goto fU
	}
	a9 = 1
as:
	if a9 == 0 {
		i = p
		goto ar
	}
	or = *(*int32)(unsafe.Add(a, uint32(p)+36))
	eo = *(*int32)(unsafe.Add(a, uint32(or)+8))
	iZ = 8775412
	if eo == iZ {
		goto fW
	}
	if eo == 0 {
		goto fX
	}
	ep = eo
	eq = iZ
fY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i0 = int32(*(*uint8)(unsafe.Add(a, uint32(ep))))
	os = int32(*(*uint8)(unsafe.Add(a, uint32(eq))))
	if i0 != os {
		goto fZ
	}
	i1 = 1
	if i0 != 0 {
		ep = ep + i1
		eq = eq + i1
		goto fY
	}
	ba = 1
at:
	if ba == 0 {
		i = p
		goto ar
	}
	m.StepsLeft = b - 1
	ot = Fn5881(m, l0, p, 1)
	a = m.M
	b = m.StepsLeft
	ou = m.ExcPending
	if ou != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = ot
	i2 = *(*int32)(unsafe.Add(a, uint32(p)+24))
	if i2 == 0 {
		goto b
	}
	i = i2
ar:
	ov = *(*int32)(unsafe.Add(a, uint32(i)+36))
	if ov == 0 {
		bd = i
		goto au
	}
	er = *(*int32)(unsafe.Add(a, uint32(i)+8))
	i3 = 8666560
	if er == i3 {
		goto f0
	}
	if er == 0 {
		goto f1
	}
	es = er
	et = i3
f2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i4 = int32(*(*uint8)(unsafe.Add(a, uint32(es))))
	ow = int32(*(*uint8)(unsafe.Add(a, uint32(et))))
	if i4 != ow {
		goto f3
	}
	i5 = 1
	if i4 != 0 {
		es = es + i5
		et = et + i5
		goto f2
	}
	bb = 1
av:
	if bb == 0 {
		bd = i
		goto au
	}
	ox = *(*int32)(unsafe.Add(a, uint32(i)+36))
	eu = *(*int32)(unsafe.Add(a, uint32(ox)+8))
	i6 = 8775412
	if eu == i6 {
		goto f4
	}
	if eu == 0 {
		goto f5
	}
	ev = eu
	ew = i6
f6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i7 = int32(*(*uint8)(unsafe.Add(a, uint32(ev))))
	oy = int32(*(*uint8)(unsafe.Add(a, uint32(ew))))
	if i7 != oy {
		goto f7
	}
	i8 = 1
	if i7 != 0 {
		ev = ev + i8
		ew = ew + i8
		goto f6
	}
	bc = 1
aw:
	if bc == 0 {
		bd = i
		goto au
	}
	oz = *(*int32)(unsafe.Add(a, uint32(iJ)))
	if oz != 0 {
		goto f8
	}
	m.StepsLeft = b - 1
	oB = Fn5888(m, l0, l1, i, 0)
	a = m.M
	b = m.StepsLeft
	oC = m.ExcPending
	if oC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = oB
f9:
	i9 = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if i9 == 0 {
		goto b
	}
	bd = i9
au:
	ja = 0
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = ja
	m.StepsLeft = b - 1
	oD = Fn5867(m, c+140, ja, d)
	a = m.M
	b = m.StepsLeft
	oE = m.ExcPending
	if oE != 0 {
		goto a
	}
	jb = 8915388
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = jb
	jc = *(*int32)(unsafe.Add(a, uint32(c)+140))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = jc
	m.StepsLeft = b - 1
	Fn5875(m, l0, bd, 3033, 2, jc, jb, 0, 8985210, c - -64)
	a = m.M
	b = m.StepsLeft
	oF = m.ExcPending
	if oF != 0 {
		goto a
	}
	jd = *(*int32)(unsafe.Add(a, uint32(c)+140))
	if jd == 0 {
		goto b
	}
	oG = *(*int32)(unsafe.Add(a, _consts[27]))
	m.StepsLeft = b - 1
	m.T0[oG].(func(*base.Module, int32))(m, jd)
	a = m.M
	b = m.StepsLeft
	oH = m.ExcPending
	if oH != 0 {
		goto a
	}
	goto b
ff:
	z = hW
ga:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ns = *(*int32)(unsafe.Add(a, uint32(z)+36))
	if ns == 0 {
		goto gb
	}
gc:
	h0 = *(*int32)(unsafe.Add(a, uint32(z)+24))
	if h0 != 0 {
		z = h0
		goto ga
	}
	goto fg
gb:
	dI = *(*int32)(unsafe.Add(a, uint32(z)+8))
	hX = 8674312
	if dI == hX {
		goto gd
	}
	if dI == 0 {
		goto ge
	}
	dJ = dI
	dK = hX
gf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hY = int32(*(*uint8)(unsafe.Add(a, uint32(dJ))))
	nt = int32(*(*uint8)(unsafe.Add(a, uint32(dK))))
	if hY != nt {
		goto gg
	}
	hZ = 1
	if hY != 0 {
		dJ = dJ + hZ
		dK = dK + hZ
		goto gf
	}
	aS = 1
ax:
	if aS != 0 {
		goto fp
	}
	goto gc
gd:
	aS = 1
	goto ax
ge:
	aS = 0
	goto ax
gg:
	aS = 0
	goto ax
fq:
	aU = 1
	goto an
fr:
	aU = 0
	goto an
ft:
	aU = 0
	goto an
fu:
	m.StepsLeft = b - 1
	nE = Fn6019(m, 22)
	a = m.M
	b = m.StepsLeft
	nF = m.ExcPending
	if nF != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = 0
	m.StepsLeft = b - 1
	Fn5868(m, c+140, l0, z)
	a = m.M
	b = m.StepsLeft
	nG = m.ExcPending
	if nG != 0 {
		goto a
	}
	nH = *(*int32)(unsafe.Add(a, uint32(c)+140))
	m.StepsLeft = b - 1
	h8 = Fn5072(m, nH, 8925109)
	a = m.M
	b = m.StepsLeft
	nI = m.ExcPending
	if nI != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = h8
	m.StepsLeft = b - 1
	h9 = Fn5072(m, h8, 8987272)
	a = m.M
	b = m.StepsLeft
	nJ = m.ExcPending
	if nJ != 0 {
		goto a
	}
	aV = 0
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = aV
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = h9
	j1 = 0
	*(*int64)(unsafe.Add(a, uint32(c)+84)) = j1
	*(*int64)(unsafe.Add(a, uint32(c)+92)) = j1
	m.StepsLeft = b - 1
	Fn5875(m, l0, z, 3056, 2, aV, aV, aV, h9, c+80)
	a = m.M
	b = m.StepsLeft
	nK = m.ExcPending
	if nK != 0 {
		goto a
	}
	ia = *(*int32)(unsafe.Add(a, uint32(c)+140))
	if ia == 0 {
		goto b
	}
	nL = *(*int32)(unsafe.Add(a, _consts[27]))
	m.StepsLeft = b - 1
	m.T0[nL].(func(*base.Module, int32))(m, ia)
	a = m.M
	b = m.StepsLeft
	nM = m.ExcPending
	if nM != 0 {
		goto a
	}
	goto b
fv:
	aW = 1
	goto ao
fw:
	aW = 0
	goto ao
fy:
	aW = 0
	goto ao
gh:
	m.StepsLeft = b - 1
	n7 = Fn5891(m, l0, l1, P, d8, a4)
	a = m.M
	b = m.StepsLeft
	n8 = m.ExcPending
	if n8 != 0 {
		goto a
	}
	iJ = a4
	goto fK
fz:
	a6 = f + 24
	ec = f + 28
	goto a2
fB:
	dQ = *(*int32)(unsafe.Add(a, uint32(o)+8))
	ik = 8719583
	if dQ == ik {
		goto gi
	}
	if dQ == 0 {
		goto gj
	}
	dR = dQ
	dS = ik
gk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	il = int32(*(*uint8)(unsafe.Add(a, uint32(dR))))
	nY = int32(*(*uint8)(unsafe.Add(a, uint32(dS))))
	if il != nY {
		goto gl
	}
	im = 1
	if il != 0 {
		dR = dR + im
		dS = dS + im
		goto gk
	}
	aY = 1
ay:
	if aY != 0 {
		goto i
	}
	dT = *(*int32)(unsafe.Add(a, uint32(o)+8))
	in = 8444405
	if dT == in {
		goto gm
	}
	if dT == 0 {
		goto gn
	}
	dU = dT
	dV = in
gp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	io = int32(*(*uint8)(unsafe.Add(a, uint32(dU))))
	nZ = int32(*(*uint8)(unsafe.Add(a, uint32(dV))))
	if io != nZ {
		goto gq
	}
	ip = 1
	if io != 0 {
		dU = dU + ip
		dV = dV + ip
		goto gp
	}
	aZ = 1
az:
	if aZ != 0 {
		goto i
	}
	dW = *(*int32)(unsafe.Add(a, uint32(o)+8))
	iq = 8720612
	if dW == iq {
		goto gr
	}
	if dW == 0 {
		goto gs
	}
	dX = dW
	dY = iq
gt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ir = int32(*(*uint8)(unsafe.Add(a, uint32(dX))))
	n0 = int32(*(*uint8)(unsafe.Add(a, uint32(dY))))
	if ir != n0 {
		goto gu
	}
	is = 1
	if ir != 0 {
		dX = dX + is
		dY = dY + is
		goto gt
	}
	a0 = 1
aA:
	if a0 != 0 {
		goto i
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(o)+8))
	it = 8674312
	if dZ == it {
		goto gv
	}
	if dZ == 0 {
		goto gw
	}
	d0 = dZ
	d1 = it
gx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iu = int32(*(*uint8)(unsafe.Add(a, uint32(d0))))
	n1 = int32(*(*uint8)(unsafe.Add(a, uint32(d1))))
	if iu != n1 {
		goto gy
	}
	iv = 1
	if iu != 0 {
		d0 = d0 + iv
		d1 = d1 + iv
		goto gx
	}
	a1 = 1
aB:
	if a1 != 0 {
		goto i
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	iw = 8665746
	if d2 == iw {
		goto gz
	}
	if d2 == 0 {
		goto gA
	}
	d3 = d2
	d4 = iw
gB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ix = int32(*(*uint8)(unsafe.Add(a, uint32(d3))))
	n2 = int32(*(*uint8)(unsafe.Add(a, uint32(d4))))
	if ix != n2 {
		goto gC
	}
	iy = 1
	if ix != 0 {
		d3 = d3 + iy
		d4 = d4 + iy
		goto gB
	}
	a2 = 1
aC:
	if a2 == 0 {
		goto fG
	}
	goto i
gi:
	aY = 1
	goto ay
gj:
	aY = 0
	goto ay
gl:
	aY = 0
	goto ay
gm:
	aZ = 1
	goto az
gn:
	aZ = 0
	goto az
gq:
	aZ = 0
	goto az
gr:
	a0 = 1
	goto aA
gs:
	a0 = 0
	goto aA
gu:
	a0 = 0
	goto aA
gv:
	a1 = 1
	goto aB
gw:
	a1 = 0
	goto aB
gy:
	a1 = 0
	goto aB
gz:
	a2 = 1
	goto aC
gA:
	a2 = 0
	goto aC
gC:
	a2 = 0
	goto aC
fC:
	a3 = 1
	goto ap
fD:
	a3 = 0
	goto ap
fF:
	a3 = 0
	goto ap
fI:
	d9 = *(*int32)(unsafe.Add(a, uint32(P)+8))
	iE = 8665746
	if d9 == iE {
		goto gD
	}
	if d9 == 0 {
		goto gE
	}
	ea = d9
	eb = iE
gF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iF = int32(*(*uint8)(unsafe.Add(a, uint32(ea))))
	n6 = int32(*(*uint8)(unsafe.Add(a, uint32(eb))))
	if iF != n6 {
		goto gG
	}
	iG = 1
	if iF != 0 {
		ea = ea + iG
		eb = eb + iG
		goto gF
	}
	a5 = 1
aD:
	if a5 != 0 {
		goto gh
	}
	goto fJ
gD:
	a5 = 1
	goto aD
gE:
	a5 = 0
	goto aD
gG:
	a5 = 0
	goto aD
gH:
	m.StepsLeft = b - 1
	ob = Fn5877(m, l0, Q)
	a = m.M
	b = m.StepsLeft
	oc = m.ExcPending
	if oc != 0 {
		goto a
	}
	goto a3
fM:
	ed = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	iL = 8719583
	if ed == iL {
		goto gI
	}
	if ed == 0 {
		goto gJ
	}
	ee = ed
	ef = iL
gK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iM = int32(*(*uint8)(unsafe.Add(a, uint32(ee))))
	oa = int32(*(*uint8)(unsafe.Add(a, uint32(ef))))
	if iM != oa {
		goto gL
	}
	iN = 1
	if iM != 0 {
		ee = ee + iN
		ef = ef + iN
		goto gK
	}
	a7 = 1
aE:
	if a7 != 0 {
		goto gH
	}
	goto fN
gI:
	a7 = 1
	goto aE
gJ:
	a7 = 0
	goto aE
gL:
	a7 = 0
	goto aE
fO:
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = 0
	eh = f + 44
	goto a4
gM:
	ol = int32(*(*uint8)(unsafe.Add(a, uint32(f)+61)))
	if ol&2 != 0 {
		goto gN
	}
	m.StepsLeft = b - 1
	on = Fn5893(m, l0, H)
	a = m.M
	b = m.StepsLeft
	oo = m.ExcPending
	if oo != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(eh))) = on
	goto aq
fQ:
	ei = *(*int32)(unsafe.Add(a, uint32(H)+8))
	iS = 8444405
	if ei == iS {
		goto gO
	}
	if ei == 0 {
		goto gP
	}
	ej = ei
	ek = iS
gQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iT = int32(*(*uint8)(unsafe.Add(a, uint32(ej))))
	ok = int32(*(*uint8)(unsafe.Add(a, uint32(ek))))
	if iT != ok {
		goto gR
	}
	iU = 1
	if iT != 0 {
		ej = ej + iU
		ek = ek + iU
		goto gQ
	}
	a8 = 1
aF:
	if a8 != 0 {
		goto gM
	}
	goto fR
gO:
	a8 = 1
	goto aF
gP:
	a8 = 0
	goto aF
gR:
	a8 = 0
	goto aF
gN:
	m.StepsLeft = b - 1
	Fn5892(m, l0, f, H)
	a = m.M
	b = m.StepsLeft
	om = m.ExcPending
	if om != 0 {
		goto a
	}
	goto aq
fS:
	a9 = 1
	goto as
fT:
	a9 = 0
	goto as
fV:
	a9 = 0
	goto as
fW:
	ba = 1
	goto at
fX:
	ba = 0
	goto at
fZ:
	ba = 0
	goto at
f0:
	bb = 1
	goto av
f1:
	bb = 0
	goto av
f3:
	bb = 0
	goto av
f4:
	bc = 1
	goto aw
f5:
	bc = 0
	goto aw
f7:
	bc = 0
	goto aw
f8:
	m.StepsLeft = b - 1
	Fn5894(m, l0, 3055, d, i, 8639745, 0)
	a = m.M
	b = m.StepsLeft
	oA = m.ExcPending
	if oA != 0 {
		goto a
	}
	goto f9
a0:
	oN = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if oN == 0 {
		goto f
	}
	eD = *(*int32)(unsafe.Add(a, uint32(d)+8))
	jk = 8544112
	if eD == jk {
		goto gS
	}
	if eD == 0 {
		goto gT
	}
	eE = eD
	eF = jk
gU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jl = int32(*(*uint8)(unsafe.Add(a, uint32(eE))))
	oO = int32(*(*uint8)(unsafe.Add(a, uint32(eF))))
	if jl != oO {
		goto gV
	}
	jm = 1
	if jl != 0 {
		eE = eE + jm
		eF = eF + jm
		goto gU
	}
	bg = 1
aG:
	if bg == 0 {
		goto a5
	}
	oP = *(*int32)(unsafe.Add(a, uint32(d)+36))
	eG = *(*int32)(unsafe.Add(a, uint32(oP)+8))
	jn = 8775412
	if eG == jn {
		goto gW
	}
	if eG == 0 {
		goto gX
	}
	eH = eG
	eI = jn
gY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jo = int32(*(*uint8)(unsafe.Add(a, uint32(eH))))
	oQ = int32(*(*uint8)(unsafe.Add(a, uint32(eI))))
	if jo != oQ {
		goto gZ
	}
	jp = 1
	if jo != 0 {
		eH = eH + jp
		eI = eI + jp
		goto gY
	}
	bh = 1
aH:
	if bh == 0 {
		goto a5
	}
	m.StepsLeft = b - 1
	Fn5896(m, l0, l1, d)
	a = m.M
	b = m.StepsLeft
	oR = m.ExcPending
	if oR != 0 {
		goto a
	}
	goto b
fh:
	be = 1
	goto al
fi:
	be = 0
	goto al
fk:
	be = 0
	goto al
fl:
	bf = 1
	goto am
fm:
	bf = 0
	goto am
fo:
	bf = 0
	goto am
a5:
	oS = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if oS == 0 {
		goto f
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	jq = 8566136
	if eJ == jq {
		goto g0
	}
	if eJ == 0 {
		goto g1
	}
	eK = eJ
	eL = jq
g2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jr = int32(*(*uint8)(unsafe.Add(a, uint32(eK))))
	oT = int32(*(*uint8)(unsafe.Add(a, uint32(eL))))
	if jr != oT {
		goto g3
	}
	js = 1
	if jr != 0 {
		eK = eK + js
		eL = eL + js
		goto g2
	}
	bi = 1
aI:
	if bi == 0 {
		goto f
	}
	oU = *(*int32)(unsafe.Add(a, uint32(d)+36))
	eM = *(*int32)(unsafe.Add(a, uint32(oU)+8))
	jt = 8775412
	if eM == jt {
		goto g4
	}
	if eM == 0 {
		goto g5
	}
	eN = eM
	eO = jt
g6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ju = int32(*(*uint8)(unsafe.Add(a, uint32(eN))))
	oV = int32(*(*uint8)(unsafe.Add(a, uint32(eO))))
	if ju != oV {
		goto g7
	}
	jv = 1
	if ju != 0 {
		eN = eN + jv
		eO = eO + jv
		goto g6
	}
	bj = 1
aJ:
	if bj == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	eP = Fn5507(m, d, 8674312)
	a = m.M
	b = m.StepsLeft
	oW = m.ExcPending
	if oW != 0 {
		goto a
	}
	if eP != 0 {
		goto g8
	}
g9:
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	eQ = 0
	m.StepsLeft = b - 1
	Fn5875(m, l0, d, 1723, 2, eQ, eQ, eQ, 8970816, c+16)
	a = m.M
	b = m.StepsLeft
	o1 = m.ExcPending
	if o1 != 0 {
		goto a
	}
	goto b
gS:
	bg = 1
	goto aG
gT:
	bg = 0
	goto aG
gV:
	bg = 0
	goto aG
gW:
	bh = 1
	goto aH
gX:
	bh = 0
	goto aH
gZ:
	bh = 0
	goto aH
g0:
	bi = 1
	goto aI
g1:
	bi = 0
	goto aI
g3:
	bi = 0
	goto aI
g4:
	bj = 1
	goto aJ
g5:
	bj = 0
	goto aJ
g7:
	bj = 0
	goto aJ
ha:
	o2 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	o3 = *(*int32)(unsafe.Add(a, _consts[28]))
	m.StepsLeft = b - 1
	u = m.T0[o3].(func(*base.Module, int32) int32)(m, 20)
	a = m.M
	b = m.StepsLeft
	o4 = m.ExcPending
	if o4 != 0 {
		goto a
	}
	if u == 0 {
		goto hb
	}
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = o2
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = jw
	*(*int32)(unsafe.Add(a, uint32(u))) = 18
	pa = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	pb = *(*int32)(unsafe.Add(a, uint32(pa)+16))
	m.StepsLeft = b - 1
	pc = Fn5897(m, pb+44, 5, u)
	a = m.M
	b = m.StepsLeft
	pd = m.ExcPending
	if pd != 0 {
		goto a
	}
	if pc < 0 {
		goto hc
	}
	jx = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if jx == 0 {
		goto a6
	}
	R = jx
hd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pl = *(*int32)(unsafe.Add(a, uint32(R)+36))
	if pl == 0 {
		goto he
	}
hf:
	jB = *(*int32)(unsafe.Add(a, uint32(R)+24))
	if jB != 0 {
		R = jB
		goto hd
	}
a6:
	q = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if q == 0 {
		goto b
	}
	pp = *(*int32)(unsafe.Add(a, uint32(q)+36))
	if pp == 0 {
		bn = q
		goto aK
	}
	eU = *(*int32)(unsafe.Add(a, uint32(q)+8))
	jC = 8566134
	if eU == jC {
		goto hg
	}
	if eU == 0 {
		goto hh
	}
	eV = eU
	eW = jC
hi:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jD = int32(*(*uint8)(unsafe.Add(a, uint32(eV))))
	pq = int32(*(*uint8)(unsafe.Add(a, uint32(eW))))
	if jD != pq {
		goto hj
	}
	jE = 1
	if jD != 0 {
		eV = eV + jE
		eW = eW + jE
		goto hi
	}
	bl = 1
aL:
	if bl == 0 {
		bn = q
		goto aK
	}
	pr = *(*int32)(unsafe.Add(a, uint32(q)+36))
	eX = *(*int32)(unsafe.Add(a, uint32(pr)+8))
	jF = 8775412
	if eX == jF {
		goto hk
	}
	if eX == 0 {
		goto hl
	}
	eY = eX
	eZ = jF
hm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jG = int32(*(*uint8)(unsafe.Add(a, uint32(eY))))
	ps = int32(*(*uint8)(unsafe.Add(a, uint32(eZ))))
	if jG != ps {
		goto hn
	}
	jH = 1
	if jG != 0 {
		eY = eY + jH
		eZ = eZ + jH
		goto hm
	}
	bm = 1
aM:
	if bm == 0 {
		bn = q
		goto aK
	}
	m.StepsLeft = b - 1
	pt = Fn5881(m, l0, q, 1)
	a = m.M
	b = m.StepsLeft
	pu = m.ExcPending
	if pu != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = pt
	jI = *(*int32)(unsafe.Add(a, uint32(q)+24))
	if jI == 0 {
		goto b
	}
	bn = jI
aK:
	jJ = 0
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = jJ
	m.StepsLeft = b - 1
	pv = Fn5867(m, c+140, jJ, d)
	a = m.M
	b = m.StepsLeft
	pw = m.ExcPending
	if pw != 0 {
		goto a
	}
	jK = 8915374
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = jK
	jL = *(*int32)(unsafe.Add(a, uint32(c)+140))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = jL
	m.StepsLeft = b - 1
	Fn5875(m, l0, bn, 3033, 2, jL, jK, 0, 8985210, c+32)
	a = m.M
	b = m.StepsLeft
	px = m.ExcPending
	if px != 0 {
		goto a
	}
	jM = *(*int32)(unsafe.Add(a, uint32(c)+140))
	if jM == 0 {
		goto b
	}
	py = *(*int32)(unsafe.Add(a, _consts[27]))
	m.StepsLeft = b - 1
	m.T0[py].(func(*base.Module, int32))(m, jM)
	a = m.M
	b = m.StepsLeft
	pz = m.ExcPending
	if pz != 0 {
		goto a
	}
	goto b
g8:
	oX = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	m.StepsLeft = b - 1
	jw = Fn5542(m, oX, eP, -1)
	a = m.M
	b = m.StepsLeft
	oY = m.ExcPending
	if oY != 0 {
		goto a
	}
	oZ = *(*int32)(unsafe.Add(a, _consts[27]))
	m.StepsLeft = b - 1
	m.T0[oZ].(func(*base.Module, int32))(m, eP)
	a = m.M
	b = m.StepsLeft
	o0 = m.ExcPending
	if o0 != 0 {
		goto a
	}
	if jw != 0 {
		goto ha
	}
	goto g9
hb:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2
	o5 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = o5 + 1
	o6 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	o7 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o8 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	Fn5520(m, o6, o7, o8, 16, 0)
	a = m.M
	b = m.StepsLeft
	o9 = m.ExcPending
	if o9 != 0 {
		goto a
	}
	goto b
hc:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2
	pe = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = pe + 1
	pf = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	pg = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ph = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	Fn5520(m, pf, pg, ph, 16, 0)
	a = m.M
	b = m.StepsLeft
	pi = m.ExcPending
	if pi != 0 {
		goto a
	}
	pj = *(*int32)(unsafe.Add(a, _consts[27]))
	m.StepsLeft = b - 1
	m.T0[pj].(func(*base.Module, int32))(m, u)
	a = m.M
	b = m.StepsLeft
	pk = m.ExcPending
	if pk != 0 {
		goto a
	}
	goto b
ho:
	m.StepsLeft = b - 1
	pn = Fn5877(m, l0, R)
	a = m.M
	b = m.StepsLeft
	po = m.ExcPending
	if po != 0 {
		goto a
	}
	goto a6
he:
	eR = *(*int32)(unsafe.Add(a, uint32(R)+8))
	jy = 8719583
	if eR == jy {
		goto hp
	}
	if eR == 0 {
		goto hq
	}
	eS = eR
	eT = jy
hr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jz = int32(*(*uint8)(unsafe.Add(a, uint32(eS))))
	pm = int32(*(*uint8)(unsafe.Add(a, uint32(eT))))
	if jz != pm {
		goto hs
	}
	jA = 1
	if jz != 0 {
		eS = eS + jA
		eT = eT + jA
		goto hr
	}
	bk = 1
aN:
	if bk != 0 {
		goto ho
	}
	goto hf
hp:
	bk = 1
	goto aN
hq:
	bk = 0
	goto aN
hs:
	bk = 0
	goto aN
hg:
	bl = 1
	goto aL
hh:
	bl = 0
	goto aL
hj:
	bl = 0
	goto aL
hk:
	bm = 1
	goto aM
hl:
	bm = 0
	goto aM
hn:
	bm = 0
	goto aM
dp:
	bo = 1
	goto M
dq:
	bo = 0
	goto M
ds:
	bo = 0
	goto M
dt:
	bp = 1
	goto N
du:
	bp = 0
	goto N
dw:
	bp = 0
	goto N
dx:
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = bq
	S = j
	goto n
}
func Fn5885(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var I, J, K, L, N, r, O, P, w, e, Q, R, S, T, U, V int32
	var s, W, X, x, f, Y, Z, aa, ab, ac, ad, t, ae, af, y, g int32
	var ag, z, h, ah, d, ai, l, aj, ak, n, al, o, am, an, ao, A int32
	var ap, aq, ar, c, as, B, C, D, i, j, E, F, G, p, k, H int32
	var at, u, au, av, aw, ax, ay, q, v, az, aA int32
	if l2 == 0 {
		goto h
	}
	I = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	if I != 0 {
		goto i
	}
	R = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	if R == 0 {
		goto j
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if Z == 0 {
		goto k
	}
	z = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	ah = *(*int32)(unsafe.Add(a, _consts[28]))
	m.StepsLeft = b - 1
	d = m.T0[ah].(func(*base.Module, int32) int32)(m, 140)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if d == 0 {
		goto l
	}
	base.MemoryFill(m, d+4, int32(0), int32(136))
	*(*int32)(unsafe.Add(a, uint32(d))) = 1
	ak = *(*int32)(unsafe.Add(a, _consts[28]))
	m.StepsLeft = b - 1
	n = m.T0[ak].(func(*base.Module, int32) int32)(m, 12)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if n == 0 {
		goto m
	}
	A = 0
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = A
	*(*int64)(unsafe.Add(a, uint32(n))) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+128)) = n
	if h == A {
		goto n
	}
	ap = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = ap + 1
n:
	if z != 0 {
		goto o
	}
p:
	c = d
d:
	if c == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = l1
	as = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = as
	B = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	C = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	i = c
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = B
	j = *(*int32)(unsafe.Add(a, uint32(i)+92))
	if j == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = B
	E = *(*int32)(unsafe.Add(a, uint32(j)+88))
	if E != 0 {
		i = E
		goto r
	}
s:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	G = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	p = c
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = G
	k = *(*int32)(unsafe.Add(a, uint32(p)+92))
	if k == 0 {
		goto u
	}
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = G
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = F
	H = *(*int32)(unsafe.Add(a, uint32(k)+88))
	if H != 0 {
		p = H
		goto t
	}
u:
	at = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = at
	m.StepsLeft = b - 1
	u = Fn5872(m, c, l1, l2)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if u != 0 {
		goto v
	}
w:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	av = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = av
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ax = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aw + ax
	m.StepsLeft = b - 1
	Fn5850(m, c)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	q = u
b:
	m.StepsLeft = b
	return q
h:
	m.StepsLeft = b
	return 0
c:
	az = *(*int32)(unsafe.Add(a, _consts[27]))
	m.StepsLeft = b - 1
	m.T0[az].(func(*base.Module, int32))(m, v)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	m.StepsLeft = b
	return -1
i:
	m.StepsLeft = b - 1
	J = Fn5058(m, 8951758)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	L = Fn5072(m, J, 8761264)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	r = Fn5072(m, L, 8987272)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)))
	switch P - 1 {
	case 0:
		goto x
	case 1:
		w = 1818
		goto e
	default:
	}
y:
	if r == 0 {
		q = -1
		goto b
	}
	v = r
	goto c
a:
	m.StepsLeft = b
	return 0
e:
	e = 0
	m.StepsLeft = b - 1
	Fn5859(m, l0, 2, w, e, e, r, 8761287, e, e, e)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto y
x:
	w = 3069
	goto e
j:
	m.StepsLeft = b - 1
	S = Fn5058(m, 8951758)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	U = Fn5072(m, S, 8761223)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	s = Fn5072(m, U, 8987272)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)))
	switch X - 1 {
	case 0:
		goto z
	case 1:
		x = 1818
		goto f
	default:
	}
A:
	if s == 0 {
		q = -1
		goto b
	}
	v = s
	goto c
f:
	f = 0
	m.StepsLeft = b - 1
	Fn5859(m, l0, 2, x, f, f, s, 8761287, f, f, f)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto A
z:
	x = 3069
	goto f
k:
	m.StepsLeft = b - 1
	aa = Fn5058(m, 8951758)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ac = Fn5072(m, aa, 8518534)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	t = Fn5072(m, ac, 8987272)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0)))
	switch af - 1 {
	case 0:
		goto B
	case 1:
		y = 1818
		goto g
	default:
	}
C:
	if t == 0 {
		q = -1
		goto b
	}
	v = t
	goto c
g:
	g = 0
	m.StepsLeft = b - 1
	Fn5859(m, l0, 2, y, g, g, t, 8761287, g, g, g)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto C
B:
	y = 3069
	goto g
l:
	l = 0
	m.StepsLeft = b - 1
	Fn5520(m, l, l, l, 16, l)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	c = 0
	goto d
m:
	o = 0
	m.StepsLeft = b - 1
	Fn5520(m, o, o, o, 16, o)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+128)) = 0
	an = *(*int32)(unsafe.Add(a, _consts[27]))
	m.StepsLeft = b - 1
	m.T0[an].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	c = 0
	goto d
o:
	m.StepsLeft = b - 1
	aq = Fn5542(m, h, z, -1)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = aq
	goto p
q:
	m.StepsLeft = b
	return -1
v:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = u
	goto w
}
func Fn5886(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var af, g, d, bN, k, bO, ag, bP, ah, ai, bQ, dI, bR, v, aj, bS int32
	var ak, al, bT, dJ, bU, w, am, bV, an, ao, bW, dK, bX, x, dL, bY int32
	var bZ, p, dM, ap, b0, aq, ar, b1, dN, b2, y, b3, dO, dP, b4, q int32
	var dQ, as, b5, at, au, b6, dR, b7, z, b8, b9, dS, dT, ca, cb, dU int32
	var cc, dV, dW, dX, dY, dZ, d0, d1, av, d2, cd, d3, d4, d5, d6, d7 int32
	var d8, d9, ea, A, eb, ec, ed, ee, aw, ef, ce, eg, cf, r, eh, ei int32
	var ej, ek, i, el, em, en, ax, ay, az, cg, eo, ch, s, aA, ep, aB int32
	var eq, ci, er, l, B, es, cj, et, f, eu, ev, ew, ck, ex, cl, ey int32
	var aC, C, ez, cm, eA, eB, eC, eD, cn, eE, co, eF, aD, D, eG, cp int32
	var eH, eI, n, E, F, eJ, aE, aF, cq, eK, cr, t, cs, eL, eM, eN int32
	var eO, u, o, aG, eP, eQ, ct, eR, eS, eT, eU, eV, j, h, c, eW int32
	var aH, cu, aI, aJ, cv, eX, cw, G, eY, aK, cx, aL, aM, cy, eZ, cz int32
	var H, e0, aN, cA, aO, aP, cB, e1, cC, I, e2, aQ, cD, aR, aS, cE int32
	var e3, cF, J, e4, aT, cG, aU, aV, cH, e5, cI, K, e6, aW, cJ, aX int32
	var aY, cK, e7, cL, L, e8, aZ, cM, a0, a1, cN, e9, cO, N, fa, a2 int32
	var cP, a3, a4, cQ, fb, cR, O, fc, a5, cS, a6, a7, cT, fd, cU, P int32
	var fe, a8, cV, a9, ba, cW, ff, cX, Q, fg, bb, cY, bc, bd, cZ, fh int32
	var c0, R, fi, be, c1, bf, bg, c2, fj, c3, S, fk, bh, c4, bi, bj int32
	var c5, fl, c6, T, fm, bk, c7, bl, bm, c8, fn, c9, U, fo, fp, fq int32
	var bn, da, bo, bp, db, fr, dc, V, fs, bq, dd, br, bs, de, ft, df int32
	var W, fu, fv, fw, bt, dg, bu, bv, dh, fx, di, X, fy, bw, dj, bx int32
	var by, dk, fz, dl, Y, fA, fB, bz, dm, bA, bB, dn, fC, do, Z, fD int32
	var bC, dp, bD, bE, dq, fE, dr, aa, fF, ds, dt, fG, bF, du, bG, bH int32
	var dv, fH, dw, ab, fI, bI, dx, bJ, bK, dy, fJ, dz, ac, dA, ad, dB int32
	var fK, fL, dC, dD, bL, fM, dE, fN, fO, ae, fP, fQ, dF, dG, bM, fR int32
	var dH, fS, fT, e int32
	_, _, _, _, _, _, _, _ = dO, dS, eR, eT, fo, fu, fK, fP
	af = 0
	g = m.G0
	d = g + -64
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = af
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = af
	bN = *(*int32)(unsafe.Add(a, uint32(l2)+44))
	if bN == af {
		goto j
	}
	k = bN
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bO = *(*int32)(unsafe.Add(a, uint32(k)+36))
	if bO == 0 {
		goto W
	}
	am = *(*int32)(unsafe.Add(a, uint32(bO)+8))
	bV = 8775412
	if am == bV {
		goto X
	}
	if am == 0 {
		goto Y
	}
	an = am
	ao = bV
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	if bW != dK {
		goto aa
	}
	bX = 1
	if bW != 0 {
		an = an + bX
		ao = ao + bX
		goto Z
	}
	x = 1
k:
	if x == 0 {
		goto l
	}
ab:
	m.StepsLeft = b - 1
	Fn5882(m, l0, k)
	a = m.M
	b = m.StepsLeft
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
l:
	bY = *(*int32)(unsafe.Add(a, uint32(k)+24))
	if bY != 0 {
		k = bY
		goto V
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(l2)+44))
	if bZ == 0 {
		goto j
	}
	p = bZ
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dM = *(*int32)(unsafe.Add(a, uint32(p)+36))
	if dM == 0 {
		goto ad
	}
ae:
	b3 = *(*int32)(unsafe.Add(a, uint32(p)+24))
	if b3 != 0 {
		p = b3
		goto ac
	}
af:
	b4 = *(*int32)(unsafe.Add(a, uint32(l2)+44))
	if b4 == 0 {
		goto j
	}
	q = b4
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(q)+36))
	if dQ == 0 {
		goto ah
	}
ai:
	b8 = *(*int32)(unsafe.Add(a, uint32(q)+24))
	if b8 != 0 {
		q = b8
		goto ag
	}
j:
	b9 = 0
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = b9
	m.StepsLeft = b - 1
	dS = Fn5867(m, g+-4, b9, l2)
	a = m.M
	b = m.StepsLeft
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	ca = 8570815
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = ca
	cb = *(*int32)(unsafe.Add(a, uint32(d)+60))
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = cb
	m.StepsLeft = b - 1
	Fn5875(m, l0, l2, 3036, 2, cb, ca, 0, 8985854, g+-32)
	a = m.M
	b = m.StepsLeft
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	cc = *(*int32)(unsafe.Add(a, uint32(d)+60))
	if cc == 0 {
		goto e
	}
	dV = *(*int32)(unsafe.Add(a, _consts[27]))
	m.StepsLeft = b - 1
	m.T0[dV].(func(*base.Module, int32))(m, cc)
	a = m.M
	b = m.StepsLeft
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
e:
	ci = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ci != 0 {
		e = ci
		goto b
	}
	er = *(*int32)(unsafe.Add(a, uint32(d)+56))
	l = er
aj:
	B = 0
	es = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	m.StepsLeft = b - 1
	cj = Fn5871(m, l0, l3, l, B, B, B, l2, es, B, g+-12)
	a = m.M
	b = m.StepsLeft
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	if cj != 0 {
		e = cj
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)+52))
	if f != 0 {
		goto ak
	}
al:
	if l3 == 2 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = 0
	m.StepsLeft = b - 1
	Fn5868(m, g+-4, l0, l2)
	a = m.M
	b = m.StepsLeft
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	eD = *(*int32)(unsafe.Add(a, uint32(d)+60))
	m.StepsLeft = b - 1
	cn = Fn5072(m, eD, 8560154)
	a = m.M
	b = m.StepsLeft
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = cn
	m.StepsLeft = b - 1
	co = Fn5072(m, cn, 8987272)
	a = m.M
	b = m.StepsLeft
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = co
	aD = 3081
	D = 0
	m.StepsLeft = b - 1
	Fn5859(m, l0, 2, aD, l2, D, co, l, D, D, D)
	a = m.M
	b = m.StepsLeft
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	cp = *(*int32)(unsafe.Add(a, uint32(d)+60))
	if cp == 0 {
		u = aD
		goto m
	}
	eH = *(*int32)(unsafe.Add(a, _consts[27]))
	m.StepsLeft = b - 1
	m.T0[eH].(func(*base.Module, int32))(m, cp)
	a = m.M
	b = m.StepsLeft
	eI = m.ExcPending
	if eI != 0 {
		goto a
	}
	u = aD
m:
	if f == 0 {
		j = u
		goto f
	}
	o = u
	aG = 1
O:
	eP = *(*int32)(unsafe.Add(a, uint32(f)+32))
	if eP != 0 {
		j = o
		goto f
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if eQ == 0 {
		j = o
		goto f
	}
	if aG == 0 {
		goto an
	}
ao:
	m.StepsLeft = b - 1
	eR = Fn5885(m, l0, l1, f)
	a = m.M
	b = m.StepsLeft
	eS = m.ExcPending
	if eS != 0 {
		goto a
	}
	j = o
f:
	h = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if l3 == 3 {
		goto ap
	}
	if h == 0 {
		e = j
		goto b
	}
	fG = *(*int32)(unsafe.Add(a, uint32(h)+36))
	if fG == 0 {
		ad = h
		goto n
	}
	bF = *(*int32)(unsafe.Add(a, uint32(h)+8))
	du = 8566134
	if bF == du {
		goto aq
	}
	if bF == 0 {
		goto ar
	}
	bG = bF
	bH = du
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(bG))))
	fH = int32(*(*uint8)(unsafe.Add(a, uint32(bH))))
	if dv != fH {
		goto at
	}
	dw = 1
	if dv != 0 {
		bG = bG + dw
		bH = bH + dw
		goto as
	}
	ab = 1
o:
	if ab == 0 {
		ad = h
		goto n
	}
	fI = *(*int32)(unsafe.Add(a, uint32(h)+36))
	bI = *(*int32)(unsafe.Add(a, uint32(fI)+8))
	dx = 8775412
	if bI == dx {
		goto au
	}
	if bI == 0 {
		goto av
	}
	bJ = bI
	bK = dx
aw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(bJ))))
	fJ = int32(*(*uint8)(unsafe.Add(a, uint32(bK))))
	if dy != fJ {
		goto ax
	}
	dz = 1
	if dy != 0 {
		bJ = bJ + dz
		bK = bK + dz
		goto aw
	}
	ac = 1
p:
	if ac == 0 {
		ad = h
		goto n
	}
	dA = *(*int32)(unsafe.Add(a, uint32(h)+24))
	if dA == 0 {
		e = j
		goto b
	}
	ad = dA
n:
	dB = 0
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = dB
	m.StepsLeft = b - 1
	fK = Fn5867(m, g+-4, dB, l2)
	a = m.M
	b = m.StepsLeft
	fL = m.ExcPending
	if fL != 0 {
		goto a
	}
	dC = 8915374
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = dC
	dD = *(*int32)(unsafe.Add(a, uint32(d)+60))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = dD
	bL = 3033
	m.StepsLeft = b - 1
	Fn5875(m, l0, ad, bL, 2, dD, dC, 0, 8985210, g+-48)
	a = m.M
	b = m.StepsLeft
	fM = m.ExcPending
	if fM != 0 {
		goto a
	}
	dE = *(*int32)(unsafe.Add(a, uint32(d)+60))
	if dE == 0 {
		e = bL
		goto b
	}
	fN = *(*int32)(unsafe.Add(a, _consts[27]))
	m.StepsLeft = b - 1
	m.T0[fN].(func(*base.Module, int32))(m, dE)
	a = m.M
	b = m.StepsLeft
	fO = m.ExcPending
	if fO != 0 {
		goto a
	}
	e = bL
b:
	m.G0 = d - -64
	m.StepsLeft = b
	return e
ay:
	m.StepsLeft = b - 1
	dX = Fn6019(m, 29)
	a = m.M
	b = m.StepsLeft
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	dZ = Fn5878(m, l0, q, dX, g+-8)
	a = m.M
	b = m.StepsLeft
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	if dZ != 0 {
		goto e
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	m.StepsLeft = b - 1
	av = Fn5493(m, d1, l2)
	a = m.M
	b = m.StepsLeft
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	cd = *(*int32)(unsafe.Add(a, uint32(d)+56))
	if av == 0 {
		goto az
	}
	m.StepsLeft = b - 1
	d7 = Fn5206(m, cd, av)
	a = m.M
	b = m.StepsLeft
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	d9 = *(*int32)(unsafe.Add(a, _consts[27]))
	m.StepsLeft = b - 1
	m.T0[d9].(func(*base.Module, int32))(m, av)
	a = m.M
	b = m.StepsLeft
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	A = d7
aA:
	if A == 0 {
		goto aB
	}
	ek = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	m.StepsLeft = b - 1
	i = Fn5542(m, ek, A, -1)
	a = m.M
	b = m.StepsLeft
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = i
	em = *(*int32)(unsafe.Add(a, _consts[27]))
	m.StepsLeft = b - 1
	m.T0[em].(func(*base.Module, int32))(m, A)
	a = m.M
	b = m.StepsLeft
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if i == ax {
		goto aC
	}
	if i == 0 {
		goto aD
	}
	if ax == 0 {
		goto aE
	}
	ay = i
	az = ax
aF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(az))))
	if cg != eo {
		goto aG
	}
	ch = 1
	if cg != 0 {
		ay = ay + ch
		az = az + ch
		goto aF
	}
	s = 1
g:
	if s == 0 {
		l = i
		goto aj
	}
	if l3 == 3 {
		goto aH
	}
	aB = 0
	m.StepsLeft = b - 1
	Fn5884(m, l0, 3050, aB, l2, 8901399, i, aB, aB)
	a = m.M
	b = m.StepsLeft
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	goto e
W:
	ag = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bP = 8719583
	if ag == bP {
		goto aI
	}
	if ag == 0 {
		goto aJ
	}
	ah = ag
	ai = bP
aK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	if bQ != dI {
		goto aL
	}
	bR = 1
	if bQ != 0 {
		ah = ah + bR
		ai = ai + bR
		goto aK
	}
	v = 1
q:
	if v != 0 {
		goto l
	}
	aj = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bS = 8570815
	if aj == bS {
		goto aM
	}
	if aj == 0 {
		goto aN
	}
	ak = aj
	al = bS
aO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	if bT != dJ {
		goto aP
	}
	bU = 1
	if bT != 0 {
		ak = ak + bU
		al = al + bU
		goto aO
	}
	w = 1
r:
	if w == 0 {
		goto ab
	}
	goto l
aI:
	v = 1
	goto q
aJ:
	v = 0
	goto q
aL:
	v = 0
	goto q
aM:
	w = 1
	goto r
aN:
	w = 0
	goto r
aP:
	w = 0
	goto r
X:
	x = 1
	goto k
Y:
	x = 0
	goto k
aa:
	x = 0
	goto k
a:
	m.StepsLeft = b
	return 0
aQ:
	m.StepsLeft = b - 1
	dO = Fn5877(m, l0, p)
	a = m.M
	b = m.StepsLeft
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	goto af
ad:
	ap = *(*int32)(unsafe.Add(a, uint32(p)+8))
	b0 = 8719583
	if ap == b0 {
		goto aR
	}
	if ap == 0 {
		goto aS
	}
	aq = ap
	ar = b0
aT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	if b1 != dN {
		goto aU
	}
	b2 = 1
	if b1 != 0 {
		aq = aq + b2
		ar = ar + b2
		goto aT
	}
	y = 1
s:
	if y != 0 {
		goto aQ
	}
	goto ae
aR:
	y = 1
	goto s
aS:
	y = 0
	goto s
aU:
	y = 0
	goto s
ah:
	as = *(*int32)(unsafe.Add(a, uint32(q)+8))
	b5 = 8570815
	if as == b5 {
		goto aV
	}
	if as == 0 {
		goto aW
	}
	at = as
	au = b5
aX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	if b6 != dR {
		goto aY
	}
	b7 = 1
	if b6 != 0 {
		at = at + b7
		au = au + b7
		goto aX
	}
	z = 1
t:
	if z != 0 {
		goto ay
	}
	goto ai
aV:
	z = 1
	goto t
aW:
	z = 0
	goto t
aY:
	z = 0
	goto t
az:
	d3 = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)+72))
	m.StepsLeft = b - 1
	d5 = Fn5206(m, cd, d4)
	a = m.M
	b = m.StepsLeft
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	A = d5
	goto aA
aB:
	m.StepsLeft = b - 1
	eb = Fn5058(m, 8951758)
	a = m.M
	b = m.StepsLeft
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ed = Fn5072(m, eb, 8570783)
	a = m.M
	b = m.StepsLeft
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aw = Fn5072(m, ed, 8987272)
	a = m.M
	b = m.StepsLeft
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	ce = -1
	eg = *(*int32)(unsafe.Add(a, uint32(l0)))
	switch eg - 1 {
	case 0:
		goto aZ
	case 1:
		cf = 1818
		goto P
	default:
	}
a0:
	if aw == 0 {
		e = ce
		goto b
	}
	ei = *(*int32)(unsafe.Add(a, _consts[27]))
	m.StepsLeft = b - 1
	m.T0[ei].(func(*base.Module, int32))(m, aw)
	a = m.M
	b = m.StepsLeft
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	e = ce
	goto b
P:
	r = 0
	m.StepsLeft = b - 1
	Fn5859(m, l0, 2, cf, r, r, aw, 8668779, r, r, r)
	a = m.M
	b = m.StepsLeft
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	goto a0
aZ:
	cf = 3069
	goto P
aC:
	s = 1
	goto g
aD:
	s = 0
	goto g
aE:
	s = 0
	goto g
aG:
	s = 0
	goto g
aH:
	aA = 0
	m.StepsLeft = b - 1
	Fn5884(m, l0, 3081, aA, l2, 8901350, i, aA, aA)
	a = m.M
	b = m.StepsLeft
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	goto e
a1:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	E = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if E != 0 {
		goto a2
	}
	if n == 0 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = n
	cs = 0
	o = cs
	aG = cs
	goto O
ak:
	eu = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if eu != 0 {
		goto a1
	}
	goto al
am:
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = 0
	m.StepsLeft = b - 1
	Fn5868(m, g+-4, l0, l2)
	a = m.M
	b = m.StepsLeft
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
	ew = *(*int32)(unsafe.Add(a, uint32(d)+60))
	m.StepsLeft = b - 1
	ck = Fn5072(m, ew, 8571767)
	a = m.M
	b = m.StepsLeft
	ex = m.ExcPending
	if ex != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = ck
	m.StepsLeft = b - 1
	cl = Fn5072(m, ck, 8987272)
	a = m.M
	b = m.StepsLeft
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = cl
	aC = 3050
	C = 0
	m.StepsLeft = b - 1
	Fn5859(m, l0, 2, aC, l2, C, cl, l, C, C, C)
	a = m.M
	b = m.StepsLeft
	ez = m.ExcPending
	if ez != 0 {
		goto a
	}
	cm = *(*int32)(unsafe.Add(a, uint32(d)+60))
	if cm == 0 {
		u = aC
		goto m
	}
	eA = *(*int32)(unsafe.Add(a, _consts[27]))
	m.StepsLeft = b - 1
	m.T0[eA].(func(*base.Module, int32))(m, cm)
	a = m.M
	b = m.StepsLeft
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
	u = aC
	goto m
Q:
	o = 0
	aG = 1
	goto O
R:
	eO = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e = eO
	goto b
a3:
	eL = *(*int32)(unsafe.Add(a, uint32(f)+12))
	eM = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	m.StepsLeft = b - 1
	Fn5884(m, l0, 3050, 0, l2, 8775113, eL, l, eM)
	a = m.M
	b = m.StepsLeft
	eN = m.ExcPending
	if eN != 0 {
		goto a
	}
	goto R
a2:
	if n == 0 {
		goto a4
	}
	if E == n {
		goto a5
	}
	if E == 0 {
		goto a6
	}
	if n == 0 {
		goto a7
	}
	aE = E
	aF = n
a8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(aE))))
	eK = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	if cq != eK {
		goto a9
	}
	cr = 1
	if cq != 0 {
		aE = aE + cr
		aF = aF + cr
		goto a8
	}
	t = 1
h:
	if t == 0 {
		goto a3
	}
	goto Q
a4:
	F = 0
	m.StepsLeft = b - 1
	Fn5858(m, l0, 3050, l2, F, 8706069, l, F, F, F)
	a = m.M
	b = m.StepsLeft
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	goto R
a5:
	t = 1
	goto h
a6:
	t = 0
	goto h
a7:
	t = 0
	goto h
a9:
	t = 0
	goto h
ba:
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = ct | 512
	m.StepsLeft = b - 1
	eT = Fn5885(m, l0, l1, f)
	a = m.M
	b = m.StepsLeft
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
	eV = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = eV ^ 512
	j = o
	goto f
an:
	ct = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if ct&512 == 0 {
		goto ba
	}
	goto ao
d:
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = ae
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = ae
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = ae
	m.StepsLeft = b - 1
	fP = Fn5867(m, g+-4, ae, l2)
	a = m.M
	b = m.StepsLeft
	fQ = m.ExcPending
	if fQ != 0 {
		goto a
	}
	dF = 8903424
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = dF
	dG = *(*int32)(unsafe.Add(a, uint32(d)+60))
	*(*int32)(unsafe.Add(a, uint32(d))) = dG
	bM = 3033
	m.StepsLeft = b - 1
	Fn5875(m, l0, c, bM, 2, dG, dF, 0, 8985210, d)
	a = m.M
	b = m.StepsLeft
	fR = m.ExcPending
	if fR != 0 {
		goto a
	}
	dH = *(*int32)(unsafe.Add(a, uint32(d)+60))
	if dH == 0 {
		e = bM
		goto b
	}
	fS = *(*int32)(unsafe.Add(a, _consts[27]))
	m.StepsLeft = b - 1
	m.T0[fS].(func(*base.Module, int32))(m, dH)
	a = m.M
	b = m.StepsLeft
	fT = m.ExcPending
	if fT != 0 {
		goto a
	}
	e = bM
	goto b
ap:
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = f
	if h != 0 {
		goto bb
	}
bc:
	dt = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = dt
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = dt
	e = j
	goto b
bb:
	c = h
bd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eW = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if eW == 0 {
		goto d
	}
	aH = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cu = 8566134
	if aH == cu {
		goto be
	}
	if aH == 0 {
		goto bf
	}
	aI = aH
	aJ = cu
bg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(aI))))
	eX = int32(*(*uint8)(unsafe.Add(a, uint32(aJ))))
	if cv != eX {
		goto bh
	}
	cw = 1
	if cv != 0 {
		aI = aI + cw
		aJ = aJ + cw
		goto bg
	}
	G = 1
u:
	if G != 0 {
		goto bi
	}
bj:
	e0 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if e0 == 0 {
		goto d
	}
	aN = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cA = 8666560
	if aN == cA {
		goto bk
	}
	if aN == 0 {
		goto bl
	}
	aO = aN
	aP = cA
bm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(aO))))
	e1 = int32(*(*uint8)(unsafe.Add(a, uint32(aP))))
	if cB != e1 {
		goto bn
	}
	cC = 1
	if cB != 0 {
		aO = aO + cC
		aP = aP + cC
		goto bm
	}
	I = 1
v:
	if I != 0 {
		goto bo
	}
bp:
	e4 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if e4 == 0 {
		goto d
	}
	aT = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cG = 8665759
	if aT == cG {
		goto bq
	}
	if aT == 0 {
		goto br
	}
	aU = aT
	aV = cG
bs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(aU))))
	e5 = int32(*(*uint8)(unsafe.Add(a, uint32(aV))))
	if cH != e5 {
		goto bt
	}
	cI = 1
	if cH != 0 {
		aU = aU + cI
		aV = aV + cI
		goto bs
	}
	K = 1
w:
	if K != 0 {
		goto bu
	}
bv:
	e8 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if e8 == 0 {
		goto d
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cM = 8544112
	if aZ == cM {
		goto bw
	}
	if aZ == 0 {
		goto bx
	}
	a0 = aZ
	a1 = cM
by:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(a0))))
	e9 = int32(*(*uint8)(unsafe.Add(a, uint32(a1))))
	if cN != e9 {
		goto bz
	}
	cO = 1
	if cN != 0 {
		a0 = a0 + cO
		a1 = a1 + cO
		goto by
	}
	N = 1
x:
	if N != 0 {
		goto bA
	}
bB:
	fc = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if fc == 0 {
		goto d
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cS = 8544155
	if a5 == cS {
		goto bC
	}
	if a5 == 0 {
		goto bD
	}
	a6 = a5
	a7 = cS
bE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(a6))))
	fd = int32(*(*uint8)(unsafe.Add(a, uint32(a7))))
	if cT != fd {
		goto bF
	}
	cU = 1
	if cT != 0 {
		a6 = a6 + cU
		a7 = a7 + cU
		goto bE
	}
	P = 1
y:
	if P == 0 {
		goto d
	}
	fe = *(*int32)(unsafe.Add(a, uint32(c)+36))
	a8 = *(*int32)(unsafe.Add(a, uint32(fe)+8))
	cV = 8775412
	if a8 == cV {
		goto bG
	}
	if a8 == 0 {
		goto bH
	}
	a9 = a8
	ba = cV
bI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(a9))))
	ff = int32(*(*uint8)(unsafe.Add(a, uint32(ba))))
	if cW != ff {
		goto bJ
	}
	cX = 1
	if cW != 0 {
		a9 = a9 + cX
		ba = ba + cX
		goto bI
	}
	Q = 1
z:
	if Q == 0 {
		goto d
	}
i:
	fg = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if fg == 0 {
		goto c
	}
	bb = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cY = 8566134
	if bb == cY {
		goto bK
	}
	if bb == 0 {
		goto bL
	}
	bc = bb
	bd = cY
bM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(bc))))
	fh = int32(*(*uint8)(unsafe.Add(a, uint32(bd))))
	if cZ != fh {
		goto bN
	}
	c0 = 1
	if cZ != 0 {
		bc = bc + c0
		bd = bd + c0
		goto bM
	}
	R = 1
A:
	if R != 0 {
		goto bO
	}
bP:
	fk = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if fk == 0 {
		goto c
	}
	bh = *(*int32)(unsafe.Add(a, uint32(c)+8))
	c4 = 8666560
	if bh == c4 {
		goto bQ
	}
	if bh == 0 {
		goto bR
	}
	bi = bh
	bj = c4
bS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(bi))))
	fl = int32(*(*uint8)(unsafe.Add(a, uint32(bj))))
	if c5 != fl {
		goto bT
	}
	c6 = 1
	if c5 != 0 {
		bi = bi + c6
		bj = bj + c6
		goto bS
	}
	T = 1
B:
	if T == 0 {
		goto S
	}
	fm = *(*int32)(unsafe.Add(a, uint32(c)+36))
	bk = *(*int32)(unsafe.Add(a, uint32(fm)+8))
	c7 = 8775412
	if bk == c7 {
		goto bU
	}
	if bk == 0 {
		goto bV
	}
	bl = bk
	bm = c7
bW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(bl))))
	fn = int32(*(*uint8)(unsafe.Add(a, uint32(bm))))
	if c8 != fn {
		goto bX
	}
	c9 = 1
	if c8 != 0 {
		bl = bl + c9
		bm = bm + c9
		goto bW
	}
	U = 1
C:
	if U == 0 {
		goto S
	}
	m.StepsLeft = b - 1
	fo = Fn5888(m, l0, l1, c, 1)
	a = m.M
	b = m.StepsLeft
	fp = m.ExcPending
	if fp != 0 {
		goto a
	}
c:
	ds = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if ds != 0 {
		c = ds
		goto bd
	}
	goto bc
be:
	G = 1
	goto u
bf:
	G = 0
	goto u
bh:
	G = 0
	goto u
bi:
	eY = *(*int32)(unsafe.Add(a, uint32(c)+36))
	aK = *(*int32)(unsafe.Add(a, uint32(eY)+8))
	cx = 8775412
	if aK == cx {
		goto bY
	}
	if aK == 0 {
		goto bZ
	}
	aL = aK
	aM = cx
b0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(aL))))
	eZ = int32(*(*uint8)(unsafe.Add(a, uint32(aM))))
	if cy != eZ {
		goto b1
	}
	cz = 1
	if cy != 0 {
		aL = aL + cz
		aM = aM + cz
		goto b0
	}
	H = 1
D:
	if H != 0 {
		goto i
	}
	goto bj
bY:
	H = 1
	goto D
bZ:
	H = 0
	goto D
b1:
	H = 0
	goto D
bk:
	I = 1
	goto v
bl:
	I = 0
	goto v
bn:
	I = 0
	goto v
bo:
	e2 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	aQ = *(*int32)(unsafe.Add(a, uint32(e2)+8))
	cD = 8775412
	if aQ == cD {
		goto b2
	}
	if aQ == 0 {
		goto b3
	}
	aR = aQ
	aS = cD
b4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(aR))))
	e3 = int32(*(*uint8)(unsafe.Add(a, uint32(aS))))
	if cE != e3 {
		goto b5
	}
	cF = 1
	if cE != 0 {
		aR = aR + cF
		aS = aS + cF
		goto b4
	}
	J = 1
E:
	if J != 0 {
		goto i
	}
	goto bp
b2:
	J = 1
	goto E
b3:
	J = 0
	goto E
b5:
	J = 0
	goto E
bq:
	K = 1
	goto w
br:
	K = 0
	goto w
bt:
	K = 0
	goto w
bu:
	e6 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	aW = *(*int32)(unsafe.Add(a, uint32(e6)+8))
	cJ = 8775412
	if aW == cJ {
		goto b6
	}
	if aW == 0 {
		goto b7
	}
	aX = aW
	aY = cJ
b8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(aX))))
	e7 = int32(*(*uint8)(unsafe.Add(a, uint32(aY))))
	if cK != e7 {
		goto b9
	}
	cL = 1
	if cK != 0 {
		aX = aX + cL
		aY = aY + cL
		goto b8
	}
	L = 1
F:
	if L != 0 {
		goto i
	}
	goto bv
b6:
	L = 1
	goto F
b7:
	L = 0
	goto F
b9:
	L = 0
	goto F
bw:
	N = 1
	goto x
bx:
	N = 0
	goto x
bz:
	N = 0
	goto x
bA:
	fa = *(*int32)(unsafe.Add(a, uint32(c)+36))
	a2 = *(*int32)(unsafe.Add(a, uint32(fa)+8))
	cP = 8775412
	if a2 == cP {
		goto ca
	}
	if a2 == 0 {
		goto cb
	}
	a3 = a2
	a4 = cP
cc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(a3))))
	fb = int32(*(*uint8)(unsafe.Add(a, uint32(a4))))
	if cQ != fb {
		goto cd
	}
	cR = 1
	if cQ != 0 {
		a3 = a3 + cR
		a4 = a4 + cR
		goto cc
	}
	O = 1
G:
	if O != 0 {
		goto i
	}
	goto bB
ca:
	O = 1
	goto G
cb:
	O = 0
	goto G
cd:
	O = 0
	goto G
bC:
	P = 1
	goto y
bD:
	P = 0
	goto y
bF:
	P = 0
	goto y
bG:
	Q = 1
	goto z
bH:
	Q = 0
	goto z
bJ:
	Q = 0
	goto z
bK:
	R = 1
	goto A
bL:
	R = 0
	goto A
bN:
	R = 0
	goto A
bO:
	fi = *(*int32)(unsafe.Add(a, uint32(c)+36))
	be = *(*int32)(unsafe.Add(a, uint32(fi)+8))
	c1 = 8775412
	if be == c1 {
		goto ce
	}
	if be == 0 {
		goto cf
	}
	bf = be
	bg = c1
cg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(bf))))
	fj = int32(*(*uint8)(unsafe.Add(a, uint32(bg))))
	if c2 != fj {
		goto ch
	}
	c3 = 1
	if c2 != 0 {
		bf = bf + c3
		bg = bg + c3
		goto cg
	}
	S = 1
H:
	if S != 0 {
		goto c
	}
	goto bP
ce:
	S = 1
	goto H
cf:
	S = 0
	goto H
ch:
	S = 0
	goto H
S:
	fq = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if fq == 0 {
		goto c
	}
	bn = *(*int32)(unsafe.Add(a, uint32(c)+8))
	da = 8665759
	if bn == da {
		goto ci
	}
	if bn == 0 {
		goto cj
	}
	bo = bn
	bp = da
ck:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	db = int32(*(*uint8)(unsafe.Add(a, uint32(bo))))
	fr = int32(*(*uint8)(unsafe.Add(a, uint32(bp))))
	if db != fr {
		goto cl
	}
	dc = 1
	if db != 0 {
		bo = bo + dc
		bp = bp + dc
		goto ck
	}
	V = 1
I:
	if V == 0 {
		goto T
	}
	fs = *(*int32)(unsafe.Add(a, uint32(c)+36))
	bq = *(*int32)(unsafe.Add(a, uint32(fs)+8))
	dd = 8775412
	if bq == dd {
		goto cm
	}
	if bq == 0 {
		goto cn
	}
	br = bq
	bs = dd
co:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	de = int32(*(*uint8)(unsafe.Add(a, uint32(br))))
	ft = int32(*(*uint8)(unsafe.Add(a, uint32(bs))))
	if de != ft {
		goto cp
	}
	df = 1
	if de != 0 {
		br = br + df
		bs = bs + df
		goto co
	}
	W = 1
J:
	if W == 0 {
		goto T
	}
	m.StepsLeft = b - 1
	fu = Fn5887(m, l0, l1, c, 1)
	a = m.M
	b = m.StepsLeft
	fv = m.ExcPending
	if fv != 0 {
		goto a
	}
	goto c
bQ:
	T = 1
	goto B
bR:
	T = 0
	goto B
bT:
	T = 0
	goto B
bU:
	U = 1
	goto C
bV:
	U = 0
	goto C
bX:
	U = 0
	goto C
T:
	fw = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if fw == 0 {
		goto c
	}
	bt = *(*int32)(unsafe.Add(a, uint32(c)+8))
	dg = 8544112
	if bt == dg {
		goto cq
	}
	if bt == 0 {
		goto cr
	}
	bu = bt
	bv = dg
cs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(bu))))
	fx = int32(*(*uint8)(unsafe.Add(a, uint32(bv))))
	if dh != fx {
		goto ct
	}
	di = 1
	if dh != 0 {
		bu = bu + di
		bv = bv + di
		goto cs
	}
	X = 1
K:
	if X == 0 {
		goto U
	}
	fy = *(*int32)(unsafe.Add(a, uint32(c)+36))
	bw = *(*int32)(unsafe.Add(a, uint32(fy)+8))
	dj = 8775412
	if bw == dj {
		goto cu
	}
	if bw == 0 {
		goto cv
	}
	bx = bw
	by = dj
cw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(bx))))
	fz = int32(*(*uint8)(unsafe.Add(a, uint32(by))))
	if dk != fz {
		goto cx
	}
	dl = 1
	if dk != 0 {
		bx = bx + dl
		by = by + dl
		goto cw
	}
	Y = 1
L:
	if Y == 0 {
		goto U
	}
	m.StepsLeft = b - 1
	Fn5896(m, l0, l1, c)
	a = m.M
	b = m.StepsLeft
	fA = m.ExcPending
	if fA != 0 {
		goto a
	}
	goto c
ci:
	V = 1
	goto I
cj:
	V = 0
	goto I
cl:
	V = 0
	goto I
cm:
	W = 1
	goto J
cn:
	W = 0
	goto J
cp:
	W = 0
	goto J
U:
	fB = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if fB == 0 {
		goto c
	}
	bz = *(*int32)(unsafe.Add(a, uint32(c)+8))
	dm = 8544155
	if bz == dm {
		goto cy
	}
	if bz == 0 {
		goto cz
	}
	bA = bz
	bB = dm
cA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(bA))))
	fC = int32(*(*uint8)(unsafe.Add(a, uint32(bB))))
	if dn != fC {
		goto cB
	}
	do = 1
	if dn != 0 {
		bA = bA + do
		bB = bB + do
		goto cA
	}
	Z = 1
M:
	if Z == 0 {
		goto c
	}
	fD = *(*int32)(unsafe.Add(a, uint32(c)+36))
	bC = *(*int32)(unsafe.Add(a, uint32(fD)+8))
	dp = 8775412
	if bC == dp {
		goto cC
	}
	if bC == 0 {
		goto cD
	}
	bD = bC
	bE = dp
cE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(bD))))
	fE = int32(*(*uint8)(unsafe.Add(a, uint32(bE))))
	if dq != fE {
		goto cF
	}
	dr = 1
	if dq != 0 {
		bD = bD + dr
		bE = bE + dr
		goto cE
	}
	aa = 1
N:
	if aa == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn5895(m, l0, l1, c)
	a = m.M
	b = m.StepsLeft
	fF = m.ExcPending
	if fF != 0 {
		goto a
	}
	goto c
cq:
	X = 1
	goto K
cr:
	X = 0
	goto K
ct:
	X = 0
	goto K
cu:
	Y = 1
	goto L
cv:
	Y = 0
	goto L
cx:
	Y = 0
	goto L
cy:
	Z = 1
	goto M
cz:
	Z = 0
	goto M
cB:
	Z = 0
	goto M
cC:
	aa = 1
	goto N
cD:
	aa = 0
	goto N
cF:
	aa = 0
	goto N
aq:
	ab = 1
	goto o
ar:
	ab = 0
	goto o
at:
	ab = 0
	goto o
au:
	ac = 1
	goto p
av:
	ac = 0
	goto p
ax:
	ac = 0
	goto p
}
func Fn12768(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, N, O, u, P, Q, R, S, v, T, U, V, w, W, X, Y int32
	var x, Z, aa, ab, y, ac, z, ad, ae, g, h, i, af, ag, A, ah int32
	var ai, j, aj, ak, k, f, l, n, B, al, am, o, an, ao, C, p int32
	var D, E, ap, aq, ar, F, G, as, d, q, r, at, H, s, au, av int32
	var I, e, t, J, aw, ax, ay, K, az, aA, aB, aC, L, aD, aE, aF int32
	var aG, aH, aI int32
	_, _, _, _, _, _ = S, V, Y, ab, ar, aC
	c = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+44)))
	if N&1 != 0 {
		goto l
	}
	switch c - 173 {
	case 0, 8, 15:
		goto d
	case 1, 2, 3, 4, 5, 9, 10, 14:
		goto g
	case 6, 11, 13:
		goto i
	case 7, 12:
		goto m
	case 16:
		goto n
	default:
	}
	switch c - 1 {
	case 0:
		goto o
	case 1, 3, 4:
		goto p
	case 2:
		goto g
	default:
	}
	switch c - 35 {
	case 0, 6:
		goto i
	case 1, 2, 3, 4:
		goto g
	case 5:
		goto q
	default:
	}
	u = c - 115
	if uint32(u) <= 23 {
		goto r
	}
s:
	if base.B2i32(c == 27)|base.B2i32(uint32(c-23) < 2)|base.B2i32(c == 161) != 0 {
		goto d
	}
g:
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	m.StepsLeft = b - 1
	aC = Fn2400(m, aB)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	L = Fn12770(m, l0, 8238)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = L
	if L != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 8238
e:
	m.StepsLeft = b
	return 0
d:
	m.StepsLeft = b - 1
	aH = Fn12771(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto b
	}
	m.StepsLeft = b
	return aH
l:
	if c == 181 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn12794(m, l0, l1, 1)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O == 0 {
		m.StepsLeft = b
		return 1
	}
b:
	m.StepsLeft = b
	return 0
c:
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if aE == 0 {
		goto t
	}
u:
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(aF)+8)) = 0
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(aG)+144)) = 3
	m.StepsLeft = b
	return 1
o:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ad = *(*int32)(unsafe.Add(a, uint32(z)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(z)))
	g = 0
	h = ae
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if g != ad {
		goto w
	}
	A = 0
x:
	if A == 0 {
		goto y
	}
	m.StepsLeft = b - 1
	Fn12794(m, l0, l1, 28)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aj = *(*int32)(unsafe.Add(a, uint32(j)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(j)))
	k = j
	f = aj
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if f != 0 {
		goto z
	}
A:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	an = *(*int32)(unsafe.Add(a, uint32(o)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(o)))
	C = o
	p = an
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if p != 0 {
		goto C
	}
D:
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	m.StepsLeft = b - 1
	ar = Fn2400(m, aq)
	a = m.M
	b = m.StepsLeft
	F = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	G = *(*int32)(unsafe.Add(a, uint32(F)+8))
	as = *(*int32)(unsafe.Add(a, uint32(F)))
	d = G
	q = G<<2 + as - 4
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if d != 0 {
		goto F
	}
a:
	m.StepsLeft = b
	return 0
m:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	m.StepsLeft = b - 1
	ab = Fn2400(m, aa)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	y = Fn12770(m, l0, 8243)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = y
	if y != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 8243
	goto e
n:
	X = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	m.StepsLeft = b - 1
	Y = Fn2400(m, X)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	x = Fn12770(m, l0, 8244)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = x
	if x != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 8244
	goto e
q:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	m.StepsLeft = b - 1
	V = Fn2400(m, U)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	w = Fn12770(m, l0, 8248)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = w
	if w != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 8248
	goto e
i:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	m.StepsLeft = b - 1
	S = Fn2400(m, R)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	v = Fn12770(m, l0, 8242)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = v
	if v != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 8242
	goto e
r:
	if int32(1)<<(uint(u)%32)&8389121 != 0 {
		goto d
	}
	goto s
p:
	m.StepsLeft = b - 1
	P = Fn12779(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	m.StepsLeft = b
	return P
w:
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	af = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if af == 181 {
		goto G
	}
H:
	g = g + 1
	h = h + 4
	goto v
G:
	ag = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if ag == 2 {
		A = i
		goto x
	}
	goto H
y:
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(ah)+144)) = 3
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 0
	m.StepsLeft = b
	return 1
z:
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = f - 1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	n = *(*int32)(unsafe.Add(a, uint32(l)+8))
	B = *(*int32)(unsafe.Add(a, uint32(ak+n<<2)))
	al = *(*int32)(unsafe.Add(a, uint32(B)+4))
	if al != 181 {
		k = l
		f = n
		goto j
	}
	am = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if am != 2 {
		k = l
		f = n
		goto j
	}
	goto A
C:
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = p - 1
	D = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	E = *(*int32)(unsafe.Add(a, uint32(D)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(ao+E<<2)))
	if ap != 13702812 {
		C = D
		p = E
		goto B
	}
	goto D
k:
	d = d - 1
	q = q - 4
	goto E
F:
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	at = base.B2i32(d != 1)
	if at == 0 {
		goto I
	}
	av = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if av != 2 {
		goto k
	}
	I = r
J:
	e = *(*int32)(unsafe.Add(a, uint32(I)+4))
	switch e - 178 {
	case 0:
		goto K
	case 1, 6, 8:
		goto L
	case 2, 7:
		goto M
	case 3:
		goto N
	case 4, 5, 9, 10:
		goto f
	case 11:
		goto O
	default:
	}
	switch e - 31 {
	case 0:
		goto P
	case 1, 2, 3:
		goto f
	case 4:
		goto Q
	default:
	}
	switch e - 97 {
	case 0:
		goto R
	case 1, 2, 3:
		goto f
	case 4:
		goto S
	default:
	}
	if e == 41 {
		goto T
	}
	if e != 89 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 8240
	goto a
I:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if H != 0 {
		goto U
	}
	s = r
V:
	au = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if au == 2 {
		I = s
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 8238
	goto a
U:
	s = H
	goto V
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 8238
	goto a
f:
	if d != 1 {
		goto k
	}
	goto h
S:
	az = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(az)+128))
	if aA == 0 {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 8249
	goto a
P:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 8238
	goto a
R:
	if d == 1 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 8241
	goto a
N:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	J = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if J != 0 {
		goto X
	}
	K = 0
Y:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = K
	goto a
K:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 8242
	goto a
T:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 8248
	goto a
Q:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 8247
	goto a
L:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 8244
	goto a
O:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 8243
	goto a
M:
	if d == 1 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 8245
	goto a
X:
	aw = *(*int32)(unsafe.Add(a, uint32(t)))
	ax = *(*int32)(unsafe.Add(a, uint32(t)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(aw+ax*(J-1))))
	K = ay
	goto Y
W:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 8260
	goto a
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 16
	goto u
}
func Fn12771(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ay, e, f, az, aA, aB, aC, aD, aE, aF, G, aG, H, aH, aI, aJ int32
	var aK, aL, aM, I, aN, aO, aP, J, aQ, aR, aS, aT, aU, aV, aW, aX int32
	var aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, K, ba, bb, bc int32
	var g, L, N, O, bd, be, k, bf, bg, bh, P, Q, p, bi, bj, bk int32
	var R, bl, bm, bn, bo, bp, S, T, bq, br, bs, l, h, bt, bu, bv int32
	var c, d, bw, bx, U, by, bz, bA, bB, V, W, bC, bD, X, bE, bF int32
	var bG, bH, bI, r, bJ, bK, Y, bL, bM, bN, bO, bP, Z, bQ, bR, bS int32
	var bT, bU, bV, bW, bX, bY, aa, ab, bZ, s, t, u, b0, b1, ac, b2 int32
	var ad, ae, b3, af, i, ag, ah, ai, aj, b4, b5, b6, ak, al, b7, b8 int32
	var v, b9, ca, cb, w, cc, cd, x, q, y, z, am, ce, cf, A, cg int32
	var ch, an, B, ao, ap, ci, aq, ar, as, at, cj, j, C, D, ck, au int32
	var E, cl, cm, av, n, F, aw, cn, co, cp, ax, cq, cr, o int32
	_, _, _, _, _, _, _, _ = aB, aG, a2, bz, bM, bR, bY, b6
	ay = m.G0
	e = ay - 48
	m.G0 = e
	f = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+44)))
	if az&1 != 0 {
		goto x
	}
	switch f - 2 {
	case 0:
		goto y
	case 1:
		goto e
	case 2:
		goto z
	case 3:
		goto A
	default:
	}
	if uint32(f) <= 27 {
		goto B
	}
C:
	switch f - 97 {
	case 0:
		goto D
	case 1, 2, 3:
		goto e
	case 4:
		goto E
	default:
	}
	switch f - 138 {
	case 0:
		goto n
	case 1:
		goto F
	default:
	}
	if f == 115 {
		goto o
	}
	if f == 124 {
		goto G
	}
	if f == 161 {
		goto H
	}
	if f == 173 {
		goto n
	}
	if f == 181 {
		goto I
	}
	if f != 188 {
		goto e
	}
	m.StepsLeft = b - 1
	J = Fn12753(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	if J != 0 {
		goto J
	}
K:
	if J != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 2
d:
	bU = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if bU == 0 {
		goto L
	}
M:
	bV = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(bV)+8)) = 0
	bW = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(bW)+144)) = 3
	o = 1
f:
	m.G0 = e + 48
	m.StepsLeft = b
	return o
c:
	o = 1
	goto f
N:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	bZ = *(*int32)(unsafe.Add(a, uint32(aa)))
	s = 1 - ab
	t = bZ + ab<<2 - 4
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if s == 1 {
		goto P
	}
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	b0 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if 181 == b0 {
		goto Q
	}
R:
	s = s + 1
	t = t - 4
	goto O
e:
	bX = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	bY = Fn2374(m, bX)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 8249
	o = 0
	goto f
x:
	if uint32(f-31) < 2 {
		goto e
	}
	switch f - 97 {
	case 0:
		goto S
	case 1, 2, 3:
		goto T
	case 4:
		goto e
	default:
	}
	if f == 181 {
		goto N
	}
T:
	m.StepsLeft = b - 1
	Fn12794(m, l0, l1, 13)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto c
S:
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	aB = Fn2374(m, aA)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 8249
	goto c
a:
	m.StepsLeft = b
	return 0
D:
	m.StepsLeft = b - 1
	Fn12794(m, l0, l1, 12)
	a = m.M
	b = m.StepsLeft
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	goto c
I:
	m.StepsLeft = b - 1
	r = Fn12753(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	if r == 0 {
		goto U
	}
	bK = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	m.StepsLeft = b - 1
	Y = Fn2373(m, bK, 13702812)
	a = m.M
	b = m.StepsLeft
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = Y
	if Y != 0 {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 8252
	bO = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+41)) = uint8(bO)
	bP = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	m.StepsLeft = b - 1
	Z = Fn2399(m, bP)
	a = m.M
	b = m.StepsLeft
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	if Z != 0 {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 2
	m.StepsLeft = b - 1
	bR = Fn12600(m, r)
	a = m.M
	b = m.StepsLeft
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	goto d
H:
	bc = m.G0
	g = bc - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	L = 0
	N = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	O = *(*int32)(unsafe.Add(a, uint32(N)+8))
	if O == L {
		k = L
		goto X
	}
	bd = *(*int32)(unsafe.Add(a, uint32(N)))
	be = *(*int32)(unsafe.Add(a, uint32(bd+O<<2-4)))
	k = be
X:
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	if bf != 1 {
		l = k
		goto g
	}
	bg = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if bg != 2 {
		h = k
		goto l
	}
	bh = *(*int32)(unsafe.Add(a, uint32(k)+4))
	P = bh - 178
	if base.B2i32(11 < uint32(P))|base.B2i32(int32(1)<<(uint(P)%32)&2371 == 0) != 0 {
		h = k
		goto l
	}
	m.StepsLeft = b - 1
	Q = Fn12743(m, l0, 181, g+12)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	p = Fn12743(m, l0, 178, g+8)
	a = m.M
	b = m.StepsLeft
	if Q != 0 {
		goto Y
	}
	if p != 0 {
		goto p
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bl = *(*int32)(unsafe.Add(a, uint32(R)+8))
	if bl == 0 {
		goto q
	}
	bm = *(*int32)(unsafe.Add(a, uint32(R)))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	l = bn
g:
	if l != 0 {
		h = l
		goto l
	}
	c = 0
h:
	m.G0 = g + 16
	if c == 0 {
		goto Z
	}
	m.StepsLeft = b - 1
	d = Fn12798(m, l0, l1, 2)
	a = m.M
	b = m.StepsLeft
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	if d == 0 {
		goto aa
	}
	bx = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	U = Fn2373(m, bx, d)
	a = m.M
	b = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = U
	if U != 0 {
		goto ab
	}
	bB = *(*int32)(unsafe.Add(a, uint32(e)))
	if bB == 1 {
		goto ac
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if X != 0 {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = d
ae:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = c
	bE = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = bE
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = d
af:
	bF = *(*int32)(unsafe.Add(a, uint32(l0)))
	bG = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	*(*int32)(unsafe.Add(a, uint32(bF)+60)) = bG
	bH = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = 8237
	bI = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = bI
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 8251
	goto c
n:
	m.StepsLeft = b - 1
	ba = Fn12806(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	if ba != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 2
	goto d
F:
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(a4)+122)))
	if a5 == 1 {
		goto ag
	}
	m.StepsLeft = b - 1
	a8 = Fn12753(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 8250
	K = a8
ah:
	if K != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 2
	goto d
r:
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	a2 = Fn2374(m, a1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn12772(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	goto c
G:
	m.StepsLeft = b - 1
	aZ = Fn12753(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	if aZ != 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 2
	goto d
o:
	m.StepsLeft = b - 1
	aX = Fn12753(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	if aX != 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 2
	goto d
y:
	G = 48
	base.MemoryFill(m, e, int32(0), G)
	base.MemoryCopy(m, e, l1, G)
	m.StepsLeft = b - 1
	aG = Fn12627(m, l1)
	a = m.M
	b = m.StepsLeft
	H = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if H == aH {
		goto s
	}
	aI = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if aI == H {
		goto ai
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = aK
s:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 0
	aL = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aM = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if aL != aM {
		goto aj
	}
ak:
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if aO == aP {
		goto c
	}
	goto e
B:
	if int32(1)<<(uint(f)%32)&159383552 == 0 {
		goto C
	}
	goto o
A:
	m.StepsLeft = b - 1
	Fn12794(m, l0, l1, 10)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto c
z:
	m.StepsLeft = b - 1
	aD = Fn12805(m, l0, l1, 0)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if aD != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 2
	goto d
ai:
	base.MemoryFill(m, e, int32(0), int32(48))
	goto s
aj:
	m.StepsLeft = b - 1
	I = Fn12803(m, l0, e)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = I
	if I != 0 {
		goto d
	}
	goto ak
E:
	m.StepsLeft = b - 1
	aV = Fn12779(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	o = aV
	goto f
J:
	aR = *(*int32)(unsafe.Add(a, uint32(l0)))
	aS = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	*(*int32)(unsafe.Add(a, uint32(aR)+60)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = 8235
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = aU
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 8251
	goto K
ag:
	m.StepsLeft = b - 1
	a6 = Fn12806(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	K = a6
	goto ah
l:
	bt = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if bt != 181 {
		c = h
		goto h
	}
	bu = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if bu != 2 {
		c = h
		goto h
	}
	bv = *(*int32)(unsafe.Add(a, uint32(h)+92))
	c = bv
	goto h
q:
	l = 0
	goto g
p:
	bo = *(*int32)(unsafe.Add(a, uint32(p)+28))
	if bo != 0 {
		goto al
	}
	bp = *(*int32)(unsafe.Add(a, uint32(g)+8))
	S = bp - 1
	T = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bq = *(*int32)(unsafe.Add(a, uint32(T)+8))
	if uint32(bq) <= uint32(S) {
		goto q
	}
	br = *(*int32)(unsafe.Add(a, uint32(T)))
	bs = *(*int32)(unsafe.Add(a, uint32(br+S<<2)))
	l = bs
	goto g
Y:
	if p != 0 {
		goto am
	}
an:
	bk = *(*int32)(unsafe.Add(a, uint32(Q)+92))
	c = bk
	goto h
am:
	bi = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bj = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if uint32(bi) <= uint32(bj) {
		goto p
	}
	goto an
al:
	*(*int32)(unsafe.Add(a, uint32(e))) = 1
	l = p
	goto g
Z:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 1
	goto d
aa:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 2
	goto d
ab:
	m.StepsLeft = b - 1
	bz = Fn12579(m, d)
	a = m.M
	b = m.StepsLeft
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	goto d
ac:
	V = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if V != 0 {
		goto ao
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if W == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(W)+32)) = d
t:
	bC = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = bC
	bD = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = bD
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = d
	goto af
ao:
	*(*int32)(unsafe.Add(a, uint32(V)+20)) = d
	goto t
ad:
	*(*int32)(unsafe.Add(a, uint32(X)+20)) = d
	goto ae
U:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 2
	goto d
V:
	m.StepsLeft = b - 1
	bM = Fn12600(m, r)
	a = m.M
	b = m.StepsLeft
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	goto d
W:
	*(*int32)(unsafe.Add(a, uint32(Z))) = 8252
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 0
	goto c
L:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 16
	goto M
ap:
	if ac == 0 {
		goto aq
	}
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	if ae == 0 {
		goto i
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = *(*int32)(unsafe.Add(a, uint32(b3+ae<<2-4)))
	i = *(*int32)(unsafe.Add(a, uint32(af)+4))
	ag = i - 142
	if int32(1)<<(uint(ag)%32)&61451 != 0 {
		goto as
	}
	ah = 0
at:
	if ah != 0 {
		goto j
	}
	ai = i - 179
	if int32(1)<<(uint(ai)%32)&1251 != 0 {
		goto au
	}
	aj = 0
av:
	if aj != 0 {
		goto j
	}
	switch i - 41 {
	case 0, 3:
		goto j
	case 1, 2:
		goto i
	default:
	}
	if base.B2i32(i == 35)|base.B2i32(i == 113) != 0 {
		goto j
	}
	if i != 53 {
		goto i
	}
j:
	if i == 0 {
		goto aw
	}
ax:
	b5 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	b6 = Fn2374(m, b5)
	a = m.M
	b = m.StepsLeft
	goto ar
u:
	goto ap
ay:
	ac = u
	goto u
P:
	ac = 0
	goto u
Q:
	b1 = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if b1 == 2 {
		goto ay
	}
	goto R
aq:
	m.StepsLeft = b - 1
	Fn12794(m, l0, l1, 14)
	a = m.M
	b = m.StepsLeft
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	goto c
az:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	al = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	if al != 0 {
		goto aA
	}
	v = 0
aB:
	b9 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if b9 == 181 {
		goto aC
	}
aD:
	m.StepsLeft = b - 1
	Fn12794(m, l0, l1, 15)
	a = m.M
	b = m.StepsLeft
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
aE:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	cc = *(*int32)(unsafe.Add(a, uint32(w)+8))
	cd = *(*int32)(unsafe.Add(a, uint32(w)))
	x = w
	q = cc
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if q != 0 {
		goto aF
	}
aG:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	cg = *(*int32)(unsafe.Add(a, uint32(A)+8))
	ch = *(*int32)(unsafe.Add(a, uint32(A)))
	an = A
	B = cg
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if B != 0 {
		goto aI
	}
aJ:
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	if ar == 0 {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(aq)+8)) = ar - 1
aK:
	as = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	at = *(*int32)(unsafe.Add(a, uint32(as)+8))
	cj = *(*int32)(unsafe.Add(a, uint32(as)))
	j = at
	C = at<<2 + cj - 4
aL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if j != 0 {
		goto aM
	}
b:
	o = 1
	goto f
i:
	goto az
as:
	ah = base.B2i32(uint32(ag) <= 15)
	goto at
au:
	aj = base.B2i32(uint32(ai) <= 10)
	goto av
aw:
	b4 = *(*int32)(unsafe.Add(a, uint32(af)+12))
	if b4 == 0 {
		goto i
	}
	goto ax
aA:
	b7 = *(*int32)(unsafe.Add(a, uint32(ak)))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7+al<<2-4)))
	v = b8
	goto aB
aC:
	ca = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if ca == 2 {
		goto aE
	}
	goto aD
aF:
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = q - 1
	y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	z = *(*int32)(unsafe.Add(a, uint32(y)+8))
	am = *(*int32)(unsafe.Add(a, uint32(cd+z<<2)))
	ce = *(*int32)(unsafe.Add(a, uint32(am)+4))
	if ce != 181 {
		x = y
		q = z
		goto v
	}
	cf = *(*int32)(unsafe.Add(a, uint32(am)+12))
	if cf != 2 {
		x = y
		q = z
		goto v
	}
	goto aG
aI:
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = B - 1
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	ci = *(*int32)(unsafe.Add(a, uint32(ch+ap<<2)))
	if ci != 13702812 {
		an = ao
		B = ap
		goto aH
	}
	goto aJ
w:
	j = j - 1
	C = C - 4
	goto aL
aM:
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	ck = base.B2i32(j != 1)
	if ck == 0 {
		goto aN
	}
	cm = *(*int32)(unsafe.Add(a, uint32(D)+12))
	if cm != 2 {
		goto w
	}
	av = D
aO:
	n = *(*int32)(unsafe.Add(a, uint32(av)+4))
	switch n - 178 {
	case 0:
		goto aP
	case 1, 6, 8:
		goto aQ
	case 2, 7:
		goto aR
	case 3:
		goto aS
	case 4, 5, 9, 10:
		goto k
	case 11:
		goto aT
	default:
	}
	switch n - 31 {
	case 0:
		goto aU
	case 1, 2, 3:
		goto k
	case 4:
		goto aV
	default:
	}
	switch n - 97 {
	case 0:
		goto aW
	case 1, 2, 3:
		goto k
	case 4:
		goto aX
	default:
	}
	if n == 41 {
		goto aY
	}
	if n != 89 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 8240
	goto b
aN:
	au = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if au != 0 {
		goto aZ
	}
	E = D
a0:
	cl = *(*int32)(unsafe.Add(a, uint32(E)+12))
	if cl == 2 {
		av = E
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 8238
	goto b
aZ:
	E = au
	goto a0
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 8238
	goto b
k:
	if j != 1 {
		goto w
	}
	goto m
aX:
	cq = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cr = *(*int32)(unsafe.Add(a, uint32(cq)+128))
	if cr == 0 {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 8249
	goto b
aU:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 8238
	goto b
aW:
	if j == 1 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 8241
	goto b
aS:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	aw = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if aw != 0 {
		goto a2
	}
	ax = 0
a3:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = ax
	goto b
aP:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 8242
	goto b
aY:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 8248
	goto b
aV:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 8247
	goto b
aQ:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 8244
	goto b
aT:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 8243
	goto b
aR:
	if j == 1 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 8245
	goto b
a2:
	cn = *(*int32)(unsafe.Add(a, uint32(F)))
	co = *(*int32)(unsafe.Add(a, uint32(F)+12))
	cp = *(*int32)(unsafe.Add(a, uint32(cn+co*(aw-1))))
	ax = cp
	goto a3
a1:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 8260
	goto b
}
func Fn12779(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, mN, d, h, d5, aH, d6, d7, d8, mO, aI, d9, ea, eb, aJ, ec int32
	var ed, ee, mP, aK, mQ, ef, eg, eh, Y, aL, mR, mS, v, ei, ej, ek int32
	var el, em, en, mT, eo, ep, mU, aM, eq, er, es, aN, et, eu, ev, mV int32
	var aO, mW, ew, ex, ey, Z, aP, mX, mY, w, ez, eA, eB, eC, eD, eE int32
	var mZ, eF, eG, m0, aQ, aR, aS, m1, m2, eH, eI, eJ, eK, eL, m3, aT int32
	var eM, eN, aa, m4, m5, m6, ab, eO, eP, eQ, m7, eR, x, eS, eT, m8 int32
	var eU, eV, m9, na, nb, eW, aU, eX, aV, eY, eZ, e0, aW, nc, e1, e2 int32
	var e3, nd, e4, e5, ne, aX, e6, e7, e8, aY, e9, fa, fb, nf, aZ, fc int32
	var fd, fe, ng, ff, y, fg, fh, nh, fi, fj, ni, nj, a0, nk, nl, nm int32
	var a1, nn, no, a2, ac, a3, a4, fk, np, nq, fl, fm, nr, a5, fn, fo int32
	var fp, a6, fq, fr, fs, ns, a7, nt, nu, nv, nw, ft, fu, nx, a8, fv int32
	var fw, fx, a9, fy, fz, fA, ny, ba, fB, fC, nz, fD, z, fE, fF, nA int32
	var fG, fH, nB, nC, bb, nD, nE, nF, bc, nG, nH, bd, ad, be, bf, fI int32
	var nI, nJ, fJ, fK, nK, bg, fL, fM, fN, bh, fO, fP, fQ, nL, bi, nM int32
	var fR, fS, nN, fT, A, fU, fV, nO, fW, fX, fY, nP, nQ, bj, nR, nS int32
	var nT, nU, fZ, bk, nV, nW, bl, ae, bm, bn, f0, nX, nY, f1, f2, nZ int32
	var bo, f3, f4, f5, bp, bq, n0, br, n1, f6, bs, bt, f7, f8, n2, f9 int32
	var B, ga, gb, n3, gc, gd, n4, n5, bu, n6, n7, n8, n9, bv, oa, ob int32
	var bw, af, bx, by, ge, oc, od, gf, gg, oe, bz, gh, gi, gj, bA, gk int32
	var gl, gm, of, bB, gn, gp, gq, og, gr, C, gs, gt, oh, gu, gv, oi int32
	var oj, bC, gw, ok, ol, om, on, gx, bD, oo, op, bE, ag, bF, bG, gy int32
	var oq, or, bH, os, ot, gz, bI, gA, gB, ou, gC, gD, ov, ah, bJ, ai int32
	var ow, ox, aj, gE, gF, gG, n, oy, bK, gH, gI, oz, D, bL, oA, gJ int32
	var gK, bM, gL, ak, oB, bN, i, oC, oD, oE, E, gM, al, oF, oG, j int32
	var gN, oH, oI, am, gO, an, gP, oJ, oK, e, ao, ap, oL, gQ, o, aq int32
	var oM, bO, oN, oO, ar, r, oP, bP, oQ, oR, gR, bQ, F, gS, oS, oT int32
	var k, G, gT, oU, f, oV, as, oW, oX, l, p, s, gU, oY, gV, oZ int32
	var gW, at, gX, bR, gY, gZ, bS, H, g0, g1, g2, g3, bT, o0, g, au int32
	var o1, bU, o2, g4, av, o3, o4, o5, g5, aw, o6, o7, o8, o9, pa, pb int32
	var pc, pd, pe, pf, bV, pg, ph, pi, pj, pk, pl, pm, pn, po, pp, g6 int32
	var pq, g7, g8, pr, ps, bW, bX, bY, pt, pu, g9, ha, pv, pw, px, bZ int32
	var py, hb, pz, pA, I, hc, pB, pC, ax, pD, hd, he, pE, b0, b1, b2 int32
	var pF, pG, hf, pH, pI, hg, pJ, pK, J, hh, pL, pM, b3, pN, pO, pP int32
	var hi, pQ, pR, pS, hj, b4, pT, pU, hk, b5, b6, b7, pV, pW, pX, pY int32
	var pZ, p0, p1, hl, hm, hn, ay, b8, p2, p3, K, ho, hp, hq, hr, hs int32
	var ht, p4, p5, hu, hv, p6, b9, hw, hx, hy, ca, hz, hA, hB, p7, cb int32
	var p8, p9, qa, hC, hD, qb, cc, hE, hF, hG, cd, hH, hI, hJ, qc, ce int32
	var qd, hK, qe, qf, qg, qh, qi, qj, qk, ql, qm, hL, hM, qn, cf, hN int32
	var hO, hP, cg, hQ, hR, hS, qo, ch, qp, qq, qr, qs, qt, hT, hU, qu int32
	var ci, cj, ck, qv, qw, cl, qx, hV, qy, hW, hX, qz, cm, hY, hZ, h0 int32
	var cn, h1, h2, h3, qA, co, qB, h4, qC, h5, h6, qD, h7, qE, cp, cq int32
	var t, cr, cs, h8, h9, qF, ia, L, ib, ic, qG, id, ie, qH, qI, ct int32
	var qJ, qK, qL, cu, qM, qN, cv, az, cw, cx, ig, qO, qP, qQ, ih, cy int32
	var qR, qS, qT, ii, ij, qU, cz, ik, il, im, cA, in, io, ip, qV, cB int32
	var qW, qX, qY, qZ, iq, q0, q1, q2, ir, is, q3, it, q4, q5, q6, iu int32
	var iv, q7, iw, q8, q9, ra, ix, iy, rb, cC, iz, iA, iB, cD, iC, iD int32
	var iE, rc, cE, iF, iG, rd, iH, N, iI, iJ, re, rf, rg, rh, iK, iL int32
	var ri, cF, iM, iN, iO, cG, iP, iQ, iR, rj, cH, iS, iT, iU, rk, iV int32
	var O, iW, iX, rl, iY, iZ, rm, rn, cI, ro, rp, rq, rr, rs, i0, i1 int32
	var rt, cJ, i2, i3, i4, cK, i5, i6, i7, ru, cL, i8, i9, ja, rv, jb int32
	var P, jc, jd, rw, je, jf, rx, cM, jg, jh, ji, cN, jj, ry, jk, rz int32
	var cO, rA, jl, jm, rB, rC, cP, rD, rE, rF, rG, jn, rH, rI, rJ, jo int32
	var jp, rK, cQ, jq, jr, js, cR, jt, ju, jv, rL, cS, jw, jx, rM, jy int32
	var Q, jz, jA, rN, jB, jC, rO, cT, jD, jE, jF, cU, jG, jH, jI, rP int32
	var cV, rQ, jJ, jK, rR, rS, cW, rT, rU, rV, rW, jL, rX, rY, rZ, cX int32
	var r0, r1, r2, jM, jN, r3, cY, jO, jP, jQ, cZ, jR, jS, jT, r4, aA int32
	var r5, c0, r6, r7, jU, c1, jV, jW, r8, jX, r9, sa, sb, sc, sd, se int32
	var sf, sg, jY, sh, si, sj, sk, sl, sm, jZ, sn, so, sp, sq, sr, j0 int32
	var j1, ss, c2, j2, j3, j4, c3, j5, j6, j7, st, c4, su, j8, sv, sw int32
	var sx, sy, sz, sA, sB, sC, sD, sE, sF, j9, ka, sG, c5, kb, kc, kd int32
	var c6, ke, kf, kg, sH, c7, sI, kh, ki, sJ, c8, kj, kk, kl, c9, km int32
	var kn, ko, sK, da, kp, kq, kr, sL, ks, R, kt, ku, sM, kv, kw, sN int32
	var db, kx, ky, kz, dc, kA, sO, kB, sP, dd, sQ, sR, sS, sT, sU, sV int32
	var sW, sX, sY, sZ, s0, s1, de, s2, s3, s4, kC, kD, s5, df, kE, kF int32
	var kG, dg, kH, kI, kJ, s6, aB, s7, dh, s8, s9, kK, di, kL, kM, ta int32
	var kN, tb, kO, tc, td, te, tf, kP, tg, dj, th, ti, dk, dl, dm, kQ int32
	var kR, kS, tj, tk, kT, tl, tm, tn, to, tp, tq, tr, ts, tt, tu, kU int32
	var tv, tw, kV, kW, tx, dn, kX, kY, kZ, do, k0, k1, k2, ty, dp, tz int32
	var tA, tB, tC, k3, tD, tE, tF, tG, k4, tH, tI, k5, tJ, k6, k7, tK int32
	var dq, k8, k9, la, dr, lb, lc, ld, tL, ds, tM, tN, tO, le, tP, lf int32
	var tQ, tR, lg, tS, lh, tT, tU, li, lj, tV, dt, du, lk, aC, tW, tX int32
	var S, tY, tZ, t0, ll, dv, lm, dw, ln, lo, lp, dx, t1, lq, lr, ls int32
	var t2, lt, dy, lu, dz, lv, lw, lx, dA, t3, ly, lz, lA, t4, lB, t5 int32
	var lC, t6, t7, lD, lE, t8, dB, lF, lG, lH, dC, lI, lJ, lK, t9, dD int32
	var ua, lL, lM, lN, ub, lO, T, lP, lQ, uc, dE, ud, ue, dF, aD, dG int32
	var dH, lR, uf, ug, lS, uh, ui, uj, uk, lT, lU, ul, dI, lV, lW, lX int32
	var dJ, lY, lZ, l2, um, dK, un, uo, up, uq, l3, ur, l4, us, dL, dM int32
	var u, aE, U, l5, l6, ut, l7, V, l8, l9, uu, ma, mb, uv, uw, dN int32
	var ux, uy, mc, md, uz, me, W, mf, mg, uA, mh, mi, uB, uC, dO, uD int32
	var uE, uF, uG, mj, dP, uH, uI, uJ, dQ, uK, uL, dR, aF, dS, dT, mk int32
	var uM, uN, ml, mm, uO, dU, mn, mo, mp, dV, mq, mr, ms, uP, dW, uQ int32
	var uR, uS, uT, uU, mt, mu, uV, dX, mv, mw, mx, dY, my, mz, mA, uW int32
	var dZ, mB, uX, mC, mD, mE, uY, mF, X, mG, mH, uZ, mI, mJ, u0, u1 int32
	var d0, mK, u2, u3, u4, u5, mL, d1, u6, u7, d2, aG, d3, d4, mM, u8 int32
	var u9, va, vb, vc, vd, ve, vf, c int32
	_, _, _, _, _, _, _, _, _ = pk, qk, q9, rG, rW, sU, s0, te, tp
	q = 0
	mN = m.G0
	d = mN - 48
	m.G0 = d
	h = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	d5 = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if d5&1 != 0 {
		goto bb
	}
	switch h - 1 {
	case 0:
		goto bc
	case 1:
		goto bd
	default:
	case 3:
		goto be
	case 4:
		goto bf
	case 5:
		goto bg
	case 8, 18, 19, 29, 35, 46, 48, 49, 50, 51, 80, 81, 82, 84, 97, 98, 116, 122, 133, 140, 144, 161, 162, 174, 192:
		goto bh
	case 16, 120, 139:
		goto bi
	case 17, 31, 54, 104, 109, 195:
		goto S
	case 21, 27, 38, 53, 83, 101, 158, 166, 170, 171, 190, 191:
		goto bj
	case 22, 23, 26, 114, 123, 137, 160, 172, 180, 187:
		goto T
	case 30:
		goto bk
	case 32:
		goto bl
	case 34, 39, 40, 87, 96, 178, 179, 183, 184, 185, 188:
		goto bm
	case 43, 52:
		goto bn
	case 86:
		goto bo
	case 88:
		goto bp
	case 90, 91, 92, 93, 94, 95:
		goto bq
	case 99:
		goto br
	case 100:
		goto bs
	case 102:
		goto bt
	case 103:
		goto bu
	case 105:
		goto bv
	case 112:
		goto bw
	case 115, 149:
		goto bx
	case 121:
		goto by
	case 135:
		goto bz
	case 136:
		goto bA
	case 138:
		goto bB
	case 141:
		goto bC
	case 142:
		goto bD
	case 145, 167, 189:
		goto bE
	case 148:
		goto bF
	case 153, 156:
		goto bG
	case 154, 155:
		goto bH
	case 163:
		goto bI
	case 176:
		goto bJ
	case 177:
		goto bK
	case 181:
		goto bL
	case 196:
		goto bM
	}
bN:
	m.StepsLeft = b - 1
	jY = Fn12747(m, l0)
	a = m.M
	b = m.StepsLeft
	sh = m.ExcPending
	if sh != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = jY
	if jY == 0 {
		goto bO
	}
bP:
	sk = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if sk == 0 {
		goto bQ
	}
bR:
	sl = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(sl)+8)) = 0
	sm = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(sm)+144)) = 3
	jZ = 1
bS:
	c = jZ
d:
	m.G0 = d + 48
	m.StepsLeft = b
	return c
c:
	c = 1
	goto d
b:
	vd = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if vd == 0 {
		goto bT
	}
bU:
	ve = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(ve)+8)) = 0
	vf = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(vf)+144)) = 3
	c = 1
	goto d
q:
	m.StepsLeft = b - 1
	Fn12780(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	vc = m.ExcPending
	if vc != 0 {
		goto a
	}
	goto c
j:
	m.StepsLeft = b - 1
	Fn12814(m, l0, l1, l0+60)
	a = m.M
	b = m.StepsLeft
	va = m.ExcPending
	if va != 0 {
		goto a
	}
	vb = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if vb != 0 {
		goto b
	}
	goto c
bV:
	mC = 0
bW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mD = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	mE = *(*int32)(unsafe.Add(a, uint32(mD)+8))
	if mE == 0 {
		goto r
	}
	uY = *(*int32)(unsafe.Add(a, uint32(mD)))
	mF = *(*int32)(unsafe.Add(a, uint32(uY+mE<<2-4)))
	X = *(*int32)(unsafe.Add(a, uint32(mF)+4))
	mG = X - 142
	if int32(1)<<(uint(mG)%32)&61451 != 0 {
		goto bX
	}
	mH = 0
bY:
	if base.B2i32(mH|(base.B2i32(X == 44)|base.B2i32(X == 113)) == 0)&base.B2i32(X != 53) != 0 {
		goto r
	}
	if mC == X {
		goto bZ
	}
b0:
	m.StepsLeft = b - 1
	Fn12755(m, l0)
	a = m.M
	b = m.StepsLeft
	goto bW
e:
	mB = 1
	m.StepsLeft = b - 1
	Fn12794(m, l0, l1, mB)
	a = m.M
	b = m.StepsLeft
	uX = m.ExcPending
	if uX != 0 {
		goto a
	}
	c = mB
	goto d
k:
	mt = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	mu = *(*int32)(unsafe.Add(a, uint32(mt)+8))
	uV = *(*int32)(unsafe.Add(a, uint32(mt)))
	dX = uV + mu<<2 - 4
	mv = mu + 1
b1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mw = 0
	mx = mv - 1
	if mx == mw {
		dZ = mw
		goto U
	}
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	my = *(*int32)(unsafe.Add(a, uint32(dY)+12))
	mz = *(*int32)(unsafe.Add(a, uint32(dY)+4))
	if base.B2i32(h == mz)&base.B2i32(my == 2) != 0 {
		dZ = dY
		goto U
	}
	mA = 0
	m.StepsLeft = b - 1
	uW = Fn12776(m, mz, my, 8)
	a = m.M
	b = m.StepsLeft
	if uW == mA {
		dX = dX - 4
		mv = mx
		goto b1
	}
	dZ = mA
U:
	if dZ != 0 {
		goto bV
	}
	goto e
V:
	switch h - 191 {
	case 0, 1:
		goto j
	case 2:
		goto k
	default:
		goto q
	}
T:
	m.StepsLeft = b - 1
	uT = Fn12771(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	uU = m.ExcPending
	if uU != 0 {
		goto a
	}
	c = uT
	goto d
bn:
	l3 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ur = *(*int32)(unsafe.Add(a, uint32(l3)))
	l4 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	us = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+41)) = uint8(us)
	dL = ur + l4<<2 - 4
	dM = l4
b2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dM == 0 {
		goto h
	}
	u = *(*int32)(unsafe.Add(a, uint32(dL)))
	aE = *(*int32)(unsafe.Add(a, uint32(u)+12))
	U = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if U != 53 {
		goto b3
	}
	if aE != 2 {
		goto W
	}
b4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mc = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	md = *(*int32)(unsafe.Add(a, uint32(mc)+8))
	if md == 0 {
		goto s
	}
	uz = *(*int32)(unsafe.Add(a, uint32(mc)))
	me = *(*int32)(unsafe.Add(a, uint32(uz+md<<2-4)))
	W = *(*int32)(unsafe.Add(a, uint32(me)+4))
	mf = W - 142
	if int32(1)<<(uint(mf)%32)&61451 != 0 {
		goto b5
	}
	mg = 0
b6:
	if base.B2i32(mg|(base.B2i32(W == 44)|base.B2i32(W == 113)) == 0)&base.B2i32(W != 53) != 0 {
		goto s
	}
	if 53 == W {
		goto b7
	}
b8:
	m.StepsLeft = b - 1
	Fn12755(m, l0)
	a = m.M
	b = m.StepsLeft
	goto b4
bF:
	lT = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	lU = *(*int32)(unsafe.Add(a, uint32(lT)+8))
	ul = *(*int32)(unsafe.Add(a, uint32(lT)))
	dI = ul + lU<<2 - 4
	lV = lU + 1
b9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lW = 0
	lX = lV - 1
	if lX == lW {
		dK = lW
		goto X
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	lY = *(*int32)(unsafe.Add(a, uint32(dJ)+12))
	lZ = *(*int32)(unsafe.Add(a, uint32(dJ)+4))
	if base.B2i32(145 == lZ)&base.B2i32(lY == 2) != 0 {
		dK = dJ
		goto X
	}
	l2 = 0
	m.StepsLeft = b - 1
	um = Fn12776(m, lZ, lY, 32)
	a = m.M
	b = m.StepsLeft
	if um == l2 {
		dI = dI - 4
		lV = lX
		goto b9
	}
	dK = l2
X:
	if dK != 0 {
		goto ca
	}
cb:
	m.StepsLeft = b - 1
	uo = Fn12753(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	up = m.ExcPending
	if up != 0 {
		goto a
	}
	if uo == 0 {
		goto cc
	}
	uq = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(uq))) = 8234
	goto c
bl:
	lD = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	lE = *(*int32)(unsafe.Add(a, uint32(lD)+8))
	t8 = *(*int32)(unsafe.Add(a, uint32(lD)))
	dB = t8 + lE<<2 - 4
	lF = lE + 1
cd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lG = 0
	lH = lF - 1
	if lH == lG {
		dD = lG
		goto Y
	}
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	lI = *(*int32)(unsafe.Add(a, uint32(dC)+12))
	lJ = *(*int32)(unsafe.Add(a, uint32(dC)+4))
	if base.B2i32(33 == lJ)&base.B2i32(lI == 2) != 0 {
		dD = dC
		goto Y
	}
	lK = 0
	m.StepsLeft = b - 1
	t9 = Fn12776(m, lJ, lI, 8)
	a = m.M
	b = m.StepsLeft
	if t9 == lK {
		dB = dB - 4
		lF = lH
		goto cd
	}
	dD = lK
Y:
	if dD != 0 {
		goto ce
	}
cf:
	m.StepsLeft = b - 1
	lS = Fn12747(m, l0)
	a = m.M
	b = m.StepsLeft
	uh = m.ExcPending
	if uh != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = lS
	if lS != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	ui = Fn12753(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	uj = m.ExcPending
	if uj != 0 {
		goto a
	}
	if ui == 0 {
		goto cg
	}
	uk = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+41)) = uint8(uk)
	goto c
bg:
	li = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	lj = *(*int32)(unsafe.Add(a, uint32(li)+8))
	tV = *(*int32)(unsafe.Add(a, uint32(li)))
	dt = 1 - lj
	du = tV + lj<<2 - 4
ch:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lk = 0
	if dt == 1 {
		S = lk
		goto t
	}
	aC = *(*int32)(unsafe.Add(a, uint32(du)))
	if aC == 13702812 {
		S = lk
		goto t
	}
	tW = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	if tW == 6 {
		goto ci
	}
cj:
	dt = dt + 1
	du = du - 4
	goto ch
bj:
	m.StepsLeft = b - 1
	lg = Fn12747(m, l0)
	a = m.M
	b = m.StepsLeft
	tS = m.ExcPending
	if tS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = lg
	if lg != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	lh = Fn12753(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	tT = m.ExcPending
	if tT != 0 {
		goto a
	}
	if lh == 0 {
		goto ck
	}
	m.StepsLeft = b - 1
	Fn12748(m, l0, lh)
	a = m.M
	b = m.StepsLeft
	tU = m.ExcPending
	if tU != 0 {
		goto a
	}
	goto c
bz:
	m.StepsLeft = b - 1
	k5 = Fn12747(m, l0)
	a = m.M
	b = m.StepsLeft
	tJ = m.ExcPending
	if tJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = k5
	if k5 != 0 {
		goto b
	}
	k6 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	k7 = *(*int32)(unsafe.Add(a, uint32(k6)+8))
	tK = *(*int32)(unsafe.Add(a, uint32(k6)))
	dq = tK + k7<<2 - 4
	k8 = k7 + 1
cl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k9 = 0
	la = k8 - 1
	if la == k9 {
		ds = k9
		goto Z
	}
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	lb = *(*int32)(unsafe.Add(a, uint32(dr)+12))
	lc = *(*int32)(unsafe.Add(a, uint32(dr)+4))
	if base.B2i32(136 == lc)&base.B2i32(lb == 2) != 0 {
		ds = dr
		goto Z
	}
	ld = 0
	m.StepsLeft = b - 1
	tL = Fn12776(m, lc, lb, 8)
	a = m.M
	b = m.StepsLeft
	if tL == ld {
		dq = dq - 4
		k8 = la
		goto cl
	}
	ds = ld
Z:
	if ds != 0 {
		goto cm
	}
cn:
	m.StepsLeft = b - 1
	lf = Fn12753(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	tQ = m.ExcPending
	if tQ != 0 {
		goto a
	}
	if lf == 0 {
		goto co
	}
	m.StepsLeft = b - 1
	Fn12748(m, l0, lf)
	a = m.M
	b = m.StepsLeft
	tR = m.ExcPending
	if tR != 0 {
		goto a
	}
	goto c
bi:
	m.StepsLeft = b - 1
	k3 = Fn12747(m, l0)
	a = m.M
	b = m.StepsLeft
	tD = m.ExcPending
	if tD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = k3
	if k3 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	tE = Fn12753(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	tF = m.ExcPending
	if tF != 0 {
		goto a
	}
	if tE == 0 {
		goto cp
	}
	tG = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	m.StepsLeft = b - 1
	k4 = Fn2373(m, tG, 13702812)
	a = m.M
	b = m.StepsLeft
	tH = m.ExcPending
	if tH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = k4
	if k4 != 0 {
		goto b
	}
	tI = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+41)) = uint8(tI)
	goto c
bK:
	tv = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	tw = *(*int32)(unsafe.Add(a, uint32(tv)+52))
	if tw == 1 {
		goto aa
	}
	kV = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	kW = *(*int32)(unsafe.Add(a, uint32(kV)+8))
	tx = *(*int32)(unsafe.Add(a, uint32(kV)))
	dn = tx + kW<<2 - 4
	kX = kW + 1
cq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kY = 0
	kZ = kX - 1
	if kZ == kY {
		dp = kY
		goto ab
	}
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	k0 = *(*int32)(unsafe.Add(a, uint32(do)+12))
	k1 = *(*int32)(unsafe.Add(a, uint32(do)+4))
	if base.B2i32(145 == k1)&base.B2i32(k0 == 2) != 0 {
		dp = do
		goto ab
	}
	k2 = 0
	m.StepsLeft = b - 1
	ty = Fn12776(m, k1, k0, 32)
	a = m.M
	b = m.StepsLeft
	if ty == k2 {
		dn = dn - 4
		kX = kZ
		goto cq
	}
	dp = k2
ab:
	if dp == 0 {
		goto aa
	}
	m.StepsLeft = b - 1
	Fn12813(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	tz = m.ExcPending
	if tz != 0 {
		goto a
	}
aa:
	m.StepsLeft = b - 1
	tA = Fn12753(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	tB = m.ExcPending
	if tB != 0 {
		goto a
	}
	if tA == 0 {
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 8242
	tC = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+41)) = uint8(tC)
	goto c
S:
	m.StepsLeft = b - 1
	kT = Fn12747(m, l0)
	a = m.M
	b = m.StepsLeft
	tl = m.ExcPending
	if tl != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = kT
	if kT != 0 {
		goto ac
	}
	m.StepsLeft = b - 1
	tm = Fn12753(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	tn = m.ExcPending
	if tn != 0 {
		goto a
	}
	if tm == 0 {
		goto cs
	}
	to = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	tp = Fn2374(m, to)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn12772(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	tq = m.ExcPending
	if tq != 0 {
		goto a
	}
	tr = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+41)) = uint8(tr)
	kU = 1
ct:
	c = kU
	goto d
cu:
	*(*int64)(unsafe.Add(a, uint32(l1)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = d5 & -2
	goto S
bb:
	switch h - 81 {
	case 0, 1, 2, 4, 17, 18, 35, 36, 42, 53, 60, 69:
		goto k
	case 3, 21, 55:
		goto j
	case 5, 7, 8, 9, 16, 19, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 33, 34, 37, 38, 39, 41, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 54, 56, 57, 58, 61, 63, 65, 66, 67, 68:
		goto q
	case 6:
		goto cv
	case 10, 11, 12, 13, 14, 15:
		goto cw
	case 20:
		goto cx
	case 32:
		goto cy
	case 40, 59:
		goto ad
	case 62:
		goto cz
	case 64:
		goto cA
	default:
	}
	switch h - 6 {
	case 0, 16, 22, 33, 48:
		goto j
	case 1, 2, 4, 5, 6, 7, 8, 9, 10, 12, 15, 17, 18, 19, 20, 21, 23, 28, 29, 31, 32, 34, 35, 36, 37, 39, 40, 42:
		goto q
	case 3, 13, 14, 24, 27, 30, 41, 43, 44, 45, 46:
		goto k
	case 11:
		goto ad
	case 25:
		goto cB
	case 26:
		goto cu
	case 38, 47:
		goto cC
	default:
	}
	aH = h - 159
	if 22 < uint32(aH) {
		goto V
	}
	d6 = int32(1) << (uint(aH) % 32)
	if d6&12545 != 0 {
		goto j
	}
	if d6&65592 != 0 {
		goto k
	}
	if aH != 22 {
		goto V
	}
	goto T
cz:
	gC = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	gD = *(*int32)(unsafe.Add(a, uint32(gC)+8))
	ov = *(*int32)(unsafe.Add(a, uint32(gC)))
	ah = 1 - gD
	bJ = ov + gD<<2 - 4
cD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ah == 1 {
		goto cE
	}
	ai = *(*int32)(unsafe.Add(a, uint32(bJ)))
	ow = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	if 143 == ow {
		goto cF
	}
cG:
	ah = ah + 1
	bJ = bJ - 4
	goto cD
ad:
	gf = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	gg = *(*int32)(unsafe.Add(a, uint32(gf)+8))
	oe = *(*int32)(unsafe.Add(a, uint32(gf)))
	bz = oe + gg<<2 - 4
	gh = gg + 1
cH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gi = 0
	gj = gh - 1
	if gj == gi {
		bB = gi
		goto ae
	}
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	gk = *(*int32)(unsafe.Add(a, uint32(bA)+12))
	gl = *(*int32)(unsafe.Add(a, uint32(bA)+4))
	if base.B2i32(h == gl)&base.B2i32(gk == 2) != 0 {
		bB = bA
		goto ae
	}
	gm = 0
	m.StepsLeft = b - 1
	of = Fn12776(m, gl, gk, 8)
	a = m.M
	b = m.StepsLeft
	if of == gm {
		bz = bz - 4
		gh = gj
		goto cH
	}
	bB = gm
ae:
	if bB == 0 {
		goto e
	}
	gn = 0
cI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gp = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	gq = *(*int32)(unsafe.Add(a, uint32(gp)+8))
	if gq == 0 {
		goto u
	}
	og = *(*int32)(unsafe.Add(a, uint32(gp)))
	gr = *(*int32)(unsafe.Add(a, uint32(og+gq<<2-4)))
	C = *(*int32)(unsafe.Add(a, uint32(gr)+4))
	gs = C - 142
	if int32(1)<<(uint(gs)%32)&61451 != 0 {
		goto cJ
	}
	gt = 0
cK:
	if base.B2i32(gt|(base.B2i32(C == 44)|base.B2i32(C == 113)) == 0)&base.B2i32(C != 53) != 0 {
		goto u
	}
	if gn == C {
		goto cL
	}
cM:
	m.StepsLeft = b - 1
	Fn12755(m, l0)
	a = m.M
	b = m.StepsLeft
	goto cI
cw:
	f1 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)+8))
	nZ = *(*int32)(unsafe.Add(a, uint32(f1)))
	bo = nZ + f2<<2 - 4
	f3 = q
	f4 = f2 + 1
cN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f5 = f4 - 1
	if f5 == 0 {
		bs = f3
		goto af
	}
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)+4))
	if uint32(bq-91) <= 5 {
		goto cO
	}
cP:
	br = 0
	if base.B2i32(197 < uint32(bq))|0 == br {
		goto cQ
	}
	f6 = 0
cR:
	if base.B2i32(f6 != 0) == 0 {
		bo = bo - 4
		f3 = br
		f4 = f5
		goto cN
	}
	bs = br
af:
	if bs == 0 {
		goto e
	}
	bt = 0
cS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)+8))
	if f8 == 0 {
		goto v
	}
	n2 = *(*int32)(unsafe.Add(a, uint32(f7)))
	f9 = *(*int32)(unsafe.Add(a, uint32(n2+f8<<2-4)))
	B = *(*int32)(unsafe.Add(a, uint32(f9)+4))
	ga = B - 142
	if int32(1)<<(uint(ga)%32)&61451 != 0 {
		goto cT
	}
	gb = 0
cU:
	if base.B2i32(gb|(base.B2i32(B == 44)|base.B2i32(B == 113)) == 0)&base.B2i32(B != 53) != 0 {
		goto v
	}
	if bt == B {
		goto cV
	}
cW:
	m.StepsLeft = b - 1
	Fn12755(m, l0)
	a = m.M
	b = m.StepsLeft
	goto cS
cC:
	fJ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)+8))
	nK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	bg = nK + fK<<2 - 4
	fL = fK + 1
cX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fM = 0
	fN = fL - 1
	if fN == fM {
		bi = fM
		goto ag
	}
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	fO = *(*int32)(unsafe.Add(a, uint32(bh)+12))
	fP = *(*int32)(unsafe.Add(a, uint32(bh)+4))
	if base.B2i32(h == fP)&base.B2i32(fO == 2) != 0 {
		bi = bh
		goto ag
	}
	fQ = 0
	m.StepsLeft = b - 1
	nL = Fn12776(m, fP, fO, 8)
	a = m.M
	b = m.StepsLeft
	if nL == fQ {
		bg = bg - 4
		fL = fN
		goto cX
	}
	bi = fQ
ag:
	if bi == 0 {
		goto e
	}
	nM = *(*int32)(unsafe.Add(a, uint32(l1)+40))
cY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fR = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	fS = *(*int32)(unsafe.Add(a, uint32(fR)+8))
	if fS == 0 {
		goto w
	}
	nN = *(*int32)(unsafe.Add(a, uint32(fR)))
	fT = *(*int32)(unsafe.Add(a, uint32(nN+fS<<2-4)))
	A = *(*int32)(unsafe.Add(a, uint32(fT)+4))
	fU = A - 142
	if int32(1)<<(uint(fU)%32)&61451 != 0 {
		goto cZ
	}
	fV = 0
c0:
	if base.B2i32(fV|(base.B2i32(A == 44)|base.B2i32(A == 113)) == 0)&base.B2i32(A != 53) != 0 {
		goto w
	}
	if nM == A {
		goto c1
	}
c2:
	m.StepsLeft = b - 1
	Fn12755(m, l0)
	a = m.M
	b = m.StepsLeft
	goto cY
cy:
	ft = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	fu = *(*int32)(unsafe.Add(a, uint32(ft)+8))
	nx = *(*int32)(unsafe.Add(a, uint32(ft)))
	a8 = nx + fu<<2 - 4
	fv = fu + 1
c3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fw = 0
	fx = fv - 1
	if fx == fw {
		ba = fw
		goto ah
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	fy = *(*int32)(unsafe.Add(a, uint32(a9)+12))
	fz = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	if base.B2i32(113 == fz)&base.B2i32(fy == 2) != 0 {
		ba = a9
		goto ah
	}
	fA = 0
	m.StepsLeft = b - 1
	ny = Fn12776(m, fz, fy, 16)
	a = m.M
	b = m.StepsLeft
	if ny == fA {
		a8 = a8 - 4
		fv = fx
		goto c3
	}
	ba = fA
ah:
	if ba == 0 {
		goto e
	}
c4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fB = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	fC = *(*int32)(unsafe.Add(a, uint32(fB)+8))
	if fC == 0 {
		goto x
	}
	nz = *(*int32)(unsafe.Add(a, uint32(fB)))
	fD = *(*int32)(unsafe.Add(a, uint32(nz+fC<<2-4)))
	z = *(*int32)(unsafe.Add(a, uint32(fD)+4))
	fE = z - 142
	if int32(1)<<(uint(fE)%32)&61451 != 0 {
		goto c5
	}
	fF = 0
c6:
	if base.B2i32(fF|(base.B2i32(z == 44)|base.B2i32(z == 113)) == 0)&base.B2i32(z != 53) != 0 {
		goto x
	}
	if 113 == z {
		goto c7
	}
c8:
	m.StepsLeft = b - 1
	Fn12755(m, l0)
	a = m.M
	b = m.StepsLeft
	goto c4
cA:
	fl = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	fm = *(*int32)(unsafe.Add(a, uint32(fl)+8))
	nr = *(*int32)(unsafe.Add(a, uint32(fl)))
	a5 = nr + fm<<2 - 4
	fn = fm + 1
c9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fo = 0
	fp = fn - 1
	if fp == fo {
		a7 = fo
		goto ai
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	fq = *(*int32)(unsafe.Add(a, uint32(a6)+12))
	fr = *(*int32)(unsafe.Add(a, uint32(a6)+4))
	if base.B2i32(145 == fr)&base.B2i32(fq == 2) != 0 {
		a7 = a6
		goto ai
	}
	fs = 0
	m.StepsLeft = b - 1
	ns = Fn12776(m, fr, fq, 32)
	a = m.M
	b = m.StepsLeft
	if ns == fs {
		a5 = a5 - 4
		fn = fp
		goto c9
	}
	a7 = fs
ai:
	if a7 != 0 {
		goto aj
	}
	base.MemoryFill(m, d, int32(0), int32(48))
	m.StepsLeft = b - 1
	Fn12794(m, l0, l1, 1)
	a = m.M
	b = m.StepsLeft
	nt = m.ExcPending
	if nt != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = 145
	m.StepsLeft = b - 1
	nu = Fn12753(m, l0, d)
	a = m.M
	b = m.StepsLeft
	nv = m.ExcPending
	if nv != 0 {
		goto a
	}
	if nu != 0 {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 2
	goto b
cv:
	eF = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	eG = *(*int32)(unsafe.Add(a, uint32(eF)+8))
	m0 = *(*int32)(unsafe.Add(a, uint32(eF)))
	aQ = 1 - eG
	aR = m0 + eG<<2 - 4
da:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aQ == 1 {
		goto db
	}
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	m1 = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	if 181 == m1 {
		goto dc
	}
dd:
	aQ = aQ + 1
	aR = aR - 4
	goto da
cx:
	eo = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ep = *(*int32)(unsafe.Add(a, uint32(eo)+8))
	mU = *(*int32)(unsafe.Add(a, uint32(eo)))
	aM = mU + ep<<2 - 4
	eq = ep + 1
de:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	er = 0
	es = eq - 1
	if es == er {
		aO = er
		goto ak
	}
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	et = *(*int32)(unsafe.Add(a, uint32(aN)+12))
	eu = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	if base.B2i32(31 == eu)&base.B2i32(et == 2) != 0 {
		aO = aN
		goto ak
	}
	ev = 0
	m.StepsLeft = b - 1
	mV = Fn12776(m, eu, et, 8)
	a = m.M
	b = m.StepsLeft
	if mV == ev {
		aM = aM - 4
		eq = es
		goto de
	}
	aO = ev
ak:
	if aO == 0 {
		goto df
	}
	ew = 0
	ex = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ey = *(*int32)(unsafe.Add(a, uint32(ex)+8))
	Z = ew
	aP = ew
dg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if Z == ey {
		goto l
	}
	mX = *(*int32)(unsafe.Add(a, uint32(ex)))
	mY = *(*int32)(unsafe.Add(a, uint32(mX+aP)))
	w = *(*int32)(unsafe.Add(a, uint32(mY)+4))
	ez = w - 142
	if int32(1)<<(uint(ez)%32)&61451 != 0 {
		goto dh
	}
	eA = 0
di:
	if eA != 0 {
		goto l
	}
	eB = w - 179
	if int32(1)<<(uint(eB)%32)&1251 != 0 {
		goto dj
	}
	eC = 0
dk:
	if eC != 0 {
		goto l
	}
	eD = w - 31
	if int32(1)<<(uint(eD)%32)&4202497 != 0 {
		goto dl
	}
	eE = 0
dm:
	if base.B2i32(w == 101)|base.B2i32(w == 113)|eE != 0 {
		goto l
	}
	Z = Z + 1
	aP = aP + 4
	goto dg
cB:
	d7 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)+8))
	mO = *(*int32)(unsafe.Add(a, uint32(d7)))
	aI = mO + d8<<2 - 4
	d9 = d8 + 1
dn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ea = 0
	eb = d9 - 1
	if eb == ea {
		aK = ea
		goto al
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	ec = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	ed = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	if base.B2i32(31 == ed)&base.B2i32(ec == 2) != 0 {
		aK = aJ
		goto al
	}
	ee = 0
	m.StepsLeft = b - 1
	mP = Fn12776(m, ed, ec, 8)
	a = m.M
	b = m.StepsLeft
	if mP == ee {
		aI = aI - 4
		d9 = eb
		goto dn
	}
	aK = ee
al:
	if aK == 0 {
		goto do
	}
	ef = 0
	eg = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	eh = *(*int32)(unsafe.Add(a, uint32(eg)+8))
	Y = ef
	aL = ef
dp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if Y == eh {
		goto m
	}
	mR = *(*int32)(unsafe.Add(a, uint32(eg)))
	mS = *(*int32)(unsafe.Add(a, uint32(mR+aL)))
	v = *(*int32)(unsafe.Add(a, uint32(mS)+4))
	ei = v - 142
	if int32(1)<<(uint(ei)%32)&61451 != 0 {
		goto dq
	}
	ej = 0
dr:
	if ej != 0 {
		goto m
	}
	ek = v - 179
	if int32(1)<<(uint(ek)%32)&1251 != 0 {
		goto ds
	}
	el = 0
dt:
	if el != 0 {
		goto m
	}
	em = v - 31
	if int32(1)<<(uint(em)%32)&4202497 != 0 {
		goto du
	}
	en = 0
dv:
	if base.B2i32(v == 101)|base.B2i32(v == 113)|en != 0 {
		goto m
	}
	Y = Y + 1
	aL = aL + 4
	goto dp
do:
	m.StepsLeft = b - 1
	Fn12794(m, l0, l1, 24)
	a = m.M
	b = m.StepsLeft
	mQ = m.ExcPending
	if mQ == 0 {
		goto c
	}
a:
	m.StepsLeft = b
	return 0
dw:
	if base.B2i32(uint32(Y) < uint32(eh)) == 0 {
		goto dx
	}
dy:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 8255
	goto c
m:
	goto dw
dq:
	ej = base.B2i32(uint32(ei) <= 15)
	goto dr
ds:
	el = base.B2i32(uint32(ek) <= 10)
	goto dt
du:
	en = base.B2i32(uint32(em) <= 22)
	goto dv
dx:
	m.StepsLeft = b - 1
	Fn12794(m, l0, l1, 21)
	a = m.M
	b = m.StepsLeft
	mT = m.ExcPending
	if mT != 0 {
		goto a
	}
	goto dy
df:
	m.StepsLeft = b - 1
	Fn12794(m, l0, l1, 24)
	a = m.M
	b = m.StepsLeft
	mW = m.ExcPending
	if mW != 0 {
		goto a
	}
	goto c
dz:
	if base.B2i32(uint32(Z) < uint32(ey)) == 0 {
		goto dA
	}
dB:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 8255
	c = q
	goto d
l:
	goto dz
dh:
	eA = base.B2i32(uint32(ez) <= 15)
	goto di
dj:
	eC = base.B2i32(uint32(eB) <= 10)
	goto dk
dl:
	eE = base.B2i32(uint32(eD) <= 22)
	goto dm
dA:
	m.StepsLeft = b - 1
	Fn12794(m, l0, l1, 21)
	a = m.M
	b = m.StepsLeft
	mZ = m.ExcPending
	if mZ != 0 {
		goto a
	}
	goto dB
dC:
	if eH == 0 {
		goto dD
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)+8))
	ne = *(*int32)(unsafe.Add(a, uint32(e4)))
	aX = ne + e5<<2 - 4
	e6 = e5 + 1
dE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e7 = 0
	e8 = e6 - 1
	if e8 == e7 {
		aZ = e7
		goto am
	}
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	e9 = *(*int32)(unsafe.Add(a, uint32(aY)+12))
	fa = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	if base.B2i32(87 == fa)&base.B2i32(e9 == 2) != 0 {
		aZ = aY
		goto am
	}
	fb = 0
	m.StepsLeft = b - 1
	nf = Fn12776(m, fa, e9, 8)
	a = m.M
	b = m.StepsLeft
	if nf == fb {
		aX = aX - 4
		e6 = e8
		goto dE
	}
	aZ = fb
am:
	if aZ == 0 {
		goto e
	}
	fc = 0
dF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fd = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	fe = *(*int32)(unsafe.Add(a, uint32(fd)+8))
	if fe == 0 {
		goto y
	}
	ng = *(*int32)(unsafe.Add(a, uint32(fd)))
	ff = *(*int32)(unsafe.Add(a, uint32(ng+fe<<2-4)))
	y = *(*int32)(unsafe.Add(a, uint32(ff)+4))
	fg = y - 142
	if int32(1)<<(uint(fg)%32)&61451 != 0 {
		goto dG
	}
	fh = 0
dH:
	if base.B2i32(fh|(base.B2i32(y == 44)|base.B2i32(y == 113)) == 0)&base.B2i32(y != 53) != 0 {
		goto y
	}
	if fc == y {
		goto dI
	}
dJ:
	m.StepsLeft = b - 1
	Fn12755(m, l0)
	a = m.M
	b = m.StepsLeft
	goto dF
an:
	goto dC
dK:
	eH = aS
	goto an
db:
	eH = 0
	goto an
dc:
	m2 = *(*int32)(unsafe.Add(a, uint32(aS)+12))
	if m2 == 2 {
		goto dK
	}
	goto dd
dD:
	eI = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	eJ = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = eJ
	if eI == eJ {
		goto e
	}
	eK = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	eL = *(*int32)(unsafe.Add(a, uint32(eK)+8))
	m3 = *(*int32)(unsafe.Add(a, uint32(eK)))
	aT = m3 + eL<<2 - 4
	eM = eL + 1
dL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eN = eM - 1
	if eN != 0 {
		goto dM
	}
dN:
	ab = 0
dO:
	if ab == 0 {
		goto e
	}
	eO = 0
dP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eP = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)+8))
	if eQ == 0 {
		goto z
	}
	m7 = *(*int32)(unsafe.Add(a, uint32(eP)))
	eR = *(*int32)(unsafe.Add(a, uint32(m7+eQ<<2-4)))
	x = *(*int32)(unsafe.Add(a, uint32(eR)+4))
	eS = x - 142
	if int32(1)<<(uint(eS)%32)&61451 != 0 {
		goto dQ
	}
	eT = 0
dR:
	if base.B2i32(eT|(base.B2i32(x == 44)|base.B2i32(x == 113)) == 0)&base.B2i32(x != 53) != 0 {
		goto z
	}
	if eO == x {
		goto dS
	}
dT:
	m.StepsLeft = b - 1
	Fn12755(m, l0)
	a = m.M
	b = m.StepsLeft
	goto dP
dM:
	aa = *(*int32)(unsafe.Add(a, uint32(aT)))
	if eI == aa {
		goto dU
	}
	m4 = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	m5 = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	m.StepsLeft = b - 1
	m6 = Fn12776(m, m4, m5, 8)
	a = m.M
	b = m.StepsLeft
	if m6 == 0 {
		aT = aT - 4
		eM = eN
		goto dL
	}
	goto dN
dU:
	ab = aa
	goto dO
dV:
	eU = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	eV = *(*int32)(unsafe.Add(a, uint32(eU)+8))
	if eV != 0 {
		goto dW
	}
dX:
	m.StepsLeft = b - 1
	Fn12794(m, l0, l1, 22)
	a = m.M
	b = m.StepsLeft
	nb = m.ExcPending
	if nb != 0 {
		goto a
	}
dY:
	eW = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aU = *(*int32)(unsafe.Add(a, uint32(eW)+8))
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	aV = 0
	eY = aU + 1
dZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eZ = eY - 1
	if eZ == 0 {
		goto d0
	}
	e0 = 4
	aW = aV - e0
	nc = *(*int32)(unsafe.Add(a, uint32(aV+(eX+aU<<2)-e0)))
	if nc != ab {
		aV = aW
		eY = eZ
		goto dZ
	}
	e1 = -4 - aW
	if e1 != 0 {
		goto d1
	}
d2:
	e3 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	nd = *(*int32)(unsafe.Add(a, uint32(e3)+8))
	*(*int32)(unsafe.Add(a, uint32(e3)+8)) = nd - 1
d0:
	goto c
z:
	goto dV
dQ:
	eT = base.B2i32(uint32(eS) <= 15)
	goto dR
dS:
	m8 = *(*int32)(unsafe.Add(a, uint32(eR)+12))
	if m8 == eO {
		goto z
	}
	goto dT
dW:
	m9 = *(*int32)(unsafe.Add(a, uint32(eU)))
	na = *(*int32)(unsafe.Add(a, uint32(m9+eV<<2-4)))
	if na == ab {
		goto dY
	}
	goto dX
d1:
	e2 = eX + aU<<2 + aW
	base.MemoryCopy(m, e2, e2+4, e1)
	goto d2
d3:
	fi = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	fj = *(*int32)(unsafe.Add(a, uint32(fi)+8))
	if fj != 0 {
		goto d4
	}
	a0 = q
d5:
	nk = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	if nk == 87 {
		goto d6
	}
d7:
	m.StepsLeft = b - 1
	Fn12794(m, l0, l1, 22)
	a = m.M
	b = m.StepsLeft
	nm = m.ExcPending
	if nm != 0 {
		goto a
	}
d8:
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	nn = *(*int32)(unsafe.Add(a, uint32(a1)+8))
	no = *(*int32)(unsafe.Add(a, uint32(a1)))
	a2 = a1
	ac = nn
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ac != 0 {
		goto d9
	}
ea:
	c = 1
	goto d
y:
	goto d3
dG:
	fh = base.B2i32(uint32(fg) <= 15)
	goto dH
dI:
	nh = *(*int32)(unsafe.Add(a, uint32(ff)+12))
	if nh == fc {
		goto y
	}
	goto dJ
d4:
	ni = *(*int32)(unsafe.Add(a, uint32(fi)))
	nj = *(*int32)(unsafe.Add(a, uint32(ni+fj<<2-4)))
	a0 = nj
	goto d5
d6:
	nl = *(*int32)(unsafe.Add(a, uint32(a0)+12))
	if nl == 2 {
		goto d8
	}
	goto d7
d9:
	*(*int32)(unsafe.Add(a, uint32(a2)+8)) = ac - 1
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+8))
	fk = *(*int32)(unsafe.Add(a, uint32(no+a4<<2)))
	np = *(*int32)(unsafe.Add(a, uint32(fk)+4))
	if np != 87 {
		a2 = a3
		ac = a4
		goto ao
	}
	nq = *(*int32)(unsafe.Add(a, uint32(fk)+12))
	if nq != 2 {
		a2 = a3
		ac = a4
		goto ao
	}
	goto ea
aj:
	m.StepsLeft = b - 1
	Fn12813(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	nw = m.ExcPending
	if nw != 0 {
		goto a
	}
	goto c
eb:
	fG = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	fH = *(*int32)(unsafe.Add(a, uint32(fG)+8))
	if fH != 0 {
		goto ec
	}
	bb = 0
ed:
	nD = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	if nD == 113 {
		goto ee
	}
ef:
	m.StepsLeft = b - 1
	Fn12794(m, l0, l1, 22)
	a = m.M
	b = m.StepsLeft
	nF = m.ExcPending
	if nF != 0 {
		goto a
	}
eg:
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	nG = *(*int32)(unsafe.Add(a, uint32(bc)+8))
	nH = *(*int32)(unsafe.Add(a, uint32(bc)))
	bd = bc
	ad = nG
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ad != 0 {
		goto eh
	}
ei:
	c = 1
	goto d
x:
	goto eb
c5:
	fF = base.B2i32(uint32(fE) <= 15)
	goto c6
c7:
	nA = *(*int32)(unsafe.Add(a, uint32(fD)+12))
	if nA == 2 {
		goto x
	}
	goto c8
ec:
	nB = *(*int32)(unsafe.Add(a, uint32(fG)))
	nC = *(*int32)(unsafe.Add(a, uint32(nB+fH<<2-4)))
	bb = nC
	goto ed
ee:
	nE = *(*int32)(unsafe.Add(a, uint32(bb)+12))
	if nE == 2 {
		goto eg
	}
	goto ef
eh:
	*(*int32)(unsafe.Add(a, uint32(bd)+8)) = ad - 1
	be = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bf = *(*int32)(unsafe.Add(a, uint32(be)+8))
	fI = *(*int32)(unsafe.Add(a, uint32(nH+bf<<2)))
	nI = *(*int32)(unsafe.Add(a, uint32(fI)+4))
	if nI != 113 {
		bd = be
		ad = bf
		goto ap
	}
	nJ = *(*int32)(unsafe.Add(a, uint32(fI)+12))
	if nJ != 2 {
		bd = be
		ad = bf
		goto ap
	}
	goto ei
ej:
	fW = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	fX = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	fY = *(*int32)(unsafe.Add(a, uint32(fX)+8))
	if fY != 0 {
		goto ek
	}
	bj = 0
el:
	nR = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	if fW == nR {
		goto em
	}
en:
	m.StepsLeft = b - 1
	Fn12794(m, l0, l1, 22)
	a = m.M
	b = m.StepsLeft
	nT = m.ExcPending
	if nT != 0 {
		goto a
	}
	nU = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	fZ = nU
eo:
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	nV = *(*int32)(unsafe.Add(a, uint32(bk)+8))
	nW = *(*int32)(unsafe.Add(a, uint32(bk)))
	bl = bk
	ae = nV
aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ae != 0 {
		goto ep
	}
eq:
	c = 1
	goto d
w:
	goto ej
cZ:
	fV = base.B2i32(uint32(fU) <= 15)
	goto c0
c1:
	nO = *(*int32)(unsafe.Add(a, uint32(fT)+12))
	if nO == 2 {
		goto w
	}
	goto c2
ek:
	nP = *(*int32)(unsafe.Add(a, uint32(fX)))
	nQ = *(*int32)(unsafe.Add(a, uint32(nP+fY<<2-4)))
	bj = nQ
	goto el
em:
	nS = *(*int32)(unsafe.Add(a, uint32(bj)+12))
	if nS == 2 {
		fZ = fW
		goto eo
	}
	goto en
ep:
	*(*int32)(unsafe.Add(a, uint32(bl)+8)) = ae - 1
	bm = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)+8))
	f0 = *(*int32)(unsafe.Add(a, uint32(nW+bn<<2)))
	nX = *(*int32)(unsafe.Add(a, uint32(f0)+4))
	if nX != fZ {
		bl = bm
		ae = bn
		goto aq
	}
	nY = *(*int32)(unsafe.Add(a, uint32(f0)+12))
	if nY != 2 {
		bl = bm
		ae = bn
		goto aq
	}
	goto eq
cO:
	n0 = *(*int32)(unsafe.Add(a, uint32(bp)+12))
	if n0 == 2 {
		bs = bp
		goto af
	}
	goto cP
cQ:
	n1 = *(*int32)(unsafe.Add(a, uint32(bq<<5)+uint32(_consts[31])))
	f6 = n1 & 8
	goto cR
er:
	gc = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	gd = *(*int32)(unsafe.Add(a, uint32(gc)+8))
	if gd != 0 {
		goto es
	}
	bu = bt
et:
	n6 = *(*int32)(unsafe.Add(a, uint32(bu)+4))
	n7 = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	if n6 == n7 {
		goto eu
	}
ev:
	m.StepsLeft = b - 1
	Fn12794(m, l0, l1, 22)
	a = m.M
	b = m.StepsLeft
	n9 = m.ExcPending
	if n9 != 0 {
		goto a
	}
ew:
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	oa = *(*int32)(unsafe.Add(a, uint32(bv)+8))
	ob = *(*int32)(unsafe.Add(a, uint32(bv)))
	bw = bv
	af = oa
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if af != 0 {
		goto ex
	}
ey:
	goto c
v:
	goto er
cT:
	gb = base.B2i32(uint32(ga) <= 15)
	goto cU
cV:
	n3 = *(*int32)(unsafe.Add(a, uint32(f9)+12))
	if n3 == bt {
		goto v
	}
	goto cW
es:
	n4 = *(*int32)(unsafe.Add(a, uint32(gc)))
	n5 = *(*int32)(unsafe.Add(a, uint32(n4+gd<<2-4)))
	bu = n5
	goto et
eu:
	n8 = *(*int32)(unsafe.Add(a, uint32(bu)+12))
	if n8 == 2 {
		goto ew
	}
	goto ev
ex:
	*(*int32)(unsafe.Add(a, uint32(bw)+8)) = af - 1
	bx = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	by = *(*int32)(unsafe.Add(a, uint32(bx)+8))
	ge = *(*int32)(unsafe.Add(a, uint32(ob+by<<2)))
	oc = *(*int32)(unsafe.Add(a, uint32(ge)+4))
	if 5 < uint32(oc-91) {
		bw = bx
		af = by
		goto ar
	}
	od = *(*int32)(unsafe.Add(a, uint32(ge)+12))
	if od != 2 {
		bw = bx
		af = by
		goto ar
	}
	goto ey
ez:
	gu = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	gv = *(*int32)(unsafe.Add(a, uint32(gu)+8))
	if gv != 0 {
		goto eA
	}
	bC = q
eB:
	gw = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	ok = *(*int32)(unsafe.Add(a, uint32(bC)+4))
	if gw == ok {
		goto eC
	}
eD:
	m.StepsLeft = b - 1
	Fn12794(m, l0, l1, 22)
	a = m.M
	b = m.StepsLeft
	om = m.ExcPending
	if om != 0 {
		goto a
	}
	on = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	gx = on
eE:
	bD = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	oo = *(*int32)(unsafe.Add(a, uint32(bD)+8))
	op = *(*int32)(unsafe.Add(a, uint32(bD)))
	bE = bD
	ag = oo
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ag != 0 {
		goto eF
	}
eG:
	bH = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	os = *(*int32)(unsafe.Add(a, uint32(bH)+8))
	ot = *(*int32)(unsafe.Add(a, uint32(bH)))
	gz = bH
	bI = os
eH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bI != 0 {
		goto eI
	}
eJ:
	c = 1
	goto d
u:
	goto ez
cJ:
	gt = base.B2i32(uint32(gs) <= 15)
	goto cK
cL:
	oh = *(*int32)(unsafe.Add(a, uint32(gr)+12))
	if oh == gn {
		goto u
	}
	goto cM
eA:
	oi = *(*int32)(unsafe.Add(a, uint32(gu)))
	oj = *(*int32)(unsafe.Add(a, uint32(oi+gv<<2-4)))
	bC = oj
	goto eB
eC:
	ol = *(*int32)(unsafe.Add(a, uint32(bC)+12))
	if ol == 2 {
		gx = gw
		goto eE
	}
	goto eD
eF:
	*(*int32)(unsafe.Add(a, uint32(bE)+8)) = ag - 1
	bF = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)+8))
	gy = *(*int32)(unsafe.Add(a, uint32(op+bG<<2)))
	oq = *(*int32)(unsafe.Add(a, uint32(gy)+4))
	if oq != gx {
		bE = bF
		ag = bG
		goto as
	}
	or = *(*int32)(unsafe.Add(a, uint32(gy)+12))
	if or != 2 {
		bE = bF
		ag = bG
		goto as
	}
	goto eG
eI:
	*(*int32)(unsafe.Add(a, uint32(gz)+8)) = bI - 1
	gA = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	gB = *(*int32)(unsafe.Add(a, uint32(gA)+8))
	ou = *(*int32)(unsafe.Add(a, uint32(ot+gB<<2)))
	if ou != 13702812 {
		gz = gA
		bI = gB
		goto eH
	}
	goto eJ
eK:
	m.StepsLeft = b - 1
	Fn12780(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	oy = m.ExcPending
	if oy != 0 {
		goto a
	}
	bK = 1
	if n == 0 {
		c = bK
		goto d
	}
	gH = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	gI = *(*int32)(unsafe.Add(a, uint32(gH)+8))
	oz = *(*int32)(unsafe.Add(a, uint32(gH)))
	D = 0
	bL = oz
eL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if D != gI {
		goto eM
	}
	gJ = 0
	if d == gJ {
		goto at
	}
	gK = gJ
eN:
	*(*int32)(unsafe.Add(a, uint32(d))) = gK
at:
	if uint32(D) < uint32(gI) {
		c = bK
		goto d
	}
	bM = -1
	gL = n - -64
eO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ak = *(*int32)(unsafe.Add(a, uint32(gL)))
	if ak == 0 {
		goto au
	}
	oB = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	if oB == 28 {
		goto au
	}
	gL = ak + 68
	goto eO
av:
	goto eK
aw:
	n = gG
	goto av
ax:
	*(*int32)(unsafe.Add(a, uint32(d))) = gE
	gG = gF
	goto aw
cE:
	aj = 0
	if d == aj {
		n = aj
		goto av
	}
	gE = aj
	gF = aj
	goto ax
eP:
	if d == 0 {
		gG = ai
		goto aw
	}
	gE = 0 - ah
	gF = ai
	goto ax
cF:
	ox = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	if ox == 2 {
		goto eP
	}
	goto cG
eM:
	oA = *(*int32)(unsafe.Add(a, uint32(bL)))
	if n != oA {
		D = D + 1
		bL = bL + 4
		goto eL
	}
	if d != 0 {
		gK = D
		goto eN
	}
	goto at
n:
	if aw == -1 {
		c = bK
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 1
	goto b
eQ:
	if ak == 0 {
		aw = bM
		goto n
	}
	bN = n
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = *(*int32)(unsafe.Add(a, uint32(bN)+28))
	if i == 0 {
		aw = bM
		goto n
	}
	oC = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if oC != 164 {
		bN = i
		goto ay
	}
	oD = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if oD != 2 {
		bN = i
		goto ay
	}
	oE = m.G0
	E = oE - 16
	m.G0 = E
	gM = i - -64
eR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	al = *(*int32)(unsafe.Add(a, uint32(gM)))
	if al == 0 {
		goto az
	}
	oF = *(*int32)(unsafe.Add(a, uint32(al)+4))
	if oF == 21 {
		goto az
	}
	gM = al + 68
	goto eR
au:
	goto eQ
eS:
	if al == 0 {
		goto eT
	}
	e = 0
eU:
	m.G0 = E + 16
	if e == 0 {
		aw = bM
		goto n
	}
	ao = m.G0
	ap = ao + -64
	m.G0 = ap
	base.MemoryFill(m, ao+-56, int32(0), int32(56))
	*(*int32)(unsafe.Add(a, uint32(ap)+52)) = 11
	oL = *(*int32)(unsafe.Add(a, uint32(n)+16))
	*(*int32)(unsafe.Add(a, uint32(ap)+24)) = oL
	gQ = n + 32
eV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = *(*int32)(unsafe.Add(a, uint32(gQ)))
	if o != 0 {
		goto eW
	}
	f = ao + -56
	oV = *(*int32)(unsafe.Add(a, uint32(e)+32))
	as = oV
eX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if as != 0 {
		goto eY
	}
	l = 3
	if e == 0 {
		g = l
		goto f
	}
	p = *(*int32)(unsafe.Add(a, uint32(e)+44))
	switch p - 9 {
	case 0, 2:
		goto eZ
	case 1:
		g = l
		goto f
	default:
	}
	if p != 1 {
		g = l
		goto f
	}
eZ:
	s = e
e0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gU = 0
	if base.B2i32(s == gU)|base.B2i32(s == f) == gU {
		goto e1
	}
	gW = 0
	if base.B2i32(int32(1)<<(uint(p)%32)&3594 == gW)|(base.B2i32(f == gW)|base.B2i32(11 < uint32(p)))|s != 0 {
		g = l
		goto f
	}
	at = *(*int32)(unsafe.Add(a, uint32(f)+44))
	if at != 10 {
		goto e2
	}
	if p != 9 {
		g = l
		goto f
	}
	gX = e + 32
e3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bR = *(*int32)(unsafe.Add(a, uint32(gX)))
	if bR == 0 {
		goto g
	}
	gY = *(*int32)(unsafe.Add(a, uint32(bR)+44))
	if gY == 10 {
		g = l
		goto f
	}
	if gY != 1 {
		gX = bR + 20
		goto e3
	}
	g = l
f:
	au = g
aA:
	if au == -1 {
		goto e4
	}
e5:
	g5 = au
e6:
	m.G0 = ap - -64
	aw = g5
	goto n
az:
	goto eS
eT:
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = 0
	oG = *(*int32)(unsafe.Add(a, uint32(i)+32))
	j = oG
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if j == 0 {
		goto A
	}
	gN = 0
	oH = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if oH != 165 {
		am = gN
		goto aC
	}
	oI = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if oI != 2 {
		am = gN
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(E+12))) = j
	am = 1
aC:
	if am == 1 {
		goto A
	}
	if am != 2 {
		goto e7
	}
e8:
	an = j
e9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if i == an {
		goto A
	}
	gP = *(*int32)(unsafe.Add(a, uint32(an)+20))
	if gP != 0 {
		j = gP
		goto aB
	}
	oJ = *(*int32)(unsafe.Add(a, uint32(an)+28))
	an = oJ
	goto e9
fa:
	oK = *(*int32)(unsafe.Add(a, uint32(E)+12))
	e = oK
	goto eU
A:
	goto fa
e7:
	gO = *(*int32)(unsafe.Add(a, uint32(j)+32))
	if gO != 0 {
		j = gO
		goto aB
	}
	goto e8
eW:
	aq = *(*int32)(unsafe.Add(a, uint32(o)+16))
	oM = *(*int32)(unsafe.Add(a, uint32(aq)+72))
	m.StepsLeft = b - 1
	bO = m.T0[oM].(func(*base.Module, int32, int32) int32)(m, aq, o)
	a = m.M
	b = m.StepsLeft
	oN = m.ExcPending
	if oN != 0 {
		goto a
	}
	if bO == 0 {
		goto aD
	}
	oO = *(*int32)(unsafe.Add(a, uint32(o)+32))
	ar = bO
	r = oO
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if r == 0 {
		goto aD
	}
	oP = *(*int32)(unsafe.Add(a, uint32(aq)+72))
	m.StepsLeft = b - 1
	bP = m.T0[oP].(func(*base.Module, int32, int32) int32)(m, aq, r)
	a = m.M
	b = m.StepsLeft
	oQ = m.ExcPending
	if oQ != 0 {
		goto a
	}
	if bP == 0 {
		k = 0
		goto fb
	}
	m.StepsLeft = b - 1
	Fn12594(m, ar, bP)
	a = m.M
	b = m.StepsLeft
	oR = m.ExcPending
	if oR != 0 {
		goto a
	}
	gR = *(*int32)(unsafe.Add(a, uint32(r)+32))
	if gR != 0 {
		ar = bP
		r = gR
		goto aE
	}
	bQ = ar
	F = r
fc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gS = *(*int32)(unsafe.Add(a, uint32(F)+20))
	if gS|base.B2i32(F == o) == 0 {
		goto fd
	}
	if F != o {
		ar = bQ
		r = gS
		goto aE
	}
aD:
	k = bO
fb:
	if k == 0 {
		g5 = 0
		goto e6
	}
	G = ao + -56
	gT = *(*int32)(unsafe.Add(a, uint32(G)+36))
	if gT != 0 {
		goto fe
	}
	*(*int32)(unsafe.Add(a, uint32(G)+32)) = k
ff:
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = G
	oU = *(*int32)(unsafe.Add(a, uint32(G)+36))
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = oU
	*(*int32)(unsafe.Add(a, uint32(G)+36)) = k
	gQ = o + 20
	goto eV
fd:
	oS = *(*int32)(unsafe.Add(a, uint32(bQ)+28))
	oT = *(*int32)(unsafe.Add(a, uint32(F)+28))
	bQ = oS
	F = oT
	goto fc
fe:
	*(*int32)(unsafe.Add(a, uint32(gT)+20)) = k
	goto ff
eY:
	oW = *(*int32)(unsafe.Add(a, uint32(as)+20))
	m.StepsLeft = b - 1
	Fn12597(m, as)
	a = m.M
	b = m.StepsLeft
	oX = m.ExcPending
	if oX != 0 {
		goto a
	}
	as = oW
	goto eX
aF:
	au = 3
	goto aA
g:
	au = -1
	goto aA
e1:
	oY = *(*int32)(unsafe.Add(a, uint32(s)+44))
	if oY == 14 {
		goto fg
	}
	gV = 28
fh:
	oZ = *(*int32)(unsafe.Add(a, uint32(s+gV)))
	s = oZ
	goto e0
fg:
	gV = 60
	goto fh
fi:
	if p != 9 {
		goto g
	}
	if at == 1 {
		goto B
	}
	if at != 11 {
		goto g
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(f)+32))
	if gZ == 0 {
		goto g
	}
	bS = 1
	H = gZ
aG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(H)+44))
	switch g0 - 1 {
	case 0:
		goto fj
	default:
	case 2:
		g = g0
		goto f
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(H)+20))
	if g1 != 0 {
		H = g1
		goto aG
	}
	if bS == 0 {
		goto B
	}
	goto g
e2:
	if at != 3 {
		goto fi
	}
	if p != 9 {
		goto g
	}
	g = l
	goto f
B:
	g3 = e + 32
fk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bT = *(*int32)(unsafe.Add(a, uint32(g3)))
	if bT != 0 {
		goto fl
	}
	goto g
fm:
	g2 = *(*int32)(unsafe.Add(a, uint32(H)+20))
	if g2 != 0 {
		bS = 0
		H = g2
		goto aG
	}
	goto B
fj:
	if bS != 0 {
		goto fm
	}
	goto aF
fl:
	o0 = *(*int32)(unsafe.Add(a, uint32(bT)+44))
	if o0 != 1 {
		g3 = bT + 20
		goto fk
	}
	goto aF
e4:
	if f != 0 {
		goto fn
	}
	o1 = *(*int32)(unsafe.Add(a, uint32(f)+20))
	bU = o1
fo:
	o2 = *(*int32)(unsafe.Add(a, uint32(f)+44))
	if o2 == 11 {
		goto fp
	}
	m.StepsLeft = b - 1
	Fn12596(m, e, f, bU)
	a = m.M
	b = m.StepsLeft
	o5 = m.ExcPending
	if o5 != 0 {
		goto a
	}
aH:
	goto e5
fn:
	bU = 0
	goto fo
fp:
	g4 = *(*int32)(unsafe.Add(a, uint32(f)+32))
	if g4 == 0 {
		goto aH
	}
	av = g4
fq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if av == 0 {
		goto aH
	}
	o3 = *(*int32)(unsafe.Add(a, uint32(av)+20))
	m.StepsLeft = b - 1
	Fn12596(m, e, av, bU)
	a = m.M
	b = m.StepsLeft
	o4 = m.ExcPending
	if o4 != 0 {
		goto a
	}
	av = o3
	goto fq
bv:
	de = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if de == 0 {
		goto C
	}
	s2 = *(*int32)(unsafe.Add(a, uint32(de)+4))
	if s2 != 164 {
		goto C
	}
	s3 = *(*int32)(unsafe.Add(a, uint32(de)+12))
	if s3 != 2 {
		goto C
	}
	m.StepsLeft = b - 1
	Fn12794(m, l0, l1, 37)
	a = m.M
	b = m.StepsLeft
	s4 = m.ExcPending
	if s4 != 0 {
		goto a
	}
	goto c
bE:
	m.StepsLeft = b - 1
	sX = Fn12753(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	sY = m.ExcPending
	if sY != 0 {
		goto a
	}
	if sX == 0 {
		goto fr
	}
	sZ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	s0 = Fn2374(m, sZ)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn12772(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	s1 = m.ExcPending
	if s1 != 0 {
		goto a
	}
	goto c
br:
	j9 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ka = *(*int32)(unsafe.Add(a, uint32(j9)+8))
	sG = *(*int32)(unsafe.Add(a, uint32(j9)))
	c5 = sG + ka<<2 - 4
	kb = ka + 1
fs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kc = 0
	kd = kb - 1
	if kd == kc {
		c7 = kc
		goto aI
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	ke = *(*int32)(unsafe.Add(a, uint32(c6)+12))
	kf = *(*int32)(unsafe.Add(a, uint32(c6)+4))
	if base.B2i32(145 == kf)&base.B2i32(ke == 2) != 0 {
		c7 = c6
		goto aI
	}
	kg = 0
	m.StepsLeft = b - 1
	sH = Fn12776(m, kf, ke, 32)
	a = m.M
	b = m.StepsLeft
	if sH == kg {
		c5 = c5 - 4
		kb = kd
		goto fs
	}
	c7 = kg
aI:
	if c7 != 0 {
		goto ft
	}
fu:
	kh = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ki = *(*int32)(unsafe.Add(a, uint32(kh)+8))
	sJ = *(*int32)(unsafe.Add(a, uint32(kh)))
	c8 = sJ + ki<<2 - 4
	kj = ki + 1
fv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kk = 0
	kl = kj - 1
	if kl == kk {
		da = kk
		goto aJ
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	km = *(*int32)(unsafe.Add(a, uint32(c9)+12))
	kn = *(*int32)(unsafe.Add(a, uint32(c9)+4))
	if base.B2i32(164 == kn)&base.B2i32(km == 2) != 0 {
		da = c9
		goto aJ
	}
	ko = 0
	m.StepsLeft = b - 1
	sK = Fn12776(m, kn, km, 8)
	a = m.M
	b = m.StepsLeft
	if sK == ko {
		c8 = c8 - 4
		kj = kl
		goto fv
	}
	da = ko
aJ:
	if da == 0 {
		goto D
	}
	kp = 0
fw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kq = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	kr = *(*int32)(unsafe.Add(a, uint32(kq)+8))
	if kr == 0 {
		goto E
	}
	sL = *(*int32)(unsafe.Add(a, uint32(kq)))
	ks = *(*int32)(unsafe.Add(a, uint32(sL+kr<<2-4)))
	R = *(*int32)(unsafe.Add(a, uint32(ks)+4))
	kt = R - 142
	if int32(1)<<(uint(kt)%32)&61451 != 0 {
		goto fx
	}
	ku = 0
fy:
	if base.B2i32(ku|(base.B2i32(R == 44)|base.B2i32(R == 113)) == 0)&base.B2i32(R != 53) != 0 {
		goto E
	}
	if kp == R {
		goto fz
	}
fA:
	m.StepsLeft = b - 1
	Fn12755(m, l0)
	a = m.M
	b = m.StepsLeft
	goto fw
bu:
	m.StepsLeft = b - 1
	Fn12794(m, l0, l1, 0)
	a = m.M
	b = m.StepsLeft
	sF = m.ExcPending
	if sF != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+40)) = 105
	c = q
	goto d
bL:
	m.StepsLeft = b - 1
	sz = Fn12753(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	sA = m.ExcPending
	if sA != 0 {
		goto a
	}
	if sz == 0 {
		goto fB
	}
	sB = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(sB)+60)) = 182
	sC = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(sC))) = 8235
	sD = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+41)) = uint8(sD)
	sE = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 8259
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = sE
	goto c
bM:
	j0 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	j1 = *(*int32)(unsafe.Add(a, uint32(j0)+8))
	ss = *(*int32)(unsafe.Add(a, uint32(j0)))
	c2 = ss + j1<<2 - 4
	j2 = j1 + 1
fC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j3 = 0
	j4 = j2 - 1
	if j4 == j3 {
		c4 = j3
		goto aK
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	j5 = *(*int32)(unsafe.Add(a, uint32(c3)+12))
	j6 = *(*int32)(unsafe.Add(a, uint32(c3)+4))
	if base.B2i32(145 == j6)&base.B2i32(j5 == 2) != 0 {
		c4 = c3
		goto aK
	}
	j7 = 0
	m.StepsLeft = b - 1
	st = Fn12776(m, j6, j5, 32)
	a = m.M
	b = m.StepsLeft
	if st == j7 {
		c2 = c2 - 4
		j2 = j4
		goto fC
	}
	c4 = j7
aK:
	if c4 != 0 {
		goto fD
	}
fE:
	m.StepsLeft = b - 1
	j8 = Fn12747(m, l0)
	a = m.M
	b = m.StepsLeft
	sv = m.ExcPending
	if sv != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = j8
	if j8 != 0 {
		goto b
	}
	sw = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+41)) = uint8(sw)
	m.StepsLeft = b - 1
	sx = Fn12806(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	sy = m.ExcPending
	if sy != 0 {
		goto a
	}
	if sx != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 2
	goto b
bt:
	sp = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+41)) = uint8(sp)
	m.StepsLeft = b - 1
	sq = Fn12806(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	sr = m.ExcPending
	if sr != 0 {
		goto a
	}
	if sq != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 2
	goto b
bA:
	m.StepsLeft = b - 1
	sn = Fn12806(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	so = m.ExcPending
	if so != 0 {
		goto a
	}
	if sn != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 2
	goto b
bB:
	sd = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	se = int32(*(*uint8)(unsafe.Add(a, uint32(sd)+122)))
	if se == 0 {
		goto bN
	}
	m.StepsLeft = b - 1
	sf = Fn12806(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	sg = m.ExcPending
	if sg != 0 {
		goto a
	}
	if sf != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 2
	goto b
bI:
	cX = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if cX == 0 {
		goto F
	}
	r0 = *(*int32)(unsafe.Add(a, uint32(cX)+4))
	if r0 != 164 {
		goto F
	}
	r1 = *(*int32)(unsafe.Add(a, uint32(cX)+12))
	if r1 != 2 {
		goto F
	}
	m.StepsLeft = b - 1
	Fn12794(m, l0, l1, 38)
	a = m.M
	b = m.StepsLeft
	r2 = m.ExcPending
	if r2 != 0 {
		goto a
	}
	goto c
bD:
	jo = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	jp = *(*int32)(unsafe.Add(a, uint32(jo)+8))
	rK = *(*int32)(unsafe.Add(a, uint32(jo)))
	cQ = rK + jp<<2 - 4
	jq = jp + 1
fF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jr = 0
	js = jq - 1
	if js == jr {
		cS = jr
		goto aL
	}
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	jt = *(*int32)(unsafe.Add(a, uint32(cR)+12))
	ju = *(*int32)(unsafe.Add(a, uint32(cR)+4))
	if base.B2i32(164 == ju)&base.B2i32(jt == 2) != 0 {
		cS = cR
		goto aL
	}
	jv = 0
	m.StepsLeft = b - 1
	rL = Fn12776(m, ju, jt, 8)
	a = m.M
	b = m.StepsLeft
	if rL == jv {
		cQ = cQ - 4
		jq = js
		goto fF
	}
	cS = jv
aL:
	if cS != 0 {
		goto aM
	}
	jJ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	jK = *(*int32)(unsafe.Add(a, uint32(jJ)+8))
	if jK != 0 {
		goto fG
	}
	cW = 0
fH:
	rT = *(*int32)(unsafe.Add(a, uint32(cW)+4))
	if rT != 143 {
		goto G
	}
	rU = *(*int32)(unsafe.Add(a, uint32(cW)+12))
	if rU == 2 {
		rV = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		m.StepsLeft = b - 1
		rW = Fn2374(m, rV)
		a = m.M
		b = m.StepsLeft
	}
G:
	m.StepsLeft = b - 1
	jL = Fn12747(m, l0)
	a = m.M
	b = m.StepsLeft
	rX = m.ExcPending
	if rX != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = jL
	if jL != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	rY = Fn12753(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	rZ = m.ExcPending
	if rZ != 0 {
		goto a
	}
	if rY != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 2
	goto b
bC:
	i0 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	i1 = *(*int32)(unsafe.Add(a, uint32(i0)+8))
	rt = *(*int32)(unsafe.Add(a, uint32(i0)))
	cJ = rt + i1<<2 - 4
	i2 = i1 + 1
fI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i3 = 0
	i4 = i2 - 1
	if i4 == i3 {
		cL = i3
		goto aN
	}
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	i5 = *(*int32)(unsafe.Add(a, uint32(cK)+12))
	i6 = *(*int32)(unsafe.Add(a, uint32(cK)+4))
	if base.B2i32(164 == i6)&base.B2i32(i5 == 2) != 0 {
		cL = cK
		goto aN
	}
	i7 = 0
	m.StepsLeft = b - 1
	ru = Fn12776(m, i6, i5, 8)
	a = m.M
	b = m.StepsLeft
	if ru == i7 {
		cJ = cJ - 4
		i2 = i4
		goto fI
	}
	cL = i7
aN:
	if cL != 0 {
		goto fJ
	}
	jl = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	jm = *(*int32)(unsafe.Add(a, uint32(jl)+8))
	if jm != 0 {
		goto fK
	}
	cP = 0
fL:
	rD = *(*int32)(unsafe.Add(a, uint32(cP)+4))
	if rD != 143 {
		goto H
	}
	rE = *(*int32)(unsafe.Add(a, uint32(cP)+12))
	if rE == 2 {
		rF = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		m.StepsLeft = b - 1
		rG = Fn2374(m, rF)
		a = m.M
		b = m.StepsLeft
	}
H:
	m.StepsLeft = b - 1
	jn = Fn12747(m, l0)
	a = m.M
	b = m.StepsLeft
	rH = m.ExcPending
	if rH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = jn
	if jn != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	rI = Fn12753(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	rJ = m.ExcPending
	if rJ != 0 {
		goto a
	}
	if rI != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 2
	goto b
bG:
	iK = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	iL = *(*int32)(unsafe.Add(a, uint32(iK)+8))
	ri = *(*int32)(unsafe.Add(a, uint32(iK)))
	cF = ri + iL<<2 - 4
	iM = iL + 1
fM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iN = 0
	iO = iM - 1
	if iO == iN {
		cH = iN
		goto aO
	}
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	iP = *(*int32)(unsafe.Add(a, uint32(cG)+12))
	iQ = *(*int32)(unsafe.Add(a, uint32(cG)+4))
	if base.B2i32(158 == iQ)&base.B2i32(iP == 2) != 0 {
		cH = cG
		goto aO
	}
	iR = 0
	m.StepsLeft = b - 1
	rj = Fn12776(m, iQ, iP, 8)
	a = m.M
	b = m.StepsLeft
	if rj == iR {
		cF = cF - 4
		iM = iO
		goto fM
	}
	cH = iR
aO:
	if cH != 0 {
		goto fN
	}
fO:
	iY = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	iZ = *(*int32)(unsafe.Add(a, uint32(iY)+8))
	if iZ != 0 {
		goto fP
	}
	cI = 0
fQ:
	ro = *(*int32)(unsafe.Add(a, uint32(cI)+4))
	if ro == 158 {
		goto fR
	}
fS:
	m.StepsLeft = b - 1
	Fn12794(m, l0, l1, 23)
	a = m.M
	b = m.StepsLeft
	rq = m.ExcPending
	if rq != 0 {
		goto a
	}
fT:
	m.StepsLeft = b - 1
	rr = Fn12753(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	rs = m.ExcPending
	if rs != 0 {
		goto a
	}
	if rr != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 2
	goto b
bH:
	ix = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	iy = *(*int32)(unsafe.Add(a, uint32(ix)+8))
	rb = *(*int32)(unsafe.Add(a, uint32(ix)))
	cC = rb + iy<<2 - 4
	iz = iy + 1
fU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iA = 0
	iB = iz - 1
	if iB == iA {
		cE = iA
		goto aP
	}
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	iC = *(*int32)(unsafe.Add(a, uint32(cD)+12))
	iD = *(*int32)(unsafe.Add(a, uint32(cD)+4))
	if base.B2i32(158 == iD)&base.B2i32(iC == 2) != 0 {
		cE = cD
		goto aP
	}
	iE = 0
	m.StepsLeft = b - 1
	rc = Fn12776(m, iD, iC, 8)
	a = m.M
	b = m.StepsLeft
	if rc == iE {
		cC = cC - 4
		iz = iB
		goto fU
	}
	cE = iE
aP:
	if cE != 0 {
		goto aQ
	}
fV:
	m.StepsLeft = b - 1
	Fn12794(m, l0, l1, 23)
	a = m.M
	b = m.StepsLeft
	rf = m.ExcPending
	if rf != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	rg = Fn12753(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	rh = m.ExcPending
	if rh != 0 {
		goto a
	}
	if rg != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 2
	goto b
aR:
	q8 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	q9 = Fn2374(m, q8)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn12772(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	ra = m.ExcPending
	if ra != 0 {
		goto a
	}
	c = iw
	goto d
by:
	m.StepsLeft = b - 1
	it = Fn12747(m, l0)
	a = m.M
	b = m.StepsLeft
	q4 = m.ExcPending
	if q4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = it
	if it != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 8258
	m.StepsLeft = b - 1
	q5 = Fn12797(m, l0, l1, 3)
	a = m.M
	b = m.StepsLeft
	q6 = m.ExcPending
	if q6 != 0 {
		goto a
	}
	iu = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = iu
	if q5 == iu {
		goto fW
	}
	iv = 1
	q7 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+44)))
	if q7&2 == 0 {
		c = iv
		goto d
	}
	iw = iv
	goto aR
bJ:
	m.StepsLeft = b - 1
	iq = Fn12747(m, l0)
	a = m.M
	b = m.StepsLeft
	q0 = m.ExcPending
	if q0 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = iq
	if iq != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 8257
	m.StepsLeft = b - 1
	q1 = Fn12797(m, l0, l1, 4)
	a = m.M
	b = m.StepsLeft
	q2 = m.ExcPending
	if q2 != 0 {
		goto a
	}
	ir = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = ir
	if q1 == ir {
		goto fX
	}
	is = 1
	q3 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+44)))
	if q3&2 != 0 {
		iw = is
		goto aR
	}
	c = is
	goto d
bm:
	m.StepsLeft = b - 1
	Fn12794(m, l0, l1, 0)
	a = m.M
	b = m.StepsLeft
	qZ = m.ExcPending
	if qZ != 0 {
		goto a
	}
	goto c
bw:
	h6 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	qD = *(*int32)(unsafe.Add(a, uint32(h6)))
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)+8))
	qE = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+41)) = uint8(qE)
	cp = qD + h7<<2 - 4
	cq = h7
fY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cq == 0 {
		goto i
	}
	t = *(*int32)(unsafe.Add(a, uint32(cp)))
	cr = *(*int32)(unsafe.Add(a, uint32(t)+12))
	cs = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if base.B2i32(cs != 113)|base.B2i32(cr != 2) == 0 {
		goto aS
	}
	if base.B2i32(197 < uint32(cs))|base.B2i32(7 < uint32(cr)) == 0 {
		goto fZ
	}
	ih = 0
f0:
	if base.B2i32(ih != 0) == 0 {
		goto I
	}
	cy = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if cy != 145 {
		goto f1
	}
	qS = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if qS != 2 {
		goto i
	}
I:
	cp = cp - 4
	cq = cq - 1
	goto fY
bo:
	hT = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	hU = *(*int32)(unsafe.Add(a, uint32(hT)+8))
	qu = *(*int32)(unsafe.Add(a, uint32(hT)))
	ci = 1 - hU
	cj = qu + hU<<2 - 4
f2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ci == 1 {
		goto f3
	}
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	qv = *(*int32)(unsafe.Add(a, uint32(ck)+4))
	if 181 == qv {
		goto f4
	}
f5:
	ci = ci + 1
	cj = cj - 4
	goto f2
bx:
	hL = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	hM = *(*int32)(unsafe.Add(a, uint32(hL)+8))
	qn = *(*int32)(unsafe.Add(a, uint32(hL)))
	cf = qn + hM<<2 - 4
	hN = hM + 1
f6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hO = 0
	hP = hN - 1
	if hP == hO {
		ch = hO
		goto aT
	}
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	hQ = *(*int32)(unsafe.Add(a, uint32(cg)+12))
	hR = *(*int32)(unsafe.Add(a, uint32(cg)+4))
	if base.B2i32(145 == hR)&base.B2i32(hQ == 2) != 0 {
		ch = cg
		goto aT
	}
	hS = 0
	m.StepsLeft = b - 1
	qo = Fn12776(m, hR, hQ, 32)
	a = m.M
	b = m.StepsLeft
	if qo == hS {
		cf = cf - 4
		hN = hP
		goto f6
	}
	ch = hS
aT:
	if ch != 0 {
		goto f7
	}
f8:
	m.StepsLeft = b - 1
	qq = Fn12753(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	qr = m.ExcPending
	if qr != 0 {
		goto a
	}
	if qq == 0 {
		goto f9
	}
	qs = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+41)) = uint8(qs)
	qt = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = qt
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 8256
	goto c
bq:
	hC = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	hD = *(*int32)(unsafe.Add(a, uint32(hC)+8))
	qb = *(*int32)(unsafe.Add(a, uint32(hC)))
	cc = qb + hD<<2 - 4
	hE = hD + 1
ga:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hF = 0
	hG = hE - 1
	if hG == hF {
		ce = hF
		goto aU
	}
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	hH = *(*int32)(unsafe.Add(a, uint32(cd)+12))
	hI = *(*int32)(unsafe.Add(a, uint32(cd)+4))
	if base.B2i32(145 == hI)&base.B2i32(hH == 2) != 0 {
		ce = cd
		goto aU
	}
	hJ = 0
	m.StepsLeft = b - 1
	qc = Fn12776(m, hI, hH, 32)
	a = m.M
	b = m.StepsLeft
	if qc == hJ {
		cc = cc - 4
		hE = hG
		goto ga
	}
	ce = hJ
aU:
	if ce != 0 {
		goto gb
	}
gc:
	hK = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	qe = *(*int32)(unsafe.Add(a, uint32(hK)))
	qf = *(*int32)(unsafe.Add(a, uint32(hK)+8))
	qg = *(*int32)(unsafe.Add(a, uint32(qe+qf<<2-4)))
	qh = *(*int32)(unsafe.Add(a, uint32(qg)+4))
	if uint32(qh-91) <= 5 {
		goto gd
	}
ge:
	m.StepsLeft = b - 1
	ql = Fn12753(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	qm = m.ExcPending
	if qm != 0 {
		goto a
	}
	if ql != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 2
	goto b
bh:
	hu = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	hv = *(*int32)(unsafe.Add(a, uint32(hu)+8))
	p6 = *(*int32)(unsafe.Add(a, uint32(hu)))
	b9 = p6 + hv<<2 - 4
	hw = hv + 1
gf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hx = 0
	hy = hw - 1
	if hy == hx {
		cb = hx
		goto aV
	}
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	hz = *(*int32)(unsafe.Add(a, uint32(ca)+12))
	hA = *(*int32)(unsafe.Add(a, uint32(ca)+4))
	if base.B2i32(145 == hA)&base.B2i32(hz == 2) != 0 {
		cb = ca
		goto aV
	}
	hB = 0
	m.StepsLeft = b - 1
	p7 = Fn12776(m, hA, hz, 32)
	a = m.M
	b = m.StepsLeft
	if p7 == hB {
		b9 = b9 - 4
		hw = hy
		goto gf
	}
	cb = hB
aV:
	if cb != 0 {
		goto gg
	}
gh:
	m.StepsLeft = b - 1
	p9 = Fn12753(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	qa = m.ExcPending
	if qa != 0 {
		goto a
	}
	if p9 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 2
	goto b
bc:
	pY = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	pZ = *(*int32)(unsafe.Add(a, uint32(pY)+8))
	if pZ != 0 {
		goto gi
	}
	hl = 0
	hm = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	hn = *(*int32)(unsafe.Add(a, uint32(hm)+8))
	ay = hl
	b8 = hl
gj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ay == hn {
		goto o
	}
	p2 = *(*int32)(unsafe.Add(a, uint32(hm)))
	p3 = *(*int32)(unsafe.Add(a, uint32(p2+b8)))
	K = *(*int32)(unsafe.Add(a, uint32(p3)+4))
	ho = K - 142
	if int32(1)<<(uint(ho)%32)&61451 != 0 {
		goto gk
	}
	hp = 0
gl:
	if hp != 0 {
		goto o
	}
	hq = K - 179
	if int32(1)<<(uint(hq)%32)&1251 != 0 {
		goto gm
	}
	hr = 0
gn:
	if hr != 0 {
		goto o
	}
	hs = K - 31
	if int32(1)<<(uint(hs)%32)&4202497 != 0 {
		goto gp
	}
	ht = 0
gq:
	if base.B2i32(K == 101)|base.B2i32(K == 113)|ht != 0 {
		goto o
	}
	ay = ay + 1
	b8 = b8 + 4
	goto gj
bp:
	m.StepsLeft = b - 1
	Fn12794(m, l0, l1, 0)
	a = m.M
	b = m.StepsLeft
	pK = m.ExcPending
	if pK != 0 {
		goto a
	}
	J = 1
	hh = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	pL = *(*int32)(unsafe.Add(a, uint32(hh)+8))
	if uint32(pL) < 2 {
		c = J
		goto d
	}
	pM = *(*int32)(unsafe.Add(a, uint32(hh)))
	b3 = *(*int32)(unsafe.Add(a, uint32(pM)+4))
	if b3 == 0 {
		c = J
		goto d
	}
	pN = *(*int32)(unsafe.Add(a, uint32(b3)+4))
	if pN != 31 {
		c = J
		goto d
	}
	pO = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+41)))
	if pO == 0 {
		c = J
		goto d
	}
	m.StepsLeft = b - 1
	Fn12591(m, b3)
	a = m.M
	b = m.StepsLeft
	pP = m.ExcPending
	if pP != 0 {
		goto a
	}
	hi = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	pQ = *(*int32)(unsafe.Add(a, uint32(hi)+8))
	if pQ != 0 {
		goto gr
	}
	hj = 0
gs:
	b4 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	pT = *(*int32)(unsafe.Add(a, uint32(b4)+8))
	pU = *(*int32)(unsafe.Add(a, uint32(b4)))
	hk = b4
	b5 = pT
gt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if b5 == 0 {
		goto gu
	}
	*(*int32)(unsafe.Add(a, uint32(hk)+8)) = b5 - 1
	b6 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)+8))
	pV = *(*int32)(unsafe.Add(a, uint32(pU+b7<<2)))
	if pV != hj {
		hk = b6
		b5 = b7
		goto gt
	}
	*(*int32)(unsafe.Add(a, uint32(b6)+8)) = b7 + 1
gu:
	m.StepsLeft = b - 1
	pW = Fn12753(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	pX = m.ExcPending
	if pX != 0 {
		goto a
	}
	if pW == 0 {
		goto gv
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 8240
	c = J
	goto d
bk:
	m.StepsLeft = b - 1
	Fn12794(m, l0, l1, 0)
	a = m.M
	b = m.StepsLeft
	pA = m.ExcPending
	if pA != 0 {
		goto a
	}
	I = 1
	hc = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	pB = *(*int32)(unsafe.Add(a, uint32(hc)+8))
	if uint32(pB) < 2 {
		c = I
		goto d
	}
	pC = *(*int32)(unsafe.Add(a, uint32(hc)))
	ax = *(*int32)(unsafe.Add(a, uint32(pC)+4))
	if ax == 0 {
		c = I
		goto d
	}
	pD = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	if pD != 31 {
		c = I
		goto d
	}
	hd = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	he = *(*int32)(unsafe.Add(a, uint32(hd)+8))
	pE = *(*int32)(unsafe.Add(a, uint32(hd)))
	b0 = 1 - he
	b1 = pE + he<<2 - 4
gw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if b0 == 1 {
		goto gx
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	pF = *(*int32)(unsafe.Add(a, uint32(b2)+4))
	if 181 == pF {
		goto gy
	}
gz:
	b0 = b0 + 1
	b1 = b1 - 4
	goto gw
bs:
	g6 = 0
	m.StepsLeft = b - 1
	Fn12794(m, l0, l1, g6)
	a = m.M
	b = m.StepsLeft
	pq = m.ExcPending
	if pq != 0 {
		goto a
	}
	g7 = 1
	g8 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	pr = *(*int32)(unsafe.Add(a, uint32(g8)+8))
	ps = *(*int32)(unsafe.Add(a, uint32(g8)))
	bW = 0
	bX = ps
gA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bW != pr {
		goto gB
	}
	g9 = 0
gC:
	if g9 != 0 {
		c = g7
		goto d
	}
	ha = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	pv = *(*int32)(unsafe.Add(a, uint32(ha)+8))
	if pv != 0 {
		goto gD
	}
	bZ = g6
gE:
	py = *(*int32)(unsafe.Add(a, uint32(bZ)+12))
	m.StepsLeft = b - 1
	hb = Fn12801(m, l0, bZ, l1, py)
	a = m.M
	b = m.StepsLeft
	pz = m.ExcPending
	if pz != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = hb
	if hb != 0 {
		goto b
	}
	c = g7
	goto d
bf:
	m.StepsLeft = b - 1
	Fn12794(m, l0, l1, 19)
	a = m.M
	b = m.StepsLeft
	pp = m.ExcPending
	if pp != 0 {
		goto a
	}
	goto c
be:
	m.StepsLeft = b - 1
	pn = Fn12805(m, l0, l1, 0)
	a = m.M
	b = m.StepsLeft
	po = m.ExcPending
	if po != 0 {
		goto a
	}
	if pn != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 2
	goto b
bd:
	o6 = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if o6 != 0 {
		goto gF
	}
	pc = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	pd = *(*int32)(unsafe.Add(a, uint32(pc)+88))
	m.StepsLeft = b - 1
	pe = Fn12625(m, l1, d, pd)
	a = m.M
	b = m.StepsLeft
	pf = m.ExcPending
	if pf != 0 {
		goto a
	}
	bV = pe
gG:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = bV
	if bV != 0 {
		goto b
	}
	pg = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if pg == 0 {
		goto gH
	}
	m.StepsLeft = b - 1
	pk = Fn12778(m, l0, d)
	a = m.M
	b = m.StepsLeft
	pl = m.ExcPending
	if pl != 0 {
		goto a
	}
	pm = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if pm == 0 {
		goto c
	}
	goto b
gF:
	m.StepsLeft = b - 1
	Fn12794(m, l0, l1, 2)
	a = m.M
	b = m.StepsLeft
	o7 = m.ExcPending
	if o7 != 0 {
		goto a
	}
	o8 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	o9 = *(*int32)(unsafe.Add(a, uint32(o8)+88))
	m.StepsLeft = b - 1
	pa = Fn12626(m, l1, d, o9)
	a = m.M
	b = m.StepsLeft
	pb = m.ExcPending
	if pb != 0 {
		goto a
	}
	bV = pa
	goto gG
gH:
	ph = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	pi = *(*int32)(unsafe.Add(a, uint32(ph)+88))
	m.StepsLeft = b - 1
	Fn2605(m, d, pi)
	a = m.M
	b = m.StepsLeft
	pj = m.ExcPending
	if pj != 0 {
		goto a
	}
	goto c
gB:
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	pt = *(*int32)(unsafe.Add(a, uint32(bY)+4))
	if pt == 181 {
		goto gI
	}
gJ:
	bW = bW + 1
	bX = bX + 4
	goto gA
gI:
	pu = *(*int32)(unsafe.Add(a, uint32(bY)+12))
	if pu == 2 {
		g9 = bY
		goto gC
	}
	goto gJ
gD:
	pw = *(*int32)(unsafe.Add(a, uint32(ha)))
	px = *(*int32)(unsafe.Add(a, uint32(pw)))
	bZ = px
	goto gE
gK:
	if hf != 0 {
		c = I
		goto d
	}
	pH = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+41)) = uint8(pH)
	pI = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	m.StepsLeft = b - 1
	hg = Fn12801(m, l0, ax, l1, pI)
	a = m.M
	b = m.StepsLeft
	pJ = m.ExcPending
	if pJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = hg
	if hg != 0 {
		goto b
	}
	c = I
	goto d
aW:
	goto gK
gL:
	hf = b2
	goto aW
gx:
	hf = 0
	goto aW
gy:
	pG = *(*int32)(unsafe.Add(a, uint32(b2)+12))
	if pG == 2 {
		goto gL
	}
	goto gz
gr:
	pR = *(*int32)(unsafe.Add(a, uint32(hi)))
	pS = *(*int32)(unsafe.Add(a, uint32(pR)))
	hj = pS
	goto gs
gv:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 2
	goto b
gi:
	m.StepsLeft = b - 1
	p0 = Fn12768(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	p1 = m.ExcPending
	if p1 != 0 {
		goto a
	}
	c = p0
	goto d
gM:
	if base.B2i32(uint32(ay) < uint32(hn)) == 0 {
		goto gN
	}
gO:
	p5 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(p5)+144)) = 3
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 0
	goto c
o:
	goto gM
gk:
	hp = base.B2i32(uint32(ho) <= 15)
	goto gl
gm:
	hr = base.B2i32(uint32(hq) <= 10)
	goto gn
gp:
	ht = base.B2i32(uint32(hs) <= 22)
	goto gq
gN:
	m.StepsLeft = b - 1
	Fn12794(m, l0, l1, 20)
	a = m.M
	b = m.StepsLeft
	p4 = m.ExcPending
	if p4 != 0 {
		goto a
	}
	goto gO
gg:
	m.StepsLeft = b - 1
	Fn12813(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	p8 = m.ExcPending
	if p8 != 0 {
		goto a
	}
	goto gh
gb:
	m.StepsLeft = b - 1
	Fn12813(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	qd = m.ExcPending
	if qd != 0 {
		goto a
	}
	goto gc
gd:
	m.StepsLeft = b - 1
	Fn12794(m, l0, l1, 22)
	a = m.M
	b = m.StepsLeft
	qi = m.ExcPending
	if qi != 0 {
		goto a
	}
	qj = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	qk = Fn2374(m, qj)
	a = m.M
	b = m.StepsLeft
	goto ge
f7:
	m.StepsLeft = b - 1
	Fn12813(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	qp = m.ExcPending
	if qp != 0 {
		goto a
	}
	goto f8
f9:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 2
	goto b
gP:
	qx = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	hV = 0
	if cl|base.B2i32(qx == hV) == hV {
		goto gQ
	}
	hW = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	hX = *(*int32)(unsafe.Add(a, uint32(hW)+8))
	qz = *(*int32)(unsafe.Add(a, uint32(hW)))
	cm = qz + hX<<2 - 4
	hY = hX + 1
gR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hZ = 0
	h0 = hY - 1
	if h0 == hZ {
		co = hZ
		goto aX
	}
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	h1 = *(*int32)(unsafe.Add(a, uint32(cn)+12))
	h2 = *(*int32)(unsafe.Add(a, uint32(cn)+4))
	if base.B2i32(145 == h2)&base.B2i32(h1 == 2) != 0 {
		co = cn
		goto aX
	}
	h3 = 0
	m.StepsLeft = b - 1
	qA = Fn12776(m, h2, h1, 32)
	a = m.M
	b = m.StepsLeft
	if qA == h3 {
		cm = cm - 4
		hY = h0
		goto gR
	}
	co = h3
aX:
	if co != 0 {
		goto gS
	}
gT:
	m.StepsLeft = b - 1
	h4 = Fn12753(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	qC = m.ExcPending
	if qC != 0 {
		goto a
	}
	if h4 == 0 {
		goto gU
	}
	h5 = 1
	if cl != 0 {
		c = h5
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = h4
	c = h5
	goto d
aY:
	goto gP
gV:
	cl = ck
	goto aY
f3:
	cl = 0
	goto aY
f4:
	qw = *(*int32)(unsafe.Add(a, uint32(ck)+12))
	if qw == 2 {
		goto gV
	}
	goto f5
gQ:
	m.StepsLeft = b - 1
	Fn12794(m, l0, l1, 0)
	a = m.M
	b = m.StepsLeft
	qy = m.ExcPending
	if qy != 0 {
		goto a
	}
	goto c
gS:
	m.StepsLeft = b - 1
	Fn12813(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	qB = m.ExcPending
	if qB != 0 {
		goto a
	}
	goto gT
gU:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 2
	goto b
i:
	ii = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ij = *(*int32)(unsafe.Add(a, uint32(ii)+8))
	qU = *(*int32)(unsafe.Add(a, uint32(ii)))
	cz = qU + ij<<2 - 4
	ik = ij + 1
gW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	il = 0
	im = ik - 1
	if im == il {
		cB = il
		goto aZ
	}
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	in = *(*int32)(unsafe.Add(a, uint32(cA)+12))
	io = *(*int32)(unsafe.Add(a, uint32(cA)+4))
	if base.B2i32(145 == io)&base.B2i32(in == 2) != 0 {
		cB = cA
		goto aZ
	}
	ip = 0
	m.StepsLeft = b - 1
	qV = Fn12776(m, io, in, 32)
	a = m.M
	b = m.StepsLeft
	if qV == ip {
		cz = cz - 4
		ik = im
		goto gW
	}
	cB = ip
aZ:
	if cB != 0 {
		goto gX
	}
gY:
	m.StepsLeft = b - 1
	qX = Fn12753(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	qY = m.ExcPending
	if qY != 0 {
		goto a
	}
	if qX != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 2
	goto b
aS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h8 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)+8))
	if h9 == 0 {
		goto J
	}
	qF = *(*int32)(unsafe.Add(a, uint32(h8)))
	ia = *(*int32)(unsafe.Add(a, uint32(qF+h9<<2-4)))
	L = *(*int32)(unsafe.Add(a, uint32(ia)+4))
	ib = L - 142
	if int32(1)<<(uint(ib)%32)&61451 != 0 {
		goto gZ
	}
	ic = 0
g0:
	if base.B2i32(ic|(base.B2i32(L == 44)|base.B2i32(L == 113)) == 0)&base.B2i32(L != 53) != 0 {
		goto J
	}
	if 113 == L {
		goto g1
	}
g2:
	m.StepsLeft = b - 1
	Fn12755(m, l0)
	a = m.M
	b = m.StepsLeft
	goto aS
g3:
	id = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ie = *(*int32)(unsafe.Add(a, uint32(id)+8))
	if ie != 0 {
		goto g4
	}
	ct = 0
g5:
	qJ = *(*int32)(unsafe.Add(a, uint32(ct)+4))
	if qJ == 113 {
		goto g6
	}
g7:
	m.StepsLeft = b - 1
	Fn12794(m, l0, l1, 22)
	a = m.M
	b = m.StepsLeft
	qL = m.ExcPending
	if qL != 0 {
		goto a
	}
g8:
	cu = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	qM = *(*int32)(unsafe.Add(a, uint32(cu)+8))
	qN = *(*int32)(unsafe.Add(a, uint32(cu)))
	cv = cu
	az = qM
a0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if az != 0 {
		goto g9
	}
ha:
	goto i
J:
	goto g3
gZ:
	ic = base.B2i32(uint32(ib) <= 15)
	goto g0
g1:
	qG = *(*int32)(unsafe.Add(a, uint32(ia)+12))
	if qG == 2 {
		goto J
	}
	goto g2
g4:
	qH = *(*int32)(unsafe.Add(a, uint32(id)))
	qI = *(*int32)(unsafe.Add(a, uint32(qH+ie<<2-4)))
	ct = qI
	goto g5
g6:
	qK = *(*int32)(unsafe.Add(a, uint32(ct)+12))
	if qK == 2 {
		goto g8
	}
	goto g7
g9:
	*(*int32)(unsafe.Add(a, uint32(cv)+8)) = az - 1
	cw = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	cx = *(*int32)(unsafe.Add(a, uint32(cw)+8))
	ig = *(*int32)(unsafe.Add(a, uint32(qN+cx<<2)))
	qO = *(*int32)(unsafe.Add(a, uint32(ig)+4))
	if qO != 113 {
		cv = cw
		az = cx
		goto a0
	}
	qP = *(*int32)(unsafe.Add(a, uint32(ig)+12))
	if qP != 2 {
		cv = cw
		az = cx
		goto a0
	}
	goto ha
fZ:
	qQ = *(*int32)(unsafe.Add(a, uint32(cs<<5+13451776+cr<<2)))
	ih = qQ & 2
	goto f0
hb:
	qT = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if qT == 2 {
		goto I
	}
	goto i
f1:
	if cy == 51 {
		goto hb
	}
	if cy != 9 {
		goto i
	}
	qR = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if qR == 2 {
		goto I
	}
	goto i
gX:
	m.StepsLeft = b - 1
	Fn12813(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	qW = m.ExcPending
	if qW != 0 {
		goto a
	}
	goto gY
fX:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 2
	goto b
fW:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 2
	goto b
aQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iF = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	iG = *(*int32)(unsafe.Add(a, uint32(iF)+8))
	if iG == 0 {
		goto K
	}
	rd = *(*int32)(unsafe.Add(a, uint32(iF)))
	iH = *(*int32)(unsafe.Add(a, uint32(rd+iG<<2-4)))
	N = *(*int32)(unsafe.Add(a, uint32(iH)+4))
	iI = N - 142
	if int32(1)<<(uint(iI)%32)&61451 != 0 {
		goto hc
	}
	iJ = 0
hd:
	if base.B2i32(iJ|(base.B2i32(N == 44)|base.B2i32(N == 113)) == 0)&base.B2i32(N != 53) != 0 {
		goto K
	}
	if 157 == N {
		goto he
	}
hf:
	m.StepsLeft = b - 1
	Fn12755(m, l0)
	a = m.M
	b = m.StepsLeft
	goto aQ
K:
	goto fV
hc:
	iJ = base.B2i32(uint32(iI) <= 15)
	goto hd
he:
	re = *(*int32)(unsafe.Add(a, uint32(iH)+12))
	if re == 2 {
		goto K
	}
	goto hf
fN:
	iS = 0
hg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iT = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	iU = *(*int32)(unsafe.Add(a, uint32(iT)+8))
	if iU == 0 {
		goto L
	}
	rk = *(*int32)(unsafe.Add(a, uint32(iT)))
	iV = *(*int32)(unsafe.Add(a, uint32(rk+iU<<2-4)))
	O = *(*int32)(unsafe.Add(a, uint32(iV)+4))
	iW = O - 142
	if int32(1)<<(uint(iW)%32)&61451 != 0 {
		goto hh
	}
	iX = 0
hi:
	if base.B2i32(iX|(base.B2i32(O == 44)|base.B2i32(O == 113)) == 0)&base.B2i32(O != 53) != 0 {
		goto L
	}
	if iS == O {
		goto hj
	}
hk:
	m.StepsLeft = b - 1
	Fn12755(m, l0)
	a = m.M
	b = m.StepsLeft
	goto hg
L:
	goto fO
hh:
	iX = base.B2i32(uint32(iW) <= 15)
	goto hi
hj:
	rl = *(*int32)(unsafe.Add(a, uint32(iV)+12))
	if rl == iS {
		goto L
	}
	goto hk
fP:
	rm = *(*int32)(unsafe.Add(a, uint32(iY)))
	rn = *(*int32)(unsafe.Add(a, uint32(rm+iZ<<2-4)))
	cI = rn
	goto fQ
fR:
	rp = *(*int32)(unsafe.Add(a, uint32(cI)+12))
	if rp == 2 {
		goto fT
	}
	goto fS
fJ:
	i8 = 0
hl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i9 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ja = *(*int32)(unsafe.Add(a, uint32(i9)+8))
	if ja == 0 {
		goto M
	}
	rv = *(*int32)(unsafe.Add(a, uint32(i9)))
	jb = *(*int32)(unsafe.Add(a, uint32(rv+ja<<2-4)))
	P = *(*int32)(unsafe.Add(a, uint32(jb)+4))
	jc = P - 142
	if int32(1)<<(uint(jc)%32)&61451 != 0 {
		goto hm
	}
	jd = 0
hn:
	if base.B2i32(jd|(base.B2i32(P == 44)|base.B2i32(P == 113)) == 0)&base.B2i32(P != 53) != 0 {
		goto M
	}
	if i8 == P {
		goto ho
	}
hp:
	m.StepsLeft = b - 1
	Fn12755(m, l0)
	a = m.M
	b = m.StepsLeft
	goto hl
hq:
	je = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	jf = *(*int32)(unsafe.Add(a, uint32(je)+8))
	rx = *(*int32)(unsafe.Add(a, uint32(je)))
	cM = rx + jf<<2 - 4
	jg = jf + 1
hr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jh = 0
	ji = jg - 1
	if ji == jh {
		cO = jh
		goto a1
	}
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	jj = *(*int32)(unsafe.Add(a, uint32(cN)+4))
	if jj&-2 == 142 {
		goto hs
	}
ht:
	jk = 0
	m.StepsLeft = b - 1
	rz = Fn12776(m, jj, 2, 8)
	a = m.M
	b = m.StepsLeft
	if rz == jk {
		cM = cM - 4
		jg = ji
		goto hr
	}
	cO = jk
a1:
	if cO == 0 {
		goto H
	}
	m.StepsLeft = b - 1
	Fn12794(m, l0, l1, 41)
	a = m.M
	b = m.StepsLeft
	rA = m.ExcPending
	if rA != 0 {
		goto a
	}
	goto H
M:
	goto hq
hm:
	jd = base.B2i32(uint32(jc) <= 15)
	goto hn
ho:
	rw = *(*int32)(unsafe.Add(a, uint32(jb)+12))
	if rw == i8 {
		goto M
	}
	goto hp
hs:
	ry = *(*int32)(unsafe.Add(a, uint32(cN)+12))
	if ry == 2 {
		cO = cN
		goto a1
	}
	goto ht
fK:
	rB = *(*int32)(unsafe.Add(a, uint32(jl)))
	rC = *(*int32)(unsafe.Add(a, uint32(rB+jm<<2-4)))
	cP = rC
	goto fL
aM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jw = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	jx = *(*int32)(unsafe.Add(a, uint32(jw)+8))
	if jx == 0 {
		goto N
	}
	rM = *(*int32)(unsafe.Add(a, uint32(jw)))
	jy = *(*int32)(unsafe.Add(a, uint32(rM+jx<<2-4)))
	Q = *(*int32)(unsafe.Add(a, uint32(jy)+4))
	jz = Q - 142
	if int32(1)<<(uint(jz)%32)&61451 != 0 {
		goto hu
	}
	jA = 0
hv:
	if base.B2i32(jA|(base.B2i32(Q == 44)|base.B2i32(Q == 113)) == 0)&base.B2i32(Q != 53) != 0 {
		goto N
	}
	if 142 == Q {
		goto hw
	}
hx:
	m.StepsLeft = b - 1
	Fn12755(m, l0)
	a = m.M
	b = m.StepsLeft
	goto aM
hy:
	jB = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	jC = *(*int32)(unsafe.Add(a, uint32(jB)+8))
	rO = *(*int32)(unsafe.Add(a, uint32(jB)))
	cT = rO + jC<<2 - 4
	jD = jC + 1
hz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jE = 0
	jF = jD - 1
	if jF == jE {
		cV = jE
		goto a2
	}
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	jG = *(*int32)(unsafe.Add(a, uint32(cU)+12))
	jH = *(*int32)(unsafe.Add(a, uint32(cU)+4))
	if base.B2i32(143 == jH)&base.B2i32(jG == 2) != 0 {
		cV = cU
		goto a2
	}
	jI = 0
	m.StepsLeft = b - 1
	rP = Fn12776(m, jH, jG, 8)
	a = m.M
	b = m.StepsLeft
	if rP == jI {
		cT = cT - 4
		jD = jF
		goto hz
	}
	cV = jI
a2:
	if cV == 0 {
		goto G
	}
	m.StepsLeft = b - 1
	Fn12794(m, l0, l1, 40)
	a = m.M
	b = m.StepsLeft
	rQ = m.ExcPending
	if rQ != 0 {
		goto a
	}
	goto G
N:
	goto hy
hu:
	jA = base.B2i32(uint32(jz) <= 15)
	goto hv
hw:
	rN = *(*int32)(unsafe.Add(a, uint32(jy)+12))
	if rN == 2 {
		goto N
	}
	goto hx
fG:
	rR = *(*int32)(unsafe.Add(a, uint32(jJ)))
	rS = *(*int32)(unsafe.Add(a, uint32(rR+jK<<2-4)))
	cW = rS
	goto fH
F:
	jM = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	jN = *(*int32)(unsafe.Add(a, uint32(jM)+8))
	r3 = *(*int32)(unsafe.Add(a, uint32(jM)))
	cY = r3 + jN<<2 - 4
	jO = jN + 1
hA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jP = 0
	jQ = jO - 1
	if jQ == jP {
		aA = jP
		goto a3
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	jR = *(*int32)(unsafe.Add(a, uint32(cZ)+12))
	jS = *(*int32)(unsafe.Add(a, uint32(cZ)+4))
	if base.B2i32(164 == jS)&base.B2i32(jR == 2) != 0 {
		aA = cZ
		goto a3
	}
	jT = 0
	m.StepsLeft = b - 1
	r4 = Fn12776(m, jS, jR, 8)
	a = m.M
	b = m.StepsLeft
	if r4 == jT {
		cY = cY - 4
		jO = jQ
		goto hA
	}
	aA = jT
a3:
	if aA != 0 {
		goto hB
	}
	m.StepsLeft = b - 1
	jX = Fn12747(m, l0)
	a = m.M
	b = m.StepsLeft
	r9 = m.ExcPending
	if r9 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = jX
	if jX != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	sa = Fn12753(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	sb = m.ExcPending
	if sb != 0 {
		goto a
	}
	if sa == 0 {
		goto hC
	}
	sc = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+41)) = uint8(sc)
	goto c
hB:
	m.StepsLeft = b - 1
	Fn12794(m, l0, l1, 36)
	a = m.M
	b = m.StepsLeft
	r5 = m.ExcPending
	if r5 != 0 {
		goto a
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	r6 = *(*int32)(unsafe.Add(a, uint32(c0)+8))
	r7 = *(*int32)(unsafe.Add(a, uint32(c0)))
	jU = c0
	c1 = r6
hD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if c1 == 0 {
		goto hE
	}
	*(*int32)(unsafe.Add(a, uint32(jU)+8)) = c1 - 1
	jV = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	jW = *(*int32)(unsafe.Add(a, uint32(jV)+8))
	r8 = *(*int32)(unsafe.Add(a, uint32(r7+jW<<2)))
	if r8 != aA {
		jU = jV
		c1 = jW
		goto hD
	}
hE:
	c = 1
	goto d
hC:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 2
	goto b
bO:
	m.StepsLeft = b - 1
	si = Fn12753(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	sj = m.ExcPending
	if sj != 0 {
		goto a
	}
	if si != 0 {
		jZ = 1
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 2
	goto bP
bQ:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 16
	goto bR
fD:
	m.StepsLeft = b - 1
	Fn12813(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	su = m.ExcPending
	if su != 0 {
		goto a
	}
	goto fE
fB:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 2
	goto b
ft:
	m.StepsLeft = b - 1
	Fn12813(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	sI = m.ExcPending
	if sI != 0 {
		goto a
	}
	goto fu
D:
	m.StepsLeft = b - 1
	sR = Fn12753(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	sS = m.ExcPending
	if sS != 0 {
		goto a
	}
	if sR == 0 {
		goto hF
	}
	sT = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	sU = Fn2374(m, sT)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn12772(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	sV = m.ExcPending
	if sV != 0 {
		goto a
	}
	sW = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+41)) = uint8(sW)
	goto c
hG:
	kv = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	kw = *(*int32)(unsafe.Add(a, uint32(kv)+8))
	sN = *(*int32)(unsafe.Add(a, uint32(kv)))
	db = sN + kw<<2 - 4
	kx = kw + 1
hH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ky = 0
	kz = kx - 1
	if kz == ky {
		dd = ky
		goto a4
	}
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	kA = *(*int32)(unsafe.Add(a, uint32(dc)+4))
	if kA&-2 == 142 {
		goto hI
	}
hJ:
	kB = 0
	m.StepsLeft = b - 1
	sP = Fn12776(m, kA, 2, 8)
	a = m.M
	b = m.StepsLeft
	if sP == kB {
		db = db - 4
		kx = kz
		goto hH
	}
	dd = kB
a4:
	if dd == 0 {
		goto D
	}
	m.StepsLeft = b - 1
	Fn12794(m, l0, l1, 39)
	a = m.M
	b = m.StepsLeft
	sQ = m.ExcPending
	if sQ != 0 {
		goto a
	}
	goto D
E:
	goto hG
fx:
	ku = base.B2i32(uint32(kt) <= 15)
	goto fy
fz:
	sM = *(*int32)(unsafe.Add(a, uint32(ks)+12))
	if sM == kp {
		goto E
	}
	goto fA
hI:
	sO = *(*int32)(unsafe.Add(a, uint32(dc)+12))
	if sO == 2 {
		dd = dc
		goto a4
	}
	goto hJ
hF:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 2
	goto b
fr:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 2
	goto b
C:
	kC = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	kD = *(*int32)(unsafe.Add(a, uint32(kC)+8))
	s5 = *(*int32)(unsafe.Add(a, uint32(kC)))
	df = s5 + kD<<2 - 4
	kE = kD + 1
hK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kF = 0
	kG = kE - 1
	if kG == kF {
		aB = kF
		goto a5
	}
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	kH = *(*int32)(unsafe.Add(a, uint32(dg)+12))
	kI = *(*int32)(unsafe.Add(a, uint32(dg)+4))
	if base.B2i32(164 == kI)&base.B2i32(kH == 2) != 0 {
		aB = dg
		goto a5
	}
	kJ = 0
	m.StepsLeft = b - 1
	s6 = Fn12776(m, kI, kH, 8)
	a = m.M
	b = m.StepsLeft
	if s6 == kJ {
		df = df - 4
		kE = kG
		goto hK
	}
	aB = kJ
a5:
	if aB != 0 {
		goto hL
	}
hM:
	m.StepsLeft = b - 1
	kN = Fn12747(m, l0)
	a = m.M
	b = m.StepsLeft
	tb = m.ExcPending
	if tb != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = kN
	if kN != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	kO = Fn12753(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	tc = m.ExcPending
	if tc != 0 {
		goto a
	}
	if kO == 0 {
		goto hN
	}
	td = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	te = Fn2374(m, td)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn12772(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	tf = m.ExcPending
	if tf != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	kP = Fn12564(m, kO, 8665746, 4)
	a = m.M
	b = m.StepsLeft
	tg = m.ExcPending
	if tg != 0 {
		goto a
	}
	if kP != 0 {
		goto hO
	}
	tk = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+41)) = uint8(tk)
	goto c
hL:
	m.StepsLeft = b - 1
	Fn12794(m, l0, l1, 36)
	a = m.M
	b = m.StepsLeft
	s7 = m.ExcPending
	if s7 != 0 {
		goto a
	}
	dh = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	s8 = *(*int32)(unsafe.Add(a, uint32(dh)+8))
	s9 = *(*int32)(unsafe.Add(a, uint32(dh)))
	kK = dh
	di = s8
hP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if di == 0 {
		goto hQ
	}
	*(*int32)(unsafe.Add(a, uint32(kK)+8)) = di - 1
	kL = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	kM = *(*int32)(unsafe.Add(a, uint32(kL)+8))
	ta = *(*int32)(unsafe.Add(a, uint32(s9+kM<<2)))
	if ta != aB {
		kK = kL
		di = kM
		goto hP
	}
hQ:
	goto hM
hN:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 2
	goto b
hO:
	dj = *(*int32)(unsafe.Add(a, uint32(kP)+60))
	if dj == 0 {
		goto a6
	}
	th = *(*int32)(unsafe.Add(a, uint32(dj)+4))
	if th != 6 {
		goto a6
	}
	ti = *(*int32)(unsafe.Add(a, uint32(dj)))
	dk = ti
	dl = 8586834
hR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(dk))))
	kQ = 0
	kR = int32(*(*uint8)(unsafe.Add(a, uint32(dl))))
	if base.B2i32(dm == kQ)|base.B2i32(dm != kR) == kQ {
		goto hS
	}
	if dm == kR {
		goto c
	}
a6:
	tj = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+41)) = uint8(tj)
	goto c
hS:
	kS = 1
	dk = dk + kS
	dl = dl + kS
	goto hR
ac:
	ts = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if ts == 0 {
		goto hT
	}
hU:
	tt = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(tt)+8)) = 0
	tu = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(tu)+144)) = 3
	kU = 1
	goto ct
cs:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 2
	goto ac
hT:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 16
	goto hU
cr:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 2
	goto b
cp:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 2
	goto b
cm:
	m.StepsLeft = b - 1
	Fn12794(m, l0, l1, 26)
	a = m.M
	b = m.StepsLeft
	tM = m.ExcPending
	if tM != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn12814(m, l0, l1, l0+60)
	a = m.M
	b = m.StepsLeft
	tN = m.ExcPending
	if tN != 0 {
		goto a
	}
	tO = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if tO != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	le = Fn12747(m, l0)
	a = m.M
	b = m.StepsLeft
	tP = m.ExcPending
	if tP != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = le
	if le != 0 {
		goto b
	}
	goto cn
co:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 2
	goto b
ck:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 2
	goto b
t:
	if S != 0 {
		goto hV
	}
hW:
	m.StepsLeft = b - 1
	lB = Fn12747(m, l0)
	a = m.M
	b = m.StepsLeft
	t5 = m.ExcPending
	if t5 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = lB
	if lB != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	lC = Fn12753(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	t6 = m.ExcPending
	if t6 != 0 {
		goto a
	}
	if lC == 0 {
		goto hX
	}
	m.StepsLeft = b - 1
	Fn12748(m, l0, lC)
	a = m.M
	b = m.StepsLeft
	t7 = m.ExcPending
	if t7 != 0 {
		goto a
	}
	goto c
hY:
	S = aC
	goto t
ci:
	tX = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	if tX == 2 {
		goto hY
	}
	goto cj
hV:
	m.StepsLeft = b - 1
	Fn12794(m, l0, l1, 27)
	a = m.M
	b = m.StepsLeft
	tY = m.ExcPending
	if tY != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn12814(m, l0, l1, l0+60)
	a = m.M
	b = m.StepsLeft
	tZ = m.ExcPending
	if tZ != 0 {
		goto a
	}
	t0 = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if t0 != 0 {
		goto b
	}
	ll = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	dv = *(*int32)(unsafe.Add(a, uint32(ll)+8))
	lm = *(*int32)(unsafe.Add(a, uint32(ll)))
	dw = 0
	ln = dv + 1
hZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lo = ln - 1
	if lo == 0 {
		goto h0
	}
	lp = 4
	dx = dw - lp
	t1 = *(*int32)(unsafe.Add(a, uint32(dw+(lm+dv<<2)-lp)))
	if t1 != S {
		dw = dx
		ln = lo
		goto hZ
	}
	lq = -4 - dx
	if lq != 0 {
		goto h1
	}
h2:
	ls = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	t2 = *(*int32)(unsafe.Add(a, uint32(ls)+8))
	*(*int32)(unsafe.Add(a, uint32(ls)+8)) = t2 - 1
h0:
	lt = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	dy = *(*int32)(unsafe.Add(a, uint32(lt)+8))
	lu = *(*int32)(unsafe.Add(a, uint32(lt)))
	dz = 0
	lv = dy + 1
h3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lw = lv - 1
	if lw == 0 {
		goto h4
	}
	lx = 4
	dA = dz - lx
	t3 = *(*int32)(unsafe.Add(a, uint32(dz+(lu+dy<<2)-lx)))
	if t3 != S {
		dz = dA
		lv = lw
		goto h3
	}
	ly = -4 - dA
	if ly != 0 {
		goto h5
	}
h6:
	lA = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	t4 = *(*int32)(unsafe.Add(a, uint32(lA)+8))
	*(*int32)(unsafe.Add(a, uint32(lA)+8)) = t4 - 1
h4:
	goto hW
h1:
	lr = lm + dv<<2 + dx
	base.MemoryCopy(m, lr, lr+4, lq)
	goto h2
h5:
	lz = lu + dy<<2 + dA
	base.MemoryCopy(m, lz, lz+4, ly)
	goto h6
hX:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 2
	goto b
ce:
	m.StepsLeft = b - 1
	Fn12794(m, l0, l1, 0)
	a = m.M
	b = m.StepsLeft
	ua = m.ExcPending
	if ua != 0 {
		goto a
	}
	lL = 0
h7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lM = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	lN = *(*int32)(unsafe.Add(a, uint32(lM)+8))
	if lN == 0 {
		goto O
	}
	ub = *(*int32)(unsafe.Add(a, uint32(lM)))
	lO = *(*int32)(unsafe.Add(a, uint32(ub+lN<<2-4)))
	T = *(*int32)(unsafe.Add(a, uint32(lO)+4))
	lP = T - 142
	if int32(1)<<(uint(lP)%32)&61451 != 0 {
		goto h8
	}
	lQ = 0
h9:
	if base.B2i32(lQ|(base.B2i32(T == 44)|base.B2i32(T == 113)) == 0)&base.B2i32(T != 53) != 0 {
		goto O
	}
	if lL == T {
		goto ia
	}
ib:
	m.StepsLeft = b - 1
	Fn12755(m, l0)
	a = m.M
	b = m.StepsLeft
	goto h7
ic:
	dE = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ud = *(*int32)(unsafe.Add(a, uint32(dE)+8))
	ue = *(*int32)(unsafe.Add(a, uint32(dE)))
	dF = dE
	aD = ud
a7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aD != 0 {
		goto id
	}
ie:
	goto cf
O:
	goto ic
h8:
	lQ = base.B2i32(uint32(lP) <= 15)
	goto h9
ia:
	uc = *(*int32)(unsafe.Add(a, uint32(lO)+12))
	if uc == lL {
		goto O
	}
	goto ib
id:
	*(*int32)(unsafe.Add(a, uint32(dF)+8)) = aD - 1
	dG = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	dH = *(*int32)(unsafe.Add(a, uint32(dG)+8))
	lR = *(*int32)(unsafe.Add(a, uint32(ue+dH<<2)))
	uf = *(*int32)(unsafe.Add(a, uint32(lR)+4))
	if uf != 33 {
		dF = dG
		aD = dH
		goto a7
	}
	ug = *(*int32)(unsafe.Add(a, uint32(lR)+12))
	if ug != 2 {
		dF = dG
		aD = dH
		goto a7
	}
	goto ie
cg:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 2
	goto b
ca:
	m.StepsLeft = b - 1
	Fn12813(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	un = m.ExcPending
	if un != 0 {
		goto a
	}
	goto cb
cc:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 2
	goto b
h:
	ml = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	mm = *(*int32)(unsafe.Add(a, uint32(ml)+8))
	uO = *(*int32)(unsafe.Add(a, uint32(ml)))
	dU = uO + mm<<2 - 4
	mn = mm + 1
ig:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mo = 0
	mp = mn - 1
	if mp == mo {
		dW = mo
		goto a8
	}
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	mq = *(*int32)(unsafe.Add(a, uint32(dV)+12))
	mr = *(*int32)(unsafe.Add(a, uint32(dV)+4))
	if base.B2i32(145 == mr)&base.B2i32(mq == 2) != 0 {
		dW = dV
		goto a8
	}
	ms = 0
	m.StepsLeft = b - 1
	uP = Fn12776(m, mr, mq, 32)
	a = m.M
	b = m.StepsLeft
	if uP == ms {
		dU = dU - 4
		mn = mp
		goto ig
	}
	dW = ms
a8:
	if dW != 0 {
		goto ih
	}
ii:
	m.StepsLeft = b - 1
	uR = Fn12753(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	uS = m.ExcPending
	if uS != 0 {
		goto a
	}
	if uR != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 2
	goto b
ij:
	dQ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	uK = *(*int32)(unsafe.Add(a, uint32(dQ)+8))
	uL = *(*int32)(unsafe.Add(a, uint32(dQ)))
	dR = dQ
	aF = uK
a9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aF != 0 {
		goto ik
	}
il:
	goto h
P:
	goto ij
W:
	if base.B2i32(197 < uint32(U))|base.B2i32(7 < uint32(aE)) == 0 {
		goto im
	}
	mj = 0
in:
	if base.B2i32(mj != 0) == 0 {
		goto Q
	}
	dP = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if dP != 145 {
		goto io
	}
	uJ = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if uJ != 2 {
		goto h
	}
Q:
	dL = dL - 4
	dM = dM - 1
	goto b2
p:
	m.StepsLeft = b - 1
	Fn12794(m, l0, l1, 22)
	a = m.M
	b = m.StepsLeft
	uF = m.ExcPending
	if uF != 0 {
		goto a
	}
	goto P
b3:
	if base.B2i32(U != 44)|base.B2i32(aE != 2) != 0 {
		goto W
	}
ip:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l5 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	l6 = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if l6 == 0 {
		goto R
	}
	ut = *(*int32)(unsafe.Add(a, uint32(l5)))
	l7 = *(*int32)(unsafe.Add(a, uint32(ut+l6<<2-4)))
	V = *(*int32)(unsafe.Add(a, uint32(l7)+4))
	l8 = V - 142
	if int32(1)<<(uint(l8)%32)&61451 != 0 {
		goto iq
	}
	l9 = 0
ir:
	if base.B2i32(l9|(base.B2i32(V == 44)|base.B2i32(V == 113)) == 0)&base.B2i32(V != 53) != 0 {
		goto R
	}
	if 44 == V {
		goto is
	}
it:
	m.StepsLeft = b - 1
	Fn12755(m, l0)
	a = m.M
	b = m.StepsLeft
	goto ip
iu:
	ma = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	mb = *(*int32)(unsafe.Add(a, uint32(ma)+8))
	if mb != 0 {
		goto iv
	}
	dN = 0
iw:
	ux = *(*int32)(unsafe.Add(a, uint32(dN)+4))
	if ux != 44 {
		goto p
	}
	uy = *(*int32)(unsafe.Add(a, uint32(dN)+12))
	if uy != 2 {
		goto p
	}
	goto P
R:
	goto iu
iq:
	l9 = base.B2i32(uint32(l8) <= 15)
	goto ir
is:
	uu = *(*int32)(unsafe.Add(a, uint32(l7)+12))
	if uu == 2 {
		goto R
	}
	goto it
iv:
	uv = *(*int32)(unsafe.Add(a, uint32(ma)))
	uw = *(*int32)(unsafe.Add(a, uint32(uv+mb<<2-4)))
	dN = uw
	goto iw
ix:
	mh = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	mi = *(*int32)(unsafe.Add(a, uint32(mh)+8))
	if mi != 0 {
		goto iy
	}
	dO = 0
iz:
	uD = *(*int32)(unsafe.Add(a, uint32(dO)+4))
	if uD != 53 {
		goto p
	}
	uE = *(*int32)(unsafe.Add(a, uint32(dO)+12))
	if uE == 2 {
		goto P
	}
	goto p
s:
	goto ix
b5:
	mg = base.B2i32(uint32(mf) <= 15)
	goto b6
b7:
	uA = *(*int32)(unsafe.Add(a, uint32(me)+12))
	if uA == 2 {
		goto s
	}
	goto b8
iy:
	uB = *(*int32)(unsafe.Add(a, uint32(mh)))
	uC = *(*int32)(unsafe.Add(a, uint32(uB+mi<<2-4)))
	dO = uC
	goto iz
im:
	uG = *(*int32)(unsafe.Add(a, uint32(U<<5+13451776+aE<<2)))
	mj = uG & 2
	goto in
io:
	if dP != 51 {
		goto iA
	}
	uI = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if uI != 2 {
		goto h
	}
	goto Q
iA:
	if dP != 9 {
		goto h
	}
	uH = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if uH != 2 {
		goto h
	}
	goto Q
ik:
	*(*int32)(unsafe.Add(a, uint32(dR)+8)) = aF - 1
	dS = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	dT = *(*int32)(unsafe.Add(a, uint32(dS)+8))
	mk = *(*int32)(unsafe.Add(a, uint32(uL+dT<<2)))
	uM = *(*int32)(unsafe.Add(a, uint32(mk)+4))
	if uM != U {
		dR = dS
		aF = dT
		goto a9
	}
	uN = *(*int32)(unsafe.Add(a, uint32(mk)+12))
	if uN != 2 {
		dR = dS
		aF = dT
		goto a9
	}
	goto il
ih:
	m.StepsLeft = b - 1
	Fn12813(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	uQ = m.ExcPending
	if uQ != 0 {
		goto a
	}
	goto ii
iB:
	mI = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	mJ = *(*int32)(unsafe.Add(a, uint32(mI)+8))
	if mJ != 0 {
		goto iC
	}
	d0 = q
iD:
	mK = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	u2 = *(*int32)(unsafe.Add(a, uint32(d0)+4))
	if mK == u2 {
		goto iE
	}
iF:
	m.StepsLeft = b - 1
	Fn12794(m, l0, l1, 22)
	a = m.M
	b = m.StepsLeft
	u4 = m.ExcPending
	if u4 != 0 {
		goto a
	}
	u5 = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	mL = u5
iG:
	d1 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	u6 = *(*int32)(unsafe.Add(a, uint32(d1)+8))
	u7 = *(*int32)(unsafe.Add(a, uint32(d1)))
	d2 = d1
	aG = u6
ba:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aG != 0 {
		goto iH
	}
iI:
	c = 1
	goto d
r:
	goto iB
bX:
	mH = base.B2i32(uint32(mG) <= 15)
	goto bY
bZ:
	uZ = *(*int32)(unsafe.Add(a, uint32(mF)+12))
	if uZ == mC {
		goto r
	}
	goto b0
iC:
	u0 = *(*int32)(unsafe.Add(a, uint32(mI)))
	u1 = *(*int32)(unsafe.Add(a, uint32(u0+mJ<<2-4)))
	d0 = u1
	goto iD
iE:
	u3 = *(*int32)(unsafe.Add(a, uint32(d0)+12))
	if u3 == 2 {
		mL = mK
		goto iG
	}
	goto iF
iH:
	*(*int32)(unsafe.Add(a, uint32(d2)+8)) = aG - 1
	d3 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)+8))
	mM = *(*int32)(unsafe.Add(a, uint32(u7+d4<<2)))
	u8 = *(*int32)(unsafe.Add(a, uint32(mM)+4))
	if u8 != mL {
		d2 = d3
		aG = d4
		goto ba
	}
	u9 = *(*int32)(unsafe.Add(a, uint32(mM)+12))
	if u9 != 2 {
		d2 = d3
		aG = d4
		goto ba
	}
	goto iI
bT:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 16
	goto bU
}
func Fn16886(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aa, h, a0, c, cg, ch, a1, ci, r, ab, a2, cj, e, ac, e0, ck int32
	var ad, e1, e2, e3, e4, e5, cl, C, e6, cm, cn, co, e7, e8, e9, cp int32
	var fa, D, ae, w, fb, fc, fd, fe, cq, ff, x, fg, fh, fi, E, a3 int32
	var fj, cr, af, fk, fl, fm, fn, cs, F, ct, a4, G, cu, cv, a5, fo int32
	var fp, fq, fr, H, cw, fs, ft, a6, cx, ag, fu, fv, fw, fx, s, cy int32
	var fy, a7, cz, a8, fz, fA, fB, fC, ah, cA, fD, fE, fF, fG, cB, fH int32
	var l, fI, fJ, cC, a9, fK, cD, fL, fM, fN, ai, cE, fO, aj, fP, ba int32
	var fQ, fR, fS, ak, fT, cF, fU, cG, al, fV, fW, fX, fY, fZ, cH, am int32
	var cI, f0, cJ, f1, f2, f3, an, bb, f4, f5, f6, f7, f8, cK, f9, cL int32
	var ao, ga, gb, gc, gd, ge, bc, cM, cN, cO, bd, gf, gg, gh, gi, t int32
	var be, ap, gj, gk, gl, gm, gn, cP, gp, gq, cQ, aq, gr, gs, gt, gu int32
	var gv, cR, cS, bf, gw, cT, gx, gy, bg, gz, I, ar, cU, gA, cV, as int32
	var gB, gC, gD, gE, gF, bh, gG, cW, bi, gH, gI, gJ, gK, J, cX, gL int32
	var bj, gM, cY, cZ, n, c0, gN, c1, gO, gP, c2, gQ, at, c3, c4, c5 int32
	var c6, gR, gS, gT, gU, c7, K, au, c8, c9, da, db, gV, gW, gX, gY int32
	var L, gZ, dc, av, g0, g1, g2, g3, g4, dd, aw, de, df, dg, dh, g5 int32
	var g6, g7, g8, u, ax, g9, ha, hb, hc, hd, di, dj, dk, dl, he, dm int32
	var ay, hf, hg, hh, hi, hj, dn, do, bk, hk, hl, hm, hn, az, bl, bm int32
	var ho, dp, hp, hq, hr, aA, dq, bn, hs, ht, hu, hv, dr, ds, bo, aB int32
	var aC, hw, dt, hx, hy, hz, aD, du, hA, bp, hB, hC, bq, hD, hE, dv int32
	var br, hF, hG, hH, hI, aE, dw, bs, hJ, dx, hK, hL, hM, aF, dy, hN int32
	var bt, dz, hO, dA, bu, dB, hP, bv, dC, dD, bw, hQ, hR, hS, hT, N int32
	var hU, dE, bx, hV, dF, hW, hX, hY, aG, hZ, dG, by, h0, dH, h1, dI int32
	var bz, h2, dJ, h3, h4, h5, aH, dK, h6, h7, h8, dL, bA, h9, dM, ia int32
	var ib, ic, aI, dN, id, dO, dP, bB, ie, ig, ih, ii, O, dQ, dR, bC int32
	var ij, dS, ik, il, im, aJ, dT, in, io, ip, iq, dU, ir, aK, g, y int32
	var is, dV, k, f, it, iu, iv, z, d, iw, ix, p, iy, iz, iA, dW int32
	var A, iB, iC, iD, dX, iE, dY, bD, iF, iG, iH, dZ, bE, iI, iJ, iK int32
	var iL, aL, d0, bF, iM, d1, iN, iO, iP, aM, bG, bH, iQ, d2, iR, iS int32
	var iT, aN, d3, bI, iU, d4, bJ, d5, bK, P, iV, aO, iW, iX, d6, iY int32
	var iZ, d7, i0, i1, i2, i3, i4, aP, aQ, d8, B, bL, bM, i5, d9, i6 int32
	var i7, i8, aR, i9, ja, Q, bN, jb, ea, i, bO, eb, bP, jc, bQ, jd int32
	var je, jf, ec, jg, R, ed, ee, aS, jh, aT, bR, bS, ji, jj, jk, ef int32
	var j, bT, aU, eg, jl, jm, jn, jo, S, eh, bU, jp, jq, jr, js, T int32
	var ei, jt, ej, ek, ju, v, bV, jv, jw, jx, jy, U, el, bW, jz, jA int32
	var jB, jC, V, bX, jD, aV, bY, jE, jF, jG, jH, W, aW, jI, jJ, X int32
	var em, en, jK, jL, jM, jN, Y, eo, jO, jP, jQ, ep, eq, jR, jS, jT int32
	var er, jU, es, jV, jW, jX, jY, jZ, et, j0, aX, j1, eu, j2, bZ, j3 int32
	var b0, b1, j4, j5, j6, ev, j7, j8, ew, j9, ka, kb, ex, q, b2, kc int32
	var ey, kd, ez, eA, ke, eB, kf, kg, eC, b3, eD, eE, Z, kh, ki, kj int32
	var kk, kl, b4, km, eF, kn, aY, ko, eG, kp, eH, kq, kr, ks, b5, o int32
	var kt, ku, b6, b7, eI, eJ, b8, kv, kw, kx, eK, eL, ky, eM, b9, eN int32
	var kz, eO, eP, ca, cb, eQ, kA, cc, cd, kB, eR, ce, kC, kD, kE, kF int32
	var kG, kH, kI, kJ, eS, eT, kK, cf, kL, eU, aZ, kM, kN, kO, kP, kQ int32
	var kR, kS, kT, kU int32
	var eV, eW, eX, kV, eY, eZ, kW, kX, kY, kZ, k0, k1, k2, k3 int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = e8, fp, fA, fL, f1, gg, gx, gI, gS, gW, g6, hl, hp, hG, hK, hR
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = hW, h3, ia, ig, ik, iJ, iN, iR, i6, je, jm, jq, jw, jA, jF, jL
	aa = 0
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	a0 = *(*int32)(unsafe.Add(a, uint32(h)))
	c = *(*int32)(unsafe.Add(a, uint32(h)+8))
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+44)))
	if cg == aa {
		cf = aa
		goto l
	}
	ch = *(*int32)(unsafe.Add(a, uint32(c)+108))
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ci = a1 + 8
	r = aa
	ab = cg
	a2 = aa
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cj = ab - 1
	e = l0 + 760 + cj*104
	ac = *(*int32)(unsafe.Add(a, uint32(e)+64))
	if ac != 0 {
		goto K
	}
	ae = a2
L:
	w = *(*int32)(unsafe.Add(a, uint32(e)+88))
	fb = int32(*(*uint8)(unsafe.Add(a, uint32(e)+69)))
	if fb == 191 {
		l = r
		goto c
	}
	fc = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+47)))
	if fc != 2 {
		l = r
		goto c
	}
	fd = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+44)))
	if ab != fd {
		l = r
		goto c
	}
	fe = int32(*(*uint8)(unsafe.Add(a, uint32(w)+41)))
	if fe&2 == 0 {
		l = r
		goto c
	}
	cq = *(*int32)(unsafe.Add(a, uint32(w)+32))
	ff = int32(*(*uint8)(unsafe.Add(a, uint32(cq)+55)))
	if ff&128 == 0 {
		l = r
		goto c
	}
	x = int32(*(*uint16)(unsafe.Add(a, uint32(w)+30)))
	if x == 0 {
		l = r
		goto c
	}
	fg = *(*int32)(unsafe.Add(a, uint32(cq)+8))
	fh = int32(*(*int16)(unsafe.Add(a, uint32(fg+x<<1))))
	if fh < 36 {
		l = r
		goto c
	}
	fi = *(*int32)(unsafe.Add(a, uint32(h)+48))
	E = fi + 1
	a3 = 0
	fj = *(*int32)(unsafe.Add(a, uint32(e)))
	if fj == a3 {
		a4 = a3
		goto m
	}
	cr = *(*int32)(unsafe.Add(a, uint32(e)+8))
	af = *(*int32)(unsafe.Add(a, uint32(c)+108))
	fk = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if fk <= af {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = af + 1
	fn = *(*int32)(unsafe.Add(a, uint32(c)+104))
	cs = 20
	F = fn + af*cs
	ct = 0
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = ct
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = ct
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = cr
	*(*int32)(unsafe.Add(a, uint32(F))) = cs
	a4 = af
m:
	G = a3
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cu = G + E
	cv = *(*int32)(unsafe.Add(a, uint32(e)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+108))
	fo = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if fo <= a5 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = a5 + 1
	fr = *(*int32)(unsafe.Add(a, uint32(c)+104))
	H = fr + a5*20
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = cu
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = cv
	*(*int32)(unsafe.Add(a, uint32(H))) = 95
P:
	cw = G + 1
	if x != cw {
		G = cw
		goto N
	}
	fs = *(*int32)(unsafe.Add(a, uint32(h)+48))
	*(*int32)(unsafe.Add(a, uint32(h)+48)) = x + fs + 1
	ft = int32(*(*uint8)(unsafe.Add(a, uint32(e)+69)))
	if ft == 38 {
		goto Q
	}
	a6 = 24
R:
	cx = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(c)+108))
	fu = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if fu <= ag {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = ag + 1
	fx = *(*int32)(unsafe.Add(a, uint32(c)+104))
	s = fx + ag*20
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = x
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = E
	cy = 0
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = cy
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = cx
	*(*uint16)(unsafe.Add(a, uint32(s)+2)) = uint16(cy)
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(a6)
	fy = 253
	*(*uint8)(unsafe.Add(a, uint32(s)+1)) = uint8(fy)
	a7 = ag
T:
	cz = *(*int32)(unsafe.Add(a, uint32(e)+76))
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+108))
	fz = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if fz <= a8 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = a8 + 1
	fC = *(*int32)(unsafe.Add(a, uint32(c)+104))
	ah = fC + a8*20
	cA = 0
	*(*int32)(unsafe.Add(a, uint32(ah)+16)) = cA
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = cA
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = cz
	*(*int64)(unsafe.Add(a, uint32(ah))) = 4294967305
V:
	fD = *(*int32)(unsafe.Add(a, uint32(e)))
	if fD == 0 {
		l = a7
		goto c
	}
	fE = *(*int32)(unsafe.Add(a, uint32(c)))
	fF = int32(*(*uint8)(unsafe.Add(a, uint32(fE)+83)))
	if fF != 0 {
		goto W
	}
	fG = *(*int32)(unsafe.Add(a, uint32(c)+104))
	cB = fG + a4*20
X:
	fH = *(*int32)(unsafe.Add(a, uint32(c)+108))
	*(*int32)(unsafe.Add(a, uint32(cB)+8)) = fH
	l = a7
c:
	fI = int32(*(*uint8)(unsafe.Add(a, uint32(e)+68)))
	fJ = int32(*(*uint8)(unsafe.Add(a, uint32(ci+fI*48)+15)))
	if fJ&4 == 0 {
		goto n
	}
	cC = *(*int32)(unsafe.Add(a, uint32(e)+12))
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+108))
	fK = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if fK <= a9 {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = a9 + 1
	fN = *(*int32)(unsafe.Add(a, uint32(c)+104))
	ai = fN + a9*20
	cE = 0
	*(*int32)(unsafe.Add(a, uint32(ai)+16)) = cE
	*(*int32)(unsafe.Add(a, uint32(ai)+12)) = cE
	*(*int32)(unsafe.Add(a, uint32(ai)+8)) = cC
	*(*int64)(unsafe.Add(a, uint32(ai))) = 9
n:
	fO = *(*int32)(unsafe.Add(a, uint32(e)+32))
	if fO != 0 {
		goto Z
	}
aa:
	f9 = *(*int32)(unsafe.Add(a, uint32(e)+28))
	cL = f9 ^ -1
	ao = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ga = *(*int32)(unsafe.Add(a, uint32(ao)+64))
	gb = *(*int32)(unsafe.Add(a, uint32(ao)+68))
	if ga+gb < 0 {
		goto ab
	}
	gd = *(*int32)(unsafe.Add(a, uint32(ao)+72))
	ge = *(*int32)(unsafe.Add(a, uint32(c)+108))
	*(*int32)(unsafe.Add(a, uint32(gd+cL<<2))) = ge
ac:
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(e)+69)))
	if bc == 191 {
		ar = l
		goto e
	}
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(e)+70)))
	cN = *(*int32)(unsafe.Add(a, uint32(e)+76))
	cO = *(*int32)(unsafe.Add(a, uint32(e)+72))
	bd = *(*int32)(unsafe.Add(a, uint32(c)+108))
	gf = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if gf <= bd {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = bd + 1
	gi = *(*int32)(unsafe.Add(a, uint32(c)+104))
	t = gi + bd*20
	be = 0
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = be
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = cM
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = cN
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = cO
	*(*uint16)(unsafe.Add(a, uint32(t)+2)) = uint16(be)
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(bc)
	*(*uint8)(unsafe.Add(a, uint32(t)+1)) = uint8(be)
ae:
	ap = *(*int32)(unsafe.Add(a, uint32(c)+108))
	if 0 < ap {
		goto af
	}
ag:
	if l != 0 {
		goto ah
	}
ai:
	gp = *(*int32)(unsafe.Add(a, uint32(e)+44))
	if gp == 0 {
		goto aj
	}
	gq = *(*int32)(unsafe.Add(a, uint32(e)+48))
	cQ = gq ^ -1
	aq = *(*int32)(unsafe.Add(a, uint32(c)+12))
	gr = *(*int32)(unsafe.Add(a, uint32(aq)+64))
	gs = *(*int32)(unsafe.Add(a, uint32(aq)+68))
	if gr+gs < 0 {
		goto ak
	}
	gu = *(*int32)(unsafe.Add(a, uint32(aq)+72))
	*(*int32)(unsafe.Add(a, uint32(gu+cQ<<2))) = ap
al:
	gv = *(*int32)(unsafe.Add(a, uint32(e)+76))
	cR = gv - 1
	cS = *(*int32)(unsafe.Add(a, uint32(e)+44))
	bf = *(*int32)(unsafe.Add(a, uint32(c)+108))
	gw = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if gw <= bf {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = bf + 1
	bg = 0
	gz = *(*int32)(unsafe.Add(a, uint32(c)+104))
	I = gz + bf*20
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = bg
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = bg
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = cR
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = cS
	*(*int32)(unsafe.Add(a, uint32(I))) = 62
	ar = bg
e:
	cU = *(*int32)(unsafe.Add(a, uint32(e)+20))
	gA = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if cU == gA {
		goto o
	}
	cV = cU ^ -1
	as = *(*int32)(unsafe.Add(a, uint32(c)+12))
	gB = *(*int32)(unsafe.Add(a, uint32(as)+64))
	gC = *(*int32)(unsafe.Add(a, uint32(as)+68))
	if gB+gC < 0 {
		goto an
	}
	gE = *(*int32)(unsafe.Add(a, uint32(as)+72))
	gF = *(*int32)(unsafe.Add(a, uint32(c)+108))
	*(*int32)(unsafe.Add(a, uint32(gE+cV<<2))) = gF
o:
	bh = *(*int32)(unsafe.Add(a, uint32(e)+56))
	if bh == 0 {
		goto p
	}
	gG = *(*int32)(unsafe.Add(a, uint32(e)+52))
	cW = int32(uint32(gG) >> 1)
	bi = *(*int32)(unsafe.Add(a, uint32(c)+108))
	gH = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if gH <= bi {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = bi + 1
	gK = *(*int32)(unsafe.Add(a, uint32(c)+104))
	J = gK + bi*20
	cX = 0
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = cX
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = cX
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = bh
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = cW
	*(*int32)(unsafe.Add(a, uint32(J))) = 62
p:
	gL = int32(*(*uint8)(unsafe.Add(a, uint32(w)+41)))
	if gL&8 == 0 {
		goto q
	}
	bj = *(*int32)(unsafe.Add(a, uint32(e)+80))
	if bj <= 0 {
		goto q
	}
	gM = *(*int32)(unsafe.Add(a, uint32(e)+84))
	cY = 24
	cZ = bj + 1
	n = gM + bj*cY - cY
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c0 = n + 20
	gN = int32(*(*uint8)(unsafe.Add(a, uint32(c0))))
	if gN != 191 {
		goto aq
	}
ar:
	dk = 1
	dl = cZ - dk
	if dk < dl {
		cZ = dl
		n = n - 24
		goto ap
	}
q:
	he = *(*int32)(unsafe.Add(a, uint32(e)+12))
	dm = he ^ -1
	ay = *(*int32)(unsafe.Add(a, uint32(c)+12))
	hf = *(*int32)(unsafe.Add(a, uint32(ay)+64))
	hg = *(*int32)(unsafe.Add(a, uint32(ay)+68))
	if hf+hg < 0 {
		goto as
	}
	hi = *(*int32)(unsafe.Add(a, uint32(ay)+72))
	hj = *(*int32)(unsafe.Add(a, uint32(c)+108))
	*(*int32)(unsafe.Add(a, uint32(hi+dm<<2))) = hj
at:
	dn = *(*int32)(unsafe.Add(a, uint32(e)+64))
	if dn == 0 {
		goto r
	}
	do = *(*int32)(unsafe.Add(a, uint32(dn)+8))
	bk = *(*int32)(unsafe.Add(a, uint32(c)+108))
	hk = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if hk <= bk {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = bk + 1
	hn = *(*int32)(unsafe.Add(a, uint32(c)+104))
	az = hn + bk*20
	*(*int32)(unsafe.Add(a, uint32(az)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(az)+8)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(az)+4)) = do
	*(*int32)(unsafe.Add(a, uint32(az))) = 68
r:
	bl = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if bl != 0 {
		goto av
	}
aw:
	bo = *(*int32)(unsafe.Add(a, uint32(e)))
	if bo != 0 {
		goto ax
	}
ay:
	if 1 < ab {
		r = ar
		ab = cj
		a2 = ae
		goto J
	}
	ir = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+44)))
	if ir == 0 {
		cf = ae
		goto l
	}
	aK = 0
	g = l0 + 760
az:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = *(*int32)(unsafe.Add(a, uint32(g)+88))
	is = *(*int32)(unsafe.Add(a, uint32(g)+64))
	if is != 0 {
		goto aA
	}
	j2 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+68)))
	bZ = a1 + 8 + j2*48
	j3 = int32(*(*uint8)(unsafe.Add(a, uint32(bZ)+13)))
	if j3&64 != 0 {
		goto aB
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(bZ)+8))
	eD = *(*int32)(unsafe.Add(a, uint32(y)+40))
	if eD&576 != 0 {
		goto aC
	}
	if eD&8192 == 0 {
		goto b
	}
	eE = g + 80
aD:
	Z = *(*int32)(unsafe.Add(a, uint32(eE)))
	if Z == 0 {
		goto b
	}
	kh = int32(*(*uint8)(unsafe.Add(a, uint32(a0)+83)))
	if kh != 0 {
		goto b
	}
	ki = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+46)))
	if ki == 0 {
		b4 = ch
		goto s
	}
	kj = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	kk = int32(*(*uint8)(unsafe.Add(a, uint32(kj)+28)))
	if kk&128 != 0 {
		b4 = ch
		goto s
	}
	kl = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	b4 = kl
s:
	km = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+56)))
	if km&8 == 0 {
		goto t
	}
	eF = *(*int32)(unsafe.Add(a, uint32(h)+80))
	if eF == 0 {
		goto t
	}
	kn = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aY = eF
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ko = *(*int32)(unsafe.Add(a, uint32(aY)+8))
	if kn == ko {
		goto aF
	}
aG:
	eG = *(*int32)(unsafe.Add(a, uint32(aY)+20))
	if eG != 0 {
		aY = eG
		goto aE
	}
t:
	kp = *(*int32)(unsafe.Add(a, uint32(g)+40))
	eH = kp + 1
	kq = *(*int32)(unsafe.Add(a, uint32(c)))
	kr = int32(*(*uint8)(unsafe.Add(a, uint32(kq)+83)))
	if kr == 0 {
		goto aH
	}
	b5 = 13710664
aI:
	o = b5
aJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kt = *(*int32)(unsafe.Add(a, uint32(o)+4))
	ku = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if kt != ku {
		goto d
	}
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if b6 != 20 {
		goto aK
	}
	kI = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = kI
d:
	eS = o + 20
	if uint32(eS) < uint32((b4-eH)*20+b5) {
		o = eS
		goto aJ
	}
b:
	eT = aK + 1
	kK = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+44)))
	if uint32(eT) < uint32(kK) {
		aK = eT
		g = g + 104
		goto az
	}
	cf = ae
l:
	kL = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	eU = kL ^ -1
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	kM = *(*int32)(unsafe.Add(a, uint32(aZ)+64))
	kN = *(*int32)(unsafe.Add(a, uint32(aZ)+68))
	if kM+kN < 0 {
		goto aL
	}
	kP = *(*int32)(unsafe.Add(a, uint32(aZ)+72))
	kQ = *(*int32)(unsafe.Add(a, uint32(c)+108))
	*(*int32)(unsafe.Add(a, uint32(kP+eU<<2))) = kQ
u:
	kR = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*uint16)(unsafe.Add(a, uint32(h)+16)) = uint16(kR)
	m.StepsLeft = b - 1
	Fn17051(m, a0, l0)
	a = m.M
	b = m.StepsLeft
	kS = m.ExcPending
	if kS != 0 {
		goto a
	}
	kT = int32(*(*uint8)(unsafe.Add(a, uint32(h)+23)))
	kU = kT - cf
	*(*uint8)(unsafe.Add(a, uint32(h)+23)) = uint8(kU)
	m.StepsLeft = b
	return
K:
	e0 = *(*int32)(unsafe.Add(a, uint32(e)+28))
	ck = e0 ^ -1
	ad = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e1 = *(*int32)(unsafe.Add(a, uint32(ad)+64))
	e2 = *(*int32)(unsafe.Add(a, uint32(ad)+68))
	if e1+e2 < 0 {
		goto aM
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(ad)+72))
	cl = *(*int32)(unsafe.Add(a, uint32(c)+108))
	*(*int32)(unsafe.Add(a, uint32(e5+ck<<2))) = cl
	C = cl
aN:
	*(*int32)(unsafe.Add(a, uint32(ac)+16)) = C
	e6 = *(*int32)(unsafe.Add(a, uint32(h)+64))
	cm = e6 - 1
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = cm
	*(*int32)(unsafe.Add(a, uint32(h)+64)) = cm
	cn = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	co = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	e7 = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if e7 <= C {
		goto aO
	}
	cp = 1
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = C + cp
	fa = *(*int32)(unsafe.Add(a, uint32(c)+104))
	D = fa + C*20
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = cp
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = cn
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = co
	*(*int32)(unsafe.Add(a, uint32(D))) = 68
aP:
	ae = a2 + 1
	goto L
aM:
	m.StepsLeft = b - 1
	Fn16954(m, ad, c, ck)
	a = m.M
	b = m.StepsLeft
	e3 = m.ExcPending
	if e3 == 0 {
		e4 = *(*int32)(unsafe.Add(a, uint32(c)+108))
		C = e4
		goto aN
	}
a:
	m.StepsLeft = b
	return
aO:
	m.StepsLeft = b - 1
	e8 = Fn16410(m, c, 68, co, cn, 1)
	a = m.M
	b = m.StepsLeft
	e9 = m.ExcPending
	if e9 != 0 {
		goto a
	}
	goto aP
M:
	m.StepsLeft = b - 1
	fl = Fn16410(m, c, 20, cr, E, 0)
	a = m.M
	b = m.StepsLeft
	fm = m.ExcPending
	if fm != 0 {
		goto a
	}
	a4 = fl
	goto m
O:
	m.StepsLeft = b - 1
	fp = Fn16410(m, c, 95, cv, G, cu)
	a = m.M
	b = m.StepsLeft
	fq = m.ExcPending
	if fq != 0 {
		goto a
	}
	goto P
Q:
	a6 = 21
	goto R
S:
	m.StepsLeft = b - 1
	fv = Fn16398(m, c, a6, cx, 0, E, x)
	a = m.M
	b = m.StepsLeft
	fw = m.ExcPending
	if fw != 0 {
		goto a
	}
	a7 = fv
	goto T
U:
	m.StepsLeft = b - 1
	fA = Fn16410(m, c, 9, 1, cz, 0)
	a = m.M
	b = m.StepsLeft
	fB = m.ExcPending
	if fB != 0 {
		goto a
	}
	goto V
W:
	cB = 13710664
	goto X
Y:
	cD = 0
	m.StepsLeft = b - 1
	fL = Fn16410(m, c, 9, cD, cC, cD)
	a = m.M
	b = m.StepsLeft
	fM = m.ExcPending
	if fM != 0 {
		goto a
	}
	goto n
Z:
	aj = *(*int32)(unsafe.Add(a, uint32(c)+108))
	fP = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if fP <= aj {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = aj + 1
	fS = *(*int32)(unsafe.Add(a, uint32(c)+104))
	ak = fS + aj*20
	eV = 0
	*(*int64)(unsafe.Add(a, uint32(ak)+1)) = eV
	fT = 9
	*(*uint8)(unsafe.Add(a, uint32(ak))) = uint8(fT)
	*(*int64)(unsafe.Add(a, uint32(ak)+9)) = eV
	*(*int32)(unsafe.Add(a, uint32(ak)+16)) = 0
	cF = aj
aR:
	fU = *(*int32)(unsafe.Add(a, uint32(e)+32))
	cG = fU ^ -1
	al = *(*int32)(unsafe.Add(a, uint32(c)+12))
	fV = *(*int32)(unsafe.Add(a, uint32(al)+64))
	fW = *(*int32)(unsafe.Add(a, uint32(al)+68))
	if fV+fW < 0 {
		goto aS
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(al)+72))
	cH = *(*int32)(unsafe.Add(a, uint32(c)+108))
	*(*int32)(unsafe.Add(a, uint32(fZ+cG<<2))) = cH
	am = cH
aT:
	cI = *(*int32)(unsafe.Add(a, uint32(e)+8))
	f0 = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if f0 <= am {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = am + 1
	f3 = *(*int32)(unsafe.Add(a, uint32(c)+104))
	an = f3 + am*20
	*(*int32)(unsafe.Add(a, uint32(an)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(an)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = cI
	*(*int32)(unsafe.Add(a, uint32(an))) = 131
aV:
	bb = *(*int32)(unsafe.Add(a, uint32(c)+108))
	if 0 < bb {
		goto aW
	}
aX:
	f6 = *(*int32)(unsafe.Add(a, uint32(c)))
	f7 = int32(*(*uint8)(unsafe.Add(a, uint32(f6)+83)))
	if f7 != 0 {
		goto aY
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(c)+104))
	cK = f8 + cF*20
aZ:
	*(*int32)(unsafe.Add(a, uint32(cK)+8)) = bb
	goto aa
aQ:
	ba = 0
	m.StepsLeft = b - 1
	fQ = Fn16410(m, c, 9, ba, ba, ba)
	a = m.M
	b = m.StepsLeft
	fR = m.ExcPending
	if fR != 0 {
		goto a
	}
	cF = fQ
	goto aR
aS:
	m.StepsLeft = b - 1
	Fn16954(m, al, c, cG)
	a = m.M
	b = m.StepsLeft
	fX = m.ExcPending
	if fX != 0 {
		goto a
	}
	fY = *(*int32)(unsafe.Add(a, uint32(c)+108))
	am = fY
	goto aT
aU:
	cJ = 0
	m.StepsLeft = b - 1
	f1 = Fn16410(m, c, 131, cI, cJ, cJ)
	a = m.M
	b = m.StepsLeft
	f2 = m.ExcPending
	if f2 != 0 {
		goto a
	}
	goto aV
aW:
	f4 = *(*int32)(unsafe.Add(a, uint32(c)+104))
	f5 = 2
	*(*uint16)(unsafe.Add(a, uint32(f4+bb*20-18))) = uint16(f5)
	goto aX
aY:
	cK = 13710664
	goto aZ
ab:
	m.StepsLeft = b - 1
	Fn16954(m, ao, c, cL)
	a = m.M
	b = m.StepsLeft
	gc = m.ExcPending
	if gc != 0 {
		goto a
	}
	goto ac
ad:
	m.StepsLeft = b - 1
	gg = Fn16410(m, c, bc, cO, cN, cM)
	a = m.M
	b = m.StepsLeft
	gh = m.ExcPending
	if gh != 0 {
		goto a
	}
	goto ae
af:
	gj = *(*int32)(unsafe.Add(a, uint32(c)+104))
	gk = int32(*(*uint8)(unsafe.Add(a, uint32(e)+71)))
	*(*uint16)(unsafe.Add(a, uint32(gj+ap*20-18))) = uint16(gk)
	goto ag
ah:
	gl = *(*int32)(unsafe.Add(a, uint32(c)))
	gm = int32(*(*uint8)(unsafe.Add(a, uint32(gl)+83)))
	if gm != 0 {
		goto a0
	}
	gn = *(*int32)(unsafe.Add(a, uint32(c)+104))
	cP = gn + l*20
a1:
	*(*int32)(unsafe.Add(a, uint32(cP)+8)) = ap
	goto ai
a0:
	cP = 13710664
	goto a1
aj:
	ar = 0
	goto e
ak:
	m.StepsLeft = b - 1
	Fn16954(m, aq, c, cQ)
	a = m.M
	b = m.StepsLeft
	gt = m.ExcPending
	if gt != 0 {
		goto a
	}
	goto al
am:
	cT = 0
	m.StepsLeft = b - 1
	gx = Fn16410(m, c, 62, cS, cR, cT)
	a = m.M
	b = m.StepsLeft
	gy = m.ExcPending
	if gy != 0 {
		goto a
	}
	ar = cT
	goto e
an:
	m.StepsLeft = b - 1
	Fn16954(m, as, c, cV)
	a = m.M
	b = m.StepsLeft
	gD = m.ExcPending
	if gD != 0 {
		goto a
	}
	goto o
ao:
	m.StepsLeft = b - 1
	gI = Fn16410(m, c, 62, cW, bh, 0)
	a = m.M
	b = m.StepsLeft
	gJ = m.ExcPending
	if gJ != 0 {
		goto a
	}
	goto p
aq:
	c1 = n + 12
	gO = *(*int32)(unsafe.Add(a, uint32(c1)))
	if gO == 0 {
		goto f
	}
	gP = *(*int32)(unsafe.Add(a, uint32(w)+40))
	c2 = gP & 263168
	gQ = *(*int32)(unsafe.Add(a, uint32(e)))
	if gQ == 0 {
		goto v
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)+108))
	if c2 == 262144 {
		goto a2
	}
	c3 = 2
a3:
	c4 = at + c3
	c5 = *(*int32)(unsafe.Add(a, uint32(n+8)))
	c6 = *(*int32)(unsafe.Add(a, uint32(n)))
	gR = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if gR <= at {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = at + 1
	gU = *(*int32)(unsafe.Add(a, uint32(c)+104))
	c7 = 20
	K = gU + at*c7
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = c5
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = c4
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = c6
	*(*int32)(unsafe.Add(a, uint32(K))) = c7
v:
	if c2 != 262144 {
		goto f
	}
	au = *(*int32)(unsafe.Add(a, uint32(c)+108))
	c8 = au + 2
	c9 = *(*int32)(unsafe.Add(a, uint32(c1)))
	da = *(*int32)(unsafe.Add(a, uint32(n+8)))
	db = *(*int32)(unsafe.Add(a, uint32(e)+8))
	gV = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if gV <= au {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = au + 1
	gY = *(*int32)(unsafe.Add(a, uint32(c)+104))
	L = gY + au*20
	*(*int32)(unsafe.Add(a, uint32(L)+16)) = c9
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = da
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = c8
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = db
	*(*int32)(unsafe.Add(a, uint32(L))) = 64793
f:
	gZ = *(*int32)(unsafe.Add(a, uint32(n+16)))
	dc = gZ ^ -1
	av = *(*int32)(unsafe.Add(a, uint32(c)+12))
	g0 = *(*int32)(unsafe.Add(a, uint32(av)+64))
	g1 = *(*int32)(unsafe.Add(a, uint32(av)+68))
	if g0+g1 < 0 {
		goto a6
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(av)+72))
	dd = *(*int32)(unsafe.Add(a, uint32(c)+108))
	*(*int32)(unsafe.Add(a, uint32(g4+dc<<2))) = dd
	aw = dd
a7:
	de = n + 4
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(c0))))
	dh = *(*int32)(unsafe.Add(a, uint32(n)))
	g5 = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if g5 <= aw {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = aw + 1
	g8 = *(*int32)(unsafe.Add(a, uint32(c)+104))
	u = g8 + aw*20
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = ax
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = ax
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = df
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = dh
	*(*uint16)(unsafe.Add(a, uint32(u)+2)) = uint16(ax)
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(dg)
	*(*uint8)(unsafe.Add(a, uint32(u)+1)) = uint8(ax)
a9:
	g9 = *(*int32)(unsafe.Add(a, uint32(c)+108))
	ha = *(*int32)(unsafe.Add(a, uint32(c)))
	hb = int32(*(*uint8)(unsafe.Add(a, uint32(ha)+83)))
	if hb != 0 {
		goto ba
	}
	hc = *(*int32)(unsafe.Add(a, uint32(c)+104))
	hd = *(*int32)(unsafe.Add(a, uint32(de)))
	di = 20
	dj = hc + hd*di - di
bb:
	*(*int32)(unsafe.Add(a, uint32(dj)+8)) = g9
	goto ar
a2:
	c3 = 3
	goto a3
a4:
	m.StepsLeft = b - 1
	gS = Fn16410(m, c, 20, c6, c4, c5)
	a = m.M
	b = m.StepsLeft
	gT = m.ExcPending
	if gT != 0 {
		goto a
	}
	goto v
a5:
	m.StepsLeft = b - 1
	gW = Fn16398(m, c, 25, db, c8, da, c9)
	a = m.M
	b = m.StepsLeft
	gX = m.ExcPending
	if gX != 0 {
		goto a
	}
	goto f
a6:
	m.StepsLeft = b - 1
	Fn16954(m, av, c, dc)
	a = m.M
	b = m.StepsLeft
	g2 = m.ExcPending
	if g2 != 0 {
		goto a
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(c)+108))
	aw = g3
	goto a7
a8:
	m.StepsLeft = b - 1
	g6 = Fn16410(m, c, dg, dh, df, 0)
	a = m.M
	b = m.StepsLeft
	g7 = m.ExcPending
	if g7 != 0 {
		goto a
	}
	goto a9
ba:
	dj = 13710664
	goto bb
as:
	m.StepsLeft = b - 1
	Fn16954(m, ay, c, dm)
	a = m.M
	b = m.StepsLeft
	hh = m.ExcPending
	if hh != 0 {
		goto a
	}
	goto at
au:
	m.StepsLeft = b - 1
	hl = Fn16410(m, c, 68, do, 0, 1)
	a = m.M
	b = m.StepsLeft
	hm = m.ExcPending
	if hm != 0 {
		goto a
	}
	goto r
av:
	bm = *(*int32)(unsafe.Add(a, uint32(c)+108))
	ho = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if ho <= bm {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = bm + 1
	hr = *(*int32)(unsafe.Add(a, uint32(c)+104))
	aA = hr + bm*20
	dq = 0
	*(*int32)(unsafe.Add(a, uint32(aA)+16)) = dq
	*(*int32)(unsafe.Add(a, uint32(aA)+12)) = dq
	*(*int32)(unsafe.Add(a, uint32(aA)+8)) = bl
	*(*int64)(unsafe.Add(a, uint32(aA))) = 9
bd:
	bn = *(*int32)(unsafe.Add(a, uint32(c)+108))
	hs = *(*int32)(unsafe.Add(a, uint32(c)))
	ht = int32(*(*uint8)(unsafe.Add(a, uint32(hs)+83)))
	if ht != 0 {
		goto be
	}
	hu = *(*int32)(unsafe.Add(a, uint32(c)+104))
	hv = *(*int32)(unsafe.Add(a, uint32(e)+24))
	dr = hu + hv*20
	*(*int32)(unsafe.Add(a, uint32(dr)+8)) = bn
	ds = dr - 40
bf:
	*(*int32)(unsafe.Add(a, uint32(ds)+8)) = bn
	goto aw
bc:
	dp = 0
	m.StepsLeft = b - 1
	hp = Fn16410(m, c, 9, dp, bl, dp)
	a = m.M
	b = m.StepsLeft
	hq = m.ExcPending
	if hq != 0 {
		goto a
	}
	goto bd
be:
	*(*int32)(unsafe.Add(a, _consts[32])) = bn
	ds = 13710664
	goto bf
ax:
	aB = *(*int32)(unsafe.Add(a, uint32(w)+40))
	aC = *(*int32)(unsafe.Add(a, uint32(c)+108))
	hw = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if hw <= aC {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = aC + 1
	hz = *(*int32)(unsafe.Add(a, uint32(c)+104))
	aD = hz + aC*20
	*(*int32)(unsafe.Add(a, uint32(aD)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(aD)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = bo
	*(*int32)(unsafe.Add(a, uint32(aD))) = 60
	du = aC
bh:
	if aB&64 != 0 {
		goto w
	}
	hA = int32(*(*uint8)(unsafe.Add(a, uint32(e)+68)))
	bp = ci + hA*48
	hB = int32(*(*uint8)(unsafe.Add(a, uint32(bp)+13)))
	if hB&64 == 0 {
		goto x
	}
	hC = *(*int32)(unsafe.Add(a, uint32(bp)+44))
	bq = *(*int32)(unsafe.Add(a, uint32(hC)+12))
	hD = *(*int32)(unsafe.Add(a, uint32(bp)+8))
	hE = int32(*(*int16)(unsafe.Add(a, uint32(hD)+34)))
	dv = bq + hE - 1
	br = *(*int32)(unsafe.Add(a, uint32(c)+108))
	hF = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if hF <= br {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = br + 1
	hI = *(*int32)(unsafe.Add(a, uint32(c)+104))
	aE = hI + br*20
	*(*int32)(unsafe.Add(a, uint32(aE)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(aE)+12)) = dv
	*(*int32)(unsafe.Add(a, uint32(aE)+8)) = bq
	*(*int64)(unsafe.Add(a, uint32(aE))) = 76
x:
	dw = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(c)+108))
	hJ = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if hJ <= bs {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = bs + 1
	hM = *(*int32)(unsafe.Add(a, uint32(c)+104))
	aF = hM + bs*20
	*(*int32)(unsafe.Add(a, uint32(aF)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(aF)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(aF)+4)) = dw
	*(*int32)(unsafe.Add(a, uint32(aF))) = 138
w:
	dy = aB & 8192
	if aB&512 == 0 {
		goto bk
	}
	if dy == 0 {
		goto bl
	}
bm:
	bt = *(*int32)(unsafe.Add(a, uint32(e)+80))
	dz = *(*int32)(unsafe.Add(a, uint32(bt)+24))
	if dz == 0 {
		goto bn
	}
	hO = *(*int32)(unsafe.Add(a, uint32(a0)+16))
	dA = -1
	bu = hO + 12
bo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dB = dA + 1
	hP = *(*int32)(unsafe.Add(a, uint32(bu)))
	if dz != hP {
		dA = dB
		bu = bu + 16
		goto bo
	}
	bv = dB
bp:
	dC = *(*int32)(unsafe.Add(a, uint32(bt)+44))
	dD = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bw = *(*int32)(unsafe.Add(a, uint32(c)+108))
	hQ = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if hQ <= bw {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = bw + 1
	hT = *(*int32)(unsafe.Add(a, uint32(c)+104))
	N = hT + bw*20
	*(*int32)(unsafe.Add(a, uint32(N)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = bv
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = dC
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = dD
	*(*int32)(unsafe.Add(a, uint32(N))) = 102
br:
	m.StepsLeft = b - 1
	Fn16915(m, h, bt)
	a = m.M
	b = m.StepsLeft
	hU = m.ExcPending
	if hU != 0 {
		goto a
	}
bl:
	dE = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bx = *(*int32)(unsafe.Add(a, uint32(c)+108))
	hV = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if hV <= bx {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = bx + 1
	hY = *(*int32)(unsafe.Add(a, uint32(c)+104))
	aG = hY + bx*20
	*(*int32)(unsafe.Add(a, uint32(aG)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(aG)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(aG)+4)) = dE
	*(*int32)(unsafe.Add(a, uint32(aG))) = 138
g:
	if aB&2048 == 0 {
		goto y
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(e)+80))
	if hZ <= 0 {
		goto y
	}
	dG = 0
	by = 20
bt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(e)+84))
	dH = h0 + by
	h1 = int32(*(*uint8)(unsafe.Add(a, uint32(dH))))
	if h1 == 191 {
		goto z
	}
	dI = *(*int32)(unsafe.Add(a, uint32(dH-20)))
	bz = *(*int32)(unsafe.Add(a, uint32(c)+108))
	h2 = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if h2 <= bz {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = bz + 1
	h5 = *(*int32)(unsafe.Add(a, uint32(c)+104))
	aH = h5 + bz*20
	*(*int32)(unsafe.Add(a, uint32(aH)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(aH)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(aH)+4)) = dI
	*(*int32)(unsafe.Add(a, uint32(aH))) = 138
z:
	dK = dG + 1
	h6 = *(*int32)(unsafe.Add(a, uint32(e)+80))
	if dK < h6 {
		dG = dK
		by = by + 24
		goto bt
	}
y:
	h7 = *(*int32)(unsafe.Add(a, uint32(e)+56))
	if h7 == 0 {
		goto A
	}
	h8 = *(*int32)(unsafe.Add(a, uint32(e)+52))
	dL = int32(uint32(h8) >> 1)
	bA = *(*int32)(unsafe.Add(a, uint32(c)+108))
	h9 = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if h9 <= bA {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = bA + 1
	ic = *(*int32)(unsafe.Add(a, uint32(c)+104))
	aI = ic + bA*20
	dN = 0
	*(*int32)(unsafe.Add(a, uint32(aI)+16)) = dN
	*(*int32)(unsafe.Add(a, uint32(aI)+12)) = dN
	*(*int32)(unsafe.Add(a, uint32(aI)+8)) = dL
	*(*int64)(unsafe.Add(a, uint32(aI))) = 72
A:
	id = int32(*(*uint8)(unsafe.Add(a, uint32(e)+69)))
	if id == 68 {
		goto bw
	}
	dR = *(*int32)(unsafe.Add(a, uint32(e)+36))
	bC = *(*int32)(unsafe.Add(a, uint32(c)+108))
	ij = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if ij <= bC {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = bC + 1
	im = *(*int32)(unsafe.Add(a, uint32(c)+104))
	aJ = im + bC*20
	dT = 0
	*(*int32)(unsafe.Add(a, uint32(aJ)+16)) = dT
	*(*int32)(unsafe.Add(a, uint32(aJ)+12)) = dT
	*(*int32)(unsafe.Add(a, uint32(aJ)+8)) = dR
	*(*int64)(unsafe.Add(a, uint32(aJ))) = 9
h:
	in = *(*int32)(unsafe.Add(a, uint32(c)+108))
	io = *(*int32)(unsafe.Add(a, uint32(c)))
	ip = int32(*(*uint8)(unsafe.Add(a, uint32(io)+83)))
	if ip != 0 {
		goto by
	}
	iq = *(*int32)(unsafe.Add(a, uint32(c)+104))
	dU = iq + du*20
bz:
	*(*int32)(unsafe.Add(a, uint32(dU)+8)) = in
	goto ay
bg:
	dt = 0
	m.StepsLeft = b - 1
	hx = Fn16410(m, c, 60, bo, dt, dt)
	a = m.M
	b = m.StepsLeft
	hy = m.ExcPending
	if hy != 0 {
		goto a
	}
	du = hx
	goto bh
bi:
	m.StepsLeft = b - 1
	hG = Fn16410(m, c, 76, 0, bq, dv)
	a = m.M
	b = m.StepsLeft
	hH = m.ExcPending
	if hH != 0 {
		goto a
	}
	goto x
bj:
	dx = 0
	m.StepsLeft = b - 1
	hK = Fn16410(m, c, 138, dw, dx, dx)
	a = m.M
	b = m.StepsLeft
	hL = m.ExcPending
	if hL != 0 {
		goto a
	}
	goto w
bk:
	if dy == 0 {
		goto g
	}
	hN = *(*int32)(unsafe.Add(a, uint32(e)+80))
	if hN != 0 {
		goto bm
	}
	goto g
bn:
	bv = -32768
	goto bp
bq:
	m.StepsLeft = b - 1
	hR = Fn16410(m, c, 102, dD, dC, bv)
	a = m.M
	b = m.StepsLeft
	hS = m.ExcPending
	if hS != 0 {
		goto a
	}
	goto br
bs:
	dF = 0
	m.StepsLeft = b - 1
	hW = Fn16410(m, c, 138, dE, dF, dF)
	a = m.M
	b = m.StepsLeft
	hX = m.ExcPending
	if hX != 0 {
		goto a
	}
	goto g
bu:
	dJ = 0
	m.StepsLeft = b - 1
	h3 = Fn16410(m, c, 138, dI, dJ, dJ)
	a = m.M
	b = m.StepsLeft
	h4 = m.ExcPending
	if h4 != 0 {
		goto a
	}
	goto z
bv:
	dM = 0
	m.StepsLeft = b - 1
	ia = Fn16410(m, c, 72, dM, dL, dM)
	a = m.M
	b = m.StepsLeft
	ib = m.ExcPending
	if ib != 0 {
		goto a
	}
	goto A
bw:
	dO = *(*int32)(unsafe.Add(a, uint32(e)+36))
	dP = *(*int32)(unsafe.Add(a, uint32(e)+72))
	bB = *(*int32)(unsafe.Add(a, uint32(c)+108))
	ie = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if !(ie <= bB) {
		*(*int32)(unsafe.Add(a, uint32(c)+108)) = bB + 1
		ii = *(*int32)(unsafe.Add(a, uint32(c)+104))
		O = ii + bB*20
		dQ = 0
		*(*int32)(unsafe.Add(a, uint32(O)+16)) = dQ
		*(*int32)(unsafe.Add(a, uint32(O)+12)) = dQ
		*(*int32)(unsafe.Add(a, uint32(O)+8)) = dO
		*(*int32)(unsafe.Add(a, uint32(O)+4)) = dP
		*(*int32)(unsafe.Add(a, uint32(O))) = 10
		goto h
	}
	m.StepsLeft = b - 1
	ig = Fn16410(m, c, 10, dP, dO, 0)
	a = m.M
	b = m.StepsLeft
	ih = m.ExcPending
	if ih != 0 {
		goto a
	}
	goto h
bx:
	dS = 0
	m.StepsLeft = b - 1
	ik = Fn16410(m, c, 9, dS, dR, dS)
	a = m.M
	b = m.StepsLeft
	il = m.ExcPending
	if il != 0 {
		goto a
	}
	goto h
by:
	dU = 13710664
	goto bz
aA:
	eW = 0
	dV = m.G0
	k = dV + -64
	m.G0 = k
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	it = int32(*(*uint8)(unsafe.Add(a, uint32(f)+23)))
	if 100 <= uint32(it) {
		goto bA
	}
	iv = *(*int32)(unsafe.Add(a, uint32(g)+88))
	z = *(*int32)(unsafe.Add(a, uint32(g)+64))
	d = *(*int32)(unsafe.Add(a, uint32(f)+8))
	iw = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ix = int32(*(*uint8)(unsafe.Add(a, uint32(g)+68)))
	p = iw + ix*48 + 8
	iy = *(*int32)(unsafe.Add(a, uint32(p)+8))
	iz = *(*int32)(unsafe.Add(a, uint32(iy)))
	*(*int32)(unsafe.Add(a, uint32(k))) = iz
	m.StepsLeft = b - 1
	Fn16872(m, f, 1, 8510937, k)
	a = m.M
	b = m.StepsLeft
	iA = m.ExcPending
	if iA != 0 {
		goto a
	}
	if 0 < aK {
		goto bB
	}
	eZ = eW
bC:
	bI = 0
	iU = int32(*(*uint8)(unsafe.Add(a, uint32(p)+12)))
	if iU&64 != 0 {
		B = bI
		goto i
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if d4 <= 0 {
		B = bI
		goto i
	}
	kW = *(*int64)(unsafe.Add(a, uint32(iv)+8))
	bJ = d4
	d5 = 0
	bK = 40
	P = bI
bD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iV = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	aO = iV + bK
	iW = int32(*(*uint16)(unsafe.Add(a, uint32(aO-30))))
	if iW&32770 != 0 {
		goto bE
	}
bF:
	kX = *(*int64)(unsafe.Add(a, uint32(aO)))
	if kX&(kW|eZ^-1) != 0 {
		aP = bJ
		aQ = P
		goto B
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(aO-40)))
	iY = int32(*(*uint8)(unsafe.Add(a, uint32(d6)+4)))
	if iY&3 != 0 {
		aP = bJ
		aQ = P
		goto B
	}
	iZ = *(*int32)(unsafe.Add(a, uint32(f)))
	d7 = 0
	m.StepsLeft = b - 1
	i0 = Fn16828(m, iZ, d6, d7, d7)
	a = m.M
	b = m.StepsLeft
	i1 = m.ExcPending
	if i1 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	i2 = Fn16785(m, f, P, i0)
	a = m.M
	b = m.StepsLeft
	i3 = m.ExcPending
	if i3 != 0 {
		goto a
	}
	i4 = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	aP = i4
	aQ = i2
B:
	d8 = d5 + 1
	if d8 < aP {
		bJ = aP
		d5 = d8
		bK = bK + 48
		P = aQ
		goto bD
	}
	B = aQ
i:
	bL = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if bL == 0 {
		goto C
	}
	bM = *(*int32)(unsafe.Add(a, uint32(d)+108))
	i5 = *(*int32)(unsafe.Add(a, uint32(d)+112))
	if i5 <= bM {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = bM + 1
	i8 = *(*int32)(unsafe.Add(a, uint32(d)+104))
	aR = i8 + bM*20
	*(*int32)(unsafe.Add(a, uint32(aR)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(aR)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(aR)+4)) = bL
	*(*int32)(unsafe.Add(a, uint32(aR))) = 138
C:
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 4294967297
	kY = *(*int64)(unsafe.Add(a, uint32(p)+8))
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = kY
	kZ = *(*int64)(unsafe.Add(a, uint32(p)+16))
	*(*int64)(unsafe.Add(a, uint32(k)+32)) = kZ
	k0 = *(*int64)(unsafe.Add(a, uint32(p)+24))
	*(*int64)(unsafe.Add(a, uint32(k)+40)) = k0
	k1 = *(*int64)(unsafe.Add(a, uint32(p)+32))
	*(*int64)(unsafe.Add(a, uint32(k)+48)) = k1
	k2 = *(*int64)(unsafe.Add(a, uint32(p)+40))
	*(*int64)(unsafe.Add(a, uint32(k)+56)) = k2
	k3 = *(*int64)(unsafe.Add(a, uint32(p)))
	i9 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+23)))
	ja = i9 + 1
	*(*uint8)(unsafe.Add(a, uint32(f)+23)) = uint8(ja)
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = k3
	Q = 0
	*(*uint8)(unsafe.Add(a, uint32(k)+28)) = uint8(Q)
	m.StepsLeft = b - 1
	bN = Fn16875(m, f, dV+-56, B, Q, Q, Q, 4096, Q)
	a = m.M
	b = m.StepsLeft
	jb = m.ExcPending
	if jb != 0 {
		goto a
	}
	if bN != 0 {
		goto bH
	}
bI:
	if B != 0 {
		goto bJ
	}
bK:
	ep = *(*int32)(unsafe.Add(a, uint32(f)+252))
	if ep != 0 {
		goto bL
	}
	es = 0
bM:
	*(*int32)(unsafe.Add(a, uint32(f)+252)) = es
	jV = int32(*(*uint8)(unsafe.Add(a, uint32(f)+23)))
	jW = jV - 1
	*(*uint8)(unsafe.Add(a, uint32(f)+23)) = uint8(jW)
bN:
	m.G0 = k - -64
	jX = int32(*(*uint8)(unsafe.Add(a, uint32(y)+41)))
	if jX&2 == 0 {
		goto b
	}
	jY = *(*int32)(unsafe.Add(a, uint32(y)+32))
	jZ = int32(*(*uint8)(unsafe.Add(a, uint32(jY)+56)))
	if jZ&8 == 0 {
		goto b
	}
	et = *(*int32)(unsafe.Add(a, uint32(h)+80))
	if et == 0 {
		goto b
	}
	j0 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aX = et
bO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j1 = *(*int32)(unsafe.Add(a, uint32(aX)+8))
	if j0 == j1 {
		goto bP
	}
bQ:
	eu = *(*int32)(unsafe.Add(a, uint32(aX)+20))
	if eu != 0 {
		aX = eu
		goto bO
	}
	goto b
bA:
	m.StepsLeft = b - 1
	Fn16295(m, f, 8502815, 0)
	a = m.M
	b = m.StepsLeft
	iu = m.ExcPending
	if iu != 0 {
		goto a
	}
	goto bN
bB:
	dW = aK
	A = l0 + 848
	eX = eW
bR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iB = *(*int32)(unsafe.Add(a, uint32(A)))
	kV = *(*int64)(unsafe.Add(a, uint32(iB)+8))
	iC = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	iD = int32(*(*uint8)(unsafe.Add(a, uint32(A-20))))
	dX = iC + iD*48
	iE = int32(*(*uint8)(unsafe.Add(a, uint32(dX)+21)))
	if iE&64 == 0 {
		goto D
	}
	dY = *(*int32)(unsafe.Add(a, uint32(dX+8)+44))
	bD = *(*int32)(unsafe.Add(a, uint32(dY)+12))
	iF = *(*int32)(unsafe.Add(a, uint32(dY)))
	iG = *(*int32)(unsafe.Add(a, uint32(iF)+20))
	iH = *(*int32)(unsafe.Add(a, uint32(iG)))
	dZ = bD + iH - 1
	bE = *(*int32)(unsafe.Add(a, uint32(d)+108))
	iI = *(*int32)(unsafe.Add(a, uint32(d)+112))
	if iI <= bE {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = bE + 1
	iL = *(*int32)(unsafe.Add(a, uint32(d)+104))
	aL = iL + bE*20
	*(*int32)(unsafe.Add(a, uint32(aL)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(aL)+12)) = dZ
	*(*int32)(unsafe.Add(a, uint32(aL)+8)) = bD
	*(*int64)(unsafe.Add(a, uint32(aL))) = 76
D:
	d0 = *(*int32)(unsafe.Add(a, uint32(A-84)))
	bF = *(*int32)(unsafe.Add(a, uint32(d)+108))
	iM = *(*int32)(unsafe.Add(a, uint32(d)+112))
	if iM <= bF {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = bF + 1
	iP = *(*int32)(unsafe.Add(a, uint32(d)+104))
	aM = iP + bF*20
	*(*int32)(unsafe.Add(a, uint32(aM)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(aM)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(aM)+4)) = d0
	*(*int32)(unsafe.Add(a, uint32(aM))) = 138
bU:
	bG = *(*int32)(unsafe.Add(a, uint32(A-80)))
	if bG == 0 {
		goto E
	}
	bH = *(*int32)(unsafe.Add(a, uint32(d)+108))
	iQ = *(*int32)(unsafe.Add(a, uint32(d)+112))
	if iQ <= bH {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = bH + 1
	iT = *(*int32)(unsafe.Add(a, uint32(d)+104))
	aN = iT + bH*20
	*(*int32)(unsafe.Add(a, uint32(aN)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(aN)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(aN)+4)) = bG
	*(*int32)(unsafe.Add(a, uint32(aN))) = 138
E:
	eY = eX | kV
	d3 = dW - 1
	if d3 != 0 {
		dW = d3
		A = A + 104
		eX = eY
		goto bR
	}
	eZ = eY
	goto bC
bS:
	m.StepsLeft = b - 1
	iJ = Fn16410(m, d, 76, 0, bD, dZ)
	a = m.M
	b = m.StepsLeft
	iK = m.ExcPending
	if iK != 0 {
		goto a
	}
	goto D
bT:
	d1 = 0
	m.StepsLeft = b - 1
	iN = Fn16410(m, d, 138, d0, d1, d1)
	a = m.M
	b = m.StepsLeft
	iO = m.ExcPending
	if iO != 0 {
		goto a
	}
	goto bU
bV:
	d2 = 0
	m.StepsLeft = b - 1
	iR = Fn16410(m, d, 138, bG, d2, d2)
	a = m.M
	b = m.StepsLeft
	iS = m.ExcPending
	if iS != 0 {
		goto a
	}
	goto E
bE:
	iX = int32(*(*uint16)(unsafe.Add(a, uint32(aO-28))))
	if iX != 8192 {
		B = P
		goto i
	}
	goto bF
bG:
	d9 = 0
	m.StepsLeft = b - 1
	i6 = Fn16410(m, d, 138, bL, d9, d9)
	a = m.M
	b = m.StepsLeft
	i7 = m.ExcPending
	if i7 != 0 {
		goto a
	}
	goto C
bH:
	ea = *(*int32)(unsafe.Add(a, uint32(f)+48))
	i = ea + 1
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = i
	bO = *(*int32)(unsafe.Add(a, uint32(g)+4))
	eb = *(*int32)(unsafe.Add(a, uint32(bN)+28))
	bP = *(*int32)(unsafe.Add(a, uint32(p)+8))
	jc = int32(*(*uint8)(unsafe.Add(a, uint32(bP)+28)))
	if jc&128 == 0 {
		goto bW
	}
	ee = bP + 8
bX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aS = *(*int32)(unsafe.Add(a, uint32(ee)))
	jh = int32(*(*uint16)(unsafe.Add(a, uint32(aS)+55)))
	if jh&3 != 2 {
		ee = aS + 20
		goto bX
	}
	aT = int32(*(*uint16)(unsafe.Add(a, uint32(aS)+50)))
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = ea + aT
	if aT == 0 {
		goto bY
	}
	bR = 0
	bS = i
bZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ji = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	jj = int32(*(*int16)(unsafe.Add(a, uint32(ji+bR))))
	m.StepsLeft = b - 1
	Fn16916(m, d, bP, bO, jj, bS)
	a = m.M
	b = m.StepsLeft
	jk = m.ExcPending
	if jk != 0 {
		goto a
	}
	ef = bR + 2
	if aT<<1 != ef {
		bR = ef
		bS = bS + 1
		goto bZ
	}
	j = aT
j:
	bT = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if bT == 0 {
		goto F
	}
	aU = *(*int32)(unsafe.Add(a, uint32(d)+108))
	eg = aU + 2
	jl = *(*int32)(unsafe.Add(a, uint32(d)+112))
	if jl <= aU {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = aU + 1
	jo = *(*int32)(unsafe.Add(a, uint32(d)+104))
	S = jo + aU*20
	*(*int32)(unsafe.Add(a, uint32(S)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = eg
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = bT
	*(*int32)(unsafe.Add(a, uint32(S))) = 64833
F:
	eh = *(*int32)(unsafe.Add(a, uint32(z)))
	bU = *(*int32)(unsafe.Add(a, uint32(d)+108))
	jp = *(*int32)(unsafe.Add(a, uint32(d)+112))
	if jp <= bU {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = bU + 1
	js = *(*int32)(unsafe.Add(a, uint32(d)+104))
	T = js + bU*20
	*(*int32)(unsafe.Add(a, uint32(T)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = eb
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = eh
	*(*int32)(unsafe.Add(a, uint32(T))) = 64796
b2:
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(f)+19)))
	if ei == 0 {
		goto b3
	}
	ek = ei - 1
	*(*uint8)(unsafe.Add(a, uint32(f)+19)) = uint8(ek)
	ju = *(*int32)(unsafe.Add(a, uint32(f+ek&255<<2)+132))
	v = ju
b4:
	bV = *(*int32)(unsafe.Add(a, uint32(d)+108))
	jv = *(*int32)(unsafe.Add(a, uint32(d)+112))
	if jv <= bV {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = bV + 1
	jy = *(*int32)(unsafe.Add(a, uint32(d)+104))
	U = jy + bV*20
	*(*int32)(unsafe.Add(a, uint32(U)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(U))) = 98
b6:
	el = *(*int32)(unsafe.Add(a, uint32(z)))
	bW = *(*int32)(unsafe.Add(a, uint32(d)+108))
	jz = *(*int32)(unsafe.Add(a, uint32(d)+112))
	if jz <= bW {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = bW + 1
	jC = *(*int32)(unsafe.Add(a, uint32(d)+104))
	V = jC + bW*20
	*(*int32)(unsafe.Add(a, uint32(V)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = el
	*(*int32)(unsafe.Add(a, uint32(V))) = 64908
b8:
	if v == 0 {
		goto G
	}
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(f)+19)))
	if 7 < uint32(bX) {
		goto G
	}
	jD = bX + 1
	*(*uint8)(unsafe.Add(a, uint32(f)+19)) = uint8(jD)
	*(*int32)(unsafe.Add(a, uint32(f+bX<<2)+132)) = v
G:
	aV = *(*int32)(unsafe.Add(a, uint32(d)+108))
	bY = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if bY == 0 {
		X = aV
		goto H
	}
	jE = *(*int32)(unsafe.Add(a, uint32(d)+112))
	if jE <= aV {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = aV + 1
	jH = *(*int32)(unsafe.Add(a, uint32(d)+104))
	W = jH + aV*20
	*(*int32)(unsafe.Add(a, uint32(W)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = bY
	*(*int32)(unsafe.Add(a, uint32(W))) = 64955
ca:
	aW = *(*int32)(unsafe.Add(a, uint32(d)+108))
	if aW <= 0 {
		X = aW
		goto H
	}
	jI = *(*int32)(unsafe.Add(a, uint32(d)+104))
	jJ = 16
	*(*uint16)(unsafe.Add(a, uint32(jI+aW*20-18))) = uint16(jJ)
	X = aW
H:
	em = *(*int32)(unsafe.Add(a, uint32(z)+12))
	en = *(*int32)(unsafe.Add(a, uint32(z)+8))
	jK = *(*int32)(unsafe.Add(a, uint32(d)+112))
	if jK <= X {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = X + 1
	jN = *(*int32)(unsafe.Add(a, uint32(d)+104))
	Y = jN + X*20
	eo = 0
	*(*int32)(unsafe.Add(a, uint32(Y)+16)) = eo
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = eo
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = em
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = en
	*(*int32)(unsafe.Add(a, uint32(Y))) = 10
cc:
	m.StepsLeft = b - 1
	Fn16886(m, bN)
	a = m.M
	b = m.StepsLeft
	jO = m.ExcPending
	if jO != 0 {
		goto a
	}
	goto bI
bW:
	bQ = *(*int32)(unsafe.Add(a, uint32(d)+108))
	jd = *(*int32)(unsafe.Add(a, uint32(d)+112))
	if !(jd <= bQ) {
		ec = 1
		*(*int32)(unsafe.Add(a, uint32(d)+108)) = bQ + ec
		jg = *(*int32)(unsafe.Add(a, uint32(d)+104))
		R = jg + bQ*20
		ed = 0
		*(*int32)(unsafe.Add(a, uint32(R)+16)) = ed
		*(*int32)(unsafe.Add(a, uint32(R)+12)) = ed
		*(*int32)(unsafe.Add(a, uint32(R)+8)) = i
		*(*int32)(unsafe.Add(a, uint32(R)+4)) = bO
		*(*int32)(unsafe.Add(a, uint32(R))) = 136
		j = ec
		goto j
	}
	m.StepsLeft = b - 1
	je = Fn16410(m, d, 136, bO, i, 0)
	a = m.M
	b = m.StepsLeft
	jf = m.ExcPending
	if jf != 0 {
		goto a
	}
	j = 1
	goto j
bY:
	j = 0
	goto j
b0:
	m.StepsLeft = b - 1
	jm = Fn16398(m, d, 65, bT, eg, i, j)
	a = m.M
	b = m.StepsLeft
	jn = m.ExcPending
	if jn != 0 {
		goto a
	}
	goto F
b1:
	m.StepsLeft = b - 1
	jq = Fn16398(m, d, 28, eh, eb, i, j)
	a = m.M
	b = m.StepsLeft
	jr = m.ExcPending
	if jr != 0 {
		goto a
	}
	goto b2
b3:
	jt = *(*int32)(unsafe.Add(a, uint32(f)+48))
	ej = jt + 1
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = ej
	v = ej
	goto b4
b5:
	m.StepsLeft = b - 1
	jw = Fn16410(m, d, 98, i, j, v)
	a = m.M
	b = m.StepsLeft
	jx = m.ExcPending
	if jx != 0 {
		goto a
	}
	goto b6
b7:
	m.StepsLeft = b - 1
	jA = Fn16398(m, d, 140, el, v, i, j)
	a = m.M
	b = m.StepsLeft
	jB = m.ExcPending
	if jB != 0 {
		goto a
	}
	goto b8
b9:
	m.StepsLeft = b - 1
	jF = Fn16398(m, d, 187, bY, 0, i, j)
	a = m.M
	b = m.StepsLeft
	jG = m.ExcPending
	if jG != 0 {
		goto a
	}
	goto ca
cb:
	m.StepsLeft = b - 1
	jL = Fn16410(m, d, 10, en, em, 0)
	a = m.M
	b = m.StepsLeft
	jM = m.ExcPending
	if jM != 0 {
		goto a
	}
	goto cc
bJ:
	jP = *(*int32)(unsafe.Add(a, uint32(f)))
	m.StepsLeft = b - 1
	Fn16239(m, jP, B)
	a = m.M
	b = m.StepsLeft
	jQ = m.ExcPending
	if jQ != 0 {
		goto a
	}
	goto bK
bL:
	eq = *(*int32)(unsafe.Add(a, uint32(f)+8))
	jR = *(*int32)(unsafe.Add(a, uint32(eq)))
	jS = int32(*(*uint8)(unsafe.Add(a, uint32(jR)+83)))
	if jS != 0 {
		goto cd
	}
	jT = *(*int32)(unsafe.Add(a, uint32(eq)+104))
	er = jT + ep*20
ce:
	jU = *(*int32)(unsafe.Add(a, uint32(er)+8))
	es = jU
	goto bM
cd:
	er = 13710664
	goto ce
bP:
	*(*int64)(unsafe.Add(a, uint32(aX)+4)) = -1
	goto bQ
aB:
	b0 = *(*int32)(unsafe.Add(a, uint32(g)+40))
	b1 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	j4 = *(*int32)(unsafe.Add(a, uint32(b1)))
	j5 = int32(*(*uint8)(unsafe.Add(a, uint32(j4)+83)))
	if j5 == 0 {
		goto cf
	}
	ev = 13710664
cg:
	j7 = *(*int32)(unsafe.Add(a, uint32(h)))
	j8 = int32(*(*uint8)(unsafe.Add(a, uint32(j7)+83)))
	if j8 != 0 {
		goto b
	}
	ew = *(*int32)(unsafe.Add(a, uint32(b1)+108))
	if ew <= b0 {
		goto b
	}
	j9 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ka = *(*int32)(unsafe.Add(a, uint32(bZ)+44))
	kb = *(*int32)(unsafe.Add(a, uint32(ka)+12))
	ex = ew - b0
	q = ev
ch:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b2 = q + 4
	kc = *(*int32)(unsafe.Add(a, uint32(b2)))
	if kc != j9 {
		goto k
	}
	ey = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if ey != 136 {
		goto ci
	}
	kg = 127
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(kg)
	*(*int32)(unsafe.Add(a, uint32(b2))) = 0
k:
	eC = ex - 1
	if eC != 0 {
		ex = eC
		q = q + 20
		goto ch
	}
	goto b
cf:
	j6 = *(*int32)(unsafe.Add(a, uint32(b1)+104))
	ev = j6 + b0*20
	goto cg
ci:
	if ey != 95 {
		goto k
	}
	kd = 81
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(kd)
	ez = 2
	*(*uint16)(unsafe.Add(a, uint32(q+ez))) = uint16(ez)
	eA = q + 8
	ke = *(*int32)(unsafe.Add(a, uint32(eA)))
	eB = q + 12
	kf = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = kf
	*(*int32)(unsafe.Add(a, uint32(eB))) = 0
	*(*int32)(unsafe.Add(a, uint32(b2))) = kb + ke
	goto k
aC:
	eE = y + 32
	goto aD
aF:
	*(*int64)(unsafe.Add(a, uint32(aY)+4)) = -1
	goto aG
aH:
	ks = *(*int32)(unsafe.Add(a, uint32(c)+104))
	b5 = ks + eH*20
	goto aI
cj:
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = cd
	kJ = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = kJ
	goto d
aK:
	if b6 == 136 {
		kG = 144
		*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(kG)
		kH = *(*int32)(unsafe.Add(a, uint32(g)+8))
		*(*int32)(unsafe.Add(a, uint32(o)+4)) = kH
		goto d
	}
	if b6 != 95 {
		goto d
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	eI = *(*int32)(unsafe.Add(a, uint32(b3)+28))
	if eI&128 != 0 {
		goto ck
	}
	eK = 0
	eL = base.I32_extend16_s(b7)
	if base.B2i32(eI&32 == eK)|base.B2i32(eL < eK) != 0 {
		cb = eL
		goto I
	}
	ky = *(*int32)(unsafe.Add(a, uint32(b3)+4))
	eM = b7
	b9 = ky + 10
	eN = -1
cl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kz = int32(*(*uint16)(unsafe.Add(a, uint32(b9))))
	eO = 1
	eP = eN + eO
	ca = int32(uint32(kz)>>5)&eO + eM
	if eP < base.I32_extend16_s(ca) {
		eM = ca
		b9 = b9 + 12
		eN = eP
		goto cl
	}
	cb = ca
I:
	eQ = int32(*(*uint16)(unsafe.Add(a, uint32(Z)+52)))
	if eQ != 0 {
		goto cm
	}
cn:
	ce = *(*int32)(unsafe.Add(a, uint32(y)+40))
	if ce&67108928 == 0 {
		goto d
	}
	if ce&64 != 0 {
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(y)+40)) = ce & -67108929
	kD = *(*int32)(unsafe.Add(a, uint32(g)+40))
	kE = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+40)))
	m.StepsLeft = b - 1
	Fn17061(m, h, kD-1, a1, g, kE)
	a = m.M
	b = m.StepsLeft
	kF = m.ExcPending
	if kF != 0 {
		goto a
	}
	goto d
ck:
	eJ = b3 + 8
cp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(eJ)))
	kv = int32(*(*uint16)(unsafe.Add(a, uint32(b8)+55)))
	if kv&3 != 2 {
		eJ = b8 + 20
		goto cp
	}
	kw = *(*int32)(unsafe.Add(a, uint32(b8)+4))
	kx = int32(*(*uint16)(unsafe.Add(a, uint32(kw+b7<<1))))
	cb = kx
	goto I
cm:
	kA = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	cc = kA
	cd = 0
cq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kB = int32(*(*uint16)(unsafe.Add(a, uint32(cc))))
	if cb&65535 == kB {
		goto cj
	}
	eR = cd + 1
	if eQ != eR {
		cc = cc + 2
		cd = eR
		goto cq
	}
	goto cn
co:
	m.StepsLeft = b - 1
	Fn16295(m, h, 8522828, 0)
	a = m.M
	b = m.StepsLeft
	kC = m.ExcPending
	if kC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 2
	goto d
aL:
	m.StepsLeft = b - 1
	Fn16954(m, aZ, c, eU)
	a = m.M
	b = m.StepsLeft
	kO = m.ExcPending
	if kO != 0 {
		goto a
	}
	goto u
	goto u
}
