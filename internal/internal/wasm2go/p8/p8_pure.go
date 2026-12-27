//go:build !arm64 && !amd64

package p8

import (
	base "github.com/syumai/go-php/internal/internal/wasm2go/base"
	_ "github.com/syumai/go-php/internal/internal/wasm2go/p2"
	"math"
	"unsafe"
)

func Fn2801(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ag, c, ah, e, g, ai, k, aj, l, B, n, d, C, h, D, ak int32
	var E, F, G, al, am, an, ao, o, H, p, ap, q, aq, ar, I, as int32
	var J, K, L, at, r, N, s, au, t, av, aw, O, ax, P, Q, R int32
	var ay, az, i, u, S, v, aA, w, aB, aC, T, aD, U, V, W, aE int32
	var x, X, y, aF, z, aG, aH, Y, aI, Z, aa, ab, aJ, aK, f, ac int32
	var ad, aL, ae, A, aM, aN, aO, aP, af, j, aQ, aR int32
	_, _, _, _ = aq, av, aB, aG
	ag = m.G0
	c = ag - 96
	m.G0 = c
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	switch ah - 6 {
	case 0:
		goto g
	case 1:
		goto h
	default:
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if ac == 10 {
		goto i
	}
	ae = l2
	A = ac
j:
	switch A {
	case 0:
		af = 8596925
		goto e
	default:
	case 2:
		goto k
	case 3:
		goto l
	case 8:
		goto m
	}
	m.StepsLeft = b - 1
	aP = Fn668(m, A)
	a = m.M
	b = m.StepsLeft
	j = aP
d:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	m.StepsLeft = b - 1
	Fn4477(m, 8579645, c)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
b:
	m.G0 = c + 96
	m.StepsLeft = b
	return
h:
	m.StepsLeft = b - 1
	Fn2802(m, l0, l1, l2)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	goto b
g:
	e = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	g = 0
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if g == e {
		goto o
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l1+g+16))))
	k = base.I32_extend8_s(ai)
	if base.B2i32(k < 33)|base.B2i32(k == 58)|base.B2i32(k&255 == 127) == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = l1
	m.StepsLeft = b - 1
	Fn4479(m, 8474136, c+80)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto b
o:
	l = *(*int32)(unsafe.Add(a, uint32(l2)))
	B = l + 16
	n = *(*int32)(unsafe.Add(a, uint32(l)+12))
	d = 0
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(d) < uint32(n) {
		goto r
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	if o != 0 {
		goto s
	}
	q = e
t:
	m.StepsLeft = b - 1
	aq = Fn5017(m, l0, q, 0)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)))
	as = *(*int32)(unsafe.Add(a, uint32(I)+12))
	J = as
	K = q
	L = I
u:
	if e != 0 {
		goto v
	}
w:
	at = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(at)+12)) = K
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	if r == 0 {
		goto x
	}
	N = *(*int32)(unsafe.Add(a, uint32(r)+12))
	s = N + 2
	au = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(s) < uint32(au) {
		P = N
		Q = r
		R = s
		goto y
	}
	t = s
z:
	m.StepsLeft = b - 1
	av = Fn5017(m, l0, t, 0)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)))
	ax = *(*int32)(unsafe.Add(a, uint32(O)+12))
	P = ax
	Q = O
	R = t
y:
	ay = 8250
	*(*uint16)(unsafe.Add(a, uint32(P+Q)+16)) = uint16(ay)
	az = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(az)+12)) = R
	i = *(*int32)(unsafe.Add(a, uint32(l)+12))
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	if u != 0 {
		goto A
	}
	w = i
B:
	m.StepsLeft = b - 1
	aB = Fn5017(m, l0, w, 0)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)))
	aD = *(*int32)(unsafe.Add(a, uint32(T)+12))
	U = aD
	V = T
	W = w
C:
	if i != 0 {
		goto D
	}
E:
	aE = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(aE)+12)) = W
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	if x == 0 {
		goto F
	}
	X = *(*int32)(unsafe.Add(a, uint32(x)+12))
	y = X + 2
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(y) < uint32(aF) {
		Z = X
		aa = x
		ab = y
		goto G
	}
	z = y
H:
	m.StepsLeft = b - 1
	aG = Fn5017(m, l0, z, 0)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)))
	aI = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	Z = aI
	aa = Y
	ab = z
G:
	aJ = 2573
	*(*uint16)(unsafe.Add(a, uint32(Z+aa)+16)) = uint16(aJ)
	aK = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(aK)+12)) = ab
	goto b
p:
	g = g + 1
	goto n
a:
	m.StepsLeft = b
	return
c:
	d = d + f
	goto q
r:
	C = 1
	h = d + B
	D = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	switch D - 10 {
	case 0:
		goto I
	case 1, 2:
		f = C
		goto c
	case 3:
		goto J
	default:
	}
	if D != 0 {
		f = C
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = l1
	m.StepsLeft = b - 1
	Fn4479(m, 8536418, c - -64)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l1
	m.StepsLeft = b - 1
	Fn4479(m, 8536558, c+16)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto b
K:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l1
	m.StepsLeft = b - 1
	Fn4479(m, 8536349, c+32)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto b
I:
	if 2 <= uint32(n-d) {
		goto L
	}
M:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = l1
	m.StepsLeft = b - 1
	Fn4479(m, 8536489, c+48)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto b
J:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	if ak != 10 {
		goto K
	}
	if uint32(n-d) < 3 {
		goto f
	}
	E = 3
	F = int32(*(*uint8)(unsafe.Add(a, uint32(h)+2)))
	if F == 32 {
		f = E
		goto c
	}
	if F != 9 {
		goto f
	}
	f = E
	goto c
L:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	if base.B2i32(G == 9)|base.B2i32(G == 32) != 0 {
		f = 2
		goto c
	}
	goto M
s:
	H = *(*int32)(unsafe.Add(a, uint32(o)+12))
	p = H + e
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(p) < uint32(ap) {
		J = H
		K = p
		L = o
		goto u
	}
	q = p
	goto t
v:
	base.MemoryCopy(m, J+L+16, l1+16, e)
	goto w
x:
	t = 2
	goto z
A:
	S = *(*int32)(unsafe.Add(a, uint32(u)+12))
	v = S + i
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(v) < uint32(aA) {
		U = S
		V = u
		W = v
		goto C
	}
	w = v
	goto B
D:
	base.MemoryCopy(m, U+V+16, B, i)
	goto E
F:
	z = 2
	goto H
i:
	ad = *(*int32)(unsafe.Add(a, uint32(l2)))
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+16)))
	ae = ad + 8
	A = aL
	goto j
e:
	j = af
	goto d
l:
	af = 8638543
	goto e
k:
	j = 8651226
	goto d
m:
	aM = *(*int32)(unsafe.Add(a, uint32(ae)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+16))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	j = aO + 16
	goto d
}
func Fn2802(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, c, h, v, w, d, i, l, x, y, f, n, j, z, o, A int32
	var e, p, q, r, B, s, k, C, D, E, F, t, g, G, H int32
	u = m.G0
	c = u - 32
	m.G0 = c
	h = *(*int32)(unsafe.Add(a, uint32(l2)))
	v = *(*int32)(unsafe.Add(a, uint32(h)+20))
	w = *(*int32)(unsafe.Add(a, uint32(h)+16))
	d = w
	i = v
	l = 0
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if i == 0 {
		goto a
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if x&4 != 0 {
		goto f
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)+20))
	f = y
	n = d + 24
g:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if j != 0 {
		goto h
	}
i:
	d = n
	i = i - 1
	l = f
	goto e
j:
	m.G0 = c + 32
	m.StepsLeft = b
	return
a:
	goto j
f:
	f = l
	n = d + 16
	goto g
h:
	if f != 0 {
		goto k
	}
	if j == 10 {
		goto l
	}
	e = d
	p = j
m:
	if p != 6 {
		goto n
	}
	m.StepsLeft = b - 1
	Fn2801(m, l0, l1, e)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto c
	}
	goto i
k:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l1
	m.StepsLeft = b - 1
	Fn4477(m, 8709278, c+16)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z == 0 {
		goto a
	}
c:
	m.StepsLeft = b
	return
l:
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(o)+16)))
	e = o + 8
	p = A
	goto m
n:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if q == 10 {
		goto o
	}
	s = e
	k = q
p:
	switch k {
	case 0:
		t = 8596925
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
	F = Fn668(m, k)
	a = m.M
	b = m.StepsLeft
	g = F
b:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	m.StepsLeft = b - 1
	Fn4477(m, 8707595, c)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto c
	}
	goto a
o:
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(r)+16)))
	s = r + 8
	k = B
	goto p
d:
	g = t
	goto b
r:
	t = 8638543
	goto d
q:
	g = 8651226
	goto b
s:
	C = *(*int32)(unsafe.Add(a, uint32(s)))
	D = *(*int32)(unsafe.Add(a, uint32(C)+16))
	E = *(*int32)(unsafe.Add(a, uint32(D)+4))
	g = E + 16
	goto b
}
func Fn13779(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bW, M3, ql, i, c, qm, Q, gp, l, o, p, K, L, c5, qn, cq int32
	var M4, M5, eu, M6, bz, M7, M8, qo, M9, Na, qp, Nb, Nc, Nd, qq, qr int32
	var qs, qt, qu, Ne, Nf, cr, qv, Ng, Nh, Ni, jM, qw, t, jN, cs, W int32
	var jO, gq, Nj, jP, jQ, qx, qy, Nk, jR, jS, qz, jT, qA, qB, Nl, jU int32
	var Nm, Nn, No, qC, Np, qD, ev, c6, qE, Nq, Nr, Ns, qF, qG, qH, qI int32
	var qJ, ew, Nt, Nu, Nv, jV, Nw, Nx, Ny, Nz, qK, NA, qL, jW, gr, NB int32
	var NC, ND, qM, NE, qN, qO, qP, qQ, ex, NF, NG, NH, jX, NI, NJ, qR int32
	var NK, NL, qS, jY, an, qT, NM, qU, NN, qV, NO, qW, NP, qX, qY, NQ int32
	var NR, NS, NT, NU, NV, NW, qZ, q0, q1, q2, q3, NX, q4, NY, c7, c8 int32
	var bX, ey, q5, NZ, q6, c9, q7, N0, N1, ez, N2, N3, N4, q8, q9, ra int32
	var u, rb, y, z, aL, N5, rc, N6, J, N7, rd, jZ, N8, re, rf, rg int32
	var rh, gs, N9, eA, Oa, Ob, ri, Oc, rj, Od, gt, Oe, Of, Og, rk, rl int32
	var j0, Oh, gu, Oi, Oj, Ok, rm, rn, gv, Ol, Om, j1, On, eB, gw, ro int32
	var rp, Oo, Op, Oq, Or, j2, j3, da, Os, Ot, Ou, Ov, Ow, rq, rr, rs int32
	var Ox, rt, Oy, ru, j4, db, Oz, OA, rv, j5, OB, OC, eC, dc, OD, OE int32
	var rw, OF, rx, ry, gx, OG, OH, j6, OI, eD, rz, gy, OJ, OK, OL, rA int32
	var OM, dd, rB, ON, OO, rC, rD, gz, OP, OQ, j7, OR, eE, rE, gA, OS int32
	var OT, eF, rF, OU, OV, rG, OW, OX, OY, gB, gC, OZ, O0, D, R, O1 int32
	var O2, eG, rH, rI, j8, O3, O4, O5, j9, O6, O7, gD, O8, rJ, ka, O9 int32
	var Pa, Pb, ab, eH, Pc, Pd, rK, rL, rM, gE, de, Pe, rN, rO, rP, rQ int32
	var rR, eI, ct, rS, rT, kb, rU, gF, Pf, rV, gG, rW, gH, kc, Pg, eJ int32
	var kd, ke, kf, kg, kh, rX, rY, ki, kj, Ph, Pi, rZ, r0, Pj, ae, Pk int32
	var Pl, Pm, eK, Pn, aM, Po, Pp, Pq, Pr, Ps, Pt, gI, Pu, Pv, r1, r2 int32
	var r3, cu, r4, bA, bB, bY, cv, cw, cx, Pw, kk, kl, km, gJ, r5, N int32
	var Px, r6, Py, Pz, gK, PA, PB, PC, PD, PE, PF, PG, r7, PH, PI, kn int32
	var gL, PJ, ko, kp, kq, kr, gM, ks, kt, ku, kv, kw, kx, ky, kz, eL int32
	var w, x, d, aj, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az int32
	var gN, PK, G, PL, PM, kA, PN, PO, gO, r8, r9, PP, PQ, cy, PR, PS int32
	var PT, PU, PV, PW, PX, PY, PZ, P0, P1, P2, P3, P4, P5, P6, sa, P7 int32
	var kB, gP, P8, sb, P9, Qa, sc, Qb, Qc, Qd, Qe, kC, sd, Qf, Qg, Qh int32
	var kD, se, df, Qi, kE, sf, sg, dg, sh, kF, si, sj, sk, Qj, Qk, Ql int32
	var Qm, eM, sl, Qn, Qo, sm, Qp, Qq, sn, so, dh, sp, Qr, Qs, Qt, Qu int32
	var sq, bZ, sr, ss, kG, Qv, Qw, eN, st, Qx, su, sv, Qy, sw, sx, Qz int32
	var sy, QA, sz, QB, QC, sA, QD, QE, e, bC, QF, ac, bc, QG, sB, QH int32
	var I, sC, QI, di, kH, sD, dj, gQ, sE, sF, eO, sG, kI, gR, kJ, QJ int32
	var QK, QL, sH, QM, eP, sI, QN, QO, kK, kL, sJ, sK, sL, sM, kM, sN int32
	var sO, sP, eQ, sQ, kN, gS, QP, QQ, QR, sR, QS, eR, QT, QU, kO, kP int32
	var sS, sT, sU, sV, sW, kQ, sX, eS, sY, kR, gT, QV, QW, kS, QX, sZ int32
	var QY, eT, QZ, kT, Q0, kU, kV, s0, s1, s2, s3, kW, s4, Q1, Q2, B int32
	var Q3, bd, s, s5, Q4, dk, kX, gU, kY, s6, s7, gV, eU, kZ, s8, s9 int32
	var Q5, ta, tb, Q6, tc, Q7, eV, td, Q8, k0, te, tf, tg, th, k1, ti int32
	var tj, tk, tl, tm, gW, eW, k2, tn, Q9, Ra, Rb, to, Rc, eX, Rd, Re int32
	var k3, tp, tq, tr, ts, k4, tt, tu, tv, tw, gX, k5, dl, tx, Rf, ty int32
	var tz, Rg, tA, tB, Rh, tC, tD, tE, Ri, k6, tF, tG, tH, tI, tJ, tK int32
	var tL, Rj, tM, Rk, Rl, Rm, Rn, k7, Ro, Rp, dm, b0, tN, Rq, Rr, Rs int32
	var tO, tP, Rt, k8, Ru, Rv, tQ, tR, gY, tS, tT, Rw, af, be, tU, Rx int32
	var Ry, Rz, RA, RB, RC, k9, tV, RD, tW, RE, tX, RF, tY, RG, la, RH int32
	var RI, tZ, RJ, RK, RL, t0, lb, t1, t2, t3, RM, RN, t4, t5, t6, t7 int32
	var RO, t8, bf, lc, t9, eY, ua, ub, uc, ud, ue, ld, eZ, uf, ug, RP int32
	var uh, ui, RQ, gZ, RR, uj, le, RS, uk, ul, lf, um, un, RT, uo, RU int32
	var up, dn, do, uq, RV, RW, lg, lh, RX, RY, ur, RZ, R0, R1, us, li int32
	var g0, R2, E, ut, uu, lj, uv, uw, g1, e0, lk, ux, uy, R3, uz, uA int32
	var R4, uB, R5, e1, uC, R6, ll, uD, uE, uF, uG, uH, uI, uJ, uK, uL int32
	var g2, e2, lm, uM, R7, R8, R9, uN, Sa, e3, Sb, Sc, ln, uO, uP, uQ int32
	var uR, uS, uT, uU, uV, g3, lo, dp, uW, Sd, uX, uY, Se, uZ, u0, Sf int32
	var u1, u2, u3, Sg, lp, u4, u5, u6, u7, u8, u9, va, Sh, vb, Si, Sj int32
	var Sk, Sl, lq, Sm, Sn, dq, b1, vc, So, Sp, Sq, vd, ve, Sr, lr, Ss int32
	var St, vf, vg, g4, vh, vi, Su, ag, bg, vj, Sv, Sw, Sx, Sy, Sz, SA int32
	var ls, vk, SB, vl, SC, vm, SD, vn, SE, lt, SF, SG, vo, SH, SI, SJ int32
	var vp, lu, vq, vr, vs, SK, SL, vt, vu, vv, vw, SM, vx, vy, vz, SN int32
	var SO, vA, lv, vB, SP, SQ, vC, lw, vD, vE, SR, SS, bh, vF, g5, vG int32
	var vH, vI, vJ, lx, ly, g6, vK, ST, vL, g7, g8, SU, SV, vM, SW, SX int32
	var SY, SZ, vN, vO, vP, vQ, vR, lz, e4, vS, lA, S0, g9, S1, vT, S2 int32
	var S3, S4, S5, vU, ha, hb, hc, hd, he, S6, dr, lB, S7, bD, vV, lC int32
	var ds, S8, vW, vX, vY, lD, lE, S9, vZ, v0, v1, v2, hf, hg, Ta, v3 int32
	var Tb, v4, v5, e5, Tc, Td, Te, Tf, v6, v7, e6, e7, Tg, v8, Th, v9 int32
	var Ti, wa, wb, wc, wd, b2, b3, Tj, we, Tk, wf, Tl, wg, Tm, wh, Tn int32
	var wi, To, wj, wk, e8, hh, Tp, Tq, Tr, hi, Ts, e9, wl, Tt, b4, hj int32
	var cz, fa, hk, bi, Tu, wm, hl, lF, cA, fb, wn, lG, fc, wo, wp, Tv int32
	var Tw, Tx, Ty, wq, Tz, lH, hm, TA, wr, ws, wt, lI, cB, fd, wu, wv int32
	var hn, ww, wx, lJ, wy, TB, wz, wA, wB, ho, wC, lK, bj, cC, lL, wD int32
	var wE, wF, hp, hq, lM, lN, wG, lO, wH, TC, TD, TE, wI, lP, hr, hs int32
	var TF, wJ, lQ, TG, TH, TI, TJ, TK, wK, TL, TM, wL, lR, wM, wN, lS int32
	var TN, TO, wO, wP, wQ, lT, cD, aN, wR, wS, TP, TQ, lU, lV, TR, TS int32
	var wT, TT, TU, wU, wV, TV, TW, wW, TX, TY, wX, wY, lW, wZ, b5, TZ int32
	var w0, T1, T2, T3, w1, lX, w2, lY, T4, T5, T6, lZ, dt, ht, T7, T8 int32
	var hu, l1, w3, O, l2, l3, w4, fe, b6, w5, w6, w7, l4, T9, w8, w9 int32
	var Ua, xa, xb, xc, l5, hv, xd, Ub, xe, xf, du, b7, xg, Uc, l6, l7 int32
	var Ud, xh, Ue, Uf, Ug, Uh, xi, l8, xj, l9, xk, dv, bk, xl, Ui, ma int32
	var xm, xn, xo, xp, Uj, xq, Uk, xr, xs, Ul, xt, xu, xv, mb, ff, Um int32
	var xw, xx, xy, Un, xz, xA, dw, bl, xB, Uo, mc, Up, xC, md, Uq, xD int32
	var me, Ur, xE, Us, Ut, Uu, Uv, xF, Uw, xG, xH, Ux, Uy, Uz, xI, mf int32
	var xJ, UA, mg, UB, b8, k, ah, n, X, dx, dy, aA, dz, dA, S, UC int32
	var xK, UD, xL, mh, hw, mi, cE, mj, xM, UE, UF, xN, xO, UG, xP, mk int32
	var hx, ml, cF, mm, mn, fg, UH, xQ, UI, xR, xS, UJ, xT, xU, UK, xV int32
	var mo, hy, mp, cG, mq, xW, mr, UL, xX, UM, ms, mt, UN, xY, xZ, mu int32
	var x0, fh, x1, UO, UP, x2, x3, x4, UQ, UR, hz, x5, x6, x7, hA, mv int32
	var x8, US, UT, x9, fi, ya, mw, UU, yb, yc, yd, UV, ye, mx, yf, cH int32
	var UW, yg, UX, yh, UY, UZ, yi, U0, yj, yk, U1, yl, ym, hB, U2, U3 int32
	var yn, yo, U4, U5, U6, yp, b9, my, yq, mz, U7, U8, yr, U9, Va, Vb int32
	var Vc, Vd, Ve, ys, Vf, Vg, yt, Vh, yu, bm, yv, yw, yx, yy, yz, yA int32
	var mA, mB, yB, mC, yC, Vi, Vj, yD, mD, Vk, yE, Vl, mE, Vm, mF, yF int32
	var mG, Vn, Vo, yG, Vp, Vq, yH, yI, yJ, Vr, yK, Vs, yL, yM, yN, fj int32
	var hC, Vt, Vu, Vv, yO, yP, yQ, yR, yS, yT, yU, yV, cI, Vw, Vx, hD int32
	var mH, yW, Vy, Vz, yX, VA, VB, yY, yZ, y0, VC, VD, y1, VE, y2, y3 int32
	var y4, ca, mI, dB, mJ, VF, VG, VH, VI, hE, mK, VJ, mL, mM, dC, VK int32
	var y5, VL, VM, y6, VN, y7, VO, VP, y8, VQ, hF, y9, za, zb, zc, aB int32
	var VR, zd, mN, VS, dD, ze, dE, VT, zf, zg, VU, VV, zh, VW, zi, VX int32
	var mO, mP, VY, mQ, zj, dF, zk, VZ, mR, V0, zl, V1, zm, V2, V3, zn int32
	var zo, V4, V5, zp, V6, zq, V7, V8, zr, zs, V9, Wa, zt, Wb, Wc, zu int32
	var T, Wd, zv, mS, We, dG, hG, zw, hH, Wf, Wg, Wh, zx, dH, Wi, zy int32
	var Wj, Wk, Wl, zz, Wm, zA, Wn, Wo, Wp, zB, Wq, zC, dI, Wr, zD, zE int32
	var Ws, Wt, zF, zG, Wu, Wv, zH, zI, Ww, Wx, mT, Wy, zJ, zK, zL, zM int32
	var zN, Wz, zO, zP, zQ, zR, WA, WB, zS, WC, WD, WE, zT, zU, zV, zW int32
	var zX, WF, zY, zZ, z0, z1, WG, WH, z2, WI, WJ, WK, z3, z4, z5, z6 int32
	var z7, WL, z8, z9, Aa, Ab, Ac, bn, mU, fk, dJ, WM, WN, Ad, WO, WP int32
	var Ae, WQ, WR, WS, WT, WU, WV, WW, Af, hI, WX, Ag, Ah, Ai, WY, Aj int32
	var Ak, WZ, W0, W1, Al, Am, An, W2, Ao, Ap, W3, W4, W5, Aq, Ar, As int32
	var W6, At, hJ, Au, Av, cb, fl, W7, W8, hK, Aw, Ax, W9, Xa, Xb, mV int32
	var Xc, mW, Xd, Ay, Az, Xe, Xf, Xg, Xh, Xi, AA, AB, mX, AC, Xj, AD int32
	var mY, AE, mZ, AF, AG, dK, hL, Xk, Xl, Xm, Xn, Xo, Xp, AH, AI, AJ int32
	var AK, Xq, hM, AL, Xr, AM, bE, m0, AN, Xs, AO, Xt, Xu, Xv, Xw, Xx int32
	var Xy, hN, Xz, AP, fm, XA, AQ, AR, XB, XC, fn, AS, XD, AT, dL, XE int32
	var XF, AU, XG, XH, AV, XI, XJ, XK, XL, AW, AX, AY, fo, cJ, AZ, A0 int32
	var XM, XN, XO, XP, A1, XQ, XR, A2, XS, XT, A3, A4, A5, A6, hO, A7 int32
	var XU, XV, A8, A9, XW, Ba, m1, hP, m2, cK, m3, Bb, XX, XY, Bc, Bd int32
	var Be, XZ, Bf, m4, hQ, m5, cL, m6, Bg, X0, X1, Bh, Bi, j, Bj, X2 int32
	var X3, Bk, Bl, fp, h, aC, cM, v, Bm, Bn, ak, aD, X4, cc, Bo, Bp int32
	var X5, hR, X6, X7, fq, Bq, dM, X8, Br, X9, Ya, Yb, Bs, Yc, Bt, Yd int32
	var Ye, Yf, Bu, Yg, m7, bF, Bv, Yh, Yi, Bw, Yj, Yk, Bx, By, Yl, Ym int32
	var Bz, Yn, Yo, BA, Yp, Yq, BB, Yr, Ys, BC, BD, cN, Yt, Yu, Yv, Yw int32
	var Yx, Yy, cd, BE, BF, Yz, hS, YA, YB, fr, BG, cO, YC, BH, YD, YE int32
	var YF, BI, YG, BJ, YH, YI, YJ, BK, YK, m8, bG, BL, YL, YM, BM, YN int32
	var YO, BN, BO, YP, YQ, BP, YR, YS, BQ, YT, YU, BR, YV, YW, BS, BT int32
	var cP, YX, YY, YZ, Y0, Y1, Y2, cQ, BU, BV, Y3, m9, Y4, Y5, na, BW int32
	var fs, Y6, Y7, Y8, Y9, BX, Za, BY, BZ, hT, Zb, Zc, Zd, B0, B1, Ze int32
	var B2, B3, cR, B4, Zf, Zg, B5, Zh, Zi, B6, B7, Zj, Zk, B8, Zl, Zm int32
	var B9, Ca, Cb, hU, Cc, Zn, Zo, Cd, hV, Ce, ft, Cf, hW, cS, dN, Zp int32
	var Cg, nb, nc, Zq, Ch, hX, Zr, hY, Zs, Zt, Ci, Zu, Cj, dO, Ck, hZ int32
	var Cl, Zv, h0, Zw, Zx, Cm, h1, Zy, Cn, Zz, ZA, ZB, Co, ZC, Cp, Cq int32
	var h2, ZD, ZE, ZF, Cr, Cs, ZG, Ct, Cu, cT, Cv, ZH, ZI, Cw, ZJ, ZK int32
	var Cx, ZL, ZM, Cy, ZN, ZO, Cz, CA, CB, CC, h3, CD, ZP, ZQ, CE, CF int32
	var h4, CG, nd, CH, ne, ZR, CI, ZS, ZT, CJ, A, nf, CK, ZU, bH, CL int32
	var ng, dP, ZV, CM, CN, CO, nh, ni, ZW, CP, CQ, CR, CS, h5, h6, ZX int32
	var CT, ZY, CU, CV, fu, ZZ, Z0, Z1, Z2, CW, CX, fv, fw, Z3, CY, Z4 int32
	var CZ, Z5, C0, C1, C2, C3, ce, cf, Z6, C4, Z7, C5, Z8, C6, Z9, C7 int32
	var aaa, C8, aab, C9, Da, fx, h7, aac, aad, aae, h8, aaf, nj, h9, aag, Db int32
	var ad, aah, dQ, cU, Dc, Dd, ia, De, aai, aaj, Df, Dg, Dh, Di, Dj, Dk int32
	var Dl, Dm, Dn, cV, Do, aak, aal, Dp, aam, aan, Dq, aao, aap, Dr, aaq, aar int32
	var Ds, ib, nk, fy, Dt, ic, nl, Du, aas, aat, aau, Dv, aav, Dw, Dx, fz int32
	var Dy, id, aaw, nm, aax, aay, Dz, ie, aaz, ig, aaA, aaB, aaC, nn, aaD, DA int32
	var aaE, bI, ih, aaF, DB, aaG, no, ii, np, DC, DD, aaH, aaI, DE, aaJ, DF int32
	var aaK, DG, aaL, aaM, dR, aaN, DH, aaO, nq, nr, ns, aaP, DI, aaQ, DJ, aaR int32
	var DK, aaS, aaT, nt, aaU, aaV, dS, aE, dT, ij, DL, nu, fA, nv, DM, aaW int32
	var nw, aaX, DN, aaY, DO, aaZ, DP, aa0, aa1, ik, DQ, fB, nx, DR, aa2, ny int32
	var aa3, DS, aa4, aa5, DT, aa6, aa7, il, DU, DV, cW, DW, aa8, aa9, DX, aba int32
	var abb, DY, abc, abd, DZ, abe, abf, D0, D1, D2, D3, im, D4, abg, abh, D5 int32
	var D6, abi, abj, abk, abl, D7, D8, fC, abm, abn, in, D9, io, nz, nA, Ea int32
	var Eb, abo, abp, Ec, Ed, abq, abr, abs, dU, abt, abu, ip, nB, Ee, P, nC int32
	var nD, Ef, fD, cg, Eg, Eh, Ei, nE, abv, Ej, Ek, abw, El, Em, En, nF int32
	var iq, Eo, abx, Ep, Eq, dV, ch, Er, aby, nG, nH, abz, Es, abA, abB, abC int32
	var abD, Et, nI, Eu, nJ, Ev, dW, bo, Ew, abE, nK, Ex, Ey, Ez, EA, abF int32
	var EB, abG, EC, ED, abH, EE, EF, EG, nL, fE, abI, EH, EI, EJ, abJ, EK int32
	var EL, dX, bp, EM, abK, nM, abL, EN, nN, abM, EO, nO, abN, EP, abO, abP int32
	var abQ, abR, EQ, abS, ER, ES, abT, abU, abV, ET, nP, EU, abW, ir, abX, dY int32
	var abY, is, EV, cX, EW, abZ, it, ab0, EX, ab1, ab2, EY, ab3, ab4, EZ, ab5 int32
	var ab6, E0, E1, E2, E3, E4, iu, ab7, ab8, E5, E6, ab9, nQ, nR, E7, E8 int32
	var cY, E9, aca, iv, acb, Fa, acc, acd, Fb, Fc, ace, acf, Fd, acg, ach, Fe int32
	var Ff, Fg, Fh, iw, aci, acj, Fi, nS, Fj, Fk, Fl, aO, Fm, ack, ci, acl int32
	var Fn, acm, acn, Fo, Fp, aco, acp, Fq, acq, acr, Fr, acs, act, Fs, acu, acv int32
	var Ft, acw, acx, Fu, acy, acz, Fv, Fw, Fx, Fy, fF, acA, Fz, acB, FA, FB int32
	var acC, acD, FC, acE, FD, acF, ix, Y, acG, acH, FE, acI, FF, dZ, FG, FH int32
	var acJ, iy, acK, FI, acL, acM, FJ, acN, acO, FK, acP, acQ, FL, FM, FN, iz int32
	var FO, acR, acS, FP, acT, FQ, d0, FR, FS, acU, iA, acV, FT, FU, acW, acX int32
	var FV, acY, acZ, FW, ac0, ac1, FX, FY, nT, FZ, ac2, F0, ac3, F1, ac4, ac5 int32
	var ac6, F2, ac7, F3, d1, F4, F5, ac8, iB, ac9, F6, ada, adb, F7, adc, add int32
	var F8, ade, adf, F9, Ga, Gb, iC, Gc, adg, adh, Gd, adi, Ge, d2, Gf, Gg int32
	var adj, iD, adk, Gh, Gi, adl, adm, Gj, adn, ado, Gk, adp, adq, Gl, Gm, nU int32
	var Gn, adr, Go, ads, Gp, adt, adu, nV, nW, bJ, adv, adw, Gq, adx, ady, nX int32
	var Gr, iE, Gs, adz, Gt, nY, adA, d3, nZ, n0, iF, n1, Gu, Gv, Gw, n2 int32
	var Gx, Gy, Gz, n3, n4, GA, GB, GC, GD, iG, GE, cj, GF, iH, adB, GG int32
	var adC, GH, GI, iI, adD, adE, GJ, GK, iJ, n5, adF, adG, adH, GL, GM, GN int32
	var GO, fG, n6, GP, adI, adJ, n7, adK, GQ, adL, GR, GS, GT, adM, n8, GU int32
	var iK, GV, d4, U, iL, GW, GX, fH, iM, n9, GY, oa, adN, adO, adP, GZ int32
	var adQ, fI, G1, adR, adS, ob, G2, G3, G4, G5, G6, oc, G7, G8, G9, fJ int32
	var iN, od, Ha, adT, adU, adV, Hb, adW, fK, adX, adY, oe, Hc, Hd, He, Hf int32
	var Hg, Hh, of, Hi, iO, og, Hj, d5, adZ, ad0, Hk, Hl, ad1, Hm, ad2, oh int32
	var Hn, Ho, Hp, Hq, Hr, Hs, Ht, ad3, ad4, Hu, Hv, Hw, ad5, ad6, Hx, Hy int32
	var Hz, HA, ad7, ad8, ad9, HB, aea, aeb, aec, HC, HD, oi, fL, ck, cZ, aed int32
	var aee, oj, aef, ok, ol, om, HE, HF, aeg, HG, on, oo, op, aeh, iP, oq int32
	var HH, iQ, or, HI, os, ot, iR, ou, HJ, aei, iS, ov, ow, ox, oy, oz int32
	var oA, aej, iT, aek, iU, ael, iV, oB, HK, iW, oC, iX, oD, oE, oF, oG int32
	var oH, iY, aem, iZ, aen, i0, oI, HL, HM, aeo, oJ, aep, HN, HO, aeq, cl int32
	var oK, Z, aer, HP, aP, HQ, HR, aes, aet, HS, HT, aeu, HU, aev, HV, aew int32
	var HW, aex, HX, aey, HY, aez, HZ, H0, H1, H2, fM, H3, aeA, aeB, H4, H5 int32
	var aQ, H6, H7, aeC, aeD, H8, aeE, H9, aeF, Ia, aeG, Ib, aeH, Ic, aeI, Id int32
	var aeJ, Ie, If, Ig, Ih, fN, Ii, aeK, aeL, Ij, Ik, c0, aeM, Il, aeN, Im int32
	var aeO, In, aeP, Io, Ip, fO, aeQ, aeR, Iq, c1, aeS, Ir, aeT, Is, aeU, It int32
	var aeV, Iu, Iv, fP, aeW, aeX, aeY, oL, aeZ, Iw, Ix, Iy, oM, i1, ae0, ae1 int32
	var Iz, ae2, d6, H, bq, V, d7, r, i2, ae3, ae4, IA, IB, IC, ID, IE int32
	var IF, oN, IG, oO, cm, i3, ae5, IH, II, ae6, oP, IJ, ae7, ae8, IK, IL int32
	var IM, IN, IO, IP, i4, oQ, IQ, oR, ae9, IR, IS, oS, IT, oT, oU, IU int32
	var IV, IW, oV, oW, IX, i5, afa, cn, IY, afb, IZ, I0, afc, oX, afd, I1 int32
	var I2, I3, I4, oY, I5, oZ, I6, I7, I8, bK, d8, I9, o0, Ja, Jb, afe int32
	var aff, Jc, afg, i6, afh, Jd, Je, fQ, o1, Jf, Jg, afi, Jh, afj, i7, Ji int32
	var Jj, Jk, o2, Jl, Jm, bL, d9, Jn, Jo, Jp, afk, o3, afl, Jq, afm, afn int32
	var o4, Jr, Js, fR, o5, Jt, afo, Ju, afp, afq, Jv, Jw, Jx, fS, fT, Jy int32
	var o6, Jz, afr, JA, afs, o7, aft, JB, JC, JD, JE, JF, o8, ea, fU, JG int32
	var JH, JI, afu, o9, afv, afw, JJ, JK, JL, bM, co, JM, JN, pa, JO, JP int32
	var afx, JQ, afy, afz, JR, afA, afB, pb, afC, JS, pc, JT, JU, br, cp, JV int32
	var JW, afD, pd, JX, afE, JY, afF, JZ, afG, pe, afH, afI, J0, pf, pg, J1 int32
	var J2, i8, ph, J3, afJ, i9, J4, aR, aS, aT, afK, fV, J5, pi, ai, afL int32
	var afM, afN, J6, bN, J7, J8, afO, J9, Ka, afP, Kb, afQ, Kc, afR, Kd, afS int32
	var Ke, afT, Kf, afU, ja, afV, Kg, fW, Kh, afW, Ki, afX, Kj, afY, Kk, afZ int32
	var af0, c2, Kl, Km, af1, Kn, af2, Ko, af3, af4, Kp, af5, Kq, af6, Kr, bO int32
	var Ks, Kt, af7, Ku, af8, Kv, af9, Kw, Kx, aga, Ky, agb, Kz, agc, KA, agd int32
	var jb, age, KB, KC, fX, KD, KE, KF, agf, agg, KG, agh, KH, pj, KI, KJ int32
	var agi, KK, jc, agj, KL, KM, KN, agk, KO, agl, KP, agm, agn, ago, jd, KQ int32
	var aU, KR, KS, agp, agq, KT, agr, KU, ags, KV, KW, agt, KX, agu, KY, agv int32
	var KZ, agw, K0, K1, K2, K3, fY, K4, K5, agx, agy, K6, agz, K7, K8, agA int32
	var agB, K9, pk, agC, La, agD, Lb, Lc, pl, Ld, pm, Le, agE, agF, agG, je int32
	var eb, bs, bt, agH, bP, agI, ec, aV, bQ, al, pn, Lf, Lg, Lh, po, Li int32
	var Lj, Lk, fZ, bR, f0, pp, Ll, pq, pr, f1, ps, pt, Lm, agJ, pu, Ln int32
	var jf, ed, agK, Lo, Lp, agL, agM, pv, agN, ee, agO, agP, jg, pw, Lq, jh int32
	var ef, agQ, agR, agS, Lr, Ls, Lt, agT, Lu, Lv, agU, px, Lw, Lx, ji, Ly int32
	var Lz, f2, bS, f3, jj, LA, py, pz, f4, pA, pB, LB, agV, pC, LC, jk int32
	var eg, agW, LD, LE, agX, agY, pD, agZ, eh, ag0, ag1, jl, pE, LF, jm, ei int32
	var ag2, ag3, ag4, LG, LH, LI, ag5, LJ, LK, ag6, LL, LM, LN, pF, LO, LP int32
	var f5, bT, f6, ej, pG, pH, f7, pI, pJ, LQ, ag7, pK, LR, jn, ek, ag8 int32
	var LS, LT, ag9, aha, pL, ahb, el, ahc, ahd, jo, pM, LU, jp, em, ahe, ahf int32
	var ahg, LV, LW, LX, ahh, LY, LZ, ahi, aF, L0, en, pN, pO, L3, L4, Ma int32
	var pP, pQ, Mb, Mc, eo, Md, f8, Me, pR, Mf, Mg, Mh, pS, Mi, Mj, Mk int32
	var Ml, ahj, ahk, Mm, pT, Mn, ahl, ahm, ep, eq, bU, jq, jr, js, jt, ju int32
	var jv, jw, jx, jy, jz, jA, jB, jC, jD, ahn, Mo, aho, ahp, ahq, aW, aX int32
	var aY, bu, aZ, bv, a0, a1, a2, a3, a4, a5, bw, a6, a7, a8, a9, ahr int32
	var ahs, aht, Mp, pU, pV, Mq, pW, pX, pY, pZ, p0, p1, p2, p3, p4, Mr int32
	var Ms, Mt, ba, q, aa, bV, er, f9, ga, gb, p5, jE, F, ahu, Mu, Mv int32
	var Mw, Mx, gc, ahv, ahw, ahx, My, ahy, Mz, ahz, MA, MB, ahA, ahB, MC, ahC int32
	var ahD, ahE, ahF, ahG, ahH, ahI, p6, ahJ, p7, ahK, ahL, ahM, ahN, ahO, ahP, MD int32
	var ME, MF, p8, es, gd, et, MG, MH, p9, qa, MI, ahQ, ahR, ahS, qb, ahT int32
	var ahU, ahV, ahW, ahX, ahY, ahZ, bx, am, aG, aH, aI, aJ, aK, bb, by, qc int32
	var ah0, MJ, ah1, MK, ah2, ah3, ah4, ah5, ge, ah6, ML, MM, qd, qe, qf, ah7 int32
	var ah8, MN, ah9, aia, qg, MO, aib, aic, aid, jF, aie, MP, MQ, qh, jG, aif int32
	var aig, aih, aii, jH, aij, aik, MR, ail, aim, ain, jI, aio, MS, gf, aip, aiq int32
	var air, ais, MT, gg, jJ, C, jK, gh, jL, gi, gj, gk, gl, gm, gn, ait int32
	var aiu, aiv, aiw, aix, aiy, aiz, aiA, c3, c4, g, f, aiB, MU, MV, qi, MW int32
	var qj, MX, aiC, qk, aiD, aiE, aiF, aiG, aiH, aiI, aiJ, aiK, MY, MZ int32
	var M0, M1 float64
	var aiL, M2, aiM int64
	_, _, _ = Nw, NI, ahD
	bW = 0
	M3 = m.G0
	ql = M3 - 288
	m.G0 = ql
	i = l0
	c = ql
	qm = -1
	Q = bW
	gp = bW
	l = bW
	o = bW
	p = bW
	K = bW
	L = bW
	c5 = bW
bH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	switch qm - 1 {
	case 0:
		cu = Q
		r4 = gp
		bA = l
		bB = o
		bY = p
		cv = K
		cw = L
		cx = c5
		goto as
	case 1:
		u = Q
		rb = gp
		y = K
		z = L
		aL = c5
		goto at
	case 2:
		qt = gp
		goto au
	default:
	}
	qn = 0
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = qn
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = qn
	*(*int64)(unsafe.Add(a, uint32(c)+248)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+260)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+264)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+268)) = p
	cq = c5 & 1
	*(*uint8)(unsafe.Add(a, uint32(c)+275)) = uint8(cq)
	*(*int32)(unsafe.Add(a, uint32(c)+276)) = Q
	*(*int32)(unsafe.Add(a, uint32(c)+280)) = K
	*(*int32)(unsafe.Add(a, uint32(c)+284)) = L
	m.StepsLeft = b - 1
	M4 = Fn13635(m, c+248, 8, i)
	a = m.M
	b = m.StepsLeft
	M5 = m.ExcPending
	if M5 != 0 {
		g = i
		f = c
		goto a
	}
	eu = 0
	if M4 < 8 {
		c3 = c
		c4 = eu
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(c)+264)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+260)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+268)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+276)) = Q
	*(*int32)(unsafe.Add(a, uint32(c)+280)) = K
	*(*int32)(unsafe.Add(a, uint32(c)+284)) = L
	*(*uint8)(unsafe.Add(a, uint32(c)+275)) = uint8(cq)
	m.StepsLeft = b - 1
	M6 = Fn17657(m, c+248, 11229952, 8)
	a = m.M
	b = m.StepsLeft
	if M6 != 0 {
		c3 = c
		c4 = eu
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(c)+264)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+260)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+268)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+276)) = Q
	*(*int32)(unsafe.Add(a, uint32(c)+280)) = K
	*(*int32)(unsafe.Add(a, uint32(c)+284)) = L
	*(*uint8)(unsafe.Add(a, uint32(c)+275)) = uint8(cq)
	m.StepsLeft = b - 1
	bz = Fn13747(m, c+84)
	a = m.M
	b = m.StepsLeft
	M7 = m.ExcPending
	if M7 != 0 {
		g = i
		f = c
		goto a
	}
	if bz != 0 {
		goto bI
	}
bJ:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = bz
	if bz == 0 {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(c)+264)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+260)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+268)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+276)) = Q
	*(*int32)(unsafe.Add(a, uint32(c)+280)) = K
	*(*int32)(unsafe.Add(a, uint32(c)+284)) = L
	*(*uint8)(unsafe.Add(a, uint32(c)+275)) = uint8(cq)
	m.StepsLeft = b - 1
	qp = Fn13748(m, bz)
	a = m.M
	b = m.StepsLeft
	Nb = m.ExcPending
	if Nb != 0 {
		g = i
		f = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = qp
	if qp == 0 {
		goto bL
	}
	qq = c + 84
	qr = c + 8
	qs = 0
	if 0|base.B2i32(qr == qs) == qs {
		goto bM
	}
	base.Wasm_trap_unreachable()
	for {
	}
bN:
	m.G0 = c3 + 288
	m.StepsLeft = b
	return c4
a:
	aiB = int32(m.ExcTag)
	aiM = int64(m.ExcVals[0])
	m.ExcPending = 0
	if aiB == 0 {
		goto bO
	}
	m.ExcPending = 1
bP:
	m.StepsLeft = b
	return 0
w:
	goto bN
T:
	ait = *(*int32)(unsafe.Add(a, uint32(C)+12))
	if ait != 0 {
		goto bQ
	}
bR:
	if jJ != 0 {
		goto bS
	}
bT:
	if jK == 0 {
		c3 = C
		c4 = jL
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(C)+264)) = gj
	*(*int32)(unsafe.Add(a, uint32(C)+260)) = gi
	*(*int32)(unsafe.Add(a, uint32(C)+268)) = gk
	*(*int32)(unsafe.Add(a, uint32(C)+276)) = gh
	*(*int32)(unsafe.Add(a, uint32(C)+280)) = gl
	*(*int32)(unsafe.Add(a, uint32(C)+284)) = gm
	aiz = gn & 1
	*(*uint8)(unsafe.Add(a, uint32(C)+275)) = uint8(aiz)
	m.StepsLeft = b - 1
	Fn4936(m, jK)
	a = m.M
	b = m.StepsLeft
	aiA = m.ExcPending
	if aiA != 0 {
		g = gg
		f = C
		goto a
	}
	c3 = C
	c4 = jL
	goto w
av:
	ah2 = *(*int32)(unsafe.Add(a, uint32(q)+16))
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[0]))) = ah2
	ah3 = *(*int32)(unsafe.Add(a, uint32(q)+48))
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[1]))) = base.B2i32(ah3 == 1)
	*(*int32)(unsafe.Add(a, uint32(q)+260)) = bV
	*(*int32)(unsafe.Add(a, uint32(q)+264)) = er
	*(*int32)(unsafe.Add(a, uint32(q)+268)) = f9
	*(*int32)(unsafe.Add(a, uint32(q)+276)) = aa
	*(*int32)(unsafe.Add(a, uint32(q)+280)) = ga
	*(*int32)(unsafe.Add(a, uint32(q)+284)) = gb
	*(*uint8)(unsafe.Add(a, uint32(q)+275)) = uint8(jE)
	m.StepsLeft = b - 1
	Fn13741(m, q+80, q+76)
	a = m.M
	b = m.StepsLeft
	ah4 = m.ExcPending
	if ah4 != 0 {
		g = ba
		f = q
		goto a
	}
	ah5 = *(*int32)(unsafe.Add(a, uint32(q)+52))
	switch ah5 - 2 {
	case 0:
		goto bU
	default:
	case 2, 4:
		goto bV
	}
	ain = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[2])))
	if ain != 0 {
		goto G
	}
	jI = 0
bW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aio = *(*int32)(unsafe.Add(a, uint32(q)+68))
	if uint32(aio) <= uint32(jI) {
		goto G
	}
	MS = jI << 2
	gf = 0
bX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aip = *(*int32)(unsafe.Add(a, uint32(q)+72))
	if uint32(gf) < uint32(aip) {
		goto bY
	}
	jI = jI + 1
	goto bW
p:
	*(*int32)(unsafe.Add(a, uint32(c)+264)) = aH
	*(*int32)(unsafe.Add(a, uint32(c)+260)) = aG
	*(*int32)(unsafe.Add(a, uint32(c)+268)) = aI
	*(*int32)(unsafe.Add(a, uint32(c)+276)) = am
	*(*int32)(unsafe.Add(a, uint32(c)+280)) = aJ
	*(*int32)(unsafe.Add(a, uint32(c)+284)) = aK
	qc = bb & 1
	*(*uint8)(unsafe.Add(a, uint32(c)+275)) = uint8(qc)
	m.StepsLeft = b - 1
	Fn13741(m, c+80, c+76)
	a = m.M
	b = m.StepsLeft
	ah0 = m.ExcPending
	if ah0 != 0 {
		g = i
		f = c
		goto a
	}
	MJ = 0
	if qc != 0 {
		gg = i
		jJ = by
		C = c
		jK = bx
		gh = am
		jL = MJ
		gi = aG
		gj = aH
		gk = aI
		gl = aJ
		gm = aK
		gn = bb
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(c)+264)) = aH
	*(*int32)(unsafe.Add(a, uint32(c)+260)) = aG
	*(*int32)(unsafe.Add(a, uint32(c)+268)) = aI
	*(*int32)(unsafe.Add(a, uint32(c)+276)) = am
	*(*int32)(unsafe.Add(a, uint32(c)+280)) = aJ
	*(*int32)(unsafe.Add(a, uint32(c)+284)) = aK
	*(*uint8)(unsafe.Add(a, uint32(c)+275)) = uint8(qc)
	m.StepsLeft = b - 1
	Fn13573(m, am)
	a = m.M
	b = m.StepsLeft
	ah1 = m.ExcPending
	if ah1 != 0 {
		g = i
		f = c
		goto a
	}
	gg = i
	jJ = by
	C = c
	jK = bx
	gh = am
	jL = MJ
	gi = aG
	gj = aH
	gk = aI
	gl = aJ
	gm = aK
	gn = bb
	goto T
bZ:
	*(*int32)(unsafe.Add(a, uint32(c)+264)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+260)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+268)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+276)) = u
	*(*int32)(unsafe.Add(a, uint32(c)+280)) = y
	*(*int32)(unsafe.Add(a, uint32(c)+284)) = z
	*(*uint8)(unsafe.Add(a, uint32(c)+275)) = uint8(J)
	*(*int32)(unsafe.Add(a, uint32(c))) = rk
	m.StepsLeft = b - 1
	Fn13568(m, 8967997, c)
	a = m.M
	b = m.StepsLeft
	ahZ = m.ExcPending
	if ahZ != 0 {
		g = i
		f = c
		goto a
	}
	bx = 0
	am = u
	aG = l
	aH = o
	aI = p
	aJ = y
	aK = z
	bb = aL
	by = 0
	goto p
as:
	if r4 == 0 {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(c)+264)) = bB
	*(*int32)(unsafe.Add(a, uint32(c)+260)) = bA
	*(*int32)(unsafe.Add(a, uint32(c)+268)) = bY
	*(*int32)(unsafe.Add(a, uint32(c)+276)) = cu
	*(*int32)(unsafe.Add(a, uint32(c)+280)) = cv
	*(*int32)(unsafe.Add(a, uint32(c)+284)) = cw
	ahX = cx & 1
	*(*uint8)(unsafe.Add(a, uint32(c)+275)) = uint8(ahX)
	m.StepsLeft = b - 1
	Fn13568(m, 8977995, 0)
	a = m.M
	b = m.StepsLeft
	ahY = m.ExcPending
	if ahY != 0 {
		g = i
		f = c
		goto a
	}
	bx = bA
	am = cu
	aG = bA
	aH = bB
	aI = bY
	aJ = cv
	aK = cw
	bb = cx
	by = bB
	goto p
at:
	if rb != 0 {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(c)+260)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+264)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+268)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+276)) = u
	*(*int32)(unsafe.Add(a, uint32(c)+280)) = y
	*(*int32)(unsafe.Add(a, uint32(c)+284)) = z
	J = aL & 1
	*(*uint8)(unsafe.Add(a, uint32(c)+275)) = uint8(J)
	N7 = *(*int32)(unsafe.Add(a, uint32(c)+80))
	rd = *(*int32)(unsafe.Add(a, uint32(c)+76))
	jZ = 0
	if base.B2i32(N7 == jZ)|base.B2i32(rd == jZ) != 0 {
		re = jZ
		goto b2
	}
	N8 = *(*int32)(unsafe.Add(a, uint32(rd)+8))
	re = N8 & 128
b2:
	if re == 0 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(c)+260)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+264)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+268)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+276)) = u
	*(*int32)(unsafe.Add(a, uint32(c)+280)) = y
	*(*int32)(unsafe.Add(a, uint32(c)+284)) = z
	*(*uint8)(unsafe.Add(a, uint32(c)+275)) = uint8(J)
	rf = c - -64
	rg = c + 60
	rh = c + 44
	gs = 0
	N9 = *(*int32)(unsafe.Add(a, uint32(c)+80))
	eA = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if base.B2i32(N9 == gs)|base.B2i32(eA == gs) != 0 {
		gt = gs
		goto V
	}
	Oa = int32(*(*uint8)(unsafe.Add(a, uint32(eA)+8)))
	if Oa&128 == 0 {
		gt = gs
		goto V
	}
	if rf != 0 {
		goto b3
	}
	ri = 0
b4:
	if rg != 0 {
		goto b5
	}
	rj = ri
b6:
	if rh == 0 {
		gt = rj
		goto V
	}
	Od = int32(*(*uint8)(unsafe.Add(a, uint32(eA)+160)))
	*(*int32)(unsafe.Add(a, uint32(rh))) = Od
	gt = 128
V:
	if gt == 0 {
		goto U
	}
	Oe = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if Oe != 1 {
		goto U
	}
	Of = *(*int32)(unsafe.Add(a, uint32(c)+64))
	M0 = float64(0.0254)
	M1 = float64(0.5)
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[3]))) = base.I32_trunc_sat_f64_u(base.F64_add(base.F64_mul(base.F64_convert_i32_u(Of), M0), M1))
	Og = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[4]))) = base.I32_trunc_sat_f64_u(base.F64_add(base.F64_mul(base.F64_convert_i32_u(Og), M0), M1))
U:
	rk = *(*int32)(unsafe.Add(a, uint32(c)+52))
	switch rk {
	case 0:
		goto b7
	default:
		goto bZ
	case 2, 6:
		goto aw
	case 3:
		goto b8
	case 4:
		goto b9
	}
au:
	if qt != 0 {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(c)+260)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+264)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+268)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+276)) = Q
	*(*int32)(unsafe.Add(a, uint32(c)+280)) = K
	*(*int32)(unsafe.Add(a, uint32(c)+284)) = L
	cr = c5 & 1
	*(*uint8)(unsafe.Add(a, uint32(c)+275)) = uint8(cr)
	qv = *(*int32)(unsafe.Add(a, uint32(c)+80))
	if qv != 0 {
		goto cb
	}
cc:
	*(*int32)(unsafe.Add(a, uint32(c)+260)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+264)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+268)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+276)) = Q
	*(*int32)(unsafe.Add(a, uint32(c)+280)) = K
	*(*int32)(unsafe.Add(a, uint32(c)+284)) = L
	*(*uint8)(unsafe.Add(a, uint32(c)+275)) = uint8(cr)
	Nh = *(*int32)(unsafe.Add(a, uint32(c)+80))
	m.StepsLeft = b - 1
	Fn13695(m, Nh, i, 8816)
	a = m.M
	b = m.StepsLeft
	Ni = m.ExcPending
	if Ni != 0 {
		g = i
		f = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+260)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+264)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+268)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+276)) = Q
	*(*int32)(unsafe.Add(a, uint32(c)+280)) = K
	*(*int32)(unsafe.Add(a, uint32(c)+284)) = L
	*(*uint8)(unsafe.Add(a, uint32(c)+275)) = uint8(cr)
	jM = *(*int32)(unsafe.Add(a, uint32(c)+80))
	if jM != 0 {
		goto cd
	}
ce:
	*(*int32)(unsafe.Add(a, uint32(c)+260)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+264)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+268)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+276)) = Q
	*(*int32)(unsafe.Add(a, uint32(c)+280)) = K
	*(*int32)(unsafe.Add(a, uint32(c)+284)) = L
	*(*uint8)(unsafe.Add(a, uint32(c)+275)) = uint8(cr)
	t = *(*int32)(unsafe.Add(a, uint32(c)+80))
	jN = 0
	cs = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if base.B2i32(t == jN)|base.B2i32(cs == jN) == jN {
		goto cf
	}
cg:
	*(*int32)(unsafe.Add(a, uint32(c)+260)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+264)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+268)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+276)) = Q
	*(*int32)(unsafe.Add(a, uint32(c)+280)) = K
	*(*int32)(unsafe.Add(a, uint32(c)+284)) = L
	*(*uint8)(unsafe.Add(a, uint32(c)+275)) = uint8(cr)
	qS = *(*int32)(unsafe.Add(a, uint32(c)+80))
	jY = 0
	an = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if base.B2i32(qS == jY)|base.B2i32(an == jY) == jY {
		goto ch
	}
ci:
	qZ = *(*int32)(unsafe.Add(a, uint32(c)+68))
	q0 = *(*int32)(unsafe.Add(a, uint32(c)+72))
	q1 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	q2 = 0
	if base.B2i32(6 < uint32(q1))|base.B2i32(int32(1)<<(uint(q1)%32)&84 == q2) == q2 {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(c)+264)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+260)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+268)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+276)) = Q
	*(*int32)(unsafe.Add(a, uint32(c)+280)) = K
	*(*int32)(unsafe.Add(a, uint32(c)+284)) = L
	*(*uint8)(unsafe.Add(a, uint32(c)+275)) = uint8(cr)
	m.StepsLeft = b - 1
	q4 = Fn13571(m, q0, qZ)
	a = m.M
	b = m.StepsLeft
	NY = m.ExcPending
	if NY != 0 {
		g = i
		f = c
		goto a
	}
	c7 = q4
	c8 = L
	bX = q4
ck:
	ey = base.B2i32(bX == 0)
	if bX == 0 {
		goto cl
	}
	q6 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if q6 == 16 {
		goto cm
	}
	if 7 < q6 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(c)+260)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+264)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+268)) = p
	*(*uint8)(unsafe.Add(a, uint32(c)+275)) = uint8(ey)
	*(*int32)(unsafe.Add(a, uint32(c)+276)) = bX
	*(*int32)(unsafe.Add(a, uint32(c)+280)) = c7
	*(*int32)(unsafe.Add(a, uint32(c)+284)) = c8
	ez = *(*int32)(unsafe.Add(a, uint32(c)+80))
	if ez == 0 {
		goto H
	}
	N2 = int32(*(*uint8)(unsafe.Add(a, uint32(ez)+440)))
	if 7 < uint32(N2) {
		goto H
	}
	N3 = 8
	*(*uint8)(unsafe.Add(a, uint32(ez)+441)) = uint8(N3)
	N4 = *(*int32)(unsafe.Add(a, uint32(ez)+224))
	*(*int32)(unsafe.Add(a, uint32(ez)+224)) = N4 | 4
H:
	q8 = c + 84
	q9 = c + 8
	ra = 0
	if 0|base.B2i32(q9 == ra) == ra {
		goto cn
	}
	base.Wasm_trap_unreachable()
	for {
	}
bI:
	*(*int32)(unsafe.Add(a, uint32(bz)+828)) = 8192
	*(*int32)(unsafe.Add(a, uint32(bz)+216)) = 32768
	M8 = *(*int32)(unsafe.Add(a, uint32(bz)+220))
	*(*int32)(unsafe.Add(a, uint32(bz)+220)) = M8 | 3145728
	qo = 0
	m.StepsLeft = b - 1
	Fn13695(m, bz, qo, qo)
	a = m.M
	b = m.StepsLeft
	M9 = m.ExcPending
	if M9 != 0 {
		g = i
		f = c
		goto a
	}
	goto bJ
bK:
	*(*int32)(unsafe.Add(a, uint32(c)+264)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+260)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+268)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+276)) = Q
	*(*int32)(unsafe.Add(a, uint32(c)+280)) = K
	*(*int32)(unsafe.Add(a, uint32(c)+284)) = L
	*(*uint8)(unsafe.Add(a, uint32(c)+275)) = uint8(cq)
	m.StepsLeft = b - 1
	Fn13568(m, 8951972, 0)
	a = m.M
	b = m.StepsLeft
	Na = m.ExcPending
	if Na != 0 {
		g = i
		f = c
		goto a
	}
	c3 = c
	c4 = eu
	goto w
bL:
	*(*int32)(unsafe.Add(a, uint32(c)+264)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+260)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+268)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+276)) = Q
	*(*int32)(unsafe.Add(a, uint32(c)+280)) = K
	*(*int32)(unsafe.Add(a, uint32(c)+284)) = L
	*(*uint8)(unsafe.Add(a, uint32(c)+275)) = uint8(cq)
	m.StepsLeft = b - 1
	Fn13568(m, 8951922, 0)
	a = m.M
	b = m.StepsLeft
	Nc = m.ExcPending
	if Nc != 0 {
		g = i
		f = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+264)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+260)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+268)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+276)) = Q
	*(*int32)(unsafe.Add(a, uint32(c)+280)) = K
	*(*int32)(unsafe.Add(a, uint32(c)+284)) = L
	*(*uint8)(unsafe.Add(a, uint32(c)+275)) = uint8(cq)
	m.StepsLeft = b - 1
	Fn13741(m, c+80, 0)
	a = m.M
	b = m.StepsLeft
	Nd = m.ExcPending
	if Nd != 0 {
		g = i
		f = c
		goto a
	}
	c3 = c
	c4 = eu
	goto w
co:
	qt = eu
	goto au
bM:
	*(*int32)(unsafe.Add(a, uint32(qq)+4)) = 3
	*(*int32)(unsafe.Add(a, uint32(qq))) = qr
	goto co
ca:
	*(*int32)(unsafe.Add(a, uint32(c)+264)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+260)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+268)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+276)) = Q
	*(*int32)(unsafe.Add(a, uint32(c)+280)) = K
	*(*int32)(unsafe.Add(a, uint32(c)+284)) = L
	qu = c5 & 1
	*(*uint8)(unsafe.Add(a, uint32(c)+275)) = uint8(qu)
	m.StepsLeft = b - 1
	Fn13568(m, 8978129, 0)
	a = m.M
	b = m.StepsLeft
	Ne = m.ExcPending
	if Ne != 0 {
		g = i
		f = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+264)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+260)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+268)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+276)) = Q
	*(*int32)(unsafe.Add(a, uint32(c)+280)) = K
	*(*int32)(unsafe.Add(a, uint32(c)+284)) = L
	*(*uint8)(unsafe.Add(a, uint32(c)+275)) = uint8(qu)
	m.StepsLeft = b - 1
	Fn13741(m, c+80, c+76)
	a = m.M
	b = m.StepsLeft
	Nf = m.ExcPending
	if Nf != 0 {
		g = i
		f = c
		goto a
	}
	c3 = c
	c4 = 0
	goto w
cb:
	Ng = 8
	*(*uint8)(unsafe.Add(a, uint32(qv)+445)) = uint8(Ng)
	goto cc
cd:
	qw = 2147483647
	*(*int32)(unsafe.Add(a, uint32(jM)+784)) = qw
	*(*int32)(unsafe.Add(a, uint32(jM)+780)) = qw
	goto ce
cp:
	m.StepsLeft = b - 1
	Fn13651(m, t, 8783845)
	a = m.M
	b = m.StepsLeft
	NL = m.ExcPending
	if NL != 0 {
		g = i
		f = c
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
cq:
	m.StepsLeft = b - 1
	Fn13651(m, t, 8783820)
	a = m.M
	b = m.StepsLeft
	NK = m.ExcPending
	if NK != 0 {
		g = i
		f = c
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
cf:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(t)+445)))
	if 7 < uint32(W) {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(t)+832)) = 17
	jO = cs + 32
	gq = 8 - W
	m.StepsLeft = b - 1
	Fn13693(m, t, jO+W, gq)
	a = m.M
	b = m.StepsLeft
	Nj = m.ExcPending
	if Nj != 0 {
		g = i
		f = c
		goto a
	}
	jP = 8
	*(*uint8)(unsafe.Add(a, uint32(t)+445)) = uint8(jP)
	if uint32(jP) < uint32(gq) {
		jQ = jP
		goto ay
	}
	if gq != 0 {
		jQ = gq
		goto ay
	}
	jR = -1
az:
	if jR != 0 {
		goto cr
	}
	if 2 < uint32(W) {
		goto ax
	}
	Nn = *(*int32)(unsafe.Add(a, uint32(t)+216))
	*(*int32)(unsafe.Add(a, uint32(t)+216)) = Nn | 4096
ax:
	m.StepsLeft = b - 1
	qC = Fn13698(m, t)
	a = m.M
	b = m.StepsLeft
	Np = m.ExcPending
	if Np != 0 {
		g = i
		f = c
		goto a
	}
	qD = *(*int32)(unsafe.Add(a, uint32(t)+388))
	if qD != 1229209940 {
		goto cs
	}
	jW = qC
ct:
	gr = *(*int32)(unsafe.Add(a, uint32(t)+216))
	if gr&1 == 0 {
		goto cq
	}
	if gr&2 == 0 {
		goto cu
	}
cv:
	if gr&8 != 0 {
		goto cw
	}
	qM = gr
cx:
	*(*int32)(unsafe.Add(a, uint32(t)+216)) = qM | 4
	NE = m.G0
	qN = NE - 16
	*(*int32)(unsafe.Add(a, uint32(qN)+11)) = base.I32_rotr(int32(1229209940), int32(24))&16711935 | base.I32_rotr(int32(4456532), int32(8))
	if t == 0 {
		goto aA
	}
	qO = *(*int32)(unsafe.Add(a, uint32(t)+724))
	if qO == 0 {
		goto aA
	}
	qP = *(*int32)(unsafe.Add(a, uint32(t)+728))
	qQ = 5
	ex = qP + qO*qQ - qQ
cy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	NF = *(*int32)(unsafe.Add(a, uint32(qN)+11))
	NG = *(*int32)(unsafe.Add(a, uint32(ex)))
	if NF == NG {
		goto cz
	}
	if uint32(qP) < uint32(ex) {
		ex = ex - 5
		goto cy
	}
aA:
	jX = 0
cA:
	if jX != 0 {
		goto cB
	}
	qR = jW
cC:
	*(*int32)(unsafe.Add(a, uint32(t)+412)) = qR
	goto cg
cD:
	m.StepsLeft = b - 1
	Fn13645(m, t, 8674661)
	a = m.M
	b = m.StepsLeft
	No = m.ExcPending
	if No != 0 {
		g = i
		f = c
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	if 7 < uint32(W) {
		goto cE
	}
	qx = 8
	if uint32(qx) < uint32(W+jQ) {
		goto cF
	}
	qy = jQ
cG:
	m.StepsLeft = b - 1
	Nk = Fn17657(m, jO+W, W+11229952, qy)
	a = m.M
	b = m.StepsLeft
	jR = Nk
	goto az
cE:
	jR = -1
	goto az
cF:
	qy = qx - W
	goto cG
cr:
	if uint32(W) <= 3 {
		goto cH
	}
cI:
	m.StepsLeft = b - 1
	Fn13645(m, t, 8572336)
	a = m.M
	b = m.StepsLeft
	Nm = m.ExcPending
	if Nm != 0 {
		g = i
		f = c
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
cH:
	jS = 4 - W
	qz = 8
	if uint32(qz) < uint32(jS) {
		jT = qz
		goto aB
	}
	if jS != 0 {
		jT = jS
		goto aB
	}
	jU = -1
aC:
	if jU != 0 {
		goto cD
	}
	goto cI
aB:
	if 7 < uint32(W) {
		goto cJ
	}
	qA = 8
	if uint32(qA) < uint32(W+jT) {
		goto cK
	}
	qB = jT
cL:
	m.StepsLeft = b - 1
	Nl = Fn17657(m, jO+W, W+11229952, qB)
	a = m.M
	b = m.StepsLeft
	jU = Nl
	goto aC
cJ:
	jU = -1
	goto aC
cK:
	qB = qA - W
	goto cL
cs:
	ev = qC
	c6 = qD
cM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qE = *(*int32)(unsafe.Add(a, uint32(t)+216))
	if qE&4 != 0 {
		goto cN
	}
cO:
	if c6 != 1229278788 {
		goto cP
	}
	m.StepsLeft = b - 1
	Fn13703(m, t, cs, ev)
	a = m.M
	b = m.StepsLeft
	Nr = m.ExcPending
	if Nr != 0 {
		g = i
		f = c
		goto a
	}
I:
	m.StepsLeft = b - 1
	qK = Fn13698(m, t)
	a = m.M
	b = m.StepsLeft
	NA = m.ExcPending
	if NA != 0 {
		g = i
		f = c
		goto a
	}
	qL = *(*int32)(unsafe.Add(a, uint32(t)+388))
	if qL != 1229209940 {
		ev = qK
		c6 = qL
		goto cM
	}
	jW = qK
	goto ct
cN:
	*(*int32)(unsafe.Add(a, uint32(t)+216)) = qE | 8200
	goto cO
cQ:
	Ns = m.G0
	qF = Ns - 16
	qG = 16711935
	*(*int32)(unsafe.Add(a, uint32(qF)+11)) = base.I32_rotr(c6, int32(24))&qG | base.I32_rotr(c6&qG, int32(8))
	if t == 0 {
		goto aD
	}
	qH = *(*int32)(unsafe.Add(a, uint32(t)+724))
	if qH == 0 {
		goto aD
	}
	qI = *(*int32)(unsafe.Add(a, uint32(t)+728))
	qJ = 5
	ew = qI + qH*qJ - qJ
cR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Nt = *(*int32)(unsafe.Add(a, uint32(qF)+11))
	Nu = *(*int32)(unsafe.Add(a, uint32(ew)))
	if Nt == Nu {
		goto cS
	}
	if uint32(qI) < uint32(ew) {
		ew = ew - 5
		goto cR
	}
aD:
	jV = 0
cT:
	if jV != 0 {
		goto cU
	}
	m.StepsLeft = b - 1
	Fn13703(m, t, cs, ev)
	a = m.M
	b = m.StepsLeft
	Nz = m.ExcPending
	if Nz != 0 {
		g = i
		f = c
		goto a
	}
	goto I
cP:
	if c6 != 1229472850 {
		goto cQ
	}
	m.StepsLeft = b - 1
	Fn13703(m, t, cs, ev)
	a = m.M
	b = m.StepsLeft
	Nq = m.ExcPending
	if Nq != 0 {
		g = i
		f = c
		goto a
	}
	goto I
cS:
	Nv = int32(*(*uint8)(unsafe.Add(a, uint32(ew+4))))
	jV = Nv
	goto cT
cU:
	m.StepsLeft = b - 1
	Nw = Fn13701(m, t, cs, ev, jV)
	a = m.M
	b = m.StepsLeft
	Nx = m.ExcPending
	if Nx != 0 {
		g = i
		f = c
		goto a
	}
	if c6 != 1347179589 {
		goto I
	}
	Ny = *(*int32)(unsafe.Add(a, uint32(t)+216))
	*(*int32)(unsafe.Add(a, uint32(t)+216)) = Ny | 2
	goto I
cu:
	NB = int32(*(*uint8)(unsafe.Add(a, uint32(t)+439)))
	if NB == 3 {
		goto cp
	}
	goto cv
cw:
	m.StepsLeft = b - 1
	Fn13655(m, t, 8707574)
	a = m.M
	b = m.StepsLeft
	NC = m.ExcPending
	if NC != 0 {
		g = i
		f = c
		goto a
	}
	ND = *(*int32)(unsafe.Add(a, uint32(t)+216))
	qM = ND
	goto cx
cz:
	NH = int32(*(*uint8)(unsafe.Add(a, uint32(ex+4))))
	jX = NH
	goto cA
cB:
	m.StepsLeft = b - 1
	NI = Fn13701(m, t, cs, jW, jX)
	a = m.M
	b = m.StepsLeft
	NJ = m.ExcPending
	if NJ != 0 {
		g = i
		f = c
		goto a
	}
	qR = 0
	goto cC
ch:
	qT = c + 72
	if qT != 0 {
		goto cV
	}
cW:
	qU = c + 68
	if qU != 0 {
		goto cX
	}
cY:
	qV = c + 56
	if qV != 0 {
		goto cZ
	}
c0:
	qW = c + 52
	if qW != 0 {
		goto c1
	}
c2:
	qX = int32(*(*uint8)(unsafe.Add(a, uint32(an)+28)))
	qY = c + 48
	if qY != 0 {
		goto c3
	}
c4:
	NQ = *(*int32)(unsafe.Add(a, uint32(an)))
	NR = *(*int32)(unsafe.Add(a, uint32(an)+4))
	NS = int32(*(*uint8)(unsafe.Add(a, uint32(an)+24)))
	NT = int32(*(*uint8)(unsafe.Add(a, uint32(an)+25)))
	NU = int32(*(*uint8)(unsafe.Add(a, uint32(an)+26)))
	NV = int32(*(*uint8)(unsafe.Add(a, uint32(an)+27)))
	m.StepsLeft = b - 1
	Fn13757(m, qS, NQ, NR, NS, NT, qX, NU, NV)
	a = m.M
	b = m.StepsLeft
	NW = m.ExcPending
	if NW != 0 {
		g = i
		f = c
		goto a
	}
	goto ci
cV:
	NM = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(qT))) = NM
	goto cW
cX:
	NN = *(*int32)(unsafe.Add(a, uint32(an)+4))
	*(*int32)(unsafe.Add(a, uint32(qU))) = NN
	goto cY
cZ:
	NO = int32(*(*uint8)(unsafe.Add(a, uint32(an)+24)))
	*(*int32)(unsafe.Add(a, uint32(qV))) = NO
	goto c0
c1:
	NP = int32(*(*uint8)(unsafe.Add(a, uint32(an)+25)))
	*(*int32)(unsafe.Add(a, uint32(qW))) = NP
	goto c2
c3:
	*(*int32)(unsafe.Add(a, uint32(qY))) = qX
	goto c4
cj:
	*(*int32)(unsafe.Add(a, uint32(c)+264)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+260)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+268)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+276)) = Q
	*(*int32)(unsafe.Add(a, uint32(c)+280)) = K
	*(*int32)(unsafe.Add(a, uint32(c)+284)) = L
	*(*uint8)(unsafe.Add(a, uint32(c)+275)) = uint8(cr)
	m.StepsLeft = b - 1
	q3 = Fn13572(m, q0, qZ)
	a = m.M
	b = m.StepsLeft
	NX = m.ExcPending
	if NX != 0 {
		g = i
		f = c
		goto a
	}
	c7 = K
	c8 = q3
	bX = q3
	goto ck
cl:
	*(*int32)(unsafe.Add(a, uint32(c)+264)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+260)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+268)) = p
	*(*uint8)(unsafe.Add(a, uint32(c)+275)) = uint8(ey)
	*(*int32)(unsafe.Add(a, uint32(c)+276)) = bX
	*(*int32)(unsafe.Add(a, uint32(c)+280)) = c7
	*(*int32)(unsafe.Add(a, uint32(c)+284)) = c8
	q5 = 0
	m.StepsLeft = b - 1
	Fn13568(m, 8952022, q5)
	a = m.M
	b = m.StepsLeft
	NZ = m.ExcPending
	if NZ != 0 {
		g = i
		f = c
		goto a
	}
	bx = q5
	am = bX
	aG = l
	aH = o
	aI = p
	aJ = c7
	aK = c8
	bb = ey
	by = 0
	goto p
cm:
	*(*int32)(unsafe.Add(a, uint32(c)+260)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+264)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+268)) = p
	*(*uint8)(unsafe.Add(a, uint32(c)+275)) = uint8(ey)
	*(*int32)(unsafe.Add(a, uint32(c)+276)) = bX
	*(*int32)(unsafe.Add(a, uint32(c)+280)) = c7
	*(*int32)(unsafe.Add(a, uint32(c)+284)) = c8
	c9 = *(*int32)(unsafe.Add(a, uint32(c)+80))
	if c9 != 0 {
		goto c5
	}
c6:
	goto H
c5:
	q7 = *(*int32)(unsafe.Add(a, uint32(c9)+220))
	if q7&64 != 0 {
		goto c7
	}
	*(*int32)(unsafe.Add(a, uint32(c9)+220)) = q7 | 16384
	N1 = *(*int32)(unsafe.Add(a, uint32(c9)+224))
	*(*int32)(unsafe.Add(a, uint32(c9)+224)) = N1 | 1024
c8:
	goto c6
c7:
	m.StepsLeft = b - 1
	Fn13654(m, c9, 8549214)
	a = m.M
	b = m.StepsLeft
	N0 = m.ExcPending
	if N0 != 0 {
		g = i
		f = c
		goto a
	}
	goto c8
c9:
	u = bX
	rb = 0
	y = c7
	z = c8
	aL = ey
	goto at
cn:
	*(*int32)(unsafe.Add(a, uint32(q8)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(q8))) = q9
	goto c9
b1:
	*(*int32)(unsafe.Add(a, uint32(c)+264)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+260)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+268)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+276)) = u
	*(*int32)(unsafe.Add(a, uint32(c)+280)) = y
	*(*int32)(unsafe.Add(a, uint32(c)+284)) = z
	N5 = aL & 1
	*(*uint8)(unsafe.Add(a, uint32(c)+275)) = uint8(N5)
	rc = 0
	m.StepsLeft = b - 1
	Fn13568(m, 8978043, rc)
	a = m.M
	b = m.StepsLeft
	N6 = m.ExcPending
	if N6 != 0 {
		g = i
		f = c
		goto a
	}
	bx = rc
	am = u
	aG = l
	aH = o
	aI = p
	aJ = y
	aK = z
	bb = aL
	by = 0
	goto p
b3:
	Ob = *(*int32)(unsafe.Add(a, uint32(eA)+152))
	*(*int32)(unsafe.Add(a, uint32(rf))) = Ob
	ri = 128
	goto b4
b5:
	Oc = *(*int32)(unsafe.Add(a, uint32(eA)+156))
	*(*int32)(unsafe.Add(a, uint32(rg))) = Oc
	rj = 128
	goto b6
z:
	*(*int32)(unsafe.Add(a, uint32(c)+260)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+264)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+268)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+276)) = u
	*(*int32)(unsafe.Add(a, uint32(c)+280)) = y
	*(*int32)(unsafe.Add(a, uint32(c)+284)) = z
	*(*uint8)(unsafe.Add(a, uint32(c)+275)) = uint8(J)
	gC = *(*int32)(unsafe.Add(a, uint32(c)+80))
	if gC == 0 {
		goto aE
	}
	OZ = int32(*(*uint8)(unsafe.Add(a, uint32(gC)+436)))
	if OZ == 0 {
		goto aE
	}
	O0 = *(*int32)(unsafe.Add(a, uint32(gC)+224))
	*(*int32)(unsafe.Add(a, uint32(gC)+224)) = O0 | 2
aE:
	*(*int32)(unsafe.Add(a, uint32(c)+260)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+264)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+268)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+276)) = u
	*(*int32)(unsafe.Add(a, uint32(c)+280)) = y
	*(*int32)(unsafe.Add(a, uint32(c)+284)) = z
	*(*uint8)(unsafe.Add(a, uint32(c)+275)) = uint8(J)
	D = *(*int32)(unsafe.Add(a, uint32(c)+76))
	R = *(*int32)(unsafe.Add(a, uint32(c)+80))
	if R != 0 {
		goto da
	}
db:
	*(*int32)(unsafe.Add(a, uint32(c)+260)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+264)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+268)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+276)) = u
	*(*int32)(unsafe.Add(a, uint32(c)+280)) = y
	*(*int32)(unsafe.Add(a, uint32(c)+284)) = z
	*(*uint8)(unsafe.Add(a, uint32(c)+275)) = uint8(J)
	Pi = *(*int32)(unsafe.Add(a, uint32(c)+80))
	rZ = 0
	r0 = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if base.B2i32(Pi == rZ)|base.B2i32(r0 == rZ) != 0 {
		goto dc
	}
	Pj = *(*int32)(unsafe.Add(a, uint32(r0)+12))
	ae = Pj
dd:
	*(*int32)(unsafe.Add(a, uint32(c)+260)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+264)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+268)) = ae
	*(*int32)(unsafe.Add(a, uint32(c)+276)) = u
	*(*int32)(unsafe.Add(a, uint32(c)+280)) = y
	*(*int32)(unsafe.Add(a, uint32(c)+284)) = z
	*(*uint8)(unsafe.Add(a, uint32(c)+275)) = uint8(J)
	Pk = *(*int32)(unsafe.Add(a, uint32(c)+68))
	m.StepsLeft = b - 1
	Pl = Fn13564(m, ae, Pk)
	a = m.M
	b = m.StepsLeft
	Pm = m.ExcPending
	if Pm != 0 {
		g = i
		f = c
		goto a
	}
	eK = 0
	if Pl != 0 {
		bx = eK
		am = u
		aG = l
		aH = o
		aI = ae
		aJ = y
		aK = z
		bb = aL
		by = eK
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(c)+260)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+264)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+276)) = u
	*(*int32)(unsafe.Add(a, uint32(c)+280)) = y
	*(*int32)(unsafe.Add(a, uint32(c)+284)) = z
	*(*uint8)(unsafe.Add(a, uint32(c)+275)) = uint8(J)
	*(*int32)(unsafe.Add(a, uint32(c)+268)) = ae
	Pn = *(*int32)(unsafe.Add(a, uint32(c)+68))
	m.StepsLeft = b - 1
	aM = Fn4996(m, Pn*ae)
	a = m.M
	b = m.StepsLeft
	Po = m.ExcPending
	if Po != 0 {
		g = i
		f = c
		goto a
	}
	if aM == 0 {
		goto de
	}
	*(*int32)(unsafe.Add(a, uint32(c)+260)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+264)) = aM
	*(*int32)(unsafe.Add(a, uint32(c)+268)) = ae
	*(*int32)(unsafe.Add(a, uint32(c)+276)) = u
	*(*int32)(unsafe.Add(a, uint32(c)+280)) = y
	*(*int32)(unsafe.Add(a, uint32(c)+284)) = z
	*(*uint8)(unsafe.Add(a, uint32(c)+275)) = uint8(J)
	Pq = *(*int32)(unsafe.Add(a, uint32(c)+68))
	m.StepsLeft = b - 1
	Pr = Fn13564(m, Pq, 4)
	a = m.M
	b = m.StepsLeft
	Ps = m.ExcPending
	if Ps != 0 {
		g = i
		f = c
		goto a
	}
	if Pr != 0 {
		bx = eK
		am = u
		aG = l
		aH = aM
		aI = ae
		aJ = y
		aK = z
		bb = aL
		by = aM
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(c)+260)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+264)) = aM
	*(*int32)(unsafe.Add(a, uint32(c)+268)) = ae
	*(*int32)(unsafe.Add(a, uint32(c)+276)) = u
	*(*int32)(unsafe.Add(a, uint32(c)+280)) = y
	*(*int32)(unsafe.Add(a, uint32(c)+284)) = z
	*(*uint8)(unsafe.Add(a, uint32(c)+275)) = uint8(J)
	Pt = *(*int32)(unsafe.Add(a, uint32(c)+68))
	m.StepsLeft = b - 1
	gI = Fn4996(m, Pt<<2)
	a = m.M
	b = m.StepsLeft
	Pu = m.ExcPending
	if Pu != 0 {
		g = i
		f = c
		goto a
	}
	if gI == 0 {
		goto df
	}
	r1 = c + 84
	r2 = c + 8
	r3 = 0
	if 0|base.B2i32(r2 == r3) == r3 {
		goto dg
	}
	base.Wasm_trap_unreachable()
	for {
	}
J:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = gB
	goto z
aw:
	*(*int32)(unsafe.Add(a, uint32(c)+260)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+264)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+268)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+276)) = u
	*(*int32)(unsafe.Add(a, uint32(c)+280)) = y
	*(*int32)(unsafe.Add(a, uint32(c)+284)) = z
	*(*uint8)(unsafe.Add(a, uint32(c)+275)) = uint8(J)
	rC = *(*int32)(unsafe.Add(a, uint32(c)+80))
	rD = *(*int32)(unsafe.Add(a, uint32(c)+76))
	gz = 0
	if base.B2i32(rC == gz)|base.B2i32(rD == gz) != 0 {
		j7 = gz
		goto aF
	}
	OP = int32(*(*uint16)(unsafe.Add(a, uint32(rC)+432)))
	if OP == 0 {
		j7 = gz
		goto aF
	}
	OQ = *(*int32)(unsafe.Add(a, uint32(rD)+8))
	j7 = OQ & 16
aF:
	if j7 == 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(c)+260)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+264)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+268)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+276)) = u
	*(*int32)(unsafe.Add(a, uint32(c)+280)) = y
	*(*int32)(unsafe.Add(a, uint32(c)+284)) = z
	*(*uint8)(unsafe.Add(a, uint32(c)+275)) = uint8(J)
	OR = *(*int32)(unsafe.Add(a, uint32(c)+80))
	eE = *(*int32)(unsafe.Add(a, uint32(c)+76))
	rE = 0
	gA = c + 24
	if base.B2i32(OR == rE)|base.B2i32(eE == rE) != 0 {
		goto A
	}
	OS = int32(*(*uint8)(unsafe.Add(a, uint32(eE)+8)))
	if OS&16 == 0 {
		goto A
	}
	OT = int32(*(*uint8)(unsafe.Add(a, uint32(eE)+25)))
	if OT == 3 {
		goto dh
	}
	if gA != 0 {
		goto di
	}
A:
	eF = *(*int32)(unsafe.Add(a, uint32(c)+24))
	rF = int32(*(*uint16)(unsafe.Add(a, uint32(eF)+2)))
	OU = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if OU == 16 {
		goto dj
	}
	OX = int32(*(*uint16)(unsafe.Add(a, uint32(eF)+6)))
	OY = int32(*(*uint16)(unsafe.Add(a, uint32(eF)+4)))
	gB = OX + (OY<<8 + rF<<16)
	goto J
b9:
	*(*int32)(unsafe.Add(a, uint32(c)+260)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+264)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+268)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+276)) = u
	*(*int32)(unsafe.Add(a, uint32(c)+280)) = y
	*(*int32)(unsafe.Add(a, uint32(c)+284)) = z
	*(*uint8)(unsafe.Add(a, uint32(c)+275)) = uint8(J)
	dd = *(*int32)(unsafe.Add(a, uint32(c)+80))
	if dd != 0 {
		goto dk
	}
dl:
	goto aw
b7:
	*(*int32)(unsafe.Add(a, uint32(c)+264)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+260)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+268)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+276)) = u
	*(*int32)(unsafe.Add(a, uint32(c)+280)) = y
	*(*int32)(unsafe.Add(a, uint32(c)+284)) = z
	*(*uint8)(unsafe.Add(a, uint32(c)+275)) = uint8(J)
	m.StepsLeft = b - 1
	rs = Fn4996(m, 768)
	a = m.M
	b = m.StepsLeft
	Ox = m.ExcPending
	if Ox != 0 {
		g = i
		f = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = rs
	if rs == 0 {
		goto dm
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 1
	ru = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if ru <= 7 {
		goto dn
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 256
	eC = 2
	dc = 0
do:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dc == 256 {
		goto aG
	}
	OD = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*uint8)(unsafe.Add(a, uint32(OD+eC))) = uint8(dc)
	OE = *(*int32)(unsafe.Add(a, uint32(c)+32))
	rw = 1
	*(*uint8)(unsafe.Add(a, uint32(OE+eC-rw))) = uint8(dc)
	OF = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*uint8)(unsafe.Add(a, uint32(OF+eC-2))) = uint8(dc)
	eC = eC + 3
	dc = dc + rw
	goto do
b8:
	*(*int32)(unsafe.Add(a, uint32(c)+260)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+264)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+268)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+276)) = u
	*(*int32)(unsafe.Add(a, uint32(c)+280)) = y
	*(*int32)(unsafe.Add(a, uint32(c)+284)) = z
	*(*uint8)(unsafe.Add(a, uint32(c)+275)) = uint8(J)
	rl = c + 32
	j0 = 0
	Oh = *(*int32)(unsafe.Add(a, uint32(c)+80))
	gu = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if base.B2i32(rl == j0)|(base.B2i32(Oh == j0)|base.B2i32(gu == j0)) != 0 {
		goto aH
	}
	Oi = *(*int32)(unsafe.Add(a, uint32(gu)+8))
	if Oi&8 == 0 {
		goto aH
	}
	Oj = *(*int32)(unsafe.Add(a, uint32(gu)+16))
	*(*int32)(unsafe.Add(a, uint32(rl))) = Oj
	Ok = int32(*(*uint16)(unsafe.Add(a, uint32(gu)+20)))
	*(*int32)(unsafe.Add(a, uint32(c+40))) = Ok
aH:
	*(*int32)(unsafe.Add(a, uint32(c)+260)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+264)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+268)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+276)) = u
	*(*int32)(unsafe.Add(a, uint32(c)+280)) = y
	*(*int32)(unsafe.Add(a, uint32(c)+284)) = z
	*(*uint8)(unsafe.Add(a, uint32(c)+275)) = uint8(J)
	rm = *(*int32)(unsafe.Add(a, uint32(c)+80))
	rn = *(*int32)(unsafe.Add(a, uint32(c)+76))
	gv = 0
	if base.B2i32(rm == gv)|base.B2i32(rn == gv) != 0 {
		j1 = gv
		goto aI
	}
	Ol = int32(*(*uint16)(unsafe.Add(a, uint32(rm)+432)))
	if Ol == 0 {
		j1 = gv
		goto aI
	}
	Om = *(*int32)(unsafe.Add(a, uint32(rn)+8))
	j1 = Om & 16
aI:
	if j1 == 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(c)+260)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+264)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+268)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+276)) = u
	*(*int32)(unsafe.Add(a, uint32(c)+280)) = y
	*(*int32)(unsafe.Add(a, uint32(c)+284)) = z
	*(*uint8)(unsafe.Add(a, uint32(c)+275)) = uint8(J)
	On = *(*int32)(unsafe.Add(a, uint32(c)+80))
	eB = *(*int32)(unsafe.Add(a, uint32(c)+76))
	gw = c + 20
	ro = c + 36
	rp = 0
	if base.B2i32(On == rp)|base.B2i32(eB == rp) != 0 {
		goto W
	}
	Oo = int32(*(*uint8)(unsafe.Add(a, uint32(eB)+8)))
	if Oo&16 == 0 {
		goto W
	}
	Op = int32(*(*uint8)(unsafe.Add(a, uint32(eB)+25)))
	if Op == 3 {
		goto dp
	}
	if gw == 0 {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(gw))) = 0
aJ:
	if ro == 0 {
		goto W
	}
	Or = int32(*(*uint16)(unsafe.Add(a, uint32(eB)+22)))
	*(*int32)(unsafe.Add(a, uint32(ro))) = Or
W:
	j2 = 1
	j3 = u + 6200
	da = 0
dq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Os = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if Os <= da {
		goto z
	}
	Ot = *(*int32)(unsafe.Add(a, uint32(c)+20))
	Ou = int32(*(*uint8)(unsafe.Add(a, uint32(Ot+da))))
	*(*int32)(unsafe.Add(a, uint32(j3))) = int32(uint32((Ou^-1)&254) >> 1)
	Ov = *(*int32)(unsafe.Add(a, uint32(c)+20))
	Ow = int32(*(*uint8)(unsafe.Add(a, uint32(Ov+da))))
	rq = 0
	if Ow|base.B2i32(j2 == rq) == rq {
		goto dr
	}
	rr = j2
ds:
	j2 = rr
	j3 = j3 + 4
	da = da + 1
	goto dq
dp:
	if gw != 0 {
		goto dt
	}
du:
	goto aJ
dt:
	Oq = *(*int32)(unsafe.Add(a, uint32(eB)+116))
	*(*int32)(unsafe.Add(a, uint32(gw))) = Oq
	goto du
dr:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = da
	rr = 0
	goto ds
dm:
	*(*int32)(unsafe.Add(a, uint32(c)+264)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+260)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+268)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+276)) = u
	*(*int32)(unsafe.Add(a, uint32(c)+280)) = y
	*(*int32)(unsafe.Add(a, uint32(c)+284)) = z
	*(*uint8)(unsafe.Add(a, uint32(c)+275)) = uint8(J)
	rt = 0
	m.StepsLeft = b - 1
	Fn13568(m, 8963346, rt)
	a = m.M
	b = m.StepsLeft
	Oy = m.ExcPending
	if Oy != 0 {
		g = i
		f = c
		goto a
	}
	bx = rt
	am = u
	aG = l
	aH = o
	aI = p
	aJ = y
	aK = z
	bb = aL
	by = 0
	goto p
aG:
	*(*int32)(unsafe.Add(a, uint32(c)+260)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+264)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+268)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+276)) = u
	*(*int32)(unsafe.Add(a, uint32(c)+280)) = y
	*(*int32)(unsafe.Add(a, uint32(c)+284)) = z
	*(*uint8)(unsafe.Add(a, uint32(c)+275)) = uint8(J)
	rx = *(*int32)(unsafe.Add(a, uint32(c)+80))
	ry = *(*int32)(unsafe.Add(a, uint32(c)+76))
	gx = 0
	if base.B2i32(rx == gx)|base.B2i32(ry == gx) != 0 {
		j6 = gx
		goto aK
	}
	OG = int32(*(*uint16)(unsafe.Add(a, uint32(rx)+432)))
	if OG == 0 {
		j6 = gx
		goto aK
	}
	OH = *(*int32)(unsafe.Add(a, uint32(ry)+8))
	j6 = OH & 16
aK:
	if j6 == 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(c)+260)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+264)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+268)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+276)) = u
	*(*int32)(unsafe.Add(a, uint32(c)+280)) = y
	*(*int32)(unsafe.Add(a, uint32(c)+284)) = z
	*(*uint8)(unsafe.Add(a, uint32(c)+275)) = uint8(J)
	OI = *(*int32)(unsafe.Add(a, uint32(c)+80))
	eD = *(*int32)(unsafe.Add(a, uint32(c)+76))
	rz = 0
	gy = c + 28
	if base.B2i32(OI == rz)|base.B2i32(eD == rz) != 0 {
		goto B
	}
	OJ = int32(*(*uint8)(unsafe.Add(a, uint32(eD)+8)))
	if OJ&16 == 0 {
		goto B
	}
	OK = int32(*(*uint8)(unsafe.Add(a, uint32(eD)+25)))
	if OK == 3 {
		goto dv
	}
	if gy != 0 {
		goto dw
	}
B:
	OL = *(*int32)(unsafe.Add(a, uint32(c)+28))
	rA = int32(*(*uint16)(unsafe.Add(a, uint32(OL)+8)))
	OM = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if OM != 16 {
		gB = rA
		goto J
	}
	gB = int32(uint32(rA) >> 8)
	goto J
dn:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = int32(1) << (uint(ru) % 32)
	j4 = 0
	db = 2
dx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if db == 770 {
		goto aG
	}
	Oz = *(*int32)(unsafe.Add(a, uint32(c)+32))
	OA = *(*int32)(unsafe.Add(a, uint32(c)+40))
	rv = 1
	j5 = base.I32_div_s(j4, OA-rv)
	*(*uint8)(unsafe.Add(a, uint32(Oz+db))) = uint8(j5)
	OB = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*uint8)(unsafe.Add(a, uint32(OB+db-rv))) = uint8(j5)
	OC = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*uint8)(unsafe.Add(a, uint32(OC+db-2))) = uint8(j5)
	j4 = j4 + 255
	db = db + 3
	goto dx
dv:
	if gy == 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(gy))) = eD + 120
	goto B
dw:
	*(*int32)(unsafe.Add(a, uint32(gy))) = eD + 120
	goto B
dk:
	rB = *(*int32)(unsafe.Add(a, uint32(dd)+220))
	if rB&64 != 0 {
		goto dy
	}
	*(*int32)(unsafe.Add(a, uint32(dd)+220)) = rB | 16384
	OO = *(*int32)(unsafe.Add(a, uint32(dd)+224))
	*(*int32)(unsafe.Add(a, uint32(dd)+224)) = OO | 20480
dz:
	goto dl
dy:
	m.StepsLeft = b - 1
	Fn13654(m, dd, 8549214)
	a = m.M
	b = m.StepsLeft
	ON = m.ExcPending
	if ON != 0 {
		g = i
		f = c
		goto a
	}
	goto dz
dh:
	if gA == 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(gA))) = eE + 120
	goto A
di:
	*(*int32)(unsafe.Add(a, uint32(gA))) = eE + 120
	goto A
dj:
	OV = int32(*(*uint8)(unsafe.Add(a, uint32(eF)+7)))
	rG = 8
	OW = int32(*(*uint8)(unsafe.Add(a, uint32(eF)+5)))
	gB = OV | (rF<<(uint(rG)%32)&16711680 | OW<<(uint(rG)%32))
	goto J
da:
	O1 = int32(*(*uint8)(unsafe.Add(a, uint32(R)+220)))
	if O1&64 == 0 {
		goto dA
	}
	m.StepsLeft = b - 1
	Fn13654(m, R, 8598178)
	a = m.M
	b = m.StepsLeft
	Ph = m.ExcPending
	if Ph != 0 {
		g = i
		f = c
		goto a
	}
dB:
	goto db
dA:
	m.StepsLeft = b - 1
	Fn13712(m, R)
	a = m.M
	b = m.StepsLeft
	O2 = m.ExcPending
	if O2 != 0 {
		g = i
		f = c
		goto a
	}
	eG = int32(*(*uint8)(unsafe.Add(a, uint32(D)+25)))
	if eG == 3 {
		goto dC
	}
	gD = *(*int32)(unsafe.Add(a, uint32(R)+224))
	if gD&4096 == 0 {
		ab = gD
		eH = eG
		goto X
	}
	if gD&33554432 == 0 {
		ka = eG
		goto aL
	}
	O8 = int32(*(*uint16)(unsafe.Add(a, uint32(R)+432)))
	if O8 == 0 {
		ka = eG
		goto aL
	}
	rJ = eG | 4
	*(*uint8)(unsafe.Add(a, uint32(D)+25)) = uint8(rJ)
	ka = rJ
aL:
	O9 = int32(*(*uint8)(unsafe.Add(a, uint32(D)+24)))
	if uint32(O9) <= 7 {
		goto dD
	}
dE:
	Pb = 0
	*(*uint16)(unsafe.Add(a, uint32(D)+22)) = uint16(Pb)
	ab = gD
	eH = ka
X:
	if ab&128 != 0 {
		goto dF
	}
dG:
	Pd = *(*int32)(unsafe.Add(a, uint32(R)+532))
	*(*int32)(unsafe.Add(a, uint32(D)+268)) = Pd
	rK = 0
	rL = int32(*(*uint8)(unsafe.Add(a, uint32(D)+24)))
	if base.B2i32(ab&67109888 == rK)|base.B2i32(rL != 16) == rK {
		goto dH
	}
	gE = rL
dI:
	if ab&6291456 != 0 {
		goto dJ
	}
	de = eH | int32(uint32(ab)>>13)&2
dK:
	if ab&6307840 != 0 {
		goto dL
	}
dM:
	if ab&64 == 0 {
		goto Y
	}
	switch de - 2 {
	case 0, 4:
		goto dN
	default:
	}
Y:
	if ab&512 == 0 {
		goto aM
	}
	rO = 8
	if gE&255 != rO {
		goto aM
	}
	rP = 3
	if de == rP {
		eI = rO
		ct = rP
		goto Z
	}
	rQ = 16
	*(*uint8)(unsafe.Add(a, uint32(D)+24)) = uint8(rQ)
	eI = rQ
	ct = de
Z:
	rS = 0
	if base.B2i32(ab&4 == rS)|base.B2i32(7 < uint32(eI&255)) == rS {
		goto dO
	}
	kb = eI
dP:
	rU = 3
	if base.B2i32(ct&2 == 0)|base.B2i32(ct == rU) != 0 {
		goto dQ
	}
	gF = rU
dR:
	*(*uint8)(unsafe.Add(a, uint32(D)+29)) = uint8(gF)
	if ab&262144 != 0 {
		goto dS
	}
	gG = ct
dT:
	if gG&4 != 0 {
		goto dU
	}
	gH = gF
dV:
	if ab&32768 == 0 {
		eJ = gH
		goto aa
	}
	switch gG {
	case 0, 2:
		goto dW
	default:
		eJ = gH
	}
aa:
	if ab&1048576 == 0 {
		goto dX
	}
	kd = int32(*(*uint8)(unsafe.Add(a, uint32(R)+212)))
	if kd != 0 {
		goto dY
	}
	ke = kb
dZ:
	kf = int32(*(*uint8)(unsafe.Add(a, uint32(R)+213)))
	if kf == 0 {
		goto d0
	}
	*(*uint8)(unsafe.Add(a, uint32(D)+29)) = uint8(kf)
	kg = kf
	kh = ke
aN:
	rX = kg * kh
	*(*uint8)(unsafe.Add(a, uint32(D)+30)) = uint8(rX)
	rY = *(*int32)(unsafe.Add(a, uint32(D)))
	ki = rX & 255
	if 8 <= uint32(ki) {
		goto d1
	}
	kj = int32(uint32(ki*rY+7) >> 3)
d2:
	*(*int32)(unsafe.Add(a, uint32(R)+408)) = kj
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = kj
	goto dB
dC:
	rH = *(*int32)(unsafe.Add(a, uint32(D)+16))
	if rH == 0 {
		goto aO
	}
	rI = *(*int32)(unsafe.Add(a, uint32(R)+420))
	if rI == 0 {
		goto aO
	}
	base.MemoryCopy(m, rH, rI, int32(768))
aO:
	j8 = *(*int32)(unsafe.Add(a, uint32(R)+224))
	if j8&4096 == 0 {
		ab = j8
		eH = 3
		goto X
	}
	O3 = 8
	*(*uint8)(unsafe.Add(a, uint32(D)+24)) = uint8(O3)
	O4 = 0
	*(*uint16)(unsafe.Add(a, uint32(D)+22)) = uint16(O4)
	O5 = int32(*(*uint16)(unsafe.Add(a, uint32(R)+432)))
	if O5 != 0 {
		goto d3
	}
	j9 = 2
d4:
	*(*uint8)(unsafe.Add(a, uint32(D)+25)) = uint8(j9)
	O6 = *(*int32)(unsafe.Add(a, uint32(R)+420))
	if O6 != 0 {
		ab = j8
		eH = j9
		goto X
	}
	m.StepsLeft = b - 1
	Fn13645(m, R, 8682995)
	a = m.M
	b = m.StepsLeft
	O7 = m.ExcPending
	if O7 != 0 {
		g = i
		f = c
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d3:
	j9 = 6
	goto d4
dD:
	Pa = 8
	*(*uint8)(unsafe.Add(a, uint32(D)+24)) = uint8(Pa)
	goto dE
dF:
	Pc = int32(*(*uint16)(unsafe.Add(a, uint32(R)+468)))
	*(*uint16)(unsafe.Add(a, uint32(D)+138)) = uint16(Pc)
	aiL = *(*int64)(unsafe.Add(a, uint32(R)+460))
	*(*int64)(unsafe.Add(a, uint32(D)+130)) = aiL
	goto dG
dH:
	rM = 8
	*(*uint8)(unsafe.Add(a, uint32(D)+24)) = uint8(rM)
	gE = rM
	goto dI
dJ:
	de = eH & 253
	goto dK
dL:
	*(*uint8)(unsafe.Add(a, uint32(D)+25)) = uint8(de)
	goto dM
aM:
	eI = gE
	ct = de
	goto Z
d5:
	rR = 3
	*(*uint8)(unsafe.Add(a, uint32(D)+25)) = uint8(rR)
	eI = rN
	ct = rR
	goto Z
dN:
	Pe = *(*int32)(unsafe.Add(a, uint32(R)+664))
	if Pe == 0 {
		goto Y
	}
	rN = 8
	if gE&255 == rN {
		goto d5
	}
	goto Y
dO:
	rT = 8
	*(*uint8)(unsafe.Add(a, uint32(D)+24)) = uint8(rT)
	kb = rT
	goto dP
dQ:
	gF = 1
	goto dR
dS:
	Pf = 0
	*(*uint16)(unsafe.Add(a, uint32(D)+22)) = uint16(Pf)
	rV = ct & 251
	*(*uint8)(unsafe.Add(a, uint32(D)+25)) = uint8(rV)
	gG = rV
	goto dT
dU:
	rW = gF + 1
	*(*uint8)(unsafe.Add(a, uint32(D)+29)) = uint8(rW)
	gH = rW
	goto dV
dW:
	kc = gH + 1
	*(*uint8)(unsafe.Add(a, uint32(D)+29)) = uint8(kc)
	if ab&16777216 == 0 {
		eJ = kc
		goto aa
	}
	Pg = gG | 4
	*(*uint8)(unsafe.Add(a, uint32(D)+25)) = uint8(Pg)
	eJ = kc
	goto aa
dX:
	kg = eJ
	kh = kb
	goto aN
dY:
	*(*uint8)(unsafe.Add(a, uint32(D)+24)) = uint8(kd)
	ke = kd
	goto dZ
d0:
	kg = eJ
	kh = ke
	goto aN
d1:
	kj = rY * int32(uint32(ki)>>3)
	goto d2
dc:
	ae = 0
	goto dd
de:
	*(*int32)(unsafe.Add(a, uint32(c)+264)) = aM
	*(*int32)(unsafe.Add(a, uint32(c)+260)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+268)) = ae
	*(*int32)(unsafe.Add(a, uint32(c)+276)) = u
	*(*int32)(unsafe.Add(a, uint32(c)+280)) = y
	*(*int32)(unsafe.Add(a, uint32(c)+284)) = z
	*(*uint8)(unsafe.Add(a, uint32(c)+275)) = uint8(J)
	m.StepsLeft = b - 1
	Fn13568(m, 8968318, 0)
	a = m.M
	b = m.StepsLeft
	Pp = m.ExcPending
	if Pp != 0 {
		g = i
		f = c
		goto a
	}
	bx = eK
	am = u
	aG = l
	aH = aM
	aI = ae
	aJ = y
	aK = z
	bb = aL
	by = 0
	goto p
df:
	*(*int32)(unsafe.Add(a, uint32(c)+264)) = aM
	*(*int32)(unsafe.Add(a, uint32(c)+260)) = gI
	*(*int32)(unsafe.Add(a, uint32(c)+268)) = ae
	*(*int32)(unsafe.Add(a, uint32(c)+276)) = u
	*(*int32)(unsafe.Add(a, uint32(c)+280)) = y
	*(*int32)(unsafe.Add(a, uint32(c)+284)) = z
	*(*uint8)(unsafe.Add(a, uint32(c)+275)) = uint8(J)
	m.StepsLeft = b - 1
	Fn13568(m, 8952572, 0)
	a = m.M
	b = m.StepsLeft
	Pv = m.ExcPending
	if Pv != 0 {
		g = i
		f = c
		goto a
	}
	bx = eK
	am = u
	aG = gI
	aH = aM
	aI = ae
	aJ = y
	aK = z
	bb = aL
	by = aM
	goto p
d6:
	cu = u
	r4 = 0
	bA = gI
	bB = aM
	bY = ae
	cv = y
	cw = z
	cx = aL
	goto as
dg:
	*(*int32)(unsafe.Add(a, uint32(r1)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(r1))) = r2
	goto d6
b0:
	Pw = *(*int32)(unsafe.Add(a, uint32(c)+68))
	kk = bB
	kl = bA
	km = Pw
d7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if km != 0 {
		goto d8
	}
	*(*int32)(unsafe.Add(a, uint32(c)+260)) = bA
	*(*int32)(unsafe.Add(a, uint32(c)+264)) = bB
	*(*int32)(unsafe.Add(a, uint32(c)+268)) = bY
	*(*int32)(unsafe.Add(a, uint32(c)+276)) = cu
	*(*int32)(unsafe.Add(a, uint32(c)+280)) = cv
	*(*int32)(unsafe.Add(a, uint32(c)+284)) = cw
	gJ = cx & 1
	*(*uint8)(unsafe.Add(a, uint32(c)+275)) = uint8(gJ)
	r5 = 0
	N = *(*int32)(unsafe.Add(a, uint32(c)+80))
	if N == r5 {
		ba = i
		q = c
		aa = cu
		bV = bA
		er = bB
		f9 = bY
		ga = cv
		gb = cw
		p5 = cx
		jE = gJ
		goto aP
	}
	Px = int32(*(*uint8)(unsafe.Add(a, uint32(N)+220)))
	if Px&64 == 0 {
		goto d9
	}
	PD = int32(*(*uint8)(unsafe.Add(a, uint32(N)+436)))
	if PD == 0 {
		goto aQ
	}
	PE = int32(*(*uint8)(unsafe.Add(a, uint32(N)+224)))
	if PE&2 != 0 {
		goto aQ
	}
	m.StepsLeft = b - 1
	Fn13647(m, N, 8682882)
	a = m.M
	b = m.StepsLeft
	PF = m.ExcPending
	if PF != 0 {
		g = i
		f = c
		goto a
	}
	PG = *(*int32)(unsafe.Add(a, uint32(N)+364))
	*(*int32)(unsafe.Add(a, uint32(N)+368)) = PG
aQ:
	r7 = 1
	if N == 0 {
		kn = r7
		goto aR
	}
	PH = int32(*(*uint8)(unsafe.Add(a, uint32(N)+436)))
	if PH == 0 {
		kn = r7
		goto aR
	}
	PI = *(*int32)(unsafe.Add(a, uint32(N)+224))
	*(*int32)(unsafe.Add(a, uint32(N)+224)) = PI | 2
	kn = 7
aR:
	gL = kn
aS:
	if gL <= 0 {
		ba = i
		q = c
		aa = cu
		bV = bA
		er = bB
		f9 = bY
		ga = cv
		gb = cw
		p5 = cx
		jE = gJ
		goto aP
	}
	PJ = *(*int32)(unsafe.Add(a, uint32(N)+364))
	ko = i
	kp = c
	kq = N
	kr = cu
	gM = bA
	ks = bB
	kt = bY
	ku = cv
	kv = cw
	kw = cx
	kx = gL
	ky = gJ
	kz = r5
	eL = PJ
ea:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if eL != 0 {
		goto eb
	}
	pU = ko
	pV = kp
	Mq = kq
	pW = kr
	pX = gM
	pY = ks
	pZ = kt
	p0 = ku
	p1 = kv
	p2 = kw
	p3 = kx
	p4 = ky
	Mr = kz
	Ms = eL
ec:
	Mt = Mr + 1
	if Mt != p3 {
		ko = pU
		kp = pV
		kq = Mq
		kr = pW
		gM = pX
		ks = pY
		kt = pZ
		ku = p0
		kv = p1
		kw = p2
		kx = p3
		ky = p4
		kz = Mt
		eL = Ms
		goto ea
	}
	ba = pU
	q = pV
	aa = pW
	bV = pX
	er = pY
	f9 = pZ
	ga = p0
	gb = p1
	p5 = p2
	jE = p4
aP:
	*(*int32)(unsafe.Add(a, uint32(q)+260)) = bV
	*(*int32)(unsafe.Add(a, uint32(q)+264)) = er
	*(*int32)(unsafe.Add(a, uint32(q)+268)) = f9
	*(*int32)(unsafe.Add(a, uint32(q)+276)) = aa
	*(*int32)(unsafe.Add(a, uint32(q)+280)) = ga
	*(*int32)(unsafe.Add(a, uint32(q)+284)) = gb
	*(*uint8)(unsafe.Add(a, uint32(q)+275)) = uint8(jE)
	F = *(*int32)(unsafe.Add(a, uint32(q)+80))
	if F != 0 {
		goto ed
	}
ee:
	ahP = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[2])))
	if ahP != 0 {
		MK = 0
		goto av
	}
	MD = *(*int32)(unsafe.Add(a, uint32(q)+40))
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = MD
	ME = 0
	MF = aa + 3088
	p8 = ME
	es = MD
	gd = ME
	et = MF
ef:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if es <= p8 {
		goto eg
	}
	ahQ = *(*int32)(unsafe.Add(a, uint32(q)+32))
	ahR = int32(*(*uint8)(unsafe.Add(a, uint32(ahQ+gd))))
	*(*int32)(unsafe.Add(a, uint32(et-3072))) = ahR
	ahS = *(*int32)(unsafe.Add(a, uint32(q)+32))
	qb = 1
	ahT = int32(*(*uint8)(unsafe.Add(a, uint32(ahS+gd+qb))))
	*(*int32)(unsafe.Add(a, uint32(et-2048))) = ahT
	ahU = *(*int32)(unsafe.Add(a, uint32(q)+32))
	ahV = int32(*(*uint8)(unsafe.Add(a, uint32(ahU+gd+2))))
	*(*int32)(unsafe.Add(a, uint32(et))) = qb
	*(*int32)(unsafe.Add(a, uint32(et-1024))) = ahV
	ahW = *(*int32)(unsafe.Add(a, uint32(q)+40))
	p8 = p8 + qb
	es = ahW
	gd = gd + 3
	et = et + 4
	goto ef
d8:
	*(*int32)(unsafe.Add(a, uint32(kl))) = kk
	kk = kk + bY
	kl = kl + 4
	km = km - 1
	goto d7
d9:
	r6 = 1
	if N == 0 {
		gK = r6
		goto aT
	}
	Py = int32(*(*uint8)(unsafe.Add(a, uint32(N)+436)))
	if Py == 0 {
		gK = r6
		goto aT
	}
	Pz = *(*int32)(unsafe.Add(a, uint32(N)+224))
	*(*int32)(unsafe.Add(a, uint32(N)+224)) = Pz | 2
	gK = 7
aT:
	PA = int32(*(*uint8)(unsafe.Add(a, uint32(N)+220)))
	if PA&64 == 0 {
		goto eh
	}
	m.StepsLeft = b - 1
	Fn13654(m, N, 8598120)
	a = m.M
	b = m.StepsLeft
	PC = m.ExcPending
	if PC != 0 {
		g = i
		f = c
		goto a
	}
	gL = gK
	goto aS
eh:
	m.StepsLeft = b - 1
	Fn13712(m, N)
	a = m.M
	b = m.StepsLeft
	PB = m.ExcPending
	if PB != 0 {
		g = i
		f = c
		goto a
	}
	gL = gK
	goto aS
eb:
	w = ko
	x = kp
	d = kq
	aj = gM
	ao = kr
	ap = eL
	aq = gM
	ar = ks
	as = kt
	at = ku
	au = kv
	av = kw
	aw = kx
	ax = ky
	ay = kz
	az = eL
ei:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gN = *(*int32)(unsafe.Add(a, uint32(aj)))
	PK = m.G0
	G = PK - 16
	m.G0 = G
	if d == 0 {
		aW = w
		aX = x
		aY = d
		bu = aj
		aZ = ao
		bv = ap
		a0 = aq
		a1 = ar
		a2 = as
		a3 = at
		a4 = au
		a5 = av
		bw = G
		a6 = aw
		a7 = ax
		a8 = ay
		a9 = az
		goto q
	}
	PL = int32(*(*uint8)(unsafe.Add(a, uint32(d)+220)))
	if PL&64 == 0 {
		goto ej
	}
ek:
	kA = *(*int32)(unsafe.Add(a, uint32(d)+380))
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = kA
	PN = int32(*(*uint16)(unsafe.Add(a, uint32(d)+439)))
	*(*uint16)(unsafe.Add(a, uint32(G)+12)) = uint16(PN)
	PO = int32(*(*uint8)(unsafe.Add(a, uint32(d)+443)))
	*(*uint8)(unsafe.Add(a, uint32(G)+14)) = uint8(PO)
	gO = int32(*(*uint8)(unsafe.Add(a, uint32(d)+442)))
	*(*uint8)(unsafe.Add(a, uint32(G)+15)) = uint8(gO)
	r8 = 3
	if 8 <= uint32(gO) {
		goto el
	}
	r9 = int32(uint32(kA*gO+7) >> (uint(r8) % 32))
em:
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = r9
	PP = int32(*(*uint8)(unsafe.Add(a, uint32(d)+436)))
	if PP == 0 {
		goto r
	}
	PQ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+224)))
	if PQ&2 == 0 {
		goto r
	}
	cy = *(*int32)(unsafe.Add(a, uint32(d)+384))
	PR = int32(*(*uint8)(unsafe.Add(a, uint32(d)+437)))
	switch PR {
	case 0:
		goto en
	case 1:
		goto eo
	case 2:
		goto ep
	case 3:
		goto eq
	case 4:
		goto er
	case 5:
		goto es
	default:
	}
	if cy&1 != 0 {
		goto r
	}
	m.StepsLeft = b - 1
	Fn13711(m, d)
	a = m.M
	b = m.StepsLeft
	P1 = m.ExcPending
	if P1 != 0 {
		g = w
		f = x
		goto a
	}
	aW = w
	aX = x
	aY = d
	bu = aj
	aZ = ao
	bv = ap
	a0 = aq
	a1 = ar
	a2 = as
	a3 = at
	a4 = au
	a5 = av
	bw = G
	a6 = aw
	a7 = ax
	a8 = ay
	a9 = az
q:
	m.G0 = bw + 16
	Mp = bv - 1
	if Mp != 0 {
		w = aW
		x = aX
		d = aY
		aj = bu + 4
		ao = aZ
		ap = Mp
		aq = a0
		ar = a1
		as = a2
		at = a3
		au = a4
		av = a5
		aw = a6
		ax = a7
		ay = a8
		az = a9
		goto ei
	}
	pU = aW
	pV = aX
	Mq = aY
	pW = aZ
	pX = a0
	pY = a1
	pZ = a2
	p0 = a3
	p1 = a4
	p2 = a5
	p3 = a6
	p4 = a7
	Mr = a8
	Ms = a9
	goto ec
et:
	m.StepsLeft = b - 1
	Fn13645(m, d, 8521431)
	a = m.M
	b = m.StepsLeft
	aht = m.ExcPending
	if aht != 0 {
		g = w
		f = x
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
eu:
	m.StepsLeft = b - 1
	Fn13645(m, d, 8639568)
	a = m.M
	b = m.StepsLeft
	ahs = m.ExcPending
	if ahs != 0 {
		g = w
		f = x
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ev:
	m.StepsLeft = b - 1
	Fn13645(m, d, 8767112)
	a = m.M
	b = m.StepsLeft
	ahr = m.ExcPending
	if ahr != 0 {
		g = w
		f = x
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ej:
	m.StepsLeft = b - 1
	Fn13712(m, d)
	a = m.M
	b = m.StepsLeft
	PM = m.ExcPending
	if PM != 0 {
		g = w
		f = x
		goto a
	}
	goto ek
el:
	r9 = int32(uint32(gO)>>(uint(r8)%32)) * kA
	goto em
r:
	P2 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+216)))
	if P2&4 == 0 {
		goto ev
	}
	P3 = *(*int32)(unsafe.Add(a, uint32(d)+396))
	P4 = 255
	*(*uint8)(unsafe.Add(a, uint32(P3))) = uint8(P4)
	P5 = *(*int32)(unsafe.Add(a, uint32(d)+396))
	P6 = *(*int32)(unsafe.Add(a, uint32(G)+8))
	sa = P6 + 1
	m.StepsLeft = b - 1
	Fn13710(m, d, P5, sa)
	a = m.M
	b = m.StepsLeft
	P7 = m.ExcPending
	if P7 != 0 {
		g = w
		f = x
		goto a
	}
	kB = *(*int32)(unsafe.Add(a, uint32(d)+396))
	gP = int32(*(*uint8)(unsafe.Add(a, uint32(kB))))
	if gP != 0 {
		goto ew
	}
	kC = sa
	sd = kB
ex:
	if kC != 0 {
		goto ey
	}
ez:
	Qg = int32(*(*uint8)(unsafe.Add(a, uint32(d)+744)))
	if Qg&4 == 0 {
		goto i
	}
	Qh = int32(*(*uint8)(unsafe.Add(a, uint32(d)+748)))
	if Qh != 64 {
		goto i
	}
	kD = int32(*(*uint8)(unsafe.Add(a, uint32(G)+12)))
	if kD&2 == 0 {
		goto i
	}
	se = *(*int32)(unsafe.Add(a, uint32(d)+396))
	df = *(*int32)(unsafe.Add(a, uint32(G)+4))
	Qi = int32(*(*uint8)(unsafe.Add(a, uint32(G)+13)))
	switch Qi - 8 {
	case 0:
		goto eA
	default:
	case 8:
		goto eB
	}
i:
	QD = *(*int32)(unsafe.Add(a, uint32(d)+224))
	if QD == 0 {
		goto eC
	}
eD:
	e = G + 4
	bC = 0
	QF = m.G0
	ac = QF - 16
	m.G0 = ac
	bc = *(*int32)(unsafe.Add(a, uint32(d)+396))
	if bc != 0 {
		goto eE
	}
	m.StepsLeft = b - 1
	Fn13645(m, d, 8534524)
	a = m.M
	b = m.StepsLeft
	SN = m.ExcPending
	if SN != 0 {
		g = w
		f = x
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
es:
	if cy&1 == 0 {
		goto eF
	}
eG:
	m.StepsLeft = b - 1
	Fn13711(m, d)
	a = m.M
	b = m.StepsLeft
	P0 = m.ExcPending
	if P0 != 0 {
		g = w
		f = x
		goto a
	}
	aW = w
	aX = x
	aY = d
	bu = aj
	aZ = ao
	bv = ap
	a0 = aq
	a1 = ar
	a2 = as
	a3 = at
	a4 = au
	a5 = av
	bw = G
	a6 = aw
	a7 = ax
	a8 = ay
	a9 = az
	goto q
er:
	if cy&3 == 2 {
		goto r
	}
	m.StepsLeft = b - 1
	Fn13711(m, d)
	a = m.M
	b = m.StepsLeft
	PY = m.ExcPending
	if PY != 0 {
		g = w
		f = x
		goto a
	}
	aW = w
	aX = x
	aY = d
	bu = aj
	aZ = ao
	bv = ap
	a0 = aq
	a1 = ar
	a2 = as
	a3 = at
	a4 = au
	a5 = av
	bw = G
	a6 = aw
	a7 = ax
	a8 = ay
	a9 = az
	goto q
eq:
	if cy&3 == 0 {
		goto eH
	}
eI:
	m.StepsLeft = b - 1
	Fn13711(m, d)
	a = m.M
	b = m.StepsLeft
	PX = m.ExcPending
	if PX != 0 {
		g = w
		f = x
		goto a
	}
	aW = w
	aX = x
	aY = d
	bu = aj
	aZ = ao
	bv = ap
	a0 = aq
	a1 = ar
	a2 = as
	a3 = at
	a4 = au
	a5 = av
	bw = G
	a6 = aw
	a7 = ax
	a8 = ay
	a9 = az
	goto q
ep:
	if cy&7 == 4 {
		goto r
	}
	m.StepsLeft = b - 1
	Fn13711(m, d)
	a = m.M
	b = m.StepsLeft
	PV = m.ExcPending
	if PV != 0 {
		g = w
		f = x
		goto a
	}
	aW = w
	aX = x
	aY = d
	bu = aj
	aZ = ao
	bv = ap
	a0 = aq
	a1 = ar
	a2 = as
	a3 = at
	a4 = au
	a5 = av
	bw = G
	a6 = aw
	a7 = ax
	a8 = ay
	a9 = az
	goto q
eo:
	if cy&7 == 0 {
		goto eJ
	}
eK:
	m.StepsLeft = b - 1
	Fn13711(m, d)
	a = m.M
	b = m.StepsLeft
	PU = m.ExcPending
	if PU != 0 {
		g = w
		f = x
		goto a
	}
	aW = w
	aX = x
	aY = d
	bu = aj
	aZ = ao
	bv = ap
	a0 = aq
	a1 = ar
	a2 = as
	a3 = at
	a4 = au
	a5 = av
	bw = G
	a6 = aw
	a7 = ax
	a8 = ay
	a9 = az
	goto q
en:
	if cy&7 == 0 {
		goto r
	}
	m.StepsLeft = b - 1
	Fn13711(m, d)
	a = m.M
	b = m.StepsLeft
	PS = m.ExcPending
	if PS != 0 {
		g = w
		f = x
		goto a
	}
	aW = w
	aX = x
	aY = d
	bu = aj
	aZ = ao
	bv = ap
	a0 = aq
	a1 = ar
	a2 = as
	a3 = at
	a4 = au
	a5 = av
	bw = G
	a6 = aw
	a7 = ax
	a8 = ay
	a9 = az
	goto q
eJ:
	PT = *(*int32)(unsafe.Add(a, uint32(d)+360))
	if 4 < uint32(PT) {
		goto r
	}
	goto eK
eH:
	PW = *(*int32)(unsafe.Add(a, uint32(d)+360))
	if 2 < uint32(PW) {
		goto r
	}
	goto eI
eF:
	PZ = *(*int32)(unsafe.Add(a, uint32(d)+360))
	if 1 < uint32(PZ) {
		goto r
	}
	goto eG
ew:
	if 4 < uint32(gP) {
		goto eu
	}
	P8 = *(*int32)(unsafe.Add(a, uint32(d)+392))
	sb = 1
	if uint32(gP-sb) <= 3 {
		goto eL
	}
eM:
	Qd = *(*int32)(unsafe.Add(a, uint32(d)+396))
	Qe = *(*int32)(unsafe.Add(a, uint32(G)+8))
	kC = Qe + 1
	sd = Qd
	goto ex
eL:
	P9 = *(*int32)(unsafe.Add(a, uint32(d)+840))
	if P9 == 0 {
		goto eN
	}
eO:
	Qb = *(*int32)(unsafe.Add(a, uint32(d+gP<<2+836)))
	m.StepsLeft = b - 1
	m.T0[Qb].(func(*base.Module, int32, int32, int32))(m, G+4, kB+1, P8+sb)
	a = m.M
	b = m.StepsLeft
	Qc = m.ExcPending
	if Qc != 0 {
		g = w
		f = x
		goto a
	}
	goto eM
eN:
	*(*int32)(unsafe.Add(a, uint32(d)+848)) = 8776
	*(*int32)(unsafe.Add(a, uint32(d)+844)) = 8777
	*(*int32)(unsafe.Add(a, uint32(d)+840)) = 8778
	Qa = int32(*(*uint8)(unsafe.Add(a, uint32(d)+442)))
	if (Qa+7)&504 == 8 {
		goto eP
	}
	sc = 8780
eQ:
	*(*int32)(unsafe.Add(a, uint32(d)+852)) = sc
	goto eO
eP:
	sc = 8779
	goto eQ
ey:
	Qf = *(*int32)(unsafe.Add(a, uint32(d)+392))
	base.MemoryCopy(m, Qf, sd, kC)
	goto ez
eB:
	switch kD - 2 {
	case 0:
		sq = 6
		goto aU
	default:
		goto i
	case 4:
		goto eR
	}
eA:
	switch kD - 2 {
	case 0:
		kE = 3
	default:
		goto i
	case 4:
		goto eS
	}
eT:
	if df == 0 {
		goto i
	}
	sf = 1
	sg = se + sf
	if df != sf {
		goto eU
	}
	dh = sg
eV:
	sp = int32(*(*uint8)(unsafe.Add(a, uint32(dh)+1)))
	Qr = int32(*(*uint8)(unsafe.Add(a, uint32(dh))))
	Qs = sp + Qr
	*(*uint8)(unsafe.Add(a, uint32(dh))) = uint8(Qs)
	Qt = int32(*(*uint8)(unsafe.Add(a, uint32(dh)+2)))
	Qu = sp + Qt
	*(*uint8)(unsafe.Add(a, uint32(dh)+2)) = uint8(Qu)
	goto i
eS:
	kE = 4
	goto eT
eU:
	dg = sg
	sh = df & -2
eW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kF = 2
	si = dg + kF
	sj = 1
	sk = int32(*(*uint8)(unsafe.Add(a, uint32(dg+sj))))
	Qj = int32(*(*uint8)(unsafe.Add(a, uint32(si))))
	Qk = sk + Qj
	*(*uint8)(unsafe.Add(a, uint32(si))) = uint8(Qk)
	Ql = int32(*(*uint8)(unsafe.Add(a, uint32(dg))))
	Qm = sk + Ql
	*(*uint8)(unsafe.Add(a, uint32(dg))) = uint8(Qm)
	eM = kE + dg
	sl = int32(*(*uint8)(unsafe.Add(a, uint32(eM+sj))))
	Qn = int32(*(*uint8)(unsafe.Add(a, uint32(eM))))
	Qo = sl + Qn
	*(*uint8)(unsafe.Add(a, uint32(eM))) = uint8(Qo)
	sm = eM + kF
	Qp = int32(*(*uint8)(unsafe.Add(a, uint32(sm))))
	Qq = sl + Qp
	*(*uint8)(unsafe.Add(a, uint32(sm))) = uint8(Qq)
	sn = kE + eM
	so = sh - kF
	if so != 0 {
		dg = sn
		sh = so
		goto eW
	}
	if df&1 == 0 {
		goto i
	}
	dh = sn
	goto eV
aU:
	if df == 0 {
		goto i
	}
	bZ = se + 3
	sr = df
eX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ss = bZ + 3
	kG = 1
	Qv = int32(*(*uint8)(unsafe.Add(a, uint32(bZ+kG))))
	Qw = int32(*(*uint8)(unsafe.Add(a, uint32(bZ))))
	eN = 8
	st = Qv | Qw<<(uint(eN)%32)
	Qx = int32(*(*uint8)(unsafe.Add(a, uint32(ss))))
	su = 2
	sv = bZ + su
	Qy = int32(*(*uint8)(unsafe.Add(a, uint32(sv))))
	sw = st + (Qx | Qy<<(uint(eN)%32))
	*(*uint8)(unsafe.Add(a, uint32(ss))) = uint8(sw)
	sx = bZ - kG
	Qz = int32(*(*uint8)(unsafe.Add(a, uint32(sx))))
	sy = bZ - su
	QA = int32(*(*uint8)(unsafe.Add(a, uint32(sy))))
	sz = st + (Qz | QA<<(uint(eN)%32))
	*(*uint8)(unsafe.Add(a, uint32(sx))) = uint8(sz)
	QB = int32(uint32(sw) >> (uint(eN) % 32))
	*(*uint8)(unsafe.Add(a, uint32(sv))) = uint8(QB)
	QC = int32(uint32(sz) >> (uint(eN) % 32))
	*(*uint8)(unsafe.Add(a, uint32(sy))) = uint8(QC)
	sA = sr - kG
	if sA != 0 {
		bZ = sq + bZ
		sr = sA
		goto eX
	}
	goto i
eR:
	sq = 8
	goto aU
aV:
	pm = int32(*(*uint8)(unsafe.Add(a, uint32(G)+15)))
	Le = int32(*(*uint8)(unsafe.Add(a, uint32(d)+447)))
	if Le == 0 {
		goto eY
	}
	if Le != pm {
		goto et
	}
eZ:
	agG = int32(*(*uint8)(unsafe.Add(a, uint32(d)+436)))
	if agG == 0 {
		goto aW
	}
	je = *(*int32)(unsafe.Add(a, uint32(d)+224))
	if je&2 == 0 {
		goto aW
	}
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(d)+437)))
	if uint32(eb) <= 5 {
		goto e0
	}
e1:
	if gN == 0 {
		ep = w
		eq = x
		bU = d
		jq = aj
		jr = ao
		js = ap
		jt = aq
		ju = ar
		jv = as
		jw = at
		jx = au
		jy = av
		jz = G
		jA = aw
		jB = ax
		jC = ay
		jD = az
		goto aX
	}
	m.StepsLeft = b - 1
	Fn13704(m, d, gN, 0)
	a = m.M
	b = m.StepsLeft
	ahl = m.ExcPending
	if ahl != 0 {
		g = w
		f = x
		goto a
	}
	ep = w
	eq = x
	bU = d
	jq = aj
	jr = ao
	js = ap
	jt = aq
	ju = ar
	jv = as
	jw = at
	jx = au
	jy = av
	jz = G
	jA = aw
	jB = ax
	jC = ay
	jD = az
aX:
	m.StepsLeft = b - 1
	Fn13711(m, bU)
	a = m.M
	b = m.StepsLeft
	ahn = m.ExcPending
	if ahn != 0 {
		g = ep
		f = eq
		goto a
	}
	Mo = *(*int32)(unsafe.Add(a, uint32(bU)+596))
	if Mo == 0 {
		aW = ep
		aX = eq
		aY = bU
		bu = jq
		aZ = jr
		bv = js
		a0 = jt
		a1 = ju
		a2 = jv
		a3 = jw
		a4 = jx
		a5 = jy
		bw = jz
		a6 = jA
		a7 = jB
		a8 = jC
		a9 = jD
		goto q
	}
	aho = *(*int32)(unsafe.Add(a, uint32(bU)+384))
	ahp = int32(*(*uint8)(unsafe.Add(a, uint32(bU)+437)))
	m.StepsLeft = b - 1
	m.T0[Mo].(func(*base.Module, int32, int32, int32))(m, bU, aho, ahp)
	a = m.M
	b = m.StepsLeft
	ahq = m.ExcPending
	if ahq != 0 {
		g = ep
		f = eq
		goto a
	}
	aW = ep
	aX = eq
	aY = bU
	bu = jq
	aZ = jr
	bv = js
	a0 = jt
	a1 = ju
	a2 = jv
	a3 = jw
	a4 = jx
	a5 = jy
	bw = jz
	a6 = jA
	a7 = jB
	a8 = jC
	a9 = jD
	goto q
eC:
	QE = *(*int32)(unsafe.Add(a, uint32(d)+428))
	if QE < 0 {
		goto aV
	}
	goto eD
C:
	lB = *(*int32)(unsafe.Add(a, uint32(d)+224))
	if lB&262272 != 262144 {
		e9 = lB
		goto aY
	}
	S7 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	switch S7 - 4 {
	case 0, 2:
		goto e2
	default:
		e9 = lB
	}
aY:
	if e9&6291456 == 0 {
		dt = e9
		ht = dr
		goto ab
	}
	wl = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if wl&3 != 2 {
		dt = e9
		ht = dr
		goto ab
	}
	Tt = *(*int32)(unsafe.Add(a, uint32(d)+396))
	b4 = Tt + 1
	hj = wl & 4
	cz = int32(*(*uint16)(unsafe.Add(a, uint32(d)+734)))
	fa = int32(*(*uint16)(unsafe.Add(a, uint32(d)+736)))
	hk = 32768 - (cz + fa)
	bi = *(*int32)(unsafe.Add(a, uint32(e)))
	Tu = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if Tu == 8 {
		goto e3
	}
	ho = *(*int32)(unsafe.Add(a, uint32(d)+564))
	if ho == 0 {
		goto aZ
	}
	wC = *(*int32)(unsafe.Add(a, uint32(d)+560))
	if wC == 0 {
		goto aZ
	}
	lK = 0
	if bi == lK {
		b5 = lK
		goto x
	}
	bj = b4
	cC = b4
	lL = lK
	wD = bi
e4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	wE = int32(*(*uint8)(unsafe.Add(a, uint32(bj)+1)))
	wF = int32(*(*uint8)(unsafe.Add(a, uint32(bj))))
	hp = 8
	hq = wE | wF<<(uint(hp)%32)
	lM = int32(*(*uint8)(unsafe.Add(a, uint32(bj)+3)))
	lN = int32(*(*uint8)(unsafe.Add(a, uint32(bj)+2)))
	wG = int32(*(*uint16)(unsafe.Add(a, uint32(bj)+4)))
	lO = wG<<(uint(hp)%32) | int32(uint32(wG)>>(uint(hp)%32))
	if base.B2i32(hq != lM|lN<<(uint(hp)%32))|base.B2i32(hq != lO&65535) == 0 {
		goto e5
	}
	wI = 1
	lP = 255
	hr = *(*int32)(unsafe.Add(a, uint32(d)+524))
	hs = 2
	TF = *(*int32)(unsafe.Add(a, uint32(ho+int32(uint32(hq&lP)>>(uint(hr)%32))<<(uint(hs)%32))))
	wJ = 7
	lQ = 510
	TG = int32(*(*uint16)(unsafe.Add(a, uint32(TF+int32(uint32(hq)>>(uint(wJ)%32))&lQ))))
	TH = *(*int32)(unsafe.Add(a, uint32(ho+int32(uint32(lM)>>(uint(hr)%32))<<(uint(hs)%32))))
	TI = int32(*(*uint16)(unsafe.Add(a, uint32(TH+lN<<(uint(wI)%32)))))
	TJ = *(*int32)(unsafe.Add(a, uint32(ho+int32(uint32(lO&lP)>>(uint(hr)%32))<<(uint(hs)%32))))
	TK = int32(*(*uint16)(unsafe.Add(a, uint32(TJ+int32(uint32(lO)>>(uint(wJ)%32))&lQ))))
	wK = TG*cz + TI*fa + hk*TK + 16384
	TL = *(*int32)(unsafe.Add(a, uint32(wC+int32(uint32(int32(uint32(wK)>>15)&lP)>>(uint(hr)%32))<<(uint(hs)%32))))
	TM = int32(*(*uint16)(unsafe.Add(a, uint32(TL+int32(uint32(wK)>>22)&lQ))))
	wL = wI
	lR = TM
e6:
	wM = lR
	wN = int32(uint32(lR) >> 8)
	lS = wL
e7:
	*(*uint8)(unsafe.Add(a, uint32(cC)+1)) = uint8(wM)
	*(*uint8)(unsafe.Add(a, uint32(cC))) = uint8(wN)
	if hj == 0 {
		goto e8
	}
	TN = int32(*(*uint8)(unsafe.Add(a, uint32(bj)+6)))
	*(*uint8)(unsafe.Add(a, uint32(cC)+2)) = uint8(TN)
	TO = int32(*(*uint8)(unsafe.Add(a, uint32(bj)+7)))
	*(*uint8)(unsafe.Add(a, uint32(cC)+3)) = uint8(TO)
	wO = cC + 4
	wP = bj + 8
e9:
	wQ = wD - 1
	if wQ != 0 {
		bj = wP
		cC = wO
		lL = lS
		wD = wQ
		goto e4
	}
	b5 = lS
x:
	TZ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+10)))
	w0 = TZ - 2
	*(*uint8)(unsafe.Add(a, uint32(e)+10)) = uint8(w0)
	T1 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	T2 = T1 & 253
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(T2)
	T3 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	w1 = T3 * w0
	*(*uint8)(unsafe.Add(a, uint32(e)+11)) = uint8(w1)
	lX = w1 & 255
	if 8 <= uint32(lX) {
		goto fa
	}
	w2 = int32(uint32(lX*bi+7) >> 3)
fb:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = w2
	lY = *(*int32)(unsafe.Add(a, uint32(d)+224))
	if b5 == 0 {
		dt = lY
		ht = cz
		goto ab
	}
	T4 = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+732)) = uint8(T4)
	if lY&6291456 == 4194304 {
		goto fc
	}
	lZ = lY
fd:
	if lZ&6291456 == 2097152 {
		goto fe
	}
	dt = lZ
	ht = cz
ab:
	if dt&16384 == 0 {
		mg = dt
		goto a0
	}
	T7 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+217)))
	if T7&8 != 0 {
		mg = dt
		goto a0
	}
	T8 = *(*int32)(unsafe.Add(a, uint32(d)+396))
	hu = T8 + 1
	l1 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if uint32(l1) < 8 {
		goto a1
	}
	w3 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if w3&2 != 0 {
		goto a1
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	switch w3 {
	case 0:
		goto ff
	default:
	case 4:
		goto fg
	}
j:
	Uw = int32(*(*uint8)(unsafe.Add(a, uint32(e)+10)))
	xG = 2
	xH = Uw + xG
	*(*uint8)(unsafe.Add(a, uint32(e)+10)) = uint8(xH)
	Ux = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	Uy = Ux | xG
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(Uy)
	Uz = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	xI = Uz * xH
	*(*uint8)(unsafe.Add(a, uint32(e)+11)) = uint8(xI)
	mf = xI & 255
	if 8 <= uint32(mf) {
		goto fh
	}
	xJ = int32(uint32(mf*O+7) >> 3)
fi:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = xJ
a1:
	UA = *(*int32)(unsafe.Add(a, uint32(d)+224))
	mg = UA
a0:
	if mg&128 == 0 {
		j = ht
		goto b
	}
	UB = *(*int32)(unsafe.Add(a, uint32(d)+220))
	b8 = UB & 8192
	k = *(*int32)(unsafe.Add(a, uint32(d)+396))
	ah = k + 1
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	X = *(*int32)(unsafe.Add(a, uint32(d)+524))
	dx = *(*int32)(unsafe.Add(a, uint32(d)+564))
	dy = *(*int32)(unsafe.Add(a, uint32(d)+560))
	aA = *(*int32)(unsafe.Add(a, uint32(d)+548))
	dz = *(*int32)(unsafe.Add(a, uint32(d)+556))
	dA = *(*int32)(unsafe.Add(a, uint32(d)+552))
	S = *(*int32)(unsafe.Add(a, uint32(d)+544))
	UC = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	switch UC {
	case 0:
		goto fj
	default:
		j = k
	case 2:
		goto fk
	case 4:
		goto fl
	case 6:
		goto fm
	}
b:
	Bj = *(*int32)(unsafe.Add(a, uint32(d)+224))
	if Bj&6299648 != 8192 {
		A = j
		goto c
	}
	if Bj&128 == 0 {
		goto fn
	}
	X3 = int32(*(*uint16)(unsafe.Add(a, uint32(d)+432)))
	if X3 != 0 {
		A = j
		goto c
	}
	Bk = int32(*(*uint8)(unsafe.Add(a, uint32(d)+439)))
	if Bk&4 != 0 {
		A = j
		goto c
	}
	Bl = Bk
fo:
	if Bl&255 == 3 {
		A = j
		goto c
	}
	fp = *(*int32)(unsafe.Add(a, uint32(d)+396))
	h = *(*int32)(unsafe.Add(a, uint32(e)))
	aC = *(*int32)(unsafe.Add(a, uint32(d)+524))
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	v = *(*int32)(unsafe.Add(a, uint32(d)+544))
	if v != 0 {
		goto fp
	}
	Bm = 0
fq:
	Bn = 0
	ak = *(*int32)(unsafe.Add(a, uint32(d)+548))
	if base.B2i32(Bm == Bn)&(base.B2i32(ak == Bn)|base.B2i32(cM != 16)) != 0 {
		A = h
		goto c
	}
	aD = fp + 1
	X4 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	switch X4 {
	case 0:
		goto fr
	default:
		A = h
	case 2:
		goto fs
	case 4:
		goto ft
	case 6:
		goto fu
	}
c:
	nf = *(*int32)(unsafe.Add(a, uint32(d)+224))
	CK = 262272
	if nf&CK != CK {
		nj = nf
		goto a2
	}
	ZU = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	switch ZU - 4 {
	case 0, 2:
		goto fv
	default:
		nj = nf
	}
a2:
	if nj&8388608 == 0 {
		bI = A
		goto u
	}
	h9 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if h9&4 == 0 {
		bI = A
		goto u
	}
	aag = *(*int32)(unsafe.Add(a, uint32(d)+396))
	Db = aag + 1
	ad = *(*int32)(unsafe.Add(a, uint32(e)))
	aah = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	switch aah - 8 {
	case 0:
		goto fw
	default:
	case 8:
		goto fx
	}
a3:
	m.StepsLeft = b - 1
	Fn13647(m, d, 8598236)
	a = m.M
	b = m.StepsLeft
	aaE = m.ExcPending
	if aaE != 0 {
		g = w
		f = x
		goto a
	}
	bI = ad
u:
	ih = *(*int32)(unsafe.Add(a, uint32(d)+224))
	if ih&67108864 == 0 {
		dR = ih
		goto a4
	}
	aaF = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if aaF != 16 {
		dR = ih
		goto a4
	}
	DB = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if DB != 0 {
		goto fy
	}
	DF = ih
fz:
	aaK = 8
	*(*uint8)(unsafe.Add(a, uint32(e)+9)) = uint8(aaK)
	DG = int32(*(*uint8)(unsafe.Add(a, uint32(e)+10)))
	aaL = DG << 3
	*(*uint8)(unsafe.Add(a, uint32(e)+11)) = uint8(aaL)
	aaM = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = DG * aaM
	dR = DF
a4:
	if dR&1024 == 0 {
		nt = dR
		goto a5
	}
	aaN = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if aaN != 16 {
		nt = dR
		goto a5
	}
	DH = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if DH != 0 {
		goto fA
	}
	DJ = dR
fB:
	aaR = 8
	*(*uint8)(unsafe.Add(a, uint32(e)+9)) = uint8(aaR)
	DK = int32(*(*uint8)(unsafe.Add(a, uint32(e)+10)))
	aaS = DK << 3
	*(*uint8)(unsafe.Add(a, uint32(e)+11)) = uint8(aaS)
	aaT = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = DK * aaT
	nt = DJ
a5:
	if nt&64 == 0 {
		goto v
	}
	aaU = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if aaU != 8 {
		goto v
	}
	aaV = *(*int32)(unsafe.Add(a, uint32(d)+396))
	dS = aaV + 1
	aE = *(*int32)(unsafe.Add(a, uint32(e)))
	dT = *(*int32)(unsafe.Add(a, uint32(d)+668))
	ij = *(*int32)(unsafe.Add(a, uint32(d)+664))
	DL = 0
	nu = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if base.B2i32(ij == DL)|base.B2i32(nu != 2) == DL {
		goto fC
	}
	DQ = 0
	if base.B2i32(ij == DQ)|base.B2i32(nu != 6) == DQ {
		goto fD
	}
	DU = 0
	if base.B2i32(aE == DU)|(base.B2i32(dT == DU)|base.B2i32(nu != 3)) != 0 {
		goto v
	}
	DV = aE & 3
	if 4 <= uint32(aE) {
		goto fE
	}
	D3 = dS
fF:
	im = D3
	D4 = DV
fG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	abg = int32(*(*uint8)(unsafe.Add(a, uint32(im))))
	abh = int32(*(*uint8)(unsafe.Add(a, uint32(dT+abg))))
	*(*uint8)(unsafe.Add(a, uint32(im))) = uint8(abh)
	D5 = 1
	D6 = D4 - D5
	if D6 != 0 {
		im = im + D5
		D4 = D6
		goto fG
	}
v:
	fC = *(*int32)(unsafe.Add(a, uint32(d)+224))
	if fC&512 == 0 {
		dU = fC
		goto ac
	}
	abm = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if abm != 8 {
		dU = fC
		goto ac
	}
	abn = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if abn == 3 {
		dU = fC
		goto ac
	}
	in = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if in != 0 {
		goto fH
	}
	Ec = fC
	Ed = 0
fI:
	abq = 16
	*(*uint8)(unsafe.Add(a, uint32(e)+9)) = uint8(abq)
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = Ed
	abr = int32(*(*uint8)(unsafe.Add(a, uint32(e)+10)))
	abs = abr << 4
	*(*uint8)(unsafe.Add(a, uint32(e)+11)) = uint8(abs)
	dU = Ec
ac:
	if dU&16384 == 0 {
		ir = dU
		goto a6
	}
	abt = int32(*(*uint8)(unsafe.Add(a, uint32(d)+217)))
	if abt&8 == 0 {
		ir = dU
		goto a6
	}
	abu = *(*int32)(unsafe.Add(a, uint32(d)+396))
	ip = abu + 1
	nB = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if uint32(nB) < 8 {
		goto a7
	}
	Ee = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if Ee&2 != 0 {
		goto a7
	}
	P = *(*int32)(unsafe.Add(a, uint32(e)))
	switch Ee {
	case 0:
		goto fJ
	default:
	case 4:
		goto fK
	}
k:
	abS = int32(*(*uint8)(unsafe.Add(a, uint32(e)+10)))
	ER = 2
	ES = abS + ER
	*(*uint8)(unsafe.Add(a, uint32(e)+10)) = uint8(ES)
	abT = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	abU = abT | ER
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(abU)
	abV = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	ET = abV * ES
	*(*uint8)(unsafe.Add(a, uint32(e)+11)) = uint8(ET)
	nP = ET & 255
	if 8 <= uint32(nP) {
		goto fL
	}
	EU = int32(uint32(nP*P+7) >> 3)
fM:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = EU
a7:
	abW = *(*int32)(unsafe.Add(a, uint32(d)+224))
	ir = abW
a6:
	if ir&32 != 0 {
		goto fN
	}
	FD = ir
fO:
	if FD&524288 == 0 {
		goto f
	}
	acF = *(*int32)(unsafe.Add(a, uint32(d)+396))
	ix = acF + 1
	Y = *(*int32)(unsafe.Add(a, uint32(e)))
	acG = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	switch acG - 4 {
	case 0:
		goto fP
	default:
	case 2:
		goto fQ
	}
f:
	nV = *(*int32)(unsafe.Add(a, uint32(d)+224))
	if nV&8 == 0 {
		n8 = nV
		goto a8
	}
	nW = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if nW == 3 {
		n8 = nV
		goto a8
	}
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if nW&2 != 0 {
		goto fR
	}
	ady = int32(*(*uint8)(unsafe.Add(a, uint32(d)+576)))
	nX = 1
	Gr = ac | 4
	iE = bI
	Gs = ady
fS:
	adz = *(*int32)(unsafe.Add(a, uint32(d)+396))
	Gt = Gs & 255
	nY = bJ - Gt
	*(*int32)(unsafe.Add(a, uint32(ac))) = nY
	if nW&4 != 0 {
		goto fT
	}
	d3 = nX
fU:
	nZ = 0
	n0 = base.B2i32(Gt != nZ) & base.B2i32(nZ < nY)
	if n0 != 0 {
		goto fV
	}
	iF = nZ
fW:
	*(*int32)(unsafe.Add(a, uint32(ac))) = iF
	if d3 == 1 {
		iG = n0
		goto ad
	}
	n1 = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	Gu = 0
	Gv = base.B2i32(n1 < bJ) & base.B2i32(Gu < n1)
	if Gv != 0 {
		goto fX
	}
	Gw = Gu
fY:
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = Gw
	if Gv != 0 {
		goto fZ
	}
	n2 = n0
f0:
	if d3 == 2 {
		iG = n2
		goto ad
	}
	Gx = 0
	Gy = base.B2i32(iE < bJ) & base.B2i32(Gx < iE)
	if Gy != 0 {
		goto f1
	}
	Gz = Gx
f2:
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = Gz
	if Gy != 0 {
		goto f3
	}
	n3 = n2
f4:
	if d3 == 3 {
		iG = n3
		goto ad
	}
	n4 = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	GA = 0
	GB = base.B2i32(n4 < bJ) & base.B2i32(GA < n4)
	if GB != 0 {
		goto f5
	}
	GC = GA
f6:
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = GC
	if GB != 0 {
		goto f7
	}
	GD = n3
f8:
	iG = GD
ad:
	if base.B2i32(iG == 0)|base.B2i32(base.I32_popcnt(bJ) != 1) != 0 {
		goto s
	}
	GE = 1
	cj = adz + GE
	switch base.I32_ctz(bJ) - GE {
	case 0:
		goto f9
	case 1:
		goto ga
	case 2:
		goto gb
	case 3:
		goto gc
	default:
	}
s:
	adM = *(*int32)(unsafe.Add(a, uint32(d)+224))
	n8 = adM
a8:
	if n8&4 == 0 {
		goto a9
	}
	GU = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if 7 < uint32(GU) {
		goto a9
	}
	iK = *(*int32)(unsafe.Add(a, uint32(d)+396))
	GV = 1
	d4 = iK + GV
	U = *(*int32)(unsafe.Add(a, uint32(e)))
	switch GU - GV {
	case 0:
		goto gd
	case 1:
		goto ge
	default:
	case 3:
		goto gf
	}
t:
	ad9 = 8
	*(*uint8)(unsafe.Add(a, uint32(e)+9)) = uint8(ad9)
	HB = int32(*(*uint8)(unsafe.Add(a, uint32(e)+10)))
	aea = HB << 3
	*(*uint8)(unsafe.Add(a, uint32(e)+11)) = uint8(aea)
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = HB * U
a9:
	aeb = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if aeb != 3 {
		goto d
	}
	aec = *(*int32)(unsafe.Add(a, uint32(d)+428))
	if aec < 0 {
		goto d
	}
	HC = int32(*(*uint16)(unsafe.Add(a, uint32(d)+424)))
	if HC == 0 {
		goto d
	}
	HD = 1
	oi = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if base.B2i32(HD<<(uint(oi)%32) <= HC)|base.B2i32(base.I32_popcnt(oi) != HD) != 0 {
		goto d
	}
	fL = *(*int32)(unsafe.Add(a, uint32(d)+396))
	ck = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cZ = fL + ck
	aed = *(*int32)(unsafe.Add(a, uint32(e)))
	aee = int32(*(*uint8)(unsafe.Add(a, uint32(e)+11)))
	oj = (0 - aed*aee) & 7
	switch base.I32_ctz(oi) {
	case 0:
		goto gg
	case 1:
		goto gh
	case 2:
		goto gi
	case 3:
		goto gj
	default:
	}
d:
	HO = *(*int32)(unsafe.Add(a, uint32(d)+224))
	if HO&1 != 0 {
		goto gk
	}
	oL = HO
gl:
	if oL&65536 != 0 {
		goto gm
	}
	d6 = oL
gn:
	if d6&32768 == 0 {
		fV = d6
		goto K
	}
	H = int32(*(*uint16)(unsafe.Add(a, uint32(d)+450)))
	bq = int32(uint32(H) >> 8)
	V = *(*int32)(unsafe.Add(a, uint32(d)+396))
	d7 = V + 1
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	i2 = *(*int32)(unsafe.Add(a, uint32(d)+220))
	ae3 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	switch ae3 {
	case 0:
		goto gp
	default:
		fV = d6
	case 2:
		goto gq
	}
K:
	if fV&131072 == 0 {
		goto g
	}
	J5 = *(*int32)(unsafe.Add(a, uint32(d)+396))
	pi = J5 + 1
	ai = *(*int32)(unsafe.Add(a, uint32(e)))
	afL = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	switch afL - 4 {
	case 0:
		goto gr
	default:
	case 2:
		goto gs
	}
g:
	KO = *(*int32)(unsafe.Add(a, uint32(d)+224))
	if KO&16 != 0 {
		goto gt
	}
	K7 = KO
gu:
	if K7&1048576 != 0 {
		goto gv
	}
gw:
	m.G0 = ac + 16
	goto aV
ba:
	if sC != 0 {
		goto gx
	}
	vP = 3
	vQ = 24
	if I == 0 {
		goto gy
	}
	vR = I * 3
	lz = I
	e4 = vR + bc - 2
gz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	vS = 2
	lA = lz + bc
	S0 = int32(*(*uint8)(unsafe.Add(a, uint32(lA))))
	g9 = 3
	S1 = int32(*(*uint8)(unsafe.Add(a, uint32(di+S0*g9)+2)))
	*(*uint8)(unsafe.Add(a, uint32(e4+vS))) = uint8(S1)
	vT = 1
	S2 = int32(*(*uint8)(unsafe.Add(a, uint32(lA))))
	S3 = int32(*(*uint8)(unsafe.Add(a, uint32(di+S2*g9)+1)))
	*(*uint8)(unsafe.Add(a, uint32(e4+vT))) = uint8(S3)
	S4 = int32(*(*uint8)(unsafe.Add(a, uint32(lA))))
	S5 = int32(*(*uint8)(unsafe.Add(a, uint32(di+S4*g9))))
	*(*uint8)(unsafe.Add(a, uint32(e4))) = uint8(S5)
	vU = lz - vT
	if vU != 0 {
		lz = vU
		e4 = e4 - g9
		goto gz
	}
	ha = g5
	hb = vS
	hc = vP
	hd = vR
	he = vQ
ae:
	*(*uint8)(unsafe.Add(a, uint32(e)+11)) = uint8(he)
	S6 = 8
	*(*uint8)(unsafe.Add(a, uint32(e)+9)) = uint8(S6)
	*(*uint8)(unsafe.Add(a, uint32(e)+10)) = uint8(hc)
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(hb)
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = hd
	dr = ha
	goto C
l:
	vF = 8
	*(*uint8)(unsafe.Add(a, uint32(e)+11)) = uint8(vF)
	*(*uint8)(unsafe.Add(a, uint32(e)+9)) = uint8(vF)
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = I
	g5 = bh
	goto ba
bb:
	vE = 1
	SR = int32(*(*uint8)(unsafe.Add(a, uint32(lw))))
	SS = int32(uint32(SR)>>(uint(vC)%32)) & vE
	*(*uint8)(unsafe.Add(a, uint32(vD-vE))) = uint8(SS)
	bh = lw
	goto l
bc:
	SP = int32(*(*uint8)(unsafe.Add(a, uint32(lv))))
	SQ = int32(uint32(SP)>>(uint(vA)%32)) & 3
	*(*uint8)(unsafe.Add(a, uint32(vB-1))) = uint8(SQ)
	bh = lv
	goto l
gA:
	m.StepsLeft = b - 1
	Fn13645(m, d, 8413101)
	a = m.M
	b = m.StepsLeft
	SO = m.ExcPending
	if SO != 0 {
		g = w
		f = x
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
eE:
	QG = *(*int32)(unsafe.Add(a, uint32(d)+220))
	if QG&16448 == 16384 {
		goto gA
	}
	sB = *(*int32)(unsafe.Add(a, uint32(d)+224))
	if sB&4096 == 0 {
		dr = bC
		goto C
	}
	QH = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if QH == 3 {
		goto gB
	}
	B = bc + 1
	if sB&33554432 == 0 {
		goto bd
	}
	Q3 = int32(*(*uint16)(unsafe.Add(a, uint32(d)+432)))
	if Q3 == 0 {
		goto bd
	}
	bd = d + 584
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	s5 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if s5 == 0 {
		goto gC
	}
	if base.B2i32(bd == 0)|base.B2i32(s5 != 2) != 0 {
		goto be
	}
	Rl = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	switch Rl - 8 {
	case 0:
		goto gD
	default:
	case 8:
		goto gE
	}
L:
	RJ = 4
	*(*uint8)(unsafe.Add(a, uint32(e)+10)) = uint8(RJ)
	RK = 6
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(RK)
	RL = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	t0 = RL << 2
	*(*uint8)(unsafe.Add(a, uint32(e)+11)) = uint8(t0)
	lb = t0 & 252
	if 8 <= uint32(lb) {
		goto gF
	}
	g0 = int32(uint32(lb*s+7) >> 3)
af:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = g0
be:
	dr = bC
	goto C
gB:
	I = *(*int32)(unsafe.Add(a, uint32(e)))
	sC = int32(*(*uint16)(unsafe.Add(a, uint32(d)+432)))
	QI = *(*int32)(unsafe.Add(a, uint32(d)+580))
	di = *(*int32)(unsafe.Add(a, uint32(d)+420))
	kH = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if uint32(kH) <= 7 {
		goto gG
	}
	if kH != 8 {
		dr = bC
		goto C
	}
	g5 = bC
	goto ba
gG:
	sD = 1
	dj = bc + sD
	switch kH - sD {
	case 0:
		goto gH
	case 1:
		goto gI
	default:
		bh = bC
		goto l
	case 3:
	}
	if I == 0 {
		bh = bC
		goto l
	}
	sV = I << 2 & 4
	sW = 1
	kQ = I - sW
	sX = dj + int32(uint32(kQ)>>(uint(sW)%32))
	if kQ != 0 {
		goto gJ
	}
	s3 = sV
	kW = sX
	s4 = I + dj
gK:
	Q1 = int32(*(*uint8)(unsafe.Add(a, uint32(kW))))
	Q2 = int32(uint32(Q1)>>(uint(s3)%32)) & 15
	*(*uint8)(unsafe.Add(a, uint32(s4-1))) = uint8(Q2)
	bh = kW
	goto l
gI:
	if I == 0 {
		bh = bC
		goto l
	}
	sM = 1
	kM = I - sM
	sN = dj + int32(uint32(kM)>>2)
	sO = 6
	sP = (I<<(uint(sM)%32) + sO ^ -1) & sO
	if kM == 0 {
		goto gL
	}
	eQ = sP
	sQ = I & -2
	kN = sN
	gS = kM + bc
gM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	QP = int32(*(*uint8)(unsafe.Add(a, uint32(kN))))
	QQ = int32(uint32(QP)>>(uint(eQ)%32)) & 3
	*(*uint8)(unsafe.Add(a, uint32(gS+1))) = uint8(QQ)
	QR = base.B2i32(eQ == 6)
	sR = kN - QR
	QS = int32(*(*uint8)(unsafe.Add(a, uint32(sR))))
	if eQ == 6 {
		goto gN
	}
	eR = eQ + 2
gO:
	QT = int32(uint32(QS)>>(uint(eR)%32)) & 3
	*(*uint8)(unsafe.Add(a, uint32(gS))) = uint8(QT)
	QU = base.B2i32(eR == 6)
	if eR == 6 {
		goto gP
	}
	kO = eR + 2
gQ:
	kP = sR - QU
	sS = 2
	sT = gS - sS
	sU = sQ - sS
	if sU != 0 {
		eQ = kO
		sQ = sU
		kN = kP
		gS = sT
		goto gM
	}
	if I&1 == 0 {
		bh = kP
		goto l
	}
	vA = kO
	lv = kP
	vB = sT + 2
	goto bc
gH:
	if I == 0 {
		bh = bC
		goto l
	}
	gQ = I - 1
	sE = dj + int32(uint32(gQ)>>3)
	sF = (gQ ^ -1) & 7
	if gQ == 0 {
		goto gR
	}
	eO = sF
	sG = I & -2
	kI = sE
	gR = gQ + bc
gS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kJ = 1
	QJ = int32(*(*uint8)(unsafe.Add(a, uint32(kI))))
	QK = int32(uint32(QJ)>>(uint(eO)%32)) & kJ
	*(*uint8)(unsafe.Add(a, uint32(gR+kJ))) = uint8(QK)
	QL = base.B2i32(eO == 7)
	sH = kI - QL
	QM = int32(*(*uint8)(unsafe.Add(a, uint32(sH))))
	if eO == 7 {
		goto gT
	}
	eP = eO + kJ
gU:
	sI = 1
	QN = int32(uint32(QM)>>(uint(eP)%32)) & sI
	*(*uint8)(unsafe.Add(a, uint32(gR))) = uint8(QN)
	QO = base.B2i32(eP == 7)
	if eP == 7 {
		goto gV
	}
	kK = eP + sI
gW:
	kL = sH - QO
	sJ = 2
	sK = gR - sJ
	sL = sG - sJ
	if sL != 0 {
		eO = kK
		sG = sL
		kI = kL
		gR = sK
		goto gS
	}
	if I&1 == 0 {
		bh = kL
		goto l
	}
	vC = kK
	lw = kL
	vD = sK + 2
	goto bb
gR:
	vC = sF
	lw = sE
	vD = I + dj
	goto bb
gT:
	eP = 0
	goto gU
gV:
	kK = 0
	goto gW
gL:
	vA = sP
	lv = sN
	vB = I + dj
	goto bc
gN:
	eR = 0
	goto gO
gP:
	kO = 0
	goto gQ
gJ:
	eS = sV
	sY = I & -2
	kR = sX
	gT = kQ + bc
gX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	QV = int32(*(*uint8)(unsafe.Add(a, uint32(kR))))
	QW = int32(uint32(QV)>>(uint(eS)%32)) & 15
	*(*uint8)(unsafe.Add(a, uint32(gT+1))) = uint8(QW)
	kS = 4
	QX = base.B2i32(eS == kS)
	sZ = kR - QX
	QY = int32(*(*uint8)(unsafe.Add(a, uint32(sZ))))
	if eS == kS {
		goto gY
	}
	eT = eS + kS
gZ:
	QZ = int32(uint32(QY)>>(uint(eT)%32)) & 15
	*(*uint8)(unsafe.Add(a, uint32(gT))) = uint8(QZ)
	kT = 4
	Q0 = base.B2i32(eT == kT)
	if eT == kT {
		goto g0
	}
	kU = eT + kT
g1:
	kV = sZ - Q0
	s0 = 2
	s1 = gT - s0
	s2 = sY - s0
	if s2 != 0 {
		eS = kU
		sY = s2
		kR = kV
		gT = s1
		goto gX
	}
	if I&1 == 0 {
		bh = kV
		goto l
	}
	s3 = kU
	kW = kV
	s4 = s1 + 2
	goto gK
gY:
	eT = 0
	goto gZ
g0:
	kU = 0
	goto g1
bd:
	R2 = 0
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	ut = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if ut == R2 {
		goto g2
	}
	if 1|base.B2i32(ut != 2) != 0 {
		goto bf
	}
	Sj = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	switch Sj - 8 {
	case 0:
		goto g3
	default:
	case 8:
		goto g4
	}
M:
	SH = 4
	*(*uint8)(unsafe.Add(a, uint32(e)+10)) = uint8(SH)
	SI = 6
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(SI)
	SJ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	vp = SJ << 2
	*(*uint8)(unsafe.Add(a, uint32(e)+11)) = uint8(vp)
	lu = vp & 252
	if 8 <= uint32(lu) {
		goto g5
	}
	vz = int32(uint32(lu*E+7) >> 3)
g6:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = vz
bf:
	dr = bC
	goto C
bg:
	if bd == 0 {
		goto be
	}
	switch t9 - 8 {
	case 0:
		goto g7
	default:
	case 8:
		goto g8
	}
D:
	RZ = 2
	*(*uint8)(unsafe.Add(a, uint32(e)+10)) = uint8(RZ)
	R0 = 4
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(R0)
	R1 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	us = R1 << 1
	*(*uint8)(unsafe.Add(a, uint32(e)+11)) = uint8(us)
	li = us & 254
	if 8 <= uint32(li) {
		goto g9
	}
	g0 = int32(uint32(li*s+7) >> 3)
	goto af
m:
	lc = 8
	*(*uint8)(unsafe.Add(a, uint32(e)+11)) = uint8(lc)
	*(*uint8)(unsafe.Add(a, uint32(e)+9)) = uint8(lc)
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = s
	t9 = lc
	eY = bf
	goto bg
bh:
	t7 = 1
	RO = int32(*(*uint8)(unsafe.Add(a, uint32(t6))))
	if int32(uint32(RO)>>(uint(t5)%32))&t7 != 0 {
		goto ha
	}
	t8 = 0
hb:
	*(*uint8)(unsafe.Add(a, uint32(t4-t7))) = uint8(t8)
	bf = gU
	goto m
bi:
	RM = int32(*(*uint8)(unsafe.Add(a, uint32(t3))))
	RN = int32(uint32(RM)>>(uint(t2)%32)) & 3 * 85
	*(*uint8)(unsafe.Add(a, uint32(t1-1))) = uint8(RN)
	bf = k1
	goto m
gC:
	if bd != 0 {
		goto hc
	}
	dk = 0
hd:
	kX = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if 7 < uint32(kX) {
		t9 = kX
		eY = dk
		goto bg
	}
	switch kX - 1 {
	case 0:
		goto he
	case 1:
		goto hf
	default:
		bf = dk
		goto m
	case 3:
		goto hg
	}
hc:
	Q4 = int32(*(*uint16)(unsafe.Add(a, uint32(bd)+8)))
	dk = Q4
	goto hd
hg:
	k4 = dk & 15 * 17
	if s == 0 {
		bf = k4
		goto m
	}
	tt = s << 2 & 4
	tu = 1
	tv = s - tu
	tw = B + int32(uint32(tv)>>(uint(tu)%32))
	if tv != 0 {
		goto hh
	}
	tJ = tw
	tK = tt
	tL = B + s
hi:
	Rj = int32(*(*uint8)(unsafe.Add(a, uint32(tJ))))
	tM = int32(uint32(Rj) >> (uint(tK) % 32))
	Rk = tM&15 | tM<<4
	*(*uint8)(unsafe.Add(a, uint32(tL-1))) = uint8(Rk)
	bf = k4
	goto m
hf:
	k1 = dk & 3 * 85
	if s == 0 {
		bf = k1
		goto m
	}
	ti = 1
	tj = s - ti
	tk = B + int32(uint32(tj)>>2)
	tl = 6
	tm = (s<<(uint(ti)%32) + tl ^ -1) & tl
	if tj == 0 {
		goto hj
	}
	gW = B + s - 2
	eW = tm
	k2 = tk
	tn = s & -2
hk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Q9 = int32(*(*uint8)(unsafe.Add(a, uint32(k2))))
	Ra = int32(uint32(Q9)>>(uint(eW)%32)) & 3 * 85
	*(*uint8)(unsafe.Add(a, uint32(gW+1))) = uint8(Ra)
	Rb = base.B2i32(eW == 6)
	to = k2 - Rb
	Rc = int32(*(*uint8)(unsafe.Add(a, uint32(to))))
	if eW == 6 {
		goto hl
	}
	eX = eW + 2
hm:
	Rd = int32(uint32(Rc)>>(uint(eX)%32)) & 3 * 85
	*(*uint8)(unsafe.Add(a, uint32(gW))) = uint8(Rd)
	Re = base.B2i32(eX == 6)
	if eX == 6 {
		goto hn
	}
	k3 = eX + 2
ho:
	tp = to - Re
	tq = 2
	tr = gW - tq
	ts = tn - tq
	if ts != 0 {
		gW = tr
		eW = k3
		k2 = tp
		tn = ts
		goto hk
	}
	if s&1 == 0 {
		bf = k1
		goto m
	}
	t1 = tr + 2
	t2 = k3
	t3 = tp
	goto bi
he:
	if dk&1 != 0 {
		goto hp
	}
	gU = 0
hq:
	if s == 0 {
		bf = gU
		goto m
	}
	kY = s - 1
	s6 = B + int32(uint32(kY)>>3)
	s7 = (kY ^ -1) & 7
	if kY == 0 {
		goto hr
	}
	gV = B + s - 2
	eU = s7
	kZ = s6
	s8 = s & -2
hs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s9 = 1
	Q5 = int32(*(*uint8)(unsafe.Add(a, uint32(kZ))))
	if int32(uint32(Q5)>>(uint(eU)%32))&s9 != 0 {
		goto ht
	}
	ta = 0
hu:
	*(*uint8)(unsafe.Add(a, uint32(gV+s9))) = uint8(ta)
	tb = 0
	Q6 = base.B2i32(eU == 7)
	tc = kZ - Q6
	Q7 = int32(*(*uint8)(unsafe.Add(a, uint32(tc))))
	if eU == 7 {
		goto hv
	}
	eV = eU + 1
hw:
	if int32(uint32(Q7)>>(uint(eV)%32))&1 != 0 {
		goto hx
	}
	td = tb
hy:
	*(*uint8)(unsafe.Add(a, uint32(gV))) = uint8(td)
	Q8 = base.B2i32(eV == 7)
	if eV == 7 {
		goto hz
	}
	k0 = eV + 1
hA:
	te = tc - Q8
	tf = 2
	tg = gV - tf
	th = s8 - tf
	if th != 0 {
		gV = tg
		eU = k0
		kZ = te
		s8 = th
		goto hs
	}
	if s&1 == 0 {
		bf = gU
		goto m
	}
	t4 = tg + 2
	t5 = k0
	t6 = te
	goto bh
hp:
	gU = 255
	goto hq
hr:
	t4 = B + s
	t5 = s7
	t6 = s6
	goto bh
ht:
	ta = -1
	goto hu
hv:
	eV = tb
	goto hw
hx:
	td = -1
	goto hy
hz:
	k0 = 0
	goto hA
hj:
	t1 = B + s
	t2 = tm
	t3 = tk
	goto bi
hl:
	eX = 0
	goto hm
hn:
	k3 = 0
	goto ho
hh:
	gX = B + s - 2
	k5 = tw
	dl = tt
	tx = s & -2
hB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Rf = int32(*(*uint8)(unsafe.Add(a, uint32(k5))))
	ty = int32(uint32(Rf) >> (uint(dl) % 32))
	tz = 4
	Rg = ty&15 | ty<<(uint(tz)%32)
	*(*uint8)(unsafe.Add(a, uint32(gX+1))) = uint8(Rg)
	tA = 0
	tB = k5 - base.B2i32(dl != tA)
	Rh = int32(*(*uint8)(unsafe.Add(a, uint32(tB))))
	if dl != 0 {
		goto hC
	}
	tC = tz
hD:
	tD = int32(uint32(Rh) >> (uint(tC) % 32))
	tE = 4
	Ri = tD&15 | tD<<(uint(tE)%32)
	*(*uint8)(unsafe.Add(a, uint32(gX))) = uint8(Ri)
	if dl != 0 {
		goto hE
	}
	k6 = 0
hF:
	tF = 2
	tG = gX - tF
	tH = tB - base.B2i32(dl == 0)
	tI = tx - tF
	if tI != 0 {
		gX = tG
		k5 = tH
		dl = k6
		tx = tI
		goto hB
	}
	if s&1 == 0 {
		bf = k4
		goto m
	}
	tJ = tH
	tK = k6
	tL = tG + 2
	goto hi
hC:
	tC = tA
	goto hD
hE:
	k6 = tE
	goto hF
gE:
	if s == 0 {
		goto L
	}
	tR = int32(*(*uint16)(unsafe.Add(a, uint32(bd)+6)))
	gY = 8
	tS = int32(*(*uint16)(unsafe.Add(a, uint32(bd)+4)))
	tT = int32(*(*uint16)(unsafe.Add(a, uint32(bd)+2)))
	Rw = *(*int32)(unsafe.Add(a, uint32(e)+4))
	af = Rw + B - 6
	be = s<<3 + B - gY
	tU = s
hG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Rx = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	if int32(uint32(tT)>>(uint(gY)%32)) != Rx {
		goto E
	}
	Ry = int32(*(*uint8)(unsafe.Add(a, uint32(af+1))))
	if Ry != tT&255 {
		goto E
	}
	Rz = int32(*(*uint8)(unsafe.Add(a, uint32(af+2))))
	if int32(uint32(tS)>>(uint(gY)%32)) != Rz {
		goto E
	}
	RA = int32(*(*uint8)(unsafe.Add(a, uint32(af+3))))
	if RA != tS&255 {
		goto E
	}
	RB = int32(*(*uint8)(unsafe.Add(a, uint32(af+4))))
	if int32(uint32(tR)>>(uint(gY)%32)) != RB {
		goto E
	}
	RC = int32(*(*uint8)(unsafe.Add(a, uint32(af+5))))
	if RC == tR&255 {
		k9 = 0
		goto hH
	}
E:
	k9 = 255
hH:
	*(*uint8)(unsafe.Add(a, uint32(be+6))) = uint8(k9)
	*(*uint8)(unsafe.Add(a, uint32(be+7))) = uint8(k9)
	tV = 5
	RD = int32(*(*uint8)(unsafe.Add(a, uint32(af+tV))))
	*(*uint8)(unsafe.Add(a, uint32(be+tV))) = uint8(RD)
	tW = 4
	RE = int32(*(*uint8)(unsafe.Add(a, uint32(af+tW))))
	*(*uint8)(unsafe.Add(a, uint32(be+tW))) = uint8(RE)
	tX = 3
	RF = int32(*(*uint8)(unsafe.Add(a, uint32(af+tX))))
	*(*uint8)(unsafe.Add(a, uint32(be+tX))) = uint8(RF)
	tY = 2
	RG = int32(*(*uint8)(unsafe.Add(a, uint32(af+tY))))
	*(*uint8)(unsafe.Add(a, uint32(be+tY))) = uint8(RG)
	la = 1
	RH = int32(*(*uint8)(unsafe.Add(a, uint32(af+la))))
	*(*uint8)(unsafe.Add(a, uint32(be+la))) = uint8(RH)
	RI = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	*(*uint8)(unsafe.Add(a, uint32(be))) = uint8(RI)
	tZ = tU - la
	if tZ != 0 {
		af = af - 6
		be = be - 8
		tU = tZ
		goto hG
	}
	goto L
gD:
	if s == 0 {
		goto L
	}
	Rm = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Rn = int32(*(*uint16)(unsafe.Add(a, uint32(bd)+2)))
	k7 = 255
	Ro = int32(*(*uint16)(unsafe.Add(a, uint32(bd)+4)))
	Rp = int32(*(*uint16)(unsafe.Add(a, uint32(bd)+6)))
	dm = s<<2 + B - 4
	b0 = Rm + B - 3
	tN = s
hI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Rq = int32(*(*uint8)(unsafe.Add(a, uint32(b0))))
	if Rq != Rn&k7 {
		goto bj
	}
	Rr = int32(*(*uint8)(unsafe.Add(a, uint32(b0+1))))
	if Rr != Ro&k7 {
		goto bj
	}
	Rs = int32(*(*uint8)(unsafe.Add(a, uint32(b0+2))))
	if Rs == Rp&k7 {
		tO = 0
		goto hJ
	}
bj:
	tO = 255
hJ:
	*(*uint8)(unsafe.Add(a, uint32(dm+3))) = uint8(tO)
	tP = 2
	Rt = int32(*(*uint8)(unsafe.Add(a, uint32(b0+tP))))
	*(*uint8)(unsafe.Add(a, uint32(dm+tP))) = uint8(Rt)
	k8 = 1
	Ru = int32(*(*uint8)(unsafe.Add(a, uint32(b0+k8))))
	*(*uint8)(unsafe.Add(a, uint32(dm+k8))) = uint8(Ru)
	Rv = int32(*(*uint8)(unsafe.Add(a, uint32(b0))))
	*(*uint8)(unsafe.Add(a, uint32(dm))) = uint8(Rv)
	tQ = tN - k8
	if tQ != 0 {
		dm = dm - 4
		b0 = b0 - 3
		tN = tQ
		goto hI
	}
	goto L
gF:
	g0 = int32(uint32(lb)>>3) * s
	goto af
ha:
	t8 = -1
	goto hb
g8:
	if s == 0 {
		goto D
	}
	up = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dn = up + B - 2
	do = up<<1 + B - 4
	uq = s
hK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	RV = int32(*(*uint8)(unsafe.Add(a, uint32(dn))))
	if RV == int32(uint32(eY)>>8) {
		goto hL
	}
hM:
	lg = 255
hN:
	*(*uint8)(unsafe.Add(a, uint32(do+2))) = uint8(lg)
	*(*uint8)(unsafe.Add(a, uint32(do+3))) = uint8(lg)
	lh = 1
	RX = int32(*(*uint8)(unsafe.Add(a, uint32(dn+lh))))
	*(*uint8)(unsafe.Add(a, uint32(do+lh))) = uint8(RX)
	RY = int32(*(*uint8)(unsafe.Add(a, uint32(dn))))
	*(*uint8)(unsafe.Add(a, uint32(do))) = uint8(RY)
	ur = uq - lh
	if ur != 0 {
		dn = dn - 2
		do = do - 4
		uq = ur
		goto hK
	}
	goto D
g7:
	if s == 0 {
		goto D
	}
	ua = B + s
	ub = 1
	uc = B + s<<(uint(ub)%32)
	if s != ub {
		goto hO
	}
	ul = ua
	lf = uc
hP:
	um = 1
	un = ul - um
	RT = int32(*(*uint8)(unsafe.Add(a, uint32(un))))
	if RT != eY&255 {
		goto hQ
	}
	uo = 0
hR:
	*(*uint8)(unsafe.Add(a, uint32(lf-um))) = uint8(uo)
	RU = int32(*(*uint8)(unsafe.Add(a, uint32(un))))
	*(*uint8)(unsafe.Add(a, uint32(lf-2))) = uint8(RU)
	goto D
hO:
	ud = eY & 255
	ue = s & -2
	ld = ua
	eZ = uc
hS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	uf = 1
	ug = ld - uf
	RP = int32(*(*uint8)(unsafe.Add(a, uint32(ug))))
	if RP != ud {
		goto hT
	}
	uh = 0
hU:
	*(*uint8)(unsafe.Add(a, uint32(eZ-uf))) = uint8(uh)
	ui = 2
	RQ = int32(*(*uint8)(unsafe.Add(a, uint32(ug))))
	*(*uint8)(unsafe.Add(a, uint32(eZ-ui))) = uint8(RQ)
	gZ = ld - ui
	RR = int32(*(*uint8)(unsafe.Add(a, uint32(gZ))))
	if RR != ud {
		goto hV
	}
	uj = 0
hW:
	*(*uint8)(unsafe.Add(a, uint32(eZ-3))) = uint8(uj)
	le = eZ - 4
	RS = int32(*(*uint8)(unsafe.Add(a, uint32(gZ))))
	*(*uint8)(unsafe.Add(a, uint32(le))) = uint8(RS)
	uk = ue - 2
	if uk != 0 {
		ue = uk
		ld = gZ
		eZ = le
		goto hS
	}
	if s&1 == 0 {
		goto D
	}
	ul = gZ
	lf = le
	goto hP
hT:
	uh = -1
	goto hU
hV:
	uj = -1
	goto hW
hQ:
	uo = -1
	goto hR
hL:
	RW = int32(*(*uint8)(unsafe.Add(a, uint32(dn+1))))
	if RW == eY&255 {
		lg = 0
		goto hN
	}
	goto hM
g9:
	g0 = int32(uint32(li)>>3) * s
	goto af
bk:
	goto bf
n:
	vy = 8
	*(*uint8)(unsafe.Add(a, uint32(e)+11)) = uint8(vy)
	*(*uint8)(unsafe.Add(a, uint32(e)+9)) = uint8(vy)
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = E
	goto bk
bl:
	vw = 1
	SM = int32(*(*uint8)(unsafe.Add(a, uint32(vv))))
	if int32(uint32(SM)>>(uint(vu)%32))&vw != 0 {
		goto hX
	}
	vx = 0
hY:
	*(*uint8)(unsafe.Add(a, uint32(vt-vw))) = uint8(vx)
	goto n
bm:
	SK = int32(*(*uint8)(unsafe.Add(a, uint32(vs))))
	SL = int32(uint32(SK)>>(uint(vr)%32)) & 3 * 85
	*(*uint8)(unsafe.Add(a, uint32(vq-1))) = uint8(SL)
	goto n
g2:
	uu = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if 7 < uint32(uu) {
		goto bk
	}
	switch uu - 1 {
	case 0:
		goto hZ
	case 1:
		goto h0
	default:
		goto n
	case 3:
	}
	if E == 0 {
		goto n
	}
	uS = E << 2 & 4
	uT = 1
	uU = E - uT
	uV = B + int32(uint32(uU)>>(uint(uT)%32))
	if uU != 0 {
		goto h1
	}
	u8 = uV
	u9 = uS
	va = B + E
h2:
	Sh = int32(*(*uint8)(unsafe.Add(a, uint32(u8))))
	vb = int32(uint32(Sh) >> (uint(u9) % 32))
	Si = vb&15 | vb<<4
	*(*uint8)(unsafe.Add(a, uint32(va-1))) = uint8(Si)
	goto n
h0:
	if E == 0 {
		goto n
	}
	uH = 1
	uI = E - uH
	uJ = B + int32(uint32(uI)>>2)
	uK = 6
	uL = (E<<(uint(uH)%32) + uK ^ -1) & uK
	if uI == 0 {
		goto h3
	}
	g2 = B + E - 2
	e2 = uL
	lm = uJ
	uM = E & -2
h4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	R7 = int32(*(*uint8)(unsafe.Add(a, uint32(lm))))
	R8 = int32(uint32(R7)>>(uint(e2)%32)) & 3 * 85
	*(*uint8)(unsafe.Add(a, uint32(g2+1))) = uint8(R8)
	R9 = base.B2i32(e2 == 6)
	uN = lm - R9
	Sa = int32(*(*uint8)(unsafe.Add(a, uint32(uN))))
	if e2 == 6 {
		goto h5
	}
	e3 = e2 + 2
h6:
	Sb = int32(uint32(Sa)>>(uint(e3)%32)) & 3 * 85
	*(*uint8)(unsafe.Add(a, uint32(g2))) = uint8(Sb)
	Sc = base.B2i32(e3 == 6)
	if e3 == 6 {
		goto h7
	}
	ln = e3 + 2
h8:
	uO = uN - Sc
	uP = 2
	uQ = g2 - uP
	uR = uM - uP
	if uR != 0 {
		g2 = uQ
		e2 = ln
		lm = uO
		uM = uR
		goto h4
	}
	if E&1 == 0 {
		goto n
	}
	vq = uQ + 2
	vr = ln
	vs = uO
	goto bm
hZ:
	if E == 0 {
		goto n
	}
	lj = E - 1
	uv = B + int32(uint32(lj)>>3)
	uw = (lj ^ -1) & 7
	if lj == 0 {
		goto h9
	}
	g1 = B + E - 2
	e0 = uw
	lk = uv
	ux = E & -2
ia:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	uy = 1
	R3 = int32(*(*uint8)(unsafe.Add(a, uint32(lk))))
	if int32(uint32(R3)>>(uint(e0)%32))&uy != 0 {
		goto ib
	}
	uz = 0
ic:
	*(*uint8)(unsafe.Add(a, uint32(g1+uy))) = uint8(uz)
	uA = 0
	R4 = base.B2i32(e0 == 7)
	uB = lk - R4
	R5 = int32(*(*uint8)(unsafe.Add(a, uint32(uB))))
	if e0 == 7 {
		goto id
	}
	e1 = e0 + 1
ie:
	if int32(uint32(R5)>>(uint(e1)%32))&1 != 0 {
		goto ig
	}
	uC = uA
ih:
	*(*uint8)(unsafe.Add(a, uint32(g1))) = uint8(uC)
	R6 = base.B2i32(e1 == 7)
	if e1 == 7 {
		goto ii
	}
	ll = e1 + 1
ij:
	uD = uB - R6
	uE = 2
	uF = g1 - uE
	uG = ux - uE
	if uG != 0 {
		g1 = uF
		e0 = ll
		lk = uD
		ux = uG
		goto ia
	}
	if E&1 == 0 {
		goto n
	}
	vt = uF + 2
	vu = ll
	vv = uD
	goto bl
h9:
	vt = B + E
	vu = uw
	vv = uv
	goto bl
ib:
	uz = -1
	goto ic
id:
	e1 = uA
	goto ie
ig:
	uC = -1
	goto ih
ii:
	ll = 0
	goto ij
h3:
	vq = B + E
	vr = uL
	vs = uJ
	goto bm
h5:
	e3 = 0
	goto h6
h7:
	ln = 0
	goto h8
h1:
	g3 = B + E - 2
	lo = uV
	dp = uS
	uW = E & -2
ik:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Sd = int32(*(*uint8)(unsafe.Add(a, uint32(lo))))
	uX = int32(uint32(Sd) >> (uint(dp) % 32))
	uY = 4
	Se = uX&15 | uX<<(uint(uY)%32)
	*(*uint8)(unsafe.Add(a, uint32(g3+1))) = uint8(Se)
	uZ = 0
	u0 = lo - base.B2i32(dp != uZ)
	Sf = int32(*(*uint8)(unsafe.Add(a, uint32(u0))))
	if dp != 0 {
		goto il
	}
	u1 = uY
im:
	u2 = int32(uint32(Sf) >> (uint(u1) % 32))
	u3 = 4
	Sg = u2&15 | u2<<(uint(u3)%32)
	*(*uint8)(unsafe.Add(a, uint32(g3))) = uint8(Sg)
	if dp != 0 {
		goto in
	}
	lp = 0
io:
	u4 = 2
	u5 = g3 - u4
	u6 = u0 - base.B2i32(dp == 0)
	u7 = uW - u4
	if u7 != 0 {
		g3 = u5
		lo = u6
		dp = lp
		uW = u7
		goto ik
	}
	if E&1 == 0 {
		goto n
	}
	u8 = u6
	u9 = lp
	va = u5 + 2
	goto h2
il:
	u1 = uZ
	goto im
in:
	lp = u3
	goto io
g4:
	if E == 0 {
		goto M
	}
	vg = int32(*(*uint16)(unsafe.Add(a, 6)))
	g4 = 8
	vh = int32(*(*uint16)(unsafe.Add(a, 4)))
	vi = int32(*(*uint16)(unsafe.Add(a, 2)))
	Su = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ag = Su + B - 6
	bg = E<<3 + B - g4
	vj = E
ip:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Sv = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	if int32(uint32(vi)>>(uint(g4)%32)) != Sv {
		goto F
	}
	Sw = int32(*(*uint8)(unsafe.Add(a, uint32(ag+1))))
	if Sw != vi&255 {
		goto F
	}
	Sx = int32(*(*uint8)(unsafe.Add(a, uint32(ag+2))))
	if int32(uint32(vh)>>(uint(g4)%32)) != Sx {
		goto F
	}
	Sy = int32(*(*uint8)(unsafe.Add(a, uint32(ag+3))))
	if Sy != vh&255 {
		goto F
	}
	Sz = int32(*(*uint8)(unsafe.Add(a, uint32(ag+4))))
	if int32(uint32(vg)>>(uint(g4)%32)) != Sz {
		goto F
	}
	SA = int32(*(*uint8)(unsafe.Add(a, uint32(ag+5))))
	if SA == vg&255 {
		ls = 0
		goto iq
	}
F:
	ls = 255
iq:
	*(*uint8)(unsafe.Add(a, uint32(bg+6))) = uint8(ls)
	*(*uint8)(unsafe.Add(a, uint32(bg+7))) = uint8(ls)
	vk = 5
	SB = int32(*(*uint8)(unsafe.Add(a, uint32(ag+vk))))
	*(*uint8)(unsafe.Add(a, uint32(bg+vk))) = uint8(SB)
	vl = 4
	SC = int32(*(*uint8)(unsafe.Add(a, uint32(ag+vl))))
	*(*uint8)(unsafe.Add(a, uint32(bg+vl))) = uint8(SC)
	vm = 3
	SD = int32(*(*uint8)(unsafe.Add(a, uint32(ag+vm))))
	*(*uint8)(unsafe.Add(a, uint32(bg+vm))) = uint8(SD)
	vn = 2
	SE = int32(*(*uint8)(unsafe.Add(a, uint32(ag+vn))))
	*(*uint8)(unsafe.Add(a, uint32(bg+vn))) = uint8(SE)
	lt = 1
	SF = int32(*(*uint8)(unsafe.Add(a, uint32(ag+lt))))
	*(*uint8)(unsafe.Add(a, uint32(bg+lt))) = uint8(SF)
	SG = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	*(*uint8)(unsafe.Add(a, uint32(bg))) = uint8(SG)
	vo = vj - lt
	if vo != 0 {
		ag = ag - 6
		bg = bg - 8
		vj = vo
		goto ip
	}
	goto M
g3:
	if E == 0 {
		goto M
	}
	Sk = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Sl = int32(*(*uint16)(unsafe.Add(a, 2)))
	lq = 255
	Sm = int32(*(*uint16)(unsafe.Add(a, 4)))
	Sn = int32(*(*uint16)(unsafe.Add(a, 6)))
	dq = E<<2 + B - 4
	b1 = Sk + B - 3
	vc = E
ir:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	So = int32(*(*uint8)(unsafe.Add(a, uint32(b1))))
	if So != Sl&lq {
		goto bn
	}
	Sp = int32(*(*uint8)(unsafe.Add(a, uint32(b1+1))))
	if Sp != Sm&lq {
		goto bn
	}
	Sq = int32(*(*uint8)(unsafe.Add(a, uint32(b1+2))))
	if Sq == Sn&lq {
		vd = 0
		goto is
	}
bn:
	vd = 255
is:
	*(*uint8)(unsafe.Add(a, uint32(dq+3))) = uint8(vd)
	ve = 2
	Sr = int32(*(*uint8)(unsafe.Add(a, uint32(b1+ve))))
	*(*uint8)(unsafe.Add(a, uint32(dq+ve))) = uint8(Sr)
	lr = 1
	Ss = int32(*(*uint8)(unsafe.Add(a, uint32(b1+lr))))
	*(*uint8)(unsafe.Add(a, uint32(dq+lr))) = uint8(Ss)
	St = int32(*(*uint8)(unsafe.Add(a, uint32(b1))))
	*(*uint8)(unsafe.Add(a, uint32(dq))) = uint8(St)
	vf = vc - lr
	if vf != 0 {
		dq = dq - 4
		b1 = b1 - 3
		vc = vf
		goto ir
	}
	goto M
g5:
	vz = int32(uint32(lu)>>3) * E
	goto g6
hX:
	vx = -1
	goto hY
gx:
	vG = 4
	vH = 6
	vI = 32
	if I == 0 {
		goto it
	}
	vJ = I << 2
	lx = I
	ly = vJ - 3
iu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g6 = lx + bc
	vK = int32(*(*uint8)(unsafe.Add(a, uint32(g6))))
	if uint32(vK) < uint32(sC) {
		goto iv
	}
	vL = 255
iw:
	g7 = ly + bc
	g8 = 3
	*(*uint8)(unsafe.Add(a, uint32(g7+g8))) = uint8(vL)
	SU = int32(*(*uint8)(unsafe.Add(a, uint32(g6))))
	SV = int32(*(*uint8)(unsafe.Add(a, uint32(di+SU*g8)+2)))
	*(*uint8)(unsafe.Add(a, uint32(g7+2))) = uint8(SV)
	vM = 1
	SW = int32(*(*uint8)(unsafe.Add(a, uint32(g6))))
	SX = int32(*(*uint8)(unsafe.Add(a, uint32(di+SW*g8)+1)))
	*(*uint8)(unsafe.Add(a, uint32(g7+vM))) = uint8(SX)
	SY = int32(*(*uint8)(unsafe.Add(a, uint32(g6))))
	SZ = int32(*(*uint8)(unsafe.Add(a, uint32(di+SY*g8))))
	*(*uint8)(unsafe.Add(a, uint32(g7))) = uint8(SZ)
	vN = ly - 4
	vO = lx - vM
	if vO != 0 {
		lx = vO
		ly = vN
		goto iu
	}
	ha = vN
	hb = vH
	hc = vG
	hd = vJ
	he = vI
	goto ae
it:
	ha = g5
	hb = vH
	hc = vG
	hd = 0
	he = vI
	goto ae
iv:
	ST = int32(*(*uint8)(unsafe.Add(a, uint32(vK+QI))))
	vL = ST
	goto iw
gy:
	ha = g5
	hb = 2
	hc = vP
	hd = 0
	he = vQ
	goto ae
e2:
	bD = *(*int32)(unsafe.Add(a, uint32(d)+396))
	vV = bD + 1
	lC = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ds = vV + lC
	S8 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+10)))
	switch S8 - 2 {
	case 0:
		goto ix
	default:
	case 2:
		goto iy
	}
ag:
	Ts = *(*int32)(unsafe.Add(a, uint32(d)+224))
	e9 = Ts
	goto aY
N:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = hi - vV
	goto ag
iy:
	Tf = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	switch Tf - 8 {
	case 0:
		goto iz
	default:
		goto ag
	case 8:
		goto iA
	}
ix:
	vW = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	switch vW - 8 {
	case 0:
		goto iB
	default:
		goto ag
	case 8:
		goto iC
	}
O:
	Tc = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+10)) = uint8(Tc)
	*(*uint8)(unsafe.Add(a, uint32(e)+11)) = uint8(vW)
	Td = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if Td != 4 {
		hi = e5
		goto N
	}
	Te = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(Te)
	hi = e5
	goto N
iC:
	v1 = bD + 3
	v2 = bD + 5
	if uint32(ds) <= uint32(v2) {
		e5 = v1
		goto O
	}
	hf = v2
	hg = v1
iD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Ta = int32(*(*uint8)(unsafe.Add(a, uint32(hf))))
	*(*uint8)(unsafe.Add(a, uint32(hg))) = uint8(Ta)
	v3 = 1
	Tb = int32(*(*uint8)(unsafe.Add(a, uint32(hf+v3))))
	*(*uint8)(unsafe.Add(a, uint32(hg+v3))) = uint8(Tb)
	v4 = hg + 2
	v5 = hf + 4
	if uint32(v5) < uint32(ds) {
		hf = v5
		hg = v4
		goto iD
	}
	e5 = v4
	goto O
iB:
	vX = bD + 2
	vY = bD + 3
	if uint32(ds) <= uint32(vY) {
		e5 = vX
		goto O
	}
	lD = vY
	lE = vX
iE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	S9 = int32(*(*uint8)(unsafe.Add(a, uint32(lD))))
	*(*uint8)(unsafe.Add(a, uint32(lE))) = uint8(S9)
	vZ = lE + 1
	v0 = lD + 2
	if uint32(v0) < uint32(ds) {
		lD = v0
		lE = vZ
		goto iE
	}
	e5 = vZ
	goto O
P:
	Tp = 3
	*(*uint8)(unsafe.Add(a, uint32(e)+10)) = uint8(Tp)
	*(*uint8)(unsafe.Add(a, uint32(e)+11)) = uint8(hh)
	Tq = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if Tq != 6 {
		hi = e8
		goto N
	}
	Tr = 2
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(Tr)
	hi = e8
	goto N
iA:
	wc = bD + 7
	wd = 48
	if uint32(lC) <= 8 {
		e8 = wc
		hh = wd
		goto P
	}
	b2 = bD + 9
	b3 = wc
iF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Tj = int32(*(*uint8)(unsafe.Add(a, uint32(b2))))
	*(*uint8)(unsafe.Add(a, uint32(b3))) = uint8(Tj)
	we = 1
	Tk = int32(*(*uint8)(unsafe.Add(a, uint32(b2+we))))
	*(*uint8)(unsafe.Add(a, uint32(b3+we))) = uint8(Tk)
	wf = 2
	Tl = int32(*(*uint8)(unsafe.Add(a, uint32(b2+wf))))
	*(*uint8)(unsafe.Add(a, uint32(b3+wf))) = uint8(Tl)
	wg = 3
	Tm = int32(*(*uint8)(unsafe.Add(a, uint32(b2+wg))))
	*(*uint8)(unsafe.Add(a, uint32(b3+wg))) = uint8(Tm)
	wh = 4
	Tn = int32(*(*uint8)(unsafe.Add(a, uint32(b2+wh))))
	*(*uint8)(unsafe.Add(a, uint32(b3+wh))) = uint8(Tn)
	wi = 5
	To = int32(*(*uint8)(unsafe.Add(a, uint32(b2+wi))))
	*(*uint8)(unsafe.Add(a, uint32(b3+wi))) = uint8(To)
	wj = b3 + 6
	wk = b2 + 8
	if uint32(wk) < uint32(ds) {
		b2 = wk
		b3 = wj
		goto iF
	}
	e8 = wj
	hh = wd
	goto P
iz:
	MY = 4
	v6 = bD + MY
	v7 = 24
	if uint32(lC) <= uint32(MY) {
		e8 = v6
		hh = v7
		goto P
	}
	e6 = bD + 5
	e7 = v6
iG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Tg = int32(*(*uint8)(unsafe.Add(a, uint32(e6))))
	*(*uint8)(unsafe.Add(a, uint32(e7))) = uint8(Tg)
	v8 = 1
	Th = int32(*(*uint8)(unsafe.Add(a, uint32(e6+v8))))
	*(*uint8)(unsafe.Add(a, uint32(e7+v8))) = uint8(Th)
	v9 = 2
	Ti = int32(*(*uint8)(unsafe.Add(a, uint32(e6+v9))))
	*(*uint8)(unsafe.Add(a, uint32(e7+v9))) = uint8(Ti)
	wa = e7 + 3
	wb = e6 + 4
	if uint32(wb) < uint32(ds) {
		e6 = wb
		e7 = wa
		goto iG
	}
	e8 = wa
	hh = v7
	goto P
iH:
	if n == 0 {
		j = k
		goto b
	}
	XZ = int32(*(*uint16)(unsafe.Add(a, uint32(d)+592)))
	m4 = n
	m5 = ah
	m6 = 6
	Bf = m4
	hQ = m5
	cL = m6
iI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Bg = int32(*(*uint8)(unsafe.Add(a, uint32(hQ))))
	if XZ == int32(uint32(Bg)>>(uint(cL)%32))&3 {
		goto iJ
	}
iK:
	if cL != 0 {
		goto iL
	}
	Bh = 6
iM:
	Bi = Bf - 1
	if Bi != 0 {
		m4 = Bi
		m5 = hQ + base.B2i32(cL == 0)
		m6 = Bh
		Bf = m4
		hQ = m5
		cL = m6
		goto iI
	}
	j = k
	goto b
iN:
	if n == 0 {
		j = k
		goto b
	}
	XW = int32(*(*uint16)(unsafe.Add(a, uint32(d)+592)))
	m1 = n
	m2 = ah
	m3 = 4
	Ba = m1
	hP = m2
	cK = m3
iO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Bb = int32(*(*uint8)(unsafe.Add(a, uint32(hP))))
	if XW == int32(uint32(Bb)>>(uint(cK)%32))&15 {
		goto iP
	}
iQ:
	Bc = 4
	if cK != 0 {
		goto iR
	}
	Bd = Bc
iS:
	Be = Ba - 1
	if Be != 0 {
		m1 = Be
		m2 = hP + base.B2i32(cK == 0)
		m3 = Bd
		Ba = m1
		hP = m2
		cK = m3
		goto iO
	}
	j = k
	goto b
iT:
	if n == 0 {
		j = k
		goto b
	}
	AX = 3
	AY = n & AX
	fo = int32(*(*uint16)(unsafe.Add(a, uint32(d)+592)))
	if uint32(AX) <= uint32(n-1) {
		goto iU
	}
	A6 = ah
iV:
	hO = A6
	A7 = AY
iW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	XU = int32(*(*uint8)(unsafe.Add(a, uint32(hO))))
	if XU == fo {
		goto iX
	}
iY:
	A8 = 1
	A9 = A7 - A8
	if A9 != 0 {
		hO = hO + A8
		A7 = A9
		goto iW
	}
	j = k
	goto b
iZ:
	if n == 0 {
		j = k
		goto b
	}
	XD = int32(*(*uint16)(unsafe.Add(a, uint32(d)+586)))
	AT = n
	dL = ah
i0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	XE = int32(*(*uint8)(unsafe.Add(a, uint32(dL))))
	if XD != XE {
		goto ah
	}
	XF = int32(*(*uint16)(unsafe.Add(a, uint32(d)+588)))
	AU = dL + 1
	XG = int32(*(*uint8)(unsafe.Add(a, uint32(AU))))
	if XF != XG {
		goto ah
	}
	XH = int32(*(*uint16)(unsafe.Add(a, uint32(d)+590)))
	AV = dL + 2
	XI = int32(*(*uint8)(unsafe.Add(a, uint32(AV))))
	if XH != XI {
		goto ah
	}
	XJ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+462)))
	*(*uint8)(unsafe.Add(a, uint32(dL))) = uint8(XJ)
	XK = int32(*(*uint8)(unsafe.Add(a, uint32(d)+464)))
	*(*uint8)(unsafe.Add(a, uint32(AU))) = uint8(XK)
	XL = int32(*(*uint8)(unsafe.Add(a, uint32(d)+466)))
	*(*uint8)(unsafe.Add(a, uint32(AV))) = uint8(XL)
ah:
	AW = AT - 1
	if AW != 0 {
		AT = AW
		dL = dL + 3
		goto i0
	}
	j = k
	goto b
i1:
	if n == 0 {
		j = k
		goto b
	}
	Xr = int32(*(*uint16)(unsafe.Add(a, uint32(d)+586)))
	AM = n
	bE = k + 3
	m0 = k
i2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	AN = bE - 1
	Xs = int32(*(*uint8)(unsafe.Add(a, uint32(AN))))
	AO = bE - 2
	Xt = int32(*(*uint8)(unsafe.Add(a, uint32(AO))))
	if Xs|Xt<<8 != Xr {
		fn = m0
		goto ai
	}
	Xu = int32(*(*uint16)(unsafe.Add(a, uint32(d)+588)))
	Xv = int32(*(*uint8)(unsafe.Add(a, uint32(bE+1))))
	Xw = int32(*(*uint8)(unsafe.Add(a, uint32(bE))))
	if Xu != Xv|Xw<<8 {
		fn = m0
		goto ai
	}
	Xx = int32(*(*uint16)(unsafe.Add(a, uint32(d)+590)))
	Xy = int32(*(*uint8)(unsafe.Add(a, uint32(bE+3))))
	hN = bE + 2
	Xz = int32(*(*uint8)(unsafe.Add(a, uint32(hN))))
	if Xx != Xy|Xz<<8 {
		fn = hN
		goto ai
	}
	AP = int32(*(*uint16)(unsafe.Add(a, uint32(d)+462)))
	*(*uint8)(unsafe.Add(a, uint32(AN))) = uint8(AP)
	fm = 8
	XA = int32(uint32(AP) >> (uint(fm) % 32))
	*(*uint8)(unsafe.Add(a, uint32(AO))) = uint8(XA)
	AQ = int32(*(*uint16)(unsafe.Add(a, uint32(d)+464)))
	AR = int32(*(*uint16)(unsafe.Add(a, uint32(d)+466)))
	XB = AR<<(uint(fm)%32) | int32(uint32(AR)>>(uint(fm)%32))
	*(*uint16)(unsafe.Add(a, uint32(hN))) = uint16(XB)
	XC = AQ<<(uint(fm)%32) | int32(uint32(AQ)>>(uint(fm)%32))
	*(*uint16)(unsafe.Add(a, uint32(bE))) = uint16(XC)
	fn = hN
ai:
	AS = AM - 1
	if AS != 0 {
		AM = AS
		bE = bE + 6
		m0 = fn
		goto i2
	}
	j = fn
	goto b
i3:
	if n == 0 {
		j = k
		goto b
	}
	AG = n
	dK = ah
i4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hL = int32(*(*uint8)(unsafe.Add(a, uint32(dK+1))))
	if hL != 0 {
		goto i5
	}
	Xm = int32(*(*uint8)(unsafe.Add(a, uint32(d)+468)))
	hM = Xm
aj:
	*(*uint8)(unsafe.Add(a, uint32(dK))) = uint8(hM)
	AL = AG - 1
	if AL != 0 {
		AG = AL
		dK = dK + 2
		goto i4
	}
	j = k
	goto b
i6:
	if n == 0 {
		j = k
		goto b
	}
	Av = n
	cb = k + 4
i7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fl = cb - 3
	W7 = int32(*(*uint8)(unsafe.Add(a, uint32(cb))))
	W8 = int32(*(*uint8)(unsafe.Add(a, uint32(cb-1))))
	hK = W7 | W8<<8
	if hK != 0 {
		goto i8
	}
	mW = int32(*(*uint16)(unsafe.Add(a, uint32(d)+468)))
	*(*uint8)(unsafe.Add(a, uint32(cb-2))) = uint8(mW)
	Xd = int32(uint32(mW) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(fl))) = uint8(Xd)
	mZ = mW
bo:
	AF = Av - 1
	if AF != 0 {
		Av = AF
		cb = cb + 4
		goto i7
	}
	j = mZ
	goto b
i9:
	if n == 0 {
		j = k
		goto b
	}
	Ac = n
	bn = k + 4
	mU = k
ja:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fk = bn - 3
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(bn))))
	if dJ != 0 {
		goto jb
	}
	WS = int32(*(*uint8)(unsafe.Add(a, uint32(d)+462)))
	*(*uint8)(unsafe.Add(a, uint32(fk))) = uint8(WS)
	WT = int32(*(*uint8)(unsafe.Add(a, uint32(d)+464)))
	*(*uint8)(unsafe.Add(a, uint32(bn-2))) = uint8(WT)
	WU = int32(*(*uint8)(unsafe.Add(a, uint32(d)+466)))
	*(*uint8)(unsafe.Add(a, uint32(bn-1))) = uint8(WU)
	hJ = mU
bp:
	Au = Ac - 1
	if Au != 0 {
		Ac = Au
		bn = bn + 4
		mU = hJ
		goto ja
	}
	j = hJ
	goto b
jc:
	if n == 0 {
		j = k
		goto b
	}
	zu = n
	T = k
jd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Wd = int32(*(*uint8)(unsafe.Add(a, uint32(T+7))))
	zv = 8
	mS = T + zv
	We = int32(*(*uint8)(unsafe.Add(a, uint32(mS))))
	dG = Wd<<(uint(zv)%32) | We
	if dG != 0 {
		goto je
	}
	zC = int32(*(*uint16)(unsafe.Add(a, uint32(d)+462)))
	dI = 8
	Wr = zC<<(uint(dI)%32) | int32(uint32(zC)>>(uint(dI)%32))
	*(*uint16)(unsafe.Add(a, uint32(T+1))) = uint16(Wr)
	zD = int32(*(*uint16)(unsafe.Add(a, uint32(d)+464)))
	zE = int32(*(*uint16)(unsafe.Add(a, uint32(d)+466)))
	Ws = zE<<(uint(dI)%32) | int32(uint32(zE)>>(uint(dI)%32))
	*(*uint16)(unsafe.Add(a, uint32(T+5))) = uint16(Ws)
	Wt = zD<<(uint(dI)%32) | int32(uint32(zD)>>(uint(dI)%32))
	*(*uint16)(unsafe.Add(a, uint32(T+3))) = uint16(Wt)
bq:
	Ab = zu - 1
	if Ab != 0 {
		zu = Ab
		T = mS
		goto jd
	}
	j = mS
	goto b
fe:
	m.StepsLeft = b - 1
	Fn13645(m, d, 8598893)
	a = m.M
	b = m.StepsLeft
	Wc = m.ExcPending
	if Wc != 0 {
		g = w
		f = x
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e3:
	wm = *(*int32)(unsafe.Add(a, uint32(d)+552))
	if wm == 0 {
		goto br
	}
	hl = *(*int32)(unsafe.Add(a, uint32(d)+556))
	if hl == 0 {
		goto br
	}
	lF = 0
	if bi == lF {
		b5 = lF
		goto x
	}
	cA = b4
	fb = b4
	wn = bi
	lG = lF
jf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fc = int32(*(*uint8)(unsafe.Add(a, uint32(cA))))
	wo = int32(*(*uint8)(unsafe.Add(a, uint32(cA)+1)))
	wp = int32(*(*uint8)(unsafe.Add(a, uint32(cA)+2)))
	if base.B2i32(fc == wo)&base.B2i32(wp == fc) == 0 {
		goto jg
	}
	wq = *(*int32)(unsafe.Add(a, uint32(d)+544))
	if wq == 0 {
		lH = fc
		hm = lG
		goto bs
	}
	Tz = int32(*(*uint8)(unsafe.Add(a, uint32(fc+wq))))
	lH = Tz
	hm = lG
bs:
	*(*uint8)(unsafe.Add(a, uint32(fb))) = uint8(lH)
	if hj == 0 {
		goto jh
	}
	TA = int32(*(*uint8)(unsafe.Add(a, uint32(cA)+3)))
	*(*uint8)(unsafe.Add(a, uint32(fb)+1)) = uint8(TA)
	wr = fb + 2
	ws = cA + 4
ji:
	wt = wn - 1
	if wt != 0 {
		cA = ws
		fb = wr
		wn = wt
		lG = hm
		goto jf
	}
	b5 = hm
	goto x
br:
	lI = 0
	if bi == lI {
		b5 = lI
		goto x
	}
	cB = b4
	fd = b4
	wu = bi
	wv = lI
jj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hn = int32(*(*uint8)(unsafe.Add(a, uint32(cB))))
	ww = int32(*(*uint8)(unsafe.Add(a, uint32(cB)+1)))
	wx = int32(*(*uint8)(unsafe.Add(a, uint32(cB)+2)))
	if base.B2i32(hn == ww)&base.B2i32(wx == hn) != 0 {
		goto jk
	}
	lJ = 1
	wy = int32(uint32(ww*fa+cz*hn+wx*hk) >> 15)
jl:
	*(*uint8)(unsafe.Add(a, uint32(fd))) = uint8(wy)
	if hj == 0 {
		goto jm
	}
	TB = int32(*(*uint8)(unsafe.Add(a, uint32(cB)+3)))
	*(*uint8)(unsafe.Add(a, uint32(fd)+1)) = uint8(TB)
	wz = fd + 2
	wA = cB + 4
jn:
	wB = wu - 1
	if wB != 0 {
		cB = wA
		fd = wz
		wu = wB
		wv = lJ
		goto jj
	}
	b5 = lJ
	goto x
jg:
	Tv = int32(*(*uint8)(unsafe.Add(a, uint32(fc+hl))))
	Tw = int32(*(*uint8)(unsafe.Add(a, uint32(wo+hl))))
	Tx = int32(*(*uint8)(unsafe.Add(a, uint32(wp+hl))))
	Ty = int32(*(*uint8)(unsafe.Add(a, uint32(wm+int32(uint32(Tv*cz+Tw*fa+hk*Tx+16384)>>15)))))
	lH = Ty
	hm = 1
	goto bs
jh:
	wr = fb + 1
	ws = cA + 3
	goto ji
jk:
	lJ = wv
	wy = hn
	goto jl
jm:
	wz = fd + 1
	wA = cB + 3
	goto jn
aZ:
	lT = 0
	if bi == lT {
		b5 = lT
		goto x
	}
	cD = b4
	aN = b4
	wR = bi
	wS = lT
jo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	TP = int32(*(*uint8)(unsafe.Add(a, uint32(aN)+1)))
	TQ = int32(*(*uint8)(unsafe.Add(a, uint32(aN))))
	lU = 8
	lV = TP | TQ<<(uint(lU)%32)
	TR = int32(*(*uint8)(unsafe.Add(a, uint32(aN)+3)))
	TS = int32(*(*uint8)(unsafe.Add(a, uint32(aN)+2)))
	wT = TR | TS<<(uint(lU)%32)
	TT = int32(*(*uint8)(unsafe.Add(a, uint32(aN)+5)))
	TU = int32(*(*uint8)(unsafe.Add(a, uint32(aN)+4)))
	wU = TT | TU<<(uint(lU)%32)
	wV = lV*cz + wT*fa + wU*hk + 16384
	TV = int32(uint32(wV) >> 15)
	*(*uint8)(unsafe.Add(a, uint32(cD)+1)) = uint8(TV)
	TW = int32(uint32(wV) >> 23)
	*(*uint8)(unsafe.Add(a, uint32(cD))) = uint8(TW)
	if wU != lV {
		goto jp
	}
	wW = wS
jq:
	if hj == 0 {
		goto jr
	}
	TX = int32(*(*uint8)(unsafe.Add(a, uint32(aN)+6)))
	*(*uint8)(unsafe.Add(a, uint32(cD)+2)) = uint8(TX)
	TY = int32(*(*uint8)(unsafe.Add(a, uint32(aN)+7)))
	*(*uint8)(unsafe.Add(a, uint32(cD)+3)) = uint8(TY)
	wX = aN + 8
	wY = cD + 4
js:
	if lV == wT {
		goto jt
	}
	lW = 1
ju:
	wZ = wR - 1
	if wZ != 0 {
		cD = wY
		aN = wX
		wR = wZ
		wS = lW
		goto jo
	}
	b5 = lW
	goto x
e5:
	wH = *(*int32)(unsafe.Add(a, uint32(d)+548))
	if wH == 0 {
		wM = wE
		wN = wF
		lS = lL
		goto e7
	}
	TC = *(*int32)(unsafe.Add(a, uint32(d)+524))
	TD = *(*int32)(unsafe.Add(a, uint32(wH+int32(uint32(lM)>>(uint(TC)%32))<<2)))
	TE = int32(*(*uint16)(unsafe.Add(a, uint32(TD+lN<<1))))
	wL = lL
	lR = TE
	goto e6
e8:
	wO = cC + 2
	wP = bj + 6
	goto e9
jp:
	wW = 1
	goto jq
jr:
	wX = aN + 6
	wY = cD + 2
	goto js
jt:
	lW = wW
	goto ju
fa:
	w2 = int32(uint32(lX)>>3) * bi
	goto fb
fc:
	m.StepsLeft = b - 1
	Fn13647(m, d, 8598893)
	a = m.M
	b = m.StepsLeft
	T5 = m.ExcPending
	if T5 != 0 {
		g = w
		f = x
		goto a
	}
	T6 = *(*int32)(unsafe.Add(a, uint32(d)+224))
	lZ = T6
	goto fd
fg:
	if l1 == 8 {
		goto jv
	}
	if O == 0 {
		goto j
	}
	xz = O << 2
	xA = hu + xz - 1
	dw = xA
	bl = xA + xz
	xB = O
jw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Uo = int32(*(*uint8)(unsafe.Add(a, uint32(dw))))
	*(*uint8)(unsafe.Add(a, uint32(bl))) = uint8(Uo)
	mc = 1
	Up = int32(*(*uint8)(unsafe.Add(a, uint32(dw-mc))))
	*(*uint8)(unsafe.Add(a, uint32(bl-mc))) = uint8(Up)
	xC = 2
	md = dw - xC
	Uq = int32(*(*uint8)(unsafe.Add(a, uint32(md))))
	*(*uint8)(unsafe.Add(a, uint32(bl-xC))) = uint8(Uq)
	xD = 3
	me = dw - xD
	Ur = int32(*(*uint8)(unsafe.Add(a, uint32(me))))
	*(*uint8)(unsafe.Add(a, uint32(bl-xD))) = uint8(Ur)
	xE = 4
	Us = int32(*(*uint8)(unsafe.Add(a, uint32(md))))
	*(*uint8)(unsafe.Add(a, uint32(bl-xE))) = uint8(Us)
	Ut = int32(*(*uint8)(unsafe.Add(a, uint32(me))))
	*(*uint8)(unsafe.Add(a, uint32(bl-5))) = uint8(Ut)
	Uu = int32(*(*uint8)(unsafe.Add(a, uint32(md))))
	*(*uint8)(unsafe.Add(a, uint32(bl-6))) = uint8(Uu)
	Uv = int32(*(*uint8)(unsafe.Add(a, uint32(me))))
	*(*uint8)(unsafe.Add(a, uint32(bl-7))) = uint8(Uv)
	xF = xB - mc
	if xF != 0 {
		dw = dw - xE
		bl = bl - 8
		xB = xF
		goto jw
	}
	goto j
ff:
	if l1 == 8 {
		goto jx
	}
	if O == 0 {
		goto j
	}
	xe = 1
	xf = hu + O<<(uint(xe)%32) - xe
	du = xf
	b7 = xf + O<<2
	xg = O
jy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Uc = int32(*(*uint8)(unsafe.Add(a, uint32(du))))
	*(*uint8)(unsafe.Add(a, uint32(b7))) = uint8(Uc)
	l6 = 1
	l7 = du - l6
	Ud = int32(*(*uint8)(unsafe.Add(a, uint32(l7))))
	*(*uint8)(unsafe.Add(a, uint32(b7-l6))) = uint8(Ud)
	xh = 2
	Ue = int32(*(*uint8)(unsafe.Add(a, uint32(du))))
	*(*uint8)(unsafe.Add(a, uint32(b7-xh))) = uint8(Ue)
	Uf = int32(*(*uint8)(unsafe.Add(a, uint32(l7))))
	*(*uint8)(unsafe.Add(a, uint32(b7-3))) = uint8(Uf)
	Ug = int32(*(*uint8)(unsafe.Add(a, uint32(du))))
	*(*uint8)(unsafe.Add(a, uint32(b7-4))) = uint8(Ug)
	Uh = int32(*(*uint8)(unsafe.Add(a, uint32(l7))))
	*(*uint8)(unsafe.Add(a, uint32(b7-5))) = uint8(Uh)
	xi = xg - l6
	if xi != 0 {
		du = du - xh
		b7 = b7 - 6
		xg = xi
		goto jy
	}
	goto j
jx:
	if O == 0 {
		goto j
	}
	l2 = 1
	l3 = hu + O - l2
	w4 = l3 + O<<(uint(l2)%32)
	if O != l2 {
		goto jz
	}
	l5 = l3
	hv = w4
jA:
	xd = int32(*(*uint8)(unsafe.Add(a, uint32(l5))))
	*(*uint8)(unsafe.Add(a, uint32(hv-1))) = uint8(xd)
	*(*uint8)(unsafe.Add(a, uint32(hv))) = uint8(xd)
	Ub = int32(*(*uint8)(unsafe.Add(a, uint32(l5))))
	*(*uint8)(unsafe.Add(a, uint32(hv-2))) = uint8(Ub)
	goto j
jz:
	fe = l3
	b6 = w4
	w5 = O & -2
jB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w6 = 1
	w7 = int32(*(*uint8)(unsafe.Add(a, uint32(fe))))
	*(*uint8)(unsafe.Add(a, uint32(b6-w6))) = uint8(w7)
	*(*uint8)(unsafe.Add(a, uint32(b6))) = uint8(w7)
	l4 = 2
	T9 = int32(*(*uint8)(unsafe.Add(a, uint32(fe))))
	*(*uint8)(unsafe.Add(a, uint32(b6-l4))) = uint8(T9)
	w8 = fe - w6
	w9 = int32(*(*uint8)(unsafe.Add(a, uint32(w8))))
	*(*uint8)(unsafe.Add(a, uint32(b6-4))) = uint8(w9)
	*(*uint8)(unsafe.Add(a, uint32(b6-3))) = uint8(w9)
	Ua = int32(*(*uint8)(unsafe.Add(a, uint32(w8))))
	*(*uint8)(unsafe.Add(a, uint32(b6-5))) = uint8(Ua)
	xa = b6 - 6
	xb = fe - l4
	xc = w5 - l4
	if xc != 0 {
		fe = xb
		b6 = xa
		w5 = xc
		goto jB
	}
	if O&1 == 0 {
		goto j
	}
	l5 = xb
	hv = xa
	goto jA
jv:
	if O == 0 {
		goto j
	}
	l8 = 1
	xj = O << (uint(l8) % 32)
	l9 = hu + xj - l8
	xk = l9 + xj
	if O != l8 {
		goto jC
	}
	mb = l9
	ff = xk
jD:
	Um = int32(*(*uint8)(unsafe.Add(a, uint32(mb))))
	*(*uint8)(unsafe.Add(a, uint32(ff))) = uint8(Um)
	xw = 1
	xx = mb - xw
	xy = int32(*(*uint8)(unsafe.Add(a, uint32(xx))))
	*(*uint8)(unsafe.Add(a, uint32(ff-2))) = uint8(xy)
	*(*uint8)(unsafe.Add(a, uint32(ff-xw))) = uint8(xy)
	Un = int32(*(*uint8)(unsafe.Add(a, uint32(xx))))
	*(*uint8)(unsafe.Add(a, uint32(ff-3))) = uint8(Un)
	goto j
jC:
	dv = l9
	bk = xk
	xl = O & -2
jE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Ui = int32(*(*uint8)(unsafe.Add(a, uint32(dv))))
	*(*uint8)(unsafe.Add(a, uint32(bk))) = uint8(Ui)
	ma = 2
	xm = 1
	xn = dv - xm
	xo = int32(*(*uint8)(unsafe.Add(a, uint32(xn))))
	*(*uint8)(unsafe.Add(a, uint32(bk-ma))) = uint8(xo)
	*(*uint8)(unsafe.Add(a, uint32(bk-xm))) = uint8(xo)
	xp = 3
	Uj = int32(*(*uint8)(unsafe.Add(a, uint32(xn))))
	*(*uint8)(unsafe.Add(a, uint32(bk-xp))) = uint8(Uj)
	xq = 4
	Uk = int32(*(*uint8)(unsafe.Add(a, uint32(dv-ma))))
	*(*uint8)(unsafe.Add(a, uint32(bk-xq))) = uint8(Uk)
	xr = dv - xp
	xs = int32(*(*uint8)(unsafe.Add(a, uint32(xr))))
	*(*uint8)(unsafe.Add(a, uint32(bk-6))) = uint8(xs)
	*(*uint8)(unsafe.Add(a, uint32(bk-5))) = uint8(xs)
	Ul = int32(*(*uint8)(unsafe.Add(a, uint32(xr))))
	*(*uint8)(unsafe.Add(a, uint32(bk-7))) = uint8(Ul)
	xt = bk - 8
	xu = dv - xq
	xv = xl - ma
	if xv != 0 {
		dv = xu
		bk = xt
		xl = xv
		goto jE
	}
	if O&1 == 0 {
		goto j
	}
	mb = xu
	ff = xt
	goto jD
fh:
	xJ = int32(uint32(mf)>>3) * O
	goto fi
jF:
	Wb = int32(*(*uint8)(unsafe.Add(a, uint32(d)+468)))
	*(*uint8)(unsafe.Add(a, uint32(hA))) = uint8(Wb)
	j = mv
	goto b
fm:
	VE = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if VE == 8 {
		goto jG
	}
	za = 0
	if dx != 0 {
		goto jH
	}
	zb = 1
jI:
	if zb == 0 {
		goto jc
	}
	if n == 0 {
		j = k
		goto b
	}
	zc = n
	aB = k
jJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	VR = int32(*(*uint8)(unsafe.Add(a, uint32(aB+7))))
	zd = 8
	mN = aB + zd
	VS = int32(*(*uint8)(unsafe.Add(a, uint32(mN))))
	dD = VR<<(uint(zd)%32) | VS
	if dD == 65535 {
		goto bt
	}
	if dD == 0 {
		goto jK
	}
	zh = aB + 2
	VW = int32(*(*uint8)(unsafe.Add(a, uint32(zh))))
	zi = aB + 1
	VX = int32(*(*uint8)(unsafe.Add(a, uint32(zi))))
	mO = 8
	mP = dD ^ 65535
	VY = int32(*(*uint16)(unsafe.Add(a, uint32(d)+462)))
	mQ = 32768
	zj = (VW|VX<<(uint(mO)%32))*dD + mP*VY + mQ
	dF = 16
	zk = int32(uint32(zj)>>(uint(dF)%32)) + zj
	VZ = int32(uint32(zk) >> (uint(dF) % 32))
	*(*uint8)(unsafe.Add(a, uint32(zh))) = uint8(VZ)
	mR = 24
	V0 = int32(uint32(zk) >> (uint(mR) % 32))
	*(*uint8)(unsafe.Add(a, uint32(zi))) = uint8(V0)
	zl = aB + 4
	V1 = int32(*(*uint8)(unsafe.Add(a, uint32(zl))))
	zm = aB + 3
	V2 = int32(*(*uint8)(unsafe.Add(a, uint32(zm))))
	V3 = int32(*(*uint16)(unsafe.Add(a, uint32(d)+464)))
	zn = (V1|V2<<(uint(mO)%32))*dD + mP*V3 + mQ
	zo = int32(uint32(zn)>>(uint(dF)%32)) + zn
	V4 = int32(uint32(zo) >> (uint(dF) % 32))
	*(*uint8)(unsafe.Add(a, uint32(zl))) = uint8(V4)
	V5 = int32(uint32(zo) >> (uint(mR) % 32))
	*(*uint8)(unsafe.Add(a, uint32(zm))) = uint8(V5)
	zp = aB + 6
	V6 = int32(*(*uint8)(unsafe.Add(a, uint32(zp))))
	zq = aB + 5
	V7 = int32(*(*uint8)(unsafe.Add(a, uint32(zq))))
	V8 = int32(*(*uint16)(unsafe.Add(a, uint32(d)+466)))
	zr = (V6|V7<<(uint(mO)%32))*dD + mP*V8 + mQ
	zs = int32(uint32(zr)>>(uint(dF)%32)) + zr
	V9 = int32(uint32(zs) >> (uint(dF) % 32))
	*(*uint8)(unsafe.Add(a, uint32(zp))) = uint8(V9)
	Wa = int32(uint32(zs) >> (uint(mR) % 32))
	*(*uint8)(unsafe.Add(a, uint32(zq))) = uint8(Wa)
bt:
	zt = zc - 1
	if zt != 0 {
		zc = zt
		aB = mN
		goto jJ
	}
	j = mN
	goto b
fl:
	Vs = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if Vs == 8 {
		goto jL
	}
	yT = 0
	if dx != 0 {
		goto jM
	}
	yU = 1
jN:
	if yU == 0 {
		goto i6
	}
	if n == 0 {
		j = k
		goto b
	}
	yV = n
	cI = k + 4
jO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Vw = int32(*(*uint8)(unsafe.Add(a, uint32(cI))))
	Vx = int32(*(*uint8)(unsafe.Add(a, uint32(cI-1))))
	hD = Vw | Vx<<8
	if hD == 65535 {
		goto bu
	}
	mH = cI - 3
	if hD == 0 {
		goto jP
	}
	Vz = int32(*(*uint16)(unsafe.Add(a, uint32(d)+468)))
	yX = cI - 2
	VA = int32(*(*uint8)(unsafe.Add(a, uint32(yX))))
	VB = int32(*(*uint8)(unsafe.Add(a, uint32(mH))))
	yY = Vz*(hD^65535) + hD*(VA|VB<<8) + 32768
	yZ = 16
	y0 = int32(uint32(yY)>>(uint(yZ)%32)) + yY
	VC = int32(uint32(y0) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(mH))) = uint8(VC)
	VD = int32(uint32(y0) >> (uint(yZ) % 32))
	*(*uint8)(unsafe.Add(a, uint32(yX))) = uint8(VD)
bu:
	y1 = yV - 1
	if y1 != 0 {
		yV = y1
		cI = cI + 4
		goto jO
	}
	j = k
	goto b
fk:
	U5 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if U5 == 8 {
		goto jQ
	}
	if aA == 0 {
		goto i1
	}
	if n == 0 {
		j = k
		goto b
	}
	Vh = int32(*(*uint16)(unsafe.Add(a, uint32(d)+586)))
	yu = n
	bm = k + 3
jR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	yv = 2
	yw = bm + yv
	yx = int32(*(*uint8)(unsafe.Add(a, uint32(yw))))
	yy = int32(*(*uint8)(unsafe.Add(a, uint32(bm+3))))
	yz = 1
	yA = int32(*(*uint8)(unsafe.Add(a, uint32(bm+yz))))
	mA = int32(*(*uint8)(unsafe.Add(a, uint32(bm))))
	mB = bm - yz
	yB = int32(*(*uint8)(unsafe.Add(a, uint32(mB))))
	mC = bm - yv
	yC = int32(*(*uint8)(unsafe.Add(a, uint32(mC))))
	if yB|yC<<8 != Vh {
		goto ak
	}
	Vi = int32(*(*uint16)(unsafe.Add(a, uint32(d)+588)))
	if Vi != mA<<8|yA {
		goto ak
	}
	Vj = int32(*(*uint16)(unsafe.Add(a, uint32(d)+590)))
	if Vj != yx<<8|yy {
		goto ak
	}
	yD = int32(*(*uint16)(unsafe.Add(a, uint32(d)+462)))
	*(*uint8)(unsafe.Add(a, uint32(mB))) = uint8(yD)
	mD = 8
	Vk = int32(uint32(yD) >> (uint(mD) % 32))
	*(*uint8)(unsafe.Add(a, uint32(mC))) = uint8(Vk)
	yE = int32(*(*uint16)(unsafe.Add(a, uint32(d)+464)))
	Vl = yE<<(uint(mD)%32) | int32(uint32(yE)>>(uint(mD)%32))
	*(*uint16)(unsafe.Add(a, uint32(bm))) = uint16(Vl)
	yH = d + 466
jS:
	yI = int32(*(*uint16)(unsafe.Add(a, uint32(yH))))
	yJ = 8
	Vr = yI<<(uint(yJ)%32) | int32(uint32(yI)>>(uint(yJ)%32))
	*(*uint16)(unsafe.Add(a, uint32(yw))) = uint16(Vr)
	yK = yu - 1
	if yK != 0 {
		yu = yK
		bm = bm + 6
		goto jR
	}
	j = mA
	goto b
fj:
	xK = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if base.I32_popcnt(xK) != 1 {
		j = k
		goto b
	}
	switch base.I32_ctz(xK) {
	case 0:
		goto jT
	case 1:
		goto jU
	case 2:
		goto jV
	case 3:
		goto jW
	case 4:
	default:
		j = k
		goto b
	}
	if aA != 0 {
		goto jX
	}
	if n == 0 {
		j = k
		goto b
	}
	mx = int32(*(*uint16)(unsafe.Add(a, uint32(d)+592)))
	if n != 1 {
		goto jY
	}
	hB = ah
jZ:
	U2 = int32(*(*uint8)(unsafe.Add(a, uint32(hB)+1)))
	U3 = int32(*(*uint8)(unsafe.Add(a, uint32(hB))))
	if mx != U2|U3<<8 {
		j = k
		goto b
	}
	yn = int32(*(*uint16)(unsafe.Add(a, uint32(d)+468)))
	yo = 8
	U4 = yn<<(uint(yo)%32) | int32(uint32(yn)>>(uint(yo)%32))
	*(*uint16)(unsafe.Add(a, uint32(hB))) = uint16(U4)
	j = k
	goto b
jW:
	if S == 0 {
		goto iT
	}
	if n == 0 {
		j = k
		goto b
	}
	mu = int32(*(*uint16)(unsafe.Add(a, uint32(d)+592)))
	if n != 1 {
		goto j0
	}
	hA = ah
	mv = k
j1:
	x8 = int32(*(*uint8)(unsafe.Add(a, uint32(hA))))
	if mu == x8 {
		goto jF
	}
	US = int32(*(*uint8)(unsafe.Add(a, uint32(x8+S))))
	*(*uint8)(unsafe.Add(a, uint32(hA))) = uint8(US)
	j = mv
	goto b
jV:
	if S == 0 {
		goto iN
	}
	if n == 0 {
		j = k
		goto b
	}
	UK = int32(*(*uint16)(unsafe.Add(a, uint32(d)+592)))
	mo = n
	mp = ah
	mq = 4
	xV = mo
	hy = mp
	cG = mq
j2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	xW = int32(*(*uint8)(unsafe.Add(a, uint32(hy))))
	mr = int32(uint32(xW)>>(uint(cG)%32)) & 15
	if UK == mr {
		goto j3
	}
	xX = 4
	UM = int32(*(*uint8)(unsafe.Add(a, uint32(mr+S+mr<<(uint(xX)%32)))))
	ms = int32(uint32(UM) >> (uint(xX) % 32))
j4:
	mt = 4
	UN = int32(int64(int32(base.Ui32(int32(3855))>>(uint(mt-cG)%32))&xW) | int64(ms<<(uint(cG)%32)))
	*(*uint8)(unsafe.Add(a, uint32(hy))) = uint8(UN)
	if cG != 0 {
		goto j5
	}
	xY = mt
j6:
	xZ = xV - 1
	if xZ != 0 {
		mo = xZ
		mp = hy + base.B2i32(cG == 0)
		mq = xY
		xV = mo
		hy = mp
		cG = mq
		goto j2
	}
	j = ms
	goto b
jU:
	if S == 0 {
		goto iH
	}
	if n == 0 {
		j = k
		goto b
	}
	UG = int32(*(*uint16)(unsafe.Add(a, uint32(d)+592)))
	mk = n
	ml = ah
	mm = 6
	xP = mk
	hx = ml
	cF = mm
j7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mn = int32(*(*uint8)(unsafe.Add(a, uint32(hx))))
	fg = int32(uint32(mn)>>(uint(cF)%32)) & 3
	if UG == fg {
		goto j8
	}
	xQ = 6
	UI = int32(*(*uint8)(unsafe.Add(a, uint32(S+fg<<2+fg<<4+fg<<(uint(xQ)%32)+fg))))
	xR = int32(uint32(UI) >> (uint(xQ) % 32))
j9:
	xS = 6
	UJ = int32(int64(int32(base.Ui32(int32(16191))>>(uint(xS-cF)%32))&mn) | int64(xR<<(uint(cF)%32)))
	*(*uint8)(unsafe.Add(a, uint32(hx))) = uint8(UJ)
	if cF != 0 {
		goto ka
	}
	xT = xS
kb:
	xU = xP - 1
	if xU != 0 {
		mk = xU
		ml = hx + base.B2i32(cF == 0)
		mm = xT
		xP = mk
		hx = ml
		cF = mm
		goto j7
	}
	j = mn
	goto b
jT:
	if n == 0 {
		j = k
		goto b
	}
	UD = int32(*(*uint16)(unsafe.Add(a, uint32(d)+592)))
	mh = n
	mi = ah
	mj = 7
	xL = mh
	hw = mi
	cE = mj
kc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	xM = int32(*(*uint8)(unsafe.Add(a, uint32(hw))))
	if UD == int32(uint32(xM)>>(uint(cE)%32))&1 {
		goto kd
	}
ke:
	if cE != 0 {
		goto kf
	}
	xN = 7
kg:
	xO = xL - 1
	if xO != 0 {
		mh = xO
		mi = hw + base.B2i32(cE == 0)
		mj = xN
		xL = mh
		hw = mi
		cE = mj
		goto kc
	}
	j = k
	goto b
kd:
	UE = int32(*(*uint16)(unsafe.Add(a, uint32(d)+468)))
	UF = int32(int64(int32(base.Ui32(int32(32639))>>(uint(7-cE)%32))&xM) | int64(UE<<(uint(cE)%32)))
	*(*uint8)(unsafe.Add(a, uint32(hw))) = uint8(UF)
	goto ke
kf:
	xN = cE - 1
	goto kg
j8:
	UH = int32(*(*uint16)(unsafe.Add(a, uint32(d)+468)))
	xR = UH
	goto j9
ka:
	xT = cF - 2
	goto kb
j3:
	UL = int32(*(*uint16)(unsafe.Add(a, uint32(d)+468)))
	ms = UL
	goto j4
j5:
	xY = cG - mt
	goto j6
j0:
	x0 = n & -2
	fh = ah
kh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x1 = int32(*(*uint8)(unsafe.Add(a, uint32(fh))))
	if x1 == mu {
		goto ki
	}
	UP = int32(*(*uint8)(unsafe.Add(a, uint32(x1+S))))
	x2 = UP
kj:
	*(*uint8)(unsafe.Add(a, uint32(fh))) = uint8(x2)
	x3 = fh + 1
	x4 = int32(*(*uint8)(unsafe.Add(a, uint32(x3))))
	if x4 != mu {
		goto kk
	}
	UR = int32(*(*uint8)(unsafe.Add(a, uint32(d)+468)))
	hz = UR
kl:
	*(*uint8)(unsafe.Add(a, uint32(x3))) = uint8(hz)
	x5 = 2
	x6 = fh + x5
	x7 = x0 - x5
	if x7 != 0 {
		x0 = x7
		fh = x6
		goto kh
	}
	if n&1 == 0 {
		j = hz
		goto b
	}
	hA = x6
	mv = hz
	goto j1
ki:
	UO = int32(*(*uint8)(unsafe.Add(a, uint32(d)+468)))
	x2 = UO
	goto kj
kk:
	UQ = int32(*(*uint8)(unsafe.Add(a, uint32(x4+S))))
	hz = UQ
	goto kl
jX:
	if n == 0 {
		j = k
		goto b
	}
	UT = int32(*(*uint16)(unsafe.Add(a, uint32(d)+592)))
	x9 = n
	fi = ah
km:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ya = int32(*(*uint8)(unsafe.Add(a, uint32(fi+1))))
	mw = int32(*(*uint8)(unsafe.Add(a, uint32(fi))))
	if UT != ya|mw<<8 {
		goto kn
	}
	yb = d + 468
ko:
	yc = int32(*(*uint16)(unsafe.Add(a, uint32(yb))))
	yd = 8
	UV = yc<<(uint(yd)%32) | int32(uint32(yc)>>(uint(yd)%32))
	*(*uint16)(unsafe.Add(a, uint32(fi))) = uint16(UV)
	ye = x9 - 1
	if ye != 0 {
		x9 = ye
		fi = fi + 2
		goto km
	}
	j = mw
	goto b
kn:
	UU = *(*int32)(unsafe.Add(a, uint32(aA+int32(uint32(ya)>>(uint(X)%32))<<2)))
	yb = UU + mw<<1
	goto ko
jY:
	yf = n & -2
	cH = k + 2
kp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	UW = int32(*(*uint8)(unsafe.Add(a, uint32(cH))))
	yg = cH - 1
	UX = int32(*(*uint8)(unsafe.Add(a, uint32(yg))))
	if mx == UW|UX<<8 {
		goto kq
	}
kr:
	UZ = int32(*(*uint8)(unsafe.Add(a, uint32(cH+2))))
	yi = cH + 1
	U0 = int32(*(*uint8)(unsafe.Add(a, uint32(yi))))
	if mx == UZ|U0<<8 {
		goto ks
	}
kt:
	yl = cH + 4
	ym = yf - 2
	if ym != 0 {
		yf = ym
		cH = yl
		goto kp
	}
	if n&1 == 0 {
		j = k
		goto b
	}
	hB = yl - 1
	goto jZ
kq:
	yh = int32(*(*uint16)(unsafe.Add(a, uint32(d)+468)))
	*(*uint8)(unsafe.Add(a, uint32(cH))) = uint8(yh)
	UY = int32(uint32(yh) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(yg))) = uint8(UY)
	goto kr
ks:
	yj = int32(*(*uint16)(unsafe.Add(a, uint32(d)+468)))
	yk = 8
	U1 = yj<<(uint(yk)%32) | int32(uint32(yj)>>(uint(yk)%32))
	*(*uint16)(unsafe.Add(a, uint32(yi))) = uint16(U1)
	goto kt
jQ:
	if S == 0 {
		goto iZ
	}
	if n == 0 {
		j = k
		goto b
	}
	U6 = int32(*(*uint16)(unsafe.Add(a, uint32(d)+586)))
	yp = n
	b9 = ah
ku:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	my = b9 + 1
	yq = int32(*(*uint8)(unsafe.Add(a, uint32(my))))
	mz = int32(*(*uint8)(unsafe.Add(a, uint32(b9))))
	if U6 != mz {
		goto al
	}
	U7 = int32(*(*uint16)(unsafe.Add(a, uint32(d)+588)))
	if U7 != yq {
		goto al
	}
	U8 = int32(*(*uint16)(unsafe.Add(a, uint32(d)+590)))
	yr = b9 + 2
	U9 = int32(*(*uint8)(unsafe.Add(a, uint32(yr))))
	if U8 != U9 {
		goto al
	}
	Va = int32(*(*uint8)(unsafe.Add(a, uint32(d)+462)))
	*(*uint8)(unsafe.Add(a, uint32(b9))) = uint8(Va)
	Vb = int32(*(*uint8)(unsafe.Add(a, uint32(d)+464)))
	*(*uint8)(unsafe.Add(a, uint32(my))) = uint8(Vb)
	Vc = int32(*(*uint8)(unsafe.Add(a, uint32(d)+466)))
	*(*uint8)(unsafe.Add(a, uint32(yr))) = uint8(Vc)
kv:
	yt = yp - 1
	if yt != 0 {
		yp = yt
		b9 = b9 + 3
		goto ku
	}
	j = mz
	goto b
al:
	Vd = int32(*(*uint8)(unsafe.Add(a, uint32(mz+S))))
	*(*uint8)(unsafe.Add(a, uint32(b9))) = uint8(Vd)
	Ve = int32(*(*uint8)(unsafe.Add(a, uint32(yq+S))))
	*(*uint8)(unsafe.Add(a, uint32(my))) = uint8(Ve)
	ys = b9 + 2
	Vf = int32(*(*uint8)(unsafe.Add(a, uint32(ys))))
	Vg = int32(*(*uint8)(unsafe.Add(a, uint32(S+Vf))))
	*(*uint8)(unsafe.Add(a, uint32(ys))) = uint8(Vg)
	goto kv
ak:
	mE = 2
	Vm = *(*int32)(unsafe.Add(a, uint32(aA+int32(uint32(yB)>>(uint(X)%32))<<(uint(mE)%32))))
	mF = 1
	yF = int32(*(*uint16)(unsafe.Add(a, uint32(Vm+yC<<(uint(mF)%32)))))
	*(*uint8)(unsafe.Add(a, uint32(mB))) = uint8(yF)
	mG = 8
	Vn = int32(uint32(yF) >> (uint(mG) % 32))
	*(*uint8)(unsafe.Add(a, uint32(mC))) = uint8(Vn)
	Vo = *(*int32)(unsafe.Add(a, uint32(aA+int32(uint32(yA)>>(uint(X)%32))<<(uint(mE)%32))))
	yG = int32(*(*uint16)(unsafe.Add(a, uint32(Vo+mA<<(uint(mF)%32)))))
	Vp = yG<<(uint(mG)%32) | int32(uint32(yG)>>(uint(mG)%32))
	*(*uint16)(unsafe.Add(a, uint32(bm))) = uint16(Vp)
	Vq = *(*int32)(unsafe.Add(a, uint32(aA+int32(uint32(yy)>>(uint(X)%32))<<(uint(mE)%32))))
	yH = Vq + yx<<(uint(mF)%32)
	goto jS
jL:
	yL = 0
	if S != 0 {
		goto kw
	}
	yM = 1
kx:
	if yM == 0 {
		goto i3
	}
	if n == 0 {
		j = k
		goto b
	}
	yN = n
	fj = ah
ky:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hC = int32(*(*uint8)(unsafe.Add(a, uint32(fj+1))))
	if hC != 255 {
		goto kz
	}
kA:
	yS = yN - 1
	if yS != 0 {
		yN = yS
		fj = fj + 2
		goto ky
	}
	j = k
	goto b
kw:
	yM = base.B2i32(dz == yL) | base.B2i32(dA == yL)
	goto kx
kz:
	if hC == 0 {
		goto kB
	}
	Vu = int32(*(*uint16)(unsafe.Add(a, uint32(d)+468)))
	Vv = int32(*(*uint8)(unsafe.Add(a, uint32(fj))))
	yO = Vu*(hC^255) + Vv*hC + 128
	yP = 65280
	yQ = 8
	yR = int32(uint32((int32(uint32(yO&yP)>>(uint(yQ)%32))+yO)&yP) >> (uint(yQ) % 32))
kC:
	*(*uint8)(unsafe.Add(a, uint32(fj))) = uint8(yR)
	goto kA
kB:
	Vt = int32(*(*uint8)(unsafe.Add(a, uint32(d)+468)))
	yR = Vt
	goto kC
jM:
	yU = base.B2i32(aA == yT) | base.B2i32(dy == yT)
	goto jN
jP:
	yW = int32(*(*uint16)(unsafe.Add(a, uint32(d)+468)))
	*(*uint8)(unsafe.Add(a, uint32(cI-2))) = uint8(yW)
	Vy = int32(uint32(yW) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(mH))) = uint8(Vy)
	goto bu
jG:
	y2 = 0
	if S != 0 {
		goto kD
	}
	y3 = 1
kE:
	if y3 == 0 {
		goto i9
	}
	if n == 0 {
		j = k
		goto b
	}
	y4 = n
	ca = k + 4
	mI = k
kF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(ca))))
	if dB == 255 {
		hF = mI
		goto bv
	}
	mJ = ca - 3
	if dB == 0 {
		goto kG
	}
	VI = int32(*(*uint8)(unsafe.Add(a, uint32(mJ))))
	hE = 255
	mK = dB ^ hE
	VJ = int32(*(*uint16)(unsafe.Add(a, uint32(d)+462)))
	mL = 128
	mM = VI*dB + mK*VJ + mL
	dC = 8
	VK = int32(uint32(int32(uint32(mM)>>(uint(dC)%32))&hE+mM) >> (uint(dC) % 32))
	*(*uint8)(unsafe.Add(a, uint32(mJ))) = uint8(VK)
	y5 = ca - 2
	VL = int32(*(*uint8)(unsafe.Add(a, uint32(y5))))
	VM = int32(*(*uint16)(unsafe.Add(a, uint32(d)+464)))
	y6 = VL*dB + VM*mK + mL
	VN = int32(uint32(int32(uint32(y6)>>(uint(dC)%32))&hE+y6) >> (uint(dC) % 32))
	*(*uint8)(unsafe.Add(a, uint32(y5))) = uint8(VN)
	y7 = ca - 1
	VO = int32(*(*uint8)(unsafe.Add(a, uint32(y7))))
	VP = int32(*(*uint16)(unsafe.Add(a, uint32(d)+466)))
	y8 = VO*dB + VP*mK + mL
	VQ = int32(uint32(int32(uint32(y8)>>(uint(dC)%32))&hE+y8) >> (uint(dC) % 32))
	*(*uint8)(unsafe.Add(a, uint32(y7))) = uint8(VQ)
	hF = mM
bv:
	y9 = y4 - 1
	if y9 != 0 {
		y4 = y9
		ca = ca + 4
		mI = hF
		goto kF
	}
	j = hF
	goto b
kD:
	y3 = base.B2i32(dz == y2) | base.B2i32(dA == y2)
	goto kE
kG:
	VF = int32(*(*uint8)(unsafe.Add(a, uint32(d)+462)))
	*(*uint8)(unsafe.Add(a, uint32(mJ))) = uint8(VF)
	VG = int32(*(*uint8)(unsafe.Add(a, uint32(d)+464)))
	*(*uint8)(unsafe.Add(a, uint32(ca-2))) = uint8(VG)
	VH = int32(*(*uint8)(unsafe.Add(a, uint32(d)+466)))
	*(*uint8)(unsafe.Add(a, uint32(ca-1))) = uint8(VH)
	hF = mI
	goto bv
jH:
	zb = base.B2i32(aA == za) | base.B2i32(dy == za)
	goto jI
jK:
	ze = int32(*(*uint16)(unsafe.Add(a, uint32(d)+462)))
	dE = 8
	VT = ze<<(uint(dE)%32) | int32(uint32(ze)>>(uint(dE)%32))
	*(*uint16)(unsafe.Add(a, uint32(aB+1))) = uint16(VT)
	zf = int32(*(*uint16)(unsafe.Add(a, uint32(d)+464)))
	zg = int32(*(*uint16)(unsafe.Add(a, uint32(d)+466)))
	VU = zg<<(uint(dE)%32) | int32(uint32(zg)>>(uint(dE)%32))
	*(*uint16)(unsafe.Add(a, uint32(aB+5))) = uint16(VU)
	VV = zf<<(uint(dE)%32) | int32(uint32(zf)>>(uint(dE)%32))
	*(*uint16)(unsafe.Add(a, uint32(aB+3))) = uint16(VV)
	goto bt
kH:
	zF = 2
	zG = T + zF
	Wu = int32(*(*uint8)(unsafe.Add(a, uint32(zG))))
	Wv = *(*int32)(unsafe.Add(a, uint32(dx+int32(uint32(Wu)>>(uint(X)%32))<<(uint(zF)%32))))
	zH = 1
	zI = T + zH
	Ww = int32(*(*uint8)(unsafe.Add(a, uint32(zI))))
	Wx = int32(*(*uint16)(unsafe.Add(a, uint32(Wv+Ww<<(uint(zH)%32)))))
	mT = dG ^ 65535
	Wy = int32(*(*uint16)(unsafe.Add(a, uint32(d)+472)))
	zJ = dG*Wx + mT*Wy + 32768
	zK = 16
	zL = int32(uint32(zJ)>>(uint(zK)%32)) + zJ
	zM = int32(uint32(zL) >> 24)
	zN = int32(uint32(zL) >> (uint(zK) % 32))
	if b8 == 0 {
		goto kI
	}
	zP = zM
	zQ = zN
kJ:
	*(*uint8)(unsafe.Add(a, uint32(zG))) = uint8(zQ)
	*(*uint8)(unsafe.Add(a, uint32(zI))) = uint8(zP)
	zR = T + 4
	WA = int32(*(*uint8)(unsafe.Add(a, uint32(zR))))
	WB = *(*int32)(unsafe.Add(a, uint32(dx+int32(uint32(WA)>>(uint(X)%32))<<2)))
	zS = T + 3
	WC = int32(*(*uint8)(unsafe.Add(a, uint32(zS))))
	WD = int32(*(*uint16)(unsafe.Add(a, uint32(WB+WC<<1))))
	WE = int32(*(*uint16)(unsafe.Add(a, uint32(d)+474)))
	zT = dG*WD + mT*WE + 32768
	zU = 16
	zV = int32(uint32(zT)>>(uint(zU)%32)) + zT
	zW = int32(uint32(zV) >> 24)
	zX = int32(uint32(zV) >> (uint(zU) % 32))
	if b8 == 0 {
		goto kK
	}
	zZ = zW
	z0 = zX
kL:
	*(*uint8)(unsafe.Add(a, uint32(zR))) = uint8(z0)
	*(*uint8)(unsafe.Add(a, uint32(zS))) = uint8(zZ)
	z1 = T + 6
	WG = int32(*(*uint8)(unsafe.Add(a, uint32(z1))))
	WH = *(*int32)(unsafe.Add(a, uint32(dx+int32(uint32(WG)>>(uint(X)%32))<<2)))
	z2 = T + 5
	WI = int32(*(*uint8)(unsafe.Add(a, uint32(z2))))
	WJ = int32(*(*uint16)(unsafe.Add(a, uint32(WH+WI<<1))))
	WK = int32(*(*uint16)(unsafe.Add(a, uint32(d)+476)))
	z3 = dG*WJ + mT*WK + 32768
	z4 = 16
	z5 = int32(uint32(z3)>>(uint(z4)%32)) + z3
	z6 = int32(uint32(z5) >> 24)
	z7 = int32(uint32(z5) >> (uint(z4) % 32))
	if b8 == 0 {
		goto kM
	}
	z9 = z6
	Aa = z7
kN:
	*(*uint8)(unsafe.Add(a, uint32(z1))) = uint8(Aa)
	*(*uint8)(unsafe.Add(a, uint32(z2))) = uint8(z9)
	goto bq
je:
	if dG != 65535 {
		goto kH
	}
	hG = 1
	zw = T + hG
	hH = 2
	Wf = int32(*(*uint8)(unsafe.Add(a, uint32(T+hH))))
	Wg = *(*int32)(unsafe.Add(a, uint32(aA+int32(uint32(Wf)>>(uint(X)%32))<<(uint(hH)%32))))
	Wh = int32(*(*uint8)(unsafe.Add(a, uint32(zw))))
	zx = int32(*(*uint16)(unsafe.Add(a, uint32(Wg+Wh<<(uint(hG)%32)))))
	dH = 8
	Wi = zx<<(uint(dH)%32) | int32(uint32(zx)>>(uint(dH)%32))
	*(*uint16)(unsafe.Add(a, uint32(zw))) = uint16(Wi)
	zy = T + 3
	Wj = int32(*(*uint8)(unsafe.Add(a, uint32(T+4))))
	Wk = *(*int32)(unsafe.Add(a, uint32(aA+int32(uint32(Wj)>>(uint(X)%32))<<(uint(hH)%32))))
	Wl = int32(*(*uint8)(unsafe.Add(a, uint32(zy))))
	zz = int32(*(*uint16)(unsafe.Add(a, uint32(Wk+Wl<<(uint(hG)%32)))))
	Wm = zz<<(uint(dH)%32) | int32(uint32(zz)>>(uint(dH)%32))
	*(*uint16)(unsafe.Add(a, uint32(zy))) = uint16(Wm)
	zA = T + 5
	Wn = int32(*(*uint8)(unsafe.Add(a, uint32(T+6))))
	Wo = *(*int32)(unsafe.Add(a, uint32(aA+int32(uint32(Wn)>>(uint(X)%32))<<(uint(hH)%32))))
	Wp = int32(*(*uint8)(unsafe.Add(a, uint32(zA))))
	zB = int32(*(*uint16)(unsafe.Add(a, uint32(Wo+Wp<<(uint(hG)%32)))))
	Wq = zB<<(uint(dH)%32) | int32(uint32(zB)>>(uint(dH)%32))
	*(*uint16)(unsafe.Add(a, uint32(zA))) = uint16(Wq)
	goto bq
kI:
	Wz = *(*int32)(unsafe.Add(a, uint32(dy+int32(uint32(zN&255)>>(uint(X)%32))<<2)))
	zO = int32(*(*uint16)(unsafe.Add(a, uint32(Wz+zM<<1))))
	zP = int32(uint32(zO) >> 8)
	zQ = zO
	goto kJ
kK:
	WF = *(*int32)(unsafe.Add(a, uint32(dy+int32(uint32(zX&255)>>(uint(X)%32))<<2)))
	zY = int32(*(*uint16)(unsafe.Add(a, uint32(WF+zW<<1))))
	zZ = int32(uint32(zY) >> 8)
	z0 = zY
	goto kL
kM:
	WL = *(*int32)(unsafe.Add(a, uint32(dy+int32(uint32(z7&255)>>(uint(X)%32))<<2)))
	z8 = int32(*(*uint16)(unsafe.Add(a, uint32(WL+z6<<1))))
	z9 = int32(uint32(z8) >> 8)
	Aa = z8
	goto kN
kO:
	WV = int32(*(*uint8)(unsafe.Add(a, uint32(fk))))
	WW = int32(*(*uint8)(unsafe.Add(a, uint32(dz+WV))))
	Af = 255
	hI = dJ ^ Af
	WX = int32(*(*uint16)(unsafe.Add(a, uint32(d)+472)))
	Ag = WW*dJ + hI*WX + 128
	Ah = 8
	Ai = int32(uint32(int32(uint32(Ag)>>(uint(Ah)%32))&Af+Ag) >> (uint(Ah) % 32))
	if b8 != 0 {
		goto kP
	}
	WY = int32(*(*uint8)(unsafe.Add(a, uint32(dA+Ai&255))))
	Aj = WY
kQ:
	*(*uint8)(unsafe.Add(a, uint32(fk))) = uint8(Aj)
	Ak = bn - 2
	WZ = int32(*(*uint8)(unsafe.Add(a, uint32(Ak))))
	W0 = int32(*(*uint8)(unsafe.Add(a, uint32(dz+WZ))))
	W1 = int32(*(*uint16)(unsafe.Add(a, uint32(d)+474)))
	Al = W0*dJ + W1*hI + 128
	Am = 8
	An = int32(uint32(int32(uint32(Al)>>(uint(Am)%32))&255+Al) >> (uint(Am) % 32))
	if b8 != 0 {
		goto kR
	}
	W2 = int32(*(*uint8)(unsafe.Add(a, uint32(dA+An&255))))
	Ao = W2
kS:
	*(*uint8)(unsafe.Add(a, uint32(Ak))) = uint8(Ao)
	Ap = bn - 1
	W3 = int32(*(*uint8)(unsafe.Add(a, uint32(Ap))))
	W4 = int32(*(*uint8)(unsafe.Add(a, uint32(dz+W3))))
	W5 = int32(*(*uint16)(unsafe.Add(a, uint32(d)+476)))
	Aq = dJ*W4 + W5*hI + 128
	Ar = 8
	As = int32(uint32(int32(uint32(Aq)>>(uint(Ar)%32))&255+Aq) >> (uint(Ar) % 32))
	if b8 != 0 {
		goto kT
	}
	W6 = int32(*(*uint8)(unsafe.Add(a, uint32(dA+As&255))))
	At = W6
kU:
	*(*uint8)(unsafe.Add(a, uint32(Ap))) = uint8(At)
	hJ = hI
	goto bp
jb:
	if dJ != 255 {
		goto kO
	}
	WM = int32(*(*uint8)(unsafe.Add(a, uint32(fk))))
	WN = int32(*(*uint8)(unsafe.Add(a, uint32(S+WM))))
	*(*uint8)(unsafe.Add(a, uint32(fk))) = uint8(WN)
	Ad = bn - 2
	WO = int32(*(*uint8)(unsafe.Add(a, uint32(Ad))))
	WP = int32(*(*uint8)(unsafe.Add(a, uint32(S+WO))))
	*(*uint8)(unsafe.Add(a, uint32(Ad))) = uint8(WP)
	Ae = bn - 1
	WQ = int32(*(*uint8)(unsafe.Add(a, uint32(Ae))))
	WR = int32(*(*uint8)(unsafe.Add(a, uint32(S+WQ))))
	*(*uint8)(unsafe.Add(a, uint32(Ae))) = uint8(WR)
	hJ = mU
	goto bp
kP:
	Aj = Ai
	goto kQ
kR:
	Ao = An
	goto kS
kT:
	At = As
	goto kU
kV:
	Ay = 2
	Az = cb - Ay
	Xe = int32(*(*uint8)(unsafe.Add(a, uint32(Az))))
	Xf = *(*int32)(unsafe.Add(a, uint32(dx+int32(uint32(Xe)>>(uint(X)%32))<<(uint(Ay)%32))))
	Xg = int32(*(*uint8)(unsafe.Add(a, uint32(fl))))
	Xh = int32(*(*uint16)(unsafe.Add(a, uint32(Xf+Xg<<1))))
	Xi = int32(*(*uint16)(unsafe.Add(a, uint32(d)+478)))
	AA = hK*Xh + Xi*(hK^65535) + 32768
	AB = 16
	mX = int32(uint32(AA)>>(uint(AB)%32)) + AA
	AC = int32(uint32(mX) >> (uint(AB) % 32))
	if b8 != 0 {
		goto kW
	}
	Xj = *(*int32)(unsafe.Add(a, uint32(dy+int32(uint32(AC&255)>>(uint(X)%32))<<2)))
	AD = int32(*(*uint16)(unsafe.Add(a, uint32(Xj+int32(uint32(mX)>>23)&510))))
	mY = AD
	AE = int32(uint32(AD) >> 8)
kX:
	*(*uint8)(unsafe.Add(a, uint32(Az))) = uint8(mY)
	*(*uint8)(unsafe.Add(a, uint32(fl))) = uint8(AE)
	mZ = mY
	goto bo
i8:
	if hK != 65535 {
		goto kV
	}
	Aw = 2
	Ax = cb - Aw
	W9 = int32(*(*uint8)(unsafe.Add(a, uint32(Ax))))
	Xa = *(*int32)(unsafe.Add(a, uint32(aA+int32(uint32(W9)>>(uint(X)%32))<<(uint(Aw)%32))))
	Xb = int32(*(*uint8)(unsafe.Add(a, uint32(fl))))
	mV = int32(*(*uint16)(unsafe.Add(a, uint32(Xa+Xb<<1))))
	*(*uint8)(unsafe.Add(a, uint32(Ax))) = uint8(mV)
	Xc = int32(uint32(mV) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(fl))) = uint8(Xc)
	mZ = mV
	goto bo
kW:
	mY = AC
	AE = int32(uint32(mX) >> 24)
	goto kX
kY:
	Xn = int32(*(*uint16)(unsafe.Add(a, uint32(d)+478)))
	Xo = int32(*(*uint8)(unsafe.Add(a, uint32(dK))))
	Xp = int32(*(*uint8)(unsafe.Add(a, uint32(dz+Xo))))
	AH = Xn*(hL^255) + Xp*hL + 128
	AI = 65280
	AJ = 8
	AK = int32(uint32((int32(uint32(AH&AI)>>(uint(AJ)%32))+AH)&AI) >> (uint(AJ) % 32))
	if b8 != 0 {
		hM = AK
		goto aj
	}
	Xq = int32(*(*uint8)(unsafe.Add(a, uint32(AK+dA))))
	hM = Xq
	goto aj
i5:
	if hL != 255 {
		goto kY
	}
	Xk = int32(*(*uint8)(unsafe.Add(a, uint32(dK))))
	Xl = int32(*(*uint8)(unsafe.Add(a, uint32(S+Xk))))
	hM = Xl
	goto aj
iU:
	cJ = k + 2
	AZ = n & -4
kZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A0 = cJ - 1
	XM = int32(*(*uint8)(unsafe.Add(a, uint32(A0))))
	if XM == fo {
		goto k0
	}
k1:
	XO = int32(*(*uint8)(unsafe.Add(a, uint32(cJ))))
	if XO == fo {
		goto k2
	}
k3:
	A1 = cJ + 1
	XQ = int32(*(*uint8)(unsafe.Add(a, uint32(A1))))
	if XQ == fo {
		goto k4
	}
k5:
	A2 = cJ + 2
	XS = int32(*(*uint8)(unsafe.Add(a, uint32(A2))))
	if XS == fo {
		goto k6
	}
k7:
	A3 = 4
	A4 = cJ + A3
	A5 = AZ - A3
	if A5 != 0 {
		cJ = A4
		AZ = A5
		goto kZ
	}
	if AY == 0 {
		j = k
		goto b
	}
	A6 = A4 - 1
	goto iV
k0:
	XN = int32(*(*uint8)(unsafe.Add(a, uint32(d)+468)))
	*(*uint8)(unsafe.Add(a, uint32(A0))) = uint8(XN)
	goto k1
k2:
	XP = int32(*(*uint8)(unsafe.Add(a, uint32(d)+468)))
	*(*uint8)(unsafe.Add(a, uint32(cJ))) = uint8(XP)
	goto k3
k4:
	XR = int32(*(*uint8)(unsafe.Add(a, uint32(d)+468)))
	*(*uint8)(unsafe.Add(a, uint32(A1))) = uint8(XR)
	goto k5
k6:
	XT = int32(*(*uint8)(unsafe.Add(a, uint32(d)+468)))
	*(*uint8)(unsafe.Add(a, uint32(A2))) = uint8(XT)
	goto k7
iX:
	XV = int32(*(*uint8)(unsafe.Add(a, uint32(d)+468)))
	*(*uint8)(unsafe.Add(a, uint32(hO))) = uint8(XV)
	goto iY
iP:
	XX = int32(*(*uint16)(unsafe.Add(a, uint32(d)+468)))
	XY = int32(int64(int32(base.Ui32(int32(3855))>>(uint(4-cK)%32))&Bb) | int64(XX<<(uint(cK)%32)))
	*(*uint8)(unsafe.Add(a, uint32(hP))) = uint8(XY)
	goto iQ
iR:
	Bd = cK - Bc
	goto iS
iJ:
	X0 = int32(*(*uint16)(unsafe.Add(a, uint32(d)+468)))
	X1 = int32(int64(int32(base.Ui32(int32(16191))>>(uint(6-cL)%32))&Bg) | int64(X0<<(uint(cL)%32)))
	*(*uint8)(unsafe.Add(a, uint32(hQ))) = uint8(X1)
	goto iK
iL:
	Bh = cL - 2
	goto iM
fn:
	X2 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+439)))
	Bl = X2
	goto fo
fp:
	Bm = base.B2i32(uint32(cM) <= 8)
	goto fq
fr:
	if base.B2i32(h == 0)|base.B2i32(cM != 2) != 0 {
		goto k8
	}
	hV = aD
	Ce = 0
k9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ft = int32(*(*uint8)(unsafe.Add(a, uint32(hV))))
	Cf = 48
	hW = ft & Cf
	cS = 2
	dN = 4
	Zp = int32(*(*uint8)(unsafe.Add(a, uint32(v+hW<<(uint(cS)%32)+int32(uint32(hW)>>(uint(cS)%32))+int32(uint32(hW)>>(uint(dN)%32))+hW))))
	Cg = 192
	nb = ft & Cg
	nc = 6
	Zq = int32(*(*uint8)(unsafe.Add(a, uint32(v+int32(uint32(nb)>>(uint(cS)%32))+int32(uint32(nb)>>(uint(dN)%32))+int32(uint32(ft)>>(uint(nc)%32))+nb))))
	Ch = 12
	hX = ft & Ch
	Zr = int32(*(*uint8)(unsafe.Add(a, uint32(v+hX<<(uint(dN)%32)+hX<<(uint(cS)%32)+int32(uint32(hX)>>(uint(cS)%32))+hX))))
	hY = ft & 3
	Zs = int32(*(*uint8)(unsafe.Add(a, uint32(v+hY<<(uint(nc)%32)+hY<<(uint(dN)%32)+hY<<(uint(cS)%32)+hY))))
	Zt = int32(uint32(Zp)>>(uint(cS)%32))&Cf | Zq&Cg | int32(uint32(Zr)>>(uint(dN)%32))&Ch | int32(uint32(Zs)>>(uint(nc)%32))
	*(*uint8)(unsafe.Add(a, uint32(hV))) = uint8(Zt)
	Ci = Ce + dN
	if uint32(Ci) < uint32(h) {
		hV = hV + 1
		Ce = Ci
		goto k9
	}
	Zu = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	Cj = Zu
la:
	switch Cj&255 - 4 {
	case 0:
		goto lb
	default:
		A = h
		goto c
	case 4:
		goto lc
	case 12:
		goto ld
	}
ft:
	if cM != 8 {
		goto le
	}
	if h == 0 {
		A = h
		goto c
	}
	B2 = 3
	B3 = h & B2
	if uint32(B2) <= uint32(h-1) {
		goto lf
	}
	Cb = aD
lg:
	hU = Cb
	Cc = B3
lh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Zn = int32(*(*uint8)(unsafe.Add(a, uint32(hU))))
	Zo = int32(*(*uint8)(unsafe.Add(a, uint32(v+Zn))))
	*(*uint8)(unsafe.Add(a, uint32(hU))) = uint8(Zo)
	Cd = Cc - 1
	if Cd != 0 {
		hU = hU + 2
		Cc = Cd
		goto lh
	}
	A = h
	goto c
fu:
	if cM != 8 {
		goto li
	}
	if h == 0 {
		A = h
		goto c
	}
	if h != 1 {
		goto lj
	}
	cP = aD
lk:
	YX = int32(*(*uint8)(unsafe.Add(a, uint32(cP))))
	YY = int32(*(*uint8)(unsafe.Add(a, uint32(v+YX))))
	*(*uint8)(unsafe.Add(a, uint32(cP))) = uint8(YY)
	YZ = int32(*(*uint8)(unsafe.Add(a, uint32(cP)+1)))
	Y0 = int32(*(*uint8)(unsafe.Add(a, uint32(v+YZ))))
	*(*uint8)(unsafe.Add(a, uint32(cP)+1)) = uint8(Y0)
	Y1 = int32(*(*uint8)(unsafe.Add(a, uint32(cP)+2)))
	Y2 = int32(*(*uint8)(unsafe.Add(a, uint32(v+Y1))))
	*(*uint8)(unsafe.Add(a, uint32(cP)+2)) = uint8(Y2)
	A = h
	goto c
fs:
	if cM != 8 {
		goto ll
	}
	if h == 0 {
		A = h
		goto c
	}
	if h != 1 {
		goto lm
	}
	cN = aD
ln:
	Yt = int32(*(*uint8)(unsafe.Add(a, uint32(cN))))
	Yu = int32(*(*uint8)(unsafe.Add(a, uint32(v+Yt))))
	*(*uint8)(unsafe.Add(a, uint32(cN))) = uint8(Yu)
	Yv = int32(*(*uint8)(unsafe.Add(a, uint32(cN)+1)))
	Yw = int32(*(*uint8)(unsafe.Add(a, uint32(v+Yv))))
	*(*uint8)(unsafe.Add(a, uint32(cN)+1)) = uint8(Yw)
	Yx = int32(*(*uint8)(unsafe.Add(a, uint32(cN)+2)))
	Yy = int32(*(*uint8)(unsafe.Add(a, uint32(v+Yx))))
	*(*uint8)(unsafe.Add(a, uint32(cN)+2)) = uint8(Yy)
	A = h
	goto c
ll:
	if h == 0 {
		A = h
		goto c
	}
	cc = fp + 6
	Bo = h
lo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Bp = cc - 5
	X5 = int32(*(*uint8)(unsafe.Add(a, uint32(cc-4))))
	hR = 2
	X6 = *(*int32)(unsafe.Add(a, uint32(ak+int32(uint32(X5)>>(uint(aC)%32))<<(uint(hR)%32))))
	X7 = int32(*(*uint8)(unsafe.Add(a, uint32(Bp))))
	fq = 1
	Bq = int32(*(*uint16)(unsafe.Add(a, uint32(X6+X7<<(uint(fq)%32)))))
	dM = 8
	X8 = Bq<<(uint(dM)%32) | int32(uint32(Bq)>>(uint(dM)%32))
	*(*uint16)(unsafe.Add(a, uint32(Bp))) = uint16(X8)
	Br = cc - 3
	X9 = int32(*(*uint8)(unsafe.Add(a, uint32(cc-hR))))
	Ya = *(*int32)(unsafe.Add(a, uint32(ak+int32(uint32(X9)>>(uint(aC)%32))<<(uint(hR)%32))))
	Yb = int32(*(*uint8)(unsafe.Add(a, uint32(Br))))
	Bs = int32(*(*uint16)(unsafe.Add(a, uint32(Ya+Yb<<(uint(fq)%32)))))
	Yc = Bs<<(uint(dM)%32) | int32(uint32(Bs)>>(uint(dM)%32))
	*(*uint16)(unsafe.Add(a, uint32(Br))) = uint16(Yc)
	Bt = cc - fq
	Yd = int32(*(*uint8)(unsafe.Add(a, uint32(cc))))
	Ye = *(*int32)(unsafe.Add(a, uint32(ak+int32(uint32(Yd)>>(uint(aC)%32))<<(uint(hR)%32))))
	Yf = int32(*(*uint8)(unsafe.Add(a, uint32(Bt))))
	Bu = int32(*(*uint16)(unsafe.Add(a, uint32(Ye+Yf<<(uint(fq)%32)))))
	Yg = Bu<<(uint(dM)%32) | int32(uint32(Bu)>>(uint(dM)%32))
	*(*uint16)(unsafe.Add(a, uint32(Bt))) = uint16(Yg)
	m7 = Bo - fq
	if m7 != 0 {
		cc = cc + 6
		Bo = m7
		goto lo
	}
	A = m7
	goto c
lm:
	bF = aD
	Bv = h & -2
lp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Yh = int32(*(*uint8)(unsafe.Add(a, uint32(bF))))
	Yi = int32(*(*uint8)(unsafe.Add(a, uint32(v+Yh))))
	*(*uint8)(unsafe.Add(a, uint32(bF))) = uint8(Yi)
	Bw = bF + 1
	Yj = int32(*(*uint8)(unsafe.Add(a, uint32(Bw))))
	Yk = int32(*(*uint8)(unsafe.Add(a, uint32(v+Yj))))
	*(*uint8)(unsafe.Add(a, uint32(Bw))) = uint8(Yk)
	Bx = 2
	By = bF + Bx
	Yl = int32(*(*uint8)(unsafe.Add(a, uint32(By))))
	Ym = int32(*(*uint8)(unsafe.Add(a, uint32(v+Yl))))
	*(*uint8)(unsafe.Add(a, uint32(By))) = uint8(Ym)
	Bz = bF + 3
	Yn = int32(*(*uint8)(unsafe.Add(a, uint32(Bz))))
	Yo = int32(*(*uint8)(unsafe.Add(a, uint32(v+Yn))))
	*(*uint8)(unsafe.Add(a, uint32(Bz))) = uint8(Yo)
	BA = bF + 4
	Yp = int32(*(*uint8)(unsafe.Add(a, uint32(BA))))
	Yq = int32(*(*uint8)(unsafe.Add(a, uint32(v+Yp))))
	*(*uint8)(unsafe.Add(a, uint32(BA))) = uint8(Yq)
	BB = bF + 5
	Yr = int32(*(*uint8)(unsafe.Add(a, uint32(BB))))
	Ys = int32(*(*uint8)(unsafe.Add(a, uint32(v+Yr))))
	*(*uint8)(unsafe.Add(a, uint32(BB))) = uint8(Ys)
	BC = bF + 6
	BD = Bv - Bx
	if BD != 0 {
		bF = BC
		Bv = BD
		goto lp
	}
	if h&1 == 0 {
		A = h
		goto c
	}
	cN = BC
	goto ln
li:
	if h == 0 {
		A = h
		goto c
	}
	cd = fp + 6
	BE = h
lq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	BF = cd - 5
	Yz = int32(*(*uint8)(unsafe.Add(a, uint32(cd-4))))
	hS = 2
	YA = *(*int32)(unsafe.Add(a, uint32(ak+int32(uint32(Yz)>>(uint(aC)%32))<<(uint(hS)%32))))
	YB = int32(*(*uint8)(unsafe.Add(a, uint32(BF))))
	fr = 1
	BG = int32(*(*uint16)(unsafe.Add(a, uint32(YA+YB<<(uint(fr)%32)))))
	cO = 8
	YC = BG<<(uint(cO)%32) | int32(uint32(BG)>>(uint(cO)%32))
	*(*uint16)(unsafe.Add(a, uint32(BF))) = uint16(YC)
	BH = cd - 3
	YD = int32(*(*uint8)(unsafe.Add(a, uint32(cd-hS))))
	YE = *(*int32)(unsafe.Add(a, uint32(ak+int32(uint32(YD)>>(uint(aC)%32))<<(uint(hS)%32))))
	YF = int32(*(*uint8)(unsafe.Add(a, uint32(BH))))
	BI = int32(*(*uint16)(unsafe.Add(a, uint32(YE+YF<<(uint(fr)%32)))))
	YG = BI<<(uint(cO)%32) | int32(uint32(BI)>>(uint(cO)%32))
	*(*uint16)(unsafe.Add(a, uint32(BH))) = uint16(YG)
	BJ = cd - fr
	YH = int32(*(*uint8)(unsafe.Add(a, uint32(cd))))
	YI = *(*int32)(unsafe.Add(a, uint32(ak+int32(uint32(YH)>>(uint(aC)%32))<<(uint(hS)%32))))
	YJ = int32(*(*uint8)(unsafe.Add(a, uint32(BJ))))
	BK = int32(*(*uint16)(unsafe.Add(a, uint32(YI+YJ<<(uint(fr)%32)))))
	YK = BK<<(uint(cO)%32) | int32(uint32(BK)>>(uint(cO)%32))
	*(*uint16)(unsafe.Add(a, uint32(BJ))) = uint16(YK)
	m8 = BE - fr
	if m8 != 0 {
		cd = cd + cO
		BE = m8
		goto lq
	}
	A = m8
	goto c
lj:
	bG = aD
	BL = h & -2
lr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	YL = int32(*(*uint8)(unsafe.Add(a, uint32(bG))))
	YM = int32(*(*uint8)(unsafe.Add(a, uint32(v+YL))))
	*(*uint8)(unsafe.Add(a, uint32(bG))) = uint8(YM)
	BM = bG + 1
	YN = int32(*(*uint8)(unsafe.Add(a, uint32(BM))))
	YO = int32(*(*uint8)(unsafe.Add(a, uint32(v+YN))))
	*(*uint8)(unsafe.Add(a, uint32(BM))) = uint8(YO)
	BN = 2
	BO = bG + BN
	YP = int32(*(*uint8)(unsafe.Add(a, uint32(BO))))
	YQ = int32(*(*uint8)(unsafe.Add(a, uint32(v+YP))))
	*(*uint8)(unsafe.Add(a, uint32(BO))) = uint8(YQ)
	BP = bG + 4
	YR = int32(*(*uint8)(unsafe.Add(a, uint32(BP))))
	YS = int32(*(*uint8)(unsafe.Add(a, uint32(v+YR))))
	*(*uint8)(unsafe.Add(a, uint32(BP))) = uint8(YS)
	BQ = bG + 5
	YT = int32(*(*uint8)(unsafe.Add(a, uint32(BQ))))
	YU = int32(*(*uint8)(unsafe.Add(a, uint32(v+YT))))
	*(*uint8)(unsafe.Add(a, uint32(BQ))) = uint8(YU)
	BR = bG + 6
	YV = int32(*(*uint8)(unsafe.Add(a, uint32(BR))))
	YW = int32(*(*uint8)(unsafe.Add(a, uint32(v+YV))))
	*(*uint8)(unsafe.Add(a, uint32(BR))) = uint8(YW)
	BS = bG + 8
	BT = BL - BN
	if BT != 0 {
		bG = BS
		BL = BT
		goto lr
	}
	if h&1 == 0 {
		A = h
		goto c
	}
	cP = BS
	goto lk
le:
	if h == 0 {
		A = h
		goto c
	}
	if h != 1 {
		goto ls
	}
	hT = aD
lt:
	Zb = int32(*(*uint8)(unsafe.Add(a, uint32(hT)+1)))
	Zc = *(*int32)(unsafe.Add(a, uint32(ak+int32(uint32(Zb)>>(uint(aC)%32))<<2)))
	Zd = int32(*(*uint8)(unsafe.Add(a, uint32(hT))))
	B0 = int32(*(*uint16)(unsafe.Add(a, uint32(Zc+Zd<<1))))
	B1 = 8
	Ze = B0<<(uint(B1)%32) | int32(uint32(B0)>>(uint(B1)%32))
	*(*uint16)(unsafe.Add(a, uint32(hT))) = uint16(Ze)
	A = h
	goto c
ls:
	cQ = fp + 5
	BU = h & -2
lu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	BV = cQ - 4
	Y3 = int32(*(*uint8)(unsafe.Add(a, uint32(cQ-3))))
	m9 = 2
	Y4 = *(*int32)(unsafe.Add(a, uint32(ak+int32(uint32(Y3)>>(uint(aC)%32))<<(uint(m9)%32))))
	Y5 = int32(*(*uint8)(unsafe.Add(a, uint32(BV))))
	na = 1
	BW = int32(*(*uint16)(unsafe.Add(a, uint32(Y4+Y5<<(uint(na)%32)))))
	fs = 8
	Y6 = BW<<(uint(fs)%32) | int32(uint32(BW)>>(uint(fs)%32))
	*(*uint16)(unsafe.Add(a, uint32(BV))) = uint16(Y6)
	Y7 = int32(*(*uint8)(unsafe.Add(a, uint32(cQ+na))))
	Y8 = *(*int32)(unsafe.Add(a, uint32(ak+int32(uint32(Y7)>>(uint(aC)%32))<<(uint(m9)%32))))
	Y9 = int32(*(*uint8)(unsafe.Add(a, uint32(cQ))))
	BX = int32(*(*uint16)(unsafe.Add(a, uint32(Y8+Y9<<(uint(na)%32)))))
	Za = BX<<(uint(fs)%32) | int32(uint32(BX)>>(uint(fs)%32))
	*(*uint16)(unsafe.Add(a, uint32(cQ))) = uint16(Za)
	BY = cQ + fs
	BZ = BU - m9
	if BZ != 0 {
		cQ = BY
		BU = BZ
		goto lu
	}
	if h&1 == 0 {
		A = h
		goto c
	}
	hT = BY - 4
	goto lt
lf:
	cR = aD
	B4 = h & -4
lv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Zf = int32(*(*uint8)(unsafe.Add(a, uint32(cR))))
	Zg = int32(*(*uint8)(unsafe.Add(a, uint32(v+Zf))))
	*(*uint8)(unsafe.Add(a, uint32(cR))) = uint8(Zg)
	B5 = cR + 2
	Zh = int32(*(*uint8)(unsafe.Add(a, uint32(B5))))
	Zi = int32(*(*uint8)(unsafe.Add(a, uint32(v+Zh))))
	*(*uint8)(unsafe.Add(a, uint32(B5))) = uint8(Zi)
	B6 = 4
	B7 = cR + B6
	Zj = int32(*(*uint8)(unsafe.Add(a, uint32(B7))))
	Zk = int32(*(*uint8)(unsafe.Add(a, uint32(v+Zj))))
	*(*uint8)(unsafe.Add(a, uint32(B7))) = uint8(Zk)
	B8 = cR + 6
	Zl = int32(*(*uint8)(unsafe.Add(a, uint32(B8))))
	Zm = int32(*(*uint8)(unsafe.Add(a, uint32(v+Zl))))
	*(*uint8)(unsafe.Add(a, uint32(B8))) = uint8(Zm)
	B9 = cR + 8
	Ca = B4 - B6
	if Ca != 0 {
		cR = B9
		B4 = Ca
		goto lv
	}
	if B3 == 0 {
		A = h
		goto c
	}
	Cb = B9
	goto lg
lb:
	if h == 0 {
		A = h
		goto c
	}
	h4 = aD
	CG = 0
lw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nd = int32(*(*uint8)(unsafe.Add(a, uint32(h4))))
	CH = nd & 15
	ne = 4
	ZR = int32(*(*uint8)(unsafe.Add(a, uint32(v+CH<<(uint(ne)%32)+CH))))
	CI = 240
	ZS = int32(*(*uint8)(unsafe.Add(a, uint32(v+nd&CI+int32(uint32(nd)>>(uint(ne)%32))))))
	ZT = int32(uint32(ZR)>>(uint(ne)%32)) | ZS&CI
	*(*uint8)(unsafe.Add(a, uint32(h4))) = uint8(ZT)
	CJ = CG + 2
	if uint32(CJ) < uint32(h) {
		h4 = h4 + 1
		CG = CJ
		goto lw
	}
	A = h
	goto c
lc:
	if h == 0 {
		A = h
		goto c
	}
	Ct = 3
	Cu = h & Ct
	if uint32(Ct) <= uint32(h-1) {
		goto lx
	}
	CC = aD
ly:
	h3 = CC
	CD = Cu
lz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ZP = int32(*(*uint8)(unsafe.Add(a, uint32(h3))))
	ZQ = int32(*(*uint8)(unsafe.Add(a, uint32(v+ZP))))
	*(*uint8)(unsafe.Add(a, uint32(h3))) = uint8(ZQ)
	CE = 1
	CF = CD - CE
	if CF != 0 {
		h3 = h3 + CE
		CD = CF
		goto lz
	}
	A = h
	goto c
ld:
	if h == 0 {
		A = h
		goto c
	}
	if h != 1 {
		goto lA
	}
	h2 = aD
lB:
	ZD = int32(*(*uint8)(unsafe.Add(a, uint32(h2)+1)))
	ZE = *(*int32)(unsafe.Add(a, uint32(ak+int32(uint32(ZD)>>(uint(aC)%32))<<2)))
	ZF = int32(*(*uint8)(unsafe.Add(a, uint32(h2))))
	Cr = int32(*(*uint16)(unsafe.Add(a, uint32(ZE+ZF<<1))))
	Cs = 8
	ZG = Cr<<(uint(Cs)%32) | int32(uint32(Cr)>>(uint(Cs)%32))
	*(*uint16)(unsafe.Add(a, uint32(h2))) = uint16(ZG)
	A = h
	goto c
k8:
	Cj = cM
	goto la
lA:
	dO = fp + 2
	Ck = h & -2
lC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hZ = 1
	Cl = dO - hZ
	Zv = int32(*(*uint8)(unsafe.Add(a, uint32(dO))))
	h0 = 2
	Zw = *(*int32)(unsafe.Add(a, uint32(ak+int32(uint32(Zv)>>(uint(aC)%32))<<(uint(h0)%32))))
	Zx = int32(*(*uint8)(unsafe.Add(a, uint32(Cl))))
	Cm = int32(*(*uint16)(unsafe.Add(a, uint32(Zw+Zx<<(uint(hZ)%32)))))
	h1 = 8
	Zy = Cm<<(uint(h1)%32) | int32(uint32(Cm)>>(uint(h1)%32))
	*(*uint16)(unsafe.Add(a, uint32(Cl))) = uint16(Zy)
	Cn = dO + hZ
	Zz = int32(*(*uint8)(unsafe.Add(a, uint32(dO+h0))))
	ZA = *(*int32)(unsafe.Add(a, uint32(ak+int32(uint32(Zz)>>(uint(aC)%32))<<(uint(h0)%32))))
	ZB = int32(*(*uint8)(unsafe.Add(a, uint32(Cn))))
	Co = int32(*(*uint16)(unsafe.Add(a, uint32(ZA+ZB<<(uint(hZ)%32)))))
	ZC = Co<<(uint(h1)%32) | int32(uint32(Co)>>(uint(h1)%32))
	*(*uint16)(unsafe.Add(a, uint32(Cn))) = uint16(ZC)
	Cp = dO + 4
	Cq = Ck - h0
	if Cq != 0 {
		dO = Cp
		Ck = Cq
		goto lC
	}
	if h&1 == 0 {
		A = h
		goto c
	}
	h2 = Cp - 1
	goto lB
lx:
	cT = aD
	Cv = h & -4
lD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ZH = int32(*(*uint8)(unsafe.Add(a, uint32(cT))))
	ZI = int32(*(*uint8)(unsafe.Add(a, uint32(v+ZH))))
	*(*uint8)(unsafe.Add(a, uint32(cT))) = uint8(ZI)
	Cw = cT + 1
	ZJ = int32(*(*uint8)(unsafe.Add(a, uint32(Cw))))
	ZK = int32(*(*uint8)(unsafe.Add(a, uint32(v+ZJ))))
	*(*uint8)(unsafe.Add(a, uint32(Cw))) = uint8(ZK)
	Cx = cT + 2
	ZL = int32(*(*uint8)(unsafe.Add(a, uint32(Cx))))
	ZM = int32(*(*uint8)(unsafe.Add(a, uint32(v+ZL))))
	*(*uint8)(unsafe.Add(a, uint32(Cx))) = uint8(ZM)
	Cy = cT + 3
	ZN = int32(*(*uint8)(unsafe.Add(a, uint32(Cy))))
	ZO = int32(*(*uint8)(unsafe.Add(a, uint32(v+ZN))))
	*(*uint8)(unsafe.Add(a, uint32(Cy))) = uint8(ZO)
	Cz = 4
	CA = cT + Cz
	CB = Cv - Cz
	if CB != 0 {
		cT = CA
		Cv = CB
		goto lD
	}
	if Cu == 0 {
		A = h
		goto c
	}
	CC = CA
	goto ly
fv:
	bH = *(*int32)(unsafe.Add(a, uint32(d)+396))
	CL = bH + 1
	ng = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dP = CL + ng
	ZV = int32(*(*uint8)(unsafe.Add(a, uint32(e)+10)))
	switch ZV - 2 {
	case 0:
		goto lE
	default:
	case 2:
		goto lF
	}
am:
	aaf = *(*int32)(unsafe.Add(a, uint32(d)+224))
	nj = aaf
	goto a2
Q:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = h8 - CL
	goto am
lF:
	Z2 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	switch Z2 - 8 {
	case 0:
		goto lG
	default:
		goto am
	case 8:
		goto lH
	}
lE:
	CM = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	switch CM - 8 {
	case 0:
		goto lI
	default:
		goto am
	case 8:
		goto lJ
	}
R:
	ZZ = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+10)) = uint8(ZZ)
	*(*uint8)(unsafe.Add(a, uint32(e)+11)) = uint8(CM)
	Z0 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if Z0 != 4 {
		h8 = fu
		goto Q
	}
	Z1 = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(Z1)
	h8 = fu
	goto Q
lJ:
	CR = bH + 3
	CS = bH + 5
	if uint32(dP) <= uint32(CS) {
		fu = CR
		goto R
	}
	h5 = CS
	h6 = CR
lK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ZX = int32(*(*uint8)(unsafe.Add(a, uint32(h5))))
	*(*uint8)(unsafe.Add(a, uint32(h6))) = uint8(ZX)
	CT = 1
	ZY = int32(*(*uint8)(unsafe.Add(a, uint32(h5+CT))))
	*(*uint8)(unsafe.Add(a, uint32(h6+CT))) = uint8(ZY)
	CU = h6 + 2
	CV = h5 + 4
	if uint32(CV) < uint32(dP) {
		h5 = CV
		h6 = CU
		goto lK
	}
	fu = CU
	goto R
lI:
	CN = bH + 2
	CO = bH + 3
	if uint32(dP) <= uint32(CO) {
		fu = CN
		goto R
	}
	nh = CO
	ni = CN
lL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ZW = int32(*(*uint8)(unsafe.Add(a, uint32(nh))))
	*(*uint8)(unsafe.Add(a, uint32(ni))) = uint8(ZW)
	CP = ni + 1
	CQ = nh + 2
	if uint32(CQ) < uint32(dP) {
		nh = CQ
		ni = CP
		goto lL
	}
	fu = CP
	goto R
S:
	aac = 3
	*(*uint8)(unsafe.Add(a, uint32(e)+10)) = uint8(aac)
	*(*uint8)(unsafe.Add(a, uint32(e)+11)) = uint8(h7)
	aad = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if aad != 6 {
		h8 = fx
		goto Q
	}
	aae = 2
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(aae)
	h8 = fx
	goto Q
lH:
	C2 = bH + 7
	C3 = 48
	if uint32(ng) <= 8 {
		fx = C2
		h7 = C3
		goto S
	}
	ce = bH + 9
	cf = C2
lM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Z6 = int32(*(*uint8)(unsafe.Add(a, uint32(ce))))
	*(*uint8)(unsafe.Add(a, uint32(cf))) = uint8(Z6)
	C4 = 1
	Z7 = int32(*(*uint8)(unsafe.Add(a, uint32(ce+C4))))
	*(*uint8)(unsafe.Add(a, uint32(cf+C4))) = uint8(Z7)
	C5 = 2
	Z8 = int32(*(*uint8)(unsafe.Add(a, uint32(ce+C5))))
	*(*uint8)(unsafe.Add(a, uint32(cf+C5))) = uint8(Z8)
	C6 = 3
	Z9 = int32(*(*uint8)(unsafe.Add(a, uint32(ce+C6))))
	*(*uint8)(unsafe.Add(a, uint32(cf+C6))) = uint8(Z9)
	C7 = 4
	aaa = int32(*(*uint8)(unsafe.Add(a, uint32(ce+C7))))
	*(*uint8)(unsafe.Add(a, uint32(cf+C7))) = uint8(aaa)
	C8 = 5
	aab = int32(*(*uint8)(unsafe.Add(a, uint32(ce+C8))))
	*(*uint8)(unsafe.Add(a, uint32(cf+C8))) = uint8(aab)
	C9 = cf + 6
	Da = ce + 8
	if uint32(Da) < uint32(dP) {
		ce = Da
		cf = C9
		goto lM
	}
	fx = C9
	h7 = C3
	goto S
lG:
	MZ = 4
	CW = bH + MZ
	CX = 24
	if uint32(ng) <= uint32(MZ) {
		fx = CW
		h7 = CX
		goto S
	}
	fv = bH + 5
	fw = CW
lN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Z3 = int32(*(*uint8)(unsafe.Add(a, uint32(fv))))
	*(*uint8)(unsafe.Add(a, uint32(fw))) = uint8(Z3)
	CY = 1
	Z4 = int32(*(*uint8)(unsafe.Add(a, uint32(fv+CY))))
	*(*uint8)(unsafe.Add(a, uint32(fw+CY))) = uint8(Z4)
	CZ = 2
	Z5 = int32(*(*uint8)(unsafe.Add(a, uint32(fv+CZ))))
	*(*uint8)(unsafe.Add(a, uint32(fw+CZ))) = uint8(Z5)
	C0 = fw + 3
	C1 = fv + 4
	if uint32(C1) < uint32(dP) {
		fv = C1
		fw = C0
		goto lN
	}
	fx = C0
	h7 = CX
	goto S
fx:
	ib = *(*int32)(unsafe.Add(a, uint32(d)+560))
	if ib == 0 {
		goto a3
	}
	if ad == 0 {
		bI = ad
		goto u
	}
	nk = *(*int32)(unsafe.Add(a, uint32(d)+524))
	if h9&2 != 0 {
		goto lO
	}
	fy = 4
lP:
	Dt = Db + fy
	ic = Dt - 2
	if ad&1 != 0 {
		goto lQ
	}
	Dw = ic
	Dx = ad
lR:
	if ad == 1 {
		bI = ad
		goto u
	}
	fz = Dw
	Dy = Dx
lS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	id = 1
	aaw = int32(*(*uint8)(unsafe.Add(a, uint32(fz+id))))
	nm = 2
	aax = *(*int32)(unsafe.Add(a, uint32(ib+int32(uint32(aaw)>>(uint(nk)%32))<<(uint(nm)%32))))
	aay = int32(*(*uint8)(unsafe.Add(a, uint32(fz))))
	Dz = int32(*(*uint16)(unsafe.Add(a, uint32(aax+aay<<(uint(id)%32)))))
	ie = 8
	aaz = Dz<<(uint(ie)%32) | int32(uint32(Dz)>>(uint(ie)%32))
	*(*uint16)(unsafe.Add(a, uint32(fz))) = uint16(aaz)
	ig = fz + fy
	aaA = int32(*(*uint8)(unsafe.Add(a, uint32(ig+id))))
	aaB = *(*int32)(unsafe.Add(a, uint32(ib+int32(uint32(aaA)>>(uint(nk)%32))<<(uint(nm)%32))))
	aaC = int32(*(*uint8)(unsafe.Add(a, uint32(ig))))
	nn = int32(*(*uint16)(unsafe.Add(a, uint32(aaB+aaC<<(uint(id)%32)))))
	aaD = nn<<(uint(ie)%32) | int32(uint32(nn)>>(uint(ie)%32))
	*(*uint16)(unsafe.Add(a, uint32(ig))) = uint16(aaD)
	DA = Dy - nm
	if DA != 0 {
		fz = ig + fy
		Dy = DA
		goto lS
	}
	bI = nn
	goto u
fw:
	dQ = *(*int32)(unsafe.Add(a, uint32(d)+552))
	if dQ == 0 {
		goto a3
	}
	if ad == 0 {
		bI = ad
		goto u
	}
	cU = h9 & 2
	Dc = Db + cU + 1
	Dd = ad & 3
	if Dd == 0 {
		goto lT
	}
	ia = Dc
	De = Dd
lU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aai = int32(*(*uint8)(unsafe.Add(a, uint32(ia))))
	aaj = int32(*(*uint8)(unsafe.Add(a, uint32(dQ+aai))))
	*(*uint8)(unsafe.Add(a, uint32(ia))) = uint8(aaj)
	Df = ia + cU + 2
	Dg = De - 1
	if Dg != 0 {
		ia = Df
		De = Dg
		goto lU
	}
	Dh = Df
	Di = ad & -4
lV:
	if uint32(ad) < 4 {
		bI = ad
		goto u
	}
	Dj = 2
	Dk = cU + Dj
	Dl = 1
	Dm = int32(uint32(h9)>>(uint(Dl)%32)) & Dl
	Dn = 6
	cV = Dh
	Do = Di
lW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aak = int32(*(*uint8)(unsafe.Add(a, uint32(cV))))
	aal = int32(*(*uint8)(unsafe.Add(a, uint32(dQ+aak))))
	*(*uint8)(unsafe.Add(a, uint32(cV))) = uint8(aal)
	Dp = cV + Dk
	aam = int32(*(*uint8)(unsafe.Add(a, uint32(Dp))))
	aan = int32(*(*uint8)(unsafe.Add(a, uint32(dQ+aam))))
	*(*uint8)(unsafe.Add(a, uint32(Dp))) = uint8(aan)
	Dq = cV + (Dm<<(uint(Dj)%32) + 4)
	aao = int32(*(*uint8)(unsafe.Add(a, uint32(Dq))))
	aap = int32(*(*uint8)(unsafe.Add(a, uint32(dQ+aao))))
	*(*uint8)(unsafe.Add(a, uint32(Dq))) = uint8(aap)
	Dr = cV + (Dm*Dn + Dn)
	aaq = int32(*(*uint8)(unsafe.Add(a, uint32(Dr))))
	aar = int32(*(*uint8)(unsafe.Add(a, uint32(dQ+aaq))))
	*(*uint8)(unsafe.Add(a, uint32(Dr))) = uint8(aar)
	Ds = Do - 4
	if Ds != 0 {
		cV = cV + cU + cU + cU + cU + 8
		Do = Ds
		goto lW
	}
	bI = Dk
	goto u
lT:
	Dh = Dc
	Di = ad
	goto lV
lO:
	fy = 8
	goto lP
lQ:
	nl = 1
	Du = Dt - nl
	aas = int32(*(*uint8)(unsafe.Add(a, uint32(Du))))
	aat = *(*int32)(unsafe.Add(a, uint32(ib+int32(uint32(aas)>>(uint(nk)%32))<<2)))
	aau = int32(*(*uint8)(unsafe.Add(a, uint32(ic))))
	Dv = int32(*(*uint16)(unsafe.Add(a, uint32(aat+aau<<(uint(nl)%32)))))
	*(*uint8)(unsafe.Add(a, uint32(Du))) = uint8(Dv)
	aav = int32(uint32(Dv) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(ic))) = uint8(aav)
	Dw = ic + fy
	Dx = ad - nl
	goto lR
fy:
	aaG = *(*int32)(unsafe.Add(a, uint32(d)+396))
	no = aaG + 1
	ii = no
	np = no
lX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	DC = int32(*(*uint8)(unsafe.Add(a, uint32(ii))))
	DD = 1
	aaH = int32(*(*uint8)(unsafe.Add(a, uint32(ii+DD))))
	aaI = DC + int32(uint32((aaH-DC)*65535+8388480)>>24)
	*(*uint8)(unsafe.Add(a, uint32(np))) = uint8(aaI)
	DE = ii + 2
	if uint32(DE) < uint32(no+DB) {
		ii = DE
		np = np + DD
		goto lX
	}
	aaJ = *(*int32)(unsafe.Add(a, uint32(d)+224))
	DF = aaJ
	goto fz
fA:
	aaO = *(*int32)(unsafe.Add(a, uint32(d)+396))
	nq = aaO + 1
	nr = nq
	ns = nq
lY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aaP = int32(*(*uint8)(unsafe.Add(a, uint32(nr))))
	*(*uint8)(unsafe.Add(a, uint32(ns))) = uint8(aaP)
	DI = nr + 2
	if uint32(DI) < uint32(nq+DH) {
		nr = DI
		ns = ns + 1
		goto lY
	}
	aaQ = *(*int32)(unsafe.Add(a, uint32(d)+224))
	DJ = aaQ
	goto fB
bw:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = int32(uint32(D8)>>3) * aE
	goto v
bx:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = int32(uint32(D7)>>3) * aE
	goto v
lZ:
	abk = 2049
	*(*uint16)(unsafe.Add(a, uint32(e)+10)) = uint16(abk)
	abl = 3
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(abl)
	D7 = 8
	goto bx
l0:
	abi = 2049
	*(*uint16)(unsafe.Add(a, uint32(e)+10)) = uint16(abi)
	abj = 3
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(abj)
	D8 = 8
	goto bw
fC:
	if aE == 0 {
		goto l0
	}
	fA = dS
	nv = dS
	DM = aE
l1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aaW = int32(*(*uint8)(unsafe.Add(a, uint32(fA))))
	nw = 1
	aaX = int32(*(*uint8)(unsafe.Add(a, uint32(fA+nw))))
	DN = 2
	aaY = int32(*(*uint8)(unsafe.Add(a, uint32(fA+DN))))
	DO = 3
	aaZ = int32(*(*uint8)(unsafe.Add(a, uint32(ij+aaW<<7&31744+aaX<<(uint(DN)%32)&992+int32(uint32(aaY)>>(uint(DO)%32))))))
	*(*uint8)(unsafe.Add(a, uint32(nv))) = uint8(aaZ)
	DP = DM - nw
	if DP != 0 {
		fA = fA + DO
		nv = nv + nw
		DM = DP
		goto l1
	}
	aa0 = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+10)) = uint8(aa0)
	aa1 = 3
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(aa1)
	ik = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	*(*uint8)(unsafe.Add(a, uint32(e)+11)) = uint8(ik)
	if 8 <= uint32(ik) {
		D8 = ik
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = int32(uint32(ik*aE+7) >> 3)
	goto v
fD:
	if aE == 0 {
		goto lZ
	}
	fB = dS
	nx = dS
	DR = aE
l2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aa2 = int32(*(*uint8)(unsafe.Add(a, uint32(fB))))
	ny = 1
	aa3 = int32(*(*uint8)(unsafe.Add(a, uint32(fB+ny))))
	DS = 2
	aa4 = int32(*(*uint8)(unsafe.Add(a, uint32(fB+DS))))
	aa5 = int32(*(*uint8)(unsafe.Add(a, uint32(ij+aa2<<7&31744+aa3<<(uint(DS)%32)&992+int32(uint32(aa4)>>3)))))
	*(*uint8)(unsafe.Add(a, uint32(nx))) = uint8(aa5)
	DT = DR - ny
	if DT != 0 {
		fB = fB + 4
		nx = nx + ny
		DR = DT
		goto l2
	}
	aa6 = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+10)) = uint8(aa6)
	aa7 = 3
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(aa7)
	il = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	*(*uint8)(unsafe.Add(a, uint32(e)+11)) = uint8(il)
	if 8 <= uint32(il) {
		D7 = il
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = int32(uint32(il*aE+7) >> 3)
	goto v
fE:
	cW = dS
	DW = aE & -4
l3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aa8 = int32(*(*uint8)(unsafe.Add(a, uint32(cW))))
	aa9 = int32(*(*uint8)(unsafe.Add(a, uint32(dT+aa8))))
	*(*uint8)(unsafe.Add(a, uint32(cW))) = uint8(aa9)
	DX = cW + 1
	aba = int32(*(*uint8)(unsafe.Add(a, uint32(DX))))
	abb = int32(*(*uint8)(unsafe.Add(a, uint32(dT+aba))))
	*(*uint8)(unsafe.Add(a, uint32(DX))) = uint8(abb)
	DY = cW + 2
	abc = int32(*(*uint8)(unsafe.Add(a, uint32(DY))))
	abd = int32(*(*uint8)(unsafe.Add(a, uint32(dT+abc))))
	*(*uint8)(unsafe.Add(a, uint32(DY))) = uint8(abd)
	DZ = cW + 3
	abe = int32(*(*uint8)(unsafe.Add(a, uint32(DZ))))
	abf = int32(*(*uint8)(unsafe.Add(a, uint32(dT+abe))))
	*(*uint8)(unsafe.Add(a, uint32(DZ))) = uint8(abf)
	D0 = 4
	D1 = cW + D0
	D2 = DW - D0
	if D2 != 0 {
		cW = D1
		DW = D2
		goto l3
	}
	if DV == 0 {
		goto v
	}
	D3 = D1
	goto fF
fH:
	D9 = *(*int32)(unsafe.Add(a, uint32(d)+396))
	io = D9 + in
	nz = D9 + 1 + in + in
l4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nA = nz - 2
	Ea = int32(*(*uint8)(unsafe.Add(a, uint32(io))))
	*(*uint8)(unsafe.Add(a, uint32(nA))) = uint8(Ea)
	Eb = 1
	*(*uint8)(unsafe.Add(a, uint32(nz-Eb))) = uint8(Ea)
	if uint32(io) < uint32(nA) {
		io = io - Eb
		nz = nA
		goto l4
	}
	abo = *(*int32)(unsafe.Add(a, uint32(d)+224))
	abp = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Ec = abo
	Ed = abp << 1
	goto fI
fK:
	if nB == 8 {
		goto l5
	}
	if P == 0 {
		goto k
	}
	EK = P << 2
	EL = ip + EK - 1
	dX = EL
	bp = EL + EK
	EM = P
l6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	abK = int32(*(*uint8)(unsafe.Add(a, uint32(dX))))
	*(*uint8)(unsafe.Add(a, uint32(bp))) = uint8(abK)
	nM = 1
	abL = int32(*(*uint8)(unsafe.Add(a, uint32(dX-nM))))
	*(*uint8)(unsafe.Add(a, uint32(bp-nM))) = uint8(abL)
	EN = 2
	nN = dX - EN
	abM = int32(*(*uint8)(unsafe.Add(a, uint32(nN))))
	*(*uint8)(unsafe.Add(a, uint32(bp-EN))) = uint8(abM)
	EO = 3
	nO = dX - EO
	abN = int32(*(*uint8)(unsafe.Add(a, uint32(nO))))
	*(*uint8)(unsafe.Add(a, uint32(bp-EO))) = uint8(abN)
	EP = 4
	abO = int32(*(*uint8)(unsafe.Add(a, uint32(nN))))
	*(*uint8)(unsafe.Add(a, uint32(bp-EP))) = uint8(abO)
	abP = int32(*(*uint8)(unsafe.Add(a, uint32(nO))))
	*(*uint8)(unsafe.Add(a, uint32(bp-5))) = uint8(abP)
	abQ = int32(*(*uint8)(unsafe.Add(a, uint32(nN))))
	*(*uint8)(unsafe.Add(a, uint32(bp-6))) = uint8(abQ)
	abR = int32(*(*uint8)(unsafe.Add(a, uint32(nO))))
	*(*uint8)(unsafe.Add(a, uint32(bp-7))) = uint8(abR)
	EQ = EM - nM
	if EQ != 0 {
		dX = dX - EP
		bp = bp - 8
		EM = EQ
		goto l6
	}
	goto k
fJ:
	if nB == 8 {
		goto l7
	}
	if P == 0 {
		goto k
	}
	Ep = 1
	Eq = ip + P<<(uint(Ep)%32) - Ep
	dV = Eq
	ch = Eq + P<<2
	Er = P
l8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aby = int32(*(*uint8)(unsafe.Add(a, uint32(dV))))
	*(*uint8)(unsafe.Add(a, uint32(ch))) = uint8(aby)
	nG = 1
	nH = dV - nG
	abz = int32(*(*uint8)(unsafe.Add(a, uint32(nH))))
	*(*uint8)(unsafe.Add(a, uint32(ch-nG))) = uint8(abz)
	Es = 2
	abA = int32(*(*uint8)(unsafe.Add(a, uint32(dV))))
	*(*uint8)(unsafe.Add(a, uint32(ch-Es))) = uint8(abA)
	abB = int32(*(*uint8)(unsafe.Add(a, uint32(nH))))
	*(*uint8)(unsafe.Add(a, uint32(ch-3))) = uint8(abB)
	abC = int32(*(*uint8)(unsafe.Add(a, uint32(dV))))
	*(*uint8)(unsafe.Add(a, uint32(ch-4))) = uint8(abC)
	abD = int32(*(*uint8)(unsafe.Add(a, uint32(nH))))
	*(*uint8)(unsafe.Add(a, uint32(ch-5))) = uint8(abD)
	Et = Er - nG
	if Et != 0 {
		dV = dV - Es
		ch = ch - 6
		Er = Et
		goto l8
	}
	goto k
l7:
	if P == 0 {
		goto k
	}
	nC = 1
	nD = ip + P - nC
	Ef = nD + P<<(uint(nC)%32)
	if P != nC {
		goto l9
	}
	nF = nD
	iq = Ef
ma:
	Eo = int32(*(*uint8)(unsafe.Add(a, uint32(nF))))
	*(*uint8)(unsafe.Add(a, uint32(iq-1))) = uint8(Eo)
	*(*uint8)(unsafe.Add(a, uint32(iq))) = uint8(Eo)
	abx = int32(*(*uint8)(unsafe.Add(a, uint32(nF))))
	*(*uint8)(unsafe.Add(a, uint32(iq-2))) = uint8(abx)
	goto k
l9:
	fD = nD
	cg = Ef
	Eg = P & -2
mb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Eh = 1
	Ei = int32(*(*uint8)(unsafe.Add(a, uint32(fD))))
	*(*uint8)(unsafe.Add(a, uint32(cg-Eh))) = uint8(Ei)
	*(*uint8)(unsafe.Add(a, uint32(cg))) = uint8(Ei)
	nE = 2
	abv = int32(*(*uint8)(unsafe.Add(a, uint32(fD))))
	*(*uint8)(unsafe.Add(a, uint32(cg-nE))) = uint8(abv)
	Ej = fD - Eh
	Ek = int32(*(*uint8)(unsafe.Add(a, uint32(Ej))))
	*(*uint8)(unsafe.Add(a, uint32(cg-4))) = uint8(Ek)
	*(*uint8)(unsafe.Add(a, uint32(cg-3))) = uint8(Ek)
	abw = int32(*(*uint8)(unsafe.Add(a, uint32(Ej))))
	*(*uint8)(unsafe.Add(a, uint32(cg-5))) = uint8(abw)
	El = cg - 6
	Em = fD - nE
	En = Eg - nE
	if En != 0 {
		fD = Em
		cg = El
		Eg = En
		goto mb
	}
	if P&1 == 0 {
		goto k
	}
	nF = Em
	iq = El
	goto ma
l5:
	if P == 0 {
		goto k
	}
	nI = 1
	Eu = P << (uint(nI) % 32)
	nJ = ip + Eu - nI
	Ev = nJ + Eu
	if P != nI {
		goto mc
	}
	nL = nJ
	fE = Ev
md:
	abI = int32(*(*uint8)(unsafe.Add(a, uint32(nL))))
	*(*uint8)(unsafe.Add(a, uint32(fE))) = uint8(abI)
	EH = 1
	EI = nL - EH
	EJ = int32(*(*uint8)(unsafe.Add(a, uint32(EI))))
	*(*uint8)(unsafe.Add(a, uint32(fE-2))) = uint8(EJ)
	*(*uint8)(unsafe.Add(a, uint32(fE-EH))) = uint8(EJ)
	abJ = int32(*(*uint8)(unsafe.Add(a, uint32(EI))))
	*(*uint8)(unsafe.Add(a, uint32(fE-3))) = uint8(abJ)
	goto k
mc:
	dW = nJ
	bo = Ev
	Ew = P & -2
me:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	abE = int32(*(*uint8)(unsafe.Add(a, uint32(dW))))
	*(*uint8)(unsafe.Add(a, uint32(bo))) = uint8(abE)
	nK = 2
	Ex = 1
	Ey = dW - Ex
	Ez = int32(*(*uint8)(unsafe.Add(a, uint32(Ey))))
	*(*uint8)(unsafe.Add(a, uint32(bo-nK))) = uint8(Ez)
	*(*uint8)(unsafe.Add(a, uint32(bo-Ex))) = uint8(Ez)
	EA = 3
	abF = int32(*(*uint8)(unsafe.Add(a, uint32(Ey))))
	*(*uint8)(unsafe.Add(a, uint32(bo-EA))) = uint8(abF)
	EB = 4
	abG = int32(*(*uint8)(unsafe.Add(a, uint32(dW-nK))))
	*(*uint8)(unsafe.Add(a, uint32(bo-EB))) = uint8(abG)
	EC = dW - EA
	ED = int32(*(*uint8)(unsafe.Add(a, uint32(EC))))
	*(*uint8)(unsafe.Add(a, uint32(bo-6))) = uint8(ED)
	*(*uint8)(unsafe.Add(a, uint32(bo-5))) = uint8(ED)
	abH = int32(*(*uint8)(unsafe.Add(a, uint32(EC))))
	*(*uint8)(unsafe.Add(a, uint32(bo-7))) = uint8(abH)
	EE = bo - 8
	EF = dW - EB
	EG = Ew - nK
	if EG != 0 {
		dW = EF
		bo = EE
		Ew = EG
		goto me
	}
	if P&1 == 0 {
		goto k
	}
	nL = EF
	fE = EE
	goto md
fL:
	EU = int32(uint32(nP)>>3) * P
	goto fM
fN:
	abX = *(*int32)(unsafe.Add(a, uint32(d)+396))
	dY = abX + 1
	abY = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	switch abY {
	case 0:
		goto mf
	default:
	case 4:
		goto mg
	}
o:
	acE = *(*int32)(unsafe.Add(a, uint32(d)+224))
	FD = acE
	goto fO
mg:
	ab9 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	switch ab9 - 8 {
	case 0:
		goto mh
	default:
		goto o
	case 8:
		goto mi
	}
mf:
	is = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if is == 0 {
		goto o
	}
	EV = is & 3
	if 4 <= uint32(is) {
		goto mj
	}
	E3 = dY
mk:
	E4 = EV
	iu = E3
ml:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ab7 = int32(*(*uint8)(unsafe.Add(a, uint32(iu))))
	ab8 = ab7 ^ -1
	*(*uint8)(unsafe.Add(a, uint32(iu))) = uint8(ab8)
	E5 = 1
	E6 = E4 - E5
	if E6 != 0 {
		E4 = E6
		iu = iu + E5
		goto ml
	}
	goto o
mj:
	cX = dY
	EW = is & -4
mm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	abZ = int32(*(*uint8)(unsafe.Add(a, uint32(cX))))
	it = -1
	ab0 = abZ ^ it
	*(*uint8)(unsafe.Add(a, uint32(cX))) = uint8(ab0)
	EX = cX + 1
	ab1 = int32(*(*uint8)(unsafe.Add(a, uint32(EX))))
	ab2 = ab1 ^ it
	*(*uint8)(unsafe.Add(a, uint32(EX))) = uint8(ab2)
	EY = cX + 2
	ab3 = int32(*(*uint8)(unsafe.Add(a, uint32(EY))))
	ab4 = ab3 ^ it
	*(*uint8)(unsafe.Add(a, uint32(EY))) = uint8(ab4)
	EZ = cX + 3
	ab5 = int32(*(*uint8)(unsafe.Add(a, uint32(EZ))))
	ab6 = ab5 ^ it
	*(*uint8)(unsafe.Add(a, uint32(EZ))) = uint8(ab6)
	E0 = 4
	E1 = cX + E0
	E2 = EW - E0
	if E2 != 0 {
		cX = E1
		EW = E2
		goto mm
	}
	if EV == 0 {
		goto o
	}
	E3 = E1
	goto mk
mi:
	nS = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if nS == 0 {
		goto o
	}
	Fj = 1
	Fk = int32(uint32(nS-Fj)>>2) + Fj
	Fl = Fk & 3
	if 13 <= uint32(nS) {
		goto mn
	}
	Fx = dY
mo:
	Fy = Fl
	fF = Fx
mp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	acA = int32(*(*uint8)(unsafe.Add(a, uint32(fF))))
	Fz = -1
	acB = acA ^ Fz
	*(*uint8)(unsafe.Add(a, uint32(fF))) = uint8(acB)
	FA = 1
	FB = fF + FA
	acC = int32(*(*uint8)(unsafe.Add(a, uint32(FB))))
	acD = acC ^ Fz
	*(*uint8)(unsafe.Add(a, uint32(FB))) = uint8(acD)
	FC = Fy - FA
	if FC != 0 {
		Fy = FC
		fF = fF + 4
		goto mp
	}
	goto o
mh:
	nQ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if nQ == 0 {
		goto o
	}
	nR = 1
	E7 = int32(uint32(nQ-nR)>>(uint(nR)%32)) + nR
	E8 = E7 & 3
	if 7 <= uint32(nQ) {
		goto mq
	}
	Fg = dY
mr:
	Fh = E8
	iw = Fg
ms:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aci = int32(*(*uint8)(unsafe.Add(a, uint32(iw))))
	acj = aci ^ -1
	*(*uint8)(unsafe.Add(a, uint32(iw))) = uint8(acj)
	Fi = Fh - 1
	if Fi != 0 {
		Fh = Fi
		iw = iw + 2
		goto ms
	}
	goto o
mq:
	cY = dY
	E9 = E7 & -4
mt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aca = int32(*(*uint8)(unsafe.Add(a, uint32(cY))))
	iv = -1
	acb = aca ^ iv
	*(*uint8)(unsafe.Add(a, uint32(cY))) = uint8(acb)
	Fa = cY + 2
	acc = int32(*(*uint8)(unsafe.Add(a, uint32(Fa))))
	acd = acc ^ iv
	*(*uint8)(unsafe.Add(a, uint32(Fa))) = uint8(acd)
	Fb = 4
	Fc = cY + Fb
	ace = int32(*(*uint8)(unsafe.Add(a, uint32(Fc))))
	acf = ace ^ iv
	*(*uint8)(unsafe.Add(a, uint32(Fc))) = uint8(acf)
	Fd = cY + 6
	acg = int32(*(*uint8)(unsafe.Add(a, uint32(Fd))))
	ach = acg ^ iv
	*(*uint8)(unsafe.Add(a, uint32(Fd))) = uint8(ach)
	Fe = cY + 8
	Ff = E9 - Fb
	if Ff != 0 {
		cY = Fe
		E9 = Ff
		goto mt
	}
	if E8 == 0 {
		goto o
	}
	Fg = Fe
	goto mr
mn:
	aO = dY
	Fm = Fk & 2147483644
mu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ack = int32(*(*uint8)(unsafe.Add(a, uint32(aO))))
	ci = -1
	acl = ack ^ ci
	*(*uint8)(unsafe.Add(a, uint32(aO))) = uint8(acl)
	Fn = aO + 1
	acm = int32(*(*uint8)(unsafe.Add(a, uint32(Fn))))
	acn = acm ^ ci
	*(*uint8)(unsafe.Add(a, uint32(Fn))) = uint8(acn)
	Fo = 4
	Fp = aO + Fo
	aco = int32(*(*uint8)(unsafe.Add(a, uint32(Fp))))
	acp = aco ^ ci
	*(*uint8)(unsafe.Add(a, uint32(Fp))) = uint8(acp)
	Fq = aO + 5
	acq = int32(*(*uint8)(unsafe.Add(a, uint32(Fq))))
	acr = acq ^ ci
	*(*uint8)(unsafe.Add(a, uint32(Fq))) = uint8(acr)
	Fr = aO + 8
	acs = int32(*(*uint8)(unsafe.Add(a, uint32(Fr))))
	act = acs ^ ci
	*(*uint8)(unsafe.Add(a, uint32(Fr))) = uint8(act)
	Fs = aO + 9
	acu = int32(*(*uint8)(unsafe.Add(a, uint32(Fs))))
	acv = acu ^ ci
	*(*uint8)(unsafe.Add(a, uint32(Fs))) = uint8(acv)
	Ft = aO + 12
	acw = int32(*(*uint8)(unsafe.Add(a, uint32(Ft))))
	acx = acw ^ ci
	*(*uint8)(unsafe.Add(a, uint32(Ft))) = uint8(acx)
	Fu = aO + 13
	acy = int32(*(*uint8)(unsafe.Add(a, uint32(Fu))))
	acz = acy ^ ci
	*(*uint8)(unsafe.Add(a, uint32(Fu))) = uint8(acz)
	Fv = aO + 16
	Fw = Fm - Fo
	if Fw != 0 {
		aO = Fv
		Fm = Fw
		goto mu
	}
	if Fl == 0 {
		goto o
	}
	Fx = Fv
	goto mo
fP:
	ac6 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if ac6 == 8 {
		goto mv
	}
	if Y == 0 {
		goto f
	}
	adi = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Ge = ix + adi
	if Y != 1 {
		goto mw
	}
	nU = Ge
mx:
	Gn = nU - 1
	adr = int32(*(*uint8)(unsafe.Add(a, uint32(Gn))))
	Go = -1
	ads = adr ^ Go
	*(*uint8)(unsafe.Add(a, uint32(Gn))) = uint8(ads)
	Gp = nU - 2
	adt = int32(*(*uint8)(unsafe.Add(a, uint32(Gp))))
	adu = adt ^ Go
	*(*uint8)(unsafe.Add(a, uint32(Gp))) = uint8(adu)
	goto f
fQ:
	acH = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if acH == 8 {
		goto my
	}
	if Y == 0 {
		goto f
	}
	acT = *(*int32)(unsafe.Add(a, uint32(e)+4))
	FQ = ix + acT
	if Y != 1 {
		goto mz
	}
	nT = FQ
mA:
	FZ = nT - 1
	ac2 = int32(*(*uint8)(unsafe.Add(a, uint32(FZ))))
	F0 = -1
	ac3 = ac2 ^ F0
	*(*uint8)(unsafe.Add(a, uint32(FZ))) = uint8(ac3)
	F1 = nT - 2
	ac4 = int32(*(*uint8)(unsafe.Add(a, uint32(F1))))
	ac5 = ac4 ^ F0
	*(*uint8)(unsafe.Add(a, uint32(F1))) = uint8(ac5)
	goto f
my:
	if Y == 0 {
		goto f
	}
	FE = Y & 3
	acI = *(*int32)(unsafe.Add(a, uint32(e)+4))
	FF = ix + acI
	if 4 <= uint32(Y) {
		goto mB
	}
	FN = FF
mC:
	iz = FN - 1
	FO = FE
mD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	acR = int32(*(*uint8)(unsafe.Add(a, uint32(iz))))
	acS = acR ^ -1
	*(*uint8)(unsafe.Add(a, uint32(iz))) = uint8(acS)
	FP = FO - 1
	if FP != 0 {
		iz = iz - 4
		FO = FP
		goto mD
	}
	goto f
mB:
	dZ = FF
	FG = Y & -4
mE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	FH = dZ - 1
	acJ = int32(*(*uint8)(unsafe.Add(a, uint32(FH))))
	iy = -1
	acK = acJ ^ iy
	*(*uint8)(unsafe.Add(a, uint32(FH))) = uint8(acK)
	FI = dZ - 5
	acL = int32(*(*uint8)(unsafe.Add(a, uint32(FI))))
	acM = acL ^ iy
	*(*uint8)(unsafe.Add(a, uint32(FI))) = uint8(acM)
	FJ = dZ - 9
	acN = int32(*(*uint8)(unsafe.Add(a, uint32(FJ))))
	acO = acN ^ iy
	*(*uint8)(unsafe.Add(a, uint32(FJ))) = uint8(acO)
	FK = dZ - 13
	acP = int32(*(*uint8)(unsafe.Add(a, uint32(FK))))
	acQ = acP ^ iy
	*(*uint8)(unsafe.Add(a, uint32(FK))) = uint8(acQ)
	FL = dZ - 16
	FM = FG - 4
	if FM != 0 {
		dZ = FL
		FG = FM
		goto mE
	}
	if FE == 0 {
		goto f
	}
	FN = FL
	goto mC
mz:
	d0 = FQ
	FR = Y & -2
mF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	FS = d0 - 1
	acU = int32(*(*uint8)(unsafe.Add(a, uint32(FS))))
	iA = -1
	acV = acU ^ iA
	*(*uint8)(unsafe.Add(a, uint32(FS))) = uint8(acV)
	FT = 2
	FU = d0 - FT
	acW = int32(*(*uint8)(unsafe.Add(a, uint32(FU))))
	acX = acW ^ iA
	*(*uint8)(unsafe.Add(a, uint32(FU))) = uint8(acX)
	FV = d0 - 9
	acY = int32(*(*uint8)(unsafe.Add(a, uint32(FV))))
	acZ = acY ^ iA
	*(*uint8)(unsafe.Add(a, uint32(FV))) = uint8(acZ)
	FW = d0 - 10
	ac0 = int32(*(*uint8)(unsafe.Add(a, uint32(FW))))
	ac1 = ac0 ^ iA
	*(*uint8)(unsafe.Add(a, uint32(FW))) = uint8(ac1)
	FX = d0 - 16
	FY = FR - FT
	if FY != 0 {
		d0 = FX
		FR = FY
		goto mF
	}
	if Y&1 == 0 {
		goto f
	}
	nT = FX
	goto mA
mv:
	if Y == 0 {
		goto f
	}
	F2 = Y & 3
	ac7 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	F3 = ix + ac7
	if 4 <= uint32(Y) {
		goto mG
	}
	Gb = F3
mH:
	iC = Gb - 1
	Gc = F2
mI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	adg = int32(*(*uint8)(unsafe.Add(a, uint32(iC))))
	adh = adg ^ -1
	*(*uint8)(unsafe.Add(a, uint32(iC))) = uint8(adh)
	Gd = Gc - 1
	if Gd != 0 {
		iC = iC - 2
		Gc = Gd
		goto mI
	}
	goto f
mG:
	d1 = F3
	F4 = Y & -4
mJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	F5 = d1 - 1
	ac8 = int32(*(*uint8)(unsafe.Add(a, uint32(F5))))
	iB = -1
	ac9 = ac8 ^ iB
	*(*uint8)(unsafe.Add(a, uint32(F5))) = uint8(ac9)
	F6 = d1 - 3
	ada = int32(*(*uint8)(unsafe.Add(a, uint32(F6))))
	adb = ada ^ iB
	*(*uint8)(unsafe.Add(a, uint32(F6))) = uint8(adb)
	F7 = d1 - 5
	adc = int32(*(*uint8)(unsafe.Add(a, uint32(F7))))
	add = adc ^ iB
	*(*uint8)(unsafe.Add(a, uint32(F7))) = uint8(add)
	F8 = d1 - 7
	ade = int32(*(*uint8)(unsafe.Add(a, uint32(F8))))
	adf = ade ^ iB
	*(*uint8)(unsafe.Add(a, uint32(F8))) = uint8(adf)
	F9 = d1 - 8
	Ga = F4 - 4
	if Ga != 0 {
		d1 = F9
		F4 = Ga
		goto mJ
	}
	if F2 == 0 {
		goto f
	}
	Gb = F9
	goto mH
mw:
	d2 = Ge
	Gf = Y & -2
mK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Gg = d2 - 1
	adj = int32(*(*uint8)(unsafe.Add(a, uint32(Gg))))
	iD = -1
	adk = adj ^ iD
	*(*uint8)(unsafe.Add(a, uint32(Gg))) = uint8(adk)
	Gh = 2
	Gi = d2 - Gh
	adl = int32(*(*uint8)(unsafe.Add(a, uint32(Gi))))
	adm = adl ^ iD
	*(*uint8)(unsafe.Add(a, uint32(Gi))) = uint8(adm)
	Gj = d2 - 5
	adn = int32(*(*uint8)(unsafe.Add(a, uint32(Gj))))
	ado = adn ^ iD
	*(*uint8)(unsafe.Add(a, uint32(Gj))) = uint8(ado)
	Gk = d2 - 6
	adp = int32(*(*uint8)(unsafe.Add(a, uint32(Gk))))
	adq = adp ^ iD
	*(*uint8)(unsafe.Add(a, uint32(Gk))) = uint8(adq)
	Gl = d2 - 8
	Gm = Gf - Gh
	if Gm != 0 {
		d2 = Gl
		Gf = Gm
		goto mK
	}
	if Y&1 == 0 {
		goto f
	}
	nU = Gl
	goto mx
fR:
	adv = int32(*(*uint8)(unsafe.Add(a, uint32(d)+574)))
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = bJ - adv
	adw = int32(*(*uint8)(unsafe.Add(a, uint32(d)+575)))
	Gq = bJ - adw
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = Gq
	adx = int32(*(*uint8)(unsafe.Add(a, uint32(d)+573)))
	nX = 3
	Gr = ac | 12
	iE = Gq
	Gs = adx
	goto fS
fT:
	adA = int32(*(*uint8)(unsafe.Add(a, uint32(d)+577)))
	*(*int32)(unsafe.Add(a, uint32(Gr))) = bJ - adA
	d3 = nX + 1
	goto fU
fV:
	iF = nY
	goto fW
fX:
	Gw = n1
	goto fY
fZ:
	n2 = 1
	goto f0
f1:
	Gz = iE
	goto f2
f3:
	n3 = 1
	goto f4
f5:
	GC = n4
	goto f6
f7:
	GD = 1
	goto f8
gc:
	GO = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if GO == 0 {
		goto s
	}
	fG = cj
	n6 = 0
mL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	GP = 1
	adI = int32(*(*uint8)(unsafe.Add(a, uint32(fG+GP))))
	adJ = int32(*(*uint8)(unsafe.Add(a, uint32(fG))))
	n7 = 8
	adK = *(*int32)(unsafe.Add(a, uint32(ac+n6<<2)))
	GQ = int32(uint32(adI|adJ<<(uint(n7)%32)) >> (uint(adK) % 32))
	adL = GQ<<(uint(n7)%32) | int32(uint32(GQ)>>(uint(n7)%32))
	*(*uint16)(unsafe.Add(a, uint32(fG))) = uint16(adL)
	GR = n6 + GP
	if GR < d3 {
		goto mM
	}
	GS = 0
mN:
	GT = fG + 2
	if uint32(GT) < uint32(cj+GO) {
		fG = GT
		n6 = GS
		goto mL
	}
	goto s
gb:
	GK = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if GK == 0 {
		goto s
	}
	iJ = cj
	n5 = 0
mO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	adF = int32(*(*uint8)(unsafe.Add(a, uint32(iJ))))
	adG = *(*int32)(unsafe.Add(a, uint32(ac+n5<<2)))
	adH = int32(uint32(adF) >> (uint(adG) % 32))
	*(*uint8)(unsafe.Add(a, uint32(iJ))) = uint8(adH)
	GL = n5 + 1
	if GL < d3 {
		goto mP
	}
	GM = 0
mQ:
	GN = iJ + 1
	if uint32(GN) < uint32(cj+GK) {
		iJ = GN
		n5 = GM
		goto mO
	}
	goto s
ga:
	GI = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if GI == 0 {
		goto s
	}
	iI = cj
mR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	adD = int32(*(*uint8)(unsafe.Add(a, uint32(iI))))
	adE = int32(uint32(adD)>>(uint(iF)%32)) & (int32(base.Ui32(int32(15))>>(uint(iF)%32)) * 17)
	*(*uint8)(unsafe.Add(a, uint32(iI))) = uint8(adE)
	GJ = iI + 1
	if uint32(GJ) < uint32(cj+GI) {
		iI = GJ
		goto mR
	}
	goto s
f9:
	GF = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if GF == 0 {
		goto s
	}
	iH = cj
mS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	adB = int32(*(*uint8)(unsafe.Add(a, uint32(iH))))
	GG = 1
	adC = int32(uint32(adB)>>(uint(GG)%32)) & 85
	*(*uint8)(unsafe.Add(a, uint32(iH))) = uint8(adC)
	GH = iH + GG
	if uint32(GH) < uint32(cj+GF) {
		iH = GH
		goto mS
	}
	goto s
mP:
	GM = GL
	goto mQ
mM:
	GS = GR
	goto mN
by:
	HA = 1
	ad7 = int32(*(*uint8)(unsafe.Add(a, uint32(Hz))))
	ad8 = int32(uint32(ad7)>>(uint(Hx)%32)) & HA
	*(*uint8)(unsafe.Add(a, uint32(Hy-HA))) = uint8(ad8)
	goto t
bz:
	ad5 = int32(*(*uint8)(unsafe.Add(a, uint32(Hw))))
	ad6 = int32(uint32(ad5)>>(uint(Hu)%32)) & 3
	*(*uint8)(unsafe.Add(a, uint32(Hv-1))) = uint8(ad6)
	goto t
gf:
	if U == 0 {
		goto t
	}
	Hg = U << 2 & 4
	Hh = 1
	of = U - Hh
	Hi = d4 + int32(uint32(of)>>(uint(Hh)%32))
	if of != 0 {
		goto mT
	}
	Hr = Hi
	Hs = Hg
	Ht = d4 + U
mU:
	ad3 = int32(*(*uint8)(unsafe.Add(a, uint32(Hr))))
	ad4 = int32(uint32(ad3)>>(uint(Hs)%32)) & 15
	*(*uint8)(unsafe.Add(a, uint32(Ht-1))) = uint8(ad4)
	goto t
ge:
	if U == 0 {
		goto t
	}
	G6 = 1
	oc = U - G6
	G7 = d4 + int32(uint32(oc)>>2)
	G8 = 6
	G9 = (U<<(uint(G6)%32) + G8 ^ -1) & G8
	if oc == 0 {
		goto mV
	}
	fJ = G9
	iN = oc + iK
	od = G7
	Ha = U & -2
mW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	adT = int32(*(*uint8)(unsafe.Add(a, uint32(od))))
	adU = int32(uint32(adT)>>(uint(fJ)%32)) & 3
	*(*uint8)(unsafe.Add(a, uint32(iN+1))) = uint8(adU)
	adV = base.B2i32(fJ == 6)
	Hb = od - adV
	adW = int32(*(*uint8)(unsafe.Add(a, uint32(Hb))))
	if fJ == 6 {
		goto mX
	}
	fK = fJ + 2
mY:
	adX = int32(uint32(adW)>>(uint(fK)%32)) & 3
	*(*uint8)(unsafe.Add(a, uint32(iN))) = uint8(adX)
	adY = base.B2i32(fK == 6)
	if fK == 6 {
		goto mZ
	}
	oe = fK + 2
m0:
	Hc = Hb - adY
	Hd = 2
	He = iN - Hd
	Hf = Ha - Hd
	if Hf != 0 {
		fJ = oe
		iN = He
		od = Hc
		Ha = Hf
		goto mW
	}
	if U&1 == 0 {
		goto t
	}
	Hu = oe
	Hv = He + 2
	Hw = Hc
	goto bz
gd:
	if U == 0 {
		goto t
	}
	iL = U - 1
	GW = d4 + int32(uint32(iL)>>3)
	GX = (iL ^ -1) & 7
	if iL == 0 {
		goto m1
	}
	fH = GX
	iM = iL + iK
	n9 = GW
	GY = U & -2
m2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oa = 1
	adN = int32(*(*uint8)(unsafe.Add(a, uint32(n9))))
	adO = int32(uint32(adN)>>(uint(fH)%32)) & oa
	*(*uint8)(unsafe.Add(a, uint32(iM+oa))) = uint8(adO)
	adP = base.B2i32(fH == 7)
	GZ = n9 - adP
	adQ = int32(*(*uint8)(unsafe.Add(a, uint32(GZ))))
	if fH == 7 {
		goto m3
	}
	fI = fH + oa
m4:
	G1 = 1
	adR = int32(uint32(adQ)>>(uint(fI)%32)) & G1
	*(*uint8)(unsafe.Add(a, uint32(iM))) = uint8(adR)
	adS = base.B2i32(fI == 7)
	if fI == 7 {
		goto m5
	}
	ob = fI + G1
m6:
	G2 = GZ - adS
	G3 = 2
	G4 = iM - G3
	G5 = GY - G3
	if G5 != 0 {
		fH = ob
		iM = G4
		n9 = G2
		GY = G5
		goto m2
	}
	if U&1 == 0 {
		goto t
	}
	Hx = ob
	Hy = G4 + 2
	Hz = G2
	goto by
m1:
	Hx = GX
	Hy = d4 + U
	Hz = GW
	goto by
m3:
	fI = 0
	goto m4
m5:
	ob = 0
	goto m6
mV:
	Hu = G9
	Hv = d4 + U
	Hw = G7
	goto bz
mX:
	fK = 0
	goto mY
mZ:
	oe = 0
	goto m0
mT:
	iO = of + iK
	og = Hi
	Hj = U & -2
	d5 = Hg
m7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	adZ = int32(*(*uint8)(unsafe.Add(a, uint32(og))))
	ad0 = int32(uint32(adZ)>>(uint(d5)%32)) & 15
	*(*uint8)(unsafe.Add(a, uint32(iO+1))) = uint8(ad0)
	Hk = 0
	Hl = og - base.B2i32(d5 != Hk)
	ad1 = int32(*(*uint8)(unsafe.Add(a, uint32(Hl))))
	if d5 != 0 {
		goto m8
	}
	Hm = 4
m9:
	ad2 = int32(uint32(ad1)>>(uint(Hm)%32)) & 15
	*(*uint8)(unsafe.Add(a, uint32(iO))) = uint8(ad2)
	if d5 != 0 {
		goto na
	}
	oh = 0
nb:
	Hn = 2
	Ho = iO - Hn
	Hp = Hl - base.B2i32(d5 == 0)
	Hq = Hj - Hn
	if Hq != 0 {
		iO = Ho
		og = Hp
		Hj = Hq
		d5 = oh
		goto m7
	}
	if U&1 == 0 {
		goto t
	}
	Hr = Hp
	Hs = oh
	Ht = Ho + 2
	goto mU
m8:
	Hm = Hk
	goto m9
na:
	oh = 4
	goto nb
gg:
	if ck == 0 {
		goto d
	}
	aeo = int32(*(*uint8)(unsafe.Add(a, uint32(cZ))))
	if int32(uint32(aeo)>>(uint(oj)%32)) != 0 {
		goto nc
	}
nd:
	if ck < 2 {
		goto d
	}
	oJ = cZ - 1
ne:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aep = int32(*(*uint8)(unsafe.Add(a, uint32(oJ))))
	if aep != 0 {
		goto nf
	}
ng:
	HN = oJ - 1
	if uint32(fL) < uint32(HN) {
		oJ = HN
		goto ne
	}
	goto d
gh:
	if ck == 0 {
		goto d
	}
	aei = int32(*(*uint8)(unsafe.Add(a, uint32(cZ))))
	iS = int32(uint32(aei) >> (uint(oj) % 32))
	ov = int32(uint32(iS) >> 6)
	ow = 3
	ox = int32(uint32(iS)>>4) & ow
	oy = int32(uint32(iS)>>2) & ow
	oz = iS & ow
	oA = *(*int32)(unsafe.Add(a, uint32(d)+428))
	aej = base.B2i32(oA < oz)
	if oA < oz {
		goto nh
	}
	iT = oA
ni:
	aek = base.B2i32(uint32(iT) < uint32(oy))
	if uint32(iT) < uint32(oy) {
		goto nj
	}
	iU = iT
nk:
	ael = base.B2i32(uint32(iU) < uint32(ox))
	if uint32(iU) < uint32(ox) {
		goto nl
	}
	iV = iU
nm:
	if uint32(iV) < uint32(ov) {
		goto nn
	}
	oB = iV
no:
	HK = 0
	if base.B2i32(ael|(aek|aej) == HK)&base.B2i32(uint32(ov) <= uint32(iV)) == HK {
		goto np
	}
nq:
	if ck < 2 {
		goto d
	}
	iW = oB
	oC = cZ - 1
nr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iX = int32(*(*uint8)(unsafe.Add(a, uint32(oC))))
	oD = int32(uint32(iX) >> 6)
	oE = 3
	oF = int32(uint32(iX)>>4) & oE
	oG = int32(uint32(iX)>>2) & oE
	oH = iX & oE
	if iW < oH {
		goto ns
	}
	iY = iW
nt:
	aem = base.B2i32(uint32(iY) < uint32(oG))
	if uint32(iY) < uint32(oG) {
		goto nu
	}
	iZ = iY
nv:
	aen = base.B2i32(uint32(iZ) < uint32(oF))
	if uint32(iZ) < uint32(oF) {
		goto nw
	}
	i0 = iZ
nx:
	if uint32(i0) < uint32(oD) {
		goto ny
	}
	oI = i0
nz:
	HL = 0
	if base.B2i32(aen|(base.B2i32(uint32(iW) < uint32(oH))|aem) == HL)&base.B2i32(uint32(oD) <= uint32(i0)) == HL {
		goto nA
	}
nB:
	HM = oC - 1
	if uint32(fL) < uint32(HM) {
		iW = oI
		oC = HM
		goto nr
	}
	goto d
gi:
	if ck == 0 {
		goto d
	}
	aeg = int32(*(*uint8)(unsafe.Add(a, uint32(cZ))))
	HG = int32(uint32(aeg) >> (uint(oj) % 32))
	on = int32(uint32(HG) >> 4)
	oo = HG & 15
	op = *(*int32)(unsafe.Add(a, uint32(d)+428))
	aeh = base.B2i32(op < oo)
	if op < oo {
		goto nC
	}
	iP = op
nD:
	if uint32(iP) < uint32(on) {
		goto nE
	}
	oq = iP
nF:
	HH = 0
	if base.B2i32(aeh == HH)&base.B2i32(uint32(on) <= uint32(iP)) == HH {
		goto nG
	}
nH:
	if ck < 2 {
		goto d
	}
	iQ = oq
	or = cZ - 1
nI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	HI = int32(*(*uint8)(unsafe.Add(a, uint32(or))))
	os = int32(uint32(HI) >> 4)
	ot = HI & 15
	if iQ < ot {
		goto nJ
	}
	iR = iQ
nK:
	if uint32(iR) < uint32(os) {
		goto nL
	}
	ou = iR
nM:
	if base.B2i32(uint32(os) <= uint32(iR))&base.B2i32(uint32(ot) <= uint32(iQ)) == 0 {
		goto nN
	}
nO:
	HJ = or - 1
	if uint32(fL) < uint32(HJ) {
		iQ = ou
		or = HJ
		goto nI
	}
	goto d
gj:
	if ck == 0 {
		goto d
	}
	aef = *(*int32)(unsafe.Add(a, uint32(d)+428))
	ok = cZ
	ol = aef
nP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	om = int32(*(*uint8)(unsafe.Add(a, uint32(ok))))
	if ol < om {
		goto nQ
	}
	HE = ol
nR:
	HF = ok - 1
	if uint32(fL) < uint32(HF) {
		ok = HF
		ol = HE
		goto nP
	}
	goto d
nQ:
	*(*int32)(unsafe.Add(a, uint32(d)+428)) = om
	HE = om
	goto nR
nC:
	iP = oo
	goto nD
nE:
	oq = on
	goto nF
nG:
	*(*int32)(unsafe.Add(a, uint32(d)+428)) = oq
	goto nH
nJ:
	iR = ot
	goto nK
nL:
	ou = os
	goto nM
nN:
	*(*int32)(unsafe.Add(a, uint32(d)+428)) = ou
	goto nO
nh:
	iT = oz
	goto ni
nj:
	iU = oy
	goto nk
nl:
	iV = ox
	goto nm
nn:
	oB = ov
	goto no
np:
	*(*int32)(unsafe.Add(a, uint32(d)+428)) = oB
	goto nq
ns:
	iY = oH
	goto nt
nu:
	iZ = oG
	goto nv
nw:
	i0 = oF
	goto nx
ny:
	oI = oD
	goto nz
nA:
	*(*int32)(unsafe.Add(a, uint32(d)+428)) = oI
	goto nB
nc:
	*(*int32)(unsafe.Add(a, uint32(d)+428)) = 1
	goto nd
nf:
	*(*int32)(unsafe.Add(a, uint32(d)+428)) = 1
	goto ng
gk:
	aeq = *(*int32)(unsafe.Add(a, uint32(d)+396))
	cl = aeq + 1
	oK = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if oK&2 == 0 {
		goto e
	}
	Z = *(*int32)(unsafe.Add(a, uint32(e)))
	aer = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	switch aer - 8 {
	case 0:
		goto nS
	default:
	case 8:
		goto nT
	}
e:
	aeY = *(*int32)(unsafe.Add(a, uint32(d)+224))
	oL = aeY
	goto gl
nT:
	switch oK - 2 {
	case 0:
		goto nU
	default:
		goto e
	case 4:
		goto nV
	}
nS:
	switch oK - 2 {
	case 0:
	default:
		goto e
	case 4:
		goto nW
	}
	if Z == 0 {
		goto e
	}
	H5 = Z & 3
	if 4 <= uint32(Z) {
		goto nX
	}
	Ig = cl
nY:
	Ih = H5
	fN = Ig
nZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Ii = fN + 2
	aeK = int32(*(*uint8)(unsafe.Add(a, uint32(Ii))))
	aeL = int32(*(*uint8)(unsafe.Add(a, uint32(fN))))
	*(*uint8)(unsafe.Add(a, uint32(Ii))) = uint8(aeL)
	*(*uint8)(unsafe.Add(a, uint32(fN))) = uint8(aeK)
	Ij = Ih - 1
	if Ij != 0 {
		Ih = Ij
		fN = fN + 3
		goto nZ
	}
	goto e
nW:
	if Z == 0 {
		goto e
	}
	HP = Z & 3
	if 4 <= uint32(Z) {
		goto n0
	}
	H1 = cl
n1:
	H2 = HP
	fM = H1
n2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	H3 = fM + 2
	aeA = int32(*(*uint8)(unsafe.Add(a, uint32(H3))))
	aeB = int32(*(*uint8)(unsafe.Add(a, uint32(fM))))
	*(*uint8)(unsafe.Add(a, uint32(H3))) = uint8(aeB)
	*(*uint8)(unsafe.Add(a, uint32(fM))) = uint8(aeA)
	H4 = H2 - 1
	if H4 != 0 {
		H2 = H4
		fM = fM + 4
		goto n2
	}
	goto e
n0:
	aP = cl
	HQ = Z & -4
n3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	HR = aP + 2
	aes = int32(*(*uint8)(unsafe.Add(a, uint32(HR))))
	aet = int32(*(*uint8)(unsafe.Add(a, uint32(aP))))
	*(*uint8)(unsafe.Add(a, uint32(HR))) = uint8(aet)
	*(*uint8)(unsafe.Add(a, uint32(aP))) = uint8(aes)
	HS = 4
	HT = aP + HS
	aeu = int32(*(*uint8)(unsafe.Add(a, uint32(HT))))
	HU = aP + 6
	aev = int32(*(*uint8)(unsafe.Add(a, uint32(HU))))
	*(*uint8)(unsafe.Add(a, uint32(HT))) = uint8(aev)
	*(*uint8)(unsafe.Add(a, uint32(HU))) = uint8(aeu)
	HV = aP + 8
	aew = int32(*(*uint8)(unsafe.Add(a, uint32(HV))))
	HW = aP + 10
	aex = int32(*(*uint8)(unsafe.Add(a, uint32(HW))))
	*(*uint8)(unsafe.Add(a, uint32(HV))) = uint8(aex)
	*(*uint8)(unsafe.Add(a, uint32(HW))) = uint8(aew)
	HX = aP + 12
	aey = int32(*(*uint8)(unsafe.Add(a, uint32(HX))))
	HY = aP + 14
	aez = int32(*(*uint8)(unsafe.Add(a, uint32(HY))))
	*(*uint8)(unsafe.Add(a, uint32(HX))) = uint8(aez)
	*(*uint8)(unsafe.Add(a, uint32(HY))) = uint8(aey)
	HZ = aP + 16
	H0 = HQ - HS
	if H0 != 0 {
		aP = HZ
		HQ = H0
		goto n3
	}
	if HP == 0 {
		goto e
	}
	H1 = HZ
	goto n1
nX:
	aQ = cl
	H6 = Z & -4
n4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	H7 = aQ + 2
	aeC = int32(*(*uint8)(unsafe.Add(a, uint32(H7))))
	aeD = int32(*(*uint8)(unsafe.Add(a, uint32(aQ))))
	*(*uint8)(unsafe.Add(a, uint32(H7))) = uint8(aeD)
	*(*uint8)(unsafe.Add(a, uint32(aQ))) = uint8(aeC)
	H8 = aQ + 3
	aeE = int32(*(*uint8)(unsafe.Add(a, uint32(H8))))
	H9 = aQ + 5
	aeF = int32(*(*uint8)(unsafe.Add(a, uint32(H9))))
	*(*uint8)(unsafe.Add(a, uint32(H8))) = uint8(aeF)
	*(*uint8)(unsafe.Add(a, uint32(H9))) = uint8(aeE)
	Ia = aQ + 6
	aeG = int32(*(*uint8)(unsafe.Add(a, uint32(Ia))))
	Ib = aQ + 8
	aeH = int32(*(*uint8)(unsafe.Add(a, uint32(Ib))))
	*(*uint8)(unsafe.Add(a, uint32(Ia))) = uint8(aeH)
	*(*uint8)(unsafe.Add(a, uint32(Ib))) = uint8(aeG)
	Ic = aQ + 9
	aeI = int32(*(*uint8)(unsafe.Add(a, uint32(Ic))))
	Id = aQ + 11
	aeJ = int32(*(*uint8)(unsafe.Add(a, uint32(Id))))
	*(*uint8)(unsafe.Add(a, uint32(Ic))) = uint8(aeJ)
	*(*uint8)(unsafe.Add(a, uint32(Id))) = uint8(aeI)
	Ie = aQ + 12
	If = H6 - 4
	if If != 0 {
		aQ = Ie
		H6 = If
		goto n4
	}
	if H5 == 0 {
		goto e
	}
	Ig = Ie
	goto nY
nU:
	if Z == 0 {
		goto e
	}
	if Z != 1 {
		goto n5
	}
	fP = cl
n6:
	aeW = int32(*(*uint16)(unsafe.Add(a, uint32(fP))))
	aeX = int32(*(*uint16)(unsafe.Add(a, uint32(fP)+4)))
	*(*uint16)(unsafe.Add(a, uint32(fP))) = uint16(aeX)
	*(*uint16)(unsafe.Add(a, uint32(fP)+4)) = uint16(aeW)
	goto e
nV:
	if Z == 0 {
		goto e
	}
	if Z != 1 {
		goto n7
	}
	fO = cl
n8:
	aeQ = int32(*(*uint16)(unsafe.Add(a, uint32(fO))))
	aeR = int32(*(*uint16)(unsafe.Add(a, uint32(fO)+4)))
	*(*uint16)(unsafe.Add(a, uint32(fO))) = uint16(aeR)
	*(*uint16)(unsafe.Add(a, uint32(fO)+4)) = uint16(aeQ)
	goto e
n7:
	Ik = Z & -2
	c0 = cl
n9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aeM = int32(*(*uint16)(unsafe.Add(a, uint32(c0))))
	Il = c0 + 4
	aeN = int32(*(*uint16)(unsafe.Add(a, uint32(Il))))
	*(*uint16)(unsafe.Add(a, uint32(c0))) = uint16(aeN)
	*(*uint16)(unsafe.Add(a, uint32(Il))) = uint16(aeM)
	Im = c0 + 8
	aeO = int32(*(*uint16)(unsafe.Add(a, uint32(Im))))
	In = c0 + 12
	aeP = int32(*(*uint16)(unsafe.Add(a, uint32(In))))
	*(*uint16)(unsafe.Add(a, uint32(Im))) = uint16(aeP)
	*(*uint16)(unsafe.Add(a, uint32(In))) = uint16(aeO)
	Io = c0 + 16
	Ip = Ik - 2
	if Ip != 0 {
		Ik = Ip
		c0 = Io
		goto n9
	}
	if Z&1 == 0 {
		goto e
	}
	fO = Io
	goto n8
n5:
	Iq = Z & -2
	c1 = cl
oa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aeS = int32(*(*uint16)(unsafe.Add(a, uint32(c1))))
	Ir = c1 + 4
	aeT = int32(*(*uint16)(unsafe.Add(a, uint32(Ir))))
	*(*uint16)(unsafe.Add(a, uint32(c1))) = uint16(aeT)
	*(*uint16)(unsafe.Add(a, uint32(Ir))) = uint16(aeS)
	Is = c1 + 6
	aeU = int32(*(*uint16)(unsafe.Add(a, uint32(Is))))
	It = c1 + 10
	aeV = int32(*(*uint16)(unsafe.Add(a, uint32(It))))
	*(*uint16)(unsafe.Add(a, uint32(Is))) = uint16(aeV)
	*(*uint16)(unsafe.Add(a, uint32(It))) = uint16(aeU)
	Iu = c1 + 12
	Iv = Iq - 2
	if Iv != 0 {
		Iq = Iv
		c1 = Iu
		goto oa
	}
	if Z&1 == 0 {
		goto e
	}
	fP = Iu
	goto n6
gm:
	aeZ = *(*int32)(unsafe.Add(a, uint32(d)+396))
	Iw = aeZ + 1
	Ix = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if 7 < uint32(Ix) {
		goto an
	}
	Iy = *(*int32)(unsafe.Add(a, uint32(e)+4))
	switch Ix - 1 {
	case 0:
		oM = 11228672
		goto ao
	case 1:
		goto ob
	default:
	case 3:
		goto oc
	}
an:
	ae2 = *(*int32)(unsafe.Add(a, uint32(d)+224))
	d6 = ae2
	goto gn
ao:
	if Iy == 0 {
		goto an
	}
	i1 = Iw
od:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ae0 = int32(*(*uint8)(unsafe.Add(a, uint32(i1))))
	ae1 = int32(*(*uint8)(unsafe.Add(a, uint32(oM+ae0))))
	*(*uint8)(unsafe.Add(a, uint32(i1))) = uint8(ae1)
	Iz = i1 + 1
	if uint32(Iz) < uint32(Iw+Iy) {
		i1 = Iz
		goto od
	}
	goto an
oc:
	oM = 11229184
	goto ao
ob:
	oM = 11228928
	goto ao
h:
	*(*uint8)(unsafe.Add(a, uint32(e)+11)) = uint8(aS)
	*(*uint8)(unsafe.Add(a, uint32(e)+10)) = uint8(aT)
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = r << (uint(aR) % 32)
	afK = *(*int32)(unsafe.Add(a, uint32(d)+224))
	fV = afK
	goto K
bA:
	i8 = J2 - 2
	ph = J1 - 1
	J3 = IV
oe:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	afJ = int32(*(*uint8)(unsafe.Add(a, uint32(ph))))
	*(*uint8)(unsafe.Add(a, uint32(i8))) = uint8(H)
	i9 = 1
	*(*uint8)(unsafe.Add(a, uint32(i8+i9))) = uint8(afJ)
	J4 = J3 - i9
	if J4 != 0 {
		i8 = i8 - 2
		ph = ph - i9
		J3 = J4
		goto oe
	}
	aR = i9
	aS = oT
	aT = oU
	goto h
ap:
	aR = 2
	aS = pf
	aT = pg
	goto h
gq:
	afq = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	switch afq - 8 {
	case 0:
		goto of
	default:
		fV = d6
		goto K
	case 8:
		goto og
	}
gp:
	ae4 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	switch ae4 - 8 {
	case 0:
		goto oh
	default:
		fV = d6
		goto K
	case 8:
	}
	if i2&128 != 0 {
		goto oi
	}
	Jj = 32
	if r != 0 {
		goto oj
	}
ok:
	pf = Jj
	pg = 2
	goto ap
oh:
	if i2&128 != 0 {
		goto ol
	}
	oT = 16
	oU = 2
	if r == 0 {
		goto om
	}
	IU = 3
	IV = r & IU
	if uint32(r-1) < uint32(IU) {
		goto on
	}
	oV = r << 1
	oW = r
	IX = r & -4
oo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i5 = oW + V
	afa = int32(*(*uint8)(unsafe.Add(a, uint32(i5))))
	cn = oV + V
	IY = 1
	*(*uint8)(unsafe.Add(a, uint32(cn-IY))) = uint8(H)
	*(*uint8)(unsafe.Add(a, uint32(cn))) = uint8(afa)
	afb = int32(*(*uint8)(unsafe.Add(a, uint32(i5-IY))))
	IZ = 3
	*(*uint8)(unsafe.Add(a, uint32(cn-IZ))) = uint8(H)
	I0 = 2
	*(*uint8)(unsafe.Add(a, uint32(cn-I0))) = uint8(afb)
	afc = int32(*(*uint8)(unsafe.Add(a, uint32(i5-I0))))
	*(*uint8)(unsafe.Add(a, uint32(cn-5))) = uint8(H)
	oX = 4
	*(*uint8)(unsafe.Add(a, uint32(cn-oX))) = uint8(afc)
	afd = int32(*(*uint8)(unsafe.Add(a, uint32(i5-IZ))))
	*(*uint8)(unsafe.Add(a, uint32(cn-7))) = uint8(H)
	*(*uint8)(unsafe.Add(a, uint32(cn-6))) = uint8(afd)
	I1 = oW - oX
	I2 = oV - 8
	I3 = IX - oX
	if I3 != 0 {
		oV = I2
		oW = I1
		IX = I3
		goto oo
	}
	if IV == 0 {
		aR = 1
		aS = oT
		aT = oU
		goto h
	}
	I4 = 1
	J1 = I1 + V + I4
	J2 = I2 + V + I4
	goto bA
ol:
	IA = 2
	IB = r + d7
	IC = IB + r
	if uint32(r) < uint32(IA) {
		oS = IC
		goto bB
	}
	ID = r - 1
	IE = 3
	IF = ID & IE
	if uint32(IE) <= uint32(r-2) {
		goto op
	}
	IO = IC
	IP = IB
oq:
	i4 = IO - 2
	oQ = IP - 1
	IQ = IF
or:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oR = 1
	*(*uint8)(unsafe.Add(a, uint32(i4+oR))) = uint8(H)
	ae9 = int32(*(*uint8)(unsafe.Add(a, uint32(oQ))))
	*(*uint8)(unsafe.Add(a, uint32(i4))) = uint8(ae9)
	IR = i4 - 2
	IS = IQ - oR
	if IS != 0 {
		i4 = IR
		oQ = oQ - oR
		IQ = IS
		goto or
	}
	oS = IR + 2
bB:
	IT = 1
	*(*uint8)(unsafe.Add(a, uint32(oS-IT))) = uint8(H)
	aR = IT
	aS = 16
	aT = IA
	goto h
op:
	oN = r << 1
	IG = ID & -4
	oO = r
os:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cm = oN + V
	*(*uint8)(unsafe.Add(a, uint32(cm))) = uint8(H)
	i3 = oO + V
	ae5 = int32(*(*uint8)(unsafe.Add(a, uint32(i3))))
	IH = 2
	*(*uint8)(unsafe.Add(a, uint32(cm-IH))) = uint8(H)
	II = 1
	*(*uint8)(unsafe.Add(a, uint32(cm-II))) = uint8(ae5)
	ae6 = int32(*(*uint8)(unsafe.Add(a, uint32(i3-II))))
	oP = 4
	*(*uint8)(unsafe.Add(a, uint32(cm-oP))) = uint8(H)
	IJ = 3
	*(*uint8)(unsafe.Add(a, uint32(cm-IJ))) = uint8(ae6)
	ae7 = int32(*(*uint8)(unsafe.Add(a, uint32(i3-IH))))
	*(*uint8)(unsafe.Add(a, uint32(cm-6))) = uint8(H)
	*(*uint8)(unsafe.Add(a, uint32(cm-5))) = uint8(ae7)
	ae8 = int32(*(*uint8)(unsafe.Add(a, uint32(i3-IJ))))
	*(*uint8)(unsafe.Add(a, uint32(cm-7))) = uint8(ae8)
	IK = oO - oP
	IL = oN - 8
	IM = IG - oP
	if IM != 0 {
		oN = IL
		IG = IM
		oO = IK
		goto os
	}
	IN = IL + V + 1
	if IF == 0 {
		oS = IN
		goto bB
	}
	IO = IN
	IP = IK + V + 1
	goto oq
om:
	aR = 1
	aS = oT
	aT = oU
	goto h
on:
	IW = r + d7
	J1 = IW
	J2 = IW + r
	goto bA
oi:
	oY = r << 1
	I5 = d7 + oY
	oZ = I5 + oY
	I6 = 2
	if uint32(r) < uint32(I6) {
		i7 = oZ
		goto bC
	}
	if r != 2 {
		goto ot
	}
	fQ = oZ
	o1 = I5
ou:
	Jf = 2
	*(*uint8)(unsafe.Add(a, uint32(fQ-Jf))) = uint8(bq)
	Jg = 1
	*(*uint8)(unsafe.Add(a, uint32(fQ-Jg))) = uint8(H)
	afi = int32(*(*uint8)(unsafe.Add(a, uint32(o1-Jg))))
	*(*uint8)(unsafe.Add(a, uint32(fQ-3))) = uint8(afi)
	Jh = fQ - 4
	afj = int32(*(*uint8)(unsafe.Add(a, uint32(o1-Jf))))
	*(*uint8)(unsafe.Add(a, uint32(Jh))) = uint8(afj)
	i7 = Jh
bC:
	Ji = 2
	*(*uint8)(unsafe.Add(a, uint32(i7-Ji))) = uint8(bq)
	*(*uint8)(unsafe.Add(a, uint32(i7-1))) = uint8(H)
	aR = Ji
	aS = 32
	aT = I6
	goto h
ot:
	I7 = 1
	I8 = r - I7
	bK = oZ
	d8 = oY + V - 3
	I9 = I8 & -2
ov:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o0 = 2
	*(*uint8)(unsafe.Add(a, uint32(bK-o0))) = uint8(bq)
	Ja = 1
	*(*uint8)(unsafe.Add(a, uint32(bK-Ja))) = uint8(H)
	Jb = 3
	afe = int32(*(*uint8)(unsafe.Add(a, uint32(d8+Jb))))
	*(*uint8)(unsafe.Add(a, uint32(bK-Jb))) = uint8(afe)
	aff = int32(*(*uint8)(unsafe.Add(a, uint32(d8+o0))))
	*(*uint8)(unsafe.Add(a, uint32(bK-5))) = uint8(H)
	Jc = 4
	*(*uint8)(unsafe.Add(a, uint32(bK-Jc))) = uint8(aff)
	*(*uint8)(unsafe.Add(a, uint32(bK-6))) = uint8(bq)
	afg = int32(*(*uint8)(unsafe.Add(a, uint32(d8+Ja))))
	*(*uint8)(unsafe.Add(a, uint32(bK-7))) = uint8(afg)
	i6 = bK - 8
	afh = int32(*(*uint8)(unsafe.Add(a, uint32(d8))))
	*(*uint8)(unsafe.Add(a, uint32(i6))) = uint8(afh)
	Jd = d8 - Jc
	Je = I9 - o0
	if Je != 0 {
		bK = i6
		d8 = Jd
		I9 = Je
		goto ov
	}
	if I8&I7 == 0 {
		i7 = i6
		goto bC
	}
	fQ = i6
	o1 = Jd + 4
	goto ou
oj:
	Jk = 1
	o2 = r << (uint(Jk) % 32)
	Jl = d7 + o2
	Jm = Jl + o2
	if r != Jk {
		goto ow
	}
	fR = Jm
	o5 = Jl
ox:
	Jt = 1
	afo = int32(*(*uint8)(unsafe.Add(a, uint32(o5-Jt))))
	*(*uint8)(unsafe.Add(a, uint32(fR-Jt))) = uint8(afo)
	Ju = 2
	afp = int32(*(*uint8)(unsafe.Add(a, uint32(o5-Ju))))
	*(*uint8)(unsafe.Add(a, uint32(fR-3))) = uint8(H)
	*(*uint8)(unsafe.Add(a, uint32(fR-Ju))) = uint8(afp)
	*(*uint8)(unsafe.Add(a, uint32(fR-4))) = uint8(bq)
	goto ok
ow:
	bL = Jm
	d9 = o2 + V - 3
	Jn = r & -2
oy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Jo = 1
	Jp = 3
	afk = int32(*(*uint8)(unsafe.Add(a, uint32(d9+Jp))))
	*(*uint8)(unsafe.Add(a, uint32(bL-Jo))) = uint8(afk)
	o3 = 2
	afl = int32(*(*uint8)(unsafe.Add(a, uint32(d9+o3))))
	*(*uint8)(unsafe.Add(a, uint32(bL-Jp))) = uint8(H)
	*(*uint8)(unsafe.Add(a, uint32(bL-o3))) = uint8(afl)
	Jq = 4
	*(*uint8)(unsafe.Add(a, uint32(bL-Jq))) = uint8(bq)
	afm = int32(*(*uint8)(unsafe.Add(a, uint32(d9+Jo))))
	*(*uint8)(unsafe.Add(a, uint32(bL-5))) = uint8(afm)
	afn = int32(*(*uint8)(unsafe.Add(a, uint32(d9))))
	*(*uint8)(unsafe.Add(a, uint32(bL-7))) = uint8(H)
	*(*uint8)(unsafe.Add(a, uint32(bL-6))) = uint8(afn)
	o4 = bL - 8
	*(*uint8)(unsafe.Add(a, uint32(o4))) = uint8(bq)
	Jr = d9 - Jq
	Js = Jn - o3
	if Js != 0 {
		bL = o4
		d9 = Jr
		Jn = Js
		goto oy
	}
	if r&1 == 0 {
		pf = Jj
		pg = 2
		goto ap
	}
	fR = o4
	o5 = Jr + 4
	goto ox
og:
	if i2&128 != 0 {
		goto oz
	}
	JT = 64
	if r == 0 {
		goto oA
	}
	JU = 3
	br = r<<(uint(JU)%32) + V - 7
	cp = r*6 + V - 5
	JV = r
oB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	JW = 5
	afD = int32(*(*uint8)(unsafe.Add(a, uint32(cp+JW))))
	*(*uint8)(unsafe.Add(a, uint32(br+7))) = uint8(afD)
	pd = 4
	JX = 6
	afE = int32(*(*uint8)(unsafe.Add(a, uint32(cp+pd))))
	*(*uint8)(unsafe.Add(a, uint32(br+JX))) = uint8(afE)
	JY = 3
	afF = int32(*(*uint8)(unsafe.Add(a, uint32(cp+JY))))
	*(*uint8)(unsafe.Add(a, uint32(br+JW))) = uint8(afF)
	JZ = 2
	afG = int32(*(*uint8)(unsafe.Add(a, uint32(cp+JZ))))
	*(*uint8)(unsafe.Add(a, uint32(br+pd))) = uint8(afG)
	pe = 1
	afH = int32(*(*uint8)(unsafe.Add(a, uint32(cp+pe))))
	*(*uint8)(unsafe.Add(a, uint32(br+JY))) = uint8(afH)
	afI = int32(*(*uint8)(unsafe.Add(a, uint32(cp))))
	*(*uint8)(unsafe.Add(a, uint32(br+pe))) = uint8(H)
	*(*uint8)(unsafe.Add(a, uint32(br+JZ))) = uint8(afI)
	*(*uint8)(unsafe.Add(a, uint32(br))) = uint8(bq)
	J0 = JV - pe
	if J0 != 0 {
		br = br - 8
		cp = cp - JX
		JV = J0
		goto oB
	}
	aR = JU
	aS = JT
	aT = pd
	goto h
of:
	if i2&128 != 0 {
		goto oC
	}
	JD = 32
	JE = 4
	if r == 0 {
		pf = JD
		pg = JE
		goto ap
	}
	JF = 3
	o8 = 2
	ea = r<<(uint(o8)%32) + V - JF
	fU = r*JF + V - o8
	JG = r
oD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	JH = 3
	JI = 2
	afu = int32(*(*uint8)(unsafe.Add(a, uint32(fU+JI))))
	*(*uint8)(unsafe.Add(a, uint32(ea+JH))) = uint8(afu)
	o9 = 1
	afv = int32(*(*uint8)(unsafe.Add(a, uint32(fU+o9))))
	*(*uint8)(unsafe.Add(a, uint32(ea+JI))) = uint8(afv)
	afw = int32(*(*uint8)(unsafe.Add(a, uint32(fU))))
	*(*uint8)(unsafe.Add(a, uint32(ea))) = uint8(H)
	*(*uint8)(unsafe.Add(a, uint32(ea+o9))) = uint8(afw)
	JJ = JG - o9
	if JJ != 0 {
		ea = ea - 4
		fU = fU - JH
		JG = JJ
		goto oD
	}
	aR = o8
	aS = JD
	aT = JE
	goto h
oC:
	Jv = r * 3
	Jw = d7 + Jv + r
	Jx = 2
	if uint32(Jx) <= uint32(r) {
		goto oE
	}
	JC = Jw
oF:
	*(*uint8)(unsafe.Add(a, uint32(JC-1))) = uint8(H)
	aR = Jx
	aS = 32
	aT = 4
	goto h
oE:
	fS = Jw
	fT = Jv + V - 2
	Jy = r - 1
oG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o6 = 1
	*(*uint8)(unsafe.Add(a, uint32(fS-o6))) = uint8(H)
	Jz = 2
	afr = int32(*(*uint8)(unsafe.Add(a, uint32(fT+Jz))))
	*(*uint8)(unsafe.Add(a, uint32(fS-Jz))) = uint8(afr)
	JA = 3
	afs = int32(*(*uint8)(unsafe.Add(a, uint32(fT+o6))))
	*(*uint8)(unsafe.Add(a, uint32(fS-JA))) = uint8(afs)
	o7 = fS - 4
	aft = int32(*(*uint8)(unsafe.Add(a, uint32(fT))))
	*(*uint8)(unsafe.Add(a, uint32(o7))) = uint8(aft)
	JB = Jy - o6
	if JB != 0 {
		fS = o7
		fT = fT - JA
		Jy = JB
		goto oG
	}
	JC = o7
	goto oF
oz:
	JK = r * 6
	JL = d7 + JK + r<<1
	if 2 <= uint32(r) {
		goto oH
	}
	pc = JL
oI:
	*(*uint8)(unsafe.Add(a, uint32(pc-2))) = uint8(bq)
	*(*uint8)(unsafe.Add(a, uint32(pc-1))) = uint8(H)
	aR = 3
	aS = 64
	aT = 4
	goto h
oH:
	bM = JL
	co = JK + V - 5
	JM = r - 1
oJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	JN = 2
	*(*uint8)(unsafe.Add(a, uint32(bM-JN))) = uint8(bq)
	pa = 1
	*(*uint8)(unsafe.Add(a, uint32(bM-pa))) = uint8(H)
	JO = 3
	JP = 5
	afx = int32(*(*uint8)(unsafe.Add(a, uint32(co+JP))))
	*(*uint8)(unsafe.Add(a, uint32(bM-JO))) = uint8(afx)
	JQ = 4
	afy = int32(*(*uint8)(unsafe.Add(a, uint32(co+JQ))))
	*(*uint8)(unsafe.Add(a, uint32(bM-JQ))) = uint8(afy)
	afz = int32(*(*uint8)(unsafe.Add(a, uint32(co+JO))))
	*(*uint8)(unsafe.Add(a, uint32(bM-JP))) = uint8(afz)
	JR = 6
	afA = int32(*(*uint8)(unsafe.Add(a, uint32(co+JN))))
	*(*uint8)(unsafe.Add(a, uint32(bM-JR))) = uint8(afA)
	afB = int32(*(*uint8)(unsafe.Add(a, uint32(co+pa))))
	*(*uint8)(unsafe.Add(a, uint32(bM-7))) = uint8(afB)
	pb = bM - 8
	afC = int32(*(*uint8)(unsafe.Add(a, uint32(co))))
	*(*uint8)(unsafe.Add(a, uint32(pb))) = uint8(afC)
	JS = JM - pa
	if JS != 0 {
		bM = pb
		co = co - JR
		JM = JS
		goto oJ
	}
	pc = pb
	goto oI
oA:
	aR = 3
	aS = JT
	aT = 4
	goto h
gr:
	af5 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if af5 == 8 {
		goto oK
	}
	if ai == 0 {
		goto g
	}
	agh = *(*int32)(unsafe.Add(a, uint32(e)+4))
	KH = pi + agh
	if ai != 1 {
		goto oL
	}
	KM = KH
oM:
	KN = KM - 4
	agk = *(*int32)(unsafe.Add(a, uint32(KN)))
	*(*int32)(unsafe.Add(a, uint32(KN))) = base.I32_rotl(agk, int32(16))
	goto g
gs:
	afM = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if afM == 8 {
		goto oN
	}
	if ai == 0 {
		goto g
	}
	af0 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c2 = af0 + J5 - 7
	Kl = ai
oO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Km = c2 + 6
	af1 = int32(*(*uint16)(unsafe.Add(a, uint32(Km))))
	Kn = c2 + 4
	af2 = int32(*(*uint16)(unsafe.Add(a, uint32(Kn))))
	*(*uint16)(unsafe.Add(a, uint32(Km))) = uint16(af2)
	Ko = c2 + 2
	af3 = int32(*(*uint16)(unsafe.Add(a, uint32(Ko))))
	*(*uint16)(unsafe.Add(a, uint32(Kn))) = uint16(af3)
	af4 = int32(*(*uint16)(unsafe.Add(a, uint32(c2))))
	*(*uint16)(unsafe.Add(a, uint32(Ko))) = uint16(af4)
	*(*uint16)(unsafe.Add(a, uint32(c2))) = uint16(af1)
	Kp = Kl - 1
	if Kp != 0 {
		c2 = c2 - 8
		Kl = Kp
		goto oO
	}
	goto g
oN:
	if ai == 0 {
		goto g
	}
	afN = *(*int32)(unsafe.Add(a, uint32(e)+4))
	J6 = pi + afN
	if ai != 1 {
		goto oP
	}
	fW = J6
oQ:
	Kh = fW - 1
	afW = int32(*(*uint8)(unsafe.Add(a, uint32(Kh))))
	Ki = fW - 2
	afX = int32(*(*uint8)(unsafe.Add(a, uint32(Ki))))
	*(*uint8)(unsafe.Add(a, uint32(Kh))) = uint8(afX)
	Kj = fW - 3
	afY = int32(*(*uint8)(unsafe.Add(a, uint32(Kj))))
	Kk = fW - 4
	afZ = int32(*(*uint8)(unsafe.Add(a, uint32(Kk))))
	*(*uint8)(unsafe.Add(a, uint32(Kj))) = uint8(afZ)
	*(*uint8)(unsafe.Add(a, uint32(Ki))) = uint8(afY)
	*(*uint8)(unsafe.Add(a, uint32(Kk))) = uint8(afW)
	goto g
oP:
	bN = J6
	J7 = ai & -2
oR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J8 = bN - 1
	afO = int32(*(*uint8)(unsafe.Add(a, uint32(J8))))
	J9 = 2
	Ka = bN - J9
	afP = int32(*(*uint8)(unsafe.Add(a, uint32(Ka))))
	*(*uint8)(unsafe.Add(a, uint32(J8))) = uint8(afP)
	Kb = bN - 3
	afQ = int32(*(*uint8)(unsafe.Add(a, uint32(Kb))))
	Kc = bN - 4
	afR = int32(*(*uint8)(unsafe.Add(a, uint32(Kc))))
	*(*uint8)(unsafe.Add(a, uint32(Kb))) = uint8(afR)
	*(*uint8)(unsafe.Add(a, uint32(Ka))) = uint8(afQ)
	*(*uint8)(unsafe.Add(a, uint32(Kc))) = uint8(afO)
	Kd = bN - 5
	afS = int32(*(*uint8)(unsafe.Add(a, uint32(Kd))))
	Ke = bN - 6
	afT = int32(*(*uint8)(unsafe.Add(a, uint32(Ke))))
	*(*uint8)(unsafe.Add(a, uint32(Kd))) = uint8(afT)
	Kf = bN - 7
	afU = int32(*(*uint8)(unsafe.Add(a, uint32(Kf))))
	*(*uint8)(unsafe.Add(a, uint32(Ke))) = uint8(afU)
	ja = bN - 8
	afV = int32(*(*uint8)(unsafe.Add(a, uint32(ja))))
	*(*uint8)(unsafe.Add(a, uint32(Kf))) = uint8(afV)
	*(*uint8)(unsafe.Add(a, uint32(ja))) = uint8(afS)
	Kg = J7 - J9
	if Kg != 0 {
		bN = ja
		J7 = Kg
		goto oR
	}
	if ai&1 == 0 {
		goto g
	}
	fW = ja
	goto oQ
oK:
	if ai == 0 {
		goto g
	}
	Kq = ai & 3
	af6 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Kr = pi + af6
	if 4 <= uint32(ai) {
		goto oS
	}
	KC = Kr
oT:
	fX = KC - 2
	KD = Kq
oU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	KE = 1
	KF = fX + KE
	agf = int32(*(*uint8)(unsafe.Add(a, uint32(KF))))
	agg = int32(*(*uint8)(unsafe.Add(a, uint32(fX))))
	*(*uint8)(unsafe.Add(a, uint32(KF))) = uint8(agg)
	*(*uint8)(unsafe.Add(a, uint32(fX))) = uint8(agf)
	KG = KD - KE
	if KG != 0 {
		fX = fX - 2
		KD = KG
		goto oU
	}
	goto g
oS:
	bO = Kr
	Ks = ai & -4
oV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Kt = bO - 1
	af7 = int32(*(*uint8)(unsafe.Add(a, uint32(Kt))))
	Ku = bO - 2
	af8 = int32(*(*uint8)(unsafe.Add(a, uint32(Ku))))
	*(*uint8)(unsafe.Add(a, uint32(Kt))) = uint8(af8)
	*(*uint8)(unsafe.Add(a, uint32(Ku))) = uint8(af7)
	Kv = bO - 3
	af9 = int32(*(*uint8)(unsafe.Add(a, uint32(Kv))))
	Kw = 4
	Kx = bO - Kw
	aga = int32(*(*uint8)(unsafe.Add(a, uint32(Kx))))
	*(*uint8)(unsafe.Add(a, uint32(Kv))) = uint8(aga)
	*(*uint8)(unsafe.Add(a, uint32(Kx))) = uint8(af9)
	Ky = bO - 5
	agb = int32(*(*uint8)(unsafe.Add(a, uint32(Ky))))
	Kz = bO - 6
	agc = int32(*(*uint8)(unsafe.Add(a, uint32(Kz))))
	*(*uint8)(unsafe.Add(a, uint32(Ky))) = uint8(agc)
	*(*uint8)(unsafe.Add(a, uint32(Kz))) = uint8(agb)
	KA = bO - 7
	agd = int32(*(*uint8)(unsafe.Add(a, uint32(KA))))
	jb = bO - 8
	age = int32(*(*uint8)(unsafe.Add(a, uint32(jb))))
	*(*uint8)(unsafe.Add(a, uint32(KA))) = uint8(age)
	*(*uint8)(unsafe.Add(a, uint32(jb))) = uint8(agd)
	KB = Ks - Kw
	if KB != 0 {
		bO = jb
		Ks = KB
		goto oV
	}
	if Kq == 0 {
		goto g
	}
	KC = jb
	goto oT
oL:
	pj = KH
	KI = ai & -2
oW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	KJ = pj - 4
	agi = *(*int32)(unsafe.Add(a, uint32(KJ)))
	KK = 16
	*(*int32)(unsafe.Add(a, uint32(KJ))) = base.I32_rotl(agi, KK)
	jc = pj - 8
	agj = *(*int32)(unsafe.Add(a, uint32(jc)))
	*(*int32)(unsafe.Add(a, uint32(jc))) = base.I32_rotl(agj, KK)
	KL = KI - 2
	if KL != 0 {
		pj = jc
		KI = KL
		goto oW
	}
	if ai&1 == 0 {
		goto g
	}
	KM = jc
	goto oM
gt:
	agl = *(*int32)(unsafe.Add(a, uint32(d)+396))
	KP = agl + 1
	agm = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if agm != 16 {
		goto aq
	}
	agn = *(*int32)(unsafe.Add(a, uint32(e)))
	ago = int32(*(*uint8)(unsafe.Add(a, uint32(e)+10)))
	jd = agn * ago
	if jd == 0 {
		goto aq
	}
	KQ = jd & 3
	if 4 <= uint32(jd) {
		goto oX
	}
	K2 = KP
oY:
	K3 = KQ
	fY = K2
oZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K4 = 1
	K5 = fY + K4
	agx = int32(*(*uint8)(unsafe.Add(a, uint32(K5))))
	agy = int32(*(*uint8)(unsafe.Add(a, uint32(fY))))
	*(*uint8)(unsafe.Add(a, uint32(K5))) = uint8(agy)
	*(*uint8)(unsafe.Add(a, uint32(fY))) = uint8(agx)
	K6 = K3 - K4
	if K6 != 0 {
		K3 = K6
		fY = fY + 2
		goto oZ
	}
aq:
	agz = *(*int32)(unsafe.Add(a, uint32(d)+224))
	K7 = agz
	goto gu
oX:
	aU = KP
	KR = jd & -4
o0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	KS = aU + 1
	agp = int32(*(*uint8)(unsafe.Add(a, uint32(KS))))
	agq = int32(*(*uint8)(unsafe.Add(a, uint32(aU))))
	*(*uint8)(unsafe.Add(a, uint32(KS))) = uint8(agq)
	*(*uint8)(unsafe.Add(a, uint32(aU))) = uint8(agp)
	KT = aU + 2
	agr = int32(*(*uint8)(unsafe.Add(a, uint32(KT))))
	KU = aU + 3
	ags = int32(*(*uint8)(unsafe.Add(a, uint32(KU))))
	*(*uint8)(unsafe.Add(a, uint32(KT))) = uint8(ags)
	*(*uint8)(unsafe.Add(a, uint32(KU))) = uint8(agr)
	KV = 4
	KW = aU + KV
	agt = int32(*(*uint8)(unsafe.Add(a, uint32(KW))))
	KX = aU + 5
	agu = int32(*(*uint8)(unsafe.Add(a, uint32(KX))))
	*(*uint8)(unsafe.Add(a, uint32(KW))) = uint8(agu)
	*(*uint8)(unsafe.Add(a, uint32(KX))) = uint8(agt)
	KY = aU + 6
	agv = int32(*(*uint8)(unsafe.Add(a, uint32(KY))))
	KZ = aU + 7
	agw = int32(*(*uint8)(unsafe.Add(a, uint32(KZ))))
	*(*uint8)(unsafe.Add(a, uint32(KY))) = uint8(agw)
	*(*uint8)(unsafe.Add(a, uint32(KZ))) = uint8(agv)
	K0 = aU + 8
	K1 = KR - KV
	if K1 != 0 {
		aU = K0
		KR = K1
		goto o0
	}
	if KQ == 0 {
		goto aq
	}
	K2 = K0
	goto oY
gv:
	K8 = *(*int32)(unsafe.Add(a, uint32(d)+200))
	if K8 != 0 {
		goto o1
	}
o2:
	K9 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+212)))
	if K9 != 0 {
		goto o3
	}
o4:
	pk = int32(*(*uint8)(unsafe.Add(a, uint32(d)+213)))
	if pk == 0 {
		goto o5
	}
	*(*uint8)(unsafe.Add(a, uint32(e)+10)) = uint8(pk)
	La = pk
o6:
	agD = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	Lb = La * agD
	*(*uint8)(unsafe.Add(a, uint32(e)+11)) = uint8(Lb)
	Lc = *(*int32)(unsafe.Add(a, uint32(e)))
	pl = Lb & 255
	if 8 <= uint32(pl) {
		goto o7
	}
	Ld = int32(uint32(pl*Lc+7) >> 3)
o8:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = Ld
	goto gw
o1:
	agA = *(*int32)(unsafe.Add(a, uint32(d)+396))
	m.StepsLeft = b - 1
	m.T0[K8].(func(*base.Module, int32, int32, int32))(m, d, e, agA+1)
	a = m.M
	b = m.StepsLeft
	agB = m.ExcPending
	if agB != 0 {
		g = w
		f = x
		goto a
	}
	goto o2
o3:
	*(*uint8)(unsafe.Add(a, uint32(e)+9)) = uint8(K9)
	goto o4
o5:
	agC = int32(*(*uint8)(unsafe.Add(a, uint32(e)+10)))
	La = agC
	goto o6
o7:
	Ld = Lc * int32(uint32(pl)>>3)
	goto o8
eY:
	*(*uint8)(unsafe.Add(a, uint32(d)+447)) = uint8(pm)
	agE = int32(*(*uint8)(unsafe.Add(a, uint32(d)+446)))
	if uint32(pm) <= uint32(agE) {
		goto eZ
	}
	m.StepsLeft = b - 1
	Fn13645(m, d, 8413191)
	a = m.M
	b = m.StepsLeft
	agF = m.ExcPending
	if agF != 0 {
		g = w
		f = x
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aW:
	if gN != 0 {
		goto o9
	}
pa:
	ep = w
	eq = x
	bU = d
	jq = aj
	jr = ao
	js = ap
	jt = aq
	ju = ar
	jv = as
	jw = at
	jx = au
	jy = av
	jz = G
	jA = aw
	jB = ax
	jC = ay
	jD = az
	goto aX
e0:
	bs = 0
	bt = G + 4
	agH = *(*int32)(unsafe.Add(a, uint32(d)+396))
	bP = agH + 1
	if base.B2i32(bt == bs)|base.B2i32(bP == bs) == bs {
		goto pb
	}
pc:
	goto e1
pb:
	agI = m.G0
	ec = agI - 16
	aV = *(*int32)(unsafe.Add(a, uint32(bt)))
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(eb)+uint32(_consts[5]))))
	al = aV * bQ
	pn = int32(*(*uint8)(unsafe.Add(a, uint32(bt)+11)))
	switch pn - 1 {
	case 0:
		goto pd
	case 1:
		goto pe
	default:
	case 3:
		goto pf
	}
	if aV == 0 {
		Mm = pn
		goto pg
	}
	aF = int32(uint32(pn) >> 3)
	L0 = 0
	en = L0 - aF
	pN = 1
	if uint32(bQ) <= uint32(pN) {
		goto ph
	}
	pO = bQ
pi:
	L3 = 3
	L4 = pO & L3
	Ma = 1
	pP = bP + (al-Ma)*aF
	pQ = bP + (aV-Ma)*aF
	Mb = bs
pj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Mc = 0
	eo = base.B2i32(aF == Mc)
	if eo == Mc {
		goto pk
	}
pl:
	if base.B2i32(uint32(eb-4) < uint32(L3)) == 0 {
		goto pm
	}
	Mg = pP
pn:
	Mh = L4
	pS = Mg
po:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if eo == 0 {
		goto pp
	}
pq:
	Mi = pS + en
	Mj = Mh - 1
	if Mj != 0 {
		Mh = Mj
		pS = Mi
		goto po
	}
	Mk = Mi
pr:
	Ml = Mb + 1
	ahj = *(*int32)(unsafe.Add(a, uint32(bt)))
	if uint32(Ml) < uint32(ahj) {
		pP = Mk
		pQ = pQ + en
		Mb = Ml
		goto pj
	}
y:
	ahk = int32(*(*uint8)(unsafe.Add(a, uint32(bt)+11)))
	Mm = ahk
pg:
	*(*int32)(unsafe.Add(a, uint32(bt))) = al
	pT = Mm & 255
	if 8 <= uint32(pT) {
		goto ps
	}
	Mn = int32(uint32(pT*al+7) >> 3)
pt:
	*(*int32)(unsafe.Add(a, uint32(bt)+4)) = Mn
	goto pc
pf:
	LL = 4
	LM = aV << 2 & LL
	if je&65536 != 0 {
		goto pu
	}
	pF = 4
	LO = LM
	LP = al << 2 & pF
	f5 = 0
	bT = pF
	f6 = pF
pv:
	if aV == 0 {
		goto y
	}
	ej = 1
	if uint32(bQ) <= uint32(ej) {
		goto pw
	}
	pG = bQ
px:
	pH = bP + int32(uint32(al-ej)>>(uint(ej)%32))
	f7 = LO
	pI = LP
	pJ = bP + int32(uint32(aV-ej)>>(uint(ej)%32))
	LQ = bs
py:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ag7 = int32(*(*uint8)(unsafe.Add(a, uint32(pJ))))
	pK = int32(uint32(ag7)>>(uint(f7)%32)) & 15
	if base.B2i32(eb == 6) == 0 {
		goto pz
	}
	jp = pH
	em = pI
pA:
	ahe = int32(*(*uint8)(unsafe.Add(a, uint32(jp))))
	ahf = int32(int64(ahe&int32(base.Ui32(int32(3855))>>(uint(4-em)%32))) | int64(pK<<(uint(em)%32)))
	*(*uint8)(unsafe.Add(a, uint32(jp))) = uint8(ahf)
	ahg = base.B2i32(em == bT)
	if em == bT {
		goto pB
	}
	LV = em + f6
pC:
	LW = jp - ahg
	LX = LV
pD:
	ahh = base.B2i32(f7 == bT)
	if f7 == bT {
		goto pE
	}
	LY = f7 + f6
pF:
	LZ = LQ + 1
	ahi = *(*int32)(unsafe.Add(a, uint32(bt)))
	if uint32(LZ) < uint32(ahi) {
		pH = LW
		f7 = LY
		pI = LX
		pJ = pJ - ahh
		LQ = LZ
		goto py
	}
	goto y
pe:
	px = 6
	Lw = (aV<<1 + px) & px
	if je&65536 != 0 {
		goto pG
	}
	ji = 6
	Ly = Lw ^ ji
	Lz = (al<<1 + ji ^ -1) & ji
	f2 = 0
	bS = ji
	f3 = 2
pH:
	if aV == 0 {
		goto y
	}
	jj = 1
	LA = 2
	if uint32(bQ) <= uint32(jj) {
		goto pI
	}
	py = bQ
pJ:
	pz = bP + int32(uint32(al-jj)>>(uint(LA)%32))
	f4 = Ly
	pA = Lz
	pB = bP + int32(uint32(aV-jj)>>(uint(LA)%32))
	LB = bs
pK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	agV = int32(*(*uint8)(unsafe.Add(a, uint32(pB))))
	pC = int32(uint32(agV)>>(uint(f4)%32)) & 3
	if base.B2i32(eb == 6) == 0 {
		goto pL
	}
	jm = pz
	ei = pA
pM:
	ag2 = int32(*(*uint8)(unsafe.Add(a, uint32(jm))))
	ag3 = int32(int64(ag2&int32(base.Ui32(int32(16191))>>(uint(6-ei)%32))) | int64(pC<<(uint(ei)%32)))
	*(*uint8)(unsafe.Add(a, uint32(jm))) = uint8(ag3)
	ag4 = base.B2i32(ei == bS)
	if ei == bS {
		goto pN
	}
	LG = ei + f3
pO:
	LH = jm - ag4
	LI = LG
pP:
	ag5 = base.B2i32(f4 == bS)
	if f4 == bS {
		goto pQ
	}
	LJ = f4 + f3
pR:
	LK = LB + 1
	ag6 = *(*int32)(unsafe.Add(a, uint32(bt)))
	if uint32(LK) < uint32(ag6) {
		pz = LH
		f4 = LJ
		pA = LI
		pB = pB - ag5
		LB = LK
		goto pK
	}
	goto y
pd:
	Lf = 7
	Lg = aV - 1
	Lh = Lg & Lf
	if je&65536 != 0 {
		goto pS
	}
	po = 7
	Li = 0
	Lj = Lh ^ po
	Lk = (Li - al) & po
	fZ = Li
	bR = po
	f0 = 1
pT:
	if aV == 0 {
		goto y
	}
	pp = 1
	Ll = 3
	if uint32(bQ) <= uint32(pp) {
		goto pU
	}
	pq = bQ
pV:
	pr = bP + int32(uint32(al-pp)>>(uint(Ll)%32))
	f1 = Lj
	ps = Lk
	pt = bP + int32(uint32(Lg)>>(uint(Ll)%32))
	Lm = bs
pW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	agJ = int32(*(*uint8)(unsafe.Add(a, uint32(pt))))
	pu = int32(uint32(agJ)>>(uint(f1)%32)) & 1
	if base.B2i32(eb == 6) == 0 {
		goto pX
	}
	jh = pr
	ef = ps
pY:
	agQ = int32(*(*uint8)(unsafe.Add(a, uint32(jh))))
	agR = int32(int64(agQ&int32(base.Ui32(int32(32639))>>(uint(7-ef)%32))) | int64(pu<<(uint(ef)%32)))
	*(*uint8)(unsafe.Add(a, uint32(jh))) = uint8(agR)
	agS = base.B2i32(ef == bR)
	if ef == bR {
		goto pZ
	}
	Lr = ef + f0
p0:
	Ls = jh - agS
	Lt = Lr
p1:
	agT = base.B2i32(f1 == bR)
	if f1 == bR {
		goto p2
	}
	Lu = f1 + f0
p3:
	Lv = Lm + 1
	agU = *(*int32)(unsafe.Add(a, uint32(bt)))
	if uint32(Lv) < uint32(agU) {
		pr = Ls
		f1 = Lu
		ps = Lt
		pt = pt - agT
		Lm = Lv
		goto pW
	}
	goto y
pS:
	Lj = Lh
	Lk = (al - 1) & 7
	fZ = Lf
	bR = bs
	f0 = -1
	goto pT
pU:
	pq = pp
	goto pV
pX:
	Ln = pq & 254
	jf = pr
	ed = ps
p4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	agK = int32(*(*uint8)(unsafe.Add(a, uint32(jf))))
	Lo = 32639
	Lp = 7
	agL = int32(int64(agK&int32(uint32(Lo)>>(uint(Lp-ed)%32))) | int64(pu<<(uint(ed)%32)))
	*(*uint8)(unsafe.Add(a, uint32(jf))) = uint8(agL)
	agM = base.B2i32(ed == bR)
	pv = jf - agM
	agN = int32(*(*uint8)(unsafe.Add(a, uint32(pv))))
	if ed == bR {
		goto p5
	}
	ee = ed + f0
p6:
	agO = int32(int64(agN&int32(uint32(Lo)>>(uint(Lp-ee)%32))) | int64(pu<<(uint(ee)%32)))
	*(*uint8)(unsafe.Add(a, uint32(pv))) = uint8(agO)
	agP = base.B2i32(ee == bR)
	if ee == bR {
		goto p7
	}
	jg = ee + f0
p8:
	pw = pv - agP
	Lq = Ln - 2
	if Lq != 0 {
		Ln = Lq
		jf = pw
		ed = jg
		goto p4
	}
	if pq&1 == 0 {
		Ls = pw
		Lt = jg
		goto p1
	}
	jh = pw
	ef = jg
	goto pY
p5:
	ee = fZ
	goto p6
p7:
	jg = fZ
	goto p8
pZ:
	Lr = fZ
	goto p0
p2:
	Lu = fZ
	goto p3
pG:
	Lx = 6
	Ly = Lw
	Lz = (al<<1 + Lx) & Lx
	f2 = px
	bS = bs
	f3 = -2
	goto pH
pI:
	py = jj
	goto pJ
pL:
	LC = py & 254
	jk = pz
	eg = pA
p9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	agW = int32(*(*uint8)(unsafe.Add(a, uint32(jk))))
	LD = 16191
	LE = 6
	agX = int32(int64(agW&int32(uint32(LD)>>(uint(LE-eg)%32))) | int64(pC<<(uint(eg)%32)))
	*(*uint8)(unsafe.Add(a, uint32(jk))) = uint8(agX)
	agY = base.B2i32(eg == bS)
	pD = jk - agY
	agZ = int32(*(*uint8)(unsafe.Add(a, uint32(pD))))
	if eg == bS {
		goto qa
	}
	eh = eg + f3
qb:
	ag0 = int32(int64(agZ&int32(uint32(LD)>>(uint(LE-eh)%32))) | int64(pC<<(uint(eh)%32)))
	*(*uint8)(unsafe.Add(a, uint32(pD))) = uint8(ag0)
	ag1 = base.B2i32(eh == bS)
	if eh == bS {
		goto qc
	}
	jl = eh + f3
qd:
	pE = pD - ag1
	LF = LC - 2
	if LF != 0 {
		LC = LF
		jk = pE
		eg = jl
		goto p9
	}
	if py&1 == 0 {
		LH = pE
		LI = jl
		goto pP
	}
	jm = pE
	ei = jl
	goto pM
qa:
	eh = f2
	goto qb
qc:
	jl = f2
	goto qd
pN:
	LG = f2
	goto pO
pQ:
	LJ = f2
	goto pR
pu:
	LN = 4
	LO = LM ^ LN
	LP = (al ^ -1) << 2 & LN
	f5 = LL
	bT = bs
	f6 = -4
	goto pv
pw:
	pG = ej
	goto px
pz:
	LR = pG & 254
	jn = pH
	ek = pI
qe:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ag8 = int32(*(*uint8)(unsafe.Add(a, uint32(jn))))
	LS = 3855
	LT = 4
	ag9 = int32(int64(ag8&int32(uint32(LS)>>(uint(LT-ek)%32))) | int64(pK<<(uint(ek)%32)))
	*(*uint8)(unsafe.Add(a, uint32(jn))) = uint8(ag9)
	aha = base.B2i32(ek == bT)
	pL = jn - aha
	ahb = int32(*(*uint8)(unsafe.Add(a, uint32(pL))))
	if ek == bT {
		goto qf
	}
	el = ek + f6
qg:
	ahc = int32(int64(ahb&int32(uint32(LS)>>(uint(LT-el)%32))) | int64(pK<<(uint(el)%32)))
	*(*uint8)(unsafe.Add(a, uint32(pL))) = uint8(ahc)
	ahd = base.B2i32(el == bT)
	if el == bT {
		goto qh
	}
	jo = el + f6
qi:
	pM = pL - ahd
	LU = LR - 2
	if LU != 0 {
		LR = LU
		jn = pM
		ek = jo
		goto qe
	}
	if pG&1 == 0 {
		LW = pM
		LX = jo
		goto pD
	}
	jp = pM
	em = jo
	goto pA
qf:
	el = f5
	goto qg
qh:
	jo = f5
	goto qi
pB:
	LV = f5
	goto pC
pE:
	LY = f5
	goto pF
ph:
	pO = pN
	goto pi
pk:
	base.MemoryCopy(m, ec+8, pQ, aF)
	goto pl
pm:
	Md = pO & 252
	f8 = pP
qj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if eo == 0 {
		goto qk
	}
ql:
	Me = f8 + en
	if eo == 0 {
		goto qm
	}
qn:
	if eo == 0 {
		goto qo
	}
qp:
	if eo == 0 {
		goto qq
	}
qr:
	pR = Me + en + en + en
	Mf = Md - 4
	if Mf != 0 {
		Md = Mf
		f8 = pR
		goto qj
	}
	if L4 == 0 {
		Mk = pR
		goto pr
	}
	Mg = pR
	goto pn
qk:
	base.MemoryCopy(m, f8, ec+8, aF)
	goto ql
qm:
	base.MemoryCopy(m, Me, ec+8, aF)
	goto qn
qo:
	base.MemoryCopy(m, f8+(L0-aF<<(uint(pN)%32)), ec+8, aF)
	goto qp
qq:
	base.MemoryCopy(m, f8+aF*-3, ec+8, aF)
	goto qr
pp:
	base.MemoryCopy(m, pS, ec+8, aF)
	goto pq
ps:
	Mn = int32(uint32(pT)>>3) * al
	goto pt
o9:
	m.StepsLeft = b - 1
	Fn13704(m, d, gN, -1)
	a = m.M
	b = m.StepsLeft
	ahm = m.ExcPending
	if ahm != 0 {
		g = w
		f = x
		goto a
	}
	goto pa
ed:
	ahu = m.G0
	Mu = ahu - 16
	*(*int32)(unsafe.Add(a, uint32(Mu)+11)) = base.I32_rotr(int32(1229209940), int32(24))&16711935 | base.I32_rotr(int32(4456532), int32(8))
	if F == 0 {
		goto bD
	}
	Mv = *(*int32)(unsafe.Add(a, uint32(F)+724))
	if Mv == 0 {
		goto bD
	}
	Mw = *(*int32)(unsafe.Add(a, uint32(F)+728))
	Mx = 5
	gc = Mw + Mv*Mx - Mx
qs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ahv = *(*int32)(unsafe.Add(a, uint32(Mu)+11))
	ahw = *(*int32)(unsafe.Add(a, uint32(gc)))
	if ahv == ahw {
		goto qt
	}
	if uint32(Mw) < uint32(gc) {
		gc = gc - 5
		goto qs
	}
bD:
	My = 0
qu:
	if My == 0 {
		goto qv
	}
qw:
	ahF = int32(*(*uint8)(unsafe.Add(a, uint32(F)+439)))
	if ahF != 3 {
		goto ar
	}
	ahG = *(*int32)(unsafe.Add(a, uint32(F)+428))
	ahH = int32(*(*uint16)(unsafe.Add(a, uint32(F)+424)))
	if ahG < ahH {
		goto ar
	}
	m.StepsLeft = b - 1
	Fn13649(m, F, 8643472)
	a = m.M
	b = m.StepsLeft
	ahI = m.ExcPending
	if ahI != 0 {
		g = ba
		f = q
		goto a
	}
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	p6 = Fn13698(m, F)
	a = m.M
	b = m.StepsLeft
	ahJ = m.ExcPending
	if ahJ != 0 {
		g = ba
		f = q
		goto a
	}
	p7 = *(*int32)(unsafe.Add(a, uint32(F)+388))
	if p7 == 1229209940 {
		goto bE
	}
	ahK = *(*int32)(unsafe.Add(a, uint32(F)+216))
	*(*int32)(unsafe.Add(a, uint32(F)+216)) = ahK | 8200
	if p7 != 1229472850 {
		goto qx
	}
	m.StepsLeft = b - 1
	Fn13703(m, F, 0, p6)
	a = m.M
	b = m.StepsLeft
	ahM = m.ExcPending
	if ahM != 0 {
		g = ba
		f = q
		goto a
	}
bF:
	ahO = int32(*(*uint8)(unsafe.Add(a, uint32(F)+216)))
	if ahO&16 == 0 {
		goto ar
	}
	goto ee
qt:
	ahx = int32(*(*uint8)(unsafe.Add(a, uint32(gc+4))))
	My = ahx
	goto qu
qv:
	ahy = int32(*(*uint8)(unsafe.Add(a, uint32(F)+220)))
	if ahy&8 != 0 {
		goto bG
	}
	Mz = 0
	m.StepsLeft = b - 1
	Fn13710(m, F, Mz, Mz)
	a = m.M
	b = m.StepsLeft
	ahz = m.ExcPending
	if ahz != 0 {
		g = ba
		f = q
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(F)+244)) = 0
	MA = *(*int32)(unsafe.Add(a, uint32(F)+220))
	if MA&8 != 0 {
		goto bG
	}
	MB = 8
	*(*int32)(unsafe.Add(a, uint32(F)+220)) = MA | MB
	ahA = *(*int32)(unsafe.Add(a, uint32(F)+216))
	*(*int32)(unsafe.Add(a, uint32(F)+216)) = ahA | MB
bG:
	ahB = *(*int32)(unsafe.Add(a, uint32(F)+228))
	if ahB == 1229209940 {
		goto qy
	}
qz:
	goto qw
qy:
	M2 = 0
	*(*int64)(unsafe.Add(a, uint32(F)+244)) = M2
	MC = 0
	*(*int32)(unsafe.Add(a, uint32(F)+236)) = MC
	*(*int64)(unsafe.Add(a, uint32(F)+228)) = M2
	ahC = *(*int32)(unsafe.Add(a, uint32(F)+412))
	m.StepsLeft = b - 1
	ahD = Fn13700(m, F, ahC, MC)
	a = m.M
	b = m.StepsLeft
	ahE = m.ExcPending
	if ahE != 0 {
		g = ba
		f = q
		goto a
	}
	goto qz
bE:
	m.StepsLeft = b - 1
	Fn13699(m, F, p6)
	a = m.M
	b = m.StepsLeft
	ahN = m.ExcPending
	if ahN != 0 {
		g = ba
		f = q
		goto a
	}
	goto bF
qx:
	if p7 != 1229278788 {
		goto bE
	}
	m.StepsLeft = b - 1
	Fn13703(m, F, 0, p6)
	a = m.M
	b = m.StepsLeft
	ahL = m.ExcPending
	if ahL != 0 {
		g = ba
		f = q
		goto a
	}
	goto bF
eg:
	MG = 256
	if es <= MG {
		goto qA
	}
	MH = es
qB:
	p9 = aa + es<<2 + 3088
	qa = MH - es
qC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if qa == 0 {
		MK = MF
		goto av
	}
	MI = 1
	*(*int32)(unsafe.Add(a, uint32(p9))) = MI
	p9 = p9 + 4
	qa = qa - MI
	goto qC
qA:
	MH = MG
	goto qB
G:
	gg = ba
	jJ = er
	C = q
	jK = bV
	gh = aa
	jL = aa
	gi = bV
	gj = er
	gk = f9
	gl = ga
	gm = gb
	gn = p5
	goto T
bV:
	jF = 0
qD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aie = *(*int32)(unsafe.Add(a, uint32(q)+68))
	if uint32(aie) <= uint32(jF) {
		goto G
	}
	MP = jF << 2
	MQ = 0
	qh = MQ
	jG = MQ
qE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aif = *(*int32)(unsafe.Add(a, uint32(q)+72))
	if uint32(qh) < uint32(aif) {
		goto qF
	}
	jF = jF + 1
	goto qD
bU:
	ge = 0
qG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ah6 = *(*int32)(unsafe.Add(a, uint32(q)+68))
	if uint32(ah6) <= uint32(ge) {
		goto G
	}
	ML = 2
	MM = 0
	qd = MM
	qe = ML
	qf = MM
qH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ah7 = *(*int32)(unsafe.Add(a, uint32(q)+72))
	if !(uint32(qf) < uint32(ah7)) {
		ge = ge + 1
		goto qG
	}
	ah8 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[6])))
	MN = 2
	ah9 = *(*int32)(unsafe.Add(a, uint32(ah8+ge<<(uint(MN)%32))))
	aia = *(*int32)(unsafe.Add(a, uint32(bV+ge<<(uint(ML)%32))))
	qg = aia + qe
	MO = 1
	aib = int32(*(*uint8)(unsafe.Add(a, uint32(qg-MO))))
	aic = int32(*(*uint8)(unsafe.Add(a, uint32(qg-MN))))
	aid = int32(*(*uint8)(unsafe.Add(a, uint32(qg))))
	*(*int32)(unsafe.Add(a, uint32(ah9+qd))) = aib<<8 | aic<<16 | aid
	qd = qd + 4
	qe = qe + 3
	qf = qf + MO
	goto qH
qF:
	aig = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[6])))
	aih = *(*int32)(unsafe.Add(a, uint32(aig+MP)))
	aii = *(*int32)(unsafe.Add(a, uint32(bV+MP)))
	jH = aii + jG
	aij = int32(*(*uint8)(unsafe.Add(a, uint32(jH+3))))
	aik = int32(*(*uint8)(unsafe.Add(a, uint32(jH))))
	MR = 1
	ail = int32(*(*uint8)(unsafe.Add(a, uint32(jH+MR))))
	aim = int32(*(*uint8)(unsafe.Add(a, uint32(jH+2))))
	*(*int32)(unsafe.Add(a, uint32(aih+jG))) = (aij^-1)&254<<23 | aik<<16 | ail<<8 | aim
	qh = qh + MR
	jG = jG + 4
	goto qE
bY:
	aiq = *(*int32)(unsafe.Add(a, uint32(aa)))
	air = *(*int32)(unsafe.Add(a, uint32(aiq+MS)))
	ais = *(*int32)(unsafe.Add(a, uint32(bV+MS)))
	MT = int32(*(*uint8)(unsafe.Add(a, uint32(ais+gf))))
	*(*uint8)(unsafe.Add(a, uint32(air+gf))) = uint8(MT)
	*(*int32)(unsafe.Add(a, uint32(MK+MT<<2))) = 0
	gf = gf + 1
	goto bX
bQ:
	*(*int32)(unsafe.Add(a, uint32(C)+260)) = gi
	*(*int32)(unsafe.Add(a, uint32(C)+264)) = gj
	*(*int32)(unsafe.Add(a, uint32(C)+268)) = gk
	*(*int32)(unsafe.Add(a, uint32(C)+276)) = gh
	*(*int32)(unsafe.Add(a, uint32(C)+280)) = gl
	*(*int32)(unsafe.Add(a, uint32(C)+284)) = gm
	aiu = gn & 1
	*(*uint8)(unsafe.Add(a, uint32(C)+275)) = uint8(aiu)
	aiv = *(*int32)(unsafe.Add(a, uint32(C)+32))
	m.StepsLeft = b - 1
	Fn4936(m, aiv)
	a = m.M
	b = m.StepsLeft
	aiw = m.ExcPending
	if aiw != 0 {
		g = gg
		f = C
		goto a
	}
	goto bR
bS:
	*(*int32)(unsafe.Add(a, uint32(C)+264)) = gj
	*(*int32)(unsafe.Add(a, uint32(C)+260)) = gi
	*(*int32)(unsafe.Add(a, uint32(C)+268)) = gk
	*(*int32)(unsafe.Add(a, uint32(C)+276)) = gh
	*(*int32)(unsafe.Add(a, uint32(C)+280)) = gl
	*(*int32)(unsafe.Add(a, uint32(C)+284)) = gm
	aix = gn & 1
	*(*uint8)(unsafe.Add(a, uint32(C)+275)) = uint8(aix)
	m.StepsLeft = b - 1
	Fn4936(m, jJ)
	a = m.M
	b = m.StepsLeft
	aiy = m.ExcPending
	if aiy != 0 {
		g = gg
		f = C
		goto a
	}
	goto bT
bO:
	MU = int32(aiM)
	m.G0 = f
	MV = *(*int32)(unsafe.Add(a, uint32(MU+4)))
	qi = *(*int32)(unsafe.Add(a, uint32(MU)))
	MW = f + 8
	qj = 0
	MX = *(*int32)(unsafe.Add(a, uint32(qi)+4))
	if base.B2i32(MX == qj)|base.B2i32(MW == qj) == qj {
		goto qI
	}
	base.Wasm_trap_unreachable()
	for {
	}
qJ:
	if qk != 0 {
		goto qK
	}
	m.StepsLeft = b - 1
	Fn17474(m, qi, MV)
	a = m.M
	b = m.StepsLeft
	aiK = m.ExcPending
	if aiK != 0 {
		goto bP
	}
	base.Wasm_trap_unreachable()
	for {
	}
qI:
	aiC = *(*int32)(unsafe.Add(a, uint32(qi)))
	if aiC == MW {
		goto qL
	}
	qk = 0
qM:
	goto qJ
qL:
	qk = MX
	goto qM
qK:
	aiD = *(*int32)(unsafe.Add(a, uint32(f)+284))
	aiE = *(*int32)(unsafe.Add(a, uint32(f)+280))
	aiF = *(*int32)(unsafe.Add(a, uint32(f)+276))
	aiG = int32(*(*uint8)(unsafe.Add(a, uint32(f)+275)))
	aiH = *(*int32)(unsafe.Add(a, uint32(f)+268))
	aiI = *(*int32)(unsafe.Add(a, uint32(f)+264))
	aiJ = *(*int32)(unsafe.Add(a, uint32(f)+260))
	i = g
	c = f
	qm = qk
	Q = aiF
	gp = MV
	l = aiJ
	o = aiI
	p = aiH
	K = aiE
	L = aiD
	c5 = aiG
	goto bH
}
func Fn15322(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var i, b, j, d, e, k, l, n, f, o, g, p, q, r, s, t int32
	var h, u int32
	i = m.G0
	b = i - 752
	m.G0 = b
	j = *(*int32)(unsafe.Add(a, _consts[7]))
	if j != 0 {
		goto c
	}
d:
	m.G0 = b + 752
	m.StepsLeft = c
	return
c:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	*(*int64)(unsafe.Add(a, uint32(b)+740)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+736)) = 700
	d = 0
	*(*int32)(unsafe.Add(a, uint32(b)+728)) = d
	*(*uint16)(unsafe.Add(a, uint32(b)+748)) = uint16(d)
	*(*int32)(unsafe.Add(a, uint32(b)+732)) = b + 16
	e = b + 728
	m.StepsLeft = c - 1
	Fn15336(m, e, l1, l2)
	a = m.M
	c = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, _consts[7]))
	n = *(*int32)(unsafe.Add(a, _consts[8]))
	f = *(*int32)(unsafe.Add(a, uint32(b)+732))
	if f == 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+744))
	g = 0
	*(*uint8)(unsafe.Add(a, uint32(f+o))) = uint8(g)
	p = *(*int32)(unsafe.Add(a, uint32(b)+740))
	if p == g {
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+749)))
	if q&4 != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	r = Fn15350(m, e)
	a = m.M
	c = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	h = r
e:
	m.StepsLeft = c - 1
	m.T0[l].(func(*base.Module, int32, int32, int32))(m, n, l0, h)
	a = m.M
	c = m.StepsLeft
	u = m.ExcPending
	if u == 0 {
		goto d
	}
b:
	m.StepsLeft = c
	return
a:
	t = *(*int32)(unsafe.Add(a, uint32(b)+732))
	h = t
	goto e
}
func Fn15332(m *base.Module) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aO, b3, h, b4, b5, b6, b7, b8, b9, ca, cb, aP, cc, cd, ce, cf int32
	var aQ, cg, ch, O, n, A, ci, aR, aS, cj, ck, aT, P, o, cl, Q int32
	var R, S, aU, cm, cn, co, aV, aW, aX, T, p, B, cp, aY, aZ, cq int32
	var cr, a0, U, q, cs, V, W, X, a1, ct, cu, cv, a2, a3, a4, Y int32
	var r, C, cw, a5, a6, cx, cy, a7, Z, s, cz, aa, ab, ac, a8, cA int32
	var cB, cC, a9, ba, bb, ad, t, D, cD, bc, bd, cE, cF, be, ae, u int32
	var cG, af, ag, ah, bf, cH, cI, cJ, bg, bh, bi, ai, v, E, cK, bj int32
	var bk, cL, cM, bl, aj, w, cN, ak, al, am, bm, cO, cP, cQ, bn, bo int32
	var bp, cR, bq, cS, cT, br, cU, bs, cV, cW, cX, cY, cZ, c0, bt, c1 int32
	var c2, c3, F, c4, c5, c6, c7, c8, an, c9, da, db, ao, dc, dd, bu int32
	var de, G, df, dg, dh, di, dj, dk, dl, dm, dn, do, dp, ap, aq, i int32
	var bv, ar, bw, as, at, au, H, bx, av, aw, dq, dr, by, ax, x, j int32
	var bz, ay, y, ds, bA, dt, g, az, du, I, bB, dv, dw, J, bC, bD int32
	var bE, dx, bF, dy, dz, k, aA, z, dA, bG, dB, aB, K, dC, dD, dE int32
	var l, d, dF, c, dG, aC, bH, L, aD, bI, aE, bJ, aF, aG, bK, aH int32
	var bL, aI, e, bM, bN, aJ, bO, bP, bQ, bR, bS, bT, aK, bU, bV, bW int32
	var bX, f, dH, aL, aM, bY, aN int32
	var bZ, b0, b1, b2, N int64
	_, _, _, _, _, _ = ce, da, dj, dl, ds, dA
	aO = 0
	b3 = m.G0
	h = b3 - 32
	m.G0 = h
	*(*int32)(unsafe.Add(a, _consts[9])) = 1
	b4 = *(*int32)(unsafe.Add(a, _consts[10]))
	if b4 == aO {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, _consts[10])) = 1
	cd = *(*int32)(unsafe.Add(a, _consts[11]))
	if cd == 0 {
		goto p
	}
q:
	ce = 13330124
	cf = *(*int32)(unsafe.Add(a, _consts[12]))
	aQ = cf + 1
	*(*int32)(unsafe.Add(a, _consts[12])) = aQ
	cg = *(*int32)(unsafe.Add(a, _consts[13]))
	ch = *(*int32)(unsafe.Add(a, _consts[14]))
	if cg|ch != 0 {
		aL = aQ
		aM = 0
		goto r
	}
	*(*int32)(unsafe.Add(a, _consts[14])) = 1
	base.MemoryFill(m, int32(13453468), int32(0), int32(92))
	O = aO
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = O * 40
	A = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[15])))
	if A != 0 {
		goto t
	}
	aR = 0
u:
	aS = n + 13333632
	cj = int32(*(*int8)(unsafe.Add(a, uint32(A))))
	ck = base.I32_rem_s(aR+cj, int32(23))
	aT = ck << 2
	P = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[16])))
	if P != 0 {
		goto v
	}
w:
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[17]))) = P
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[18]))) = 0
	*(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[16]))) = aS
x:
	aX = O + 1
	if aX != 10 {
		O = aX
		goto s
	}
	T = 0
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = T * 40
	B = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[19])))
	if B != 0 {
		goto z
	}
	aY = 0
A:
	aZ = p + 13334032
	cq = int32(*(*int8)(unsafe.Add(a, uint32(B))))
	cr = base.I32_rem_s(aY+cq, int32(23))
	a0 = cr << 2
	U = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[16])))
	if U != 0 {
		goto B
	}
C:
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[20]))) = U
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[21]))) = 0
	*(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[16]))) = aZ
D:
	a4 = T + 1
	if a4 != 15 {
		T = a4
		goto y
	}
	Y = 0
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = Y * 40
	C = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[22])))
	if C != 0 {
		goto F
	}
	a5 = 0
G:
	a6 = r + 13334640
	cx = int32(*(*int8)(unsafe.Add(a, uint32(C))))
	cy = base.I32_rem_s(a5+cx, int32(23))
	a7 = cy << 2
	Z = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[16])))
	if Z != 0 {
		goto H
	}
I:
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[23]))) = Z
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[24]))) = 0
	*(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[16]))) = a6
J:
	bb = Y + 1
	if bb != 10 {
		Y = bb
		goto E
	}
	ad = 0
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = ad * 40
	D = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[25])))
	if D != 0 {
		goto L
	}
	bc = 0
M:
	bd = t + 13335040
	cE = int32(*(*int8)(unsafe.Add(a, uint32(D))))
	cF = base.I32_rem_s(bc+cE, int32(23))
	be = cF << 2
	ae = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[16])))
	if ae != 0 {
		goto N
	}
O:
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[26]))) = ae
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[27]))) = 0
	*(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[16]))) = bd
P:
	bi = ad + 1
	if bi != 36 {
		ad = bi
		goto K
	}
	ai = 0
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = ai * 40
	E = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[28])))
	if E != 0 {
		goto R
	}
	bj = 0
S:
	bk = v + 13330752
	cL = int32(*(*int8)(unsafe.Add(a, uint32(E))))
	cM = base.I32_rem_s(bj+cL, int32(23))
	bl = cM << 2
	aj = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[16])))
	if aj != 0 {
		goto T
	}
U:
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[29]))) = aj
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[30]))) = 0
	*(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[16]))) = bk
V:
	bp = ai + 1
	if bp != 72 {
		ai = bp
		goto Q
	}
	cR = *(*int32)(unsafe.Add(a, _consts[31]))
	if cR != 0 {
		goto W
	}
	bq = *(*int32)(unsafe.Add(a, _consts[32]))
	if bq == 0 {
		goto X
	}
	br = bq
Y:
	cU = *(*int32)(unsafe.Add(a, _consts[33]))
	m.StepsLeft = b - 1
	bs = m.T0[br].(func(*base.Module, int32) int32)(m, cU)
	a = m.M
	b = m.StepsLeft
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	if bs != 0 {
		f = bs
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[31])) = 1
	cW = *(*int32)(unsafe.Add(a, _consts[13]))
	if cW != 0 {
		goto e
	}
Z:
	m.StepsLeft = b - 1
	cX = Fn15332(m)
	a = m.M
	b = m.StepsLeft
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	if cX == 0 {
		goto e
	}
	f = 7
b:
	*(*int32)(unsafe.Add(a, _consts[14])) = 0
	dH = *(*int32)(unsafe.Add(a, _consts[12]))
	aL = dH
	aM = f
r:
	bY = 1
	*(*int32)(unsafe.Add(a, _consts[12])) = aL - bY
	if bY < aL {
		aN = aM
		goto f
	}
	*(*int32)(unsafe.Add(a, _consts[11])) = 0
	aN = aM
f:
	m.G0 = h + 32
	m.StepsLeft = b
	return aN
c:
	df = *(*int32)(unsafe.Add(a, _consts[34]))
	if df != 0 {
		goto aa
	}
ab:
	dn = *(*int32)(unsafe.Add(a, _consts[35]))
	m.StepsLeft = b - 1
	m.T0[dn].(func(*base.Module, int32))(m, G)
	a = m.M
	b = m.StepsLeft
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	dp = *(*int32)(unsafe.Add(a, _consts[13]))
	ap = 0
	aq = dp
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = ap * 88
	bv = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[36])))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(bv))))
	bw = int32(*(*uint8)(unsafe.Add(a, _consts[37])))
	if base.B2i32(ar == 0)|base.B2i32(ar != bw) != 0 {
		av = ar
		aw = bw
		goto g
	}
	as = bv + 1
	at = 8672934
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	if H == 0 {
		av = H
		aw = au
		goto g
	}
	bx = 1
	if H == au {
		as = as + bx
		at = at + bx
		goto ad
	}
	av = H
	aw = au
g:
	if aq == 0 {
		goto ae
	}
	ax = aq
af:
	x = *(*int32)(unsafe.Add(a, _consts[38]))
	j = i + 13329536
	if x == j {
		goto ag
	}
	if x == 0 {
		goto ah
	}
	ay = x
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	ds = base.B2i32(y != j)
	if y != j {
		goto aj
	}
	bA = 0
ak:
	if bA != 0 {
		ay = y
		goto ai
	}
	if y != j {
		g = x
		goto h
	}
	dt = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(ay)+12)) = dt
	g = x
h:
	if av-aw == 0 {
		az = g
		goto i
	}
	if g != 0 {
		goto al
	}
	az = g
i:
	*(*int32)(unsafe.Add(a, _consts[38])) = j
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[39]))) = az
	I = ax
j:
	bB = ap + 1
	if bB != 4 {
		ap = bB
		aq = I
		goto ac
	}
	if I != 0 {
		goto k
	}
	m.StepsLeft = b - 1
	dv = Fn15332(m)
	a = m.M
	b = m.StepsLeft
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	if dv == 0 {
		goto k
	}
	f = 1
	goto b
am:
	N = 0
	*(*int64)(unsafe.Add(a, _consts[40])) = N
	*(*int64)(unsafe.Add(a, _consts[41])) = N
	*(*int64)(unsafe.Add(a, _consts[42])) = N
	*(*int64)(unsafe.Add(a, _consts[43])) = N
	aN = aP
	goto f
n:
	b5 = *(*int32)(unsafe.Add(a, _consts[44]))
	if b5 == 0 {
		goto an
	}
ao:
	*(*int32)(unsafe.Add(a, _consts[43])) = 8
	b7 = *(*int32)(unsafe.Add(a, _consts[45]))
	if b7 == 0 {
		goto l
	}
	b8 = *(*int32)(unsafe.Add(a, _consts[46]))
	if b8 < 512 {
		goto l
	}
	b9 = *(*int32)(unsafe.Add(a, _consts[47]))
	if 0 < b9 {
		goto ap
	}
l:
	*(*int64)(unsafe.Add(a, _consts[45])) = 0
ap:
	ca = *(*int32)(unsafe.Add(a, _consts[48]))
	cb = *(*int32)(unsafe.Add(a, _consts[49]))
	m.StepsLeft = b - 1
	aP = m.T0[cb].(func(*base.Module, int32) int32)(m, ca)
	a = m.M
	b = m.StepsLeft
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	if aP != 0 {
		goto am
	}
	goto o
an:
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = 12139524
	m.StepsLeft = b - 1
	Fn15522(m, 4, h+16)
	a = m.M
	b = m.StepsLeft
	b6 = m.ExcPending
	if b6 == 0 {
		goto ao
	}
a:
	m.StepsLeft = b
	return 0
p:
	*(*int32)(unsafe.Add(a, _consts[11])) = 8
	goto q
t:
	m.StepsLeft = b - 1
	ci = Fn17670(m, A)
	a = m.M
	b = m.StepsLeft
	aR = ci & 1073741823
	goto u
v:
	o = P
aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cl = *(*int32)(unsafe.Add(a, uint32(o)+32))
	Q = cl
	R = A
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if S == aU {
		goto as
	}
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(S)+uint32(_consts[50]))))
	co = int32(*(*uint8)(unsafe.Add(a, uint32(aU)+uint32(_consts[50]))))
	if cn != co {
		goto at
	}
au:
	aV = 1
	Q = Q + aV
	R = R + aV
	goto ar
at:
	aW = *(*int32)(unsafe.Add(a, uint32(o)+36))
	if aW != 0 {
		o = aW
		goto aq
	}
	goto w
as:
	if S != 0 {
		goto au
	}
	cm = *(*int32)(unsafe.Add(a, uint32(o)+12))
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[18]))) = cm
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = aS
	goto x
z:
	m.StepsLeft = b - 1
	cp = Fn17670(m, B)
	a = m.M
	b = m.StepsLeft
	aY = cp & 1073741823
	goto A
B:
	q = U
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cs = *(*int32)(unsafe.Add(a, uint32(q)+32))
	V = cs
	W = B
aw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	if X == a1 {
		goto ax
	}
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(X)+uint32(_consts[50]))))
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(a1)+uint32(_consts[50]))))
	if cu != cv {
		goto ay
	}
az:
	a2 = 1
	V = V + a2
	W = W + a2
	goto aw
ay:
	a3 = *(*int32)(unsafe.Add(a, uint32(q)+36))
	if a3 != 0 {
		q = a3
		goto av
	}
	goto C
ax:
	if X != 0 {
		goto az
	}
	ct = *(*int32)(unsafe.Add(a, uint32(q)+12))
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[21]))) = ct
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = aZ
	goto D
F:
	m.StepsLeft = b - 1
	cw = Fn17670(m, C)
	a = m.M
	b = m.StepsLeft
	a5 = cw & 1073741823
	goto G
H:
	s = Z
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cz = *(*int32)(unsafe.Add(a, uint32(s)+32))
	aa = cz
	ab = C
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if ac == a8 {
		goto aC
	}
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+uint32(_consts[50]))))
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(a8)+uint32(_consts[50]))))
	if cB != cC {
		goto aD
	}
aE:
	a9 = 1
	aa = aa + a9
	ab = ab + a9
	goto aB
aD:
	ba = *(*int32)(unsafe.Add(a, uint32(s)+36))
	if ba != 0 {
		s = ba
		goto aA
	}
	goto I
aC:
	if ac != 0 {
		goto aE
	}
	cA = *(*int32)(unsafe.Add(a, uint32(s)+12))
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[24]))) = cA
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = a6
	goto J
L:
	m.StepsLeft = b - 1
	cD = Fn17670(m, D)
	a = m.M
	b = m.StepsLeft
	bc = cD & 1073741823
	goto M
N:
	u = ae
aF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cG = *(*int32)(unsafe.Add(a, uint32(u)+32))
	af = cG
	ag = D
aG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	if ah == bf {
		goto aH
	}
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+uint32(_consts[50]))))
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(bf)+uint32(_consts[50]))))
	if cI != cJ {
		goto aI
	}
aJ:
	bg = 1
	af = af + bg
	ag = ag + bg
	goto aG
aI:
	bh = *(*int32)(unsafe.Add(a, uint32(u)+36))
	if bh != 0 {
		u = bh
		goto aF
	}
	goto O
aH:
	if ah != 0 {
		goto aJ
	}
	cH = *(*int32)(unsafe.Add(a, uint32(u)+12))
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[27]))) = cH
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = bd
	goto P
R:
	m.StepsLeft = b - 1
	cK = Fn17670(m, E)
	a = m.M
	b = m.StepsLeft
	bj = cK & 1073741823
	goto S
T:
	w = aj
aK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cN = *(*int32)(unsafe.Add(a, uint32(w)+32))
	ak = cN
	al = E
aL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	if am == bm {
		goto aM
	}
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(am)+uint32(_consts[50]))))
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(bm)+uint32(_consts[50]))))
	if cP != cQ {
		goto aN
	}
aO:
	bn = 1
	ak = ak + bn
	al = al + bn
	goto aL
aN:
	bo = *(*int32)(unsafe.Add(a, uint32(w)+36))
	if bo != 0 {
		w = bo
		goto aK
	}
	goto U
aM:
	if am != 0 {
		goto aO
	}
	cO = *(*int32)(unsafe.Add(a, uint32(w)+12))
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[30]))) = cO
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = bk
	goto V
e:
	cZ = *(*int32)(unsafe.Add(a, _consts[34]))
	if cZ != 0 {
		goto aP
	}
	dd = *(*int32)(unsafe.Add(a, _consts[44]))
	m.StepsLeft = b - 1
	bu = m.T0[dd].(func(*base.Module, int32) int32)(m, 10)
	a = m.M
	b = m.StepsLeft
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	if bu != 0 {
		G = bu
		goto c
	}
	f = 7
	goto b
W:
	*(*int32)(unsafe.Add(a, _consts[31])) = 1
	goto Z
X:
	*(*int32)(unsafe.Add(a, uint32(h))) = 12139556
	m.StepsLeft = b - 1
	Fn15522(m, 18, h)
	a = m.M
	b = m.StepsLeft
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	cT = *(*int32)(unsafe.Add(a, _consts[32]))
	br = cT
	goto Y
aP:
	c0 = *(*int32)(unsafe.Add(a, _consts[51]))
	m.StepsLeft = b - 1
	bt = m.T0[c0].(func(*base.Module, int32) int32)(m, 10)
	a = m.M
	b = m.StepsLeft
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	c2 = *(*int32)(unsafe.Add(a, _consts[52]))
	if uint32(c2) <= 9 {
		goto aQ
	}
aR:
	bZ = *(*int64)(unsafe.Add(a, _consts[42]))
	if bZ <= 0 {
		goto m
	}
	b0 = int64(*(*uint32)(unsafe.Add(a, _consts[53])))
	b1 = base.I64_extend_i32_s(bt)
	if bZ-b1 <= b0 {
		goto aS
	}
	*(*int32)(unsafe.Add(a, _consts[40])) = 0
m:
	c3 = *(*int32)(unsafe.Add(a, _consts[44]))
	m.StepsLeft = b - 1
	F = m.T0[c3].(func(*base.Module, int32) int32)(m, bt)
	a = m.M
	b = m.StepsLeft
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	if F == 0 {
		goto aT
	}
	c5 = *(*int32)(unsafe.Add(a, _consts[54]))
	m.StepsLeft = b - 1
	c6 = m.T0[c5].(func(*base.Module, int32) int32)(m, F)
	a = m.M
	b = m.StepsLeft
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	c8 = *(*int32)(unsafe.Add(a, _consts[53]))
	an = c6 + c8
	*(*int32)(unsafe.Add(a, _consts[53])) = an
	c9 = *(*int32)(unsafe.Add(a, _consts[55]))
	if uint32(c9) < uint32(an) {
		goto aU
	}
aV:
	da = 13453072
	db = *(*int32)(unsafe.Add(a, _consts[56]))
	ao = db + 1
	*(*int32)(unsafe.Add(a, _consts[56])) = ao
	dc = *(*int32)(unsafe.Add(a, _consts[57]))
	if uint32(ao) <= uint32(dc) {
		G = F
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[57])) = ao
	G = F
	goto c
aQ:
	*(*int32)(unsafe.Add(a, _consts[52])) = 10
	goto aR
aS:
	*(*int32)(unsafe.Add(a, _consts[40])) = 1
	b2 = *(*int64)(unsafe.Add(a, _consts[41]))
	if base.B2i32(b2 == 0)|base.B2i32(b0 < b2-b1) != 0 {
		goto m
	}
	f = 7
	goto b
aT:
	f = 7
	goto b
aU:
	*(*int32)(unsafe.Add(a, _consts[55])) = an
	goto aV
aa:
	dg = *(*int32)(unsafe.Add(a, _consts[54]))
	m.StepsLeft = b - 1
	dh = m.T0[dg].(func(*base.Module, int32) int32)(m, G)
	a = m.M
	b = m.StepsLeft
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	dj = 13453036
	dk = *(*int32)(unsafe.Add(a, _consts[53]))
	*(*int32)(unsafe.Add(a, _consts[53])) = dk - dh
	dl = 13453072
	dm = *(*int32)(unsafe.Add(a, _consts[56]))
	*(*int32)(unsafe.Add(a, _consts[56])) = dm - 1
	goto ab
ae:
	m.StepsLeft = b - 1
	dq = Fn15332(m)
	a = m.M
	b = m.StepsLeft
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	by = *(*int32)(unsafe.Add(a, _consts[13]))
	if dq != 0 {
		I = by
		goto j
	}
	ax = by
	goto af
al:
	du = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[39]))) = du
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = j
	I = ax
	goto j
ag:
	bz = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, _consts[38])) = bz
	g = bz
	goto h
ah:
	az = 0
	goto i
aj:
	bA = y
	goto ak
k:
	J = *(*int32)(unsafe.Add(a, _consts[38]))
	if J == 0 {
		goto aW
	}
	*(*int32)(unsafe.Add(a, _consts[58])) = J
	bC = 12
	bD = *(*int32)(unsafe.Add(a, uint32(J)+4))
	if uint32(bD) <= uint32(bC) {
		goto aX
	}
	bE = bD
aY:
	*(*int32)(unsafe.Add(a, _consts[59])) = bE
	dx = *(*int32)(unsafe.Add(a, _consts[13]))
	if dx == 0 {
		goto aZ
	}
	k = J
a0:
	if k != 13330556 {
		goto a1
	}
	aB = *(*int32)(unsafe.Add(a, _consts[60]))
	*(*int32)(unsafe.Add(a, _consts[38])) = aB
	if aB != 0 {
		K = aB
		goto d
	}
a2:
	*(*int32)(unsafe.Add(a, _consts[38])) = 13330556
	*(*int32)(unsafe.Add(a, _consts[60])) = 0
a3:
	dD = *(*int32)(unsafe.Add(a, _consts[61]))
	if dD != 0 {
		goto a4
	}
a5:
	*(*int32)(unsafe.Add(a, _consts[13])) = 1
	f = 0
	goto b
aW:
	f = 1
	goto b
aX:
	bE = bC
	goto aY
aZ:
	m.StepsLeft = b - 1
	bF = Fn15332(m)
	a = m.M
	b = m.StepsLeft
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	if bF != 0 {
		f = bF
		goto b
	}
	dz = *(*int32)(unsafe.Add(a, _consts[38]))
	k = dz
	goto a0
d:
	dC = *(*int32)(unsafe.Add(a, uint32(K)+12))
	*(*int32)(unsafe.Add(a, _consts[60])) = dC
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = 13330556
	goto a3
a1:
	if k == 0 {
		goto a2
	}
	aA = k
a6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	dA = base.B2i32(z != 13330556)
	if z != 13330556 {
		goto a7
	}
	bG = 0
a8:
	if bG != 0 {
		aA = z
		goto a6
	}
	if z != 13330556 {
		K = k
		goto d
	}
	dB = *(*int32)(unsafe.Add(a, _consts[60]))
	*(*int32)(unsafe.Add(a, uint32(aA)+12)) = dB
	K = k
	goto d
a7:
	bG = z
	goto a8
a4:
	dE = *(*int32)(unsafe.Add(a, _consts[47]))
	l = *(*int32)(unsafe.Add(a, _consts[45]))
	if l != 0 {
		goto a9
	}
	d = 0
ba:
	*(*int32)(unsafe.Add(a, _consts[62])) = d
	*(*int32)(unsafe.Add(a, _consts[63])) = d
	dF = *(*int32)(unsafe.Add(a, _consts[46]))
	if d != 0 {
		goto bb
	}
	c = 0
bc:
	*(*int32)(unsafe.Add(a, _consts[64])) = c
	if 91 <= d {
		goto bd
	}
	*(*int32)(unsafe.Add(a, _consts[65])) = l
	dG = base.I32_div_s(d, int32(10))
	*(*int32)(unsafe.Add(a, _consts[66])) = dG + 1
	aC = 0
	*(*int32)(unsafe.Add(a, _consts[67])) = aC
	*(*int32)(unsafe.Add(a, _consts[68])) = aC
	if d == aC {
		bX = l
		goto be
	}
bf:
	bH = d & 7
	if bH != 0 {
		goto bg
	}
	aH = l
	bL = d
	aI = 0
bh:
	if 7 <= uint32(d-1) {
		goto bi
	}
	bV = aH
	bW = aI
bj:
	*(*int32)(unsafe.Add(a, _consts[68])) = bW
	bX = bV
be:
	*(*int32)(unsafe.Add(a, _consts[69])) = bX
	goto a5
a9:
	d = dE
	goto ba
bb:
	c = dF & -8
	goto bc
bd:
	*(*int32)(unsafe.Add(a, _consts[65])) = l
	*(*int32)(unsafe.Add(a, _consts[66])) = 10
	*(*int32)(unsafe.Add(a, _consts[67])) = 0
	goto bf
bg:
	aD = l
	aE = bH
	aF = 0
	L = aD
	bI = aE
	bJ = aF
bk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = bJ
	aG = L + c
	bK = bI - 1
	if bK != 0 {
		aD = aG
		aE = bK
		aF = L
		L = aD
		bI = aE
		bJ = aF
		goto bk
	}
	aH = aG
	bL = d & -8
	aI = aG - c
	goto bh
bi:
	e = aH
	bM = bL
	bN = aI
bl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bN
	aJ = e + c
	*(*int32)(unsafe.Add(a, uint32(aJ))) = e
	bO = e + c<<1
	*(*int32)(unsafe.Add(a, uint32(bO))) = aJ
	bP = e + c*3
	*(*int32)(unsafe.Add(a, uint32(bP))) = bO
	bQ = e + c<<2
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bP
	bR = e + c*5
	*(*int32)(unsafe.Add(a, uint32(bR))) = bQ
	bS = e + c*6
	*(*int32)(unsafe.Add(a, uint32(bS))) = bR
	bT = e + c*7
	*(*int32)(unsafe.Add(a, uint32(bT))) = bS
	aK = c + aJ + c + c + c + c + c + c
	bU = bM - 8
	if bU != 0 {
		e = aK
		bM = bU
		bN = bT
		goto bl
	}
	bV = aK
	bW = aK - c
	goto bj
}
func Fn15336(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var hr, o2, c2, o3, hs, o4, ht, hu, c, u, ad, ae, d, e, h, i int32
	var l, hv, hw, hx, o5, ev, o6, ch, c3, hy, o7, o8, o9, ew, o, hz int32
	var aq, w, q, c4, ar, J, K, L, ax, N, hA, hB, hC, hD, pa, hE int32
	var hF, ex, hG, ey, hH, hI, hJ, hK, hL, ez, c5, c6, hM, eA, pb, pc int32
	var bg, eB, pd, pe, hN, ci, pf, pg, ph, pi, bh, pj, eC, eD, eE, hO int32
	var hP, hQ, hR, hS, hT, hU, hV, eF, eG, eH, pk, pl, bi, eI, pm, pn int32
	var hW, cj, po, pp, pq, pr, bz, ps, c7, c8, c9, bA, bB, bC, bD, bE int32
	var bF, bG, bH, bI, bJ, bK, bL, bM, bN, hX, hY, aH, g, f, aS, O int32
	var z, aT, af, j, as, hZ, h0, pt, h1, pu, x, bO, h2, h3, eJ, da int32
	var pv, h4, eK, pw, px, bj, eL, py, pz, h5, ck, pA, pB, pC, pD, h6 int32
	var cl, h7, cm, eM, pE, pF, bk, eN, pG, pH, h8, cn, pI, pJ, pK, pL int32
	var h9, ia, aI, aJ, ib, eO, pM, pN, db, eP, pO, ic, ay, pP, id, ie int32
	var aU, pQ, ig, pR, pS, ih, pT, pU, pV, eQ, pW, pX, co, ii, ij, pY int32
	var pZ, p0, p1, bP, ik, il, im, in, p2, al, p3, p4, io, ip, p5, p6 int32
	var p7, eR, eS, p8, p9, qa, qb, az, dc, dd, de, iq, qc, ir, qd, qe int32
	var is, qf, it, qg, qh, qi, qj, iu, eT, bQ, iv, iw, qk, ql, ix, eU int32
	var qm, iy, qn, cp, iz, iA, qo, qp, qq, qr, bR, iB, df, ag, iC, iD int32
	var qs, qt, qu, cq, qv, qw, qx, qy, qz, qA, qB, eV, qC, qD, qE, eW int32
	var qF, qG, cr, iE, iF, qH, qI, qJ, qK, eX, qL, bl, aV, aW, eY, cs int32
	var iG, qM, qN, qO, qP, iH, qQ, qR, qS, qT, eZ, iI, e0, qU, aK, iJ int32
	var iK, iL, qV, iM, qW, iN, qX, iO, iP, iQ, e1, qY, qZ, iR, iS, q0 int32
	var iT, iU, iV, e2, q1, iW, q2, iX, q3, iY, iZ, i0, e3, q4, i1, i2 int32
	var i3, q5, q6, q7, i4, q8, q9, ra, i5, rb, i6, i7, i8, e4, rc, i9 int32
	var rd, ja, re, jb, jc, jd, e5, rf, je, jf, jg, rg, jh, rh, ji, jj int32
	var ri, rj, rk, rl, ah, aX, rm, jk, rn, jl, ro, jm, jn, jo, e6, jp int32
	var jq, rp, jr, rq, rr, rs, e7, js, rt, ru, rv, jt, e8, ju, e9, fa int32
	var rw, rx, ct, jv, jw, ry, rz, rA, rB, rC, aY, bS, rD, jx, fb, rE int32
	var jy, bT, jz, aZ, jA, fc, jB, jC, fd, rF, dg, jD, jE, jF, jG, jH int32
	var rG, y, aL, a0, jI, jJ, rH, cu, jK, rI, rJ, dh, rK, di, rL, rM int32
	var dj, jL, rN, cv, jM, rO, rP, rQ, jN, jO, rR, rS, rT, rU, jP, bU int32
	var jQ, rV, cw, jR, rW, rX, rY, rZ, jS, r0, dk, r1, jT, r2, cx, jU int32
	var r3, r4, dl, r5, cy, r6, r7, fe, jV, r8, r9, sa, sb, sc, sd, se int32
	var a1, sf, dm, jW, sg, cz, jX, sh, si, sj, sk, jY, sl, sm, dn, ff int32
	var jZ, j0, cA, j1, j2, j3, sn, so, sp, do, sq, j4, cB, fg, sr, j5 int32
	var j6, bm, dp, ss, j7, st, su, j8, dq, sv, sw, sx, sy, j9, ka, fh int32
	var sz, sA, sB, sC, A, kb, sD, fi, cC, bn, sE, sF, sG, kc, sH, kd int32
	var sI, dr, fj, fk, fl, sJ, sK, sL, bo, at, bp, cD, ke, kf, fm, sM int32
	var fn, fo, kg, kh, ki, fp, sN, kj, fq, kk, sO, au, am, av, bq, fr int32
	var sP, bV, sQ, ds, sR, sS, sT, kl, fs, ft, fu, fv, aA, dt, km, kn int32
	var fw, ko, kp, kq, kr, fx, ks, kt, sU, ku, kv, kw, kx, ky, kz, kA int32
	var kB, fy, sV, kC, fz, kD, sW, bW, cE, du, dv, fA, sX, fB, kE, sY int32
	var sZ, kF, n, cF, dw, a2, dx, fC, kG, s0, s1, s2, s3, s4, s5, s6 int32
	var s7, s8, s9, ta, tb, tc, td, fD, te, tf, cG, dy, tg, kH, dz, dA int32
	var dB, kI, kJ, kK, fE, kL, kM, kN, P, kO, kP, kQ, dC, dD, kR, kS int32
	var kT, fF, kU, kV, kW, fG, bX, th, dE, kX, kY, kZ, fH, fI, fJ, k0 int32
	var ti, k1, k2, aB, tj, k3, k4, fK, fL, tk, k5, tl, fM, k6, tm, tn int32
	var br, bY, fN, k7, to, tp, k8, fO, k9, tq, tr, ts, tt, fP, tu, tv int32
	var dF, tw, fQ, la, lb, lc, ld, dG, dH, fR, le, fS, tx, fT, an, dI int32
	var fU, lf, lg, ty, lh, li, lj, tz, tA, tB, tC, tD, fV, tE, tF, tG int32
	var tH, tI, tJ, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, tK, tL, tM int32
	var lk, aC, dJ, ll, bZ, tN, cH, cI, b0, tO, tP, tQ, tR, lm, fW, tS int32
	var fX, ln, bs, tT, fY, fZ, f0, b1, cJ, cK, lo, tU, dK, f1, cL, tV int32
	var lp, f2, tW, dL, f3, f4, lq, lr, bd, ls, tX, tY, tZ, Q, R, S int32
	var T, U, V, W, X, Y, Z, aa, aD, dM, t0, t1, lt, f5, cM, lu int32
	var lv, t2, f6, dN, lw, lx, ly, t3, t4, cN, dO, lz, f7, lA, f8, f9 int32
	var lB, t5, lC, t6, t7, dP, b2, cO, lD, t8, lE, t9, ua, lF, dQ, ub int32
	var lG, uc, ud, ue, lH, lI, ga, uf, ug, uh, ui, gb, lJ, gc, dR, lK int32
	var lL, lM, lN, uj, cP, uk, lO, cQ, gd, ul, lP, ge, lQ, dS, dT, dU int32
	var lR, um, lS, lT, dV, lU, gf, lV, lW, un, gg, lX, lY, lZ, gh, l3 int32
	var gi, k, B, C, v, t, D, E, F, ai, G, H, l4, l5, uo, l6 int32
	var up, uq, l7, ur, l8, us, ut, l9, uu, ma, uv, mb, uw, ux, mc, uy int32
	var md, uz, aE, uA, uB, uC, uD, uE, uF, uG, uH, uI, uJ, uK, uL, uM int32
	var uN, uO, uP, uQ, me, mf, uR, uS, uT, uU int32
	var mg, uV, ac, ao, gj, dW, uW, uX, dX, uY, aw, mh, mi, gk, dY, uZ int64
	var u0, dZ, u1, aM, mj, mk, d0, b3, b4, b5, b6, r, p, gl, u2, u3 int64
	var u4, u5, bt, ml, u6, mm, u7, u8, u9, mn, aF, va, mo, mp, bu, mq int64
	var gm, be, mr, ms, d1, aj, mt, gn, vb, gp, vc, mu, mv, mw, mx, d2 int64
	var my, vd, gq, gr, ve, mz, d3, gs, vf, mA, mB, mC, mD, cR, gt, gu int64
	var gv, gw, gx, gy, gz, gA, gB, mE, mF, d4, d5, mG, b7, cS, gC, mH int64
	var vg, vh, vi, mI, vj, vk, vl, vm, vn, vo, vp, vq, gD, cT, gE, mJ int64
	var vr, bv, b8, mK, mL, d6, vs, mM, d7, vt, mN, mO, mP, mQ, mR, cU int64
	var gF, mS, mT, mU, gG, mV, mW, aN, cV, b9, mX, mY, mZ, gH, gI, gJ int64
	var m0, m1, m2, gK, gL, gM, d8, m3, m4, m5, m6, d9, ea, gN, eb, m7 int64
	var m8, aG, ec, cW, vu, bw, m9, ca, ed, cX, na, nb, ee, nc, nd, ef int64
	var ne, eg, gO, eh, nf, ng, aO, nh, ei, gP, ni, nj, gQ, nk, I, ap int64
	var nl, nm, nn, no, np, nq, nr, ns, gR, gS, nt, nu, nv, nw, nx, gT int64
	var gU, ny, ej, vv, vw, nz, nA, vx, gV, nB, bx, gW, aP, nC, nD, gX int64
	var nE, nF, nG, nH, nI, gY, nJ, gZ, nK, nL, cb, nM, cc, nN, nO, ek int64
	var nP, nQ, nR, nS, nT, nU, nV, nW, el, em, nX, g0, g1, nY, vy, g2 int64
	var nZ, vz, en, vA, vB, vC, g3, n0, n1, vD, n2, n3, n4, vE, eo, vF int64
	var vG, vH, g4, n5, n6, vI, n7, g5, cd, g6, n8, vJ, n9, ce, oa, ob int64
	var ep, g7, oc, g8, od, oe, g9, ha, of, og, oh, oi, oj, ok, ol, eq int64
	var om, on, hb, oo, op, oq, or, os, ot, ou, er, ov, ow, hc, aQ, vK int64
	var ox, cY, oy, hd, cf, oz, he, hf, ab, hg, hh, cZ, cg, oA, oB, oC int64
	var bf, oD, oE, vL, c0, vM, hi, oF, oG, vN, hj, es, oH, oI, et, oJ int64
	var oK, vO, eu, oL, oM, hk, oN, s, ak, hl, by, oO, oP, oQ, oR, oS int64
	var oT, vP, oU, vQ, vR, oV, oW, oX, oY, oZ int64
	var hm, hn, ho, hp, o0, vS, vT, vU, aR, hq, o1, c1 float64
	_, _, _, _, _, _, _, _, _, _ = pi, pj, pr, pD, pL, qh, qP, tx, uL, uN
	hr = 0
	o2 = m.G0
	c2 = o2 - 176
	m.G0 = c2
	o3 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+21)))
	hs = o3 & 2
	if hs != 0 {
		goto aS
	}
	ht = hr
	hu = l2
aT:
	c = l0
	u = l1
	ad = hu
	ae = hr
	d = c2
	e = ht
	h = hs
	i = c2 + 72
	l = c2 + 96 | 1
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hv = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if hv == 37 {
		goto aU
	}
	if hv == 0 {
		goto b
	}
	hw = 37
	m.StepsLeft = b - 1
	hx = Fn17662(m, u, hw)
	a = m.M
	b = m.StepsLeft
	o5 = int32(*(*uint8)(unsafe.Add(a, uint32(hx))))
	if o5 == hw {
		goto aV
	}
	ev = 0
aW:
	if ev == 0 {
		goto aX
	}
	ch = ev
aY:
	c3 = ch - u
	hy = *(*int32)(unsafe.Add(a, uint32(c)+16))
	mg = base.I64_extend_i32_s(c3) + base.I64_extend_i32_u(hy)
	uV = int64(*(*uint32)(unsafe.Add(a, uint32(c)+8)))
	if uV <= mg {
		goto aZ
	}
	if u == ch {
		goto I
	}
	*(*uint32)(unsafe.Add(a, uint32(c)+16)) = uint32(mg)
	if c3 == 0 {
		goto I
	}
	o8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	base.MemoryCopy(m, o8+hy, u, c3)
I:
	o9 = int32(*(*uint8)(unsafe.Add(a, uint32(ch))))
	if o9 == 0 {
		goto b
	}
	ew = ch
	o = u
a0:
	hz = int32(*(*uint8)(unsafe.Add(a, uint32(ew)+1)))
	if hz != 0 {
		goto a1
	}
	me = *(*int32)(unsafe.Add(a, uint32(c)+16))
	mf = me + 1
	uR = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(uR) <= uint32(mf) {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = mf
	uT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	uU = 37
	*(*uint8)(unsafe.Add(a, uint32(uT+me))) = uint8(uU)
b:
	m.G0 = d + 176
	m.StepsLeft = b
	return
aS:
	o4 = *(*int32)(unsafe.Add(a, uint32(l2)))
	ht = o4
	hu = l2 + 4
	goto aT
aU:
	ew = u
	o = ae
	goto a0
aV:
	ev = hx
	goto aW
aX:
	m.StepsLeft = b - 1
	o6 = Fn17670(m, u)
	a = m.M
	b = m.StepsLeft
	ch = o6 + u
	goto aY
aZ:
	m.StepsLeft = b - 1
	Fn15337(m, c, u, c3)
	a = m.M
	b = m.StepsLeft
	o7 = m.ExcPending
	if o7 == 0 {
		goto I
	}
a:
	m.StepsLeft = b
	return
a1:
	aq = 0
	w = ew + 1
	ac = -1
	ao = 0
	q = ad
	c4 = hz
	ar = aq
	J = aq
	K = aq
	L = aq
	ax = aq
	N = aq
a3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hA = base.I32_extend8_s(c4)
	switch c4&255 - 32 {
	case 0, 11:
		goto a4
	case 1:
		goto a5
	default:
		aH = hA
		g = w
		r = ac
		p = ao
		f = q
		aS = aq
		O = ar
		z = J
		aT = K
		af = L
		j = ax
		as = N
	case 3:
		goto a6
	case 10:
		goto a7
	case 12:
		goto a8
	case 13:
		bG = w
		b5 = ac
		b6 = ao
		bH = q
		bI = 1
		bJ = ar
		bK = J
		bL = K
		bM = L
		bN = N
		goto p
	case 14:
		goto a9
	case 16:
		goto ba
	case 17, 18, 19, 20, 21, 22, 23, 24, 25:
		goto bb
	case 76:
		goto bc
	}
l:
	hZ = base.I32_rem_u_s(aH, int32(25))
	h0 = hZ * 7
	pt = int32(*(*int8)(unsafe.Add(a, uint32(h0)+uint32(_consts[70]))))
	if pt != aH {
		goto bd
	}
	x = hZ
be:
	bO = x * 7
	h2 = int32(*(*uint8)(unsafe.Add(a, uint32(bO)+uint32(_consts[71]))))
	switch h2 {
	case 0, 15:
		h3 = aS
		goto ae
	case 1, 2, 3:
		goto bf
	case 4:
		goto bg
	case 5, 6:
		goto bh
	case 7:
		goto bi
	case 8:
		goto bj
	case 9, 10, 14:
		goto bk
	case 11:
		goto bl
	case 12:
		goto bm
	case 13:
		goto bn
	case 16:
		eJ = aS
		da = aT
		goto af
	case 17, 18:
		goto bo
	default:
		goto b
	}
bp:
	aH = 0
	g = hX
	r = b5
	p = b6
	f = bH
	aS = aq
	O = bJ
	z = bK
	aT = bL
	af = bM
	j = bI
	as = bN
	goto l
p:
	hX = bG + 1
	hY = int32(*(*uint8)(unsafe.Add(a, uint32(bG)+1)))
	if hY != 0 {
		w = hX
		ac = b5
		ao = b6
		q = bH
		c4 = hY
		ar = bJ
		J = bK
		K = bL
		L = bM
		ax = bI
		N = bN
		goto a3
	}
	goto bp
m:
	bG = bA
	b5 = b3
	b6 = b4
	bH = bB
	bI = ax
	bJ = ar
	bK = bC
	bL = bD
	bM = bE
	bN = bF
	goto p
a9:
	eE = int32(*(*uint8)(unsafe.Add(a, uint32(w)+1)))
	if eE != 42 {
		goto bq
	}
	if h != 0 {
		goto br
	}
	u1 = int64(*(*int32)(unsafe.Add(a, uint32(q))))
	aM = u1
	bz = q + 4
q:
	ps = int32(*(*int8)(unsafe.Add(a, uint32(w)+2)))
	if aM <= -2147483648 {
		goto bs
	}
	mj = 0 - aM
bt:
	if aM < 0 {
		goto bu
	}
	mk = aM
bv:
	c7 = ps
	c8 = bz
	c9 = w + 2
	d0 = mk
ag:
	if c7 != 108 {
		goto bw
	}
	bA = c9 - 1
	b3 = d0
	b4 = ao
	bB = c8
	bC = J
	bD = K
	bE = L
	bF = N
	goto m
a7:
	if h != 0 {
		goto bx
	}
	uY = int64(*(*int32)(unsafe.Add(a, uint32(q))))
	aw = uY
	bh = q + 4
r:
	mh = 0
	if -2147483648 < aw {
		goto by
	}
	mi = mh
bz:
	pj = base.B2i32(aw < 0)
	if aw < 0 {
		goto bA
	}
	gk = aw
bB:
	if aw < 0 {
		goto bC
	}
	eC = ax
bD:
	eD = int32(*(*uint8)(unsafe.Add(a, uint32(w)+1)))
	if base.B2i32(eD == 46)|base.B2i32(eD == 108) != 0 {
		bG = w
		b5 = ac
		b6 = gk
		bH = bh
		bI = eC
		bJ = ar
		bK = J
		bL = K
		bM = L
		bN = N
		goto p
	}
	aH = base.I32_extend8_s(eD)
	g = w + 1
	r = ac
	p = gk
	f = bh
	aS = aq
	O = ar
	z = J
	aT = K
	af = L
	j = eC
	as = N
	goto l
bb:
	hE = 48
	hF = hA - hE
	ex = int32(*(*int8)(unsafe.Add(a, uint32(w)+1)))
	if uint32((ex-hE)&255) <= 9 {
		goto bE
	}
	c5 = ex
	c6 = w
	hM = hF
bF:
	gj = base.I64_extend_i32_u(hM & 2147483647)
	if c5 == 46 {
		bA = c6
		b3 = ac
		b4 = gj
		bB = q
		bC = J
		bD = K
		bE = L
		bF = N
		goto m
	}
	if c5&255 == 108 {
		bG = c6
		b5 = ac
		b6 = gj
		bH = q
		bI = ax
		bJ = ar
		bK = J
		bL = K
		bM = L
		bN = N
		goto p
	}
	aH = c5
	g = c6 + 1
	r = ac
	p = gj
	f = q
	aS = aq
	O = ar
	z = J
	aT = K
	af = L
	j = ax
	as = N
	goto l
bc:
	hB = int32(*(*uint8)(unsafe.Add(a, uint32(w)+1)))
	if hB != 108 {
		goto bG
	}
	hD = 2
	pa = int32(*(*uint8)(unsafe.Add(a, uint32(w)+2)))
	aH = base.I32_extend8_s(pa)
	g = w + hD
	r = ac
	p = ao
	f = q
	aS = hD
	O = ar
	z = J
	aT = K
	af = L
	j = ax
	as = N
	goto l
a8:
	bA = w
	b3 = ac
	b4 = ao
	bB = q
	bC = J
	bD = 44
	bE = L
	bF = N
	goto m
ba:
	bA = w
	b3 = ac
	b4 = ao
	bB = q
	bC = J
	bD = K
	bE = L
	bF = 1
	goto m
a5:
	bA = w
	b3 = ac
	b4 = ao
	bB = q
	bC = 1
	bD = K
	bE = L
	bF = N
	goto m
a6:
	bA = w
	b3 = ac
	b4 = ao
	bB = q
	bC = J
	bD = K
	bE = 1
	bF = N
	goto m
a4:
	bG = w
	b5 = ac
	b6 = ao
	bH = q
	bI = ax
	bJ = c4
	bK = J
	bL = K
	bM = L
	bN = N
	goto p
bG:
	hC = 1
	aH = base.I32_extend8_s(hB)
	g = w + hC
	r = ac
	p = ao
	f = q
	aS = hC
	O = ar
	z = J
	aT = K
	af = L
	j = ax
	as = N
	goto l
bE:
	hG = ex
	ey = w
	hH = hF
bH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hI = ey + 1
	hJ = 10
	hK = 48
	hL = hG + hH*hJ - hK
	ez = int32(*(*int8)(unsafe.Add(a, uint32(ey+2))))
	if uint32((ez-hK)&255) < uint32(hJ) {
		hG = ez
		ey = hI
		hH = hL
		goto bH
	}
	c5 = ez
	c6 = hI
	hM = hL
	goto bF
bx:
	dW = 0
	eA = *(*int32)(unsafe.Add(a, uint32(e)+4))
	pb = *(*int32)(unsafe.Add(a, uint32(e)))
	if pb <= eA {
		dX = dW
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = eA + 1
	pc = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bg = *(*int32)(unsafe.Add(a, uint32(pc+eA<<2)))
	eB = int32(*(*uint16)(unsafe.Add(a, uint32(bg)+16)))
	if eB&36 != 0 {
		goto bI
	}
	if eB&8 != 0 {
		goto bJ
	}
	if eB&18 == 0 {
		dX = dW
		goto J
	}
	pd = *(*int32)(unsafe.Add(a, uint32(bg)+8))
	if pd == 0 {
		dX = dW
		goto J
	}
	pe = m.G0
	hN = 16
	ci = pe - hN
	m.G0 = ci
	*(*int64)(unsafe.Add(a, uint32(ci)+8)) = 0
	pf = *(*int32)(unsafe.Add(a, uint32(bg)+8))
	pg = *(*int32)(unsafe.Add(a, uint32(bg)+12))
	ph = int32(*(*uint8)(unsafe.Add(a, uint32(bg)+18)))
	m.StepsLeft = b - 1
	pi = Fn15480(m, pf, ci+8, pg, ph)
	a = m.M
	b = m.StepsLeft
	uX = *(*int64)(unsafe.Add(a, uint32(ci)+8))
	m.G0 = ci + hN
	dX = uX
J:
	aw = base.I64_extend32_s(dX)
	bh = q
	goto r
bI:
	uW = *(*int64)(unsafe.Add(a, uint32(bg)))
	aw = base.I64_extend32_s(uW)
	bh = q
	goto r
bJ:
	hm = *(*float64)(unsafe.Add(a, uint32(bg)))
	if base.F64_lt(hm, float64(-9.223372036854775e+18)) != 0 {
		aw = dW
		bh = q
		goto r
	}
	if base.F64_gt(hm, float64(9.223372036854775e+18)) == 0 {
		aw = base.I64_extend32_s(base.I64_trunc_sat_f64_s(hm))
		bh = q
		goto r
	}
	aw = -1
	bh = q
	goto r
by:
	mi = mh - aw
	goto bz
bA:
	gk = mi
	goto bB
bC:
	eC = 1
	goto bD
bq:
	hO = w + 1
	hP = base.I32_extend8_s(eE)
	if 9 < uint32((eE-48)&255) {
		c7 = hP
		c8 = q
		c9 = hO
		d0 = 0
		goto ag
	}
	hQ = hP
	hR = 0
	hS = hO
bK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hT = 10
	hU = 48
	hV = hQ + hR*hT - hU
	eF = hS + 1
	eG = int32(*(*int8)(unsafe.Add(a, uint32(eF))))
	if uint32((eG-hU)&255) < uint32(hT) {
		hQ = eG
		hR = hV
		hS = eF
		goto bK
	}
	c7 = eG
	c8 = q
	c9 = eF
	d0 = base.I64_extend_i32_u(hV & 2147483647)
	goto ag
br:
	dY = 0
	eH = *(*int32)(unsafe.Add(a, uint32(e)+4))
	pk = *(*int32)(unsafe.Add(a, uint32(e)))
	if pk <= eH {
		dZ = dY
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = eH + 1
	pl = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bi = *(*int32)(unsafe.Add(a, uint32(pl+eH<<2)))
	eI = int32(*(*uint16)(unsafe.Add(a, uint32(bi)+16)))
	if eI&36 != 0 {
		goto bL
	}
	if eI&8 != 0 {
		goto bM
	}
	if eI&18 == 0 {
		dZ = dY
		goto K
	}
	pm = *(*int32)(unsafe.Add(a, uint32(bi)+8))
	if pm == 0 {
		dZ = dY
		goto K
	}
	pn = m.G0
	hW = 16
	cj = pn - hW
	m.G0 = cj
	*(*int64)(unsafe.Add(a, uint32(cj)+8)) = 0
	po = *(*int32)(unsafe.Add(a, uint32(bi)+8))
	pp = *(*int32)(unsafe.Add(a, uint32(bi)+12))
	pq = int32(*(*uint8)(unsafe.Add(a, uint32(bi)+18)))
	m.StepsLeft = b - 1
	pr = Fn15480(m, po, cj+8, pp, pq)
	a = m.M
	b = m.StepsLeft
	u0 = *(*int64)(unsafe.Add(a, uint32(cj)+8))
	m.G0 = cj + hW
	dZ = u0
K:
	aM = base.I64_extend32_s(dZ)
	bz = q
	goto q
bL:
	uZ = *(*int64)(unsafe.Add(a, uint32(bi)))
	aM = base.I64_extend32_s(uZ)
	bz = q
	goto q
bM:
	hn = *(*float64)(unsafe.Add(a, uint32(bi)))
	if base.F64_lt(hn, float64(-9.223372036854775e+18)) != 0 {
		aM = dY
		bz = q
		goto q
	}
	if base.F64_gt(hn, float64(9.223372036854775e+18)) == 0 {
		aM = base.I64_extend32_s(base.I64_trunc_sat_f64_s(hn))
		bz = q
		goto q
	}
	aM = -1
	bz = q
	goto q
bs:
	mj = -1
	goto bt
bu:
	mk = mj
	goto bv
bw:
	aH = c7
	g = c9
	r = d0
	p = ao
	f = c8
	aS = aq
	O = ar
	z = J
	aT = K
	af = L
	j = ax
	as = N
	goto l
bd:
	h1 = int32(*(*int8)(unsafe.Add(a, uint32(h0)+uint32(_consts[72]))))
	pu = int32(*(*int8)(unsafe.Add(a, uint32(h1*7)+uint32(_consts[70]))))
	if aH != pu {
		goto b
	}
	x = h1
	goto be
d:
	hl = int64(*(*uint32)(unsafe.Add(a, uint32(k)+8)))
	by = ak - s
	if 0 < by {
		goto bN
	}
	mc = *(*int32)(unsafe.Add(a, uint32(k)+16))
	oZ = s + base.I64_extend_i32_u(mc)
	if hl <= oZ {
		goto bO
	}
	if s == 0 {
		goto h
	}
	*(*uint32)(unsafe.Add(a, uint32(k)+16)) = uint32(oZ)
	md = base.I32_wrap_i64(s)
	if md == 0 {
		goto h
	}
	uz = *(*int32)(unsafe.Add(a, uint32(k)+4))
	base.MemoryCopy(m, uz+mc, v, md)
h:
	if t != 0 {
		goto bP
	}
bQ:
	c = k
	u = B + 1
	ad = C
	ae = v
	d = D
	e = E
	h = F
	i = G
	l = H
	goto e
A:
	if as != 0 {
		goto bR
	}
	bf = r
	oD = p
bS:
	if bf < 37 {
		goto bT
	}
	t8 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+20)))
	if t8 != 0 {
		goto b
	}
	oE = bf + 10
	vL = base.I64_div_u_s(bf, int64(3))
	if da&255 != 0 {
		goto bU
	}
	c0 = oE
bV:
	vM = int64(*(*uint32)(unsafe.Add(a, uint32(c)+8)))
	if c0 <= vM {
		goto ah
	}
	lE = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint64(c0) <= uint64(base.I64_extend_i32_u(lE)) {
		goto ah
	}
	t9 = 18
	*(*uint8)(unsafe.Add(a, uint32(c)+20)) = uint8(t9)
	if lE != 0 {
		goto bW
	}
bX:
	lF = *(*int32)(unsafe.Add(a, uint32(c)))
	if lF == 0 {
		goto b
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(lF)+280))
	if dQ == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(dQ)+12)) = 18
	ub = *(*int32)(unsafe.Add(a, uint32(dQ)+40))
	*(*int32)(unsafe.Add(a, uint32(dQ)+40)) = ub + 1
	goto b
L:
	cg = 0
	dP = f
	b2 = cm
	cO = 0
	goto A
s:
	if fU != 0 {
		goto bY
	}
	cN = aD
bZ:
	dO = cN - aC
	hg = base.I64_extend_i32_s(dO)
	if p <= hg {
		cZ = hg
		goto M
	}
	hh = p - hg
	if j&255 != 0 {
		goto b0
	}
	if as == 0 {
		goto b1
	}
	lA = base.B2i32(ll != 0)
	f8 = aC + lA
	f9 = base.I32_wrap_i64(hh)
	lB = dO - lA
	if lB != 0 {
		goto b2
	}
b3:
	if f9 == 0 {
		goto N
	}
	base.MemoryFill(m, f8, int32(48), f9)
N:
	cZ = p
M:
	if dJ != 0 {
		goto b4
	}
	lC = base.I32_wrap_i64(cZ)
	t6 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = lC + t6
	t7 = 0
	*(*uint8)(unsafe.Add(a, uint32(lC+aC))) = uint8(t7)
	u = g + 1
	ad = ay
	ae = cN
	goto e
c:
	k = Q
	B = R
	s = 0
	ak = ab
	C = S
	v = T
	t = U
	D = V
	E = W
	F = X
	ai = Y
	G = Z
	H = aa
	goto d
ai:
	ll = dH & 255
	if ll != 0 {
		goto b5
	}
	bZ = aC
b6:
	if an < 0 {
		goto b7
	}
	if lh != 0 {
		goto b8
	}
	ln = *(*int32)(unsafe.Add(a, uint32(d)+60))
	if an < ln {
		goto b9
	}
	bs = ln
ca:
	if bs != 0 {
		goto cb
	}
cc:
	fY = bZ + bs
	fZ = an - bs
	if fZ < 0 {
		b1 = fY
		cJ = bs
		cK = fZ
		goto O
	}
	f0 = fZ + 1
	if f0 != 0 {
		goto cd
	}
ce:
	b1 = f0 + fY
	cJ = bs
	cK = -1
O:
	lo = (af | base.B2i32(0 < aQ) | z) & 255
	if lo != 0 {
		goto cf
	}
	dK = b1
cg:
	if base.B2i32(cK == -1)|base.B2i32(aQ <= 0) == 0 {
		goto ch
	}
	cf = aQ
	cL = dK
ci:
	if cf <= 0 {
		f4 = cL
		goto aj
	}
	tV = *(*int32)(unsafe.Add(a, uint32(d)+60))
	lp = tV - cJ
	if 0 < lp {
		goto cj
	}
	hf = cf
	dL = cL
ck:
	if dI&255|base.B2i32(hf <= 0) != 0 {
		f4 = dL
		goto aj
	}
	f3 = base.I32_wrap_i64(hf)
	if f3 != 0 {
		goto cl
	}
cm:
	aD = f3 + dL
	goto s
ak:
	aC = lk
	dJ = 0
	goto ai
cn:
	tM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	lk = tM + lj
	goto ak
co:
	tK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	tL = *(*int32)(unsafe.Add(a, uint32(c)+16))
	lk = tK + tL
	goto ak
i:
	Q = a3
	R = a4
	ab = 0
	S = a5
	T = a6
	U = 0
	V = a7
	W = a8
	X = a9
	Y = ba
	Z = bb
	aa = bc
	goto c
P:
	fR = dG - 1
	le = 0
	switch h2 - 2 {
	case 0:
		hc = be
		fT = z
		goto Q
	case 1:
		goto cp
	default:
		aQ = be
		an = fR
		dI = z
		fU = le
	}
al:
	vK = int64(*(*uint32)(unsafe.Add(a, uint32(c)+8)))
	lf = 0
	if lf < an {
		goto cq
	}
	lg = lf
cr:
	ox = base.I64_extend_i32_u(lg) + (aQ + p) + 10
	ty = base.I32_div_u_s(an+2, int32(3))
	lh = aT & 255
	li = 0
	if base.B2i32(lh == li)|base.B2i32(an <= li) != 0 {
		goto cs
	}
	cY = ox + base.I64_extend_i32_u(ty)
ct:
	lj = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if cY+base.I64_extend_i32_u(lj) < vK {
		goto cn
	}
	tz = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if tz != 0 {
		goto am
	}
	tA = int32(*(*uint8)(unsafe.Add(a, uint32(c)+20)))
	if tA != 0 {
		goto am
	}
	tB = *(*int32)(unsafe.Add(a, _consts[13]))
	if tB == 0 {
		goto cu
	}
cv:
	m.StepsLeft = b - 1
	fV = Fn15333(m, cY)
	a = m.M
	b = m.StepsLeft
	tE = m.ExcPending
	if tE != 0 {
		goto a
	}
	if fV != 0 {
		aC = fV
		dJ = fV
		goto ai
	}
cw:
	tF = 7
	*(*uint8)(unsafe.Add(a, uint32(c)+20)) = uint8(tF)
	tG = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if tG == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn15343(m, c)
	a = m.M
	b = m.StepsLeft
	tH = m.ExcPending
	if tH != 0 {
		goto a
	}
	goto b
an:
	gT = base.I64_reinterpret_f64(hq)
	kl = 2047
	fs = base.I32_wrap_i64(int64(uint64(gT)>>52)) & kl
	if fs == kl {
		goto cx
	}
	gU = gT & 4503599627370495
	if uint32(aU-16) < 4294967281 {
		goto cy
	}
	fu = aU + 3
cz:
	if fs == 0 {
		goto cA
	}
	ej = gU<<11 | int64(-9223372036854775807-1)
	fv = fs - 1086
cB:
	aA = fu + (fv*-78913-4971520)>>18
	dt = d + 172
	if aA < 0 {
		goto cC
	}
	if uint32(aA) <= 26 {
		goto cD
	}
	kq = 27
	kr = base.I32_div_u_s(aA, kq)
	fx = kr + 13
	nz = *(*int64)(unsafe.Add(a, uint32(fx<<3)+uint32(_consts[73])))
	ks = aA - kr*kq
	if ks != 0 {
		kv = ks
		gV = nz
		kw = fx
		goto ao
	}
	nA = nz
	kt = fx
cE:
	sU = *(*int32)(unsafe.Add(a, uint32(kt<<2)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(dt))) = sU
	cb = nA
R:
	nM = 0
	cc = 32
	nN = int64(uint64(ej) >> (uint(cc) % 64))
	nO = int64(uint64(cb) >> (uint(cc) % 64))
	ek = 4294967295
	nP = ej & ek
	nQ = cb & ek
	nR = nP * nQ
	nS = int64(uint64(nR)>>(uint(cc)%64)) + nP*nO
	nT = nQ*nN + nS&ek
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = cb*nM + nM*ej + nN*nO + int64(uint64(nS)>>(uint(cc)%64)) + int64(uint64(nT)>>(uint(cc)%64))
	*(*int64)(unsafe.Add(a, uint32(d))) = nR&ek | nT<<(uint(cc)%64)
	kA = aA*108853>>15 + fv
	nU = *(*int64)(unsafe.Add(a, uint32(d)+8))
	kB = 20
	if fu == 18 {
		goto cF
	}
	el = int64(uint64(nU) >> (uint(base.I64_extend_i32_u(kA^-1)) % 64))
cG:
	if 10 <= uint64(el) {
		goto cH
	}
	fz = kB
	g1 = el
cI:
	if base.B2i32(g1 == 0) == 0 {
		goto cJ
	}
	bW = fz
cK:
	cE = 20 - bW
	du = cE - aA
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = du
	if 0 < aU {
		goto cL
	}
	dv = bW + i
	fA = du - aU
	if fA == 0 {
		goto cM
	}
	if fA <= 0 {
		br = dv
		bY = cE
		goto t
	}
	n = dv
	cF = fA
	dw = du
	a2 = cE
ap:
	if ig != 0 {
		goto cN
	}
	dx = 16
cO:
	if base.B2i32(a2 <= dx)&base.B2i32(a2 <= cF) != 0 {
		br = n
		bY = a2
		goto t
	}
	if uint32(cF) < uint32(dx) {
		goto cP
	}
	fC = dx
cQ:
	if fC != 17 {
		aB = fC
		goto u
	}
	kG = int32(*(*uint8)(unsafe.Add(a, uint32(n)+15)))
	if kG == 57 {
		goto cR
	}
	if a2 <= dw {
		goto aq
	}
	fD = 17
	if kG != 48 {
		aB = fD
		goto u
	}
	te = int32(*(*uint8)(unsafe.Add(a, uint32(n)+14)))
	if te != 48 {
		aB = fD
		goto u
	}
	tf = int32(*(*uint8)(unsafe.Add(a, uint32(n)+13)))
	if tf != 48 {
		aB = fD
		goto u
	}
aq:
	cG = 12
cS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dy = cG - 1
	tg = int32(*(*uint8)(unsafe.Add(a, uint32(n+cG))))
	if tg == 48 {
		cG = dy
		goto cS
	}
	vy = int64(*(*int8)(unsafe.Add(a, uint32(n))))
	g2 = vy - 48
	kH = 2
	dz = dy + kH
	if dz < kH {
		cd = g2
		bX = dz
		goto B
	}
	if 3 <= uint32(dy) {
		goto cT
	}
	n0 = g2
	kK = 1
cU:
	fE = n + kK
	n1 = n0
	kL = cG & 3
cV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	vD = int64(*(*int8)(unsafe.Add(a, uint32(fE))))
	n2 = vD + n1*10 - 48
	kM = 1
	kN = kL - kM
	if kN != 0 {
		fE = fE + kM
		n1 = n2
		kL = kN
		goto cV
	}
	cd = n2
	bX = dz
B:
	g6 = base.I64_extend_i32_s(a2 - (bX + aA))
	o1 = float64(0)
	th = m.G0
	dE = th - 16
	m.G0 = dE
	if g6 < -348 {
		c1 = o1
		goto C
	}
	if 347 < g6 {
		goto cW
	}
	n8 = base.I64_clz(cd)
	kX = base.I32_wrap_i64(n8)
	kY = base.I32_wrap_i64(g6)
	kZ = kY * 108853 >> 15
	fH = kX - kZ - 11
	if 1075 <= fH {
		goto cX
	}
	fI = fH
cY:
	m.StepsLeft = b - 1
	vJ = Fn15344(m, kY, dE+12)
	a = m.M
	b = m.StepsLeft
	fJ = *(*int32)(unsafe.Add(a, uint32(dE)+12))
	n9 = vJ + base.I64_extend_i32_u(base.B2i32(fJ != 0))
	ce = 32
	oa = int64(uint64(n9) >> (uint(ce) % 64))
	ob = cd << (uint(n8) % 64)
	ep = 4294967295
	g7 = ob & ep
	oc = oa * g7
	g8 = int64(uint64(ob) >> (uint(ce) % 64))
	od = n9 & ep
	oe = od * g8
	g9 = oc&ep + int64(uint64(g7*od)>>(uint(ce)%64)) + oe&ep
	ha = int64(uint64(oc)>>(uint(ce)%64)) + oa*g8 + int64(uint64(oe)>>(uint(ce)%64)) + int64(uint64(g9)>>(uint(ce)%64))
	of = -1
	og = base.I64_extend_i32_u(kX - (fI + kZ) - 3)
	if ha&(of<<(uint(og)%64)^of) == 0 {
		goto cZ
	}
	ok = ha
	ol = 1
c0:
	eq = int64(uint64(ok) >> (uint(og) % 64))
	ti = base.B2i32(36028797018963965 < uint64(eq))
	k1 = fI - ti
	if k1 < -971 {
		c1 = math.Float64frombits(uint64(0x7ff0000000000000))
		goto C
	}
	om = eq | ol
	on = 1
	if 36028797018963965 < uint64(eq) {
		goto c1
	}
	hb = om
c2:
	oo = 2
	op = 1
	oq = hb + int64(uint64(hb)>>(uint(oo)%64))&op + op
	or = int64(uint64(oq) >> (uint(oo) % 64))
	if oq&18014398509481984 == 0 {
		goto c3
	}
	os = or&4607182418800017407 | base.I64_extend_i32_u(1075-k1)<<52
c4:
	c1 = base.F64_reinterpret_i64(os)
C:
	m.G0 = dE + 16
	if base.F64_ne(c1, hq) != 0 {
		goto c5
	}
	k2 = bX + 1
c6:
	aB = k2
u:
	tj = int32(*(*int8)(unsafe.Add(a, uint32(n+aB))))
	if tj < 53 {
		goto c7
	}
	k3 = aB
c8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k4 = 1
	fK = k3 - k4
	fL = fK + n
	tk = int32(*(*uint8)(unsafe.Add(a, uint32(fL))))
	k5 = tk + k4
	*(*uint8)(unsafe.Add(a, uint32(fL))) = uint8(k5)
	if base.I32_extend8_s(k5) < 58 {
		goto c9
	}
	tl = 48
	*(*uint8)(unsafe.Add(a, uint32(fL))) = uint8(tl)
	if fK != 0 {
		k3 = fK
		goto c8
	}
	fM = 1
	k6 = n - fM
	tm = 49
	*(*uint8)(unsafe.Add(a, uint32(k6))) = uint8(tm)
	tn = *(*int32)(unsafe.Add(a, uint32(d)+64))
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = tn + fM
	br = k6
	bY = aB + fM
t:
	fN = bY + 1
da:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k7 = fN - 1
	to = int32(*(*uint8)(unsafe.Add(a, uint32(fN+br-2))))
	if to == 48 {
		fN = k7
		goto da
	}
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = k7
	tp = int32(*(*uint8)(unsafe.Add(a, uint32(d)+94)))
	k8 = tp
	fO = br
db:
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = fO
	switch k8 & 255 {
	case 0:
		goto dc
	default:
	case 2:
		goto dd
	}
	if as != 0 {
		goto de
	}
	tr = int32(*(*uint8)(unsafe.Add(a, _consts[75])))
	*(*uint8)(unsafe.Add(a, uint32(d)+100)) = uint8(tr)
	ts = *(*int32)(unsafe.Add(a, _consts[76]))
	*(*int32)(unsafe.Add(a, uint32(d)+96)) = ts
	tt = int32(*(*uint8)(unsafe.Add(a, uint32(d)+93)))
	if tt != 45 {
		goto df
	}
dg:
	fP = d + 96
dh:
	m.StepsLeft = b - 1
	tu = Fn17670(m, fP)
	a = m.M
	b = m.StepsLeft
	k = c
	B = g
	s = base.I64_extend_i32_u(tu)
	ak = p
	C = ay
	v = fP
	t = 0
	D = d
	E = e
	F = h
	ai = j
	G = i
	H = l
	goto d
k:
	if bq&255 == 0 {
		goto di
	}
	if ap <= 0 {
		goto dj
	}
	if I <= 0 {
		goto dk
	}
	nl = I & 3
	if nl == 0 {
		goto dl
	}
	fr = am + base.I32_wrap_i64(I) - 1
	nm = I
	nn = nl
	no = ap
dm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	np = 1
	nq = nm - np
	sP = int32(*(*int8)(unsafe.Add(a, uint32(fr))))
	nr = no + base.I64_extend_i32_u(base.B2i32(sP < -64))
	ns = nn - np
	if ns != 0 {
		fr = fr - 1
		nm = nq
		nn = ns
		no = nr
		goto dm
	}
	gR = nq
	gS = nr
dn:
	if uint64(I) < 4 {
		goto do
	}
	bV = am + base.I32_wrap_i64(gR) - 4
	nt = gR + 4
	nu = gS
dp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	sQ = int32(*(*int8)(unsafe.Add(a, uint32(bV))))
	ds = -64
	sR = int32(*(*int8)(unsafe.Add(a, uint32(bV+1))))
	sS = int32(*(*int8)(unsafe.Add(a, uint32(bV+2))))
	sT = int32(*(*int8)(unsafe.Add(a, uint32(bV+3))))
	nv = base.I64_extend_i32_u(base.B2i32(sQ < ds)) + (base.I64_extend_i32_u(base.B2i32(sR < ds)) + (base.I64_extend_i32_u(base.B2i32(sS < ds)) + (nu + base.I64_extend_i32_u(base.B2i32(sT < ds)))))
	nw = 4
	nx = nt - nw
	if nw < nx {
		bV = bV - 4
		nt = nx
		nu = nv
		goto dp
	}
	k = c
	B = g
	s = I
	ak = nv
	C = au
	v = am
	t = av
	D = d
	E = e
	F = h
	ai = j
	G = i
	H = l
	goto d
ar:
	m.StepsLeft = b - 1
	sO = Fn17670(m, fq)
	a = m.M
	b = m.StepsLeft
	I = base.I64_extend_i32_u(sO)
	ap = p
	au = kj
	am = fq
	av = kk
	bq = z
	goto k
dq:
	fp = at
	gQ = 0
dr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	sN = int32(*(*uint8)(unsafe.Add(a, uint32(fp))))
	if sN == 0 {
		goto ds
	}
	nk = gQ + 1
	if r != nk {
		fp = fp + 1
		gQ = nk
		goto dr
	}
	k = c
	B = g
	s = r
	ak = p
	C = bo
	v = at
	t = bp
	D = d
	E = e
	F = h
	ai = j
	G = i
	H = l
	goto d
as:
	k = c
	B = g
	s = 0
	ak = nj
	C = kg
	v = kh
	t = ki
	D = d
	E = e
	F = h
	ai = j
	G = i
	H = l
	goto d
S:
	if r < 0 {
		kj = bo
		fq = at
		kk = bp
		goto ar
	}
	if z&255 != 0 {
		goto dt
	}
	if base.B2i32(r == 0) == 0 {
		goto dq
	}
	nj = p
	kg = bo
	kh = at
	ki = bp
	goto as
du:
	bo = df
	at = iC
	bp = iD
	goto S
at:
	bo = df
	at = ag
	bp = ag
	goto S
D:
	cW = aG + ec + 3
	if cW < 71 {
		goto dv
	}
	ss = int32(*(*uint8)(unsafe.Add(a, uint32(c)+20)))
	if ss != 0 {
		goto b
	}
	vu = int64(*(*uint32)(unsafe.Add(a, uint32(c)+8)))
	if uint64(cW) <= uint64(vu) {
		goto au
	}
	j7 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint64(cW) <= uint64(base.I64_extend_i32_u(j7)) {
		goto au
	}
	st = 18
	*(*uint8)(unsafe.Add(a, uint32(c)+20)) = uint8(st)
	if j7 != 0 {
		goto dw
	}
dx:
	j8 = *(*int32)(unsafe.Add(a, uint32(c)))
	if j8 == 0 {
		goto b
	}
	dq = *(*int32)(unsafe.Add(a, uint32(j8)+280))
	if dq == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(dq)+12)) = 18
	sv = *(*int32)(unsafe.Add(a, uint32(dq)+40))
	*(*int32)(unsafe.Add(a, uint32(dq)+40)) = sv + 1
	goto b
T:
	j5 = 0
	if base.B2i32(base.B2i32(eb == 0) == j5)|base.B2i32(x == 13) == j5 {
		aG = d9
		ec = ea
		bm = fb
		dp = 1
		goto D
	}
	m7 = ea + gN + eb*5
	if x == 6 {
		goto dy
	}
	m8 = m7
dz:
	if x == 6 {
		goto dA
	}
	j6 = 0
dB:
	aG = d9
	ec = m8
	bm = j6
	dp = 0
	goto D
av:
	m6 = 0
	d9 = m4
	ea = m5
	gN = m6
	eb = m6
	goto T
dC:
	m3 = 0
	if jy == 0 {
		goto dD
	}
	aG = m3
	ec = 0
	bm = fb
	dp = 1
	goto D
bl:
	se = int32(*(*uint8)(unsafe.Add(a, uint32(c)+21)))
	if se&1 == 0 {
		goto b
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(f)))
	if af&255 != 0 {
		goto dE
	}
	if a1 == 0 {
		goto f
	}
	cA = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	if cA == 0 {
		goto f
	}
	j1 = *(*int32)(unsafe.Add(a, uint32(a1)))
	j2 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	j3 = j2 + cA
	sn = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(sn) <= uint32(j3) {
		goto dF
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = j3
	if cA == 0 {
		goto aw
	}
	sp = *(*int32)(unsafe.Add(a, uint32(c)+4))
	base.MemoryCopy(m, sp+j2, j1, cA)
aw:
	do = *(*int32)(unsafe.Add(a, uint32(c)))
	if do == 0 {
		goto f
	}
	sq = *(*int32)(unsafe.Add(a, uint32(do)+68))
	if sq != -2 {
		goto f
	}
	j4 = *(*int32)(unsafe.Add(a, uint32(do)+280))
	if j4 == 0 {
		goto f
	}
	cB = *(*int32)(unsafe.Add(a, uint32(j4)+264))
	if cB == 0 {
		goto f
	}
	fg = *(*int32)(unsafe.Add(a, uint32(a1)))
	if uint32(fg) < uint32(cB) {
		goto f
	}
	m.StepsLeft = b - 1
	sr = Fn17670(m, cB)
	a = m.M
	b = m.StepsLeft
	if uint32(sr+cB) <= uint32(fg) {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(do)+68)) = fg - cB
f:
	a3 = c
	a4 = g
	a5 = f + 4
	a6 = o
	a7 = d
	a8 = e
	a9 = h
	ba = j
	bb = i
	bc = l
	goto i
bm:
	rG = int32(*(*uint8)(unsafe.Add(a, uint32(c)+21)))
	if rG&1 == 0 {
		goto b
	}
	y = f + 4
	aL = *(*int32)(unsafe.Add(a, uint32(f)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	jI = 0
	if base.B2i32(a0 == jI)|z&255 == jI {
		goto dG
	}
	di = *(*int32)(unsafe.Add(a, uint32(aL)))
	if di != 0 {
		goto dH
	}
	if a0 != 0 {
		goto dI
	}
	d8 = 0
	cy = 0
	r6 = int32(*(*uint8)(unsafe.Add(a, uint32(aL)+13)))
	if r6&4 == cy {
		Q = c
		R = g
		ab = d8
		S = y
		T = o
		U = cy
		V = d
		W = e
		X = h
		Y = j
		Z = i
		aa = l
		goto c
	}
	r7 = *(*int32)(unsafe.Add(a, uint32(aL)+44))
	fe = *(*int32)(unsafe.Add(a, uint32(r7)))
	jV = *(*int32)(unsafe.Add(a, uint32(fe)+4))
	if jV&2048 != 0 {
		goto dJ
	}
	if jV&1024 != 0 {
		goto dK
	}
	sc = *(*int32)(unsafe.Add(a, uint32(fe)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = sc
	m.StepsLeft = b - 1
	Fn15342(m, c, 8899196, d+16)
	a = m.M
	b = m.StepsLeft
	sd = m.ExcPending
	if sd != 0 {
		goto a
	}
	Q = c
	R = g
	ab = d8
	S = y
	T = o
	U = cy
	V = d
	W = e
	X = h
	Y = j
	Z = i
	aa = l
	goto c
bk:
	if h != 0 {
		goto dL
	}
	rC = *(*int32)(unsafe.Add(a, uint32(f)))
	aY = rC
	bS = f + 4
v:
	rD = base.B2i32(x == 6)
	jx = 0
	fb = rD & base.B2i32(aY != jx)
	rE = base.B2i32(x == 18)
	jy = rE | base.B2i32(af&255 == jx)
	if x == 18 {
		goto dM
	}
	bT = 39
dN:
	if x == 6 {
		goto dO
	}
	jz = 8909130
dP:
	if aY != 0 {
		goto dQ
	}
	aZ = jz
dR:
	if r == 0 {
		goto dC
	}
	mR = 0
	cU = mR
	gF = mR
	mS = r
dS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jA = base.I32_wrap_i64(cU)
	fc = int32(*(*int8)(unsafe.Add(a, uint32(aZ+jA))))
	if fc != 0 {
		goto dT
	}
	aN = cU
	cV = gF
dU:
	if jy != 0 {
		aG = aN
		ec = cV
		bm = fb
		dp = 1
		goto D
	}
	if aN <= 0 {
		m4 = aN
		m5 = cV
		goto av
	}
	b9 = 0
	if aN != 1 {
		goto dV
	}
	m0 = b9
	m1 = b9
	m2 = b9
dW:
	jH = int32(*(*uint8)(unsafe.Add(a, uint32(aZ+base.I32_wrap_i64(m2)))))
	d9 = aN
	ea = cV
	gN = m0 + base.I64_extend_i32_u(base.B2i32(jH == 92))
	eb = m1 + base.I64_extend_i32_u(base.B2i32(uint32(jH) < 32))
	goto T
bo:
	if h != 0 {
		goto dX
	}
	qL = *(*int32)(unsafe.Add(a, uint32(f)))
	bl = f + 4
	aV = qL
ax:
	aW = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cR = base.I64_extend_i32_s(aW)
	if aV != 0 {
		goto dY
	}
	if x != 23 {
		bv = cR
		ah = bl
		aX = aW
		goto n
	}
	gt = cR
	eY = bl
	cs = aW
dZ:
	iG = cs + 4
	qM = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(qM) <= uint32(iG) {
		goto d0
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = iG
	qO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(qO+cs))) = 1819047278
	bv = gt
	ah = eY
	aX = cs
n:
	if p <= 0 {
		goto d1
	}
	rm = int32(*(*uint8)(unsafe.Add(a, uint32(c)+20)))
	if rm != 0 {
		goto d2
	}
	jk = *(*int32)(unsafe.Add(a, uint32(c)+16))
	b8 = base.I64_extend_i32_s(jk) - bv
	if base.B2i32(z&255 == 0)|base.B2i32(b8 <= 0) != 0 {
		d6 = b8
		goto ay
	}
	rn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	jl = 0
	*(*uint8)(unsafe.Add(a, uint32(rn+jk))) = uint8(jl)
	ro = *(*int32)(unsafe.Add(a, uint32(c)+4))
	jm = ro + aX
	jn = int32(*(*uint8)(unsafe.Add(a, uint32(jm))))
	if jn == jl {
		d6 = b8
		goto ay
	}
	jo = jn
	mK = b8
	e6 = jm + 1
d3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mL = mK - base.I64_extend_i32_u(base.B2i32(base.I32_extend8_s(jo) < -64))
	jp = int32(*(*uint8)(unsafe.Add(a, uint32(e6))))
	if jp != 0 {
		jo = jp
		mK = mL
		e6 = e6 + 1
		goto d3
	}
	d6 = mL
ay:
	if p <= d6 {
		goto d4
	}
	vs = int64(*(*uint32)(unsafe.Add(a, uint32(c)+8)))
	mM = p - d6
	d7 = base.I64_extend32_s(mM)
	vt = int64(*(*uint32)(unsafe.Add(a, uint32(c)+16)))
	if vs <= d7+vt {
		goto d5
	}
	if d7 <= 0 {
		goto az
	}
	mN = d7
d6:
	mO = mN + 1
d7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jr = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = jr + 1
	rq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	rr = 32
	*(*uint8)(unsafe.Add(a, uint32(jr+rq))) = uint8(rr)
	mP = 1
	mQ = mO - mP
	if uint64(mP) < uint64(mQ) {
		mO = mQ
		goto d7
	}
az:
	if j&255 != 0 {
		goto d8
	}
	if b8 <= 0 {
		goto d9
	}
	rs = int32(*(*uint8)(unsafe.Add(a, uint32(c)+20)))
	if rs != 0 {
		goto ea
	}
	e7 = base.I32_wrap_i64(mM)
	js = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if js != 0 {
		goto eb
	}
	jt = 0
ec:
	e8 = jt + aX
	ju = base.I32_wrap_i64(b8)
	if ju != 0 {
		goto ed
	}
ee:
	if e7 == 0 {
		goto ef
	}
	base.MemoryFill(m, e8, int32(32), e7)
	u = g + 1
	ad = ah
	ae = o
	goto e
bh:
	if h != 0 {
		goto eg
	}
	df = f + 4
	ag = *(*int32)(unsafe.Add(a, uint32(f)))
	if ag != 0 {
		goto eh
	}
	iC = 8986334
ei:
	iD = 0
	if base.B2i32(ag == iD)|base.B2i32(x != 22) != 0 {
		goto du
	}
	qs = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if qs != 0 {
		goto at
	}
	qt = *(*int32)(unsafe.Add(a, uint32(c)+12))
	mC = 0
	if base.B2i32(qt == 0)|base.B2i32(p != mC)|base.B2i32(mC <= r) != 0 {
		goto at
	}
	qu = int32(*(*uint8)(unsafe.Add(a, uint32(c)+20)))
	if qu != 0 {
		goto ej
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ag
	cq = *(*int32)(unsafe.Add(a, uint32(c)))
	if cq == 0 {
		goto U
	}
	qv = *(*int32)(unsafe.Add(a, uint32(cq)+368))
	if uint32(qv) <= uint32(ag) {
		goto U
	}
	qw = *(*int32)(unsafe.Add(a, uint32(cq)+356))
	if uint32(qw) <= uint32(ag) {
		eV = 128
		goto aA
	}
	qx = *(*int32)(unsafe.Add(a, uint32(cq)+360))
	if uint32(ag) < uint32(qx) {
		goto U
	}
	qy = int32(*(*uint16)(unsafe.Add(a, uint32(cq)+318)))
	eV = qy
aA:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = eV
	m.StepsLeft = b - 1
	qC = Fn17670(m, ag)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = qC & 2147483647
	qD = int32(*(*uint8)(unsafe.Add(a, uint32(c)+21)))
	qE = qD | 4
	*(*uint8)(unsafe.Add(a, uint32(c)+21)) = uint8(qE)
	a3 = c
	a4 = g
	a5 = df
	a6 = ag
	a7 = d
	a8 = e
	a9 = h
	ba = j
	bb = i
	bc = l
	goto i
bj:
	if h != 0 {
		goto ek
	}
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	if uint32(al) <= 127 {
		goto el
	}
	if uint32(al) <= 2047 {
		goto em
	}
	if uint32(al) <= 65535 {
		goto en
	}
	eR = 63
	eS = 128
	p8 = al&eR | eS
	*(*uint8)(unsafe.Add(a, uint32(d)+99)) = uint8(p8)
	p9 = int32(uint32(al)>>6)&eR | eS
	*(*uint8)(unsafe.Add(a, uint32(d)+98)) = uint8(p9)
	qa = int32(uint32(al)>>12)&eR | eS
	*(*uint8)(unsafe.Add(a, uint32(d)+97)) = uint8(qa)
	qb = int32(uint32(al)>>18)&7 | 240
	*(*uint8)(unsafe.Add(a, uint32(d)+96)) = uint8(qb)
	d1 = 4
V:
	aj = d1
	az = f + 4
o:
	dc = d + 96
	dd = 1
	de = 0
	if r < 2 {
		I = aj
		ap = p
		au = az
		am = dc
		av = de
		bq = dd
		goto k
	}
	mt = r - 1
	gn = p - mt
	if j&255|base.B2i32(gn < 2) == 0 {
		goto eo
	}
	d2 = gn
ep:
	is = *(*int32)(unsafe.Add(a, uint32(c)+16))
	my = aj + base.I64_extend_i32_u(is)
	vd = int64(*(*uint32)(unsafe.Add(a, uint32(c)+8)))
	if uint64(vd) <= uint64(my) {
		goto eq
	}
	*(*uint32)(unsafe.Add(a, uint32(c)+16)) = uint32(my)
	it = base.I32_wrap_i64(aj)
	if it == 0 {
		goto aB
	}
	qg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	base.MemoryCopy(m, qg+is, d+96, it)
aB:
	if r == 2 {
		I = aj
		ap = d2
		au = az
		am = dc
		av = de
		bq = dd
		goto k
	}
	gq = 1
	gr = mt
er:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ve = int64(*(*uint32)(unsafe.Add(a, uint32(c)+8)))
	mz = gr - 1
	if gq < mz {
		goto es
	}
	d3 = mz
et:
	gs = d3 * aj
	vf = int64(*(*uint32)(unsafe.Add(a, uint32(c)+16)))
	if ve <= gs+vf {
		goto eu
	}
ev:
	qj = int32(*(*uint8)(unsafe.Add(a, uint32(c)+20)))
	if qj != 0 {
		I = aj
		ap = d2
		au = az
		am = dc
		av = de
		bq = dd
		goto k
	}
	iu = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eT = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bQ = base.I32_wrap_i64(gs)
	iv = iu + (eT - bQ)
	iw = bQ + eT
	qk = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(qk) <= uint32(iw) {
		goto ew
	}
	if bQ == 0 {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = iw
	if bQ == 0 {
		goto W
	}
	base.MemoryCopy(m, eT+iu, iv, bQ)
W:
	mA = 1
	mB = gr - d3
	if mA < mB {
		gq = d3 << (uint(mA) % 64)
		gr = mB
		goto er
	}
	I = aj
	ap = d2
	au = az
	am = dc
	av = de
	bq = dd
	goto k
bi:
	pV = 37
	*(*uint8)(unsafe.Add(a, uint32(d)+96)) = uint8(pV)
	k = c
	B = g
	s = 1
	ak = p
	C = f
	v = d + 96
	t = 0
	D = d
	E = e
	F = h
	ai = j
	G = i
	H = l
	goto d
bg:
	mr = 0
	ih = 0
	if h != 0 {
		nj = mr
		kg = f
		kh = o
		ki = ih
		goto as
	}
	pT = *(*int32)(unsafe.Add(a, uint32(f)))
	pU = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(pT))) = pU
	Q = c
	R = g
	ab = mr
	S = f + 4
	T = o
	U = ih
	V = d
	W = e
	X = h
	Y = j
	Z = i
	aa = l
	goto c
bf:
	if h != 0 {
		goto ex
	}
	ic = (f + 7) & -8
	vU = *(*float64)(unsafe.Add(a, uint32(ic)))
	ay = ic + 8
	aR = vU
w:
	mo = 100000000
	if mo <= r {
		goto ey
	}
	mp = r
ez:
	if r < 0 {
		goto eA
	}
	bu = mp
eB:
	pP = base.B2i32(x != 2)
	if pP == 0 {
		be = bu
		aU = 0 - base.I32_wrap_i64(bu)
		goto aC
	}
	id = x - 3
	if id != 18 {
		goto eC
	}
	ie = 0
eD:
	if ie == 0 {
		goto eE
	}
	be = bu
	aU = base.I32_wrap_i64(bu) + 1
aC:
	pQ = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+94)) = uint8(pQ)
	ig = z & 255
	if base.F64_lt(aR, float64(0)) != 0 {
		goto eF
	}
	pS = 43
	*(*uint8)(unsafe.Add(a, uint32(d)+93)) = uint8(pS)
	if base.F64_ne(aR, float64(0)) != 0 {
		hq = aR
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = 8891281
	*(*int64)(unsafe.Add(a, uint32(d)+60)) = 4294967297
	dG = 1
	dH = O
	goto P
af:
	pv = int32(*(*uint8)(unsafe.Add(a, uint32(bO)+uint32(_consts[77]))))
	h4 = int32(1) << (uint(x) % 32)
	if h4&30916560 == 0 {
		goto eG
	}
	if h != 0 {
		goto eH
	}
	if eJ == 2 {
		goto eI
	}
	u9 = int64(*(*uint32)(unsafe.Add(a, uint32(f))))
	ia = f + 4
	mn = u9
eJ:
	aF = mn
	aI = ia
	aJ = 0
j:
	if aF == 0 {
		goto eK
	}
	ib = af
eL:
	cg = aF
	dP = aI
	b2 = aJ
	cO = ib
	goto A
ae:
	eJ = h3
	da = 0
	goto af
bn:
	h3 = 1
	goto ae
eG:
	if h != 0 {
		goto eM
	}
	if eJ == 2 {
		goto eN
	}
	u5 = int64(*(*int32)(unsafe.Add(a, uint32(f))))
	bt = u5
	cl = f + 4
E:
	ml = bt >> 63
	if bt < 0 {
		goto eO
	}
	h7 = O
eP:
	aF = bt ^ ml - ml
	aI = cl
	aJ = h7
	goto j
eM:
	gl = 0
	eK = *(*int32)(unsafe.Add(a, uint32(e)+4))
	pw = *(*int32)(unsafe.Add(a, uint32(e)))
	if pw <= eK {
		goto eQ
	}
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = eK + 1
	px = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bj = *(*int32)(unsafe.Add(a, uint32(px+eK<<2)))
	eL = int32(*(*uint16)(unsafe.Add(a, uint32(bj)+16)))
	if eL&36 != 0 {
		goto eR
	}
	if eL&8 != 0 {
		goto eS
	}
	if eL&18 == 0 {
		goto eT
	}
	py = *(*int32)(unsafe.Add(a, uint32(bj)+8))
	if py == 0 {
		goto eU
	}
	pz = m.G0
	h5 = 16
	ck = pz - h5
	m.G0 = ck
	*(*int64)(unsafe.Add(a, uint32(ck)+8)) = 0
	pA = *(*int32)(unsafe.Add(a, uint32(bj)+8))
	pB = *(*int32)(unsafe.Add(a, uint32(bj)+12))
	pC = int32(*(*uint8)(unsafe.Add(a, uint32(bj)+18)))
	m.StepsLeft = b - 1
	pD = Fn15480(m, pA, ck+8, pB, pC)
	a = m.M
	b = m.StepsLeft
	u3 = *(*int64)(unsafe.Add(a, uint32(ck)+8))
	m.G0 = ck + h5
	bt = u3
	cl = f
	goto E
eQ:
	aF = gl
	aI = f
	aJ = O
	goto j
eR:
	u2 = *(*int64)(unsafe.Add(a, uint32(bj)))
	bt = u2
	cl = f
	goto E
eS:
	ho = *(*float64)(unsafe.Add(a, uint32(bj)))
	if base.F64_lt(ho, float64(-9.223372036854775e+18)) != 0 {
		goto eV
	}
	if base.F64_gt(ho, float64(9.223372036854775e+18)) != 0 {
		goto eW
	}
	bt = base.I64_trunc_sat_f64_s(ho)
	cl = f
	goto E
eV:
	aF = int64(-9223372036854775807 - 1)
	aI = f
	aJ = 45
	goto j
eW:
	aF = 9223372036854775807
	aI = f
	aJ = O
	goto j
eT:
	aF = gl
	aI = f
	aJ = O
	goto j
eU:
	aF = gl
	aI = f
	aJ = O
	goto j
eN:
	h6 = (f + 7) & -8
	u4 = *(*int64)(unsafe.Add(a, uint32(h6)))
	bt = u4
	cl = h6 + 8
	goto E
eO:
	h7 = 45
	goto eP
eH:
	cm = 0
	eM = *(*int32)(unsafe.Add(a, uint32(e)+4))
	pE = *(*int32)(unsafe.Add(a, uint32(e)))
	if pE <= eM {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = eM + 1
	pF = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bk = *(*int32)(unsafe.Add(a, uint32(pF+eM<<2)))
	eN = int32(*(*uint16)(unsafe.Add(a, uint32(bk)+16)))
	if eN&36 != 0 {
		goto eX
	}
	if eN&8 == 0 {
		goto eY
	}
	hp = *(*float64)(unsafe.Add(a, uint32(bk)))
	if base.F64_lt(hp, float64(-9.223372036854775e+18)) != 0 {
		goto eZ
	}
	if base.F64_gt(hp, float64(9.223372036854775e+18)) != 0 {
		goto e0
	}
	mm = base.I64_trunc_sat_f64_s(hp)
e1:
	aF = mm
	aI = f
	aJ = cm
	goto j
eY:
	if eN&18 == 0 {
		goto L
	}
	pG = *(*int32)(unsafe.Add(a, uint32(bk)+8))
	if pG == 0 {
		goto L
	}
	pH = m.G0
	h8 = 16
	cn = pH - h8
	m.G0 = cn
	*(*int64)(unsafe.Add(a, uint32(cn)+8)) = 0
	pI = *(*int32)(unsafe.Add(a, uint32(bk)+8))
	pJ = *(*int32)(unsafe.Add(a, uint32(bk)+12))
	pK = int32(*(*uint8)(unsafe.Add(a, uint32(bk)+18)))
	m.StepsLeft = b - 1
	pL = Fn15480(m, pI, cn+8, pJ, pK)
	a = m.M
	b = m.StepsLeft
	u7 = *(*int64)(unsafe.Add(a, uint32(cn)+8))
	m.G0 = cn + h8
	aF = u7
	aI = f
	aJ = cm
	goto j
eX:
	u6 = *(*int64)(unsafe.Add(a, uint32(bk)))
	mm = u6
	goto e1
eZ:
	cg = int64(-9223372036854775807 - 1)
	dP = f
	b2 = cm
	cO = af
	goto A
e0:
	cg = 9223372036854775807
	dP = f
	b2 = cm
	cO = af
	goto A
eI:
	h9 = (f + 7) & -8
	u8 = *(*int64)(unsafe.Add(a, uint32(h9)))
	ia = h9 + 8
	mn = u8
	goto eJ
eK:
	ib = 0
	goto eL
ex:
	o0 = float64(0)
	eO = *(*int32)(unsafe.Add(a, uint32(e)+4))
	pM = *(*int32)(unsafe.Add(a, uint32(e)))
	if pM <= eO {
		goto e2
	}
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = eO + 1
	pN = *(*int32)(unsafe.Add(a, uint32(e)+8))
	db = *(*int32)(unsafe.Add(a, uint32(pN+eO<<2)))
	eP = int32(*(*uint16)(unsafe.Add(a, uint32(db)+16)))
	if eP&8 != 0 {
		goto e3
	}
	if eP&36 != 0 {
		goto e4
	}
	if eP&18 == 0 {
		goto e5
	}
	m.StepsLeft = b - 1
	vT = Fn15339(m, db)
	a = m.M
	b = m.StepsLeft
	pO = m.ExcPending
	if pO != 0 {
		goto a
	}
	ay = f
	aR = vT
	goto w
e2:
	ay = f
	aR = o0
	goto w
e3:
	vS = *(*float64)(unsafe.Add(a, uint32(db)))
	ay = f
	aR = vS
	goto w
e4:
	va = *(*int64)(unsafe.Add(a, uint32(db)))
	ay = f
	aR = base.F64_convert_i64_s(va)
	goto w
e5:
	ay = f
	aR = o0
	goto w
ey:
	mp = mo
	goto ez
eA:
	bu = 6
	goto eB
eC:
	ie = id
	goto eD
eE:
	mq = 1
	if uint64(bu) <= uint64(mq) {
		goto e6
	}
	gm = bu
e7:
	be = gm
	aU = base.I32_wrap_i64(gm)
	goto aC
e6:
	gm = mq
	goto e7
eF:
	pR = 45
	*(*uint8)(unsafe.Add(a, uint32(d)+93)) = uint8(pR)
	hq = base.F64_neg(aR)
	goto an
ek:
	eQ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	pW = *(*int32)(unsafe.Add(a, uint32(e)))
	if pW <= eQ {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = eQ + 1
	pX = *(*int32)(unsafe.Add(a, uint32(e)+8))
	co = *(*int32)(unsafe.Add(a, uint32(pX+eQ<<2)))
	if co == 0 {
		goto F
	}
	ii = int32(*(*uint16)(unsafe.Add(a, uint32(co)+16)))
	ij = 514
	if ii&ij != ij {
		goto aD
	}
	pY = int32(*(*uint8)(unsafe.Add(a, uint32(co)+18)))
	if pY != 1 {
		goto aD
	}
	pZ = *(*int32)(unsafe.Add(a, uint32(co)+8))
	bP = pZ
e8:
	if bP == 0 {
		goto F
	}
	ik = int32(*(*uint8)(unsafe.Add(a, uint32(bP))))
	*(*uint8)(unsafe.Add(a, uint32(d)+96)) = uint8(ik)
	ms = 1
	if uint32(ik) < 192 {
		aj = ms
		az = f
		goto o
	}
	il = int32(*(*int8)(unsafe.Add(a, uint32(bP)+1)))
	if -65 < il {
		aj = ms
		az = f
		goto o
	}
	*(*uint8)(unsafe.Add(a, uint32(d)+97)) = uint8(il)
	im = int32(*(*int8)(unsafe.Add(a, uint32(bP)+2)))
	if -65 < im {
		goto e9
	}
	*(*uint8)(unsafe.Add(a, uint32(d)+98)) = uint8(im)
	in = int32(*(*int8)(unsafe.Add(a, uint32(bP)+3)))
	if -65 < in {
		goto fa
	}
	*(*uint8)(unsafe.Add(a, uint32(d)+99)) = uint8(in)
	aj = 4
	az = f
	goto o
F:
	p2 = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+96)) = uint8(p2)
	aj = 1
	az = f
	goto o
aD:
	if ii&1 != 0 {
		goto F
	}
	m.StepsLeft = b - 1
	p0 = Fn15340(m, co, 1)
	a = m.M
	b = m.StepsLeft
	p1 = m.ExcPending
	if p1 != 0 {
		goto a
	}
	bP = p0
	goto e8
e9:
	aj = 2
	az = f
	goto o
fa:
	aj = 3
	az = f
	goto o
el:
	*(*uint8)(unsafe.Add(a, uint32(d)+96)) = uint8(al)
	d1 = 1
	goto V
em:
	p3 = al&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(d)+97)) = uint8(p3)
	p4 = int32(uint32(al)>>6) | 192
	*(*uint8)(unsafe.Add(a, uint32(d)+96)) = uint8(p4)
	d1 = 2
	goto V
en:
	io = 63
	ip = 128
	p5 = al&io | ip
	*(*uint8)(unsafe.Add(a, uint32(d)+98)) = uint8(p5)
	p6 = int32(uint32(al)>>12) | 224
	*(*uint8)(unsafe.Add(a, uint32(d)+96)) = uint8(p6)
	p7 = int32(uint32(al)>>6)&io | ip
	*(*uint8)(unsafe.Add(a, uint32(d)+97)) = uint8(p7)
	d1 = 3
	goto V
eo:
	vb = int64(*(*uint32)(unsafe.Add(a, uint32(c)+8)))
	gp = gn - 1
	vc = int64(*(*uint32)(unsafe.Add(a, uint32(c)+16)))
	if uint64(vb) <= uint64(gp+vc) {
		goto fb
	}
	mu = gp
fc:
	mv = mu + 1
fd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ir = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ir + 1
	qd = *(*int32)(unsafe.Add(a, uint32(c)+4))
	qe = 32
	*(*uint8)(unsafe.Add(a, uint32(ir+qd))) = uint8(qe)
	mw = 1
	mx = mv - mw
	if uint64(mw) < uint64(mx) {
		mv = mx
		goto fd
	}
fe:
	d2 = 0
	goto ep
fb:
	m.StepsLeft = b - 1
	iq = Fn15341(m, c, gp)
	a = m.M
	b = m.StepsLeft
	qc = m.ExcPending
	if qc != 0 {
		goto a
	}
	if iq <= 0 {
		goto fe
	}
	mu = base.I64_extend_i32_u(iq)
	goto fc
eq:
	m.StepsLeft = b - 1
	Fn15337(m, c, d+96, base.I32_wrap_i64(aj))
	a = m.M
	b = m.StepsLeft
	qf = m.ExcPending
	if qf != 0 {
		goto a
	}
	goto aB
es:
	d3 = gq
	goto et
eu:
	m.StepsLeft = b - 1
	qh = Fn15341(m, c, gs)
	a = m.M
	b = m.StepsLeft
	qi = m.ExcPending
	if qi != 0 {
		goto a
	}
	goto ev
ew:
	m.StepsLeft = b - 1
	Fn15337(m, c, iv, bQ)
	a = m.M
	b = m.StepsLeft
	ql = m.ExcPending
	if ql != 0 {
		goto a
	}
	goto W
eg:
	ix = 0
	eU = *(*int32)(unsafe.Add(a, uint32(e)+4))
	qm = *(*int32)(unsafe.Add(a, uint32(e)))
	if qm <= eU {
		bR = ix
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = eU + 1
	iy = 0
	qn = *(*int32)(unsafe.Add(a, uint32(e)+8))
	cp = *(*int32)(unsafe.Add(a, uint32(qn+eU<<2)))
	if cp == iy {
		bR = iy
		goto G
	}
	iz = int32(*(*uint16)(unsafe.Add(a, uint32(cp)+16)))
	iA = 514
	if iz&iA != iA {
		goto aE
	}
	qo = int32(*(*uint8)(unsafe.Add(a, uint32(cp)+18)))
	if qo != 1 {
		goto aE
	}
	qp = *(*int32)(unsafe.Add(a, uint32(cp)+8))
	bR = qp
G:
	if bR != 0 {
		goto ff
	}
	iB = 8986334
fg:
	bo = f
	at = iB
	bp = ix
	goto S
aE:
	if iz&1 != 0 {
		bR = 0
		goto G
	}
	m.StepsLeft = b - 1
	qq = Fn15340(m, cp, 1)
	a = m.M
	b = m.StepsLeft
	qr = m.ExcPending
	if qr != 0 {
		goto a
	}
	bR = qq
	goto G
ff:
	iB = bR
	goto fg
eh:
	iC = ag
	goto ei
ej:
	kj = df
	fq = ag
	kk = ag
	goto ar
U:
	qz = *(*int32)(unsafe.Add(a, _consts[54]))
	m.StepsLeft = b - 1
	qA = m.T0[qz].(func(*base.Module, int32) int32)(m, ag)
	a = m.M
	b = m.StepsLeft
	qB = m.ExcPending
	if qB != 0 {
		goto a
	}
	eV = qA
	goto aA
dY:
	qP = base.B2i32(x != 23)
	if x != 23 {
		goto aF
	}
	iH = aW + 1
	qQ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(qQ) <= uint32(iH) {
		goto fh
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = iH
	qS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	qT = 34
	*(*uint8)(unsafe.Add(a, uint32(qS+aW))) = uint8(qT)
aF:
	if r < 0 {
		goto fi
	}
	if z&255 == 0 {
		d4 = r
		goto aG
	}
	gu = 0
	if base.B2i32(r == gu) == 0 {
		goto fj
	}
	gB = gu
fk:
	e0 = aV + base.I32_wrap_i64(gB)
	mE = gB - 1
fl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mF = mE + 1
	qU = int32(*(*int8)(unsafe.Add(a, uint32(e0))))
	if qU < -64 {
		e0 = e0 + 1
		mE = mF
		goto fl
	}
	d4 = mF
aG:
	if d4 <= 0 {
		goto x
	}
	d5 = d4
fm:
	mG = 0
	b7 = mG
	cS = mG
fn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(aV+base.I32_wrap_i64(b7)))))
	iJ = base.B2i32(uint32(aK) < 32)
	if iJ|base.B2i32(aK == 34)|base.B2i32(aK == 92) == 0 {
		goto fo
	}
	if b7 <= cS {
		goto X
	}
	iK = aV + base.I32_wrap_i64(cS)
	gC = b7 - cS
	iL = *(*int32)(unsafe.Add(a, uint32(c)+16))
	mH = gC + base.I64_extend_i32_u(iL)
	vg = int64(*(*uint32)(unsafe.Add(a, uint32(c)+8)))
	if uint64(vg) <= uint64(mH) {
		goto fp
	}
	*(*uint32)(unsafe.Add(a, uint32(c)+16)) = uint32(mH)
	iM = base.I32_wrap_i64(gC)
	if iM == 0 {
		goto X
	}
	qW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	base.MemoryCopy(m, qW+iL, iK, iM)
X:
	if aK == 0 {
		goto x
	}
	vh = int64(*(*uint32)(unsafe.Add(a, uint32(c)+8)))
	vi = int64(*(*uint32)(unsafe.Add(a, uint32(c)+16)))
	if uint64(vh) <= uint64(vi+1) {
		goto fq
	}
	iO = 1
fr:
	iP = iO + 1
fs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iQ = *(*int32)(unsafe.Add(a, uint32(c)+16))
	e1 = 1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = iQ + e1
	qY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	qZ = 92
	*(*uint8)(unsafe.Add(a, uint32(iQ+qY))) = uint8(qZ)
	iR = iP - e1
	if uint32(e1) < uint32(iR) {
		iP = iR
		goto fs
	}
ft:
	mI = b7 + 1
	if iJ == 0 {
		goto fu
	}
	if int32(1)<<(uint(aK)%32)&14080 != 0 {
		goto fv
	}
	i2 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	i3 = i2 + 3
	q5 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(q5) <= uint32(i3) {
		goto fw
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = i3
	q7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	i4 = q7 + i2
	q8 = int32(*(*uint8)(unsafe.Add(a, _consts[78])))
	*(*uint8)(unsafe.Add(a, uint32(i4)+2)) = uint8(q8)
	q9 = int32(*(*uint16)(unsafe.Add(a, _consts[79])))
	*(*uint16)(unsafe.Add(a, uint32(i4))) = uint16(q9)
fx:
	ra = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aK)>>4))+uint32(_consts[80]))))
	vn = int64(*(*uint32)(unsafe.Add(a, uint32(c)+8)))
	vo = int64(*(*uint32)(unsafe.Add(a, uint32(c)+16)))
	if uint64(vn) <= uint64(vo+1) {
		goto fy
	}
	i6 = 1
fz:
	i7 = i6 + 1
fA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	e4 = 1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = i8 + e4
	rc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*uint8)(unsafe.Add(a, uint32(i8+rc))) = uint8(ra)
	i9 = i7 - e4
	if uint32(e4) < uint32(i9) {
		i7 = i9
		goto fA
	}
fB:
	rd = int32(*(*uint8)(unsafe.Add(a, uint32(aK&15)+uint32(_consts[80]))))
	vp = int64(*(*uint32)(unsafe.Add(a, uint32(c)+8)))
	vq = int64(*(*uint32)(unsafe.Add(a, uint32(c)+16)))
	if uint64(vp) <= uint64(vq+1) {
		goto fC
	}
	jb = 1
fD:
	jc = jb + 1
fE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jd = *(*int32)(unsafe.Add(a, uint32(c)+16))
	e5 = 1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = jd + e5
	rf = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*uint8)(unsafe.Add(a, uint32(jd+rf))) = uint8(rd)
	je = jc - e5
	if uint32(e5) < uint32(je) {
		jc = je
		goto fE
	}
y:
	gD = mI
	cT = mI
fF:
	if gD != d5 {
		b7 = gD
		cS = cT
		goto fn
	}
	if d5 <= cT {
		goto x
	}
	jf = aV + base.I32_wrap_i64(cT)
	gE = d5 - cT
	jg = *(*int32)(unsafe.Add(a, uint32(c)+16))
	mJ = gE + base.I64_extend_i32_u(jg)
	vr = int64(*(*uint32)(unsafe.Add(a, uint32(c)+8)))
	if uint64(vr) <= uint64(mJ) {
		goto fG
	}
	*(*uint32)(unsafe.Add(a, uint32(c)+16)) = uint32(mJ)
	jh = base.I32_wrap_i64(gE)
	if jh == 0 {
		goto x
	}
	rh = *(*int32)(unsafe.Add(a, uint32(c)+4))
	base.MemoryCopy(m, rh+jg, jf, jh)
x:
	if x != 23 {
		bv = cR
		ah = bl
		aX = aW
		goto n
	}
	ji = *(*int32)(unsafe.Add(a, uint32(c)+16))
	jj = ji + 1
	ri = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(ri) <= uint32(jj) {
		goto fH
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = jj
	rk = *(*int32)(unsafe.Add(a, uint32(c)+4))
	rl = 34
	*(*uint8)(unsafe.Add(a, uint32(rk+ji))) = uint8(rl)
	bv = cR
	ah = bl
	aX = aW
	goto n
dX:
	eW = *(*int32)(unsafe.Add(a, uint32(e)+4))
	qF = *(*int32)(unsafe.Add(a, uint32(e)))
	if qF <= eW {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = eW + 1
	qG = *(*int32)(unsafe.Add(a, uint32(e)+8))
	cr = *(*int32)(unsafe.Add(a, uint32(qG+eW<<2)))
	if cr == 0 {
		goto Y
	}
	iE = int32(*(*uint16)(unsafe.Add(a, uint32(cr)+16)))
	iF = 514
	if iE&iF != iF {
		goto aH
	}
	qH = int32(*(*uint8)(unsafe.Add(a, uint32(cr)+18)))
	if qH != 1 {
		goto aH
	}
	qI = *(*int32)(unsafe.Add(a, uint32(cr)+8))
	bl = f
	aV = qI
	goto ax
Y:
	eX = *(*int32)(unsafe.Add(a, uint32(c)+16))
	mD = base.I64_extend_i32_s(eX)
	if x == 23 {
		gt = mD
		eY = f
		cs = eX
		goto dZ
	}
	bv = mD
	ah = f
	aX = eX
	goto n
aH:
	if iE&1 != 0 {
		goto Y
	}
	m.StepsLeft = b - 1
	qJ = Fn15340(m, cr, 1)
	a = m.M
	b = m.StepsLeft
	qK = m.ExcPending
	if qK != 0 {
		goto a
	}
	bl = f
	aV = qJ
	goto ax
d0:
	m.StepsLeft = b - 1
	Fn15337(m, c, 8596925, 4)
	a = m.M
	b = m.StepsLeft
	qN = m.ExcPending
	if qN != 0 {
		goto a
	}
	bv = gt
	ah = eY
	aX = cs
	goto n
fh:
	m.StepsLeft = b - 1
	Fn15337(m, c, 8936864, 1)
	a = m.M
	b = m.StepsLeft
	qR = m.ExcPending
	if qR != 0 {
		goto a
	}
	goto aF
fi:
	d5 = 2147483647
	goto fm
fj:
	eZ = aV
	gv = gu
	gw = r
fI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iI = int32(*(*int8)(unsafe.Add(a, uint32(eZ))))
	if iI != 0 {
		goto fJ
	}
	gz = gv
	gA = gw
fK:
	if gz != gA {
		d4 = gA
		goto aG
	}
	gB = gz
	goto fk
fJ:
	gx = gv + 1
	gy = gw + base.I64_extend_i32_u(base.B2i32(iI < -64))
	if gx < gy {
		eZ = eZ + 1
		gv = gx
		gw = gy
		goto fI
	}
	gz = gx
	gA = gy
	goto fK
fo:
	gD = b7 + 1
	cT = cS
	goto fF
fp:
	m.StepsLeft = b - 1
	Fn15337(m, c, iK, base.I32_wrap_i64(gC))
	a = m.M
	b = m.StepsLeft
	qV = m.ExcPending
	if qV != 0 {
		goto a
	}
	goto X
fq:
	m.StepsLeft = b - 1
	iN = Fn15341(m, c, 1)
	a = m.M
	b = m.StepsLeft
	qX = m.ExcPending
	if qX != 0 {
		goto a
	}
	if iN <= 0 {
		goto ft
	}
	iO = iN
	goto fr
fu:
	vj = int64(*(*uint32)(unsafe.Add(a, uint32(c)+8)))
	vk = int64(*(*uint32)(unsafe.Add(a, uint32(c)+16)))
	if uint64(vj) <= uint64(vk+1) {
		goto fL
	}
	iT = 1
fM:
	iU = iT + 1
fN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iV = *(*int32)(unsafe.Add(a, uint32(c)+16))
	e2 = 1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = iV + e2
	q1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*uint8)(unsafe.Add(a, uint32(iV+q1))) = uint8(aK)
	iW = iU - e2
	if uint32(e2) < uint32(iW) {
		iU = iW
		goto fN
	}
	goto y
fL:
	m.StepsLeft = b - 1
	iS = Fn15341(m, c, 1)
	a = m.M
	b = m.StepsLeft
	q0 = m.ExcPending
	if q0 != 0 {
		goto a
	}
	if iS <= 0 {
		goto y
	}
	iT = iS
	goto fM
fv:
	q2 = int32(*(*uint8)(unsafe.Add(a, uint32(aK)+uint32(_consts[81]))))
	vl = int64(*(*uint32)(unsafe.Add(a, uint32(c)+8)))
	vm = int64(*(*uint32)(unsafe.Add(a, uint32(c)+16)))
	if uint64(vl) <= uint64(vm+1) {
		goto fO
	}
	iY = 1
fP:
	iZ = iY + 1
fQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i0 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	e3 = 1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = i0 + e3
	q4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*uint8)(unsafe.Add(a, uint32(i0+q4))) = uint8(q2)
	i1 = iZ - e3
	if uint32(e3) < uint32(i1) {
		iZ = i1
		goto fQ
	}
	goto y
fO:
	m.StepsLeft = b - 1
	iX = Fn15341(m, c, 1)
	a = m.M
	b = m.StepsLeft
	q3 = m.ExcPending
	if q3 != 0 {
		goto a
	}
	if iX <= 0 {
		goto y
	}
	iY = iX
	goto fP
fw:
	m.StepsLeft = b - 1
	Fn15337(m, c, 8888988, 3)
	a = m.M
	b = m.StepsLeft
	q6 = m.ExcPending
	if q6 != 0 {
		goto a
	}
	goto fx
fy:
	m.StepsLeft = b - 1
	i5 = Fn15341(m, c, 1)
	a = m.M
	b = m.StepsLeft
	rb = m.ExcPending
	if rb != 0 {
		goto a
	}
	if i5 <= 0 {
		goto fB
	}
	i6 = i5
	goto fz
fC:
	m.StepsLeft = b - 1
	ja = Fn15341(m, c, 1)
	a = m.M
	b = m.StepsLeft
	re = m.ExcPending
	if re != 0 {
		goto a
	}
	if ja <= 0 {
		goto y
	}
	jb = ja
	goto fD
fG:
	m.StepsLeft = b - 1
	Fn15337(m, c, jf, base.I32_wrap_i64(gE))
	a = m.M
	b = m.StepsLeft
	rg = m.ExcPending
	if rg != 0 {
		goto a
	}
	goto x
fH:
	m.StepsLeft = b - 1
	Fn15337(m, c, 8936864, 1)
	a = m.M
	b = m.StepsLeft
	rj = m.ExcPending
	if rj != 0 {
		goto a
	}
	bv = cR
	ah = bl
	aX = aW
	goto n
d1:
	u = g + 1
	ad = ah
	ae = o
	goto e
d2:
	u = g + 1
	ad = ah
	ae = o
	goto e
d4:
	u = g + 1
	ad = ah
	ae = o
	goto e
d5:
	m.StepsLeft = b - 1
	jq = Fn15341(m, c, d7)
	a = m.M
	b = m.StepsLeft
	rp = m.ExcPending
	if rp != 0 {
		goto a
	}
	if jq <= 0 {
		goto az
	}
	mN = base.I64_extend_i32_u(jq)
	goto d6
d8:
	u = g + 1
	ad = ah
	ae = o
	goto e
d9:
	u = g + 1
	ad = ah
	ae = o
	goto e
ea:
	u = g + 1
	ad = ah
	ae = o
	goto e
eb:
	rt = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ru = 0
	*(*uint8)(unsafe.Add(a, uint32(rt+js))) = uint8(ru)
	rv = *(*int32)(unsafe.Add(a, uint32(c)+4))
	jt = rv
	goto ec
ed:
	base.MemoryCopy(m, e7+e8, e8, ju)
	goto ee
ef:
	u = g + 1
	ad = ah
	ae = o
	goto e
dL:
	e9 = 0
	fa = *(*int32)(unsafe.Add(a, uint32(e)+4))
	rw = *(*int32)(unsafe.Add(a, uint32(e)))
	if rw <= fa {
		aY = e9
		bS = f
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = fa + 1
	rx = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ct = *(*int32)(unsafe.Add(a, uint32(rx+fa<<2)))
	if ct == 0 {
		aY = e9
		bS = f
		goto v
	}
	jv = int32(*(*uint16)(unsafe.Add(a, uint32(ct)+16)))
	jw = 514
	if jv&jw != jw {
		goto fR
	}
	ry = int32(*(*uint8)(unsafe.Add(a, uint32(ct)+18)))
	if ry == 1 {
		rz = *(*int32)(unsafe.Add(a, uint32(ct)+8))
		aY = rz
		bS = f
		goto v
	}
fR:
	if jv&1 != 0 {
		aY = e9
		bS = f
		goto v
	}
	m.StepsLeft = b - 1
	rA = Fn15340(m, ct, 1)
	a = m.M
	b = m.StepsLeft
	rB = m.ExcPending
	if rB != 0 {
		goto a
	}
	aY = rA
	bS = f
	goto v
dM:
	bT = 34
	goto dN
dO:
	jz = 8807104
	goto dP
dQ:
	aZ = aY
	goto dR
dT:
	jB = 0
	jC = 192
	if base.B2i32(z&255 == jB)|base.B2i32(fc&jC != jC) == jB {
		goto fS
	}
	gG = cU + 1
fT:
	mV = gF + base.I64_extend_i32_u(base.B2i32(fc == bT))
	mW = mS - 1
	if mW != 0 {
		cU = gG
		gF = mV
		mS = mW
		goto dS
	}
	aN = gG
	cV = mV
	goto dU
fS:
	fd = aZ + 1 + jA
	mT = cU
fU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mU = mT + 1
	rF = int32(*(*int8)(unsafe.Add(a, uint32(fd))))
	if rF < -64 {
		fd = fd + 1
		mT = mU
		goto fU
	}
	gG = mU
	goto fT
dV:
	dg = aZ
	mX = b9
	mY = b9
	mZ = b9
fV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jD = int32(*(*uint8)(unsafe.Add(a, uint32(dg+1))))
	jE = 92
	jF = int32(*(*uint8)(unsafe.Add(a, uint32(dg))))
	gH = base.I64_extend_i32_u(base.B2i32(jD == jE)) + (mX + base.I64_extend_i32_u(base.B2i32(jF == jE)))
	jG = 32
	gI = base.I64_extend_i32_u(base.B2i32(uint32(jD) < uint32(jG))) + (mY + base.I64_extend_i32_u(base.B2i32(uint32(jF) < uint32(jG))))
	gJ = mZ + 2
	if aN&9223372036854775806 != gJ {
		dg = dg + 2
		mX = gH
		mY = gI
		mZ = gJ
		goto fV
	}
	if aN&1 == 0 {
		d9 = aN
		ea = cV
		gN = gH
		eb = gI
		goto T
	}
	m0 = gH
	m1 = gI
	m2 = gJ
	goto dW
dG:
	jJ = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	rH = Fn17670(m, a0)
	a = m.M
	b = m.StepsLeft
	cu = rH & 1073741823
	jK = jJ + cu
	rI = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(rI) <= uint32(jK) {
		goto fW
	}
	gK = 0
	dh = 0
	if cu == dh {
		Q = c
		R = g
		ab = gK
		S = y
		T = o
		U = dh
		V = d
		W = e
		X = h
		Y = j
		Z = i
		aa = l
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = jK
	if cu == 0 {
		Q = c
		R = g
		ab = gK
		S = y
		T = o
		U = dh
		V = d
		W = e
		X = h
		Y = j
		Z = i
		aa = l
		goto c
	}
	rK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	base.MemoryCopy(m, rK+jJ, a0, cu)
	Q = c
	R = g
	ab = gK
	S = y
	T = o
	U = dh
	V = d
	W = e
	X = h
	Y = j
	Z = i
	aa = l
	goto c
fW:
	m.StepsLeft = b - 1
	Fn15337(m, c, a0, cu)
	a = m.M
	b = m.StepsLeft
	rJ = m.ExcPending
	if rJ != 0 {
		goto a
	}
	a3 = c
	a4 = g
	a5 = y
	a6 = o
	a7 = d
	a8 = e
	a9 = h
	ba = j
	bb = i
	bc = l
	goto i
fX:
	Q = c
	R = g
	ab = 0
	S = y
	T = o
	U = 0
	V = d
	W = e
	X = h
	Y = j
	Z = i
	aa = l
	goto c
dH:
	rL = int32(*(*uint8)(unsafe.Add(a, uint32(aL)+15)))
	if rL&1 != 0 {
		bU = di
		goto Z
	}
	rM = int32(*(*uint8)(unsafe.Add(a, uint32(aL)+13)))
	if rM&4 != 0 {
		bU = di
		goto Z
	}
	dj = *(*int32)(unsafe.Add(a, uint32(aL)+44))
	if dj == 0 {
		bU = di
		goto Z
	}
	jL = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	rN = Fn17670(m, dj)
	a = m.M
	b = m.StepsLeft
	cv = rN & 1073741823
	jM = jL + cv
	rO = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(rO) <= uint32(jM) {
		goto fY
	}
	if cv == 0 {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = jM
	if cv == 0 {
		goto aa
	}
	rQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	base.MemoryCopy(m, rQ+jL, dj, cv)
aa:
	jN = *(*int32)(unsafe.Add(a, uint32(c)+16))
	jO = jN + 1
	rR = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(rR) <= uint32(jO) {
		goto fZ
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = jO
	rT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	rU = 46
	*(*uint8)(unsafe.Add(a, uint32(rT+jN))) = uint8(rU)
f0:
	jP = *(*int32)(unsafe.Add(a, uint32(aL)))
	if jP == 0 {
		goto f1
	}
	bU = jP
Z:
	jQ = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	rV = Fn17670(m, bU)
	a = m.M
	b = m.StepsLeft
	cw = rV & 1073741823
	jR = jQ + cw
	rW = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(jR) < uint32(rW) {
		goto f2
	}
	m.StepsLeft = b - 1
	Fn15337(m, c, bU, cw)
	a = m.M
	b = m.StepsLeft
	rX = m.ExcPending
	if rX != 0 {
		goto a
	}
	a3 = c
	a4 = g
	a5 = y
	a6 = o
	a7 = d
	a8 = e
	a9 = h
	ba = j
	bb = i
	bc = l
	goto i
f2:
	gL = 0
	dk = 0
	if cw == dk {
		Q = c
		R = g
		ab = gL
		S = y
		T = o
		U = dk
		V = d
		W = e
		X = h
		Y = j
		Z = i
		aa = l
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = jR
	if cw == 0 {
		Q = c
		R = g
		ab = gL
		S = y
		T = o
		U = dk
		V = d
		W = e
		X = h
		Y = j
		Z = i
		aa = l
		goto c
	}
	r1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	base.MemoryCopy(m, r1+jQ, bU, cw)
	Q = c
	R = g
	ab = gL
	S = y
	T = o
	U = dk
	V = d
	W = e
	X = h
	Y = j
	Z = i
	aa = l
	goto c
f1:
	rY = *(*int32)(unsafe.Add(a, uint32(c)+16))
	rZ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(rY) < uint32(rZ) {
		goto fX
	}
	jS = 0
	m.StepsLeft = b - 1
	Fn15337(m, c, jS, jS)
	a = m.M
	b = m.StepsLeft
	r0 = m.ExcPending
	if r0 != 0 {
		goto a
	}
	a3 = c
	a4 = g
	a5 = y
	a6 = o
	a7 = d
	a8 = e
	a9 = h
	ba = j
	bb = i
	bc = l
	goto i
fY:
	m.StepsLeft = b - 1
	Fn15337(m, c, dj, cv)
	a = m.M
	b = m.StepsLeft
	rP = m.ExcPending
	if rP != 0 {
		goto a
	}
	goto aa
fZ:
	m.StepsLeft = b - 1
	Fn15337(m, c, 8897105, 1)
	a = m.M
	b = m.StepsLeft
	rS = m.ExcPending
	if rS != 0 {
		goto a
	}
	goto f0
dI:
	jT = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	r2 = Fn17670(m, a0)
	a = m.M
	b = m.StepsLeft
	cx = r2 & 1073741823
	jU = jT + cx
	r3 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(r3) <= uint32(jU) {
		goto f3
	}
	gM = 0
	dl = 0
	if cx == dl {
		Q = c
		R = g
		ab = gM
		S = y
		T = o
		U = dl
		V = d
		W = e
		X = h
		Y = j
		Z = i
		aa = l
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = jU
	if cx == 0 {
		Q = c
		R = g
		ab = gM
		S = y
		T = o
		U = dl
		V = d
		W = e
		X = h
		Y = j
		Z = i
		aa = l
		goto c
	}
	r5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	base.MemoryCopy(m, r5+jT, a0, cx)
	Q = c
	R = g
	ab = gM
	S = y
	T = o
	U = dl
	V = d
	W = e
	X = h
	Y = j
	Z = i
	aa = l
	goto c
f3:
	m.StepsLeft = b - 1
	Fn15337(m, c, a0, cx)
	a = m.M
	b = m.StepsLeft
	r4 = m.ExcPending
	if r4 != 0 {
		goto a
	}
	a3 = c
	a4 = g
	a5 = y
	a6 = o
	a7 = d
	a8 = e
	a9 = h
	ba = j
	bb = i
	bc = l
	goto i
dJ:
	r8 = *(*int32)(unsafe.Add(a, uint32(fe)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = r8
	m.StepsLeft = b - 1
	Fn15342(m, c, 8899210, d+48)
	a = m.M
	b = m.StepsLeft
	r9 = m.ExcPending
	if r9 != 0 {
		goto a
	}
	Q = c
	R = g
	ab = d8
	S = y
	T = o
	U = cy
	V = d
	W = e
	X = h
	Y = j
	Z = i
	aa = l
	goto c
dK:
	sa = *(*int32)(unsafe.Add(a, uint32(aL)+32))
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = sa
	m.StepsLeft = b - 1
	Fn15342(m, c, 8815973, d+32)
	a = m.M
	b = m.StepsLeft
	sb = m.ExcPending
	if sb != 0 {
		goto a
	}
	Q = c
	R = g
	ab = d8
	S = y
	T = o
	U = cy
	V = d
	W = e
	X = h
	Y = j
	Z = i
	aa = l
	goto c
dE:
	if a1 == 0 {
		goto f
	}
	sf = int32(*(*uint8)(unsafe.Add(a, uint32(a1)+5)))
	if sf&8 != 0 {
		goto f
	}
	dm = *(*int32)(unsafe.Add(a, uint32(a1)+8))
	if dm != 0 {
		goto f4
	}
	sj = *(*int32)(unsafe.Add(a, uint32(c)+16))
	sk = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(sj) < uint32(sk) {
		goto H
	}
	jY = 0
f5:
	m.StepsLeft = b - 1
	Fn15337(m, c, dm, jY)
	a = m.M
	b = m.StepsLeft
	sl = m.ExcPending
	if sl != 0 {
		goto a
	}
H:
	sm = *(*int32)(unsafe.Add(a, uint32(c)))
	dn = a1
f6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ff = *(*int32)(unsafe.Add(a, uint32(dn)+4))
	if ff&81920 != 0 {
		goto f
	}
	if ff&3 == 0 {
		goto f7
	}
f8:
	j0 = *(*int32)(unsafe.Add(a, uint32(dn)+12))
	if j0 != 0 {
		dn = j0
		goto f6
	}
	goto f
f4:
	jW = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	sg = Fn17670(m, dm)
	a = m.M
	b = m.StepsLeft
	cz = sg & 1073741823
	jX = jW + cz
	sh = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(sh) <= uint32(jX) {
		jY = cz
		goto f5
	}
	if cz == 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = jX
	if cz == 0 {
		goto H
	}
	si = *(*int32)(unsafe.Add(a, uint32(c)+4))
	base.MemoryCopy(m, si+jW, dm, cz)
	goto H
f9:
	if ff&1073741824 != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(sm)+68)) = jZ
	a3 = c
	a4 = g
	a5 = f + 4
	a6 = o
	a7 = d
	a8 = e
	a9 = h
	ba = j
	bb = i
	bc = l
	goto i
f7:
	jZ = *(*int32)(unsafe.Add(a, uint32(dn)+36))
	if 0 < jZ {
		goto f9
	}
	goto f8
dF:
	m.StepsLeft = b - 1
	Fn15337(m, c, j1, cA)
	a = m.M
	b = m.StepsLeft
	so = m.ExcPending
	if so != 0 {
		goto a
	}
	goto aw
dD:
	m4 = m3
	m5 = 0
	goto av
dy:
	m8 = m7 + 10
	goto dz
dA:
	j6 = 2
	goto dB
aI:
	if bm == 0 {
		bw = 0
		goto aJ
	}
	if bm == 2 {
		goto ga
	}
	sD = 39
	*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(sD)
	bw = 1
aJ:
	if dp == 0 {
		goto gb
	}
	if aG <= 0 {
		aO = bw
		goto z
	}
	nb = 0
	if aG != 1 {
		goto gc
	}
	eh = bw
	nf = nb
gd:
	fl = int32(*(*int8)(unsafe.Add(a, uint32(aZ+base.I32_wrap_i64(nf)))))
	*(*uint8)(unsafe.Add(a, uint32(A+base.I32_wrap_i64(eh)))) = uint8(fl)
	ng = eh + 1
	if fl != bT {
		goto ge
	}
	*(*uint8)(unsafe.Add(a, uint32(A+base.I32_wrap_i64(ng)))) = uint8(fl)
	aO = eh + 2
z:
	if bm == 0 {
		ei = aO
		goto aK
	}
	sJ = 39
	*(*uint8)(unsafe.Add(a, uint32(A+base.I32_wrap_i64(aO)))) = uint8(sJ)
	nh = aO + 1
	if bm != 2 {
		goto gf
	}
	sK = 41
	*(*uint8)(unsafe.Add(a, uint32(A+base.I32_wrap_i64(nh)))) = uint8(sK)
	ei = aO + 2
aK:
	sL = 0
	*(*uint8)(unsafe.Add(a, uint32(A+base.I32_wrap_i64(ei)))) = uint8(sL)
	I = ei
	ap = p
	au = bS
	am = A
	av = kb
	bq = z
	goto k
dv:
	A = d + 96
	kb = 0
	goto aI
au:
	sw = *(*int32)(unsafe.Add(a, _consts[13]))
	if sw != 0 {
		goto gg
	}
	m.StepsLeft = b - 1
	sx = Fn15332(m)
	a = m.M
	b = m.StepsLeft
	sy = m.ExcPending
	if sy != 0 {
		goto a
	}
	j9 = base.B2i32(sx != 0)
gh:
	ka = 0
	if j9|base.B2i32(base.I32_wrap_i64(cW) <= ka) == ka {
		goto gi
	}
gj:
	sA = 7
	*(*uint8)(unsafe.Add(a, uint32(c)+20)) = uint8(sA)
	sB = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if sB == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn15343(m, c)
	a = m.M
	b = m.StepsLeft
	sC = m.ExcPending
	if sC != 0 {
		goto a
	}
	goto b
dw:
	m.StepsLeft = b - 1
	Fn15343(m, c)
	a = m.M
	b = m.StepsLeft
	su = m.ExcPending
	if su != 0 {
		goto a
	}
	goto dx
gg:
	j9 = 0
	goto gh
gi:
	m.StepsLeft = b - 1
	fh = Fn15333(m, cW)
	a = m.M
	b = m.StepsLeft
	sz = m.ExcPending
	if sz != 0 {
		goto a
	}
	if fh != 0 {
		A = fh
		kb = fh
		goto aI
	}
	goto gj
ga:
	*(*int64)(unsafe.Add(a, uint32(A))) = 2821631011025677941
	bw = 8
	goto aJ
gb:
	if aG <= 0 {
		aO = bw
		goto z
	}
	m9 = aG
	ca = bw
	fi = aZ
gk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cC = A + base.I32_wrap_i64(ca)
	bn = int32(*(*int8)(unsafe.Add(a, uint32(fi))))
	*(*uint8)(unsafe.Add(a, uint32(cC))) = uint8(bn)
	ed = ca + 1
	if bn == bT {
		goto gl
	}
	if bn == 92 {
		goto gm
	}
	if 31 < uint32(bn) {
		cX = ed
		goto ab
	}
	sF = 92
	*(*uint8)(unsafe.Add(a, uint32(cC))) = uint8(sF)
	sG = 117
	*(*uint8)(unsafe.Add(a, uint32(A+base.I32_wrap_i64(ed)))) = uint8(sG)
	kc = 15
	sH = int32(*(*uint8)(unsafe.Add(a, uint32(bn&kc)+uint32(_consts[80]))))
	*(*uint8)(unsafe.Add(a, uint32(cC+5))) = uint8(sH)
	if uint32(kc) < uint32(bn) {
		goto gn
	}
	kd = 48
gp:
	*(*uint8)(unsafe.Add(a, uint32(cC+4))) = uint8(kd)
	sI = 12336
	*(*uint16)(unsafe.Add(a, uint32(cC+2))) = uint16(sI)
	cX = ca + 6
ab:
	na = m9 - 1
	if base.B2i32(na == 0) == 0 {
		m9 = na
		ca = cX
		fi = fi + 1
		goto gk
	}
	aO = cX
	goto z
gl:
	*(*uint8)(unsafe.Add(a, uint32(A+base.I32_wrap_i64(ed)))) = uint8(bn)
	cX = ca + 2
	goto ab
gm:
	sE = 92
	*(*uint8)(unsafe.Add(a, uint32(A+base.I32_wrap_i64(ed)))) = uint8(sE)
	cX = ca + 2
	goto ab
gn:
	kd = 49
	goto gp
gc:
	dr = aZ
	ee = bw
	nc = nb
gq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fj = int32(*(*int8)(unsafe.Add(a, uint32(dr))))
	*(*uint8)(unsafe.Add(a, uint32(A+base.I32_wrap_i64(ee)))) = uint8(fj)
	nd = ee + 1
	if bT == fj {
		goto gr
	}
	ef = nd
gs:
	fk = int32(*(*int8)(unsafe.Add(a, uint32(dr+1))))
	*(*uint8)(unsafe.Add(a, uint32(A+base.I32_wrap_i64(ef)))) = uint8(fk)
	ne = ef + 1
	if bT == fk {
		goto gt
	}
	eg = ne
gu:
	gO = nc + 2
	if aG&9223372036854775806 != gO {
		dr = dr + 2
		ee = eg
		nc = gO
		goto gq
	}
	if aG&1 == 0 {
		aO = eg
		goto z
	}
	eh = eg
	nf = gO
	goto gd
gr:
	*(*uint8)(unsafe.Add(a, uint32(A+base.I32_wrap_i64(nd)))) = uint8(fj)
	ef = ee + 2
	goto gs
gt:
	*(*uint8)(unsafe.Add(a, uint32(A+base.I32_wrap_i64(ne)))) = uint8(fk)
	eg = ef + 2
	goto gu
ge:
	aO = ng
	goto z
gf:
	ei = nh
	goto aK
dt:
	if r == 0 {
		fo = at
		goto aL
	}
	cD = at
	gP = r
gv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ke = int32(*(*uint8)(unsafe.Add(a, uint32(cD))))
	if ke == 0 {
		fo = cD
		goto aL
	}
	if uint32(ke) < 192 {
		goto gw
	}
	kf = cD
gx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fm = kf + 1
	sM = int32(*(*int8)(unsafe.Add(a, uint32(fm))))
	if sM < -64 {
		kf = fm
		goto gx
	}
	fn = fm
gy:
	ni = 1
	if uint64(ni) < uint64(gP) {
		cD = fn
		gP = gP - ni
		goto gv
	}
	fo = fn
aL:
	I = base.I64_extend_i32_s(fo - at)
	ap = p
	au = bo
	am = at
	av = bp
	bq = 1
	goto k
gw:
	fn = cD + 1
	goto gy
ds:
	k = c
	B = g
	s = gQ
	ak = p
	C = bo
	v = at
	t = bp
	D = d
	E = e
	F = h
	ai = j
	G = i
	H = l
	goto d
di:
	k = c
	B = g
	s = I
	ak = ap
	C = au
	v = am
	t = av
	D = d
	E = e
	F = h
	ai = j
	G = i
	H = l
	goto d
dj:
	k = c
	B = g
	s = I
	ak = ap
	C = au
	v = am
	t = av
	D = d
	E = e
	F = h
	ai = j
	G = i
	H = l
	goto d
dk:
	k = c
	B = g
	s = I
	ak = ap
	C = au
	v = am
	t = av
	D = d
	E = e
	F = h
	ai = j
	G = i
	H = l
	goto d
dl:
	gR = I
	gS = ap
	goto dn
do:
	k = c
	B = g
	s = I
	ak = gS
	C = au
	v = am
	t = av
	D = d
	E = e
	F = h
	ai = j
	G = i
	H = l
	goto d
cx:
	*(*int64)(unsafe.Add(a, uint32(d)+60)) = 0
	if gT == 9218868437227405312 {
		goto gz
	}
	ft = 2
gA:
	*(*uint8)(unsafe.Add(a, uint32(d)+94)) = uint8(ft)
	k8 = ft
	fO = i
	goto db
gz:
	ft = 1
	goto gA
cy:
	fu = 18
	goto cz
cA:
	ny = base.I64_clz(gU)
	ej = gU << (uint(ny) % 64)
	fv = -1074 - base.I32_wrap_i64(ny)
	goto cB
ao:
	nB = *(*int64)(unsafe.Add(a, uint32(kv<<3)+uint32(_consts[82])))
	bx = 4294967295
	gW = nB & bx
	aP = 32
	nC = int64(uint64(gV) >> (uint(aP) % 64))
	nD = gW * nC
	gX = int64(uint64(nB) >> (uint(aP) % 64))
	nE = gV & bx
	nF = gX * nE
	nG = nE * gW
	nH = int64(*(*uint32)(unsafe.Add(a, uint32(kw<<2)+uint32(_consts[74]))))
	nI = gX * nH
	gY = nD&bx + nF&bx + int64(uint64(nG)>>(uint(aP)%64)) + int64(uint64(nI)>>(uint(aP)%64)) + int64(uint64(nG&bx+nI&bx+int64(uint64(gW*nH)>>(uint(aP)%64)))>>(uint(aP)%64))
	kx = base.I32_wrap_i64(gY)
	nJ = gX * nC
	gZ = nJ&bx + int64(uint64(nD)>>(uint(aP)%64)) + int64(uint64(nF)>>(uint(aP)%64)) + nJ&-4294967296 + int64(uint64(gY)>>(uint(aP)%64))
	if 0 <= gZ {
		goto gB
	}
	nL = gZ
	kz = kx
gC:
	*(*int32)(unsafe.Add(a, uint32(dt))) = kz
	cb = nL
	goto R
gD:
	ku = 12 - fw
	vx = *(*int64)(unsafe.Add(a, uint32(ku<<3)+uint32(_consts[73])))
	kv = 27 - ko
	gV = vx
	kw = ku
	goto ao
cC:
	if aA == -1 {
		goto gE
	}
	km = 0 - aA
	kn = 27
	fw = base.I32_div_u_s(km, kn)
	ko = km - fw*kn
	if ko != 0 {
		goto gD
	}
	kp = 13 - fw
	vv = *(*int64)(unsafe.Add(a, uint32(kp<<3)+uint32(_consts[73])))
	nA = vv
	kt = kp
	goto cE
gE:
	*(*int32)(unsafe.Add(a, uint32(dt))) = -858993460
	cb = -3689348814741910324
	goto R
cD:
	*(*int32)(unsafe.Add(a, uint32(dt))) = 0
	vw = *(*int64)(unsafe.Add(a, uint32(aA<<3)+uint32(_consts[82])))
	cb = vw
	goto R
gB:
	nK = 1
	ky = 1
	nL = int64(uint64(gY)>>31)&nK | gZ<<(uint(nK)%64)
	kz = kx<<(uint(ky)%32) | ky
	goto gC
cF:
	nV = int64(uint64(nU) >> (uint(base.I64_extend_i32_u(-2-kA)) % 64))
	nW = 1
	el = int64(uint64(nV<<(uint(nW)%64)&2+nV) >> (uint(nW) % 64))
	goto cG
cH:
	fy = kB
	em = el
gF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nX = 100
	g0 = base.I64_div_u_s(em, nX)
	sV = int32(*(*uint16)(unsafe.Add(a, uint32(base.I32_wrap_i64(em-g0*nX)<<1)+uint32(_consts[83]))))
	*(*uint16)(unsafe.Add(a, uint32(fy+d+70))) = uint16(sV)
	kC = fy - 2
	if 999 < uint64(em) {
		fy = kC
		em = g0
		goto gF
	}
	fz = kC
	g1 = g0
	goto cI
cJ:
	kD = fz - 1
	sW = base.I32_wrap_i64(g1) | 48
	*(*uint8)(unsafe.Add(a, uint32(i+kD))) = uint8(sW)
	bW = kD
	goto cK
cL:
	n = bW + i
	cF = aU
	dw = du
	a2 = cE
	goto ap
cM:
	sX = int32(*(*int8)(unsafe.Add(a, uint32(dv))))
	if sX < 53 {
		br = dv
		bY = cE
		goto t
	}
	fB = 1
	kE = i + (bW - fB)
	sY = 48
	*(*uint8)(unsafe.Add(a, uint32(kE))) = uint8(sY)
	sZ = *(*int32)(unsafe.Add(a, uint32(d)+64))
	kF = sZ + fB
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = kF
	n = kE
	cF = fB
	dw = kF
	a2 = 21 - bW
	goto ap
cN:
	dx = 20
	goto cO
cP:
	fC = cF
	goto cQ
ac:
	cd = g5 - 47
	bX = fG
	goto B
g:
	kO = P - 1
	kP = 3
	kQ = kO & kP
	n3 = int64(*(*int8)(unsafe.Add(a, uint32(n))))
	if uint32(kP) <= uint32(P-2) {
		goto gG
	}
	n5 = n3
	kT = 1
gH:
	fF = kT + n
	n6 = n5
	kU = kQ
gI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	vI = int64(*(*int8)(unsafe.Add(a, uint32(fF))))
	n7 = vI + n6*10 - 480
	kV = 1
	kW = kU - kV
	if kW != 0 {
		fF = fF + kV
		n6 = n7
		kU = kW
		goto gI
	}
	g5 = n7
	fG = P
	goto ac
cR:
	s0 = int32(*(*uint8)(unsafe.Add(a, uint32(n+14))))
	if s0 == 57 {
		goto gJ
	}
	if a2 <= dw {
		goto aq
	}
	aB = 17
	goto u
gJ:
	s1 = int32(*(*uint8)(unsafe.Add(a, uint32(n+13))))
	if s1 != 57 {
		goto gK
	}
	s2 = int32(*(*uint8)(unsafe.Add(a, uint32(n+12))))
	if s2 != 57 {
		goto gL
	}
	s3 = int32(*(*uint8)(unsafe.Add(a, uint32(n+11))))
	if s3 != 57 {
		goto gM
	}
	s4 = int32(*(*uint8)(unsafe.Add(a, uint32(n+10))))
	if s4 != 57 {
		goto gN
	}
	s5 = int32(*(*uint8)(unsafe.Add(a, uint32(n+9))))
	if s5 != 57 {
		goto gO
	}
	s6 = int32(*(*uint8)(unsafe.Add(a, uint32(n+8))))
	if s6 != 57 {
		goto gP
	}
	s7 = int32(*(*uint8)(unsafe.Add(a, uint32(n+7))))
	if s7 != 57 {
		goto gQ
	}
	s8 = int32(*(*uint8)(unsafe.Add(a, uint32(n+6))))
	if s8 != 57 {
		goto gR
	}
	s9 = int32(*(*uint8)(unsafe.Add(a, uint32(n+5))))
	if s9 != 57 {
		goto gS
	}
	ta = int32(*(*uint8)(unsafe.Add(a, uint32(n+4))))
	if ta != 57 {
		goto gT
	}
	tb = int32(*(*uint8)(unsafe.Add(a, uint32(n+3))))
	if tb != 57 {
		goto gU
	}
	tc = int32(*(*uint8)(unsafe.Add(a, uint32(n+2))))
	if tc != 57 {
		goto gV
	}
	td = int32(*(*uint8)(unsafe.Add(a, uint32(n+1))))
	if td != 57 {
		goto gW
	}
	nY = int64(*(*int8)(unsafe.Add(a, uint32(n))))
	if nY == 57 {
		goto gX
	}
	g5 = nY
	fG = 1
	goto ac
gK:
	P = 14
	goto g
gL:
	P = 13
	goto g
gM:
	P = 12
	goto g
gN:
	P = 11
	goto g
gO:
	P = 10
	goto g
gP:
	P = 9
	goto g
gQ:
	P = 8
	goto g
gR:
	P = 7
	goto g
gS:
	P = 6
	goto g
gT:
	P = 5
	goto g
gU:
	P = 4
	goto g
gV:
	P = 3
	goto g
gW:
	P = 2
	goto g
gX:
	cd = 1
	bX = 0
	goto B
cT:
	nZ = g2
	dA = 0
gY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dB = n + dA
	vz = int64(*(*int8)(unsafe.Add(a, uint32(dB+1))))
	en = 10
	vA = int64(*(*int8)(unsafe.Add(a, uint32(dB+2))))
	vB = int64(*(*int8)(unsafe.Add(a, uint32(dB+3))))
	kI = 4
	vC = int64(*(*int8)(unsafe.Add(a, uint32(dB+kI))))
	g3 = (((vz+nZ*en)*en+vA)*en+vB)*en + vC - 53328
	kJ = dA + kI
	if cG&-4 != kJ {
		nZ = g3
		dA = kJ
		goto gY
	}
	if (dy+1)&3 == 0 {
		cd = g3
		bX = dz
		goto B
	}
	n0 = g3
	kK = dA + 5
	goto cU
gG:
	n4 = n3
	dC = 0
gZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dD = n + dC
	vE = int64(*(*int8)(unsafe.Add(a, uint32(dD+1))))
	eo = 10
	vF = int64(*(*int8)(unsafe.Add(a, uint32(dD+2))))
	vG = int64(*(*int8)(unsafe.Add(a, uint32(dD+3))))
	kR = 4
	vH = int64(*(*int8)(unsafe.Add(a, uint32(dD+kR))))
	g4 = (((vE+n4*eo)*eo+vF)*eo+vG)*eo + vH - 533280
	kS = dC + kR
	if kO&-4 != kS {
		n4 = g4
		dC = kS
		goto gZ
	}
	if kQ == 0 {
		g5 = g4
		fG = P
		goto ac
	}
	n5 = g4
	kT = dC + 5
	goto gH
cW:
	c1 = math.Float64frombits(uint64(0x7ff0000000000000))
	goto C
cX:
	if 1129 < uint32(fH) {
		c1 = o1
		goto C
	}
	fI = 1074
	goto cY
cZ:
	if fJ != 0 {
		goto g0
	}
	k0 = 0
g1:
	oh = base.I64_extend_i32_u(k0)
	oi = 32
	oj = int64(uint64(int64(uint64(g7*oh)>>(uint(oi)%64))+oh*g8) >> (uint(oi) % 64))
	ok = ha - base.I64_extend_i32_u(base.B2i32(uint64(g9&4294967295) < uint64(oj)))
	ol = base.I64_extend_i32_u(base.B2i32(1 < uint32(base.I32_wrap_i64(g9)-base.I32_wrap_i64(oj))))
	goto c0
g0:
	k0 = fJ ^ -1
	goto g1
c1:
	hb = om&on | int64(uint64(eq)>>(uint(on)%64))
	goto c2
c3:
	os = or
	goto c4
c5:
	k2 = 17
	goto c6
c7:
	br = n
	bY = aB
	goto t
c9:
	br = n
	bY = aB
	goto t
aM:
	tw = int32(*(*uint8)(unsafe.Add(a, uint32(d)+93)))
	if tw != 45 {
		dG = dF
		dH = O
		goto P
	}
	fQ = 45
	if aU < dF {
		goto g2
	}
	la = 0
g3:
	if x != 2 {
		goto g4
	}
	lb = la
g5:
	if O&255 != 0 {
		goto g6
	}
	lc = lb
g7:
	if af&255 != 0 {
		goto g8
	}
	ld = 45
g9:
	dG = dF
	dH = ld
	goto P
dc:
	tv = *(*int32)(unsafe.Add(a, uint32(d)+64))
	dF = tv
	goto aM
dd:
	if as != 0 {
		goto ha
	}
	k9 = 8802267
hb:
	if as != 0 {
		goto hc
	}
	ot = 3
hd:
	k = c
	B = g
	s = ot
	ak = p
	C = ay
	v = k9
	t = 0
	D = d
	E = e
	F = h
	ai = j
	G = i
	H = l
	goto d
ha:
	k9 = 8596925
	goto hb
hc:
	ot = 4
	goto hd
de:
	tq = 57
	*(*uint8)(unsafe.Add(a, uint32(fO))) = uint8(tq)
	*(*int64)(unsafe.Add(a, uint32(d)+60)) = 4294967296001
	dF = 1000
	goto aM
df:
	if O&255 == 0 {
		fP = l
		goto dh
	}
	*(*uint8)(unsafe.Add(a, uint32(d)+96)) = uint8(O)
	goto dg
g2:
	la = fQ
	goto g3
g4:
	lb = fQ
	goto g5
g6:
	lc = fQ
	goto g7
g8:
	ld = lc
	goto g9
Q:
	aQ = hc
	an = 0
	dI = fT
	fU = 1
	goto al
cp:
	fS = af ^ 1
	ou = be - 1
	if dG < -3 {
		goto he
	}
	er = base.I64_extend_i32_s(fR)
	tx = base.B2i32(er < be)
	if er < be {
		goto hf
	}
	ov = 0
hg:
	ow = ou - ov
	if er < be {
		aQ = ow
		an = fR
		dI = fS
		fU = le
		goto al
	}
	hc = ow
	fT = fS
	goto Q
he:
	hc = ou
	fT = fS
	goto Q
hf:
	ov = er
	goto hg
cq:
	lg = an
	goto cr
cs:
	cY = ox
	goto ct
am:
	m.StepsLeft = b - 1
	tI = Fn15341(m, c, cY)
	a = m.M
	b = m.StepsLeft
	tJ = m.ExcPending
	if tJ != 0 {
		goto a
	}
	if cY <= base.I64_extend_i32_s(tI) {
		goto co
	}
	a3 = c
	a4 = g
	a5 = ay
	a6 = o
	a7 = d
	a8 = e
	a9 = h
	ba = j
	bb = i
	bc = l
	goto i
cu:
	m.StepsLeft = b - 1
	tC = Fn15332(m)
	a = m.M
	b = m.StepsLeft
	tD = m.ExcPending
	if tD != 0 {
		goto a
	}
	if tC != 0 {
		goto cw
	}
	goto cv
b5:
	*(*uint8)(unsafe.Add(a, uint32(aC))) = uint8(dH)
	bZ = aC + 1
	goto b6
b7:
	tN = 48
	*(*uint8)(unsafe.Add(a, uint32(bZ))) = uint8(tN)
	b1 = bZ + 1
	cJ = 0
	cK = an
	goto O
b8:
	cH = bZ
	cI = 0
	b0 = an
hh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	tO = base.I32_div_u_s(b0, int32(3))
	tP = *(*int32)(unsafe.Add(a, uint32(d)+60))
	if cI < tP {
		goto hi
	}
	lm = 48
	fW = cI
hj:
	*(*uint8)(unsafe.Add(a, uint32(cH))) = uint8(lm)
	if base.B2i32(tO*3 != b0)|base.B2i32(uint32(b0) < 2) == 0 {
		goto hk
	}
	fX = cH + 1
hl:
	if 0 < b0 {
		cH = fX
		cI = fW
		b0 = b0 - 1
		goto hh
	}
	b1 = fX
	cJ = fW
	cK = -1
	goto O
hi:
	tQ = *(*int32)(unsafe.Add(a, uint32(d)+68))
	tR = int32(*(*uint8)(unsafe.Add(a, uint32(tQ+cI))))
	lm = tR
	fW = cI + 1
	goto hj
hk:
	tS = 44
	*(*uint8)(unsafe.Add(a, uint32(cH)+1)) = uint8(tS)
	fX = cH + 2
	goto hl
b9:
	bs = an + 1
	goto ca
cb:
	tT = *(*int32)(unsafe.Add(a, uint32(d)+68))
	base.MemoryCopy(m, bZ, tT, bs)
	goto cc
cd:
	base.MemoryFill(m, fY, int32(48), f0)
	goto ce
cf:
	tU = 46
	*(*uint8)(unsafe.Add(a, uint32(b1))) = uint8(tU)
	dK = b1 + 1
	goto cg
ch:
	oy = base.I64_extend_i32_u(cK ^ -1)
	if uint64(aQ) < uint64(oy) {
		goto hm
	}
	hd = oy
hn:
	f1 = base.I32_wrap_i64(hd)
	if f1 != 0 {
		goto ho
	}
hp:
	cf = aQ - hd
	cL = f1 + dK
	goto ci
hm:
	hd = aQ
	goto hn
ho:
	base.MemoryFill(m, dK, int32(48), f1)
	goto hp
aj:
	lq = 0
	if base.B2i32(dI&255 == lq)|base.B2i32(lo == lq) != 0 {
		aD = f4
		goto s
	}
	lr = f4
hq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bd = lr - 1
	ls = int32(*(*uint8)(unsafe.Add(a, uint32(bd))))
	if ls != 48 {
		goto hr
	}
	tZ = 0
	*(*uint8)(unsafe.Add(a, uint32(bd))) = uint8(tZ)
	lr = bd
	goto hq
cj:
	oz = base.I64_extend_i32_u(lp)
	if uint64(cf) < uint64(oz) {
		goto hs
	}
	he = oz
ht:
	f2 = base.I32_wrap_i64(he)
	if f2 != 0 {
		goto hu
	}
hv:
	hf = cf - he
	dL = f2 + cL
	goto ck
hs:
	he = cf
	goto ht
hu:
	tW = *(*int32)(unsafe.Add(a, uint32(d)+68))
	base.MemoryCopy(m, cL, tW+cJ, f2)
	goto hv
cl:
	base.MemoryFill(m, dL, int32(48), f3)
	goto cm
hr:
	if ls != 46 {
		aD = bd + 1
		goto s
	}
	if ig == 0 {
		tY = 0
		*(*uint8)(unsafe.Add(a, uint32(bd))) = uint8(tY)
		aD = bd
		goto s
	}
	tX = 48
	*(*uint8)(unsafe.Add(a, uint32(bd+1))) = uint8(tX)
	aD = bd + 2
	goto s
bY:
	dM = *(*int32)(unsafe.Add(a, uint32(d)+64))
	t0 = int32(*(*uint8)(unsafe.Add(a, uint32(bO)+uint32(_consts[84]))))
	t1 = int32(*(*uint8)(unsafe.Add(a, uint32(t0)+uint32(_consts[85]))))
	*(*uint8)(unsafe.Add(a, uint32(aD))) = uint8(t1)
	if dM <= 0 {
		goto hw
	}
	lt = 43
hx:
	*(*uint8)(unsafe.Add(a, uint32(aD)+1)) = uint8(lt)
	f5 = 1
	if f5 < dM {
		goto hy
	}
	cM = f5 - dM
hz:
	if uint32(cM) < 100 {
		goto hA
	}
	lu = 100
	lv = base.I32_div_u_s(cM, lu)
	t2 = lv + 48
	*(*uint8)(unsafe.Add(a, uint32(aD)+2)) = uint8(t2)
	f6 = cM - lv*lu
	dN = aD + 3
hB:
	lw = 10
	lx = base.I32_div_u_s(f6&255, lw)
	ly = 48
	t3 = lx | ly
	*(*uint8)(unsafe.Add(a, uint32(dN))) = uint8(t3)
	t4 = f6 - lx*lw | ly
	*(*uint8)(unsafe.Add(a, uint32(dN)+1)) = uint8(t4)
	cN = dN + 2
	goto bZ
hw:
	lt = 45
	goto hx
hy:
	cM = dM - f5
	goto hz
hA:
	f6 = cM
	dN = aD + 2
	goto hB
b0:
	lz = base.I32_wrap_i64(hh)
	if lz == 0 {
		cZ = p
		goto M
	}
	base.MemoryFill(m, cN, int32(32), lz)
	goto N
b1:
	f7 = base.I32_wrap_i64(hh)
	if dO != 0 {
		goto hC
	}
hD:
	if f7 == 0 {
		cZ = p
		goto M
	}
	base.MemoryFill(m, aC, int32(32), f7)
	goto N
hC:
	base.MemoryCopy(m, aC+f7, aC, dO)
	goto hD
b2:
	base.MemoryCopy(m, f8+f9, f8, lB)
	goto b3
b4:
	t5 = 0
	*(*uint8)(unsafe.Add(a, uint32(cN))) = uint8(t5)
	k = c
	B = g
	s = cZ
	ak = p
	C = ay
	v = dJ
	t = dJ
	D = d
	E = e
	F = h
	ai = j
	G = i
	H = l
	goto d
bR:
	if cO&255 != 0 {
		goto hE
	}
	lD = 0
hF:
	oA = p - base.I64_extend_i32_u(lD)
	oB = oA - base.I64_extend_i32_u(base.B2i32(b2&255 != 0))
	if oB < r {
		goto hG
	}
	oC = oB
hH:
	bf = oC
	oD = oA
	goto bS
hE:
	lD = int32(uint32(pv)>>2) & 3
	goto hF
hG:
	oC = r
	goto hH
aN:
	dR = gb + gc
	lK = dR - 1
	if x == 14 {
		goto hI
	}
	cP = lK
hJ:
	uk = int32(*(*uint8)(unsafe.Add(a, uint32(bO)+uint32(_consts[84]))))
	hj = int64(*(*uint8)(unsafe.Add(a, uint32(bO)+uint32(_consts[86]))))
	lO = 0
	es = cg
hK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cQ = lO - 1
	gd = cQ + cP
	oH = base.I64_div_u_s(es, hj)
	ul = int32(*(*uint8)(unsafe.Add(a, uint32(uk+12115712+base.I32_wrap_i64(es-oH*hj)))))
	*(*uint8)(unsafe.Add(a, uint32(gd))) = uint8(ul)
	if uint64(hj) <= uint64(es) {
		lO = cQ
		es = oH
		goto hK
	}
	oI = base.I64_extend_i32_s(dR - cP + (cQ ^ -1))
	if bf <= oI {
		goto hL
	}
	lP = base.I32_wrap_i64(bf)
	ge = gd + (cP ^ -1 + dR - lP - cQ)
	lQ = cP + lP - gb - gc + cQ + 1
	if lQ == 0 {
		et = bf
		dS = ge
		goto aO
	}
	base.MemoryFill(m, ge, int32(48), lQ)
	et = bf
	dS = ge
aO:
	if da&255 == 0 {
		dV = dS
		goto aP
	}
	oJ = et - 1
	oK = base.I64_div_s(oJ, int64(3))
	dT = dS - base.I32_wrap_i64(oK)
	if et < 4 {
		dV = dT
		goto aP
	}
	vO = base.I64_rem_u_s(oJ, int64(3))
	dU = 0
	eu = oK
	oL = vO + 1
hM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lR = dU + dT
	um = int32(*(*uint8)(unsafe.Add(a, uint32(lR+base.I32_wrap_i64(eu)))))
	*(*uint8)(unsafe.Add(a, uint32(lR))) = uint8(um)
	oM = oL - 1
	if oM == 0 {
		goto hN
	}
	lT = dU
	hk = eu
	oN = oM
hO:
	if 0 < hk {
		dU = lT + 1
		eu = hk
		oL = oN
		goto hM
	}
	dV = dT
aP:
	if b2&255 != 0 {
		goto hP
	}
	gf = dV
hQ:
	lV = 0
	if base.B2i32(cO&255 == lV)|h4&32438143 == lV {
		goto hR
	}
	gi = gf
hS:
	k = c
	B = g
	s = base.I64_extend_i32_s(lK - gi)
	ak = oD
	C = dP
	v = gi
	t = lJ
	D = d
	E = e
	F = h
	ai = j
	G = i
	H = l
	goto d
bT:
	gb = 70
	lJ = 0
	gc = d + 96
	goto aN
ah:
	lG = base.I32_wrap_i64(c0)
	uc = *(*int32)(unsafe.Add(a, _consts[13]))
	if uc != 0 {
		goto hT
	}
	m.StepsLeft = b - 1
	ud = Fn15332(m)
	a = m.M
	b = m.StepsLeft
	ue = m.ExcPending
	if ue != 0 {
		goto a
	}
	lH = base.B2i32(ud != 0)
hU:
	lI = 0
	if lH|base.B2i32(lG <= lI) == lI {
		goto hV
	}
hW:
	ug = 7
	*(*uint8)(unsafe.Add(a, uint32(c)+20)) = uint8(ug)
	uh = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uh == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn15343(m, c)
	a = m.M
	b = m.StepsLeft
	ui = m.ExcPending
	if ui != 0 {
		goto a
	}
	goto b
bU:
	c0 = oE + vL
	goto bV
bW:
	m.StepsLeft = b - 1
	Fn15343(m, c)
	a = m.M
	b = m.StepsLeft
	ua = m.ExcPending
	if ua != 0 {
		goto a
	}
	goto bX
hT:
	lH = 0
	goto hU
hV:
	m.StepsLeft = b - 1
	ga = Fn15333(m, c0&2147483647)
	a = m.M
	b = m.StepsLeft
	uf = m.ExcPending
	if uf != 0 {
		goto a
	}
	if ga != 0 {
		gb = lG
		lJ = ga
		gc = ga
		goto aN
	}
	goto hW
hI:
	lL = dR - 3
	hi = 10
	oF = base.I64_div_u_s(cg, hi)
	oG = cg - oF*hi
	vN = base.I64_rem_u_s(oF, hi)
	if vN != 1 {
		goto hX
	}
	lM = 0
hY:
	if uint64(oG) <= 3 {
		goto hZ
	}
	lN = 0
h0:
	uj = int32(*(*uint16)(unsafe.Add(a, uint32(lN<<1)+uint32(_consts[87]))))
	*(*uint16)(unsafe.Add(a, uint32(lL))) = uint16(uj)
	cP = lL
	goto hJ
hX:
	lM = base.I32_wrap_i64(oG)
	goto hY
hZ:
	lN = lM
	goto h0
hL:
	et = oI
	dS = gd
	goto aO
hN:
	lS = dU + 1
	*(*uint8)(unsafe.Add(a, uint32(dT+lS))) = uint8(da)
	lT = lS
	hk = eu - 1
	oN = 3
	goto hO
hP:
	lU = dV - 1
	*(*uint8)(unsafe.Add(a, uint32(lU))) = uint8(b2)
	gf = lU
	goto hQ
hR:
	lW = int32(*(*uint8)(unsafe.Add(a, uint32(bO)+uint32(_consts[88]))))
	un = int32(*(*uint8)(unsafe.Add(a, uint32(lW)+uint32(_consts[89]))))
	gg = lW + 12115746
	lX = gf
	lY = un
h1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lZ = 1
	gh = lX - lZ
	*(*uint8)(unsafe.Add(a, uint32(gh))) = uint8(lY)
	l3 = int32(*(*uint8)(unsafe.Add(a, uint32(gg))))
	if l3 != 0 {
		gg = gg + lZ
		lX = gh
		lY = l3
		goto h1
	}
	gi = gh
	goto hS
bN:
	l4 = *(*int32)(unsafe.Add(a, uint32(k)+16))
	oO = base.I64_extend_i32_u(l4)
	if ai&255 == 0 {
		goto h2
	}
	oU = s + oO
	if hl <= oU {
		goto h3
	}
	if s == 0 {
		goto ad
	}
	*(*uint32)(unsafe.Add(a, uint32(k)+16)) = uint32(oU)
	l9 = base.I32_wrap_i64(s)
	if l9 == 0 {
		goto ad
	}
	uu = *(*int32)(unsafe.Add(a, uint32(k)+4))
	base.MemoryCopy(m, uu+l4, v, l9)
ad:
	vQ = int64(*(*uint32)(unsafe.Add(a, uint32(k)+8)))
	vR = int64(*(*uint32)(unsafe.Add(a, uint32(k)+16)))
	if uint64(vQ) <= uint64(by+vR) {
		goto h4
	}
	oV = by
h5:
	oW = oV + 1
h6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mb = *(*int32)(unsafe.Add(a, uint32(k)+16))
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = mb + 1
	uw = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ux = 32
	*(*uint8)(unsafe.Add(a, uint32(mb+uw))) = uint8(ux)
	oX = 1
	oY = oW - oX
	if uint64(oX) < uint64(oY) {
		oW = oY
		goto h6
	}
	goto h
h2:
	if uint64(hl) <= uint64(by+oO) {
		goto h7
	}
	oP = by
h8:
	oQ = oP + 1
h9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l6 = *(*int32)(unsafe.Add(a, uint32(k)+16))
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = l6 + 1
	up = *(*int32)(unsafe.Add(a, uint32(k)+4))
	uq = 32
	*(*uint8)(unsafe.Add(a, uint32(l6+up))) = uint8(uq)
	oR = 1
	oS = oQ - oR
	if uint64(oR) < uint64(oS) {
		oQ = oS
		goto h9
	}
ia:
	l7 = *(*int32)(unsafe.Add(a, uint32(k)+16))
	oT = s + base.I64_extend_i32_u(l7)
	vP = int64(*(*uint32)(unsafe.Add(a, uint32(k)+8)))
	if vP <= oT {
		goto ib
	}
	if s == 0 {
		goto h
	}
	*(*uint32)(unsafe.Add(a, uint32(k)+16)) = uint32(oT)
	l8 = base.I32_wrap_i64(s)
	if l8 == 0 {
		goto h
	}
	us = *(*int32)(unsafe.Add(a, uint32(k)+4))
	base.MemoryCopy(m, us+l7, v, l8)
	goto h
h7:
	m.StepsLeft = b - 1
	l5 = Fn15341(m, k, by)
	a = m.M
	b = m.StepsLeft
	uo = m.ExcPending
	if uo != 0 {
		goto a
	}
	if l5 <= 0 {
		goto ia
	}
	oP = base.I64_extend_i32_u(l5)
	goto h8
ib:
	m.StepsLeft = b - 1
	Fn15337(m, k, v, base.I32_wrap_i64(s))
	a = m.M
	b = m.StepsLeft
	ur = m.ExcPending
	if ur != 0 {
		goto a
	}
	goto h
h3:
	m.StepsLeft = b - 1
	Fn15337(m, k, v, base.I32_wrap_i64(s))
	a = m.M
	b = m.StepsLeft
	ut = m.ExcPending
	if ut != 0 {
		goto a
	}
	goto ad
h4:
	m.StepsLeft = b - 1
	ma = Fn15341(m, k, by)
	a = m.M
	b = m.StepsLeft
	uv = m.ExcPending
	if uv != 0 {
		goto a
	}
	if ma <= 0 {
		goto h
	}
	oV = base.I64_extend_i32_u(ma)
	goto h5
bO:
	m.StepsLeft = b - 1
	Fn15337(m, k, v, base.I32_wrap_i64(s))
	a = m.M
	b = m.StepsLeft
	uy = m.ExcPending
	if uy != 0 {
		goto a
	}
	goto h
bP:
	aE = *(*int32)(unsafe.Add(a, uint32(k)))
	if aE == 0 {
		goto aQ
	}
	uA = *(*int32)(unsafe.Add(a, uint32(aE)+364))
	if uint32(uA) <= uint32(t) {
		goto aR
	}
	uB = *(*int32)(unsafe.Add(a, uint32(aE)+356))
	if uint32(uB) <= uint32(t) {
		goto ic
	}
	uD = *(*int32)(unsafe.Add(a, uint32(aE)+360))
	if uint32(t) < uint32(uD) {
		goto aR
	}
	uE = *(*int32)(unsafe.Add(a, uint32(aE)+344))
	*(*int32)(unsafe.Add(a, uint32(t))) = uE
	*(*int32)(unsafe.Add(a, uint32(aE)+344)) = t
	c = k
	u = B + 1
	ad = C
	ae = v
	d = D
	e = E
	h = F
	i = G
	l = H
	goto e
aQ:
	uH = *(*int32)(unsafe.Add(a, _consts[34]))
	if uH != 0 {
		goto id
	}
ie:
	uP = *(*int32)(unsafe.Add(a, _consts[35]))
	m.StepsLeft = b - 1
	m.T0[uP].(func(*base.Module, int32))(m, t)
	a = m.M
	b = m.StepsLeft
	uQ = m.ExcPending
	if uQ != 0 {
		goto a
	}
	goto bQ
aR:
	uF = *(*int32)(unsafe.Add(a, uint32(aE)+536))
	if uF == 0 {
		goto aQ
	}
	m.StepsLeft = b - 1
	Fn15327(m, aE, t)
	a = m.M
	b = m.StepsLeft
	uG = m.ExcPending
	if uG != 0 {
		goto a
	}
	c = k
	u = B + 1
	ad = C
	ae = v
	d = D
	e = E
	h = F
	i = G
	l = H
	goto e
ic:
	uC = *(*int32)(unsafe.Add(a, uint32(aE)+352))
	*(*int32)(unsafe.Add(a, uint32(t))) = uC
	*(*int32)(unsafe.Add(a, uint32(aE)+352)) = t
	c = k
	u = B + 1
	ad = C
	ae = v
	d = D
	e = E
	h = F
	i = G
	l = H
	goto e
id:
	uI = *(*int32)(unsafe.Add(a, _consts[54]))
	m.StepsLeft = b - 1
	uJ = m.T0[uI].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	b = m.StepsLeft
	uK = m.ExcPending
	if uK != 0 {
		goto a
	}
	uL = 13453036
	uM = *(*int32)(unsafe.Add(a, _consts[53]))
	*(*int32)(unsafe.Add(a, _consts[53])) = uM - uJ
	uN = 13453072
	uO = *(*int32)(unsafe.Add(a, _consts[56]))
	*(*int32)(unsafe.Add(a, _consts[56])) = uO - 1
	goto ie
a2:
	m.StepsLeft = b - 1
	Fn15337(m, c, 8925598, 1)
	a = m.M
	b = m.StepsLeft
	uS = m.ExcPending
	if uS != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn15337(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g int32
	m.StepsLeft = a - 1
	c = Fn15341(m, l0, base.I64_extend_i32_s(l2))
	b = m.M
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		m.StepsLeft = a
		return
	}
	if 0 < c {
		if c != 0 {
			e = *(*int32)(unsafe.Add(b, uint32(l0)+4))
			f = *(*int32)(unsafe.Add(b, uint32(l0)+16))
			base.MemoryCopy(m, e+f, l1, c)
		} else {
		}
		g = *(*int32)(unsafe.Add(b, uint32(l0)+16))
		*(*int32)(unsafe.Add(b, uint32(l0)+16)) = g + c
	} else {
	}
	m.StepsLeft = a
	return
}
func Fn15339(m *base.Module, l0 int32) float64 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, c, d, l, e, f, n, o, p, g, q, r, s, h, i, t int32
	var u, v, w, x, j, y, z, A, B int32
	var C float64
	_, _ = y, A
	k = m.G0
	c = k - 16
	m.G0 = c
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if d == 0 {
		goto e
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+18)))
	if l != 1 {
		goto a
	}
	e = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+16)))
	if e&512 != 0 {
		goto f
	}
	if e&24578 != 2 {
		goto a
	}
	if e&4096 != 0 {
		goto g
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if t <= i {
		goto a
	}
	u = 0
	*(*uint8)(unsafe.Add(a, uint32(i+d))) = uint8(u)
c:
	v = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+16)))
	w = v | 512
	*(*uint16)(unsafe.Add(a, uint32(l0)+16)) = uint16(w)
	x = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	j = x
h:
	m.StepsLeft = b - 1
	y = Fn15550(m, j, c+8)
	a = m.M
	b = m.StepsLeft
b:
	C = *(*float64)(unsafe.Add(a, uint32(c)+8))
	m.G0 = c + 16
	m.StepsLeft = b
	return C
e:
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	goto b
a:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if z == 0 {
		goto i
	}
	m.StepsLeft = b - 1
	A = Fn15651(m, l0, c+8)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto d
	}
	goto b
f:
	j = d
	goto h
g:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if f == 10042 {
		goto j
	}
	h = f
k:
	if h == 10043 {
		goto c
	}
	goto a
j:
	n = *(*int32)(unsafe.Add(a, _consts[54]))
	m.StepsLeft = b - 1
	o = m.T0[n].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(g+1) <= uint32(o) {
		goto l
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	h = s
	goto k
d:
	m.StepsLeft = b
	return float64(0)
l:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	r = 0
	*(*uint8)(unsafe.Add(a, uint32(q+g))) = uint8(r)
	goto c
i:
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	goto b
}
func Fn15340(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, d, x, y, k, l, z, A, n, B, C, D, E, F, e, G int32
	var o, H, I, J, K, c, L, N, O, p, q, P, Q, r, R, S int32
	var T, U, V, s, f, W, X, Y, Z, aa, ab, g, t, h, ac, ad int32
	var ae, af, u, ag, ah, ai, v, aj, w, ak, al, am, an, ao, ap, aq int32
	var i int32
	_, _, _ = I, ac, am
	j = 0
	d = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+16)))
	if d&18 != 0 {
		goto h
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if 32 <= ae {
		goto i
	}
	m.StepsLeft = b - 1
	ag = Fn15385(m, l0, 32, 0)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag != 0 {
		goto j
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	v = ai
k:
	m.StepsLeft = b - 1
	Fn15649(m, v, l0)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	w = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+18)) = uint8(w)
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+16)))
	al = ak | 514
	*(*uint16)(unsafe.Add(a, uint32(l0)+16)) = uint16(al)
	if l1 == w {
		goto b
	}
	m.StepsLeft = b - 1
	am = Fn15454(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
b:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+18)))
	if ap != l1&247 {
		goto l
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	i = aq
c:
	m.StepsLeft = b
	return i
h:
	if d&1024 == 0 {
		e = d
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	k = x + y
	if k <= 0 {
		goto m
	}
	l = k
n:
	m.StepsLeft = b - 1
	z = Fn15385(m, l0, l, 1)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z != 0 {
		i = j
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	if n != 0 {
		goto o
	}
p:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	E = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = D + E
	F = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+16)))
	e = F & -1537
d:
	G = e | 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+16)) = uint16(G)
	o = l1 & 247
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+18)))
	if o != H {
		goto q
	}
r:
	if l1&8 == 0 {
		goto s
	}
	c = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+16)))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if L&1 == 0 {
		h = c
		goto e
	}
	if c&18 == 0 {
		g = c
		goto f
	}
	if c&1024 == 0 {
		f = c
		goto g
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)))
	O = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	p = N + O
	if p <= 0 {
		goto t
	}
	q = p
u:
	m.StepsLeft = b - 1
	P = Fn15385(m, l0, q, 1)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P != 0 {
		i = j
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	if r != 0 {
		goto v
	}
w:
	T = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	U = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = T + U
	V = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+16)))
	s = V & -1537
	*(*uint16)(unsafe.Add(a, uint32(l0)+16)) = uint16(s)
	f = s
g:
	W = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if W != 0 {
		goto x
	}
y:
	m.StepsLeft = b - 1
	Z = Fn15450(m, l0)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z != 0 {
		goto z
	}
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+16)))
	g = ab
f:
	t = g & 49151
	*(*uint16)(unsafe.Add(a, uint32(l0)+16)) = uint16(t)
	h = t
e:
	if h&514 != 2 {
		goto b
	}
	m.StepsLeft = b - 1
	ac = Fn15450(m, l0)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto b
m:
	if d&16 == 0 {
		e = d
		goto d
	}
	l = 1
	goto n
a:
	m.StepsLeft = b
	return 0
o:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	C = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	base.MemoryFill(m, B+C, int32(0), n)
	goto p
q:
	m.StepsLeft = b - 1
	I = Fn15454(m, l0, o)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto r
s:
	K = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+16)))
	h = K
	goto e
t:
	if c&16 == 0 {
		f = c
		goto g
	}
	q = 1
	goto u
v:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	S = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	base.MemoryFill(m, R+S, int32(0), r)
	goto w
x:
	X = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if X == Y {
		g = f
		goto f
	}
	goto y
z:
	m.StepsLeft = b
	return 0
j:
	ao = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+18)) = uint8(ao)
	goto b
i:
	af = d & 45
	*(*uint16)(unsafe.Add(a, uint32(l0)+16)) = uint16(af)
	u = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = u
	v = u
	goto k
l:
	m.StepsLeft = b
	return 0
}
func Fn15341(m *base.Module, l0 int32, l1 int64) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, C, s, D, t, i, E, F, G, n, H, c, I, J, K, L int32
	var o, u, j, N, e, O, P, Q, R, S, T, U, V, W, k, X int32
	var d, p, v, w, Y, f, Z, aa, ab, ac, ad, ae, x, af, ag, ah int32
	var ai, aj, q, ak, al, g int32
	var y, z, A, B, l, h, am int64
	r = 0
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+20)))
	if C != 0 {
		g = r
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if s == 0 {
		goto j
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+21)))
	if n&4 != 0 {
		goto k
	}
	c = r
l:
	y = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+16)))
	z = l1 + y + 1
	A = y + z
	B = base.I64_extend_i32_u(s)
	if B < A {
		goto m
	}
	l = A
n:
	if B < l {
		goto o
	}
	*(*uint32)(unsafe.Add(a, uint32(l0)+8)) = uint32(l)
	h = l & 4294967295
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	if e != 0 {
		goto p
	}
	m.StepsLeft = b - 1
	V = Fn15335(m, c, h)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	k = V
e:
	if k == 0 {
		goto q
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+21)))
	d = k
	p = X
f:
	if p&4 != 0 {
		goto g
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	w = base.B2i32(v == 0)
	if w|w != 0 {
		goto g
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, d, Y, v)
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	if f == 0 {
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(f)+368))
	if uint32(Z) <= uint32(d) {
		goto c
	}
	aa = *(*int32)(unsafe.Add(a, uint32(f)+356))
	if uint32(aa) <= uint32(d) {
		q = 128
		goto h
	}
	ab = *(*int32)(unsafe.Add(a, uint32(f)+360))
	if uint32(d) < uint32(ab) {
		goto c
	}
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(f)+318)))
	q = ac
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = q
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+21)))
	al = ak | 4
	*(*uint8)(unsafe.Add(a, uint32(l0)+21)) = uint8(al)
	g = base.I32_wrap_i64(l1)
b:
	m.StepsLeft = b
	return g
j:
	D = 18
	*(*uint8)(unsafe.Add(a, uint32(l0)+20)) = uint8(D)
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	if t == 0 {
		goto i
	}
	i = *(*int32)(unsafe.Add(a, uint32(t)+280))
	if i == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = 18
	E = *(*int32)(unsafe.Add(a, uint32(i)+40))
	*(*int32)(unsafe.Add(a, uint32(i)+40)) = E + 1
i:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	G = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b
	return F + (G ^ -1)
k:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = H
	goto l
m:
	l = z
	goto n
o:
	m.StepsLeft = b - 1
	Fn15343(m, l0)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = 18
	*(*uint8)(unsafe.Add(a, uint32(l0)+20)) = uint8(J)
	K = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if K != 0 {
		goto r
	}
s:
	o = 0
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	if u == o {
		g = o
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(u)+280))
	if j == 0 {
		g = o
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = 18
	N = *(*int32)(unsafe.Add(a, uint32(j)+40))
	*(*int32)(unsafe.Add(a, uint32(j)+40)) = N + 1
	m.StepsLeft = b
	return 0
a:
	m.StepsLeft = b
	return 0
r:
	m.StepsLeft = b - 1
	Fn15343(m, l0)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto s
c:
	ah = *(*int32)(unsafe.Add(a, _consts[54]))
	m.StepsLeft = b - 1
	ai = m.T0[ah].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	q = ai
	goto h
q:
	m.StepsLeft = b - 1
	Fn15343(m, l0)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = 7
	*(*uint8)(unsafe.Add(a, uint32(l0)+20)) = uint8(ae)
	x = 0
	af = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if af == x {
		g = x
		goto b
	}
	m.StepsLeft = b - 1
	Fn15343(m, l0)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	m.StepsLeft = b
	return 0
p:
	if c == 0 {
		goto t
	}
	Q = *(*int32)(unsafe.Add(a, uint32(e)+364))
	if uint32(Q) <= uint32(c) {
		goto d
	}
	R = *(*int32)(unsafe.Add(a, uint32(e)+356))
	if uint32(R) <= uint32(c) {
		goto u
	}
	S = *(*int32)(unsafe.Add(a, uint32(e)+360))
	if uint32(c) < uint32(S) {
		goto d
	}
	am = int64(*(*uint16)(unsafe.Add(a, uint32(e)+318)))
	if uint64(h) <= uint64(am) {
		d = c
		p = n
		goto f
	}
d:
	m.StepsLeft = b - 1
	T = Fn15348(m, e, c, h)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	k = T
	goto e
t:
	m.StepsLeft = b - 1
	O = Fn15347(m, e, h)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	k = O
	goto e
u:
	if 129 <= uint64(h) {
		goto d
	}
	d = c
	p = n
	goto f
}
func Fn15342(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var d, b, e int32
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int32)(unsafe.Add(c, uint32(b)+12)) = l2
	m.StepsLeft = a - 1
	Fn15336(m, l0, l1, l2)
	c = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		m.StepsLeft = a
		return
	}
	m.G0 = b + 16
	m.StepsLeft = a
	return
}
func Fn15347(m *base.Module, l0 int32, l1 int64) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i int64
	var j, k, l, d, n, e, o, f, p, g, q, r, s, t, h, c int32
	var u int32
	i = int64(*(*uint16)(unsafe.Add(a, uint32(l0)+316)))
	if uint64(i) < uint64(l1) {
		goto e
	}
	if 128 < uint64(l1) {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	if d != 0 {
		goto f
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+348))
	if e == 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(l0)+348)) = o
	c = e
a:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+328))
	*(*int32)(unsafe.Add(a, uint32(l0)+328)) = u + 1
	m.StepsLeft = b
	return c
d:
	m.StepsLeft = b
	return h
b:
	m.StepsLeft = b - 1
	s = Fn15498(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto g
	}
	h = s
	goto d
e:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+312))
	if j == 0 {
		goto h
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+83)))
	if l == 0 {
		goto b
	}
	h = 0
	goto d
h:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+332))
	*(*int32)(unsafe.Add(a, uint32(l0)+332)) = k + 1
	goto b
c:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	if f != 0 {
		goto i
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+340))
	if g != 0 {
		goto j
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	*(*int32)(unsafe.Add(a, uint32(l0)+336)) = r + 1
	goto b
f:
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(l0)+352)) = n
	c = d
	goto a
i:
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(l0)+344)) = p
	c = f
	goto a
j:
	q = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(l0)+340)) = q
	c = g
	goto a
g:
	m.StepsLeft = b
	return 0
}
func Fn15348(m *base.Module, l0 int32, l1 int32, l2 int64) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, p, q, c, r, s, t, g, u, v, w, x, y, z, A, B int32
	var C, D, E, F, G, H, I, J, K, h, L, N, f, O, P, Q int32
	var i, R, j, S, k, l, e, T, n, d int32
	_, _ = F, H
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+83)))
	if o != 0 {
		goto e
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	if uint32(l1) < uint32(p) {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+368))
	if uint32(q) <= uint32(l1) {
		goto c
	}
	m.StepsLeft = b - 1
	c = Fn15347(m, l0, l2)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if c == 0 {
		d = 0
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	if uint32(l1) < uint32(s) {
		goto f
	}
	g = 128
g:
	if g != 0 {
		goto h
	}
i:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+364))
	if uint32(u) <= uint32(l1) {
		goto d
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	if uint32(v) <= uint32(l1) {
		goto j
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	if uint32(l1) < uint32(x) {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	*(*int32)(unsafe.Add(a, uint32(l1))) = y
	*(*int32)(unsafe.Add(a, uint32(l0)+344)) = l1
	m.StepsLeft = b
	return c
e:
	m.StepsLeft = b
	return 0
b:
	m.StepsLeft = b
	return d
c:
	m.StepsLeft = b - 1
	h = Fn15335(m, l1, l2)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if h != 0 {
		d = h
		goto b
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+83)))
	if N != 0 {
		goto k
	}
	f = 0
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+84)))
	if O != 0 {
		d = f
		goto b
	}
	P = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+83)) = uint8(P)
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	if 0 < Q {
		goto l
	}
m:
	i = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+316)) = uint16(i)
	R = *(*int32)(unsafe.Add(a, uint32(l0)+312))
	*(*int32)(unsafe.Add(a, uint32(l0)+312)) = R + 1
	j = *(*int32)(unsafe.Add(a, uint32(l0)+280))
	if j == i {
		d = f
		goto b
	}
	m.StepsLeft = b - 1
	Fn15384(m, j, 8394575, 0)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+280))
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = 7
	l = *(*int32)(unsafe.Add(a, uint32(k)+164))
	if l == 0 {
		d = f
		goto b
	}
	e = l
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 7
	T = *(*int32)(unsafe.Add(a, uint32(e)+40))
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = T + 1
	n = *(*int32)(unsafe.Add(a, uint32(e)+164))
	if n != 0 {
		e = n
		goto n
	}
	d = f
	goto b
a:
	m.StepsLeft = b
	return 0
f:
	t = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+318)))
	g = t
	goto g
h:
	base.MemoryCopy(m, c, l1, g)
	goto i
d:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+536))
	if z != 0 {
		goto o
	}
	B = *(*int32)(unsafe.Add(a, _consts[34]))
	if B != 0 {
		goto p
	}
q:
	J = *(*int32)(unsafe.Add(a, _consts[35]))
	m.StepsLeft = b - 1
	m.T0[J].(func(*base.Module, int32))(m, l1)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	m.StepsLeft = b
	return c
j:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	*(*int32)(unsafe.Add(a, uint32(l1))) = w
	*(*int32)(unsafe.Add(a, uint32(l0)+352)) = l1
	m.StepsLeft = b
	return c
o:
	m.StepsLeft = b - 1
	Fn15327(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	m.StepsLeft = b
	return c
p:
	C = *(*int32)(unsafe.Add(a, _consts[54]))
	m.StepsLeft = b - 1
	D = m.T0[C].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = 13453036
	G = *(*int32)(unsafe.Add(a, _consts[53]))
	*(*int32)(unsafe.Add(a, _consts[53])) = G - D
	H = 13453072
	I = *(*int32)(unsafe.Add(a, _consts[56]))
	*(*int32)(unsafe.Add(a, _consts[56])) = I - 1
	goto q
k:
	m.StepsLeft = b
	return 0
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+304)) = 1
	goto m
}
func Fn15350(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, d int64
	var e, h, i, j, k, c, l, f, n, o, p, q, r, s int32
	g = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+16)))
	d = g + 1
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	if e != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	j = Fn15333(m, d)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	c = j
d:
	if c != 0 {
		goto e
	}
	q = 7
	*(*uint8)(unsafe.Add(a, uint32(l0)+20)) = uint8(q)
	r = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if r != 0 {
		goto f
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
	m.StepsLeft = b
	return c
c:
	m.StepsLeft = b - 1
	h = Fn15347(m, e, d)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i == 0 {
		c = h
		goto d
	}
a:
	m.StepsLeft = b
	return 0
e:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = l + 1
	if f != 0 {
		goto g
	}
h:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+21)))
	p = o | 4
	*(*uint8)(unsafe.Add(a, uint32(l0)+21)) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
	m.StepsLeft = b
	return c
g:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, c, n, f)
	goto h
f:
	m.StepsLeft = b - 1
	Fn15343(m, l0)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn15384(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var q, d, b, r, s, h, t, i, u, j, v, w, x, y, z, e int32
	var A, B, C, D, E, k, F, l, G, n, o, g, H, p, I, J int32
	var K, L, N, O, P, Q, R, S, T, U, V, W, X, Y, Z, aa int32
	var ab, ac, ad, ae, f, af, ag, ah, ai, aj, ak, al, am, an, ao, ap int32
	var aq, ar, as, at, au, av int32
	_, _, _, _ = W, Y, aq, as
	q = m.G0
	d = q - 112
	m.G0 = d
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = -2
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l2
	r = 256
	*(*uint16)(unsafe.Add(a, uint32(d)+28)) = uint16(r)
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 70
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = b
	s = *(*int32)(unsafe.Add(a, uint32(b)+128))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = d + 32
	h = d + 8
	m.StepsLeft = c - 1
	Fn15336(m, h, l1, l2)
	a = m.M
	c = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if i == 0 {
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(d)+24))
	j = 0
	*(*uint8)(unsafe.Add(a, uint32(i+u))) = uint8(j)
	v = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if v == j {
		goto e
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(d)+29)))
	if w&4 != 0 {
		goto e
	}
	m.StepsLeft = c - 1
	x = Fn15350(m, h)
	a = m.M
	c = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	e = x
i:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(d)+28)))
	if A != 7 {
		goto b
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(b)+83)))
	if B != 0 {
		goto b
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(b)+84)))
	if C != 0 {
		goto b
	}
	D = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+83)) = uint8(D)
	E = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if 0 < E {
		goto j
	}
k:
	k = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+316)) = uint16(k)
	F = *(*int32)(unsafe.Add(a, uint32(b)+312))
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = F + 1
	l = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if l == k {
		goto b
	}
	m.StepsLeft = c - 1
	Fn15384(m, l, 8394575, 0)
	a = m.M
	c = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+280))
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = 7
	o = *(*int32)(unsafe.Add(a, uint32(n)+164))
	if o == 0 {
		goto b
	}
	g = o
l:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 7
	H = *(*int32)(unsafe.Add(a, uint32(g)+40))
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = H + 1
	p = *(*int32)(unsafe.Add(a, uint32(g)+164))
	if p != 0 {
		g = p
		goto l
	}
b:
	I = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if I <= -2 {
		goto m
	}
n:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if J != 0 {
		goto o
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = ae + 1
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if f == 0 {
		goto c
	}
	af = *(*int32)(unsafe.Add(a, uint32(b)+364))
	if uint32(af) <= uint32(f) {
		goto f
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b)+356))
	if uint32(ag) <= uint32(f) {
		goto p
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b)+360))
	if uint32(f) < uint32(ai) {
		goto f
	}
	aj = *(*int32)(unsafe.Add(a, uint32(b)+344))
	*(*int32)(unsafe.Add(a, uint32(f))) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = f
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+296)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
g:
	m.G0 = d + 112
	m.StepsLeft = c
	return
a:
	m.StepsLeft = c
	return
e:
	z = *(*int32)(unsafe.Add(a, uint32(d)+12))
	e = z
	goto i
j:
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = 1
	goto k
m:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = -1
	goto n
o:
	if e == 0 {
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+364))
	if uint32(K) <= uint32(e) {
		goto h
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+356))
	if uint32(L) <= uint32(e) {
		goto q
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+360))
	if uint32(e) < uint32(O) {
		goto h
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+344))
	*(*int32)(unsafe.Add(a, uint32(e))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = e
d:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(b)+83)))
	if ac == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 7
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = ad + 1
	goto g
h:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+536))
	if Q != 0 {
		goto r
	}
	S = *(*int32)(unsafe.Add(a, _consts[34]))
	if S != 0 {
		goto s
	}
t:
	aa = *(*int32)(unsafe.Add(a, _consts[35]))
	m.StepsLeft = c - 1
	m.T0[aa].(func(*base.Module, int32))(m, e)
	a = m.M
	c = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto d
q:
	N = *(*int32)(unsafe.Add(a, uint32(b)+352))
	*(*int32)(unsafe.Add(a, uint32(e))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = e
	goto d
r:
	m.StepsLeft = c - 1
	Fn15327(m, b, e)
	a = m.M
	c = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto d
s:
	T = *(*int32)(unsafe.Add(a, _consts[54]))
	m.StepsLeft = c - 1
	U = m.T0[T].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	c = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = 13453036
	X = *(*int32)(unsafe.Add(a, _consts[53]))
	*(*int32)(unsafe.Add(a, _consts[53])) = X - U
	Y = 13453072
	Z = *(*int32)(unsafe.Add(a, _consts[56]))
	*(*int32)(unsafe.Add(a, _consts[56])) = Z - 1
	goto t
f:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+536))
	if ak != 0 {
		goto u
	}
	am = *(*int32)(unsafe.Add(a, _consts[34]))
	if am != 0 {
		goto v
	}
w:
	au = *(*int32)(unsafe.Add(a, _consts[35]))
	m.StepsLeft = c - 1
	m.T0[au].(func(*base.Module, int32))(m, f)
	a = m.M
	c = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto c
p:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+352))
	*(*int32)(unsafe.Add(a, uint32(f))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = f
	goto c
u:
	m.StepsLeft = c - 1
	Fn15327(m, b, f)
	a = m.M
	c = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto c
v:
	an = *(*int32)(unsafe.Add(a, _consts[54]))
	m.StepsLeft = c - 1
	ao = m.T0[an].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	c = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = 13453036
	ar = *(*int32)(unsafe.Add(a, _consts[53]))
	*(*int32)(unsafe.Add(a, _consts[53])) = ar - ao
	as = 13453072
	at = *(*int32)(unsafe.Add(a, _consts[56]))
	*(*int32)(unsafe.Add(a, _consts[56])) = at - 1
	goto w
}
func Fn15385(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, r, c, s, d, G, H, I, t, J, u, K, L, N, O, v int32
	var P, Q, w, R, S, x, T, U, V, W, X, Y, Z, aa, ab, ac int32
	var l, n, ad, o, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, f int32
	var ap, e, g, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC int32
	var aD, aE, aF, aG, y, aH, aI, aJ, aK, p, h, z, aL, aM, aN, A int32
	var i, aO, aP, aQ, aR, aS, aT, aU, q, B, C, aV, D, aW, aX, aY int32
	var aZ, E, a0, a1 int32
	var j, a2, F int64
	_, _, _, _, _, _ = X, Z, ai, ak, aB, aD
	k = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if base.B2i32(l2 == k)|base.B2i32(r <= k) == k {
		goto j
	}
	if r <= 0 {
		goto c
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	e = ap
k:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if g == 0 {
		goto g
	}
	aq = *(*int32)(unsafe.Add(a, uint32(g)+364))
	if uint32(aq) <= uint32(e) {
		goto h
	}
	ar = *(*int32)(unsafe.Add(a, uint32(g)+356))
	if uint32(ar) <= uint32(e) {
		goto l
	}
	at = *(*int32)(unsafe.Add(a, uint32(g)+360))
	if uint32(e) < uint32(at) {
		goto h
	}
	au = *(*int32)(unsafe.Add(a, uint32(g)+344))
	*(*int32)(unsafe.Add(a, uint32(e))) = au
	*(*int32)(unsafe.Add(a, uint32(g)+344)) = e
c:
	F = base.I64_extend_i32_s(l1)
	y = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if y != 0 {
		goto m
	}
	m.StepsLeft = b - 1
	aJ = Fn15333(m, F)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	p = aJ
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = p
	h = p
	z = base.B2i32(l2 == 0)
o:
	if h == 0 {
		goto p
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if i == 0 {
		goto e
	}
	aO = *(*int32)(unsafe.Add(a, uint32(i)+368))
	if uint32(aO) <= uint32(h) {
		goto e
	}
	aP = *(*int32)(unsafe.Add(a, uint32(i)+356))
	if uint32(aP) <= uint32(h) {
		q = 128
		goto i
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(i)+360))
	if uint32(h) < uint32(aQ) {
		goto e
	}
	aR = int32(*(*uint16)(unsafe.Add(a, uint32(i)+318)))
	q = aR
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = q
	if z != 0 {
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if B == 0 {
		goto f
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if C == 0 {
		goto f
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	base.MemoryCopy(m, aV, B, C)
f:
	D = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+16)))
	if D&4096 != 0 {
		goto q
	}
	E = D
r:
	a0 = E & 36863
	*(*uint16)(unsafe.Add(a, uint32(l0)+16)) = uint16(a0)
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = a1
	m.StepsLeft = b
	return 0
j:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if c != s {
		e = s
		goto k
	}
	j = base.I64_extend_i32_s(l1)
	d = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if d != 0 {
		goto s
	}
	m.StepsLeft = b - 1
	n = Fn15335(m, c, j)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = n
	if n != 0 {
		f = n
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if o == 0 {
		goto t
	}
	ae = *(*int32)(unsafe.Add(a, _consts[34]))
	if ae != 0 {
		goto u
	}
v:
	am = *(*int32)(unsafe.Add(a, _consts[35]))
	m.StepsLeft = b - 1
	m.T0[am].(func(*base.Module, int32))(m, o)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	f = ao
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = f
	h = f
	z = 1
	goto o
s:
	if c != 0 {
		goto w
	}
	m.StepsLeft = b - 1
	t = Fn15347(m, d, j)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = t
	f = t
	goto b
d:
	m.StepsLeft = b - 1
	u = Fn15348(m, d, c, j)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if u == 0 {
		goto x
	}
	l = u
y:
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = l
	f = l
	goto b
w:
	G = *(*int32)(unsafe.Add(a, uint32(d)+364))
	if uint32(G) <= uint32(c) {
		goto d
	}
	H = *(*int32)(unsafe.Add(a, uint32(d)+356))
	if uint32(H) <= uint32(c) {
		goto z
	}
	I = *(*int32)(unsafe.Add(a, uint32(d)+360))
	if uint32(c) < uint32(I) {
		goto d
	}
	a2 = int64(*(*uint16)(unsafe.Add(a, uint32(d)+318)))
	if uint64(a2) < uint64(j) {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = c
	f = c
	goto b
z:
	if 129 <= uint32(l1) {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = c
	f = c
	goto b
a:
	m.StepsLeft = b
	return 0
x:
	L = *(*int32)(unsafe.Add(a, uint32(d)+364))
	if uint32(L) <= uint32(c) {
		goto A
	}
	N = *(*int32)(unsafe.Add(a, uint32(d)+356))
	if uint32(N) <= uint32(c) {
		goto B
	}
	P = *(*int32)(unsafe.Add(a, uint32(d)+360))
	if !(uint32(c) < uint32(P)) {
		Q = *(*int32)(unsafe.Add(a, uint32(d)+344))
		*(*int32)(unsafe.Add(a, uint32(c))) = Q
		*(*int32)(unsafe.Add(a, uint32(d)+344)) = c
		w = 0
		*(*int32)(unsafe.Add(a, uint32(l0)+32)) = w
		f = w
		goto b
	}
A:
	R = *(*int32)(unsafe.Add(a, uint32(d)+536))
	if R != 0 {
		goto C
	}
	T = *(*int32)(unsafe.Add(a, _consts[34]))
	if T != 0 {
		goto D
	}
E:
	ab = *(*int32)(unsafe.Add(a, _consts[35]))
	m.StepsLeft = b - 1
	m.T0[ab].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	l = 0
	goto y
B:
	O = *(*int32)(unsafe.Add(a, uint32(d)+352))
	*(*int32)(unsafe.Add(a, uint32(c))) = O
	*(*int32)(unsafe.Add(a, uint32(d)+352)) = c
	v = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = v
	f = v
	goto b
C:
	m.StepsLeft = b - 1
	Fn15327(m, d, c)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	x = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = x
	f = x
	goto b
D:
	U = *(*int32)(unsafe.Add(a, _consts[54]))
	m.StepsLeft = b - 1
	V = m.T0[U].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = 13453036
	Y = *(*int32)(unsafe.Add(a, _consts[53]))
	*(*int32)(unsafe.Add(a, _consts[53])) = Y - V
	Z = 13453072
	aa = *(*int32)(unsafe.Add(a, _consts[56]))
	*(*int32)(unsafe.Add(a, _consts[56])) = aa - 1
	goto E
t:
	f = 0
	goto b
u:
	af = *(*int32)(unsafe.Add(a, _consts[54]))
	m.StepsLeft = b - 1
	ag = m.T0[af].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = 13453036
	aj = *(*int32)(unsafe.Add(a, _consts[53]))
	*(*int32)(unsafe.Add(a, _consts[53])) = aj - ag
	ak = 13453072
	al = *(*int32)(unsafe.Add(a, _consts[56]))
	*(*int32)(unsafe.Add(a, _consts[56])) = al - 1
	goto v
g:
	if e == 0 {
		goto c
	}
	ax = *(*int32)(unsafe.Add(a, _consts[34]))
	if ax != 0 {
		goto F
	}
G:
	aF = *(*int32)(unsafe.Add(a, _consts[35]))
	m.StepsLeft = b - 1
	m.T0[aF].(func(*base.Module, int32))(m, e)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto c
h:
	av = *(*int32)(unsafe.Add(a, uint32(g)+536))
	if av == 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn15327(m, g, e)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto c
l:
	as = *(*int32)(unsafe.Add(a, uint32(g)+352))
	*(*int32)(unsafe.Add(a, uint32(e))) = as
	*(*int32)(unsafe.Add(a, uint32(g)+352)) = e
	goto c
F:
	ay = *(*int32)(unsafe.Add(a, _consts[54]))
	m.StepsLeft = b - 1
	az = m.T0[ay].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	aB = 13453036
	aC = *(*int32)(unsafe.Add(a, _consts[53]))
	*(*int32)(unsafe.Add(a, _consts[53])) = aC - az
	aD = 13453072
	aE = *(*int32)(unsafe.Add(a, _consts[56]))
	*(*int32)(unsafe.Add(a, _consts[56])) = aE - 1
	goto G
m:
	m.StepsLeft = b - 1
	aH = Fn15347(m, y, F)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	p = aH
	goto n
p:
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+17)))
	if aL&144 != 0 {
		goto H
	}
	aN = 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+16)) = uint16(aN)
I:
	A = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = A
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = A
	m.StepsLeft = b
	return 7
H:
	m.StepsLeft = b - 1
	Fn15389(m, l0)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	goto I
e:
	aS = *(*int32)(unsafe.Add(a, _consts[54]))
	m.StepsLeft = b - 1
	aT = m.T0[aS].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	q = aT
	goto i
q:
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	m.StepsLeft = b - 1
	m.T0[aX].(func(*base.Module, int32))(m, aW)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	aZ = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+16)))
	E = aZ
	goto r
}
func Fn15450(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, f, g, h, i, c, j, k, l, n, o, p, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	f = Fn15385(m, l0, e+3, 1)
	a = m.M
	b = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		m.StepsLeft = b
		return 0
	}
	if f != 0 {
		d = 7
	} else {
		h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
		c = 0
		*(*uint8)(unsafe.Add(a, uint32(h+i))) = uint8(c)
		j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
		*(*uint8)(unsafe.Add(a, uint32(j+k+1))) = uint8(c)
		l = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
		*(*uint8)(unsafe.Add(a, uint32(l+n+2))) = uint8(c)
		o = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+16)))
		p = o | 512
		*(*uint16)(unsafe.Add(a, uint32(l0)+16)) = uint16(p)
		d = c
	}
	m.StepsLeft = b
	return d
}
func Fn15454(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, a9, o, ba, bb, am, an, bc, bd, ao, be, bf, bg, bh, bi, ap int32
	var K, bj, bk, bl, bm, bn, bo, L, bp, aq, ar, s, as, bq, br, at int32
	var N, O, k, p, au, bs, bt, bu, bv, c, f, bw, d, l, t, z int32
	var A, av, bx, aw, P, Q, by, ax, ay, bz, az, bA, bB, aA, bC, bD int32
	var aB, aC, bE, bF, bG, R, S, T, B, i, C, U, aD, D, aE, V int32
	var aF, aG, aH, aI, g, u, W, E, aJ, bH, aK, bI, aL, aM, bJ, bK int32
	var X, Y, aN, F, j, G, Z, aO, H, aP, aa, aQ, aR, aS, aT, h int32
	var v, ab, ac, aU, bL, aV, bM, aW, bN, ad, ae, q, bO, e, n, w int32
	var I, J, aX, bP, aY, af, ag, bQ, aZ, a0, bR, a1, bS, bT, a2, bU int32
	var bV, a3, a4, bW, bX, bY, ah, ai, aj, x, a5, a6, a7, bZ, b0, b1 int32
	var y, b2, b3, b4, b5, b6, b7, b8, ak int32
	var a8, al int64
	r = l1
	if r == 1 {
		goto e
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+18)))
	if a9 == 1 {
		goto e
	}
	o = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+16)))
	if o&18 == 0 {
		L = o
		goto f
	}
	if o&1024 == 0 {
		K = o
		goto g
	}
	ba = *(*int32)(unsafe.Add(a, uint32(l0)))
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	am = ba + bb
	if am <= 0 {
		goto o
	}
	an = am
p:
	m.StepsLeft = b - 1
	bc = Fn15385(m, l0, an, 1)
	a = m.M
	b = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	if bc != 0 {
		goto q
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ao != 0 {
		goto r
	}
s:
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bh = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bg + bh
	bi = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+16)))
	ap = bi & -1537
	*(*uint16)(unsafe.Add(a, uint32(l0)+16)) = uint16(ap)
	K = ap
g:
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if bj != 0 {
		goto t
	}
u:
	m.StepsLeft = b - 1
	bm = Fn15450(m, l0)
	a = m.M
	b = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	if bm != 0 {
		goto v
	}
	bo = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+16)))
	L = bo
f:
	bp = L & 49151
	*(*uint16)(unsafe.Add(a, uint32(l0)+16)) = uint16(bp)
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if 2 <= aq {
		goto w
	}
x:
	*(*uint8)(unsafe.Add(a, uint32(l0)+18)) = uint8(r)
	m.StepsLeft = b
	return 0
e:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if r == 1 {
		goto y
	}
	k = N
	al = base.I64_extend_i32_s(N)<<1 + 2
z:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	au = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if au != 0 {
		goto A
	}
	m.StepsLeft = b - 1
	bu = Fn15333(m, al)
	a = m.M
	b = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	c = bu
B:
	if c == 0 {
		goto C
	}
	f = p + k
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+18)))
	switch bw - 1 {
	case 0:
		goto D
	case 1:
		goto E
	default:
	}
	if k <= 0 {
		x = c
		goto b
	}
	e = c
	n = p
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	J = w | I<<8
	aX = n + 2
	if base.B2i32(I&248 != 216)|base.B2i32(uint32(f) <= uint32(aX)) == 0 {
		goto G
	}
	if uint32(J) <= 127 {
		goto H
	}
	if uint32(I) <= 7 {
		goto I
	}
	a3 = 63
	a4 = 128
	bW = w&a3 | a4
	*(*uint8)(unsafe.Add(a, uint32(e)+2)) = uint8(bW)
	bX = int32(uint32(I)>>4) | 224
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(bX)
	bY = int32(uint32(J)>>6)&a3 | a4
	*(*uint8)(unsafe.Add(a, uint32(e)+1)) = uint8(bY)
	ah = e + 3
h:
	ai = ah
	aj = aX
J:
	if uint32(aj) < uint32(f) {
		e = ai
		n = aj
		goto F
	}
	x = ai
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = x - c
	a5 = x
K:
	a6 = 0
	*(*uint8)(unsafe.Add(a, uint32(a5))) = uint8(a6)
	a7 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+16)))
	bZ = a7&2109 | 514
	if a7&36864 == a6 {
		goto L
	}
M:
	m.StepsLeft = b - 1
	Fn15442(m, l0)
	a = m.M
	b = m.StepsLeft
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
N:
	*(*uint8)(unsafe.Add(a, uint32(l0)+18)) = uint8(r)
	*(*uint16)(unsafe.Add(a, uint32(l0)+16)) = uint16(bZ)
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	y = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if y == 0 {
		goto c
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(y)+368))
	if uint32(b2) <= uint32(c) {
		goto c
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(y)+356))
	if uint32(b3) <= uint32(c) {
		ak = 128
		goto i
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(y)+360))
	if uint32(c) < uint32(b4) {
		goto c
	}
	b5 = int32(*(*uint16)(unsafe.Add(a, uint32(y)+318)))
	ak = b5
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = ak
	m.StepsLeft = b
	return 0
o:
	if o&16 == 0 {
		K = o
		goto g
	}
	an = 1
	goto p
a:
	m.StepsLeft = b
	return 0
q:
	m.StepsLeft = b
	return 7
r:
	be = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	base.MemoryFill(m, be+bf, int32(0), ao)
	goto s
t:
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if bk == bl {
		L = K
		goto f
	}
	goto u
v:
	m.StepsLeft = b
	return 7
w:
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	s = ar
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	as = s + 1
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	br = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	*(*uint8)(unsafe.Add(a, uint32(as))) = uint8(br)
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(bq)
	at = s + 2
	if uint32(at) < uint32(ar+aq&-2) {
		s = at
		goto O
	}
	goto x
y:
	O = N & -2
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = O
	a8 = 1
	k = O
	al = base.I64_extend_i32_s(O)<<(uint(a8)%64) | a8
	goto z
A:
	m.StepsLeft = b - 1
	bs = Fn15347(m, au, al)
	a = m.M
	b = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	c = bs
	goto B
C:
	m.StepsLeft = b
	return 7
D:
	if r != 2 {
		goto P
	}
	if k <= 0 {
		q = c
		goto d
	}
	aN = p + k
	F = p
	j = c
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G = F + 1
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if uint32(Z) < 192 {
		goto R
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+uint32(_consts[90]))))
	if uint32(f) <= uint32(G) {
		h = aO
		v = G
		goto j
	}
	H = G
	aP = aN - 1 - F
	aa = aO
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if aQ&192 != 128 {
		h = aa
		v = H
		goto j
	}
	aR = aQ&63 | aa<<6
	aS = 1
	aT = aP - aS
	if aT != 0 {
		H = H + aS
		aP = aT
		aa = aR
		goto S
	}
	h = aR
	v = aN
j:
	if base.B2i32(h&-2048 == 55296)|base.B2i32(uint32(h) < 128) != 0 {
		ab = v
		ac = 65533
		goto k
	}
	if 65535 < uint32(h) {
		goto T
	}
	ab = v
	ac = h
k:
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(ac)
	ad = ab
	ae = j + 2
U:
	if uint32(ad) < uint32(f) {
		F = ad
		j = ae
		goto Q
	}
	q = ae
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = q - c
	bO = 0
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(bO)
	a5 = q + 1
	goto K
E:
	if k <= 0 {
		x = c
		goto b
	}
	d = c
	l = p
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	A = t | z<<8
	av = l + 2
	if base.B2i32(z&248 != 216)|base.B2i32(uint32(f) <= uint32(av)) == 0 {
		goto W
	}
	if uint32(A) <= 127 {
		goto X
	}
	if uint32(z) <= 7 {
		goto Y
	}
	aB = 63
	aC = 128
	bE = t&aB | aC
	*(*uint8)(unsafe.Add(a, uint32(d)+2)) = uint8(bE)
	bF = int32(uint32(z)>>4) | 224
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(bF)
	bG = int32(uint32(A)>>6)&aB | aC
	*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(bG)
	R = d + 3
l:
	S = R
	T = av
Z:
	if uint32(T) < uint32(f) {
		d = S
		l = T
		goto V
	}
	x = S
	goto b
W:
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(l)+3)))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(l)+2)))
	P = 63
	Q = 128
	by = aw&P | Q
	*(*uint8)(unsafe.Add(a, uint32(d)+3)) = uint8(by)
	ax = 10
	ay = A<<(uint(ax)%32)&983040 + 65536
	bz = int32(uint32(ay)>>18) | 240
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(bz)
	az = t << (uint(ax) % 32)
	bA = int32(uint32(ay|az&61440)>>12)&P | Q
	*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(bA)
	bB = int32(uint32(aw|bx<<8&768|az)>>6)&P | Q
	*(*uint8)(unsafe.Add(a, uint32(d)+2)) = uint8(bB)
	aA = 4
	S = d + aA
	T = l + aA
	goto Z
X:
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(t)
	R = d + 1
	goto l
Y:
	bC = t&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(bC)
	bD = int32(uint32(A)>>6) | 192
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(bD)
	R = d + 2
	goto l
P:
	if k <= 0 {
		q = c
		goto d
	}
	B = p
	i = c
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	C = B + 1
	U = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if uint32(U) < 192 {
		goto ab
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(U)+uint32(_consts[90]))))
	if uint32(f) <= uint32(C) {
		g = aD
		u = C
		goto m
	}
	D = C
	aE = f - 1 - B
	V = aD
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if aF&192 != 128 {
		g = V
		u = D
		goto m
	}
	aG = aF&63 | V<<6
	aH = 1
	aI = aE - aH
	if aI != 0 {
		D = D + aH
		aE = aI
		V = aG
		goto ac
	}
	g = aG
	u = f
m:
	if base.B2i32(g&-2048 == 55296)|base.B2i32(uint32(g) < 128) != 0 {
		W = u
		E = 65533
		goto n
	}
	if 65535 < uint32(g) {
		goto ad
	}
	W = u
	E = g
n:
	aJ = 8
	bH = E<<(uint(aJ)%32) | int32(uint32(E&65280)>>(uint(aJ)%32))
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(bH)
	X = W
	Y = i + 2
ae:
	if uint32(X) < uint32(f) {
		B = X
		i = Y
		goto aa
	}
	q = Y
	goto d
ad:
	*(*uint8)(unsafe.Add(a, uint32(i)+3)) = uint8(g)
	aK = 3
	bI = int32(uint32(g)>>8)&aK | 220
	*(*uint8)(unsafe.Add(a, uint32(i)+2)) = uint8(bI)
	aL = g - 65536
	aM = 10
	bJ = int32(uint32(aL)>>(uint(aM)%32))&192 | int32(uint32(g)>>(uint(aM)%32))&63
	*(*uint8)(unsafe.Add(a, uint32(i)+1)) = uint8(bJ)
	bK = int32(uint32(aL)>>18)&aK | 216
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(bK)
	X = u
	Y = i + 4
	goto ae
ab:
	W = C
	E = U
	goto n
T:
	*(*uint8)(unsafe.Add(a, uint32(j)+2)) = uint8(h)
	aU = 3
	bL = int32(uint32(h)>>8)&aU | 220
	*(*uint8)(unsafe.Add(a, uint32(j)+3)) = uint8(bL)
	aV = h - 65536
	bM = int32(uint32(aV)>>18)&aU | 216
	*(*uint8)(unsafe.Add(a, uint32(j)+1)) = uint8(bM)
	aW = 10
	bN = int32(uint32(aV)>>(uint(aW)%32))&192 | int32(uint32(h)>>(uint(aW)%32))&63
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(bN)
	ad = v
	ae = j + 4
	goto U
R:
	ab = G
	ac = Z
	goto k
G:
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(n)+2)))
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(n)+3)))
	af = 63
	ag = 128
	bQ = aY&af | ag
	*(*uint8)(unsafe.Add(a, uint32(e)+3)) = uint8(bQ)
	aZ = 10
	a0 = J<<(uint(aZ)%32)&983040 + 65536
	bR = int32(uint32(a0)>>18) | 240
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(bR)
	a1 = w << (uint(aZ) % 32)
	bS = int32(uint32(a0|a1&61440)>>12)&af | ag
	*(*uint8)(unsafe.Add(a, uint32(e)+1)) = uint8(bS)
	bT = int32(uint32(aY|bP<<8&768|a1)>>6)&af | ag
	*(*uint8)(unsafe.Add(a, uint32(e)+2)) = uint8(bT)
	a2 = 4
	ai = e + a2
	aj = n + a2
	goto J
H:
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(w)
	ah = e + 1
	goto h
I:
	bU = w&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(e)+1)) = uint8(bU)
	bV = int32(uint32(J)>>6) | 192
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(bV)
	ah = e + 2
	goto h
L:
	b0 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if b0 == 0 {
		goto N
	}
	goto M
c:
	b6 = *(*int32)(unsafe.Add(a, _consts[54]))
	m.StepsLeft = b - 1
	b7 = m.T0[b6].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	ak = b7
	goto i
}
func Fn15498(m *base.Module, l0 int32, l1 int64) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, j, k, l, n, o, e, p, f, q, g, h, c, r, i int32
	m.StepsLeft = b - 1
	d = Fn15333(m, l1)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	if d != 0 {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+83)))
	if k != 0 {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+84)))
	if l != 0 {
		goto a
	}
	n = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+83)) = uint8(n)
	o = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	if 0 < o {
		goto c
	}
d:
	e = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+316)) = uint16(e)
	p = *(*int32)(unsafe.Add(a, uint32(l0)+312))
	*(*int32)(unsafe.Add(a, uint32(l0)+312)) = p + 1
	f = *(*int32)(unsafe.Add(a, uint32(l0)+280))
	if f == e {
		goto a
	}
	m.StepsLeft = b - 1
	Fn15384(m, f, 8394575, 0)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+280))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 7
	h = *(*int32)(unsafe.Add(a, uint32(g)+164))
	if h == 0 {
		goto a
	}
	c = h
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 7
	r = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = r + 1
	i = *(*int32)(unsafe.Add(a, uint32(c)+164))
	if i != 0 {
		c = i
		goto e
	}
a:
	m.StepsLeft = b
	return d
b:
	m.StepsLeft = b
	return 0
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+304)) = 1
	goto d
}
func Fn15522(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var k, A, b, B, C, l, g, D, E, n, h, o, F, p, G, f int32
	var H, I, J, q, K, r, d, L, N, O, s, e, P, i, Q, R int32
	var j, S, T, t, U, u, V, W, v, X, w, Y, Z, x, y, aa int32
	var ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq int64
	var ar, as, at, au, z, av int64
	k = 0
	A = m.G0
	b = A - 48
	m.G0 = b
	B = *(*int32)(unsafe.Add(a, _consts[13]))
	if base.B2i32(B == k)|base.B2i32(uint32(l0) <= 63)&base.B2i32(int64(1)<<(uint(base.I64_extend_i32_u(l0))%64)&16842752 != 0) == k {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l1
	switch l0 - 4 {
	case 0:
		goto e
	case 1:
		goto f
	default:
	case 3:
		goto g
	case 5:
		goto h
	case 9:
		goto i
	case 10:
	case 12:
		goto j
	case 13:
		goto k
	case 14:
		goto l
	case 15:
		goto m
	case 16:
		goto n
	case 18:
		goto o
	case 20:
		goto p
	case 21:
		goto q
	case 22:
		goto r
	case 23:
		goto s
	case 25:
		goto t
	case 26:
		goto u
	}
a:
	m.G0 = b + 48
	m.StepsLeft = c
	return
d:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 8862238
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 193066
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 8649326
	m.StepsLeft = c - 1
	Fn15322(m, 21, 8774127, b+32)
	a = m.M
	c = m.StepsLeft
	C = m.ExcPending
	if C == 0 {
		goto a
	}
b:
	m.StepsLeft = c
	return
u:
	y = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y + 4
	aa = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = 0
	goto a
t:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+44))
	x = (Z + 7) & -8
	av = *(*int64)(unsafe.Add(a, uint32(x)))
	*(*int64)(unsafe.Add(a, _consts[93])) = av
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x + 8
	goto a
r:
	w = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w + 4
	Y = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, _consts[94])) = Y
	goto a
q:
	v = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v + 4
	X = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, _consts[95])) = X
	goto a
o:
	z = 0
	*(*int64)(unsafe.Add(a, _consts[96])) = z
	*(*int64)(unsafe.Add(a, _consts[97])) = z
	W = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = (W+7)&-8 + 16
	goto a
n:
	u = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 4
	V = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*uint8)(unsafe.Add(a, _consts[98])) = uint8(V)
	goto a
k:
	t = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 4
	U = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*uint8)(unsafe.Add(a, _consts[99])) = uint8(U)
	goto a
j:
	j = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j + 4
	S = *(*int32)(unsafe.Add(a, uint32(j)))
	T = *(*int32)(unsafe.Add(a, uint32(j)+4))
	*(*int32)(unsafe.Add(a, _consts[8])) = T
	*(*int32)(unsafe.Add(a, _consts[7])) = S
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j + 8
	goto a
i:
	i = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i + 4
	Q = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, _consts[100])) = Q
	R = *(*int32)(unsafe.Add(a, uint32(i)+4))
	*(*int32)(unsafe.Add(a, _consts[101])) = R
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i + 8
	goto a
m:
	N = *(*int32)(unsafe.Add(a, _consts[32]))
	if N == 0 {
		goto v
	}
c:
	s = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 4
	e = *(*int32)(unsafe.Add(a, uint32(s)))
	P = *(*int32)(unsafe.Add(a, _consts[102]))
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = P
	ap = *(*int64)(unsafe.Add(a, _consts[103]))
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = ap
	aq = *(*int64)(unsafe.Add(a, _consts[104]))
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = aq
	ar = *(*int64)(unsafe.Add(a, _consts[105]))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = ar
	as = *(*int64)(unsafe.Add(a, _consts[106]))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = as
	at = *(*int64)(unsafe.Add(a, _consts[32]))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = at
	au = *(*int64)(unsafe.Add(a, _consts[107]))
	*(*int64)(unsafe.Add(a, uint32(e))) = au
	goto a
l:
	r = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 4
	d = *(*int32)(unsafe.Add(a, uint32(r)))
	L = *(*int32)(unsafe.Add(a, uint32(d)+48))
	*(*int32)(unsafe.Add(a, _consts[102])) = L
	aj = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, _consts[103])) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, _consts[104])) = ak
	al = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, _consts[105])) = al
	am = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, _consts[106])) = am
	an = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, _consts[32])) = an
	ao = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, _consts[107])) = ao
	goto a
p:
	q = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 4
	K = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(K))) = 168
	goto a
g:
	f = *(*int32)(unsafe.Add(a, uint32(b)+44))
	H = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, _consts[46])) = H
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f + 4
	I = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, _consts[45])) = I
	J = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, _consts[47])) = J
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f + 12
	goto a
s:
	p = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p + 4
	G = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*uint8)(unsafe.Add(a, _consts[108])) = uint8(base.B2i32(G != 0))
	goto a
h:
	o = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 4
	F = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, _consts[34])) = F
	goto a
f:
	D = *(*int32)(unsafe.Add(a, _consts[44]))
	if D == 0 {
		goto w
	}
x:
	n = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 4
	h = *(*int32)(unsafe.Add(a, uint32(n)))
	af = *(*int64)(unsafe.Add(a, _consts[91]))
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = af
	ag = *(*int64)(unsafe.Add(a, _consts[51]))
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = ag
	ah = *(*int64)(unsafe.Add(a, _consts[92]))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = ah
	ai = *(*int64)(unsafe.Add(a, _consts[44]))
	*(*int64)(unsafe.Add(a, uint32(h))) = ai
	goto a
e:
	l = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 4
	g = *(*int32)(unsafe.Add(a, uint32(l)))
	ab = *(*int64)(unsafe.Add(a, uint32(g)+24))
	*(*int64)(unsafe.Add(a, _consts[91])) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, _consts[51])) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, _consts[92])) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, _consts[44])) = ae
	goto a
w:
	*(*int32)(unsafe.Add(a, uint32(b))) = 12139524
	m.StepsLeft = c - 1
	Fn15522(m, 4, b)
	a = m.M
	c = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	goto x
v:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 12139556
	m.StepsLeft = c - 1
	Fn15522(m, 18, b+16)
	a = m.M
	c = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	goto c
	goto c
}
func Fn15649(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var z, b, A, B, C, l, n, f, D, o, p, E, i, q, F, g int32
	var r, j, G, s, H, I, J, t, u, K, v, L, w, N int32
	var d, h, e, x, k, y int64
	var O float64
	z = m.G0
	b = z - 48
	m.G0 = b
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if A&36 != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 32
	t = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	*(*uint16)(unsafe.Add(a, uint32(b)+44)) = uint16(t)
	u = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if u != 0 {
		goto c
	}
	v = 17
d:
	O = *(*float64)(unsafe.Add(a, uint32(l1)))
	*(*float64)(unsafe.Add(a, uint32(b)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(b))) = v
	m.StepsLeft = c - 1
	Fn15342(m, b+24, 8630445, b)
	a = m.M
	c = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+40))
	N = 0
	*(*uint8)(unsafe.Add(a, uint32(l0+w))) = uint8(N)
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = w
a:
	m.G0 = b + 48
	m.StepsLeft = c
	return
b:
	d = *(*int64)(unsafe.Add(a, uint32(l1)))
	if d <= 0 {
		goto f
	}
	h = d
g:
	C = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+44)) = uint8(C)
	l = 20
	if 10 <= uint64(h) {
		goto h
	}
	o = l
	y = h
i:
	p = o - 1
	E = base.I32_wrap_i64(y) | 48
	*(*uint8)(unsafe.Add(a, uint32(p+(b+24)))) = uint8(E)
	i = p
j:
	if d < 0 {
		goto k
	}
	g = i
l:
	r = 21 - g
	if r != 0 {
		goto m
	}
n:
	j = 20 - g
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = j
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if G&32 == 0 {
		goto a
	}
	s = l0 + j
	H = int32(*(*uint8)(unsafe.Add(a, _consts[109])))
	*(*uint8)(unsafe.Add(a, uint32(s)+2)) = uint8(H)
	I = int32(*(*uint16)(unsafe.Add(a, _consts[110])))
	*(*uint16)(unsafe.Add(a, uint32(s))) = uint16(I)
	J = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = J + 2
	goto a
f:
	if d != 0 {
		h = 0 - d
		goto g
	}
	B = 48
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(B)
	j = 1
	goto o
h:
	n = l
	e = h
p:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	f = n - 2
	x = 100
	k = base.I64_div_u_s(e, x)
	D = int32(*(*uint16)(unsafe.Add(a, uint32(base.I32_wrap_i64(e-k*x)<<1)+uint32(_consts[83]))))
	*(*uint16)(unsafe.Add(a, uint32(f+(b+24)))) = uint16(D)
	if 999 < uint64(e) {
		n = f
		e = k
		goto p
	}
	if uint64(e) < 100 {
		i = f
		goto j
	}
	o = f
	y = k
	goto i
k:
	q = i - 1
	F = 45
	*(*uint8)(unsafe.Add(a, uint32(q+(b+24)))) = uint8(F)
	g = q
	goto l
m:
	base.MemoryCopy(m, l0, b+24+g, r)
	goto n
c:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(u)+94)))
	v = K
	goto d
e:
	m.StepsLeft = c
	return
}
func Fn15651(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, K, w, L, k, d, N, x, l, e, O, P, Q, R, S, T int32
	var U, V, W, X, Y, Z, aa, ab, ac, ad, ae, n, y, af, ag, ah int32
	var ai, c, z, A, B, aj, o, p, C, ak, al, D, t, q, r, E int32
	var am, F, an, G, u, h, i, H, s, I, j, f, ao, ap, aq, ar int32
	var as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, v int32
	var J int64
	_, _, _, _ = Z, ab, az, aB
	g = 0
	*(*int64)(unsafe.Add(a, uint32(l1))) = 0
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+18)))
	if K == 1 {
		goto i
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	J = base.I64_extend_i32_s(n>>1 + 2)
	y = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if y != 0 {
		goto j
	}
	m.StepsLeft = b - 1
	ah = Fn15333(m, J)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	c = ah
k:
	if c == 0 {
		goto l
	}
	z = n & -2
	A = z - 1
	B = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+18)))
	if aj != 2 {
		goto m
	}
	if n < 2 {
		goto d
	}
	o = 0
	p = g
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	C = o + B
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	*(*uint8)(unsafe.Add(a, uint32(c+p))) = uint8(ak)
	al = int32(*(*uint8)(unsafe.Add(a, uint32(C+1))))
	if al != 0 {
		h = o
		i = p
		goto b
	}
	D = p + 1
	t = o + 2
	if t < A {
		o = t
		p = D
		goto n
	}
	h = t
	i = D
b:
	H = 0
	*(*uint8)(unsafe.Add(a, uint32(c+i))) = uint8(H)
	m.StepsLeft = b - 1
	s = Fn15550(m, c, l1)
	a = m.M
	b = m.StepsLeft
	if H < s {
		goto o
	}
	I = s
p:
	if h < z {
		goto q
	}
	j = s
r:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if f == 0 {
		goto e
	}
	ao = *(*int32)(unsafe.Add(a, uint32(f)+364))
	if uint32(ao) <= uint32(c) {
		goto f
	}
	ap = *(*int32)(unsafe.Add(a, uint32(f)+356))
	if uint32(ap) <= uint32(c) {
		goto s
	}
	ar = *(*int32)(unsafe.Add(a, uint32(f)+360))
	if uint32(c) < uint32(ar) {
		goto f
	}
	as = *(*int32)(unsafe.Add(a, uint32(f)+344))
	*(*int32)(unsafe.Add(a, uint32(c))) = as
	*(*int32)(unsafe.Add(a, uint32(f)+344)) = c
	m.StepsLeft = b
	return j
c:
	m.StepsLeft = b
	return v
i:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if w == 0 {
		v = g
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	d = Fn15347(m, L, base.I64_extend_i32_s(k)+1)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if d == 0 {
		v = g
		goto c
	}
	if k != 0 {
		goto t
	}
u:
	x = 0
	*(*uint8)(unsafe.Add(a, uint32(d+k))) = uint8(x)
	m.StepsLeft = b - 1
	l = Fn15550(m, d, l1)
	a = m.M
	b = m.StepsLeft
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if e == x {
		goto g
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)+364))
	if uint32(O) <= uint32(d) {
		goto h
	}
	P = *(*int32)(unsafe.Add(a, uint32(e)+356))
	if uint32(P) <= uint32(d) {
		goto v
	}
	R = *(*int32)(unsafe.Add(a, uint32(e)+360))
	if uint32(d) < uint32(R) {
		goto h
	}
	S = *(*int32)(unsafe.Add(a, uint32(e)+344))
	*(*int32)(unsafe.Add(a, uint32(d))) = S
	*(*int32)(unsafe.Add(a, uint32(e)+344)) = d
	m.StepsLeft = b
	return l
a:
	m.StepsLeft = b
	return 0
t:
	base.MemoryCopy(m, d, w, k)
	goto u
g:
	V = *(*int32)(unsafe.Add(a, _consts[34]))
	if V != 0 {
		goto w
	}
x:
	ad = *(*int32)(unsafe.Add(a, _consts[35]))
	m.StepsLeft = b - 1
	m.T0[ad].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	m.StepsLeft = b
	return l
h:
	T = *(*int32)(unsafe.Add(a, uint32(e)+536))
	if T == 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn15327(m, e, d)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	m.StepsLeft = b
	return l
v:
	Q = *(*int32)(unsafe.Add(a, uint32(e)+352))
	*(*int32)(unsafe.Add(a, uint32(d))) = Q
	*(*int32)(unsafe.Add(a, uint32(e)+352)) = d
	m.StepsLeft = b
	return l
w:
	W = *(*int32)(unsafe.Add(a, _consts[54]))
	m.StepsLeft = b - 1
	X = m.T0[W].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = 13453036
	aa = *(*int32)(unsafe.Add(a, _consts[53]))
	*(*int32)(unsafe.Add(a, _consts[53])) = aa - X
	ab = 13453072
	ac = *(*int32)(unsafe.Add(a, _consts[56]))
	*(*int32)(unsafe.Add(a, _consts[56])) = ac - 1
	goto x
j:
	m.StepsLeft = b - 1
	af = Fn15347(m, y, J)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	c = af
	goto k
l:
	m.StepsLeft = b
	return 0
d:
	h = 0
	i = g
	goto b
y:
	q = 0
	r = g
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	E = q + B
	am = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if am != 0 {
		h = q
		i = r
		goto b
	}
	F = 1
	an = int32(*(*uint8)(unsafe.Add(a, uint32(E+F))))
	*(*uint8)(unsafe.Add(a, uint32(c+r))) = uint8(an)
	G = r + F
	u = q + 2
	if u < A {
		q = u
		r = G
		goto z
	}
	h = u
	i = G
	goto b
m:
	if 2 <= n {
		goto y
	}
	goto d
o:
	I = s | -16
	goto p
q:
	j = I
	goto r
e:
	av = *(*int32)(unsafe.Add(a, _consts[34]))
	if av != 0 {
		goto A
	}
B:
	aD = *(*int32)(unsafe.Add(a, _consts[35]))
	m.StepsLeft = b - 1
	m.T0[aD].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	v = j
	goto c
f:
	at = *(*int32)(unsafe.Add(a, uint32(f)+536))
	if at == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn15327(m, f, c)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	m.StepsLeft = b
	return j
s:
	aq = *(*int32)(unsafe.Add(a, uint32(f)+352))
	*(*int32)(unsafe.Add(a, uint32(c))) = aq
	*(*int32)(unsafe.Add(a, uint32(f)+352)) = c
	m.StepsLeft = b
	return j
A:
	aw = *(*int32)(unsafe.Add(a, _consts[54]))
	m.StepsLeft = b - 1
	ax = m.T0[aw].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	az = 13453036
	aA = *(*int32)(unsafe.Add(a, _consts[53]))
	*(*int32)(unsafe.Add(a, _consts[53])) = aA - ax
	aB = 13453072
	aC = *(*int32)(unsafe.Add(a, _consts[56]))
	*(*int32)(unsafe.Add(a, _consts[56])) = aC - 1
	goto B
}
func Fn17425(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var cQ, oi, gZ, oj, c, g0, g1, d, h, g2, ok, ol, g3, om, on, oo int32
	var cR, op, oq, cS, am, or, os, g4, ot, ou, g5, ov, ow, g6, ox, oy int32
	var g7, oz, oA, g8, oB, oC, g9, oD, ha, hb, oE, oF, k, oG, oH, E int32
	var l, br, hc, P, bs, bt, hd, cT, oI, cU, he, cV, cW, oJ, hf, oK int32
	var hg, an, cX, cY, bu, cZ, hh, hi, hj, oL, hk, hl, hm, hn, ho, c0 int32
	var hp, hq, hr, hs, oM, ht, c1, hu, bv, bw, hv, c2, oN, c3, hw, c4 int32
	var c5, oO, hx, oP, hy, ao, c6, c7, bx, c8, hz, hA, hB, oQ, hC, hD int32
	var hE, hF, hG, c9, hH, hI, hJ, hK, oR, hL, da, hM, hN, db, n, oS int32
	var hO, hP, oT, by, hQ, dc, oU, dd, hR, de, df, oV, oW, hS, oX, ap int32
	var dg, aq, aa, dh, hT, hU, hV, F, ar, di, oY, oZ, bz, hW, hX, o0 int32
	var o1, hY, o2, G, dj, dk, hZ, h0, h1, o3, as, o4, o5, g, o6, o7 int32
	var o8, h2, h3, h4, o9, pa, h5, o, bA, bB, h6, dl, pb, dm, h7, dn int32
	var do, pc, h8, pd, h9, at, au, ia, bC, dp, pe, ib, ic, id, ie, dq int32
	var dr, bD, ig, ih, pf, ii, ij, ik, i, H, bE, pg, il, bF, ds, bG int32
	var ph, im, bH, dt, bI, pi, du, bJ, dv, bK, pj, in, io, Q, R, av int32
	var pk, bL, dw, pl, ip, iq, ir, is, dx, it, dy, ab, ac, bM, iu, pm int32
	var iv, iw, aw, pn, po, bN, bO, dz, dA, ix, iy, iz, dB, iA, iB, pp int32
	var pq, pr, dC, dD, iC, iD, iE, dE, iF, iG, ps, pt, pu, dF, dG, iH int32
	var iI, iJ, dH, iK, iL, iM, pv, dI, pw, px, dJ, dK, iN, iO, iP, dL int32
	var iQ, iR, py, pz, dM, iS, pA, pB, pC, pD, iT, pE, iU, I, dN, iV int32
	var pF, pG, iW, dO, pH, pI, dP, pJ, dQ, dR, iX, iY, pK, pL, iZ, pM int32
	var pN, i0, ax, pO, bP, pP, i1, i2, i3, pQ, pR, pS, pT, pU, dS, pV int32
	var pW, pX, pY, pZ, p0, p1, p2, p3, i4, i5, p4, p5, p6, ad, i6, i7 int32
	var p7, dT, dU, bQ, i8, p8, p9, qa, qb, qc, qd, qe, qf, qg, qh, qi int32
	var qj, bR, x, qk, ql, ay, qm, qn, dV, qo, qp, qq, az, dW, qr, qs int32
	var i9, dX, qt, qu, ae, ja, qv, qw, qx, qy, qz, qA, jb, qB, jc, qC int32
	var qD, qE, qF, jd, qG, qH, qI, qJ, qK, qL, je, qM, qN, qO, qP, qQ int32
	var qR, qS, qT, qU, qV, qW, qX, qY, qZ, q0, q1, jf, q2, q3, q4, q5 int32
	var q6, q7, q8, q9, ra, jg, rb, rc, rd, re, jh, rf, ji, rg, rh, ri int32
	var rj, jj, rk, rl, af, dY, rm, rn, ro, rp, rq, rr, rs, rt, jk, ag int32
	var ru, jl, jm, rv, jn, rw, J, rx, ry, rz, rA, rB, rC, jo, rD, jp int32
	var rE, jq, rF, jr, rG, js, rH, jt, rI, rJ, rK, rL, rM, ju, jv, rN int32
	var jw, rO, jx, rP, rQ, rR, rS, rT, rU, jy, rV, rW, rX, rY, rZ, jz int32
	var r0, jA, r1, r2, r3, r4, r5, r6, jB, r7, r8, r9, sa, sb, jC, sc int32
	var jD, sd, se, sf, sg, sh, si, jE, sj, sk, sl, sm, jF, sn, so, jG int32
	var sp, jH, sq, sr, ss, st, su, sv, jI, sw, sx, sy, dZ, sz, sA, sB int32
	var jJ, jK, sC, d0, sD, sE, sF, jL, d1, sG, sH, sI, jM, sJ, d2, aA int32
	var d3, aB, sK, sL, jN, sM, sN, jO, jP, jQ, sO, d4, sP, sQ, d5, d6 int32
	var sR, sS, sT, sU, d7, sV, sW, d8, sX, S, sY, jR, jS, jT, sZ, jU int32
	var bS, bT, jV, d9, s0, ea, jW, eb, ec, s1, jX, s2, jY, aC, ed, jZ int32
	var bU, s3, j0, bV, j1, ee, s4, aD, s5, j2, s6, ef, s7, s8, bW, eg int32
	var s, s9, j3, ta, tb, tc, td, te, eh, ei, j4, tf, tg, aE, j5, j6 int32
	var j7, j8, th, ti, j9, bX, ej, tj, aF, tk, ka, tl, ek, tm, tn, aG int32
	var to, tp, tq, tr, ts, el, em, kb, tt, tu, aH, kc, kd, ke, kf, bY int32
	var kg, en, e, tv, tw, tx, ty, tz, tA, kh, tB, tC, tD, tE, tF, tG int32
	var tH, tI, ki, tJ, kj, tK, tL, tM, tN, tO, tP, tQ, tR, tS, tT, tU int32
	var tV, tW, tX, tY, tZ, t0, t1, t2, t3, t4, t5, t6, t7, t8, t9, ua int32
	var ub, uc, ud, ue, uf, ug, uh, ui, uj, uk, ul, um, un, uo, up, uq int32
	var ur, us, ut, uu, uv, uw, ux, uy, uz, kk, uA, uB, kl, uC, uD, uE int32
	var uF, uG, uH, uI, uJ, km, uK, uL, uM, uN, uO, uP, uQ, uR, uS, uT int32
	var uU, uV, uW, uX, uY, uZ, u0, u1, kn, u2, u3, ko, u4, u5, u6, u7 int32
	var u8, u9, va, vb, vc, vd, ve, vf, vg, vh, vi, vj, vk, kp, kq, vl int32
	var vm, aI, vn, f, vo, kr, vp, vq, vr, vs, vt, ks, eo, ep, kt, bZ int32
	var b0, ku, eq, vu, er, kv, es, et, vv, kw, vw, kx, aJ, eu, aK, vx int32
	var y, p, vy, vz, vA, vB, ky, vC, vD, kz, aL, vE, vF, ev, kA, vG int32
	var vH, vI, vJ, vK, kB, vL, ew, b1, kC, ex, ey, aM, T, U, vM, kD int32
	var kE, vN, vO, ez, kF, vP, vQ, aN, vR, kG, vS, eA, vT, eB, eC, kH int32
	var vU, eD, kI, kJ, vV, vW, b2, kK, vX, eE, aO, eF, vY, vZ, v0, t int32
	var K, kL, v1, v2, v3, v4, kM, v5, v6, v7, v8, eG, v9, wa, kN, eH int32
	var kO, kP, kQ, kR, kS, kT, kU, kV, eI, eJ, kW, eK, eL, eM, eN, eO int32
	var wb, kX, kY, eP, kZ, aP, k0, k1, wc, eQ, wd, we, aQ, aR, wf, k2 int32
	var wg, wh, wi, aS, wj, wk, k3, wl, k4, wm, wn, wo, wp, wq, b3, b4 int32
	var k5, eR, wr, eS, k6, eT, eU, ws, k7, wt, k8, aT, eV, eW, wu, wv int32
	var k9, aU, ww, wx, la, wy, V, b5, lb, lc, wz, b6, wA, b7, wB, ah int32
	var ld, wC, eX, eY, le, eZ, lf, lg, wD, wE, e0, lh, li, wF, wG, lj int32
	var wH, b8, r, e1, lk, wI, ll, L, wJ, lm, ai, W, e2, b9, e3, ln int32
	var e4, lo, lp, lq, ca, lr, wK, e5, e6, N, wL, wM, wN, wO, wP, e7 int32
	var e8, ls, wQ, lt, lu, wR, e9, lv, fa, lw, fb, fc, fd, z, lx, cb int32
	var wS, ly, wT, cc, fe, lz, ff, fg, fh, cd, lA, fi, fj, lB, wU, lC int32
	var wV, wW, wX, wY, wZ, aV, w0, w1, fk, lD, w2, w3, aW, w4, lE, w5 int32
	var fl, w6, fm, fn, lF, w7, fo, lG, lH, w8, w9, ce, lI, xa, fp, fq int32
	var lJ, xb, xc, xd, lK, xe, xf, xg, lL, xh, cf, xi, fr, fs, xj, lM int32
	var xk, ft, xl, cg, u, lN, xm, xn, lO, ch, fu, lP, fv, xo, xp, xq int32
	var fw, lQ, fx, xr, xs, lR, xt, fy, fz, xu, xv, xw, lS, fA, xx, xy int32
	var xz, xA, xB, lT, xC, fB, xD, xE, lU, xF, xG, fC, xH, xI, xJ, xK int32
	var xL, xM, xN, xO, xP, lV, xQ, xR, xS, xT, xU, xV, xW, xX, xY, xZ int32
	var x0, x1, x2, x3, x4, x5, x6, lW, x7, x8, x9, ya, yb, yc, yd, ye int32
	var yf, yg, yh, yi, yj, yk, yl, ym, yn, yo, yp, yq, yr, ys, lX, ci int32
	var aX, fD, lY, yt, fE, lZ, l1, aY, yu, fF, aZ, yv, l2, fG, l3, cj int32
	var a0, fH, l4, yw, fI, l5, l6, a1, yx, fJ, a2, yy, l7, fK, l8, ck int32
	var a3, fL, l9, yz, fM, ma, mb, a4, yA, fN, a5, yB, mc, fO, yC, yD int32
	var yE, yF, yG, yH, yI, yJ, yK, yL, yM, md, yN, yO, yP, fP, yQ, cl int32
	var yR, yS, a6, fQ, cm, aj, a7, ak, yT, cn, yU, co, yV, yW, yX, me int32
	var mf, mg, mh, mi, yY, yZ, mj, y0, cp, mk, fR, fS, ml, mm, mn, y1 int32
	var y2, mo, fT, y3, y4, y5, y6, y7, y8, cq, fU, cr, cs, ct, a8, y9 int32
	var O, za, fV, zb, mp, fW, zc, mq, fX, zd, mr, fY, fZ, f0, f1, ms int32
	var ze, mt, zf, mu, zg, zh, zi, mv, a9, mw, mx, f2, cu, A, cv, my int32
	var zj, zk, zl, mz, mA, mB, zm, mC, mD, mE, zn, mF, mG, mH, zo, f3 int32
	var zp, zq, zr, mI, zs, mJ, mK, zt, f4, zu, zv, zw, mL, zx, mM, zy int32
	var zz, zA, zB, zC, zD, mN, zE, zF, zG, zH, mO, zI, mP, zJ, zK, zL int32
	var zM, zN, zO, mQ, zP, zQ, zR, zS, mR, zT, mS, zU, zV, zW, zX, zY int32
	var zZ, mT, z0, z1, z2, z3, mU, z4, mV, z5, z6, z7, z8, z9, Aa, mW int32
	var Ab, Ac, Ad, f5, Ae, Af, Ag, cw, f6, Ah, mX, Ai, mY, mZ, Aj, ba int32
	var Ak, m0, Al, Am, cx, f7, An, m1, Ao, m2, Ap, cy, m3, Aq, Ar, As int32
	var At, cz, cA, f8, Au, Av, Aw, m4, m5, m6, m7, Ax, m8, Ay, Az, cB int32
	var B, f9, AA, ga, AB, gb, AC, m9, AD, bb, na, nb, nc, AE, gc, bc int32
	var AF, nd, AG, AH, cC, C, gd, AI, ge, AJ, gf, AK, ne, AL, bd, nf int32
	var ng, AM, q, AN, gg, AO, nh, gh, AP, ni, gi, AQ, nj, nk, AR, AS int32
	var nl, cD, be, gj, nm, AT, gk, nn, no, bf, AU, gl, bg, AV, np, gm int32
	var cE, nq, AW, nr, gn, gp, gq, AX, ns, nt, cF, AY, X, gr, nu, AZ int32
	var gs, nv, nw, bh, A0, gt, bi, A1, nx, gu, gv, A2, ny, cG, bj, gw int32
	var nz, A3, gx, nA, nB, bk, A4, gy, bl, A5, nC, gz, A6, A7, A8, cH int32
	var gA, A9, nD, nE, bm, Ba, Y, gB, nF, Bb, gC, nG, nH, bn, Bc, gD int32
	var bo, Bd, nI, gE, al, nJ, Be, Z, gF, nK, Bf, gG, nL, nM, bp, Bg int32
	var gH, bq, Bh, nN, gI, nO, j, gJ, gK, nP, nQ, cI, Bi, cJ, nR, Bj int32
	var Bk, nS, nT, nU, nV, nW, Bl, Bm, Bn, Bo, cK, Bp, Bq, Br, Bs, Bt int32
	var Bu, Bv, Bw, Bx, By, Bz, BA, BB, BC, BD, BE, BF, BG, cL, cM, gL int32
	var BH, BI, gM, BJ, BK, gN, nX, BL, BM, BN, BO, BP, BQ, nY, BR, BS int32
	var gO, nZ, n0, n1, v, D, n2, cN, gP, gQ, cO, BT, cP, BU, BV, n3 int32
	var BW, BX, gR, gS, BY, BZ, B0, B1, n4, B2, B3, B4, B5, B6, B7, B8 int32
	var n5, n6, B9, Ca, n7, Cb, Cc, Cd, Ce, Cf, n8, n9, gT, oa, gU, ob int32
	var Cg, gV, Ch, Ci, Cj, gW int32
	var gX, w, oc, od, oe, of, Ck, Cl, Cm, Cn, Co, Cp, Cq, gY, Cr, og int64
	var Cs, oh, Ct, Cu, Cv, Cw, Cx, Cy int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = op, or, os, ou, ow, oy, oA, oC, o4, o7, pR, pT, qy, qG, qI, qK
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = qM, qO, qQ, qS, qU, qW, qY, q0, q3, q5, q7, q9, rb, rd, rh, rp
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = sm, sF, sN, ta, tv, tx, tz, tB, tD, tF, tH, tL, tN, tP, tR, tT
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = tV, tX, tZ, t1, t3, t5, t7, t9, ub, ud, uf, uh, uj, ul, un, up
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = ur, ut, uv, uA, uC, uE, uG, uI, uK, uM, uO, uQ, uS, uU, uW, uY
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = u0, u2, u4, u6, u8, va, vc, ve, vg, vj, vl, vq, vs, vR, vX, vZ
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = v2, wd, wh, wO, wW, wY, w4, xa, xo, xp, xr, xs, xu, xv, xx, ys
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = yu, yx, yA, yH, yY, y1, zh, AU, A0, A4, Bc, Bg, Bj, Bm, BR
	cQ = 0
	oi = m.G0
	gZ = oi - 4528
	m.G0 = gZ
	oj = l0
	c = gZ
	g0 = -1
	g1 = cQ
	d = cQ
	h = cQ
aG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if g0 != 1 {
		goto aH
	}
	n1 = g1
	v = d
	D = h
aI:
	if n1 != 0 {
		n4 = -1
		goto F
	}
	n2 = 0
	cN = n2
aJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cN == 2 {
		n4 = n2
		goto F
	}
	gP = cN * 84
	gQ = gP + 12184840
aK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cO = *(*int32)(unsafe.Add(a, uint32(gQ)))
	if cO != 0 {
		goto aL
	}
	cN = cN + 1
	goto aJ
r:
	m.G0 = c + 4528
	m.StepsLeft = b
	return gW
aM:
	gW = -1
	goto r
a:
	Cf = int32(m.ExcTag)
	Cy = int64(m.ExcVals[0])
	m.ExcPending = 0
	if Cf == 0 {
		goto aN
	}
	m.ExcPending = 1
aO:
	m.StepsLeft = b
	return 0
G:
	goto aM
aH:
	g2 = 0
	*(*uint8)(unsafe.Add(a, _consts[111])) = uint8(g2)
	*(*uint8)(unsafe.Add(a, _consts[112])) = uint8(g2)
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[113]))) = d
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[114]))) = h
	gX = 0
	*(*int64)(unsafe.Add(a, _consts[115])) = gX
	*(*int64)(unsafe.Add(a, _consts[116])) = gX
	*(*int64)(unsafe.Add(a, _consts[117])) = gX
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[114]))) = h
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[113]))) = d
	m.StepsLeft = b - 1
	Fn1360(m)
	a = m.M
	b = m.StepsLeft
	ok = m.ExcPending
	if ok != 0 {
		goto a
	}
	ol = int32(*(*uint8)(unsafe.Add(a, _consts[118])))
	if ol != 0 {
		gW = 0
		goto r
	}
	base.MemoryCopy(m, int32(13341928), oj, int32(148))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[114]))) = h
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[113]))) = d
	g3 = 0
	base.MemoryFill(m, int32(13341760), g3, int32(36))
	m.StepsLeft = b - 1
	Fn4509(m, 13341796, 8, g3, 1)
	a = m.M
	b = m.StepsLeft
	om = m.ExcPending
	if om != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4509(m, 13341840, 8, 0, 1)
	a = m.M
	b = m.StepsLeft
	on = m.ExcPending
	if on != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4509(m, 13341884, 8, 499, 1)
	a = m.M
	b = m.StepsLeft
	oo = m.ExcPending
	if oo != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[119])) = 500
	cR = 0
	base.MemoryFill(m, int32(13455368), cR, int32(408))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[114]))) = h
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[113]))) = d
	op = 13455540
	oq = 1
	*(*uint8)(unsafe.Add(a, _consts[120])) = uint8(oq)
	*(*int32)(unsafe.Add(a, _consts[121])) = cR
	*(*int32)(unsafe.Add(a, _consts[122])) = 8
	*(*int32)(unsafe.Add(a, _consts[123])) = cR
	*(*int64)(unsafe.Add(a, _consts[124])) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[114]))) = h
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[113]))) = d
	cS = 1
	*(*uint8)(unsafe.Add(a, _consts[125])) = uint8(cS)
	w = 0
	*(*int64)(unsafe.Add(a, _consts[126])) = w
	*(*int64)(unsafe.Add(a, _consts[127])) = w
	*(*int64)(unsafe.Add(a, _consts[128])) = w
	*(*int64)(unsafe.Add(a, _consts[129])) = w
	*(*int64)(unsafe.Add(a, _consts[130])) = w
	*(*int64)(unsafe.Add(a, _consts[131])) = w
	*(*int64)(unsafe.Add(a, _consts[132])) = w
	*(*int64)(unsafe.Add(a, _consts[133])) = w
	*(*int64)(unsafe.Add(a, _consts[134])) = w
	*(*int32)(unsafe.Add(a, _consts[135])) = cS
	am = 0
	*(*uint16)(unsafe.Add(a, _consts[136])) = uint16(am)
	*(*int32)(unsafe.Add(a, _consts[137])) = am
	*(*uint8)(unsafe.Add(a, _consts[138])) = uint8(am)
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[114]))) = h
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[113]))) = d
	or = 13338908
	*(*uint8)(unsafe.Add(a, _consts[139])) = uint8(cS)
	*(*int32)(unsafe.Add(a, _consts[140])) = am
	*(*int32)(unsafe.Add(a, _consts[141])) = 4
	*(*int32)(unsafe.Add(a, _consts[142])) = am
	*(*int64)(unsafe.Add(a, _consts[143])) = w
	os = 13338936
	g4 = 0
	ot = 1
	*(*uint8)(unsafe.Add(a, _consts[144])) = uint8(ot)
	*(*int32)(unsafe.Add(a, _consts[145])) = g4
	*(*int32)(unsafe.Add(a, _consts[146])) = 4
	*(*int32)(unsafe.Add(a, _consts[147])) = g4
	*(*int64)(unsafe.Add(a, _consts[148])) = 0
	ou = 13338964
	g5 = 0
	ov = 1
	*(*uint8)(unsafe.Add(a, _consts[149])) = uint8(ov)
	*(*int32)(unsafe.Add(a, _consts[150])) = g5
	*(*int32)(unsafe.Add(a, _consts[151])) = 4
	*(*int32)(unsafe.Add(a, _consts[152])) = g5
	*(*int64)(unsafe.Add(a, _consts[153])) = 0
	ow = 13338992
	g6 = 0
	ox = 1
	*(*uint8)(unsafe.Add(a, _consts[154])) = uint8(ox)
	*(*int32)(unsafe.Add(a, _consts[155])) = g6
	*(*int32)(unsafe.Add(a, _consts[156])) = 4
	*(*int32)(unsafe.Add(a, _consts[157])) = g6
	*(*int64)(unsafe.Add(a, _consts[158])) = 0
	oy = 13339020
	g7 = 0
	oz = 1
	*(*uint8)(unsafe.Add(a, _consts[159])) = uint8(oz)
	*(*int32)(unsafe.Add(a, _consts[160])) = g7
	*(*int32)(unsafe.Add(a, _consts[161])) = 4
	*(*int32)(unsafe.Add(a, _consts[162])) = g7
	*(*int64)(unsafe.Add(a, _consts[163])) = 0
	oA = 13339048
	g8 = 0
	oB = 1
	*(*uint8)(unsafe.Add(a, _consts[164])) = uint8(oB)
	*(*int32)(unsafe.Add(a, _consts[165])) = g8
	*(*int32)(unsafe.Add(a, _consts[166])) = 4
	*(*int32)(unsafe.Add(a, _consts[167])) = g8
	*(*int64)(unsafe.Add(a, _consts[168])) = 0
	oC = 13339076
	g9 = 0
	oD = 1
	*(*uint8)(unsafe.Add(a, _consts[169])) = uint8(oD)
	*(*int32)(unsafe.Add(a, _consts[170])) = g9
	*(*int32)(unsafe.Add(a, _consts[171])) = 4
	*(*int32)(unsafe.Add(a, _consts[172])) = g9
	*(*int64)(unsafe.Add(a, _consts[173])) = 0
	ha = -1
	*(*int32)(unsafe.Add(a, _consts[174])) = ha
	*(*int32)(unsafe.Add(a, _consts[175])) = ha
	*(*int32)(unsafe.Add(a, uint32(c)+260)) = 11216
	*(*int32)(unsafe.Add(a, uint32(c)+256)) = 11217
	*(*int32)(unsafe.Add(a, uint32(c)+252)) = 11218
	*(*int32)(unsafe.Add(a, uint32(c)+248)) = 11219
	*(*int32)(unsafe.Add(a, uint32(c)+244)) = 11220
	*(*int32)(unsafe.Add(a, uint32(c)+240)) = 11221
	*(*int32)(unsafe.Add(a, uint32(c)+236)) = 11222
	*(*int32)(unsafe.Add(a, uint32(c)+232)) = 11223
	*(*int32)(unsafe.Add(a, uint32(c)+228)) = 11224
	*(*int32)(unsafe.Add(a, uint32(c)+224)) = 11225
	*(*int32)(unsafe.Add(a, uint32(c)+220)) = 11226
	*(*int32)(unsafe.Add(a, uint32(c)+216)) = 11227
	*(*int32)(unsafe.Add(a, uint32(c)+212)) = 11228
	*(*int32)(unsafe.Add(a, uint32(c)+208)) = 11229
	*(*int32)(unsafe.Add(a, uint32(c)+204)) = 11230
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[113]))) = d
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[114]))) = h
	hb = 0
	oE = int32(*(*uint8)(unsafe.Add(a, _consts[176])))
	if oE == hb {
		goto aP
	}
aQ:
	k = c + 204
	oG = *(*int32)(unsafe.Add(a, uint32(k)+52))
	*(*int32)(unsafe.Add(a, _consts[177])) = oG
	oH = *(*int32)(unsafe.Add(a, uint32(k)+56))
	*(*int32)(unsafe.Add(a, _consts[178])) = oH
	E = m.G0
	l = E + -64
	m.G0 = l
	br = int32(*(*int16)(unsafe.Add(a, _consts[179])))
	if br != 0 {
		goto aR
	}
	*(*int32)(unsafe.Add(a, _consts[180])) = 28
	P = -1
c:
	*(*int32)(unsafe.Add(a, _consts[181])) = P
	bs = 8823831
	bt = 0
	m.StepsLeft = b - 1
	Fn17513(m)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	hd = Fn17662(m, bs, 61)
	a = m.M
	b = m.StepsLeft
	if bs == hd {
		goto aS
	}
	cT = hd - bs
	oI = int32(*(*uint8)(unsafe.Add(a, uint32(cT)+uint32(_consts[182]))))
	if oI != 0 {
		an = bt
		goto i
	}
	cU = *(*int32)(unsafe.Add(a, _consts[183]))
	if cU == 0 {
		an = bt
		goto i
	}
	he = *(*int32)(unsafe.Add(a, uint32(cU)))
	if he == 0 {
		an = bt
		goto i
	}
	cV = he
	cW = cU + 4
aT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	oJ = Fn17672(m, bs, cV, cT)
	a = m.M
	b = m.StepsLeft
	if oJ == 0 {
		goto aU
	}
aV:
	hg = *(*int32)(unsafe.Add(a, uint32(cW)))
	if hg != 0 {
		cV = hg
		cW = cW + 4
		goto aT
	}
	an = bt
i:
	cX = an
aW:
	if cX == 0 {
		goto H
	}
	cY = cX
aX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bu = cY + 1
	cZ = int32(*(*int8)(unsafe.Add(a, uint32(cY))))
	hh = cZ & 255
	if base.B2i32(hh == 32)|base.B2i32(4294967290 < uint32(cZ-14)) != 0 {
		cY = bu
		goto aX
	}
	hi = 1
	switch hh - 43 {
	case 0:
		hj = hi
		goto I
	default:
	case 2:
		goto aY
	}
	hk = bu - 1
	hl = cZ
	hm = hi
aZ:
	hn = 0
	ho = hl - 48
	if uint32(ho) <= 9 {
		goto a0
	}
	c1 = hn
a1:
	if hm != 0 {
		goto a2
	}
	hu = c1
a3:
	if hu != 0 {
		goto H
	}
	bv = 8823846
	bw = 0
	m.StepsLeft = b - 1
	Fn17513(m)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	hv = Fn17662(m, bv, 61)
	a = m.M
	b = m.StepsLeft
	if bv == hv {
		goto a4
	}
	c2 = hv - bv
	oN = int32(*(*uint8)(unsafe.Add(a, uint32(c2)+uint32(_consts[184]))))
	if oN != 0 {
		ao = bw
		goto j
	}
	c3 = *(*int32)(unsafe.Add(a, _consts[183]))
	if c3 == 0 {
		ao = bw
		goto j
	}
	hw = *(*int32)(unsafe.Add(a, uint32(c3)))
	if hw == 0 {
		ao = bw
		goto j
	}
	c4 = hw
	c5 = c3 + 4
a5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	oO = Fn17672(m, bv, c4, c2)
	a = m.M
	b = m.StepsLeft
	if oO == 0 {
		goto a6
	}
a7:
	hy = *(*int32)(unsafe.Add(a, uint32(c5)))
	if hy != 0 {
		c4 = hy
		c5 = c5 + 4
		goto a5
	}
	ao = bw
j:
	c6 = ao
a8:
	if c6 != 0 {
		goto a9
	}
	hN = hb
ba:
	db = base.I32_wrap_i64(base.I64_extend_i32_u(int32(1)) * base.I64_extend_i32_u(int32(304)))
	m.StepsLeft = b - 1
	n = Fn17681(m, db)
	a = m.M
	b = m.StepsLeft
	if n == 0 {
		goto J
	}
	oS = int32(*(*uint8)(unsafe.Add(a, uint32(n-4))))
	hO = 0
	if base.B2i32(oS&3 == hO)|base.B2i32(db == hO) != 0 {
		goto J
	}
	base.MemoryFill(m, n, int32(0), db)
J:
	*(*int32)(unsafe.Add(a, uint32(n)+156)) = -1
	*(*int64)(unsafe.Add(a, uint32(n)+148)) = 9223372034707292159
	*(*int32)(unsafe.Add(a, uint32(n))) = 1
	*(*int32)(unsafe.Add(a, _consts[185])) = n
	if hN == 0 {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(n)+216)) = 2818
	*(*int32)(unsafe.Add(a, uint32(n)+212)) = 2819
	*(*int32)(unsafe.Add(a, uint32(n)+208)) = 2814
	m.StepsLeft = b - 1
	hP = Fn17681(m, 44)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(n)+228)) = hP
	m.StepsLeft = b - 1
	Fn4509(m, hP, 1024, 0, 1)
	a = m.M
	b = m.StepsLeft
	oT = m.ExcPending
	if oT != 0 {
		goto a
	}
b:
	m.G0 = l - -64
	pE = m.G0
	iU = 4096
	I = pE - iU
	m.G0 = I
	dN = *(*int32)(unsafe.Add(a, _consts[186]))
	if I == 0 {
		goto bc
	}
	m.StepsLeft = b - 1
	pF = Fn17670(m, dN)
	a = m.M
	b = m.StepsLeft
	if uint32(iU) < uint32(pF+1) {
		goto bd
	}
	m.StepsLeft = b - 1
	pG = Fn17664(m, I, dN)
	a = m.M
	b = m.StepsLeft
	iW = pG
be:
	dO = iW
K:
	if dO == 0 {
		goto bf
	}
bg:
	m.StepsLeft = b - 1
	pI = Fn17670(m, I)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[187])) = pI
	dP = 0
	m.StepsLeft = b - 1
	pJ = Fn17670(m, I)
	a = m.M
	b = m.StepsLeft
	dQ = pJ + 1
	m.StepsLeft = b - 1
	dR = Fn17681(m, dQ)
	a = m.M
	b = m.StepsLeft
	if base.B2i32(dR == dP)|base.B2i32(dQ == dP) == dP {
		goto bh
	}
bi:
	*(*int32)(unsafe.Add(a, _consts[188])) = dR
	m.G0 = I + 4096
	iX = *(*int32)(unsafe.Add(a, _consts[187]))
	*(*int32)(unsafe.Add(a, _consts[189])) = iX
	m.StepsLeft = b - 1
	iY = Fn4984(m, iX+1)
	a = m.M
	b = m.StepsLeft
	pK = m.ExcPending
	if pK != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[190])) = iY
	pL = *(*int32)(unsafe.Add(a, _consts[187]))
	iZ = pL + 1
	if iZ != 0 {
		goto bj
	}
bk:
	*(*int32)(unsafe.Add(a, _consts[191])) = 120
	*(*int64)(unsafe.Add(a, _consts[192])) = 0
	base.MemoryFill(m, int32(13342576), int32(0), int32(4096))
	pN = m.G0
	i0 = 16
	ax = pN - i0
	m.G0 = ax
	pO = m.G0
	bP = pO - i0
	m.G0 = bP
	pP = *(*int32)(unsafe.Add(a, _consts[193]))
	m.StepsLeft = b - 1
	i1 = Fn17498(m, pP, 1, bP+8)
	a = m.M
	b = m.StepsLeft
	if i1 != 0 {
		goto bl
	}
	i2 = 0
	*(*int32)(unsafe.Add(a, uint32(ax)+12)) = i2
	od = *(*int64)(unsafe.Add(a, uint32(bP)+8))
	oe = 1000000000
	of = base.I64_div_u_s(od, oe)
	*(*int64)(unsafe.Add(a, uint32(ax))) = of
	Ck = od - of*oe
	*(*uint32)(unsafe.Add(a, uint32(ax)+8)) = uint32(Ck)
	i3 = i2
bm:
	m.G0 = bP + 16
	if i3 == 0 {
		goto bn
	}
	pQ = *(*int32)(unsafe.Add(a, _consts[194]))
	m.StepsLeft = b - 1
	pR = Fn17636(m, 8960848, 59, 1, pQ)
	a = m.M
	b = m.StepsLeft
	pS = m.ExcPending
	if pS != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aP:
	oF = 1
	*(*uint8)(unsafe.Add(a, _consts[176])) = uint8(oF)
	goto aQ
aR:
	if -2 < br {
		goto bo
	}
	switch br&255 - 1 {
	case 0:
		hc = 200809
		goto bp
	case 1:
		goto bq
	default:
	case 3:
		goto br
	case 5, 6:
		goto bs
	case 9:
		goto bt
	case 10:
		goto bu
	}
bo:
	hc = br
bp:
	P = hc
	goto c
bt:
	P = 0
	goto c
bs:
	P = 1
	goto c
bu:
	P = 2147483647
	goto c
br:
	P = 65536
	goto c
bq:
	P = 131072
	goto c
H:
	by = 8794130
	m.StepsLeft = b - 1
	Fn17513(m)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	hQ = Fn17662(m, by, 61)
	a = m.M
	b = m.StepsLeft
	if by == hQ {
		goto e
	}
	dc = hQ - by
	oU = int32(*(*uint8)(unsafe.Add(a, uint32(dc)+uint32(_consts[195]))))
	if oU != 0 {
		goto e
	}
	dd = *(*int32)(unsafe.Add(a, _consts[183]))
	if dd == 0 {
		goto e
	}
	hR = *(*int32)(unsafe.Add(a, uint32(dd)))
	if hR == 0 {
		goto e
	}
	de = hR
	df = dd + 4
bv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	oV = Fn17672(m, by, de, dc)
	a = m.M
	b = m.StepsLeft
	if oV == 0 {
		goto bw
	}
bx:
	hS = *(*int32)(unsafe.Add(a, uint32(df)))
	if hS != 0 {
		de = hS
		df = df + 4
		goto bv
	}
e:
	oX = m.G0
	ap = oX - 16
	m.G0 = ap
	*(*int32)(unsafe.Add(a, uint32(ap)+12)) = 0
	dg = 2097168
	m.StepsLeft = b - 1
	aq = Fn17681(m, 4194332)
	a = m.M
	b = m.StepsLeft
	if aq == 0 {
		as = 0
		goto by
	}
	aa = aq - 8
	if aq&2097151 == 0 {
		goto bz
	}
	dh = aq - 4
	hT = *(*int32)(unsafe.Add(a, uint32(dh)))
	hU = (aq+2097151)&-2097152 - 8
	if uint32(hU-aa) <= 15 {
		goto bA
	}
	hV = 0
bB:
	F = hU + hV
	ar = F - aa
	di = hT&-8 - ar
	if hT&3 == 0 {
		goto bC
	}
	oZ = *(*int32)(unsafe.Add(a, uint32(F)+4))
	bz = 1
	hW = 2
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = di | oZ&bz | hW
	hX = F + di
	o0 = *(*int32)(unsafe.Add(a, uint32(hX)+4))
	*(*int32)(unsafe.Add(a, uint32(hX)+4)) = o0 | bz
	o1 = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = ar | o1&bz | hW
	hY = aa + ar
	o2 = *(*int32)(unsafe.Add(a, uint32(hY)+4))
	*(*int32)(unsafe.Add(a, uint32(hY)+4)) = o2 | bz
	m.StepsLeft = b - 1
	Fn17685(m, aa, ar)
	a = m.M
	b = m.StepsLeft
	G = F
L:
	dj = *(*int32)(unsafe.Add(a, uint32(G)+4))
	if dj&3 == 0 {
		goto M
	}
	dk = dj & -8
	if uint32(dk) <= 2097184 {
		goto M
	}
	hZ = 1
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = dg | dj&hZ | 2
	h0 = dk - dg
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[196]))) = h0 | 3
	h1 = G + dk
	o3 = *(*int32)(unsafe.Add(a, uint32(h1)+4))
	*(*int32)(unsafe.Add(a, uint32(h1)+4)) = o3 | hZ
	m.StepsLeft = b - 1
	Fn17685(m, G+dg, h0)
	a = m.M
	b = m.StepsLeft
M:
	as = G + 8
by:
	o4 = base.B2i32(as == 0)
	if as == 0 {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(ap+12))) = as
bD:
	o5 = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	m.G0 = ap + 16
	if as == 0 {
		goto bE
	}
	g = o5
bF:
	if g == 0 {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(g)+432)) = 1073741825
	*(*int32)(unsafe.Add(a, uint32(g)+368)) = 1
	h2 = 0
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = h2
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = 4294967807
	oc = 0
	*(*int64)(unsafe.Add(a, uint32(g)+264)) = oc
	*(*int64)(unsafe.Add(a, uint32(g)+256)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(g)+248)) = 1
	*(*int64)(unsafe.Add(a, uint32(g)+240)) = 4294967296
	*(*int64)(unsafe.Add(a, uint32(g)+204)) = 9007199256838144
	*(*int64)(unsafe.Add(a, uint32(g)+72)) = oc
	h3 = g - -64
	*(*int32)(unsafe.Add(a, uint32(g))) = h3
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(g)+236)) = g
	h4 = g + 320
	base.MemoryFill(m, h4, h2, int32(48))
	o9 = *(*int32)(unsafe.Add(a, _consts[178]))
	m.StepsLeft = b - 1
	m.T0[o9].(func(*base.Module, int32, int32, int32))(m, h4, g+80, 4)
	a = m.M
	b = m.StepsLeft
	pa = m.ExcPending
	if pa != 0 {
		goto a
	}
	h5 = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+228)) = uint8(h5)
	*(*int64)(unsafe.Add(a, uint32(g)+220)) = 4294967295
	*(*int64)(unsafe.Add(a, uint32(g)+212)) = 9223372034707292159
	*(*int32)(unsafe.Add(a, uint32(g)+232)) = h5
	*(*int64)(unsafe.Add(a, uint32(g)+64)) = 0
	o = h3
bH:
	*(*int32)(unsafe.Add(a, _consts[185])) = o
	bA = 8811718
	bB = 0
	m.StepsLeft = b - 1
	Fn17513(m)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	h6 = Fn17662(m, bA, 61)
	a = m.M
	b = m.StepsLeft
	if bA == h6 {
		goto bI
	}
	dl = h6 - bA
	pb = int32(*(*uint8)(unsafe.Add(a, uint32(dl)+uint32(_consts[197]))))
	if pb != 0 {
		at = bB
		goto k
	}
	dm = *(*int32)(unsafe.Add(a, _consts[183]))
	if dm == 0 {
		at = bB
		goto k
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(dm)))
	if h7 == 0 {
		at = bB
		goto k
	}
	dn = h7
	do = dm + 4
bJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	pc = Fn17672(m, bA, dn, dl)
	a = m.M
	b = m.StepsLeft
	if pc == 0 {
		goto bK
	}
bL:
	h9 = *(*int32)(unsafe.Add(a, uint32(do)))
	if h9 != 0 {
		dn = h9
		do = do + 4
		goto bJ
	}
	at = bB
k:
	au = at
bM:
	if au == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	ia = Fn17670(m, au)
	a = m.M
	b = m.StepsLeft
	bC = au
	dp = ia
bN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pe = int32(*(*uint8)(unsafe.Add(a, uint32(bC))))
	ib = pe - 9
	if int32(1)<<(uint(ib)%32)&8388611 != 0 {
		goto bO
	}
	ic = 0
bP:
	if ic != 0 {
		goto bQ
	}
	ie = au + ia
	dq = ie
	dr = dp
	bD = 0 - ie
bR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dr == 0 {
		goto b
	}
	ig = 1
	ih = dq - ig
	pf = int32(*(*uint8)(unsafe.Add(a, uint32(ih))))
	ii = pf - 9
	ij = 0
	if base.B2i32(23 < uint32(ii))|base.B2i32(ig<<(uint(ii)%32)&8388611 == ij) == ij {
		goto bS
	}
	i = bC
bT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	H = 0 - bD - i
	bE = 0
	if base.B2i32(i&3 == bE)|base.B2i32(H == bE) == bE {
		goto bU
	}
	Q = i
	R = H
	av = base.B2i32(H != bE)
l:
	if av == 0 {
		goto N
	}
	pk = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if base.B2i32(61 == pk)|base.B2i32(uint32(R) < 4) == 0 {
		goto bV
	}
	it = Q
	dy = R
bW:
	if dy == 0 {
		goto N
	}
	ab = it
	ac = dy
f:
	bM = ab
	iu = ac
bX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pm = int32(*(*uint8)(unsafe.Add(a, uint32(bM))))
	if 61 == pm {
		goto bY
	}
	iv = 1
	iw = iu - iv
	if iw != 0 {
		bM = bM + iv
		iu = iw
		goto bX
	}
N:
	aw = 0
bZ:
	*(*int32)(unsafe.Add(a, uint32(l)+60)) = aw
	if aw == 0 {
		goto b0
	}
	bN = aw + 1
	bO = aw - i
	switch bO - 7 {
	case 0:
		goto b1
	case 1, 2, 3:
		goto d
	case 4:
		goto b2
	case 5:
		goto b3
	default:
	}
	if bO != 27 {
		goto d
	}
	dJ = i
	dK = 8553319
	iN = 27
b4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iO = int32(*(*uint8)(unsafe.Add(a, uint32(dJ))))
	iP = int32(*(*uint8)(unsafe.Add(a, uint32(dK))))
	if iO == iP {
		goto b5
	}
	iR = iO - iP
b6:
	if iR != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	py = Fn17653(m, bN, E+-4, 0)
	a = m.M
	b = m.StepsLeft
	pz = m.ExcPending
	if pz != 0 {
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(o)+233)) = uint8(base.B2i32(py != 0))
s:
	dM = *(*int32)(unsafe.Add(a, uint32(l)+60))
	if dq == dM {
		goto b7
	}
	iS = int32(*(*int8)(unsafe.Add(a, uint32(dM))))
	if iS == 44 {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(l)+40)) = i
	*(*int32)(unsafe.Add(a, uint32(l)+36)) = bO
	*(*int32)(unsafe.Add(a, uint32(l)+32)) = iS
	pA = *(*int32)(unsafe.Add(a, _consts[194]))
	m.StepsLeft = b - 1
	Fn17629(m, pA, 8983108, E+-32)
	a = m.M
	b = m.StepsLeft
	pB = m.ExcPending
	if pB != 0 {
		goto a
	}
	goto b
aS:
	cX = 0
	goto aW
b9:
	an = hf + 1
	goto i
aU:
	hf = cV + cT
	oK = int32(*(*uint8)(unsafe.Add(a, uint32(hf))))
	if oK == 61 {
		goto b9
	}
	goto aV
I:
	oL = int32(*(*int8)(unsafe.Add(a, uint32(bu))))
	hk = bu
	hl = oL
	hm = hj
	goto aZ
aY:
	hj = 0
	goto I
a0:
	c0 = hk + 1
	hp = ho
	hq = hn
ca:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hr = 10
	hs = hq*hr - hp
	oM = int32(*(*int8)(unsafe.Add(a, uint32(c0))))
	ht = oM - 48
	if uint32(ht) < uint32(hr) {
		c0 = c0 + 1
		hp = ht
		hq = hs
		goto ca
	}
	c1 = hs
	goto a1
a2:
	hu = 0 - c1
	goto a3
a4:
	c6 = 0
	goto a8
cb:
	ao = hx + 1
	goto j
a6:
	hx = c4 + c2
	oP = int32(*(*uint8)(unsafe.Add(a, uint32(hx))))
	if oP == 61 {
		goto cb
	}
	goto a7
a9:
	c7 = c6
cc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bx = c7 + 1
	c8 = int32(*(*int8)(unsafe.Add(a, uint32(c7))))
	hz = c8 & 255
	if base.B2i32(hz == 32)|base.B2i32(4294967290 < uint32(c8-14)) != 0 {
		c7 = bx
		goto cc
	}
	hA = 1
	switch hz - 43 {
	case 0:
		hB = hA
		goto O
	default:
	case 2:
		goto cd
	}
	hC = bx - 1
	hD = c8
	hE = hA
ce:
	hF = 0
	hG = hD - 48
	if uint32(hG) <= 9 {
		goto cf
	}
	da = hF
cg:
	if hE != 0 {
		goto ch
	}
	hM = da
ci:
	hN = base.B2i32(hM != 0)
	goto ba
O:
	oQ = int32(*(*int8)(unsafe.Add(a, uint32(bx))))
	hC = bx
	hD = oQ
	hE = hB
	goto ce
cd:
	hB = 0
	goto O
cf:
	c9 = hC + 1
	hH = hG
	hI = hF
cj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hJ = 10
	hK = hI*hJ - hH
	oR = int32(*(*int8)(unsafe.Add(a, uint32(c9))))
	hL = oR - 48
	if uint32(hL) < uint32(hJ) {
		c9 = c9 + 1
		hH = hL
		hI = hK
		goto cj
	}
	da = hK
	goto cg
ch:
	hM = 0 - da
	goto ci
bb:
	*(*int32)(unsafe.Add(a, uint32(n)+216)) = 2816
	*(*int32)(unsafe.Add(a, uint32(n)+212)) = 2815
	*(*int32)(unsafe.Add(a, uint32(n)+208)) = 2817
	goto b
bw:
	oW = int32(*(*uint8)(unsafe.Add(a, uint32(de+dc))))
	if oW == 61 {
		goto e
	}
	goto bx
bz:
	G = aa
	goto L
bA:
	hV = 2097152
	goto bB
bC:
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = di
	oY = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(F))) = oY + ar
	G = F
	goto L
bE:
	g = 0
	goto bF
bG:
	o6 = *(*int32)(unsafe.Add(a, _consts[194]))
	m.StepsLeft = b - 1
	o7 = Fn17636(m, 8959645, 22, 1, o6)
	a = m.M
	b = m.StepsLeft
	o8 = m.ExcPending
	if o8 != 0 {
		goto a
	}
	o = 0
	goto bH
bI:
	au = 0
	goto bM
ck:
	at = h8 + 1
	goto k
bK:
	h8 = dn + dl
	pd = int32(*(*uint8)(unsafe.Add(a, uint32(h8))))
	if pd == 61 {
		goto ck
	}
	goto bL
bO:
	ic = base.B2i32(uint32(ib) <= 23)
	goto bP
bQ:
	id = 1
	bC = bC + id
	dp = dp - id
	goto bN
bS:
	ik = 1
	dq = ih
	dr = dr - ik
	bD = bD + ik
	goto bR
b7:
	*(*int32)(unsafe.Add(a, uint32(o)+224)) = 2820
	*(*int32)(unsafe.Add(a, uint32(o)+220)) = 2821
	*(*int32)(unsafe.Add(a, uint32(o)+216)) = 2822
	*(*int32)(unsafe.Add(a, uint32(o)+212)) = 2823
	*(*int32)(unsafe.Add(a, uint32(o)+208)) = 2824
	*(*int32)(unsafe.Add(a, uint32(o))) = 1
	goto b
bU:
	pg = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if pg == 61 {
		goto cl
	}
	il = 1
	bF = H - il
	ds = 0
	bG = i + il
	if base.B2i32(bG&3 == ds)|base.B2i32(bF == ds) != 0 {
		Q = bG
		R = bF
		av = base.B2i32(bF != ds)
		goto l
	}
	ph = int32(*(*uint8)(unsafe.Add(a, uint32(bG))))
	if ph == 61 {
		ab = bG
		ac = bF
		goto f
	}
	im = 2
	bH = H - im
	dt = 0
	bI = i + im
	if base.B2i32(bI&3 == dt)|base.B2i32(bH == dt) != 0 {
		Q = bI
		R = bH
		av = base.B2i32(bH != dt)
		goto l
	}
	pi = int32(*(*uint8)(unsafe.Add(a, uint32(bI))))
	if pi == 61 {
		ab = bI
		ac = bH
		goto f
	}
	du = 3
	bJ = H - du
	dv = 0
	bK = i + du
	if base.B2i32(bK&du == dv)|base.B2i32(bJ == dv) != 0 {
		Q = bK
		R = bJ
		av = base.B2i32(bJ != dv)
		goto l
	}
	pj = int32(*(*uint8)(unsafe.Add(a, uint32(bK))))
	if pj == 61 {
		ab = bK
		ac = bJ
		goto f
	}
	in = 4
	io = H - in
	Q = i + in
	R = io
	av = base.B2i32(io != 0)
	goto l
cl:
	ab = i
	ac = H
	goto f
bV:
	bL = Q
	dw = R
cm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pl = *(*int32)(unsafe.Add(a, uint32(bL)))
	ip = pl ^ 1027423549
	iq = -2139062144
	if (16843008-ip|ip)&iq != iq {
		ab = bL
		ac = dw
		goto f
	}
	ir = 4
	is = bL + ir
	dx = dw - ir
	if 3 < uint32(dx) {
		bL = is
		dw = dx
		goto cm
	}
	it = is
	dy = dx
	goto bW
bY:
	aw = bM
	goto bZ
b0:
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(l))) = 0 - (i + bD)
	pn = *(*int32)(unsafe.Add(a, _consts[194]))
	m.StepsLeft = b - 1
	Fn17629(m, pn, 8983041, l)
	a = m.M
	b = m.StepsLeft
	po = m.ExcPending
	if po != 0 {
		goto a
	}
	goto b
b8:
	iT = dM + 1
	*(*int32)(unsafe.Add(a, uint32(l)+60)) = iT
	i = iT
	goto bT
d:
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = bO
	pC = *(*int32)(unsafe.Add(a, _consts[194]))
	m.StepsLeft = b - 1
	Fn17629(m, pC, 8981565, E+-48)
	a = m.M
	b = m.StepsLeft
	pD = m.ExcPending
	if pD != 0 {
		goto a
	}
	goto b
b1:
	dF = i
	dG = 8628476
	iH = 7
cn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iI = int32(*(*uint8)(unsafe.Add(a, uint32(dF))))
	iJ = int32(*(*uint8)(unsafe.Add(a, uint32(dG))))
	if iI == iJ {
		goto co
	}
	iL = iI - iJ
cp:
	if iL != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	iM = Fn17653(m, bN, E+-4, 0)
	a = m.M
	b = m.StepsLeft
	pv = m.ExcPending
	if pv != 0 {
		goto a
	}
	dI = iM & 255
	if (dI+7)&504 == dI {
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(l)+52)) = dI
	*(*int32)(unsafe.Add(a, uint32(l)+48)) = 8
	pw = *(*int32)(unsafe.Add(a, _consts[194]))
	m.StepsLeft = b - 1
	Fn17629(m, pw, 8960389, E+-16)
	a = m.M
	b = m.StepsLeft
	px = m.ExcPending
	if px != 0 {
		goto a
	}
	goto b
b2:
	dC = i
	dD = 8683566
	iC = 11
cr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iD = int32(*(*uint8)(unsafe.Add(a, uint32(dC))))
	iE = int32(*(*uint8)(unsafe.Add(a, uint32(dD))))
	if iD == iE {
		goto cs
	}
	iG = iD - iE
ct:
	if iG != 0 {
		goto d
	}
	ps = 1
	*(*uint8)(unsafe.Add(a, uint32(o)+230)) = uint8(ps)
	m.StepsLeft = b - 1
	pt = Fn17653(m, bN, E+-4, 0)
	a = m.M
	b = m.StepsLeft
	pu = m.ExcPending
	if pu != 0 {
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(o)+231)) = uint8(pt)
	goto s
b3:
	dz = i
	dA = 8757563
	ix = 12
cu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iy = int32(*(*uint8)(unsafe.Add(a, uint32(dz))))
	iz = int32(*(*uint8)(unsafe.Add(a, uint32(dA))))
	if iy == iz {
		goto cv
	}
	iB = iy - iz
cw:
	if iB != 0 {
		goto d
	}
	pp = 1
	*(*uint8)(unsafe.Add(a, uint32(o)+228)) = uint8(pp)
	m.StepsLeft = b - 1
	pq = Fn17653(m, bN, E+-4, 0)
	a = m.M
	b = m.StepsLeft
	pr = m.ExcPending
	if pr != 0 {
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(o)+229)) = uint8(pq)
	goto s
cv:
	dB = 1
	iA = ix - dB
	if iA != 0 {
		dz = dz + dB
		dA = dA + dB
		ix = iA
		goto cu
	}
	iB = 0
	goto cw
cs:
	dE = 1
	iF = iC - dE
	if iF != 0 {
		dC = dC + dE
		dD = dD + dE
		iC = iF
		goto cr
	}
	iG = 0
	goto ct
co:
	dH = 1
	iK = iH - dH
	if iK != 0 {
		dF = dF + dH
		dG = dG + dH
		iH = iK
		goto cn
	}
	iL = 0
	goto cp
cq:
	*(*uint8)(unsafe.Add(a, uint32(o)+232)) = uint8(iM)
	goto s
b5:
	dL = 1
	iQ = iN - dL
	if iQ != 0 {
		dJ = dJ + dL
		dK = dK + dL
		iN = iQ
		goto b4
	}
	iR = 0
	goto b6
bc:
	m.StepsLeft = b - 1
	iV = Fn17666(m, dN)
	a = m.M
	b = m.StepsLeft
	if iV != 0 {
		iW = iV
		goto be
	}
	*(*int32)(unsafe.Add(a, _consts[180])) = 48
	dO = 0
	goto K
bd:
	*(*int32)(unsafe.Add(a, _consts[180])) = 68
	dO = 0
	goto K
bf:
	pH = 0
	*(*uint8)(unsafe.Add(a, uint32(I))) = uint8(pH)
	goto bg
bh:
	base.MemoryCopy(m, dR, I, dQ)
	goto bi
bj:
	pM = *(*int32)(unsafe.Add(a, _consts[188]))
	base.MemoryCopy(m, iY, pM, iZ)
	goto bk
cx:
	pT = 13430956
	pU = 1
	*(*uint8)(unsafe.Add(a, _consts[198])) = uint8(pU)
	*(*int32)(unsafe.Add(a, _consts[199])) = 1721
	*(*int32)(unsafe.Add(a, _consts[200])) = 104
	*(*int32)(unsafe.Add(a, _consts[201])) = 0
	*(*int64)(unsafe.Add(a, _consts[202])) = 0
	dS = 0
	*(*int32)(unsafe.Add(a, _consts[203])) = dS
	*(*int32)(unsafe.Add(a, _consts[204])) = dS
	*(*int32)(unsafe.Add(a, _consts[205])) = dS
	pV = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, _consts[206])) = pV
	pW = *(*int32)(unsafe.Add(a, uint32(k)+4))
	*(*int32)(unsafe.Add(a, _consts[207])) = pW
	pX = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, _consts[208])) = pX
	pY = *(*int32)(unsafe.Add(a, uint32(k)+32))
	*(*int32)(unsafe.Add(a, _consts[209])) = pY
	pZ = *(*int32)(unsafe.Add(a, uint32(k)+16))
	*(*int32)(unsafe.Add(a, _consts[210])) = pZ
	p0 = *(*int32)(unsafe.Add(a, uint32(k)+20))
	*(*int32)(unsafe.Add(a, _consts[211])) = p0
	p1 = *(*int32)(unsafe.Add(a, uint32(k)+24))
	*(*int32)(unsafe.Add(a, _consts[212])) = p1
	p2 = *(*int32)(unsafe.Add(a, uint32(k)+28))
	*(*int32)(unsafe.Add(a, _consts[213])) = p2
	p3 = *(*int32)(unsafe.Add(a, uint32(k)+36))
	*(*int32)(unsafe.Add(a, _consts[214])) = p3
	i4 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if i4 != 0 {
		goto cy
	}
	i5 = 2745
cz:
	*(*int32)(unsafe.Add(a, _consts[215])) = i5
	*(*int32)(unsafe.Add(a, _consts[216])) = 1719
	*(*int32)(unsafe.Add(a, _consts[217])) = 1720
	*(*int32)(unsafe.Add(a, _consts[218])) = 2746
	*(*int32)(unsafe.Add(a, _consts[219])) = 2747
	p4 = *(*int32)(unsafe.Add(a, uint32(k)+40))
	*(*int32)(unsafe.Add(a, _consts[220])) = p4
	p5 = *(*int32)(unsafe.Add(a, uint32(k)+44))
	*(*int32)(unsafe.Add(a, _consts[221])) = p5
	p6 = *(*int32)(unsafe.Add(a, uint32(k)+48))
	*(*int32)(unsafe.Add(a, _consts[222])) = p6
	ad = 0
	*(*int32)(unsafe.Add(a, _consts[223])) = ad
	*(*int32)(unsafe.Add(a, _consts[224])) = ad
	*(*int32)(unsafe.Add(a, _consts[225])) = ad
	*(*int32)(unsafe.Add(a, _consts[226])) = 10597568
	i6 = 1
	*(*uint8)(unsafe.Add(a, _consts[227])) = uint8(i6)
	*(*int32)(unsafe.Add(a, _consts[228])) = 10611520
	i7 = 8965211
	m.StepsLeft = b - 1
	p7 = Fn17670(m, i7)
	a = m.M
	b = m.StepsLeft
	dT = p7 + i6
	m.StepsLeft = b - 1
	dU = Fn17681(m, dT)
	a = m.M
	b = m.StepsLeft
	if base.B2i32(dU == ad)|base.B2i32(dT == ad) == ad {
		goto cA
	}
cB:
	*(*int32)(unsafe.Add(a, _consts[229])) = 50
	*(*int32)(unsafe.Add(a, _consts[230])) = dU
	bQ = 44
	m.StepsLeft = b - 1
	i8 = Fn17681(m, bQ)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[231])) = i8
	m.StepsLeft = b - 1
	p8 = Fn17681(m, bQ)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[232])) = p8
	m.StepsLeft = b - 1
	p9 = Fn17681(m, bQ)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[233])) = p9
	m.StepsLeft = b - 1
	qa = Fn17681(m, bQ)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[234])) = qa
	m.StepsLeft = b - 1
	Fn4509(m, i8, 1024, 157, 1)
	a = m.M
	b = m.StepsLeft
	qb = m.ExcPending
	if qb != 0 {
		goto a
	}
	qc = *(*int32)(unsafe.Add(a, _consts[232]))
	m.StepsLeft = b - 1
	Fn4509(m, qc, 64, 2748, 1)
	a = m.M
	b = m.StepsLeft
	qd = m.ExcPending
	if qd != 0 {
		goto a
	}
	qe = *(*int32)(unsafe.Add(a, _consts[233]))
	m.StepsLeft = b - 1
	Fn4509(m, qe, 8, 2749, 1)
	a = m.M
	b = m.StepsLeft
	qf = m.ExcPending
	if qf != 0 {
		goto a
	}
	qg = *(*int32)(unsafe.Add(a, _consts[234]))
	m.StepsLeft = b - 1
	Fn4509(m, qg, 128, 2750, 1)
	a = m.M
	b = m.StepsLeft
	qh = m.ExcPending
	if qh != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4509(m, 13340920, 32, 2751, 1)
	a = m.M
	b = m.StepsLeft
	qi = m.ExcPending
	if qi != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4509(m, 13338388, 64, 5, 1)
	a = m.M
	b = m.StepsLeft
	qj = m.ExcPending
	if qj != 0 {
		goto a
	}
	bR = 1
	*(*int32)(unsafe.Add(a, _consts[235])) = bR
	x = 0
	base.MemoryFill(m, int32(13346672), x, int32(64))
	base.MemoryFill(m, int32(13340780), x, int32(140))
	*(*int32)(unsafe.Add(a, _consts[236])) = x
	*(*int32)(unsafe.Add(a, _consts[237])) = 4
	*(*uint8)(unsafe.Add(a, _consts[238])) = uint8(bR)
	*(*int32)(unsafe.Add(a, _consts[239])) = x
	*(*int64)(unsafe.Add(a, _consts[240])) = 0
	*(*int32)(unsafe.Add(a, _consts[241])) = x
	*(*uint8)(unsafe.Add(a, _consts[242])) = uint8(x)
	*(*int32)(unsafe.Add(a, _consts[243])) = 30711
	qk = *(*int32)(unsafe.Add(a, _consts[244]))
	*(*int32)(unsafe.Add(a, _consts[245])) = qk<<2 - bR
	ql = m.G0
	ay = ql - 16
	m.G0 = ay
	*(*int32)(unsafe.Add(a, _consts[246])) = 2761
	*(*int32)(unsafe.Add(a, _consts[247])) = 2762
	*(*int32)(unsafe.Add(a, _consts[248])) = 2763
	*(*int32)(unsafe.Add(a, _consts[249])) = x
	*(*int32)(unsafe.Add(a, _consts[250])) = x
	m.StepsLeft = b - 1
	Fn4509(m, 13432296, 1024, 2764, bR)
	a = m.M
	b = m.StepsLeft
	qm = m.ExcPending
	if qm != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4521(m, 13432296)
	a = m.M
	b = m.StepsLeft
	qn = m.ExcPending
	if qn != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[251])) = 2765
	*(*int32)(unsafe.Add(a, _consts[252])) = 2766
	*(*int32)(unsafe.Add(a, _consts[253])) = 2767
	m.StepsLeft = b - 1
	dV = Fn4497(m, 8986334, 0, 1)
	a = m.M
	b = m.StepsLeft
	qo = m.ExcPending
	if qo != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[249])) = dV
	qp = *(*int32)(unsafe.Add(a, uint32(dV)+4))
	*(*int32)(unsafe.Add(a, uint32(dV)+4)) = qp | 512
	qq = 0
	*(*uint8)(unsafe.Add(a, uint32(ay)+15)) = uint8(qq)
	az = x
	dW = 13432352
cC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if az == 256 {
		goto cD
	}
	*(*uint8)(unsafe.Add(a, uint32(ay)+14)) = uint8(az)
	i9 = 1
	m.StepsLeft = b - 1
	dX = Fn4497(m, ay+14, i9, i9)
	a = m.M
	b = m.StepsLeft
	qt = m.ExcPending
	if qt != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(dW))) = dX
	if uint32(az) <= 127 {
		goto cE
	}
cF:
	az = az + 1
	dW = dW + 4
	goto cC
bl:
	*(*int32)(unsafe.Add(a, _consts[180])) = i1
	i3 = -1
	goto bm
bn:
	m.G0 = ax + 16
	goto cx
cy:
	i5 = i4
	goto cz
cA:
	base.MemoryCopy(m, dU, i7, dT)
	goto cB
cG:
	ae = 0
cH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ae != 384 {
		goto cI
	}
	m.G0 = ay + 16
	*(*int64)(unsafe.Add(a, _consts[254])) = 576465141760000000
	jc = *(*int32)(unsafe.Add(a, _consts[250]))
	qC = *(*int32)(unsafe.Add(a, uint32(jc)+36))
	*(*int32)(unsafe.Add(a, _consts[255])) = qC
	qD = *(*int32)(unsafe.Add(a, uint32(jc)+92))
	*(*int32)(unsafe.Add(a, _consts[256])) = qD
	m.StepsLeft = b - 1
	qE = Fn748(m, 12208544)
	a = m.M
	b = m.StepsLeft
	qF = m.ExcPending
	if qF != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[257])) = qE
	jd = 1
	m.StepsLeft = b - 1
	qG = Fn401(m, 8797155, 7, jd, jd, 0)
	a = m.M
	b = m.StepsLeft
	qH = m.ExcPending
	if qH != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	qI = Fn401(m, 8813015, 9, 2, 1, 0)
	a = m.M
	b = m.StepsLeft
	qJ = m.ExcPending
	if qJ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	qK = Fn401(m, 8816006, 7, 4, 1, 0)
	a = m.M
	b = m.StepsLeft
	qL = m.ExcPending
	if qL != 0 {
		goto a
	}
	je = 8
	m.StepsLeft = b - 1
	qM = Fn401(m, 8819760, je, je, 1, 0)
	a = m.M
	b = m.StepsLeft
	qN = m.ExcPending
	if qN != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	qO = Fn401(m, 8797114, 12, 16, 1, 0)
	a = m.M
	b = m.StepsLeft
	qP = m.ExcPending
	if qP != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	qQ = Fn401(m, 8812976, 14, 32, 1, 0)
	a = m.M
	b = m.StepsLeft
	qR = m.ExcPending
	if qR != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	qS = Fn401(m, 8797127, 15, 64, 1, 0)
	a = m.M
	b = m.StepsLeft
	qT = m.ExcPending
	if qT != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	qU = Fn401(m, 8812991, 17, 128, 1, 0)
	a = m.M
	b = m.StepsLeft
	qV = m.ExcPending
	if qV != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	qW = Fn401(m, 8796925, 12, 256, 1, 0)
	a = m.M
	b = m.StepsLeft
	qX = m.ExcPending
	if qX != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	qY = Fn401(m, 8812949, 14, 512, 1, 0)
	a = m.M
	b = m.StepsLeft
	qZ = m.ExcPending
	if qZ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	q0 = Fn401(m, 8819735, 13, 1024, 1, 0)
	a = m.M
	b = m.StepsLeft
	q1 = m.ExcPending
	if q1 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	jf = Fn401(m, 8783298, 8, 2048, 5, 0)
	a = m.M
	b = m.StepsLeft
	q2 = m.ExcPending
	if q2 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	q3 = Fn401(m, 8797143, 19, 4096, 1, 0)
	a = m.M
	b = m.StepsLeft
	q4 = m.ExcPending
	if q4 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	q5 = Fn401(m, 8822394, 12, 8192, 1, 0)
	a = m.M
	b = m.StepsLeft
	q6 = m.ExcPending
	if q6 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	q7 = Fn401(m, 8822376, 17, 16384, 1, 0)
	a = m.M
	b = m.StepsLeft
	q8 = m.ExcPending
	if q8 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	q9 = Fn401(m, 8807307, 5, 30719, 1, 0)
	a = m.M
	b = m.StepsLeft
	ra = m.ExcPending
	if ra != 0 {
		goto a
	}
	jg = 1
	m.StepsLeft = b - 1
	rb = Fn401(m, 8783492, 30, jg, jg, 0)
	a = m.M
	b = m.StepsLeft
	rc = m.ExcPending
	if rc != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	rd = Fn401(m, 8793377, 27, 2, 1, 0)
	a = m.M
	b = m.StepsLeft
	re = m.ExcPending
	if re != 0 {
		goto a
	}
	jh = 0
	m.StepsLeft = b - 1
	Fn402(m, 8819094, 16, jh, jh)
	a = m.M
	b = m.StepsLeft
	rf = m.ExcPending
	if rf != 0 {
		goto a
	}
	ji = 0
	m.StepsLeft = b - 1
	Fn402(m, 8821125, 16, ji, ji)
	a = m.M
	b = m.StepsLeft
	rg = m.ExcPending
	if rg != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	rh = Fn403(m, 8820871, 12, 8807333, 1, 0)
	a = m.M
	b = m.StepsLeft
	ri = m.ExcPending
	if ri != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn402(m, 8815173, 4, 1, 0)
	a = m.M
	b = m.StepsLeft
	rj = m.ExcPending
	if rj != 0 {
		goto a
	}
	jj = 0
	m.StepsLeft = b - 1
	Fn402(m, 8816156, 5, jj, jj)
	a = m.M
	b = m.StepsLeft
	rk = m.ExcPending
	if rk != 0 {
		goto a
	}
	rl = m.G0
	af = rl - 32
	m.G0 = af
	dY = 1
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = dY
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = dY
	rm = *(*int32)(unsafe.Add(a, _consts[251]))
	m.StepsLeft = b - 1
	rn = m.T0[rm].(func(*base.Module, int32, int32, int32) int32)(m, 8807104, 4, dY)
	a = m.M
	b = m.StepsLeft
	ro = m.ExcPending
	if ro != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(af)+16)) = rn
	m.StepsLeft = b - 1
	rp = Fn404(m, af)
	a = m.M
	b = m.StepsLeft
	rq = m.ExcPending
	if rq != 0 {
		goto a
	}
	m.G0 = af + 32
	rr = *(*int32)(unsafe.Add(a, _consts[250]))
	rs = *(*int32)(unsafe.Add(a, uint32(rr)+336))
	rt = *(*int32)(unsafe.Add(a, uint32(jf)+12))
	jk = 0
	m.StepsLeft = b - 1
	ag = Fn250(m, jf+24, rs, 2, base.B2i32(rt&-256 != 2147483392), jk, jk)
	a = m.M
	b = m.StepsLeft
	ru = m.ExcPending
	if ru != 0 {
		goto a
	}
	jl = *(*int32)(unsafe.Add(a, _consts[250]))
	jm = *(*int32)(unsafe.Add(a, uint32(jl)+372))
	*(*int32)(unsafe.Add(a, uint32(ag)+40)) = jm
	rv = *(*int32)(unsafe.Add(a, uint32(jm)+4))
	if rv&64 != 0 {
		goto cJ
	}
	jn = 262
cK:
	*(*int32)(unsafe.Add(a, uint32(ag)+48)) = jn
	rw = *(*int32)(unsafe.Add(a, uint32(jl)+340))
	*(*int32)(unsafe.Add(a, uint32(ag)+32)) = rw
	m.StepsLeft = b - 1
	J = Fn4934(m, 48)
	a = m.M
	b = m.StepsLeft
	rx = m.ExcPending
	if rx != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(J)+8)) = 115964116992
	*(*int64)(unsafe.Add(a, uint32(J))) = 644245094401
	ry = 0
	*(*uint8)(unsafe.Add(a, uint32(J)+43)) = uint8(ry)
	Cl = *(*int64)(unsafe.Add(a, _consts[258]))
	*(*int64)(unsafe.Add(a, uint32(J)+16)) = Cl
	Cm = *(*int64)(unsafe.Add(a, _consts[259]))
	*(*int64)(unsafe.Add(a, uint32(J)+24)) = Cm
	Cn = *(*int64)(unsafe.Add(a, _consts[260]))
	*(*int64)(unsafe.Add(a, uint32(J)+32)) = Cn
	rz = *(*int32)(unsafe.Add(a, _consts[261]))
	*(*int32)(unsafe.Add(a, uint32(J)+39)) = rz
	*(*int32)(unsafe.Add(a, uint32(ag)+64)) = J
	*(*int32)(unsafe.Add(a, uint32(ag)+72)) = 262
	rA = *(*int32)(unsafe.Add(a, _consts[250]))
	rB = *(*int32)(unsafe.Add(a, uint32(rA)+112))
	*(*int32)(unsafe.Add(a, uint32(ag)+56)) = rB
	rC = *(*int32)(unsafe.Add(a, _consts[234]))
	m.StepsLeft = b - 1
	jo = Fn4506(m, rC, 8815173, 4)
	a = m.M
	b = m.StepsLeft
	if jo != 0 {
		goto cL
	}
	jp = 0
cM:
	*(*int32)(unsafe.Add(a, _consts[262])) = jp
	rE = *(*int32)(unsafe.Add(a, _consts[234]))
	m.StepsLeft = b - 1
	jq = Fn4506(m, rE, 8816156, 5)
	a = m.M
	b = m.StepsLeft
	if jq != 0 {
		goto cN
	}
	jr = 0
cO:
	*(*int32)(unsafe.Add(a, _consts[263])) = jr
	rG = *(*int32)(unsafe.Add(a, _consts[234]))
	m.StepsLeft = b - 1
	js = Fn4506(m, rG, 8807104, 4)
	a = m.M
	b = m.StepsLeft
	if js != 0 {
		goto cP
	}
	jt = 0
cQ:
	*(*int32)(unsafe.Add(a, _consts[264])) = jt
	rI = *(*int32)(unsafe.Add(a, _consts[251]))
	m.StepsLeft = b - 1
	rJ = m.T0[rI].(func(*base.Module, int32, int32, int32) int32)(m, 8793154, 7, 1)
	a = m.M
	b = m.StepsLeft
	rK = m.ExcPending
	if rK != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4776(m, rJ, 1, 2752)
	a = m.M
	b = m.StepsLeft
	rL = m.ExcPending
	if rL != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4509(m, 13434588, 8, 2, 1)
	a = m.M
	b = m.StepsLeft
	rM = m.ExcPending
	if rM != 0 {
		goto a
	}
	ju = 13434816
	jv = 0
	base.MemoryFill(m, ju, jv, int32(84))
	rN = 149
	*(*uint8)(unsafe.Add(a, _consts[265])) = uint8(rN)
	jw = int32(*(*uint8)(unsafe.Add(a, _consts[265])))
	rO = int32(*(*uint8)(unsafe.Add(a, uint32(jw)+uint32(_consts[266]))))
	jx = *(*int32)(unsafe.Add(a, _consts[228]))
	rP = int32(*(*uint8)(unsafe.Add(a, uint32(jx+jw<<2)+2)))
	if rP&128 == jv {
		goto P
	}
	rQ = int32(*(*uint8)(unsafe.Add(a, _consts[267])))
	rR = int32(*(*uint8)(unsafe.Add(a, _consts[268])))
	if uint32(rR) <= uint32(rQ) {
		goto P
	}
	rS = int32(*(*uint8)(unsafe.Add(a, _consts[268])))
	rT = int32(*(*uint8)(unsafe.Add(a, _consts[267])))
	*(*uint8)(unsafe.Add(a, _consts[268])) = uint8(rT)
	*(*uint8)(unsafe.Add(a, _consts[267])) = uint8(rS)
	Co = *(*int64)(unsafe.Add(a, _consts[269]))
	*(*int64)(unsafe.Add(a, _consts[269])) = base.I64_rotl(Co, int64(32))
P:
	rU = *(*int32)(unsafe.Add(a, _consts[226]))
	jy = 2
	rV = *(*int32)(unsafe.Add(a, uint32(jx+rO<<(uint(jy)%32))))
	m.StepsLeft = b - 1
	rW = Fn4353(m, rV, ju)
	a = m.M
	b = m.StepsLeft
	rX = *(*int32)(unsafe.Add(a, uint32(rU+rW<<(uint(jy)%32))))
	*(*int32)(unsafe.Add(a, _consts[270])) = rX
	rY = 149
	*(*uint8)(unsafe.Add(a, _consts[271])) = uint8(rY)
	rZ = 13434844
	jz = int32(*(*uint8)(unsafe.Add(a, _consts[271])))
	r0 = int32(*(*uint8)(unsafe.Add(a, uint32(jz)+uint32(_consts[266]))))
	jA = *(*int32)(unsafe.Add(a, _consts[228]))
	r1 = int32(*(*uint8)(unsafe.Add(a, uint32(jA+jz<<2)+2)))
	if r1&128 == 0 {
		goto Q
	}
	r2 = int32(*(*uint8)(unsafe.Add(a, _consts[272])))
	r3 = int32(*(*uint8)(unsafe.Add(a, _consts[273])))
	if uint32(r3) <= uint32(r2) {
		goto Q
	}
	r4 = int32(*(*uint8)(unsafe.Add(a, _consts[273])))
	r5 = int32(*(*uint8)(unsafe.Add(a, _consts[272])))
	*(*uint8)(unsafe.Add(a, _consts[273])) = uint8(r5)
	*(*uint8)(unsafe.Add(a, _consts[272])) = uint8(r4)
	Cp = *(*int64)(unsafe.Add(a, _consts[274]))
	*(*int64)(unsafe.Add(a, _consts[274])) = base.I64_rotl(Cp, int64(32))
Q:
	r6 = *(*int32)(unsafe.Add(a, _consts[226]))
	jB = 2
	r7 = *(*int32)(unsafe.Add(a, uint32(jA+r0<<(uint(jB)%32))))
	m.StepsLeft = b - 1
	r8 = Fn4353(m, r7, rZ)
	a = m.M
	b = m.StepsLeft
	r9 = *(*int32)(unsafe.Add(a, uint32(r6+r8<<(uint(jB)%32))))
	*(*int32)(unsafe.Add(a, _consts[275])) = r9
	sa = 149
	*(*uint8)(unsafe.Add(a, _consts[276])) = uint8(sa)
	sb = 13434872
	jC = int32(*(*uint8)(unsafe.Add(a, _consts[276])))
	sc = int32(*(*uint8)(unsafe.Add(a, uint32(jC)+uint32(_consts[266]))))
	jD = *(*int32)(unsafe.Add(a, _consts[228]))
	sd = int32(*(*uint8)(unsafe.Add(a, uint32(jD+jC<<2)+2)))
	if sd&128 == 0 {
		goto R
	}
	se = int32(*(*uint8)(unsafe.Add(a, _consts[277])))
	sf = int32(*(*uint8)(unsafe.Add(a, _consts[278])))
	if uint32(sf) <= uint32(se) {
		goto R
	}
	sg = int32(*(*uint8)(unsafe.Add(a, _consts[278])))
	sh = int32(*(*uint8)(unsafe.Add(a, _consts[277])))
	*(*uint8)(unsafe.Add(a, _consts[278])) = uint8(sh)
	*(*uint8)(unsafe.Add(a, _consts[277])) = uint8(sg)
	Cq = *(*int64)(unsafe.Add(a, _consts[279]))
	*(*int64)(unsafe.Add(a, _consts[279])) = base.I64_rotl(Cq, int64(32))
R:
	si = *(*int32)(unsafe.Add(a, _consts[226]))
	jE = 2
	sj = *(*int32)(unsafe.Add(a, uint32(jD+sc<<(uint(jE)%32))))
	m.StepsLeft = b - 1
	sk = Fn4353(m, sj, sb)
	a = m.M
	b = m.StepsLeft
	sl = *(*int32)(unsafe.Add(a, uint32(si+sk<<(uint(jE)%32))))
	*(*int32)(unsafe.Add(a, _consts[280])) = sl
	sm = 13435300
	jF = 0
	*(*int32)(unsafe.Add(a, _consts[281])) = jF
	gY = 0
	*(*int64)(unsafe.Add(a, _consts[282])) = gY
	*(*int64)(unsafe.Add(a, _consts[283])) = gY
	sn = 13435276
	*(*int64)(unsafe.Add(a, _consts[284])) = gY
	so = 158
	*(*uint8)(unsafe.Add(a, _consts[281])) = uint8(so)
	jG = int32(*(*uint8)(unsafe.Add(a, _consts[281])))
	sp = int32(*(*uint8)(unsafe.Add(a, uint32(jG)+uint32(_consts[266]))))
	jH = *(*int32)(unsafe.Add(a, _consts[228]))
	sq = int32(*(*uint8)(unsafe.Add(a, uint32(jH+jG<<2)+2)))
	if sq&128 == jF {
		goto S
	}
	sr = int32(*(*uint8)(unsafe.Add(a, _consts[285])))
	ss = int32(*(*uint8)(unsafe.Add(a, _consts[286])))
	if uint32(ss) <= uint32(sr) {
		goto S
	}
	st = int32(*(*uint8)(unsafe.Add(a, _consts[286])))
	su = int32(*(*uint8)(unsafe.Add(a, _consts[285])))
	*(*uint8)(unsafe.Add(a, _consts[286])) = uint8(su)
	*(*uint8)(unsafe.Add(a, _consts[285])) = uint8(st)
	Cr = *(*int64)(unsafe.Add(a, _consts[287]))
	*(*int64)(unsafe.Add(a, _consts[287])) = base.I64_rotl(Cr, int64(32))
S:
	sv = *(*int32)(unsafe.Add(a, _consts[226]))
	jI = 2
	sw = *(*int32)(unsafe.Add(a, uint32(jH+sp<<(uint(jI)%32))))
	m.StepsLeft = b - 1
	sx = Fn4353(m, sw, sn)
	a = m.M
	b = m.StepsLeft
	sy = *(*int32)(unsafe.Add(a, uint32(sv+sx<<(uint(jI)%32))))
	*(*int32)(unsafe.Add(a, _consts[284])) = sy
	m.StepsLeft = b - 1
	dZ = Fn17681(m, 44)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, _consts[288])) = 0
	*(*int32)(unsafe.Add(a, _consts[289])) = dZ
	*(*int32)(unsafe.Add(a, _consts[290])) = dZ
	m.StepsLeft = b - 1
	Fn4509(m, dZ, 128, 151, 1)
	a = m.M
	b = m.StepsLeft
	sz = m.ExcPending
	if sz != 0 {
		goto a
	}
	sA = *(*int32)(unsafe.Add(a, _consts[291]))
	if sA != -1 {
		goto T
	}
	sB = *(*int32)(unsafe.Add(a, _consts[205]))
	if sB <= 5 {
		goto cR
	}
	d1 = -1
cS:
	*(*int32)(unsafe.Add(a, _consts[291])) = d1
	if d1 < 0 {
		goto T
	}
	m.StepsLeft = b - 1
	Fn4509(m, 13432136, 519, 0, 1)
	a = m.M
	b = m.StepsLeft
	sG = m.ExcPending
	if sG != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4447(m, 10612752, 1)
	a = m.M
	b = m.StepsLeft
	sH = m.ExcPending
	if sH != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4447(m, 10612768, 518)
	a = m.M
	b = m.StepsLeft
	sI = m.ExcPending
	if sI != 0 {
		goto a
	}
T:
	jM = 1
	m.StepsLeft = b - 1
	Fn750(m, 13339632, 8989648, jM, jM)
	a = m.M
	b = m.StepsLeft
	sJ = m.ExcPending
	if sJ != 0 {
		goto a
	}
	d2 = 13339664
	aA = 0
cT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aA == 32 {
		goto cU
	}
	m.StepsLeft = b - 1
	Fn750(m, d2, aA+8989664, base.B2i32(aA == 0), 1)
	a = m.M
	b = m.StepsLeft
	sL = m.ExcPending
	if sL != 0 {
		goto a
	}
	d2 = d2 + 20
	aA = aA + 16
	goto cT
cD:
	m.StepsLeft = b - 1
	qr = Fn4934(m, 384)
	a = m.M
	b = m.StepsLeft
	qs = m.ExcPending
	if qs != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[250])) = qr
	goto cG
cE:
	qu = *(*int32)(unsafe.Add(a, uint32(dX)+4))
	*(*int32)(unsafe.Add(a, uint32(dX)+4)) = qu | 512
	goto cF
cI:
	ja = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[292])))
	m.StepsLeft = b - 1
	qv = Fn17670(m, ja)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	qw = Fn4497(m, ja, qv, 1)
	a = m.M
	b = m.StepsLeft
	qx = m.ExcPending
	if qx != 0 {
		goto a
	}
	qy = 13432292
	qz = *(*int32)(unsafe.Add(a, _consts[250]))
	*(*int32)(unsafe.Add(a, uint32(qz+ae))) = qw
	qA = *(*int32)(unsafe.Add(a, _consts[250]))
	jb = *(*int32)(unsafe.Add(a, uint32(qA+ae)))
	qB = *(*int32)(unsafe.Add(a, uint32(jb)+4))
	*(*int32)(unsafe.Add(a, uint32(jb)+4)) = qB | 512
	ae = ae + 4
	goto cH
cJ:
	jn = 6
	goto cK
cL:
	rD = *(*int32)(unsafe.Add(a, uint32(jo)))
	jp = rD
	goto cM
cN:
	rF = *(*int32)(unsafe.Add(a, uint32(jq)))
	jr = rF
	goto cO
cP:
	rH = *(*int32)(unsafe.Add(a, uint32(js)))
	jt = rH
	goto cQ
cR:
	jJ = 8525693
	jK = 8675224
	sC = int32(*(*uint8)(unsafe.Add(a, _consts[293])))
	if sC != 0 {
		goto cV
	}
	d0 = 13430748
	m.StepsLeft = b - 1
	sD = Fn17670(m, jJ)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn3177(m, d0, jJ, sD)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	sE = Fn17670(m, jK)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn3177(m, d0, jK, sE)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn3177(m, d0, 13430984, 4)
	a = m.M
	b = m.StepsLeft
cV:
	sF = 13430984
	jL = *(*int32)(unsafe.Add(a, _consts[205]))
	*(*int32)(unsafe.Add(a, _consts[205])) = jL + 1
	d1 = jL
	goto cS
cW:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[114]))) = h
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[113]))) = d
	*(*int32)(unsafe.Add(a, _consts[294])) = 11260
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[114]))) = h
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[113]))) = d
	jN = 0
	m.StepsLeft = b - 1
	sM = Fn17575(m, jN, 8853240)
	a = m.M
	b = m.StepsLeft
	if sM == jN {
		goto cX
	}
cY:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[114]))) = h
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[113]))) = d
	jO = *(*int32)(unsafe.Add(a, _consts[295]))
	if jO != 0 {
		goto cZ
	}
	jP = 30233424
	*(*int32)(unsafe.Add(a, _consts[295])) = jP
	jQ = jP
c0:
	sO = *(*int32)(unsafe.Add(a, uint32(jQ)))
	if sO != 0 {
		goto c1
	}
	sT = 0
	*(*uint8)(unsafe.Add(a, _consts[296])) = uint8(sT)
c2:
	sU = 1
	*(*uint8)(unsafe.Add(a, _consts[297])) = uint8(sU)
U:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[114]))) = h
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[113]))) = d
	d7 = 0
	m.StepsLeft = b - 1
	sV = Fn92(m, d7, d7, 8527034, d7)
	a = m.M
	b = m.StepsLeft
	sW = m.ExcPending
	if sW != 0 {
		goto a
	}
	d8 = 0
	*(*int32)(unsafe.Add(a, _consts[298])) = sV
	sX = *(*int32)(unsafe.Add(a, _consts[299]))
	if sX == d8 {
		en = d8
		e = h
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[114]))) = h
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[113]))) = d
	m.StepsLeft = b - 1
	S = Fn4934(m, 4096)
	a = m.M
	b = m.StepsLeft
	sY = m.ExcPending
	if sY != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[113]))) = d
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[114]))) = h
	jR = *(*int32)(unsafe.Add(a, _consts[299]))
	jS = 47
	m.StepsLeft = b - 1
	jT = Fn17662(m, jR, jS)
	a = m.M
	b = m.StepsLeft
	sZ = int32(*(*uint8)(unsafe.Add(a, uint32(jT))))
	if sZ == jS {
		goto c3
	}
	jU = 0
c4:
	if jU == 0 {
		goto c5
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[114]))) = h
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[113]))) = d
	m.StepsLeft = b - 1
	tq = Fn1424(m, jR, S)
	a = m.M
	b = m.StepsLeft
	tr = m.ExcPending
	if tr != 0 {
		goto a
	}
	if tq == 0 {
		bY = h
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[114]))) = h
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[113]))) = d
	ts = m.G0
	el = ts - 16
	m.G0 = el
	m.StepsLeft = b - 1
	em = Fn17512(m, S, el+12, 30233116, 30233120, 1)
	a = m.M
	b = m.StepsLeft
	kb = -1
	if em == kb {
		goto c6
	}
	tt = *(*int32)(unsafe.Add(a, _consts[300]))
	tu = m.G0
	aH = tu - 96
	m.G0 = aH
	m.StepsLeft = b - 1
	kc = Fn17503(m, em, 1, tt, aH+32)
	a = m.M
	b = m.StepsLeft
	if kc != 0 {
		goto c7
	}
	m.StepsLeft = b - 1
	kd = Fn17499(m, em, aH+8)
	a = m.M
	b = m.StepsLeft
	if kd != 0 {
		goto c8
	}
	oh = base.I64_extend_i32_u(int32(0)) | 0
	Ct = *(*int64)(unsafe.Add(a, uint32(aH)+24))
	if oh&Ct == oh {
		ke = 0
		goto c9
	}
	*(*int32)(unsafe.Add(a, _consts[180])) = 2
W:
	ke = -1
c9:
	m.G0 = aH + 96
	kf = ke
da:
	m.G0 = el + 16
	if kf == 0 {
		kg = h
		goto X
	}
	bY = h
t:
	m.StepsLeft = b - 1
	Fn17682(m, S)
	a = m.M
	b = m.StepsLeft
	en = d8
	e = bY
V:
	*(*int32)(unsafe.Add(a, _consts[301])) = en
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[113]))) = d
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[114]))) = e
	m.StepsLeft = b - 1
	tv = Fn403(m, 8803169, 11, 8885622, 1, 0)
	a = m.M
	b = m.StepsLeft
	tw = m.ExcPending
	if tw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[114]))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[113]))) = d
	m.StepsLeft = b - 1
	tx = Fn401(m, 8803114, 17, 8, 1, 0)
	a = m.M
	b = m.StepsLeft
	ty = m.ExcPending
	if ty != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[114]))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[113]))) = d
	m.StepsLeft = b - 1
	tz = Fn401(m, 8803079, 17, 6, 1, 0)
	a = m.M
	b = m.StepsLeft
	tA = m.ExcPending
	if tA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[114]))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[113]))) = d
	kh = 1
	m.StepsLeft = b - 1
	tB = Fn401(m, 8803220, 19, kh, kh, 0)
	a = m.M
	b = m.StepsLeft
	tC = m.ExcPending
	if tC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[114]))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[113]))) = d
	m.StepsLeft = b - 1
	tD = Fn403(m, 8803340, 17, 8986334, 1, 0)
	a = m.M
	b = m.StepsLeft
	tE = m.ExcPending
	if tE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[114]))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[113]))) = d
	m.StepsLeft = b - 1
	tF = Fn401(m, 8821330, 14, 80601, 1, 0)
	a = m.M
	b = m.StepsLeft
	tG = m.ExcPending
	if tG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[114]))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[113]))) = d
	m.StepsLeft = b - 1
	tH = Fn403(m, 8815899, 14, 12184800, 1, 0)
	a = m.M
	b = m.StepsLeft
	tI = m.ExcPending
	if tI != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[114]))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[113]))) = d
	ki = 0
	m.StepsLeft = b - 1
	Fn402(m, 8791036, 7, ki, ki)
	a = m.M
	b = m.StepsLeft
	tJ = m.ExcPending
	if tJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[114]))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[113]))) = d
	kj = 0
	m.StepsLeft = b - 1
	Fn402(m, 8811708, 9, kj, kj)
	a = m.M
	b = m.StepsLeft
	tK = m.ExcPending
	if tK != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[114]))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[113]))) = d
	m.StepsLeft = b - 1
	tL = Fn403(m, 8792532, 6, 8575282, 1, 0)
	a = m.M
	b = m.StepsLeft
	tM = m.ExcPending
	if tM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[114]))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[113]))) = d
	m.StepsLeft = b - 1
	tN = Fn403(m, 8775790, 13, 8553154, 1, 0)
	a = m.M
	b = m.StepsLeft
	tO = m.ExcPending
	if tO != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[114]))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[113]))) = d
	m.StepsLeft = b - 1
	tP = Fn403(m, 8810359, 20, 8848487, 1, 0)
	a = m.M
	b = m.StepsLeft
	tQ = m.ExcPending
	if tQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[114]))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[113]))) = d
	m.StepsLeft = b - 1
	tR = Fn403(m, 8797477, 16, 8986334, 1, 0)
	a = m.M
	b = m.StepsLeft
	tS = m.ExcPending
	if tS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[114]))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[113]))) = d
	m.StepsLeft = b - 1
	tT = Fn403(m, 8797398, 18, 8877176, 1, 0)
	a = m.M
	b = m.StepsLeft
	tU = m.ExcPending
	if tU != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[114]))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[113]))) = d
	m.StepsLeft = b - 1
	tV = Fn403(m, 8797417, 17, 8877176, 1, 0)
	a = m.M
	b = m.StepsLeft
	tW = m.ExcPending
	if tW != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[114]))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[113]))) = d
	m.StepsLeft = b - 1
	tX = Fn403(m, 8778289, 10, 8602408, 1, 0)
	a = m.M
	b = m.StepsLeft
	tY = m.ExcPending
	if tY != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[114]))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[113]))) = d
	m.StepsLeft = b - 1
	tZ = Fn403(m, 8797541, 10, 8575926, 1, 0)
	a = m.M
	b = m.StepsLeft
	t0 = m.ExcPending
	if t0 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[114]))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[113]))) = d
	m.StepsLeft = b - 1
	t1 = Fn403(m, 8797552, 11, 8575883, 1, 0)
	a = m.M
	b = m.StepsLeft
	t2 = m.ExcPending
	if t2 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[114]))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[113]))) = d
	m.StepsLeft = b - 1
	t3 = Fn403(m, 8797564, 10, 8584976, 1, 0)
	a = m.M
	b = m.StepsLeft
	t4 = m.ExcPending
	if t4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[114]))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[113]))) = d
	m.StepsLeft = b - 1
	t5 = Fn403(m, 8797608, 10, 8544984, 1, 0)
	a = m.M
	b = m.StepsLeft
	t6 = m.ExcPending
	if t6 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[114]))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[113]))) = d
	m.StepsLeft = b - 1
	t7 = Fn403(m, 8797619, 11, 8544963, 1, 0)
	a = m.M
	b = m.StepsLeft
	t8 = m.ExcPending
	if t8 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[114]))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[113]))) = d
	m.StepsLeft = b - 1
	t9 = Fn403(m, 8797575, 14, 8756863, 1, 0)
	a = m.M
	b = m.StepsLeft
	ua = m.ExcPending
	if ua != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[114]))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[113]))) = d
	m.StepsLeft = b - 1
	ub = Fn403(m, 8797590, 17, 8539175, 1, 0)
	a = m.M
	b = m.StepsLeft
	uc = m.ExcPending
	if uc != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[114]))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[113]))) = d
	m.StepsLeft = b - 1
	ud = Fn403(m, 8810338, 20, 8763871, 1, 0)
	a = m.M
	b = m.StepsLeft
	ue = m.ExcPending
	if ue != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[114]))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[113]))) = d
	m.StepsLeft = b - 1
	uf = Fn403(m, 8797452, 24, 8986334, 1, 0)
	a = m.M
	b = m.StepsLeft
	ug = m.ExcPending
	if ug != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[114]))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[113]))) = d
	m.StepsLeft = b - 1
	uh = Fn403(m, 8778272, 16, 8547379, 1, 0)
	a = m.M
	b = m.StepsLeft
	ui = m.ExcPending
	if ui != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[114]))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[113]))) = d
	m.StepsLeft = b - 1
	uj = Fn403(m, 8806418, 7, 8986308, 1, 0)
	a = m.M
	b = m.StepsLeft
	uk = m.ExcPending
	if uk != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[114]))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[113]))) = d
	m.StepsLeft = b - 1
	ul = Fn401(m, 8803939, 14, 4096, 1, 0)
	a = m.M
	b = m.StepsLeft
	um = m.ExcPending
	if um != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[114]))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[113]))) = d
	m.StepsLeft = b - 1
	un = Fn401(m, 8778735, 11, 2147483647, 1, 0)
	a = m.M
	b = m.StepsLeft
	uo = m.ExcPending
	if uo != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[114]))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[113]))) = d
	m.StepsLeft = b - 1
	up = Fn401(m, 8803589, 11, -2147483648, 1, 0)
	a = m.M
	b = m.StepsLeft
	uq = m.ExcPending
	if uq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[114]))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[113]))) = d
	m.StepsLeft = b - 1
	ur = Fn401(m, 8814687, 12, 4, 1, 0)
	a = m.M
	b = m.StepsLeft
	us = m.ExcPending
	if us != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[114]))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[113]))) = d
	m.StepsLeft = b - 1
	ut = Fn401(m, 8814799, 14, 1024, 1, 0)
	a = m.M
	b = m.StepsLeft
	uu = m.ExcPending
	if uu != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[114]))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[113]))) = d
	m.StepsLeft = b - 1
	uv = Fn401(m, 8813471, 13, 15, 1, 0)
	a = m.M
	b = m.StepsLeft
	uw = m.ExcPending
	if uw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[114]))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[113]))) = d
	m.StepsLeft = b - 1
	Fn406(m, 8802601, 17, float64(2.220446049250313e-16), 0)
	a = m.M
	b = m.StepsLeft
	ux = m.ExcPending
	if ux != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[114]))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[113]))) = d
	m.StepsLeft = b - 1
	Fn406(m, 8778747, 13, float64(1.7976931348623157e+308), 0)
	a = m.M
	b = m.StepsLeft
	uy = m.ExcPending
	if uy != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[114]))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[113]))) = d
	m.StepsLeft = b - 1
	Fn406(m, 8803601, 13, float64(2.2250738585072014e-308), 0)
	a = m.M
	b = m.StepsLeft
	uz = m.ExcPending
	if uz != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[114]))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[113]))) = d
	kk = 1
	m.StepsLeft = b - 1
	uA = Fn401(m, 8780984, 24, kk, kk, 0)
	a = m.M
	b = m.StepsLeft
	uB = m.ExcPending
	if uB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[114]))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[113]))) = d
	kl = 0
	m.StepsLeft = b - 1
	uC = Fn401(m, 8815451, 24, kl, 1, kl)
	a = m.M
	b = m.StepsLeft
	uD = m.ExcPending
	if uD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[114]))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[113]))) = d
	m.StepsLeft = b - 1
	uE = Fn401(m, 8810410, 24, 4, 1, 0)
	a = m.M
	b = m.StepsLeft
	uF = m.ExcPending
	if uF != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[114]))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[113]))) = d
	m.StepsLeft = b - 1
	uG = Fn401(m, 8804548, 24, 2, 1, 0)
	a = m.M
	b = m.StepsLeft
	uH = m.ExcPending
	if uH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[114]))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[113]))) = d
	m.StepsLeft = b - 1
	uI = Fn401(m, 8808065, 24, 8, 1, 0)
	a = m.M
	b = m.StepsLeft
	uJ = m.ExcPending
	if uJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[114]))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[113]))) = d
	km = 0
	m.StepsLeft = b - 1
	uK = Fn401(m, 8781197, 23, km, 1, km)
	a = m.M
	b = m.StepsLeft
	uL = m.ExcPending
	if uL != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[114]))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[113]))) = d
	m.StepsLeft = b - 1
	uM = Fn401(m, 8820903, 22, 8, 1, 0)
	a = m.M
	b = m.StepsLeft
	uN = m.ExcPending
	if uN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[114]))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[113]))) = d
	m.StepsLeft = b - 1
	uO = Fn401(m, 8818664, 28, 16, 1, 0)
	a = m.M
	b = m.StepsLeft
	uP = m.ExcPending
	if uP != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[114]))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[113]))) = d
	m.StepsLeft = b - 1
	uQ = Fn401(m, 8818715, 28, 32, 1, 0)
	a = m.M
	b = m.StepsLeft
	uR = m.ExcPending
	if uR != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[114]))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[113]))) = d
	m.StepsLeft = b - 1
	uS = Fn401(m, 8818606, 28, 64, 1, 0)
	a = m.M
	b = m.StepsLeft
	uT = m.ExcPending
	if uT != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[114]))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[113]))) = d
	m.StepsLeft = b - 1
	uU = Fn401(m, 8793525, 27, 112, 1, 0)
	a = m.M
	b = m.StepsLeft
	uV = m.ExcPending
	if uV != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[114]))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[113]))) = d
	m.StepsLeft = b - 1
	uW = Fn401(m, 8822066, 26, 4096, 1, 0)
	a = m.M
	b = m.StepsLeft
	uX = m.ExcPending
	if uX != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[114]))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[113]))) = d
	m.StepsLeft = b - 1
	uY = Fn401(m, 8822780, 27, 8192, 1, 0)
	a = m.M
	b = m.StepsLeft
	uZ = m.ExcPending
	if uZ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[114]))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[113]))) = d
	m.StepsLeft = b - 1
	u0 = Fn401(m, 8822426, 28, 16384, 1, 0)
	a = m.M
	b = m.StepsLeft
	u1 = m.ExcPending
	if u1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[114]))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[113]))) = d
	kn = 0
	m.StepsLeft = b - 1
	u2 = Fn401(m, 8808543, 13, kn, 1, kn)
	a = m.M
	b = m.StepsLeft
	u3 = m.ExcPending
	if u3 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[114]))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[113]))) = d
	ko = 1
	m.StepsLeft = b - 1
	u4 = Fn401(m, 8814721, 19, ko, ko, 0)
	a = m.M
	b = m.StepsLeft
	u5 = m.ExcPending
	if u5 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[114]))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[113]))) = d
	m.StepsLeft = b - 1
	u6 = Fn401(m, 8814700, 20, 2, 1, 0)
	a = m.M
	b = m.StepsLeft
	u7 = m.ExcPending
	if u7 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[114]))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[113]))) = d
	m.StepsLeft = b - 1
	u8 = Fn401(m, 8808175, 18, 3, 1, 0)
	a = m.M
	b = m.StepsLeft
	u9 = m.ExcPending
	if u9 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[114]))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[113]))) = d
	m.StepsLeft = b - 1
	va = Fn401(m, 8818462, 18, 4, 1, 0)
	a = m.M
	b = m.StepsLeft
	vb = m.ExcPending
	if vb != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[114]))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[113]))) = d
	m.StepsLeft = b - 1
	vc = Fn401(m, 8797376, 21, 6, 1, 0)
	a = m.M
	b = m.StepsLeft
	vd = m.ExcPending
	if vd != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[114]))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[113]))) = d
	m.StepsLeft = b - 1
	ve = Fn401(m, 8815409, 21, 7, 1, 0)
	a = m.M
	b = m.StepsLeft
	vf = m.ExcPending
	if vf != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[114]))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[113]))) = d
	m.StepsLeft = b - 1
	vg = Fn401(m, 8803375, 20, 8, 1, 0)
	a = m.M
	b = m.StepsLeft
	vh = m.ExcPending
	if vh != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[113]))) = d
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[114]))) = e
	vi = *(*int32)(unsafe.Add(a, _consts[302]))
	m.StepsLeft = b - 1
	vj = Fn403(m, 8809516, 8, vi, 3, 0)
	a = m.M
	b = m.StepsLeft
	vk = m.ExcPending
	if vk != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[113]))) = d
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[114]))) = e
	kp = *(*int32)(unsafe.Add(a, _consts[301]))
	if kp != 0 {
		goto db
	}
	kq = 8986334
dc:
	m.StepsLeft = b - 1
	vl = Fn403(m, 8775388, 10, kq, 3, 0)
	a = m.M
	b = m.StepsLeft
	vm = m.ExcPending
	if vm != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[114]))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[113]))) = d
	m.StepsLeft = b - 1
	Fn69(m, 13433740, 40, 252, 0)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[114]))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[113]))) = d
	aI = 0
	vn = m.G0
	f = vn - 4368
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[303]))) = aI
	m.StepsLeft = b - 1
	Fn4509(m, 13346748, 8, 510, 1)
	a = m.M
	b = m.StepsLeft
	vo = m.ExcPending
	if vo != 0 {
		goto a
	}
	kr = *(*int32)(unsafe.Add(a, _consts[304]))
	if kr != 0 {
		goto dd
	}
de:
	vq = 13346792
	vr = 1
	*(*uint8)(unsafe.Add(a, _consts[305])) = uint8(vr)
	*(*int32)(unsafe.Add(a, _consts[306])) = 511
	*(*int32)(unsafe.Add(a, _consts[307])) = 4
	*(*int32)(unsafe.Add(a, _consts[308])) = 0
	*(*int64)(unsafe.Add(a, _consts[309])) = 0
	vs = 13346820
	vt = 1
	*(*uint8)(unsafe.Add(a, _consts[310])) = uint8(vt)
	*(*int32)(unsafe.Add(a, _consts[311])) = 511
	*(*int32)(unsafe.Add(a, _consts[312])) = 4
	*(*int32)(unsafe.Add(a, _consts[313])) = 0
	*(*int64)(unsafe.Add(a, _consts[314])) = 0
	ks = *(*int32)(unsafe.Add(a, _consts[315]))
	eo = *(*int32)(unsafe.Add(a, _consts[316]))
	if eo != 0 {
		goto df
	}
	ep = 0
	kt = *(*int32)(unsafe.Add(a, _consts[317]))
	if kt == ep {
		goto dg
	}
	ew = ep
	b1 = aI
	kC = aI
dh:
	ex = 0
	ey = base.B2i32(kt == ex)
	*(*int32)(unsafe.Add(a, _consts[315])) = ex
	if kC == ex {
		kS = b1
		kT = aI
		kU = ey
		goto Y
	}
	if ew == 0 {
		t = b1
		K = ey
		goto g
	}
	aM = ew
	T = b1
	U = ey
di:
	vM = int32(*(*uint8)(unsafe.Add(a, uint32(aM))))
	if vM == 0 {
		t = T
		K = U
		goto g
	}
	kD = f + 112
	kE = 0
	base.MemoryFill(m, kD, kE, int32(144))
	m.StepsLeft = b - 1
	vN = Fn17850(m, aM, kD, kE)
	a = m.M
	b = m.StepsLeft
	if vN != 0 {
		t = T
		K = U
		goto g
	}
	vO = *(*int32)(unsafe.Add(a, uint32(f)+136))
	if vO&61440 == 16384 {
		t = T
		K = U
		goto g
	}
	ez = 8540907
	kF = 0
	vP = int32(*(*int8)(unsafe.Add(a, _consts[318])))
	m.StepsLeft = b - 1
	vQ = Fn17656(m, 8765306, vP, 4)
	a = m.M
	b = m.StepsLeft
	if vQ == kF {
		goto dj
	}
	aN = int32(*(*uint8)(unsafe.Add(a, _consts[318])))
	vR = base.B2i32(aN == 114)
	if aN == 114 {
		goto dk
	}
	kG = 268435456
dl:
	m.StepsLeft = b - 1
	vS = Fn17661(m, ez, 43)
	a = m.M
	b = m.StepsLeft
	if vS != 0 {
		goto dm
	}
	eA = kG
dn:
	m.StepsLeft = b - 1
	vT = Fn17661(m, ez, 120)
	a = m.M
	b = m.StepsLeft
	if vT != 0 {
		goto do
	}
	eB = eA
dp:
	if aN == 114 {
		goto dq
	}
	eC = eB | 4096
dr:
	if aN == 119 {
		goto ds
	}
	kH = eC
dt:
	vU = m.G0
	eD = vU - 16
	m.G0 = eD
	m.StepsLeft = b - 1
	kI = Fn17512(m, aM, eD+12, 30233116, 30233120, 1)
	a = m.M
	b = m.StepsLeft
	kJ = -1
	if kI == kJ {
		goto du
	}
	vV = *(*int32)(unsafe.Add(a, _consts[300]))
	m.StepsLeft = b - 1
	vW = Fn17507(m, kI, vV, kH|base.B2i32(aN == 97))
	a = m.M
	b = m.StepsLeft
	b2 = vW
dv:
	m.G0 = eD + 16
	if b2 < 0 {
		eE = kF
		goto Z
	}
	m.StepsLeft = b - 1
	kK = Fn17608(m, b2, ez)
	a = m.M
	b = m.StepsLeft
	if kK != 0 {
		eE = kK
		goto Z
	}
	m.StepsLeft = b - 1
	vX = Fn17497(m, b2)
	a = m.M
	b = m.StepsLeft
	eE = 0
Z:
	aO = eE
dw:
	if aO == 0 {
		t = T
		K = U
		goto g
	}
	m.StepsLeft = b - 1
	eF = Fn1426(m, aM, 0)
	a = m.M
	b = m.StepsLeft
	vY = m.ExcPending
	if vY != 0 {
		goto a
	}
	if eF != 0 {
		goto dx
	}
	m.StepsLeft = b - 1
	vZ = Fn17617(m, aO)
	a = m.M
	b = m.StepsLeft
	v0 = m.ExcPending
	if v0 != 0 {
		goto a
	}
	t = T
	K = U
g:
	kL = 0
	v1 = *(*int32)(unsafe.Add(a, _consts[302]))
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = v1
	m.StepsLeft = b - 1
	v2 = Fn4450(m, f+112, kL, 8607706, f+32)
	a = m.M
	b = m.StepsLeft
	v3 = m.ExcPending
	if v3 != 0 {
		goto a
	}
	v4 = *(*int32)(unsafe.Add(a, uint32(f)+112))
	m.StepsLeft = b - 1
	kM = Fn1432(m, v4, t, f+4364)
	a = m.M
	b = m.StepsLeft
	v5 = m.ExcPending
	if v5 != 0 {
		goto a
	}
	v6 = *(*int32)(unsafe.Add(a, uint32(f)+112))
	m.StepsLeft = b - 1
	Fn4936(m, v6)
	a = m.M
	b = m.StepsLeft
	v7 = m.ExcPending
	if v7 != 0 {
		goto a
	}
	if kM != 0 {
		goto dy
	}
	m.StepsLeft = b - 1
	eG = Fn1432(m, 8608270, t, f+4364)
	a = m.M
	b = m.StepsLeft
	v9 = m.ExcPending
	if v9 != 0 {
		goto a
	}
	if eG == 0 {
		kS = t
		kT = kL
		kU = K
		goto Y
	}
	wa = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[303])))
	kN = wa + 16
	eH = 0
	if K == eH {
		kP = eH
		kQ = kN
		kR = eG
		goto aa
	}
	eL = eH
	eM = t
	eN = kN
	eO = eG
ab:
	m.StepsLeft = b - 1
	Fn4936(m, eM)
	a = m.M
	b = m.StepsLeft
	wb = m.ExcPending
	if wb != 0 {
		goto a
	}
	kX = eL
	kY = eN
	eP = eO
dz:
	*(*int32)(unsafe.Add(a, _consts[315])) = ks
	if eP == 0 {
		goto ac
	}
	kZ = kX
	aP = kY
	k0 = eP
dA:
	k1 = f + 112
	m.StepsLeft = b - 1
	Fn547(m, k1, k0, aP)
	a = m.M
	b = m.StepsLeft
	wc = m.ExcPending
	if wc != 0 {
		goto a
	}
	eQ = 0
	*(*uint8)(unsafe.Add(a, _consts[319])) = uint8(eQ)
	*(*int32)(unsafe.Add(a, _consts[320])) = eQ
	m.StepsLeft = b - 1
	wd = Fn1441(m, k1, 1, eQ, 512, 13346748)
	a = m.M
	b = m.StepsLeft
	we = m.ExcPending
	if we != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aQ = Fn17670(m, aP)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	aR = Fn4934(m, aQ&-8+24)
	a = m.M
	b = m.StepsLeft
	wf = m.ExcPending
	if wf != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aR)+12)) = aQ
	*(*int32)(unsafe.Add(a, uint32(aR)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(aR))) = 644245094401
	k2 = aR + 16
	if aQ != 0 {
		goto dB
	}
dC:
	wg = 0
	*(*uint8)(unsafe.Add(a, uint32(aQ+k2))) = uint8(wg)
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[321]))) = 262
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[322]))) = aR
	m.StepsLeft = b - 1
	wh = Fn4549(m, 13346748, 8612613, 13, f+4216)
	a = m.M
	b = m.StepsLeft
	wi = m.ExcPending
	if wi != 0 {
		goto a
	}
	aS = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[303])))
	if aS == 0 {
		goto u
	}
	wj = int32(*(*uint8)(unsafe.Add(a, uint32(aS)+4)))
	if wj&64 != 0 {
		goto u
	}
	wk = *(*int32)(unsafe.Add(a, uint32(aS)))
	k3 = wk - 1
	*(*int32)(unsafe.Add(a, uint32(aS))) = k3
	if k3 != 0 {
		goto u
	}
	m.StepsLeft = b - 1
	Fn4936(m, aS)
	a = m.M
	b = m.StepsLeft
	wl = m.ExcPending
	if wl != 0 {
		goto a
	}
u:
	k4 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[322])))
	wm = *(*int32)(unsafe.Add(a, uint32(k4)+12))
	m.StepsLeft = b - 1
	wn = Fn4995(m, k4+16, wm)
	a = m.M
	b = m.StepsLeft
	wo = m.ExcPending
	if wo != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[323])) = wn
	m.StepsLeft = b - 1
	Fn556(m, f+112)
	a = m.M
	b = m.StepsLeft
	wp = m.ExcPending
	if wp != 0 {
		goto a
	}
	if kZ == 0 {
		goto ac
	}
	m.StepsLeft = b - 1
	Fn4936(m, aP)
	a = m.M
	b = m.StepsLeft
	wq = m.ExcPending
	if wq != 0 {
		goto a
	}
ac:
	b3 = 8797435
	b4 = 0
	m.StepsLeft = b - 1
	Fn17513(m)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	k5 = Fn17662(m, b3, 61)
	a = m.M
	b = m.StepsLeft
	if b3 == k5 {
		goto dD
	}
	eR = k5 - b3
	wr = int32(*(*uint8)(unsafe.Add(a, uint32(eR)+uint32(_consts[324]))))
	if wr != 0 {
		aT = b4
		goto m
	}
	eS = *(*int32)(unsafe.Add(a, _consts[183]))
	if eS == 0 {
		aT = b4
		goto m
	}
	k6 = *(*int32)(unsafe.Add(a, uint32(eS)))
	if k6 == 0 {
		aT = b4
		goto m
	}
	eT = k6
	eU = eS + 4
dE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	ws = Fn17672(m, b3, eT, eR)
	a = m.M
	b = m.StepsLeft
	if ws == 0 {
		goto dF
	}
dG:
	k8 = *(*int32)(unsafe.Add(a, uint32(eU)))
	if k8 != 0 {
		eT = k8
		eU = eU + 4
		goto dE
	}
	aT = b4
m:
	eV = aT
dH:
	if eV != 0 {
		goto dI
	}
	eW = 8986334
dJ:
	*(*int32)(unsafe.Add(a, _consts[325])) = eW
	wu = *(*int32)(unsafe.Add(a, _consts[317]))
	if wu != 0 {
		goto ad
	}
	wv = int32(*(*uint8)(unsafe.Add(a, uint32(eW))))
	if wv == 0 {
		goto ad
	}
	k9 = 0
	base.MemoryFill(m, f+4216, k9, int32(144))
	aU = f + 80
	ww = 1
	*(*uint8)(unsafe.Add(a, uint32(aU)+20)) = uint8(ww)
	*(*int32)(unsafe.Add(a, uint32(aU)+16)) = 511
	*(*int32)(unsafe.Add(a, uint32(aU)+12)) = 4
	*(*int32)(unsafe.Add(a, uint32(aU)+8)) = k9
	*(*int64)(unsafe.Add(a, uint32(aU))) = 0
	wx = *(*int32)(unsafe.Add(a, _consts[325]))
	m.StepsLeft = b - 1
	la = Fn4993(m, wx)
	a = m.M
	b = m.StepsLeft
	wy = m.ExcPending
	if wy != 0 {
		goto a
	}
	V = la
	b5 = 0
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if V != 0 {
		goto dK
	}
	m.StepsLeft = b - 1
	Fn4936(m, la)
	a = m.M
	b = m.StepsLeft
	xk = m.ExcPending
	if xk != 0 {
		goto a
	}
	if b5 == 0 {
		goto ae
	}
	ft = *(*int32)(unsafe.Add(a, _consts[326]))
	if ft != 0 {
		goto dL
	}
	cg = 0
dM:
	u = cg + b5
	m.StepsLeft = b - 1
	lN = Fn4991(m, ft, u+1)
	a = m.M
	b = m.StepsLeft
	xm = m.ExcPending
	if xm != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[326])) = lN
	if cg == 0 {
		goto dN
	}
dO:
	lO = f + 80
dP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ch = *(*int32)(unsafe.Add(a, uint32(lO)))
	if ch == 0 {
		goto ae
	}
	fu = *(*int32)(unsafe.Add(a, _consts[326]))
	if cg != 0 {
		goto dQ
	}
	fw = fu
dR:
	lQ = *(*int32)(unsafe.Add(a, uint32(ch)+8))
	m.StepsLeft = b - 1
	fx = Fn17674(m, fw, u)
	a = m.M
	b = m.StepsLeft
	if fx == u {
		goto dS
	}
	m.StepsLeft = b - 1
	xs = Fn17669(m, fw+fx, lQ, u-fx)
	a = m.M
	b = m.StepsLeft
dT:
	lR = *(*int32)(unsafe.Add(a, _consts[326]))
	xt = *(*int32)(unsafe.Add(a, uint32(ch)))
	if xt != 0 {
		goto dU
	}
	fy = 8986308
dV:
	m.StepsLeft = b - 1
	fz = Fn17674(m, lR, u)
	a = m.M
	b = m.StepsLeft
	if fz == u {
		goto dW
	}
	m.StepsLeft = b - 1
	xv = Fn17669(m, lR+fz, fy, u-fz)
	a = m.M
	b = m.StepsLeft
dX:
	lO = ch
	goto dP
cU:
	d3 = 13339712
	aB = 0
dY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aB == 32 {
		goto cW
	}
	m.StepsLeft = b - 1
	Fn750(m, d3, aB+8989696, base.B2i32(aB == 0), 1)
	a = m.M
	b = m.StepsLeft
	sK = m.ExcPending
	if sK != 0 {
		goto a
	}
	d3 = d3 + 20
	aB = aB + 16
	goto dY
cX:
	m.StepsLeft = b - 1
	sN = Fn17575(m, 0, 8825572)
	a = m.M
	b = m.StepsLeft
	goto cY
cZ:
	jQ = jO
	goto c0
c1:
	m.StepsLeft = b - 1
	d4 = Fn17573(m, 14)
	a = m.M
	b = m.StepsLeft
	sP = 1
	*(*uint16)(unsafe.Add(a, _consts[296])) = uint16(sP)
	if d4 == 0 {
		goto U
	}
	m.StepsLeft = b - 1
	sQ = Fn17670(m, d4)
	a = m.M
	b = m.StepsLeft
	d5 = 10623120
dZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	if d6 == 0 {
		goto U
	}
	m.StepsLeft = b - 1
	sR = Fn17670(m, d6)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	sS = Fn4701(m, d4, sQ, d6, sR)
	a = m.M
	b = m.StepsLeft
	if sS != 0 {
		d5 = d5 + 4
		goto dZ
	}
	goto c2
X:
	en = S
	e = kg
	goto V
c3:
	jU = jT
	goto c4
c5:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[114]))) = h
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[113]))) = d
	bS = 8810397
	bT = 0
	m.StepsLeft = b - 1
	Fn17513(m)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	jV = Fn17662(m, bS, 61)
	a = m.M
	b = m.StepsLeft
	if bS == jV {
		goto d0
	}
	d9 = jV - bS
	s0 = int32(*(*uint8)(unsafe.Add(a, uint32(d9)+uint32(_consts[327]))))
	if s0 != 0 {
		aC = bT
		goto n
	}
	ea = *(*int32)(unsafe.Add(a, _consts[183]))
	if ea == 0 {
		aC = bT
		goto n
	}
	jW = *(*int32)(unsafe.Add(a, uint32(ea)))
	if jW == 0 {
		aC = bT
		goto n
	}
	eb = jW
	ec = ea + 4
d1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	s1 = Fn17672(m, bS, eb, d9)
	a = m.M
	b = m.StepsLeft
	if s1 == 0 {
		goto d2
	}
d3:
	jY = *(*int32)(unsafe.Add(a, uint32(ec)))
	if jY != 0 {
		eb = jY
		ec = ec + 4
		goto d1
	}
	aC = bT
n:
	ed = aC
d4:
	if ed == 0 {
		bY = h
		goto t
	}
	jZ = 0
	*(*int32)(unsafe.Add(a, uint32(c)+412)) = jZ
	base.MemoryFill(m, c+264, jZ, int32(144))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[114]))) = h
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[113]))) = d
	m.StepsLeft = b - 1
	bU = Fn4993(m, ed)
	a = m.M
	b = m.StepsLeft
	s3 = m.ExcPending
	if s3 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[114]))) = h
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[113]))) = d
	j0 = 8848558
	bV = c + 412
	if bU != 0 {
		ee = bU
		goto af
	}
	j1 = *(*int32)(unsafe.Add(a, uint32(bV)))
	if j1 != 0 {
		ee = j1
		goto af
	}
	bW = 0
w:
	eg = bW
	s = h
d5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if eg == 0 {
		goto d6
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[113]))) = d
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[114]))) = s
	s9 = *(*int32)(unsafe.Add(a, _consts[299]))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = s9
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = eg
	j3 = c + 416
	m.StepsLeft = b - 1
	ta = Fn885(m, j3, 4096, 8504291, c+16)
	a = m.M
	b = m.StepsLeft
	tb = m.ExcPending
	if tb != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[114]))) = s
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[113]))) = d
	m.StepsLeft = b - 1
	tc = Fn1424(m, j3, S)
	a = m.M
	b = m.StepsLeft
	td = m.ExcPending
	if td != 0 {
		goto a
	}
	if tc == 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[114]))) = s
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[113]))) = d
	te = m.G0
	eh = te - 16
	m.G0 = eh
	m.StepsLeft = b - 1
	ei = Fn17512(m, S, eh+12, 30233116, 30233120, 1)
	a = m.M
	b = m.StepsLeft
	j4 = -1
	if ei == j4 {
		goto d7
	}
	tf = *(*int32)(unsafe.Add(a, _consts[300]))
	tg = m.G0
	aE = tg - 96
	m.G0 = aE
	m.StepsLeft = b - 1
	j5 = Fn17503(m, ei, 1, tf, aE+32)
	a = m.M
	b = m.StepsLeft
	if j5 != 0 {
		goto d8
	}
	m.StepsLeft = b - 1
	j6 = Fn17499(m, ei, aE+8)
	a = m.M
	b = m.StepsLeft
	if j6 != 0 {
		goto d9
	}
	og = base.I64_extend_i32_u(int32(0)) | 0
	Cs = *(*int64)(unsafe.Add(a, uint32(aE)+24))
	if og&Cs == og {
		j7 = 0
		goto ea
	}
	*(*int32)(unsafe.Add(a, _consts[180])) = 2
ag:
	j7 = -1
ea:
	m.G0 = aE + 96
	j8 = j7
eb:
	m.G0 = eh + 16
	if j8 != 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[114]))) = s
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[113]))) = d
	m.StepsLeft = b - 1
	th = Fn17850(m, S, c+264, 0)
	a = m.M
	b = m.StepsLeft
	if th != 0 {
		goto x
	}
	ti = *(*int32)(unsafe.Add(a, uint32(c)+288))
	if ti&61440 == 32768 {
		goto ec
	}
x:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[114]))) = s
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[113]))) = d
	j9 = 8848558
	bX = c + 412
	ej = *(*int32)(unsafe.Add(a, uint32(bX)))
	if ej != 0 {
		goto ed
	}
	aG = 0
y:
	eg = aG
	s = aG
	goto d5
d0:
	ed = 0
	goto d4
ee:
	aC = jX + 1
	goto n
d2:
	jX = eb + d9
	s2 = int32(*(*uint8)(unsafe.Add(a, uint32(jX))))
	if s2 == 61 {
		goto ee
	}
	goto d3
af:
	m.StepsLeft = b - 1
	s4 = Fn17677(m, ee, j0)
	a = m.M
	b = m.StepsLeft
	aD = s4 + ee
	s5 = int32(*(*uint8)(unsafe.Add(a, uint32(aD))))
	if s5 == 0 {
		goto ef
	}
	m.StepsLeft = b - 1
	s6 = Fn17665(m, aD, j0)
	a = m.M
	b = m.StepsLeft
	ef = s6 + aD
	s7 = int32(*(*uint8)(unsafe.Add(a, uint32(ef))))
	if s7 != 0 {
		goto eg
	}
	*(*int32)(unsafe.Add(a, uint32(bV))) = 0
	bW = aD
	goto w
ef:
	j2 = 0
	*(*int32)(unsafe.Add(a, uint32(bV))) = j2
	bW = j2
	goto w
eg:
	s8 = 0
	*(*uint8)(unsafe.Add(a, uint32(ef))) = uint8(s8)
	*(*int32)(unsafe.Add(a, uint32(bV))) = ef + 1
	bW = aD
	goto w
d6:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[114]))) = s
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[113]))) = d
	m.StepsLeft = b - 1
	Fn4936(m, bU)
	a = m.M
	b = m.StepsLeft
	tp = m.ExcPending
	if tp != 0 {
		goto a
	}
	bY = s
	goto t
ec:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[114]))) = s
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[113]))) = d
	m.StepsLeft = b - 1
	Fn4936(m, bU)
	a = m.M
	b = m.StepsLeft
	to = m.ExcPending
	if to != 0 {
		goto a
	}
	kg = s
	goto X
d7:
	*(*int32)(unsafe.Add(a, _consts[180])) = 44
	j8 = j4
	goto eb
d8:
	*(*int32)(unsafe.Add(a, _consts[180])) = j5
	goto ag
d9:
	*(*int32)(unsafe.Add(a, _consts[180])) = j6
	goto ag
ed:
	m.StepsLeft = b - 1
	tj = Fn17677(m, ej, j9)
	a = m.M
	b = m.StepsLeft
	aF = tj + ej
	tk = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	if tk == 0 {
		goto eh
	}
	m.StepsLeft = b - 1
	tl = Fn17665(m, aF, j9)
	a = m.M
	b = m.StepsLeft
	ek = tl + aF
	tm = int32(*(*uint8)(unsafe.Add(a, uint32(ek))))
	if tm != 0 {
		goto ei
	}
	*(*int32)(unsafe.Add(a, uint32(bX))) = 0
	aG = aF
	goto y
eh:
	ka = 0
	*(*int32)(unsafe.Add(a, uint32(bX))) = ka
	aG = ka
	goto y
ei:
	tn = 0
	*(*uint8)(unsafe.Add(a, uint32(ek))) = uint8(tn)
	*(*int32)(unsafe.Add(a, uint32(bX))) = ek + 1
	aG = aF
	goto y
c6:
	*(*int32)(unsafe.Add(a, _consts[180])) = 44
	kf = kb
	goto da
c7:
	*(*int32)(unsafe.Add(a, _consts[180])) = kc
	goto W
c8:
	*(*int32)(unsafe.Add(a, _consts[180])) = kd
	goto W
db:
	kq = kp
	goto dc
dd:
	m.StepsLeft = b - 1
	m.T0[kr].(func(*base.Module, int32))(m, 13346748)
	a = m.M
	b = m.StepsLeft
	vp = m.ExcPending
	if vp != 0 {
		goto a
	}
	goto de
ah:
	eK = 0
	if kW == eK {
		kX = eK
		kY = eI
		eP = eJ
		goto dz
	}
	eL = eK
	eM = kV
	eN = eI
	eO = eJ
	goto ab
Y:
	kV = kS
	eI = kT
	eJ = 0
	kW = kU
	goto ah
aa:
	*(*int32)(unsafe.Add(a, _consts[315])) = ks
	kZ = kP
	aP = kQ
	k0 = kR
	goto dA
dx:
	kO = 1
	if U != 0 {
		eL = kO
		eM = T
		eN = eF
		eO = aO
		goto ab
	}
	kP = kO
	kQ = eF
	kR = aO
	goto aa
df:
	*(*int32)(unsafe.Add(a, _consts[315])) = 0
	aM = eo
	T = eo
	U = aI
	goto di
dg:
	bZ = 8823690
	b0 = 0
	m.StepsLeft = b - 1
	Fn17513(m)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	ku = Fn17662(m, bZ, 61)
	a = m.M
	b = m.StepsLeft
	if bZ == ku {
		goto ej
	}
	eq = ku - bZ
	vu = int32(*(*uint8)(unsafe.Add(a, uint32(eq)+uint32(_consts[328]))))
	if vu != 0 {
		aJ = b0
		goto o
	}
	er = *(*int32)(unsafe.Add(a, _consts[183]))
	if er == 0 {
		aJ = b0
		goto o
	}
	kv = *(*int32)(unsafe.Add(a, uint32(er)))
	if kv == 0 {
		aJ = b0
		goto o
	}
	es = kv
	et = er + 4
ek:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	vv = Fn17672(m, bZ, es, eq)
	a = m.M
	b = m.StepsLeft
	if vv == 0 {
		goto el
	}
em:
	kx = *(*int32)(unsafe.Add(a, uint32(et)))
	if kx != 0 {
		es = kx
		et = et + 4
		goto ek
	}
	aJ = b0
o:
	eu = aJ
en:
	if eu != 0 {
		goto eo
	}
	aK = 8986334
ep:
	m.StepsLeft = b - 1
	vx = Fn17670(m, aK)
	a = m.M
	b = m.StepsLeft
	y = vx + 16388
	m.StepsLeft = b - 1
	p = Fn4984(m, y)
	a = m.M
	b = m.StepsLeft
	vy = m.ExcPending
	if vy != 0 {
		goto a
	}
	vz = 0
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(vz)
	vA = int32(*(*uint8)(unsafe.Add(a, uint32(aK))))
	if vA != 0 {
		goto eq
	}
	ky = ep
er:
	vC = *(*int32)(unsafe.Add(a, _consts[329]))
	if vC == 0 {
		goto es
	}
et:
	kz = *(*int32)(unsafe.Add(a, _consts[301]))
	if kz != 0 {
		goto eu
	}
ev:
	vJ = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if vJ != 0 {
		goto ew
	}
ex:
	m.StepsLeft = b - 1
	Fn17668(m, p, 8763871, y)
	a = m.M
	b = m.StepsLeft
	vK = *(*int32)(unsafe.Add(a, _consts[317]))
	kB = 0
	vL = *(*int32)(unsafe.Add(a, _consts[316]))
	ew = ky
	b1 = p
	kC = base.B2i32(vK == kB) | base.B2i32(vL != kB)
	goto dh
ej:
	eu = 0
	goto en
ey:
	aJ = kw + 1
	goto o
el:
	kw = es + eq
	vw = int32(*(*uint8)(unsafe.Add(a, uint32(kw))))
	if vw == 61 {
		goto ey
	}
	goto em
eo:
	aK = eu
	goto ep
eq:
	vB = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if vB != 0 {
		goto ez
	}
eA:
	m.StepsLeft = b - 1
	Fn17668(m, p, aK, y)
	a = m.M
	b = m.StepsLeft
	ky = aK
	goto er
ez:
	m.StepsLeft = b - 1
	Fn17668(m, p, 9608912, y)
	a = m.M
	b = m.StepsLeft
	goto eA
es:
	vD = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if vD != 0 {
		goto eB
	}
eC:
	m.StepsLeft = b - 1
	Fn17668(m, p, 8897105, y)
	a = m.M
	b = m.StepsLeft
	goto et
eB:
	m.StepsLeft = b - 1
	Fn17668(m, p, 9608912, y)
	a = m.M
	b = m.StepsLeft
	goto eC
eu:
	m.StepsLeft = b - 1
	aL = Fn4993(m, kz)
	a = m.M
	b = m.StepsLeft
	vE = m.ExcPending
	if vE != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	vF = Fn17670(m, aL)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	ev = Fn17658(m, aL, 47, vF+1)
	a = m.M
	b = m.StepsLeft
	kA = 0
	if base.B2i32(ev == kA)|base.B2i32(aL == ev) == kA {
		goto eD
	}
eE:
	vH = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if vH != 0 {
		goto eF
	}
eG:
	m.StepsLeft = b - 1
	Fn17668(m, p, aL, y)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4936(m, aL)
	a = m.M
	b = m.StepsLeft
	vI = m.ExcPending
	if vI != 0 {
		goto a
	}
	goto ev
eD:
	vG = 0
	*(*uint8)(unsafe.Add(a, uint32(ev))) = uint8(vG)
	goto eE
eF:
	m.StepsLeft = b - 1
	Fn17668(m, p, 9608912, y)
	a = m.M
	b = m.StepsLeft
	goto eG
ew:
	m.StepsLeft = b - 1
	Fn17668(m, p, 9608912, y)
	a = m.M
	b = m.StepsLeft
	goto ex
dj:
	*(*int32)(unsafe.Add(a, _consts[180])) = 28
	aO = 0
	goto dw
dk:
	kG = 67108864
	goto dl
dm:
	eA = 335544320
	goto dn
do:
	eB = eA | 16384
	goto dp
dq:
	eC = eB
	goto dr
ds:
	kH = eC | 32768
	goto dt
du:
	*(*int32)(unsafe.Add(a, _consts[180])) = 44
	b2 = kJ
	goto dv
dy:
	v8 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[303])))
	kV = t
	eI = v8 + 16
	eJ = kM
	kW = K
	goto ah
dB:
	base.MemoryCopy(m, k2, aP, aQ)
	goto dC
dD:
	eV = 0
	goto dH
eH:
	aT = k7 + 1
	goto m
dF:
	k7 = eT + eR
	wt = int32(*(*uint8)(unsafe.Add(a, uint32(k7))))
	if wt == 61 {
		goto eH
	}
	goto dG
dI:
	eW = eV
	goto dJ
ai:
	lS = *(*int32)(unsafe.Add(a, _consts[330]))
	if lS != 0 {
		goto eI
	}
eJ:
	m.G0 = f + 4368
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[114]))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[113]))) = d
	m.StepsLeft = b - 1
	Fn72(m, 13433740)
	a = m.M
	b = m.StepsLeft
	xz = m.ExcPending
	if xz != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[114]))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[113]))) = d
	m.StepsLeft = b - 1
	Fn316(m, 12185008, 0, 1)
	a = m.M
	b = m.StepsLeft
	xA = m.ExcPending
	if xA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[114]))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[113]))) = d
	m.StepsLeft = b - 1
	Fn316(m, 10621056, 0, 1)
	a = m.M
	b = m.StepsLeft
	xB = m.ExcPending
	if xB != 0 {
		goto a
	}
	lT = *(*int32)(unsafe.Add(a, _consts[315]))
	if lT == 0 {
		goto aj
	}
	xC = int32(*(*uint8)(unsafe.Add(a, uint32(lT))))
	if xC == 0 {
		goto aj
	}
	*(*int32)(unsafe.Add(a, _consts[331])) = 0
aj:
	fB = 0
	*(*uint8)(unsafe.Add(a, _consts[332])) = uint8(fB)
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[113]))) = d
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[114]))) = e
	m.StepsLeft = b - 1
	xD = Fn92(m, 1716, fB, 8593794, fB)
	a = m.M
	b = m.StepsLeft
	xE = m.ExcPending
	if xE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[333])) = xD
	lU = 0
	m.StepsLeft = b - 1
	xF = Fn92(m, lU, 1717, 8593152, lU)
	a = m.M
	b = m.StepsLeft
	xG = m.ExcPending
	if xG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[334])) = xF
	fC = 0
	m.StepsLeft = b - 1
	xH = Fn92(m, fC, fC, 8527585, fC)
	a = m.M
	b = m.StepsLeft
	xI = m.ExcPending
	if xI != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[335])) = xH
	m.StepsLeft = b - 1
	Fn4509(m, 13430700, 8, 0, 1)
	a = m.M
	b = m.StepsLeft
	xJ = m.ExcPending
	if xJ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4509(m, 13342504, 8, 0, 1)
	a = m.M
	b = m.StepsLeft
	xK = m.ExcPending
	if xK != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4509(m, 13340980, 8, 0, 1)
	a = m.M
	b = m.StepsLeft
	xL = m.ExcPending
	if xL != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn818(m, 8545443)
	a = m.M
	b = m.StepsLeft
	xM = m.ExcPending
	if xM != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn818(m, 8545412)
	a = m.M
	b = m.StepsLeft
	xN = m.ExcPending
	if xN != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn818(m, 8408772)
	a = m.M
	b = m.StepsLeft
	xO = m.ExcPending
	if xO != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn818(m, 8629526)
	a = m.M
	b = m.StepsLeft
	xP = m.ExcPending
	if xP != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[113]))) = d
	lV = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+203)) = uint8(lV)
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[114]))) = e
	xQ = *(*int32)(unsafe.Add(a, _consts[251]))
	m.StepsLeft = b - 1
	xR = m.T0[xQ].(func(*base.Module, int32, int32, int32) int32)(m, 8783188, 4, lV)
	a = m.M
	b = m.StepsLeft
	xS = m.ExcPending
	if xS != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4776(m, xR, 0, 278)
	a = m.M
	b = m.StepsLeft
	xT = m.ExcPending
	if xT != 0 {
		goto a
	}
	xU = *(*int32)(unsafe.Add(a, _consts[251]))
	m.StepsLeft = b - 1
	xV = m.T0[xU].(func(*base.Module, int32, int32, int32) int32)(m, 8780467, 5, 1)
	a = m.M
	b = m.StepsLeft
	xW = m.ExcPending
	if xW != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4776(m, xV, 0, 279)
	a = m.M
	b = m.StepsLeft
	xX = m.ExcPending
	if xX != 0 {
		goto a
	}
	xY = *(*int32)(unsafe.Add(a, _consts[251]))
	m.StepsLeft = b - 1
	xZ = m.T0[xY].(func(*base.Module, int32, int32, int32) int32)(m, 8818854, 7, 1)
	a = m.M
	b = m.StepsLeft
	x0 = m.ExcPending
	if x0 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4776(m, xZ, 0, 280)
	a = m.M
	b = m.StepsLeft
	x1 = m.ExcPending
	if x1 != 0 {
		goto a
	}
	x2 = *(*int32)(unsafe.Add(a, _consts[250]))
	x3 = *(*int32)(unsafe.Add(a, uint32(x2)+292))
	x4 = int32(*(*uint8)(unsafe.Add(a, _consts[336])))
	if x4 == 1 {
		goto eK
	}
	lW = 0
eL:
	m.StepsLeft = b - 1
	Fn4776(m, x3, lW&1, 281)
	a = m.M
	b = m.StepsLeft
	x7 = m.ExcPending
	if x7 != 0 {
		goto a
	}
	x8 = *(*int32)(unsafe.Add(a, _consts[250]))
	x9 = *(*int32)(unsafe.Add(a, uint32(x8)+296))
	ya = int32(*(*uint8)(unsafe.Add(a, _consts[336])))
	m.StepsLeft = b - 1
	Fn4776(m, x9, ya, 282)
	a = m.M
	b = m.StepsLeft
	yb = m.ExcPending
	if yb != 0 {
		goto a
	}
	yc = *(*int32)(unsafe.Add(a, _consts[250]))
	yd = *(*int32)(unsafe.Add(a, uint32(yc)+300))
	ye = int32(*(*uint8)(unsafe.Add(a, _consts[336])))
	m.StepsLeft = b - 1
	Fn4776(m, yd, ye, 283)
	a = m.M
	b = m.StepsLeft
	yf = m.ExcPending
	if yf != 0 {
		goto a
	}
	yg = *(*int32)(unsafe.Add(a, _consts[251]))
	m.StepsLeft = b - 1
	yh = m.T0[yg].(func(*base.Module, int32, int32, int32) int32)(m, 8793919, 6, 1)
	a = m.M
	b = m.StepsLeft
	yi = m.ExcPending
	if yi != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4776(m, yh, 0, 284)
	a = m.M
	b = m.StepsLeft
	yj = m.ExcPending
	if yj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[114]))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[113]))) = d
	yk = int32(*(*uint8)(unsafe.Add(a, uint32(c+203))))
	*(*uint8)(unsafe.Add(a, _consts[337])) = uint8(yk)
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[114]))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[113]))) = d
	yl = int32(*(*uint8)(unsafe.Add(a, _consts[338])))
	if yl == 1 {
		goto eM
	}
eN:
	*(*int32)(unsafe.Add(a, _consts[339])) = 293
eO:
	yn = int32(*(*uint8)(unsafe.Add(a, _consts[338])))
	if yn == 1 {
		goto eP
	}
eQ:
	*(*int32)(unsafe.Add(a, _consts[340])) = 294
eR:
	yp = int32(*(*uint8)(unsafe.Add(a, _consts[338])))
	if yp == 1 {
		goto eS
	}
eT:
	*(*int32)(unsafe.Add(a, _consts[341])) = 0
	*(*int32)(unsafe.Add(a, _consts[342])) = 295
eU:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[114]))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[113]))) = d
	yr = 0
	*(*uint8)(unsafe.Add(a, _consts[293])) = uint8(yr)
	ys = 13430748
	*(*int64)(unsafe.Add(a, _consts[343])) = 1167088121787636990
	*(*int64)(unsafe.Add(a, _consts[344])) = -1167088121787636991
	*(*int64)(unsafe.Add(a, _consts[345])) = 0
	lX = 13430748
	ci = 8885622
	aX = 5
	fD = *(*int32)(unsafe.Add(a, _consts[345]))
	lY = (fD + aX) & 536870911
	*(*int32)(unsafe.Add(a, _consts[345])) = lY
	yt = *(*int32)(unsafe.Add(a, _consts[346]))
	*(*int32)(unsafe.Add(a, _consts[346])) = yt + base.B2i32(uint32(lY) < uint32(fD)) + 0
	fE = fD & 63
	if fE != 0 {
		goto eV
	}
	fF = ci
	aZ = aX
eW:
	if uint32(aZ) < 64 {
		goto eX
	}
	m.StepsLeft = b - 1
	yv = Fn3180(m, lX, fF, aZ&-64)
	a = m.M
	b = m.StepsLeft
	l2 = yv
	fG = aZ & 63
eY:
	if fG == 0 {
		goto ak
	}
	base.MemoryCopy(m, int32(13430772), l2, fG)
ak:
	l3 = 13430748
	cj = 8791443
	a0 = 16
	fH = *(*int32)(unsafe.Add(a, _consts[345]))
	l4 = (fH + a0) & 536870911
	*(*int32)(unsafe.Add(a, _consts[345])) = l4
	yw = *(*int32)(unsafe.Add(a, _consts[346]))
	*(*int32)(unsafe.Add(a, _consts[346])) = yw + base.B2i32(uint32(l4) < uint32(fH)) + 0
	fI = fH & 63
	if fI != 0 {
		goto eZ
	}
	fJ = cj
	a2 = a0
e0:
	if uint32(a2) < 64 {
		goto e1
	}
	m.StepsLeft = b - 1
	yy = Fn3180(m, l3, fJ, a2&-64)
	a = m.M
	b = m.StepsLeft
	l7 = yy
	fK = a2 & 63
e2:
	if fK == 0 {
		goto al
	}
	base.MemoryCopy(m, int32(13430772), l7, fK)
al:
	l8 = 13430748
	ck = 8853371
	a3 = 17
	fL = *(*int32)(unsafe.Add(a, _consts[345]))
	l9 = (fL + a3) & 536870911
	*(*int32)(unsafe.Add(a, _consts[345])) = l9
	yz = *(*int32)(unsafe.Add(a, _consts[346]))
	*(*int32)(unsafe.Add(a, _consts[346])) = yz + base.B2i32(uint32(l9) < uint32(fL)) + 0
	fM = fL & 63
	if fM != 0 {
		goto e3
	}
	fN = ck
	a5 = a3
e4:
	if uint32(a5) < 64 {
		goto e5
	}
	m.StepsLeft = b - 1
	yB = Fn3180(m, l8, fN, a5&-64)
	a = m.M
	b = m.StepsLeft
	mc = yB
	fO = a5 & 63
e6:
	if fO == 0 {
		goto am
	}
	base.MemoryCopy(m, int32(13430772), mc, fO)
am:
	yC = 0
	*(*uint8)(unsafe.Add(a, _consts[347])) = uint8(yC)
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[113]))) = d
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[114]))) = e
	yD = *(*int32)(unsafe.Add(a, _consts[348]))
	m.StepsLeft = b - 1
	yE = m.T0[yD].(func(*base.Module) int32)(m)
	a = m.M
	b = m.StepsLeft
	yF = m.ExcPending
	if yF != 0 {
		goto a
	}
	if yE == -1 {
		goto e7
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[114]))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[113]))) = d
	m.StepsLeft = b - 1
	Fn73(m, 13346792, 514)
	a = m.M
	b = m.StepsLeft
	yJ = m.ExcPending
	if yJ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn73(m, 13346820, 515)
	a = m.M
	b = m.StepsLeft
	yK = m.ExcPending
	if yK != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn72(m, 13346792)
	a = m.M
	b = m.StepsLeft
	yL = m.ExcPending
	if yL != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn72(m, 13346820)
	a = m.M
	b = m.StepsLeft
	yM = m.ExcPending
	if yM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[114]))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[113]))) = d
	md = 0
	m.StepsLeft = b - 1
	Fn4593(m, 13340920, 260, md, md)
	a = m.M
	b = m.StepsLeft
	yN = m.ExcPending
	if yN != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4573(m, 13340920, 261)
	a = m.M
	b = m.StepsLeft
	yO = m.ExcPending
	if yO != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[114]))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[113]))) = d
	yP = *(*int32)(unsafe.Add(a, _consts[202]))
	fP = yP
e8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if fP != 0 {
		goto e9
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[114]))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[113]))) = d
	cl = 0
	yR = *(*int32)(unsafe.Add(a, _consts[349]))
	yS = *(*int32)(unsafe.Add(a, _consts[350]))
	a6 = cl
	fQ = yR * 24
	cm = yS
	aj = cl
	a7 = cl
	ak = cl
fa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if fQ != 0 {
		goto fb
	}
	yY = 13340964
	yZ = *(*int32)(unsafe.Add(a, _consts[351]))
	m.StepsLeft = b - 1
	mj = Fn4991(m, yZ, (aj+ak+a6)<<2+12)
	a = m.M
	b = m.StepsLeft
	y0 = m.ExcPending
	if y0 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[351])) = mj
	cp = 2
	mk = mj + a6<<(uint(cp)%32)
	fR = 0
	*(*int32)(unsafe.Add(a, uint32(mk))) = fR
	fS = 4
	ml = mk + fS
	*(*int32)(unsafe.Add(a, _consts[352])) = ml
	mm = ml + ak<<(uint(cp)%32)
	*(*int32)(unsafe.Add(a, uint32(mm))) = fR
	mn = mm + fS
	*(*int32)(unsafe.Add(a, _consts[353])) = mn
	*(*int32)(unsafe.Add(a, uint32(mn+aj<<(uint(cp)%32)))) = fR
	y1 = 13340976
	y2 = *(*int32)(unsafe.Add(a, _consts[354]))
	mo = a7 << (uint(cp) % 32)
	m.StepsLeft = b - 1
	fT = Fn4991(m, y2, mo+fS)
	a = m.M
	b = m.StepsLeft
	y3 = m.ExcPending
	if y3 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[354])) = fT
	*(*int32)(unsafe.Add(a, uint32(mo+fT))) = 0
	y4 = *(*int32)(unsafe.Add(a, _consts[349]))
	y5 = *(*int32)(unsafe.Add(a, _consts[353]))
	y6 = *(*int32)(unsafe.Add(a, _consts[352]))
	y7 = *(*int32)(unsafe.Add(a, _consts[351]))
	y8 = *(*int32)(unsafe.Add(a, _consts[350]))
	cq = y8
	fU = y4 * 24
	cr = aj
	cs = a7
	ct = ak
	a8 = 0
fc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if fU != 0 {
		goto fd
	}
	ze = *(*int32)(unsafe.Add(a, _consts[355]))
	if ze == 0 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[114]))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[113]))) = d
	m.StepsLeft = b - 1
	mt = Fn4506(m, 13340920, 8705426, 8)
	a = m.M
	b = m.StepsLeft
	if mt == 0 {
		goto an
	}
	zf = *(*int32)(unsafe.Add(a, uint32(mt)))
	*(*int32)(unsafe.Add(a, _consts[257])) = zf
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[113]))) = d
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[114]))) = e
	mu = 0
	zg = *(*int32)(unsafe.Add(a, _consts[355]))
	m.StepsLeft = b - 1
	zh = Fn749(m, mu, zg, mu, 1)
	a = m.M
	b = m.StepsLeft
	zi = m.ExcPending
	if zi != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[257])) = 0
an:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[114]))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[113]))) = d
	m.StepsLeft = b - 1
	mv = Fn326(m, 8478527, 17)
	a = m.M
	b = m.StepsLeft
	if mv != 0 {
		goto fe
	}
	a9 = 0
ff:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[114]))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[113]))) = d
	mw = 0
	if a9 == mw {
		goto z
	}
	mx = int32(*(*uint8)(unsafe.Add(a, uint32(a9))))
	if mx == 0 {
		goto z
	}
	f2 = a9
	cu = a9
	A = mw
	cv = mx
fg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if base.B2i32(cv == 32)|base.B2i32(cv == 44) == 0 {
		goto fh
	}
	if A == 0 {
		goto fi
	}
	m.StepsLeft = b - 1
	Fn768(m, A, cu-A)
	a = m.M
	b = m.StepsLeft
	zj = m.ExcPending
	if zj != 0 {
		goto a
	}
fi:
	mz = 0
fj:
	mA = 1
	mB = f2 + mA
	zm = int32(*(*uint8)(unsafe.Add(a, uint32(mB))))
	f2 = mB
	cu = cu + mA
	A = mz
	cv = zm
	goto fg
ad:
	*(*int32)(unsafe.Add(a, _consts[325])) = 0
	goto ai
dK:
	lb = 58
	m.StepsLeft = b - 1
	lc = Fn17662(m, V, lb)
	a = m.M
	b = m.StepsLeft
	wz = int32(*(*uint8)(unsafe.Add(a, uint32(lc))))
	if wz == lb {
		goto fk
	}
	b6 = 0
fl:
	if b6 != 0 {
		goto fm
	}
	b7 = 0
fn:
	wB = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if wB != 0 {
		goto fo
	}
	ah = 8986334
fp:
	m.StepsLeft = b - 1
	ld = Fn17670(m, ah)
	a = m.M
	b = m.StepsLeft
	if ld == 0 {
		V = b7
		goto v
	}
	wC = m.G0
	eX = wC - 16
	m.G0 = eX
	m.StepsLeft = b - 1
	eY = Fn17512(m, ah, eX+12, 30233116, 30233120, 1)
	a = m.M
	b = m.StepsLeft
	le = -1
	if eY == le {
		goto fq
	}
	eZ = *(*int32)(unsafe.Add(a, _consts[300]))
	lf = 0
	lg = -1
	if eY != -2 {
		goto fr
	}
fs:
	wE = m.G0
	e0 = wE - 16
	m.G0 = e0
	m.StepsLeft = b - 1
	lh = Fn17512(m, eZ, e0+12, 30233116, 30233120, 1)
	a = m.M
	b = m.StepsLeft
	li = -1
	if lh == li {
		goto ft
	}
	wF = *(*int32)(unsafe.Add(a, _consts[300]))
	m.StepsLeft = b - 1
	wG = Fn17507(m, lh, wF, 67117056)
	a = m.M
	b = m.StepsLeft
	lj = wG
fu:
	m.G0 = e0 + 16
	b8 = lj
fv:
	if b8 < 0 {
		e9 = lg
		goto A
	}
	m.StepsLeft = b - 1
	r = Fn17681(m, 40)
	a = m.M
	b = m.StepsLeft
	if r != 0 {
		goto fw
	}
	ll = 0
fx:
	L = ll
ao:
	if L == 0 {
		e9 = lg
		goto A
	}
	wJ = *(*int32)(unsafe.Add(a, _consts[180]))
	lm = 0
	ai = lm
	W = lm
	e2 = lf
	b9 = lf
	e3 = -4
fy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ln = 0
	*(*int32)(unsafe.Add(a, _consts[180])) = ln
	m.StepsLeft = b - 1
	e4 = Fn17480(m, L)
	a = m.M
	b = m.StepsLeft
	if e4 == ln {
		N = ai
		goto B
	}
	if uint32(W) < uint32(b9) {
		goto fz
	}
	lo = b9 << 1
	if 1073741823 < uint32(lo) {
		N = ai
		goto B
	}
	lp = lo | 1
	m.StepsLeft = b - 1
	lq = Fn17684(m, ai, lp<<2)
	a = m.M
	b = m.StepsLeft
	if lq == 0 {
		N = ai
		goto B
	}
	ca = lq
	lr = lp
fA:
	m.StepsLeft = b - 1
	wK = Fn17670(m, e4+9)
	a = m.M
	b = m.StepsLeft
	e5 = wK + 17
	m.StepsLeft = b - 1
	e6 = Fn17681(m, e5)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ca+W<<2))) = e6
	if e6 != 0 {
		goto fB
	}
	N = ca
B:
	wL = *(*int32)(unsafe.Add(a, uint32(L)))
	wM = *(*int32)(unsafe.Add(a, uint32(L)+16))
	m.StepsLeft = b - 1
	Fn17682(m, wM)
	a = m.M
	b = m.StepsLeft
	wN = *(*int32)(unsafe.Add(a, uint32(L)+32))
	m.StepsLeft = b - 1
	Fn17682(m, wN)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn17682(m, L)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	wO = Fn17497(m, wL)
	a = m.M
	b = m.StepsLeft
	wP = *(*int32)(unsafe.Add(a, _consts[180]))
	if wP == 0 {
		goto fC
	}
	e7 = 0
	if base.B2i32(N == e7)|base.B2i32(W == e7) == e7 {
		goto fD
	}
fE:
	m.StepsLeft = b - 1
	Fn17682(m, N)
	a = m.M
	b = m.StepsLeft
	lv = -1
fF:
	fa = lv
fG:
	m.G0 = eX + 16
	if fa <= 0 {
		V = b7
		goto v
	}
	lw = 0
	fb = lw
	fc = fa
	fd = lw
	z = b5
fH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lx = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[356])))
	if fc == 0 {
		goto fI
	}
	cb = fd + lx
	wS = *(*int32)(unsafe.Add(a, uint32(cb)))
	ly = wS + 9
	m.StepsLeft = b - 1
	wT = Fn17670(m, ly)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	cc = Fn17658(m, ly, 46, wT+1)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(f)+108)) = cc
	if cc == 0 {
		fr = cb
		fs = z
		goto ap
	}
	fe = int32(*(*uint8)(unsafe.Add(a, uint32(cc))))
	lz = int32(*(*uint8)(unsafe.Add(a, _consts[357])))
	if base.B2i32(fe == 0)|base.B2i32(fe != lz) != 0 {
		fi = fe
		fj = lz
		goto aq
	}
	ff = cc + 1
	fg = 8608274
fJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fh = int32(*(*uint8)(unsafe.Add(a, uint32(fg))))
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(ff))))
	if cd == 0 {
		fi = cd
		fj = fh
		goto aq
	}
	lA = 1
	if cd == fh {
		ff = ff + lA
		fg = fg + lA
		goto fJ
	}
	fi = cd
	fj = fh
aq:
	if fi-fj != 0 {
		fr = cb
		fs = z
		goto ap
	}
	lB = 0
	*(*int32)(unsafe.Add(a, _consts[320])) = lB
	*(*uint8)(unsafe.Add(a, _consts[319])) = uint8(lB)
	wU = *(*int32)(unsafe.Add(a, uint32(cb)))
	lC = wU + 9
	wV = int32(*(*uint8)(unsafe.Add(a, uint32(ah+ld-1))))
	if wV == 47 {
		goto fK
	}
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = lC
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = 47
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = ah
	m.StepsLeft = b - 1
	wY = Fn885(m, f+112, 4096, 8502529, f+16)
	a = m.M
	b = m.StepsLeft
	wZ = m.ExcPending
	if wZ != 0 {
		goto a
	}
fL:
	aV = f + 112
	m.StepsLeft = b - 1
	w0 = Fn17850(m, aV, f+4216, 0)
	a = m.M
	b = m.StepsLeft
	if w0 != 0 {
		cf = z
		goto C
	}
	w1 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[358])))
	if w1&61440 != 32768 {
		cf = z
		goto C
	}
	fk = 8540907
	lD = 0
	w2 = int32(*(*int8)(unsafe.Add(a, _consts[318])))
	m.StepsLeft = b - 1
	w3 = Fn17656(m, 8765306, w2, 4)
	a = m.M
	b = m.StepsLeft
	if w3 == lD {
		goto fM
	}
	aW = int32(*(*uint8)(unsafe.Add(a, _consts[318])))
	w4 = base.B2i32(aW == 114)
	if aW == 114 {
		goto fN
	}
	lE = 268435456
fO:
	m.StepsLeft = b - 1
	w5 = Fn17661(m, fk, 43)
	a = m.M
	b = m.StepsLeft
	if w5 != 0 {
		goto fP
	}
	fl = lE
fQ:
	m.StepsLeft = b - 1
	w6 = Fn17661(m, fk, 120)
	a = m.M
	b = m.StepsLeft
	if w6 != 0 {
		goto fR
	}
	fm = fl
fS:
	if aW == 114 {
		goto fT
	}
	fn = fm | 4096
fU:
	if aW == 119 {
		goto fV
	}
	lF = fn
fW:
	w7 = m.G0
	fo = w7 - 16
	m.G0 = fo
	m.StepsLeft = b - 1
	lG = Fn17512(m, aV, fo+12, 30233116, 30233120, 1)
	a = m.M
	b = m.StepsLeft
	lH = -1
	if lG == lH {
		goto fX
	}
	w8 = *(*int32)(unsafe.Add(a, _consts[300]))
	m.StepsLeft = b - 1
	w9 = Fn17507(m, lG, w8, lF|base.B2i32(aW == 97))
	a = m.M
	b = m.StepsLeft
	ce = w9
fY:
	m.G0 = fo + 16
	if ce < 0 {
		fp = lD
		goto ar
	}
	m.StepsLeft = b - 1
	lI = Fn17608(m, ce, fk)
	a = m.M
	b = m.StepsLeft
	if lI != 0 {
		fp = lI
		goto ar
	}
	m.StepsLeft = b - 1
	xa = Fn17497(m, ce)
	a = m.M
	b = m.StepsLeft
	fp = 0
ar:
	fq = fp
fZ:
	if fq == 0 {
		cf = z
		goto C
	}
	lJ = f + 40
	m.StepsLeft = b - 1
	Fn547(m, lJ, fq, aV)
	a = m.M
	b = m.StepsLeft
	xb = m.ExcPending
	if xb != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	xc = Fn1441(m, lJ, 1, 0, 512, 13346748)
	a = m.M
	b = m.StepsLeft
	xd = m.ExcPending
	if xd != 0 {
		goto a
	}
	if xc == 0 {
		goto f0
	}
	lL = z
f1:
	m.StepsLeft = b - 1
	Fn556(m, f+40)
	a = m.M
	b = m.StepsLeft
	xh = m.ExcPending
	if xh != 0 {
		goto a
	}
	cf = lL
C:
	xi = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[356])))
	fr = xi + fb<<2
	fs = cf
ap:
	xj = *(*int32)(unsafe.Add(a, uint32(fr)))
	m.StepsLeft = b - 1
	Fn17682(m, xj)
	a = m.M
	b = m.StepsLeft
	lM = 1
	fb = fb + lM
	fc = fc - lM
	fd = fd + 4
	z = fs
	goto fH
fk:
	b6 = lc
	goto fl
fm:
	wA = 0
	*(*uint8)(unsafe.Add(a, uint32(b6))) = uint8(wA)
	b7 = b6 + 1
	goto fn
fo:
	ah = V
	goto fp
fq:
	*(*int32)(unsafe.Add(a, _consts[180])) = 44
	fa = le
	goto fG
A:
	lv = e9
	goto fF
f2:
	m.StepsLeft = b - 1
	wH = Fn17507(m, eY, eZ, 67117056)
	a = m.M
	b = m.StepsLeft
	b8 = wH
	goto fv
fr:
	wD = int32(*(*uint8)(unsafe.Add(a, uint32(eZ))))
	if wD != 47 {
		goto f2
	}
	goto fs
ft:
	*(*int32)(unsafe.Add(a, _consts[180])) = 44
	lj = li
	goto fu
fw:
	m.StepsLeft = b - 1
	e1 = Fn17681(m, 4096)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = e1
	if e1 == 0 {
		goto f3
	}
	m.StepsLeft = b - 1
	lk = Fn17501(m, b8, e1, 4096, 0, r+28)
	a = m.M
	b = m.StepsLeft
	if lk != 0 {
		goto f4
	}
	*(*int64)(unsafe.Add(a, uint32(r)+32)) = 4294967296
	*(*int64)(unsafe.Add(a, uint32(r)+20)) = 17592186044416
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(r))) = b8
	ll = r
	goto fx
f3:
	m.StepsLeft = b - 1
	Fn17682(m, r)
	a = m.M
	b = m.StepsLeft
	L = 0
	goto ao
f4:
	wI = *(*int32)(unsafe.Add(a, uint32(r)+16))
	m.StepsLeft = b - 1
	Fn17682(m, wI)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn17682(m, r)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[180])) = lk
	L = 0
	goto ao
fC:
	*(*int32)(unsafe.Add(a, _consts[180])) = wJ
	m.StepsLeft = b - 1
	Fn17651(m, N, W, 4, 513)
	a = m.M
	b = m.StepsLeft
	wR = m.ExcPending
	if wR != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[356]))) = N
	e9 = W
	goto A
fB:
	if e5 != 0 {
		goto f5
	}
f6:
	lu = 1
	ai = ca
	W = W + lu
	e2 = e2 - lu
	b9 = lr
	e3 = e3 + 4
	goto fy
fz:
	ca = ai
	lr = b9
	goto fA
fD:
	e8 = N + e3
	ls = e2
f7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	wQ = *(*int32)(unsafe.Add(a, uint32(e8)))
	m.StepsLeft = b - 1
	Fn17682(m, wQ)
	a = m.M
	b = m.StepsLeft
	lt = ls + 1
	if lt != 0 {
		e8 = e8 - 4
		ls = lt
		goto f7
	}
	goto fE
f5:
	base.MemoryCopy(m, e6, e4, e5)
	goto f6
fI:
	m.StepsLeft = b - 1
	Fn17682(m, lx)
	a = m.M
	b = m.StepsLeft
	V = b7
	b5 = z
	goto v
fK:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = lC
	*(*int32)(unsafe.Add(a, uint32(f))) = ah
	m.StepsLeft = b - 1
	wW = Fn885(m, f+112, 4096, 8502477, f)
	a = m.M
	b = m.StepsLeft
	wX = m.ExcPending
	if wX != 0 {
		goto a
	}
	goto fL
fM:
	*(*int32)(unsafe.Add(a, _consts[180])) = 28
	fq = 0
	goto fZ
fN:
	lE = 67108864
	goto fO
fP:
	fl = 335544320
	goto fQ
fR:
	fm = fl | 16384
	goto fS
fT:
	fn = fm
	goto fU
fV:
	lF = fn | 32768
	goto fW
fX:
	*(*int32)(unsafe.Add(a, _consts[180])) = 44
	ce = lH
	goto fY
f0:
	m.StepsLeft = b - 1
	lK = Fn17670(m, aV)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	xe = Fn4994(m, aV, lK)
	a = m.M
	b = m.StepsLeft
	xf = m.ExcPending
	if xf != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+108)) = xe
	m.StepsLeft = b - 1
	Fn70(m, f+80, f+108)
	a = m.M
	b = m.StepsLeft
	xg = m.ExcPending
	if xg != 0 {
		goto a
	}
	lL = lK + z + 2
	goto f1
ae:
	m.StepsLeft = b - 1
	Fn72(m, f+80)
	a = m.M
	b = m.StepsLeft
	xw = m.ExcPending
	if xw != 0 {
		goto a
	}
	goto ai
dL:
	m.StepsLeft = b - 1
	xl = Fn17670(m, ft)
	a = m.M
	b = m.StepsLeft
	cg = xl + 1
	goto dM
dN:
	xn = 0
	*(*uint8)(unsafe.Add(a, uint32(lN))) = uint8(xn)
	goto dO
dQ:
	lP = 8980798
	m.StepsLeft = b - 1
	fv = Fn17674(m, fu, u)
	a = m.M
	b = m.StepsLeft
	if fv == u {
		goto f8
	}
	m.StepsLeft = b - 1
	xp = Fn17669(m, fu+fv, lP, u-fv)
	a = m.M
	b = m.StepsLeft
f9:
	xq = *(*int32)(unsafe.Add(a, _consts[326]))
	fw = xq
	goto dR
f8:
	m.StepsLeft = b - 1
	xo = Fn17670(m, lP)
	a = m.M
	b = m.StepsLeft
	goto f9
dS:
	m.StepsLeft = b - 1
	xr = Fn17670(m, lQ)
	a = m.M
	b = m.StepsLeft
	goto dT
dU:
	fy = 8980798
	goto dV
dW:
	m.StepsLeft = b - 1
	xu = Fn17670(m, fy)
	a = m.M
	b = m.StepsLeft
	goto dX
eI:
	fA = 0
	*(*uint8)(unsafe.Add(a, _consts[319])) = uint8(fA)
	*(*int32)(unsafe.Add(a, _consts[320])) = fA
	m.StepsLeft = b - 1
	xx = Fn1451(m, lS, 1, fA, 512, 13346748)
	a = m.M
	b = m.StepsLeft
	xy = m.ExcPending
	if xy != 0 {
		goto a
	}
	goto eJ
eK:
	x5 = int32(*(*uint8)(unsafe.Add(a, _consts[359])))
	x6 = *(*int32)(unsafe.Add(a, _consts[360]))
	lW = x5 ^ 1 | base.B2i32(x6 != 0)
	goto eL
eM:
	ym = *(*int32)(unsafe.Add(a, _consts[361]))
	if ym != 0 {
		goto eO
	}
	goto eN
eP:
	yo = *(*int32)(unsafe.Add(a, _consts[361]))
	if yo != 0 {
		goto eR
	}
	goto eQ
eS:
	yq = *(*int32)(unsafe.Add(a, _consts[361]))
	if yq != 0 {
		goto eU
	}
	goto eT
eV:
	lZ = 13430772
	l1 = lZ + fE
	aY = 64 - fE
	if uint32(aX) < uint32(aY) {
		goto ga
	}
	if aY != 0 {
		goto gb
	}
gc:
	m.StepsLeft = b - 1
	yu = Fn3180(m, lX, lZ, 64)
	a = m.M
	b = m.StepsLeft
	fF = ci + aY
	aZ = aX - aY
	goto eW
ga:
	base.MemoryCopy(m, l1, ci, aX)
	goto ak
gb:
	base.MemoryCopy(m, l1, ci, aY)
	goto gc
eX:
	l2 = fF
	fG = aZ
	goto eY
eZ:
	l5 = 13430772
	l6 = l5 + fI
	a1 = 64 - fI
	if uint32(a0) < uint32(a1) {
		goto gd
	}
	if a1 != 0 {
		goto ge
	}
gf:
	m.StepsLeft = b - 1
	yx = Fn3180(m, l3, l5, 64)
	a = m.M
	b = m.StepsLeft
	fJ = cj + a1
	a2 = a0 - a1
	goto e0
gd:
	base.MemoryCopy(m, l6, cj, a0)
	goto al
ge:
	base.MemoryCopy(m, l6, cj, a1)
	goto gf
e1:
	l7 = fJ
	fK = a2
	goto e2
e3:
	ma = 13430772
	mb = ma + fM
	a4 = 64 - fM
	if uint32(a3) < uint32(a4) {
		goto gg
	}
	if a4 != 0 {
		goto gh
	}
gi:
	m.StepsLeft = b - 1
	yA = Fn3180(m, l8, ma, 64)
	a = m.M
	b = m.StepsLeft
	fN = ck + a4
	a5 = a3 - a4
	goto e4
gg:
	base.MemoryCopy(m, mb, ck, a3)
	goto am
gh:
	base.MemoryCopy(m, mb, ck, a4)
	goto gi
e5:
	mc = fN
	fO = a5
	goto e6
e7:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[114]))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[113]))) = d
	yG = *(*int32)(unsafe.Add(a, _consts[194]))
	m.StepsLeft = b - 1
	yH = Fn17636(m, 8953371, 32, 1, yG)
	a = m.M
	b = m.StepsLeft
	yI = m.ExcPending
	if yI != 0 {
		goto a
	}
	goto G
e9:
	yQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	fP = yQ
	goto e8
fb:
	yT = int32(*(*uint8)(unsafe.Add(a, uint32(cm+8))))
	if yT != 0 {
		goto gj
	}
	me = a6
	mf = aj
	mg = a7
	mh = ak
gk:
	mi = 24
	a6 = me
	fQ = fQ - mi
	cm = cm + mi
	aj = mf
	a7 = mg
	ak = mh
	goto fa
gj:
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	yU = *(*int32)(unsafe.Add(a, uint32(cn)+80))
	co = 0
	yV = *(*int32)(unsafe.Add(a, uint32(cn)+40))
	yW = *(*int32)(unsafe.Add(a, uint32(cn)+68))
	yX = *(*int32)(unsafe.Add(a, uint32(cn)+36))
	me = a6 + base.B2i32(yX != co)
	mf = aj + base.B2i32(yW != co)
	mg = a7 + base.B2i32(yU != co)
	mh = ak + base.B2i32(yV != co)
	goto gk
fd:
	y9 = int32(*(*uint8)(unsafe.Add(a, uint32(cq+8))))
	if y9 == 0 {
		fY = cr
		fZ = cs
		f0 = ct
		f1 = a8
		goto as
	}
	O = *(*int32)(unsafe.Add(a, uint32(cq)))
	za = *(*int32)(unsafe.Add(a, uint32(O)+36))
	if za != 0 {
		goto gl
	}
	fV = a8
gm:
	zb = *(*int32)(unsafe.Add(a, uint32(O)+40))
	if zb != 0 {
		goto gn
	}
	fW = ct
gp:
	zc = *(*int32)(unsafe.Add(a, uint32(O)+68))
	if zc != 0 {
		goto gq
	}
	fX = cr
gr:
	zd = *(*int32)(unsafe.Add(a, uint32(O)+80))
	if zd == 0 {
		fY = fX
		fZ = cs
		f0 = fW
		f1 = fV
		goto as
	}
	mr = cs - 1
	*(*int32)(unsafe.Add(a, uint32(fT+mr<<2))) = O
	fY = fX
	fZ = mr
	f0 = fW
	f1 = fV
as:
	ms = 24
	cq = cq + ms
	fU = fU - ms
	cr = fY
	cs = fZ
	ct = f0
	a8 = f1
	goto fc
gl:
	*(*int32)(unsafe.Add(a, uint32(y7+a8<<2))) = O
	fV = a8 + 1
	goto gm
gn:
	mp = ct - 1
	*(*int32)(unsafe.Add(a, uint32(y6+mp<<2))) = O
	fW = mp
	goto gp
gq:
	mq = cr - 1
	*(*int32)(unsafe.Add(a, uint32(y5+mq<<2))) = O
	fX = mq
	goto gr
fe:
	a9 = mv + 16
	goto ff
z:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[114]))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[113]))) = d
	m.StepsLeft = b - 1
	mC = Fn4506(m, 13340920, 8656208, 4)
	a = m.M
	b = m.StepsLeft
	if mC != 0 {
		goto gs
	}
gt:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[114]))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[113]))) = d
	mE = *(*int32)(unsafe.Add(a, _consts[142]))
	if mE == 0 {
		goto at
	}
	zn = 13430948
	mF = *(*int32)(unsafe.Add(a, _consts[204]))
	*(*int32)(unsafe.Add(a, _consts[204])) = mF + mE<<1
	mG = 8525991
	mH = 8675145
	zo = int32(*(*uint8)(unsafe.Add(a, _consts[293])))
	if zo != 0 {
		goto gu
	}
	f3 = 13430748
	m.StepsLeft = b - 1
	zp = Fn17670(m, mG)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn3177(m, f3, mG, zp)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	zq = Fn17670(m, mH)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn3177(m, f3, mH, zq)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn3177(m, f3, zn, 4)
	a = m.M
	b = m.StepsLeft
gu:
	*(*int32)(unsafe.Add(a, _consts[175])) = mF
	zr = 13430952
	mI = *(*int32)(unsafe.Add(a, _consts[203]))
	zs = *(*int32)(unsafe.Add(a, _consts[142]))
	*(*int32)(unsafe.Add(a, _consts[203])) = mI + zs<<1
	mJ = 8525991
	mK = 8675180
	zt = int32(*(*uint8)(unsafe.Add(a, _consts[293])))
	if zt != 0 {
		goto gv
	}
	f4 = 13430748
	m.StepsLeft = b - 1
	zu = Fn17670(m, mJ)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn3177(m, f4, mJ, zu)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	zv = Fn17670(m, mK)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn3177(m, f4, mK, zv)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn3177(m, f4, zr, 4)
	a = m.M
	b = m.StepsLeft
gv:
	*(*int32)(unsafe.Add(a, _consts[174])) = mI
	zw = 13435276
	mL = int32(*(*uint8)(unsafe.Add(a, _consts[281])))
	zx = int32(*(*uint8)(unsafe.Add(a, uint32(mL)+uint32(_consts[266]))))
	mM = *(*int32)(unsafe.Add(a, _consts[228]))
	zy = int32(*(*uint8)(unsafe.Add(a, uint32(mM+mL<<2)+2)))
	if zy&128 == 0 {
		goto au
	}
	zz = int32(*(*uint8)(unsafe.Add(a, _consts[285])))
	zA = int32(*(*uint8)(unsafe.Add(a, _consts[286])))
	if uint32(zA) <= uint32(zz) {
		goto au
	}
	zB = int32(*(*uint8)(unsafe.Add(a, _consts[286])))
	zC = int32(*(*uint8)(unsafe.Add(a, _consts[285])))
	*(*uint8)(unsafe.Add(a, _consts[286])) = uint8(zC)
	*(*uint8)(unsafe.Add(a, _consts[285])) = uint8(zB)
	Cu = *(*int64)(unsafe.Add(a, _consts[287]))
	*(*int64)(unsafe.Add(a, _consts[287])) = base.I64_rotl(Cu, int64(32))
au:
	zD = *(*int32)(unsafe.Add(a, _consts[226]))
	mN = 2
	zE = *(*int32)(unsafe.Add(a, uint32(mM+zx<<(uint(mN)%32))))
	m.StepsLeft = b - 1
	zF = Fn4353(m, zE, zw)
	a = m.M
	b = m.StepsLeft
	zG = *(*int32)(unsafe.Add(a, uint32(zD+zF<<(uint(mN)%32))))
	*(*int32)(unsafe.Add(a, _consts[284])) = zG
	zH = 13434816
	mO = int32(*(*uint8)(unsafe.Add(a, _consts[265])))
	zI = int32(*(*uint8)(unsafe.Add(a, uint32(mO)+uint32(_consts[266]))))
	mP = *(*int32)(unsafe.Add(a, _consts[228]))
	zJ = int32(*(*uint8)(unsafe.Add(a, uint32(mP+mO<<2)+2)))
	if zJ&128 == 0 {
		goto av
	}
	zK = int32(*(*uint8)(unsafe.Add(a, _consts[267])))
	zL = int32(*(*uint8)(unsafe.Add(a, _consts[268])))
	if uint32(zL) <= uint32(zK) {
		goto av
	}
	zM = int32(*(*uint8)(unsafe.Add(a, _consts[268])))
	zN = int32(*(*uint8)(unsafe.Add(a, _consts[267])))
	*(*uint8)(unsafe.Add(a, _consts[268])) = uint8(zN)
	*(*uint8)(unsafe.Add(a, _consts[267])) = uint8(zM)
	Cv = *(*int64)(unsafe.Add(a, _consts[269]))
	*(*int64)(unsafe.Add(a, _consts[269])) = base.I64_rotl(Cv, int64(32))
av:
	zO = *(*int32)(unsafe.Add(a, _consts[226]))
	mQ = 2
	zP = *(*int32)(unsafe.Add(a, uint32(mP+zI<<(uint(mQ)%32))))
	m.StepsLeft = b - 1
	zQ = Fn4353(m, zP, zH)
	a = m.M
	b = m.StepsLeft
	zR = *(*int32)(unsafe.Add(a, uint32(zO+zQ<<(uint(mQ)%32))))
	*(*int32)(unsafe.Add(a, _consts[270])) = zR
	zS = 13434844
	mR = int32(*(*uint8)(unsafe.Add(a, _consts[271])))
	zT = int32(*(*uint8)(unsafe.Add(a, uint32(mR)+uint32(_consts[266]))))
	mS = *(*int32)(unsafe.Add(a, _consts[228]))
	zU = int32(*(*uint8)(unsafe.Add(a, uint32(mS+mR<<2)+2)))
	if zU&128 == 0 {
		goto aw
	}
	zV = int32(*(*uint8)(unsafe.Add(a, _consts[272])))
	zW = int32(*(*uint8)(unsafe.Add(a, _consts[273])))
	if uint32(zW) <= uint32(zV) {
		goto aw
	}
	zX = int32(*(*uint8)(unsafe.Add(a, _consts[273])))
	zY = int32(*(*uint8)(unsafe.Add(a, _consts[272])))
	*(*uint8)(unsafe.Add(a, _consts[273])) = uint8(zY)
	*(*uint8)(unsafe.Add(a, _consts[272])) = uint8(zX)
	Cw = *(*int64)(unsafe.Add(a, _consts[274]))
	*(*int64)(unsafe.Add(a, _consts[274])) = base.I64_rotl(Cw, int64(32))
aw:
	zZ = *(*int32)(unsafe.Add(a, _consts[226]))
	mT = 2
	z0 = *(*int32)(unsafe.Add(a, uint32(mS+zT<<(uint(mT)%32))))
	m.StepsLeft = b - 1
	z1 = Fn4353(m, z0, zS)
	a = m.M
	b = m.StepsLeft
	z2 = *(*int32)(unsafe.Add(a, uint32(zZ+z1<<(uint(mT)%32))))
	*(*int32)(unsafe.Add(a, _consts[275])) = z2
	z3 = 13434872
	mU = int32(*(*uint8)(unsafe.Add(a, _consts[276])))
	z4 = int32(*(*uint8)(unsafe.Add(a, uint32(mU)+uint32(_consts[266]))))
	mV = *(*int32)(unsafe.Add(a, _consts[228]))
	z5 = int32(*(*uint8)(unsafe.Add(a, uint32(mV+mU<<2)+2)))
	if z5&128 == 0 {
		goto ax
	}
	z6 = int32(*(*uint8)(unsafe.Add(a, _consts[277])))
	z7 = int32(*(*uint8)(unsafe.Add(a, _consts[278])))
	if uint32(z7) <= uint32(z6) {
		goto ax
	}
	z8 = int32(*(*uint8)(unsafe.Add(a, _consts[278])))
	z9 = int32(*(*uint8)(unsafe.Add(a, _consts[277])))
	*(*uint8)(unsafe.Add(a, _consts[278])) = uint8(z9)
	*(*uint8)(unsafe.Add(a, _consts[277])) = uint8(z8)
	Cx = *(*int64)(unsafe.Add(a, _consts[279]))
	*(*int64)(unsafe.Add(a, _consts[279])) = base.I64_rotl(Cx, int64(32))
ax:
	Aa = *(*int32)(unsafe.Add(a, _consts[226]))
	mW = 2
	Ab = *(*int32)(unsafe.Add(a, uint32(mV+z4<<(uint(mW)%32))))
	m.StepsLeft = b - 1
	Ac = Fn4353(m, Ab, z3)
	a = m.M
	b = m.StepsLeft
	Ad = *(*int32)(unsafe.Add(a, uint32(Aa+Ac<<(uint(mW)%32))))
	*(*int32)(unsafe.Add(a, _consts[280])) = Ad
	f5 = *(*int32)(unsafe.Add(a, _consts[231]))
	Ae = *(*int32)(unsafe.Add(a, uint32(f5)+8))
	Af = *(*int32)(unsafe.Add(a, uint32(f5)+16))
	Ag = *(*int32)(unsafe.Add(a, uint32(f5)+20))
	cw = Af
	f6 = Ag
gw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if f6 != 0 {
		goto gx
	}
	mY = *(*int32)(unsafe.Add(a, _consts[232]))
	mZ = *(*int32)(unsafe.Add(a, uint32(mY)+16))
	Aj = *(*int32)(unsafe.Add(a, uint32(mY)+20))
	ba = mZ
gy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ba == mZ+Aj*24 {
		goto at
	}
	Ak = int32(*(*uint8)(unsafe.Add(a, uint32(ba)+8)))
	if Ak == 0 {
		goto ay
	}
	m0 = *(*int32)(unsafe.Add(a, uint32(ba)))
	Al = *(*int32)(unsafe.Add(a, uint32(m0)+64))
	Am = *(*int32)(unsafe.Add(a, uint32(m0)+60))
	cx = Am
	f7 = Al * 24
gz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if f7 == 0 {
		goto ay
	}
	An = int32(*(*uint8)(unsafe.Add(a, uint32(cx+8))))
	if An != 0 {
		goto gA
	}
gB:
	m2 = 24
	cx = cx + m2
	f7 = f7 - m2
	goto gz
gC:
	if A != 0 {
		goto gD
	}
gE:
	zl = *(*int32)(unsafe.Add(a, _consts[231]))
	m.StepsLeft = b - 1
	Fn4524(m, zl)
	a = m.M
	b = m.StepsLeft
	goto z
fh:
	if cv == 0 {
		goto gC
	}
	if A != 0 {
		goto gF
	}
	my = f2
gG:
	mz = my
	goto fj
gF:
	my = A
	goto gG
gD:
	m.StepsLeft = b - 1
	Fn768(m, A, cu-A)
	a = m.M
	b = m.StepsLeft
	zk = m.ExcPending
	if zk != 0 {
		goto a
	}
	goto gE
gs:
	mD = *(*int32)(unsafe.Add(a, uint32(mC)))
	*(*int32)(unsafe.Add(a, uint32(mD)+44)) = 11231
	*(*int32)(unsafe.Add(a, uint32(mD)+48)) = 8885622
	goto gt
at:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[114]))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[113]))) = d
	Ap = *(*int32)(unsafe.Add(a, _consts[203]))
	cy = Ap << 2
	if cy == 0 {
		goto az
	}
	m3 = *(*int32)(unsafe.Add(a, _consts[232]))
	Aq = *(*int32)(unsafe.Add(a, uint32(m3)+20))
	Ar = *(*int32)(unsafe.Add(a, uint32(m3)+16))
	As = *(*int32)(unsafe.Add(a, _consts[231]))
	At = *(*int32)(unsafe.Add(a, uint32(As)+24))
	cz = Ar
	cA = At
	f8 = Aq * 24
gH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if f8 != 0 {
		goto gI
	}
	m6 = cA * cy
	m.StepsLeft = b - 1
	m7 = Fn4934(m, m6)
	a = m.M
	b = m.StepsLeft
	Ax = m.ExcPending
	if Ax != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[362])) = m6
	*(*int32)(unsafe.Add(a, _consts[363])) = m7
	m8 = *(*int32)(unsafe.Add(a, _consts[231]))
	Ay = *(*int32)(unsafe.Add(a, uint32(m8)+20))
	Az = *(*int32)(unsafe.Add(a, uint32(m8)+16))
	cB = Az
	B = m7
	f9 = Ay * 24
gJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if f9 != 0 {
		goto gK
	}
	nb = *(*int32)(unsafe.Add(a, _consts[232]))
	nc = *(*int32)(unsafe.Add(a, uint32(nb)+16))
	AE = *(*int32)(unsafe.Add(a, uint32(nb)+20))
	gc = B
	bc = nc
gL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bc == nc+AE*24 {
		goto az
	}
	AF = int32(*(*uint8)(unsafe.Add(a, uint32(bc)+8)))
	if AF == 0 {
		ng = gc
		goto aA
	}
	nd = *(*int32)(unsafe.Add(a, uint32(bc)))
	AG = *(*int32)(unsafe.Add(a, uint32(nd)+64))
	AH = *(*int32)(unsafe.Add(a, uint32(nd)+60))
	cC = AH
	C = gc
	gd = AG * 24
gM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if gd == 0 {
		ng = C
		goto aA
	}
	AI = int32(*(*uint8)(unsafe.Add(a, uint32(cC+8))))
	if AI == 0 {
		bd = C
		goto p
	}
	ge = *(*int32)(unsafe.Add(a, uint32(cC)))
	AJ = int32(*(*uint8)(unsafe.Add(a, uint32(ge))))
	if AJ != 1 {
		bd = C
		goto p
	}
	gf = *(*int32)(unsafe.Add(a, uint32(ge)+36))
	if gf&1 == 0 {
		goto gN
	}
	AK = *(*int32)(unsafe.Add(a, _consts[245]))
	ne = AK + gf
	AL = *(*int32)(unsafe.Add(a, uint32(ne)))
	if AL != 0 {
		bd = C
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(ne))) = C
gO:
	bd = C + cy
p:
	nf = 24
	cC = cC + nf
	C = bd
	gd = gd - nf
	goto gM
gx:
	Ah = int32(*(*uint8)(unsafe.Add(a, uint32(cw+8))))
	if Ah != 0 {
		goto gP
	}
gQ:
	cw = cw + (Ae<<1&8 ^ 24)
	f6 = f6 - 1
	goto gw
gP:
	mX = *(*int32)(unsafe.Add(a, uint32(cw)))
	Ai = *(*int32)(unsafe.Add(a, uint32(mX)+44))
	*(*int32)(unsafe.Add(a, uint32(mX)+44)) = Ai + 1
	goto gQ
ay:
	ba = ba + 24
	goto gy
gA:
	m1 = *(*int32)(unsafe.Add(a, uint32(cx)))
	Ao = *(*int32)(unsafe.Add(a, uint32(m1)+44))
	*(*int32)(unsafe.Add(a, uint32(m1)+44)) = Ao + 1
	goto gB
az:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[114]))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[113]))) = d
	AM = m.G0
	q = AM - 32
	m.G0 = q
	AN = *(*int32)(unsafe.Add(a, _consts[364]))
	gg = base.B2i32(AN != 0)
	*(*uint8)(unsafe.Add(a, uint32(q)+15)) = uint8(gg)
	AO = *(*int32)(unsafe.Add(a, _consts[216]))
	if AO != 1719 {
		goto gR
	}
	gh = gg
gS:
	AP = *(*int32)(unsafe.Add(a, _consts[217]))
	if AP != 1720 {
		goto gT
	}
	gi = gh
gU:
	AQ = *(*int32)(unsafe.Add(a, _consts[224]))
	if AQ != 0 {
		goto gV
	}
	nk = gi
gW:
	AR = *(*int32)(unsafe.Add(a, _consts[223]))
	if AR != 0 {
		goto gX
	}
gY:
	nl = 13430748
	cD = q + 15
	be = 1
	gj = *(*int32)(unsafe.Add(a, _consts[345]))
	nm = (gj + be) & 536870911
	*(*int32)(unsafe.Add(a, _consts[345])) = nm
	AT = *(*int32)(unsafe.Add(a, _consts[346]))
	*(*int32)(unsafe.Add(a, _consts[346])) = AT + base.B2i32(uint32(nm) < uint32(gj)) + 0
	gk = gj & 63
	if gk != 0 {
		goto gZ
	}
	gl = cD
	bg = be
g0:
	if uint32(bg) < 64 {
		goto g1
	}
	m.StepsLeft = b - 1
	AV = Fn3180(m, nl, gl, bg&-64)
	a = m.M
	b = m.StepsLeft
	np = AV
	gm = bg & 63
g2:
	if gm == 0 {
		goto aB
	}
	base.MemoryCopy(m, int32(13430772), np, gm)
aB:
	cE = 0
g3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*uint16)(unsafe.Add(a, uint32(q)+16)) = uint16(cE)
	if 256 <= base.I32_extend16_s(cE) {
		goto g4
	}
	A2 = *(*int32)(unsafe.Add(a, uint32(cE&255<<2)+uint32(_consts[365])))
	if A2 != 0 {
		goto g5
	}
g6:
	A6 = int32(*(*uint16)(unsafe.Add(a, uint32(q)+16)))
	cE = A6 + 1
	goto g3
gI:
	Au = int32(*(*uint8)(unsafe.Add(a, uint32(cz+8))))
	if Au != 0 {
		goto g7
	}
	m4 = cA
g8:
	m5 = 24
	cz = cz + m5
	cA = m4
	f8 = f8 - m5
	goto gH
g7:
	Av = *(*int32)(unsafe.Add(a, uint32(cz)))
	Aw = *(*int32)(unsafe.Add(a, uint32(Av)+68))
	m4 = Aw + cA
	goto g8
gK:
	AA = int32(*(*uint8)(unsafe.Add(a, uint32(cB+8))))
	if AA == 0 {
		bb = B
		goto q
	}
	ga = *(*int32)(unsafe.Add(a, uint32(cB)))
	AB = int32(*(*uint8)(unsafe.Add(a, uint32(ga))))
	if AB != 1 {
		bb = B
		goto q
	}
	gb = *(*int32)(unsafe.Add(a, uint32(ga)+36))
	if gb&1 == 0 {
		goto g9
	}
	AC = *(*int32)(unsafe.Add(a, _consts[245]))
	m9 = AC + gb
	AD = *(*int32)(unsafe.Add(a, uint32(m9)))
	if AD != 0 {
		bb = B
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(m9))) = B
ha:
	bb = B + cy
q:
	na = 24
	cB = cB + na
	B = bb
	f9 = f9 - na
	goto gJ
g9:
	if gb != 0 {
		bb = B
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(ga)+36)) = B
	goto ha
aA:
	gc = ng
	bc = bc + 24
	goto gL
gN:
	if gf != 0 {
		bd = C
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(ge)+36)) = C
	goto gO
gR:
	nh = gg | 2
	*(*uint8)(unsafe.Add(a, uint32(q)+15)) = uint8(nh)
	gh = nh
	goto gS
gT:
	ni = gh | 4
	*(*uint8)(unsafe.Add(a, uint32(q)+15)) = uint8(ni)
	gi = ni
	goto gU
gV:
	nj = gi | 8
	*(*uint8)(unsafe.Add(a, uint32(q)+15)) = uint8(nj)
	nk = nj
	goto gW
gX:
	AS = nk | 16
	*(*uint8)(unsafe.Add(a, uint32(q)+15)) = uint8(AS)
	goto gY
gZ:
	nn = 13430772
	no = nn + gk
	bf = 64 - gk
	if uint32(be) < uint32(bf) {
		goto hb
	}
	if bf != 0 {
		goto hc
	}
hd:
	m.StepsLeft = b - 1
	AU = Fn3180(m, nl, nn, 64)
	a = m.M
	b = m.StepsLeft
	gl = cD + bf
	bg = be - bf
	goto g0
hb:
	base.MemoryCopy(m, no, cD, be)
	goto aB
hc:
	base.MemoryCopy(m, no, cD, bf)
	goto hd
g1:
	np = gl
	gm = bg
	goto g2
he:
	A7 = *(*int32)(unsafe.Add(a, _consts[349]))
	A8 = *(*int32)(unsafe.Add(a, _consts[350]))
	cH = A8
	gA = A7 * 24
hf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if gA != 0 {
		goto hg
	}
	j = q + 16
	gJ = 13430748
	gK = 13430772
	nP = *(*int32)(unsafe.Add(a, _consts[345]))
	nQ = 63
	cI = nP & nQ
	Bi = 128
	*(*uint8)(unsafe.Add(a, uint32(cI)+uint32(_consts[366]))) = uint8(Bi)
	cJ = cI ^ nQ
	if 7 < uint32(cJ) {
		goto hh
	}
	if cJ != 0 {
		goto hi
	}
hj:
	nR = 64
	m.StepsLeft = b - 1
	Bj = Fn3180(m, gJ, gK, nR)
	a = m.M
	b = m.StepsLeft
	Bk = *(*int32)(unsafe.Add(a, _consts[345]))
	nS = 0
	nT = nR
	nU = Bk
hk:
	nV = nT - 8
	if nV != 0 {
		goto hl
	}
hm:
	nW = nU << 3
	*(*int32)(unsafe.Add(a, _consts[367])) = nW
	*(*int32)(unsafe.Add(a, _consts[345])) = nW
	Bl = *(*int32)(unsafe.Add(a, _consts[346]))
	*(*int32)(unsafe.Add(a, _consts[368])) = Bl
	m.StepsLeft = b - 1
	Bm = Fn3180(m, gJ, gK, 64)
	a = m.M
	b = m.StepsLeft
	Bn = *(*int32)(unsafe.Add(a, _consts[344]))
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(Bn)
	Bo = *(*int32)(unsafe.Add(a, _consts[344]))
	cK = 8
	Bp = int32(uint32(Bo) >> (uint(cK) % 32))
	*(*uint8)(unsafe.Add(a, uint32(j)+1)) = uint8(Bp)
	Bq = int32(*(*uint16)(unsafe.Add(a, _consts[369])))
	*(*uint8)(unsafe.Add(a, uint32(j)+2)) = uint8(Bq)
	Br = int32(*(*uint8)(unsafe.Add(a, _consts[370])))
	*(*uint8)(unsafe.Add(a, uint32(j)+3)) = uint8(Br)
	Bs = *(*int32)(unsafe.Add(a, _consts[371]))
	*(*uint8)(unsafe.Add(a, uint32(j)+4)) = uint8(Bs)
	Bt = *(*int32)(unsafe.Add(a, _consts[371]))
	Bu = int32(uint32(Bt) >> (uint(cK) % 32))
	*(*uint8)(unsafe.Add(a, uint32(j)+5)) = uint8(Bu)
	Bv = int32(*(*uint16)(unsafe.Add(a, _consts[372])))
	*(*uint8)(unsafe.Add(a, uint32(j)+6)) = uint8(Bv)
	Bw = int32(*(*uint8)(unsafe.Add(a, _consts[373])))
	*(*uint8)(unsafe.Add(a, uint32(j)+7)) = uint8(Bw)
	Bx = *(*int32)(unsafe.Add(a, _consts[343]))
	*(*uint8)(unsafe.Add(a, uint32(j)+8)) = uint8(Bx)
	By = *(*int32)(unsafe.Add(a, _consts[343]))
	Bz = int32(uint32(By) >> (uint(cK) % 32))
	*(*uint8)(unsafe.Add(a, uint32(j)+9)) = uint8(Bz)
	BA = int32(*(*uint16)(unsafe.Add(a, _consts[374])))
	*(*uint8)(unsafe.Add(a, uint32(j)+10)) = uint8(BA)
	BB = int32(*(*uint8)(unsafe.Add(a, _consts[375])))
	*(*uint8)(unsafe.Add(a, uint32(j)+11)) = uint8(BB)
	BC = *(*int32)(unsafe.Add(a, _consts[376]))
	*(*uint8)(unsafe.Add(a, uint32(j)+12)) = uint8(BC)
	BD = *(*int32)(unsafe.Add(a, _consts[376]))
	BE = int32(uint32(BD) >> (uint(cK) % 32))
	*(*uint8)(unsafe.Add(a, uint32(j)+13)) = uint8(BE)
	BF = int32(*(*uint16)(unsafe.Add(a, _consts[377])))
	*(*uint8)(unsafe.Add(a, uint32(j)+14)) = uint8(BF)
	BG = int32(*(*uint8)(unsafe.Add(a, _consts[378])))
	*(*uint8)(unsafe.Add(a, uint32(j)+15)) = uint8(BG)
	m.StepsLeft = b - 1
	Fn17655(m, gJ, 152)
	a = m.M
	b = m.StepsLeft
	cL = 13430912
	cM = j
	gL = 16
hn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if gL != 0 {
		goto ho
	}
	gN = 1
	*(*uint8)(unsafe.Add(a, _consts[293])) = uint8(gN)
	m.G0 = q + 32
	*(*uint8)(unsafe.Add(a, _consts[118])) = uint8(gN)
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[113]))) = d
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[114]))) = e
	*(*uint8)(unsafe.Add(a, _consts[379])) = uint8(gN)
	nX = *(*int32)(unsafe.Add(a, _consts[380]))
	if nX != 0 {
		goto hp
	}
hq:
	BN = *(*int32)(unsafe.Add(a, _consts[381]))
	*(*int32)(unsafe.Add(a, _consts[382])) = BN
	BO = *(*int32)(unsafe.Add(a, _consts[251]))
	m.StepsLeft = b - 1
	BP = m.T0[BO].(func(*base.Module, int32, int32, int32) int32)(m, 8538352, 19, 1)
	a = m.M
	b = m.StepsLeft
	BQ = m.ExcPending
	if BQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[383])) = BP
	nY = 0
hr:
	if nY != 0 {
		goto G
	}
	BR = 13434384
	BS = *(*int32)(unsafe.Add(a, _consts[384]))
	gO = c + 32
	*(*int32)(unsafe.Add(a, _consts[384])) = gO
	nZ = c + 24
	n0 = 0
	if 0|base.B2i32(nZ == n0) == n0 {
		goto hs
	}
	base.Wasm_trap_unreachable()
	for {
	}
ht:
	goto he
g4:
	nq = *(*int32)(unsafe.Add(a, _consts[231]))
	AW = *(*int32)(unsafe.Add(a, uint32(nq)+20))
	nr = *(*int32)(unsafe.Add(a, uint32(nq)+16))
	gn = AW * 24
	gp = nr
	gq = nr + 20
hu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if gn == 0 {
		goto ht
	}
	AX = int32(*(*uint8)(unsafe.Add(a, uint32(gp)+8)))
	if AX != 0 {
		goto hv
	}
hw:
	gv = 24
	gn = gn - gv
	gp = gp + gv
	gq = gq + gv
	goto hu
hv:
	ns = 13430748
	nt = *(*int32)(unsafe.Add(a, uint32(gq)))
	cF = nt + 16
	AY = *(*int32)(unsafe.Add(a, uint32(nt)+12))
	X = AY + 1
	gr = *(*int32)(unsafe.Add(a, _consts[345]))
	nu = (gr + X) & 536870911
	*(*int32)(unsafe.Add(a, _consts[345])) = nu
	AZ = *(*int32)(unsafe.Add(a, _consts[346]))
	*(*int32)(unsafe.Add(a, _consts[346])) = AZ + base.B2i32(uint32(nu) < uint32(gr)) + int32(uint32(X)>>29)
	gs = gr & 63
	if gs != 0 {
		goto hx
	}
	gt = cF
	bi = X
hy:
	if uint32(bi) < 64 {
		goto hz
	}
	m.StepsLeft = b - 1
	A1 = Fn3180(m, ns, gt, bi&-64)
	a = m.M
	b = m.StepsLeft
	nx = A1
	gu = bi & 63
hA:
	if gu == 0 {
		goto D
	}
	base.MemoryCopy(m, int32(13430772), nx, gu)
D:
	goto hw
hx:
	nv = 13430772
	nw = nv + gs
	bh = 64 - gs
	if uint32(X) < uint32(bh) {
		goto hB
	}
	if bh != 0 {
		goto hC
	}
hD:
	m.StepsLeft = b - 1
	A0 = Fn3180(m, ns, nv, 64)
	a = m.M
	b = m.StepsLeft
	gt = cF + bh
	bi = X - bh
	goto hy
hB:
	if X == 0 {
		goto D
	}
	base.MemoryCopy(m, nw, cF, X)
	goto D
hC:
	base.MemoryCopy(m, nw, cF, bh)
	goto hD
hz:
	nx = gt
	gu = bi
	goto hA
g5:
	ny = 13430748
	cG = q + 16
	bj = 2
	gw = *(*int32)(unsafe.Add(a, _consts[345]))
	nz = (gw + bj) & 536870911
	*(*int32)(unsafe.Add(a, _consts[345])) = nz
	A3 = *(*int32)(unsafe.Add(a, _consts[346]))
	*(*int32)(unsafe.Add(a, _consts[346])) = A3 + base.B2i32(uint32(nz) < uint32(gw)) + 0
	gx = gw & 63
	if gx != 0 {
		goto hE
	}
	gy = cG
	bl = bj
hF:
	if uint32(bl) < 64 {
		goto hG
	}
	m.StepsLeft = b - 1
	A5 = Fn3180(m, ny, gy, bl&-64)
	a = m.M
	b = m.StepsLeft
	nC = A5
	gz = bl & 63
hH:
	if gz == 0 {
		goto aC
	}
	base.MemoryCopy(m, int32(13430772), nC, gz)
aC:
	goto g6
hE:
	nA = 13430772
	nB = nA + gx
	bk = 64 - gx
	if uint32(bj) < uint32(bk) {
		goto hI
	}
	if bk != 0 {
		goto hJ
	}
hK:
	m.StepsLeft = b - 1
	A4 = Fn3180(m, ny, nA, 64)
	a = m.M
	b = m.StepsLeft
	gy = cG + bk
	bl = bj - bk
	goto hF
hI:
	base.MemoryCopy(m, nB, cG, bj)
	goto aC
hJ:
	base.MemoryCopy(m, nB, cG, bk)
	goto hK
hG:
	nC = gy
	gz = bl
	goto hH
hg:
	A9 = int32(*(*uint8)(unsafe.Add(a, uint32(cH+8))))
	if A9 == 0 {
		goto h
	}
	nD = 13430748
	nE = *(*int32)(unsafe.Add(a, uint32(cH)))
	bm = *(*int32)(unsafe.Add(a, uint32(nE)+20))
	m.StepsLeft = b - 1
	Ba = Fn17670(m, bm)
	a = m.M
	b = m.StepsLeft
	Y = Ba + 1
	gB = *(*int32)(unsafe.Add(a, _consts[345]))
	nF = (gB + Y) & 536870911
	*(*int32)(unsafe.Add(a, _consts[345])) = nF
	Bb = *(*int32)(unsafe.Add(a, _consts[346]))
	*(*int32)(unsafe.Add(a, _consts[346])) = Bb + base.B2i32(uint32(nF) < uint32(gB)) + int32(uint32(Y)>>29)
	gC = gB & 63
	if gC != 0 {
		goto hL
	}
	gD = bm
	bo = Y
hM:
	if uint32(bo) < 64 {
		goto hN
	}
	m.StepsLeft = b - 1
	Bd = Fn3180(m, nD, gD, bo&-64)
	a = m.M
	b = m.StepsLeft
	nI = Bd
	gE = bo & 63
hO:
	if gE == 0 {
		goto E
	}
	base.MemoryCopy(m, int32(13430772), nI, gE)
E:
	al = *(*int32)(unsafe.Add(a, uint32(nE)+48))
	if al == 0 {
		goto h
	}
	nJ = 13430748
	m.StepsLeft = b - 1
	Be = Fn17670(m, al)
	a = m.M
	b = m.StepsLeft
	Z = Be + 1
	gF = *(*int32)(unsafe.Add(a, _consts[345]))
	nK = (gF + Z) & 536870911
	*(*int32)(unsafe.Add(a, _consts[345])) = nK
	Bf = *(*int32)(unsafe.Add(a, _consts[346]))
	*(*int32)(unsafe.Add(a, _consts[346])) = Bf + base.B2i32(uint32(nK) < uint32(gF)) + int32(uint32(Z)>>29)
	gG = gF & 63
	if gG != 0 {
		goto hP
	}
	gH = al
	bq = Z
hQ:
	if uint32(bq) < 64 {
		goto hR
	}
	m.StepsLeft = b - 1
	Bh = Fn3180(m, nJ, gH, bq&-64)
	a = m.M
	b = m.StepsLeft
	nN = Bh
	gI = bq & 63
hS:
	if gI == 0 {
		goto h
	}
	base.MemoryCopy(m, int32(13430772), nN, gI)
h:
	nO = 24
	cH = cH + nO
	gA = gA - nO
	goto hf
hL:
	nG = 13430772
	nH = nG + gC
	bn = 64 - gC
	if uint32(Y) < uint32(bn) {
		goto hT
	}
	if bn != 0 {
		goto hU
	}
hV:
	m.StepsLeft = b - 1
	Bc = Fn3180(m, nD, nG, 64)
	a = m.M
	b = m.StepsLeft
	gD = bm + bn
	bo = Y - bn
	goto hM
hT:
	if Y == 0 {
		goto E
	}
	base.MemoryCopy(m, nH, bm, Y)
	goto E
hU:
	base.MemoryCopy(m, nH, bm, bn)
	goto hV
hN:
	nI = gD
	gE = bo
	goto hO
hP:
	nL = 13430772
	nM = nL + gG
	bp = 64 - gG
	if uint32(Z) < uint32(bp) {
		goto hW
	}
	if bp != 0 {
		goto hX
	}
hY:
	m.StepsLeft = b - 1
	Bg = Fn3180(m, nJ, nL, 64)
	a = m.M
	b = m.StepsLeft
	gH = al + bp
	bq = Z - bp
	goto hQ
hW:
	if Z == 0 {
		goto h
	}
	base.MemoryCopy(m, nM, al, Z)
	goto h
hX:
	base.MemoryCopy(m, nM, al, bp)
	goto hY
hR:
	nN = gH
	gI = bq
	goto hS
hh:
	nS = cI + 1
	nT = cJ
	nU = nP
	goto hk
hi:
	base.MemoryFill(m, cI+13430773, int32(0), cJ)
	goto hj
hl:
	base.MemoryFill(m, nS+gK, int32(0), nV)
	goto hm
ho:
	BH = int32(*(*uint8)(unsafe.Add(a, uint32(cM))))
	BI = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(BH)>>4))+uint32(_consts[385]))))
	*(*uint8)(unsafe.Add(a, uint32(cL))) = uint8(BI)
	gM = 1
	BJ = int32(*(*uint8)(unsafe.Add(a, uint32(cM))))
	BK = int32(*(*uint8)(unsafe.Add(a, uint32(BJ&15)+uint32(_consts[385]))))
	*(*uint8)(unsafe.Add(a, uint32(cL+gM))) = uint8(BK)
	cL = cL + 2
	cM = cM + gM
	gL = gL - gM
	goto hn
hp:
	*(*int32)(unsafe.Add(a, _consts[380])) = 0
	m.StepsLeft = b - 1
	BL = m.T0[nX].(func(*base.Module) int32)(m)
	a = m.M
	b = m.StepsLeft
	BM = m.ExcPending
	if BM != 0 {
		goto a
	}
	if BL != 0 {
		nY = -1
		goto hr
	}
	goto hq
hZ:
	n1 = 0
	v = BS
	D = e
	goto aI
hs:
	*(*int32)(unsafe.Add(a, uint32(gO)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(gO))) = nZ
	goto hZ
F:
	*(*int32)(unsafe.Add(a, _consts[384])) = v
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[113]))) = v
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[114]))) = D
	m.StepsLeft = b - 1
	Fn1420(m)
	a = m.M
	b = m.StepsLeft
	B2 = m.ExcPending
	if B2 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[114]))) = D
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[113]))) = v
	m.StepsLeft = b - 1
	Fn1361(m)
	a = m.M
	b = m.StepsLeft
	B3 = m.ExcPending
	if B3 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn1362(m)
	a = m.M
	b = m.StepsLeft
	B4 = m.ExcPending
	if B4 != 0 {
		goto a
	}
	B5 = 1
	*(*uint8)(unsafe.Add(a, _consts[112])) = uint8(B5)
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[113]))) = v
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[114]))) = D
	m.StepsLeft = b - 1
	Fn17423(m)
	a = m.M
	b = m.StepsLeft
	B6 = m.ExcPending
	if B6 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[114]))) = D
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[113]))) = v
	m.StepsLeft = b - 1
	Fn5005(m, 1, 0)
	a = m.M
	b = m.StepsLeft
	B7 = m.ExcPending
	if B7 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[114]))) = D
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[113]))) = v
	B8 = *(*int32)(unsafe.Add(a, _consts[190]))
	if B8 != 0 {
		goto aD
	}
	n5 = *(*int32)(unsafe.Add(a, _consts[187]))
	*(*int32)(unsafe.Add(a, _consts[189])) = n5
	m.StepsLeft = b - 1
	n6 = Fn4984(m, n5+1)
	a = m.M
	b = m.StepsLeft
	B9 = m.ExcPending
	if B9 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[190])) = n6
	Ca = *(*int32)(unsafe.Add(a, _consts[187]))
	n7 = Ca + 1
	if n7 == 0 {
		goto aD
	}
	Cb = *(*int32)(unsafe.Add(a, _consts[188]))
	base.MemoryCopy(m, n6, Cb, n7)
aD:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[114]))) = D
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[113]))) = v
	Cc = *(*int32)(unsafe.Add(a, _consts[246]))
	*(*int32)(unsafe.Add(a, _consts[252])) = Cc
	Cd = *(*int32)(unsafe.Add(a, _consts[247]))
	*(*int32)(unsafe.Add(a, _consts[251])) = Cd
	Ce = *(*int32)(unsafe.Add(a, _consts[248]))
	*(*int32)(unsafe.Add(a, _consts[253])) = Ce
	gW = n4
	goto r
aL:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[113]))) = v
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[114]))) = D
	m.StepsLeft = b - 1
	BT = Fn17670(m, cO)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	cP = Fn4506(m, 13346748, cO, BT)
	a = m.M
	b = m.StepsLeft
	if cP == 0 {
		goto h0
	}
	BU = int32(*(*uint8)(unsafe.Add(a, uint32(cP)+8)))
	if BU == 4 {
		goto h1
	}
	n3 = 0
	m.StepsLeft = b - 1
	BW = Fn4665(m, cP, n3)
	a = m.M
	b = m.StepsLeft
	BX = m.ExcPending
	if BX != 0 {
		goto a
	}
	gR = n3
	gS = BW
aE:
	*(*int32)(unsafe.Add(a, uint32(c+28))) = gS
	if gR != 0 {
		goto aF
	}
	BY = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if BY == 0 {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[114]))) = D
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[113]))) = v
	*(*int32)(unsafe.Add(a, uint32(c))) = cO
	BZ = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[386])))
	B0 = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[387])))
	m.StepsLeft = b - 1
	Fn4469(m, BZ, B0, c)
	a = m.M
	b = m.StepsLeft
	B1 = m.ExcPending
	if B1 != 0 {
		goto a
	}
aF:
	gQ = gQ + 4
	goto aK
h0:
	gR = -1
	gS = 0
	goto aE
h1:
	BV = *(*int32)(unsafe.Add(a, uint32(cP)))
	gR = 0
	gS = BV
	goto aE
aN:
	n8 = int32(Cy)
	m.G0 = c
	n9 = *(*int32)(unsafe.Add(a, uint32(n8+4)))
	gT = *(*int32)(unsafe.Add(a, uint32(n8)))
	oa = c + 24
	gU = 0
	ob = *(*int32)(unsafe.Add(a, uint32(gT)+4))
	if base.B2i32(ob == gU)|base.B2i32(oa == gU) == gU {
		goto h2
	}
	base.Wasm_trap_unreachable()
	for {
	}
h3:
	if gV != 0 {
		goto h4
	}
	m.StepsLeft = b - 1
	Fn17474(m, gT, n9)
	a = m.M
	b = m.StepsLeft
	Cj = m.ExcPending
	if Cj != 0 {
		goto aO
	}
	base.Wasm_trap_unreachable()
	for {
	}
h2:
	Cg = *(*int32)(unsafe.Add(a, uint32(gT)))
	if Cg == oa {
		goto h5
	}
	gV = 0
h6:
	goto h3
h5:
	gV = ob
	goto h6
h4:
	Ch = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[114])))
	Ci = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[113])))
	g0 = gV
	g1 = n9
	d = Ci
	h = Ch
	goto aG
}
