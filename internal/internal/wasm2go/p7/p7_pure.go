package p7

import (
	base "github.com/syumai/go-php/internal/internal/wasm2go/base"
	_ "github.com/syumai/go-php/internal/internal/wasm2go/p6"
	"unsafe"
)

func Fn442(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aU, ef, c, h, aV, eg, aW, eh, ei, ej, ek, V, aX, el, em, aY int32
	var en, eo, ep, eq, er, aZ, es, a0, et, eu, a1, ev, ew, ex, ey, ez int32
	var eA, eB, W, a2, eC, a3, eD, eE, X, a4, e, eF, eG, eH, a5, eI int32
	var a6, eJ, eK, eL, a7, eM, a8, eN, eO, eP, a9, ba, eQ, eR, eS, eT int32
	var eU, eV, eW, Y, bb, eX, bc, eY, eZ, e0, bd, e1, e2, e3, be, e4 int32
	var bf, e5, e6, e7, bg, e8, bh, e9, fa, fb, bi, fc, fd, fe, bj, bk int32
	var bl, Z, ff, fg, bm, fh, bn, fi, fj, aa, fk, bo, ab, fl, fm, fn int32
	var y, fo, z, fp, bp, A, bq, fq, fr, B, fs, ft, fu, fv, br, fw int32
	var fx, C, fy, fz, bs, bt, fA, D, fB, fC, bu, fD, fE, fF, fG, fH int32
	var fI, fJ, fK, fL, ac, bv, fM, bw, fN, fO, fP, fQ, bx, fR, by, fS int32
	var bz, fT, fU, E, fV, bA, fW, bB, fX, fY, bC, fZ, f0, f1, bD, ad int32
	var f2, f3, f4, f5, bE, f6, f7, bF, f8, t, f9, ga, gb, bG, gc, gd int32
	var ge, gf, gg, ae, p, gh, bH, gi, gj, gk, gl, af, gm, gn, gp, gq int32
	var bI, gr, gs, gt, gu, gv, gw, ag, gx, gy, gz, gA, bJ, gB, gC, bK int32
	var gD, gE, gF, gG, bL, gH, gI, bM, gJ, gK, gL, bN, bO, gM, gN, gO int32
	var gP, gQ, gR, gS, gT, gU, ah, bP, gV, bQ, gW, gX, gY, gZ, bR, g0 int32
	var bS, g1, bT, g2, g3, F, g4, bU, g5, bV, g6, g7, g8, g9, ha, hb int32
	var hc, bW, hd, he, hf, bX, hg, bY, hh, hi, bZ, hj, hk, hl, hm, b0 int32
	var hn, b1, ho, hp, b2, hq, hr, hs, ht, hu, hv, hw, hx, b3, hy, b4 int32
	var hz, hA, b5, hB, hC, hD, ai, hE, hF, b6, hG, b7, hH, hI, hJ, hK int32
	var hL, aj, hM, hN, b8, hO, b9, hP, hQ, hR, hS, hT, ca, G, hU, H int32
	var hV, hW, hX, hY, hZ, ak, cb, h0, cc, h1, h2, h3, al, h4, h5, i int32
	var am, cd, h6, h7, I, ce, h8, cf, h9, ia, ib, ic, id, cg, ie, ch int32
	var ig, ci, ih, cj, ii, ij, ik, an, ck, il, cl, im, in, io, ip, iq int32
	var ir, cm, is, cn, it, iu, iv, ao, co, iw, cp, ix, iy, cq, iz, iA int32
	var iB, cr, iC, iD, iE, iF, cs, iG, ct, iH, iI, iJ, cu, iK, cv, cw int32
	var iL, iM, cx, iN, u, iO, iP, iQ, iR, cy, iS, iT, cz, iU, iV, iW int32
	var iX, ap, cA, iY, cB, iZ, i0, i1, i2, i3, i4, cC, i5, cD, i6, i7 int32
	var i8, aq, cE, i9, cF, ja, jb, jc, jd, je, cG, jf, cH, jg, jh, ji int32
	var cI, jj, cJ, jk, jl, cK, jm, jn, cL, jo, jp, cM, jq, cN, jr, js int32
	var jt, ar, cO, ju, cP, jv, jw, jx, J, jy, jz, jA, cQ, jB, cR, jC int32
	var jD, jE, as, cS, jF, cT, jG, jH, at, jI, cU, jJ, jK, cV, jL, cW int32
	var jM, jN, K, jO, cX, jP, cY, jQ, jR, cZ, jS, jT, au, j, jU, g int32
	var jV, av, jW, jX, aw, jY, L, c0, jZ, j0, k, j1, c1, c2, c3, j2 int32
	var ax, N, v, c4, j3, ay, j4, j5, c5, j6, j7, j8, c6, j9, ka, f int32
	var c7, kb, kc, c8, kd, ke, kf, c9, kg, kh, da, ki, az, aA, kj, kk int32
	var aB, kl, db, l, km, dc, kn, ko, kp, dd, de, aC, df, dg, kq, O int32
	var kr, ks, n, dh, kt, di, ku, dj, kv, dk, kw, s, q, dl, kx, ky int32
	var aD, kz, dm, kA, kB, kC, kD, o, dn, kE, w, kF, aE, aF, kG, P int32
	var kH, kI, kJ, kK, Q, do, kL, kM, kN, kO, kP, kQ, kR, kS, dp, kT int32
	var kU, dq, kV, dr, kW, aG, kX, kY, x, kZ, k0, ds, r, R, aH, aI int32
	var k1, k2, k3, k4, aJ, aK, k5, k6, dt, k7, k8, du, k9, dv, la, dw int32
	var lb, lc, aL, aM, ld, le, lf, lg, dx, lh, li, lj, lk, ll, aN, lm int32
	var ln, lo, dy, lp, lq, aO, dz, lr, dA, ls, lt, lu, lv, lw, lx, ly int32
	var lz, lA, dB, lB, dC, dD, lC, S, lD, dE, lE, aP, dF, lF, dG, lG int32
	var lH, T, lI, dH, dI, lJ, lK, U, lL, dJ, lM, dK, lN, lO, lP, aQ int32
	var lQ, lR, lS, lT, dL, lU, lV, dM, lW, dN, lX, lY, dO, lZ, l5, l6 int32
	var l7, l8, aR, dP, l9, dQ, ma, mb, mc, md, me, dR, mf, dS, mg, mh int32
	var mi, dT, mj, dU, mk, ml, mm, dV, mn, mo, dW, mp, dX, mq, mr, ms int32
	var dY, mt, dZ, mu, mv, mw, aS, d0, mx, d1, my, mz, d2, d3, mA, mB int32
	var d4, mC, d5, mD, mE, mF, aT, d6, mG, d7, mH, mI, d8, mJ, d9, mK int32
	var mL, ea, mM, mN, eb, mO, ec, mP, mQ, mR, d int32
	var mS, mT, mU, mV, mW int64
	var mX, ed, ee float64
	_, _, _, _, _, _, _ = ep, eF, e1, h9, kR, lv, ly
	aU = 0
	ef = m.G0
	c = ef - 80
	m.G0 = c
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(aU)
	h = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	switch h + -512 {
	case 0:
		goto ad
	case 1, 2:
		goto ae
	case 3, 6, 7, 8, 14, 16, 17:
		goto r
	case 4:
		goto af
	case 5:
		goto ag
	case 9:
		goto ah
	case 10, 11:
		goto ai
	case 12:
		goto aj
	case 13:
		goto ak
	case 15:
		goto al
	case 18:
		goto am
	default:
	}
	switch h + -64 {
	case 0:
		goto an
	case 1:
		goto ao
	case 2:
		goto ap
	default:
	}
	switch h + -259 {
	case 0:
		goto aq
	case 1:
		goto ar
	case 2:
		goto as
	default:
	}
	switch h + -770 {
	case 0:
		goto at
	case 1:
		goto au
	default:
	}
	if h == 2 {
		goto av
	}
	if h == 129 {
		goto aw
	}
	if h == 269 {
		goto ax
	}
	if h == 275 {
		goto ay
	}
	if h != 777 {
		goto r
	}
	aV = -1
	eg = int32(*(*uint8)(unsafe.Add(a, _consts[0])))
	if eg != 0 {
		d = aV
		goto b
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	eh = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ei = *(*int32)(unsafe.Add(a, uint32(eh)+8))
	ej = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ek = *(*int32)(unsafe.Add(a, uint32(ej)+8))
	V = 0
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = V
	if aW == V {
		aY = V
		goto az
	}
	aX = c + 64
	m.StepsLeft = b - 1
	el = Fn441(m, aX, aW, l2, c+47, l4)
	a = m.M
	b = m.StepsLeft
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	if el != 0 {
		d = aV
		goto b
	}
	aY = aX
az:
	m.StepsLeft = b - 1
	en = Fn4823(m, ek)
	a = m.M
	b = m.StepsLeft
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ep = Fn396(m, l0, en, ei, aY)
	a = m.M
	b = m.StepsLeft
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	er = int32(*(*uint8)(unsafe.Add(a, uint32(c)+73)))
	if er == 0 {
		goto c
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+64))
	es = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a0 = es + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a0
	if a0 != 0 {
		goto c
	}
	et = *(*int32)(unsafe.Add(a, uint32(c)+64))
	m.StepsLeft = b - 1
	Fn5094(m, et)
	a = m.M
	b = m.StepsLeft
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
c:
	d = 0
b:
	m.G0 = c + 80
	m.StepsLeft = b
	return d
e:
	mN = int32(*(*uint8)(unsafe.Add(a, uint32(c)+73)))
	if mN == 0 {
		goto s
	}
	eb = *(*int32)(unsafe.Add(a, uint32(c)+64))
	mO = *(*int32)(unsafe.Add(a, uint32(eb)))
	ec = mO + -1
	*(*int32)(unsafe.Add(a, uint32(eb))) = ec
	if ec != 0 {
		goto s
	}
	mP = *(*int32)(unsafe.Add(a, uint32(c)+64))
	m.StepsLeft = b - 1
	Fn5094(m, mP)
	a = m.M
	b = m.StepsLeft
	mQ = m.ExcPending
	if mQ != 0 {
		goto a
	}
s:
	mR = *(*int32)(unsafe.Add(a, _consts[1]))
	if mR != 0 {
		d = bC
		goto b
	}
	goto c
i:
	m.StepsLeft = b - 1
	d8 = Fn5200(m)
	a = m.M
	b = m.StepsLeft
	mJ = m.ExcPending
	if mJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l0))) = d8
	m.StepsLeft = b - 1
	d9 = Fn5239(m, d8, 0, c+64)
	a = m.M
	b = m.StepsLeft
	mK = m.ExcPending
	if mK != 0 {
		goto a
	}
	mL = int32(*(*uint8)(unsafe.Add(a, uint32(d9)+9)))
	if mL == 0 {
		goto e
	}
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	mM = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = mM + 1
	goto e
f:
	d = -1
	goto b
t:
	d3 = 0
	m.StepsLeft = b - 1
	Fn5351(m, d3, d2, d3)
	a = m.M
	b = m.StepsLeft
	mA = m.ExcPending
	if mA != 0 {
		goto a
	}
	mB = int32(*(*uint8)(unsafe.Add(a, uint32(c)+73)))
	if mB == 0 {
		goto u
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(c)+64))
	mC = *(*int32)(unsafe.Add(a, uint32(d4)))
	d5 = mC + -1
	*(*int32)(unsafe.Add(a, uint32(d4))) = d5
	if d5 != 0 {
		goto u
	}
	mD = *(*int32)(unsafe.Add(a, uint32(c)+64))
	m.StepsLeft = b - 1
	Fn5094(m, mD)
	a = m.M
	b = m.StepsLeft
	mE = m.ExcPending
	if mE != 0 {
		goto a
	}
u:
	mF = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if mF == 0 {
		goto f
	}
	aT = -1
	d6 = *(*int32)(unsafe.Add(a, uint32(l0)))
	mG = *(*int32)(unsafe.Add(a, uint32(d6)))
	d7 = mG + aT
	*(*int32)(unsafe.Add(a, uint32(d6))) = d7
	if d7 != 0 {
		d = aT
		goto b
	}
	mH = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn5094(m, mH)
	a = m.M
	b = m.StepsLeft
	mI = m.ExcPending
	if mI != 0 {
		goto a
	}
	d = aT
	goto b
v:
	mo = int32(*(*uint8)(unsafe.Add(a, uint32(c)+73)))
	if mo == 0 {
		goto w
	}
	dW = *(*int32)(unsafe.Add(a, uint32(c)+64))
	mp = *(*int32)(unsafe.Add(a, uint32(dW)))
	dX = mp + -1
	*(*int32)(unsafe.Add(a, uint32(dW))) = dX
	if dX != 0 {
		goto w
	}
	mq = *(*int32)(unsafe.Add(a, uint32(c)+64))
	m.StepsLeft = b - 1
	Fn5094(m, mq)
	a = m.M
	b = m.StepsLeft
	mr = m.ExcPending
	if mr != 0 {
		goto a
	}
w:
	ms = int32(*(*uint8)(unsafe.Add(a, uint32(c)+57)))
	if ms == 0 {
		goto x
	}
	dY = *(*int32)(unsafe.Add(a, uint32(c)+48))
	mt = *(*int32)(unsafe.Add(a, uint32(dY)))
	dZ = mt + -1
	*(*int32)(unsafe.Add(a, uint32(dY))) = dZ
	if dZ != 0 {
		goto x
	}
	mu = *(*int32)(unsafe.Add(a, uint32(c)+48))
	m.StepsLeft = b - 1
	Fn5094(m, mu)
	a = m.M
	b = m.StepsLeft
	mv = m.ExcPending
	if mv != 0 {
		goto a
	}
x:
	mw = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if mw == 0 {
		goto f
	}
	aS = -1
	d0 = *(*int32)(unsafe.Add(a, uint32(l0)))
	mx = *(*int32)(unsafe.Add(a, uint32(d0)))
	d1 = mx + aS
	*(*int32)(unsafe.Add(a, uint32(d0))) = d1
	if d1 != 0 {
		d = aS
		goto b
	}
	my = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn5094(m, my)
	a = m.M
	b = m.StepsLeft
	mz = m.ExcPending
	if mz != 0 {
		goto a
	}
	d = aS
	goto b
ad:
	lP = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if lP == 0 {
		goto aA
	}
	aQ = -1
	lQ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	lR = Fn441(m, c+64, lQ, l2, c+47, l4)
	a = m.M
	b = m.StepsLeft
	lS = m.ExcPending
	if lS != 0 {
		goto a
	}
	if lR != 0 {
		d = aQ
		goto b
	}
	lT = int32(*(*uint8)(unsafe.Add(a, uint32(c)+47)))
	if lT != 1 {
		goto aB
	}
	dL = 1
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(dL)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = dL
	goto c
ag:
	lk = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ll = *(*int32)(unsafe.Add(a, uint32(lk)+8))
	aN = -1
	lm = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.StepsLeft = b - 1
	ln = Fn441(m, c+48, lm, l2, c+47, l4)
	a = m.M
	b = m.StepsLeft
	lo = m.ExcPending
	if lo != 0 {
		goto a
	}
	if ln != 0 {
		d = aN
		goto b
	}
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(c)+56)))
	if dy == 6 {
		goto aC
	}
	m.StepsLeft = b - 1
	Fn3587(m, dy)
	a = m.M
	b = m.StepsLeft
	lp = m.ExcPending
	if lp != 0 {
		goto a
	}
	lq = int32(*(*uint8)(unsafe.Add(a, uint32(c)+57)))
	if lq == 0 {
		d = aN
		goto b
	}
	aO = -1
	dz = *(*int32)(unsafe.Add(a, uint32(c)+48))
	lr = *(*int32)(unsafe.Add(a, uint32(dz)))
	dA = lr + aO
	*(*int32)(unsafe.Add(a, uint32(dz))) = dA
	if dA != 0 {
		d = aO
		goto b
	}
	ls = *(*int32)(unsafe.Add(a, uint32(c)+48))
	m.StepsLeft = b - 1
	Fn5094(m, ls)
	a = m.M
	b = m.StepsLeft
	lt = m.ExcPending
	if lt != 0 {
		goto a
	}
	d = aO
	goto b
al:
	aD = -1
	kz = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	dm = Fn443(m, kz, l2)
	a = m.M
	b = m.StepsLeft
	kA = m.ExcPending
	if kA != 0 {
		goto a
	}
	if dm == 0 {
		d = aD
		goto b
	}
	m.StepsLeft = b - 1
	kB = Fn3473(m, l0, dm)
	a = m.M
	b = m.StepsLeft
	kC = m.ExcPending
	if kC != 0 {
		goto a
	}
	if kB != 0 {
		d = aD
		goto b
	}
	kD = 1
	*(*uint8)(unsafe.Add(a, uint32(l4))) = uint8(kD)
	o = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	dn = *(*int32)(unsafe.Add(a, uint32(o)+8))
	kE = int32(*(*uint16)(unsafe.Add(a, uint32(o)+2)))
	if kE == 0 {
		goto aD
	}
	m.StepsLeft = b - 1
	w = Fn5201(m, dn)
	a = m.M
	b = m.StepsLeft
	kF = m.ExcPending
	if kF != 0 {
		goto a
	}
	aE = 0
	aF = o + 12
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kG = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if uint32(kG) <= uint32(aE) {
		goto aF
	}
	P = *(*int32)(unsafe.Add(a, uint32(aF)))
	kH = int32(*(*uint16)(unsafe.Add(a, uint32(P))))
	if kH == 549 {
		goto aG
	}
	Q = 0
	do = P
aH:
	m.StepsLeft = b - 1
	kL = Fn441(m, c+64, do, l2, c+47, l4)
	a = m.M
	b = m.StepsLeft
	kM = m.ExcPending
	if kM != 0 {
		goto a
	}
	if kL == -1 {
		goto aI
	}
	if Q == 0 {
		goto aJ
	}
	m.StepsLeft = b - 1
	kN = Fn5225(m, w, Q, c+64)
	a = m.M
	b = m.StepsLeft
	kO = m.ExcPending
	if kO != 0 {
		goto a
	}
	if kN != 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = Q + 16
	m.StepsLeft = b - 1
	Fn5351(m, 0, 8403801, c)
	a = m.M
	b = m.StepsLeft
	kP = m.ExcPending
	if kP != 0 {
		goto a
	}
aI:
	m.StepsLeft = b - 1
	Fn5253(m, w)
	a = m.M
	b = m.StepsLeft
	kQ = m.ExcPending
	if kQ != 0 {
		goto a
	}
z:
	m.StepsLeft = b - 1
	Fn5095(m, l0)
	a = m.M
	b = m.StepsLeft
	lj = m.ExcPending
	if lj != 0 {
		goto a
	}
	goto f
g:
	dl = 0
	kx = *(*int32)(unsafe.Add(a, uint32(q)+12))
	m.StepsLeft = b - 1
	Fn3037(m, l0, q, kx, s, dl)
	a = m.M
	b = m.StepsLeft
	ky = m.ExcPending
	if ky != 0 {
		goto a
	}
	d = dl
	goto b
af:
	az = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aA = *(*int32)(unsafe.Add(a, uint32(az)+8))
	if aA&1 == 0 {
		aB = aA
		goto aK
	}
	kj = *(*int32)(unsafe.Add(a, _consts[2]))
	kk = *(*int32)(unsafe.Add(a, uint32(kj+aA)))
	aB = kk
aK:
	if aB != 0 {
		s = 0
		q = aB
		goto g
	}
	kl = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	db = *(*int32)(unsafe.Add(a, uint32(kl)+8))
	m.StepsLeft = b - 1
	l = Fn5184(m, db, 0)
	a = m.M
	b = m.StepsLeft
	km = m.ExcPending
	if km != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	dc = Fn3643(m, l)
	a = m.M
	b = m.StepsLeft
	kn = m.ExcPending
	if kn != 0 {
		goto a
	}
	if dc != 0 {
		n = dc
		goto l
	}
	ko = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	kp = int32(*(*uint16)(unsafe.Add(a, uint32(ko)+2)))
	if kp != 0 {
		goto aL
	}
	n = 0
l:
	dh = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if dh&64 != 0 {
		goto m
	}
	kt = *(*int32)(unsafe.Add(a, uint32(l)))
	di = kt + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = di
	if di != 0 {
		goto m
	}
	if dh&128 == 0 {
		goto aM
	}
	m.StepsLeft = b - 1
	Fn7239(m, l)
	a = m.M
	b = m.StepsLeft
m:
	if n == 0 {
		goto aN
	}
	dj = *(*int32)(unsafe.Add(a, uint32(az)+8))
	if dj&1 == 0 {
		goto aO
	}
	kv = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(kv+dj))) = n
	s = 0
	q = n
	goto g
at:
	au = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	j = -1
	jU = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	g = Fn443(m, jU, l2)
	a = m.M
	b = m.StepsLeft
	jV = m.ExcPending
	if jV != 0 {
		goto a
	}
	if g == 0 {
		d = j
		goto b
	}
	av = *(*int32)(unsafe.Add(a, uint32(au)+8))
	if av&1 == 0 {
		aw = av
		goto aP
	}
	jW = *(*int32)(unsafe.Add(a, _consts[2]))
	jX = *(*int32)(unsafe.Add(a, uint32(jW+av)))
	aw = jX
aP:
	if aw != 0 {
		s = g
		q = aw
		goto g
	}
	jY = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	L = *(*int32)(unsafe.Add(a, uint32(jY)+8))
	c0 = *(*int32)(unsafe.Add(a, uint32(g)+256))
	if c0 == 0 {
		goto aQ
	}
	m.StepsLeft = b - 1
	jZ = m.T0[c0].(func(*base.Module, int32, int32) int32)(m, g, L)
	a = m.M
	b = m.StepsLeft
	j0 = m.ExcPending
	if j0 != 0 {
		goto a
	}
	f = jZ
n:
	c7 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if c7&16 != 0 {
		goto aR
	}
	m.StepsLeft = b - 1
	Fn3613(m, f)
	a = m.M
	b = m.StepsLeft
	kb = m.ExcPending
	if kb != 0 {
		goto a
	}
	d = j
	goto b
ap:
	cZ = 0
	jS = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Fn3030(m, l0, jS, l2, l2, cZ)
	a = m.M
	b = m.StepsLeft
	jT = m.ExcPending
	if jT != 0 {
		goto a
	}
	d = cZ
	goto b
ae:
	u = -1
	iO = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	iP = Fn441(m, c+64, iO, l2, c+47, l4)
	a = m.M
	b = m.StepsLeft
	iQ = m.ExcPending
	if iQ != 0 {
		goto a
	}
	if iP != 0 {
		d = u
		goto b
	}
	iR = int32(*(*uint8)(unsafe.Add(a, uint32(c)+47)))
	if iR != 1 {
		goto aS
	}
	cy = 1
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(cy)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = cy
	goto c
r:
	cx = 0
	m.StepsLeft = b - 1
	Fn5351(m, cx, 8454931, cx)
	a = m.M
	b = m.StepsLeft
	iN = m.ExcPending
	if iN != 0 {
		goto a
	}
	goto f
aw:
	hR = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if hR != 0 {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(l0))) = 10170688
	goto c
ar:
	hJ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	hK = Fn441(m, c+48, hJ, l2, c+47, l4)
	a = m.M
	b = m.StepsLeft
	hL = m.ExcPending
	if hL != 0 {
		goto a
	}
	if hK != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = -1
	m.StepsLeft = b - 1
	aj = Fn5131(m, l0, c+64, c+48)
	a = m.M
	b = m.StepsLeft
	hM = m.ExcPending
	if hM != 0 {
		goto a
	}
	hN = int32(*(*uint8)(unsafe.Add(a, uint32(c)+57)))
	if hN == 0 {
		d = aj
		goto b
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	hO = *(*int32)(unsafe.Add(a, uint32(b8)))
	b9 = hO + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = b9
	if b9 != 0 {
		d = aj
		goto b
	}
	hP = *(*int32)(unsafe.Add(a, uint32(c)+48))
	m.StepsLeft = b - 1
	Fn5094(m, hP)
	a = m.M
	b = m.StepsLeft
	hQ = m.ExcPending
	if hQ != 0 {
		goto a
	}
	d = aj
	goto b
aq:
	hB = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	hC = Fn441(m, c+48, hB, l2, c+47, l4)
	a = m.M
	b = m.StepsLeft
	hD = m.ExcPending
	if hD != 0 {
		goto a
	}
	if hC != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 0
	m.StepsLeft = b - 1
	ai = Fn5124(m, l0, c+64, c+48)
	a = m.M
	b = m.StepsLeft
	hE = m.ExcPending
	if hE != 0 {
		goto a
	}
	hF = int32(*(*uint8)(unsafe.Add(a, uint32(c)+57)))
	if hF == 0 {
		d = ai
		goto b
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	hG = *(*int32)(unsafe.Add(a, uint32(b6)))
	b7 = hG + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = b7
	if b7 != 0 {
		d = ai
		goto b
	}
	hH = *(*int32)(unsafe.Add(a, uint32(c)+48))
	m.StepsLeft = b - 1
	Fn5094(m, hH)
	a = m.M
	b = m.StepsLeft
	hI = m.ExcPending
	if hI != 0 {
		goto a
	}
	d = ai
	goto b
am:
	hq = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	hr = Fn441(m, c+64, hq, l2, c+47, l4)
	a = m.M
	b = m.StepsLeft
	hs = m.ExcPending
	if hs != 0 {
		goto a
	}
	if hr != 0 {
		goto f
	}
	ht = int32(*(*uint8)(unsafe.Add(a, uint32(c)+72)))
	if uint32(ht) < 2 {
		goto aU
	}
	mV = *(*int64)(unsafe.Add(a, uint32(c)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = mV
	mW = *(*int64)(unsafe.Add(a, uint32(c)+64))
	*(*int64)(unsafe.Add(a, uint32(l0))) = mW
	goto c
au:
	g8 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	g9 = Fn441(m, c+64, g8, l2, c+47, l4)
	a = m.M
	b = m.StepsLeft
	ha = m.ExcPending
	if ha != 0 {
		goto a
	}
	if g9 != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	hb = Fn5140(m, c+64)
	a = m.M
	b = m.StepsLeft
	hc = m.ExcPending
	if hc != 0 {
		goto a
	}
	if hb == 0 {
		goto aV
	}
	bW = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if bW != 0 {
		goto aW
	}
	mT = *(*int64)(unsafe.Add(a, uint32(c)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = mT
	mU = *(*int64)(unsafe.Add(a, uint32(c)+64))
	*(*int64)(unsafe.Add(a, uint32(l0))) = mU
	goto c
ak:
	bO = -1
	gM = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	gN = Fn441(m, c+64, gM, l2, c+47, l4)
	a = m.M
	b = m.StepsLeft
	gO = m.ExcPending
	if gO != 0 {
		goto a
	}
	if gN != 0 {
		d = bO
		goto b
	}
	m.StepsLeft = b - 1
	gP = Fn5140(m, c+64)
	a = m.M
	b = m.StepsLeft
	gQ = m.ExcPending
	if gQ != 0 {
		goto a
	}
	if gP == 0 {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 3
o:
	F = 0
	g4 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+73)))
	if g4 == F {
		d = F
		goto b
	}
	bU = *(*int32)(unsafe.Add(a, uint32(c)+64))
	g5 = *(*int32)(unsafe.Add(a, uint32(bU)))
	bV = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = bV
	if bV != 0 {
		d = F
		goto b
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(c)+64))
	m.StepsLeft = b - 1
	Fn5094(m, g6)
	a = m.M
	b = m.StepsLeft
	g7 = m.ExcPending
	if g7 != 0 {
		goto a
	}
	d = F
	goto b
as:
	bC = -1
	fZ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	f0 = Fn441(m, c+64, fZ, l2, c+47, l4)
	a = m.M
	b = m.StepsLeft
	f1 = m.ExcPending
	if f1 != 0 {
		goto a
	}
	if f0 != 0 {
		d = bC
		goto b
	}
	bD = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+2)))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(c)+72)))
	if bD != ad {
		goto aY
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(c)+72))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = f2
	mS = *(*int64)(unsafe.Add(a, uint32(c)+64))
	*(*int64)(unsafe.Add(a, uint32(l0))) = mS
	goto c
aj:
	bu = -1
	fD = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	fE = Fn441(m, c+64, fD, l2, c+47, l4)
	a = m.M
	b = m.StepsLeft
	fF = m.ExcPending
	if fF != 0 {
		goto a
	}
	if fE != 0 {
		d = bu
		goto b
	}
	m.StepsLeft = b - 1
	fG = Fn5140(m, c+64)
	a = m.M
	b = m.StepsLeft
	fH = m.ExcPending
	if fH != 0 {
		goto a
	}
	if fG == 0 {
		goto aZ
	}
	fI = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.StepsLeft = b - 1
	fJ = Fn441(m, c+48, fI, l2, c+47, l4)
	a = m.M
	b = m.StepsLeft
	fK = m.ExcPending
	if fK != 0 {
		goto a
	}
	if fJ == 0 {
		goto a0
	}
	fL = int32(*(*uint8)(unsafe.Add(a, uint32(c)+73)))
	if fL == 0 {
		d = bu
		goto b
	}
	ac = -1
	bv = *(*int32)(unsafe.Add(a, uint32(c)+64))
	fM = *(*int32)(unsafe.Add(a, uint32(bv)))
	bw = fM + ac
	*(*int32)(unsafe.Add(a, uint32(bv))) = bw
	if bw != 0 {
		d = ac
		goto b
	}
	fN = *(*int32)(unsafe.Add(a, uint32(c)+64))
	m.StepsLeft = b - 1
	Fn5094(m, fN)
	a = m.M
	b = m.StepsLeft
	fO = m.ExcPending
	if fO != 0 {
		goto a
	}
	d = ac
	goto b
ay:
	if l2 != 0 {
		goto a1
	}
	br = 0
	m.StepsLeft = b - 1
	Fn5351(m, br, 8477280, br)
	a = m.M
	b = m.StepsLeft
	fw = m.ExcPending
	if fw != 0 {
		goto a
	}
	goto f
av:
	if l2 == 0 {
		goto a2
	}
	B = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(l0))) = B
	fs = int32(*(*uint8)(unsafe.Add(a, uint32(B)+4)))
	if fs&64 == 0 {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 6
	goto c
ao:
	fm = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	fn = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+2)))
	m.StepsLeft = b - 1
	y = Fn252(m, fm, l2, fn)
	a = m.M
	b = m.StepsLeft
	fo = m.ExcPending
	if fo != 0 {
		goto a
	}
	if y == 0 {
		goto a4
	}
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	fp = *(*int32)(unsafe.Add(a, uint32(y)+4))
	bp = *(*int32)(unsafe.Add(a, uint32(y)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bp
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = fp
	*(*int32)(unsafe.Add(a, uint32(l0))) = z
	A = 0
	if bp&65280 == A {
		d = A
		goto b
	}
	bq = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if bq&128 == 0 {
		goto a5
	}
	if bq&15 != 8 {
		goto a6
	}
a5:
	fq = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = fq + 1
	d = A
	goto b
an:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	fk = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bo = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bo
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = fk
	*(*int32)(unsafe.Add(a, uint32(l0))) = aa
	ab = 0
	if bo&65280 == ab {
		d = ab
		goto b
	}
	fl = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = fl + 1
	d = ab
	goto b
ax:
	fc = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	fd = Fn441(m, c+64, fc, l2, c+47, l4)
	a = m.M
	b = m.StepsLeft
	fe = m.ExcPending
	if fe != 0 {
		goto a
	}
	if fd != 0 {
		goto f
	}
	bj = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+2)))
	if bj == 14 {
		goto a7
	}
	bk = 0
a8:
	if bj == 13 {
		goto a9
	}
	bl = bk
ba:
	m.StepsLeft = b - 1
	Z = m.T0[bl].(func(*base.Module, int32, int32) int32)(m, l0, c+64)
	a = m.M
	b = m.StepsLeft
	ff = m.ExcPending
	if ff != 0 {
		goto a
	}
	fg = int32(*(*uint8)(unsafe.Add(a, uint32(c)+73)))
	if fg == 0 {
		d = Z
		goto b
	}
	bm = *(*int32)(unsafe.Add(a, uint32(c)+64))
	fh = *(*int32)(unsafe.Add(a, uint32(bm)))
	bn = fh + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = bn
	if bn != 0 {
		d = Z
		goto b
	}
	fi = *(*int32)(unsafe.Add(a, uint32(c)+64))
	m.StepsLeft = b - 1
	Fn5094(m, fi)
	a = m.M
	b = m.StepsLeft
	fj = m.ExcPending
	if fj != 0 {
		goto a
	}
	d = Z
	goto b
ai:
	ba = -1
	eQ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	eR = Fn441(m, c+64, eQ, l2, c+47, l4)
	a = m.M
	b = m.StepsLeft
	eS = m.ExcPending
	if eS != 0 {
		goto a
	}
	if eR != 0 {
		d = ba
		goto b
	}
	eT = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.StepsLeft = b - 1
	eU = Fn441(m, c+48, eT, l2, c+47, l4)
	a = m.M
	b = m.StepsLeft
	eV = m.ExcPending
	if eV != 0 {
		goto a
	}
	if eU == 0 {
		goto bb
	}
	eW = int32(*(*uint8)(unsafe.Add(a, uint32(c)+73)))
	if eW == 0 {
		d = ba
		goto b
	}
	Y = -1
	bb = *(*int32)(unsafe.Add(a, uint32(c)+64))
	eX = *(*int32)(unsafe.Add(a, uint32(bb)))
	bc = eX + Y
	*(*int32)(unsafe.Add(a, uint32(bb))) = bc
	if bc != 0 {
		d = Y
		goto b
	}
	eY = *(*int32)(unsafe.Add(a, uint32(c)+64))
	m.StepsLeft = b - 1
	Fn5094(m, eY)
	a = m.M
	b = m.StepsLeft
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
	d = Y
	goto b
ah:
	a1 = -1
	ev = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	ew = Fn441(m, c+64, ev, l2, c+47, l4)
	a = m.M
	b = m.StepsLeft
	ex = m.ExcPending
	if ex != 0 {
		goto a
	}
	if ew != 0 {
		d = a1
		goto b
	}
	ey = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.StepsLeft = b - 1
	ez = Fn441(m, c+48, ey, l2, c+47, l4)
	a = m.M
	b = m.StepsLeft
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
	if ez == 0 {
		goto bc
	}
	eB = int32(*(*uint8)(unsafe.Add(a, uint32(c)+73)))
	if eB == 0 {
		d = a1
		goto b
	}
	W = -1
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+64))
	eC = *(*int32)(unsafe.Add(a, uint32(a2)))
	a3 = eC + W
	*(*int32)(unsafe.Add(a, uint32(a2))) = a3
	if a3 != 0 {
		d = W
		goto b
	}
	eD = *(*int32)(unsafe.Add(a, uint32(c)+64))
	m.StepsLeft = b - 1
	Fn5094(m, eD)
	a = m.M
	b = m.StepsLeft
	eE = m.ExcPending
	if eE == 0 {
		d = W
		goto b
	}
a:
	m.StepsLeft = b
	return 0
bc:
	X = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+2)))
	switch X + -1 {
	case 0:
		a4 = 379
		goto A
	case 1:
		goto bd
	case 2:
		goto be
	case 3:
		goto bf
	case 4:
		goto bg
	case 5:
		goto bh
	case 6:
		goto bi
	case 7:
		goto B
	case 8:
		goto bj
	case 9:
		goto bk
	case 10:
		goto bl
	case 11:
		goto bm
	case 12, 13, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46:
		goto bn
	case 14:
		goto bo
	case 15:
		goto bp
	case 16:
		goto bq
	case 17, 47:
		goto br
	case 18:
		goto bs
	case 19:
		goto bt
	case 20:
		goto bu
	default:
	}
	if X == 53 {
		goto B
	}
	if X == 170 {
		goto bv
	}
bp:
	e = 1437
d:
	m.StepsLeft = b - 1
	eF = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, l0, c+64, c+48)
	a = m.M
	b = m.StepsLeft
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	eH = int32(*(*uint8)(unsafe.Add(a, uint32(c)+73)))
	if eH == 0 {
		goto C
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+64))
	eI = *(*int32)(unsafe.Add(a, uint32(a5)))
	a6 = eI + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = a6
	if a6 != 0 {
		goto C
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(c)+64))
	m.StepsLeft = b - 1
	Fn5094(m, eJ)
	a = m.M
	b = m.StepsLeft
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
C:
	eL = int32(*(*uint8)(unsafe.Add(a, uint32(c)+57)))
	if eL == 0 {
		goto D
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	eM = *(*int32)(unsafe.Add(a, uint32(a7)))
	a8 = eM + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = a8
	if a8 != 0 {
		goto D
	}
	eN = *(*int32)(unsafe.Add(a, uint32(c)+48))
	m.StepsLeft = b - 1
	Fn5094(m, eN)
	a = m.M
	b = m.StepsLeft
	eO = m.ExcPending
	if eO != 0 {
		goto a
	}
D:
	eP = *(*int32)(unsafe.Add(a, _consts[1]))
	if eP != 0 {
		goto bw
	}
	a9 = 0
bx:
	d = a9
	goto b
A:
	e = a4
	goto d
bd:
	a4 = 1452
	goto A
bn:
	base.Wasm_trap_unreachable()
	for {
	}
bo:
	e = 1451
	goto d
bl:
	e = 1450
	goto d
bk:
	e = 1449
	goto d
bj:
	e = 1448
	goto d
bv:
	e = 1447
	goto d
bu:
	e = 85
	goto d
bt:
	e = 84
	goto d
bs:
	e = 1446
	goto d
br:
	e = 1445
	goto d
bq:
	e = 1444
	goto d
B:
	e = 1443
	goto d
bi:
	e = 1442
	goto d
bh:
	e = 1441
	goto d
bg:
	e = 1440
	goto d
bf:
	e = 1439
	goto d
bm:
	e = 1438
	goto d
be:
	e = 380
	goto d
bw:
	a9 = -1
	goto bx
bb:
	e0 = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	if e0 == 522 {
		goto by
	}
	bd = 85
bz:
	m.StepsLeft = b - 1
	e1 = m.T0[bd].(func(*base.Module, int32, int32, int32) int32)(m, l0, c+48, c+64)
	a = m.M
	b = m.StepsLeft
	e2 = m.ExcPending
	if e2 != 0 {
		goto a
	}
	e3 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+73)))
	if e3 == 0 {
		goto E
	}
	be = *(*int32)(unsafe.Add(a, uint32(c)+64))
	e4 = *(*int32)(unsafe.Add(a, uint32(be)))
	bf = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = bf
	if bf != 0 {
		goto E
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(c)+64))
	m.StepsLeft = b - 1
	Fn5094(m, e5)
	a = m.M
	b = m.StepsLeft
	e6 = m.ExcPending
	if e6 != 0 {
		goto a
	}
E:
	e7 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+57)))
	if e7 == 0 {
		goto F
	}
	bg = *(*int32)(unsafe.Add(a, uint32(c)+48))
	e8 = *(*int32)(unsafe.Add(a, uint32(bg)))
	bh = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = bh
	if bh != 0 {
		goto F
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	m.StepsLeft = b - 1
	Fn5094(m, e9)
	a = m.M
	b = m.StepsLeft
	fa = m.ExcPending
	if fa != 0 {
		goto a
	}
F:
	fb = *(*int32)(unsafe.Add(a, _consts[1]))
	if fb != 0 {
		goto bA
	}
	bi = 0
bB:
	d = bi
	goto b
by:
	bd = 84
	goto bz
bA:
	bi = -1
	goto bB
a7:
	bk = 1436
	goto a8
a9:
	bl = 1435
	goto ba
a4:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	goto f
a6:
	m.StepsLeft = b - 1
	Fn5099(m, l0)
	a = m.M
	b = m.StepsLeft
	fr = m.ExcPending
	if fr != 0 {
		goto a
	}
	d = A
	goto b
a2:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 6
	fu = 0
	fv = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(l0))) = fv
	d = fu
	goto b
a3:
	ft = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B))) = ft + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 262
	goto c
a1:
	fx = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+2)))
	if fx != 1 {
		goto bC
	}
	C = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(l0))) = C
	fy = int32(*(*uint8)(unsafe.Add(a, uint32(C)+4)))
	if fy&64 == 0 {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 6
	goto c
bC:
	bs = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bs != 0 {
		goto bE
	}
	bt = 0
	m.StepsLeft = b - 1
	Fn5351(m, bt, 8403653, bt)
	a = m.M
	b = m.StepsLeft
	fA = m.ExcPending
	if fA != 0 {
		goto a
	}
	goto f
bD:
	fz = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(C))) = fz + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 262
	goto c
bE:
	D = *(*int32)(unsafe.Add(a, uint32(bs)+4))
	*(*int32)(unsafe.Add(a, uint32(l0))) = D
	fB = int32(*(*uint8)(unsafe.Add(a, uint32(D)+4)))
	if fB&64 != 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 6
		goto c
	}
	fC = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(D))) = fC + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 262
	goto c
j:
	E = 0
	fV = int32(*(*uint8)(unsafe.Add(a, uint32(c)+73)))
	if fV == E {
		d = E
		goto b
	}
	bA = *(*int32)(unsafe.Add(a, uint32(c)+64))
	fW = *(*int32)(unsafe.Add(a, uint32(bA)))
	bB = fW + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = bB
	if bB != 0 {
		d = E
		goto b
	}
	fX = *(*int32)(unsafe.Add(a, uint32(c)+64))
	m.StepsLeft = b - 1
	Fn5094(m, fX)
	a = m.M
	b = m.StepsLeft
	fY = m.ExcPending
	if fY != 0 {
		goto a
	}
	d = E
	goto b
aZ:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 2
	goto j
a0:
	m.StepsLeft = b - 1
	fP = Fn5140(m, c+48)
	a = m.M
	b = m.StepsLeft
	fQ = m.ExcPending
	if fQ != 0 {
		goto a
	}
	if fP != 0 {
		goto bF
	}
	bx = 2
bG:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bx
	fR = int32(*(*uint8)(unsafe.Add(a, uint32(c)+57)))
	if fR == 0 {
		goto j
	}
	by = *(*int32)(unsafe.Add(a, uint32(c)+48))
	fS = *(*int32)(unsafe.Add(a, uint32(by)))
	bz = fS + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = bz
	if bz != 0 {
		goto j
	}
	fT = *(*int32)(unsafe.Add(a, uint32(c)+48))
	m.StepsLeft = b - 1
	Fn5094(m, fT)
	a = m.M
	b = m.StepsLeft
	fU = m.ExcPending
	if fU != 0 {
		goto a
	}
	goto j
bF:
	bx = 3
	goto bG
aY:
	switch bD + -4 {
	default:
	case 1:
		goto bH
	case 2:
		goto bI
	case 3:
		goto bJ
	case 4:
		goto bK
	case 5, 6, 7, 8, 9, 10, 11, 12, 13:
		goto bL
	case 14:
		goto bM
	}
	m.StepsLeft = b - 1
	f3 = Fn5109(m, c+64, 0)
	a = m.M
	b = m.StepsLeft
	f4 = m.ExcPending
	if f4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l0))) = f3
	goto e
bM:
	m.StepsLeft = b - 1
	gK = Fn5140(m, c+64)
	a = m.M
	b = m.StepsLeft
	gL = m.ExcPending
	if gL != 0 {
		goto a
	}
	if gK != 0 {
		goto bN
	}
	bN = 2
bO:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bN
	goto e
bL:
	base.Wasm_trap_unreachable()
	for {
	}
bK:
	gs = *(*int32)(unsafe.Add(a, _consts[4]))
	m.StepsLeft = b - 1
	gt = Fn3221(m, gs)
	a = m.M
	b = m.StepsLeft
	gu = m.ExcPending
	if gu != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l0))) = gt
	gv = int32(*(*uint8)(unsafe.Add(a, uint32(c)+72)))
	switch gv + -1 {
	case 0:
		goto e
	default:
	case 4:
		goto bP
	case 6:
		goto bQ
	}
G:
	m.StepsLeft = b - 1
	bK = Fn5200(m)
	a = m.M
	b = m.StepsLeft
	gD = m.ExcPending
	if gD != 0 {
		goto a
	}
	gE = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(gE)+24)) = bK
	gF = *(*int32)(unsafe.Add(a, _consts[5]))
	gG = *(*int32)(unsafe.Add(a, uint32(gF)+72))
	m.StepsLeft = b - 1
	bL = Fn5228(m, bK, gG, c+64)
	a = m.M
	b = m.StepsLeft
	gH = m.ExcPending
	if gH != 0 {
		goto a
	}
	gI = int32(*(*uint8)(unsafe.Add(a, uint32(bL)+9)))
	if gI == 0 {
		goto e
	}
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	gJ = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = gJ + 1
	goto e
bJ:
	switch ad + -5 {
	case 0:
		goto bR
	case 1, 2:
		goto i
	case 3:
		goto bS
	default:
	}
	if ad != 1 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(l0))) = 10170688
	goto e
bI:
	m.StepsLeft = b - 1
	bE = Fn5123(m, c+64)
	a = m.M
	b = m.StepsLeft
	f6 = m.ExcPending
	if f6 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = bE
	f7 = *(*int32)(unsafe.Add(a, uint32(bE)+4))
	if f7&64 != 0 {
		goto bT
	}
	bF = 262
bU:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bF
	goto e
bH:
	m.StepsLeft = b - 1
	mX = Fn5122(m, c+64)
	a = m.M
	b = m.StepsLeft
	f5 = m.ExcPending
	if f5 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(l0))) = mX
	goto e
bT:
	bF = 6
	goto bU
bS:
	t = *(*int32)(unsafe.Add(a, uint32(c)+64))
	f9 = *(*int32)(unsafe.Add(a, uint32(t)+16))
	ga = *(*int32)(unsafe.Add(a, _consts[6]))
	if f9 == ga {
		goto i
	}
	gb = *(*int32)(unsafe.Add(a, uint32(t)+24))
	if gb != 0 {
		goto k
	}
	bG = *(*int32)(unsafe.Add(a, uint32(t)+20))
	gc = *(*int32)(unsafe.Add(a, uint32(bG)+100))
	if gc != 0 {
		goto k
	}
	gd = *(*int32)(unsafe.Add(a, uint32(bG)+56))
	if gd != 86 {
		goto k
	}
	ge = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if ge&-1073741824 == 1073741824 {
		goto k
	}
	m.StepsLeft = b - 1
	gf = Fn3114(m, t)
	a = m.M
	b = m.StepsLeft
	gg = m.ExcPending
	if gg != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l0))) = gf
	goto e
bR:
	ed = *(*float64)(unsafe.Add(a, uint32(c)+64))
	if base.F64_eq(ed, ed) != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn5112(m, 7)
	a = m.M
	b = m.StepsLeft
	f8 = m.ExcPending
	if f8 != 0 {
		goto a
	}
	goto i
k:
	ae = 1
	m.StepsLeft = b - 1
	p = Fn3173(m, c+64, ae)
	a = m.M
	b = m.StepsLeft
	gh = m.ExcPending
	if gh != 0 {
		goto a
	}
	if p == 0 {
		goto bV
	}
	bH = *(*int32)(unsafe.Add(a, uint32(c)+64))
	gi = *(*int32)(unsafe.Add(a, uint32(bH)+16))
	gj = *(*int32)(unsafe.Add(a, uint32(gi)+20))
	if gj != 0 {
		af = ae
		goto H
	}
	gk = *(*int32)(unsafe.Add(a, uint32(bH)+20))
	if gk != 10147600 {
		af = ae
		goto H
	}
	gl = int32(*(*uint8)(unsafe.Add(a, uint32(p)+4)))
	af = int32(uint32(gl&32) >> 5)
H:
	m.StepsLeft = b - 1
	gm = Fn5284(m, p, af)
	a = m.M
	b = m.StepsLeft
	gn = m.ExcPending
	if gn != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l0))) = gm
	gp = int32(*(*uint8)(unsafe.Add(a, uint32(p)+4)))
	if gp&64 != 0 {
		goto e
	}
	gq = *(*int32)(unsafe.Add(a, uint32(p)))
	bI = gq + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bI
	if bI != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn5253(m, p)
	a = m.M
	b = m.StepsLeft
	gr = m.ExcPending
	if gr != 0 {
		goto a
	}
	goto e
bV:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(l0))) = 10170688
	goto e
bP:
	ee = *(*float64)(unsafe.Add(a, uint32(c)+64))
	if base.F64_eq(ee, ee) != 0 {
		goto G
	}
	m.StepsLeft = b - 1
	Fn5112(m, 8)
	a = m.M
	b = m.StepsLeft
	gC = m.ExcPending
	if gC != 0 {
		goto a
	}
	goto G
bQ:
	gw = *(*int32)(unsafe.Add(a, uint32(c)+64))
	m.StepsLeft = b - 1
	ag = Fn5283(m, gw)
	a = m.M
	b = m.StepsLeft
	gx = m.ExcPending
	if gx != 0 {
		goto a
	}
	gy = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+4)))
	if gy&64 == 0 {
		bJ = ag
		goto bW
	}
	m.StepsLeft = b - 1
	gz = Fn5221(m, ag)
	a = m.M
	b = m.StepsLeft
	gA = m.ExcPending
	if gA != 0 {
		goto a
	}
	bJ = gz
bW:
	gB = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(gB)+24)) = bJ
	goto e
bN:
	bN = 3
	goto bO
aX:
	gR = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.StepsLeft = b - 1
	gS = Fn441(m, c+48, gR, l2, c+47, l4)
	a = m.M
	b = m.StepsLeft
	gT = m.ExcPending
	if gT != 0 {
		goto a
	}
	if gS == 0 {
		goto bX
	}
	gU = int32(*(*uint8)(unsafe.Add(a, uint32(c)+73)))
	if gU == 0 {
		d = bO
		goto b
	}
	ah = -1
	bP = *(*int32)(unsafe.Add(a, uint32(c)+64))
	gV = *(*int32)(unsafe.Add(a, uint32(bP)))
	bQ = gV + ah
	*(*int32)(unsafe.Add(a, uint32(bP))) = bQ
	if bQ != 0 {
		d = ah
		goto b
	}
	gW = *(*int32)(unsafe.Add(a, uint32(c)+64))
	m.StepsLeft = b - 1
	Fn5094(m, gW)
	a = m.M
	b = m.StepsLeft
	gX = m.ExcPending
	if gX != 0 {
		goto a
	}
	d = ah
	goto b
bX:
	m.StepsLeft = b - 1
	gY = Fn5140(m, c+48)
	a = m.M
	b = m.StepsLeft
	gZ = m.ExcPending
	if gZ != 0 {
		goto a
	}
	if gY != 0 {
		goto bY
	}
	bR = 2
bZ:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bR
	g0 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+57)))
	if g0 == 0 {
		goto o
	}
	bS = *(*int32)(unsafe.Add(a, uint32(c)+48))
	g1 = *(*int32)(unsafe.Add(a, uint32(bS)))
	bT = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = bT
	if bT != 0 {
		goto o
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	m.StepsLeft = b - 1
	Fn5094(m, g2)
	a = m.M
	b = m.StepsLeft
	g3 = m.ExcPending
	if g3 != 0 {
		goto a
	}
	goto o
bY:
	bR = 3
	goto bZ
aV:
	hj = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	hk = Fn441(m, l0, hj, l2, c+47, l4)
	a = m.M
	b = m.StepsLeft
	hl = m.ExcPending
	if hl != 0 {
		goto a
	}
	hm = int32(*(*uint8)(unsafe.Add(a, uint32(c)+73)))
	if hm == 0 {
		goto I
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(c)+64))
	hn = *(*int32)(unsafe.Add(a, uint32(b0)))
	b1 = hn + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = b1
	if b1 != 0 {
		goto I
	}
	ho = *(*int32)(unsafe.Add(a, uint32(c)+64))
	m.StepsLeft = b - 1
	Fn5094(m, ho)
	a = m.M
	b = m.StepsLeft
	hp = m.ExcPending
	if hp != 0 {
		goto a
	}
I:
	if hk != 0 {
		goto b0
	}
	b2 = 0
b1:
	d = b2
	goto b
aW:
	m.StepsLeft = b - 1
	hd = Fn441(m, l0, bW, l2, c+47, l4)
	a = m.M
	b = m.StepsLeft
	he = m.ExcPending
	if he != 0 {
		goto a
	}
	hf = int32(*(*uint8)(unsafe.Add(a, uint32(c)+73)))
	if hf == 0 {
		goto J
	}
	bX = *(*int32)(unsafe.Add(a, uint32(c)+64))
	hg = *(*int32)(unsafe.Add(a, uint32(bX)))
	bY = hg + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = bY
	if bY != 0 {
		goto J
	}
	hh = *(*int32)(unsafe.Add(a, uint32(c)+64))
	m.StepsLeft = b - 1
	Fn5094(m, hh)
	a = m.M
	b = m.StepsLeft
	hi = m.ExcPending
	if hi != 0 {
		goto a
	}
J:
	if hd != 0 {
		goto b2
	}
	bZ = 0
b3:
	d = bZ
	goto b
b2:
	bZ = -1
	goto b3
b0:
	b2 = -1
	goto b1
aU:
	hu = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.StepsLeft = b - 1
	hv = Fn441(m, l0, hu, l2, c+47, l4)
	a = m.M
	b = m.StepsLeft
	hw = m.ExcPending
	if hw != 0 {
		goto a
	}
	hx = int32(*(*uint8)(unsafe.Add(a, uint32(c)+73)))
	if hx == 0 {
		goto K
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(c)+64))
	hy = *(*int32)(unsafe.Add(a, uint32(b3)))
	b4 = hy + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = b4
	if b4 != 0 {
		goto K
	}
	hz = *(*int32)(unsafe.Add(a, uint32(c)+64))
	m.StepsLeft = b - 1
	Fn5094(m, hz)
	a = m.M
	b = m.StepsLeft
	hA = m.ExcPending
	if hA != 0 {
		goto a
	}
K:
	if hv != 0 {
		goto b4
	}
	b5 = 0
b5:
	d = b5
	goto b
b4:
	b5 = -1
	goto b5
aT:
	m.StepsLeft = b - 1
	hS = Fn5200(m)
	a = m.M
	b = m.StepsLeft
	hT = m.ExcPending
	if hT != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l0))) = hS
	ca = 0
	G = ca
b6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hU = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(hU) <= uint32(G) {
		d = ca
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1+12+G<<2)))
	hV = int32(*(*uint16)(unsafe.Add(a, uint32(H))))
	if hV != 258 {
		goto b7
	}
	hW = *(*int32)(unsafe.Add(a, uint32(H)+8))
	m.StepsLeft = b - 1
	hX = Fn441(m, c+64, hW, l2, c+47, l4)
	a = m.M
	b = m.StepsLeft
	hY = m.ExcPending
	if hY != 0 {
		goto a
	}
	if hX == 0 {
		goto b8
	}
	hZ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if hZ == 0 {
		goto f
	}
	ak = -1
	cb = *(*int32)(unsafe.Add(a, uint32(l0)))
	h0 = *(*int32)(unsafe.Add(a, uint32(cb)))
	cc = h0 + ak
	*(*int32)(unsafe.Add(a, uint32(cb))) = cc
	if cc != 0 {
		d = ak
		goto b
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn5094(m, h1)
	a = m.M
	b = m.StepsLeft
	h2 = m.ExcPending
	if h2 != 0 {
		goto a
	}
	d = ak
	goto b
h:
	G = G + 1
	goto b6
L:
	iL = *(*int32)(unsafe.Add(a, uint32(cw)))
	m.StepsLeft = b - 1
	Fn5094(m, iL)
	a = m.M
	b = m.StepsLeft
	iM = m.ExcPending
	if iM != 0 {
		goto a
	}
	goto h
b7:
	cj = *(*int32)(unsafe.Add(a, uint32(H)+12))
	if cj == 0 {
		goto b9
	}
	m.StepsLeft = b - 1
	ii = Fn441(m, c+64, cj, l2, c+47, l4)
	a = m.M
	b = m.StepsLeft
	ij = m.ExcPending
	if ij != 0 {
		goto a
	}
	if ii == 0 {
		goto M
	}
	ik = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if ik == 0 {
		goto f
	}
	an = -1
	ck = *(*int32)(unsafe.Add(a, uint32(l0)))
	il = *(*int32)(unsafe.Add(a, uint32(ck)))
	cl = il + an
	*(*int32)(unsafe.Add(a, uint32(ck))) = cl
	if cl != 0 {
		d = an
		goto b
	}
	im = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn5094(m, im)
	a = m.M
	b = m.StepsLeft
	in = m.ExcPending
	if in != 0 {
		goto a
	}
	d = an
	goto b
b8:
	h3 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+72)))
	if h3 != 7 {
		d2 = 8454880
		goto t
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)+64))
	h4 = *(*int32)(unsafe.Add(a, uint32(al)+20))
	h5 = *(*int32)(unsafe.Add(a, uint32(al)+16))
	i = h5
	am = h4
	cd = 0
ca:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if am == 0 {
		goto cb
	}
	h6 = int32(*(*uint8)(unsafe.Add(a, uint32(al)+8)))
	if h6&4 == 0 {
		goto cc
	}
	I = cd
	ce = i + 16
cd:
	h8 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if h8 == 0 {
		goto N
	}
	cf = *(*int32)(unsafe.Add(a, uint32(l0)))
	if I == 0 {
		goto ce
	}
	m.StepsLeft = b - 1
	h9 = Fn5226(m, cf, I, i)
	a = m.M
	b = m.StepsLeft
	ia = m.ExcPending
	if ia != 0 {
		goto a
	}
cf:
	ig = int32(*(*uint8)(unsafe.Add(a, uint32(i)+9)))
	if ig == 0 {
		goto N
	}
	ci = *(*int32)(unsafe.Add(a, uint32(i)))
	ih = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ih + 1
N:
	i = ce
	am = am + -1
	cd = I
	goto ca
cb:
	id = int32(*(*uint8)(unsafe.Add(a, uint32(c)+73)))
	if id == 0 {
		goto h
	}
	cg = *(*int32)(unsafe.Add(a, uint32(c)+64))
	ie = *(*int32)(unsafe.Add(a, uint32(cg)))
	ch = ie + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = ch
	if ch != 0 {
		goto h
	}
	cw = c + 64
	goto L
cc:
	h7 = *(*int32)(unsafe.Add(a, uint32(i)+20))
	I = h7
	ce = i + 24
	goto cd
ce:
	m.StepsLeft = b - 1
	ib = Fn5240(m, cf, i)
	a = m.M
	b = m.StepsLeft
	ic = m.ExcPending
	if ic != 0 {
		goto a
	}
	if ib != 0 {
		goto cf
	}
	d2 = 8507751
	goto t
M:
	io = *(*int32)(unsafe.Add(a, uint32(H)+8))
	m.StepsLeft = b - 1
	ip = Fn441(m, c+48, io, l2, c+47, l4)
	a = m.M
	b = m.StepsLeft
	iq = m.ExcPending
	if iq != 0 {
		goto a
	}
	if ip == 0 {
		goto cg
	}
	ir = int32(*(*uint8)(unsafe.Add(a, uint32(c)+73)))
	if ir == 0 {
		goto O
	}
	cm = *(*int32)(unsafe.Add(a, uint32(c)+64))
	is = *(*int32)(unsafe.Add(a, uint32(cm)))
	cn = is + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = cn
	if cn != 0 {
		goto O
	}
	it = *(*int32)(unsafe.Add(a, uint32(c)+64))
	m.StepsLeft = b - 1
	Fn5094(m, it)
	a = m.M
	b = m.StepsLeft
	iu = m.ExcPending
	if iu != 0 {
		goto a
	}
O:
	iv = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if iv == 0 {
		goto f
	}
	ao = -1
	co = *(*int32)(unsafe.Add(a, uint32(l0)))
	iw = *(*int32)(unsafe.Add(a, uint32(co)))
	cp = iw + ao
	*(*int32)(unsafe.Add(a, uint32(co))) = cp
	if cp != 0 {
		d = ao
		goto b
	}
	ix = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn5094(m, ix)
	a = m.M
	b = m.StepsLeft
	iy = m.ExcPending
	if iy != 0 {
		goto a
	}
	d = ao
	goto b
b9:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = 0
	goto M
cg:
	cq = *(*int32)(unsafe.Add(a, uint32(l0)))
	iz = int32(*(*uint8)(unsafe.Add(a, uint32(c)+72)))
	if iz != 0 {
		goto ch
	}
	m.StepsLeft = b - 1
	iA = Fn5240(m, cq, c+48)
	a = m.M
	b = m.StepsLeft
	iB = m.ExcPending
	if iB != 0 {
		goto a
	}
	if iA != 0 {
		goto h
	}
	cr = 0
	m.StepsLeft = b - 1
	Fn5351(m, cr, 8507751, cr)
	a = m.M
	b = m.StepsLeft
	iC = m.ExcPending
	if iC != 0 {
		goto a
	}
	goto v
ch:
	m.StepsLeft = b - 1
	iD = Fn3496(m, cq, c+64, c+48)
	a = m.M
	b = m.StepsLeft
	iE = m.ExcPending
	if iE != 0 {
		goto a
	}
	if iD == -1 {
		goto v
	}
	iF = int32(*(*uint8)(unsafe.Add(a, uint32(c)+73)))
	if iF == 0 {
		goto P
	}
	cs = *(*int32)(unsafe.Add(a, uint32(c)+64))
	iG = *(*int32)(unsafe.Add(a, uint32(cs)))
	ct = iG + -1
	*(*int32)(unsafe.Add(a, uint32(cs))) = ct
	if ct != 0 {
		goto P
	}
	iH = *(*int32)(unsafe.Add(a, uint32(c)+64))
	m.StepsLeft = b - 1
	Fn5094(m, iH)
	a = m.M
	b = m.StepsLeft
	iI = m.ExcPending
	if iI != 0 {
		goto a
	}
P:
	iJ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+57)))
	if iJ == 0 {
		goto h
	}
	cu = *(*int32)(unsafe.Add(a, uint32(c)+48))
	iK = *(*int32)(unsafe.Add(a, uint32(cu)))
	cv = iK + -1
	*(*int32)(unsafe.Add(a, uint32(cu))) = cv
	if cv != 0 {
		goto h
	}
	cw = c + 48
	goto L
aS:
	iS = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	if iS != 514 {
		goto ci
	}
	iT = int32(*(*uint8)(unsafe.Add(a, uint32(c)+72)))
	if iT&255 == 1 {
		cz = 1
		*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(cz)
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = cz
		goto c
	}
ci:
	iU = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.StepsLeft = b - 1
	iV = Fn441(m, c+48, iU, l2, c+47, l4)
	a = m.M
	b = m.StepsLeft
	iW = m.ExcPending
	if iW != 0 {
		goto a
	}
	if iV == 0 {
		goto cj
	}
	iX = int32(*(*uint8)(unsafe.Add(a, uint32(c)+73)))
	if iX == 0 {
		d = u
		goto b
	}
	ap = -1
	cA = *(*int32)(unsafe.Add(a, uint32(c)+64))
	iY = *(*int32)(unsafe.Add(a, uint32(cA)))
	cB = iY + ap
	*(*int32)(unsafe.Add(a, uint32(cA))) = cB
	if cB != 0 {
		d = ap
		goto b
	}
	iZ = *(*int32)(unsafe.Add(a, uint32(c)+64))
	m.StepsLeft = b - 1
	Fn5094(m, iZ)
	a = m.M
	b = m.StepsLeft
	i0 = m.ExcPending
	if i0 != 0 {
		goto a
	}
	d = ap
	goto b
cj:
	i1 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+56)))
	if i1 == 6 {
		goto Q
	}
	m.StepsLeft = b - 1
	i2 = Fn5117(m, c+48)
	a = m.M
	b = m.StepsLeft
	i3 = m.ExcPending
	if i3 != 0 {
		goto a
	}
	if i2 != 0 {
		goto Q
	}
	i4 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+73)))
	if i4 == 0 {
		goto R
	}
	cC = *(*int32)(unsafe.Add(a, uint32(c)+64))
	i5 = *(*int32)(unsafe.Add(a, uint32(cC)))
	cD = i5 + -1
	*(*int32)(unsafe.Add(a, uint32(cC))) = cD
	if cD != 0 {
		goto R
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(c)+64))
	m.StepsLeft = b - 1
	Fn5094(m, i6)
	a = m.M
	b = m.StepsLeft
	i7 = m.ExcPending
	if i7 != 0 {
		goto a
	}
R:
	i8 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+57)))
	if i8 == 0 {
		d = u
		goto b
	}
	aq = -1
	cE = *(*int32)(unsafe.Add(a, uint32(c)+48))
	i9 = *(*int32)(unsafe.Add(a, uint32(cE)))
	cF = i9 + aq
	*(*int32)(unsafe.Add(a, uint32(cE))) = cF
	if cF != 0 {
		d = aq
		goto b
	}
	ja = *(*int32)(unsafe.Add(a, uint32(c)+48))
	m.StepsLeft = b - 1
	Fn5094(m, ja)
	a = m.M
	b = m.StepsLeft
	jb = m.ExcPending
	if jb != 0 {
		goto a
	}
	d = aq
	goto b
Q:
	jc = int32(*(*uint8)(unsafe.Add(a, uint32(c)+72)))
	if jc == 8 {
		goto ck
	}
	m.StepsLeft = b - 1
	Fn3414(m, c+64, c+48)
	a = m.M
	b = m.StepsLeft
	jd = m.ExcPending
	if jd != 0 {
		goto a
	}
	je = int32(*(*uint8)(unsafe.Add(a, uint32(c)+73)))
	if je == 0 {
		goto S
	}
	cG = *(*int32)(unsafe.Add(a, uint32(c)+64))
	jf = *(*int32)(unsafe.Add(a, uint32(cG)))
	cH = jf + -1
	*(*int32)(unsafe.Add(a, uint32(cG))) = cH
	if cH != 0 {
		goto S
	}
	jg = *(*int32)(unsafe.Add(a, uint32(c)+64))
	m.StepsLeft = b - 1
	Fn5094(m, jg)
	a = m.M
	b = m.StepsLeft
	jh = m.ExcPending
	if jh != 0 {
		goto a
	}
S:
	ji = int32(*(*uint8)(unsafe.Add(a, uint32(c)+57)))
	if ji == 0 {
		goto T
	}
	cI = *(*int32)(unsafe.Add(a, uint32(c)+48))
	jj = *(*int32)(unsafe.Add(a, uint32(cI)))
	cJ = jj + -1
	*(*int32)(unsafe.Add(a, uint32(cI))) = cJ
	if cJ != 0 {
		goto T
	}
	jk = *(*int32)(unsafe.Add(a, uint32(c)+48))
	m.StepsLeft = b - 1
	Fn5094(m, jk)
	a = m.M
	b = m.StepsLeft
	jl = m.ExcPending
	if jl != 0 {
		goto a
	}
T:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	goto c
ck:
	cK = *(*int32)(unsafe.Add(a, uint32(c)+64))
	jm = *(*int32)(unsafe.Add(a, uint32(cK)+16))
	jn = int32(*(*uint8)(unsafe.Add(a, uint32(jm)+19)))
	if jn&16 != 0 {
		goto cl
	}
	cL = 0
	m.StepsLeft = b - 1
	Fn5351(m, cL, 8500061, cL)
	a = m.M
	b = m.StepsLeft
	jo = m.ExcPending
	if jo != 0 {
		goto a
	}
	jp = int32(*(*uint8)(unsafe.Add(a, uint32(c)+73)))
	if jp == 0 {
		goto U
	}
	cM = *(*int32)(unsafe.Add(a, uint32(c)+64))
	jq = *(*int32)(unsafe.Add(a, uint32(cM)))
	cN = jq + -1
	*(*int32)(unsafe.Add(a, uint32(cM))) = cN
	if cN != 0 {
		goto U
	}
	jr = *(*int32)(unsafe.Add(a, uint32(c)+64))
	m.StepsLeft = b - 1
	Fn5094(m, jr)
	a = m.M
	b = m.StepsLeft
	js = m.ExcPending
	if js != 0 {
		goto a
	}
U:
	jt = int32(*(*uint8)(unsafe.Add(a, uint32(c)+57)))
	if jt == 0 {
		d = u
		goto b
	}
	ar = -1
	cO = *(*int32)(unsafe.Add(a, uint32(c)+48))
	ju = *(*int32)(unsafe.Add(a, uint32(cO)))
	cP = ju + ar
	*(*int32)(unsafe.Add(a, uint32(cO))) = cP
	if cP != 0 {
		d = ar
		goto b
	}
	jv = *(*int32)(unsafe.Add(a, uint32(c)+48))
	m.StepsLeft = b - 1
	Fn5094(m, jv)
	a = m.M
	b = m.StepsLeft
	jw = m.ExcPending
	if jw != 0 {
		goto a
	}
	d = ar
	goto b
cl:
	jx = *(*int32)(unsafe.Add(a, uint32(c)+48))
	m.StepsLeft = b - 1
	J = Fn3563(m, l2, cK, jx, 0, l0)
	a = m.M
	b = m.StepsLeft
	jy = m.ExcPending
	if jy != 0 {
		goto a
	}
	jz = *(*int32)(unsafe.Add(a, _consts[1]))
	if jz == 0 {
		goto cm
	}
	jA = int32(*(*uint8)(unsafe.Add(a, uint32(c)+73)))
	if jA == 0 {
		goto V
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(c)+64))
	jB = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cR = jB + -1
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cR
	if cR != 0 {
		goto V
	}
	jC = *(*int32)(unsafe.Add(a, uint32(c)+64))
	m.StepsLeft = b - 1
	Fn5094(m, jC)
	a = m.M
	b = m.StepsLeft
	jD = m.ExcPending
	if jD != 0 {
		goto a
	}
V:
	jE = int32(*(*uint8)(unsafe.Add(a, uint32(c)+57)))
	if jE == 0 {
		d = u
		goto b
	}
	as = -1
	cS = *(*int32)(unsafe.Add(a, uint32(c)+48))
	jF = *(*int32)(unsafe.Add(a, uint32(cS)))
	cT = jF + as
	*(*int32)(unsafe.Add(a, uint32(cS))) = cT
	if cT != 0 {
		d = as
		goto b
	}
	jG = *(*int32)(unsafe.Add(a, uint32(c)+48))
	m.StepsLeft = b - 1
	Fn5094(m, jG)
	a = m.M
	b = m.StepsLeft
	jH = m.ExcPending
	if jH != 0 {
		goto a
	}
	d = as
	goto b
cm:
	if l0 == J {
		goto W
	}
	at = *(*int32)(unsafe.Add(a, uint32(J)))
	jI = *(*int32)(unsafe.Add(a, uint32(J)+4))
	cU = *(*int32)(unsafe.Add(a, uint32(J)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = cU
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = jI
	*(*int32)(unsafe.Add(a, uint32(l0))) = at
	if cU&65280 == 0 {
		goto W
	}
	jJ = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(at))) = jJ + 1
W:
	jK = int32(*(*uint8)(unsafe.Add(a, uint32(c)+73)))
	if jK == 0 {
		goto X
	}
	cV = *(*int32)(unsafe.Add(a, uint32(c)+64))
	jL = *(*int32)(unsafe.Add(a, uint32(cV)))
	cW = jL + -1
	*(*int32)(unsafe.Add(a, uint32(cV))) = cW
	if cW != 0 {
		goto X
	}
	jM = *(*int32)(unsafe.Add(a, uint32(c)+64))
	m.StepsLeft = b - 1
	Fn5094(m, jM)
	a = m.M
	b = m.StepsLeft
	jN = m.ExcPending
	if jN != 0 {
		goto a
	}
X:
	K = 0
	jO = int32(*(*uint8)(unsafe.Add(a, uint32(c)+57)))
	if jO == K {
		d = K
		goto b
	}
	cX = *(*int32)(unsafe.Add(a, uint32(c)+48))
	jP = *(*int32)(unsafe.Add(a, uint32(cX)))
	cY = jP + -1
	*(*int32)(unsafe.Add(a, uint32(cX))) = cY
	if cY != 0 {
		d = K
		goto b
	}
	jQ = *(*int32)(unsafe.Add(a, uint32(c)+48))
	m.StepsLeft = b - 1
	Fn5094(m, jQ)
	a = m.M
	b = m.StepsLeft
	jR = m.ExcPending
	if jR != 0 {
		goto a
	}
	d = K
	goto b
aQ:
	m.StepsLeft = b - 1
	k = Fn5197(m, g+40, L)
	a = m.M
	b = m.StepsLeft
	j1 = m.ExcPending
	if j1 != 0 {
		goto a
	}
	if k == 0 {
		goto cn
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if c1&1 != 0 {
		f = k
		goto n
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if c2 == l2 {
		f = k
		goto n
	}
	if c1&4 != 0 {
		goto Y
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if c3 == 0 {
		ax = c2
		goto co
	}
	j2 = *(*int32)(unsafe.Add(a, uint32(c3)+12))
	ax = j2
co:
	N = ax
cp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if N != 0 {
		goto cq
	}
	v = l2
cr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c4 = base.B2i32(v != 0)
	if v == ax {
		ay = c4
		goto p
	}
	if v == 0 {
		ay = c4
		goto p
	}
	j3 = *(*int32)(unsafe.Add(a, uint32(v)+8))
	v = j3
	goto cr
cn:
	j8 = *(*int32)(unsafe.Add(a, uint32(g)+216))
	if j8 == 0 {
		goto cs
	}
	c6 = 0
	m.StepsLeft = b - 1
	Fn5351(m, c6, 8419618, c6)
	a = m.M
	b = m.StepsLeft
	j9 = m.ExcPending
	if j9 != 0 {
		goto a
	}
	d = j
	goto b
Y:
	j5 = *(*int32)(unsafe.Add(a, uint32(g)+216))
	if j5 == 0 {
		goto ct
	}
	c5 = 0
	m.StepsLeft = b - 1
	Fn5351(m, c5, 8419618, c5)
	a = m.M
	b = m.StepsLeft
	j6 = m.ExcPending
	if j6 != 0 {
		goto a
	}
	d = j
	goto b
cu:
	if ay != 0 {
		f = k
		goto n
	}
	goto Y
cv:
	j4 = *(*int32)(unsafe.Add(a, uint32(N)+8))
	N = j4
	goto cp
p:
	goto cu
cq:
	if N != l2 {
		goto cv
	}
	ay = 1
	goto p
ct:
	m.StepsLeft = b - 1
	Fn3156(m, k, L, l2)
	a = m.M
	b = m.StepsLeft
	j7 = m.ExcPending
	if j7 != 0 {
		goto a
	}
	d = j
	goto b
cs:
	m.StepsLeft = b - 1
	Fn3612(m, g, L)
	a = m.M
	b = m.StepsLeft
	ka = m.ExcPending
	if ka != 0 {
		goto a
	}
	d = j
	goto b
aR:
	if c7&64 == 0 {
		goto cw
	}
	m.StepsLeft = b - 1
	Fn3157(m, f)
	a = m.M
	b = m.StepsLeft
	kc = m.ExcPending
	if kc != 0 {
		goto a
	}
	d = j
	goto b
cw:
	c8 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	kd = int32(*(*uint8)(unsafe.Add(a, uint32(c8)+16)))
	if kd&2 == 0 {
		goto cx
	}
	ke = *(*int32)(unsafe.Add(a, uint32(c8)+4))
	kf = *(*int32)(unsafe.Add(a, uint32(f)+8))
	c9 = 16
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = kf + c9
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = ke + c9
	m.StepsLeft = b - 1
	Fn5342(m, 8192, 8406369, c+32)
	a = m.M
	b = m.StepsLeft
	kg = m.ExcPending
	if kg != 0 {
		goto a
	}
	kh = *(*int32)(unsafe.Add(a, _consts[1]))
	if kh != 0 {
		d = j
		goto b
	}
cx:
	da = *(*int32)(unsafe.Add(a, uint32(au)+8))
	if da&1 != 0 {
		ki = *(*int32)(unsafe.Add(a, _consts[2]))
		*(*int32)(unsafe.Add(a, uint32(ki+da))) = f
		s = g
		q = f
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(au)+8)) = f
	s = g
	q = f
	goto g
aL:
	dd = l + 16
	de = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aC = de
cy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aC != 0 {
		goto cz
	}
	O = 0
cA:
	if O == 0 {
		n = 0
		goto l
	}
	m.StepsLeft = b - 1
	kr = Fn3644(m, O+1, de+dd+(O^-1))
	a = m.M
	b = m.StepsLeft
	ks = m.ExcPending
	if ks != 0 {
		goto a
	}
	n = kr
	goto l
cB:
	O = dg
	goto cA
cz:
	df = aC + -1
	dg = df + dd
	kq = int32(*(*uint8)(unsafe.Add(a, uint32(dg))))
	if kq != 92 {
		aC = df
		goto cy
	}
	goto cB
aM:
	m.StepsLeft = b - 1
	Fn5416(m, l)
	a = m.M
	b = m.StepsLeft
	ku = m.ExcPending
	if ku != 0 {
		goto a
	}
	goto m
aN:
	dk = 16
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = db + dk
	m.StepsLeft = b - 1
	Fn5351(m, 0, 8563291, c+dk)
	a = m.M
	b = m.StepsLeft
	kw = m.ExcPending
	if kw != 0 {
		goto a
	}
	goto f
aO:
	*(*int32)(unsafe.Add(a, uint32(az)+8)) = n
	s = 0
	q = n
	goto g
q:
	lg = *(*int32)(unsafe.Add(a, _consts[1]))
	if lg == 0 {
		goto c
	}
	dx = *(*int32)(unsafe.Add(a, uint32(l0)))
	lh = *(*int32)(unsafe.Add(a, uint32(dx)+4))
	*(*int32)(unsafe.Add(a, uint32(dx)+4)) = lh | 256
	m.StepsLeft = b - 1
	Fn5095(m, l0)
	a = m.M
	b = m.StepsLeft
	li = m.ExcPending
	if li != 0 {
		goto a
	}
	d = aD
	goto b
aD:
	x = dn << 4
	if uint32(x) < 32769 {
		goto cC
	}
	m.StepsLeft = b - 1
	kZ = Fn5415(m, x)
	a = m.M
	b = m.StepsLeft
	k0 = m.ExcPending
	if k0 != 0 {
		goto a
	}
	r = kZ
cD:
	R = 0
	aH = o + 12
	aI = r
cE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k1 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if uint32(k1) <= uint32(R) {
		goto cF
	}
	k2 = *(*int32)(unsafe.Add(a, uint32(aH)))
	m.StepsLeft = b - 1
	k3 = Fn441(m, aI, k2, l2, c+47, l4)
	a = m.M
	b = m.StepsLeft
	k4 = m.ExcPending
	if k4 != 0 {
		goto a
	}
	if k3 != -1 {
		goto cG
	}
	aJ = R
	aK = r
cH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aJ != 0 {
		goto cI
	}
	if uint32(x) <= 32768 {
		goto z
	}
	m.StepsLeft = b - 1
	Fn5416(m, r)
	a = m.M
	b = m.StepsLeft
	k5 = m.ExcPending
	if k5 != 0 {
		goto a
	}
	goto z
aF:
	dp = *(*int32)(unsafe.Add(a, uint32(l0)))
	kT = *(*int32)(unsafe.Add(a, uint32(dp)+20))
	kU = *(*int32)(unsafe.Add(a, uint32(kT)+64))
	m.StepsLeft = b - 1
	dq = m.T0[kU].(func(*base.Module, int32) int32)(m, dp)
	a = m.M
	b = m.StepsLeft
	kV = m.ExcPending
	if kV != 0 {
		goto a
	}
	if dq == 0 {
		goto cJ
	}
	dr = *(*int32)(unsafe.Add(a, uint32(l0)))
	kW = *(*int32)(unsafe.Add(a, uint32(dr)+16))
	aG = 0
	m.StepsLeft = b - 1
	Fn4818(m, dq, dr, kW, aG, aG, aG, w)
	a = m.M
	b = m.StepsLeft
	kX = m.ExcPending
	if kX != 0 {
		goto a
	}
cJ:
	m.StepsLeft = b - 1
	Fn5253(m, w)
	a = m.M
	b = m.StepsLeft
	kY = m.ExcPending
	if kY != 0 {
		goto a
	}
	goto q
aG:
	kI = *(*int32)(unsafe.Add(a, uint32(P)+12))
	kJ = *(*int32)(unsafe.Add(a, uint32(P)+8))
	kK = *(*int32)(unsafe.Add(a, uint32(kJ)+8))
	Q = kK
	do = kI
	goto aH
y:
	aE = aE + 1
	aF = aF + 4
	goto aE
aJ:
	m.StepsLeft = b - 1
	kR = Fn5240(m, w, c+64)
	a = m.M
	b = m.StepsLeft
	kS = m.ExcPending
	if kS != 0 {
		goto a
	}
	goto y
cC:
	ds = c - (x+15)&-16
	m.G0 = ds
	r = ds
	goto cD
cG:
	R = R + 1
	aH = aH + 4
	aI = aI + 16
	goto cE
cF:
	dt = *(*int32)(unsafe.Add(a, uint32(l0)))
	k7 = *(*int32)(unsafe.Add(a, uint32(dt)+20))
	k8 = *(*int32)(unsafe.Add(a, uint32(k7)+64))
	m.StepsLeft = b - 1
	du = m.T0[k8].(func(*base.Module, int32) int32)(m, dt)
	a = m.M
	b = m.StepsLeft
	k9 = m.ExcPending
	if k9 != 0 {
		goto a
	}
	if du == 0 {
		goto cK
	}
	dv = *(*int32)(unsafe.Add(a, uint32(l0)))
	la = *(*int32)(unsafe.Add(a, uint32(dv)+16))
	dw = 0
	lb = *(*int32)(unsafe.Add(a, uint32(o)+8))
	m.StepsLeft = b - 1
	Fn4818(m, du, dv, la, dw, lb, r, dw)
	a = m.M
	b = m.StepsLeft
	lc = m.ExcPending
	if lc != 0 {
		goto a
	}
cK:
	aL = 0
	aM = r
cL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ld = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if uint32(aL) < uint32(ld) {
		goto cM
	}
	if uint32(x) <= 32768 {
		goto q
	}
	m.StepsLeft = b - 1
	Fn5416(m, r)
	a = m.M
	b = m.StepsLeft
	le = m.ExcPending
	if le != 0 {
		goto a
	}
	goto q
cI:
	m.StepsLeft = b - 1
	Fn5095(m, aK)
	a = m.M
	b = m.StepsLeft
	k6 = m.ExcPending
	if k6 != 0 {
		goto a
	}
	aJ = aJ + -1
	aK = aK + 16
	goto cH
cM:
	m.StepsLeft = b - 1
	Fn5095(m, aM)
	a = m.M
	b = m.StepsLeft
	lf = m.ExcPending
	if lf != 0 {
		goto a
	}
	aL = aL + 1
	aM = aM + 16
	goto cL
aC:
	lu = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if l2 != 0 {
		goto cN
	}
	dC = c
	dD = aU
cO:
	lC = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+2)))
	m.StepsLeft = b - 1
	S = Fn251(m, ll, lu, l2, lC)
	a = m.M
	b = m.StepsLeft
	lD = m.ExcPending
	if lD != 0 {
		goto a
	}
	if l2 == 0 {
		goto cP
	}
	*(*int32)(unsafe.Add(a, _consts[7])) = dC
	*(*int32)(unsafe.Add(a, _consts[8])) = dD
cP:
	if S != 0 {
		goto cQ
	}
	dE = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = dE
	lE = int32(*(*uint8)(unsafe.Add(a, uint32(c)+57)))
	if lE == dE {
		d = aN
		goto b
	}
	aP = -1
	dF = *(*int32)(unsafe.Add(a, uint32(c)+48))
	lF = *(*int32)(unsafe.Add(a, uint32(dF)))
	dG = lF + aP
	*(*int32)(unsafe.Add(a, uint32(dF))) = dG
	if dG != 0 {
		d = aP
		goto b
	}
	lG = *(*int32)(unsafe.Add(a, uint32(c)+48))
	m.StepsLeft = b - 1
	Fn5094(m, lG)
	a = m.M
	b = m.StepsLeft
	lH = m.ExcPending
	if lH != 0 {
		goto a
	}
	d = aP
	goto b
cN:
	lv = 1224
	lw = *(*int32)(unsafe.Add(a, _consts[8]))
	lx = *(*int32)(unsafe.Add(a, uint32(l2)+316))
	*(*int32)(unsafe.Add(a, _consts[8])) = lx
	ly = 1228
	lz = *(*int32)(unsafe.Add(a, _consts[7]))
	lA = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	if lA&65534 == 64 {
		goto cR
	}
	dB = 4
cS:
	lB = *(*int32)(unsafe.Add(a, uint32(l1+dB)))
	*(*int32)(unsafe.Add(a, _consts[7])) = lB
	dC = lz
	dD = lw
	goto cO
cR:
	dB = 20
	goto cS
cQ:
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	lI = *(*int32)(unsafe.Add(a, uint32(S)+4))
	dH = *(*int32)(unsafe.Add(a, uint32(S)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = dH
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = lI
	*(*int32)(unsafe.Add(a, uint32(l0))) = T
	if dH&65280 == 0 {
		goto Z
	}
	dI = *(*int32)(unsafe.Add(a, uint32(T)+4))
	if dI&128 == 0 {
		goto cT
	}
	if dI&15 != 8 {
		goto cU
	}
cT:
	lJ = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(T))) = lJ + 1
Z:
	U = 0
	lL = int32(*(*uint8)(unsafe.Add(a, uint32(c)+57)))
	if lL == U {
		d = U
		goto b
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(c)+48))
	lM = *(*int32)(unsafe.Add(a, uint32(dJ)))
	dK = lM + -1
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dK
	if dK != 0 {
		d = U
		goto b
	}
	lN = *(*int32)(unsafe.Add(a, uint32(c)+48))
	m.StepsLeft = b - 1
	Fn5094(m, lN)
	a = m.M
	b = m.StepsLeft
	lO = m.ExcPending
	if lO != 0 {
		goto a
	}
	d = U
	goto b
cU:
	m.StepsLeft = b - 1
	Fn5099(m, l0)
	a = m.M
	b = m.StepsLeft
	lK = m.ExcPending
	if lK != 0 {
		goto a
	}
	goto Z
aA:
	m.StepsLeft = b - 1
	Fn5345(m, 64, 8474265, 0)
	a = m.M
	b = m.StepsLeft
	mn = m.ExcPending
	if mn != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aB:
	lU = int32(*(*uint8)(unsafe.Add(a, uint32(c)+72)))
	if lU != 8 {
		goto cV
	}
	lV = int32(*(*uint8)(unsafe.Add(a, uint32(c)+73)))
	if lV == 0 {
		goto aa
	}
	dM = *(*int32)(unsafe.Add(a, uint32(c)+64))
	lW = *(*int32)(unsafe.Add(a, uint32(dM)))
	dN = lW + -1
	*(*int32)(unsafe.Add(a, uint32(dM))) = dN
	if dN != 0 {
		goto aa
	}
	lX = *(*int32)(unsafe.Add(a, uint32(c)+64))
	m.StepsLeft = b - 1
	Fn5094(m, lX)
	a = m.M
	b = m.StepsLeft
	lY = m.ExcPending
	if lY != 0 {
		goto a
	}
aa:
	dO = 0
	m.StepsLeft = b - 1
	Fn5351(m, dO, 8454570, dO)
	a = m.M
	b = m.StepsLeft
	lZ = m.ExcPending
	if lZ != 0 {
		goto a
	}
	d = aQ
	goto b
cV:
	l5 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.StepsLeft = b - 1
	l6 = Fn441(m, c+48, l5, l2, c+47, l4)
	a = m.M
	b = m.StepsLeft
	l7 = m.ExcPending
	if l7 != 0 {
		goto a
	}
	if l6 == 0 {
		goto cW
	}
	l8 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+73)))
	if l8 == 0 {
		d = aQ
		goto b
	}
	aR = -1
	dP = *(*int32)(unsafe.Add(a, uint32(c)+64))
	l9 = *(*int32)(unsafe.Add(a, uint32(dP)))
	dQ = l9 + aR
	*(*int32)(unsafe.Add(a, uint32(dP))) = dQ
	if dQ != 0 {
		d = aR
		goto b
	}
	ma = *(*int32)(unsafe.Add(a, uint32(c)+64))
	m.StepsLeft = b - 1
	Fn5094(m, ma)
	a = m.M
	b = m.StepsLeft
	mb = m.ExcPending
	if mb != 0 {
		goto a
	}
	d = aR
	goto b
cW:
	mc = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+2)))
	m.StepsLeft = b - 1
	Fn3617(m, l0, c+64, c+48, (0-mc&1)&3)
	a = m.M
	b = m.StepsLeft
	md = m.ExcPending
	if md != 0 {
		goto a
	}
	me = int32(*(*uint8)(unsafe.Add(a, uint32(c)+73)))
	if me == 0 {
		goto ab
	}
	dR = *(*int32)(unsafe.Add(a, uint32(c)+64))
	mf = *(*int32)(unsafe.Add(a, uint32(dR)))
	dS = mf + -1
	*(*int32)(unsafe.Add(a, uint32(dR))) = dS
	if dS != 0 {
		goto ab
	}
	mg = *(*int32)(unsafe.Add(a, uint32(c)+64))
	m.StepsLeft = b - 1
	Fn5094(m, mg)
	a = m.M
	b = m.StepsLeft
	mh = m.ExcPending
	if mh != 0 {
		goto a
	}
ab:
	mi = int32(*(*uint8)(unsafe.Add(a, uint32(c)+57)))
	if mi == 0 {
		goto ac
	}
	dT = *(*int32)(unsafe.Add(a, uint32(c)+48))
	mj = *(*int32)(unsafe.Add(a, uint32(dT)))
	dU = mj + -1
	*(*int32)(unsafe.Add(a, uint32(dT))) = dU
	if dU != 0 {
		goto ac
	}
	mk = *(*int32)(unsafe.Add(a, uint32(c)+48))
	m.StepsLeft = b - 1
	Fn5094(m, mk)
	a = m.M
	b = m.StepsLeft
	ml = m.ExcPending
	if ml != 0 {
		goto a
	}
ac:
	mm = *(*int32)(unsafe.Add(a, _consts[1]))
	if mm != 0 {
		goto cX
	}
	dV = 0
cY:
	d = dV
	goto b
cX:
	dV = -1
	goto cY
}
func Fn1555(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ho, c, hp, r, hq, aw, cW, ax, hr, ay, hs, cX, ht, cY, cZ, c0 int32
	var hu, hv, hw, az, c1, aA, hx, aB, hy, c2, hz, c3, c4, c5, hA, hB int32
	var c6, c7, aC, K, c8, c9, hC, aD, hD, hE, da, L, aE, db, dc, hF int32
	var aF, N, aG, dd, aH, hG, aI, hH, de, hI, df, dg, dh, hJ, aJ, hK int32
	var aK, hL, aL, hM, hN, aM, di, hO, hP, aN, dj, aO, hQ, aP, hR, dk int32
	var hS, dl, dm, dn, hT, hU, do, dp, aQ, O, dq, dr, hV, aR, hW, hX int32
	var ds, P, aS, dt, du, hY, aT, Q, aU, dv, aV, hZ, aW, h0, dw, h1 int32
	var dx, dy, dz, h2, aX, h3, aY, h4, aZ, h5, h6, a0, dA, h7, h8, e int32
	var h9, ia, a1, dB, a2, ib, a3, ic, dC, id, dD, dE, dF, ie, a4, dG int32
	var a5, ig, a6, ih, dH, ii, dI, dJ, dK, ij, ik, dL, n, dM, a7, il int32
	var dN, im, in, dO, a8, io, a9, ip, k, o, dP, iq, dQ, ir, is, it int32
	var R, dR, ba, iu, z, iv, iw, u, s, ix, iy, A, iz, iA, i, bb int32
	var dS, bc, iB, bd, iC, dT, iD, dU, dV, dW, iE, iF, iG, iH, iI, dX int32
	var S, be, dY, dZ, iJ, T, bf, bg, d0, bh, iK, bi, iL, d1, iM, d2 int32
	var d3, d4, iN, bj, d5, bk, iO, bl, iP, d6, iQ, d7, d8, d9, iR, iS int32
	var U, bm, ea, bn, iT, bo, iU, eb, iV, ec, ed, ee, ef, iW, bp, iX int32
	var bq, iY, br, iZ, i0, bs, eg, i1, i2, eh, V, bt, ei, bu, i3, bv int32
	var i4, ej, i5, ek, el, em, en, i6, bw, eo, bx, i7, by, i8, ep, i9 int32
	var eq, er, es, ja, jb, jc, jd, et, je, jf, jg, eu, jh, ji, ev, jj int32
	var bz, jk, jl, jm, jn, jo, jp, jq, jr, js, jt, ju, ew, jv, bA, ex int32
	var bB, jw, bC, jx, ey, jy, ez, eA, eB, jz, jA, jB, jC, jD, jE, eC int32
	var W, bD, eD, eE, jF, X, bE, bF, eF, bG, jG, bH, jH, eG, jI, eH int32
	var eI, eJ, jJ, bI, eK, bJ, jK, bK, jL, eL, jM, eM, eN, eO, jN, jO int32
	var bL, jP, jQ, eP, j, Y, eQ, bM, jR, jS, jT, eR, B, eS, eT, jU int32
	var jV, jW, jX, jY, eU, jZ, eV, eW, j0, j1, j2, bN, j3, bO, j4, bP int32
	var j5, j6, bQ, eX, j7, j8, j9, bR, ka, eY, kb, kc, eZ, kd, ke, kf int32
	var Z, e0, bS, aa, e1, e2, kg, bT, kh, ki, e3, ab, bU, e4, e5, kj int32
	var bV, ac, e6, ad, e7, bW, ae, e8, e9, kk, bX, kl, km, fa, af, bY int32
	var fb, fc, kn, bZ, ag, fd, b0, fe, b1, ko, b2, kp, ff, kq, fg, b3 int32
	var fh, fi, kr, fj, fk, ks, fl, kt, ku, fm, b4, fn, kv, fo, fp, kw int32
	var fq, fr, kx, ky, kz, ah, kA, kB, kC, fs, kD, ft, kE, fu, fv, ai int32
	var kF, kG, C, b5, fw, b6, kH, b7, kI, fx, kJ, fy, fz, fA, kK, kL int32
	var fB, kM, kN, fC, kO, D, b8, kP, fD, fE, b9, fF, aj, ak, kQ, fG int32
	var kR, kS, fH, ca, fI, cb, cc, v, kT, fJ, kU, kV, kW, kX, cd, kY int32
	var kZ, k0, fK, k1, k2, k3, k4, k5, k6, k7, l, k8, al, p, k9, la int32
	var lb, lc, ld, am, t, le, fL, lf, lg, E, ce, cf, fM, lh, an, fN int32
	var li, fO, lj, lk, ll, fP, lm, q, d, ln, lo, lp, lq, fQ, lr, ls int32
	var lt, fR, fS, fT, lu, cg, lv, lw, g, lx, ly, lz, lA, lB, fU, lC int32
	var fV, lD, fW, lE, fX, lF, fY, lG, lH, lI, lJ, fZ, f0, lK, lL, h int32
	var lM, lN, lO, lP, lQ, f1, lR, f2, lS, f3, lT, f4, lU, f5, lV, lW int32
	var lX, lY, f6, lZ, l5, l6, f7, l7, f8, l8, w, l9, f9, ma, mb, mc int32
	var ao, ch, ga, gb, ap, ci, cj, md, gc, me, mf, gd, ge, gf, aq, ck int32
	var gg, gh, mg, ar, cl, cm, gi, cn, mh, co, mi, gj, mj, gk, gl, gm int32
	var mk, cp, gn, cq, ml, cr, mm, gp, mn, gq, gr, gs, mo, mp, gt, cs int32
	var ct, mq, mr, cu, ms, F, mt, gu, mu, mv, mw, gv, mx, gw, gx, gy int32
	var my, cv, mz, cw, mA, cx, mB, mC, cy, gz, mD, mE, cz, gA, cA, mF int32
	var cB, mG, gB, mH, gC, gD, gE, mI, f, mJ, gF, cC, mK, gG, mL, mM int32
	var gH, as, mN, mO, mP, mQ, gI, mR, mS, mT, mU, gJ, mV, mW, mX, mY int32
	var mZ, m0, m1, m2, m3, gK, m4, G, m5, gL, m6, m7, m8, cD, gM, cE int32
	var m9, cF, na, gN, nb, gO, gP, gQ, nc, nd, H, ne, gR, nf, ng, nh int32
	var gS, ni, nj, nk, nl, nm, x, nn, at, no, au, np, av, nq, cG, y int32
	var gT, gU, gV, gW, cH, gX, gY, gZ, cI, g0, g1, nr, I, J, g2, cJ int32
	var g3, cK, ns, cL, nt, g4, nu, cM, g5, g6, g7, nv, g8, nw, nx, ny int32
	var cN, g9, cO, nz, cP, nA, ha, nB, hb, hc, hd, nC, nD, cQ, he, cR int32
	var nE, cS, nF, hf, nG, hg, hh, hi, nH, cT, hj, cU, nI, cV, nJ, hk int32
	var nK, hl, hm, hn, nL int32
	var nM, nN, nO int64
	var nP float64
	_, _, _, _, _, _, _, _ = ir, jh, jl, jB, kV, kZ, mW, nl
	ho = m.G0
	c = ho - 1232
	m.G0 = c
	hp = *(*int32)(unsafe.Add(a, _consts[1]))
	if hp != 0 {
		goto b
	}
	if l2 == 0 {
		goto q
	}
	m.StepsLeft = b - 1
	r = Fn1556(m, l2, l1, l3)
	a = m.M
	b = m.StepsLeft
	hq = m.ExcPending
	if hq != 0 {
		goto a
	}
	switch r + 1 {
	case 0:
		goto G
	case 1:
		goto q
	default:
	}
	hw = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	switch hw + -8 {
	case 0:
		goto H
	default:
	case 2:
		goto I
	}
q:
	e = l1
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h9 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	switch h9 + -1 {
	case 0:
		goto K
	case 1:
		goto L
	case 2:
		goto M
	case 3:
		goto N
	case 4:
		goto O
	case 5:
		goto P
	case 6:
		goto Q
	case 7:
		goto R
	default:
	case 9:
		goto S
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if a1 != 0 {
		goto T
	}
	a3 = 4
U:
	m.StepsLeft = b - 1
	Fn5447(m, l0, a3)
	a = m.M
	b = m.StepsLeft
	ic = m.ExcPending
	if ic != 0 {
		goto a
	}
	dC = *(*int32)(unsafe.Add(a, uint32(l0)))
	id = *(*int32)(unsafe.Add(a, uint32(dC)+12))
	dD = dC
	dE = id
	dF = a3
V:
	*(*int32)(unsafe.Add(a, uint32(dD+dE)+16)) = 993016425
	ie = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(ie)+12)) = dF
b:
	m.G0 = c + 1232
	m.StepsLeft = b
	return
G:
	aw = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aw != 0 {
		goto W
	}
	ay = 2
X:
	m.StepsLeft = b - 1
	Fn5447(m, l0, ay)
	a = m.M
	b = m.StepsLeft
	hs = m.ExcPending
	if hs != 0 {
		goto a
	}
	cX = *(*int32)(unsafe.Add(a, uint32(l0)))
	ht = *(*int32)(unsafe.Add(a, uint32(cX)+12))
	cY = cX
	cZ = ht
	c0 = ay
Y:
	hu = 15182
	*(*uint16)(unsafe.Add(a, uint32(cY+cZ)+16)) = uint16(hu)
	hv = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(hv)+12)) = c0
	goto b
a:
	m.StepsLeft = b
	return
W:
	cW = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	ax = cW + 2
	hr = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(ax) < uint32(hr) {
		cY = aw
		cZ = cW
		c0 = ax
		goto Y
	}
	ay = ax
	goto X
H:
	aN = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aN != 0 {
		goto Z
	}
	aP = 2
aa:
	m.StepsLeft = b - 1
	Fn5447(m, l0, aP)
	a = m.M
	b = m.StepsLeft
	hR = m.ExcPending
	if hR != 0 {
		goto a
	}
	dk = *(*int32)(unsafe.Add(a, uint32(l0)))
	hS = *(*int32)(unsafe.Add(a, uint32(dk)+12))
	dl = dk
	dm = aP
	dn = hS
ab:
	hT = 14962
	*(*uint16)(unsafe.Add(a, uint32(dl+dn)+16)) = uint16(hT)
	hU = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(hU)+12)) = dm
	do = c + 175
	if -1 < r {
		goto ac
	}
	dp = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+175)) = uint8(dp)
	aQ = c + 174
	O = dp - r
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dq = 10
	dr = base.I32_div_u_s(O, dq)
	hV = O - dr*dq | 48
	*(*uint8)(unsafe.Add(a, uint32(aQ))) = uint8(hV)
	aR = aQ + -1
	if 9 < uint32(O) {
		aQ = aR
		O = dr
		goto ad
	}
	hW = 45
	*(*uint8)(unsafe.Add(a, uint32(aR))) = uint8(hW)
	aT = aR
ae:
	Q = do - aT
	aU = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aU == 0 {
		aW = Q
		goto af
	}
	dv = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	aV = dv + Q
	hZ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(aV) < uint32(hZ) {
		dx = aV
		dy = aU
		dz = dv
		goto ag
	}
	aW = aV
af:
	m.StepsLeft = b - 1
	Fn5447(m, l0, aW)
	a = m.M
	b = m.StepsLeft
	h0 = m.ExcPending
	if h0 != 0 {
		goto a
	}
	dw = *(*int32)(unsafe.Add(a, uint32(l0)))
	h1 = *(*int32)(unsafe.Add(a, uint32(dw)+12))
	dx = aW
	dy = dw
	dz = h1
ag:
	if Q == 0 {
		goto ah
	}
	base.MemoryCopy(m, dy+dz+16, aT, Q)
ah:
	h2 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(h2)+12)) = dx
	aX = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aX != 0 {
		goto ai
	}
	aZ = 1
aj:
	m.StepsLeft = b - 1
	Fn5447(m, l0, aZ)
	a = m.M
	b = m.StepsLeft
	h5 = m.ExcPending
	if h5 != 0 {
		goto a
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(l0)))
	a0 = aZ
	dA = h6
ak:
	h7 = 59
	*(*uint8)(unsafe.Add(a, uint32(dA+a0+15))) = uint8(h7)
	h8 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(h8)+12)) = a0
	goto b
I:
	az = *(*int32)(unsafe.Add(a, uint32(l0)))
	if az != 0 {
		goto al
	}
	aB = 2
am:
	m.StepsLeft = b - 1
	Fn5447(m, l0, aB)
	a = m.M
	b = m.StepsLeft
	hy = m.ExcPending
	if hy != 0 {
		goto a
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(l0)))
	hz = *(*int32)(unsafe.Add(a, uint32(c2)+12))
	c3 = c2
	c4 = aB
	c5 = hz
an:
	hA = 14930
	*(*uint16)(unsafe.Add(a, uint32(c3+c5)+16)) = uint16(hA)
	hB = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(hB)+12)) = c4
	c6 = c + 175
	if -1 < r {
		goto ao
	}
	c7 = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+175)) = uint8(c7)
	aC = c + 174
	K = c7 - r
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c8 = 10
	c9 = base.I32_div_u_s(K, c8)
	hC = K - c9*c8 | 48
	*(*uint8)(unsafe.Add(a, uint32(aC))) = uint8(hC)
	aD = aC + -1
	if 9 < uint32(K) {
		aC = aD
		K = c9
		goto ap
	}
	hD = 45
	*(*uint8)(unsafe.Add(a, uint32(aD))) = uint8(hD)
	aF = aD
aq:
	N = c6 - aF
	aG = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aG == 0 {
		aI = N
		goto ar
	}
	dd = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	aH = dd + N
	hG = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(aH) < uint32(hG) {
		df = aH
		dg = aG
		dh = dd
		goto as
	}
	aI = aH
ar:
	m.StepsLeft = b - 1
	Fn5447(m, l0, aI)
	a = m.M
	b = m.StepsLeft
	hH = m.ExcPending
	if hH != 0 {
		goto a
	}
	de = *(*int32)(unsafe.Add(a, uint32(l0)))
	hI = *(*int32)(unsafe.Add(a, uint32(de)+12))
	df = aI
	dg = de
	dh = hI
as:
	if N == 0 {
		goto at
	}
	base.MemoryCopy(m, dg+dh+16, aF, N)
at:
	hJ = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(hJ)+12)) = df
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aJ != 0 {
		goto au
	}
	aL = 1
av:
	m.StepsLeft = b - 1
	Fn5447(m, l0, aL)
	a = m.M
	b = m.StepsLeft
	hM = m.ExcPending
	if hM != 0 {
		goto a
	}
	hN = *(*int32)(unsafe.Add(a, uint32(l0)))
	aM = aL
	di = hN
aw:
	hO = 59
	*(*uint8)(unsafe.Add(a, uint32(di+aM+15))) = uint8(hO)
	hP = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(hP)+12)) = aM
	goto b
al:
	c1 = *(*int32)(unsafe.Add(a, uint32(az)+12))
	aA = c1 + 2
	hx = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(aA) < uint32(hx) {
		c3 = az
		c4 = aA
		c5 = c1
		goto an
	}
	aB = aA
	goto am
ao:
	hE = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+175)) = uint8(hE)
	da = c6
	L = r
ax:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aE = da + -1
	db = 10
	dc = base.I32_div_u_s(L, db)
	hF = L - dc*db | 48
	*(*uint8)(unsafe.Add(a, uint32(aE))) = uint8(hF)
	if 9 < uint32(L) {
		da = aE
		L = dc
		goto ax
	}
	aF = aE
	goto aq
au:
	hK = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	aK = hK + 1
	hL = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(aK) < uint32(hL) {
		aM = aK
		di = aJ
		goto aw
	}
	aL = aK
	goto av
Z:
	dj = *(*int32)(unsafe.Add(a, uint32(aN)+12))
	aO = dj + 2
	hQ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(aO) < uint32(hQ) {
		dl = aN
		dm = aO
		dn = dj
		goto ab
	}
	aP = aO
	goto aa
ac:
	hX = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+175)) = uint8(hX)
	ds = do
	P = r
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aS = ds + -1
	dt = 10
	du = base.I32_div_u_s(P, dt)
	hY = P - du*dt | 48
	*(*uint8)(unsafe.Add(a, uint32(aS))) = uint8(hY)
	if 9 < uint32(P) {
		ds = aS
		P = du
		goto ay
	}
	aT = aS
	goto ae
ai:
	h3 = *(*int32)(unsafe.Add(a, uint32(aX)+12))
	aY = h3 + 1
	h4 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(aY) < uint32(h4) {
		a0 = aY
		dA = aX
		goto ak
	}
	aZ = aY
	goto aj
L:
	cT = *(*int32)(unsafe.Add(a, uint32(l0)))
	if cT != 0 {
		goto az
	}
	cV = 4
aA:
	m.StepsLeft = b - 1
	Fn5447(m, l0, cV)
	a = m.M
	b = m.StepsLeft
	nJ = m.ExcPending
	if nJ != 0 {
		goto a
	}
	hk = *(*int32)(unsafe.Add(a, uint32(l0)))
	nK = *(*int32)(unsafe.Add(a, uint32(hk)+12))
	hl = hk
	hm = nK
	hn = cV
aB:
	*(*int32)(unsafe.Add(a, uint32(hl+hm)+16)) = 993016418
	nL = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(nL)+12)) = hn
	goto b
M:
	cQ = *(*int32)(unsafe.Add(a, uint32(l0)))
	if cQ != 0 {
		goto aC
	}
	cS = 4
aD:
	m.StepsLeft = b - 1
	Fn5447(m, l0, cS)
	a = m.M
	b = m.StepsLeft
	nF = m.ExcPending
	if nF != 0 {
		goto a
	}
	hf = *(*int32)(unsafe.Add(a, uint32(l0)))
	nG = *(*int32)(unsafe.Add(a, uint32(hf)+12))
	hg = hf
	hh = nG
	hi = cS
aE:
	*(*int32)(unsafe.Add(a, uint32(hg+hh)+16)) = 993081954
	nH = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(nH)+12)) = hi
	goto b
K:
	cN = *(*int32)(unsafe.Add(a, uint32(l0)))
	if cN != 0 {
		goto aF
	}
	cP = 2
aG:
	m.StepsLeft = b - 1
	Fn5447(m, l0, cP)
	a = m.M
	b = m.StepsLeft
	nA = m.ExcPending
	if nA != 0 {
		goto a
	}
	ha = *(*int32)(unsafe.Add(a, uint32(l0)))
	nB = *(*int32)(unsafe.Add(a, uint32(ha)+12))
	hb = ha
	hc = nB
	hd = cP
aH:
	nC = 15182
	*(*uint16)(unsafe.Add(a, uint32(hb+hc)+16)) = uint16(nC)
	nD = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(nD)+12)) = hd
	goto b
N:
	nx = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = b - 1
	Fn1559(m, l0, nx)
	a = m.M
	b = m.StepsLeft
	ny = m.ExcPending
	if ny != 0 {
		goto a
	}
	goto b
O:
	nP = *(*float64)(unsafe.Add(a, uint32(e)))
	nk = *(*int32)(unsafe.Add(a, _consts[9]))
	m.StepsLeft = b - 1
	nl = Fn167(m, nP, nk, 46, 69, c+144)
	a = m.M
	b = m.StepsLeft
	nm = m.ExcPending
	if nm != 0 {
		goto a
	}
	x = c + 144
	if x&3 == 0 {
		y = x
		goto e
	}
	nn = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if nn != 0 {
		goto aI
	}
	J = x - x
aJ:
	g2 = J + 3
	cJ = *(*int32)(unsafe.Add(a, uint32(l0)))
	if cJ == 0 {
		cL = g2
		goto aK
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(cJ)+12))
	cK = g3 + g2
	ns = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(cK) < uint32(ns) {
		cM = cJ
		g5 = g3
		g6 = cK
		goto aL
	}
	cL = cK
aK:
	m.StepsLeft = b - 1
	Fn5447(m, l0, cL)
	a = m.M
	b = m.StepsLeft
	nt = m.ExcPending
	if nt != 0 {
		goto a
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(l0)))
	nu = *(*int32)(unsafe.Add(a, uint32(g4)+12))
	cM = g4
	g5 = nu
	g6 = cL
aL:
	*(*int32)(unsafe.Add(a, uint32(cM)+12)) = g6
	g7 = cM + g5
	nv = 14948
	*(*uint16)(unsafe.Add(a, uint32(g7)+16)) = uint16(nv)
	g8 = g7 + 18
	if J == 0 {
		goto aM
	}
	base.MemoryCopy(m, g8, c+144, J)
aM:
	nw = 59
	*(*uint8)(unsafe.Add(a, uint32(g8+J))) = uint8(nw)
	goto b
P:
	gS = *(*int32)(unsafe.Add(a, uint32(e)))
	ni = *(*int32)(unsafe.Add(a, uint32(gS)+12))
	m.StepsLeft = b - 1
	Fn1560(m, l0, gS+16, ni)
	a = m.M
	b = m.StepsLeft
	nj = m.ExcPending
	if nj != 0 {
		goto a
	}
	goto b
R:
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	o = *(*int32)(unsafe.Add(a, uint32(k)+16))
	dP = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if dP&536870912 == 0 {
		goto aN
	}
	iq = *(*int32)(unsafe.Add(a, uint32(o)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = iq + 16
	dQ = 0
	m.StepsLeft = b - 1
	ir = Fn3405(m, dQ, dQ, 8500320, c+64)
	a = m.M
	b = m.StepsLeft
	is = m.ExcPending
	if is != 0 {
		goto a
	}
	goto b
Q:
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if a4 != 0 {
		goto aO
	}
	a6 = 2
aP:
	m.StepsLeft = b - 1
	Fn5447(m, l0, a6)
	a = m.M
	b = m.StepsLeft
	ih = m.ExcPending
	if ih != 0 {
		goto a
	}
	dH = *(*int32)(unsafe.Add(a, uint32(l0)))
	ii = *(*int32)(unsafe.Add(a, uint32(dH)+12))
	dI = dH
	dJ = a6
	dK = ii
aQ:
	ij = 14945
	*(*uint16)(unsafe.Add(a, uint32(dI+dK)+16)) = uint16(ij)
	ik = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(ik)+12)) = dJ
	dL = l4 ^ 1
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	dM = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if dM&32 == 0 {
		goto aR
	}
	m.StepsLeft = b - 1
	a7 = Fn5215(m, n)
	a = m.M
	b = m.StepsLeft
	il = *(*int32)(unsafe.Add(a, uint32(n)+24))
	if a7 != il {
		dO = a7
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = dM & -33
	a8 = a7
s:
	if l3 != 0 {
		a9 = dL
		goto t
	}
	if l4 != 0 {
		a9 = dL
		goto t
	}
	io = *(*int32)(unsafe.Add(a, uint32(n)))
	a9 = base.B2i32(1 < uint32(io))
t:
	m.StepsLeft = b - 1
	Fn1557(m, l0, e, n, a8, 0, l2, a9)
	a = m.M
	b = m.StepsLeft
	ip = m.ExcPending
	if ip != 0 {
		goto a
	}
	goto b
S:
	ia = *(*int32)(unsafe.Add(a, uint32(e)))
	e = ia + 8
	goto J
T:
	dB = *(*int32)(unsafe.Add(a, uint32(a1)+12))
	a2 = dB + 4
	ib = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(a2) < uint32(ib) {
		dD = a1
		dE = dB
		dF = a2
		goto V
	}
	a3 = a2
	goto U
aO:
	dG = *(*int32)(unsafe.Add(a, uint32(a4)+12))
	a5 = dG + 2
	ig = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(a5) < uint32(ig) {
		dI = a4
		dJ = a5
		dK = dG
		goto aQ
	}
	a6 = a5
	goto aP
r:
	a8 = dO
	goto s
aR:
	dN = 11252608
	if n == dN {
		m.StepsLeft = b - 1
		im = Fn5215(m, dN)
		a = m.M
		b = m.StepsLeft
		a8 = im
		goto s
	}
	in = *(*int32)(unsafe.Add(a, uint32(n)+24))
	dO = in
	goto r
aN:
	if dP&268435456 == 0 {
		goto aS
	}
	it = *(*int32)(unsafe.Add(a, _consts[10]))
	if o != it {
		goto aT
	}
	R = 0
	dR = *(*int32)(unsafe.Add(a, uint32(k)+24))
	if dR == R {
		u = R
		goto g
	}
	m.StepsLeft = b - 1
	ba = Fn5196(m, dR, 8487764, 27)
	a = m.M
	b = m.StepsLeft
	if ba == 0 {
		u = R
		goto g
	}
	iu = int32(*(*uint8)(unsafe.Add(a, uint32(ba)+8)))
	if iu != 6 {
		u = R
		goto g
	}
	z = *(*int32)(unsafe.Add(a, uint32(ba)))
	iv = int32(*(*uint8)(unsafe.Add(a, uint32(z)+4)))
	if iv&64 != 0 {
		u = z
		goto g
	}
	iw = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = iw + 1
	u = z
g:
	if u != 0 {
		i = u
		goto i
	}
	m.StepsLeft = b - 1
	s = Fn5392(m)
	a = m.M
	b = m.StepsLeft
	ix = m.ExcPending
	if ix != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = 94489280512
	*(*int64)(unsafe.Add(a, uint32(s))) = 94489280513
	iy = 0
	*(*uint8)(unsafe.Add(a, uint32(s)+38)) = uint8(iy)
	nM = *(*int64)(unsafe.Add(a, _consts[11]))
	*(*int64)(unsafe.Add(a, uint32(s)+16)) = nM
	nN = *(*int64)(unsafe.Add(a, _consts[12]))
	*(*int64)(unsafe.Add(a, uint32(s)+24)) = nN
	nO = *(*int64)(unsafe.Add(a, _consts[13]))
	*(*int64)(unsafe.Add(a, uint32(s)+30)) = nO
	i = s
i:
	bb = *(*int32)(unsafe.Add(a, uint32(l0)))
	if bb != 0 {
		goto aU
	}
	bd = 2
aV:
	m.StepsLeft = b - 1
	Fn5447(m, l0, bd)
	a = m.M
	b = m.StepsLeft
	iC = m.ExcPending
	if iC != 0 {
		goto a
	}
	dT = *(*int32)(unsafe.Add(a, uint32(l0)))
	iD = *(*int32)(unsafe.Add(a, uint32(dT)+12))
	dU = dT
	dV = iD
	dW = bd
aW:
	iE = 14917
	*(*uint16)(unsafe.Add(a, uint32(dU+dV)+16)) = uint16(iE)
	iF = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(iF)+12)) = dW
	iG = *(*int32)(unsafe.Add(a, uint32(i)+12))
	iH = *(*int32)(unsafe.Add(a, uint32(k)+32))
	iI = *(*int32)(unsafe.Add(a, uint32(iH)+12))
	dX = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+175)) = uint8(dX)
	S = iG + iI + 1
	be = dX
aX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dY = 10
	dZ = base.I32_div_u_s(S, dY)
	iJ = S - dZ*dY | 48
	*(*uint8)(unsafe.Add(a, uint32(c+144+be+30))) = uint8(iJ)
	T = be + -1
	if 9 < uint32(S) {
		S = dZ
		be = T
		goto aX
	}
	bf = 0 - T
	bg = *(*int32)(unsafe.Add(a, uint32(l0)))
	if bg != 0 {
		goto aY
	}
	bi = bf
aZ:
	m.StepsLeft = b - 1
	Fn5447(m, l0, bi)
	a = m.M
	b = m.StepsLeft
	iL = m.ExcPending
	if iL != 0 {
		goto a
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(l0)))
	iM = *(*int32)(unsafe.Add(a, uint32(d1)+12))
	d2 = d1
	d3 = bi
	d4 = iM
a0:
	if bf == 0 {
		goto a1
	}
	base.MemoryCopy(m, d2+d4+16, c+144+T+31, bf)
a1:
	iN = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(iN)+12)) = d3
	bj = *(*int32)(unsafe.Add(a, uint32(l0)))
	if bj != 0 {
		goto a2
	}
	bl = 2
a3:
	m.StepsLeft = b - 1
	Fn5447(m, l0, bl)
	a = m.M
	b = m.StepsLeft
	iP = m.ExcPending
	if iP != 0 {
		goto a
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(l0)))
	iQ = *(*int32)(unsafe.Add(a, uint32(d6)+12))
	d7 = d6
	d8 = iQ
	d9 = bl
a4:
	iR = 8762
	*(*uint16)(unsafe.Add(a, uint32(d7+d8)+16)) = uint16(iR)
	iS = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(iS)+12)) = d9
	U = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bm = *(*int32)(unsafe.Add(a, uint32(l0)))
	if bm == 0 {
		bo = U
		goto a5
	}
	ea = *(*int32)(unsafe.Add(a, uint32(bm)+12))
	bn = ea + U
	iT = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(bn) < uint32(iT) {
		ec = bm
		ed = ea
		ee = bn
		goto a6
	}
	bo = bn
a5:
	m.StepsLeft = b - 1
	Fn5447(m, l0, bo)
	a = m.M
	b = m.StepsLeft
	iU = m.ExcPending
	if iU != 0 {
		goto a
	}
	eb = *(*int32)(unsafe.Add(a, uint32(l0)))
	iV = *(*int32)(unsafe.Add(a, uint32(eb)+12))
	ec = eb
	ed = iV
	ee = bo
a6:
	if U == 0 {
		goto a7
	}
	ef = 16
	base.MemoryCopy(m, ec+ed+ef, i+ef, U)
a7:
	iW = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(iW)+12)) = ee
	bp = *(*int32)(unsafe.Add(a, uint32(l0)))
	if bp != 0 {
		goto a8
	}
	br = 1
a9:
	m.StepsLeft = b - 1
	Fn5447(m, l0, br)
	a = m.M
	b = m.StepsLeft
	iZ = m.ExcPending
	if iZ != 0 {
		goto a
	}
	i0 = *(*int32)(unsafe.Add(a, uint32(l0)))
	bs = br
	eg = i0
ba:
	i1 = 58
	*(*uint8)(unsafe.Add(a, uint32(eg+bs+15))) = uint8(i1)
	i2 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(i2)+12)) = bs
	eh = *(*int32)(unsafe.Add(a, uint32(k)+32))
	V = *(*int32)(unsafe.Add(a, uint32(eh)+12))
	bt = *(*int32)(unsafe.Add(a, uint32(l0)))
	if bt == 0 {
		bv = V
		goto bb
	}
	ei = *(*int32)(unsafe.Add(a, uint32(bt)+12))
	bu = ei + V
	i3 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(bu) < uint32(i3) {
		ek = bt
		el = ei
		em = bu
		goto bc
	}
	bv = bu
bb:
	m.StepsLeft = b - 1
	Fn5447(m, l0, bv)
	a = m.M
	b = m.StepsLeft
	i4 = m.ExcPending
	if i4 != 0 {
		goto a
	}
	ej = *(*int32)(unsafe.Add(a, uint32(l0)))
	i5 = *(*int32)(unsafe.Add(a, uint32(ej)+12))
	ek = ej
	el = i5
	em = bv
bc:
	if V == 0 {
		goto bd
	}
	en = 16
	base.MemoryCopy(m, ek+el+en, eh+en, V)
bd:
	i6 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(i6)+12)) = em
	bw = *(*int32)(unsafe.Add(a, uint32(l0)))
	if bw != 0 {
		goto be
	}
	by = 2
bf:
	m.StepsLeft = b - 1
	Fn5447(m, l0, by)
	a = m.M
	b = m.StepsLeft
	i8 = m.ExcPending
	if i8 != 0 {
		goto a
	}
	ep = *(*int32)(unsafe.Add(a, uint32(l0)))
	i9 = *(*int32)(unsafe.Add(a, uint32(ep)+12))
	eq = ep
	er = i9
	es = by
bg:
	ja = 15138
	*(*uint16)(unsafe.Add(a, uint32(eq+er)+16)) = uint16(ja)
	jb = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(jb)+12)) = es
	jc = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if jc&64 != 0 {
		goto b
	}
	jd = *(*int32)(unsafe.Add(a, uint32(i)))
	et = jd + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = et
	if et != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn5416(m, i)
	a = m.M
	b = m.StepsLeft
	je = m.ExcPending
	if je != 0 {
		goto a
	}
	goto b
aS:
	jf = *(*int32)(unsafe.Add(a, uint32(o)+228))
	if jf == 0 {
		goto bh
	}
	jg = *(*int32)(unsafe.Add(a, uint32(k)))
	eu = 1
	*(*int32)(unsafe.Add(a, uint32(k))) = jg + eu
	jh = 756
	ji = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, _consts[14])) = ji + eu
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = 776
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = k
	ev = *(*int32)(unsafe.Add(a, uint32(k)+16))
	jj = *(*int32)(unsafe.Add(a, uint32(ev)+228))
	bz = 0
	m.StepsLeft = b - 1
	Fn4818(m, jj, k, ev, c+80, bz, bz, bz)
	a = m.M
	b = m.StepsLeft
	jk = m.ExcPending
	if jk != 0 {
		goto a
	}
	jl = 756
	jm = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, _consts[14])) = jm + -1
	jn = *(*int32)(unsafe.Add(a, _consts[1]))
	if jn == 0 {
		goto bi
	}
	m.StepsLeft = b - 1
	Fn5095(m, c+80)
	a = m.M
	b = m.StepsLeft
	jo = m.ExcPending
	if jo != 0 {
		goto a
	}
bj:
	ew = c + 128
	jv = *(*int32)(unsafe.Add(a, _consts[1]))
	if jv != 0 {
		bR = ew
		goto u
	}
	bA = *(*int32)(unsafe.Add(a, uint32(l0)))
	if bA != 0 {
		goto bk
	}
	bC = 2
bl:
	m.StepsLeft = b - 1
	Fn5447(m, l0, bC)
	a = m.M
	b = m.StepsLeft
	jx = m.ExcPending
	if jx != 0 {
		goto a
	}
	ey = *(*int32)(unsafe.Add(a, uint32(l0)))
	jy = *(*int32)(unsafe.Add(a, uint32(ey)+12))
	ez = bC
	eA = jy
	eB = ey
bm:
	jz = 15182
	*(*uint16)(unsafe.Add(a, uint32(eB+eA)+16)) = uint16(jz)
	jA = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(jA)+12)) = ez
	bR = ew
u:
	m.StepsLeft = b - 1
	Fn5095(m, bR)
	a = m.M
	b = m.StepsLeft
	ka = m.ExcPending
	if ka != 0 {
		goto a
	}
	goto b
aT:
	A = *(*int32)(unsafe.Add(a, uint32(o)+4))
	iz = int32(*(*uint8)(unsafe.Add(a, uint32(A)+4)))
	if iz&64 != 0 {
		i = A
		goto i
	}
	iA = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = iA + 1
	i = A
	goto i
aU:
	dS = *(*int32)(unsafe.Add(a, uint32(bb)+12))
	bc = dS + 2
	iB = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(bc) < uint32(iB) {
		dU = bb
		dV = dS
		dW = bc
		goto aW
	}
	bd = bc
	goto aV
aY:
	d0 = *(*int32)(unsafe.Add(a, uint32(bg)+12))
	bh = d0 - T
	iK = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(bh) < uint32(iK) {
		d2 = bg
		d3 = bh
		d4 = d0
		goto a0
	}
	bi = bh
	goto aZ
a2:
	d5 = *(*int32)(unsafe.Add(a, uint32(bj)+12))
	bk = d5 + 2
	iO = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(bk) < uint32(iO) {
		d7 = bj
		d8 = d5
		d9 = bk
		goto a4
	}
	bl = bk
	goto a3
a8:
	iX = *(*int32)(unsafe.Add(a, uint32(bp)+12))
	bq = iX + 1
	iY = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(bq) < uint32(iY) {
		bs = bq
		eg = bp
		goto ba
	}
	br = bq
	goto a9
be:
	eo = *(*int32)(unsafe.Add(a, uint32(bw)+12))
	bx = eo + 2
	i7 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(bx) < uint32(i7) {
		eq = bw
		er = eo
		es = bx
		goto bg
	}
	by = bx
	goto bf
bh:
	eY = *(*int32)(unsafe.Add(a, uint32(o)+260))
	if eY == 0 {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = 0
	m.StepsLeft = b - 1
	kb = m.T0[eY].(func(*base.Module, int32, int32, int32, int32) int32)(m, e, c+128, c+124, l2)
	a = m.M
	b = m.StepsLeft
	kc = m.ExcPending
	if kc != 0 {
		goto a
	}
	if kb != 0 {
		goto bo
	}
	eZ = c + 175
	kd = *(*int32)(unsafe.Add(a, uint32(e)))
	ke = *(*int32)(unsafe.Add(a, uint32(kd)+16))
	kf = *(*int32)(unsafe.Add(a, uint32(ke)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(kf)+12))
	if -1 < Z {
		goto bp
	}
	e0 = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+175)) = uint8(e0)
	bS = c + 174
	aa = e0 - Z
bq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e1 = 10
	e2 = base.I32_div_u_s(aa, e1)
	kg = aa - e2*e1 | 48
	*(*uint8)(unsafe.Add(a, uint32(bS))) = uint8(kg)
	bT = bS + -1
	if 9 < uint32(aa) {
		bS = bT
		aa = e2
		goto bq
	}
	kh = 45
	*(*uint8)(unsafe.Add(a, uint32(bT))) = uint8(kh)
	bV = bT
br:
	ac = eZ - bV
	e6 = c + 111
	ad = *(*int32)(unsafe.Add(a, uint32(c)+124))
	if -1 < ad {
		goto bs
	}
	e7 = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+111)) = uint8(e7)
	bW = c + 110
	ae = e7 - ad
bt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e8 = 10
	e9 = base.I32_div_u_s(ae, e8)
	kk = ae - e9*e8 | 48
	*(*uint8)(unsafe.Add(a, uint32(bW))) = uint8(kk)
	bX = bW + -1
	if 9 < uint32(ae) {
		bW = bX
		ae = e9
		goto bt
	}
	kl = 45
	*(*uint8)(unsafe.Add(a, uint32(bX))) = uint8(kl)
	bZ = bX
bu:
	ag = e6 - bZ
	fd = ad + ac + ag + Z + 9
	b0 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b0 == 0 {
		b2 = fd
		goto bv
	}
	fe = *(*int32)(unsafe.Add(a, uint32(b0)+12))
	b1 = fe + fd
	ko = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(b1) < uint32(ko) {
		fg = b1
		b3 = b0
		fh = fe
		goto bw
	}
	b2 = b1
bv:
	m.StepsLeft = b - 1
	Fn5447(m, l0, b2)
	a = m.M
	b = m.StepsLeft
	kp = m.ExcPending
	if kp != 0 {
		goto a
	}
	ff = *(*int32)(unsafe.Add(a, uint32(l0)))
	kq = *(*int32)(unsafe.Add(a, uint32(ff)+12))
	fg = b2
	b3 = ff
	fh = kq
bw:
	*(*int32)(unsafe.Add(a, uint32(b3)+12)) = fg
	fi = b3 + fh
	kr = 14915
	*(*uint16)(unsafe.Add(a, uint32(fi)+16)) = uint16(kr)
	fj = fi + 18
	if ac == 0 {
		goto bx
	}
	base.MemoryCopy(m, fj, bV, ac)
bx:
	fk = fj + ac
	ks = 8762
	*(*uint16)(unsafe.Add(a, uint32(fk))) = uint16(ks)
	fl = fk + 2
	kt = *(*int32)(unsafe.Add(a, uint32(e)))
	ku = *(*int32)(unsafe.Add(a, uint32(kt)+16))
	fm = *(*int32)(unsafe.Add(a, uint32(ku)+4))
	b4 = *(*int32)(unsafe.Add(a, uint32(fm)+12))
	if b4 == 0 {
		goto by
	}
	base.MemoryCopy(m, fl, fm+16, b4)
by:
	fn = fl + b4
	kv = 14882
	*(*uint16)(unsafe.Add(a, uint32(fn))) = uint16(kv)
	fo = fn + 2
	if ag == 0 {
		goto bz
	}
	base.MemoryCopy(m, fo, bZ, ag)
bz:
	fp = fo + ag
	kw = 31546
	*(*uint16)(unsafe.Add(a, uint32(fp))) = uint16(kw)
	fq = fp + 2
	fr = *(*int32)(unsafe.Add(a, uint32(c)+124))
	if fr == 0 {
		goto bA
	}
	kx = *(*int32)(unsafe.Add(a, uint32(c)+128))
	base.MemoryCopy(m, fq, kx, fr)
bA:
	ky = *(*int32)(unsafe.Add(a, uint32(c)+124))
	kz = 125
	*(*uint8)(unsafe.Add(a, uint32(fq+ky))) = uint8(kz)
bB:
	fB = *(*int32)(unsafe.Add(a, uint32(c)+128))
	if fB == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn5416(m, fB)
	a = m.M
	b = m.StepsLeft
	kM = m.ExcPending
	if kM != 0 {
		goto a
	}
	goto b
bC:
	m.StepsLeft = b - 1
	jB = Fn1558(m, l0, c+128)
	a = m.M
	b = m.StepsLeft
	jC = m.ExcPending
	if jC != 0 {
		goto a
	}
	jD = *(*int32)(unsafe.Add(a, uint32(c)+80))
	jE = *(*int32)(unsafe.Add(a, uint32(jD)+24))
	eC = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+175)) = uint8(eC)
	W = jE
	bD = eC
bD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eD = 10
	eE = base.I32_div_u_s(W, eD)
	jF = W - eE*eD | 48
	*(*uint8)(unsafe.Add(a, uint32(c+144+bD+30))) = uint8(jF)
	X = bD + -1
	if 9 < uint32(W) {
		W = eE
		bD = X
		goto bD
	}
	bE = 0 - X
	bF = *(*int32)(unsafe.Add(a, uint32(l0)))
	if bF != 0 {
		goto bE
	}
	bH = bE
bF:
	m.StepsLeft = b - 1
	Fn5447(m, l0, bH)
	a = m.M
	b = m.StepsLeft
	jH = m.ExcPending
	if jH != 0 {
		goto a
	}
	eG = *(*int32)(unsafe.Add(a, uint32(l0)))
	jI = *(*int32)(unsafe.Add(a, uint32(eG)+12))
	eH = eG
	eI = bH
	eJ = jI
bG:
	if bE == 0 {
		goto bH
	}
	base.MemoryCopy(m, eH+eJ+16, c+144+X+31, bE)
bH:
	jJ = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(jJ)+12)) = eI
	bI = *(*int32)(unsafe.Add(a, uint32(l0)))
	if bI != 0 {
		goto bI
	}
	bK = 2
bJ:
	m.StepsLeft = b - 1
	Fn5447(m, l0, bK)
	a = m.M
	b = m.StepsLeft
	jL = m.ExcPending
	if jL != 0 {
		goto a
	}
	eL = *(*int32)(unsafe.Add(a, uint32(l0)))
	jM = *(*int32)(unsafe.Add(a, uint32(eL)+12))
	eM = eL
	eN = jM
	eO = bK
bK:
	jN = 31546
	*(*uint16)(unsafe.Add(a, uint32(eM+eN)+16)) = uint16(jN)
	jO = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(jO)+12)) = eO
	bL = *(*int32)(unsafe.Add(a, uint32(c)+80))
	jP = *(*int32)(unsafe.Add(a, uint32(bL)+20))
	jQ = *(*int32)(unsafe.Add(a, uint32(bL)+16))
	eP = 0
	j = jQ
	Y = eP
	eQ = eP
	bM = jP
bL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bM == 0 {
		goto bM
	}
	jR = int32(*(*uint8)(unsafe.Add(a, uint32(bL)+8)))
	if jR&4 == 0 {
		goto bN
	}
	eR = Y
	B = eQ
	eS = Y + 1
	eT = j + 16
bO:
	jU = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if jU == 0 {
		goto bP
	}
	if B != 0 {
		goto bQ
	}
	m.StepsLeft = b - 1
	Fn1559(m, l0, eR)
	a = m.M
	b = m.StepsLeft
	jV = m.ExcPending
	if jV != 0 {
		goto a
	}
bR:
	jY = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if jY != 10 {
		eW = j
		goto bS
	}
	eU = *(*int32)(unsafe.Add(a, uint32(j)))
	jZ = *(*int32)(unsafe.Add(a, uint32(eU)))
	if jZ == 1 {
		goto bT
	}
	eV = j
bU:
	eW = eV
bS:
	j0 = *(*int32)(unsafe.Add(a, uint32(c)+80))
	j1 = *(*int32)(unsafe.Add(a, uint32(j0)))
	m.StepsLeft = b - 1
	Fn1555(m, l0, eW, l2, base.B2i32(1 < uint32(j1)), 0)
	a = m.M
	b = m.StepsLeft
	j2 = m.ExcPending
	if j2 != 0 {
		goto a
	}
bP:
	j = eT
	Y = eS
	eQ = B
	bM = bM + -1
	goto bL
bi:
	jp = int32(*(*uint8)(unsafe.Add(a, uint32(c)+88)))
	if jp == 7 {
		goto bC
	}
	m.StepsLeft = b - 1
	Fn5095(m, c+80)
	a = m.M
	b = m.StepsLeft
	jq = m.ExcPending
	if jq != 0 {
		goto a
	}
	jr = *(*int32)(unsafe.Add(a, uint32(c)+128))
	js = *(*int32)(unsafe.Add(a, uint32(jr)+16))
	jt = *(*int32)(unsafe.Add(a, uint32(js)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = jt + 16
	m.StepsLeft = b - 1
	Fn5353(m, 8394100, c+48)
	a = m.M
	b = m.StepsLeft
	ju = m.ExcPending
	if ju != 0 {
		goto a
	}
	goto bj
bk:
	ex = *(*int32)(unsafe.Add(a, uint32(bA)+12))
	bB = ex + 2
	jw = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(bB) < uint32(jw) {
		ez = bB
		eA = ex
		eB = bA
		goto bm
	}
	bC = bB
	goto bl
bE:
	eF = *(*int32)(unsafe.Add(a, uint32(bF)+12))
	bG = eF - X
	jG = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(bG) < uint32(jG) {
		eH = bF
		eI = bG
		eJ = eF
		goto bG
	}
	bH = bG
	goto bF
bI:
	eK = *(*int32)(unsafe.Add(a, uint32(bI)+12))
	bJ = eK + 2
	jK = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(bJ) < uint32(jK) {
		eM = bI
		eN = eK
		eO = bJ
		goto bK
	}
	bK = bJ
	goto bJ
bM:
	bN = *(*int32)(unsafe.Add(a, uint32(l0)))
	if bN != 0 {
		goto bV
	}
	bP = 1
bW:
	m.StepsLeft = b - 1
	Fn5447(m, l0, bP)
	a = m.M
	b = m.StepsLeft
	j5 = m.ExcPending
	if j5 != 0 {
		goto a
	}
	j6 = *(*int32)(unsafe.Add(a, uint32(l0)))
	bQ = bP
	eX = j6
bX:
	j7 = 125
	*(*uint8)(unsafe.Add(a, uint32(eX+bQ+15))) = uint8(j7)
	j8 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(j8)+12)) = bQ
	m.StepsLeft = b - 1
	Fn5095(m, c+128)
	a = m.M
	b = m.StepsLeft
	j9 = m.ExcPending
	if j9 != 0 {
		goto a
	}
	bR = c + 80
	goto u
bN:
	jS = *(*int32)(unsafe.Add(a, uint32(j)+20))
	jT = *(*int32)(unsafe.Add(a, uint32(j)+16))
	eR = jT
	B = jS
	eS = Y
	eT = j + 24
	goto bO
bQ:
	jW = *(*int32)(unsafe.Add(a, uint32(B)+12))
	m.StepsLeft = b - 1
	Fn1560(m, l0, B+16, jW)
	a = m.M
	b = m.StepsLeft
	jX = m.ExcPending
	if jX != 0 {
		goto a
	}
	goto bR
bT:
	eV = eU + 8
	goto bU
bV:
	j3 = *(*int32)(unsafe.Add(a, uint32(bN)+12))
	bO = j3 + 1
	j4 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(bO) < uint32(j4) {
		bQ = bO
		eX = bN
		goto bX
	}
	bP = bO
	goto bW
bn:
	kN = *(*int32)(unsafe.Add(a, _consts[10]))
	if o == kN {
		goto v
	}
	fC = o + 40
	kO = *(*int32)(unsafe.Add(a, _consts[5]))
	D = *(*int32)(unsafe.Add(a, uint32(kO)+264))
	b8 = *(*int32)(unsafe.Add(a, uint32(fC)+16))
	kP = *(*int32)(unsafe.Add(a, uint32(fC)+12))
	fD = *(*int32)(unsafe.Add(a, uint32(D)+8))
	fE = *(*int32)(unsafe.Add(a, uint32(b8+(kP|fD)<<2)))
	if fE == -1 {
		goto w
	}
	b9 = b8 + fE
	fF = *(*int32)(unsafe.Add(a, uint32(b9)+20))
	if fF == D {
		cb = b9
		goto x
	}
	aj = b9
	ak = fF
bY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kQ = *(*int32)(unsafe.Add(a, uint32(aj)+16))
	if kQ != fD {
		goto j
	}
	if ak == 0 {
		goto j
	}
	fG = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	kR = *(*int32)(unsafe.Add(a, uint32(D)+12))
	if fG != kR {
		goto j
	}
	m.StepsLeft = b - 1
	kS = Fn7207(m, ak+16, D+16, fG)
	a = m.M
	b = m.StepsLeft
	if kS == 0 {
		cb = aj
		goto x
	}
j:
	fH = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	if fH == -1 {
		goto w
	}
	ca = b8 + fH
	fI = *(*int32)(unsafe.Add(a, uint32(ca)+20))
	if fI != D {
		aj = ca
		ak = fI
		goto bY
	}
	cb = ca
x:
	cc = cb
bZ:
	if cc == 0 {
		goto v
	}
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	kT = *(*int32)(unsafe.Add(a, uint32(v)))
	fJ = 1
	*(*int32)(unsafe.Add(a, uint32(v))) = kT + fJ
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = 776
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = v
	kU = *(*int32)(unsafe.Add(a, uint32(cc)))
	kV = 756
	kW = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, _consts[14])) = kW + fJ
	kX = *(*int32)(unsafe.Add(a, uint32(v)+16))
	cd = 0
	m.StepsLeft = b - 1
	Fn4818(m, kU, v, kX, c+144, cd, cd, cd)
	a = m.M
	b = m.StepsLeft
	kY = m.ExcPending
	if kY != 0 {
		goto a
	}
	kZ = 756
	k0 = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, _consts[14])) = k0 + -1
	fK = int32(*(*uint8)(unsafe.Add(a, uint32(c)+152)))
	if fK == 0 {
		goto b0
	}
	k1 = *(*int32)(unsafe.Add(a, _consts[1]))
	if k1 == 0 {
		goto b1
	}
b0:
	m.StepsLeft = b - 1
	Fn5095(m, c+144)
	a = m.M
	b = m.StepsLeft
	k2 = m.ExcPending
	if k2 != 0 {
		goto a
	}
b2:
	k7 = *(*int32)(unsafe.Add(a, _consts[1]))
	if k7 != 0 {
		goto b3
	}
b4:
	cD = *(*int32)(unsafe.Add(a, uint32(l0)))
	if cD != 0 {
		goto b5
	}
	cF = 2
b6:
	m.StepsLeft = b - 1
	Fn5447(m, l0, cF)
	a = m.M
	b = m.StepsLeft
	na = m.ExcPending
	if na != 0 {
		goto a
	}
	gN = *(*int32)(unsafe.Add(a, uint32(l0)))
	nb = *(*int32)(unsafe.Add(a, uint32(gN)+12))
	gO = gN
	gP = nb
	gQ = cF
b7:
	nc = 15182
	*(*uint16)(unsafe.Add(a, uint32(gO+gP)+16)) = uint16(nc)
	nd = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(nd)+12)) = gQ
b3:
	H = *(*int32)(unsafe.Add(a, uint32(c)+80))
	ne = *(*int32)(unsafe.Add(a, uint32(H)))
	gR = ne + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = gR
	if gR != 0 {
		goto b8
	}
	m.StepsLeft = b - 1
	Fn3232(m, H)
	a = m.M
	b = m.StepsLeft
	nf = m.ExcPending
	if nf != 0 {
		goto a
	}
	goto b
bo:
	ah = *(*int32)(unsafe.Add(a, uint32(e)))
	kA = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if kA&4 == 0 {
		goto b9
	}
	kB = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	if uint32(kB) <= uint32(ah) {
		goto y
	}
	kC = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	fs = kC + ah<<4
	kD = int32(*(*uint8)(unsafe.Add(a, uint32(fs)+8)))
	if kD != 0 {
		C = fs
		goto z
	}
y:
	C = 0
z:
	if C == 0 {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(C))) = -1
ca:
	b5 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b5 != 0 {
		goto cb
	}
	b7 = 2
cc:
	m.StepsLeft = b - 1
	Fn5447(m, l0, b7)
	a = m.M
	b = m.StepsLeft
	kI = m.ExcPending
	if kI != 0 {
		goto a
	}
	fx = *(*int32)(unsafe.Add(a, uint32(l0)))
	kJ = *(*int32)(unsafe.Add(a, uint32(fx)+12))
	fy = fx
	fz = kJ
	fA = b7
cd:
	kK = 15182
	*(*uint16)(unsafe.Add(a, uint32(fy+fz)+16)) = uint16(kK)
	kL = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(kL)+12)) = fA
	goto bB
bp:
	ki = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+175)) = uint8(ki)
	e3 = eZ
	ab = Z
ce:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bU = e3 + -1
	e4 = 10
	e5 = base.I32_div_u_s(ab, e4)
	kj = ab - e5*e4 | 48
	*(*uint8)(unsafe.Add(a, uint32(bU))) = uint8(kj)
	if 9 < uint32(ab) {
		e3 = bU
		ab = e5
		goto ce
	}
	bV = bU
	goto br
bs:
	km = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+111)) = uint8(km)
	fa = e6
	af = ad
cf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bY = fa + -1
	fb = 10
	fc = base.I32_div_u_s(af, fb)
	kn = af - fc*fb | 48
	*(*uint8)(unsafe.Add(a, uint32(bY))) = uint8(kn)
	if 9 < uint32(af) {
		fa = bY
		af = fc
		goto cf
	}
	bZ = bY
	goto bu
b9:
	ft = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	kE = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	fu = ft + (kE|ah)<<2
cg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	if fv == -1 {
		goto y
	}
	ai = ft + fv
	kF = *(*int32)(unsafe.Add(a, uint32(ai)+16))
	if kF != ah {
		goto ch
	}
	kG = *(*int32)(unsafe.Add(a, uint32(ai)+20))
	if kG == 0 {
		C = ai
		goto z
	}
ch:
	fu = ai + 12
	goto cg
cb:
	fw = *(*int32)(unsafe.Add(a, uint32(b5)+12))
	b6 = fw + 2
	kH = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(b6) < uint32(kH) {
		fy = b5
		fz = fw
		fA = b6
		goto cd
	}
	b7 = b6
	goto cc
d:
	if p == 0 {
		goto k
	}
	mT = int32(*(*uint8)(unsafe.Add(a, uint32(p)+4)))
	if mT&64 != 0 {
		goto k
	}
	mU = *(*int32)(unsafe.Add(a, uint32(p)))
	gJ = mU + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = gJ
	if gJ != 0 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn5253(m, p)
	a = m.M
	b = m.StepsLeft
	mV = m.ExcPending
	if mV != 0 {
		goto a
	}
k:
	if am != 0 {
		goto ci
	}
	m.StepsLeft = b - 1
	mW = Fn1558(m, l0, c+80)
	a = m.M
	b = m.StepsLeft
	mX = m.ExcPending
	if mX != 0 {
		goto a
	}
	mY = *(*int32)(unsafe.Add(a, uint32(c)+168))
	mZ = *(*int32)(unsafe.Add(a, uint32(c)+144))
	m.StepsLeft = b - 1
	Fn1557(m, l0, c+80, c+144, mY, 0, l2, base.B2i32(1 < uint32(mZ)))
	a = m.M
	b = m.StepsLeft
	m0 = m.ExcPending
	if m0 != 0 {
		goto a
	}
ci:
	m.StepsLeft = b - 1
	Fn5251(m, c+144)
	a = m.M
	b = m.StepsLeft
	m1 = m.ExcPending
	if m1 != 0 {
		goto a
	}
	m2 = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	if m2&64 != 0 {
		goto A
	}
	m3 = *(*int32)(unsafe.Add(a, uint32(l)))
	gK = m3 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = gK
	if gK != 0 {
		goto A
	}
	m.StepsLeft = b - 1
	Fn5253(m, l)
	a = m.M
	b = m.StepsLeft
	m4 = m.ExcPending
	if m4 != 0 {
		goto a
	}
A:
	G = *(*int32)(unsafe.Add(a, uint32(c)+80))
	m5 = *(*int32)(unsafe.Add(a, uint32(G)))
	gL = m5 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = gL
	if gL != 0 {
		goto cj
	}
	m.StepsLeft = b - 1
	Fn3232(m, G)
	a = m.M
	b = m.StepsLeft
	m6 = m.ExcPending
	if m6 != 0 {
		goto a
	}
	goto b
l:
	m.StepsLeft = b - 1
	Fn5416(m, d)
	a = m.M
	b = m.StepsLeft
	mS = m.ExcPending
	if mS != 0 {
		goto a
	}
	goto d
v:
	m.StepsLeft = b - 1
	f8 = Fn1558(m, l0, e)
	a = m.M
	b = m.StepsLeft
	l8 = m.ExcPending
	if l8 != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	l9 = *(*int32)(unsafe.Add(a, uint32(w)+24))
	if l9 != 0 {
		goto h
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(w)+20))
	ma = *(*int32)(unsafe.Add(a, uint32(f9)+100))
	if ma != 0 {
		goto h
	}
	mb = *(*int32)(unsafe.Add(a, uint32(f9)+56))
	if mb != 86 {
		goto h
	}
	mc = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if 1073741823 < uint32(mc) {
		goto h
	}
	ao = *(*int32)(unsafe.Add(a, uint32(w)+16))
	ch = *(*int32)(unsafe.Add(a, uint32(ao)+20))
	ga = 0
	if ga < ch {
		goto ck
	}
	gb = ga
cl:
	ap = ch
	ci = 0
	cj = gb
cm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cj == 0 {
		goto cn
	}
	md = *(*int32)(unsafe.Add(a, uint32(ao)+180))
	gc = *(*int32)(unsafe.Add(a, uint32(md+ci)))
	if gc != 0 {
		goto co
	}
	ge = -1
cp:
	ap = ap + ge
	ci = ci + 4
	cj = cj + -1
	goto cm
w:
	cc = 0
	goto bZ
cq:
	l = *(*int32)(unsafe.Add(a, uint32(c)+144))
	if l == 0 {
		goto b4
	}
	k8 = *(*int32)(unsafe.Add(a, uint32(c)+80))
	al = *(*int32)(unsafe.Add(a, uint32(k8)+16))
	m.StepsLeft = b - 1
	p = Fn3173(m, c+80, 2)
	a = m.M
	b = m.StepsLeft
	k9 = m.ExcPending
	if k9 != 0 {
		goto a
	}
	la = *(*int32)(unsafe.Add(a, uint32(l)+24))
	m.StepsLeft = b - 1
	Fn5199(m, c+144, la, 80, 0)
	a = m.M
	b = m.StepsLeft
	lb = m.ExcPending
	if lb != 0 {
		goto a
	}
	lc = *(*int32)(unsafe.Add(a, uint32(l)+20))
	ld = *(*int32)(unsafe.Add(a, uint32(l)+16))
	am = lc
	t = ld
cr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if am == 0 {
		goto d
	}
	le = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if le&4 == 0 {
		goto cs
	}
	E = t
	ce = t + 16
B:
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(E)+8)))
	if cf == 0 {
		goto c
	}
	if cf != 10 {
		an = E
		fN = cf
		goto ct
	}
	fM = *(*int32)(unsafe.Add(a, uint32(E)))
	lh = int32(*(*uint8)(unsafe.Add(a, uint32(fM)+16)))
	an = fM + 8
	fN = lh
ct:
	if fN&255 == 6 {
		goto cu
	}
	li = *(*int32)(unsafe.Add(a, uint32(al)+4))
	fO = 16
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = li + fO
	m.StepsLeft = b - 1
	Fn6840(m, 0, 2, 8476613, c+fO)
	a = m.M
	b = m.StepsLeft
	lj = m.ExcPending
	if lj != 0 {
		goto a
	}
	lk = int32(*(*uint8)(unsafe.Add(a, uint32(an)+8)))
	if lk != 6 {
		goto cv
	}
cu:
	ll = *(*int32)(unsafe.Add(a, uint32(an)))
	q = ll
	d = 0
cw:
	m.StepsLeft = b - 1
	ln = Fn1561(m, c+144, p, q, q, c+80)
	a = m.M
	b = m.StepsLeft
	lo = m.ExcPending
	if lo != 0 {
		goto a
	}
	if ln != 0 {
		goto cx
	}
	if d == 0 {
		goto c
	}
	lp = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if lp&64 != 0 {
		goto c
	}
	lq = *(*int32)(unsafe.Add(a, uint32(d)))
	fQ = lq + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = fQ
	if fQ == 0 {
		goto C
	}
c:
	am = am + -1
	t = ce
	goto cr
b1:
	if fK == 7 {
		goto cq
	}
	m.StepsLeft = b - 1
	Fn5095(m, c+144)
	a = m.M
	b = m.StepsLeft
	k3 = m.ExcPending
	if k3 != 0 {
		goto a
	}
	k4 = *(*int32)(unsafe.Add(a, uint32(v)+16))
	k5 = *(*int32)(unsafe.Add(a, uint32(k4)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = k5 + 16
	m.StepsLeft = b - 1
	Fn6840(m, 0, 2, 8476613, c+32)
	a = m.M
	b = m.StepsLeft
	k6 = m.ExcPending
	if k6 != 0 {
		goto a
	}
	goto b2
cs:
	fL = t + 24
	lf = int32(*(*uint8)(unsafe.Add(a, uint32(t)+8)))
	if lf != 12 {
		E = t
		ce = fL
		goto B
	}
	lg = *(*int32)(unsafe.Add(a, uint32(t)))
	E = lg
	ce = fL
	goto B
cv:
	m.StepsLeft = b - 1
	fP = Fn5123(m, an)
	a = m.M
	b = m.StepsLeft
	lm = m.ExcPending
	if lm != 0 {
		goto a
	}
	q = fP
	d = fP
	goto cw
C:
	m.StepsLeft = b - 1
	Fn5416(m, d)
	a = m.M
	b = m.StepsLeft
	l7 = m.ExcPending
	if l7 != 0 {
		goto a
	}
	goto c
cx:
	lr = *(*int32)(unsafe.Add(a, _consts[1]))
	if lr == 0 {
		goto cy
	}
	if d == 0 {
		goto d
	}
	ls = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if ls&64 != 0 {
		goto d
	}
	lt = *(*int32)(unsafe.Add(a, uint32(d)))
	fR = lt + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = fR
	if fR != 0 {
		goto d
	}
	goto l
cy:
	fS = *(*int32)(unsafe.Add(a, uint32(al)+4))
	fT = 16
	lu = *(*int32)(unsafe.Add(a, uint32(fS)+12))
	cg = q + fT
	lv = *(*int32)(unsafe.Add(a, uint32(q)+12))
	lw = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	m.StepsLeft = b - 1
	g = Fn4905(m, fS+fT, lu, cg, lv, lw&1)
	a = m.M
	b = m.StepsLeft
	lx = m.ExcPending
	if lx != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ly = Fn1561(m, c+144, p, g, q, c+80)
	a = m.M
	b = m.StepsLeft
	lz = m.ExcPending
	if lz != 0 {
		goto a
	}
	if ly != 0 {
		goto cz
	}
	if d == 0 {
		goto m
	}
	lA = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if lA&64 != 0 {
		goto m
	}
	lB = *(*int32)(unsafe.Add(a, uint32(d)))
	fU = lB + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = fU
	if fU != 0 {
		goto m
	}
	m.StepsLeft = b - 1
	Fn5416(m, d)
	a = m.M
	b = m.StepsLeft
	lC = m.ExcPending
	if lC != 0 {
		goto a
	}
m:
	fV = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if fV&64 != 0 {
		goto c
	}
	lD = *(*int32)(unsafe.Add(a, uint32(g)))
	fW = lD + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = fW
	if fW != 0 {
		goto c
	}
	if fV&128 == 0 {
		goto cA
	}
	m.StepsLeft = b - 1
	Fn7239(m, g)
	a = m.M
	b = m.StepsLeft
	goto c
cz:
	fX = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if fX&64 != 0 {
		goto n
	}
	lF = *(*int32)(unsafe.Add(a, uint32(g)))
	fY = lF + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = fY
	if fY != 0 {
		goto n
	}
	if fX&128 == 0 {
		goto cB
	}
	m.StepsLeft = b - 1
	Fn7239(m, g)
	a = m.M
	b = m.StepsLeft
n:
	lH = *(*int32)(unsafe.Add(a, _consts[1]))
	if lH == 0 {
		goto cC
	}
	if d == 0 {
		goto d
	}
	lI = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if lI&64 != 0 {
		goto d
	}
	lJ = *(*int32)(unsafe.Add(a, uint32(d)))
	fZ = lJ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = fZ
	if fZ == 0 {
		goto l
	}
	goto d
cA:
	m.StepsLeft = b - 1
	Fn5416(m, g)
	a = m.M
	b = m.StepsLeft
	lE = m.ExcPending
	if lE != 0 {
		goto a
	}
	goto c
cB:
	m.StepsLeft = b - 1
	Fn5416(m, g)
	a = m.M
	b = m.StepsLeft
	lG = m.ExcPending
	if lG != 0 {
		goto a
	}
	goto n
cC:
	f0 = 1
	lK = *(*int32)(unsafe.Add(a, uint32(q)+12))
	lL = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	m.StepsLeft = b - 1
	h = Fn4905(m, 8558153, f0, cg, lK, lL&f0)
	a = m.M
	b = m.StepsLeft
	lM = m.ExcPending
	if lM != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	lN = Fn1561(m, c+144, p, h, q, c+80)
	a = m.M
	b = m.StepsLeft
	lO = m.ExcPending
	if lO != 0 {
		goto a
	}
	if lN != 0 {
		goto cD
	}
	if d == 0 {
		goto o
	}
	lP = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if lP&64 != 0 {
		goto o
	}
	lQ = *(*int32)(unsafe.Add(a, uint32(d)))
	f1 = lQ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = f1
	if f1 != 0 {
		goto o
	}
	m.StepsLeft = b - 1
	Fn5416(m, d)
	a = m.M
	b = m.StepsLeft
	lR = m.ExcPending
	if lR != 0 {
		goto a
	}
o:
	f2 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if f2&64 != 0 {
		goto c
	}
	lS = *(*int32)(unsafe.Add(a, uint32(h)))
	f3 = lS + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = f3
	if f3 != 0 {
		goto c
	}
	if f2&128 == 0 {
		goto cE
	}
	m.StepsLeft = b - 1
	Fn7239(m, h)
	a = m.M
	b = m.StepsLeft
	goto c
cD:
	f4 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if f4&64 != 0 {
		goto p
	}
	lU = *(*int32)(unsafe.Add(a, uint32(h)))
	f5 = lU + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = f5
	if f5 != 0 {
		goto p
	}
	if f4&128 == 0 {
		goto cF
	}
	m.StepsLeft = b - 1
	Fn7239(m, h)
	a = m.M
	b = m.StepsLeft
p:
	lW = *(*int32)(unsafe.Add(a, _consts[1]))
	if lW == 0 {
		goto cG
	}
	if d == 0 {
		goto d
	}
	lX = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if lX&64 != 0 {
		goto d
	}
	lY = *(*int32)(unsafe.Add(a, uint32(d)))
	f6 = lY + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = f6
	if f6 == 0 {
		goto l
	}
	goto d
cE:
	m.StepsLeft = b - 1
	Fn5416(m, h)
	a = m.M
	b = m.StepsLeft
	lT = m.ExcPending
	if lT != 0 {
		goto a
	}
	goto c
cF:
	m.StepsLeft = b - 1
	Fn5416(m, h)
	a = m.M
	b = m.StepsLeft
	lV = m.ExcPending
	if lV != 0 {
		goto a
	}
	goto p
cG:
	*(*int32)(unsafe.Add(a, uint32(c))) = cg
	m.StepsLeft = b - 1
	Fn6840(m, 0, 2, 8399054, c)
	a = m.M
	b = m.StepsLeft
	lZ = m.ExcPending
	if lZ != 0 {
		goto a
	}
	if d == 0 {
		goto c
	}
	l5 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if l5&64 != 0 {
		goto c
	}
	l6 = *(*int32)(unsafe.Add(a, uint32(d)))
	f7 = l6 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = f7
	if f7 != 0 {
		goto c
	}
	goto C
h:
	m.StepsLeft = b - 1
	f = Fn3173(m, e, 2)
	a = m.M
	b = m.StepsLeft
	mJ = m.ExcPending
	if mJ != 0 {
		goto a
	}
	gF = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if gF&32 == 0 {
		goto cH
	}
	m.StepsLeft = b - 1
	cC = Fn5215(m, f)
	a = m.M
	b = m.StepsLeft
	mK = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if cC != mK {
		gH = cC
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = gF & -33
	as = cC
E:
	mN = *(*int32)(unsafe.Add(a, uint32(f)))
	m.StepsLeft = b - 1
	Fn1557(m, l0, e, f, as-f8&base.B2i32(as != 0), f8, l2, base.B2i32(1 < uint32(mN)))
	a = m.M
	b = m.StepsLeft
	mO = m.ExcPending
	if mO != 0 {
		goto a
	}
	mP = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if mP&64 != 0 {
		goto b
	}
	mQ = *(*int32)(unsafe.Add(a, uint32(f)))
	gI = mQ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = gI
	if gI != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn5253(m, f)
	a = m.M
	b = m.StepsLeft
	mR = m.ExcPending
	if mR != 0 {
		goto a
	}
	goto b
ck:
	gb = ch
	goto cl
cn:
	if ap == 0 {
		goto cI
	}
	gf = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+175)) = uint8(gf)
	aq = ap
	ck = gf
cJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gg = 10
	gh = base.I32_div_u_s(aq, gg)
	mg = aq - gh*gg | 48
	*(*uint8)(unsafe.Add(a, uint32(c+144+ck+30))) = uint8(mg)
	ar = ck + -1
	if 9 < uint32(aq) {
		aq = gh
		ck = ar
		goto cJ
	}
	cl = 0 - ar
	cm = *(*int32)(unsafe.Add(a, uint32(l0)))
	if cm != 0 {
		goto cK
	}
	co = cl
cL:
	m.StepsLeft = b - 1
	Fn5447(m, l0, co)
	a = m.M
	b = m.StepsLeft
	mi = m.ExcPending
	if mi != 0 {
		goto a
	}
	gj = *(*int32)(unsafe.Add(a, uint32(l0)))
	mj = *(*int32)(unsafe.Add(a, uint32(gj)+12))
	gk = gj
	gl = co
	gm = mj
cM:
	if cl == 0 {
		goto cN
	}
	base.MemoryCopy(m, gk+gm+16, c+144+ar+31, cl)
cN:
	mk = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(mk)+12)) = gl
	cp = *(*int32)(unsafe.Add(a, uint32(l0)))
	if cp != 0 {
		goto cO
	}
	cr = 2
cP:
	m.StepsLeft = b - 1
	Fn5447(m, l0, cr)
	a = m.M
	b = m.StepsLeft
	mm = m.ExcPending
	if mm != 0 {
		goto a
	}
	gp = *(*int32)(unsafe.Add(a, uint32(l0)))
	mn = *(*int32)(unsafe.Add(a, uint32(gp)+12))
	gq = gp
	gr = mn
	gs = cr
cQ:
	mo = 31546
	*(*uint16)(unsafe.Add(a, uint32(gq+gr)+16)) = uint16(mo)
	mp = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(mp)+12)) = gs
	gt = 0
	cs = gt
	ct = gt
cR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mq = *(*int32)(unsafe.Add(a, uint32(ao)+20))
	if mq <= cs {
		goto cS
	}
	mr = *(*int32)(unsafe.Add(a, uint32(ao)+180))
	cu = *(*int32)(unsafe.Add(a, uint32(mr+ct)))
	if cu == 0 {
		goto F
	}
	ms = *(*int32)(unsafe.Add(a, uint32(cu)))
	F = w + ms
	mt = int32(*(*uint8)(unsafe.Add(a, uint32(F)+8)))
	if mt == 0 {
		goto F
	}
	gu = *(*int32)(unsafe.Add(a, uint32(cu)+8))
	mu = *(*int32)(unsafe.Add(a, uint32(gu)+12))
	m.StepsLeft = b - 1
	Fn1560(m, l0, gu+16, mu)
	a = m.M
	b = m.StepsLeft
	mv = m.ExcPending
	if mv != 0 {
		goto a
	}
	mw = int32(*(*uint8)(unsafe.Add(a, uint32(F)+8)))
	if mw != 10 {
		gx = F
		goto cT
	}
	gv = *(*int32)(unsafe.Add(a, uint32(F)))
	mx = *(*int32)(unsafe.Add(a, uint32(gv)))
	if mx == 1 {
		goto cU
	}
	gw = F
cV:
	gx = gw
cT:
	gy = 0
	m.StepsLeft = b - 1
	Fn1555(m, l0, gx, l2, gy, gy)
	a = m.M
	b = m.StepsLeft
	my = m.ExcPending
	if my != 0 {
		goto a
	}
F:
	cs = cs + 1
	ct = ct + 4
	goto cR
co:
	me = *(*int32)(unsafe.Add(a, uint32(gc)))
	mf = int32(*(*uint8)(unsafe.Add(a, uint32(w+me)+8)))
	if mf != 0 {
		goto cW
	}
	gd = -1
cX:
	ge = gd
	goto cp
cW:
	gd = 0
	goto cX
cI:
	cz = *(*int32)(unsafe.Add(a, uint32(l0)))
	if cz != 0 {
		goto cY
	}
	cB = 4
cZ:
	m.StepsLeft = b - 1
	Fn5447(m, l0, cB)
	a = m.M
	b = m.StepsLeft
	mG = m.ExcPending
	if mG != 0 {
		goto a
	}
	gB = *(*int32)(unsafe.Add(a, uint32(l0)))
	mH = *(*int32)(unsafe.Add(a, uint32(gB)+12))
	gC = gB
	gD = mH
	gE = cB
c0:
	*(*int32)(unsafe.Add(a, uint32(gC+gD)+16)) = 2105227824
	mI = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(mI)+12)) = gE
	goto b
cK:
	gi = *(*int32)(unsafe.Add(a, uint32(cm)+12))
	cn = gi - ar
	mh = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(cn) < uint32(mh) {
		gk = cm
		gl = cn
		gm = gi
		goto cM
	}
	co = cn
	goto cL
cO:
	gn = *(*int32)(unsafe.Add(a, uint32(cp)+12))
	cq = gn + 2
	ml = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(cq) < uint32(ml) {
		gq = cp
		gr = gn
		gs = cq
		goto cQ
	}
	cr = cq
	goto cP
cS:
	cv = *(*int32)(unsafe.Add(a, uint32(l0)))
	if cv != 0 {
		goto c1
	}
	cx = 1
c2:
	m.StepsLeft = b - 1
	Fn5447(m, l0, cx)
	a = m.M
	b = m.StepsLeft
	mB = m.ExcPending
	if mB != 0 {
		goto a
	}
	mC = *(*int32)(unsafe.Add(a, uint32(l0)))
	cy = cx
	gz = mC
c3:
	mD = 125
	*(*uint8)(unsafe.Add(a, uint32(gz+cy+15))) = uint8(mD)
	mE = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(mE)+12)) = cy
	goto b
cU:
	gw = gv + 8
	goto cV
c1:
	mz = *(*int32)(unsafe.Add(a, uint32(cv)+12))
	cw = mz + 1
	mA = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(cw) < uint32(mA) {
		cy = cw
		gz = cv
		goto c3
	}
	cx = cw
	goto c2
cY:
	gA = *(*int32)(unsafe.Add(a, uint32(cz)+12))
	cA = gA + 4
	mF = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(cA) < uint32(mF) {
		gC = cz
		gD = gA
		gE = cA
		goto c0
	}
	cB = cA
	goto cZ
D:
	as = gH
	goto E
cH:
	gG = 11252608
	if f == gG {
		m.StepsLeft = b - 1
		mL = Fn5215(m, gG)
		a = m.M
		b = m.StepsLeft
		as = mL
		goto E
	}
	mM = *(*int32)(unsafe.Add(a, uint32(f)+24))
	gH = mM
	goto D
cj:
	m7 = *(*int32)(unsafe.Add(a, uint32(G)+4))
	if m7&-1008 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn5072(m, G)
	a = m.M
	b = m.StepsLeft
	m8 = m.ExcPending
	if m8 != 0 {
		goto a
	}
	goto b
b5:
	gM = *(*int32)(unsafe.Add(a, uint32(cD)+12))
	cE = gM + 2
	m9 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(cE) < uint32(m9) {
		gO = cD
		gP = gM
		gQ = cE
		goto b7
	}
	cF = cE
	goto b6
b8:
	ng = *(*int32)(unsafe.Add(a, uint32(H)+4))
	if ng&-1008 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn5072(m, H)
	a = m.M
	b = m.StepsLeft
	nh = m.ExcPending
	if nh != 0 {
		goto a
	}
	goto b
f:
	J = I - x
	goto aJ
e:
	gT = y + -5
	gU = y + -4
c4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gV = 4
	gW = gT + gV
	cH = gU + gV
	gX = *(*int32)(unsafe.Add(a, uint32(cH)))
	gY = -2139062144
	if (16843008-gX|gX)&gY == gY {
		gT = gW
		gU = cH
		goto c4
	}
	gZ = gW
	cI = cH
c5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g0 = 1
	g1 = gZ + g0
	nr = int32(*(*uint8)(unsafe.Add(a, uint32(cI))))
	if nr != 0 {
		gZ = g1
		cI = cI + g0
		goto c5
	}
	I = g1
	goto f
aI:
	at = c + 145
	if at&3 == 0 {
		y = at
		goto e
	}
	no = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	if no == 0 {
		I = at
		goto f
	}
	au = c + 146
	if au&3 == 0 {
		y = au
		goto e
	}
	np = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	if np == 0 {
		I = au
		goto f
	}
	av = c + 147
	if av&3 == 0 {
		y = av
		goto e
	}
	nq = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	if nq == 0 {
		I = av
		goto f
	}
	cG = c + 148
	if cG&3 != 0 {
		I = cG
		goto f
	}
	y = cG
	goto e
aF:
	g9 = *(*int32)(unsafe.Add(a, uint32(cN)+12))
	cO = g9 + 2
	nz = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(cO) < uint32(nz) {
		hb = cN
		hc = g9
		hd = cO
		goto aH
	}
	cP = cO
	goto aG
aC:
	he = *(*int32)(unsafe.Add(a, uint32(cQ)+12))
	cR = he + 4
	nE = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(cR) < uint32(nE) {
		hg = cQ
		hh = he
		hi = cR
		goto aE
	}
	cS = cR
	goto aD
az:
	hj = *(*int32)(unsafe.Add(a, uint32(cT)+12))
	cU = hj + 4
	nI = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(cU) < uint32(nI) {
		hl = cT
		hm = hj
		hn = cU
		goto aB
	}
	cV = cU
	goto aA
}
func Fn1557(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var K, au, f, l, i, L, N, av, j, n, o, O, p, aw, q, ax int32
	var P, ay, Q, R, S, az, r, T, s, aA, t, aB, U, aC, V, W int32
	var X, aD, aE, aF, aG, Y, c, g, u, Z, h, aH, aa, ab, ac, aI int32
	var aJ, v, e, d, w, x, aK, ad, ae, y, z, af, ag, ah, ai, aj int32
	var ak, aL, A, aM, aN, al, am, aO, B, aP, C, an, aQ, aR, aS, aT int32
	var aU, D, ao, E, aV, F, aW, ap, aX, aq, ar, as, aY, aZ, a0, k int32
	var G, a1, H, a2, I, a3, a4, at, J, a5, a6 int32
	_ = aT
	K = 0
	au = m.G0
	f = au - 32
	m.G0 = f
	*(*uint8)(unsafe.Add(a, uint32(f)+31)) = uint8(K)
	l = K
	i = l3
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	L = 10
	N = base.I32_div_u_s(i, L)
	av = i - N*L | 48
	*(*uint8)(unsafe.Add(a, uint32(f+l+30))) = uint8(av)
	j = l + -1
	if 9 < uint32(i) {
		l = j
		i = N
		goto h
	}
	n = 0 - j
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	if o != 0 {
		goto i
	}
	q = n
j:
	m.StepsLeft = b - 1
	Fn5447(m, l0, q)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)))
	ay = *(*int32)(unsafe.Add(a, uint32(P)+12))
	Q = P
	R = q
	S = ay
k:
	if n == 0 {
		goto l
	}
	base.MemoryCopy(m, Q+S+16, f+j+31, n)
l:
	az = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(az)+12)) = R
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	if r != 0 {
		goto m
	}
	t = 2
n:
	m.StepsLeft = b - 1
	Fn5447(m, l0, t)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)))
	aC = *(*int32)(unsafe.Add(a, uint32(U)+12))
	V = t
	W = U
	X = aC
o:
	aD = 31546
	*(*uint16)(unsafe.Add(a, uint32(W+X)+16)) = uint16(aD)
	aE = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(aE)+12)) = V
	if l3 == 0 {
		goto e
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	aG = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	Y = 0
	c = aG
	g = l4
	u = aF
	Z = Y
	h = Y
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if u == 0 {
		goto e
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if aH&4 == 0 {
		goto q
	}
	v = c + 16
	e = c
	d = Z
	w = h
	x = h + 1
f:
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if aK == 0 {
		k = g
		goto b
	}
	if g&1 == 0 {
		goto r
	}
	ad = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if ad != 27 {
		A = ad
		goto c
	}
	ae = 27
	y = d + 16
	z = 8487764
	af = ae
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if ag != ah {
		goto t
	}
	ai = 1
	aj = af + -1
	if aj != 0 {
		y = y + ai
		z = z + ai
		af = aj
		goto s
	}
	ak = 0
u:
	if ak != 0 {
		A = ae
		goto c
	}
	k = 0
b:
	c = v
	g = k
	u = u + -1
	Z = d
	h = x
	goto p
i:
	O = *(*int32)(unsafe.Add(a, uint32(o)+12))
	p = O - j
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(p) < uint32(aw) {
		Q = o
		R = p
		S = O
		goto k
	}
	q = p
	goto j
a:
	m.StepsLeft = b
	return
m:
	T = *(*int32)(unsafe.Add(a, uint32(r)+12))
	s = T + 2
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(s) < uint32(aA) {
		V = s
		W = r
		X = T
		goto o
	}
	t = s
	goto n
e:
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	if G != 0 {
		goto v
	}
	I = 1
w:
	m.StepsLeft = b - 1
	Fn5447(m, l0, I)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)))
	at = a4
	J = I
x:
	a5 = 125
	*(*uint8)(unsafe.Add(a, uint32(at+J+15))) = uint8(a5)
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(a6)+12)) = J
	m.G0 = f + 32
	m.StepsLeft = b
	return
q:
	aa = c + 24
	ab = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ac = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if aI != 12 {
		v = aa
		e = c
		d = ab
		w = ac
		x = h
		goto f
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(c)))
	v = aa
	e = aJ
	d = ab
	w = ac
	x = h
	goto f
g:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if al != 10 {
		C = e
		an = al
		goto y
	}
	am = *(*int32)(unsafe.Add(a, uint32(e)))
	aO = *(*int32)(unsafe.Add(a, uint32(am)))
	if aO == 1 {
		goto z
	}
	B = e
A:
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(B)+8)))
	C = B
	an = aP
y:
	if an&255 != 7 {
		goto d
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if aQ != 7 {
		goto d
	}
	aR = *(*int32)(unsafe.Add(a, uint32(C)))
	aS = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aR != aS {
		goto d
	}
	m.StepsLeft = b - 1
	aT = Fn1556(m, l5, l1, l6)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)))
	if D != 0 {
		goto B
	}
	F = 2
C:
	m.StepsLeft = b - 1
	Fn5447(m, l0, F)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0)))
	aX = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	aq = ap
	ar = F
	as = aX
D:
	aY = 15182
	*(*uint16)(unsafe.Add(a, uint32(aq+as)+16)) = uint16(aY)
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(aZ)+12)) = ar
	k = g
	goto b
E:
	m.StepsLeft = b - 1
	Fn1559(m, l0, w)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	goto g
c:
	m.StepsLeft = b - 1
	Fn1560(m, l0, d+16, A)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	goto g
r:
	if d == 0 {
		goto E
	}
	aL = *(*int32)(unsafe.Add(a, uint32(d)+12))
	A = aL
	goto c
t:
	ak = ag - ah
	goto u
z:
	B = am + 8
	goto A
d:
	m.StepsLeft = b - 1
	Fn1555(m, l0, C, l5, l6, 0)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	k = g
	goto b
B:
	ao = *(*int32)(unsafe.Add(a, uint32(D)+12))
	E = ao + 2
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(E) < uint32(aV) {
		aq = D
		ar = E
		as = ao
		goto D
	}
	F = E
	goto C
v:
	a1 = *(*int32)(unsafe.Add(a, uint32(G)+12))
	H = a1 + 1
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(H) < uint32(a2) {
		at = G
		J = H
		goto x
	}
	I = H
	goto w
}
func Fn1651(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	g := m.StepsLeft
	a := m.M
	var dq, b, dr, ds, dt, cd, bP, du, bQ, bR, dv, dw, ce, R, N, bC int32
	var dx, cf, cg, dy, ch, bS, bT, dz, dA, ci, bU, dB, dC, cj, ck, dD int32
	var dE, bD, cl, cm, cn, co, bV, dF, O, bE, cp, bW, bF, bX, P, bY int32
	var bG, bZ, b0, cq, cr, dG, cs, ct, cu, cv, dH, cw, cx, b1, cy, dI int32
	var dJ, cz, d, e, f, b2, b3, b4, bH, bI, cA, cB, bJ, dK, cC, l int32
	var dL, dM, dN, dO, dP, dQ, dR, dS, dT, dU, dV, dW, dX, dY, dZ, d0 int32
	var d1, S, n, c, d2, o, d3, p, d4, q, d5, T, d6, d7, d8, d9 int32
	var U, ea, eb, ec, ed, V, ee, ef, eg, eh, W, ei, ej, ek, el, X int32
	var em, en, eo, ep, Y, eq, er, es, et, Z, eu, ev, ew, ex, aa, ey int32
	var ez, eA, eB, ab, eC, eD, eE, eF, ac, eG, eH, eI, eJ, ad, eK, eL int32
	var eM, eN, ae, eO, eP, eQ, eR, af, eS, eT, eU, eV, ag, eW, eX, eY int32
	var eZ, ah, e0, e1, e2, e3, e4, bK, e5, cD, cE, e6, e7, e8, e9, fa int32
	var fb, fc, fd, fe, ff, fg, fh, fi, fj, fk, fl, fm, fn, ai, fo, fp int32
	var fq, fr, aj, fs, ft, fu, fv, ak, fw, fx, fy, fz, al, fA, fB, fC int32
	var fD, am, fE, fF, fG, fH, an, fI, fJ, fK, fL, ao, fM, fN, fO, fP int32
	var ap, fQ, fR, fS, fT, aq, fU, fV, fW, fX, ar, fY, fZ, f0, f1, as int32
	var f2, f3, f4, f5, at, f6, f7, f8, f9, au, ga, gb, gc, gd, av, ge int32
	var gf, gg, gh, aw, gi, gj, gk, gl, ax, gm, gn, gp, gq, gr, gs, cF int32
	var cG, cH, Q, b5, cI, cJ, cK, cL, b6, gt, b7, s, gu, gv, gw, gx int32
	var gy, gz, gA, gB, gC, gD, gE, gF, gG, gH, gI, ay, u, h, gJ, v int32
	var gK, w, gL, x, gM, az, gN, gO, gP, gQ, aA, gR, gS, gT, gU, aB int32
	var gV, gW, gX, gY, aC, gZ, g0, g1, g2, aD, g3, g4, g5, g6, aE, g7 int32
	var g8, g9, ha, aF, hb, hc, hd, he, aG, hf, hg, hh, hi, aH, hj, hk int32
	var hl, hm, aI, hn, ho, hp, hq, aJ, hr, hs, ht, hu, aK, hv, hw, hx int32
	var hy, aL, hz, hA, hB, hC, aM, hD, hE, hF, hG, aN, hH, hI, hJ, hK int32
	var hL, cM, hM, b8, b9, cN, cO, cP, bL, hN, cQ, t, hO, hP, hQ, hR int32
	var hS, hT, hU, hV, hW, hX, hY, hZ, h0, h1, h2, aO, y, i, h3, z int32
	var h4, A, h5, B, h6, aP, h7, h8, h9, ia, aQ, ib, ic, id, ie, aR int32
	var ig, ih, ii, ij, aS, ik, il, im, in, aT, io, ip, iq, ir, aU, is int32
	var it, iu, iv, aV, iw, ix, iy, iz, aW, iA, iB, iC, iD, aX, iE, iF int32
	var iG, iH, aY, iI, iJ, iK, iL, aZ, iM, iN, iO, iP, a0, iQ, iR, iS int32
	var iT, a1, iU, iV, iW, iX, a2, iY, iZ, i0, i1, a3, i2, i3, i4, i5 int32
	var i6, cR, i7, cS, cT, i8, i9, cU, cV, L, ca, ja, cW, jb, cX, jc int32
	var cY, jd, je, jf, cZ, jg, jh, ji, jj, jk, jl, jm, jn, jo, jp, jq int32
	var jr, js, jt, ju, jv, jw, jx, a4, c0, c1, jy, c2, jz, c3, c4, c5 int32
	var C, a5, D, j, jA, E, jB, F, jC, G, jD, a6, jE, jF, jG, jH int32
	var a7, jI, jJ, jK, jL, a8, jM, jN, jO, jP, a9, jQ, jR, jS, jT, ba int32
	var jU, jV, jW, jX, bb, jY, jZ, j0, j1, bc, j2, j3, j4, j5, bd, j6 int32
	var j7, j8, j9, be, ka, kb, kc, kd, bf, ke, kf, kg, kh, bg, ki, kj int32
	var kk, kl, bh, km, kn, ko, kp, bi, kq, kr, ks, kt, bj, ku, kv, kw int32
	var kx, bk, ky, kz, kA, kB, c6, c7, c8, kC, kD, kE, kF, bM, c9, da int32
	var db, dc, dd, cb, bN, bl, cc, de, df, kG, dg, dh, kH, di, dj, kI int32
	var kJ, kK, kL, dk, kM, kN, dl, kO, kP, kQ, dm, H, kR, kS, kT, kU int32
	var kV, kW, kX, kY, kZ, k0, k1, k2, k3, r, dn, k4, k5, k6, k7, bm int32
	var I, k, k8, J, k9, K, la, lb, bn, lc, ld, le, lf, bo, lg, lh int32
	var li, lj, bp, lk, ll, lm, ln, bq, lo, lp, lq, lr, br, ls, lt, lu int32
	var lv, bs, lw, lx, ly, lz, bt, lA, lB, lC, lD, bu, lE, lF, lG, lH int32
	var bv, lI, lJ, lK, lL, bw, lM, lN, lO, lP, bx, lQ, lR, lS, lT, by int32
	var lU, lV, lW, lX, bz, lY, lZ, l5, l6, bA, l7, l8, l9, ma, bB, mb int32
	var mc, md, me, mf, mg, do, dp, bO int32
	var mh, mi, mj int64
	dq = m.G0
	b = dq - 4272
	m.G0 = b
	if 60 < l3 {
		goto d
	}
	dr = 0
	*(*int32)(unsafe.Add(a, _consts[15])) = 68
	bO = dr
c:
	m.G0 = b + 4272
	m.StepsLeft = g
	return bO
d:
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if ds != 36 {
		goto b
	}
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if dt != 50 {
		goto b
	}
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	if uint32((cd+-123)&255) < 230 {
		goto b
	}
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(cd)+uint32(_consts[16]))))
	if bP == 0 {
		goto b
	}
	du = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	if du != 36 {
		goto b
	}
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if uint32((bQ+-52)&255) < 252 {
		goto b
	}
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+5)))
	if uint32((bR+-58)&255) < 246 {
		goto b
	}
	if bQ != 51 {
		goto e
	}
	if 49 < uint32(bR) {
		goto b
	}
e:
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+6)))
	if dv == 36 {
		goto f
	}
b:
	dw = 0
	*(*int32)(unsafe.Add(a, _consts[15])) = 28
	bO = dw
	goto c
f:
	ce = int32(1) << (uint(bQ*10+bR+-528) % 32)
	if uint32(ce) < uint32(l4) {
		goto a
	}
	R = b + 4248
	N = l1 + 7
	bC = 0
g:
	g--
	if g < 0 {
		g = base.StepsOut(m, g)
	}
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	cf = dx + -32
	if 95 < uint32(cf) {
		goto a
	}
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(cf)+uint32(_consts[17]))))
	if 63 < uint32(cg) {
		goto a
	}
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(N+1))))
	ch = dy + -32
	if 95 < uint32(ch) {
		goto a
	}
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(ch)+uint32(_consts[17]))))
	if 63 < uint32(bS) {
		goto a
	}
	bT = b + 8 + bC
	dz = int32(uint32(bS)>>4) | cg<<2
	*(*uint8)(unsafe.Add(a, uint32(bT)+uint32(_consts[18]))) = uint8(dz)
	if 14 < uint32(bC) {
		goto h
	}
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(N+2))))
	ci = dA + -32
	if 95 < uint32(ci) {
		goto a
	}
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(ci)+uint32(_consts[17]))))
	if 63 < uint32(bU) {
		goto a
	}
	dB = int32(uint32(bU)>>2) | bS<<4
	*(*uint8)(unsafe.Add(a, uint32(bT)+uint32(_consts[19]))) = uint8(dB)
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(N+3))))
	cj = dC + -32
	if 95 < uint32(cj) {
		goto a
	}
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(cj)+uint32(_consts[17]))))
	if 63 < uint32(ck) {
		goto a
	}
	dD = ck | bU<<6
	*(*uint8)(unsafe.Add(a, uint32(bT)+uint32(_consts[20]))) = uint8(dD)
	N = N + 4
	bC = bC + 3
	goto g
h:
	bD = R
	cl = 4
i:
	g--
	if g < 0 {
		g = base.StepsOut(m, g)
	}
	cm = *(*int32)(unsafe.Add(a, uint32(bD)))
	cn = 16711935
	*(*int32)(unsafe.Add(a, uint32(bD))) = base.I32_rotr(cm&cn, int32(8)) | base.I32_rotr(cm, int32(24))&cn
	co = cl + -1
	if co != 0 {
		bD = bD + 4
		cl = co
		goto i
	}
	bV = 0
	dF = m.G0
	O = dF - 16
	bE = bV
	cp = l0
	bW = bV
	bF = bV
j:
	g--
	if g < 0 {
		g = base.StepsOut(m, g)
	}
	if bE == 18 {
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(O)+8)) = 0
	bX = 0
	P = cp
	bY = bW
	bG = bX
	bZ = bX
	b0 = bX
l:
	g--
	if g < 0 {
		g = base.StepsOut(m, g)
	}
	if bG == 4 {
		goto m
	}
	cq = 8
	cr = b0 << (uint(cq) % 32)
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = cr
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	cs = cr | dG
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = cs
	ct = bZ << (uint(cq) % 32)
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = ct
	cu = int32(*(*int8)(unsafe.Add(a, uint32(P))))
	cv = ct | cu
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = cv
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if dH != 0 {
		goto n
	}
	cw = l0
o:
	if bG != 0 {
		goto p
	}
	cx = 0
q:
	P = cw
	bY = cx | bY
	bG = bG + 1
	bZ = cv
	b0 = cs
	goto l
a:
	dE = 0
	*(*int32)(unsafe.Add(a, _consts[15])) = 28
	bO = dE
	goto c
r:
	base.MemoryCopy(m, b+8, int32(9200652), int32(4096))
	d = b + 1032
	e = b + 2056
	f = b + 3080
	b2 = 0
	b3 = b2
	b4 = b2
	bH = b2
	bI = b + 4108
s:
	g--
	if g < 0 {
		g = base.StepsOut(m, g)
	}
	if uint32(bH) < 18 {
		goto t
	}
	cA = b3
	cB = b4
	bJ = 0
u:
	g--
	if g < 0 {
		g = base.StepsOut(m, g)
	}
	dK = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	cC = 8
	l = b + cC
	dL = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	dM = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	dN = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	dO = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	dP = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	dQ = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	dR = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	dS = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	dT = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	dU = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	dV = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	dW = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	dX = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	dY = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	dZ = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	d0 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	d1 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	S = d0 ^ cA ^ d1
	n = 22
	c = 1020
	d2 = *(*int32)(unsafe.Add(a, uint32(l+int32(uint32(S)>>(uint(n)%32))&c)))
	o = 14
	d3 = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(S)>>(uint(o)%32))&c)))
	p = 6
	d4 = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(S)>>(uint(p)%32))&c)))
	q = 2
	d5 = *(*int32)(unsafe.Add(a, uint32(f+S<<(uint(q)%32)&c)))
	T = dY ^ cB ^ dZ ^ (d2 + d3 ^ d4 + d5)
	d6 = *(*int32)(unsafe.Add(a, uint32(l+int32(uint32(T)>>(uint(n)%32))&c)))
	d7 = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(T)>>(uint(o)%32))&c)))
	d8 = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(T)>>(uint(p)%32))&c)))
	d9 = *(*int32)(unsafe.Add(a, uint32(f+T<<(uint(q)%32)&c)))
	U = dX ^ (d6 + d7 ^ d8 + d9) ^ S
	ea = *(*int32)(unsafe.Add(a, uint32(l+int32(uint32(U)>>(uint(n)%32))&c)))
	eb = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(U)>>(uint(o)%32))&c)))
	ec = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(U)>>(uint(p)%32))&c)))
	ed = *(*int32)(unsafe.Add(a, uint32(f+U<<(uint(q)%32)&c)))
	V = dW ^ (ea + eb ^ ec + ed) ^ T
	ee = *(*int32)(unsafe.Add(a, uint32(l+int32(uint32(V)>>(uint(n)%32))&c)))
	ef = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(V)>>(uint(o)%32))&c)))
	eg = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(V)>>(uint(p)%32))&c)))
	eh = *(*int32)(unsafe.Add(a, uint32(f+V<<(uint(q)%32)&c)))
	W = dV ^ (ee + ef ^ eg + eh) ^ U
	ei = *(*int32)(unsafe.Add(a, uint32(l+int32(uint32(W)>>(uint(n)%32))&c)))
	ej = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(W)>>(uint(o)%32))&c)))
	ek = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(W)>>(uint(p)%32))&c)))
	el = *(*int32)(unsafe.Add(a, uint32(f+W<<(uint(q)%32)&c)))
	X = dU ^ (ei + ej ^ ek + el) ^ V
	em = *(*int32)(unsafe.Add(a, uint32(l+int32(uint32(X)>>(uint(n)%32))&c)))
	en = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(X)>>(uint(o)%32))&c)))
	eo = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(X)>>(uint(p)%32))&c)))
	ep = *(*int32)(unsafe.Add(a, uint32(f+X<<(uint(q)%32)&c)))
	Y = dT ^ (em + en ^ eo + ep) ^ W
	eq = *(*int32)(unsafe.Add(a, uint32(l+int32(uint32(Y)>>(uint(n)%32))&c)))
	er = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(Y)>>(uint(o)%32))&c)))
	es = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(Y)>>(uint(p)%32))&c)))
	et = *(*int32)(unsafe.Add(a, uint32(f+Y<<(uint(q)%32)&c)))
	Z = dS ^ (eq + er ^ es + et) ^ X
	eu = *(*int32)(unsafe.Add(a, uint32(l+int32(uint32(Z)>>(uint(n)%32))&c)))
	ev = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(Z)>>(uint(o)%32))&c)))
	ew = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(Z)>>(uint(p)%32))&c)))
	ex = *(*int32)(unsafe.Add(a, uint32(f+Z<<(uint(q)%32)&c)))
	aa = dR ^ (eu + ev ^ ew + ex) ^ Y
	ey = *(*int32)(unsafe.Add(a, uint32(l+int32(uint32(aa)>>(uint(n)%32))&c)))
	ez = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aa)>>(uint(o)%32))&c)))
	eA = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(aa)>>(uint(p)%32))&c)))
	eB = *(*int32)(unsafe.Add(a, uint32(f+aa<<(uint(q)%32)&c)))
	ab = dQ ^ (ey + ez ^ eA + eB) ^ Z
	eC = *(*int32)(unsafe.Add(a, uint32(l+int32(uint32(ab)>>(uint(n)%32))&c)))
	eD = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(ab)>>(uint(o)%32))&c)))
	eE = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(ab)>>(uint(p)%32))&c)))
	eF = *(*int32)(unsafe.Add(a, uint32(f+ab<<(uint(q)%32)&c)))
	ac = dP ^ (eC + eD ^ eE + eF) ^ aa
	eG = *(*int32)(unsafe.Add(a, uint32(l+int32(uint32(ac)>>(uint(n)%32))&c)))
	eH = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(ac)>>(uint(o)%32))&c)))
	eI = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(ac)>>(uint(p)%32))&c)))
	eJ = *(*int32)(unsafe.Add(a, uint32(f+ac<<(uint(q)%32)&c)))
	ad = dO ^ (eG + eH ^ eI + eJ) ^ ab
	eK = *(*int32)(unsafe.Add(a, uint32(l+int32(uint32(ad)>>(uint(n)%32))&c)))
	eL = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(ad)>>(uint(o)%32))&c)))
	eM = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(ad)>>(uint(p)%32))&c)))
	eN = *(*int32)(unsafe.Add(a, uint32(f+ad<<(uint(q)%32)&c)))
	ae = dN ^ (eK + eL ^ eM + eN) ^ ac
	eO = *(*int32)(unsafe.Add(a, uint32(l+int32(uint32(ae)>>(uint(n)%32))&c)))
	eP = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(ae)>>(uint(o)%32))&c)))
	eQ = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(ae)>>(uint(p)%32))&c)))
	eR = *(*int32)(unsafe.Add(a, uint32(f+ae<<(uint(q)%32)&c)))
	af = dM ^ (eO + eP ^ eQ + eR) ^ ad
	eS = *(*int32)(unsafe.Add(a, uint32(l+int32(uint32(af)>>(uint(n)%32))&c)))
	eT = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(af)>>(uint(o)%32))&c)))
	eU = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(af)>>(uint(p)%32))&c)))
	eV = *(*int32)(unsafe.Add(a, uint32(f+af<<(uint(q)%32)&c)))
	ag = dL ^ (eS + eT ^ eU + eV) ^ ae
	eW = *(*int32)(unsafe.Add(a, uint32(l+int32(uint32(ag)>>(uint(n)%32))&c)))
	eX = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(ag)>>(uint(o)%32))&c)))
	eY = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(ag)>>(uint(p)%32))&c)))
	eZ = *(*int32)(unsafe.Add(a, uint32(f+ag<<(uint(q)%32)&c)))
	ah = dK ^ (eW + eX ^ eY + eZ) ^ af
	e0 = *(*int32)(unsafe.Add(a, uint32(f+ah<<(uint(q)%32)&c)))
	e1 = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(ah)>>(uint(p)%32))&c)))
	e2 = *(*int32)(unsafe.Add(a, uint32(l+int32(uint32(ah)>>(uint(n)%32))&c)))
	e3 = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(ah)>>(uint(o)%32))&c)))
	e4 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	bK = l + bJ
	e5 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	cD = e5 ^ ah
	*(*int32)(unsafe.Add(a, uint32(bK))) = cD
	cE = e4 ^ (e0 + (e1 ^ (e2 + e3))) ^ ag
	*(*int32)(unsafe.Add(a, uint32(bK+4))) = cE
	e6 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	e7 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	e8 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	e9 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	fa = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	fb = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	fc = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	fd = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	fe = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	ff = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	fg = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	fh = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	fi = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	fj = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	fk = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	fl = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	fm = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	fn = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	ai = fm ^ fn ^ cD
	fo = *(*int32)(unsafe.Add(a, uint32(l+int32(uint32(ai)>>(uint(n)%32))&c)))
	fp = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(ai)>>(uint(o)%32))&c)))
	fq = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(ai)>>(uint(p)%32))&c)))
	fr = *(*int32)(unsafe.Add(a, uint32(f+ai<<(uint(q)%32)&c)))
	aj = fk ^ fl ^ (fo + fp ^ fq + fr) ^ cE
	fs = *(*int32)(unsafe.Add(a, uint32(l+int32(uint32(aj)>>(uint(n)%32))&c)))
	ft = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aj)>>(uint(o)%32))&c)))
	fu = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(aj)>>(uint(p)%32))&c)))
	fv = *(*int32)(unsafe.Add(a, uint32(f+aj<<(uint(q)%32)&c)))
	ak = fj ^ (fs + ft ^ fu + fv) ^ ai
	fw = *(*int32)(unsafe.Add(a, uint32(l+int32(uint32(ak)>>(uint(n)%32))&c)))
	fx = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(ak)>>(uint(o)%32))&c)))
	fy = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(ak)>>(uint(p)%32))&c)))
	fz = *(*int32)(unsafe.Add(a, uint32(f+ak<<(uint(q)%32)&c)))
	al = fi ^ (fw + fx ^ fy + fz) ^ aj
	fA = *(*int32)(unsafe.Add(a, uint32(l+int32(uint32(al)>>(uint(n)%32))&c)))
	fB = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(al)>>(uint(o)%32))&c)))
	fC = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(al)>>(uint(p)%32))&c)))
	fD = *(*int32)(unsafe.Add(a, uint32(f+al<<(uint(q)%32)&c)))
	am = fh ^ (fA + fB ^ fC + fD) ^ ak
	fE = *(*int32)(unsafe.Add(a, uint32(l+int32(uint32(am)>>(uint(n)%32))&c)))
	fF = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(am)>>(uint(o)%32))&c)))
	fG = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(am)>>(uint(p)%32))&c)))
	fH = *(*int32)(unsafe.Add(a, uint32(f+am<<(uint(q)%32)&c)))
	an = fg ^ (fE + fF ^ fG + fH) ^ al
	fI = *(*int32)(unsafe.Add(a, uint32(l+int32(uint32(an)>>(uint(n)%32))&c)))
	fJ = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(an)>>(uint(o)%32))&c)))
	fK = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(an)>>(uint(p)%32))&c)))
	fL = *(*int32)(unsafe.Add(a, uint32(f+an<<(uint(q)%32)&c)))
	ao = ff ^ (fI + fJ ^ fK + fL) ^ am
	fM = *(*int32)(unsafe.Add(a, uint32(l+int32(uint32(ao)>>(uint(n)%32))&c)))
	fN = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(ao)>>(uint(o)%32))&c)))
	fO = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(ao)>>(uint(p)%32))&c)))
	fP = *(*int32)(unsafe.Add(a, uint32(f+ao<<(uint(q)%32)&c)))
	ap = fe ^ (fM + fN ^ fO + fP) ^ an
	fQ = *(*int32)(unsafe.Add(a, uint32(l+int32(uint32(ap)>>(uint(n)%32))&c)))
	fR = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(ap)>>(uint(o)%32))&c)))
	fS = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(ap)>>(uint(p)%32))&c)))
	fT = *(*int32)(unsafe.Add(a, uint32(f+ap<<(uint(q)%32)&c)))
	aq = fd ^ (fQ + fR ^ fS + fT) ^ ao
	fU = *(*int32)(unsafe.Add(a, uint32(l+int32(uint32(aq)>>(uint(n)%32))&c)))
	fV = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aq)>>(uint(o)%32))&c)))
	fW = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(aq)>>(uint(p)%32))&c)))
	fX = *(*int32)(unsafe.Add(a, uint32(f+aq<<(uint(q)%32)&c)))
	ar = fc ^ (fU + fV ^ fW + fX) ^ ap
	fY = *(*int32)(unsafe.Add(a, uint32(l+int32(uint32(ar)>>(uint(n)%32))&c)))
	fZ = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(ar)>>(uint(o)%32))&c)))
	f0 = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(ar)>>(uint(p)%32))&c)))
	f1 = *(*int32)(unsafe.Add(a, uint32(f+ar<<(uint(q)%32)&c)))
	as = fb ^ (fY + fZ ^ f0 + f1) ^ aq
	f2 = *(*int32)(unsafe.Add(a, uint32(l+int32(uint32(as)>>(uint(n)%32))&c)))
	f3 = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(as)>>(uint(o)%32))&c)))
	f4 = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(as)>>(uint(p)%32))&c)))
	f5 = *(*int32)(unsafe.Add(a, uint32(f+as<<(uint(q)%32)&c)))
	at = fa ^ (f2 + f3 ^ f4 + f5) ^ ar
	f6 = *(*int32)(unsafe.Add(a, uint32(l+int32(uint32(at)>>(uint(n)%32))&c)))
	f7 = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(at)>>(uint(o)%32))&c)))
	f8 = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(at)>>(uint(p)%32))&c)))
	f9 = *(*int32)(unsafe.Add(a, uint32(f+at<<(uint(q)%32)&c)))
	au = e9 ^ (f6 + f7 ^ f8 + f9) ^ as
	ga = *(*int32)(unsafe.Add(a, uint32(l+int32(uint32(au)>>(uint(n)%32))&c)))
	gb = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(au)>>(uint(o)%32))&c)))
	gc = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(au)>>(uint(p)%32))&c)))
	gd = *(*int32)(unsafe.Add(a, uint32(f+au<<(uint(q)%32)&c)))
	av = e8 ^ (ga + gb ^ gc + gd) ^ at
	ge = *(*int32)(unsafe.Add(a, uint32(l+int32(uint32(av)>>(uint(n)%32))&c)))
	gf = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(av)>>(uint(o)%32))&c)))
	gg = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(av)>>(uint(p)%32))&c)))
	gh = *(*int32)(unsafe.Add(a, uint32(f+av<<(uint(q)%32)&c)))
	aw = e7 ^ (ge + gf ^ gg + gh) ^ au
	gi = *(*int32)(unsafe.Add(a, uint32(l+int32(uint32(aw)>>(uint(n)%32))&c)))
	gj = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aw)>>(uint(o)%32))&c)))
	gk = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(aw)>>(uint(p)%32))&c)))
	gl = *(*int32)(unsafe.Add(a, uint32(f+aw<<(uint(q)%32)&c)))
	ax = e6 ^ (gi + gj ^ gk + gl) ^ av
	gm = *(*int32)(unsafe.Add(a, uint32(f+ax<<(uint(q)%32)&c)))
	gn = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(ax)>>(uint(p)%32))&c)))
	gp = *(*int32)(unsafe.Add(a, uint32(l+int32(uint32(ax)>>(uint(n)%32))&c)))
	gq = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(ax)>>(uint(o)%32))&c)))
	gr = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	gs = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	cF = gs ^ ax
	*(*int32)(unsafe.Add(a, uint32(bK+cC))) = cF
	cG = gr ^ (gm + (gn ^ (gp + gq))) ^ aw
	*(*int32)(unsafe.Add(a, uint32(bK+12))) = cG
	if uint32(bJ) < 4076 {
		cA = cF
		cB = cG
		bJ = bJ + 16
		goto u
	}
	cH = ce
v:
	g--
	if g < 0 {
		g = base.StepsOut(m, g)
	}
	Q = b + 4180
	b5 = 0
w:
	g--
	if g < 0 {
		g = base.StepsOut(m, g)
	}
	if uint32(b5) < 18 {
		goto x
	}
	cI = 1
y:
	g--
	if g < 0 {
		g = base.StepsOut(m, g)
	}
	cJ = 0
	cK = cJ
	cL = cJ
	b6 = 4088
z:
	g--
	if g < 0 {
		g = base.StepsOut(m, g)
	}
	gt = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	b7 = 8
	s = b + b7
	gu = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	gv = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	gw = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	gx = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	gy = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	gz = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	gA = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	gB = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	gC = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	gD = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	gE = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	gF = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	gG = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	gH = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	gI = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	ay = gI ^ cL
	u = 22
	h = 1020
	gJ = *(*int32)(unsafe.Add(a, uint32(s+int32(uint32(ay)>>(uint(u)%32))&h)))
	v = 14
	gK = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(ay)>>(uint(v)%32))&h)))
	w = 6
	gL = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(ay)>>(uint(w)%32))&h)))
	x = 2
	gM = *(*int32)(unsafe.Add(a, uint32(f+ay<<(uint(x)%32)&h)))
	az = gH ^ cK ^ (gJ + gK ^ gL + gM)
	gN = *(*int32)(unsafe.Add(a, uint32(s+int32(uint32(az)>>(uint(u)%32))&h)))
	gO = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(az)>>(uint(v)%32))&h)))
	gP = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(az)>>(uint(w)%32))&h)))
	gQ = *(*int32)(unsafe.Add(a, uint32(f+az<<(uint(x)%32)&h)))
	aA = gG ^ (gN + gO ^ gP + gQ) ^ ay
	gR = *(*int32)(unsafe.Add(a, uint32(s+int32(uint32(aA)>>(uint(u)%32))&h)))
	gS = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aA)>>(uint(v)%32))&h)))
	gT = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(aA)>>(uint(w)%32))&h)))
	gU = *(*int32)(unsafe.Add(a, uint32(f+aA<<(uint(x)%32)&h)))
	aB = gF ^ (gR + gS ^ gT + gU) ^ az
	gV = *(*int32)(unsafe.Add(a, uint32(s+int32(uint32(aB)>>(uint(u)%32))&h)))
	gW = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aB)>>(uint(v)%32))&h)))
	gX = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(aB)>>(uint(w)%32))&h)))
	gY = *(*int32)(unsafe.Add(a, uint32(f+aB<<(uint(x)%32)&h)))
	aC = gE ^ (gV + gW ^ gX + gY) ^ aA
	gZ = *(*int32)(unsafe.Add(a, uint32(s+int32(uint32(aC)>>(uint(u)%32))&h)))
	g0 = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aC)>>(uint(v)%32))&h)))
	g1 = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(aC)>>(uint(w)%32))&h)))
	g2 = *(*int32)(unsafe.Add(a, uint32(f+aC<<(uint(x)%32)&h)))
	aD = gD ^ (gZ + g0 ^ g1 + g2) ^ aB
	g3 = *(*int32)(unsafe.Add(a, uint32(s+int32(uint32(aD)>>(uint(u)%32))&h)))
	g4 = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aD)>>(uint(v)%32))&h)))
	g5 = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(aD)>>(uint(w)%32))&h)))
	g6 = *(*int32)(unsafe.Add(a, uint32(f+aD<<(uint(x)%32)&h)))
	aE = gC ^ (g3 + g4 ^ g5 + g6) ^ aC
	g7 = *(*int32)(unsafe.Add(a, uint32(s+int32(uint32(aE)>>(uint(u)%32))&h)))
	g8 = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aE)>>(uint(v)%32))&h)))
	g9 = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(aE)>>(uint(w)%32))&h)))
	ha = *(*int32)(unsafe.Add(a, uint32(f+aE<<(uint(x)%32)&h)))
	aF = gB ^ (g7 + g8 ^ g9 + ha) ^ aD
	hb = *(*int32)(unsafe.Add(a, uint32(s+int32(uint32(aF)>>(uint(u)%32))&h)))
	hc = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aF)>>(uint(v)%32))&h)))
	hd = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(aF)>>(uint(w)%32))&h)))
	he = *(*int32)(unsafe.Add(a, uint32(f+aF<<(uint(x)%32)&h)))
	aG = gA ^ (hb + hc ^ hd + he) ^ aE
	hf = *(*int32)(unsafe.Add(a, uint32(s+int32(uint32(aG)>>(uint(u)%32))&h)))
	hg = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aG)>>(uint(v)%32))&h)))
	hh = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(aG)>>(uint(w)%32))&h)))
	hi = *(*int32)(unsafe.Add(a, uint32(f+aG<<(uint(x)%32)&h)))
	aH = gz ^ (hf + hg ^ hh + hi) ^ aF
	hj = *(*int32)(unsafe.Add(a, uint32(s+int32(uint32(aH)>>(uint(u)%32))&h)))
	hk = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aH)>>(uint(v)%32))&h)))
	hl = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(aH)>>(uint(w)%32))&h)))
	hm = *(*int32)(unsafe.Add(a, uint32(f+aH<<(uint(x)%32)&h)))
	aI = gy ^ (hj + hk ^ hl + hm) ^ aG
	hn = *(*int32)(unsafe.Add(a, uint32(s+int32(uint32(aI)>>(uint(u)%32))&h)))
	ho = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aI)>>(uint(v)%32))&h)))
	hp = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(aI)>>(uint(w)%32))&h)))
	hq = *(*int32)(unsafe.Add(a, uint32(f+aI<<(uint(x)%32)&h)))
	aJ = gx ^ (hn + ho ^ hp + hq) ^ aH
	hr = *(*int32)(unsafe.Add(a, uint32(s+int32(uint32(aJ)>>(uint(u)%32))&h)))
	hs = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aJ)>>(uint(v)%32))&h)))
	ht = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(aJ)>>(uint(w)%32))&h)))
	hu = *(*int32)(unsafe.Add(a, uint32(f+aJ<<(uint(x)%32)&h)))
	aK = gw ^ (hr + hs ^ ht + hu) ^ aI
	hv = *(*int32)(unsafe.Add(a, uint32(s+int32(uint32(aK)>>(uint(u)%32))&h)))
	hw = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aK)>>(uint(v)%32))&h)))
	hx = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(aK)>>(uint(w)%32))&h)))
	hy = *(*int32)(unsafe.Add(a, uint32(f+aK<<(uint(x)%32)&h)))
	aL = gv ^ (hv + hw ^ hx + hy) ^ aJ
	hz = *(*int32)(unsafe.Add(a, uint32(s+int32(uint32(aL)>>(uint(u)%32))&h)))
	hA = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aL)>>(uint(v)%32))&h)))
	hB = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(aL)>>(uint(w)%32))&h)))
	hC = *(*int32)(unsafe.Add(a, uint32(f+aL<<(uint(x)%32)&h)))
	aM = gu ^ (hz + hA ^ hB + hC) ^ aK
	hD = *(*int32)(unsafe.Add(a, uint32(s+int32(uint32(aM)>>(uint(u)%32))&h)))
	hE = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aM)>>(uint(v)%32))&h)))
	hF = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(aM)>>(uint(w)%32))&h)))
	hG = *(*int32)(unsafe.Add(a, uint32(f+aM<<(uint(x)%32)&h)))
	aN = gt ^ (hD + hE ^ hF + hG) ^ aL
	hH = *(*int32)(unsafe.Add(a, uint32(f+aN<<(uint(x)%32)&h)))
	hI = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(aN)>>(uint(w)%32))&h)))
	hJ = *(*int32)(unsafe.Add(a, uint32(s+int32(uint32(aN)>>(uint(u)%32))&h)))
	hK = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aN)>>(uint(v)%32))&h)))
	hL = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	cM = s + b6
	hM = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	b8 = hM ^ aN
	*(*int32)(unsafe.Add(a, uint32(cM+b7))) = b8
	b9 = hL ^ (hH + (hI ^ (hJ + hK))) ^ aM
	*(*int32)(unsafe.Add(a, uint32(cM+12))) = b9
	cN = b6 + b7
	if uint32(cN) < 4160 {
		cK = b9
		cL = b8
		b6 = cN
		goto z
	}
	cO = b9
	cP = b8
	bL = 0
A:
	g--
	if g < 0 {
		g = base.StepsOut(m, g)
	}
	hN = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	cQ = 8
	t = b + cQ
	hO = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	hP = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	hQ = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	hR = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	hS = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	hT = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	hU = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	hV = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	hW = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	hX = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	hY = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	hZ = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	h0 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	h1 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	h2 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	aO = h2 ^ cP
	y = 22
	i = 1020
	h3 = *(*int32)(unsafe.Add(a, uint32(t+int32(uint32(aO)>>(uint(y)%32))&i)))
	z = 14
	h4 = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aO)>>(uint(z)%32))&i)))
	A = 6
	h5 = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(aO)>>(uint(A)%32))&i)))
	B = 2
	h6 = *(*int32)(unsafe.Add(a, uint32(f+aO<<(uint(B)%32)&i)))
	aP = h1 ^ cO ^ (h3 + h4 ^ h5 + h6)
	h7 = *(*int32)(unsafe.Add(a, uint32(t+int32(uint32(aP)>>(uint(y)%32))&i)))
	h8 = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aP)>>(uint(z)%32))&i)))
	h9 = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(aP)>>(uint(A)%32))&i)))
	ia = *(*int32)(unsafe.Add(a, uint32(f+aP<<(uint(B)%32)&i)))
	aQ = h0 ^ (h7 + h8 ^ h9 + ia) ^ aO
	ib = *(*int32)(unsafe.Add(a, uint32(t+int32(uint32(aQ)>>(uint(y)%32))&i)))
	ic = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aQ)>>(uint(z)%32))&i)))
	id = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(aQ)>>(uint(A)%32))&i)))
	ie = *(*int32)(unsafe.Add(a, uint32(f+aQ<<(uint(B)%32)&i)))
	aR = hZ ^ (ib + ic ^ id + ie) ^ aP
	ig = *(*int32)(unsafe.Add(a, uint32(t+int32(uint32(aR)>>(uint(y)%32))&i)))
	ih = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aR)>>(uint(z)%32))&i)))
	ii = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(aR)>>(uint(A)%32))&i)))
	ij = *(*int32)(unsafe.Add(a, uint32(f+aR<<(uint(B)%32)&i)))
	aS = hY ^ (ig + ih ^ ii + ij) ^ aQ
	ik = *(*int32)(unsafe.Add(a, uint32(t+int32(uint32(aS)>>(uint(y)%32))&i)))
	il = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aS)>>(uint(z)%32))&i)))
	im = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(aS)>>(uint(A)%32))&i)))
	in = *(*int32)(unsafe.Add(a, uint32(f+aS<<(uint(B)%32)&i)))
	aT = hX ^ (ik + il ^ im + in) ^ aR
	io = *(*int32)(unsafe.Add(a, uint32(t+int32(uint32(aT)>>(uint(y)%32))&i)))
	ip = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aT)>>(uint(z)%32))&i)))
	iq = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(aT)>>(uint(A)%32))&i)))
	ir = *(*int32)(unsafe.Add(a, uint32(f+aT<<(uint(B)%32)&i)))
	aU = hW ^ (io + ip ^ iq + ir) ^ aS
	is = *(*int32)(unsafe.Add(a, uint32(t+int32(uint32(aU)>>(uint(y)%32))&i)))
	it = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aU)>>(uint(z)%32))&i)))
	iu = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(aU)>>(uint(A)%32))&i)))
	iv = *(*int32)(unsafe.Add(a, uint32(f+aU<<(uint(B)%32)&i)))
	aV = hV ^ (is + it ^ iu + iv) ^ aT
	iw = *(*int32)(unsafe.Add(a, uint32(t+int32(uint32(aV)>>(uint(y)%32))&i)))
	ix = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aV)>>(uint(z)%32))&i)))
	iy = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(aV)>>(uint(A)%32))&i)))
	iz = *(*int32)(unsafe.Add(a, uint32(f+aV<<(uint(B)%32)&i)))
	aW = hU ^ (iw + ix ^ iy + iz) ^ aU
	iA = *(*int32)(unsafe.Add(a, uint32(t+int32(uint32(aW)>>(uint(y)%32))&i)))
	iB = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aW)>>(uint(z)%32))&i)))
	iC = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(aW)>>(uint(A)%32))&i)))
	iD = *(*int32)(unsafe.Add(a, uint32(f+aW<<(uint(B)%32)&i)))
	aX = hT ^ (iA + iB ^ iC + iD) ^ aV
	iE = *(*int32)(unsafe.Add(a, uint32(t+int32(uint32(aX)>>(uint(y)%32))&i)))
	iF = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aX)>>(uint(z)%32))&i)))
	iG = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(aX)>>(uint(A)%32))&i)))
	iH = *(*int32)(unsafe.Add(a, uint32(f+aX<<(uint(B)%32)&i)))
	aY = hS ^ (iE + iF ^ iG + iH) ^ aW
	iI = *(*int32)(unsafe.Add(a, uint32(t+int32(uint32(aY)>>(uint(y)%32))&i)))
	iJ = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aY)>>(uint(z)%32))&i)))
	iK = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(aY)>>(uint(A)%32))&i)))
	iL = *(*int32)(unsafe.Add(a, uint32(f+aY<<(uint(B)%32)&i)))
	aZ = hR ^ (iI + iJ ^ iK + iL) ^ aX
	iM = *(*int32)(unsafe.Add(a, uint32(t+int32(uint32(aZ)>>(uint(y)%32))&i)))
	iN = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aZ)>>(uint(z)%32))&i)))
	iO = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(aZ)>>(uint(A)%32))&i)))
	iP = *(*int32)(unsafe.Add(a, uint32(f+aZ<<(uint(B)%32)&i)))
	a0 = hQ ^ (iM + iN ^ iO + iP) ^ aY
	iQ = *(*int32)(unsafe.Add(a, uint32(t+int32(uint32(a0)>>(uint(y)%32))&i)))
	iR = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(a0)>>(uint(z)%32))&i)))
	iS = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(a0)>>(uint(A)%32))&i)))
	iT = *(*int32)(unsafe.Add(a, uint32(f+a0<<(uint(B)%32)&i)))
	a1 = hP ^ (iQ + iR ^ iS + iT) ^ aZ
	iU = *(*int32)(unsafe.Add(a, uint32(t+int32(uint32(a1)>>(uint(y)%32))&i)))
	iV = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(a1)>>(uint(z)%32))&i)))
	iW = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(a1)>>(uint(A)%32))&i)))
	iX = *(*int32)(unsafe.Add(a, uint32(f+a1<<(uint(B)%32)&i)))
	a2 = hO ^ (iU + iV ^ iW + iX) ^ a0
	iY = *(*int32)(unsafe.Add(a, uint32(t+int32(uint32(a2)>>(uint(y)%32))&i)))
	iZ = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(a2)>>(uint(z)%32))&i)))
	i0 = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(a2)>>(uint(A)%32))&i)))
	i1 = *(*int32)(unsafe.Add(a, uint32(f+a2<<(uint(B)%32)&i)))
	a3 = hN ^ (iY + iZ ^ i0 + i1) ^ a1
	i2 = *(*int32)(unsafe.Add(a, uint32(f+a3<<(uint(B)%32)&i)))
	i3 = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(a3)>>(uint(A)%32))&i)))
	i4 = *(*int32)(unsafe.Add(a, uint32(t+int32(uint32(a3)>>(uint(y)%32))&i)))
	i5 = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(a3)>>(uint(z)%32))&i)))
	i6 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	cR = t + bL
	i7 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	cS = i7 ^ a3
	*(*int32)(unsafe.Add(a, uint32(cR))) = cS
	cT = i6 ^ (i2 + (i3 ^ (i4 + i5))) ^ a2
	*(*int32)(unsafe.Add(a, uint32(cR+4))) = cT
	if uint32(bL) < 4084 {
		cO = cT
		cP = cS
		bL = bL + cQ
		goto A
	}
	if cI&1 == 0 {
		goto B
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	i9 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	cU = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	cV = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	L = b + 4116
	ca = 0
C:
	g--
	if g < 0 {
		g = base.StepsOut(m, g)
	}
	if 15 < uint32(ca) {
		goto D
	}
	ja = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(L))) = ja ^ i8
	cW = L + -12
	jb = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = jb ^ cV
	cX = L + -8
	jc = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = jc ^ cU
	cY = L + -4
	jd = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = jd ^ i9
	L = L + 16
	ca = ca + 4
	goto C
k:
	dJ = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	cz = 65536
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = dJ ^ bP<<15&(bW<<9)&(cz-(bF&65535|int32(uint32(bF)>>16)))&cz
	goto r
m:
	b1 = bE << 2
	cy = *(*int32)(unsafe.Add(a, uint32(O+8+bP&1<<2)))
	*(*int32)(unsafe.Add(a, uint32(b+4176+b1))) = cy
	dI = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b+4104+b1))) = cy ^ dI
	bE = bE + 1
	cp = P
	bW = bY
	bF = b0 ^ bZ | bF
	goto j
n:
	cw = P + 1
	goto o
p:
	cx = cu & 128
	goto q
t:
	kQ = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	dm = 8
	H = b + dm
	kR = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	kS = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	kT = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	kU = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	kV = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	kW = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	kX = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	kY = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	kZ = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	k0 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	k1 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	k2 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	k3 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	r = 2
	dn = R + bH&r<<(uint(r)%32)
	k4 = *(*int32)(unsafe.Add(a, uint32(dn)+4))
	k5 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	k6 = *(*int32)(unsafe.Add(a, uint32(dn)))
	k7 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	bm = k6 ^ k7 ^ b3
	I = 22
	k = 1020
	k8 = *(*int32)(unsafe.Add(a, uint32(H+int32(uint32(bm)>>(uint(I)%32))&k)))
	J = 14
	k9 = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(bm)>>(uint(J)%32))&k)))
	K = 6
	la = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(bm)>>(uint(K)%32))&k)))
	lb = *(*int32)(unsafe.Add(a, uint32(f+bm<<(uint(r)%32)&k)))
	bn = k4 ^ k5 ^ (k8 + k9 ^ la + lb) ^ b4
	lc = *(*int32)(unsafe.Add(a, uint32(H+int32(uint32(bn)>>(uint(I)%32))&k)))
	ld = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(bn)>>(uint(J)%32))&k)))
	le = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(bn)>>(uint(K)%32))&k)))
	lf = *(*int32)(unsafe.Add(a, uint32(f+bn<<(uint(r)%32)&k)))
	bo = k3 ^ (lc + ld ^ le + lf) ^ bm
	lg = *(*int32)(unsafe.Add(a, uint32(H+int32(uint32(bo)>>(uint(I)%32))&k)))
	lh = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(bo)>>(uint(J)%32))&k)))
	li = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(bo)>>(uint(K)%32))&k)))
	lj = *(*int32)(unsafe.Add(a, uint32(f+bo<<(uint(r)%32)&k)))
	bp = k2 ^ (lg + lh ^ li + lj) ^ bn
	lk = *(*int32)(unsafe.Add(a, uint32(H+int32(uint32(bp)>>(uint(I)%32))&k)))
	ll = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(bp)>>(uint(J)%32))&k)))
	lm = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(bp)>>(uint(K)%32))&k)))
	ln = *(*int32)(unsafe.Add(a, uint32(f+bp<<(uint(r)%32)&k)))
	bq = k1 ^ (lk + ll ^ lm + ln) ^ bo
	lo = *(*int32)(unsafe.Add(a, uint32(H+int32(uint32(bq)>>(uint(I)%32))&k)))
	lp = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(bq)>>(uint(J)%32))&k)))
	lq = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(bq)>>(uint(K)%32))&k)))
	lr = *(*int32)(unsafe.Add(a, uint32(f+bq<<(uint(r)%32)&k)))
	br = k0 ^ (lo + lp ^ lq + lr) ^ bp
	ls = *(*int32)(unsafe.Add(a, uint32(H+int32(uint32(br)>>(uint(I)%32))&k)))
	lt = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(br)>>(uint(J)%32))&k)))
	lu = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(br)>>(uint(K)%32))&k)))
	lv = *(*int32)(unsafe.Add(a, uint32(f+br<<(uint(r)%32)&k)))
	bs = kZ ^ (ls + lt ^ lu + lv) ^ bq
	lw = *(*int32)(unsafe.Add(a, uint32(H+int32(uint32(bs)>>(uint(I)%32))&k)))
	lx = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(bs)>>(uint(J)%32))&k)))
	ly = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(bs)>>(uint(K)%32))&k)))
	lz = *(*int32)(unsafe.Add(a, uint32(f+bs<<(uint(r)%32)&k)))
	bt = kY ^ (lw + lx ^ ly + lz) ^ br
	lA = *(*int32)(unsafe.Add(a, uint32(H+int32(uint32(bt)>>(uint(I)%32))&k)))
	lB = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(bt)>>(uint(J)%32))&k)))
	lC = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(bt)>>(uint(K)%32))&k)))
	lD = *(*int32)(unsafe.Add(a, uint32(f+bt<<(uint(r)%32)&k)))
	bu = kX ^ (lA + lB ^ lC + lD) ^ bs
	lE = *(*int32)(unsafe.Add(a, uint32(H+int32(uint32(bu)>>(uint(I)%32))&k)))
	lF = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(bu)>>(uint(J)%32))&k)))
	lG = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(bu)>>(uint(K)%32))&k)))
	lH = *(*int32)(unsafe.Add(a, uint32(f+bu<<(uint(r)%32)&k)))
	bv = kW ^ (lE + lF ^ lG + lH) ^ bt
	lI = *(*int32)(unsafe.Add(a, uint32(H+int32(uint32(bv)>>(uint(I)%32))&k)))
	lJ = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(bv)>>(uint(J)%32))&k)))
	lK = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(bv)>>(uint(K)%32))&k)))
	lL = *(*int32)(unsafe.Add(a, uint32(f+bv<<(uint(r)%32)&k)))
	bw = kV ^ (lI + lJ ^ lK + lL) ^ bu
	lM = *(*int32)(unsafe.Add(a, uint32(H+int32(uint32(bw)>>(uint(I)%32))&k)))
	lN = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(bw)>>(uint(J)%32))&k)))
	lO = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(bw)>>(uint(K)%32))&k)))
	lP = *(*int32)(unsafe.Add(a, uint32(f+bw<<(uint(r)%32)&k)))
	bx = kU ^ (lM + lN ^ lO + lP) ^ bv
	lQ = *(*int32)(unsafe.Add(a, uint32(H+int32(uint32(bx)>>(uint(I)%32))&k)))
	lR = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(bx)>>(uint(J)%32))&k)))
	lS = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(bx)>>(uint(K)%32))&k)))
	lT = *(*int32)(unsafe.Add(a, uint32(f+bx<<(uint(r)%32)&k)))
	by = kT ^ (lQ + lR ^ lS + lT) ^ bw
	lU = *(*int32)(unsafe.Add(a, uint32(H+int32(uint32(by)>>(uint(I)%32))&k)))
	lV = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(by)>>(uint(J)%32))&k)))
	lW = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(by)>>(uint(K)%32))&k)))
	lX = *(*int32)(unsafe.Add(a, uint32(f+by<<(uint(r)%32)&k)))
	bz = kS ^ (lU + lV ^ lW + lX) ^ bx
	lY = *(*int32)(unsafe.Add(a, uint32(H+int32(uint32(bz)>>(uint(I)%32))&k)))
	lZ = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(bz)>>(uint(J)%32))&k)))
	l5 = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(bz)>>(uint(K)%32))&k)))
	l6 = *(*int32)(unsafe.Add(a, uint32(f+bz<<(uint(r)%32)&k)))
	bA = kR ^ (lY + lZ ^ l5 + l6) ^ by
	l7 = *(*int32)(unsafe.Add(a, uint32(H+int32(uint32(bA)>>(uint(I)%32))&k)))
	l8 = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(bA)>>(uint(J)%32))&k)))
	l9 = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(bA)>>(uint(K)%32))&k)))
	ma = *(*int32)(unsafe.Add(a, uint32(f+bA<<(uint(r)%32)&k)))
	bB = kQ ^ (l7 + l8 ^ l9 + ma) ^ bz
	mb = *(*int32)(unsafe.Add(a, uint32(f+bB<<(uint(r)%32)&k)))
	mc = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(bB)>>(uint(K)%32))&k)))
	md = *(*int32)(unsafe.Add(a, uint32(H+int32(uint32(bB)>>(uint(I)%32))&k)))
	me = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(bB)>>(uint(J)%32))&k)))
	mf = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	mg = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	do = mg ^ bB
	*(*int32)(unsafe.Add(a, uint32(bI+-4))) = do
	dp = mf ^ (mb + (mc ^ (md + me))) ^ bA
	*(*int32)(unsafe.Add(a, uint32(bI))) = dp
	b3 = do
	b4 = dp
	bH = bH + r
	bI = bI + dm
	goto s
x:
	dk = Q + -76
	kM = *(*int32)(unsafe.Add(a, uint32(dk)))
	kN = *(*int32)(unsafe.Add(a, uint32(Q+-4)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = kM ^ kN
	dl = Q + -72
	kO = *(*int32)(unsafe.Add(a, uint32(dl)))
	kP = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = kO ^ kP
	Q = Q + 8
	b5 = b5 + 2
	goto w
B:
	cZ = cH + -1
	if cZ != 0 {
		cH = cZ
		goto v
	}
	jg = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	jh = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	ji = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	jj = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	jk = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	jl = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	jm = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	jn = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	jo = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	jp = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	jq = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	jr = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	js = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	jt = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	ju = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	jv = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	jw = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	jx = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	a4 = 0
E:
	g--
	if g < 0 {
		g = base.StepsOut(m, g)
	}
	if 5 < uint32(a4) {
		goto F
	}
	c0 = 2
	c1 = a4 << (uint(c0) % 32)
	jy = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[44])))
	c2 = (a4 | 1) << (uint(c0) % 32)
	jz = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[44])))
	c3 = jy
	c4 = -64
	c5 = jz
G:
	g--
	if g < 0 {
		g = base.StepsOut(m, g)
	}
	C = b + 8
	a5 = jx ^ c3
	D = 22
	j = 1020
	jA = *(*int32)(unsafe.Add(a, uint32(C+int32(uint32(a5)>>(uint(D)%32))&j)))
	E = 14
	jB = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(a5)>>(uint(E)%32))&j)))
	F = 6
	jC = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(a5)>>(uint(F)%32))&j)))
	G = 2
	jD = *(*int32)(unsafe.Add(a, uint32(f+a5<<(uint(G)%32)&j)))
	a6 = jw ^ c5 ^ (jA + jB ^ jC + jD)
	jE = *(*int32)(unsafe.Add(a, uint32(C+int32(uint32(a6)>>(uint(D)%32))&j)))
	jF = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(a6)>>(uint(E)%32))&j)))
	jG = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(a6)>>(uint(F)%32))&j)))
	jH = *(*int32)(unsafe.Add(a, uint32(f+a6<<(uint(G)%32)&j)))
	a7 = jv ^ (jE + jF ^ jG + jH) ^ a5
	jI = *(*int32)(unsafe.Add(a, uint32(C+int32(uint32(a7)>>(uint(D)%32))&j)))
	jJ = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(a7)>>(uint(E)%32))&j)))
	jK = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(a7)>>(uint(F)%32))&j)))
	jL = *(*int32)(unsafe.Add(a, uint32(f+a7<<(uint(G)%32)&j)))
	a8 = ju ^ (jI + jJ ^ jK + jL) ^ a6
	jM = *(*int32)(unsafe.Add(a, uint32(C+int32(uint32(a8)>>(uint(D)%32))&j)))
	jN = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(a8)>>(uint(E)%32))&j)))
	jO = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(a8)>>(uint(F)%32))&j)))
	jP = *(*int32)(unsafe.Add(a, uint32(f+a8<<(uint(G)%32)&j)))
	a9 = jt ^ (jM + jN ^ jO + jP) ^ a7
	jQ = *(*int32)(unsafe.Add(a, uint32(C+int32(uint32(a9)>>(uint(D)%32))&j)))
	jR = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(a9)>>(uint(E)%32))&j)))
	jS = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(a9)>>(uint(F)%32))&j)))
	jT = *(*int32)(unsafe.Add(a, uint32(f+a9<<(uint(G)%32)&j)))
	ba = js ^ (jQ + jR ^ jS + jT) ^ a8
	jU = *(*int32)(unsafe.Add(a, uint32(C+int32(uint32(ba)>>(uint(D)%32))&j)))
	jV = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(ba)>>(uint(E)%32))&j)))
	jW = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(ba)>>(uint(F)%32))&j)))
	jX = *(*int32)(unsafe.Add(a, uint32(f+ba<<(uint(G)%32)&j)))
	bb = jr ^ (jU + jV ^ jW + jX) ^ a9
	jY = *(*int32)(unsafe.Add(a, uint32(C+int32(uint32(bb)>>(uint(D)%32))&j)))
	jZ = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(bb)>>(uint(E)%32))&j)))
	j0 = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(bb)>>(uint(F)%32))&j)))
	j1 = *(*int32)(unsafe.Add(a, uint32(f+bb<<(uint(G)%32)&j)))
	bc = jq ^ (jY + jZ ^ j0 + j1) ^ ba
	j2 = *(*int32)(unsafe.Add(a, uint32(C+int32(uint32(bc)>>(uint(D)%32))&j)))
	j3 = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(bc)>>(uint(E)%32))&j)))
	j4 = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(bc)>>(uint(F)%32))&j)))
	j5 = *(*int32)(unsafe.Add(a, uint32(f+bc<<(uint(G)%32)&j)))
	bd = jp ^ (j2 + j3 ^ j4 + j5) ^ bb
	j6 = *(*int32)(unsafe.Add(a, uint32(C+int32(uint32(bd)>>(uint(D)%32))&j)))
	j7 = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(bd)>>(uint(E)%32))&j)))
	j8 = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(bd)>>(uint(F)%32))&j)))
	j9 = *(*int32)(unsafe.Add(a, uint32(f+bd<<(uint(G)%32)&j)))
	be = jo ^ (j6 + j7 ^ j8 + j9) ^ bc
	ka = *(*int32)(unsafe.Add(a, uint32(C+int32(uint32(be)>>(uint(D)%32))&j)))
	kb = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(be)>>(uint(E)%32))&j)))
	kc = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(be)>>(uint(F)%32))&j)))
	kd = *(*int32)(unsafe.Add(a, uint32(f+be<<(uint(G)%32)&j)))
	bf = jn ^ (ka + kb ^ kc + kd) ^ bd
	ke = *(*int32)(unsafe.Add(a, uint32(C+int32(uint32(bf)>>(uint(D)%32))&j)))
	kf = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(bf)>>(uint(E)%32))&j)))
	kg = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(bf)>>(uint(F)%32))&j)))
	kh = *(*int32)(unsafe.Add(a, uint32(f+bf<<(uint(G)%32)&j)))
	bg = jm ^ (ke + kf ^ kg + kh) ^ be
	ki = *(*int32)(unsafe.Add(a, uint32(C+int32(uint32(bg)>>(uint(D)%32))&j)))
	kj = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(bg)>>(uint(E)%32))&j)))
	kk = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(bg)>>(uint(F)%32))&j)))
	kl = *(*int32)(unsafe.Add(a, uint32(f+bg<<(uint(G)%32)&j)))
	bh = jl ^ (ki + kj ^ kk + kl) ^ bf
	km = *(*int32)(unsafe.Add(a, uint32(C+int32(uint32(bh)>>(uint(D)%32))&j)))
	kn = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(bh)>>(uint(E)%32))&j)))
	ko = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(bh)>>(uint(F)%32))&j)))
	kp = *(*int32)(unsafe.Add(a, uint32(f+bh<<(uint(G)%32)&j)))
	bi = jk ^ (km + kn ^ ko + kp) ^ bg
	kq = *(*int32)(unsafe.Add(a, uint32(C+int32(uint32(bi)>>(uint(D)%32))&j)))
	kr = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(bi)>>(uint(E)%32))&j)))
	ks = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(bi)>>(uint(F)%32))&j)))
	kt = *(*int32)(unsafe.Add(a, uint32(f+bi<<(uint(G)%32)&j)))
	bj = jj ^ (kq + kr ^ ks + kt) ^ bh
	ku = *(*int32)(unsafe.Add(a, uint32(C+int32(uint32(bj)>>(uint(D)%32))&j)))
	kv = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(bj)>>(uint(E)%32))&j)))
	kw = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(bj)>>(uint(F)%32))&j)))
	kx = *(*int32)(unsafe.Add(a, uint32(f+bj<<(uint(G)%32)&j)))
	bk = ji ^ (ku + kv ^ kw + kx) ^ bi
	ky = *(*int32)(unsafe.Add(a, uint32(C+int32(uint32(bk)>>(uint(D)%32))&j)))
	kz = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(bk)>>(uint(E)%32))&j)))
	kA = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(bk)>>(uint(F)%32))&j)))
	kB = *(*int32)(unsafe.Add(a, uint32(f+bk<<(uint(G)%32)&j)))
	c6 = jh ^ (ky + kz ^ kA + kB) ^ bj
	c7 = jg ^ bk
	c8 = c4 + 1
	if c8 != 0 {
		c3 = c7
		c4 = c8
		c5 = c6
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(R+c2))) = c6
	*(*int32)(unsafe.Add(a, uint32(R+c1))) = c7
	a4 = a4 + 2
	goto E
D:
	je = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = je ^ cV
	jf = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = jf ^ cU
	cI = 0
	goto y
F:
	kC = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = kC
	mh = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	*(*int64)(unsafe.Add(a, uint32(l2)+16)) = mh
	mi = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = mi
	mj = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = mj
	kD = int32(*(*int8)(unsafe.Add(a, uint32(l1)+28)))
	kE = int32(*(*uint8)(unsafe.Add(a, uint32(kD)+uint32(_consts[45]))))
	kF = int32(*(*uint8)(unsafe.Add(a, uint32(kE&48)+uint32(_consts[46]))))
	*(*uint8)(unsafe.Add(a, uint32(l2)+28)) = uint8(kF)
	bM = R
	c9 = 6
H:
	g--
	if g < 0 {
		g = base.StepsOut(m, g)
	}
	da = *(*int32)(unsafe.Add(a, uint32(bM)))
	db = 16711935
	*(*int32)(unsafe.Add(a, uint32(bM))) = base.I32_rotr(da&db, int32(8)) | base.I32_rotr(da, int32(24))&db
	dc = c9 + -1
	if dc != 0 {
		bM = bM + 4
		c9 = dc
		goto H
	}
	dd = 0
	cb = dd
	bN = dd
I:
	g--
	if g < 0 {
		g = base.StepsOut(m, g)
	}
	bl = l2 + cb
	cc = b + 8 + bN
	de = int32(*(*uint8)(unsafe.Add(a, uint32(cc)+uint32(_consts[18]))))
	df = 2
	kG = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(de)>>(uint(df)%32)))+uint32(_consts[46]))))
	*(*uint8)(unsafe.Add(a, uint32(bl+29))) = uint8(kG)
	dg = 4
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(cc)+uint32(_consts[19]))))
	kH = int32(*(*uint8)(unsafe.Add(a, uint32(de<<(uint(dg)%32)&48|int32(uint32(dh)>>(uint(dg)%32)))+uint32(_consts[46]))))
	*(*uint8)(unsafe.Add(a, uint32(bl+30))) = uint8(kH)
	di = dh << (uint(df) % 32) & 60
	if bN != 21 {
		dj = int32(*(*uint8)(unsafe.Add(a, uint32(cc)+uint32(_consts[20]))))
		kI = int32(*(*uint8)(unsafe.Add(a, uint32(dj&63)+uint32(_consts[46]))))
		*(*uint8)(unsafe.Add(a, uint32(bl+32))) = uint8(kI)
		kJ = int32(*(*uint8)(unsafe.Add(a, uint32(di+int32(uint32(dj)>>6))+uint32(_consts[46]))))
		*(*uint8)(unsafe.Add(a, uint32(bl+31))) = uint8(kJ)
		cb = cb + 4
		bN = bN + 3
		goto I
	}
	kK = int32(*(*uint8)(unsafe.Add(a, uint32(di)+uint32(_consts[46]))))
	*(*uint8)(unsafe.Add(a, uint32(bl+31))) = uint8(kK)
	kL = 0
	*(*uint8)(unsafe.Add(a, uint32(l2)+60)) = uint8(kL)
	bO = l2
	goto c
}
func Fn2260(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var gC, c, gD, bZ, gE, gF, D, V, c7, c8, v, c9, W, bb, gG, da int32
	var db, gH, gI, dc, gJ, gK, b0, gL, gM, bc, aN, at, gN, dd, de, gO int32
	var bd, df, dg, dh, w, au, di, X, gP, gQ, dj, gR, gS, b1, gT, gU int32
	var be, Y, av, dk, gV, gW, dl, dm, d, O, aw, b2, bf, b3, bg, b4 int32
	var dn, do, b5, dp, ax, aO, dq, dr, ds, gX, gY, aP, gZ, aQ, b6, bh int32
	var b7, g0, bi, Z, dt, N, b8, b9, ca, du, dv, bj, dw, dx, dy, dz int32
	var dA, cb, cc, aR, dB, cd, dC, bk, G, E, e, ce, cf, dD, dE, dF int32
	var dG, f, dH, bl, bm, B, g1, cg, g2, g3, ch, aS, ay, g4, bn, g5 int32
	var az, g6, g7, aA, g8, g9, ha, hb, L, hc, dI, dJ, aT, hd, he, hf int32
	var hg, aU, hh, hi, hj, hk, hl, hm, hn, ho, ci, aB, hp, hq, hr, dK int32
	var hs, ht, dL, hu, dM, hv, dN, cj, hw, hx, hy, ck, cl, cm, dO, dP int32
	var dQ, dR, dS, cn, hz, hA, dT, dU, aC, dV, x, dW, aa, bo, hB, dX int32
	var dY, hC, hD, dZ, hE, hF, co, hG, hH, bp, aV, h, q, d0, hI, n int32
	var d1, aW, hJ, hK, hL, hM, d2, hN, hO, hP, hQ, hR, hS, hT, cp, ab int32
	var aD, r, hU, hV, bq, ac, hW, br, aX, hX, hY, d3, d4, hZ, h0, d5 int32
	var d6, y, d7, ad, bs, h1, d8, d9, h2, h3, ea, h4, h5, cq, h6, h7 int32
	var bt, aY, ae, h8, h9, ia, cr, aZ, aE, eb, af, cs, ib, ct, ic, id int32
	var cu, cv, cw, ie, ec, ed, ig, ih, ii, ij, ik, il, im, in, io, ee int32
	var cx, ip, ef, cy, iq, ir, is, it, cz, bu, iu, cA, iv, eg, eh, iw int32
	var ix, iy, iz, iA, iB, iC, ei, z, ej, ag, bv, iD, ek, el, iE, iF int32
	var em, iG, iH, cB, iI, iJ, bw, a0, i, s, en, iK, o, eo, a1, iL int32
	var iM, iN, iO, ep, iP, iQ, eq, iR, er, iS, cC, R, iT, es, iU, iV int32
	var iW, cD, iX, et, iY, eu, iZ, i0, ev, ew, A, ex, ah, bx, i1, ey int32
	var ez, i2, i3, eA, i4, i5, cE, i6, i7, by, a2, j, t, eB, i8, p int32
	var eC, a3, i9, ja, jb, jc, eD, jd, je, bz, jf, H, l, ai, jg, eE int32
	var jh, eF, ji, eG, jj, jk, jl, eH, jm, eI, jn, jo, jp, jq, jr, js int32
	var eJ, jt, ju, eK, eL, jv, eM, jw, jx, jy, eN, eO, cF, jz, jA, jB int32
	var jC, cG, jD, jE, aj, eP, jF, S, jG, eQ, P, jH, jI, aF, jJ, cH int32
	var eR, jK, jL, eS, jM, jN, jO, jP, Q, J, u, aG, eT, eU, eV, jQ int32
	var jR, cI, jS, eW, eX, bA, bB, eY, eZ, jT, e0, cJ, e1, jU, e2, jV int32
	var e3, jW, jX, jY, jZ, cK, cL, e4, e5, e6, e7, e8, e9, j0, j1, bC int32
	var fa, fb, j2, j3, fc, T, j4, j5, fd, j6, bD, cM, fe, j7, ff, j8 int32
	var fg, aH, j9, ka, bE, kb, kc, cN, fh, aI, fi, kd, fj, cO, fk, ke int32
	var kf, cP, fl, kg, kh, fm, ki, kj, kk, bF, cQ, fn, kl, km, fo, cR int32
	var aJ, bG, kn, ko, fp, kp, fq, kq, kr, fr, ks, cS, kt, ku, kv, kw int32
	var kx, ky, kz, kA, kB, a4, cT, fs, kC, ft, kD, fu, aK, kE, kF, kG int32
	var fv, kH, kI, bH, kJ, kK, bI, bJ, kL, kM, fw, fx, kN, kO, kP, fy int32
	var bK, ak, kQ, fz, fA, bL, kR, aL, bM, kS, kT, fB, fC, kU, fD, fE int32
	var fF, kV, fG, fH, fI, fJ, kW, bN, U, C, k, bO, al, fK, fL, kX int32
	var fM, kY, kZ, k0, k1, cU, k2, fN, fO, am, an, bP, bQ, bR, fP, k3 int32
	var k4, k5, k6, fQ, k7, fR, k8, fS, fT, F, I, K, ao, bS, fU, k9 int32
	var a5, cV, la, fV, lb, lc, cW, bT, fW, cX, ld, fX, le, cY, fY, lf int32
	var ap, aq, ar, as, fZ, f0, f1, lg, f2, cZ, f3, f4, lh, li, a6, lj int32
	var lk, f5, ll, a7, c0, lm, f6, ln, lo, f7, lp, f8, lq, lr, f9, ls int32
	var lt, ga, lu, gb, lv, lw, lx, ly, gc, lz, bU, gd, lA, ge, gf, lB int32
	var lC, gg, lD, lE, gh, lF, lG, gi, lH, lI, lJ, lK, gj, lL, lM, gk int32
	var lN, bV, gl, lO, lP, lQ, lR, lS, lT, lU, lV, lW, lX, lY, lZ, gm int32
	var l7, l8, bW, l9, ma, bX, bY, mb, mc, gn, gp, c1, md, a8, me, mf int32
	var gq, mg, mh, mi, a9, mj, mk, gr, ml, gs, mm, mn, gt, mo, gu, mp int32
	var mq, mr, ms, mt, gv, c2, gw, mu, g, ba int32
	var c3, aM, c4, mv, gx, gy, c5, mw, gz, c6, gA, gB int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = gG, hn, hB, h1, iD, i1, jh, jH, jS, ku, kx, kA, k2, lP, lS, lV
	_ = mr
	gC = m.G0
	c = gC - 192
	m.G0 = c
	if l1 != 0 {
		d = l1
		O = l3
		aw = l4
		goto ag
	}
	gD = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	bZ = Fn1994(m, gD, 88)
	a = m.M
	b = m.StepsLeft
	gE = m.ExcPending
	if gE != 0 {
		goto a
	}
	if bZ == 0 {
		goto ah
	}
	gF = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(bZ)+84)) = gF
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l3
	D = l3 + l4
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = D
	V = l3
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(D) <= uint32(V) {
		goto K
	}
	c7 = int32(*(*int8)(unsafe.Add(a, uint32(V))))
	if 32 < c7 {
		goto K
	}
	if -1 < c7 {
		goto aY
	}
	c8 = c + 32
	v = *(*int32)(unsafe.Add(a, uint32(c8)))
	c9 = int32(*(*int8)(unsafe.Add(a, uint32(v))))
	W = c9 & 255
	if c9 < 0 {
		goto aZ
	}
	bb = 1
	gG = base.B2i32(D-v < bb)
	if D-v < bb {
		goto a0
	}
	da = v + bb
a1:
	if D-v < bb {
		goto a2
	}
	db = W
a3:
	aN = da
	at = db
s:
	*(*int32)(unsafe.Add(a, uint32(c8))) = aN
	if uint32(at) < 32 {
		goto a4
	}
	if at != 2097151 {
		goto a5
	}
a4:
	gN = *(*int32)(unsafe.Add(a, uint32(c)+32))
	V = gN
	goto ai
n:
	m.G0 = c + 192
	m.StepsLeft = b
	return ba
ah:
	ba = 2
	goto n
ag:
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	b2 = O + aw
	bf = O
a6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b3 = bf + 4
	if uint32(b2) < uint32(b3) {
		b5 = bf
		goto a7
	}
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	b4 = -16843009
	dn = (bg ^ -1) & (bg ^ 168430090 + b4 | (bg ^ 218959117 + b4) | (bg ^ 151587081 + b4)) & -2139062144
	if dn == 0 {
		bf = b3
		goto a6
	}
	do = 16843009
	b5 = b3 + int32(uint32((dn+-1)&do*do)>>24) + -5
a7:
	dp = 1
	ax = b5
	aO = b5 - O
a8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(ax) < uint32(b2) {
		goto a9
	}
	N = O
	b8 = aw
	b9 = dp
	ca = O
aj:
	du = 27
	if uint32(l6+-25) < 2 {
		goto ba
	}
	dv = l6
bb:
	if uint32(l6) < 3 {
		goto bc
	}
	bj = dv
bd:
	if uint32(bj) < 43 {
		goto be
	}
	g = 9
c:
	if b9 != 0 {
		ba = g
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = ca
	ba = g
	goto n
a:
	m.StepsLeft = b
	return 0
K:
	if V == l3 {
		goto L
	}
	m.StepsLeft = b - 1
	de = Fn2262(m, l0, l3, 19)
	a = m.M
	b = m.StepsLeft
	gO = m.ExcPending
	if gO != 0 {
		goto a
	}
	if de != 0 {
		ba = de
		goto n
	}
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bd = *(*int32)(unsafe.Add(a, uint32(c)+160))
	df = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if uint32(bd) <= uint32(df) {
		goto bf
	}
	dg = c + 160
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	w = dh + -1
	au = 1
bg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(w+1) <= uint32(df) {
		goto bh
	}
	di = int32(*(*int8)(unsafe.Add(a, uint32(w))))
	X = di & 255
	if -1 < di {
		Y = X
		av = w
		goto o
	}
	if X&224 != 192 {
		goto bi
	}
	if au < 2 {
		be = w
		goto t
	}
	gP = int32(*(*uint8)(unsafe.Add(a, uint32(w+1))))
	Y = X<<6&1984 | gP&127
	av = w
o:
	*(*int32)(unsafe.Add(a, uint32(dg))) = av
	if uint32(Y) < 33 {
		goto L
	}
	if Y == 2097151 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = bd
bf:
	if bd == D {
		dl = D
		goto bj
	}
	m.StepsLeft = b - 1
	dk = Fn2262(m, l0, bd, 19)
	a = m.M
	b = m.StepsLeft
	gV = m.ExcPending
	if gV != 0 {
		goto a
	}
	if dk != 0 {
		ba = dk
		goto n
	}
	gW = *(*int32)(unsafe.Add(a, uint32(c)+160))
	dl = gW
bj:
	dm = *(*int32)(unsafe.Add(a, uint32(c)+32))
	d = bZ
	O = dm
	aw = dl - dm
	goto ag
a5:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = V
	goto K
aY:
	dd = V + 1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = dd
	V = dd
	goto ai
aZ:
	if W&224 != 192 {
		goto bk
	}
	if D-v < 2 {
		bc = D
		goto u
	}
	gH = int32(*(*uint8)(unsafe.Add(a, uint32(v)+1)))
	aN = v + 2
	at = W<<6&1984 | gH&127
	goto s
a0:
	da = D
	goto a1
a2:
	db = 2097151
	goto a3
u:
	aN = bc
	at = 2097151
	goto s
bk:
	if W&240 != 224 {
		goto bl
	}
	if D-v < 3 {
		bc = D
		goto u
	}
	gI = int32(*(*uint8)(unsafe.Add(a, uint32(v)+1)))
	dc = 127
	gJ = int32(*(*uint8)(unsafe.Add(a, uint32(v)+2)))
	aN = v + 3
	at = gI&dc<<6 | W<<12&61440 | gJ&dc
	goto s
bl:
	if W&248 != 240 {
		goto bm
	}
	if D-v < 4 {
		bc = D
		goto u
	}
	gK = int32(*(*uint8)(unsafe.Add(a, uint32(v)+1)))
	b0 = 127
	gL = int32(*(*uint8)(unsafe.Add(a, uint32(v)+2)))
	gM = int32(*(*uint8)(unsafe.Add(a, uint32(v)+3)))
	aN = v + 4
	at = gK&b0<<12 | W<<18&1835008 | gL&b0<<6 | gM&b0
	goto s
bm:
	bc = v + 1
	goto u
t:
	Y = 2097151
	av = be
	goto o
bh:
	be = w + 1
	goto t
bn:
	Y = 2097151
	av = dh + -4
	goto o
bi:
	if X&240 != 224 {
		goto bo
	}
	if au < 3 {
		be = w
		goto t
	}
	gQ = int32(*(*uint8)(unsafe.Add(a, uint32(w+1))))
	dj = 127
	gR = int32(*(*uint8)(unsafe.Add(a, uint32(w+2))))
	Y = gQ&dj<<6 | X<<12&61440 | gR&dj
	av = w
	goto o
bo:
	if X&248 != 240 {
		goto bp
	}
	if au < 4 {
		be = w
		goto t
	}
	gS = int32(*(*uint8)(unsafe.Add(a, uint32(w+1))))
	b1 = 127
	gT = int32(*(*uint8)(unsafe.Add(a, uint32(w+2))))
	gU = int32(*(*uint8)(unsafe.Add(a, uint32(w+3))))
	Y = gS&b1<<12 | X<<18&1835008 | gT&b1<<6 | gU&b1
	av = w
	goto o
bp:
	if base.B2i32(3 < au) == 0 {
		w = w + -1
		au = au + 1
		goto bg
	}
	goto bn
bq:
	ds = 0
	m.StepsLeft = b - 1
	gX = Fn2262(m, l0, ax, 19)
	a = m.M
	b = m.StepsLeft
	gY = m.ExcPending
	if gY != 0 {
		goto a
	}
	if gX != 0 {
		bi = aw
		Z = ds
		goto M
	}
	m.StepsLeft = b - 1
	aP = Fn1958(m, aw+1)
	a = m.M
	b = m.StepsLeft
	gZ = m.ExcPending
	if gZ != 0 {
		goto a
	}
	if aP == 0 {
		bi = aw
		Z = ds
		goto M
	}
	if aO == 0 {
		goto br
	}
	base.MemoryCopy(m, aP, O, aO)
br:
	aQ = aP + aO
	b6 = ax
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bh = b6 + 1
	if uint32(b2) <= uint32(bh) {
		goto bs
	}
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(bh))))
	if 13 < uint32(b7) {
		goto bt
	}
	if int32(1)<<(uint(b7)%32)&9728 != 0 {
		b6 = bh
		goto ak
	}
bt:
	*(*uint8)(unsafe.Add(a, uint32(aQ))) = uint8(b7)
	aQ = aQ + 1
	b6 = bh
	goto ak
a9:
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	if 13 < uint32(dq) {
		goto bu
	}
	if int32(1)<<(uint(dq)%32)&9728 != 0 {
		goto bq
	}
bu:
	dr = 1
	ax = ax + dr
	aO = aO + dr
	goto a8
M:
	if Z == O {
		N = O
		b8 = bi
		b9 = dp
		ca = Z
		goto aj
	}
	dt = 0
	if Z == dt {
		goto ah
	}
	N = Z
	b8 = bi
	b9 = dt
	ca = Z
	goto aj
bs:
	g0 = 0
	*(*uint8)(unsafe.Add(a, uint32(aQ))) = uint8(g0)
	bi = aQ - aP
	Z = aP
	goto M
be:
	if l5 != 0 {
		goto bv
	}
	dw = 1
bw:
	dx = 40
	dy = l2 + dx
	dz = 32
	dA = l2 + dz
	cb = d + dx
	cc = d + dz
	aR = d + 76
	dB = 68
	cd = l2 + dB
	dC = 12
	bk = l2 + dC
	G = d + dC
	E = d + dB
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = N
	e = N + b8
	ce = c + 160
	cf = c + 164
	dD = dw
	dE = bj
	dF = 10104672 + bj*24
	dG = 10109984
bx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f = dD
	dH = 0
	bl = dE
	bm = dF
	B = dG
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	switch f + -1 {
	case 0:
		goto by
	case 1:
		goto bz
	case 2:
		goto bA
	case 3:
		goto bB
	case 4:
		goto bC
	case 5:
		goto bD
	case 6:
		goto bE
	case 7:
		goto bF
	case 8:
		goto bG
	case 9:
		goto bH
	case 10, 11:
		goto bI
	case 12:
		goto bJ
	case 13:
		goto bK
	case 14:
		goto bL
	case 15:
		goto bM
	case 16:
		goto bN
	case 17:
		goto bO
	case 18:
		goto bP
	case 19:
		goto bQ
	case 20:
		goto bR
	default:
	}
al:
	g = 1
	goto c
ba:
	dv = du
	goto bb
bc:
	bj = du
	goto bd
bv:
	dw = l5
	goto bw
bS:
	g = 12
	goto c
i:
	goto bS
am:
	if l5 == 0 {
		f = 3
		goto b
	}
	goto i
h:
	g = 2
	goto c
g:
	g = 0
	goto c
bA:
	if l2 != 0 {
		goto bT
	}
	mh = *(*int32)(unsafe.Add(a, uint32(c)+12))
	c2 = mh
an:
	m.StepsLeft = b - 1
	gw = Fn2262(m, l0, c2, 21)
	a = m.M
	b = m.StepsLeft
	mu = m.ExcPending
	if mu != 0 {
		goto a
	}
	if gw != 0 {
		g = gw
		goto c
	}
	goto i
bB:
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if e-a8 < 2 {
		goto N
	}
	me = int32(*(*uint8)(unsafe.Add(a, uint32(a8))))
	if me != 47 {
		goto N
	}
	mf = int32(*(*uint8)(unsafe.Add(a, uint32(a8)+1)))
	if mf != 47 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = a8 + 2
	f = 9
	goto b
bC:
	gp = 18
	c1 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(e) <= uint32(c1) {
		f = gp
		goto b
	}
	md = int32(*(*uint8)(unsafe.Add(a, uint32(c1))))
	if md != 47 {
		f = gp
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c1 + 1
	f = 10
	goto b
bD:
	ly = *(*int32)(unsafe.Add(a, uint32(d)+84))
	m.StepsLeft = b - 1
	gc = Fn2281(m, l2, d, ly)
	a = m.M
	b = m.StepsLeft
	lz = m.ExcPending
	if lz != 0 {
		goto a
	}
	if gc != 0 {
		g = gc
		goto c
	}
	bU = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if e-bU < 1 {
		goto O
	}
	gd = int32(*(*uint8)(unsafe.Add(a, uint32(bU))))
	if gd != 47 {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bU + 1
	f = 7
	goto b
bE:
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if e-a7 < 1 {
		goto P
	}
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(a7))))
	lm = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if lm == 1 {
		goto bV
	}
	if c0 == 47 {
		f7 = a7
		goto bW
	}
	if c0 != 92 {
		goto P
	}
	m.StepsLeft = b - 1
	f6 = Fn2262(m, l0, a7, 22)
	a = m.M
	b = m.StepsLeft
	ln = m.ExcPending
	if ln != 0 {
		goto a
	}
	if f6 != 0 {
		g = f6
		goto c
	}
	lo = *(*int32)(unsafe.Add(a, uint32(c)+12))
	f7 = lo
bW:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f7 + 1
	f = 9
	goto b
bF:
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if e-a6 < 2 {
		goto Q
	}
	lj = int32(*(*uint8)(unsafe.Add(a, uint32(a6))))
	if lj != 47 {
		goto Q
	}
	lk = int32(*(*uint8)(unsafe.Add(a, uint32(a6)+1)))
	if lk != 47 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = a6 + 2
	f = 9
	goto b
bG:
	f2 = 10
	cZ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(e) <= uint32(cZ) {
		f = f2
		goto b
	}
	f3 = int32(*(*uint8)(unsafe.Add(a, uint32(cZ))))
	if f3 == 92 {
		goto bX
	}
	if f3 != 47 {
		f = f2
		goto b
	}
bX:
	m.StepsLeft = b - 1
	f4 = Fn2262(m, l0, cZ, 20)
	a = m.M
	b = m.StepsLeft
	lh = m.ExcPending
	if lh != 0 {
		goto a
	}
	if f4 != 0 {
		g = f4
		goto c
	}
	li = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = li + 1
	f = 9
	goto b
bH:
	fS = 0
	fT = *(*int32)(unsafe.Add(a, uint32(c)+12))
	F = fS
	I = fT
	K = fT
	ao = fS
bY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(e) <= uint32(K) {
		goto v
	}
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if bS == 92 {
		goto bZ
	}
	switch bS + -58 {
	case 0:
		goto b0
	case 1, 2, 3, 4:
		ap = F
		aq = I
		ar = K
		as = ao
		goto j
	case 5:
		goto v
	case 6:
		goto b1
	default:
	}
	if bS == 35 {
		goto v
	}
	if bS != 47 {
		ap = F
		aq = I
		ar = K
		as = ao
		goto j
	}
v:
	if ao&1 == 0 {
		f0 = I
		goto b2
	}
	if K == I {
		goto ao
	}
	if K+-1 == I {
		goto ao
	}
	f0 = I + 1
b2:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f0
	f = 11
	goto b
R:
	m.StepsLeft = b - 1
	fR = Fn2262(m, l0, U, 24)
	a = m.M
	b = m.StepsLeft
	k8 = m.ExcPending
	if k8 != 0 {
		goto a
	}
	if fR != 0 {
		g = fR
		goto c
	}
	goto i
bI:
	bN = *(*int32)(unsafe.Add(a, uint32(d)+8))
	U = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if l5 == 0 {
		goto ap
	}
	if bN != 7 {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = U + -1
	f = 16
	goto b
l:
	if l5 == 0 {
		f = 17
		goto b
	}
	goto g
bJ:
	fy = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bK = 0
b3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ak = fy + bK
	kQ = base.B2i32(uint32(e) <= uint32(ak))
	if kQ == 0 {
		goto b4
	}
	bL = 0
b5:
	if bL == 35 {
		goto w
	}
	if uint32(e) <= uint32(ak) {
		goto w
	}
	if bL&239 == 47 {
		goto w
	}
	if l5 != 0 {
		goto w
	}
	kR = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if base.B2i32(bL == 92)&base.B2i32(kR != 1) == 0 {
		goto b6
	}
w:
	if bK == 0 {
		goto b7
	}
	aL = 0
	bM = fy
b8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(ak) <= uint32(bM) {
		goto b9
	}
	kS = int32(*(*uint8)(unsafe.Add(a, uint32(bM))))
	kT = int32(*(*uint8)(unsafe.Add(a, uint32(kS)+uint32(_consts[47]))))
	fB = aL*10 + kT
	if uint32(fB) < 65536 {
		aL = fB
		bM = bM + 1
		goto b8
	}
	m.StepsLeft = b - 1
	fC = Fn2262(m, l0, ak, 25)
	a = m.M
	b = m.StepsLeft
	kU = m.ExcPending
	if kU != 0 {
		goto a
	}
	if fC != 0 {
		g = fC
		goto c
	}
	goto i
bK:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 7
	kh = *(*int32)(unsafe.Add(a, uint32(d)+84))
	m.StepsLeft = b - 1
	fm = Fn2278(m, 10110096, d, kh)
	a = m.M
	b = m.StepsLeft
	ki = m.ExcPending
	if ki != 0 {
		goto a
	}
	if fm != 0 {
		g = fm
		goto c
	}
	kj = *(*int32)(unsafe.Add(a, uint32(d)+84))
	m.StepsLeft = b - 1
	Fn2272(m, G, kj)
	a = m.M
	b = m.StepsLeft
	kk = m.ExcPending
	if kk != 0 {
		goto a
	}
	bF = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(e) <= uint32(bF) {
		cR = 0
		goto aq
	}
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(bF))))
	if cQ == 47 {
		fo = bF
		goto ca
	}
	if cQ != 92 {
		cR = cQ
		goto aq
	}
	m.StepsLeft = b - 1
	fn = Fn2262(m, l0, bF, 22)
	a = m.M
	b = m.StepsLeft
	kl = m.ExcPending
	if kl != 0 {
		goto a
	}
	if fn != 0 {
		g = fn
		goto c
	}
	km = *(*int32)(unsafe.Add(a, uint32(c)+12))
	fo = km
ca:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = fo + 1
	f = 15
	B = 10110096
	goto b
bL:
	bC = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(e) <= uint32(bC) {
		goto ar
	}
	fa = int32(*(*uint8)(unsafe.Add(a, uint32(bC))))
	if fa == 47 {
		fc = bC
		goto cb
	}
	if fa != 92 {
		goto ar
	}
	m.StepsLeft = b - 1
	fb = Fn2262(m, l0, bC, 22)
	a = m.M
	b = m.StepsLeft
	j2 = m.ExcPending
	if j2 != 0 {
		goto a
	}
	if fb != 0 {
		g = fb
		goto c
	}
	j3 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	fc = j3
cb:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = fc + 1
	f = 16
	goto b
bM:
	jP = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	J = base.B2i32(jP == 1)
	u = Q
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(e) <= uint32(u) {
		goto p
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	switch aG + -35 {
	case 0:
		goto p
	case 1:
		goto as
	case 2:
		goto cc
	default:
	}
	switch aG + -88 {
	case 0:
		goto at
	case 1, 2, 3:
		goto as
	case 4:
		goto p
	default:
	}
	if aG == 120 {
		goto at
	}
	if aG == 47 {
		goto p
	}
	if aG == 63 {
		goto p
	}
as:
	eT = u + 1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = eT
	if base.I32_extend8_s(aG) < 0 {
		goto cd
	}
	eU = J
ce:
	J = eU
	u = eT
	goto S
bN:
	P = *(*int32)(unsafe.Add(a, uint32(c)+12))
	jH = base.B2i32(uint32(e) <= uint32(P))
	if uint32(e) <= uint32(P) {
		aF = 0
		goto cf
	}
	jI = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	aF = jI
cf:
	jJ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if jJ == 1 {
		goto cg
	}
	cH = 18
	if aF == 47 {
		goto ch
	}
	if aF != 92 {
		f = cH
		goto b
	}
	m.StepsLeft = b - 1
	eR = Fn2262(m, l0, P, 22)
	a = m.M
	b = m.StepsLeft
	jK = m.ExcPending
	if jK != 0 {
		goto a
	}
	if eR != 0 {
		g = eR
		goto c
	}
	jL = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = jL + 1
	f = cH
	goto b
bO:
	bz = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = bz
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = bz
	*(*int32)(unsafe.Add(a, uint32(c)+188)) = bz
	jf = *(*int32)(unsafe.Add(a, uint32(d)+60))
	H = jf
	l = bz
ci:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(e) <= uint32(l) {
		goto au
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	jg = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+uint32(_consts[48]))))
	if jg == 0 {
		S = H
		goto k
	}
	if ai == 37 {
		goto cj
	}
	if ai != 47 {
		goto ck
	}
	eE = 1
	*(*int32)(unsafe.Add(a, uint32(c)+188)) = l + eE
	S = H + eE
k:
	jG = *(*int32)(unsafe.Add(a, uint32(c)+32))
	eQ = jG + 1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = eQ
	H = S
	l = eQ
	goto ci
bP:
	iS = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+64)) = uint8(iS)
	cC = *(*int32)(unsafe.Add(a, uint32(c)+12))
	R = cC
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(R) < uint32(e) {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	iT = *(*int32)(unsafe.Add(a, uint32(d)+84))
	m.StepsLeft = b - 1
	es = Fn2266(m, cC, R, c+16, iT, 1)
	a = m.M
	b = m.StepsLeft
	iU = m.ExcPending
	if iU != 0 {
		goto a
	}
	if es != 0 {
		g = es
		goto c
	}
	m.StepsLeft = b - 1
	iV = Fn2267(m, d, c+16)
	a = m.M
	b = m.StepsLeft
	iW = m.ExcPending
	if iW != 0 {
		goto a
	}
	g = iV
	goto c
bQ:
	if bl != 27 {
		goto cm
	}
	cp = 27
	ab = bm
av:
	aD = *(*int32)(unsafe.Add(a, uint32(c)+12))
	r = aD
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(e) <= uint32(r) {
		goto cn
	}
	if l5 != 0 {
		goto aw
	}
	hU = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if hU != 35 {
		goto aw
	}
cn:
	hV = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if hV == 1 {
		goto co
	}
	bq = 8
cp:
	ac = *(*int32)(unsafe.Add(a, uint32(d)+84))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = c + 32
	hW = *(*int32)(unsafe.Add(a, uint32(ab)))
	if hW == 27 {
		goto cq
	}
	c3 = 0
	*(*int64)(unsafe.Add(a, uint32(cf)+16)) = c3
	*(*int64)(unsafe.Add(a, uint32(cf)+8)) = c3
	*(*int64)(unsafe.Add(a, uint32(cf))) = c3
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = ab
	br = r - aD
	aX = aD
cr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(r) <= uint32(aX) {
		goto cs
	}
	hX = int32(*(*uint8)(unsafe.Add(a, uint32(aX))))
	hY = int32(*(*uint8)(unsafe.Add(a, uint32(hX)+uint32(_consts[49]))))
	if bq&hY != 0 {
		goto ct
	}
	d3 = br
cu:
	br = d3
	aX = aX + 1
	goto cr
bR:
	dU = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aC = dU
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(e) <= uint32(aC) {
		goto cv
	}
	dV = c + 12
	x = *(*int32)(unsafe.Add(a, uint32(dV)))
	dW = int32(*(*int8)(unsafe.Add(a, uint32(x))))
	aa = dW & 255
	if dW < 0 {
		goto cw
	}
	bo = 1
	hB = base.B2i32(e-x < bo)
	if e-x < bo {
		goto cx
	}
	dX = x + bo
cy:
	if e-x < bo {
		goto cz
	}
	dY = aa
cA:
	aV = dX
	h = dY
x:
	*(*int32)(unsafe.Add(a, uint32(dV))) = aV
	if 2096991 < uint32(h+-160) {
		goto cB
	}
	q = 0
	if 1114111 < uint32(h) {
		n = q
		goto d
	}
	if h&2095104 == 55296 {
		n = q
		goto d
	}
	if uint32(h+-64976) < 32 {
		n = q
		goto d
	}
	if uint32(h+-65534) < 2 {
		n = q
		goto d
	}
	if uint32(h+-131070) < 2 {
		n = q
		goto d
	}
	if uint32(h+-196606) < 2 {
		n = q
		goto d
	}
	if uint32(h+-262142) < 2 {
		n = q
		goto d
	}
	if uint32(h+-327678) < 2 {
		n = q
		goto d
	}
	if uint32(h+-393214) < 2 {
		n = q
		goto d
	}
	if uint32(h+-458750) < 2 {
		n = q
		goto d
	}
	if uint32(h+-524286) < 2 {
		n = q
		goto d
	}
	if uint32(h+-589822) < 2 {
		n = q
		goto d
	}
	if uint32(h+-655358) < 2 {
		n = q
		goto d
	}
	if uint32(h+-720894) < 2 {
		n = q
		goto d
	}
	if uint32(h+-786430) < 2 {
		n = q
		goto d
	}
	if uint32(h+-851966) < 2 {
		n = q
		goto d
	}
	if uint32(h+-917502) < 2 {
		n = q
		goto d
	}
	if uint32(h+-983038) < 2 {
		n = q
		goto d
	}
	if uint32(h+-1048574) < 2 {
		n = q
		goto d
	}
	if uint32(h+-1114110) < 2 {
		n = q
		goto d
	}
	d1 = 1
cC:
	if h == 37 {
		goto cD
	}
	if d1 == 0 {
		goto W
	}
cD:
	aW = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if h != 37 {
		aC = aW
		goto V
	}
	if e-aW < 2 {
		goto W
	}
	hJ = int32(*(*uint8)(unsafe.Add(a, uint32(aW))))
	hK = int32(*(*uint8)(unsafe.Add(a, uint32(hJ)+uint32(_consts[50]))))
	if hK == 255 {
		goto W
	}
	hL = int32(*(*uint8)(unsafe.Add(a, uint32(aW)+1)))
	hM = int32(*(*uint8)(unsafe.Add(a, uint32(hL)+uint32(_consts[50]))))
	if hM != 255 {
		aC = aW
		goto V
	}
W:
	m.StepsLeft = b - 1
	d2 = Fn2262(m, l0, aC, 19)
	a = m.M
	b = m.StepsLeft
	hN = m.ExcPending
	if hN != 0 {
		goto a
	}
	if d2 != 0 {
		g = d2
		goto c
	}
	hO = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aC = hO
	goto V
ax:
	aS = 1 - N + ch
	ay = ch + 1
cE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ay
	g4 = base.B2i32(uint32(e) <= uint32(ay))
	if uint32(e) <= uint32(ay) {
		goto cF
	}
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	g5 = *(*int32)(unsafe.Add(a, uint32(bn<<2)+uint32(_consts[51])))
	if g5 != 255 {
		goto X
	}
	if uint32(bn+-45) < 2 {
		goto X
	}
	if bn == 43 {
		goto X
	}
	if bn == 58 {
		goto ay
	}
cF:
	if l5 != 0 {
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = N
	f = 3
	goto b
by:
	cg = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(e) <= uint32(cg) {
		goto am
	}
	g2 = int32(*(*uint8)(unsafe.Add(a, uint32(cg))))
	g3 = *(*int32)(unsafe.Add(a, uint32(g2<<2)+uint32(_consts[52])))
	if g3 == 255 {
		goto am
	}
	ch = cg
	goto ax
bz:
	g1 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ch = g1
	goto ax
X:
	dT = 1
	aS = aS + dT
	ay = ay + dT
	goto cE
ay:
	az = 0
cH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if az != 96 {
		goto cI
	}
	L = 10110000
cJ:
	if l5 != 0 {
		goto cK
	}
	hc = *(*int32)(unsafe.Add(a, uint32(L)+12))
	aU = hc
az:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aU
	hh = *(*int32)(unsafe.Add(a, uint32(d)+84))
	hi = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	hj = Fn2263(m, d, hh, hi-N)
	a = m.M
	b = m.StepsLeft
	hk = m.ExcPending
	if hk != 0 {
		goto a
	}
	if hj != 0 {
		goto h
	}
	hl = *(*int32)(unsafe.Add(a, uint32(d)+84))
	hm = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	hn = Fn2253(m, d, hl, N, hm-N)
	a = m.M
	b = m.StepsLeft
	ho = m.ExcPending
	if ho != 0 {
		goto a
	}
	ci = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aB = ci + 1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aB
	if l5 == 0 {
		goto cL
	}
	hp = int32(*(*uint8)(unsafe.Add(a, uint32(d)+50)))
	if hp != 1 {
		goto g
	}
	hq = int32(*(*uint16)(unsafe.Add(a, uint32(d)+48)))
	hr = int32(*(*uint16)(unsafe.Add(a, uint32(L)+8)))
	if hq != hr {
		goto g
	}
	dK = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+50)) = uint8(dK)
	*(*uint16)(unsafe.Add(a, uint32(d)+48)) = uint16(dK)
	goto g
cG:
	if l5 != 1 {
		goto i
	}
	if g4 == 0 {
		goto i
	}
	goto ay
cI:
	g6 = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[53])))
	if g6 != aS {
		goto cM
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[54])))
	aA = 0
cN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aS == aA {
		goto cO
	}
	g8 = int32(*(*uint8)(unsafe.Add(a, uint32(g7+aA))))
	g9 = int32(*(*uint8)(unsafe.Add(a, uint32(g8)+uint32(_consts[55]))))
	ha = int32(*(*uint8)(unsafe.Add(a, uint32(N+aA))))
	hb = int32(*(*uint8)(unsafe.Add(a, uint32(ha)+uint32(_consts[55]))))
	if g9 == hb {
		aA = aA + 1
		goto cN
	}
cO:
	if uint32(aS) <= uint32(aA) {
		L = az + 10110016
		goto cJ
	}
cM:
	az = az + 16
	goto cH
cK:
	dI = *(*int32)(unsafe.Add(a, uint32(d)+8))
	dJ = 1
	aT = *(*int32)(unsafe.Add(a, uint32(L)+12))
	if base.B2i32(dI != dJ) != base.B2i32(aT != dJ) {
		goto g
	}
	hd = int32(*(*uint8)(unsafe.Add(a, uint32(d)+50)))
	if hd != 0 {
		goto aA
	}
	he = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if he != 0 {
		goto aA
	}
	if aT != 7 {
		goto aB
	}
	hf = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if hf != 0 {
		goto g
	}
aB:
	if dI != 7 {
		aU = aT
		goto az
	}
	hg = *(*int32)(unsafe.Add(a, uint32(G)))
	if hg == 5 {
		goto g
	}
	aU = aT
	goto az
aA:
	if aT == 7 {
		goto g
	}
	goto aB
cL:
	if aU == 1 {
		goto cP
	}
	if aU != 7 {
		goto cQ
	}
	if e-aB < 2 {
		goto aC
	}
	hs = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	if hs != 47 {
		goto aC
	}
	ht = int32(*(*uint8)(unsafe.Add(a, uint32(ci)+2)))
	if ht == 47 {
		f = 14
		B = L
		goto b
	}
aC:
	m.StepsLeft = b - 1
	dL = Fn2262(m, l0, aB, 20)
	a = m.M
	b = m.StepsLeft
	hu = m.ExcPending
	if hu != 0 {
		goto a
	}
	if dL == 0 {
		f = 14
		B = L
		goto b
	}
	g = dL
	goto c
cP:
	if uint32(e) <= uint32(aB) {
		goto aD
	}
	hz = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	if hz != 47 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ci + 2
	f = 5
	B = L
	goto b
cQ:
	if l2 == 0 {
		goto Y
	}
	dM = *(*int32)(unsafe.Add(a, uint32(d)+8))
	hv = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if dM != hv {
		goto Y
	}
	dN = 4
	if dM != 1 {
		f = dN
		B = L
		goto b
	}
	cj = *(*int32)(unsafe.Add(a, uint32(d)+4))
	hw = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if cj != hw {
		goto Y
	}
	hx = *(*int32)(unsafe.Add(a, uint32(d)))
	hy = *(*int32)(unsafe.Add(a, uint32(l2)))
	ck = 0
	if cj == ck {
		cn = ck
		goto aE
	}
	cl = hx
	cm = hy
	dO = cj
cR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(cl))))
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(cm))))
	if dP != dQ {
		goto cS
	}
	dR = 1
	dS = dO + -1
	if dS != 0 {
		cl = cl + dR
		cm = cm + dR
		dO = dS
		goto cR
	}
	cn = ck
aE:
	if cn == 0 {
		f = dN
		B = L
		goto b
	}
Y:
	f = 8
	B = L
	goto b
cS:
	cn = dP - dQ
	goto aE
aD:
	m.StepsLeft = b - 1
	Fn2264(m, d)
	a = m.M
	b = m.StepsLeft
	hA = m.ExcPending
	if hA != 0 {
		goto a
	}
	f = 19
	B = L
	goto b
cv:
	hP = *(*int32)(unsafe.Add(a, uint32(d)+84))
	m.StepsLeft = b - 1
	hQ = Fn2266(m, dU, aC, aR, hP, 2)
	a = m.M
	b = m.StepsLeft
	hR = m.ExcPending
	if hR != 0 {
		goto a
	}
	g = hQ
	goto c
cw:
	if aa&224 != 192 {
		goto cT
	}
	if e-x < 2 {
		bp = e
		goto y
	}
	hC = int32(*(*uint8)(unsafe.Add(a, uint32(x)+1)))
	aV = x + 2
	h = aa<<6&1984 | hC&127
	goto x
cx:
	dX = e
	goto cy
cz:
	dY = 2097151
	goto cA
y:
	aV = bp
	h = 2097151
	goto x
cT:
	if aa&240 != 224 {
		goto cU
	}
	if e-x < 3 {
		bp = e
		goto y
	}
	hD = int32(*(*uint8)(unsafe.Add(a, uint32(x)+1)))
	dZ = 127
	hE = int32(*(*uint8)(unsafe.Add(a, uint32(x)+2)))
	aV = x + 3
	h = hD&dZ<<6 | aa<<12&61440 | hE&dZ
	goto x
cU:
	if aa&248 != 240 {
		goto cV
	}
	if e-x < 4 {
		bp = e
		goto y
	}
	hF = int32(*(*uint8)(unsafe.Add(a, uint32(x)+1)))
	co = 127
	hG = int32(*(*uint8)(unsafe.Add(a, uint32(x)+2)))
	hH = int32(*(*uint8)(unsafe.Add(a, uint32(x)+3)))
	aV = x + 4
	h = hF&co<<12 | aa<<18&1835008 | hG&co<<6 | hH&co
	goto x
cV:
	bp = x + 1
	goto y
d:
	d1 = n
	goto cC
cB:
	d0 = 255
	hI = int32(*(*uint8)(unsafe.Add(a, uint32(h&d0)+uint32(_consts[56]))))
	n = base.B2i32(hI != d0)
	goto d
cm:
	hS = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if hS == 1 {
		goto cW
	}
	hT = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if hT&-2 != 4 {
		cp = bl
		ab = bm
		goto av
	}
cW:
	cp = 27
	ab = 10105320
	goto av
Z:
	er = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(e) <= uint32(er) {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = er + 1
	f = 21
	bl = cp
	bm = ab
	goto b
cq:
	m.StepsLeft = b - 1
	eq = Fn2266(m, aD, r, E, ac, bq)
	a = m.M
	b = m.StepsLeft
	iR = m.ExcPending
	if iR != 0 {
		goto a
	}
	if eq != 0 {
		g = eq
		goto c
	}
	goto Z
aw:
	ei = c + 12
	z = *(*int32)(unsafe.Add(a, uint32(ei)))
	ej = int32(*(*int8)(unsafe.Add(a, uint32(z))))
	ag = ej & 255
	if ej < 0 {
		goto cX
	}
	bv = 1
	iD = base.B2i32(e-z < bv)
	if e-z < bv {
		goto cY
	}
	ek = z + bv
cZ:
	if e-z < bv {
		goto c0
	}
	el = ag
c1:
	a0 = ek
	i = el
z:
	*(*int32)(unsafe.Add(a, uint32(ei))) = a0
	if 2096991 < uint32(i+-160) {
		goto c2
	}
	s = 0
	if 1114111 < uint32(i) {
		o = s
		goto e
	}
	if i&2095104 == 55296 {
		o = s
		goto e
	}
	if uint32(i+-64976) < 32 {
		o = s
		goto e
	}
	if uint32(i+-65534) < 2 {
		o = s
		goto e
	}
	if uint32(i+-131070) < 2 {
		o = s
		goto e
	}
	if uint32(i+-196606) < 2 {
		o = s
		goto e
	}
	if uint32(i+-262142) < 2 {
		o = s
		goto e
	}
	if uint32(i+-327678) < 2 {
		o = s
		goto e
	}
	if uint32(i+-393214) < 2 {
		o = s
		goto e
	}
	if uint32(i+-458750) < 2 {
		o = s
		goto e
	}
	if uint32(i+-524286) < 2 {
		o = s
		goto e
	}
	if uint32(i+-589822) < 2 {
		o = s
		goto e
	}
	if uint32(i+-655358) < 2 {
		o = s
		goto e
	}
	if uint32(i+-720894) < 2 {
		o = s
		goto e
	}
	if uint32(i+-786430) < 2 {
		o = s
		goto e
	}
	if uint32(i+-851966) < 2 {
		o = s
		goto e
	}
	if uint32(i+-917502) < 2 {
		o = s
		goto e
	}
	if uint32(i+-983038) < 2 {
		o = s
		goto e
	}
	if uint32(i+-1048574) < 2 {
		o = s
		goto e
	}
	if uint32(i+-1114110) < 2 {
		o = s
		goto e
	}
	eo = 1
c3:
	if i == 37 {
		goto c4
	}
	if eo == 0 {
		goto aa
	}
c4:
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if i != 37 {
		r = a1
		goto U
	}
	if e-a1 < 2 {
		goto aa
	}
	iL = int32(*(*uint8)(unsafe.Add(a, uint32(a1))))
	iM = int32(*(*uint8)(unsafe.Add(a, uint32(iL)+uint32(_consts[50]))))
	if iM == 255 {
		goto aa
	}
	iN = int32(*(*uint8)(unsafe.Add(a, uint32(a1)+1)))
	iO = int32(*(*uint8)(unsafe.Add(a, uint32(iN)+uint32(_consts[50]))))
	if iO != 255 {
		r = a1
		goto U
	}
aa:
	m.StepsLeft = b - 1
	ep = Fn2262(m, l0, r, 19)
	a = m.M
	b = m.StepsLeft
	iP = m.ExcPending
	if iP != 0 {
		goto a
	}
	if ep != 0 {
		g = ep
		goto c
	}
	iQ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	r = iQ
	goto U
co:
	bq = 4
	goto cp
cs:
	*(*int32)(unsafe.Add(a, uint32(c)+188)) = aX
	m.StepsLeft = b - 1
	d4 = Fn2263(m, E, ac, br+1)
	a = m.M
	b = m.StepsLeft
	hZ = m.ExcPending
	if hZ != 0 {
		goto a
	}
	if d4 != 0 {
		g = d4
		goto c
	}
	h0 = 37
	*(*uint8)(unsafe.Add(a, uint32(c)+29)) = uint8(h0)
	*(*int32)(unsafe.Add(a, uint32(c)+188)) = aD
	d5 = aD
c5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(r) <= uint32(d5) {
		goto c6
	}
	d6 = c + 188
	y = *(*int32)(unsafe.Add(a, uint32(d6)))
	d7 = int32(*(*int8)(unsafe.Add(a, uint32(y))))
	ad = d7 & 255
	if d7 < 0 {
		goto c7
	}
	bs = 1
	h1 = base.B2i32(r-y < bs)
	if r-y < bs {
		goto c8
	}
	d8 = y + bs
c9:
	if r-y < bs {
		goto da
	}
	d9 = ad
db:
	aY = d8
	ae = d9
A:
	*(*int32)(unsafe.Add(a, uint32(d6))) = aY
	if 1114111 < uint32(ae) {
		goto ab
	}
	h8 = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	m.StepsLeft = b - 1
	h9 = m.T0[h8].(func(*base.Module, int32, int32, int32, int32) int32)(m, c+160, c+24, ce, ae)
	a = m.M
	b = m.StepsLeft
	ia = m.ExcPending
	if ia != 0 {
		goto a
	}
	if 0 <= h9 {
		goto aF
	}
	cr = 2
	aM = base.I64_extend_i32_u(ae)
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aE = ce - aZ
	if aM == 0 {
		goto dc
	}
	eb = base.I32_wrap_i64(int64(uint64(aM) >> 63))
	c4 = aM
	af = eb
dd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if c4 == 0 {
		goto de
	}
	mv = base.I64_div_s(c4, int64(10))
	c4 = mv
	af = af + 1
	goto dd
ct:
	d3 = br + 2
	goto cu
ab:
	iC = *(*int32)(unsafe.Add(a, uint32(c)+188))
	d5 = iC
	goto c5
aF:
	bu = c + 32
df:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iu = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if uint32(iu) <= uint32(bu) {
		goto dg
	}
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(bu))))
	iv = int32(*(*uint8)(unsafe.Add(a, uint32(cA)+uint32(_consts[49]))))
	if bq&iv == 0 {
		goto dh
	}
	eg = 2
	eh = *(*int32)(unsafe.Add(a, uint32(cA<<(uint(eg)%32))+uint32(_consts[57])))
	iw = int32(*(*uint8)(unsafe.Add(a, uint32(eh))))
	*(*uint8)(unsafe.Add(a, uint32(c)+30)) = uint8(iw)
	ix = int32(*(*uint8)(unsafe.Add(a, uint32(eh)+1)))
	*(*uint8)(unsafe.Add(a, uint32(c)+31)) = uint8(ix)
	m.StepsLeft = b - 1
	iy = Fn2251(m, E, ac, c+29, 3)
	a = m.M
	b = m.StepsLeft
	iz = m.ExcPending
	if iz != 0 {
		goto a
	}
	if iy == 0 {
		g = eg
		goto c
	}
di:
	bu = bu + 1
	goto df
c6:
	io = *(*int32)(unsafe.Add(a, uint32(ab)))
	if io != 8 {
		goto Z
	}
	ee = c + 160
	cx = c + 24
	ip = *(*int32)(unsafe.Add(a, uint32(ee)+24))
	if ip != 0 {
		goto dj
	}
	cz = 0
aG:
	if base.I32_extend8_s(cz) == 0 {
		goto Z
	}
	goto aF
c7:
	if ad&224 != 192 {
		goto dk
	}
	if r-y < 2 {
		bt = r
		goto B
	}
	h2 = int32(*(*uint8)(unsafe.Add(a, uint32(y)+1)))
	aY = y + 2
	ae = ad<<6&1984 | h2&127
	goto A
c8:
	d8 = r
	goto c9
da:
	d9 = 2097151
	goto db
B:
	aY = bt
	ae = 2097151
	goto A
dk:
	if ad&240 != 224 {
		goto dl
	}
	if r-y < 3 {
		bt = r
		goto B
	}
	h3 = int32(*(*uint8)(unsafe.Add(a, uint32(y)+1)))
	ea = 127
	h4 = int32(*(*uint8)(unsafe.Add(a, uint32(y)+2)))
	aY = y + 3
	ae = h3&ea<<6 | ad<<12&61440 | h4&ea
	goto A
dl:
	if ad&248 != 240 {
		goto dm
	}
	if r-y < 4 {
		bt = r
		goto B
	}
	h5 = int32(*(*uint8)(unsafe.Add(a, uint32(y)+1)))
	cq = 127
	h6 = int32(*(*uint8)(unsafe.Add(a, uint32(y)+2)))
	h7 = int32(*(*uint8)(unsafe.Add(a, uint32(y)+3)))
	aY = y + 4
	ae = h5&cq<<12 | ad<<18&1835008 | h6&cq<<6 | h7&cq
	goto A
dm:
	bt = y + 1
	goto B
aH:
	m.StepsLeft = b - 1
	ig = Fn2251(m, E, ac, 8553336, 6)
	a = m.M
	b = m.StepsLeft
	ih = m.ExcPending
	if ih != 0 {
		goto a
	}
	if ig == 0 {
		g = cr
		goto c
	}
	ii = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	ij = Fn2251(m, E, ac, ii, ed)
	a = m.M
	b = m.StepsLeft
	ik = m.ExcPending
	if ik != 0 {
		goto a
	}
	if ij == 0 {
		g = cr
		goto c
	}
	il = 16947
	*(*uint16)(unsafe.Add(a, uint32(c)+30)) = uint16(il)
	m.StepsLeft = b - 1
	im = Fn2251(m, E, ac, c+29, 3)
	a = m.M
	b = m.StepsLeft
	in = m.ExcPending
	if in != 0 {
		goto a
	}
	if im == 0 {
		g = cr
		goto c
	}
	goto ab
aI:
	ed = ec
	goto aH
aJ:
	if -1 < aM {
		goto dn
	}
	ic = 45
	*(*uint8)(unsafe.Add(a, uint32(aZ))) = uint8(ic)
dn:
	id = 0
	*(*uint8)(unsafe.Add(a, uint32(aZ+ct))) = uint8(id)
	if uint32(aE) < uint32(af) {
		goto do
	}
	cu = af
dp:
	c6 = gz
	cv = eb - cu
	cw = aZ + cu + -1
dq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cv == 0 {
		ec = ct
		goto aI
	}
	gA = 10
	gB = base.I64_div_u_s(c6, gA)
	ie = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(c6-gB*gA))+uint32(_consts[58]))))
	*(*uint8)(unsafe.Add(a, uint32(cw))) = uint8(ie)
	c6 = gB
	cv = cv + 1
	cw = cw + -1
	goto dq
dr:
	ib = 48
	*(*uint8)(unsafe.Add(a, uint32(aZ))) = uint8(ib)
	ec = 1
	goto aI
de:
	gx = aM >> 63
	gy = aM ^ gx - gx
	if uint32(aE) < uint32(af) {
		goto ds
	}
	gz = gy
	ct = af
	goto aJ
dc:
	if aE != 0 {
		goto dr
	}
	ed = 0
	goto aH
ds:
	c5 = gy
	cs = aE
dt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if af == cs {
		gz = c5
		ct = aE
		goto aJ
	}
	mw = base.I64_div_u_s(c5, int64(10))
	c5 = mw
	cs = cs + 1
	goto dt
do:
	cu = aE
	goto dp
dj:
	ef = 3
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	if !(uint32(cy+ef) <= uint32(ce)) {
		cz = 254
		goto aG
	}
	iq = 0
	ir = int32(*(*uint8)(unsafe.Add(a, _consts[59])))
	*(*uint8)(unsafe.Add(a, uint32(cy)+2)) = uint8(ir)
	is = int32(*(*uint16)(unsafe.Add(a, _consts[60])))
	*(*uint16)(unsafe.Add(a, uint32(cy))) = uint16(is)
	it = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = it + 3
	*(*int32)(unsafe.Add(a, uint32(ee)+24)) = iq
	cz = ef
	goto aG
dg:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = c + 32
	goto ab
dh:
	m.StepsLeft = b - 1
	iA = Fn2252(m, E, ac, cA)
	a = m.M
	b = m.StepsLeft
	iB = m.ExcPending
	if iB != 0 {
		goto a
	}
	if iA == 0 {
		goto h
	}
	goto di
cX:
	if ag&224 != 192 {
		goto du
	}
	if e-z < 2 {
		bw = e
		goto C
	}
	iE = int32(*(*uint8)(unsafe.Add(a, uint32(z)+1)))
	a0 = z + 2
	i = ag<<6&1984 | iE&127
	goto z
cY:
	ek = e
	goto cZ
c0:
	el = 2097151
	goto c1
C:
	a0 = bw
	i = 2097151
	goto z
du:
	if ag&240 != 224 {
		goto dv
	}
	if e-z < 3 {
		bw = e
		goto C
	}
	iF = int32(*(*uint8)(unsafe.Add(a, uint32(z)+1)))
	em = 127
	iG = int32(*(*uint8)(unsafe.Add(a, uint32(z)+2)))
	a0 = z + 3
	i = iF&em<<6 | ag<<12&61440 | iG&em
	goto z
dv:
	if ag&248 != 240 {
		goto dw
	}
	if e-z < 4 {
		bw = e
		goto C
	}
	iH = int32(*(*uint8)(unsafe.Add(a, uint32(z)+1)))
	cB = 127
	iI = int32(*(*uint8)(unsafe.Add(a, uint32(z)+2)))
	iJ = int32(*(*uint8)(unsafe.Add(a, uint32(z)+3)))
	a0 = z + 4
	i = iH&cB<<12 | ag<<18&1835008 | iI&cB<<6 | iJ&cB
	goto z
dw:
	bw = z + 1
	goto C
e:
	eo = o
	goto c3
c2:
	en = 255
	iK = int32(*(*uint8)(unsafe.Add(a, uint32(i&en)+uint32(_consts[56]))))
	o = base.B2i32(iK != en)
	goto e
cl:
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if cD == 63 {
		goto dx
	}
	if cD != 35 {
		goto dy
	}
dx:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	iX = *(*int32)(unsafe.Add(a, uint32(d)+84))
	m.StepsLeft = b - 1
	et = Fn2266(m, cC, R, c+16, iX, 1)
	a = m.M
	b = m.StepsLeft
	iY = m.ExcPending
	if iY != 0 {
		goto a
	}
	if et != 0 {
		g = et
		goto c
	}
	m.StepsLeft = b - 1
	eu = Fn2267(m, d, c+16)
	a = m.M
	b = m.StepsLeft
	iZ = m.ExcPending
	if iZ != 0 {
		goto a
	}
	if eu != 0 {
		g = eu
		goto c
	}
	i0 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i0 + 1
	if cD == 35 {
		goto dz
	}
	ev = 20
dA:
	f = ev
	goto b
dy:
	ew = c + 12
	A = *(*int32)(unsafe.Add(a, uint32(ew)))
	ex = int32(*(*int8)(unsafe.Add(a, uint32(A))))
	ah = ex & 255
	if ex < 0 {
		goto dB
	}
	bx = 1
	i1 = base.B2i32(e-A < bx)
	if e-A < bx {
		goto dC
	}
	ey = A + bx
dD:
	if e-A < bx {
		goto dE
	}
	ez = ah
dF:
	a2 = ey
	j = ez
D:
	*(*int32)(unsafe.Add(a, uint32(ew))) = a2
	if 2096991 < uint32(j+-160) {
		goto dG
	}
	t = 0
	if 1114111 < uint32(j) {
		p = t
		goto f
	}
	if j&2095104 == 55296 {
		p = t
		goto f
	}
	if uint32(j+-64976) < 32 {
		p = t
		goto f
	}
	if uint32(j+-65534) < 2 {
		p = t
		goto f
	}
	if uint32(j+-131070) < 2 {
		p = t
		goto f
	}
	if uint32(j+-196606) < 2 {
		p = t
		goto f
	}
	if uint32(j+-262142) < 2 {
		p = t
		goto f
	}
	if uint32(j+-327678) < 2 {
		p = t
		goto f
	}
	if uint32(j+-393214) < 2 {
		p = t
		goto f
	}
	if uint32(j+-458750) < 2 {
		p = t
		goto f
	}
	if uint32(j+-524286) < 2 {
		p = t
		goto f
	}
	if uint32(j+-589822) < 2 {
		p = t
		goto f
	}
	if uint32(j+-655358) < 2 {
		p = t
		goto f
	}
	if uint32(j+-720894) < 2 {
		p = t
		goto f
	}
	if uint32(j+-786430) < 2 {
		p = t
		goto f
	}
	if uint32(j+-851966) < 2 {
		p = t
		goto f
	}
	if uint32(j+-917502) < 2 {
		p = t
		goto f
	}
	if uint32(j+-983038) < 2 {
		p = t
		goto f
	}
	if uint32(j+-1048574) < 2 {
		p = t
		goto f
	}
	if uint32(j+-1114110) < 2 {
		p = t
		goto f
	}
	eC = 1
dH:
	if j == 37 {
		goto dI
	}
	if eC == 0 {
		goto ac
	}
dI:
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if j != 37 {
		R = a3
		goto T
	}
	if e-a3 < 2 {
		goto ac
	}
	i9 = int32(*(*uint8)(unsafe.Add(a, uint32(a3))))
	ja = int32(*(*uint8)(unsafe.Add(a, uint32(i9)+uint32(_consts[50]))))
	if ja == 255 {
		goto ac
	}
	jb = int32(*(*uint8)(unsafe.Add(a, uint32(a3)+1)))
	jc = int32(*(*uint8)(unsafe.Add(a, uint32(jb)+uint32(_consts[50]))))
	if jc != 255 {
		R = a3
		goto T
	}
ac:
	m.StepsLeft = b - 1
	eD = Fn2262(m, l0, R, 19)
	a = m.M
	b = m.StepsLeft
	jd = m.ExcPending
	if jd != 0 {
		goto a
	}
	if eD != 0 {
		g = eD
		goto c
	}
	je = *(*int32)(unsafe.Add(a, uint32(c)+12))
	R = je
	goto T
dz:
	ev = 21
	goto dA
dB:
	if ah&224 != 192 {
		goto dJ
	}
	if e-A < 2 {
		by = e
		goto E
	}
	i2 = int32(*(*uint8)(unsafe.Add(a, uint32(A)+1)))
	a2 = A + 2
	j = ah<<6&1984 | i2&127
	goto D
dC:
	ey = e
	goto dD
dE:
	ez = 2097151
	goto dF
E:
	a2 = by
	j = 2097151
	goto D
dJ:
	if ah&240 != 224 {
		goto dK
	}
	if e-A < 3 {
		by = e
		goto E
	}
	i3 = int32(*(*uint8)(unsafe.Add(a, uint32(A)+1)))
	eA = 127
	i4 = int32(*(*uint8)(unsafe.Add(a, uint32(A)+2)))
	a2 = A + 3
	j = i3&eA<<6 | ah<<12&61440 | i4&eA
	goto D
dK:
	if ah&248 != 240 {
		goto dL
	}
	if e-A < 4 {
		by = e
		goto E
	}
	i5 = int32(*(*uint8)(unsafe.Add(a, uint32(A)+1)))
	cE = 127
	i6 = int32(*(*uint8)(unsafe.Add(a, uint32(A)+2)))
	i7 = int32(*(*uint8)(unsafe.Add(a, uint32(A)+3)))
	a2 = A + 4
	j = i5&cE<<12 | ah<<18&1835008 | i6&cE<<6 | i7&cE
	goto D
dL:
	by = A + 1
	goto E
f:
	eC = p
	goto dH
dG:
	eB = 255
	i8 = int32(*(*uint8)(unsafe.Add(a, uint32(j&eB)+uint32(_consts[56]))))
	p = base.B2i32(i8 != eB)
	goto f
aK:
	jF = *(*int32)(unsafe.Add(a, uint32(d)+60))
	S = jF
	goto k
aL:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aj
	if aj == 0 {
		goto h
	}
	if uint32(e) <= uint32(aj) {
		goto g
	}
	eP = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	if eP == 35 {
		goto dM
	}
	if eP != 63 {
		f = 18
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aj + 1
	f = 20
	goto b
au:
	cG = *(*int32)(unsafe.Add(a, uint32(c)+160))
	m.StepsLeft = b - 1
	jD = Fn2269(m, d, cG, l-cG)
	a = m.M
	b = m.StepsLeft
	jE = m.ExcPending
	if jE != 0 {
		goto a
	}
	if jD != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = H + (base.B2i32(H == 0) | base.B2i32(l != cG))
	aj = l
	goto aL
F:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l + 2
	S = H
	goto k
ck:
	if l5 != 0 {
		goto dN
	}
	if base.B2i32(ai == 63)|base.B2i32(ai == 35) != 0 {
		goto au
	}
dN:
	if ai == 46 {
		goto dO
	}
	if ai != 92 {
		goto aM
	}
	jq = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if jq == 1 {
		goto aM
	}
	m.StepsLeft = b - 1
	jr = Fn2262(m, l0, l, 22)
	a = m.M
	b = m.StepsLeft
	js = m.ExcPending
	if js != 0 {
		goto a
	}
	if jr != 0 {
		goto h
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(c)+160))
	m.StepsLeft = b - 1
	jt = Fn2269(m, d, eJ, l-eJ)
	a = m.M
	b = m.StepsLeft
	ju = m.ExcPending
	if ju != 0 {
		goto a
	}
	if jt != 0 {
		goto h
	}
	eK = 1
	eL = l + eK
	*(*int32)(unsafe.Add(a, uint32(c)+188)) = eL
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = eL
	S = H + eK
	goto k
cj:
	jh = base.B2i32(e-l < 3)
	if e-l < 3 {
		goto aN
	}
	eF = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	ji = int32(*(*uint8)(unsafe.Add(a, uint32(eF)+uint32(_consts[50]))))
	if ji == 255 {
		goto aN
	}
	eG = int32(*(*uint8)(unsafe.Add(a, uint32(l)+2)))
	jj = int32(*(*uint8)(unsafe.Add(a, uint32(eG)+uint32(_consts[50]))))
	if jj != 255 {
		goto dP
	}
aN:
	m.StepsLeft = b - 1
	jk = Fn2262(m, l0, l, 19)
	a = m.M
	b = m.StepsLeft
	jl = m.ExcPending
	if jl != 0 {
		goto a
	}
	if jk != 0 {
		goto h
	}
	if e-l < 3 {
		goto dQ
	}
	eH = l + 2
dR:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = eH
	S = H
	goto k
dP:
	if eF != 50 {
		goto F
	}
	if eG|32 != 101 {
		goto F
	}
	jm = *(*int32)(unsafe.Add(a, uint32(c)+160))
	if l == jm {
		goto aO
	}
	eI = int32(*(*uint8)(unsafe.Add(a, uint32(l+-1))))
	if eI == 47 {
		goto aO
	}
	if eI != 92 {
		goto F
	}
	jn = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if jn == 1 {
		goto F
	}
aO:
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = H
	m.StepsLeft = b - 1
	jo = Fn2268(m, d, c+160, c+188, c+32, e, base.B2i32(l5 == 0))
	a = m.M
	b = m.StepsLeft
	jp = m.ExcPending
	if jp != 0 {
		goto a
	}
	if jo != 0 {
		goto h
	}
	goto aK
dQ:
	eH = e + -1
	goto dR
aM:
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = H
	eN = *(*int32)(unsafe.Add(a, uint32(c)+188))
	eO = eN + -1
	cF = *(*int32)(unsafe.Add(a, uint32(c)+160))
	if uint32(eO) <= uint32(cF) {
		goto dS
	}
	m.StepsLeft = b - 1
	jz = Fn2269(m, d, cF, eO-cF)
	a = m.M
	b = m.StepsLeft
	jA = m.ExcPending
	if jA != 0 {
		goto a
	}
	if jz != 0 {
		goto h
	}
dS:
	m.StepsLeft = b - 1
	jB = Fn2270(m, l0, d, eN, e, base.B2i32(l5 == 0))
	a = m.M
	b = m.StepsLeft
	jC = m.ExcPending
	if jC != 0 {
		goto a
	}
	aj = jB
	goto aL
dO:
	jv = *(*int32)(unsafe.Add(a, uint32(c)+160))
	if l == jv {
		goto aP
	}
	eM = int32(*(*uint8)(unsafe.Add(a, uint32(l+-1))))
	if eM == 47 {
		goto aP
	}
	if eM != 92 {
		S = H
		goto k
	}
	jw = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if jw == 1 {
		S = H
		goto k
	}
aP:
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = H
	m.StepsLeft = b - 1
	jx = Fn2268(m, d, c+160, c+188, c+32, e, base.B2i32(l5 == 0))
	a = m.M
	b = m.StepsLeft
	jy = m.ExcPending
	if jy != 0 {
		goto a
	}
	if jx != 0 {
		goto h
	}
	goto aK
dM:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aj + 1
	f = 21
	goto b
cg:
	if l5 != 0 {
		goto aQ
	}
	if aF == 35 {
		goto dT
	}
	if aF != 63 {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = P + 1
	f = 20
	goto b
ch:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = P + 1
	f = cH
	goto b
aQ:
	if uint32(e) <= uint32(P) {
		goto dU
	}
	eS = 18
	if aF != 47 {
		f = eS
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = P + 1
	f = eS
	goto b
dT:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = P + 1
	f = 21
	goto b
dU:
	if l5 == 0 {
		goto g
	}
	jM = *(*int32)(unsafe.Add(a, uint32(G)))
	if jM != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	jN = Fn2269(m, d, 8581403, 0)
	a = m.M
	b = m.StepsLeft
	jO = m.ExcPending
	if jO != 0 {
		goto a
	}
	g = jN
	goto c
p:
	if l5 != 0 {
		goto ad
	}
	if u-Q != 2 {
		goto ad
	}
	eZ = 0
	if uint32(u-Q) < 2 {
		cJ = eZ
		goto aR
	}
	jT = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if 25 < uint32((jT&223+-65)&255) {
		cJ = eZ
		goto aR
	}
	e0 = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+1)))
	cJ = base.B2i32(e0 == 58) | base.B2i32(e0 == 124)
aR:
	if cJ == 0 {
		goto ad
	}
	m.StepsLeft = b - 1
	e1 = Fn2262(m, l0, Q, 28)
	a = m.M
	b = m.StepsLeft
	jU = m.ExcPending
	if jU != 0 {
		goto a
	}
	if e1 != 0 {
		g = e1
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = Q
	f = 18
	goto b
at:
	if uint32(e) < uint32(u+4) {
		bA = J
		bB = u
		goto ae
	}
	jQ = int32(*(*uint8)(unsafe.Add(a, uint32(u)+1)))
	if jQ|32 != 110 {
		bA = J
		bB = u
		goto ae
	}
	jR = int32(*(*uint8)(unsafe.Add(a, uint32(u)+2)))
	if jR != 45 {
		bA = J
		bB = u
		goto ae
	}
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(u)+3)))
	jS = base.B2i32(cI == 45)
	if cI == 45 {
		goto dV
	}
	eW = J
dW:
	if cI == 45 {
		goto dX
	}
	eX = u
dY:
	bA = eW
	bB = eX
ae:
	eY = bB + 1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = eY
	J = bA
	u = eY
	goto S
cc:
	eV = u + 1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = eV
	J = J | 2
	u = eV
	goto S
cd:
	eU = J | 4
	goto ce
dV:
	eW = J | 4
	goto dW
dX:
	eX = u + 3
	goto dY
ad:
	e2 = *(*int32)(unsafe.Add(a, uint32(d)+84))
	if u != Q {
		goto dZ
	}
	m.StepsLeft = b - 1
	Fn2272(m, G, e2)
	a = m.M
	b = m.StepsLeft
	jV = m.ExcPending
	if jV != 0 {
		goto a
	}
	goto l
dZ:
	m.StepsLeft = b - 1
	e3 = Fn2273(m, l0, Q, u, G, e2, J)
	a = m.M
	b = m.StepsLeft
	jW = m.ExcPending
	if jW != 0 {
		goto a
	}
	if e3 != 0 {
		g = e3
		goto c
	}
	jX = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1 < uint32(jX+-1) {
		goto l
	}
	jY = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if jY != 9 {
		goto l
	}
	jZ = *(*int32)(unsafe.Add(a, uint32(d)+16))
	cK = 8398714
	cL = jZ
	e4 = 9
d0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e5 = int32(*(*uint8)(unsafe.Add(a, uint32(cK))))
	e6 = int32(*(*uint8)(unsafe.Add(a, uint32(cL))))
	if e5 != e6 {
		goto d1
	}
	e7 = 1
	e8 = e4 + -1
	if e8 != 0 {
		cK = cK + e7
		cL = cL + e7
		e4 = e8
		goto d0
	}
	e9 = 0
d2:
	if e9 != 0 {
		goto l
	}
	j0 = *(*int32)(unsafe.Add(a, uint32(d)+84))
	m.StepsLeft = b - 1
	Fn2272(m, G, j0)
	a = m.M
	b = m.StepsLeft
	j1 = m.ExcPending
	if j1 != 0 {
		goto a
	}
	goto l
d1:
	e9 = e5 - e6
	goto d2
ar:
	T = 18
	if l2 == 0 {
		f = T
		goto b
	}
	j4 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if j4 != 7 {
		f = T
		goto b
	}
	j5 = *(*int32)(unsafe.Add(a, uint32(d)+84))
	m.StepsLeft = b - 1
	fd = Fn2274(m, bk, G, j5)
	a = m.M
	b = m.StepsLeft
	j6 = m.ExcPending
	if j6 != 0 {
		goto a
	}
	if fd != 0 {
		g = fd
		goto c
	}
	bD = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cM = 0
	fe = e - bD
	if uint32(fe) < 2 {
		aH = cM
		goto q
	}
	j7 = int32(*(*uint8)(unsafe.Add(a, uint32(bD))))
	if 25 < uint32((j7&223+-65)&255) {
		aH = cM
		goto q
	}
	ff = int32(*(*uint8)(unsafe.Add(a, uint32(bD)+1)))
	if ff == 124 {
		goto d3
	}
	if ff != 58 {
		aH = cM
		goto q
	}
d3:
	if fe == 2 {
		aH = 1
		goto q
	}
	j8 = int32(*(*uint8)(unsafe.Add(a, uint32(bD)+2)))
	fg = j8 + -35
	if 57 < uint32(fg&255) {
		aH = 0
		goto q
	}
	aH = base.I32_wrap_i64(int64(base.Ui64(int64(144115188344295425)) >> (uint(base.I64_extend_i32_u(fg)&255) % 64)))
q:
	if aH&1 != 0 {
		f = T
		goto b
	}
	j9 = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+64)))
	if j9 != 0 {
		f = T
		goto b
	}
	ka = *(*int32)(unsafe.Add(a, uint32(l2)+60))
	if ka == 0 {
		f = T
		goto b
	}
	bE = *(*int32)(unsafe.Add(a, uint32(l2)+52))
	kb = int32(*(*uint8)(unsafe.Add(a, uint32(bE))))
	kc = *(*int32)(unsafe.Add(a, uint32(l2)+56))
	cN = 0
	fh = base.B2i32(kb != 47)
d4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aI = cN
d5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if kc == aI {
		f = T
		goto b
	}
	fi = bE + aI
	kd = int32(*(*uint8)(unsafe.Add(a, uint32(fi))))
	if kd == 47 {
		goto d6
	}
	aI = aI + 1
	goto d5
d7:
	cO = bE + cN
	fk = 0
	if uint32(fi-cO) < 2 {
		cP = fk
		goto aS
	}
	ke = int32(*(*uint8)(unsafe.Add(a, uint32(cO))))
	if 25 < uint32((ke&223+-65)&255) {
		cP = fk
		goto aS
	}
	kf = int32(*(*uint8)(unsafe.Add(a, uint32(cO)+1)))
	cP = base.B2i32(kf == 58)
aS:
	if cP == 0 {
		f = T
		goto b
	}
	m.StepsLeft = b - 1
	fl = Fn2277(m, d, bE, aI)
	a = m.M
	b = m.StepsLeft
	kg = m.ExcPending
	if kg != 0 {
		goto a
	}
	if fl == 0 {
		f = T
		goto b
	}
	g = fl
	goto c
d6:
	if fh&1 != 0 {
		goto d7
	}
	fj = 1
	cN = aI + fj
	fh = fj
	goto d4
aq:
	aJ = 10110096
	bG = 18
	if l2 == 0 {
		f = bG
		B = aJ
		goto b
	}
	kn = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if kn != 7 {
		f = bG
		B = aJ
		goto b
	}
	ko = *(*int32)(unsafe.Add(a, uint32(d)+84))
	m.StepsLeft = b - 1
	fp = Fn2274(m, bk, G, ko)
	a = m.M
	b = m.StepsLeft
	kp = m.ExcPending
	if kp != 0 {
		goto a
	}
	if fp != 0 {
		g = fp
		goto c
	}
	m.StepsLeft = b - 1
	fq = Fn2279(m, l2, d)
	a = m.M
	b = m.StepsLeft
	kq = m.ExcPending
	if kq != 0 {
		goto a
	}
	if fq != 0 {
		g = fq
		goto c
	}
	kr = *(*int32)(unsafe.Add(a, uint32(d)+84))
	m.StepsLeft = b - 1
	fr = Fn2278(m, cd, E, kr)
	a = m.M
	b = m.StepsLeft
	ks = m.ExcPending
	if ks != 0 {
		goto a
	}
	if fr != 0 {
		g = fr
		goto c
	}
	cS = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if cR == 35 {
		goto d8
	}
	if cR != 63 {
		goto d9
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = cS + 1
	kt = *(*int32)(unsafe.Add(a, uint32(d)+84))
	m.StepsLeft = b - 1
	ku = Fn2249(m, E, kt, 0)
	a = m.M
	b = m.StepsLeft
	kv = m.ExcPending
	if kv != 0 {
		goto a
	}
	f = 20
	B = aJ
	goto b
d9:
	if uint32(e) <= uint32(cS) {
		goto g
	}
	kz = *(*int32)(unsafe.Add(a, uint32(d)+84))
	m.StepsLeft = b - 1
	kA = Fn2249(m, E, kz, 0)
	a = m.M
	b = m.StepsLeft
	kB = m.ExcPending
	if kB != 0 {
		goto a
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cT = 0
	fs = e - a4
	if uint32(fs) < 2 {
		aK = cT
		goto r
	}
	kC = int32(*(*uint8)(unsafe.Add(a, uint32(a4))))
	if 25 < uint32((kC&223+-65)&255) {
		aK = cT
		goto r
	}
	ft = int32(*(*uint8)(unsafe.Add(a, uint32(a4)+1)))
	if ft == 124 {
		goto ea
	}
	if ft != 58 {
		aK = cT
		goto r
	}
ea:
	if fs == 2 {
		aK = 1
		goto r
	}
	kD = int32(*(*uint8)(unsafe.Add(a, uint32(a4)+2)))
	fu = kD + -35
	if 57 < uint32(fu&255) {
		aK = 0
		goto r
	}
	aK = base.I32_wrap_i64(int64(base.Ui64(int64(144115188344295425)) >> (uint(base.I64_extend_i32_u(fu)&255) % 64)))
r:
	if aK&1 != 0 {
		goto eb
	}
	kE = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if kE != 7 {
		goto G
	}
	kF = *(*int32)(unsafe.Add(a, uint32(d)+60))
	if kF != 1 {
		goto G
	}
	kG = *(*int32)(unsafe.Add(a, uint32(d)+56))
	if uint32(kG) < 3 {
		goto G
	}
	fv = *(*int32)(unsafe.Add(a, uint32(d)+52))
	kH = int32(*(*uint8)(unsafe.Add(a, uint32(fv)+1)))
	if 25 < uint32((kH&223+-65)&255) {
		goto G
	}
	kI = int32(*(*uint8)(unsafe.Add(a, uint32(fv)+2)))
	if kI == 58 {
		goto aT
	}
G:
	bH = *(*int32)(unsafe.Add(a, uint32(d)+52))
	if bH == 0 {
		goto aT
	}
	kJ = *(*int32)(unsafe.Add(a, uint32(d)+60))
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = kJ + -1
	kK = *(*int32)(unsafe.Add(a, uint32(d)+56))
	bI = bH + kK
ec:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(bI) <= uint32(bH) {
		fw = bI
		goto ed
	}
	bJ = bI + -1
	kL = int32(*(*uint8)(unsafe.Add(a, uint32(bJ))))
	if kL != 47 {
		bI = bJ
		goto ec
	}
	kM = 0
	*(*uint8)(unsafe.Add(a, uint32(bJ))) = uint8(kM)
	fw = bJ
ed:
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = fw - bH
aT:
	f = bG
	B = aJ
	goto b
d8:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = cS + 1
	kw = *(*int32)(unsafe.Add(a, uint32(d)+84))
	m.StepsLeft = b - 1
	kx = Fn2249(m, aR, kw, 0)
	a = m.M
	b = m.StepsLeft
	ky = m.ExcPending
	if ky != 0 {
		goto a
	}
	f = 21
	B = aJ
	goto b
eb:
	m.StepsLeft = b - 1
	fx = Fn2262(m, l0, a4, 27)
	a = m.M
	b = m.StepsLeft
	kN = m.ExcPending
	if kN != 0 {
		goto a
	}
	if fx != 0 {
		g = fx
		goto c
	}
	m.StepsLeft = b - 1
	Fn2264(m, d)
	a = m.M
	b = m.StepsLeft
	kO = m.ExcPending
	if kO != 0 {
		goto a
	}
	kP = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+64)) = uint8(kP)
	f = bG
	B = aJ
	goto b
b4:
	fz = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	if 9 < uint32((fz+-48)&255) {
		bL = fz
		goto b5
	}
	fA = 1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ak + fA
	bK = bK + fA
	goto b3
b6:
	m.StepsLeft = b - 1
	fJ = Fn2262(m, l0, ak, 26)
	a = m.M
	b = m.StepsLeft
	kW = m.ExcPending
	if kW != 0 {
		goto a
	}
	if fJ != 0 {
		g = fJ
		goto c
	}
	goto i
b9:
	fD = 1
	fE = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if fE == fD {
		fH = aL
		fI = fD
		goto ee
	}
	fF = int32(*(*uint16)(unsafe.Add(a, uint32(fE<<4)+uint32(_consts[61]))))
	kV = base.B2i32(fF != aL&65535)
	if fF != aL&65535 {
		goto ef
	}
	fG = 0
eg:
	fH = fG
	fI = kV
ee:
	*(*uint8)(unsafe.Add(a, uint32(d)+50)) = uint8(fI)
	*(*uint16)(unsafe.Add(a, uint32(d)+48)) = uint16(fH)
	goto l
b7:
	if l5 == 0 {
		f = 17
		goto b
	}
	goto al
ef:
	fG = aL
	goto eg
ap:
	C = base.B2i32(bN == 1)
	k = U
	bO = dH
eh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(e) <= uint32(k) {
		goto H
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	switch al + -88 {
	case 0:
		goto aU
	case 1, 2:
		goto aV
	case 3:
		bP = C
		bQ = k
		bR = 1
		goto af
	case 4:
		goto ei
	case 5:
		goto ej
	default:
	}
	switch al + -35 {
	case 0:
		goto H
	case 1:
		goto aV
	case 2:
		goto ek
	default:
	}
	if al == 58 {
		goto el
	}
	if al == 120 {
		goto aU
	}
	if al == 47 {
		goto H
	}
	if al == 63 {
		goto H
	}
aV:
	if base.I32_extend8_s(al) < 0 {
		goto em
	}
	fK = C
en:
	am = fK
	an = k
m:
	bP = am
	bQ = an
	bR = bO
af:
	fP = bQ + 1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = fP
	C = bP
	k = fP
	bO = bR
	goto eh
I:
	k6 = *(*int32)(unsafe.Add(a, uint32(d)+84))
	m.StepsLeft = b - 1
	fQ = Fn2273(m, l0, U, k, G, k6, C)
	a = m.M
	b = m.StepsLeft
	k7 = m.ExcPending
	if k7 != 0 {
		goto a
	}
	if fQ != 0 {
		g = fQ
		goto c
	}
	if l5 == 0 {
		f = 17
		dH = bO
		goto b
	}
	goto g
H:
	if U != k {
		goto I
	}
	if bN != 1 {
		goto R
	}
	if l5 == 0 {
		goto I
	}
	k3 = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if k3 != 0 {
		goto g
	}
	k4 = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if k4 != 0 {
		goto g
	}
	k5 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+50)))
	if k5 == 1 {
		goto g
	}
	goto I
aU:
	if uint32(e) < uint32(k+4) {
		am = C
		an = k
		goto m
	}
	k0 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	if k0|32 != 110 {
		am = C
		an = k
		goto m
	}
	k1 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+2)))
	if k1 != 45 {
		am = C
		an = k
		goto m
	}
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(k)+3)))
	k2 = base.B2i32(cU == 45)
	if cU == 45 {
		goto eo
	}
	fN = C
ep:
	if cU == 45 {
		goto eq
	}
	fO = k
er:
	am = fN
	an = fO
	goto m
ek:
	am = C | 2
	an = k
	goto m
ej:
	bP = C
	bQ = k
	bR = 0
	goto af
el:
	fL = 1
	if bO&fL != 0 {
		bP = C
		bQ = k
		bR = fL
		goto af
	}
	if k == U {
		goto R
	}
	if l5 == 12 {
		goto al
	}
	kX = *(*int32)(unsafe.Add(a, uint32(d)+84))
	m.StepsLeft = b - 1
	fM = Fn2273(m, l0, U, k, G, kX, C)
	a = m.M
	b = m.StepsLeft
	kY = m.ExcPending
	if kY != 0 {
		goto a
	}
	if fM != 0 {
		g = fM
		goto c
	}
	kZ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = kZ + 1
	dD = 13
	dE = bl
	dF = bm
	dG = B
	goto bx
ei:
	if bN == 1 {
		am = C
		an = k
		goto m
	}
	if U != k {
		goto I
	}
	goto R
em:
	fK = C | 4
	goto en
eo:
	fN = C | 4
	goto ep
eq:
	fO = k + 3
	goto er
j:
	fZ = ar + 1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = fZ
	F = ap
	I = aq
	K = fZ
	ao = as
	goto bY
bZ:
	lf = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if lf != 1 {
		goto v
	}
	ap = F
	aq = I
	ar = K
	as = ao
	goto j
b0:
	if F != 0 {
		goto es
	}
	fY = K + 1
et:
	ap = fY
	aq = I
	ar = K
	as = ao
	goto j
b1:
	m.StepsLeft = b - 1
	fU = Fn2262(m, l0, K, 23)
	a = m.M
	b = m.StepsLeft
	k9 = m.ExcPending
	if k9 != 0 {
		goto a
	}
	if fU != 0 {
		g = fU
		goto c
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if a5 == I {
		ap = F
		aq = I
		ar = a5
		as = 1
		goto j
	}
	if base.B2i32(F != 0)&ao != 0 {
		bT = a5
		goto aW
	}
	if F != 0 {
		goto eu
	}
	cV = a5
ev:
	if uint32(cV) <= uint32(I) {
		cW = a5
		goto ew
	}
	la = *(*int32)(unsafe.Add(a, uint32(d)+84))
	m.StepsLeft = b - 1
	fV = Fn2266(m, I, cV, cc, la, 32)
	a = m.M
	b = m.StepsLeft
	lb = m.ExcPending
	if lb != 0 {
		goto a
	}
	if fV != 0 {
		g = fV
		goto c
	}
	lc = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cW = lc
ew:
	if F != 0 {
		bT = cW
		goto aW
	}
	fW = 0
	cX = cW
ex:
	ap = fW
	aq = cX
	ar = cX
	as = 1
	goto j
ey:
	ld = *(*int32)(unsafe.Add(a, uint32(d)+84))
	m.StepsLeft = b - 1
	fX = Fn2266(m, F, bT, cb, ld, 32)
	a = m.M
	b = m.StepsLeft
	le = m.ExcPending
	if le != 0 {
		goto a
	}
	if fX != 0 {
		g = fX
		goto c
	}
	cY = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ap = cY
	aq = cY
	ar = cY
	as = 1
	goto j
aW:
	if uint32(F) < uint32(bT) {
		goto ey
	}
	fW = F
	cX = bT
	goto ex
eu:
	cV = F + -1
	goto ev
es:
	fY = F
	goto et
ao:
	m.StepsLeft = b - 1
	f1 = Fn2262(m, l0, K, 23)
	a = m.M
	b = m.StepsLeft
	lg = m.ExcPending
	if lg != 0 {
		goto a
	}
	if f1 != 0 {
		g = f1
		goto c
	}
	goto i
Q:
	m.StepsLeft = b - 1
	f5 = Fn2262(m, l0, a6, 20)
	a = m.M
	b = m.StepsLeft
	ll = m.ExcPending
	if ll != 0 {
		goto a
	}
	if f5 == 0 {
		f = 9
		goto b
	}
	g = f5
	goto c
P:
	lp = *(*int32)(unsafe.Add(a, uint32(d)+84))
	m.StepsLeft = b - 1
	f8 = Fn2278(m, dA, cc, lp)
	a = m.M
	b = m.StepsLeft
	lq = m.ExcPending
	if lq != 0 {
		goto a
	}
	if f8 != 0 {
		g = f8
		goto c
	}
	lr = *(*int32)(unsafe.Add(a, uint32(d)+84))
	m.StepsLeft = b - 1
	f9 = Fn2278(m, dy, cb, lr)
	a = m.M
	b = m.StepsLeft
	ls = m.ExcPending
	if ls != 0 {
		goto a
	}
	if f9 != 0 {
		g = f9
		goto c
	}
	lt = *(*int32)(unsafe.Add(a, uint32(d)+84))
	m.StepsLeft = b - 1
	ga = Fn2274(m, bk, G, lt)
	a = m.M
	b = m.StepsLeft
	lu = m.ExcPending
	if lu != 0 {
		goto a
	}
	if ga != 0 {
		g = ga
		goto c
	}
	gb = 18
	lv = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+50)))
	if lv != 1 {
		f = gb
		goto b
	}
	lw = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+48)))
	lx = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+50)) = uint8(lx)
	*(*uint16)(unsafe.Add(a, uint32(d)+48)) = uint16(lw)
	f = gb
	goto b
bV:
	if c0 != 47 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = a7 + 1
	f = 10
	goto b
O:
	lC = *(*int32)(unsafe.Add(a, uint32(d)+84))
	m.StepsLeft = b - 1
	gg = Fn2278(m, dA, cc, lC)
	a = m.M
	b = m.StepsLeft
	lD = m.ExcPending
	if lD != 0 {
		goto a
	}
	if gg != 0 {
		g = gg
		goto c
	}
	lE = *(*int32)(unsafe.Add(a, uint32(d)+84))
	m.StepsLeft = b - 1
	gh = Fn2278(m, dy, cb, lE)
	a = m.M
	b = m.StepsLeft
	lF = m.ExcPending
	if lF != 0 {
		goto a
	}
	if gh != 0 {
		g = gh
		goto c
	}
	lG = *(*int32)(unsafe.Add(a, uint32(d)+84))
	m.StepsLeft = b - 1
	gi = Fn2274(m, bk, G, lG)
	a = m.M
	b = m.StepsLeft
	lH = m.ExcPending
	if lH != 0 {
		goto a
	}
	if gi != 0 {
		g = gi
		goto c
	}
	lI = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+50)))
	if lI != 1 {
		goto ez
	}
	lJ = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+48)))
	lK = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+50)) = uint8(lK)
	*(*uint16)(unsafe.Add(a, uint32(d)+48)) = uint16(lJ)
ez:
	m.StepsLeft = b - 1
	gj = Fn2279(m, l2, d)
	a = m.M
	b = m.StepsLeft
	lL = m.ExcPending
	if lL != 0 {
		goto a
	}
	if gj != 0 {
		g = gj
		goto c
	}
	lM = *(*int32)(unsafe.Add(a, uint32(d)+84))
	m.StepsLeft = b - 1
	gk = Fn2278(m, cd, E, lM)
	a = m.M
	b = m.StepsLeft
	lN = m.ExcPending
	if lN != 0 {
		goto a
	}
	if gk != 0 {
		g = gk
		goto c
	}
	bV = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if e == bV {
		goto g
	}
	gl = int32(*(*uint8)(unsafe.Add(a, uint32(bV))))
	if gl == 35 {
		goto eA
	}
	if gl != 63 {
		goto eB
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bV + 1
	lO = *(*int32)(unsafe.Add(a, uint32(d)+84))
	m.StepsLeft = b - 1
	lP = Fn2249(m, E, lO, 0)
	a = m.M
	b = m.StepsLeft
	lQ = m.ExcPending
	if lQ != 0 {
		goto a
	}
	f = 20
	goto b
bU:
	if gd != 92 {
		goto O
	}
	lA = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if lA == 1 {
		goto O
	}
	ge = bU + 1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ge
	m.StepsLeft = b - 1
	gf = Fn2262(m, l0, ge, 22)
	a = m.M
	b = m.StepsLeft
	lB = m.ExcPending
	if lB != 0 {
		goto a
	}
	if gf == 0 {
		f = 7
		goto b
	}
	g = gf
	goto c
eB:
	lU = *(*int32)(unsafe.Add(a, uint32(d)+84))
	m.StepsLeft = b - 1
	lV = Fn2249(m, E, lU, 0)
	a = m.M
	b = m.StepsLeft
	lW = m.ExcPending
	if lW != 0 {
		goto a
	}
	lX = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if lX != 7 {
		goto J
	}
	lY = *(*int32)(unsafe.Add(a, uint32(d)+60))
	if lY != 1 {
		goto J
	}
	lZ = *(*int32)(unsafe.Add(a, uint32(d)+56))
	if uint32(lZ) < 3 {
		goto J
	}
	gm = *(*int32)(unsafe.Add(a, uint32(d)+52))
	l7 = int32(*(*uint8)(unsafe.Add(a, uint32(gm)+1)))
	if 25 < uint32((l7&223+-65)&255) {
		goto J
	}
	l8 = int32(*(*uint8)(unsafe.Add(a, uint32(gm)+2)))
	if l8 == 58 {
		goto aX
	}
J:
	bW = *(*int32)(unsafe.Add(a, uint32(d)+52))
	if bW == 0 {
		goto aX
	}
	l9 = *(*int32)(unsafe.Add(a, uint32(d)+60))
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = l9 + -1
	ma = *(*int32)(unsafe.Add(a, uint32(d)+56))
	bX = bW + ma
eC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(bX) <= uint32(bW) {
		gn = bX
		goto eD
	}
	bY = bX + -1
	mb = int32(*(*uint8)(unsafe.Add(a, uint32(bY))))
	if mb != 47 {
		bX = bY
		goto eC
	}
	mc = 0
	*(*uint8)(unsafe.Add(a, uint32(bY))) = uint8(mc)
	gn = bY
eD:
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = gn - bW
aX:
	f = 18
	goto b
eA:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bV + 1
	lR = *(*int32)(unsafe.Add(a, uint32(d)+84))
	m.StepsLeft = b - 1
	lS = Fn2249(m, aR, lR, 0)
	a = m.M
	b = m.StepsLeft
	lT = m.ExcPending
	if lT != 0 {
		goto a
	}
	f = 21
	goto b
N:
	m.StepsLeft = b - 1
	gq = Fn2262(m, l0, a8, 20)
	a = m.M
	b = m.StepsLeft
	mg = m.ExcPending
	if mg != 0 {
		goto a
	}
	if gq == 0 {
		f = 6
		goto b
	}
	g = gq
	goto c
bT:
	mi = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+64)))
	if mi != 1 {
		goto eE
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(e) <= uint32(a9) {
		c2 = a9
		goto an
	}
	mj = int32(*(*uint8)(unsafe.Add(a, uint32(a9))))
	if mj != 35 {
		c2 = a9
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = a9 + 1
	mk = *(*int32)(unsafe.Add(a, uint32(d)+84))
	m.StepsLeft = b - 1
	gr = Fn2281(m, l2, d, mk)
	a = m.M
	b = m.StepsLeft
	ml = m.ExcPending
	if ml != 0 {
		goto a
	}
	if gr != 0 {
		g = gr
		goto c
	}
	m.StepsLeft = b - 1
	gs = Fn2279(m, l2, d)
	a = m.M
	b = m.StepsLeft
	mm = m.ExcPending
	if mm != 0 {
		goto a
	}
	if gs != 0 {
		g = gs
		goto c
	}
	mn = *(*int32)(unsafe.Add(a, uint32(d)+84))
	m.StepsLeft = b - 1
	gt = Fn2278(m, cd, E, mn)
	a = m.M
	b = m.StepsLeft
	mo = m.ExcPending
	if mo != 0 {
		goto a
	}
	if gt != 0 {
		g = gt
		goto c
	}
	gu = 21
	mp = *(*int32)(unsafe.Add(a, uint32(aR)))
	if mp == 0 {
		f = gu
		goto b
	}
	mq = *(*int32)(unsafe.Add(a, uint32(d)+84))
	m.StepsLeft = b - 1
	mr = Fn2249(m, aR, mq, 0)
	a = m.M
	b = m.StepsLeft
	ms = m.ExcPending
	if ms != 0 {
		goto a
	}
	f = gu
	goto b
eE:
	mt = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if mt == 7 {
		goto eF
	}
	gv = 6
eG:
	f = gv
	goto b
eF:
	gv = 14
	goto eG
}
func Fn2532(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var dk, gm, B, dl, dm, dn, gn, do, b0, gp, gq, dp, gr, gs, b1, gt int32
	var dq, dr, gu, gv, ds, dt, du, dv, dw, dx, dy, gw, gx, ay, gy, b2 int32
	var gz, o, dz, k, gA, dA, z, by, az, bz, gB, gC, b3, dB, b4, b5 int32
	var dC, bA, gD, gE, dD, bB, dE, gF, bC, gG, gH, dF, bD, b6, gI, b7 int32
	var dG, bE, gJ, gK, dH, bF, dI, gL, b8, b9, dJ, bG, gM, gN, dK, bH int32
	var dL, gO, dM, dN, gP, bI, gQ, gR, dO, bJ, dP, gS, bK, gT, gU, dQ int32
	var bL, dR, gV, bM, gW, gX, dS, bN, dT, ca, dU, dV, C, D, E, F int32
	var G, e, d, b, p, aA, K, cb, dW, L, cc, dX, y, cd, dY, N int32
	var gY, gZ, aB, g0, g1, aC, g2, ce, dZ, g3, d0, d1, g4, g5, bO, bP int32
	var d2, g6, cf, d3, cg, d4, O, g7, g8, aD, g9, ha, aE, hb, ch, d5 int32
	var hc, d6, d7, hd, he, ci, d8, P, hf, hg, aF, hh, hi, aG, hj, cj int32
	var d9, hk, ea, eb, hl, hm, ck, ec, Q, hn, ho, aH, hp, hq, aI, hr int32
	var ed, ee, hs, ef, eg, ht, hu, cl, eh, R, hv, hw, aJ, hx, hy, aK int32
	var hz, cm, ei, hA, ej, ek, hB, hC, bQ, el, cn, em, en, eo, hD, co int32
	var ep, S, hE, hF, aL, hG, hH, aM, hI, eq, er, hJ, es, et, hK, hL int32
	var cp, eu, T, hM, hN, aN, hO, hP, aO, hQ, cq, ev, hR, ew, ex, hS int32
	var hT, bR, cr, ey, cs, ez, eA, eB, hU, ct, eC, cu, eD, U, hV, hW int32
	var aP, hX, hY, aQ, hZ, eE, eF, h0, eG, eH, h1, h2, cv, cw, bS, bT int32
	var eI, cx, eJ, V, h3, h4, aR, h5, h6, aS, h7, cy, eK, h8, eL, eM int32
	var h9, ia, eN, ib, cz, eO, W, ic, id, aT, ie, ig, aU, ih, cA, eP int32
	var ii, eQ, eR, ij, ik, cB, eS, X, il, im, aV, in, io, aW, ip, cC int32
	var eT, iq, eU, eV, ir, is, cD, eW, eX, it, iu, cE, eY, Y, iv, iw int32
	var aX, ix, iy, aY, iz, cF, eZ, iA, e0, e1, iB, iC, cG, e2, Z, iD int32
	var iE, aZ, iF, iG, a0, iH, cH, e3, iI, e4, e5, iJ, iK, cI, e6, cJ int32
	var e7, aa, iL, iM, a1, iN, iO, a2, iP, cK, e8, iQ, e9, fa, iR, iS int32
	var cL, fb, ab, iT, iU, a3, iV, iW, a4, iX, cM, fc, iY, fd, fe, iZ int32
	var i0, cN, ff, ac, i1, i2, a5, i3, i4, a6, i5, cO, fg, i6, fh, fi int32
	var i7, i8, bU, fj, cP, cQ, cR, fk, ad, i9, ja, a7, jb, jc, a8, jd int32
	var cS, fl, je, fm, fn, jf, jg, cT, fo, ae, jh, ji, a9, jj, jk, ba int32
	var jl, fp, fq, jm, fr, fs, jn, jo, cU, ft, af, jp, jq, bb, jr, js int32
	var bc, jt, cV, fu, ju, fv, fw, jv, jw, bd, fx, cW, cX, cY, fy, ag int32
	var jx, jy, be, jz, jA, bf, jB, cZ, fz, jC, fA, fB, jD, jE, c0, fC int32
	var ah, jF, jG, bg, jH, jI, bh, jJ, fD, fE, jK, fF, fG, jL, jM, c1 int32
	var fH, c2, fI, ai, jN, jO, bi, jP, jQ, bj, jR, c3, fJ, jS, fK, fL int32
	var jT, jU, c4, fM, aj, jV, jW, bk, jX, jY, bl, jZ, c5, fN, j0, fO int32
	var fP, j1, j2, c6, fQ, fR, j3, c7, fS, ak, j4, j5, bm, j6, j7, bn int32
	var j8, c8, fT, j9, fU, fV, ka, kb, I, kc, kd, bo, ke, kf, al, kg int32
	var fW, kh, fX, fY, ki, kj, am, A, an, fZ, kk, bV, bW, J, kl, km int32
	var bp, kn, ko, ao, kp, bX, kq, f0, kr, ks, c9, f1, f2, kt, da, f3 int32
	var ap, ku, kv, bq, kw, kx, br, ky, db, f4, kz, f5, f6, kA, kB, dc int32
	var f7, aq, kC, kD, bs, kE, kF, bt, kG, dd, f8, kH, f9, ga, kI, kJ int32
	var gb, ar, kK, kL, bu, kM, kN, bv, kO, de, gc, kP, gd, ge, kQ, kR int32
	var bY, kS, kT, bw, kU, kV, as, kW, gf, kX, gg, gh, kY, kZ, bx, k0 int32
	var u, v, w, x, l, n, f, g, h, i, j, at, au, av, aw, H int32
	var ax, gi, q, r, s, t, df, dg, dh, di, bZ, gj, gk, k1, gl, dj int32
	dk = 0
	gm = m.G0
	B = gm - 16
	m.G0 = B
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = dk
	dl = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	dm = -3
	if uint32(dm) < uint32(dl+dm) {
		goto aC
	}
	dn = 1
	m.StepsLeft = c - 1
	Fn3420(m, dn, 2)
	a = m.M
	c = m.StepsLeft
	gn = m.ExcPending
	if gn != 0 {
		goto a
	}
	do = 0
	dv = dn
	dw = dk
	dx = do
	dy = do
aD:
	m.StepsLeft = c - 1
	Fn3421(m, dv, dw, 0, dx, dy)
	a = m.M
	c = m.StepsLeft
	gw = m.ExcPending
	if gw != 0 {
		goto a
	}
	dj = B
o:
	m.G0 = dj + 16
	m.StepsLeft = c
	return
p:
	if -1 < ay {
		goto aE
	}
	m.StepsLeft = c - 1
	Fn3433(m, 2, 8555421, 0)
	a = m.M
	c = m.StepsLeft
	gy = m.ExcPending
	if gy != 0 {
		goto a
	}
	dj = B
	goto o
q:
	gx = *(*int32)(unsafe.Add(a, uint32(B)+8))
	ay = gx
	goto p
aC:
	b0 = l0 + 48
	gp = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if gp != 6 {
		goto aF
	}
	gq = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = gq
aG:
	if dl == 1 {
		goto q
	}
	b1 = l0 + 64
	gt = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if gt != 4 {
		goto aH
	}
	dq = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = dq
	ay = dq
	goto p
a:
	m.StepsLeft = c
	return
r:
	dv = 9
	dw = ds
	dx = dt
	dy = du
	goto aD
aF:
	dp = 1
	m.StepsLeft = c - 1
	gr = Fn3453(m, b0, B+12, dp)
	a = m.M
	c = m.StepsLeft
	gs = m.ExcPending
	if gs != 0 {
		goto a
	}
	if gr != 0 {
		goto aG
	}
	ds = dp
	dt = 4
	du = b0
	goto r
aH:
	dr = 2
	m.StepsLeft = c - 1
	gu = Fn3446(m, b1, B+8, dr)
	a = m.M
	c = m.StepsLeft
	gv = m.ExcPending
	if gv != 0 {
		goto a
	}
	if gu != 0 {
		goto q
	}
	ds = dr
	dt = 0
	du = b1
	goto r
aE:
	b2 = *(*int32)(unsafe.Add(a, uint32(B)+12))
	gz = *(*int32)(unsafe.Add(a, uint32(b2)+12))
	if ay != 0 {
		goto aI
	}
	o = gz
aJ:
	dz = o + 1
	m.StepsLeft = c - 1
	k = Fn5415(m, dz&-8+24)
	a = m.M
	c = m.StepsLeft
	gA = m.ExcPending
	if gA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = dz
	dA = 0
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = dA
	*(*int64)(unsafe.Add(a, uint32(k))) = 94489280513
	z = dA
aK:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	by = b2 + z
	az = int32(*(*int8)(unsafe.Add(a, uint32(by+16))))
	if 4294967269 < uint32(az|32+-123) {
		goto aL
	}
	if az != 0 {
		goto aM
	}
	if o == 0 {
		goto aN
	}
	b3 = k
aO:
	dB = 0
	*(*uint8)(unsafe.Add(a, uint32(b3)+16)) = uint8(dB)
	bZ = b3
	gj = B
	gk = dB
aP:
	*(*int32)(unsafe.Add(a, uint32(bZ)+12)) = gk
	*(*int32)(unsafe.Add(a, uint32(l1))) = bZ
	k1 = *(*int32)(unsafe.Add(a, uint32(bZ)+4))
	if k1&64 != 0 {
		goto aQ
	}
	gl = 262
aR:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = gl
	dj = gj
	goto o
aI:
	o = ay
	goto aJ
aL:
	if uint32(az+-97) < 26 {
		goto aS
	}
	b4 = az
aT:
	switch base.I32_extend8_s(b4) + -65 {
	case 0:
		goto aU
	default:
	case 4, 8, 14, 20:
		goto aV
	case 6, 10, 15:
		goto aW
	case 22:
		goto aX
	case 23:
		goto aY
	}
	C = z
	D = 0
	E = o
	F = k
f:
	G = C
	e = D
	d = E
	b = F
aZ:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	p = b2 + 16 + G
	aA = int32(*(*int8)(unsafe.Add(a, uint32(p))))
	if aA == 0 {
		goto s
	}
	if uint32(ay+-1) < uint32(e) {
		goto s
	}
	if 25 < uint32(aA|32+-97) {
		df = G
		dg = e
		dh = d
		di = b
		goto t
	}
	if uint32(aA+-97) < 26 {
		goto a0
	}
	K = aA
a1:
	if 1 <= G {
		goto a2
	}
	L = 0
a3:
	cc = base.I32_extend8_s(L)
	dX = base.I32_extend8_s(K)
	if K<<24 == 1124073472 {
		goto a4
	}
	if dX == cc {
		df = G
		dg = e
		dh = d
		di = b
		goto t
	}
a4:
	y = 0
	switch dX + -66 {
	case 0:
		goto a5
	case 1:
		goto a6
	case 2:
		goto a7
	default:
		q = e
		r = d
		s = b
		t = y
	case 4, 8, 10, 11, 12, 16:
		goto a8
	case 5:
		goto a9
	case 6:
		goto ba
	case 9:
		goto bb
	case 14:
		goto bc
	case 15:
		goto bd
	case 17:
		goto be
	case 18:
		goto bf
	case 20:
		goto bg
	case 21:
		goto bh
	case 22:
		goto bi
	case 23:
		goto bj
	case 24:
		goto bk
	}
d:
	df = t + G
	dg = q
	dh = r
	di = s
t:
	G = df + 1
	e = dg
	d = dh
	b = di
	goto aZ
aM:
	z = z + 1
	goto aK
aN:
	m.StepsLeft = c - 1
	bz = Fn5417(m, k, 24)
	a = m.M
	c = m.StepsLeft
	gB = m.ExcPending
	if gB != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(bz)+8)) = 4294967296
	gC = *(*int32)(unsafe.Add(a, uint32(bz)+4))
	*(*int32)(unsafe.Add(a, uint32(bz)+4)) = gC & -513
	b3 = bz
	goto aO
u:
	C = z + ca
	D = ca
	E = dU
	F = dV
	goto f
aV:
	if o != 0 {
		dS = o
		bN = k
		goto bl
	}
	m.StepsLeft = c - 1
	bM = Fn5417(m, k, 24)
	a = m.M
	c = m.StepsLeft
	gW = m.ExcPending
	if gW != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(bM)+8)) = 8589934592
	gX = *(*int32)(unsafe.Add(a, uint32(bM)+4))
	*(*int32)(unsafe.Add(a, uint32(bM)+4)) = gX & -513
	dS = 2
	bN = bM
bl:
	dT = 1
	*(*int32)(unsafe.Add(a, uint32(bN)+12)) = dT
	*(*uint8)(unsafe.Add(a, uint32(bN)+16)) = uint8(b4)
	ca = dT
	dU = dS
	dV = bN
	goto u
aY:
	if o != 0 {
		dQ = o
		bL = k
		goto bm
	}
	m.StepsLeft = c - 1
	bK = Fn5417(m, k, 24)
	a = m.M
	c = m.StepsLeft
	gT = m.ExcPending
	if gT != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(bK)+8)) = 8589934592
	gU = *(*int32)(unsafe.Add(a, uint32(bK)+4))
	*(*int32)(unsafe.Add(a, uint32(bK)+4)) = gU & -513
	dQ = 2
	bL = bK
bm:
	dR = 1
	*(*int32)(unsafe.Add(a, uint32(bL)+12)) = dR
	gV = 83
	*(*uint8)(unsafe.Add(a, uint32(bL)+16)) = uint8(gV)
	ca = dR
	dU = dQ
	dV = bL
	goto u
aX:
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(by+17))))
	if uint32(b8+-97) < 26 {
		goto bn
	}
	b9 = b8
bo:
	dJ = b9 & 255
	if dJ == 72 {
		goto v
	}
	if dJ != 82 {
		goto bp
	}
	if o != 0 {
		dK = o
		bH = k
		goto bq
	}
	m.StepsLeft = c - 1
	bG = Fn5417(m, k, 24)
	a = m.M
	c = m.StepsLeft
	gM = m.ExcPending
	if gM != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(bG)+8)) = 8589934592
	gN = *(*int32)(unsafe.Add(a, uint32(bG)+4))
	*(*int32)(unsafe.Add(a, uint32(bG)+4)) = gN & -513
	dK = 2
	bH = bG
bq:
	dL = 1
	*(*int32)(unsafe.Add(a, uint32(bH)+12)) = dL
	gO = 82
	*(*uint8)(unsafe.Add(a, uint32(bH)+16)) = uint8(gO)
	C = z + 2
	D = dL
	E = dK
	F = bH
	goto f
aW:
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(by+17))))
	if uint32(b7+-97) < 26 {
		goto br
	}
	dG = b7
bs:
	if dG != 78 {
		C = z
		D = 0
		E = o
		F = k
		goto f
	}
	if o != 0 {
		dH = o
		bF = k
		goto bt
	}
	m.StepsLeft = c - 1
	bE = Fn5417(m, k, 24)
	a = m.M
	c = m.StepsLeft
	gJ = m.ExcPending
	if gJ != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(bE)+8)) = 8589934592
	gK = *(*int32)(unsafe.Add(a, uint32(bE)+4))
	*(*int32)(unsafe.Add(a, uint32(bE)+4)) = gK & -513
	dH = 2
	bF = bE
bt:
	dI = 1
	*(*int32)(unsafe.Add(a, uint32(bF)+12)) = dI
	gL = 78
	*(*uint8)(unsafe.Add(a, uint32(bF)+16)) = uint8(gL)
	C = z + 2
	D = dI
	E = dH
	F = bF
	goto f
aU:
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(by+17))))
	if uint32(b5+-97) < 26 {
		goto bu
	}
	dC = b5
bv:
	if dC != 69 {
		goto bw
	}
	if o != 0 {
		dD = o
		bB = k
		goto bx
	}
	m.StepsLeft = c - 1
	bA = Fn5417(m, k, 24)
	a = m.M
	c = m.StepsLeft
	gD = m.ExcPending
	if gD != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(bA)+8)) = 8589934592
	gE = *(*int32)(unsafe.Add(a, uint32(bA)+4))
	*(*int32)(unsafe.Add(a, uint32(bA)+4)) = gE & -513
	dD = 2
	bB = bA
bx:
	dE = 1
	*(*int32)(unsafe.Add(a, uint32(bB)+12)) = dE
	gF = 69
	*(*uint8)(unsafe.Add(a, uint32(bB)+16)) = uint8(gF)
	C = z + 2
	D = dE
	E = dD
	F = bB
	goto f
aS:
	b4 = az & 95
	goto aT
bw:
	if o != 0 {
		dF = o
		bD = k
		goto by
	}
	m.StepsLeft = c - 1
	bC = Fn5417(m, k, 24)
	a = m.M
	c = m.StepsLeft
	gG = m.ExcPending
	if gG != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(bC)+8)) = 8589934592
	gH = *(*int32)(unsafe.Add(a, uint32(bC)+4))
	*(*int32)(unsafe.Add(a, uint32(bC)+4)) = gH & -513
	dF = 2
	bD = bC
by:
	b6 = 1
	*(*int32)(unsafe.Add(a, uint32(bD)+12)) = b6
	gI = 65
	*(*uint8)(unsafe.Add(a, uint32(bD)+16)) = uint8(gI)
	C = z + b6
	D = b6
	E = dF
	F = bD
	goto f
bu:
	dC = b5 & 95
	goto bv
br:
	dG = b7 & 95
	goto bs
v:
	if o != 0 {
		dO = o
		bJ = k
		goto bz
	}
	m.StepsLeft = c - 1
	bI = Fn5417(m, k, 24)
	a = m.M
	c = m.StepsLeft
	gQ = m.ExcPending
	if gQ != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(bI)+8)) = 8589934592
	gR = *(*int32)(unsafe.Add(a, uint32(bI)+4))
	*(*int32)(unsafe.Add(a, uint32(bI)+4)) = gR & -513
	dO = 2
	bJ = bI
bz:
	dP = 1
	*(*int32)(unsafe.Add(a, uint32(bJ)+12)) = dP
	gS = 87
	*(*uint8)(unsafe.Add(a, uint32(bJ)+16)) = uint8(gS)
	C = z + 2
	D = dP
	E = dO
	F = bJ
	goto f
bn:
	b9 = b8 & 95
	goto bo
bp:
	dM = 0
	dN = base.I32_extend8_s(b9)
	if 25 < uint32(dN|32+-97) {
		C = z
		D = dM
		E = o
		F = k
		goto f
	}
	gP = int32(*(*uint8)(unsafe.Add(a, uint32(dN)+uint32(_consts[62]))))
	if gP&1 == 0 {
		C = z
		D = dM
		E = o
		F = k
		goto f
	}
	goto v
g:
	gi = at + e
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = gi
	*(*uint8)(unsafe.Add(a, uint32(H+av)+16)) = uint8(au)
	q = gi
	r = aw
	s = H
	t = ax
	goto d
b:
	at = f
	au = g
	av = e
	aw = h
	H = i
	ax = j
	goto g
c:
	f = l
	g = n
	h = d
	i = b
	j = 0
	goto b
w:
	f = dZ
	g = cd
	h = N
	i = aC
	j = ce
	goto b
x:
	f = d5
	g = cg
	h = O
	i = aE
	j = ch
	goto b
y:
	f = d9
	g = ci
	h = P
	i = aG
	j = cj
	goto b
e:
	at = u
	au = v
	av = e
	aw = w
	H = x
	ax = 1
	goto g
z:
	u = ee
	v = ck
	w = Q
	x = aI
	goto e
A:
	f = ei
	g = cl
	h = R
	i = aK
	j = cm
	goto b
B:
	u = er
	v = co
	w = S
	x = aM
	goto e
C:
	f = ev
	g = cp
	h = T
	i = aO
	j = cq
	goto b
i:
	q = e
	r = d
	s = b
	t = 0
	goto d
D:
	u = eF
	v = cu
	w = U
	x = aQ
	goto e
E:
	f = eK
	g = cx
	h = V
	i = aS
	j = cy
	goto b
F:
	f = eP
	g = cz
	h = W
	i = aU
	j = cA
	goto b
G:
	f = eT
	g = cB
	h = X
	i = aW
	j = cC
	goto b
H:
	f = eZ
	g = cE
	h = Y
	i = aY
	j = cF
	goto b
I:
	f = e3
	g = cG
	h = Z
	i = a0
	j = cH
	goto b
J:
	f = e8
	g = cJ
	h = aa
	i = a2
	j = cK
	goto b
K:
	f = fc
	g = cL
	h = ab
	i = a4
	j = cM
	goto b
L:
	f = fg
	g = cN
	h = ac
	i = a6
	j = cO
	goto b
M:
	f = fl
	g = cR
	h = ad
	i = a8
	j = cS
	goto b
N:
	u = fq
	v = cT
	w = ae
	x = ba
	goto e
O:
	f = fu
	g = cU
	h = af
	i = bc
	j = cV
	goto b
P:
	f = fz
	g = cY
	h = ag
	i = bf
	j = cZ
	goto b
Q:
	u = fE
	v = c0
	w = ah
	x = bh
	goto e
R:
	f = fJ
	g = c2
	h = ai
	i = bj
	j = c3
	goto b
S:
	f = fN
	g = c4
	h = aj
	i = bl
	j = c5
	goto b
T:
	f = fT
	g = c7
	h = ak
	i = bn
	j = c8
	goto b
U:
	f = f4
	g = da
	h = ap
	i = br
	j = db
	goto b
V:
	f = f8
	g = dc
	h = aq
	i = bt
	j = dd
	goto b
s:
	if e == d {
		goto bA
	}
	bx = b
j:
	k0 = 0
	*(*uint8)(unsafe.Add(a, uint32(bx+e)+16)) = uint8(k0)
	bZ = bx
	gj = B
	gk = e
	goto aP
a0:
	K = aA & 95
	goto a1
a2:
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(p+-1))))
	if uint32(cb+-97) < 26 {
		goto bB
	}
	dW = cb
bC:
	L = dW
	goto a3
bB:
	dW = cb & 95
	goto bC
a8:
	gb = 1
	if uint32(e) < uint32(d) {
		l = gb
		n = K
		goto c
	}
	ar = d + 2
	kK = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if kK&64 != 0 {
		goto W
	}
	kL = *(*int32)(unsafe.Add(a, uint32(b)))
	if kL != 1 {
		goto W
	}
	m.StepsLeft = c - 1
	bu = Fn5417(m, b, ar&-8+24)
	a = m.M
	c = m.StepsLeft
	kM = m.ExcPending
	if kM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(bu)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(bu)+12)) = ar
	kN = *(*int32)(unsafe.Add(a, uint32(bu)+4))
	*(*int32)(unsafe.Add(a, uint32(bu)+4)) = kN & -513
	f = gb
	g = K
	h = ar
	i = bu
	j = 0
	goto b
bk:
	dc = 83
	f7 = 1
	if uint32(e) < uint32(d) {
		l = f7
		n = dc
		goto c
	}
	aq = d + 2
	kC = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if kC&64 != 0 {
		goto X
	}
	kD = *(*int32)(unsafe.Add(a, uint32(b)))
	if kD != 1 {
		goto X
	}
	m.StepsLeft = c - 1
	bs = Fn5417(m, b, aq&-8+24)
	a = m.M
	c = m.StepsLeft
	kE = m.ExcPending
	if kE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(bs)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(bs)+12)) = aq
	kF = *(*int32)(unsafe.Add(a, uint32(bs)+4))
	*(*int32)(unsafe.Add(a, uint32(bs)+4)) = kF & -513
	f = f7
	g = dc
	h = aq
	i = bs
	j = 0
	goto b
bj:
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(p+1))))
	if uint32(c9+-97) < 26 {
		goto bD
	}
	f1 = c9
bE:
	f2 = base.I32_extend8_s(f1)
	if 25 < uint32(f2|32+-97) {
		q = e
		r = d
		s = b
		t = y
		goto d
	}
	kt = int32(*(*uint8)(unsafe.Add(a, uint32(f2)+uint32(_consts[62]))))
	if kt&1 == 0 {
		q = e
		r = d
		s = b
		t = y
		goto d
	}
	da = 89
	f3 = 1
	if uint32(e) < uint32(d) {
		l = f3
		n = da
		goto c
	}
	ap = d + 2
	ku = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if ku&64 != 0 {
		goto Y
	}
	kv = *(*int32)(unsafe.Add(a, uint32(b)))
	if kv != 1 {
		goto Y
	}
	m.StepsLeft = c - 1
	bq = Fn5417(m, b, ap&-8+24)
	a = m.M
	c = m.StepsLeft
	kw = m.ExcPending
	if kw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(bq)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(bq)+12)) = ap
	kx = *(*int32)(unsafe.Add(a, uint32(bq)+4))
	*(*int32)(unsafe.Add(a, uint32(bq)+4)) = kx & -513
	f = f3
	g = da
	h = ap
	i = bq
	j = 0
	goto b
bi:
	if uint32(d) <= uint32(e) {
		goto bF
	}
	am = d
	A = b
k:
	an = e + 1
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = an
	fZ = A + 16
	kk = 75
	*(*uint8)(unsafe.Add(a, uint32(fZ+e))) = uint8(kk)
	bV = 83
	bW = 2
	if uint32(am) <= uint32(an) {
		goto bG
	}
	at = bW
	au = bV
	av = an
	aw = am
	H = A
	ax = 0
	goto g
bh:
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(p+1))))
	if uint32(c6+-97) < 26 {
		goto bH
	}
	fQ = c6
bI:
	fR = base.I32_extend8_s(fQ)
	if 25 < uint32(fR|32+-97) {
		q = e
		r = d
		s = b
		t = y
		goto d
	}
	j3 = int32(*(*uint8)(unsafe.Add(a, uint32(fR)+uint32(_consts[62]))))
	if j3&1 == 0 {
		q = e
		r = d
		s = b
		t = y
		goto d
	}
	c7 = 87
	fS = 1
	if uint32(e) < uint32(d) {
		l = fS
		n = c7
		goto c
	}
	ak = d + 2
	j4 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if j4&64 != 0 {
		goto Z
	}
	j5 = *(*int32)(unsafe.Add(a, uint32(b)))
	if j5 != 1 {
		goto Z
	}
	m.StepsLeft = c - 1
	bm = Fn5417(m, b, ak&-8+24)
	a = m.M
	c = m.StepsLeft
	j6 = m.ExcPending
	if j6 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(bm)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(bm)+12)) = ak
	j7 = *(*int32)(unsafe.Add(a, uint32(bm)+4))
	*(*int32)(unsafe.Add(a, uint32(bm)+4)) = j7 & -513
	f = fS
	g = c7
	h = ak
	i = bm
	j = 0
	goto b
bg:
	c4 = 70
	fM = 1
	if uint32(e) < uint32(d) {
		l = fM
		n = c4
		goto c
	}
	aj = d + 2
	jV = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if jV&64 != 0 {
		goto aa
	}
	jW = *(*int32)(unsafe.Add(a, uint32(b)))
	if jW != 1 {
		goto aa
	}
	m.StepsLeft = c - 1
	bk = Fn5417(m, b, aj&-8+24)
	a = m.M
	c = m.StepsLeft
	jX = m.ExcPending
	if jX != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(bk)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(bk)+12)) = aj
	jY = *(*int32)(unsafe.Add(a, uint32(bk)+4))
	*(*int32)(unsafe.Add(a, uint32(bk)+4)) = jY & -513
	f = fM
	g = c4
	h = aj
	i = bk
	j = 0
	goto b
bf:
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(p+1))))
	if uint32(bd+-97) < 26 {
		goto bJ
	}
	fx = bd
bK:
	switch fx&255 + -67 {
	case 0:
		goto bL
	default:
	case 5:
		goto bM
	case 6:
		goto bN
	}
h:
	c2 = 84
	fI = 1
	if uint32(e) < uint32(d) {
		l = fI
		n = c2
		goto c
	}
	ai = d + 2
	jN = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if jN&64 != 0 {
		goto ab
	}
	jO = *(*int32)(unsafe.Add(a, uint32(b)))
	if jO != 1 {
		goto ab
	}
	m.StepsLeft = c - 1
	bi = Fn5417(m, b, ai&-8+24)
	a = m.M
	c = m.StepsLeft
	jP = m.ExcPending
	if jP != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(bi)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(bi)+12)) = ai
	jQ = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	*(*int32)(unsafe.Add(a, uint32(bi)+4)) = jQ & -513
	f = fI
	g = c2
	h = ai
	i = bi
	j = 0
	goto b
be:
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(p+1))))
	if uint32(bU+-97) < 26 {
		goto bO
	}
	fj = bU
bP:
	switch fj&255 + -72 {
	case 0:
		goto bQ
	case 1:
		goto bR
	default:
	}
ac:
	cU = 83
	ft = 1
	if uint32(e) < uint32(d) {
		l = ft
		n = cU
		goto c
	}
	af = d + 2
	jp = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if jp&64 != 0 {
		goto ad
	}
	jq = *(*int32)(unsafe.Add(a, uint32(b)))
	if jq != 1 {
		goto ad
	}
	m.StepsLeft = c - 1
	bb = Fn5417(m, b, af&-8+24)
	a = m.M
	c = m.StepsLeft
	jr = m.ExcPending
	if jr != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(bb)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(bb)+12)) = af
	js = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	*(*int32)(unsafe.Add(a, uint32(bb)+4)) = js & -513
	f = ft
	g = cU
	h = af
	i = bb
	j = 0
	goto b
bd:
	cN = 75
	ff = 1
	if uint32(e) < uint32(d) {
		l = ff
		n = cN
		goto c
	}
	ac = d + 2
	i1 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if i1&64 != 0 {
		goto ae
	}
	i2 = *(*int32)(unsafe.Add(a, uint32(b)))
	if i2 != 1 {
		goto ae
	}
	m.StepsLeft = c - 1
	a5 = Fn5417(m, b, ac&-8+24)
	a = m.M
	c = m.StepsLeft
	i3 = m.ExcPending
	if i3 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(a5)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(a5)+12)) = ac
	i4 = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	*(*int32)(unsafe.Add(a, uint32(a5)+4)) = i4 & -513
	f = ff
	g = cN
	h = ac
	i = a5
	j = 0
	goto b
bc:
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(p+1))))
	if uint32(cI+-97) < 26 {
		goto bS
	}
	e6 = cI
bT:
	if e6 != 72 {
		goto bU
	}
	cJ = 70
	e7 = 1
	if uint32(e) < uint32(d) {
		l = e7
		n = cJ
		goto c
	}
	aa = d + 2
	iL = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if iL&64 != 0 {
		goto af
	}
	iM = *(*int32)(unsafe.Add(a, uint32(b)))
	if iM != 1 {
		goto af
	}
	m.StepsLeft = c - 1
	a1 = Fn5417(m, b, aa&-8+24)
	a = m.M
	c = m.StepsLeft
	iN = m.ExcPending
	if iN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(a1)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(a1)+12)) = aa
	iO = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	*(*int32)(unsafe.Add(a, uint32(a1)+4)) = iO & -513
	f = e7
	g = cJ
	h = aa
	i = a1
	j = 0
	goto b
bb:
	if L&255 == 67 {
		q = e
		r = d
		s = b
		t = y
		goto d
	}
	cG = 75
	e2 = 1
	if uint32(e) < uint32(d) {
		l = e2
		n = cG
		goto c
	}
	Z = d + 2
	iD = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if iD&64 != 0 {
		goto ag
	}
	iE = *(*int32)(unsafe.Add(a, uint32(b)))
	if iE != 1 {
		goto ag
	}
	m.StepsLeft = c - 1
	aZ = Fn5417(m, b, Z&-8+24)
	a = m.M
	c = m.StepsLeft
	iF = m.ExcPending
	if iF != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aZ)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(aZ)+12)) = Z
	iG = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	*(*int32)(unsafe.Add(a, uint32(aZ)+4)) = iG & -513
	f = e2
	g = cG
	h = Z
	i = aZ
	j = 0
	goto b
ba:
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(p+1))))
	if uint32(cD+-97) < 26 {
		goto bV
	}
	eW = cD
bW:
	eX = base.I32_extend8_s(eW)
	if 25 < uint32(eX|32+-97) {
		q = e
		r = d
		s = b
		t = y
		goto d
	}
	it = int32(*(*uint8)(unsafe.Add(a, uint32(eX)+uint32(_consts[62]))))
	if it&1 == 0 {
		q = e
		r = d
		s = b
		t = y
		goto d
	}
	if 25 < uint32(cc|32+-97) {
		goto bX
	}
	iu = int32(*(*uint8)(unsafe.Add(a, uint32(cc)+uint32(_consts[62]))))
	if iu&4 != 0 {
		q = e
		r = d
		s = b
		t = y
		goto d
	}
bX:
	cE = 72
	eY = 1
	if uint32(e) < uint32(d) {
		l = eY
		n = cE
		goto c
	}
	Y = d + 2
	iv = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if iv&64 != 0 {
		goto ah
	}
	iw = *(*int32)(unsafe.Add(a, uint32(b)))
	if iw != 1 {
		goto ah
	}
	m.StepsLeft = c - 1
	aX = Fn5417(m, b, Y&-8+24)
	a = m.M
	c = m.StepsLeft
	ix = m.ExcPending
	if ix != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aX)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(aX)+12)) = Y
	iy = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	*(*int32)(unsafe.Add(a, uint32(aX)+4)) = iy & -513
	f = eY
	g = cE
	h = Y
	i = aX
	j = 0
	goto b
a9:
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(p+1))))
	if uint32(bR+-97) < 26 {
		goto bY
	}
	cr = bR
bZ:
	ey = cr & 255
	if ey == 78 {
		goto b0
	}
	if ey != 72 {
		goto b1
	}
	if G < 3 {
		eA = 0
		goto b2
	}
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(p+-3))))
	if uint32(cs+-97) < 26 {
		goto b3
	}
	ez = cs
b4:
	eA = ez
b2:
	eB = base.I32_extend8_s(eA)
	if 25 < uint32(eB|32+-97) {
		goto b5
	}
	hU = int32(*(*uint8)(unsafe.Add(a, uint32(eB)+uint32(_consts[62]))))
	if hU&16 != 0 {
		goto i
	}
b5:
	if G < 4 {
		goto b6
	}
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(p+-4))))
	if uint32(ct+-97) < 26 {
		goto b7
	}
	eC = ct
b8:
	if eC == 72 {
		goto i
	}
b6:
	cu = 70
	eD = 1
	if uint32(e) < uint32(d) {
		u = eD
		v = cu
		w = d
		x = b
		goto e
	}
	U = d + 2
	hV = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if hV&64 != 0 {
		goto ai
	}
	hW = *(*int32)(unsafe.Add(a, uint32(b)))
	if hW != 1 {
		goto ai
	}
	m.StepsLeft = c - 1
	aP = Fn5417(m, b, U&-8+24)
	a = m.M
	c = m.StepsLeft
	hX = m.ExcPending
	if hX != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aP)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(aP)+12)) = U
	hY = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	*(*int32)(unsafe.Add(a, uint32(aP)+4)) = hY & -513
	u = eD
	v = cu
	w = U
	x = aP
	goto e
a7:
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(p+1))))
	if uint32(bQ+-97) < 26 {
		goto b9
	}
	el = bQ
ca:
	if el != 71 {
		goto l
	}
	if bQ != 0 {
		goto cb
	}
	en = 0
cc:
	eo = base.I32_extend8_s(en)
	if 25 < uint32(eo|32+-97) {
		goto l
	}
	hD = int32(*(*uint8)(unsafe.Add(a, uint32(eo)+uint32(_consts[62]))))
	if hD&8 == 0 {
		goto l
	}
	co = 74
	ep = 1
	if uint32(e) < uint32(d) {
		u = ep
		v = co
		w = d
		x = b
		goto e
	}
	S = d + 2
	hE = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if hE&64 != 0 {
		goto aj
	}
	hF = *(*int32)(unsafe.Add(a, uint32(b)))
	if hF != 1 {
		goto aj
	}
	m.StepsLeft = c - 1
	aL = Fn5417(m, b, S&-8+24)
	a = m.M
	c = m.StepsLeft
	hG = m.ExcPending
	if hG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aL)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(aL)+12)) = S
	hH = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	*(*int32)(unsafe.Add(a, uint32(aL)+4)) = hH & -513
	u = ep
	v = co
	w = S
	x = aL
	goto e
a6:
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(p+1))))
	if uint32(bO+-97) < 26 {
		goto cd
	}
	bP = bO
ce:
	d2 = base.I32_extend8_s(bP)
	if 25 < uint32(d2|32+-97) {
		goto ak
	}
	g6 = int32(*(*uint8)(unsafe.Add(a, uint32(d2)+uint32(_consts[62]))))
	if g6&8 == 0 {
		goto ak
	}
	if bO == 0 {
		goto m
	}
	if bP&127 != 73 {
		goto m
	}
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(p+2))))
	if uint32(cf+-97) < 26 {
		goto cf
	}
	d3 = cf
cg:
	if d3 != 65 {
		goto m
	}
	cg = 88
	d4 = 1
	if uint32(e) < uint32(d) {
		l = d4
		n = cg
		goto c
	}
	O = d + 2
	g7 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if g7&64 != 0 {
		goto al
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(b)))
	if g8 != 1 {
		goto al
	}
	m.StepsLeft = c - 1
	aD = Fn5417(m, b, O&-8+24)
	a = m.M
	c = m.StepsLeft
	g9 = m.ExcPending
	if g9 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aD)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(aD)+12)) = O
	ha = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = ha & -513
	f = d4
	g = cg
	h = O
	i = aD
	j = 0
	goto b
a5:
	if L&255 == 77 {
		q = e
		r = d
		s = b
		t = y
		goto d
	}
	cd = 66
	dY = 1
	if uint32(e) < uint32(d) {
		l = dY
		n = cd
		goto c
	}
	N = d + 2
	gY = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if gY&64 != 0 {
		goto am
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(b)))
	if gZ != 1 {
		goto am
	}
	m.StepsLeft = c - 1
	aB = Fn5417(m, b, N&-8+24)
	a = m.M
	c = m.StepsLeft
	g0 = m.ExcPending
	if g0 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aB)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(aB)+12)) = N
	g1 = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	*(*int32)(unsafe.Add(a, uint32(aB)+4)) = g1 & -513
	f = dY
	g = cd
	h = N
	i = aB
	j = 0
	goto b
am:
	m.StepsLeft = c - 1
	aC = Fn5415(m, N&-8+24)
	a = m.M
	c = m.StepsLeft
	g2 = m.ExcPending
	if g2 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aC)+12)) = N
	ce = 0
	*(*int32)(unsafe.Add(a, uint32(aC)+8)) = ce
	*(*int64)(unsafe.Add(a, uint32(aC))) = 94489280513
	dZ = 1
	g3 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	d0 = g3 + dZ
	if d0 == ce {
		goto ch
	}
	d1 = 16
	base.MemoryCopy(m, aC+d1, b+d1, d0)
ch:
	g4 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if g4&64 != 0 {
		goto w
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = g5 + -1
	goto w
ak:
	if bP&255 != 72 {
		goto ci
	}
	ck = 88
	ec = 1
	if uint32(e) < uint32(d) {
		u = ec
		v = ck
		w = d
		x = b
		goto e
	}
	Q = d + 2
	hn = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if hn&64 != 0 {
		goto an
	}
	ho = *(*int32)(unsafe.Add(a, uint32(b)))
	if ho != 1 {
		goto an
	}
	m.StepsLeft = c - 1
	aH = Fn5417(m, b, Q&-8+24)
	a = m.M
	c = m.StepsLeft
	hp = m.ExcPending
	if hp != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aH)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(aH)+12)) = Q
	hq = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	*(*int32)(unsafe.Add(a, uint32(aH)+4)) = hq & -513
	u = ec
	v = ck
	w = Q
	x = aH
	goto e
cd:
	bP = bO & 95
	goto ce
m:
	if L&255 == 83 {
		q = e
		r = d
		s = b
		t = y
		goto d
	}
	ci = 83
	d8 = 1
	if uint32(e) < uint32(d) {
		l = d8
		n = ci
		goto c
	}
	P = d + 2
	hf = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if hf&64 != 0 {
		goto ao
	}
	hg = *(*int32)(unsafe.Add(a, uint32(b)))
	if hg != 1 {
		goto ao
	}
	m.StepsLeft = c - 1
	aF = Fn5417(m, b, P&-8+24)
	a = m.M
	c = m.StepsLeft
	hh = m.ExcPending
	if hh != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aF)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(aF)+12)) = P
	hi = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	*(*int32)(unsafe.Add(a, uint32(aF)+4)) = hi & -513
	f = d8
	g = ci
	h = P
	i = aF
	j = 0
	goto b
cf:
	d3 = cf & 95
	goto cg
al:
	m.StepsLeft = c - 1
	aE = Fn5415(m, O&-8+24)
	a = m.M
	c = m.StepsLeft
	hb = m.ExcPending
	if hb != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aE)+12)) = O
	ch = 0
	*(*int32)(unsafe.Add(a, uint32(aE)+8)) = ch
	*(*int64)(unsafe.Add(a, uint32(aE))) = 94489280513
	d5 = 1
	hc = *(*int32)(unsafe.Add(a, uint32(b)+12))
	d6 = hc + d5
	if d6 == ch {
		goto cj
	}
	d7 = 16
	base.MemoryCopy(m, aE+d7, b+d7, d6)
cj:
	hd = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if hd&64 != 0 {
		goto x
	}
	he = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = he + -1
	goto x
ao:
	m.StepsLeft = c - 1
	aG = Fn5415(m, P&-8+24)
	a = m.M
	c = m.StepsLeft
	hj = m.ExcPending
	if hj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aG)+12)) = P
	cj = 0
	*(*int32)(unsafe.Add(a, uint32(aG)+8)) = cj
	*(*int64)(unsafe.Add(a, uint32(aG))) = 94489280513
	d9 = 1
	hk = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ea = hk + d9
	if ea == cj {
		goto ck
	}
	eb = 16
	base.MemoryCopy(m, aG+eb, b+eb, ea)
ck:
	hl = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if hl&64 != 0 {
		goto y
	}
	hm = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = hm + -1
	goto y
ci:
	cl = 75
	eh = 1
	if uint32(e) < uint32(d) {
		l = eh
		n = cl
		goto c
	}
	R = d + 2
	hv = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if hv&64 != 0 {
		goto ap
	}
	hw = *(*int32)(unsafe.Add(a, uint32(b)))
	if hw != 1 {
		goto ap
	}
	m.StepsLeft = c - 1
	aJ = Fn5417(m, b, R&-8+24)
	a = m.M
	c = m.StepsLeft
	hx = m.ExcPending
	if hx != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aJ)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(aJ)+12)) = R
	hy = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	*(*int32)(unsafe.Add(a, uint32(aJ)+4)) = hy & -513
	f = eh
	g = cl
	h = R
	i = aJ
	j = 0
	goto b
an:
	m.StepsLeft = c - 1
	aI = Fn5415(m, Q&-8+24)
	a = m.M
	c = m.StepsLeft
	hr = m.ExcPending
	if hr != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aI)+12)) = Q
	ed = 0
	*(*int32)(unsafe.Add(a, uint32(aI)+8)) = ed
	*(*int64)(unsafe.Add(a, uint32(aI))) = 94489280513
	ee = 1
	hs = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ef = hs + ee
	if ef == ed {
		goto cl
	}
	eg = 16
	base.MemoryCopy(m, aI+eg, b+eg, ef)
cl:
	ht = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if ht&64 != 0 {
		goto z
	}
	hu = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = hu + -1
	goto z
ap:
	m.StepsLeft = c - 1
	aK = Fn5415(m, R&-8+24)
	a = m.M
	c = m.StepsLeft
	hz = m.ExcPending
	if hz != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aK)+12)) = R
	cm = 0
	*(*int32)(unsafe.Add(a, uint32(aK)+8)) = cm
	*(*int64)(unsafe.Add(a, uint32(aK))) = 94489280513
	ei = 1
	hA = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ej = hA + ei
	if ej == cm {
		goto cm
	}
	ek = 16
	base.MemoryCopy(m, aK+ek, b+ek, ej)
cm:
	hB = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if hB&64 != 0 {
		goto A
	}
	hC = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = hC + -1
	goto A
l:
	cp = 84
	eu = 1
	if uint32(e) < uint32(d) {
		l = eu
		n = cp
		goto c
	}
	T = d + 2
	hM = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if hM&64 != 0 {
		goto aq
	}
	hN = *(*int32)(unsafe.Add(a, uint32(b)))
	if hN != 1 {
		goto aq
	}
	m.StepsLeft = c - 1
	aN = Fn5417(m, b, T&-8+24)
	a = m.M
	c = m.StepsLeft
	hO = m.ExcPending
	if hO != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aN)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(aN)+12)) = T
	hP = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	*(*int32)(unsafe.Add(a, uint32(aN)+4)) = hP & -513
	f = eu
	g = cp
	h = T
	i = aN
	j = 0
	goto b
b9:
	el = bQ & 95
	goto ca
cb:
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(p+2))))
	if uint32(cn+-97) < 26 {
		goto cn
	}
	em = cn
co:
	en = em
	goto cc
cn:
	em = cn & 95
	goto co
aj:
	m.StepsLeft = c - 1
	aM = Fn5415(m, S&-8+24)
	a = m.M
	c = m.StepsLeft
	hI = m.ExcPending
	if hI != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aM)+12)) = S
	eq = 0
	*(*int32)(unsafe.Add(a, uint32(aM)+8)) = eq
	*(*int64)(unsafe.Add(a, uint32(aM))) = 94489280513
	er = 1
	hJ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	es = hJ + er
	if es == eq {
		goto cp
	}
	et = 16
	base.MemoryCopy(m, aM+et, b+et, es)
cp:
	hK = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if hK&64 != 0 {
		goto B
	}
	hL = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = hL + -1
	goto B
aq:
	m.StepsLeft = c - 1
	aO = Fn5415(m, T&-8+24)
	a = m.M
	c = m.StepsLeft
	hQ = m.ExcPending
	if hQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aO)+12)) = T
	cq = 0
	*(*int32)(unsafe.Add(a, uint32(aO)+8)) = cq
	*(*int64)(unsafe.Add(a, uint32(aO))) = 94489280513
	ev = 1
	hR = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ew = hR + ev
	if ew == cq {
		goto cq
	}
	ex = 16
	base.MemoryCopy(m, aO+ex, b+ex, ew)
cq:
	hS = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if hS&64 != 0 {
		goto C
	}
	hT = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = hT + -1
	goto C
b1:
	eN = base.I32_extend8_s(cr)
	if 25 < uint32(eN|32+-97) {
		goto n
	}
	if L&255 == 71 {
		goto n
	}
	ib = int32(*(*uint8)(unsafe.Add(a, uint32(eN)+uint32(_consts[62]))))
	if ib&8 == 0 {
		goto n
	}
	cz = 74
	eO = 1
	if uint32(e) < uint32(d) {
		l = eO
		n = cz
		goto c
	}
	W = d + 2
	ic = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if ic&64 != 0 {
		goto ar
	}
	id = *(*int32)(unsafe.Add(a, uint32(b)))
	if id != 1 {
		goto ar
	}
	m.StepsLeft = c - 1
	aT = Fn5417(m, b, W&-8+24)
	a = m.M
	c = m.StepsLeft
	ie = m.ExcPending
	if ie != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aT)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(aT)+12)) = W
	ig = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	*(*int32)(unsafe.Add(a, uint32(aT)+4)) = ig & -513
	f = eO
	g = cz
	h = W
	i = aT
	j = 0
	goto b
b0:
	if bR == 0 {
		q = e
		r = d
		s = b
		t = y
		goto d
	}
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(p+2))))
	if uint32(cv+-97) < 26 {
		goto cr
	}
	cw = cv
cs:
	if 25 < uint32(base.I32_extend8_s(cw)|32+-97) {
		q = e
		r = d
		s = b
		t = y
		goto d
	}
	if cw<<24 != 1157627904 {
		goto ct
	}
	bS = 0
cu:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bT = int32(*(*int8)(unsafe.Add(a, uint32(p+bS))))
	if bT == 0 {
		goto cv
	}
	if uint32(bS) < 3 {
		bS = bS + 1
		goto cu
	}
cv:
	if uint32(bT+-97) < 26 {
		goto cw
	}
	eI = bT
cx:
	if eI == 68 {
		goto i
	}
ct:
	cx = 75
	eJ = 1
	if uint32(e) < uint32(d) {
		l = eJ
		n = cx
		goto c
	}
	V = d + 2
	h3 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if h3&64 != 0 {
		goto as
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(b)))
	if h4 != 1 {
		goto as
	}
	m.StepsLeft = c - 1
	aR = Fn5417(m, b, V&-8+24)
	a = m.M
	c = m.StepsLeft
	h5 = m.ExcPending
	if h5 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aR)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(aR)+12)) = V
	h6 = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	*(*int32)(unsafe.Add(a, uint32(aR)+4)) = h6 & -513
	f = eJ
	g = cx
	h = V
	i = aR
	j = 0
	goto b
bY:
	cr = bR & 95
	goto bZ
b3:
	ez = cs & 95
	goto b4
b7:
	eC = ct & 95
	goto b8
ai:
	m.StepsLeft = c - 1
	aQ = Fn5415(m, U&-8+24)
	a = m.M
	c = m.StepsLeft
	hZ = m.ExcPending
	if hZ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aQ)+12)) = U
	eE = 0
	*(*int32)(unsafe.Add(a, uint32(aQ)+8)) = eE
	*(*int64)(unsafe.Add(a, uint32(aQ))) = 94489280513
	eF = 1
	h0 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	eG = h0 + eF
	if eG == eE {
		goto cy
	}
	eH = 16
	base.MemoryCopy(m, aQ+eH, b+eH, eG)
cy:
	h1 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if h1&64 != 0 {
		goto D
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = h2 + -1
	goto D
cr:
	cw = cv & 95
	goto cs
cw:
	eI = bT & 95
	goto cx
as:
	m.StepsLeft = c - 1
	aS = Fn5415(m, V&-8+24)
	a = m.M
	c = m.StepsLeft
	h7 = m.ExcPending
	if h7 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aS)+12)) = V
	cy = 0
	*(*int32)(unsafe.Add(a, uint32(aS)+8)) = cy
	*(*int64)(unsafe.Add(a, uint32(aS))) = 94489280513
	eK = 1
	h8 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	eL = h8 + eK
	if eL == cy {
		goto cz
	}
	eM = 16
	base.MemoryCopy(m, aS+eM, b+eM, eL)
cz:
	h9 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if h9&64 != 0 {
		goto E
	}
	ia = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = ia + -1
	goto E
n:
	cB = 75
	eS = 1
	if uint32(e) < uint32(d) {
		l = eS
		n = cB
		goto c
	}
	X = d + 2
	il = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if il&64 != 0 {
		goto at
	}
	im = *(*int32)(unsafe.Add(a, uint32(b)))
	if im != 1 {
		goto at
	}
	m.StepsLeft = c - 1
	aV = Fn5417(m, b, X&-8+24)
	a = m.M
	c = m.StepsLeft
	in = m.ExcPending
	if in != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aV)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(aV)+12)) = X
	io = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	*(*int32)(unsafe.Add(a, uint32(aV)+4)) = io & -513
	f = eS
	g = cB
	h = X
	i = aV
	j = 0
	goto b
ar:
	m.StepsLeft = c - 1
	aU = Fn5415(m, W&-8+24)
	a = m.M
	c = m.StepsLeft
	ih = m.ExcPending
	if ih != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aU)+12)) = W
	cA = 0
	*(*int32)(unsafe.Add(a, uint32(aU)+8)) = cA
	*(*int64)(unsafe.Add(a, uint32(aU))) = 94489280513
	eP = 1
	ii = *(*int32)(unsafe.Add(a, uint32(b)+12))
	eQ = ii + eP
	if eQ == cA {
		goto cA
	}
	eR = 16
	base.MemoryCopy(m, aU+eR, b+eR, eQ)
cA:
	ij = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if ij&64 != 0 {
		goto F
	}
	ik = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = ik + -1
	goto F
at:
	m.StepsLeft = c - 1
	aW = Fn5415(m, X&-8+24)
	a = m.M
	c = m.StepsLeft
	ip = m.ExcPending
	if ip != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aW)+12)) = X
	cC = 0
	*(*int32)(unsafe.Add(a, uint32(aW)+8)) = cC
	*(*int64)(unsafe.Add(a, uint32(aW))) = 94489280513
	eT = 1
	iq = *(*int32)(unsafe.Add(a, uint32(b)+12))
	eU = iq + eT
	if eU == cC {
		goto cB
	}
	eV = 16
	base.MemoryCopy(m, aW+eV, b+eV, eU)
cB:
	ir = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if ir&64 != 0 {
		goto G
	}
	is = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = is + -1
	goto G
bV:
	eW = cD & 95
	goto bW
ah:
	m.StepsLeft = c - 1
	aY = Fn5415(m, Y&-8+24)
	a = m.M
	c = m.StepsLeft
	iz = m.ExcPending
	if iz != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aY)+12)) = Y
	cF = 0
	*(*int32)(unsafe.Add(a, uint32(aY)+8)) = cF
	*(*int64)(unsafe.Add(a, uint32(aY))) = 94489280513
	eZ = 1
	iA = *(*int32)(unsafe.Add(a, uint32(b)+12))
	e0 = iA + eZ
	if e0 == cF {
		goto cC
	}
	e1 = 16
	base.MemoryCopy(m, aY+e1, b+e1, e0)
cC:
	iB = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if iB&64 != 0 {
		goto H
	}
	iC = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = iC + -1
	goto H
ag:
	m.StepsLeft = c - 1
	a0 = Fn5415(m, Z&-8+24)
	a = m.M
	c = m.StepsLeft
	iH = m.ExcPending
	if iH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(a0)+12)) = Z
	cH = 0
	*(*int32)(unsafe.Add(a, uint32(a0)+8)) = cH
	*(*int64)(unsafe.Add(a, uint32(a0))) = 94489280513
	e3 = 1
	iI = *(*int32)(unsafe.Add(a, uint32(b)+12))
	e4 = iI + e3
	if e4 == cH {
		goto cD
	}
	e5 = 16
	base.MemoryCopy(m, a0+e5, b+e5, e4)
cD:
	iJ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if iJ&64 != 0 {
		goto I
	}
	iK = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = iK + -1
	goto I
bU:
	cL = 80
	fb = 1
	if uint32(e) < uint32(d) {
		l = fb
		n = cL
		goto c
	}
	ab = d + 2
	iT = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if iT&64 != 0 {
		goto au
	}
	iU = *(*int32)(unsafe.Add(a, uint32(b)))
	if iU != 1 {
		goto au
	}
	m.StepsLeft = c - 1
	a3 = Fn5417(m, b, ab&-8+24)
	a = m.M
	c = m.StepsLeft
	iV = m.ExcPending
	if iV != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(a3)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(a3)+12)) = ab
	iW = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	*(*int32)(unsafe.Add(a, uint32(a3)+4)) = iW & -513
	f = fb
	g = cL
	h = ab
	i = a3
	j = 0
	goto b
bS:
	e6 = cI & 95
	goto bT
af:
	m.StepsLeft = c - 1
	a2 = Fn5415(m, aa&-8+24)
	a = m.M
	c = m.StepsLeft
	iP = m.ExcPending
	if iP != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(a2)+12)) = aa
	cK = 0
	*(*int32)(unsafe.Add(a, uint32(a2)+8)) = cK
	*(*int64)(unsafe.Add(a, uint32(a2))) = 94489280513
	e8 = 1
	iQ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	e9 = iQ + e8
	if e9 == cK {
		goto cE
	}
	fa = 16
	base.MemoryCopy(m, a2+fa, b+fa, e9)
cE:
	iR = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if iR&64 != 0 {
		goto J
	}
	iS = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = iS + -1
	goto J
au:
	m.StepsLeft = c - 1
	a4 = Fn5415(m, ab&-8+24)
	a = m.M
	c = m.StepsLeft
	iX = m.ExcPending
	if iX != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(a4)+12)) = ab
	cM = 0
	*(*int32)(unsafe.Add(a, uint32(a4)+8)) = cM
	*(*int64)(unsafe.Add(a, uint32(a4))) = 94489280513
	fc = 1
	iY = *(*int32)(unsafe.Add(a, uint32(b)+12))
	fd = iY + fc
	if fd == cM {
		goto cF
	}
	fe = 16
	base.MemoryCopy(m, a4+fe, b+fe, fd)
cF:
	iZ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if iZ&64 != 0 {
		goto K
	}
	i0 = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = i0 + -1
	goto K
ae:
	m.StepsLeft = c - 1
	a6 = Fn5415(m, ac&-8+24)
	a = m.M
	c = m.StepsLeft
	i5 = m.ExcPending
	if i5 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(a6)+12)) = ac
	cO = 0
	*(*int32)(unsafe.Add(a, uint32(a6)+8)) = cO
	*(*int64)(unsafe.Add(a, uint32(a6))) = 94489280513
	fg = 1
	i6 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	fh = i6 + fg
	if fh == cO {
		goto cG
	}
	fi = 16
	base.MemoryCopy(m, a6+fi, b+fi, fh)
cG:
	i7 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if i7&64 != 0 {
		goto L
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = i8 + -1
	goto L
bQ:
	cT = 88
	fo = 1
	if uint32(e) < uint32(d) {
		u = fo
		v = cT
		w = d
		x = b
		goto e
	}
	ae = d + 2
	jh = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if jh&64 != 0 {
		goto av
	}
	ji = *(*int32)(unsafe.Add(a, uint32(b)))
	if ji != 1 {
		goto av
	}
	m.StepsLeft = c - 1
	a9 = Fn5417(m, b, ae&-8+24)
	a = m.M
	c = m.StepsLeft
	jj = m.ExcPending
	if jj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(a9)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(a9)+12)) = ae
	jk = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	*(*int32)(unsafe.Add(a, uint32(a9)+4)) = jk & -513
	u = fo
	v = cT
	w = ae
	x = a9
	goto e
bR:
	if bU == 0 {
		goto ac
	}
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(p+2))))
	if uint32(cP+-97) < 26 {
		goto cH
	}
	cQ = cP
cI:
	if cQ&255 == 79 {
		goto cJ
	}
	if base.I32_extend8_s(cQ) != 65 {
		goto ac
	}
cJ:
	cR = 88
	fk = 1
	if uint32(e) < uint32(d) {
		l = fk
		n = cR
		goto c
	}
	ad = d + 2
	i9 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if i9&64 != 0 {
		goto aw
	}
	ja = *(*int32)(unsafe.Add(a, uint32(b)))
	if ja != 1 {
		goto aw
	}
	m.StepsLeft = c - 1
	a7 = Fn5417(m, b, ad&-8+24)
	a = m.M
	c = m.StepsLeft
	jb = m.ExcPending
	if jb != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(a7)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(a7)+12)) = ad
	jc = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	*(*int32)(unsafe.Add(a, uint32(a7)+4)) = jc & -513
	f = fk
	g = cR
	h = ad
	i = a7
	j = 0
	goto b
bO:
	fj = bU & 95
	goto bP
cH:
	cQ = cP & 95
	goto cI
aw:
	m.StepsLeft = c - 1
	a8 = Fn5415(m, ad&-8+24)
	a = m.M
	c = m.StepsLeft
	jd = m.ExcPending
	if jd != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(a8)+12)) = ad
	cS = 0
	*(*int32)(unsafe.Add(a, uint32(a8)+8)) = cS
	*(*int64)(unsafe.Add(a, uint32(a8))) = 94489280513
	fl = 1
	je = *(*int32)(unsafe.Add(a, uint32(b)+12))
	fm = je + fl
	if fm == cS {
		goto cK
	}
	fn = 16
	base.MemoryCopy(m, a8+fn, b+fn, fm)
cK:
	jf = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if jf&64 != 0 {
		goto M
	}
	jg = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = jg + -1
	goto M
av:
	m.StepsLeft = c - 1
	ba = Fn5415(m, ae&-8+24)
	a = m.M
	c = m.StepsLeft
	jl = m.ExcPending
	if jl != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(ba)+12)) = ae
	fp = 0
	*(*int32)(unsafe.Add(a, uint32(ba)+8)) = fp
	*(*int64)(unsafe.Add(a, uint32(ba))) = 94489280513
	fq = 1
	jm = *(*int32)(unsafe.Add(a, uint32(b)+12))
	fr = jm + fq
	if fr == fp {
		goto cL
	}
	fs = 16
	base.MemoryCopy(m, ba+fs, b+fs, fr)
cL:
	jn = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if jn&64 != 0 {
		goto N
	}
	jo = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = jo + -1
	goto N
ad:
	m.StepsLeft = c - 1
	bc = Fn5415(m, af&-8+24)
	a = m.M
	c = m.StepsLeft
	jt = m.ExcPending
	if jt != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(bc)+12)) = af
	cV = 0
	*(*int32)(unsafe.Add(a, uint32(bc)+8)) = cV
	*(*int64)(unsafe.Add(a, uint32(bc))) = 94489280513
	fu = 1
	ju = *(*int32)(unsafe.Add(a, uint32(b)+12))
	fv = ju + fu
	if fv == cV {
		goto cM
	}
	fw = 16
	base.MemoryCopy(m, bc+fw, b+fw, fv)
cM:
	jv = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if jv&64 != 0 {
		goto O
	}
	jw = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = jw + -1
	goto O
bL:
	if bd == 0 {
		goto h
	}
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(p+2))))
	if uint32(c1+-97) < 26 {
		goto cN
	}
	fH = c1
cO:
	if fH == 72 {
		q = e
		r = d
		s = b
		t = y
		goto d
	}
	goto h
bM:
	c0 = 48
	fC = 1
	if uint32(e) < uint32(d) {
		u = fC
		v = c0
		w = d
		x = b
		goto e
	}
	ah = d + 2
	jF = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if jF&64 != 0 {
		goto ax
	}
	jG = *(*int32)(unsafe.Add(a, uint32(b)))
	if jG != 1 {
		goto ax
	}
	m.StepsLeft = c - 1
	bg = Fn5417(m, b, ah&-8+24)
	a = m.M
	c = m.StepsLeft
	jH = m.ExcPending
	if jH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(bg)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(bg)+12)) = ah
	jI = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	*(*int32)(unsafe.Add(a, uint32(bg)+4)) = jI & -513
	u = fC
	v = c0
	w = ah
	x = bg
	goto e
bN:
	if bd == 0 {
		goto h
	}
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(p+2))))
	if uint32(cW+-97) < 26 {
		goto cP
	}
	cX = cW
cQ:
	if cX&255 == 79 {
		goto cR
	}
	if base.I32_extend8_s(cX) != 65 {
		goto h
	}
cR:
	cY = 88
	fy = 1
	if uint32(e) < uint32(d) {
		l = fy
		n = cY
		goto c
	}
	ag = d + 2
	jx = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if jx&64 != 0 {
		goto ay
	}
	jy = *(*int32)(unsafe.Add(a, uint32(b)))
	if jy != 1 {
		goto ay
	}
	m.StepsLeft = c - 1
	be = Fn5417(m, b, ag&-8+24)
	a = m.M
	c = m.StepsLeft
	jz = m.ExcPending
	if jz != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(be)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(be)+12)) = ag
	jA = *(*int32)(unsafe.Add(a, uint32(be)+4))
	*(*int32)(unsafe.Add(a, uint32(be)+4)) = jA & -513
	f = fy
	g = cY
	h = ag
	i = be
	j = 0
	goto b
bJ:
	fx = bd & 95
	goto bK
cP:
	cX = cW & 95
	goto cQ
ay:
	m.StepsLeft = c - 1
	bf = Fn5415(m, ag&-8+24)
	a = m.M
	c = m.StepsLeft
	jB = m.ExcPending
	if jB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(bf)+12)) = ag
	cZ = 0
	*(*int32)(unsafe.Add(a, uint32(bf)+8)) = cZ
	*(*int64)(unsafe.Add(a, uint32(bf))) = 94489280513
	fz = 1
	jC = *(*int32)(unsafe.Add(a, uint32(b)+12))
	fA = jC + fz
	if fA == cZ {
		goto cS
	}
	fB = 16
	base.MemoryCopy(m, bf+fB, b+fB, fA)
cS:
	jD = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if jD&64 != 0 {
		goto P
	}
	jE = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = jE + -1
	goto P
ax:
	m.StepsLeft = c - 1
	bh = Fn5415(m, ah&-8+24)
	a = m.M
	c = m.StepsLeft
	jJ = m.ExcPending
	if jJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(bh)+12)) = ah
	fD = 0
	*(*int32)(unsafe.Add(a, uint32(bh)+8)) = fD
	*(*int64)(unsafe.Add(a, uint32(bh))) = 94489280513
	fE = 1
	jK = *(*int32)(unsafe.Add(a, uint32(b)+12))
	fF = jK + fE
	if fF == fD {
		goto cT
	}
	fG = 16
	base.MemoryCopy(m, bh+fG, b+fG, fF)
cT:
	jL = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if jL&64 != 0 {
		goto Q
	}
	jM = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = jM + -1
	goto Q
cN:
	fH = c1 & 95
	goto cO
ab:
	m.StepsLeft = c - 1
	bj = Fn5415(m, ai&-8+24)
	a = m.M
	c = m.StepsLeft
	jR = m.ExcPending
	if jR != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(bj)+12)) = ai
	c3 = 0
	*(*int32)(unsafe.Add(a, uint32(bj)+8)) = c3
	*(*int64)(unsafe.Add(a, uint32(bj))) = 94489280513
	fJ = 1
	jS = *(*int32)(unsafe.Add(a, uint32(b)+12))
	fK = jS + fJ
	if fK == c3 {
		goto cU
	}
	fL = 16
	base.MemoryCopy(m, bj+fL, b+fL, fK)
cU:
	jT = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if jT&64 != 0 {
		goto R
	}
	jU = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = jU + -1
	goto R
aa:
	m.StepsLeft = c - 1
	bl = Fn5415(m, aj&-8+24)
	a = m.M
	c = m.StepsLeft
	jZ = m.ExcPending
	if jZ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(bl)+12)) = aj
	c5 = 0
	*(*int32)(unsafe.Add(a, uint32(bl)+8)) = c5
	*(*int64)(unsafe.Add(a, uint32(bl))) = 94489280513
	fN = 1
	j0 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	fO = j0 + fN
	if fO == c5 {
		goto cV
	}
	fP = 16
	base.MemoryCopy(m, bl+fP, b+fP, fO)
cV:
	j1 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if j1&64 != 0 {
		goto S
	}
	j2 = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = j2 + -1
	goto S
bH:
	fQ = c6 & 95
	goto bI
Z:
	m.StepsLeft = c - 1
	bn = Fn5415(m, ak&-8+24)
	a = m.M
	c = m.StepsLeft
	j8 = m.ExcPending
	if j8 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(bn)+12)) = ak
	c8 = 0
	*(*int32)(unsafe.Add(a, uint32(bn)+8)) = c8
	*(*int64)(unsafe.Add(a, uint32(bn))) = 94489280513
	fT = 1
	j9 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	fU = j9 + fT
	if fU == c8 {
		goto cW
	}
	fV = 16
	base.MemoryCopy(m, bn+fV, b+fV, fU)
cW:
	ka = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if ka&64 != 0 {
		goto T
	}
	kb = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = kb + -1
	goto T
bF:
	I = d + 2
	kc = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if kc&64 != 0 {
		goto az
	}
	kd = *(*int32)(unsafe.Add(a, uint32(b)))
	if kd != 1 {
		goto az
	}
	m.StepsLeft = c - 1
	bo = Fn5417(m, b, I&-8+24)
	a = m.M
	c = m.StepsLeft
	ke = m.ExcPending
	if ke != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(bo)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(bo)+12)) = I
	kf = *(*int32)(unsafe.Add(a, uint32(bo)+4))
	*(*int32)(unsafe.Add(a, uint32(bo)+4)) = kf & -513
	am = I
	A = bo
	goto k
az:
	m.StepsLeft = c - 1
	al = Fn5415(m, I&-8+24)
	a = m.M
	c = m.StepsLeft
	kg = m.ExcPending
	if kg != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = I
	fW = 0
	*(*int32)(unsafe.Add(a, uint32(al)+8)) = fW
	*(*int64)(unsafe.Add(a, uint32(al))) = 94489280513
	kh = *(*int32)(unsafe.Add(a, uint32(b)+12))
	fX = kh + 1
	if fX == fW {
		goto cX
	}
	fY = 16
	base.MemoryCopy(m, al+fY, b+fY, fX)
cX:
	ki = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if ki&64 != 0 {
		am = I
		A = al
		goto k
	}
	kj = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = kj + -1
	am = I
	A = al
	goto k
bG:
	J = am + 2
	kl = int32(*(*uint8)(unsafe.Add(a, uint32(A)+4)))
	if kl&64 != 0 {
		goto aA
	}
	km = *(*int32)(unsafe.Add(a, uint32(A)))
	if km != 1 {
		goto aA
	}
	m.StepsLeft = c - 1
	bp = Fn5417(m, A, J&-8+24)
	a = m.M
	c = m.StepsLeft
	kn = m.ExcPending
	if kn != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(bp)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(bp)+12)) = J
	ko = *(*int32)(unsafe.Add(a, uint32(bp)+4))
	*(*int32)(unsafe.Add(a, uint32(bp)+4)) = ko & -513
	at = bW
	au = bV
	av = an
	aw = J
	H = bp
	ax = 0
	goto g
aA:
	m.StepsLeft = c - 1
	ao = Fn5415(m, J&-8+24)
	a = m.M
	c = m.StepsLeft
	kp = m.ExcPending
	if kp != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(ao)+12)) = J
	bX = 0
	*(*int32)(unsafe.Add(a, uint32(ao)+8)) = bX
	*(*int64)(unsafe.Add(a, uint32(ao))) = 94489280513
	kq = *(*int32)(unsafe.Add(a, uint32(A)+12))
	f0 = kq + 1
	if f0 == bX {
		goto cY
	}
	base.MemoryCopy(m, ao+16, fZ, f0)
cY:
	kr = int32(*(*uint8)(unsafe.Add(a, uint32(A)+4)))
	if kr&64 != 0 {
		at = bW
		au = bV
		av = an
		aw = J
		H = ao
		ax = bX
		goto g
	}
	ks = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = ks + -1
	at = bW
	au = bV
	av = an
	aw = J
	H = ao
	ax = bX
	goto g
bD:
	f1 = c9 & 95
	goto bE
Y:
	m.StepsLeft = c - 1
	br = Fn5415(m, ap&-8+24)
	a = m.M
	c = m.StepsLeft
	ky = m.ExcPending
	if ky != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(br)+12)) = ap
	db = 0
	*(*int32)(unsafe.Add(a, uint32(br)+8)) = db
	*(*int64)(unsafe.Add(a, uint32(br))) = 94489280513
	f4 = 1
	kz = *(*int32)(unsafe.Add(a, uint32(b)+12))
	f5 = kz + f4
	if f5 == db {
		goto cZ
	}
	f6 = 16
	base.MemoryCopy(m, br+f6, b+f6, f5)
cZ:
	kA = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if kA&64 != 0 {
		goto U
	}
	kB = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = kB + -1
	goto U
X:
	m.StepsLeft = c - 1
	bt = Fn5415(m, aq&-8+24)
	a = m.M
	c = m.StepsLeft
	kG = m.ExcPending
	if kG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(bt)+12)) = aq
	dd = 0
	*(*int32)(unsafe.Add(a, uint32(bt)+8)) = dd
	*(*int64)(unsafe.Add(a, uint32(bt))) = 94489280513
	f8 = 1
	kH = *(*int32)(unsafe.Add(a, uint32(b)+12))
	f9 = kH + f8
	if f9 == dd {
		goto c0
	}
	ga = 16
	base.MemoryCopy(m, bt+ga, b+ga, f9)
c0:
	kI = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if kI&64 != 0 {
		goto V
	}
	kJ = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = kJ + -1
	goto V
W:
	m.StepsLeft = c - 1
	bv = Fn5415(m, ar&-8+24)
	a = m.M
	c = m.StepsLeft
	kO = m.ExcPending
	if kO != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(bv)+12)) = ar
	de = 0
	*(*int32)(unsafe.Add(a, uint32(bv)+8)) = de
	*(*int64)(unsafe.Add(a, uint32(bv))) = 94489280513
	gc = 1
	kP = *(*int32)(unsafe.Add(a, uint32(b)+12))
	gd = kP + gc
	if gd == de {
		goto c1
	}
	ge = 16
	base.MemoryCopy(m, bv+ge, b+ge, gd)
c1:
	kQ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if kQ&64 != 0 {
		goto c2
	}
	kR = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = kR + -1
c2:
	f = gc
	g = K
	h = ar
	i = bv
	j = de
	goto b
bA:
	bY = d + 1
	kS = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if kS&64 != 0 {
		goto aB
	}
	kT = *(*int32)(unsafe.Add(a, uint32(b)))
	if kT != 1 {
		goto aB
	}
	m.StepsLeft = c - 1
	bw = Fn5417(m, b, bY&-8+24)
	a = m.M
	c = m.StepsLeft
	kU = m.ExcPending
	if kU != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(bw)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(bw)+12)) = bY
	kV = *(*int32)(unsafe.Add(a, uint32(bw)+4))
	*(*int32)(unsafe.Add(a, uint32(bw)+4)) = kV & -513
	bx = bw
	goto j
aB:
	m.StepsLeft = c - 1
	as = Fn5415(m, bY&-8+24)
	a = m.M
	c = m.StepsLeft
	kW = m.ExcPending
	if kW != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(as)+12)) = bY
	gf = 0
	*(*int32)(unsafe.Add(a, uint32(as)+8)) = gf
	*(*int64)(unsafe.Add(a, uint32(as))) = 94489280513
	kX = *(*int32)(unsafe.Add(a, uint32(b)+12))
	gg = kX + 1
	if gg == gf {
		goto c3
	}
	gh = 16
	base.MemoryCopy(m, as+gh, b+gh, gg)
c3:
	kY = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if kY&64 != 0 {
		bx = as
		goto j
	}
	kZ = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = kZ + -1
	bx = as
	goto j
aQ:
	gl = 6
	goto aR
}
func Fn4975(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var mn, c, g, mo, eG, mp, u, mq, mr, ms, mt, mu, mv, mw, mx, my int32
	var mz, d, Z, mA, mB, mC, mD, mE, bM, mF, mG, mH, aq, mI, mJ, eH int32
	var mK, mL, eI, mM, eJ, eK, bN, bO, bP, mN, mO, eL, eM, eN, bQ, mP int32
	var mQ, eO, bR, mR, bS, mS, bT, eP, a3, bU, mT, eQ, eR, mU, mV, eS int32
	var mW, mX, Q, eT, mY, mZ, bV, bW, m0, eU, bX, eV, a4, a5, m1, eW int32
	var m2, m3, eX, bY, eY, bZ, b0, aa, m4, m5, eZ, a6, ar, e0, e1, m6 int32
	var m7, m8, b1, b2, e2, e3, e4, m9, b3, e5, na, b4, nb, nc, e6, nd int32
	var e7, ne, nf, as, a7, a8, a9, ng, nh, ni, e8, e9, nj, nk, nl, nm int32
	var nn, no, np, nq, fa, nr, ns, fb, fc, fd, nt, nu, fe, ff, fg, nv int32
	var nw, nx, fh, ny, fi, nz, fj, nA, fk, nB, nC, e, nD, fl, fm, nE int32
	var nF, b5, b6, nG, fn, b7, fo, ba, bb, nH, fp, nI, nJ, fq, b8, fr int32
	var b9, bc, r, fs, s, ca, cb, ft, fu, fv, fw, fx, fy, nK, nL, fz int32
	var nM, fA, fB, nN, bd, nO, fC, cc, nP, fD, nQ, cd, fE, nR, nS, fF int32
	var nT, nU, nV, nW, fG, be, ce, nX, fH, bf, cf, cg, fI, fJ, fK, fL int32
	var fM, fN, nY, nZ, n0, n1, n2, n3, ch, n4, bg, n5, n6, fO, n7, n8 int32
	var fP, n9, oa, A, at, ci, cj, fQ, fR, fS, fT, fU, fV, ob, oc, ck int32
	var cl, fW, fX, fY, fZ, f0, f1, od, oe, cm, cn, co, f2, f3, f4, f5 int32
	var f6, f7, cp, cq, cr, f8, f9, ga, gb, gc, gd, cs, ct, ge, gf, gg int32
	var gh, gi, gj, of, og, oh, oi, cu, cv, gk, gl, gm, gn, gp, gq, oj int32
	var ok, cw, cx, gr, gs, gt, gu, gv, gw, gx, ol, om, gy, cy, cz, gz int32
	var gA, gB, gC, gD, gE, on, oo, op, gF, oq, or, cA, cB, gG, gH, gI int32
	var gJ, gK, gL, cC, cD, gM, gN, gO, gP, gQ, gR, os, ot, cE, cF, gS int32
	var gT, gU, gV, gW, gX, cG, cH, gY, gZ, g0, g1, g2, g3, ou, ov, cI int32
	var cJ, g4, g5, g6, g7, g8, g9, ow, ox, cK, cL, ha, hb, hc, hd, he int32
	var hf, cM, oy, oz, cN, cO, hg, hh, hi, hj, hk, hl, oA, cP, oB, hm int32
	var oC, au, oD, oE, oF, oG, i, hn, ho, cQ, hp, hq, oH, hr, cR, hs int32
	var ht, oI, hu, oJ, oK, hv, oL, hw, oM, oN, oO, oP, hx, oQ, oR, oS int32
	var hy, cS, oT, oU, oV, hz, oW, oX, hA, hB, hC, cT, cU, hD, hE, hF int32
	var hG, hH, hI, oY, bh, oZ, o0, o1, o2, o3, o4, cV, cW, cX, hJ, hK int32
	var hL, hM, hN, hO, o5, bi, o6, o7, o8, o9, pa, pb, pc, cY, cZ, c0 int32
	var hP, hQ, hR, hS, hT, hU, pd, hV, pe, pf, R, pg, bj, ph, pi, S int32
	var pj, pk, pl, B, pm, pn, hW, hX, c1, c2, c3, po, pp, hY, hZ, h0 int32
	var c4, h1, bk, c5, pq, h2, pr, bl, ps, pt, pu, pv, pw, px, py, pz int32
	var pA, pB, h3, pC, pD, pE, pF, h4, pG, pH, pI, h5, pJ, pK, av, pL int32
	var h6, pM, pN, pO, pP, pQ, h7, pR, pS, c6, c7, c8, h8, h9, ia, ib int32
	var ic, id, ie, pT, pU, bm, c9, da, pV, pW, pX, ig, ih, pY, ii, pZ int32
	var p0, ij, J, p1, db, ik, p2, p3, il, p4, p5, K, p6, p7, p8, p9 int32
	var qa, im, qb, in, qc, qd, io, qe, qf, qg, qh, bn, ip, qi, qj, qk int32
	var ab, iq, aw, ql, qm, ir, is, it, ax, dc, iu, bo, qn, qo, ay, qp int32
	var qq, qr, iv, qs, qt, qu, dd, ac, qv, de, qw, df, qx, qy, qz, dg int32
	var qA, dh, iw, qB, ix, qC, az, iy, bp, bq, iz, iA, qD, qE, br, qF int32
	var iB, qG, qH, iC, qI, qJ, qK, qL, qM, qN, qO, qP, iD, L, qQ, iE int32
	var qR, qS, qT, qU, qV, iF, iG, qW, aA, qX, qY, iH, di, dj, qZ, iI int32
	var q0, q1, dk, iJ, iK, q2, q3, q4, T, iL, q5, q6, dl, dm, q7, iM int32
	var dn, iN, bs, bt, q8, iO, q9, ra, iP, do, iQ, dp, dq, iR, rb, iS int32
	var ad, rc, iT, rd, re, rf, rg, rh, ri, dr, bu, rj, rk, rl, rm, rn int32
	var ro, rp, rq, rr, rs, iU, rt, iV, ru, iW, rv, rw, p, rx, ry, rz int32
	var iX, rA, iY, iZ, rB, rC, rD, rE, rF, i0, i1, C, rG, rH, i2, rI int32
	var rJ, rK, G, i3, rL, rM, ds, dt, rN, i4, du, i5, bv, bw, rO, i6 int32
	var rP, rQ, i7, dv, i8, dw, dx, dy, i9, rR, ja, rS, jb, rT, jc, jd int32
	var je, jf, ae, rU, jg, jh, ji, dz, dA, dB, rV, rW, jj, jk, jl, dC int32
	var rX, dD, dE, rY, jm, rZ, r0, dF, jn, jo, r1, dG, jp, jq, r2, r3 int32
	var U, jr, r4, r5, dH, dI, r6, js, dJ, jt, bx, by, r7, ju, r8, r9 int32
	var jv, dK, jw, dL, dM, V, jx, aB, sa, sb, sc, jy, jz, jA, bz, aC int32
	var jB, sd, dN, se, q, sf, jC, sg, sh, si, sj, sk, sl, sm, aD, dO int32
	var sn, so, sp, sq, sr, ss, st, su, sv, sw, sx, sy, sz, sA, sB, D int32
	var v, E, jD, dP, sC, jE, dQ, dR, dS, jF, jG, jH, jI, jJ, dT, dU int32
	var dV, jK, jL, jM, jN, jO, jP, sD, sE, sF, jQ, sG, sH, sI, dW, dX int32
	var jR, jS, jT, jU, jV, jW, jX, dY, dZ, jY, jZ, j0, j1, j2, j3, j4 int32
	var j5, sJ, sK, sL, sM, sN, sO, j6, d0, d1, j7, j8, j9, ka, kb, kc int32
	var sP, kd, sQ, sR, d2, d3, ke, kf, kg, kh, ki, kj, sS, sT, sU, kk int32
	var sV, sW, kl, d4, d5, km, kn, ko, kp, kq, kr, sX, sY, ks, sZ, s0 int32
	var d6, d7, kt, ku, kv, kw, kx, ky, s1, s2, kz, s3, s4, d8, d9, kA int32
	var kB, kC, kD, kE, kF, s5, s6, ea, s7, bA, s8, s9, ta, tb, tc, td int32
	var te, tf, H, tg, th, kG, ti, tj, kH, kI, eb, ec, ed, tk, tl, kJ int32
	var kK, kL, ee, tm, tn, bB, kM, to, tp, tq, tr, ts, kN, tt, ef, tu int32
	var kO, kP, tv, kQ, eg, eh, kR, kS, kT, kU, kV, kW, tw, tx, ty, tz int32
	var tA, tB, tC, ei, ej, kX, kY, kZ, k0, k1, k2, tD, tE, bC, tF, tG int32
	var k3, ek, k4, k5, F, W, N, k6, tH, aE, k7, k8, aF, tI, aG, k9 int32
	var la, aH, tJ, aI, lb, lc, ld, aJ, tK, le, O, w, x, tL, bD, el int32
	var tM, lf, lg, lh, em, en, bE, af, ag, bF, li, tN, lj, bG, lk, eo int32
	var ll, tO, tP, tQ, tR, tS, ah, ep, eq, er, lm, ln, tT, lo, es, j int32
	var I, ai, et, aK, t, lp, tU, aL, lq, lr, aM, tV, aN, ls, lt, aO int32
	var tW, aP, lu, lv, lw, aQ, tX, lx, P, y, z, tY, bH, eu, tZ, ly int32
	var lz, lA, ev, ew, bI, aj, ak, bJ, lB, t0, lC, al, lD, lE, ex, t1 int32
	var aR, aS, t2, lF, lG, t3, t4, t5, lH, t6, t7, t8, aT, lI, lJ, ey int32
	var lK, aU, t9, ua, ub, uc, ud, lL, ue, uf, ug, uh, lM, ui, uj, lN int32
	var lO, lP, lQ, uk, aV, ul, lR, lS, um, un, uo, lT, up, uq, bK, h int32
	var lU, ur, us, ut, X, lV, uu, uv, uw, ux, uy, lW, lX, uz, uA, uB int32
	var uC, lY, lZ, uD, uE, uF, uG, uH, l4, aW, l5, ez, Y, uI, l6, uJ int32
	var l7, uK, uL, uM, uN, uO, uP, uQ, uR, eA, uS, l8, eB, eC, eD, l9 int32
	var ma, mb, mc, md, eE, uT, uU, uV, me, uW, uX, uY, uZ, u0, u1, f int32
	var u2, u3, mf, bL, aX, mg, mh, u4, u5, u6, eF, u7, u8, u9, va, mi int32
	var vb, mj, mk, vc, ml, mm, vd, ve, vf, vg, vh, vi, vj, vk, vl, vm int32
	var vn, am, an, ao, ap, vo, vp, vq, k, l, n, o, aY, aZ, a0, a1 int32
	var a2, vr int32
	var vs, vt, vu, vv, vw, vx, vy, vz int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = mY, ne, nj, nE, n9, pC, pM, pZ, qs, qG, q5, rL, r4, sh, sp, ss
	_, _, _, _, _, _, _, _, _, _, _, _, _ = sJ, sN, sQ, sV, sZ, s3, tp, tB, uv, uH, uW, vl, vp
	mn = m.G0
	c = mn - 80
	m.G0 = c
	m.StepsLeft = b - 1
	g = Fn99(m, 11252420)
	a = m.M
	b = m.StepsLeft
	mo = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	if mo&65534 == 64 {
		goto a3
	}
	eG = 4
a4:
	mp = *(*int32)(unsafe.Add(a, uint32(l1+eG)))
	*(*int32)(unsafe.Add(a, _consts[63])) = mp
	u = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	mq = *(*int32)(unsafe.Add(a, _consts[64]))
	if mq == 0 {
		goto a5
	}
	switch u + -512 {
	case 0:
		goto aa
	case 1, 2:
		goto ab
	case 3:
		goto ac
	case 4:
		goto ad
	default:
	}
	if uint32(u+-768) < 3 {
		goto ad
	}
	if u == 67 {
		goto ae
	}
	if u == 256 {
		goto af
	}
	if u != 550 {
		goto ag
	}
a6:
	m.StepsLeft = b - 1
	vp = Fn5064(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	vq = m.ExcPending
	if vq != 0 {
		goto a
	}
	k = l0
	l = l1
	n = c
	o = g
d:
	aY = k
	aZ = l
	a0 = n
	a1 = o
	a2 = 0
v:
	m.StepsLeft = b - 1
	Fn5045(m, a1, aY, aZ)
	a = m.M
	b = m.StepsLeft
	vr = m.ExcPending
	if vr != 0 {
		goto a
	}
	m.G0 = a0 + 80
	m.StepsLeft = b
	return a2
a3:
	eG = 20
	goto a4
k:
	m.StepsLeft = b - 1
	Fn5095(m, fs)
	a = m.M
	b = m.StepsLeft
	vo = m.ExcPending
	if vo != 0 {
		goto a
	}
	k = am
	l = an
	n = ao
	o = ap
	goto d
ah:
	m.StepsLeft = b - 1
	Fn5416(m, e)
	a = m.M
	b = m.StepsLeft
	vn = m.ExcPending
	if vn != 0 {
		goto a
	}
	am = l0
	an = l1
	ao = c
	ap = g
	goto k
l:
	m.StepsLeft = b - 1
	Fn5095(m, fs)
	a = m.M
	b = m.StepsLeft
	vb = m.ExcPending
	if vb != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 262
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	mj = 0
	m.StepsLeft = b - 1
	mk = Fn4918(m, mj, 61, mj, c)
	a = m.M
	b = m.StepsLeft
	vc = m.ExcPending
	if vc != 0 {
		goto a
	}
	ml = *(*int32)(unsafe.Add(a, _consts[65]))
	mm = *(*int32)(unsafe.Add(a, uint32(ml)+52))
	*(*int32)(unsafe.Add(a, uint32(ml)+52)) = mm + 4
	*(*int32)(unsafe.Add(a, uint32(mk)+12)) = mm
	vd = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if vd != 1 {
		goto a7
	}
	ve = *(*int32)(unsafe.Add(a, _consts[65]))
	vf = *(*int32)(unsafe.Add(a, uint32(ve)+120))
	vg = *(*int32)(unsafe.Add(a, uint32(mk)+8))
	vh = *(*int32)(unsafe.Add(a, _consts[66]))
	vi = *(*int32)(unsafe.Add(a, uint32(vh)+16))
	vj = base.I32_div_s(bc-vi, int32(24))
	*(*int32)(unsafe.Add(a, uint32(vf+vg<<4)+12)) = vj
a7:
	vk = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.StepsLeft = b - 1
	vl = Fn5036(m, l0, d, r, vk)
	a = m.M
	b = m.StepsLeft
	vm = m.ExcPending
	if vm != 0 {
		goto a
	}
	k = l0
	l = l1
	n = c
	o = g
	goto d
e:
	u9 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if u9&64 != 0 {
		am = l0
		an = l1
		ao = c
		ap = g
		goto k
	}
	va = *(*int32)(unsafe.Add(a, uint32(e)))
	mi = va + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = mi
	if mi == 0 {
		goto ah
	}
	am = l0
	an = l1
	ao = c
	ap = g
	goto k
c:
	if l2 != 0 {
		goto m
	}
	u2 = *(*int32)(unsafe.Add(a, _consts[67]))
	if u2 != 0 {
		goto m
	}
	u3 = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if u3 != 1 {
		goto m
	}
	mf = *(*int32)(unsafe.Add(a, uint32(r)+60))
	if mf == 0 {
		goto m
	}
	bL = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 3 < uint32(bL) {
		goto m
	}
	aX = mf
a8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mg = *(*int32)(unsafe.Add(a, uint32(aX)))
	if mg == 0 {
		goto m
	}
	mh = *(*int32)(unsafe.Add(a, uint32(aX+4)))
	if uint32(mh) < uint32(bL) {
		goto C
	}
	u4 = *(*int32)(unsafe.Add(a, uint32(r)+24))
	if uint32(bL) < uint32(u4) {
		goto C
	}
	if mh == bL {
		goto a9
	}
	u5 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if u5&16384 != 0 {
		goto C
	}
a9:
	m.StepsLeft = b - 1
	u6 = Fn5065(m, mg)
	a = m.M
	b = m.StepsLeft
	if u6 != -1 {
		eF = aX
		goto ai
	}
ba:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	goto ba
b:
	if f == 0 {
		goto e
	}
	goto c
D:
	m.StepsLeft = b - 1
	u0 = Fn5060(m, l0, d, 4)
	a = m.M
	b = m.StepsLeft
	u1 = m.ExcPending
	if u1 != 0 {
		goto a
	}
	f = u0
	goto b
aj:
	m.StepsLeft = b - 1
	uY = Fn5060(m, l0, d, 5)
	a = m.M
	b = m.StepsLeft
	uZ = m.ExcPending
	if uZ != 0 {
		goto a
	}
	f = uY
	goto b
o:
	f = 0
	goto b
g:
	jD = *(*int32)(unsafe.Add(a, _consts[5]))
	dP = *(*int32)(unsafe.Add(a, uint32(jD)+300))
	if e == dP {
		goto ak
	}
	sC = *(*int32)(unsafe.Add(a, uint32(dP)+12))
	if s != sC {
		goto bb
	}
	jE = 16
	dQ = 0
	if s == dQ {
		dT = dQ
		goto al
	}
	dR = e + jE
	dS = dP + jE
	jF = s
bc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jG = int32(*(*uint8)(unsafe.Add(a, uint32(dR))))
	jH = int32(*(*uint8)(unsafe.Add(a, uint32(dS))))
	if jG != jH {
		goto bd
	}
	jI = 1
	jJ = jF + -1
	if jJ != 0 {
		dR = dR + jI
		dS = dS + jI
		jF = jJ
		goto bc
	}
	dT = dQ
al:
	if dT == 0 {
		goto ak
	}
bb:
	if s != 6 {
		goto am
	}
	dU = e + 16
	dV = 8475133
	jK = 6
be:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jL = int32(*(*uint8)(unsafe.Add(a, uint32(dU))))
	jM = int32(*(*uint8)(unsafe.Add(a, uint32(dV))))
	if jL != jM {
		goto bf
	}
	jN = 1
	jO = jK + -1
	if jO != 0 {
		dU = dU + jN
		dV = dV + jN
		jK = jO
		goto be
	}
	jP = 0
bg:
	if jP != 0 {
		goto am
	}
ak:
	sD = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if sD != 1 {
		f = -1
		goto b
	}
	sE = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.StepsLeft = b - 1
	Fn4960(m, c+56, sE)
	a = m.M
	b = m.StepsLeft
	sF = m.ExcPending
	if sF != 0 {
		goto a
	}
	jQ = 0
	m.StepsLeft = b - 1
	sG = Fn4976(m, l0, 190, c+56, jQ)
	a = m.M
	b = m.StepsLeft
	sH = m.ExcPending
	if sH != 0 {
		goto a
	}
	sI = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if sI != 6 {
		jX = 0
		goto bh
	}
	dW = e + 16
	dX = 8475133
	jR = 6
bi:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jS = int32(*(*uint8)(unsafe.Add(a, uint32(dW))))
	jT = int32(*(*uint8)(unsafe.Add(a, uint32(dX))))
	if jS != jT {
		goto bj
	}
	jU = 1
	jV = jR + -1
	if jV != 0 {
		dW = dW + jU
		dX = dX + jU
		jR = jV
		goto bi
	}
	jW = 0
bk:
	jX = base.B2i32(jW == 0)
bh:
	*(*int32)(unsafe.Add(a, uint32(sG)+16)) = jX
	f = jQ
	goto b
an:
	sx = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+56)) = uint8(sx)
	sy = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.StepsLeft = b - 1
	Fn4960(m, c+32, sy)
	a = m.M
	b = m.StepsLeft
	sz = m.ExcPending
	if sz != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	sA = Fn4976(m, l0, 189, c+32, c+56)
	a = m.M
	b = m.StepsLeft
	sB = m.ExcPending
	if sB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(sA)+16)) = bn
	goto o
ao:
	m.StepsLeft = b - 1
	Fn5253(m, ab)
	a = m.M
	b = m.StepsLeft
	sw = m.ExcPending
	if sw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = aw
	goto an
E:
	m.StepsLeft = b - 1
	Fn5253(m, aw)
	a = m.M
	b = m.StepsLeft
	su = m.ExcPending
	if su != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5253(m, ab)
	a = m.M
	b = m.StepsLeft
	sv = m.ExcPending
	if sv != 0 {
		goto a
	}
	f = J
	goto b
bl:
	aD = is
	dO = it
bm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dO == 0 {
		goto ao
	}
	sn = int32(*(*uint8)(unsafe.Add(a, uint32(aD+8))))
	switch sn {
	case 0:
		goto F
	default:
		goto E
	case 4:
		goto bn
	case 6:
		goto bo
	}
bp:
	m.StepsLeft = b - 1
	Fn5345(m, 64, 8397881, 0)
	a = m.M
	b = m.StepsLeft
	sm = m.ExcPending
	if sm != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bq:
	m.StepsLeft = b - 1
	Fn5345(m, 64, 8472805, 0)
	a = m.M
	b = m.StepsLeft
	sl = m.ExcPending
	if sl != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
br:
	m.StepsLeft = b - 1
	Fn5345(m, 64, 8472805, 0)
	a = m.M
	b = m.StepsLeft
	sk = m.ExcPending
	if sk != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	if 5 < uint32(l2) {
		goto bs
	}
	if int32(1)<<(uint(l2)%32)&38 != 0 {
		goto bp
	}
bs:
	m.StepsLeft = b - 1
	Fn4960(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	sj = m.ExcPending
	if sj != 0 {
		goto a
	}
	k = l0
	l = l1
	n = c
	o = g
	goto d
ae:
	vw = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = vw
	vx = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = vx
	vy = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0))) = vy
	k = l0
	l = l1
	n = c
	o = g
	goto d
bt:
	ri = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	dr = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bu = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	rj = Fn5064(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	rk = m.ExcPending
	if rk != 0 {
		goto a
	}
	if rj != 0 {
		k = l0
		l = l1
		n = c
		o = g
		goto d
	}
	rl = int32(*(*uint16)(unsafe.Add(a, uint32(bu))))
	m.StepsLeft = b - 1
	rm = Fn5049(m, rl)
	a = m.M
	b = m.StepsLeft
	if rm == 0 {
		goto bu
	}
	rn = int32(*(*uint16)(unsafe.Add(a, uint32(bu)+2)))
	ro = rn | 32768
	*(*uint16)(unsafe.Add(a, uint32(bu)+2)) = uint16(ro)
bu:
	m.StepsLeft = b - 1
	Fn5035(m, c+56, bu, 512)
	a = m.M
	b = m.StepsLeft
	rp = m.ExcPending
	if rp != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4960(m, c+32, dr)
	a = m.M
	b = m.StepsLeft
	rq = m.ExcPending
	if rq != 0 {
		goto a
	}
	rr = int32(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	if rr != 1 {
		goto ap
	}
	rs = int32(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	if rs != 6 {
		goto bq
	}
	iU = *(*int32)(unsafe.Add(a, uint32(c)+40))
	rt = *(*int32)(unsafe.Add(a, uint32(iU)+12))
	if rt != 11 {
		iW = 0
		goto bv
	}
	iV = 11
	m.StepsLeft = b - 1
	ru = Fn5150(m, iU+16, iV, 8408287, iV)
	a = m.M
	b = m.StepsLeft
	iW = base.B2i32(ru == 0)
bv:
	if iW == 0 {
		goto ap
	}
	m.StepsLeft = b - 1
	Fn5095(m, c+40)
	a = m.M
	b = m.StepsLeft
	rv = m.ExcPending
	if rv != 0 {
		goto a
	}
	rw = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(rw)
ap:
	m.StepsLeft = b - 1
	p = Fn4919(m)
	a = m.M
	b = m.StepsLeft
	rx = m.ExcPending
	if rx != 0 {
		goto a
	}
	ry = 113
	*(*uint8)(unsafe.Add(a, uint32(p)+24)) = uint8(ry)
	m.StepsLeft = b - 1
	Fn5041(m, p, c+56)
	a = m.M
	b = m.StepsLeft
	rz = m.ExcPending
	if rz != 0 {
		goto a
	}
	iX = int32(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	if iX == 1 {
		goto bw
	}
	rA = int32(*(*uint8)(unsafe.Add(a, uint32(p)+25)))
	if rA != 1 {
		goto bx
	}
	iY = *(*int32)(unsafe.Add(a, _consts[65]))
	iZ = *(*int32)(unsafe.Add(a, uint32(iY)+52))
	*(*int32)(unsafe.Add(a, uint32(iY)+52)) = iZ + 4
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = iZ
bx:
	*(*uint8)(unsafe.Add(a, uint32(p)+26)) = uint8(iX)
	rB = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = rB
w:
	q = 0
f:
	sf = int32(*(*uint16)(unsafe.Add(a, uint32(dr))))
	if sf&65534 == 64 {
		goto by
	}
	jC = 4
bz:
	sg = *(*int32)(unsafe.Add(a, uint32(dr+jC)))
	m.StepsLeft = b - 1
	sh = Fn5036(m, l0, ri, q, sg)
	a = m.M
	b = m.StepsLeft
	si = m.ExcPending
	if si != 0 {
		goto a
	}
	k = l0
	l = l1
	n = c
	o = g
	goto d
bA:
	qu = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	dd = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	qv = Fn99(m, 11252420)
	a = m.M
	b = m.StepsLeft
	de = 0
	qw = int32(*(*uint16)(unsafe.Add(a, uint32(ac))))
	if qw != 256 {
		az = de
		goto p
	}
	df = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	qx = int32(*(*uint16)(unsafe.Add(a, uint32(df))))
	if qx != 64 {
		az = de
		goto p
	}
	qy = int32(*(*uint8)(unsafe.Add(a, uint32(df)+16)))
	if qy != 6 {
		az = de
		goto p
	}
	qz = 0
	dg = *(*int32)(unsafe.Add(a, uint32(df)+8))
	qA = *(*int32)(unsafe.Add(a, _consts[5]))
	dh = *(*int32)(unsafe.Add(a, uint32(qA)+84))
	if dg != dh {
		goto bB
	}
	iy = 1
bC:
	if iy == 0 {
		goto bD
	}
	bp = 11252160
bE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bq = 0
	if bp == bq {
		br = bq
		goto G
	}
	iz = *(*int32)(unsafe.Add(a, uint32(bp)+4))
	iA = *(*int32)(unsafe.Add(a, uint32(iz)+4))
	if iA&16 != 0 {
		br = bq
		goto G
	}
	qD = *(*int32)(unsafe.Add(a, uint32(iz)+12))
	if qD == 0 {
		goto bF
	}
	br = 1
G:
	if br == 0 {
		goto bG
	}
	qF = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+56)) = uint8(qF)
bH:
	iC = *(*int32)(unsafe.Add(a, _consts[65]))
	qI = *(*int32)(unsafe.Add(a, uint32(iC)+4))
	*(*int32)(unsafe.Add(a, uint32(iC)+4)) = qI | 131072
aq:
	m.StepsLeft = b - 1
	Fn4960(m, c+32, dd)
	a = m.M
	b = m.StepsLeft
	qP = m.ExcPending
	if qP != 0 {
		goto a
	}
	iD = 0
	m.StepsLeft = b - 1
	L = Fn4918(m, iD, 112, c+56, iD)
	a = m.M
	b = m.StepsLeft
	qQ = m.ExcPending
	if qQ != 0 {
		goto a
	}
	iE = int32(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	if iE != 1 {
		goto bI
	}
	qR = int32(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	if qR != 6 {
		goto br
	}
	qS = 1
	*(*uint8)(unsafe.Add(a, uint32(L)+26)) = uint8(qS)
	qT = *(*int32)(unsafe.Add(a, uint32(c)+40))
	m.StepsLeft = b - 1
	qU = Fn5063(m, qT)
	a = m.M
	b = m.StepsLeft
	qV = m.ExcPending
	if qV != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = qU
	iF = *(*int32)(unsafe.Add(a, _consts[65]))
	iG = *(*int32)(unsafe.Add(a, uint32(iF)+52))
	*(*int32)(unsafe.Add(a, uint32(iF)+52)) = iG + 8
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = iG
bJ:
	aA = 0
	qX = int32(*(*uint8)(unsafe.Add(a, uint32(L)+25)))
	if qX != 0 {
		ad = aA
		goto q
	}
	qY = int32(*(*uint8)(unsafe.Add(a, uint32(L)+26)))
	if qY != 1 {
		ad = aA
		goto q
	}
	iH = *(*int32)(unsafe.Add(a, _consts[68]))
	if iH == 0 {
		ad = aA
		goto q
	}
	di = 0
	dj = *(*int32)(unsafe.Add(a, _consts[65]))
	if dj == di {
		dk = di
		goto H
	}
	qZ = int32(*(*uint8)(unsafe.Add(a, uint32(dj)+6)))
	if qZ&64 != 0 {
		dk = di
		goto H
	}
	iI = *(*int32)(unsafe.Add(a, _consts[68]))
	if iI != 0 {
		goto bK
	}
	q0 = *(*int32)(unsafe.Add(a, uint32(dj)+8))
	iJ = base.B2i32(q0 != 0)
bL:
	if iJ == 0 {
		ad = aA
		goto q
	}
	iK = iH + 40
	q2 = *(*int32)(unsafe.Add(a, _consts[65]))
	q3 = *(*int32)(unsafe.Add(a, uint32(q2)+120))
	q4 = *(*int32)(unsafe.Add(a, uint32(L)+8))
	T = *(*int32)(unsafe.Add(a, uint32(q3+q4<<4)+16))
	iL = *(*int32)(unsafe.Add(a, uint32(T)+8))
	if iL != 0 {
		dl = iL
		goto bM
	}
	m.StepsLeft = b - 1
	q5 = Fn5285(m, T)
	a = m.M
	b = m.StepsLeft
	q6 = *(*int32)(unsafe.Add(a, uint32(T)+8))
	dl = q6
bM:
	dm = *(*int32)(unsafe.Add(a, uint32(iK)+16))
	q7 = *(*int32)(unsafe.Add(a, uint32(iK)+12))
	iM = *(*int32)(unsafe.Add(a, uint32(dm+(q7|dl)<<2)))
	if iM == -1 {
		goto ar
	}
	dn = dm + iM
	iN = *(*int32)(unsafe.Add(a, uint32(dn)+20))
	if iN == T {
		dp = dn
		goto as
	}
	bs = dn
	bt = iN
bN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q8 = *(*int32)(unsafe.Add(a, uint32(bs)+16))
	if q8 != dl {
		goto I
	}
	if bt == 0 {
		goto I
	}
	iO = *(*int32)(unsafe.Add(a, uint32(bt)+12))
	q9 = *(*int32)(unsafe.Add(a, uint32(T)+12))
	if iO != q9 {
		goto I
	}
	m.StepsLeft = b - 1
	ra = Fn7207(m, bt+16, T+16, iO)
	a = m.M
	b = m.StepsLeft
	if ra == 0 {
		dp = bs
		goto as
	}
I:
	iP = *(*int32)(unsafe.Add(a, uint32(bs)+12))
	if iP == -1 {
		goto ar
	}
	do = dm + iP
	iQ = *(*int32)(unsafe.Add(a, uint32(do)+20))
	if iQ != T {
		bs = do
		bt = iQ
		goto bN
	}
	dp = do
as:
	dq = dp
bO:
	if dq == 0 {
		ad = aA
		goto q
	}
	iR = *(*int32)(unsafe.Add(a, uint32(dq)))
	rb = int32(*(*uint8)(unsafe.Add(a, uint32(iR)+4)))
	if rb&36 != 0 {
		goto bP
	}
	iS = 0
bQ:
	ad = iS
q:
	rc = int32(*(*uint16)(unsafe.Add(a, uint32(dd))))
	if rc&65534 == 64 {
		goto bR
	}
	iT = 4
bS:
	rd = *(*int32)(unsafe.Add(a, uint32(dd+iT)))
	m.StepsLeft = b - 1
	re = Fn5036(m, l0, qu, ad, rd)
	a = m.M
	b = m.StepsLeft
	rf = m.ExcPending
	if rf != 0 {
		goto a
	}
	if re == 0 {
		k = l0
		l = l1
		n = c
		o = g
		goto d
	}
	m.StepsLeft = b - 1
	rg = Fn99(m, 11252420)
	a = m.M
	b = m.StepsLeft
	if qv == rg {
		k = l0
		l = l1
		n = c
		o = g
		goto d
	}
	m.StepsLeft = b - 1
	Fn5345(m, 64, 8454242, 0)
	a = m.M
	b = m.StepsLeft
	rh = m.ExcPending
	if rh != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bT:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	mA = int32(*(*uint16)(unsafe.Add(a, uint32(Z))))
	if mA != 64 {
		goto bU
	}
	mB = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+16)))
	if mB == 6 {
		goto bV
	}
bU:
	m.StepsLeft = b - 1
	Fn4960(m, c, Z)
	a = m.M
	b = m.StepsLeft
	mC = m.ExcPending
	if mC != 0 {
		goto a
	}
	mD = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.StepsLeft = b - 1
	Fn5053(m, l0, c, d, mD)
	a = m.M
	b = m.StepsLeft
	mE = m.ExcPending
	if mE != 0 {
		goto a
	}
	k = l0
	l = l1
	n = c
	o = g
	goto d
ac:
	m.StepsLeft = b - 1
	my = Fn4972(m, l0, l1, l2, l3, 0)
	a = m.M
	b = m.StepsLeft
	mz = m.ExcPending
	if mz != 0 {
		goto a
	}
	aY = l0
	aZ = l1
	a0 = c
	a1 = g
	a2 = my
	goto v
ab:
	m.StepsLeft = b - 1
	mw = Fn4971(m, l0, l1, l2, l3)
	a = m.M
	b = m.StepsLeft
	mx = m.ExcPending
	if mx != 0 {
		goto a
	}
	aY = l0
	aZ = l1
	a0 = c
	a1 = g
	a2 = mw
	goto v
aa:
	m.StepsLeft = b - 1
	mu = Fn4970(m, l0, l1, l2, l3)
	a = m.M
	b = m.StepsLeft
	mv = m.ExcPending
	if mv != 0 {
		goto a
	}
	aY = l0
	aZ = l1
	a0 = c
	a1 = g
	a2 = mu
	goto v
af:
	m.StepsLeft = b - 1
	ms = Fn5050(m, l0, l1, l2, 0)
	a = m.M
	b = m.StepsLeft
	mt = m.ExcPending
	if mt != 0 {
		goto a
	}
	aY = l0
	aZ = l1
	a0 = c
	a1 = g
	a2 = ms
	goto v
a5:
	switch u + -512 {
	case 0:
		goto aa
	case 1, 2:
		goto ab
	case 3:
		goto ac
	case 4:
		goto bT
	default:
	}
	switch u + -768 {
	case 0, 1:
		goto bA
	case 2:
		goto bt
	default:
	}
	if u == 67 {
		goto ae
	}
	if u == 550 {
		goto a6
	}
	if u != 256 {
		goto ag
	}
	goto af
ad:
	m.StepsLeft = b - 1
	Fn5026(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	mr = m.ExcPending
	if mr == 0 {
		k = l0
		l = l1
		n = c
		o = g
		goto d
	}
a:
	m.StepsLeft = b
	return 0
bV:
	bM = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	mF = 1
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(mF)
	mG = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	mH = int32(*(*uint16)(unsafe.Add(a, uint32(Z)+2)))
	m.StepsLeft = b - 1
	aq = Fn4944(m, mG, mH, c+56)
	a = m.M
	b = m.StepsLeft
	mI = m.ExcPending
	if mI != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aq
	mJ = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	if mJ&64 != 0 {
		goto bW
	}
	eH = 262
bX:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = eH
	mK = int32(*(*uint8)(unsafe.Add(a, uint32(c)+56)))
	if mK != 0 {
		goto at
	}
	mL = *(*int32)(unsafe.Add(a, _consts[69]))
	if mL == 0 {
		goto at
	}
	eI = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	mM = *(*int32)(unsafe.Add(a, uint32(eI)+12))
	if mM != 6 {
		goto J
	}
	eJ = eI + 16
	eK = 8401564
	if eJ != eK {
		goto bY
	}
	bQ = 0
au:
	if bQ != 0 {
		goto J
	}
	if bM&65535 == 3 {
		goto J
	}
	mP = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.StepsLeft = b - 1
	Fn5054(m, l0, d, aq, 0, mP)
	a = m.M
	b = m.StepsLeft
	mQ = m.ExcPending
	if mQ != 0 {
		goto a
	}
	k = l0
	l = l1
	n = c
	o = g
	goto d
bW:
	eH = 6
	goto bX
at:
	m.StepsLeft = b - 1
	e = Fn5184(m, aq, 0)
	a = m.M
	b = m.StepsLeft
	nD = m.ExcPending
	if nD != 0 {
		goto a
	}
	fl = *(*int32)(unsafe.Add(a, _consts[66]))
	fm = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if fm != 0 {
		b5 = fm
		goto bZ
	}
	m.StepsLeft = b - 1
	nE = Fn5285(m, e)
	a = m.M
	b = m.StepsLeft
	nF = *(*int32)(unsafe.Add(a, uint32(e)+8))
	b5 = nF
bZ:
	b6 = *(*int32)(unsafe.Add(a, uint32(fl)+16))
	nG = *(*int32)(unsafe.Add(a, uint32(fl)+12))
	fn = *(*int32)(unsafe.Add(a, uint32(b6+(nG|b5)<<2)))
	if fn == -1 {
		goto av
	}
	b7 = b6 + fn
	fo = *(*int32)(unsafe.Add(a, uint32(b7)+20))
	if fo == e {
		b9 = b7
		goto aw
	}
	ba = b7
	bb = fo
b0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nH = *(*int32)(unsafe.Add(a, uint32(ba)+16))
	if nH != b5 {
		goto K
	}
	if bb == 0 {
		goto K
	}
	fp = *(*int32)(unsafe.Add(a, uint32(bb)+12))
	nI = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if fp != nI {
		goto K
	}
	m.StepsLeft = b - 1
	nJ = Fn7207(m, bb+16, e+16, fp)
	a = m.M
	b = m.StepsLeft
	if nJ == 0 {
		b9 = ba
		goto aw
	}
K:
	fq = *(*int32)(unsafe.Add(a, uint32(ba)+12))
	if fq == -1 {
		goto av
	}
	b8 = b6 + fq
	fr = *(*int32)(unsafe.Add(a, uint32(b8)+20))
	if fr != e {
		ba = b8
		bb = fr
		goto b0
	}
	b9 = b8
aw:
	bc = b9
b1:
	if bc == 0 {
		goto x
	}
	r = *(*int32)(unsafe.Add(a, uint32(bc)))
	if r == 0 {
		goto x
	}
	fs = c + 8
	s = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if s != 6 {
		goto L
	}
	ca = e + 16
	cb = 8401564
	ft = 6
b2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fu = int32(*(*uint8)(unsafe.Add(a, uint32(ca))))
	fv = int32(*(*uint8)(unsafe.Add(a, uint32(cb))))
	if fu != fv {
		goto b3
	}
	fw = 1
	fx = ft + -1
	if fx != 0 {
		ca = ca + fw
		cb = cb + fw
		ft = fx
		goto b2
	}
	fy = 0
b4:
	if fy != 0 {
		goto L
	}
	if bM&65535 == 3 {
		goto L
	}
	nK = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.StepsLeft = b - 1
	Fn5054(m, l0, d, e, r, nK)
	a = m.M
	b = m.StepsLeft
	nL = m.ExcPending
	if nL != 0 {
		goto a
	}
	fz = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if fz&64 != 0 {
		am = l0
		an = l1
		ao = c
		ap = g
		goto k
	}
	nM = *(*int32)(unsafe.Add(a, uint32(e)))
	fA = nM + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = fA
	if fA != 0 {
		am = l0
		an = l1
		ao = c
		ap = g
		goto k
	}
	if fz&128 == 0 {
		goto ah
	}
	m.StepsLeft = b - 1
	Fn7239(m, e)
	a = m.M
	b = m.StepsLeft
	am = l0
	an = l1
	ao = c
	ap = g
	goto k
J:
	eO = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.StepsLeft = b - 1
	bR = Fn5055(m, aq)
	a = m.M
	b = m.StepsLeft
	mR = m.ExcPending
	if mR != 0 {
		goto a
	}
	bS = 0
	mS = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	if mS == 3 {
		as = bS
		a7 = bS
		a8 = bS
		goto y
	}
	bT = 0
	eP = *(*int32)(unsafe.Add(a, uint32(d)+8))
	a3 = bT
	bU = d + 12
b5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if eP == a3 {
		goto M
	}
	mT = *(*int32)(unsafe.Add(a, uint32(bU)))
	eQ = int32(*(*uint16)(unsafe.Add(a, uint32(mT))))
	if eQ == 258 {
		goto M
	}
	if eQ == 549 {
		goto M
	}
	a3 = a3 + 1
	bU = bU + 4
	goto b5
bY:
	bN = eJ
	bO = eK
	bP = 6
b6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bP == 0 {
		goto b7
	}
	mN = int32(*(*uint8)(unsafe.Add(a, uint32(bO))))
	mO = int32(*(*uint8)(unsafe.Add(a, uint32(bN))))
	eL = 1
	eM = int32(*(*uint8)(unsafe.Add(a, uint32(mO)+uint32(_consts[70]))))
	eN = int32(*(*uint8)(unsafe.Add(a, uint32(mN)+uint32(_consts[70]))))
	if eM == eN {
		bN = bN + eL
		bO = bO + eL
		bP = bP + -1
		goto b6
	}
	bQ = eM - eN
	goto au
b7:
	bQ = 0
	goto au
y:
	m.StepsLeft = b - 1
	a9 = Fn4919(m)
	a = m.M
	b = m.StepsLeft
	ng = m.ExcPending
	if ng != 0 {
		goto a
	}
	nh = 1
	*(*uint8)(unsafe.Add(a, uint32(a9)+26)) = uint8(nh)
	ni = 69
	*(*uint8)(unsafe.Add(a, uint32(a9)+24)) = uint8(ni)
	*(*int32)(unsafe.Add(a, uint32(a9)+8)) = bR
	e8 = *(*int32)(unsafe.Add(a, _consts[65]))
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)+52))
	*(*int32)(unsafe.Add(a, uint32(e8)+52)) = e9 + 4
	*(*int32)(unsafe.Add(a, uint32(a9)+12)) = e9
	m.StepsLeft = b - 1
	nj = Fn5036(m, l0, d, 0, eO)
	a = m.M
	b = m.StepsLeft
	nk = m.ExcPending
	if nk != 0 {
		goto a
	}
	if as == 0 {
		k = l0
		l = l1
		n = c
		o = g
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[63])) = eO
	m.StepsLeft = b - 1
	nl = Fn4982(m, 0)
	a = m.M
	b = m.StepsLeft
	nm = m.ExcPending
	if nm != 0 {
		goto a
	}
	nn = *(*int32)(unsafe.Add(a, _consts[65]))
	no = *(*int32)(unsafe.Add(a, uint32(nn)+60))
	m.StepsLeft = b - 1
	np = Fn5058(m, 0, d, a7, as)
	a = m.M
	b = m.StepsLeft
	nq = m.ExcPending
	if nq != 0 {
		goto a
	}
	fa = 28
	nr = *(*int32)(unsafe.Add(a, _consts[65]))
	ns = *(*int32)(unsafe.Add(a, uint32(nr)+64))
	fb = ns + a8*fa
	*(*int32)(unsafe.Add(a, uint32(fb)+8)) = no
	fc = *(*int32)(unsafe.Add(a, _consts[65]))
	fd = *(*int32)(unsafe.Add(a, uint32(fc)+52))
	*(*int32)(unsafe.Add(a, uint32(fc)+52)) = fd + 4
	*(*int32)(unsafe.Add(a, uint32(fb)+16)) = fd
	nt = *(*int32)(unsafe.Add(a, _consts[65]))
	nu = *(*int32)(unsafe.Add(a, uint32(nt)+64))
	fe = nu + np*fa
	ff = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	*(*uint8)(unsafe.Add(a, uint32(fe)+27)) = uint8(ff)
	fg = l0 + 8
	if ff != 1 {
		goto b8
	}
	m.StepsLeft = b - 1
	nv = Fn4920(m, fg)
	a = m.M
	b = m.StepsLeft
	nw = m.ExcPending
	if nw != 0 {
		goto a
	}
	fh = nv
b9:
	*(*int32)(unsafe.Add(a, uint32(fe)+12)) = fh
	ny = 28
	fi = *(*int32)(unsafe.Add(a, _consts[65]))
	nz = *(*int32)(unsafe.Add(a, uint32(fi)+64))
	fj = nz + nl*ny
	nA = int32(*(*uint8)(unsafe.Add(a, uint32(fj)+24)))
	if nA == 42 {
		goto ca
	}
	fk = 8
cb:
	nB = *(*int32)(unsafe.Add(a, uint32(fi)+60))
	*(*int32)(unsafe.Add(a, uint32(fj+fk))) = nB
	nC = 0
	*(*uint8)(unsafe.Add(a, _consts[71])) = uint8(nC)
	k = l0
	l = l1
	n = c
	o = g
	goto d
cc:
	e3 = 1
	*(*uint8)(unsafe.Add(a, _consts[71])) = uint8(e3)
	*(*uint8)(unsafe.Add(a, uint32(c)+56)) = uint8(e3)
	e4 = *(*int32)(unsafe.Add(a, _consts[65]))
	m9 = *(*int32)(unsafe.Add(a, uint32(e4)+120))
	b3 = m9 + bR<<4
	e5 = *(*int32)(unsafe.Add(a, uint32(b3+24)))
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = e5
	na = *(*int32)(unsafe.Add(a, uint32(b3+20)))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = na
	b4 = *(*int32)(unsafe.Add(a, uint32(b3+16)))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = b4
	if e5&65280 == 0 {
		e6 = e4
		goto cd
	}
	nb = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = nb + 1
	nc = *(*int32)(unsafe.Add(a, _consts[65]))
	e6 = nc
cd:
	nd = *(*int32)(unsafe.Add(a, uint32(e6)+60))
	e7 = 0
	m.StepsLeft = b - 1
	ne = Fn4918(m, e7, 208, c+56, e7)
	a = m.M
	b = m.StepsLeft
	nf = m.ExcPending
	if nf != 0 {
		goto a
	}
	as = b1
	a7 = aa
	a8 = nd
	goto y
N:
	e2 = 0
	as = e2
	a7 = b2
	a8 = e2
	goto y
ce:
	if uint32(a3) < uint32(eP) {
		b2 = bT
		goto N
	}
	eR = 0
	mU = int32(*(*uint8)(unsafe.Add(a, _consts[71])))
	if mU&1 != 0 {
		as = eR
		a7 = bT
		a8 = eR
		goto y
	}
	mV = 32
	eS = *(*int32)(unsafe.Add(a, _consts[66]))
	mW = *(*int32)(unsafe.Add(a, _consts[65]))
	mX = *(*int32)(unsafe.Add(a, uint32(mW)+120))
	Q = *(*int32)(unsafe.Add(a, uint32(mX+bR<<4+mV)))
	eT = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	if eT != 0 {
		bV = eT
		goto cf
	}
	m.StepsLeft = b - 1
	mY = Fn5285(m, Q)
	a = m.M
	b = m.StepsLeft
	mZ = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	bV = mZ
cf:
	bW = *(*int32)(unsafe.Add(a, uint32(eS)+16))
	m0 = *(*int32)(unsafe.Add(a, uint32(eS)+12))
	eU = *(*int32)(unsafe.Add(a, uint32(bW+(m0|bV)<<2)))
	if eU == -1 {
		goto ax
	}
	bX = bW + eU
	eV = *(*int32)(unsafe.Add(a, uint32(bX)+20))
	if eV == Q {
		bZ = bX
		goto ay
	}
	a4 = bX
	a5 = eV
cg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m1 = *(*int32)(unsafe.Add(a, uint32(a4)+16))
	if m1 != bV {
		goto O
	}
	if a5 == 0 {
		goto O
	}
	eW = *(*int32)(unsafe.Add(a, uint32(a5)+12))
	m2 = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	if eW != m2 {
		goto O
	}
	m.StepsLeft = b - 1
	m3 = Fn7207(m, a5+16, Q+16, eW)
	a = m.M
	b = m.StepsLeft
	if m3 == 0 {
		bZ = a4
		goto ay
	}
O:
	eX = *(*int32)(unsafe.Add(a, uint32(a4)+12))
	if eX == -1 {
		goto ax
	}
	bY = bW + eX
	eY = *(*int32)(unsafe.Add(a, uint32(bY)+20))
	if eY != Q {
		a4 = bY
		a5 = eY
		goto cg
	}
	bZ = bY
ay:
	b0 = bZ
ch:
	if b0 != 0 {
		goto ci
	}
	b2 = 0
	goto N
M:
	goto ce
ci:
	aa = *(*int32)(unsafe.Add(a, uint32(b0)))
	if l2 != 0 {
		goto n
	}
	m4 = *(*int32)(unsafe.Add(a, _consts[67]))
	if m4 != 0 {
		goto n
	}
	m5 = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	if m5 != 1 {
		goto n
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(aa)+60))
	if eZ == 0 {
		goto n
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 3 < uint32(a6) {
		goto n
	}
	ar = eZ
cj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if e0 == 0 {
		goto n
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(ar+4)))
	if uint32(e1) < uint32(a6) {
		goto P
	}
	m6 = *(*int32)(unsafe.Add(a, uint32(aa)+24))
	if uint32(a6) < uint32(m6) {
		goto P
	}
	if e1 == a6 {
		goto ck
	}
	m7 = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	if m7&16384 != 0 {
		goto P
	}
ck:
	m.StepsLeft = b - 1
	m8 = Fn5065(m, e0)
	a = m.M
	b = m.StepsLeft
	if m8 != -1 {
		b1 = ar
		goto az
	}
cl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	goto cl
ax:
	b0 = 0
	goto ch
cm:
	if b1 != 0 {
		goto cc
	}
	b2 = aa
	goto N
az:
	goto cm
n:
	b1 = 0
	goto az
P:
	ar = ar + 8
	goto cj
b8:
	nx = *(*int32)(unsafe.Add(a, uint32(fg)))
	fh = nx
	goto b9
ca:
	fk = 4
	goto cb
cn:
	if bM&65535 == 3 {
		goto l
	}
	if fB != 1 {
		goto l
	}
	nW = *(*int32)(unsafe.Add(a, _consts[72]))
	if nW&2048 != 0 {
		goto l
	}
	fG = *(*int32)(unsafe.Add(a, uint32(d)+8))
	be = 0
	ce = d + 12
co:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if fG == be {
		goto Q
	}
	nX = *(*int32)(unsafe.Add(a, uint32(ce)))
	fH = int32(*(*uint16)(unsafe.Add(a, uint32(nX))))
	if fH == 258 {
		goto Q
	}
	if fH == 549 {
		goto Q
	}
	be = be + 1
	ce = ce + 4
	goto co
x:
	nR = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if nR&64 != 0 {
		goto aA
	}
	nS = *(*int32)(unsafe.Add(a, uint32(e)))
	fF = nS + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = fF
	if fF != 0 {
		goto aA
	}
	m.StepsLeft = b - 1
	Fn5416(m, e)
	a = m.M
	b = m.StepsLeft
	nT = m.ExcPending
	if nT != 0 {
		goto a
	}
aA:
	nU = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.StepsLeft = b - 1
	Fn5053(m, l0, c, d, nU)
	a = m.M
	b = m.StepsLeft
	nV = m.ExcPending
	if nV != 0 {
		goto a
	}
	k = l0
	l = l1
	n = c
	o = g
	goto d
av:
	bc = 0
	goto b1
L:
	fB = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if fB == 1 {
		goto cp
	}
	nN = int32(*(*uint8)(unsafe.Add(a, uint32(r)+7)))
	if nN&2 == 0 {
		goto x
	}
cp:
	bd = *(*int32)(unsafe.Add(a, _consts[65]))
	nO = *(*int32)(unsafe.Add(a, uint32(bd)+100))
	fC = 1
	cc = *(*int32)(unsafe.Add(a, _consts[72]))
	nP = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if nP != fC {
		goto cq
	}
	fE = int32(uint32(cc&8) >> 3)
cr:
	if fE == 0 {
		goto cn
	}
	goto x
b3:
	fy = fu - fv
	goto b4
cq:
	if cc&512 != 0 {
		cd = fC
		goto aB
	}
	fD = 0
	if cc&8192 == fD {
		cd = fD
		goto aB
	}
	nQ = *(*int32)(unsafe.Add(a, uint32(r)+100))
	cd = base.B2i32(nQ != nO)
aB:
	fE = cd
	goto cr
cs:
	if uint32(be) < uint32(fG) {
		goto l
	}
	if s != 6 {
		goto ct
	}
	bf = e + 16
	cf = bf
	cg = 8460301
	fI = 6
cu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fJ = int32(*(*uint8)(unsafe.Add(a, uint32(cf))))
	fK = int32(*(*uint8)(unsafe.Add(a, uint32(cg))))
	if fJ != fK {
		goto cv
	}
	fL = 1
	fM = fI + -1
	if fM != 0 {
		cf = cf + fL
		cg = cg + fL
		fI = fM
		goto cu
	}
	fN = 0
cw:
	if fN != 0 {
		goto cx
	}
	nY = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if nY != 1 {
		f = -1
		goto b
	}
	nZ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.StepsLeft = b - 1
	Fn4960(m, c+56, nZ)
	a = m.M
	b = m.StepsLeft
	n0 = m.ExcPending
	if n0 != 0 {
		goto a
	}
	n1 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+56)))
	if n1 != 1 {
		goto aC
	}
	n2 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+72)))
	if n2 != 6 {
		goto aC
	}
	n3 = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(n3)
	ch = *(*int32)(unsafe.Add(a, uint32(c)+64))
	n4 = *(*int32)(unsafe.Add(a, uint32(ch)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 4
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = n4
	bg = 0
	n5 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+73)))
	if n5 == bg {
		f = bg
		goto b
	}
	n6 = *(*int32)(unsafe.Add(a, uint32(ch)))
	fO = n6 + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = fO
	if fO != 0 {
		f = bg
		goto b
	}
	n7 = *(*int32)(unsafe.Add(a, uint32(c)+64))
	m.StepsLeft = b - 1
	Fn5416(m, n7)
	a = m.M
	b = m.StepsLeft
	n8 = m.ExcPending
	if n8 != 0 {
		goto a
	}
	f = bg
	goto b
Q:
	goto cs
cy:
	ij = 0
	vv = *(*int64)(unsafe.Add(a, uint32(e)+16))
	if vv != 8746397786915696233 {
		D = ij
		v = ij
		E = A
		goto g
	}
	J = -1
	p1 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	switch p1 + -2 {
	case 0:
		bn = 0
		goto R
	case 1:
		goto cz
	default:
		f = J
		goto b
	}
cA:
	c6 = 0
	c7 = e + 16
	c8 = 8514239
	h8 = 14
cB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h9 = int32(*(*uint8)(unsafe.Add(a, uint32(c7))))
	ia = int32(*(*uint8)(unsafe.Add(a, uint32(c8))))
	if h9 != ia {
		goto cC
	}
	ib = 1
	ic = h8 + -1
	if ic != 0 {
		c7 = c7 + ib
		c8 = c8 + ib
		h8 = ic
		goto cB
	}
	id = c6
cD:
	if id != 0 {
		D = c6
		v = c6
		E = A
		goto g
	}
	ie = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ie == 0 {
		goto c
	}
	pT = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.StepsLeft = b - 1
	Fn5062(m, pT, ie+-1, e)
	a = m.M
	b = m.StepsLeft
	pU = m.ExcPending
	if pU != 0 {
		goto a
	}
	bm = 1
	c9 = 48
	da = d + 16
cE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pV = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if uint32(pV) <= uint32(bm) {
		goto cF
	}
	pW = *(*int32)(unsafe.Add(a, uint32(da)))
	m.StepsLeft = b - 1
	Fn4960(m, c+56, pW)
	a = m.M
	b = m.StepsLeft
	pX = m.ExcPending
	if pX != 0 {
		goto a
	}
	ig = 0
	m.StepsLeft = b - 1
	ih = Fn4918(m, ig, 120, c+56, ig)
	a = m.M
	b = m.StepsLeft
	pY = m.ExcPending
	if pY != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(ih)+12)) = c9
	*(*int32)(unsafe.Add(a, uint32(ih)+8)) = bm
	bm = bm + 1
	c9 = c9 + 16
	da = da + 4
	goto cE
cG:
	cY = 0
	cZ = e + 16
	c0 = 8393592
	hP = 20
cH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hQ = int32(*(*uint8)(unsafe.Add(a, uint32(cZ))))
	hR = int32(*(*uint8)(unsafe.Add(a, uint32(c0))))
	if hQ != hR {
		goto cI
	}
	hS = 1
	hT = hP + -1
	if hT != 0 {
		cZ = cZ + hS
		c0 = c0 + hS
		hP = hT
		goto cH
	}
	hU = cY
cJ:
	if hU != 0 {
		D = cY
		v = cY
		E = A
		goto g
	}
	pd = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if pd != 2 {
		f = -1
		goto b
	}
	hV = 0
	pe = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.StepsLeft = b - 1
	Fn5062(m, pe, hV, e)
	a = m.M
	b = m.StepsLeft
	pf = m.ExcPending
	if pf != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(d)+16))
	pg = int32(*(*uint16)(unsafe.Add(a, uint32(R))))
	if pg != 516 {
		av = R
		goto r
	}
	bj = *(*int32)(unsafe.Add(a, uint32(R)+8))
	ph = int32(*(*uint16)(unsafe.Add(a, uint32(bj))))
	if ph != 64 {
		av = R
		goto r
	}
	pi = int32(*(*uint8)(unsafe.Add(a, uint32(bj)+16)))
	if pi != 6 {
		av = R
		goto r
	}
	S = *(*int32)(unsafe.Add(a, uint32(R)+12))
	pj = int32(*(*uint16)(unsafe.Add(a, uint32(S))))
	if pj != 128 {
		av = R
		goto r
	}
	pk = *(*int32)(unsafe.Add(a, uint32(bj)+8))
	pl = int32(*(*uint16)(unsafe.Add(a, uint32(bj)+2)))
	m.StepsLeft = b - 1
	B = Fn4944(m, pk, pl, c+31)
	a = m.M
	b = m.StepsLeft
	pm = m.ExcPending
	if pm != 0 {
		goto a
	}
	pn = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if pn != 11 {
		goto j
	}
	hW = B + 16
	hX = 8494949
	if hW != hX {
		goto cK
	}
	c4 = 0
aD:
	if c4 != 0 {
		goto j
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(S)+8))
	bk = 0
	c5 = S + 12
cL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if h1 == bk {
		goto S
	}
	pq = *(*int32)(unsafe.Add(a, uint32(c5)))
	h2 = int32(*(*uint16)(unsafe.Add(a, uint32(pq))))
	if h2 == 258 {
		goto S
	}
	if h2 == 549 {
		goto S
	}
	bk = bk + 1
	c5 = c5 + 4
	goto cL
cM:
	hC = e + 16
	cT = hC
	cU = 8440225
	hD = 3
cN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hE = int32(*(*uint8)(unsafe.Add(a, uint32(cT))))
	hF = int32(*(*uint8)(unsafe.Add(a, uint32(cU))))
	if hE != hF {
		goto cO
	}
	hG = 1
	hH = hD + -1
	if hH != 0 {
		cT = cT + hG
		cU = cU + hG
		hD = hH
		goto cN
	}
	hI = 0
cP:
	if hI|l2 != 0 {
		goto cQ
	}
	oY = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if oY != 1 {
		goto c
	}
	bh = *(*int32)(unsafe.Add(a, uint32(d)+12))
	oZ = int32(*(*uint16)(unsafe.Add(a, uint32(bh))))
	if oZ != 64 {
		goto c
	}
	o0 = int32(*(*uint8)(unsafe.Add(a, uint32(bh)+16)))
	if o0 != 4 {
		goto c
	}
	o1 = *(*int32)(unsafe.Add(a, uint32(bh)+8))
	if 255 < uint32(o1) {
		goto c
	}
	o2 = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(o2)
	o3 = int32(*(*uint8)(unsafe.Add(a, uint32(bh)+8)))
	o4 = *(*int32)(unsafe.Add(a, uint32(o3<<2)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 6
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = o4
	goto e
cR:
	cN = at
	cO = 8506707
	hg = 7
cS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hh = int32(*(*uint8)(unsafe.Add(a, uint32(cN))))
	hi = int32(*(*uint8)(unsafe.Add(a, uint32(cO))))
	if hh != hi {
		goto cT
	}
	hj = 1
	hk = hg + -1
	if hk != 0 {
		cN = cN + hj
		cO = cO + hj
		hg = hk
		goto cS
	}
	hl = 0
cU:
	if hl == 0 {
		goto cV
	}
	D = 0
	v = 1
	E = A
	goto g
cW:
	cK = bf
	cL = 8465261
	ha = 6
cX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hb = int32(*(*uint8)(unsafe.Add(a, uint32(cK))))
	hc = int32(*(*uint8)(unsafe.Add(a, uint32(cL))))
	if hb != hc {
		goto cY
	}
	hd = 1
	he = ha + -1
	if he != 0 {
		cK = cK + hd
		cL = cL + hd
		ha = he
		goto cX
	}
	hf = 0
cZ:
	if hf == 0 {
		goto c0
	}
	cM = 0
	D = cM
	v = cM
	E = cM
	goto g
aE:
	m.StepsLeft = b - 1
	ow = Fn5061(m, l0, d, 5)
	a = m.M
	b = m.StepsLeft
	ox = m.ExcPending
	if ox != 0 {
		goto a
	}
	f = ow
	goto b
c1:
	vu = *(*int64)(unsafe.Add(a, uint32(e)+16))
	if vu != 7809653471060126822 {
		goto cy
	}
	goto aE
c2:
	cI = gy
	cJ = 8465301
	g4 = 9
c3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g5 = int32(*(*uint8)(unsafe.Add(a, uint32(cI))))
	g6 = int32(*(*uint8)(unsafe.Add(a, uint32(cJ))))
	if g5 != g6 {
		goto c4
	}
	g7 = 1
	g8 = g4 + -1
	if g8 != 0 {
		cI = cI + g7
		cJ = cJ + g7
		g4 = g8
		goto c3
	}
	g9 = 0
c5:
	if g9 == 0 {
		goto aE
	}
	D = 1
	v = 0
	E = A
	goto g
cx:
	cE = bf
	cF = 8403115
	gS = 6
c6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gT = int32(*(*uint8)(unsafe.Add(a, uint32(cE))))
	gU = int32(*(*uint8)(unsafe.Add(a, uint32(cF))))
	if gT != gU {
		goto c7
	}
	gV = 1
	gW = gS + -1
	if gW != 0 {
		cE = cE + gV
		cF = cF + gV
		gS = gW
		goto c6
	}
	gX = 0
c8:
	if gX == 0 {
		goto D
	}
	cG = bf
	cH = 8465245
	gY = 6
c9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gZ = int32(*(*uint8)(unsafe.Add(a, uint32(cG))))
	g0 = int32(*(*uint8)(unsafe.Add(a, uint32(cH))))
	if gZ != g0 {
		goto da
	}
	g1 = 1
	g2 = gY + -1
	if g2 != 0 {
		cG = cG + g1
		cH = cH + g1
		gY = g2
		goto c9
	}
	g3 = 0
db:
	if g3 != 0 {
		goto cW
	}
	m.StepsLeft = b - 1
	ou = Fn5061(m, l0, d, 4)
	a = m.M
	b = m.StepsLeft
	ov = m.ExcPending
	if ov != 0 {
		goto a
	}
	f = ou
	goto b
ct:
	A = 0
	switch s + -3 {
	case 0:
		goto cM
	default:
		D = A
		v = A
		E = A
		goto g
	case 4:
		goto dc
	case 5:
		goto dd
	case 6:
		goto de
	case 7:
		goto df
	case 8:
		goto dg
	case 11:
		goto cA
	case 17:
		goto cG
	}
cv:
	fN = fJ - fK
	goto cw
aC:
	fP = 0
	m.StepsLeft = b - 1
	n9 = Fn4976(m, l0, 121, c+56, fP)
	a = m.M
	b = m.StepsLeft
	oa = m.ExcPending
	if oa != 0 {
		goto a
	}
	f = fP
	goto b
dh:
	cA = at
	cB = 8470789
	gG = 7
di:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gH = int32(*(*uint8)(unsafe.Add(a, uint32(cA))))
	gI = int32(*(*uint8)(unsafe.Add(a, uint32(cB))))
	if gH != gI {
		goto dj
	}
	gJ = 1
	gK = gG + -1
	if gK != 0 {
		cA = cA + gJ
		cB = cB + gJ
		gG = gK
		goto di
	}
	gL = 0
dk:
	if gL == 0 {
		goto D
	}
	cC = at
	cD = 8465293
	gM = 7
dl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gN = int32(*(*uint8)(unsafe.Add(a, uint32(cC))))
	gO = int32(*(*uint8)(unsafe.Add(a, uint32(cD))))
	if gN != gO {
		goto dm
	}
	gP = 1
	gQ = gM + -1
	if gQ != 0 {
		cC = cC + gP
		cD = cD + gP
		gM = gQ
		goto dl
	}
	gR = 0
dn:
	if gR != 0 {
		goto cR
	}
	m.StepsLeft = b - 1
	os = Fn5061(m, l0, d, 18)
	a = m.M
	b = m.StepsLeft
	ot = m.ExcPending
	if ot != 0 {
		goto a
	}
	f = os
	goto b
do:
	gy = e + 16
	cy = gy
	cz = 8445381
	gz = 9
dp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gA = int32(*(*uint8)(unsafe.Add(a, uint32(cy))))
	gB = int32(*(*uint8)(unsafe.Add(a, uint32(cz))))
	if gA != gB {
		goto dq
	}
	gC = 1
	gD = gz + -1
	if gD != 0 {
		cy = cy + gC
		cz = cz + gC
		gz = gD
		goto dp
	}
	gE = 0
dr:
	if gE != 0 {
		goto c2
	}
	on = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if on != 1 {
		f = -1
		goto b
	}
	oo = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.StepsLeft = b - 1
	Fn4960(m, c+56, oo)
	a = m.M
	b = m.StepsLeft
	op = m.ExcPending
	if op != 0 {
		goto a
	}
	gF = 0
	m.StepsLeft = b - 1
	oq = Fn4976(m, l0, 123, c+56, gF)
	a = m.M
	b = m.StepsLeft
	or = m.ExcPending
	if or != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(oq)+16)) = 124
	f = gF
	goto b
dg:
	cw = e + 16
	cx = 8493100
	gr = 11
ds:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gs = int32(*(*uint8)(unsafe.Add(a, uint32(cw))))
	gt = int32(*(*uint8)(unsafe.Add(a, uint32(cx))))
	if gs != gt {
		goto dt
	}
	gu = 1
	gv = gr + -1
	if gv != 0 {
		cw = cw + gu
		cx = cx + gu
		gr = gv
		goto ds
	}
	gw = 0
du:
	if gw == 0 {
		goto dv
	}
	gx = 0
	D = gx
	v = gx
	E = 1
	goto g
dw:
	cu = cp
	cv = 8408501
	gk = 9
dx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gl = int32(*(*uint8)(unsafe.Add(a, uint32(cu))))
	gm = int32(*(*uint8)(unsafe.Add(a, uint32(cv))))
	if gl != gm {
		goto dy
	}
	gn = 1
	gp = gk + -1
	if gp != 0 {
		cu = cu + gn
		cv = cv + gn
		gk = gp
		goto dx
	}
	gq = 0
dz:
	if gq != 0 {
		goto do
	}
	m.StepsLeft = b - 1
	oj = Fn5060(m, l0, d, 8)
	a = m.M
	b = m.StepsLeft
	ok = m.ExcPending
	if ok != 0 {
		goto a
	}
	f = oj
	goto b
dd:
	vs = *(*int64)(unsafe.Add(a, uint32(e)+16))
	if vs == 8386106492505256809 {
		goto aj
	}
	vt = *(*int64)(unsafe.Add(a, uint32(e+16)))
	if vt != 8746397786915697513 {
		goto c1
	}
	m.StepsLeft = b - 1
	oh = Fn5060(m, l0, d, 7)
	a = m.M
	b = m.StepsLeft
	oi = m.ExcPending
	if oi != 0 {
		goto a
	}
	f = oh
	goto b
de:
	cp = e + 16
	cq = cp
	cr = 8488693
	f8 = 9
dA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f9 = int32(*(*uint8)(unsafe.Add(a, uint32(cq))))
	ga = int32(*(*uint8)(unsafe.Add(a, uint32(cr))))
	if f9 != ga {
		goto dB
	}
	gb = 1
	gc = f8 + -1
	if gc != 0 {
		cq = cq + gb
		cr = cr + gb
		f8 = gc
		goto dA
	}
	gd = 0
dC:
	if gd == 0 {
		goto aj
	}
	cs = cp
	ct = 8471545
	ge = 9
dD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gf = int32(*(*uint8)(unsafe.Add(a, uint32(cs))))
	gg = int32(*(*uint8)(unsafe.Add(a, uint32(ct))))
	if gf != gg {
		goto dE
	}
	gh = 1
	gi = ge + -1
	if gi != 0 {
		cs = cs + gh
		ct = ct + gh
		ge = gi
		goto dD
	}
	gj = 0
dF:
	if gj != 0 {
		goto dw
	}
	m.StepsLeft = b - 1
	of = Fn5060(m, l0, d, 6)
	a = m.M
	b = m.StepsLeft
	og = m.ExcPending
	if og != 0 {
		goto a
	}
	f = of
	goto b
df:
	cm = 0
	cn = e + 16
	co = 8443093
	f2 = 10
dG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f3 = int32(*(*uint8)(unsafe.Add(a, uint32(cn))))
	f4 = int32(*(*uint8)(unsafe.Add(a, uint32(co))))
	if f3 != f4 {
		goto dH
	}
	f5 = 1
	f6 = f2 + -1
	if f6 != 0 {
		cn = cn + f5
		co = co + f5
		f2 = f6
		goto dG
	}
	f7 = cm
dI:
	if f7 != 0 {
		D = cm
		v = cm
		E = A
		goto g
	}
	goto D
dc:
	at = e + 16
	ci = at
	cj = 8463849
	fQ = 7
dJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fR = int32(*(*uint8)(unsafe.Add(a, uint32(ci))))
	fS = int32(*(*uint8)(unsafe.Add(a, uint32(cj))))
	if fR != fS {
		goto dK
	}
	fT = 1
	fU = fQ + -1
	if fU != 0 {
		ci = ci + fT
		cj = cj + fT
		fQ = fU
		goto dJ
	}
	fV = 0
dL:
	if fV != 0 {
		goto dM
	}
	m.StepsLeft = b - 1
	ob = Fn5060(m, l0, d, 1)
	a = m.M
	b = m.StepsLeft
	oc = m.ExcPending
	if oc != 0 {
		goto a
	}
	f = ob
	goto b
dM:
	ck = at
	cl = 8463369
	fW = 7
dN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fX = int32(*(*uint8)(unsafe.Add(a, uint32(ck))))
	fY = int32(*(*uint8)(unsafe.Add(a, uint32(cl))))
	if fX != fY {
		goto dO
	}
	fZ = 1
	f0 = fW + -1
	if f0 != 0 {
		ck = ck + fZ
		cl = cl + fZ
		fW = f0
		goto dN
	}
	f1 = 0
dP:
	if f1 != 0 {
		goto dh
	}
	m.StepsLeft = b - 1
	od = Fn5060(m, l0, d, 18)
	a = m.M
	b = m.StepsLeft
	oe = m.ExcPending
	if oe != 0 {
		goto a
	}
	f = od
	goto b
dK:
	fV = fR - fS
	goto dL
dO:
	f1 = fX - fY
	goto dP
dH:
	f7 = f3 - f4
	goto dI
dB:
	gd = f9 - ga
	goto dC
dE:
	gj = gf - gg
	goto dF
dy:
	gq = gl - gm
	goto dz
dv:
	m.StepsLeft = b - 1
	ol = Fn5060(m, l0, d, 9)
	a = m.M
	b = m.StepsLeft
	om = m.ExcPending
	if om != 0 {
		goto a
	}
	f = ol
	goto b
dt:
	gw = gs - gt
	goto du
dq:
	gE = gA - gB
	goto dr
dj:
	gL = gH - gI
	goto dk
dm:
	gR = gN - gO
	goto dn
c7:
	gX = gT - gU
	goto c8
da:
	g3 = gZ - g0
	goto db
c4:
	g9 = g5 - g6
	goto c5
c0:
	m.StepsLeft = b - 1
	oy = Fn5061(m, l0, d, 6)
	a = m.M
	b = m.StepsLeft
	oz = m.ExcPending
	if oz != 0 {
		goto a
	}
	f = oy
	goto b
cY:
	hf = hb - hc
	goto cZ
cV:
	oA = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if oA != 1 {
		goto c
	}
	cP = *(*int32)(unsafe.Add(a, uint32(d)+12))
	oB = int32(*(*uint16)(unsafe.Add(a, uint32(cP))))
	if oB != 64 {
		goto c
	}
	hm = cP + 8
	oC = int32(*(*uint8)(unsafe.Add(a, uint32(cP)+16)))
	if oC != 6 {
		goto dQ
	}
	au = *(*int32)(unsafe.Add(a, uint32(hm)))
	oD = int32(*(*uint8)(unsafe.Add(a, uint32(au)+4)))
	if oD&64 != 0 {
		i = au
		goto aF
	}
	oE = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(au))) = oE + 1
	i = au
aF:
	hn = i + 16
	ho = *(*int32)(unsafe.Add(a, uint32(i)+12))
	cQ = ho
dR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cQ != 0 {
		goto dS
	}
	hr = 0
dT:
	if hr != 0 {
		goto dU
	}
	cR = ho
dV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cR != 0 {
		goto dW
	}
	hu = 0
dX:
	if hu == 0 {
		goto dY
	}
dU:
	oJ = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if oJ&64 != 0 {
		goto c
	}
	oK = *(*int32)(unsafe.Add(a, uint32(i)))
	hv = oK + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = hv
	if hv != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn5416(m, i)
	a = m.M
	b = m.StepsLeft
	oL = m.ExcPending
	if oL != 0 {
		goto a
	}
	goto c
cT:
	hl = hh - hi
	goto cU
dQ:
	m.StepsLeft = b - 1
	oF = Fn5123(m, hm)
	a = m.M
	b = m.StepsLeft
	oG = m.ExcPending
	if oG != 0 {
		goto a
	}
	i = oF
	goto aF
dY:
	hw = l0 + 8
	m.StepsLeft = b - 1
	oM = Fn4939(m, hw, i, 0)
	a = m.M
	b = m.StepsLeft
	oN = m.ExcPending
	if oN != 0 {
		goto a
	}
	if oM == 0 {
		goto dZ
	}
	oO = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if oO&64 != 0 {
		goto aG
	}
	oP = *(*int32)(unsafe.Add(a, uint32(i)))
	hx = oP + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = hx
	if hx != 0 {
		goto aG
	}
	m.StepsLeft = b - 1
	Fn5416(m, i)
	a = m.M
	b = m.StepsLeft
	oQ = m.ExcPending
	if oQ != 0 {
		goto a
	}
aG:
	m.StepsLeft = b - 1
	Fn5095(m, hw)
	a = m.M
	b = m.StepsLeft
	oR = m.ExcPending
	if oR != 0 {
		goto a
	}
	oS = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(oS)
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 3
	goto e
d0:
	hr = hq
	goto dT
dS:
	hp = cQ + -1
	hq = hp + hn
	oH = int32(*(*uint8)(unsafe.Add(a, uint32(hq))))
	if oH != 92 {
		cQ = hp
		goto dR
	}
	goto d0
d1:
	hu = ht
	goto dX
dW:
	hs = cR + -1
	ht = hs + hn
	oI = int32(*(*uint8)(unsafe.Add(a, uint32(ht))))
	if oI != 58 {
		cR = hs
		goto dV
	}
	goto d1
dZ:
	hy = 0
	m.StepsLeft = b - 1
	cS = Fn4976(m, l0, 122, hy, hy)
	a = m.M
	b = m.StepsLeft
	oT = m.ExcPending
	if oT != 0 {
		goto a
	}
	oU = 1
	*(*uint8)(unsafe.Add(a, uint32(cS)+25)) = uint8(oU)
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = i
	oV = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if oV&64 != 0 {
		goto d2
	}
	hz = 262
d3:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = hz
	m.StepsLeft = b - 1
	oW = Fn4920(m, c+56)
	a = m.M
	b = m.StepsLeft
	oX = m.ExcPending
	if oX != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(cS)+4)) = oW
	hA = *(*int32)(unsafe.Add(a, _consts[65]))
	hB = *(*int32)(unsafe.Add(a, uint32(hA)+52))
	*(*int32)(unsafe.Add(a, uint32(hA)+52)) = hB + 4
	*(*int32)(unsafe.Add(a, uint32(cS)+16)) = hB
	goto e
d2:
	hz = 6
	goto d3
cQ:
	cV = 0
	cW = hC
	cX = 8496155
	hJ = 3
d4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hK = int32(*(*uint8)(unsafe.Add(a, uint32(cW))))
	hL = int32(*(*uint8)(unsafe.Add(a, uint32(cX))))
	if hK != hL {
		goto d5
	}
	hM = 1
	hN = hJ + -1
	if hN != 0 {
		cW = cW + hM
		cX = cX + hM
		hJ = hN
		goto d4
	}
	hO = cV
d6:
	if hO|l2 != 0 {
		D = cV
		v = cV
		E = A
		goto g
	}
	o5 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if o5 != 1 {
		goto c
	}
	bi = *(*int32)(unsafe.Add(a, uint32(d)+12))
	o6 = int32(*(*uint16)(unsafe.Add(a, uint32(bi))))
	if o6 != 64 {
		goto c
	}
	o7 = int32(*(*uint8)(unsafe.Add(a, uint32(bi)+16)))
	if o7 != 6 {
		goto c
	}
	o8 = *(*int32)(unsafe.Add(a, uint32(bi)+8))
	o9 = *(*int32)(unsafe.Add(a, uint32(o8)+12))
	if o9 != 1 {
		goto c
	}
	pa = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(pa)
	pb = *(*int32)(unsafe.Add(a, uint32(bi)+8))
	pc = int32(*(*uint8)(unsafe.Add(a, uint32(pb)+16)))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 4
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = pc
	goto e
cO:
	hI = hE - hF
	goto cP
d5:
	hO = hK - hL
	goto d6
cI:
	hU = hQ - hR
	goto cJ
r:
	m.StepsLeft = b - 1
	Fn4960(m, c+56, av)
	a = m.M
	b = m.StepsLeft
	pL = m.ExcPending
	if pL != 0 {
		goto a
	}
	h6 = 0
	m.StepsLeft = b - 1
	pM = Fn4918(m, h6, 119, c+56, h6)
	a = m.M
	b = m.StepsLeft
	pN = m.ExcPending
	if pN != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	pO = Fn4919(m)
	a = m.M
	b = m.StepsLeft
	pP = m.ExcPending
	if pP != 0 {
		goto a
	}
	pQ = 199
	*(*uint8)(unsafe.Add(a, uint32(pO)+24)) = uint8(pQ)
	h7 = 0
	m.StepsLeft = b - 1
	pR = Fn4918(m, l0, 60, h7, h7)
	a = m.M
	b = m.StepsLeft
	pS = m.ExcPending
	if pS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(pR)+16)) = 1
	f = hV
	goto b
j:
	pH = int32(*(*uint8)(unsafe.Add(a, uint32(B)+4)))
	if pH&64 != 0 {
		goto aH
	}
	pI = *(*int32)(unsafe.Add(a, uint32(B)))
	h5 = pI + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = h5
	if h5 != 0 {
		goto aH
	}
	m.StepsLeft = b - 1
	Fn5416(m, B)
	a = m.M
	b = m.StepsLeft
	pJ = m.ExcPending
	if pJ != 0 {
		goto a
	}
aH:
	pK = *(*int32)(unsafe.Add(a, uint32(d)+16))
	av = pK
	goto r
cK:
	c1 = hW
	c2 = hX
	c3 = 11
d7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if c3 == 0 {
		goto d8
	}
	po = int32(*(*uint8)(unsafe.Add(a, uint32(c2))))
	pp = int32(*(*uint8)(unsafe.Add(a, uint32(c1))))
	hY = 1
	hZ = int32(*(*uint8)(unsafe.Add(a, uint32(pp)+uint32(_consts[70]))))
	h0 = int32(*(*uint8)(unsafe.Add(a, uint32(po)+uint32(_consts[70]))))
	if hZ == h0 {
		c1 = c1 + hY
		c2 = c2 + hY
		c3 = c3 + -1
		goto d7
	}
	c4 = hZ - h0
	goto aD
d8:
	c4 = 0
	goto aD
d9:
	if uint32(bk) < uint32(h1) {
		goto j
	}
	pr = *(*int32)(unsafe.Add(a, uint32(S)+8))
	if pr != 3 {
		goto j
	}
	bl = *(*int32)(unsafe.Add(a, uint32(S)+16))
	ps = int32(*(*uint16)(unsafe.Add(a, uint32(bl))))
	if ps != 64 {
		goto j
	}
	pt = int32(*(*uint8)(unsafe.Add(a, uint32(bl)+16)))
	if pt != 4 {
		goto j
	}
	pu = *(*int32)(unsafe.Add(a, uint32(bl)+8))
	if pu < 0 {
		goto j
	}
	pv = *(*int32)(unsafe.Add(a, uint32(S)+12))
	m.StepsLeft = b - 1
	Fn4960(m, c+56, pv)
	a = m.M
	b = m.StepsLeft
	pw = m.ExcPending
	if pw != 0 {
		goto a
	}
	px = *(*int32)(unsafe.Add(a, uint32(S)+20))
	m.StepsLeft = b - 1
	Fn4960(m, c+32, px)
	a = m.M
	b = m.StepsLeft
	py = m.ExcPending
	if py != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	pz = Fn4918(m, 0, 119, c+56, c+32)
	a = m.M
	b = m.StepsLeft
	pA = m.ExcPending
	if pA != 0 {
		goto a
	}
	pB = *(*int32)(unsafe.Add(a, uint32(bl)+8))
	*(*int32)(unsafe.Add(a, uint32(pz)+16)) = pB
	h3 = 0
	m.StepsLeft = b - 1
	pC = Fn4918(m, l0, 60, h3, h3)
	a = m.M
	b = m.StepsLeft
	pD = m.ExcPending
	if pD != 0 {
		goto a
	}
	pE = int32(*(*uint8)(unsafe.Add(a, uint32(B)+4)))
	if pE&64 != 0 {
		goto o
	}
	pF = *(*int32)(unsafe.Add(a, uint32(B)))
	h4 = pF + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = h4
	if h4 != 0 {
		goto o
	}
	m.StepsLeft = b - 1
	Fn5416(m, B)
	a = m.M
	b = m.StepsLeft
	pG = m.ExcPending
	if pG != 0 {
		goto a
	}
	goto o
S:
	goto d9
cC:
	id = h9 - ia
	goto cD
cF:
	ii = 0
	m.StepsLeft = b - 1
	pZ = Fn4918(m, l0, 60, ii, ii)
	a = m.M
	b = m.StepsLeft
	p0 = m.ExcPending
	if p0 != 0 {
		goto a
	}
	goto e
R:
	ip = *(*int32)(unsafe.Add(a, uint32(d)+16))
	qi = int32(*(*uint16)(unsafe.Add(a, uint32(ip))))
	if qi != 129 {
		f = J
		goto b
	}
	m.StepsLeft = b - 1
	qj = Fn4936(m, c+64, ip)
	a = m.M
	b = m.StepsLeft
	qk = m.ExcPending
	if qk != 0 {
		goto a
	}
	if qj == 0 {
		f = J
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)+64))
	iq = *(*int32)(unsafe.Add(a, uint32(ab)+24))
	if iq == 0 {
		goto an
	}
	m.StepsLeft = b - 1
	aw = Fn5201(m, iq)
	a = m.M
	b = m.StepsLeft
	ql = m.ExcPending
	if ql != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 3
	qm = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	ir = qm<<1&8 ^ 24
	is = *(*int32)(unsafe.Add(a, uint32(ab)+16))
	it = *(*int32)(unsafe.Add(a, uint32(ab)+20))
	if bn != 0 {
		goto bl
	}
	ax = is
	dc = it
ea:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dc == 0 {
		goto ao
	}
	iu = int32(*(*uint8)(unsafe.Add(a, uint32(ax+8))))
	if iu == 6 {
		goto eb
	}
	if iu == 0 {
		goto aI
	}
	goto E
cz:
	db = *(*int32)(unsafe.Add(a, uint32(d)+20))
	ik = int32(*(*uint16)(unsafe.Add(a, uint32(db))))
	if ik == 257 {
		goto ec
	}
	if ik != 64 {
		f = J
		goto b
	}
	m.StepsLeft = b - 1
	p2 = Fn5140(m, db+8)
	a = m.M
	b = m.StepsLeft
	p3 = m.ExcPending
	if p3 != 0 {
		goto a
	}
	bn = p2
	goto R
ec:
	il = *(*int32)(unsafe.Add(a, uint32(db)+8))
	p4 = *(*int32)(unsafe.Add(a, uint32(il)+8))
	p5 = int32(*(*uint16)(unsafe.Add(a, uint32(il)+2)))
	m.StepsLeft = b - 1
	K = Fn4938(m, p4, p5, c+32)
	a = m.M
	b = m.StepsLeft
	p6 = m.ExcPending
	if p6 != 0 {
		goto a
	}
	p7 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	m.StepsLeft = b - 1
	p8 = Fn4939(m, c+56, K, p7)
	a = m.M
	b = m.StepsLeft
	p9 = m.ExcPending
	if p9 != 0 {
		goto a
	}
	qa = *(*int32)(unsafe.Add(a, uint32(K)+4))
	im = qa & 64
	if p8 != 0 {
		goto ed
	}
	if im != 0 {
		f = J
		goto b
	}
	qb = *(*int32)(unsafe.Add(a, uint32(K)))
	in = qb + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = in
	if in != 0 {
		f = J
		goto b
	}
	m.StepsLeft = b - 1
	Fn5416(m, K)
	a = m.M
	b = m.StepsLeft
	qc = m.ExcPending
	if qc != 0 {
		goto a
	}
	f = J
	goto b
ed:
	if im != 0 {
		goto aJ
	}
	qd = *(*int32)(unsafe.Add(a, uint32(K)))
	io = qd + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = io
	if io != 0 {
		goto aJ
	}
	m.StepsLeft = b - 1
	Fn5416(m, K)
	a = m.M
	b = m.StepsLeft
	qe = m.ExcPending
	if qe != 0 {
		goto a
	}
aJ:
	m.StepsLeft = b - 1
	qf = Fn5140(m, c+56)
	a = m.M
	b = m.StepsLeft
	qg = m.ExcPending
	if qg != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5095(m, c+56)
	a = m.M
	b = m.StepsLeft
	qh = m.ExcPending
	if qh != 0 {
		goto a
	}
	bn = qf
	goto R
aI:
	ax = ax + ir
	dc = dc + -1
	goto ea
eb:
	bo = *(*int32)(unsafe.Add(a, uint32(ax)))
	qn = int32(*(*int8)(unsafe.Add(a, uint32(bo)+16)))
	if 57 < qn {
		iv = bo
		goto ee
	}
	qo = *(*int32)(unsafe.Add(a, uint32(bo)+12))
	ay = 0
	m.StepsLeft = b - 1
	qp = Fn5102(m, bo+16, qo, ay, ay, ay, ay, ay)
	a = m.M
	b = m.StepsLeft
	qq = m.ExcPending
	if qq != 0 {
		goto a
	}
	if qp != 0 {
		goto E
	}
	qr = *(*int32)(unsafe.Add(a, uint32(ax)))
	iv = qr
ee:
	m.StepsLeft = b - 1
	qs = Fn5225(m, aw, iv, c+32)
	a = m.M
	b = m.StepsLeft
	qt = m.ExcPending
	if qt != 0 {
		goto a
	}
	goto aI
bD:
	qJ = int32(*(*uint16)(unsafe.Add(a, uint32(ac))))
	m.StepsLeft = b - 1
	qK = Fn5049(m, qJ)
	a = m.M
	b = m.StepsLeft
	if qK == 0 {
		goto ef
	}
	qL = int32(*(*uint16)(unsafe.Add(a, uint32(ac)+2)))
	qM = qL | 32768
	*(*uint16)(unsafe.Add(a, uint32(ac)+2)) = uint16(qM)
ef:
	m.StepsLeft = b - 1
	Fn4960(m, c+56, ac)
	a = m.M
	b = m.StepsLeft
	qN = m.ExcPending
	if qN != 0 {
		goto a
	}
	if u != 769 {
		goto aq
	}
	m.StepsLeft = b - 1
	Fn5052(m, c+56, l2)
	a = m.M
	b = m.StepsLeft
	qO = m.ExcPending
	if qO != 0 {
		goto a
	}
	goto aq
p:
	iy = az
	goto bC
bB:
	iw = *(*int32)(unsafe.Add(a, uint32(dg)+12))
	qB = *(*int32)(unsafe.Add(a, uint32(dh)+12))
	if iw != qB {
		az = qz
		goto p
	}
	ix = 16
	m.StepsLeft = b - 1
	qC = Fn7207(m, dg+ix, dh+ix, iw)
	a = m.M
	b = m.StepsLeft
	az = base.B2i32(qC == 0)
	goto p
bG:
	iB = 0
	m.StepsLeft = b - 1
	qG = Fn4918(m, c+56, 184, iB, iB)
	a = m.M
	b = m.StepsLeft
	qH = m.ExcPending
	if qH != 0 {
		goto a
	}
	goto bH
bF:
	if iA&4194304 == 0 {
		br = bq
		goto G
	}
	qE = *(*int32)(unsafe.Add(a, uint32(bp)))
	bp = qE
	goto bE
bI:
	*(*uint8)(unsafe.Add(a, uint32(L)+26)) = uint8(iE)
	qW = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = qW
	goto bJ
H:
	iJ = dk
	goto bL
bK:
	q1 = int32(*(*uint8)(unsafe.Add(a, uint32(iI)+16)))
	dk = base.B2i32(q1&2 == 0)
	goto H
ar:
	dq = 0
	goto bO
bP:
	iS = iR
	goto bQ
bR:
	iT = 20
	goto bS
bw:
	rC = 1
	*(*uint8)(unsafe.Add(a, uint32(p)+26)) = uint8(rC)
	rD = *(*int32)(unsafe.Add(a, uint32(c)+40))
	m.StepsLeft = b - 1
	rE = Fn5063(m, rD)
	a = m.M
	b = m.StepsLeft
	rF = m.ExcPending
	if rF != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = rE
	i0 = *(*int32)(unsafe.Add(a, _consts[65]))
	i1 = *(*int32)(unsafe.Add(a, uint32(i0)+52))
	*(*int32)(unsafe.Add(a, uint32(i0)+52)) = i1 + 8
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = i1
	C = 0
	rG = int32(*(*uint8)(unsafe.Add(a, uint32(p)+26)))
	if rG != 1 {
		q = C
		goto f
	}
	rH = int32(*(*uint8)(unsafe.Add(a, uint32(p)+25)))
	switch rH {
	case 0:
		goto eg
	case 1:
		goto eh
	default:
		q = C
		goto f
	}
aK:
	jq = dG + 40
	r2 = *(*int32)(unsafe.Add(a, uint32(jp)+120))
	r3 = *(*int32)(unsafe.Add(a, uint32(p)+8))
	U = *(*int32)(unsafe.Add(a, uint32(r2+r3<<4)+16))
	jr = *(*int32)(unsafe.Add(a, uint32(U)+8))
	if jr != 0 {
		dH = jr
		goto ei
	}
	m.StepsLeft = b - 1
	r4 = Fn5285(m, U)
	a = m.M
	b = m.StepsLeft
	r5 = *(*int32)(unsafe.Add(a, uint32(U)+8))
	dH = r5
ei:
	dI = *(*int32)(unsafe.Add(a, uint32(jq)+16))
	r6 = *(*int32)(unsafe.Add(a, uint32(jq)+12))
	js = *(*int32)(unsafe.Add(a, uint32(dI+(r6|dH)<<2)))
	if js == -1 {
		goto aL
	}
	dJ = dI + js
	jt = *(*int32)(unsafe.Add(a, uint32(dJ)+20))
	if jt == U {
		dL = dJ
		goto aM
	}
	bx = dJ
	by = jt
ej:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r7 = *(*int32)(unsafe.Add(a, uint32(bx)+16))
	if r7 != dH {
		goto T
	}
	if by == 0 {
		goto T
	}
	ju = *(*int32)(unsafe.Add(a, uint32(by)+12))
	r8 = *(*int32)(unsafe.Add(a, uint32(U)+12))
	if ju != r8 {
		goto T
	}
	m.StepsLeft = b - 1
	r9 = Fn7207(m, by+16, U+16, ju)
	a = m.M
	b = m.StepsLeft
	if r9 == 0 {
		dL = bx
		goto aM
	}
T:
	jv = *(*int32)(unsafe.Add(a, uint32(bx)+12))
	if jv == -1 {
		goto aL
	}
	dK = dI + jv
	jw = *(*int32)(unsafe.Add(a, uint32(dK)+20))
	if jw != U {
		bx = dK
		by = jw
		goto ej
	}
	dL = dK
aM:
	dM = dL
ek:
	if dM == 0 {
		q = C
		goto f
	}
	V = *(*int32)(unsafe.Add(a, uint32(dM)))
	jx = *(*int32)(unsafe.Add(a, uint32(V)+4))
	if jx&1 != 0 {
		q = V
		goto f
	}
	aB = *(*int32)(unsafe.Add(a, _consts[68]))
	if dG == aB {
		q = V
		goto f
	}
	if jx&4 != 0 {
		goto w
	}
	sa = *(*int32)(unsafe.Add(a, uint32(V)+12))
	sb = int32(*(*uint8)(unsafe.Add(a, uint32(sa)+16)))
	if sb&8 == 0 {
		goto w
	}
	if aB == 0 {
		goto el
	}
	sc = int32(*(*uint8)(unsafe.Add(a, uint32(aB)+16)))
	if sc&8 == 0 {
		goto w
	}
el:
	jy = *(*int32)(unsafe.Add(a, uint32(V)+16))
	if jy != 0 {
		goto em
	}
	jz = V
en:
	jA = *(*int32)(unsafe.Add(a, uint32(jz)+12))
	bz = jA
eo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bz != 0 {
		goto ep
	}
	aC = aB
eq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jB = base.B2i32(aC != 0)
	if aC == jA {
		dN = jB
		goto U
	}
	if aC == 0 {
		dN = jB
		goto U
	}
	sd = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	aC = sd
	goto eq
aN:
	jo = *(*int32)(unsafe.Add(a, _consts[68]))
	if jo == 0 {
		q = C
		goto f
	}
	r1 = *(*int32)(unsafe.Add(a, _consts[65]))
	dG = jo
	jp = r1
	goto aK
eg:
	rX = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if rX&15 != 1 {
		q = C
		goto f
	}
	dD = 0
	dE = *(*int32)(unsafe.Add(a, _consts[65]))
	if dE == dD {
		dF = dD
		goto V
	}
	rY = int32(*(*uint8)(unsafe.Add(a, uint32(dE)+6)))
	if rY&64 != 0 {
		dF = dD
		goto V
	}
	jm = *(*int32)(unsafe.Add(a, _consts[68]))
	if jm != 0 {
		goto er
	}
	rZ = *(*int32)(unsafe.Add(a, uint32(dE)+8))
	jn = base.B2i32(rZ != 0)
es:
	if jn == 0 {
		q = C
		goto f
	}
	goto aN
eh:
	i2 = *(*int32)(unsafe.Add(a, _consts[74]))
	rI = *(*int32)(unsafe.Add(a, _consts[65]))
	rJ = *(*int32)(unsafe.Add(a, uint32(rI)+120))
	rK = *(*int32)(unsafe.Add(a, uint32(p)+4))
	G = *(*int32)(unsafe.Add(a, uint32(rJ+rK<<4)+16))
	i3 = *(*int32)(unsafe.Add(a, uint32(G)+8))
	if i3 != 0 {
		ds = i3
		goto et
	}
	m.StepsLeft = b - 1
	rL = Fn5285(m, G)
	a = m.M
	b = m.StepsLeft
	rM = *(*int32)(unsafe.Add(a, uint32(G)+8))
	ds = rM
et:
	dt = *(*int32)(unsafe.Add(a, uint32(i2)+16))
	rN = *(*int32)(unsafe.Add(a, uint32(i2)+12))
	i4 = *(*int32)(unsafe.Add(a, uint32(dt+(rN|ds)<<2)))
	if i4 == -1 {
		goto aO
	}
	du = dt + i4
	i5 = *(*int32)(unsafe.Add(a, uint32(du)+20))
	if i5 == G {
		dw = du
		goto aP
	}
	bv = du
	bw = i5
eu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rO = *(*int32)(unsafe.Add(a, uint32(bv)+16))
	if rO != ds {
		goto W
	}
	if bw == 0 {
		goto W
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(bw)+12))
	rP = *(*int32)(unsafe.Add(a, uint32(G)+12))
	if i6 != rP {
		goto W
	}
	m.StepsLeft = b - 1
	rQ = Fn7207(m, bw+16, G+16, i6)
	a = m.M
	b = m.StepsLeft
	if rQ == 0 {
		dw = bv
		goto aP
	}
W:
	i7 = *(*int32)(unsafe.Add(a, uint32(bv)+12))
	if i7 == -1 {
		goto aO
	}
	dv = dt + i7
	i8 = *(*int32)(unsafe.Add(a, uint32(dv)+20))
	if i8 != G {
		bv = dv
		bw = i8
		goto eu
	}
	dw = dv
aP:
	dx = dw
ev:
	if dx == 0 {
		goto ew
	}
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	i9 = *(*int32)(unsafe.Add(a, _consts[65]))
	rR = *(*int32)(unsafe.Add(a, uint32(i9)+100))
	ja = *(*int32)(unsafe.Add(a, _consts[72]))
	rS = int32(*(*uint8)(unsafe.Add(a, uint32(dy))))
	if rS != 1 {
		goto ex
	}
	jd = int32(uint32(ja&16) >> 4)
ey:
	if jd == 0 {
		dG = dy
		jp = i9
		goto aK
	}
	q = C
	goto f
ew:
	je = *(*int32)(unsafe.Add(a, _consts[68]))
	if je == 0 {
		q = C
		goto f
	}
	jf = *(*int32)(unsafe.Add(a, uint32(je)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(jf)+12))
	rU = *(*int32)(unsafe.Add(a, uint32(G)+12))
	if ae != rU {
		q = C
		goto f
	}
	jg = 16
	jh = jf + jg
	ji = G + jg
	if jh != ji {
		goto ez
	}
	dC = 0
aQ:
	if dC == 0 {
		goto aN
	}
	q = C
	goto f
aO:
	dx = 0
	goto ev
ex:
	jb = 0
	if ja&8192 == jb {
		jc = jb
		goto eA
	}
	rT = *(*int32)(unsafe.Add(a, uint32(dy)+316))
	jc = base.B2i32(rT != rR)
eA:
	jd = jc
	goto ey
ez:
	dz = jh
	dA = ji
	dB = ae
eB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dB == 0 {
		goto eC
	}
	rV = int32(*(*uint8)(unsafe.Add(a, uint32(dA))))
	rW = int32(*(*uint8)(unsafe.Add(a, uint32(dz))))
	jj = 1
	jk = int32(*(*uint8)(unsafe.Add(a, uint32(rW)+uint32(_consts[70]))))
	jl = int32(*(*uint8)(unsafe.Add(a, uint32(rV)+uint32(_consts[70]))))
	if jk == jl {
		dz = dz + jj
		dA = dA + jj
		dB = dB + -1
		goto eB
	}
	dC = jk - jl
	goto aQ
eC:
	dC = base.B2i32(uint32(ae) < uint32(ae)) - base.B2i32(uint32(ae) < uint32(ae))
	goto aQ
V:
	jn = dF
	goto es
er:
	r0 = int32(*(*uint8)(unsafe.Add(a, uint32(jm)+16)))
	dF = base.B2i32(r0&2 == 0)
	goto V
aL:
	dM = 0
	goto ek
em:
	jz = jy
	goto en
eD:
	if dN != 0 {
		q = V
		goto f
	}
	goto w
eE:
	se = *(*int32)(unsafe.Add(a, uint32(bz)+8))
	bz = se
	goto eo
U:
	goto eD
ep:
	if bz != aB {
		goto eE
	}
	dN = 1
	goto U
by:
	jC = 20
	goto bz
F:
	aD = aD + ir
	dO = dO + -1
	goto bm
bn:
	sr = *(*int32)(unsafe.Add(a, uint32(aD)))
	m.StepsLeft = b - 1
	ss = Fn5236(m, aw, sr, c+32)
	a = m.M
	b = m.StepsLeft
	st = m.ExcPending
	if st != 0 {
		goto a
	}
	goto F
bo:
	so = *(*int32)(unsafe.Add(a, uint32(aD)))
	m.StepsLeft = b - 1
	sp = Fn5225(m, aw, so, c+32)
	a = m.M
	b = m.StepsLeft
	sq = m.ExcPending
	if sq != 0 {
		goto a
	}
	goto F
am:
	if D == 0 {
		goto aR
	}
	dY = e + 16
	dZ = 8415472
	jY = 9
eF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jZ = int32(*(*uint8)(unsafe.Add(a, uint32(dY))))
	j0 = int32(*(*uint8)(unsafe.Add(a, uint32(dZ))))
	if jZ != j0 {
		goto eG
	}
	j1 = 1
	j2 = jY + -1
	if j2 != 0 {
		dY = dY + j1
		dZ = dZ + j1
		jY = j2
		goto eF
	}
	j3 = 0
eH:
	if j3 != 0 {
		goto aR
	}
	j4 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if j4 != 0 {
		goto eI
	}
	j5 = 0
	m.StepsLeft = b - 1
	sJ = Fn4976(m, l0, 191, j5, j5)
	a = m.M
	b = m.StepsLeft
	sK = m.ExcPending
	if sK != 0 {
		goto a
	}
	goto e
bd:
	dT = jG - jH
	goto al
bf:
	jP = jL - jM
	goto bg
bj:
	jW = jS - jT
	goto bk
aR:
	if s != 16 {
		goto aS
	}
	j6 = 16
	d0 = e + j6
	d1 = 8415531
	j7 = j6
eJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j8 = int32(*(*uint8)(unsafe.Add(a, uint32(d0))))
	j9 = int32(*(*uint8)(unsafe.Add(a, uint32(d1))))
	if j8 != j9 {
		goto eK
	}
	ka = 1
	kb = j7 + -1
	if kb != 0 {
		d0 = d0 + ka
		d1 = d1 + ka
		j7 = kb
		goto eJ
	}
	kc = 0
eL:
	if kc != 0 {
		goto aS
	}
	sP = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if sP != 0 {
		goto c
	}
	kd = 0
	m.StepsLeft = b - 1
	sQ = Fn4976(m, l0, 192, kd, kd)
	a = m.M
	b = m.StepsLeft
	sR = m.ExcPending
	if sR != 0 {
		goto a
	}
	goto e
eG:
	j3 = jZ - j0
	goto eH
eI:
	if j4 != 1 {
		goto c
	}
	sL = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.StepsLeft = b - 1
	Fn4960(m, c+56, sL)
	a = m.M
	b = m.StepsLeft
	sM = m.ExcPending
	if sM != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	sN = Fn4976(m, l0, 191, c+56, 0)
	a = m.M
	b = m.StepsLeft
	sO = m.ExcPending
	if sO != 0 {
		goto a
	}
	goto e
aS:
	if v == 0 {
		goto aT
	}
	d2 = e + 16
	d3 = 8482945
	ke = 7
eM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kf = int32(*(*uint8)(unsafe.Add(a, uint32(d2))))
	kg = int32(*(*uint8)(unsafe.Add(a, uint32(d3))))
	if kf != kg {
		goto eN
	}
	kh = 1
	ki = ke + -1
	if ki != 0 {
		d2 = d2 + kh
		d3 = d3 + kh
		ke = ki
		goto eM
	}
	kj = 0
eO:
	if kj != 0 {
		goto aT
	}
	sS = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if sS != 1 {
		f = -1
		goto b
	}
	sT = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.StepsLeft = b - 1
	Fn4960(m, c+56, sT)
	a = m.M
	b = m.StepsLeft
	sU = m.ExcPending
	if sU != 0 {
		goto a
	}
	kk = 0
	m.StepsLeft = b - 1
	sV = Fn4976(m, l0, 193, c+56, kk)
	a = m.M
	b = m.StepsLeft
	sW = m.ExcPending
	if sW != 0 {
		goto a
	}
	f = kk
	goto b
eK:
	kc = j8 - j9
	goto eL
aT:
	if s != 13 {
		goto eP
	}
	kl = e + 16
	d4 = kl
	d5 = 8420981
	km = 13
eQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kn = int32(*(*uint8)(unsafe.Add(a, uint32(d4))))
	ko = int32(*(*uint8)(unsafe.Add(a, uint32(d5))))
	if kn != ko {
		goto eR
	}
	kp = 1
	kq = km + -1
	if kq != 0 {
		d4 = d4 + kp
		d5 = d5 + kp
		km = kq
		goto eQ
	}
	kr = 0
eS:
	if kr != 0 {
		goto eT
	}
	sX = *(*int32)(unsafe.Add(a, uint32(bd)+8))
	if sX == 0 {
		goto c
	}
	sY = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if sY != 0 {
		goto c
	}
	ks = 0
	m.StepsLeft = b - 1
	sZ = Fn4976(m, l0, 171, ks, ks)
	a = m.M
	b = m.StepsLeft
	s0 = m.ExcPending
	if s0 != 0 {
		goto a
	}
	goto e
eN:
	kj = kf - kg
	goto eO
z:
	if v == 0 {
		goto aU
	}
	ei = e + 16
	ej = 8474769
	kX = 7
eU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kY = int32(*(*uint8)(unsafe.Add(a, uint32(ei))))
	kZ = int32(*(*uint8)(unsafe.Add(a, uint32(ej))))
	if kY != kZ {
		goto eV
	}
	k0 = 1
	k1 = kX + -1
	if k1 != 0 {
		ei = ei + k0
		ej = ej + k0
		kX = k1
		goto eU
	}
	k2 = 0
eW:
	if k2 != 0 {
		goto aU
	}
	tD = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if tD == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4931(m, d+12)
	a = m.M
	b = m.StepsLeft
	tE = m.ExcPending
	if tE != 0 {
		goto a
	}
	bC = *(*int32)(unsafe.Add(a, uint32(d)+12))
	tF = int32(*(*uint16)(unsafe.Add(a, uint32(bC))))
	if tF != 64 {
		goto c
	}
	tG = int32(*(*uint8)(unsafe.Add(a, uint32(bC)+16)))
	if tG != 6 {
		goto c
	}
	k3 = *(*int32)(unsafe.Add(a, uint32(bC)+8))
	ek = *(*int32)(unsafe.Add(a, uint32(k3)+12))
	if 255 < uint32(ek) {
		goto c
	}
	k4 = k3 + 16
	k5 = k4 + ek
	F = k4
	W = 0
eX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = k5 - F
	k6 = 0
	if F&3 == k6 {
		goto aV
	}
	if N == 0 {
		goto aV
	}
	tH = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if tH != 37 {
		goto eY
	}
	af = F
	ag = N
s:
	bF = af
	li = ag
eZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	tN = int32(*(*uint8)(unsafe.Add(a, uint32(bF))))
	if tN != 37 {
		goto e0
	}
	bG = bF
e1:
	if bG == 0 {
		goto e2
	}
	lk = bG + 1
	if lk == k5 {
		goto c
	}
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(lk))))
	if eo == 37 {
		ll = W
		goto e3
	}
	if eo == 115 {
		goto e4
	}
	if eo != 100 {
		goto c
	}
e4:
	ll = W + 1
e3:
	F = bG + 2
	W = ll
	goto eX
eP:
	if E == 0 {
		goto e5
	}
	d8 = e + 16
	d9 = 8494949
	kA = 11
e6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kB = int32(*(*uint8)(unsafe.Add(a, uint32(d8))))
	kC = int32(*(*uint8)(unsafe.Add(a, uint32(d9))))
	if kB != kC {
		goto e7
	}
	kD = 1
	kE = kA + -1
	if kE != 0 {
		d8 = d8 + kD
		d9 = d9 + kD
		kA = kE
		goto e6
	}
	kF = 0
e8:
	if kF != 0 {
		goto z
	}
	s5 = *(*int32)(unsafe.Add(a, uint32(bd)+8))
	if s5 == 0 {
		goto c
	}
	s6 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if s6 != 2 {
		goto c
	}
	ea = *(*int32)(unsafe.Add(a, uint32(d)+12))
	s7 = int32(*(*uint16)(unsafe.Add(a, uint32(ea))))
	if s7 != 516 {
		goto c
	}
	bA = *(*int32)(unsafe.Add(a, uint32(ea)+8))
	s8 = int32(*(*uint16)(unsafe.Add(a, uint32(bA))))
	if s8 != 64 {
		goto c
	}
	s9 = int32(*(*uint8)(unsafe.Add(a, uint32(bA)+16)))
	if s9 != 6 {
		goto c
	}
	ta = *(*int32)(unsafe.Add(a, uint32(ea)+12))
	tb = int32(*(*uint16)(unsafe.Add(a, uint32(ta))))
	if tb != 128 {
		goto c
	}
	tc = *(*int32)(unsafe.Add(a, uint32(d)+16))
	td = int32(*(*uint16)(unsafe.Add(a, uint32(tc))))
	if td != 64 {
		goto c
	}
	te = *(*int32)(unsafe.Add(a, uint32(bA)+8))
	tf = int32(*(*uint16)(unsafe.Add(a, uint32(bA)+2)))
	m.StepsLeft = b - 1
	H = Fn4944(m, te, tf, c+32)
	a = m.M
	b = m.StepsLeft
	tg = m.ExcPending
	if tg != 0 {
		goto a
	}
	th = *(*int32)(unsafe.Add(a, uint32(H)+12))
	if th != 13 {
		goto t
	}
	kG = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ti = *(*int32)(unsafe.Add(a, uint32(d)+12))
	tj = *(*int32)(unsafe.Add(a, uint32(ti)+12))
	kH = H + 16
	kI = 8420967
	if kH != kI {
		goto e9
	}
	ee = 0
aW:
	if ee != 0 {
		goto t
	}
	tm = *(*int32)(unsafe.Add(a, uint32(tj)+8))
	if tm != 0 {
		goto t
	}
	tn = int32(*(*uint8)(unsafe.Add(a, uint32(kG)+16)))
	if tn != 4 {
		goto t
	}
	bB = 0
	kM = *(*int32)(unsafe.Add(a, uint32(kG)+8))
	if kM < bB {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = kM
	to = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+56)) = uint8(to)
	m.StepsLeft = b - 1
	tp = Fn4976(m, l0, 172, c+56, 0)
	a = m.M
	b = m.StepsLeft
	tq = m.ExcPending
	if tq != 0 {
		goto a
	}
	tr = int32(*(*uint8)(unsafe.Add(a, uint32(H)+4)))
	if tr&64 != 0 {
		f = bB
		goto b
	}
	ts = *(*int32)(unsafe.Add(a, uint32(H)))
	kN = ts + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = kN
	if kN == 0 {
		kP = bB
		goto aX
	}
	f = bB
	goto b
eT:
	d6 = kl
	d7 = 8420967
	kt = 13
fa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ku = int32(*(*uint8)(unsafe.Add(a, uint32(d6))))
	kv = int32(*(*uint8)(unsafe.Add(a, uint32(d7))))
	if ku != kv {
		goto fb
	}
	kw = 1
	kx = kt + -1
	if kx != 0 {
		d6 = d6 + kw
		d7 = d7 + kw
		kt = kx
		goto fa
	}
	ky = 0
fc:
	if ky != 0 {
		goto z
	}
	s1 = *(*int32)(unsafe.Add(a, uint32(bd)+8))
	if s1 == 0 {
		goto c
	}
	s2 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if s2 != 0 {
		goto c
	}
	kz = 0
	m.StepsLeft = b - 1
	s3 = Fn4976(m, l0, 172, kz, kz)
	a = m.M
	b = m.StepsLeft
	s4 = m.ExcPending
	if s4 != 0 {
		goto a
	}
	goto e
eR:
	kr = kn - ko
	goto eS
fb:
	ky = ku - kv
	goto fc
e5:
	if s != 16 {
		goto z
	}
	kQ = 16
	eg = e + kQ
	eh = 8412353
	kR = kQ
fd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kS = int32(*(*uint8)(unsafe.Add(a, uint32(eg))))
	kT = int32(*(*uint8)(unsafe.Add(a, uint32(eh))))
	if kS != kT {
		goto fe
	}
	kU = 1
	kV = kR + -1
	if kV != 0 {
		eg = eg + kU
		eh = eh + kU
		kR = kV
		goto fd
	}
	kW = 0
ff:
	if kW != 0 {
		goto z
	}
	tw = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if tw != 2 {
		f = -1
		goto b
	}
	tx = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.StepsLeft = b - 1
	Fn4960(m, c+32, tx)
	a = m.M
	b = m.StepsLeft
	ty = m.ExcPending
	if ty != 0 {
		goto a
	}
	tz = *(*int32)(unsafe.Add(a, uint32(d)+16))
	m.StepsLeft = b - 1
	Fn4960(m, c+56, tz)
	a = m.M
	b = m.StepsLeft
	tA = m.ExcPending
	if tA != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	tB = Fn4976(m, l0, 194, c+32, c+56)
	a = m.M
	b = m.StepsLeft
	tC = m.ExcPending
	if tC != 0 {
		goto a
	}
	goto o
e7:
	kF = kB - kC
	goto e8
aX:
	m.StepsLeft = b - 1
	Fn5416(m, H)
	a = m.M
	b = m.StepsLeft
	tv = m.ExcPending
	if tv != 0 {
		goto a
	}
	f = kP
	goto b
t:
	tt = int32(*(*uint8)(unsafe.Add(a, uint32(H)+4)))
	if tt&64 != 0 {
		f = -1
		goto b
	}
	ef = -1
	tu = *(*int32)(unsafe.Add(a, uint32(H)))
	kO = tu + ef
	*(*int32)(unsafe.Add(a, uint32(H))) = kO
	if kO != 0 {
		f = ef
		goto b
	}
	kP = ef
	goto aX
e9:
	eb = kH
	ec = kI
	ed = 13
fg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ed == 0 {
		goto fh
	}
	tk = int32(*(*uint8)(unsafe.Add(a, uint32(ec))))
	tl = int32(*(*uint8)(unsafe.Add(a, uint32(eb))))
	kJ = 1
	kK = int32(*(*uint8)(unsafe.Add(a, uint32(tl)+uint32(_consts[70]))))
	kL = int32(*(*uint8)(unsafe.Add(a, uint32(tk)+uint32(_consts[70]))))
	if kK == kL {
		eb = eb + kJ
		ec = ec + kJ
		ed = ed + -1
		goto fg
	}
	ee = kK - kL
	goto aW
fh:
	ee = 0
	goto aW
fe:
	kW = kS - kT
	goto ff
aU:
	eA = *(*int32)(unsafe.Add(a, uint32(jD)+48))
	if e == eA {
		goto fi
	}
	uS = *(*int32)(unsafe.Add(a, uint32(eA)+12))
	if s != uS {
		goto c
	}
	l8 = 16
	eB = 0
	if s == eB {
		eE = eB
		goto aY
	}
	eC = e + l8
	eD = eA + l8
	l9 = s
fj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ma = int32(*(*uint8)(unsafe.Add(a, uint32(eC))))
	mb = int32(*(*uint8)(unsafe.Add(a, uint32(eD))))
	if ma != mb {
		goto fk
	}
	mc = 1
	md = l9 + -1
	if md != 0 {
		eC = eC + mc
		eD = eD + mc
		l9 = md
		goto fj
	}
	eE = eB
aY:
	if eE != 0 {
		goto c
	}
fi:
	uT = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if uT != 1 {
		f = -1
		goto b
	}
	uU = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.StepsLeft = b - 1
	Fn4960(m, c+56, uU)
	a = m.M
	b = m.StepsLeft
	uV = m.ExcPending
	if uV != 0 {
		goto a
	}
	me = 0
	m.StepsLeft = b - 1
	uW = Fn4976(m, l0, 110, c+56, me)
	a = m.M
	b = m.StepsLeft
	uX = m.ExcPending
	if uX != 0 {
		goto a
	}
	f = me
	goto b
eV:
	k2 = kY - kZ
	goto eW
e2:
	tO = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if W != tO+-1 {
		goto c
	}
	if ek != 0 {
		goto fl
	}
	tP = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(tP)
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 6
	tQ = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = tQ
	goto e
X:
	bG = 0
	goto e1
h:
	if O == 0 {
		goto X
	}
	tL = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if tL == 37 {
		en = w
		bE = x
		goto aZ
	}
	if uint32(x) < 4 {
		en = w
		bE = x
		goto aZ
	}
	bD = w
	el = x
fm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	tM = *(*int32)(unsafe.Add(a, uint32(bD)))
	lf = tM ^ 623191333
	lg = -2139062144
	if (16843008-lf|lf)&lg != lg {
		af = bD
		ag = el
		goto s
	}
	lh = bD + 4
	em = el + -4
	if 3 < uint32(em) {
		bD = lh
		el = em
		goto fm
	}
	en = lh
	bE = em
aZ:
	if bE == 0 {
		goto X
	}
	af = en
	ag = bE
	goto s
aV:
	O = base.B2i32(N != k6)
	w = F
	x = N
	goto h
eY:
	aE = N + -1
	k7 = 0
	k8 = base.B2i32(aE != k7)
	aF = F + 1
	if aF&3 == k7 {
		O = k8
		w = aF
		x = aE
		goto h
	}
	if aE == 0 {
		O = k8
		w = aF
		x = aE
		goto h
	}
	tI = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	if tI == 37 {
		af = aF
		ag = aE
		goto s
	}
	aG = N + -2
	k9 = 0
	la = base.B2i32(aG != k9)
	aH = F + 2
	if aH&3 == k9 {
		O = la
		w = aH
		x = aG
		goto h
	}
	if aG == 0 {
		O = la
		w = aH
		x = aG
		goto h
	}
	tJ = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
	if tJ == 37 {
		af = aH
		ag = aG
		goto s
	}
	aI = N + -3
	lb = 0
	lc = base.B2i32(aI != lb)
	ld = 3
	aJ = F + ld
	if aJ&ld == lb {
		O = lc
		w = aJ
		x = aI
		goto h
	}
	if aI == 0 {
		O = lc
		w = aJ
		x = aI
		goto h
	}
	tK = int32(*(*uint8)(unsafe.Add(a, uint32(aJ))))
	if tK == 37 {
		af = aJ
		ag = aI
		goto s
	}
	le = N + -4
	O = base.B2i32(le != 0)
	w = F + 4
	x = le
	goto h
e0:
	lj = li + -1
	if lj != 0 {
		bF = bF + 1
		li = lj
		goto eZ
	}
	goto X
fl:
	if W != 0 {
		goto fn
	}
	ah = 0
fo:
	ep = d + 16
	eq = ah
	er = W
fp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if er != 0 {
		goto fq
	}
	lm = *(*int32)(unsafe.Add(a, uint32(bC)+8))
	ln = lm + 16
	tT = *(*int32)(unsafe.Add(a, uint32(lm)+12))
	lo = ln + tT
	es = 0
	j = ln
	I = es
	ai = es
	et = es
	aK = -1
fr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = lo - j
	lp = 0
	if j&3 == lp {
		goto a0
	}
	if t == 0 {
		goto a0
	}
	tU = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if tU != 37 {
		goto fs
	}
	aj = j
	ak = t
u:
	bJ = aj
	lB = ak
ft:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t0 = int32(*(*uint8)(unsafe.Add(a, uint32(bJ))))
	if t0 != 37 {
		goto fu
	}
	al = bJ
fv:
	if al == 0 {
		goto fw
	}
	lD = al + 1
	lE = int32(*(*uint8)(unsafe.Add(a, uint32(al)+1)))
	if lE == 37 {
		goto fx
	}
	ex = al
fy:
	if ex != j {
		goto fz
	}
	aT = I
	lI = lE
	lJ = et
	ey = aK
fA:
	lK = lI & 255
	if lK != 37 {
		goto fB
	}
	lN = aT
	lO = ai
	lP = lJ
	lQ = ey
fC:
	j = al + 2
	I = lN
	ai = lO
	et = lP
	aK = lQ
	goto fr
fn:
	m.StepsLeft = b - 1
	tR = Fn5419(m, 24, W, 0)
	a = m.M
	b = m.StepsLeft
	tS = m.ExcPending
	if tS != 0 {
		goto a
	}
	ah = tR
	goto fo
fq:
	uQ = *(*int32)(unsafe.Add(a, uint32(ep)))
	m.StepsLeft = b - 1
	Fn4960(m, eq, uQ)
	a = m.M
	b = m.StepsLeft
	uR = m.ExcPending
	if uR != 0 {
		goto a
	}
	ep = ep + 4
	eq = eq + 24
	er = er + -1
	goto fp
fw:
	if lo != j {
		goto fD
	}
	bK = I
	h = et
	lU = aK
fE:
	ur = 28
	us = *(*int32)(unsafe.Add(a, _consts[65]))
	ut = *(*int32)(unsafe.Add(a, uint32(us)+64))
	X = ut + lU*ur
	switch bK + -1 {
	case 0:
		goto fF
	case 1:
		goto fG
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(X)+16)) = bK
	uG = 56
	*(*uint8)(unsafe.Add(a, uint32(h)+24)) = uint8(uG)
	m.StepsLeft = b - 1
	Fn4993(m, l0, h)
	a = m.M
	b = m.StepsLeft
	uH = 28
	l4 = *(*int32)(unsafe.Add(a, _consts[65]))
	aW = *(*int32)(unsafe.Add(a, uint32(l4)+44))
	*(*int32)(unsafe.Add(a, uint32(l4)+44)) = aW + 1
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = aW
	l5 = *(*int32)(unsafe.Add(a, _consts[65]))
	ez = int32(uint32(bK<<2+15) >> 4)
fH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 1 < uint32(ez) {
		goto fI
	}
	Y = h + -24
fJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if Y+24 == X {
		goto a1
	}
	uI = int32(*(*uint8)(unsafe.Add(a, uint32(Y+20))))
	switch uI + -54 {
	case 0:
		goto fK
	case 1:
		goto fL
	default:
	}
A:
	Y = Y + -28
	goto fJ
Y:
	al = 0
	goto fv
i:
	if P == 0 {
		goto Y
	}
	tY = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if tY == 37 {
		ew = y
		bI = z
		goto a2
	}
	if uint32(z) < 4 {
		ew = y
		bI = z
		goto a2
	}
	bH = y
	eu = z
fM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	tZ = *(*int32)(unsafe.Add(a, uint32(bH)))
	ly = tZ ^ 623191333
	lz = -2139062144
	if (16843008-ly|ly)&lz != lz {
		aj = bH
		ak = eu
		goto u
	}
	lA = bH + 4
	ev = eu + -4
	if 3 < uint32(ev) {
		bH = lA
		eu = ev
		goto fM
	}
	ew = lA
	bI = ev
a2:
	if bI == 0 {
		goto Y
	}
	aj = ew
	ak = bI
	goto u
a0:
	P = base.B2i32(t != lp)
	y = j
	z = t
	goto i
fs:
	aL = t + -1
	lq = 0
	lr = base.B2i32(aL != lq)
	aM = j + 1
	if aM&3 == lq {
		P = lr
		y = aM
		z = aL
		goto i
	}
	if aL == 0 {
		P = lr
		y = aM
		z = aL
		goto i
	}
	tV = int32(*(*uint8)(unsafe.Add(a, uint32(aM))))
	if tV == 37 {
		aj = aM
		ak = aL
		goto u
	}
	aN = t + -2
	ls = 0
	lt = base.B2i32(aN != ls)
	aO = j + 2
	if aO&3 == ls {
		P = lt
		y = aO
		z = aN
		goto i
	}
	if aN == 0 {
		P = lt
		y = aO
		z = aN
		goto i
	}
	tW = int32(*(*uint8)(unsafe.Add(a, uint32(aO))))
	if tW == 37 {
		aj = aO
		ak = aN
		goto u
	}
	aP = t + -3
	lu = 0
	lv = base.B2i32(aP != lu)
	lw = 3
	aQ = j + lw
	if aQ&lw == lu {
		P = lv
		y = aQ
		z = aP
		goto i
	}
	if aP == 0 {
		P = lv
		y = aQ
		z = aP
		goto i
	}
	tX = int32(*(*uint8)(unsafe.Add(a, uint32(aQ))))
	if tX == 37 {
		aj = aQ
		ak = aP
		goto u
	}
	lx = t + -4
	P = base.B2i32(lx != 0)
	y = j + 4
	z = lx
	goto i
fu:
	lC = lB + -1
	if lC != 0 {
		bJ = bJ + 1
		lB = lC
		goto ft
	}
	goto Y
fz:
	t1 = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+56)) = uint8(t1)
	aR = ex - j
	m.StepsLeft = b - 1
	aS = Fn5415(m, aR&-8+24)
	a = m.M
	b = m.StepsLeft
	t2 = m.ExcPending
	if t2 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aS)+12)) = aR
	lF = 0
	*(*int32)(unsafe.Add(a, uint32(aS)+8)) = lF
	*(*int64)(unsafe.Add(a, uint32(aS))) = 94489280513
	lG = aS + 16
	if aR == lF {
		goto fN
	}
	base.MemoryCopy(m, lG, j, aR)
fN:
	t3 = 0
	*(*uint8)(unsafe.Add(a, uint32(lG+aR))) = uint8(t3)
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = 262
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = aS
	if I != 0 {
		lH = aK
		goto fO
	}
	t4 = *(*int32)(unsafe.Add(a, _consts[65]))
	t5 = *(*int32)(unsafe.Add(a, uint32(t4)+60))
	lH = t5
fO:
	m.StepsLeft = b - 1
	t6 = Fn5043(m, l0, I, c+56)
	a = m.M
	b = m.StepsLeft
	t7 = m.ExcPending
	if t7 != 0 {
		goto a
	}
	t8 = int32(*(*uint8)(unsafe.Add(a, uint32(lD))))
	aT = I + 1
	lI = t8
	lJ = t6
	ey = lH
	goto fA
fx:
	ex = lD
	goto fy
fB:
	if lK == 100 {
		goto fP
	}
	aU = ah + ai*24
	t9 = int32(*(*uint8)(unsafe.Add(a, uint32(aU))))
	if t9 != 1 {
		goto B
	}
	ua = int32(*(*uint8)(unsafe.Add(a, uint32(aU)+16)))
	switch ua + -6 {
	case 0:
		goto B
	case 1:
		goto fQ
	default:
	}
	m.StepsLeft = b - 1
	Fn5114(m, aU+8)
	a = m.M
	b = m.StepsLeft
	ud = m.ExcPending
	if ud != 0 {
		goto a
	}
B:
	if aT != 0 {
		lM = ey
		goto fR
	}
	ug = *(*int32)(unsafe.Add(a, _consts[65]))
	uh = *(*int32)(unsafe.Add(a, uint32(ug)+60))
	lM = uh
fR:
	m.StepsLeft = b - 1
	ui = Fn5043(m, l0, aT, ah+ai*24)
	a = m.M
	b = m.StepsLeft
	uj = m.ExcPending
	if uj != 0 {
		goto a
	}
	lN = aT + 1
	lO = ai + 1
	lP = ui
	lQ = lM
	goto fC
fP:
	lL = ah + ai*24
	m.StepsLeft = b - 1
	ue = Fn4976(m, lL, 51, lL, 0)
	a = m.M
	b = m.StepsLeft
	uf = m.ExcPending
	if uf != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(ue)+16)) = 4
	goto B
fQ:
	m.StepsLeft = b - 1
	ub = Fn4976(m, aU, 51, aU, 0)
	a = m.M
	b = m.StepsLeft
	uc = m.ExcPending
	if uc != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(ub)+16)) = 6
	goto B
fD:
	uk = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+56)) = uint8(uk)
	m.StepsLeft = b - 1
	aV = Fn5415(m, t&-8+24)
	a = m.M
	b = m.StepsLeft
	ul = m.ExcPending
	if ul != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aV)+12)) = t
	lR = 0
	*(*int32)(unsafe.Add(a, uint32(aV)+8)) = lR
	*(*int64)(unsafe.Add(a, uint32(aV))) = 94489280513
	lS = aV + 16
	if t == lR {
		goto fS
	}
	base.MemoryCopy(m, lS, j, t)
fS:
	um = 0
	*(*uint8)(unsafe.Add(a, uint32(lS+t))) = uint8(um)
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = 262
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = aV
	if I != 0 {
		lT = aK
		goto fT
	}
	un = *(*int32)(unsafe.Add(a, _consts[65]))
	uo = *(*int32)(unsafe.Add(a, uint32(un)+60))
	lT = uo
fT:
	m.StepsLeft = b - 1
	up = Fn5043(m, l0, I, c+56)
	a = m.M
	b = m.StepsLeft
	uq = m.ExcPending
	if uq != 0 {
		goto a
	}
	bK = I + 1
	h = up
	lU = lT
	goto fE
Z:
	m.StepsLeft = b - 1
	Fn5416(m, ah)
	a = m.M
	b = m.StepsLeft
	uP = m.ExcPending
	if uP != 0 {
		goto a
	}
	goto e
a1:
	goto Z
fU:
	*(*uint8)(unsafe.Add(a, uint32(h)+25)) = uint8(lV)
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = 6
	uM = 51
	*(*uint8)(unsafe.Add(a, uint32(h)+24)) = uint8(uM)
	uN = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+26)) = uint8(uN)
	uO = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = -1
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = uO
	m.StepsLeft = b - 1
	Fn4993(m, l0, h)
	a = m.M
	b = m.StepsLeft
	goto a1
fG:
	lZ = 0
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = lZ
	uD = 53
	*(*uint8)(unsafe.Add(a, uint32(h)+24)) = uint8(uD)
	uE = int32(*(*uint8)(unsafe.Add(a, uint32(X)+26)))
	*(*uint8)(unsafe.Add(a, uint32(h)+25)) = uint8(uE)
	uF = *(*int32)(unsafe.Add(a, uint32(X)+8))
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = uF
	m.StepsLeft = b - 1
	Fn4993(m, l0, h)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = -1
	*(*int32)(unsafe.Add(a, uint32(X)+24)) = lZ
	*(*int64)(unsafe.Add(a, uint32(X)+8)) = -1
	goto Z
fF:
	lV = int32(*(*uint8)(unsafe.Add(a, uint32(h)+26)))
	if lV != 1 {
		goto fU
	}
	uu = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(uu)
	uv = 28
	uw = *(*int32)(unsafe.Add(a, _consts[65]))
	ux = *(*int32)(unsafe.Add(a, uint32(uw)+120))
	uy = *(*int32)(unsafe.Add(a, uint32(h)+8))
	lW = 4
	lX = ux + uy<<(uint(lW)%32)
	vz = *(*int64)(unsafe.Add(a, uint32(lX)))
	uz = *(*int32)(unsafe.Add(a, uint32(lX)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = uz
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = vz
	uA = *(*int32)(unsafe.Add(a, _consts[65]))
	uB = *(*int32)(unsafe.Add(a, uint32(uA)+120))
	uC = *(*int32)(unsafe.Add(a, uint32(h)+8))
	lY = 0
	*(*int32)(unsafe.Add(a, uint32(uB+uC<<(uint(lW)%32))+8)) = lY
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = -1
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = lY
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = -1
	goto Z
fI:
	uL = *(*int32)(unsafe.Add(a, uint32(l5)+44))
	*(*int32)(unsafe.Add(a, uint32(l5)+44)) = uL + 1
	ez = ez + -1
	goto fH
fK:
	l7 = Y + 8
	uK = *(*int32)(unsafe.Add(a, uint32(l7)))
	if uK != -1 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(l7))) = aW
	goto A
fL:
	l6 = Y + 8
	uJ = *(*int32)(unsafe.Add(a, uint32(l6)))
	if uJ != -1 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aW
	*(*int32)(unsafe.Add(a, uint32(l6))) = aW
	goto A
fk:
	eE = ma - mb
	goto aY
fV:
	if eF == 0 {
		goto l
	}
	m.StepsLeft = b - 1
	u7 = Fn5058(m, l0, d, r, eF)
	a = m.M
	b = m.StepsLeft
	u8 = m.ExcPending
	if u8 != 0 {
		goto a
	}
	if u7 == -1 {
		goto l
	}
	goto e
ai:
	goto fV
m:
	eF = 0
	goto ai
C:
	aX = aX + 8
	goto a8
}
func Fn5377(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, c, v, k, l, n, o, h, i, p, q, j, d, r, s, e int32
	var f, t, w, u int32
	g = *(*int32)(unsafe.Add(b, uint32(l1<<2)+uint32(_consts[75])))
	m.StepsLeft = a - 1
	c = Fn5406(m, l0, g)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		m.StepsLeft = a
		return 0
	}
	if c == 0 {
	} else {
		k = c & -2097152
		l = int32(uint32(c)>>12) & 511
		*(*int32)(unsafe.Add(b, uint32(k|l<<2)+416)) = l1 | -2147483648
		if int32(1)<<(uint(l1)%32)&1072889856 == 0 {
		} else {
			n = 2
			if uint32(n) < uint32(g) {
				o = g
			} else {
				o = n
			}
			h = l<<2 + k + 420
			i = 65536
			p = o + -1
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				*(*int32)(unsafe.Add(b, uint32(h))) = i | (l1 | -1073741824)
				q = p + -1
				if q != 0 {
					h = h + 4
					i = i + 65536
					p = q
					continue
				}
				break
				break
			}
		}
		j = l1 << 2
		d = *(*int32)(unsafe.Add(b, uint32(j)+uint32(_consts[76])))
		r = c + d
		*(*int32)(unsafe.Add(b, uint32(l0+j)+20)) = r
		s = *(*int32)(unsafe.Add(b, uint32(j)+uint32(_consts[77])))
		e = 0
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			f = c + d<<1 + e
			*(*int32)(unsafe.Add(b, uint32(r+e))) = f
			t = 16711935
			w = *(*int32)(unsafe.Add(b, uint32(l0)+16))
			*(*int32)(unsafe.Add(b, uint32(f+-4))) = base.I32_rotr(f&t, int32(8)) | base.I32_rotr(f, int32(24))&t ^ w
			u = e + d
			if d*(s+-2) != u {
				e = u
				continue
			}
			break
			break
		}
		*(*int32)(unsafe.Add(b, uint32(c+d*(s+-1)))) = 0
	}
	m.StepsLeft = a
	return c
}
func Fn5646(m *base.Module, l0 int32, l1 int32) {
	ae := m.StepsLeft
	a := m.M
	var eF, jj, jk, jl, jm, jn, jo, jp, jq, jr, js, jt, ju, jv, jw, jx int32
	var jy, jz, jA, jB, jC, jD, jE, jF, jG, jH, jI, jJ, jK, jL, jM, jN int32
	var jO, jP, jQ, jR, jS, jT, jU, jV, jW, jX, jY, l, eG, jZ, j0, j1 int32
	var j2, j3, j4, j5, j6, j7, j8, j9, ka, kb, kc, kd, ke, kf, kg, kh int32
	var ki, kj, kk, kl, km, kn, ko, kp, kq, kr, ks, kt, ku, kv, kw, kx int32
	var ky, kz, kA, kB, kC, kD, kE, kF, kG, kH, kI, kJ, kK, eH, eI, eJ int32
	var eK, eL, eM, eN, eO, eP, eQ, eR, eS, eT, eU, eV, eW, eX, eY, eZ int32
	var e0, e1, e2, e3, e4, e5, e6, e7, e8, e9, fa, fb, fc, fd, fe, ff int32
	var fg, o, fh, af, al, fi, fj, fk, fl, fm, fn, fo, fp, fq, fr, fs int32
	var f, p, ft, am, b, fu, fv, fw, fx, fy, fz, q, an, fA, kL, fB int32
	var r, ao, ap, s, aq, fC, fD, t, fE, ar, fF, u, as, fG, v, at int32
	var fH, kM, w, au, x, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF int32
	var aG, aH, aI, fI, aJ, fJ, aK, aL, aM, aN, aO, fK, aP, fL, aQ, aR int32
	var aS, aT, fM, aU, fN, aV, fO, aW, aX, aY, fP, fQ, aZ, a0, a1, fR int32
	var a2, fS, a3, fT, fU, fV, a4, fW, a5, a6, fX, a7, fY, a8, a9, ba int32
	var fZ, bb, f0, bc, f1, f2, bd, f3, f4, f5, ag, be, bf, bg, bh, bi int32
	var bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, f6, f7, f8, f9, ga int32
	var gb, gc, gd, ge, gf, gg, gh, gi, gj, gk, gl, gm, gn, gp, gq, gr int32
	var gs, gt, gu, gv, y, gw, ah, bu, gx, gy, gz, gA, gB, gC, gD, gE int32
	var g, z, gF, bv, c, gG, gH, gI, gJ, A, bw, gK, kN, B, bx, gL int32
	var C, by, bz, gM, gN, D, gO, bA, gP, E, bB, gQ, F, bC, gR, kO int32
	var G, bD, bE, H, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ int32
	var bR, gS, bS, gT, bT, bU, gU, bV, gV, bW, bX, bY, bZ, b0, b1, b2 int32
	var gW, b3, gX, b4, gY, b5, b6, b7, gZ, g0, b8, b9, ca, g1, cb, cc int32
	var g2, g3, g4, g5, cd, g6, ce, cf, g7, cg, g8, ch, g9, ha, ci, cj int32
	var ck, hb, cl, hc, cm, hd, he, hf, ai, cn, co, cp, cq, cr, cs, ct int32
	var cu, cv, cw, cx, cy, cz, cA, cB, cC, hg, hh, hi, hj, hk, hl, hm int32
	var hn, ho, hp, hq, hr, hs, ht, hu, hv, hw, hx, hy, hz, hA, hB, hC int32
	var hD, hE, I, hF, aj, cD, hG, hH, hI, hJ, hK, hL, hM, hN, h, J int32
	var hO, cE, d, hP, hQ, hR, hS, K, cF, hT, kP, hU, L, cG, cH, N int32
	var cI, hV, hW, O, hX, cJ, hY, P, cK, hZ, Q, cL, h0, kQ, R, cM int32
	var S, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0, h1 int32
	var c1, h2, c2, h3, c3, c4, h4, c5, c6, c7, c8, c9, da, db, h5, dc int32
	var h6, dd, de, df, h7, dg, h8, h9, dh, di, dj, ia, dk, ib, dl, ic int32
	var id, ie, dm, ig, dn, do, ih, dp, ii, dq, ij, dr, ds, dt, ik, du int32
	var il, im, dv, in, io, ip, T, dw, dx, dy, dz, dA, dB, dC, dD, dE int32
	var dF, dG, dH, dI, dJ, dK, dL, iq, ir, is, it, iu, iv, iw, ix, iy int32
	var iz, iA, iB, iC, iD, iE, iF, iG, iH, iI, iJ, iK, iL, iM, iN, iO int32
	var U, iP, ak, dM, iQ, iR, iS, iT, iU, iV, iW, iX, i, V, iY, dN int32
	var e, iZ, i0, i1, i2, W, dO, i3, kR, i4, X, dP, dQ, Y, dR, i5 int32
	var i6, Z, i7, dS, i8, aa, dT, i9, ab, dU, ja, kS, dV, dW, ac, dX int32
	var dY, dZ, d0, d1, d2, ad, d3, d4, jb, d5, d6, jc, d7, jd, d8, je int32
	var d9, ea, eb, ec, ed, ee, ef, eg, jf, eh, ei, jg, ej, jh, ek, el int32
	var em, en, eo, ep, eq, er, es, et, eu, ev, ji, ew, ex, ey, ez, eA int32
	var eB, eC, eD, eE, kT int32
	var kU, kV, kW, kX, kY, kZ, k0, k1, j, k2, k3, k4, k5, k6, k7, k8 int64
	var k9, la, lb, lc, ld, k, le, lf, lg, lh, li, lj, lk, ll, lm, ln int64
	var lo, lp, lq, lr, ls, n, lt, lu, lv, lw, lx, ly, lz, lA int64
	eF = l1 & 3
	switch eF {
	default:
	case 1:
		goto b
	case 2:
		goto c
	case 3:
		goto d
	}
a:
	l = (48-l1<<1)<<2 + 10317872
	eG = eF
e:
	ae--
	if ae < 0 {
		ae = base.StepsOut(m, ae)
	}
	switch eG {
	default:
	case 1:
		goto f
	case 2:
		goto g
	case 3:
		goto h
	}
	eH = *(*int32)(unsafe.Add(a, uint32(l0)+196))
	eI = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	eJ = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	eK = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	eL = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	eM = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	eN = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	eO = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	eP = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	eQ = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	eR = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	eS = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	eT = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	eU = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	eV = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	eW = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	eX = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	eY = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	eZ = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	e0 = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	e1 = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	e2 = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	e3 = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	e4 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e5 = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	e6 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	e7 = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	e8 = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	e9 = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	fa = e5 ^ e6 ^ e7 ^ e8 ^ e9
	fb = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	fc = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	fd = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	fe = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	ff = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	fg = fb ^ fc ^ fd ^ fe ^ ff
	o = fa ^ fg
	fh = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	af = 22
	al = base.I32_rotl(o^fh, af)
	fi = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	fj = *(*int32)(unsafe.Add(a, uint32(l0)))
	fk = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	fl = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	fm = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	fn = fi ^ fj ^ fk ^ fl ^ fm
	fo = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	fp = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	fq = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	fr = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	fs = fo ^ fp ^ fh ^ fq ^ fr
	f = 1
	p = fn ^ base.I32_rotl(fs, f)
	ft = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	am = base.I32_rotl(p^ft, af)
	b = -1
	fu = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	fv = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	fw = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	fx = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	fy = *(*int32)(unsafe.Add(a, uint32(l0)+192))
	fz = fu ^ fv ^ fw ^ fx ^ fy
	q = base.I32_rotl(fg, f) ^ fz
	an = fj ^ q
	fA = al&(am^b) ^ an
	*(*int32)(unsafe.Add(a, uint32(l0))) = fA
	kL = *(*int32)(unsafe.Add(a, uint32(l)))
	fB = e0 ^ (e1 ^ (e2 ^ (e3 ^ e4)))
	r = fa ^ base.I32_rotl(fB, f)
	ao = 7
	ap = base.I32_rotl(fy^r, ao)
	*(*int32)(unsafe.Add(a, uint32(l0)+192)) = ap ^ am&(an^b)
	s = fs ^ fz
	aq = base.I32_rotl(eZ^s, int32(11))
	*(*int32)(unsafe.Add(a, uint32(l0)+148)) = an&(ap^b) ^ aq
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = ap&(aq^b) ^ al
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = aq&(al^b) ^ am
	fC = eM ^ (eZ ^ (eN ^ (eO ^ eP)))
	fD = eQ ^ (eR ^ (eS ^ (ft ^ eT)))
	t = base.I32_rotl(fC, f) ^ fD
	fE = 21
	ar = base.I32_rotl(eW^t, fE)
	fF = eU ^ (eV ^ (eW ^ (eX ^ eY)))
	u = fB ^ fF
	as = base.I32_rotl(fb^u, af)
	fG = eH ^ (eI ^ (eJ ^ (eK ^ eL)))
	v = fD ^ fG
	at = e4 ^ v
	fH = ar&(as^b) ^ at
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = fH
	*(*int32)(unsafe.Add(a, uint32(l0))) = fA ^ kL
	kM = *(*int32)(unsafe.Add(a, uint32(l)+4))
	w = fC ^ fn
	au = base.I32_rotl(eH^w, ao)
	*(*int32)(unsafe.Add(a, uint32(l0)+196)) = au ^ as&(at^b)
	x = fF ^ base.I32_rotl(fG, f)
	av = 10
	aw = base.I32_rotl(e8^x, av)
	*(*int32)(unsafe.Add(a, uint32(l0)+144)) = aw ^ at&(au^b)
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = au&(aw^b) ^ ar
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = aw&(ar^b) ^ as
	ax = 31
	ay = base.I32_rotl(o^fr, ax)
	az = base.I32_rotl(u^fe, int32(23))
	aA = base.I32_rotl(e2^v, int32(2))
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = ay&(az^b) ^ aA
	aB = base.I32_rotl(r^fu, av)
	*(*int32)(unsafe.Add(a, uint32(l0)+132)) = aB ^ az&(aA^b)
	aC = 14
	aD = base.I32_rotl(e6^x, aC)
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = aA&(aB^b) ^ aD
	aE = base.I32_rotl(t^eU, int32(30))
	aF = base.I32_rotl(p^eR, af)
	aG = base.I32_rotl(fk^q, f)
	*(*int32)(unsafe.Add(a, uint32(l0)+176)) = aE&(aF^b) ^ aG
	aH = base.I32_rotl(w^eK, av)
	*(*int32)(unsafe.Add(a, uint32(l0)+128)) = aH ^ aF&(aG^b)
	aI = base.I32_rotl(eP^s, aC)
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = aG&(aH^b) ^ aI
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = aB&(aD^b) ^ ay
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = aD&(ay^b) ^ az
	fI = 13
	aJ = base.I32_rotl(eN^s, fI)
	fJ = 3
	aK = base.I32_rotl(t^eX, fJ)
	aL = base.I32_rotl(u^fc, f)
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = aJ&(aK^b) ^ aL
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = aE ^ aH&(aI^b)
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = aI&(aE^b) ^ aF
	aM = base.I32_rotl(e7^x, int32(12))
	aN = base.I32_rotl(o^fo, fJ)
	aO = p ^ eT
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = aM&(aN^b) ^ aO
	fK = 9
	aP = base.I32_rotl(fm^q, fK)
	*(*int32)(unsafe.Add(a, uint32(l0)+152)) = aK&(aL^b) ^ aP
	fL = 4
	aQ = base.I32_rotl(r^fx, fL)
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = aQ ^ aL&(aP^b)
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = aP&(aQ^b) ^ aJ
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aQ&(aJ^b) ^ aK
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = kM ^ fH
	aR = base.I32_rotl(e0^v, fK)
	*(*int32)(unsafe.Add(a, uint32(l0)+156)) = aN&(aO^b) ^ aR
	aS = base.I32_rotl(w^eI, fL)
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = aS ^ aO&(aR^b)
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = aR&(aS^b) ^ aM
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aN ^ aS&(aM^b)
	aT = base.I32_rotl(w^eL, aC)
	fM = 5
	aU = base.I32_rotl(p^eS, fM)
	fN = 18
	aV = base.I32_rotl(fi^q, fN)
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = aT ^ aU&(aV^b)
	fO = 8
	aW = base.I32_rotl(o^fq, fO)
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = aW&(aU^b) ^ aV
	aX = 28
	aY = base.I32_rotl(e9^x, aX)
	*(*int32)(unsafe.Add(a, uint32(l0)+140)) = aY&(aW^b) ^ aU
	fP = aW ^ aT&(aY^b)
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = fP
	fQ = aY ^ aV&(aT^b)
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = fQ
	aZ = base.I32_rotl(r^fv, fI)
	a0 = base.I32_rotl(u^fd, fM)
	a1 = base.I32_rotl(e3^v, fN)
	fR = aZ ^ a0&(a1^b)
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = fR
	a2 = base.I32_rotl(t^eV, ao)
	fS = a2&(a0^b) ^ a1
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = fS
	a3 = base.I32_rotl(eM^s, aX)
	fT = a3&(a2^b) ^ a0
	*(*int32)(unsafe.Add(a, uint32(l0)+136)) = fT
	fU = aZ&(a3^b) ^ a2
	*(*int32)(unsafe.Add(a, uint32(l0)+188)) = fU
	fV = a1&(aZ^b) ^ a3
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = fV
	a4 = base.I32_rotl(t^eY, ax)
	fW = 20
	a5 = base.I32_rotl(w^eJ, fW)
	a6 = base.I32_rotl(eO^s, aX)
	fX = a4 ^ a5&(a6^b)
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = fX
	a7 = base.I32_rotl(e1^v, fE)
	fY = a7&(a5^b) ^ a6
	*(*int32)(unsafe.Add(a, uint32(l0)+168)) = fY
	a8 = base.I32_rotl(fl^q, fW)
	a9 = base.I32_rotl(r^fw, int32(19))
	ba = base.I32_rotl(e5^x, int32(27))
	fZ = a8&(a9^b) ^ ba
	*(*int32)(unsafe.Add(a, uint32(l0)+172)) = fZ
	bb = base.I32_rotl(o^fp, ax)
	f0 = a9&(ba^b) ^ bb
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = f0
	bc = base.I32_rotl(p^eQ, f)
	f1 = a6&(a4^b) ^ bc
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = f1
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = a4&(bc^b) ^ a7
	f2 = a5 ^ bc&(a7^b)
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = f2
	bd = base.I32_rotl(u^ff, f)
	f3 = ba&(bb^b) ^ bd
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = f3
	f4 = bb&(bd^b) ^ a8
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = f4
	f5 = a9 ^ bd&(a8^b)
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = f5
	ag = l + fO
	be = f0
	bf = f4
	bg = fX
	bh = fR
	bi = f5
	bj = fT
	bk = fP
	bl = f2
	bm = f3
	bn = fY
	bo = fV
	bp = fS
	bq = fQ
	br = fZ
	bs = fU
	bt = f1
i:
	f6 = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	f7 = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	f8 = *(*int32)(unsafe.Add(a, uint32(l0)+196))
	f9 = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	ga = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	gb = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	gc = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	gd = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ge = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	gf = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	gg = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	gh = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	gi = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	gj = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	gk = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	gl = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	gm = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	gn = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	gp = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	gq = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	gr = gm ^ gn ^ gp ^ bk ^ gq
	gs = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	gt = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	gu = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	gv = gs ^ gt ^ gu ^ bp ^ br
	y = gr ^ gv
	gw = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	ah = 22
	bu = base.I32_rotl(y^gw, ah)
	gx = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	gy = *(*int32)(unsafe.Add(a, uint32(l0)))
	gz = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	gA = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	gB = gx ^ gy ^ gz ^ gA ^ bg
	gC = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	gD = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	gE = gC ^ gD ^ gw ^ bj ^ bi
	g = 1
	z = gB ^ base.I32_rotl(gE, g)
	gF = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	bv = base.I32_rotl(z^gF, ah)
	c = -1
	gG = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	gH = *(*int32)(unsafe.Add(a, uint32(l0)+192))
	gI = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	gJ = gG ^ gH ^ gI ^ bq ^ bt
	A = base.I32_rotl(gv, g) ^ gJ
	bw = gy ^ A
	gK = bu&(bv^c) ^ bw
	*(*int32)(unsafe.Add(a, uint32(l0))) = gK
	kN = *(*int32)(unsafe.Add(a, uint32(ag)))
	B = gE ^ gJ
	bx = base.I32_rotl(bs^B, int32(11))
	*(*int32)(unsafe.Add(a, uint32(l0)+132)) = bx&(bu^c) ^ bv
	gL = gj ^ (gk ^ gl) ^ bh ^ be
	C = gr ^ base.I32_rotl(gL, g)
	by = 7
	bz = base.I32_rotl(C^bt, by)
	*(*int32)(unsafe.Add(a, uint32(l0)+188)) = bw&(bz^c) ^ bx
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = bz&(bx^c) ^ bu
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = bz ^ bv&(bw^c)
	gM = f9 ^ (ga ^ gb) ^ bs ^ bf
	gN = gc ^ (gd ^ (gF ^ ge)) ^ bn
	D = base.I32_rotl(gM, g) ^ gN
	gO = 21
	bA = base.I32_rotl(gg^D, gO)
	gP = gf ^ (gg ^ (gh ^ gi)) ^ bl
	E = gL ^ gP
	bB = base.I32_rotl(gs^E, ah)
	gQ = f6 ^ (f7 ^ f8) ^ bo ^ bm
	F = gN ^ gQ
	bC = gl ^ F
	gR = bA&(bB^c) ^ bC
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = gR
	*(*int32)(unsafe.Add(a, uint32(l0))) = gK ^ kN
	kO = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	G = gP ^ base.I32_rotl(gQ, g)
	bD = 10
	bE = base.I32_rotl(bk^G, bD)
	*(*int32)(unsafe.Add(a, uint32(l0)+128)) = bE&(bA^c) ^ bB
	H = gM ^ gB
	bF = base.I32_rotl(H^bm, by)
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = bE ^ bC&(bF^c)
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = bF&(bE^c) ^ bA
	bG = base.I32_rotl(gj^F, int32(2))
	bH = base.I32_rotl(C^gG, bD)
	bI = 14
	bJ = base.I32_rotl(gn^G, bI)
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = bG&(bH^c) ^ bJ
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = bF ^ bB&(bC^c)
	bK = base.I32_rotl(E^bp, int32(23))
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = bH ^ bK&(bG^c)
	bL = 31
	bM = base.I32_rotl(y^bi, bL)
	*(*int32)(unsafe.Add(a, uint32(l0)+148)) = bJ&(bM^c) ^ bK
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = bM&(bK^c) ^ bG
	bN = base.I32_rotl(gz^A, g)
	bO = base.I32_rotl(H^f7, bD)
	bP = base.I32_rotl(gb^B, bI)
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = bN&(bO^c) ^ bP
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = bH&(bJ^c) ^ bM
	bQ = base.I32_rotl(z^gc, ah)
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = bO ^ bQ&(bN^c)
	bR = base.I32_rotl(D^bl, int32(30))
	*(*int32)(unsafe.Add(a, uint32(l0)+144)) = bP&(bR^c) ^ bQ
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = bR&(bQ^c) ^ bN
	gS = 13
	bS = base.I32_rotl(f9^B, gS)
	gT = 3
	bT = base.I32_rotl(D^gh, gT)
	bU = base.I32_rotl(E^gt, g)
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = bS&(bT^c) ^ bU
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = bR ^ bO&(bP^c)
	gU = 9
	bV = base.I32_rotl(bg^A, gU)
	gV = 4
	bW = base.I32_rotl(C^bq, gV)
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = bV&(bW^c) ^ bS
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = bW&(bS^c) ^ bT
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = bW ^ bU&(bV^c)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = kO ^ gR
	bX = base.I32_rotl(gp^G, int32(12))
	bY = base.I32_rotl(y^gC, gT)
	bZ = z ^ ge
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = bX&(bY^c) ^ bZ
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = bT&(bU^c) ^ bV
	b0 = base.I32_rotl(H^bo, gV)
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = bY ^ b0&(bX^c)
	b1 = base.I32_rotl(be^F, gU)
	*(*int32)(unsafe.Add(a, uint32(l0)+176)) = b1&(b0^c) ^ bX
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = b0 ^ bZ&(b1^c)
	b2 = base.I32_rotl(H^f8, bI)
	gW = 5
	b3 = base.I32_rotl(z^gd, gW)
	gX = 18
	b4 = base.I32_rotl(gx^A, gX)
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = b2 ^ b3&(b4^c)
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = bY&(bZ^c) ^ b1
	gY = 8
	b5 = base.I32_rotl(y^bj, gY)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b5&(b3^c) ^ b4
	b6 = 28
	b7 = base.I32_rotl(gq^G, b6)
	*(*int32)(unsafe.Add(a, uint32(l0)+136)) = b7&(b5^c) ^ b3
	gZ = b5 ^ b2&(b7^c)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = gZ
	g0 = b7 ^ b4&(b2^c)
	*(*int32)(unsafe.Add(a, uint32(l0)+196)) = g0
	b8 = base.I32_rotl(bf^B, b6)
	b9 = base.I32_rotl(D^gf, by)
	ca = base.I32_rotl(E^gu, gW)
	g1 = b8&(b9^c) ^ ca
	*(*int32)(unsafe.Add(a, uint32(l0)+140)) = g1
	cb = base.I32_rotl(C^gH, gS)
	cc = base.I32_rotl(gk^F, gX)
	g2 = cb ^ ca&(cc^c)
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = g2
	g3 = b9&(ca^c) ^ cc
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = g3
	g4 = cb&(b8^c) ^ b9
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = g4
	g5 = cc&(cb^c) ^ b8
	*(*int32)(unsafe.Add(a, uint32(l0)+192)) = g5
	cd = base.I32_rotl(D^gi, bL)
	g6 = 20
	ce = base.I32_rotl(H^f6, g6)
	cf = base.I32_rotl(ga^B, b6)
	g7 = cd ^ ce&(cf^c)
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = g7
	cg = base.I32_rotl(bh^F, gO)
	g8 = cg&(ce^c) ^ cf
	*(*int32)(unsafe.Add(a, uint32(l0)+168)) = g8
	ch = base.I32_rotl(z^bn, g)
	g9 = ce ^ ch&(cg^c)
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = g9
	ha = cf&(cd^c) ^ ch
	*(*int32)(unsafe.Add(a, uint32(l0)+156)) = ha
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = cd&(ch^c) ^ cg
	ci = base.I32_rotl(gA^A, g6)
	cj = base.I32_rotl(C^gI, int32(19))
	ck = base.I32_rotl(gm^G, int32(27))
	hb = ci&(cj^c) ^ ck
	*(*int32)(unsafe.Add(a, uint32(l0)+172)) = hb
	cl = base.I32_rotl(y^gD, bL)
	hc = cj&(ck^c) ^ cl
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = hc
	cm = base.I32_rotl(E^br, g)
	hd = cj ^ cm&(ci^c)
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = hd
	he = ck&(cl^c) ^ cm
	*(*int32)(unsafe.Add(a, uint32(l0)+152)) = he
	hf = cl&(cm^c) ^ ci
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = hf
	ai = ag + gY
	cn = gZ
	co = hf
	cp = g4
	cq = hc
	cr = g7
	cs = hd
	ct = he
	cu = g1
	cv = g2
	cw = g9
	cx = g8
	cy = g5
	cz = g3
	cA = g0
	cB = hb
	cC = ha
j:
	hg = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	hh = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	hi = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	hj = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	hk = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	hl = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	hm = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	hn = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	ho = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	hp = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	hq = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	hr = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	hs = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	ht = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	hu = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	hv = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	hw = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	hx = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	hy = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	hz = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	hA = hw ^ hx ^ hy ^ cn ^ hz
	hB = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	hC = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	hD = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	hE = hB ^ hC ^ hD ^ cz ^ cB
	I = hA ^ hE
	hF = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	aj = 22
	cD = base.I32_rotl(I^hF, aj)
	hG = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	hH = *(*int32)(unsafe.Add(a, uint32(l0)))
	hI = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	hJ = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	hK = hG ^ hH ^ hI ^ hJ ^ cr
	hL = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	hM = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	hN = hL ^ hM ^ hF ^ cu ^ cs
	h = 1
	J = hK ^ base.I32_rotl(hN, h)
	hO = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	cE = base.I32_rotl(J^hO, aj)
	d = -1
	hP = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	hQ = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	hR = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	hS = hP ^ hQ ^ hR ^ cA ^ cC
	K = base.I32_rotl(hE, h) ^ hS
	cF = hH ^ K
	hT = cD&(cE^d) ^ cF
	*(*int32)(unsafe.Add(a, uint32(l0))) = hT
	kP = *(*int32)(unsafe.Add(a, uint32(ai)))
	hU = ht ^ (hu ^ hv) ^ cv ^ cq
	L = hA ^ base.I32_rotl(hU, h)
	cG = 7
	cH = base.I32_rotl(L^cC, cG)
	N = hN ^ hS
	cI = base.I32_rotl(cp^N, int32(11))
	*(*int32)(unsafe.Add(a, uint32(l0)+176)) = cH&(cI^d) ^ cD
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = cI&(cD^d) ^ cE
	*(*int32)(unsafe.Add(a, uint32(l0)+156)) = cH ^ cE&(cF^d)
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = cF&(cH^d) ^ cI
	hV = hj ^ (hk ^ hl) ^ cp ^ co
	hW = hm ^ (hn ^ (hO ^ ho)) ^ cx
	O = base.I32_rotl(hV, h) ^ hW
	hX = 21
	cJ = base.I32_rotl(hq^O, hX)
	hY = hp ^ (hq ^ (hr ^ hs)) ^ cw
	P = hU ^ hY
	cK = base.I32_rotl(hB^P, aj)
	hZ = hg ^ (hh ^ hi) ^ cy ^ ct
	Q = hW ^ hZ
	cL = hv ^ Q
	h0 = cJ&(cK^d) ^ cL
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = h0
	*(*int32)(unsafe.Add(a, uint32(l0))) = hT ^ kP
	kQ = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	R = hV ^ hK
	cM = base.I32_rotl(R^ct, cG)
	S = hY ^ base.I32_rotl(hZ, h)
	cN = 10
	cO = base.I32_rotl(cn^S, cN)
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = cM&(cO^d) ^ cJ
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = cO&(cJ^d) ^ cK
	*(*int32)(unsafe.Add(a, uint32(l0)+152)) = cM ^ cK&(cL^d)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = cO ^ cL&(cM^d)
	cP = base.I32_rotl(ht^Q, int32(2))
	cQ = base.I32_rotl(L^hP, cN)
	cR = 14
	cS = base.I32_rotl(hx^S, cR)
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = cP&(cQ^d) ^ cS
	cT = 31
	cU = base.I32_rotl(I^cs, cT)
	cV = base.I32_rotl(P^cz, int32(23))
	*(*int32)(unsafe.Add(a, uint32(l0)+188)) = cS&(cU^d) ^ cV
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = cU&(cV^d) ^ cP
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = cQ ^ cV&(cP^d)
	cW = base.I32_rotl(hI^K, h)
	cX = base.I32_rotl(R^hh, cN)
	cY = base.I32_rotl(hl^N, cR)
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = cW&(cX^d) ^ cY
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = cQ&(cS^d) ^ cU
	cZ = base.I32_rotl(O^cw, int32(30))
	c0 = base.I32_rotl(J^hm, aj)
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = cY&(cZ^d) ^ c0
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = cZ&(c0^d) ^ cW
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = cX ^ c0&(cW^d)
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = cZ ^ cX&(cY^d)
	h1 = 4
	c1 = base.I32_rotl(L^cA, h1)
	h2 = 13
	c2 = base.I32_rotl(hj^N, h2)
	h3 = 3
	c3 = base.I32_rotl(O^hr, h3)
	*(*int32)(unsafe.Add(a, uint32(l0)+128)) = c1&(c2^d) ^ c3
	c4 = base.I32_rotl(P^hC, h)
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = c2&(c3^d) ^ c4
	h4 = 9
	c5 = base.I32_rotl(cr^K, h4)
	*(*int32)(unsafe.Add(a, uint32(l0)+196)) = c3&(c4^d) ^ c5
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = c1 ^ c4&(c5^d)
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = c5&(c1^d) ^ c2
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = kQ ^ h0
	c6 = base.I32_rotl(I^hL, h3)
	c7 = base.I32_rotl(R^cy, h1)
	c8 = base.I32_rotl(hy^S, int32(12))
	*(*int32)(unsafe.Add(a, uint32(l0)+132)) = c6 ^ c7&(c8^d)
	c9 = J ^ ho
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = c8&(c6^d) ^ c9
	da = base.I32_rotl(cq^Q, h4)
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = da&(c7^d) ^ c8
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = c7 ^ c9&(da^d)
	*(*int32)(unsafe.Add(a, uint32(l0)+192)) = c6&(c9^d) ^ da
	db = base.I32_rotl(R^hi, cR)
	h5 = 5
	dc = base.I32_rotl(J^hn, h5)
	h6 = 18
	dd = base.I32_rotl(hG^K, h6)
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = db ^ dc&(dd^d)
	de = 28
	df = base.I32_rotl(hz^S, de)
	h7 = 8
	dg = base.I32_rotl(I^cu, h7)
	*(*int32)(unsafe.Add(a, uint32(l0)+140)) = df&(dg^d) ^ dc
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = dg&(dc^d) ^ dd
	h8 = dg ^ db&(df^d)
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = h8
	h9 = df ^ dd&(db^d)
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = h9
	dh = base.I32_rotl(L^hQ, h2)
	di = base.I32_rotl(P^hD, h5)
	dj = base.I32_rotl(hu^Q, h6)
	ia = dh ^ di&(dj^d)
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = ia
	dk = base.I32_rotl(O^hp, cG)
	ib = dk&(di^d) ^ dj
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = ib
	dl = base.I32_rotl(co^N, de)
	ic = dl&(dk^d) ^ di
	*(*int32)(unsafe.Add(a, uint32(l0)+136)) = ic
	id = dh&(dl^d) ^ dk
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = id
	ie = dj&(dh^d) ^ dl
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = ie
	dm = base.I32_rotl(O^hs, cT)
	ig = 20
	dn = base.I32_rotl(R^hg, ig)
	do = base.I32_rotl(hk^N, de)
	ih = dm ^ dn&(do^d)
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = ih
	dp = base.I32_rotl(cv^Q, hX)
	ii = dp&(dn^d) ^ do
	*(*int32)(unsafe.Add(a, uint32(l0)+168)) = ii
	dq = base.I32_rotl(J^cx, h)
	ij = dn ^ dq&(dp^d)
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = ij
	*(*int32)(unsafe.Add(a, uint32(l0)+144)) = dm&(dq^d) ^ dp
	dr = base.I32_rotl(hJ^K, ig)
	ds = base.I32_rotl(L^hR, int32(19))
	dt = base.I32_rotl(hw^S, int32(27))
	ik = dr&(ds^d) ^ dt
	*(*int32)(unsafe.Add(a, uint32(l0)+172)) = ik
	du = base.I32_rotl(I^hM, cT)
	il = ds&(dt^d) ^ du
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = il
	im = do&(dm^d) ^ dq
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = im
	dv = base.I32_rotl(P^cB, h)
	in = du&(dv^d) ^ dr
	*(*int32)(unsafe.Add(a, uint32(l0)+148)) = in
	io = ds ^ dv&(dr^d)
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = io
	ip = dt&(du^d) ^ dv
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = ip
	T = ai + h7
	dw = h8
	dx = in
	dy = id
	dz = il
	dA = ia
	dB = ih
	dC = io
	dD = ic
	dE = ij
	dF = ii
	dG = ip
	dH = ie
	dI = ik
	dJ = ib
	dK = im
	dL = h9
k:
	iq = *(*int32)(unsafe.Add(a, uint32(l0)+192))
	ir = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	is = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	it = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	iu = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	iv = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	iw = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	ix = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	iy = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	iz = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	iA = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	iB = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	iC = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	iD = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	iE = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	iF = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	iG = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	iH = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	iI = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	iJ = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	iK = iG ^ iH ^ iI ^ dw ^ iJ
	iL = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	iM = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	iN = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	iO = iL ^ iM ^ iN ^ dJ ^ dI
	U = iK ^ iO
	iP = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ak = 22
	dM = base.I32_rotl(U^iP, ak)
	iQ = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	iR = *(*int32)(unsafe.Add(a, uint32(l0)))
	iS = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	iT = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	iU = iQ ^ iR ^ iS ^ iT ^ dB
	iV = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	iW = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	iX = iV ^ iW ^ iP ^ dD ^ dC
	i = 1
	V = iU ^ base.I32_rotl(iX, i)
	iY = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	dN = base.I32_rotl(V^iY, ak)
	e = -1
	iZ = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	i0 = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	i1 = *(*int32)(unsafe.Add(a, uint32(l0)+196))
	i2 = iZ ^ i0 ^ i1 ^ dL ^ dK
	W = base.I32_rotl(iO, i) ^ i2
	dO = iR ^ W
	i3 = dM&(dN^e) ^ dO
	*(*int32)(unsafe.Add(a, uint32(l0))) = i3
	kR = *(*int32)(unsafe.Add(a, uint32(T)))
	i4 = iD ^ (iE ^ iF) ^ dA ^ dz
	X = iK ^ base.I32_rotl(i4, i)
	dP = 7
	dQ = base.I32_rotl(X^dK, dP)
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = dQ ^ dN&(dO^e)
	Y = iX ^ i2
	dR = base.I32_rotl(dy^Y, int32(11))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = dO&(dQ^e) ^ dR
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = dQ&(dR^e) ^ dM
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = dR&(dM^e) ^ dN
	i5 = it ^ (iu ^ iv) ^ dy ^ dx
	i6 = iw ^ (ix ^ (iY ^ iy)) ^ dF
	Z = base.I32_rotl(i5, i) ^ i6
	i7 = 21
	dS = base.I32_rotl(iA^Z, i7)
	i8 = iz ^ (iA ^ (iB ^ iC)) ^ dE
	aa = i4 ^ i8
	dT = base.I32_rotl(iL^aa, ak)
	i9 = iq ^ (ir ^ is) ^ dH ^ dG
	ab = i6 ^ i9
	dU = iF ^ ab
	ja = dS&(dT^e) ^ dU
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ja
	*(*int32)(unsafe.Add(a, uint32(l0))) = i3 ^ kR
	kS = *(*int32)(unsafe.Add(a, uint32(T)+4))
	dV = 10
	dW = base.I32_rotl(X^iZ, dV)
	ac = i8 ^ base.I32_rotl(i9, i)
	dX = 14
	dY = base.I32_rotl(iH^ac, dX)
	dZ = 31
	d0 = base.I32_rotl(U^dC, dZ)
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = dW&(dY^e) ^ d0
	d1 = base.I32_rotl(aa^dJ, int32(23))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = dY&(d0^e) ^ d1
	d2 = base.I32_rotl(iD^ab, int32(2))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = d0&(d1^e) ^ d2
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = dW ^ d1&(d2^e)
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = d2&(dW^e) ^ dY
	ad = i5 ^ iU
	d3 = base.I32_rotl(ad^dG, dP)
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = d3 ^ dT&(dU^e)
	d4 = base.I32_rotl(dw^ac, dV)
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = d4 ^ dU&(d3^e)
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = d3&(d4^e) ^ dS
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d4&(dS^e) ^ dT
	jb = 3
	d5 = base.I32_rotl(Z^iB, jb)
	d6 = base.I32_rotl(aa^iM, i)
	jc = 9
	d7 = base.I32_rotl(dB^W, jc)
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = d5&(d6^e) ^ d7
	jd = 4
	d8 = base.I32_rotl(X^dL, jd)
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = d8 ^ d6&(d7^e)
	je = 13
	d9 = base.I32_rotl(it^Y, je)
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = d7&(d8^e) ^ d9
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = d8&(d9^e) ^ d5
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = d9&(d5^e) ^ d6
	ea = base.I32_rotl(Z^dE, int32(30))
	eb = base.I32_rotl(ad^ir, dV)
	ec = base.I32_rotl(iv^Y, dX)
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = ea ^ eb&(ec^e)
	ed = base.I32_rotl(V^iw, ak)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = ec&(ea^e) ^ ed
	ee = base.I32_rotl(iS^W, i)
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = ea&(ed^e) ^ ee
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = eb ^ ed&(ee^e)
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = ee&(eb^e) ^ ec
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = kS ^ ja
	ef = 28
	eg = base.I32_rotl(iJ^ac, ef)
	jf = 18
	eh = base.I32_rotl(iQ^W, jf)
	ei = base.I32_rotl(ad^is, dX)
	*(*int32)(unsafe.Add(a, uint32(l0)+152)) = eg ^ eh&(ei^e)
	jg = 8
	ej = base.I32_rotl(U^dD, jg)
	*(*int32)(unsafe.Add(a, uint32(l0)+144)) = ej ^ ei&(eg^e)
	jh = 5
	ek = base.I32_rotl(V^ix, jh)
	*(*int32)(unsafe.Add(a, uint32(l0)+136)) = eg&(ej^e) ^ ek
	*(*int32)(unsafe.Add(a, uint32(l0)+128)) = ej&(ek^e) ^ eh
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = ei ^ ek&(eh^e)
	el = base.I32_rotl(U^iV, jb)
	em = V ^ iy
	en = base.I32_rotl(dz^ab, jc)
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = el&(em^e) ^ en
	eo = base.I32_rotl(ad^dH, jd)
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = eo ^ em&(en^e)
	ep = base.I32_rotl(iI^ac, int32(12))
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = en&(eo^e) ^ ep
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = el ^ eo&(ep^e)
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = ep&(el^e) ^ em
	eq = base.I32_rotl(X^i0, je)
	er = base.I32_rotl(aa^iN, jh)
	es = base.I32_rotl(iE^ab, jf)
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = eq ^ er&(es^e)
	et = base.I32_rotl(Z^iz, dP)
	*(*int32)(unsafe.Add(a, uint32(l0)+132)) = et&(er^e) ^ es
	eu = base.I32_rotl(dx^Y, ef)
	*(*int32)(unsafe.Add(a, uint32(l0)+140)) = eu&(et^e) ^ er
	*(*int32)(unsafe.Add(a, uint32(l0)+148)) = eq&(eu^e) ^ et
	*(*int32)(unsafe.Add(a, uint32(l0)+156)) = es&(eq^e) ^ eu
	ev = base.I32_rotl(Z^iC, dZ)
	ji = 20
	ew = base.I32_rotl(ad^iq, ji)
	ex = base.I32_rotl(iu^Y, ef)
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = ev ^ ew&(ex^e)
	ey = base.I32_rotl(dA^ab, i7)
	*(*int32)(unsafe.Add(a, uint32(l0)+168)) = ey&(ew^e) ^ ex
	ez = base.I32_rotl(V^dF, i)
	*(*int32)(unsafe.Add(a, uint32(l0)+176)) = ew ^ ez&(ey^e)
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = ev&(ez^e) ^ ey
	*(*int32)(unsafe.Add(a, uint32(l0)+192)) = ex&(ev^e) ^ ez
	eA = base.I32_rotl(iG^ac, int32(27))
	eB = base.I32_rotl(U^iW, dZ)
	eC = base.I32_rotl(aa^dI, i)
	*(*int32)(unsafe.Add(a, uint32(l0)+196)) = eA&(eB^e) ^ eC
	eD = base.I32_rotl(iT^W, ji)
	*(*int32)(unsafe.Add(a, uint32(l0)+188)) = eB&(eC^e) ^ eD
	eE = base.I32_rotl(X^i1, int32(19))
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = eE ^ eC&(eD^e)
	*(*int32)(unsafe.Add(a, uint32(l0)+172)) = eD&(eE^e) ^ eA
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = eE&(eA^e) ^ eB
	kT = *(*int32)(unsafe.Add(a, uint32(T)+8))
	if kT != 255 {
		l = T + jg
		eG = 0
		goto e
	}
	m.StepsLeft = ae
	return
d:
	lk = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	ll = *(*int64)(unsafe.Add(a, uint32(l0)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = ll
	lm = *(*int64)(unsafe.Add(a, uint32(l0)+160))
	ln = *(*int64)(unsafe.Add(a, uint32(l0)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+160)) = ln
	lo = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	lp = *(*int64)(unsafe.Add(a, uint32(l0)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = lp
	lq = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	lr = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = lr
	jP = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	jQ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ls = *(*int64)(unsafe.Add(a, uint32(l0)+176))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ls
	n = 32
	*(*int64)(unsafe.Add(a, uint32(l0)+120)) = base.I64_rotl(lm, n)
	*(*int64)(unsafe.Add(a, uint32(l0)+80)) = base.I64_rotl(lk, n)
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = base.I64_rotl(lo, n)
	*(*int64)(unsafe.Add(a, uint32(l0)+128)) = base.I64_rotl(lq, n)
	jR = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	jS = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = jS
	*(*int32)(unsafe.Add(a, uint32(l0)+176)) = jR
	lt = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = jQ
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = lt
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = jP
	lu = *(*int64)(unsafe.Add(a, uint32(l0)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+136)) = base.I64_rotl(lu, n)
	jT = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	jU = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	lv = *(*int64)(unsafe.Add(a, uint32(l0)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = lv
	jV = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	jW = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = jW
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = jV
	lw = *(*int64)(unsafe.Add(a, uint32(l0)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+184)) = lw
	*(*int32)(unsafe.Add(a, uint32(l0)+148)) = jU
	*(*int32)(unsafe.Add(a, uint32(l0)+144)) = jT
	lx = *(*int64)(unsafe.Add(a, uint32(l0)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+104)) = base.I64_rotl(lx, n)
	ly = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	jX = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	jY = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = jY
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = jX
	lz = *(*int64)(unsafe.Add(a, uint32(l0)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+152)) = lz
	lA = *(*int64)(unsafe.Add(a, uint32(l0)+192))
	*(*int64)(unsafe.Add(a, uint32(l0)+192)) = ly
	*(*int64)(unsafe.Add(a, uint32(l0)+112)) = base.I64_rotl(lA, n)
	goto a
c:
	lc = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	ld = *(*int64)(unsafe.Add(a, uint32(l0)+160))
	k = 32
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = base.I64_rotl(ld, k)
	*(*int64)(unsafe.Add(a, uint32(l0)+160)) = base.I64_rotl(lc, k)
	le = *(*int64)(unsafe.Add(a, uint32(l0)+120))
	lf = *(*int64)(unsafe.Add(a, uint32(l0)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+120)) = base.I64_rotl(lf, k)
	*(*int64)(unsafe.Add(a, uint32(l0)+80)) = base.I64_rotl(le, k)
	lg = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	lh = *(*int64)(unsafe.Add(a, uint32(l0)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = base.I64_rotl(lh, k)
	*(*int64)(unsafe.Add(a, uint32(l0)+128)) = base.I64_rotl(lg, k)
	li = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	lj = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = base.I64_rotl(lj, k)
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = base.I64_rotl(li, k)
	jr = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	js = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	jt = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ju = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = ju
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = jt
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = js
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = jr
	jv = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	jw = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	jx = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	jy = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = jy
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = jx
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = jw
	*(*int32)(unsafe.Add(a, uint32(l0)+176)) = jv
	jz = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	jA = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	jB = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	jC = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = jC
	*(*int32)(unsafe.Add(a, uint32(l0)+188)) = jB
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = jA
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = jz
	jD = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	jE = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	jF = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	jG = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = jG
	*(*int32)(unsafe.Add(a, uint32(l0)+148)) = jF
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = jE
	*(*int32)(unsafe.Add(a, uint32(l0)+144)) = jD
	jH = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	jI = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	jJ = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	jK = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = jK
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = jJ
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = jI
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = jH
	jL = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	jM = *(*int32)(unsafe.Add(a, uint32(l0)+196))
	jN = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	jO = *(*int32)(unsafe.Add(a, uint32(l0)+192))
	*(*int32)(unsafe.Add(a, uint32(l0)+156)) = jO
	*(*int32)(unsafe.Add(a, uint32(l0)+196)) = jN
	*(*int32)(unsafe.Add(a, uint32(l0)+152)) = jM
	*(*int32)(unsafe.Add(a, uint32(l0)+192)) = jL
	goto a
b:
	kU = *(*int64)(unsafe.Add(a, uint32(l0)+80))
	kV = *(*int64)(unsafe.Add(a, uint32(l0)+160))
	*(*int64)(unsafe.Add(a, uint32(l0)+80)) = kV
	kW = *(*int64)(unsafe.Add(a, uint32(l0)+120))
	kX = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+120)) = kX
	kY = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	kZ = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = kZ
	k0 = *(*int64)(unsafe.Add(a, uint32(l0)+128))
	k1 = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+128)) = k1
	j = 32
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = base.I64_rotl(kU, j)
	*(*int64)(unsafe.Add(a, uint32(l0)+160)) = base.I64_rotl(kW, j)
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = base.I64_rotl(k0, j)
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = base.I64_rotl(kY, j)
	k2 = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	jj = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	jk = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = jk
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = jj
	k3 = *(*int64)(unsafe.Add(a, uint32(l0)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = k3
	k4 = *(*int64)(unsafe.Add(a, uint32(l0)+176))
	*(*int64)(unsafe.Add(a, uint32(l0)+176)) = k2
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = base.I64_rotl(k4, j)
	k5 = *(*int64)(unsafe.Add(a, uint32(l0)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+136)) = base.I64_rotl(k5, j)
	k6 = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	jl = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	jm = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = jm
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = jl
	k7 = *(*int64)(unsafe.Add(a, uint32(l0)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+144)) = k7
	k8 = *(*int64)(unsafe.Add(a, uint32(l0)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+64)) = k6
	*(*int64)(unsafe.Add(a, uint32(l0)+184)) = base.I64_rotl(k8, j)
	k9 = *(*int64)(unsafe.Add(a, uint32(l0)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+104)) = base.I64_rotl(k9, j)
	jn = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	jo = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	la = *(*int64)(unsafe.Add(a, uint32(l0)+192))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = la
	jp = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	jq = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+196)) = jq
	*(*int32)(unsafe.Add(a, uint32(l0)+192)) = jp
	lb = *(*int64)(unsafe.Add(a, uint32(l0)+152))
	*(*int32)(unsafe.Add(a, uint32(l0)+156)) = jo
	*(*int64)(unsafe.Add(a, uint32(l0)+112)) = lb
	*(*int32)(unsafe.Add(a, uint32(l0)+152)) = jn
	goto a
h:
	kv = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	kw = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	kx = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	ky = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	kz = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	kA = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	kB = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	kC = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	kD = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	kE = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	kF = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	kG = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	kH = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	kI = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	kJ = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	kK = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	ag = l
	be = ky
	bf = kw
	bg = kA
	bh = kz
	bi = kB
	bj = kC
	bk = kv
	bl = kD
	bm = kF
	bn = kE
	bo = kG
	bp = kI
	bq = kK
	br = kH
	bs = kx
	bt = kJ
	goto i
g:
	kf = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	kg = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	kh = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	ki = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	kj = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	kk = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	kl = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	km = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	kn = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	ko = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	kp = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	kq = *(*int32)(unsafe.Add(a, uint32(l0)+192))
	kr = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	ks = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	kt = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	ku = *(*int32)(unsafe.Add(a, uint32(l0)+196))
	ai = l
	cn = kf
	co = kg
	cp = kh
	cq = ki
	cr = kk
	cs = kl
	ct = kp
	cu = km
	cv = kj
	cw = kn
	cx = ko
	cy = kq
	cz = ks
	cA = ku
	cB = kr
	cC = kt
	goto j
f:
	jZ = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	j0 = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	j1 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	j2 = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	j3 = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	j4 = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	j5 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	j6 = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	j7 = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	j8 = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	j9 = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	ka = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	kb = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	kc = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	kd = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	ke = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	T = l
	dw = jZ
	dx = j0
	dy = j1
	dz = j2
	dA = j3
	dB = j4
	dC = j5
	dD = j6
	dE = j7
	dF = j8
	dG = j9
	dH = ka
	dI = kb
	dJ = kc
	dK = kd
	dL = ke
	goto k
}
func Fn6440(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bG, bH, c, bI, bJ, bK, bL, S, bM, bN, bO, bP, bQ, bR, bS, J int32
	var bT, bU, bV, bW, bX, bY, T, h, bZ, b0, b1, b2, i, b3, b4, b5 int32
	var U, b6, V, b7, W, b8, j, b9, ca, cb, X, cc, Y, cd, ce, k int32
	var cf, cg, ch, Z, ci, aa, cj, ck, l, cl, cm, cn, ab, co, ac, cp int32
	var K, ad, ae, af, cq, cr, cs, ct, ag, I, cu, cv, cw, cx, cy, cz int32
	var L, cA, cB, cC, cD, cE, cF, N, cG, cH, cI, cJ, cK, cL, cM, cN int32
	var O, cO, cP, cQ, cR, cS, cT, P, cU, cV, cW, cX, cY, cZ, c0, c1 int32
	var ah, c2, c3, c4, c5, c6, c7, ai, c8, c9, da, db, dc, dd, de, df int32
	var aj, dg, dh, di, dj, dk, dl, dm, dn, do, f, dp, dq, ak, dr, n int32
	var ds, dt, du, al, dv, am, dw, dx, o, dy, dz, dA, an, dB, ao, dC int32
	var dD, p, dE, dF, dG, ap, dH, aq, dI, ar, dJ, q, dK, dL, dM, as int32
	var dN, at, dO, dP, r, dQ, dR, dS, au, dT, av, dU, dV, s, dW, dX int32
	var dY, aw, dZ, ax, d0, d1, d2, d3, d4, d5, Q, d6, d7, d8, d9, ea int32
	var eb, ec, ed, ay, ee, ef, eg, eh, ei, ej, ek, az, el, em, en, eo int32
	var ep, eq, er, aA, es, et, eu, ev, ew, ex, d, ey, aB, ez, t, eA int32
	var eB, eC, aC, eD, aD, eE, eF, u, eG, eH, eI, aE, eJ, aF, eK, eL int32
	var eM, v, eN, eO, eP, aG, eQ, aH, eR, aI, eS, w, eT, eU, eV, aJ int32
	var eW, aK, eX, eY, x, eZ, e0, e1, aL, e2, aM, e3, e4, y, e5, e6 int32
	var e7, aN, e8, aO, e9, aP, fa, z, fb, fc, fd, aQ, fe, aR, ff, e int32
	var fg, aS, fh, fi, fj, aT, fk, aU, fl, fm, fn, fo, fp, fq, R, fr int32
	var fs, ft, fu, fv, fw, fx, aV, aW, fy, fz, fA, fB, fC, fD, fE, g int32
	var fF, aX, fG, A, fH, fI, fJ, aY, fK, aZ, fL, fM, B, fN, fO, fP int32
	var a0, fQ, a1, fR, fS, fT, C, fU, fV, fW, a2, fX, a3, fY, a4, fZ int32
	var D, f0, f1, f2, a5, f3, a6, f4, f5, E, f6, f7, f8, a7, f9, a8 int32
	var ga, gb, F, gc, gd, ge, a9, gf, ba, gg, bb, gh, G, gi, gj, gk int32
	var bc, gl, bd, gm, gn, H, gp, gq, gr, be, gs, bf, gt, gu int32
	var bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv int64
	var bw, gv, bx, by, bz, bA, bB, bC, bD, bE, bF int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = b4, ca, cg, cm, dt, dz, dF, dL, dR, dX, eB, eH, eO, eU, e0, e6
	_, _, _, _, _, _, _, _, _, _ = fc, fi, fI, fO, fV, f1, f7, gd, gj, gq
	bG = 0
	bH = m.G0
	c = bH - 896
	m.G0 = c
	bI = *(*int32)(unsafe.Add(a, _consts[78]))
	base.MemoryFill(m, c+568, bG, int32(328))
	bJ = *(*int32)(unsafe.Add(a, _consts[79]))
	m.StepsLeft = b - 1
	bK = m.T0[bJ].(func(*base.Module, int32, int32, int32) int32)(m, 8438082, 17, 1)
	a = m.M
	b = m.StepsLeft
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+884)) = 10391632
	*(*int32)(unsafe.Add(a, uint32(c)+804)) = 10147600
	*(*int32)(unsafe.Add(a, uint32(c)+572)) = bK
	m.StepsLeft = b - 1
	S = Fn3530(m, c+568)
	a = m.M
	b = m.StepsLeft
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+368)) = bI
	m.StepsLeft = b - 1
	Fn3528(m, S, 1, c+368)
	a = m.M
	b = m.StepsLeft
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	bO = 0
	*(*int32)(unsafe.Add(a, _consts[80])) = S
	bP = *(*int32)(unsafe.Add(a, _consts[78]))
	base.MemoryFill(m, c+568, bO, int32(328))
	bQ = *(*int32)(unsafe.Add(a, _consts[79]))
	m.StepsLeft = b - 1
	bR = m.T0[bQ].(func(*base.Module, int32, int32, int32) int32)(m, 8437798, 13, 1)
	a = m.M
	b = m.StepsLeft
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+884)) = 10391760
	*(*int32)(unsafe.Add(a, uint32(c)+804)) = 10147600
	*(*int32)(unsafe.Add(a, uint32(c)+572)) = bR
	m.StepsLeft = b - 1
	J = Fn3530(m, c+568)
	a = m.M
	b = m.StepsLeft
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+352)) = bP
	m.StepsLeft = b - 1
	Fn3528(m, J, 1, c+352)
	a = m.M
	b = m.StepsLeft
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	bV = 0
	*(*int32)(unsafe.Add(a, _consts[81])) = J
	base.MemoryFill(m, c+568, bV, int32(328))
	bW = *(*int32)(unsafe.Add(a, _consts[79]))
	m.StepsLeft = b - 1
	bX = m.T0[bW].(func(*base.Module, int32, int32, int32) int32)(m, 8437772, 25, 1)
	a = m.M
	b = m.StepsLeft
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+884)) = 10391840
	*(*int32)(unsafe.Add(a, uint32(c)+804)) = 10147600
	*(*int32)(unsafe.Add(a, uint32(c)+572)) = bX
	T = 0
	m.StepsLeft = b - 1
	h = Fn3526(m, c+568, T, T)
	a = m.M
	b = m.StepsLeft
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+336)) = J
	m.StepsLeft = b - 1
	Fn3528(m, h, 1, c+336)
	a = m.M
	b = m.StepsLeft
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+560)) = 4
	b1 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+552)) = b1
	b2 = *(*int32)(unsafe.Add(a, _consts[79]))
	m.StepsLeft = b - 1
	i = m.T0[b2].(func(*base.Module, int32, int32, int32) int32)(m, 8519592, 11, 1)
	a = m.M
	b = m.StepsLeft
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	bg = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+328)) = bg
	*(*int64)(unsafe.Add(a, uint32(c)+456)) = bg
	m.StepsLeft = b - 1
	b4 = Fn3553(m, h, i, c+552, 1, 0, c+328)
	a = m.M
	b = m.StepsLeft
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if U&64 != 0 {
		goto c
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(i)))
	V = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = V
	if V != 0 {
		goto c
	}
	if U&128 == 0 {
		goto B
	}
	m.StepsLeft = b - 1
	Fn7239(m, i)
	a = m.M
	b = m.StepsLeft
c:
	*(*int32)(unsafe.Add(a, uint32(c)+536)) = 4
	W = 1
	*(*int32)(unsafe.Add(a, uint32(c)+528)) = W
	b8 = *(*int32)(unsafe.Add(a, _consts[79]))
	m.StepsLeft = b - 1
	j = m.T0[b8].(func(*base.Module, int32, int32, int32) int32)(m, 8520295, 10, W)
	a = m.M
	b = m.StepsLeft
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	bh = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+320)) = bh
	*(*int64)(unsafe.Add(a, uint32(c)+432)) = bh
	m.StepsLeft = b - 1
	ca = Fn3553(m, h, j, c+528, 1, 0, c+320)
	a = m.M
	b = m.StepsLeft
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if X&64 != 0 {
		goto d
	}
	cc = *(*int32)(unsafe.Add(a, uint32(j)))
	Y = cc + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = Y
	if Y != 0 {
		goto d
	}
	if X&128 == 0 {
		goto C
	}
	m.StepsLeft = b - 1
	Fn7239(m, j)
	a = m.M
	b = m.StepsLeft
d:
	*(*int32)(unsafe.Add(a, uint32(c)+512)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+504)) = 2
	ce = *(*int32)(unsafe.Add(a, _consts[79]))
	m.StepsLeft = b - 1
	k = m.T0[ce].(func(*base.Module, int32, int32, int32) int32)(m, 8520306, 11, 1)
	a = m.M
	b = m.StepsLeft
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	bi = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+312)) = bi
	*(*int64)(unsafe.Add(a, uint32(c)+408)) = bi
	m.StepsLeft = b - 1
	cg = Fn3553(m, h, k, c+504, 1, 0, c+312)
	a = m.M
	b = m.StepsLeft
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if Z&64 != 0 {
		goto e
	}
	ci = *(*int32)(unsafe.Add(a, uint32(k)))
	aa = ci + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aa
	if aa != 0 {
		goto e
	}
	if Z&128 == 0 {
		goto D
	}
	m.StepsLeft = b - 1
	Fn7239(m, k)
	a = m.M
	b = m.StepsLeft
e:
	*(*int32)(unsafe.Add(a, uint32(c)+488)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+480)) = 16
	ck = *(*int32)(unsafe.Add(a, _consts[79]))
	m.StepsLeft = b - 1
	l = m.T0[ck].(func(*base.Module, int32, int32, int32) int32)(m, 8532889, 15, 1)
	a = m.M
	b = m.StepsLeft
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	bj = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+304)) = bj
	*(*int64)(unsafe.Add(a, uint32(c)+384)) = bj
	m.StepsLeft = b - 1
	cm = Fn3553(m, h, l, c+480, 1, 0, c+304)
	a = m.M
	b = m.StepsLeft
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if ab&64 != 0 {
		goto f
	}
	co = *(*int32)(unsafe.Add(a, uint32(l)))
	ac = co + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ac
	if ac != 0 {
		goto f
	}
	if ab&128 == 0 {
		goto E
	}
	m.StepsLeft = b - 1
	Fn7239(m, l)
	a = m.M
	b = m.StepsLeft
f:
	K = 0
	*(*int32)(unsafe.Add(a, _consts[82])) = h
	*(*int32)(unsafe.Add(a, uint32(h)+248)) = 3323
	*(*int32)(unsafe.Add(a, uint32(h)+252)) = 3324
	ad = 11255892
	*(*int32)(unsafe.Add(a, uint32(h)+236)) = ad
	ae = 10147600
	af = 104
	base.MemoryCopy(m, ad, ae, af)
	*(*int32)(unsafe.Add(a, _consts[83])) = 3325
	*(*int32)(unsafe.Add(a, _consts[84])) = 88
	*(*int32)(unsafe.Add(a, _consts[85])) = 3326
	*(*int32)(unsafe.Add(a, _consts[86])) = 3327
	*(*int32)(unsafe.Add(a, _consts[87])) = K
	base.MemoryCopy(m, int32(11255996), ae, af)
	*(*int32)(unsafe.Add(a, _consts[88])) = 3328
	*(*int32)(unsafe.Add(a, _consts[89])) = 120
	*(*int32)(unsafe.Add(a, _consts[90])) = 3329
	*(*int32)(unsafe.Add(a, _consts[91])) = 3330
	*(*int32)(unsafe.Add(a, _consts[92])) = K
	cq = *(*int32)(unsafe.Add(a, _consts[81]))
	base.MemoryFill(m, c+568, K, int32(328))
	cr = *(*int32)(unsafe.Add(a, _consts[79]))
	m.StepsLeft = b - 1
	cs = m.T0[cr].(func(*base.Module, int32, int32, int32) int32)(m, 8437781, 16, 1)
	a = m.M
	b = m.StepsLeft
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+884)) = 10392624
	*(*int32)(unsafe.Add(a, uint32(c)+804)) = 10147600
	*(*int32)(unsafe.Add(a, uint32(c)+572)) = cs
	ag = 0
	m.StepsLeft = b - 1
	I = Fn3526(m, c+568, ag, ag)
	a = m.M
	b = m.StepsLeft
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+288)) = cq
	m.StepsLeft = b - 1
	Fn3528(m, I, 1, c+288)
	a = m.M
	b = m.StepsLeft
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	cw = 0
	*(*int32)(unsafe.Add(a, _consts[93])) = I
	*(*int32)(unsafe.Add(a, uint32(I)+248)) = 3331
	*(*int32)(unsafe.Add(a, uint32(I)+236)) = 11255996
	base.MemoryFill(m, c+568, cw, int32(328))
	cx = *(*int32)(unsafe.Add(a, _consts[79]))
	m.StepsLeft = b - 1
	cy = m.T0[cx].(func(*base.Module, int32, int32, int32) int32)(m, 8437853, 14, 1)
	a = m.M
	b = m.StepsLeft
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+884)) = 10392896
	*(*int32)(unsafe.Add(a, uint32(c)+804)) = 10147600
	*(*int32)(unsafe.Add(a, uint32(c)+572)) = cy
	m.StepsLeft = b - 1
	L = Fn3526(m, c+568, I, 64)
	a = m.M
	b = m.StepsLeft
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[94])) = L
	*(*int32)(unsafe.Add(a, uint32(L)+248)) = 3331
	cB = 0
	cC = *(*int32)(unsafe.Add(a, _consts[80]))
	base.MemoryFill(m, c+568, cB, int32(328))
	cD = *(*int32)(unsafe.Add(a, _consts[79]))
	m.StepsLeft = b - 1
	cE = m.T0[cD].(func(*base.Module, int32, int32, int32) int32)(m, 8437844, 23, 1)
	a = m.M
	b = m.StepsLeft
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+884)) = 10393072
	*(*int32)(unsafe.Add(a, uint32(c)+804)) = 10147600
	*(*int32)(unsafe.Add(a, uint32(c)+572)) = cE
	m.StepsLeft = b - 1
	N = Fn3526(m, c+568, L, 64)
	a = m.M
	b = m.StepsLeft
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+272)) = cC
	m.StepsLeft = b - 1
	Fn3528(m, N, 1, c+272)
	a = m.M
	b = m.StepsLeft
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	cI = 0
	*(*int32)(unsafe.Add(a, _consts[95])) = N
	*(*int32)(unsafe.Add(a, uint32(N)+248)) = 3331
	cJ = *(*int32)(unsafe.Add(a, _consts[94]))
	base.MemoryFill(m, c+568, cI, int32(328))
	cK = *(*int32)(unsafe.Add(a, _consts[79]))
	m.StepsLeft = b - 1
	cL = m.T0[cK].(func(*base.Module, int32, int32, int32) int32)(m, 8437821, 22, 1)
	a = m.M
	b = m.StepsLeft
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+884)) = 10393232
	*(*int32)(unsafe.Add(a, uint32(c)+804)) = 10147600
	*(*int32)(unsafe.Add(a, uint32(c)+572)) = cL
	cN = 0
	m.StepsLeft = b - 1
	O = Fn3526(m, c+568, cJ, cN)
	a = m.M
	b = m.StepsLeft
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[96])) = O
	*(*int32)(unsafe.Add(a, uint32(O)+248)) = 3331
	cP = 0
	cQ = *(*int32)(unsafe.Add(a, _consts[80]))
	base.MemoryFill(m, c+568, cP, int32(328))
	cR = *(*int32)(unsafe.Add(a, _consts[79]))
	m.StepsLeft = b - 1
	cS = m.T0[cR].(func(*base.Module, int32, int32, int32) int32)(m, 8437812, 31, 1)
	a = m.M
	b = m.StepsLeft
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+884)) = 10393376
	*(*int32)(unsafe.Add(a, uint32(c)+804)) = 10147600
	*(*int32)(unsafe.Add(a, uint32(c)+572)) = cS
	m.StepsLeft = b - 1
	P = Fn3526(m, c+568, O, 0)
	a = m.M
	b = m.StepsLeft
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+256)) = cQ
	m.StepsLeft = b - 1
	Fn3528(m, P, 1, c+256)
	a = m.M
	b = m.StepsLeft
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	cW = 0
	*(*int32)(unsafe.Add(a, _consts[97])) = P
	*(*int32)(unsafe.Add(a, uint32(P)+248)) = 3331
	cX = *(*int32)(unsafe.Add(a, _consts[95]))
	base.MemoryFill(m, c+568, cW, int32(328))
	cY = *(*int32)(unsafe.Add(a, _consts[79]))
	m.StepsLeft = b - 1
	cZ = m.T0[cY].(func(*base.Module, int32, int32, int32) int32)(m, 8437714, 14, 1)
	a = m.M
	b = m.StepsLeft
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+884)) = 10393552
	*(*int32)(unsafe.Add(a, uint32(c)+804)) = 10147600
	*(*int32)(unsafe.Add(a, uint32(c)+572)) = cZ
	c1 = 0
	m.StepsLeft = b - 1
	ah = Fn3526(m, c+568, cX, c1)
	a = m.M
	b = m.StepsLeft
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[98])) = ah
	*(*int32)(unsafe.Add(a, uint32(ah)+248)) = 3331
	c3 = 0
	c4 = *(*int32)(unsafe.Add(a, _consts[78]))
	base.MemoryFill(m, c+568, c3, int32(328))
	c5 = *(*int32)(unsafe.Add(a, _consts[79]))
	m.StepsLeft = b - 1
	c6 = m.T0[c5].(func(*base.Module, int32, int32, int32) int32)(m, 8438134, 16, 1)
	a = m.M
	b = m.StepsLeft
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+884)) = 10393648
	*(*int32)(unsafe.Add(a, uint32(c)+804)) = 10147600
	*(*int32)(unsafe.Add(a, uint32(c)+572)) = c6
	m.StepsLeft = b - 1
	ai = Fn3530(m, c+568)
	a = m.M
	b = m.StepsLeft
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+240)) = c4
	m.StepsLeft = b - 1
	Fn3528(m, ai, 1, c+240)
	a = m.M
	b = m.StepsLeft
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	da = 0
	*(*int32)(unsafe.Add(a, _consts[99])) = ai
	db = *(*int32)(unsafe.Add(a, _consts[93]))
	base.MemoryFill(m, c+568, da, int32(328))
	dc = *(*int32)(unsafe.Add(a, _consts[79]))
	m.StepsLeft = b - 1
	dd = m.T0[dc].(func(*base.Module, int32, int32, int32) int32)(m, 8437729, 13, 1)
	a = m.M
	b = m.StepsLeft
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+884)) = 10393744
	*(*int32)(unsafe.Add(a, uint32(c)+804)) = 10147600
	*(*int32)(unsafe.Add(a, uint32(c)+572)) = dd
	df = 0
	m.StepsLeft = b - 1
	aj = Fn3526(m, c+568, db, df)
	a = m.M
	b = m.StepsLeft
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[100])) = aj
	*(*int32)(unsafe.Add(a, uint32(aj)+248)) = 3331
	dh = 0
	di = *(*int32)(unsafe.Add(a, _consts[101]))
	dj = *(*int32)(unsafe.Add(a, _consts[102]))
	dk = *(*int32)(unsafe.Add(a, _consts[103]))
	dl = *(*int32)(unsafe.Add(a, _consts[93]))
	base.MemoryFill(m, c+568, dh, int32(328))
	dm = *(*int32)(unsafe.Add(a, _consts[79]))
	m.StepsLeft = b - 1
	dn = m.T0[dm].(func(*base.Module, int32, int32, int32) int32)(m, 8437998, 15, 1)
	a = m.M
	b = m.StepsLeft
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+884)) = 10394048
	*(*int32)(unsafe.Add(a, uint32(c)+804)) = 10147600
	*(*int32)(unsafe.Add(a, uint32(c)+572)) = dn
	m.StepsLeft = b - 1
	f = Fn3526(m, c+568, dl, 0)
	a = m.M
	b = m.StepsLeft
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+232)) = dk
	*(*int32)(unsafe.Add(a, uint32(c)+228)) = dj
	*(*int32)(unsafe.Add(a, uint32(c)+224)) = di
	m.StepsLeft = b - 1
	Fn3528(m, f, 3, c+224)
	a = m.M
	b = m.StepsLeft
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+560)) = 4
	ak = 1
	*(*int32)(unsafe.Add(a, uint32(c)+552)) = ak
	dr = *(*int32)(unsafe.Add(a, _consts[79]))
	m.StepsLeft = b - 1
	n = m.T0[dr].(func(*base.Module, int32, int32, int32) int32)(m, 8530014, 13, ak)
	a = m.M
	b = m.StepsLeft
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	bk = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+216)) = bk
	*(*int64)(unsafe.Add(a, uint32(c)+408)) = bk
	m.StepsLeft = b - 1
	dt = Fn3553(m, f, n, c+552, 1, 0, c+216)
	a = m.M
	b = m.StepsLeft
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if al&64 != 0 {
		goto g
	}
	dv = *(*int32)(unsafe.Add(a, uint32(n)))
	am = dv + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = am
	if am != 0 {
		goto g
	}
	if al&128 == 0 {
		goto F
	}
	m.StepsLeft = b - 1
	Fn7239(m, n)
	a = m.M
	b = m.StepsLeft
g:
	*(*int32)(unsafe.Add(a, uint32(c)+536)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+528)) = 16
	dx = *(*int32)(unsafe.Add(a, _consts[79]))
	m.StepsLeft = b - 1
	o = m.T0[dx].(func(*base.Module, int32, int32, int32) int32)(m, 8532889, 15, 1)
	a = m.M
	b = m.StepsLeft
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	bl = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+208)) = bl
	*(*int64)(unsafe.Add(a, uint32(c)+384)) = bl
	m.StepsLeft = b - 1
	dz = Fn3553(m, f, o, c+528, 1, 0, c+208)
	a = m.M
	b = m.StepsLeft
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if an&64 != 0 {
		goto h
	}
	dB = *(*int32)(unsafe.Add(a, uint32(o)))
	ao = dB + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ao
	if ao != 0 {
		goto h
	}
	if an&128 == 0 {
		goto G
	}
	m.StepsLeft = b - 1
	Fn7239(m, o)
	a = m.M
	b = m.StepsLeft
h:
	*(*int32)(unsafe.Add(a, uint32(c)+512)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+504)) = 2
	dD = *(*int32)(unsafe.Add(a, _consts[79]))
	m.StepsLeft = b - 1
	p = m.T0[dD].(func(*base.Module, int32, int32, int32) int32)(m, 8519706, 16, 1)
	a = m.M
	b = m.StepsLeft
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	bm = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+200)) = bm
	*(*int64)(unsafe.Add(a, uint32(c)+544)) = bm
	m.StepsLeft = b - 1
	dF = Fn3553(m, f, p, c+504, 1, 0, c+200)
	a = m.M
	b = m.StepsLeft
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if ap&64 != 0 {
		goto i
	}
	dH = *(*int32)(unsafe.Add(a, uint32(p)))
	aq = dH + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aq
	if aq != 0 {
		goto i
	}
	if ap&128 == 0 {
		goto H
	}
	m.StepsLeft = b - 1
	Fn7239(m, p)
	a = m.M
	b = m.StepsLeft
i:
	ar = 4
	*(*int32)(unsafe.Add(a, uint32(c)+488)) = ar
	*(*int32)(unsafe.Add(a, uint32(c)+480)) = ar
	dJ = *(*int32)(unsafe.Add(a, _consts[79]))
	m.StepsLeft = b - 1
	q = m.T0[dJ].(func(*base.Module, int32, int32, int32) int32)(m, 8520809, 20, 1)
	a = m.M
	b = m.StepsLeft
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	bn = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+192)) = bn
	*(*int64)(unsafe.Add(a, uint32(c)+520)) = bn
	m.StepsLeft = b - 1
	dL = Fn3553(m, f, q, c+480, 1, 0, c+192)
	a = m.M
	b = m.StepsLeft
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if as&64 != 0 {
		goto j
	}
	dN = *(*int32)(unsafe.Add(a, uint32(q)))
	at = dN + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = at
	if at != 0 {
		goto j
	}
	if as&128 == 0 {
		goto I
	}
	m.StepsLeft = b - 1
	Fn7239(m, q)
	a = m.M
	b = m.StepsLeft
j:
	*(*int32)(unsafe.Add(a, uint32(c)+464)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+456)) = 8
	dP = *(*int32)(unsafe.Add(a, _consts[79]))
	m.StepsLeft = b - 1
	r = m.T0[dP].(func(*base.Module, int32, int32, int32) int32)(m, 8525306, 18, 1)
	a = m.M
	b = m.StepsLeft
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	bo = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+184)) = bo
	*(*int64)(unsafe.Add(a, uint32(c)+496)) = bo
	m.StepsLeft = b - 1
	dR = Fn3553(m, f, r, c+456, 1, 0, c+184)
	a = m.M
	b = m.StepsLeft
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if au&64 != 0 {
		goto k
	}
	dT = *(*int32)(unsafe.Add(a, uint32(r)))
	av = dT + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = av
	if av != 0 {
		goto k
	}
	if au&128 == 0 {
		goto J
	}
	m.StepsLeft = b - 1
	Fn7239(m, r)
	a = m.M
	b = m.StepsLeft
k:
	*(*int32)(unsafe.Add(a, uint32(c)+440)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+432)) = 256
	dV = *(*int32)(unsafe.Add(a, _consts[79]))
	m.StepsLeft = b - 1
	s = m.T0[dV].(func(*base.Module, int32, int32, int32) int32)(m, 8532224, 10, 1)
	a = m.M
	b = m.StepsLeft
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	bp = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+176)) = bp
	*(*int64)(unsafe.Add(a, uint32(c)+472)) = bp
	m.StepsLeft = b - 1
	dX = Fn3553(m, f, s, c+432, 1, 0, c+176)
	a = m.M
	b = m.StepsLeft
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if aw&64 != 0 {
		goto l
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(s)))
	ax = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ax
	if ax != 0 {
		goto l
	}
	if aw&128 == 0 {
		goto K
	}
	m.StepsLeft = b - 1
	Fn7239(m, s)
	a = m.M
	b = m.StepsLeft
l:
	d1 = 0
	*(*int32)(unsafe.Add(a, _consts[104])) = f
	*(*int32)(unsafe.Add(a, uint32(f)+248)) = 3331
	d2 = *(*int32)(unsafe.Add(a, _consts[80]))
	base.MemoryFill(m, c+568, d1, int32(328))
	d3 = *(*int32)(unsafe.Add(a, _consts[79]))
	m.StepsLeft = b - 1
	d4 = m.T0[d3].(func(*base.Module, int32, int32, int32) int32)(m, 8437989, 24, 1)
	a = m.M
	b = m.StepsLeft
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+884)) = 10394736
	*(*int32)(unsafe.Add(a, uint32(c)+804)) = 10147600
	*(*int32)(unsafe.Add(a, uint32(c)+572)) = d4
	m.StepsLeft = b - 1
	Q = Fn3526(m, c+568, f, 0)
	a = m.M
	b = m.StepsLeft
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = d2
	m.StepsLeft = b - 1
	Fn3528(m, Q, 1, c+160)
	a = m.M
	b = m.StepsLeft
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	d8 = 0
	*(*int32)(unsafe.Add(a, _consts[105])) = Q
	*(*int32)(unsafe.Add(a, uint32(Q)+248)) = 3331
	d9 = *(*int32)(unsafe.Add(a, _consts[93]))
	base.MemoryFill(m, c+568, d8, int32(328))
	ea = *(*int32)(unsafe.Add(a, _consts[79]))
	m.StepsLeft = b - 1
	eb = m.T0[ea].(func(*base.Module, int32, int32, int32) int32)(m, 8438173, 16, 1)
	a = m.M
	b = m.StepsLeft
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+884)) = 10394912
	*(*int32)(unsafe.Add(a, uint32(c)+804)) = 10147600
	*(*int32)(unsafe.Add(a, uint32(c)+572)) = eb
	ed = 0
	m.StepsLeft = b - 1
	ay = Fn3526(m, c+568, d9, ed)
	a = m.M
	b = m.StepsLeft
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[106])) = ay
	*(*int32)(unsafe.Add(a, uint32(ay)+248)) = 3331
	ef = 0
	eg = *(*int32)(unsafe.Add(a, _consts[93]))
	base.MemoryFill(m, c+568, ef, int32(328))
	eh = *(*int32)(unsafe.Add(a, _consts[79]))
	m.StepsLeft = b - 1
	ei = m.T0[eh].(func(*base.Module, int32, int32, int32) int32)(m, 8438190, 14, 1)
	a = m.M
	b = m.StepsLeft
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+884)) = 10395120
	*(*int32)(unsafe.Add(a, uint32(c)+804)) = 10147600
	*(*int32)(unsafe.Add(a, uint32(c)+572)) = ei
	ek = 0
	m.StepsLeft = b - 1
	az = Fn3526(m, c+568, eg, ek)
	a = m.M
	b = m.StepsLeft
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[107])) = az
	*(*int32)(unsafe.Add(a, uint32(az)+248)) = 3331
	em = 0
	en = *(*int32)(unsafe.Add(a, _consts[93]))
	base.MemoryFill(m, c+568, em, int32(328))
	eo = *(*int32)(unsafe.Add(a, _consts[79]))
	m.StepsLeft = b - 1
	ep = m.T0[eo].(func(*base.Module, int32, int32, int32) int32)(m, 8438100, 16, 1)
	a = m.M
	b = m.StepsLeft
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+884)) = 10395456
	*(*int32)(unsafe.Add(a, uint32(c)+804)) = 10147600
	*(*int32)(unsafe.Add(a, uint32(c)+572)) = ep
	er = 0
	m.StepsLeft = b - 1
	aA = Fn3526(m, c+568, en, er)
	a = m.M
	b = m.StepsLeft
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[108])) = aA
	*(*int32)(unsafe.Add(a, uint32(aA)+248)) = 3331
	et = 0
	eu = *(*int32)(unsafe.Add(a, _consts[94]))
	base.MemoryFill(m, c+568, et, int32(328))
	ev = *(*int32)(unsafe.Add(a, _consts[79]))
	m.StepsLeft = b - 1
	ew = m.T0[ev].(func(*base.Module, int32, int32, int32) int32)(m, 8437700, 13, 1)
	a = m.M
	b = m.StepsLeft
	ex = m.ExcPending
	if ex != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+884)) = 10395552
	*(*int32)(unsafe.Add(a, uint32(c)+804)) = 10147600
	*(*int32)(unsafe.Add(a, uint32(c)+572)) = ew
	m.StepsLeft = b - 1
	d = Fn3526(m, c+568, eu, 0)
	a = m.M
	b = m.StepsLeft
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+560)) = 4
	aB = 1
	*(*int32)(unsafe.Add(a, uint32(c)+552)) = aB
	ez = *(*int32)(unsafe.Add(a, _consts[79]))
	m.StepsLeft = b - 1
	t = m.T0[ez].(func(*base.Module, int32, int32, int32) int32)(m, 8519715, 7, aB)
	a = m.M
	b = m.StepsLeft
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
	bq = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+152)) = bq
	*(*int64)(unsafe.Add(a, uint32(c)+544)) = bq
	m.StepsLeft = b - 1
	eB = Fn3553(m, d, t, c+552, 1, 0, c+152)
	a = m.M
	b = m.StepsLeft
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if aC&64 != 0 {
		goto m
	}
	eD = *(*int32)(unsafe.Add(a, uint32(t)))
	aD = eD + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aD
	if aD != 0 {
		goto m
	}
	if aC&128 == 0 {
		goto L
	}
	m.StepsLeft = b - 1
	Fn7239(m, t)
	a = m.M
	b = m.StepsLeft
m:
	*(*int32)(unsafe.Add(a, uint32(c)+536)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+528)) = 2
	eF = *(*int32)(unsafe.Add(a, _consts[79]))
	m.StepsLeft = b - 1
	u = m.T0[eF].(func(*base.Module, int32, int32, int32) int32)(m, 8529532, 12, 1)
	a = m.M
	b = m.StepsLeft
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	br = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+144)) = br
	*(*int64)(unsafe.Add(a, uint32(c)+520)) = br
	m.StepsLeft = b - 1
	eH = Fn3553(m, d, u, c+528, 1, 0, c+144)
	a = m.M
	b = m.StepsLeft
	eI = m.ExcPending
	if eI != 0 {
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if aE&64 != 0 {
		goto n
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(u)))
	aF = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aF
	if aF != 0 {
		goto n
	}
	if aE&128 == 0 {
		goto M
	}
	m.StepsLeft = b - 1
	Fn7239(m, u)
	a = m.M
	b = m.StepsLeft
n:
	*(*int32)(unsafe.Add(a, uint32(c)+512)) = 4
	eL = 0
	*(*int32)(unsafe.Add(a, uint32(c)+504)) = eL
	eM = *(*int32)(unsafe.Add(a, _consts[79]))
	m.StepsLeft = b - 1
	v = m.T0[eM].(func(*base.Module, int32, int32, int32) int32)(m, 8529605, 5, 1)
	a = m.M
	b = m.StepsLeft
	eN = m.ExcPending
	if eN != 0 {
		goto a
	}
	bs = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+136)) = bs
	*(*int64)(unsafe.Add(a, uint32(c)+496)) = bs
	m.StepsLeft = b - 1
	eO = Fn3553(m, d, v, c+504, 1, 0, c+136)
	a = m.M
	b = m.StepsLeft
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if aG&64 != 0 {
		goto o
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(v)))
	aH = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aH
	if aH != 0 {
		goto o
	}
	if aG&128 == 0 {
		goto N
	}
	m.StepsLeft = b - 1
	Fn7239(m, v)
	a = m.M
	b = m.StepsLeft
o:
	*(*int32)(unsafe.Add(a, uint32(c)+488)) = 4
	aI = 1
	*(*int32)(unsafe.Add(a, uint32(c)+480)) = aI
	eS = *(*int32)(unsafe.Add(a, _consts[79]))
	m.StepsLeft = b - 1
	w = m.T0[eS].(func(*base.Module, int32, int32, int32) int32)(m, 8529545, 9, aI)
	a = m.M
	b = m.StepsLeft
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
	bt = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+128)) = bt
	*(*int64)(unsafe.Add(a, uint32(c)+472)) = bt
	m.StepsLeft = b - 1
	eU = Fn3553(m, d, w, c+480, 1, 0, c+128)
	a = m.M
	b = m.StepsLeft
	eV = m.ExcPending
	if eV != 0 {
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if aJ&64 != 0 {
		goto p
	}
	eW = *(*int32)(unsafe.Add(a, uint32(w)))
	aK = eW + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aK
	if aK != 0 {
		goto p
	}
	if aJ&128 == 0 {
		goto O
	}
	m.StepsLeft = b - 1
	Fn7239(m, w)
	a = m.M
	b = m.StepsLeft
p:
	*(*int32)(unsafe.Add(a, uint32(c)+464)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+456)) = 2
	eY = *(*int32)(unsafe.Add(a, _consts[79]))
	m.StepsLeft = b - 1
	x = m.T0[eY].(func(*base.Module, int32, int32, int32) int32)(m, 8522969, 11, 1)
	a = m.M
	b = m.StepsLeft
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
	bu = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+120)) = bu
	*(*int64)(unsafe.Add(a, uint32(c)+448)) = bu
	m.StepsLeft = b - 1
	e0 = Fn3553(m, d, x, c+456, 1, 0, c+120)
	a = m.M
	b = m.StepsLeft
	e1 = m.ExcPending
	if e1 != 0 {
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if aL&64 != 0 {
		goto q
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(x)))
	aM = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aM
	if aM != 0 {
		goto q
	}
	if aL&128 == 0 {
		goto P
	}
	m.StepsLeft = b - 1
	Fn7239(m, x)
	a = m.M
	b = m.StepsLeft
q:
	*(*int32)(unsafe.Add(a, uint32(c)+440)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+432)) = 3
	e4 = *(*int32)(unsafe.Add(a, _consts[79]))
	m.StepsLeft = b - 1
	y = m.T0[e4].(func(*base.Module, int32, int32, int32) int32)(m, 8521503, 5, 1)
	a = m.M
	b = m.StepsLeft
	e5 = m.ExcPending
	if e5 != 0 {
		goto a
	}
	bv = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+112)) = bv
	*(*int64)(unsafe.Add(a, uint32(c)+424)) = bv
	m.StepsLeft = b - 1
	e6 = Fn3553(m, d, y, c+432, 1, 0, c+112)
	a = m.M
	b = m.StepsLeft
	e7 = m.ExcPending
	if e7 != 0 {
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if aN&64 != 0 {
		goto r
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(y)))
	aO = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aO
	if aO != 0 {
		goto r
	}
	if aN&128 == 0 {
		goto Q
	}
	m.StepsLeft = b - 1
	Fn7239(m, y)
	a = m.M
	b = m.StepsLeft
r:
	aP = 4
	*(*int32)(unsafe.Add(a, uint32(c)+416)) = aP
	*(*int32)(unsafe.Add(a, uint32(c)+408)) = aP
	fa = *(*int32)(unsafe.Add(a, _consts[79]))
	m.StepsLeft = b - 1
	z = m.T0[fa].(func(*base.Module, int32, int32, int32) int32)(m, 8532586, 7, 1)
	a = m.M
	b = m.StepsLeft
	fb = m.ExcPending
	if fb != 0 {
		goto a
	}
	bw = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+104)) = bw
	*(*int64)(unsafe.Add(a, uint32(c)+400)) = bw
	m.StepsLeft = b - 1
	fc = Fn3553(m, d, z, c+408, 1, 0, c+104)
	a = m.M
	b = m.StepsLeft
	fd = m.ExcPending
	if fd != 0 {
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if aQ&64 != 0 {
		goto s
	}
	fe = *(*int32)(unsafe.Add(a, uint32(z)))
	aR = fe + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aR
	if aR != 0 {
		goto s
	}
	if aQ&128 == 0 {
		goto R
	}
	m.StepsLeft = b - 1
	Fn7239(m, z)
	a = m.M
	b = m.StepsLeft
s:
	*(*int32)(unsafe.Add(a, uint32(c)+392)) = 1
	m.StepsLeft = b - 1
	e = Fn5420(m, 32)
	a = m.M
	b = m.StepsLeft
	fg = m.ExcPending
	if fg != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 47244640256
	*(*int64)(unsafe.Add(a, uint32(e))) = 644245094401
	aS = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+27)) = uint8(aS)
	fh = *(*int32)(unsafe.Add(a, _consts[109]))
	*(*int32)(unsafe.Add(a, uint32(e)+23)) = fh
	gv = *(*int64)(unsafe.Add(a, _consts[110]))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = gv
	bx = 283467841536
	*(*int64)(unsafe.Add(a, uint32(c)+376)) = bx
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = bx
	m.StepsLeft = b - 1
	fi = Fn3541(m, d, e, c+384, 1, aS, c+96)
	a = m.M
	b = m.StepsLeft
	fj = m.ExcPending
	if fj != 0 {
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if aT&64 != 0 {
		goto t
	}
	fk = *(*int32)(unsafe.Add(a, uint32(e)))
	aU = fk + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aU
	if aU != 0 {
		goto t
	}
	if aT&128 == 0 {
		goto S
	}
	m.StepsLeft = b - 1
	Fn7239(m, e)
	a = m.M
	b = m.StepsLeft
t:
	fm = 0
	*(*int32)(unsafe.Add(a, _consts[111])) = d
	*(*int32)(unsafe.Add(a, uint32(d)+248)) = 3331
	fn = *(*int32)(unsafe.Add(a, _consts[80]))
	base.MemoryFill(m, c+568, fm, int32(328))
	fo = *(*int32)(unsafe.Add(a, _consts[79]))
	m.StepsLeft = b - 1
	fp = m.T0[fo].(func(*base.Module, int32, int32, int32) int32)(m, 8437691, 22, 1)
	a = m.M
	b = m.StepsLeft
	fq = m.ExcPending
	if fq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+884)) = 10396016
	*(*int32)(unsafe.Add(a, uint32(c)+804)) = 10147600
	*(*int32)(unsafe.Add(a, uint32(c)+572)) = fp
	m.StepsLeft = b - 1
	R = Fn3526(m, c+568, d, 0)
	a = m.M
	b = m.StepsLeft
	fr = m.ExcPending
	if fr != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = fn
	m.StepsLeft = b - 1
	Fn3528(m, R, 1, c+80)
	a = m.M
	b = m.StepsLeft
	fs = m.ExcPending
	if fs != 0 {
		goto a
	}
	ft = 0
	*(*int32)(unsafe.Add(a, _consts[112])) = R
	*(*int32)(unsafe.Add(a, uint32(R)+248)) = 3331
	fu = *(*int32)(unsafe.Add(a, _consts[78]))
	base.MemoryFill(m, c+568, ft, int32(328))
	fv = *(*int32)(unsafe.Add(a, _consts[79]))
	m.StepsLeft = b - 1
	fw = m.T0[fv].(func(*base.Module, int32, int32, int32) int32)(m, 8437610, 13, 1)
	a = m.M
	b = m.StepsLeft
	fx = m.ExcPending
	if fx != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+884)) = 10396272
	*(*int32)(unsafe.Add(a, uint32(c)+804)) = 10147600
	*(*int32)(unsafe.Add(a, uint32(c)+572)) = fw
	aV = 0
	m.StepsLeft = b - 1
	aW = Fn3526(m, c+568, aV, aV)
	a = m.M
	b = m.StepsLeft
	fy = m.ExcPending
	if fy != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = fu
	m.StepsLeft = b - 1
	Fn3528(m, aW, 1, c+64)
	a = m.M
	b = m.StepsLeft
	fz = m.ExcPending
	if fz != 0 {
		goto a
	}
	fA = 0
	*(*int32)(unsafe.Add(a, _consts[113])) = aW
	fB = *(*int32)(unsafe.Add(a, _consts[82]))
	base.MemoryFill(m, c+568, fA, int32(328))
	fC = *(*int32)(unsafe.Add(a, _consts[79]))
	m.StepsLeft = b - 1
	fD = m.T0[fC].(func(*base.Module, int32, int32, int32) int32)(m, 8438151, 21, 1)
	a = m.M
	b = m.StepsLeft
	fE = m.ExcPending
	if fE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+884)) = 10396480
	*(*int32)(unsafe.Add(a, uint32(c)+804)) = 10147600
	*(*int32)(unsafe.Add(a, uint32(c)+572)) = fD
	m.StepsLeft = b - 1
	g = Fn3526(m, c+568, fB, 0)
	a = m.M
	b = m.StepsLeft
	fF = m.ExcPending
	if fF != 0 {
		goto a
	}
	aX = 4
	*(*int32)(unsafe.Add(a, uint32(c)+560)) = aX
	*(*int32)(unsafe.Add(a, uint32(c)+552)) = aX
	fG = *(*int32)(unsafe.Add(a, _consts[79]))
	m.StepsLeft = b - 1
	A = m.T0[fG].(func(*base.Module, int32, int32, int32) int32)(m, 8520794, 14, 1)
	a = m.M
	b = m.StepsLeft
	fH = m.ExcPending
	if fH != 0 {
		goto a
	}
	by = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = by
	*(*int64)(unsafe.Add(a, uint32(c)+544)) = by
	m.StepsLeft = b - 1
	fI = Fn3553(m, g, A, c+552, 1, 0, c+56)
	a = m.M
	b = m.StepsLeft
	fJ = m.ExcPending
	if fJ != 0 {
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, uint32(A)+4))
	if aY&64 != 0 {
		goto u
	}
	fK = *(*int32)(unsafe.Add(a, uint32(A)))
	aZ = fK + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aZ
	if aZ != 0 {
		goto u
	}
	if aY&128 == 0 {
		goto T
	}
	m.StepsLeft = b - 1
	Fn7239(m, A)
	a = m.M
	b = m.StepsLeft
u:
	*(*int32)(unsafe.Add(a, uint32(c)+536)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+528)) = 8
	fM = *(*int32)(unsafe.Add(a, _consts[79]))
	m.StepsLeft = b - 1
	B = m.T0[fM].(func(*base.Module, int32, int32, int32) int32)(m, 8519674, 10, 1)
	a = m.M
	b = m.StepsLeft
	fN = m.ExcPending
	if fN != 0 {
		goto a
	}
	bz = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = bz
	*(*int64)(unsafe.Add(a, uint32(c)+520)) = bz
	m.StepsLeft = b - 1
	fO = Fn3553(m, g, B, c+528, 1, 0, c+48)
	a = m.M
	b = m.StepsLeft
	fP = m.ExcPending
	if fP != 0 {
		goto a
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(B)+4))
	if a0&64 != 0 {
		goto v
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(B)))
	a1 = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a1
	if a1 != 0 {
		goto v
	}
	if a0&128 == 0 {
		goto U
	}
	m.StepsLeft = b - 1
	Fn7239(m, B)
	a = m.M
	b = m.StepsLeft
v:
	*(*int32)(unsafe.Add(a, uint32(c)+512)) = 4
	fS = 0
	*(*int32)(unsafe.Add(a, uint32(c)+504)) = fS
	fT = *(*int32)(unsafe.Add(a, _consts[79]))
	m.StepsLeft = b - 1
	C = m.T0[fT].(func(*base.Module, int32, int32, int32) int32)(m, 8521558, 11, 1)
	a = m.M
	b = m.StepsLeft
	fU = m.ExcPending
	if fU != 0 {
		goto a
	}
	bA = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = bA
	*(*int64)(unsafe.Add(a, uint32(c)+496)) = bA
	m.StepsLeft = b - 1
	fV = Fn3553(m, g, C, c+504, 1, 0, c+40)
	a = m.M
	b = m.StepsLeft
	fW = m.ExcPending
	if fW != 0 {
		goto a
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	if a2&64 != 0 {
		goto w
	}
	fX = *(*int32)(unsafe.Add(a, uint32(C)))
	a3 = fX + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a3
	if a3 != 0 {
		goto w
	}
	if a2&128 == 0 {
		goto V
	}
	m.StepsLeft = b - 1
	Fn7239(m, C)
	a = m.M
	b = m.StepsLeft
w:
	*(*int32)(unsafe.Add(a, uint32(c)+488)) = 4
	a4 = 1
	*(*int32)(unsafe.Add(a, uint32(c)+480)) = a4
	fZ = *(*int32)(unsafe.Add(a, _consts[79]))
	m.StepsLeft = b - 1
	D = m.T0[fZ].(func(*base.Module, int32, int32, int32) int32)(m, 8520199, 19, a4)
	a = m.M
	b = m.StepsLeft
	f0 = m.ExcPending
	if f0 != 0 {
		goto a
	}
	bB = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = bB
	*(*int64)(unsafe.Add(a, uint32(c)+472)) = bB
	m.StepsLeft = b - 1
	f1 = Fn3553(m, g, D, c+480, 1, 0, c+32)
	a = m.M
	b = m.StepsLeft
	f2 = m.ExcPending
	if f2 != 0 {
		goto a
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(D)+4))
	if a5&64 != 0 {
		goto x
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(D)))
	a6 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = a6
	if a6 != 0 {
		goto x
	}
	if a5&128 == 0 {
		goto W
	}
	m.StepsLeft = b - 1
	Fn7239(m, D)
	a = m.M
	b = m.StepsLeft
x:
	*(*int32)(unsafe.Add(a, uint32(c)+464)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+456)) = 2
	f5 = *(*int32)(unsafe.Add(a, _consts[79]))
	m.StepsLeft = b - 1
	E = m.T0[f5].(func(*base.Module, int32, int32, int32) int32)(m, 8520460, 15, 1)
	a = m.M
	b = m.StepsLeft
	f6 = m.ExcPending
	if f6 != 0 {
		goto a
	}
	bC = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = bC
	*(*int64)(unsafe.Add(a, uint32(c)+448)) = bC
	m.StepsLeft = b - 1
	f7 = Fn3553(m, g, E, c+456, 1, 0, c+24)
	a = m.M
	b = m.StepsLeft
	f8 = m.ExcPending
	if f8 != 0 {
		goto a
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(E)+4))
	if a7&64 != 0 {
		goto y
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(E)))
	a8 = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = a8
	if a8 != 0 {
		goto y
	}
	if a7&128 == 0 {
		goto X
	}
	m.StepsLeft = b - 1
	Fn7239(m, E)
	a = m.M
	b = m.StepsLeft
y:
	*(*int32)(unsafe.Add(a, uint32(c)+440)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+432)) = 3
	gb = *(*int32)(unsafe.Add(a, _consts[79]))
	m.StepsLeft = b - 1
	F = m.T0[gb].(func(*base.Module, int32, int32, int32) int32)(m, 8520179, 19, 1)
	a = m.M
	b = m.StepsLeft
	gc = m.ExcPending
	if gc != 0 {
		goto a
	}
	bD = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = bD
	*(*int64)(unsafe.Add(a, uint32(c)+424)) = bD
	m.StepsLeft = b - 1
	gd = Fn3553(m, g, F, c+432, 1, 0, c+16)
	a = m.M
	b = m.StepsLeft
	ge = m.ExcPending
	if ge != 0 {
		goto a
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(F)+4))
	if a9&64 != 0 {
		goto z
	}
	gf = *(*int32)(unsafe.Add(a, uint32(F)))
	ba = gf + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = ba
	if ba != 0 {
		goto z
	}
	if a9&128 == 0 {
		goto Y
	}
	m.StepsLeft = b - 1
	Fn7239(m, F)
	a = m.M
	b = m.StepsLeft
z:
	bb = 4
	*(*int32)(unsafe.Add(a, uint32(c)+416)) = bb
	*(*int32)(unsafe.Add(a, uint32(c)+408)) = bb
	gh = *(*int32)(unsafe.Add(a, _consts[79]))
	m.StepsLeft = b - 1
	G = m.T0[gh].(func(*base.Module, int32, int32, int32) int32)(m, 8520444, 15, 1)
	a = m.M
	b = m.StepsLeft
	gi = m.ExcPending
	if gi != 0 {
		goto a
	}
	bE = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = bE
	*(*int64)(unsafe.Add(a, uint32(c)+400)) = bE
	m.StepsLeft = b - 1
	gj = Fn3553(m, g, G, c+408, 1, 0, c+8)
	a = m.M
	b = m.StepsLeft
	gk = m.ExcPending
	if gk != 0 {
		goto a
	}
	bc = *(*int32)(unsafe.Add(a, uint32(G)+4))
	if bc&64 != 0 {
		goto A
	}
	gl = *(*int32)(unsafe.Add(a, uint32(G)))
	bd = gl + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bd
	if bd != 0 {
		goto A
	}
	if bc&128 == 0 {
		goto Z
	}
	m.StepsLeft = b - 1
	Fn7239(m, G)
	a = m.M
	b = m.StepsLeft
A:
	*(*int32)(unsafe.Add(a, uint32(c)+392)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+384)) = 5
	gn = *(*int32)(unsafe.Add(a, _consts[79]))
	m.StepsLeft = b - 1
	H = m.T0[gn].(func(*base.Module, int32, int32, int32) int32)(m, 8521528, 12, 1)
	a = m.M
	b = m.StepsLeft
	gp = m.ExcPending
	if gp != 0 {
		goto a
	}
	bF = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c))) = bF
	*(*int64)(unsafe.Add(a, uint32(c)+376)) = bF
	m.StepsLeft = b - 1
	gq = Fn3553(m, g, H, c+384, 1, 0, c)
	a = m.M
	b = m.StepsLeft
	gr = m.ExcPending
	if gr != 0 {
		goto a
	}
	be = *(*int32)(unsafe.Add(a, uint32(H)+4))
	if be&64 != 0 {
		goto b
	}
	gs = *(*int32)(unsafe.Add(a, uint32(H)))
	bf = gs + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bf
	if bf != 0 {
		goto b
	}
	if be&128 == 0 {
		goto aa
	}
	m.StepsLeft = b - 1
	Fn7239(m, H)
	a = m.M
	b = m.StepsLeft
b:
	gu = 0
	*(*int32)(unsafe.Add(a, _consts[114])) = g
	*(*int32)(unsafe.Add(a, uint32(g)+248)) = 3332
	m.G0 = c + 896
	m.StepsLeft = b
	return gu
a:
	m.StepsLeft = b
	return 0
B:
	m.StepsLeft = b - 1
	Fn5416(m, i)
	a = m.M
	b = m.StepsLeft
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	goto c
C:
	m.StepsLeft = b - 1
	Fn5416(m, j)
	a = m.M
	b = m.StepsLeft
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	goto d
D:
	m.StepsLeft = b - 1
	Fn5416(m, k)
	a = m.M
	b = m.StepsLeft
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	goto e
E:
	m.StepsLeft = b - 1
	Fn5416(m, l)
	a = m.M
	b = m.StepsLeft
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	goto f
F:
	m.StepsLeft = b - 1
	Fn5416(m, n)
	a = m.M
	b = m.StepsLeft
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	goto g
G:
	m.StepsLeft = b - 1
	Fn5416(m, o)
	a = m.M
	b = m.StepsLeft
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	goto h
H:
	m.StepsLeft = b - 1
	Fn5416(m, p)
	a = m.M
	b = m.StepsLeft
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	goto i
I:
	m.StepsLeft = b - 1
	Fn5416(m, q)
	a = m.M
	b = m.StepsLeft
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	goto j
J:
	m.StepsLeft = b - 1
	Fn5416(m, r)
	a = m.M
	b = m.StepsLeft
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	goto k
K:
	m.StepsLeft = b - 1
	Fn5416(m, s)
	a = m.M
	b = m.StepsLeft
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	goto l
L:
	m.StepsLeft = b - 1
	Fn5416(m, t)
	a = m.M
	b = m.StepsLeft
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
	goto m
M:
	m.StepsLeft = b - 1
	Fn5416(m, u)
	a = m.M
	b = m.StepsLeft
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
	goto n
N:
	m.StepsLeft = b - 1
	Fn5416(m, v)
	a = m.M
	b = m.StepsLeft
	eR = m.ExcPending
	if eR != 0 {
		goto a
	}
	goto o
O:
	m.StepsLeft = b - 1
	Fn5416(m, w)
	a = m.M
	b = m.StepsLeft
	eX = m.ExcPending
	if eX != 0 {
		goto a
	}
	goto p
P:
	m.StepsLeft = b - 1
	Fn5416(m, x)
	a = m.M
	b = m.StepsLeft
	e3 = m.ExcPending
	if e3 != 0 {
		goto a
	}
	goto q
Q:
	m.StepsLeft = b - 1
	Fn5416(m, y)
	a = m.M
	b = m.StepsLeft
	e9 = m.ExcPending
	if e9 != 0 {
		goto a
	}
	goto r
R:
	m.StepsLeft = b - 1
	Fn5416(m, z)
	a = m.M
	b = m.StepsLeft
	ff = m.ExcPending
	if ff != 0 {
		goto a
	}
	goto s
S:
	m.StepsLeft = b - 1
	Fn5416(m, e)
	a = m.M
	b = m.StepsLeft
	fl = m.ExcPending
	if fl != 0 {
		goto a
	}
	goto t
T:
	m.StepsLeft = b - 1
	Fn5416(m, A)
	a = m.M
	b = m.StepsLeft
	fL = m.ExcPending
	if fL != 0 {
		goto a
	}
	goto u
U:
	m.StepsLeft = b - 1
	Fn5416(m, B)
	a = m.M
	b = m.StepsLeft
	fR = m.ExcPending
	if fR != 0 {
		goto a
	}
	goto v
V:
	m.StepsLeft = b - 1
	Fn5416(m, C)
	a = m.M
	b = m.StepsLeft
	fY = m.ExcPending
	if fY != 0 {
		goto a
	}
	goto w
W:
	m.StepsLeft = b - 1
	Fn5416(m, D)
	a = m.M
	b = m.StepsLeft
	f4 = m.ExcPending
	if f4 != 0 {
		goto a
	}
	goto x
X:
	m.StepsLeft = b - 1
	Fn5416(m, E)
	a = m.M
	b = m.StepsLeft
	ga = m.ExcPending
	if ga != 0 {
		goto a
	}
	goto y
Y:
	m.StepsLeft = b - 1
	Fn5416(m, F)
	a = m.M
	b = m.StepsLeft
	gg = m.ExcPending
	if gg != 0 {
		goto a
	}
	goto z
Z:
	m.StepsLeft = b - 1
	Fn5416(m, G)
	a = m.M
	b = m.StepsLeft
	gm = m.ExcPending
	if gm != 0 {
		goto a
	}
	goto A
aa:
	m.StepsLeft = b - 1
	Fn5416(m, H)
	a = m.M
	b = m.StepsLeft
	gt = m.ExcPending
	if gt != 0 {
		goto a
	}
	goto b
	goto b
}
