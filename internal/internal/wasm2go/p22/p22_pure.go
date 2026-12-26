package p22

import (
	base "github.com/syumai/go-php/internal/internal/wasm2go/base"
	_ "github.com/syumai/go-php/internal/internal/wasm2go/p16"
	"unsafe"
)

func Fn344(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, c, e, i, j, s, t, u, v, w, x, y, k, z, A, d int32
	var h, f, B, C, l, n, D, E, o, p, q, F, G, r, H, I int32
	var J, K int32
	g = m.G0
	c = g + -64
	m.G0 = c
	e = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if e == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if i&512 != 0 {
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if w&33554431 != 0 {
		d = e
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = x + (y-32)&-16
	z = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if z != 0 {
		d = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 1
	A = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	d = A
a:
	h = int32(uint32(i&64) >> 6)
	f = 0
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if f == 8 {
		goto g
	}
	l = *(*int32)(unsafe.Add(a, uint32(f+d)))
	if l != 0 {
		goto h
	}
	o = h
i:
	h = o
	f = f + 4
	goto f
j:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = J
	m.StepsLeft = b - 1
	Fn4466(m, 64, 8566903, g+-32)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.G0 = c - -64
	m.StepsLeft = b
	return
e:
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	if j == -1 {
		d = e
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(s+(j-32)&-16)+8)))
	if t == 0 {
		goto k
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = u
	m.StepsLeft = b - 1
	Fn4466(m, 64, 8620885, g+-16)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	*(*int32)(unsafe.Add(a, uint32(l1))) = -1
	d = e
	goto a
b:
	m.StepsLeft = b
	return
l:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	q = 0
	if base.B2i32(p&512 == q)|base.B2i32(p&7168 == q) != 0 {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	if F != 0 {
		goto m
	}
	r = 8394763
n:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = H
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = r
	m.StepsLeft = b - 1
	Fn4466(m, 64, 8391526, g+-48)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	goto l
g:
	if h == 0 {
		goto o
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	m.StepsLeft = b - 1
	Fn4466(m, 64, 8513872, c)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	n = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if f|base.B2i32(n&4096 == 0) != 0 {
		goto d
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+5)))
	if D&2 != 0 {
		goto d
	}
	E = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if E != 0 {
		goto j
	}
d:
	o = base.B2i32(n&64 == 0) & h
	goto i
m:
	G = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if G != 0 {
		goto c
	}
	r = 8394772
	goto n
}
func Fn1205(m *base.Module, l0 int32, l1 int32) {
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
	aU = Fn710(m, aR, T, 8509528, c)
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
	a1 = Fn4505(m)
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
	bW = Fn4505(m)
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
	Fn721(m, h, 8434860, 2, bY)
	a = m.M
	b = m.StepsLeft
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	d6 = int64(*(*int32)(unsafe.Add(a, uint32(c)+164)))
	m.StepsLeft = b - 1
	b0 = Fn1107(m, 8631377, 13, d6, 0)
	a = m.M
	b = m.StepsLeft
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn725(m, h, 8551626, 4, b0)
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
	Fn721(m, h, 8422206, 6, b5)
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
	Fn723(m, h, 8408181, 5, base.B2i32(b9 != 0))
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
	Fn726(m, h, 8475731, 4, cb+cd)
	a = m.M
	b = m.StepsLeft
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	cf = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	cg = Fn4551(m, cf, h)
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
	Fn950(m, (aG-aI*aH)>>63+aI, c+152, an, ao)
	a = m.M
	b = m.StepsLeft
	aJ = 86400
	aK = base.I64_div_s(O, aJ)
	m.StepsLeft = b - 1
	Fn950(m, (O-aK*aJ)>>63+aK, c+144, an, ao)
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
	Fn950(m, (aM-aO*aN)>>63+aO, c+136, c+128, c+120)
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
	ei = Fn939(m, at, f)
	a = m.M
	b = m.StepsLeft
	ej = int64(*(*int32)(unsafe.Add(a, uint32(at)+16)))
	ek = *(*int64)(unsafe.Add(a, uint32(z)+8))
	Q = aP + ei + ej - ek
	au = *(*int32)(unsafe.Add(a, uint32(z)+36))
	m.StepsLeft = b - 1
	el = Fn939(m, au, f)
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
	Fn1133(m, aY)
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
	c0 = Fn4505(m)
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
	Fn721(m, k, 8434860, 2, c2)
	a = m.M
	b = m.StepsLeft
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	eb = int64(*(*int32)(unsafe.Add(a, uint32(c)+164)))
	m.StepsLeft = b - 1
	c4 = Fn1107(m, 8631377, 13, eb, 0)
	a = m.M
	b = m.StepsLeft
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn725(m, k, 8551626, 4, c4)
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
	Fn721(m, k, 8422206, 6, db)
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
	Fn723(m, k, 8408181, 5, base.B2i32(dh != 0))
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
	Fn726(m, k, 8475731, 4, dj+do)
	a = m.M
	b = m.StepsLeft
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	dq = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	dr = Fn4551(m, dq, k)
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
	Fn726(m, ah, 8475731, 4, cp+cq)
	a = m.M
	b = m.StepsLeft
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	cs = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	ct = Fn4551(m, cs, ah)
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
	cw = Fn4505(m)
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
	Fn721(m, j, 8434860, 2, cA)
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
	cE = Fn1107(m, 8631377, 13, ea, 0)
	a = m.M
	b = m.StepsLeft
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn725(m, j, 8551626, 4, cE)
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
	Fn721(m, j, 8422206, 6, cK)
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
	Fn723(m, j, 8408181, 5, base.B2i32(cP != 0))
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
	Fn726(m, j, 8475731, 4, cR+cV)
	a = m.M
	b = m.StepsLeft
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	cX = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	cY = Fn4551(m, cX, j)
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
	a3 = Fn4505(m)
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
	Fn721(m, u, 8434860, 2, a5)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	d2 = int64(*(*int32)(unsafe.Add(a, uint32(c)+164)))
	m.StepsLeft = b - 1
	a7 = Fn1107(m, 8631377, 13, d2, 0)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn725(m, u, 8551626, 4, a7)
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
	Fn721(m, u, 8422206, 6, bc)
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
	Fn723(m, u, 8408181, 5, base.B2i32(bg != 0))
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
	Fn721(m, ab, 8422206, 6, ci)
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
	Fn723(m, ab, 8408181, 5, base.B2i32(cm != 0))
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
	x = Fn948(m, aE, v)
	a = m.M
	b = m.StepsLeft
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	bF = Fn4505(m)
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
	Fn721(m, g, 8434860, 2, bH)
	a = m.M
	b = m.StepsLeft
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	d5 = int64(*(*int32)(unsafe.Add(a, uint32(c)+164)))
	m.StepsLeft = b - 1
	bJ = Fn1107(m, 8631377, 13, d5, 0)
	a = m.M
	b = m.StepsLeft
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn725(m, g, 8551626, 4, bJ)
	a = m.M
	b = m.StepsLeft
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	bM = *(*int32)(unsafe.Add(a, uint32(x)))
	m.StepsLeft = b - 1
	Fn721(m, g, 8422206, 6, bM)
	a = m.M
	b = m.StepsLeft
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	bO = *(*int32)(unsafe.Add(a, uint32(x)+8))
	m.StepsLeft = b - 1
	Fn723(m, g, 8408181, 5, base.B2i32(bO != 0))
	a = m.M
	b = m.StepsLeft
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(x)+12))
	m.StepsLeft = b - 1
	Fn726(m, g, 8475731, 4, bQ)
	a = m.M
	b = m.StepsLeft
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	bS = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	bT = Fn4551(m, bS, g)
	a = m.M
	b = m.StepsLeft
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn981(m, x)
	a = m.M
	b = m.StepsLeft
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	goto c
x:
	m.StepsLeft = b - 1
	bk = Fn4505(m)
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
	Fn721(m, w, 8434860, 2, bm)
	a = m.M
	b = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	d4 = int64(*(*int32)(unsafe.Add(a, uint32(c)+164)))
	m.StepsLeft = b - 1
	bo = Fn1107(m, 8631377, 13, d4, 0)
	a = m.M
	b = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn725(m, w, 8551626, 4, bo)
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
	Fn721(m, w, 8422206, 6, bt)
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
	Fn723(m, w, 8408181, 5, base.B2i32(by != 0))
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
	dC = Fn4505(m)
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
	Fn721(m, o, 8434860, 2, dE)
	a = m.M
	b = m.StepsLeft
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	eu = *(*int64)(unsafe.Add(a, uint32(K)))
	m.StepsLeft = b - 1
	dG = Fn1107(m, 8631377, 13, eu, 0)
	a = m.M
	b = m.StepsLeft
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn725(m, o, 8551626, 4, dG)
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
	Fn721(m, o, 8422206, 6, dM)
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
	Fn723(m, o, 8408181, 5, base.B2i32(dR != 0))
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
	Fn726(m, o, 8475731, 4, dT+dW)
	a = m.M
	b = m.StepsLeft
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	dY = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	dZ = Fn4551(m, dY, o)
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
func Fn1284(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	B = 12712168
q:
	aw = *(*int32)(unsafe.Add(a, uint32(B)))
	if aw == 0 {
		goto r
	}
s:
	if l4 != 0 {
		goto t
	}
	g = 12712160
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
	h = Fn849(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(h)+12))
	m.StepsLeft = b - 1
	b3 = Fn5011(m, c+24, u, 0)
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
	Fn4930(m, h)
	a = m.M
	b = m.StepsLeft
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
c:
	m.StepsLeft = b - 1
	i = Fn849(m, l2, l3)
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
	ca = Fn5011(m, c+16, I, 0)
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
	Fn4930(m, i)
	a = m.M
	b = m.StepsLeft
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
d:
	J = 0
	m.StepsLeft = b - 1
	j = Fn1275(m, l0, l1, J, 11, J, J, 1)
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
	ch = Fn5011(m, c+8, N, 0)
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
	Fn4930(m, j)
	a = m.M
	b = m.StepsLeft
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
e:
	O = 0
	m.StepsLeft = b - 1
	k = Fn1275(m, l2, l3, O, 11, O, O, 1)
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
	co = Fn5011(m, c, R, 0)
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
	Fn4930(m, k)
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
	cu = Fn5011(m, g, V, 0)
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
	cA = Fn5011(m, g, Y, 0)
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
	cG = Fn5011(m, g, ad, 0)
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
	f = 12712152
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
	cL = Fn5011(m, f, ag, 0)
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
	cR = Fn5011(m, f, ak, 0)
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
	cW = Fn5011(m, f, an, 0)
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
	c2 = Fn5011(m, f, ar, 0)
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
	c7 = Fn5011(m, f, au, 0)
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
	B = 12712032
	goto q
r:
	if l4 != 0 {
		goto a0
	}
	ax = 12712112
a1:
	base.MemoryFill(m, ax, int32(0), int32(88))
	*(*int32)(unsafe.Add(a, uint32(B))) = 1
	if l4 != 0 {
		goto a2
	}
	ay = 12712180
a3:
	*(*int32)(unsafe.Add(a, uint32(ay))) = l4
	goto s
a0:
	ax = 12711976
	goto a1
a2:
	ay = 12712044
	goto a3
t:
	g = 12712024
	goto u
v:
	e = 824
	goto w
x:
	aA = 828
	goto y
z:
	m.StepsLeft = b - 1
	bY = Fn5011(m, g, F, 0)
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
	Fn10608(m, h)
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
	Fn10608(m, i)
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
	Fn10608(m, j)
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
	Fn10608(m, k)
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
	f = 12712016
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
	Fn4930(m, q)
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
	Fn4930(m, r)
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
	Fn4930(m, s)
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
	Fn4930(m, t)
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
	av = Fn1319(m, 8469326, 12, 504, 0, 112)
	a = m.M
	b = m.StepsLeft
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = av
	m.StepsLeft = b - 1
	Fn1325(m, av, bV, 0)
	a = m.M
	b = m.StepsLeft
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	dq = Fn1320(m, av)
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
	Fn1304(m, z+12)
	a = m.M
	b = m.StepsLeft
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	goto o
	goto o
}
func Fn1578(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d5, g5, i, d6, g6, cx, g7, g8, d7, d8, g9, g, cy, ha, hb, d9 int32
	var ea, hc, d, cz, hd, he, eb, hf, hg, ec, ed, ee, hh, hi, cA, hj int32
	var aJ, hk, hl, hm, hn, ho, cB, aK, u, v, n, w, j, ef, eg, eh int32
	var ei, hp, o, ac, z, a8, hq, ej, a9, cC, ba, hr, ek, bb, cD, bc int32
	var hs, cE, bd, cF, be, ht, el, em, H, I, aL, en, hu, bf, cG, hv int32
	var eo, ep, eq, er, cH, es, cI, ad, ae, bg, et, hw, eu, ev, af, hx int32
	var cJ, cK, cL, ew, ex, ey, cM, ez, cN, hy, aM, bh, bi, cO, hz, eA int32
	var eB, J, aN, hA, hB, hC, hD, eC, ag, bj, hE, bk, cP, bl, hF, bm int32
	var cQ, bn, hG, eD, bo, cR, bp, hH, eE, K, L, aO, eF, hI, bq, cS int32
	var hJ, eG, eH, eI, eJ, cT, eK, cU, ah, ai, br, eL, hK, eM, eN, eO int32
	var cV, hL, hM, eP, hN, hO, hP, cW, hQ, hR, c, hS, eQ, aP, p, bs int32
	var eR, cX, hT, hU, hV, hW, hX, hY, hZ, h0, bt, aj, aQ, h1, eS, h2 int32
	var h3, h4, h5, bu, h6, eT, h, e, ak, A, bv, h7, eU, bw, cY, bx int32
	var h8, eV, by, cZ, bz, h9, c0, bA, c1, bB, ia, eW, eX, N, O, aR int32
	var eY, ib, bC, c2, ic, eZ, e0, e1, e2, c3, e3, c4, al, am, bD, e4 int32
	var id, e5, e6, e7, c5, e8, e9, fa, fb, fc, ie, q, an, B, bE, ig int32
	var fd, bF, c6, bG, ih, fe, bH, c7, bI, ii, c8, bJ, c9, bK, ij, ff int32
	var fg, P, Q, aS, fh, ik, bL, da, il, fi, fj, fk, fl, db, fm, dc int32
	var ao, ap, bM, fn, im, fo, fp, aq, in, dd, de, df, fq, fr, fs, dg int32
	var ft, dh, io, aT, bN, bO, di, ip, fu, fv, R, aU, iq, ir, is, it int32
	var fw, C, ar, fx, iu, iv, iw, ix, iy, dj, as, aV, iz, fy, iA, iB int32
	var iC, iD, bP, iE, fz, dk, iF, iG, iH, dl, aW, x, y, r, D, k int32
	var fA, fB, fC, fD, iI, s, at, E, bQ, iJ, fE, bR, dm, bS, iK, fF int32
	var bT, dn, bU, iL, do, bV, dp, bW, iM, fG, fH, S, T, aX, fI, iN int32
	var bX, dq, iO, fJ, fK, fL, fM, dr, fN, ds, au, av, bY, fO, iP, fP int32
	var fQ, aw, iQ, dt, du, dv, fR, fS, fT, dw, fU, dx, iR, aY, bZ, b0 int32
	var dy, iS, fV, fW, U, aZ, iT, iU, iV, iW, fX, ax, b1, iX, b2, dz int32
	var b3, iY, b4, dA, b5, iZ, fY, b6, dB, b7, i0, fZ, V, W, a0, f0 int32
	var i1, b8, dC, i2, f1, f2, f3, f4, dD, f5, dE, ay, az, b9, f6, i3 int32
	var f7, f8, f9, dF, dG, ga, i4, a1, gb, ca, dH, i5, gc, i6, i7, aA int32
	var gd, i8, f, ge, l, aB, F, cb, i9, gf, cc, dI, cd, ja, gg, ce int32
	var dJ, cf, jb, dK, cg, dL, ch, jc, gh, gi, X, Y, a2, gj, jd, ci int32
	var dM, je, gk, gl, gm, gn, dN, gp, dO, aC, aD, cj, gq, jf, gr, gs int32
	var gt, gu, gv, gw, gx, gy, jg, t, aE, G, ck, jh, gz, cl, dP, cm int32
	var ji, gA, cn, dQ, co, jj, dR, cp, dS, cq, jk, gB, gC, Z, aa, a3 int32
	var gD, jl, cr, dT, jm, gE, gF, gG, gH, dU, gI, dV, aF, aG, cs, gJ int32
	var jn, gK, gL, aH, jo, dW, dX, dY, gM, gN, gO, dZ, gP, d0, jp, a4 int32
	var ct, cu, d1, jq, gQ, gR, ab, a5, jr, js, jt, ju, gS, a6, d2, d3 int32
	var jv, gT, jw, jx, gU, cv, aI, a7, jy, gV, jz, jA, jB, jC, cw, jD int32
	var gW, jE, jF, jG, d4, jH, jI, jJ, jK, gX, gY, jL, jM, gZ, g0, g1 int32
	var g2, g3, g4, jN int32
	_, _, _, _ = hm, hO, jF, jL
	d5 = 0
	g5 = m.G0
	i = g5 - 32
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = 2147483647
	d6 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if d6&-2 != 2 {
		goto ad
	}
	cx = l0 + 48
	g7 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if g7 == 6 {
		goto ae
	}
	d7 = 1
	m.StepsLeft = b - 1
	d8 = Fn689(m, cx, d7)
	a = m.M
	b = m.StepsLeft
	g9 = m.ExcPending
	if g9 != 0 {
		goto a
	}
	if d8 == 0 {
		gZ = d7
		g0 = cx
		goto G
	}
	g = d8
af:
	cy = l0 - -64
	ha = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if ha == 6 {
		goto ag
	}
	d9 = 2
	m.StepsLeft = b - 1
	ea = Fn689(m, cy, d9)
	a = m.M
	b = m.StepsLeft
	hc = m.ExcPending
	if hc != 0 {
		goto a
	}
	if ea == 0 {
		gZ = d9
		g0 = cy
		goto G
	}
	d = ea
ah:
	if d6 == 2 {
		goto x
	}
	cz = l0 + 80
	hd = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if hd == 4 {
		goto ai
	}
	eb = 3
	m.StepsLeft = b - 1
	hf = Fn696(m, cz, i+28, eb)
	a = m.M
	b = m.StepsLeft
	hg = m.ExcPending
	if hg != 0 {
		goto a
	}
	if hf != 0 {
		goto x
	}
	ec = eb
	ed = cz
	ee = 9
aj:
	g1 = ee
	g2 = ec
	g3 = ed
	g4 = 0
ak:
	m.StepsLeft = b - 1
	Fn672(m, g1, g2, 0, g4, g3)
	a = m.M
	b = m.StepsLeft
	jN = m.ExcPending
	if jN != 0 {
		goto a
	}
c:
	m.G0 = i + 32
	m.StepsLeft = b
	return
G:
	g1 = 9
	g2 = gZ
	g3 = g0
	g4 = 4
	goto ak
x:
	hh = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if hh == 0 {
		goto al
	}
	m.StepsLeft = b - 1
	cA = Fn4505(m)
	a = m.M
	b = m.StepsLeft
	hj = m.ExcPending
	if hj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = cA
	aJ = *(*int32)(unsafe.Add(a, uint32(i)+28))
	hk = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if hk == 0 {
		goto am
	}
	if 2 <= aJ {
		goto an
	}
	if aJ < 0 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = d
	jI = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if jI&64 != 0 {
		goto ap
	}
	jJ = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = jJ + 1
	jK = *(*int32)(unsafe.Add(a, uint32(l1)))
	gX = jK
	gY = 262
aq:
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = gY
	m.StepsLeft = b - 1
	jL = Fn4550(m, gX, 0, i+8)
	a = m.M
	b = m.StepsLeft
	jM = m.ExcPending
	if jM != 0 {
		goto a
	}
	goto c
ad:
	m.StepsLeft = b - 1
	Fn671(m, 2, 3)
	a = m.M
	b = m.StepsLeft
	g6 = m.ExcPending
	if g6 == 0 {
		ec = d5
		ed = d5
		ee = 1
		goto aj
	}
a:
	m.StepsLeft = b
	return
ae:
	g8 = *(*int32)(unsafe.Add(a, uint32(cx)))
	g = g8
	goto af
ag:
	hb = *(*int32)(unsafe.Add(a, uint32(cy)))
	d = hb
	goto ah
ai:
	he = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = he
	goto x
al:
	m.StepsLeft = b - 1
	Fn679(m, 1, 8438559, 0)
	a = m.M
	b = m.StepsLeft
	hi = m.ExcPending
	if hi != 0 {
		goto a
	}
	goto c
am:
	if aJ < 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = 6
	hl = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = hl
	m.StepsLeft = b - 1
	hm = Fn4550(m, cA, 0, i+8)
	a = m.M
	b = m.StepsLeft
	hn = m.ExcPending
	if hn != 0 {
		goto a
	}
	goto c
an:
	ho = m.G0
	cB = 16
	aK = ho - cB
	m.G0 = aK
	u = g + cB
	v = d + cB
	n = *(*int32)(unsafe.Add(a, uint32(d)+12))
	w = v + n
	j = *(*int32)(unsafe.Add(a, uint32(g)+12))
	switch j {
	case 0:
		cW = v
		goto y
	case 1:
		goto ar
	default:
	}
	if uint32(n) < uint32(j) {
		goto m
	}
	if base.B2i32(8 < uint32(j))&base.B2i32(1024 <= uint32(n)) == 0 {
		goto as
	}
	hy = m.G0
	aM = hy - 1024
	m.G0 = aM
	if uint32(w-v) <= uint32(j-1) {
		goto z
	}
	bh = 0
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bh == 1024 {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(bh+aM))) = j + 1
	bh = bh + 4
	goto at
A:
	m.G0 = aK + 16
	goto c
y:
	hQ = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	Fn4514(m, hQ)
	a = m.M
	b = m.StepsLeft
	hR = m.ExcPending
	if hR != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	hS = *(*int32)(unsafe.Add(a, uint32(c)+16))
	eQ = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aP = v
	p = eQ
	bs = cW
	eR = hS + eQ<<4
	cX = aJ
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hT = *(*int32)(unsafe.Add(a, _consts[1]))
	if hT != 0 {
		goto aw
	}
	hW = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if uint32(hW) <= uint32(p) {
		goto ax
	}
	bt = eR
ay:
	aj = bs - aP
	if 2 <= uint32(aj) {
		goto az
	}
	if aP == bs {
		goto aA
	}
	h4 = int32(*(*uint8)(unsafe.Add(a, uint32(aP))))
	h5 = *(*int32)(unsafe.Add(a, uint32(h4<<2)+uint32(_consts[11])))
	bu = h5
H:
	*(*int32)(unsafe.Add(a, uint32(bt))) = bu
	h6 = *(*int32)(unsafe.Add(a, uint32(bu)+4))
	if h6&64 != 0 {
		goto aB
	}
	eT = 262
aC:
	*(*int32)(unsafe.Add(a, uint32(bt)+8)) = eT
	h = *(*int32)(unsafe.Add(a, uint32(g)+12))
	e = bs + h
	switch h {
	case 0:
		C = e
		goto b
	case 1:
		goto aD
	default:
	}
	c5 = 0
	e8 = w - e
	if uint32(e8) < uint32(h) {
		C = c5
		goto b
	}
	if base.B2i32(1023 < uint32(e8))&base.B2i32(9 <= uint32(h)) == 0 {
		goto aE
	}
	io = m.G0
	aT = io - 1024
	m.G0 = aT
	if uint32(w-e) <= uint32(h-1) {
		goto B
	}
	bN = 0
aF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bN == 1024 {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(bN+aT))) = h + 1
	bN = bN + 4
	goto aF
m:
	*(*int32)(unsafe.Add(a, uint32(aK))) = d
	hL = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if hL&64 != 0 {
		goto aH
	}
	hM = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = hM + 1
	eP = 262
aI:
	*(*int32)(unsafe.Add(a, uint32(aK)+8)) = eP
	hN = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	hO = Fn4552(m, hN, aK)
	a = m.M
	b = m.StepsLeft
	hP = m.ExcPending
	if hP != 0 {
		goto a
	}
	goto A
I:
	if cV != 0 {
		cW = cV
		goto y
	}
	goto m
ar:
	ag = int32(*(*int8)(unsafe.Add(a, uint32(u))))
	bj = 0
	if base.B2i32(v&3 == bj)|base.B2i32(n == bj) == bj {
		goto aJ
	}
	K = v
	L = n
	aO = base.B2i32(n != bj)
n:
	if aO == 0 {
		goto J
	}
	eF = ag & 255
	hI = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if base.B2i32(eF == hI)|base.B2i32(uint32(L) < 4) == 0 {
		goto aK
	}
	eK = K
	cU = L
aL:
	if cU == 0 {
		goto J
	}
	ah = eK
	ai = cU
d:
	br = ah
	eL = ai
aM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hK = int32(*(*uint8)(unsafe.Add(a, uint32(br))))
	if ag&255 == hK {
		goto aN
	}
	eM = 1
	eN = eL - eM
	if eN != 0 {
		br = br + eM
		eL = eN
		goto aM
	}
J:
	eO = 0
aO:
	cV = eO
	goto I
as:
	ef = j - 2
	eg = w - j
	eh = 1
	ei = j - eh
	hp = int32(*(*uint8)(unsafe.Add(a, uint32(u+ei))))
	o = v
aP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(eg) < uint32(o) {
		goto m
	}
	ac = int32(*(*int8)(unsafe.Add(a, uint32(u))))
	z = eg + eh - o
	a8 = 0
	if base.B2i32(o&3 == a8)|base.B2i32(z == a8) == a8 {
		goto aQ
	}
	H = o
	I = z
	aL = base.B2i32(z != a8)
o:
	if aL == 0 {
		goto K
	}
	en = ac & 255
	hu = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if base.B2i32(en == hu)|base.B2i32(uint32(I) < 4) == 0 {
		goto aR
	}
	es = H
	cI = I
aS:
	if cI == 0 {
		goto K
	}
	ad = es
	ae = cI
e:
	bg = ad
	et = ae
aT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hw = int32(*(*uint8)(unsafe.Add(a, uint32(bg))))
	if ac&255 == hw {
		goto aU
	}
	eu = 1
	ev = et - eu
	if ev != 0 {
		bg = bg + eu
		et = ev
		goto aT
	}
K:
	af = 0
aV:
	if af == 0 {
		goto m
	}
	hx = int32(*(*uint8)(unsafe.Add(a, uint32(af+ei))))
	if hx == hp {
		goto aW
	}
aX:
	o = af + 1
	goto aP
aQ:
	hq = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if hq == ac&255 {
		goto aY
	}
	ej = 1
	a9 = z - ej
	cC = 0
	ba = o + ej
	if base.B2i32(ba&3 == cC)|base.B2i32(a9 == cC) != 0 {
		H = ba
		I = a9
		aL = base.B2i32(a9 != cC)
		goto o
	}
	hr = int32(*(*uint8)(unsafe.Add(a, uint32(ba))))
	if hr == ac&255 {
		ad = ba
		ae = a9
		goto e
	}
	ek = 2
	bb = z - ek
	cD = 0
	bc = o + ek
	if base.B2i32(bc&3 == cD)|base.B2i32(bb == cD) != 0 {
		H = bc
		I = bb
		aL = base.B2i32(bb != cD)
		goto o
	}
	hs = int32(*(*uint8)(unsafe.Add(a, uint32(bc))))
	if hs == ac&255 {
		ad = bc
		ae = bb
		goto e
	}
	cE = 3
	bd = z - cE
	cF = 0
	be = o + cE
	if base.B2i32(be&cE == cF)|base.B2i32(bd == cF) != 0 {
		H = be
		I = bd
		aL = base.B2i32(bd != cF)
		goto o
	}
	ht = int32(*(*uint8)(unsafe.Add(a, uint32(be))))
	if ht == ac&255 {
		ad = be
		ae = bd
		goto e
	}
	el = 4
	em = z - el
	H = o + el
	I = em
	aL = base.B2i32(em != 0)
	goto o
aY:
	ad = o
	ae = z
	goto e
aR:
	bf = H
	cG = I
aZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hv = *(*int32)(unsafe.Add(a, uint32(bf)))
	eo = hv ^ en*16843009
	ep = -2139062144
	if (16843008-eo|eo)&ep != ep {
		ad = bf
		ae = cG
		goto e
	}
	eq = 4
	er = bf + eq
	cH = cG - eq
	if 3 < uint32(cH) {
		bf = er
		cG = cH
		goto aZ
	}
	es = er
	cI = cH
	goto aS
aU:
	af = bg
	goto aV
aW:
	cJ = 0
	if ef == cJ {
		cN = cJ
		goto L
	}
	cK = g + 17
	cL = af + 1
	ew = ef
a0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(cK))))
	ey = int32(*(*uint8)(unsafe.Add(a, uint32(cL))))
	if ex == ey {
		goto a1
	}
	cN = ex - ey
L:
	if cN == 0 {
		cW = af
		goto y
	}
	goto aX
a1:
	cM = 1
	ez = ew - cM
	if ez != 0 {
		cK = cK + cM
		cL = cL + cM
		ew = ez
		goto a0
	}
	cN = cJ
	goto L
a2:
	cV = eC
	goto I
M:
	m.G0 = aM + 1024
	goto a2
z:
	eC = 0
	goto M
au:
	bi = j
	cO = u
a3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bi != 0 {
		goto a4
	}
	eB = w - j
	J = v
a5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(eB) < uint32(J) {
		goto z
	}
	aN = 0
a6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if j == aN {
		eC = J
		goto M
	}
	hA = int32(*(*uint8)(unsafe.Add(a, uint32(u+aN))))
	hB = int32(*(*uint8)(unsafe.Add(a, uint32(J+aN))))
	if hA == hB {
		aN = aN + 1
		goto a6
	}
	if J == eB {
		goto z
	}
	hC = int32(*(*uint8)(unsafe.Add(a, uint32(J+j))))
	hD = *(*int32)(unsafe.Add(a, uint32(aM+hC<<2)))
	J = J + hD
	goto a5
a4:
	hz = int32(*(*uint8)(unsafe.Add(a, uint32(cO))))
	*(*int32)(unsafe.Add(a, uint32(aM+hz<<2))) = bi
	eA = 1
	bi = bi - eA
	cO = cO + eA
	goto a3
aJ:
	hE = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if hE == ag&255 {
		goto a7
	}
	bk = n - 1
	cP = 0
	bl = d + 17
	if base.B2i32(bl&3 == cP)|base.B2i32(bk == cP) != 0 {
		K = bl
		L = bk
		aO = base.B2i32(bk != cP)
		goto n
	}
	hF = int32(*(*uint8)(unsafe.Add(a, uint32(bl))))
	if hF == ag&255 {
		ah = bl
		ai = bk
		goto d
	}
	bm = n - 2
	cQ = 0
	bn = d + 18
	if base.B2i32(bn&3 == cQ)|base.B2i32(bm == cQ) != 0 {
		K = bn
		L = bm
		aO = base.B2i32(bm != cQ)
		goto n
	}
	hG = int32(*(*uint8)(unsafe.Add(a, uint32(bn))))
	if hG == ag&255 {
		ah = bn
		ai = bm
		goto d
	}
	eD = 3
	bo = n - eD
	cR = 0
	bp = d + 19
	if base.B2i32(bp&eD == cR)|base.B2i32(bo == cR) != 0 {
		K = bp
		L = bo
		aO = base.B2i32(bo != cR)
		goto n
	}
	hH = int32(*(*uint8)(unsafe.Add(a, uint32(bp))))
	if hH == ag&255 {
		ah = bp
		ai = bo
		goto d
	}
	eE = n - 4
	K = d + 20
	L = eE
	aO = base.B2i32(eE != 0)
	goto n
a7:
	ah = v
	ai = n
	goto d
aK:
	bq = K
	cS = L
a8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(bq)))
	eG = hJ ^ eF*16843009
	eH = -2139062144
	if (16843008-eG|eG)&eH != eH {
		ah = bq
		ai = cS
		goto d
	}
	eI = 4
	eJ = bq + eI
	cT = cS - eI
	if 3 < uint32(cT) {
		bq = eJ
		cS = cT
		goto a8
	}
	eK = eJ
	cU = cT
	goto aL
aN:
	eO = br
	goto aO
aH:
	eP = 6
	goto aI
a9:
	iu = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if uint32(iu) <= uint32(ar) {
		goto ba
	}
	dj = fx
bb:
	as = w - e
	if 2 <= uint32(as) {
		goto bc
	}
	if e == w {
		goto bd
	}
	iC = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	iD = *(*int32)(unsafe.Add(a, uint32(iC<<2)+uint32(_consts[11])))
	bP = iD
N:
	*(*int32)(unsafe.Add(a, uint32(dj))) = bP
	iE = *(*int32)(unsafe.Add(a, uint32(bP)+4))
	if iE&64 != 0 {
		goto be
	}
	fz = 262
bf:
	*(*int32)(unsafe.Add(a, uint32(dj)+8)) = fz
	dk = p + 2
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = dk
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
	iF = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = dk
	iG = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = iG + (dk - iF)
	goto A
aw:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
	hU = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = p
	hV = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = hV + (p - hU)
	goto A
ax:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = p
	hX = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = p
	hY = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = hY + (p - hX)
	m.StepsLeft = b - 1
	Fn4512(m, c)
	a = m.M
	b = m.StepsLeft
	hZ = m.ExcPending
	if hZ != 0 {
		goto a
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bt = h0 + p<<4
	goto ay
az:
	m.StepsLeft = b - 1
	aQ = Fn4981(m, aj, 1, 24)
	a = m.M
	b = m.StepsLeft
	h1 = m.ExcPending
	if h1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aQ)+12)) = aj
	*(*int32)(unsafe.Add(a, uint32(aQ)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(aQ))) = 94489280513
	eS = aQ + 16
	if aj != 0 {
		goto bg
	}
bh:
	h2 = 0
	*(*uint8)(unsafe.Add(a, uint32(aj+eS))) = uint8(h2)
	bu = aQ
	goto H
bg:
	base.MemoryCopy(m, eS, aP, aj)
	goto bh
aA:
	h3 = *(*int32)(unsafe.Add(a, _consts[10]))
	bu = h3
	goto H
aB:
	eT = 6
	goto aC
b:
	ar = p + 1
	fx = bt + 16
	if C != 0 {
		goto bi
	}
bj:
	goto a9
aD:
	ak = int32(*(*int8)(unsafe.Add(a, uint32(u))))
	A = w - e
	bv = 0
	if base.B2i32(e&3 == bv)|base.B2i32(A == bv) == bv {
		goto bk
	}
	N = e
	O = A
	aR = base.B2i32(A != bv)
p:
	if aR == 0 {
		goto O
	}
	eY = ak & 255
	ib = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if base.B2i32(eY == ib)|base.B2i32(uint32(O) < 4) == 0 {
		goto bl
	}
	e3 = N
	c4 = O
bm:
	if c4 == 0 {
		goto O
	}
	al = e3
	am = c4
f:
	bD = al
	e4 = am
bn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	id = int32(*(*uint8)(unsafe.Add(a, uint32(bD))))
	if ak&255 == id {
		goto bo
	}
	e5 = 1
	e6 = e4 - e5
	if e6 != 0 {
		bD = bD + e5
		e4 = e6
		goto bn
	}
O:
	e7 = 0
bp:
	C = e7
	goto b
bk:
	h7 = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if h7 == ak&255 {
		goto bq
	}
	eU = 1
	bw = A - eU
	cY = 0
	bx = e + eU
	if base.B2i32(bx&3 == cY)|base.B2i32(bw == cY) != 0 {
		N = bx
		O = bw
		aR = base.B2i32(bw != cY)
		goto p
	}
	h8 = int32(*(*uint8)(unsafe.Add(a, uint32(bx))))
	if h8 == ak&255 {
		al = bx
		am = bw
		goto f
	}
	eV = 2
	by = A - eV
	cZ = 0
	bz = e + eV
	if base.B2i32(bz&3 == cZ)|base.B2i32(by == cZ) != 0 {
		N = bz
		O = by
		aR = base.B2i32(by != cZ)
		goto p
	}
	h9 = int32(*(*uint8)(unsafe.Add(a, uint32(bz))))
	if h9 == ak&255 {
		al = bz
		am = by
		goto f
	}
	c0 = 3
	bA = A - c0
	c1 = 0
	bB = e + c0
	if base.B2i32(bB&c0 == c1)|base.B2i32(bA == c1) != 0 {
		N = bB
		O = bA
		aR = base.B2i32(bA != c1)
		goto p
	}
	ia = int32(*(*uint8)(unsafe.Add(a, uint32(bB))))
	if ia == ak&255 {
		al = bB
		am = bA
		goto f
	}
	eW = 4
	eX = A - eW
	N = e + eW
	O = eX
	aR = base.B2i32(eX != 0)
	goto p
bq:
	al = e
	am = A
	goto f
bl:
	bC = N
	c2 = O
br:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ic = *(*int32)(unsafe.Add(a, uint32(bC)))
	eZ = ic ^ eY*16843009
	e0 = -2139062144
	if (16843008-eZ|eZ)&e0 != e0 {
		al = bC
		am = c2
		goto f
	}
	e1 = 4
	e2 = bC + e1
	c3 = c2 - e1
	if 3 < uint32(c3) {
		bC = e2
		c2 = c3
		goto br
	}
	e3 = e2
	c4 = c3
	goto bm
bo:
	e7 = bD
	goto bp
aE:
	e9 = h - 2
	fa = w - h
	fb = 1
	fc = h - fb
	ie = int32(*(*uint8)(unsafe.Add(a, uint32(u+fc))))
	q = e
bs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(fa) < uint32(q) {
		C = c5
		goto b
	}
	an = int32(*(*int8)(unsafe.Add(a, uint32(u))))
	B = fa + fb - q
	bE = 0
	if base.B2i32(q&3 == bE)|base.B2i32(B == bE) == bE {
		goto bt
	}
	P = q
	Q = B
	aS = base.B2i32(B != bE)
q:
	if aS == 0 {
		goto P
	}
	fh = an & 255
	ik = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if base.B2i32(fh == ik)|base.B2i32(uint32(Q) < 4) == 0 {
		goto bu
	}
	fm = P
	dc = Q
bv:
	if dc == 0 {
		goto P
	}
	ao = fm
	ap = dc
g:
	bM = ao
	fn = ap
bw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	im = int32(*(*uint8)(unsafe.Add(a, uint32(bM))))
	if an&255 == im {
		goto bx
	}
	fo = 1
	fp = fn - fo
	if fp != 0 {
		bM = bM + fo
		fn = fp
		goto bw
	}
P:
	aq = 0
by:
	if aq == 0 {
		C = c5
		goto b
	}
	in = int32(*(*uint8)(unsafe.Add(a, uint32(aq+fc))))
	if ie != in {
		goto Q
	}
	dd = 0
	if e9 == dd {
		dh = dd
		goto R
	}
	de = g + 17
	df = aq + 1
	fq = e9
bz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fr = int32(*(*uint8)(unsafe.Add(a, uint32(de))))
	fs = int32(*(*uint8)(unsafe.Add(a, uint32(df))))
	if fr == fs {
		goto bA
	}
	dh = fr - fs
R:
	if dh != 0 {
		goto Q
	}
	C = aq
	goto b
bt:
	ig = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if ig == an&255 {
		goto bB
	}
	fd = 1
	bF = B - fd
	c6 = 0
	bG = q + fd
	if base.B2i32(bG&3 == c6)|base.B2i32(bF == c6) != 0 {
		P = bG
		Q = bF
		aS = base.B2i32(bF != c6)
		goto q
	}
	ih = int32(*(*uint8)(unsafe.Add(a, uint32(bG))))
	if ih == an&255 {
		ao = bG
		ap = bF
		goto g
	}
	fe = 2
	bH = B - fe
	c7 = 0
	bI = q + fe
	if base.B2i32(bI&3 == c7)|base.B2i32(bH == c7) != 0 {
		P = bI
		Q = bH
		aS = base.B2i32(bH != c7)
		goto q
	}
	ii = int32(*(*uint8)(unsafe.Add(a, uint32(bI))))
	if ii == an&255 {
		ao = bI
		ap = bH
		goto g
	}
	c8 = 3
	bJ = B - c8
	c9 = 0
	bK = q + c8
	if base.B2i32(bK&c8 == c9)|base.B2i32(bJ == c9) != 0 {
		P = bK
		Q = bJ
		aS = base.B2i32(bJ != c9)
		goto q
	}
	ij = int32(*(*uint8)(unsafe.Add(a, uint32(bK))))
	if ij == an&255 {
		ao = bK
		ap = bJ
		goto g
	}
	ff = 4
	fg = B - ff
	P = q + ff
	Q = fg
	aS = base.B2i32(fg != 0)
	goto q
bB:
	ao = q
	ap = B
	goto g
bu:
	bL = P
	da = Q
bC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	il = *(*int32)(unsafe.Add(a, uint32(bL)))
	fi = il ^ fh*16843009
	fj = -2139062144
	if (16843008-fi|fi)&fj != fj {
		ao = bL
		ap = da
		goto g
	}
	fk = 4
	fl = bL + fk
	db = da - fk
	if 3 < uint32(db) {
		bL = fl
		da = db
		goto bC
	}
	fm = fl
	dc = db
	goto bv
bx:
	aq = bM
	goto by
Q:
	q = aq + 1
	goto bs
bA:
	dg = 1
	ft = fq - dg
	if ft != 0 {
		de = de + dg
		df = df + dg
		fq = ft
		goto bz
	}
	dh = dd
	goto R
bD:
	C = fw
	goto b
S:
	m.G0 = aT + 1024
	goto bD
B:
	fw = 0
	goto S
aG:
	bO = h
	di = u
bE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bO != 0 {
		goto bF
	}
	fv = w - h
	R = e
bG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(fv) < uint32(R) {
		goto B
	}
	aU = 0
bH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if h == aU {
		fw = R
		goto S
	}
	iq = int32(*(*uint8)(unsafe.Add(a, uint32(u+aU))))
	ir = int32(*(*uint8)(unsafe.Add(a, uint32(R+aU))))
	if iq == ir {
		aU = aU + 1
		goto bH
	}
	if R == fv {
		goto B
	}
	is = int32(*(*uint8)(unsafe.Add(a, uint32(R+h))))
	it = *(*int32)(unsafe.Add(a, uint32(aT+is<<2)))
	R = R + it
	goto bG
bF:
	ip = int32(*(*uint8)(unsafe.Add(a, uint32(di))))
	*(*int32)(unsafe.Add(a, uint32(aT+ip<<2))) = bO
	fu = 1
	bO = bO - fu
	di = di + fu
	goto bE
bi:
	if 2 < cX {
		aP = e
		p = ar
		bs = C
		eR = fx
		cX = cX - 1
		goto av
	}
	goto bj
ba:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = ar
	iv = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ar
	iw = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = iw + (ar - iv)
	m.StepsLeft = b - 1
	Fn4512(m, c)
	a = m.M
	b = m.StepsLeft
	ix = m.ExcPending
	if ix != 0 {
		goto a
	}
	iy = *(*int32)(unsafe.Add(a, uint32(c)+16))
	dj = iy + ar<<4
	goto bb
bc:
	m.StepsLeft = b - 1
	aV = Fn4981(m, as, 1, 24)
	a = m.M
	b = m.StepsLeft
	iz = m.ExcPending
	if iz != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aV)+12)) = as
	*(*int32)(unsafe.Add(a, uint32(aV)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(aV))) = 94489280513
	fy = aV + 16
	if as != 0 {
		goto bI
	}
bJ:
	iA = 0
	*(*uint8)(unsafe.Add(a, uint32(as+fy))) = uint8(iA)
	bP = aV
	goto N
bI:
	base.MemoryCopy(m, fy, e, as)
	goto bJ
bd:
	iB = *(*int32)(unsafe.Add(a, _consts[10]))
	bP = iB
	goto N
be:
	fz = 6
	goto bf
ao:
	iH = m.G0
	dl = 16
	aW = iH - dl
	m.G0 = aW
	x = g + dl
	y = d + dl
	r = *(*int32)(unsafe.Add(a, uint32(d)+12))
	D = y + r
	k = *(*int32)(unsafe.Add(a, uint32(g)+12))
	switch k {
	case 0:
		dG = y
		goto C
	case 1:
		goto bK
	default:
	}
	if uint32(r) < uint32(k) {
		goto h
	}
	if base.B2i32(8 < uint32(k))&base.B2i32(1024 <= uint32(r)) == 0 {
		goto bL
	}
	iR = m.G0
	aY = iR - 1024
	m.G0 = aY
	if uint32(D-y) <= uint32(k-1) {
		goto D
	}
	bZ = 0
bM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bZ == 1024 {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(bZ+aY))) = k + 1
	bZ = bZ + 4
	goto bM
h:
	m.G0 = aW + 16
	goto c
C:
	m.StepsLeft = b - 1
	ga = Fn4966(m)
	a = m.M
	b = m.StepsLeft
	i4 = m.ExcPending
	if i4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(ga))) = y
	a1 = 1
	gb = dG
	ca = ga
	dH = 64
bO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i5 = *(*int32)(unsafe.Add(a, _consts[1]))
	if i5 != 0 {
		d4 = ca
		goto E
	}
	if uint32(dH) <= uint32(a1) {
		goto bP
	}
	aA = ca
	gd = dH
bQ:
	i8 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	f = gb + i8
	*(*int32)(unsafe.Add(a, uint32(aA+a1<<2))) = f
	ge = a1 + 1
	l = *(*int32)(unsafe.Add(a, uint32(g)+12))
	switch l {
	case 0:
		a6 = f
		goto r
	case 1:
		goto bR
	default:
	}
	gu = D - f
	if uint32(gu) < uint32(l) {
		goto s
	}
	if base.B2i32(1023 < uint32(gu))&base.B2i32(9 <= uint32(l)) == 0 {
		goto bS
	}
	jp = m.G0
	a4 = jp - 1024
	m.G0 = a4
	if uint32(D-f) <= uint32(l-1) {
		goto F
	}
	ct = 0
bT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ct == 1024 {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(ct+a4))) = l + 1
	ct = ct + 4
	goto bT
T:
	if dF == 0 {
		goto h
	}
	dG = dF
	goto C
bK:
	ax = int32(*(*int8)(unsafe.Add(a, uint32(x))))
	b1 = 0
	if base.B2i32(y&3 == b1)|base.B2i32(r == b1) == b1 {
		goto bV
	}
	V = y
	W = r
	a0 = base.B2i32(r != b1)
t:
	if a0 == 0 {
		goto U
	}
	f0 = ax & 255
	i1 = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if base.B2i32(f0 == i1)|base.B2i32(uint32(W) < 4) == 0 {
		goto bW
	}
	f5 = V
	dE = W
bX:
	if dE == 0 {
		goto U
	}
	ay = f5
	az = dE
i:
	b9 = ay
	f6 = az
bY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i3 = int32(*(*uint8)(unsafe.Add(a, uint32(b9))))
	if ax&255 == i3 {
		goto bZ
	}
	f7 = 1
	f8 = f6 - f7
	if f8 != 0 {
		b9 = b9 + f7
		f6 = f8
		goto bY
	}
U:
	f9 = 0
b0:
	dF = f9
	goto T
bL:
	fA = k - 2
	fB = D - k
	fC = 1
	fD = k - fC
	iI = int32(*(*uint8)(unsafe.Add(a, uint32(x+fD))))
	s = y
b1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(fB) < uint32(s) {
		goto h
	}
	at = int32(*(*int8)(unsafe.Add(a, uint32(x))))
	E = fB + fC - s
	bQ = 0
	if base.B2i32(s&3 == bQ)|base.B2i32(E == bQ) == bQ {
		goto b2
	}
	S = s
	T = E
	aX = base.B2i32(E != bQ)
u:
	if aX == 0 {
		goto V
	}
	fI = at & 255
	iN = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if base.B2i32(fI == iN)|base.B2i32(uint32(T) < 4) == 0 {
		goto b3
	}
	fN = S
	ds = T
b4:
	if ds == 0 {
		goto V
	}
	au = fN
	av = ds
j:
	bY = au
	fO = av
b5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iP = int32(*(*uint8)(unsafe.Add(a, uint32(bY))))
	if at&255 == iP {
		goto b6
	}
	fP = 1
	fQ = fO - fP
	if fQ != 0 {
		bY = bY + fP
		fO = fQ
		goto b5
	}
V:
	aw = 0
b7:
	if aw == 0 {
		goto h
	}
	iQ = int32(*(*uint8)(unsafe.Add(a, uint32(aw+fD))))
	if iQ == iI {
		goto b8
	}
b9:
	s = aw + 1
	goto b1
b2:
	iJ = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if iJ == at&255 {
		goto ca
	}
	fE = 1
	bR = E - fE
	dm = 0
	bS = s + fE
	if base.B2i32(bS&3 == dm)|base.B2i32(bR == dm) != 0 {
		S = bS
		T = bR
		aX = base.B2i32(bR != dm)
		goto u
	}
	iK = int32(*(*uint8)(unsafe.Add(a, uint32(bS))))
	if iK == at&255 {
		au = bS
		av = bR
		goto j
	}
	fF = 2
	bT = E - fF
	dn = 0
	bU = s + fF
	if base.B2i32(bU&3 == dn)|base.B2i32(bT == dn) != 0 {
		S = bU
		T = bT
		aX = base.B2i32(bT != dn)
		goto u
	}
	iL = int32(*(*uint8)(unsafe.Add(a, uint32(bU))))
	if iL == at&255 {
		au = bU
		av = bT
		goto j
	}
	do = 3
	bV = E - do
	dp = 0
	bW = s + do
	if base.B2i32(bW&do == dp)|base.B2i32(bV == dp) != 0 {
		S = bW
		T = bV
		aX = base.B2i32(bV != dp)
		goto u
	}
	iM = int32(*(*uint8)(unsafe.Add(a, uint32(bW))))
	if iM == at&255 {
		au = bW
		av = bV
		goto j
	}
	fG = 4
	fH = E - fG
	S = s + fG
	T = fH
	aX = base.B2i32(fH != 0)
	goto u
ca:
	au = s
	av = E
	goto j
b3:
	bX = S
	dq = T
cb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iO = *(*int32)(unsafe.Add(a, uint32(bX)))
	fJ = iO ^ fI*16843009
	fK = -2139062144
	if (16843008-fJ|fJ)&fK != fK {
		au = bX
		av = dq
		goto j
	}
	fL = 4
	fM = bX + fL
	dr = dq - fL
	if 3 < uint32(dr) {
		bX = fM
		dq = dr
		goto cb
	}
	fN = fM
	ds = dr
	goto b4
b6:
	aw = bY
	goto b7
b8:
	dt = 0
	if fA == dt {
		dx = dt
		goto W
	}
	du = g + 17
	dv = aw + 1
	fR = fA
cc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fS = int32(*(*uint8)(unsafe.Add(a, uint32(du))))
	fT = int32(*(*uint8)(unsafe.Add(a, uint32(dv))))
	if fS == fT {
		goto cd
	}
	dx = fS - fT
W:
	if dx == 0 {
		dG = aw
		goto C
	}
	goto b9
cd:
	dw = 1
	fU = fR - dw
	if fU != 0 {
		du = du + dw
		dv = dv + dw
		fR = fU
		goto cc
	}
	dx = dt
	goto W
ce:
	dF = fX
	goto T
X:
	m.G0 = aY + 1024
	goto ce
D:
	fX = 0
	goto X
bN:
	b0 = k
	dy = x
cf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if b0 != 0 {
		goto cg
	}
	fW = D - k
	U = y
ch:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(fW) < uint32(U) {
		goto D
	}
	aZ = 0
ci:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if k == aZ {
		fX = U
		goto X
	}
	iT = int32(*(*uint8)(unsafe.Add(a, uint32(x+aZ))))
	iU = int32(*(*uint8)(unsafe.Add(a, uint32(U+aZ))))
	if iT == iU {
		aZ = aZ + 1
		goto ci
	}
	if U == fW {
		goto D
	}
	iV = int32(*(*uint8)(unsafe.Add(a, uint32(U+k))))
	iW = *(*int32)(unsafe.Add(a, uint32(aY+iV<<2)))
	U = U + iW
	goto ch
cg:
	iS = int32(*(*uint8)(unsafe.Add(a, uint32(dy))))
	*(*int32)(unsafe.Add(a, uint32(aY+iS<<2))) = b0
	fV = 1
	b0 = b0 - fV
	dy = dy + fV
	goto cf
bV:
	iX = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if iX == ax&255 {
		goto cj
	}
	b2 = r - 1
	dz = 0
	b3 = d + 17
	if base.B2i32(b3&3 == dz)|base.B2i32(b2 == dz) != 0 {
		V = b3
		W = b2
		a0 = base.B2i32(b2 != dz)
		goto t
	}
	iY = int32(*(*uint8)(unsafe.Add(a, uint32(b3))))
	if iY == ax&255 {
		ay = b3
		az = b2
		goto i
	}
	b4 = r - 2
	dA = 0
	b5 = d + 18
	if base.B2i32(b5&3 == dA)|base.B2i32(b4 == dA) != 0 {
		V = b5
		W = b4
		a0 = base.B2i32(b4 != dA)
		goto t
	}
	iZ = int32(*(*uint8)(unsafe.Add(a, uint32(b5))))
	if iZ == ax&255 {
		ay = b5
		az = b4
		goto i
	}
	fY = 3
	b6 = r - fY
	dB = 0
	b7 = d + 19
	if base.B2i32(b7&fY == dB)|base.B2i32(b6 == dB) != 0 {
		V = b7
		W = b6
		a0 = base.B2i32(b6 != dB)
		goto t
	}
	i0 = int32(*(*uint8)(unsafe.Add(a, uint32(b7))))
	if i0 == ax&255 {
		ay = b7
		az = b6
		goto i
	}
	fZ = r - 4
	V = d + 20
	W = fZ
	a0 = base.B2i32(fZ != 0)
	goto t
cj:
	ay = y
	az = r
	goto i
bW:
	b8 = V
	dC = W
ck:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i2 = *(*int32)(unsafe.Add(a, uint32(b8)))
	f1 = i2 ^ f0*16843009
	f2 = -2139062144
	if (16843008-f1|f1)&f2 != f2 {
		ay = b8
		az = dC
		goto i
	}
	f3 = 4
	f4 = b8 + f3
	dD = dC - f3
	if 3 < uint32(dD) {
		b8 = f4
		dC = dD
		goto ck
	}
	f5 = f4
	dE = dD
	goto bX
bZ:
	f9 = b9
	goto b0
E:
	m.StepsLeft = b - 1
	Fn4930(m, d4)
	a = m.M
	b = m.StepsLeft
	jH = m.ExcPending
	if jH != 0 {
		goto a
	}
	goto h
cl:
	d2 = aA
	d3 = 0
cm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aJ+ge <= d3 {
		d4 = aA
		goto E
	}
	jv = *(*int32)(unsafe.Add(a, _consts[1]))
	if jv != 0 {
		d4 = aA
		goto E
	}
	gT = d2 + 4
	jw = *(*int32)(unsafe.Add(a, uint32(gT)))
	jx = *(*int32)(unsafe.Add(a, uint32(g)+12))
	gU = jw - jx
	cv = *(*int32)(unsafe.Add(a, uint32(d2)))
	aI = gU - cv
	if 2 <= uint32(aI) {
		goto cn
	}
	if gU == cv {
		goto co
	}
	jB = int32(*(*uint8)(unsafe.Add(a, uint32(cv))))
	jC = *(*int32)(unsafe.Add(a, uint32(jB<<2)+uint32(_consts[11])))
	cw = jC
Y:
	*(*int32)(unsafe.Add(a, uint32(aW))) = cw
	jD = *(*int32)(unsafe.Add(a, uint32(cw)+4))
	if jD&64 != 0 {
		goto cp
	}
	gW = 262
cq:
	*(*int32)(unsafe.Add(a, uint32(aW)+8)) = gW
	jE = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	jF = Fn4552(m, jE, aW)
	a = m.M
	b = m.StepsLeft
	jG = m.ExcPending
	if jG != 0 {
		goto a
	}
	d2 = gT
	d3 = d3 + 1
	goto cm
bP:
	gc = a1 - -64
	m.StepsLeft = b - 1
	i6 = Fn4979(m, ca, gc<<2)
	a = m.M
	b = m.StepsLeft
	i7 = m.ExcPending
	if i7 != 0 {
		goto a
	}
	aA = i6
	gd = gc
	goto bQ
s:
	goto cl
r:
	if a6 != 0 {
		a1 = ge
		gb = a6
		ca = aA
		dH = gd
		goto bO
	}
	goto s
bR:
	aB = int32(*(*int8)(unsafe.Add(a, uint32(x))))
	F = D - f
	cb = 0
	if base.B2i32(f&3 == cb)|base.B2i32(F == cb) == cb {
		goto cr
	}
	X = f
	Y = F
	a2 = base.B2i32(F != cb)
v:
	if a2 == 0 {
		goto Z
	}
	gj = aB & 255
	jd = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if base.B2i32(gj == jd)|base.B2i32(uint32(Y) < 4) == 0 {
		goto cs
	}
	gp = X
	dO = Y
ct:
	if dO == 0 {
		goto Z
	}
	aC = gp
	aD = dO
k:
	cj = aC
	gq = aD
cu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jf = int32(*(*uint8)(unsafe.Add(a, uint32(cj))))
	if aB&255 == jf {
		goto cv
	}
	gr = 1
	gs = gq - gr
	if gs != 0 {
		cj = cj + gr
		gq = gs
		goto cu
	}
Z:
	gt = 0
cw:
	a6 = gt
	goto r
cr:
	i9 = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if i9 == aB&255 {
		goto cx
	}
	gf = 1
	cc = F - gf
	dI = 0
	cd = f + gf
	if base.B2i32(cd&3 == dI)|base.B2i32(cc == dI) != 0 {
		X = cd
		Y = cc
		a2 = base.B2i32(cc != dI)
		goto v
	}
	ja = int32(*(*uint8)(unsafe.Add(a, uint32(cd))))
	if ja == aB&255 {
		aC = cd
		aD = cc
		goto k
	}
	gg = 2
	ce = F - gg
	dJ = 0
	cf = f + gg
	if base.B2i32(cf&3 == dJ)|base.B2i32(ce == dJ) != 0 {
		X = cf
		Y = ce
		a2 = base.B2i32(ce != dJ)
		goto v
	}
	jb = int32(*(*uint8)(unsafe.Add(a, uint32(cf))))
	if jb == aB&255 {
		aC = cf
		aD = ce
		goto k
	}
	dK = 3
	cg = F - dK
	dL = 0
	ch = f + dK
	if base.B2i32(ch&dK == dL)|base.B2i32(cg == dL) != 0 {
		X = ch
		Y = cg
		a2 = base.B2i32(cg != dL)
		goto v
	}
	jc = int32(*(*uint8)(unsafe.Add(a, uint32(ch))))
	if jc == aB&255 {
		aC = ch
		aD = cg
		goto k
	}
	gh = 4
	gi = F - gh
	X = f + gh
	Y = gi
	a2 = base.B2i32(gi != 0)
	goto v
cx:
	aC = f
	aD = F
	goto k
cs:
	ci = X
	dM = Y
cy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	je = *(*int32)(unsafe.Add(a, uint32(ci)))
	gk = je ^ gj*16843009
	gl = -2139062144
	if (16843008-gk|gk)&gl != gl {
		aC = ci
		aD = dM
		goto k
	}
	gm = 4
	gn = ci + gm
	dN = dM - gm
	if 3 < uint32(dN) {
		ci = gn
		dM = dN
		goto cy
	}
	gp = gn
	dO = dN
	goto ct
cv:
	gt = cj
	goto cw
bS:
	gv = l - 2
	gw = D - l
	gx = 1
	gy = l - gx
	jg = int32(*(*uint8)(unsafe.Add(a, uint32(x+gy))))
	t = f
cz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(gw) < uint32(t) {
		goto s
	}
	aE = int32(*(*int8)(unsafe.Add(a, uint32(x))))
	G = gw + gx - t
	ck = 0
	if base.B2i32(t&3 == ck)|base.B2i32(G == ck) == ck {
		goto cA
	}
	Z = t
	aa = G
	a3 = base.B2i32(G != ck)
w:
	if a3 == 0 {
		goto aa
	}
	gD = aE & 255
	jl = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	if base.B2i32(gD == jl)|base.B2i32(uint32(aa) < 4) == 0 {
		goto cB
	}
	gI = Z
	dV = aa
cC:
	if dV == 0 {
		goto aa
	}
	aF = gI
	aG = dV
l:
	cs = aF
	gJ = aG
cD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jn = int32(*(*uint8)(unsafe.Add(a, uint32(cs))))
	if aE&255 == jn {
		goto cE
	}
	gK = 1
	gL = gJ - gK
	if gL != 0 {
		cs = cs + gK
		gJ = gL
		goto cD
	}
aa:
	aH = 0
cF:
	if aH == 0 {
		goto s
	}
	jo = int32(*(*uint8)(unsafe.Add(a, uint32(aH+gy))))
	if jo == jg {
		goto cG
	}
cH:
	t = aH + 1
	goto cz
cA:
	jh = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if jh == aE&255 {
		goto cI
	}
	gz = 1
	cl = G - gz
	dP = 0
	cm = t + gz
	if base.B2i32(cm&3 == dP)|base.B2i32(cl == dP) != 0 {
		Z = cm
		aa = cl
		a3 = base.B2i32(cl != dP)
		goto w
	}
	ji = int32(*(*uint8)(unsafe.Add(a, uint32(cm))))
	if ji == aE&255 {
		aF = cm
		aG = cl
		goto l
	}
	gA = 2
	cn = G - gA
	dQ = 0
	co = t + gA
	if base.B2i32(co&3 == dQ)|base.B2i32(cn == dQ) != 0 {
		Z = co
		aa = cn
		a3 = base.B2i32(cn != dQ)
		goto w
	}
	jj = int32(*(*uint8)(unsafe.Add(a, uint32(co))))
	if jj == aE&255 {
		aF = co
		aG = cn
		goto l
	}
	dR = 3
	cp = G - dR
	dS = 0
	cq = t + dR
	if base.B2i32(cq&dR == dS)|base.B2i32(cp == dS) != 0 {
		Z = cq
		aa = cp
		a3 = base.B2i32(cp != dS)
		goto w
	}
	jk = int32(*(*uint8)(unsafe.Add(a, uint32(cq))))
	if jk == aE&255 {
		aF = cq
		aG = cp
		goto l
	}
	gB = 4
	gC = G - gB
	Z = t + gB
	aa = gC
	a3 = base.B2i32(gC != 0)
	goto w
cI:
	aF = t
	aG = G
	goto l
cB:
	cr = Z
	dT = aa
cJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jm = *(*int32)(unsafe.Add(a, uint32(cr)))
	gE = jm ^ gD*16843009
	gF = -2139062144
	if (16843008-gE|gE)&gF != gF {
		aF = cr
		aG = dT
		goto l
	}
	gG = 4
	gH = cr + gG
	dU = dT - gG
	if 3 < uint32(dU) {
		cr = gH
		dT = dU
		goto cJ
	}
	gI = gH
	dV = dU
	goto cC
cE:
	aH = cs
	goto cF
cG:
	dW = 0
	if gv == dW {
		d0 = dW
		goto ab
	}
	dX = g + 17
	dY = aH + 1
	gM = gv
cK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gN = int32(*(*uint8)(unsafe.Add(a, uint32(dX))))
	gO = int32(*(*uint8)(unsafe.Add(a, uint32(dY))))
	if gN == gO {
		goto cL
	}
	d0 = gN - gO
ab:
	if d0 == 0 {
		a6 = aH
		goto r
	}
	goto cH
cL:
	dZ = 1
	gP = gM - dZ
	if gP != 0 {
		dX = dX + dZ
		dY = dY + dZ
		gM = gP
		goto cK
	}
	d0 = dW
	goto ab
cM:
	a6 = gS
	goto r
ac:
	m.G0 = a4 + 1024
	goto cM
F:
	gS = 0
	goto ac
bU:
	cu = l
	d1 = x
cN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cu != 0 {
		goto cO
	}
	gR = D - l
	ab = f
cP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(gR) < uint32(ab) {
		goto F
	}
	a5 = 0
cQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l == a5 {
		gS = ab
		goto ac
	}
	jr = int32(*(*uint8)(unsafe.Add(a, uint32(x+a5))))
	js = int32(*(*uint8)(unsafe.Add(a, uint32(ab+a5))))
	if jr == js {
		a5 = a5 + 1
		goto cQ
	}
	if ab == gR {
		goto F
	}
	jt = int32(*(*uint8)(unsafe.Add(a, uint32(ab+l))))
	ju = *(*int32)(unsafe.Add(a, uint32(a4+jt<<2)))
	ab = ab + ju
	goto cP
cO:
	jq = int32(*(*uint8)(unsafe.Add(a, uint32(d1))))
	*(*int32)(unsafe.Add(a, uint32(a4+jq<<2))) = cu
	gQ = 1
	cu = cu - gQ
	d1 = d1 + gQ
	goto cN
cn:
	m.StepsLeft = b - 1
	a7 = Fn4981(m, aI, 1, 24)
	a = m.M
	b = m.StepsLeft
	jy = m.ExcPending
	if jy != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(a7)+12)) = aI
	*(*int32)(unsafe.Add(a, uint32(a7)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(a7))) = 94489280513
	gV = a7 + 16
	if aI != 0 {
		goto cR
	}
cS:
	jz = 0
	*(*uint8)(unsafe.Add(a, uint32(gV+aI))) = uint8(jz)
	cw = a7
	goto Y
cR:
	base.MemoryCopy(m, gV, cv, aI)
	goto cS
co:
	jA = *(*int32)(unsafe.Add(a, _consts[10]))
	cw = jA
	goto Y
cp:
	gW = 6
	goto cq
ap:
	gX = cA
	gY = 6
	goto aq
}
func Fn1630(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, bL, c, av, bM, bN, bO, bP, bQ, bR, i, aw, T, ax, ay, bS int32
	var bT, bU, az, aA, U, aB, aC, aD, bV, bW, d, V, aE, bX, aF, bY int32
	var e, F, aG, aH, bZ, b0, b1, b2, ae, b3, b4, aI, aJ, b5, af, b6 int32
	var b7, aK, b8, b9, ca, aL, cb, cc, cd, aM, ce, cf, cg, aN, ch, ci int32
	var cj, aO, ck, s, aP, G, cl, cm, cn, aQ, y, ag, H, j, k, co int32
	var cp, I, aR, cq, l, aS, cr, aT, cs, aU, aV, aW, aX, ct, aY, aZ int32
	var J, K, L, ah, cu, cv, cw, cx, a0, W, ai, t, f, g, cy, cz int32
	var cA, a1, z, a2, a3, cB, u, cC, v, cD, cE, a4, a5, cF, a6, a7 int32
	var a8, a9, cG, ba, bb, cH, A, N, O, cI, cJ, cK, cL, bc, bd, be int32
	var bf, cM, n, o, P, X, Y, aj, p, w, cN, Q, cO, cP, bg, cQ int32
	var bh, cR, bi, bj, cS, bk, bl, x, cT, Z, cU, cV, bm, cW, B, ak int32
	var aa, al, bn, am, cX, an, cY, cZ, bo, c0, ab, bp, bq, br, ao, ap int32
	var c1, c2, c3, bs, c4, bt, bu, bv, c5, R, ac, c6, c7, bw, c8, aq int32
	var bx, ar, ad, c9, da, db, by, dc, bz, bA, bB, dd, h, q, de, df int32
	var dg, S, dh, di, C, dj, bC, bD, bE, bF, dk, dl, as, at, dm, bG int32
	var dn, do, au, bH, dp, dq, D, E, bI, dr, ds, dt, du, bJ, dv, bK int32
	var dw, dx int32
	_, _, _, _ = cI, cY, c2, da
	r = 0
	bL = m.G0
	c = bL - 320
	m.G0 = c
	av = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	if av == r {
		goto r
	}
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	if bO&64 == 0 {
		goto s
	}
t:
	if av == 1 {
		goto u
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int64)(unsafe.Add(a, uint32(c)+264)) = 0
	aP = 4
	m.StepsLeft = b - 1
	G = Fn4986(m, int32(uint32(s+aP)>>2), aP)
	a = m.M
	b = m.StepsLeft
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	base.MemoryFill(m, c, int32(0), int32(256))
	cm = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	cn = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	aQ = r
	y = r
	ag = cm
	H = cn
	j = 131072
	k = r
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ag != 0 {
		goto w
	}
	if y == 0 {
		goto x
	}
	ah = 0
	cu = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	m.StepsLeft = b - 1
	Fn4504(m, c+276, cu, ah, ah)
	a = m.M
	b = m.StepsLeft
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	cw = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	cx = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	a0 = ah
	W = 0
	ai = cw
	t = cx
	f = j
	g = k
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ai == 0 {
		goto z
	}
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if cy&4 != 0 {
		goto A
	}
	cz = *(*int32)(unsafe.Add(a, uint32(t)+20))
	cA = *(*int32)(unsafe.Add(a, uint32(t)+16))
	a1 = cA
	z = cz
	a2 = W
	a3 = t + 24
B:
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(t)+8)))
	if cB == 0 {
		n = f
		o = g
		goto d
	}
	if z == 0 {
		goto C
	}
	cH = *(*int32)(unsafe.Add(a, uint32(z)+12))
	if uint32(s) < uint32(cH) {
		n = f
		o = g
		goto d
	}
	A = z
	N = f
	O = g
D:
	m.StepsLeft = b - 1
	cI = Fn4536(m, c+276, A, t)
	a = m.M
	b = m.StepsLeft
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	if z != 0 {
		n = N
		o = O
		goto d
	}
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(A)+4)))
	if cK&64 != 0 {
		n = N
		o = O
		goto d
	}
	cL = *(*int32)(unsafe.Add(a, uint32(A)))
	bc = cL - 1
	*(*int32)(unsafe.Add(a, uint32(A))) = bc
	if bc != 0 {
		n = N
		o = O
		goto d
	}
	bd = A
	be = N
	bf = O
E:
	m.StepsLeft = b - 1
	Fn4930(m, bd)
	a = m.M
	b = m.StepsLeft
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	n = be
	o = bf
d:
	a0 = z
	W = a2
	ai = ai - 1
	t = a3
	f = n
	g = o
	goto y
b:
	m.G0 = c + 320
	m.StepsLeft = b
	return
r:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if bM&64 == 0 {
		bN = *(*int32)(unsafe.Add(a, uint32(l1)))
		*(*int32)(unsafe.Add(a, uint32(l1))) = bN + 1
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 262
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 6
	goto b
s:
	bP = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = bP + 1
	goto t
c:
	bJ = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if bJ&64 != 0 {
		goto b
	}
	dv = *(*int32)(unsafe.Add(a, uint32(l2)))
	bK = dv - 1
	*(*int32)(unsafe.Add(a, uint32(l2))) = bK
	if bK == 0 {
		goto F
	}
	if bJ&-1008 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4630(m, l2)
	a = m.M
	b = m.StepsLeft
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	goto b
u:
	bQ = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	bR = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	i = bR
	aw = bQ + 1
	T = r
	ax = r
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ay = aw - 1
	if ay == 0 {
		goto c
	}
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if bS&4 != 0 {
		goto H
	}
	bT = *(*int32)(unsafe.Add(a, uint32(i)+20))
	bU = *(*int32)(unsafe.Add(a, uint32(i)+16))
	az = bU
	aA = T
	U = bT
	aB = i + 24
I:
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if aC == 0 {
		i = aB
		aw = ay
		T = aA
		ax = U
		goto G
	}
	if U != 0 {
		goto J
	}
	m.StepsLeft = b - 1
	aD = Fn4665(m, az)
	a = m.M
	b = m.StepsLeft
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	d = aD
	V = aD
	aE = bW
K:
	if aE&255 == 6 {
		goto L
	}
	m.StepsLeft = b - 1
	aF = Fn4671(m, i)
	a = m.M
	b = m.StepsLeft
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	e = aF
	F = aF
M:
	aG = *(*int32)(unsafe.Add(a, uint32(V)+12))
	switch aG {
	case 0:
		goto N
	case 1:
		goto O
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	aJ = 16
	b5 = *(*int32)(unsafe.Add(a, uint32(F)+12))
	m.StepsLeft = b - 1
	af = Fn1632(m, l1, V+aJ, aG, F+aJ, b5, c)
	a = m.M
	b = m.StepsLeft
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	if af == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = af
	b7 = *(*int32)(unsafe.Add(a, uint32(af)+4))
	if b7&64 != 0 {
		goto P
	}
	aK = 262
Q:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aK
g:
	if d == 0 {
		goto h
	}
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if b9&64 != 0 {
		goto h
	}
	ca = *(*int32)(unsafe.Add(a, uint32(d)))
	aL = ca - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = aL
	if aL != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn4930(m, d)
	a = m.M
	b = m.StepsLeft
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
h:
	if e == 0 {
		goto c
	}
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if cc&64 != 0 {
		goto c
	}
	cd = *(*int32)(unsafe.Add(a, uint32(e)))
	aM = cd - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = aM
	if aM != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4930(m, e)
	a = m.M
	b = m.StepsLeft
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	goto c
H:
	az = T
	aA = T + 1
	U = ax
	aB = i + 16
	goto I
J:
	d = 0
	V = U
	aE = aC
	goto K
a:
	m.StepsLeft = b
	return
L:
	bX = *(*int32)(unsafe.Add(a, uint32(i)))
	e = 0
	F = bX
	goto M
k:
	if d == 0 {
		goto i
	}
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if cf&64 != 0 {
		goto i
	}
	cg = *(*int32)(unsafe.Add(a, uint32(d)))
	aN = cg - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = aN
	if aN != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn4930(m, d)
	a = m.M
	b = m.StepsLeft
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
i:
	if e == 0 {
		goto b
	}
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if ci&64 != 0 {
		goto b
	}
	cj = *(*int32)(unsafe.Add(a, uint32(e)))
	aO = cj - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = aO
	if aO != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4930(m, e)
	a = m.M
	b = m.StepsLeft
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	goto b
R:
	b8 = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = b8 + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 262
	goto g
O:
	b1 = int32(*(*int8)(unsafe.Add(a, uint32(V)+16)))
	b2 = *(*int32)(unsafe.Add(a, uint32(F)+12))
	m.StepsLeft = b - 1
	ae = Fn1631(m, l1, b1, F+16, b2, 1, 0)
	a = m.M
	b = m.StepsLeft
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	if ae == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = ae
	b4 = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	if b4&64 != 0 {
		goto S
	}
	aI = 262
T:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aI
	goto g
N:
	aH = 0
	m.StepsLeft = b - 1
	Fn10345(m, aH, 2, 8525395, aH)
	a = m.M
	b = m.StepsLeft
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if b0&64 == 0 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 6
	goto g
S:
	aI = 6
	goto T
P:
	aK = 6
	goto Q
w:
	co = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if co&4 != 0 {
		goto U
	}
	cp = *(*int32)(unsafe.Add(a, uint32(H)+20))
	I = cp
	aR = H + 24
V:
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(H)+8)))
	if cq == 0 {
		J = y
		K = j
		L = k
		goto f
	}
	if I == 0 {
		goto W
	}
	l = *(*int32)(unsafe.Add(a, uint32(I)+12))
	if l == 0 {
		goto X
	}
	if uint32(s) < uint32(l) {
		J = y
		K = j
		L = k
		goto f
	}
	aT = G + l&-4
	cs = *(*int32)(unsafe.Add(a, uint32(aT)))
	aU = 1
	aV = 3
	*(*int32)(unsafe.Add(a, uint32(aT))) = int32(int64(cs) | int64(aU<<(uint(l&aV)%32)))
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(I)+16)))
	aX = c + aW&252
	ct = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = int32(int64(ct) | int64(aU<<(uint(aW&aV)%32)))
	if uint32(l) < uint32(j) {
		goto Y
	}
	aY = j
Z:
	if uint32(k) < uint32(l) {
		goto aa
	}
	aZ = k
ab:
	J = y
	K = aY
	L = aZ
f:
	aQ = I
	y = J
	ag = ag - 1
	H = aR
	j = K
	k = L
	goto v
U:
	I = aQ
	aR = H + 16
	goto V
W:
	J = 1
	K = j
	L = k
	goto f
X:
	aS = 0
	m.StepsLeft = b - 1
	Fn10345(m, aS, 2, 8525395, aS)
	a = m.M
	b = m.StepsLeft
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	J = y
	K = j
	L = k
	goto f
Y:
	aY = l
	goto Z
aa:
	aZ = l
	goto ab
l:
	if uint32(X) <= uint32(Y) {
		goto ac
	}
	bI = c + 276
	if P == bI {
		goto ad
	}
ae:
	m.StepsLeft = b - 1
	Fn4930(m, G)
	a = m.M
	b = m.StepsLeft
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if dt&64 != 0 {
		goto af
	}
	du = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = du + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 262
	goto c
x:
	P = l2
	X = j
	Y = k
	goto l
z:
	P = c + 276
	X = f
	Y = g
	goto l
A:
	a1 = W
	z = a0
	a2 = W + 1
	a3 = t + 16
	goto B
C:
	m.StepsLeft = b - 1
	u = Fn4665(m, a1)
	a = m.M
	b = m.StepsLeft
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if uint32(s) < uint32(v) {
		goto ag
	}
	a5 = G + v&-4
	cF = *(*int32)(unsafe.Add(a, uint32(a5)))
	a6 = 1
	a7 = 3
	*(*int32)(unsafe.Add(a, uint32(a5))) = int32(int64(cF) | int64(a6<<(uint(v&a7)%32)))
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(u)+16)))
	a9 = c + a8&252
	cG = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = int32(int64(cG) | int64(a6<<(uint(a8&a7)%32)))
	if uint32(v) < uint32(f) {
		goto ah
	}
	ba = f
ai:
	if uint32(g) < uint32(v) {
		goto aj
	}
	bb = g
ak:
	A = u
	N = ba
	O = bb
	goto D
ag:
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(u)+4)))
	if cD&64 != 0 {
		n = f
		o = g
		goto d
	}
	cE = *(*int32)(unsafe.Add(a, uint32(u)))
	a4 = cE - 1
	*(*int32)(unsafe.Add(a, uint32(u))) = a4
	if a4 == 0 {
		bd = u
		be = f
		bf = g
		goto E
	}
	n = f
	o = g
	goto d
ah:
	ba = v
	goto ai
aj:
	bb = v
	goto ak
ac:
	aj = l1 + 16
	p = 0
	w = r
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(p) <= uint32(s-X) {
		goto am
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c)+264))
	if aq != 0 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+268)) = 0
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if dn&64 != 0 {
		au = 6
		goto m
	}
	do = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = do + 1
	au = 262
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = au
	bH = c + 276
	if P != bH {
		goto j
	}
	m.StepsLeft = b - 1
	Fn4563(m, bH)
	a = m.M
	b = m.StepsLeft
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
j:
	m.StepsLeft = b - 1
	Fn4930(m, G)
	a = m.M
	b = m.StepsLeft
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	goto c
e:
	p = D + 1
	w = E
	goto al
am:
	cN = *(*int32)(unsafe.Add(a, _consts[1]))
	if cN != 0 {
		goto ao
	}
	bi = p + aj
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(bi))))
	cS = *(*int32)(unsafe.Add(a, uint32(c+bj&252)))
	if int32(uint32(cS)>>(uint(bj&3)%32))&1 == 0 {
		D = p
		E = w
		goto e
	}
	bk = s - p
	if uint32(Y) < uint32(bk) {
		goto ap
	}
	bl = bk
aq:
	x = bl
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(x) < uint32(X) {
		D = p
		E = w
		goto e
	}
	cT = *(*int32)(unsafe.Add(a, uint32(G+x&-4)))
	if int32(uint32(cT)>>(uint(x&3)%32))&1 == 0 {
		goto n
	}
	m.StepsLeft = b - 1
	Z = Fn4501(m, P, bi, x)
	a = m.M
	b = m.StepsLeft
	if Z == 0 {
		goto n
	}
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+8)))
	if cU == 6 {
		goto as
	}
	m.StepsLeft = b - 1
	bm = Fn4671(m, Z)
	a = m.M
	b = m.StepsLeft
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	B = bm
	ak = bm
at:
	aa = p - w
	al = *(*int32)(unsafe.Add(a, uint32(c)+264))
	if al != 0 {
		goto au
	}
	an = aa
av:
	m.StepsLeft = b - 1
	cY = Fn5011(m, c+264, an, 0)
	a = m.M
	b = m.StepsLeft
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	bo = *(*int32)(unsafe.Add(a, uint32(c)+264))
	c0 = *(*int32)(unsafe.Add(a, uint32(bo)+12))
	ab = an
	bp = c0
	bq = bo
aw:
	if aa != 0 {
		goto ax
	}
ay:
	br = *(*int32)(unsafe.Add(a, uint32(c)+264))
	*(*int32)(unsafe.Add(a, uint32(br)+12)) = ab
	ao = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	ap = ao + ab
	c1 = *(*int32)(unsafe.Add(a, uint32(c)+268))
	if uint32(c1) <= uint32(ap) {
		goto az
	}
	bt = ab
	bu = br
aA:
	if ao != 0 {
		goto aB
	}
aC:
	c5 = *(*int32)(unsafe.Add(a, uint32(c)+264))
	*(*int32)(unsafe.Add(a, uint32(c5)+12)) = ap
	R = p + x
	ac = R - 1
	if B == 0 {
		D = ac
		E = R
		goto e
	}
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(B)+4)))
	if c6&64 != 0 {
		D = ac
		E = R
		goto e
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(B)))
	bw = c7 - 1
	*(*int32)(unsafe.Add(a, uint32(B))) = bw
	if bw != 0 {
		D = ac
		E = R
		goto e
	}
	m.StepsLeft = b - 1
	Fn4930(m, B)
	a = m.M
	b = m.StepsLeft
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	D = ac
	E = R
	goto e
ao:
	Q = *(*int32)(unsafe.Add(a, uint32(c)+264))
	if Q != 0 {
		goto aD
	}
aE:
	*(*int32)(unsafe.Add(a, uint32(c)+268)) = 0
	bh = c + 276
	if P != bh {
		goto j
	}
	m.StepsLeft = b - 1
	Fn4563(m, bh)
	a = m.M
	b = m.StepsLeft
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	goto j
aD:
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+4)))
	if cO&64 != 0 {
		goto o
	}
	cP = *(*int32)(unsafe.Add(a, uint32(Q)))
	bg = cP - 1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bg
	if bg != 0 {
		goto o
	}
	m.StepsLeft = b - 1
	Fn4930(m, Q)
	a = m.M
	b = m.StepsLeft
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
o:
	*(*int32)(unsafe.Add(a, uint32(c)+264)) = 0
	goto aE
ap:
	bl = Y
	goto aq
n:
	x = x - 1
	goto ar
as:
	cV = *(*int32)(unsafe.Add(a, uint32(Z)))
	B = 0
	ak = cV
	goto at
au:
	bn = *(*int32)(unsafe.Add(a, uint32(al)+12))
	am = bn + aa
	cX = *(*int32)(unsafe.Add(a, uint32(c)+268))
	if uint32(am) < uint32(cX) {
		ab = am
		bp = bn
		bq = al
		goto aw
	}
	an = am
	goto av
ax:
	base.MemoryCopy(m, bp+bq+16, aj+w, aa)
	goto ay
az:
	m.StepsLeft = b - 1
	c2 = Fn5011(m, c+264, ap, 0)
	a = m.M
	b = m.StepsLeft
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	bs = *(*int32)(unsafe.Add(a, uint32(c)+264))
	c4 = *(*int32)(unsafe.Add(a, uint32(bs)+12))
	bt = c4
	bu = bs
	goto aA
aB:
	bv = 16
	base.MemoryCopy(m, bt+bu+bv, ak+bv, ao)
	goto aC
an:
	bx = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	ar = s - w
	ad = bx + ar
	c9 = *(*int32)(unsafe.Add(a, uint32(c)+268))
	if uint32(c9) <= uint32(ad) {
		goto aF
	}
	bz = aq
	bA = bx
aG:
	if ar != 0 {
		goto aH
	}
aI:
	bB = *(*int32)(unsafe.Add(a, uint32(c)+264))
	dd = 0
	*(*uint8)(unsafe.Add(a, uint32(bB+ad)+16)) = uint8(dd)
	*(*int32)(unsafe.Add(a, uint32(bB)+12)) = ad
	h = *(*int32)(unsafe.Add(a, uint32(c)+264))
	q = *(*int32)(unsafe.Add(a, uint32(h)+12))
	de = *(*int32)(unsafe.Add(a, uint32(c)+268))
	if uint32(de) <= uint32(q) {
		goto aJ
	}
	df = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if df&64 != 0 {
		goto p
	}
	dg = *(*int32)(unsafe.Add(a, uint32(h)))
	if dg != 1 {
		goto p
	}
	m.StepsLeft = b - 1
	S = Fn4983(m, h, 1, q, 24)
	a = m.M
	b = m.StepsLeft
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = q
	di = *(*int32)(unsafe.Add(a, uint32(S)+4))
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = di & -513
	as = S
q:
	*(*int32)(unsafe.Add(a, uint32(c)+268)) = q
	at = as
aK:
	*(*int32)(unsafe.Add(a, uint32(l0))) = at
	*(*int32)(unsafe.Add(a, uint32(c)+264)) = 0
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(at)+4)))
	if dm&64 != 0 {
		goto aL
	}
	bG = 262
aM:
	au = bG
	goto m
aF:
	m.StepsLeft = b - 1
	da = Fn5011(m, c+264, ad, 0)
	a = m.M
	b = m.StepsLeft
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	by = *(*int32)(unsafe.Add(a, uint32(c)+264))
	dc = *(*int32)(unsafe.Add(a, uint32(by)+12))
	bz = by
	bA = dc
	goto aG
aH:
	base.MemoryCopy(m, bz+bA+16, aj+w, ar)
	goto aI
aJ:
	at = h
	goto aK
p:
	m.StepsLeft = b - 1
	C = Fn4978(m, q&-8+24)
	a = m.M
	b = m.StepsLeft
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(C))) = 94489280513
	bC = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if uint32(q) < uint32(bC) {
		goto aN
	}
	bD = bC
aO:
	bE = bD + 1
	if bE != 0 {
		goto aP
	}
aQ:
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if dk&64 != 0 {
		as = C
		goto q
	}
	dl = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = dl - 1
	as = C
	goto q
aN:
	bD = q
	goto aO
aP:
	bF = 16
	base.MemoryCopy(m, C+bF, h+bF, bE)
	goto aQ
aL:
	bG = 6
	goto aM
ad:
	m.StepsLeft = b - 1
	Fn4563(m, bI)
	a = m.M
	b = m.StepsLeft
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	goto ae
af:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 6
	goto c
F:
	m.StepsLeft = b - 1
	Fn4646(m, l2)
	a = m.M
	b = m.StepsLeft
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn1807(m *base.Module, l0 int32, l1 int32) {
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
	c5 = Fn4533(m, S)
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
	dc = Fn696(m, aN, e+-48, bn)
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
	Fn672(m, aJ, aK, 0, aI, aH)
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
	Fn671(m, 2, 4)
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
	di = Fn696(m, aO, e+-52, br)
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
	bC = 10397548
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
	Fn4504(m, e+-44, bM+bO, 131, 0)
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
	Fn4669(m, ab)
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
	bB = Fn4508(m, bA)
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
	Fn4563(m, c)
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
	d4 = Fn4552(m, y, v)
	a = m.M
	b = m.StepsLeft
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4557(m, c, v)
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
	dD = Fn4552(m, e+-44, z)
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
	Fn4557(m, c, ak)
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
	em = Fn4552(m, e+-44, H)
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
	er = Fn4552(m, e+-44, as)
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
	eG = Fn4539(m, e+-44, ct, q)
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
	eE = Fn4552(m, e+-44, q)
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
	Fn4558(m, c, L)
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
	e0 = Fn4539(m, y, cF, h)
	a = m.M
	b = m.StepsLeft
	e1 = m.ExcPending
	if e1 != 0 {
		goto a
	}
b8:
	m.StepsLeft = b - 1
	Fn4558(m, c, h)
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
	eY = Fn4552(m, y, h)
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
	fd = Fn4552(m, e+-44, P)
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
	fj = Fn4539(m, e+-44, cO, Q)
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
	fh = Fn4552(m, e+-44, Q)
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
	Fn4565(m, c)
	a = m.M
	b = m.StepsLeft
	fw = m.ExcPending
	if fw != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4563(m, e+-44)
	a = m.M
	b = m.StepsLeft
	fx = m.ExcPending
	if fx != 0 {
		goto a
	}
	cZ = 0
	m.StepsLeft = b - 1
	Fn4470(m, cZ, 8491047, cZ)
	a = m.M
	b = m.StepsLeft
	fy = m.ExcPending
	if fy != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn1902(m *base.Module, l0 int32, l1 int32) {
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
	aL = 8762000
A:
	*(*int32)(unsafe.Add(a, uint32(c))) = aL
	m.StepsLeft = b - 1
	c5 = Fn10342(m, 8754307, c)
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
	aN = Fn10342(m, 8607125, c+368)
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
	aF = Fn4575(m, 12620148, cX)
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
	aG = 8483349
G:
	*(*int32)(unsafe.Add(a, uint32(c)+360)) = aG
	*(*int32)(unsafe.Add(a, uint32(c)+356)) = c1
	if f != 0 {
		goto H
	}
	aH = 8762000
I:
	*(*int32)(unsafe.Add(a, uint32(c)+352)) = aH
	m.StepsLeft = b - 1
	c2 = Fn10342(m, 8756878, c+352)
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
	ab = 8762000
K:
	*(*int32)(unsafe.Add(a, uint32(c)+336)) = ab
	m.StepsLeft = b - 1
	bI = Fn10342(m, 8757160, c+336)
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
	U = 8762000
O:
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = U
	m.StepsLeft = b - 1
	bf = Fn10342(m, 8726106, c+160)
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
	Fn4630(m, g)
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
	bC = Fn1306(m, 8725610, 2)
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
	S = 8762000
V:
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = S
	m.StepsLeft = b - 1
	a4 = Fn10342(m, 8718279, c+96)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(e)))
	a6 = *(*int32)(unsafe.Add(a, uint32(T)+12))
	m.StepsLeft = b - 1
	a7 = Fn1306(m, T+16, a6)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	a9 = Fn1306(m, 8759933, 2)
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
	R = 8762000
X:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = R
	aZ = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = aZ
	*(*float64)(unsafe.Add(a, uint32(c)+88)) = c7
	m.StepsLeft = b - 1
	a0 = Fn10342(m, 8757201, c+80)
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
	Q = 8762000
Z:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = Q
	m.StepsLeft = b - 1
	aX = Fn10342(m, 8757114, c - -64)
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
	P = 8762000
ab:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = P
	m.StepsLeft = b - 1
	aU = Fn10342(m, 8746008, c+48)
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
	O = 8762000
ad:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = O
	m.StepsLeft = b - 1
	aS = Fn10342(m, 8757051, c+32)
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
	N = 8762000
af:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = N
	m.StepsLeft = b - 1
	aQ = Fn10342(m, 8757065, c+16)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	goto b
ae:
	N = 8707933
	goto af
ac:
	O = 8707933
	goto ad
aa:
	P = 8707933
	goto ab
Y:
	Q = 8707933
	goto Z
W:
	R = 8707933
	goto X
U:
	S = 8707933
	goto V
L:
	if y&32 == 0 {
		*(*int32)(unsafe.Add(a, uint32(g)+4)) = y | 32
		bd = *(*int32)(unsafe.Add(a, uint32(g)))
		*(*int32)(unsafe.Add(a, uint32(g))) = bd + 1
		goto M
	}
	m.StepsLeft = b - 1
	bb = Fn1306(m, 8756809, 12)
	a = m.M
	b = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	goto b
N:
	U = 8707933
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
	bp = Fn10342(m, 8715157, c+144)
	a = m.M
	b = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	br = *(*int32)(unsafe.Add(a, uint32(o)+12))
	m.StepsLeft = b - 1
	bs = Fn1306(m, o+16, br)
	a = m.M
	b = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	bu = Fn10342(m, 8753536, 0)
	a = m.M
	b = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
al:
	m.StepsLeft = b - 1
	Fn1902(m, j, l1+2)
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
	bn = Fn10342(m, 8753525, c+128)
	a = m.M
	b = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	goto al
R:
	m.StepsLeft = b - 1
	Fn4646(m, g)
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
	bA = Fn10342(m, 8607125, c+112)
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
	bM = Fn1306(m, 8756809, 12)
	a = m.M
	b = m.StepsLeft
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	goto b
J:
	ab = 8707933
	goto K
h:
	m.StepsLeft = b - 1
	d = Fn4440(m, e, 0)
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
	am = 8762000
at:
	if f != 0 {
		goto au
	}
	an = 8762000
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
	b4 = Fn10342(m, 8726121, c+288)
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
	Fn4930(m, q)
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
	Fn4565(m, d)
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
	cS = Fn1306(m, 8725610, 2)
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
	ai = 8762000
aG:
	*(*int32)(unsafe.Add(a, uint32(c)+320)) = ai
	m.StepsLeft = b - 1
	bV = Fn10342(m, 8726148, c+320)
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
	if d == 12716056 {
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
	C = Fn4527(m, d)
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
	bT = Fn4527(m, 12716056)
	a = m.M
	b = m.StepsLeft
	D = bT
	goto i
aF:
	ai = 8707933
	goto aG
as:
	if ak&1073741824 != 0 {
		goto aK
	}
	al = 8719989
aL:
	am = al
	goto at
aK:
	al = 8719720
	goto aL
au:
	an = 8707933
	goto av
aw:
	ao = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ao&32 != 0 {
		goto aM
	}
	if d == 12716056 {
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
	E = Fn4527(m, d)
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
	b2 = Fn4527(m, 12716056)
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
	ci = Fn4370(m, s, r)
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
	cn = Fn4767(m, l, c+376, c+380, 0)
	a = m.M
	b = m.StepsLeft
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+276)) = 32
	*(*int32)(unsafe.Add(a, uint32(c)+272)) = G
	m.StepsLeft = b - 1
	cp = Fn10342(m, 8614361, c+272)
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
	cw = Fn10342(m, 8718297, 0)
	a = m.M
	b = m.StepsLeft
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	cy = *(*int32)(unsafe.Add(a, uint32(l)+12))
	m.StepsLeft = b - 1
	cz = Fn1306(m, l+16, cy)
	a = m.M
	b = m.StepsLeft
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	cB = Fn10342(m, 8718297, 0)
	a = m.M
	b = m.StepsLeft
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
l:
	cD = *(*int32)(unsafe.Add(a, _consts[15]))
	m.StepsLeft = b - 1
	cE = m.T0[cD].(func(*base.Module, int32, int32) int32)(m, 8753537, 4)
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
	Fn1902(m, t, l1+2)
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
	cf = Fn4382(m, s, r)
	a = m.M
	b = m.StepsLeft
	I = cf
	goto aU
aX:
	*(*int32)(unsafe.Add(a, uint32(c)+232)) = at
	*(*int32)(unsafe.Add(a, uint32(c)+228)) = 32
	*(*int32)(unsafe.Add(a, uint32(c)+224)) = G
	m.StepsLeft = b - 1
	cl = Fn10342(m, 8753525, c+224)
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
	cu = Fn10342(m, 8539756, c+256)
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
	cs = Fn10342(m, 8581695, c+240)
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
	n = Fn4765(m, c+216)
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
	cI = Fn10342(m, 8757178, c+192)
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
	Fn4930(m, n)
	a = m.M
	b = m.StepsLeft
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	goto c
a2:
	m.StepsLeft = b - 1
	Fn10608(m, n)
	a = m.M
	b = m.StepsLeft
	goto c
aA:
	*(*int32)(unsafe.Add(a, uint32(c)+180)) = 32
	*(*int32)(unsafe.Add(a, uint32(c)+176)) = l1 - 1
	m.StepsLeft = b - 1
	cQ = Fn10342(m, 8607125, c+176)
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
	aH = 8707933
	goto I
B:
	aK = aI
	goto C
z:
	aL = 8707933
	goto A
}
func Fn2467(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	i = *(*int32)(unsafe.Add(a, uint32(aa<<2)+uint32(_consts[16])))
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
func Fn2853(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aA, e, c, bS, B, aB, bT, bU, aC, o, aD, p, aE, q, bV, bW int32
	var C, aF, D, f, r, bX, bY, bZ, k, d, aG, aH, aI, aJ, b0, s int32
	var aK, E, aL, b1, b2, b3, b4, b5, aM, aN, b6, b7, aO, aP, b8, g int32
	var aQ, b9, ca, cb, aR, cc, aS, aT, cd, ce, cf, cg, i, ch, ci, cj int32
	var ck, cl, cm, cn, aU, co, h, cp, cq, F, l, cr, G, H, aV, aW int32
	var cs, aX, ct, cu, cv, cw, cx, cy, cz, aY, cA, cB, cC, cD, t, cE int32
	var cF, I, aZ, J, cG, cH, a0, cI, cJ, cK, cL, cM, a1, K, L, a2 int32
	var cN, a3, cO, cP, a4, N, a5, O, P, cQ, cR, cS, a6, cT, a7, a8 int32
	var cU, u, Q, a9, R, cV, S, cW, cX, ba, cY, bb, bc, bd, cZ, c0 int32
	var T, be, U, c1, V, c2, c3, bf, c4, bg, bh, bi, c5, bj, v, W int32
	var bk, bl, c6, X, c7, c8, w, bm, Y, bn, bo, c9, Z, x, aa, bp int32
	var ab, da, ac, db, dc, bq, dd, br, bs, bt, de, ad, bu, ae, df, af int32
	var dg, dh, bv, di, bw, bx, by, bz, dj, dk, dl, ag, dm, ah, dn, ai int32
	var do, dp, dq, aj, bA, dr, ds, j, dt, ak, bB, al, y, bC, bD, du int32
	var am, dv, dw, bE, z, an, bF, bG, dx, ao, A, ap, bH, aq, dy, ar int32
	var dz, dA, bI, dB, bJ, bK, bL, dC, n, dD, dE, dF, bM, dG, as, dH int32
	var at, dI, au, dJ, dK, dL, bN, av, dM, dN, aw, dO, ax, dP, ay, dQ int32
	var dR, dS, bO, az, dT, dU, bP, bQ, dV, dW, dX, bR, dY, dZ int32
	var d0 float64
	_, _, _, _, _, _, _, _, _, _ = b6, cR, cW, c2, db, dg, do, dz, dJ, dQ
	aA = 0
	e = m.G0
	c = e + -64
	m.G0 = c
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if bS&32 != 0 {
		goto d
	}
	B = 0
	if l6 == B {
		goto h
	}
	o = l6
i:
	aD = 16
	p = l4 + aD
	aE = e + -2
	q = e + -1
	bV = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	bW = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	C = base.B2i32(l7 == 2)
	aF = aA
	D = bV
	f = bW
	r = aA
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if D == 0 {
		goto d
	}
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if bX&4 != 0 {
		goto k
	}
	bY = *(*int32)(unsafe.Add(a, uint32(f)+20))
	bZ = *(*int32)(unsafe.Add(a, uint32(f)+16))
	k = bZ
	d = bY
	aG = r
	aH = f + 24
l:
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if aI != 12 {
		goto m
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(f)))
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(aJ)+8)))
	if b0 == 0 {
		goto b
	}
	s = aJ
	aK = 0
n:
	if d != 0 {
		goto o
	}
	aN = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aN
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = aN
e:
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(s)+8)))
	if aO == 10 {
		goto p
	}
	g = s
	aQ = aO
q:
	switch aQ&255 - 1 {
	case 0, 8:
		goto b
	default:
	case 6:
		goto f
	case 7:
		goto r
	}
s:
	cP = *(*int32)(unsafe.Add(a, uint32(c)+24))
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	if N != 0 {
		goto t
	}
u:
	if l4 != 0 {
		goto v
	}
w:
	if a4 != 0 {
		goto x
	}
	if l2 != 0 {
		goto y
	}
z:
	if k < 0 {
		goto A
	}
	c8 = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+63)) = uint8(c8)
	w = k
	bm = q
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Y = bm - 1
	bn = 10
	bo = base.I32_div_u_s(w, bn)
	c9 = w - bo*bn | 48
	*(*uint8)(unsafe.Add(a, uint32(Y))) = uint8(c9)
	if 9 < uint32(w) {
		w = bo
		bm = Y
		goto B
	}
	Z = Y
C:
	x = q - Z
	aa = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aa != 0 {
		goto D
	}
	ac = x
E:
	m.StepsLeft = b - 1
	db = Fn5011(m, l1, ac, 0)
	a = m.M
	b = m.StepsLeft
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	bq = *(*int32)(unsafe.Add(a, uint32(l1)))
	dd = *(*int32)(unsafe.Add(a, uint32(bq)+12))
	br = ac
	bs = bq
	bt = dd
F:
	if x != 0 {
		goto G
	}
H:
	de = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(de)+12)) = br
I:
	if l4 != 0 {
		goto J
	}
K:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)))
	if ag == 0 {
		goto L
	}
	dm = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	ah = dm + 1
	dn = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(ah) < uint32(dn) {
		aj = ah
		bA = ag
		goto M
	}
	ai = ah
N:
	m.StepsLeft = b - 1
	do = Fn5011(m, l1, ai, 0)
	a = m.M
	b = m.StepsLeft
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	dq = *(*int32)(unsafe.Add(a, uint32(l1)))
	aj = ai
	bA = dq
M:
	dr = 61
	*(*uint8)(unsafe.Add(a, uint32(aj+bA+15))) = uint8(dr)
	ds = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(ds)+12)) = aj
	j = g
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	switch dt - 3 {
	case 0:
		goto P
	case 1:
		goto Q
	case 2:
		goto R
	case 3:
		goto S
	case 4:
		goto T
	case 5:
		goto U
	default:
	}
	as = *(*int32)(unsafe.Add(a, uint32(l1)))
	if as == 0 {
		goto V
	}
	dH = *(*int32)(unsafe.Add(a, uint32(as)+12))
	at = dH + 1
	dI = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(at) < uint32(dI) {
		bN = as
		av = at
		goto W
	}
	au = at
X:
	m.StepsLeft = b - 1
	dJ = Fn5011(m, l1, au, 0)
	a = m.M
	b = m.StepsLeft
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	dL = *(*int32)(unsafe.Add(a, uint32(l1)))
	bN = dL
	av = au
W:
	dM = 48
	*(*uint8)(unsafe.Add(a, uint32(bN+av+15))) = uint8(dM)
	dN = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(dN)+12)) = av
b:
	aF = d
	D = D - 1
	f = aH
	r = aG
	goto j
d:
	m.G0 = c - -64
	m.StepsLeft = b
	return
h:
	aB = *(*int32)(unsafe.Add(a, _consts[3]))
	bT = *(*int32)(unsafe.Add(a, _consts[17]))
	bU = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	if bU != 0 {
		goto Y
	}
	aC = bT
Z:
	o = aC
	goto i
Y:
	aC = aB
	goto Z
k:
	k = r
	d = aF
	aG = r + 1
	aH = f + 16
	goto l
m:
	if aI == 0 {
		goto b
	}
	s = f
	aK = 1
	goto n
aa:
	m.StepsLeft = b - 1
	b6 = Fn4767(m, d, e+-32, e+-36, e+-40)
	a = m.M
	b = m.StepsLeft
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	goto e
o:
	E = d + 16
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = E
	aL = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aL
	if l5 != 0 {
		goto ab
	}
	aM = aL
ac:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aM
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = E
	goto e
ab:
	b1 = *(*int32)(unsafe.Add(a, uint32(l5)))
	m.StepsLeft = b - 1
	b2 = Fn4394(m, b1, d, aK)
	a = m.M
	b = m.StepsLeft
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	if b2 != 0 {
		goto b
	}
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if b4 == 0 {
		goto aa
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aM = b5
	goto ac
a:
	m.StepsLeft = b
	return
f:
	if d != 0 {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = k
	m.StepsLeft = b - 1
	h = Fn4445(m, e+-32, 0, 8604542, e+-48)
	a = m.M
	b = m.StepsLeft
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	if base.B2i32(l2 != B)&base.B2i32(l4 != B) != 0 {
		goto ae
	}
	if l4 != 0 {
		goto af
	}
	aY = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if l2 != 0 {
		goto ag
	}
	m.StepsLeft = b - 1
	cC = Fn4498(m, aY, h, 8647664, 3)
	a = m.M
	b = m.StepsLeft
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	t = cC
c:
	cE = *(*int32)(unsafe.Add(a, uint32(c)+32))
	m.StepsLeft = b - 1
	Fn4930(m, cE)
	a = m.M
	b = m.StepsLeft
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	I = t
ah:
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if aZ&64 == 0 {
		goto ai
	}
aj:
	J = 0
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	switch cG - 7 {
	case 0:
		goto ak
	case 1:
		goto al
	default:
		K = J
		L = J
	}
g:
	a2 = 0
	m.StepsLeft = b - 1
	Fn2853(m, K, l1, a2, a2, I, L, o, l7)
	a = m.M
	b = m.StepsLeft
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if a3&64 == 0 {
		goto am
	}
an:
	m.StepsLeft = b - 1
	Fn4930(m, I)
	a = m.M
	b = m.StepsLeft
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	goto b
r:
	b9 = *(*int32)(unsafe.Add(a, uint32(g)))
	ca = *(*int32)(unsafe.Add(a, uint32(b9)+16))
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(ca)+19)))
	if cb&16 != 0 {
		goto s
	}
	aR = 0
	m.StepsLeft = b - 1
	Fn10345(m, aR, 8192, 8698172, aR)
	a = m.M
	b = m.StepsLeft
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	goto f
p:
	aP = *(*int32)(unsafe.Add(a, uint32(s)))
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(aP)+16)))
	g = aP + 8
	aQ = b8
	goto q
ad:
	aS = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aT = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if l7 == 2 {
		goto ao
	}
	m.StepsLeft = b - 1
	cf = Fn842(m, aT, aS)
	a = m.M
	b = m.StepsLeft
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	i = cf
ap:
	if l4 != 0 {
		goto aq
	}
	cl = *(*int32)(unsafe.Add(a, uint32(i)+12))
	m.StepsLeft = b - 1
	cm = Fn4498(m, i+16, cl, 8647664, 3)
	a = m.M
	b = m.StepsLeft
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	aU = cm
ar:
	m.StepsLeft = b - 1
	Fn4930(m, i)
	a = m.M
	b = m.StepsLeft
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	I = aU
	goto ah
ao:
	m.StepsLeft = b - 1
	cd = Fn849(m, aT, aS)
	a = m.M
	b = m.StepsLeft
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	i = cd
	goto ap
aq:
	ch = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	ci = *(*int32)(unsafe.Add(a, uint32(i)+12))
	m.StepsLeft = b - 1
	cj = Fn4499(m, p, ch, i+16, ci, 8647661, 6)
	a = m.M
	b = m.StepsLeft
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	aU = cj
	goto ar
ae:
	cq = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	F = cq + (h + (l3 + 6))
	m.StepsLeft = b - 1
	l = Fn4978(m, F&-8+24)
	a = m.M
	b = m.StepsLeft
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = F
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(l))) = 94489280513
	G = l + 16
	H = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	if H != 0 {
		goto as
	}
at:
	aV = G + H
	if l3 != 0 {
		goto au
	}
av:
	aW = l3 + aV
	if h != 0 {
		goto aw
	}
ax:
	aX = h + aW
	ct = int32(*(*uint16)(unsafe.Add(a, _consts[18])))
	*(*uint16)(unsafe.Add(a, uint32(aX)+4)) = uint16(ct)
	cu = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*int32)(unsafe.Add(a, uint32(aX))) = cu
	cv = 0
	*(*uint8)(unsafe.Add(a, uint32(G+F))) = uint8(cv)
	t = l
	goto c
as:
	base.MemoryCopy(m, G, p, H)
	goto at
au:
	base.MemoryCopy(m, aV, l2, l3)
	goto av
aw:
	cs = *(*int32)(unsafe.Add(a, uint32(c)+32))
	base.MemoryCopy(m, aW, cs, h)
	goto ax
af:
	cw = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	cx = *(*int32)(unsafe.Add(a, uint32(c)+32))
	m.StepsLeft = b - 1
	cy = Fn4499(m, p, cw, cx, h, 8647661, 6)
	a = m.M
	b = m.StepsLeft
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	t = cy
	goto c
ag:
	m.StepsLeft = b - 1
	cA = Fn4499(m, l2, l3, aY, h, 8647664, 3)
	a = m.M
	b = m.StepsLeft
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	t = cA
	goto c
ai:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aZ | 32
	goto aj
al:
	a0 = *(*int32)(unsafe.Add(a, uint32(g)))
	cI = *(*int32)(unsafe.Add(a, uint32(a0)+20))
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)+56))
	m.StepsLeft = b - 1
	cK = m.T0[cJ].(func(*base.Module, int32) int32)(m, a0)
	a = m.M
	b = m.StepsLeft
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if cM == 8 {
		goto ay
	}
	a1 = 0
az:
	K = cK
	L = a1
	goto g
ak:
	cH = *(*int32)(unsafe.Add(a, uint32(g)))
	K = cH
	L = J
	goto g
ay:
	a1 = g
	goto az
am:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = a3 & -97
	goto an
t:
	a5 = *(*int32)(unsafe.Add(a, uint32(N)+12))
	O = *(*int32)(unsafe.Add(a, uint32(o)+12))
	P = a5 + O
	cQ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(cQ) <= uint32(P) {
		goto aA
	}
	a7 = a5
	a8 = N
aB:
	if O != 0 {
		goto aC
	}
aD:
	cU = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(cU)+12)) = P
	goto u
aA:
	m.StepsLeft = b - 1
	cR = Fn5011(m, l1, P, 0)
	a = m.M
	b = m.StepsLeft
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)))
	cT = *(*int32)(unsafe.Add(a, uint32(a6)+12))
	a7 = cT
	a8 = a6
	goto aB
aC:
	base.MemoryCopy(m, a7+a8+16, o+aD, O)
	goto aD
v:
	u = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	if Q != 0 {
		goto aE
	}
	S = u
aF:
	m.StepsLeft = b - 1
	cW = Fn5011(m, l1, S, 0)
	a = m.M
	b = m.StepsLeft
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	ba = *(*int32)(unsafe.Add(a, uint32(l1)))
	cY = *(*int32)(unsafe.Add(a, uint32(ba)+12))
	bb = cY
	bc = S
	bd = ba
aG:
	if u != 0 {
		goto aH
	}
aI:
	cZ = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(cZ)+12)) = bc
	goto w
aE:
	a9 = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	R = a9 + u
	cV = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(R) < uint32(cV) {
		bb = a9
		bc = R
		bd = Q
		goto aG
	}
	S = R
	goto aF
aH:
	base.MemoryCopy(m, bb+bd+16, p, u)
	goto aI
x:
	m.StepsLeft = b - 1
	Fn850(m, l1, a4, cP, C)
	a = m.M
	b = m.StepsLeft
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	goto I
y:
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	if T != 0 {
		goto aJ
	}
	V = l3
aK:
	m.StepsLeft = b - 1
	c2 = Fn5011(m, l1, V, 0)
	a = m.M
	b = m.StepsLeft
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l1)))
	c4 = *(*int32)(unsafe.Add(a, uint32(bf)+12))
	bg = V
	bh = bf
	bi = c4
aL:
	if l3 != 0 {
		goto aM
	}
aN:
	c5 = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(c5)+12)) = bg
	goto z
aJ:
	be = *(*int32)(unsafe.Add(a, uint32(T)+12))
	U = be + l3
	c1 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(U) < uint32(c1) {
		bg = U
		bh = T
		bi = be
		goto aL
	}
	V = U
	goto aK
aM:
	base.MemoryCopy(m, bh+bi+16, l2, l3)
	goto aN
A:
	bj = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+63)) = uint8(bj)
	v = bj - k
	W = aE
aO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bk = 10
	bl = base.I32_div_u_s(v, bk)
	c6 = v - bl*bk | 48
	*(*uint8)(unsafe.Add(a, uint32(W))) = uint8(c6)
	X = W - 1
	if 9 < uint32(v) {
		v = bl
		W = X
		goto aO
	}
	c7 = 45
	*(*uint8)(unsafe.Add(a, uint32(X))) = uint8(c7)
	Z = X
	goto C
D:
	bp = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	ab = bp + x
	da = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(ab) < uint32(da) {
		br = ab
		bs = aa
		bt = bp
		goto F
	}
	ac = ab
	goto E
G:
	base.MemoryCopy(m, bs+bt+16, Z, x)
	goto H
J:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)))
	if ad == 0 {
		goto aP
	}
	bu = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	ae = bu + 3
	df = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(ae) < uint32(df) {
		bw = ad
		bx = ae
		by = bu
		goto aQ
	}
	af = ae
aR:
	m.StepsLeft = b - 1
	dg = Fn5011(m, l1, af, 0)
	a = m.M
	b = m.StepsLeft
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	bv = *(*int32)(unsafe.Add(a, uint32(l1)))
	di = *(*int32)(unsafe.Add(a, uint32(bv)+12))
	bw = bv
	bx = af
	by = di
aQ:
	bz = bw + by
	dj = int32(*(*uint8)(unsafe.Add(a, _consts[20])))
	*(*uint8)(unsafe.Add(a, uint32(bz)+18)) = uint8(dj)
	dk = int32(*(*uint16)(unsafe.Add(a, _consts[21])))
	*(*uint16)(unsafe.Add(a, uint32(bz)+16)) = uint16(dk)
	dl = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(dl)+12)) = bx
	goto K
aP:
	af = 3
	goto aR
L:
	ai = 1
	goto N
S:
	bR = *(*int32)(unsafe.Add(a, uint32(j)))
	dY = *(*int32)(unsafe.Add(a, uint32(bR)+12))
	m.StepsLeft = b - 1
	Fn850(m, l1, bR+16, dY, C)
	a = m.M
	b = m.StepsLeft
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	goto b
T:
	base.Wasm_trap_unreachable()
	for {
	}
aS:
	dW = *(*int32)(unsafe.Add(a, uint32(bQ)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = dW
	m.StepsLeft = b - 1
	Fn4474(m, 8526267, c)
	a = m.M
	b = m.StepsLeft
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	goto b
U:
	bP = *(*int32)(unsafe.Add(a, uint32(j)))
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)+16))
	dV = *(*int32)(unsafe.Add(a, uint32(bQ)+308))
	if dV != 0 {
		j = bP + 48
		goto O
	}
	goto aS
P:
	aw = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aw == 0 {
		goto aT
	}
	dO = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	ax = dO + 1
	dP = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(ax) < uint32(dP) {
		bO = aw
		az = ax
		goto aU
	}
	ay = ax
aV:
	m.StepsLeft = b - 1
	dQ = Fn5011(m, l1, ay, 0)
	a = m.M
	b = m.StepsLeft
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	dS = *(*int32)(unsafe.Add(a, uint32(l1)))
	bO = dS
	az = ay
aU:
	dT = 49
	*(*uint8)(unsafe.Add(a, uint32(bO+az+15))) = uint8(dT)
	dU = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(dU)+12)) = az
	goto b
R:
	d0 = *(*float64)(unsafe.Add(a, uint32(j)))
	m.StepsLeft = b - 1
	n = Fn4666(m, d0)
	a = m.M
	b = m.StepsLeft
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	dE = *(*int32)(unsafe.Add(a, uint32(n)+12))
	m.StepsLeft = b - 1
	Fn850(m, l1, n+16, dE, C)
	a = m.M
	b = m.StepsLeft
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	bM = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if bM&64 != 0 {
		goto b
	}
	if bM&128 != 0 {
		goto aW
	}
	m.StepsLeft = b - 1
	Fn4930(m, n)
	a = m.M
	b = m.StepsLeft
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	goto b
Q:
	ak = *(*int32)(unsafe.Add(a, uint32(j)))
	if ak < 0 {
		goto aX
	}
	dw = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+63)) = uint8(dw)
	bE = q
	z = ak
aY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	an = bE - 1
	bF = 10
	bG = base.I32_div_u_s(z, bF)
	dx = z - bG*bF | 48
	*(*uint8)(unsafe.Add(a, uint32(an))) = uint8(dx)
	if 9 < uint32(z) {
		bE = an
		z = bG
		goto aY
	}
	ao = an
aZ:
	A = q - ao
	ap = *(*int32)(unsafe.Add(a, uint32(l1)))
	if ap != 0 {
		goto a0
	}
	ar = A
a1:
	m.StepsLeft = b - 1
	dz = Fn5011(m, l1, ar, 0)
	a = m.M
	b = m.StepsLeft
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	bI = *(*int32)(unsafe.Add(a, uint32(l1)))
	dB = *(*int32)(unsafe.Add(a, uint32(bI)+12))
	bJ = ar
	bK = bI
	bL = dB
a2:
	if A != 0 {
		goto a3
	}
a4:
	dC = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(dC)+12)) = bJ
	goto b
aX:
	bB = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+63)) = uint8(bB)
	al = aE
	y = bB - ak
a5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bC = 10
	bD = base.I32_div_u_s(y, bC)
	du = y - bD*bC | 48
	*(*uint8)(unsafe.Add(a, uint32(al))) = uint8(du)
	am = al - 1
	if 9 < uint32(y) {
		al = am
		y = bD
		goto a5
	}
	dv = 45
	*(*uint8)(unsafe.Add(a, uint32(am))) = uint8(dv)
	ao = am
	goto aZ
a0:
	bH = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	aq = bH + A
	dy = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(aq) < uint32(dy) {
		bJ = aq
		bK = ap
		bL = bH
		goto a2
	}
	ar = aq
	goto a1
a3:
	base.MemoryCopy(m, bK+bL+16, ao, A)
	goto a4
aW:
	m.StepsLeft = b - 1
	Fn10608(m, n)
	a = m.M
	b = m.StepsLeft
	goto b
V:
	au = 1
	goto X
aT:
	ay = 1
	goto aV
}
func Fn3175(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn3659(m *base.Module, l0 int32, l1 int32) int32 {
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
	*(*int32)(unsafe.Add(a, _consts[22])) = cU
m:
	m.StepsLeft = b
	return 1
n:
	m.StepsLeft = b
	return aL + 28 | 1
s:
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, _consts[22])) = aM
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
	Fn4630(m, q)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, _consts[23])) = l0
	S = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	r = *(*int32)(unsafe.Add(a, uint32(S)))
	a3 = *(*int32)(unsafe.Add(a, _consts[24]))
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
	Fn4630(m, N)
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
	Fn4646(m, g)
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
	Fn4630(m, n)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	goto b
H:
	m.StepsLeft = b - 1
	Fn4369(m, n)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	goto b
C:
	m.StepsLeft = b - 1
	Fn4369(m, q)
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
	*(*int32)(unsafe.Add(a, _consts[25])) = r
	T = 12716576
	*(*int32)(unsafe.Add(a, uint32(S))) = T
	U = T
	goto J
t:
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, _consts[22])) = a5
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
	Fn4630(m, u)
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
	*(*int32)(unsafe.Add(a, _consts[23])) = l0
j:
	v = *(*int32)(unsafe.Add(a, uint32(al)))
	bQ = *(*int32)(unsafe.Add(a, _consts[24]))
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
	Fn4630(m, Y)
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
	Fn4646(m, h)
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
	Fn3278(m, be)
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
	Fn3287(m, bg)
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
	Fn4630(m, af)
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
	Fn4646(m, i)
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
	Fn4630(m, o)
	a = m.M
	b = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	goto c
ad:
	m.StepsLeft = b - 1
	Fn4369(m, o)
	a = m.M
	b = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	goto c
T:
	m.StepsLeft = b - 1
	Fn4369(m, u)
	a = m.M
	b = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	goto c
U:
	bA = 12716200
	d = *(*int32)(unsafe.Add(a, _consts[26]))
	D = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bB = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, _consts[23])) = bB
	bC = *(*int32)(unsafe.Add(a, uint32(D)+4))
	*(*int32)(unsafe.Add(a, _consts[27])) = bC
	*(*int32)(unsafe.Add(a, _consts[26])) = D
	bD = *(*int32)(unsafe.Add(a, uint32(d)+4))
	am = bD - d
	if am == 16384 {
		goto ae
	}
	bJ = *(*int32)(unsafe.Add(a, _consts[28]))
	if 31 < uint32(bJ) {
		goto o
	}
	bK = *(*int32)(unsafe.Add(a, _consts[29]))
	if am == bK {
		bL = 12717308
		bM = *(*int32)(unsafe.Add(a, _consts[30]))
		*(*int32)(unsafe.Add(a, uint32(d)+8)) = bM
		*(*int32)(unsafe.Add(a, _consts[30])) = d
		bN = 12717312
		bO = *(*int32)(unsafe.Add(a, _consts[28]))
		*(*int32)(unsafe.Add(a, _consts[28])) = bO + 1
		goto j
	}
o:
	m.StepsLeft = b - 1
	Fn4930(m, d)
	a = m.M
	b = m.StepsLeft
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	goto j
ae:
	bE = *(*int32)(unsafe.Add(a, _consts[31]))
	if 31 < uint32(bE) {
		goto o
	}
	bF = 12717316
	bG = *(*int32)(unsafe.Add(a, _consts[32]))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bG
	*(*int32)(unsafe.Add(a, _consts[32])) = d
	bH = 12717320
	bI = *(*int32)(unsafe.Add(a, _consts[31]))
	*(*int32)(unsafe.Add(a, _consts[31])) = bI + 1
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
	*(*int32)(unsafe.Add(a, _consts[25])) = v
	an = 12716576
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
	Fn159(m, aq)
	a = m.M
	b = m.StepsLeft
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	bW = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	Fn154(m, bW)
	a = m.M
	b = m.StepsLeft
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	bY = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	Fn4976(m, bY)
	a = m.M
	b = m.StepsLeft
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, _consts[22])) = j
	if E&262144 != 0 {
		goto aj
	}
	*(*int32)(unsafe.Add(a, _consts[23])) = l0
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
	ck = *(*int32)(unsafe.Add(a, _consts[24]))
	if ck != 0 {
		goto al
	}
	m.StepsLeft = b
	return w + 28 | 1
ah:
	m.StepsLeft = b - 1
	Fn3223(m, l0)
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
	b0 = 12716200
	e = *(*int32)(unsafe.Add(a, _consts[26]))
	F = *(*int32)(unsafe.Add(a, uint32(e)+8))
	b1 = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, _consts[23])) = b1
	b2 = *(*int32)(unsafe.Add(a, uint32(F)+4))
	*(*int32)(unsafe.Add(a, _consts[27])) = b2
	*(*int32)(unsafe.Add(a, _consts[26])) = F
	b3 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ar = b3 - e
	if ar == 16384 {
		goto am
	}
	b9 = *(*int32)(unsafe.Add(a, _consts[28]))
	if 31 < uint32(b9) {
		goto q
	}
	ca = *(*int32)(unsafe.Add(a, _consts[29]))
	if ar == ca {
		cb = 12717308
		cc = *(*int32)(unsafe.Add(a, _consts[30]))
		*(*int32)(unsafe.Add(a, uint32(e)+8)) = cc
		*(*int32)(unsafe.Add(a, _consts[30])) = e
		cd = 12717312
		ce = *(*int32)(unsafe.Add(a, _consts[28]))
		*(*int32)(unsafe.Add(a, _consts[28])) = ce + 1
		goto k
	}
q:
	m.StepsLeft = b - 1
	Fn4930(m, e)
	a = m.M
	b = m.StepsLeft
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	goto k
am:
	b4 = *(*int32)(unsafe.Add(a, _consts[31]))
	if 31 < uint32(b4) {
		goto q
	}
	b5 = 12717316
	b6 = *(*int32)(unsafe.Add(a, _consts[32]))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = b6
	*(*int32)(unsafe.Add(a, _consts[32])) = e
	b7 = 12717320
	b8 = *(*int32)(unsafe.Add(a, _consts[31]))
	*(*int32)(unsafe.Add(a, _consts[31])) = b8 + 1
	goto k
ak:
	m.StepsLeft = b - 1
	Fn3222(m, j)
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
	*(*int32)(unsafe.Add(a, _consts[25])) = w
	as = 12716576
	*(*int32)(unsafe.Add(a, uint32(j))) = as
	at = as
	goto ao
v:
	cm = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, _consts[22])) = cm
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
	Fn3287(m, cH)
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
	Fn4630(m, z)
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
	Fn4630(m, ax)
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
	Fn4646(m, k)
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
	Fn3278(m, cv)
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
	Fn4630(m, aE)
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
	Fn4646(m, l)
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
	Fn4369(m, z)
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
	Fn3223(m, l0)
	a = m.M
	b = m.StepsLeft
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	goto x
y:
	m.StepsLeft = b - 1
	Fn3222(m, f)
	a = m.M
	b = m.StepsLeft
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn3991(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn3722(m, z, l0)
	a = m.M
	b = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	g = 12715888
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
		aw = 8510066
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
	bB = Fn667(m, L)
	a = m.M
	b = m.StepsLeft
	A = bB
h:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = A
	m.StepsLeft = b - 1
	Fn4472(m, 8497314, c+16)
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
	Fn4646(m, bH)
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
	Fn4646(m, bN)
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
	bS = *(*int32)(unsafe.Add(a, _consts[27]))
	aE = *(*int32)(unsafe.Add(a, _consts[23]))
	if uint32(R) < uint32((bS-aE)>>(uint(aD)%32)) {
		goto I
	}
	bU = *(*int32)(unsafe.Add(a, uint32(n)))
	m.StepsLeft = b - 1
	aF = Fn3284(m, bU, 0, R)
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
	Fn4470(m, aM, 8415242, aM)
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
	Fn4646(m, cd)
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
	aw = 8535465
	goto r
D:
	A = 8542427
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
	Fn4646(m, dt)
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
		a4 = 8510066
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
	cG = Fn667(m, ab)
	a = m.M
	b = m.StepsLeft
	E = cG
l:
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	m.StepsLeft = b - 1
	Fn4472(m, 8497476, c)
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
	Fn4646(m, cM)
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
	Fn4646(m, cS)
	a = m.M
	b = m.StepsLeft
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	goto b
X:
	m.StepsLeft = b - 1
	Fn3722(m, s, l0)
	a = m.M
	b = m.StepsLeft
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	e = 12715888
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
	*(*int32)(unsafe.Add(a, _consts[23])) = aE + R<<4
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
	Fn3259(m, o, aP)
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
	u = Fn4954(m)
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
	aJ = Fn3289(m, n, t, c+44, c+32)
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
	Fn4646(m, b6)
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
	cV = *(*int32)(unsafe.Add(a, _consts[27]))
	ba = *(*int32)(unsafe.Add(a, _consts[23]))
	if uint32(G) < uint32((cV-ba)>>4) {
		goto am
	}
	cX = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	bb = Fn3284(m, cX, 0, G)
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
	Fn3259(m, p, x)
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
	y = Fn4954(m)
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
	cA = Fn695(m, e, c+32, 3)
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
	a4 = 8535465
	goto t
U:
	E = 8542427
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
	Fn4646(m, dn)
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
	*(*int32)(unsafe.Add(a, _consts[23])) = ba + G<<4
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
func Fn4128(m *base.Module, l0 int32, l1 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(c))) = 10397548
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
	eG = Fn4533(m, f)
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
	Fn3227(m, cH, r, aj, e)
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
	aT = Fn4508(m, C-x+1)
	a = m.M
	b = m.StepsLeft
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(c))) = aT
	m.StepsLeft = b - 1
	Fn4514(m, aT)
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
	bn = Fn3216(m, K, 388)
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
	da = *(*int32)(unsafe.Add(a, _consts[22]))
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
	dr = Fn3241(m, am, dq)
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
	bc = Fn3216(m, G, 388)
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
	cN = Fn3241(m, cK, cM)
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
	cQ = *(*int32)(unsafe.Add(a, _consts[33]))
	a9 = *(*int32)(unsafe.Add(a, uint32(G)))
	if uint32(int32(uint32(a9-1)>>2)) < uint32(cQ) {
		goto ar
	}
as:
	m.StepsLeft = b - 1
	bb = Fn3209(m, G, 0, 128)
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
	cR = *(*int32)(unsafe.Add(a, _consts[34]))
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
	cZ = *(*int32)(unsafe.Add(a, _consts[33]))
	bk = *(*int32)(unsafe.Add(a, uint32(K)))
	if uint32(int32(uint32(bk-1)>>2)) < uint32(cZ) {
		goto av
	}
aw:
	m.StepsLeft = b - 1
	bm = Fn3209(m, K, 0, 128)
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
	c0 = *(*int32)(unsafe.Add(a, _consts[34]))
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
	c7 = Fn769(m, h, A, A, A, A, A)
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
	dl = *(*int32)(unsafe.Add(a, _consts[22]))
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
	dn = Fn3229(m, ar, h, ay, 0)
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
	Fn3227(m, dL, u, bL, g)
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
	dE = Fn4533(m, f)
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
	b6 = Fn3216(m, Y, 388)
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
	ee = *(*int32)(unsafe.Add(a, _consts[22]))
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
	eA = Fn4539(m, ez, dJ, g)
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
	ev = Fn3241(m, aE, eu)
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
	bV = Fn3216(m, U, 388)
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
	dR = Fn3241(m, dO, dQ)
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
	dU = *(*int32)(unsafe.Add(a, _consts[33]))
	bS = *(*int32)(unsafe.Add(a, uint32(U)))
	if uint32(int32(uint32(bS-1)>>2)) < uint32(dU) {
		goto a6
	}
a7:
	m.StepsLeft = b - 1
	bU = Fn3209(m, U, 0, 128)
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
	dV = *(*int32)(unsafe.Add(a, _consts[34]))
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
	d3 = *(*int32)(unsafe.Add(a, _consts[33]))
	b3 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if uint32(int32(uint32(b3-1)>>2)) < uint32(d3) {
		goto ba
	}
bb:
	m.StepsLeft = b - 1
	b5 = Fn3209(m, Y, 0, 128)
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
	d4 = *(*int32)(unsafe.Add(a, _consts[34]))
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
	eb = Fn769(m, i, B, B, B, B, B)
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
	ep = *(*int32)(unsafe.Add(a, _consts[22]))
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
	er = Fn3229(m, aJ, i, aQ, 0)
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
	eR = Fn4539(m, eQ, eN, q)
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
func Fn4378(m *base.Module, l0 int32) int32 {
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
	ap = Fn4575(m, 12716524, bx)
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
	bL = *(*int32)(unsafe.Add(a, _consts[34]))
	bM = *(*int32)(unsafe.Add(a, uint32(bL+av)))
	aw = bM
I:
	bN = *(*int32)(unsafe.Add(a, uint32(aw)))
	m.StepsLeft = b - 1
	ax = Fn4978(m, au<<4)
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
	am = Fn4575(m, 12716524, bu)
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
	Fn4630(m, bq)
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
	Fn4470(m, bn, 8489806, bn)
	a = m.M
	b = m.StepsLeft
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4369(m, c)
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
	B = Fn4963(m)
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
	Fn3205(m, X, cv, cw, C, 1, h+-32, Y, Y)
	a = m.M
	b = m.StepsLeft
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	cy = *(*int32)(unsafe.Add(a, _consts[24]))
	if cy == 0 {
		goto T
	}
U:
	dw = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = dw | -1073741824
	m.StepsLeft = b - 1
	Fn4379(m, c, q, g)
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
	as = Fn4978(m, ar<<4)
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
	y = Fn4963(m)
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
	Fn3205(m, T, b0, b1, h+-16, 1, h+-32, z, z)
	a = m.M
	b = m.StepsLeft
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	b3 = *(*int32)(unsafe.Add(a, _consts[24]))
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
	Fn4630(m, aJ)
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
	Fn4630(m, aP)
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
	Fn4379(m, c, k, f)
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
	Fn4379(m, c, k, f)
	a = m.M
	b = m.StepsLeft
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4647(m, h+-16)
	a = m.M
	b = m.StepsLeft
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4472(m, 8536292, 0)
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
	Fn4565(m, f)
	a = m.M
	b = m.StepsLeft
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
g:
	m.StepsLeft = b - 1
	Fn4374(m, c)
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
	Fn4930(m, k)
	a = m.M
	b = m.StepsLeft
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	goto w
ae:
	m.StepsLeft = b - 1
	Fn4646(m, i)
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
	Fn4565(m, g)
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
	Fn4470(m, a3, 8424599, a3)
	a = m.M
	b = m.StepsLeft
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
z:
	m.StepsLeft = b - 1
	Fn4647(m, h+-16)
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
		aV = 8510066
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
	cG = Fn667(m, Z)
	a = m.M
	b = m.StepsLeft
	D = cG
i:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = D
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = cB
	m.StepsLeft = b - 1
	Fn4472(m, 8590358, h+-48)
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
	aV = 8535465
	goto A
as:
	D = 8542427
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
		bj = 8510066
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
	dr = Fn667(m, ak)
	a = m.M
	b = m.StepsLeft
	I = dr
j:
	ds = *(*int32)(unsafe.Add(a, uint32(c)+16))
	dt = *(*int32)(unsafe.Add(a, uint32(ds)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = dt
	*(*int32)(unsafe.Add(a, uint32(e))) = I
	m.StepsLeft = b - 1
	Fn4472(m, 8683745, e)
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
	Fn4630(m, l)
	a = m.M
	b = m.StepsLeft
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
l:
	m.StepsLeft = b - 1
	Fn708(m, d)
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
	Fn4630(m, n)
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
	Fn4647(m, d+24)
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
	Fn4357(m, c)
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
	Fn4369(m, l)
	a = m.M
	b = m.StepsLeft
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	goto l
aH:
	m.StepsLeft = b - 1
	Fn4369(m, n)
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
	Fn4630(m, bc)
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
	Fn4930(m, q)
	a = m.M
	b = m.StepsLeft
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	goto y
aO:
	m.StepsLeft = b - 1
	Fn4646(m, j)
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
	Fn4358(m, c, bf)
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
	bj = 8535465
	goto B
ax:
	I = 8542427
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
func Fn4785(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, bp, d, c, h, bq, br, ah, bs, ai, bt, aj, bu, bv, ak, bw int32
	var bx, by, al, bz, am, bA, an, bB, ao, ap, aq, ar, bC, bD, bE, bF int32
	var bG, bH, as, bI, at, bJ, I, bK, au, bL, av, aw, bM, ax, bN, bO int32
	var ay, az, bP, aA, bQ, bR, bS, bT, bU, aB, bV, bW, bX, bY, J, bZ int32
	var b0, b1, aC, b2, K, b3, b4, b5, b6, b7, b8, b9, aD, ca, aE, cb int32
	var cc, cd, ce, aF, cf, cg, aG, aH, ch, aI, aJ, ci, cj, ck, cl, aK int32
	var L, cm, N, cn, co, cp, cq, cr, o, cs, i, ct, cu, cv, p, x int32
	var cw, cx, cy, aL, cz, aM, cA, aN, aO, y, cB, cC, k, O, cD, aP int32
	var cE, j, f, P, Q, cF, aQ, z, aR, q, cG, R, S, aS, aT, l int32
	var A, cH, cI, aU, n, B, cJ, cK, cL, aV, cM, aW, cN, aX, aY, C int32
	var cO, cP, T, aZ, cQ, cR, U, V, cS, a0, W, a1, D, E, cT, a2 int32
	var cU, cV, a3, X, a4, Y, a5, r, Z, cW, a6, cX, cY, a7, aa, cZ int32
	var c0, ab, c1, c2, c3, F, a8, c4, c5, c6, c7, c8, c9, da, a9, db int32
	var dc, s, dd, de, df, dg, dh, di, ba, dj, bb, dk, dl, ac, dm, dn int32
	var bc, do, t, dp, dq, dr, ds, dt, du, bd, dv, dw, dx, dy, ad, ae int32
	var dz, dA, dB, dC, dD, be, af, dE, dF, dG, dH, dI, dJ, dK, bf, dL int32
	var g, bg, e, u, dM, dN, bh, dO, dP, v, dQ, dR, dS, dT, G, dU int32
	var bi, ag, dV, bj, dW, dX, dY, dZ, bk, H, bl, d0, d1, d2, d3, d4 int32
	var bm, bn, d5, d6, bo float64
	_, _, _ = bD, bF, cQ
	w = 0
	bp = m.G0
	d = bp - 32
	m.G0 = d
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if c == w {
		goto b
	}
	h = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	switch h - 512 {
	case 0:
		goto y
	case 1, 2:
		goto z
	case 3, 6, 7, 8, 14, 16, 17:
		goto b
	case 4:
		goto l
	case 5:
		goto A
	case 9:
		goto B
	case 10, 11:
		goto C
	case 12, 13:
		goto D
	case 15:
		goto E
	case 18:
		goto F
	default:
	}
	switch h - 257 {
	case 0:
		goto G
	case 1:
		goto b
	case 2, 3:
		goto H
	case 4:
		goto I
	default:
	}
	switch h - 128 {
	case 0:
		goto J
	case 1:
		goto K
	default:
	}
	switch h - 770 {
	case 0:
		goto l
	case 1:
		goto L
	default:
	}
	if h == 0 {
		goto M
	}
	if h == 269 {
		goto N
	}
	if h == 275 {
		goto O
	}
	if h == 549 {
		goto P
	}
	if h != 1028 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4785(m, c+20)
	a = m.M
	b = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
b:
	m.G0 = d + 32
	m.StepsLeft = b
	return
Q:
	m.StepsLeft = b - 1
	Fn4466(m, 64, 8580070, 0)
	a = m.M
	b = m.StepsLeft
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
R:
	m.StepsLeft = b - 1
	Fn4466(m, 64, 8529462, 0)
	a = m.M
	b = m.StepsLeft
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.StepsLeft = b - 1
	Fn602(m, c)
	a = m.M
	b = m.StepsLeft
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	d1 = Fn578(m, d+16)
	a = m.M
	b = m.StepsLeft
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = d1
	goto b
I:
	dJ = int32(*(*uint16)(unsafe.Add(a, uint32(c)+2)))
	if dJ == 1 {
		goto Q
	}
	m.StepsLeft = b - 1
	Fn4785(m, c+8)
	a = m.M
	b = m.StepsLeft
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	bf = *(*int32)(unsafe.Add(a, uint32(c)+8))
	dL = int32(*(*uint16)(unsafe.Add(a, uint32(bf))))
	if dL != 64 {
		goto b
	}
	g = d + 16
	bg = int32(*(*uint16)(unsafe.Add(a, uint32(c)+2)))
	e = bf + 8
	u = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if u != 5 {
		goto m
	}
	bm = *(*float64)(unsafe.Add(a, uint32(e)))
	if base.F64_eq(bm, bm) != 0 {
		goto m
	}
	bl = 0
S:
	if bl == 0 {
		goto b
	}
	goto c
z:
	m.StepsLeft = b - 1
	Fn4785(m, c+8)
	a = m.M
	b = m.StepsLeft
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4785(m, c+12)
	a = m.M
	b = m.StepsLeft
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	goto b
P:
	m.StepsLeft = b - 1
	Fn4785(m, c+12)
	a = m.M
	b = m.StepsLeft
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	goto b
l:
	dD = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if dD != 516 {
		goto T
	}
	be = 12
U:
	af = *(*int32)(unsafe.Add(a, uint32(be+c)))
	if af == 0 {
		goto b
	}
	dE = int32(*(*uint16)(unsafe.Add(a, uint32(af))))
	if dE != 3 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4785(m, af+16)
	a = m.M
	b = m.StepsLeft
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	goto b
E:
	m.StepsLeft = b - 1
	Fn4785(m, c+8)
	a = m.M
	b = m.StepsLeft
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4785(m, c+12)
	a = m.M
	b = m.StepsLeft
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	goto b
J:
	ad = 0
	ae = c + 12
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dz = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(dz) <= uint32(ad) {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4785(m, ae)
	a = m.M
	b = m.StepsLeft
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	ad = ad + 1
	ae = ae + 4
	goto V
O:
	dw = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	dx = Fn4796(m, d+16, dw)
	a = m.M
	b = m.StepsLeft
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	if dx != 0 {
		goto c
	}
	goto b
A:
	bb = c + 8
	m.StepsLeft = b - 1
	Fn4785(m, bb)
	a = m.M
	b = m.StepsLeft
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4785(m, c+12)
	a = m.M
	b = m.StepsLeft
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)+12))
	dm = int32(*(*uint16)(unsafe.Add(a, uint32(ac))))
	if dm != 64 {
		goto b
	}
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+16)))
	if dn != 6 {
		goto b
	}
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	do = int32(*(*uint16)(unsafe.Add(a, uint32(bc))))
	if do != 64 {
		goto b
	}
	m.StepsLeft = b - 1
	t = Fn4794(m, bc)
	a = m.M
	b = m.StepsLeft
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	dq = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	m.StepsLeft = b - 1
	dr = Fn4795(m, d+16, t, dq)
	a = m.M
	b = m.StepsLeft
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(t)+4)))
	if dt&64 != 0 {
		goto n
	}
	du = *(*int32)(unsafe.Add(a, uint32(t)))
	bd = du - 1
	*(*int32)(unsafe.Add(a, uint32(t))) = bd
	if bd != 0 {
		goto n
	}
	m.StepsLeft = b - 1
	Fn4930(m, t)
	a = m.M
	b = m.StepsLeft
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
n:
	if dr != 0 {
		goto c
	}
	goto b
G:
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	db = *(*int32)(unsafe.Add(a, uint32(a9)+8))
	dc = int32(*(*uint16)(unsafe.Add(a, uint32(a9)+2)))
	m.StepsLeft = b - 1
	s = Fn4792(m, db, dc, d+12)
	a = m.M
	b = m.StepsLeft
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	de = int32(*(*uint8)(unsafe.Add(a, uint32(d)+12)))
	m.StepsLeft = b - 1
	df = Fn4793(m, d+16, s, de)
	a = m.M
	b = m.StepsLeft
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(s)+4)))
	if dh&64 != 0 {
		goto o
	}
	di = *(*int32)(unsafe.Add(a, uint32(s)))
	ba = di - 1
	*(*int32)(unsafe.Add(a, uint32(s))) = ba
	if ba != 0 {
		goto o
	}
	m.StepsLeft = b - 1
	Fn4930(m, s)
	a = m.M
	b = m.StepsLeft
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
o:
	if df != 0 {
		goto c
	}
	goto b
M:
	m.StepsLeft = b - 1
	c9 = Fn4791(m, d+16, c)
	a = m.M
	b = m.StepsLeft
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	if c9 != 0 {
		goto c
	}
	goto b
K:
	m.StepsLeft = b - 1
	c7 = Fn4790(m, d+16, c)
	a = m.M
	b = m.StepsLeft
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	if c7 != 0 {
		goto c
	}
	goto b
y:
	cl = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if cl == 0 {
		goto R
	}
	aK = c + 12
	L = c + 8
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if cm&1 == 0 {
		goto p
	}
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	cn = int32(*(*uint16)(unsafe.Add(a, uint32(N))))
	if cn != 512 {
		goto p
	}
	co = int32(*(*uint16)(unsafe.Add(a, uint32(N)+2)))
	cp = co | 1
	*(*uint16)(unsafe.Add(a, uint32(N)+2)) = uint16(cp)
p:
	m.StepsLeft = b - 1
	Fn4785(m, L)
	a = m.M
	b = m.StepsLeft
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4785(m, aK)
	a = m.M
	b = m.StepsLeft
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(L)))
	cs = int32(*(*uint16)(unsafe.Add(a, uint32(o))))
	if cs != 64 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(aK)))
	ct = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	if ct != 64 {
		goto b
	}
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(o)+16)))
	switch cu - 6 {
	case 0:
		goto W
	case 1:
		goto X
	default:
		goto b
	}
L:
	aD = c + 8
	m.StepsLeft = b - 1
	Fn4785(m, aD)
	a = m.M
	b = m.StepsLeft
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cb = int32(*(*uint16)(unsafe.Add(a, uint32(aE))))
	if cb != 64 {
		goto Y
	}
	aF = 8
	m.StepsLeft = b - 1
	cf = Fn4685(m, aE+aF)
	a = m.M
	b = m.StepsLeft
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	if cf != 0 {
		goto Z
	}
	aG = aF
aa:
	aH = aD + aG
	ch = *(*int32)(unsafe.Add(a, uint32(aH)))
	if ch != 0 {
		goto ab
	}
	aI = -4
ac:
	aJ = aH + aI
	ci = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = 0
	m.StepsLeft = b - 1
	Fn602(m, c)
	a = m.M
	b = m.StepsLeft
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = ci
	m.StepsLeft = b - 1
	Fn4785(m, l0)
	a = m.M
	b = m.StepsLeft
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	goto b
F:
	J = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bZ = int32(*(*uint16)(unsafe.Add(a, uint32(J))))
	if bZ == 512 {
		goto ad
	}
ae:
	aC = c + 8
	m.StepsLeft = b - 1
	Fn4785(m, aC)
	a = m.M
	b = m.StepsLeft
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(aC)))
	b3 = int32(*(*uint16)(unsafe.Add(a, uint32(K))))
	if b3 != 64 {
		goto af
	}
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(K)+16)))
	if b5 == 1 {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = K
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	m.StepsLeft = b - 1
	Fn602(m, c)
	a = m.M
	b = m.StepsLeft
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	goto b
H:
	m.StepsLeft = b - 1
	Fn4785(m, c+8)
	a = m.M
	b = m.StepsLeft
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bV = int32(*(*uint16)(unsafe.Add(a, uint32(aB))))
	if bV != 64 {
		goto b
	}
	bW = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	m.StepsLeft = b - 1
	bX = Fn4789(m, d+16, bW, aB+8)
	a = m.M
	b = m.StepsLeft
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	if bX != 0 {
		goto c
	}
	goto b
N:
	m.StepsLeft = b - 1
	Fn4785(m, c+8)
	a = m.M
	b = m.StepsLeft
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bQ = int32(*(*uint16)(unsafe.Add(a, uint32(aA))))
	if bQ != 64 {
		goto b
	}
	bR = int32(*(*uint16)(unsafe.Add(a, uint32(c)+2)))
	m.StepsLeft = b - 1
	bS = Fn4788(m, d+16, bR, aA+8)
	a = m.M
	b = m.StepsLeft
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	if bS != 0 {
		goto c
	}
	goto b
D:
	m.StepsLeft = b - 1
	Fn4785(m, c+8)
	a = m.M
	b = m.StepsLeft
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	as = c + 12
	m.StepsLeft = b - 1
	Fn4785(m, as)
	a = m.M
	b = m.StepsLeft
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bJ = int32(*(*uint16)(unsafe.Add(a, uint32(at))))
	if bJ != 64 {
		goto b
	}
	m.StepsLeft = b - 1
	I = Fn4685(m, at+8)
	a = m.M
	b = m.StepsLeft
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	au = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	bL = base.B2i32(au == 525)
	if I^bL == 0 {
		goto ah
	}
	aw = *(*int32)(unsafe.Add(a, uint32(as)))
	bM = int32(*(*uint16)(unsafe.Add(a, uint32(aw))))
	if bM != 64 {
		goto b
	}
	m.StepsLeft = b - 1
	ax = Fn4685(m, aw+8)
	a = m.M
	b = m.StepsLeft
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	bO = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if bO == 525 {
		goto ai
	}
	if I&ax != 0 {
		goto aj
	}
	az = 2
ak:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = az
	goto c
C:
	m.StepsLeft = b - 1
	Fn4785(m, c+8)
	a = m.M
	b = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	al = c + 12
	m.StepsLeft = b - 1
	Fn4785(m, al)
	a = m.M
	b = m.StepsLeft
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bA = int32(*(*uint16)(unsafe.Add(a, uint32(am))))
	if bA != 64 {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(al)))
	bB = int32(*(*uint16)(unsafe.Add(a, uint32(an))))
	if bB != 64 {
		goto b
	}
	ao = d + 16
	ap = 8
	aq = an + ap
	ar = am + ap
	bC = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if bC == 522 {
		goto al
	}
	m.StepsLeft = b - 1
	bF = Fn4715(m, ao, aq, ar)
	a = m.M
	b = m.StepsLeft
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
am:
	goto c
B:
	m.StepsLeft = b - 1
	Fn4785(m, c+8)
	a = m.M
	b = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	ah = c + 12
	m.StepsLeft = b - 1
	Fn4785(m, ah)
	a = m.M
	b = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bt = int32(*(*uint16)(unsafe.Add(a, uint32(ai))))
	if bt != 64 {
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, uint32(ah)))
	bu = int32(*(*uint16)(unsafe.Add(a, uint32(aj))))
	if bu != 64 {
		goto b
	}
	bv = int32(*(*uint16)(unsafe.Add(a, uint32(c)+2)))
	ak = 8
	m.StepsLeft = b - 1
	bw = Fn4787(m, d+16, bv, ai+ak, aj+ak)
	a = m.M
	b = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	if bw != 0 {
		goto c
	}
	goto b
a:
	m.StepsLeft = b
	return
al:
	m.StepsLeft = b - 1
	bD = Fn4714(m, ao, aq, ar)
	a = m.M
	b = m.StepsLeft
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	goto am
ah:
	if au == 525 {
		goto an
	}
	av = 2
ao:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = av
	goto c
an:
	av = 3
	goto ao
ai:
	if (I|ax)&1 != 0 {
		goto ap
	}
	ay = 2
aq:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = ay
	goto c
ap:
	ay = 3
	goto aq
aj:
	az = 3
	goto ak
ad:
	b0 = int32(*(*uint16)(unsafe.Add(a, uint32(J)+2)))
	b1 = b0 | 1
	*(*uint16)(unsafe.Add(a, uint32(J)+2)) = uint16(b1)
	goto ae
af:
	m.StepsLeft = b - 1
	Fn4785(m, c+12)
	a = m.M
	b = m.StepsLeft
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	goto b
ag:
	m.StepsLeft = b - 1
	Fn4785(m, c+12)
	a = m.M
	b = m.StepsLeft
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(l0))) = b7
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	m.StepsLeft = b - 1
	Fn602(m, c)
	a = m.M
	b = m.StepsLeft
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	goto b
Y:
	cc = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if cc != 0 {
		goto ar
	}
as:
	m.StepsLeft = b - 1
	Fn4785(m, c+16)
	a = m.M
	b = m.StepsLeft
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	goto b
ar:
	m.StepsLeft = b - 1
	Fn4785(m, c+12)
	a = m.M
	b = m.StepsLeft
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	goto as
Z:
	aG = 4
	goto aa
ab:
	aI = 0
	goto ac
W:
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	switch cY - 4 {
	case 0:
		goto at
	default:
		goto b
	case 2:
		goto au
	}
X:
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	switch cv - 4 {
	case 0:
		goto av
	default:
		goto b
	case 2:
	}
	j = *(*int32)(unsafe.Add(a, uint32(o)+8))
	f = *(*int32)(unsafe.Add(a, uint32(i)+8))
	P = int32(*(*int8)(unsafe.Add(a, uint32(f)+16)))
	if 57 < P {
		goto e
	}
	Q = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if P <= 47 {
		goto aw
	}
ax:
	aQ = 16
	z = f + aQ
	aR = d + aQ
	q = 0
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	R = base.B2i32(cG == 45)
	S = int32(*(*int8)(unsafe.Add(a, uint32(z+R))))
	if base.B2i32(S == 48)&base.B2i32(2 <= uint32(Q)) != 0 {
		n = q
		goto d
	}
	aS = Q - R
	aT = 10
	if base.B2i32(aT < aS)|base.B2i32(aS == aT)&base.B2i32(51 <= S) != 0 {
		n = q
		goto d
	}
	l = S - 48
	A = R + 1
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = l
	if Q == A {
		goto az
	}
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(z+A))))
	aU = (cI - 48) & 255
	if 9 < uint32(aU) {
		n = q
		goto d
	}
	l = l*10 + aU
	A = A + 1
	goto ay
av:
	p = *(*int32)(unsafe.Add(a, uint32(o)+8))
	x = *(*int32)(unsafe.Add(a, uint32(i)+8))
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	if cw&4 != 0 {
		goto aA
	}
	aM = *(*int32)(unsafe.Add(a, uint32(p)+16))
	cA = *(*int32)(unsafe.Add(a, uint32(p)+12))
	aN = aM + (cA|x)<<2
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	if aO == -1 {
		goto g
	}
	y = aO + aM
	cB = *(*int32)(unsafe.Add(a, uint32(y)+16))
	if x == cB {
		goto aC
	}
aD:
	aN = y + 12
	goto aB
aE:
	if k == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(k)))
	cD = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = aP
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = cD
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = O
	if aP&65280 == 0 {
		goto c
	}
	cE = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(O))) = cE + 1
	goto c
h:
	goto aE
g:
	k = 0
	goto h
aA:
	cx = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if uint32(cx) <= uint32(x) {
		goto g
	}
	cy = *(*int32)(unsafe.Add(a, uint32(p)+16))
	aL = cy + x<<4
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(aL)+8)))
	if cz != 0 {
		k = aL
		goto h
	}
	goto g
aC:
	cC = *(*int32)(unsafe.Add(a, uint32(y)+20))
	if cC == 0 {
		k = y
		goto h
	}
	goto aD
q:
	if r == 0 {
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(r)))
	cW = *(*int32)(unsafe.Add(a, uint32(r)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = a6
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = cW
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = Z
	if a6&65280 == 0 {
		goto c
	}
	cX = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = cX + 1
	goto c
e:
	aZ = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if aZ == 0 {
		goto aF
	}
	U = aZ
aG:
	V = *(*int32)(unsafe.Add(a, uint32(j)+16))
	cS = *(*int32)(unsafe.Add(a, uint32(j)+12))
	a0 = *(*int32)(unsafe.Add(a, uint32(V+(cS|U)<<2)))
	if a0 == -1 {
		goto r
	}
	W = a0 + V
	a1 = *(*int32)(unsafe.Add(a, uint32(W)+20))
	if a1 == f {
		Y = W
		goto s
	}
	D = W
	E = a1
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cT = *(*int32)(unsafe.Add(a, uint32(D)+16))
	if base.B2i32(E == 0)|base.B2i32(cT != U) != 0 {
		goto t
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(E)+12))
	cU = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if a2 != cU {
		goto t
	}
	m.StepsLeft = b - 1
	cV = Fn10583(m, E+16, f+16, a2)
	a = m.M
	b = m.StepsLeft
	if cV == 0 {
		Y = D
		goto s
	}
t:
	a3 = *(*int32)(unsafe.Add(a, uint32(D)+12))
	if a3 == -1 {
		goto r
	}
	X = a3 + V
	a4 = *(*int32)(unsafe.Add(a, uint32(X)+20))
	if a4 != f {
		D = X
		E = a4
		goto aH
	}
	Y = X
s:
	a5 = Y
aI:
	r = a5
	goto q
aw:
	if P != 45 {
		goto e
	}
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(f)+17)))
	if uint32((cF-58)&255) < 246 {
		goto e
	}
	goto ax
aJ:
	if n == 0 {
		goto e
	}
	B = *(*int32)(unsafe.Add(a, uint32(d)+16))
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if cJ&4 != 0 {
		goto aK
	}
	aW = *(*int32)(unsafe.Add(a, uint32(j)+16))
	cN = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aX = aW + (cN|B)<<2
aL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	if aY == -1 {
		goto i
	}
	C = aY + aW
	cO = *(*int32)(unsafe.Add(a, uint32(C)+16))
	if B == cO {
		goto aM
	}
aN:
	aX = C + 12
	goto aL
d:
	goto aJ
az:
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if cH == 45 {
		goto aO
	}
	if l < 0 {
		n = q
		goto d
	}
aP:
	n = 1
	goto d
aO:
	if l-1 < 0 {
		n = q
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = 0 - l
	goto aP
aQ:
	r = T
	goto q
j:
	goto aQ
i:
	T = 0
	goto j
aK:
	cK = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if uint32(cK) <= uint32(B) {
		goto i
	}
	cL = *(*int32)(unsafe.Add(a, uint32(j)+16))
	aV = cL + B<<4
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(aV)+8)))
	if cM != 0 {
		T = aV
		goto j
	}
	goto i
aM:
	cP = *(*int32)(unsafe.Add(a, uint32(C)+20))
	if cP == 0 {
		T = C
		goto j
	}
	goto aN
aF:
	m.StepsLeft = b - 1
	cQ = Fn4485(m, f)
	a = m.M
	b = m.StepsLeft
	cR = *(*int32)(unsafe.Add(a, uint32(f)+8))
	U = cR
	goto aG
r:
	a5 = 0
	goto aI
u:
	if F < 0 {
		goto b
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	c4 = *(*int32)(unsafe.Add(a, uint32(a8)+12))
	if uint32(c4) <= uint32(F) {
		goto b
	}
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(F+a8)+16)))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 6
	c6 = *(*int32)(unsafe.Add(a, uint32(c5<<2)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = c6
	goto c
au:
	aa = *(*int32)(unsafe.Add(a, uint32(i)+8))
	cZ = int32(*(*int8)(unsafe.Add(a, uint32(aa)+16)))
	if 57 < cZ {
		goto b
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	ab = 0
	m.StepsLeft = b - 1
	c1 = Fn4653(m, aa+16, c0, d+12, ab, 1, ab, ab)
	a = m.M
	b = m.StepsLeft
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	if c1 != 4 {
		goto b
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	F = c3
	goto u
at:
	a7 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = a7
	F = a7
	goto u
T:
	be = 16
	goto U
m:
	switch bg - 4 {
	case 0:
		goto aR
	case 1:
		goto aS
	case 2:
		goto aT
	case 3:
		goto aU
	default:
	}
	if bg != 18 {
		H = w
		goto k
	}
	m.StepsLeft = b - 1
	dM = Fn4685(m, e)
	a = m.M
	b = m.StepsLeft
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	if dM != 0 {
		goto aV
	}
	bh = 2
aW:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = bh
f:
	H = 1
k:
	bl = H
	goto S
v:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(g))) = bk
	goto f
w:
	m.StepsLeft = b - 1
	dY = Fn4660(m, e, 0)
	a = m.M
	b = m.StepsLeft
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	bk = dY
	goto v
aU:
	ag = *(*int32)(unsafe.Add(a, uint32(e)))
	dV = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = bj
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = dV
	*(*int32)(unsafe.Add(a, uint32(g))) = ag
	if bj&65280 != 0 {
		goto aX
	}
aY:
	m.StepsLeft = b - 1
	Fn4669(m, g)
	a = m.M
	b = m.StepsLeft
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	goto f
aT:
	switch u - 5 {
	case 0, 2:
		H = w
		goto k
	case 1:
		goto aZ
	default:
	}
	m.StepsLeft = b - 1
	dS = Fn4671(m, e)
	a = m.M
	b = m.StepsLeft
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	G = dS
x:
	*(*int32)(unsafe.Add(a, uint32(g))) = G
	dU = *(*int32)(unsafe.Add(a, uint32(G)+4))
	if dU&64 != 0 {
		goto a0
	}
	bi = 262
a1:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = bi
	goto f
aS:
	if u == 5 {
		goto a2
	}
	m.StepsLeft = b - 1
	d6 = Fn4670(m, e)
	a = m.M
	b = m.StepsLeft
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	bo = d6
a3:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(g))) = bo
	goto f
aR:
	if u == 5 {
		goto a4
	}
	if u != 4 {
		goto w
	}
	dO = *(*int32)(unsafe.Add(a, uint32(e)))
	bk = dO
	goto v
aV:
	bh = 3
	goto aW
a4:
	bn = *(*float64)(unsafe.Add(a, uint32(e)))
	if base.F64_gt(bn, float64(2.147483647e+09))|base.F64_lt(bn, float64(-2.147483648e+09)) != 0 {
		H = w
		goto k
	}
	goto w
a2:
	d5 = *(*float64)(unsafe.Add(a, uint32(e)))
	bo = d5
	goto a3
aZ:
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(v)+4)))
	if dQ&64 != 0 {
		G = v
		goto x
	}
	dR = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = dR + 1
	G = v
	goto x
a0:
	bi = 6
	goto a1
aX:
	dW = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = dW + 1
	goto aY
}
func Fn4917(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	Y = Fn4776(m, 0, i, d, 0)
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
	Fn4466(m, 64, 8528040, 0)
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
	Fn4814(m, d, e)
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
	cS = Fn4829(m, d, e, Q, 0)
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
	E = Fn4777(m)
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
	a1 = Fn4505(m)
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
	cF = Fn4536(m, aq, p, d)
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
	cz = Fn10583(m, aY+16, 8626981, 7)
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
	Fn4466(m, 64, 8566045, 0)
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
	Fn4466(m, 64, 8415242, 0)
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
	Fn4466(m, 64, 8527857, 0)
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
	Fn4466(m, 64, 8528040, 0)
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
	Fn4466(m, 64, 8432300, 0)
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
	o = Fn4751(m, b7+8)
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
	Fn4814(m, d, b4)
	a = m.M
	b = m.StepsLeft
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	Z = 0
	m.StepsLeft = b - 1
	aJ = Fn4776(m, Z, 165, d, Z)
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
	Fn4466(m, 64, 8408299, 0)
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
	cf = Fn4777(m)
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
	Fn4466(m, 64, 8408299, 0)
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
	cu = Fn10583(m, aX+16, 8626981, 7)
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
	cM = Fn4811(m, d+28)
	a = m.M
	b = m.StepsLeft
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = cM
	a2 = *(*int32)(unsafe.Add(a, _consts[35]))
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
	G = Fn4777(m)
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
	dD = Fn4829(m, d, e, 4, 1)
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
	bm = Fn4845(m, bl)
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
	dc = Fn4829(m, d, e, bv, bv)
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
	de = Fn4829(m, d, e, bw, bw)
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
	*(*int32)(unsafe.Add(a, _consts[36])) = dj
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
	dn = *(*int32)(unsafe.Add(a, _consts[37]))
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
	dp = Fn10583(m, ay+bA, az+bA, bz)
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
	dt = Fn4816(m, d, e, 0)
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
	dq = Fn4776(m, d, 184, bC, bC)
	a = m.M
	b = m.StepsLeft
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	bD = *(*int32)(unsafe.Add(a, _consts[35]))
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
	dA = Fn4811(m, d+28)
	a = m.M
	b = m.StepsLeft
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = dA
	bE = *(*int32)(unsafe.Add(a, _consts[35]))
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
	dY = Fn4811(m, d+28)
	a = m.M
	b = m.StepsLeft
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = dY
	bT = *(*int32)(unsafe.Add(a, _consts[35]))
	bU = *(*int32)(unsafe.Add(a, uint32(bT)+56))
	*(*int32)(unsafe.Add(a, uint32(bT)+56)) = bU + 8
	bV = bU
	goto D
bi:
	dX = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = dX + 1
	goto bj
}
func Fn5080(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aO = Fn5056(m, l0)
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
	X = 8635708
	*(*int32)(unsafe.Add(a, uint32(r))) = X
	Y = -1
	i = 0
	m.StepsLeft = b - 1
	ba = Fn5494(m, i, i, i, i, i, 14, V, 3, i, X, W, i, a9-W, 8735765, r)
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
	Fn5484(m, s, s, s, 14, s)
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
	Fn5484(m, E, E, E, 14, E)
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
	Fn5484(m, D, D, D, 14, D)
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
	Fn5062(m, l0, Z, 0, l2, aa, aa)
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
	cn = *(*int32)(unsafe.Add(a, _consts[38]))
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
	aq = Fn5056(m, l0)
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
	Fn5062(m, l0, bt, 0, ao, ap, ap)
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
	Fn5062(m, l0, bn, 0, ai, aj, aj)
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
	Fn5062(m, l0, bq, 0, al, am, am)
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
	Fn5062(m, l0, ab, 0, l2, ag, ag)
	a = m.M
	b = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	goto c
J:
	m.StepsLeft = b - 1
	F = Fn5056(m, l0)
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
	Fn5062(m, l0, bj, 0, ae, af, af)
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
	Fn5062(m, l0, ab, 0, F, ac, ac)
	a = m.M
	b = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	goto L
M:
	m.StepsLeft = b - 1
	G = Fn5056(m, l0)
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
	H = Fn5056(m, l0)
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
	I = Fn5056(m, l0)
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
	J = Fn5056(m, l0)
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
	bz = *(*int32)(unsafe.Add(a, _consts[39]))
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
	bC = *(*int32)(unsafe.Add(a, _consts[39]))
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
	Fn5484(m, w, w, w, 14, w)
	a = m.M
	b = m.StepsLeft
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
Q:
	m.StepsLeft = b - 1
	Fn5066(m, c)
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
	bZ = Fn5080(m, l0, bY, ax, f)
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
	x = Fn5081(m, l0)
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
	Fn5062(m, l0, az, 0, aD, x, -1)
	a = m.M
	b = m.StepsLeft
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
V:
	m.StepsLeft = b - 1
	Fn5062(m, l0, az, 0, k, -1, x)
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
	Fn5062(m, l0, cj, 0, k, aJ, aJ)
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
	y = Fn5081(m, l0)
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
	Fn5062(m, l0, cd, 0, k, -1, y)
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
	Fn5062(m, l0, cf, 0, aH, y, -1)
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
	Fn5484(m, t, t, t, 14, t)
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
	bK = *(*int32)(unsafe.Add(a, _consts[39]))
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
	av = Fn5022(m, au)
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
	Fn5484(m, v, v, v, 14, v)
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
	bR = *(*int32)(unsafe.Add(a, _consts[40]))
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
	Fn5484(m, u, u, u, 14, u)
	a = m.M
	b = m.StepsLeft
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	goto m
ae:
	bP = *(*int32)(unsafe.Add(a, _consts[40]))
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
	Fn5066(m, f)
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
	L = Fn5056(m, l0)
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
	N = Fn5056(m, l0)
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
	Fn5484(m, z, z, z, 14, z)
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
	aQ = Fn5056(m, l0)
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
	Fn5062(m, l0, l1, 0, Q, aP, aP)
	a = m.M
	b = m.StepsLeft
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = Q
	m.StepsLeft = b - 1
	Fn5066(m, l3)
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
	Fn5062(m, l0, l1, l3, g, aX, aX)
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
	cL = *(*int32)(unsafe.Add(a, _consts[38]))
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
	R = Fn5056(m, l0)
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
	Fn5062(m, l0, R, 0, A, aS, aS)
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
	Fn5062(m, l0, l1, 0, g, a2, a2)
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
	Fn5062(m, l0, g, l3, g, a1, a1)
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
	Fn5062(m, l0, l1, 0, g, aZ, aZ)
	a = m.M
	b = m.StepsLeft
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	a0 = -1
	m.StepsLeft = b - 1
	Fn5062(m, l0, g, l3, g, a0, a0)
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
	Fn5062(m, l0, l1, 0, g, aY, aY)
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
	Fn5484(m, B, B, B, 14, B)
	a = m.M
	b = m.StepsLeft
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	d = -1
	goto b
}
func Fn5169(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, aw, a5, a6, cY, ax, cZ, l, c0, a7, c1, c2, a8, a9, c3, ba int32
	var e, bb, ay, bc, bd, be, c4, q, bf, H, bg, c5, bh, I, c6, az int32
	var c7, c8, bi, c9, bj, aA, bk, bl, bm, J, aB, da, bn, K, ae, r int32
	var db, L, dc, dd, bo, bp, bq, aC, s, de, br, bs, bt, bu, aD, df int32
	var N, dg, bv, n, bw, aE, dh, di, af, aF, x, o, ag, z, dj, bx int32
	var ah, by, O, bz, dk, dl, bA, aG, A, P, ai, bB, dm, dn, Q, R int32
	var aj, bC, t, do, bD, dp, S, aH, aI, bE, dq, bF, bG, dr, d, ds int32
	var ak, dt, du, dv, aJ, aK, bH, bI, dw, bJ, bK, dx, dy, bL, dz, bM int32
	var dA, c, dB, bN, dC, dD, dE, dF, dG, bO, dH, bP, dI, bQ, dJ, bR int32
	var dK, bS, dL, bT, dM, bU, dN, bV, dO, dP, bW, dQ, bX, dR, bY, dS int32
	var bZ, dT, b0, dU, b1, dV, b2, dW, b3, dX, b4, dY, b5, dZ, b6, d0 int32
	var b7, d1, b8, d2, b9, ca, d3, cb, d4, cc, d5, cd, d6, ce, d7, cf int32
	var d8, cg, d9, ch, ea, ci, cj, eb, ec, ck, ed, ee, cl, ef, cm, eg int32
	var cn, eh, co, ei, ej, cp, ek, cq, el, cr, em, en, al, eo, ep, cs int32
	var eq, er, aL, ct, es, cu, et, aM, eu, cv, aN, ev, T, aO, cw, B int32
	var cx, aP, am, ew, ex, ey, cy, ez, aQ, aR, eA, u, eB, cz, cA, aS int32
	var eC, eD, eE, eF, cB, eG, cC, an, aT, ao, cD, eH, eI, cE, cF, cG int32
	var ap, eJ, aU, v, aV, eK, eL, aq, aW, y, p, ar, C, eM, cH, as int32
	var cI, U, cJ, eN, eO, cK, aX, D, V, at, cL, eP, eQ, W, X, au int32
	var cM, w, eR, cN, eS, cO, eT, cP, eU, eV, cQ, eW, cR, eX, cS, eY int32
	var cT, E, F, G, aY, g, h, i, j, k, eZ, aZ, a0, a1, a2, e0 int32
	var cU, cV, cW, e1, a3, a4, av, cX, Y, Z, aa, e2, e3, e4, e5 int32
	var ab, ac, ad int64
	_ = dv
	f = 0
	aw = 1
	if l2 == f {
		av = aw
		goto k
	}
	a5 = 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = a5
	if l0 == a5 {
		av = aw
		goto k
	}
	if l1 == 0 {
		goto T
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if ax == 0 {
		e = f
		goto s
	}
	cZ = *(*int32)(unsafe.Add(a, _consts[39]))
	m.StepsLeft = b - 1
	l = m.T0[cZ].(func(*base.Module, int32) int32)(m, 44)
	a = m.M
	b = m.StepsLeft
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	if l == 0 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(l)+40)) = 0
	ab = 0
	*(*int64)(unsafe.Add(a, uint32(l)+32)) = ab
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = ab
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = ab
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = ab
	*(*int64)(unsafe.Add(a, uint32(l))) = ab
	m.StepsLeft = b - 1
	a7 = Fn5151(m, l, l0)
	a = m.M
	b = m.StepsLeft
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	if a7 != 0 {
		goto V
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(l)))
	if c2 == 0 {
		e = l
		goto s
	}
	a8 = 0
	m.StepsLeft = b - 1
	a9 = Fn5022(m, l0)
	a = m.M
	b = m.StepsLeft
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	if a9 != 0 {
		goto W
	}
	ba = -1
X:
	g = 0
	h = a8
	i = ba
	j = l
	k = a9
b:
	m.StepsLeft = b - 1
	Fn5152(m, j)
	a = m.M
	b = m.StepsLeft
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
	aZ = g
	a0 = h
	a1 = i
	a2 = k
Y:
	if aZ != 0 {
		goto Z
	}
t:
	if a0 == 0 {
		a3 = a1
		a4 = a2
		goto u
	}
	cU = a0
	cV = a1
	cW = a2
aa:
	m.StepsLeft = b - 1
	Fn5152(m, cU)
	a = m.M
	b = m.StepsLeft
	e1 = m.ExcPending
	if e1 != 0 {
		goto a
	}
	a3 = cV
	a4 = cW
u:
	*(*int32)(unsafe.Add(a, uint32(l2))) = a4
	av = a3
k:
	m.StepsLeft = b
	return av
d:
	e2 = *(*int32)(unsafe.Add(a, _consts[40]))
	m.StepsLeft = b - 1
	m.T0[e2].(func(*base.Module, int32))(m, Z)
	a = m.M
	b = m.StepsLeft
	e3 = m.ExcPending
	if e3 != 0 {
		goto a
	}
	e4 = *(*int32)(unsafe.Add(a, _consts[40]))
	m.StepsLeft = b - 1
	m.T0[e4].(func(*base.Module, int32))(m, Y)
	a = m.M
	b = m.StepsLeft
	e5 = m.ExcPending
	if e5 != 0 {
		goto a
	}
	m.StepsLeft = b
	return aa
v:
	cX = 0
	Y = cX
	Z = cX
	aa = -1
	goto d
T:
	m.StepsLeft = b - 1
	a6 = Fn5022(m, l0)
	a = m.M
	b = m.StepsLeft
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	if a6 == 0 {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = a6
	m.StepsLeft = b
	return 0
a:
	m.StepsLeft = b
	return 0
ab:
	m.StepsLeft = b
	return -1
s:
	bb = 8682406
	if base.B2i32(l1 == 0)|0 != 0 {
		goto l
	}
	m.StepsLeft = b - 1
	ay = Fn10596(m, bb)
	a = m.M
	b = m.StepsLeft
	if ay <= 0 {
		goto ac
	}
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if bc == 0 {
		goto l
	}
	bd = 0
	if bd < ay {
		goto ad
	}
	be = bd
ae:
	c4 = int32(*(*uint8)(unsafe.Add(a, _consts[41])))
	q = l1
	bf = bc
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bf&255 != c4 {
		goto w
	}
	if q == bb {
		goto ag
	}
	H = 0
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(q+H))))
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(H)+uint32(_consts[41]))))
	if bg != c5 {
		goto w
	}
	if H == be-1 {
		goto ai
	}
	if bg != 0 {
		H = H + 1
		goto ah
	}
	I = q
f:
	if I == 0 {
		goto aj
	}
	bG = -1
	dr = *(*int32)(unsafe.Add(a, _consts[39]))
	m.StepsLeft = b - 1
	d = m.T0[dr].(func(*base.Module, int32) int32)(m, 44)
	a = m.M
	b = m.StepsLeft
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	if d == 0 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = 0
	ac = 0
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = ac
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = ac
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = ac
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = ac
	*(*int64)(unsafe.Add(a, uint32(d))) = ac
	m.StepsLeft = b - 1
	ak = Fn5151(m, d, l1)
	a = m.M
	b = m.StepsLeft
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	if ak != 0 {
		goto al
	}
	if ax == 0 {
		goto am
	}
	dA = *(*int32)(unsafe.Add(a, _consts[39]))
	m.StepsLeft = b - 1
	c = m.T0[dA].(func(*base.Module, int32) int32)(m, 44)
	a = m.M
	b = m.StepsLeft
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	if c == 0 {
		E = d
		F = bG
		G = f
		goto e
	}
	bN = 0
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = bN
	ad = 0
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = ad
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ad
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ad
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ad
	*(*int64)(unsafe.Add(a, uint32(c))) = ad
	dC = *(*int32)(unsafe.Add(a, uint32(e)))
	if dC == bN {
		goto an
	}
	m.StepsLeft = b - 1
	b8 = Fn5165(m, e)
	a = m.M
	b = m.StepsLeft
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	if b8 != 0 {
		goto ao
	}
	b9 = -1
ap:
	g = d
	h = c
	i = b9
	j = e
	k = b8
	goto b
U:
	a3 = -1
	a4 = f
	goto u
V:
	cU = l
	cV = a7
	cW = f
	goto aa
W:
	ba = a8
	goto X
l:
	I = 0
	goto f
ac:
	I = l1
	goto f
ad:
	be = ay
	goto ae
w:
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(q)+1)))
	if bh != 0 {
		q = q + 1
		bf = bh
		goto af
	}
	goto l
ag:
	I = q
	goto f
ai:
	I = q
	goto f
aj:
	m.StepsLeft = b - 1
	Fn5152(m, e)
	a = m.M
	b = m.StepsLeft
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	az = 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = az
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if c7 == az {
		goto aq
	}
	if l0 == 0 {
		goto x
	}
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if bj == 0 {
		goto x
	}
	aA = l0
	bk = bj
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 35 == bk {
		goto as
	}
	bl = aA + 1
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(bl))))
	if bm != 0 {
		aA = bl
		bk = bm
		goto ar
	}
x:
	J = 0
at:
	if J != 0 {
		goto au
	}
	bn = l0
	K = az
av:
	ae = -1
	m.StepsLeft = b - 1
	r = Fn5160(m, bn, ae)
	a = m.M
	b = m.StepsLeft
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	if r == 0 {
		Y = 0
		Z = K
		aa = ae
		goto d
	}
	L = 0
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if dc == L {
		S = L
		goto y
	}
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if dd == 47 {
		S = L
		goto y
	}
	if l1 == 0 {
		goto aw
	}
	m.StepsLeft = b - 1
	bo = Fn10596(m, l1)
	a = m.M
	b = m.StepsLeft
	bp = 0
	if bp < bo {
		goto ax
	}
	bq = bp
ay:
	aC = bq
az:
	if aC <= 0 {
		n = L
		goto m
	}
	s = aC
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	de = int32(*(*uint8)(unsafe.Add(a, uint32(s+l1-1))))
	if de != 47 {
		goto aB
	}
	if r == 0 {
		goto aC
	}
	m.StepsLeft = b - 1
	bs = Fn10596(m, r)
	a = m.M
	b = m.StepsLeft
	bt = 0
	if bt < bs {
		goto aD
	}
	bu = bt
aE:
	aD = bu
aF:
	df = *(*int32)(unsafe.Add(a, _consts[39]))
	m.StepsLeft = b - 1
	N = m.T0[df].(func(*base.Module, int32) int32)(m, aD+s+1)
	a = m.M
	b = m.StepsLeft
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	if N == 0 {
		goto aG
	}
	if s != 0 {
		goto aH
	}
aI:
	bv = aD + 1
	if bv == 0 {
		n = N
		goto m
	}
	base.MemoryCopy(m, s+N, r, bv)
	n = N
m:
	bw = 0
	if n == bw {
		goto z
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if aE != 0 {
		goto aJ
	}
z:
	S = n
y:
	if S != 0 {
		goto aK
	}
	aH = 0
aL:
	if S != 0 {
		goto aM
	}
	aI = r
aN:
	if J != 0 {
		goto aO
	}
	bF = aI
aP:
	*(*int32)(unsafe.Add(a, uint32(l2))) = bF
	Y = aH
	Z = K
	aa = 0
	goto d
aq:
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if c8 == 0 {
		av = aw
		goto k
	}
	m.StepsLeft = b - 1
	bi = Fn5022(m, l1)
	a = m.M
	b = m.StepsLeft
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	if bi == 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = bi
	m.StepsLeft = b
	return 0
as:
	J = aA
	goto at
au:
	m.StepsLeft = b - 1
	aB = Fn5021(m, l0, J-l0)
	a = m.M
	b = m.StepsLeft
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	if aB == 0 {
		goto v
	}
	bn = aB
	K = aB
	goto av
aw:
	aC = 0
	goto az
ax:
	bq = bo
	goto ay
aB:
	br = 1
	if br < s {
		s = s - br
		goto aA
	}
	n = L
	goto m
aC:
	aD = 0
	goto aF
aD:
	bu = bs
	goto aE
aG:
	Y = r
	Z = K
	aa = ae
	goto d
aH:
	base.MemoryCopy(m, N, l1, s)
	goto aI
aJ:
	if aE == 47 {
		goto aQ
	}
	af = n
	aF = aE
aR:
	if aF == 0 {
		t = af
		goto g
	}
	x = af
	o = af
	ag = aF
	z = bw
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	switch ag - 46 {
	case 0:
		goto aS
	case 1:
		goto aT
	default:
	}
B:
	aG = z + 1
aU:
	A = x
	P = o + 1
	ai = ag
aV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ai != 0 {
		goto aW
	}
	Q = A
	R = P - 1
	aj = aG
n:
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if bC != 0 {
		x = Q
		o = R
		ag = bC
		z = aj
		goto A
	}
	t = Q
g:
	if 0|base.B2i32(uint32(n) < uint32(t)) != 0 {
		goto aX
	}
	do = 46
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(do)
	bD = t + 1
aY:
	dp = 0
	*(*uint8)(unsafe.Add(a, uint32(bD))) = uint8(dp)
	goto z
aQ:
	dh = 47
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(dh)
	di = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1)))
	af = n + 1
	aF = di
	goto aR
aS:
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	switch bx - 46 {
	case 0:
		goto aZ
	case 1:
		bA = 2
		goto C
	default:
	}
	if bx == 0 {
		t = x
		goto g
	}
	goto B
aT:
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	o = o + 1
	ag = dj
	goto A
C:
	Q = x
	R = o + bA
	aj = z
	goto n
aZ:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(o)+2)))
	if ah != 0 {
		goto a0
	}
	by = 0
a1:
	if by != 0 {
		goto B
	}
	if 0 < z {
		goto a2
	}
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if dl != 47 {
		aG = z
		goto aU
	}
	if ah == 0 {
		t = x
		goto g
	}
	bA = 3
	goto C
a0:
	by = base.B2i32(ah != 47)
	goto a1
a2:
	O = x - 2
a3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bz = O + 1
	if uint32(n) < uint32(bz) {
		goto a4
	}
a5:
	if ah == 0 {
		goto a6
	}
	Q = bz
	R = o + 3
	aj = z - 1
	goto n
a4:
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if dk != 47 {
		O = O - 1
		goto a3
	}
	goto a5
a6:
	t = O + 1
	goto g
a7:
	dn = 47
	*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(dn)
	Q = A + 1
	R = P
	aj = aG
	goto n
aW:
	if ai == 47 {
		goto a7
	}
	*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(ai)
	bB = 1
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	A = A + bB
	P = P + bB
	ai = dm
	goto aV
aX:
	bD = t
	goto aY
aK:
	aH = r
	goto aL
aM:
	aI = S
	goto aN
aO:
	m.StepsLeft = b - 1
	bE = Fn5036(m, aI, J)
	a = m.M
	b = m.StepsLeft
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	if bE == 0 {
		Y = aH
		Z = K
		aa = ae
		goto d
	}
	bF = bE
	goto aP
e:
	aY = 0
	if e == aY {
		aZ = E
		a0 = aY
		a1 = F
		a2 = G
		goto Y
	}
	g = E
	h = aY
	i = F
	j = e
	k = G
	goto b
ak:
	E = 0
	F = bG
	G = f
	goto e
al:
	m.StepsLeft = b - 1
	Fn5152(m, d)
	a = m.M
	b = m.StepsLeft
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	dv = base.B2i32(ak < 0)
	if ak < 0 {
		goto a8
	}
	aJ = 1
a9:
	if ak < 0 {
		goto ba
	}
	aK = 0
	if ax == aK {
		E = aK
		F = aJ
		G = f
		goto e
	}
	bH = 0
	m.StepsLeft = b - 1
	bI = Fn5165(m, e)
	a = m.M
	b = m.StepsLeft
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	if bI != 0 {
		goto bb
	}
	bJ = -1
bc:
	g = aK
	h = bH
	i = bJ
	j = e
	k = bI
	goto b
a8:
	aJ = -1
	goto a9
ba:
	E = 0
	F = aJ
	G = f
	goto e
bb:
	bJ = bH
	goto bc
am:
	bK = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if bK != 0 {
		goto bd
	}
be:
	m.StepsLeft = b - 1
	bL = Fn5165(m, d)
	a = m.M
	b = m.StepsLeft
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	if bL != 0 {
		goto bf
	}
	bM = -1
bg:
	E = d
	F = bM
	G = bL
	goto e
bd:
	dx = *(*int32)(unsafe.Add(a, _consts[40]))
	m.StepsLeft = b - 1
	m.T0[dx].(func(*base.Module, int32))(m, bK)
	a = m.M
	b = m.StepsLeft
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 0
	goto be
bf:
	bM = 0
	goto bg
c:
	m.StepsLeft = b - 1
	cS = Fn5165(m, c)
	a = m.M
	b = m.StepsLeft
	eY = m.ExcPending
	if eY != 0 {
		goto a
	}
	if cS != 0 {
		goto bh
	}
	cT = -1
bi:
	g = d
	h = c
	i = cT
	j = e
	k = cS
	goto b
h:
	ca = *(*int32)(unsafe.Add(a, uint32(d)))
	if ca == 0 {
		goto D
	}
	d3 = *(*int32)(unsafe.Add(a, _consts[42]))
	m.StepsLeft = b - 1
	cb = m.T0[d3].(func(*base.Module, int32) int32)(m, ca)
	a = m.M
	b = m.StepsLeft
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cb
	if cb != 0 {
		goto D
	}
	g = d
	h = c
	i = -1
	j = e
	k = f
	goto b
an:
	dD = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if dD != 0 {
		goto h
	}
	dE = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if dE != 0 {
		goto h
	}
	dF = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if dF != 0 {
		goto h
	}
	dG = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if dG != 0 {
		goto h
	}
	bO = *(*int32)(unsafe.Add(a, uint32(d)))
	if bO == 0 {
		goto bj
	}
	dH = *(*int32)(unsafe.Add(a, _consts[42]))
	m.StepsLeft = b - 1
	bP = m.T0[dH].(func(*base.Module, int32) int32)(m, bO)
	a = m.M
	b = m.StepsLeft
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bP
	if bP == 0 {
		g = d
		h = c
		i = -1
		j = e
		k = f
		goto b
	}
bj:
	bQ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bQ != 0 {
		goto bk
	}
	bS = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if bS == 0 {
		goto E
	}
	dL = *(*int32)(unsafe.Add(a, _consts[42]))
	m.StepsLeft = b - 1
	bT = m.T0[dL].(func(*base.Module, int32) int32)(m, bS)
	a = m.M
	b = m.StepsLeft
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bT
	if bT != 0 {
		goto E
	}
	g = d
	h = c
	i = -1
	j = e
	k = f
	goto b
F:
	bW = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if bW == 0 {
		goto G
	}
	dQ = *(*int32)(unsafe.Add(a, _consts[42]))
	m.StepsLeft = b - 1
	bX = m.T0[dQ].(func(*base.Module, int32) int32)(m, bW)
	a = m.M
	b = m.StepsLeft
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bX
	if bX != 0 {
		goto G
	}
	g = d
	h = c
	i = -1
	j = e
	k = f
	goto b
bk:
	dJ = *(*int32)(unsafe.Add(a, _consts[42]))
	m.StepsLeft = b - 1
	bR = m.T0[dJ].(func(*base.Module, int32) int32)(m, bQ)
	a = m.M
	b = m.StepsLeft
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bR
	if bR != 0 {
		goto F
	}
	g = d
	h = c
	i = -1
	j = e
	k = f
	goto b
E:
	bU = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if bU == 0 {
		goto bl
	}
	dN = *(*int32)(unsafe.Add(a, _consts[42]))
	m.StepsLeft = b - 1
	bV = m.T0[dN].(func(*base.Module, int32) int32)(m, bU)
	a = m.M
	b = m.StepsLeft
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bV
	if bV == 0 {
		g = d
		h = c
		i = -1
		j = e
		k = f
		goto b
	}
bl:
	dP = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = dP
	goto F
G:
	bY = *(*int32)(unsafe.Add(a, uint32(e)+40))
	if bY != 0 {
		goto bm
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if b0 != 0 {
		goto bn
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(d)+40))
	if b2 != 0 {
		goto bo
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if b4 == 0 {
		goto i
	}
	dY = *(*int32)(unsafe.Add(a, _consts[42]))
	m.StepsLeft = b - 1
	b5 = m.T0[dY].(func(*base.Module, int32) int32)(m, b4)
	a = m.M
	b = m.StepsLeft
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = b5
	if b5 == 0 {
		g = d
		h = c
		i = -1
		j = e
		k = f
		goto b
	}
i:
	b6 = *(*int32)(unsafe.Add(a, uint32(e)+32))
	if b6 == 0 {
		goto c
	}
	d0 = *(*int32)(unsafe.Add(a, _consts[42]))
	m.StepsLeft = b - 1
	b7 = m.T0[d0].(func(*base.Module, int32) int32)(m, b6)
	a = m.M
	b = m.StepsLeft
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = b7
	if b7 != 0 {
		goto c
	}
	g = d
	h = c
	i = -1
	j = e
	k = f
	goto b
bm:
	dS = *(*int32)(unsafe.Add(a, _consts[42]))
	m.StepsLeft = b - 1
	bZ = m.T0[dS].(func(*base.Module, int32) int32)(m, bY)
	a = m.M
	b = m.StepsLeft
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = bZ
	if bZ != 0 {
		goto i
	}
	g = d
	h = c
	i = -1
	j = e
	k = f
	goto b
bn:
	dU = *(*int32)(unsafe.Add(a, _consts[42]))
	m.StepsLeft = b - 1
	b1 = m.T0[dU].(func(*base.Module, int32) int32)(m, b0)
	a = m.M
	b = m.StepsLeft
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = b1
	if b1 != 0 {
		goto i
	}
	g = d
	h = c
	i = -1
	j = e
	k = f
	goto b
bo:
	dW = *(*int32)(unsafe.Add(a, _consts[42]))
	m.StepsLeft = b - 1
	b3 = m.T0[dW].(func(*base.Module, int32) int32)(m, b2)
	a = m.M
	b = m.StepsLeft
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = b3
	if b3 != 0 {
		goto i
	}
	g = d
	h = c
	i = -1
	j = e
	k = f
	goto b
ao:
	b9 = 0
	goto ap
D:
	cc = *(*int32)(unsafe.Add(a, uint32(e)+40))
	if cc != 0 {
		goto bp
	}
	ce = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if ce == 0 {
		goto H
	}
	d7 = *(*int32)(unsafe.Add(a, _consts[42]))
	m.StepsLeft = b - 1
	cf = m.T0[d7].(func(*base.Module, int32) int32)(m, ce)
	a = m.M
	b = m.StepsLeft
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = cf
	if cf == 0 {
		g = d
		h = c
		i = -1
		j = e
		k = f
		goto b
	}
H:
	cg = *(*int32)(unsafe.Add(a, uint32(e)+32))
	if cg == 0 {
		goto I
	}
	d9 = *(*int32)(unsafe.Add(a, _consts[42]))
	m.StepsLeft = b - 1
	ch = m.T0[d9].(func(*base.Module, int32) int32)(m, cg)
	a = m.M
	b = m.StepsLeft
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = ch
	if ch != 0 {
		goto I
	}
	g = d
	h = c
	i = -1
	j = e
	k = f
	goto b
bp:
	d5 = *(*int32)(unsafe.Add(a, _consts[42]))
	m.StepsLeft = b - 1
	cd = m.T0[d5].(func(*base.Module, int32) int32)(m, cc)
	a = m.M
	b = m.StepsLeft
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = cd
	if cd != 0 {
		goto H
	}
	g = d
	h = c
	i = -1
	j = e
	k = f
	goto b
I:
	ci = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if ci == 0 {
		goto bq
	}
	ec = *(*int32)(unsafe.Add(a, _consts[42]))
	m.StepsLeft = b - 1
	ck = m.T0[ec].(func(*base.Module, int32) int32)(m, ci)
	a = m.M
	b = m.StepsLeft
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ck
	if ck == 0 {
		g = d
		h = c
		i = -1
		j = e
		k = f
		goto b
	}
br:
	cQ = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if cQ == 0 {
		goto c
	}
	eW = *(*int32)(unsafe.Add(a, _consts[42]))
	m.StepsLeft = b - 1
	cR = m.T0[eW].(func(*base.Module, int32) int32)(m, cQ)
	a = m.M
	b = m.StepsLeft
	eX = m.ExcPending
	if eX != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = cR
	if cR != 0 {
		goto c
	}
	g = d
	h = c
	i = -1
	j = e
	k = f
	goto b
J:
	cO = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if cO == 0 {
		goto K
	}
	eT = *(*int32)(unsafe.Add(a, _consts[42]))
	m.StepsLeft = b - 1
	cP = m.T0[eT].(func(*base.Module, int32) int32)(m, cO)
	a = m.M
	b = m.StepsLeft
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = cP
	if cP != 0 {
		goto K
	}
	g = d
	h = c
	i = -1
	j = e
	k = f
	goto b
bs:
	cm = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if cm != 0 {
		goto bt
	}
	co = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if co == 0 {
		goto bu
	}
	ej = *(*int32)(unsafe.Add(a, _consts[42]))
	m.StepsLeft = b - 1
	cp = m.T0[ej].(func(*base.Module, int32) int32)(m, co)
	a = m.M
	b = m.StepsLeft
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = cp
	if cp != 0 {
		goto L
	}
	g = d
	h = c
	i = -1
	j = e
	k = f
	goto b
bv:
	ee = *(*int32)(unsafe.Add(a, _consts[42]))
	m.StepsLeft = b - 1
	cl = m.T0[ee].(func(*base.Module, int32) int32)(m, cj)
	a = m.M
	b = m.StepsLeft
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = cl
	if cl != 0 {
		goto J
	}
	g = d
	h = c
	i = -1
	j = e
	k = f
	goto b
bq:
	cj = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if cj != 0 {
		goto bv
	}
	eb = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if eb == 0 {
		goto bs
	}
	goto J
o:
	al = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if al != 0 {
		goto bw
	}
	aL = 2
bx:
	ct = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if ct != 0 {
		goto by
	}
	cu = aL
bz:
	et = *(*int32)(unsafe.Add(a, _consts[39]))
	m.StepsLeft = b - 1
	aM = m.T0[et].(func(*base.Module, int32) int32)(m, cu)
	a = m.M
	b = m.StepsLeft
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aM
	if aM == 0 {
		goto bA
	}
	cv = 0
	*(*uint8)(unsafe.Add(a, uint32(aM))) = uint8(cv)
	aN = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if aN == cv {
		u = f
		goto p
	}
	ev = int32(*(*uint8)(unsafe.Add(a, uint32(aN))))
	if ev == 0 {
		u = f
		goto p
	}
	T = f
	aO = aN
	cw = 0
bB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = cw
bC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(B+aO))))
	if cx == 0 {
		u = T
		goto p
	}
	if cx != 47 {
		goto bD
	}
	aP = B + 1
	if T <= B {
		goto bE
	}
	aQ = T
	aR = aO
bF:
	eA = int32(*(*uint8)(unsafe.Add(a, uint32(B+aR+1))))
	if eA != 0 {
		T = aQ
		aO = aR
		cw = aP
		goto bB
	}
	u = aQ
p:
	eB = *(*int32)(unsafe.Add(a, uint32(c)+24))
	cz = 0
	*(*uint8)(unsafe.Add(a, uint32(eB+u))) = uint8(cz)
	cA = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if cA == cz {
		ap = u
		goto q
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(cA))))
	if aS == 0 {
		ap = u
		goto q
	}
	if u != 0 {
		an = u
		aT = aS
		goto M
	}
	eC = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if eC != 0 {
		goto N
	}
	eD = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if eD != 0 {
		goto N
	}
	an = 0
	aT = aS
M:
	ao = 0
	cD = aT
bG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eH = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*uint8)(unsafe.Add(a, uint32(eH+an+ao))) = uint8(cD)
	eI = *(*int32)(unsafe.Add(a, uint32(e)+24))
	cE = 1
	cF = ao + cE
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(eI+ao+cE))))
	if cG != 0 {
		ao = cF
		cD = cG
		goto bG
	}
	ap = cF + an
q:
	eJ = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aU = 0
	*(*uint8)(unsafe.Add(a, uint32(eJ+ap))) = uint8(aU)
	v = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if v == aU {
		goto O
	}
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if aV != 0 {
		goto bH
	}
O:
	goto c
bt:
	eg = *(*int32)(unsafe.Add(a, _consts[42]))
	m.StepsLeft = b - 1
	cn = m.T0[eg].(func(*base.Module, int32) int32)(m, cm)
	a = m.M
	b = m.StepsLeft
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = cn
	if cn != 0 {
		goto o
	}
	g = d
	h = c
	i = -1
	j = e
	k = f
	goto b
L:
	cq = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if cq == 0 {
		goto P
	}
	el = *(*int32)(unsafe.Add(a, _consts[42]))
	m.StepsLeft = b - 1
	cr = m.T0[el].(func(*base.Module, int32) int32)(m, cq)
	a = m.M
	b = m.StepsLeft
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = cr
	if cr != 0 {
		goto P
	}
	g = d
	h = c
	i = -1
	j = e
	k = f
	goto b
bu:
	ei = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if ei == 0 {
		goto o
	}
	goto L
P:
	en = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = en
	goto o
bw:
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	if eo != 47 {
		m.StepsLeft = b - 1
		er = Fn10596(m, al)
		a = m.M
		b = m.StepsLeft
		aL = er + 2
		goto bx
	}
	ep = *(*int32)(unsafe.Add(a, _consts[42]))
	m.StepsLeft = b - 1
	cs = m.T0[ep].(func(*base.Module, int32) int32)(m, al)
	a = m.M
	b = m.StepsLeft
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = cs
	if cs != 0 {
		goto c
	}
	g = d
	h = c
	i = -1
	j = e
	k = f
	goto b
by:
	m.StepsLeft = b - 1
	es = Fn10596(m, ct)
	a = m.M
	b = m.StepsLeft
	cu = es + aL
	goto bz
bA:
	g = d
	h = c
	i = -1
	j = e
	k = f
	goto b
bD:
	B = B + 1
	goto bC
bE:
	am = T
bI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ew = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ex = *(*int32)(unsafe.Add(a, uint32(d)+24))
	ey = int32(*(*uint8)(unsafe.Add(a, uint32(ex+am))))
	*(*uint8)(unsafe.Add(a, uint32(ew+am))) = uint8(ey)
	cy = am + 1
	if aP != cy {
		am = cy
		goto bI
	}
	ez = *(*int32)(unsafe.Add(a, uint32(d)+24))
	aQ = aP
	aR = ez
	goto bF
N:
	eE = *(*int32)(unsafe.Add(a, uint32(c)+24))
	eF = 47
	*(*uint8)(unsafe.Add(a, uint32(eE))) = uint8(eF)
	cB = 1
	eG = *(*int32)(unsafe.Add(a, uint32(e)+24))
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(eG))))
	if cC == 0 {
		ap = cB
		goto q
	}
	an = cB
	aT = cC
	goto M
bH:
	if aV == 47 {
		goto bJ
	}
	aq = v
	aW = aV
bK:
	if aW == 0 {
		w = aq
		goto j
	}
	y = aq
	p = aq
	ar = aW
	C = aU
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	switch ar - 46 {
	case 0:
		goto bL
	case 1:
		goto bM
	default:
	}
R:
	aX = C + 1
bN:
	D = y
	V = p + 1
	at = ar
bO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if at != 0 {
		goto bP
	}
	W = D
	X = V - 1
	au = aX
r:
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if cM != 0 {
		y = W
		p = X
		ar = cM
		C = au
		goto Q
	}
	w = W
j:
	if 1|base.B2i32(uint32(v) < uint32(w)) != 0 {
		goto bQ
	}
	eR = 46
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(eR)
	cN = w + 1
bR:
	eS = 0
	*(*uint8)(unsafe.Add(a, uint32(cN))) = uint8(eS)
	goto O
bJ:
	eK = 47
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(eK)
	eL = int32(*(*uint8)(unsafe.Add(a, uint32(v)+1)))
	aq = v + 1
	aW = eL
	goto bK
bL:
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(p)+1)))
	switch cH - 46 {
	case 0:
		goto bS
	case 1:
		cK = 2
		goto S
	default:
	}
	if cH == 0 {
		w = y
		goto j
	}
	goto R
bM:
	eM = int32(*(*uint8)(unsafe.Add(a, uint32(p)+1)))
	p = p + 1
	ar = eM
	goto Q
S:
	W = y
	X = p + cK
	au = C
	goto r
bS:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(p)+2)))
	if as != 0 {
		goto bT
	}
	cI = 0
bU:
	if cI != 0 {
		goto R
	}
	if 0 < C {
		goto bV
	}
	eO = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if eO != 47 {
		aX = C
		goto bN
	}
	if as == 0 {
		w = y
		goto j
	}
	cK = 3
	goto S
bT:
	cI = base.B2i32(as != 47)
	goto bU
bV:
	U = y - 2
bW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cJ = U + 1
	if uint32(v) < uint32(cJ) {
		goto bX
	}
bY:
	if as == 0 {
		goto bZ
	}
	W = cJ
	X = p + 3
	au = C - 1
	goto r
bX:
	eN = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if eN != 47 {
		U = U - 1
		goto bW
	}
	goto bY
bZ:
	w = U + 1
	goto j
b0:
	eQ = 47
	*(*uint8)(unsafe.Add(a, uint32(D))) = uint8(eQ)
	W = D + 1
	X = V
	au = aX
	goto r
bP:
	if at == 47 {
		goto b0
	}
	*(*uint8)(unsafe.Add(a, uint32(D))) = uint8(at)
	cL = 1
	eP = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	D = D + cL
	V = V + cL
	at = eP
	goto bO
bQ:
	cN = w
	goto bR
K:
	eV = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = eV
	goto br
bh:
	cT = 0
	goto bi
Z:
	m.StepsLeft = b - 1
	Fn5152(m, aZ)
	a = m.M
	b = m.StepsLeft
	e0 = m.ExcPending
	if e0 != 0 {
		goto a
	}
	goto t
	goto t
}
func Fn5200(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aD, bU, c, B, bV, bW, bX, w, bY, bZ, b0, b1, C, b2, x, b3 int32
	var b4, b5, aE, e, b6, b7, b8, b9, ca, D, cb, X, cc, cd, ce, cf int32
	var cg, ch, s, Y, ci, aF, aG, aH, aI, cj, ck, cl, cm, aJ, cn, co int32
	var aK, Z, cp, E, aa, aL, cq, y, cr, aM, ab, aN, cs, F, aO, aP int32
	var ac, aQ, ad, aR, ct, cu, cv, aS, g, cw, cx, aT, cy, cz, cA, ae int32
	var aU, cB, af, cC, aV, cD, cE, cF, ag, aW, cG, ah, aX, aY, cH, aZ int32
	var cI, cJ, cK, cL, cM, cN, cO, n, a0, ai, G, aj, ak, a1, cP, a2 int32
	var z, a3, cQ, a4, a5, cR, cS, cT, a6, cU, al, h, cV, H, a7, am int32
	var an, a8, cW, a9, I, cX, ao, ba, ap, aq, bb, cY, bc, J, cZ, c0 int32
	var bd, c1, c2, c3, ar, be, c4, K, bf, c5, c6, o, c7, bg, as, L int32
	var at, au, bh, c8, bi, A, bj, c9, da, db, dc, dd, de, bk, N, df int32
	var bl, bm, dg, O, d, bn, bo, P, bp, t, dh, di, dj, dk, dl, dm int32
	var dn, bq, br, do, dp, dq, dr, ds, dt, du, dv, dw, bs, av, bt, Q int32
	var dx, dy, aw, dz, dA, dB, ax, R, bu, dC, dD, dE, bv, bw, bx, S int32
	var by, u, dF, dG, dH, dI, dJ, dK, bz, bA, dL, dM, bB, dN, bC, dO int32
	var bD, dP, dQ, dR, dS, dT, bE, dU, dV, bF, j, dW, dX, dY, dZ, d0 int32
	var d1, d2, bG, d3, v, ay, d4, bH, bI, bJ, bK, d5, d6, d7, d8, bL int32
	var T, f, bM, d9, bN, p, ea, eb, bO, q, ec, bP, ed, ee, bQ, ef int32
	var eg, U, eh, az, k, l, ei, r, aA, ej, ek, aB, bR, el, V, em int32
	var en, W, eo, aC, ep, eq, er, es, bS, et, eu, ev, ew, ex, ey, ez int32
	var eA, eB, bT, i int32
	_ = ey
	aD = 0
	bU = m.G0
	c = bU - 112
	m.G0 = c
	if base.B2i32(l0 == aD)|base.B2i32(l1 == aD) != 0 {
		i = c
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if B == 0 {
		i = c
		goto b
	}
	bV = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if bV == 0 {
		goto P
	}
	bF = 0
	m.StepsLeft = b - 1
	j = Fn5414(m, B, bF, l1, bF)
	a = m.M
	b = m.StepsLeft
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	if j == 0 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+264)) = -1
	dY = *(*int32)(unsafe.Add(a, uint32(l0)+216))
	switch dY - 1 {
	case 0:
		goto R
	case 1:
		goto S
	default:
	}
	bG = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if bG != 0 {
		v = bG
		goto p
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	v = d3
p:
	ay = *(*int32)(unsafe.Add(a, uint32(v)+16))
	if ay == 0 {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = ay
	*(*int32)(unsafe.Add(a, uint32(ay)+24)) = j
U:
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = v
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = j
	d4 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if d4 == 3 {
		goto A
	}
	bH = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if bH == 0 {
		goto A
	}
	bI = 65535
	bJ = *(*int32)(unsafe.Add(a, uint32(bH)+28))
	if uint32(bI) <= uint32(bJ) {
		goto V
	}
	bK = bJ
W:
	*(*uint16)(unsafe.Add(a, uint32(j)+56)) = uint16(bK)
A:
	m.StepsLeft = b - 1
	d5 = Fn6057(m, l0, j)
	a = m.M
	b = m.StepsLeft
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	if d5 < 0 {
		goto X
	}
	if l2 == 0 {
		i = c
		goto b
	}
	bL = *(*int32)(unsafe.Add(a, uint32(l2)))
	if bL == 0 {
		i = c
		goto b
	}
	T = l2 + 4
	f = bL
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bM = *(*int32)(unsafe.Add(a, uint32(T)))
	d9 = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	bN = 0
	m.StepsLeft = b - 1
	p = Fn5410(m, d9, bN, f, bN)
	a = m.M
	b = m.StepsLeft
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	if p == 0 {
		goto Z
	}
	bO = 0
	if bM != 0 {
		aB = bO
		bR = bM
		goto B
	}
	q = 0
	if f == q {
		r = q
		goto d
	}
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	switch ec | 32 - 99 {
	case 0:
		goto aa
	case 1:
		goto ab
	default:
		r = q
	case 6:
		k = 8480431
		l = f
		goto c
	case 10:
		goto ac
	case 11:
		goto ad
	case 15:
		goto ae
	case 16:
		goto af
	}
d:
	if r == 0 {
		W = bO
		goto q
	}
	m.StepsLeft = b - 1
	aA = Fn5022(m, f)
	a = m.M
	b = m.StepsLeft
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	if aA != 0 {
		aB = aA
		bR = aA
		goto B
	}
	m.StepsLeft = b - 1
	Fn6013(m, l0)
	a = m.M
	b = m.StepsLeft
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
r:
	bT = *(*int32)(unsafe.Add(a, uint32(T+4)))
	if bT != 0 {
		T = T + 8
		f = bT
		goto Y
	}
	i = c
b:
	m.G0 = i + 112
	m.StepsLeft = b
	return
P:
	bW = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if bW == 0 {
		goto f
	}
	bX = *(*int32)(unsafe.Add(a, uint32(B)+48))
	if bX != 0 {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(B)+44))
	if w != 0 {
		goto ag
	}
ah:
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = 0
	C = 0
	m.StepsLeft = b - 1
	Fn6015(m, l0, 4, 94, 2, C, C, C, C, 8719647, c+32)
	a = m.M
	b = m.StepsLeft
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+100)) = 0
f:
	m.StepsLeft = b - 1
	x = Fn5385(m, l1, c+44)
	a = m.M
	b = m.StepsLeft
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	if x == 0 {
		goto ai
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aE = 0
	m.StepsLeft = b - 1
	e = Fn5414(m, b5, aE, x, aE)
	a = m.M
	b = m.StepsLeft
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	if e == 0 {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+264)) = -1
	D = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if D == 0 {
		goto ak
	}
	X = D
al:
	cc = *(*int32)(unsafe.Add(a, uint32(l0)+216))
	switch cc - 1 {
	case 0:
		goto am
	case 1:
		goto an
	default:
	}
	if D != 0 {
		s = D
		goto s
	}
	ch = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	s = ch
s:
	Y = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if Y == 0 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = Y
	*(*int32)(unsafe.Add(a, uint32(Y)+24)) = e
ap:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = e
	ci = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if ci == 3 {
		goto C
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if aF == 0 {
		goto C
	}
	aG = 65535
	aH = *(*int32)(unsafe.Add(a, uint32(aF)+28))
	if uint32(aG) <= uint32(aH) {
		goto aq
	}
	aI = aH
ar:
	*(*uint16)(unsafe.Add(a, uint32(e)+56)) = uint16(aI)
C:
	m.StepsLeft = b - 1
	cj = Fn6057(m, l0, e)
	a = m.M
	b = m.StepsLeft
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	if cj < 0 {
		goto as
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(aK)+44))
	if Z == 0 {
		goto at
	}
au:
	E = *(*int32)(unsafe.Add(a, uint32(c)+44))
	aa = 0
	if Z == aa {
		y = aa
		goto D
	}
	aL = *(*int32)(unsafe.Add(a, uint32(Z)+40))
	if aL == 0 {
		y = aa
		goto D
	}
	m.StepsLeft = b - 1
	cq = Fn5114(m, aL, x, E)
	a = m.M
	b = m.StepsLeft
	y = cq
D:
	if y == 0 {
		goto av
	}
	aO = y
aw:
	aP = l2 + 8
	ac = aO
	aQ = base.B2i32(y != 0)
ax:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+44))
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ct = *(*int32)(unsafe.Add(a, uint32(aR)+40))
	if ct == 1 {
		goto ay
	}
	al = ad
az:
	if al != 0 {
		goto aA
	}
aB:
	if aQ == 0 {
		d = c
		goto j
	}
	N = 0
	df = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bl = *(*int32)(unsafe.Add(a, uint32(df)+48))
	if bl == N {
		O = N
		goto E
	}
	bm = *(*int32)(unsafe.Add(a, uint32(bl)+40))
	if bm == 0 {
		O = N
		goto E
	}
	m.StepsLeft = b - 1
	dg = Fn5114(m, bm, x, E)
	a = m.M
	b = m.StepsLeft
	O = dg
E:
	if O != 0 {
		ac = O
		aQ = N
		goto ax
	}
	d = c
j:
	if l2 == 0 {
		goto k
	}
	bn = *(*int32)(unsafe.Add(a, uint32(l2)))
	if bn == 0 {
		goto k
	}
	bo = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if bo == 0 {
		goto k
	}
	P = l2 + 8
	bp = bo
	t = bn
aC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if dh != 120 {
		goto h
	}
	di = int32(*(*uint8)(unsafe.Add(a, uint32(t)+1)))
	if di != 109 {
		goto h
	}
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(t)+2)))
	if dj != 108 {
		goto h
	}
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(t)+3)))
	if dk != 110 {
		goto h
	}
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(t)+4)))
	if dl != 115 {
		goto h
	}
	dm = *(*int32)(unsafe.Add(a, uint32(d)+44))
	m.StepsLeft = b - 1
	Fn5201(m, l0, t, bp, dm)
	a = m.M
	b = m.StepsLeft
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
h:
	bq = *(*int32)(unsafe.Add(a, uint32(P)))
	if bq == 0 {
		goto k
	}
	br = *(*int32)(unsafe.Add(a, uint32(P+4)))
	if br != 0 {
		P = P + 8
		bp = br
		t = bq
		goto aC
	}
k:
	do = *(*int32)(unsafe.Add(a, uint32(d)+44))
	m.StepsLeft = b - 1
	dp = Fn5438(m, e, do, d+48)
	a = m.M
	b = m.StepsLeft
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	if dp < 0 {
		goto aD
	}
aE:
	ds = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if ds|base.B2i32(X == 0) != 0 {
		goto F
	}
	dt = *(*int32)(unsafe.Add(a, uint32(d)+44))
	m.StepsLeft = b - 1
	du = Fn5438(m, X, dt, d+48)
	a = m.M
	b = m.StepsLeft
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	if 0 <= du {
		goto F
	}
	m.StepsLeft = b - 1
	Fn6013(m, l0)
	a = m.M
	b = m.StepsLeft
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
F:
	bs = *(*int32)(unsafe.Add(a, uint32(d)+48))
	av = *(*int32)(unsafe.Add(a, uint32(d)+44))
	bt = 0
	if bs|base.B2i32(av == bt) == bt {
		goto aF
	}
	ax = bs
aG:
	if ax == 0 {
		goto i
	}
	R = ax
aH:
	bu = *(*int32)(unsafe.Add(a, uint32(R)+8))
	if bu == 0 {
		goto i
	}
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(bu))))
	if dC == 0 {
		goto aI
	}
aJ:
	if e == 0 {
		goto i
	}
	dE = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bv = 1
	if uint32(bv) < uint32(dE-bv) {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = R
i:
	if l2 == 0 {
		goto l
	}
	bw = *(*int32)(unsafe.Add(a, uint32(l2)))
	if bw == 0 {
		goto l
	}
	bx = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if bx == 0 {
		goto l
	}
	S = l2 + 8
	by = bx
	u = bw
aK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if dF != 120 {
		goto m
	}
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(u)+1)))
	if dG != 109 {
		goto m
	}
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(u)+2)))
	if dH != 108 {
		goto m
	}
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(u)+3)))
	if dI != 110 {
		goto m
	}
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(u)+4)))
	if dJ == 115 {
		goto aL
	}
m:
	m.StepsLeft = b - 1
	Fn5201(m, l0, u, by, 0)
	a = m.M
	b = m.StepsLeft
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
aL:
	bz = *(*int32)(unsafe.Add(a, uint32(S)))
	if bz == 0 {
		goto l
	}
	bA = *(*int32)(unsafe.Add(a, uint32(S+4)))
	if bA != 0 {
		S = S + 8
		by = bA
		u = bz
		goto aK
	}
l:
	dL = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if dL == 0 {
		goto G
	}
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+136)))
	if dM&1 != 0 {
		goto G
	}
	bB = l0 + 108
	dN = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	bC = Fn5379(m, bB, dN)
	a = m.M
	b = m.StepsLeft
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	if 0 < bC {
		goto H
	}
	bD = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = bD
	if bD <= bC {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
H:
	dP = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	dQ = Fn5375(m, bB, dP)
	a = m.M
	b = m.StepsLeft
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	dS = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = dQ & dS
	dT = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	*(*int32)(unsafe.Add(a, uint32(l0)+136)) = dT | 1
G:
	bE = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if bE == 0 {
		i = d
		goto b
	}
	dU = *(*int32)(unsafe.Add(a, _consts[40]))
	m.StepsLeft = b - 1
	m.T0[dU].(func(*base.Module, int32))(m, bE)
	a = m.M
	b = m.StepsLeft
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	i = d
	goto b
ag:
	bY = *(*int32)(unsafe.Add(a, uint32(w)+36))
	if bY != 0 {
		goto f
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(w)+40))
	if bZ != 0 {
		goto f
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(w)+44))
	if b0 != 0 {
		goto f
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(w)+48))
	if b1 != 0 {
		goto f
	}
	goto ah
a:
	m.StepsLeft = b
	return
ai:
	m.StepsLeft = b - 1
	Fn6013(m, l0)
	a = m.M
	b = m.StepsLeft
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	i = c
	goto b
aj:
	b7 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	b8 = *(*int32)(unsafe.Add(a, _consts[40]))
	m.StepsLeft = b - 1
	m.T0[b8].(func(*base.Module, int32))(m, b7)
	a = m.M
	b = m.StepsLeft
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn6013(m, l0)
	a = m.M
	b = m.StepsLeft
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	i = c
	goto b
ak:
	cb = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	X = cb
	goto al
an:
	cf = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	cg = *(*int32)(unsafe.Add(a, uint32(cf)+48))
	s = cg
	goto s
am:
	cd = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ce = *(*int32)(unsafe.Add(a, uint32(cd)+44))
	s = ce
	goto s
ao:
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = e
	goto ap
aq:
	aI = aG
	goto ar
as:
	m.StepsLeft = b - 1
	Fn5434(m, e)
	a = m.M
	b = m.StepsLeft
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5395(m, e)
	a = m.M
	b = m.StepsLeft
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if aJ == 0 {
		i = c
		goto b
	}
	cn = *(*int32)(unsafe.Add(a, _consts[40]))
	m.StepsLeft = b - 1
	m.T0[cn].(func(*base.Module, int32))(m, aJ)
	a = m.M
	b = m.StepsLeft
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	i = c
	goto b
at:
	cp = *(*int32)(unsafe.Add(a, uint32(aK)+48))
	if cp == 0 {
		d = c
		goto j
	}
	goto au
av:
	cr = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(cr)+48))
	ab = 0
	if aM == ab {
		F = ab
		goto I
	}
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+40))
	if aN == 0 {
		F = ab
		goto I
	}
	m.StepsLeft = b - 1
	cs = Fn5114(m, aN, x, E)
	a = m.M
	b = m.StepsLeft
	F = cs
I:
	if F == 0 {
		d = c
		goto j
	}
	aO = F
	goto aw
ay:
	cu = *(*int32)(unsafe.Add(a, uint32(aR)+48))
	if cu == 0 {
		goto t
	}
	cv = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	aS = 0
	if base.B2i32(cv == aS)|base.B2i32(ad == aS) != 0 {
		goto t
	}
	g = ad
aM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cw = *(*int32)(unsafe.Add(a, uint32(g)+48))
	if cw == 0 {
		goto u
	}
	cx = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(cx)+48))
	cy = *(*int32)(unsafe.Add(a, uint32(g)+60))
	cz = *(*int32)(unsafe.Add(a, uint32(g)+8))
	cA = *(*int32)(unsafe.Add(a, uint32(g)+56))
	ae = 0
	if aT == ae {
		af = ae
		goto J
	}
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+44))
	if aU == 0 {
		af = ae
		goto J
	}
	m.StepsLeft = b - 1
	cB = Fn5113(m, aU, cz, cA, cy)
	a = m.M
	b = m.StepsLeft
	af = cB
J:
	if af != g {
		goto u
	}
	cC = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aV = *(*int32)(unsafe.Add(a, uint32(cC)+44))
	cD = *(*int32)(unsafe.Add(a, uint32(g)+60))
	cE = *(*int32)(unsafe.Add(a, uint32(g)+8))
	cF = *(*int32)(unsafe.Add(a, uint32(g)+56))
	ag = 0
	if aV == ag {
		ah = ag
		goto K
	}
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+44))
	if aW == 0 {
		ah = ag
		goto K
	}
	m.StepsLeft = b - 1
	cG = Fn5113(m, aW, cE, cF, cD)
	a = m.M
	b = m.StepsLeft
	ah = cG
K:
	if ah != 0 {
		goto u
	}
	aX = *(*int32)(unsafe.Add(a, uint32(g)+56))
	if aX != 0 {
		goto aN
	}
	cM = *(*int32)(unsafe.Add(a, uint32(g)+8))
	m.StepsLeft = b - 1
	cN = Fn5022(m, cM)
	a = m.M
	b = m.StepsLeft
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	n = cN
aO:
	if n == 0 {
		goto v
	}
	if l2 == 0 {
		goto L
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if a0 == 0 {
		goto L
	}
	ai = aP
	G = a0
aP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if G == n {
		goto aQ
	}
	if G == 0 {
		goto aR
	}
	if n == 0 {
		goto aS
	}
	aj = G
	ak = n
aT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	if a1 != cP {
		goto aU
	}
	a2 = 1
	if a1 != 0 {
		aj = aj + a2
		ak = ak + a2
		goto aT
	}
	z = 1
n:
	if z != 0 {
		goto aV
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if a3 != 0 {
		ai = ai + 8
		G = a3
		goto aP
	}
L:
	a4 = *(*int32)(unsafe.Add(a, uint32(g)+60))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = a4
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = n
	a5 = 0
	m.StepsLeft = b - 1
	Fn6015(m, l0, 4, 538, 2, n, a4, a5, a5, 8729653, c+16)
	a = m.M
	b = m.StepsLeft
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = 0
aV:
	cS = *(*int32)(unsafe.Add(a, _consts[40]))
	m.StepsLeft = b - 1
	m.T0[cS].(func(*base.Module, int32))(m, n)
	a = m.M
	b = m.StepsLeft
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
u:
	a6 = *(*int32)(unsafe.Add(a, uint32(g)+36))
	if a6 != 0 {
		g = a6
		goto aM
	}
t:
	cU = *(*int32)(unsafe.Add(a, uint32(ac)+44))
	al = cU
	goto az
v:
	m.StepsLeft = b - 1
	Fn6013(m, l0)
	a = m.M
	b = m.StepsLeft
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	goto t
aN:
	m.StepsLeft = b - 1
	aY = Fn5022(m, aX)
	a = m.M
	b = m.StepsLeft
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	if aY == 0 {
		goto v
	}
	m.StepsLeft = b - 1
	aZ = Fn5036(m, aY, 8665135)
	a = m.M
	b = m.StepsLeft
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	if aZ == 0 {
		goto v
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(g)+8))
	m.StepsLeft = b - 1
	cK = Fn5036(m, aZ, cJ)
	a = m.M
	b = m.StepsLeft
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	n = cK
	goto aO
aQ:
	z = 1
	goto n
aR:
	z = 0
	goto n
aS:
	z = 0
	goto n
aU:
	z = 0
	goto n
aA:
	h = al
aW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cV = *(*int32)(unsafe.Add(a, uint32(h)+48))
	if cV == 0 {
		goto g
	}
	H = *(*int32)(unsafe.Add(a, uint32(h)+56))
	if H != 0 {
		goto aX
	}
aY:
	ao = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ba = 8443007
	if ao == ba {
		goto aZ
	}
	if ao == 0 {
		goto a0
	}
	ap = ao
	aq = ba
a1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	if bb != cY {
		goto a2
	}
	bc = 1
	if bb != 0 {
		ap = ap + bc
		aq = aq + bc
		goto a1
	}
	J = 1
w:
	if J != 0 {
		goto M
	}
a3:
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+276)))
	if cZ&4 == 0 {
		goto g
	}
M:
	c0 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bd = *(*int32)(unsafe.Add(a, uint32(c0)+44))
	c1 = *(*int32)(unsafe.Add(a, uint32(h)+60))
	c2 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	c3 = *(*int32)(unsafe.Add(a, uint32(h)+56))
	ar = 0
	if bd == ar {
		K = ar
		goto N
	}
	be = *(*int32)(unsafe.Add(a, uint32(bd)+44))
	if be == 0 {
		K = ar
		goto N
	}
	m.StepsLeft = b - 1
	c4 = Fn5113(m, be, c2, c3, c1)
	a = m.M
	b = m.StepsLeft
	K = c4
N:
	if K != 0 {
		goto a4
	}
	bf = 0
a5:
	if bf != 0 {
		goto g
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	c6 = *(*int32)(unsafe.Add(a, uint32(h)+56))
	m.StepsLeft = b - 1
	o = Fn5382(m, c5, c6, c+48, 50)
	a = m.M
	b = m.StepsLeft
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	if o != 0 {
		goto a6
	}
	m.StepsLeft = b - 1
	Fn6013(m, l0)
	a = m.M
	b = m.StepsLeft
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	d = c
	goto j
g:
	bk = *(*int32)(unsafe.Add(a, uint32(h)+36))
	if bk != 0 {
		h = bk
		goto aW
	}
	goto aB
aX:
	a7 = 8443007
	if H == a7 {
		goto a7
	}
	if H == 0 {
		goto a8
	}
	am = H
	an = a7
a9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	if a8 != cW {
		goto ba
	}
	a9 = 1
	if a8 != 0 {
		am = am + a9
		an = an + a9
		goto a9
	}
	I = 1
x:
	if I != 0 {
		goto M
	}
	cX = *(*int32)(unsafe.Add(a, uint32(h)+56))
	if cX != 0 {
		goto a3
	}
	goto aY
a7:
	I = 1
	goto x
a8:
	I = 0
	goto x
ba:
	I = 0
	goto x
aZ:
	J = 1
	goto w
a0:
	J = 0
	goto w
a2:
	J = 0
	goto w
a4:
	bf = base.B2i32(h != K)
	goto a5
O:
	if o == c+48 {
		goto g
	}
	dc = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if o == dc {
		goto g
	}
	dd = *(*int32)(unsafe.Add(a, _consts[40]))
	m.StepsLeft = b - 1
	m.T0[dd].(func(*base.Module, int32))(m, o)
	a = m.M
	b = m.StepsLeft
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	goto g
y:
	da = *(*int32)(unsafe.Add(a, uint32(h)+48))
	m.StepsLeft = b - 1
	Fn5201(m, l0, o, da, E)
	a = m.M
	b = m.StepsLeft
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	goto O
a6:
	if l2 == 0 {
		goto y
	}
	bg = *(*int32)(unsafe.Add(a, uint32(l2)))
	if bg == 0 {
		goto y
	}
	as = aP
	L = bg
bb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if L == o {
		goto bc
	}
	if L == 0 {
		goto bd
	}
	if o == 0 {
		goto be
	}
	at = L
	au = o
bf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	if bh != c8 {
		goto bg
	}
	bi = 1
	if bh != 0 {
		at = at + bi
		au = au + bi
		goto bf
	}
	A = 1
o:
	if A != 0 {
		goto O
	}
	bj = *(*int32)(unsafe.Add(a, uint32(as)))
	if bj != 0 {
		as = as + 8
		L = bj
		goto bb
	}
	goto y
bc:
	A = 1
	goto o
bd:
	A = 0
	goto o
be:
	A = 0
	goto o
bg:
	A = 0
	goto o
aD:
	m.StepsLeft = b - 1
	Fn6013(m, l0)
	a = m.M
	b = m.StepsLeft
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	goto aE
aF:
	Q = 0
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(d))) = av
	m.StepsLeft = b - 1
	Fn6015(m, l0, 3, 201, 1, av, Q, Q, Q, 8744397, d)
	a = m.M
	b = m.StepsLeft
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	dy = *(*int32)(unsafe.Add(a, uint32(d)+44))
	m.StepsLeft = b - 1
	aw = Fn5389(m, e, 0, dy)
	a = m.M
	b = m.StepsLeft
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = aw
	if aw != 0 {
		R = aw
		goto aH
	}
	m.StepsLeft = b - 1
	Fn6013(m, l0)
	a = m.M
	b = m.StepsLeft
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	dB = *(*int32)(unsafe.Add(a, uint32(d)+48))
	ax = dB
	goto aG
aI:
	dD = *(*int32)(unsafe.Add(a, uint32(R)+12))
	if dD == 0 {
		goto i
	}
	goto aJ
Q:
	m.StepsLeft = b - 1
	Fn6013(m, l0)
	a = m.M
	b = m.StepsLeft
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	i = c
	goto b
S:
	d1 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)+48))
	v = d2
	goto p
R:
	dZ = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)+44))
	v = d0
	goto p
T:
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = j
	goto U
V:
	bK = bI
	goto W
X:
	m.StepsLeft = b - 1
	Fn5434(m, j)
	a = m.M
	b = m.StepsLeft
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5395(m, j)
	a = m.M
	b = m.StepsLeft
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	i = c
	goto b
Z:
	m.StepsLeft = b - 1
	Fn6013(m, l0)
	a = m.M
	b = m.StepsLeft
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	goto r
q:
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+276)))
	if eo&8 != 0 {
		goto e
	}
	aC = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if aC == 0 {
		goto e
	}
	ep = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	if ep != 3 {
		goto e
	}
	eq = *(*int32)(unsafe.Add(a, uint32(aC)+24))
	if eq != 0 {
		goto e
	}
	er = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	es = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	m.StepsLeft = b - 1
	bS = Fn5351(m, er, es, p)
	a = m.M
	b = m.StepsLeft
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	if bS < 0 {
		goto bh
	}
	if bS == 0 {
		goto e
	}
	ev = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ew = *(*int32)(unsafe.Add(a, uint32(p)+12))
	ex = *(*int32)(unsafe.Add(a, uint32(ew)+40))
	m.StepsLeft = b - 1
	ey = Fn5349(m, l0+108, ev, ex, p)
	a = m.M
	b = m.StepsLeft
	ez = m.ExcPending
	if ez != 0 {
		goto a
	}
e:
	if W == 0 {
		goto r
	}
	eA = *(*int32)(unsafe.Add(a, _consts[40]))
	m.StepsLeft = b - 1
	m.T0[eA].(func(*base.Module, int32))(m, W)
	a = m.M
	b = m.StepsLeft
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
	goto r
B:
	el = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	V = Fn5404(m, el, bR)
	a = m.M
	b = m.StepsLeft
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = V
	if V == 0 {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(V)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = V
	W = aB
	goto q
c:
	m.StepsLeft = b - 1
	ei = Fn5028(m, l+1, k)
	a = m.M
	b = m.StepsLeft
	r = base.B2i32(ei == 0)
	goto d
z:
	k = az
	l = f
	goto c
af:
	az = 8582657
	goto z
ae:
	az = 8394720
	goto z
ad:
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if eg&223 != 79 {
		r = q
		goto d
	}
	U = f + 2
	eh = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	switch eh | 32 - 104 {
	case 0:
		k = 8531931
		l = U
		goto c
	default:
		r = q
		goto d
	case 10:
		goto bj
	case 11:
		goto bk
	case 15:
		goto bl
	}
ac:
	az = 8554601
	goto z
ab:
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	switch ee | 32 - 101 {
	case 0:
		goto bm
	default:
		r = q
		goto d
	case 4:
		k = 8593923
		l = f + 1
		goto c
	}
aa:
	bP = f + 1
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	switch ed | 32 - 104 {
	case 0:
		k = 8594350
		l = bP
		goto c
	default:
		r = q
		goto d
	case 7:
	}
	k = 8427026
	l = bP
	goto c
bm:
	bQ = f + 2
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	switch ef | 32 - 99 {
	case 0:
		k = 8544821
		l = bQ
		goto c
	default:
		r = q
		goto d
	case 3:
	}
	k = 8475321
	l = bQ
	goto c
bl:
	k = 8480376
	l = U
	goto c
bk:
	k = 8565335
	l = U
	goto c
bj:
	k = 8532243
	l = U
	goto c
bi:
	m.StepsLeft = b - 1
	Fn6013(m, l0)
	a = m.M
	b = m.StepsLeft
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	W = aB
	goto q
bh:
	m.StepsLeft = b - 1
	Fn6013(m, l0)
	a = m.M
	b = m.StepsLeft
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn5697(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn5697(m, l0, aq, b)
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
		Fn5697(m, l0, aM, b)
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
	Fn5697(m, l0, ao, b)
	a = m.M
	c = m.StepsLeft
	bd = *(*int32)(unsafe.Add(a, uint32(b)))
	ap = bd
	goto x
y:
	m.StepsLeft = c - 1
	Fn5697(m, l0, ar, b)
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
func Fn5744(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn5723(m, l0, 0)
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
	Fn5706(m, l0, 6, ab, ab, ab)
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
	Fn5706(m, l0, 7, aa, aa, aa)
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
	cx = Fn5744(m, l0, Z)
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
	cv = Fn5744(m, l0, Y)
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
	cq = Fn5744(m, l0, cp)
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
	a6 = Fn5744(m, l0, W)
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
	aT = Fn5022(m, aS)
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
	P = Fn5744(m, l0, O)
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
	Fn5709(m, l0)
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
	aB = Fn5745(m, l0, bR, c, bS)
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
	bU = Fn10596(m, L)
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
	g = Fn5681(m, l0, bH)
	a = m.M
	b = m.StepsLeft
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	h = Fn5681(m, l0, i)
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
	bL = *(*int32)(unsafe.Add(a, _consts[40]))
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
	bP = Fn10596(m, J)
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
	Fn5706(m, l0, 5, G, ar, ar)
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
	bN = *(*int32)(unsafe.Add(a, _consts[40]))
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
	b3 = *(*int32)(unsafe.Add(a, _consts[40]))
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
	b5 = *(*int32)(unsafe.Add(a, _consts[40]))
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
	aU = Fn5022(m, 8762000)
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
	Fn5706(m, l0, 8, V, 0, 1)
	a = m.M
	b = m.StepsLeft
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	x = -1
k:
	ck = *(*int32)(unsafe.Add(a, _consts[40]))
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
	aZ = Fn5744(m, l0, T)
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
	cE = Fn5744(m, l0, ah)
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
	cK = *(*int32)(unsafe.Add(a, _consts[40]))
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
	cM = *(*int32)(unsafe.Add(a, _consts[40]))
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
func Fn5745(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	Fn5706(m, l0, 2, J, p, p)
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
	Fn5706(m, l0, 3, P, l1, 1)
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
	Z = Fn5744(m, l0, w)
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
	Fn5706(m, l0, 4, l1, 0, 1)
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
func Fn6100(m *base.Module, l0 int32) int32 {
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
	t = Fn6062(m, l0)
	a = m.M
	b = m.StepsLeft
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	if t != 0 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = 8741591
	J = 0
	m.StepsLeft = b - 1
	Fn6015(m, l0, 1, 68, 3, J, J, J, J, 8461360, j)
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
	cK = Fn6020(m, l0)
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
	ev = Fn6020(m, l0)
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
	cQ = Fn6020(m, l0)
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
	cW = Fn6020(m, l0)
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
	c4 = Fn6020(m, l0)
	a = m.M
	b = m.StepsLeft
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
E:
	m.StepsLeft = b - 1
	d = Fn6062(m, l0)
	a = m.M
	b = m.StepsLeft
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	if d != 0 {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = 8741859
	an = 0
	m.StepsLeft = b - 1
	Fn6015(m, l0, 1, 68, 3, an, an, an, an, 8461360, n)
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
	Fn6015(m, l0, 1, 42, 3, d, aZ, aZ, aZ, 8744205, j+32)
	a = m.M
	b = m.StepsLeft
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
ai:
	dW = *(*int32)(unsafe.Add(a, _consts[40]))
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
	d1 = Fn6020(m, l0)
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
	el = Fn6020(m, l0)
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
	dN = Fn6020(m, l0)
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
	da = Fn6020(m, l0)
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
	Fn6015(m, l0, 1, 41, 3, d, aS, aS, aS, 8734563, R+-16)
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
	Fn6023(m, l0)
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
	dI = Fn6020(m, l0)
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
	dj = Fn6020(m, l0)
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
	by = 8529692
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
	Fn6015(m, l0, bO, 98, bO, c, ai, ai, ai, 8736183, R+-32)
	a = m.M
	b = m.StepsLeft
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
t:
	bP = 8569052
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
	bS = 8419624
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
	bV = 8532755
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
	Fn6015(m, l0, bY, 102, bY, c, am, am, am, 8743849, R+-48)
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
	dm = Fn6077(m, l0, aa, aa, aa, aa)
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
	Fn6013(m, l0)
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
	dS = *(*int32)(unsafe.Add(a, _consts[38]))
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
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = 8736494
	aq = 0
	m.StepsLeft = b - 1
	Fn6015(m, l0, 1, 65, 3, aq, aq, aq, aq, 8461360, j+16)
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
	bc = Fn5127(m, ed, ar-80)
	a = m.M
	b = m.StepsLeft
	if bc != 0 {
		goto br
	}
	cp = ar
bs:
	ee = *(*int32)(unsafe.Add(a, uint32(bb)+16))
	m.StepsLeft = b - 1
	Fn5139(m, ee, y, cp)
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
	ei = Fn6020(m, l0)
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
	d8 = Fn6020(m, l0)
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
	eq = *(*int32)(unsafe.Add(a, _consts[40]))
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
func Fn6106(m *base.Module, l0 int32) int32 {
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
	b3 = *(*int32)(unsafe.Add(a, _consts[38]))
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
	cc = Fn6100(m, l0)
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
	Fn6108(m, l0, g, aE, aF, Z, l)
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
	ci = Fn5375(m, l0+108, ab)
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
	Fn6048(m, l0, f+-28)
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
	Fn6015(m, l0, 1, 114, 3, Q, Q, Q, P, 8737275, c)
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
	bQ = *(*int32)(unsafe.Add(a, _consts[38]))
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
	Fn6013(m, l0)
	a = m.M
	b = m.StepsLeft
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	goto d
g:
	m.StepsLeft = b - 1
	Fn6013(m, l0)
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
	bX = *(*int32)(unsafe.Add(a, _consts[38]))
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
	Fn6013(m, l0)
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
	Fn6013(m, l0)
	a = m.M
	b = m.StepsLeft
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	goto d
w:
	m.StepsLeft = b - 1
	ca = Fn6107(m, l0, f+-4, f+-8, f+-32)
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
	Fn6015(m, l0, 1, 73, 3, g, ah, ah, Z, 8744999, f+-48)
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
	Fn6048(m, l0, f+-28)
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
	cp = Fn6020(m, l0)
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
	cM = Fn6020(m, l0)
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
func Fn6342(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var w, O, h, x, y, P, z, Q, A, i, c, j, d, k, B, R int32
	var S, l, C, D, E, n, o, T, U, V, F, p, e, q, f, r int32
	var G, W, X, s, H, I, J, t, u, Y, Z, aa, K, L, g, ab int32
	var ac, ad, v, ae, af, N, ag, ah, ai, aj int32
	_ = ai
	w = 0
	O = m.G0
	h = O - 16
	m.G0 = h
	x = 43
	m.StepsLeft = a - 1
	y = Fn10588(m, l2, x)
	b = m.M
	a = m.StepsLeft
	P = int32(*(*uint8)(unsafe.Add(b, uint32(y))))
	if P == x {
		goto f
	}
	z = w
g:
	if z != 0 {
		goto h
	}
	A = int32(*(*uint8)(unsafe.Add(b, _consts[43])))
	if A != 0 {
		goto i
	}
	E = l1
j:
	n = E
	o = 0
b:
	m.StepsLeft = a - 1
	T = Fn10497(m, o)
	b = m.M
	a = m.StepsLeft
	U = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	m.StepsLeft = a - 1
	V = Fn10497(m, U)
	b = m.M
	a = m.StepsLeft
	if T-V != 0 {
		goto k
	}
	L = 16
l:
	m.StepsLeft = a - 1
	g = Fn3160(m, L+l1, l2, l3|48, l4, l5)
	b = m.M
	a = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if g == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	ac = Fn903(m, g, 1, h+12, 8)
	b = m.M
	a = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac == 0 {
		goto m
	}
d:
	m.StepsLeft = a - 1
	ai = Fn3120(m, g, 3)
	b = m.M
	a = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
c:
	m.G0 = h + 16
	m.StepsLeft = a
	return w
f:
	z = y
	goto g
h:
	m.StepsLeft = a - 1
	Fn3059(m, l0, l5, 8, 36, 8718614, 0)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q == 0 {
		goto c
	}
a:
	m.StepsLeft = a
	return 0
i:
	i = 8682387
	c = l1
	j = 15
	d = A
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	k = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	B = 0
	if base.B2i32(k == B)|base.B2i32(j == B) != 0 {
		n = c
		o = d
		goto b
	}
	if d != k {
		goto o
	}
p:
	l = 1
	C = c + l
	D = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if D != 0 {
		i = i + l
		c = C
		j = j - l
		d = D
		goto n
	}
	E = C
	goto j
o:
	m.StepsLeft = a - 1
	R = Fn10497(m, d)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	S = Fn10497(m, k)
	b = m.M
	a = m.StepsLeft
	if R != S {
		n = c
		o = d
		goto b
	}
	goto p
k:
	F = int32(*(*uint8)(unsafe.Add(b, _consts[44])))
	if F != 0 {
		goto q
	}
	J = l1
r:
	t = J
	u = 0
e:
	m.StepsLeft = a - 1
	Y = Fn10497(m, u)
	b = m.M
	a = m.StepsLeft
	Z = int32(*(*uint8)(unsafe.Add(b, uint32(t))))
	m.StepsLeft = a - 1
	aa = Fn10497(m, Z)
	b = m.M
	a = m.StepsLeft
	if Y-aa != 0 {
		goto s
	}
	K = 5
t:
	L = K
	goto l
q:
	p = 8665101
	e = l1
	q = 4
	f = F
u:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	r = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	G = 0
	if base.B2i32(r == G)|base.B2i32(q == G) != 0 {
		t = e
		u = f
		goto e
	}
	if f != r {
		goto v
	}
w:
	s = 1
	H = e + s
	I = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	if I != 0 {
		p = p + s
		e = H
		q = q - s
		f = I
		goto u
	}
	J = H
	goto r
v:
	m.StepsLeft = a - 1
	W = Fn10497(m, f)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	X = Fn10497(m, r)
	b = m.M
	a = m.StepsLeft
	if W != X {
		t = e
		u = f
		goto e
	}
	goto w
s:
	K = 0
	goto t
m:
	*(*int32)(unsafe.Add(b, _consts[45])) = 52
	m.StepsLeft = a - 1
	v = Fn4951(m)
	b = m.M
	a = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(v)+4)) = g
	af = m.G0
	N = af - 16
	m.G0 = N
	m.G0 = N + 16
	*(*int32)(unsafe.Add(b, uint32(v))) = 0
	m.StepsLeft = a - 1
	Fn4930(m, v)
	b = m.M
	a = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn3059(m, l0, l5, l3, 21, 8592386, 0)
	b = m.M
	a = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn6423(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	a8 = Fn6408(m, l1, cW)
	a = m.M
	b = m.StepsLeft
	if a8 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn6401(m, l2)
	a = m.M
	b = m.StepsLeft
	cX = m.ExcPending
	if cX != 0 {
		goto b
	}
	cY = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	cZ = Fn6408(m, l0, cY)
	a = m.M
	b = m.StepsLeft
	if cZ != 0 {
		goto c
	}
	c0 = *(*int32)(unsafe.Add(a, _consts[46]))
	c1 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a9 = 0
	m.StepsLeft = b - 1
	c2 = Fn6410(m, l1, c0, c1, a9)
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
	am = *(*int32)(unsafe.Add(a, _consts[47]))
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
	as = (h-bB+c)<<2 + 10607808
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
	b8 = *(*int32)(unsafe.Add(a, uint32(aR<<(uint(t)%32))+uint32(_consts[48])))
	dK = base.I32_div_u_s(dJ, b8)
	b9 = *(*int32)(unsafe.Add(a, uint32((5-aR)<<(uint(t)%32))+uint32(_consts[49])))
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
	bb = Fn6400(m, c3, X)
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
	c9 = Fn6408(m, bd, c8)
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
	bo = Fn6400(m, bn, l3)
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
	dq = Fn6408(m, bu, dp)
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
	dx = Fn4981(m, aq, 4, 0)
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
	dC = Fn6414(m, E-3)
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
	dE = Fn6414(m, H-3)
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
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(cG-cI*cH)+uint32(_consts[50]))))
	cK = 4
	cL = 3855
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(cI)+uint32(_consts[50]))))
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
	Fn4930(m, e)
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
	d7 = Fn6408(m, cT, d6)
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
func Fn7383(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn5434(m, l0)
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
	Fn5434(m, l0)
	a = m.M
	b = m.StepsLeft
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	bZ = Fn5423(m, l0, l2)
	a = m.M
	b = m.StepsLeft
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)+12))
	m.StepsLeft = b - 1
	Fn6529(m, b2+8, l0)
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
	Fn7384(m, as, bS)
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
	Fn7384(m, k, bS)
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
	Fn4470(m, aU, 8686027, aU)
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
	dh = Fn5424(m, l0, l2)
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
	c6 = Fn5423(m, l0, l2)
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
	cc = Fn5424(m, c, j)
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
	ck = *(*int32)(unsafe.Add(a, _consts[39]))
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
	cn = *(*int32)(unsafe.Add(a, _consts[39]))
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
	bn = Fn5445(m, j)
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
	aH = Fn5477(m, j, cJ, cK)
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
	cP = *(*int32)(unsafe.Add(a, _consts[39]))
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
	cM = *(*int32)(unsafe.Add(a, _consts[39]))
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
	c3 = *(*int32)(unsafe.Add(a, _consts[40]))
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
	cZ = *(*int32)(unsafe.Add(a, _consts[40]))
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
	c1 = *(*int32)(unsafe.Add(a, _consts[40]))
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
	dc = Fn5445(m, l2)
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
	df = Fn5477(m, l2, de, B)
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
func Fn7844(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aI, e, C, g, aJ, aK, aL, h, D, aM, aN, aO, V, aP, aQ, aR int32
	var W, aS, cs, v, X, Y, w, ct, aT, aU, aV, aW, Z, aa, aX, aY int32
	var x, aZ, E, cu, F, G, ab, H, a0, a1, cv, cw, a2, a3, t, f int32
	var u, a4, a5, d, r, s, a6, c, cx, cy, cz, I, a7, ac, ad, a8 int32
	var cA, a9, cB, cC, ba, cD, J, bb, cE, bc, ae, K, bd, be, bf, cF int32
	var cG, af, bg, cH, bh, L, ag, ah, bi, bj, ai, aj, ak, al, am, an int32
	var bk, ao, cI, bl, bm, bn, bo, ap, bp, aq, i, j, bq, cJ, br, cK int32
	var bs, cL, bt, cM, bu, cN, bv, cO, bw, cP, bx, cQ, ar, by, bz, bA int32
	var bB, bC, N, O, y, P, cR, z, bD, bE, bF, bG, k, l, cS, bH int32
	var cT, bI, cU, bJ, cV, bK, cW, bL, cX, bM, cY, bN, cZ, as, bO, Q int32
	var at, au, bP, R, bQ, bR, bS, av, bT, c0, c1, c2, c3, c4, aw, bU int32
	var bV, bW, ax, ay, az, aA, aB, aC, bX, aD, c5, bY, bZ, b0, b1, aE int32
	var b2, aF, n, o, b3, c6, b4, c7, b5, c8, b6, c9, b7, da, b8, db int32
	var b9, dc, ca, dd, aG, cb, cc, cd, ce, cf, S, T, A, U, de, B int32
	var cg, ch, ci, cj, p, q, df, ck, dg, cl, dh, cm, di, cn, dj, co int32
	var dk, cp, dl, cq, dm, aH, cr int32
	aI = 0
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+447)))
	if e != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn7785(m, l0, 8466329)
	a = m.M
	b = m.StepsLeft
	c1 = m.ExcPending
	if c1 != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.StepsLeft = b
	return
i:
	aw = d - 4
	bU = 2
	bV = (int32(uint32(aw)>>(uint(bU)%32)) + 1) & 7
	bW = 28
	ax = f
	ay = r
	az = s
	aA = (h-Z)*t - c
	aB = 0
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aw&bW == bW {
		goto k
	}
	aC = ay
	bX = bV
	aD = az
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = c5
	bY = 4
	bZ = aD + bY
	b0 = aC + bY
	b1 = bX - 1
	if b1 != 0 {
		aC = b0
		bX = b1
		aD = bZ
		goto l
	}
	aE = bZ
	b2 = d - bV<<(uint(bU)%32)
	aF = b0
m:
	if 28 <= uint32(aw) {
		goto n
	}
	ce = aF
	cf = aE
o:
	if uint32(ax) <= uint32(c) {
		goto a
	}
	S = cf + L
	T = ce + L
	A = ax - c
	if uint32(d) <= uint32(A) {
		ax = A
		ay = T
		az = S
		aA = aA - c
		aB = aB + 1
		goto j
	}
	if A&7 != 0 {
		goto p
	}
	cg = A
	ch = T
	ci = S
q:
	if 4294967288 < uint32(c-f+c*aB) {
		goto a
	}
	cj = cg
	p = ch
	q = ci
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	df = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(df)
	ck = 1
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(p+ck))))
	*(*uint8)(unsafe.Add(a, uint32(q+ck))) = uint8(dg)
	cl = 2
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(p+cl))))
	*(*uint8)(unsafe.Add(a, uint32(q+cl))) = uint8(dh)
	cm = 3
	di = int32(*(*uint8)(unsafe.Add(a, uint32(p+cm))))
	*(*uint8)(unsafe.Add(a, uint32(q+cm))) = uint8(di)
	cn = 4
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(p+cn))))
	*(*uint8)(unsafe.Add(a, uint32(q+cn))) = uint8(dj)
	co = 5
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(p+co))))
	*(*uint8)(unsafe.Add(a, uint32(q+co))) = uint8(dk)
	cp = 6
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(p+cp))))
	*(*uint8)(unsafe.Add(a, uint32(q+cp))) = uint8(dl)
	cq = 7
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(p+cq))))
	*(*uint8)(unsafe.Add(a, uint32(q+cq))) = uint8(dm)
	aH = 8
	cr = cj - aH
	if cr != 0 {
		cj = cr
		p = p + aH
		q = q + aH
		goto r
	}
	goto a
s:
	m.StepsLeft = b - 1
	Fn7785(m, l0, 8518124)
	a = m.M
	b = m.StepsLeft
	c4 = m.ExcPending
	if c4 != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	m.StepsLeft = b - 1
	Fn7785(m, l0, 8466136)
	a = m.M
	b = m.StepsLeft
	c3 = m.ExcPending
	if c3 != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	m.StepsLeft = b - 1
	Fn7785(m, l0, 8465841)
	a = m.M
	b = m.StepsLeft
	c2 = m.ExcPending
	if c2 != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+396))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+437)))
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+408))
	aK = 3
	aL = int32(uint32(e) >> (uint(aK) % 32))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	D = h * e
	if 8 <= uint32(e) {
		goto v
	}
	aM = int32(uint32(D+7) >> (uint(aK) % 32))
w:
	if aJ != aM {
		goto x
	}
	aN = 0
y:
	if aN != 0 {
		goto u
	}
	if h == 0 {
		goto t
	}
	aO = 0
	V = D & 7
	if V == aO {
		v = aI
		X = aI
		Y = aO
		goto e
	}
	aP = 7
	if uint32(aP) < uint32(e) {
		goto z
	}
	aQ = int32(uint32(D+aP) >> 3)
A:
	aR = 1
	W = l1 + aQ - aR
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+226)))
	if cs&aR != 0 {
		v = W
		X = aS
		Y = int32(255) << (uint(V) % 32)
		goto e
	}
	v = W
	X = aS
	Y = int32(base.Ui32(int32(255)) >> (uint(V) % 32))
e:
	w = C + 1
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+436)))
	if ct == 0 {
		goto c
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	if base.B2i32(aT&2 == 0)|base.B2i32(5 < uint32(g)) != 0 {
		goto c
	}
	switch l2 {
	case 0:
		goto B
	case 1:
		goto C
	default:
	}
c:
	bR = 3
	bS = 7
	if uint32(bS) < uint32(e) {
		goto D
	}
	av = int32(uint32(D+bS) >> (uint(bR) % 32))
E:
	if av == 0 {
		goto f
	}
	base.MemoryCopy(m, l1, w, av)
f:
	if v == 0 {
		goto a
	}
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	c0 = (X^bT)&Y ^ bT
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(c0)
	goto a
v:
	aM = aL * h
	goto w
x:
	aN = aJ
	goto y
z:
	aQ = h * aL
	goto A
g:
	aW = 1
	Z = aV << (uint(3-int32(uint32(g+aW)>>(uint(aW)%32))) % 32)
	aa = Z & 7
	if uint32(h) <= uint32(aa) {
		goto a
	}
	if uint32(e) <= 7 {
		goto F
	}
	if e&7 != 0 {
		goto s
	}
	t = int32(uint32(e) >> 3)
	f = t * (h - aa)
	u = t * aa
	if l2 != 0 {
		goto G
	}
	d = t
H:
	r = w + u
	s = l1 + u
	a6 = 1
	c = t << (uint(int32(uint32(7-g)>>(uint(a6)%32))) % 32)
	switch d - a6 {
	case 0:
		goto I
	case 1:
		goto J
	case 2:
		goto K
	default:
	}
	bh = 1
	if int32(int64(r|d)|int64(c))&bh|(s&bh|base.B2i32(15 < uint32(d))) == 0 {
		goto L
	}
	if d != 0 {
		goto M
	}
N:
	if uint32(f) <= uint32(c) {
		goto a
	}
	Q = int32(int64(c) + int64(u))
	at = d
	au = f
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bP = 0 - c + au
	if uint32(at) < uint32(bP) {
		goto P
	}
	R = bP
Q:
	if R != 0 {
		goto R
	}
S:
	bQ = au - c
	if uint32(c) < uint32(bQ) {
		Q = int32(int64(Q) + int64(c))
		at = R
		au = bQ
		goto O
	}
	goto a
C:
	aU = 1
	if g&aU == 0 {
		goto c
	}
	aV = aU
	goto g
B:
	aV = g & 1
	goto g
F:
	aX = 2
	if e == aX {
		goto T
	}
	aY = aX
U:
	if e != 1 {
		goto V
	}
	x = 0
W:
	aZ = base.I32_div_u_s(int32(8), e)
	if aT&65536 != 0 {
		goto X
	}
	if l2 != 0 {
		E = x*12 + g<<1&508 + 10812724
		goto d
	}
	E = x*24 + g<<2 + 10812616
d:
	cu = *(*int32)(unsafe.Add(a, uint32(E)))
	F = cu
	G = l1
	ab = h
	H = w
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a0 = F & 255
	if a0 != 0 {
		goto Z
	}
aa:
	if uint32(ab) <= uint32(aZ) {
		goto f
	}
	a3 = 1
	F = base.I32_rotl(F, int32(24))
	G = G + a3
	ab = ab - aZ
	H = H + a3
	goto Y
T:
	aY = 1
	goto U
V:
	x = aY
	goto W
X:
	if l2 != 0 {
		E = x*12 + g<<1&508 + 10812688
		goto d
	}
	E = x*24 + g<<2 + 10812544
	goto d
Z:
	if a0 != 255 {
		goto ab
	}
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	a2 = cw
ac:
	*(*uint8)(unsafe.Add(a, uint32(G))) = uint8(a2)
	goto aa
ab:
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	a2 = F&(a1^cv) ^ a1
	goto ac
G:
	a4 = t << (uint(int32(uint32(6-g)>>1)) % 32)
	if uint32(a4) < uint32(f) {
		goto ad
	}
	a5 = f
ae:
	d = a5
	goto H
ad:
	a5 = a4
	goto ae
J:
	ae = f
	K = u
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bd = l1 + K
	be = K + C
	bf = 1
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(be+bf))))
	*(*uint8)(unsafe.Add(a, uint32(bd))) = uint8(cF)
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(be+2))))
	*(*uint8)(unsafe.Add(a, uint32(bd+bf))) = uint8(cG)
	if uint32(ae) <= uint32(c) {
		goto a
	}
	af = int32(int64(c) + int64(K))
	bg = ae - c
	if 1 < uint32(bg) {
		ae = bg
		K = af
		goto af
	}
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(af+C+1))))
	*(*uint8)(unsafe.Add(a, uint32(l1+af))) = uint8(cH)
	m.StepsLeft = b
	return
I:
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(cD)
	if uint32(f) <= uint32(c) {
		goto a
	}
	J = int32(int64(c) + int64(u))
	bb = f
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(J+w))))
	*(*uint8)(unsafe.Add(a, uint32(l1+J))) = uint8(cE)
	bc = bb - c
	if uint32(c) < uint32(bc) {
		J = int32(int64(J) + int64(c))
		bb = bc
		goto ag
	}
	goto a
K:
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(cx)
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(r)+1)))
	*(*uint8)(unsafe.Add(a, uint32(s)+1)) = uint8(cy)
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(r)+2)))
	*(*uint8)(unsafe.Add(a, uint32(s)+2)) = uint8(cz)
	if uint32(f) <= uint32(c) {
		goto a
	}
	I = int32(int64(c) + int64(u))
	a7 = f
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ac = l1 + I
	ad = I + C
	a8 = 1
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(ad+a8))))
	*(*uint8)(unsafe.Add(a, uint32(ac))) = uint8(cA)
	a9 = 2
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(ad+a9))))
	*(*uint8)(unsafe.Add(a, uint32(ac+a8))) = uint8(cB)
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(ad+3))))
	*(*uint8)(unsafe.Add(a, uint32(ac+a9))) = uint8(cC)
	ba = a7 - c
	if uint32(c) < uint32(ba) {
		I = int32(int64(I) + int64(c))
		a7 = ba
		goto ah
	}
	goto a
L:
	L = c - d
	if int32(int64(r|s|d)|int64(c))&2 == 0 {
		goto i
	}
	ag = d - 2
	ah = 1
	bi = (int32(uint32(ag)>>(uint(ah)%32)) + ah) & 7
	bj = 14
	ai = f
	aj = r
	ak = s
	al = (h-Z)*t - c
	am = 0
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ag&bj == bj {
		goto aj
	}
	an = aj
	bk = bi
	ao = ak
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cI = int32(*(*uint16)(unsafe.Add(a, uint32(an))))
	*(*uint16)(unsafe.Add(a, uint32(ao))) = uint16(cI)
	bl = 2
	bm = ao + bl
	bn = an + bl
	bo = bk - 1
	if bo != 0 {
		an = bn
		bk = bo
		ao = bm
		goto ak
	}
	ap = bm
	bp = d - bi<<(uint(ah)%32)
	aq = bn
al:
	if 14 <= uint32(ag) {
		goto am
	}
	bB = aq
	bC = ap
an:
	if uint32(ai) <= uint32(c) {
		goto a
	}
	N = bC + L
	O = bB + L
	y = ai - c
	if uint32(d) <= uint32(y) {
		ai = y
		aj = O
		ak = N
		al = al - c
		am = am + 1
		goto ai
	}
	if y&7 != 0 {
		goto ao
	}
	bD = y
	bE = O
	bF = N
ap:
	if 4294967288 < uint32(c-f+c*am) {
		goto a
	}
	bG = bD
	k = bE
	l = bF
aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(cS)
	bH = 1
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(k+bH))))
	*(*uint8)(unsafe.Add(a, uint32(l+bH))) = uint8(cT)
	bI = 2
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(k+bI))))
	*(*uint8)(unsafe.Add(a, uint32(l+bI))) = uint8(cU)
	bJ = 3
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(k+bJ))))
	*(*uint8)(unsafe.Add(a, uint32(l+bJ))) = uint8(cV)
	bK = 4
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(k+bK))))
	*(*uint8)(unsafe.Add(a, uint32(l+bK))) = uint8(cW)
	bL = 5
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(k+bL))))
	*(*uint8)(unsafe.Add(a, uint32(l+bL))) = uint8(cX)
	bM = 6
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(k+bM))))
	*(*uint8)(unsafe.Add(a, uint32(l+bM))) = uint8(cY)
	bN = 7
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(k+bN))))
	*(*uint8)(unsafe.Add(a, uint32(l+bN))) = uint8(cZ)
	as = 8
	bO = bG - as
	if bO != 0 {
		bG = bO
		k = k + as
		l = l + as
		goto aq
	}
	goto a
aj:
	ap = ak
	bp = d
	aq = aj
	goto al
am:
	i = aq
	j = ap
	bq = bp
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cJ = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(cJ)
	br = 2
	cK = int32(*(*uint16)(unsafe.Add(a, uint32(i+br))))
	*(*uint16)(unsafe.Add(a, uint32(j+br))) = uint16(cK)
	bs = 4
	cL = int32(*(*uint16)(unsafe.Add(a, uint32(i+bs))))
	*(*uint16)(unsafe.Add(a, uint32(j+bs))) = uint16(cL)
	bt = 6
	cM = int32(*(*uint16)(unsafe.Add(a, uint32(i+bt))))
	*(*uint16)(unsafe.Add(a, uint32(j+bt))) = uint16(cM)
	bu = 8
	cN = int32(*(*uint16)(unsafe.Add(a, uint32(i+bu))))
	*(*uint16)(unsafe.Add(a, uint32(j+bu))) = uint16(cN)
	bv = 10
	cO = int32(*(*uint16)(unsafe.Add(a, uint32(i+bv))))
	*(*uint16)(unsafe.Add(a, uint32(j+bv))) = uint16(cO)
	bw = 12
	cP = int32(*(*uint16)(unsafe.Add(a, uint32(i+bw))))
	*(*uint16)(unsafe.Add(a, uint32(j+bw))) = uint16(cP)
	bx = 14
	cQ = int32(*(*uint16)(unsafe.Add(a, uint32(i+bx))))
	*(*uint16)(unsafe.Add(a, uint32(j+bx))) = uint16(cQ)
	ar = 16
	by = j + ar
	bz = i + ar
	bA = bq - ar
	if bA != 0 {
		i = bz
		j = by
		bq = bA
		goto ar
	}
	bB = bz
	bC = by
	goto an
ao:
	P = 0
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(P+O))))
	*(*uint8)(unsafe.Add(a, uint32(N+P))) = uint8(cR)
	z = P + 1
	if al&7 != z {
		P = z
		goto as
	}
	bD = y - z
	bE = z + O
	bF = N + z
	goto ap
M:
	base.MemoryCopy(m, s, r, d)
	goto N
P:
	R = at
	goto Q
R:
	base.MemoryCopy(m, l1+Q, Q+w, R)
	goto S
D:
	av = h * int32(uint32(e)>>(uint(bR)%32))
	goto E
b:
	m.StepsLeft = b
	return
k:
	aE = az
	b2 = d
	aF = ay
	goto m
n:
	n = aF
	o = aE
	b3 = b2
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(o))) = c6
	b4 = 4
	c7 = *(*int32)(unsafe.Add(a, uint32(n+b4)))
	*(*int32)(unsafe.Add(a, uint32(o+b4))) = c7
	b5 = 8
	c8 = *(*int32)(unsafe.Add(a, uint32(n+b5)))
	*(*int32)(unsafe.Add(a, uint32(o+b5))) = c8
	b6 = 12
	c9 = *(*int32)(unsafe.Add(a, uint32(n+b6)))
	*(*int32)(unsafe.Add(a, uint32(o+b6))) = c9
	b7 = 16
	da = *(*int32)(unsafe.Add(a, uint32(n+b7)))
	*(*int32)(unsafe.Add(a, uint32(o+b7))) = da
	b8 = 20
	db = *(*int32)(unsafe.Add(a, uint32(n+b8)))
	*(*int32)(unsafe.Add(a, uint32(o+b8))) = db
	b9 = 24
	dc = *(*int32)(unsafe.Add(a, uint32(n+b9)))
	*(*int32)(unsafe.Add(a, uint32(o+b9))) = dc
	ca = 28
	dd = *(*int32)(unsafe.Add(a, uint32(n+ca)))
	*(*int32)(unsafe.Add(a, uint32(o+ca))) = dd
	aG = 32
	cb = o + aG
	cc = n + aG
	cd = b3 - aG
	if cd != 0 {
		n = cc
		o = cb
		b3 = cd
		goto at
	}
	ce = cc
	cf = cb
	goto o
p:
	U = 0
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	de = int32(*(*uint8)(unsafe.Add(a, uint32(U+T))))
	*(*uint8)(unsafe.Add(a, uint32(S+U))) = uint8(de)
	B = U + 1
	if aA&7 != B {
		U = B
		goto au
	}
	cg = A - B
	ch = B + T
	ci = S + B
	goto q
}
func Fn8067(m *base.Module, l0 int32, l1 int32) {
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
	q = *(*int32)(unsafe.Add(a, _consts[51]))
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
	Fn672(m, B, A, z, x, y)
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
	o = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[52])))
	if o != 0 {
		goto F
	}
	if uint32(C) <= 255 {
		goto G
	}
	b0 = C
H:
	m.StepsLeft = b - 1
	b1 = Fn7744(m, c)
	a = m.M
	b = m.StepsLeft
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	dL = Fn7757(m, b1)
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
	dN = Fn7744(m, c)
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
	Fn8038(m, l1, i)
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
	Fn671(m, bB, bB)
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
	bq = Fn699(m, aL, bK)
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
	du = *(*int32)(unsafe.Add(a, _consts[51]))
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
	dA = Fn696(m, aM, p+12, bL)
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
	Fn679(m, 2, 8604123, p)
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
	dH = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[53])))
	dI = *(*int32)(unsafe.Add(a, uint32(ab)+1040))
	dJ = *(*int32)(unsafe.Add(a, uint32(ab)+2064))
	b0 = dG<<16 + dH<<24 + dI<<8 + dJ
	goto H
K:
	cO = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[54])))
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
	fy = Fn10509(m, h, O)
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
	fY = Fn10510(m, aD, aC, 1)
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
	fA = Fn10509(m, h, P)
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
	f3 = Fn10508(m, aF, aE)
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
	fM = Fn7937(m, u, base.F64_promote_f32(aG))
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(u)+48)) = 0
	f8 = *(*int64)(unsafe.Add(a, uint32(g)+4))
	*(*int64)(unsafe.Add(a, uint32(u)+56)) = f8
	m.StepsLeft = b - 1
	fN = Fn7947(m, cV+-16, u, n)
	a = m.M
	b = m.StepsLeft
	m.G0 = u - cW
	bj = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bk = *(*int32)(unsafe.Add(a, uint32(n)+12))
	m.StepsLeft = b - 1
	aA = Fn7712(m, bj, bk)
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
	*(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[55]))) = 1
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
	eX = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[52])))
	eY = *(*int32)(unsafe.Add(a, uint32(c)+8))
	eZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	f = Fn7712(m, eY, eZ)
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
	eo = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[52])))
	ep = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eq = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	d = Fn7712(m, ep, eq)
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
	dQ = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[52])))
	dR = *(*int32)(unsafe.Add(a, uint32(c)+8))
	dS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	e = Fn7712(m, dR, dS)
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
	Fn7713(m, g)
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
	b2 = 4102
aS:
	dU = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[56]))) = 4294967296
	dV = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[57]))) = dV
	b3 = 0
	dW = m.G0
	ac = dW - 1024
	m.G0 = ac
	dX = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[52])))
	if dX != 0 {
		goto k
	}
	dY = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[52])))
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
	b2 = 4101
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
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[56]))) = dU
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
	ed = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(E+3088))) = 0
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[53]))) = ed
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
	b8 = Fn7715(m, c, d4, d5, d6, d7)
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
	ei = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[52])))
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
	Fn7725(m, e, F, aV+eh, cg)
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
	Fn7713(m, g)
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
	ci = 4102
ba:
	es = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[56]))) = 4294967296
	et = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[57]))) = et
	cj = 0
	eu = m.G0
	ak = eu - 1024
	m.G0 = ak
	ev = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[52])))
	if ev != 0 {
		goto l
	}
	ew = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[52])))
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
	ci = 4101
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
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[56]))) = es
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
	eL = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(H+3088))) = 0
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[53]))) = eL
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
	co = Fn7715(m, c, eC, eD, eE, eF)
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
	eR = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[52])))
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
	Fn7725(m, d, a0+eP, eQ+(I^cv), cx)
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
	Fn7713(m, g)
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
	cz = 4102
bs:
	e1 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[56]))) = 4294967296
	e2 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[57]))) = e2
	cA = 0
	e3 = m.G0
	as = e3 - 1024
	m.G0 = as
	e4 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[52])))
	if e4 != 0 {
		goto m
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[52])))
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
	cz = 4101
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
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[56]))) = e1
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
	fk = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(K+3088))) = 0
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[53]))) = fk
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
	cF = Fn7715(m, c, fb, fc, fd, fe)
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
	fp = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[52])))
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
	Fn7725(m, f, fo+(L^-1), N, cN)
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
	Fn7713(m, g)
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
	fX = Fn10510(m, h, float64(0), 0)
	a = m.M
	b = m.StepsLeft
	j = fX
	goto c
as:
	j = base.F64_sub(h, h)
	goto c
av:
	m.StepsLeft = b - 1
	f1 = Fn10508(m, aD, aC)
	a = m.M
	b = m.StepsLeft
	j = base.F64_neg(f1)
	goto c
au:
	m.StepsLeft = b - 1
	f0 = Fn10510(m, aD, aC, 1)
	a = m.M
	b = m.StepsLeft
	j = base.F64_neg(f0)
	goto c
at:
	m.StepsLeft = b - 1
	fZ = Fn10508(m, aD, aC)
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
	f2 = Fn10508(m, h, float64(0))
	a = m.M
	b = m.StepsLeft
	k = f2
	goto d
az:
	m.StepsLeft = b - 1
	f6 = Fn10510(m, aF, aE, 1)
	a = m.M
	b = m.StepsLeft
	k = f6
	goto d
ay:
	m.StepsLeft = b - 1
	f5 = Fn10508(m, aF, aE)
	a = m.M
	b = m.StepsLeft
	k = base.F64_neg(f5)
	goto d
ax:
	m.StepsLeft = b - 1
	f4 = Fn10510(m, aF, aE, 1)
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
	fB = Fn7937(m, t, base.F64_promote_f32(aG))
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(t)+48)) = 0
	f7 = *(*int64)(unsafe.Add(a, uint32(g)+4))
	*(*int64)(unsafe.Add(a, uint32(t)+56)) = f7
	m.StepsLeft = b - 1
	fC = Fn7947(m, cQ+-16, t, n)
	a = m.M
	b = m.StepsLeft
	m.G0 = t - cR
	a9 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	ba = *(*int32)(unsafe.Add(a, uint32(n)+12))
	m.StepsLeft = b - 1
	az = Fn7712(m, a9, ba)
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
	*(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[55]))) = bb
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
	Fn7713(m, g)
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
	fG = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[58])))
	cT = 2
	fH = *(*int32)(unsafe.Add(a, uint32(fG+bf<<(uint(cT)%32))))
	fI = *(*int32)(unsafe.Add(a, uint32(fH+bg<<(uint(cT)%32))))
	bh = fI
w:
	fJ = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[58])))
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
	fR = Fn7946(m, g, da, c9, s, 0)
	a = m.M
	b = m.StepsLeft
	bo = fR
x:
	fS = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[58])))
	fT = *(*int32)(unsafe.Add(a, uint32(fS+R<<2)))
	*(*int32)(unsafe.Add(a, uint32(fT+bn))) = bo
	c0 = 1
	bl = bl - c0
	bm = bm + c0
	bn = bn + 4
	goto aD
bM:
	m.StepsLeft = b - 1
	Fn7713(m, g)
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
func Fn8783(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var b2, c, aP, aQ, b3, aR, R, aS, aT, u, b4, k, aU, aV, aW, S int32
	var b5, b6, b7, q, v, C, T, D, U, aX, b8, V, W, i, aY, E int32
	var X, Y, Z, aZ, a0, a1, a2, b9, ca, cb, cc, e, F, aa, cd, G int32
	var d, f, g, h, ab, H, w, ce, ac, ad, cf, a3, a4, cg, ch, ci int32
	var x, ae, af, cj, ag, ck, ah, cl, a5, cm, cn, a6, co, a7, ai, I int32
	var J, y, z, a8, r, cp, cq, a9, K, ba, l, cr, cs, ct, cu, cv int32
	var bb, aj, cw, bc, bd, be, bf, cx, cy, cz, L, ak, al, cA, am, bg int32
	var cB, cC, cD, an, cE, bh, bi, ao, N, O, bj, bk, cF, cG, bl, cH int32
	var cI, bm, cJ, cK, bn, cL, cM, bo, cN, cO, A, ap, aq, cP, ar, cQ int32
	var bp, cR, as, at, bq, br, cS, bs, au, bt, bu, av, aw, ax, bv, ay int32
	var bw, bx, by, cT, cU, cV, bz, bA, bB, bC, bD, cW, cX, cY, cZ, az int32
	var c0, c1, s, aA, aB, bE, bF, aC, bG, c2, bH, n, aD, P, aE, c3 int32
	var bI, c4, t, bJ, c5, c6, c7, c8, c9, bK, da, db, dc, bL, dd, bM int32
	var de, Q, aF, aG, bN, df, bO, bP, bQ, aH, bR, bS, bT, o, dg, dh int32
	var di, bU, dj, dk, dl, bV, p, dm, dn, do, dp, aI, bW, dq, dr, aJ int32
	var ds, dt, du, bX, dv, B, aK, aL, dw, aM, dx, bY, dy, bZ, aN, dz int32
	var aO, b0, b1, dA, dB, dC, j int32
	b2 = m.G0
	c = b2 - 448
	m.G0 = c
	aP = l0 + 16
	*(*int32)(unsafe.Add(a, uint32(c)+444)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+440)) = aQ
	if aQ == 0 {
		goto p
	}
	aR = 8
	if uint32(aR) <= uint32(l5) {
		goto q
	}
	R = l5
r:
	aS = 0
	if uint32(l6) <= 73 {
		goto s
	}
	aT = aS
t:
	u = aS
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if u != R {
		goto v
	}
	k = R
w:
	*(*int32)(unsafe.Add(a, uint32(c)+436)) = 0
	aU = 1
	aV = aU
	aW = aU
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aV != 0 {
		goto y
	}
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if dA&64 != 0 {
		j = l0
		goto b
	}
	dB = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = dB + 1
	j = l0
b:
	m.G0 = c + 448
	m.StepsLeft = b
	return j
p:
	b3 = *(*int32)(unsafe.Add(a, _consts[10]))
	j = b3
	goto b
q:
	R = aR
	goto r
s:
	aT = l6
	goto t
z:
	u = u + 1
	goto u
v:
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(l4+u))))
	if b4 != 0 {
		goto z
	}
	k = u
	goto w
A:
	dC = *(*int32)(unsafe.Add(a, uint32(c)+440))
	aV = dC
	aW = v
	goto x
y:
	S = c - -64
	b5 = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	m.StepsLeft = b - 1
	b6 = m.T0[b5].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, c+444, c+440, S, 90, c+436)
	a = m.M
	b = m.StepsLeft
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	q = S
	v = aW
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(S+b6<<2) <= uint32(q) {
		goto A
	}
	C = *(*int32)(unsafe.Add(a, uint32(q)))
	T = q + 4
	D = v & base.B2i32(C == 32)
	if D != 0 {
		q = T
		v = D
		goto e
	}
	if uint32(C-127) < 4294967202 {
		goto f
	}
	switch C - 61 {
	case 0, 2:
		goto f
	case 1:
		q = T
		v = D
		goto e
	default:
	}
	if C != 95 {
		q = T
		v = D
		goto e
	}
f:
	*(*int32)(unsafe.Add(a, uint32(c)+444)) = aP
	*(*int64)(unsafe.Add(a, uint32(c)+44)) = 0
	U = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+440)) = U
	m.StepsLeft = b - 1
	aX = Fn4978(m, U+17)
	a = m.M
	b = m.StepsLeft
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = 4294967359
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = aX
	V = aX + 16
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = V
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = U + V
	W = k + 1
	i = c + 40
	aY = 0
	E = aY
	X = V
	Y = aT
	Z = aY
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aZ = c - -64 + E<<2
	a0 = X
	a1 = Y
	a2 = Z
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(c)+440))
	if b9 != 0 {
		goto C
	}
	K = c + 36
	ba = 0
	l = *(*int32)(unsafe.Add(a, uint32(K)+24))
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = ba
	*(*int64)(unsafe.Add(a, uint32(l))) = 94489280513
	cr = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = cr - l - 16
	cs = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*uint8)(unsafe.Add(a, uint32(cs))) = uint8(ba)
	ct = *(*int32)(unsafe.Add(a, uint32(K)+20))
	if ct == 4 {
		goto D
	}
	cu = *(*int32)(unsafe.Add(a, uint32(l)+4))
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = cu | 512
D:
	j = l
	goto b
a:
	m.StepsLeft = b
	return 0
c:
	j = 0
	goto b
E:
	cG = *(*int32)(unsafe.Add(a, uint32(c)+60))
	bl = cG + 16
	cH = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	m.StepsLeft = b - 1
	cI = Fn10596(m, cH)
	a = m.M
	b = m.StepsLeft
	if 56 <= uint32(f+g-(h+bl)+cI) {
		goto F
	}
	if bl == f {
		as = g
		at = h
		goto h
	}
	bn = c + 36
	m.StepsLeft = b - 1
	cL = Fn8421(m, bn, bn, i, 1)
	a = m.M
	b = m.StepsLeft
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	if cL != 0 {
		goto c
	}
	bo = *(*int32)(unsafe.Add(a, uint32(c)+36))
	cN = 32
	*(*uint8)(unsafe.Add(a, uint32(bo))) = uint8(cN)
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = bo + 1
	as = g
	at = h
h:
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	bq = *(*int32)(unsafe.Add(a, uint32(c)+440))
	m.StepsLeft = b - 1
	br = Fn4978(m, bq+17)
	a = m.M
	b = m.StepsLeft
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4294967359
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = br
	bs = br + 16
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bs
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bs + bq
	au = e - d
	bt = au >> 2
	if 5 <= uint32(bt-86) {
		goto G
	}
	bu = 1
H:
	av = bu
	aw = d
	ax = bt
	bv = as
	ay = e
	bw = at
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if av == 0 {
		goto I
	}
	if l3 != 0 {
		goto J
	}
	bz = 81
K:
	bA = aw
	bB = bv
	bC = bw
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bD = c + 36
	cW = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	m.StepsLeft = b - 1
	cX = Fn10596(m, cW)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	cY = Fn8421(m, bD, bD, i, cX+5)
	a = m.M
	b = m.StepsLeft
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	if cY != 0 {
		goto c
	}
	az = *(*int32)(unsafe.Add(a, uint32(c)+36))
	c0 = 16189
	*(*uint16)(unsafe.Add(a, uint32(az))) = uint16(c0)
	c1 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	s = az + 5
	aA = c1
	aB = az + bB - bC - 84
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bE = s - 3
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(aA))))
	if bF != 0 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = s
	bG = 63
	*(*uint8)(unsafe.Add(a, uint32(s-1))) = uint8(bG)
	*(*uint8)(unsafe.Add(a, uint32(s-2))) = uint8(bz)
	*(*uint8)(unsafe.Add(a, uint32(bE))) = uint8(bG)
	c2 = *(*int32)(unsafe.Add(a, uint32(c)+60))
	bH = 12
	n = bA
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aD = ay - n
	P = aD >> 2
	aE = bH
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bI = *(*int32)(unsafe.Add(a, uint32(c)+8))
	c4 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if uint32(aE) < uint32(P) {
		goto Q
	}
	t = P
R:
	bJ = c + 8
	c5 = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	m.StepsLeft = b - 1
	m.T0[c5].(func(*base.Module, int32, int32, int32, int32))(m, n, t, bJ, 0)
	a = m.M
	b = m.StepsLeft
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	c8 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	c9 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bK = 0
	da = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	m.StepsLeft = b - 1
	m.T0[da].(func(*base.Module, int32, int32, int32, int32))(m, bK, bK, bJ, 1)
	a = m.M
	b = m.StepsLeft
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	if l3 != 0 {
		goto S
	}
	bM = *(*int32)(unsafe.Add(a, uint32(c)+32))
	de = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Q = bM + 16
	aF = 0
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(de) <= uint32(Q) {
		bQ = aF
		aH = bM
		goto j
	}
	aG = int32(*(*int8)(unsafe.Add(a, uint32(Q))))
	bN = 0
	if base.B2i32(aG < bN)|base.B2i32(aG == 61) == bN {
		goto U
	}
	bP = 3
V:
	Q = Q + 1
	aF = bP + aF
	goto T
d:
	goto E
W:
	cv = *(*int32)(unsafe.Add(a, uint32(c)+440))
	if cv != 0 {
		goto X
	}
	if uint32(e) <= uint32(d) {
		goto k
	}
	cw = *(*int32)(unsafe.Add(a, uint32(c)+60))
	bc = cw + 16
	if f == bc {
		goto k
	}
	bd = 2
	be = (e - d) >> (uint(bd) % 32)
	if 75 <= uint32(g-h+ab>>(uint(bd)%32)+f-bc) {
		goto Y
	}
	bg = c + 36
	m.StepsLeft = b - 1
	cB = Fn8421(m, bg, bg, i, be+1)
	a = m.M
	b = m.StepsLeft
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	if cB != 0 {
		goto c
	}
	cD = *(*int32)(unsafe.Add(a, uint32(c)+36))
	an = cD
Z:
	cE = 32
	*(*uint8)(unsafe.Add(a, uint32(an))) = uint8(cE)
	bh = an
	bi = 0
aa:
	ao = bi
	N = d
	O = bh
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ao == 0 {
		goto ab
	}
	if uint32(e) <= uint32(N) {
		a0 = O
		a1 = g
		a2 = h
		goto B
	}
	cF = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*uint8)(unsafe.Add(a, uint32(O))) = uint8(cF)
	ao = 0
	N = N + 4
	goto l
C:
	ca = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	m.StepsLeft = b - 1
	cb = m.T0[ca].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, c+444, c+440, aZ, 90-E, c+436)
	a = m.M
	b = m.StepsLeft
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	e = aZ + cb<<2
	F = 0
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aa = c - -64 + F
	if base.B2i32(299 < F)|base.B2i32(uint32(e) <= uint32(aa)) != 0 {
		goto m
	}
	cd = *(*int32)(unsafe.Add(a, uint32(aa)))
	if cd != 32 {
		goto m
	}
	F = F + 4
	goto ac
ad:
	G = aa
	d = c - -64
	f = a0
	g = a1
	h = a2
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ab = G - d
	H = G
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(e) <= uint32(H) {
		goto W
	}
	w = *(*int32)(unsafe.Add(a, uint32(H)))
	if uint32(w-127) < 4294967201 {
		goto d
	}
	switch w - 61 {
	case 0, 2:
		goto d
	case 1:
		goto af
	default:
	}
	if w == 95 {
		goto d
	}
af:
	ce = base.B2i32(w != 32)
	ac = ab + 4
	if base.B2i32(ce == 0)&base.B2i32(297 <= ac) != 0 {
		goto d
	}
	ad = H + 4
	if w != 32 {
		ab = ac
		H = ad
		goto ae
	}
	cf = *(*int32)(unsafe.Add(a, uint32(c)+60))
	a3 = cf + 16
	if 76 <= uint32(g-h+ac>>2+f-a3) {
		goto ag
	}
	if a3 == f {
		ai = f
		I = g
		J = h
		goto o
	}
	a5 = c + 36
	m.StepsLeft = b - 1
	cm = Fn8421(m, a5, a5, i, (e-d)>>2+1)
	a = m.M
	b = m.StepsLeft
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	if cm != 0 {
		goto c
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	co = 32
	*(*uint8)(unsafe.Add(a, uint32(a6))) = uint8(co)
	a7 = a6 + 1
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = a7
	ai = a7
	I = g
	J = h
o:
	y = d
	z = ai
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(ad-4) <= uint32(y) {
		goto ai
	}
	cq = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(cq)
	a9 = z + 1
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = a9
	y = y + 4
	z = a9
	goto ah
m:
	goto ad
ag:
	a4 = c + 36
	m.StepsLeft = b - 1
	cg = Fn8421(m, a4, a4, i, W+(e-d)>>2)
	a = m.M
	b = m.StepsLeft
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	if cg != 0 {
		goto c
	}
	ci = *(*int32)(unsafe.Add(a, uint32(c)+36))
	x = ci
	ae = l4
	af = k
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if af == 0 {
		ck = 32
		*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(ck)
		ah = x + 1
		*(*int32)(unsafe.Add(a, uint32(c)+36)) = ah
		cl = *(*int32)(unsafe.Add(a, uint32(c)+60))
		ai = ah
		I = 0
		J = ah - cl - 16
		goto o
	}
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(cj)
	ag = 1
	x = x + ag
	ae = ae + ag
	af = af - ag
	goto aj
ai:
	a8 = y + 4
	r = ad
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(e) <= uint32(r) {
		G = r
		d = a8
		f = z
		g = I
		h = J
		goto n
	}
	cp = *(*int32)(unsafe.Add(a, uint32(r)))
	if cp != 32 {
		G = r
		d = a8
		f = z
		g = I
		h = J
		goto n
	}
	r = r + 4
	goto ak
X:
	bb = c - -64
	if d-bb < 17 {
		goto d
	}
	if d == e {
		E = 0
		X = f
		Y = g
		Z = h
		goto g
	}
	aj = e - d
	if aj != 0 {
		goto al
	}
am:
	E = aj >> 2
	X = f
	Y = g
	Z = h
	goto g
al:
	base.MemoryCopy(m, bb, d, aj)
	goto am
k:
	bh = f
	bi = 1
	goto aa
Y:
	bf = c + 36
	m.StepsLeft = b - 1
	cx = Fn8421(m, bf, bf, i, be+W)
	a = m.M
	b = m.StepsLeft
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	if cx != 0 {
		goto c
	}
	cz = *(*int32)(unsafe.Add(a, uint32(c)+36))
	L = cz
	ak = l4
	al = k
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if al == 0 {
		an = L
		goto Z
	}
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	*(*uint8)(unsafe.Add(a, uint32(L))) = uint8(cA)
	am = 1
	L = L + am
	ak = ak + am
	al = al - am
	goto an
ab:
	bj = 1
	bk = O + bj
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = bk
	ao = bj
	O = bk
	goto l
ao:
	cO = *(*int32)(unsafe.Add(a, uint32(c)+36))
	A = cO
	ap = l4
	aq = k
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aq != 0 {
		goto aq
	}
	cQ = 32
	*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(cQ)
	bp = A + 1
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = bp
	cR = *(*int32)(unsafe.Add(a, uint32(c)+60))
	as = 0
	at = bp - cR - 16
	goto h
F:
	bm = c + 36
	m.StepsLeft = b - 1
	cJ = Fn8421(m, bm, bm, i, W+(e-d)>>2)
	a = m.M
	b = m.StepsLeft
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	if cJ == 0 {
		goto ao
	}
	goto c
aq:
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(cP)
	ar = 1
	A = A + ar
	ap = ap + ar
	aq = aq - ar
	goto ap
G:
	if au != 0 {
		goto ar
	}
as:
	bu = 0
	goto H
ar:
	base.MemoryCopy(m, c - -64, d, au)
	goto as
I:
	bx = c - -64
	by = bx + ax<<2
	cT = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	m.StepsLeft = b - 1
	cU = m.T0[cT].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, c+444, c+440, by, 90-ax, c+436)
	a = m.M
	b = m.StepsLeft
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	av = 1
	aw = bx
	ay = cU<<2 + by
	goto i
J:
	bz = 66
	goto K
at:
	av = 0
	aw = n
	ax = P
	bv = aN
	bw = bZ
	goto i
N:
	*(*uint8)(unsafe.Add(a, uint32(bE))) = uint8(bF)
	aC = 1
	s = s + aC
	aA = aA + aC
	aB = aB + aC
	goto M
Q:
	t = aE
	goto R
j:
	if uint32(c2-aB) < uint32(bQ) {
		goto au
	}
av:
	bT = n + t<<2
	if ay == bT {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c7
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c9 - c8 + aH
	bH = t
	n = bT
	goto O
S:
	dc = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bL = *(*int32)(unsafe.Add(a, uint32(c)+32))
	dd = base.I32_div_u_s(dc-bL-14, int32(3))
	bQ = dd << 2
	aH = bL
	goto j
U:
	df = int32(*(*uint8)(unsafe.Add(a, uint32(aG)+uint32(_consts[59]))))
	if df != 0 {
		goto ax
	}
	bO = 1
ay:
	bP = bO
	goto V
ax:
	bO = 3
	goto ay
az:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c3
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aH + (bI - bS) + 16
	if bR == 0 {
		goto aA
	}
	aO = 1
	b0 = int32(uint32(t) >> (uint(aO) % 32))
	if uint32(b0) <= uint32(aO) {
		goto aB
	}
	b1 = b0
aC:
	aE = b1
	goto P
au:
	bR = base.B2i32(t != 1)
	bS = c4 + 16
	if bR|base.B2i32(bS != bI) != 0 {
		goto az
	}
	goto av
aw:
	o = c + 36
	m.StepsLeft = b - 1
	Fn8785(m, c+8, o, l3)
	a = m.M
	b = m.StepsLeft
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	dh = Fn8421(m, o, o, i, 2)
	a = m.M
	b = m.StepsLeft
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	if dh != 0 {
		j = 0
		goto b
	}
	bU = *(*int32)(unsafe.Add(a, uint32(c)+36))
	dj = 15679
	*(*uint16)(unsafe.Add(a, uint32(bU))) = uint16(dj)
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = bU + 2
	dk = *(*int32)(unsafe.Add(a, uint32(c)+32))
	m.StepsLeft = b - 1
	Fn4930(m, dk)
	a = m.M
	b = m.StepsLeft
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	bV = 0
	p = *(*int32)(unsafe.Add(a, uint32(o)+24))
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = bV
	*(*int64)(unsafe.Add(a, uint32(p))) = 94489280513
	dm = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = dm - p - 16
	dn = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*uint8)(unsafe.Add(a, uint32(dn))) = uint8(bV)
	do = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if do == 4 {
		goto aD
	}
	dp = *(*int32)(unsafe.Add(a, uint32(p)+4))
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = dp | 512
aD:
	j = p
	goto b
aA:
	aI = 0
	bW = c + 8
	dq = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	m.StepsLeft = b - 1
	m.T0[dq].(func(*base.Module, int32, int32, int32, int32))(m, aI, aI, bW, 1)
	a = m.M
	b = m.StepsLeft
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	aJ = c + 36
	m.StepsLeft = b - 1
	Fn8785(m, bW, aJ, l3)
	a = m.M
	b = m.StepsLeft
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	m.StepsLeft = b - 1
	dt = Fn8421(m, aJ, aJ, i, k+3)
	a = m.M
	b = m.StepsLeft
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	if dt != 0 {
		j = aI
		goto b
	}
	bX = *(*int32)(unsafe.Add(a, uint32(c)+36))
	dv = 15679
	*(*uint16)(unsafe.Add(a, uint32(bX))) = uint16(dv)
	B = bX + 2
	aK = l4
	aL = k
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aL != 0 {
		goto aF
	}
	dx = 32
	*(*uint8)(unsafe.Add(a, uint32(B))) = uint8(dx)
	bY = B + 1
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = bY
	dy = *(*int32)(unsafe.Add(a, uint32(c)+60))
	bZ = bY - dy - 16
	aN = 0
	dz = *(*int32)(unsafe.Add(a, uint32(c)+440))
	if base.B2i32(dz == aN)|base.B2i32(4294967290 < uint32(P-91)) != 0 {
		bA = n
		bB = aN
		bC = bZ
		goto L
	}
	if aD != 0 {
		goto aG
	}
aH:
	goto at
aF:
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(aK))))
	*(*uint8)(unsafe.Add(a, uint32(B))) = uint8(dw)
	aM = 1
	B = B + aM
	aK = aK + aM
	aL = aL - aM
	goto aE
aG:
	base.MemoryCopy(m, c - -64, n, aD)
	goto aH
aB:
	b1 = aO
	goto aC
}
func Fn9357(m *base.Module, l0 int32) {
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
	Fn1393(m)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(e)+36)) = 8594288
	*(*int32)(unsafe.Add(b, uint32(e)+32)) = 8408665
	m.StepsLeft = a - 1
	Fn1396(m, 2, e+32)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	c = Fn4505(m)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(b, _consts[60]))
	m.StepsLeft = a - 1
	Fn9347(m, c, u, 0, 1)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(b, _consts[61]))
	m.StepsLeft = a - 1
	Fn9347(m, c, w, 0, 1)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(b, _consts[62]))
	m.StepsLeft = a - 1
	Fn9347(m, c, y, 0, 1)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(b, _consts[63]))
	m.StepsLeft = a - 1
	Fn9347(m, c, A, 0, 1)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(b, _consts[64]))
	m.StepsLeft = a - 1
	Fn9347(m, c, C, 0, 1)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(b, _consts[65]))
	m.StepsLeft = a - 1
	Fn9347(m, c, E, 0, 1)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(b, _consts[66]))
	m.StepsLeft = a - 1
	Fn9347(m, c, G, 0, 1)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(b, _consts[67]))
	m.StepsLeft = a - 1
	Fn9347(m, c, I, 0, 1)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(b, _consts[68]))
	m.StepsLeft = a - 1
	Fn9347(m, c, K, 0, 1)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(b, _consts[69]))
	m.StepsLeft = a - 1
	Fn9347(m, c, N, 0, 1)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(b, _consts[70]))
	m.StepsLeft = a - 1
	Fn9347(m, c, P, 0, 1)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(b, _consts[71]))
	m.StepsLeft = a - 1
	Fn9347(m, c, R, 0, 1)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(b, _consts[72]))
	m.StepsLeft = a - 1
	Fn9347(m, c, T, 0, 1)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(b, _consts[73]))
	m.StepsLeft = a - 1
	Fn9347(m, c, V, 0, 1)
	b = m.M
	a = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(b, _consts[74]))
	m.StepsLeft = a - 1
	Fn9347(m, c, X, 0, 1)
	b = m.M
	a = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(b, _consts[75]))
	m.StepsLeft = a - 1
	Fn9347(m, c, Z, 0, 1)
	b = m.M
	a = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(b, _consts[76]))
	m.StepsLeft = a - 1
	Fn9347(m, c, ab, 0, 1)
	b = m.M
	a = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(b, _consts[77]))
	m.StepsLeft = a - 1
	Fn9347(m, c, ad, 0, 1)
	b = m.M
	a = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(b, _consts[78]))
	m.StepsLeft = a - 1
	Fn9347(m, c, af, 0, 1)
	b = m.M
	a = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(b, _consts[79]))
	m.StepsLeft = a - 1
	Fn9347(m, c, ah, 0, 1)
	b = m.M
	a = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(b, _consts[80]))
	m.StepsLeft = a - 1
	Fn9347(m, c, aj, 0, 1)
	b = m.M
	a = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = *(*int32)(unsafe.Add(b, _consts[81]))
	m.StepsLeft = a - 1
	Fn9347(m, c, al, 0, 1)
	b = m.M
	a = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = *(*int32)(unsafe.Add(b, _consts[82]))
	m.StepsLeft = a - 1
	Fn9347(m, c, an, 0, 1)
	b = m.M
	a = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = *(*int32)(unsafe.Add(b, _consts[83]))
	m.StepsLeft = a - 1
	Fn9347(m, c, ap, 0, 1)
	b = m.M
	a = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	ar = *(*int32)(unsafe.Add(b, _consts[84]))
	m.StepsLeft = a - 1
	Fn9347(m, c, ar, 0, 1)
	b = m.M
	a = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	at = *(*int32)(unsafe.Add(b, _consts[85]))
	m.StepsLeft = a - 1
	Fn9347(m, c, at, 0, 1)
	b = m.M
	a = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	av = *(*int32)(unsafe.Add(b, _consts[86]))
	m.StepsLeft = a - 1
	Fn9347(m, c, av, 0, 1)
	b = m.M
	a = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	ax = *(*int32)(unsafe.Add(b, _consts[87]))
	m.StepsLeft = a - 1
	Fn9347(m, c, ax, 0, 1)
	b = m.M
	a = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	az = *(*int32)(unsafe.Add(b, _consts[88]))
	m.StepsLeft = a - 1
	Fn9347(m, c, az, 0, 1)
	b = m.M
	a = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	aB = *(*int32)(unsafe.Add(b, _consts[89]))
	m.StepsLeft = a - 1
	Fn9347(m, c, aB, 0, 1)
	b = m.M
	a = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	aD = *(*int32)(unsafe.Add(b, _consts[90]))
	m.StepsLeft = a - 1
	Fn9347(m, c, aD, 0, 1)
	b = m.M
	a = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aF = *(*int32)(unsafe.Add(b, _consts[91]))
	m.StepsLeft = a - 1
	Fn9347(m, c, aF, 0, 1)
	b = m.M
	a = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	aH = *(*int32)(unsafe.Add(b, _consts[92]))
	m.StepsLeft = a - 1
	Fn9347(m, c, aH, 0, 1)
	b = m.M
	a = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	aJ = *(*int32)(unsafe.Add(b, _consts[93]))
	m.StepsLeft = a - 1
	Fn9347(m, c, aJ, 0, 1)
	b = m.M
	a = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	aL = *(*int32)(unsafe.Add(b, _consts[94]))
	m.StepsLeft = a - 1
	Fn9347(m, c, aL, 0, 1)
	b = m.M
	a = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	aN = *(*int32)(unsafe.Add(b, _consts[95]))
	m.StepsLeft = a - 1
	Fn9347(m, c, aN, 0, 1)
	b = m.M
	a = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	aP = *(*int32)(unsafe.Add(b, _consts[96]))
	m.StepsLeft = a - 1
	Fn9347(m, c, aP, 0, 1)
	b = m.M
	a = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	aR = *(*int32)(unsafe.Add(b, _consts[97]))
	m.StepsLeft = a - 1
	Fn9347(m, c, aR, 0, 1)
	b = m.M
	a = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	aT = *(*int32)(unsafe.Add(b, _consts[98]))
	m.StepsLeft = a - 1
	Fn9347(m, c, aT, 0, 1)
	b = m.M
	a = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	aV = *(*int32)(unsafe.Add(b, _consts[99]))
	m.StepsLeft = a - 1
	Fn9347(m, c, aV, 0, 1)
	b = m.M
	a = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	aX = *(*int32)(unsafe.Add(b, _consts[100]))
	m.StepsLeft = a - 1
	Fn9347(m, c, aX, 0, 1)
	b = m.M
	a = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	aZ = *(*int32)(unsafe.Add(b, _consts[101]))
	m.StepsLeft = a - 1
	Fn9347(m, c, aZ, 0, 1)
	b = m.M
	a = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	a1 = *(*int32)(unsafe.Add(b, _consts[102]))
	m.StepsLeft = a - 1
	Fn9347(m, c, a1, 0, 1)
	b = m.M
	a = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	a3 = *(*int32)(unsafe.Add(b, _consts[103]))
	m.StepsLeft = a - 1
	Fn9347(m, c, a3, 0, 1)
	b = m.M
	a = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	a5 = *(*int32)(unsafe.Add(b, _consts[104]))
	m.StepsLeft = a - 1
	Fn9347(m, c, a5, 0, 1)
	b = m.M
	a = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	a7 = *(*int32)(unsafe.Add(b, _consts[105]))
	m.StepsLeft = a - 1
	Fn9347(m, c, a7, 0, 1)
	b = m.M
	a = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	a9 = *(*int32)(unsafe.Add(b, _consts[106]))
	m.StepsLeft = a - 1
	Fn9347(m, c, a9, 0, 1)
	b = m.M
	a = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	bb = *(*int32)(unsafe.Add(b, _consts[107]))
	m.StepsLeft = a - 1
	Fn9347(m, c, bb, 0, 1)
	b = m.M
	a = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	bd = *(*int32)(unsafe.Add(b, _consts[108]))
	m.StepsLeft = a - 1
	Fn9347(m, c, bd, 0, 1)
	b = m.M
	a = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	bf = *(*int32)(unsafe.Add(b, _consts[109]))
	m.StepsLeft = a - 1
	Fn9347(m, c, bf, 0, 1)
	b = m.M
	a = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	bh = *(*int32)(unsafe.Add(b, _consts[110]))
	m.StepsLeft = a - 1
	Fn9347(m, c, bh, 0, 1)
	b = m.M
	a = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	bj = *(*int32)(unsafe.Add(b, _consts[111]))
	m.StepsLeft = a - 1
	Fn9347(m, c, bj, 0, 1)
	b = m.M
	a = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	bl = *(*int32)(unsafe.Add(b, _consts[112]))
	m.StepsLeft = a - 1
	Fn9347(m, c, bl, 0, 1)
	b = m.M
	a = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	bn = *(*int32)(unsafe.Add(b, _consts[113]))
	m.StepsLeft = a - 1
	Fn9347(m, c, bn, 0, 1)
	b = m.M
	a = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	bp = *(*int32)(unsafe.Add(b, _consts[114]))
	m.StepsLeft = a - 1
	Fn9347(m, c, bp, 0, 1)
	b = m.M
	a = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	br = Fn4987(m, 8762000)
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
	Fn4565(m, c)
	b = m.M
	a = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(e)+16)) = 8452326
	k = *(*int32)(unsafe.Add(b, uint32(e)+44))
	l = 2
	*(*int32)(unsafe.Add(b, uint32(e)+20)) = k + l
	m.StepsLeft = a - 1
	Fn1396(m, l, e+16)
	b = m.M
	a = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4930(m, k)
	b = m.M
	a = m.StepsLeft
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	d = Fn4505(m)
	b = m.M
	a = m.StepsLeft
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	bB = *(*int32)(unsafe.Add(b, _consts[60]))
	m.StepsLeft = a - 1
	Fn9347(m, d, bB, 1, 0)
	b = m.M
	a = m.StepsLeft
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	bD = *(*int32)(unsafe.Add(b, _consts[61]))
	m.StepsLeft = a - 1
	Fn9347(m, d, bD, 1, 0)
	b = m.M
	a = m.StepsLeft
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	bF = *(*int32)(unsafe.Add(b, _consts[62]))
	m.StepsLeft = a - 1
	Fn9347(m, d, bF, 1, 0)
	b = m.M
	a = m.StepsLeft
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	bH = *(*int32)(unsafe.Add(b, _consts[63]))
	m.StepsLeft = a - 1
	Fn9347(m, d, bH, 1, 0)
	b = m.M
	a = m.StepsLeft
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	bJ = *(*int32)(unsafe.Add(b, _consts[64]))
	m.StepsLeft = a - 1
	Fn9347(m, d, bJ, 1, 0)
	b = m.M
	a = m.StepsLeft
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	bL = *(*int32)(unsafe.Add(b, _consts[65]))
	m.StepsLeft = a - 1
	Fn9347(m, d, bL, 1, 0)
	b = m.M
	a = m.StepsLeft
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	bN = *(*int32)(unsafe.Add(b, _consts[66]))
	m.StepsLeft = a - 1
	Fn9347(m, d, bN, 1, 0)
	b = m.M
	a = m.StepsLeft
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	bP = *(*int32)(unsafe.Add(b, _consts[67]))
	m.StepsLeft = a - 1
	Fn9347(m, d, bP, 1, 0)
	b = m.M
	a = m.StepsLeft
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	bR = *(*int32)(unsafe.Add(b, _consts[68]))
	m.StepsLeft = a - 1
	Fn9347(m, d, bR, 1, 0)
	b = m.M
	a = m.StepsLeft
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	bT = *(*int32)(unsafe.Add(b, _consts[69]))
	m.StepsLeft = a - 1
	Fn9347(m, d, bT, 1, 0)
	b = m.M
	a = m.StepsLeft
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	bV = *(*int32)(unsafe.Add(b, _consts[70]))
	m.StepsLeft = a - 1
	Fn9347(m, d, bV, 1, 0)
	b = m.M
	a = m.StepsLeft
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	bX = *(*int32)(unsafe.Add(b, _consts[71]))
	m.StepsLeft = a - 1
	Fn9347(m, d, bX, 1, 0)
	b = m.M
	a = m.StepsLeft
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	bZ = *(*int32)(unsafe.Add(b, _consts[72]))
	m.StepsLeft = a - 1
	Fn9347(m, d, bZ, 1, 0)
	b = m.M
	a = m.StepsLeft
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	b1 = *(*int32)(unsafe.Add(b, _consts[73]))
	m.StepsLeft = a - 1
	Fn9347(m, d, b1, 1, 0)
	b = m.M
	a = m.StepsLeft
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	b3 = *(*int32)(unsafe.Add(b, _consts[74]))
	m.StepsLeft = a - 1
	Fn9347(m, d, b3, 1, 0)
	b = m.M
	a = m.StepsLeft
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	b5 = *(*int32)(unsafe.Add(b, _consts[75]))
	m.StepsLeft = a - 1
	Fn9347(m, d, b5, 1, 0)
	b = m.M
	a = m.StepsLeft
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	b7 = *(*int32)(unsafe.Add(b, _consts[76]))
	m.StepsLeft = a - 1
	Fn9347(m, d, b7, 1, 0)
	b = m.M
	a = m.StepsLeft
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	b9 = *(*int32)(unsafe.Add(b, _consts[77]))
	m.StepsLeft = a - 1
	Fn9347(m, d, b9, 1, 0)
	b = m.M
	a = m.StepsLeft
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	cb = *(*int32)(unsafe.Add(b, _consts[78]))
	m.StepsLeft = a - 1
	Fn9347(m, d, cb, 1, 0)
	b = m.M
	a = m.StepsLeft
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	cd = *(*int32)(unsafe.Add(b, _consts[79]))
	m.StepsLeft = a - 1
	Fn9347(m, d, cd, 1, 0)
	b = m.M
	a = m.StepsLeft
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	cf = *(*int32)(unsafe.Add(b, _consts[80]))
	m.StepsLeft = a - 1
	Fn9347(m, d, cf, 1, 0)
	b = m.M
	a = m.StepsLeft
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	ch = *(*int32)(unsafe.Add(b, _consts[81]))
	m.StepsLeft = a - 1
	Fn9347(m, d, ch, 1, 0)
	b = m.M
	a = m.StepsLeft
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	cj = *(*int32)(unsafe.Add(b, _consts[82]))
	m.StepsLeft = a - 1
	Fn9347(m, d, cj, 1, 0)
	b = m.M
	a = m.StepsLeft
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	cl = *(*int32)(unsafe.Add(b, _consts[83]))
	m.StepsLeft = a - 1
	Fn9347(m, d, cl, 1, 0)
	b = m.M
	a = m.StepsLeft
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	cn = *(*int32)(unsafe.Add(b, _consts[84]))
	m.StepsLeft = a - 1
	Fn9347(m, d, cn, 1, 0)
	b = m.M
	a = m.StepsLeft
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	cp = *(*int32)(unsafe.Add(b, _consts[85]))
	m.StepsLeft = a - 1
	Fn9347(m, d, cp, 1, 0)
	b = m.M
	a = m.StepsLeft
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	cr = *(*int32)(unsafe.Add(b, _consts[86]))
	m.StepsLeft = a - 1
	Fn9347(m, d, cr, 1, 0)
	b = m.M
	a = m.StepsLeft
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	ct = *(*int32)(unsafe.Add(b, _consts[87]))
	m.StepsLeft = a - 1
	Fn9347(m, d, ct, 1, 0)
	b = m.M
	a = m.StepsLeft
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	cv = *(*int32)(unsafe.Add(b, _consts[88]))
	m.StepsLeft = a - 1
	Fn9347(m, d, cv, 1, 0)
	b = m.M
	a = m.StepsLeft
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	cx = *(*int32)(unsafe.Add(b, _consts[89]))
	m.StepsLeft = a - 1
	Fn9347(m, d, cx, 1, 0)
	b = m.M
	a = m.StepsLeft
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	cz = *(*int32)(unsafe.Add(b, _consts[90]))
	m.StepsLeft = a - 1
	Fn9347(m, d, cz, 1, 0)
	b = m.M
	a = m.StepsLeft
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	cB = *(*int32)(unsafe.Add(b, _consts[91]))
	m.StepsLeft = a - 1
	Fn9347(m, d, cB, 1, 0)
	b = m.M
	a = m.StepsLeft
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	cD = *(*int32)(unsafe.Add(b, _consts[92]))
	m.StepsLeft = a - 1
	Fn9347(m, d, cD, 1, 0)
	b = m.M
	a = m.StepsLeft
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	cF = *(*int32)(unsafe.Add(b, _consts[93]))
	m.StepsLeft = a - 1
	Fn9347(m, d, cF, 1, 0)
	b = m.M
	a = m.StepsLeft
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	cH = *(*int32)(unsafe.Add(b, _consts[94]))
	m.StepsLeft = a - 1
	Fn9347(m, d, cH, 1, 0)
	b = m.M
	a = m.StepsLeft
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	cJ = *(*int32)(unsafe.Add(b, _consts[95]))
	m.StepsLeft = a - 1
	Fn9347(m, d, cJ, 1, 0)
	b = m.M
	a = m.StepsLeft
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	cL = *(*int32)(unsafe.Add(b, _consts[96]))
	m.StepsLeft = a - 1
	Fn9347(m, d, cL, 1, 0)
	b = m.M
	a = m.StepsLeft
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	cN = *(*int32)(unsafe.Add(b, _consts[97]))
	m.StepsLeft = a - 1
	Fn9347(m, d, cN, 1, 0)
	b = m.M
	a = m.StepsLeft
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	cP = *(*int32)(unsafe.Add(b, _consts[98]))
	m.StepsLeft = a - 1
	Fn9347(m, d, cP, 1, 0)
	b = m.M
	a = m.StepsLeft
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	cR = *(*int32)(unsafe.Add(b, _consts[99]))
	m.StepsLeft = a - 1
	Fn9347(m, d, cR, 1, 0)
	b = m.M
	a = m.StepsLeft
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	cT = *(*int32)(unsafe.Add(b, _consts[100]))
	m.StepsLeft = a - 1
	Fn9347(m, d, cT, 1, 0)
	b = m.M
	a = m.StepsLeft
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	cV = *(*int32)(unsafe.Add(b, _consts[101]))
	m.StepsLeft = a - 1
	Fn9347(m, d, cV, 1, 0)
	b = m.M
	a = m.StepsLeft
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	cX = *(*int32)(unsafe.Add(b, _consts[102]))
	m.StepsLeft = a - 1
	Fn9347(m, d, cX, 1, 0)
	b = m.M
	a = m.StepsLeft
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	cZ = *(*int32)(unsafe.Add(b, _consts[103]))
	m.StepsLeft = a - 1
	Fn9347(m, d, cZ, 1, 0)
	b = m.M
	a = m.StepsLeft
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	c1 = *(*int32)(unsafe.Add(b, _consts[104]))
	m.StepsLeft = a - 1
	Fn9347(m, d, c1, 1, 0)
	b = m.M
	a = m.StepsLeft
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	c3 = *(*int32)(unsafe.Add(b, _consts[105]))
	m.StepsLeft = a - 1
	Fn9347(m, d, c3, 1, 0)
	b = m.M
	a = m.StepsLeft
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	c5 = *(*int32)(unsafe.Add(b, _consts[106]))
	m.StepsLeft = a - 1
	Fn9347(m, d, c5, 1, 0)
	b = m.M
	a = m.StepsLeft
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	c7 = *(*int32)(unsafe.Add(b, _consts[107]))
	m.StepsLeft = a - 1
	Fn9347(m, d, c7, 1, 0)
	b = m.M
	a = m.StepsLeft
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	c9 = *(*int32)(unsafe.Add(b, _consts[108]))
	m.StepsLeft = a - 1
	Fn9347(m, d, c9, 1, 0)
	b = m.M
	a = m.StepsLeft
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	db = *(*int32)(unsafe.Add(b, _consts[109]))
	m.StepsLeft = a - 1
	Fn9347(m, d, db, 1, 0)
	b = m.M
	a = m.StepsLeft
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	dd = *(*int32)(unsafe.Add(b, _consts[110]))
	m.StepsLeft = a - 1
	Fn9347(m, d, dd, 1, 0)
	b = m.M
	a = m.StepsLeft
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	df = *(*int32)(unsafe.Add(b, _consts[111]))
	m.StepsLeft = a - 1
	Fn9347(m, d, df, 1, 0)
	b = m.M
	a = m.StepsLeft
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	dh = *(*int32)(unsafe.Add(b, _consts[112]))
	m.StepsLeft = a - 1
	Fn9347(m, d, dh, 1, 0)
	b = m.M
	a = m.StepsLeft
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	dj = *(*int32)(unsafe.Add(b, _consts[113]))
	m.StepsLeft = a - 1
	Fn9347(m, d, dj, 1, 0)
	b = m.M
	a = m.StepsLeft
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	dl = *(*int32)(unsafe.Add(b, _consts[114]))
	m.StepsLeft = a - 1
	Fn9347(m, d, dl, 1, 0)
	b = m.M
	a = m.StepsLeft
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	dn = Fn4987(m, 8762000)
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
	Fn4565(m, d)
	b = m.M
	a = m.StepsLeft
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(e))) = 8448944
	o = *(*int32)(unsafe.Add(b, uint32(e)+44))
	p = 2
	*(*int32)(unsafe.Add(b, uint32(e)+4)) = o + p
	m.StepsLeft = a - 1
	Fn1396(m, p, e)
	b = m.M
	a = m.StepsLeft
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4930(m, o)
	b = m.M
	a = m.StepsLeft
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn1395(m)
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
	Fn9358(m, f, e+44)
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
	Fn9358(m, g, e+44)
	b = m.M
	a = m.StepsLeft
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	goto b
	goto b
}
