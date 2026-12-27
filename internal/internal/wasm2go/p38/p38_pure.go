package p38

import (
	base "github.com/syumai/go-php/internal/internal/wasm2go/base"
	_ "github.com/syumai/go-php/internal/internal/wasm2go/p32"
	"unsafe"
)

func Fn1210(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aQ, c, aR, aS, aT, T, aU, aV, aW, e, aX, aY, aZ, a0, a1, a2 int32
	var U, a3, a4, u, a5, a6, a7, a8, a9, B, ba, bb, bc, bd, be, bf int32
	var bg, bh, V, bi, d, v, bj, C, p, bk, bl, w, bm, bn, bo, bp int32
	var bq, W, X, br, bs, bt, bu, Y, bv, bw, bx, by, bz, D, bA, bB int32
	var bC, Z, bD, x, bE, bF, bG, g, bH, bI, bJ, bK, bL, bM, bN, bO int32
	var bP, bQ, bR, bS, bT, bU, bV, bW, bX, h, bY, bZ, b0, b1, b2, b3 int32
	var b4, b5, b6, b7, b8, b9, ca, aa, cb, cc, cd, ce, cf, cg, ch, ab int32
	var ci, cj, ck, cl, cm, cn, ac, co, ad, ae, af, ag, ah, cp, cq, cr int32
	var cs, ct, cu, i, ai, q, r, aj, cv, cw, cx, j, cy, cz, cA, cB int32
	var cC, cD, cE, cF, cG, ak, cH, cI, cJ, cK, cL, al, cM, cN, cO, cP int32
	var cQ, E, cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0, c1, k, c2, c3 int32
	var c4, c5, c6, F, c7, c8, c9, da, db, dc, G, dd, de, df, dg, dh int32
	var di, y, dj, dk, dl, dm, dn, do, dp, dq, dr, ds, s, H, am, dt int32
	var du, dv, an, ao, ap, l, t, aq, ar, as, I, z, at, au, av, dw int32
	var dx, aw, dy, ax, ay, az, dz, aA, dA, aB, n, J, dB, K, dC, dD int32
	var o, dE, dF, dG, dH, dI, dJ, dK, dL, dM, dN, dO, dP, dQ, dR, dS int32
	var aC, dT, dU, dV, dW, dX, dY, dZ, d0, d1 int32
	var d2, aD, aE, A, d3, d4, aF, d5, d6, L, N, d7, d8, d9, ea, eb int64
	var O, aG, aH, aI, aJ, aK, aL, ec, aM, aN, aO, ed, f, ee, P, ef int64
	var eg, eh, aP, ei, ej, ek, Q, el, em, en, R, eo, ep, eq, er, S int64
	var es, et, eu int64
	_, _, _, _, _, _ = bT, cg, ct, cY, dr, dZ
	aQ = m.G0
	c = aQ - 192
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = -2147483648
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = 2147483647
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	aT = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aT
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 188
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 164
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c + 160
	if aS == 8 {
		goto h
	}
	T = 0
i:
	m.StepsLeft = b - 1
	aU = Fn711(m, aR, T, 8598484, c)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if aU == -1 {
		goto b
	}
	aW = *(*int32)(unsafe.Add(a, uint32(c)+188))
	e = *(*int32)(unsafe.Add(a, uint32(aW)))
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(e-24))))
	if aX == 0 {
		goto j
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(e-20)))
	if a0 != 3 {
		goto k
	}
	m.StepsLeft = b - 1
	a1 = Fn4540(m)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = a1
	U = *(*int32)(unsafe.Add(a, uint32(c)+164))
	if U == -2147483648 {
		goto l
	}
	d = e - 16
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	aD = *(*int64)(unsafe.Add(a, uint32(v)+56))
	if base.B2i32(aD == 0) == 0 {
		goto m
	}
	m.StepsLeft = b - 1
	bW = Fn4540(m)
	a = m.M
	b = m.StepsLeft
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+176)) = 775
	*(*int32)(unsafe.Add(a, uint32(c)+168)) = bW
	h = c + 168
	bY = *(*int32)(unsafe.Add(a, uint32(c)+164))
	m.StepsLeft = b - 1
	Fn722(m, h, 8469399, 2, bY)
	a = m.M
	b = m.StepsLeft
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	d6 = int64(*(*int32)(unsafe.Add(a, uint32(c)+164)))
	m.StepsLeft = b - 1
	b0 = Fn1112(m, 8804242, 13, d6, 0)
	a = m.M
	b = m.StepsLeft
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn726(m, h, 8669858, 4, b0)
	a = m.M
	b = m.StepsLeft
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(d)))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)+88))
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	m.StepsLeft = b - 1
	Fn722(m, h, 8449684, 6, b5)
	a = m.M
	b = m.StepsLeft
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(d)))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)+88))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)+4))
	m.StepsLeft = b - 1
	Fn724(m, h, 8427150, 5, base.B2i32(b9 != 0))
	a = m.M
	b = m.StepsLeft
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	cb = *(*int32)(unsafe.Add(a, uint32(aa)+92))
	cc = *(*int32)(unsafe.Add(a, uint32(aa)+88))
	cd = *(*int32)(unsafe.Add(a, uint32(cc)+8))
	m.StepsLeft = b - 1
	Fn727(m, h, 8541016, 4, cb+cd)
	a = m.M
	b = m.StepsLeft
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	cf = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	cg = Fn4586(m, cf, h)
	a = m.M
	b = m.StepsLeft
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
c:
	s = e - 16
	H = *(*int32)(unsafe.Add(a, uint32(s)))
	am = *(*int32)(unsafe.Add(a, uint32(H)+140))
	if am == 0 {
		goto b
	}
	dt = *(*int32)(unsafe.Add(a, uint32(am)+36))
	if dt == 0 {
		goto b
	}
	du = *(*int32)(unsafe.Add(a, uint32(H)+80))
	dv = *(*int32)(unsafe.Add(a, uint32(H)+56))
	O = *(*int64)(unsafe.Add(a, uint32(du+dv<<3-8)))
	aG = int64(*(*int32)(unsafe.Add(a, uint32(c)+164)))
	an = c + 128
	ao = c + 120
	aH = 86400
	aI = base.I64_div_s(aG, aH)
	m.StepsLeft = b - 1
	Fn955(m, (aG-aI*aH)>>63+aI, c+152, an, ao)
	a = m.M
	b = m.StepsLeft
	aJ = 86400
	aK = base.I64_div_s(O, aJ)
	m.StepsLeft = b - 1
	Fn955(m, (O-aK*aJ)>>63+aK, c+144, an, ao)
	a = m.M
	b = m.StepsLeft
	aL = *(*int64)(unsafe.Add(a, uint32(c)+152))
	ec = *(*int64)(unsafe.Add(a, uint32(c)+144))
	if ec < aL {
		goto n
	}
o:
	aM = int64(*(*int32)(unsafe.Add(a, uint32(c)+160)))
	aN = 86400
	aO = base.I64_div_s(aM, aN)
	m.StepsLeft = b - 1
	Fn955(m, (aM-aO*aN)>>63+aO, c+136, c+128, c+120)
	a = m.M
	b = m.StepsLeft
	ed = *(*int64)(unsafe.Add(a, uint32(c)+144))
	f = ed
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ee = *(*int64)(unsafe.Add(a, uint32(c)+136))
	if ee < f {
		goto b
	}
	ap = 0
	l = c + 16
	base.MemoryFill(m, l, ap, int32(104))
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	aq = c + 24
	ar = *(*int32)(unsafe.Add(a, uint32(l)))
	as = ar << 3
	I = aq + as
	P = f - 1
	ef = base.I64_div_s(P, int64(4))
	eg = base.I64_div_s(P, int64(-100))
	eh = base.I64_div_s(P, int64(400))
	aP = (f*365+ef+eg+eh)*86400 - 62167132800
	z = *(*int32)(unsafe.Add(a, uint32(t)+140))
	at = *(*int32)(unsafe.Add(a, uint32(z)+32))
	m.StepsLeft = b - 1
	ei = Fn944(m, at, f)
	a = m.M
	b = m.StepsLeft
	ej = int64(*(*int32)(unsafe.Add(a, uint32(at)+16)))
	ek = *(*int64)(unsafe.Add(a, uint32(z)+8))
	Q = aP + ei + ej - ek
	au = *(*int32)(unsafe.Add(a, uint32(z)+36))
	m.StepsLeft = b - 1
	el = Fn944(m, au, f)
	a = m.M
	b = m.StepsLeft
	em = int64(*(*int32)(unsafe.Add(a, uint32(au)+16)))
	en = *(*int64)(unsafe.Add(a, uint32(z)+24))
	R = el + aP + em - en
	if Q < R {
		goto q
	}
	aw = 8
	*(*int64)(unsafe.Add(a, uint32(I+aw))) = Q
	dy = *(*int32)(unsafe.Add(a, uint32(l)))
	ax = 3
	ay = dy << (uint(ax) % 32)
	*(*int64)(unsafe.Add(a, uint32(aq+ay))) = R
	az = c + 72
	dz = *(*int32)(unsafe.Add(a, uint32(t)+140))
	eq = int64(*(*int32)(unsafe.Add(a, uint32(dz)+44)))
	*(*int64)(unsafe.Add(a, uint32(ay+az+aw))) = eq
	aA = *(*int32)(unsafe.Add(a, uint32(l)))
	dA = *(*int32)(unsafe.Add(a, uint32(t)+140))
	er = int64(*(*int32)(unsafe.Add(a, uint32(dA)+40)))
	*(*int64)(unsafe.Add(a, uint32(az+aA<<(uint(ax)%32)))) = er
	aB = aA
r:
	*(*int32)(unsafe.Add(a, uint32(l))) = aB + 2
	n = c + 72
	J = ap
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dB = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if uint32(J) < uint32(dB) {
		goto t
	}
	f = f + 1
	goto p
b:
	m.G0 = c + 192
	m.StepsLeft = b
	return
h:
	T = l0 + 16
	goto i
a:
	m.StepsLeft = b
	return
j:
	aY = *(*int32)(unsafe.Add(a, uint32(e)+16))
	m.StepsLeft = b - 1
	Fn1138(m, aY)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	goto b
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
d:
	m.StepsLeft = b - 1
	c0 = Fn4540(m)
	a = m.M
	b = m.StepsLeft
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+176)) = 775
	*(*int32)(unsafe.Add(a, uint32(c)+168)) = c0
	k = c + 168
	c2 = *(*int32)(unsafe.Add(a, uint32(c)+164))
	m.StepsLeft = b - 1
	Fn722(m, k, 8469399, 2, c2)
	a = m.M
	b = m.StepsLeft
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	eb = int64(*(*int32)(unsafe.Add(a, uint32(c)+164)))
	m.StepsLeft = b - 1
	c4 = Fn1112(m, 8804242, 13, eb, 0)
	a = m.M
	b = m.StepsLeft
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn726(m, k, 8669858, 4, c4)
	a = m.M
	b = m.StepsLeft
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	c7 = *(*int32)(unsafe.Add(a, uint32(F)+88))
	c8 = *(*int32)(unsafe.Add(a, uint32(F)+84))
	c9 = *(*int32)(unsafe.Add(a, uint32(F)+56))
	da = int32(*(*uint8)(unsafe.Add(a, uint32(c8+c9-1))))
	db = *(*int32)(unsafe.Add(a, uint32(c7+da*20)))
	m.StepsLeft = b - 1
	Fn722(m, k, 8449684, 6, db)
	a = m.M
	b = m.StepsLeft
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(d)))
	dd = *(*int32)(unsafe.Add(a, uint32(G)+88))
	de = *(*int32)(unsafe.Add(a, uint32(G)+84))
	df = *(*int32)(unsafe.Add(a, uint32(G)+56))
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(de+df-1))))
	dh = *(*int32)(unsafe.Add(a, uint32(dd+dg*20)+4))
	m.StepsLeft = b - 1
	Fn724(m, k, 8427150, 5, base.B2i32(dh != 0))
	a = m.M
	b = m.StepsLeft
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	dj = *(*int32)(unsafe.Add(a, uint32(y)+92))
	dk = *(*int32)(unsafe.Add(a, uint32(y)+88))
	dl = *(*int32)(unsafe.Add(a, uint32(y)+84))
	dm = *(*int32)(unsafe.Add(a, uint32(y)+56))
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(dl+dm-1))))
	do = *(*int32)(unsafe.Add(a, uint32(dk+dn*20)+8))
	m.StepsLeft = b - 1
	Fn727(m, k, 8541016, 4, dj+do)
	a = m.M
	b = m.StepsLeft
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	dq = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	dr = Fn4586(m, dq, k)
	a = m.M
	b = m.StepsLeft
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	goto c
e:
	ah = c + 168
	cp = *(*int32)(unsafe.Add(a, uint32(af)))
	cq = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	m.StepsLeft = b - 1
	Fn727(m, ah, 8541016, 4, cp+cq)
	a = m.M
	b = m.StepsLeft
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	cs = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	ct = Fn4586(m, cs, ah)
	a = m.M
	b = m.StepsLeft
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	i = e - 16
	ai = base.I32_wrap_i64(L)
	q = ai
	r = ai << 3
	N = L
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aj = *(*int32)(unsafe.Add(a, uint32(i)))
	d7 = *(*int64)(unsafe.Add(a, uint32(aj)+56))
	if uint64(d7) <= uint64(N) {
		goto c
	}
	cv = *(*int32)(unsafe.Add(a, uint32(aj)+80))
	d8 = *(*int64)(unsafe.Add(a, uint32(cv+r)))
	d9 = int64(*(*int32)(unsafe.Add(a, uint32(c)+160)))
	if d9 <= d8 {
		goto b
	}
	m.StepsLeft = b - 1
	cw = Fn4540(m)
	a = m.M
	b = m.StepsLeft
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+176)) = 775
	*(*int32)(unsafe.Add(a, uint32(c)+168)) = cw
	j = c + 168
	cy = *(*int32)(unsafe.Add(a, uint32(i)))
	cz = *(*int32)(unsafe.Add(a, uint32(cy)+80))
	cA = *(*int32)(unsafe.Add(a, uint32(cz+r)))
	m.StepsLeft = b - 1
	Fn722(m, j, 8469399, 2, cA)
	a = m.M
	b = m.StepsLeft
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	cC = *(*int32)(unsafe.Add(a, uint32(i)))
	cD = *(*int32)(unsafe.Add(a, uint32(cC)+80))
	ea = *(*int64)(unsafe.Add(a, uint32(cD+r)))
	m.StepsLeft = b - 1
	cE = Fn1112(m, 8804242, 13, ea, 0)
	a = m.M
	b = m.StepsLeft
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn726(m, j, 8669858, 4, cE)
	a = m.M
	b = m.StepsLeft
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(i)))
	cH = *(*int32)(unsafe.Add(a, uint32(ak)+88))
	cI = *(*int32)(unsafe.Add(a, uint32(ak)+84))
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(cI+q))))
	cK = *(*int32)(unsafe.Add(a, uint32(cH+cJ*20)))
	m.StepsLeft = b - 1
	Fn722(m, j, 8449684, 6, cK)
	a = m.M
	b = m.StepsLeft
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(i)))
	cM = *(*int32)(unsafe.Add(a, uint32(al)+88))
	cN = *(*int32)(unsafe.Add(a, uint32(al)+84))
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(cN+q))))
	cP = *(*int32)(unsafe.Add(a, uint32(cM+cO*20)+4))
	m.StepsLeft = b - 1
	Fn724(m, j, 8427150, 5, base.B2i32(cP != 0))
	a = m.M
	b = m.StepsLeft
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(i)))
	cR = *(*int32)(unsafe.Add(a, uint32(E)+92))
	cS = *(*int32)(unsafe.Add(a, uint32(E)+88))
	cT = *(*int32)(unsafe.Add(a, uint32(E)+84))
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(cT+q))))
	cV = *(*int32)(unsafe.Add(a, uint32(cS+cU*20)+8))
	m.StepsLeft = b - 1
	Fn727(m, j, 8541016, 4, cR+cV)
	a = m.M
	b = m.StepsLeft
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	cX = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	cY = Fn4586(m, cX, j)
	a = m.M
	b = m.StepsLeft
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	q = q + 1
	r = r + 8
	N = N + 1
	goto u
f:
	af = ad
	ag = ae
	L = 0
	goto e
l:
	m.StepsLeft = b - 1
	a3 = Fn4540(m)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+176)) = 775
	*(*int32)(unsafe.Add(a, uint32(c)+168)) = a3
	u = c + 168
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+164))
	m.StepsLeft = b - 1
	Fn722(m, u, 8469399, 2, a5)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	d2 = int64(*(*int32)(unsafe.Add(a, uint32(c)+164)))
	m.StepsLeft = b - 1
	a7 = Fn1112(m, 8804242, 13, d2, 0)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn726(m, u, 8669858, 4, a7)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	B = e - 16
	ba = *(*int32)(unsafe.Add(a, uint32(B)))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+88))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	m.StepsLeft = b - 1
	Fn722(m, u, 8449684, 6, bc)
	a = m.M
	b = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	be = *(*int32)(unsafe.Add(a, uint32(B)))
	bf = *(*int32)(unsafe.Add(a, uint32(be)+88))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	m.StepsLeft = b - 1
	Fn724(m, u, 8427150, 5, base.B2i32(bg != 0))
	a = m.M
	b = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(B)))
	bi = *(*int32)(unsafe.Add(a, uint32(V)+88))
	ad = V + 92
	ae = bi
	goto f
v:
	ab = c + 168
	ci = *(*int32)(unsafe.Add(a, uint32(X)))
	m.StepsLeft = b - 1
	Fn722(m, ab, 8449684, 6, ci)
	a = m.M
	b = m.StepsLeft
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	ck = *(*int32)(unsafe.Add(a, uint32(d)))
	cl = *(*int32)(unsafe.Add(a, uint32(ck)+88))
	cm = *(*int32)(unsafe.Add(a, uint32(cl)+4))
	m.StepsLeft = b - 1
	Fn724(m, ab, 8427150, 5, base.B2i32(cm != 0))
	a = m.M
	b = m.StepsLeft
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(d)))
	co = *(*int32)(unsafe.Add(a, uint32(ac)+88))
	ad = ac + 92
	ae = co
	goto f
m:
	aE = base.I64_extend_i32_s(U)
	bj = *(*int32)(unsafe.Add(a, uint32(v)+80))
	C = bj
	p = -1
	A = 0
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d3 = *(*int64)(unsafe.Add(a, uint32(C)))
	if aE < d3 {
		goto x
	}
	aF = A + 1
	if aD != aF {
		C = C + 8
		p = p + 1
		A = aF
		goto w
	}
	Z = *(*int32)(unsafe.Add(a, uint32(v)+140))
	if Z == 0 {
		goto d
	}
	bD = *(*int32)(unsafe.Add(a, uint32(Z)+36))
	if bD == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	x = Fn953(m, aE, v)
	a = m.M
	b = m.StepsLeft
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	bF = Fn4540(m)
	a = m.M
	b = m.StepsLeft
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+176)) = 775
	*(*int32)(unsafe.Add(a, uint32(c)+168)) = bF
	g = c + 168
	bH = *(*int32)(unsafe.Add(a, uint32(c)+164))
	m.StepsLeft = b - 1
	Fn722(m, g, 8469399, 2, bH)
	a = m.M
	b = m.StepsLeft
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	d5 = int64(*(*int32)(unsafe.Add(a, uint32(c)+164)))
	m.StepsLeft = b - 1
	bJ = Fn1112(m, 8804242, 13, d5, 0)
	a = m.M
	b = m.StepsLeft
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn726(m, g, 8669858, 4, bJ)
	a = m.M
	b = m.StepsLeft
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	bM = *(*int32)(unsafe.Add(a, uint32(x)))
	m.StepsLeft = b - 1
	Fn722(m, g, 8449684, 6, bM)
	a = m.M
	b = m.StepsLeft
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	bO = *(*int32)(unsafe.Add(a, uint32(x)+8))
	m.StepsLeft = b - 1
	Fn724(m, g, 8427150, 5, base.B2i32(bO != 0))
	a = m.M
	b = m.StepsLeft
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(x)+12))
	m.StepsLeft = b - 1
	Fn727(m, g, 8541016, 4, bQ)
	a = m.M
	b = m.StepsLeft
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	bS = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	bT = Fn4586(m, bS, g)
	a = m.M
	b = m.StepsLeft
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn986(m, x)
	a = m.M
	b = m.StepsLeft
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	goto c
x:
	m.StepsLeft = b - 1
	bk = Fn4540(m)
	a = m.M
	b = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+176)) = 775
	*(*int32)(unsafe.Add(a, uint32(c)+168)) = bk
	w = c + 168
	bm = *(*int32)(unsafe.Add(a, uint32(c)+164))
	m.StepsLeft = b - 1
	Fn722(m, w, 8469399, 2, bm)
	a = m.M
	b = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	d4 = int64(*(*int32)(unsafe.Add(a, uint32(c)+164)))
	m.StepsLeft = b - 1
	bo = Fn1112(m, 8804242, 13, d4, 0)
	a = m.M
	b = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn726(m, w, 8669858, 4, bo)
	a = m.M
	b = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(d)))
	X = *(*int32)(unsafe.Add(a, uint32(W)+88))
	if A == 0 {
		goto v
	}
	br = *(*int32)(unsafe.Add(a, uint32(W)+84))
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(br+p))))
	bt = *(*int32)(unsafe.Add(a, uint32(X+bs*20)))
	m.StepsLeft = b - 1
	Fn722(m, w, 8449684, 6, bt)
	a = m.M
	b = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(d)))
	bv = *(*int32)(unsafe.Add(a, uint32(Y)+88))
	bw = *(*int32)(unsafe.Add(a, uint32(Y)+84))
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(bw+p))))
	by = *(*int32)(unsafe.Add(a, uint32(bv+bx*20)+4))
	m.StepsLeft = b - 1
	Fn724(m, w, 8427150, 5, base.B2i32(by != 0))
	a = m.M
	b = m.StepsLeft
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	bA = *(*int32)(unsafe.Add(a, uint32(D)+88))
	bB = *(*int32)(unsafe.Add(a, uint32(D)+84))
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(bB+p))))
	af = D + 92
	ag = bA + bC*20
	L = A
	goto e
n:
	*(*int64)(unsafe.Add(a, uint32(c)+144)) = aL
	goto o
q:
	*(*int64)(unsafe.Add(a, uint32(I))) = Q
	*(*int64)(unsafe.Add(a, uint32(I+8))) = R
	av = l + as
	dw = *(*int32)(unsafe.Add(a, uint32(t)+140))
	eo = int64(*(*int32)(unsafe.Add(a, uint32(dw)+44)))
	*(*int64)(unsafe.Add(a, uint32(av)+56)) = eo
	dx = *(*int32)(unsafe.Add(a, uint32(t)+140))
	ep = int64(*(*int32)(unsafe.Add(a, uint32(dx)+40)))
	*(*int64)(unsafe.Add(a, uint32(av - -64))) = ep
	aB = ar
	goto r
t:
	K = n - 48
	S = *(*int64)(unsafe.Add(a, uint32(K)))
	if S <= O {
		goto g
	}
	es = int64(*(*int32)(unsafe.Add(a, uint32(c)+164)))
	if S < es {
		goto g
	}
	et = int64(*(*int32)(unsafe.Add(a, uint32(c)+160)))
	if et < S {
		goto b
	}
	m.StepsLeft = b - 1
	dC = Fn4540(m)
	a = m.M
	b = m.StepsLeft
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+176)) = 775
	*(*int32)(unsafe.Add(a, uint32(c)+168)) = dC
	o = c + 168
	dE = *(*int32)(unsafe.Add(a, uint32(K)))
	m.StepsLeft = b - 1
	Fn722(m, o, 8469399, 2, dE)
	a = m.M
	b = m.StepsLeft
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	eu = *(*int64)(unsafe.Add(a, uint32(K)))
	m.StepsLeft = b - 1
	dG = Fn1112(m, 8804242, 13, eu, 0)
	a = m.M
	b = m.StepsLeft
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn726(m, o, 8669858, 4, dG)
	a = m.M
	b = m.StepsLeft
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(s)))
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)+88))
	dL = *(*int32)(unsafe.Add(a, uint32(n)))
	dM = *(*int32)(unsafe.Add(a, uint32(dK+dL*20)))
	m.StepsLeft = b - 1
	Fn722(m, o, 8449684, 6, dM)
	a = m.M
	b = m.StepsLeft
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	dO = *(*int32)(unsafe.Add(a, uint32(s)))
	dP = *(*int32)(unsafe.Add(a, uint32(dO)+88))
	dQ = *(*int32)(unsafe.Add(a, uint32(n)))
	dR = *(*int32)(unsafe.Add(a, uint32(dP+dQ*20)+4))
	m.StepsLeft = b - 1
	Fn724(m, o, 8427150, 5, base.B2i32(dR != 0))
	a = m.M
	b = m.StepsLeft
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(s)))
	dT = *(*int32)(unsafe.Add(a, uint32(aC)+92))
	dU = *(*int32)(unsafe.Add(a, uint32(aC)+88))
	dV = *(*int32)(unsafe.Add(a, uint32(n)))
	dW = *(*int32)(unsafe.Add(a, uint32(dU+dV*20)+8))
	m.StepsLeft = b - 1
	Fn727(m, o, 8541016, 4, dT+dW)
	a = m.M
	b = m.StepsLeft
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	dY = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	dZ = Fn4586(m, dY, o)
	a = m.M
	b = m.StepsLeft
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	d1 = *(*int32)(unsafe.Add(a, _consts[1]))
	if d1 != 0 {
		goto b
	}
g:
	n = n + 8
	J = J + 1
	goto s
}
func Fn1289(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bW, c, B, aw, ax, ay, g, e, C, D, az, E, F, aA, bX, bY int32
	var bZ, aB, b0, aC, aD, aE, b1, h, b2, u, b3, b4, aF, b5, aG, b6 int32
	var aH, b7, i, b8, v, G, aI, H, b9, I, ca, cb, aJ, cc, aK, aL int32
	var aM, aN, cd, aO, ce, J, j, cf, w, K, aP, L, cg, N, ch, ci int32
	var aQ, cj, aR, aS, aT, aU, ck, aV, cl, O, k, cm, x, P, aW, Q int32
	var cn, R, co, cp, aX, cq, aY, aZ, a0, a1, cr, a2, cs, S, l, T int32
	var a3, U, a4, ct, V, cu, cv, a5, cw, a6, a7, a8, a9, cx, W, cy int32
	var X, ba, cz, Y, cA, cB, cC, Z, bb, cD, cE, aa, n, ab, bc, ac int32
	var bd, cF, ad, cG, cH, be, cI, bf, bg, bh, bi, cJ, f, d, ae, bj int32
	var af, bk, cK, ag, cL, cM, bl, cN, bm, bn, bo, y, cO, cP, ah, o int32
	var ai, bp, aj, bq, cQ, ak, cR, cS, br, cT, bs, bt, bu, bv, cU, al int32
	var bw, am, bx, cV, an, cW, cX, by, cY, bz, bA, bB, bC, cZ, c0, ao int32
	var p, ap, bD, aq, bE, c1, ar, c2, c3, bF, c4, bG, bH, bI, bJ, c5 int32
	var as, bK, at, bL, c6, au, c7, c8, bM, c9, bN, bO, bP, da, q, db int32
	var dc, bQ, dd, r, de, df, bR, dg, s, dh, di, bS, dj, t, dk, dl int32
	var bT, dm, bU, bV, dn, z, av, do, dp, dq, dr, ds int32
	var A, dt, du, dv, dw int64
	_, _, _, _, _, _, _, _, _, _, _, _, _ = bY, b3, ca, ch, co, cu, cA, cG, cL, cR, cW, c2, c7
	bW = m.G0
	c = bW - 32
	m.G0 = c
	A = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = A
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = A
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = A
	*(*int64)(unsafe.Add(a, uint32(c))) = A
	if l4 != 0 {
		goto p
	}
	B = 13685560
q:
	aw = *(*int32)(unsafe.Add(a, uint32(B)))
	if aw == 0 {
		goto r
	}
s:
	if l4 != 0 {
		goto t
	}
	g = 13685552
u:
	if l4 != 0 {
		goto v
	}
	e = 960
w:
	C = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[2])))
	if C == 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(C)+12))
	if D == 0 {
		goto b
	}
	az = *(*int32)(unsafe.Add(a, _consts[3]))
	E = *(*int32)(unsafe.Add(a, uint32(az)+12))
	F = E + D
	if l4 != 0 {
		goto x
	}
	aA = 964
y:
	bX = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[2])))
	if uint32(bX) <= uint32(F) {
		goto z
	}
	aC = C
	aD = D
A:
	if E != 0 {
		goto B
	}
C:
	b1 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[2])))
	*(*int32)(unsafe.Add(a, uint32(b1)+12)) = F
b:
	m.StepsLeft = b - 1
	h = Fn854(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(h)+12))
	m.StepsLeft = b - 1
	b3 = Fn5047(m, c+24, u, 0)
	a = m.M
	b = m.StepsLeft
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	if u != 0 {
		goto D
	}
E:
	b6 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(b6)+12)) = u
	aH = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if aH&64 != 0 {
		goto c
	}
	if aH&128 != 0 {
		goto F
	}
	m.StepsLeft = b - 1
	Fn4966(m, h)
	a = m.M
	b = m.StepsLeft
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
c:
	m.StepsLeft = b - 1
	i = Fn854(m, l2, l3)
	a = m.M
	b = m.StepsLeft
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(i)+12))
	G = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if G != 0 {
		goto G
	}
	I = v
H:
	m.StepsLeft = b - 1
	ca = Fn5047(m, c+16, I, 0)
	a = m.M
	b = m.StepsLeft
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cc = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	aK = I
	aL = cc
	aM = aJ
I:
	if v != 0 {
		goto J
	}
K:
	cd = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(cd)+12)) = aK
	aO = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if aO&64 != 0 {
		goto d
	}
	if aO&128 != 0 {
		goto L
	}
	m.StepsLeft = b - 1
	Fn4966(m, i)
	a = m.M
	b = m.StepsLeft
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
d:
	J = 0
	m.StepsLeft = b - 1
	j = Fn1280(m, l0, l1, J, 11, J, J, 1)
	a = m.M
	b = m.StepsLeft
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(j)+12))
	K = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if K != 0 {
		goto M
	}
	N = w
N:
	m.StepsLeft = b - 1
	ch = Fn5047(m, c+8, N, 0)
	a = m.M
	b = m.StepsLeft
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cj = *(*int32)(unsafe.Add(a, uint32(aQ)+12))
	aR = N
	aS = aQ
	aT = cj
O:
	if w != 0 {
		goto P
	}
Q:
	ck = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(ck)+12)) = aR
	aV = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if aV&64 != 0 {
		goto e
	}
	if aV&128 != 0 {
		goto R
	}
	m.StepsLeft = b - 1
	Fn4966(m, j)
	a = m.M
	b = m.StepsLeft
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
e:
	O = 0
	m.StepsLeft = b - 1
	k = Fn1280(m, l2, l3, O, 11, O, O, 1)
	a = m.M
	b = m.StepsLeft
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(k)+12))
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	if P != 0 {
		goto S
	}
	R = x
T:
	m.StepsLeft = b - 1
	co = Fn5047(m, c, R, 0)
	a = m.M
	b = m.StepsLeft
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	aX = *(*int32)(unsafe.Add(a, uint32(c)))
	cq = *(*int32)(unsafe.Add(a, uint32(aX)+12))
	aY = aX
	aZ = R
	a0 = cq
U:
	if x != 0 {
		goto V
	}
W:
	cr = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(cr)+12)) = aZ
	a2 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if a2&64 != 0 {
		goto f
	}
	if a2&128 != 0 {
		goto X
	}
	m.StepsLeft = b - 1
	Fn4966(m, k)
	a = m.M
	b = m.StepsLeft
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
f:
	S = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if S == 0 {
		goto g
	}
	l = *(*int32)(unsafe.Add(a, uint32(S)+12))
	if l == 0 {
		goto g
	}
	T = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[2])))
	if T != 0 {
		goto Y
	}
	V = l
Z:
	m.StepsLeft = b - 1
	cu = Fn5047(m, g, V, 0)
	a = m.M
	b = m.StepsLeft
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[2])))
	cw = *(*int32)(unsafe.Add(a, uint32(a5)+12))
	a6 = a5
	a7 = V
	a8 = cw
aa:
	if l != 0 {
		goto ab
	}
ac:
	cx = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[2])))
	*(*int32)(unsafe.Add(a, uint32(cx)+12)) = a7
g:
	W = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[2])))
	if W == 0 {
		goto ad
	}
	cy = *(*int32)(unsafe.Add(a, uint32(W)+12))
	X = cy + 1
	if l4 != 0 {
		goto ae
	}
	ba = 964
af:
	cz = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[2])))
	if uint32(X) < uint32(cz) {
		Z = X
		bb = W
		goto ag
	}
	Y = X
ah:
	m.StepsLeft = b - 1
	cA = Fn5047(m, g, Y, 0)
	a = m.M
	b = m.StepsLeft
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	cC = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[2])))
	Z = Y
	bb = cC
ag:
	cD = 61
	*(*uint8)(unsafe.Add(a, uint32(Z+bb+15))) = uint8(cD)
	cE = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[2])))
	*(*int32)(unsafe.Add(a, uint32(cE)+12)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if aa == 0 {
		goto h
	}
	n = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	if n == 0 {
		goto h
	}
	ab = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[2])))
	if ab != 0 {
		goto ai
	}
	ad = n
aj:
	m.StepsLeft = b - 1
	cG = Fn5047(m, g, ad, 0)
	a = m.M
	b = m.StepsLeft
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	be = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[2])))
	cI = *(*int32)(unsafe.Add(a, uint32(be)+12))
	bf = be
	bg = ad
	bh = cI
ak:
	if n != 0 {
		goto al
	}
am:
	cJ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[2])))
	*(*int32)(unsafe.Add(a, uint32(cJ)+12)) = bg
h:
	if l4 != 0 {
		goto an
	}
	f = 13685544
ao:
	if l4 != 0 {
		goto ap
	}
	d = 952
aq:
	ae = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[2])))
	if ae == 0 {
		goto ar
	}
	bj = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	af = bj + 27
	if l4 != 0 {
		goto as
	}
	bk = 956
at:
	cK = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[2])))
	if uint32(af) < uint32(cK) {
		bm = af
		bn = bj
		bo = ae
		goto au
	}
	ag = af
av:
	m.StepsLeft = b - 1
	cL = Fn5047(m, f, ag, 0)
	a = m.M
	b = m.StepsLeft
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	bl = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[2])))
	cN = *(*int32)(unsafe.Add(a, uint32(bl)+12))
	bm = ag
	bn = cN
	bo = bl
au:
	y = bn + bo
	cO = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(y)+39)) = cO
	dt = *(*int64)(unsafe.Add(a, _consts[5]))
	*(*int64)(unsafe.Add(a, uint32(y)+32)) = dt
	du = *(*int64)(unsafe.Add(a, _consts[6]))
	*(*int64)(unsafe.Add(a, uint32(y)+24)) = du
	dv = *(*int64)(unsafe.Add(a, _consts[7]))
	*(*int64)(unsafe.Add(a, uint32(y)+16)) = dv
	cP = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[2])))
	*(*int32)(unsafe.Add(a, uint32(cP)+12)) = bm
	ah = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ah == 0 {
		goto i
	}
	o = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	if o == 0 {
		goto i
	}
	ai = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[2])))
	if ai != 0 {
		goto aw
	}
	ak = o
ax:
	m.StepsLeft = b - 1
	cR = Fn5047(m, f, ak, 0)
	a = m.M
	b = m.StepsLeft
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	br = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[2])))
	cT = *(*int32)(unsafe.Add(a, uint32(br)+12))
	bs = ak
	bt = br
	bu = cT
ay:
	if o != 0 {
		goto az
	}
aA:
	cU = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[2])))
	*(*int32)(unsafe.Add(a, uint32(cU)+12)) = bs
i:
	al = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[2])))
	if al == 0 {
		goto aB
	}
	bw = *(*int32)(unsafe.Add(a, uint32(al)+12))
	am = bw + 9
	if l4 != 0 {
		goto aC
	}
	bx = 956
aD:
	cV = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[2])))
	if uint32(am) < uint32(cV) {
		bz = am
		bA = bw
		bB = al
		goto aE
	}
	an = am
aF:
	m.StepsLeft = b - 1
	cW = Fn5047(m, f, an, 0)
	a = m.M
	b = m.StepsLeft
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	by = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[2])))
	cY = *(*int32)(unsafe.Add(a, uint32(by)+12))
	bz = an
	bA = cY
	bB = by
aE:
	bC = bA + bB
	cZ = int32(*(*uint8)(unsafe.Add(a, _consts[8])))
	*(*uint8)(unsafe.Add(a, uint32(bC)+24)) = uint8(cZ)
	dw = *(*int64)(unsafe.Add(a, _consts[9]))
	*(*int64)(unsafe.Add(a, uint32(bC)+16)) = dw
	c0 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[2])))
	*(*int32)(unsafe.Add(a, uint32(c0)+12)) = bz
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	if ao == 0 {
		goto j
	}
	p = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	if p == 0 {
		goto j
	}
	ap = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[2])))
	if ap != 0 {
		goto aG
	}
	ar = p
aH:
	m.StepsLeft = b - 1
	c2 = Fn5047(m, f, ar, 0)
	a = m.M
	b = m.StepsLeft
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	bF = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[2])))
	c4 = *(*int32)(unsafe.Add(a, uint32(bF)+12))
	bG = ar
	bH = bF
	bI = c4
aI:
	if p != 0 {
		goto aJ
	}
aK:
	c5 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[2])))
	*(*int32)(unsafe.Add(a, uint32(c5)+12)) = bG
j:
	as = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[2])))
	if as == 0 {
		goto aL
	}
	bK = *(*int32)(unsafe.Add(a, uint32(as)+12))
	at = bK + 4
	if l4 != 0 {
		goto aM
	}
	bL = 956
aN:
	c6 = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[2])))
	if uint32(at) < uint32(c6) {
		bN = at
		bO = bK
		bP = as
		goto aO
	}
	au = at
aP:
	m.StepsLeft = b - 1
	c7 = Fn5047(m, f, au, 0)
	a = m.M
	b = m.StepsLeft
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	bM = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[2])))
	c9 = *(*int32)(unsafe.Add(a, uint32(bM)+12))
	bN = au
	bO = c9
	bP = bM
aO:
	*(*int32)(unsafe.Add(a, uint32(bO+bP)+16)) = 1043275810
	da = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[2])))
	*(*int32)(unsafe.Add(a, uint32(da)+12)) = bN
	q = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if q != 0 {
		goto aQ
	}
aR:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	r = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if r != 0 {
		goto aS
	}
aT:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 0
	s = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if s != 0 {
		goto aU
	}
aV:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	if t != 0 {
		goto aW
	}
aX:
	bU = 0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bU
	if aw == bU {
		goto aY
	}
aZ:
	m.G0 = c + 32
	m.StepsLeft = b
	return
p:
	B = 13685424
	goto q
r:
	if l4 != 0 {
		goto a0
	}
	ax = 13685504
a1:
	base.MemoryFill(m, ax, int32(0), int32(88))
	*(*int32)(unsafe.Add(a, uint32(B))) = 1
	if l4 != 0 {
		goto a2
	}
	ay = 13685572
a3:
	*(*int32)(unsafe.Add(a, uint32(ay))) = l4
	goto s
a0:
	ax = 13685368
	goto a1
a2:
	ay = 13685436
	goto a3
t:
	g = 13685416
	goto u
v:
	e = 824
	goto w
x:
	aA = 828
	goto y
z:
	m.StepsLeft = b - 1
	bY = Fn5047(m, g, F, 0)
	a = m.M
	b = m.StepsLeft
	bZ = m.ExcPending
	if bZ == 0 {
		aB = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[2])))
		b0 = *(*int32)(unsafe.Add(a, uint32(aB)+12))
		aC = aB
		aD = b0
		goto A
	}
a:
	m.StepsLeft = b
	return
B:
	aE = 16
	base.MemoryCopy(m, aC+aD+aE, az+aE, E)
	goto C
D:
	aF = *(*int32)(unsafe.Add(a, uint32(c)+24))
	b5 = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	aG = 16
	base.MemoryCopy(m, aF+b5+aG, h+aG, u)
	goto E
F:
	m.StepsLeft = b - 1
	Fn18598(m, h)
	a = m.M
	b = m.StepsLeft
	goto c
G:
	aI = *(*int32)(unsafe.Add(a, uint32(G)+12))
	H = aI + v
	b9 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(H) < uint32(b9) {
		aK = H
		aL = aI
		aM = G
		goto I
	}
	I = H
	goto H
J:
	aN = 16
	base.MemoryCopy(m, aL+aM+aN, i+aN, v)
	goto K
L:
	m.StepsLeft = b - 1
	Fn18598(m, i)
	a = m.M
	b = m.StepsLeft
	goto d
M:
	aP = *(*int32)(unsafe.Add(a, uint32(K)+12))
	L = aP + w
	cg = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(L) < uint32(cg) {
		aR = L
		aS = K
		aT = aP
		goto O
	}
	N = L
	goto N
P:
	aU = 16
	base.MemoryCopy(m, aS+aT+aU, j+aU, w)
	goto Q
R:
	m.StepsLeft = b - 1
	Fn18598(m, j)
	a = m.M
	b = m.StepsLeft
	goto e
S:
	aW = *(*int32)(unsafe.Add(a, uint32(P)+12))
	Q = aW + x
	cn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if uint32(Q) < uint32(cn) {
		aY = P
		aZ = Q
		a0 = aW
		goto U
	}
	R = Q
	goto T
V:
	a1 = 16
	base.MemoryCopy(m, aY+a0+a1, k+a1, x)
	goto W
X:
	m.StepsLeft = b - 1
	Fn18598(m, k)
	a = m.M
	b = m.StepsLeft
	goto f
Y:
	a3 = *(*int32)(unsafe.Add(a, uint32(T)+12))
	U = a3 + l
	if l4 != 0 {
		goto a4
	}
	a4 = 964
a5:
	ct = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[2])))
	if uint32(U) < uint32(ct) {
		a6 = T
		a7 = U
		a8 = a3
		goto aa
	}
	V = U
	goto Z
a4:
	a4 = 828
	goto a5
ab:
	a9 = 16
	base.MemoryCopy(m, a6+a8+a9, S+a9, l)
	goto ac
ad:
	Y = 1
	goto ah
ae:
	ba = 828
	goto af
ai:
	bc = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	ac = bc + n
	if l4 != 0 {
		goto a6
	}
	bd = 964
a7:
	cF = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[2])))
	if uint32(ac) < uint32(cF) {
		bf = ab
		bg = ac
		bh = bc
		goto ak
	}
	ad = ac
	goto aj
a6:
	bd = 828
	goto a7
al:
	bi = 16
	base.MemoryCopy(m, bf+bh+bi, aa+bi, n)
	goto am
an:
	f = 13685408
	goto ao
ap:
	d = 816
	goto aq
ar:
	ag = 27
	goto av
as:
	bk = 820
	goto at
aw:
	bp = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	aj = bp + o
	if l4 != 0 {
		goto a8
	}
	bq = 956
a9:
	cQ = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[2])))
	if uint32(aj) < uint32(cQ) {
		bs = aj
		bt = ai
		bu = bp
		goto ay
	}
	ak = aj
	goto ax
a8:
	bq = 820
	goto a9
az:
	bv = 16
	base.MemoryCopy(m, bt+bu+bv, ah+bv, o)
	goto aA
aB:
	an = 9
	goto aF
aC:
	bx = 820
	goto aD
aG:
	bD = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	aq = bD + p
	if l4 != 0 {
		goto ba
	}
	bE = 956
bb:
	c1 = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[2])))
	if uint32(aq) < uint32(c1) {
		bG = aq
		bH = ap
		bI = bD
		goto aI
	}
	ar = aq
	goto aH
ba:
	bE = 820
	goto bb
aJ:
	bJ = 16
	base.MemoryCopy(m, bH+bI+bJ, ao+bJ, p)
	goto aK
aL:
	au = 4
	goto aP
aM:
	bL = 820
	goto aN
aQ:
	db = int32(*(*uint8)(unsafe.Add(a, uint32(q)+4)))
	if db&64 != 0 {
		goto k
	}
	dc = *(*int32)(unsafe.Add(a, uint32(q)))
	bQ = dc - 1
	*(*int32)(unsafe.Add(a, uint32(q))) = bQ
	if bQ != 0 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn4966(m, q)
	a = m.M
	b = m.StepsLeft
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
k:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 0
	goto aR
aS:
	de = int32(*(*uint8)(unsafe.Add(a, uint32(r)+4)))
	if de&64 != 0 {
		goto l
	}
	df = *(*int32)(unsafe.Add(a, uint32(r)))
	bR = df - 1
	*(*int32)(unsafe.Add(a, uint32(r))) = bR
	if bR != 0 {
		goto l
	}
	m.StepsLeft = b - 1
	Fn4966(m, r)
	a = m.M
	b = m.StepsLeft
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
l:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	goto aT
aU:
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(s)+4)))
	if dh&64 != 0 {
		goto m
	}
	di = *(*int32)(unsafe.Add(a, uint32(s)))
	bS = di - 1
	*(*int32)(unsafe.Add(a, uint32(s))) = bS
	if bS != 0 {
		goto m
	}
	m.StepsLeft = b - 1
	Fn4966(m, s)
	a = m.M
	b = m.StepsLeft
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
m:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	goto aV
aW:
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(t)+4)))
	if dk&64 != 0 {
		goto n
	}
	dl = *(*int32)(unsafe.Add(a, uint32(t)))
	bT = dl - 1
	*(*int32)(unsafe.Add(a, uint32(t))) = bT
	if bT != 0 {
		goto n
	}
	m.StepsLeft = b - 1
	Fn4966(m, t)
	a = m.M
	b = m.StepsLeft
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
n:
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	goto aX
aY:
	if l4 != 0 {
		goto bc
	}
	bV = 493
bd:
	dn = m.G0
	z = dn - 16
	m.G0 = z
	m.StepsLeft = b - 1
	av = Fn1324(m, 8529671, 12, 504, 0, 112)
	a = m.M
	b = m.StepsLeft
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = av
	m.StepsLeft = b - 1
	Fn1330(m, av, bV, 0)
	a = m.M
	b = m.StepsLeft
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	dq = Fn1325(m, av)
	a = m.M
	b = m.StepsLeft
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	if dq != 0 {
		goto be
	}
o:
	m.G0 = z + 16
	goto aZ
bc:
	bV = 492
	goto bd
be:
	m.StepsLeft = b - 1
	Fn1309(m, z+12)
	a = m.M
	b = m.StepsLeft
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	goto o
	goto o
}
func Fn1637(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var ag, H, bB, bC, ax, bD, q, i, bE, cP, d, I, J, j, ay, eO int32
	var cQ, az, bF, aA, eP, cR, aB, bG, aC, eQ, bH, aD, bI, aE, eR, cS int32
	var cT, r, s, ah, cU, eS, aF, bJ, eT, cV, cW, cX, cY, bK, cZ, bL int32
	var K, L, aG, c0, eU, c1, c2, c3, c4, c5, eV, f, N, k, aH, eW int32
	var c6, aI, bM, aJ, eX, c7, aK, bN, aL, eY, bO, aM, bP, aN, eZ, c8 int32
	var c9, t, u, ai, da, e0, aO, bQ, e1, db, dc, dd, de, bR, df, bS int32
	var O, P, aP, dg, e2, dh, di, Q, e3, bT, bU, bV, dj, dk, dl, bW int32
	var dm, bX, e4, aj, aQ, aR, bY, e5, dn, do, v, ak, e6, e7, e8, e9 int32
	var dp, aS, dq, bZ, dr, aT, fa, fb, ds, b0, fc, dt, aU, fd, w, du int32
	var c, R, S, l, aV, fe, dv, aW, b1, aX, ff, dw, aY, b2, aZ, fg int32
	var b3, a0, b4, a1, fh, dx, dy, x, y, al, dz, fi, a2, b5, fj, dA int32
	var dB, dC, dD, b6, dE, b7, T, U, a3, dF, fk, dG, dH, dI, dJ, dK int32
	var fl, g, V, n, a4, fm, dL, a5, b8, a6, fn, dM, a7, b9, a8, fo int32
	var ca, a9, cb, ba, fp, dN, dO, z, A, am, dP, fq, bb, cc, fr, dQ int32
	var dR, dS, dT, cd, dU, ce, W, X, bc, dV, fs, dW, dX, Y, ft, cf int32
	var cg, ch, dY, dZ, d0, ci, d1, cj, fu, an, bd, be, ck, fv, d2, d3 int32
	var B, ao, fw, fx, fy, fz, d4, bf, cl, cm, d5, fA, cn, d6, fB, co int32
	var cp, cq, d7, d8, d9, cr, ea, cs, fC, ap, fD, eb, fE, fF, fG, fH int32
	var aq, e, Z, o, bg, fI, ec, bh, ct, bi, fJ, ed, bj, cu, bk, fK int32
	var cv, bl, cw, bm, fL, ee, ef, C, D, ar, eg, fM, bn, cx, fN, eh int32
	var ei, ej, ek, cy, el, cz, aa, ab, bo, em, fO, en, eo, ep, eq, er int32
	var fP, h, ac, p, bp, fQ, es, bq, cA, br, fR, et, bs, cB, bt, fS int32
	var cC, bu, cD, bv, fT, eu, ev, E, F, as, ew, fU, bw, cE, fV, ex int32
	var ey, ez, eA, cF, eB, cG, ad, ae, bx, eC, fW, eD, eE, af, fX, cH int32
	var cI, cJ, eF, eG, eH, cK, eI, cL, fY, at, by, bz, cM, fZ, eJ, eK int32
	var G, au, f0, f1, f2, f3, eL, bA, cN, av, aw, f4, eM, f5, cO, f6 int32
	var f7, f8, eN int32
	ag = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if uint32(l2) < uint32(ag) {
		goto O
	}
	if uint32(ag) < uint32(l2) {
		goto g
	}
	co = 0
	if ag == co {
		cs = co
		goto x
	}
	cp = l0 + 16
	cq = l1
	d7 = ag
P:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d8 = int32(*(*uint8)(unsafe.Add(b, uint32(cp))))
	d9 = int32(*(*uint8)(unsafe.Add(b, uint32(cq))))
	if d8 == d9 {
		goto Q
	}
	cs = d8 - d9
x:
	if cs != 0 {
		goto g
	}
	fC = *(*int32)(unsafe.Add(b, uint32(l5)))
	*(*int32)(unsafe.Add(b, uint32(l5))) = fC + 1
	if 2 <= uint32(l4) {
		goto R
	}
	if l4 == 0 {
		goto S
	}
	fG = int32(*(*uint8)(unsafe.Add(b, uint32(l3))))
	fH = *(*int32)(unsafe.Add(b, uint32(fG<<2)+uint32(_consts[10])))
	eN = fH
T:
	m.StepsLeft = a
	return eN
y:
	m.StepsLeft = a
	return l0
g:
	f7 = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+4)))
	if f7&64 != 0 {
		goto y
	}
	f8 = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(l0))) = f8 + 1
	goto y
U:
	aq = 0
	e = q
V:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	switch l2 {
	case 0:
		bA = e
		goto r
	case 1:
		goto W
	default:
	}
	eq = i - e
	if uint32(eq) < uint32(l2) {
		goto h
	}
	er = 0
	if base.B2i32(base.B2i32(uint32(l2) < 9) == er)&base.B2i32(1023 < uint32(eq)) == er {
		goto X
	}
	fY = m.G0
	at = fY - 1024
	m.G0 = at
	if uint32(i-e) <= uint32(l2-1) {
		goto s
	}
	by = 0
Y:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if by == 1024 {
		goto Z
	}
	*(*int32)(unsafe.Add(b, uint32(by+at))) = l2 + 1
	by = by + 4
	goto Y
O:
	H = l2 - 2
	bB = 1
	bC = l1 + bB
	ax = l2 - bB
	bD = l1 + ax
	q = l0 + 16
	i = ag + q
	bE = i - l2
	cP = bE + bB
	if l2 == l4 {
		goto U
	}
	d = q
	I = 0
aa:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	switch l2 {
	case 0:
		aS = d
		goto t
	case 1:
		goto ab
	default:
	}
	c4 = i - d
	if uint32(c4) < uint32(l2) {
		goto i
	}
	c5 = 0
	if base.B2i32(base.B2i32(uint32(l2) < 9) == c5)&base.B2i32(1023 < uint32(c4)) == c5 {
		goto ac
	}
	e4 = m.G0
	aj = e4 - 1024
	m.G0 = aj
	if uint32(i-d) <= uint32(l2-1) {
		goto u
	}
	aQ = 0
ad:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if aQ == 1024 {
		goto ae
	}
	*(*int32)(unsafe.Add(b, uint32(aQ+aj))) = l2 + 1
	aQ = aQ + 4
	goto ad
af:
	if I == 0 {
		goto g
	}
	bZ = l4 - l2
	if uint32(l2) < uint32(l4) {
		goto ag
	}
	fb = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	ds = fb + bZ*I
	m.StepsLeft = a - 1
	b0 = Fn5014(m, ds&-8+24)
	b = m.M
	a = m.StepsLeft
	fc = m.ExcPending
	if fc != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(b, uint32(b0)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(b0))) = 94489280513
	dt = ds
	aU = b0
ah:
	*(*int32)(unsafe.Add(b, uint32(aU)+12)) = dt
	fd = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	w = q + fd
	du = w + (0 - l2)
	c = q
	R = aU + 16
ai:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	switch l2 {
	case 0:
		bf = c
		goto v
	case 1:
		goto aj
	default:
	}
	dJ = w - c
	if uint32(dJ) < uint32(l2) {
		goto k
	}
	dK = 0
	if base.B2i32(base.B2i32(uint32(l2) < 9) == dK)&base.B2i32(1023 < uint32(dJ)) == dK {
		goto ak
	}
	fu = m.G0
	an = fu - 1024
	m.G0 = an
	if uint32(w-c) <= uint32(l2-1) {
		goto w
	}
	bd = 0
al:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if bd == 1024 {
		goto am
	}
	*(*int32)(unsafe.Add(b, uint32(bd+an))) = l2 + 1
	bd = bd + 4
	goto al
i:
	goto af
z:
	d = l2 + dq
	I = I + 1
	goto aa
t:
	if aS == 0 {
		goto i
	}
	dq = aS
	goto z
ab:
	J = int32(*(*int8)(unsafe.Add(b, uint32(l1))))
	j = i - d
	ay = 0
	if base.B2i32(d&3 == ay)|base.B2i32(j == ay) == ay {
		goto an
	}
	r = d
	s = j
	ah = base.B2i32(j != ay)
l:
	if ah == 0 {
		goto A
	}
	cU = J & 255
	eS = int32(*(*uint8)(unsafe.Add(b, uint32(r))))
	if base.B2i32(cU == eS)|base.B2i32(uint32(s) < 4) == 0 {
		goto ao
	}
	cZ = r
	bL = s
ap:
	if bL == 0 {
		goto A
	}
	K = cZ
	L = bL
a:
	aG = K
	c0 = L
aq:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	eU = int32(*(*uint8)(unsafe.Add(b, uint32(aG))))
	if J&255 == eU {
		goto ar
	}
	c1 = 1
	c2 = c0 - c1
	if c2 != 0 {
		aG = aG + c1
		c0 = c2
		goto aq
	}
A:
	c3 = 0
as:
	aS = c3
	goto t
an:
	eO = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if eO == J&255 {
		goto at
	}
	cQ = 1
	az = j - cQ
	bF = 0
	aA = d + cQ
	if base.B2i32(aA&3 == bF)|base.B2i32(az == bF) != 0 {
		r = aA
		s = az
		ah = base.B2i32(az != bF)
		goto l
	}
	eP = int32(*(*uint8)(unsafe.Add(b, uint32(aA))))
	if eP == J&255 {
		K = aA
		L = az
		goto a
	}
	cR = 2
	aB = j - cR
	bG = 0
	aC = d + cR
	if base.B2i32(aC&3 == bG)|base.B2i32(aB == bG) != 0 {
		r = aC
		s = aB
		ah = base.B2i32(aB != bG)
		goto l
	}
	eQ = int32(*(*uint8)(unsafe.Add(b, uint32(aC))))
	if eQ == J&255 {
		K = aC
		L = aB
		goto a
	}
	bH = 3
	aD = j - bH
	bI = 0
	aE = d + bH
	if base.B2i32(aE&bH == bI)|base.B2i32(aD == bI) != 0 {
		r = aE
		s = aD
		ah = base.B2i32(aD != bI)
		goto l
	}
	eR = int32(*(*uint8)(unsafe.Add(b, uint32(aE))))
	if eR == J&255 {
		K = aE
		L = aD
		goto a
	}
	cS = 4
	cT = j - cS
	r = d + cS
	s = cT
	ah = base.B2i32(cT != 0)
	goto l
at:
	K = d
	L = j
	goto a
ao:
	aF = r
	bJ = s
au:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	eT = *(*int32)(unsafe.Add(b, uint32(aF)))
	cV = eT ^ cU*16843009
	cW = -2139062144
	if (16843008-cV|cV)&cW != cW {
		K = aF
		L = bJ
		goto a
	}
	cX = 4
	cY = aF + cX
	bK = bJ - cX
	if 3 < uint32(bK) {
		aF = cY
		bJ = bK
		goto au
	}
	cZ = cY
	bL = bK
	goto ap
ar:
	c3 = aG
	goto as
ac:
	eV = int32(*(*uint8)(unsafe.Add(b, uint32(bD))))
	f = d
av:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(bE) < uint32(f) {
		goto i
	}
	N = int32(*(*int8)(unsafe.Add(b, uint32(l1))))
	k = cP - f
	aH = 0
	if base.B2i32(f&3 == aH)|base.B2i32(k == aH) == aH {
		goto aw
	}
	t = f
	u = k
	ai = base.B2i32(k != aH)
m:
	if ai == 0 {
		goto B
	}
	da = N & 255
	e0 = int32(*(*uint8)(unsafe.Add(b, uint32(t))))
	if base.B2i32(da == e0)|base.B2i32(uint32(u) < 4) == 0 {
		goto ax
	}
	df = t
	bS = u
ay:
	if bS == 0 {
		goto B
	}
	O = df
	P = bS
b:
	aP = O
	dg = P
az:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	e2 = int32(*(*uint8)(unsafe.Add(b, uint32(aP))))
	if N&255 == e2 {
		goto aA
	}
	dh = 1
	di = dg - dh
	if di != 0 {
		aP = aP + dh
		dg = di
		goto az
	}
B:
	Q = 0
aB:
	if Q == 0 {
		goto i
	}
	e3 = int32(*(*uint8)(unsafe.Add(b, uint32(Q+ax))))
	if e3 == eV {
		goto aC
	}
aD:
	f = Q + 1
	goto av
aw:
	eW = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	if eW == N&255 {
		goto aE
	}
	c6 = 1
	aI = k - c6
	bM = 0
	aJ = f + c6
	if base.B2i32(aJ&3 == bM)|base.B2i32(aI == bM) != 0 {
		t = aJ
		u = aI
		ai = base.B2i32(aI != bM)
		goto m
	}
	eX = int32(*(*uint8)(unsafe.Add(b, uint32(aJ))))
	if eX == N&255 {
		O = aJ
		P = aI
		goto b
	}
	c7 = 2
	aK = k - c7
	bN = 0
	aL = f + c7
	if base.B2i32(aL&3 == bN)|base.B2i32(aK == bN) != 0 {
		t = aL
		u = aK
		ai = base.B2i32(aK != bN)
		goto m
	}
	eY = int32(*(*uint8)(unsafe.Add(b, uint32(aL))))
	if eY == N&255 {
		O = aL
		P = aK
		goto b
	}
	bO = 3
	aM = k - bO
	bP = 0
	aN = f + bO
	if base.B2i32(aN&bO == bP)|base.B2i32(aM == bP) != 0 {
		t = aN
		u = aM
		ai = base.B2i32(aM != bP)
		goto m
	}
	eZ = int32(*(*uint8)(unsafe.Add(b, uint32(aN))))
	if eZ == N&255 {
		O = aN
		P = aM
		goto b
	}
	c8 = 4
	c9 = k - c8
	t = f + c8
	u = c9
	ai = base.B2i32(c9 != 0)
	goto m
aE:
	O = f
	P = k
	goto b
ax:
	aO = t
	bQ = u
aF:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	e1 = *(*int32)(unsafe.Add(b, uint32(aO)))
	db = e1 ^ da*16843009
	dc = -2139062144
	if (16843008-db|db)&dc != dc {
		O = aO
		P = bQ
		goto b
	}
	dd = 4
	de = aO + dd
	bR = bQ - dd
	if 3 < uint32(bR) {
		aO = de
		bQ = bR
		goto aF
	}
	df = de
	bS = bR
	goto ay
aA:
	Q = aP
	goto aB
aC:
	bT = 0
	if H == bT {
		bX = bT
		goto C
	}
	bU = bC
	bV = Q + 1
	dj = H
aG:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	dk = int32(*(*uint8)(unsafe.Add(b, uint32(bU))))
	dl = int32(*(*uint8)(unsafe.Add(b, uint32(bV))))
	if dk == dl {
		goto aH
	}
	bX = dk - dl
C:
	if bX == 0 {
		dq = Q
		goto z
	}
	goto aD
aH:
	bW = 1
	dm = dj - bW
	if dm != 0 {
		bU = bU + bW
		bV = bV + bW
		dj = dm
		goto aG
	}
	bX = bT
	goto C
aI:
	aS = dp
	goto t
D:
	m.G0 = aj + 1024
	goto aI
u:
	dp = 0
	goto D
ae:
	aR = l2
	bY = l1
aJ:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if aR != 0 {
		goto aK
	}
	do = i - l2
	v = d
aL:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(do) < uint32(v) {
		goto u
	}
	ak = 0
aM:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if l2 == ak {
		dp = v
		goto D
	}
	e6 = int32(*(*uint8)(unsafe.Add(b, uint32(l1+ak))))
	e7 = int32(*(*uint8)(unsafe.Add(b, uint32(v+ak))))
	if e6 == e7 {
		ak = ak + 1
		goto aM
	}
	if v == do {
		goto u
	}
	e8 = int32(*(*uint8)(unsafe.Add(b, uint32(v+l2))))
	e9 = *(*int32)(unsafe.Add(b, uint32(aj+e8<<2)))
	v = v + e9
	goto aL
aK:
	e5 = int32(*(*uint8)(unsafe.Add(b, uint32(bY))))
	*(*int32)(unsafe.Add(b, uint32(aj+e5<<2))) = aR
	dn = 1
	aR = aR - dn
	bY = bY + dn
	goto aJ
ag:
	dr = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	m.StepsLeft = a - 1
	aT = Fn5028(m, I, bZ, dr&-8+24)
	b = m.M
	a = m.StepsLeft
	fa = m.ExcPending
	if fa != 0 {
		goto j
	}
	if aT == 0 {
		goto aN
	}
	*(*int32)(unsafe.Add(b, uint32(aT)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(aT))) = 94489280513
	dt = dr + bZ*I
	aU = aT
	goto ah
j:
	m.StepsLeft = a
	return 0
aN:
	m.StepsLeft = a
	return 0
aO:
	if uint32(c) < uint32(w) {
		goto aP
	}
	d6 = R
aQ:
	fB = 0
	*(*uint8)(unsafe.Add(b, uint32(d6))) = uint8(fB)
	m.StepsLeft = a
	return aU
k:
	goto aO
E:
	cm = cl - c
	if cm != 0 {
		goto aR
	}
aS:
	d5 = cm + R
	if l4 != 0 {
		goto aT
	}
aU:
	fA = *(*int32)(unsafe.Add(b, uint32(l5)))
	*(*int32)(unsafe.Add(b, uint32(l5))) = fA + 1
	c = l2 + cl
	R = d5 + l4
	goto ai
v:
	if bf == 0 {
		goto k
	}
	cl = bf
	goto E
aj:
	S = int32(*(*int8)(unsafe.Add(b, uint32(l1))))
	l = w - c
	aV = 0
	if base.B2i32(c&3 == aV)|base.B2i32(l == aV) == aV {
		goto aV
	}
	x = c
	y = l
	al = base.B2i32(l != aV)
n:
	if al == 0 {
		goto F
	}
	dz = S & 255
	fi = int32(*(*uint8)(unsafe.Add(b, uint32(x))))
	if base.B2i32(dz == fi)|base.B2i32(uint32(y) < 4) == 0 {
		goto aW
	}
	dE = x
	b7 = y
aX:
	if b7 == 0 {
		goto F
	}
	T = dE
	U = b7
c:
	a3 = T
	dF = U
aY:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	fk = int32(*(*uint8)(unsafe.Add(b, uint32(a3))))
	if S&255 == fk {
		goto aZ
	}
	dG = 1
	dH = dF - dG
	if dH != 0 {
		a3 = a3 + dG
		dF = dH
		goto aY
	}
F:
	dI = 0
a0:
	bf = dI
	goto v
aV:
	fe = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if fe == S&255 {
		goto a1
	}
	dv = 1
	aW = l - dv
	b1 = 0
	aX = c + dv
	if base.B2i32(aX&3 == b1)|base.B2i32(aW == b1) != 0 {
		x = aX
		y = aW
		al = base.B2i32(aW != b1)
		goto n
	}
	ff = int32(*(*uint8)(unsafe.Add(b, uint32(aX))))
	if ff == S&255 {
		T = aX
		U = aW
		goto c
	}
	dw = 2
	aY = l - dw
	b2 = 0
	aZ = c + dw
	if base.B2i32(aZ&3 == b2)|base.B2i32(aY == b2) != 0 {
		x = aZ
		y = aY
		al = base.B2i32(aY != b2)
		goto n
	}
	fg = int32(*(*uint8)(unsafe.Add(b, uint32(aZ))))
	if fg == S&255 {
		T = aZ
		U = aY
		goto c
	}
	b3 = 3
	a0 = l - b3
	b4 = 0
	a1 = c + b3
	if base.B2i32(a1&b3 == b4)|base.B2i32(a0 == b4) != 0 {
		x = a1
		y = a0
		al = base.B2i32(a0 != b4)
		goto n
	}
	fh = int32(*(*uint8)(unsafe.Add(b, uint32(a1))))
	if fh == S&255 {
		T = a1
		U = a0
		goto c
	}
	dx = 4
	dy = l - dx
	x = c + dx
	y = dy
	al = base.B2i32(dy != 0)
	goto n
a1:
	T = c
	U = l
	goto c
aW:
	a2 = x
	b5 = y
a2:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	fj = *(*int32)(unsafe.Add(b, uint32(a2)))
	dA = fj ^ dz*16843009
	dB = -2139062144
	if (16843008-dA|dA)&dB != dB {
		T = a2
		U = b5
		goto c
	}
	dC = 4
	dD = a2 + dC
	b6 = b5 - dC
	if 3 < uint32(b6) {
		a2 = dD
		b5 = b6
		goto a2
	}
	dE = dD
	b7 = b6
	goto aX
aZ:
	dI = a3
	goto a0
ak:
	fl = int32(*(*uint8)(unsafe.Add(b, uint32(bD))))
	g = c
a3:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(du) < uint32(g) {
		goto k
	}
	V = int32(*(*int8)(unsafe.Add(b, uint32(l1))))
	n = du + 1 - g
	a4 = 0
	if base.B2i32(g&3 == a4)|base.B2i32(n == a4) == a4 {
		goto a4
	}
	z = g
	A = n
	am = base.B2i32(n != a4)
o:
	if am == 0 {
		goto G
	}
	dP = V & 255
	fq = int32(*(*uint8)(unsafe.Add(b, uint32(z))))
	if base.B2i32(dP == fq)|base.B2i32(uint32(A) < 4) == 0 {
		goto a5
	}
	dU = z
	ce = A
a6:
	if ce == 0 {
		goto G
	}
	W = dU
	X = ce
d:
	bc = W
	dV = X
a7:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	fs = int32(*(*uint8)(unsafe.Add(b, uint32(bc))))
	if V&255 == fs {
		goto a8
	}
	dW = 1
	dX = dV - dW
	if dX != 0 {
		bc = bc + dW
		dV = dX
		goto a7
	}
G:
	Y = 0
a9:
	if Y == 0 {
		goto k
	}
	ft = int32(*(*uint8)(unsafe.Add(b, uint32(Y+ax))))
	if ft == fl {
		goto ba
	}
bb:
	g = Y + 1
	goto a3
a4:
	fm = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if fm == V&255 {
		goto bc
	}
	dL = 1
	a5 = n - dL
	b8 = 0
	a6 = g + dL
	if base.B2i32(a6&3 == b8)|base.B2i32(a5 == b8) != 0 {
		z = a6
		A = a5
		am = base.B2i32(a5 != b8)
		goto o
	}
	fn = int32(*(*uint8)(unsafe.Add(b, uint32(a6))))
	if fn == V&255 {
		W = a6
		X = a5
		goto d
	}
	dM = 2
	a7 = n - dM
	b9 = 0
	a8 = g + dM
	if base.B2i32(a8&3 == b9)|base.B2i32(a7 == b9) != 0 {
		z = a8
		A = a7
		am = base.B2i32(a7 != b9)
		goto o
	}
	fo = int32(*(*uint8)(unsafe.Add(b, uint32(a8))))
	if fo == V&255 {
		W = a8
		X = a7
		goto d
	}
	ca = 3
	a9 = n - ca
	cb = 0
	ba = g + ca
	if base.B2i32(ba&ca == cb)|base.B2i32(a9 == cb) != 0 {
		z = ba
		A = a9
		am = base.B2i32(a9 != cb)
		goto o
	}
	fp = int32(*(*uint8)(unsafe.Add(b, uint32(ba))))
	if fp == V&255 {
		W = ba
		X = a9
		goto d
	}
	dN = 4
	dO = n - dN
	z = g + dN
	A = dO
	am = base.B2i32(dO != 0)
	goto o
bc:
	W = g
	X = n
	goto d
a5:
	bb = z
	cc = A
bd:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	fr = *(*int32)(unsafe.Add(b, uint32(bb)))
	dQ = fr ^ dP*16843009
	dR = -2139062144
	if (16843008-dQ|dQ)&dR != dR {
		W = bb
		X = cc
		goto d
	}
	dS = 4
	dT = bb + dS
	cd = cc - dS
	if 3 < uint32(cd) {
		bb = dT
		cc = cd
		goto bd
	}
	dU = dT
	ce = cd
	goto a6
a8:
	Y = bc
	goto a9
ba:
	cf = 0
	if H == cf {
		cj = cf
		goto H
	}
	cg = bC
	ch = Y + 1
	dY = H
be:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	dZ = int32(*(*uint8)(unsafe.Add(b, uint32(cg))))
	d0 = int32(*(*uint8)(unsafe.Add(b, uint32(ch))))
	if dZ == d0 {
		goto bf
	}
	cj = dZ - d0
H:
	if cj == 0 {
		cl = Y
		goto E
	}
	goto bb
bf:
	ci = 1
	d1 = dY - ci
	if d1 != 0 {
		cg = cg + ci
		ch = ch + ci
		dY = d1
		goto be
	}
	cj = cf
	goto H
bg:
	bf = d4
	goto v
I:
	m.G0 = an + 1024
	goto bg
w:
	d4 = 0
	goto I
am:
	be = l2
	ck = l1
bh:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if be != 0 {
		goto bi
	}
	d3 = w - l2
	B = c
bj:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(d3) < uint32(B) {
		goto w
	}
	ao = 0
bk:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if l2 == ao {
		d4 = B
		goto I
	}
	fw = int32(*(*uint8)(unsafe.Add(b, uint32(l1+ao))))
	fx = int32(*(*uint8)(unsafe.Add(b, uint32(B+ao))))
	if fw == fx {
		ao = ao + 1
		goto bk
	}
	if B == d3 {
		goto w
	}
	fy = int32(*(*uint8)(unsafe.Add(b, uint32(B+l2))))
	fz = *(*int32)(unsafe.Add(b, uint32(an+fy<<2)))
	B = B + fz
	goto bj
bi:
	fv = int32(*(*uint8)(unsafe.Add(b, uint32(ck))))
	*(*int32)(unsafe.Add(b, uint32(an+fv<<2))) = be
	d2 = 1
	be = be - d2
	ck = ck + d2
	goto bh
aR:
	base.MemoryCopy(m, R, c, cm)
	goto aS
aT:
	base.MemoryCopy(m, d5, l3, l4)
	goto aU
aP:
	cn = w - c
	if cn != 0 {
		goto bl
	}
bm:
	d6 = cn + R
	goto aQ
bl:
	base.MemoryCopy(m, R, c, cn)
	goto bm
Q:
	cr = 1
	ea = d7 - cr
	if ea != 0 {
		cp = cp + cr
		cq = cq + cr
		d7 = ea
		goto P
	}
	cs = co
	goto x
R:
	m.StepsLeft = a - 1
	ap = Fn5017(m, l4, 1, 24)
	b = m.M
	a = m.StepsLeft
	fD = m.ExcPending
	if fD != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(b, uint32(ap)+12)) = l4
	*(*int32)(unsafe.Add(b, uint32(ap)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(ap))) = 94489280513
	eb = ap + 16
	if l4 != 0 {
		goto bn
	}
bo:
	fE = 0
	*(*uint8)(unsafe.Add(b, uint32(eb+l4))) = uint8(fE)
	m.StepsLeft = a
	return ap
bn:
	base.MemoryCopy(m, eb, l3, l4)
	goto bo
S:
	fF = *(*int32)(unsafe.Add(b, _consts[11]))
	m.StepsLeft = a
	return fF
bp:
	if aq != 0 {
		eN = aq
		goto T
	}
	goto g
h:
	goto bp
J:
	if aq == 0 {
		goto bq
	}
	cO = aq
br:
	if l2 != 0 {
		goto bs
	}
bt:
	f6 = *(*int32)(unsafe.Add(b, uint32(l5)))
	*(*int32)(unsafe.Add(b, uint32(l5))) = f6 + 1
	aq = cO
	e = l2 + cN
	goto V
r:
	if bA == 0 {
		goto h
	}
	cN = bA
	goto J
W:
	Z = int32(*(*int8)(unsafe.Add(b, uint32(l1))))
	o = i - e
	bg = 0
	if base.B2i32(e&3 == bg)|base.B2i32(o == bg) == bg {
		goto bu
	}
	C = e
	D = o
	ar = base.B2i32(o != bg)
p:
	if ar == 0 {
		goto K
	}
	eg = Z & 255
	fM = int32(*(*uint8)(unsafe.Add(b, uint32(C))))
	if base.B2i32(eg == fM)|base.B2i32(uint32(D) < 4) == 0 {
		goto bv
	}
	el = C
	cz = D
bw:
	if cz == 0 {
		goto K
	}
	aa = el
	ab = cz
e:
	bo = aa
	em = ab
bx:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	fO = int32(*(*uint8)(unsafe.Add(b, uint32(bo))))
	if Z&255 == fO {
		goto by
	}
	en = 1
	eo = em - en
	if eo != 0 {
		bo = bo + en
		em = eo
		goto bx
	}
K:
	ep = 0
bz:
	bA = ep
	goto r
bu:
	fI = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if fI == Z&255 {
		goto bA
	}
	ec = 1
	bh = o - ec
	ct = 0
	bi = e + ec
	if base.B2i32(bi&3 == ct)|base.B2i32(bh == ct) != 0 {
		C = bi
		D = bh
		ar = base.B2i32(bh != ct)
		goto p
	}
	fJ = int32(*(*uint8)(unsafe.Add(b, uint32(bi))))
	if fJ == Z&255 {
		aa = bi
		ab = bh
		goto e
	}
	ed = 2
	bj = o - ed
	cu = 0
	bk = e + ed
	if base.B2i32(bk&3 == cu)|base.B2i32(bj == cu) != 0 {
		C = bk
		D = bj
		ar = base.B2i32(bj != cu)
		goto p
	}
	fK = int32(*(*uint8)(unsafe.Add(b, uint32(bk))))
	if fK == Z&255 {
		aa = bk
		ab = bj
		goto e
	}
	cv = 3
	bl = o - cv
	cw = 0
	bm = e + cv
	if base.B2i32(bm&cv == cw)|base.B2i32(bl == cw) != 0 {
		C = bm
		D = bl
		ar = base.B2i32(bl != cw)
		goto p
	}
	fL = int32(*(*uint8)(unsafe.Add(b, uint32(bm))))
	if fL == Z&255 {
		aa = bm
		ab = bl
		goto e
	}
	ee = 4
	ef = o - ee
	C = e + ee
	D = ef
	ar = base.B2i32(ef != 0)
	goto p
bA:
	aa = e
	ab = o
	goto e
bv:
	bn = C
	cx = D
bB:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	fN = *(*int32)(unsafe.Add(b, uint32(bn)))
	eh = fN ^ eg*16843009
	ei = -2139062144
	if (16843008-eh|eh)&ei != ei {
		aa = bn
		ab = cx
		goto e
	}
	ej = 4
	ek = bn + ej
	cy = cx - ej
	if 3 < uint32(cy) {
		bn = ek
		cx = cy
		goto bB
	}
	el = ek
	cz = cy
	goto bw
by:
	ep = bo
	goto bz
X:
	fP = int32(*(*uint8)(unsafe.Add(b, uint32(bD))))
	h = e
bC:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(bE) < uint32(h) {
		goto h
	}
	ac = int32(*(*int8)(unsafe.Add(b, uint32(l1))))
	p = cP - h
	bp = 0
	if base.B2i32(h&3 == bp)|base.B2i32(p == bp) == bp {
		goto bD
	}
	E = h
	F = p
	as = base.B2i32(p != bp)
q:
	if as == 0 {
		goto L
	}
	ew = ac & 255
	fU = int32(*(*uint8)(unsafe.Add(b, uint32(E))))
	if base.B2i32(ew == fU)|base.B2i32(uint32(F) < 4) == 0 {
		goto bE
	}
	eB = E
	cG = F
bF:
	if cG == 0 {
		goto L
	}
	ad = eB
	ae = cG
f:
	bx = ad
	eC = ae
bG:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	fW = int32(*(*uint8)(unsafe.Add(b, uint32(bx))))
	if ac&255 == fW {
		goto bH
	}
	eD = 1
	eE = eC - eD
	if eE != 0 {
		bx = bx + eD
		eC = eE
		goto bG
	}
L:
	af = 0
bI:
	if af == 0 {
		goto h
	}
	fX = int32(*(*uint8)(unsafe.Add(b, uint32(af+ax))))
	if fX == fP {
		goto bJ
	}
bK:
	h = af + 1
	goto bC
bD:
	fQ = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if fQ == ac&255 {
		goto bL
	}
	es = 1
	bq = p - es
	cA = 0
	br = h + es
	if base.B2i32(br&3 == cA)|base.B2i32(bq == cA) != 0 {
		E = br
		F = bq
		as = base.B2i32(bq != cA)
		goto q
	}
	fR = int32(*(*uint8)(unsafe.Add(b, uint32(br))))
	if fR == ac&255 {
		ad = br
		ae = bq
		goto f
	}
	et = 2
	bs = p - et
	cB = 0
	bt = h + et
	if base.B2i32(bt&3 == cB)|base.B2i32(bs == cB) != 0 {
		E = bt
		F = bs
		as = base.B2i32(bs != cB)
		goto q
	}
	fS = int32(*(*uint8)(unsafe.Add(b, uint32(bt))))
	if fS == ac&255 {
		ad = bt
		ae = bs
		goto f
	}
	cC = 3
	bu = p - cC
	cD = 0
	bv = h + cC
	if base.B2i32(bv&cC == cD)|base.B2i32(bu == cD) != 0 {
		E = bv
		F = bu
		as = base.B2i32(bu != cD)
		goto q
	}
	fT = int32(*(*uint8)(unsafe.Add(b, uint32(bv))))
	if fT == ac&255 {
		ad = bv
		ae = bu
		goto f
	}
	eu = 4
	ev = p - eu
	E = h + eu
	F = ev
	as = base.B2i32(ev != 0)
	goto q
bL:
	ad = h
	ae = p
	goto f
bE:
	bw = E
	cE = F
bM:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	fV = *(*int32)(unsafe.Add(b, uint32(bw)))
	ex = fV ^ ew*16843009
	ey = -2139062144
	if (16843008-ex|ex)&ey != ey {
		ad = bw
		ae = cE
		goto f
	}
	ez = 4
	eA = bw + ez
	cF = cE - ez
	if 3 < uint32(cF) {
		bw = eA
		cE = cF
		goto bM
	}
	eB = eA
	cG = cF
	goto bF
bH:
	af = bx
	goto bI
bJ:
	cH = 0
	if H == cH {
		cL = cH
		goto M
	}
	cI = bC
	cJ = af + 1
	eF = H
bN:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	eG = int32(*(*uint8)(unsafe.Add(b, uint32(cI))))
	eH = int32(*(*uint8)(unsafe.Add(b, uint32(cJ))))
	if eG == eH {
		goto bO
	}
	cL = eG - eH
M:
	if cL == 0 {
		cN = af
		goto J
	}
	goto bK
bO:
	cK = 1
	eI = eF - cK
	if eI != 0 {
		cI = cI + cK
		cJ = cJ + cK
		eF = eI
		goto bN
	}
	cL = cH
	goto M
bP:
	bA = eL
	goto r
N:
	m.G0 = at + 1024
	goto bP
s:
	eL = 0
	goto N
Z:
	bz = l2
	cM = l1
bQ:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if bz != 0 {
		goto bR
	}
	eK = i - l2
	G = e
bS:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(eK) < uint32(G) {
		goto s
	}
	au = 0
bT:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if l2 == au {
		eL = G
		goto N
	}
	f0 = int32(*(*uint8)(unsafe.Add(b, uint32(l1+au))))
	f1 = int32(*(*uint8)(unsafe.Add(b, uint32(G+au))))
	if f0 == f1 {
		au = au + 1
		goto bT
	}
	if G == eK {
		goto s
	}
	f2 = int32(*(*uint8)(unsafe.Add(b, uint32(G+l2))))
	f3 = *(*int32)(unsafe.Add(b, uint32(at+f2<<2)))
	G = G + f3
	goto bS
bR:
	fZ = int32(*(*uint8)(unsafe.Add(b, uint32(cM))))
	*(*int32)(unsafe.Add(b, uint32(at+fZ<<2))) = bz
	eJ = 1
	bz = bz - eJ
	cM = cM + eJ
	goto bQ
bq:
	av = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	m.StepsLeft = a - 1
	aw = Fn5014(m, av&-8+24)
	b = m.M
	a = m.StepsLeft
	f4 = m.ExcPending
	if f4 != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(b, uint32(aw)+12)) = av
	*(*int32)(unsafe.Add(b, uint32(aw)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(aw))) = 94489280513
	eM = aw + 16
	if av != 0 {
		goto bU
	}
bV:
	f5 = 0
	*(*uint8)(unsafe.Add(b, uint32(eM+av))) = uint8(f5)
	cO = aw
	goto br
bU:
	base.MemoryCopy(m, eM, q, av)
	goto bV
bs:
	base.MemoryCopy(m, cO+(cN-q)+16, l3, l2)
	goto bt
}
func Fn1812(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aa, e, d, aL, c0, bm, aM, c1, c2, i, c3, S, c4, c5, c6, c7 int32
	var c8, c9, aN, da, db, bn, dc, dd, de, df, aO, bo, dg, dh, bp, bq int32
	var br, di, dj, bs, aP, dk, bt, aQ, bu, s, ab, dl, dm, aR, dn, do int32
	var dp, dq, ac, ad, bv, bw, bx, aS, ae, by, aT, bz, bA, bB, dr, bC int32
	var bD, y, c, af, ds, g, ag, dt, du, dv, t, ah, aU, dw, aV, bE int32
	var bF, bG, bH, dx, u, bI, bJ, bK, f, bL, n, dy, bM, bN, bO, dz int32
	var bP, dA, bQ, z, A, j, l, dB, dC, dD, dE, dF, dG, dH, ai, aW int32
	var dI, bR, dJ, bS, dK, dL, dM, B, aj, aX, dN, aY, bT, bU, bV, bW int32
	var bX, bY, bZ, b0, ak, C, o, al, dO, dP, dQ, b1, dR, dS, dT, am int32
	var aZ, dU, b2, dV, b3, dW, dX, dY, D, an, a0, dZ, a1, b4, b5, b6 int32
	var b7, a2, a3, v, E, F, p, d0, d1, d2, b8, d3, b9, d4, d5, d6 int32
	var d7, d8, d9, ao, a4, ea, ca, eb, cb, ec, ed, ee, G, ap, a5, ef int32
	var a6, cc, cd, ce, cf, a7, a8, T, U, aq, eg, eh, ei, H, a9, ar int32
	var ej, ek, cg, el, em, en, ch, ci, eo, as, at, V, w, ep, eq, er int32
	var es, et, eu, ev, au, ba, ew, cj, ex, ck, ey, ez, eA, I, av, bb int32
	var eB, bc, cl, cm, cn, co, cp, cq, cr, cs, q, J, k, r, eC, eD int32
	var ct, eE, eF, eG, eH, eI, eJ, eK, aw, bd, eL, cu, eM, cv, eN, eO int32
	var eP, K, ax, be, eQ, bf, cw, cx, cy, cz, cA, cB, cC, L, W, ay int32
	var eR, eS, eT, cD, h, X, N, eU, eV, eW, cE, eX, cF, eY, eZ, e0 int32
	var e1, e2, cG, az, aA, Y, e3, e4, e5, O, aB, bg, e6, bh, cH, cI int32
	var cJ, cK, e7, e8, e9, bi, aC, P, fa, fb, cL, fc, fd, fe, cM, cN int32
	var Q, aD, Z, x, ff, fg, cO, fh, fi, fj, fk, fl, fm, fn, aE, bj int32
	var fo, cP, fp, cQ, fq, fr, fs, R, aF, bk, ft, bl, cR, cS, cT, cU int32
	var cV, cW, cX, aG, fu, fv, cY, fw, fx, cZ, fy, fz, fA, fB, fC, fD int32
	var fE, fF, fG, fH, aH, aI, aJ, aK, fI int32
	_, _, _, _, _, _, _, _, _, _, _ = dD, d4, em, er, eE, eG, eY, e0, fd, fh, fj
	aa = 0
	e = m.G0
	d = e + -64
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aa
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(aL-5) <= 4294967292 {
		goto C
	}
	bm = l0 + 48
	aM = 9
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if c1 == 10 {
		goto D
	}
	i = bm
E:
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if c3 != 7 {
		goto g
	}
	S = *(*int32)(unsafe.Add(a, uint32(i)))
	c4 = *(*int32)(unsafe.Add(a, uint32(S)))
	if uint32(c4) < 2 {
		goto h
	}
	m.StepsLeft = b - 1
	c5 = Fn4568(m, S)
	a = m.M
	b = m.StepsLeft
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(i))) = c5
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(S)+4)))
	if c7&64 != 0 {
		goto h
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(S))) = c8 - 1
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if c9 != 7 {
		goto g
	}
h:
	aN = l0 - -64
	da = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if da == 4 {
		goto F
	}
	bn = 2
	m.StepsLeft = b - 1
	dc = Fn697(m, aN, e+-48, bn)
	a = m.M
	b = m.StepsLeft
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	if dc != 0 {
		goto i
	}
	aH = aN
	aI = 0
	aJ = aM
	aK = bn
d:
	m.StepsLeft = b - 1
	Fn673(m, aJ, aK, 0, aI, aH)
	a = m.M
	b = m.StepsLeft
	fI = m.ExcPending
	if fI != 0 {
		goto a
	}
e:
	m.G0 = d - -64
	m.StepsLeft = b
	return
C:
	m.StepsLeft = b - 1
	Fn672(m, 2, 4)
	a = m.M
	b = m.StepsLeft
	c0 = m.ExcPending
	if c0 == 0 {
		aH = aa
		aI = aa
		aJ = 1
		aK = aa
		goto d
	}
a:
	m.StepsLeft = b
	return
D:
	c2 = *(*int32)(unsafe.Add(a, uint32(bm)))
	i = c2 + 8
	goto E
g:
	aH = i
	aI = 6
	aJ = aM
	aK = 1
	goto d
i:
	if aL == 2 {
		goto G
	}
	aO = l0 + 80
	bo = 1
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	switch dg - bo {
	case 0:
		bp = 0
		bq = bo
		goto j
	default:
	case 3:
		goto H
	}
	br = 3
	m.StepsLeft = b - 1
	di = Fn697(m, aO, e+-52, br)
	a = m.M
	b = m.StepsLeft
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	if di == 0 {
		goto I
	}
	bs = 0
J:
	if aL == 4 {
		goto K
	}
	aP = 0
L:
	dk = *(*int32)(unsafe.Add(a, uint32(i)))
	bt = *(*int32)(unsafe.Add(a, uint32(dk)+24))
	if bs == 0 {
		s = bt
		ab = aP
		goto M
	}
	aQ = bt
	bu = aP
N:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aQ
	s = aQ
	ab = bu
M:
	dl = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if dl == 4 {
		goto O
	}
P:
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if aR == 0 {
		goto f
	}
	dn = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	do = int32(*(*uint8)(unsafe.Add(a, uint32(dn))))
	if do == 1 {
		goto f
	}
	dp = *(*int32)(unsafe.Add(a, uint32(aR)))
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(dp)+27)))
	if dq != 0 {
		goto f
	}
	bC = 10629580
	bD = 7
	y = 0
Q:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = bD
	*(*int32)(unsafe.Add(a, uint32(l1))) = bC
	c = *(*int32)(unsafe.Add(a, uint32(i)))
	af = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if ab != 0 {
		goto R
	}
	g = 0
S:
	ag = *(*int32)(unsafe.Add(a, uint32(d)+12))
	dt = *(*int32)(unsafe.Add(a, _consts[12]))
	du = *(*int32)(unsafe.Add(a, uint32(c)+20))
	dv = *(*int32)(unsafe.Add(a, _consts[13]))
	t = du
	ah = dv
	aU = dt * 12
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aU != 0 {
		goto U
	}
	dx = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = dx + 1
	u = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if u < af {
		f = u
		goto k
	}
	if 0 <= af {
		goto V
	}
	bI = af + u
	bJ = 0
	if bJ < bI {
		goto W
	}
	bK = bJ
X:
	f = bK
k:
	if uint32(u) < uint32(f+ag) {
		goto Y
	}
	bL = ag
Z:
	if ag < 0 {
		goto aa
	}
	n = bL
ab:
	if g != 0 {
		goto ac
	}
	bM = 0
ad:
	bN = 0
	if bN < n {
		goto ae
	}
	bO = bN
af:
	m.StepsLeft = b - 1
	Fn4539(m, e+-44, bM+bO, 131, 0)
	a = m.M
	b = m.StepsLeft
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	bP = *(*int32)(unsafe.Add(a, uint32(c)+16))
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if dA&4 != 0 {
		goto ag
	}
	cs = 0
	q = bP
	J = cs
	k = cs
	r = t
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if f <= k {
		goto l
	}
	eC = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(eC) <= uint32(J) {
		goto l
	}
	eD = int32(*(*uint8)(unsafe.Add(a, uint32(q+8))))
	if eD != 0 {
		goto ai
	}
	cB = k
	cC = r
aj:
	q = q + 24
	J = J + 1
	k = cB
	r = cC
	goto ah
F:
	db = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = db
	goto i
G:
	de = *(*int32)(unsafe.Add(a, uint32(i)))
	df = *(*int32)(unsafe.Add(a, uint32(de)+24))
	aQ = df
	bu = 0
	goto N
j:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = bp
	bs = bq
	goto J
H:
	dh = *(*int32)(unsafe.Add(a, uint32(aO)))
	bp = dh
	bq = 0
	goto j
I:
	aH = aO
	aI = 1
	aJ = aM
	aK = br
	goto d
K:
	aP = l0 + 96
	goto L
O:
	m.StepsLeft = b - 1
	Fn4705(m, ab)
	a = m.M
	b = m.StepsLeft
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	goto P
f:
	ac = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if ad <= s {
		goto ak
	}
	aS = s
al:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aS
	ae = aS
am:
	if uint32(s) < uint32(ae+ac) {
		goto an
	}
	by = ac
ao:
	if ac < 0 {
		goto ap
	}
	aT = by
aq:
	bz = 0
	if bz < aT {
		goto ar
	}
	bA = bz
as:
	m.StepsLeft = b - 1
	bB = Fn4543(m, bA)
	a = m.M
	b = m.StepsLeft
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	bC = bB
	bD = 775
	y = bB
	goto Q
ak:
	if 0 <= ad {
		goto at
	}
	bv = s + ad
	bw = 0
	if bw < bv {
		goto au
	}
	bx = bw
av:
	aS = bx
	goto al
at:
	ae = ad
	goto am
au:
	bx = bv
	goto av
an:
	by = s - ae
	goto ao
ap:
	aT = ac + s - ae
	goto aq
ar:
	bA = aT
	goto as
R:
	ds = *(*int32)(unsafe.Add(a, uint32(ab)))
	g = ds
	goto S
U:
	dw = *(*int32)(unsafe.Add(a, uint32(ah)))
	if c == dw {
		goto aw
	}
	bG = t
ax:
	bH = 12
	t = bG
	ah = ah + bH
	aU = aU - bH
	goto T
aw:
	aV = *(*int32)(unsafe.Add(a, uint32(ah+4)))
	if uint32(aV) < uint32(t) {
		goto ay
	}
	bE = t
az:
	if uint32(aV) < 0 {
		goto aA
	}
	bF = bE
aB:
	bG = bF
	goto ax
ay:
	bE = aV
	goto az
aA:
	bF = t
	goto aB
V:
	f = af
	goto k
W:
	bK = bI
	goto X
Y:
	bL = u - f
	goto Z
aa:
	n = ag + u - f
	goto ab
ac:
	dy = *(*int32)(unsafe.Add(a, uint32(g)+24))
	bM = dy
	goto ad
ae:
	bO = u - n
	goto af
m:
	aG = 0
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = aG
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aG
	fu = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
	*(*uint8)(unsafe.Add(a, uint32(d)+30)) = uint8(fu)
	*(*uint8)(unsafe.Add(a, uint32(c)+10)) = uint8(aG)
	fv = *(*int32)(unsafe.Add(a, uint32(c)))
	cY = fv - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = cY
	if cY == aG {
		goto aC
	}
	m.StepsLeft = b - 1
	Fn4598(m, c)
	a = m.M
	b = m.StepsLeft
	fz = m.ExcPending
	if fz != 0 {
		goto a
	}
	fA = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = fA
	fB = *(*int32)(unsafe.Add(a, uint32(d)+48))
	fC = *(*int32)(unsafe.Add(a, uint32(d)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = fC
	fD = *(*int32)(unsafe.Add(a, uint32(d)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = fD
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = fB
	fE = *(*int32)(unsafe.Add(a, uint32(d)+44))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = fE
	fF = *(*int32)(unsafe.Add(a, uint32(d)+56))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = fF
	fG = *(*int32)(unsafe.Add(a, uint32(d)+36))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = fG
	fH = *(*int32)(unsafe.Add(a, uint32(d)+60))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = fH
	goto e
ag:
	bQ = 0
	z = bP
	A = bQ
	j = bQ
	l = t
aD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if f <= j {
		goto n
	}
	dB = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(dB) <= uint32(A) {
		goto n
	}
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(z+8))))
	if dC != 0 {
		goto aE
	}
	bY = j
	bZ = l
aF:
	z = z + 16
	A = A + 1
	j = bY
	l = bZ
	goto aD
aG:
	b0 = f + n
	if y == 0 {
		goto aH
	}
	v = z
	E = A
	F = j
	p = l
aI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if n <= F-f {
		T = E
		U = F
		aq = p
		goto b
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(d0) <= uint32(E) {
		T = E
		U = F
		aq = p
		goto b
	}
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(v+8))))
	if d1 == 0 {
		a7 = F
		a8 = p
		goto o
	}
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(v+9))))
	if d2 != 0 {
		goto aJ
	}
aK:
	b9 = F + 1
	m.StepsLeft = b - 1
	d4 = Fn4587(m, y, v)
	a = m.M
	b = m.StepsLeft
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4592(m, c, v)
	a = m.M
	b = m.StepsLeft
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	if E != p {
		a7 = b9
		a8 = p
		goto o
	}
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
	if d7 != 0 {
		goto aL
	}
aM:
	ec = *(*int32)(unsafe.Add(a, _consts[12]))
	ed = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ee = *(*int32)(unsafe.Add(a, _consts[13]))
	G = ed
	ap = ee
	a5 = ec * 12
aN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if a5 != 0 {
		goto aO
	}
	a7 = b9
	a8 = G
o:
	v = v + 16
	E = E + 1
	F = a7
	p = a8
	goto aI
n:
	goto aG
aE:
	m.StepsLeft = b - 1
	dD = Fn4587(m, e+-44, z)
	a = m.M
	b = m.StepsLeft
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	if A == l {
		goto aP
	}
	bX = l
aQ:
	bY = j + 1
	bZ = bX
	goto aF
aP:
	if j == l {
		goto p
	}
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
	if dF == 0 {
		goto p
	}
	dG = *(*int32)(unsafe.Add(a, _consts[12]))
	dH = *(*int32)(unsafe.Add(a, _consts[13]))
	ai = dH
	aW = dG * 12
aR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aW != 0 {
		goto aS
	}
p:
	dK = *(*int32)(unsafe.Add(a, _consts[12]))
	dL = *(*int32)(unsafe.Add(a, uint32(c)+20))
	dM = *(*int32)(unsafe.Add(a, _consts[13]))
	B = dL
	aj = dM
	aX = dK * 12
aT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aX != 0 {
		goto aU
	}
	bX = B
	goto aQ
aS:
	dI = *(*int32)(unsafe.Add(a, uint32(ai)))
	if dI != c {
		goto q
	}
	bR = ai + 4
	dJ = *(*int32)(unsafe.Add(a, uint32(bR)))
	if dJ != l {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(bR))) = j
q:
	bS = 12
	ai = ai + bS
	aW = aW - bS
	goto aR
aU:
	dN = *(*int32)(unsafe.Add(a, uint32(aj)))
	if c == dN {
		goto aV
	}
	bV = B
aW:
	bW = 12
	B = bV
	aj = aj + bW
	aX = aX - bW
	goto aT
aV:
	aY = *(*int32)(unsafe.Add(a, uint32(aj+4)))
	if uint32(aY) < uint32(B) {
		goto aX
	}
	bT = B
aY:
	if uint32(aY) < uint32(l+1) {
		goto aZ
	}
	bU = bT
a0:
	bV = bU
	goto aW
aX:
	bT = aY
	goto aY
aZ:
	bU = B
	goto a0
b:
	if g == 0 {
		ci = U
		goto r
	}
	eg = *(*int32)(unsafe.Add(a, uint32(g)+8))
	eh = *(*int32)(unsafe.Add(a, uint32(g)+16))
	ei = *(*int32)(unsafe.Add(a, uint32(g)+20))
	H = eh
	a9 = ei
	ar = U
a1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if a9 == 0 {
		ci = ar
		goto r
	}
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(H+8))))
	if ej != 0 {
		goto a2
	}
	ch = ar
a3:
	H = H + (eg<<1&8 ^ 24)
	a9 = a9 - 1
	ar = ch
	goto a1
aH:
	ak = z
	C = A
	o = l
	al = j
a4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if n <= al-f {
		T = C
		U = j
		aq = o
		goto b
	}
	dO = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(dO) <= uint32(C) {
		T = C
		U = j
		aq = o
		goto b
	}
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(ak+8))))
	if dP == 0 {
		a2 = o
		a3 = al
		goto s
	}
	m.StepsLeft = b - 1
	Fn4592(m, c, ak)
	a = m.M
	b = m.StepsLeft
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	b1 = al + 1
	if C != o {
		a2 = o
		a3 = b1
		goto s
	}
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
	if dR != 0 {
		goto a5
	}
a6:
	dW = *(*int32)(unsafe.Add(a, _consts[12]))
	dX = *(*int32)(unsafe.Add(a, uint32(c)+20))
	dY = *(*int32)(unsafe.Add(a, _consts[13]))
	D = dX
	an = dY
	a0 = dW * 12
a7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if a0 != 0 {
		goto a8
	}
	a2 = D
	a3 = b1
s:
	ak = ak + 16
	C = C + 1
	o = a2
	al = a3
	goto a4
a5:
	dS = *(*int32)(unsafe.Add(a, _consts[12]))
	dT = *(*int32)(unsafe.Add(a, _consts[13]))
	am = dT
	aZ = dS * 12
a9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aZ == 0 {
		goto a6
	}
	dU = *(*int32)(unsafe.Add(a, uint32(am)))
	if dU != c {
		goto t
	}
	b2 = am + 4
	dV = *(*int32)(unsafe.Add(a, uint32(b2)))
	if dV != o {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b2))) = b0
t:
	b3 = 12
	am = am + b3
	aZ = aZ - b3
	goto a9
a8:
	dZ = *(*int32)(unsafe.Add(a, uint32(an)))
	if c == dZ {
		goto ba
	}
	b6 = D
bb:
	b7 = 12
	D = b6
	an = an + b7
	a0 = a0 - b7
	goto a7
ba:
	a1 = *(*int32)(unsafe.Add(a, uint32(an+4)))
	if uint32(a1) < uint32(D) {
		goto bc
	}
	b4 = D
bd:
	if uint32(a1) < uint32(o+1) {
		goto be
	}
	b5 = b4
bf:
	b6 = b5
	goto bb
bc:
	b4 = a1
	goto bd
be:
	b5 = D
	goto bf
aJ:
	b8 = *(*int32)(unsafe.Add(a, uint32(v)))
	d3 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = d3 + 1
	goto aK
aL:
	d8 = *(*int32)(unsafe.Add(a, _consts[12]))
	d9 = *(*int32)(unsafe.Add(a, _consts[13]))
	ao = d9
	a4 = d8 * 12
bg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if a4 == 0 {
		goto aM
	}
	ea = *(*int32)(unsafe.Add(a, uint32(ao)))
	if ea != c {
		goto u
	}
	ca = ao + 4
	eb = *(*int32)(unsafe.Add(a, uint32(ca)))
	if eb != p {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(ca))) = b0
u:
	cb = 12
	ao = ao + cb
	a4 = a4 - cb
	goto bg
aO:
	ef = *(*int32)(unsafe.Add(a, uint32(ap)))
	if c == ef {
		goto bh
	}
	ce = G
bi:
	cf = 12
	G = ce
	ap = ap + cf
	a5 = a5 - cf
	goto aN
bh:
	a6 = *(*int32)(unsafe.Add(a, uint32(ap+4)))
	if uint32(a6) < uint32(G) {
		goto bj
	}
	cc = G
bk:
	if uint32(a6) < uint32(p+1) {
		goto bl
	}
	cd = cc
bm:
	ce = cd
	goto bi
bj:
	cc = a6
	goto bk
bl:
	cd = G
	goto bm
r:
	eo = *(*int32)(unsafe.Add(a, uint32(c)+16))
	as = eo + T<<4
	at = T
	V = ci
	w = aq
bn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ep = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(ep) <= uint32(at) {
		goto m
	}
	eq = int32(*(*uint8)(unsafe.Add(a, uint32(as+8))))
	if eq != 0 {
		goto bo
	}
	cq = V
	cr = w
bp:
	as = as + 16
	at = at + 1
	V = cq
	w = cr
	goto bn
a2:
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(H+9))))
	if ek != 0 {
		goto bq
	}
br:
	m.StepsLeft = b - 1
	em = Fn4587(m, e+-44, H)
	a = m.M
	b = m.StepsLeft
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	ch = ar + 1
	goto a3
bq:
	cg = *(*int32)(unsafe.Add(a, uint32(H)))
	el = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = el + 1
	goto br
bo:
	m.StepsLeft = b - 1
	er = Fn4587(m, e+-44, as)
	a = m.M
	b = m.StepsLeft
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	if at == w {
		goto bs
	}
	cp = w
bt:
	cq = V + 1
	cr = cp
	goto bp
bs:
	if V == w {
		goto v
	}
	et = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
	if et == 0 {
		goto v
	}
	eu = *(*int32)(unsafe.Add(a, _consts[12]))
	ev = *(*int32)(unsafe.Add(a, _consts[13]))
	au = ev
	ba = eu * 12
bu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ba != 0 {
		goto bv
	}
v:
	ey = *(*int32)(unsafe.Add(a, _consts[12]))
	ez = *(*int32)(unsafe.Add(a, uint32(c)+20))
	eA = *(*int32)(unsafe.Add(a, _consts[13]))
	I = ez
	av = eA
	bb = ey * 12
bw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bb != 0 {
		goto bx
	}
	cp = I
	goto bt
bv:
	ew = *(*int32)(unsafe.Add(a, uint32(au)))
	if ew != c {
		goto w
	}
	cj = au + 4
	ex = *(*int32)(unsafe.Add(a, uint32(cj)))
	if ex != w {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(cj))) = V
w:
	ck = 12
	au = au + ck
	ba = ba - ck
	goto bu
bx:
	eB = *(*int32)(unsafe.Add(a, uint32(av)))
	if c == eB {
		goto by
	}
	cn = I
bz:
	co = 12
	I = cn
	av = av + co
	bb = bb - co
	goto bw
by:
	bc = *(*int32)(unsafe.Add(a, uint32(av+4)))
	if uint32(bc) < uint32(I) {
		goto bA
	}
	cl = I
bB:
	if uint32(bc) < uint32(w+1) {
		goto bC
	}
	cm = cl
bD:
	cn = cm
	goto bz
bA:
	cl = bc
	goto bB
bC:
	cm = I
	goto bD
bE:
	if y == 0 {
		goto bF
	}
	h = q
	X = J
	N = k
bG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if n <= N-f {
		az = h
		aA = X
		Y = N
		goto c
	}
	eU = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(eU) <= uint32(X) {
		az = h
		aA = X
		Y = N
		goto c
	}
	eV = int32(*(*uint8)(unsafe.Add(a, uint32(h+8))))
	if eV != 0 {
		goto bH
	}
	cG = N
bI:
	h = h + 24
	X = X + 1
	N = cG
	goto bG
l:
	goto bE
ai:
	ct = *(*int32)(unsafe.Add(a, uint32(q+20)))
	if ct == 0 {
		goto bJ
	}
	m.StepsLeft = b - 1
	eG = Fn4574(m, e+-44, ct, q)
	a = m.M
	b = m.StepsLeft
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
bK:
	if J == r {
		goto bL
	}
	cA = r
bM:
	cB = k + 1
	cC = cA
	goto aj
bJ:
	m.StepsLeft = b - 1
	eE = Fn4587(m, e+-44, q)
	a = m.M
	b = m.StepsLeft
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
	goto bK
bL:
	if k == r {
		goto x
	}
	eI = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
	if eI == 0 {
		goto x
	}
	eJ = *(*int32)(unsafe.Add(a, _consts[12]))
	eK = *(*int32)(unsafe.Add(a, _consts[13]))
	aw = eK
	bd = eJ * 12
bN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bd != 0 {
		goto bO
	}
x:
	eN = *(*int32)(unsafe.Add(a, _consts[12]))
	eO = *(*int32)(unsafe.Add(a, uint32(c)+20))
	eP = *(*int32)(unsafe.Add(a, _consts[13]))
	K = eO
	ax = eP
	be = eN * 12
bP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if be != 0 {
		goto bQ
	}
	cA = K
	goto bM
bO:
	eL = *(*int32)(unsafe.Add(a, uint32(aw)))
	if eL != c {
		goto y
	}
	cu = aw + 4
	eM = *(*int32)(unsafe.Add(a, uint32(cu)))
	if eM != r {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(cu))) = k
y:
	cv = 12
	aw = aw + cv
	bd = bd - cv
	goto bN
bQ:
	eQ = *(*int32)(unsafe.Add(a, uint32(ax)))
	if c == eQ {
		goto bR
	}
	cy = K
bS:
	cz = 12
	K = cy
	ax = ax + cz
	be = be - cz
	goto bP
bR:
	bf = *(*int32)(unsafe.Add(a, uint32(ax+4)))
	if uint32(bf) < uint32(K) {
		goto bT
	}
	cw = K
bU:
	if uint32(bf) < uint32(r+1) {
		goto bV
	}
	cx = cw
bW:
	cy = cx
	goto bS
bT:
	cw = bf
	goto bU
bV:
	cx = K
	goto bW
c:
	e3 = *(*int32)(unsafe.Add(a, _consts[12]))
	e4 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	e5 = *(*int32)(unsafe.Add(a, _consts[13]))
	O = e4
	aB = e5
	bg = e3 * 12
bX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bg != 0 {
		goto bY
	}
	if g == 0 {
		cN = Y
		goto z
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	e8 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	e9 = *(*int32)(unsafe.Add(a, uint32(g)+20))
	bi = e9
	aC = Y
	P = e8
bZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bi == 0 {
		cN = aC
		goto z
	}
	fa = int32(*(*uint8)(unsafe.Add(a, uint32(P+8))))
	if fa != 0 {
		goto b0
	}
	cM = aC
b1:
	bi = bi - 1
	aC = cM
	P = P + (e7<<1&8 ^ 24)
	goto bZ
bF:
	L = q
	W = J
	ay = k
b2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if n <= ay-f {
		az = L
		aA = W
		Y = k
		goto c
	}
	eR = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(eR) <= uint32(W) {
		az = L
		aA = W
		Y = k
		goto c
	}
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(L+8))))
	if eS != 0 {
		goto b3
	}
	cD = ay
b4:
	L = L + 24
	W = W + 1
	ay = cD
	goto b2
b3:
	m.StepsLeft = b - 1
	Fn4593(m, c, L)
	a = m.M
	b = m.StepsLeft
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
	cD = ay + 1
	goto b4
bH:
	eW = int32(*(*uint8)(unsafe.Add(a, uint32(h+9))))
	if eW != 0 {
		goto b5
	}
b6:
	cF = *(*int32)(unsafe.Add(a, uint32(h+20)))
	if cF == 0 {
		goto b7
	}
	m.StepsLeft = b - 1
	e0 = Fn4574(m, y, cF, h)
	a = m.M
	b = m.StepsLeft
	e1 = m.ExcPending
	if e1 != 0 {
		goto a
	}
b8:
	m.StepsLeft = b - 1
	Fn4593(m, c, h)
	a = m.M
	b = m.StepsLeft
	e2 = m.ExcPending
	if e2 != 0 {
		goto a
	}
	cG = N + 1
	goto bI
b5:
	cE = *(*int32)(unsafe.Add(a, uint32(h)))
	eX = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = eX + 1
	goto b6
b7:
	m.StepsLeft = b - 1
	eY = Fn4587(m, y, h)
	a = m.M
	b = m.StepsLeft
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
	goto b8
bY:
	e6 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if c == e6 {
		goto b9
	}
	cJ = O
ca:
	cK = 12
	O = cJ
	aB = aB + cK
	bg = bg - cK
	goto bX
b9:
	bh = *(*int32)(unsafe.Add(a, uint32(aB+4)))
	if uint32(bh) < uint32(O) {
		goto cb
	}
	cH = O
cc:
	if uint32(bh) < uint32(r) {
		goto cd
	}
	cI = cH
ce:
	cJ = cI
	goto ca
cb:
	cH = bh
	goto cc
cd:
	cI = O
	goto ce
z:
	Q = az
	aD = aA
	Z = cN
	x = O
cf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ff = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(ff) <= uint32(aD) {
		goto m
	}
	fg = int32(*(*uint8)(unsafe.Add(a, uint32(Q+8))))
	if fg != 0 {
		goto cg
	}
	cW = Z
	cX = x
ch:
	Q = Q + 24
	aD = aD + 1
	Z = cW
	x = cX
	goto cf
b0:
	fb = int32(*(*uint8)(unsafe.Add(a, uint32(P+9))))
	if fb != 0 {
		goto ci
	}
cj:
	m.StepsLeft = b - 1
	fd = Fn4587(m, e+-44, P)
	a = m.M
	b = m.StepsLeft
	fe = m.ExcPending
	if fe != 0 {
		goto a
	}
	cM = aC + 1
	goto b1
ci:
	cL = *(*int32)(unsafe.Add(a, uint32(P)))
	fc = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = fc + 1
	goto cj
cg:
	cO = *(*int32)(unsafe.Add(a, uint32(Q+20)))
	if cO == 0 {
		goto ck
	}
	m.StepsLeft = b - 1
	fj = Fn4574(m, e+-44, cO, Q)
	a = m.M
	b = m.StepsLeft
	fk = m.ExcPending
	if fk != 0 {
		goto a
	}
cl:
	if aD == x {
		goto cm
	}
	cV = x
cn:
	cW = Z + 1
	cX = cV
	goto ch
ck:
	m.StepsLeft = b - 1
	fh = Fn4587(m, e+-44, Q)
	a = m.M
	b = m.StepsLeft
	fi = m.ExcPending
	if fi != 0 {
		goto a
	}
	goto cl
cm:
	if Z == x {
		goto A
	}
	fl = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
	if fl == 0 {
		goto A
	}
	fm = *(*int32)(unsafe.Add(a, _consts[12]))
	fn = *(*int32)(unsafe.Add(a, _consts[13]))
	aE = fn
	bj = fm * 12
co:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bj != 0 {
		goto cp
	}
A:
	fq = *(*int32)(unsafe.Add(a, _consts[12]))
	fr = *(*int32)(unsafe.Add(a, uint32(c)+20))
	fs = *(*int32)(unsafe.Add(a, _consts[13]))
	R = fr
	aF = fs
	bk = fq * 12
cq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bk != 0 {
		goto cr
	}
	cV = R
	goto cn
cp:
	fo = *(*int32)(unsafe.Add(a, uint32(aE)))
	if fo != c {
		goto B
	}
	cP = aE + 4
	fp = *(*int32)(unsafe.Add(a, uint32(cP)))
	if fp != x {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(cP))) = Z
B:
	cQ = 12
	aE = aE + cQ
	bj = bj - cQ
	goto co
cr:
	ft = *(*int32)(unsafe.Add(a, uint32(aF)))
	if c == ft {
		goto cs
	}
	cT = R
ct:
	cU = 12
	R = cT
	aF = aF + cU
	bk = bk - cU
	goto cq
cs:
	bl = *(*int32)(unsafe.Add(a, uint32(aF+4)))
	if uint32(bl) < uint32(R) {
		goto cu
	}
	cR = R
cv:
	if uint32(bl) < uint32(x+1) {
		goto cw
	}
	cS = cR
cx:
	cT = cS
	goto ct
cu:
	cR = bl
	goto cv
cw:
	cS = R
	goto cx
aC:
	m.StepsLeft = b - 1
	Fn4600(m, c)
	a = m.M
	b = m.StepsLeft
	fw = m.ExcPending
	if fw != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4598(m, e+-44)
	a = m.M
	b = m.StepsLeft
	fx = m.ExcPending
	if fx != 0 {
		goto a
	}
	cZ = 0
	m.StepsLeft = b - 1
	Fn4505(m, cZ, 8568348, cZ)
	a = m.M
	b = m.StepsLeft
	fy = m.ExcPending
	if fy != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn1907(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, aM, c, aN, aO, e, f, aP, N, aQ, aR, O, aS, aT, P, aU int32
	var aV, aW, Q, aX, aY, R, aZ, a0, a1, a2, a3, S, a4, a5, T, a6 int32
	var a7, a8, a9, ba, g, y, bb, bc, bd, be, U, bf, bg, V, bh, bi int32
	var j, z, v, W, bj, bk, bl, X, Y, o, Z, bm, bn, bo, bp, bq int32
	var br, bs, bt, bu, bv, bw, A, bx, aa, by, bz, bA, bB, bC, bD, h int32
	var p, bE, bF, bG, bH, ab, bI, bJ, ac, bK, bL, k, ad, ae, bM, bN int32
	var d, bO, B, bP, bQ, bR, af, C, bS, bT, bU, ag, D, ah, ai, bV int32
	var bW, bX, bY, q, bZ, aj, ak, al, am, an, b0, ao, E, b1, b2, b3 int32
	var ap, F, aq, b4, b5, b6, b7, ar, b8, G, b9, ca, i, H, as, w int32
	var cb, cc, cd, l, at, au, av, aw, ax, r, s, ce, cf, cg, ch, ay int32
	var ci, I, J, cj, az, t, x, ck, cl, cm, cn, co, cp, cq, K, aA int32
	var aB, cr, cs, ct, cu, cv, cw, cx, cy, cz, cA, cB, cC, cD, cE, cF int32
	var cG, n, cH, cI, cJ, aC, cK, aD, cL, cM, cN, cO, aE, cP, cQ, cR int32
	var cS, cT, cU, cV, cW, cX, aF, cY, cZ, L, c0, c1, aG, aH, c2, c3 int32
	var aI, aJ, c4, aK, aL, c5, c6 int32
	var c7 float64
	var c8 int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = aN, aQ, aS, aU, aX, a0, a4, a7, a9, bb, bf, bn, bp, bs, bu, bA
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = bC, bI, bM, bV, b4, cl, cp, cs, cu, cw, cz, cB, cE, cI, cQ, cS
	_, _ = c2, c5
	u = 0
	aM = m.G0
	c = aM - 384
	m.G0 = c
	if 2 <= l1 {
		goto m
	}
n:
	e = l0
	f = u
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	switch aP - 1 {
	case 0:
		goto p
	case 1:
		goto q
	case 2:
		goto r
	case 3:
		goto s
	case 4:
		goto t
	case 5:
		goto u
	case 6:
		goto v
	case 7:
		goto w
	case 8:
		goto x
	case 9:
		goto y
	default:
	}
	if f != 0 {
		goto z
	}
	aL = 8993003
A:
	*(*int32)(unsafe.Add(a, uint32(c))) = aL
	m.StepsLeft = b - 1
	c5 = Fn18322(m, 8984853, c)
	a = m.M
	b = m.StepsLeft
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
b:
	m.G0 = c + 384
	m.StepsLeft = b
	return
m:
	*(*int32)(unsafe.Add(a, uint32(c)+372)) = 32
	*(*int32)(unsafe.Add(a, uint32(c)+368)) = l1 - 1
	m.StepsLeft = b - 1
	aN = Fn18322(m, 8765580, c+368)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO == 0 {
		goto n
	}
a:
	m.StepsLeft = b
	return
y:
	aI = 1
	aJ = *(*int32)(unsafe.Add(a, uint32(e)))
	c4 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if uint32(aI) < uint32(c4) {
		goto B
	}
	aK = f
C:
	e = aJ + 8
	f = aK
	goto o
x:
	cW = *(*int32)(unsafe.Add(a, uint32(e)))
	cX = *(*int32)(unsafe.Add(a, uint32(cW)+12))
	m.StepsLeft = b - 1
	aF = Fn4610(m, 13593540, cX)
	a = m.M
	b = m.StepsLeft
	if aF == 0 {
		goto D
	}
	cY = *(*int32)(unsafe.Add(a, uint32(aF)))
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)+8))
	L = cZ
E:
	c0 = *(*int32)(unsafe.Add(a, uint32(e)))
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)+8))
	if L != 0 {
		goto F
	}
	aG = 8555252
G:
	*(*int32)(unsafe.Add(a, uint32(c)+360)) = aG
	*(*int32)(unsafe.Add(a, uint32(c)+356)) = c1
	if f != 0 {
		goto H
	}
	aH = 8993003
I:
	*(*int32)(unsafe.Add(a, uint32(c)+352)) = aH
	m.StepsLeft = b - 1
	c2 = Fn18322(m, 8987742, c+352)
	a = m.M
	b = m.StepsLeft
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	goto b
w:
	h = *(*int32)(unsafe.Add(a, uint32(e)))
	p = *(*int32)(unsafe.Add(a, uint32(h)+16))
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(p)+19)))
	if bE&16 == 0 {
		goto g
	}
	bF = *(*int32)(unsafe.Add(a, uint32(p)+228))
	if bF != 0 {
		goto g
	}
	bG = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bH = *(*int32)(unsafe.Add(a, uint32(h)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+344)) = bH
	*(*int32)(unsafe.Add(a, uint32(c)+340)) = bG
	if f != 0 {
		goto J
	}
	ab = 8993003
K:
	*(*int32)(unsafe.Add(a, uint32(c)+336)) = ab
	m.StepsLeft = b - 1
	bI = Fn18322(m, 8988063, c+336)
	a = m.M
	b = m.StepsLeft
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	goto b
v:
	g = *(*int32)(unsafe.Add(a, uint32(e)))
	y = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if y&64 == 0 {
		goto L
	}
M:
	be = *(*int32)(unsafe.Add(a, uint32(g)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = be
	if f != 0 {
		goto N
	}
	U = 8993003
O:
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = U
	m.StepsLeft = b - 1
	bf = Fn18322(m, 8954286, c+160)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	V = l1 + 1
	bh = *(*int32)(unsafe.Add(a, uint32(g)+20))
	bi = *(*int32)(unsafe.Add(a, uint32(g)+16))
	j = bi
	z = bh
	v = u
	W = u
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if z != 0 {
		goto Q
	}
	A = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if A&64 != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = A & -97
	bx = *(*int32)(unsafe.Add(a, uint32(g)))
	aa = bx - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = aa
	if aa == 0 {
		goto R
	}
	if A&-1008 != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn4665(m, g)
	a = m.M
	b = m.StepsLeft
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
d:
	if 2 <= l1 {
		goto S
	}
T:
	m.StepsLeft = b - 1
	bC = Fn1311(m, 8953775, 2)
	a = m.M
	b = m.StepsLeft
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	goto b
u:
	a2 = *(*int32)(unsafe.Add(a, uint32(e)))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = a3
	if f != 0 {
		goto U
	}
	S = 8993003
V:
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = S
	m.StepsLeft = b - 1
	a4 = Fn18322(m, 8943416, c+96)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(e)))
	a6 = *(*int32)(unsafe.Add(a, uint32(T)+12))
	m.StepsLeft = b - 1
	a7 = Fn1311(m, T+16, a6)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	a9 = Fn1311(m, 8990901, 2)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	goto b
t:
	c7 = *(*float64)(unsafe.Add(a, uint32(e)))
	if f != 0 {
		goto W
	}
	R = 8993003
X:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = R
	aZ = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = aZ
	*(*float64)(unsafe.Add(a, uint32(c)+88)) = c7
	m.StepsLeft = b - 1
	a0 = Fn18322(m, 8988130, c+80)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	goto b
s:
	aW = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = aW
	if f != 0 {
		goto Y
	}
	Q = 8993003
Z:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = Q
	m.StepsLeft = b - 1
	aX = Fn18322(m, 8988017, c - -64)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	goto b
p:
	if f != 0 {
		goto aa
	}
	P = 8993003
ab:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = P
	m.StepsLeft = b - 1
	aU = Fn18322(m, 8975443, c+48)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	goto b
r:
	if f != 0 {
		goto ac
	}
	O = 8993003
ad:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = O
	m.StepsLeft = b - 1
	aS = Fn18322(m, 8987915, c+32)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	goto b
q:
	if f != 0 {
		goto ae
	}
	N = 8993003
af:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = N
	m.StepsLeft = b - 1
	aQ = Fn18322(m, 8987929, c+16)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	goto b
ae:
	N = 8932008
	goto af
ac:
	O = 8932008
	goto ad
aa:
	P = 8932008
	goto ab
Y:
	Q = 8932008
	goto Z
W:
	R = 8932008
	goto X
U:
	S = 8932008
	goto V
L:
	if y&32 == 0 {
		*(*int32)(unsafe.Add(a, uint32(g)+4)) = y | 32
		bd = *(*int32)(unsafe.Add(a, uint32(g)))
		*(*int32)(unsafe.Add(a, uint32(g))) = bd + 1
		goto M
	}
	m.StepsLeft = b - 1
	bb = Fn1311(m, 8987470, 12)
	a = m.M
	b = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	goto b
N:
	U = 8932008
	goto O
Q:
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if bj&4 != 0 {
		goto ag
	}
	bk = *(*int32)(unsafe.Add(a, uint32(j)+20))
	bl = *(*int32)(unsafe.Add(a, uint32(j)+16))
	X = bl
	Y = v
	o = bk
	Z = j + 24
ah:
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if bm != 0 {
		goto ai
	}
aj:
	j = Z
	z = z - 1
	v = Y
	W = o
	goto P
ag:
	X = v
	Y = v + 1
	o = W
	Z = j + 16
	goto ah
ai:
	if o == 0 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(c)+148)) = 32
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = V
	m.StepsLeft = b - 1
	bp = Fn18322(m, 8940192, c+144)
	a = m.M
	b = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	br = *(*int32)(unsafe.Add(a, uint32(o)+12))
	m.StepsLeft = b - 1
	bs = Fn1311(m, o+16, br)
	a = m.M
	b = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	bu = Fn18322(m, 8983175, 0)
	a = m.M
	b = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
al:
	m.StepsLeft = b - 1
	Fn1907(m, j, l1+2)
	a = m.M
	b = m.StepsLeft
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	goto aj
ak:
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = X
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = 32
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = V
	m.StepsLeft = b - 1
	bn = Fn18322(m, 8983164, c+128)
	a = m.M
	b = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	goto al
R:
	m.StepsLeft = b - 1
	Fn4681(m, g)
	a = m.M
	b = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	goto d
S:
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = 32
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = l1 - 1
	m.StepsLeft = b - 1
	bA = Fn18322(m, 8765580, c+112)
	a = m.M
	b = m.StepsLeft
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	goto T
g:
	ac = *(*int32)(unsafe.Add(a, uint32(h)+16))
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+19)))
	if bK&64 != 0 {
		goto am
	}
	k = 0
an:
	if k != 0 {
		goto ao
	}
	ae = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if ae&32 == 0 {
		goto ap
	}
aq:
	m.StepsLeft = b - 1
	bM = Fn1311(m, 8987470, 12)
	a = m.M
	b = m.StepsLeft
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	goto b
J:
	ab = 8932008
	goto K
h:
	m.StepsLeft = b - 1
	d = Fn4475(m, e, 0)
	a = m.M
	b = m.StepsLeft
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(p)+19)))
	if bP&16 != 0 {
		goto ar
	}
	bX = *(*int32)(unsafe.Add(a, uint32(B)+20))
	bY = *(*int32)(unsafe.Add(a, uint32(bX)+68))
	m.StepsLeft = b - 1
	q = m.T0[bY].(func(*base.Module, int32) int32)(m, B)
	a = m.M
	b = m.StepsLeft
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(e)))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	if 1073741824 <= uint32(ak) {
		goto as
	}
	am = 8993003
at:
	if f != 0 {
		goto au
	}
	an = 8993003
av:
	b0 = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	if d != 0 {
		goto aw
	}
	aq = 0
ax:
	*(*int32)(unsafe.Add(a, uint32(c+304))) = aq
	*(*int32)(unsafe.Add(a, uint32(c)+300)) = b0
	*(*int32)(unsafe.Add(a, uint32(c)+292)) = am
	*(*int32)(unsafe.Add(a, uint32(c)+288)) = an
	*(*int32)(unsafe.Add(a, uint32(c)+296)) = q
	m.StepsLeft = b - 1
	b4 = Fn18322(m, 8954301, c+288)
	a = m.M
	b = m.StepsLeft
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(q)+4)))
	if b6&64 != 0 {
		goto e
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(q)))
	ar = b7 - 1
	*(*int32)(unsafe.Add(a, uint32(q))) = ar
	if ar != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn4966(m, q)
	a = m.M
	b = m.StepsLeft
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
e:
	if d == 0 {
		goto f
	}
	G = l1 + 1
	b9 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	ca = *(*int32)(unsafe.Add(a, uint32(d)+16))
	i = ca
	H = b9
	as = 0
	w = u
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if H != 0 {
		goto az
	}
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if cN&64 != 0 {
		goto f
	}
	cO = *(*int32)(unsafe.Add(a, uint32(d)))
	aE = cO - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = aE
	if aE != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn4600(m, d)
	a = m.M
	b = m.StepsLeft
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
f:
	if 2 <= l1 {
		goto aA
	}
aB:
	m.StepsLeft = b - 1
	cS = Fn1311(m, 8953775, 2)
	a = m.M
	b = m.StepsLeft
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	if k != 0 {
		goto aC
	}
	cV = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = cV & -33
	goto b
ap:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = ae | 32
	goto h
am:
	bL = *(*int32)(unsafe.Add(a, uint32(ac)+24))
	k = h + bL<<4 + 44
	goto an
ao:
	ad = *(*int32)(unsafe.Add(a, uint32(k)))
	if ad&32 != 0 {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = ad | 32
	goto h
ar:
	bQ = *(*int32)(unsafe.Add(a, uint32(B)+32))
	bR = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if d != 0 {
		goto aD
	}
	ah = 0
aE:
	*(*int32)(unsafe.Add(a, uint32(c)+332)) = ah
	*(*int32)(unsafe.Add(a, uint32(c)+328)) = bQ
	*(*int32)(unsafe.Add(a, uint32(c)+324)) = bR
	if f != 0 {
		goto aF
	}
	ai = 8993003
aG:
	*(*int32)(unsafe.Add(a, uint32(c)+320)) = ai
	m.StepsLeft = b - 1
	bV = Fn18322(m, 8954328, c+320)
	a = m.M
	b = m.StepsLeft
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	goto e
aD:
	af = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if af&32 != 0 {
		goto aH
	}
	if d == 13689448 {
		goto aI
	}
	bU = *(*int32)(unsafe.Add(a, uint32(d)+24))
	ag = bU
aJ:
	D = ag
i:
	ah = D
	goto aE
aH:
	m.StepsLeft = b - 1
	C = Fn4562(m, d)
	a = m.M
	b = m.StepsLeft
	bS = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if C != bS {
		ag = C
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = af & -33
	D = C
	goto i
aI:
	m.StepsLeft = b - 1
	bT = Fn4562(m, 13689448)
	a = m.M
	b = m.StepsLeft
	D = bT
	goto i
aF:
	ai = 8932008
	goto aG
as:
	if ak&1073741824 != 0 {
		goto aK
	}
	al = 8945819
aL:
	am = al
	goto at
aK:
	al = 8945331
	goto aL
au:
	an = 8932008
	goto av
aw:
	ao = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ao&32 != 0 {
		goto aM
	}
	if d == 13689448 {
		goto aN
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	ap = b3
aO:
	F = ap
j:
	aq = F
	goto ax
aM:
	m.StepsLeft = b - 1
	E = Fn4562(m, d)
	a = m.M
	b = m.StepsLeft
	b1 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if E != b1 {
		ap = E
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ao & -33
	F = E
	goto j
aN:
	m.StepsLeft = b - 1
	b2 = Fn4562(m, 13689448)
	a = m.M
	b = m.StepsLeft
	F = b2
	goto j
az:
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if cb&4 != 0 {
		goto aP
	}
	cc = *(*int32)(unsafe.Add(a, uint32(i)+20))
	cd = *(*int32)(unsafe.Add(a, uint32(i)+16))
	l = cc
	at = cd
	au = w
	av = i + 24
aQ:
	aw = 0
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if ax != 12 {
		goto aR
	}
	r = *(*int32)(unsafe.Add(a, uint32(i)))
	if l == 0 {
		t = r
		x = aw
		goto k
	}
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(s)+15)))
	if ce&64 != 0 {
		goto aS
	}
	cg = *(*int32)(unsafe.Add(a, uint32(s)+16))
	ch = *(*int32)(unsafe.Add(a, uint32(cg)+184))
	ay = *(*int32)(unsafe.Add(a, uint32(ch+(r-s-32)>>2)))
	if ay != 0 {
		J = ay
		goto aT
	}
	m.StepsLeft = b - 1
	ci = Fn4405(m, s, r)
	a = m.M
	b = m.StepsLeft
	I = ci
aU:
	if I == 0 {
		goto aV
	}
	J = I
aT:
	cj = *(*int32)(unsafe.Add(a, uint32(J)+28))
	if cj&33554431 != 0 {
		az = J
		goto aW
	}
aV:
	az = 0
aW:
	t = r
	x = az
k:
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(t)+8)))
	if ck|x == 0 {
		goto c
	}
	if l == 0 {
		goto aX
	}
	m.StepsLeft = b - 1
	cn = Fn4803(m, l, c+376, c+380, 0)
	a = m.M
	b = m.StepsLeft
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+276)) = 32
	*(*int32)(unsafe.Add(a, uint32(c)+272)) = G
	m.StepsLeft = b - 1
	cp = Fn18322(m, 8778356, c+272)
	a = m.M
	b = m.StepsLeft
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)+376))
	aA = 0
	if cn|base.B2i32(K == aA) == aA {
		goto aY
	}
	m.StepsLeft = b - 1
	cw = Fn18322(m, 8943434, 0)
	a = m.M
	b = m.StepsLeft
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	cy = *(*int32)(unsafe.Add(a, uint32(l)+12))
	m.StepsLeft = b - 1
	cz = Fn1311(m, l+16, cy)
	a = m.M
	b = m.StepsLeft
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	cB = Fn18322(m, 8943434, 0)
	a = m.M
	b = m.StepsLeft
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
l:
	cD = *(*int32)(unsafe.Add(a, _consts[15]))
	m.StepsLeft = b - 1
	cE = m.T0[cD].(func(*base.Module, int32, int32) int32)(m, 8983176, 4)
	a = m.M
	b = m.StepsLeft
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
aZ:
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(t)+8)))
	if cG == 0 {
		goto a0
	}
	m.StepsLeft = b - 1
	Fn1907(m, t, l1+2)
	a = m.M
	b = m.StepsLeft
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
c:
	i = av
	H = H - 1
	as = l
	w = au
	goto ay
aP:
	l = as
	at = w
	au = w + 1
	av = i + 16
	goto aQ
aR:
	if ax != 0 {
		t = i
		x = aw
		goto k
	}
	goto c
aS:
	m.StepsLeft = b - 1
	cf = Fn4417(m, s, r)
	a = m.M
	b = m.StepsLeft
	I = cf
	goto aU
aX:
	*(*int32)(unsafe.Add(a, uint32(c)+232)) = at
	*(*int32)(unsafe.Add(a, uint32(c)+228)) = 32
	*(*int32)(unsafe.Add(a, uint32(c)+224)) = G
	m.StepsLeft = b - 1
	cl = Fn18322(m, 8983164, c+224)
	a = m.M
	b = m.StepsLeft
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	goto aZ
aY:
	aB = *(*int32)(unsafe.Add(a, uint32(c)+380))
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if cr == 42 {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(c)+260)) = K
	*(*int32)(unsafe.Add(a, uint32(c)+256)) = aB
	m.StepsLeft = b - 1
	cu = Fn18322(m, 8647363, c+256)
	a = m.M
	b = m.StepsLeft
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	goto l
a1:
	*(*int32)(unsafe.Add(a, uint32(c)+240)) = aB
	m.StepsLeft = b - 1
	cs = Fn18322(m, 8727638, c+240)
	a = m.M
	b = m.StepsLeft
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	goto l
a0:
	c8 = *(*int64)(unsafe.Add(a, uint32(x)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+216)) = c8
	m.StepsLeft = b - 1
	n = Fn4801(m, c+216)
	a = m.M
	b = m.StepsLeft
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+200)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+196)) = 32
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = G
	m.StepsLeft = b - 1
	cI = Fn18322(m, 8988081, c+192)
	a = m.M
	b = m.StepsLeft
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if aC&64 != 0 {
		goto c
	}
	cK = *(*int32)(unsafe.Add(a, uint32(n)))
	aD = cK - 1
	*(*int32)(unsafe.Add(a, uint32(n))) = aD
	if aD != 0 {
		goto c
	}
	if aC&128 != 0 {
		goto a2
	}
	m.StepsLeft = b - 1
	Fn4966(m, n)
	a = m.M
	b = m.StepsLeft
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	goto c
a2:
	m.StepsLeft = b - 1
	Fn18598(m, n)
	a = m.M
	b = m.StepsLeft
	goto c
aA:
	*(*int32)(unsafe.Add(a, uint32(c)+180)) = 32
	*(*int32)(unsafe.Add(a, uint32(c)+176)) = l1 - 1
	m.StepsLeft = b - 1
	cQ = Fn18322(m, 8765580, c+176)
	a = m.M
	b = m.StepsLeft
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	goto aB
aC:
	cU = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = cU & -33
	goto b
D:
	L = 0
	goto E
F:
	aG = L
	goto G
H:
	aH = 8932008
	goto I
B:
	aK = aI
	goto C
z:
	aL = 8932008
	goto A
}
func Fn2086(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aO, fq, l, fr, fs, ft, fu, cz, fv, cA, fw, fx, fy, fz, cB, aP int32
	var aQ, fA, cC, cD, fB, aR, k, fC, t, fD, cE, cF, cG, cH, cI, cJ int32
	var aS, fE, n, i, cK, cL, cM, cN, cO, fF, fG, fH, cP, cQ, fI, fJ int32
	var g, aT, c, fK, j, aU, cR, S, cS, T, cT, cU, aV, aW, cV, aX int32
	var cW, aY, fL, aZ, u, a0, fM, fN, a1, cX, U, cY, V, cZ, c0, a2 int32
	var a3, c1, a4, c2, a5, fO, a6, v, a7, fP, fQ, a8, c3, W, c4, X int32
	var c5, c6, a9, ba, c7, bb, c8, bc, fR, bd, w, be, fS, fT, bf, c9 int32
	var Y, da, Z, db, dc, bg, bh, dd, bi, de, bj, fU, bk, x, bl, fV int32
	var fW, bm, df, aa, dg, ab, dh, di, bn, bo, dj, bp, dk, bq, fX, br int32
	var y, bs, fY, bt, dl, ac, dm, ad, dn, do, bu, bv, dp, bw, dq, bx int32
	var fZ, by, z, bz, f0, f1, bA, dr, ae, ds, af, dt, du, bB, bC, dv int32
	var bD, dw, bE, f2, bF, A, bG, f3, B, ag, dx, ah, dy, ai, dz, dA int32
	var bH, bI, dB, bJ, dC, bK, f4, bL, C, bM, f5, f6, f7, f8, f9, ga int32
	var d, aj, bN, dD, ak, dE, al, dF, dG, bO, bP, dH, bQ, dI, bR, gb int32
	var bS, D, bT, gc, E, am, dJ, an, dK, ao, dL, dM, bU, bV, dN, bW int32
	var dO, bX, gd, bY, F, bZ, ge, gf, e, ap, b0, dP, aq, dQ, ar, dR int32
	var dS, b1, b2, dT, b3, dU, b4, gg, b5, G, b6, gh, H, as, dV, at int32
	var dW, au, dX, dY, b7, b8, dZ, b9, d0, ca, gi, cb, I, cc, gj, gk int32
	var gl, gm, gn, gp, f, av, cd, d1, aw, d2, ax, d3, d4, ce, cf, d5 int32
	var cg, d6, ch, gq, ci, J, cj, gr, K, ay, d7, az, d8, aA, d9, ea int32
	var ck, cl, eb, cm, ec, cn, gs, co, L, cp, gt, gu, gv, ed, gw, gx int32
	var gy, p, gz, aB, cq, gA, gB, gC, aC, aD, ee, aE, ef, eg, eh, ei int32
	var gD, gE, gF, aF, aG, aH, ej, ek, gG, gH, gI, gJ, gK, q, gL, h int32
	var el, em, en, r, eo, aI, ep, s, cr, eq, er, cs, es, et, eu, ev int32
	var ct, ew, gM, ex, ey, ez, cu, eA, gN, eB, eC, N, gO, eD, cv, eE int32
	var eF, aJ, gP, o, eG, cw, eH, eI, eJ, eK, cx, eL, aK, eM, O, aL int32
	var eN, eO, eP, eQ, eR, eS, eT, eU, cy, eV, gQ, gR, gS, gT, gU, gV int32
	var gW, gX, gY, gZ, aM, P, g0, g1, aN, Q, eW, g2, R int32
	var g3, eX, g4, eY, g5, g6, eZ, g7, e0, g8, g9, e1, ha, e2, hb, hc int64
	var e3, hd, e4, he, hf, e5, hg, e6, hh, hi, e7, hj, e8, hk, hl, e9 int64
	var hm, fa, hn, ho, fb, hp, fc, hq, hr, fd, hs, fe, ht, hu, ff, hv int64
	var fg, hw, hx, fh, hy, fi, hz, hA, fj, hB, fk, hC, hD, fl, hE, fm int64
	var hF, hG, fn, hH, fo, hI, hJ, hK, hL, hM, hN, hO, hP, hQ, fp, hR int64
	var hS, hT, hU, hV, hW, hX, hY, hZ, h0, h1, h2, h3, h4, h5 int64
	_, _ = fF, gu
	aO = 0
	fq = m.G0
	l = fq - 48
	m.G0 = l
	if l0 == aO {
		goto Q
	}
	fr = *(*int32)(unsafe.Add(a, uint32(l0)))
	if fr == 0 {
		goto R
	}
	fs = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(fs) < 4 {
		goto S
	}
	ft = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if ft != 0 {
		goto m
	}
	fu = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if fu == 0 {
		goto m
	}
	k = -18
a:
	if k != 0 {
		R = k
		goto c
	}
	if 2 < uint32(l1) {
		R = -26
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l)+36)) = l1
	fC = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = fC
	t = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l)+28)) = t
	fD = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = fD
	cE = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l)+32)) = cE
	cF = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	cG = t << 3
	if uint32(cG) < uint32(cF) {
		goto T
	}
	cH = cG
U:
	cI = 2
	cJ = t << (uint(cI) % 32)
	aS = base.I32_div_u_s(cH, cJ)
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = aS
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = aS << (uint(cI) % 32)
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = aS * cJ
	if uint32(t) < uint32(cE) {
		goto V
	}
W:
	fE = m.G0
	n = fE - 80
	m.G0 = n
	i = l + 4
	cK = 0
	if base.B2i32(i == cK)|base.B2i32(l0 == cK) != 0 {
		q = -25
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(i)+40)) = l0
	cL = -22
	cM = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if 4194303 < uint32(cM) {
		q = cL
		goto d
	}
	cN = cM << 10
	cO = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if cO != 0 {
		goto X
	}
	m.StepsLeft = b - 1
	cP = Fn18597(m, cN)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(i))) = cP
	cQ = cP
Y:
	if cQ == 0 {
		q = cL
		goto d
	}
	fI = *(*int32)(unsafe.Add(a, uint32(i)+32))
	fJ = m.G0
	g = fJ - 256
	m.G0 = g
	aT = 0
	if base.B2i32(n == aT)|base.B2i32(l0 == aT) == aT {
		goto Z
	}
aa:
	m.G0 = g + 256
	ed = 0
	gw = *(*int32)(unsafe.Add(a, _consts[16]))
	if gw != 0 {
		goto ab
	}
ac:
	gy = m.G0
	p = gy - 1024
	m.G0 = p
	gz = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if gz != 0 {
		goto ad
	}
ae:
	gH = *(*int32)(unsafe.Add(a, _consts[16]))
	if gH != 0 {
		goto af
	}
ag:
	m.G0 = p + 1024
	gJ = *(*int32)(unsafe.Add(a, _consts[16]))
	if gJ == 0 {
		q = ed
		goto d
	}
	m.StepsLeft = b - 1
	Fn2077(m, n, 72)
	a = m.M
	b = m.StepsLeft
	gK = m.ExcPending
	if gK != 0 {
		goto b
	}
	q = ed
d:
	m.G0 = n + 80
	if q != 0 {
		R = q
		goto c
	}
	gL = m.G0
	h = gL - 80
	m.G0 = h
	el = -25
	if i == 0 {
		aJ = el
		goto n
	}
	em = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if em == 0 {
		aJ = el
		goto n
	}
	en = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if en != 0 {
		goto ah
	}
ai:
	aJ = 0
n:
	m.G0 = h + 80
	if aJ != 0 {
		R = aJ
		goto c
	}
	gP = m.G0
	o = gP - 2048
	m.G0 = o
	eG = 0
	if base.B2i32(l0 == eG)|base.B2i32(i == eG) != 0 {
		goto e
	}
	cw = 1024
	eH = *(*int32)(unsafe.Add(a, uint32(i)))
	eI = *(*int32)(unsafe.Add(a, uint32(i)+20))
	eJ = eI << 10
	base.MemoryCopy(m, o+cw, eH+eJ-cw, cw)
	eK = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if 2 <= uint32(eK) {
		goto aj
	}
ak:
	cy = 1024
	eV = o + cy
	base.MemoryCopy(m, o, eV, cy)
	gQ = *(*int32)(unsafe.Add(a, uint32(l0)))
	gR = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	Fn2071(m, gQ, gR, o, cy)
	a = m.M
	b = m.StepsLeft
	gS = m.ExcPending
	if gS != 0 {
		goto b
	}
	gT = *(*int32)(unsafe.Add(a, _consts[16]))
	if gT != 0 {
		goto al
	}
am:
	gW = *(*int32)(unsafe.Add(a, uint32(i)+12))
	gX = *(*int32)(unsafe.Add(a, uint32(i)))
	aN = gW << 10
	Q = gX
f:
	eW = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if eW != 0 {
		goto an
	}
	m.StepsLeft = b - 1
	Fn18598(m, Q)
	a = m.M
	b = m.StepsLeft
e:
	m.G0 = o + 2048
	R = 0
c:
	m.G0 = l + 48
	m.StepsLeft = b
	return R
Q:
	k = -25
	goto a
R:
	k = -1
	goto a
S:
	k = -2
	goto a
m:
	cz = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	fv = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if fv == 0 {
		goto ao
	}
	if uint32(cz) < 8 {
		goto ap
	}
	fw = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if fw != 0 {
		goto o
	}
	fx = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if fx == 0 {
		goto o
	}
	k = -20
	goto a
ao:
	if cz != 0 {
		goto aq
	}
	cA = -6
ar:
	k = cA
	goto a
aq:
	cA = -19
	goto ar
ap:
	k = -6
	goto a
o:
	fy = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if fy != 0 {
		goto as
	}
	fz = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if fz != 0 {
		k = -21
		goto a
	}
as:
	cB = -14
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if uint32(aP) < 8 {
		aR = cB
		goto g
	}
	if 2097152 < uint32(aP) {
		goto at
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if uint32(aP) < uint32(aQ<<3) {
		aR = cB
		goto g
	}
	fA = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if fA == 0 {
		goto au
	}
	if aQ == 0 {
		goto av
	}
	if 16777215 < uint32(aQ) {
		goto aw
	}
	cC = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if cC == 0 {
		goto ax
	}
	if 16777215 < uint32(cC) {
		goto ay
	}
	cD = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	fB = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if fB != 0 {
		goto az
	}
	if cD == 0 {
		goto p
	}
	k = -24
	goto a
g:
	k = aR
	goto a
at:
	k = -15
	goto a
au:
	k = -12
	goto a
av:
	k = -16
	goto a
aw:
	k = -17
	goto a
ax:
	k = -28
	goto a
ay:
	k = -29
	goto a
p:
	aR = 0
	goto g
az:
	if cD != 0 {
		goto p
	}
	k = -23
	goto a
T:
	cH = cF
	goto U
V:
	*(*int32)(unsafe.Add(a, uint32(l)+32)) = t
	goto W
X:
	m.StepsLeft = b - 1
	fF = m.T0[cO].(func(*base.Module, int32, int32) int32)(m, i, cN)
	a = m.M
	b = m.StepsLeft
	fG = m.ExcPending
	if fG == 0 {
		fH = *(*int32)(unsafe.Add(a, uint32(i)))
		cQ = fH
		goto Y
	}
b:
	m.StepsLeft = b
	return 0
Z:
	c = g + 16
	if c != 0 {
		goto aA
	}
aB:
	fK = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = fK
	j = g + 12
	aU = 4
	cR = 0
	if base.B2i32(c == cR)|base.B2i32(j == cR) != 0 {
		goto q
	}
	g3 = *(*int64)(unsafe.Add(a, uint32(c)+80))
	if g3 != 0 {
		goto q
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)+224))
	if uint32(S+aU) < 129 {
		aZ = j
		u = aU
		a0 = S
		goto r
	}
	cS = g + 112
	T = 128 - S
	if T != 0 {
		goto aC
	}
aD:
	eX = *(*int64)(unsafe.Add(a, uint32(c)+64))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = eX + 128
	g4 = *(*int64)(unsafe.Add(a, uint32(c)+72))
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = g4 + base.I64_extend_i32_u(base.B2i32(18446744073709551487 < uint64(eX)))
	m.StepsLeft = b - 1
	Fn2069(m, c, cS)
	a = m.M
	b = m.StepsLeft
	cT = 0
	*(*int32)(unsafe.Add(a, uint32(c)+224)) = cT
	cU = j + T
	aV = aU - T
	if uint32(aV) < 129 {
		aZ = cU
		u = aV
		a0 = cT
		goto r
	}
	aW = cU
	cV = aV
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eY = *(*int64)(unsafe.Add(a, uint32(c)+64))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = eY + 128
	g5 = *(*int64)(unsafe.Add(a, uint32(c)+72))
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = g5 + base.I64_extend_i32_u(base.B2i32(18446744073709551487 < uint64(eY)))
	m.StepsLeft = b - 1
	Fn2069(m, c, aW)
	a = m.M
	b = m.StepsLeft
	aX = 128
	cW = aW + aX
	aY = cV - aX
	if uint32(aX) < uint32(aY) {
		aW = cW
		cV = aY
		goto aE
	}
	fL = *(*int32)(unsafe.Add(a, uint32(c)+224))
	aZ = cW
	u = aY
	a0 = fL
r:
	if u != 0 {
		goto aF
	}
aG:
	fM = *(*int32)(unsafe.Add(a, uint32(c)+224))
	*(*int32)(unsafe.Add(a, uint32(c)+224)) = fM + u
q:
	fN = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = fN
	a1 = 4
	cX = 0
	if base.B2i32(c == cX)|base.B2i32(j == cX) != 0 {
		goto s
	}
	g6 = *(*int64)(unsafe.Add(a, uint32(c)+80))
	if g6 != 0 {
		goto s
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)+224))
	if uint32(U+a1) < 129 {
		a6 = j
		v = a1
		a7 = U
		goto t
	}
	cY = g + 112
	V = 128 - U
	if V != 0 {
		goto aH
	}
aI:
	eZ = *(*int64)(unsafe.Add(a, uint32(c)+64))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = eZ + 128
	g7 = *(*int64)(unsafe.Add(a, uint32(c)+72))
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = g7 + base.I64_extend_i32_u(base.B2i32(18446744073709551487 < uint64(eZ)))
	m.StepsLeft = b - 1
	Fn2069(m, c, cY)
	a = m.M
	b = m.StepsLeft
	cZ = 0
	*(*int32)(unsafe.Add(a, uint32(c)+224)) = cZ
	c0 = j + V
	a2 = a1 - V
	if uint32(a2) < 129 {
		a6 = c0
		v = a2
		a7 = cZ
		goto t
	}
	a3 = c0
	c1 = a2
aJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e0 = *(*int64)(unsafe.Add(a, uint32(c)+64))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = e0 + 128
	g8 = *(*int64)(unsafe.Add(a, uint32(c)+72))
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = g8 + base.I64_extend_i32_u(base.B2i32(18446744073709551487 < uint64(e0)))
	m.StepsLeft = b - 1
	Fn2069(m, c, a3)
	a = m.M
	b = m.StepsLeft
	a4 = 128
	c2 = a3 + a4
	a5 = c1 - a4
	if uint32(a4) < uint32(a5) {
		a3 = c2
		c1 = a5
		goto aJ
	}
	fO = *(*int32)(unsafe.Add(a, uint32(c)+224))
	a6 = c2
	v = a5
	a7 = fO
t:
	if v != 0 {
		goto aK
	}
aL:
	fP = *(*int32)(unsafe.Add(a, uint32(c)+224))
	*(*int32)(unsafe.Add(a, uint32(c)+224)) = fP + v
s:
	fQ = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = fQ
	a8 = 4
	c3 = 0
	if base.B2i32(c == c3)|base.B2i32(j == c3) != 0 {
		goto u
	}
	g9 = *(*int64)(unsafe.Add(a, uint32(c)+80))
	if g9 != 0 {
		goto u
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)+224))
	if uint32(W+a8) < 129 {
		bd = j
		w = a8
		be = W
		goto v
	}
	c4 = g + 112
	X = 128 - W
	if X != 0 {
		goto aM
	}
aN:
	e1 = *(*int64)(unsafe.Add(a, uint32(c)+64))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = e1 + 128
	ha = *(*int64)(unsafe.Add(a, uint32(c)+72))
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = ha + base.I64_extend_i32_u(base.B2i32(18446744073709551487 < uint64(e1)))
	m.StepsLeft = b - 1
	Fn2069(m, c, c4)
	a = m.M
	b = m.StepsLeft
	c5 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+224)) = c5
	c6 = j + X
	a9 = a8 - X
	if uint32(a9) < 129 {
		bd = c6
		w = a9
		be = c5
		goto v
	}
	ba = c6
	c7 = a9
aO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e2 = *(*int64)(unsafe.Add(a, uint32(c)+64))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = e2 + 128
	hb = *(*int64)(unsafe.Add(a, uint32(c)+72))
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = hb + base.I64_extend_i32_u(base.B2i32(18446744073709551487 < uint64(e2)))
	m.StepsLeft = b - 1
	Fn2069(m, c, ba)
	a = m.M
	b = m.StepsLeft
	bb = 128
	c8 = ba + bb
	bc = c7 - bb
	if uint32(bb) < uint32(bc) {
		ba = c8
		c7 = bc
		goto aO
	}
	fR = *(*int32)(unsafe.Add(a, uint32(c)+224))
	bd = c8
	w = bc
	be = fR
v:
	if w != 0 {
		goto aP
	}
aQ:
	fS = *(*int32)(unsafe.Add(a, uint32(c)+224))
	*(*int32)(unsafe.Add(a, uint32(c)+224)) = fS + w
u:
	fT = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = fT
	bf = 4
	c9 = 0
	if base.B2i32(c == c9)|base.B2i32(j == c9) != 0 {
		goto w
	}
	hc = *(*int64)(unsafe.Add(a, uint32(c)+80))
	if hc != 0 {
		goto w
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)+224))
	if uint32(Y+bf) < 129 {
		bk = j
		x = bf
		bl = Y
		goto x
	}
	da = g + 112
	Z = 128 - Y
	if Z != 0 {
		goto aR
	}
aS:
	e3 = *(*int64)(unsafe.Add(a, uint32(c)+64))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = e3 + 128
	hd = *(*int64)(unsafe.Add(a, uint32(c)+72))
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = hd + base.I64_extend_i32_u(base.B2i32(18446744073709551487 < uint64(e3)))
	m.StepsLeft = b - 1
	Fn2069(m, c, da)
	a = m.M
	b = m.StepsLeft
	db = 0
	*(*int32)(unsafe.Add(a, uint32(c)+224)) = db
	dc = j + Z
	bg = bf - Z
	if uint32(bg) < 129 {
		bk = dc
		x = bg
		bl = db
		goto x
	}
	bh = dc
	dd = bg
aT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e4 = *(*int64)(unsafe.Add(a, uint32(c)+64))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = e4 + 128
	he = *(*int64)(unsafe.Add(a, uint32(c)+72))
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = he + base.I64_extend_i32_u(base.B2i32(18446744073709551487 < uint64(e4)))
	m.StepsLeft = b - 1
	Fn2069(m, c, bh)
	a = m.M
	b = m.StepsLeft
	bi = 128
	de = bh + bi
	bj = dd - bi
	if uint32(bi) < uint32(bj) {
		bh = de
		dd = bj
		goto aT
	}
	fU = *(*int32)(unsafe.Add(a, uint32(c)+224))
	bk = de
	x = bj
	bl = fU
x:
	if x != 0 {
		goto aU
	}
aV:
	fV = *(*int32)(unsafe.Add(a, uint32(c)+224))
	*(*int32)(unsafe.Add(a, uint32(c)+224)) = fV + x
w:
	fW = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = fW
	bm = 4
	df = 0
	if base.B2i32(c == df)|base.B2i32(j == df) != 0 {
		goto y
	}
	hf = *(*int64)(unsafe.Add(a, uint32(c)+80))
	if hf != 0 {
		goto y
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)+224))
	if uint32(aa+bm) < 129 {
		br = j
		y = bm
		bs = aa
		goto z
	}
	dg = g + 112
	ab = 128 - aa
	if ab != 0 {
		goto aW
	}
aX:
	e5 = *(*int64)(unsafe.Add(a, uint32(c)+64))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = e5 + 128
	hg = *(*int64)(unsafe.Add(a, uint32(c)+72))
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = hg + base.I64_extend_i32_u(base.B2i32(18446744073709551487 < uint64(e5)))
	m.StepsLeft = b - 1
	Fn2069(m, c, dg)
	a = m.M
	b = m.StepsLeft
	dh = 0
	*(*int32)(unsafe.Add(a, uint32(c)+224)) = dh
	di = j + ab
	bn = bm - ab
	if uint32(bn) < 129 {
		br = di
		y = bn
		bs = dh
		goto z
	}
	bo = di
	dj = bn
aY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e6 = *(*int64)(unsafe.Add(a, uint32(c)+64))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = e6 + 128
	hh = *(*int64)(unsafe.Add(a, uint32(c)+72))
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = hh + base.I64_extend_i32_u(base.B2i32(18446744073709551487 < uint64(e6)))
	m.StepsLeft = b - 1
	Fn2069(m, c, bo)
	a = m.M
	b = m.StepsLeft
	bp = 128
	dk = bo + bp
	bq = dj - bp
	if uint32(bp) < uint32(bq) {
		bo = dk
		dj = bq
		goto aY
	}
	fX = *(*int32)(unsafe.Add(a, uint32(c)+224))
	br = dk
	y = bq
	bs = fX
z:
	if y != 0 {
		goto aZ
	}
a0:
	fY = *(*int32)(unsafe.Add(a, uint32(c)+224))
	*(*int32)(unsafe.Add(a, uint32(c)+224)) = fY + y
y:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = fI
	bt = 4
	dl = 0
	if base.B2i32(c == dl)|base.B2i32(j == dl) != 0 {
		goto A
	}
	hi = *(*int64)(unsafe.Add(a, uint32(c)+80))
	if hi != 0 {
		goto A
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)+224))
	if uint32(ac+bt) < 129 {
		by = j
		z = bt
		bz = ac
		goto B
	}
	dm = g + 112
	ad = 128 - ac
	if ad != 0 {
		goto a1
	}
a2:
	e7 = *(*int64)(unsafe.Add(a, uint32(c)+64))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = e7 + 128
	hj = *(*int64)(unsafe.Add(a, uint32(c)+72))
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = hj + base.I64_extend_i32_u(base.B2i32(18446744073709551487 < uint64(e7)))
	m.StepsLeft = b - 1
	Fn2069(m, c, dm)
	a = m.M
	b = m.StepsLeft
	dn = 0
	*(*int32)(unsafe.Add(a, uint32(c)+224)) = dn
	do = j + ad
	bu = bt - ad
	if uint32(bu) < 129 {
		by = do
		z = bu
		bz = dn
		goto B
	}
	bv = do
	dp = bu
a3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e8 = *(*int64)(unsafe.Add(a, uint32(c)+64))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = e8 + 128
	hk = *(*int64)(unsafe.Add(a, uint32(c)+72))
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = hk + base.I64_extend_i32_u(base.B2i32(18446744073709551487 < uint64(e8)))
	m.StepsLeft = b - 1
	Fn2069(m, c, bv)
	a = m.M
	b = m.StepsLeft
	bw = 128
	dq = bv + bw
	bx = dp - bw
	if uint32(bw) < uint32(bx) {
		bv = dq
		dp = bx
		goto a3
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(c)+224))
	by = dq
	z = bx
	bz = fZ
B:
	if z != 0 {
		goto a4
	}
a5:
	f0 = *(*int32)(unsafe.Add(a, uint32(c)+224))
	*(*int32)(unsafe.Add(a, uint32(c)+224)) = f0 + z
A:
	f1 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = f1
	bA = 4
	dr = 0
	if base.B2i32(c == dr)|base.B2i32(j == dr) != 0 {
		goto C
	}
	hl = *(*int64)(unsafe.Add(a, uint32(c)+80))
	if hl != 0 {
		goto C
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)+224))
	if uint32(ae+bA) < 129 {
		bF = j
		A = bA
		bG = ae
		goto D
	}
	ds = g + 112
	af = 128 - ae
	if af != 0 {
		goto a6
	}
a7:
	e9 = *(*int64)(unsafe.Add(a, uint32(c)+64))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = e9 + 128
	hm = *(*int64)(unsafe.Add(a, uint32(c)+72))
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = hm + base.I64_extend_i32_u(base.B2i32(18446744073709551487 < uint64(e9)))
	m.StepsLeft = b - 1
	Fn2069(m, c, ds)
	a = m.M
	b = m.StepsLeft
	dt = 0
	*(*int32)(unsafe.Add(a, uint32(c)+224)) = dt
	du = j + af
	bB = bA - af
	if uint32(bB) < 129 {
		bF = du
		A = bB
		bG = dt
		goto D
	}
	bC = du
	dv = bB
a8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fa = *(*int64)(unsafe.Add(a, uint32(c)+64))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = fa + 128
	hn = *(*int64)(unsafe.Add(a, uint32(c)+72))
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = hn + base.I64_extend_i32_u(base.B2i32(18446744073709551487 < uint64(fa)))
	m.StepsLeft = b - 1
	Fn2069(m, c, bC)
	a = m.M
	b = m.StepsLeft
	bD = 128
	dw = bC + bD
	bE = dv - bD
	if uint32(bD) < uint32(bE) {
		bC = dw
		dv = bE
		goto a8
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(c)+224))
	bF = dw
	A = bE
	bG = f2
D:
	if A != 0 {
		goto a9
	}
ba:
	f3 = *(*int32)(unsafe.Add(a, uint32(c)+224))
	*(*int32)(unsafe.Add(a, uint32(c)+224)) = f3 + A
C:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if B == 0 {
		goto E
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if ag == 0 {
		goto h
	}
	dx = 0
	if base.B2i32(c == dx)|base.B2i32(B == dx) != 0 {
		goto h
	}
	ho = *(*int64)(unsafe.Add(a, uint32(c)+80))
	if ho != 0 {
		goto h
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)+224))
	if uint32(ah+ag) < 129 {
		bL = B
		C = ag
		bM = ah
		goto F
	}
	dy = g + 112
	ai = 128 - ah
	if ai != 0 {
		goto bb
	}
bc:
	fb = *(*int64)(unsafe.Add(a, uint32(c)+64))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = fb + 128
	hp = *(*int64)(unsafe.Add(a, uint32(c)+72))
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = hp + base.I64_extend_i32_u(base.B2i32(18446744073709551487 < uint64(fb)))
	m.StepsLeft = b - 1
	Fn2069(m, c, dy)
	a = m.M
	b = m.StepsLeft
	dz = 0
	*(*int32)(unsafe.Add(a, uint32(c)+224)) = dz
	dA = B + ai
	bH = ag - ai
	if uint32(bH) < 129 {
		bL = dA
		C = bH
		bM = dz
		goto F
	}
	bI = dA
	dB = bH
bd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fc = *(*int64)(unsafe.Add(a, uint32(c)+64))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = fc + 128
	hq = *(*int64)(unsafe.Add(a, uint32(c)+72))
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = hq + base.I64_extend_i32_u(base.B2i32(18446744073709551487 < uint64(fc)))
	m.StepsLeft = b - 1
	Fn2069(m, c, bI)
	a = m.M
	b = m.StepsLeft
	bJ = 128
	dC = bI + bJ
	bK = dB - bJ
	if uint32(bJ) < uint32(bK) {
		bI = dC
		dB = bK
		goto bd
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(c)+224))
	bL = dC
	C = bK
	bM = f4
F:
	if C != 0 {
		goto be
	}
bf:
	f5 = *(*int32)(unsafe.Add(a, uint32(c)+224))
	*(*int32)(unsafe.Add(a, uint32(c)+224)) = f5 + C
h:
	f6 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+68)))
	if f6&1 == 0 {
		goto E
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f8 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	Fn2077(m, f7, f8)
	a = m.M
	b = m.StepsLeft
	f9 = m.ExcPending
	if f9 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
E:
	ga = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = ga
	d = g + 16
	aj = g + 12
	bN = 4
	dD = 0
	if base.B2i32(d == dD)|base.B2i32(aj == dD) != 0 {
		goto G
	}
	hr = *(*int64)(unsafe.Add(a, uint32(d)+80))
	if hr != 0 {
		goto G
	}
	ak = *(*int32)(unsafe.Add(a, uint32(d)+224))
	if uint32(ak+bN) < 129 {
		bS = aj
		D = bN
		bT = ak
		goto H
	}
	dE = g + 112
	al = 128 - ak
	if al != 0 {
		goto bg
	}
bh:
	fd = *(*int64)(unsafe.Add(a, uint32(d)+64))
	*(*int64)(unsafe.Add(a, uint32(d)+64)) = fd + 128
	hs = *(*int64)(unsafe.Add(a, uint32(d)+72))
	*(*int64)(unsafe.Add(a, uint32(d)+72)) = hs + base.I64_extend_i32_u(base.B2i32(18446744073709551487 < uint64(fd)))
	m.StepsLeft = b - 1
	Fn2069(m, d, dE)
	a = m.M
	b = m.StepsLeft
	dF = 0
	*(*int32)(unsafe.Add(a, uint32(d)+224)) = dF
	dG = aj + al
	bO = bN - al
	if uint32(bO) < 129 {
		bS = dG
		D = bO
		bT = dF
		goto H
	}
	bP = dG
	dH = bO
bi:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fe = *(*int64)(unsafe.Add(a, uint32(d)+64))
	*(*int64)(unsafe.Add(a, uint32(d)+64)) = fe + 128
	ht = *(*int64)(unsafe.Add(a, uint32(d)+72))
	*(*int64)(unsafe.Add(a, uint32(d)+72)) = ht + base.I64_extend_i32_u(base.B2i32(18446744073709551487 < uint64(fe)))
	m.StepsLeft = b - 1
	Fn2069(m, d, bP)
	a = m.M
	b = m.StepsLeft
	bQ = 128
	dI = bP + bQ
	bR = dH - bQ
	if uint32(bQ) < uint32(bR) {
		bP = dI
		dH = bR
		goto bi
	}
	gb = *(*int32)(unsafe.Add(a, uint32(d)+224))
	bS = dI
	D = bR
	bT = gb
H:
	if D != 0 {
		goto bj
	}
bk:
	gc = *(*int32)(unsafe.Add(a, uint32(d)+224))
	*(*int32)(unsafe.Add(a, uint32(d)+224)) = gc + D
G:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if E != 0 {
		goto bl
	}
bm:
	gf = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = gf
	e = g + 16
	ap = g + 12
	b0 = 4
	dP = 0
	if base.B2i32(e == dP)|base.B2i32(ap == dP) != 0 {
		goto I
	}
	hx = *(*int64)(unsafe.Add(a, uint32(e)+80))
	if hx != 0 {
		goto I
	}
	aq = *(*int32)(unsafe.Add(a, uint32(e)+224))
	if uint32(aq+b0) < 129 {
		b5 = ap
		G = b0
		b6 = aq
		goto J
	}
	dQ = g + 112
	ar = 128 - aq
	if ar != 0 {
		goto bn
	}
bo:
	fh = *(*int64)(unsafe.Add(a, uint32(e)+64))
	*(*int64)(unsafe.Add(a, uint32(e)+64)) = fh + 128
	hy = *(*int64)(unsafe.Add(a, uint32(e)+72))
	*(*int64)(unsafe.Add(a, uint32(e)+72)) = hy + base.I64_extend_i32_u(base.B2i32(18446744073709551487 < uint64(fh)))
	m.StepsLeft = b - 1
	Fn2069(m, e, dQ)
	a = m.M
	b = m.StepsLeft
	dR = 0
	*(*int32)(unsafe.Add(a, uint32(e)+224)) = dR
	dS = ap + ar
	b1 = b0 - ar
	if uint32(b1) < 129 {
		b5 = dS
		G = b1
		b6 = dR
		goto J
	}
	b2 = dS
	dT = b1
bp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fi = *(*int64)(unsafe.Add(a, uint32(e)+64))
	*(*int64)(unsafe.Add(a, uint32(e)+64)) = fi + 128
	hz = *(*int64)(unsafe.Add(a, uint32(e)+72))
	*(*int64)(unsafe.Add(a, uint32(e)+72)) = hz + base.I64_extend_i32_u(base.B2i32(18446744073709551487 < uint64(fi)))
	m.StepsLeft = b - 1
	Fn2069(m, e, b2)
	a = m.M
	b = m.StepsLeft
	b3 = 128
	dU = b2 + b3
	b4 = dT - b3
	if uint32(b3) < uint32(b4) {
		b2 = dU
		dT = b4
		goto bp
	}
	gg = *(*int32)(unsafe.Add(a, uint32(e)+224))
	b5 = dU
	G = b4
	b6 = gg
J:
	if G != 0 {
		goto bq
	}
br:
	gh = *(*int32)(unsafe.Add(a, uint32(e)+224))
	*(*int32)(unsafe.Add(a, uint32(e)+224)) = gh + G
I:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if H == 0 {
		goto K
	}
	as = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if as == 0 {
		goto i
	}
	dV = 0
	if base.B2i32(e == dV)|base.B2i32(H == dV) != 0 {
		goto i
	}
	hA = *(*int64)(unsafe.Add(a, uint32(e)+80))
	if hA != 0 {
		goto i
	}
	at = *(*int32)(unsafe.Add(a, uint32(e)+224))
	if uint32(at+as) < 129 {
		cb = H
		I = as
		cc = at
		goto L
	}
	dW = g + 112
	au = 128 - at
	if au != 0 {
		goto bs
	}
bt:
	fj = *(*int64)(unsafe.Add(a, uint32(e)+64))
	*(*int64)(unsafe.Add(a, uint32(e)+64)) = fj + 128
	hB = *(*int64)(unsafe.Add(a, uint32(e)+72))
	*(*int64)(unsafe.Add(a, uint32(e)+72)) = hB + base.I64_extend_i32_u(base.B2i32(18446744073709551487 < uint64(fj)))
	m.StepsLeft = b - 1
	Fn2069(m, e, dW)
	a = m.M
	b = m.StepsLeft
	dX = 0
	*(*int32)(unsafe.Add(a, uint32(e)+224)) = dX
	dY = H + au
	b7 = as - au
	if uint32(b7) < 129 {
		cb = dY
		I = b7
		cc = dX
		goto L
	}
	b8 = dY
	dZ = b7
bu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fk = *(*int64)(unsafe.Add(a, uint32(e)+64))
	*(*int64)(unsafe.Add(a, uint32(e)+64)) = fk + 128
	hC = *(*int64)(unsafe.Add(a, uint32(e)+72))
	*(*int64)(unsafe.Add(a, uint32(e)+72)) = hC + base.I64_extend_i32_u(base.B2i32(18446744073709551487 < uint64(fk)))
	m.StepsLeft = b - 1
	Fn2069(m, e, b8)
	a = m.M
	b = m.StepsLeft
	b9 = 128
	d0 = b8 + b9
	ca = dZ - b9
	if uint32(b9) < uint32(ca) {
		b8 = d0
		dZ = ca
		goto bu
	}
	gi = *(*int32)(unsafe.Add(a, uint32(e)+224))
	cb = d0
	I = ca
	cc = gi
L:
	if I != 0 {
		goto bv
	}
bw:
	gj = *(*int32)(unsafe.Add(a, uint32(e)+224))
	*(*int32)(unsafe.Add(a, uint32(e)+224)) = gj + I
i:
	gk = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+68)))
	if gk&2 == 0 {
		goto K
	}
	gl = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	gm = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	m.StepsLeft = b - 1
	Fn2077(m, gl, gm)
	a = m.M
	b = m.StepsLeft
	gn = m.ExcPending
	if gn != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
K:
	gp = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = gp
	f = g + 16
	av = g + 12
	cd = 4
	d1 = 0
	if base.B2i32(f == d1)|base.B2i32(av == d1) != 0 {
		goto M
	}
	hD = *(*int64)(unsafe.Add(a, uint32(f)+80))
	if hD != 0 {
		goto M
	}
	aw = *(*int32)(unsafe.Add(a, uint32(f)+224))
	if uint32(aw+cd) < 129 {
		ci = av
		J = cd
		cj = aw
		goto N
	}
	d2 = g + 112
	ax = 128 - aw
	if ax != 0 {
		goto bx
	}
by:
	fl = *(*int64)(unsafe.Add(a, uint32(f)+64))
	*(*int64)(unsafe.Add(a, uint32(f)+64)) = fl + 128
	hE = *(*int64)(unsafe.Add(a, uint32(f)+72))
	*(*int64)(unsafe.Add(a, uint32(f)+72)) = hE + base.I64_extend_i32_u(base.B2i32(18446744073709551487 < uint64(fl)))
	m.StepsLeft = b - 1
	Fn2069(m, f, d2)
	a = m.M
	b = m.StepsLeft
	d3 = 0
	*(*int32)(unsafe.Add(a, uint32(f)+224)) = d3
	d4 = av + ax
	ce = cd - ax
	if uint32(ce) < 129 {
		ci = d4
		J = ce
		cj = d3
		goto N
	}
	cf = d4
	d5 = ce
bz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fm = *(*int64)(unsafe.Add(a, uint32(f)+64))
	*(*int64)(unsafe.Add(a, uint32(f)+64)) = fm + 128
	hF = *(*int64)(unsafe.Add(a, uint32(f)+72))
	*(*int64)(unsafe.Add(a, uint32(f)+72)) = hF + base.I64_extend_i32_u(base.B2i32(18446744073709551487 < uint64(fm)))
	m.StepsLeft = b - 1
	Fn2069(m, f, cf)
	a = m.M
	b = m.StepsLeft
	cg = 128
	d6 = cf + cg
	ch = d5 - cg
	if uint32(cg) < uint32(ch) {
		cf = d6
		d5 = ch
		goto bz
	}
	gq = *(*int32)(unsafe.Add(a, uint32(f)+224))
	ci = d6
	J = ch
	cj = gq
N:
	if J != 0 {
		goto bA
	}
bB:
	gr = *(*int32)(unsafe.Add(a, uint32(f)+224))
	*(*int32)(unsafe.Add(a, uint32(f)+224)) = gr + J
M:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if K != 0 {
		goto bC
	}
bD:
	m.StepsLeft = b - 1
	gu = Fn2070(m, g+16, n, 64)
	a = m.M
	b = m.StepsLeft
	gv = m.ExcPending
	if gv != 0 {
		goto b
	}
	goto aa
aA:
	base.MemoryFill(m, c - -64, int32(0), int32(176))
	*(*int32)(unsafe.Add(a, uint32(c)+228)) = 64
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = 6620516959819538809
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = 2270897969802886507
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = -7276294671716946913
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = 5840696475078001361
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = -6534734903238641935
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 4354685564936845355
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = -4942790177534073029
	*(*int64)(unsafe.Add(a, uint32(c))) = 7640891576939301192
	goto aB
aC:
	base.MemoryCopy(m, S+cS, j, T)
	goto aD
aF:
	base.MemoryCopy(m, c+a0+96, aZ, u)
	goto aG
aH:
	base.MemoryCopy(m, U+cY, j, V)
	goto aI
aK:
	base.MemoryCopy(m, c+a7+96, a6, v)
	goto aL
aM:
	base.MemoryCopy(m, W+c4, j, X)
	goto aN
aP:
	base.MemoryCopy(m, c+be+96, bd, w)
	goto aQ
aR:
	base.MemoryCopy(m, Y+da, j, Z)
	goto aS
aU:
	base.MemoryCopy(m, c+bl+96, bk, x)
	goto aV
aW:
	base.MemoryCopy(m, aa+dg, j, ab)
	goto aX
aZ:
	base.MemoryCopy(m, c+bs+96, br, y)
	goto a0
a1:
	base.MemoryCopy(m, ac+dm, j, ad)
	goto a2
a4:
	base.MemoryCopy(m, c+bz+96, by, z)
	goto a5
a6:
	base.MemoryCopy(m, ae+ds, j, af)
	goto a7
a9:
	base.MemoryCopy(m, c+bG+96, bF, A)
	goto ba
bb:
	base.MemoryCopy(m, ah+dy, B, ai)
	goto bc
be:
	base.MemoryCopy(m, c+bM+96, bL, C)
	goto bf
bg:
	base.MemoryCopy(m, ak+dE, aj, al)
	goto bh
bj:
	base.MemoryCopy(m, d+bT+96, bS, D)
	goto bk
bl:
	am = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if am == 0 {
		goto j
	}
	dJ = 0
	if base.B2i32(d == dJ)|base.B2i32(E == dJ) != 0 {
		goto j
	}
	hu = *(*int64)(unsafe.Add(a, uint32(d)+80))
	if hu != 0 {
		goto j
	}
	an = *(*int32)(unsafe.Add(a, uint32(d)+224))
	if uint32(an+am) < 129 {
		bY = E
		F = am
		bZ = an
		goto O
	}
	dK = g + 112
	ao = 128 - an
	if ao != 0 {
		goto bE
	}
bF:
	ff = *(*int64)(unsafe.Add(a, uint32(d)+64))
	*(*int64)(unsafe.Add(a, uint32(d)+64)) = ff + 128
	hv = *(*int64)(unsafe.Add(a, uint32(d)+72))
	*(*int64)(unsafe.Add(a, uint32(d)+72)) = hv + base.I64_extend_i32_u(base.B2i32(18446744073709551487 < uint64(ff)))
	m.StepsLeft = b - 1
	Fn2069(m, d, dK)
	a = m.M
	b = m.StepsLeft
	dL = 0
	*(*int32)(unsafe.Add(a, uint32(d)+224)) = dL
	dM = E + ao
	bU = am - ao
	if uint32(bU) < 129 {
		bY = dM
		F = bU
		bZ = dL
		goto O
	}
	bV = dM
	dN = bU
bG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fg = *(*int64)(unsafe.Add(a, uint32(d)+64))
	*(*int64)(unsafe.Add(a, uint32(d)+64)) = fg + 128
	hw = *(*int64)(unsafe.Add(a, uint32(d)+72))
	*(*int64)(unsafe.Add(a, uint32(d)+72)) = hw + base.I64_extend_i32_u(base.B2i32(18446744073709551487 < uint64(fg)))
	m.StepsLeft = b - 1
	Fn2069(m, d, bV)
	a = m.M
	b = m.StepsLeft
	bW = 128
	dO = bV + bW
	bX = dN - bW
	if uint32(bW) < uint32(bX) {
		bV = dO
		dN = bX
		goto bG
	}
	gd = *(*int32)(unsafe.Add(a, uint32(d)+224))
	bY = dO
	F = bX
	bZ = gd
O:
	if F != 0 {
		goto bH
	}
bI:
	ge = *(*int32)(unsafe.Add(a, uint32(d)+224))
	*(*int32)(unsafe.Add(a, uint32(d)+224)) = ge + F
j:
	goto bm
bE:
	base.MemoryCopy(m, an+dK, E, ao)
	goto bF
bH:
	base.MemoryCopy(m, d+bZ+96, bY, F)
	goto bI
bn:
	base.MemoryCopy(m, aq+dQ, ap, ar)
	goto bo
bq:
	base.MemoryCopy(m, e+b6+96, b5, G)
	goto br
bs:
	base.MemoryCopy(m, at+dW, H, au)
	goto bt
bv:
	base.MemoryCopy(m, e+cc+96, cb, I)
	goto bw
bx:
	base.MemoryCopy(m, aw+d2, av, ax)
	goto by
bA:
	base.MemoryCopy(m, f+cj+96, ci, J)
	goto bB
bC:
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if ay == 0 {
		goto k
	}
	d7 = 0
	if base.B2i32(f == d7)|base.B2i32(K == d7) != 0 {
		goto k
	}
	hG = *(*int64)(unsafe.Add(a, uint32(f)+80))
	if hG != 0 {
		goto k
	}
	az = *(*int32)(unsafe.Add(a, uint32(f)+224))
	if uint32(az+ay) < 129 {
		co = K
		L = ay
		cp = az
		goto P
	}
	d8 = g + 112
	aA = 128 - az
	if aA != 0 {
		goto bJ
	}
bK:
	fn = *(*int64)(unsafe.Add(a, uint32(f)+64))
	*(*int64)(unsafe.Add(a, uint32(f)+64)) = fn + 128
	hH = *(*int64)(unsafe.Add(a, uint32(f)+72))
	*(*int64)(unsafe.Add(a, uint32(f)+72)) = hH + base.I64_extend_i32_u(base.B2i32(18446744073709551487 < uint64(fn)))
	m.StepsLeft = b - 1
	Fn2069(m, f, d8)
	a = m.M
	b = m.StepsLeft
	d9 = 0
	*(*int32)(unsafe.Add(a, uint32(f)+224)) = d9
	ea = K + aA
	ck = ay - aA
	if uint32(ck) < 129 {
		co = ea
		L = ck
		cp = d9
		goto P
	}
	cl = ea
	eb = ck
bL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fo = *(*int64)(unsafe.Add(a, uint32(f)+64))
	*(*int64)(unsafe.Add(a, uint32(f)+64)) = fo + 128
	hI = *(*int64)(unsafe.Add(a, uint32(f)+72))
	*(*int64)(unsafe.Add(a, uint32(f)+72)) = hI + base.I64_extend_i32_u(base.B2i32(18446744073709551487 < uint64(fo)))
	m.StepsLeft = b - 1
	Fn2069(m, f, cl)
	a = m.M
	b = m.StepsLeft
	cm = 128
	ec = cl + cm
	cn = eb - cm
	if uint32(cm) < uint32(cn) {
		cl = ec
		eb = cn
		goto bL
	}
	gs = *(*int32)(unsafe.Add(a, uint32(f)+224))
	co = ec
	L = cn
	cp = gs
P:
	if L != 0 {
		goto bM
	}
bN:
	gt = *(*int32)(unsafe.Add(a, uint32(f)+224))
	*(*int32)(unsafe.Add(a, uint32(f)+224)) = gt + L
k:
	goto bD
bJ:
	base.MemoryCopy(m, az+d8, K, aA)
	goto bK
bM:
	base.MemoryCopy(m, f+cp+96, co, L)
	goto bN
ab:
	m.StepsLeft = b - 1
	Fn2077(m, n - -64, 8)
	a = m.M
	b = m.StepsLeft
	gx = m.ExcPending
	if gx != 0 {
		goto b
	}
	goto ac
ad:
	aB = 0
	cq = aO
bO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(n)+68)) = cq
	*(*int32)(unsafe.Add(a, uint32(n)+64)) = 0
	m.StepsLeft = b - 1
	Fn2071(m, p, 1024, n, 72)
	a = m.M
	b = m.StepsLeft
	gA = m.ExcPending
	if gA != 0 {
		goto b
	}
	gB = *(*int32)(unsafe.Add(a, uint32(i)))
	gC = *(*int32)(unsafe.Add(a, uint32(i)+20))
	aC = -1024
bP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aD = aC + (gB + gC*aB)
	ee = 1024
	aE = aC + p
	hJ = *(*int64)(unsafe.Add(a, uint32(aE+ee)))
	*(*int64)(unsafe.Add(a, uint32(aD+ee))) = hJ
	ef = 1032
	hK = *(*int64)(unsafe.Add(a, uint32(aE+ef)))
	*(*int64)(unsafe.Add(a, uint32(aD+ef))) = hK
	eg = 1040
	hL = *(*int64)(unsafe.Add(a, uint32(aE+eg)))
	*(*int64)(unsafe.Add(a, uint32(aD+eg))) = hL
	eh = 1048
	hM = *(*int64)(unsafe.Add(a, uint32(aE+eh)))
	*(*int64)(unsafe.Add(a, uint32(aD+eh))) = hM
	ei = aC + 32
	if ei != 0 {
		aC = ei
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(n)+64)) = 1
	m.StepsLeft = b - 1
	Fn2071(m, p, 1024, n, 72)
	a = m.M
	b = m.StepsLeft
	gD = m.ExcPending
	if gD != 0 {
		goto b
	}
	gE = *(*int32)(unsafe.Add(a, uint32(i)))
	gF = *(*int32)(unsafe.Add(a, uint32(i)+20))
	aF = -1024
bQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aG = aF + (gE + gF*aB)
	aH = aF + p
	hN = *(*int64)(unsafe.Add(a, uint32(aH+1024)))
	*(*int64)(unsafe.Add(a, uint32(aG+2048))) = hN
	hO = *(*int64)(unsafe.Add(a, uint32(aH+1032)))
	*(*int64)(unsafe.Add(a, uint32(aG+2056))) = hO
	hP = *(*int64)(unsafe.Add(a, uint32(aH+1040)))
	*(*int64)(unsafe.Add(a, uint32(aG+2064))) = hP
	hQ = *(*int64)(unsafe.Add(a, uint32(aH+1048)))
	*(*int64)(unsafe.Add(a, uint32(aG+2072))) = hQ
	ej = aF + 32
	if ej != 0 {
		aF = ej
		goto bQ
	}
	ek = cq + 1
	gG = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if uint32(ek) < uint32(gG) {
		aB = aB + 1024
		cq = ek
		goto bO
	}
	goto ae
af:
	m.StepsLeft = b - 1
	Fn2077(m, p, 1024)
	a = m.M
	b = m.StepsLeft
	gI = m.ExcPending
	if gI != 0 {
		goto b
	}
	goto ag
ah:
	r = h + 73
	eo = 1
	aI = em
	ep = en
	s = aO
bR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if eo != 0 {
		goto bS
	}
	eD = aI
	cv = ep
	eE = 0
bT:
	eF = s + 1
	if uint32(eF) < uint32(cv) {
		eo = eE
		aI = eD
		ep = cv
		s = eF
		goto bR
	}
	goto ai
bS:
	if aI != 0 {
		goto bU
	}
	ez = aI
bV:
	if ez == 0 {
		goto bW
	}
	cu = 0
bX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eA = 0
	*(*int32)(unsafe.Add(a, uint32(r))) = eA
	*(*int32)(unsafe.Add(a, uint32(r)+3)) = eA
	gN = 3
	*(*uint8)(unsafe.Add(a, uint32(h)+72)) = uint8(gN)
	*(*int32)(unsafe.Add(a, uint32(h)+64)) = s
	hW = *(*int64)(unsafe.Add(a, uint32(h)+72))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = hW
	*(*int32)(unsafe.Add(a, uint32(h)+68)) = cu
	hX = *(*int64)(unsafe.Add(a, uint32(h)+64))
	*(*int64)(unsafe.Add(a, uint32(h))) = hX
	m.StepsLeft = b - 1
	Fn2072(m, i, h)
	a = m.M
	b = m.StepsLeft
	eB = cu + 1
	eC = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if uint32(eB) < uint32(eC) {
		cu = eB
		goto bX
	}
	N = eC
l:
	gO = *(*int32)(unsafe.Add(a, uint32(i)+8))
	eD = N
	cv = gO
	eE = N
	goto bT
bU:
	cr = 0
bY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(h)+64)) = s
	fp = 0
	*(*int64)(unsafe.Add(a, uint32(h)+72)) = fp
	*(*int64)(unsafe.Add(a, uint32(h)+56)) = fp
	*(*int32)(unsafe.Add(a, uint32(h)+68)) = cr
	hR = *(*int64)(unsafe.Add(a, uint32(h)+64))
	*(*int64)(unsafe.Add(a, uint32(h)+48)) = hR
	m.StepsLeft = b - 1
	Fn2072(m, i, h+48)
	a = m.M
	b = m.StepsLeft
	eq = cr + 1
	er = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if uint32(eq) < uint32(er) {
		cr = eq
		goto bY
	}
	if er == 0 {
		goto bZ
	}
	cs = 0
b0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	es = 0
	*(*int32)(unsafe.Add(a, uint32(r))) = es
	*(*int32)(unsafe.Add(a, uint32(r)+3)) = es
	*(*int32)(unsafe.Add(a, uint32(h)+64)) = s
	et = 1
	*(*uint8)(unsafe.Add(a, uint32(h)+72)) = uint8(et)
	hS = *(*int64)(unsafe.Add(a, uint32(h)+72))
	*(*int64)(unsafe.Add(a, uint32(h)+40)) = hS
	*(*int32)(unsafe.Add(a, uint32(h)+68)) = cs
	hT = *(*int64)(unsafe.Add(a, uint32(h)+64))
	*(*int64)(unsafe.Add(a, uint32(h)+32)) = hT
	m.StepsLeft = b - 1
	Fn2072(m, i, h+32)
	a = m.M
	b = m.StepsLeft
	eu = cs + et
	ev = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if uint32(eu) < uint32(ev) {
		cs = eu
		goto b0
	}
	if ev == 0 {
		goto b1
	}
	ct = 0
b2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ew = 0
	*(*int32)(unsafe.Add(a, uint32(r))) = ew
	*(*int32)(unsafe.Add(a, uint32(r)+3)) = ew
	gM = 2
	*(*uint8)(unsafe.Add(a, uint32(h)+72)) = uint8(gM)
	*(*int32)(unsafe.Add(a, uint32(h)+64)) = s
	hU = *(*int64)(unsafe.Add(a, uint32(h)+72))
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = hU
	*(*int32)(unsafe.Add(a, uint32(h)+68)) = ct
	hV = *(*int64)(unsafe.Add(a, uint32(h)+64))
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = hV
	m.StepsLeft = b - 1
	Fn2072(m, i, h+16)
	a = m.M
	b = m.StepsLeft
	ex = ct + 1
	ey = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if uint32(ex) < uint32(ey) {
		ct = ex
		goto b2
	}
	ez = ey
	goto bV
bZ:
	N = 0
	goto l
b1:
	N = 0
	goto l
bW:
	N = 0
	goto l
aj:
	cx = eI<<11 + eH - 1024
	eL = 1
b3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aK = 0
b4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eM = 1024
	O = o + eM + aK
	hY = *(*int64)(unsafe.Add(a, uint32(O)))
	aL = aK + cx
	hZ = *(*int64)(unsafe.Add(a, uint32(aL)))
	*(*int64)(unsafe.Add(a, uint32(O))) = hY ^ hZ
	eN = 8
	eO = O + eN
	h0 = *(*int64)(unsafe.Add(a, uint32(eO)))
	h1 = *(*int64)(unsafe.Add(a, uint32(aL+eN)))
	*(*int64)(unsafe.Add(a, uint32(eO))) = h0 ^ h1
	eP = 16
	eQ = O + eP
	h2 = *(*int64)(unsafe.Add(a, uint32(eQ)))
	h3 = *(*int64)(unsafe.Add(a, uint32(aL+eP)))
	*(*int64)(unsafe.Add(a, uint32(eQ))) = h2 ^ h3
	eR = 24
	eS = O + eR
	h4 = *(*int64)(unsafe.Add(a, uint32(eS)))
	h5 = *(*int64)(unsafe.Add(a, uint32(aL+eR)))
	*(*int64)(unsafe.Add(a, uint32(eS))) = h4 ^ h5
	eT = aK + 32
	if eT != eM {
		aK = eT
		goto b4
	}
	eU = eL + 1
	if eU != eK {
		cx = cx + eJ
		eL = eU
		goto b3
	}
	goto ak
b5:
	m.StepsLeft = b - 1
	Fn2077(m, o, 1024)
	a = m.M
	b = m.StepsLeft
	gY = m.ExcPending
	if gY != 0 {
		goto b
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aM = gZ << 10
	P = *(*int32)(unsafe.Add(a, uint32(i)))
	if P == 0 {
		aN = aM
		Q = P
		goto f
	}
	g0 = *(*int32)(unsafe.Add(a, _consts[16]))
	if g0 == 0 {
		aN = aM
		Q = P
		goto f
	}
	m.StepsLeft = b - 1
	Fn2077(m, P, aM)
	a = m.M
	b = m.StepsLeft
	g1 = m.ExcPending
	if g1 != 0 {
		goto b
	}
	aN = aM
	Q = P
	goto f
al:
	m.StepsLeft = b - 1
	Fn2077(m, eV, 1024)
	a = m.M
	b = m.StepsLeft
	gU = m.ExcPending
	if gU != 0 {
		goto b
	}
	gV = *(*int32)(unsafe.Add(a, _consts[16]))
	if gV != 0 {
		goto b5
	}
	goto am
an:
	m.StepsLeft = b - 1
	m.T0[eW].(func(*base.Module, int32, int32))(m, Q, aN)
	a = m.M
	b = m.StepsLeft
	g2 = m.ExcPending
	if g2 != 0 {
		goto b
	}
	goto e
	goto e
}
func Fn2502(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	a := m.M
	var j, aA, k, l, aB, n, o, aC, p, aD, aE, aF, q, r, aG, aH int32
	var aI, s, f, g, aJ, aK, t, u, aL, b, aM, aN, h, v, aO, aP int32
	var w, aQ, x, y, aR, z, aS, aT, aU, aV, A, B, aW, aX, aY, C int32
	var D, aZ, a0, E, a1, F, a2, a3, G, H, a4, I, J, a5, K, a6 int32
	var a7, a8, a9, ba, L, N, bb, bc, O, bd, P, Q, be, R, bf, bg int32
	var bh, bi, bj, bk, bl, S, bm, T, U, bn, V, bo, bp, bq, br, W int32
	var bs, X, Y, bt, Z, bu, bv, bw, bx, by, aa, i, ab, bz, bA, ac int32
	var bB, ad, ae, af, ag, bC, bD, bE, bF, bG, bH, ah, bI, ai, bJ, aj int32
	var ak, al, am, bK, bL, bM, bN, bO, an, bP, ao, bQ, ap, aq, bR, bS int32
	var bT, ar, bU, bV, bW, as, at, bX, bY, bZ, e, b0, au, b1, av, b2 int32
	var aw, ax, b3, ay, b4, b5, b6, b7, b8, b9, az, d int32
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 0
	j = 1
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+33)))
	if aA == j {
		goto l
	}
m:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+41)))
	if r != 0 {
		goto n
	}
	if uint32(l2) <= uint32(q) {
		goto c
	}
	s = 0
o:
	f = s
	g = r
h:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if f == 0 {
		goto p
	}
	b = g
q:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	switch aM {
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
	case 5:
		goto w
	case 6:
		goto x
	default:
	}
a:
	f = 0
	g = b
	goto h
b:
	m.StepsLeft = c
	return 15
c:
	m.StepsLeft = c
	return 0
d:
	m.StepsLeft = c
	return 1
f:
	m.StepsLeft = c
	return d
l:
	k = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+33)) = uint8(k)
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if l == k {
		d = j
		goto f
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(aB) < uint32(n+o) {
		goto y
	}
	p = n << 2
	if p != 0 {
		goto z
	}
A:
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aE + aF
	goto m
y:
	aC = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+33)) = uint8(aC)
	goto b
z:
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, aD+o<<2, l, p)
	goto A
e:
	az = 14
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = az
	d = az
	goto f
B:
	s = 1
	goto o
n:
	if uint32(l2) <= uint32(q) {
		goto e
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(aH) <= uint32(aG) {
		goto b
	}
	aI = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+41)) = uint8(aI)
	goto B
p:
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(aK) <= uint32(aJ) {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = t + u
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	f = u
	g = aL
	goto h
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = e
	b0 = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+40)) = uint8(b0)
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = e
	au = 1
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+52)))
	if b1 == au {
		goto C
	}
	b8 = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+52)) = uint8(b8)
	b9 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(l2) <= uint32(b9) {
		goto e
	}
	goto a
D:
	e = 1
	goto g
E:
	e = 0
	goto g
x:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 7
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	switch bN - 36 {
	case 0:
		goto F
	default:
	case 4:
		goto G
	}
i:
	bO = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = bO - 1
	an = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+52)) = uint8(an)
	bP = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = bP
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ao == an {
		goto d
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(bQ) < uint32(ap+aq) {
		goto H
	}
	ar = ap << 2
	if ar != 0 {
		goto I
	}
J:
	bV = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bW = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	as = bV + bW
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = as
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	bX = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(bX) <= uint32(as) {
		goto K
	}
	bZ = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+40)) = uint8(bZ)
	b = at
	goto q
w:
	switch b - 36 {
	case 0, 4:
		goto L
	default:
	}
	bH = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = bH - 1
	ah = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+52)) = uint8(ah)
	bI = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = bI
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ai == ah {
		goto d
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(bJ) < uint32(aj+ak) {
		goto M
	}
	am = aj << 2
	if am != 0 {
		goto N
	}
O:
	bL = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bM = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bL + bM
	goto a
v:
	if b == 27 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 3
	if 93 < uint32((b-33)&255) {
		goto j
	}
	by = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	aa = b + by*94 - 3135
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = aa
	i = *(*int32)(unsafe.Add(a, uint32(aa<<2)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = i
	if i == 2097151 {
		goto j
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ab + 1
	bz = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(bz+ab<<2))) = i
	bA = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(l2) <= uint32(bA) {
		goto c
	}
	goto a
u:
	if b == 27 {
		goto Q
	}
	bk = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+52)) = uint8(bk)
	if uint32((b-33)&255) <= 93 {
		goto R
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if S == 0 {
		goto d
	}
	bm = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	T = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	U = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(bm) < uint32(T+U) {
		goto S
	}
	V = T << 2
	if V != 0 {
		goto T
	}
U:
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bp + bq
	br = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(l2) <= uint32(br) {
		goto c
	}
	goto a
t:
	if b == 27 {
		goto V
	}
	L = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+52)) = uint8(L)
	if uint32((b-33)&255) <= 62 {
		goto W
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if O == 0 {
		goto d
	}
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	P = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(bd) < uint32(P+Q) {
		goto X
	}
	R = P << 2
	if R != 0 {
		goto Y
	}
Z:
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bg + bh
	bi = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(l2) <= uint32(bi) {
		goto c
	}
	goto a
s:
	if uint32(b-14) < 2 {
		goto k
	}
	if b != 126 {
		goto aa
	}
	C = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+52)) = uint8(C)
	D = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = D + 1
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(aZ+D<<2))) = 8254
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(a0) < uint32(l2) {
		goto a
	}
	d = C
	goto f
r:
	if b == 27 {
		goto ab
	}
	h = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+52)) = uint8(h)
	if base.B2i32(base.I32_extend8_s(b) < h)|base.B2i32(253 < uint32((b-16)&255)) == h {
		goto ac
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if w == 0 {
		goto d
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(aQ) < uint32(x+y) {
		goto ad
	}
	z = x << 2
	if z != 0 {
		goto ae
	}
af:
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aT + aU
	aV = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(l2) <= uint32(aV) {
		goto c
	}
	goto a
ab:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 5
	aN = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(aN) < uint32(l2) {
		goto a
	}
	goto e
ac:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = v + 1
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(aO+v<<2))) = b
	aP = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(l2) <= uint32(aP) {
		goto c
	}
	goto a
ad:
	aR = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+33)) = uint8(aR)
	goto b
ae:
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, aS+y<<2, w, z)
	goto af
k:
	G = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+52)) = uint8(G)
	H = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if H == G {
		goto d
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	I = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	J = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(a4) < uint32(I+J) {
		goto ag
	}
	K = I << 2
	if K != 0 {
		goto ah
	}
ai:
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = a7 + a8
	a9 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(l2) <= uint32(a9) {
		goto c
	}
	goto a
aj:
	E = 0
	if base.I32_extend8_s(b) < E {
		goto k
	}
	a1 = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+52)) = uint8(a1)
	F = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = F + 1
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(a2+F<<2))) = b
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(a3) < uint32(l2) {
		goto a
	}
	d = E
	goto f
aa:
	if b == 92 {
		goto ak
	}
	if b != 27 {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 5
	aY = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(aY) < uint32(l2) {
		goto a
	}
	goto e
ak:
	A = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+52)) = uint8(A)
	B = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = B + 1
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(aW+B<<2))) = 165
	aX = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(l2) <= uint32(aX) {
		d = A
		goto f
	}
	goto a
ag:
	a5 = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+33)) = uint8(a5)
	goto b
ah:
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, a6+J<<2, H, K)
	goto ai
V:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 5
	ba = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(ba) < uint32(l2) {
		goto a
	}
	goto e
W:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = N + 1
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(bb+N<<2))) = b + 65344
	bc = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(bc) < uint32(l2) {
		goto a
	}
	d = L
	goto f
X:
	be = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+33)) = uint8(be)
	goto b
Y:
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, bf+Q<<2, O, R)
	goto Z
Q:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 5
	bj = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(bj) < uint32(l2) {
		goto a
	}
	goto e
R:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 4
	*(*uint8)(unsafe.Add(a, uint32(l0)+40)) = uint8(b)
	bl = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(bl) < uint32(l2) {
		goto a
	}
	goto e
S:
	bn = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+33)) = uint8(bn)
	goto b
T:
	bo = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, bo+U<<2, S, V)
	goto U
P:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 5
	W = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if W == 0 {
		goto d
	}
	bs = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	X = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(bs) < uint32(X+Y) {
		goto al
	}
	Z = X << 2
	if Z != 0 {
		goto am
	}
an:
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bw = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bv + bw
	bx = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(l2) <= uint32(bx) {
		goto c
	}
	goto a
al:
	bt = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+33)) = uint8(bt)
	goto b
am:
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, bu+Y<<2, W, Z)
	goto an
j:
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ac == 0 {
		goto d
	}
	bB = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(bB) < uint32(ad+ae) {
		goto ao
	}
	ag = ad << 2
	if ag != 0 {
		goto ap
	}
aq:
	bD = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bE = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bD + bE
	bF = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(l2) <= uint32(bF) {
		goto c
	}
	goto a
ao:
	af = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+33)) = uint8(af)
	*(*uint8)(unsafe.Add(a, uint32(l0)+41)) = uint8(af)
	goto b
ap:
	bC = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, bC+ae<<2, ac, ag)
	goto aq
L:
	*(*uint8)(unsafe.Add(a, uint32(l0)+40)) = uint8(b)
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 6
	bG = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(bG) < uint32(l2) {
		goto a
	}
	goto e
M:
	al = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+33)) = uint8(al)
	*(*uint8)(unsafe.Add(a, uint32(l0)+41)) = uint8(al)
	goto b
N:
	bK = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, bK+ak<<2, ai, am)
	goto O
ar:
	if b == 66 {
		goto E
	}
	goto i
F:
	if b&253 != 64 {
		goto i
	}
	e = 3
	goto g
G:
	switch b - 73 {
	case 0:
		e = 2
		goto g
	case 1:
		goto D
	default:
		goto ar
	}
H:
	bR = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+33)) = uint8(bR)
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+41)) = uint8(bS)
	bT = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+40)) = uint8(bT)
	goto b
I:
	bU = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, bU+aq<<2, ao, ar)
	goto J
K:
	bY = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+40)) = uint8(bY)
	*(*uint8)(unsafe.Add(a, uint32(l0)+41)) = uint8(at)
	goto b
C:
	av = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if av == 0 {
		d = au
		goto f
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(b2) < uint32(aw+ax) {
		goto as
	}
	ay = aw << 2
	if ay != 0 {
		goto at
	}
au:
	b5 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b6 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b5 + b6
	b7 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(l2) <= uint32(b7) {
		goto c
	}
	goto a
as:
	b3 = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+33)) = uint8(b3)
	goto b
at:
	b4 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, b4+ax<<2, av, ay)
	goto au
}
func Fn3210(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	aK := m.StepsLeft
	a := m.M
	var ba, bb, bc, bd, b, a1, d, e, I, aZ, J, K, L, N, O, P int32
	var Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad, aL, f int32
	var g, aM, h, aN, i, j, k, l, n, o, p, q, r, s, ae, t int32
	var u, aO, v, aP, w, aQ, x, y, z, A, B, C, D, E, F, G int32
	var H, af, aR, a2, ag, ah, aS, ai, aj, aT, ak, al, am, an, ao, ap int32
	var aq, ar, as, at, au, av, aw, c, aU, ax, aV, ay, aW, az, aX, aA int32
	var aB, aC, aD, aE, aF, aG, aH, aI, aJ, aY, a0, a3, a4, a5, a6, a7 int32
	var a8, a9 int32
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	b = l1
	a1 = l2
	d = bc
	e = bb
	I = ba
	aZ = bd
	for {
		aK--
		if aK < 0 {
			aK = base.StepsOut(m, aK)
		}
		J = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, uint32(l0)+88)) = J
		K = 4
		L = *(*int32)(unsafe.Add(a, uint32(b+K)))
		*(*int32)(unsafe.Add(a, uint32(l0)+92)) = L
		N = *(*int32)(unsafe.Add(a, uint32(b+8)))
		*(*int32)(unsafe.Add(a, uint32(l0)+96)) = N
		O = 12
		P = *(*int32)(unsafe.Add(a, uint32(b+O)))
		*(*int32)(unsafe.Add(a, uint32(l0)+100)) = P
		Q = 16
		R = *(*int32)(unsafe.Add(a, uint32(b+Q)))
		*(*int32)(unsafe.Add(a, uint32(l0)+104)) = R
		S = 20
		T = *(*int32)(unsafe.Add(a, uint32(b+S)))
		*(*int32)(unsafe.Add(a, uint32(l0)+108)) = T
		U = *(*int32)(unsafe.Add(a, uint32(b+24)))
		*(*int32)(unsafe.Add(a, uint32(l0)+112)) = U
		V = *(*int32)(unsafe.Add(a, uint32(b+28)))
		*(*int32)(unsafe.Add(a, uint32(l0)+116)) = V
		W = *(*int32)(unsafe.Add(a, uint32(b+32)))
		*(*int32)(unsafe.Add(a, uint32(l0)+120)) = W
		X = *(*int32)(unsafe.Add(a, uint32(b+36)))
		*(*int32)(unsafe.Add(a, uint32(l0)+124)) = X
		Y = *(*int32)(unsafe.Add(a, uint32(b+40)))
		*(*int32)(unsafe.Add(a, uint32(l0)+128)) = Y
		Z = *(*int32)(unsafe.Add(a, uint32(b+44)))
		*(*int32)(unsafe.Add(a, uint32(l0)+132)) = Z
		aa = *(*int32)(unsafe.Add(a, uint32(b+48)))
		*(*int32)(unsafe.Add(a, uint32(l0)+136)) = aa
		ab = *(*int32)(unsafe.Add(a, uint32(b+52)))
		*(*int32)(unsafe.Add(a, uint32(l0)+140)) = ab
		ac = *(*int32)(unsafe.Add(a, uint32(b+56)))
		*(*int32)(unsafe.Add(a, uint32(l0)+144)) = ac
		ad = *(*int32)(unsafe.Add(a, uint32(b+60)))
		*(*int32)(unsafe.Add(a, uint32(l0)+148)) = ad
		aL = 7
		f = base.I32_rotl(J+(aZ+(d&(e^I)^I))-680876936, aL) + d
		g = base.I32_rotl(I+L+(f&(d^e)^e)-389564586, O) + f
		aM = 17
		h = base.I32_rotl(e+N+(g&(f^d)^d)+606105819, aM) + g
		aN = 22
		i = base.I32_rotl(d+P+(h&(f^g)^f)-1044525330, aN) + h
		j = base.I32_rotl(f+R+(i&(g^h)^g)-176418897, aL) + i
		k = base.I32_rotl(g+T+(j&(i^h)^h)+1200080426, O) + j
		l = base.I32_rotl(U+h+(k&(i^j)^i)-1473231341, aM) + k
		n = base.I32_rotl(i+V+(l&(j^k)^j)-45705983, aN) + l
		o = base.I32_rotl(j+W+(n&(k^l)^k)+1770035416, aL) + n
		p = base.I32_rotl(k+X+(o&(n^l)^l)-1958414417, O) + o
		q = base.I32_rotl(Y+l+(p&(n^o)^n)-42063, aM) + p
		r = base.I32_rotl(n+Z+(q&(o^p)^o)-1990404162, aN) + q
		s = base.I32_rotl(o+aa+(r&(p^q)^p)+1804603682, aL) + r
		ae = base.I32_rotl(p+ab+(s&(r^q)^q)-40341101, O) + s
		t = base.I32_rotl(ac+q+(ae&(r^s)^r)-1502002290, aM) + ae
		u = base.I32_rotl(r+ad+(t&(s^ae)^s)+1236535329, aN) + t
		aO = 5
		v = base.I32_rotl(s+L+((u^t)&ae^t)-165796510, aO) + u
		aP = 9
		w = base.I32_rotl(ae+U+((v^u)&t^u)-1069501632, aP) + v
		aQ = 14
		x = base.I32_rotl(Z+t+((w^v)&u^v)+643717713, aQ) + w
		y = base.I32_rotl(u+J+((w^x)&v^w)-373897302, S) + x
		z = base.I32_rotl(v+T+((y^x)&w^x)-701558691, aO) + y
		A = base.I32_rotl(w+Y+((z^y)&x^y)+38016083, aP) + z
		B = base.I32_rotl(ad+x+((A^z)&y^z)-660478335, aQ) + A
		C = base.I32_rotl(y+R+((A^B)&z^A)-405537848, S) + B
		D = base.I32_rotl(z+X+((C^B)&A^B)+568446438, aO) + C
		E = base.I32_rotl(A+ac+((D^C)&B^C)-1019803690, aP) + D
		F = base.I32_rotl(P+B+((E^D)&C^D)-187363961, aQ) + E
		G = base.I32_rotl(C+W+((E^F)&D^E)+1163531501, S) + F
		H = base.I32_rotl(D+ab+((G^F)&E^F)-1444681467, aO) + G
		af = base.I32_rotl(E+N+((H^G)&F^G)-51403784, aP) + H
		aR = base.I32_rotl(V+F+((af^H)&G^H)+1735328473, aQ) + af
		a2 = af ^ aR
		ag = base.I32_rotl(G+aa+(H&a2^af)-1926607734, S) + aR
		ah = base.I32_rotl(H+T+(a2^ag)-378558, K) + ag
		aS = 11
		ai = base.I32_rotl(af+W+(ag^aR^ah)-2022574463, aS) + ah
		aj = base.I32_rotl(Z+aR+(ah^ag^ai)+1839030562, Q) + ai
		aT = 23
		ak = base.I32_rotl(ag+ac+(ah^ai^aj)-35309556, aT) + aj
		al = base.I32_rotl(ah+L+(ak^(ai^aj))-1530992060, K) + ak
		am = base.I32_rotl(ai+R+(ak^aj^al)+1272893353, aS) + al
		an = base.I32_rotl(V+aj+(al^ak^am)-155497632, Q) + am
		ao = base.I32_rotl(ak+Y+(al^am^an)-1094730640, aT) + an
		ap = base.I32_rotl(al+ab+(ao^(am^an))+681279174, K) + ao
		aq = base.I32_rotl(am+J+(ao^an^ap)-358537222, aS) + ap
		ar = base.I32_rotl(P+an+(ap^ao^aq)-722521979, Q) + aq
		as = base.I32_rotl(ao+U+(ap^aq^ar)+76029189, aT) + ar
		at = base.I32_rotl(ap+X+(as^(aq^ar))-640364487, K) + as
		au = base.I32_rotl(aq+aa+(as^ar^at)-421815835, aS) + at
		av = base.I32_rotl(ad+ar+(at^as^au)+530742520, Q) + au
		aw = base.I32_rotl(as+N+(at^au^av)-995338651, aT) + av
		c = -1
		aU = 6
		ax = base.I32_rotl(at+J+(aw|(au^c)^av)-198630844, aU) + aw
		aV = 10
		ay = base.I32_rotl(au+V+(ax|(av^c)^aw)+1126891415, aV) + ax
		aW = 15
		az = base.I32_rotl(ac+av+(ay|(aw^c)^ax)-1416354905, aW) + ay
		aX = 21
		aA = base.I32_rotl(aw+T+(az|(ax^c)^ay)-57434055, aX) + az
		aB = base.I32_rotl(ax+aa+(aA|(ay^c)^az)+1700485571, aU) + aA
		aC = base.I32_rotl(ay+P+(aB|(az^c)^aA)-1894986606, aV) + aB
		aD = base.I32_rotl(Y+az+(aC|(aA^c)^aB)-1051523, aW) + aC
		aE = base.I32_rotl(aA+L+(aD|(aB^c)^aC)-2054922799, aX) + aD
		aF = base.I32_rotl(aB+W+(aE|(aC^c)^aD)+1873313359, aU) + aE
		aG = base.I32_rotl(aC+ad+(aF|(aD^c)^aE)-30611744, aV) + aF
		aH = base.I32_rotl(U+aD+(aG|(aE^c)^aF)-1560198380, aW) + aG
		aI = base.I32_rotl(aE+ab+(aH|(aF^c)^aG)+1309151649, aX) + aH
		aJ = base.I32_rotl(aF+R+(aI|(aG^c)^aH)-145523070, aU) + aI
		aY = base.I32_rotl(aG+Z+(aJ|(aH^c)^aI)-1120210379, aV) + aJ
		a0 = base.I32_rotl(N+aH+(aY|(aI^c)^aJ)+718787259, aW) + aY
		a3 = d + a0 + base.I32_rotl(aI+X+(a0|(aJ^c)^aY)-343485551, aX)
		a4 = a0 + e
		a5 = aY + I
		a6 = aJ + aZ
		a7 = -64
		a8 = b - a7
		a9 = a1 + a7
		if a9 != 0 {
			b = a8
			a1 = a9
			d = a3
			e = a4
			I = a5
			aZ = a6
			continue
		}
		break
		break
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = a5
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = a4
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = a3
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = a6
	m.StepsLeft = aK
	return a8
}
func Fn3694(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, aM, aN, aO, p, A, aP, g, aQ, J, aR, K, aS, L, aT, N int32
	var O, aU, n, aV, P, aW, aX, aY, Q, q, aZ, R, a0, a1, a2, S int32
	var r, a3, a4, T, U, a5, a6, a7, s, B, a8, h, a9, V, ba, W int32
	var bb, X, bc, Y, Z, bd, be, bf, bg, bh, C, bi, aa, bj, bk, bl int32
	var t, ab, bm, i, bn, ac, bo, ad, bp, ae, bq, af, ag, br, ah, o int32
	var bs, ai, bt, bu, bv, aj, u, bw, ak, bx, by, bz, al, bA, d, D int32
	var bB, bC, bD, am, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP int32
	var v, bQ, bR, an, ao, ap, bS, bT, bU, E, aq, bV, bW, bX, bY, bZ int32
	var j, b0, e, F, b1, b2, b3, ar, b4, b5, b6, b7, b8, b9, ca, cb int32
	var cc, cd, ce, cf, cg, ch, ci, cj, w, ck, cl, as, at, cm, cn, co int32
	var x, G, cp, k, cq, au, cr, av, cs, aw, ct, ax, ay, cu, cv, cw int32
	var H, cx, az, cy, cz, cA, y, aA, cB, l, cC, aB, cD, aC, cE, aD int32
	var cF, aE, aF, cG, aG, cH, cI, aH, z, cJ, aI, cK, cL, cM, cN, cO int32
	var cP, cQ, I, f, aJ, aK, cR, cS, cT, cU, aL int32
	_, _, _, _, _, _, _, _, _, _ = bA, bF, bH, bL, bN, b0, b5, b7, cb, cd
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	c = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if c&136249344 == 0 {
		goto s
	}
	if c&196608 == 0 {
		goto t
	}
	if c&131072 == 0 {
		goto u
	}
	if c&65536 == 0 {
		goto v
	}
	cN = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	cO = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	cP = *(*int32)(unsafe.Add(a, uint32(cO)+60))
	if 0 < cP {
		goto w
	}
	if c&1073741824 == 0 {
		goto d
	}
x:
	I = l0
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f = *(*int32)(unsafe.Add(a, uint32(I)+32))
	if f == 0 {
		goto d
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if aJ == 0 {
		I = f
		goto l
	}
	aK = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if aK&1048576 == 0 {
		I = f
		goto l
	}
	cR = *(*int32)(unsafe.Add(a, uint32(f)+36))
	if cR != cN {
		goto d
	}
	cS = *(*int32)(unsafe.Add(a, uint32(aJ)+60))
	if 0 < cS {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = aK | 1073741824
d:
	cU = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, _consts[18])) = cU
m:
	m.StepsLeft = b
	return 1
n:
	m.StepsLeft = b
	return aL + 28 | 1
s:
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, _consts[18])) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+60))
	p = l0 + 48
	A = aO
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if A != 0 {
		goto A
	}
	if c&2097152 != 0 {
		goto B
	}
	if c&4194304 == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	q = Q - 48
	aZ = *(*int32)(unsafe.Add(a, uint32(q)))
	R = aZ - 1
	*(*int32)(unsafe.Add(a, uint32(q))) = R
	if R == 0 {
		goto C
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(Q-44)))
	if a1&-1008 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4665(m, q)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, _consts[19])) = l0
	S = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	r = *(*int32)(unsafe.Add(a, uint32(S)))
	a3 = *(*int32)(unsafe.Add(a, _consts[20]))
	if a3 != 0 {
		goto D
	}
	aL = r
	goto n
A:
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(p+9))))
	if aP == 0 {
		goto e
	}
	g = *(*int32)(unsafe.Add(a, uint32(p)))
	aQ = *(*int32)(unsafe.Add(a, uint32(g)))
	J = aQ - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = J
	if J == 0 {
		goto E
	}
	K = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if K == 26 {
		goto F
	}
	N = g
	O = K
G:
	if O&-1008 != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn4665(m, N)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
e:
	p = p + 16
	A = A - 1
	goto z
E:
	m.StepsLeft = b - 1
	Fn4681(m, g)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR == 0 {
		goto e
	}
a:
	m.StepsLeft = b
	return 0
F:
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(g)+17)))
	if aS&2 == 0 {
		goto e
	}
	L = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(L)+4))
	N = L
	O = aT
	goto G
B:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aV = *(*int32)(unsafe.Add(a, uint32(n)))
	P = aV - 1
	*(*int32)(unsafe.Add(a, uint32(n))) = P
	if P == 0 {
		goto H
	}
	aX = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if aX&-1008 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4665(m, n)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	goto b
H:
	m.StepsLeft = b - 1
	Fn4404(m, n)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	goto b
C:
	m.StepsLeft = b - 1
	Fn4404(m, q)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	goto b
D:
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(r)+24)))
	if a4 != 149 {
		goto I
	}
	U = r
J:
	m.StepsLeft = b
	return U | 1
I:
	*(*int32)(unsafe.Add(a, _consts[21])) = r
	T = 13689968
	*(*int32)(unsafe.Add(a, uint32(S))) = T
	U = T
	goto J
t:
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, _consts[18])) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+60))
	s = l0 + 48
	B = a7
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if B != 0 {
		goto L
	}
	if c&1048576 != 0 {
		goto M
	}
N:
	if c&134217728 != 0 {
		goto O
	}
P:
	if c&524288 != 0 {
		goto Q
	}
R:
	if c&2097152 != 0 {
		goto S
	}
	if c&4194304 == 0 {
		goto c
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	u = aj - 48
	bw = *(*int32)(unsafe.Add(a, uint32(u)))
	ak = bw - 1
	*(*int32)(unsafe.Add(a, uint32(u))) = ak
	if ak == 0 {
		goto T
	}
	by = *(*int32)(unsafe.Add(a, uint32(aj-44)))
	if by&-1008 != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4665(m, u)
	a = m.M
	b = m.StepsLeft
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
c:
	al = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if c&262144 != 0 {
		goto U
	}
	*(*int32)(unsafe.Add(a, _consts[19])) = l0
j:
	v = *(*int32)(unsafe.Add(a, uint32(al)))
	bQ = *(*int32)(unsafe.Add(a, _consts[20]))
	if bQ != 0 {
		goto V
	}
	aL = v
	goto n
L:
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(s+9))))
	if a8 == 0 {
		goto f
	}
	h = *(*int32)(unsafe.Add(a, uint32(s)))
	a9 = *(*int32)(unsafe.Add(a, uint32(h)))
	V = a9 - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = V
	if V == 0 {
		goto W
	}
	W = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if W == 26 {
		goto X
	}
	Y = h
	Z = W
Y:
	if Z&-1008 != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn4665(m, Y)
	a = m.M
	b = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
f:
	s = s + 16
	B = B - 1
	goto K
W:
	m.StepsLeft = b - 1
	Fn4681(m, h)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	goto f
X:
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(h)+17)))
	if bb&2 == 0 {
		goto f
	}
	X = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bc = *(*int32)(unsafe.Add(a, uint32(X)+4))
	Y = X
	Z = bc
	goto Y
M:
	be = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	m.StepsLeft = b - 1
	Fn3313(m, be)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	goto N
O:
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	m.StepsLeft = b - 1
	Fn3322(m, bg)
	a = m.M
	b = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	goto P
Q:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bi = *(*int32)(unsafe.Add(a, uint32(C)+60))
	aa = 4
	bj = *(*int32)(unsafe.Add(a, uint32(C)+44))
	bk = *(*int32)(unsafe.Add(a, uint32(C)+20))
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	t = l0 + bi<<(uint(aa)%32) + bj<<(uint(aa)%32) + 48
	ab = bk - bl
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(t+9))))
	if bm == 0 {
		goto g
	}
	i = *(*int32)(unsafe.Add(a, uint32(t)))
	bn = *(*int32)(unsafe.Add(a, uint32(i)))
	ac = bn - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = ac
	if ac == 0 {
		goto aa
	}
	ad = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if ad == 26 {
		goto ab
	}
	af = i
	ag = ad
ac:
	if ag&-1008 != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn4665(m, af)
	a = m.M
	b = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto a
	}
g:
	ah = ab + 1
	if ah != 0 {
		t = t + 16
		ab = ah
		goto Z
	}
	goto R
aa:
	m.StepsLeft = b - 1
	Fn4681(m, i)
	a = m.M
	b = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	goto g
ab:
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(i)+17)))
	if bp&2 == 0 {
		goto g
	}
	ae = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bq = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	af = ae
	ag = bq
	goto ac
S:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bs = *(*int32)(unsafe.Add(a, uint32(o)))
	ai = bs - 1
	*(*int32)(unsafe.Add(a, uint32(o))) = ai
	if ai == 0 {
		goto ad
	}
	bu = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if bu&-1008 != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4665(m, o)
	a = m.M
	b = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	goto c
ad:
	m.StepsLeft = b - 1
	Fn4404(m, o)
	a = m.M
	b = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	goto c
T:
	m.StepsLeft = b - 1
	Fn4404(m, u)
	a = m.M
	b = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	goto c
U:
	bA = 13689592
	d = *(*int32)(unsafe.Add(a, _consts[22]))
	D = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bB = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, _consts[19])) = bB
	bC = *(*int32)(unsafe.Add(a, uint32(D)+4))
	*(*int32)(unsafe.Add(a, _consts[23])) = bC
	*(*int32)(unsafe.Add(a, _consts[22])) = D
	bD = *(*int32)(unsafe.Add(a, uint32(d)+4))
	am = bD - d
	if am == 16384 {
		goto ae
	}
	bJ = *(*int32)(unsafe.Add(a, _consts[24]))
	if 31 < uint32(bJ) {
		goto o
	}
	bK = *(*int32)(unsafe.Add(a, _consts[25]))
	if am == bK {
		bL = 13690700
		bM = *(*int32)(unsafe.Add(a, _consts[26]))
		*(*int32)(unsafe.Add(a, uint32(d)+8)) = bM
		*(*int32)(unsafe.Add(a, _consts[26])) = d
		bN = 13690704
		bO = *(*int32)(unsafe.Add(a, _consts[24]))
		*(*int32)(unsafe.Add(a, _consts[24])) = bO + 1
		goto j
	}
o:
	m.StepsLeft = b - 1
	Fn4966(m, d)
	a = m.M
	b = m.StepsLeft
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	goto j
ae:
	bE = *(*int32)(unsafe.Add(a, _consts[27]))
	if 31 < uint32(bE) {
		goto o
	}
	bF = 13690708
	bG = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bG
	*(*int32)(unsafe.Add(a, _consts[28])) = d
	bH = 13690712
	bI = *(*int32)(unsafe.Add(a, _consts[27]))
	*(*int32)(unsafe.Add(a, _consts[27])) = bI + 1
	goto j
V:
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(v)+24)))
	if bR != 149 {
		goto af
	}
	ao = v
ag:
	m.StepsLeft = b
	return ao | 1
af:
	*(*int32)(unsafe.Add(a, _consts[21])) = v
	an = 13689968
	*(*int32)(unsafe.Add(a, uint32(al))) = an
	ao = an
	goto ag
u:
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bS = *(*int32)(unsafe.Add(a, uint32(ap)+60))
	if 0 < bS {
		goto ah
	}
	E = c
	aq = ap
ai:
	m.StepsLeft = b - 1
	Fn160(m, aq)
	a = m.M
	b = m.StepsLeft
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	bW = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	Fn155(m, bW)
	a = m.M
	b = m.StepsLeft
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	bY = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	Fn5012(m, bY)
	a = m.M
	b = m.StepsLeft
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, _consts[18])) = j
	if E&262144 != 0 {
		goto aj
	}
	*(*int32)(unsafe.Add(a, _consts[19])) = l0
k:
	if E&1073741824 == 0 {
		goto p
	}
	cg = *(*int32)(unsafe.Add(a, uint32(j)+12))
	ch = *(*int32)(unsafe.Add(a, uint32(cg)+60))
	if 0 < ch {
		goto ak
	}
	cj = *(*int32)(unsafe.Add(a, uint32(j)+24))
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = cj | 1073741824
p:
	w = *(*int32)(unsafe.Add(a, uint32(j)))
	ck = *(*int32)(unsafe.Add(a, _consts[20]))
	if ck != 0 {
		goto al
	}
	m.StepsLeft = b
	return w + 28 | 1
ah:
	m.StepsLeft = b - 1
	Fn3258(m, l0)
	a = m.M
	b = m.StepsLeft
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	bU = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	E = c | 1073741824
	aq = bU
	goto ai
aj:
	b0 = 13689592
	e = *(*int32)(unsafe.Add(a, _consts[22]))
	F = *(*int32)(unsafe.Add(a, uint32(e)+8))
	b1 = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, _consts[19])) = b1
	b2 = *(*int32)(unsafe.Add(a, uint32(F)+4))
	*(*int32)(unsafe.Add(a, _consts[23])) = b2
	*(*int32)(unsafe.Add(a, _consts[22])) = F
	b3 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ar = b3 - e
	if ar == 16384 {
		goto am
	}
	b9 = *(*int32)(unsafe.Add(a, _consts[24]))
	if 31 < uint32(b9) {
		goto q
	}
	ca = *(*int32)(unsafe.Add(a, _consts[25]))
	if ar == ca {
		cb = 13690700
		cc = *(*int32)(unsafe.Add(a, _consts[26]))
		*(*int32)(unsafe.Add(a, uint32(e)+8)) = cc
		*(*int32)(unsafe.Add(a, _consts[26])) = e
		cd = 13690704
		ce = *(*int32)(unsafe.Add(a, _consts[24]))
		*(*int32)(unsafe.Add(a, _consts[24])) = ce + 1
		goto k
	}
q:
	m.StepsLeft = b - 1
	Fn4966(m, e)
	a = m.M
	b = m.StepsLeft
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	goto k
am:
	b4 = *(*int32)(unsafe.Add(a, _consts[27]))
	if 31 < uint32(b4) {
		goto q
	}
	b5 = 13690708
	b6 = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = b6
	*(*int32)(unsafe.Add(a, _consts[28])) = e
	b7 = 13690712
	b8 = *(*int32)(unsafe.Add(a, _consts[27]))
	*(*int32)(unsafe.Add(a, _consts[27])) = b8 + 1
	goto k
ak:
	m.StepsLeft = b - 1
	Fn3257(m, j)
	a = m.M
	b = m.StepsLeft
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	goto p
al:
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(w)+24)))
	if cl != 149 {
		goto an
	}
	at = w
ao:
	m.StepsLeft = b
	return at | 1
an:
	*(*int32)(unsafe.Add(a, _consts[21])) = w
	as = 13689968
	*(*int32)(unsafe.Add(a, uint32(j))) = as
	at = as
	goto ao
v:
	cm = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, _consts[18])) = cm
	cn = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	co = *(*int32)(unsafe.Add(a, uint32(cn)+60))
	x = l0 + 48
	G = co
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if G != 0 {
		goto aq
	}
	if c&135790592 == 0 {
		goto r
	}
	if c&1048576 != 0 {
		goto ar
	}
as:
	if c&524288 != 0 {
		goto at
	}
au:
	if c&134217728 == 0 {
		goto r
	}
	cH = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	m.StepsLeft = b - 1
	Fn3322(m, cH)
	a = m.M
	b = m.StepsLeft
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
r:
	if c&4194304 == 0 {
		goto m
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	z = aH - 48
	cJ = *(*int32)(unsafe.Add(a, uint32(z)))
	aI = cJ - 1
	*(*int32)(unsafe.Add(a, uint32(z))) = aI
	if aI == 0 {
		goto av
	}
	cL = *(*int32)(unsafe.Add(a, uint32(aH-44)))
	if cL&-1008 != 0 {
		goto m
	}
	m.StepsLeft = b - 1
	Fn4665(m, z)
	a = m.M
	b = m.StepsLeft
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	m.StepsLeft = b
	return 1
aq:
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(x+9))))
	if cp == 0 {
		goto h
	}
	k = *(*int32)(unsafe.Add(a, uint32(x)))
	cq = *(*int32)(unsafe.Add(a, uint32(k)))
	au = cq - 1
	*(*int32)(unsafe.Add(a, uint32(k))) = au
	if au == 0 {
		goto aw
	}
	av = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if av == 26 {
		goto ax
	}
	ax = k
	ay = av
ay:
	if ay&-1008 != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn4665(m, ax)
	a = m.M
	b = m.StepsLeft
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
h:
	x = x + 16
	G = G - 1
	goto ap
aw:
	m.StepsLeft = b - 1
	Fn4681(m, k)
	a = m.M
	b = m.StepsLeft
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	goto h
ax:
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(k)+17)))
	if cs&2 == 0 {
		goto h
	}
	aw = *(*int32)(unsafe.Add(a, uint32(k)+8))
	ct = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	ax = aw
	ay = ct
	goto ay
ar:
	cv = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	m.StepsLeft = b - 1
	Fn3313(m, cv)
	a = m.M
	b = m.StepsLeft
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	goto as
at:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	cx = *(*int32)(unsafe.Add(a, uint32(H)+60))
	az = 4
	cy = *(*int32)(unsafe.Add(a, uint32(H)+44))
	cz = *(*int32)(unsafe.Add(a, uint32(H)+20))
	cA = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	y = l0 + cx<<(uint(az)%32) + cy<<(uint(az)%32) + 48
	aA = cz - cA
az:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(y+9))))
	if cB == 0 {
		goto i
	}
	l = *(*int32)(unsafe.Add(a, uint32(y)))
	cC = *(*int32)(unsafe.Add(a, uint32(l)))
	aB = cC - 1
	*(*int32)(unsafe.Add(a, uint32(l))) = aB
	if aB == 0 {
		goto aA
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if aC == 26 {
		goto aB
	}
	aE = l
	aF = aC
aC:
	if aF&-1008 != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn4665(m, aE)
	a = m.M
	b = m.StepsLeft
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
i:
	aG = aA + 1
	if aG != 0 {
		y = y + 16
		aA = aG
		goto az
	}
	goto au
aA:
	m.StepsLeft = b - 1
	Fn4681(m, l)
	a = m.M
	b = m.StepsLeft
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	goto i
aB:
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(l)+17)))
	if cE&2 == 0 {
		goto i
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l)+8))
	cF = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	aE = aD
	aF = cF
	goto aC
av:
	m.StepsLeft = b - 1
	Fn4404(m, z)
	a = m.M
	b = m.StepsLeft
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	m.StepsLeft = b
	return 1
w:
	m.StepsLeft = b - 1
	Fn3258(m, l0)
	a = m.M
	b = m.StepsLeft
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	goto x
y:
	m.StepsLeft = b - 1
	Fn3257(m, f)
	a = m.M
	b = m.StepsLeft
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn4026(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var J, bs, c, z, K, ap, bt, bu, g, aq, bv, ar, as, bw, q, at int32
	var au, bx, av, L, by, bz, bA, bB, aw, A, bC, bD, bE, N, bF, ax int32
	var bG, ay, bH, bI, bJ, bK, O, bL, az, bM, aA, bN, bO, aB, i, r int32
	var s, P, bP, bQ, Q, aC, bR, aD, n, R, bS, aE, bT, bU, aF, bV int32
	var aG, bW, bX, S, d, T, aH, U, bY, bZ, t, aI, b0, aJ, b1, b2 int32
	var b3, V, b4, aK, b5, aL, b6, b7, aM, b8, b9, ca, W, cb, aN, cc int32
	var aO, cd, ce, j, aP, B, cf, o, C, cg, aQ, ch, aR, X, aS, ci int32
	var cj, aT, ck, cl, cm, aU, cn, u, co, cp, aV, cq, cr, k, Y, cs int32
	var aW, ct, aX, cu, aY, cv, Z, aa, cw, e, D, v, cx, aZ, a0, cy int32
	var cz, cA, cB, a1, a2, cC, a3, ab, cD, cE, cF, cG, a4, E, cH, cI int32
	var cJ, ac, cK, a5, cL, a6, cM, cN, cO, cP, ad, cQ, a7, cR, a8, cS int32
	var cT, cU, w, a9, F, ae, G, cV, ba, cW, cX, bb, cY, bc, af, cZ int32
	var c0, c1, H, f, x, ag, h, bd, ah, I, c2, c3, p, ai, be, c4 int32
	var bf, bg, c5, c6, bh, c7, c8, c9, bi, da, y, db, dc, dd, de, l int32
	var aj, df, bj, dg, bk, dh, bl, di, bm, ak, al, am, dj, dk, an, dl int32
	var bn, dm, bo, dn, do, dp, dq, ao, dr, bp, ds, bq, dt, du, dv, dw int32
	var br int32
	var dx, dy int64
	J = 0
	bs = m.G0
	c = bs - 48
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if K&6 != 0 {
		goto z
	}
	if K != 8 {
		goto A
	}
	ap = l0 + z
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+8)))
	if bt != 0 {
		g = ap
		goto g
	}
	m.StepsLeft = b - 1
	Fn3757(m, z, l0)
	a = m.M
	b = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	g = 13689280
g:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if aq == 7 {
		aB = g
		goto p
	}
	if aq != 10 {
		q = g
		goto q
	}
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if bv&12 == 0 {
		q = g
		goto q
	}
	ar = *(*int32)(unsafe.Add(a, uint32(g)))
	as = ar + 8
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+16)))
	if bw == 7 {
		aB = as
		goto p
	}
	q = as
q:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(q)+8)))
	if at == 10 {
		goto B
	}
	av = q
	L = at
C:
	switch L {
	case 0:
		aw = 8599186
		goto r
	default:
	case 2:
		goto D
	case 3:
		goto E
	case 8:
		goto F
	}
	m.StepsLeft = b - 1
	bB = Fn668(m, L)
	a = m.M
	b = m.StepsLeft
	A = bB
h:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = A
	m.StepsLeft = b - 1
	Fn4507(m, 8580085, c+16)
	a = m.M
	b = m.StepsLeft
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if bD&6 == 0 {
		goto i
	}
	bE = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	N = l0 + bE
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(N)+9)))
	if bF == 0 {
		goto i
	}
	ax = *(*int32)(unsafe.Add(a, uint32(N)))
	bG = *(*int32)(unsafe.Add(a, uint32(ax)))
	ay = bG - 1
	*(*int32)(unsafe.Add(a, uint32(ax))) = ay
	if ay != 0 {
		goto i
	}
	bH = *(*int32)(unsafe.Add(a, uint32(N)))
	m.StepsLeft = b - 1
	Fn4681(m, bH)
	a = m.M
	b = m.StepsLeft
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
i:
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if bJ&6 == 0 {
		goto b
	}
	bK = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	O = l0 + bK
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(O)+9)))
	if bL == 0 {
		goto b
	}
	az = *(*int32)(unsafe.Add(a, uint32(O)))
	bM = *(*int32)(unsafe.Add(a, uint32(az)))
	aA = bM - 1
	*(*int32)(unsafe.Add(a, uint32(az))) = aA
	if aA != 0 {
		goto b
	}
	bN = *(*int32)(unsafe.Add(a, uint32(O)))
	m.StepsLeft = b - 1
	Fn4681(m, bN)
	a = m.M
	b = m.StepsLeft
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
b:
	dw = *(*int32)(unsafe.Add(a, uint32(l0)))
	br = dw
G:
	m.G0 = c + 48
	m.StepsLeft = b
	return br
z:
	g = l0 + z
	goto g
A:
	if K != 1 {
		g = J
		goto g
	}
	g = z
	goto g
a:
	m.StepsLeft = b
	return 0
p:
	i = *(*int32)(unsafe.Add(a, uint32(aB)))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if r != 0 {
		goto H
	}
	aD = 4
	n = l0 + aD
	R = *(*int32)(unsafe.Add(a, uint32(i)+24))
	bS = *(*int32)(unsafe.Add(a, _consts[23]))
	aE = *(*int32)(unsafe.Add(a, _consts[19]))
	if uint32(R) < uint32((bS-aE)>>(uint(aD)%32)) {
		goto I
	}
	bU = *(*int32)(unsafe.Add(a, uint32(n)))
	m.StepsLeft = b - 1
	aF = Fn3319(m, bU, 0, R)
	a = m.M
	b = m.StepsLeft
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aF
	aG = aF
J:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = 1
	bW = *(*int32)(unsafe.Add(a, uint32(i)+20))
	bX = *(*int32)(unsafe.Add(a, uint32(i)+16))
	S = 0
	d = bX
	T = aG + 48
	aH = J
	U = bW
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if U == 0 {
		goto d
	}
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if bY&4 != 0 {
		goto L
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(d)+20))
	t = bZ
	aI = d + 24
M:
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if b0 == 0 {
		Z = S
		aa = T
		goto j
	}
	if t != 0 {
		goto N
	}
	if S&1 == 0 {
		j = T
		goto s
	}
	aM = 0
	m.StepsLeft = b - 1
	Fn4505(m, aM, 8438895, aM)
	a = m.M
	b = m.StepsLeft
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if b9&6 == 0 {
		goto b
	}
	ca = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	W = l0 + ca
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(W)+9)))
	if cb == 0 {
		goto b
	}
	aN = *(*int32)(unsafe.Add(a, uint32(W)))
	cc = *(*int32)(unsafe.Add(a, uint32(aN)))
	aO = cc - 1
	*(*int32)(unsafe.Add(a, uint32(aN))) = aO
	if aO != 0 {
		goto b
	}
	cd = *(*int32)(unsafe.Add(a, uint32(W)))
	m.StepsLeft = b - 1
	Fn4681(m, cd)
	a = m.M
	b = m.StepsLeft
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	goto b
B:
	au = *(*int32)(unsafe.Add(a, uint32(q)))
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(au)+16)))
	av = au + 8
	L = bx
	goto C
r:
	A = aw
	goto h
E:
	aw = 8641412
	goto r
D:
	A = 8654103
	goto h
F:
	by = *(*int32)(unsafe.Add(a, uint32(av)))
	bz = *(*int32)(unsafe.Add(a, uint32(by)+16))
	bA = *(*int32)(unsafe.Add(a, uint32(bz)+4))
	A = bA + 16
	goto h
d:
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if dp&6 == 0 {
		goto k
	}
	dq = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ao = l0 + dq
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+9)))
	if dr == 0 {
		goto k
	}
	bp = *(*int32)(unsafe.Add(a, uint32(ao)))
	ds = *(*int32)(unsafe.Add(a, uint32(bp)))
	bq = ds - 1
	*(*int32)(unsafe.Add(a, uint32(bp))) = bq
	if bq != 0 {
		goto k
	}
	dt = *(*int32)(unsafe.Add(a, uint32(ao)))
	m.StepsLeft = b - 1
	Fn4681(m, dt)
	a = m.M
	b = m.StepsLeft
	du = m.ExcPending
	if du != 0 {
		goto a
	}
k:
	dv = *(*int32)(unsafe.Add(a, uint32(l0)))
	br = dv + 28
	goto G
c:
	D = *(*int32)(unsafe.Add(a, uint32(i)+24))
	v = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	switch cx - 1 {
	case 0:
		goto O
	default:
	case 3:
		goto P
	}
	cy = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	cz = *(*int32)(unsafe.Add(a, uint32(cy)+4))
	if 0 <= cz {
		goto Q
	}
R:
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if a1 == 10 {
		goto S
	}
	a3 = e
	ab = a1
T:
	switch ab {
	case 0:
		a4 = 8599186
		goto t
	default:
	case 2:
		goto U
	case 3:
		goto V
	case 8:
		goto W
	}
	m.StepsLeft = b - 1
	cG = Fn668(m, ab)
	a = m.M
	b = m.StepsLeft
	E = cG
l:
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	m.StepsLeft = b - 1
	Fn4507(m, 8580247, c)
	a = m.M
	b = m.StepsLeft
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if cI&6 == 0 {
		goto m
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ac = l0 + cJ
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+9)))
	if cK == 0 {
		goto m
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(ac)))
	cL = *(*int32)(unsafe.Add(a, uint32(a5)))
	a6 = cL - 1
	*(*int32)(unsafe.Add(a, uint32(a5))) = a6
	if a6 != 0 {
		goto m
	}
	cM = *(*int32)(unsafe.Add(a, uint32(ac)))
	m.StepsLeft = b - 1
	Fn4681(m, cM)
	a = m.M
	b = m.StepsLeft
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
m:
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if cO&6 == 0 {
		goto b
	}
	cP = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ad = l0 + cP
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+9)))
	if cQ == 0 {
		goto b
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(ad)))
	cR = *(*int32)(unsafe.Add(a, uint32(a7)))
	a8 = cR - 1
	*(*int32)(unsafe.Add(a, uint32(a7))) = a8
	if a8 != 0 {
		goto b
	}
	cS = *(*int32)(unsafe.Add(a, uint32(ad)))
	m.StepsLeft = b - 1
	Fn4681(m, cS)
	a = m.M
	b = m.StepsLeft
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	goto b
X:
	m.StepsLeft = b - 1
	Fn3757(m, s, l0)
	a = m.M
	b = m.StepsLeft
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	e = 13689280
	goto c
H:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if r&6 != 0 {
		goto Y
	}
	if r != 8 {
		goto Z
	}
	Q = l0 + s
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+8)))
	if aC == 0 {
		goto X
	}
	if aC != 10 {
		e = Q
		goto c
	}
	bR = *(*int32)(unsafe.Add(a, uint32(Q)))
	e = bR + 8
	goto c
Y:
	if r == 2 {
		goto aa
	}
	P = l0 + s
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(P)+8)))
	if bP != 10 {
		e = P
		goto c
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(P)))
	e = bQ + 8
	goto c
aa:
	e = l0 + s
	goto c
Z:
	if r != 1 {
		e = J
		goto c
	}
	e = s
	goto c
I:
	*(*int32)(unsafe.Add(a, _consts[19])) = aE + R<<4
	bT = *(*int32)(unsafe.Add(a, uint32(n)))
	aG = bT
	goto J
L:
	t = aH
	aI = d + 16
	goto M
j:
	S = Z
	d = aI
	T = aa
	aH = t
	U = U - 1
	goto K
s:
	aP = *(*int32)(unsafe.Add(a, uint32(c)+44))
	B = aP - 1
	cf = *(*int32)(unsafe.Add(a, uint32(n)))
	o = *(*int32)(unsafe.Add(a, uint32(cf)+12))
	C = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if uint32(B) < uint32(C) {
		goto ab
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(o)+5)))
	if ch&64 == 0 {
		aV = aQ
		goto u
	}
	aR = C
	X = aQ
ac:
	aS = *(*int32)(unsafe.Add(a, uint32(o)+28))
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(aS+aR*20)+11)))
	if ci&6 == 0 {
		aV = X
		goto u
	}
	if X == 10 {
		k = d
		goto e
	}
	if uint32(C) <= uint32(B) {
		goto ad
	}
	aT = B
ae:
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(aS+aT*20)+11)))
	if ck&4 != 0 {
		k = d
		goto e
	}
af:
	m.StepsLeft = b - 1
	Fn3294(m, o, aP)
	a = m.M
	b = m.StepsLeft
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if cm != 0 {
		goto ag
	}
ah:
	m.StepsLeft = b - 1
	u = Fn4990(m)
	a = m.M
	b = m.StepsLeft
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(u))) = 111669149697
	dx = *(*int64)(unsafe.Add(a, uint32(d)))
	cp = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = cp
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = dx
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(j))) = u
v:
	if t != 0 {
		Z = 1
		aa = j
		goto j
	}
	aX = *(*int32)(unsafe.Add(a, uint32(n)))
	cu = *(*int32)(unsafe.Add(a, uint32(aX)+28))
	aY = 1
	*(*int32)(unsafe.Add(a, uint32(aX)+28)) = cu + aY
	cv = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = cv + aY
	Z = 0
	aa = j + 16
	goto j
N:
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = 0
	m.StepsLeft = b - 1
	aJ = Fn3324(m, n, t, c+44, c+32)
	a = m.M
	b = m.StepsLeft
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	if aJ != 0 {
		j = aJ
		goto s
	}
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if b2&6 == 0 {
		goto b
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	V = l0 + b3
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(V)+9)))
	if b4 == 0 {
		goto b
	}
	aK = *(*int32)(unsafe.Add(a, uint32(V)))
	b5 = *(*int32)(unsafe.Add(a, uint32(aK)))
	aL = b5 - 1
	*(*int32)(unsafe.Add(a, uint32(aK))) = aL
	if aL != 0 {
		goto b
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(V)))
	m.StepsLeft = b - 1
	Fn4681(m, b6)
	a = m.M
	b = m.StepsLeft
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	goto b
e:
	Y = *(*int32)(unsafe.Add(a, uint32(k)))
	cs = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = aW
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = cs
	*(*int32)(unsafe.Add(a, uint32(j))) = Y
	if aW&65280 == 0 {
		goto v
	}
	ct = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = ct + 1
	goto v
u:
	if aV != 10 {
		k = d
		goto e
	}
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(o)+6)))
	if cq&4 != 0 {
		k = d
		goto e
	}
	cr = *(*int32)(unsafe.Add(a, uint32(d)))
	k = cr + 8
	goto e
ab:
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	aR = B
	X = cg
	goto ac
ad:
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(o)+5)))
	if cj&64 == 0 {
		goto af
	}
	aT = C
	goto ae
ag:
	aU = *(*int32)(unsafe.Add(a, uint32(d)))
	cn = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = cn + 1
	goto ah
n:
	if w < 0 {
		goto ai
	}
	F = w
aj:
	if base.B2i32(F <= 0)|base.B2i32(uint32(D) <= uint32(v)) != 0 {
		goto o
	}
	ae = D - v
	if ae < F {
		goto ak
	}
	G = F
al:
	cV = *(*int32)(unsafe.Add(a, _consts[23]))
	ba = *(*int32)(unsafe.Add(a, _consts[19]))
	if uint32(G) < uint32((cV-ba)>>4) {
		goto am
	}
	cX = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	bb = Fn3319(m, cX, 0, G)
	a = m.M
	b = m.StepsLeft
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bb
	bc = bb
an:
	af = 1
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = af
	cZ = *(*int32)(unsafe.Add(a, uint32(i)+8))
	c0 = *(*int32)(unsafe.Add(a, uint32(i)+16))
	c1 = *(*int32)(unsafe.Add(a, uint32(i)+20))
	H = v
	f = c0
	x = af
	ag = c1
	h = bc + 48
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ag == 0 {
		goto o
	}
	bd = f + 8
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(bd))))
	if ah == 0 {
		ak = H
		al = x
		am = h
		goto w
	}
	if H != 0 {
		goto ap
	}
	I = x - 1
	c2 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if c2 <= I {
		goto o
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = *(*int32)(unsafe.Add(a, uint32(c3)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(p)+20))
	be = base.B2i32(uint32(I) < uint32(ai))
	if be == 0 {
		goto aq
	}
	bf = I
ar:
	bg = *(*int32)(unsafe.Add(a, uint32(p)+28))
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(bg+bf*20)+11)))
	if c5&6 == 0 {
		goto x
	}
	if ah == 10 {
		l = f
		goto f
	}
	if be == 0 {
		goto as
	}
	bh = I
at:
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(bg+bh*20)+11)))
	if c7&4 != 0 {
		l = f
		goto f
	}
au:
	m.StepsLeft = b - 1
	Fn3294(m, p, x)
	a = m.M
	b = m.StepsLeft
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(f+9))))
	if c9 != 0 {
		goto av
	}
aw:
	m.StepsLeft = b - 1
	y = Fn4990(m)
	a = m.M
	b = m.StepsLeft
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(y))) = 111669149697
	dc = *(*int32)(unsafe.Add(a, uint32(bd)))
	dy = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(y)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = dc
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = dy
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(h))) = y
y:
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dh = *(*int32)(unsafe.Add(a, uint32(bk)+28))
	bl = 1
	*(*int32)(unsafe.Add(a, uint32(bk)+28)) = dh + bl
	di = *(*int32)(unsafe.Add(a, uint32(c)+44))
	bm = di + bl
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = bm
	ak = 0
	al = bm
	am = h + 16
w:
	H = ak
	f = f + (cZ<<(uint(af)%32)&8 ^ 24)
	x = al
	ag = ag - 1
	h = am
	goto ao
O:
	a0 = D - v
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = a0
	w = a0
	goto n
P:
	aZ = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aZ
	w = aZ
	goto n
ax:
	cU = *(*int32)(unsafe.Add(a, uint32(c)+32))
	w = cU
	goto n
Q:
	m.StepsLeft = b - 1
	cA = Fn696(m, e, c+32, 3)
	a = m.M
	b = m.StepsLeft
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	if cA != 0 {
		goto ax
	}
	goto R
S:
	a2 = *(*int32)(unsafe.Add(a, uint32(e)))
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(a2)+16)))
	a3 = a2 + 8
	ab = cC
	goto T
t:
	E = a4
	goto l
V:
	a4 = 8641412
	goto t
U:
	E = 8654103
	goto l
W:
	cD = *(*int32)(unsafe.Add(a, uint32(a3)))
	cE = *(*int32)(unsafe.Add(a, uint32(cD)+16))
	cF = *(*int32)(unsafe.Add(a, uint32(cE)+4))
	E = cF + 16
	goto l
ai:
	a9 = D - v + w
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = a9
	F = a9
	goto aj
o:
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if dj&6 == 0 {
		goto d
	}
	dk = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	an = l0 + dk
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(an)+9)))
	if dl == 0 {
		goto d
	}
	bn = *(*int32)(unsafe.Add(a, uint32(an)))
	dm = *(*int32)(unsafe.Add(a, uint32(bn)))
	bo = dm - 1
	*(*int32)(unsafe.Add(a, uint32(bn))) = bo
	if bo != 0 {
		goto d
	}
	dn = *(*int32)(unsafe.Add(a, uint32(an)))
	m.StepsLeft = b - 1
	Fn4681(m, dn)
	a = m.M
	b = m.StepsLeft
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	goto d
ak:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = ae
	G = ae
	goto al
am:
	*(*int32)(unsafe.Add(a, _consts[19])) = ba + G<<4
	cW = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bc = cW
	goto an
ap:
	ak = H - 1
	al = x
	am = h
	goto w
f:
	aj = *(*int32)(unsafe.Add(a, uint32(l)))
	df = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = bj
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = df
	*(*int32)(unsafe.Add(a, uint32(h))) = aj
	if bj&65280 == 0 {
		goto y
	}
	dg = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = dg + 1
	goto y
x:
	if ah != 10 {
		l = f
		goto f
	}
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(p)+6)))
	if dd&4 != 0 {
		l = f
		goto f
	}
	de = *(*int32)(unsafe.Add(a, uint32(f)))
	l = de + 8
	goto f
aq:
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(p)+5)))
	if c4&64 == 0 {
		goto x
	}
	bf = ai
	goto ar
as:
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(p)+5)))
	if c6&64 == 0 {
		goto au
	}
	bh = ai
	goto at
av:
	bi = *(*int32)(unsafe.Add(a, uint32(f)))
	da = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = da + 1
	goto aw
}
func Fn4163(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, cs, c, C, aS, ct, cu, aT, cv, cw, aU, cx, af, cy, aV, d int32
	var cz, ag, aW, r, cA, D, aX, aY, E, aZ, a0, a1, cB, cC, a2, cD int32
	var cE, ah, a3, a4, ai, cF, e, y, z, aj, F, a5, ak, cG, h, al int32
	var a6, a7, cH, am, a8, cI, s, cJ, cK, cL, cM, cN, cO, G, cP, cQ int32
	var a9, cR, ba, bb, cS, bc, cT, j, cU, H, cV, bd, be, an, ao, bf int32
	var bg, cW, cX, bh, I, bi, J, bj, K, cY, cZ, bk, c0, bl, bm, c1 int32
	var bn, c2, k, c3, L, c4, bo, bp, ap, aq, bq, br, c5, c6, bs, N int32
	var bt, O, bu, ar, A, c7, c8, c9, da, t, as, db, dc, at, dd, de int32
	var df, au, l, dg, P, dh, bv, bw, av, aw, bx, by, di, dj, bz, Q int32
	var bA, R, bB, dk, ax, dl, bC, bD, dm, ay, dn, do, dp, dq, dr, ds int32
	var az, bE, dt, du, dv, bF, bG, dw, bH, bI, bJ, aA, S, bK, dx, dy int32
	var bL, dz, f, bM, dA, dB, u, dC, dD, dE, dF, dG, dH, bN, bO, dI int32
	var g, aB, dJ, T, aC, dK, aD, i, bP, bQ, dL, aE, bR, dM, v, dN int32
	var dO, dP, dQ, dR, dS, U, dT, dU, bS, dV, bT, bU, dW, bV, dX, n int32
	var dY, V, dZ, bW, bX, aF, aG, bY, bZ, d0, d1, b0, W, b1, X, b2 int32
	var Y, d2, d3, b3, d4, b4, b5, d5, b6, d6, o, d7, Z, d8, b7, b8 int32
	var aH, aI, b9, ca, d9, ea, cb, aa, cc, ab, cd, aJ, B, eb, ec, ed int32
	var ee, w, aK, ef, eg, aL, eh, ei, ej, aM, p, ek, ac, el, ce, cf int32
	var aN, aO, cg, ch, em, en, ci, ad, cj, ae, ck, eo, aP, ep, cl, cm int32
	var eq, aQ, er, es, et, eu, ev, ew, ex, cn, ey, ez, eA, eB, eC, co int32
	var eD, eE, eF, eG, eH, eI, eJ, cp, eK, eL, q, aR, eM, eN, eO, cq int32
	var eP, eQ, eR, eS, cr, eT, eU, eV, eW, eX, eY int32
	_, _ = eA, eR
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	cs = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	c = l0 + cs
	C = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(x) <= uint32(C) {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(c))) = 10629580
	bL = x
J:
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+27)))
	if dz&8 == 0 {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	bM = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	dA = *(*int32)(unsafe.Add(a, uint32(bM)+28))
	dB = *(*int32)(unsafe.Add(a, uint32(bM)+20))
	u = dA + dB*20
	dC = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if dC&33554431 != 0 {
		goto K
	}
	eC = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if eC == 0 {
		goto L
	}
	eF = *(*int32)(unsafe.Add(a, uint32(f)))
	if uint32(eF) < 2 {
		goto u
	}
	m.StepsLeft = b - 1
	eG = Fn4568(m, f)
	a = m.M
	b = m.StepsLeft
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(c))) = eG
	eI = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if eI&64 != 0 {
		goto u
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = eJ - 1
u:
	cp = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	eK = *(*int32)(unsafe.Add(a, uint32(cp)+20))
	eL = *(*int32)(unsafe.Add(a, uint32(cp)+16))
	q = eL
	aR = eK * 24
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aR == 0 {
		goto d
	}
	eM = int32(*(*uint8)(unsafe.Add(a, uint32(q+8))))
	if eM != 0 {
		goto N
	}
O:
	cr = 24
	q = q + cr
	aR = aR - cr
	goto M
v:
	eY = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return eY
i:
	m.StepsLeft = b - 1
	Fn3262(m, cH, r, aj, e)
	a = m.M
	b = m.StepsLeft
	eV = m.ExcPending
	if eV != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = z
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 0
	eW = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = z
	eX = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = eX + (z - eW)
	goto v
I:
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ct = *(*int32)(unsafe.Add(a, uint32(aS)+28))
	cu = *(*int32)(unsafe.Add(a, uint32(aS)+20))
	m.StepsLeft = b - 1
	aT = Fn4543(m, C-x+1)
	a = m.M
	b = m.StepsLeft
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(c))) = aT
	m.StepsLeft = b - 1
	Fn4549(m, aT)
	a = m.M
	b = m.StepsLeft
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	cx = *(*int32)(unsafe.Add(a, uint32(aU)+60))
	af = 4
	cy = *(*int32)(unsafe.Add(a, uint32(aU)+44))
	aV = l0 + cx<<(uint(af)%32) + cy<<(uint(af)%32)
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	cz = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ag = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aW = cz + ag<<(uint(af)%32)
	r = ct + cu*20
	cA = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if cA&33554431 == 0 {
		goto P
	}
	cF = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = cF | 524288
	e = aV + 48
	y = aW
	z = ag
	aj = x
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	F = *(*int32)(unsafe.Add(a, uint32(r)+8))
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if a5 == 10 {
		goto R
	}
	h = e
	al = 0
	a6 = a5
S:
	a7 = a6 & 255
	if int32(uint32(F)>>(uint(a7)%32))&1 != 0 {
		goto b
	}
	cH = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if base.B2i32(F&29360128 == 0)|base.B2i32(a7 != 8) != 0 {
		goto e
	}
	if F&4194304 != 0 {
		goto T
	}
	K = *(*int32)(unsafe.Add(a, uint32(r)+4))
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(K)+4)))
	if cY&32 != 0 {
		goto U
	}
	m.StepsLeft = b - 1
	bn = Fn3251(m, K, 388)
	a = m.M
	b = m.StepsLeft
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	if bn == 0 {
		goto e
	}
	k = bn
w:
	c3 = *(*int32)(unsafe.Add(a, uint32(h)))
	L = *(*int32)(unsafe.Add(a, uint32(c3)+16))
	if L == k {
		goto b
	}
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+16)))
	if c4&1 != 0 {
		goto V
	}
	bs = L
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = *(*int32)(unsafe.Add(a, uint32(bs)+8))
	bt = base.B2i32(N == k)
	if N == k {
		O = bt
		goto j
	}
	if N != 0 {
		bs = N
		goto W
	}
	O = bt
j:
	bu = O
X:
	if bu != 0 {
		goto b
	}
e:
	ar = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if ar&4096 != 0 {
		goto Y
	}
Z:
	if ar&32768 == 0 {
		goto f
	}
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if c9 != 8 {
		goto f
	}
	da = *(*int32)(unsafe.Add(a, _consts[18]))
	t = da
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if t == 0 {
		goto x
	}
	as = *(*int32)(unsafe.Add(a, uint32(t)+16))
	db = int32(*(*uint8)(unsafe.Add(a, uint32(t)+24)))
	if db == 8 {
		goto ab
	}
	if as != 0 {
		au = as
		goto k
	}
	at = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if at != 0 {
		goto ac
	}
ad:
	df = *(*int32)(unsafe.Add(a, uint32(t)+32))
	t = df
	goto aa
a:
	m.StepsLeft = b
	return 0
y:
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = S
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 0
	dx = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = S
	dy = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = dy + (S - dx)
	bL = bK
	goto J
P:
	D = 0
	aX = ag
	aY = x
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	E = D + aV
	aZ = E + 56
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if a0&65280 != 0 {
		goto af
	}
	a2 = a0
ag:
	cD = *(*int32)(unsafe.Add(a, uint32(E+48)))
	cE = *(*int32)(unsafe.Add(a, uint32(E+52)))
	ah = D + aW
	*(*int32)(unsafe.Add(a, uint32(ah+8))) = a2
	*(*int32)(unsafe.Add(a, uint32(ah+4))) = cE
	*(*int32)(unsafe.Add(a, uint32(ah))) = cD
	a3 = 1
	a4 = aX + a3
	ai = aY + a3
	if uint32(ai) <= uint32(C) {
		D = D + 16
		aX = a4
		aY = ai
		goto ae
	}
	S = a4
	bK = ai
	goto y
af:
	a1 = *(*int32)(unsafe.Add(a, uint32(E+48)))
	cB = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = cB + 1
	cC = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a2 = cC
	goto ag
ah:
	S = bJ
	bK = aA
	goto y
b:
	az = *(*int32)(unsafe.Add(a, uint32(e)))
	bE = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if bE&65280 != 0 {
		goto ai
	}
	bF = bE
	bG = az
aj:
	dw = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = bF
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = dw
	*(*int32)(unsafe.Add(a, uint32(y))) = bG
	bH = 16
	bI = 1
	bJ = z + bI
	aA = aj + bI
	if uint32(aA) <= uint32(C) {
		e = e + bH
		y = y + bH
		z = bJ
		aj = aA
		goto Q
	}
	goto ah
R:
	ak = *(*int32)(unsafe.Add(a, uint32(e)))
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+16)))
	h = ak + 8
	al = ak
	a6 = cG
	goto S
ak:
	dp = *(*int32)(unsafe.Add(a, uint32(h)))
	dq = *(*int32)(unsafe.Add(a, uint32(dp)+16))
	m.StepsLeft = b - 1
	dr = Fn3276(m, am, dq)
	a = m.M
	b = m.StepsLeft
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	if dr == 0 {
		goto i
	}
	goto b
T:
	am = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if F&524288 != 0 {
		goto ak
	}
	a8 = am + 4
	cI = *(*int32)(unsafe.Add(a, uint32(am)))
	s = a8
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(a8+cI<<3) <= uint32(s) {
		goto e
	}
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(s+6))))
	if cJ&8 != 0 {
		goto am
	}
	G = *(*int32)(unsafe.Add(a, uint32(s)))
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(G)+4)))
	if cP&32 != 0 {
		goto an
	}
	m.StepsLeft = b - 1
	bc = Fn3251(m, G, 388)
	a = m.M
	b = m.StepsLeft
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	if bc == 0 {
		goto l
	}
	j = bc
z:
	cU = *(*int32)(unsafe.Add(a, uint32(h)))
	H = *(*int32)(unsafe.Add(a, uint32(cU)+16))
	if H == j {
		goto b
	}
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	if cV&1 != 0 {
		goto ao
	}
	bh = H
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = *(*int32)(unsafe.Add(a, uint32(bh)+8))
	bi = base.B2i32(I == j)
	if I == j {
		J = bi
		goto m
	}
	if I != 0 {
		bh = I
		goto ap
	}
	J = bi
m:
	bj = J
aq:
	if bj != 0 {
		goto b
	}
l:
	s = s + 8
	goto al
am:
	cK = *(*int32)(unsafe.Add(a, uint32(s)))
	cL = *(*int32)(unsafe.Add(a, uint32(h)))
	cM = *(*int32)(unsafe.Add(a, uint32(cL)+16))
	m.StepsLeft = b - 1
	cN = Fn3276(m, cK, cM)
	a = m.M
	b = m.StepsLeft
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	if cN == 0 {
		goto l
	}
	goto b
an:
	cQ = *(*int32)(unsafe.Add(a, _consts[29]))
	a9 = *(*int32)(unsafe.Add(a, uint32(G)))
	if uint32(int32(uint32(a9-1)>>2)) < uint32(cQ) {
		goto ar
	}
as:
	m.StepsLeft = b - 1
	bb = Fn3244(m, G, 0, 128)
	a = m.M
	b = m.StepsLeft
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	if bb != 0 {
		j = bb
		goto z
	}
	goto l
ar:
	cR = *(*int32)(unsafe.Add(a, _consts[30]))
	ba = *(*int32)(unsafe.Add(a, uint32(cR+a9)))
	if ba != 0 {
		j = ba
		goto z
	}
	goto as
ao:
	bd = *(*int32)(unsafe.Add(a, uint32(H)+272))
	if bd == 0 {
		goto at
	}
	be = bd + 1
	an = 0
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ao = be - 1
	bf = 0
	bg = base.B2i32(ao != bf)
	if ao == bf {
		J = bg
		goto m
	}
	cW = *(*int32)(unsafe.Add(a, uint32(H)+288))
	cX = *(*int32)(unsafe.Add(a, uint32(cW+an)))
	if cX != j {
		be = ao
		an = an + 4
		goto au
	}
	J = bg
	goto m
at:
	bj = 0
	goto aq
U:
	cZ = *(*int32)(unsafe.Add(a, _consts[29]))
	bk = *(*int32)(unsafe.Add(a, uint32(K)))
	if uint32(int32(uint32(bk-1)>>2)) < uint32(cZ) {
		goto av
	}
aw:
	m.StepsLeft = b - 1
	bm = Fn3244(m, K, 0, 128)
	a = m.M
	b = m.StepsLeft
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	if bm != 0 {
		k = bm
		goto w
	}
	goto e
av:
	c0 = *(*int32)(unsafe.Add(a, _consts[30]))
	bl = *(*int32)(unsafe.Add(a, uint32(c0+bk)))
	if bl != 0 {
		k = bl
		goto w
	}
	goto aw
V:
	bo = *(*int32)(unsafe.Add(a, uint32(L)+272))
	if bo == 0 {
		goto ax
	}
	bp = bo + 1
	ap = 0
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aq = bp - 1
	bq = 0
	br = base.B2i32(aq != bq)
	if aq == bq {
		O = br
		goto j
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(L)+288))
	c6 = *(*int32)(unsafe.Add(a, uint32(c5+ap)))
	if c6 != k {
		bp = aq
		ap = ap + 4
		goto ay
	}
	O = br
	goto j
ax:
	bu = 0
	goto X
Y:
	A = 0
	m.StepsLeft = b - 1
	c7 = Fn772(m, h, A, A, A, A, A)
	a = m.M
	b = m.StepsLeft
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	if c7 != 0 {
		goto b
	}
	goto Z
f:
	if al != 0 {
		goto az
	}
aA:
	ax = 0
	dl = *(*int32)(unsafe.Add(a, _consts[18]))
	bC = *(*int32)(unsafe.Add(a, uint32(dl)+32))
	if bC == ax {
		ay = ax
		goto A
	}
	bD = *(*int32)(unsafe.Add(a, uint32(bC)+12))
	if bD == 0 {
		ay = ax
		goto A
	}
	dm = *(*int32)(unsafe.Add(a, uint32(bD)+4))
	ay = int32(uint32(dm) >> 31)
A:
	m.StepsLeft = b - 1
	dn = Fn3264(m, ar, h, ay, 0)
	a = m.M
	b = m.StepsLeft
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	if dn != 0 {
		goto b
	}
	goto i
B:
	if l == 0 {
		goto f
	}
	dg = *(*int32)(unsafe.Add(a, uint32(h)))
	P = *(*int32)(unsafe.Add(a, uint32(dg)+16))
	if P == l {
		goto b
	}
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(l)+16)))
	if dh&1 != 0 {
		goto aB
	}
	bz = P
aC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Q = *(*int32)(unsafe.Add(a, uint32(bz)+8))
	bA = base.B2i32(Q == l)
	if Q == l {
		R = bA
		goto n
	}
	if Q != 0 {
		bz = Q
		goto aC
	}
	R = bA
n:
	bB = R
aD:
	if bB != 0 {
		goto b
	}
	goto f
x:
	l = 0
	goto B
aE:
	l = au
	goto B
k:
	goto aE
ab:
	dc = *(*int32)(unsafe.Add(a, uint32(as)+16))
	au = dc
	goto k
ac:
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	if dd != 1 {
		goto x
	}
	de = *(*int32)(unsafe.Add(a, uint32(at)+12))
	if de != 0 {
		au = 0
		goto k
	}
	goto ad
aB:
	bv = *(*int32)(unsafe.Add(a, uint32(P)+272))
	if bv == 0 {
		goto aF
	}
	bw = bv + 1
	av = 0
aG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aw = bw - 1
	bx = 0
	by = base.B2i32(aw != bx)
	if aw == bx {
		R = by
		goto n
	}
	di = *(*int32)(unsafe.Add(a, uint32(P)+288))
	dj = *(*int32)(unsafe.Add(a, uint32(di+av)))
	if dj != l {
		bw = aw
		av = av + 4
		goto aG
	}
	R = by
	goto n
aF:
	bB = 0
	goto aD
az:
	dk = *(*int32)(unsafe.Add(a, uint32(al)+24))
	if dk != 0 {
		goto i
	}
	goto aA
ai:
	dt = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(az))) = dt + 1
	du = *(*int32)(unsafe.Add(a, uint32(e)))
	dv = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bF = dv
	bG = du
	goto aj
o:
	m.StepsLeft = b - 1
	Fn3262(m, dL, u, bL, g)
	a = m.M
	b = m.StepsLeft
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
	goto v
d:
	eT = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return eT + 28
K:
	dD = *(*int32)(unsafe.Add(a, uint32(f)))
	if uint32(dD) < 2 {
		goto C
	}
	m.StepsLeft = b - 1
	dE = Fn4568(m, f)
	a = m.M
	b = m.StepsLeft
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(c))) = dE
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if dG&64 != 0 {
		goto C
	}
	dH = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = dH - 1
C:
	bN = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)+16))
	dI = *(*int32)(unsafe.Add(a, uint32(bN)+20))
	g = bO
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if g == bO+dI*24 {
		goto d
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if aB != 0 {
		goto aI
	}
aJ:
	g = g + 24
	goto aH
aI:
	dJ = *(*int32)(unsafe.Add(a, uint32(g)+20))
	T = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if aB == 10 {
		goto aK
	}
	aD = 0
	i = g
	bP = aB
aL:
	bQ = bP & 255
	if int32(uint32(T)>>(uint(bQ)%32))&1 != 0 {
		goto c
	}
	dL = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if base.B2i32(T&29360128 == 0)|base.B2i32(bQ != 8) != 0 {
		goto g
	}
	if T&4194304 != 0 {
		goto aM
	}
	Y = *(*int32)(unsafe.Add(a, uint32(u)+4))
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+4)))
	if d2&32 != 0 {
		goto aN
	}
	m.StepsLeft = b - 1
	b6 = Fn3251(m, Y, 388)
	a = m.M
	b = m.StepsLeft
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	if b6 == 0 {
		goto g
	}
	o = b6
D:
	d7 = *(*int32)(unsafe.Add(a, uint32(i)))
	Z = *(*int32)(unsafe.Add(a, uint32(d7)+16))
	if Z == o {
		goto c
	}
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(o)+16)))
	if d8&1 != 0 {
		goto aO
	}
	cb = Z
aP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aa = *(*int32)(unsafe.Add(a, uint32(cb)+8))
	cc = base.B2i32(aa == o)
	if aa == o {
		ab = cc
		goto p
	}
	if aa != 0 {
		cb = aa
		goto aP
	}
	ab = cc
p:
	cd = ab
aQ:
	if cd != 0 {
		goto c
	}
g:
	aJ = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if aJ&4096 != 0 {
		goto aR
	}
aS:
	if aJ&32768 == 0 {
		goto h
	}
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if ed != 8 {
		goto h
	}
	ee = *(*int32)(unsafe.Add(a, _consts[18]))
	w = ee
aT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if w == 0 {
		goto E
	}
	aK = *(*int32)(unsafe.Add(a, uint32(w)+16))
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(w)+24)))
	if ef == 8 {
		goto aU
	}
	if aK != 0 {
		aM = aK
		goto q
	}
	aL = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if aL != 0 {
		goto aV
	}
aW:
	ej = *(*int32)(unsafe.Add(a, uint32(w)+32))
	w = ej
	goto aT
c:
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(g)+9)))
	if ex != 0 {
		goto aX
	}
aY:
	ez = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	eA = Fn4574(m, ez, dJ, g)
	a = m.M
	b = m.StepsLeft
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
	goto aJ
aK:
	aC = *(*int32)(unsafe.Add(a, uint32(g)))
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(aC)+16)))
	aD = aC
	i = aC + 8
	bP = dK
	goto aL
aZ:
	et = *(*int32)(unsafe.Add(a, uint32(i)))
	eu = *(*int32)(unsafe.Add(a, uint32(et)+16))
	m.StepsLeft = b - 1
	ev = Fn3276(m, aE, eu)
	a = m.M
	b = m.StepsLeft
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
	if ev == 0 {
		goto o
	}
	goto c
aM:
	aE = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if T&524288 != 0 {
		goto aZ
	}
	bR = aE + 4
	dM = *(*int32)(unsafe.Add(a, uint32(aE)))
	v = bR
a0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(bR+dM<<3) <= uint32(v) {
		goto g
	}
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(v+6))))
	if dN&8 != 0 {
		goto a1
	}
	U = *(*int32)(unsafe.Add(a, uint32(v)))
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(U)+4)))
	if dT&32 != 0 {
		goto a2
	}
	m.StepsLeft = b - 1
	bV = Fn3251(m, U, 388)
	a = m.M
	b = m.StepsLeft
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	if bV == 0 {
		goto r
	}
	n = bV
F:
	dY = *(*int32)(unsafe.Add(a, uint32(i)))
	V = *(*int32)(unsafe.Add(a, uint32(dY)+16))
	if V == n {
		goto c
	}
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(n)+16)))
	if dZ&1 != 0 {
		goto a3
	}
	b0 = V
a4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	W = *(*int32)(unsafe.Add(a, uint32(b0)+8))
	b1 = base.B2i32(W == n)
	if W == n {
		X = b1
		goto s
	}
	if W != 0 {
		b0 = W
		goto a4
	}
	X = b1
s:
	b2 = X
a5:
	if b2 != 0 {
		goto c
	}
r:
	v = v + 8
	goto a0
a1:
	dO = *(*int32)(unsafe.Add(a, uint32(v)))
	dP = *(*int32)(unsafe.Add(a, uint32(i)))
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)+16))
	m.StepsLeft = b - 1
	dR = Fn3276(m, dO, dQ)
	a = m.M
	b = m.StepsLeft
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	if dR == 0 {
		goto r
	}
	goto c
a2:
	dU = *(*int32)(unsafe.Add(a, _consts[29]))
	bS = *(*int32)(unsafe.Add(a, uint32(U)))
	if uint32(int32(uint32(bS-1)>>2)) < uint32(dU) {
		goto a6
	}
a7:
	m.StepsLeft = b - 1
	bU = Fn3244(m, U, 0, 128)
	a = m.M
	b = m.StepsLeft
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	if bU != 0 {
		n = bU
		goto F
	}
	goto r
a6:
	dV = *(*int32)(unsafe.Add(a, _consts[30]))
	bT = *(*int32)(unsafe.Add(a, uint32(dV+bS)))
	if bT != 0 {
		n = bT
		goto F
	}
	goto a7
a3:
	bW = *(*int32)(unsafe.Add(a, uint32(V)+272))
	if bW == 0 {
		goto a8
	}
	bX = bW + 1
	aF = 0
a9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aG = bX - 1
	bY = 0
	bZ = base.B2i32(aG != bY)
	if aG == bY {
		X = bZ
		goto s
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(V)+288))
	d1 = *(*int32)(unsafe.Add(a, uint32(d0+aF)))
	if d1 != n {
		bX = aG
		aF = aF + 4
		goto a9
	}
	X = bZ
	goto s
a8:
	b2 = 0
	goto a5
aN:
	d3 = *(*int32)(unsafe.Add(a, _consts[29]))
	b3 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if uint32(int32(uint32(b3-1)>>2)) < uint32(d3) {
		goto ba
	}
bb:
	m.StepsLeft = b - 1
	b5 = Fn3244(m, Y, 0, 128)
	a = m.M
	b = m.StepsLeft
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	if b5 != 0 {
		o = b5
		goto D
	}
	goto g
ba:
	d4 = *(*int32)(unsafe.Add(a, _consts[30]))
	b4 = *(*int32)(unsafe.Add(a, uint32(d4+b3)))
	if b4 != 0 {
		o = b4
		goto D
	}
	goto bb
aO:
	b7 = *(*int32)(unsafe.Add(a, uint32(Z)+272))
	if b7 == 0 {
		goto bc
	}
	b8 = b7 + 1
	aH = 0
bd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aI = b8 - 1
	b9 = 0
	ca = base.B2i32(aI != b9)
	if aI == b9 {
		ab = ca
		goto p
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(Z)+288))
	ea = *(*int32)(unsafe.Add(a, uint32(d9+aH)))
	if ea != o {
		b8 = aI
		aH = aH + 4
		goto bd
	}
	ab = ca
	goto p
bc:
	cd = 0
	goto aQ
aR:
	B = 0
	m.StepsLeft = b - 1
	eb = Fn772(m, i, B, B, B, B, B)
	a = m.M
	b = m.StepsLeft
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	if eb != 0 {
		goto c
	}
	goto aS
h:
	if aD != 0 {
		goto be
	}
bf:
	aP = 0
	ep = *(*int32)(unsafe.Add(a, _consts[18]))
	cl = *(*int32)(unsafe.Add(a, uint32(ep)+32))
	if cl == aP {
		aQ = aP
		goto G
	}
	cm = *(*int32)(unsafe.Add(a, uint32(cl)+12))
	if cm == 0 {
		aQ = aP
		goto G
	}
	eq = *(*int32)(unsafe.Add(a, uint32(cm)+4))
	aQ = int32(uint32(eq) >> 31)
G:
	m.StepsLeft = b - 1
	er = Fn3264(m, aJ, i, aQ, 0)
	a = m.M
	b = m.StepsLeft
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	if er != 0 {
		goto c
	}
	goto o
H:
	if p == 0 {
		goto h
	}
	ek = *(*int32)(unsafe.Add(a, uint32(i)))
	ac = *(*int32)(unsafe.Add(a, uint32(ek)+16))
	if ac == p {
		goto c
	}
	el = int32(*(*uint8)(unsafe.Add(a, uint32(p)+16)))
	if el&1 != 0 {
		goto bg
	}
	ci = ac
bh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ad = *(*int32)(unsafe.Add(a, uint32(ci)+8))
	cj = base.B2i32(ad == p)
	if ad == p {
		ae = cj
		goto t
	}
	if ad != 0 {
		ci = ad
		goto bh
	}
	ae = cj
t:
	ck = ae
bi:
	if ck != 0 {
		goto c
	}
	goto h
E:
	p = 0
	goto H
bj:
	p = aM
	goto H
q:
	goto bj
aU:
	eg = *(*int32)(unsafe.Add(a, uint32(aK)+16))
	aM = eg
	goto q
aV:
	eh = int32(*(*uint8)(unsafe.Add(a, uint32(aL))))
	if eh != 1 {
		goto E
	}
	ei = *(*int32)(unsafe.Add(a, uint32(aL)+12))
	if ei != 0 {
		aM = 0
		goto q
	}
	goto aW
bg:
	ce = *(*int32)(unsafe.Add(a, uint32(ac)+272))
	if ce == 0 {
		goto bk
	}
	cf = ce + 1
	aN = 0
bl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aO = cf - 1
	cg = 0
	ch = base.B2i32(aO != cg)
	if aO == cg {
		ae = ch
		goto t
	}
	em = *(*int32)(unsafe.Add(a, uint32(ac)+288))
	en = *(*int32)(unsafe.Add(a, uint32(em+aN)))
	if en != p {
		cf = aO
		aN = aN + 4
		goto bl
	}
	ae = ch
	goto t
bk:
	ck = 0
	goto bi
be:
	eo = *(*int32)(unsafe.Add(a, uint32(aD)+24))
	if eo != 0 {
		goto o
	}
	goto bf
aX:
	cn = *(*int32)(unsafe.Add(a, uint32(g)))
	ey = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = ey + 1
	goto aY
L:
	co = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	eD = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(co))) = eD + 1
	eE = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(c))) = eE
	goto d
N:
	eN = *(*int32)(unsafe.Add(a, uint32(q+20)))
	eO = int32(*(*uint8)(unsafe.Add(a, uint32(q+9))))
	if eO != 0 {
		goto bm
	}
bn:
	eQ = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	eR = Fn4574(m, eQ, eN, q)
	a = m.M
	b = m.StepsLeft
	eS = m.ExcPending
	if eS != 0 {
		goto a
	}
	goto O
bm:
	cq = *(*int32)(unsafe.Add(a, uint32(q)))
	eP = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = eP + 1
	goto bn
}
func Fn4413(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var al, h, e, bt, c, K, bu, am, bv, an, L, ao, bw, o, bx, ap int32
	var by, d, aq, g, bz, bA, bB, ar, as, bC, s, N, bD, bE, t, O int32
	var bF, u, at, bG, bH, f, bI, bJ, au, bK, av, bL, bM, aw, bN, ax int32
	var bO, p, P, bP, v, ay, Q, az, bQ, w, aA, aB, bR, aC, aD, x int32
	var aE, R, bS, bT, bU, k, aF, bV, y, bW, bX, S, bY, bZ, T, z int32
	var b0, b1, b2, b3, b4, b5, b6, b7, b8, A, U, b9, ca, cb, cc, i int32
	var cd, aG, ce, aH, cf, aI, cg, aJ, aK, ch, ci, cj, aL, ck, cl, V int32
	var cm, aM, aN, cn, aO, co, aP, aQ, cp, q, aR, cq, B, cr, cs, W int32
	var ct, cu, X, Y, cv, cw, C, cx, cy, cz, cA, cB, aS, aT, cC, aU int32
	var Z, cD, cE, cF, cG, aV, D, cH, aa, r, E, cI, aW, aX, ab, ac int32
	var aY, aZ, cJ, cK, a0, F, a1, G, a2, ad, cL, ae, cM, cN, cO, cP int32
	var cQ, cR, af, cS, a3, cT, l, cU, a4, cV, cW, cX, cY, n, cZ, a5 int32
	var c0, c1, c2, a6, c3, c4, c5, c6, c7, c8, a7, ag, ah, c9, a8, da int32
	var H, ai, db, dc, dd, de, j, df, a9, dg, ba, dh, bb, di, bc, bd int32
	var dj, dk, be, dl, bf, dm, aj, bg, bh, dn, bi, ak, do, dp, dq, dr int32
	var bj, I, ds, dt, du, dv, dw, dx, dy, dz, bk, dA, dB, bl, dC, bm int32
	var bn, dD, dE, bo, dF, bp, dG, bq, br, dH, J int32
	var bs int64
	al = 0
	h = m.G0
	e = h + -64
	m.G0 = e
	bt = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	c = l0
	K = bt
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 0 <= K {
		goto D
	}
	bw = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = bw + 1
	o = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bx = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	ap = Fn4610(m, 13689916, bx)
	a = m.M
	b = m.StepsLeft
	if ap == 0 {
		goto E
	}
	by = *(*int32)(unsafe.Add(a, uint32(ap)))
	d = by
F:
	aq = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if K&1073741824 != 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aq & 2147483647
	f = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if f == 0 {
		goto n
	}
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if bI&64 != 0 {
		goto n
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = bJ + 1
n:
	au = *(*int32)(unsafe.Add(a, uint32(o)+24))
	if au == 0 {
		goto H
	}
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(o)+19)))
	if bK&2 == 0 {
		goto o
	}
	av = *(*int32)(unsafe.Add(a, uint32(o)+176))
	if av == 0 {
		goto o
	}
	bL = *(*int32)(unsafe.Add(a, _consts[30]))
	bM = *(*int32)(unsafe.Add(a, uint32(bL+av)))
	aw = bM
I:
	bN = *(*int32)(unsafe.Add(a, uint32(aw)))
	m.StepsLeft = b - 1
	ax = Fn5014(m, au<<4)
	a = m.M
	b = m.StepsLeft
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	p = 0
	P = al
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bP = *(*int32)(unsafe.Add(a, uint32(o)+24))
	if bP <= P {
		k = ax
		goto p
	}
	v = c + p
	ay = v + 32
	Q = *(*int32)(unsafe.Add(a, uint32(ay)))
	az = v + 36
	bQ = *(*int32)(unsafe.Add(a, uint32(az)))
	w = p + ax
	aA = v + 40
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(w+8))) = aB
	*(*int32)(unsafe.Add(a, uint32(w+4))) = bQ
	*(*int32)(unsafe.Add(a, uint32(w))) = Q
	if aB&65280 != 0 {
		goto K
	}
L:
	aC = v + 44
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(w+12))) = aD
	if aD&4 != 0 {
		goto M
	}
N:
	p = p + 16
	P = P + 1
	goto J
b:
	m.G0 = e - -64
	m.StepsLeft = b
	return J
D:
	bu = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	am = Fn4610(m, 13689916, bu)
	a = m.M
	b = m.StepsLeft
	if am == 0 {
		goto O
	}
	bv = *(*int32)(unsafe.Add(a, uint32(am)))
	an = bv
P:
	L = *(*int32)(unsafe.Add(a, uint32(an)))
	ao = *(*int32)(unsafe.Add(a, uint32(L)+12))
	if 1073741823 < uint32(ao) {
		c = L
		K = ao
		goto C
	}
	J = L
	goto b
O:
	an = 0
	goto P
E:
	d = 0
	goto F
Q:
	bo = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if bo == 26 {
		goto R
	}
	bq = c
	br = bo
S:
	if br&-1008 != 0 {
		goto q
	}
	m.StepsLeft = b - 1
	Fn4665(m, bq)
	a = m.M
	b = m.StepsLeft
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
q:
	J = bl
	goto b
r:
	bn = 0
	m.StepsLeft = b - 1
	Fn4505(m, bn, 8565430, bn)
	a = m.M
	b = m.StepsLeft
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4404(m, c)
	a = m.M
	b = m.StepsLeft
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	J = 0
	goto b
s:
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = 776
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = c
	aR = *(*int32)(unsafe.Add(a, uint32(d)))
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(aR)+6)))
	if cq&4 == 0 {
		X = aR
		goto t
	}
	m.StepsLeft = b - 1
	B = Fn4999(m)
	a = m.M
	b = m.StepsLeft
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	cs = *(*int32)(unsafe.Add(a, uint32(d)))
	base.MemoryCopy(m, B, cs, int32(156))
	W = *(*int32)(unsafe.Add(a, uint32(B)+8))
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(W)+4)))
	if ct&64 != 0 {
		X = B
		goto t
	}
	cu = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(W))) = cu + 1
	X = B
t:
	Y = 0
	cv = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cw = *(*int32)(unsafe.Add(a, uint32(d)+8))
	C = h + -16
	m.StepsLeft = b - 1
	Fn3240(m, X, cv, cw, C, 1, h+-32, Y, Y)
	a = m.M
	b = m.StepsLeft
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	cy = *(*int32)(unsafe.Add(a, _consts[20]))
	if cy == 0 {
		goto T
	}
U:
	dw = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = dw | -1073741824
	m.StepsLeft = b - 1
	Fn4414(m, c, q, g)
	a = m.M
	b = m.StepsLeft
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	bl = Y
V:
	dC = *(*int32)(unsafe.Add(a, uint32(c)))
	bm = dC - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = bm
	if bm != 0 {
		goto Q
	}
	goto r
G:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aq & 1073741823
	g = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if g == 0 {
		goto u
	}
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if bz&64 != 0 {
		goto u
	}
	bA = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = bA + 1
u:
	bB = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ar = *(*int32)(unsafe.Add(a, uint32(bB)+24))
	if ar == 0 {
		goto W
	}
	m.StepsLeft = b - 1
	as = Fn5014(m, ar<<4)
	a = m.M
	b = m.StepsLeft
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	s = 0
	N = al
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bD = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bE = *(*int32)(unsafe.Add(a, uint32(bD)+24))
	if bE <= N {
		q = as
		goto s
	}
	t = c + s
	O = *(*int32)(unsafe.Add(a, uint32(t+32)))
	bF = *(*int32)(unsafe.Add(a, uint32(t+36)))
	u = s + as
	at = *(*int32)(unsafe.Add(a, uint32(t+40)))
	*(*int32)(unsafe.Add(a, uint32(u+8))) = at
	*(*int32)(unsafe.Add(a, uint32(u+4))) = bF
	*(*int32)(unsafe.Add(a, uint32(u))) = O
	if at&65280 != 0 {
		goto Y
	}
Z:
	bH = *(*int32)(unsafe.Add(a, uint32(t+44)))
	*(*int32)(unsafe.Add(a, uint32(u+12))) = bH
	s = s + 16
	N = N + 1
	goto X
W:
	q = 0
	goto s
a:
	m.StepsLeft = b
	return 0
Y:
	bG = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(O))) = bG + 1
	goto Z
p:
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = 776
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = c
	aF = *(*int32)(unsafe.Add(a, uint32(d)))
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(aF)+6)))
	if bV&4 == 0 {
		T = aF
		goto v
	}
	m.StepsLeft = b - 1
	y = Fn4999(m)
	a = m.M
	b = m.StepsLeft
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	bX = *(*int32)(unsafe.Add(a, uint32(d)))
	base.MemoryCopy(m, y, bX, int32(156))
	S = *(*int32)(unsafe.Add(a, uint32(y)+8))
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(S)+4)))
	if bY&64 != 0 {
		T = y
		goto v
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(S))) = bZ + 1
	T = y
v:
	z = 0
	b0 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	b1 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	m.StepsLeft = b - 1
	Fn3240(m, T, b0, b1, h+-16, 1, h+-32, z, z)
	a = m.M
	b = m.StepsLeft
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	b3 = *(*int32)(unsafe.Add(a, _consts[20]))
	if b3 != 0 {
		goto aa
	}
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+56)))
	if b5 != 1 {
		goto ab
	}
	if k == 0 {
		goto w
	}
	A = k
	U = 0
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ca = *(*int32)(unsafe.Add(a, uint32(b9)+24))
	if ca <= U {
		goto ad
	}
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(A+9))))
	if cc == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(A)))
	cd = *(*int32)(unsafe.Add(a, uint32(i)))
	aG = cd - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = aG
	if aG == 0 {
		goto ae
	}
	aH = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if aH == 26 {
		goto af
	}
	aJ = i
	aK = aH
ag:
	if aK&-1008 != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4665(m, aJ)
	a = m.M
	b = m.StepsLeft
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
c:
	A = A + 16
	U = U + 1
	goto ac
H:
	k = 0
	goto p
o:
	aw = o + 32
	goto I
K:
	bR = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = bR + 1
	goto L
M:
	x = p + bN
	aE = *(*int32)(unsafe.Add(a, uint32(x+8)))
	R = *(*int32)(unsafe.Add(a, uint32(x)))
	bS = *(*int32)(unsafe.Add(a, uint32(x+4)))
	*(*int32)(unsafe.Add(a, uint32(az))) = bS
	*(*int32)(unsafe.Add(a, uint32(ay))) = R
	*(*int32)(unsafe.Add(a, uint32(aA))) = aE
	if aE&65280 != 0 {
		goto ah
	}
ai:
	bU = *(*int32)(unsafe.Add(a, uint32(x+12)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = bU
	goto N
ah:
	bT = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(R))) = bT + 1
	goto ai
f:
	cm = *(*int32)(unsafe.Add(a, uint32(c)))
	aM = cm - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aM
	if aM == 0 {
		goto r
	}
	aN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if aN == 26 {
		goto aj
	}
	aP = c
	aQ = aN
ak:
	if aQ&-1008 != 0 {
		goto x
	}
	m.StepsLeft = b - 1
	Fn4665(m, aP)
	a = m.M
	b = m.StepsLeft
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
x:
	J = V
	goto b
aa:
	m.StepsLeft = b - 1
	Fn4414(m, c, k, f)
	a = m.M
	b = m.StepsLeft
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	V = z
	goto f
ab:
	m.StepsLeft = b - 1
	Fn4414(m, c, k, f)
	a = m.M
	b = m.StepsLeft
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4682(m, h+-16)
	a = m.M
	b = m.StepsLeft
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4507(m, 8642612, 0)
	a = m.M
	b = m.StepsLeft
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	V = z
	goto f
w:
	if f == 0 {
		goto g
	}
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if ci&64 != 0 {
		goto g
	}
	cj = *(*int32)(unsafe.Add(a, uint32(f)))
	aL = cj - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = aL
	if aL != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn4600(m, f)
	a = m.M
	b = m.StepsLeft
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
g:
	m.StepsLeft = b - 1
	Fn4409(m, c)
	a = m.M
	b = m.StepsLeft
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	V = c
	goto f
ad:
	m.StepsLeft = b - 1
	Fn4966(m, k)
	a = m.M
	b = m.StepsLeft
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	goto w
ae:
	m.StepsLeft = b - 1
	Fn4681(m, i)
	a = m.M
	b = m.StepsLeft
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	goto c
af:
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(i)+17)))
	if cf&2 == 0 {
		goto c
	}
	aI = *(*int32)(unsafe.Add(a, uint32(i)+8))
	cg = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	aJ = aI
	aK = cg
	goto ag
aj:
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(c)+17)))
	if cn&2 == 0 {
		goto x
	}
	aO = *(*int32)(unsafe.Add(a, uint32(c)+8))
	co = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	aP = aO
	aQ = co
	goto ak
y:
	if g == 0 {
		goto h
	}
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if dy&64 != 0 {
		goto h
	}
	dz = *(*int32)(unsafe.Add(a, uint32(g)))
	bk = dz - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = bk
	if bk != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn4600(m, g)
	a = m.M
	b = m.StepsLeft
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
h:
	dB = *(*int32)(unsafe.Add(a, uint32(e)+48))
	bl = dB
	goto V
T:
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(e)+56)))
	if cz != 8 {
		goto al
	}
	aa = *(*int32)(unsafe.Add(a, uint32(e)+48))
	r = *(*int32)(unsafe.Add(a, uint32(aa)+16))
	E = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if r != E {
		goto am
	}
	af = aa
an:
	if c != af {
		goto ao
	}
ap:
	a3 = 0
	m.StepsLeft = b - 1
	Fn4505(m, a3, 8454876, a3)
	a = m.M
	b = m.StepsLeft
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
z:
	m.StepsLeft = b - 1
	Fn4682(m, h+-16)
	a = m.M
	b = m.StepsLeft
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	goto U
al:
	cA = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cB = *(*int32)(unsafe.Add(a, uint32(cA)+4))
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(C)+8)))
	if aS == 10 {
		goto aq
	}
	aU = C
	Z = aS
ar:
	switch Z {
	case 0:
		aV = 8599186
		goto A
	default:
	case 2:
		goto as
	case 3:
		goto at
	case 8:
		goto au
	}
	m.StepsLeft = b - 1
	cG = Fn668(m, Z)
	a = m.M
	b = m.StepsLeft
	D = cG
i:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = D
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = cB
	m.StepsLeft = b - 1
	Fn4507(m, 8738137, h+-48)
	a = m.M
	b = m.StepsLeft
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	goto z
aq:
	aT = *(*int32)(unsafe.Add(a, uint32(C)))
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(aT)+16)))
	aU = aT + 8
	Z = cC
	goto ar
A:
	D = aV
	goto i
at:
	aV = 8641412
	goto A
as:
	D = 8654103
	goto i
au:
	cD = *(*int32)(unsafe.Add(a, uint32(aU)))
	cE = *(*int32)(unsafe.Add(a, uint32(cD)+16))
	cF = *(*int32)(unsafe.Add(a, uint32(cE)+4))
	D = cF + 16
	goto i
d:
	aj = h + -16
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+8)))
	if bg == 10 {
		goto av
	}
	bi = aj
	ak = bg
aw:
	switch ak {
	case 0:
		bj = 8599186
		goto B
	default:
	case 2:
		goto ax
	case 3:
		goto ay
	case 8:
		goto az
	}
	m.StepsLeft = b - 1
	dr = Fn668(m, ak)
	a = m.M
	b = m.StepsLeft
	I = dr
j:
	ds = *(*int32)(unsafe.Add(a, uint32(c)+16))
	dt = *(*int32)(unsafe.Add(a, uint32(ds)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = dt
	*(*int32)(unsafe.Add(a, uint32(e))) = I
	m.StepsLeft = b - 1
	Fn4507(m, 8900083, e)
	a = m.M
	b = m.StepsLeft
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	goto z
am:
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(r)+16)))
	if cI&1 != 0 {
		goto aA
	}
	a0 = E
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	F = *(*int32)(unsafe.Add(a, uint32(a0)+8))
	a1 = base.B2i32(F == r)
	if F == r {
		G = a1
		goto k
	}
	if F != 0 {
		a0 = F
		goto aB
	}
	G = a1
k:
	a2 = G
aC:
	if a2 == 0 {
		goto d
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cL = *(*int32)(unsafe.Add(a, uint32(ad)+112))
	ae = *(*int32)(unsafe.Add(a, uint32(aa)+16))
	cM = *(*int32)(unsafe.Add(a, uint32(ae)+112))
	if cL != cM {
		goto d
	}
	cN = *(*int32)(unsafe.Add(a, uint32(ad)+192))
	cO = *(*int32)(unsafe.Add(a, uint32(ae)+192))
	if cN != cO {
		goto d
	}
	cP = *(*int32)(unsafe.Add(a, uint32(ad)+196))
	cQ = *(*int32)(unsafe.Add(a, uint32(ae)+196))
	if cP != cQ {
		goto d
	}
	cR = *(*int32)(unsafe.Add(a, uint32(e)+48))
	af = cR
	goto an
aA:
	aW = *(*int32)(unsafe.Add(a, uint32(E)+272))
	if aW == 0 {
		goto aD
	}
	aX = aW + 1
	ab = 0
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ac = aX - 1
	aY = 0
	aZ = base.B2i32(ac != aY)
	if ac == aY {
		G = aZ
		goto k
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(E)+288))
	cK = *(*int32)(unsafe.Add(a, uint32(cJ+ab)))
	if cK != r {
		aX = ac
		ab = ab + 4
		goto aE
	}
	G = aZ
	goto k
aD:
	a2 = 0
	goto aC
aF:
	l = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if l == 0 {
		goto l
	}
	cU = *(*int32)(unsafe.Add(a, uint32(l)))
	a4 = cU - 1
	*(*int32)(unsafe.Add(a, uint32(l))) = a4
	if a4 == 0 {
		goto aG
	}
	cW = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if cW&-1008 != 0 {
		goto l
	}
	m.StepsLeft = b - 1
	Fn4665(m, l)
	a = m.M
	b = m.StepsLeft
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
l:
	m.StepsLeft = b - 1
	Fn709(m, d)
	a = m.M
	b = m.StepsLeft
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if n == 0 {
		goto m
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(n)))
	a5 = cZ - 1
	*(*int32)(unsafe.Add(a, uint32(n))) = a5
	if a5 == 0 {
		goto aH
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if c1&-1008 != 0 {
		goto m
	}
	m.StepsLeft = b - 1
	Fn4665(m, n)
	a = m.M
	b = m.StepsLeft
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
m:
	a6 = 0
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = a6
	bs = 0
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = bs
	*(*int64)(unsafe.Add(a, uint32(d))) = bs
	m.StepsLeft = b - 1
	Fn4682(m, d+24)
	a = m.M
	b = m.StepsLeft
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(e)+48))
	*(*int32)(unsafe.Add(a, uint32(d))) = c4
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+40)))
	c6 = c5 | 4
	*(*uint8)(unsafe.Add(a, uint32(d)+40)) = uint8(c6)
	c7 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c7 | 1073741824
	m.StepsLeft = b - 1
	Fn4392(m, c)
	a = m.M
	b = m.StepsLeft
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	a7 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = a7
	ag = a7
	ah = a6
aI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(e)+48))
	a8 = *(*int32)(unsafe.Add(a, uint32(c9)+16))
	da = *(*int32)(unsafe.Add(a, uint32(a8)+24))
	if da <= ag {
		goto aJ
	}
	dk = *(*int32)(unsafe.Add(a, uint32(a8)+184))
	be = *(*int32)(unsafe.Add(a, uint32(dk+ah)))
	if be != 0 {
		goto aK
	}
aL:
	ag = ag + 1
	ah = ah + 4
	goto aI
ao:
	cS = *(*int32)(unsafe.Add(a, uint32(af)+12))
	if uint32(cS) < 1073741824 {
		goto aF
	}
	goto ap
aG:
	m.StepsLeft = b - 1
	Fn4404(m, l)
	a = m.M
	b = m.StepsLeft
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	goto l
aH:
	m.StepsLeft = b - 1
	Fn4404(m, n)
	a = m.M
	b = m.StepsLeft
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	goto m
aJ:
	if q == 0 {
		goto y
	}
	H = q
	ai = 0
aM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	db = *(*int32)(unsafe.Add(a, uint32(c)+16))
	dc = *(*int32)(unsafe.Add(a, uint32(db)+24))
	if dc <= ai {
		goto aN
	}
	de = int32(*(*uint8)(unsafe.Add(a, uint32(H+9))))
	if de == 0 {
		goto e
	}
	j = *(*int32)(unsafe.Add(a, uint32(H)))
	df = *(*int32)(unsafe.Add(a, uint32(j)))
	a9 = df - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = a9
	if a9 == 0 {
		goto aO
	}
	ba = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if ba == 26 {
		goto aP
	}
	bc = j
	bd = ba
aQ:
	if bd&-1008 != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn4665(m, bc)
	a = m.M
	b = m.StepsLeft
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
e:
	H = H + 16
	ai = ai + 1
	goto aM
aN:
	m.StepsLeft = b - 1
	Fn4966(m, q)
	a = m.M
	b = m.StepsLeft
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	goto y
aO:
	m.StepsLeft = b - 1
	Fn4681(m, j)
	a = m.M
	b = m.StepsLeft
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	goto e
aP:
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(j)+17)))
	if dh&2 == 0 {
		goto e
	}
	bb = *(*int32)(unsafe.Add(a, uint32(j)+8))
	di = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	bc = bb
	bd = di
	goto aQ
aK:
	dl = *(*int32)(unsafe.Add(a, uint32(be)))
	bf = c + 32 + (dl-32)&-16
	m.StepsLeft = b - 1
	Fn4393(m, c, bf)
	a = m.M
	b = m.StepsLeft
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(bf)+8)) = 21474836480
	goto aL
av:
	bh = *(*int32)(unsafe.Add(a, uint32(aj)))
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(bh)+16)))
	bi = bh + 8
	ak = dn
	goto aw
B:
	I = bj
	goto j
ay:
	bj = 8641412
	goto B
ax:
	I = 8654103
	goto j
az:
	do = *(*int32)(unsafe.Add(a, uint32(bi)))
	dp = *(*int32)(unsafe.Add(a, uint32(do)+16))
	dq = *(*int32)(unsafe.Add(a, uint32(dp)+4))
	I = dq + 16
	goto j
R:
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(c)+17)))
	if dF&2 == 0 {
		goto q
	}
	bp = *(*int32)(unsafe.Add(a, uint32(c)+8))
	dG = *(*int32)(unsafe.Add(a, uint32(bp)+4))
	bq = bp
	br = dG
	goto S
}
func Fn4953(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, b0, d, c, t, k, j, u, w, l, b1, n, z, A, b2, b3 int32
	var b4, b5, Z, aJ, b6, aK, b7, o, b8, H, aL, b9, I, aa, ca, ab int32
	var ac, cb, ad, ae, af, aM, aN, aO, ag, aP, ah, aQ, cc, J, cd, ai int32
	var aj, ce, cf, cg, ch, ci, cj, ck, cl, cm, x, ak, al, aR, cn, co int32
	var v, p, q, r, cp, aS, aT, e, h, f, aU, aV, aW, am, K, cq int32
	var an, cr, cs, aX, ct, cu, B, y, cv, ao, cw, cx, aY, cy, cz, C int32
	var ap, cA, aZ, a0, cB, cC, a1, cD, aq, cE, cF, cG, ar, L, D, as int32
	var N, O, P, E, cH, cI, cJ, cK, cL, cM, cN, a2, a3, cO, a4, a5 int32
	var a6, a7, cP, a8, cQ, cR, a9, Q, cS, cT, cU, ba, bb, cV, bc, cW int32
	var cX, bd, R, S, cY, cZ, be, bf, c0, c1, c2, bg, bh, c3, bi, bj int32
	var at, c4, bk, au, T, av, c5, U, bl, c6, c7, bm, bn, bo, aw, bp int32
	var c8, bq, br, bs, bt, c9, bu, da, db, bv, dc, dd, bw, de, df, dg int32
	var bx, dh, di, by, dj, V, dk, ax, dl, dm, ay, dn, az, bz, do, bA int32
	var dp, F, bB, bC, dq, dr, bD, ds, dt, du, G, dv, dw, dx, dy, dz int32
	var dA, dB, bE, bF, dC, bG, dD, dE, dF, aA, dG, W, X, dH, dI, bH int32
	var bI, dJ, dK, dL, bJ, bK, dM, bL, bM, bN, dN, bO, dO, dP, bP, bQ int32
	var bR, dQ, bS, dR, dS, dT, g, i, Y, dU, dV, dW, dX, dY, dZ, bT int32
	var bU, bV, aB, aC, aD, aE, aF, aG, aH, aI, bW, bX, bY, bZ int32
	_, _, _, _, _, _ = cF, cS, dc, de, dq, dD
	s = 0
	b0 = m.G0
	d = b0 - 32
	m.G0 = d
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(s)
	c = l1
	t = s
	k = s
	j = s
	u = s
	w = s
	l = s
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(w) < uint32(b1) {
		goto A
	}
	if l3 == 0 {
		goto B
	}
	*(*uint8)(unsafe.Add(a, uint32(l4))) = uint8(t)
q:
	m.G0 = d + 32
	m.StepsLeft = b
	return j
r:
	t = bW
	k = bX
	j = bY
	u = 0
	w = z
	l = bZ
	goto i
j:
	*(*int32)(unsafe.Add(a, uint32(aC)+12)) = aD
	c = aB
	t = aE
	k = aF
	j = aG
	u = aH
	w = z
	l = aI
	goto i
b:
	m.StepsLeft = b - 1
	Y = Fn4812(m, 0, i, d, 0)
	a = m.M
	b = m.StepsLeft
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	if g != 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = h
	bV = h<<4 + 32
D:
	aB = c
	aC = Y
	aD = bV
	aE = 0
	aF = aU
	aG = aV
	aH = u
	aI = aW
	goto j
k:
	g = f
	i = 65
	goto b
c:
	g = f
	i = 117
	goto b
s:
	g = f
	i = 106
	goto b
l:
	g = f
	i = 66
	goto b
E:
	m.StepsLeft = b - 1
	Fn4501(m, 64, 8629180, 0)
	a = m.M
	b = m.StepsLeft
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	g = f
	i = 116
	goto b
F:
	bj = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	if base.B2i32(uint32(bj-512) < 4)|base.B2i32(bj == 256) != 0 {
		goto n
	}
	switch aT - 518 {
	case 0:
		goto G
	case 1:
		goto n
	default:
	}
o:
	m.StepsLeft = b - 1
	Fn4850(m, d, e)
	a = m.M
	b = m.StepsLeft
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	aA = base.B2i32(c != 0) & base.B2i32(h != -1)
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	switch dG - 4 {
	case 0:
		goto H
	default:
	case 4:
		goto I
	}
	if aA == 0 {
		goto m
	}
	bQ = h - 1
	bR = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(bR) <= uint32(bQ) {
		goto J
	}
	bS = bQ
K:
	dR = *(*int32)(unsafe.Add(a, uint32(c)+28))
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(dR+bS*20)+11)))
	if dS&2 == 0 {
		goto k
	}
	goto m
e:
	m.StepsLeft = b - 1
	cS = Fn4865(m, d, e, Q, 0)
	a = m.M
	b = m.StepsLeft
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if cU&3 != 0 {
		goto L
	}
	if base.B2i32(c == 0)|base.B2i32(h == -1) != 0 {
		g = f
		i = 50
		goto b
	}
	R = h - 1
	S = *(*int32)(unsafe.Add(a, uint32(c)+20))
	cY = base.B2i32(uint32(R) < uint32(S))
	if cY == 0 {
		goto M
	}
	be = R
N:
	bf = *(*int32)(unsafe.Add(a, uint32(c)+28))
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(bf+be*20)+11)))
	if c0&2 != 0 {
		goto s
	}
	if uint32(R) < uint32(S) {
		goto O
	}
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	if c1&64 == 0 {
		goto c
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bg = c2
	bh = S
P:
	c3 = *(*int32)(unsafe.Add(a, uint32(bh*20+bg)+8))
	if c3&67108864 != 0 {
		goto Q
	}
	bi = 117
R:
	g = f
	i = bi
	goto b
S:
	a6 = h - 1
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(a7) <= uint32(a6) {
		goto T
	}
	a8 = a6
U:
	cQ = *(*int32)(unsafe.Add(a, uint32(c)+28))
	cR = *(*int32)(unsafe.Add(a, uint32(cQ+a8*20)+8))
	if cR&100663296 != 0 {
		goto V
	}
	a9 = 0
W:
	Q = a9
	goto e
p:
	m.StepsLeft = b - 1
	E = Fn4813(m)
	a = m.M
	b = m.StepsLeft
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	cI = 213
	*(*uint8)(unsafe.Add(a, uint32(E)+24)) = uint8(cI)
	if as == 0 {
		goto X
	}
	cO = int32(*(*uint16)(unsafe.Add(a, uint32(ar))))
	if cO == 1 {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = L
	a4 = L<<4 + 32
Z:
	a5 = 0
	aB = c
	aC = E
	aD = a4
	aE = a5
	aF = N
	aG = O
	aH = a5
	aI = P
	goto j
aa:
	if u != 0 {
		goto E
	}
	ap = 1
	cA = int32(*(*uint16)(unsafe.Add(a, uint32(H)+2)))
	if cA == ap {
		goto ab
	}
	aZ = H + 2
	a0 = 1
	if p == 0 {
		goto ac
	}
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(l5)+8)))
	if cB != 0 {
		goto ad
	}
	m.StepsLeft = b - 1
	a1 = Fn4540(m)
	a = m.M
	b = m.StepsLeft
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l5)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l5))) = a1
	aq = a1
ae:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 4
	cE = *(*int32)(unsafe.Add(a, uint32(aq)+24))
	*(*int32)(unsafe.Add(a, uint32(d))) = cE
	m.StepsLeft = b - 1
	cF = Fn4571(m, aq, p, d)
	a = m.M
	b = m.StepsLeft
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	ar = aZ
	L = v
	D = p
	as = 0
	N = a0
	O = q
	P = r
	goto p
t:
	am = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	if base.B2i32(uint32(am-768) < 3)|base.B2i32(am == 516)|base.B2i32(am == 550) == 0 {
		goto af
	}
ag:
	y = 0
	cv = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	if cv != 256 {
		C = y
		goto f
	}
	ao = *(*int32)(unsafe.Add(a, uint32(e)+8))
	cw = int32(*(*uint16)(unsafe.Add(a, uint32(ao))))
	if cw != 64 {
		C = y
		goto f
	}
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+16)))
	if cx != 6 {
		C = y
		goto f
	}
	aY = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	cy = *(*int32)(unsafe.Add(a, uint32(aY)+12))
	if cy != 7 {
		C = y
		goto f
	}
	m.StepsLeft = b - 1
	cz = Fn18572(m, aY+16, 8797371, 7)
	a = m.M
	b = m.StepsLeft
	C = base.B2i32(cz == 0)
f:
	if C != 0 {
		Q = y
		goto e
	}
	if c != 0 {
		goto S
	}
	Q = 4
	goto e
d:
	if t != 0 {
		goto ah
	}
	aS = int32(*(*uint16)(unsafe.Add(a, uint32(H))))
	if aS == 4 {
		goto aa
	}
	aT = aS
	e = H
	h = v
	f = p
	aU = 1
	aV = q
	aW = r
	goto t
u:
	if l|base.B2i32(x != j+1) == 0 {
		goto ai
	}
	al = 1
	if x != -1 {
		v = x
		p = o
		q = j
		r = al
		goto d
	}
	aR = -1
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	if cn&64 == 0 {
		v = aR
		p = o
		q = j
		r = al
		goto d
	}
	co = 1
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(co)
	v = aR
	p = o
	q = j
	r = al
	goto d
v:
	x = I
	goto u
aj:
	m.StepsLeft = b - 1
	Fn4501(m, 64, 8702461, 0)
	a = m.M
	b = m.StepsLeft
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	m.StepsLeft = b - 1
	Fn4501(m, 64, 8438895, 0)
	a = m.M
	b = m.StepsLeft
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
al:
	m.StepsLeft = b - 1
	Fn4501(m, 64, 8628997, 0)
	a = m.M
	b = m.StepsLeft
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
am:
	m.StepsLeft = b - 1
	Fn4501(m, 64, 8629180, 0)
	a = m.M
	b = m.StepsLeft
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
an:
	m.StepsLeft = b - 1
	Fn4501(m, 64, 8465315, 0)
	a = m.M
	b = m.StepsLeft
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	n = *(*int32)(unsafe.Add(a, uint32(l0+12+w<<2)))
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = 0
	z = w + 1
	A = int32(*(*uint16)(unsafe.Add(a, uint32(n))))
	if A != 549 {
		goto ao
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	m.StepsLeft = b - 1
	o = Fn4787(m, b7+8)
	a = m.M
	b = m.StepsLeft
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = o
	H = *(*int32)(unsafe.Add(a, uint32(n)+12))
	aL = 0
	if u|base.B2i32(c == aL) == aL {
		goto ap
	}
	aQ = 1
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(aQ)
	v = -1
	p = o
	q = j
	r = aQ
	goto d
aq:
	if u != 0 {
		goto al
	}
	if A == 4 {
		goto ar
	}
	J = 0
as:
	if base.B2i32(J == 0)&(k&1) != 0 {
		goto ak
	}
	if t != 0 {
		goto at
	}
	ai = j + (J ^ 1)
	if A != 4 {
		goto au
	}
	aj = 1
	ce = int32(*(*uint16)(unsafe.Add(a, uint32(n)+2)))
	if ce == aj {
		bW = aj
		bX = k
		bY = ai
		bZ = l
		goto r
	}
	ar = n + 2
	L = z
	D = 0
	as = aj
	N = k
	O = ai
	P = l
	goto p
ao:
	if A != 258 {
		goto aq
	}
	if k&1 != 0 {
		goto an
	}
	if l3 != 0 {
		goto am
	}
	if c != 0 {
		goto av
	}
aw:
	b3 = 1
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(b3)
ax:
	b4 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	m.StepsLeft = b - 1
	Fn4850(m, d, b4)
	a = m.M
	b = m.StepsLeft
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	Z = 0
	m.StepsLeft = b - 1
	aJ = Fn4812(m, Z, 165, d, Z)
	a = m.M
	b = m.StepsLeft
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aJ)+8)) = j
	aK = 1
	aB = 0
	aC = aJ
	aD = j<<4 + 32
	aE = t
	aF = Z
	aG = j
	aH = aK
	aI = aK
	goto j
av:
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	if b2&64 == 0 {
		goto ax
	}
	goto aw
a:
	m.StepsLeft = b
	return 0
ap:
	b9 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	I = 1
	aa = 0
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(b9) <= uint32(I-1) {
		x = -1
		goto u
	}
	ca = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ab = *(*int32)(unsafe.Add(a, uint32(ca+aa)))
	if ab == o {
		goto v
	}
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	cb = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if ac == cb {
		goto az
	}
aA:
	I = I + 1
	aa = aa + 20
	goto ay
az:
	ad = 0
	if ac == ad {
		ah = ad
		goto w
	}
	ae = ab + 16
	af = o + 16
	aM = ac
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	if aN == aO {
		goto aC
	}
	ah = aN - aO
w:
	if ah == 0 {
		goto v
	}
	goto aA
aC:
	ag = 1
	aP = aM - ag
	if aP != 0 {
		ae = ae + ag
		af = af + ag
		aM = aP
		goto aB
	}
	ah = ad
	goto w
ar:
	cc = int32(*(*uint16)(unsafe.Add(a, uint32(n)+2)))
	J = base.B2i32(cc == 1)
	goto as
at:
	if J != 0 {
		goto aj
	}
	m.StepsLeft = b - 1
	Fn4501(m, 64, 8427268, 0)
	a = m.M
	b = m.StepsLeft
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
au:
	aT = A
	e = n
	h = z
	f = 0
	aU = k
	aV = ai
	aW = l
	goto t
B:
	if l == 0 {
		goto q
	}
	m.StepsLeft = b - 1
	cf = Fn4813(m)
	a = m.M
	b = m.StepsLeft
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	ch = 199
	*(*uint8)(unsafe.Add(a, uint32(cf)+24)) = uint8(ch)
	goto q
ai:
	ak = 0
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = ak
	v = x
	p = ak
	q = x
	r = ak
	goto d
ah:
	m.StepsLeft = b - 1
	Fn4501(m, 64, 8427268, 0)
	a = m.M
	b = m.StepsLeft
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
af:
	K = 0
	cq = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	if cq != 256 {
		B = K
		goto g
	}
	an = *(*int32)(unsafe.Add(a, uint32(e)+8))
	cr = int32(*(*uint16)(unsafe.Add(a, uint32(an))))
	if cr != 64 {
		B = K
		goto g
	}
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(an)+16)))
	if cs != 6 {
		B = K
		goto g
	}
	aX = *(*int32)(unsafe.Add(a, uint32(an)+8))
	ct = *(*int32)(unsafe.Add(a, uint32(aX)+12))
	if ct != 7 {
		B = K
		goto g
	}
	m.StepsLeft = b - 1
	cu = Fn18572(m, aX+16, 8797371, 7)
	a = m.M
	b = m.StepsLeft
	B = base.B2i32(cu == 0)
g:
	if B == 0 {
		goto F
	}
	goto ag
ab:
	t = ap
	k = 1
	j = q
	u = 0
	w = z
	l = r
	goto i
ac:
	ar = aZ
	L = v
	D = 0
	as = ap
	N = a0
	O = q
	P = r
	goto p
ad:
	cC = *(*int32)(unsafe.Add(a, uint32(l5)))
	aq = cC
	goto ae
X:
	cJ = 1
	*(*uint8)(unsafe.Add(a, uint32(E)+26)) = uint8(cJ)
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(D)+4)))
	if cK&64 == 0 {
		goto aD
	}
aE:
	m.StepsLeft = b - 1
	cM = Fn4847(m, d+28)
	a = m.M
	b = m.StepsLeft
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = cM
	a2 = *(*int32)(unsafe.Add(a, _consts[31]))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+56))
	*(*int32)(unsafe.Add(a, uint32(a2)+56)) = a3 + 8
	a4 = a3
	goto Z
aD:
	cL = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(D))) = cL + 1
	goto aE
Y:
	bW = 0
	bX = N
	bY = O
	bZ = P
	goto r
T:
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	if cP&64 == 0 {
		Q = y
		goto e
	}
	a8 = a7
	goto U
V:
	a9 = 4
	goto W
L:
	if c == 0 {
		goto m
	}
	ba = h - 1
	bb = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(bb) <= uint32(ba) {
		goto aF
	}
	bc = ba
aG:
	cW = *(*int32)(unsafe.Add(a, uint32(c)+28))
	cX = *(*int32)(unsafe.Add(a, uint32(cW+bc*20)+8))
	if cX&33554432 != 0 {
		goto aH
	}
	bd = 65
aI:
	g = f
	i = bd
	goto b
aF:
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	if cV&64 == 0 {
		goto k
	}
	bc = bb
	goto aG
aH:
	bd = 116
	goto aI
M:
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	if cZ&64 == 0 {
		goto c
	}
	be = S
	goto N
O:
	bg = bf
	bh = R
	goto P
Q:
	bi = 65
	goto R
n:
	aw = e
aJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bp = int32(*(*uint16)(unsafe.Add(a, uint32(aw))))
	switch bp - 512 {
	case 0, 1, 3:
		goto x
	case 2:
		goto y
	default:
	}
	switch bp - 768 {
	case 0, 2:
		goto x
	case 1:
		goto y
	default:
	}
	bq = 0
aK:
	if bq != 0 {
		goto o
	}
	br = 0
	if base.B2i32(c == br)|base.B2i32(h == -1) == br {
		goto aL
	}
	dh = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	if dh == 256 {
		goto aM
	}
aN:
	m.StepsLeft = b - 1
	G = Fn4813(m)
	a = m.M
	b = m.StepsLeft
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	dw = 100
	*(*uint8)(unsafe.Add(a, uint32(G)+24)) = uint8(dw)
	if f != 0 {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = h
	bG = 0
aP:
	m.StepsLeft = b - 1
	dD = Fn4865(m, d, e, 4, 1)
	a = m.M
	b = m.StepsLeft
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	g = bG
	i = 185
	goto b
G:
	at = *(*int32)(unsafe.Add(a, uint32(e)+8))
	c4 = int32(*(*uint16)(unsafe.Add(a, uint32(at))))
	if c4 != 129 {
		goto o
	}
	bk = 0
	au = at + 12
	T = bk
	av = bk
aQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(at)+8))
	if uint32(av) < uint32(c5) {
		goto aR
	}
	if T == 0 {
		goto o
	}
	goto n
aR:
	U = *(*int32)(unsafe.Add(a, uint32(au)))
	if U != 0 {
		goto aS
	}
	bo = T
aT:
	au = au + 4
	T = bo
	av = av + 1
	goto aQ
aS:
	bl = *(*int32)(unsafe.Add(a, uint32(U)+8))
	c6 = int32(*(*uint16)(unsafe.Add(a, uint32(bl))))
	if c6 != 129 {
		goto aU
	}
	m.StepsLeft = b - 1
	bm = Fn4881(m, bl)
	a = m.M
	b = m.StepsLeft
	*(*uint16)(unsafe.Add(a, uint32(U)+2)) = uint16(bm)
	bn = bm
aV:
	bo = base.B2i32((bn|T)&65535 != 0)
	goto aT
aU:
	c7 = int32(*(*uint16)(unsafe.Add(a, uint32(U)+2)))
	bn = c7
	goto aV
aW:
	bq = 1
	goto aK
y:
	goto aW
x:
	c8 = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	aw = c8
	goto aJ
aL:
	bs = h - 1
	bt = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(bt) <= uint32(bs) {
		goto aX
	}
	bu = bs
aY:
	da = *(*int32)(unsafe.Add(a, uint32(c)+28))
	db = int32(*(*uint8)(unsafe.Add(a, uint32(da+bu*20)+11)))
	if db&6 == 0 {
		goto z
	}
	bv = 1
	m.StepsLeft = b - 1
	dc = Fn4865(m, d, e, bv, bv)
	a = m.M
	b = m.StepsLeft
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	g = f
	i = 67
	goto b
z:
	bw = 0
	m.StepsLeft = b - 1
	de = Fn4865(m, d, e, bw, bw)
	a = m.M
	b = m.StepsLeft
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if dg == 2 {
		goto aZ
	}
	bx = 117
a0:
	g = f
	i = bx
	goto b
aX:
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	if c9&64 == 0 {
		goto z
	}
	bu = bt
	goto aY
aZ:
	bx = 65
	goto a0
aM:
	di = int32(*(*uint16)(unsafe.Add(a, uint32(l0))))
	if di&65534 == 64 {
		goto a1
	}
	by = 4
a2:
	dj = *(*int32)(unsafe.Add(a, uint32(l0+by)))
	*(*int32)(unsafe.Add(a, _consts[32])) = dj
	V = 0
	dk = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	if dk != 256 {
		F = V
		goto h
	}
	ax = *(*int32)(unsafe.Add(a, uint32(e)+8))
	dl = int32(*(*uint16)(unsafe.Add(a, uint32(ax))))
	if dl != 64 {
		F = V
		goto h
	}
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(ax)+16)))
	if dm != 6 {
		F = V
		goto h
	}
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	dn = *(*int32)(unsafe.Add(a, _consts[33]))
	az = *(*int32)(unsafe.Add(a, uint32(dn)+88))
	if ay == az {
		goto a3
	}
	bz = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	do = *(*int32)(unsafe.Add(a, uint32(az)+12))
	if bz != do {
		F = V
		goto h
	}
	bA = 16
	m.StepsLeft = b - 1
	dp = Fn18572(m, ay+bA, az+bA, bz)
	a = m.M
	b = m.StepsLeft
	F = base.B2i32(dp == 0)
h:
	bB = F
a4:
	if bB != 0 {
		goto a5
	}
	m.StepsLeft = b - 1
	dt = Fn4852(m, d, e, 0)
	a = m.M
	b = m.StepsLeft
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	if dt == 0 {
		goto l
	}
	goto aN
a1:
	by = 20
	goto a2
a3:
	bB = 1
	goto a4
a5:
	bC = 0
	m.StepsLeft = b - 1
	dq = Fn4812(m, d, 184, bC, bC)
	a = m.M
	b = m.StepsLeft
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	bD = *(*int32)(unsafe.Add(a, _consts[31]))
	ds = *(*int32)(unsafe.Add(a, uint32(bD)+4))
	*(*int32)(unsafe.Add(a, uint32(bD)+4)) = ds | 131072
	goto l
aO:
	dx = 1
	*(*uint8)(unsafe.Add(a, uint32(G)+26)) = uint8(dx)
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if dy&64 == 0 {
		goto a6
	}
a7:
	m.StepsLeft = b - 1
	dA = Fn4847(m, d+28)
	a = m.M
	b = m.StepsLeft
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = dA
	bE = *(*int32)(unsafe.Add(a, _consts[31]))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)+56))
	*(*int32)(unsafe.Add(a, uint32(bE)+56)) = bF + 8
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = bF
	dC = *(*int32)(unsafe.Add(a, uint32(d)+28))
	bG = dC
	goto aP
a6:
	dz = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = dz + 1
	goto a7
I:
	if aA == 0 {
		goto l
	}
	bM = h - 1
	bN = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(bN) <= uint32(bM) {
		goto a8
	}
	bO = bM
a9:
	dO = *(*int32)(unsafe.Add(a, uint32(c)+28))
	dP = *(*int32)(unsafe.Add(a, uint32(dO+bO*20)+8))
	if dP&100663296 != 0 {
		goto ba
	}
	bP = 117
bb:
	g = f
	i = bP
	goto b
H:
	if aA == 0 {
		g = f
		i = 50
		goto b
	}
	W = h - 1
	X = *(*int32)(unsafe.Add(a, uint32(c)+20))
	dH = base.B2i32(uint32(W) < uint32(X))
	if dH == 0 {
		goto bc
	}
	bH = W
bd:
	bI = *(*int32)(unsafe.Add(a, uint32(c)+28))
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(bI+bH*20)+11)))
	if dJ&2 != 0 {
		goto s
	}
	if uint32(W) < uint32(X) {
		goto be
	}
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	if dK&64 == 0 {
		goto c
	}
	dL = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bJ = dL
	bK = X
bf:
	dM = *(*int32)(unsafe.Add(a, uint32(bK*20+bJ)+8))
	if dM&67108864 != 0 {
		goto bg
	}
	bL = 117
bh:
	g = f
	i = bL
	goto b
bc:
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	if dI&64 == 0 {
		goto c
	}
	bH = X
	goto bd
be:
	bJ = bI
	bK = W
	goto bf
bg:
	bL = 65
	goto bh
a8:
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	if dN&64 == 0 {
		goto c
	}
	bO = bN
	goto a9
ba:
	bP = 67
	goto bb
J:
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	if dQ&64 == 0 {
		goto k
	}
	bS = bR
	goto K
C:
	dV = 1
	*(*uint8)(unsafe.Add(a, uint32(Y)+26)) = uint8(dV)
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if dW&64 == 0 {
		goto bi
	}
bj:
	m.StepsLeft = b - 1
	dY = Fn4847(m, d+28)
	a = m.M
	b = m.StepsLeft
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = dY
	bT = *(*int32)(unsafe.Add(a, _consts[31]))
	bU = *(*int32)(unsafe.Add(a, uint32(bT)+56))
	*(*int32)(unsafe.Add(a, uint32(bT)+56)) = bU + 8
	bV = bU
	goto D
bi:
	dX = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = dX + 1
	goto bj
}
func Fn5116(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, a8, r, V, a9, W, X, Y, i, ba, bb, s, bc, bd, Z, be int32
	var aa, bf, bg, ab, F, bh, ac, bi, bj, ad, G, bk, ae, af, bl, ag int32
	var bm, bn, ah, H, bo, ai, aj, bp, bq, ak, I, br, al, am, bs, bt int32
	var an, J, bu, ao, ap, bv, aq, bw, k, bx, by, bz, c, bA, t, bB int32
	var ar, bC, as, bD, bE, l, at, bF, j, bG, bH, bI, bJ, bK, e, bL int32
	var u, bM, au, av, bN, v, bO, aw, bP, bQ, bR, bS, bT, K, bU, bV int32
	var w, bW, bX, f, ax, ay, bY, bZ, b0, b1, az, x, b2, b3, aA, b4 int32
	var aB, b5, aC, L, b6, aD, b7, b8, y, b9, ca, aE, cb, aF, cc, cd int32
	var ce, cf, aG, N, cg, aH, ch, ci, aI, cj, aJ, ck, aK, n, cl, aL int32
	var O, cm, cn, P, co, z, cp, cq, aM, aN, cr, cs, ct, aO, cu, Q int32
	var aP, cv, cw, aQ, cx, A, aR, R, cy, aS, cz, cA, g, aT, S, cB int32
	var aU, aV, aW, o, aX, cC, cD, aY, cE, aZ, cF, a0, cG, a1, cH, a2 int32
	var cI, a3, p, cJ, a4, T, cK, cL, U, cM, B, cN, cO, a5, a6, C int32
	var a7, D, cP, E, cQ, d int32
	var h, cR, cS int64
	q = 0
	a8 = m.G0
	r = a8 - 16
	m.G0 = r
	if l3 == q {
		goto p
	}
	bd = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if bd == 4 {
		goto q
	}
	cr = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	if cr != 0 {
		goto g
	}
	cs = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	if cs != 0 {
		goto g
	}
	ct = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ct != 8 {
		goto g
	}
	if l2 != 0 {
		Q = l2
		goto i
	}
	m.StepsLeft = b - 1
	aO = Fn5092(m, l0)
	a = m.M
	b = m.StepsLeft
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	if aO != 0 {
		Q = aO
		goto i
	}
	d = -1
b:
	m.G0 = r + 16
	m.StepsLeft = b
	return d
p:
	V = 1450
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = V
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	W = *(*int32)(unsafe.Add(a, uint32(l0)))
	X = 8811616
	*(*int32)(unsafe.Add(a, uint32(r))) = X
	Y = -1
	i = 0
	m.StepsLeft = b - 1
	ba = Fn5530(m, i, i, i, i, i, 14, V, 3, i, X, W, i, a9-W, 8964781, r)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	if 0 <= ba {
		d = Y
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 2
	s = 0
	m.StepsLeft = b - 1
	Fn5520(m, s, s, s, 14, s)
	a = m.M
	b = m.StepsLeft
	bc = m.ExcPending
	if bc == 0 {
		d = Y
		goto b
	}
a:
	m.StepsLeft = b
	return 0
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 2
	E = 0
	m.StepsLeft = b - 1
	Fn5520(m, E, E, E, 14, E)
	a = m.M
	b = m.StepsLeft
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	d = -1
	goto b
s:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 2
	D = 0
	m.StepsLeft = b - 1
	Fn5520(m, D, D, D, 14, D)
	a = m.M
	b = m.StepsLeft
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	d = -1
	goto b
j:
	*(*int32)(unsafe.Add(a, uint32(l3))) = C
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = C + 1
	*(*int32)(unsafe.Add(a, uint32(a7+C<<2))) = l3
	d = 0
	goto b
q:
	if l2 == 0 {
		goto h
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l3)+44))
	if Z == l2 {
		goto h
	}
	be = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if be == 8 {
		goto h
	}
	aa = -1
	m.StepsLeft = b - 1
	Fn5098(m, l0, Z, 0, l2, aa, aa)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
h:
	bg = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	switch bg - 3 {
	case 0:
		goto t
	case 1:
		goto u
	case 2:
		goto v
	default:
	case 5:
		goto w
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l3)+44)) = 0
	*(*int64)(unsafe.Add(a, uint32(l3)+36)) = 0
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if aK < n {
		goto x
	}
	if n <= 0 {
		goto y
	}
	if 536870911 < uint32(n) {
		goto s
	}
	aL = 1
	O = int32(uint32(n+aL)>>(uint(aL)%32)) + n
z:
	cm = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	cn = *(*int32)(unsafe.Add(a, _consts[34]))
	m.StepsLeft = b - 1
	P = m.T0[cn].(func(*base.Module, int32, int32) int32)(m, cm, O<<2)
	a = m.M
	b = m.StepsLeft
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	if P == 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = O
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = P
	cq = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	aM = cq
	aN = P
B:
	C = aM
	a7 = aN
	goto j
w:
	if l2 != 0 {
		k = l2
		goto k
	}
	m.StepsLeft = b - 1
	aq = Fn5092(m, l0)
	a = m.M
	b = m.StepsLeft
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	if aq != 0 {
		k = aq
		goto k
	}
	d = -1
	goto b
v:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = 2
	bt = *(*int32)(unsafe.Add(a, uint32(l3)+44))
	an = *(*int32)(unsafe.Add(a, uint32(l3)+36))
	if an == 0 {
		goto C
	}
	ao = an
D:
	ap = -1
	m.StepsLeft = b - 1
	Fn5098(m, l0, bt, 0, ao, ap, ap)
	a = m.M
	b = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	goto c
u:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = 2
	bn = *(*int32)(unsafe.Add(a, uint32(l3)+36))
	ah = *(*int32)(unsafe.Add(a, uint32(l3)+44))
	if ah == 0 {
		goto E
	}
	ai = ah
F:
	aj = -1
	m.StepsLeft = b - 1
	Fn5098(m, l0, bn, 0, ai, aj, aj)
	a = m.M
	b = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
G:
	bq = *(*int32)(unsafe.Add(a, uint32(l3)+44))
	ak = *(*int32)(unsafe.Add(a, uint32(l3)+36))
	if ak == 0 {
		goto H
	}
	al = ak
I:
	am = -1
	m.StepsLeft = b - 1
	Fn5098(m, l0, bq, 0, al, am, am)
	a = m.M
	b = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	goto c
t:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = 2
	ab = *(*int32)(unsafe.Add(a, uint32(l3)+36))
	if l2 == 0 {
		goto J
	}
	ag = -1
	m.StepsLeft = b - 1
	Fn5098(m, l0, ab, 0, l2, ag, ag)
	a = m.M
	b = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	goto c
J:
	m.StepsLeft = b - 1
	F = Fn5092(m, l0)
	a = m.M
	b = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	if F != 0 {
		goto K
	}
L:
	bj = *(*int32)(unsafe.Add(a, uint32(l3)+44))
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if ad == 0 {
		goto M
	}
	ae = ad
N:
	af = -1
	m.StepsLeft = b - 1
	Fn5098(m, l0, bj, 0, ae, af, af)
	a = m.M
	b = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	goto c
K:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = F
	ac = -1
	m.StepsLeft = b - 1
	Fn5098(m, l0, ab, 0, F, ac, ac)
	a = m.M
	b = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	goto L
M:
	m.StepsLeft = b - 1
	G = Fn5092(m, l0)
	a = m.M
	b = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	if G == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = G
	ae = G
	goto N
E:
	m.StepsLeft = b - 1
	H = Fn5092(m, l0)
	a = m.M
	b = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	if H == 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = H
	ai = H
	goto F
H:
	m.StepsLeft = b - 1
	I = Fn5092(m, l0)
	a = m.M
	b = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	if I == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = I
	al = I
	goto I
C:
	m.StepsLeft = b - 1
	J = Fn5092(m, l0)
	a = m.M
	b = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	if J == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = J
	ao = J
	goto D
k:
	bx = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	if bx != 0 {
		goto l
	}
	by = *(*int32)(unsafe.Add(a, uint32(l3)+40))
	if by != 0 {
		goto l
	}
	bz = *(*int32)(unsafe.Add(a, _consts[35]))
	m.StepsLeft = b - 1
	c = m.T0[bz].(func(*base.Module, int32) int32)(m, 64)
	a = m.M
	b = m.StepsLeft
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	if c == 0 {
		goto O
	}
	h = 0
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(c))) = h
	cR = *(*int64)(unsafe.Add(a, uint32(l3)+4))
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(l3)+12))
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = cS
	ar = *(*int32)(unsafe.Add(a, uint32(l3)+52))
	if ar <= 0 {
		f = c
		goto e
	}
	bC = *(*int32)(unsafe.Add(a, _consts[35]))
	m.StepsLeft = b - 1
	as = m.T0[bC].(func(*base.Module, int32) int32)(m, ar<<2)
	a = m.M
	b = m.StepsLeft
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = as
	if as != 0 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 2
	w = 0
	m.StepsLeft = b - 1
	Fn5520(m, w, w, w, 14, w)
	a = m.M
	b = m.StepsLeft
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
Q:
	m.StepsLeft = b - 1
	Fn5102(m, c)
	a = m.M
	b = m.StepsLeft
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	f = 0
e:
	if f == 0 {
		goto R
	}
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = ax
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 2
	ay = -1
	bY = *(*int32)(unsafe.Add(a, uint32(l3)+36))
	m.StepsLeft = b - 1
	bZ = Fn5116(m, l0, bY, ax, f)
	a = m.M
	b = m.StepsLeft
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	if bZ < 0 {
		goto S
	}
	az = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	m.StepsLeft = b - 1
	x = Fn5117(m, l0)
	a = m.M
	b = m.StepsLeft
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	if x < 0 {
		d = ay
		goto b
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	aA = b3 + x<<3
	b4 = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	aB = 1
	*(*int32)(unsafe.Add(a, uint32(aA))) = b4 - aB
	b5 = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	*(*int32)(unsafe.Add(a, uint32(aA)+4)) = b5 - aB
	aC = *(*int32)(unsafe.Add(a, uint32(l3)+44))
	if aC == 0 {
		goto T
	}
	aD = aC
U:
	m.StepsLeft = b - 1
	Fn5098(m, l0, az, 0, aD, x, -1)
	a = m.M
	b = m.StepsLeft
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
V:
	m.StepsLeft = b - 1
	Fn5098(m, l0, az, 0, k, -1, x)
	a = m.M
	b = m.StepsLeft
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	aI = l3 + 36
W:
	cj = *(*int32)(unsafe.Add(a, uint32(aI)))
	aJ = -1
	m.StepsLeft = b - 1
	Fn5098(m, l0, cj, 0, k, aJ, aJ)
	a = m.M
	b = m.StepsLeft
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
X:
	*(*int32)(unsafe.Add(a, uint32(l3)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = k
	goto c
l:
	m.StepsLeft = b - 1
	y = Fn5117(m, l0)
	a = m.M
	b = m.StepsLeft
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	if y < 0 {
		goto Y
	}
	ca = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	aE = ca + y<<3
	cb = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	aF = 1
	*(*int32)(unsafe.Add(a, uint32(aE))) = cb - aF
	cc = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	*(*int32)(unsafe.Add(a, uint32(aE)+4)) = cc - aF
	cd = *(*int32)(unsafe.Add(a, uint32(l3)+44))
	m.StepsLeft = b - 1
	Fn5098(m, l0, cd, 0, k, -1, y)
	a = m.M
	b = m.StepsLeft
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	cf = *(*int32)(unsafe.Add(a, uint32(l3)+44))
	aG = *(*int32)(unsafe.Add(a, uint32(l3)+36))
	if aG == 0 {
		goto Z
	}
	aH = aG
aa:
	m.StepsLeft = b - 1
	Fn5098(m, l0, cf, 0, aH, y, -1)
	a = m.M
	b = m.StepsLeft
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
ab:
	ci = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	if ci != 0 {
		goto X
	}
	aI = l3 + 40
	goto W
O:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 2
	t = 0
	m.StepsLeft = b - 1
	Fn5520(m, t, t, t, 14, t)
	a = m.M
	b = m.StepsLeft
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	f = 0
	goto e
P:
	bE = *(*int32)(unsafe.Add(a, uint32(l3)+52))
	if bE <= 0 {
		f = c
		goto e
	}
	l = q
	at = q
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bF = *(*int32)(unsafe.Add(a, uint32(l3)+56))
	j = *(*int32)(unsafe.Add(a, uint32(bF+l)))
	if j == 0 {
		goto m
	}
	bG = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bH = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bI = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bJ = *(*int32)(unsafe.Add(a, uint32(j)))
	bK = *(*int32)(unsafe.Add(a, _consts[35]))
	m.StepsLeft = b - 1
	e = m.T0[bK].(func(*base.Module, int32) int32)(m, 20)
	a = m.M
	b = m.StepsLeft
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	if e == 0 {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = bG
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = bH
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = bI
	*(*int32)(unsafe.Add(a, uint32(e))) = bJ
	au = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if au == 0 {
		goto n
	}
	m.StepsLeft = b - 1
	av = Fn5058(m, au)
	a = m.M
	b = m.StepsLeft
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = av
	if av != 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 2
	v = 0
	m.StepsLeft = b - 1
	Fn5520(m, v, v, v, 14, v)
	a = m.M
	b = m.StepsLeft
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if aw != 0 {
		goto ae
	}
af:
	bR = *(*int32)(unsafe.Add(a, _consts[36]))
	m.StepsLeft = b - 1
	m.T0[bR].(func(*base.Module, int32))(m, e)
	a = m.M
	b = m.StepsLeft
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
m:
	bT = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(bT+l))) = 0
	goto Q
ag:
	f = c
	goto e
n:
	K = at + 1
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = K
	bU = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(bU+l))) = e
	bV = *(*int32)(unsafe.Add(a, uint32(l3)+52))
	if K < bV {
		l = l + 4
		at = K
		goto ac
	}
	goto ag
ad:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 2
	u = 0
	m.StepsLeft = b - 1
	Fn5520(m, u, u, u, 14, u)
	a = m.M
	b = m.StepsLeft
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	goto m
ae:
	bP = *(*int32)(unsafe.Add(a, _consts[36]))
	m.StepsLeft = b - 1
	m.T0[bP].(func(*base.Module, int32))(m, aw)
	a = m.M
	b = m.StepsLeft
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	goto af
R:
	d = -1
	goto b
S:
	m.StepsLeft = b - 1
	Fn5102(m, f)
	a = m.M
	b = m.StepsLeft
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	d = ay
	goto b
T:
	m.StepsLeft = b - 1
	L = Fn5092(m, l0)
	a = m.M
	b = m.StepsLeft
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	if L == 0 {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = L
	aD = L
	goto U
Y:
	d = -1
	goto b
Z:
	m.StepsLeft = b - 1
	N = Fn5092(m, l0)
	a = m.M
	b = m.StepsLeft
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	if N == 0 {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = N
	aH = N
	goto aa
x:
	cl = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	aM = aK
	aN = cl
	goto B
y:
	O = 4
	goto z
A:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 2
	z = 0
	m.StepsLeft = b - 1
	Fn5520(m, z, z, z, 14, z)
	a = m.M
	b = m.StepsLeft
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	d = -1
	goto b
g:
	if l2 != 0 {
		A = l2
		goto o
	}
	m.StepsLeft = b - 1
	aQ = Fn5092(m, l0)
	a = m.M
	b = m.StepsLeft
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	if aQ != 0 {
		A = aQ
		goto o
	}
	d = -1
	goto b
i:
	aP = -1
	m.StepsLeft = b - 1
	Fn5098(m, l0, l1, 0, Q, aP, aP)
	a = m.M
	b = m.StepsLeft
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = Q
	m.StepsLeft = b - 1
	Fn5102(m, l3)
	a = m.M
	b = m.StepsLeft
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	d = q
	goto b
o:
	aR = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aR&-2 == 4 {
		goto ah
	}
	g = A
	aT = aR
ai:
	S = 1
	if aT != 8 {
		o = S
		goto f
	}
	cB = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	if cB != 0 {
		o = S
		goto f
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	if aU <= 0 {
		o = S
		goto f
	}
	aV = 1
	*(*int32)(unsafe.Add(a, uint32(l3)+12)) = aV
	aW = 0
	if aU != aV {
		o = aW
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = 3
	o = aW
f:
	aX = -1
	m.StepsLeft = b - 1
	Fn5098(m, l0, l1, l3, g, aX, aX)
	a = m.M
	b = m.StepsLeft
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = A
	cD = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	switch cD - 3 {
	case 0:
		goto aj
	case 1:
		goto ak
	case 2:
		goto al
	default:
	case 5:
		goto am
	}
d:
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if a3 < p {
		goto an
	}
	if p <= 0 {
		goto ao
	}
	if 536870911 < uint32(p) {
		goto r
	}
	a4 = 1
	T = int32(uint32(p+a4)>>(uint(a4)%32)) + p
ap:
	cK = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	cL = *(*int32)(unsafe.Add(a, _consts[34]))
	m.StepsLeft = b - 1
	U = m.T0[cL].(func(*base.Module, int32, int32) int32)(m, cK, T<<2)
	a = m.M
	b = m.StepsLeft
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	if U == 0 {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = T
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = U
	cO = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	a5 = cO
	a6 = U
ar:
	C = a5
	a7 = a6
	goto j
ah:
	m.StepsLeft = b - 1
	R = Fn5092(m, l0)
	a = m.M
	b = m.StepsLeft
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	if R == 0 {
		goto as
	}
	aS = -1
	m.StepsLeft = b - 1
	Fn5098(m, l0, R, 0, A, aS, aS)
	a = m.M
	b = m.StepsLeft
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	cA = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	g = R
	aT = cA
	goto ai
as:
	d = -1
	goto b
am:
	if o != 0 {
		goto d
	}
	a2 = -1
	m.StepsLeft = b - 1
	Fn5098(m, l0, l1, 0, g, a2, a2)
	a = m.M
	b = m.StepsLeft
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	goto d
al:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = 2
	a1 = -1
	m.StepsLeft = b - 1
	Fn5098(m, l0, g, l3, g, a1, a1)
	a = m.M
	b = m.StepsLeft
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	goto d
ak:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = 2
	aZ = -1
	m.StepsLeft = b - 1
	Fn5098(m, l0, l1, 0, g, aZ, aZ)
	a = m.M
	b = m.StepsLeft
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	a0 = -1
	m.StepsLeft = b - 1
	Fn5098(m, l0, g, l3, g, a0, a0)
	a = m.M
	b = m.StepsLeft
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	goto d
aj:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = 2
	aY = -1
	m.StepsLeft = b - 1
	Fn5098(m, l0, l1, 0, g, aY, aY)
	a = m.M
	b = m.StepsLeft
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	goto d
an:
	cJ = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	a5 = a3
	a6 = cJ
	goto ar
ao:
	T = 4
	goto ap
aq:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 2
	B = 0
	m.StepsLeft = b - 1
	Fn5520(m, B, B, B, 14, B)
	a = m.M
	b = m.StepsLeft
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	d = -1
	goto b
}
func Fn5733(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var b, g, am, aK, aL, aM, z, i, k, aN, aO, aP, aQ, aR, aS, s int32
	var D, E, F, aT, aU, aV, aW, aX, aY, t, G, H, I, aZ, an, j int32
	var l, a0, a1, a2, a3, a4, a5, u, J, K, L, a6, a7, a8, a9, ba int32
	var bb, v, N, O, P, bc, ao, bd, ap, aq, ar, as, Q, be, n, p int32
	var R, at, S, T, au, U, av, V, W, bf, bg, bh, bi, bj, A, aw int32
	var bk, o, ax, ay, q, X, az, Y, Z, aA, aa, aB, ab, bl, bm, B int32
	var aC, r, bn, bo, bp, aD, bq, aE, aF, aG, f, br, aH, bs, bt, bu int32
	var bv, bw, bx, w, ac, ad, ae, by, af, bz, bA, bB, bC, bD, x, ag int32
	var ah, ai, bE, bF, bG, C, h, aI, bH, bI, bJ, bK, bL, y, aj, ak int32
	var al, bM, bN, d, e, aJ int32
	if l1 != 0 {
		goto q
	}
r:
	m.StepsLeft = c
	return
f:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	m.StepsLeft = c
	return
q:
	b = l1
	g = 0
s:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	am = *(*int32)(unsafe.Add(a, uint32(b)))
	switch am {
	case 0:
		goto t
	case 1:
		goto u
	default:
	case 11, 13:
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l2
	ao = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if ao != 0 {
		goto w
	}
	ap = am
x:
	if ap == 7 {
		goto g
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if aq == 0 {
		goto g
	}
	m.StepsLeft = c - 1
	Fn5733(m, l0, aq, b)
	a = m.M
	c = m.StepsLeft
g:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if ar != 0 {
		goto y
	}
z:
	as = *(*int32)(unsafe.Add(a, uint32(b)))
	if as != 4 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if Q == 0 {
		goto A
	}
	be = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	n = Q
B:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if be != 0 {
		goto C
	}
	p = n
h:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	R = *(*int32)(unsafe.Add(a, uint32(p)))
	at = 10
	if uint32(at) <= uint32(R-at) {
		goto D
	}
	S = *(*int32)(unsafe.Add(a, uint32(p)+24))
	if S == 0 {
		goto c
	}
	T = S
E:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int32)(unsafe.Add(a, uint32(T)+28)) = p
	au = *(*int32)(unsafe.Add(a, uint32(T)+32))
	if au != 0 {
		T = au
		goto E
	}
	p = S
	goto h
a:
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if aJ != 0 {
		b = aJ
		g = e
		goto s
	}
	goto r
b:
	if as&-2 != 18 {
		f = b
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if r == 0 {
		goto F
	}
	bn = *(*int32)(unsafe.Add(a, uint32(r)+32))
	if bn != 0 {
		f = b
		goto d
	}
	if l2|g == 0 {
		C = b
		goto i
	}
	if g == 0 {
		goto G
	}
	bq = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(r)+32)) = bq
	aE = r
	aF = g
	aG = r
H:
	*(*int32)(unsafe.Add(a, uint32(aF)+32)) = aE
	f = aG
d:
	br = *(*int32)(unsafe.Add(a, uint32(f)))
	switch br {
	case 0:
		h = f
		goto j
	case 1:
		goto I
	case 2:
		goto J
	default:
		d = f
		e = f
		goto a
	}
k:
	aw = *(*int32)(unsafe.Add(a, uint32(A)+32))
	if aw == 0 {
		goto b
	}
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	o = aw
	ax = A
	ay = A + 32
K:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if bk != 0 {
		goto l
	}
	q = o
m:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	X = *(*int32)(unsafe.Add(a, uint32(q)))
	az = 10
	if uint32(az) <= uint32(X-az) {
		goto L
	}
	Y = *(*int32)(unsafe.Add(a, uint32(q)+24))
	if Y == 0 {
		goto e
	}
	Z = Y
M:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int32)(unsafe.Add(a, uint32(Z)+28)) = q
	aA = *(*int32)(unsafe.Add(a, uint32(Z)+32))
	if aA != 0 {
		Z = aA
		goto M
	}
	q = Y
	goto m
N:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = bj
	d = b
	e = s
	goto a
O:
	bi = *(*int32)(unsafe.Add(a, uint32(i)+32))
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = bi
	d = b
	e = t
	goto a
P:
	bh = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = bh
	d = b
	e = u
	goto a
Q:
	bg = *(*int32)(unsafe.Add(a, uint32(j)+32))
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = bg
	d = b
	e = v
	goto a
t:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l2
	if l2 == 0 {
		goto R
	}
	an = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(an-15) < 2 {
		goto S
	}
	switch an - 10 {
	case 0:
		goto T
	default:
		d = b
		e = b
		goto a
	case 8, 9:
		goto U
	}
u:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l2
	if l2 == 0 {
		goto V
	}
	z = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 19 < uint32(z) {
		goto W
	}
	if z != 10 {
		goto X
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if i == 0 {
		goto Y
	}
	k = *(*int32)(unsafe.Add(a, uint32(i)+28))
	if k == 0 {
		goto Z
	}
	aN = *(*int32)(unsafe.Add(a, uint32(k)))
	if aN == 17 {
		goto aa
	}
	d = b
	e = b
	goto a
v:
	aK = int32(*(*uint16)(unsafe.Add(a, uint32(b)+48)))
	if aK != 65533 {
		*(*int32)(unsafe.Add(a, uint32(l0)+48)) = b
		aL = 65533
		*(*uint16)(unsafe.Add(a, uint32(b)+48)) = uint16(aL)
		aM = *(*int32)(unsafe.Add(a, uint32(b)+24))
		m.StepsLeft = c - 1
		Fn5733(m, l0, aM, b)
		a = m.M
		c = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 0
		d = b
		e = g
		goto a
	}
	d = b
	e = g
	goto a
V:
	d = b
	e = b
	goto a
W:
	d = b
	e = b
	goto a
aa:
	if g != 0 {
		goto ab
	}
	aV = *(*int32)(unsafe.Add(a, uint32(k)+36))
	if i == aV {
		goto ac
	}
	aX = *(*int32)(unsafe.Add(a, uint32(k)+40))
	if i == aX {
		goto ad
	}
	t = 0
	G = *(*int32)(unsafe.Add(a, uint32(k)+24))
	if G == t {
		d = b
		e = t
		goto a
	}
	if i == G {
		goto O
	}
	H = G
ae:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	I = *(*int32)(unsafe.Add(a, uint32(H)+32))
	if I == 0 {
		d = b
		e = t
		goto a
	}
	if i != I {
		H = I
		goto ae
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(i)+32))
	*(*int32)(unsafe.Add(a, uint32(H)+32)) = aZ
	d = b
	e = t
	goto a
af:
	if g != 0 {
		goto ag
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	if b == aP {
		goto ah
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l2)+40))
	if b == aR {
		goto ai
	}
	s = 0
	D = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	if D == s {
		d = b
		e = s
		goto a
	}
	if b == D {
		goto N
	}
	E = D
aj:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	F = *(*int32)(unsafe.Add(a, uint32(E)+32))
	if F == 0 {
		d = b
		e = s
		goto a
	}
	if b != F {
		E = F
		goto aj
	}
	aT = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(E)+32)) = aT
	d = b
	e = s
	goto a
X:
	if z == 17 {
		goto af
	}
	if int32(1)<<(uint(z)%32)&885504 == 0 {
		d = b
		e = b
		goto a
	}
	goto f
Y:
	d = b
	e = b
	goto a
Z:
	d = b
	e = b
	goto a
ag:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = aO
	d = b
	e = g
	goto a
ah:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(l2)+36)) = aQ
	d = b
	e = 0
	goto a
ai:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(l2)+40)) = aS
	d = b
	e = 0
	goto a
ab:
	aU = *(*int32)(unsafe.Add(a, uint32(i)+32))
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = aU
	d = b
	e = g
	goto a
ac:
	aW = *(*int32)(unsafe.Add(a, uint32(i)+32))
	*(*int32)(unsafe.Add(a, uint32(k)+36)) = aW
	d = b
	e = 0
	goto a
ad:
	aY = *(*int32)(unsafe.Add(a, uint32(i)+32))
	*(*int32)(unsafe.Add(a, uint32(k)+40)) = aY
	d = b
	e = 0
	goto a
R:
	d = b
	e = b
	goto a
S:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	m.StepsLeft = c
	return
ak:
	if g != 0 {
		goto al
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l)+36))
	if j == a8 {
		goto am
	}
	ba = *(*int32)(unsafe.Add(a, uint32(l)+40))
	if j == ba {
		goto an
	}
	v = 0
	N = *(*int32)(unsafe.Add(a, uint32(l)+24))
	if N == v {
		d = b
		e = v
		goto a
	}
	if j == N {
		goto Q
	}
	O = N
ao:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	P = *(*int32)(unsafe.Add(a, uint32(O)+32))
	if P == 0 {
		d = b
		e = v
		goto a
	}
	if j != P {
		O = P
		goto ao
	}
	bc = *(*int32)(unsafe.Add(a, uint32(j)+32))
	*(*int32)(unsafe.Add(a, uint32(O)+32)) = bc
	d = b
	e = v
	goto a
U:
	if g != 0 {
		goto ap
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	if b == a2 {
		goto aq
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l2)+40))
	if b == a4 {
		goto ar
	}
	u = 0
	J = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	if J == u {
		d = b
		e = u
		goto a
	}
	if b == J {
		goto P
	}
	K = J
as:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	L = *(*int32)(unsafe.Add(a, uint32(K)+32))
	if L == 0 {
		d = b
		e = u
		goto a
	}
	if b != L {
		K = L
		goto as
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(K)+32)) = a6
	d = b
	e = u
	goto a
T:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if j == 0 {
		d = b
		e = b
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(j)+28))
	if l == 0 {
		d = b
		e = b
		goto a
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l)))
	if a0&-2 == 18 {
		goto ak
	}
	d = b
	e = b
	goto a
ap:
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = a1
	d = b
	e = g
	goto a
aq:
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(l2)+36)) = a3
	d = b
	e = 0
	goto a
ar:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(l2)+40)) = a5
	d = b
	e = 0
	goto a
al:
	a7 = *(*int32)(unsafe.Add(a, uint32(j)+32))
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = a7
	d = b
	e = g
	goto a
am:
	a9 = *(*int32)(unsafe.Add(a, uint32(j)+32))
	*(*int32)(unsafe.Add(a, uint32(l)+36)) = a9
	d = b
	e = 0
	goto a
an:
	bb = *(*int32)(unsafe.Add(a, uint32(j)+32))
	*(*int32)(unsafe.Add(a, uint32(l)+40)) = bb
	d = b
	e = 0
	goto a
w:
	m.StepsLeft = c - 1
	Fn5733(m, l0, ao, b)
	a = m.M
	c = m.StepsLeft
	bd = *(*int32)(unsafe.Add(a, uint32(b)))
	ap = bd
	goto x
y:
	m.StepsLeft = c - 1
	Fn5733(m, l0, ar, b)
	a = m.M
	c = m.StepsLeft
	goto z
A:
	d = b
	e = b
	goto a
C:
	A = Q
	goto k
at:
	W = *(*int32)(unsafe.Add(a, uint32(n)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = W
	bf = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n
	*(*int32)(unsafe.Add(a, uint32(n)+32)) = bf
	if W != 0 {
		n = W
		goto B
	}
	goto b
c:
	if p == n {
		goto n
	}
	U = p
au:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	av = *(*int32)(unsafe.Add(a, uint32(U)+32))
	if av != 0 {
		p = av
		goto h
	}
	V = *(*int32)(unsafe.Add(a, uint32(U)+28))
	if V == 0 {
		goto n
	}
	if V != n {
		U = V
		goto au
	}
n:
	goto at
D:
	if 8 < uint32(R) {
		goto c
	}
	if int32(1)<<(uint(R)%32)&505 != 0 {
		A = n
		goto k
	}
	goto c
o:
	aC = *(*int32)(unsafe.Add(a, uint32(B)+32))
	if aC != 0 {
		o = aC
		ax = B
		ay = B + 32
		goto K
	}
	goto b
l:
	B = o
	goto o
av:
	bl = *(*int32)(unsafe.Add(a, uint32(o)+32))
	*(*int32)(unsafe.Add(a, uint32(ay))) = bl
	bm = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o
	*(*int32)(unsafe.Add(a, uint32(o)+32)) = bm
	B = ax
	goto o
e:
	if q == o {
		goto p
	}
	aa = q
aw:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aB = *(*int32)(unsafe.Add(a, uint32(aa)+32))
	if aB != 0 {
		q = aB
		goto m
	}
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+28))
	if ab == 0 {
		goto p
	}
	if ab != o {
		aa = ab
		goto aw
	}
p:
	goto av
L:
	if 8 < uint32(X) {
		goto e
	}
	if int32(1)<<(uint(X)%32)&505 != 0 {
		goto l
	}
	goto e
j:
	if l2 == 0 {
		goto ax
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(aI-15) < 2 {
		goto ay
	}
	if 2 < uint32(aI-17) {
		goto az
	}
	if g != 0 {
		goto aA
	}
	bI = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	if h == bI {
		goto aB
	}
	bK = *(*int32)(unsafe.Add(a, uint32(l2)+40))
	if h == bK {
		goto aC
	}
	y = 0
	aj = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	if aj == y {
		d = h
		e = y
		goto a
	}
	if h != aj {
		goto aD
	}
	bN = *(*int32)(unsafe.Add(a, uint32(h)+32))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = bN
	d = h
	e = y
	goto a
i:
	*(*int32)(unsafe.Add(a, uint32(C))) = -1
	d = C
	e = C
	goto a
F:
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	h = b
	goto j
G:
	bo = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	if bo == r {
		f = b
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = r
	bp = *(*int32)(unsafe.Add(a, uint32(b)+32))
	aD = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aE = bp
	aF = aD
	aG = aD
	goto H
aE:
	bG = *(*int32)(unsafe.Add(a, uint32(f)+32))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = bG
	d = f
	e = x
	goto a
aF:
	bF = *(*int32)(unsafe.Add(a, uint32(f)+32))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = bF
	d = f
	e = w
	goto a
I:
	if l2 == 0 {
		d = f
		e = f
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 19 < uint32(af) {
		d = f
		e = f
		goto a
	}
	if af != 17 {
		goto aG
	}
	if g != 0 {
		goto aH
	}
	bA = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	if f == bA {
		goto aI
	}
	bC = *(*int32)(unsafe.Add(a, uint32(l2)+40))
	if f == bC {
		goto aJ
	}
	x = 0
	ag = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	if ag == x {
		d = f
		e = x
		goto a
	}
	if f == ag {
		goto aE
	}
	ah = ag
aK:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+32))
	if ai == 0 {
		d = f
		e = x
		goto a
	}
	if f != ai {
		ah = ai
		goto aK
	}
	bE = *(*int32)(unsafe.Add(a, uint32(f)+32))
	*(*int32)(unsafe.Add(a, uint32(ah)+32)) = bE
	d = f
	e = x
	goto a
J:
	aH = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if aH == 0 {
		goto aL
	}
	bs = *(*int32)(unsafe.Add(a, uint32(aH)))
	if bs != 1 {
		goto aM
	}
	if g != 0 {
		goto aN
	}
	if l2 == 0 {
		C = f
		goto i
	}
	bu = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	if f == bu {
		goto aO
	}
	bw = *(*int32)(unsafe.Add(a, uint32(l2)+40))
	if f == bw {
		goto aP
	}
	w = 0
	ac = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	if ac == w {
		d = f
		e = w
		goto a
	}
	if f == ac {
		goto aF
	}
	ad = ac
aQ:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+32))
	if ae == 0 {
		d = f
		e = w
		goto a
	}
	if f != ae {
		ad = ae
		goto aQ
	}
	by = *(*int32)(unsafe.Add(a, uint32(f)+32))
	*(*int32)(unsafe.Add(a, uint32(ad)+32)) = by
	d = f
	e = w
	goto a
aL:
	d = f
	e = f
	goto a
aM:
	d = f
	e = f
	goto a
aN:
	bt = *(*int32)(unsafe.Add(a, uint32(f)+32))
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = bt
	d = f
	e = g
	goto a
aO:
	bv = *(*int32)(unsafe.Add(a, uint32(f)+32))
	*(*int32)(unsafe.Add(a, uint32(l2)+36)) = bv
	d = f
	e = 0
	goto a
aP:
	bx = *(*int32)(unsafe.Add(a, uint32(f)+32))
	*(*int32)(unsafe.Add(a, uint32(l2)+40)) = bx
	d = f
	e = 0
	goto a
aG:
	if int32(1)<<(uint(af)%32)&885504 != 0 {
		goto f
	}
	d = f
	e = f
	goto a
aH:
	bz = *(*int32)(unsafe.Add(a, uint32(f)+32))
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = bz
	d = f
	e = g
	goto a
aI:
	bB = *(*int32)(unsafe.Add(a, uint32(f)+32))
	*(*int32)(unsafe.Add(a, uint32(l2)+36)) = bB
	d = f
	e = 0
	goto a
aJ:
	bD = *(*int32)(unsafe.Add(a, uint32(f)+32))
	*(*int32)(unsafe.Add(a, uint32(l2)+40)) = bD
	d = f
	e = 0
	goto a
ax:
	d = h
	e = h
	goto a
ay:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	m.StepsLeft = c
	return
az:
	d = h
	e = h
	goto a
aA:
	bH = *(*int32)(unsafe.Add(a, uint32(h)+32))
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = bH
	d = h
	e = g
	goto a
aB:
	bJ = *(*int32)(unsafe.Add(a, uint32(h)+32))
	*(*int32)(unsafe.Add(a, uint32(l2)+36)) = bJ
	d = h
	e = 0
	goto a
aC:
	bL = *(*int32)(unsafe.Add(a, uint32(h)+32))
	*(*int32)(unsafe.Add(a, uint32(l2)+40)) = bL
	d = h
	e = 0
	goto a
aD:
	ak = aj
aR:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	al = *(*int32)(unsafe.Add(a, uint32(ak)+32))
	if al == 0 {
		d = h
		e = y
		goto a
	}
	if h != al {
		ak = al
		goto aR
	}
	bM = *(*int32)(unsafe.Add(a, uint32(h)+32))
	*(*int32)(unsafe.Add(a, uint32(ak)+32)) = bM
	d = h
	e = y
	goto a
}
func Fn5780(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, c, bt, bu, A, al, B, am, bv, bw, i, C, D, E, an, bx int32
	var ao, j, p, F, ap, by, bz, bA, bB, bC, bD, aq, bE, bF, G, ar int32
	var bG, bH, g, bI, h, bJ, as, H, I, at, bK, au, k, av, bL, bM int32
	var aw, bN, bO, l, J, K, bP, ax, q, bQ, ay, az, aA, bR, bS, aB int32
	var bT, n, L, N, bU, aC, r, bV, aD, aE, s, aF, bW, bX, O, P int32
	var bY, bZ, aG, b0, aH, Q, aI, aJ, b1, t, aK, b2, aL, aM, b3, b4 int32
	var aN, b5, b6, aO, b7, R, aP, aQ, aR, b8, aS, aT, b9, aU, ca, u int32
	var f, cb, S, cc, v, cd, aV, aW, w, aX, ce, aY, T, U, cf, cg int32
	var aZ, ch, a0, a1, a2, ci, V, a3, cj, x, ck, cl, a4, a5, W, a6 int32
	var cm, a7, cn, X, co, a8, cp, cq, cr, cs, ct, cu, a9, Y, cv, cw int32
	var ba, bb, Z, cx, cy, bc, bd, aa, cz, ab, cA, cB, y, be, ac, cC int32
	var bf, o, ad, bg, ae, af, ag, cD, bh, ah, cE, cF, bi, cG, cH, ai int32
	var bj, bk, aj, bl, bm, cI, z, bn, cJ, bo, bp, cK, cL, bq, cM, cN int32
	var br, cO, ak, bs, d int32
	e = 0
	c = l1
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bt = *(*int32)(unsafe.Add(a, uint32(c)))
	switch bt {
	case 0:
		goto s
	default:
	case 2:
		goto t
	case 3:
		goto c
	case 5:
		goto u
	case 7:
		goto v
	case 8:
		goto w
	case 10, 18:
		goto x
	case 11, 13:
		goto y
	case 14:
		goto z
	case 15:
		goto g
	case 16:
		goto A
	case 17:
		goto B
	}
d:
	m.StepsLeft = b
	return -1
b:
	m.StepsLeft = b
	return d
c:
	d = 0
	goto b
g:
	y = 0
	be = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	ac = *(*int32)(unsafe.Add(a, uint32(be)+20))
	if ac == y {
		d = y
		goto b
	}
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	if cC == 0 {
		d = y
		goto b
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = bf | 1
	ad = ac
	ae = y
	ag = be
	o = ad
	bg = ae
	af = ag
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bg == o {
		goto h
	}
	cD = *(*int32)(unsafe.Add(a, uint32(af)+24))
	if o == cD {
		goto h
	}
	bh = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if bh != 0 {
		goto D
	}
	ai = af
E:
	bj = *(*int32)(unsafe.Add(a, uint32(ai)+20))
	if bj != 0 {
		ad = bj
		ae = o
		ag = ai
		o = ad
		bg = ae
		af = ag
		goto C
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = bf
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if bk <= 0 {
		goto c
	}
	aj = 20
	bl = 0
	bm = bk
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cI = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	z = cI + aj
	bn = z - 16
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(bn))))
	if cJ&1 != 0 {
		goto G
	}
	ak = bm
H:
	bs = bl + 1
	if bs < ak {
		aj = aj + 24
		bl = bs
		bm = ak
		goto F
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+44)) = 0
	goto c
l:
	m.StepsLeft = b - 1
	Fn5759(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	m.StepsLeft = b
	return 0
I:
	ab = 0
	m.StepsLeft = b - 1
	Fn5742(m, l0, 6, ab, ab, ab)
	a = m.M
	b = m.StepsLeft
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	goto d
m:
	*(*int64)(unsafe.Add(a, uint32(n)+20)) = 0
	goto c
n:
	*(*int64)(unsafe.Add(a, uint32(l)+20)) = 0
	goto c
J:
	aa = 0
	m.StepsLeft = b - 1
	Fn5742(m, l0, 7, aa, aa, aa)
	a = m.M
	b = m.StepsLeft
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	goto d
y:
	bd = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if bd != 0 {
		c = bd
		goto r
	}
	goto J
x:
	bb = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if bb == 0 {
		d = e
		goto b
	}
	Z = bb
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	cx = Fn5780(m, l0, Z)
	a = m.M
	b = m.StepsLeft
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	if cx == 0 {
		goto L
	}
	goto d
t:
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if a9 == 0 {
		d = e
		goto b
	}
	Y = a9
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	cv = Fn5780(m, l0, Y)
	a = m.M
	b = m.StepsLeft
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	if cv != 0 {
		goto N
	}
	goto d
z:
	cn = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	X = *(*int32)(unsafe.Add(a, uint32(cn)+20))
	if X == 0 {
		d = e
		goto b
	}
	co = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if co == 0 {
		d = e
		goto b
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = a8 | 1
	cp = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	cq = Fn5780(m, l0, cp)
	a = m.M
	b = m.StepsLeft
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = a8
	if cq != 0 {
		goto O
	}
	cu = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if 0 < cu {
		goto l
	}
	d = e
	goto b
A:
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if a5 == 0 {
		goto g
	}
	W = a5
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	a6 = Fn5780(m, l0, W)
	a = m.M
	b = m.StepsLeft
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	if a6 != 0 {
		d = a6
		goto b
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(W)+32))
	if a7 != 0 {
		W = a7
		goto P
	}
	goto g
w:
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	b8 = *(*int32)(unsafe.Add(a, uint32(aR)+24))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+20))
	m.StepsLeft = b - 1
	aT = Fn5058(m, aS)
	a = m.M
	b = m.StepsLeft
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	if aT == 0 {
		goto Q
	}
	u = aT
R:
	f = u
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	switch cb {
	case 0:
		goto S
	default:
	case 9, 10, 13, 32:
		goto T
	}
	f = f + 1
	goto i
B:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = s | 1
	aF = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if aF == 0 {
		goto o
	}
	bW = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	bX = *(*int32)(unsafe.Add(a, uint32(bW)+20))
	O = aF
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	P = Fn5780(m, l0, O)
	a = m.M
	b = m.StepsLeft
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	if P == 0 {
		goto o
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	*(*int32)(unsafe.Add(a, uint32(bZ)+20)) = bX
	aG = *(*int32)(unsafe.Add(a, uint32(O)+32))
	if aG != 0 {
		O = aG
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = s
	if s&1 != 0 {
		d = P
		goto b
	}
	m.StepsLeft = b - 1
	Fn5745(m, l0)
	a = m.M
	b = m.StepsLeft
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	m.StepsLeft = b
	return P
u:
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	bR = *(*int32)(unsafe.Add(a, uint32(aA)+20))
	bS = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	m.StepsLeft = b - 1
	aB = Fn5781(m, l0, bR, c, bS)
	a = m.M
	b = m.StepsLeft
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	if aB != 0 {
		d = aB
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	L = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if L == 0 {
		goto m
	}
	N = *(*int32)(unsafe.Add(a, uint32(n)+24))
	if N == 0 {
		goto m
	}
	m.StepsLeft = b - 1
	bU = Fn18585(m, L)
	a = m.M
	b = m.StepsLeft
	aC = bU + L
	if N != aC {
		goto V
	}
W:
	aE = 0
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = aE
	m.StepsLeft = b
	return aE
v:
	bw = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	i = *(*int32)(unsafe.Add(a, uint32(bw)+20))
	C = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if i == C {
		goto X
	}
	if i == 0 {
		goto Y
	}
	if C == 0 {
		goto Z
	}
	D = i
	E = C
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if an != bx {
		goto ab
	}
	ao = 1
	if an != 0 {
		D = D + ao
		E = E + ao
		goto aa
	}
	j = 1
e:
	if j != 0 {
		goto j
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if p != 0 {
		goto ac
	}
	bH = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	g = Fn5717(m, l0, bH)
	a = m.M
	b = m.StepsLeft
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	h = Fn5717(m, l0, i)
	a = m.M
	b = m.StepsLeft
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	as = 0
	if base.B2i32(g == 0)|base.B2i32(h == as) == as {
		goto ad
	}
	if g == 0 {
		aw = e
		goto ae
	}
	av = e
af:
	bL = *(*int32)(unsafe.Add(a, _consts[36]))
	m.StepsLeft = b - 1
	m.T0[bL].(func(*base.Module, int32))(m, g)
	a = m.M
	b = m.StepsLeft
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	aw = av
ae:
	if h != 0 {
		goto ag
	}
ah:
	if aw != 0 {
		goto j
	}
	goto d
s:
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	A = *(*int32)(unsafe.Add(a, uint32(bu)+20))
	if A == 0 {
		d = e
		goto b
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if al == 0 {
		d = e
		goto b
	}
	B = A + 1
	am = al
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	switch am & 255 {
	case 0:
		d = e
		goto b
	default:
		goto d
	case 9, 10, 13, 32:
	}
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	B = B + 1
	am = bv
	goto ai
j:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	J = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if J == 0 {
		goto n
	}
	K = *(*int32)(unsafe.Add(a, uint32(l)+24))
	if K == 0 {
		goto n
	}
	m.StepsLeft = b - 1
	bP = Fn18585(m, J)
	a = m.M
	b = m.StepsLeft
	ax = bP + J
	if K != ax {
		goto aj
	}
ak:
	az = 0
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = az
	m.StepsLeft = b
	return az
X:
	j = 1
	goto e
Y:
	j = 0
	goto e
Z:
	j = 0
	goto e
ab:
	j = 0
	goto e
al:
	if aq != 1 {
		d = -1
		goto b
	}
	goto j
ac:
	F = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if F == 0 {
		G = p
		goto p
	}
	ap = *(*int32)(unsafe.Add(a, uint32(F)+16))
	if ap == 0 {
		G = p
		goto p
	}
	by = *(*int32)(unsafe.Add(a, uint32(F)+4))
	bz = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bB = *(*int32)(unsafe.Add(a, uint32(c)+36))
	bC = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	m.StepsLeft = b - 1
	aq = m.T0[ap].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32)(m, by, p, bz, bA, bB, i, bD)
	a = m.M
	b = m.StepsLeft
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	if 0 <= aq {
		goto al
	}
	bF = *(*int32)(unsafe.Add(a, uint32(c)+8))
	G = bF
p:
	ar = 0
	m.StepsLeft = b - 1
	Fn5742(m, l0, 5, G, ar, ar)
	a = m.M
	b = m.StepsLeft
	bG = m.ExcPending
	if bG == 0 {
		goto d
	}
a:
	m.StepsLeft = b
	return 0
ad:
	if g == h {
		goto am
	}
	if g == 0 {
		goto an
	}
	if h == 0 {
		goto ao
	}
	H = g
	I = h
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if at != bK {
		goto aq
	}
	au = 1
	if at != 0 {
		H = H + au
		I = I + au
		goto ap
	}
	k = 1
f:
	av = base.B2i32(k != 0)
	goto af
am:
	k = 1
	goto f
an:
	k = 0
	goto f
ao:
	k = 0
	goto f
aq:
	k = 0
	goto f
ag:
	bN = *(*int32)(unsafe.Add(a, _consts[36]))
	m.StepsLeft = b - 1
	m.T0[bN].(func(*base.Module, int32))(m, h)
	a = m.M
	b = m.StepsLeft
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	goto ah
ar:
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = q
	goto c
aj:
	q = ax
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if bQ != 0 {
		goto ar
	}
	ay = q + 1
	if ay != K {
		q = ay
		goto as
	}
	goto ak
at:
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = r
	goto c
V:
	r = aC
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if bV != 0 {
		goto at
	}
	aD = r + 1
	if aD != N {
		r = aD
		goto au
	}
	goto W
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = s
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if aH <= 0 {
		goto c
	}
	Q = 20
	aI = 0
	aJ = aH
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	t = b1 + Q
	aK = t - 16
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(aK))))
	if b2&1 != 0 {
		goto aw
	}
	R = aJ
ax:
	aP = aI + 1
	if aP < R {
		Q = Q + 24
		aI = aP
		aJ = R
		goto av
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+44)) = 0
	goto c
aw:
	aL = t - 4
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	if aM != 0 {
		goto ay
	}
az:
	*(*int32)(unsafe.Add(a, uint32(aL))) = 0
	aN = *(*int32)(unsafe.Add(a, uint32(t)))
	if aN != 0 {
		goto aA
	}
aB:
	aO = 0
	*(*int32)(unsafe.Add(a, uint32(aK))) = aO
	*(*int32)(unsafe.Add(a, uint32(t))) = aO
	b7 = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	R = b7
	goto ax
ay:
	b3 = *(*int32)(unsafe.Add(a, _consts[36]))
	m.StepsLeft = b - 1
	m.T0[b3].(func(*base.Module, int32))(m, aM)
	a = m.M
	b = m.StepsLeft
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	goto az
aA:
	b5 = *(*int32)(unsafe.Add(a, _consts[36]))
	m.StepsLeft = b - 1
	m.T0[b5].(func(*base.Module, int32))(m, aN)
	a = m.M
	b = m.StepsLeft
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	goto aB
Q:
	m.StepsLeft = b - 1
	aU = Fn5058(m, 8993003)
	a = m.M
	b = m.StepsLeft
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	if aU == 0 {
		goto I
	}
	u = aU
	goto R
S:
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	*(*int32)(unsafe.Add(a, uint32(aW)+24)) = f
	w = u
aC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aX = w + 1
	if f == w {
		goto aD
	}
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if ce == 0 {
		w = aX
		goto aC
	}
aD:
	aY = aX - 1
	*(*int32)(unsafe.Add(a, uint32(aW)+20)) = aY
	if aQ != 0 {
		goto aE
	}
	V = aY
	a3 = f
aF:
	if a3 == V {
		goto aG
	}
	m.StepsLeft = b - 1
	Fn5742(m, l0, 8, V, 0, 1)
	a = m.M
	b = m.StepsLeft
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	x = -1
k:
	ck = *(*int32)(unsafe.Add(a, _consts[36]))
	m.StepsLeft = b - 1
	m.T0[ck].(func(*base.Module, int32))(m, u)
	a = m.M
	b = m.StepsLeft
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	*(*int32)(unsafe.Add(a, uint32(a4)+24)) = b8
	*(*int32)(unsafe.Add(a, uint32(a4)+20)) = aS
	m.StepsLeft = b
	return x
T:
	S = f
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cc = 0
	*(*uint8)(unsafe.Add(a, uint32(S))) = uint8(cc)
	v = S + 1
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	aV = cd - 9
	if 23 < uint32(aV) {
		f = v
		goto i
	}
	if int32(1)<<(uint(aV)%32)&8388627 != 0 {
		S = v
		goto aH
	}
	f = v
	goto i
aE:
	T = aQ
aI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	cf = *(*int32)(unsafe.Add(a, uint32(U)+20))
	cg = *(*int32)(unsafe.Add(a, uint32(U)+24))
	if cf == cg {
		goto aJ
	}
aK:
	m.StepsLeft = b - 1
	aZ = Fn5780(m, l0, T)
	a = m.M
	b = m.StepsLeft
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	if aZ != 0 {
		x = aZ
		goto k
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(T)+32))
	if a0 != 0 {
		T = a0
		goto aI
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+20))
	if a2 == 0 {
		goto aL
	}
	ci = *(*int32)(unsafe.Add(a, uint32(a1)+24))
	V = a2
	a3 = ci
	goto aF
aJ:
	*(*int32)(unsafe.Add(a, uint32(U)+20)) = 0
	goto aK
aL:
	x = 0
	goto k
aG:
	x = 0
	goto k
O:
	cs = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	*(*int32)(unsafe.Add(a, uint32(cs)+20)) = X
	ct = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if ct <= 0 {
		d = e
		goto b
	}
	goto l
N:
	ba = *(*int32)(unsafe.Add(a, uint32(Y)+32))
	if ba != 0 {
		Y = ba
		goto M
	}
	d = e
	goto b
L:
	bc = *(*int32)(unsafe.Add(a, uint32(Z)+32))
	if bc != 0 {
		Z = bc
		goto K
	}
	d = e
	goto b
D:
	ah = bh
aM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	cE = Fn5780(m, l0, ah)
	a = m.M
	b = m.StepsLeft
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	if cE == 0 {
		goto aN
	}
	cG = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	*(*int32)(unsafe.Add(a, uint32(cG)+20)) = o
	goto h
aO:
	cH = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	ai = cH
	goto E
aN:
	bi = *(*int32)(unsafe.Add(a, uint32(ah)+32))
	if bi != 0 {
		ah = bi
		goto aM
	}
	goto aO
G:
	bo = z - 4
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	if bp != 0 {
		goto aP
	}
aQ:
	*(*int32)(unsafe.Add(a, uint32(bo))) = 0
	bq = *(*int32)(unsafe.Add(a, uint32(z)))
	if bq != 0 {
		goto aR
	}
q:
	br = 0
	*(*int32)(unsafe.Add(a, uint32(bn))) = br
	*(*int32)(unsafe.Add(a, uint32(z))) = br
	cO = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	ak = cO
	goto H
aP:
	cK = *(*int32)(unsafe.Add(a, _consts[36]))
	m.StepsLeft = b - 1
	m.T0[cK].(func(*base.Module, int32))(m, bp)
	a = m.M
	b = m.StepsLeft
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	goto aQ
aR:
	cM = *(*int32)(unsafe.Add(a, _consts[36]))
	m.StepsLeft = b - 1
	m.T0[cM].(func(*base.Module, int32))(m, bq)
	a = m.M
	b = m.StepsLeft
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	goto q
	goto q
}
func Fn5781(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, z, e, g, c, j, o, A, B, C, D, E, F, G, H, I int32
	var k, J, p, K, q, r, L, N, O, P, Q, s, h, R, t, S int32
	var T, U, V, W, X, Y, u, i, v, w, l, Z, aa, ab, f, x int32
	var y, ac, ad, d int32
	var ae int64
	n = 0
	z = m.G0
	e = z - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = n
	g = -1
	if l2 == n {
		d = g
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	if c == 0 {
		d = g
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if j != 0 {
		goto f
	}
g:
	J = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	p = 0
	m.StepsLeft = b - 1
	Fn5742(m, l0, 2, J, p, p)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if q == 0 {
		d = g
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if r == 0 {
		d = g
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	m.T0[r].(func(*base.Module, int32, int32))(m, L, q)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	d = g
b:
	m.G0 = e + 16
	m.StepsLeft = b
	return d
h:
	switch k - 1 {
	case 0:
		goto i
	case 1:
		goto j
	default:
	}
	P = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	m.StepsLeft = b - 1
	Fn5742(m, l0, 3, P, l1, 1)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	f = g
c:
	x = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if x == 0 {
		d = f
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if y == 0 {
		d = f
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	m.T0[y].(func(*base.Module, int32, int32))(m, ac, x)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	d = f
	goto b
f:
	o = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	if o == 0 {
		goto d
	}
	A = *(*int32)(unsafe.Add(a, uint32(o)))
	if A != 6 {
		goto d
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+4))
	C = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	m.StepsLeft = b - 1
	D = m.T0[j].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, B, C, l1, e+12, l3)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	k = D
k:
	if 0 <= k {
		goto h
	}
	goto g
d:
	F = *(*int32)(unsafe.Add(a, uint32(c)+4))
	G = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	m.StepsLeft = b - 1
	H = m.T0[j].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, F, G, l1, 0, l3)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I == 0 {
		k = H
		goto k
	}
a:
	m.StepsLeft = b
	return 0
i:
	s = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	if s == 0 {
		goto e
	}
	h = s
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	R = *(*int32)(unsafe.Add(a, uint32(h)))
	if R != 6 {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if t != 0 {
		goto m
	}
	i = 0
n:
	if i == 0 {
		goto o
	}
p:
	if i != 0 {
		f = i
		goto c
	}
e:
	w = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	if w == 0 {
		goto q
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	ae = *(*int64)(unsafe.Add(a, uint32(l)+20))
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = l1
	m.StepsLeft = b - 1
	Z = Fn5780(m, l0, w)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	*(*int64)(unsafe.Add(a, uint32(ab)+20)) = ae
	f = Z
	goto c
j:
	m.StepsLeft = b - 1
	Fn5742(m, l0, 4, l1, 0, 1)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	f = 2
	goto c
m:
	S = *(*int32)(unsafe.Add(a, uint32(c)+4))
	T = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	U = *(*int32)(unsafe.Add(a, uint32(h)+8))
	V = *(*int32)(unsafe.Add(a, uint32(h)+16))
	W = *(*int32)(unsafe.Add(a, uint32(e)+12))
	m.StepsLeft = b - 1
	X = m.T0[t].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, S, T, U, V, l1, W)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X != 0 {
		goto r
	}
	u = 0
s:
	i = u
	goto n
r:
	u = -1
	goto s
o:
	v = *(*int32)(unsafe.Add(a, uint32(h)+32))
	if v != 0 {
		h = v
		goto l
	}
	goto p
q:
	f = 0
	goto c
}
func Fn6136(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var as, cE, j, L, at, cF, cG, cH, bk, cI, cJ, cK, cL, t, cM, bl int32
	var f, bm, N, au, O, P, bn, cN, cO, cP, cQ, cR, cS, u, cT, cU int32
	var cV, cW, cX, g, e, k, cY, bo, Q, bp, cZ, c0, bq, R, n, br int32
	var av, c1, c2, c3, c4, c5, d, c6, bs, h, bt, S, T, aw, U, bu int32
	var c7, c8, c9, da, db, dc, V, dd, de, df, bv, i, bw, W, X, ax int32
	var Y, bx, dg, dh, di, dj, dk, dl, Z, aa, dm, dn, c, do, by, ay int32
	var az, bz, dp, bA, ab, bB, bC, bD, dq, dr, ds, dt, aA, bE, aB, z int32
	var ac, aC, A, ad, aD, bF, aE, bG, q, v, bH, bI, du, aF, bJ, B int32
	var ae, bK, C, aG, dv, aH, bL, af, aI, w, dw, dx, dy, ag, D, aJ int32
	var bM, bN, E, x, ah, ai, bO, dz, bP, aK, aL, bQ, dA, bR, aj, bS int32
	var aM, aN, bT, dB, bU, ak, dC, bV, aO, aP, bW, dD, bX, al, dE, am int32
	var bY, dF, dG, bZ, aQ, b0, aR, dH, dI, dJ, aS, dK, dL, b1, aT, b2 int32
	var aU, dM, dN, dO, an, dP, b3, aV, b4, aW, aX, aY, b5, dQ, b6, F int32
	var b7, aZ, dR, b8, b9, ca, cb, a0, dS, a1, dT, cc, ao, cd, a2, a3 int32
	var dU, ce, a4, dV, dW, dX, r, s, G, H, dY, dZ, d0, d1, d2, d3 int32
	var ap, a5, cf, cg, d4, ch, l, a6, ci, I, a7, a8, a9, ba, cj, d5 int32
	var d6, d7, d8, d9, aq, ea, ck, cl, y, bb, eb, ec, ar, ed, bc, cm int32
	var cn, co, cp, ee, cq, ef, bd, cr, eg, eh, ei, ej, ek, cs, be, ct int32
	var bf, cu, el, em, cv, cw, en, o, p, cx, bg, eo, cy, ep, bh, cz int32
	var cA, eq, er, cB, es, et, cC, bi, cD, bj, eu, ev, ew, J, ex, K int32
	_, _, _, _, _, _, _, _, _, _, _, _, _ = cK, cQ, cW, c4, da, dj, dI, dN, d1, d8, ei, el, ev
	as = 0
	cE = m.G0
	j = cE - 48
	m.G0 = j
	L = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	at = *(*int32)(unsafe.Add(a, uint32(L)+16))
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	if cF != 60 {
		K = as
		goto f
	}
	cG = *(*int32)(unsafe.Add(a, uint32(l0)+304))
	cH = *(*int32)(unsafe.Add(a, uint32(l0)+300))
	bk = 1
	*(*int32)(unsafe.Add(a, uint32(L)+16)) = at + bk
	cI = *(*int32)(unsafe.Add(a, uint32(L)+32))
	*(*int32)(unsafe.Add(a, uint32(L)+32)) = cI + bk
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(at)+1)))
	if cJ == 0 {
		goto L
	}
M:
	m.StepsLeft = b - 1
	t = Fn6098(m, l0)
	a = m.M
	b = m.StepsLeft
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	if t != 0 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = 8970776
	J = 0
	m.StepsLeft = b - 1
	Fn6051(m, l0, 1, 68, 3, J, J, J, J, 8515931, j)
	a = m.M
	b = m.StepsLeft
	ex = m.ExcPending
	if ex != 0 {
		goto a
	}
	K = J
f:
	m.G0 = j + 48
	m.StepsLeft = b
	return K
L:
	m.StepsLeft = b - 1
	cK = Fn6056(m, l0)
	a = m.M
	b = m.StepsLeft
	cL = m.ExcPending
	if cL == 0 {
		goto M
	}
a:
	m.StepsLeft = b
	return 0
N:
	bl = as
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	bm = *(*int32)(unsafe.Add(a, uint32(f)+16))
	N = bm
	au = bm
	O = bl
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if P == 32 {
		goto j
	}
	if 2 <= uint32((P-9)&255) {
		goto Q
	}
	if P != 10 {
		goto j
	}
	bn = 1
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = bn
	cN = *(*int32)(unsafe.Add(a, uint32(f)+28))
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = cN + bn
R:
	cC = O + 1
	if cC < O {
		goto S
	}
	bi = cC
T:
	cD = 1
	bj = N + cD
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(bj))))
	if eu != 0 {
		N = bj
		au = au + cD
		O = bi
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = bj
	m.StepsLeft = b - 1
	ev = Fn6056(m, l0)
	a = m.M
	b = m.StepsLeft
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
	bl = bi
	goto O
j:
	et = *(*int32)(unsafe.Add(a, uint32(f)+32))
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = et + 1
	goto R
U:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = N
	if O < 5 {
		u = f
		goto k
	}
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(f)+52)))
	if cO&64 != 0 {
		u = f
		goto k
	}
	cP = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if 249 < cP-au {
		u = f
		goto k
	}
	m.StepsLeft = b - 1
	cQ = Fn6056(m, l0)
	a = m.M
	b = m.StepsLeft
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	cS = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	u = cS
k:
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(u)+52)))
	if cT&64 != 0 {
		goto D
	}
	cU = *(*int32)(unsafe.Add(a, uint32(u)+20))
	cV = *(*int32)(unsafe.Add(a, uint32(u)+16))
	if 249 < cU-cV {
		goto D
	}
	m.StepsLeft = b - 1
	cW = Fn6056(m, l0)
	a = m.M
	b = m.StepsLeft
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
D:
	g = cH
	e = as
	k = cG
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cY = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	bo = *(*int32)(unsafe.Add(a, uint32(cY)+16))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(bo))))
	bp = Q - 47
	if bp != 0 {
		goto V
	}
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(bo)+1)))
	if cZ != 62 {
		goto m
	}
	o = g
	p = e
c:
	cx = *(*int32)(unsafe.Add(a, uint32(l0)))
	if cx == 0 {
		goto n
	}
	bg = *(*int32)(unsafe.Add(a, uint32(cx)+56))
	if bg == 0 {
		goto n
	}
	eo = *(*int32)(unsafe.Add(a, uint32(l0)+212))
	if eo != 0 {
		goto n
	}
	cy = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if p <= 0 {
		goto W
	}
	m.StepsLeft = b - 1
	m.T0[bg].(func(*base.Module, int32, int32, int32))(m, cy, t, o)
	a = m.M
	b = m.StepsLeft
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
n:
	if base.B2i32(o == 0)|base.B2i32(p < 2) != 0 {
		K = t
		goto f
	}
	bh = o + 4
	cz = 1
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cA = *(*int32)(unsafe.Add(a, uint32(bh)))
	if cA != 0 {
		goto Y
	}
Z:
	cB = cz + 2
	if cB < p {
		bh = bh + 8
		cz = cB
		goto X
	}
	K = t
	goto f
Q:
	if P != 13 {
		goto U
	}
	goto j
m:
	c0 = *(*int32)(unsafe.Add(a, uint32(l0)+212))
	if 1 < c0 {
		o = g
		p = e
		goto c
	}
	bq = 0
	R = m.G0
	n = R + -64
	m.G0 = n
	br = j + 44
	*(*int32)(unsafe.Add(a, uint32(br))) = bq
	av = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(av)+52)))
	if c1&64 != 0 {
		goto E
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(av)+20))
	c3 = *(*int32)(unsafe.Add(a, uint32(av)+16))
	if 249 < c2-c3 {
		goto E
	}
	m.StepsLeft = b - 1
	c4 = Fn6056(m, l0)
	a = m.M
	b = m.StepsLeft
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
E:
	m.StepsLeft = b - 1
	d = Fn6098(m, l0)
	a = m.M
	b = m.StepsLeft
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	if d != 0 {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = 8971044
	an = 0
	m.StepsLeft = b - 1
	Fn6051(m, l0, 1, 68, 3, an, an, an, an, 8515931, n)
	a = m.M
	b = m.StepsLeft
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
F:
	m.G0 = n - -64
	if d == 0 {
		o = g
		p = e
		goto c
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(j)+44))
	if b3 == 0 {
		r = g
		s = e
		G = k
		goto G
	}
	if e <= 0 {
		goto H
	}
	aV = g
	b4 = 0
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	if aW == d {
		goto ac
	}
	if aW == 0 {
		goto ad
	}
	if d == 0 {
		goto ae
	}
	aX = aW
	aY = d
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(aX))))
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(aY))))
	if b5 != dQ {
		goto ag
	}
	b6 = 1
	if b5 != 0 {
		aX = aX + b6
		aY = aY + b6
		goto af
	}
	F = 1
g:
	if F == 0 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = d
	aZ = 0
	m.StepsLeft = b - 1
	Fn6051(m, l0, 1, 42, 3, d, aZ, aZ, aZ, 8973484, j+32)
	a = m.M
	b = m.StepsLeft
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
ai:
	dW = *(*int32)(unsafe.Add(a, _consts[36]))
	m.StepsLeft = b - 1
	m.T0[dW].(func(*base.Module, int32))(m, b3)
	a = m.M
	b = m.StepsLeft
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	r = g
	s = e
	G = k
G:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(H)+52)))
	if dY&64 != 0 {
		ap = H
		goto I
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(H)+20))
	d0 = *(*int32)(unsafe.Add(a, uint32(H)+16))
	if 249 < dZ-d0 {
		ap = H
		goto I
	}
	m.StepsLeft = b - 1
	d1 = Fn6056(m, l0)
	a = m.M
	b = m.StepsLeft
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	ap = d3
I:
	a5 = *(*int32)(unsafe.Add(a, uint32(ap)+16))
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(a5))))
	cg = cf - 47
	if cg != 0 {
		goto aj
	}
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(a5)+1)))
	if d4 == 62 {
		o = r
		p = s
		goto c
	}
ak:
	ch = 0
	l = ap
	a6 = a5
	ci = cf
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = ch
	a7 = a6
	a8 = a6
	a9 = ci
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ba = a9 & 255
	if ba == 32 {
		goto o
	}
	if 2 <= uint32((a9-9)&255) {
		goto an
	}
	if ba != 10 {
		goto o
	}
	cj = 1
	*(*int32)(unsafe.Add(a, uint32(l)+32)) = cj
	d5 = *(*int32)(unsafe.Add(a, uint32(l)+28))
	*(*int32)(unsafe.Add(a, uint32(l)+28)) = d5 + cj
ao:
	cs = I + 1
	if cs < I {
		goto ap
	}
	be = cs
aq:
	ct = 1
	bf = a8 + ct
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(bf))))
	if cu != 0 {
		I = be
		a7 = a7 + ct
		a8 = bf
		a9 = cu
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = bf
	m.StepsLeft = b - 1
	el = Fn6056(m, l0)
	a = m.M
	b = m.StepsLeft
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	cv = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	cw = *(*int32)(unsafe.Add(a, uint32(cv)+16))
	en = int32(*(*uint8)(unsafe.Add(a, uint32(cw))))
	ch = be
	l = cv
	a6 = cw
	ci = en
	goto al
ar:
	if base.B2i32(Q == 13)|base.B2i32(uint32((Q-9)&255) < 2) != 0 {
		goto m
	}
	if uint32(Q) < 32 {
		o = g
		p = e
		goto c
	}
	goto m
V:
	if bp != 15 {
		goto ar
	}
	o = g
	p = e
	goto c
aa:
	bs = bq
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	bt = *(*int32)(unsafe.Add(a, uint32(h)+16))
	S = bs
	T = bt
	aw = bt
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if U == 32 {
		goto p
	}
	if 2 <= uint32((U-9)&255) {
		goto au
	}
	if U != 10 {
		goto p
	}
	bu = 1
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = bu
	c7 = *(*int32)(unsafe.Add(a, uint32(h)+28))
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = c7 + bu
av:
	b1 = S + 1
	if b1 < S {
		goto aw
	}
	aT = b1
ax:
	b2 = 1
	aU = T + b2
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(aU))))
	if dM != 0 {
		S = aT
		T = aU
		aw = aw + b2
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = aU
	m.StepsLeft = b - 1
	dN = Fn6056(m, l0)
	a = m.M
	b = m.StepsLeft
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	bs = aT
	goto as
p:
	dL = *(*int32)(unsafe.Add(a, uint32(h)+32))
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = dL + 1
	goto av
ay:
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = T
	if S < 5 {
		V = h
		goto q
	}
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+52)))
	if c8&64 != 0 {
		V = h
		goto q
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if 249 < c9-aw {
		V = h
		goto q
	}
	m.StepsLeft = b - 1
	da = Fn6056(m, l0)
	a = m.M
	b = m.StepsLeft
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	dc = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	V = dc
q:
	dd = *(*int32)(unsafe.Add(a, uint32(V)+16))
	de = int32(*(*uint8)(unsafe.Add(a, uint32(dd))))
	if de == 61 {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(n)+48)) = d
	aS = 0
	m.StepsLeft = b - 1
	Fn6051(m, l0, 1, 41, 3, d, aS, aS, aS, 8963438, R+-16)
	a = m.M
	b = m.StepsLeft
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	goto F
au:
	if U != 13 {
		goto ay
	}
	goto p
az:
	m.StepsLeft = b - 1
	Fn6059(m, l0)
	a = m.M
	b = m.StepsLeft
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	bv = 0
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	bw = *(*int32)(unsafe.Add(a, uint32(i)+16))
	W = bv
	X = bw
	ax = bw
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if Y == 32 {
		goto r
	}
	if 2 <= uint32((Y-9)&255) {
		goto aC
	}
	if Y != 10 {
		goto r
	}
	bx = 1
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = bx
	dg = *(*int32)(unsafe.Add(a, uint32(i)+28))
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = dg + bx
aD:
	bZ = W + 1
	if bZ < W {
		goto aE
	}
	aQ = bZ
aF:
	b0 = 1
	aR = X + b0
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(aR))))
	if dH != 0 {
		W = aQ
		X = aR
		ax = ax + b0
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = aR
	m.StepsLeft = b - 1
	dI = Fn6056(m, l0)
	a = m.M
	b = m.StepsLeft
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	bv = aQ
	goto aA
r:
	dG = *(*int32)(unsafe.Add(a, uint32(i)+32))
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = dG + 1
	goto aD
aG:
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = X
	if W < 5 {
		Z = i
		goto s
	}
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(i)+52)))
	if dh&64 != 0 {
		Z = i
		goto s
	}
	di = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if 249 < di-ax {
		Z = i
		goto s
	}
	m.StepsLeft = b - 1
	dj = Fn6056(m, l0)
	a = m.M
	b = m.StepsLeft
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	dl = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	Z = dl
s:
	if Z != 0 {
		goto aH
	}
	c = 0
aI:
	do = *(*int32)(unsafe.Add(a, uint32(l0)+268))
	if do == 0 {
		goto t
	}
	by = 8631546
	if d == by {
		goto aJ
	}
	if d == 0 {
		goto aK
	}
	ay = d
	az = by
aL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(az))))
	if bz != dp {
		goto aM
	}
	bA = 1
	if bz != 0 {
		ay = ay + bA
		az = az + bA
		goto aL
	}
	ab = 1
u:
	if ab == 0 {
		goto t
	}
	bB = 0
	if c == bB {
		goto b
	}
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	switch bC - 73 {
	case 0:
		goto aN
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14:
		goto e
	case 15:
		goto aO
	default:
	}
	bD = bC - 105
	if bD == 0 {
		goto aP
	}
	if bD == 15 {
		goto aQ
	}
e:
	aB = bB
aR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = aB + 1
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(c+aB))))
	if uint32((ac&223-65)&255) < 26 {
		aB = z
		goto aR
	}
	aC = z - 1
	if 4 <= aC {
		goto aS
	}
	if aC < 2 {
		goto b
	}
	A = 1
	if ac == 0 {
		x = A
		goto d
	}
	if ac != 45 {
		goto b
	}
	ad = c + z
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	if uint32((aD-48)&255) < 10 {
		goto aT
	}
	if uint32((aD&223-65)&255) <= 25 {
		goto aU
	}
	q = ad
	v = aD
aV:
	bH = q - c
	bI = bH - z
	switch bI - 2 {
	case 0:
		ag = q
		D = v
		goto v
	default:
	case 2:
		C = q
		aG = v
		goto aW
	}
	if uint32(bI-5) < 4 {
		E = v
		goto w
	}
	if bH-3 != z {
		goto b
	}
	if v == 0 {
		x = A
		goto d
	}
	if v != 45 {
		goto b
	}
	du = int32(*(*uint8)(unsafe.Add(a, uint32(q)+1)))
	if uint32((du-48)&255) < 10 {
		goto aX
	}
	aF = 0
aY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bJ = 1
	B = aF + bJ
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(aF+q+bJ))))
	if uint32((ae&223-65)&255) < 26 {
		aF = B
		goto aY
	}
	bK = B + q
	if B == 3 {
		ag = bK
		D = ae
		goto v
	}
	if uint32(B-6) < 4 {
		E = ae
		goto w
	}
	if B != 5 {
		goto b
	}
	C = bK
	aG = ae
aW:
	if aG == 0 {
		x = A
		goto d
	}
	if aG != 45 {
		goto b
	}
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(C)+1)))
	if uint32((dv-48)&255) < 10 {
		goto aZ
	}
	aH = 0
a0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bL = 1
	af = aH + bL
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(aH+C+bL))))
	if uint32((aI&223-65)&255) < 26 {
		aH = af
		goto a0
	}
	if uint32(af-6) < 4 {
		E = aI
		goto w
	}
	if af != 3 {
		goto b
	}
	ag = af + C
	D = aI
v:
	if D == 0 {
		x = A
		goto d
	}
	if D != 45 {
		goto b
	}
	aJ = A
a1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bM = aJ + 1
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(ag+aJ))))
	if uint32((bN&223-65)&255) < 26 {
		aJ = bM
		goto a1
	}
	if uint32(bM-11) < 4294967292 {
		x = 0
		goto d
	}
	E = bN
w:
	ah = base.B2i32(E == 0) | base.B2i32(E == 45)
x:
	if ah != 0 {
		goto t
	}
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(n)+36)) = ai
	*(*int32)(unsafe.Add(a, uint32(n)+32)) = c
	bO = 1
	m.StepsLeft = b - 1
	Fn6051(m, l0, bO, 98, bO, c, ai, ai, ai, 8965259, R+-32)
	a = m.M
	b = m.StepsLeft
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
t:
	bP = 8706468
	if d == bP {
		goto a2
	}
	if d == 0 {
		goto a3
	}
	aK = d
	aL = bP
a4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(aK))))
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(aL))))
	if bQ != dA {
		goto a5
	}
	bR = 1
	if bQ != 0 {
		aK = aK + bR
		aL = aL + bR
		goto a4
	}
	aj = 1
y:
	if aj == 0 {
		goto z
	}
	bS = 8444405
	if c == bS {
		goto a6
	}
	if c == 0 {
		goto a7
	}
	aM = c
	aN = bS
a8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(aM))))
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(aN))))
	if bT != dB {
		goto a9
	}
	bU = 1
	if bT != 0 {
		aM = aM + bU
		aN = aN + bU
		goto a8
	}
	ak = 1
A:
	if ak != 0 {
		goto ba
	}
	bV = 8637993
	if c == bV {
		goto bb
	}
	if c == 0 {
		goto bc
	}
	aO = c
	aP = bV
bd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(aO))))
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(aP))))
	if bW != dD {
		goto be
	}
	bX = 1
	if bW != 0 {
		aO = aO + bX
		aP = aP + bX
		goto bd
	}
	al = 1
B:
	if al != 0 {
		goto bf
	}
	am = 0
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = am
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = c
	bY = 1
	m.StepsLeft = b - 1
	Fn6051(m, l0, bY, 102, bY, c, am, am, am, 8973128, R+-48)
	a = m.M
	b = m.StepsLeft
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
z:
	*(*int32)(unsafe.Add(a, uint32(br))) = c
	goto F
aC:
	if Y != 13 {
		goto aG
	}
	goto r
aH:
	aa = 0
	m.StepsLeft = b - 1
	dm = Fn6113(m, l0, aa, aa, aa, aa)
	a = m.M
	b = m.StepsLeft
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	c = dm
	goto aI
aJ:
	ab = 1
	goto u
aK:
	ab = 0
	goto u
aM:
	ab = 0
	goto u
d:
	ah = x
	goto x
b:
	x = 0
	goto d
h:
	aA = c + 2
bg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(aA))))
	if uint32((bE&223-65)&255) < 26 {
		aA = aA + 1
		goto bg
	}
	ah = base.B2i32(bE == 0)
	goto x
aP:
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if dt != 45 {
		goto e
	}
	goto h
aO:
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if ds == 45 {
		goto h
	}
	goto e
aQ:
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if dr != 45 {
		goto e
	}
	goto h
aN:
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if dq != 45 {
		goto e
	}
	goto h
aS:
	ah = base.B2i32(ac == 0) & base.B2i32(uint32(aC) < 9)
	goto x
C:
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(w)+1)))
	if 9 < uint32((dw-48)&255) {
		goto b
	}
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(w)+2)))
	if 9 < uint32((dx-48)&255) {
		goto b
	}
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(w)+3)))
	ag = w + 3
	D = dy
	goto v
aT:
	w = ad
	goto C
aU:
	bF = ad
bh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aE = bF + 1
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(aE))))
	if uint32((bG&223-65)&255) < 26 {
		bF = aE
		goto bh
	}
	q = aE
	v = bG
	goto aV
aX:
	w = q + 1
	goto C
aZ:
	w = C + 1
	goto C
a2:
	aj = 1
	goto y
a3:
	aj = 0
	goto y
a5:
	aj = 0
	goto y
a6:
	ak = 1
	goto A
a7:
	ak = 0
	goto A
a9:
	ak = 0
	goto A
ba:
	dC = *(*int32)(unsafe.Add(a, uint32(l0)+232))
	*(*int32)(unsafe.Add(a, uint32(dC))) = 0
	goto z
bb:
	al = 1
	goto B
bc:
	al = 0
	goto B
be:
	al = 0
	goto B
bf:
	dE = *(*int32)(unsafe.Add(a, uint32(l0)+232))
	*(*int32)(unsafe.Add(a, uint32(dE))) = 1
	goto z
aE:
	aQ = 2147483647
	goto aF
aw:
	aT = 2147483647
	goto ax
H:
	if k < e+4 {
		goto bi
	}
	ao = g
	cd = k
bj:
	a2 = 2
	a3 = ao + e<<(uint(a2)%32)
	*(*int32)(unsafe.Add(a, uint32(a3))) = d
	dU = *(*int32)(unsafe.Add(a, uint32(j)+44))
	ce = e + a2
	a4 = 0
	*(*int32)(unsafe.Add(a, uint32(ao+ce<<(uint(a2)%32)))) = a4
	*(*int32)(unsafe.Add(a, uint32(a3+4))) = dU
	*(*int32)(unsafe.Add(a, uint32(a3+12))) = a4
	*(*int32)(unsafe.Add(a, uint32(j)+44)) = a4
	r = ao
	s = ce
	G = cd
	goto G
ac:
	F = 1
	goto g
ad:
	F = 0
	goto g
ae:
	F = 0
	goto g
ag:
	F = 0
	goto g
ah:
	b7 = b4 + 2
	if b7 < e {
		aV = aV + 8
		b4 = b7
		goto ab
	}
	goto H
J:
	m.StepsLeft = b - 1
	Fn6049(m, l0)
	a = m.M
	b = m.StepsLeft
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	goto ai
bi:
	if k <= 0 {
		goto bk
	}
	if 99999999 < uint32(k) {
		goto J
	}
	b8 = 100000000
	b9 = 1
	ca = int32(uint32(k+b9) >> (uint(b9) % 32))
	if uint32(b8-ca) < uint32(k) {
		goto bl
	}
	cb = ca + k
bm:
	a0 = cb
bn:
	dS = *(*int32)(unsafe.Add(a, _consts[34]))
	m.StepsLeft = b - 1
	a1 = m.T0[dS].(func(*base.Module, int32, int32) int32)(m, g, a0<<3)
	a = m.M
	b = m.StepsLeft
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	if a1 == 0 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+300)) = a1
	cc = a0 << 1
	*(*int32)(unsafe.Add(a, uint32(l0)+304)) = cc
	ao = a1
	cd = cc
	goto bj
bk:
	a0 = 11
	goto bn
bl:
	cb = b8
	goto bm
aj:
	if cg != 15 {
		goto ak
	}
	o = r
	p = s
	goto c
o:
	ek = *(*int32)(unsafe.Add(a, uint32(l)+32))
	*(*int32)(unsafe.Add(a, uint32(l)+32)) = ek + 1
	goto ao
bo:
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = a8
	if 5 <= I {
		goto bp
	}
	if I != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = 8965570
	aq = 0
	m.StepsLeft = b - 1
	Fn6051(m, l0, 1, 65, 3, aq, aq, aq, aq, 8515931, j+16)
	a = m.M
	b = m.StepsLeft
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
i:
	ck = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	cl = *(*int32)(unsafe.Add(a, uint32(ck)+52))
	if cl&64 != 0 {
		goto bq
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	bb = *(*int32)(unsafe.Add(a, uint32(y)))
	if bb == 0 {
		goto K
	}
	eb = *(*int32)(unsafe.Add(a, uint32(y)+16))
	ec = *(*int32)(unsafe.Add(a, uint32(y)+12))
	ar = eb - ec
	if uint32(ar) < 81 {
		goto K
	}
	ed = *(*int32)(unsafe.Add(a, uint32(bb)+16))
	m.StepsLeft = b - 1
	bc = Fn5163(m, ed, ar-80)
	a = m.M
	b = m.StepsLeft
	if bc != 0 {
		goto br
	}
	cp = ar
bs:
	ee = *(*int32)(unsafe.Add(a, uint32(bb)+16))
	m.StepsLeft = b - 1
	Fn5175(m, ee, y, cp)
	a = m.M
	b = m.StepsLeft
K:
	cq = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	ef = *(*int32)(unsafe.Add(a, uint32(cq)+52))
	bd = cq
	cr = ef
bt:
	if cr&64 != 0 {
		g = r
		e = s
		k = G
		goto l
	}
	eg = *(*int32)(unsafe.Add(a, uint32(bd)+20))
	eh = *(*int32)(unsafe.Add(a, uint32(bd)+16))
	if 249 < eg-eh {
		g = r
		e = s
		k = G
		goto l
	}
	m.StepsLeft = b - 1
	ei = Fn6056(m, l0)
	a = m.M
	b = m.StepsLeft
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	g = r
	e = s
	k = G
	goto l
an:
	if ba != 13 {
		goto bo
	}
	goto o
bp:
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(l)+52)))
	if d6&64 != 0 {
		goto i
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if 249 < d7-a7 {
		goto i
	}
	m.StepsLeft = b - 1
	d8 = Fn6056(m, l0)
	a = m.M
	b = m.StepsLeft
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	goto i
bq:
	bd = ck
	cr = cl
	goto bt
br:
	cm = *(*int32)(unsafe.Add(a, uint32(y)+36))
	cn = cm + bc
	if uint32(cn) < uint32(cm) {
		goto bu
	}
	co = cn
bv:
	*(*int32)(unsafe.Add(a, uint32(y)+36)) = co
	cp = ar - bc
	goto bs
bu:
	co = -1
	goto bv
ap:
	be = 2147483647
	goto aq
W:
	m.StepsLeft = b - 1
	m.T0[bg].(func(*base.Module, int32, int32, int32))(m, cy, t, 0)
	a = m.M
	b = m.StepsLeft
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	K = t
	goto f
Y:
	eq = *(*int32)(unsafe.Add(a, _consts[36]))
	m.StepsLeft = b - 1
	m.T0[eq].(func(*base.Module, int32))(m, cA)
	a = m.M
	b = m.StepsLeft
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	goto Z
S:
	bi = 2147483647
	goto T
}
func Fn6142(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var O, f, c, bG, P, am, Q, bH, bI, r, bJ, bK, bL, bM, k, bN int32
	var bO, bP, bQ, R, bR, bS, bT, S, an, ao, ap, d, bU, aq, bV, ar int32
	var T, bW, bX, U, bY, bZ, b0, as, V, at, au, b1, av, W, b2, b3 int32
	var X, b4, b5, b6, aw, Y, ax, ay, b7, b8, Z, b9, ca, cb, cc, cd int32
	var g, s, az, aA, aB, aa, aC, aD, aE, aF, l, ce, i, cf, cg, ab int32
	var aG, ch, ci, cj, ck, h, j, cl, aH, cm, aI, cn, co, cp, cq, t int32
	var cr, aJ, cs, ct, cu, aK, cv, cw, cx, u, aL, aM, aN, cy, aO, v int32
	var aP, aQ, ac, aR, aS, ad, aT, aU, aV, w, cz, aW, x, ae, aX, cA int32
	var aY, aZ, y, a0, af, a1, n, a2, o, a3, a4, a5, cB, z, A, cC int32
	var a6, B, a7, a8, ag, a9, ba, cD, cE, C, cF, cG, cH, cI, cJ, bb int32
	var cK, cL, cM, cN, D, cO, cP, ah, cQ, E, bc, bd, be, cR, bf, F int32
	var bg, bh, bi, cS, bj, G, bk, bl, ai, bm, bn, bo, bp, bq, H, cT int32
	var br, I, aj, bs, cU, bt, bu, J, bv, ak, bw, p, bx, q, by, bz int32
	var bA, cV, K, L, cW, bB, N, bC, bD, al, bE, bF, cX, e int32
	_, _, _, _ = cp, cC, cM, cW
	O = 0
	f = m.G0
	c = f + -64
	m.G0 = c
	bG = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = O
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = O
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = O
	P = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	if bG&524288 != 0 {
		goto k
	}
	am = 256
l:
	if am < P {
		goto m
	}
	bI = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if bI != 0 {
		goto n
	}
o:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+236))
	if k == 0 {
		goto p
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+240))
	bU = *(*int32)(unsafe.Add(a, uint32(l0)+232))
	aq = *(*int32)(unsafe.Add(a, uint32(bU)))
	if aq == -2 {
		goto q
	}
	if k < d {
		goto r
	}
	if d <= 0 {
		goto s
	}
	if 536870911 < uint32(d) {
		goto g
	}
	av = 1
	W = int32(uint32(d+av)>>(uint(av)%32)) + d
t:
	b2 = *(*int32)(unsafe.Add(a, uint32(l0)+244))
	b3 = *(*int32)(unsafe.Add(a, _consts[34]))
	m.StepsLeft = b - 1
	X = m.T0[b3].(func(*base.Module, int32, int32) int32)(m, b2, W<<2)
	a = m.M
	b = m.StepsLeft
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	if X == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+240)) = W
	*(*int32)(unsafe.Add(a, uint32(l0)+244)) = X
	b6 = *(*int32)(unsafe.Add(a, uint32(l0)+236))
	aw = b6
	Y = X
v:
	ax = 2
	*(*int32)(unsafe.Add(a, uint32(Y+aw<<(uint(ax)%32)))) = aq
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+236))
	*(*int32)(unsafe.Add(a, uint32(l0)+236)) = ay + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+232)) = Y + ay<<(uint(ax)%32)
d:
	b8 = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	Z = *(*int32)(unsafe.Add(a, uint32(b8)+28))
	b9 = *(*int32)(unsafe.Add(a, uint32(l0)+324))
	if b9 != 0 {
		goto w
	}
	m.StepsLeft = b - 1
	cc = Fn6136(m, l0)
	a = m.M
	b = m.StepsLeft
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	g = cc
x:
	if g == 0 {
		goto y
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c)+60))
	aF = *(*int32)(unsafe.Add(a, uint32(c)+56))
	l = *(*int32)(unsafe.Add(a, uint32(c)+32))
	m.StepsLeft = b - 1
	Fn6144(m, l0, g, aE, aF, Z, l)
	a = m.M
	b = m.StepsLeft
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	cf = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if cf == 0 {
		goto e
	}
	cg = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if cg == 0 {
		goto e
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aG = 0
	if base.B2i32(ab == aG)|base.B2i32(i == aG) != 0 {
		goto e
	}
	ch = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	if i != ch {
		goto e
	}
	m.StepsLeft = b - 1
	ci = Fn5411(m, l0+108, ab)
	a = m.M
	b = m.StepsLeft
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	ck = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = ci & ck
e:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	j = *(*int32)(unsafe.Add(a, uint32(h)+16))
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	aH = cl - 47
	if aH != 0 {
		goto z
	}
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	if cm != 62 {
		goto h
	}
	aI = 2
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = j + aI
	cn = *(*int32)(unsafe.Add(a, uint32(h)+32))
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = cn + aI
	co = int32(*(*uint8)(unsafe.Add(a, uint32(j)+2)))
	if co == 0 {
		goto A
	}
B:
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	cr = *(*int32)(unsafe.Add(a, uint32(l0)+324))
	if cr != 0 {
		goto C
	}
	if t == 0 {
		goto b
	}
	aK = *(*int32)(unsafe.Add(a, uint32(t)+60))
	if aK == 0 {
		goto b
	}
	cv = *(*int32)(unsafe.Add(a, uint32(l0)+212))
	if cv != 0 {
		goto b
	}
	cw = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	m.T0[aK].(func(*base.Module, int32, int32))(m, cw, g)
	a = m.M
	b = m.StepsLeft
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
b:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	if 0 < u {
		goto D
	}
E:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+236))
	if 0 < v {
		goto F
	}
G:
	ad = 1
	if 0 < l {
		goto H
	}
I:
	if i == 0 {
		e = ad
		goto c
	}
	cE = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if cE == 0 {
		e = ad
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = i
	C = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	cF = *(*int32)(unsafe.Add(a, uint32(C)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = cF
	cG = *(*int32)(unsafe.Add(a, uint32(C)+36))
	cH = *(*int32)(unsafe.Add(a, uint32(C)+16))
	cI = *(*int32)(unsafe.Add(a, uint32(C)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = cG + cH - cI
	m.StepsLeft = b - 1
	Fn6084(m, l0, f+-28)
	a = m.M
	b = m.StepsLeft
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	e = ad
c:
	m.G0 = c - -64
	m.StepsLeft = b
	return e
f:
	e = -1
	goto c
k:
	am = 2048
	goto l
m:
	*(*int32)(unsafe.Add(a, uint32(c))) = P
	Q = 0
	m.StepsLeft = b - 1
	Fn6051(m, l0, 1, 114, 3, Q, Q, Q, P, 8966374, c)
	a = m.M
	b = m.StepsLeft
	bH = m.ExcPending
	if bH == 0 {
		goto f
	}
a:
	m.StepsLeft = b
	return 0
n:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	bJ = *(*int32)(unsafe.Add(a, uint32(r)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = bJ
	bK = *(*int32)(unsafe.Add(a, uint32(r)+36))
	bL = *(*int32)(unsafe.Add(a, uint32(r)+16))
	bM = *(*int32)(unsafe.Add(a, uint32(r)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = bK + bL - bM
	goto o
p:
	bN = *(*int32)(unsafe.Add(a, uint32(l0)+240))
	if 0 < bN {
		goto J
	}
	bP = *(*int32)(unsafe.Add(a, uint32(l0)+244))
	bQ = *(*int32)(unsafe.Add(a, _consts[34]))
	m.StepsLeft = b - 1
	R = m.T0[bQ].(func(*base.Module, int32, int32) int32)(m, bP, 40)
	a = m.M
	b = m.StepsLeft
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	if R == 0 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+240)) = 10
	*(*int32)(unsafe.Add(a, uint32(l0)+244)) = R
	bT = *(*int32)(unsafe.Add(a, uint32(l0)+236))
	S = R
	an = bT
L:
	ao = 2
	*(*int32)(unsafe.Add(a, uint32(an<<(uint(ao)%32)+S))) = -1
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+236))
	*(*int32)(unsafe.Add(a, uint32(l0)+236)) = ap + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+232)) = S + ap<<(uint(ao)%32)
	goto d
J:
	bO = *(*int32)(unsafe.Add(a, uint32(l0)+244))
	S = bO
	an = 0
	goto L
K:
	m.StepsLeft = b - 1
	Fn6049(m, l0)
	a = m.M
	b = m.StepsLeft
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	goto d
g:
	m.StepsLeft = b - 1
	Fn6049(m, l0)
	a = m.M
	b = m.StepsLeft
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	goto d
q:
	if k < d {
		goto M
	}
	if d <= 0 {
		goto N
	}
	if 536870911 < uint32(d) {
		goto g
	}
	ar = 1
	T = int32(uint32(d+ar)>>(uint(ar)%32)) + d
O:
	bW = *(*int32)(unsafe.Add(a, uint32(l0)+244))
	bX = *(*int32)(unsafe.Add(a, _consts[34]))
	m.StepsLeft = b - 1
	U = m.T0[bX].(func(*base.Module, int32, int32) int32)(m, bW, T<<2)
	a = m.M
	b = m.StepsLeft
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	if U == 0 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+240)) = T
	*(*int32)(unsafe.Add(a, uint32(l0)+244)) = U
	b0 = *(*int32)(unsafe.Add(a, uint32(l0)+236))
	as = b0
	V = U
Q:
	at = 2
	*(*int32)(unsafe.Add(a, uint32(V+as<<(uint(at)%32)))) = -1
	au = *(*int32)(unsafe.Add(a, uint32(l0)+236))
	*(*int32)(unsafe.Add(a, uint32(l0)+236)) = au + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+232)) = V + au<<(uint(at)%32)
	goto d
M:
	bV = *(*int32)(unsafe.Add(a, uint32(l0)+244))
	as = k
	V = bV
	goto Q
N:
	T = 10
	goto O
P:
	m.StepsLeft = b - 1
	Fn6049(m, l0)
	a = m.M
	b = m.StepsLeft
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	goto d
r:
	b1 = *(*int32)(unsafe.Add(a, uint32(l0)+244))
	aw = k
	Y = b1
	goto v
s:
	W = 10
	goto t
u:
	m.StepsLeft = b - 1
	Fn6049(m, l0)
	a = m.M
	b = m.StepsLeft
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	goto d
w:
	m.StepsLeft = b - 1
	ca = Fn6143(m, l0, f+-4, f+-8, f+-32)
	a = m.M
	b = m.StepsLeft
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	g = ca
	goto x
y:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+236))
	if s <= 0 {
		goto f
	}
	az = -1
	aA = 1
	aB = s - aA
	*(*int32)(unsafe.Add(a, uint32(l0)+236)) = aB
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+244))
	aC = 2
	*(*int32)(unsafe.Add(a, uint32(aa+aB<<(uint(aC)%32)))) = az
	if s == aA {
		goto R
	}
	aD = aa + s<<(uint(aC)%32) - 8
S:
	*(*int32)(unsafe.Add(a, uint32(l0)+232)) = aD
	e = az
	goto c
R:
	aD = aa
	goto S
h:
	ah = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ah
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = Z
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = g
	m.StepsLeft = b - 1
	Fn6051(m, l0, 1, 73, 3, g, ah, ah, Z, 8974360, f+-48)
	a = m.M
	b = m.StepsLeft
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if 0 < E {
		goto T
	}
U:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	if 0 < F {
		goto V
	}
W:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+236))
	if 0 < G {
		goto X
	}
Y:
	if l <= 0 {
		goto f
	}
	bo = *(*int32)(unsafe.Add(a, uint32(l0)+328))
	bp = bo - l
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+484))
	cT = *(*int32)(unsafe.Add(a, uint32(H)))
	br = bo
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = br - 1
	aj = cT + I*20
	bs = *(*int32)(unsafe.Add(a, uint32(bq+I<<3)))
	if bs == 0 {
		goto aa
	}
	bt = *(*int32)(unsafe.Add(a, uint32(H)+12))
	bu = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	J = *(*int32)(unsafe.Add(a, uint32(H)+4))
	bv = bu & (J - 1)
	ak = bt + bv<<3
	bw = *(*int32)(unsafe.Add(a, uint32(ak)))
	if bw == 0 {
		goto ab
	}
	p = ak
	bx = bv
	q = 0
	by = bw
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bz = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if bz == 2147483647 {
		goto ad
	}
	if by != bu {
		K = q
		goto i
	}
	cV = *(*int32)(unsafe.Add(a, uint32(bq+bz<<3)))
	if cV == bs {
		bF = p
		goto ae
	}
	K = q
i:
	L = bx + 1
	cW = base.B2i32(L == J)
	if L == J {
		goto af
	}
	bB = L
ag:
	if L == J {
		goto ah
	}
	N = p + 8
ai:
	bC = *(*int32)(unsafe.Add(a, uint32(N)))
	if bC != 0 {
		p = N
		bx = bB
		q = K
		by = bC
		goto ac
	}
	bD = N
	al = K
aj:
	if al != 0 {
		goto ak
	}
	bE = bD
al:
	bF = bE
ae:
	cX = *(*int32)(unsafe.Add(a, uint32(aj)+16))
	*(*int32)(unsafe.Add(a, uint32(bF)+4)) = cX
am:
	if bp < I {
		br = I
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+328)) = bp
	goto f
an:
	bb = 1
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = j + bb
	cK = *(*int32)(unsafe.Add(a, uint32(h)+32))
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = cK + bb
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	if cL == 0 {
		goto ao
	}
ap:
	D = 0
	if i == D {
		e = D
		goto c
	}
	cO = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if cO == 0 {
		e = D
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = i
	m.StepsLeft = b - 1
	Fn6084(m, l0, f+-28)
	a = m.M
	b = m.StepsLeft
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	e = D
	goto c
z:
	if aH == 15 {
		goto an
	}
	goto h
A:
	m.StepsLeft = b - 1
	cp = Fn6056(m, l0)
	a = m.M
	b = m.StepsLeft
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	goto B
C:
	if t == 0 {
		goto b
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(t)+120))
	if aJ == 0 {
		goto b
	}
	cs = *(*int32)(unsafe.Add(a, uint32(l0)+212))
	if cs != 0 {
		goto b
	}
	ct = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	m.T0[aJ].(func(*base.Module, int32, int32, int32, int32))(m, ct, g, aE, aF)
	a = m.M
	b = m.StepsLeft
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	goto b
D:
	aL = 1
	aM = u - aL
	*(*int32)(unsafe.Add(a, uint32(l0)+188)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+196))
	if u != aL {
		goto aq
	}
	aO = 0
ar:
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = aO
	*(*int32)(unsafe.Add(a, uint32(aN+aM<<2))) = 0
	goto E
aq:
	cy = *(*int32)(unsafe.Add(a, uint32(aN+u<<2-8)))
	aO = cy
	goto ar
F:
	aP = 1
	aQ = v - aP
	*(*int32)(unsafe.Add(a, uint32(l0)+236)) = aQ
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+244))
	aR = 2
	*(*int32)(unsafe.Add(a, uint32(ac+aQ<<(uint(aR)%32)))) = -1
	if v == aP {
		goto as
	}
	aS = ac + v<<(uint(aR)%32) - 8
at:
	*(*int32)(unsafe.Add(a, uint32(l0)+232)) = aS
	goto G
as:
	aS = ac
	goto at
H:
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+328))
	aU = aT - l
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+484))
	cz = *(*int32)(unsafe.Add(a, uint32(w)))
	aW = aT
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = aW - 1
	ae = cz + x*20
	aX = *(*int32)(unsafe.Add(a, uint32(aV+x<<3)))
	if aX == 0 {
		goto av
	}
	aY = *(*int32)(unsafe.Add(a, uint32(w)+12))
	aZ = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	y = *(*int32)(unsafe.Add(a, uint32(w)+4))
	a0 = aZ & (y - 1)
	af = aY + a0<<3
	a1 = *(*int32)(unsafe.Add(a, uint32(af)))
	if a1 == 0 {
		goto aw
	}
	n = af
	a2 = a0
	o = 0
	a3 = a1
ax:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if a4 == 2147483647 {
		goto ay
	}
	if a3 != aZ {
		z = o
		goto j
	}
	cB = *(*int32)(unsafe.Add(a, uint32(aV+a4<<3)))
	if cB == aX {
		ba = n
		goto az
	}
	z = o
j:
	A = a2 + 1
	cC = base.B2i32(A == y)
	if A == y {
		goto aA
	}
	a6 = A
aB:
	if A == y {
		goto aC
	}
	B = n + 8
aD:
	a7 = *(*int32)(unsafe.Add(a, uint32(B)))
	if a7 != 0 {
		n = B
		a2 = a6
		o = z
		a3 = a7
		goto ax
	}
	a8 = B
	ag = z
aE:
	if ag != 0 {
		goto aF
	}
	a9 = a8
aG:
	ba = a9
az:
	cD = *(*int32)(unsafe.Add(a, uint32(ae)+16))
	*(*int32)(unsafe.Add(a, uint32(ba)+4)) = cD
aH:
	if aU < x {
		aW = x
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+328)) = aU
	goto I
av:
	cA = *(*int32)(unsafe.Add(a, uint32(ae)+16))
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = cA
	goto aH
aw:
	a8 = af
	ag = 0
	goto aE
ay:
	if o != 0 {
		goto aI
	}
	a5 = n
aJ:
	z = a5
	goto j
aI:
	a5 = o
	goto aJ
aA:
	a6 = 0
	goto aB
aC:
	B = aY
	goto aD
aF:
	a9 = ag
	goto aG
ao:
	m.StepsLeft = b - 1
	cM = Fn6056(m, l0)
	a = m.M
	b = m.StepsLeft
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	goto ap
T:
	bc = 1
	bd = E - bc
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = bd
	be = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if E != bc {
		goto aK
	}
	bf = 0
aL:
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = bf
	*(*int32)(unsafe.Add(a, uint32(be+bd<<2))) = 0
	goto U
aK:
	cR = *(*int32)(unsafe.Add(a, uint32(be+E<<2-8)))
	bf = cR
	goto aL
V:
	bg = 1
	bh = F - bg
	*(*int32)(unsafe.Add(a, uint32(l0)+188)) = bh
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+196))
	if F != bg {
		goto aM
	}
	bj = 0
aN:
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = bj
	*(*int32)(unsafe.Add(a, uint32(bi+bh<<2))) = 0
	goto W
aM:
	cS = *(*int32)(unsafe.Add(a, uint32(bi+F<<2-8)))
	bj = cS
	goto aN
X:
	bk = 1
	bl = G - bk
	*(*int32)(unsafe.Add(a, uint32(l0)+236)) = bl
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+244))
	bm = 2
	*(*int32)(unsafe.Add(a, uint32(ai+bl<<(uint(bm)%32)))) = -1
	if G == bk {
		goto aO
	}
	bn = ai + G<<(uint(bm)%32) - 8
aP:
	*(*int32)(unsafe.Add(a, uint32(l0)+232)) = bn
	goto Y
aO:
	bn = ai
	goto aP
aa:
	cU = *(*int32)(unsafe.Add(a, uint32(aj)+16))
	*(*int32)(unsafe.Add(a, uint32(H)+20)) = cU
	goto am
ab:
	bD = ak
	al = 0
	goto aj
ad:
	if q != 0 {
		goto aQ
	}
	bA = p
aR:
	K = bA
	goto i
aQ:
	bA = q
	goto aR
af:
	bB = 0
	goto ag
ah:
	N = bt
	goto ai
ak:
	bE = al
	goto al
}
func Fn6441(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var bD, bE, ab, bF, bG, bH, bI, b, ac, c, ad, bJ, bK, bL, bM, bN int64
	var bO, ae, af, ag, bP, bQ, bR, bS, bT, bU, bV, bW, ah, ai, aj, ak int64
	var bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6, al, am, an, ao, ap, b7 int64
	var b8, b9, ca, cb, cc, cd, ce, cf, cg, ch, ci, aq, ar, as, at, au int64
	var av, cj, ck, cl, cm, cn, co, cp, cq, cr, cs, ct, cu, cv, cw, aw int64
	var ax, ay, az, aA, aB, aC, cx, cy, cz, cA, cB, cC, cD, cE, cF, cG int64
	var cH, cI, cJ, cK, cL, cM, aD, aE, aF, aG, aH, aI, aJ, aK, cN, cO int64
	var cP, cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0, aL, aM, aN, aO int64
	var aP, aQ, aR, c1, c2, c3, c4, c5, c6, c7, c8, c9, da, db, dc, aS int64
	var aT, aU, aV, aW, aX, dd, de, df, dg, dh, di, dj, dk, dl, dm, aY int64
	var aZ, a0, a1, a2, dn, do, dp, dq, dr, ds, dt, du, a3, a4, a5, a6 int64
	var dv, dw, dx, dy, dz, dA, a7, a8, a9, dB, dC, dD, dE, ba, bb, dF int64
	var dG, bc int64
	var bd, be, bf, d, e, bg, bh, f, g, h, bi, bj, i, j, k, l int32
	var bk, bl, n, o, p, q, r, bm, bn, s, t, u, v, w, x, bo int32
	var bp, y, z, A, B, C, D, E, bq, br, F, G, H, I, J, K int32
	var bs, bt, L, N, O, P, Q, bu, bv, R, S, T, U, bw, bx, V int32
	var W, X, by, bz, Y, Z, bA, bB, aa, bC int32
	bD = int64(*(*uint32)(unsafe.Add(a, uint32(l2))))
	bE = int64(*(*uint32)(unsafe.Add(a, uint32(l1))))
	ab = bD * bE
	*(*uint32)(unsafe.Add(a, uint32(l0))) = uint32(ab)
	bF = int64(*(*uint32)(unsafe.Add(a, uint32(l2))))
	bG = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+4)))
	bH = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+4)))
	bI = int64(*(*uint32)(unsafe.Add(a, uint32(l1))))
	b = 32
	ac = bH*bI + int64(uint64(ab)>>(uint(b)%64))
	c = 4294967295
	ad = bF*bG + ac&c
	*(*uint32)(unsafe.Add(a, uint32(l0)+4)) = uint32(ad)
	bJ = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	bK = int64(*(*uint32)(unsafe.Add(a, uint32(l1))))
	bL = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+4)))
	bM = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+4)))
	bd = base.I32_wrap_i64(int64(uint64(ad) >> (uint(b) % 64)))
	be = bd + base.I32_wrap_i64(int64(uint64(ac)>>(uint(b)%64)))
	bN = int64(*(*uint32)(unsafe.Add(a, uint32(l2))))
	bO = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+8)))
	ae = base.I64_extend_i32_u(be) + bN*bO
	af = bL*bM + ae&c
	ag = bJ*bK + af&c
	*(*uint32)(unsafe.Add(a, uint32(l0)+8)) = uint32(ag)
	bP = int64(*(*uint32)(unsafe.Add(a, uint32(l2))))
	bQ = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+12)))
	bR = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+4)))
	bS = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+8)))
	bT = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	bU = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+4)))
	bf = base.I32_wrap_i64(int64(uint64(ae) >> (uint(b) % 64)))
	d = bf + base.B2i32(uint32(be) < uint32(bd))
	e = d + base.I32_wrap_i64(int64(uint64(af)>>(uint(b)%64)))
	bg = e + base.I32_wrap_i64(int64(uint64(ag)>>(uint(b)%64)))
	bV = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+12)))
	bW = int64(*(*uint32)(unsafe.Add(a, uint32(l1))))
	ah = base.I64_extend_i32_u(bg) + bV*bW
	ai = bT*bU + ah&c
	aj = bR*bS + ai&c
	ak = bP*bQ + aj&c
	*(*uint32)(unsafe.Add(a, uint32(l0)+12)) = uint32(ak)
	bX = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+16)))
	bY = int64(*(*uint32)(unsafe.Add(a, uint32(l1))))
	bZ = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+12)))
	b0 = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+4)))
	b1 = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	b2 = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+8)))
	b3 = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+4)))
	b4 = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+12)))
	bh = base.B2i32(uint32(d) < uint32(bf)) + base.B2i32(uint32(e) < uint32(d)) + base.B2i32(uint32(bg) < uint32(e))
	f = bh + base.I32_wrap_i64(int64(uint64(ah)>>(uint(b)%64)))
	g = f + base.I32_wrap_i64(int64(uint64(ai)>>(uint(b)%64)))
	h = g + base.I32_wrap_i64(int64(uint64(aj)>>(uint(b)%64)))
	bi = h + base.I32_wrap_i64(int64(uint64(ak)>>(uint(b)%64)))
	b5 = int64(*(*uint32)(unsafe.Add(a, uint32(l2))))
	b6 = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+16)))
	al = base.I64_extend_i32_u(bi) + b5*b6
	am = b3*b4 + al&c
	an = b1*b2 + am&c
	ao = bZ*b0 + an&c
	ap = bX*bY + ao&c
	*(*uint32)(unsafe.Add(a, uint32(l0)+16)) = uint32(ap)
	b7 = int64(*(*uint32)(unsafe.Add(a, uint32(l2))))
	b8 = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+20)))
	b9 = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+4)))
	ca = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+16)))
	cb = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	cc = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+12)))
	cd = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+12)))
	ce = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+8)))
	cf = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+16)))
	cg = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+4)))
	bj = base.B2i32(uint32(f) < uint32(bh)) + base.B2i32(uint32(g) < uint32(f)) + base.B2i32(uint32(h) < uint32(g)) + base.B2i32(uint32(bi) < uint32(h))
	i = bj + base.I32_wrap_i64(int64(uint64(al)>>(uint(b)%64)))
	j = i + base.I32_wrap_i64(int64(uint64(am)>>(uint(b)%64)))
	k = j + base.I32_wrap_i64(int64(uint64(an)>>(uint(b)%64)))
	l = k + base.I32_wrap_i64(int64(uint64(ao)>>(uint(b)%64)))
	bk = l + base.I32_wrap_i64(int64(uint64(ap)>>(uint(b)%64)))
	ch = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+20)))
	ci = int64(*(*uint32)(unsafe.Add(a, uint32(l1))))
	aq = base.I64_extend_i32_u(bk) + ch*ci
	ar = cf*cg + aq&c
	as = cd*ce + ar&c
	at = cb*cc + as&c
	au = b9*ca + at&c
	av = b7*b8 + au&c
	*(*uint32)(unsafe.Add(a, uint32(l0)+20)) = uint32(av)
	cj = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+24)))
	ck = int64(*(*uint32)(unsafe.Add(a, uint32(l1))))
	cl = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+20)))
	cm = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+4)))
	cn = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+16)))
	co = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+8)))
	cp = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+12)))
	cq = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+12)))
	cr = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	cs = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+16)))
	ct = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+4)))
	cu = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+20)))
	bl = base.B2i32(uint32(i) < uint32(bj)) + base.B2i32(uint32(j) < uint32(i)) + base.B2i32(uint32(k) < uint32(j)) + base.B2i32(uint32(l) < uint32(k)) + base.B2i32(uint32(bk) < uint32(l))
	n = bl + base.I32_wrap_i64(int64(uint64(aq)>>(uint(b)%64)))
	o = n + base.I32_wrap_i64(int64(uint64(ar)>>(uint(b)%64)))
	p = o + base.I32_wrap_i64(int64(uint64(as)>>(uint(b)%64)))
	q = p + base.I32_wrap_i64(int64(uint64(at)>>(uint(b)%64)))
	r = q + base.I32_wrap_i64(int64(uint64(au)>>(uint(b)%64)))
	bm = r + base.I32_wrap_i64(int64(uint64(av)>>(uint(b)%64)))
	cv = int64(*(*uint32)(unsafe.Add(a, uint32(l2))))
	cw = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+24)))
	aw = base.I64_extend_i32_u(bm) + cv*cw
	ax = ct*cu + aw&c
	ay = cr*cs + ax&c
	az = cp*cq + ay&c
	aA = cn*co + az&c
	aB = cl*cm + aA&c
	aC = cj*ck + aB&c
	*(*uint32)(unsafe.Add(a, uint32(l0)+24)) = uint32(aC)
	cx = int64(*(*uint32)(unsafe.Add(a, uint32(l2))))
	cy = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+28)))
	cz = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+4)))
	cA = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+24)))
	cB = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	cC = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+20)))
	cD = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+12)))
	cE = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+16)))
	cF = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+16)))
	cG = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+12)))
	cH = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+20)))
	cI = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+8)))
	cJ = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+24)))
	cK = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+4)))
	bn = base.B2i32(uint32(n) < uint32(bl)) + base.B2i32(uint32(o) < uint32(n)) + base.B2i32(uint32(p) < uint32(o)) + base.B2i32(uint32(q) < uint32(p)) + base.B2i32(uint32(r) < uint32(q)) + base.B2i32(uint32(bm) < uint32(r))
	s = bn + base.I32_wrap_i64(int64(uint64(aw)>>(uint(b)%64)))
	t = s + base.I32_wrap_i64(int64(uint64(ax)>>(uint(b)%64)))
	u = t + base.I32_wrap_i64(int64(uint64(ay)>>(uint(b)%64)))
	v = u + base.I32_wrap_i64(int64(uint64(az)>>(uint(b)%64)))
	w = v + base.I32_wrap_i64(int64(uint64(aA)>>(uint(b)%64)))
	x = w + base.I32_wrap_i64(int64(uint64(aB)>>(uint(b)%64)))
	bo = x + base.I32_wrap_i64(int64(uint64(aC)>>(uint(b)%64)))
	cL = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+28)))
	cM = int64(*(*uint32)(unsafe.Add(a, uint32(l1))))
	aD = base.I64_extend_i32_u(bo) + cL*cM
	aE = cJ*cK + aD&c
	aF = cH*cI + aE&c
	aG = cF*cG + aF&c
	aH = cD*cE + aG&c
	aI = cB*cC + aH&c
	aJ = cz*cA + aI&c
	aK = cx*cy + aJ&c
	*(*uint32)(unsafe.Add(a, uint32(l0)+28)) = uint32(aK)
	cN = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+28)))
	cO = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+4)))
	cP = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+24)))
	cQ = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+8)))
	cR = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+20)))
	cS = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+12)))
	cT = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+16)))
	cU = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+16)))
	cV = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+12)))
	cW = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+20)))
	cX = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	cY = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+24)))
	bp = base.B2i32(uint32(s) < uint32(bn)) + base.B2i32(uint32(t) < uint32(s)) + base.B2i32(uint32(u) < uint32(t)) + base.B2i32(uint32(v) < uint32(u)) + base.B2i32(uint32(w) < uint32(v)) + base.B2i32(uint32(x) < uint32(w)) + base.B2i32(uint32(bo) < uint32(x))
	y = bp + base.I32_wrap_i64(int64(uint64(aD)>>(uint(b)%64)))
	z = y + base.I32_wrap_i64(int64(uint64(aE)>>(uint(b)%64)))
	A = z + base.I32_wrap_i64(int64(uint64(aF)>>(uint(b)%64)))
	B = A + base.I32_wrap_i64(int64(uint64(aG)>>(uint(b)%64)))
	C = B + base.I32_wrap_i64(int64(uint64(aH)>>(uint(b)%64)))
	D = C + base.I32_wrap_i64(int64(uint64(aI)>>(uint(b)%64)))
	E = D + base.I32_wrap_i64(int64(uint64(aJ)>>(uint(b)%64)))
	bq = E + base.I32_wrap_i64(int64(uint64(aK)>>(uint(b)%64)))
	cZ = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+4)))
	c0 = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+28)))
	aL = base.I64_extend_i32_u(bq) + cZ*c0
	aM = cX*cY + aL&c
	aN = cV*cW + aM&c
	aO = cT*cU + aN&c
	aP = cR*cS + aO&c
	aQ = cP*cQ + aP&c
	aR = cN*cO + aQ&c
	*(*uint32)(unsafe.Add(a, uint32(l0)+32)) = uint32(aR)
	c1 = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	c2 = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+28)))
	c3 = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+12)))
	c4 = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+24)))
	c5 = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+16)))
	c6 = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+20)))
	c7 = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+20)))
	c8 = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+16)))
	c9 = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+24)))
	da = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+12)))
	br = base.B2i32(uint32(y) < uint32(bp)) + base.B2i32(uint32(z) < uint32(y)) + base.B2i32(uint32(A) < uint32(z)) + base.B2i32(uint32(B) < uint32(A)) + base.B2i32(uint32(C) < uint32(B)) + base.B2i32(uint32(D) < uint32(C)) + base.B2i32(uint32(E) < uint32(D)) + base.B2i32(uint32(bq) < uint32(E))
	F = br + base.I32_wrap_i64(int64(uint64(aL)>>(uint(b)%64)))
	G = F + base.I32_wrap_i64(int64(uint64(aM)>>(uint(b)%64)))
	H = G + base.I32_wrap_i64(int64(uint64(aN)>>(uint(b)%64)))
	I = H + base.I32_wrap_i64(int64(uint64(aO)>>(uint(b)%64)))
	J = I + base.I32_wrap_i64(int64(uint64(aP)>>(uint(b)%64)))
	K = J + base.I32_wrap_i64(int64(uint64(aQ)>>(uint(b)%64)))
	bs = K + base.I32_wrap_i64(int64(uint64(aR)>>(uint(b)%64)))
	db = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+28)))
	dc = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+8)))
	aS = base.I64_extend_i32_u(bs) + db*dc
	aT = c9*da + aS&c
	aU = c7*c8 + aT&c
	aV = c5*c6 + aU&c
	aW = c3*c4 + aV&c
	aX = c1*c2 + aW&c
	*(*uint32)(unsafe.Add(a, uint32(l0)+36)) = uint32(aX)
	dd = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+28)))
	de = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+12)))
	df = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+24)))
	dg = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+16)))
	dh = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+20)))
	di = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+20)))
	dj = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+16)))
	dk = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+24)))
	bt = base.B2i32(uint32(F) < uint32(br)) + base.B2i32(uint32(G) < uint32(F)) + base.B2i32(uint32(H) < uint32(G)) + base.B2i32(uint32(I) < uint32(H)) + base.B2i32(uint32(J) < uint32(I)) + base.B2i32(uint32(K) < uint32(J)) + base.B2i32(uint32(bs) < uint32(K))
	L = bt + base.I32_wrap_i64(int64(uint64(aS)>>(uint(b)%64)))
	N = L + base.I32_wrap_i64(int64(uint64(aT)>>(uint(b)%64)))
	O = N + base.I32_wrap_i64(int64(uint64(aU)>>(uint(b)%64)))
	P = O + base.I32_wrap_i64(int64(uint64(aV)>>(uint(b)%64)))
	Q = P + base.I32_wrap_i64(int64(uint64(aW)>>(uint(b)%64)))
	bu = Q + base.I32_wrap_i64(int64(uint64(aX)>>(uint(b)%64)))
	dl = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+12)))
	dm = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+28)))
	aY = base.I64_extend_i32_u(bu) + dl*dm
	aZ = dj*dk + aY&c
	a0 = dh*di + aZ&c
	a1 = df*dg + a0&c
	a2 = dd*de + a1&c
	*(*uint32)(unsafe.Add(a, uint32(l0)+40)) = uint32(a2)
	dn = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+16)))
	do = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+28)))
	dp = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+20)))
	dq = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+24)))
	dr = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+24)))
	ds = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+20)))
	bv = base.B2i32(uint32(L) < uint32(bt)) + base.B2i32(uint32(N) < uint32(L)) + base.B2i32(uint32(O) < uint32(N)) + base.B2i32(uint32(P) < uint32(O)) + base.B2i32(uint32(Q) < uint32(P)) + base.B2i32(uint32(bu) < uint32(Q))
	R = bv + base.I32_wrap_i64(int64(uint64(aY)>>(uint(b)%64)))
	S = R + base.I32_wrap_i64(int64(uint64(aZ)>>(uint(b)%64)))
	T = S + base.I32_wrap_i64(int64(uint64(a0)>>(uint(b)%64)))
	U = T + base.I32_wrap_i64(int64(uint64(a1)>>(uint(b)%64)))
	bw = U + base.I32_wrap_i64(int64(uint64(a2)>>(uint(b)%64)))
	dt = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+28)))
	du = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+16)))
	a3 = base.I64_extend_i32_u(bw) + dt*du
	a4 = dr*ds + a3&c
	a5 = dp*dq + a4&c
	a6 = dn*do + a5&c
	*(*uint32)(unsafe.Add(a, uint32(l0)+44)) = uint32(a6)
	dv = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+28)))
	dw = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+20)))
	dx = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+24)))
	dy = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+24)))
	bx = base.B2i32(uint32(R) < uint32(bv)) + base.B2i32(uint32(S) < uint32(R)) + base.B2i32(uint32(T) < uint32(S)) + base.B2i32(uint32(U) < uint32(T)) + base.B2i32(uint32(bw) < uint32(U))
	V = bx + base.I32_wrap_i64(int64(uint64(a3)>>(uint(b)%64)))
	W = V + base.I32_wrap_i64(int64(uint64(a4)>>(uint(b)%64)))
	X = W + base.I32_wrap_i64(int64(uint64(a5)>>(uint(b)%64)))
	by = X + base.I32_wrap_i64(int64(uint64(a6)>>(uint(b)%64)))
	dz = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+20)))
	dA = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+28)))
	a7 = base.I64_extend_i32_u(by) + dz*dA
	a8 = dx*dy + a7&c
	a9 = dv*dw + a8&c
	*(*uint32)(unsafe.Add(a, uint32(l0)+48)) = uint32(a9)
	dB = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+24)))
	dC = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+28)))
	bz = base.B2i32(uint32(V) < uint32(bx)) + base.B2i32(uint32(W) < uint32(V)) + base.B2i32(uint32(X) < uint32(W)) + base.B2i32(uint32(by) < uint32(X))
	Y = bz + base.I32_wrap_i64(int64(uint64(a7)>>(uint(b)%64)))
	Z = Y + base.I32_wrap_i64(int64(uint64(a8)>>(uint(b)%64)))
	bA = Z + base.I32_wrap_i64(int64(uint64(a9)>>(uint(b)%64)))
	dD = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+28)))
	dE = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+24)))
	ba = base.I64_extend_i32_u(bA) + dD*dE
	bb = dB*dC + ba&c
	*(*uint32)(unsafe.Add(a, uint32(l0)+52)) = uint32(bb)
	bB = base.B2i32(uint32(Y) < uint32(bz)) + base.B2i32(uint32(Z) < uint32(Y)) + base.B2i32(uint32(bA) < uint32(Z))
	aa = bB + base.I32_wrap_i64(int64(uint64(ba)>>(uint(b)%64)))
	bC = aa + base.I32_wrap_i64(int64(uint64(bb)>>(uint(b)%64)))
	dF = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+28)))
	dG = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+28)))
	bc = base.I64_extend_i32_u(bC) + dF*dG
	*(*uint32)(unsafe.Add(a, uint32(l0)+56)) = uint32(bc)
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = base.I32_wrap_i64(int64(uint64(bc)>>(uint(b)%64))) + (base.B2i32(uint32(aa) < uint32(bB)) + base.B2i32(uint32(bC) < uint32(aa)))
	return
}
func Fn12039(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, bq, c, br, bs, bt, bu, bv, Q, bw, bx, by, bz, bA, R, S int32
	var ap, aq, ar, p, bB, as, bC, at, T, U, bD, bE, l, n, i, j int32
	var bF, bG, au, bH, V, bI, bJ, W, bK, bL, av, bM, bN, bO, bP, bQ int32
	var q, aw, bR, d, bS, bT, bU, bV, bW, bX, ax, bY, ay, az, bZ, b0 int32
	var aA, b1, D, b2, aB, b3, aC, h, b4, b5, aD, s, X, b6, b7, b8 int32
	var o, aE, b9, aF, aG, ca, aH, cb, cc, aI, aJ, cd, aK, ce, Y, f int32
	var cf, aL, t, Z, cg, ch, ci, e, cj, ck, cl, cm, cn, co, cp, cq int32
	var aM, cr, aN, cs, ct, aO, cu, E, cv, aP, cw, aQ, cx, cy, aa, cz int32
	var cA, cB, aR, cC, cD, aS, cE, cF, cG, cH, cI, cJ, cK, cL, cM, cN int32
	var aT, aU, F, cO, cP, cQ, cR, cS, aV, cT, aW, cU, ab, aX, ac, cV int32
	var aY, aZ, cW, a0, G, r, a1, cX, cY, cZ, c0, c1, c2, c3, c4, c5 int32
	var c6, c7, c8, ad, a2, ae, c9, a3, a4, da, a5, H, db, dc, af, dd int32
	var a6, ag, ah, de, a7, df, a8, dg, ai, aj, dh, di, dj, dk, dl, dm int32
	var ak, al, a9, dn, do, I, dp, u, dq, dr, ds, ba, dt, J, du, dv int32
	var dw, dx, dy, dz, bb, dA, v, w, dB, bc, dC, dD, dE, dF, dG, dH int32
	var dI, K, dJ, dK, am, dL, dM, dN, dO, bd, dP, x, y, dQ, be, dR int32
	var dS, dT, dU, dV, dW, bf, dX, L, dY, an, bg, dZ, z, d0, bh, bi int32
	var N, O, ao, bj, bk, d1, d2, A, d3, d4, d5, d6, bl, d7, B, C int32
	var d8, bm, d9, ea, eb, bn, ec, ed, ee, ef, eg, eh, ei, ej, ek, el int32
	var em, en, k, eo, ep, eq, er, bo, es, bp, et, P int32
	_, _, _, _, _, _, _, _ = cZ, c4, dG, dV, ea, ec, ef, eo
	g = 0
	bq = m.G0
	c = bq - 128
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = g
	br = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c+16))) = c + 60
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c + 68
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 124
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 56
	*(*int32)(unsafe.Add(a, uint32(c))) = c - -64
	m.StepsLeft = b - 1
	bs = Fn710(m, br, 8459295, c)
	a = m.M
	b = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	if bs == -1 {
		P = c
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	bu = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if bu < 0 {
		goto C
	}
	m.StepsLeft = b - 1
	Q = Fn6314(m, 13230068)
	a = m.M
	b = m.StepsLeft
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	bx = *(*int32)(unsafe.Add(a, uint32(c)+64))
	by = *(*int32)(unsafe.Add(a, uint32(c)+56))
	m.StepsLeft = b - 1
	bz = Fn6326(m, Q, bx, by)
	a = m.M
	b = m.StepsLeft
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	if bz <= 0 {
		goto f
	}
	R = 0
	S = c + 52
	if S == R {
		T = R
		U = g
		goto h
	}
	ap = *(*int32)(unsafe.Add(a, uint32(S)))
	if ap != 0 {
		goto D
	}
	p = 0
E:
	if p == 0 {
		T = R
		U = g
		goto h
	}
	if p == 0 {
		goto F
	}
	bB = *(*int32)(unsafe.Add(a, uint32(p)))
	as = bB
G:
	if p == 0 {
		goto H
	}
	bC = *(*int32)(unsafe.Add(a, uint32(p)+4))
	at = bC
I:
	T = as
	U = at
h:
	m.StepsLeft = b - 1
	bD = Fn7825(m, 13250068, Q, S, T, U)
	a = m.M
	b = m.StepsLeft
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	if bD == 0 {
		goto f
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+52))
	n = *(*int32)(unsafe.Add(a, uint32(c)+68))
	i = c + 48
	if i != 0 {
		goto J
	}
K:
	j = c + 44
	if j != 0 {
		goto L
	}
M:
	if l == 0 {
		goto N
	}
	V = c + 40
	bI = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if bI != 0 {
		goto O
	}
	if n != 0 {
		goto P
	}
Q:
	q = 0
b:
	if j|V == 0 {
		d = g
		goto i
	}
	m.StepsLeft = b - 1
	aw = Fn6253(m, 0)
	a = m.M
	b = m.StepsLeft
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	if aw != 0 {
		d = aw
		goto i
	}
	ag = 0
	ah = 524303
j:
	m.StepsLeft = b - 1
	Fn11732(m)
	a = m.M
	b = m.StepsLeft
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	a7 = 0
	m.StepsLeft = b - 1
	Fn11733(m, 8993003, a7, 8653170)
	a = m.M
	b = m.StepsLeft
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	a8 = 0
	m.StepsLeft = b - 1
	Fn11734(m, 35, ah, a8, a8)
	a = m.M
	b = m.StepsLeft
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	ai = a7
	aj = ag
k:
	if i != 0 {
		goto R
	}
S:
	if j != 0 {
		goto T
	}
U:
	m.StepsLeft = b - 1
	Fn7802(m, ai)
	a = m.M
	b = m.StepsLeft
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn7679(m, aj)
	a = m.M
	b = m.StepsLeft
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	ak = 0
l:
	if ak == 0 {
		goto f
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)+124))
	m.StepsLeft = b - 1
	a9 = Fn4540(m)
	a = m.M
	b = m.StepsLeft
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	do = int32(*(*uint8)(unsafe.Add(a, uint32(al)+8)))
	if do == 10 {
		goto V
	}
	u = al
W:
	m.StepsLeft = b - 1
	Fn4683(m, u)
	a = m.M
	b = m.StepsLeft
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(u))) = a9
	ba = u
X:
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = ba
	dt = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if dt != 0 {
		goto Y
	}
Z:
	dI = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if dI != 0 {
		goto aa
	}
ab:
	bf = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if bf == 0 {
		goto ac
	}
	dX = *(*int32)(unsafe.Add(a, uint32(bf)))
	L = dX
ad:
	dY = *(*int32)(unsafe.Add(a, uint32(c)+40))
	an = 0
	if base.B2i32(dY == an)|base.B2i32(L == an) == an {
		goto ae
	}
af:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	k = c
c:
	m.StepsLeft = b - 1
	eo = Fn6315(m, Q)
	a = m.M
	b = m.StepsLeft
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	eq = *(*int32)(unsafe.Add(a, uint32(k)+48))
	m.StepsLeft = b - 1
	Fn8226(m, eq)
	a = m.M
	b = m.StepsLeft
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	bo = *(*int32)(unsafe.Add(a, uint32(k)+44))
	if bo != 0 {
		goto ag
	}
m:
	bp = *(*int32)(unsafe.Add(a, uint32(k)+52))
	if bp == 0 {
		P = k
		goto e
	}
	m.StepsLeft = b - 1
	Fn7995(m, bp)
	a = m.M
	b = m.StepsLeft
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	P = k
e:
	m.G0 = P + 128
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
C:
	m.StepsLeft = b - 1
	Fn680(m, 1, 8621686, 0)
	a = m.M
	b = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	P = c
	goto e
f:
	m.StepsLeft = b - 1
	Fn12019(m)
	a = m.M
	b = m.StepsLeft
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	k = c
	goto c
D:
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	if aq != 0 {
		goto ah
	}
	ar = 0
ai:
	p = ar
	goto E
ah:
	ar = aq + 24
	goto ai
F:
	as = 0
	goto G
H:
	at = 0
	goto I
J:
	*(*int32)(unsafe.Add(a, uint32(i))) = 0
	goto K
L:
	*(*int32)(unsafe.Add(a, uint32(j))) = 0
	goto M
N:
	m.StepsLeft = b - 1
	Fn11732(m)
	a = m.M
	b = m.StepsLeft
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11733(m, 8993003, 0, 8653170)
	a = m.M
	b = m.StepsLeft
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	au = 0
	m.StepsLeft = b - 1
	Fn11734(m, 35, 105, au, au)
	a = m.M
	b = m.StepsLeft
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	ak = 0
	goto l
n:
	ag = g
	ah = 113
	goto j
O:
	if n != 0 {
		goto aj
	}
ak:
	W = 0
	m.StepsLeft = b - 1
	bK = Fn11760(m, l, W, W)
	a = m.M
	b = m.StepsLeft
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	if bK != 0 {
		q = W
		goto b
	}
	av = 8993003
	m.StepsLeft = b - 1
	bM = Fn11760(m, l, av, 0)
	a = m.M
	b = m.StepsLeft
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	if bM != 0 {
		q = av
		goto b
	}
	goto n
al:
	m.StepsLeft = b - 1
	bO = Fn11760(m, l, n, -1)
	a = m.M
	b = m.StepsLeft
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	if bO != 0 {
		q = n
		goto b
	}
	goto n
aj:
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if bJ != 0 {
		goto al
	}
	goto ak
P:
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if bQ != 0 {
		q = n
		goto b
	}
	goto Q
i:
	bS = *(*int32)(unsafe.Add(a, uint32(l)+8))
	bT = *(*int32)(unsafe.Add(a, uint32(bS)+16))
	m.StepsLeft = b - 1
	bU = Fn6568(m, bT)
	a = m.M
	b = m.StepsLeft
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	if bU != 21 {
		goto am
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l)+8))
	az = *(*int32)(unsafe.Add(a, uint32(ay)+20))
	if az == 0 {
		goto an
	}
	D = ay + 24
	if D == 0 {
		goto ao
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(D)))
	aB = b2
ap:
	if D == 0 {
		goto aq
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(D)+4))
	aC = b3
ar:
	m.StepsLeft = b - 1
	h = Fn6651(m, az, 13250476, aB, aC)
	a = m.M
	b = m.StepsLeft
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	if h != 0 {
		goto as
	}
at:
	Y = 0
o:
	f = Y
p:
	if f != 0 {
		goto au
	}
av:
	m.StepsLeft = b - 1
	af = Fn11726(m)
	a = m.M
	b = m.StepsLeft
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	if af < 0 {
		goto aw
	}
	a6 = 8388607
ax:
	if base.B2i32(af&-8388608 == 50331648)|base.B2i32(a6&af == 156) != 0 {
		ai = 0
		aj = d
		goto k
	}
	ag = d
	ah = 114
	goto j
am:
	m.StepsLeft = b - 1
	Fn11732(m)
	a = m.M
	b = m.StepsLeft
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11733(m, 8993003, 0, 8499494)
	a = m.M
	b = m.StepsLeft
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	ax = 0
	m.StepsLeft = b - 1
	Fn11734(m, 35, 121, ax, ax)
	a = m.M
	b = m.StepsLeft
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	f = 0
	goto p
an:
	m.StepsLeft = b - 1
	Fn11732(m)
	a = m.M
	b = m.StepsLeft
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11733(m, 8993003, 0, 8499494)
	a = m.M
	b = m.StepsLeft
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	aA = 0
	m.StepsLeft = b - 1
	Fn11734(m, 35, 101, aA, aA)
	a = m.M
	b = m.StepsLeft
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	f = 0
	goto p
ao:
	aB = 0
	goto ap
aq:
	aC = 0
	goto ar
as:
	if h == 0 {
		goto ay
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(h)))
	aD = b5
az:
	if aD <= 0 {
		Y = h
		goto o
	}
	s = g
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	X = 0
	if base.B2i32(h == X)|base.B2i32(s < X) != 0 {
		o = X
		goto q
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(h)))
	if b6 <= s {
		o = 0
		goto q
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7+s<<2)))
	o = b8
q:
	aE = *(*int32)(unsafe.Add(a, uint32(l)+8))
	b9 = *(*int32)(unsafe.Add(a, uint32(aE)+24))
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = b9
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+28))
	aG = *(*int32)(unsafe.Add(a, uint32(o)+28))
	if aG != 0 {
		goto aB
	}
aC:
	if aF != 0 {
		goto aD
	}
aE:
	m.StepsLeft = b - 1
	Fn7975(m, o)
	a = m.M
	b = m.StepsLeft
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	aI = 1
aF:
	if aI != 0 {
		goto aG
	}
	m.StepsLeft = b - 1
	Fn6264(m, h, 7588)
	a = m.M
	b = m.StepsLeft
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	goto at
ay:
	aD = -1
	goto az
aB:
	m.StepsLeft = b - 1
	Fn11740(m, aG, 8993003, 0)
	a = m.M
	b = m.StepsLeft
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(o)+28)) = 0
	goto aC
aD:
	m.StepsLeft = b - 1
	aH = Fn6295(m, aF)
	a = m.M
	b = m.StepsLeft
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(o)+28)) = aH
	if aH == 0 {
		aI = 0
		goto aF
	}
	goto aE
aG:
	aJ = s + 1
	if h == 0 {
		goto aH
	}
	cd = *(*int32)(unsafe.Add(a, uint32(h)))
	aK = cd
aI:
	if aJ < aK {
		s = aJ
		goto aA
	}
	Y = h
	goto o
aH:
	aK = -1
	goto aI
au:
	if f == 0 {
		goto aJ
	}
	cf = *(*int32)(unsafe.Add(a, uint32(f)))
	aL = cf
aK:
	if 0 < aL {
		goto aL
	}
aM:
	m.StepsLeft = b - 1
	Fn6264(m, f, 7588)
	a = m.M
	b = m.StepsLeft
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	ab = 0
	if d == ab {
		G = ab
		goto r
	}
	aX = *(*int32)(unsafe.Add(a, uint32(d)))
	if aX == 0 {
		G = ab
		goto r
	}
	ac = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cV = *(*int32)(unsafe.Add(a, uint32(ac)))
	aY = aX - 1
	if aY != 0 {
		goto aN
	}
	a0 = 0
aO:
	*(*int32)(unsafe.Add(a, uint32(d))) = a0
	G = cV
r:
	if G != 0 {
		goto aP
	}
aQ:
	m.StepsLeft = b - 1
	Fn6249(m, d)
	a = m.M
	b = m.StepsLeft
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	ak = 1
	goto l
s:
	m.StepsLeft = b - 1
	Fn6264(m, f, 7588)
	a = m.M
	b = m.StepsLeft
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	goto av
aJ:
	aL = -1
	goto aK
aL:
	t = g
aR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Z = 0
	if base.B2i32(f == Z)|base.B2i32(t < Z) != 0 {
		e = Z
		goto t
	}
	cg = *(*int32)(unsafe.Add(a, uint32(f)))
	if cg <= t {
		e = 0
		goto t
	}
	ch = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ci = *(*int32)(unsafe.Add(a, uint32(ch+t<<2)))
	e = ci
t:
	cj = *(*int32)(unsafe.Add(a, uint32(e)+16))
	m.StepsLeft = b - 1
	ck = Fn6568(m, cj)
	a = m.M
	b = m.StepsLeft
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	switch ck - 21 {
	case 0:
		goto aS
	default:
	case 5:
		goto aT
	}
aU:
	aV = t + 1
	if f == 0 {
		goto aV
	}
	cT = *(*int32)(unsafe.Add(a, uint32(f)))
	aW = cT
aW:
	if aV < aW {
		t = aV
		goto aR
	}
	goto aM
u:
	if F == 0 {
		goto s
	}
	cO = *(*int32)(unsafe.Add(a, uint32(e)+24))
	cP = *(*int32)(unsafe.Add(a, uint32(e)+28))
	m.StepsLeft = b - 1
	cQ = Fn11764(m, F, q, i, d, cO, cP)
	a = m.M
	b = m.StepsLeft
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn6264(m, F, 7589)
	a = m.M
	b = m.StepsLeft
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	if cQ == 0 {
		goto s
	}
	goto aU
aT:
	cz = *(*int32)(unsafe.Add(a, uint32(e)+16))
	m.StepsLeft = b - 1
	cA = Fn6568(m, cz)
	a = m.M
	b = m.StepsLeft
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	if cA == 26 {
		goto aX
	}
	aU = 0
aY:
	F = aU
	goto u
aS:
	cm = *(*int32)(unsafe.Add(a, uint32(e)+16))
	m.StepsLeft = b - 1
	cn = Fn6568(m, cm)
	a = m.M
	b = m.StepsLeft
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	if cn != 21 {
		goto aZ
	}
	aN = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if aN == 0 {
		goto a0
	}
	E = e + 24
	if E == 0 {
		goto a1
	}
	cv = *(*int32)(unsafe.Add(a, uint32(E)))
	aP = cv
a2:
	if E == 0 {
		goto a3
	}
	cw = *(*int32)(unsafe.Add(a, uint32(E)+4))
	aQ = cw
a4:
	m.StepsLeft = b - 1
	cx = Fn6651(m, aN, 13250428, aP, aQ)
	a = m.M
	b = m.StepsLeft
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	aa = cx
v:
	F = aa
	goto u
aZ:
	m.StepsLeft = b - 1
	Fn11732(m)
	a = m.M
	b = m.StepsLeft
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11733(m, 8993003, 0, 8770520)
	a = m.M
	b = m.StepsLeft
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	aM = 0
	m.StepsLeft = b - 1
	Fn11734(m, 35, 121, aM, aM)
	a = m.M
	b = m.StepsLeft
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	aa = 0
	goto v
a0:
	m.StepsLeft = b - 1
	Fn11732(m)
	a = m.M
	b = m.StepsLeft
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11733(m, 8993003, 0, 8770520)
	a = m.M
	b = m.StepsLeft
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	aO = 0
	m.StepsLeft = b - 1
	Fn11734(m, 35, 101, aO, aO)
	a = m.M
	b = m.StepsLeft
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	aa = 0
	goto v
a1:
	aP = 0
	goto a2
a3:
	aQ = 0
	goto a4
aX:
	aR = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if aR == 0 {
		goto a5
	}
	cF = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	cG = *(*int32)(unsafe.Add(a, uint32(cF)+4))
	cH = *(*int32)(unsafe.Add(a, uint32(e)+20))
	cI = *(*int32)(unsafe.Add(a, uint32(cH)+4))
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)+8))
	cK = *(*int32)(unsafe.Add(a, uint32(e)+24))
	cL = *(*int32)(unsafe.Add(a, uint32(e)+28))
	m.StepsLeft = b - 1
	cM = Fn10795(m, cG, 13250428, q, -1, cJ, cK, cL)
	a = m.M
	b = m.StepsLeft
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	aT = cM
a6:
	aU = aT
	goto aY
a5:
	m.StepsLeft = b - 1
	Fn11732(m)
	a = m.M
	b = m.StepsLeft
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11733(m, 8993003, 0, 8769608)
	a = m.M
	b = m.StepsLeft
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	aS = 0
	m.StepsLeft = b - 1
	Fn11734(m, 35, 101, aS, aS)
	a = m.M
	b = m.StepsLeft
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	aT = 0
	goto a6
aV:
	aW = -1
	goto aW
aN:
	aZ = aY << 2
	if aZ != 0 {
		goto a7
	}
a8:
	cW = *(*int32)(unsafe.Add(a, uint32(d)))
	a0 = cW - 1
	goto aO
a7:
	base.MemoryCopy(m, ac, ac+4, aZ)
	goto a8
aP:
	r = G
a9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a1 = 0
	if base.B2i32(i == a1)|base.B2i32(j == a1) != 0 {
		goto d
	}
	cX = *(*int32)(unsafe.Add(a, uint32(i)))
	if cX == 0 {
		goto d
	}
	cY = *(*int32)(unsafe.Add(a, uint32(j)))
	if cY != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	cZ = Fn6310(m)
	a = m.M
	b = m.StepsLeft
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(i)))
	m.StepsLeft = b - 1
	c2 = Fn8466(m, r, c1)
	a = m.M
	b = m.StepsLeft
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	c4 = Fn6311(m)
	a = m.M
	b = m.StepsLeft
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	if c2 == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = r
w:
	ad = 0
	if d == ad {
		H = ad
		goto x
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(d)))
	if a2 == 0 {
		H = ad
		goto x
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c9 = *(*int32)(unsafe.Add(a, uint32(ae)))
	a3 = a2 - 1
	if a3 != 0 {
		goto ba
	}
	a5 = 0
bb:
	*(*int32)(unsafe.Add(a, uint32(d))) = a5
	H = c9
x:
	if H != 0 {
		r = H
		goto a9
	}
	goto aQ
d:
	if V != 0 {
		goto bc
	}
	m.StepsLeft = b - 1
	Fn7802(m, r)
	a = m.M
	b = m.StepsLeft
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	goto w
bc:
	m.StepsLeft = b - 1
	c6 = Fn8459(m, V, r, 0)
	a = m.M
	b = m.StepsLeft
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	if c6 == 0 {
		ai = r
		aj = d
		goto k
	}
	goto w
ba:
	a4 = a3 << 2
	if a4 != 0 {
		goto bd
	}
be:
	da = *(*int32)(unsafe.Add(a, uint32(d)))
	a5 = da - 1
	goto bb
bd:
	base.MemoryCopy(m, ae, ae+4, a4)
	goto be
aw:
	a6 = 2147483647
	goto ax
R:
	dh = *(*int32)(unsafe.Add(a, uint32(i)))
	m.StepsLeft = b - 1
	Fn8226(m, dh)
	a = m.M
	b = m.StepsLeft
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = 0
	goto S
T:
	dj = *(*int32)(unsafe.Add(a, uint32(j)))
	m.StepsLeft = b - 1
	Fn7802(m, dj)
	a = m.M
	b = m.StepsLeft
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = 0
	goto U
bf:
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = 0
	el = *(*int32)(unsafe.Add(a, uint32(c)+40))
	m.StepsLeft = b - 1
	Fn6264(m, el, 3584)
	a = m.M
	b = m.StepsLeft
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	k = c
	goto c
bg:
	m.StepsLeft = b - 1
	dr = Fn785(m, I, a9)
	a = m.M
	b = m.StepsLeft
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	if dr == -1 {
		goto bf
	}
	ba = I + 8
	goto X
V:
	I = *(*int32)(unsafe.Add(a, uint32(al)))
	dp = *(*int32)(unsafe.Add(a, uint32(I)+24))
	if dp != 0 {
		goto bg
	}
	u = I + 8
	goto W
Y:
	m.StepsLeft = b - 1
	J = Fn6314(m, 13230068)
	a = m.M
	b = m.StepsLeft
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	if J == 0 {
		goto g
	}
	dv = *(*int32)(unsafe.Add(a, uint32(c)+44))
	m.StepsLeft = b - 1
	dw = Fn11758(m, J, dv)
	a = m.M
	b = m.StepsLeft
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	if dw == 0 {
		goto g
	}
	m.StepsLeft = b - 1
	dy = Fn6329(m, J, 115, 0, c+104)
	a = m.M
	b = m.StepsLeft
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	if dy <= 0 {
		goto g
	}
	bb = *(*int32)(unsafe.Add(a, uint32(c)+104))
	dA = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	v = *(*int32)(unsafe.Add(a, uint32(bb)))
	m.StepsLeft = b - 1
	w = Fn5014(m, v&-8+24)
	a = m.M
	b = m.StepsLeft
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(w))) = 94489280513
	bc = w + 16
	if v != 0 {
		goto bh
	}
bi:
	dC = 0
	*(*uint8)(unsafe.Add(a, uint32(v+bc))) = uint8(dC)
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = 262
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = w
	dD = *(*int32)(unsafe.Add(a, uint32(c)+124))
	m.StepsLeft = b - 1
	Fn729(m, dD, 8429907, 4, c+88)
	a = m.M
	b = m.StepsLeft
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
bj:
	m.StepsLeft = b - 1
	dG = Fn6315(m, J)
	a = m.M
	b = m.StepsLeft
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	goto Z
g:
	m.StepsLeft = b - 1
	Fn12019(m)
	a = m.M
	b = m.StepsLeft
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	goto bj
bh:
	base.MemoryCopy(m, bc, dA, v)
	goto bi
aa:
	m.StepsLeft = b - 1
	K = Fn6314(m, 13230068)
	a = m.M
	b = m.StepsLeft
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	if K == 0 {
		k = c
		goto c
	}
	dK = *(*int32)(unsafe.Add(a, uint32(c)+48))
	am = 0
	m.StepsLeft = b - 1
	dL = Fn10801(m, K, dK, am, am, am)
	a = m.M
	b = m.StepsLeft
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	if dL == 0 {
		goto y
	}
	m.StepsLeft = b - 1
	dN = Fn6329(m, K, 115, 0, c+104)
	a = m.M
	b = m.StepsLeft
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	if dN <= 0 {
		goto y
	}
	bd = *(*int32)(unsafe.Add(a, uint32(c)+104))
	dP = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	x = *(*int32)(unsafe.Add(a, uint32(bd)))
	m.StepsLeft = b - 1
	y = Fn5014(m, x&-8+24)
	a = m.M
	b = m.StepsLeft
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(y))) = 94489280513
	be = y + 16
	if x != 0 {
		goto bk
	}
bl:
	dR = 0
	*(*uint8)(unsafe.Add(a, uint32(x+be))) = uint8(dR)
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = 262
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = y
	dS = *(*int32)(unsafe.Add(a, uint32(c)+124))
	m.StepsLeft = b - 1
	Fn729(m, dS, 8401661, 4, c+72)
	a = m.M
	b = m.StepsLeft
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
bm:
	m.StepsLeft = b - 1
	dV = Fn6315(m, K)
	a = m.M
	b = m.StepsLeft
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	goto ab
y:
	m.StepsLeft = b - 1
	Fn12019(m)
	a = m.M
	b = m.StepsLeft
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	goto bm
bk:
	base.MemoryCopy(m, be, dP, x)
	goto bl
ac:
	L = -1
	goto ad
ae:
	m.StepsLeft = b - 1
	bg = Fn4540(m)
	a = m.M
	b = m.StepsLeft
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = 775
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = bg
	m.StepsLeft = b - 1
	z = Fn6314(m, 13230068)
	a = m.M
	b = m.StepsLeft
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	if z == 0 {
		k = c
		goto c
	}
	bh = 0
	if bh < L {
		goto bn
	}
	bi = bh
bo:
	N = 0
bp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if N == bi {
		goto z
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)+40))
	ao = 0
	if O == ao {
		A = ao
		goto A
	}
	bj = *(*int32)(unsafe.Add(a, uint32(O)))
	if bj == 0 {
		A = ao
		goto A
	}
	bk = bj - 1
	*(*int32)(unsafe.Add(a, uint32(O))) = bk
	d1 = *(*int32)(unsafe.Add(a, uint32(O)+4))
	d2 = *(*int32)(unsafe.Add(a, uint32(d1+bk<<2)))
	A = d2
A:
	if A == 0 {
		goto z
	}
	m.StepsLeft = b - 1
	d3 = Fn11758(m, z, A)
	a = m.M
	b = m.StepsLeft
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	if d3 == 0 {
		goto B
	}
	m.StepsLeft = b - 1
	d5 = Fn6329(m, z, 115, 0, c+20)
	a = m.M
	b = m.StepsLeft
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	if d5 <= 0 {
		goto B
	}
	bl = *(*int32)(unsafe.Add(a, uint32(c)+20))
	d7 = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	B = *(*int32)(unsafe.Add(a, uint32(bl)))
	m.StepsLeft = b - 1
	C = Fn5014(m, B&-8+24)
	a = m.M
	b = m.StepsLeft
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(C))) = 94489280513
	bm = C + 16
	if B != 0 {
		goto bq
	}
br:
	d9 = 0
	*(*uint8)(unsafe.Add(a, uint32(B+bm))) = uint8(d9)
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 262
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = C
	m.StepsLeft = b - 1
	ea = Fn4588(m, bg, N, c+24)
	a = m.M
	b = m.StepsLeft
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
B:
	bn = 0
	m.StepsLeft = b - 1
	ec = Fn6329(m, z, 1, bn, bn)
	a = m.M
	b = m.StepsLeft
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn7802(m, A)
	a = m.M
	b = m.StepsLeft
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	N = N + 1
	goto bp
bn:
	bi = L
	goto bo
bs:
	m.StepsLeft = b - 1
	ef = Fn6315(m, z)
	a = m.M
	b = m.StepsLeft
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	eh = *(*int32)(unsafe.Add(a, uint32(c)+40))
	m.StepsLeft = b - 1
	Fn6249(m, eh)
	a = m.M
	b = m.StepsLeft
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	ej = *(*int32)(unsafe.Add(a, uint32(c)+124))
	m.StepsLeft = b - 1
	Fn729(m, ej, 8463286, 10, c+104)
	a = m.M
	b = m.StepsLeft
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	goto af
z:
	goto bs
bq:
	base.MemoryCopy(m, bm, d7, B)
	goto br
ag:
	m.StepsLeft = b - 1
	Fn7802(m, bo)
	a = m.M
	b = m.StepsLeft
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	goto m
	goto m
}
func Fn12314(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var a7, cV, W, cW, a8, cX, cY, cZ, c0, c1, a9, c2, c3, ba, X, bb int32
	var c4, c5, bc, c6, c7, bd, c8, c9, da, db, dc, dd, Y, be, Z, bf int32
	var bg, h, aa, bh, bi, ab, c, k, bj, de, g, ac, df, bk, ad, bl int32
	var bm, ae, af, ag, dg, f, ah, y, bn, bo, dh, di, dj, d, bp, dk int32
	var dl, l, ai, n, u, aj, z, bq, br, dm, bs, dn, bt, do, bu, dp int32
	var dq, dr, ds, dt, du, dv, bv, ak, al, bw, am, dw, an, bx, ao, ap int32
	var i, o, v, by, aq, dx, dy, e, A, bz, bA, bB, bC, bD, bE, bF int32
	var p, ar, as, B, bG, bH, bI, bJ, C, bK, bL, bM, bN, at, dz, au int32
	var av, bO, D, dA, bP, bQ, aw, bR, bS, E, q, ax, bT, F, ay, az int32
	var aA, aB, aC, aD, aE, aF, bU, dB, dC, bV, bW, bX, r, G, H, s int32
	var aG, bY, I, aH, aI, aJ, aK, aL, aM, aN, aO, bZ, dD, dE, b0, aP int32
	var b1, b2, b3, J, j, aQ, K, L, b4, dF, dG, b5, dH, dI, b6, dJ int32
	var b7, aR, t, b8, dK, b9, ca, cb, aS, dL, cc, cd, ce, cf, cg, ch int32
	var aT, ci, w, N, cj, x, dM, ck, dN, dO, cl, O, P, aU, aV, cm int32
	var Q, aW, dP, cn, co, aX, dQ, cp, R, cq, dR, cr, S, aY, aZ, cs int32
	var dS, dT, ct, cu, cv, dU, dV, a0, dW, dX, dY, cw, a1, cx, cy, cz int32
	var cA, cB, cC, cD, cE, a2, cF, dZ, d0, T, a3, a4, cG, cH, cI, cJ int32
	var cK, cL, cM, cN, d1, U, a5, cO, cP, d2, d3, V, d4, a6, d5, cQ int32
	var cR, cS, cT, d6, d7, d8, cU, d9, ea, eb, ec int32
	a7 = 0
	cV = m.G0
	W = cV - 32
	m.G0 = W
	cW = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.StepsLeft = b - 1
	a8 = Fn12299(m, l1, cW)
	a = m.M
	b = m.StepsLeft
	if a8 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn12292(m, l2)
	a = m.M
	b = m.StepsLeft
	cX = m.ExcPending
	if cX != 0 {
		goto b
	}
	cY = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	cZ = Fn12299(m, l0, cY)
	a = m.M
	b = m.StepsLeft
	if cZ != 0 {
		goto c
	}
	c0 = *(*int32)(unsafe.Add(a, _consts[37]))
	c1 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a9 = 0
	m.StepsLeft = b - 1
	c2 = Fn12301(m, l1, c0, c1, a9)
	a = m.M
	b = m.StepsLeft
	if c2 == a9 {
		goto h
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	be = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Z = Y + be
	bf = *(*int32)(unsafe.Add(a, uint32(l0)))
	bg = bf + l3
	h = bg + be
	aa = 0 - h
	bh = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ab = a7
	c = a7
	k = h
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bj = ab + bi
	de = int32(*(*uint8)(unsafe.Add(a, uint32(bj))))
	if de != 0 {
		goto j
	}
	al = 1
	bw = c - al
	if aa != bw {
		ab = ab + al
		c = bw
		k = k - al
		goto i
	}
c:
	am = *(*int32)(unsafe.Add(a, _consts[38]))
	dw = *(*int32)(unsafe.Add(a, uint32(am)+12))
	*(*int32)(unsafe.Add(a, uint32(am)+12)) = dw + 1
	*(*int32)(unsafe.Add(a, uint32(l2))) = am
a:
	m.G0 = W + 32
	m.StepsLeft = b
	return a8 ^ 1
b:
	m.StepsLeft = b
	return 0
d:
	an = 0 - f
	bx = 3
	ao = 2
	ap = int32(uint32(an+h+c+bx) >> (uint(ao) % 32))
	i = bp - g
	o = int32(uint32(i+bx) >> (uint(ao) % 32))
	v = ap - o + 1
	by = int32(uint32(ad+4) >> (uint(ao) % 32))
	aq = ap + o + v
	if 9 <= uint32(aq) {
		goto k
	}
	e = W
l:
	A = h - f + c
	bz = k - f
	if uint32(d) < uint32(bz) {
		goto m
	}
	bA = bz
n:
	bB = bA + f
	bC = 0
	bD = k + an
	if uint32(d) < uint32(bD) {
		goto o
	}
	bE = bD
p:
	bF = an - bE + h + c
	p = bC
	ar = bF
	as = (h-bB+c)<<2 + 11032432
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = p + e
	if 4 <= uint32(ar) {
		goto r
	}
	bH = k + (bC - f)
	if uint32(d) < uint32(bH) {
		goto s
	}
	bI = bH
t:
	bJ = bi + bI + (c ^ -1)
	C = A - bF
	if c != aa+bB+p {
		goto u
	}
	aw = C
	bR = bJ
	bS = B
v:
	if aw != 0 {
		goto w
	}
x:
	if uint32(v) < uint32(by) {
		goto y
	}
	bW = by
z:
	bX = 2
	r = ap<<(uint(bX)%32) + e
	G = r + o<<(uint(bX)%32)
	H = i + ac - 1
	s = i
	aG = 0
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if s != 0 {
		goto B
	}
	if o == 1 {
		goto C
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(G-8)))
	b7 = i & 3
	if b7 != 0 {
		goto D
	}
	aR = 4
E:
	t = 2
	b8 = *(*int32)(unsafe.Add(a, uint32(aR<<(uint(t)%32))+uint32(_consts[39])))
	dK = base.I32_div_u_s(dJ, b8)
	b9 = *(*int32)(unsafe.Add(a, uint32((5-aR)<<(uint(t)%32))+uint32(_consts[40])))
	ca = 1
	cb = (o - ca) << (uint(t) % 32)
	aS = r + cb
	dL = *(*int32)(unsafe.Add(a, uint32(aS)))
	cc = dK + b9*dL
	cd = 3
	ce = i + cd
	cf = int32(uint32(ce)>>(uint(t)%32)) - ca
	cg = -4
	ch = e + (A+cd)&cg
	aT = 0
	ci = aT
	w = aT
	N = aT - ce&cg
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if w == v {
		goto e
	}
	cj = (w ^ -1) << 2
	x = r + cj
	dM = *(*int32)(unsafe.Add(a, uint32(x)))
	ck = dM + ci*10000
	dN = *(*int32)(unsafe.Add(a, uint32(x-4)))
	dO = base.I32_div_u_s(dN, b8)
	cl = ck*b9 + dO
	if uint32(cl) < uint32(cc) {
		a0 = 0
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = ck
	O = base.I32_div_u_s(cl, cc)
	P = ch
	aU = cf
	aV = 0
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aU != 0 {
		goto H
	}
	R = cb + (r - o<<(uint(t)%32) - w<<2)
	cq = *(*int32)(unsafe.Add(a, uint32(R)))
	dR = *(*int32)(unsafe.Add(a, uint32(aS)))
	cr = dR*O + aV
	*(*int32)(unsafe.Add(a, uint32(R))) = cq - cr
	if uint32(cr) <= uint32(cq) {
		a0 = O
		goto f
	}
	S = ch
	aY = cf
	aZ = 0
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aY != 0 {
		goto J
	}
	dU = *(*int32)(unsafe.Add(a, uint32(R)))
	dV = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(R))) = dU + (dV + aZ)
	a0 = O - 1
f:
	*(*int32)(unsafe.Add(a, uint32(G+v<<(uint(t)%32)+cj))) = a0
	dW = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = 0
	ci = dW
	w = w + 1
	N = N - 4
	goto F
h:
	c3 = *(*int32)(unsafe.Add(a, uint32(l0)))
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(ba) < uint32(l3) {
		goto K
	}
	X = l3
L:
	m.StepsLeft = b - 1
	bb = Fn12291(m, c3, X)
	a = m.M
	b = m.StepsLeft
	c4 = m.ExcPending
	if c4 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = bb
	c5 = *(*int32)(unsafe.Add(a, uint32(l0)))
	bc = c5 + X
	if bc != 0 {
		goto M
	}
N:
	bd = *(*int32)(unsafe.Add(a, uint32(l2)))
	c8 = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	m.StepsLeft = b - 1
	c9 = Fn12299(m, bd, c8)
	a = m.M
	b = m.StepsLeft
	if c9 != 0 {
		goto O
	}
	db = *(*int32)(unsafe.Add(a, uint32(l2)))
	dc = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	dd = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(db)+16)) = base.B2i32(dc != dd)
	goto a
K:
	X = ba
	goto L
M:
	c6 = *(*int32)(unsafe.Add(a, uint32(bb)+8))
	c7 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	base.MemoryCopy(m, c6, c7, bc)
	goto N
O:
	da = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(da)+16)) = 0
	goto a
j:
	g = 0
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ac = g + bh
	df = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	if df == 0 {
		goto Q
	}
	bk = Z - g
	if uint32(c+h) < uint32(bk) {
		goto c
	}
	ad = bg - Y + c + g
	bl = 1
	bm = bk - bl
	ae = bm
	af = 0
	ag = bh + Z - bl
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ae != 0 {
		goto S
	}
	f = bm
T:
	ah = 1
	y = ad + ah
	if uint32(y) <= uint32(l3) {
		goto U
	}
	bn = bf - Y + c + g + ah
V:
	m.StepsLeft = b - 1
	bo = Fn12291(m, bn, l3)
	a = m.M
	b = m.StepsLeft
	dh = m.ExcPending
	if dh != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = bo
	di = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dj = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = di + dj + c
	bp = Z - f
	if bp-1 != g {
		goto d
	}
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	if dk != 1 {
		goto d
	}
	dl = *(*int32)(unsafe.Add(a, uint32(bo)+8))
	l = dl
	ai = y
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(l3) < uint32(ai) {
		goto X
	}
	dv = 0
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(dv)
	bv = 1
	l = l + bv
	ai = ai + bv
	goto W
Q:
	g = g + 1
	goto P
Y:
	ak = 1
	ae = ae - ak
	af = af + ak
	ag = ag - ak
	goto R
S:
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	if dg == 0 {
		goto Y
	}
	f = af
	goto T
U:
	bn = ah
	goto V
X:
	if uint32(y) < uint32(d) {
		goto Z
	}
	n = d
aa:
	if n != 0 {
		goto ab
	}
ac:
	u = *(*int32)(unsafe.Add(a, uint32(l2)))
	aj = *(*int32)(unsafe.Add(a, uint32(u)))
	if uint32(n) < uint32(aj) {
		goto ad
	}
	bt = *(*int32)(unsafe.Add(a, uint32(u)+4))
	do = *(*int32)(unsafe.Add(a, uint32(u)+8))
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = bt + (l + n) - (do + aj + bt)
ae:
	bu = *(*int32)(unsafe.Add(a, uint32(l2)))
	dp = *(*int32)(unsafe.Add(a, uint32(bu)+4))
	m.StepsLeft = b - 1
	dq = Fn12299(m, bu, dp)
	a = m.M
	b = m.StepsLeft
	if dq != 0 {
		goto af
	}
	ds = *(*int32)(unsafe.Add(a, uint32(l2)))
	dt = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	du = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(ds)+16)) = base.B2i32(dt != du)
	goto a
Z:
	n = y
	goto aa
ab:
	base.MemoryCopy(m, l, bj, n)
	goto ac
ad:
	z = n
	bq = aj
	br = u
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if !(uint32(bq) <= uint32(z)) {
		dm = 0
		*(*uint8)(unsafe.Add(a, uint32(l+z))) = uint8(dm)
		bs = *(*int32)(unsafe.Add(a, uint32(l2)))
		dn = *(*int32)(unsafe.Add(a, uint32(bs)))
		z = z + 1
		bq = dn
		br = bs
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(br)+4)) = 0
	goto ae
af:
	dr = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(dr)+16)) = 0
	goto a
k:
	m.StepsLeft = b - 1
	dx = Fn5017(m, aq, 4, 0)
	a = m.M
	b = m.StepsLeft
	dy = m.ExcPending
	if dy != 0 {
		goto b
	}
	e = dx
	goto l
m:
	bA = d
	goto n
o:
	bE = d
	goto p
r:
	*(*int32)(unsafe.Add(a, uint32(B))) = 0
	bG = 4
	p = p + bG
	ar = ar - bG
	as = as - 16
	goto q
s:
	bI = d
	goto t
u:
	bK = 0
	*(*int32)(unsafe.Add(a, uint32(B))) = bK
	bL = k - f
	if uint32(d) < uint32(bL) {
		goto ah
	}
	bM = bL
ai:
	bN = aa + (f + bM) - c + p + 4
	if uint32(bN) < uint32(C) {
		goto aj
	}
	at = C
ak:
	dz = *(*int32)(unsafe.Add(a, uint32(as)))
	au = 0
	av = dz
	bO = bK
	D = bJ
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(at) <= uint32(au) {
		goto am
	}
	dA = int32(*(*int8)(unsafe.Add(a, uint32(D))))
	bP = av*dA + bO
	*(*int32)(unsafe.Add(a, uint32(B))) = bP
	bQ = 1
	au = au + bQ
	av = av * 10
	bO = bP
	D = D - bQ
	goto al
ah:
	bM = d
	goto ai
aj:
	at = bN
	goto ak
am:
	aw = C - at
	bR = D
	bS = p + e + 4
	goto v
w:
	E = bR
	q = aw
	ax = 0
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if q == 0 {
		goto x
	}
	bT = 4
	if uint32(bT) <= uint32(q) {
		goto ao
	}
	F = q
ap:
	if uint32(q) <= 3 {
		goto aq
	}
	m.StepsLeft = b - 1
	dC = Fn12305(m, E-3)
	a = m.M
	b = m.StepsLeft
	bV = dC
ar:
	*(*int32)(unsafe.Add(a, uint32(bS+ax<<2))) = bV
	E = E - F
	q = q - F
	ax = ax + 1
	goto an
ao:
	F = bT
	goto ap
aq:
	az = 0
	aB = 1
	aD = F
	aF = E
	ay = az
	aA = aB
	aC = aD
	aE = aF
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aC == 0 {
		bV = ay
		goto ar
	}
	bU = 1
	dB = int32(*(*int8)(unsafe.Add(a, uint32(aE))))
	az = aA*dB + ay
	aB = aA * 10
	aD = aC - bU
	aF = aE - bU
	ay = az
	aA = aB
	aC = aD
	aE = aF
	goto as
y:
	bW = v
	goto z
B:
	bY = 4
	if uint32(bY) <= uint32(s) {
		goto at
	}
	I = s
au:
	if uint32(s) <= 3 {
		goto av
	}
	m.StepsLeft = b - 1
	dE = Fn12305(m, H-3)
	a = m.M
	b = m.StepsLeft
	b0 = dE
aw:
	*(*int32)(unsafe.Add(a, uint32(r+aG<<2))) = b0
	H = H - I
	s = s - I
	aG = aG + 1
	goto A
at:
	I = bY
	goto au
av:
	aI = 0
	aK = 1
	aM = I
	aO = H
	aH = aI
	aJ = aK
	aL = aM
	aN = aO
ax:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aL == 0 {
		b0 = aH
		goto aw
	}
	bZ = 1
	dD = int32(*(*int8)(unsafe.Add(a, uint32(aN))))
	aI = aJ*dD + aH
	aK = aJ * 10
	aM = aL - bZ
	aO = aN - bZ
	aH = aI
	aJ = aK
	aL = aM
	aN = aO
	goto ax
e:
	cw = 1
	a1 = 2
	cx = int32(uint32(ad+4) >> (uint(a1) % 32))
	cy = 3
	cz = A + cy
	cA = i + cy
	cB = int32(uint32(cz)>>(uint(a1)%32)) - int32(uint32(cA)>>(uint(a1)%32)) + cw
	if uint32(cx) < uint32(cB) {
		goto ay
	}
	cC = cB
az:
	cD = -4
	cE = 1
	a2 = *(*int32)(unsafe.Add(a, uint32(l2)))
	cF = *(*int32)(unsafe.Add(a, uint32(a2)+8))
	dZ = *(*int32)(unsafe.Add(a, uint32(a2)))
	d0 = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	T = cF + dZ + d0 - cE
	a3 = cw - cC
	a4 = e + cz&cD + cA&cD
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if a3 != 0 {
		goto aB
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(G+(bW-cE)<<2)))
	U = T
	a5 = d1
aC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(cF) <= uint32(U) {
		goto aD
	}
	if 9 <= uint32(aq) {
		goto aE
	}
aF:
	V = *(*int32)(unsafe.Add(a, uint32(l2)))
	d4 = *(*int32)(unsafe.Add(a, uint32(V)+8))
	a6 = d4
aG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(a6))))
	if d5 != 0 {
		goto g
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(V)))
	if uint32(cQ) < 2 {
		goto g
	}
	cR = 1
	*(*int32)(unsafe.Add(a, uint32(V))) = cQ - cR
	cS = a6 + cR
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = cS
	a6 = cS
	goto aG
aH:
	dX = *(*int32)(unsafe.Add(a, uint32(e)))
	dY = base.I32_div_u_s(dX, J)
	*(*int32)(unsafe.Add(a, uint32(G))) = dY
	goto e
C:
	aP = 3
	b1 = A + aP
	b2 = 2
	b3 = int32(uint32(b1) >> (uint(b2) % 32))
	J = *(*int32)(unsafe.Add(a, uint32(r)))
	j = e + b1&-4 - 8
	aQ = b3 - int32(uint32(i+aP)>>(uint(b2)%32))
	K = e + b3<<(uint(aP)%32)
aI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aQ == 0 {
		goto aH
	}
	L = j + 4
	b4 = *(*int32)(unsafe.Add(a, uint32(L)))
	if uint32(b4) < uint32(J) {
		goto aJ
	}
	b5 = base.I32_div_u_s(b4, J)
	*(*int32)(unsafe.Add(a, uint32(K))) = b5
	dH = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(L))) = 0
	dI = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = dI + (dH-b5*J)*10000
aK:
	b6 = 4
	j = j - b6
	aQ = aQ - 1
	K = K - b6
	goto aI
aJ:
	*(*int32)(unsafe.Add(a, uint32(K))) = 0
	dF = *(*int32)(unsafe.Add(a, uint32(j)))
	dG = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(j))) = dF + dG*10000
	goto aK
D:
	aR = b7
	goto E
H:
	cm = P + N
	Q = *(*int32)(unsafe.Add(a, uint32(cm)))
	aW = 10000
	dP = *(*int32)(unsafe.Add(a, uint32(P)))
	cn = dP*O + aV
	co = base.I32_div_u_s(cn, aW)
	aX = cn - co*aW
	dQ = base.B2i32(uint32(Q) < uint32(aX))
	if uint32(Q) < uint32(aX) {
		goto aL
	}
	cp = Q
aM:
	*(*int32)(unsafe.Add(a, uint32(cm))) = cp - aX
	P = P + 4
	aU = aU - 1
	aV = co + dQ
	goto G
aL:
	cp = Q + aW
	goto aM
J:
	cs = S + N
	dS = *(*int32)(unsafe.Add(a, uint32(cs)))
	dT = *(*int32)(unsafe.Add(a, uint32(S)))
	ct = dS + (dT + aZ)
	cu = 10000
	cv = base.I32_div_u_s(ct, cu)
	*(*int32)(unsafe.Add(a, uint32(cs))) = ct - cv*cu
	S = S + 4
	aY = aY - 1
	aZ = cv
	goto I
ay:
	cC = cx
	goto az
aB:
	cG = *(*int32)(unsafe.Add(a, uint32(a4)))
	cH = 100
	cI = base.I32_div_u_s(cG, cH)
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(cG-cI*cH)+uint32(_consts[41]))))
	cK = 4
	cL = 3855
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(cI)+uint32(_consts[41]))))
	*(*int32)(unsafe.Add(a, uint32(T-3))) = (cJ<<(uint(cK)%32)|cJ)&cL<<16 | (cM<<(uint(cK)%32)|cM)&cL
	cN = 4
	T = T - cN
	a3 = a3 + 1
	a4 = a4 + cN
	goto aA
aD:
	cO = 10
	cP = base.I32_div_u_s(a5, cO)
	d2 = a5 - cP*cO
	*(*uint8)(unsafe.Add(a, uint32(U))) = uint8(d2)
	U = U - 1
	a5 = cP
	goto aC
aE:
	m.StepsLeft = b - 1
	Fn4966(m, e)
	a = m.M
	b = m.StepsLeft
	d3 = m.ExcPending
	if d3 != 0 {
		goto b
	}
	goto aF
aN:
	cT = *(*int32)(unsafe.Add(a, uint32(l2)))
	d6 = *(*int32)(unsafe.Add(a, uint32(cT)+4))
	m.StepsLeft = b - 1
	d7 = Fn12299(m, cT, d6)
	a = m.M
	b = m.StepsLeft
	if d7 != 0 {
		goto aO
	}
	ea = *(*int32)(unsafe.Add(a, uint32(l2)))
	eb = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ec = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(ea)+16)) = base.B2i32(eb != ec)
	goto a
g:
	goto aN
aO:
	d8 = *(*int32)(unsafe.Add(a, uint32(l2)))
	cU = 0
	*(*int32)(unsafe.Add(a, uint32(d8)+16)) = cU
	d9 = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(d9)+4)) = cU
	goto a
}
func Fn13273(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, aY, aZ, at, bV, a0, Z, bW, a1, a2, a3, bX, bY, bZ, b0, b1 int32
	var b2, b3, s, aa, t, a4, a5, n, a6, a7, b4, b5, b6, b7, b8, b9 int32
	var au, av, aw, ca, ab, D, E, c, u, f, i, F, j, cb, cc, cd int32
	var a8, G, a9, ce, H, ba, cf, bb, I, J, bc, v, cg, ch, ac, ci int32
	var ad, ax, ay, bd, cj, be, K, bf, ck, ae, cl, h, az, cm, cn, bg int32
	var co, e, cp, bh, L, N, bi, cq, aA, cr, cs, aB, aC, bj, af, bk int32
	var O, ct, cu, cv, cw, bl, P, ag, aD, cx, o, bm, Q, cy, cz, cA int32
	var cB, bn, cC, bo, bp, bq, p, cD, cE, aE, w, cF, cG, ah, aF, aG int32
	var br, cH, bs, R, cI, bt, bu, cJ, cK, aH, cL, bv, cM, S, cN, l int32
	var aI, cO, cP, bw, cQ, g, cR, bx, T, by, bz, cS, bA, bB, U, V int32
	var cT, bC, ai, aj, bD, q, W, X, x, aJ, Y, ak, d, al, y, aK int32
	var bE, bF, aL, cU, z, A, cV, cW, cX, bG, bH, am, cY, bI, an, bJ int32
	var aM, bK, bL, aN, bM, cZ, c0, bN, aO, bO, c1, c2, c3, c4, c5, c6 int32
	var c7, aP, aQ, B, c8, c9, da, db, dc, dd, de, df, dg, aR, bP, bQ int32
	var dh, di, C, ao, ap, aq, ar, as, bR, bS, dj, dk, k, dl, dm, bT int32
	var aS, bU, aT, aU, dn, do, aV int32
	var aW, aX int64
	_ = bZ
	r = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if r == 0 {
		goto d
	}
	aY = *(*int32)(unsafe.Add(a, uint32(r)))
	if aY == 0 {
		goto d
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)+8))
	if aZ == 0 {
		goto d
	}
	at = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	if at == 0 {
		goto d
	}
	bV = *(*int32)(unsafe.Add(a, uint32(at)+8))
	a0 = bV + 1
	if a0 == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(at)+8)) = a0
d:
	if l2 != r {
		goto D
	}
	m.StepsLeft = b - 1
	Fn5470(m, l0)
	a = m.M
	b = m.StepsLeft
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	aV = 1
t:
	m.StepsLeft = b
	return aV
D:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if Z == 0 {
		goto l
	}
	bW = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	a1 = bW + 1
	if a1 != 0 {
		goto E
	}
	a3 = Z
F:
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(a3)+24)))
	if bX != 2 {
		goto l
	}
	m.StepsLeft = b - 1
	Fn5470(m, l0)
	a = m.M
	b = m.StepsLeft
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	bZ = Fn5459(m, l0, l2)
	a = m.M
	b = m.StepsLeft
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)+12))
	m.StepsLeft = b - 1
	Fn12420(m, b2+8, l0)
	a = m.M
	b = m.StepsLeft
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	as = l0
	bR = l1
G:
	bS = *(*int32)(unsafe.Add(a, uint32(bR)+4))
	m.StepsLeft = b - 1
	Fn13274(m, as, bS)
	a = m.M
	b = m.StepsLeft
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	dk = *(*int32)(unsafe.Add(a, uint32(as)+12))
	k = dk
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if k == 0 {
		aV = 1
		goto t
	}
	m.StepsLeft = b - 1
	Fn13274(m, k, bS)
	a = m.M
	b = m.StepsLeft
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	dm = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if dm == 1 {
		goto H
	}
I:
	aS = k
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bU = *(*int32)(unsafe.Add(a, uint32(aS)+24))
	if bU != 0 {
		k = bU
		goto h
	}
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+20))
	if as == aT {
		goto K
	}
	if aT != 0 {
		aS = aT
		goto J
	}
	aU = 0
	m.StepsLeft = b - 1
	Fn4505(m, aU, 8902563, aU)
	a = m.M
	b = m.StepsLeft
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	k = aU
	goto h
l:
	s = 0
	aa = -1
	if base.B2i32(l0 == s)|base.B2i32(l2 == s) != 0 {
		C = aa
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if t == 18 {
		C = aa
		goto b
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if r == 0 {
		goto L
	}
	if a4 != r {
		C = aa
		goto b
	}
	a5 = r
M:
	if l2 == a5 {
		C = aa
		goto b
	}
	if uint32(t) <= 11 {
		goto N
	}
O:
	ao = l0
	ap = l1
	aq = s
	ar = 1
m:
	if ar != 0 {
		aV = aq
		goto t
	}
	as = ao
	bR = ap
	goto G
E:
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if a2 == 0 {
		goto l
	}
	a3 = a2
	goto F
a:
	m.StepsLeft = b
	return 0
b:
	ao = l0
	ap = l1
	aq = s
	ar = C
	goto m
L:
	a5 = a4
	goto M
P:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	a6 = 0
	a7 = base.B2i32(n == a6)
	if a7|a7 == a6 {
		goto Q
	}
R:
	switch t - 1 {
	case 0:
		goto S
	case 1:
		goto T
	default:
	}
	m.StepsLeft = b - 1
	dh = Fn5460(m, l0, l2)
	a = m.M
	b = m.StepsLeft
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	C = dh
	goto b
N:
	if int32(1)<<(uint(t)%32)&446 != 0 {
		goto P
	}
	if t == 11 {
		C = 2
		goto b
	}
	goto O
Q:
	if t == 2 {
		goto U
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if l0 == b6 {
		goto V
	}
W:
	b8 = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if b8 != l0 {
		goto n
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = b9
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 0
	au = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	av = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if av != 0 {
		goto X
	}
Y:
	if au != 0 {
		goto Z
	}
aa:
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = 0
	goto R
U:
	b4 = *(*int32)(unsafe.Add(a, uint32(n)+44))
	if b4 != l0 {
		goto n
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(n)+44)) = b5
	goto n
V:
	b7 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = b7
	goto W
X:
	*(*int32)(unsafe.Add(a, uint32(av)+28)) = au
	goto Y
Z:
	*(*int32)(unsafe.Add(a, uint32(au)+24)) = av
	goto aa
T:
	c5 = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if l2 == c5 {
		goto ab
	}
	m.StepsLeft = b - 1
	c6 = Fn5459(m, l0, l2)
	a = m.M
	b = m.StepsLeft
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	aP = c6
ac:
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if aQ != 0 {
		goto ad
	}
	bQ = aP
ae:
	ao = l0
	ap = l1
	aq = s
	ar = bQ
	goto m
S:
	aw = 0
	ca = m.G0
	ab = ca - 16
	m.G0 = ab
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = aw
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = aw
	D = l0
	E = l1
	c = l0
	u = aw
	f = ab
	i = -1
	F = s
	j = l2
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cb = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if j == cb {
		goto af
	}
	m.StepsLeft = b - 1
	cc = Fn5460(m, c, j)
	a = m.M
	b = m.StepsLeft
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	if cc < 0 {
		goto ag
	}
	a8 = u
ah:
	G = a8
ai:
	a9 = -1
	ce = *(*int32)(unsafe.Add(a, uint32(c)+4))
	switch ce - 1 {
	case 0:
		goto aj
	case 1:
		aA = i
		goto u
	case 2, 3, 4, 6, 7:
		goto ak
	default:
		ai = a9
		aj = i
	case 18, 19:
		q = D
		W = E
		X = a9
		x = f
		aJ = i
		Y = F
		ak = j
		goto v
	}
w:
	bD = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if bD != 0 {
		c = bD
		u = ai
		i = aj
		goto i
	}
	q = D
	W = E
	X = ai
	x = f
	aJ = aj
	Y = F
	ak = j
v:
	d = *(*int32)(unsafe.Add(a, uint32(x)+12))
	if q != c {
		goto al
	}
am:
	if d != 0 {
		goto an
	}
ao:
	m.G0 = x + 16
	ao = q
	ap = W
	aq = Y
	ar = X
	goto m
af:
	G = u
	goto ai
ag:
	a8 = -1
	goto ah
o:
	cT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if cT != 1 {
		ai = U
		aj = V
		goto w
	}
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = 0
	bC = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if bC != 0 {
		c = bC
		u = U
		i = V
		goto i
	}
	ai = U
	aj = V
	goto w
x:
	if aC == 0 {
		goto p
	}
	bk = *(*int32)(unsafe.Add(a, uint32(aC)))
	if bk == 0 {
		goto p
	}
	O = bk
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ct = *(*int32)(unsafe.Add(a, uint32(O)+16))
	if ct != -1 {
		goto y
	}
	cu = *(*int32)(unsafe.Add(a, uint32(af)))
	cv = *(*int32)(unsafe.Add(a, uint32(O)+8))
	if cu != cv {
		goto y
	}
	cw = *(*int32)(unsafe.Add(a, uint32(O)+12))
	bA = aB
	bB = cw
aq:
	*(*int32)(unsafe.Add(a, uint32(af))) = bB
	U = bA
	V = bj
	goto o
u:
	cr = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if cr == 0 {
		goto ar
	}
	cs = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aB = G
	aC = cs
	bj = aA
	af = c + 36
	goto x
ak:
	q = D
	W = E
	X = G
	x = f
	aJ = i
	Y = F
	ak = j
	goto v
aj:
	H = i + 1
	ba = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if ba == 0 {
		aA = H
		goto u
	}
	cf = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bb = G
	I = cf
	J = ba
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if I != 0 {
		goto at
	}
	ck = *(*int32)(unsafe.Add(a, _consts[35]))
	m.StepsLeft = b - 1
	ae = m.T0[ck].(func(*base.Module, int32) int32)(m, 12)
	a = m.M
	b = m.StepsLeft
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	if ae == 0 {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(ae))) = 0
	h = ae
z:
	az = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if az != 0 {
		goto av
	}
	cn = *(*int32)(unsafe.Add(a, _consts[35]))
	m.StepsLeft = b - 1
	bg = m.T0[cn].(func(*base.Module, int32) int32)(m, 24)
	a = m.M
	b = m.StepsLeft
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	if bg != 0 {
		e = bg
		goto A
	}
	L = -1
	N = h
B:
	bi = *(*int32)(unsafe.Add(a, uint32(J)))
	if bi != 0 {
		bb = L
		I = N
		J = bi
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = N
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	cq = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if cq != 0 {
		goto aw
	}
	U = L
	V = H
	goto o
at:
	bc = *(*int32)(unsafe.Add(a, uint32(I)))
	if bc == 0 {
		h = I
		goto z
	}
	v = bc
ax:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cg = *(*int32)(unsafe.Add(a, uint32(v)+20))
	if cg < -1 {
		goto q
	}
	ch = *(*int32)(unsafe.Add(a, uint32(v)+16))
	if ch != -1 {
		goto q
	}
	ac = *(*int32)(unsafe.Add(a, uint32(J)+12))
	ci = *(*int32)(unsafe.Add(a, uint32(v)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(ci)+12))
	if ac != ad {
		goto ay
	}
az:
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = H
q:
	bf = *(*int32)(unsafe.Add(a, uint32(v)))
	if bf != 0 {
		v = bf
		goto ax
	}
	h = I
	goto z
ay:
	if ac == ad {
		goto aA
	}
	if ac == 0 {
		goto aB
	}
	if ad == 0 {
		goto aC
	}
	ax = ac
	ay = ad
aD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	if bd != cj {
		goto aE
	}
	be = 1
	if bd != 0 {
		ax = ax + be
		ay = ay + be
		goto aD
	}
	K = 1
j:
	if K == 0 {
		goto q
	}
	goto az
aA:
	K = 1
	goto j
aB:
	K = 0
	goto j
aC:
	K = 0
	goto j
aE:
	K = 0
	goto j
au:
	L = -1
	N = 0
	goto B
A:
	aW = 0
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = aW
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = aW
	*(*int64)(unsafe.Add(a, uint32(e))) = aW
	cp = *(*int32)(unsafe.Add(a, uint32(h)))
	if cp == 0 {
		goto aF
	}
	bh = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = bh
	*(*int32)(unsafe.Add(a, uint32(bh))) = e
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = e
aG:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = H
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = J
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = J
	L = bb
	N = h
	goto B
av:
	cm = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = cm
	e = az
	goto A
aF:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(h))) = e
	goto aG
aw:
	aB = L
	aC = N
	bj = H
	af = c + 36
	goto x
ar:
	U = G
	V = aA
	goto o
p:
	P = -1
	ag = f + 8
	aD = f + 12
	cx = *(*int32)(unsafe.Add(a, uint32(c)+4))
	o = *(*int32)(unsafe.Add(a, uint32(af)))
	if o == 0 {
		T = P
		goto e
	}
	bm = 0
	*(*int32)(unsafe.Add(a, uint32(ag))) = bm
	Q = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if Q == bm {
		goto f
	}
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if cy != 120 {
		goto f
	}
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+1)))
	if cz != 109 {
		goto f
	}
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+2)))
	if cA != 108 {
		goto f
	}
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+3)))
	if cB != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	bn = Fn5481(m, j)
	a = m.M
	b = m.StepsLeft
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = bn
	if bn != 0 {
		goto aH
	}
	bo = -1
aI:
	by = bo
aJ:
	if by == -1 {
		goto aK
	}
	bz = aB
aL:
	cS = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bA = bz
	bB = cS
	goto aq
y:
	bl = *(*int32)(unsafe.Add(a, uint32(O)))
	if bl != 0 {
		O = bl
		goto ap
	}
	goto p
e:
	by = T
	goto aJ
f:
	bp = *(*int32)(unsafe.Add(a, uint32(aD)))
	if bp == 0 {
		goto r
	}
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	if bq == 0 {
		goto r
	}
	p = bq
aM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cD = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if cD < -1 {
		goto c
	}
	cE = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if cE != -1 {
		goto c
	}
	aE = *(*int32)(unsafe.Add(a, uint32(p)+12))
	w = *(*int32)(unsafe.Add(a, uint32(aE)+8))
	if w == 0 {
		goto c
	}
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if cF == 0 {
		goto c
	}
	if cx == 2 {
		goto aN
	}
aO:
	ah = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if ah != w {
		goto aP
	}
	bt = aE
aQ:
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(ag))) = bt
aR:
	T = 0
	goto e
aH:
	bo = 0
	goto aI
r:
	cJ = *(*int32)(unsafe.Add(a, uint32(o)+8))
	cK = *(*int32)(unsafe.Add(a, uint32(o)+12))
	m.StepsLeft = b - 1
	aH = Fn5513(m, j, cJ, cK)
	a = m.M
	b = m.StepsLeft
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	if aH == 0 {
		T = P
		goto e
	}
	bv = *(*int32)(unsafe.Add(a, uint32(aD)))
	if bv == 0 {
		goto aS
	}
	l = bv
aT:
	aI = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if aI != 0 {
		goto aU
	}
	cP = *(*int32)(unsafe.Add(a, _consts[35]))
	m.StepsLeft = b - 1
	bw = m.T0[cP].(func(*base.Module, int32) int32)(m, 24)
	a = m.M
	b = m.StepsLeft
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	if bw == 0 {
		T = P
		goto e
	}
	g = bw
aV:
	aX = 0
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = aX
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = aX
	*(*int64)(unsafe.Add(a, uint32(g))) = aX
	cR = *(*int32)(unsafe.Add(a, uint32(l)))
	if cR == 0 {
		goto aW
	}
	bx = *(*int32)(unsafe.Add(a, uint32(l)+4))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = bx
	*(*int32)(unsafe.Add(a, uint32(bx))) = g
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = g
aX:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = aH
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = o
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = -8589934593
	*(*int32)(unsafe.Add(a, uint32(ag))) = aH
	goto aR
c:
	bu = *(*int32)(unsafe.Add(a, uint32(p)))
	if bu != 0 {
		p = bu
		goto aM
	}
	goto r
aN:
	cG = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	if cG == 0 {
		goto c
	}
	goto aO
aP:
	if w == ah {
		goto aY
	}
	if w == 0 {
		goto aZ
	}
	if ah == 0 {
		goto a0
	}
	aF = w
	aG = ah
a1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	br = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(aG))))
	if br != cH {
		goto a2
	}
	bs = 1
	if br != 0 {
		aF = aF + bs
		aG = aG + bs
		goto a1
	}
	R = 1
k:
	if R == 0 {
		goto c
	}
	cI = *(*int32)(unsafe.Add(a, uint32(p)+12))
	bt = cI
	goto aQ
aY:
	R = 1
	goto k
aZ:
	R = 0
	goto k
a0:
	R = 0
	goto k
a2:
	R = 0
	goto k
aS:
	cM = *(*int32)(unsafe.Add(a, _consts[35]))
	m.StepsLeft = b - 1
	S = m.T0[cM].(func(*base.Module, int32) int32)(m, 12)
	a = m.M
	b = m.StepsLeft
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	if S == 0 {
		T = P
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(S))) = 0
	*(*int32)(unsafe.Add(a, uint32(aD))) = S
	l = S
	goto aT
aU:
	cO = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = cO
	g = aI
	goto aV
aW:
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(l))) = g
	goto aX
aK:
	bz = P
	goto aL
al:
	al = c
	y = aJ
a3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aK = *(*int32)(unsafe.Add(a, uint32(al)+4))
	bE = 0
	if base.B2i32(20 < uint32(aK))|base.B2i32(int32(1)<<(uint(aK)%32)&1572866 == bE) == bE {
		goto a4
	}
	an = y
a5:
	bJ = *(*int32)(unsafe.Add(a, uint32(al)+24))
	if bJ != 0 {
		D = q
		E = W
		c = bJ
		u = X
		f = x
		i = an
		F = Y
		j = ak
		goto i
	}
	aM = *(*int32)(unsafe.Add(a, uint32(al)+20))
	if aK == 2 {
		goto a6
	}
a7:
	if q != aM {
		al = aM
		y = an
		goto a3
	}
	goto am
a4:
	if d == 0 {
		goto s
	}
	bF = *(*int32)(unsafe.Add(a, uint32(d)))
	if bF == 0 {
		goto s
	}
	aL = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if aL != 0 {
		goto a8
	}
	bH = bF
a9:
	am = bH
ba:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cY = *(*int32)(unsafe.Add(a, uint32(am)+16))
	if y <= cY {
		goto bb
	}
bc:
	bI = *(*int32)(unsafe.Add(a, uint32(am)))
	if bI != 0 {
		am = bI
		goto ba
	}
s:
	an = y - 1
	goto a5
a8:
	cU = *(*int32)(unsafe.Add(a, uint32(aL)+20))
	if cU < y {
		goto C
	}
	z = aL
bd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if A == 0 {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = 0
	cW = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(z))) = cW
	cX = *(*int32)(unsafe.Add(a, uint32(A)+20))
	if y <= cX {
		z = A
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = A
C:
	bG = *(*int32)(unsafe.Add(a, uint32(d)))
	if bG == 0 {
		goto s
	}
	bH = bG
	goto a9
be:
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = A
	cV = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(z))) = cV
	goto C
bb:
	*(*int32)(unsafe.Add(a, uint32(am)+16)) = -1
	goto bc
a6:
	bK = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	if bK != 0 {
		D = q
		E = W
		c = bK
		u = X
		f = x
		i = an
		F = Y
		j = ak
		goto i
	}
	goto a7
an:
	bL = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bL != 0 {
		goto bf
	}
bg:
	bN = *(*int32)(unsafe.Add(a, uint32(d)))
	if bN != 0 {
		goto bh
	}
bi:
	c3 = *(*int32)(unsafe.Add(a, _consts[36]))
	m.StepsLeft = b - 1
	m.T0[c3].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	goto ao
bf:
	aN = bL
bj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bM = *(*int32)(unsafe.Add(a, uint32(aN)))
	cZ = *(*int32)(unsafe.Add(a, _consts[36]))
	m.StepsLeft = b - 1
	m.T0[cZ].(func(*base.Module, int32))(m, aN)
	a = m.M
	b = m.StepsLeft
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	if bM != 0 {
		aN = bM
		goto bj
	}
	goto bg
bh:
	aO = bN
bk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bO = *(*int32)(unsafe.Add(a, uint32(aO)))
	c1 = *(*int32)(unsafe.Add(a, _consts[36]))
	m.StepsLeft = b - 1
	m.T0[c1].(func(*base.Module, int32))(m, aO)
	a = m.M
	b = m.StepsLeft
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	if bO != 0 {
		aO = bO
		goto bk
	}
	goto bi
ab:
	aP = 0
	goto ac
ad:
	B = *(*int32)(unsafe.Add(a, uint32(aQ)+12))
	if B == 0 {
		goto g
	}
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if c8 != 120 {
		goto g
	}
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(B)+1)))
	if c9 != 109 {
		goto g
	}
	da = int32(*(*uint8)(unsafe.Add(a, uint32(B)+2)))
	if da != 108 {
		goto g
	}
	db = int32(*(*uint8)(unsafe.Add(a, uint32(B)+3)))
	if db != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	dc = Fn5481(m, l2)
	a = m.M
	b = m.StepsLeft
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	aR = dc
bl:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = aR
	if aR != 0 {
		goto bm
	}
	bP = -1
bn:
	bQ = bP
	goto ae
g:
	de = *(*int32)(unsafe.Add(a, uint32(aQ)+8))
	m.StepsLeft = b - 1
	df = Fn5513(m, l2, de, B)
	a = m.M
	b = m.StepsLeft
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	aR = df
	goto bl
bm:
	bP = aP
	goto bn
H:
	bT = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if bT != 0 {
		k = bT
		goto h
	}
	goto I
K:
	k = 0
	goto h
}
func Fn13743(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aJ, cA, h, bm, cB, am, bn, cC, aK, aL, aM, bo, bp, bq, K, cD int32
	var cE, br, L, cF, cG, bs, f, an, bt, U, bu, aN, bv, y, cH, cI int32
	var bw, bx, by, bz, bA, V, bB, bC, cJ, G, H, N, O, z, c, d int32
	var e, W, X, A, I, P, ao, Q, J, s, t, k, l, w, x, B int32
	var C, aO, Y, n, bD, ap, bE, o, bF, p, cK, u, i, cL, v, j int32
	var aq, q, r, cM, bG, cN, bH, cO, cP, bI, cQ, cR, cS, aP, cT, cU int32
	var cV, ar, cW, as, cX, at, au, bJ, cY, cZ, c0, aQ, aR, aS, aT, c1 int32
	var D, E, bK, bL, bM, aU, bN, bO, c2, c3, bP, c4, c5, bQ, c6, c7 int32
	var c8, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9 int32
	var ba, c9, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4 int32
	var b5, b6, b7, b8, Z, av, aa, aw, ax, ay, az, aA, bb, aB, aC, ab int32
	var ac, ad, ae, af, ag, ah, ai, bc, aD, da, db, aE, b9, dc, dd, R int32
	var ca, cb, bd, aF, be, cc, cd, de, ce, df, cf, dg, cg, ch, dh, aG int32
	var aj, ci, cj, g, ck, di, cl, S, bf, bg, cm, cn, bh, dj, dk, bi int32
	var co, cp, dl, cq, aH, bj, cr, F, cs, dm, aI, ak, bk, al, ct, dn int32
	var do, dp, cu, cv, dq, dr, cw, ds, dt, du, cx, cy, dv, dw, cz, T int32
	var bl, dx, dy, dz, dA, dB, dC, dD, dE int64
	_, _, _, _ = cK, cL, cV, cW
	aJ = 0
	cA = m.G0
	h = cA - 32
	m.G0 = h
	bm = *(*int32)(unsafe.Add(a, uint32(l0)))
	cB = *(*int32)(unsafe.Add(a, uint32(l0)+2756))
	am = l0 + l1*1348
	*(*int32)(unsafe.Add(a, uint32(am)+52)) = aJ
	bl = 0
	*(*int64)(unsafe.Add(a, uint32(h))) = bl
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = bl
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = bl
	*(*int32)(unsafe.Add(a, uint32(h)+23)) = aJ
	bn = *(*int32)(unsafe.Add(a, uint32(am)+76))
	cC = *(*int32)(unsafe.Add(a, uint32(cB)+44))
	aK = base.I32_div_u_s(cC, int32(14))
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	bo = aL + aM*40
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if l1 == aJ {
		goto m
	}
	if aM <= 0 {
		goto c
	}
	L = aL
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cF = int32(*(*int16)(unsafe.Add(a, uint32(L+14))))
	*(*int32)(unsafe.Add(a, uint32(L+24))) = cF
	cG = int32(*(*int16)(unsafe.Add(a, uint32(L+12))))
	*(*int32)(unsafe.Add(a, uint32(L+28))) = cG
	bs = L + 40
	if uint32(bs) < uint32(bo) {
		L = bs
		goto n
	}
c:
	f = am + 52
	if 0 < bp {
		goto o
	}
p:
	aH = 0
	bj = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if bj == aH {
		T = aH
		goto a
	}
	cr = *(*int32)(unsafe.Add(a, uint32(f)))
	if cr == 0 {
		T = aH
		goto a
	}
	F = bj
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cs = *(*int32)(unsafe.Add(a, uint32(F+36)))
	dm = *(*int32)(unsafe.Add(a, uint32(cs)+36))
	aI = *(*int32)(unsafe.Add(a, uint32(dm)+28))
	ak = *(*int32)(unsafe.Add(a, uint32(cs)+28))
	bk = *(*int32)(unsafe.Add(a, uint32(F+40)))
	al = *(*int32)(unsafe.Add(a, uint32(bk)+28))
	if ak < al {
		goto r
	}
	if ak < aI {
		goto s
	}
t:
	du = *(*int32)(unsafe.Add(a, uint32(bk)+32))
	cx = *(*int32)(unsafe.Add(a, uint32(du)+28))
	if al <= cx {
		goto d
	}
	cy = F + 10
	dv = int32(*(*uint16)(unsafe.Add(a, uint32(cy))))
	dw = dv + int32(uint32(al-cx)>>1)
	*(*uint16)(unsafe.Add(a, uint32(cy))) = uint16(dw)
d:
	cz = F + 44
	if uint32(cz) < uint32(bj+cr*44) {
		F = cz
		goto q
	}
	T = aH
a:
	m.G0 = h + 32
	m.StepsLeft = b
	return T
m:
	if aM <= 0 {
		goto c
	}
	K = aL
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cD = int32(*(*int16)(unsafe.Add(a, uint32(K+12))))
	*(*int32)(unsafe.Add(a, uint32(K+24))) = cD
	cE = int32(*(*int16)(unsafe.Add(a, uint32(K+14))))
	*(*int32)(unsafe.Add(a, uint32(K+28))) = cE
	br = K + 40
	if uint32(br) < uint32(bo) {
		K = br
		goto u
	}
	goto c
o:
	an = am + 80
	bt = bn >> 31
	U = bn ^ bt - bt
	bu = 0
	aN = bq
	bv = U
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = *(*int32)(unsafe.Add(a, uint32(aN)))
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if cH&64 != 0 {
		goto w
	}
	cI = *(*int32)(unsafe.Add(a, uint32(y)+36))
	bw = int32(*(*int8)(unsafe.Add(a, uint32(cI)+3)))
	bx = bw >> 31
	if bw^bx-bx != U {
		goto x
	}
	by = int32(*(*int8)(unsafe.Add(a, uint32(y)+3)))
	bz = by >> 31
	if by^bz-bz != U {
		goto y
	}
	bA = y
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	V = *(*int32)(unsafe.Add(a, uint32(bA)+36))
	bB = int32(*(*int8)(unsafe.Add(a, uint32(V)+3)))
	bC = bB >> 31
	if bB^bC-bC != U {
		goto A
	}
	if y != V {
		bA = V
		goto z
	}
	G = V
b:
	H = 0
	N = -32000
	O = 32000
	z = O
	c = bu
	d = G
	e = H
	W = H
	X = H
	A = N
	I = O
	P = O
	ao = H
	Q = N
	J = N
	s = O
	t = N
	k = O
	l = N
	w = O
	x = N
	B = H
	C = H
	aO = bv
	Y = H
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ao != 0 {
		goto B
	}
	bR = z
	bS = W
	bT = X
	bU = A
	bV = I
	bW = P
	bX = Q
	bY = J
	bZ = s
	b0 = t
	b1 = k
	b2 = l
	b3 = w
	b4 = x
	b5 = B
	b6 = C
	b7 = c
C:
	b8 = 0
	Z = b7
	av = bR
	aa = e
	aw = bS
	ax = bT
	ay = bU
	az = bV
	aA = bW
	bb = b8
	aB = bX
	aC = bY
	ab = bZ
	ac = b0
	ad = b1
	ae = b2
	af = b3
	ag = b4
	ah = b5
	ai = b6
	bc = b8
h:
	if d == G {
		goto D
	}
	aD = Y
E:
	da = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if bc|int32(uint32(da&64)>>6) != 0 {
		goto F
	}
	aE = int32(*(*int8)(unsafe.Add(a, uint32(d)+3)))
	b9 = aE >> 31
	if aE^b9-b9 == U {
		goto i
	}
	dc = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if d == dc {
		goto i
	}
	dd = *(*int32)(unsafe.Add(a, uint32(d)+32))
	z = av
	c = Z
	d = dd
	e = aa
	W = aw
	X = ax
	A = ay
	I = az
	P = aA
	ao = 0
	Q = aB
	J = aC
	s = ab
	t = ac
	k = ad
	l = ae
	w = af
	x = ag
	B = ah
	C = ai
	Y = aD
	goto e
w:
	G = y
	goto b
x:
	G = y
	goto b
y:
	G = y
	goto b
A:
	cJ = *(*int32)(unsafe.Add(a, uint32(V)+32))
	G = cJ
	goto b
G:
	cq = aN + 4
	if uint32(cq) < uint32(bq+bp<<2) {
		bu = Z
		aN = cq
		bv = aO
		goto v
	}
	goto p
B:
	n = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if J < n {
		goto H
	}
	bD = J
I:
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	bE = ap & 3
	if bE != 0 {
		goto J
	}
	o = bD
K:
	if n < I {
		goto L
	}
	bF = I
M:
	if bE != 0 {
		goto N
	}
	p = bF
O:
	cK = base.B2i32(A < n)
	if A < n {
		goto P
	}
	u = W
Q:
	if A < n {
		goto R
	}
	i = A
S:
	cL = base.B2i32(n < z)
	if n < z {
		goto T
	}
	v = X
U:
	if n < z {
		goto V
	}
	j = z
W:
	aq = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if Q < aq {
		goto X
	}
	q = Q
Y:
	if aq < P {
		goto Z
	}
	r = P
aa:
	if ap&64 != 0 {
		goto f
	}
	cM = int32(*(*int8)(unsafe.Add(a, uint32(d)+3)))
	if aO != cM {
		goto j
	}
	if d == G {
		goto j
	}
	Z = c
	av = j
	aa = e
	aw = u
	ax = v
	ay = i
	az = p
	aA = r
	bb = 1
	aB = q
	aC = o
	ab = s
	ac = t
	ad = k
	ae = l
	af = w
	ag = x
	ah = B
	ai = C
	bc = 1
	goto h
H:
	bD = n
	goto I
J:
	o = J
	goto K
L:
	bF = n
	goto M
N:
	p = I
	goto O
P:
	u = ap
	goto Q
R:
	i = n
	goto S
T:
	v = ap
	goto U
V:
	j = n
	goto W
X:
	q = aq
	goto Y
Z:
	r = aq
	goto aa
ab:
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(bG)+2)))
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if cT == cU {
		goto ac
	}
	if t < q {
		goto ad
	}
	D = t
ae:
	if r < s {
		goto af
	}
	E = s
ag:
	bK = l - k
	bL = 31
	bM = bK >> (uint(bL) % 32)
	aU = i - j
	bN = aU >> (uint(bL) % 32)
	if uint32(aU^bN-bN) < uint32(bK^bM-bM) {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = d
	bP = 1
	c4 = int32(uint32(D-E) >> (uint(bP) % 32))
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(c4)
	c5 = int32(uint32(E+D) >> (uint(bP) % 32))
	*(*uint16)(unsafe.Add(a, uint32(c)+2)) = uint16(c5)
	bQ = 0
	if base.B2i32((u|v)&3 == bQ)|base.B2i32(aK <= o-p) == bQ {
		goto ai
	}
aj:
	*(*uint16)(unsafe.Add(a, uint32(c)+8)) = uint16(i)
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(j)
	*(*uint16)(unsafe.Add(a, uint32(c)+10)) = uint16(aU)
	c8 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = c8
	dx = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(e))) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = dB
	aV = j
	aW = u
	aX = v
	aY = i
	aZ = p
	a0 = E
	a1 = D
	a2 = o
	a3 = E
	a4 = D
	a5 = j
	a6 = i
	a7 = p
	a8 = o
	a9 = v
	ba = u
k:
	c9 = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = c9 - 1
	bR = aV
	bS = aW
	bT = aX
	bU = aY
	bV = aZ
	bW = a0
	bX = a1
	bY = a2
	bZ = a3
	b0 = a4
	b1 = a5
	b2 = a6
	b3 = a7
	b4 = a8
	b5 = a9
	b6 = ba
	b7 = 0
	goto C
f:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = d
	bH = 1
	cO = int32(uint32(q-r) >> (uint(bH) % 32))
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(cO)
	cP = int32(uint32(r+q) >> (uint(bH) % 32))
	*(*uint16)(unsafe.Add(a, uint32(c)+2)) = uint16(cP)
	bI = 0
	if base.B2i32((u|v)&3 == bI)|base.B2i32(aK <= o-p) == bI {
		goto ak
	}
al:
	*(*uint16)(unsafe.Add(a, uint32(c)+8)) = uint16(i)
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(j)
	cS = i - j
	*(*uint16)(unsafe.Add(a, uint32(c)+10)) = uint16(cS)
	aP = 0
	Z = aP
	av = j
	aa = c
	aw = u
	ax = v
	ay = i
	az = p
	aA = r
	bb = aP
	aB = q
	aC = o
	ab = r
	ac = q
	ad = j
	ae = i
	af = p
	ag = o
	ah = v
	ai = u
	bc = aP
	goto h
j:
	if e == 0 {
		goto f
	}
	bG = *(*int32)(unsafe.Add(a, uint32(e)+40))
	cN = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if bG == cN {
		goto ab
	}
	goto f
ak:
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	cR = cQ | 1
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(cR)
	goto al
ac:
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = d
	cV = base.B2i32(i < l)
	if i < l {
		goto am
	}
	ar = i
an:
	*(*uint16)(unsafe.Add(a, uint32(e)+8)) = uint16(ar)
	cW = base.B2i32(k < j)
	if k < j {
		goto ao
	}
	as = j
ap:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(as)
	cX = ar - as
	*(*uint16)(unsafe.Add(a, uint32(e)+10)) = uint16(cX)
	if q < t {
		goto aq
	}
	at = q
ar:
	if s < r {
		goto as
	}
	au = r
at:
	bJ = 1
	cY = int32(uint32(at-au) >> (uint(bJ) % 32))
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(cY)
	cZ = int32(uint32(au+at) >> (uint(bJ) % 32))
	*(*uint16)(unsafe.Add(a, uint32(e)+2)) = uint16(cZ)
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if i < l {
		goto au
	}
	aQ = u
av:
	if k < j {
		goto aw
	}
	aR = v
ax:
	if o < x {
		goto ay
	}
	aS = o
az:
	if w < p {
		goto aA
	}
	aT = p
aB:
	c1 = c0&254 | base.B2i32((aQ|aR)&3 != 0)&base.B2i32(aS-aT < aK)
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(c1)
	aV = as
	aW = aQ
	aX = aR
	aY = ar
	aZ = aT
	a0 = au
	a1 = at
	a2 = aS
	a3 = s
	a4 = t
	a5 = k
	a6 = l
	a7 = w
	a8 = x
	a9 = B
	ba = C
	goto k
am:
	ar = l
	goto an
ao:
	as = k
	goto ap
aq:
	at = t
	goto ar
as:
	au = s
	goto at
au:
	aQ = C
	goto av
aw:
	aR = B
	goto ax
ay:
	aS = x
	goto az
aA:
	aT = w
	goto aB
ad:
	D = q
	goto ae
af:
	E = r
	goto ag
ah:
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = d
	bO = 1
	c2 = int32(uint32(D-E) >> (uint(bO) % 32))
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(c2)
	c3 = int32(uint32(E+D) >> (uint(bO) % 32))
	*(*uint16)(unsafe.Add(a, uint32(e)+2)) = uint16(c3)
	aV = j
	aW = u
	aX = v
	aY = i
	aZ = p
	a0 = r
	a1 = q
	a2 = o
	a3 = E
	a4 = D
	a5 = k
	a6 = l
	a7 = w
	a8 = x
	a9 = B
	ba = C
	goto k
ai:
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	c7 = c6 | 1
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(c7)
	goto aj
D:
	if Y != 0 {
		goto G
	}
	aD = 1
	goto E
F:
	db = *(*int32)(unsafe.Add(a, uint32(d)+32))
	z = av
	c = Z
	d = db
	e = aa
	W = aw
	X = ax
	A = ay
	I = az
	P = aA
	ao = bb
	Q = aB
	J = aC
	s = ab
	t = ac
	k = ad
	l = ae
	w = af
	x = ag
	B = ah
	C = ai
	Y = aD
	goto e
i:
	R = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1001 <= uint32(R) {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = 0
	if uint32(R) <= 17 {
		goto aD
	}
	bd = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if uint32(R) < uint32(aF) {
		aG = bd
		aj = R
		goto g
	}
	be = aF + int32(uint32(aF)>>2) + 4
	if bd == an {
		goto aE
	}
	m.StepsLeft = b - 1
	cf = Fn13607(m, bm, 44, aF, be, bd, h+28)
	a = m.M
	b = m.StepsLeft
	dg = m.ExcPending
	if dg != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = cf
	cg = *(*int32)(unsafe.Add(a, uint32(h)+28))
	if cg != 0 {
		T = cg
		goto a
	}
	ch = cf
aF:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = be
	dh = *(*int32)(unsafe.Add(a, uint32(f)))
	aG = ch
	aj = dh
g:
	ci = 1
	*(*int32)(unsafe.Add(a, uint32(f))) = aj + ci
	cj = 44
	g = aG + aj*cj
	ck = 0
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(ck)
	dC = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(g)+1)) = dC
	di = *(*int32)(unsafe.Add(a, uint32(h)+23))
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = di
	dD = *(*int64)(unsafe.Add(a, uint32(h)+16))
	*(*int64)(unsafe.Add(a, uint32(g)+17)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+9)) = dE
	*(*int64)(unsafe.Add(a, uint32(g)+28)) = 32000
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = d
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = d
	*(*uint8)(unsafe.Add(a, uint32(g)+1)) = uint8(aE)
	if aa != 0 {
		goto aG
	}
	cl = ck
aH:
	S = *(*int32)(unsafe.Add(a, uint32(d)+28))
	bf = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	bg = bf & 3
	if bg != 0 {
		goto aI
	}
	cm = S
aJ:
	if bg != 0 {
		goto aK
	}
	cn = S
aL:
	bh = *(*int32)(unsafe.Add(a, uint32(d)+24))
	dj = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if d == dj {
		goto aM
	}
	co = g
	cp = ci
aN:
	dl = *(*int32)(unsafe.Add(a, uint32(d)+32))
	z = S
	c = co
	d = dl
	e = cl
	W = bf
	X = bf
	A = S
	I = cn
	P = bh
	ao = cp
	Q = bh
	J = cm
	s = ab
	t = ac
	k = ad
	l = ae
	w = af
	x = ag
	B = ah
	C = ai
	aO = aE
	Y = aD
	goto e
aC:
	ca = 0
	*(*int32)(unsafe.Add(a, uint32(f))) = ca
	T = ca
	goto a
aD:
	cb = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if cb != 0 {
		aG = cb
		aj = R
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 18
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = an
	aG = an
	aj = R
	goto g
aE:
	cc = 0
	m.StepsLeft = b - 1
	cd = Fn13607(m, bm, 44, cc, be, cc, h+28)
	a = m.M
	b = m.StepsLeft
	de = m.ExcPending
	if de != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = cd
	ce = *(*int32)(unsafe.Add(a, uint32(h)+28))
	if ce != 0 {
		T = ce
		goto a
	}
	base.MemoryCopy(m, cd, an, int32(792))
	df = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ch = df
	goto aF
l:
	m.StepsLeft = b
	return 0
aG:
	cl = g - cj
	goto aH
aI:
	cm = -32000
	goto aJ
aK:
	cn = 32000
	goto aL
aM:
	*(*uint16)(unsafe.Add(a, uint32(g)+2)) = uint16(bh)
	if bg != 0 {
		goto aO
	}
aP:
	bi = 0
	*(*uint16)(unsafe.Add(a, uint32(g)+10)) = uint16(bi)
	*(*uint16)(unsafe.Add(a, uint32(g)+8)) = uint16(S)
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(S)
	co = bi
	cp = bi
	goto aN
aO:
	dk = 1
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(dk)
	goto aP
r:
	if aI < ak {
		goto aQ
	}
aR:
	dp = *(*int32)(unsafe.Add(a, uint32(bk)+32))
	cu = *(*int32)(unsafe.Add(a, uint32(dp)+28))
	if cu <= al {
		goto d
	}
	cv = F + 10
	dq = int32(*(*uint16)(unsafe.Add(a, uint32(cv))))
	dr = dq + int32(uint32(cu-al)>>1)
	*(*uint16)(unsafe.Add(a, uint32(cv))) = uint16(dr)
	goto d
aQ:
	ct = F + 10
	dn = int32(*(*uint16)(unsafe.Add(a, uint32(ct))))
	do = dn + int32(uint32(ak-aI)>>1)
	*(*uint16)(unsafe.Add(a, uint32(ct))) = uint16(do)
	goto aR
s:
	cw = F + 10
	ds = int32(*(*uint16)(unsafe.Add(a, uint32(cw))))
	dt = ds + int32(uint32(aI-ak)>>1)
	*(*uint16)(unsafe.Add(a, uint32(cw))) = uint16(dt)
	goto t
}
func Fn14835(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, dm, p, dn, bB, do, U, q, dp, dq, V, dr, bC, bD, aI, aJ int32
	var bE, bF, ds, dt, bG, W, bH, X, bI, du, aK, bJ, dv, aL, dw, bK int32
	var dx, aM, dy, dz, bL, dA, dB, x, y, z, A, B, dC, dD, dE, c int32
	var C, bM, dF, n, bN, aN, bO, bP, bQ, bR, aO, Y, bS, bT, bU, aP int32
	var Z, bV, bW, aQ, bX, bY, aa, bZ, r, o, ab, dG, dH, dI, dJ, b0 int32
	var b1, dK, dL, dM, g, s, dN, dO, dP, dQ, dR, dS, e, dT, b2, dU int32
	var dV, b3, dW, ac, dX, dY, ad, ae, dZ, af, d0, d1, b4, d2, b5, d3 int32
	var D, b6, b7, d4, d5, d6, d7, b8, b9, ca, ag, aR, aS, aT, aU, d8 int32
	var cb, d9, E, cc, ah, ea, cd, eb, ce, ec, ed, F, ee, ai, aV, ef int32
	var cf, eg, eh, ei, aj, ej, ek, el, em, cg, ch, en, eo, ep, eq, d int32
	var er, ci, es, et, cj, eu, ak, ev, ew, al, am, ex, an, ey, ez, ck int32
	var eA, cl, eB, G, cm, cn, eC, eD, eE, eF, co, cp, cq, ao, aW, aX int32
	var aY, aZ, eG, cr, eH, H, cs, ap, eI, ct, eJ, cu, eK, eL, I, eM int32
	var cv, aq, a0, eN, cw, eO, eP, eQ, eR, ar, eS, eT, eU, eV, cx, cy int32
	var eW, eX, eY, eZ, f, e0, cz, e1, e2, cA, e3, as, e4, e5, at, au int32
	var e6, av, e7, e8, cB, e9, cC, fa, J, cD, cE, fb, fc, fd, fe, cF int32
	var cG, cH, aw, a1, a2, a3, a4, ff, cI, fg, K, cJ, ax, fh, cK, fi int32
	var cL, fj, fk, L, fl, N, fm, cM, fn, fo, fp, ay, fq, fr, fs, ft int32
	var cN, cO, fu, a5, cP, fv, a6, fw, fx, O, a7, fy, fz, P, a8, fA int32
	var cQ, cR, t, fB, fC, a9, ba, az, fD, bb, cS, fE, fF, Q, bc, bd int32
	var be, bf, bg, fG, cT, fH, fI, bh, fJ, fK, cU, fL, bi, cV, cW, u int32
	var fM, fN, bj, bk, aA, fO, cX, fP, fQ, R, bl, bm, bn, cY, cZ, fR int32
	var bo, fS, fT, c0, bp, fU, i, fV int32
	var fW, bq, br, v, aB, c1, c2, S, c3, c4, h, fX, aC, aD, fY, fZ float64
	var f0, f1, j, f2, aE, aF, f3, f4, f5, f6, k, c5, c6, c7, c8, c9 float64
	var da float64
	var aG float32
	var T, bs, w, db, dc, dd, de, bt, df, dg, dh, bu, bv, bw, di, dj int64
	var bx, by, aH, bz, dk, bA, dl, f7, f8 int64
	_, _, _, _, _ = dL, fB, fC, fM, fN
	l = 0
	dm = m.G0
	p = dm - 16
	m.G0 = p
	dn = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if dn != 3 {
		goto y
	}
	U = l0 + 48
	q = *(*int32)(unsafe.Add(a, _consts[42]))
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if dp == 8 {
		goto z
	}
	aK = q
A:
	bJ = 1
	if aK == 0 {
		goto B
	}
	dv = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	x = 0
	y = U
	z = dv + 16
	A = bJ
	B = 3
e:
	m.StepsLeft = b - 1
	Fn673(m, B, A, z, x, y)
	a = m.M
	b = m.StepsLeft
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
g:
	m.G0 = p + 16
	m.StepsLeft = b
	return
n:
	if base.F64_gt(base.F64_abs(br), float64(2.1474836e+07)) != 0 {
		goto C
	}
	dE = *(*int32)(unsafe.Add(a, uint32(U)))
	c = *(*int32)(unsafe.Add(a, uint32(dE-40)))
	C = *(*int32)(unsafe.Add(a, uint32(p)+12))
	bM = 0
	dF = m.G0
	n = dF - 16
	m.G0 = n
	aG = base.F32_demote_f64(br)
	v = base.F64_convert_i32_s(base.I32_trunc_sat_f32_s(base.F32_floor(base.F32_mul(aG, float32(100)))))
	aB = float64(36000)
	T = base.I64_reinterpret_f64(aB)
	bs = T << 1
	if base.B2i32(bs == 0)|base.F64_ne(aB, aB) == bM {
		goto D
	}
E:
	c1 = base.F64_mul(v, aB)
	S = base.F64_div(c1, c1)
f:
	bZ = 0
	if base.B2i32(c == bZ)|base.B2i32(C < bZ) != 0 {
		i = bM
		goto b
	}
	r = base.I32_trunc_sat_f64_s(S)
	o = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[43])))
	if o != 0 {
		goto F
	}
	if uint32(C) <= 255 {
		goto G
	}
	b0 = C
H:
	m.StepsLeft = b - 1
	b1 = Fn14489(m, c)
	a = m.M
	b = m.StepsLeft
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	dL = Fn14502(m, b1)
	a = m.M
	b = m.StepsLeft
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	g = b1
	s = b0
I:
	if r == -27000 {
		goto o
	}
	if r == -18000 {
		goto p
	}
	if base.B2i32(r == -9000)|base.B2i32(r == 27000) != 0 {
		goto J
	}
	if r == 9000 {
		goto o
	}
	if r == 18000 {
		goto p
	}
	if r != 0 {
		goto K
	}
	if o == 0 {
		i = g
		goto b
	}
	m.StepsLeft = b - 1
	dN = Fn14489(m, c)
	a = m.M
	b = m.StepsLeft
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	i = dN
b:
	m.G0 = n + 16
	if i == 0 {
		goto L
	}
	m.StepsLeft = b - 1
	Fn14805(m, l1, i)
	a = m.M
	b = m.StepsLeft
	fV = m.ExcPending
	if fV != 0 {
		goto a
	}
	goto g
y:
	bB = 3
	m.StepsLeft = b - 1
	Fn672(m, bB, bB)
	a = m.M
	b = m.StepsLeft
	do = m.ExcPending
	if do == 0 {
		x = 0
		y = l
		z = l
		A = l
		B = 1
		goto e
	}
a:
	m.StepsLeft = b
	return
h:
	aL = l0 - -64
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if dw == 5 {
		goto M
	}
	bK = 2
	m.StepsLeft = b - 1
	bq = Fn700(m, aL, bK)
	a = m.M
	b = m.StepsLeft
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	if base.F64_eq(bq, bq) != 0 {
		br = bq
		goto q
	}
	x = 20
	y = aL
	z = l
	A = bK
	B = 9
	goto e
z:
	if q == 0 {
		goto h
	}
	dq = *(*int32)(unsafe.Add(a, uint32(U)))
	V = *(*int32)(unsafe.Add(a, uint32(dq)+16))
	if V == q {
		goto h
	}
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(q)+16)))
	if dr&1 != 0 {
		goto N
	}
	bG = V
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	W = *(*int32)(unsafe.Add(a, uint32(bG)+8))
	bH = base.B2i32(W == q)
	if W == q {
		X = bH
		goto i
	}
	if W != 0 {
		bG = W
		goto O
	}
	X = bH
i:
	bI = X
P:
	if bI != 0 {
		goto h
	}
	du = *(*int32)(unsafe.Add(a, _consts[42]))
	aK = du
	goto A
N:
	bC = *(*int32)(unsafe.Add(a, uint32(V)+272))
	if bC == 0 {
		goto Q
	}
	bD = bC + 1
	aI = 0
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aJ = bD - 1
	bE = 0
	bF = base.B2i32(aJ != bE)
	if aJ == bE {
		X = bF
		goto i
	}
	ds = *(*int32)(unsafe.Add(a, uint32(V)+288))
	dt = *(*int32)(unsafe.Add(a, uint32(ds+aI)))
	if dt != q {
		bD = aJ
		aI = aI + 4
		goto R
	}
	X = bF
	goto i
Q:
	bI = 0
	goto P
B:
	x = 18
	y = U
	z = l
	A = bJ
	B = 9
	goto e
q:
	aM = l0 + 80
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if dy == 4 {
		goto S
	}
	bL = 3
	m.StepsLeft = b - 1
	dA = Fn697(m, aM, p+12, bL)
	a = m.M
	b = m.StepsLeft
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	if dA != 0 {
		goto n
	}
	x = 0
	y = aM
	z = l
	A = bL
	B = 9
	goto e
M:
	fW = *(*float64)(unsafe.Add(a, uint32(aL)))
	br = fW
	goto q
S:
	dz = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = dz
	goto n
C:
	*(*int64)(unsafe.Add(a, uint32(p))) = 92233722580455916
	m.StepsLeft = b - 1
	Fn680(m, 2, 8759353, p)
	a = m.M
	b = m.StepsLeft
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	goto g
T:
	db = w << 1
	if uint64(db) <= uint64(bs) {
		goto U
	}
	bO = base.I32_wrap_i64(int64(uint64(T)>>52)) & 2047
	if aN == 0 {
		goto V
	}
	Y = aN
	bt = w&4503599627370495 | 4503599627370496
W:
	if bO == 0 {
		goto X
	}
	Z = bO
	bu = T&4503599627370495 | 4503599627370496
Y:
	if Z < Y {
		goto Z
	}
	bx = bt
	aQ = Y
aa:
	by = bx - bu
	if by < 0 {
		aH = bx
		goto r
	}
	if by != 0 {
		aH = by
		goto r
	}
	S = base.F64_mul(v, float64(0))
	goto f
D:
	w = base.I64_reinterpret_f64(v)
	bN = 2047
	aN = base.I32_wrap_i64(int64(uint64(w)>>52)) & bN
	if aN != bN {
		goto T
	}
	goto E
U:
	if db == bs {
		goto ab
	}
	c2 = v
ac:
	S = c2
	goto f
ab:
	c2 = base.F64_mul(v, float64(0))
	goto ac
V:
	bP = 0
	dc = w << 12
	if 0 <= dc {
		goto ad
	}
	aO = bP
ae:
	Y = aO
	bt = w << (uint(base.I64_extend_i32_u(1-aO)) % 64)
	goto W
ad:
	dd = dc
	bQ = bP
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bR = bQ - 1
	de = dd << 1
	if 0 <= de {
		dd = de
		bQ = bR
		goto af
	}
	aO = bR
	goto ae
X:
	bS = 0
	df = T << 12
	if 0 <= df {
		goto ag
	}
	aP = bS
ah:
	Z = aP
	bu = T << (uint(base.I64_extend_i32_u(1-aP)) % 64)
	goto Y
ag:
	dg = df
	bT = bS
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bU = bT - 1
	dh = dg << 1
	if 0 <= dh {
		dg = dh
		bT = bU
		goto ai
	}
	aP = bU
	goto ah
Z:
	bv = bt
	bV = Y
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bw = bv - bu
	if bw < 0 {
		di = bv
		goto s
	}
	if bw != 0 {
		di = bw
		goto s
	}
	S = base.F64_mul(v, float64(0))
	goto f
ak:
	bx = dj
	aQ = Z
	goto aa
s:
	dj = di << 1
	bW = bV - 1
	if Z < bW {
		bv = dj
		bV = bW
		goto aj
	}
	goto ak
r:
	if uint64(aH) <= 4503599627370495 {
		goto al
	}
	bA = aH
	aa = aQ
am:
	if 0 < aa {
		goto an
	}
	dl = int64(uint64(bA) >> (uint(base.I64_extend_i32_u(1-aa)) % 64))
ao:
	S = base.F64_reinterpret_i64(w&int64(-9223372036854775807-1) | dl)
	goto f
al:
	bz = aH
	bX = aQ
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bY = bX - 1
	dk = bz << 1
	if uint64(bz) < 2251799813685248 {
		bz = dk
		bX = bY
		goto ap
	}
	bA = dk
	aa = bY
	goto am
an:
	dl = bA - 4503599627370496 | base.I64_extend_i32_u(aa)<<52
	goto ao
F:
	g = c
	s = C
	goto I
G:
	ab = c + C<<2
	dG = *(*int32)(unsafe.Add(a, uint32(ab)+16))
	dH = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[44])))
	dI = *(*int32)(unsafe.Add(a, uint32(ab)+1040))
	dJ = *(*int32)(unsafe.Add(a, uint32(ab)+2064))
	b0 = dG<<16 + dH<<24 + dI<<8 + dJ
	goto H
K:
	cO = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[45])))
	if uint32(cO-31) <= 4294967265 {
		goto aq
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cP = 2
	fv = base.I32_div_s(a5, cP)
	c3 = base.F64_convert_i32_s(fv)
	a6 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	fw = base.I32_div_s(a6, cP)
	c4 = base.F64_convert_i32_s(fw)
	h = base.F64_mul(base.F64_div(base.F64_promote_f32(aG), float64(180)), float64(3.141592653589793))
	fx = m.G0
	O = fx - 16
	m.G0 = O
	a7 = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(h))>>32)) & 2147483647
	if uint32(a7) <= 1072243195 {
		goto ar
	}
	if 2146435072 <= uint32(a7) {
		goto as
	}
	m.StepsLeft = b - 1
	fy = Fn18495(m, h, O)
	a = m.M
	b = m.StepsLeft
	aC = *(*float64)(unsafe.Add(a, uint32(O)+8))
	aD = *(*float64)(unsafe.Add(a, uint32(O)))
	switch fy&3 - 1 {
	case 0:
		goto at
	case 1:
		goto au
	case 2:
		goto av
	default:
	}
	m.StepsLeft = b - 1
	fY = Fn18496(m, aD, aC, 1)
	a = m.M
	b = m.StepsLeft
	j = fY
c:
	m.G0 = O + 16
	fz = m.G0
	P = fz - 16
	m.G0 = P
	a8 = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(h))>>32)) & 2147483647
	if uint32(a8) <= 1072243195 {
		goto aw
	}
	if 2146435072 <= uint32(a8) {
		k = base.F64_sub(h, h)
		goto d
	}
	m.StepsLeft = b - 1
	fA = Fn18495(m, h, P)
	a = m.M
	b = m.StepsLeft
	aE = *(*float64)(unsafe.Add(a, uint32(P)+8))
	aF = *(*float64)(unsafe.Add(a, uint32(P)))
	switch fA&3 - 1 {
	case 0:
		goto ax
	case 1:
		goto ay
	case 2:
		goto az
	default:
	}
	m.StepsLeft = b - 1
	f3 = Fn18494(m, aF, aE)
	a = m.M
	b = m.StepsLeft
	k = f3
d:
	m.G0 = P + 16
	if cO == 16 {
		goto aA
	}
	bi = 0
	if s < bi {
		bp = bi
		goto j
	}
	cV = m.G0
	cW = -64
	u = cV + cW
	m.G0 = u
	m.StepsLeft = b - 1
	fM = Fn14704(m, u, base.F64_promote_f32(aG))
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(u)+48)) = 0
	f8 = *(*int64)(unsafe.Add(a, uint32(g)+4))
	*(*int64)(unsafe.Add(a, uint32(u)+56)) = f8
	m.StepsLeft = b - 1
	fN = Fn14714(m, cV+-16, u, n)
	a = m.M
	b = m.StepsLeft
	m.G0 = u - cW
	bj = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bk = *(*int32)(unsafe.Add(a, uint32(n)+12))
	m.StepsLeft = b - 1
	aA = Fn14456(m, bj, bk)
	a = m.M
	b = m.StepsLeft
	fO = m.ExcPending
	if fO != 0 {
		goto a
	}
	if aA == 0 {
		bp = bi
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[46]))) = 1
	cX = -2
	fP = base.I32_div_s(bj, cX)
	fQ = base.I32_div_s(bk, cX)
	R = l
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if R == bk {
		goto aC
	}
	c7 = base.F64_convert_i32_s(R + fQ)
	bl = bj
	bm = fP
	bn = 0
aD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bl != 0 {
		goto aE
	}
	R = R + 1
	goto aB
J:
	if o == 0 {
		goto aF
	}
aG:
	eX = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[43])))
	eY = *(*int32)(unsafe.Add(a, uint32(c)+8))
	eZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	f = Fn14456(m, eY, eZ)
	a = m.M
	b = m.StepsLeft
	e0 = m.ExcPending
	if e0 != 0 {
		goto a
	}
	if f != 0 {
		goto aH
	}
aI:
	i = f
	goto b
p:
	if o == 0 {
		goto aJ
	}
aK:
	eo = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[43])))
	ep = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eq = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	d = Fn14456(m, ep, eq)
	a = m.M
	b = m.StepsLeft
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	if d != 0 {
		goto aL
	}
aM:
	i = d
	goto b
o:
	if o == 0 {
		goto aN
	}
aO:
	dQ = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[43])))
	dR = *(*int32)(unsafe.Add(a, uint32(c)+8))
	dS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	e = Fn14456(m, dR, dS)
	a = m.M
	b = m.StepsLeft
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	if e != 0 {
		goto aP
	}
aQ:
	i = e
	goto b
aN:
	m.StepsLeft = b - 1
	Fn14457(m, g)
	a = m.M
	b = m.StepsLeft
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	goto aO
aP:
	if dQ != 0 {
		goto aR
	}
	b2 = 9491
aS:
	dU = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[47]))) = 4294967296
	dV = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[48]))) = dV
	b3 = 0
	dW = m.G0
	ac = dW - 1024
	m.G0 = ac
	dX = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[43])))
	if dX != 0 {
		goto k
	}
	dY = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[43])))
	if dY != 0 {
		goto k
	}
	ad = b3
aT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ad == 1024 {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(ad+ac))) = -1
	ad = ad + 4
	goto aT
aR:
	b2 = 9490
	goto aS
aV:
	F = 0
aW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ee = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if F < ee {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[47]))) = dU
	goto aQ
k:
	m.G0 = ac + 1024
	goto aV
aU:
	ae = b3
aY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if ae < dZ {
		goto aZ
	}
	ca = 0
	ag = ca
	aR = ca
a0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aS = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if aS <= aR {
		goto a1
	}
	E = e + ag
	cc = 16
	ah = c + ag
	ea = *(*int32)(unsafe.Add(a, uint32(ah+cc)))
	*(*int32)(unsafe.Add(a, uint32(E+cc))) = ea
	cd = 2064
	eb = *(*int32)(unsafe.Add(a, uint32(ah+cd)))
	*(*int32)(unsafe.Add(a, uint32(E+cd))) = eb
	ce = 1040
	ec = *(*int32)(unsafe.Add(a, uint32(ah+ce)))
	*(*int32)(unsafe.Add(a, uint32(E+ce))) = ec
	ed = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(E+3088))) = 0
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[44]))) = ed
	ag = ag + 4
	aR = aR + 1
	goto a0
aZ:
	af = 0
a2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if !(af < d0) {
		ae = ae + 1
		goto aY
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(e)))
	b4 = 2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1+ae<<(uint(b4)%32))))
	b5 = d2 + af
	d3 = int32(*(*uint8)(unsafe.Add(a, uint32(b5))))
	D = d3 << (uint(b4) % 32)
	b6 = ac + D
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	if b7 == -1 {
		goto a3
	}
	b9 = b7
a4:
	*(*uint8)(unsafe.Add(a, uint32(b5))) = uint8(b9)
	af = af + 1
	goto a2
a3:
	d4 = *(*int32)(unsafe.Add(a, uint32(D+(e+16))))
	d5 = *(*int32)(unsafe.Add(a, uint32(D+(e+1040))))
	d6 = *(*int32)(unsafe.Add(a, uint32(D+(e+2064))))
	d7 = *(*int32)(unsafe.Add(a, uint32(D+(e+6200))))
	m.StepsLeft = b - 1
	b8 = Fn14459(m, c, d4, d5, d6, d7)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8
	b9 = b8
	goto a4
a1:
	aT = aS
	aU = e + aS<<2 + 3088
a5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if !(aT < d8) {
		d9 = *(*int32)(unsafe.Add(a, uint32(c)+12))
		*(*int32)(unsafe.Add(a, uint32(e)+12)) = d9
		goto k
	}
	cb = 1
	*(*int32)(unsafe.Add(a, uint32(aU))) = cb
	aT = aT + cb
	aU = aU + 4
	goto a5
aX:
	ai = 0
	aV = -1
a6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ef = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if !(ai < ef) {
		F = F + 1
		goto aW
	}
	m.StepsLeft = b - 1
	cf = m.T0[b2].(func(*base.Module, int32, int32, int32) int32)(m, c, ai, F)
	a = m.M
	b = m.StepsLeft
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	eh = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ei = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[43])))
	if ei != 0 {
		goto a7
	}
	aj = cf << 2
	ej = *(*int32)(unsafe.Add(a, uint32(c+1040+aj)))
	ek = *(*int32)(unsafe.Add(a, uint32(aj+(c+16))))
	el = *(*int32)(unsafe.Add(a, uint32(aj+(c+2064))))
	em = *(*int32)(unsafe.Add(a, uint32(aj+(c+6200))))
	cg = ej<<8 + ek<<16 + el + em<<24
a8:
	m.StepsLeft = b - 1
	Fn14469(m, e, F, aV+eh, cg)
	a = m.M
	b = m.StepsLeft
	ch = 1
	ai = ai + ch
	aV = aV - ch
	goto a6
a7:
	cg = cf
	goto a8
aJ:
	m.StepsLeft = b - 1
	Fn14457(m, g)
	a = m.M
	b = m.StepsLeft
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	goto aK
aL:
	if eo != 0 {
		goto a9
	}
	ci = 9491
ba:
	es = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[47]))) = 4294967296
	et = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[48]))) = et
	cj = 0
	eu = m.G0
	ak = eu - 1024
	m.G0 = ak
	ev = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[43])))
	if ev != 0 {
		goto l
	}
	ew = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[43])))
	if ew != 0 {
		goto l
	}
	al = cj
bb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if al == 1024 {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(al+ak))) = -1
	al = al + 4
	goto bb
a9:
	ci = 9490
	goto ba
bd:
	I = 0
be:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eM = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if I < eM {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[47]))) = es
	goto aM
l:
	m.G0 = ak + 1024
	goto bd
bc:
	am = cj
bg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ex = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if am < ex {
		goto bh
	}
	cq = 0
	ao = cq
	aW = cq
bi:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aX = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if aX <= aW {
		goto bj
	}
	H = d + ao
	cs = 16
	ap = c + ao
	eI = *(*int32)(unsafe.Add(a, uint32(ap+cs)))
	*(*int32)(unsafe.Add(a, uint32(H+cs))) = eI
	ct = 2064
	eJ = *(*int32)(unsafe.Add(a, uint32(ap+ct)))
	*(*int32)(unsafe.Add(a, uint32(H+ct))) = eJ
	cu = 1040
	eK = *(*int32)(unsafe.Add(a, uint32(ap+cu)))
	*(*int32)(unsafe.Add(a, uint32(H+cu))) = eK
	eL = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(H+3088))) = 0
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[44]))) = eL
	ao = ao + 4
	aW = aW + 1
	goto bi
bh:
	an = 0
bk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ey = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if !(an < ey) {
		am = am + 1
		goto bg
	}
	ez = *(*int32)(unsafe.Add(a, uint32(d)))
	ck = 2
	eA = *(*int32)(unsafe.Add(a, uint32(ez+am<<(uint(ck)%32))))
	cl = eA + an
	eB = int32(*(*uint8)(unsafe.Add(a, uint32(cl))))
	G = eB << (uint(ck) % 32)
	cm = ak + G
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	if cn == -1 {
		goto bl
	}
	cp = cn
bm:
	*(*uint8)(unsafe.Add(a, uint32(cl))) = uint8(cp)
	an = an + 1
	goto bk
bl:
	eC = *(*int32)(unsafe.Add(a, uint32(G+(d+16))))
	eD = *(*int32)(unsafe.Add(a, uint32(G+(d+1040))))
	eE = *(*int32)(unsafe.Add(a, uint32(G+(d+2064))))
	eF = *(*int32)(unsafe.Add(a, uint32(G+(d+6200))))
	m.StepsLeft = b - 1
	co = Fn14459(m, c, eC, eD, eE, eF)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(cm))) = co
	cp = co
	goto bm
bj:
	aY = aX
	aZ = d + aX<<2 + 3088
bn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eG = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if !(aY < eG) {
		eH = *(*int32)(unsafe.Add(a, uint32(c)+12))
		*(*int32)(unsafe.Add(a, uint32(d)+12)) = eH
		goto l
	}
	cr = 1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = cr
	aY = aY + cr
	aZ = aZ + 4
	goto bn
bf:
	cv = -1
	aq = 0
	a0 = cv
bo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if !(aq < eN) {
		I = I + 1
		goto be
	}
	m.StepsLeft = b - 1
	cw = m.T0[ci].(func(*base.Module, int32, int32, int32) int32)(m, c, aq, I)
	a = m.M
	b = m.StepsLeft
	eO = m.ExcPending
	if eO != 0 {
		goto a
	}
	eP = *(*int32)(unsafe.Add(a, uint32(d)+4))
	eQ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	eR = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[43])))
	if eR != 0 {
		goto bp
	}
	ar = cw << 2
	eS = *(*int32)(unsafe.Add(a, uint32(c+1040+ar)))
	eT = *(*int32)(unsafe.Add(a, uint32(ar+(c+16))))
	eU = *(*int32)(unsafe.Add(a, uint32(ar+(c+2064))))
	eV = *(*int32)(unsafe.Add(a, uint32(ar+(c+6200))))
	cx = eS<<8 + eT<<16 + eU + eV<<24
bq:
	m.StepsLeft = b - 1
	Fn14469(m, d, a0+eP, eQ+(I^cv), cx)
	a = m.M
	b = m.StepsLeft
	cy = 1
	aq = aq + cy
	a0 = a0 - cy
	goto bo
bp:
	cx = cw
	goto bq
aF:
	m.StepsLeft = b - 1
	Fn14457(m, g)
	a = m.M
	b = m.StepsLeft
	eW = m.ExcPending
	if eW != 0 {
		goto a
	}
	goto aG
aH:
	if eX != 0 {
		goto br
	}
	cz = 9491
bs:
	e1 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[47]))) = 4294967296
	e2 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[48]))) = e2
	cA = 0
	e3 = m.G0
	as = e3 - 1024
	m.G0 = as
	e4 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[43])))
	if e4 != 0 {
		goto m
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[43])))
	if e5 != 0 {
		goto m
	}
	at = cA
bt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if at == 1024 {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(at+as))) = -1
	at = at + 4
	goto bt
br:
	cz = 9490
	goto bs
bv:
	L = 0
bw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fl = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if L < fl {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[47]))) = e1
	goto aI
m:
	m.G0 = as + 1024
	goto bv
bu:
	au = cA
by:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if au < e6 {
		goto bz
	}
	cH = 0
	aw = cH
	a1 = cH
bA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if a2 <= a1 {
		goto bB
	}
	K = f + aw
	cJ = 16
	ax = c + aw
	fh = *(*int32)(unsafe.Add(a, uint32(ax+cJ)))
	*(*int32)(unsafe.Add(a, uint32(K+cJ))) = fh
	cK = 2064
	fi = *(*int32)(unsafe.Add(a, uint32(ax+cK)))
	*(*int32)(unsafe.Add(a, uint32(K+cK))) = fi
	cL = 1040
	fj = *(*int32)(unsafe.Add(a, uint32(ax+cL)))
	*(*int32)(unsafe.Add(a, uint32(K+cL))) = fj
	fk = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(K+3088))) = 0
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[44]))) = fk
	aw = aw + 4
	a1 = a1 + 1
	goto bA
bz:
	av = 0
bC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if !(av < e7) {
		au = au + 1
		goto by
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(f)))
	cB = 2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8+au<<(uint(cB)%32))))
	cC = e9 + av
	fa = int32(*(*uint8)(unsafe.Add(a, uint32(cC))))
	J = fa << (uint(cB) % 32)
	cD = as + J
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	if cE == -1 {
		goto bD
	}
	cG = cE
bE:
	*(*uint8)(unsafe.Add(a, uint32(cC))) = uint8(cG)
	av = av + 1
	goto bC
bD:
	fb = *(*int32)(unsafe.Add(a, uint32(J+(f+16))))
	fc = *(*int32)(unsafe.Add(a, uint32(J+(f+1040))))
	fd = *(*int32)(unsafe.Add(a, uint32(J+(f+2064))))
	fe = *(*int32)(unsafe.Add(a, uint32(J+(f+6200))))
	m.StepsLeft = b - 1
	cF = Fn14459(m, c, fb, fc, fd, fe)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF
	cG = cF
	goto bE
bB:
	a3 = a2
	a4 = f + a2<<2 + 3088
bF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ff = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if !(a3 < ff) {
		fg = *(*int32)(unsafe.Add(a, uint32(c)+12))
		*(*int32)(unsafe.Add(a, uint32(f)+12)) = fg
		goto m
	}
	cI = 1
	*(*int32)(unsafe.Add(a, uint32(a4))) = cI
	a3 = a3 + cI
	a4 = a4 + 4
	goto bF
bx:
	N = 0
bG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fm = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if !(N < fm) {
		L = L + 1
		goto bw
	}
	m.StepsLeft = b - 1
	cM = m.T0[cz].(func(*base.Module, int32, int32, int32) int32)(m, c, N, L)
	a = m.M
	b = m.StepsLeft
	fn = m.ExcPending
	if fn != 0 {
		goto a
	}
	fo = *(*int32)(unsafe.Add(a, uint32(f)+4))
	fp = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[43])))
	if fp != 0 {
		goto bH
	}
	ay = cM << 2
	fq = *(*int32)(unsafe.Add(a, uint32(c+1040+ay)))
	fr = *(*int32)(unsafe.Add(a, uint32(ay+(c+16))))
	fs = *(*int32)(unsafe.Add(a, uint32(ay+(c+2064))))
	ft = *(*int32)(unsafe.Add(a, uint32(ay+(c+6200))))
	cN = fq<<8 + fr<<16 + fs + ft<<24
bI:
	m.StepsLeft = b - 1
	Fn14469(m, f, fo+(L^-1), N, cN)
	a = m.M
	b = m.StepsLeft
	N = N + 1
	goto bG
bH:
	cN = cM
	goto bI
t:
	i = 0
	goto b
aq:
	if o != 0 {
		goto t
	}
	m.StepsLeft = b - 1
	Fn14457(m, g)
	a = m.M
	b = m.StepsLeft
	fu = m.ExcPending
	if fu != 0 {
		goto a
	}
	goto t
ar:
	if uint32(a7) < 1045430272 {
		j = h
		goto c
	}
	m.StepsLeft = b - 1
	fX = Fn18496(m, h, float64(0), 0)
	a = m.M
	b = m.StepsLeft
	j = fX
	goto c
as:
	j = base.F64_sub(h, h)
	goto c
av:
	m.StepsLeft = b - 1
	f1 = Fn18494(m, aD, aC)
	a = m.M
	b = m.StepsLeft
	j = base.F64_neg(f1)
	goto c
au:
	m.StepsLeft = b - 1
	f0 = Fn18496(m, aD, aC, 1)
	a = m.M
	b = m.StepsLeft
	j = base.F64_neg(f0)
	goto c
at:
	m.StepsLeft = b - 1
	fZ = Fn18494(m, aD, aC)
	a = m.M
	b = m.StepsLeft
	j = fZ
	goto c
aw:
	if uint32(a8) < 1044816030 {
		k = float64(1)
		goto d
	}
	m.StepsLeft = b - 1
	f2 = Fn18494(m, h, float64(0))
	a = m.M
	b = m.StepsLeft
	k = f2
	goto d
az:
	m.StepsLeft = b - 1
	f6 = Fn18496(m, aF, aE, 1)
	a = m.M
	b = m.StepsLeft
	k = f6
	goto d
ay:
	m.StepsLeft = b - 1
	f5 = Fn18494(m, aF, aE)
	a = m.M
	b = m.StepsLeft
	k = base.F64_neg(f5)
	goto d
ax:
	m.StepsLeft = b - 1
	f4 = Fn18496(m, aF, aE, 1)
	a = m.M
	b = m.StepsLeft
	k = base.F64_neg(f4)
	goto d
u:
	i = az
	goto b
aA:
	cQ = m.G0
	cR = -64
	t = cQ + cR
	m.G0 = t
	m.StepsLeft = b - 1
	fB = Fn14704(m, t, base.F64_promote_f32(aG))
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(t)+48)) = 0
	f7 = *(*int64)(unsafe.Add(a, uint32(g)+4))
	*(*int64)(unsafe.Add(a, uint32(t)+56)) = f7
	m.StepsLeft = b - 1
	fC = Fn14714(m, cQ+-16, t, n)
	a = m.M
	b = m.StepsLeft
	m.G0 = t - cR
	a9 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	ba = *(*int32)(unsafe.Add(a, uint32(n)+12))
	m.StepsLeft = b - 1
	az = Fn14456(m, a9, ba)
	a = m.M
	b = m.StepsLeft
	fD = m.ExcPending
	if fD != 0 {
		goto a
	}
	if az == 0 {
		goto v
	}
	bb = 1
	*(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[46]))) = bb
	cS = -2
	fE = base.I32_div_s(a9, cS)
	fF = base.I32_div_s(ba, cS)
	Q = l
bJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if Q == ba {
		goto v
	}
	c5 = base.F64_convert_i32_s(Q + fF)
	bc = a9
	bd = fE
	be = 0
bK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bc != 0 {
		goto bL
	}
	Q = Q + 1
	goto bJ
v:
	if o != 0 {
		goto u
	}
	m.StepsLeft = b - 1
	Fn14457(m, g)
	a = m.M
	b = m.StepsLeft
	fL = m.ExcPending
	if fL != 0 {
		goto a
	}
	goto u
bL:
	c6 = base.F64_convert_i32_s(bd)
	bf = base.I32_trunc_sat_f64_s(base.F64_floor(base.F64_add(base.F64_add(base.F64_add(base.F64_mul(k, c5), base.F64_mul(j, c6)), c4), float64(0.5))))
	if base.B2i32(bf <= 0)|base.B2i32(a6-bb <= bf) != 0 {
		bh = s
		goto w
	}
	bg = base.I32_trunc_sat_f64_s(base.F64_floor(base.F64_add(base.F64_add(base.F64_sub(base.F64_mul(k, c6), base.F64_mul(j, c5)), c3), float64(0.5))))
	if base.B2i32(bg <= 0)|base.B2i32(a5-bb <= bg) != 0 {
		bh = s
		goto w
	}
	fG = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[49])))
	cT = 2
	fH = *(*int32)(unsafe.Add(a, uint32(fG+bf<<(uint(cT)%32))))
	fI = *(*int32)(unsafe.Add(a, uint32(fH+bg<<(uint(cT)%32))))
	bh = fI
w:
	fJ = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[49])))
	fK = *(*int32)(unsafe.Add(a, uint32(fJ+Q<<2)))
	*(*int32)(unsafe.Add(a, uint32(fK+be))) = bh
	cU = 1
	bc = bc - cU
	bd = bd + cU
	be = be + 4
	goto bK
j:
	if o == 0 {
		goto bM
	}
bN:
	i = bp
	goto b
aC:
	bp = aA
	goto j
aE:
	c8 = base.F64_convert_i32_s(bm)
	c9 = base.F64_add(base.F64_add(base.F64_mul(k, c7), base.F64_mul(j, c8)), c4)
	cY = base.I32_trunc_sat_f64_s(base.F64_floor(c9))
	if cY < -1 {
		bo = s
		goto x
	}
	da = base.F64_add(base.F64_sub(base.F64_mul(k, c8), base.F64_mul(j, c7)), c3)
	cZ = base.I32_trunc_sat_f64_s(base.F64_floor(da))
	if base.B2i32(cZ < -1)|base.B2i32(a6 <= cY)|base.B2i32(a5 <= cZ) != 0 {
		bo = s
		goto x
	}
	m.StepsLeft = b - 1
	fR = Fn14713(m, g, da, c9, s, 0)
	a = m.M
	b = m.StepsLeft
	bo = fR
x:
	fS = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[49])))
	fT = *(*int32)(unsafe.Add(a, uint32(fS+R<<2)))
	*(*int32)(unsafe.Add(a, uint32(fT+bn))) = bo
	c0 = 1
	bl = bl - c0
	bm = bm + c0
	bn = bn + 4
	goto aD
bM:
	m.StepsLeft = b - 1
	Fn14457(m, g)
	a = m.M
	b = m.StepsLeft
	fU = m.ExcPending
	if fU != 0 {
		goto a
	}
	goto bN
L:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto g
}
func Fn16128(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var q, e, r, s, c, t, u, v, w, x, y, z, A, B, C, D int32
	var E, F, G, H, I, J, K, L, N, O, P, Q, R, S, T, U int32
	var V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak int32
	var al, am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA int32
	var aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ int32
	var aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6 int32
	var a7, a8, a9, ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm int32
	var bn, bo, bp, bq, br, bs, bt, bu, f, h, bv, bw, j, bx, k, l int32
	var by, bz, d, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM int32
	var bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2 int32
	var b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce, cf, cg, ch, ci int32
	var cj, ck, cl, cm, cn, co, cp, cq, cr, cs, ct, cu, cv, cw, cx, cy int32
	var cz, cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO int32
	var cP, cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4 int32
	var c5, c6, c7, c8, c9, da, db, dc, dd, de, df, dg, dh, di, dj, dk int32
	var dl, dm, dn, do, dp, dq, g, i, dr, ds, n, dt, o, p, du, dv int32
	var dw int32
	q = m.G0
	e = q - 48
	m.G0 = e
	m.StepsLeft = a - 1
	Fn1398(m)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(e)+36)) = 8744291
	*(*int32)(unsafe.Add(b, uint32(e)+32)) = 8427861
	m.StepsLeft = a - 1
	Fn1401(m, 2, e+32)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	c = Fn4540(m)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(b, _consts[50]))
	m.StepsLeft = a - 1
	Fn16118(m, c, u, 0, 1)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(b, _consts[51]))
	m.StepsLeft = a - 1
	Fn16118(m, c, w, 0, 1)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(b, _consts[52]))
	m.StepsLeft = a - 1
	Fn16118(m, c, y, 0, 1)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(b, _consts[53]))
	m.StepsLeft = a - 1
	Fn16118(m, c, A, 0, 1)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(b, _consts[54]))
	m.StepsLeft = a - 1
	Fn16118(m, c, C, 0, 1)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(b, _consts[55]))
	m.StepsLeft = a - 1
	Fn16118(m, c, E, 0, 1)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(b, _consts[56]))
	m.StepsLeft = a - 1
	Fn16118(m, c, G, 0, 1)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(b, _consts[57]))
	m.StepsLeft = a - 1
	Fn16118(m, c, I, 0, 1)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(b, _consts[58]))
	m.StepsLeft = a - 1
	Fn16118(m, c, K, 0, 1)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(b, _consts[59]))
	m.StepsLeft = a - 1
	Fn16118(m, c, N, 0, 1)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(b, _consts[60]))
	m.StepsLeft = a - 1
	Fn16118(m, c, P, 0, 1)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(b, _consts[61]))
	m.StepsLeft = a - 1
	Fn16118(m, c, R, 0, 1)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(b, _consts[62]))
	m.StepsLeft = a - 1
	Fn16118(m, c, T, 0, 1)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(b, _consts[63]))
	m.StepsLeft = a - 1
	Fn16118(m, c, V, 0, 1)
	b = m.M
	a = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(b, _consts[64]))
	m.StepsLeft = a - 1
	Fn16118(m, c, X, 0, 1)
	b = m.M
	a = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(b, _consts[65]))
	m.StepsLeft = a - 1
	Fn16118(m, c, Z, 0, 1)
	b = m.M
	a = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(b, _consts[66]))
	m.StepsLeft = a - 1
	Fn16118(m, c, ab, 0, 1)
	b = m.M
	a = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(b, _consts[67]))
	m.StepsLeft = a - 1
	Fn16118(m, c, ad, 0, 1)
	b = m.M
	a = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(b, _consts[68]))
	m.StepsLeft = a - 1
	Fn16118(m, c, af, 0, 1)
	b = m.M
	a = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(b, _consts[69]))
	m.StepsLeft = a - 1
	Fn16118(m, c, ah, 0, 1)
	b = m.M
	a = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(b, _consts[70]))
	m.StepsLeft = a - 1
	Fn16118(m, c, aj, 0, 1)
	b = m.M
	a = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = *(*int32)(unsafe.Add(b, _consts[71]))
	m.StepsLeft = a - 1
	Fn16118(m, c, al, 0, 1)
	b = m.M
	a = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = *(*int32)(unsafe.Add(b, _consts[72]))
	m.StepsLeft = a - 1
	Fn16118(m, c, an, 0, 1)
	b = m.M
	a = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = *(*int32)(unsafe.Add(b, _consts[73]))
	m.StepsLeft = a - 1
	Fn16118(m, c, ap, 0, 1)
	b = m.M
	a = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	ar = *(*int32)(unsafe.Add(b, _consts[74]))
	m.StepsLeft = a - 1
	Fn16118(m, c, ar, 0, 1)
	b = m.M
	a = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	at = *(*int32)(unsafe.Add(b, _consts[75]))
	m.StepsLeft = a - 1
	Fn16118(m, c, at, 0, 1)
	b = m.M
	a = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	av = *(*int32)(unsafe.Add(b, _consts[76]))
	m.StepsLeft = a - 1
	Fn16118(m, c, av, 0, 1)
	b = m.M
	a = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	ax = *(*int32)(unsafe.Add(b, _consts[77]))
	m.StepsLeft = a - 1
	Fn16118(m, c, ax, 0, 1)
	b = m.M
	a = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	az = *(*int32)(unsafe.Add(b, _consts[78]))
	m.StepsLeft = a - 1
	Fn16118(m, c, az, 0, 1)
	b = m.M
	a = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	aB = *(*int32)(unsafe.Add(b, _consts[79]))
	m.StepsLeft = a - 1
	Fn16118(m, c, aB, 0, 1)
	b = m.M
	a = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	aD = *(*int32)(unsafe.Add(b, _consts[80]))
	m.StepsLeft = a - 1
	Fn16118(m, c, aD, 0, 1)
	b = m.M
	a = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aF = *(*int32)(unsafe.Add(b, _consts[81]))
	m.StepsLeft = a - 1
	Fn16118(m, c, aF, 0, 1)
	b = m.M
	a = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	aH = *(*int32)(unsafe.Add(b, _consts[82]))
	m.StepsLeft = a - 1
	Fn16118(m, c, aH, 0, 1)
	b = m.M
	a = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	aJ = *(*int32)(unsafe.Add(b, _consts[83]))
	m.StepsLeft = a - 1
	Fn16118(m, c, aJ, 0, 1)
	b = m.M
	a = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	aL = *(*int32)(unsafe.Add(b, _consts[84]))
	m.StepsLeft = a - 1
	Fn16118(m, c, aL, 0, 1)
	b = m.M
	a = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	aN = *(*int32)(unsafe.Add(b, _consts[85]))
	m.StepsLeft = a - 1
	Fn16118(m, c, aN, 0, 1)
	b = m.M
	a = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	aP = *(*int32)(unsafe.Add(b, _consts[86]))
	m.StepsLeft = a - 1
	Fn16118(m, c, aP, 0, 1)
	b = m.M
	a = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	aR = *(*int32)(unsafe.Add(b, _consts[87]))
	m.StepsLeft = a - 1
	Fn16118(m, c, aR, 0, 1)
	b = m.M
	a = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	aT = *(*int32)(unsafe.Add(b, _consts[88]))
	m.StepsLeft = a - 1
	Fn16118(m, c, aT, 0, 1)
	b = m.M
	a = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	aV = *(*int32)(unsafe.Add(b, _consts[89]))
	m.StepsLeft = a - 1
	Fn16118(m, c, aV, 0, 1)
	b = m.M
	a = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	aX = *(*int32)(unsafe.Add(b, _consts[90]))
	m.StepsLeft = a - 1
	Fn16118(m, c, aX, 0, 1)
	b = m.M
	a = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	aZ = *(*int32)(unsafe.Add(b, _consts[91]))
	m.StepsLeft = a - 1
	Fn16118(m, c, aZ, 0, 1)
	b = m.M
	a = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	a1 = *(*int32)(unsafe.Add(b, _consts[92]))
	m.StepsLeft = a - 1
	Fn16118(m, c, a1, 0, 1)
	b = m.M
	a = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	a3 = *(*int32)(unsafe.Add(b, _consts[93]))
	m.StepsLeft = a - 1
	Fn16118(m, c, a3, 0, 1)
	b = m.M
	a = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	a5 = *(*int32)(unsafe.Add(b, _consts[94]))
	m.StepsLeft = a - 1
	Fn16118(m, c, a5, 0, 1)
	b = m.M
	a = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	a7 = *(*int32)(unsafe.Add(b, _consts[95]))
	m.StepsLeft = a - 1
	Fn16118(m, c, a7, 0, 1)
	b = m.M
	a = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	a9 = *(*int32)(unsafe.Add(b, _consts[96]))
	m.StepsLeft = a - 1
	Fn16118(m, c, a9, 0, 1)
	b = m.M
	a = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	bb = *(*int32)(unsafe.Add(b, _consts[97]))
	m.StepsLeft = a - 1
	Fn16118(m, c, bb, 0, 1)
	b = m.M
	a = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	bd = *(*int32)(unsafe.Add(b, _consts[98]))
	m.StepsLeft = a - 1
	Fn16118(m, c, bd, 0, 1)
	b = m.M
	a = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	bf = *(*int32)(unsafe.Add(b, _consts[99]))
	m.StepsLeft = a - 1
	Fn16118(m, c, bf, 0, 1)
	b = m.M
	a = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	bh = *(*int32)(unsafe.Add(b, _consts[100]))
	m.StepsLeft = a - 1
	Fn16118(m, c, bh, 0, 1)
	b = m.M
	a = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	bj = *(*int32)(unsafe.Add(b, _consts[101]))
	m.StepsLeft = a - 1
	Fn16118(m, c, bj, 0, 1)
	b = m.M
	a = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	bl = *(*int32)(unsafe.Add(b, _consts[102]))
	m.StepsLeft = a - 1
	Fn16118(m, c, bl, 0, 1)
	b = m.M
	a = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	bn = *(*int32)(unsafe.Add(b, _consts[103]))
	m.StepsLeft = a - 1
	Fn16118(m, c, bn, 0, 1)
	b = m.M
	a = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	bp = *(*int32)(unsafe.Add(b, _consts[104]))
	m.StepsLeft = a - 1
	Fn16118(m, c, bp, 0, 1)
	b = m.M
	a = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	br = Fn5023(m, 8993003)
	b = m.M
	a = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(e)+44)) = br
	bt = *(*int32)(unsafe.Add(b, uint32(c)+20))
	bu = *(*int32)(unsafe.Add(b, uint32(c)+16))
	f = bu
	h = bt * 24
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if h != 0 {
		goto d
	}
	m.StepsLeft = a - 1
	Fn4600(m, c)
	b = m.M
	a = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(e)+16)) = 8500491
	k = *(*int32)(unsafe.Add(b, uint32(e)+44))
	l = 2
	*(*int32)(unsafe.Add(b, uint32(e)+20)) = k + l
	m.StepsLeft = a - 1
	Fn1401(m, l, e+16)
	b = m.M
	a = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4966(m, k)
	b = m.M
	a = m.StepsLeft
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	d = Fn4540(m)
	b = m.M
	a = m.StepsLeft
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	bB = *(*int32)(unsafe.Add(b, _consts[50]))
	m.StepsLeft = a - 1
	Fn16118(m, d, bB, 1, 0)
	b = m.M
	a = m.StepsLeft
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	bD = *(*int32)(unsafe.Add(b, _consts[51]))
	m.StepsLeft = a - 1
	Fn16118(m, d, bD, 1, 0)
	b = m.M
	a = m.StepsLeft
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	bF = *(*int32)(unsafe.Add(b, _consts[52]))
	m.StepsLeft = a - 1
	Fn16118(m, d, bF, 1, 0)
	b = m.M
	a = m.StepsLeft
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	bH = *(*int32)(unsafe.Add(b, _consts[53]))
	m.StepsLeft = a - 1
	Fn16118(m, d, bH, 1, 0)
	b = m.M
	a = m.StepsLeft
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	bJ = *(*int32)(unsafe.Add(b, _consts[54]))
	m.StepsLeft = a - 1
	Fn16118(m, d, bJ, 1, 0)
	b = m.M
	a = m.StepsLeft
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	bL = *(*int32)(unsafe.Add(b, _consts[55]))
	m.StepsLeft = a - 1
	Fn16118(m, d, bL, 1, 0)
	b = m.M
	a = m.StepsLeft
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	bN = *(*int32)(unsafe.Add(b, _consts[56]))
	m.StepsLeft = a - 1
	Fn16118(m, d, bN, 1, 0)
	b = m.M
	a = m.StepsLeft
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	bP = *(*int32)(unsafe.Add(b, _consts[57]))
	m.StepsLeft = a - 1
	Fn16118(m, d, bP, 1, 0)
	b = m.M
	a = m.StepsLeft
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	bR = *(*int32)(unsafe.Add(b, _consts[58]))
	m.StepsLeft = a - 1
	Fn16118(m, d, bR, 1, 0)
	b = m.M
	a = m.StepsLeft
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	bT = *(*int32)(unsafe.Add(b, _consts[59]))
	m.StepsLeft = a - 1
	Fn16118(m, d, bT, 1, 0)
	b = m.M
	a = m.StepsLeft
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	bV = *(*int32)(unsafe.Add(b, _consts[60]))
	m.StepsLeft = a - 1
	Fn16118(m, d, bV, 1, 0)
	b = m.M
	a = m.StepsLeft
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	bX = *(*int32)(unsafe.Add(b, _consts[61]))
	m.StepsLeft = a - 1
	Fn16118(m, d, bX, 1, 0)
	b = m.M
	a = m.StepsLeft
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	bZ = *(*int32)(unsafe.Add(b, _consts[62]))
	m.StepsLeft = a - 1
	Fn16118(m, d, bZ, 1, 0)
	b = m.M
	a = m.StepsLeft
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	b1 = *(*int32)(unsafe.Add(b, _consts[63]))
	m.StepsLeft = a - 1
	Fn16118(m, d, b1, 1, 0)
	b = m.M
	a = m.StepsLeft
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	b3 = *(*int32)(unsafe.Add(b, _consts[64]))
	m.StepsLeft = a - 1
	Fn16118(m, d, b3, 1, 0)
	b = m.M
	a = m.StepsLeft
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	b5 = *(*int32)(unsafe.Add(b, _consts[65]))
	m.StepsLeft = a - 1
	Fn16118(m, d, b5, 1, 0)
	b = m.M
	a = m.StepsLeft
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	b7 = *(*int32)(unsafe.Add(b, _consts[66]))
	m.StepsLeft = a - 1
	Fn16118(m, d, b7, 1, 0)
	b = m.M
	a = m.StepsLeft
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	b9 = *(*int32)(unsafe.Add(b, _consts[67]))
	m.StepsLeft = a - 1
	Fn16118(m, d, b9, 1, 0)
	b = m.M
	a = m.StepsLeft
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	cb = *(*int32)(unsafe.Add(b, _consts[68]))
	m.StepsLeft = a - 1
	Fn16118(m, d, cb, 1, 0)
	b = m.M
	a = m.StepsLeft
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	cd = *(*int32)(unsafe.Add(b, _consts[69]))
	m.StepsLeft = a - 1
	Fn16118(m, d, cd, 1, 0)
	b = m.M
	a = m.StepsLeft
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	cf = *(*int32)(unsafe.Add(b, _consts[70]))
	m.StepsLeft = a - 1
	Fn16118(m, d, cf, 1, 0)
	b = m.M
	a = m.StepsLeft
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	ch = *(*int32)(unsafe.Add(b, _consts[71]))
	m.StepsLeft = a - 1
	Fn16118(m, d, ch, 1, 0)
	b = m.M
	a = m.StepsLeft
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	cj = *(*int32)(unsafe.Add(b, _consts[72]))
	m.StepsLeft = a - 1
	Fn16118(m, d, cj, 1, 0)
	b = m.M
	a = m.StepsLeft
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	cl = *(*int32)(unsafe.Add(b, _consts[73]))
	m.StepsLeft = a - 1
	Fn16118(m, d, cl, 1, 0)
	b = m.M
	a = m.StepsLeft
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	cn = *(*int32)(unsafe.Add(b, _consts[74]))
	m.StepsLeft = a - 1
	Fn16118(m, d, cn, 1, 0)
	b = m.M
	a = m.StepsLeft
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	cp = *(*int32)(unsafe.Add(b, _consts[75]))
	m.StepsLeft = a - 1
	Fn16118(m, d, cp, 1, 0)
	b = m.M
	a = m.StepsLeft
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	cr = *(*int32)(unsafe.Add(b, _consts[76]))
	m.StepsLeft = a - 1
	Fn16118(m, d, cr, 1, 0)
	b = m.M
	a = m.StepsLeft
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	ct = *(*int32)(unsafe.Add(b, _consts[77]))
	m.StepsLeft = a - 1
	Fn16118(m, d, ct, 1, 0)
	b = m.M
	a = m.StepsLeft
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	cv = *(*int32)(unsafe.Add(b, _consts[78]))
	m.StepsLeft = a - 1
	Fn16118(m, d, cv, 1, 0)
	b = m.M
	a = m.StepsLeft
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	cx = *(*int32)(unsafe.Add(b, _consts[79]))
	m.StepsLeft = a - 1
	Fn16118(m, d, cx, 1, 0)
	b = m.M
	a = m.StepsLeft
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	cz = *(*int32)(unsafe.Add(b, _consts[80]))
	m.StepsLeft = a - 1
	Fn16118(m, d, cz, 1, 0)
	b = m.M
	a = m.StepsLeft
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	cB = *(*int32)(unsafe.Add(b, _consts[81]))
	m.StepsLeft = a - 1
	Fn16118(m, d, cB, 1, 0)
	b = m.M
	a = m.StepsLeft
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	cD = *(*int32)(unsafe.Add(b, _consts[82]))
	m.StepsLeft = a - 1
	Fn16118(m, d, cD, 1, 0)
	b = m.M
	a = m.StepsLeft
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	cF = *(*int32)(unsafe.Add(b, _consts[83]))
	m.StepsLeft = a - 1
	Fn16118(m, d, cF, 1, 0)
	b = m.M
	a = m.StepsLeft
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	cH = *(*int32)(unsafe.Add(b, _consts[84]))
	m.StepsLeft = a - 1
	Fn16118(m, d, cH, 1, 0)
	b = m.M
	a = m.StepsLeft
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	cJ = *(*int32)(unsafe.Add(b, _consts[85]))
	m.StepsLeft = a - 1
	Fn16118(m, d, cJ, 1, 0)
	b = m.M
	a = m.StepsLeft
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	cL = *(*int32)(unsafe.Add(b, _consts[86]))
	m.StepsLeft = a - 1
	Fn16118(m, d, cL, 1, 0)
	b = m.M
	a = m.StepsLeft
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	cN = *(*int32)(unsafe.Add(b, _consts[87]))
	m.StepsLeft = a - 1
	Fn16118(m, d, cN, 1, 0)
	b = m.M
	a = m.StepsLeft
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	cP = *(*int32)(unsafe.Add(b, _consts[88]))
	m.StepsLeft = a - 1
	Fn16118(m, d, cP, 1, 0)
	b = m.M
	a = m.StepsLeft
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	cR = *(*int32)(unsafe.Add(b, _consts[89]))
	m.StepsLeft = a - 1
	Fn16118(m, d, cR, 1, 0)
	b = m.M
	a = m.StepsLeft
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	cT = *(*int32)(unsafe.Add(b, _consts[90]))
	m.StepsLeft = a - 1
	Fn16118(m, d, cT, 1, 0)
	b = m.M
	a = m.StepsLeft
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	cV = *(*int32)(unsafe.Add(b, _consts[91]))
	m.StepsLeft = a - 1
	Fn16118(m, d, cV, 1, 0)
	b = m.M
	a = m.StepsLeft
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	cX = *(*int32)(unsafe.Add(b, _consts[92]))
	m.StepsLeft = a - 1
	Fn16118(m, d, cX, 1, 0)
	b = m.M
	a = m.StepsLeft
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	cZ = *(*int32)(unsafe.Add(b, _consts[93]))
	m.StepsLeft = a - 1
	Fn16118(m, d, cZ, 1, 0)
	b = m.M
	a = m.StepsLeft
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	c1 = *(*int32)(unsafe.Add(b, _consts[94]))
	m.StepsLeft = a - 1
	Fn16118(m, d, c1, 1, 0)
	b = m.M
	a = m.StepsLeft
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	c3 = *(*int32)(unsafe.Add(b, _consts[95]))
	m.StepsLeft = a - 1
	Fn16118(m, d, c3, 1, 0)
	b = m.M
	a = m.StepsLeft
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	c5 = *(*int32)(unsafe.Add(b, _consts[96]))
	m.StepsLeft = a - 1
	Fn16118(m, d, c5, 1, 0)
	b = m.M
	a = m.StepsLeft
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	c7 = *(*int32)(unsafe.Add(b, _consts[97]))
	m.StepsLeft = a - 1
	Fn16118(m, d, c7, 1, 0)
	b = m.M
	a = m.StepsLeft
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	c9 = *(*int32)(unsafe.Add(b, _consts[98]))
	m.StepsLeft = a - 1
	Fn16118(m, d, c9, 1, 0)
	b = m.M
	a = m.StepsLeft
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	db = *(*int32)(unsafe.Add(b, _consts[99]))
	m.StepsLeft = a - 1
	Fn16118(m, d, db, 1, 0)
	b = m.M
	a = m.StepsLeft
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	dd = *(*int32)(unsafe.Add(b, _consts[100]))
	m.StepsLeft = a - 1
	Fn16118(m, d, dd, 1, 0)
	b = m.M
	a = m.StepsLeft
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	df = *(*int32)(unsafe.Add(b, _consts[101]))
	m.StepsLeft = a - 1
	Fn16118(m, d, df, 1, 0)
	b = m.M
	a = m.StepsLeft
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	dh = *(*int32)(unsafe.Add(b, _consts[102]))
	m.StepsLeft = a - 1
	Fn16118(m, d, dh, 1, 0)
	b = m.M
	a = m.StepsLeft
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	dj = *(*int32)(unsafe.Add(b, _consts[103]))
	m.StepsLeft = a - 1
	Fn16118(m, d, dj, 1, 0)
	b = m.M
	a = m.StepsLeft
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	dl = *(*int32)(unsafe.Add(b, _consts[104]))
	m.StepsLeft = a - 1
	Fn16118(m, d, dl, 1, 0)
	b = m.M
	a = m.StepsLeft
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	dn = Fn5023(m, 8993003)
	b = m.M
	a = m.StepsLeft
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(e)+44)) = dn
	dp = *(*int32)(unsafe.Add(b, uint32(d)+20))
	dq = *(*int32)(unsafe.Add(b, uint32(d)+16))
	g = dq
	i = dp * 24
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if i != 0 {
		goto f
	}
	m.StepsLeft = a - 1
	Fn4600(m, d)
	b = m.M
	a = m.StepsLeft
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(e))) = 8493854
	o = *(*int32)(unsafe.Add(b, uint32(e)+44))
	p = 2
	*(*int32)(unsafe.Add(b, uint32(e)+4)) = o + p
	m.StepsLeft = a - 1
	Fn1401(m, p, e)
	b = m.M
	a = m.StepsLeft
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4966(m, o)
	b = m.M
	a = m.StepsLeft
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn1400(m)
	b = m.M
	a = m.StepsLeft
	dw = m.ExcPending
	if dw == 0 {
		m.G0 = e + 48
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
d:
	bv = int32(*(*uint8)(unsafe.Add(b, uint32(f+8))))
	if bv != 0 {
		goto g
	}
h:
	j = 24
	f = f + j
	h = h - j
	goto c
g:
	m.StepsLeft = a - 1
	Fn16129(m, f, e+44)
	b = m.M
	a = m.StepsLeft
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	goto h
f:
	dr = int32(*(*uint8)(unsafe.Add(b, uint32(g+8))))
	if dr != 0 {
		goto i
	}
b:
	n = 24
	g = g + n
	i = i - n
	goto e
i:
	m.StepsLeft = a - 1
	Fn16129(m, g, e+44)
	b = m.M
	a = m.StepsLeft
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn16314(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var aV, h, b, I, d, J, aW, aX, aY, aZ, z, n, a0, K, a1, A int32
	var L, N, O, a2, a3, P, a4, Q, q, a5, a6, a7, R, a8, a9, ba int32
	var S, T, bb, bc, U, bd, V, be, W, bf, B, g, bg, bh, bi, X int32
	var e, bj, C, Y, Z, aa, bk, bl, t, bm, bn, r, bo, bp, bq, br int32
	var bs, bt, bu, bv, i, ab, u, bw, ac, bx, ad, by, bz, bA, bB, bC int32
	var bD, ae, bE, bF, bG, bH, af, v, bI, ag, bJ, ah, ai, bK, aj, ak int32
	var al, am, o, an, ao, bL, bM, bN, ap, aq, bO, bP, bQ, bR, bS, ar int32
	var j, bT, bU, bV, bW, bX, bY, as, bZ, b0, at, b1, b2, b3, b4, b5 int32
	var b6, b7, b8, b9, ca, cb, cc, cd, ce, cf, cg, ch, au, ci, cj, D int32
	var ck, av, aw, cl, E, cm, ax, cn, co, ay, cp, cq, az, cr, aA, cs int32
	var aB, ct, cu, F, cv, cw, cx, cy, cz, cA, s, aC, aD, cB, G, cC int32
	var cD, w, l, cE, aE, k, aF, aG, aH, cF, cG, cH, cI, p, aI, aJ int32
	var cJ, cK, cL, cM, cN, cO, cP, cQ, cR, x, cS, cT, aK, cU, cV, H int32
	var cW, aL, aM, cX, aN, cY, cZ, aO, aP, c0, c1, aQ, aR, y, c2, aS int32
	var c3, c4, c5, c6, f int32
	var aT, aU, c7, c8, c9, da, db int64
	_, _, _, _, _, _ = bV, bX, bZ, b5, cb, cd
	aV = m.G0
	h = aV - 16
	m.G0 = h
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	I = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = I
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if base.B2i32(J == 2)|base.B2i32(l1 == 0)&base.B2i32(J == 1) != 0 {
		goto f
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(I)+35)))
	if aW&2 == 0 {
		goto i
	}
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(d)+14)))
	if aX != 0 {
		goto i
	}
	aY = int32(*(*uint16)(unsafe.Add(a, uint32(b)+24)))
	aZ = aY & 65534
	*(*uint16)(unsafe.Add(a, uint32(b)+24)) = uint16(aZ)
i:
	z = 0
	n = int32(*(*uint16)(unsafe.Add(a, uint32(b)+24)))
	if base.B2i32(l1 == z)|base.B2i32(n&1 == z) == z {
		goto w
	}
	if l1 != 0 {
		goto x
	}
	if n&128 == 0 {
		goto d
	}
j:
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	O = a1
y:
	a2 = *(*int32)(unsafe.Add(a, uint32(O)))
	if a2 == 0 {
		goto d
	}
	f = 262
b:
	m.G0 = h + 16
	m.StepsLeft = c
	return f
f:
	if l2 != 0 {
		goto z
	}
A:
	y = 0
	if l1 == y {
		f = y
		goto b
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(l0)))
	aS = *(*int32)(unsafe.Add(a, uint32(c2)+512))
	c3 = *(*int32)(unsafe.Add(a, uint32(d)+104))
	if aS <= c3 {
		f = y
		goto b
	}
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+6)))
	if c4 == 0 {
		f = y
		goto b
	}
	m.StepsLeft = c - 1
	c5 = Fn16316(m, d, aS)
	a = m.M
	c = m.StepsLeft
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	f = c5
	goto b
w:
	f = 8
	goto b
d:
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if a3 == 0 {
		goto k
	}
	P = 262
	if n&64 != 0 {
		goto B
	}
C:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if Q == 0 {
		goto k
	}
	q = Q
D:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(q)))
	if a5 == l0 {
		goto l
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if a6 != 1 {
		goto l
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(q)+8)))
	if a7 != 1 {
		f = P
		goto b
	}
l:
	R = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if R != 0 {
		q = R
		goto D
	}
k:
	a8 = n & 65519
	*(*uint16)(unsafe.Add(a, uint32(b)+24)) = uint16(a8)
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if a9 == 0 {
		goto E
	}
F:
	S = b + 36
	T = 0
G:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bb = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if bb == 0 {
		goto m
	}
	D = T
H:
	if base.B2i32(l1 == 0)|D != 0 {
		w = D
		goto n
	}
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	if ck&1 != 0 {
		l = 8
		goto c
	}
	av = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if av != 0 {
		s = av
		goto g
	}
	aw = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+22)) = uint8(aw)
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(d)+17)))
	if cl != aw {
		goto o
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(d)+18)))
	if base.B2i32(5 < uint32(E))|base.B2i32(int32(1)<<(uint(E)%32)&35 == 0) != 0 {
		goto p
	}
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(d)+13)))
	if cm != 0 {
		goto I
	}
	ax = *(*int32)(unsafe.Add(a, uint32(d)+64))
	cn = *(*int32)(unsafe.Add(a, uint32(ax)))
	co = *(*int32)(unsafe.Add(a, uint32(cn)+28))
	m.StepsLeft = c - 1
	ay = m.T0[co].(func(*base.Module, int32, int32) int32)(m, ax, 2)
	a = m.M
	c = m.StepsLeft
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	if ay != 0 {
		s = ay
		goto g
	}
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(d)+18)))
	az = cq
J:
	if az&255 == 5 {
		goto p
	}
	cr = 2
	*(*uint8)(unsafe.Add(a, uint32(d)+18)) = uint8(cr)
p:
	if l1 < 2 {
		goto q
	}
K:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(d)+18)))
	if base.B2i32(4 <= uint32(aA))&base.B2i32(aA != 5) != 0 {
		goto q
	}
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(d)+13)))
	if cs == 0 {
		goto L
	}
M:
	cw = 4
	*(*uint8)(unsafe.Add(a, uint32(d)+18)) = uint8(cw)
q:
	cB = 2
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(cB)
	*(*int64)(unsafe.Add(a, uint32(d)+80)) = 0
	G = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = G
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = G
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = G
o:
	m.StepsLeft = c - 1
	cC = Fn16318(m, b)
	a = m.M
	c = m.StepsLeft
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	w = cC
n:
	if w == 0 {
		goto N
	}
	l = w
c:
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(b)+20)))
	aE = cE
	k = l
O:
	if aE&255 != 0 {
		goto h
	}
	aF = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if aF == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+72))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+20))
	m.StepsLeft = c - 1
	Fn16289(m, aG)
	a = m.M
	c = m.StepsLeft
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	cG = *(*int32)(unsafe.Add(a, uint32(aH)+228))
	db = *(*int64)(unsafe.Add(a, uint32(cG)+16))
	if db != 0 {
		goto h
	}
	m.StepsLeft = c - 1
	Fn16345(m, aH)
	a = m.M
	c = m.StepsLeft
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
h:
	if k&255 != 5 {
		f = k
		goto b
	}
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(b)+20)))
	if cI != 0 {
		f = k
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(p)+456))
	if aI == 0 {
		f = k
		goto b
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(p)+464))
	if aJ < 0 {
		f = k
		goto b
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(p)+460))
	m.StepsLeft = c - 1
	cK = m.T0[aI].(func(*base.Module, int32, int32) int32)(m, cJ, aJ)
	a = m.M
	c = m.StepsLeft
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	if cK != 0 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(p)+464)) = -1
	f = k
	goto b
Q:
	A = K
R:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	L = *(*int32)(unsafe.Add(a, uint32(A)))
	if L != l0 {
		O = L
		goto y
	}
	N = *(*int32)(unsafe.Add(a, uint32(A)+12))
	if N != 0 {
		A = N
		goto R
	}
	goto d
x:
	if n&128 != 0 {
		goto j
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+20)))
	if a0 == 2 {
		goto j
	}
	if l1 < 2 {
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if K != 0 {
		goto Q
	}
	goto d
B:
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if a4 != l0 {
		f = P
		goto b
	}
	goto C
E:
	ba = n | 16
	*(*uint16)(unsafe.Add(a, uint32(b)+24)) = uint16(ba)
	goto F
N:
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if cN != 0 {
		goto r
	}
	cO = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cO + 1
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if cP == 0 {
		goto r
	}
	cQ = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+40)) = uint8(cQ)
	cR = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l0 + 32
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = cR
r:
	if l1 != 0 {
		goto S
	}
	x = 1
T:
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(x)
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(b)+20)))
	if uint32(cS) < uint32(x) {
		goto U
	}
V:
	if l1 == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = l0
	cT = int32(*(*uint16)(unsafe.Add(a, uint32(b)+24)))
	if 1 < l1 {
		goto W
	}
	aK = 0
X:
	cU = cT&65471 | aK
	*(*uint16)(unsafe.Add(a, uint32(b)+24)) = uint16(cU)
	cV = *(*int32)(unsafe.Add(a, uint32(b)+48))
	H = *(*int32)(unsafe.Add(a, uint32(b)+12))
	cW = *(*int32)(unsafe.Add(a, uint32(H)+56))
	aL = *(*int32)(unsafe.Add(a, uint32(cW)+28))
	aM = 16711935
	if cV == base.I32_rotr(aL&aM, int32(8))|base.I32_rotr(aL, int32(24))&aM {
		goto f
	}
	cX = *(*int32)(unsafe.Add(a, uint32(H)+72))
	m.StepsLeft = c - 1
	aN = Fn16331(m, cX)
	a = m.M
	c = m.StepsLeft
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	if aN != 0 {
		f = aN
		goto b
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(H)+56))
	aO = *(*int32)(unsafe.Add(a, uint32(b)+48))
	aP = 16711935
	*(*int32)(unsafe.Add(a, uint32(cZ)+28)) = base.I32_rotr(aO&aP, int32(8)) | base.I32_rotr(aO, int32(24))&aP
	goto f
m:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bc = *(*int32)(unsafe.Add(a, uint32(b)))
	m.StepsLeft = c - 1
	U = Fn16502(m, bc)
	a = m.M
	c = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	if U != 0 {
		l = U
		goto c
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)))
	be = *(*int32)(unsafe.Add(a, uint32(V)+220))
	m.StepsLeft = c - 1
	W = m.T0[be].(func(*base.Module, int32, int32, int32, int32) int32)(m, V, 1, h+12, 0)
	a = m.M
	c = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	if W != 0 {
		l = W
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(h)+12))
	g = *(*int32)(unsafe.Add(a, uint32(B)+8))
	bg = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if bg == 1 {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(g)+72)) = B
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = b
	bi = 100
	*(*uint8)(unsafe.Add(a, uint32(g)+9)) = uint8(bi)
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 1
	X = *(*int32)(unsafe.Add(a, uint32(B)+4))
	*(*int32)(unsafe.Add(a, uint32(g)+56)) = X
	e = X
Z:
	bj = *(*int32)(unsafe.Add(a, uint32(b)))
	C = *(*int32)(unsafe.Add(a, uint32(bj)+28))
	Y = *(*int32)(unsafe.Add(a, uint32(e)+28))
	Z = 16711935
	aa = base.I32_rotr(Y&Z, int32(8)) | base.I32_rotr(Y, int32(24))&Z
	if aa != 0 {
		goto aa
	}
ab:
	t = C
ac:
	bm = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aT = *(*int64)(unsafe.Add(a, uint32(bm)+32))
	if t != 0 {
		goto ad
	}
	aU = 1
ae:
	if base.B2i32(aU == 0) == 0 {
		goto af
	}
	r = 26
	c7 = *(*int64)(unsafe.Add(a, uint32(e)))
	c8 = *(*int64)(unsafe.Add(a, uint32(e+8)))
	if c7^7358993341780611411|(c8^14390908035101295) != 0 {
		o = r
		goto e
	}
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(e)+18)))
	if 2 <= uint32(bo) {
		goto ag
	}
ah:
	br = int32(*(*uint8)(unsafe.Add(a, uint32(e)+19)))
	if 1 < uint32(br) {
		o = r
		goto e
	}
	bs = int32(*(*uint16)(unsafe.Add(a, uint32(e)+21)))
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(e+23))))
	if bs^8256|(bt^32) != 0 {
		o = r
		goto e
	}
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(e)+17)))
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	i = bu<<16 | bv<<8
	if (i-1)&i|base.B2i32(65536 < uint32(i))|base.B2i32(uint32(i) < 257) != 0 {
		o = r
		goto e
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(e)+20)))
	u = i - ab
	bw = *(*int32)(unsafe.Add(a, uint32(S)))
	if i != bw {
		goto ai
	}
	if uint32(t) <= uint32(C) {
		ad = t
		goto s
	}
	if aT&268435457 == 1 {
		ad = C
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 8867315
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 77570
	*(*int32)(unsafe.Add(a, uint32(h))) = 8557890
	ac = 11
	m.StepsLeft = c - 1
	Fn16233(m, ac, 8777808, h)
	a = m.M
	c = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	o = ac
e:
	an = *(*int32)(unsafe.Add(a, uint32(g)+72))
	ao = *(*int32)(unsafe.Add(a, uint32(an)+20))
	m.StepsLeft = c - 1
	Fn16289(m, an)
	a = m.M
	c = m.StepsLeft
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	bM = *(*int32)(unsafe.Add(a, uint32(ao)+228))
	c9 = *(*int64)(unsafe.Add(a, uint32(bM)+16))
	if c9 == 0 {
		goto aj
	}
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	l = o
	goto c
al:
	D = 0
	goto H
a:
	m.StepsLeft = c
	return 0
Y:
	bh = *(*int32)(unsafe.Add(a, uint32(g)+56))
	e = bh
	goto Z
aa:
	bk = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bl = *(*int32)(unsafe.Add(a, uint32(e)+92))
	if bk == bl {
		t = aa
		goto ac
	}
	goto ab
t:
	goto al
ai:
	ap = *(*int32)(unsafe.Add(a, uint32(g)+72))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+20))
	m.StepsLeft = c - 1
	Fn16289(m, ap)
	a = m.M
	c = m.StepsLeft
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	bP = *(*int32)(unsafe.Add(a, uint32(aq)+228))
	da = *(*int64)(unsafe.Add(a, uint32(bP)+16))
	if da == 0 {
		goto am
	}
an:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = u
	bR = int32(*(*uint16)(unsafe.Add(a, uint32(b)+24)))
	bS = bR | 2
	*(*uint16)(unsafe.Add(a, uint32(b)+24)) = uint16(bS)
	ar = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ar != 0 {
		goto ao
	}
ap:
	ch = *(*int32)(unsafe.Add(a, uint32(b)))
	m.StepsLeft = c - 1
	au = Fn16457(m, ch, S, ab)
	a = m.M
	c = m.StepsLeft
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	if au != 0 {
		l = au
		goto c
	}
	cj = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if cj == 0 {
		goto m
	}
	goto t
u:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	bI = v - 35
	*(*uint16)(unsafe.Add(a, uint32(b)+30)) = uint16(bI)
	ag = 255
	bJ = base.I32_div_u_s(v<<5-384, ag)
	ah = 23
	ai = bJ - ah
	*(*uint16)(unsafe.Add(a, uint32(b)+32)) = uint16(ai)
	*(*uint16)(unsafe.Add(a, uint32(b)+28)) = uint16(ai)
	bK = base.I32_div_u_s(v<<6-768, ag)
	aj = bK - ah
	*(*uint16)(unsafe.Add(a, uint32(b)+26)) = uint16(aj)
	ak = 127
	al = aj & 65535
	if uint32(ak) <= uint32(al) {
		goto aq
	}
	am = al
ar:
	*(*uint8)(unsafe.Add(a, uint32(b)+21)) = uint8(am)
	goto t
ad:
	aU = aT & 33554432
	goto ae
af:
	bn = *(*int32)(unsafe.Add(a, uint32(b)+40))
	af = 0
	v = bn
	goto u
ag:
	bp = int32(*(*uint16)(unsafe.Add(a, uint32(b)+24)))
	bq = bp | 1
	*(*uint16)(unsafe.Add(a, uint32(b)+24)) = uint16(bq)
	goto ah
s:
	if uint32(u) < 480 {
		o = r
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i
	by = int32(*(*uint16)(unsafe.Add(a, uint32(b)+24)))
	bz = by | 2
	*(*uint16)(unsafe.Add(a, uint32(b)+24)) = uint16(bz)
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(e)+55)))
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(e)+54)))
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(e)+53)))
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(e)+52)))
	ae = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+17)) = uint8(base.B2i32(bA|(bB|(bC|bD)) != ae))
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(e)+67)))
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(e)+66)))
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(e)+65)))
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(e)+64)))
	*(*uint8)(unsafe.Add(a, uint32(b)+18)) = uint8(base.B2i32(bE|(bF|(bG|bH)) != ae))
	af = ad
	v = u
	goto u
aq:
	am = ak
	goto ar
aj:
	m.StepsLeft = c - 1
	Fn16345(m, ao)
	a = m.M
	c = m.StepsLeft
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	goto ak
am:
	m.StepsLeft = c - 1
	Fn16345(m, aq)
	a = m.M
	c = m.StepsLeft
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	goto an
ao:
	j = ar - 4
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = j
	bT = *(*int32)(unsafe.Add(a, _consts[105]))
	if uint32(j) < uint32(bT) {
		goto v
	}
	bU = *(*int32)(unsafe.Add(a, _consts[106]))
	if uint32(bU) <= uint32(j) {
		goto v
	}
	bV = 13710616
	bW = *(*int32)(unsafe.Add(a, _consts[107]))
	*(*int32)(unsafe.Add(a, uint32(j))) = bW
	*(*int32)(unsafe.Add(a, _consts[107])) = j
	bX = 13710256
	bY = *(*int32)(unsafe.Add(a, _consts[108]))
	as = 1
	*(*int32)(unsafe.Add(a, _consts[108])) = bY - as
	bZ = 13710620
	b0 = *(*int32)(unsafe.Add(a, _consts[109]))
	at = b0 + as
	*(*int32)(unsafe.Add(a, _consts[109])) = at
	b1 = *(*int32)(unsafe.Add(a, _consts[110]))
	*(*int32)(unsafe.Add(a, _consts[111])) = base.B2i32(at < b1)
as:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	goto ap
v:
	b2 = *(*int32)(unsafe.Add(a, _consts[112]))
	m.StepsLeft = c - 1
	b3 = m.T0[b2].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	c = m.StepsLeft
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	b5 = 13710260
	b6 = *(*int32)(unsafe.Add(a, _consts[113]))
	*(*int32)(unsafe.Add(a, _consts[113])) = b6 - b3
	b7 = *(*int32)(unsafe.Add(a, _consts[114]))
	if b7 != 0 {
		goto at
	}
au:
	cf = *(*int32)(unsafe.Add(a, _consts[115]))
	m.StepsLeft = c - 1
	m.T0[cf].(func(*base.Module, int32))(m, j)
	a = m.M
	c = m.StepsLeft
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	goto as
at:
	b8 = *(*int32)(unsafe.Add(a, _consts[112]))
	m.StepsLeft = c - 1
	b9 = m.T0[b8].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	c = m.StepsLeft
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	cb = 13710252
	cc = *(*int32)(unsafe.Add(a, _consts[116]))
	*(*int32)(unsafe.Add(a, _consts[116])) = cc - b9
	cd = 13710288
	ce = *(*int32)(unsafe.Add(a, _consts[117]))
	*(*int32)(unsafe.Add(a, _consts[117])) = ce - 1
	goto au
g:
	if s != 517 {
		goto av
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(b)+20)))
	if aC != 0 {
		goto aw
	}
	aD = 5
ax:
	aE = aC
	k = aD
	goto O
I:
	az = E
	goto J
ay:
	l = 5
	goto c
az:
	cx = *(*int32)(unsafe.Add(a, uint32(d)+196))
	cy = *(*int32)(unsafe.Add(a, uint32(d)+192))
	m.StepsLeft = c - 1
	cz = m.T0[cy].(func(*base.Module, int32) int32)(m, cx)
	a = m.M
	c = m.StepsLeft
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	if cz != 0 {
		goto K
	}
	goto ay
L:
	aB = *(*int32)(unsafe.Add(a, uint32(d)+64))
	ct = *(*int32)(unsafe.Add(a, uint32(aB)))
	cu = *(*int32)(unsafe.Add(a, uint32(ct)+28))
	m.StepsLeft = c - 1
	F = m.T0[cu].(func(*base.Module, int32, int32) int32)(m, aB, 4)
	a = m.M
	c = m.StepsLeft
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	if F == 5 {
		goto az
	}
	if F != 0 {
		s = F
		goto g
	}
	goto M
av:
	if s != 0 {
		w = s
		goto n
	}
	goto o
aw:
	aD = 517
	goto ax
P:
	cM = *(*int32)(unsafe.Add(a, uint32(p)+464))
	*(*int32)(unsafe.Add(a, uint32(p)+464)) = cM + 1
	T = k
	goto G
S:
	x = 2
	goto T
U:
	*(*uint8)(unsafe.Add(a, uint32(b)+20)) = uint8(x)
	goto V
W:
	aK = 64
	goto X
z:
	c0 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)+56))
	aQ = *(*int32)(unsafe.Add(a, uint32(c1)+40))
	aR = 16711935
	*(*int32)(unsafe.Add(a, uint32(l2))) = base.I32_rotr(aQ&aR, int32(8)) | base.I32_rotr(aQ, int32(24))&aR
	goto A
}
func Fn16586(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var aT, c3, b, aU, aV, c4, k, ad, aW, c5, ae, c6, aX, aY, aZ, a0 int32
	var a1, a2, E, a3, af, ag, a4, a5, ah, a6, ai, a7, c7, aj, c8, a8 int32
	var a9, ba, bb, bc, bd, F, be, ak, al, c9, bf, am, bg, bh, bi, da int32
	var bj, an, bk, bl, bm, bn, bo, ao, T, J, h, l, Q, U, p, bp int32
	var V, q, bq, br, bs, K, j, db, dc, dd, de, df, bt, bu, dg, dh int32
	var i, bv, L, r, bw, bx, W, d, g, by, di, dj, dk, dl, dm, dn int32
	var do, dp, dq, dr, bz, ds, bA, dt, du, dv, dw, bB, bC, bD, dx, ap int32
	var dy, n, bE, aq, bF, dz, ar, dA, bG, bH, bI, bJ, bK, bL, bM, as int32
	var dB, s, bN, bO, N, X, dC, dD, dE, R, dF, bP, dG, bQ, dH, dI int32
	var dJ, dK, dL, dM, dN, dO, dP, dQ, at, au, av, aw, ax, bR, bS, bT int32
	var ay, bU, Y, o, S, az, bV, dR, aA, dS, bW, bX, bY, bZ, b0, b1 int32
	var b2, aB, dT, G, b3, O, dU, dV, dW, aC, b4, dX, b5, b6, dY, dZ int32
	var aD, aE, aF, aG, aH, b7, b8, b9, aI, ca, Z, cb, cc, t, u, v int32
	var cd, ce, cf, w, cg, d0, d1, ch, ci, cj, aJ, d2, d3, d4, d5, d6 int32
	var d7, e, f, P, aa, d8, d9, aK, ea, ck, x int32
	var cl, aL, cm, cn, co, cp, cq, eb, y, cr, aM, cs, ct, cu, cv, cw int64
	var ec, z, ed, ee, ef, eg, eh, ei, ej, ek, ab, cx, aN, cy, cz, el int64
	var em, en, eo, ep, A, cA, cB, cC, cD, cE, cF, cG, B, eq, er, es int64
	var et, eu, ev, ew, ex, ac, cH, ey, ez, eA, eB, eC, eD, eE, eF, eG int64
	var eH, eI, eJ, eK, eL, eM, eN, eO, eP, eQ, eR, eS, aO, cI, aP, cJ int64
	var cK, aQ, cL, cM, cN, cO, cP, eT, C, cQ, aR, cR, cS, cT, cU, cV int64
	var eU, D, eV, eW, eX, eY, eZ, e0, e1, e2, aS, cW, cX, cY int64
	var H, cZ, c0, c1, I, c2 float64
	aT = 0
	c3 = m.G0
	b = c3 - 112
	m.G0 = b
	aU = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if l3 != 0 {
		goto w
	}
	a6 = int32(*(*int8)(unsafe.Add(a, uint32(l1))))
	if 0 <= a6 {
		goto x
	}
	ai = int32(*(*int8)(unsafe.Add(a, uint32(l1)+1)))
	a7 = ai & 255
	if 0 <= ai {
		goto y
	}
	aj = int32(*(*int8)(unsafe.Add(a, uint32(l1)+2)))
	if 0 <= aj {
		goto z
	}
	a8 = int32(*(*int8)(unsafe.Add(a, uint32(l1))))
	cr = base.I64_extend_i32_u(a8) & 255
	if 0 <= a8 {
		z = cr
		F = l1
		goto e
	}
	a9 = int32(*(*int8)(unsafe.Add(a, uint32(l1)+3)))
	aM = 255
	cs = base.I64_extend_i32_u(a9)&aM ^ (base.I64_extend_i32_u(ai)&aM<<14 ^ base.I64_extend_i32_u(aj)&aM<<7 ^ cr<<21) ^ 270548992
	if 0 <= a9 {
		z = cs
		F = l1 + 3
		goto e
	}
	ba = int32(*(*int8)(unsafe.Add(a, uint32(l1)+4)))
	ct = base.I64_extend_i32_u(ba)&255 ^ cs<<7 ^ 16384
	if 0 <= ba {
		z = ct
		F = l1 + 4
		goto e
	}
	bb = int32(*(*int8)(unsafe.Add(a, uint32(l1)+5)))
	cu = base.I64_extend_i32_u(bb)&255 ^ ct<<7 ^ 16384
	if 0 <= bb {
		z = cu
		F = l1 + 5
		goto e
	}
	bc = int32(*(*int8)(unsafe.Add(a, uint32(l1)+6)))
	cv = base.I64_extend_i32_u(bc)&255 ^ cu<<7 ^ 16384
	if 0 <= bc {
		z = cv
		F = l1 + 6
		goto e
	}
	bd = int32(*(*int8)(unsafe.Add(a, uint32(l1)+7)))
	cw = base.I64_extend_i32_u(bd)&255 ^ cv<<7 ^ 16384
	if 0 <= bd {
		z = cw
		F = l1 + 7
		goto e
	}
	ec = int64(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	z = ec | cw<<8 ^ 32768
	F = l1 + 8
e:
	if 4294967296 <= uint64(z) {
		goto A
	}
	be = base.I32_wrap_i64(z)
B:
	ak = be
	al = F - l1 + 1
m:
	*(*int32)(unsafe.Add(a, uint32(b+108))) = ak
	c9 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	bf = al & 255
	am = c9
C:
	bl = bf
	bm = aU
	bn = am
	bo = aT
	ao = am
D:
	if uint32(ao) <= uint32(l0) {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 8867315
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 93781
	*(*int32)(unsafe.Add(a, uint32(b))) = 8557890
	m.StepsLeft = c - 1
	Fn16233(m, 11, 8777808, b)
	a = m.M
	c = m.StepsLeft
	d6 = m.ExcPending
	if d6 != 0 {
		goto f
	}
	d7 = 11
	*(*uint8)(unsafe.Add(a, uint32(l2)+23)) = uint8(d7)
	x = aT
c:
	m.G0 = b + 112
	m.StepsLeft = c
	return x
l:
	d8 = *(*int32)(unsafe.Add(a, uint32(l2)))
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)+16))
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(d9+Q))))
	if aK == 0 {
		x = P
		goto c
	}
	if aK&2 != 0 {
		goto F
	}
G:
	x = 0 - P
	goto c
a:
	P = f
	aa = base.B2i32(e == 0)
	goto l
n:
	bl = bj
	bm = aU + 40
	bn = an
	bo = 1
	ao = bk + an
	goto D
o:
	da = int32(*(*uint8)(unsafe.Add(a, uint32(bh)+uint32(_consts[118]))))
	bj = bg
	an = bi
	bk = da
	goto n
w:
	aV = int32(*(*int8)(unsafe.Add(a, uint32(l1)+1)))
	if 0 <= aV {
		goto H
	}
	k = l1 + 1
	ad = int32(*(*int8)(unsafe.Add(a, uint32(k)+1)))
	aW = ad & 255
	if 0 <= ad {
		goto I
	}
	ae = int32(*(*int8)(unsafe.Add(a, uint32(k)+2)))
	if 0 <= ae {
		goto J
	}
	aX = int32(*(*int8)(unsafe.Add(a, uint32(k))))
	cl = base.I64_extend_i32_u(aX) & 255
	if 0 <= aX {
		y = cl
		E = k
		goto g
	}
	aY = int32(*(*int8)(unsafe.Add(a, uint32(k)+3)))
	aL = 255
	cm = base.I64_extend_i32_u(aY)&aL ^ (base.I64_extend_i32_u(ad)&aL<<14 ^ base.I64_extend_i32_u(ae)&aL<<7 ^ cl<<21) ^ 270548992
	if 0 <= aY {
		y = cm
		E = l1 + 4
		goto g
	}
	aZ = int32(*(*int8)(unsafe.Add(a, uint32(k)+4)))
	cn = base.I64_extend_i32_u(aZ)&255 ^ cm<<7 ^ 16384
	if 0 <= aZ {
		y = cn
		E = l1 + 5
		goto g
	}
	a0 = int32(*(*int8)(unsafe.Add(a, uint32(k)+5)))
	co = base.I64_extend_i32_u(a0)&255 ^ cn<<7 ^ 16384
	if 0 <= a0 {
		y = co
		E = l1 + 6
		goto g
	}
	a1 = int32(*(*int8)(unsafe.Add(a, uint32(k)+6)))
	cp = base.I64_extend_i32_u(a1)&255 ^ co<<7 ^ 16384
	if 0 <= a1 {
		y = cp
		E = l1 + 7
		goto g
	}
	a2 = int32(*(*int8)(unsafe.Add(a, uint32(k)+7)))
	cq = base.I64_extend_i32_u(a2)&255 ^ cp<<7 ^ 16384
	if 0 <= a2 {
		y = cq
		E = l1 + 8
		goto g
	}
	eb = int64(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	y = eb | cq<<8 ^ 32768
	E = l1 + 9
g:
	if 4294967296 <= uint64(y) {
		goto K
	}
	a3 = base.I32_wrap_i64(y)
L:
	af = a3
	ag = E - k + 1
p:
	*(*int32)(unsafe.Add(a, uint32(b - -64))) = af
	a4 = ag&255 + 1
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	ah = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if uint32(ah) < 128 {
		bg = a4
		bh = ah
		bi = a5
		goto o
	}
	bj = a4
	an = a5
	bk = int32(uint32(ah-12) >> 1)
	goto n
H:
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	bg = 2
	bh = aV
	bi = c4
	goto o
I:
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	af = c5&127<<7 | aW
	ag = 2
	goto p
J:
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	af = ae&255 | (aW<<7&16256 | c6&127<<14)
	ag = 3
	goto p
K:
	a3 = -1
	goto L
x:
	bf = 1
	am = a6 & 255
	goto C
y:
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	ak = c7&127<<7 | a7
	al = 2
	goto m
z:
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	ak = aj&255 | (a7<<7&16256 | c8&127<<14)
	al = 3
	goto m
A:
	be = -1
	goto B
E:
	T = l2 + 23
	J = bl
	h = bm
	l = ao
	Q = bo
M:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	U = int32(*(*uint16)(unsafe.Add(a, uint32(h)+16)))
	if U&36 != 0 {
		goto N
	}
	if U&8 != 0 {
		goto O
	}
	if U&2 != 0 {
		goto P
	}
	o = l1 + J
	S = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if U&16 != 0 {
		goto Q
	}
	cb = 1
	switch S {
	case 0, 10:
		w = S
		goto k
	default:
		e = S
		f = cb
		goto a
	case 7:
		goto R
	}
q:
	d4 = 1
	*(*uint8)(unsafe.Add(a, uint32(l2)+26)) = uint8(d4)
	d5 = int32(*(*int8)(unsafe.Add(a, uint32(l2)+22)))
	x = d5
	goto c
S:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 8867315
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 93943
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 8557890
	m.StepsLeft = c - 1
	Fn16233(m, 11, 8777808, b+16)
	a = m.M
	c = m.StepsLeft
	d2 = m.ExcPending
	if d2 != 0 {
		goto f
	}
	d3 = 11
	*(*uint8)(unsafe.Add(a, uint32(T))) = uint8(d3)
	x = 0
	goto c
k:
	cg = Q + 1
	d0 = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+20)))
	if cg == d0 {
		goto q
	}
	if 128 <= uint32(w) {
		goto T
	}
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(w)+uint32(_consts[118]))))
	ch = d1
U:
	ci = ch + l
	if uint32(l0) < uint32(ci) {
		goto q
	}
	cj = J
	cX = base.I64_extend_i32_u(w)
V:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aJ = cj + 1
	cY = int64(uint64(cX) >> 7)
	if cY != 0 {
		cj = aJ
		cX = cY
		goto V
	}
	if uint32(aJ) < uint32(bn) {
		J = aJ
		h = h + 40
		l = ci
		Q = cg
		goto M
	}
	goto S
R:
	v = l1 + l
	eV = int64(*(*uint8)(unsafe.Add(a, uint32(v)+1)))
	eW = int64(*(*uint8)(unsafe.Add(a, uint32(v))))
	eX = int64(*(*uint8)(unsafe.Add(a, uint32(v)+2)))
	eY = int64(*(*uint8)(unsafe.Add(a, uint32(v)+3)))
	eZ = int64(*(*uint8)(unsafe.Add(a, uint32(v)+4)))
	e0 = int64(*(*uint8)(unsafe.Add(a, uint32(v)+5)))
	e1 = int64(*(*uint8)(unsafe.Add(a, uint32(v)+6)))
	e2 = int64(*(*uint8)(unsafe.Add(a, uint32(v)+7)))
	aS = eV<<48 | eW<<56 | eX<<40 | eY<<32 | eZ<<24 | e0<<16 | e1<<8 + e2
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aS
	cW = 9218868437227405312
	cd = base.B2i32(aS&4503599627370495 == 0) | base.B2i32(aS&cW != cW)
	if cd != 0 {
		goto W
	}
	ce = 1
X:
	*(*uint16)(unsafe.Add(a, uint32(b)+80)) = uint16(ce)
	cf = 7
	if cd != 0 {
		e = cf
		f = cb
		goto a
	}
	w = cf
	goto k
d:
	if u == 0 {
		w = t
		goto k
	}
	e = t
	f = u
	goto a
Y:
	if base.F64_lt(H, cZ) != 0 {
		goto Z
	}
	cc = 0
aa:
	t = K
	u = cc
	goto d
N:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l1+J))))
	if 10 <= uint32(p) {
		goto ab
	}
	V = -1
	switch p {
	case 0:
		e = p
		f = V
		goto a
	default:
	case 7:
		goto ac
	}
	j = l1 + l
	cz = *(*int64)(unsafe.Add(a, uint32(h)))
	switch p - 1 {
	case 0:
		goto ad
	case 1:
		goto ae
	case 2:
		goto af
	case 3:
		goto ag
	case 4:
		goto ah
	case 5:
		goto ai
	default:
	}
	B = base.I64_extend_i32_u(p - 8)
h:
	if B < cz {
		e = p
		f = V
		goto a
	}
	if B <= cz {
		w = p
		goto k
	}
	e = p
	f = 1
	goto a
ab:
	if p == 10 {
		goto aj
	}
	bp = 1
ak:
	P = bp
	aa = 0
	goto l
aj:
	bp = -1
	goto ak
ac:
	q = l1 + l
	ed = int64(*(*uint8)(unsafe.Add(a, uint32(q)+1)))
	ee = int64(*(*uint8)(unsafe.Add(a, uint32(q))))
	ef = int64(*(*uint8)(unsafe.Add(a, uint32(q)+2)))
	eg = int64(*(*uint8)(unsafe.Add(a, uint32(q)+3)))
	eh = int64(*(*uint8)(unsafe.Add(a, uint32(q)+4)))
	ei = int64(*(*uint8)(unsafe.Add(a, uint32(q)+5)))
	ej = int64(*(*uint8)(unsafe.Add(a, uint32(q)+6)))
	ek = int64(*(*uint8)(unsafe.Add(a, uint32(q)+7)))
	ab = ed<<48 | ee<<56 | ef<<40 | eg<<32 | eh<<24 | ei<<16 | ej<<8 + ek
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ab
	bq = 8
	if ab&4503599627370495 != 0 {
		goto al
	}
	br = bq
am:
	cx = 9218868437227405312
	if ab&cx != cx {
		goto an
	}
	bs = br
ao:
	*(*uint16)(unsafe.Add(a, uint32(b)+80)) = uint16(bs)
	K = 7
	H = base.F64_reinterpret_i64(ab)
	if base.F64_ne(H, H)|base.F64_lt(H, float64(-9.223372036854776e+18)) != 0 {
		e = K
		f = V
		goto a
	}
	if base.F64_ge(H, float64(9.223372036854776e+18)) != 0 {
		goto ap
	}
	aN = *(*int64)(unsafe.Add(a, uint32(h)))
	cy = base.I64_trunc_sat_f64_s(H)
	if aN < cy {
		goto aq
	}
	if cy < aN {
		e = K
		f = V
		goto a
	}
	cZ = base.F64_convert_i64_s(aN)
	if base.F64_gt(H, cZ) == 0 {
		goto Y
	}
	e = K
	f = 1
	goto a
al:
	br = 1
	goto am
an:
	bs = bq
	goto ao
ap:
	e = K
	f = 1
	goto a
aq:
	e = K
	f = 1
	goto a
ai:
	A = *(*int64)(unsafe.Add(a, uint32(j)))
	cA = 56
	cB = 65280
	cC = 40
	cD = 16711680
	cE = 24
	cF = 4278190080
	cG = 8
	B = A<<(uint(cA)%64) | A&cB<<(uint(cC)%64) | (A&cD<<(uint(cE)%64) | A&cF<<(uint(cG)%64)) | (int64(uint64(A)>>(uint(cG)%64))&cF | int64(uint64(A)>>(uint(cE)%64))&cD | (int64(uint64(A)>>(uint(cC)%64))&cB | int64(uint64(A)>>(uint(cA)%64))))
	goto h
ah:
	em = int64(*(*uint8)(unsafe.Add(a, uint32(j)+5)))
	en = int64(*(*uint8)(unsafe.Add(a, uint32(j)+3)))
	eo = int64(*(*uint8)(unsafe.Add(a, uint32(j)+2)))
	ep = int64(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	dh = int32(*(*int8)(unsafe.Add(a, uint32(j))))
	B = em | (en<<16 | eo<<24 | ep<<8) | base.I64_extend_i32_u(dg|dh<<8)<<32
	goto h
ag:
	bt = *(*int32)(unsafe.Add(a, uint32(j)))
	bu = 16711935
	B = base.I64_extend_i32_s(base.I32_rotr(bt&bu, int32(8)) | base.I32_rotr(bt, int32(24))&bu)
	goto h
af:
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(j)+2)))
	de = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	df = int32(*(*int8)(unsafe.Add(a, uint32(j))))
	B = base.I64_extend_i32_s(dd | (de<<8 | df<<16))
	goto h
ae:
	db = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	dc = int32(*(*int8)(unsafe.Add(a, uint32(j))))
	B = base.I64_extend_i32_s(db | dc<<8)
	goto h
ad:
	el = int64(*(*int8)(unsafe.Add(a, uint32(j))))
	B = el
	goto h
O:
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l1+J))))
	if 10 <= uint32(i) {
		goto ar
	}
	L = -1
	switch i {
	case 0:
		e = i
		f = L
		goto a
	default:
	case 7:
		goto as
	}
	d = l1 + l
	g = b - -64
	switch i {
	case 0, 11:
		goto at
	case 1:
		goto au
	case 2:
		goto av
	case 3:
		goto aw
	case 4:
		goto ax
	case 5:
		goto ay
	case 6:
		goto az
	case 7:
		goto aA
	case 8, 9:
		goto aB
	case 10:
		goto aC
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = d
	ap = 1
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = int32(uint32(i-12) >> (uint(ap) % 32))
	dy = int32(*(*uint16)(unsafe.Add(a, uint32(i&ap<<(uint(ap)%32))+uint32(_consts[119]))))
	*(*uint16)(unsafe.Add(a, uint32(g)+16)) = uint16(dy)
b:
	I = *(*float64)(unsafe.Add(a, uint32(h)))
	if base.F64_ne(I, I) != 0 {
		goto aD
	}
	if base.F64_lt(I, float64(-9.223372036854776e+18)) != 0 {
		goto aE
	}
	if base.F64_ge(I, float64(9.223372036854776e+18)) != 0 {
		e = i
		f = L
		goto a
	}
	aP = *(*int64)(unsafe.Add(a, uint32(b)+64))
	cJ = base.I64_trunc_sat_f64_s(I)
	if aP < cJ {
		e = i
		f = L
		goto a
	}
	if cJ < aP {
		goto aF
	}
	c2 = base.F64_convert_i64_s(aP)
	if base.F64_gt(I, c2) != 0 {
		e = i
		f = L
		goto a
	}
	t = i
	u = base.F64_lt(I, c2)
	goto d
ar:
	if i == 10 {
		goto aG
	}
	bv = 1
aH:
	P = bv
	aa = 0
	goto l
aG:
	bv = -1
	goto aH
as:
	r = l1 + l
	eq = int64(*(*uint8)(unsafe.Add(a, uint32(r)+1)))
	er = int64(*(*uint8)(unsafe.Add(a, uint32(r))))
	es = int64(*(*uint8)(unsafe.Add(a, uint32(r)+2)))
	et = int64(*(*uint8)(unsafe.Add(a, uint32(r)+3)))
	eu = int64(*(*uint8)(unsafe.Add(a, uint32(r)+4)))
	ev = int64(*(*uint8)(unsafe.Add(a, uint32(r)+5)))
	ew = int64(*(*uint8)(unsafe.Add(a, uint32(r)+6)))
	ex = int64(*(*uint8)(unsafe.Add(a, uint32(r)+7)))
	ac = eq<<48 | er<<56 | es<<40 | et<<32 | eu<<24 | ev<<16 | ew<<8 + ex
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ac
	cH = 9218868437227405312
	bw = base.B2i32(ac&4503599627370495 == 0) | base.B2i32(ac&cH != cH)
	if bw != 0 {
		goto aI
	}
	bx = 1
aJ:
	*(*uint16)(unsafe.Add(a, uint32(b)+80)) = uint16(bx)
	W = 7
	if bw == 0 {
		e = W
		f = L
		goto a
	}
	c0 = *(*float64)(unsafe.Add(a, uint32(h)))
	c1 = base.F64_reinterpret_i64(ac)
	if base.F64_gt(c0, c1) != 0 {
		e = W
		f = L
		goto a
	}
	if base.F64_lt(c0, c1) == 0 {
		w = W
		goto k
	}
	e = W
	f = 1
	goto a
aI:
	bx = 8
	goto aJ
aB:
	dx = 4
	*(*uint16)(unsafe.Add(a, uint32(g)+16)) = uint16(dx)
	*(*int64)(unsafe.Add(a, uint32(g))) = base.I64_extend_i32_u(i - 8)
	goto b
aA:
	eL = int64(*(*uint8)(unsafe.Add(a, uint32(d)+7)))
	eM = int64(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	eN = int64(*(*uint8)(unsafe.Add(a, uint32(d))))
	eO = int64(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	eP = int64(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	eQ = int64(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	eR = int64(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	eS = int64(*(*uint8)(unsafe.Add(a, uint32(d)+6)))
	aO = eL + (eM<<48 | eN<<56 | eO<<40 | eP<<32 | eQ<<24 | eR<<16 | eS<<8)
	*(*int64)(unsafe.Add(a, uint32(g))) = aO
	bB = 8
	if aO&4503599627370495 != 0 {
		goto aK
	}
	bC = bB
aL:
	cI = 9218868437227405312
	if aO&cI != cI {
		goto aM
	}
	bD = bC
aN:
	*(*uint16)(unsafe.Add(a, uint32(g)+16)) = uint16(bD)
	goto b
az:
	eD = int64(*(*uint8)(unsafe.Add(a, uint32(d)+7)))
	eE = int64(*(*uint8)(unsafe.Add(a, uint32(d)+6)))
	eF = int64(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	eG = int64(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	eH = int64(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	eI = int64(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	eJ = int64(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	eK = int64(*(*uint8)(unsafe.Add(a, uint32(d))))
	dw = 4
	*(*uint16)(unsafe.Add(a, uint32(g)+16)) = uint16(dw)
	*(*int64)(unsafe.Add(a, uint32(g))) = eD + (eJ<<48 | eK<<56 | eI<<40 | eH<<32 | eG<<24 | eF<<16 | eE<<8)
	goto b
ay:
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	du = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	ez = int64(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	eA = int64(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	eB = int64(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	eC = int64(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	dv = 4
	*(*uint16)(unsafe.Add(a, uint32(g)+16)) = uint16(dv)
	*(*int64)(unsafe.Add(a, uint32(g))) = ez | (eB<<16 | eC<<24 | eA<<8) | base.I64_extend_i32_u(dt|du<<8)<<32
	goto b
ax:
	bz = *(*int32)(unsafe.Add(a, uint32(d)))
	ds = 4
	*(*uint16)(unsafe.Add(a, uint32(g)+16)) = uint16(ds)
	bA = 16711935
	*(*int64)(unsafe.Add(a, uint32(g))) = base.I64_extend_i32_s(base.I32_rotr(bz, int32(24))&bA | base.I32_rotr(bz&bA, int32(8)))
	goto b
aw:
	do = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	dq = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	dr = 4
	*(*uint16)(unsafe.Add(a, uint32(g)+16)) = uint16(dr)
	*(*int64)(unsafe.Add(a, uint32(g))) = base.I64_extend_i32_s(do | (dp<<8 | dq<<16))
	goto b
av:
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	dm = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	dn = 4
	*(*uint16)(unsafe.Add(a, uint32(g)+16)) = uint16(dn)
	*(*int64)(unsafe.Add(a, uint32(g))) = base.I64_extend_i32_s(dl | dm<<8)
	goto b
au:
	ey = int64(*(*int8)(unsafe.Add(a, uint32(d))))
	dk = 4
	*(*uint16)(unsafe.Add(a, uint32(g)+16)) = uint16(dk)
	*(*int64)(unsafe.Add(a, uint32(g))) = ey
	goto b
at:
	dj = 1
	*(*uint16)(unsafe.Add(a, uint32(g)+16)) = uint16(dj)
	goto b
aC:
	by = 0
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = by
	di = 1025
	*(*uint16)(unsafe.Add(a, uint32(g)+16)) = uint16(di)
	*(*int32)(unsafe.Add(a, uint32(g))) = by
	goto b
aK:
	bC = 1
	goto aL
aM:
	bD = bB
	goto aN
aD:
	e = i
	f = 1
	goto a
aE:
	e = i
	f = 1
	goto a
aF:
	e = i
	f = 1
	goto a
P:
	n = l1 + J
	bE = int32(*(*int8)(unsafe.Add(a, uint32(n))))
	if 0 <= bE {
		goto aO
	}
	aq = int32(*(*int8)(unsafe.Add(a, uint32(n)+1)))
	bF = aq & 255
	if 0 <= aq {
		goto aP
	}
	ar = int32(*(*int8)(unsafe.Add(a, uint32(n)+2)))
	if 0 <= ar {
		goto aQ
	}
	bG = int32(*(*int8)(unsafe.Add(a, uint32(n))))
	cK = base.I64_extend_i32_u(bG) & 255
	if 0 <= bG {
		C = cK
		goto i
	}
	bH = int32(*(*int8)(unsafe.Add(a, uint32(n)+3)))
	aQ = 255
	cL = base.I64_extend_i32_u(bH)&aQ ^ (base.I64_extend_i32_u(aq)&aQ<<14 ^ base.I64_extend_i32_u(ar)&aQ<<7 ^ cK<<21) ^ 270548992
	if 0 <= bH {
		C = cL
		goto i
	}
	bI = int32(*(*int8)(unsafe.Add(a, uint32(n)+4)))
	cM = base.I64_extend_i32_u(bI)&255 ^ cL<<7 ^ 16384
	if 0 <= bI {
		C = cM
		goto i
	}
	bJ = int32(*(*int8)(unsafe.Add(a, uint32(n)+5)))
	cN = base.I64_extend_i32_u(bJ)&255 ^ cM<<7 ^ 16384
	if 0 <= bJ {
		C = cN
		goto i
	}
	bK = int32(*(*int8)(unsafe.Add(a, uint32(n)+6)))
	cO = base.I64_extend_i32_u(bK)&255 ^ cN<<7 ^ 16384
	if 0 <= bK {
		C = cO
		goto i
	}
	bL = int32(*(*int8)(unsafe.Add(a, uint32(n)+7)))
	cP = base.I64_extend_i32_u(bL)&255 ^ cO<<7 ^ 16384
	if 0 <= bL {
		C = cP
		goto i
	}
	eT = int64(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	C = eT | cP<<8 ^ 32768
i:
	if 4294967296 <= uint64(C) {
		goto aR
	}
	bM = base.I32_wrap_i64(C)
aS:
	as = bM
r:
	*(*int32)(unsafe.Add(a, uint32(b+60))) = as
	dB = *(*int32)(unsafe.Add(a, uint32(b)+60))
	s = dB
aT:
	if uint32(s) < 12 {
		goto aU
	}
	bN = 1
	bO = 7
	if s&bN == 0 {
		e = bO
		f = bN
		goto a
	}
	N = int32(uint32(s-12) >> 1)
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = N
	if uint32(N+l) <= uint32(l0) {
		goto aV
	}
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 8867315
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 93862
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 8557890
	m.StepsLeft = c - 1
	Fn16233(m, 11, 8777808, b+48)
	a = m.M
	c = m.StepsLeft
	dD = m.ExcPending
	if dD != 0 {
		goto f
	}
	dE = 11
	*(*uint8)(unsafe.Add(a, uint32(T))) = uint8(dE)
	x = 0
	goto c
aO:
	s = bE & 255
	goto aT
aP:
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	as = dz&127<<7 | bF
	goto r
aQ:
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	as = ar&255 | (bF<<7&16256 | dA&127<<14)
	goto r
aR:
	bM = -1
	goto aS
aU:
	e = s
	f = -1
	goto a
aX:
	R = *(*int32)(unsafe.Add(a, uint32(X+Q<<2)+20))
	if R != 0 {
		goto aY
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(h)+8))
	at = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if N < at {
		goto aZ
	}
	au = at
a0:
	av = 0
	if au == av {
		Y = av
		goto s
	}
	aw = l1 + l
	ax = dQ
	bR = au
a1:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	if bS == bT {
		goto a2
	}
	Y = bS - bT
s:
	if Y != 0 {
		e = bO
		f = Y
		goto a
	}
	t = s
	u = N - at
	goto d
aV:
	X = *(*int32)(unsafe.Add(a, uint32(l2)))
	dC = int32(*(*uint16)(unsafe.Add(a, uint32(X)+8)))
	if uint32(Q) < uint32(dC) {
		goto aX
	}
	goto aW
f:
	m.StepsLeft = c
	return 0
aY:
	dF = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+80)) = uint16(dF)
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(X)+4)))
	*(*uint8)(unsafe.Add(a, uint32(b)+82)) = uint8(bP)
	dG = *(*int32)(unsafe.Add(a, uint32(X)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dG
	bQ = l1 + l
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bQ
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(R)+4)))
	if dH == bP {
		goto a3
	}
	m.StepsLeft = c - 1
	dO = Fn16625(m, b - -64, h, R, T)
	a = m.M
	c = m.StepsLeft
	dP = m.ExcPending
	if dP != 0 {
		goto f
	}
	t = s
	u = dO
	goto d
a3:
	dI = *(*int32)(unsafe.Add(a, uint32(R)+8))
	dJ = *(*int32)(unsafe.Add(a, uint32(h)+12))
	dK = *(*int32)(unsafe.Add(a, uint32(h)+8))
	dL = *(*int32)(unsafe.Add(a, uint32(R)+12))
	m.StepsLeft = c - 1
	dM = m.T0[dL].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, dI, N, bQ, dJ, dK)
	a = m.M
	c = m.StepsLeft
	dN = m.ExcPending
	if dN != 0 {
		goto f
	}
	t = s
	u = dM
	goto d
aZ:
	au = N
	goto a0
a2:
	ay = 1
	bU = bR - ay
	if bU != 0 {
		aw = aw + ay
		ax = ax + ay
		bR = bU
		goto a1
	}
	Y = av
	goto s
Q:
	if base.I32_extend8_s(S) < 0 {
		goto a4
	}
	G = S
a5:
	if G&1|base.B2i32(uint32(G) < 12) != 0 {
		e = G
		f = -1
		goto a
	}
	b3 = G - 12
	O = int32(uint32(b3) >> 1)
	if uint32(l0) < uint32(O+l) {
		goto a6
	}
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(h)+17)))
	if dW&4 != 0 {
		goto a7
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if O < aD {
		goto a8
	}
	aE = aD
a9:
	aF = 0
	if aE == aF {
		Z = aF
		goto t
	}
	aG = l1 + l
	aH = dZ
	b7 = aE
ba:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(aG))))
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
	if b8 == b9 {
		goto bb
	}
	Z = b8 - b9
t:
	if Z != 0 {
		goto bc
	}
	t = G
	u = O - aD
	goto d
a4:
	az = int32(*(*int8)(unsafe.Add(a, uint32(o)+1)))
	bV = az & 255
	if 0 <= az {
		goto bd
	}
	aA = int32(*(*int8)(unsafe.Add(a, uint32(o)+2)))
	if 0 <= aA {
		goto be
	}
	bW = int32(*(*int8)(unsafe.Add(a, uint32(o))))
	cQ = base.I64_extend_i32_u(bW) & 255
	if 0 <= bW {
		D = cQ
		goto j
	}
	bX = int32(*(*int8)(unsafe.Add(a, uint32(o)+3)))
	aR = 255
	cR = base.I64_extend_i32_u(bX)&aR ^ (base.I64_extend_i32_u(az)&aR<<14 ^ base.I64_extend_i32_u(aA)&aR<<7 ^ cQ<<21) ^ 270548992
	if 0 <= bX {
		D = cR
		goto j
	}
	bY = int32(*(*int8)(unsafe.Add(a, uint32(o)+4)))
	cS = base.I64_extend_i32_u(bY)&255 ^ cR<<7 ^ 16384
	if 0 <= bY {
		D = cS
		goto j
	}
	bZ = int32(*(*int8)(unsafe.Add(a, uint32(o)+5)))
	cT = base.I64_extend_i32_u(bZ)&255 ^ cS<<7 ^ 16384
	if 0 <= bZ {
		D = cT
		goto j
	}
	b0 = int32(*(*int8)(unsafe.Add(a, uint32(o)+6)))
	cU = base.I64_extend_i32_u(b0)&255 ^ cT<<7 ^ 16384
	if 0 <= b0 {
		D = cU
		goto j
	}
	b1 = int32(*(*int8)(unsafe.Add(a, uint32(o)+7)))
	cV = base.I64_extend_i32_u(b1)&255 ^ cU<<7 ^ 16384
	if 0 <= b1 {
		D = cV
		goto j
	}
	eU = int64(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	D = eU | cV<<8 ^ 32768
j:
	if 4294967296 <= uint64(D) {
		goto bf
	}
	b2 = base.I32_wrap_i64(D)
bg:
	aB = b2
u:
	*(*int32)(unsafe.Add(a, uint32(b+60))) = aB
	dT = *(*int32)(unsafe.Add(a, uint32(b)+60))
	G = dT
	goto a5
bd:
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	aB = dR&127<<7 | bV
	goto u
be:
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	aB = aA&255 | (bV<<7&16256 | dS&127<<14)
	goto u
bf:
	b2 = -1
	goto bg
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 8867315
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 93892
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 8557890
	m.StepsLeft = c - 1
	Fn16233(m, 11, 8777808, b+32)
	a = m.M
	c = m.StepsLeft
	dU = m.ExcPending
	if dU != 0 {
		goto f
	}
	dV = 11
	*(*uint8)(unsafe.Add(a, uint32(T))) = uint8(dV)
	x = 0
	goto c
a7:
	if b3 == 0 {
		goto v
	}
	aC = l1 + l
	b4 = O
bh:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	if dX == 0 {
		goto bi
	}
	P = 1
	aa = 0
	goto l
v:
	dY = *(*int32)(unsafe.Add(a, uint32(h)))
	t = G
	u = O - dY
	goto d
bi:
	b5 = 1
	b6 = b4 - b5
	if b6 != 0 {
		aC = aC + b5
		b4 = b6
		goto bh
	}
	goto v
a8:
	aE = O
	goto a9
bb:
	aI = 1
	ca = b7 - aI
	if ca != 0 {
		aG = aG + aI
		aH = aH + aI
		b7 = ca
		goto ba
	}
	Z = aF
	goto t
bc:
	e = 7
	f = Z
	goto a
Z:
	cc = -1
	goto aa
W:
	ce = 8
	goto X
T:
	ch = int32(uint32(w-12) >> 1)
	goto U
F:
	if aa != 0 {
		goto bj
	}
	ea = int32(*(*uint16)(unsafe.Add(a, uint32(h)+16)))
	ck = ea & 1
bk:
	if ck == aK&1 {
		x = P
		goto c
	}
	goto G
bj:
	ck = 1
	goto bk
}
func Fn16712(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var ck, i, L, d, ah, ai, aW, cl, aj, N, aX, cm, ak, y, aY, aZ int32
	var cn, a0, a1, al, co, cp, cq, a2, a3, p, cr, cs, ct, cu, cv, cw int32
	var cx, am, an, z, cy, ao, cz, ap, aq, a4, a5, O, cA, P, k, e int32
	var q, n, f, a6, Q, a7, a8, ar, a9, cB, as, at, cC, ba, au, A int32
	var bb, bc, cD, bd, be, av, cE, cF, cG, bf, bg, r, cH, cI, cJ, cK int32
	var cL, cM, cN, aw, ax, B, cO, ay, cP, az, aA, bh, bi, R, cQ, bj int32
	var bk, C, bl, aB, cR, bm, cS, j, aC, D, cT, l, cU, w, cV, cW int32
	var cX, cY, cZ, bn, bo, bp, c0, S, aD, c1, bq, br, bs, bt, aE, bu int32
	var aF, E, F, T, bv, c2, bw, bx, by, U, V, c3, c4, c5, c6, c7 int32
	var c8, c9, da, W, db, dc, s, bz, aG, bA, dd, o, bB, G, aH, de int32
	var x, aI, bC, df, t, u, bD, X, h, Y, bE, Z, bF, dg, bG, bH int32
	var bI, aJ, dh, bJ, H, aa, bK, bL, bM, bN, bO, di, aK, bP, aL, dj int32
	var ab, dk, dl, bQ, bR, bS, dm, I, bT, ac, dn, bU, bV, bW, ad, bX int32
	var do, bY, g, ae, bZ, b0, aM, b1, dp, aN, aO, dq, b2, aP, J, b3 int32
	var b4, dr, b5, b6, aQ, ds, dt, du, b7, b8, v, dv, dw, dx, dy, dz int32
	var dA, dB, aR, aS, K, dC, aT, dD, aU, aV, b9, ca, af, dE, cb, cc int32
	var ag, cd, b int32
	var ce, cf, cg, ch, ci, cj int64
	_ = cS
	ck = m.G0
	i = ck - 16
	m.G0 = i
	if 1001 <= uint32(l3) {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = 0
	L = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(L) <= uint32(l1) {
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(d+l1))))
	ai = int32(uint32(ah) >> 4)
	if 192 <= uint32(ah) {
		goto D
	}
	aj = ai
	N = 1
E:
	aX = aj & 255
	ce = base.I64_extend_i32_u(N) + (base.I64_extend_i32_u(l1) + base.I64_extend_i32_u(aj)&255)
	if uint64(ce) <= uint64(base.I64_extend_i32_u(L)) {
		P = N
		k = aX
		goto p
	}
	cm = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if uint64(base.I64_extend_i32_u(L-cm)) < uint64(ce) {
		goto d
	}
	P = N
	k = aX
p:
	e = l1 + P
	if l2 != e+k {
		goto F
	}
	q = 0
	n = ah & 15
	switch n {
	case 0, 1, 2:
		goto G
	case 3:
		goto H
	case 4:
		goto I
	case 5, 6:
		goto J
	case 7:
		goto K
	case 8, 9:
		goto L
	case 10:
		b = q
		goto a
	case 11:
		goto M
	case 12:
		goto N
	default:
	}
	b = l1 + 1
a:
	m.G0 = i + 16
	m.StepsLeft = c
	return b
C:
	b = l1 + 1
	goto a
O:
	cA = *(*int32)(unsafe.Add(a, uint32(i)+12))
	P = O
	k = cA
	goto p
d:
	b = l1 + 1
	goto a
P:
	ak = i + 12
	y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	switch ai - 13 {
	case 0:
		goto Q
	case 1:
		goto R
	default:
	}
	a2 = l1 + 8
	if uint32(y) <= uint32(a2) {
		goto e
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = a3 + l1
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(p+1))))
	if cr != 0 {
		goto e
	}
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(p+2))))
	if cs != 0 {
		goto e
	}
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(p+3))))
	if ct != 0 {
		goto e
	}
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(p+4))))
	if cu != 0 {
		ap = 0
		aq = 0
		goto q
	}
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(p+6))))
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(p+5))))
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(p+7))))
	am = cv<<16 | cw<<24 | cx<<8
	an = a2 + a3
	z = 9
r:
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	ao = am | cy
	cf = base.I64_extend_i32_u(z) + (base.I64_extend_i32_u(ao) + base.I64_extend_i32_u(l1))
	if uint64(cf) <= uint64(base.I64_extend_i32_u(y)) {
		ap = z
		aq = ao
		goto q
	}
	cz = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if uint64(base.I64_extend_i32_u(y-cz)) < uint64(cf) {
		goto k
	}
	ap = z
	aq = ao
q:
	*(*int32)(unsafe.Add(a, uint32(ak))) = aq
	O = ap
s:
	if O != 0 {
		goto O
	}
	goto d
D:
	if ai != 12 {
		goto P
	}
	aW = l1 + 1
	if uint32(L) <= uint32(aW) {
		goto d
	}
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(aW+d))))
	aj = cl
	N = 2
	goto E
e:
	a5 = 0
	*(*int32)(unsafe.Add(a, uint32(ak))) = a5
	O = a5
	goto s
k:
	a4 = 0
	*(*int32)(unsafe.Add(a, uint32(ak))) = a4
	O = a4
	goto s
R:
	a0 = l1 + 4
	if uint32(y) <= uint32(a0) {
		goto k
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)))
	al = a1 + l1
	co = int32(*(*uint8)(unsafe.Add(a, uint32(al+2))))
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(al+1))))
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(al+3))))
	am = co<<16 | cp<<24 | cq<<8
	an = a0 + a1
	z = 5
	goto r
Q:
	aY = l1 + 2
	if uint32(y) <= uint32(aY) {
		goto k
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)))
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(l1+aZ+1))))
	am = cn << 8
	an = aY + aZ
	z = 3
	goto r
F:
	b = l1 + 1
	goto a
M:
	if uint32(l2) <= uint32(e) {
		b = q
		goto a
	}
	g = e
S:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(ae) <= uint32(g) {
		goto f
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(l0)))
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(bZ+g))))
	aM = int32(uint32(b0) >> 4)
	if 192 <= uint32(b0) {
		goto T
	}
	aN = aM
	aO = 1
U:
	ci = base.I64_extend_i32_u(aO) + (base.I64_extend_i32_u(g) + base.I64_extend_i32_u(aN)&255)
	if uint64(base.I64_extend_i32_u(ae)) < uint64(ci) {
		goto V
	}
W:
	b2 = aN & 255
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = b2
	cb = b2
	cc = aO
X:
	ag = cc + g + cb
	if uint32(l2) < uint32(ag) {
		goto Y
	}
	m.StepsLeft = c - 1
	cd = Fn16712(m, l0, g, ag, l3+1)
	a = m.M
	c = m.StepsLeft
	if cd != 0 {
		b = cd
		goto a
	}
	if uint32(ag) < uint32(l2) {
		g = ag
		goto S
	}
	b = 0
	goto a
K:
	if uint32(l2) <= uint32(e) {
		b = q
		goto a
	}
	ad = e
Z:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(ad+d))))
	if bX != 39 {
		goto aa
	}
ab:
	bY = ad + 1
	if l2 != bY {
		ad = bY
		goto Z
	}
	b = q
	goto a
G:
	bV = 1
	if P+k != bV {
		goto ac
	}
	bW = 0
ad:
	b = bW
	goto a
H:
	if k == 0 {
		goto ae
	}
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(e+d))))
	if bR == 45 {
		goto af
	}
	I = e
	bT = bR
ag:
	if base.B2i32(bT&255 == 48)&base.B2i32(uint32(I) < uint32(l2-1)) == 0 {
		goto ah
	}
	b = I + 1
	goto a
I:
	if uint32(k) <= 2 {
		goto ai
	}
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(e+d))))
	if bN == 45 {
		goto aj
	}
	aK = e
	bP = bN
ak:
	if bP&255 != 48 {
		goto al
	}
	aL = aK + 2
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(aK+d+1))))
	if dj|32 != 120 {
		b = aL
		goto a
	}
	if uint32(l2) <= uint32(aL) {
		goto am
	}
	ab = aL
an:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(ab+d))))
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(dk)+uint32(_consts[120]))))
	if dl&8 == 0 {
		goto ao
	}
	bQ = ab + 1
	if uint32(bQ) < uint32(l2) {
		ab = bQ
		goto an
	}
	b = 0
	goto a
J:
	if uint32(k) <= 1 {
		goto ap
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(e+d))))
	if aG == 45 {
		goto aq
	}
	o = e
	bB = aG
ar:
	G = 0
	switch bB&255 - 46 {
	case 0:
		goto as
	default:
		t = o
		u = G
	case 2:
		goto at
	}
c:
	if uint32(t) < uint32(l2) {
		goto au
	}
	bL = u
av:
	if bL&255 != 0 {
		goto aw
	}
	bM = l1 + 1
ax:
	b = bM
	goto a
L:
	if uint32(l2) <= uint32(e) {
		b = q
		goto a
	}
	cS = base.B2i32(n != 8)
	j = e
ay:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aC = j + d
	D = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	if D == 39 {
		goto az
	}
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(D)+uint32(_consts[121]))))
	if cT != 0 {
		goto aA
	}
	if D == 34 {
		goto aB
	}
	if uint32(D) <= 31 {
		goto aC
	}
	l = j + 1
	if base.B2i32(D != 92)|base.B2i32(uint32(l2) <= uint32(l)) != 0 {
		b = l
		goto a
	}
	cU = 8429189
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l+d))))
	cV = int32(*(*uint8)(unsafe.Add(a, _consts[122])))
	if cV == w&255 {
		goto aD
	}
	cW = 8429190
	cX = int32(*(*uint8)(unsafe.Add(a, _consts[123])))
	if cX == w&255 {
		E = cW
		F = 8
		goto g
	}
	cY = 8429191
	cZ = int32(*(*uint8)(unsafe.Add(a, _consts[124])))
	if cZ == w&255 {
		E = cY
		F = 7
		goto g
	}
	bn = 6
	bo = 8429192
	bp = w & 255
	c0 = int32(*(*uint8)(unsafe.Add(a, _consts[125])))
	if base.B2i32(bp == c0)|0 == 0 {
		goto aE
	}
	bu = bo
	aF = bn
aF:
	if aF == 0 {
		goto aG
	}
	E = bu
	F = aF
g:
	T = E
	bv = F
aH:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if w&255 == c2 {
		goto aI
	}
	bw = 1
	bx = bv - bw
	if bx != 0 {
		T = T + bw
		bv = bx
		goto aH
	}
aG:
	by = 0
aJ:
	if by != 0 {
		s = l
		goto b
	}
	if w == 117 {
		goto aK
	}
	if n != 9 {
		b = l
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	m.StepsLeft = c - 1
	db = Fn16722(m, aC, l2-j, i+8)
	a = m.M
	c = m.StepsLeft
	dc = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if dc == 629145 {
		b = l
		goto a
	}
	s = db + j - 1
b:
	bz = s + 1
	if uint32(bz) < uint32(l2) {
		j = bz
		goto ay
	}
	b = 0
	goto a
h:
	b = f + 1
	goto a
N:
	if uint32(l2) <= uint32(e) {
		goto t
	}
	f = e
	a6 = -1
aL:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(Q) <= uint32(f) {
		goto h
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)))
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(a7+f))))
	ar = int32(uint32(a8) >> 4)
	if 192 <= uint32(a8) {
		goto aM
	}
	as = ar
	at = 1
aN:
	cg = base.I64_extend_i32_u(at) + (base.I64_extend_i32_u(f) + base.I64_extend_i32_u(as)&255)
	if uint64(base.I64_extend_i32_u(Q)) < uint64(cg) {
		goto aO
	}
aP:
	ba = as & 255
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = ba
	bj = ba
	bk = at
aQ:
	C = bk + f + bj
	if uint32(l2) < uint32(C) {
		goto aR
	}
	bl = 1
	aB = a6 + bl
	if aB&bl != 0 {
		goto u
	}
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(f+d))))
	if 4294967291 < uint32(cR&15-11) {
		goto u
	}
	b = f + 1
	goto a
t:
	b = 0
	goto a
aS:
	if aB&1 != 0 {
		goto t
	}
	b = C + 1
	goto a
aT:
	au = i + 12
	A = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	switch ar - 13 {
	case 0:
		goto aU
	case 1:
		goto aV
	default:
	}
	bf = f + 8
	if uint32(A) <= uint32(bf) {
		goto i
	}
	bg = *(*int32)(unsafe.Add(a, uint32(l0)))
	r = bg + f
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(r+1))))
	if cH != 0 {
		goto i
	}
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(r+2))))
	if cI != 0 {
		goto i
	}
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(r+3))))
	if cJ != 0 {
		goto i
	}
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(r+4))))
	if cK != 0 {
		az = 0
		aA = 0
		goto v
	}
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(r+6))))
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(r+5))))
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(r+7))))
	aw = cL<<16 | cM<<24 | cN<<8
	ax = bf + bg
	B = 9
w:
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	ay = aw | cO
	ch = base.I64_extend_i32_u(B) + (base.I64_extend_i32_u(ay) + base.I64_extend_i32_u(f))
	if uint64(ch) <= uint64(base.I64_extend_i32_u(A)) {
		az = B
		aA = ay
		goto v
	}
	cP = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if uint64(base.I64_extend_i32_u(A-cP)) < uint64(ch) {
		goto l
	}
	az = B
	aA = ay
v:
	*(*int32)(unsafe.Add(a, uint32(au))) = aA
	R = az
x:
	if R == 0 {
		goto h
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bj = cQ
	bk = R
	goto aQ
aM:
	if ar != 12 {
		goto aT
	}
	a9 = f + 1
	if uint32(Q) <= uint32(a9) {
		goto h
	}
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(a9+a7))))
	as = cB
	at = 2
	goto aN
aO:
	cC = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if uint64(base.I64_extend_i32_u(Q-cC)) < uint64(cg) {
		goto h
	}
	goto aP
i:
	bi = 0
	*(*int32)(unsafe.Add(a, uint32(au))) = bi
	R = bi
	goto x
l:
	bh = 0
	*(*int32)(unsafe.Add(a, uint32(au))) = bh
	R = bh
	goto x
aV:
	bd = f + 4
	if uint32(A) <= uint32(bd) {
		goto l
	}
	be = *(*int32)(unsafe.Add(a, uint32(l0)))
	av = be + f
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(av+2))))
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(av+1))))
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(av+3))))
	aw = cE<<16 | cF<<24 | cG<<8
	ax = bd + be
	B = 5
	goto w
aU:
	bb = f + 2
	if uint32(A) <= uint32(bb) {
		goto l
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l0)))
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(f+bc+1))))
	aw = cD << 8
	ax = bb + bc
	B = 3
	goto w
aR:
	b = f + 1
	goto a
u:
	m.StepsLeft = c - 1
	bm = Fn16712(m, l0, f, C, l3+1)
	a = m.M
	c = m.StepsLeft
	if bm != 0 {
		b = bm
		goto a
	}
	if uint32(C) < uint32(l2) {
		f = C
		a6 = aB
		goto aL
	}
	goto aS
az:
	s = j
	goto b
aA:
	s = j
	goto b
aB:
	if n == 8 {
		b = j + 1
		goto a
	}
	s = j
	goto b
aC:
	if n == 8 {
		b = j + 1
		goto a
	}
	s = j
	goto b
aD:
	E = cU
	F = 9
	goto g
aE:
	S = bo
	aD = bn
aW:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(S)))
	bq = c1 ^ bp*16843009
	br = -2139062144
	if (16843008-bq|bq)&br != br {
		E = S
		F = aD
		goto g
	}
	bs = 4
	bt = S + bs
	aE = aD - bs
	if 3 < uint32(aE) {
		S = bt
		aD = aE
		goto aW
	}
	bu = bt
	aF = aE
	goto aF
aI:
	by = T
	goto aJ
aK:
	if uint32(l2) <= uint32(j+5) {
		b = l
		goto a
	}
	U = 0
	V = aC + 2
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(c3)+uint32(_consts[120]))))
	if c4&8 == U {
		W = U
		goto m
	}
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(V)+1)))
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(c5)+uint32(_consts[120]))))
	if c6&8 == 0 {
		W = U
		goto m
	}
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(V)+2)))
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(c7)+uint32(_consts[120]))))
	if c8&8 == 0 {
		W = U
		goto m
	}
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(V)+3)))
	da = int32(*(*uint8)(unsafe.Add(a, uint32(c9)+uint32(_consts[120]))))
	W = int32(uint32(da)>>3) & 1
m:
	if W != 0 {
		s = l
		goto b
	}
	b = l
	goto a
ap:
	b = l1 + 1
	goto a
aX:
	b = l1 + 1
	goto a
aq:
	if k == 2 {
		goto aX
	}
	bA = e + 1
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(d+bA))))
	o = bA
	bB = dd
	goto ar
at:
	if n == 5 {
		goto aY
	}
	bC = o + 1
	df = int32(*(*uint8)(unsafe.Add(a, uint32(d+bC))))
	if 245 < uint32((df-58)&255) {
		b = bC
		goto a
	}
	t = o
	u = G
	goto c
as:
	aH = o + 1
	if n == 5 {
		b = aH
		goto a
	}
	de = int32(*(*uint8)(unsafe.Add(a, uint32(aH+d))))
	if uint32((de-58)&255) < 246 {
		b = aH
		goto a
	}
	t = o + 2
	u = 1
	goto c
aY:
	x = o + 1
	if uint32(l2) < uint32(o+3) {
		b = x
		goto a
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(x+d))))
	if aI == 46 {
		goto aZ
	}
	if aI == 69 {
		goto a0
	}
	if aI == 101 {
		t = x
		u = G
		goto c
	}
	b = x
	goto a
aZ:
	t = x
	u = G
	goto c
a0:
	t = x
	u = G
	goto c
au:
	bD = 1
	X = l2 - bD
	h = t
	Y = u
a1:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bE = h + d
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(bE))))
	if 245 < uint32((Z-58)&255) {
		bJ = Y
		goto y
	}
	if base.B2i32(Z == 101)|base.B2i32(Z == 69) == 0 {
		goto a2
	}
	if base.B2i32(aG != 45)|base.B2i32(h != e+bD) != 0 {
		goto a3
	}
	bH = 1
a4:
	if bH != 0 {
		goto a5
	}
	if h == X {
		goto a6
	}
	bI = 2
	aJ = h + 1
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(d+aJ))))
	switch dh - 43 {
	case 0, 2:
		goto a7
	default:
		H = bI
		aa = h
	}
n:
	bK = aa + 1
	if uint32(bK) < uint32(l2) {
		h = bK
		Y = H
		goto a1
	}
	bL = H
	goto av
y:
	H = bJ
	aa = h
	goto n
a8:
	b = h + 1
	goto a
a2:
	if Z != 46 {
		goto a8
	}
	if Y&255 != 0 {
		goto a9
	}
	bF = 1
	if n != 5 {
		bJ = bF
		goto y
	}
	if h == X {
		goto ba
	}
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(bE+1))))
	if 245 < uint32((dg-58)&255) {
		H = bF
		aa = h
		goto n
	}
	bG = h
bb:
	b = bG + 1
	goto a
a9:
	b = h + 1
	goto a
ba:
	bG = X
	goto bb
a3:
	bH = base.B2i32(Y&255 == 2) | base.B2i32(h == e)
	goto a4
a5:
	b = h + 1
	goto a
a6:
	b = l2
	goto a
a7:
	if aJ != X {
		H = bI
		aa = aJ
		goto n
	}
	b = h + 2
	goto a
aw:
	bM = 0
	goto ax
ai:
	b = l1 + 1
	goto a
aj:
	if k != 3 {
		bO = e + 1
		di = int32(*(*uint8)(unsafe.Add(a, uint32(d+bO))))
		aK = bO
		bP = di
		goto ak
	}
	b = l1 + 1
	goto a
al:
	b = l1 + 1
	goto a
am:
	b = 0
	goto a
ao:
	b = ab + 1
	goto a
ae:
	b = l1 + 1
	goto a
bc:
	b = l1 + 1
	goto a
bd:
	ac = I
be:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(ac+d))))
	if uint32((dn-58)&255) < 246 {
		goto bf
	}
	bU = ac + 1
	if uint32(bU) < uint32(l2) {
		ac = bU
		goto be
	}
	b = q
	goto a
af:
	if k == 1 {
		goto bc
	}
	bS = e + 1
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(d+bS))))
	I = bS
	bT = dm
	goto ag
ah:
	if uint32(I) < uint32(l2) {
		goto bd
	}
	b = q
	goto a
bf:
	b = ac + 1
	goto a
ac:
	bW = l1 + bV
	goto ad
bg:
	b = ad + 1
	goto a
aa:
	do = int32(*(*uint8)(unsafe.Add(a, uint32(bX)+uint32(_consts[121]))))
	if do == 0 {
		goto bg
	}
	goto ab
f:
	b = g + 1
	goto a
bh:
	aP = i + 12
	J = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	switch aM - 13 {
	case 0:
		goto bi
	case 1:
		goto bj
	default:
	}
	b7 = g + 8
	if uint32(J) <= uint32(b7) {
		goto j
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(l0)))
	v = b8 + g
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(v+1))))
	if dv != 0 {
		goto j
	}
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(v+2))))
	if dw != 0 {
		goto j
	}
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(v+3))))
	if dx != 0 {
		goto j
	}
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(v+4))))
	if dy != 0 {
		aU = 0
		aV = 0
		goto z
	}
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(v+6))))
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(v+5))))
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(v+7))))
	aR = dz<<16 | dA<<24 | dB<<8
	aS = b7 + b8
	K = 9
A:
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(aS))))
	aT = aR | dC
	cj = base.I64_extend_i32_u(K) + (base.I64_extend_i32_u(aT) + base.I64_extend_i32_u(g))
	if uint64(cj) <= uint64(base.I64_extend_i32_u(J)) {
		aU = K
		aV = aT
		goto z
	}
	dD = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if uint64(base.I64_extend_i32_u(J-dD)) < uint64(cj) {
		goto o
	}
	aU = K
	aV = aT
z:
	*(*int32)(unsafe.Add(a, uint32(aP))) = aV
	af = aU
B:
	if af == 0 {
		goto f
	}
	dE = *(*int32)(unsafe.Add(a, uint32(i)+12))
	cb = dE
	cc = af
	goto X
T:
	if aM != 12 {
		goto bh
	}
	b1 = g + 1
	if uint32(ae) <= uint32(b1) {
		goto f
	}
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(b1+bZ))))
	aN = dp
	aO = 2
	goto U
V:
	dq = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if uint64(base.I64_extend_i32_u(ae-dq)) < uint64(ci) {
		goto f
	}
	goto W
j:
	ca = 0
	*(*int32)(unsafe.Add(a, uint32(aP))) = ca
	af = ca
	goto B
o:
	b9 = 0
	*(*int32)(unsafe.Add(a, uint32(aP))) = b9
	af = b9
	goto B
bj:
	b5 = g + 4
	if uint32(J) <= uint32(b5) {
		goto o
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(l0)))
	aQ = b6 + g
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(aQ+2))))
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(aQ+1))))
	du = int32(*(*uint8)(unsafe.Add(a, uint32(aQ+3))))
	aR = ds<<16 | dt<<24 | du<<8
	aS = b5 + b6
	K = 5
	goto A
bi:
	b3 = g + 2
	if uint32(J) <= uint32(b3) {
		goto o
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(l0)))
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(g+b4+1))))
	aR = dr << 8
	aS = b3 + b4
	K = 3
	goto A
Y:
	b = g + 1
	goto a
}
func Fn16746(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Z, ea, k, g, f, eb, ec, ed, ee, ef, aa, aE, eg, eh, aF, bU int32
	var ei, ej, bV, bW, o, bX, A, bY, p, aG, aH, aI, aJ, aK, aL, B int32
	var C, ek, q, r, el, em, aM, bZ, aN, aO, b0, aP, aQ, d, c, I int32
	var en, b1, aR, eo, b2, ep, eq, b3, aS, er, es, et, b4, ab, b5, eu int32
	var b6, ev, ew, ex, ey, ez, b7, eA, b8, eB, b9, ca, eC, eD, eE, aT int32
	var aU, eF, aV, cb, aW, eG, cc, cd, aX, eH, aY, ac, ce, eI, eJ, cf int32
	var eK, eL, aZ, cg, eM, eN, eO, ch, ci, cj, ad, a0, eP, eQ, eR, a1 int32
	var a2, eS, eT, ck, cl, eU, eV, cm, a3, cn, eW, a4, a5, co, eX, eY int32
	var a6, eZ, e0, ae, J, K, cp, cq, e1, cr, a7, L, cs, a8, a9, ba int32
	var bb, ct, bc, cu, N, cv, cw, cx, e2, bd, be, O, e3, bf, e4, e5 int32
	var s, e6, bg, cy, bh, bi, bj, cz, af, t, P, e7, e8, cA, bk, e9 int32
	var fa, cB, cC, bl, Q, u, fb, cD, ag, bm, cE, cF, cG, fc, cH, ah int32
	var cI, fd, fe, cJ, cK, cL, cM, ff, cN, cO, cP, cQ, cR, v, cS, cT int32
	var cU, ai, fg, fh, fi, fj, e, fk, fl, fm, cV, bn, fn, aj, ak, al int32
	var cW, cX, fo, cY, cZ, c0, fp, am, an, c1, bo, c2, c3, fq, c4, c5 int32
	var ao, fr, c6, c7, c8, c9, fs, ft, bp, bq, br, da, fu, fv, db, dc int32
	var dd, de, ap, df, fw, fx, bs, bt, bu, dg, fy, fz, dh, di, bv, fA int32
	var fB, fC, fD, fE, fF, fG, fH, fI, fJ, fK, fL, fM, fN, fO, fP, fQ int32
	var fR, w, fS, fT, fU, fV, fW, fX, fY, bw, fZ, aq, bx, h, dj, f0 int32
	var f1, f2, f3, f4, f5, f6, f7, f8, f9, ga, gb, gc, gd, ge, gf, gg int32
	var dk, by, dl, gh, dm, dn, do, gi, bz, D, gj, dp, bA, gk, ar, as int32
	var at, dq, dr, gl, ds, dt, du, gm, bB, gn, R, dv, dw, l, au, S int32
	var dx, gp, j, gq, dy, dz, gr, dA, gs, T, U, V, av, W, bC, dB int32
	var dC, bD, gt, dD, gu, dE, dF, dG, dH, X, gv, gw, gx, bE, gy, dI int32
	var gz, gA, gB int32
	var aw, Y, dJ, dK, bF, dL, ax, dM, dN, bG, ay, dO, bH, bI, bJ, dP int64
	var dQ, dR, x, E, bK, dS, dT, dU, bL, bM, az, bN, dV, dW, n, gC int64
	var gD, gE, gF, dX, dY, dZ, aA, d0, bO, d1, d2, y, d3, d4, aB, bP int64
	var bQ, d5, bR, F, bS, z, d6, d7, G, aC, bT, H, i, d8, d9, aD int64
	var gG int64
	_, _, _, _, _, _ = e6, fM, fO, gb, gd, gt
	Z = 0
	ea = m.G0
	k = ea - 32
	m.G0 = k
	g = *(*int32)(unsafe.Add(a, uint32(l0)+268))
	if g == Z {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	eb = *(*int32)(unsafe.Add(a, uint32(f)+136))
	ec = int32(*(*int16)(unsafe.Add(a, uint32(g)+34)))
	if eb <= ec {
		goto S
	}
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+242)))
	if 1 < uint32(ef) {
		goto l
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(aa) < 2 {
		goto l
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l1)))
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(aE))))
	eh = int32(*(*int8)(unsafe.Add(a, uint32(eg)+uint32(_consts[120]))))
	if 0 <= eh {
		goto l
	}
	if 2 <= uint32(aa-1) {
		goto T
	}
U:
	*(*int32)(unsafe.Add(a, uint32(l1))) = aE + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = aa - 2
l:
	o = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if uint32(o) < 16 {
		goto V
	}
	bX = *(*int32)(unsafe.Add(a, uint32(l2)))
	A = bX + o
	bY = A - 6
	if bY == 0 {
		t = o
		goto p
	}
	p = 0
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(bY))))
	if aG == p {
		goto W
	}
	if aG&223 != 65 {
		goto X
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(A-5))))
	if aH == 0 {
		goto Y
	}
	if aH&223 != 76 {
		goto Z
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(A-4))))
	if aI == 0 {
		goto aa
	}
	if aI&223 != 87 {
		goto ab
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(A-3))))
	if aJ == 0 {
		goto ac
	}
	if aJ&223 != 65 {
		goto ad
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(A-2))))
	if aK == 0 {
		goto ae
	}
	if aK&223 != 89 {
		goto af
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(A-1))))
	if aL == 0 {
		goto ag
	}
	if aL&223 == 83 {
		goto ah
	}
	B = 8459975
	C = aL + 12229504
i:
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	q = B
	r = ek
f:
	el = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	em = int32(*(*uint8)(unsafe.Add(a, uint32(el)+uint32(_consts[126]))))
	if r != em {
		t = o
		goto p
	}
ah:
	aM = 0
	bZ = Z
	aN = aM
	aO = aM
	b0 = aM
	aP = Z
	aQ = Z
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = aN + bX
	c = k + 28
	aw = 0
	Y = 1
	I = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	en = int32(*(*uint8)(unsafe.Add(a, uint32(I)+uint32(_consts[127]))))
	switch en {
	case 0:
		goto aj
	case 1:
		goto ak
	case 2, 27:
		y = Y
		goto g
	case 3:
		goto x
	case 4, 5:
		goto al
	case 6:
		goto am
	case 7:
		goto an
	case 8:
		goto ao
	case 9:
		goto ap
	case 10:
		goto aq
	case 11:
		goto ar
	case 12:
		goto as
	case 13:
		goto at
	case 14:
		goto au
	case 15:
		goto av
	case 16:
		goto aw
	case 17:
		goto ax
	case 18:
		goto ay
	case 19:
		goto az
	case 20:
		goto aA
	case 21:
		goto aB
	case 22:
		goto aC
	case 23:
		goto aD
	case 24:
		goto aE
	case 25:
		goto aF
	case 26:
		goto aG
	default:
	case 29:
		goto aH
	case 30:
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 186
a:
	G = 1
j:
	i = G
d:
	s = *(*int32)(unsafe.Add(a, uint32(k)+28))
	e6 = base.B2i32(s&-2 == 184)
	if s&-2 == 184 {
		goto aJ
	}
	bg = aQ
aK:
	if s&-2 == 184 {
		goto aL
	}
	cy = aP
aM:
	if s&-2 == 184 {
		goto aN
	}
	bh = aO
aO:
	if s&-2 == 184 {
		goto aP
	}
	bi = s
aQ:
	bj = aN + base.I32_wrap_i64(i)
	if s&-2 == 184 {
		goto aR
	}
	cz = bj
aS:
	if uint32(bj) < uint32(o) {
		bZ = bh
		aN = bj
		aO = bi
		b0 = bg
		aP = cz
		aQ = cy
		goto ai
	}
	if base.B2i32(bi != 97)|base.B2i32(bh != 96) != 0 {
		t = o
		goto p
	}
	af = bg
aT:
	if uint32(af) < 3 {
		goto aU
	}
	t = af
p:
	P = *(*int32)(unsafe.Add(a, uint32(l2)))
	e7 = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	e8 = int32(*(*int8)(unsafe.Add(a, uint32(e7)+uint32(_consts[120]))))
	if 0 <= e8 {
		goto aV
	}
	cA = 2
	bk = cA
aW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e9 = int32(*(*uint8)(unsafe.Add(a, uint32(bk+P-1))))
	fa = int32(*(*int8)(unsafe.Add(a, uint32(e9)+uint32(_consts[120]))))
	if 0 <= fa {
		goto aX
	}
	bl = P
	Q = t
y:
	u = 0
aY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fb = int32(*(*uint8)(unsafe.Add(a, uint32(u)+uint32(_consts[128]))))
	if Q != fb {
		goto q
	}
	cD = *(*int32)(unsafe.Add(a, uint32(u<<2)+uint32(_consts[129])))
	if cD == 0 {
		goto q
	}
	ag = cD
	bm = bl
	cE = Q + 1
aZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(bm))))
	if cF != 0 {
		goto a0
	}
	fd = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	fe = int32(*(*uint8)(unsafe.Add(a, uint32(fd)+uint32(_consts[126]))))
	cJ = 0
	cK = fe
a1:
	if cJ != cK&255 {
		goto q
	}
a2:
	cL = 1
	if u&3 == cL {
		goto a3
	}
	cM = cL
a4:
	ff = int32(*(*uint8)(unsafe.Add(a, uint32(u)+uint32(_consts[130]))))
	v = 0
	cS = cM
	cT = ff
	cU = u<<4 + 16
a5:
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d8 = base.I64_extend_i32_u(base.B2i32(v != 0)) + (base.I64_extend_i32_u(ai) + base.I64_extend_i32_u(v)) + 1
	if f != 0 {
		goto a6
	}
	m.StepsLeft = b - 1
	fi = Fn16244(m, d8)
	a = m.M
	b = m.StepsLeft
	fj = m.ExcPending
	if fj != 0 {
		goto c
	}
	e = fi
a7:
	if e == 0 {
		goto b
	}
	fk = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+242)))
	if 2 <= uint32(fk) {
		goto a8
	}
a9:
	if ai != 0 {
		goto ba
	}
bb:
	cV = 0
	*(*uint8)(unsafe.Add(a, uint32(e+ai))) = uint8(cV)
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	fn = int32(*(*int8)(unsafe.Add(a, uint32(bn)+uint32(_consts[120]))))
	if fn < cV {
		goto bc
	}
bd:
	am = int32(*(*uint16)(unsafe.Add(a, uint32(g)+34)))
	if am == 0 {
		goto z
	}
	an = 0
	if e == an {
		ao = an
		goto A
	}
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if c1 == 0 {
		ao = an
		goto A
	}
	bo = e + 1
	c2 = c1
	c3 = an
be:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fq = int32(*(*uint8)(unsafe.Add(a, uint32(c2&255)+uint32(_consts[126]))))
	c4 = fq + c3
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(bo))))
	if c5 != 0 {
		bo = bo + 1
		c2 = c5
		c3 = c4
		goto be
	}
	ao = c4
A:
	fr = int32(*(*uint16)(unsafe.Add(a, uint32(g)+34)))
	c6 = ao & 255
	c7 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(g+ao&15)+64)))
	c9 = c7 + c8*12
	fs = int32(*(*uint8)(unsafe.Add(a, uint32(c9)+7)))
	if c6 != fs {
		goto B
	}
	ft = *(*int32)(unsafe.Add(a, uint32(c9)))
	bp = e
	bq = ft
bf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	br = int32(*(*uint8)(unsafe.Add(a, uint32(bq))))
	da = int32(*(*uint8)(unsafe.Add(a, uint32(bp))))
	if br == da {
		goto bg
	}
	fu = int32(*(*uint8)(unsafe.Add(a, uint32(br)+uint32(_consts[126]))))
	fv = int32(*(*uint8)(unsafe.Add(a, uint32(da)+uint32(_consts[126]))))
	if fu != fv {
		goto B
	}
bh:
	db = 1
	bp = bp + db
	bq = bq + db
	goto bf
b:
	m.G0 = k + 32
	m.StepsLeft = b
	return
S:
	ed = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = ed
	m.StepsLeft = b - 1
	Fn16295(m, l0, 8508904, k+16)
	a = m.M
	b = m.StepsLeft
	ee = m.ExcPending
	if ee == 0 {
		goto b
	}
c:
	m.StepsLeft = b
	return
T:
	aF = aE + 1
	bU = aa - 2
bi:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	ej = int32(*(*int8)(unsafe.Add(a, uint32(ei)+uint32(_consts[120]))))
	if ej < 0 {
		goto l
	}
	bV = 1
	bW = bU - bV
	if bW != 0 {
		aF = aF + bV
		bU = bW
		goto bi
	}
	goto U
C:
	v = cP
	cS = cQ
	cT = cR
	cU = 0
	goto a5
aU:
	cP = af
	cQ = 1
	cR = 65
	goto C
V:
	af = o
	goto aT
W:
	q = 8459970
	r = p
	goto f
X:
	B = 8459970
	C = aG + 12229504
	goto i
Y:
	q = 8459971
	r = p
	goto f
Z:
	B = 8459971
	C = aH + 12229504
	goto i
aa:
	q = 8459972
	r = p
	goto f
ab:
	B = 8459972
	C = aI + 12229504
	goto i
ac:
	q = 8459973
	r = p
	goto f
ad:
	B = 8459973
	C = aJ + 12229504
	goto i
ae:
	q = 8459974
	r = p
	goto f
af:
	B = 8459974
	C = aK + 12229504
	goto i
ag:
	q = 8459975
	r = p
	goto f
e:
	i = 2
	goto d
h:
	i = H
	goto d
r:
	*(*int32)(unsafe.Add(a, uint32(c))) = 60
	H = bT
	goto h
m:
	*(*int32)(unsafe.Add(a, uint32(c))) = 186
	H = aC
	goto h
k:
	e3 = int32(*(*uint8)(unsafe.Add(a, uint32(O)+uint32(_consts[120]))))
	if e3&70 == 0 {
		G = z
		goto j
	}
	bf = base.I32_wrap_i64(z) + d + 1
	d6 = z
bj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 186
	d7 = d6 + 1
	e4 = int32(*(*uint8)(unsafe.Add(a, uint32(bf))))
	e5 = int32(*(*uint8)(unsafe.Add(a, uint32(e4)+uint32(_consts[120]))))
	if e5&70 != 0 {
		bf = bf + 1
		d6 = d7
		goto bj
	}
	G = d7
	goto j
s:
	ae = 0
	J = ca
	K = b9
	aB = aw
bk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32((J-58)&255) <= 245 {
		goto bl
	}
	cq = K
bm:
	e1 = int32(*(*uint8)(unsafe.Add(a, uint32(ae+(d+1)))))
	ae = ae + 1
	J = e1
	K = cq
	aB = aB + 1
	goto bk
g:
	a6 = d + base.I32_wrap_i64(y)
	d3 = y - 1
bn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d4 = d3 + 1
	eZ = int32(*(*uint8)(unsafe.Add(a, uint32(a6))))
	e0 = int32(*(*uint8)(unsafe.Add(a, uint32(eZ)+uint32(_consts[120]))))
	if e0&70 != 0 {
		a6 = a6 + 1
		d3 = d4
		goto bn
	}
	bT = d4
	goto r
D:
	*(*int32)(unsafe.Add(a, uint32(c))) = 110
	goto a
aH:
	*(*int32)(unsafe.Add(a, uint32(c))) = 186
	i = 0
	goto d
aI:
	eX = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if eX != 187 {
		y = Y
		goto g
	}
	eY = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if eY != 191 {
		y = Y
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 184
	i = 3
	goto d
aj:
	eV = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if eV != 39 {
		y = Y
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 155
	cm = d + 1
	dZ = 1
bo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aA = dZ + 1
	a3 = cm + 1
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(a3))))
	eW = int32(*(*uint8)(unsafe.Add(a, uint32(cn)+uint32(_consts[120]))))
	if eW&8 != 0 {
		cm = a3
		dZ = aA
		goto bo
	}
	if cn == 39 {
		goto bp
	}
bq:
	*(*int32)(unsafe.Add(a, uint32(c))) = 186
	a4 = a3
	bO = aA
br:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(a4))))
	co = 0
	if base.B2i32(a5 == co)|base.B2i32(a5 == 39) == co {
		goto bs
	}
	d1 = bO
	d2 = base.I64_extend_i32_u(base.B2i32(a5 != 0))
bt:
	i = d2 + d1
	goto d
ak:
	eK = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	eL = int32(*(*uint8)(unsafe.Add(a, uint32(eK)+uint32(_consts[127]))))
	if 2 < uint32(eL) {
		y = Y
		goto g
	}
	aZ = d + 2
	dW = 1
bu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = dW + 1
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(aZ))))
	eM = int32(*(*uint8)(unsafe.Add(a, uint32(cg)+uint32(_consts[127]))))
	if uint32(eM) < 3 {
		aZ = aZ + 1
		dW = n
		goto bu
	}
	eN = int32(*(*uint8)(unsafe.Add(a, uint32(cg)+uint32(_consts[120]))))
	if eN&70 != 0 {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 60
	eO = int32(*(*uint8)(unsafe.Add(a, uint32(d+base.I32_wrap_i64(n)-1))))
	gC = int64(*(*uint8)(unsafe.Add(a, uint32(eO)+uint32(_consts[126]))))
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	gD = int64(*(*uint8)(unsafe.Add(a, uint32(ch)+uint32(_consts[126]))))
	gE = base.I64_rem_s(gC*3^gD<<2^n, int64(127))
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(gE))+uint32(_consts[131]))))
	if ci != 0 {
		goto bw
	}
E:
	i = n
	goto d
al:
	*(*int32)(unsafe.Add(a, uint32(c))) = 157
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if cc == 0 {
		goto bx
	}
	cd = cc
	x = 1
	E = aw
by:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aX = cd & 255
	eH = int32(*(*uint8)(unsafe.Add(a, uint32(aX)+uint32(_consts[120]))))
	if eH&70 != 0 {
		goto bz
	}
	if base.B2i32(aX != 40)|base.B2i32(E <= 0) == 0 {
		goto bA
	}
	if aX != 58 {
		az = x
		bN = E
		goto F
	}
	dT = x + 1
	eJ = int32(*(*uint8)(unsafe.Add(a, uint32(d+base.I32_wrap_i64(dT)))))
	if eJ != 58 {
		az = x
		bN = E
		goto F
	}
	dU = dT
	bL = E
bB:
	bM = dU + 1
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(d+base.I32_wrap_i64(bM)))))
	if cf != 0 {
		cd = cf
		x = bM
		E = bL
		goto by
	}
	az = bM
	bN = bL
F:
	if bN != 0 {
		G = az
		goto j
	}
	dV = az
bC:
	aC = dV
	goto m
am:
	*(*int32)(unsafe.Add(a, uint32(c))) = 157
	aW = d + 1
	dQ = aw
bD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dR = dQ + 1
	eG = int32(*(*uint8)(unsafe.Add(a, uint32(aW))))
	if 246 <= uint32((eG-58)&255) {
		aW = aW + 1
		dQ = dR
		goto bD
	}
	G = dR
	goto j
bE:
	aV = d + 1
	bJ = 1
bF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(aV))))
	if cb == 0 {
		aC = bJ
		goto m
	}
	dP = bJ + 1
	if cb != 93 {
		aV = aV + 1
		bJ = dP
		goto bF
	}
	bT = dP
	goto r
x:
	b9 = 156
	*(*int32)(unsafe.Add(a, uint32(c))) = b9
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if ca != 48 {
		goto s
	}
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if eC|32 != 120 {
		goto s
	}
	eD = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	eE = int32(*(*uint8)(unsafe.Add(a, uint32(eD)+uint32(_consts[120]))))
	if eE&8 == 0 {
		goto s
	}
	aT = d + 3
	bI = 3
bG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(aT))))
	eF = int32(*(*uint8)(unsafe.Add(a, uint32(aU)+uint32(_consts[120]))))
	if eF&8 == 0 {
		goto bH
	}
bI:
	aT = aT + 1
	bI = bI + 1
	goto bG
aG:
	eB = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if 245 < uint32((eB-58)&255) {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 142
	goto a
bJ:
	b7 = b1
	bG = 1
bK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if b7 == I {
		goto bL
	}
	dO = bG
bM:
	bH = dO + 1
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(d+base.I32_wrap_i64(bH)))))
	if b8 != 0 {
		b7 = b8
		bG = bH
		goto bK
	}
	aC = bH
	goto m
aF:
	*(*int32)(unsafe.Add(a, uint32(c))) = 115
	goto a
aE:
	*(*int32)(unsafe.Add(a, uint32(c))) = 103
	goto a
aD:
	*(*int32)(unsafe.Add(a, uint32(c))) = 25
	goto a
aq:
	ez = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if ez != 124 {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 112
	goto e
av:
	ey = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if ey != 61 {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 53
	goto e
at:
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	switch ex - 61 {
	case 0:
		goto bP
	case 1:
		goto bQ
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 55
	goto a
as:
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	switch ew - 60 {
	case 0:
		goto bR
	case 1:
		goto bS
	case 2:
		goto bT
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 57
	goto a
au:
	*(*int32)(unsafe.Add(a, uint32(c))) = 54
	ev = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if ev == 61 {
		goto bU
	}
	dN = 1
bV:
	i = dN
	goto d
aC:
	*(*int32)(unsafe.Add(a, uint32(c))) = 111
	goto a
aw:
	et = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if et != 42 {
		goto D
	}
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if b4 == 0 {
		goto D
	}
	ab = d + 3
	b5 = b4
	ax = 3
bW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if b5 == 42 {
		goto bX
	}
bY:
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if b6 == 0 {
		dM = ax
		goto G
	}
	ab = ab + 1
	b5 = b6
	ax = ax + 1
	goto bW
aB:
	*(*int32)(unsafe.Add(a, uint32(c))) = 109
	goto a
aA:
	*(*int32)(unsafe.Add(a, uint32(c))) = 107
	goto a
az:
	*(*int32)(unsafe.Add(a, uint32(c))) = 1
	goto a
ay:
	*(*int32)(unsafe.Add(a, uint32(c))) = 23
	goto a
ax:
	*(*int32)(unsafe.Add(a, uint32(c))) = 22
	goto a
ar:
	eq = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	b3 = eq - 45
	if b3 != 0 {
		goto bZ
	}
	aS = d + 2
	bF = 2
b0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	er = int32(*(*uint8)(unsafe.Add(a, uint32(aS))))
	switch er {
	case 0, 10:
		goto b1
	default:
	}
	aS = aS + 1
	bF = bF + 1
	goto b0
an:
	aR = d + 1
	dJ = aw
b2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dK = dJ + 1
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(aR))))
	b2 = 1
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(eo)+uint32(_consts[120]))))
	if ep&b2 != 0 {
		aR = aR + b2
		dJ = dK
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 184
	H = dK
	goto h
ao:
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if b1 != 0 {
		goto bJ
	}
	aC = 1
	goto m
ap:
	if I != 93 {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 60
	i = 1
	goto d
b3:
	*(*int32)(unsafe.Add(a, uint32(c))) = 108
	goto a
b4:
	*(*int32)(unsafe.Add(a, uint32(c))) = 113
	es = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if es == 62 {
		goto b5
	}
	dL = 2
b6:
	i = dL
	goto d
bZ:
	if b3 == 17 {
		goto b4
	}
	goto b3
b1:
	*(*int32)(unsafe.Add(a, uint32(c))) = 185
	H = bF
	goto h
b5:
	dL = 3
	goto b6
G:
	*(*int32)(unsafe.Add(a, uint32(c))) = 185
	H = dM
	goto h
b7:
	dM = ax + 1
	goto G
bX:
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if eu == 47 {
		goto b7
	}
	goto bY
bU:
	dN = 2
	goto bV
bR:
	*(*int32)(unsafe.Add(a, uint32(c))) = 105
	goto e
bT:
	*(*int32)(unsafe.Add(a, uint32(c))) = 53
	goto e
bS:
	*(*int32)(unsafe.Add(a, uint32(c))) = 56
	goto e
bQ:
	*(*int32)(unsafe.Add(a, uint32(c))) = 106
	goto e
bP:
	*(*int32)(unsafe.Add(a, uint32(c))) = 58
	goto e
bO:
	*(*int32)(unsafe.Add(a, uint32(c))) = 186
	goto a
bN:
	*(*int32)(unsafe.Add(a, uint32(c))) = 104
	goto a
b8:
	if I == 39 {
		goto b9
	}
	bT = ay
	goto r
bL:
	ay = bG + 1
	eA = int32(*(*uint8)(unsafe.Add(a, uint32(d+base.I32_wrap_i64(ay)))))
	if eA != I {
		goto b8
	}
	dO = ay
	goto bM
b9:
	*(*int32)(unsafe.Add(a, uint32(c))) = 118
	H = ay
	goto h
bH:
	if aU != 95 {
		O = aU
		z = bI
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 183
	goto bI
bx:
	dV = 1
	goto bC
bz:
	dU = x
	bL = E + 1
	goto bB
bA:
	aY = d + base.I32_wrap_i64(x) + 1
	bK = x + 1
ca:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(aY))))
	if ac == 0 {
		goto cb
	}
	dS = bK + 1
	if ac != 41 {
		goto cc
	}
cd:
	if ac == 41 {
		G = dS
		goto j
	}
cb:
	*(*int32)(unsafe.Add(a, uint32(c))) = 186
	i = bK
	goto d
cc:
	ce = 1
	eI = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+uint32(_consts[120]))))
	if eI&ce == 0 {
		aY = aY + ce
		bK = dS
		goto ca
	}
	goto cd
bv:
	y = n + 1
	goto g
H:
	eU = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+uint32(_consts[132]))))
	*(*int32)(unsafe.Add(a, uint32(c))) = eU
	goto E
bw:
	cj = ci
ce:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ad = cj & 255
	gF = int64(*(*uint8)(unsafe.Add(a, uint32(ad)+uint32(_consts[133]))))
	if n != gF {
		goto n
	}
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32(ad<<1)+uint32(_consts[134]))))
	eP = int32(*(*uint8)(unsafe.Add(a, uint32(a0)+uint32(_consts[135]))))
	if ch&223 != eP {
		goto n
	}
	eQ = int32(*(*uint8)(unsafe.Add(a, uint32(a0)+uint32(_consts[136]))))
	eR = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if eQ != eR&223 {
		goto n
	}
	if n < 3 {
		goto H
	}
	a1 = d + 2
	a2 = a0 + 12230130
	dX = n - 2
cf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(a2))))
	eT = int32(*(*uint8)(unsafe.Add(a, uint32(a1))))
	if eS != eT&223 {
		goto n
	}
	ck = 1
	dY = dX - 1
	if base.B2i32(dY == 0) == 0 {
		a1 = a1 + ck
		a2 = a2 + ck
		dX = dY
		goto cf
	}
	goto H
n:
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+uint32(_consts[137]))))
	if cl != 0 {
		cj = cl
		goto ce
	}
	goto E
bp:
	d0 = 1
	if aA&d0 == 0 {
		d1 = aA
		d2 = d0
		goto bt
	}
	goto bq
bs:
	a4 = a4 + 1
	bO = bO + 1
	goto br
I:
	if N|32 != 101 {
		O = N
		z = F
		goto k
	}
	cw = d + cu
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(cw+1))))
	if uint32((cx-58)&255) <= 245 {
		goto cg
	}
ch:
	if cv == 156 {
		goto ci
	}
cj:
	bd = base.I32_wrap_i64(F) + d + 2
	bS = F + 2
ck:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	be = int32(*(*uint8)(unsafe.Add(a, uint32(bd))))
	if uint32((be-58)&255) <= 245 {
		goto cl
	}
cm:
	bd = bd + 1
	bS = bS + 1
	goto ck
J:
	L = cr
	a8 = K
	ba = 154
	bQ = aB
	a7 = L
	cs = a8
	a9 = ba
	bP = bQ
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if a7 == 0 {
		goto cn
	}
	bb = base.I32_wrap_i64(bP)
	d5 = bP
co:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ct = bb + 1
	bR = d5 + 1
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(bb+(d+1)))))
	if 245 < uint32((bc-58)&255) {
		bb = ct
		d5 = bR
		goto co
	}
	if bc != 95 {
		cu = ct
		N = bc
		cv = cs
		F = bR
		goto I
	}
	L = 0
	ba = 183
	bQ = bR
	a7 = L
	a9 = ba
	bP = bQ
	goto K
cp:
	cr = 1
	goto J
bl:
	if J == 95 {
		cp = 183
		*(*int32)(unsafe.Add(a, uint32(c))) = cp
		cq = cp
		goto bm
	}
	if J != 46 {
		cu = ae
		N = J
		cv = K
		F = aB
		goto I
	}
	if K != 156 {
		goto cp
	}
	cr = 0
	goto J
cn:
	*(*int32)(unsafe.Add(a, uint32(c))) = a9
	L = 1
	a8 = a9
	a7 = L
	cs = a8
	goto K
cg:
	switch cx - 43 {
	case 0, 2:
	default:
		O = N
		z = F
		goto k
	}
	e2 = int32(*(*uint8)(unsafe.Add(a, uint32(cw+2))))
	if uint32((e2-58)&255) < 246 {
		O = N
		z = F
		goto k
	}
	goto ch
ci:
	*(*int32)(unsafe.Add(a, uint32(c))) = 154
	goto cj
cl:
	if be == 95 {
		*(*int32)(unsafe.Add(a, uint32(c))) = 183
		goto cm
	}
	O = be
	z = bS
	goto k
aJ:
	bg = b0
	goto aK
aL:
	cy = aQ
	goto aM
aN:
	bh = bZ
	goto aO
aP:
	bi = aO
	goto aQ
aR:
	cz = aP
	goto aS
aV:
	bl = P
	Q = t
	goto y
cq:
	cC = P + 1
	*(*int32)(unsafe.Add(a, uint32(l2))) = cC
	bl = cC
	Q = t - cA
	goto y
aX:
	cB = bk + 1
	if cB != t {
		bk = cB
		goto aW
	}
	goto cq
cr:
	cP = Q
	cQ = cN
	cR = 65
	goto C
q:
	cN = 1
	cO = u + cN
	if cO != 6 {
		u = cO
		goto aY
	}
	goto cr
a0:
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(cF)+uint32(_consts[126]))))
	fc = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(fc)+uint32(_consts[126]))))
	if cG != cH {
		cJ = cG
		cK = cH
		goto a1
	}
	ah = 1
	cI = cE - ah
	if uint32(ah) < uint32(cI) {
		ag = ag + ah
		bm = bm + ah
		cE = cI
		goto aZ
	}
	goto a2
a3:
	cM = 5
	goto a4
a6:
	m.StepsLeft = b - 1
	fg = Fn16258(m, f, d8)
	a = m.M
	b = m.StepsLeft
	fh = m.ExcPending
	if fh != 0 {
		goto c
	}
	e = fg
	goto a7
a8:
	m.StepsLeft = b - 1
	Fn16767(m, l0, e, l1)
	a = m.M
	b = m.StepsLeft
	fl = m.ExcPending
	if fl != 0 {
		goto c
	}
	goto a9
ba:
	fm = *(*int32)(unsafe.Add(a, uint32(l1)))
	base.MemoryCopy(m, e, fm, ai)
	goto bb
bc:
	if bn == 91 {
		goto cs
	}
	aj = bn
ct:
	ak = 1
	al = e
cu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(ak+e))))
	if aj == cW {
		goto cv
	}
	cY = ak
	cZ = cW
cw:
	*(*uint8)(unsafe.Add(a, uint32(al))) = uint8(cZ)
	c0 = 1
	ak = cY + c0
	al = al + c0
	goto cu
cs:
	aj = 93
	goto ct
cx:
	fp = 0
	*(*uint8)(unsafe.Add(a, uint32(al))) = uint8(fp)
	goto bd
cv:
	cX = ak + 1
	fo = int32(*(*uint8)(unsafe.Add(a, uint32(e+cX))))
	if aj != fo {
		goto cx
	}
	cY = cX
	cZ = aj
	goto cw
z:
	d9 = 12
	aD = base.I64_extend16_s(base.I64_extend_i32_u(am))*d9 + d9
	w = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if w == 0 {
		goto cy
	}
	fU = *(*int32)(unsafe.Add(a, uint32(f)+364))
	if uint32(fU) <= uint32(w) {
		goto t
	}
	fV = *(*int32)(unsafe.Add(a, uint32(f)+356))
	if uint32(fV) <= uint32(w) {
		goto cz
	}
	fW = *(*int32)(unsafe.Add(a, uint32(f)+360))
	if uint32(w) < uint32(fW) {
		goto t
	}
	gG = int64(*(*uint16)(unsafe.Add(a, uint32(f)+318)))
	if uint64(aD) <= uint64(gG) {
		aq = w
		bx = am
		goto L
	}
t:
	m.StepsLeft = b - 1
	fX = Fn16259(m, f, w, aD)
	a = m.M
	b = m.StepsLeft
	fY = m.ExcPending
	if fY != 0 {
		goto c
	}
	bw = fX
cA:
	if bw == 0 {
		goto cB
	}
	fZ = int32(*(*uint16)(unsafe.Add(a, uint32(g)+34)))
	aq = bw
	bx = fZ
L:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = aq
	h = aq + base.I32_extend16_s(bx)*12
	*(*int32)(unsafe.Add(a, uint32(h))) = e
	*(*int64)(unsafe.Add(a, uint32(h)+4)) = 0
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if dj != 0 {
		goto cC
	}
	do = 0
cD:
	*(*uint8)(unsafe.Add(a, uint32(h)+7)) = uint8(do)
	if v == 0 {
		goto cE
	}
	m.StepsLeft = b - 1
	gi = Fn18585(m, e)
	a = m.M
	b = m.StepsLeft
	bz = e + gi&1073741823
	D = bz + 1
	if v != 0 {
		goto cF
	}
cG:
	dp = 0
	*(*uint8)(unsafe.Add(a, uint32(D+v))) = uint8(dp)
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(bz)+1)))
	gk = int32(*(*int8)(unsafe.Add(a, uint32(bA)+uint32(_consts[120]))))
	if gk < dp {
		goto cH
	}
cI:
	bB = 0
	gn = m.G0
	R = gn - 16
	m.G0 = R
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if dv == bB {
		goto cJ
	}
	dw = 0
	l = bz + 2
	au = 67
	S = bB
	dx = dv
cK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gp = int32(*(*uint8)(unsafe.Add(a, uint32(dx)+uint32(_consts[126]))))
	j = gp | dw<<8
	if j <= 1668050785 {
		goto cL
	}
	if base.B2i32(j != 1668050786)&base.B2i32(j != 1952807028) != 0 {
		goto u
	}
	dA = 66
cM:
	gs = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	T = dA
	U = S
	V = gs
v:
	if V != 0 {
		dw = j
		l = l + 1
		au = T
		S = U
		dx = V
		goto cK
	}
	av = T
	W = U
M:
	if h != 0 {
		goto cN
	}
cO:
	m.G0 = R + 16
	gv = base.I32_extend8_s(av)
	*(*uint8)(unsafe.Add(a, uint32(h)+5)) = uint8(gv)
	gw = int32(*(*uint16)(unsafe.Add(a, uint32(h)+10)))
	gx = gw | 4
	*(*uint16)(unsafe.Add(a, uint32(h)+10)) = uint16(gx)
cP:
	bE = int32(*(*int16)(unsafe.Add(a, uint32(g)+34)))
	if bE <= 255 {
		goto cQ
	}
cR:
	dI = 1
	gz = bE + dI
	*(*uint16)(unsafe.Add(a, uint32(g)+34)) = uint16(gz)
	gA = int32(*(*uint16)(unsafe.Add(a, uint32(g)+36)))
	gB = gA + dI
	*(*uint16)(unsafe.Add(a, uint32(g)+36)) = uint16(gB)
	*(*int32)(unsafe.Add(a, uint32(l0)+192)) = 0
	goto b
cS:
	if bv < 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = e
	m.StepsLeft = b - 1
	Fn16295(m, l0, 8512746, k)
	a = m.M
	b = m.StepsLeft
	fA = m.ExcPending
	if fA != 0 {
		goto c
	}
	if f == 0 {
		goto N
	}
	fB = *(*int32)(unsafe.Add(a, uint32(f)+364))
	if uint32(fB) <= uint32(e) {
		goto O
	}
	fC = *(*int32)(unsafe.Add(a, uint32(f)+356))
	if uint32(fC) <= uint32(e) {
		goto cT
	}
	fE = *(*int32)(unsafe.Add(a, uint32(f)+360))
	if uint32(e) < uint32(fE) {
		goto O
	}
	fF = *(*int32)(unsafe.Add(a, uint32(f)+344))
	*(*int32)(unsafe.Add(a, uint32(e))) = fF
	*(*int32)(unsafe.Add(a, uint32(f)+344)) = e
	goto b
w:
	goto cS
B:
	dc = 1
	dd = base.I32_extend16_s(fr)
	if dd <= dc {
		goto cU
	}
	de = dd
cV:
	ap = 0
cW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	df = c7 + ap*12
	fw = int32(*(*uint8)(unsafe.Add(a, uint32(df)+7)))
	if fw != c6 {
		goto P
	}
	fx = *(*int32)(unsafe.Add(a, uint32(df)))
	bs = e
	bt = fx
cX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(bt))))
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(bs))))
	if bu == dg {
		goto cY
	}
	fy = int32(*(*uint8)(unsafe.Add(a, uint32(bu)+uint32(_consts[126]))))
	fz = int32(*(*uint8)(unsafe.Add(a, uint32(dg)+uint32(_consts[126]))))
	if fy != fz {
		goto P
	}
cZ:
	dh = 1
	bs = bs + dh
	bt = bt + dh
	goto cX
bg:
	if br != 0 {
		goto bh
	}
	bv = c8
	goto w
cU:
	de = dc
	goto cV
c0:
	bv = -1
	goto w
P:
	di = ap + 1
	if di != de {
		ap = di
		goto cW
	}
	goto c0
cY:
	if bu != 0 {
		goto cZ
	}
	bv = ap
	goto w
N:
	fI = *(*int32)(unsafe.Add(a, _consts[114]))
	if fI != 0 {
		goto c1
	}
c2:
	fQ = *(*int32)(unsafe.Add(a, _consts[115]))
	m.StepsLeft = b - 1
	m.T0[fQ].(func(*base.Module, int32))(m, e)
	a = m.M
	b = m.StepsLeft
	fR = m.ExcPending
	if fR != 0 {
		goto c
	}
	goto b
O:
	fG = *(*int32)(unsafe.Add(a, uint32(f)+536))
	if fG == 0 {
		goto N
	}
	m.StepsLeft = b - 1
	Fn16238(m, f, e)
	a = m.M
	b = m.StepsLeft
	fH = m.ExcPending
	if fH != 0 {
		goto c
	}
	goto b
cT:
	fD = *(*int32)(unsafe.Add(a, uint32(f)+352))
	*(*int32)(unsafe.Add(a, uint32(e))) = fD
	*(*int32)(unsafe.Add(a, uint32(f)+352)) = e
	goto b
c1:
	fJ = *(*int32)(unsafe.Add(a, _consts[112]))
	m.StepsLeft = b - 1
	fK = m.T0[fJ].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	b = m.StepsLeft
	fL = m.ExcPending
	if fL != 0 {
		goto c
	}
	fM = 13710252
	fN = *(*int32)(unsafe.Add(a, _consts[116]))
	*(*int32)(unsafe.Add(a, _consts[116])) = fN - fK
	fO = 13710288
	fP = *(*int32)(unsafe.Add(a, _consts[117]))
	*(*int32)(unsafe.Add(a, _consts[117])) = fP - 1
	goto c2
cC:
	dk = dj
	by = e + 1
	dl = 0
c3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gh = int32(*(*uint8)(unsafe.Add(a, uint32(dk&255)+uint32(_consts[126]))))
	dm = gh + dl
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(by))))
	if dn != 0 {
		dk = dn
		by = by + 1
		dl = dm
		goto c3
	}
	do = dm
	goto cD
cB:
	if f == 0 {
		goto Q
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(f)+364))
	if uint32(f0) <= uint32(e) {
		goto R
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(f)+356))
	if uint32(f1) <= uint32(e) {
		goto c4
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(f)+360))
	if uint32(e) < uint32(f3) {
		goto R
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(f)+344))
	*(*int32)(unsafe.Add(a, uint32(e))) = f4
	*(*int32)(unsafe.Add(a, uint32(f)+344)) = e
	goto b
cy:
	m.StepsLeft = b - 1
	fS = Fn16258(m, f, aD)
	a = m.M
	b = m.StepsLeft
	fT = m.ExcPending
	if fT != 0 {
		goto c
	}
	bw = fS
	goto cA
cz:
	if 129 <= uint64(aD) {
		goto t
	}
	aq = w
	bx = am
	goto L
Q:
	f7 = *(*int32)(unsafe.Add(a, _consts[114]))
	if f7 != 0 {
		goto c5
	}
c6:
	gf = *(*int32)(unsafe.Add(a, _consts[115]))
	m.StepsLeft = b - 1
	m.T0[gf].(func(*base.Module, int32))(m, e)
	a = m.M
	b = m.StepsLeft
	gg = m.ExcPending
	if gg != 0 {
		goto c
	}
	goto b
R:
	f5 = *(*int32)(unsafe.Add(a, uint32(f)+536))
	if f5 == 0 {
		goto Q
	}
	m.StepsLeft = b - 1
	Fn16238(m, f, e)
	a = m.M
	b = m.StepsLeft
	f6 = m.ExcPending
	if f6 != 0 {
		goto c
	}
	goto b
c4:
	f2 = *(*int32)(unsafe.Add(a, uint32(f)+352))
	*(*int32)(unsafe.Add(a, uint32(e))) = f2
	*(*int32)(unsafe.Add(a, uint32(f)+352)) = e
	goto b
c5:
	f8 = *(*int32)(unsafe.Add(a, _consts[112]))
	m.StepsLeft = b - 1
	f9 = m.T0[f8].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	b = m.StepsLeft
	ga = m.ExcPending
	if ga != 0 {
		goto c
	}
	gb = 13710252
	gc = *(*int32)(unsafe.Add(a, _consts[116]))
	*(*int32)(unsafe.Add(a, _consts[116])) = gc - f9
	gd = 13710288
	ge = *(*int32)(unsafe.Add(a, _consts[117]))
	*(*int32)(unsafe.Add(a, _consts[117])) = ge - 1
	goto c6
cE:
	*(*uint8)(unsafe.Add(a, uint32(h)+6)) = uint8(cS)
	*(*uint8)(unsafe.Add(a, uint32(h)+4)) = uint8(cU)
	*(*uint8)(unsafe.Add(a, uint32(h)+5)) = uint8(cT)
	goto cP
cF:
	gj = *(*int32)(unsafe.Add(a, uint32(l2)))
	base.MemoryCopy(m, D, gj, v)
	goto cG
cH:
	if bA == 91 {
		goto c7
	}
	ar = bA
c8:
	as = 1
	at = D
c9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(D+as))))
	if ar == dq {
		goto da
	}
	ds = as
	dt = dq
db:
	*(*uint8)(unsafe.Add(a, uint32(at))) = uint8(dt)
	du = 1
	as = ds + du
	at = at + du
	goto c9
c7:
	ar = 93
	goto c8
dc:
	gm = 0
	*(*uint8)(unsafe.Add(a, uint32(at))) = uint8(gm)
	goto cI
da:
	dr = as + 1
	gl = int32(*(*uint8)(unsafe.Add(a, uint32(D+dr))))
	if ar != gl {
		goto dc
	}
	ds = dr
	dt = ar
	goto db
cJ:
	av = 67
	W = bB
	goto M
u:
	if base.B2i32(j != 1919246700)&base.B2i32(j != 1718382433)&base.B2i32(j != 1685026146)|base.B2i32(au != 67) == 0 {
		goto dd
	}
	if j&16777215 != 6909556 {
		dA = au
		goto cM
	}
	av = 68
	W = S
	goto M
de:
	switch au - 67 {
	case 0, 2:
		goto df
	default:
		goto u
	}
cL:
	if j == 1651273570 {
		goto de
	}
	if j != 1667785074 {
		goto u
	}
	gq = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	T = 66
	U = l
	V = gq
	goto v
df:
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if dy == 40 {
		goto dg
	}
	dz = S
dh:
	T = 65
	U = dz
	V = dy
	goto v
dg:
	dz = l
	goto dh
dd:
	gr = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	T = 69
	U = S
	V = gr
	goto v
cN:
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = 0
	bC = 1
	if 66 < uint32(av) {
		X = bC
		goto o
	}
	if W == 0 {
		goto di
	}
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	if dB == 0 {
		X = bC
		goto o
	}
	dC = dB
	bD = W
dj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 246 <= uint32((dC-58)&255) {
		goto dk
	}
	dG = bD + 1
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(dG))))
	if dH != 0 {
		dC = dH
		bD = dG
		goto dj
	}
	X = bC
o:
	*(*uint8)(unsafe.Add(a, uint32(h)+6)) = uint8(X)
	goto cO
di:
	X = 5
	goto o
dk:
	m.StepsLeft = b - 1
	gt = Fn16388(m, bD, R+12)
	a = m.M
	b = m.StepsLeft
	dD = 254
	gu = *(*int32)(unsafe.Add(a, uint32(R)+12))
	dE = base.I32_div_s(gu, int32(4))
	if dD <= dE {
		goto dl
	}
	dF = dE
dm:
	X = dF + 1
	goto o
dl:
	dF = dD
	goto dm
cQ:
	gy = int32(*(*uint8)(unsafe.Add(a, uint32(h)+7)))
	*(*uint8)(unsafe.Add(a, uint32(g+gy&15)+64)) = uint8(bE)
	goto cR
}
func Fn17252(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var ad, b, ae, f, af, ag, g, ah, j, ai, aj, D, u, E, i, F int32
	var G, ak, al, am, an, e, ao, ap, H, aq, ar, d, as, at, au, av int32
	var aw, ax, ay, az, aA, k, I, aB, J, aC, aD, aE, aF, aG, aH, aI int32
	var aJ, aK, aL, l, aM, K, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW int32
	var aX, aY, aZ, a0, a1, a2, a3, a4, a5, L, a6, a7, a8, a9, ba, n int32
	var bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, h, bm, bn, N, bo int32
	var bp, O, bq, br, bs, o, bt, bu, bv, bw, bx, by, bz, bA, bB, bC int32
	var v, bD, bE, bF, bG, bH, bI, bJ, w, bK, bL, bM, bN, P, bO, bP int32
	var bQ, bR, bS, bT, Q, bU, bV, bW, bX, bY, bZ, R, b0, b1, b2, S int32
	var b3, x, b4, b5, b6, b7, b8, p, b9, ca, cb, cc, cd, ce, cf, cg int32
	var ch, ci, cj, ck int32
	var T, cl, U, V, q, W, y, cm, cn, r, z, co, cp, cq, X, A int64
	var Y, cr, B, cs, ct, Z, aa, s, cu, t, cv, cw, ab, cx, C, cy int64
	var ac int64
	_, _, _, _, _, _, _, _, _, _, _ = aO, aU, aW, bf, bh, bo, bx, bz, bR, cd, cf
	ad = m.G0
	b = ad - 144
	m.G0 = b
	if l1 < 2 {
		goto g
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l2)))
	m.StepsLeft = c - 1
	f = Fn17244(m, l0, ae, 0)
	a = m.M
	c = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if f == 0 {
		goto g
	}
	ag = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+40)) = uint16(ag)
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 100
	g = b + 42
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	ai = base.B2i32(l1 == 2)
	if ai == 0 {
		goto o
	}
p:
	D = 1
	u = D
q:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	E = l2 + u<<2
	i = *(*int32)(unsafe.Add(a, uint32(E)))
	if i == 0 {
		goto b
	}
	F = int32(*(*uint16)(unsafe.Add(a, uint32(i)+16)))
	G = 514
	if F&G != G {
		goto h
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(i)+18)))
	if ak != 1 {
		goto h
	}
	al = *(*int32)(unsafe.Add(a, uint32(i)+8))
	e = al
r:
	if e == 0 {
		goto b
	}
	m.StepsLeft = c - 1
	ao = Fn18585(m, e)
	a = m.M
	c = m.StepsLeft
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if ap == 36 {
		goto s
	}
	if j&3 != 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	m.StepsLeft = c - 1
	l = Fn16263(m, 8804201, b)
	a = m.M
	c = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if l0 == 0 {
		goto b
	}
	if l != 0 {
		goto u
	}
	m.StepsLeft = c - 1
	Fn16364(m, l0)
	a = m.M
	c = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
b:
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+40)))
	if b7 != 0 {
		goto i
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	p = b8 - 8
	ac = *(*int64)(unsafe.Add(a, uint32(p)))
	if 2 <= uint64(ac) {
		goto v
	}
	b9 = *(*int32)(unsafe.Add(a, _consts[114]))
	if b9 != 0 {
		goto w
	}
x:
	ch = *(*int32)(unsafe.Add(a, _consts[115]))
	m.StepsLeft = c - 1
	m.T0[ch].(func(*base.Module, int32))(m, p)
	a = m.M
	c = m.StepsLeft
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
i:
	cj = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+40)) = uint8(cj)
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 100
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	m.StepsLeft = c - 1
	Fn16739(m, f)
	a = m.M
	c = m.StepsLeft
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
g:
	m.G0 = b + 144
	m.StepsLeft = c
	return
a:
	m.StepsLeft = c
	return
o:
	aj = 91
	*(*uint8)(unsafe.Add(a, uint32(b)+42)) = uint8(aj)
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 1
	goto p
y:
	if l1 == 2 {
		goto b
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+32))
	cy = *(*int64)(unsafe.Add(a, uint32(b)+24))
	if uint64(cy) <= uint64(C) {
		goto z
	}
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = C + 1
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	b2 = 93
	*(*uint8)(unsafe.Add(a, uint32(b1+base.I32_wrap_i64(C)))) = uint8(b2)
A:
	S = 0
	m.StepsLeft = c - 1
	Fn16733(m, b+16, S, S)
	a = m.M
	c = m.StepsLeft
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	if j&16 != 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	b4 = 74
	*(*uint8)(unsafe.Add(a, uint32(x)+19)) = uint8(b4)
	b5 = int32(*(*uint16)(unsafe.Add(a, uint32(x)+16)))
	b6 = b5 | 2048
	*(*uint16)(unsafe.Add(a, uint32(x)+16)) = uint16(b6)
	goto b
h:
	if F&1 != 0 {
		goto b
	}
	m.StepsLeft = c - 1
	am = Fn16251(m, i, 1)
	a = m.M
	c = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	e = am
	goto r
j:
	bm = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if uint32(h) < uint32(bm) {
		goto B
	}
	if h == -2 {
		goto C
	}
	m.StepsLeft = c - 1
	Fn16714(m, l0, e, h)
	a = m.M
	c = m.StepsLeft
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	goto b
s:
	H = 0
	m.StepsLeft = c - 1
	aq = Fn16703(m, f, H, e+1, H)
	a = m.M
	c = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	h = aq
	goto j
c:
	B = *(*int64)(unsafe.Add(a, uint32(b)+32))
	cs = *(*int64)(unsafe.Add(a, uint32(b)+24))
	if uint64(cs) <= uint64(B) {
		goto D
	}
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = B + 1
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	a4 = 0
	*(*uint8)(unsafe.Add(a, uint32(a3+base.I32_wrap_i64(B)))) = uint8(a4)
E:
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+41)))
	if a5 == 0 {
		goto F
	}
G:
	L = 0
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	m.StepsLeft = c - 1
	a7 = Fn16703(m, f, L, a6, L)
	a = m.M
	c = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+40)))
	if a9 != 0 {
		goto k
	}
	ba = *(*int32)(unsafe.Add(a, uint32(b)+20))
	n = ba - 8
	Z = *(*int64)(unsafe.Add(a, uint32(n)))
	if 2 <= uint64(Z) {
		goto H
	}
	bb = *(*int32)(unsafe.Add(a, _consts[114]))
	if bb != 0 {
		goto I
	}
J:
	bj = *(*int32)(unsafe.Add(a, _consts[115]))
	m.StepsLeft = c - 1
	m.T0[bj].(func(*base.Module, int32))(m, n)
	a = m.M
	c = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
k:
	bl = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+40)) = uint8(bl)
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 100
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	h = a7
	goto j
K:
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 1
	a1 = 46
	*(*uint8)(unsafe.Add(a, uint32(b)+42)) = uint8(a1)
	goto c
t:
	d = ao & 1073741823
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0
	as = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+40)) = uint16(as)
	T = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 100
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	at = *(*int32)(unsafe.Add(a, uint32(E)))
	cl = int64(*(*uint16)(unsafe.Add(a, uint32(at)+16)))
	if base.B2i32(int64(1)<<(uint(cl)%64)&1347440720 == T) == 0 {
		goto L
	}
	if d == 0 {
		goto K
	}
	k = 0
M:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(e+k))))
	if I != 95 {
		goto N
	}
O:
	J = k + 1
	if d != J {
		k = J
		goto M
	}
P:
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 1
	aC = 46
	*(*uint8)(unsafe.Add(a, uint32(b)+42)) = uint8(aC)
	if 99 <= uint32(d) {
		goto Q
	}
	if d != 0 {
		goto R
	}
S:
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = base.I64_extend_i32_u(d + 1)
	goto c
L:
	U = 1
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = U
	au = 91
	*(*uint8)(unsafe.Add(a, uint32(b)+42)) = uint8(au)
	av = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if av == 45 {
		goto T
	}
	q = U
U:
	W = 100
	if d == 0 {
		goto V
	}
	y = q + base.I64_extend_i32_u(d)
	if 100 <= uint64(y) {
		goto W
	}
	if d != 0 {
		goto X
	}
Y:
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = y
	r = y
	z = W
l:
	if uint64(z) <= uint64(r+2) {
		goto Z
	}
	az = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aA = 93
	*(*uint16)(unsafe.Add(a, uint32(az+base.I32_wrap_i64(r)))) = uint16(aA)
	co = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = co + 2
	goto c
T:
	V = 2
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = V
	aw = 35
	*(*uint8)(unsafe.Add(a, uint32(b)+43)) = uint8(aw)
	q = V
	goto U
V:
	r = q
	z = W
	goto l
W:
	m.StepsLeft = c - 1
	Fn16704(m, b+16, e, d)
	a = m.M
	c = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	cm = *(*int64)(unsafe.Add(a, uint32(b)+24))
	cn = *(*int64)(unsafe.Add(a, uint32(b)+32))
	r = cn
	z = cm
	goto l
X:
	base.MemoryCopy(m, g+base.I32_wrap_i64(q), e, d)
	goto Y
Z:
	m.StepsLeft = c - 1
	Fn16704(m, b+16, 8778297, 2)
	a = m.M
	c = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto c
aa:
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if base.B2i32(aE != 91)|base.B2i32(uint32(d) < 3) != 0 {
		goto m
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(d+e-1))))
	if aF != 93 {
		goto m
	}
	if 100 <= uint32(d) {
		goto ab
	}
	if d != 0 {
		goto ac
	}
ad:
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = base.I64_extend_i32_u(d)
	goto c
ae:
	if d != k {
		goto aa
	}
	goto P
N:
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(I)+uint32(_consts[120]))))
	if aB&6 == 0 {
		goto ae
	}
	goto O
Q:
	m.StepsLeft = c - 1
	Fn16704(m, b+16, e, d)
	a = m.M
	c = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto c
R:
	base.MemoryCopy(m, b+43, e, d)
	goto S
m:
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 2
	aH = 8750
	*(*uint16)(unsafe.Add(a, uint32(b)+42)) = uint16(aH)
	if 98 <= uint32(d) {
		goto af
	}
	if d != 0 {
		goto ag
	}
ah:
	X = base.I64_extend_i32_u(d + 2)
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = X
	A = X
	Y = 100
ai:
	if uint64(Y) <= uint64(A+1) {
		goto aj
	}
	aK = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aL = 34
	*(*uint8)(unsafe.Add(a, uint32(aK+base.I32_wrap_i64(A)))) = uint8(aL)
	cr = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cr + 1
	goto c
ab:
	m.StepsLeft = c - 1
	Fn16704(m, b+16, e, d)
	a = m.M
	c = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto c
ac:
	base.MemoryCopy(m, g, e, d)
	goto ad
af:
	m.StepsLeft = c - 1
	Fn16704(m, b+16, e, d)
	a = m.M
	c = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	cp = *(*int64)(unsafe.Add(a, uint32(b)+32))
	cq = *(*int64)(unsafe.Add(a, uint32(b)+24))
	A = cp
	Y = cq
	goto ai
ag:
	base.MemoryCopy(m, b+44, e, d)
	goto ah
aj:
	m.StepsLeft = c - 1
	Fn16704(m, b+16, 8943434, 1)
	a = m.M
	c = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto c
u:
	K = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = K
	aN = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = c - 1
	aO = Fn16299(m, aN, l, -1, K, -1)
	a = m.M
	c = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, _consts[114]))
	if aQ != 0 {
		goto ak
	}
al:
	aY = *(*int32)(unsafe.Add(a, _consts[115]))
	m.StepsLeft = c - 1
	m.T0[aY].(func(*base.Module, int32))(m, l)
	a = m.M
	c = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	goto b
ak:
	aR = *(*int32)(unsafe.Add(a, _consts[112]))
	m.StepsLeft = c - 1
	aS = m.T0[aR].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	c = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	aU = 13710252
	aV = *(*int32)(unsafe.Add(a, _consts[116]))
	*(*int32)(unsafe.Add(a, _consts[116])) = aV - aS
	aW = 13710288
	aX = *(*int32)(unsafe.Add(a, _consts[117]))
	*(*int32)(unsafe.Add(a, _consts[117])) = aX - 1
	goto al
D:
	m.StepsLeft = c - 1
	Fn16729(m, b+16, 0)
	a = m.M
	c = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	goto E
F:
	ct = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ct - 1
	goto G
H:
	*(*int64)(unsafe.Add(a, uint32(n))) = Z - 1
	goto k
I:
	bc = *(*int32)(unsafe.Add(a, _consts[112]))
	m.StepsLeft = c - 1
	bd = m.T0[bc].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	c = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	bf = 13710252
	bg = *(*int32)(unsafe.Add(a, _consts[116]))
	*(*int32)(unsafe.Add(a, _consts[116])) = bg - bd
	bh = 13710288
	bi = *(*int32)(unsafe.Add(a, _consts[117]))
	*(*int32)(unsafe.Add(a, _consts[117])) = bi - 1
	goto J
d:
	R = u + 1
	if R != l1 {
		u = R
		goto q
	}
	goto y
B:
	if l1 == 2 {
		goto am
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+32))
	if s == 0 {
		goto e
	}
	bN = *(*int32)(unsafe.Add(a, uint32(b)+20))
	P = bN + base.I32_wrap_i64(s)
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(P-1))))
	if bO&223 == 91 {
		goto e
	}
	cu = *(*int64)(unsafe.Add(a, uint32(b)+24))
	if uint64(cu) <= uint64(s) {
		goto an
	}
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = s + 1
	bQ = 44
	*(*uint8)(unsafe.Add(a, uint32(P))) = uint8(bQ)
e:
	m.StepsLeft = c - 1
	bR = Fn16732(m, f, h, b+16)
	a = m.M
	c = m.StepsLeft
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	goto d
am:
	if j&D != 0 {
		goto ao
	}
	m.StepsLeft = c - 1
	Fn16710(m, f, h, l0, 0)
	a = m.M
	c = m.StepsLeft
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	if j&18 != 0 {
		goto d
	}
	bI = *(*int32)(unsafe.Add(a, uint32(f)))
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(bI+h))))
	if uint32(bJ&15) < 11 {
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	bK = 74
	*(*uint8)(unsafe.Add(a, uint32(w)+19)) = uint8(bK)
	bL = int32(*(*uint16)(unsafe.Add(a, uint32(w)+16)))
	bM = bL | 2048
	*(*uint16)(unsafe.Add(a, uint32(w)+16)) = uint16(bM)
	goto d
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0
	bn = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+40)) = uint16(bn)
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 100
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	N = b + 16
	m.StepsLeft = c - 1
	bo = Fn16732(m, f, h, N)
	a = m.M
	c = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	O = 0
	m.StepsLeft = c - 1
	Fn16733(m, N, O, O)
	a = m.M
	c = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	br = int32(*(*uint8)(unsafe.Add(a, uint32(b)+40)))
	if br != 0 {
		goto n
	}
	bs = *(*int32)(unsafe.Add(a, uint32(b)+20))
	o = bs - 8
	aa = *(*int64)(unsafe.Add(a, uint32(o)))
	if 2 <= uint64(aa) {
		goto ap
	}
	bt = *(*int32)(unsafe.Add(a, _consts[114]))
	if bt != 0 {
		goto aq
	}
ar:
	bB = *(*int32)(unsafe.Add(a, _consts[115]))
	m.StepsLeft = c - 1
	m.T0[bB].(func(*base.Module, int32))(m, o)
	a = m.M
	c = m.StepsLeft
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
n:
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	bD = 74
	*(*uint8)(unsafe.Add(a, uint32(v)+19)) = uint8(bD)
	bE = int32(*(*uint16)(unsafe.Add(a, uint32(v)+16)))
	bF = bE | 2048
	*(*uint16)(unsafe.Add(a, uint32(v)+16)) = uint16(bF)
	bG = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+40)) = uint8(bG)
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 100
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	goto d
ap:
	*(*int64)(unsafe.Add(a, uint32(o))) = aa - 1
	goto n
aq:
	bu = *(*int32)(unsafe.Add(a, _consts[112]))
	m.StepsLeft = c - 1
	bv = m.T0[bu].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	c = m.StepsLeft
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	bx = 13710252
	by = *(*int32)(unsafe.Add(a, _consts[116]))
	*(*int32)(unsafe.Add(a, _consts[116])) = by - bv
	bz = 13710288
	bA = *(*int32)(unsafe.Add(a, _consts[117]))
	*(*int32)(unsafe.Add(a, _consts[117])) = bA - 1
	goto ar
an:
	m.StepsLeft = c - 1
	Fn16729(m, b+16, 44)
	a = m.M
	c = m.StepsLeft
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	goto e
as:
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(bZ+base.I32_wrap_i64(ab)))) = 1819047278
	cx = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cx + 4
	goto d
C:
	if l1 == 2 {
		goto b
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+32))
	if t == 0 {
		goto f
	}
	bT = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Q = bT + base.I32_wrap_i64(t)
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(Q-1))))
	if bU&223 == 91 {
		goto f
	}
	cv = *(*int64)(unsafe.Add(a, uint32(b)+24))
	if uint64(cv) <= uint64(t) {
		goto at
	}
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = t + 1
	bW = 44
	*(*uint8)(unsafe.Add(a, uint32(Q))) = uint8(bW)
f:
	cw = *(*int64)(unsafe.Add(a, uint32(b)+24))
	ab = *(*int64)(unsafe.Add(a, uint32(b)+32))
	if uint64(ab+4) < uint64(cw) {
		goto as
	}
	m.StepsLeft = c - 1
	Fn16704(m, b+16, 8599186, 4)
	a = m.M
	c = m.StepsLeft
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	goto d
at:
	m.StepsLeft = c - 1
	Fn16729(m, b+16, 44)
	a = m.M
	c = m.StepsLeft
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	goto f
z:
	m.StepsLeft = c - 1
	Fn16729(m, b+16, 93)
	a = m.M
	c = m.StepsLeft
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	goto A
v:
	*(*int64)(unsafe.Add(a, uint32(p))) = ac - 1
	goto i
w:
	ca = *(*int32)(unsafe.Add(a, _consts[112]))
	m.StepsLeft = c - 1
	cb = m.T0[ca].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	c = m.StepsLeft
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	cd = 13710252
	ce = *(*int32)(unsafe.Add(a, _consts[116]))
	*(*int32)(unsafe.Add(a, _consts[116])) = ce - cb
	cf = 13710288
	cg = *(*int32)(unsafe.Add(a, _consts[117]))
	*(*int32)(unsafe.Add(a, _consts[117])) = cg - 1
	goto x
}
