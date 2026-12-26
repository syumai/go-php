//go:build !arm64 && !amd64

package p14

import (
	base "github.com/syumai/go-php/internal/internal/wasm2go/base"
	_ "github.com/syumai/go-php/internal/internal/wasm2go/p8"
	"unsafe"
)

func Fn491(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var b6, gv, c, gw, gx, aA, Z, b7, gy, b8, b9, a7, a8, gz, gA, ca int32
	var l, cb, cc, aB, a9, gB, aC, gC, gD, gE, gF, cd, ba, gG, ce, aD int32
	var bb, gH, cf, bc, bd, be, cg, ch, ci, bf, cj, bg, ck, h, gI, gJ int32
	var gK, gL, gM, gN, cl, cm, bh, gO, gP, cn, co, aE, cp, cq, gQ, v int32
	var cr, gR, cs, ct, gS, gT, gU, gV, cu, gW, cv, cw, gX, cx, gY, w int32
	var cy, gZ, cz, g0, g1, g2, g3, cA, aa, g4, g5, g6, g7, cB, cC, bi int32
	var cD, cE, cF, g8, cG, g9, x, cH, ha, cI, hb, hc, hd, he, hf, hg int32
	var hh, hi, cJ, cK, cL, cM, y, ab, n, ac, ad, k, ae, bj, aF, bk int32
	var cN, hj, hk, cO, hl, hm, cP, bl, r, bm, cQ, hn, ho, hp, hq, hr int32
	var hs, af, ht, e, bn, cR, o, hu, hv, cS, hw, hx, cT, bo, s, bp int32
	var cU, hy, hz, hA, hB, hC, hD, aG, hE, bq, i, hF, j, ag, cV, hG int32
	var cW, cX, cY, hH, hI, br, cZ, hJ, c0, c1, c2, hK, hL, bs, c3, hM int32
	var c4, c5, c6, hN, hO, bt, c7, hP, c8, c9, da, hQ, hR, db, hS, f int32
	var hT, hU, ah, hV, dc, hW, dd, hX, de, df, hY, dg, dh, di, hZ, dj int32
	var h0, z, dk, h1, dl, h2, h3, h4, h5, aH, h6, ai, dm, h7, dn, bu int32
	var do, h8, h9, ia, dp, bv, ib, ic, dq, dr, aI, id, ds, dt, ie, A int32
	var du, ig, dv, dw, ih, ii, ij, ik, dx, il, dy, dz, im, dA, in, B int32
	var dB, io, dC, ip, iq, ir, is, it, iu, iv, iw, ix, iy, iz, iA, C int32
	var iB, iC, dD, dE, dF, iD, iE, bw, aJ, iF, dG, iG, iH, iI, dH, dI int32
	var dJ, iJ, iK, bx, aK, iL, dK, iM, iN, iO, dL, dM, dN, iP, iQ, by int32
	var aL, iR, dO, iS, iT, iU, iV, dP, dQ, dR, dS, iW, dT, iX, D, dU int32
	var iY, dV, iZ, i0, i1, i2, i3, i4, i5, d, i6, i7, aM, i8, E, dW int32
	var i9, dX, bz, dY, ja, dZ, jb, d0, jc, d1, d2, jd, je, d3, d4, aN int32
	var jf, d5, d6, jg, F, d7, jh, d8, d9, ji, jj, jk, jl, ea, jm, eb int32
	var ec, jn, ed, jo, G, ee, jp, ef, jq, jr, js, jt, H, aO, bA, ju int32
	var jv, I, bB, jw, aj, jx, eg, jy, eh, jz, ei, ej, jA, jB, ek, el int32
	var aP, jC, em, en, jD, J, eo, jE, ep, eq, jF, jG, jH, jI, jJ, er int32
	var jK, es, et, eu, jL, ev, jM, K, ew, jN, ex, jO, jP, jQ, jR, p int32
	var aQ, L, jS, ey, jT, ez, jU, eA, eB, jV, eC, eD, eE, jW, eF, jX int32
	var N, eG, jY, eH, jZ, j0, j1, j2, j3, t, eI, aR, j4, j5, j6, eJ int32
	var j7, aS, j8, j9, eK, ka, kb, eL, eM, ak, eN, eO, kc, kd, ke, al int32
	var eP, kf, eQ, kg, kh, O, eR, ki, eS, kj, aT, eT, eU, eV, kk, kl int32
	var km, eW, kn, ko, kp, kq, eX, eY, eZ, e0, kr, am, e1, ks, e2, kt int32
	var ku, kv, kw, kx, an, aU, e3, e4, e5, e6, ky, e7, kz, P, e8, kA int32
	var e9, kB, kC, kD, kE, kF, ao, kG, fa, fb, fc, bC, fd, kH, ap, fe int32
	var kI, ff, kJ, kK, kL, kM, kN, bD, bE, bF, aV, kO, fg, fh, fi, kP int32
	var fj, kQ, Q, fk, kR, fl, kS, kT, kU, kV, fm, fn, fo, fp, fq, fr int32
	var fs, kW, ft, kX, R, fu, kY, fv, kZ, k0, k1, k2, k3, u, fw, g int32
	var k4, fx, k5, k6, k7, k8, aq, bG, bH, k9, la, fy, ar, lb, fz, as int32
	var aW, S, lc, ld, bI, le, fA, bJ, fB, fC, lf, aX, bK, aY, lg, lh int32
	var li, fD, lj, lk, ll, lm, ln, lo, lp, lq, bL, lr, ls, fE, lt, fF int32
	var fG, lu, fH, fI, q, at, bM, fJ, lv, lw, au, bN, fK, lx, fL, bO int32
	var fM, aZ, a0, ly, fN, lz, lA, fO, bP, fP, bQ, av, lB, fQ, lC, fR int32
	var T, lD, lE, bR, lF, lG, lH, a1, a2, lI, bS, lJ, lK, fS, lL, lM int32
	var lN, lO, lP, lQ, lR, lS, bT, lT, lU, fT, lV, fU, fV, lW, fW, fX int32
	var lX, fY, lY, bU, fZ, a3, bV, bW, U, V, a4, aw, f0, bX, f1, lZ int32
	var f2, l4, l5, f3, l6, f4, f5, l7, l8, f6, bY, f7, f8, f9, l9, a5 int32
	var bZ, a6, ma, mb, mc, ga, md, b0, b1, me, gb, mf, mg, mh, mi, mj int32
	var mk, ml, mm, gc, gd, mn, mo, ge, b2, mp, gf, mq, mr, ms, mt, mu int32
	var ax, mv, mw, mx, my, mz, gg, mA, mB, b3, W, gh, mC, ay, gi, gj int32
	var mD, mE, mF, mG, mH, mI, mJ, mK, mL, gk, mM, mN, mO, mP, gl, gm int32
	var mQ, b4, mR, gn, gp, gq, gr, mS, az, gs, mT, gt, mU, mV, mW, mX int32
	var mY, mZ, m0, X, Y, m1, m2, gu, m3, m4, m5, m6, b5, m7 int32
	var m8, m9, na, nb, nc int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = gy, gO, hg, ib, iv, iz, iH, iN, iT, i4, jd, jA, kn, kp, le, lk
	_, _, _, _ = lF, lM, mg, mE
	b6 = 0
	gv = m.G0
	c = gv - 48
	m.G0 = c
	m.StepsLeft = b - 1
	gw = Fn4505(m)
	a = m.M
	b = m.StepsLeft
	gx = m.ExcPending
	if gx != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l0))) = gw
	aA = *(*int32)(unsafe.Add(a, _consts[0]))
	if aA == 0 {
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, _consts[1]))
	if Z != 0 {
		goto ac
	}
ad:
	if l1 == 0 {
		goto ae
	}
	hi = *(*int32)(unsafe.Add(a, uint32(aA)+32))
	cJ = hi
	cK = aA
af:
	cL = l2 & 2
	cM = 0
	y = cK
	ab = cM
	n = cM
	ac = cJ
	ad = b6
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = ac
	ae = ab
	bj = 0
	aF = ad
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bk = 0
	if base.B2i32(k == bk)|base.B2i32(base.B2i32(l3 == bk)|base.B2i32(aF < l3) == bk) != 0 {
		goto c
	}
	cN = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if cN == 0 {
		goto ah
	}
	e = k
	bn = cN
ai:
	cR = *(*int32)(unsafe.Add(a, uint32(e)+24))
	o = *(*int32)(unsafe.Add(a, uint32(e)+32))
	if o == 0 {
		goto aj
	}
	if cR&16777216 == 0 {
		bq = bn
		i = o
		goto t
	}
	hu = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if hu != 0 {
		aG = o
		goto i
	}
	hv = int32(*(*uint8)(unsafe.Add(a, uint32(o)+24)))
	if hv != 8 {
		aG = o
		goto i
	}
	cS = *(*int32)(unsafe.Add(a, uint32(o)+16))
	hw = *(*int32)(unsafe.Add(a, uint32(cS)+16))
	hx = *(*int32)(unsafe.Add(a, _consts[2]))
	if hw != hx {
		aG = o
		goto i
	}
	bo = o + 32
	bp = cS
	cT = bo
	s = bp
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	hy = *(*int32)(unsafe.Add(a, uint32(s)+128))
	hz = *(*int32)(unsafe.Add(a, uint32(hy)+128))
	if hz != 0 {
		goto al
	}
	hC = *(*int32)(unsafe.Add(a, uint32(s)+48))
	*(*int32)(unsafe.Add(a, uint32(hC)+32)) = cU
	hD = *(*int32)(unsafe.Add(a, uint32(s)+48))
	aG = hD
i:
	hE = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bq = hE
	i = aG
t:
	hF = int32(*(*uint8)(unsafe.Add(a, uint32(bq))))
	if hF == 1 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(e)))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(j)+24)))
	if ag&252 != 204 {
		goto b
	}
	cV = 0
	hG = base.B2i32(ag == 204)
	if ag == 204 {
		goto u
	}
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(j)+25)))
	cX = j + 4
	cY = 0
	if base.I32_popcnt(cW) != 1 {
		br = cY
		goto v
	}
	switch base.I32_ctz(cW) {
	case 0:
		goto am
	case 1, 2, 3:
		goto an
	default:
		br = cY
	}
v:
	cZ = br
ao:
	hJ = int32(*(*uint8)(unsafe.Add(a, uint32(cZ)+8)))
	if hJ == 0 {
		goto b
	}
	if uint32(ag) < 206 {
		goto u
	}
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+26)))
	c1 = j + 8
	c2 = 0
	if base.I32_popcnt(c0) != 1 {
		bs = c2
		goto w
	}
	switch base.I32_ctz(c0) {
	case 0:
		goto ap
	case 1, 2, 3:
		goto aq
	default:
		bs = c2
	}
w:
	c3 = bs
ar:
	hM = int32(*(*uint8)(unsafe.Add(a, uint32(c3)+8)))
	if hM == 0 {
		goto b
	}
	if ag == 207 {
		goto as
	}
	c8 = cV
at:
	c9 = c8
	da = 1
au:
	hQ = *(*int32)(unsafe.Add(a, _consts[3]))
	hR = *(*int32)(unsafe.Add(a, uint32(j)+16))
	db = *(*int32)(unsafe.Add(a, uint32(hQ+hR<<2)))
	if y != 0 {
		goto av
	}
aw:
	m.StepsLeft = b - 1
	f = Fn4505(m)
	a = m.M
	b = m.StepsLeft
	hT = m.ExcPending
	if hT != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4516(m, f)
	a = m.M
	b = m.StepsLeft
	hU = m.ExcPending
	if hU != 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(db)+8))
	*(*int32)(unsafe.Add(a, uint32(c))) = ah
	hV = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+4)))
	if hV&64 != 0 {
		goto ax
	}
	hW = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = hW + 1
	dd = 262
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = dd
	hX = *(*int32)(unsafe.Add(a, uint32(c)))
	de = hX
	df = dd
ay:
	hY = *(*int32)(unsafe.Add(a, _consts[4]))
	dg = *(*int32)(unsafe.Add(a, uint32(hY)+8))
	dh = *(*int32)(unsafe.Add(a, uint32(f)+20))
	di = 1
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = dh + di
	hZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dj = dh * 24
	h0 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	z = dj + h0
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = dg
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = df
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = hZ
	*(*int32)(unsafe.Add(a, uint32(z))) = de
	dk = *(*int32)(unsafe.Add(a, uint32(dg)+8))
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = dk
	h1 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	dl = (dk | h1) << 2
	h2 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	h3 = *(*int32)(unsafe.Add(a, uint32(dl+h2)))
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = h3
	h4 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(h4+dl))) = dj
	h5 = *(*int32)(unsafe.Add(a, uint32(f)+24))
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = h5 + di
	aH = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if aH == 0 {
		goto j
	}
	h6 = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
	if h6 == 1 {
		goto j
	}
	ai = *(*int32)(unsafe.Add(a, uint32(aH)+104))
	dm = *(*int32)(unsafe.Add(a, uint32(e)))
	h7 = int32(*(*uint8)(unsafe.Add(a, uint32(dm)+24)))
	if h7 == 149 {
		goto az
	}
	bu = dm + 20
x:
	*(*int32)(unsafe.Add(a, uint32(c))) = ai
	do = *(*int32)(unsafe.Add(a, uint32(bu)))
	h8 = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+4)))
	if h8&64 == 0 {
		goto aA
	}
	dp = ai
	bv = 6
aB:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bv
	ib = 12714052
	ic = *(*int32)(unsafe.Add(a, _consts[4]))
	dq = *(*int32)(unsafe.Add(a, uint32(ic)))
	dr = *(*int32)(unsafe.Add(a, uint32(f)+20))
	aI = 1
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = dr + aI
	id = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ds = 24
	dt = dr * ds
	ie = *(*int32)(unsafe.Add(a, uint32(f)+16))
	A = dt + ie
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = dq
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = bv
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = id
	*(*int32)(unsafe.Add(a, uint32(A))) = dp
	du = *(*int32)(unsafe.Add(a, uint32(dq)+8))
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = du
	ig = *(*int32)(unsafe.Add(a, uint32(f)+12))
	dv = 2
	dw = (du | ig) << (uint(dv) % 32)
	ih = *(*int32)(unsafe.Add(a, uint32(f)+16))
	ii = *(*int32)(unsafe.Add(a, uint32(dw+ih)))
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = ii
	ij = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(ij+dw))) = dt
	ik = *(*int32)(unsafe.Add(a, uint32(f)+24))
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = ik + aI
	dx = 4
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = dx
	il = *(*int32)(unsafe.Add(a, _consts[4]))
	dy = *(*int32)(unsafe.Add(a, uint32(il)+4))
	dz = *(*int32)(unsafe.Add(a, uint32(f)+20))
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = dz + aI
	*(*int32)(unsafe.Add(a, uint32(c))) = do
	im = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dA = dz * ds
	in = *(*int32)(unsafe.Add(a, uint32(f)+16))
	B = dA + in
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = dy
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = dx
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = im
	*(*int32)(unsafe.Add(a, uint32(B))) = do
	dB = *(*int32)(unsafe.Add(a, uint32(dy)+8))
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = dB
	io = *(*int32)(unsafe.Add(a, uint32(f)+12))
	dC = (dB | io) << (uint(dv) % 32)
	ip = *(*int32)(unsafe.Add(a, uint32(f)+16))
	iq = *(*int32)(unsafe.Add(a, uint32(dC+ip)))
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = iq
	ir = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(ir+dC))) = dA
	is = *(*int32)(unsafe.Add(a, uint32(f)+24))
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = is + aI
	if ae == 0 {
		goto j
	}
	it = *(*int32)(unsafe.Add(a, _consts[4]))
	iu = *(*int32)(unsafe.Add(a, uint32(it)))
	m.StepsLeft = b - 1
	iv = Fn4559(m, ae, iu)
	a = m.M
	b = m.StepsLeft
	iw = m.ExcPending
	if iw != 0 {
		goto a
	}
	ix = *(*int32)(unsafe.Add(a, _consts[4]))
	iy = *(*int32)(unsafe.Add(a, uint32(ix)+4))
	m.StepsLeft = b - 1
	iz = Fn4559(m, ae, iy)
	a = m.M
	b = m.StepsLeft
	iA = m.ExcPending
	if iA != 0 {
		goto a
	}
j:
	if cL == 0 {
		goto aC
	}
aD:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	i3 = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	i4 = Fn4552(m, i3, c)
	a = m.M
	b = m.StepsLeft
	i5 = m.ExcPending
	if i5 != 0 {
		goto a
	}
b:
	m.StepsLeft = b - 1
	d = Fn4505(m)
	a = m.M
	b = m.StepsLeft
	i6 = m.ExcPending
	if i6 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4516(m, d)
	a = m.M
	b = m.StepsLeft
	i7 = m.ExcPending
	if i7 != 0 {
		goto a
	}
	if i == 0 {
		goto k
	}
	aM = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if aM == 0 {
		goto k
	}
	i8 = int32(*(*uint8)(unsafe.Add(a, uint32(aM))))
	if i8 == 1 {
		goto k
	}
	E = *(*int32)(unsafe.Add(a, uint32(aM)+104))
	dW = *(*int32)(unsafe.Add(a, uint32(i)))
	i9 = int32(*(*uint8)(unsafe.Add(a, uint32(dW)+24)))
	if i9 == 149 {
		goto aE
	}
	bz = dW + 20
y:
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	dY = *(*int32)(unsafe.Add(a, uint32(bz)))
	ja = int32(*(*uint8)(unsafe.Add(a, uint32(E)+4)))
	if ja&64 != 0 {
		goto aF
	}
	jb = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(E))) = jb + 1
	d0 = 262
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d0
	jc = *(*int32)(unsafe.Add(a, uint32(c)))
	d1 = d0
	d2 = jc
aG:
	jd = 12714052
	je = *(*int32)(unsafe.Add(a, _consts[4]))
	d3 = *(*int32)(unsafe.Add(a, uint32(je)))
	d4 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aN = 1
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = d4 + aN
	jf = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d5 = 24
	d6 = d4 * d5
	jg = *(*int32)(unsafe.Add(a, uint32(d)+16))
	F = d6 + jg
	*(*int32)(unsafe.Add(a, uint32(F)+20)) = d3
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = d1
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = jf
	*(*int32)(unsafe.Add(a, uint32(F))) = d2
	d7 = *(*int32)(unsafe.Add(a, uint32(d3)+8))
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = d7
	jh = *(*int32)(unsafe.Add(a, uint32(d)+12))
	d8 = 2
	d9 = (d7 | jh) << (uint(d8) % 32)
	ji = *(*int32)(unsafe.Add(a, uint32(d)+16))
	jj = *(*int32)(unsafe.Add(a, uint32(d9+ji)))
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = jj
	jk = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(jk+d9))) = d6
	jl = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = jl + aN
	ea = 4
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ea
	jm = *(*int32)(unsafe.Add(a, _consts[4]))
	eb = *(*int32)(unsafe.Add(a, uint32(jm)+4))
	ec = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = ec + aN
	*(*int32)(unsafe.Add(a, uint32(c))) = dY
	jn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ed = ec * d5
	jo = *(*int32)(unsafe.Add(a, uint32(d)+16))
	G = ed + jo
	*(*int32)(unsafe.Add(a, uint32(G)+20)) = eb
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = ea
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = jn
	*(*int32)(unsafe.Add(a, uint32(G))) = dY
	ee = *(*int32)(unsafe.Add(a, uint32(eb)+8))
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = ee
	jp = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ef = (ee | jp) << (uint(d8) % 32)
	jq = *(*int32)(unsafe.Add(a, uint32(d)+16))
	jr = *(*int32)(unsafe.Add(a, uint32(ef+jq)))
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = jr
	js = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(js+ef))) = ed
	jt = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = jt + aN
	p = E
l:
	if bj != 0 {
		goto z
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(e)+12))
	L = *(*int32)(unsafe.Add(a, uint32(aQ)+8))
	if L == 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = L
	jS = int32(*(*uint8)(unsafe.Add(a, uint32(L)+4)))
	if jS&64 != 0 {
		goto aH
	}
	jT = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(L))) = jT + 1
	ez = 262
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ez
	jU = *(*int32)(unsafe.Add(a, uint32(c)))
	eA = jU
	eB = ez
aI:
	jV = *(*int32)(unsafe.Add(a, _consts[4]))
	eC = *(*int32)(unsafe.Add(a, uint32(jV)+8))
	eD = *(*int32)(unsafe.Add(a, uint32(d)+20))
	eE = 1
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = eD + eE
	jW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eF = eD * 24
	jX = *(*int32)(unsafe.Add(a, uint32(d)+16))
	N = eF + jX
	*(*int32)(unsafe.Add(a, uint32(N)+20)) = eC
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = eB
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = jW
	*(*int32)(unsafe.Add(a, uint32(N))) = eA
	eG = *(*int32)(unsafe.Add(a, uint32(eC)+8))
	*(*int32)(unsafe.Add(a, uint32(N)+16)) = eG
	jY = *(*int32)(unsafe.Add(a, uint32(d)+12))
	eH = (eG | jY) << 2
	jZ = *(*int32)(unsafe.Add(a, uint32(d)+16))
	j0 = *(*int32)(unsafe.Add(a, uint32(eH+jZ)))
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = j0
	j1 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(j1+eH))) = eF
	j2 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = j2 + eE
	j3 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+24)))
	if j3 == 8 {
		goto aJ
	}
	eM = *(*int32)(unsafe.Add(a, uint32(aQ)+12))
	if eM == 0 {
		goto aK
	}
	ak = *(*int32)(unsafe.Add(a, uint32(eM)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = ak
	eN = 28
	eO = 12
	kc = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+4)))
	if kc&64 != 0 {
		bD = ak
		bE = eN
		bF = eO
		aV = 6
		goto A
	}
	kd = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = kd + 1
	ke = *(*int32)(unsafe.Add(a, uint32(c)))
	bD = ke
	bE = eN
	bF = eO
	aV = 262
A:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aV
	kO = *(*int32)(unsafe.Add(a, _consts[4]))
	fg = *(*int32)(unsafe.Add(a, uint32(kO+bF)))
	fh = *(*int32)(unsafe.Add(a, uint32(d)+20))
	fi = 1
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = fh + fi
	kP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fj = fh * 24
	kQ = *(*int32)(unsafe.Add(a, uint32(d)+16))
	Q = fj + kQ
	*(*int32)(unsafe.Add(a, uint32(Q)+20)) = fg
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = aV
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = kP
	*(*int32)(unsafe.Add(a, uint32(Q))) = bD
	fk = *(*int32)(unsafe.Add(a, uint32(fg)+8))
	*(*int32)(unsafe.Add(a, uint32(Q)+16)) = fk
	kR = *(*int32)(unsafe.Add(a, uint32(d)+12))
	fl = (fk | kR) << 2
	kS = *(*int32)(unsafe.Add(a, uint32(d)+16))
	kT = *(*int32)(unsafe.Add(a, uint32(fl+kS)))
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = kT
	kU = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(kU+fl))) = fj
	kV = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = kV + fi
	fm = bE
aL:
	fn = *(*int32)(unsafe.Add(a, _consts[4]))
	fo = *(*int32)(unsafe.Add(a, uint32(fn+fm)))
	fp = *(*int32)(unsafe.Add(a, uint32(fn)+20))
	fq = *(*int32)(unsafe.Add(a, uint32(d)+20))
	fr = 1
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = fq + fr
	fs = 6
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = fs
	*(*int32)(unsafe.Add(a, uint32(c))) = fo
	kW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ft = fq * 24
	kX = *(*int32)(unsafe.Add(a, uint32(d)+16))
	R = ft + kX
	*(*int32)(unsafe.Add(a, uint32(R)+20)) = fp
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = fs
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = kW
	*(*int32)(unsafe.Add(a, uint32(R))) = fo
	fu = *(*int32)(unsafe.Add(a, uint32(fp)+8))
	*(*int32)(unsafe.Add(a, uint32(R)+16)) = fu
	kY = *(*int32)(unsafe.Add(a, uint32(d)+12))
	fv = (fu | kY) << 2
	kZ = *(*int32)(unsafe.Add(a, uint32(d)+16))
	k0 = *(*int32)(unsafe.Add(a, uint32(fv+kZ)))
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = k0
	k1 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(k1+fv))) = ft
	k2 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = k2 + fr
aK:
	if cL != 0 {
		goto m
	}
	k3 = int32(*(*uint8)(unsafe.Add(a, uint32(aQ))))
	if k3 == 4 {
		goto m
	}
	u = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if u != 0 {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 7
	fH = 10397548
	*(*int32)(unsafe.Add(a, uint32(c))) = fH
	b2 = fH
aN:
	mp = int32(*(*uint8)(unsafe.Add(a, uint32(e)+27)))
	if mp&8 == 0 {
		b4 = b2
		goto B
	}
	gf = *(*int32)(unsafe.Add(a, uint32(e)+12))
	mq = int32(*(*uint8)(unsafe.Add(a, uint32(gf)+5)))
	if mq&64 == 0 {
		b4 = b2
		goto B
	}
	mr = *(*int32)(unsafe.Add(a, uint32(gf)+20))
	ms = *(*int32)(unsafe.Add(a, uint32(e)+12))
	mt = *(*int32)(unsafe.Add(a, uint32(ms)+32))
	m.StepsLeft = b - 1
	mu = Fn245(m, mt, 8469610, 18, mr)
	a = m.M
	b = m.StepsLeft
	ax = *(*int32)(unsafe.Add(a, uint32(c)))
	mv = *(*int32)(unsafe.Add(a, uint32(ax)))
	if uint32(mv) < 2 {
		goto C
	}
	m.StepsLeft = b - 1
	mw = Fn4533(m, ax)
	a = m.M
	b = m.StepsLeft
	mx = m.ExcPending
	if mx != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(c))) = mw
	my = int32(*(*uint8)(unsafe.Add(a, uint32(ax)+4)))
	if my&64 != 0 {
		goto C
	}
	mz = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = mz - 1
C:
	gg = *(*int32)(unsafe.Add(a, uint32(e)+44))
	mA = *(*int32)(unsafe.Add(a, uint32(gg)+20))
	mB = *(*int32)(unsafe.Add(a, uint32(gg)+16))
	b3 = mA * 24
	W = mB
aO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if b3 != 0 {
		goto aP
	}
	mQ = *(*int32)(unsafe.Add(a, uint32(c)))
	b4 = mQ
B:
	mR = *(*int32)(unsafe.Add(a, _consts[4]))
	gn = *(*int32)(unsafe.Add(a, uint32(mR)+32))
	gp = *(*int32)(unsafe.Add(a, uint32(d)+20))
	gq = 1
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = gp + gq
	nc = *(*int64)(unsafe.Add(a, uint32(c)+4))
	gr = gp * 24
	mS = *(*int32)(unsafe.Add(a, uint32(d)+16))
	az = gr + mS
	*(*int32)(unsafe.Add(a, uint32(az)+20)) = gn
	*(*int64)(unsafe.Add(a, uint32(az)+4)) = nc
	*(*int32)(unsafe.Add(a, uint32(az))) = b4
	gs = *(*int32)(unsafe.Add(a, uint32(gn)+8))
	*(*int32)(unsafe.Add(a, uint32(az)+16)) = gs
	mT = *(*int32)(unsafe.Add(a, uint32(d)+12))
	gt = (gs | mT) << 2
	mU = *(*int32)(unsafe.Add(a, uint32(d)+16))
	mV = *(*int32)(unsafe.Add(a, uint32(gt+mU)))
	*(*int32)(unsafe.Add(a, uint32(az)+12)) = mV
	mW = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(mW+gt))) = gr
	mX = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = mX + gq
m:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	mY = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	mZ = Fn4554(m, mY, c)
	a = m.M
	b = m.StepsLeft
	m0 = m.ExcPending
	if m0 != 0 {
		goto a
	}
	if mZ == -1 {
		goto D
	}
	X = d
	Y = aF + 1
aQ:
	m1 = *(*int32)(unsafe.Add(a, _consts[5]))
	if m1 != 0 {
		goto c
	}
	m2 = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if base.B2i32(i == 0)|bj|base.B2i32(m2&196608 != 131072) != 0 {
		y = e
		ab = X
		n = p
		ac = i
		ad = Y
		goto d
	}
	gu = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if gu == 0 {
		y = e
		ab = X
		n = p
		ac = i
		ad = Y
		goto d
	}
	m3 = int32(*(*uint8)(unsafe.Add(a, uint32(gu))))
	if m3 == 1 {
		y = e
		ab = X
		n = p
		ac = i
		ad = Y
		goto d
	}
	m4 = *(*int32)(unsafe.Add(a, uint32(i)))
	m5 = int32(*(*uint8)(unsafe.Add(a, uint32(m4)+24)))
	if m5 != 73 {
		y = e
		ab = X
		n = p
		ac = i
		ad = Y
		goto d
	}
	k = e
	ae = X
	bj = 1
	aF = Y
	goto ag
a:
	m.StepsLeft = b
	return
c:
	m.G0 = c + 48
	m.StepsLeft = b
	return
ac:
	b7 = *(*int32)(unsafe.Add(a, _consts[6]))
	gy = 12717156
	*(*int64)(unsafe.Add(a, _consts[1])) = -4294967296
	b8 = *(*int32)(unsafe.Add(a, _consts[1]))
	if b8 != 0 {
		goto aR
	}
	b9 = 12716208
aS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(b9)))
	if a7 == 0 {
		goto aT
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)+12))
	if a8 != 0 {
		goto aU
	}
aV:
	b9 = a7 + 32
	goto aS
E:
	cb = *(*int32)(unsafe.Add(a, _consts[6]))
	if cb == -1 {
		goto aW
	}
	ce = cb
aX:
	aD = ce
aY:
	if l == 0 {
		goto F
	}
	if Z == l {
		goto aZ
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l)+12))
	gH = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	if bb != gH {
		goto G
	}
	cf = 16
	bc = 0
	if bb == bc {
		bg = bc
		goto H
	}
	bd = l + cf
	be = Z + cf
	cg = bb
a0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(bd))))
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(be))))
	if ch == ci {
		goto a1
	}
	bg = ch - ci
H:
	ck = base.B2i32(bg == 0)
a2:
	if ck == 0 {
		goto G
	}
	if aD == b7 {
		goto F
	}
G:
	m.StepsLeft = b - 1
	h = Fn4505(m)
	a = m.M
	b = m.StepsLeft
	gI = m.ExcPending
	if gI != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4516(m, h)
	a = m.M
	b = m.StepsLeft
	gJ = m.ExcPending
	if gJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	gK = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	if gK&64 != 0 {
		goto a3
	}
	gL = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = gL + 1
	gM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gN = *(*int32)(unsafe.Add(a, uint32(c)))
	cl = gN
	cm = gM
	bh = 262
a4:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bh
	gO = 12714052
	gP = *(*int32)(unsafe.Add(a, _consts[4]))
	cn = *(*int32)(unsafe.Add(a, uint32(gP)))
	co = *(*int32)(unsafe.Add(a, uint32(h)+20))
	aE = 1
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = co + aE
	cp = 24
	cq = co * cp
	gQ = *(*int32)(unsafe.Add(a, uint32(h)+16))
	v = cq + gQ
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = cn
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = bh
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = cm
	*(*int32)(unsafe.Add(a, uint32(v))) = cl
	cr = *(*int32)(unsafe.Add(a, uint32(cn)+8))
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = cr
	gR = *(*int32)(unsafe.Add(a, uint32(h)+12))
	cs = 2
	ct = (cr | gR) << (uint(cs) % 32)
	gS = *(*int32)(unsafe.Add(a, uint32(h)+16))
	gT = *(*int32)(unsafe.Add(a, uint32(ct+gS)))
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = gT
	gU = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(gU+ct))) = cq
	gV = *(*int32)(unsafe.Add(a, uint32(h)+24))
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = gV + aE
	cu = 4
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = cu
	gW = *(*int32)(unsafe.Add(a, _consts[4]))
	cv = *(*int32)(unsafe.Add(a, uint32(gW)+4))
	cw = *(*int32)(unsafe.Add(a, uint32(h)+20))
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = cw + aE
	*(*int32)(unsafe.Add(a, uint32(c))) = aD
	gX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cx = cw * cp
	gY = *(*int32)(unsafe.Add(a, uint32(h)+16))
	w = cx + gY
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = cv
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = cu
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = gX
	*(*int32)(unsafe.Add(a, uint32(w))) = aD
	cy = *(*int32)(unsafe.Add(a, uint32(cv)+8))
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = cy
	gZ = *(*int32)(unsafe.Add(a, uint32(h)+12))
	cz = (cy | gZ) << (uint(cs) % 32)
	g0 = *(*int32)(unsafe.Add(a, uint32(h)+16))
	g1 = *(*int32)(unsafe.Add(a, uint32(cz+g0)))
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = g1
	g2 = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(g2+cz))) = cx
	g3 = *(*int32)(unsafe.Add(a, uint32(h)+24))
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = g3 + aE
	cA = *(*int32)(unsafe.Add(a, _consts[4]))
	aa = *(*int32)(unsafe.Add(a, uint32(cA)+332))
	*(*int32)(unsafe.Add(a, uint32(c))) = aa
	g4 = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+4)))
	if g4&64 == 0 {
		goto a5
	}
	cB = aa
	cC = cA
	bi = 6
a6:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bi
	cD = *(*int32)(unsafe.Add(a, uint32(cC)+8))
	cE = *(*int32)(unsafe.Add(a, uint32(h)+20))
	cF = 1
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = cE + cF
	g8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cG = cE * 24
	g9 = *(*int32)(unsafe.Add(a, uint32(h)+16))
	x = cG + g9
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = cD
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = bi
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = g8
	*(*int32)(unsafe.Add(a, uint32(x))) = cB
	cH = *(*int32)(unsafe.Add(a, uint32(cD)+8))
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = cH
	ha = *(*int32)(unsafe.Add(a, uint32(h)+12))
	cI = (cH | ha) << 2
	hb = *(*int32)(unsafe.Add(a, uint32(h)+16))
	hc = *(*int32)(unsafe.Add(a, uint32(cI+hb)))
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = hc
	hd = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(hd+cI))) = cG
	he = *(*int32)(unsafe.Add(a, uint32(h)+24))
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = he + cF
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	hf = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	hg = Fn4552(m, hf, c)
	a = m.M
	b = m.StepsLeft
	hh = m.ExcPending
	if hh != 0 {
		goto a
	}
F:
	*(*int32)(unsafe.Add(a, _consts[6])) = b7
	*(*int32)(unsafe.Add(a, _consts[1])) = Z
	goto ad
aR:
	ca = b8
a7:
	l = ca
	goto E
a8:
	gA = *(*int32)(unsafe.Add(a, uint32(a8)+104))
	ca = gA
	goto a7
aT:
	l = 0
	goto E
aU:
	gz = int32(*(*uint8)(unsafe.Add(a, uint32(a8))))
	if gz != 1 {
		goto a8
	}
	goto aV
aW:
	cc = 12716208
a9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aB = *(*int32)(unsafe.Add(a, uint32(cc)))
	if aB == 0 {
		goto ba
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	if a9 != 0 {
		goto bb
	}
bc:
	cc = aB + 32
	goto a9
bd:
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	if aC == 0 {
		goto be
	}
	gD = *(*int32)(unsafe.Add(a, _consts[7]))
	if gD == 0 {
		goto n
	}
	gE = int32(*(*uint8)(unsafe.Add(a, uint32(aC)+24)))
	if gE != 149 {
		goto n
	}
	gF = *(*int32)(unsafe.Add(a, uint32(aC)+20))
	if gF != 0 {
		goto n
	}
	cd = *(*int32)(unsafe.Add(a, _consts[8]))
	if cd != 0 {
		ba = cd
		goto I
	}
n:
	ba = aC
I:
	gG = *(*int32)(unsafe.Add(a, uint32(ba)+20))
	ce = gG
	goto aX
ba:
	aD = 0
	goto aY
bb:
	gB = int32(*(*uint8)(unsafe.Add(a, uint32(a9))))
	if gB != 1 {
		goto bd
	}
	goto bc
be:
	gC = *(*int32)(unsafe.Add(a, uint32(a9)+68))
	ba = gC
	goto I
aZ:
	ck = 1
	goto a2
a1:
	bf = 1
	cj = cg - bf
	if cj != 0 {
		bd = bd + bf
		be = be + bf
		cg = cj
		goto a0
	}
	bg = bc
	goto H
a3:
	cl = l
	cm = b6
	bh = 6
	goto a4
a5:
	g5 = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = g5 + 1
	g6 = *(*int32)(unsafe.Add(a, _consts[4]))
	g7 = *(*int32)(unsafe.Add(a, uint32(c)))
	cB = g7
	cC = g6
	bi = 262
	goto a6
ae:
	cJ = aA
	cK = 0
	goto af
D:
	m.StepsLeft = b - 1
	Fn4565(m, d)
	a = m.M
	b = m.StepsLeft
	m7 = m.ExcPending
	if m7 != 0 {
		goto a
	}
	goto c
o:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b5
	goto D
bf:
	m.StepsLeft = b - 1
	Fn4647(m, c)
	a = m.M
	b = m.StepsLeft
	m6 = m.ExcPending
	if m6 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 10397548
	b5 = 7
	goto o
ah:
	hj = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if hj != 0 {
		af = k
		goto p
	}
	hk = int32(*(*uint8)(unsafe.Add(a, uint32(k)+24)))
	if hk != 8 {
		af = k
		goto p
	}
	cO = *(*int32)(unsafe.Add(a, uint32(k)+16))
	hl = *(*int32)(unsafe.Add(a, uint32(cO)+16))
	hm = *(*int32)(unsafe.Add(a, _consts[2]))
	if hl != hm {
		af = k
		goto p
	}
	bl = k + 32
	bm = cO
	cP = bl
	r = bm
bg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	hn = *(*int32)(unsafe.Add(a, uint32(r)+128))
	ho = *(*int32)(unsafe.Add(a, uint32(hn)+128))
	if ho != 0 {
		goto bh
	}
	hr = *(*int32)(unsafe.Add(a, uint32(r)+48))
	*(*int32)(unsafe.Add(a, uint32(hr)+32)) = cQ
	hs = *(*int32)(unsafe.Add(a, uint32(r)+48))
	af = hs
p:
	ht = *(*int32)(unsafe.Add(a, uint32(af)+12))
	e = af
	bn = ht
	goto ai
bh:
	hp = *(*int32)(unsafe.Add(a, uint32(r)+48))
	*(*int32)(unsafe.Add(a, uint32(hp)+32)) = cQ
	hq = *(*int32)(unsafe.Add(a, uint32(r)+128))
	bl = r + 48
	bm = hq
	cP = bl
	r = bm
	goto bg
aj:
	if cR&131072 == 0 {
		goto c
	}
	bq = bn
	i = 0
	goto t
al:
	hA = *(*int32)(unsafe.Add(a, uint32(s)+48))
	*(*int32)(unsafe.Add(a, uint32(hA)+32)) = cU
	hB = *(*int32)(unsafe.Add(a, uint32(s)+128))
	bo = s + 48
	bp = hB
	cT = bo
	s = bp
	goto ak
u:
	c9 = cV
	da = 0
	goto au
an:
	hI = *(*int32)(unsafe.Add(a, uint32(cX)))
	br = e + hI
	goto v
am:
	hH = *(*int32)(unsafe.Add(a, uint32(cX)))
	cZ = hH
	goto ao
aq:
	hL = *(*int32)(unsafe.Add(a, uint32(c1)))
	bs = e + hL
	goto w
ap:
	hK = *(*int32)(unsafe.Add(a, uint32(c1)))
	c3 = hK
	goto ar
as:
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+53)))
	c5 = j + 32
	c6 = 0
	if base.I32_popcnt(c4) != 1 {
		bt = c6
		goto J
	}
	switch base.I32_ctz(c4) {
	case 0:
		goto bi
	case 1, 2, 3:
		goto bj
	default:
		bt = c6
	}
J:
	c7 = bt
bk:
	hP = int32(*(*uint8)(unsafe.Add(a, uint32(c7)+8)))
	if hP == 0 {
		goto b
	}
	c8 = 1
	goto at
bj:
	hO = *(*int32)(unsafe.Add(a, uint32(c5)))
	bt = e + hO
	goto J
bi:
	hN = *(*int32)(unsafe.Add(a, uint32(c5)))
	c7 = hN
	goto bk
av:
	hS = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if hS == db {
		goto b
	}
	goto aw
ax:
	dc = 6
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = dc
	de = ah
	df = dc
	goto ay
az:
	dn = *(*int32)(unsafe.Add(a, _consts[8]))
	if dn == 0 {
		bu = aH + 112
		goto x
	}
	bu = dn + 20
	goto x
aA:
	h9 = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = h9 + 1
	ia = *(*int32)(unsafe.Add(a, uint32(c)))
	dp = ia
	bv = 262
	goto aB
aC:
	m.StepsLeft = b - 1
	C = Fn4505(m)
	a = m.M
	b = m.StepsLeft
	iB = m.ExcPending
	if iB != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4516(m, C)
	a = m.M
	b = m.StepsLeft
	iC = m.ExcPending
	if iC != 0 {
		goto a
	}
	if hG == 0 {
		goto bl
	}
bm:
	if da != 0 {
		goto bn
	}
bo:
	if c9 != 0 {
		goto bp
	}
bq:
	iV = *(*int32)(unsafe.Add(a, _consts[4]))
	dP = *(*int32)(unsafe.Add(a, uint32(iV)+32))
	dQ = *(*int32)(unsafe.Add(a, uint32(f)+20))
	dR = 1
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = dQ + dR
	dS = 775
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = dS
	*(*int32)(unsafe.Add(a, uint32(c))) = C
	iW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dT = dQ * 24
	iX = *(*int32)(unsafe.Add(a, uint32(f)+16))
	D = dT + iX
	*(*int32)(unsafe.Add(a, uint32(D)+20)) = dP
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = dS
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = iW
	*(*int32)(unsafe.Add(a, uint32(D))) = C
	dU = *(*int32)(unsafe.Add(a, uint32(dP)+8))
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = dU
	iY = *(*int32)(unsafe.Add(a, uint32(f)+12))
	dV = (dU | iY) << 2
	iZ = *(*int32)(unsafe.Add(a, uint32(f)+16))
	i0 = *(*int32)(unsafe.Add(a, uint32(dV+iZ)))
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = i0
	i1 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(i1+dV))) = dT
	i2 = *(*int32)(unsafe.Add(a, uint32(f)+24))
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = i2 + dR
	goto aD
bl:
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(j)+25)))
	dE = j + 4
	dF = 0
	if base.I32_popcnt(dD) != 1 {
		bw = dF
		goto K
	}
	switch base.I32_ctz(dD) {
	case 0:
		goto br
	case 1, 2, 3:
		goto bs
	default:
		bw = dF
	}
K:
	aJ = bw
bt:
	iF = int32(*(*uint8)(unsafe.Add(a, uint32(aJ)+9)))
	if iF != 0 {
		goto bu
	}
bv:
	m.StepsLeft = b - 1
	iH = Fn4552(m, C, aJ)
	a = m.M
	b = m.StepsLeft
	iI = m.ExcPending
	if iI != 0 {
		goto a
	}
	goto bm
bs:
	iE = *(*int32)(unsafe.Add(a, uint32(dE)))
	bw = e + iE
	goto K
br:
	iD = *(*int32)(unsafe.Add(a, uint32(dE)))
	aJ = iD
	goto bt
bu:
	dG = *(*int32)(unsafe.Add(a, uint32(aJ)))
	iG = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = iG + 1
	goto bv
bn:
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(j)+26)))
	dI = j + 8
	dJ = 0
	if base.I32_popcnt(dH) != 1 {
		bx = dJ
		goto L
	}
	switch base.I32_ctz(dH) {
	case 0:
		goto bw
	case 1, 2, 3:
		goto bx
	default:
		bx = dJ
	}
L:
	aK = bx
by:
	iL = int32(*(*uint8)(unsafe.Add(a, uint32(aK)+9)))
	if iL != 0 {
		goto bz
	}
bA:
	m.StepsLeft = b - 1
	iN = Fn4552(m, C, aK)
	a = m.M
	b = m.StepsLeft
	iO = m.ExcPending
	if iO != 0 {
		goto a
	}
	goto bo
bx:
	iK = *(*int32)(unsafe.Add(a, uint32(dI)))
	bx = e + iK
	goto L
bw:
	iJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	aK = iJ
	goto by
bz:
	dK = *(*int32)(unsafe.Add(a, uint32(aK)))
	iM = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = iM + 1
	goto bA
bp:
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(j)+53)))
	dM = j + 32
	dN = 0
	if base.I32_popcnt(dL) != 1 {
		by = dN
		goto M
	}
	switch base.I32_ctz(dL) {
	case 0:
		goto bB
	case 1, 2, 3:
		goto bC
	default:
		by = dN
	}
M:
	aL = by
bD:
	iR = int32(*(*uint8)(unsafe.Add(a, uint32(aL)+9)))
	if iR != 0 {
		goto bE
	}
bF:
	m.StepsLeft = b - 1
	iT = Fn4552(m, C, aL)
	a = m.M
	b = m.StepsLeft
	iU = m.ExcPending
	if iU != 0 {
		goto a
	}
	goto bq
bC:
	iQ = *(*int32)(unsafe.Add(a, uint32(dM)))
	by = e + iQ
	goto M
bB:
	iP = *(*int32)(unsafe.Add(a, uint32(dM)))
	aL = iP
	goto bD
bE:
	dO = *(*int32)(unsafe.Add(a, uint32(aL)))
	iS = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = iS + 1
	goto bF
k:
	H = i
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aO = 0
	if H == aO {
		p = aO
		goto l
	}
	bA = *(*int32)(unsafe.Add(a, uint32(H)+12))
	if bA == 0 {
		goto N
	}
	ju = int32(*(*uint8)(unsafe.Add(a, uint32(bA))))
	if ju != 1 {
		goto N
	}
	jv = int32(*(*uint8)(unsafe.Add(a, uint32(bA)+6)))
	if jv&4 == 0 {
		p = aO
		goto l
	}
N:
	I = *(*int32)(unsafe.Add(a, uint32(H)+32))
	if I == 0 {
		H = I
		goto q
	}
	bB = *(*int32)(unsafe.Add(a, uint32(I)+12))
	if bB == 0 {
		H = I
		goto q
	}
	jw = int32(*(*uint8)(unsafe.Add(a, uint32(bB))))
	if jw == 1 {
		H = I
		goto q
	}
	aj = *(*int32)(unsafe.Add(a, uint32(bB)+104))
	*(*int32)(unsafe.Add(a, uint32(c))) = aj
	jx = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+4)))
	if jx&64 != 0 {
		goto bG
	}
	jy = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = jy + 1
	eh = 262
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = eh
	jz = *(*int32)(unsafe.Add(a, uint32(c)))
	ei = jz
	ej = eh
bH:
	jA = 12714052
	jB = *(*int32)(unsafe.Add(a, _consts[4]))
	ek = *(*int32)(unsafe.Add(a, uint32(jB)))
	el = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aP = 1
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = el + aP
	jC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	em = 24
	en = el * em
	jD = *(*int32)(unsafe.Add(a, uint32(d)+16))
	J = en + jD
	*(*int32)(unsafe.Add(a, uint32(J)+20)) = ek
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = ej
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = jC
	*(*int32)(unsafe.Add(a, uint32(J))) = ei
	eo = *(*int32)(unsafe.Add(a, uint32(ek)+8))
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = eo
	jE = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ep = 2
	eq = (eo | jE) << (uint(ep) % 32)
	jF = *(*int32)(unsafe.Add(a, uint32(d)+16))
	jG = *(*int32)(unsafe.Add(a, uint32(eq+jF)))
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = jG
	jH = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(jH+eq))) = en
	jI = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = jI + aP
	jJ = *(*int32)(unsafe.Add(a, uint32(I)))
	er = 4
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = er
	jK = *(*int32)(unsafe.Add(a, _consts[4]))
	es = *(*int32)(unsafe.Add(a, uint32(jK)+4))
	et = *(*int32)(unsafe.Add(a, uint32(jJ)+20))
	eu = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = eu + aP
	*(*int32)(unsafe.Add(a, uint32(c))) = et
	jL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ev = eu * em
	jM = *(*int32)(unsafe.Add(a, uint32(d)+16))
	K = ev + jM
	*(*int32)(unsafe.Add(a, uint32(K)+20)) = es
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = er
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = jL
	*(*int32)(unsafe.Add(a, uint32(K))) = et
	ew = *(*int32)(unsafe.Add(a, uint32(es)+8))
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = ew
	jN = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ex = (ew | jN) << (uint(ep) % 32)
	jO = *(*int32)(unsafe.Add(a, uint32(d)+16))
	jP = *(*int32)(unsafe.Add(a, uint32(ex+jO)))
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = jP
	jQ = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(jQ+ex))) = ev
	jR = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = jR + aP
	p = aO
	goto l
aE:
	dX = *(*int32)(unsafe.Add(a, _consts[8]))
	if dX == 0 {
		bz = aM + 112
		goto y
	}
	bz = dX + 20
	goto y
aF:
	dZ = 6
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = dZ
	d1 = dZ
	d2 = E
	goto aG
bG:
	eg = 6
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = eg
	ei = aj
	ej = eg
	goto bH
e:
	goto bf
f:
	kG = *(*int32)(unsafe.Add(a, _consts[4]))
	fa = *(*int32)(unsafe.Add(a, uint32(kG)+12))
	fb = *(*int32)(unsafe.Add(a, uint32(d)+20))
	fc = 1
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = fb + fc
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ao
	bC = 24
	m8 = *(*int64)(unsafe.Add(a, uint32(c)))
	fd = fb * bC
	kH = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ap = fd + kH
	*(*int32)(unsafe.Add(a, uint32(ap)+20)) = fa
	*(*int32)(unsafe.Add(a, uint32(ap)+8)) = ao
	*(*int64)(unsafe.Add(a, uint32(ap))) = m8
	fe = *(*int32)(unsafe.Add(a, uint32(fa)+8))
	*(*int32)(unsafe.Add(a, uint32(ap)+16)) = fe
	kI = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ff = (fe | kI) << 2
	kJ = *(*int32)(unsafe.Add(a, uint32(d)+16))
	kK = *(*int32)(unsafe.Add(a, uint32(ff+kJ)))
	*(*int32)(unsafe.Add(a, uint32(ap)+12)) = kK
	kL = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(kL+ff))) = fd
	kM = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = kM + fc
	if l2&1 == 0 {
		fm = bC
		goto aL
	}
	kN = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = kN + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = t
	bD = t
	bE = bC
	bF = 16
	aV = 776
	goto A
O:
	ao = 6
	goto f
z:
	al = 0
	if i == al {
		O = al
		goto g
	}
	eP = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if eP == 0 {
		O = al
		goto g
	}
	kf = int32(*(*uint8)(unsafe.Add(a, uint32(eP))))
	if kf == 1 {
		O = al
		goto g
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(i)))
	kg = int32(*(*uint8)(unsafe.Add(a, uint32(eQ)+24)))
	if kg != 73 {
		O = al
		goto g
	}
	kh = *(*int32)(unsafe.Add(a, uint32(eQ)+16))
	O = kh
g:
	if base.I32_popcnt(O) != 1 {
		goto bI
	}
	switch base.I32_ctz(O) {
	case 0:
		goto bJ
	case 1:
		aT = 60
		goto h
	case 2:
		goto bK
	case 3:
		goto bL
	case 4:
		goto bM
	default:
	}
bI:
	if p == 0 {
		goto bN
	}
	eS = *(*int32)(unsafe.Add(a, _consts[4]))
	kj = *(*int32)(unsafe.Add(a, uint32(eS)+40))
	an = kj
	aU = eS
r:
	e3 = 6
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e3
	e4 = *(*int32)(unsafe.Add(a, uint32(aU)+8))
	e5 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	e6 = 1
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = e5 + e6
	*(*int32)(unsafe.Add(a, uint32(c))) = an
	ky = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e7 = e5 * 24
	kz = *(*int32)(unsafe.Add(a, uint32(d)+16))
	P = e7 + kz
	*(*int32)(unsafe.Add(a, uint32(P)+20)) = e4
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = e3
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = ky
	*(*int32)(unsafe.Add(a, uint32(P))) = an
	e8 = *(*int32)(unsafe.Add(a, uint32(e4)+8))
	*(*int32)(unsafe.Add(a, uint32(P)+16)) = e8
	kA = *(*int32)(unsafe.Add(a, uint32(d)+12))
	e9 = (e8 | kA) << 2
	kB = *(*int32)(unsafe.Add(a, uint32(d)+16))
	kC = *(*int32)(unsafe.Add(a, uint32(e9+kB)))
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = kC
	kD = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(kD+e9))) = e7
	kE = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = kE + e6
	goto m
aH:
	ey = 6
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ey
	eA = L
	eB = ey
	goto aI
aJ:
	t = *(*int32)(unsafe.Add(a, uint32(e)+16))
	eI = *(*int32)(unsafe.Add(a, uint32(aQ)+12))
	if eI != 0 {
		goto bO
	}
	j6 = *(*int32)(unsafe.Add(a, uint32(t)+20))
	eJ = *(*int32)(unsafe.Add(a, uint32(j6)+68))
	if eJ == 161 {
		goto bP
	}
	m.StepsLeft = b - 1
	eK = m.T0[eJ].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	b = m.StepsLeft
	ka = m.ExcPending
	if ka != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = eK
	kb = int32(*(*uint8)(unsafe.Add(a, uint32(eK)+4)))
	if kb&64 != 0 {
		goto bQ
	}
	eL = 262
bR:
	ao = eL
	goto f
bO:
	aR = *(*int32)(unsafe.Add(a, uint32(eI)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = aR
	j4 = int32(*(*uint8)(unsafe.Add(a, uint32(aR)+4)))
	if j4&64 != 0 {
		goto O
	}
	j5 = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = j5 + 1
	ao = 262
	goto f
bP:
	j7 = *(*int32)(unsafe.Add(a, uint32(t)+16))
	aS = *(*int32)(unsafe.Add(a, uint32(j7)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = aS
	j8 = int32(*(*uint8)(unsafe.Add(a, uint32(aS)+4)))
	if j8&64 != 0 {
		goto O
	}
	j9 = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = j9 + 1
	ao = 262
	goto f
bQ:
	eL = 6
	goto bR
bN:
	m.StepsLeft = b - 1
	Fn4565(m, d)
	a = m.M
	b = m.StepsLeft
	kF = m.ExcPending
	if kF != 0 {
		goto a
	}
	X = ae
	Y = aF
	goto aQ
h:
	eT = *(*int32)(unsafe.Add(a, _consts[4]))
	eU = *(*int32)(unsafe.Add(a, uint32(eT+aT)))
	if n == 0 {
		an = eU
		aU = eT
		goto r
	}
	m.StepsLeft = b - 1
	eV = Fn4505(m)
	a = m.M
	b = m.StepsLeft
	kk = m.ExcPending
	if kk != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	kl = int32(*(*uint8)(unsafe.Add(a, uint32(n)+4)))
	if kl&64 != 0 {
		goto bS
	}
	km = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = km + 1
	eW = 262
bT:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = eW
	m.StepsLeft = b - 1
	kn = Fn4552(m, eV, c)
	a = m.M
	b = m.StepsLeft
	ko = m.ExcPending
	if ko != 0 {
		goto a
	}
	kp = 12714052
	kq = *(*int32)(unsafe.Add(a, _consts[4]))
	eX = *(*int32)(unsafe.Add(a, uint32(kq)+32))
	eY = *(*int32)(unsafe.Add(a, uint32(d)+20))
	eZ = 1
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = eY + eZ
	e0 = eY * 24
	kr = *(*int32)(unsafe.Add(a, uint32(d)+16))
	am = e0 + kr
	*(*int32)(unsafe.Add(a, uint32(am)+20)) = eX
	*(*int32)(unsafe.Add(a, uint32(am)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(am))) = eV
	e1 = *(*int32)(unsafe.Add(a, uint32(eX)+8))
	*(*int32)(unsafe.Add(a, uint32(am)+16)) = e1
	ks = *(*int32)(unsafe.Add(a, uint32(d)+12))
	e2 = (e1 | ks) << 2
	kt = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ku = *(*int32)(unsafe.Add(a, uint32(e2+kt)))
	*(*int32)(unsafe.Add(a, uint32(am)+12)) = ku
	kv = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(kv+e2))) = e0
	kw = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = kw + eZ
	kx = *(*int32)(unsafe.Add(a, _consts[4]))
	an = eU
	aU = kx
	goto r
bL:
	aT = 64
	goto h
bM:
	aT = 72
	goto h
bK:
	aT = 68
	goto h
bJ:
	eR = *(*int32)(unsafe.Add(a, _consts[4]))
	ki = *(*int32)(unsafe.Add(a, uint32(eR)+56))
	an = ki
	aU = eR
	goto r
bS:
	eW = 6
	goto bT
P:
	bW = bV + u - bU
	U = 0
	V = bU
	a4 = 0 - bV
bU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if V != u {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = bW
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = 0
	l7 = *(*int32)(unsafe.Add(a, uint32(g)+20))
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = bW
	l8 = *(*int32)(unsafe.Add(a, uint32(g)+24))
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = l8 + (bW - l7)
	f6 = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(f6)+24)) = u
	b2 = f6
	goto aN
Q:
	bU = 0
	fZ = bG
	a3 = e + 48
	bV = aq
	goto P
R:
	fX = *(*int32)(unsafe.Add(a, uint32(e)+12))
	lX = *(*int32)(unsafe.Add(a, uint32(fX)+60))
	fY = 4
	lY = *(*int32)(unsafe.Add(a, uint32(fX)+44))
	bU = ar
	fZ = fW
	a3 = e + lX<<(uint(fY)%32) + lY<<(uint(fY)%32) + 48
	bV = ar + aq
	goto P
bW:
	fI = 0
	q = bG
	at = fI
	bM = fI
bX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ar == at {
		goto bY
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(e)+36))
	lv = *(*int32)(unsafe.Add(a, uint32(e)+12))
	lw = *(*int32)(unsafe.Add(a, uint32(lv)+80))
	au = *(*int32)(unsafe.Add(a, uint32(lw+bM)))
	bN = *(*int32)(unsafe.Add(a, uint32(fJ)+16))
	fK = *(*int32)(unsafe.Add(a, uint32(au)+8))
	lx = *(*int32)(unsafe.Add(a, uint32(fJ)+12))
	fL = *(*int32)(unsafe.Add(a, uint32(bN+(fK|lx)<<2)))
	if fL == -1 {
		goto S
	}
	bO = fL + bN
	fM = *(*int32)(unsafe.Add(a, uint32(bO)+20))
	if fM == au {
		bQ = bO
		goto T
	}
	aZ = bO
	a0 = fM
bZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ly = *(*int32)(unsafe.Add(a, uint32(aZ)+16))
	if base.B2i32(a0 == 0)|base.B2i32(ly != fK) != 0 {
		goto U
	}
	fN = *(*int32)(unsafe.Add(a, uint32(a0)+12))
	lz = *(*int32)(unsafe.Add(a, uint32(au)+12))
	if fN != lz {
		goto U
	}
	m.StepsLeft = b - 1
	lA = Fn10583(m, a0+16, au+16, fN)
	a = m.M
	b = m.StepsLeft
	if lA == 0 {
		bQ = aZ
		goto T
	}
U:
	fO = *(*int32)(unsafe.Add(a, uint32(aZ)+12))
	if fO == -1 {
		goto S
	}
	bP = fO + bN
	fP = *(*int32)(unsafe.Add(a, uint32(bP)+20))
	if fP != au {
		aZ = bP
		a0 = fP
		goto bZ
	}
	bQ = bP
T:
	av = bQ
b0:
	if av == 0 {
		goto b1
	}
	lB = int32(*(*uint8)(unsafe.Add(a, uint32(av)+8)))
	if lB != 12 {
		T = av
		goto V
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(av)))
	lC = int32(*(*uint8)(unsafe.Add(a, uint32(fQ)+8)))
	if lC != 0 {
		goto b2
	}
	fR = 0
b3:
	T = fR
V:
	lD = *(*int32)(unsafe.Add(a, uint32(e)+12))
	lE = *(*int32)(unsafe.Add(a, uint32(lD)+32))
	m.StepsLeft = b - 1
	bR = Fn245(m, lE, 8469610, 18, at)
	a = m.M
	b = m.StepsLeft
	lF = base.B2i32(bR != 0)
	if T != 0 {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 1
	if bR != 0 {
		goto W
	}
	fT = 1
b5:
	lV = *(*int32)(unsafe.Add(a, uint32(c)+32))
	fU = fT
	fV = lV
b6:
	lW = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(q))) = fV
	*(*int32)(unsafe.Add(a, uint32(q+8))) = fU
	*(*int32)(unsafe.Add(a, uint32(q+4))) = lW
b7:
	q = q + 16
	at = at + 1
	bM = bM + 4
	goto bX
aM:
	fw = 1
	m.StepsLeft = b - 1
	g = Fn4509(m, u)
	a = m.M
	b = m.StepsLeft
	k4 = m.ExcPending
	if k4 != 0 {
		goto a
	}
	if g == 0 {
		b5 = fw
		goto o
	}
	fx = 1
	m.StepsLeft = b - 1
	k5 = Fn4513(m, g, fx, fx)
	a = m.M
	b = m.StepsLeft
	k6 = m.ExcPending
	if k6 != 0 {
		goto a
	}
	if k5 == -1 {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	k8 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aq = *(*int32)(unsafe.Add(a, uint32(g)+20))
	bG = k8 + aq<<4
	bH = *(*int32)(unsafe.Add(a, uint32(e)+12))
	k9 = int32(*(*uint8)(unsafe.Add(a, uint32(bH))))
	if k9 != 2 {
		goto Q
	}
	la = int32(*(*uint8)(unsafe.Add(a, uint32(bH)+6)))
	if la&4 != 0 {
		goto Q
	}
	fy = *(*int32)(unsafe.Add(a, uint32(bH)+20))
	if uint32(u) < uint32(fy) {
		goto b9
	}
	ar = fy
ca:
	lb = int32(*(*uint8)(unsafe.Add(a, uint32(e)+26)))
	if lb&16 != 0 {
		goto bW
	}
	fz = 0
	as = fz
	aW = fz
cb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	S = bG + aW
	if ar == as {
		fW = S
		goto R
	}
	lc = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ld = *(*int32)(unsafe.Add(a, uint32(lc)+32))
	m.StepsLeft = b - 1
	bI = Fn245(m, ld, 8469610, 18, as)
	a = m.M
	b = m.StepsLeft
	le = base.B2i32(bI != 0)
	fA = e + aW
	bJ = *(*int32)(unsafe.Add(a, uint32(fA+56)))
	if bJ != 0 {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 1
	if bI != 0 {
		goto X
	}
	fE = 1
cd:
	lt = *(*int32)(unsafe.Add(a, uint32(c)+32))
	fF = fE
	fG = lt
ce:
	lu = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(S))) = fG
	*(*int32)(unsafe.Add(a, uint32(S+8))) = fF
	*(*int32)(unsafe.Add(a, uint32(S+4))) = lu
cf:
	as = as + 1
	aW = aW + 16
	goto cb
b8:
	m.StepsLeft = b - 1
	Fn4930(m, g)
	a = m.M
	b = m.StepsLeft
	k7 = m.ExcPending
	if k7 != 0 {
		goto a
	}
	b5 = fw
	goto o
b9:
	ar = u
	goto ca
X:
	fD = c + 16
	lj = *(*int32)(unsafe.Add(a, _consts[9]))
	m.StepsLeft = b - 1
	lk = Fn718(m, fD, lj)
	a = m.M
	b = m.StepsLeft
	ll = m.ExcPending
	if ll != 0 {
		goto a
	}
	lm = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	Fn237(m, lm, c+32)
	a = m.M
	b = m.StepsLeft
	ln = m.ExcPending
	if ln != 0 {
		goto a
	}
	lo = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m9 = *(*int64)(unsafe.Add(a, uint32(c)+20))
	*(*int64)(unsafe.Add(a, uint32(S+4))) = m9
	*(*int32)(unsafe.Add(a, uint32(S))) = lo
	lp = *(*int32)(unsafe.Add(a, _consts[5]))
	if lp == 0 {
		goto cf
	}
	m.StepsLeft = b - 1
	Fn4647(m, fD)
	a = m.M
	b = m.StepsLeft
	lq = m.ExcPending
	if lq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = 0
	bL = as + aq
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = bL
	lr = *(*int32)(unsafe.Add(a, uint32(g)+20))
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = bL
	ls = *(*int32)(unsafe.Add(a, uint32(g)+24))
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = bL + (ls - lr)
	goto e
cc:
	fB = fA + 48
	if bJ&255 == 10 {
		goto cg
	}
	aX = bJ
	bK = fB
ch:
	aY = *(*int32)(unsafe.Add(a, uint32(bK)))
	lg = *(*int32)(unsafe.Add(a, uint32(bK)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = aX
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = lg
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aY
	if bI != 0 {
		goto X
	}
	if aX&65280 == 0 {
		fF = aX
		fG = aY
		goto ce
	}
	lh = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = lh + 1
	li = *(*int32)(unsafe.Add(a, uint32(c)+40))
	fE = li
	goto cd
cg:
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	lf = *(*int32)(unsafe.Add(a, uint32(fC)+16))
	aX = lf
	bK = fC + 8
	goto ch
bY:
	fW = q
	goto R
S:
	av = 0
	goto b0
b1:
	T = 0
	goto V
b2:
	fR = fQ
	goto b3
W:
	fS = c + 16
	lL = *(*int32)(unsafe.Add(a, _consts[9]))
	m.StepsLeft = b - 1
	lM = Fn718(m, fS, lL)
	a = m.M
	b = m.StepsLeft
	lN = m.ExcPending
	if lN != 0 {
		goto a
	}
	lO = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	Fn237(m, lO, c+32)
	a = m.M
	b = m.StepsLeft
	lP = m.ExcPending
	if lP != 0 {
		goto a
	}
	na = *(*int64)(unsafe.Add(a, uint32(c)+16))
	lQ = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(q+8))) = lQ
	*(*int64)(unsafe.Add(a, uint32(q))) = na
	lR = *(*int32)(unsafe.Add(a, _consts[5]))
	if lR == 0 {
		goto b7
	}
	m.StepsLeft = b - 1
	Fn4647(m, fS)
	a = m.M
	b = m.StepsLeft
	lS = m.ExcPending
	if lS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = 0
	bT = at + aq
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = bT
	lT = *(*int32)(unsafe.Add(a, uint32(g)+20))
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = bT
	lU = *(*int32)(unsafe.Add(a, uint32(g)+24))
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = bT + (lU - lT)
	goto e
b4:
	lG = int32(*(*uint8)(unsafe.Add(a, uint32(T)+8)))
	if lG == 10 {
		goto ci
	}
	a1 = T
cj:
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	lI = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	bS = *(*int32)(unsafe.Add(a, uint32(a1)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = bS
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = lI
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = a2
	if bR != 0 {
		goto W
	}
	if bS&65280 == 0 {
		fU = bS
		fV = a2
		goto b6
	}
	lJ = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = lJ + 1
	lK = *(*int32)(unsafe.Add(a, uint32(c)+40))
	fT = lK
	goto b5
ci:
	lH = *(*int32)(unsafe.Add(a, uint32(T)))
	a1 = lH + 8
	goto cj
Y:
	ge = 1
	U = U + 16
	V = V + ge
	a4 = a4 - ge
	goto bU
Z:
	gb = c + 16
	mf = *(*int32)(unsafe.Add(a, _consts[9]))
	m.StepsLeft = b - 1
	mg = Fn718(m, gb, mf)
	a = m.M
	b = m.StepsLeft
	mh = m.ExcPending
	if mh != 0 {
		goto a
	}
	mi = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	Fn237(m, mi, c+32)
	a = m.M
	b = m.StepsLeft
	mj = m.ExcPending
	if mj != 0 {
		goto a
	}
	mk = *(*int32)(unsafe.Add(a, uint32(c)+16))
	nb = *(*int64)(unsafe.Add(a, uint32(c)+20))
	*(*int64)(unsafe.Add(a, uint32(aw+4))) = nb
	*(*int32)(unsafe.Add(a, uint32(aw))) = mk
	ml = *(*int32)(unsafe.Add(a, _consts[5]))
	if ml == 0 {
		goto Y
	}
	m.StepsLeft = b - 1
	Fn4647(m, gb)
	a = m.M
	b = m.StepsLeft
	mm = m.ExcPending
	if mm != 0 {
		goto a
	}
	gc = 0
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = gc
	gd = gc - a4
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = gd
	mn = *(*int32)(unsafe.Add(a, uint32(g)+20))
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = gd
	mo = *(*int32)(unsafe.Add(a, uint32(g)+24))
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = mo - mn - a4
	goto e
s:
	me = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(aw))) = b1
	*(*int32)(unsafe.Add(a, uint32(aw+8))) = b0
	*(*int32)(unsafe.Add(a, uint32(aw+4))) = me
	goto Y
aa:
	md = *(*int32)(unsafe.Add(a, uint32(c)+32))
	b0 = ga
	b1 = md
	goto s
ab:
	f8 = U + a3
	if bY&255 == 10 {
		goto ck
	}
	a5 = bY
	bZ = f8
cl:
	a6 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	ma = *(*int32)(unsafe.Add(a, uint32(bZ)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = a5
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = ma
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = a6
	if f7 != 0 {
		goto Z
	}
	if a5&65280 == 0 {
		b0 = a5
		b1 = a6
		goto s
	}
	mb = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = mb + 1
	mc = *(*int32)(unsafe.Add(a, uint32(c)+40))
	ga = mc
	goto aa
bV:
	aw = U + fZ
	f0 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bX = *(*int32)(unsafe.Add(a, uint32(f0)+20))
	f1 = base.B2i32(uint32(V) < uint32(bX))
	if f1 == 0 {
		goto cm
	}
cn:
	if uint32(V) < uint32(bX) {
		goto co
	}
	f2 = bX
cp:
	l4 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	l5 = *(*int32)(unsafe.Add(a, uint32(l4)+32))
	m.StepsLeft = b - 1
	f3 = Fn245(m, l5, 8469610, 18, f2)
	a = m.M
	b = m.StepsLeft
	l6 = base.B2i32(f3 != 0)
	f4 = *(*int32)(unsafe.Add(a, uint32(U+a3+8)))
	if f4 != 0 {
		bY = f4
		f7 = l6
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 1
	if f3 != 0 {
		goto Z
	}
	ga = 1
	goto aa
cq:
	f5 = *(*int32)(unsafe.Add(a, uint32(U+a3+8)))
	if f5 != 0 {
		bY = f5
		f7 = 0
		goto ab
	}
	b0 = 1
	b1 = f1
	goto s
cm:
	lZ = int32(*(*uint8)(unsafe.Add(a, uint32(f0)+5)))
	if lZ&64 == 0 {
		goto cq
	}
	goto cn
co:
	f2 = V
	goto cp
ck:
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	l9 = *(*int32)(unsafe.Add(a, uint32(f9)+16))
	a5 = l9
	bZ = f9 + 8
	goto cl
aP:
	gh = int32(*(*uint8)(unsafe.Add(a, uint32(W+8))))
	if gh != 0 {
		goto cr
	}
cs:
	gm = 24
	b3 = b3 - gm
	W = W + gm
	goto aO
cr:
	if gh == 10 {
		goto ct
	}
	ay = W
cu:
	gi = *(*int32)(unsafe.Add(a, uint32(W+20)))
	if mu != 0 {
		goto cv
	}
	mL = int32(*(*uint8)(unsafe.Add(a, uint32(ay)+9)))
	if mL != 0 {
		goto cw
	}
cx:
	mN = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	mO = Fn4541(m, mN, gi, ay)
	a = m.M
	b = m.StepsLeft
	mP = m.ExcPending
	if mP != 0 {
		goto a
	}
	gl = mO
cy:
	if gl == -1 {
		goto e
	}
	goto cs
ct:
	mC = *(*int32)(unsafe.Add(a, uint32(W)))
	ay = mC + 8
	goto cu
cv:
	gj = c + 32
	mD = *(*int32)(unsafe.Add(a, _consts[9]))
	m.StepsLeft = b - 1
	mE = Fn718(m, gj, mD)
	a = m.M
	b = m.StepsLeft
	mF = m.ExcPending
	if mF != 0 {
		goto a
	}
	mG = *(*int32)(unsafe.Add(a, uint32(c)+32))
	m.StepsLeft = b - 1
	Fn237(m, mG, ay)
	a = m.M
	b = m.StepsLeft
	mH = m.ExcPending
	if mH != 0 {
		goto a
	}
	mI = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	mJ = Fn4541(m, mI, gi, gj)
	a = m.M
	b = m.StepsLeft
	mK = m.ExcPending
	if mK != 0 {
		goto a
	}
	gl = mJ
	goto cy
cw:
	gk = *(*int32)(unsafe.Add(a, uint32(ay)))
	mM = *(*int32)(unsafe.Add(a, uint32(gk)))
	*(*int32)(unsafe.Add(a, uint32(gk))) = mM + 1
	goto cx
}
func Fn2107(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var fg, jZ, d, bK, fh, j0, bL, j1, j2, fi, fj, j3, fk, fl, fm, fn int32
	var j4, R, j5, j6, j7, fo, bM, fp, j8, j9, aR, ka, al, kb, kc, kd int32
	var aS, fq, ke, kf, kg, kh, e, i, am, ki, s, q, kj, kk, kl, bN int32
	var bO, fr, fs, ft, bP, fu, fv, bQ, bR, fw, fx, fy, bS, fz, fA, bT int32
	var bU, fB, fC, fD, bV, fE, fF, km, kn, fG, ko, bW, kp, bX, bY, fH int32
	var fI, fJ, bZ, fK, fL, b0, b1, fM, fN, fO, b2, fP, fQ, b3, b4, fR int32
	var fS, fT, b5, fU, fV, kq, b6, b7, fW, fX, fY, b8, fZ, f0, f1, b9 int32
	var ca, f2, f3, f4, cb, f5, f6, kr, ks, kt, ku, kv, kw, kx, ky, kz int32
	var kA, f7, cc, kB, cd, ce, f8, f9, ga, cf, gb, gc, gd, kC, kD, kE int32
	var kF, kG, cg, kH, ge, kI, kJ, kK, kL, gf, kM, kN, kO, kP, kQ, aT int32
	var S, ch, kR, kS, gg, gh, gi, kT, kU, kV, kW, kX, kY, gj, f, gk int32
	var kZ, k0, k1, k2, an, k3, k4, k5, gl, gm, k6, k7, k8, k9, gn, la int32
	var lb, lc, ld, aU, le, lf, gp, aV, gq, gr, gs, gt, lg, lh, T, li int32
	var lj, aW, lk, ao, ci, cj, ck, v, cl, ll, cm, aX, gu, gv, ap, cn int32
	var co, cp, cq, cr, lm, cs, aY, gw, gx, aq, ct, cu, cv, cw, cx, ln int32
	var cy, lo, aZ, gy, gz, ar, cz, cA, cB, cC, cD, lp, cE, a0, gA, gB int32
	var as, cF, cG, cH, cI, cJ, lq, cK, lr, a1, ls, lt, gC, lu, lv, z int32
	var lw, lx, ly, lz, lA, A, lB, a2, gD, gE, a3, gF, at, lC, lD, lE int32
	var lF, gG, lG, lH, cL, lI, au, a4, lJ, lK, gH, lL, gI, lM, cM, lN int32
	var av, cN, cO, cP, w, cQ, lO, cR, a5, gJ, gK, aw, cS, cT, cU, cV int32
	var cW, lP, cX, a6, gL, gM, ax, cY, cZ, c0, c1, c2, lQ, c3, lR, a7 int32
	var gN, gO, ay, c4, c5, c6, c7, c8, lS, c9, a8, gP, gQ, az, da, db int32
	var dc, dd, de, lT, df, lU, gR, lV, lW, lX, lY, dg, lZ, gS, a9, gT int32
	var gU, gV, dh, l3, l4, gW, l5, l6, ba, di, l7, l8, l9, ma, dj, mb int32
	var mc, gX, gY, md, dk, gZ, me, mf, mg, mh, mi, mj, dl, mk, ml, mm int32
	var mn, mo, mp, mq, mr, g0, ms, dm, mt, K, mu, mv, mw, mx, my, mz int32
	var mA, g1, g2, g3, mB, mC, dn, do, g4, mD, mE, g5, g6, g7, g8, g9 int32
	var ha, hb, aA, mF, mG, mH, dp, mI, mJ, mK, mL, mM, mN, mO, dq, mP int32
	var mQ, hc, mR, hd, F, mS, dr, he, mT, mU, hf, mV, mW, mX, hg, hh int32
	var hi, hj, ds, hk, mY, mZ, dt, du, hl, hm, hn, dv, ho, hp, U, m0 int32
	var V, m1, m2, m3, hq, hr, m4, m5, m6, hs, ht, m7, m8, m9, na, hu int32
	var hv, nb, nc, dw, hw, nd, ne, nf, L, ng, c, bb, hx, hy, nh, hz int32
	var ni, hA, bc, hB, nj, bd, hC, nk, N, nl, nm, hD, nn, dx, dy, be int32
	var hE, no, np, dz, hF, nq, W, hG, nr, ns, nt, nu, E, u, B, t int32
	var dA, x, hH, nv, C, bf, nw, nx, dB, ny, hI, dC, dD, bg, hJ, nz int32
	var hK, hL, dE, dF, bh, hM, nA, hN, hO, dG, dH, dI, hP, nB, aB, dJ int32
	var dK, hQ, nC, dL, dM, H, hR, nD, hS, hT, nE, dN, dO, X, hU, nF int32
	var hV, dP, hW, nG, dQ, dR, dS, hX, nH, hY, dT, dU, nI, dV, hZ, nJ int32
	var h0, nK, nL, h1, nM, bi, dW, h2, dX, h3, h4, h5, nN, dY, h6, nO int32
	var h7, h8, h9, bj, nP, dZ, ia, d0, d1, d2, bk, ib, d3, d4, nQ, ic int32
	var id, ie, d5, d6, ig, ih, ii, d7, ij, ik, d8, nR, d9, il, ea, eb int32
	var ec, bl, im, ed, ee, in, bm, bn, ef, io, eg, eh, ip, nS, iq, nT int32
	var Y, Z, aa, ab, nU, ir, is, ei, ej, ek, it, nV, iu, el, em, en int32
	var iv, nW, nX, aC, nY, iw, bo, eo, ix, aD, nZ, n0, aE, ep, aF, bp int32
	var eq, er, n1, es, et, bq, iy, n2, eu, ev, br, iz, n3, bs, ew, bt int32
	var ac, iA, iB, n4, ex, ey, ez, iC, n5, iD, iE, iF, iG, n6, iH, iI int32
	var iJ, n7, bu, bv, o, ad, n8, n9, oa, eA, ob, aG, eB, oc, od, oe int32
	var of, og, iK, oh, eC, iL, iM, iN, oi, oj, ok, ol, om, on, oo, op int32
	var oq, O, iO, or, bw, ae, P, af, ag, ah, os, iP, ot, ou, iQ, ov int32
	var ow, iR, ox, oy, iS, iT, oz, ai, oA, oB, iU, oC, eD, eE, eF, iV int32
	var oD, oE, oF, eG, I, J, iW, iX, eH, iY, oG, oH, iZ, i0, i1, oI int32
	var aH, i2, i3, oJ, oK, i4, oL, eI, eJ, aj, i5, oM, i6, oN, oO, oP int32
	var i7, oQ, oR, i8, eK, oS, eL, i9, eM, ja, oT, oU, jb, oV, eN, eO int32
	var oW, jc, jd, je, eP, aI, bx, by, oX, oY, bz, jf, oZ, o0, eQ, eR int32
	var bA, G, eS, jg, jh, eT, o1, ji, eU, eV, bB, jj, o2, eW, eX, aJ int32
	var jk, o3, jl, jm, o4, o5, aK, eY, aL, eZ, jn, jo, p, ak, o6, o7 int32
	var o8, e0, o9, aM, e1, pa, pb, pc, pd, pe, jp, pf, e2, jq, jr, js int32
	var pg, ph, pi, pj, pk, pl, pm, pn, po, Q, jt, pp, ju, pq, e3, e4 int32
	var bC, jv, pr, jw, e5, jx, jy, ps, jz, pt, pu, bD, pv, jA, pw, jB int32
	var jC, px, D, jD, y, r, jE, jF, e6, e7, e8, e9, fa, fb, fc, py int32
	var jG, pz, pA, pB, pC, jH, pD, jI, pE, jJ, jK, bE, pF, pG, bF, jL int32
	var pH, pI, pJ, pK, aN, aO, pL, g, l, h, j, n, k, pM, pN, pO int32
	var pP, pQ, pR, pS, fd, pT, pU, fe, pV, pW, jM, pX, pY, pZ, jN, p0 int32
	var jO, p1, jP, p2, p3, p4, ff, jQ, p5, jR, p6, p7, jS, p8, p9, qa int32
	var bG, bH, bI, jT, jU, qb, qc, aP int32
	var qd, jV, qe, qf, qg, jW, qh, bJ, aQ, qi, qj, qk, jX, ql, jY, qm int64
	var qn, qo int64
	_, _, _, _, _, _, _, _ = mq, mM, nQ, oR, oS, pz, pX, qb
	fg = 0
	jZ = m.G0
	d = jZ - 80
	m.G0 = d
	bK = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(bK-3) <= 4294967293 {
		goto ak
	}
	bL = l0 + 48
	j1 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if j1 == 6 {
		goto al
	}
	fi = 1
	m.StepsLeft = b - 1
	fj = Fn689(m, bL, fi)
	a = m.M
	b = m.StepsLeft
	j3 = m.ExcPending
	if j3 != 0 {
		goto a
	}
	if fj != 0 {
		R = fj
		goto F
	}
	fk = 9
	fl = fi
	fm = bL
	fn = 4
am:
	m.StepsLeft = b - 1
	Fn672(m, fk, fl, 0, fn, fm)
	a = m.M
	b = m.StepsLeft
	j4 = m.ExcPending
	if j4 != 0 {
		goto a
	}
	aP = d
n:
	m.G0 = aP + 80
	m.StepsLeft = b
	return
F:
	if l2 == 0 {
		goto G
	}
	j5 = *(*int32)(unsafe.Add(a, uint32(R)+12))
	m.StepsLeft = b - 1
	j6 = Fn10596(m, R+16)
	a = m.M
	b = m.StepsLeft
	if j5 == j6 {
		goto G
	}
	m.StepsLeft = b - 1
	Fn679(m, 1, 8447528, 0)
	a = m.M
	b = m.StepsLeft
	j7 = m.ExcPending
	if j7 != 0 {
		goto a
	}
	aP = d
	goto n
ak:
	fh = 1
	m.StepsLeft = b - 1
	Fn671(m, fh, 2)
	a = m.M
	b = m.StepsLeft
	j0 = m.ExcPending
	if j0 == 0 {
		fk = fh
		fl = fg
		fm = fg
		fn = 0
		goto am
	}
a:
	m.StepsLeft = b
	return
al:
	j2 = *(*int32)(unsafe.Add(a, uint32(bL)))
	R = j2
	goto F
G:
	fo = l0 - -64
	if bK != 1 {
		goto an
	}
	bM = 0
ao:
	if bK != 2 {
		aS = bM
		goto H
	}
	m.StepsLeft = b - 1
	fp = Fn4505(m)
	a = m.M
	b = m.StepsLeft
	j8 = m.ExcPending
	if j8 != 0 {
		goto a
	}
	j9 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if j9 == 10 {
		goto ap
	}
	al = bM
aq:
	m.StepsLeft = b - 1
	Fn4648(m, al)
	a = m.M
	b = m.StepsLeft
	kb = m.ExcPending
	if kb != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(al)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(al))) = fp
	aS = al
H:
	if l2 != 0 {
		goto ar
	}
	m.StepsLeft = b - 1
	kg = Fn921(m, R)
	a = m.M
	b = m.StepsLeft
	kh = m.ExcPending
	if kh != 0 {
		goto a
	}
	e = kg
as:
	if e == 0 {
		goto at
	}
	i = 0
	am = R + 16
	ki = m.G0
	s = ki - 80
	m.G0 = s
	q = s + 68
	m.StepsLeft = b - 1
	kj = Fn3126(m, e, q, 3)
	a = m.M
	b = m.StepsLeft
	kk = m.ExcPending
	if kk != 0 {
		goto a
	}
	if kj != 3 {
		goto au
	}
	bN = q
	bO = 9405526
	fr = 3
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fs = int32(*(*uint8)(unsafe.Add(a, uint32(bN))))
	ft = int32(*(*uint8)(unsafe.Add(a, uint32(bO))))
	if fs == ft {
		goto aw
	}
	fv = fs - ft
ax:
	if fv == 0 {
		goto ay
	}
	bQ = q
	bR = 9405541
	fw = 3
az:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fx = int32(*(*uint8)(unsafe.Add(a, uint32(bQ))))
	fy = int32(*(*uint8)(unsafe.Add(a, uint32(bR))))
	if fx == fy {
		goto aA
	}
	fA = fx - fy
aB:
	if fA == 0 {
		goto aC
	}
	bT = q
	bU = 9405544
	fB = 3
aD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fC = int32(*(*uint8)(unsafe.Add(a, uint32(bT))))
	fD = int32(*(*uint8)(unsafe.Add(a, uint32(bU))))
	if fC == fD {
		goto aE
	}
	fF = fC - fD
aF:
	if fF == 0 {
		goto aG
	}
	bX = q
	bY = 9405535
	fH = 3
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fI = int32(*(*uint8)(unsafe.Add(a, uint32(bX))))
	fJ = int32(*(*uint8)(unsafe.Add(a, uint32(bY))))
	if fI == fJ {
		goto aI
	}
	fL = fI - fJ
aJ:
	if fL == 0 {
		goto aK
	}
	b0 = q
	b1 = 9405538
	fM = 3
aL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fN = int32(*(*uint8)(unsafe.Add(a, uint32(b0))))
	fO = int32(*(*uint8)(unsafe.Add(a, uint32(b1))))
	if fN == fO {
		goto aM
	}
	fQ = fN - fO
aN:
	if fQ == 0 {
		goto aO
	}
	b3 = q
	b4 = 9405529
	fR = 3
aP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fS = int32(*(*uint8)(unsafe.Add(a, uint32(b3))))
	fT = int32(*(*uint8)(unsafe.Add(a, uint32(b4))))
	if fS == fT {
		goto aQ
	}
	fV = fS - fT
aR:
	if fV == 0 {
		goto aS
	}
	kq = int32(*(*uint16)(unsafe.Add(a, uint32(q))))
	if kq == 19778 {
		goto aT
	}
	b6 = q
	b7 = 9405552
	fW = 3
aU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fX = int32(*(*uint8)(unsafe.Add(a, uint32(b6))))
	fY = int32(*(*uint8)(unsafe.Add(a, uint32(b7))))
	if fX == fY {
		goto aV
	}
	f0 = fX - fY
aW:
	if f0 == 0 {
		goto aX
	}
	f1 = s + 71
	b9 = q
	ca = 9405567
	f2 = 3
aY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f3 = int32(*(*uint8)(unsafe.Add(a, uint32(b9))))
	f4 = int32(*(*uint8)(unsafe.Add(a, uint32(ca))))
	if f3 == f4 {
		goto aZ
	}
	f6 = f3 - f4
a0:
	if f6 == 0 {
		goto a1
	}
	m.StepsLeft = b - 1
	ku = Fn3126(m, e, f1, 1)
	a = m.M
	b = m.StepsLeft
	kv = m.ExcPending
	if kv != 0 {
		goto a
	}
	if ku != 1 {
		goto a2
	}
	kx = *(*int32)(unsafe.Add(a, uint32(q)))
	if kx == 2771273 {
		goto a3
	}
	ky = *(*int32)(unsafe.Add(a, uint32(q)))
	if ky == 704662861 {
		goto a4
	}
	kz = *(*int32)(unsafe.Add(a, uint32(q)))
	if kz == 1297239878 {
		goto a5
	}
	kA = *(*int32)(unsafe.Add(a, uint32(q)))
	if kA == 65536 {
		goto a6
	}
	f7 = s + 72
	m.StepsLeft = b - 1
	cc = Fn3126(m, e, f7, 8)
	a = m.M
	b = m.StepsLeft
	kB = m.ExcPending
	if kB != 0 {
		goto a
	}
	if cc != 8 {
		goto I
	}
	cd = q
	ce = 9405555
	f8 = 12
a7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f9 = int32(*(*uint8)(unsafe.Add(a, uint32(cd))))
	ga = int32(*(*uint8)(unsafe.Add(a, uint32(ce))))
	if f9 == ga {
		goto a8
	}
	gc = f9 - ga
a9:
	if gc != 0 {
		goto I
	}
	f = 10
c:
	m.G0 = s + 80
	switch f {
	case 0:
		bG = l1
		bH = d
		bI = e
		goto o
	case 1:
		goto ba
	case 2:
		goto bb
	case 3:
		goto bc
	case 4:
		goto bd
	case 5:
		goto be
	case 6:
		goto bf
	case 7:
		goto bg
	case 8:
		goto bh
	case 9:
		goto bi
	case 10:
		goto J
	default:
	case 13:
		goto bj
	case 14:
		goto bk
	case 15:
		goto bl
	case 16:
		goto bm
	case 17:
		goto bn
	case 18:
		goto bo
	case 19:
		goto K
	case 20:
		goto bp
	}
	pz = 12710360
	pA = int32(*(*uint8)(unsafe.Add(a, _consts[10])))
	if pA&4 != 0 {
		goto bq
	}
	jI = *(*int32)(unsafe.Add(a, _consts[11]))
	pE = *(*int32)(unsafe.Add(a, _consts[12]))
	jJ = jI + (pE|f)<<2
br:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jK = *(*int32)(unsafe.Add(a, uint32(jJ)))
	if jK == -1 {
		goto u
	}
	bE = jK + jI
	pF = *(*int32)(unsafe.Add(a, uint32(bE)+16))
	if f == pF {
		goto bs
	}
bt:
	jJ = bE + 12
	goto br
an:
	bM = fo
	goto ao
bu:
	m.StepsLeft = b - 1
	kc = Fn780(m, aR, fp)
	a = m.M
	b = m.StepsLeft
	kd = m.ExcPending
	if kd != 0 {
		goto a
	}
	if kc == -1 {
		aP = d
		goto n
	}
	aS = aR + 8
	goto H
ap:
	aR = *(*int32)(unsafe.Add(a, uint32(fo)))
	ka = *(*int32)(unsafe.Add(a, uint32(aR)+24))
	if ka != 0 {
		goto bu
	}
	al = aR + 8
	goto aq
ar:
	fq = 0
	m.StepsLeft = b - 1
	ke = Fn3160(m, R+16, 8608286, 24, fq, fq)
	a = m.M
	b = m.StepsLeft
	kf = m.ExcPending
	if kf != 0 {
		goto a
	}
	e = ke
	goto as
at:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	aP = d
	goto n
au:
	*(*int32)(unsafe.Add(a, uint32(s)+64)) = am
	m.StepsLeft = b - 1
	Fn10345(m, 0, 8, 8718338, s - -64)
	a = m.M
	b = m.StepsLeft
	kl = m.ExcPending
	if kl != 0 {
		goto a
	}
	f = i
	goto c
aw:
	bP = 1
	fu = fr - bP
	if fu != 0 {
		bN = bN + bP
		bO = bO + bP
		fr = fu
		goto av
	}
	fv = 0
	goto ax
ay:
	f = 1
	goto c
aA:
	bS = 1
	fz = fw - bS
	if fz != 0 {
		bQ = bQ + bS
		bR = bR + bS
		fw = fz
		goto az
	}
	fA = 0
	goto aB
aC:
	f = 2
	goto c
aE:
	bV = 1
	fE = fB - bV
	if fE != 0 {
		bT = bT + bV
		bU = bU + bV
		fB = fE
		goto aD
	}
	fF = 0
	goto aF
aG:
	m.StepsLeft = b - 1
	km = Fn3126(m, e, s+71, 5)
	a = m.M
	b = m.StepsLeft
	kn = m.ExcPending
	if kn != 0 {
		goto a
	}
	if km != 5 {
		goto bv
	}
	qd = *(*int64)(unsafe.Add(a, uint32(q)))
	if qd == 727905341920923785 {
		f = 3
		goto c
	}
	bW = 0
	m.StepsLeft = b - 1
	Fn10345(m, bW, 2, 8494611, bW)
	a = m.M
	b = m.StepsLeft
	kp = m.ExcPending
	if kp != 0 {
		goto a
	}
	f = bW
	goto c
bv:
	*(*int32)(unsafe.Add(a, uint32(s))) = am
	fG = 0
	m.StepsLeft = b - 1
	Fn10345(m, fG, 8, 8718338, s)
	a = m.M
	b = m.StepsLeft
	ko = m.ExcPending
	if ko != 0 {
		goto a
	}
	f = fG
	goto c
aI:
	bZ = 1
	fK = fH - bZ
	if fK != 0 {
		bX = bX + bZ
		bY = bY + bZ
		fH = fK
		goto aH
	}
	fL = 0
	goto aJ
aK:
	f = 4
	goto c
aM:
	b2 = 1
	fP = fM - b2
	if fP != 0 {
		b0 = b0 + b2
		b1 = b1 + b2
		fM = fP
		goto aL
	}
	fQ = 0
	goto aN
aO:
	f = 13
	goto c
aQ:
	b5 = 1
	fU = fR - b5
	if fU != 0 {
		b3 = b3 + b5
		b4 = b4 + b5
		fR = fU
		goto aP
	}
	fV = 0
	goto aR
aS:
	f = 5
	goto c
aT:
	f = 6
	goto c
aV:
	b8 = 1
	fZ = fW - b8
	if fZ != 0 {
		b6 = b6 + b8
		b7 = b7 + b8
		fW = fZ
		goto aU
	}
	f0 = 0
	goto aW
aX:
	f = 9
	goto c
bw:
	kY = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if kY == 1346520407 {
		goto bx
	}
	gj = 0
by:
	f = gj
	goto c
aZ:
	cb = 1
	f5 = f2 - cb
	if f5 != 0 {
		b9 = b9 + cb
		ca = ca + cb
		f2 = f5
		goto aY
	}
	f6 = 0
	goto a0
a1:
	m.StepsLeft = b - 1
	kr = Fn3126(m, e, f1, 9)
	a = m.M
	b = m.StepsLeft
	ks = m.ExcPending
	if ks != 0 {
		goto a
	}
	if kr == 9 {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = am
	m.StepsLeft = b - 1
	Fn10345(m, 0, 8, 8718338, s+16)
	a = m.M
	b = m.StepsLeft
	kt = m.ExcPending
	if kt != 0 {
		goto a
	}
	f = i
	goto c
a2:
	*(*int32)(unsafe.Add(a, uint32(s)+48)) = am
	m.StepsLeft = b - 1
	Fn10345(m, 0, 8, 8718338, s+48)
	a = m.M
	b = m.StepsLeft
	kw = m.ExcPending
	if kw != 0 {
		goto a
	}
	f = i
	goto c
a3:
	f = 7
	goto c
a4:
	f = 8
	goto c
a5:
	f = 14
	goto c
a6:
	f = 17
	goto c
I:
	gd = 0
	m.StepsLeft = b - 1
	kC = Fn3139(m, e, gd, gd)
	a = m.M
	b = m.StepsLeft
	kD = m.ExcPending
	if kD != 0 {
		goto a
	}
	if kC != 0 {
		goto L
	}
	m.StepsLeft = b - 1
	kE = Fn2098(m, e)
	a = m.M
	b = m.StepsLeft
	kF = m.ExcPending
	if kF != 0 {
		goto a
	}
	if kE == 0 {
		goto L
	}
	f = 19
	goto c
a8:
	cf = 1
	gb = f8 - cf
	if gb != 0 {
		cd = cd + cf
		ce = ce + cf
		f8 = gb
		goto a7
	}
	gc = 0
	goto a9
L:
	if cc != 8 {
		goto M
	}
	kG = *(*int32)(unsafe.Add(a, uint32(f7)))
	if kG != 1887007846 {
		goto M
	}
	cg = 20
	kH = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if kH == 828795245 {
		f = cg
		goto c
	}
	ge = s + 76
	kI = *(*int32)(unsafe.Add(a, uint32(ge)))
	if kI == 1667851624 {
		f = cg
		goto c
	}
	kJ = *(*int32)(unsafe.Add(a, uint32(ge)))
	if kJ == 2020173160 {
		f = cg
		goto c
	}
M:
	m.StepsLeft = b - 1
	kK = Fn2104(m, e, 0, 1)
	a = m.M
	b = m.StepsLeft
	kL = m.ExcPending
	if kL != 0 {
		goto a
	}
	if kK != 0 {
		goto bz
	}
	if cc != 8 {
		goto bA
	}
	m.StepsLeft = b - 1
	kN = Fn2105(m, e, 0)
	a = m.M
	b = m.StepsLeft
	kO = m.ExcPending
	if kO != 0 {
		goto a
	}
	if kN != 0 {
		goto bB
	}
	kP = *(*int32)(unsafe.Add(a, _consts[13]))
	kQ = *(*int32)(unsafe.Add(a, _consts[11]))
	aT = 0
	S = kQ
	ch = kP
bC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ch == 0 {
		goto bD
	}
	kR = int32(*(*uint8)(unsafe.Add(a, _consts[10])))
	if kR&4 != 0 {
		goto bE
	}
	kS = *(*int32)(unsafe.Add(a, uint32(S)+16))
	gg = aT
	gh = kS
	gi = S + 24
bF:
	kT = int32(*(*uint8)(unsafe.Add(a, uint32(S)+8)))
	if kT != 0 {
		goto bG
	}
bH:
	aT = gg
	S = gi
	ch = ch - 1
	goto bC
bz:
	f = 15
	goto c
bA:
	*(*int32)(unsafe.Add(a, uint32(s)+32)) = am
	gf = 0
	m.StepsLeft = b - 1
	Fn10345(m, gf, 8, 8718338, s+32)
	a = m.M
	b = m.StepsLeft
	kM = m.ExcPending
	if kM != 0 {
		goto a
	}
	f = gf
	goto c
bB:
	f = 16
	goto c
bD:
	f = 0
	goto c
bE:
	gg = aT + 1
	gh = aT
	gi = S + 16
	goto bF
bG:
	kU = *(*int32)(unsafe.Add(a, uint32(S)))
	kV = *(*int32)(unsafe.Add(a, uint32(kU)+12))
	m.StepsLeft = b - 1
	kW = m.T0[kV].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	b = m.StepsLeft
	kX = m.ExcPending
	if kX != 0 {
		goto a
	}
	if kW == 0 {
		f = gh
		goto c
	}
	goto bH
bx:
	gj = 18
	goto by
N:
	m.StepsLeft = b - 1
	qb = Fn3120(m, jU, 3)
	a = m.M
	b = m.StepsLeft
	qc = m.ExcPending
	if qc != 0 {
		goto a
	}
	aP = jT
	goto n
o:
	*(*int32)(unsafe.Add(a, uint32(bG)+8)) = 2
	jT = bH
	jU = bI
	goto N
b:
	if h == 0 {
		bG = g
		bH = j
		bI = n
		goto o
	}
	m.StepsLeft = b - 1
	pM = Fn4505(m)
	a = m.M
	b = m.StepsLeft
	pN = m.ExcPending
	if pN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(g))) = pM
	pO = *(*int32)(unsafe.Add(a, uint32(h)))
	m.StepsLeft = b - 1
	Fn729(m, g, 0, pO)
	a = m.M
	b = m.StepsLeft
	pP = m.ExcPending
	if pP != 0 {
		goto a
	}
	pQ = *(*int32)(unsafe.Add(a, uint32(h)+4))
	m.StepsLeft = b - 1
	Fn729(m, g, 1, pQ)
	a = m.M
	b = m.StepsLeft
	pR = m.ExcPending
	if pR != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn729(m, g, 2, k)
	a = m.M
	b = m.StepsLeft
	pS = m.ExcPending
	if pS != 0 {
		goto a
	}
	fd = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if fd != 0 {
		goto bI
	}
bJ:
	fe = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if fe != 0 {
		goto bK
	}
bL:
	qo = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(j))) = qo
	jM = j + 16
	m.StepsLeft = b - 1
	pX = Fn880(m, jM, 41, 8714912, j)
	a = m.M
	b = m.StepsLeft
	pY = m.ExcPending
	if pY != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn731(m, g, 3, jM)
	a = m.M
	b = m.StepsLeft
	pZ = m.ExcPending
	if pZ != 0 {
		goto a
	}
p:
	jN = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if jN != 0 {
		goto bM
	}
bN:
	jO = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if jO != 0 {
		goto bO
	}
bP:
	if l != 0 {
		goto bQ
	}
	if int32(base.Ui32(int32(2091007))>>(uint(k)%32))&1&base.B2i32(uint32(k) <= 20) == 0 {
		goto bR
	}
	p4 = *(*int32)(unsafe.Add(a, uint32(k<<2)+uint32(_consts[14])))
	ff = p4
O:
	jQ = ff
bS:
	m.StepsLeft = b - 1
	Fn726(m, g, 8551692, 4, jQ)
	a = m.M
	b = m.StepsLeft
	p5 = m.ExcPending
	if p5 != 0 {
		goto a
	}
	jR = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if jR != 0 {
		goto bT
	}
	m.StepsLeft = b - 1
	Fn726(m, g, 8420024, 10, 8398587)
	a = m.M
	b = m.StepsLeft
	p7 = m.ExcPending
	if p7 != 0 {
		goto a
	}
bU:
	jS = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if jS != 0 {
		goto bV
	}
	m.StepsLeft = b - 1
	Fn726(m, g, 8420012, 11, 8398587)
	a = m.M
	b = m.StepsLeft
	p9 = m.ExcPending
	if p9 != 0 {
		goto a
	}
P:
	m.StepsLeft = b - 1
	Fn4930(m, h)
	a = m.M
	b = m.StepsLeft
	qa = m.ExcPending
	if qa != 0 {
		goto a
	}
	jT = j
	jU = n
	goto N
k:
	m.StepsLeft = b - 1
	Fn4930(m, aN)
	a = m.M
	b = m.StepsLeft
	pL = m.ExcPending
	if pL != 0 {
		goto a
	}
	g = l1
	l = i
	h = aO
	j = d
	n = e
	k = f
	goto b
v:
	aN = a2
	aO = 0
	goto k
w:
	g = l1
	l = i
	h = 0
	j = d
	n = e
	k = f
	goto b
K:
	nf = m.G0
	L = nf - 112
	m.G0 = L
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = e
	ng = m.G0
	c = ng - 416
	m.G0 = c
	bb = L + 72
	if bb != 0 {
		goto bW
	}
bX:
	*(*int64)(unsafe.Add(a, uint32(c)+328)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+320)) = 731
	*(*int32)(unsafe.Add(a, uint32(c)+316)) = 730
	*(*int32)(unsafe.Add(a, uint32(c)+312)) = L + 4
	hx = 0
	*(*int32)(unsafe.Add(a, uint32(c)+308)) = hx
	base.MemoryFill(m, c+8, hx, int32(296))
bY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	hy = Fn2078(m, 0, c+312, -1, c+308, c+336)
	a = m.M
	b = m.StepsLeft
	nh = m.ExcPending
	if nh != 0 {
		goto a
	}
	if hy != 0 {
		r = hy
		goto d
	}
	hz = *(*int32)(unsafe.Add(a, uint32(c)+352))
	ni = *(*int32)(unsafe.Add(a, uint32(c)+340))
	if ni == 1635018093 {
		goto bZ
	}
	m.StepsLeft = b - 1
	jC = Fn2079(m, c+312, hz)
	a = m.M
	b = m.StepsLeft
	px = m.ExcPending
	if px != 0 {
		goto a
	}
	if jC == 0 {
		goto bY
	}
	r = jC
d:
	jE = 3
	if r == jE {
		goto b0
	}
	jF = jE
b1:
	if 3 <= uint32(r) {
		e6 = l1
		e7 = i
		e8 = d
		e9 = e
		fa = f
		fb = jF
		goto Q
	}
	e6 = l1
	e7 = i
	e8 = d
	e9 = e
	fa = f
	fb = 1
Q:
	m.G0 = c + 416
	if fb == 0 {
		goto b2
	}
	jG = 0
b3:
	m.G0 = L + 112
	g = e6
	l = e7
	h = jG
	j = e8
	n = e9
	k = fa
	goto b
bp:
	hw = 0
	m.StepsLeft = b - 1
	nd = Fn3139(m, e, hw, hw)
	a = m.M
	b = m.StepsLeft
	ne = m.ExcPending
	if ne != 0 {
		goto a
	}
	if nd != 0 {
		bG = l1
		bH = d
		bI = e
		goto o
	}
	goto K
bo:
	ds = 0
	hk = d + 16
	m.StepsLeft = b - 1
	mY = Fn3126(m, e, hk, 18)
	a = m.M
	b = m.StepsLeft
	mZ = m.ExcPending
	if mZ != 0 {
		goto a
	}
	if mY != 18 {
		g = l1
		l = i
		h = ds
		j = d
		n = e
		k = f
		goto b
	}
	dt = hk
	du = 9405575
	hl = 3
b4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hm = int32(*(*uint8)(unsafe.Add(a, uint32(dt))))
	hn = int32(*(*uint8)(unsafe.Add(a, uint32(du))))
	if hm == hn {
		goto b5
	}
	hp = hm - hn
b6:
	if hp != 0 {
		g = l1
		l = i
		h = ds
		j = d
		n = e
		k = f
		goto b
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(d)+19)))
	m0 = base.B2i32(U != 76)
	if base.B2i32(base.B2i32(U == 32)|base.B2i32(U == 88) == 0)&m0 != 0 {
		g = l1
		l = i
		h = ds
		j = d
		n = e
		k = f
		goto b
	}
	m.StepsLeft = b - 1
	V = Fn4986(m, 1, 24)
	a = m.M
	b = m.StepsLeft
	m1 = m.ExcPending
	if m1 != 0 {
		goto a
	}
	if U != 88 {
		goto b7
	}
	m9 = int32(*(*uint16)(unsafe.Add(a, uint32(d)+28)))
	na = int32(*(*uint8)(unsafe.Add(a, uint32(d)+30)))
	hu = 16
	hv = 1
	*(*int32)(unsafe.Add(a, uint32(V))) = m9 | na<<(uint(hu)%32) + hv
	nb = int32(*(*uint16)(unsafe.Add(a, uint32(d)+31)))
	nc = int32(*(*uint8)(unsafe.Add(a, uint32(d)+33)))
	dw = nb | nc<<(uint(hu)%32) + hv
R:
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = dw
b8:
	*(*int32)(unsafe.Add(a, uint32(V)+16)) = 8
	g = l1
	l = i
	h = V
	j = d
	n = e
	k = f
	goto b
bn:
	dq = 0
	m.StepsLeft = b - 1
	mP = Fn3126(m, e, d+16, 2)
	a = m.M
	b = m.StepsLeft
	mQ = m.ExcPending
	if mQ != 0 {
		goto a
	}
	if mP != 2 {
		g = l1
		l = i
		h = dq
		j = d
		n = e
		k = f
		goto b
	}
	hc = int32(*(*uint8)(unsafe.Add(a, uint32(d)+17)))
	if hc != 0 {
		g = l1
		l = i
		h = dq
		j = d
		n = e
		k = f
		goto b
	}
	mR = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	hd = mR | hc<<8
	if hd == 0 {
		g = l1
		l = i
		h = dq
		j = d
		n = e
		k = f
		goto b
	}
	m.StepsLeft = b - 1
	F = Fn4986(m, 1, 24)
	a = m.M
	b = m.StepsLeft
	mS = m.ExcPending
	if mS != 0 {
		goto a
	}
	dr = hd
b9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dr <= 0 {
		goto S
	}
	he = 16
	m.StepsLeft = b - 1
	mT = Fn3126(m, e, d+he, he)
	a = m.M
	b = m.StepsLeft
	mU = m.ExcPending
	if mU != 0 {
		goto a
	}
	if mT != 16 {
		goto S
	}
	hf = int32(*(*uint16)(unsafe.Add(a, uint32(d)+22)))
	mV = *(*int32)(unsafe.Add(a, uint32(F)+16))
	if uint32(mV) <= uint32(hf) {
		goto ca
	}
cb:
	dr = dr - 1
	goto b9
bm:
	m.StepsLeft = b - 1
	mM = Fn2105(m, e, d+16)
	a = m.M
	b = m.StepsLeft
	mN = m.ExcPending
	if mN != 0 {
		goto a
	}
	mO = *(*int32)(unsafe.Add(a, uint32(d)+16))
	g = l1
	l = i
	h = mO
	j = d
	n = e
	k = f
	goto b
bl:
	m.StepsLeft = b - 1
	dp = Fn4986(m, 1, 24)
	a = m.M
	b = m.StepsLeft
	mI = m.ExcPending
	if mI != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = dp
	m.StepsLeft = b - 1
	mJ = Fn2104(m, e, d+16, 0)
	a = m.M
	b = m.StepsLeft
	mK = m.ExcPending
	if mK != 0 {
		goto a
	}
	if mJ != 0 {
		g = l1
		l = i
		h = dp
		j = d
		n = e
		k = f
		goto b
	}
	m.StepsLeft = b - 1
	Fn4930(m, dp)
	a = m.M
	b = m.StepsLeft
	mL = m.ExcPending
	if mL != 0 {
		goto a
	}
	goto w
bk:
	K = 0
	m.StepsLeft = b - 1
	mu = Fn3126(m, e, d+16, 8)
	a = m.M
	b = m.StepsLeft
	mv = m.ExcPending
	if mv != 0 {
		goto a
	}
	if mu != 8 {
		g = l1
		l = i
		h = K
		j = d
		n = e
		k = f
		goto b
	}
	mw = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if mw != 1296190537 {
		goto cc
	}
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	my = Fn3126(m, e, d+16, 8)
	a = m.M
	b = m.StepsLeft
	mz = m.ExcPending
	if mz != 0 {
		goto a
	}
	if my != 8 {
		goto w
	}
	mA = int32(*(*uint8)(unsafe.Add(a, uint32(d)+20)))
	g1 = mA << 24
	if g1 < 0 {
		g = l1
		l = i
		h = K
		j = d
		n = e
		k = f
		goto b
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	g3 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+23)))
	mB = int32(*(*uint8)(unsafe.Add(a, uint32(d)+21)))
	mC = int32(*(*uint8)(unsafe.Add(a, uint32(d)+22)))
	dn = g3 | (mB<<16 | mC<<8 | g1)
	if g3&1 != 0 {
		goto cd
	}
	do = dn
ce:
	g4 = 16711935
	if base.I32_rotr(g2, int32(24))&g4|base.I32_rotr(g2&g4, int32(8)) == 1112361028 {
		goto cf
	}
	m.StepsLeft = b - 1
	mG = Fn3139(m, e, do, 1)
	a = m.M
	b = m.StepsLeft
	mH = m.ExcPending
	if mH != 0 {
		goto a
	}
	if mG == 0 {
		goto l
	}
	g = l1
	l = i
	h = K
	j = d
	n = e
	k = f
	goto b
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	dl = Fn2112(m, e)
	a = m.M
	b = m.StepsLeft
	mk = m.ExcPending
	if mk != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ml = Fn3126(m, e, d+16, 4)
	a = m.M
	b = m.StepsLeft
	mm = m.ExcPending
	if mm != 0 {
		goto a
	}
	if ml != 4 {
		goto x
	}
	if dl == 1 {
		goto w
	}
	mn = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if mn != 1664249962 {
		goto cg
	}
	m.StepsLeft = b - 1
	mq = Fn3139(m, e, 3, 1)
	a = m.M
	b = m.StepsLeft
	mr = m.ExcPending
	if mr != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	g0 = Fn2111(m, e)
	a = m.M
	b = m.StepsLeft
	ms = m.ExcPending
	if ms != 0 {
		goto a
	}
	if g0 != 0 {
		g = l1
		l = i
		h = g0
		j = d
		n = e
		k = f
		goto b
	}
x:
	dm = 0
	m.StepsLeft = b - 1
	Fn10345(m, dm, 2, 8511455, dm)
	a = m.M
	b = m.StepsLeft
	mt = m.ExcPending
	if mt != 0 {
		goto a
	}
	g = l1
	l = i
	h = dm
	j = d
	n = e
	k = f
	goto b
bi:
	m.StepsLeft = b - 1
	mi = Fn2111(m, e)
	a = m.M
	b = m.StepsLeft
	mj = m.ExcPending
	if mj != 0 {
		goto a
	}
	g = l1
	l = i
	h = mi
	j = d
	n = e
	k = f
	goto b
bh:
	m.StepsLeft = b - 1
	mg = Fn2110(m, e, 1)
	a = m.M
	b = m.StepsLeft
	mh = m.ExcPending
	if mh != 0 {
		goto a
	}
	g = l1
	l = i
	h = mg
	j = d
	n = e
	k = f
	goto b
bg:
	m.StepsLeft = b - 1
	me = Fn2110(m, e, 0)
	a = m.M
	b = m.StepsLeft
	mf = m.ExcPending
	if mf != 0 {
		goto a
	}
	g = l1
	l = i
	h = me
	j = d
	n = e
	k = f
	goto b
bf:
	dh = 0
	m.StepsLeft = b - 1
	l3 = Fn3139(m, e, 11, 1)
	a = m.M
	b = m.StepsLeft
	l4 = m.ExcPending
	if l4 != 0 {
		goto a
	}
	if l3 != 0 {
		g = l1
		l = i
		h = dh
		j = d
		n = e
		k = f
		goto b
	}
	gW = 16
	m.StepsLeft = b - 1
	l5 = Fn3126(m, e, d+gW, gW)
	a = m.M
	b = m.StepsLeft
	l6 = m.ExcPending
	if l6 != 0 {
		goto a
	}
	if l5 != 16 {
		g = l1
		l = i
		h = dh
		j = d
		n = e
		k = f
		goto b
	}
	ba = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if ba == 12 {
		goto ch
	}
	if base.B2i32(ba&2147483631 != 108)&base.B2i32(65 <= uint32(ba))|base.B2i32(ba < 13) != 0 {
		g = l1
		l = i
		h = dh
		j = d
		n = e
		k = f
		goto b
	}
	m.StepsLeft = b - 1
	dj = Fn4986(m, 1, 24)
	a = m.M
	b = m.StepsLeft
	mb = m.ExcPending
	if mb != 0 {
		goto a
	}
	mc = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(dj))) = mc
	gX = *(*int32)(unsafe.Add(a, uint32(d)+24))
	gY = gX >> 31
	*(*int32)(unsafe.Add(a, uint32(dj)+4)) = gX ^ gY - gY
	md = int32(*(*uint16)(unsafe.Add(a, uint32(d)+30)))
	dk = dj
	gZ = md
ci:
	*(*int32)(unsafe.Add(a, uint32(dk)+16)) = gZ
	g = l1
	l = i
	h = dk
	j = d
	n = e
	k = f
	goto b
be:
	gR = 0
	m.StepsLeft = b - 1
	lV = Fn3139(m, e, 11, 1)
	a = m.M
	b = m.StepsLeft
	lW = m.ExcPending
	if lW != 0 {
		goto a
	}
	if lV != 0 {
		g = l1
		l = i
		h = gR
		j = d
		n = e
		k = f
		goto b
	}
	m.StepsLeft = b - 1
	lX = Fn3126(m, e, d+16, 8)
	a = m.M
	b = m.StepsLeft
	lY = m.ExcPending
	if lY != 0 {
		goto a
	}
	if lX != 8 {
		g = l1
		l = i
		h = gR
		j = d
		n = e
		k = f
		goto b
	}
	m.StepsLeft = b - 1
	dg = Fn4986(m, 1, 24)
	a = m.M
	b = m.StepsLeft
	lZ = m.ExcPending
	if lZ != 0 {
		goto a
	}
	gS = *(*int32)(unsafe.Add(a, uint32(d)+16))
	a9 = 16711935
	gT = 8
	gU = 24
	*(*int32)(unsafe.Add(a, uint32(dg)+4)) = base.I32_rotr(gS&a9, gT) | base.I32_rotr(gS, gU)&a9
	gV = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(dg))) = base.I32_rotr(gV&a9, gT) | base.I32_rotr(gV, gU)&a9
	g = l1
	l = i
	h = dg
	j = d
	n = e
	k = f
	goto b
bj:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 64
	a1 = 0
	m.StepsLeft = b - 1
	ls = Fn3139(m, e, 5, 1)
	a = m.M
	b = m.StepsLeft
	lt = m.ExcPending
	if lt != 0 {
		goto a
	}
	if ls != 0 {
		g = l1
		l = i
		h = a1
		j = d
		n = e
		k = f
		goto b
	}
	gC = d + 16
	m.StepsLeft = b - 1
	lu = Fn3126(m, e, gC, 64)
	a = m.M
	b = m.StepsLeft
	lv = m.ExcPending
	if lv != 0 {
		goto a
	}
	if lu != 64 {
		g = l1
		l = i
		h = a1
		j = d
		n = e
		k = f
		goto b
	}
	m.StepsLeft = b - 1
	z = Fn4986(m, 1, 65)
	a = m.M
	b = m.StepsLeft
	lw = m.ExcPending
	if lw != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	lx = Fn2097(m, z, d+12, gC, 64)
	a = m.M
	b = m.StepsLeft
	ly = m.ExcPending
	if ly != 0 {
		goto a
	}
	if lx != 0 {
		goto cj
	}
ck:
	m.StepsLeft = b - 1
	cM = Fn4986(m, 1, 24)
	a = m.M
	b = m.StepsLeft
	lN = m.ExcPending
	if lN != 0 {
		goto a
	}
	cN = 0
	cP = 4
	cQ = 0
	av = cN
	cO = cP
	w = cQ
cl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if av != 5 {
		goto cm
	}
	a5 = w + 5
	gJ = a5 + w
	if uint32(gJ) < uint32(a5) {
		goto cn
	}
	gK = gJ
co:
	cS = a5
	cU = w - 1
	cW = 0
	aw = cS
	cT = cU
	cV = cW
cp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aw != gK {
		goto cq
	}
	a6 = 5
	gL = a6 + w
	if uint32(gL) < uint32(a6) {
		goto cr
	}
	gM = gL
cs:
	cY = a6
	c0 = w - 1
	c2 = 0
	ax = cY
	cZ = c0
	c1 = c2
ct:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ax != gM {
		goto cu
	}
	lR = base.I32_div_u_s(cV-c1, int32(20))
	*(*int32)(unsafe.Add(a, uint32(cM))) = lR
	a7 = w*3 + 5
	gN = a7 + w
	if uint32(gN) < uint32(a7) {
		goto cv
	}
	gO = gN
cw:
	c4 = a7
	c6 = w - 1
	c8 = 0
	ay = c4
	c5 = c6
	c7 = c8
cx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ay != gO {
		goto cy
	}
	a8 = w<<1 + 5
	gP = a8 + w
	if uint32(gP) < uint32(a8) {
		goto cz
	}
	gQ = gP
cA:
	da = a8
	dc = w - 1
	de = 0
	az = da
	db = dc
	dd = de
cB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if az != gQ {
		goto cC
	}
	lU = base.I32_div_u_s(c7-dd, int32(20))
	*(*int32)(unsafe.Add(a, uint32(cM)+4)) = lU
	aN = z
	aO = cM
	goto k
bd:
	gt = 0
	m.StepsLeft = b - 1
	lg = Fn3139(m, e, 5, 1)
	a = m.M
	b = m.StepsLeft
	lh = m.ExcPending
	if lh != 0 {
		goto a
	}
	if lg != 0 {
		g = l1
		l = i
		h = gt
		j = d
		n = e
		k = f
		goto b
	}
	T = d + 16
	m.StepsLeft = b - 1
	li = Fn3126(m, e, T, 32)
	a = m.M
	b = m.StepsLeft
	lj = m.ExcPending
	if lj != 0 {
		goto a
	}
	if li != 32 {
		g = l1
		l = i
		h = gt
		j = d
		n = e
		k = f
		goto b
	}
	m.StepsLeft = b - 1
	aW = Fn4986(m, 1, 24)
	a = m.M
	b = m.StepsLeft
	lk = m.ExcPending
	if lk != 0 {
		goto a
	}
	ci = 0
	ck = 4
	cl = 0
	ao = ci
	cj = ck
	v = cl
cD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ao != 5 {
		goto cE
	}
	aX = v + 5
	gu = aX + v
	if uint32(gu) < uint32(aX) {
		goto cF
	}
	gv = gu
cG:
	cn = aX
	cp = v - 1
	cr = 0
	ap = cn
	co = cp
	cq = cr
cH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ap != gv {
		goto cI
	}
	aY = 5
	gw = aY + v
	if uint32(gw) < uint32(aY) {
		goto cJ
	}
	gx = gw
cK:
	ct = aY
	cv = v - 1
	cx = 0
	aq = ct
	cu = cv
	cw = cx
cL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aq != gx {
		goto cM
	}
	lo = base.I32_div_u_s(cq-cw, int32(20))
	*(*int32)(unsafe.Add(a, uint32(aW))) = lo
	aZ = v*3 + 5
	gy = aZ + v
	if uint32(gy) < uint32(aZ) {
		goto cN
	}
	gz = gy
cO:
	cz = aZ
	cB = v - 1
	cD = 0
	ar = cz
	cA = cB
	cC = cD
cP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ar != gz {
		goto cQ
	}
	a0 = v<<1 + 5
	gA = a0 + v
	if uint32(gA) < uint32(a0) {
		goto cR
	}
	gB = gA
cS:
	cF = a0
	cH = v - 1
	cJ = 0
	as = cF
	cG = cH
	cI = cJ
cT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if as != gB {
		goto cU
	}
	*(*int64)(unsafe.Add(a, uint32(aW)+16)) = 0
	lr = base.I32_div_u_s(cC-cI, int32(20))
	*(*int32)(unsafe.Add(a, uint32(aW)+4)) = lr
	g = l1
	l = i
	h = aW
	j = d
	n = e
	k = f
	goto b
bc:
	gn = 0
	m.StepsLeft = b - 1
	la = Fn3139(m, e, 8, 1)
	a = m.M
	b = m.StepsLeft
	lb = m.ExcPending
	if lb != 0 {
		goto a
	}
	if la != 0 {
		g = l1
		l = i
		h = gn
		j = d
		n = e
		k = f
		goto b
	}
	m.StepsLeft = b - 1
	lc = Fn3126(m, e, d+16, 9)
	a = m.M
	b = m.StepsLeft
	ld = m.ExcPending
	if ld != 0 {
		goto a
	}
	if uint32(lc) < 9 {
		g = l1
		l = i
		h = gn
		j = d
		n = e
		k = f
		goto b
	}
	m.StepsLeft = b - 1
	aU = Fn4986(m, 1, 24)
	a = m.M
	b = m.StepsLeft
	le = m.ExcPending
	if le != 0 {
		goto a
	}
	lf = int32(*(*uint8)(unsafe.Add(a, uint32(d)+24)))
	*(*int32)(unsafe.Add(a, uint32(aU)+16)) = lf
	gp = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aV = 16711935
	gq = 8
	gr = 24
	*(*int32)(unsafe.Add(a, uint32(aU))) = base.I32_rotr(gp&aV, gq) | base.I32_rotr(gp, gr)&aV
	gs = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(aU)+4)) = base.I32_rotr(gs&aV, gq) | base.I32_rotr(gs, gr)&aV
	g = l1
	l = i
	h = aU
	j = d
	n = e
	k = f
	goto b
bb:
	if aS != 0 {
		goto cV
	}
	m.StepsLeft = b - 1
	k8 = Fn2108(m, e, 0)
	a = m.M
	b = m.StepsLeft
	k9 = m.ExcPending
	if k9 != 0 {
		goto a
	}
	g = l1
	l = i
	h = k8
	j = d
	n = e
	k = f
	goto b
ba:
	gk = 0
	m.StepsLeft = b - 1
	kZ = Fn3139(m, e, 3, 1)
	a = m.M
	b = m.StepsLeft
	k0 = m.ExcPending
	if k0 != 0 {
		goto a
	}
	if kZ != 0 {
		g = l1
		l = i
		h = gk
		j = d
		n = e
		k = f
		goto b
	}
	m.StepsLeft = b - 1
	k1 = Fn3126(m, e, d+16, 5)
	a = m.M
	b = m.StepsLeft
	k2 = m.ExcPending
	if k2 != 0 {
		goto a
	}
	if k1 != 5 {
		g = l1
		l = i
		h = gk
		j = d
		n = e
		k = f
		goto b
	}
	m.StepsLeft = b - 1
	an = Fn4986(m, 1, 24)
	a = m.M
	b = m.StepsLeft
	k3 = m.ExcPending
	if k3 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(an)+20)) = 3
	k4 = int32(*(*uint16)(unsafe.Add(a, uint32(d)+16)))
	*(*int32)(unsafe.Add(a, uint32(an))) = k4
	k5 = int32(*(*uint16)(unsafe.Add(a, uint32(d)+18)))
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = k5
	gl = int32(*(*uint8)(unsafe.Add(a, uint32(d)+20)))
	gm = 7
	*(*int32)(unsafe.Add(a, uint32(an)+16)) = int32(uint32(base.I32_extend8_s(gl))>>(uint(gm)%32)) & (gl&gm + 1)
	g = l1
	l = i
	h = an
	j = d
	n = e
	k = f
	goto b
cV:
	m.StepsLeft = b - 1
	k6 = Fn2108(m, e, aS)
	a = m.M
	b = m.StepsLeft
	k7 = m.ExcPending
	if k7 != 0 {
		goto a
	}
	g = l1
	l = i
	h = k6
	j = d
	n = e
	k = f
	goto b
cE:
	ll = int32(*(*uint8)(unsafe.Add(a, uint32(T+int32(uint32(ao)>>3)))))
	cm = 1
	ci = ao + cm
	ck = cj - cm
	cl = int32(int64(int32(uint32(ll)>>(uint((ao^-1)&7)%32))&cm<<(uint(cj)%32)) + int64(v))
	ao = ci
	cj = ck
	v = cl
	goto cD
cF:
	gv = aX
	goto cG
cI:
	lm = int32(*(*uint8)(unsafe.Add(a, uint32(T+int32(uint32(ap)>>3)))))
	cs = 1
	cn = ap + cs
	cp = co - cs
	cr = int32(int64(int32(uint32(lm)>>(uint((ap^-1)&7)%32))&cs<<(uint(co)%32)) + int64(cq))
	ap = cn
	co = cp
	cq = cr
	goto cH
cJ:
	gx = aY
	goto cK
cM:
	ln = int32(*(*uint8)(unsafe.Add(a, uint32(T+int32(uint32(aq)>>3)))))
	cy = 1
	ct = aq + cy
	cv = cu - cy
	cx = int32(int64(int32(uint32(ln)>>(uint((aq^-1)&7)%32))&cy<<(uint(cu)%32)) + int64(cw))
	aq = ct
	cu = cv
	cw = cx
	goto cL
cN:
	gz = aZ
	goto cO
cQ:
	lp = int32(*(*uint8)(unsafe.Add(a, uint32(T+int32(uint32(ar)>>3)))))
	cE = 1
	cz = ar + cE
	cB = cA - cE
	cD = int32(int64(int32(uint32(lp)>>(uint((ar^-1)&7)%32))&cE<<(uint(cA)%32)) + int64(cC))
	ar = cz
	cA = cB
	cC = cD
	goto cP
cR:
	gB = a0
	goto cS
cU:
	lq = int32(*(*uint8)(unsafe.Add(a, uint32(T+int32(uint32(as)>>3)))))
	cK = 1
	cF = as + cK
	cH = cG - cK
	cJ = int32(int64(int32(uint32(lq)>>(uint((as^-1)&7)%32))&cK<<(uint(cG)%32)) + int64(cI))
	as = cF
	cG = cH
	cI = cJ
	goto cT
cj:
	m.StepsLeft = b - 1
	lz = Fn3139(m, e, 8, 0)
	a = m.M
	b = m.StepsLeft
	lA = m.ExcPending
	if lA != 0 {
		goto a
	}
	if lz != 0 {
		aN = z
		aO = a1
		goto k
	}
	m.StepsLeft = b - 1
	A = Fn3145(m, e, -1)
	a = m.M
	b = m.StepsLeft
	lB = m.ExcPending
	if lB != 0 {
		goto a
	}
	if A == 0 {
		aN = z
		aO = a1
		goto k
	}
	a2 = 0
	gD = 1
cW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gE = *(*int32)(unsafe.Add(a, uint32(A)+12))
	a3 = gD << 1
	if uint32(int32(base.Ui32(int32(-1))>>(uint(base.I32_ctz(a3))%32))) < uint32(gE) {
		goto cX
	}
	gF = a3 * gE
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = gF
	m.StepsLeft = b - 1
	at = Fn4995(m, a2, 1, gF, 0)
	a = m.M
	b = m.StepsLeft
	lC = m.ExcPending
	if lC != 0 {
		goto a
	}
	if at == 0 {
		goto cY
	}
	lH = *(*int32)(unsafe.Add(a, uint32(A)+12))
	m.StepsLeft = b - 1
	cL = Fn2097(m, at, d+8, A+16, lH)
	a = m.M
	b = m.StepsLeft
	lI = m.ExcPending
	if lI != 0 {
		goto a
	}
	if 32767 < a3 {
		au = at
		a4 = cL
		goto T
	}
	if cL == -5 {
		a2 = at
		gD = a3
		goto cW
	}
	au = at
	a4 = cL
T:
	lJ = int32(*(*uint8)(unsafe.Add(a, uint32(A)+4)))
	if lJ&64 != 0 {
		goto U
	}
	lK = *(*int32)(unsafe.Add(a, uint32(A)))
	gH = lK - 1
	*(*int32)(unsafe.Add(a, uint32(A))) = gH
	if gH != 0 {
		goto U
	}
	m.StepsLeft = b - 1
	Fn4930(m, A)
	a = m.M
	b = m.StepsLeft
	lL = m.ExcPending
	if lL != 0 {
		goto a
	}
U:
	if a4 != 0 {
		goto V
	}
	gI = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if gI == 0 {
		goto V
	}
	base.MemoryCopy(m, z, au, gI)
V:
	if au != 0 {
		goto cZ
	}
c0:
	if a4 != 0 {
		aN = z
		aO = 0
		goto k
	}
	goto ck
cX:
	au = a2
	a4 = -4
	goto T
cY:
	m.StepsLeft = b - 1
	Fn4930(m, z)
	a = m.M
	b = m.StepsLeft
	lD = m.ExcPending
	if lD != 0 {
		goto a
	}
	lE = int32(*(*uint8)(unsafe.Add(a, uint32(A)+4)))
	if lE&64 != 0 {
		goto v
	}
	lF = *(*int32)(unsafe.Add(a, uint32(A)))
	gG = lF - 1
	*(*int32)(unsafe.Add(a, uint32(A))) = gG
	if gG != 0 {
		goto v
	}
	m.StepsLeft = b - 1
	Fn4930(m, A)
	a = m.M
	b = m.StepsLeft
	lG = m.ExcPending
	if lG != 0 {
		goto a
	}
	goto v
cZ:
	m.StepsLeft = b - 1
	Fn4930(m, au)
	a = m.M
	b = m.StepsLeft
	lM = m.ExcPending
	if lM != 0 {
		goto a
	}
	goto c0
cm:
	lO = int32(*(*uint8)(unsafe.Add(a, uint32(z+int32(uint32(av)>>3)))))
	cR = 1
	cN = av + cR
	cP = cO - cR
	cQ = int32(int64(int32(uint32(lO)>>(uint((av^-1)&7)%32))&cR<<(uint(cO)%32)) + int64(w))
	av = cN
	cO = cP
	w = cQ
	goto cl
cn:
	gK = a5
	goto co
cq:
	lP = int32(*(*uint8)(unsafe.Add(a, uint32(z+int32(uint32(aw)>>3)))))
	cX = 1
	cS = aw + cX
	cU = cT - cX
	cW = int32(int64(int32(uint32(lP)>>(uint((aw^-1)&7)%32))&cX<<(uint(cT)%32)) + int64(cV))
	aw = cS
	cT = cU
	cV = cW
	goto cp
cr:
	gM = a6
	goto cs
cu:
	lQ = int32(*(*uint8)(unsafe.Add(a, uint32(z+int32(uint32(ax)>>3)))))
	c3 = 1
	cY = ax + c3
	c0 = cZ - c3
	c2 = int32(int64(int32(uint32(lQ)>>(uint((ax^-1)&7)%32))&c3<<(uint(cZ)%32)) + int64(c1))
	ax = cY
	cZ = c0
	c1 = c2
	goto ct
cv:
	gO = a7
	goto cw
cy:
	lS = int32(*(*uint8)(unsafe.Add(a, uint32(z+int32(uint32(ay)>>3)))))
	c9 = 1
	c4 = ay + c9
	c6 = c5 - c9
	c8 = int32(int64(int32(uint32(lS)>>(uint((ay^-1)&7)%32))&c9<<(uint(c5)%32)) + int64(c7))
	ay = c4
	c5 = c6
	c7 = c8
	goto cx
cz:
	gQ = a8
	goto cA
cC:
	lT = int32(*(*uint8)(unsafe.Add(a, uint32(z+int32(uint32(az)>>3)))))
	df = 1
	da = az + df
	dc = db - df
	de = int32(int64(int32(uint32(lT)>>(uint((az^-1)&7)%32))&df<<(uint(db)%32)) + int64(dd))
	az = da
	db = dc
	dd = de
	goto cB
ch:
	m.StepsLeft = b - 1
	di = Fn4986(m, 1, 24)
	a = m.M
	b = m.StepsLeft
	l7 = m.ExcPending
	if l7 != 0 {
		goto a
	}
	l8 = int32(*(*uint16)(unsafe.Add(a, uint32(d)+20)))
	*(*int32)(unsafe.Add(a, uint32(di))) = l8
	l9 = int32(*(*uint16)(unsafe.Add(a, uint32(d)+22)))
	*(*int32)(unsafe.Add(a, uint32(di)+4)) = l9
	ma = int32(*(*uint8)(unsafe.Add(a, uint32(d)+27)))
	dk = di
	gZ = ma
	goto ci
cg:
	if dl <= 0 {
		goto x
	}
	m.StepsLeft = b - 1
	mo = Fn3139(m, e, dl-8, 1)
	a = m.M
	b = m.StepsLeft
	mp = m.ExcPending
	if mp != 0 {
		goto a
	}
	if mo == 0 {
		goto J
	}
	goto x
cc:
	mx = *(*int32)(unsafe.Add(a, uint32(d+20)))
	if mx != 541934160 {
		g = l1
		l = i
		h = K
		j = d
		n = e
		k = f
		goto b
	}
	goto l
cd:
	if dn == 2147483647 {
		g = l1
		l = i
		h = K
		j = d
		n = e
		k = f
		goto b
	}
	do = dn + 1
	goto ce
cf:
	if uint32(do) < 9 {
		g = l1
		l = i
		h = K
		j = d
		n = e
		k = f
		goto b
	}
	m.StepsLeft = b - 1
	mD = Fn3126(m, e, d+16, 9)
	a = m.M
	b = m.StepsLeft
	mE = m.ExcPending
	if mE != 0 {
		goto a
	}
	if mD != 9 {
		g = l1
		l = i
		h = K
		j = d
		n = e
		k = f
		goto b
	}
	g5 = int32(*(*uint16)(unsafe.Add(a, uint32(d)+16)))
	g6 = 8
	g7 = base.I32_extend16_s(g5<<(uint(g6)%32) | int32(uint32(g5)>>(uint(g6)%32)))
	if g7 <= 0 {
		goto l
	}
	g8 = int32(*(*uint16)(unsafe.Add(a, uint32(d)+18)))
	g9 = 8
	ha = base.I32_extend16_s(g8<<(uint(g9)%32) | int32(uint32(g8)>>(uint(g9)%32)))
	if ha <= 0 {
		goto l
	}
	hb = int32(*(*uint8)(unsafe.Add(a, uint32(d)+24)))
	if 31 < uint32((hb-1)&255) {
		goto l
	}
	m.StepsLeft = b - 1
	aA = Fn4986(m, 1, 24)
	a = m.M
	b = m.StepsLeft
	mF = m.ExcPending
	if mF != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aA)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(aA)+16)) = hb
	*(*int32)(unsafe.Add(a, uint32(aA)+4)) = ha
	*(*int32)(unsafe.Add(a, uint32(aA))) = g7
	g = l1
	l = i
	h = aA
	j = d
	n = e
	k = f
	goto b
c1:
	hg = *(*int32)(unsafe.Add(a, uint32(F)))
	if hg != 0 {
		goto c2
	}
	hh = 256
c3:
	*(*int32)(unsafe.Add(a, uint32(F))) = hh
	hi = *(*int32)(unsafe.Add(a, uint32(F)+4))
	if hi != 0 {
		goto c4
	}
	hj = 256
c5:
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = hj
	g = l1
	l = i
	h = F
	j = d
	n = e
	k = f
	goto b
S:
	goto c1
ca:
	mW = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int32)(unsafe.Add(a, uint32(F))) = mW
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = hf
	mX = int32(*(*uint8)(unsafe.Add(a, uint32(d)+17)))
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = mX
	goto cb
c2:
	hh = hg
	goto c3
c4:
	hj = hi
	goto c5
b5:
	dv = 1
	ho = hl - dv
	if ho != 0 {
		dt = dt + dv
		du = du + dv
		hl = ho
		goto b4
	}
	hp = 0
	goto b6
b7:
	if U == 76 {
		m6 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+25)))
		hs = int32(*(*uint8)(unsafe.Add(a, uint32(d)+26)))
		ht = 1
		*(*int32)(unsafe.Add(a, uint32(V))) = m6 | hs&63<<8 + ht
		m7 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+27)))
		m8 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+28)))
		dw = m7<<2 | int32(uint32(hs)>>6) | m8&15<<10 + ht
		goto R
	}
	if U != 32 {
		goto b8
	}
	m2 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+30)))
	m3 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+31)))
	hq = 63
	hr = 8
	*(*int32)(unsafe.Add(a, uint32(V))) = m2 | m3&hq<<(uint(hr)%32)
	m4 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	m5 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+33)))
	dw = m4 | m5&hq<<(uint(hr)%32)
	goto R
bW:
	base.MemoryFill(m, bb, int32(0), int32(40))
	goto bX
W:
	r = 2
	goto d
e:
	*(*uint8)(unsafe.Add(a, uint32(c)+56)) = uint8(E)
	*(*uint8)(unsafe.Add(a, uint32(c)+9)) = uint8(t)
	*(*uint8)(unsafe.Add(a, uint32(c)+174)) = uint8(u)
	*(*uint8)(unsafe.Add(a, uint32(c)+10)) = uint8(x)
	r = y
	goto d
m:
	y = 2
	goto e
f:
	jD = 0
	if base.B2i32(bb == jD)|D == jD {
		goto c6
	}
	if D != 0 {
		r = D
		goto d
	}
c7:
	e6 = l1
	e7 = i
	e8 = d
	e9 = e
	fa = f
	fb = 0
	goto Q
X:
	D = 0
	goto f
c8:
	D = 2
	goto f
Y:
	goto c8
bZ:
	hA = c + 273
	bc = hz
c9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	hB = Fn2078(m, 1, c+312, bc, c+308, c+356)
	a = m.M
	b = m.StepsLeft
	nj = m.ExcPending
	if nj != 0 {
		goto a
	}
	if hB != 0 {
		r = hB
		goto d
	}
	bd = *(*int32)(unsafe.Add(a, uint32(c)+360))
	if bd != 1717924457 {
		goto da
	}
	oX = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+59)) = uint8(oX)
	oY = *(*int32)(unsafe.Add(a, uint32(c)+372))
	bz = oY
db:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bz == 0 {
		goto g
	}
	m.StepsLeft = b - 1
	jf = Fn2078(m, 2, c+312, bz, c+308, c+396)
	a = m.M
	b = m.StepsLeft
	oZ = m.ExcPending
	if oZ != 0 {
		goto a
	}
	if jf != 0 {
		bD = jf
		goto y
	}
	o0 = *(*int32)(unsafe.Add(a, uint32(c)+400))
	if o0 == 1735223652 {
		goto dc
	}
	ps = *(*int32)(unsafe.Add(a, uint32(c)+412))
	m.StepsLeft = b - 1
	jz = Fn2079(m, c+312, ps)
	a = m.M
	b = m.StepsLeft
	pt = m.ExcPending
	if pt != 0 {
		goto a
	}
	if jz != 0 {
		bD = jz
		goto y
	}
dd:
	pu = *(*int32)(unsafe.Add(a, uint32(c)+396))
	bz = bz - pu
	goto db
de:
	pw = int32(*(*uint8)(unsafe.Add(a, uint32(c)+56)))
	if pw != 0 {
		goto df
	}
	jB = 4
dg:
	r = jB
	goto d
g:
	pv = *(*int32)(unsafe.Add(a, uint32(c)+356))
	jA = bc - pv
	if jA != 0 {
		bc = jA
		goto c9
	}
	goto de
da:
	if bd != 1718511977 {
		goto dh
	}
	oy = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+58)) = uint8(oy)
	iS = 4
	iT = *(*int32)(unsafe.Add(a, uint32(c)+372))
	oz = *(*int32)(unsafe.Add(a, uint32(c)+364))
	if oz != 0 {
		goto di
	}
	ai = 2
dj:
	if uint32(iT) < uint32(ai) {
		r = iS
		goto d
	}
	oA = *(*int32)(unsafe.Add(a, uint32(c)+312))
	oB = *(*int32)(unsafe.Add(a, uint32(c)+316))
	m.StepsLeft = b - 1
	iU = m.T0[oB].(func(*base.Module, int32, int32) int32)(m, oA, ai)
	a = m.M
	b = m.StepsLeft
	oC = m.ExcPending
	if oC != 0 {
		goto a
	}
	if iU == 0 {
		goto W
	}
	qi = *(*int64)(unsafe.Add(a, uint32(c)+328))
	*(*int64)(unsafe.Add(a, uint32(c)+328)) = qi + base.I64_extend_i32_u(ai)
	eD = iU
	eE = ai
	eF = 0
dk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if eE != 0 {
		goto dl
	}
	oE = int32(*(*uint8)(unsafe.Add(a, uint32(c)+57)))
	oF = int32(*(*uint8)(unsafe.Add(a, uint32(c)+56)))
	eG = iT - ai
	I = oF
	J = oE
	iW = eF + 1
dm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iX = iW - 1
	if iX != 0 {
		goto dn
	}
	jd = I
	je = J
do:
	*(*uint8)(unsafe.Add(a, uint32(c)+57)) = uint8(je)
	*(*uint8)(unsafe.Add(a, uint32(c)+56)) = uint8(jd)
	goto g
dh:
	if bd != 1886548073 {
		goto dp
	}
	np = *(*int32)(unsafe.Add(a, uint32(c)+372))
	dz = np
dq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	hF = Fn2078(m, 2, c+312, dz, c+308, c+376)
	a = m.M
	b = m.StepsLeft
	nq = m.ExcPending
	if nq != 0 {
		goto a
	}
	if hF != 0 {
		bw = hF
		goto z
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)+392))
	hG = *(*int32)(unsafe.Add(a, uint32(c)+380))
	if hG != 1634562153 {
		goto dr
	}
	is = 4
	if uint32(W) < uint32(is) {
		D = is
		goto f
	}
	ei = 2
	ej = *(*int32)(unsafe.Add(a, uint32(c)+312))
	ek = *(*int32)(unsafe.Add(a, uint32(c)+316))
	m.StepsLeft = b - 1
	it = m.T0[ek].(func(*base.Module, int32, int32) int32)(m, ej, 4)
	a = m.M
	b = m.StepsLeft
	nV = m.ExcPending
	if nV != 0 {
		goto a
	}
	if it == 0 {
		D = ei
		goto f
	}
	iu = 4
	el = it
	em = iu
	en = 0
ds:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if em != 0 {
		goto dt
	}
	nX = *(*int32)(unsafe.Add(a, uint32(c)+384))
	if nX != 0 {
		goto du
	}
	aC = 2
dv:
	nY = *(*int32)(unsafe.Add(a, uint32(c)+388))
	iw = 1
	bo = nY & iw
	eo = aC | iw
	if bo != 0 {
		goto dw
	}
	ix = -129
dx:
	qh = *(*int64)(unsafe.Add(a, uint32(c)+328))
	aD = bo + 1
	nZ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+56)))
	n0 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+109)))
	aE = iu
	ep = nZ
	aF = n0
	bp = 0
	bJ = qh + 4
dy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bp == en {
		goto dz
	}
	if base.B2i32(bp == 32)|base.B2i32(31 < uint32(aF&255)) != 0 {
		goto dA
	}
	eq = aE + eo
	if uint32(W) < uint32(eq) {
		goto Z
	}
	m.StepsLeft = b - 1
	er = m.T0[ek].(func(*base.Module, int32, int32) int32)(m, ej, eo)
	a = m.M
	b = m.StepsLeft
	n1 = m.ExcPending
	if n1 != 0 {
		goto a
	}
	if er == 0 {
		D = ei
		goto f
	}
	es = er
	et = aC
	bq = 0
dB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if et != 0 {
		goto dC
	}
	eu = er + aC
	ev = 1
	br = 0
dD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ev != 0 {
		goto dE
	}
	bs = 0
	ew = ep
	bt = eq
	ac = aF
	aQ = bJ + base.I64_extend_i32_u(eo)
dF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bs != br {
		goto dG
	}
	aE = br*aD + eq
	ep = ew
	aF = ac
	bp = bp + 1
	bJ = aQ
	goto dy
dH:
	ow = *(*int32)(unsafe.Add(a, uint32(c)+372))
	m.StepsLeft = b - 1
	iR = Fn2079(m, c+312, ow)
	a = m.M
	b = m.StepsLeft
	ox = m.ExcPending
	if ox != 0 {
		goto a
	}
	if iR != 0 {
		r = iR
		goto d
	}
	goto g
dI:
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = jV
	*(*uint8)(unsafe.Add(a, uint32(c)+11)) = uint8(be)
	ot = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(ot)
	*(*uint8)(unsafe.Add(a, uint32(c)+48)) = uint8(N)
	ou = *(*int32)(unsafe.Add(a, uint32(c)+372))
	m.StepsLeft = b - 1
	iQ = Fn2079(m, c+312, ou-N)
	a = m.M
	b = m.StepsLeft
	ov = m.ExcPending
	if ov != 0 {
		goto a
	}
	if iQ != 0 {
		r = iQ
		goto d
	}
	goto g
dp:
	if bd != 1836345712 {
		goto dH
	}
	hC = 4
	nk = *(*int32)(unsafe.Add(a, uint32(c)+364))
	if nk != 0 {
		goto dJ
	}
	N = 2
dK:
	if uint32(bc) < uint32(N) {
		r = hC
		goto d
	}
	jV = *(*int64)(unsafe.Add(a, uint32(c)+328))
	nl = *(*int32)(unsafe.Add(a, uint32(c)+312))
	nm = *(*int32)(unsafe.Add(a, uint32(c)+316))
	m.StepsLeft = b - 1
	hD = m.T0[nm].(func(*base.Module, int32, int32) int32)(m, nl, N)
	a = m.M
	b = m.StepsLeft
	nn = m.ExcPending
	if nn != 0 {
		goto a
	}
	if hD == 0 {
		goto W
	}
	*(*int64)(unsafe.Add(a, uint32(c)+328)) = jV + base.I64_extend_i32_u(N)
	dx = hD
	dy = N
	be = 0
dL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dy != 0 {
		goto dM
	}
	if uint32(be) <= 255 {
		goto dI
	}
	r = 3
	goto d
dJ:
	N = hC
	goto dK
dM:
	hE = 1
	no = int32(*(*uint8)(unsafe.Add(a, uint32(dx))))
	dx = dx + hE
	dy = dy - hE
	be = no | be<<8
	goto dL
q:
	os = *(*int32)(unsafe.Add(a, uint32(c)+376))
	iP = dz - os
	if iP != 0 {
		dz = iP
		goto dq
	}
	goto g
h:
	*(*uint8)(unsafe.Add(a, uint32(c)+56)) = uint8(ae)
	*(*uint8)(unsafe.Add(a, uint32(c)+9)) = uint8(ag)
	*(*uint8)(unsafe.Add(a, uint32(c)+174)) = uint8(af)
	*(*uint8)(unsafe.Add(a, uint32(c)+10)) = uint8(ah)
	if P != 1 {
		r = P
		goto d
	}
	goto q
Z:
	D = 4
	goto f
z:
	if bw != 1 {
		r = bw
		goto d
	}
	goto g
r:
	*(*uint8)(unsafe.Add(a, uint32(c)+56)) = uint8(bv)
	o = c + 8
	ad = 1
	n8 = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if n8 == 0 {
		O = ad
		goto i
	}
	n9 = int32(*(*uint8)(unsafe.Add(a, uint32(o)+166)))
	if n9 == 0 {
		O = ad
		goto i
	}
	oa = int32(*(*uint8)(unsafe.Add(a, uint32(o)+264)))
	if oa == 0 {
		O = ad
		goto i
	}
	eA = int32(*(*uint8)(unsafe.Add(a, uint32(o)+49)))
	if eA == 0 {
		goto aa
	}
	ob = int32(*(*uint8)(unsafe.Add(a, uint32(o)+52)))
	aG = c + 61
	eB = ob
dN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if eB == 0 {
		goto aa
	}
	oc = int32(*(*uint8)(unsafe.Add(a, uint32(aG+1))))
	if oc != eA {
		goto ab
	}
	od = int32(*(*uint8)(unsafe.Add(a, uint32(aG+2))))
	if od != 1 {
		goto ab
	}
	oe = 1
	*(*uint8)(unsafe.Add(a, uint32(o)+24)) = uint8(oe)
	of = int32(*(*uint8)(unsafe.Add(a, uint32(aG))))
	*(*uint8)(unsafe.Add(a, uint32(o)+25)) = uint8(of)
aa:
	og = int32(*(*uint8)(unsafe.Add(a, uint32(o)+24)))
	if og != 0 {
		goto A
	}
	iK = int32(*(*uint8)(unsafe.Add(a, uint32(o)+2)))
	if iK == 0 {
		goto ac
	}
	oh = int32(*(*uint8)(unsafe.Add(a, uint32(o)+101)))
	eC = c + 109
	iL = oh + 1
dO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iM = iL - 1
	if iM == 0 {
		goto ac
	}
	iN = eC + 2
	oi = int32(*(*uint8)(unsafe.Add(a, uint32(eC+1))))
	if oi != iK {
		eC = iN
		iL = iM
		goto dO
	}
	oj = 1
	*(*uint8)(unsafe.Add(a, uint32(o)+24)) = uint8(oj)
	ok = int32(*(*uint8)(unsafe.Add(a, uint32(iN))))
	*(*uint8)(unsafe.Add(a, uint32(o)+25)) = uint8(ok)
A:
	on = int32(*(*uint8)(unsafe.Add(a, uint32(o)+3)))
	m.StepsLeft = b - 1
	oo = Fn2083(m, o, on, 0)
	a = m.M
	b = m.StepsLeft
	if oo != 0 {
		O = ad
		goto i
	}
	op = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	if op != 0 {
		goto dP
	}
dQ:
	O = 0
i:
	if O == 0 {
		goto X
	}
	m.StepsLeft = b - 1
	iO = Fn2079(m, c+312, W-bu)
	a = m.M
	b = m.StepsLeft
	or = m.ExcPending
	if or != 0 {
		goto a
	}
	if iO == 0 {
		goto q
	}
	bw = iO
	goto z
dA:
	*(*int64)(unsafe.Add(a, uint32(c)+328)) = bJ
	*(*uint8)(unsafe.Add(a, uint32(c)+109)) = uint8(aF)
	bu = aE
	bv = 1
	goto r
dz:
	*(*int64)(unsafe.Add(a, uint32(c)+328)) = bJ
	*(*uint8)(unsafe.Add(a, uint32(c)+109)) = uint8(aF)
	bu = aE
	bv = ep
	goto r
dR:
	m.StepsLeft = b - 1
	iJ = Fn2079(m, c+312, W)
	a = m.M
	b = m.StepsLeft
	n7 = m.ExcPending
	if n7 != 0 {
		goto a
	}
	if iJ != 0 {
		bw = iJ
		goto z
	}
	goto q
dr:
	if hG != 1868787817 {
		goto dR
	}
	nr = int32(*(*uint8)(unsafe.Add(a, uint32(c)+174)))
	ns = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
	nt = int32(*(*uint8)(unsafe.Add(a, uint32(c)+56)))
	nu = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	E = nt
	u = nr
	B = 1
	t = nu
	dA = W
	x = ns
dS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	hH = Fn2078(m, 3, c+312, dA, c+308, c+396)
	a = m.M
	b = m.StepsLeft
	nv = m.ExcPending
	if nv != 0 {
		goto a
	}
	if hH != 0 {
		ae = E
		P = hH
		af = u
		ag = t
		ah = x
		goto h
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+412))
	bf = *(*int32)(unsafe.Add(a, uint32(c)+400))
	if bf != 1127315041 {
		goto dT
	}
	h0 = 4
	if uint32(C) < 3 {
		y = h0
		goto e
	}
	nK = *(*int32)(unsafe.Add(a, uint32(c)+312))
	nL = *(*int32)(unsafe.Add(a, uint32(c)+316))
	m.StepsLeft = b - 1
	h1 = m.T0[nL].(func(*base.Module, int32, int32) int32)(m, nK, 3)
	a = m.M
	b = m.StepsLeft
	nM = m.ExcPending
	if nM != 0 {
		goto a
	}
	if h1 == 0 {
		goto m
	}
	qg = *(*int64)(unsafe.Add(a, uint32(c)+328))
	*(*int64)(unsafe.Add(a, uint32(c)+328)) = qg + 3
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(h1)+2)))
	if bi&96 == 32 {
		y = h0
		goto e
	}
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(c)+272)))
	if base.B2i32(7 < uint32(dW))|base.B2i32(255 < uint32(B)) == 0 {
		goto dU
	}
	dY = 1
dV:
	m.StepsLeft = b - 1
	h6 = Fn2079(m, c+312, C-3)
	a = m.M
	b = m.StepsLeft
	nO = m.ExcPending
	if nO != 0 {
		goto a
	}
	if h6 != 0 {
		ae = dY
		P = h6
		af = u
		ag = t
		ah = x
		goto h
	}
	Y = dY
	Z = u
	aa = t
	ab = x
s:
	nU = *(*int32)(unsafe.Add(a, uint32(c)+396))
	ir = dA - nU
	if ir != 0 {
		E = Y
		u = Z
		B = B + 1
		t = aa
		dA = ir
		x = ab
		goto dS
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+56)) = uint8(Y)
	*(*uint8)(unsafe.Add(a, uint32(c)+9)) = uint8(aa)
	*(*uint8)(unsafe.Add(a, uint32(c)+174)) = uint8(Z)
	*(*uint8)(unsafe.Add(a, uint32(c)+10)) = uint8(ab)
	goto q
dW:
	m.StepsLeft = b - 1
	iq = Fn2079(m, c+312, C)
	a = m.M
	b = m.StepsLeft
	nT = m.ExcPending
	if nT != 0 {
		goto a
	}
	if iq != 0 {
		ae = E
		P = iq
		af = u
		ag = t
		ah = x
		goto h
	}
	Y = E
	Z = u
	aa = t
	ab = x
	goto s
dX:
	if uint32(C) < 29 {
		bm = 0
		bn = t
		goto B
	}
	h7 = 2
	h8 = *(*int32)(unsafe.Add(a, uint32(c)+312))
	h9 = *(*int32)(unsafe.Add(a, uint32(c)+316))
	m.StepsLeft = b - 1
	bj = m.T0[h9].(func(*base.Module, int32, int32) int32)(m, h8, 29)
	a = m.M
	b = m.StepsLeft
	nP = m.ExcPending
	if nP != 0 {
		goto a
	}
	if bj == 0 {
		y = h7
		goto e
	}
	jW = *(*int64)(unsafe.Add(a, uint32(c)+328))
	*(*int64)(unsafe.Add(a, uint32(c)+328)) = jW + 29
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(bj))))
	ia = int32(*(*uint8)(unsafe.Add(a, _consts[15])))
	if base.B2i32(dZ == 0)|base.B2i32(dZ != ia) != 0 {
		d3 = dZ
		d4 = ia
		goto ad
	}
	d0 = bj + 1
	d1 = 8480437
dY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(d1))))
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(d0))))
	if bk == 0 {
		d3 = bk
		d4 = d2
		goto ad
	}
	ib = 1
	if bk == d2 {
		d0 = d0 + ib
		d1 = d1 + ib
		goto dY
	}
	d3 = bk
	d4 = d2
ad:
	if d3-d4 == 0 {
		goto dZ
	}
	ie = -29
	if uint32(C) < 44 {
		bm = ie
		bn = t
		goto B
	}
	d5 = bj
	d6 = 8612720
	ig = 29
d0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ih = int32(*(*uint8)(unsafe.Add(a, uint32(d5))))
	ii = int32(*(*uint8)(unsafe.Add(a, uint32(d6))))
	if ih == ii {
		goto d1
	}
	ik = ih - ii
d2:
	if ik != 0 {
		bm = ie
		bn = t
		goto B
	}
	m.StepsLeft = b - 1
	d8 = m.T0[h9].(func(*base.Module, int32, int32) int32)(m, h8, 15)
	a = m.M
	b = m.StepsLeft
	nR = m.ExcPending
	if nR != 0 {
		goto a
	}
	if d8 == 0 {
		y = h7
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(c)+328)) = jW + 44
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(d8))))
	il = int32(*(*uint8)(unsafe.Add(a, _consts[16])))
	if base.B2i32(d9 == 0)|base.B2i32(d9 != il) != 0 {
		ed = d9
		ee = il
		goto ae
	}
	ea = d8 + 1
	eb = 8612750
d3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(eb))))
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(ea))))
	if bl == 0 {
		ed = bl
		ee = ec
		goto ae
	}
	im = 1
	if bl == ec {
		ea = ea + im
		eb = eb + im
		goto d3
	}
	ed = bl
	ee = ec
ae:
	if ed-ee != 0 {
		goto d4
	}
	in = 1
d5:
	bm = -44
	bn = in
B:
	ef = E
	io = bm
	eg = bn
	eh = x
d6:
	m.StepsLeft = b - 1
	ip = Fn2079(m, c+312, io+C)
	a = m.M
	b = m.StepsLeft
	nS = m.ExcPending
	if nS != 0 {
		goto a
	}
	if ip == 0 {
		Y = ef
		Z = u
		aa = eg
		ab = eh
		goto s
	}
	ae = ef
	P = ip
	af = u
	ag = eg
	ah = eh
	goto h
dT:
	if bf == 1131967841 {
		goto dX
	}
	if bf != 1769498992 {
		goto d7
	}
	aB = 4
	if C == 0 {
		y = aB
		goto e
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(c)+312))
	dK = *(*int32)(unsafe.Add(a, uint32(c)+316))
	m.StepsLeft = b - 1
	hQ = m.T0[dK].(func(*base.Module, int32, int32) int32)(m, dJ, 1)
	a = m.M
	b = m.StepsLeft
	nC = m.ExcPending
	if nC != 0 {
		goto a
	}
	if hQ == 0 {
		goto m
	}
	qf = *(*int64)(unsafe.Add(a, uint32(c)+328))
	dL = hQ
	dM = 1
	H = 0
d8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dM != 0 {
		goto d9
	}
	if H == 0 {
		y = aB
		goto e
	}
	hS = H + 1
	if uint32(C) < uint32(hS) {
		y = aB
		goto e
	}
	m.StepsLeft = b - 1
	hT = m.T0[dK].(func(*base.Module, int32, int32) int32)(m, dJ, 1)
	a = m.M
	b = m.StepsLeft
	nE = m.ExcPending
	if nE != 0 {
		goto a
	}
	if hT == 0 {
		goto m
	}
	dN = hT
	dO = 1
	X = 0
ea:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dO != 0 {
		goto eb
	}
	if X == 0 {
		y = aB
		goto e
	}
	hV = 1
	dP = hV
ec:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dP == H {
		goto ed
	}
	m.StepsLeft = b - 1
	hW = m.T0[dK].(func(*base.Module, int32, int32) int32)(m, dJ, 1)
	a = m.M
	b = m.StepsLeft
	nG = m.ExcPending
	if nG != 0 {
		goto a
	}
	if hW == 0 {
		goto m
	}
	dQ = hW
	dR = 1
	dS = 0
ee:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dR != 0 {
		goto ef
	}
	if dS != X {
		y = aB
		goto e
	}
	hY = dP + 1
	if hY != 34 {
		dP = hY
		goto ec
	}
	y = 3
	goto e
d7:
	if bf != 1701868393 {
		goto dW
	}
	if uint32(C) < 8 {
		goto eg
	}
	nw = *(*int32)(unsafe.Add(a, uint32(c)+312))
	nx = *(*int32)(unsafe.Add(a, uint32(c)+316))
	m.StepsLeft = b - 1
	dB = m.T0[nx].(func(*base.Module, int32, int32) int32)(m, nw, 8)
	a = m.M
	b = m.StepsLeft
	ny = m.ExcPending
	if ny != 0 {
		goto a
	}
	if dB == 0 {
		goto m
	}
	qe = *(*int64)(unsafe.Add(a, uint32(c)+328))
	*(*int64)(unsafe.Add(a, uint32(c)+328)) = qe + 8
	hI = 4
	dC = dB
	dD = hI
	bg = 0
eh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dD != 0 {
		goto ei
	}
	hK = 0
	hL = 4
	dE = dB + hL
	dF = hL
	bh = hK
ej:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dF != 0 {
		goto ek
	}
	if base.B2i32(bg == hK)|base.B2i32(bh == 0) != 0 {
		y = hI
		goto e
	}
	hN = 255
	hO = u & hN
	if base.B2i32(7 < uint32(hO))|base.B2i32(uint32(hN) < uint32(B)) == 0 {
		goto el
	}
	dH = 1
	dI = u
em:
	m.StepsLeft = b - 1
	hP = Fn2079(m, c+312, C-8)
	a = m.M
	b = m.StepsLeft
	nB = m.ExcPending
	if nB != 0 {
		goto a
	}
	if hP != 0 {
		ae = dH
		P = hP
		af = dI
		ag = t
		ah = x
		goto h
	}
	Y = dH
	Z = dI
	aa = t
	ab = x
	goto s
eg:
	y = 4
	goto e
ei:
	hJ = 1
	nz = int32(*(*uint8)(unsafe.Add(a, uint32(dC))))
	dC = dC + hJ
	dD = dD - hJ
	bg = nz | bg<<8
	goto eh
ek:
	hM = 1
	nA = int32(*(*uint8)(unsafe.Add(a, uint32(dE))))
	dE = dE + hM
	dF = dF - hM
	bh = nA | bh<<8
	goto ej
el:
	dG = c + 176 + hO*12
	*(*int32)(unsafe.Add(a, uint32(dG)+8)) = bh
	*(*int32)(unsafe.Add(a, uint32(dG)+4)) = bg
	*(*uint8)(unsafe.Add(a, uint32(dG))) = uint8(B)
	dH = E
	dI = u + 1
	goto em
d9:
	hR = 1
	nD = int32(*(*uint8)(unsafe.Add(a, uint32(dL))))
	dL = dL + hR
	dM = dM - hR
	H = nD | H<<8
	goto d8
eb:
	hU = 1
	nF = int32(*(*uint8)(unsafe.Add(a, uint32(dN))))
	dN = dN + hU
	dO = dO - hU
	X = nF | X<<8
	goto ea
ed:
	*(*int64)(unsafe.Add(a, uint32(c)+328)) = qf + base.I64_extend_i32_u(H-hV) + 2
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(c)+272)))
	if base.B2i32(7 < uint32(dT))|base.B2i32(255 < uint32(B|H|X)) == 0 {
		goto en
	}
	dV = 1
eo:
	m.StepsLeft = b - 1
	hZ = Fn2079(m, c+312, C-hS)
	a = m.M
	b = m.StepsLeft
	nJ = m.ExcPending
	if nJ != 0 {
		goto a
	}
	if hZ != 0 {
		ae = dV
		P = hZ
		af = u
		ag = t
		ah = x
		goto h
	}
	Y = dV
	Z = u
	aa = t
	ab = x
	goto s
ef:
	hX = 1
	nH = int32(*(*uint8)(unsafe.Add(a, uint32(dQ))))
	dQ = dQ + hX
	dR = dR - hX
	dS = nH | dS<<8
	goto ee
en:
	dU = hA + dT*3
	*(*uint8)(unsafe.Add(a, uint32(dU)+2)) = uint8(H)
	*(*uint8)(unsafe.Add(a, uint32(dU)+1)) = uint8(X)
	*(*uint8)(unsafe.Add(a, uint32(dU))) = uint8(B)
	nI = dT + 1
	*(*uint8)(unsafe.Add(a, uint32(c)+272)) = uint8(nI)
	dV = E
	goto eo
dU:
	h2 = 3
	dX = hA + dW*h2
	if bi&16 != 0 {
		goto ep
	}
	h3 = h2
eq:
	*(*uint8)(unsafe.Add(a, uint32(dX)+2)) = uint8(h3)
	if bi&32 != 0 {
		goto er
	}
	h4 = 10
es:
	if bi&64 != 0 {
		goto et
	}
	h5 = 8
eu:
	*(*uint8)(unsafe.Add(a, uint32(dX)+1)) = uint8(h5)
	*(*uint8)(unsafe.Add(a, uint32(dX))) = uint8(B)
	nN = dW + 1
	*(*uint8)(unsafe.Add(a, uint32(c)+272)) = uint8(nN)
	dY = E
	goto dV
ep:
	h3 = 1
	goto eq
er:
	h4 = 12
	goto es
et:
	h5 = h4
	goto eu
dZ:
	nQ = base.B2i32(uint32(B) < 256)
	if uint32(B) < 256 {
		goto ev
	}
	ic = 1
ew:
	if uint32(B) < 256 {
		goto ex
	}
	id = x
ey:
	ef = ic
	io = -29
	eg = t
	eh = id
	goto d6
ev:
	ic = E
	goto ew
ex:
	id = B
	goto ey
d1:
	d7 = 1
	ij = ig - d7
	if ij != 0 {
		d5 = d5 + d7
		d6 = d6 + d7
		ig = ij
		goto d0
	}
	ik = 0
	goto d2
d4:
	in = t
	goto d5
dt:
	iv = 1
	nW = int32(*(*uint8)(unsafe.Add(a, uint32(el))))
	el = el + iv
	em = em - iv
	en = nW | en<<8
	goto ds
du:
	aC = 4
	goto dv
dw:
	ix = -32769
	goto dx
dC:
	iy = 1
	n2 = int32(*(*uint8)(unsafe.Add(a, uint32(es))))
	es = es + iy
	et = et - iy
	bq = n2 | bq<<8
	goto dB
dE:
	iz = 1
	n3 = int32(*(*uint8)(unsafe.Add(a, uint32(eu))))
	eu = eu + iz
	ev = ev - iz
	br = n3 | br<<8
	goto dD
af:
	bs = bs + 1
	ew = iH
	bt = bt + aD
	ac = iI
	aQ = base.I64_extend_i32_u(aD) + aQ
	goto dF
ez:
	iH = 1
	iI = ac
	goto af
eA:
	*(*int64)(unsafe.Add(a, uint32(c)+328)) = aQ
	n6 = 32
	*(*uint8)(unsafe.Add(a, uint32(c)+109)) = uint8(n6)
	bu = bt
	bv = 1
	goto r
eB:
	*(*int64)(unsafe.Add(a, uint32(c)+328)) = aQ
	*(*uint8)(unsafe.Add(a, uint32(c)+109)) = uint8(ac)
	bu = aE + (aC | bo<<5 + 33)
	bv = 1
	goto r
dG:
	if bs == 32 {
		goto eB
	}
	iA = ac & 255
	if 31 < uint32(iA) {
		goto eA
	}
	if uint32(W) < uint32(bt+bo+1) {
		goto Z
	}
	m.StepsLeft = b - 1
	iB = m.T0[ek].(func(*base.Module, int32, int32) int32)(m, ej, aD)
	a = m.M
	b = m.StepsLeft
	n4 = m.ExcPending
	if n4 != 0 {
		goto a
	}
	if iB == 0 {
		D = ei
		goto f
	}
	ex = iB
	ey = aD
	ez = 0
eC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ey != 0 {
		goto eD
	}
	iD = ez & ix
	iE = 255
	if base.B2i32(uint32(iE) < uint32(iD))|base.B2i32(uint32(iE) < uint32(bq)) != 0 {
		goto ez
	}
	iF = 1
	iG = c + 110 + iA<<(uint(iF)%32)
	*(*uint8)(unsafe.Add(a, uint32(iG)+1)) = uint8(bq)
	*(*uint8)(unsafe.Add(a, uint32(iG))) = uint8(iD)
	iH = ew
	iI = ac + iF
	goto af
eD:
	iC = 1
	n5 = int32(*(*uint8)(unsafe.Add(a, uint32(ex))))
	ex = ex + iC
	ey = ey - iC
	ez = n5 | ez<<8
	goto eC
ab:
	aG = aG + 3
	eB = eB - 1
	goto dN
ac:
	ol = int32(*(*uint8)(unsafe.Add(a, uint32(o)+50)))
	if ol == 0 {
		O = ad
		goto i
	}
	if eA == 0 {
		goto A
	}
	om = int32(*(*uint8)(unsafe.Add(a, uint32(o)+51)))
	if om == 0 {
		O = ad
		goto i
	}
	goto A
dP:
	oq = *(*int32)(unsafe.Add(a, uint32(o)+20))
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = oq + 1
	goto dQ
di:
	ai = iS
	goto dj
dl:
	iV = 1
	oD = int32(*(*uint8)(unsafe.Add(a, uint32(eD))))
	eD = eD + iV
	eE = eE - iV
	eF = oD | eF<<8
	goto dk
t:
	*(*uint8)(unsafe.Add(a, uint32(c)+57)) = uint8(by)
	*(*uint8)(unsafe.Add(a, uint32(c)+56)) = uint8(bx)
	if aI != 1 {
		r = aI
		goto d
	}
	goto g
C:
	r = eP
	goto d
dn:
	eH = c + 312
	m.StepsLeft = b - 1
	iY = Fn2078(m, 2, eH, eG, c+308, c+396)
	a = m.M
	b = m.StepsLeft
	oG = m.ExcPending
	if oG != 0 {
		goto a
	}
	if iY != 0 {
		aI = iY
		bx = I
		by = J
		goto t
	}
	oH = *(*int32)(unsafe.Add(a, uint32(c)+400))
	if oH == 1701211753 {
		goto eE
	}
	oU = *(*int32)(unsafe.Add(a, uint32(c)+412))
	m.StepsLeft = b - 1
	jb = Fn2079(m, c+312, oU)
	a = m.M
	b = m.StepsLeft
	oV = m.ExcPending
	if oV != 0 {
		goto a
	}
	if jb != 0 {
		aI = jb
		bx = I
		by = J
		goto t
	}
	eN = I
	eO = J
eF:
	oW = *(*int32)(unsafe.Add(a, uint32(c)+396))
	jc = eG - oW
	if jc != 0 {
		eG = jc
		I = eN
		J = eO
		iW = iX
		goto dm
	}
	jd = eN
	je = eO
	goto do
eE:
	iZ = 4
	i0 = *(*int32)(unsafe.Add(a, uint32(c)+412))
	i1 = 2
	oI = *(*int32)(unsafe.Add(a, uint32(c)+404))
	if oI == i1 {
		goto eG
	}
	aH = iZ
eH:
	i2 = aH + 6
	if uint32(i0) < uint32(i2) {
		eP = iZ
		goto C
	}
	i3 = 2
	oJ = *(*int32)(unsafe.Add(a, uint32(c)+312))
	oK = *(*int32)(unsafe.Add(a, uint32(c)+316))
	m.StepsLeft = b - 1
	i4 = m.T0[oK].(func(*base.Module, int32, int32) int32)(m, oJ, aH)
	a = m.M
	b = m.StepsLeft
	oL = m.ExcPending
	if oL != 0 {
		goto a
	}
	if i4 == 0 {
		eP = i3
		goto C
	}
	qj = *(*int64)(unsafe.Add(a, uint32(c)+328))
	*(*int64)(unsafe.Add(a, uint32(c)+328)) = qj + base.I64_extend_i32_u(aH)
	eI = i4
	eJ = aH
	aj = 0
eI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if eJ != 0 {
		goto eJ
	}
	m.StepsLeft = b - 1
	i6 = Fn2079(m, eH, 2)
	a = m.M
	b = m.StepsLeft
	oN = m.ExcPending
	if oN != 0 {
		goto a
	}
	if i6 != 0 {
		aI = i6
		bx = I
		by = J
		goto t
	}
	oO = *(*int32)(unsafe.Add(a, uint32(c)+312))
	oP = *(*int32)(unsafe.Add(a, uint32(c)+316))
	m.StepsLeft = b - 1
	i7 = m.T0[oP].(func(*base.Module, int32, int32) int32)(m, oO, 4)
	a = m.M
	b = m.StepsLeft
	oQ = m.ExcPending
	if oQ != 0 {
		goto a
	}
	if i7 == 0 {
		eP = i3
		goto C
	}
	qk = *(*int64)(unsafe.Add(a, uint32(c)+328))
	*(*int64)(unsafe.Add(a, uint32(c)+328)) = qk + 4
	oR = base.B2i32(uint32(aj) < 256)
	if uint32(aj) < 256 {
		goto eK
	}
	i8 = 1
eL:
	eK = *(*int32)(unsafe.Add(a, uint32(i7)))
	oS = base.B2i32(eK == 1885433204)
	if eK == 1885433204 {
		goto eM
	}
	eL = I
eN:
	if uint32(aj) < 256 {
		goto eO
	}
	i9 = J
eP:
	if eK == 1885433204 {
		goto eQ
	}
	eM = J
eR:
	m.StepsLeft = b - 1
	ja = Fn2079(m, eH, i0-i2)
	a = m.M
	b = m.StepsLeft
	oT = m.ExcPending
	if oT != 0 {
		goto a
	}
	if ja == 0 {
		eN = eL
		eO = eM
		goto eF
	}
	aI = ja
	bx = eL
	by = eM
	goto t
eG:
	aH = i1
	goto eH
eJ:
	i5 = 1
	oM = int32(*(*uint8)(unsafe.Add(a, uint32(eI))))
	eI = eI + i5
	eJ = eJ - i5
	aj = oM | aj<<8
	goto eI
eK:
	i8 = I
	goto eL
eM:
	eL = i8
	goto eN
eO:
	i9 = aj
	goto eP
eQ:
	eM = i9
	goto eR
eS:
	if bD != 1 {
		r = bD
		goto d
	}
	goto g
y:
	goto eS
dc:
	eQ = 4
	eR = *(*int32)(unsafe.Add(a, uint32(c)+412))
	bA = *(*int32)(unsafe.Add(a, uint32(c)+404))
	if bA != 0 {
		goto eT
	}
	G = 2
eU:
	eS = G + 2
	if uint32(eR) < uint32(eS) {
		D = eQ
		goto f
	}
	jg = *(*int32)(unsafe.Add(a, uint32(c)+312))
	jh = *(*int32)(unsafe.Add(a, uint32(c)+316))
	m.StepsLeft = b - 1
	eT = m.T0[jh].(func(*base.Module, int32, int32) int32)(m, jg, eS)
	a = m.M
	b = m.StepsLeft
	o1 = m.ExcPending
	if o1 != 0 {
		goto a
	}
	if eT == 0 {
		goto Y
	}
	if bA != 0 {
		goto eV
	}
	ji = -36
eW:
	eU = eT
	eV = G
	bB = 0
eX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if eV != 0 {
		goto eY
	}
	eW = eT + G
	eX = 2
	aJ = 0
eZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if eX != 0 {
		goto e0
	}
	if bA != 0 {
		goto e1
	}
	jX = 1
e2:
	if bA != 0 {
		goto e3
	}
	jl = 1
e4:
	jm = 2
	ql = *(*int64)(unsafe.Add(a, uint32(c)+328))
	o4 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+56)))
	o5 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+60)))
	aK = 0
	eY = G<<1 + jm
	aL = o5
	eZ = o4
e5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aK == aJ {
		goto e6
	}
	if aK != 16 {
		goto e7
	}
	jn = ji
	jo = 1
	jY = base.I64_extend_i32_u(G << 4)
e8:
	*(*uint8)(unsafe.Add(a, uint32(c)+60)) = uint8(aL)
	*(*uint8)(unsafe.Add(a, uint32(c)+56)) = uint8(jo)
	*(*int64)(unsafe.Add(a, uint32(c)+328)) = jY + (ql + base.I64_extend_i32_u(eS))
	p = c + 8
	ak = 1
	o6 = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if o6 == 0 {
		Q = ak
		goto j
	}
	o7 = int32(*(*uint8)(unsafe.Add(a, uint32(p)+166)))
	if o7 == 0 {
		Q = ak
		goto j
	}
	o8 = int32(*(*uint8)(unsafe.Add(a, uint32(p)+264)))
	if o8 == 0 {
		Q = ak
		goto j
	}
	e0 = int32(*(*uint8)(unsafe.Add(a, uint32(p)+49)))
	if e0 == 0 {
		goto ag
	}
	o9 = int32(*(*uint8)(unsafe.Add(a, uint32(p)+52)))
	aM = c + 61
	e1 = o9
e9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if e1 == 0 {
		goto ag
	}
	pa = int32(*(*uint8)(unsafe.Add(a, uint32(aM+1))))
	if pa != e0 {
		goto ah
	}
	pb = int32(*(*uint8)(unsafe.Add(a, uint32(aM+2))))
	if pb != 1 {
		goto ah
	}
	pc = 1
	*(*uint8)(unsafe.Add(a, uint32(p)+24)) = uint8(pc)
	pd = int32(*(*uint8)(unsafe.Add(a, uint32(aM))))
	*(*uint8)(unsafe.Add(a, uint32(p)+25)) = uint8(pd)
ag:
	pe = int32(*(*uint8)(unsafe.Add(a, uint32(p)+24)))
	if pe != 0 {
		goto D
	}
	jp = int32(*(*uint8)(unsafe.Add(a, uint32(p)+2)))
	if jp == 0 {
		goto ai
	}
	pf = int32(*(*uint8)(unsafe.Add(a, uint32(p)+101)))
	e2 = c + 109
	jq = pf + 1
fa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jr = jq - 1
	if jr == 0 {
		goto ai
	}
	js = e2 + 2
	pg = int32(*(*uint8)(unsafe.Add(a, uint32(e2+1))))
	if pg != jp {
		e2 = js
		jq = jr
		goto fa
	}
	ph = 1
	*(*uint8)(unsafe.Add(a, uint32(p)+24)) = uint8(ph)
	pi = int32(*(*uint8)(unsafe.Add(a, uint32(js))))
	*(*uint8)(unsafe.Add(a, uint32(p)+25)) = uint8(pi)
D:
	pl = int32(*(*uint8)(unsafe.Add(a, uint32(p)+3)))
	m.StepsLeft = b - 1
	pm = Fn2083(m, p, pl, 0)
	a = m.M
	b = m.StepsLeft
	if pm != 0 {
		Q = ak
		goto j
	}
	pn = int32(*(*uint8)(unsafe.Add(a, uint32(p)+1)))
	if pn != 0 {
		goto fb
	}
fc:
	Q = 0
j:
	if Q == 0 {
		goto X
	}
	m.StepsLeft = b - 1
	jt = Fn2079(m, c+312, jn+eR)
	a = m.M
	b = m.StepsLeft
	pp = m.ExcPending
	if pp != 0 {
		goto a
	}
	if jt == 0 {
		goto dd
	}
	bD = jt
	goto y
eT:
	G = eQ
	goto eU
eV:
	ji = -70
	goto eW
eY:
	jj = 1
	o2 = int32(*(*uint8)(unsafe.Add(a, uint32(eU))))
	eU = eU + jj
	eV = eV - jj
	bB = o2 | bB<<8
	goto eX
e0:
	jk = 1
	o3 = int32(*(*uint8)(unsafe.Add(a, uint32(eW))))
	eW = eW + jk
	eX = eX - jk
	aJ = o3 | aJ<<8
	goto eZ
e1:
	jX = 2
	goto e2
e3:
	jl = 2
	goto e4
e7:
	if uint32(eR) < uint32(eY) {
		D = eQ
		goto f
	}
	m.StepsLeft = b - 1
	ju = m.T0[jh].(func(*base.Module, int32, int32) int32)(m, jg, G)
	a = m.M
	b = m.StepsLeft
	pq = m.ExcPending
	if pq != 0 {
		goto a
	}
	if ju == 0 {
		goto Y
	}
	e3 = ju
	e4 = G
	bC = 0
fd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if e4 != 0 {
		goto fe
	}
	if base.B2i32(255 < uint32(bB))|base.B2i32(255 < uint32(bC)) != 0 {
		goto aj
	}
	jw = aL & 255
	if 15 < uint32(jw) {
		goto aj
	}
	e5 = c + 61 + jw*3
	*(*uint8)(unsafe.Add(a, uint32(e5)+2)) = uint8(aK)
	*(*uint8)(unsafe.Add(a, uint32(e5)+1)) = uint8(bB)
	*(*uint8)(unsafe.Add(a, uint32(e5))) = uint8(bC)
	jx = aL + 1
	jy = eZ
ff:
	aK = aK + 1
	eY = eY + G
	aL = jx
	eZ = jy
	goto e5
e6:
	jn = (aJ^-1)<<(uint(jl)%32) - jm
	jo = eZ
	jY = base.I64_extend_i32_u(aJ) << (uint(jX) % 64)
	goto e8
ah:
	aM = aM + 3
	e1 = e1 - 1
	goto e9
ai:
	pj = int32(*(*uint8)(unsafe.Add(a, uint32(p)+50)))
	if pj == 0 {
		Q = ak
		goto j
	}
	if e0 == 0 {
		goto D
	}
	pk = int32(*(*uint8)(unsafe.Add(a, uint32(p)+51)))
	if pk == 0 {
		Q = ak
		goto j
	}
	goto D
fb:
	po = *(*int32)(unsafe.Add(a, uint32(p)+20))
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = po + 1
	goto fc
aj:
	jx = aL
	jy = 1
	goto ff
fe:
	jv = 1
	pr = int32(*(*uint8)(unsafe.Add(a, uint32(e3))))
	e3 = e3 + jv
	e4 = e4 - jv
	bC = pr | bC<<8
	goto fd
df:
	jB = 3
	goto dg
c6:
	base.MemoryCopy(m, bb, c+16, int32(40))
	goto c7
b0:
	jF = 2
	goto b1
b2:
	m.StepsLeft = b - 1
	fc = Fn4986(m, 1, 24)
	a = m.M
	b = m.StepsLeft
	py = m.ExcPending
	if py != 0 {
		goto a
	}
	qm = *(*int64)(unsafe.Add(a, uint32(L)+72))
	*(*int64)(unsafe.Add(a, uint32(fc))) = qm
	qn = *(*int64)(unsafe.Add(a, uint32(L)+80))
	*(*int64)(unsafe.Add(a, uint32(fc)+16)) = qn
	jG = fc
	goto b3
fg:
	if bF == 0 {
		bG = l1
		bH = d
		bI = e
		goto o
	}
	jL = *(*int32)(unsafe.Add(a, uint32(bF)))
	pH = *(*int32)(unsafe.Add(a, uint32(jL)+16))
	m.StepsLeft = b - 1
	pI = m.T0[pH].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	b = m.StepsLeft
	pJ = m.ExcPending
	if pJ != 0 {
		goto a
	}
	pK = *(*int32)(unsafe.Add(a, uint32(jL)))
	g = l1
	l = pK
	h = pI
	j = d
	n = e
	k = f
	goto b
E:
	goto fg
u:
	bF = 0
	goto E
bq:
	pB = *(*int32)(unsafe.Add(a, _consts[13]))
	if uint32(pB) <= uint32(f) {
		goto u
	}
	pC = *(*int32)(unsafe.Add(a, _consts[11]))
	jH = pC + f<<4
	pD = int32(*(*uint8)(unsafe.Add(a, uint32(jH)+8)))
	if pD != 0 {
		bF = jH
		goto E
	}
	goto u
bs:
	pG = *(*int32)(unsafe.Add(a, uint32(bE)+20))
	if pG == 0 {
		bF = bE
		goto E
	}
	goto bt
bI:
	pT = *(*int32)(unsafe.Add(a, uint32(fd)+12))
	if pT != 2 {
		goto p
	}
	pU = int32(*(*uint16)(unsafe.Add(a, uint32(fd)+16)))
	if pU != 30832 {
		goto p
	}
	goto bJ
bK:
	pV = *(*int32)(unsafe.Add(a, uint32(fe)+12))
	if pV != 2 {
		goto p
	}
	pW = int32(*(*uint16)(unsafe.Add(a, uint32(fe)+16)))
	if pW != 30832 {
		goto p
	}
	goto bL
bM:
	m.StepsLeft = b - 1
	Fn721(m, g, 8434207, 4, jN)
	a = m.M
	b = m.StepsLeft
	p0 = m.ExcPending
	if p0 != 0 {
		goto a
	}
	goto bN
bO:
	m.StepsLeft = b - 1
	Fn721(m, g, 8444121, 8, jO)
	a = m.M
	b = m.StepsLeft
	p1 = m.ExcPending
	if p1 != 0 {
		goto a
	}
	goto bP
bQ:
	jQ = l
	goto bS
bR:
	m.StepsLeft = b - 1
	jP = Fn4575(m, 12710360, k)
	a = m.M
	b = m.StepsLeft
	if jP != 0 {
		p2 = *(*int32)(unsafe.Add(a, uint32(jP)))
		p3 = *(*int32)(unsafe.Add(a, uint32(p2)))
		ff = p3
		goto O
	}
	ff = 8507473
	goto O
bT:
	m.StepsLeft = b - 1
	Fn725(m, g, 8420024, 10, jR)
	a = m.M
	b = m.StepsLeft
	p6 = m.ExcPending
	if p6 != 0 {
		goto a
	}
	goto bU
bV:
	m.StepsLeft = b - 1
	Fn725(m, g, 8420012, 11, jS)
	a = m.M
	b = m.StepsLeft
	p8 = m.ExcPending
	if p8 != 0 {
		goto a
	}
	goto P
	goto P
}
func Fn4633(m *base.Module) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e4, i0, v, e5, cA, i1, be, i2, e6, i3, i4, e7, ag, ah, i5, e8 int32
	var i6, e9, fa, i7, fb, fc, cB, cC, i8, i9, cD, ja, jb, fd, fe, jc int32
	var ai, jd, ff, fg, je, jf, cE, jg, cF, fh, jh, cG, ji, jj, fi, fj int32
	var jk, jl, jm, jn, jo, cH, fk, jp, jq, fl, jr, js, jt, d, cI, cJ int32
	var cK, ju, jv, jw, bf, jx, fm, cL, jy, jz, fn, cM, bg, fo, fp, aj int32
	var bh, cN, fq, fr, fs, ak, jA, cO, bi, cP, ft, fu, jB, cQ, fv, jC int32
	var fw, fx, jD, al, w, cR, fy, jE, am, i, j, jF, p, bj, jG, jH int32
	var jI, cS, cT, K, L, bk, jJ, fz, an, jK, fA, jL, jM, cU, cV, cW int32
	var cX, ao, ap, jN, fB, jO, jP, jQ, cY, cZ, N, O, bl, jR, fC, aq int32
	var jS, fD, jT, jU, c0, c1, c2, c3, P, jV, c4, c5, jW, fE, c6, bm int32
	var Q, R, jX, ar, jY, fF, jZ, j0, c7, c8, c9, da, bn, bo, bp, fG int32
	var fH, j1, bq, S, j2, j3, db, j4, as, j5, fI, br, at, bs, bt, au int32
	var bu, j6, j7, dc, j8, av, j9, fJ, ka, kb, dd, de, kc, aw, kd, fK int32
	var fL, df, dg, bv, bw, bx, ax, ke, ay, kf, fM, by, az, bz, bA, bB int32
	var bC, kg, aA, kh, fN, ki, kj, dh, di, n, q, dj, fO, fP, fQ, fR int32
	var fS, dk, dl, dm, kk, dn, do, aB, fT, fU, dp, fV, kl, km, kn, dq int32
	var ko, fW, dr, fX, kp, kq, kr, ks, aC, bD, bE, fY, ds, fZ, f0, f1 int32
	var f2, f3, dt, du, f4, dv, bF, f5, f6, aD, bG, dw, f7, f8, f9, aE int32
	var kt, dx, bH, dy, ga, gb, ku, dz, gc, kv, gd, ge, kw, c, kx, bI int32
	var ky, gf, aF, bJ, gg, kz, gh, gi, bK, gj, gk, gl, x, g, y, z int32
	var bL, A, dA, aG, kA, kB, bM, kC, kD, kE, kF, kG, dB, T, kH, kI int32
	var kJ, dC, dD, B, C, bN, kK, gm, aH, kL, gn, kM, kN, dE, dF, bO int32
	var bP, aI, aJ, kO, gp, kP, kQ, kR, dG, dH, D, E, bQ, kS, gq, aK int32
	var kT, gr, kU, kV, dI, dJ, bR, bS, F, kW, dK, dL, kX, dM, kY, bT int32
	var dN, U, V, kZ, aL, k0, gs, k1, k2, dO, dP, dQ, dR, gt, k3, aM int32
	var aN, aO, aP, aQ, gu, gv, k4, W, bU, k5, k6, dS, k7, aR, k8, gw int32
	var aS, bV, bW, bX, aT, bY, k9, la, dT, lb, aU, lc, gx, ld, le, dU int32
	var dV, lf, lg, aV, lh, gy, gz, dW, dX, bZ, b0, b1, b2, aW, b3, li int32
	var aX, lj, gA, aY, b4, b5, b6, b7, b8, lk, aZ, ll, gB, lm, ln, dY int32
	var dZ, X, G, Y, Z, d0, gC, gD, gE, gF, gG, b9, d1, d2, d3, d4 int32
	var lo, gH, gI, lp, a0, gJ, ca, d5, gK, cb, d6, gL, gM, gN, d7, d8 int32
	var h, k, l, aa, d9, gO, gP, lq, lr, ea, ls, eb, gQ, lt, ec, lu int32
	var lv, gR, gS, lw, lx, ly, lz, lA, ed, gT, lB, lC, gU, lD, lE, lF int32
	var ab, ee, lG, lH, lI, lJ, lK, ef, eg, a1, a2, gV, lL, lM, lN, lO int32
	var eh, ei, gW, gX, ej, ek, lP, lQ, r, lR, gY, gZ, cc, el, ac, ad int32
	var lS, lT, lU, lV, em, en, g0, g1, g2, g3, g4, lW, lX, eo, lY, ep int32
	var g5, lZ, eq, l0, l1, g6, g7, l2, l3, l4, l5, l6, er, g8, l7, l8 int32
	var g9, l9, ma, mb, a3, a4, a5, ha, hb, mc, ae, cd, md, me, es, mf int32
	var mg, hc, hd, ce, cf, a6, he, et, mh, mi, eu, hf, mj, mk, ml, mm int32
	var ev, ew, hg, hh, ex, ey, a7, cg, mn, mo, ch, ez, ci, cj, eA, eB int32
	var mp, mq, mr, ms, eC, eD, H, s, I, eE, hi, hj, hk, hl, hm, eF int32
	var eG, eH, eI, mt, ck, mu, hn, mv, eJ, eK, mw, ho, hp, hq, o, hr int32
	var mx, my, mz, mA, mB, mC, t, mD, a8, mE, mF, mG, mH, mI, mJ, u int32
	var mK, hs, ht, mL, mM, mN, af, mO, mP, mQ, mR, hu, hv, mS, hw, mT int32
	var mU, mV, mW, mX, mY, hx, cl, hy, mZ, hz, m0, m1, cm, m2, hA, m3 int32
	var hB, m4, m5, m6, cn, m7, hC, hD, eL, a9, hE, m8, m9, na, nb, nc int32
	var hF, nd, ne, f, hG, hH, eM, nf, ng, co, nh, hI, eN, eO, hJ, hK int32
	var hL, e, hM, ni, nj, hN, nk, nl, nm, hO, nn, no, np, nq, nr, ns int32
	var nt, nu, nv, hP, nw, nx, hQ, hR, cp, eP, eQ, hS, ny, nz, hT, hU int32
	var nA, nB, nC, nD, eR, nE, cq, nF, hV, nG, nH, nI, nJ, eS, hW, hX int32
	var eT, hY, hZ, eU, cr, h0, h1, ba, cs, eV, h2, h3, h4, bb, nK, eW int32
	var ct, eX, h5, h6, nL, eY, h7, nM, h8, J, h9, nN, nO, ia, bc, bd int32
	var nP, ib, nQ, ic, id, nR, ie, ig, eZ, e0, nS, nT, e1, nU, nV, ih int32
	var ii, nW, cu, ij, nX, ik, nY, il, im, nZ, n0, in, e2, n1, cv, n2 int32
	var io, n3, cw, n4, ip, iq int32
	var ir, is, it, iu, n5, n6, n7, cx, iv, iw, ix, iy, n8, cy, iz, iA int64
	var iB, iC, n9, oa, ob, cz, iD, iE, iF, iG, oc, od, oe, of, iH, iI int64
	var iJ, iK, og, iL, iM, iN, iO, iP, oh, oi, oj, iQ, iR, iS, iT, ok int64
	var ol, om, on, e3, iU, iV, iW, iX, iY, oo, op, oq, or, iZ, os, ot int64
	var ou int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = ji, jk, jn, jp, jr, jy, lu, lw, lz, lB, lD, l0, l2, l5, l7, l9
	_, _, _, _, _, _, _, _, _ = mQ, m3, nu, ny, nA, nG, nI, n3, n4
	e4 = 0
	ir = 0
	i0 = m.G0
	v = i0 - 4128
	m.G0 = v
	*(*int64)(unsafe.Add(a, uint32(v)+16)) = ir
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = ir
	e5 = 8
	cA = v + e5
	i1 = m.G0
	be = i1 - 16
	m.G0 = be
	i2 = *(*int32)(unsafe.Add(a, _consts[17]))
	m.StepsLeft = b - 1
	e6 = Fn10427(m, i2, 1, be+e5)
	a = m.M
	b = m.StepsLeft
	if e6 != 0 {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(cA)+12)) = 0
	is = *(*int64)(unsafe.Add(a, uint32(be)+8))
	it = 1000000000
	iu = base.I64_div_u_s(is, it)
	*(*int64)(unsafe.Add(a, uint32(cA))) = iu
	n5 = is - iu*it
	*(*uint32)(unsafe.Add(a, uint32(cA)+8)) = uint32(n5)
ae:
	m.G0 = be + 16
	n6 = *(*int64)(unsafe.Add(a, uint32(v)+8))
	n7 = int64(*(*int32)(unsafe.Add(a, uint32(v)+16)))
	i3 = *(*int32)(unsafe.Add(a, _consts[18]))
	if i3 == 0 {
		goto k
	}
	i4 = int32(*(*uint8)(unsafe.Add(a, _consts[19])))
	if i4&1 != 0 {
		goto k
	}
	e7 = 12716208
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ag = *(*int32)(unsafe.Add(a, uint32(e7)))
	if ag == 0 {
		goto k
	}
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	if ah == 0 {
		goto c
	}
	i5 = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	if i5 == 1 {
		goto c
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(ag)))
	i6 = int32(*(*uint8)(unsafe.Add(a, uint32(e8)+24)))
	if i6 == 149 {
		goto ag
	}
	fa = e8
ah:
	i7 = *(*int32)(unsafe.Add(a, uint32(ah)+68))
	fb = base.I32_div_s(fa-i7, int32(28))
	fc = 0
	cB = fc
	cC = fc
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(ah)+88))
	if uint32(i8) <= uint32(cB) {
		goto c
	}
	i9 = *(*int32)(unsafe.Add(a, uint32(ah)+96))
	cD = i9 + cC
	ja = *(*int32)(unsafe.Add(a, uint32(cD+4)))
	if uint32(fb) < uint32(ja) {
		goto c
	}
	jb = *(*int32)(unsafe.Add(a, uint32(cD+8)))
	if uint32(jb) <= uint32(fb) {
		goto d
	}
	fd = *(*int32)(unsafe.Add(a, uint32(cD)))
	if fd&6 != 0 {
		goto d
	}
	fe = ag + fd&-8
	jc = int32(*(*uint8)(unsafe.Add(a, uint32(fe)+9)))
	if jc&2 == 0 {
		goto d
	}
	ai = *(*int32)(unsafe.Add(a, uint32(fe)))
	jd = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	if uint32(jd) < 1024 {
		goto d
	}
	ff = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = ff & 1023
	fg = int32(uint32(ff)>>10) & 1048575
	je = *(*int32)(unsafe.Add(a, _consts[20]))
	if 524288 <= uint32(je) {
		goto aj
	}
	jn = 12715352
	jo = *(*int32)(unsafe.Add(a, _consts[21]))
	cH = 2
	fk = jo + fg<<(uint(cH)%32)
	jp = 12715360
	jq = *(*int32)(unsafe.Add(a, _consts[22]))
	fl = 1
	*(*int32)(unsafe.Add(a, uint32(fk))) = jq<<(uint(cH)%32) | fl
	jr = 12715376
	js = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*int32)(unsafe.Add(a, _consts[18])) = js - fl
	jt = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, _consts[22])) = (fk - jt) >> (uint(cH) % 32)
d:
	cB = cB + 1
	cC = cC + 12
	goto ai
ad:
	*(*int32)(unsafe.Add(a, _consts[23])) = e6
	goto ae
k:
	d = v
	cI = e4
	cJ = 1
	cK = e4
	cx = n6*-1000000000 - n7
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ju = *(*int32)(unsafe.Add(a, _consts[18]))
	if ju != 0 {
		goto al
	}
	eS = d
	hW = cI
	hX = cJ
	eT = cK
	e3 = cx
am:
	hY = 1
	hZ = *(*int32)(unsafe.Add(a, _consts[20]))
	eU = *(*int32)(unsafe.Add(a, _consts[18]))
	if hZ != eU+hY {
		goto an
	}
ao:
	if hW&hX&1 != 0 {
		d = eS
		cI = hY
		cJ = 0
		cK = eT
		cx = e3
		goto ak
	}
	J = eS
	h9 = eT
	iU = e3
ap:
	m.StepsLeft = b - 1
	Fn4638(m)
	a = m.M
	b = m.StepsLeft
	nN = m.ExcPending
	if nN != 0 {
		goto a
	}
	nO = 1
	*(*uint8)(unsafe.Add(a, _consts[19])) = uint8(nO)
	ia = 12716208
aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bc = *(*int32)(unsafe.Add(a, uint32(ia)))
	if bc != 0 {
		goto ar
	}
	n0 = 0
	*(*uint8)(unsafe.Add(a, _consts[19])) = uint8(n0)
	iV = 0
	*(*int64)(unsafe.Add(a, uint32(J)+16)) = iV
	*(*int64)(unsafe.Add(a, uint32(J)+8)) = iV
	in = 8
	e2 = J + in
	n1 = m.G0
	cv = n1 - 16
	m.G0 = cv
	n2 = *(*int32)(unsafe.Add(a, _consts[17]))
	m.StepsLeft = b - 1
	io = Fn10427(m, n2, 1, cv+in)
	a = m.M
	b = m.StepsLeft
	if io != 0 {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(e2)+12)) = 0
	iW = *(*int64)(unsafe.Add(a, uint32(cv)+8))
	iX = 1000000000
	iY = base.I64_div_u_s(iW, iX)
	*(*int64)(unsafe.Add(a, uint32(e2))) = iY
	oo = iW - iY*iX
	*(*uint32)(unsafe.Add(a, uint32(e2)+8)) = uint32(oo)
at:
	m.G0 = cv + 16
	n3 = 12715400
	op = *(*int64)(unsafe.Add(a, _consts[24]))
	oq = int64(*(*int32)(unsafe.Add(a, uint32(J)+16)))
	or = *(*int64)(unsafe.Add(a, uint32(J)+8))
	*(*int64)(unsafe.Add(a, _consts[24])) = op + (oq + (or*1000000000 + iU))
	ip = J
	iq = h9
au:
	m.G0 = ip + 4128
	m.StepsLeft = b
	return iq
c:
	e7 = ag + 32
	goto af
ag:
	e9 = *(*int32)(unsafe.Add(a, _consts[8]))
	if e9 == 0 {
		goto c
	}
	fa = e9
	goto ah
aj:
	jf = *(*int32)(unsafe.Add(a, _consts[21]))
	cE = jf + fg<<2
	jg = *(*int32)(unsafe.Add(a, uint32(cE)))
	if jg&-4 != ai {
		goto av
	}
	cG = cE
aw:
	ji = 12715360
	jj = *(*int32)(unsafe.Add(a, _consts[22]))
	fi = 2
	fj = 1
	*(*int32)(unsafe.Add(a, uint32(cG))) = jj<<(uint(fi)%32) | fj
	jk = 12715376
	jl = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*int32)(unsafe.Add(a, _consts[18])) = jl - fj
	jm = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, _consts[22])) = (cG - jm) >> (uint(fi) % 32)
	goto d
av:
	cF = cE
ax:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fh = cF + 2097152
	jh = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[25])))
	if ai != jh&-4 {
		cF = fh
		goto ax
	}
	cG = fh
	goto aw
A:
	n4 = 12715400
	os = *(*int64)(unsafe.Add(a, _consts[24]))
	ot = int64(*(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[26]))))
	ou = *(*int64)(unsafe.Add(a, uint32(cw)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, _consts[24])) = os + (ot + (ou*1000000000 + iZ))
	ip = cw
	iq = 0
	goto au
al:
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 0
	jv = int32(*(*uint8)(unsafe.Add(a, _consts[19])))
	if jv == 1 {
		goto ay
	}
	cL = 1
	*(*uint8)(unsafe.Add(a, _consts[19])) = uint8(cL)
	jy = 12715380
	jz = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = jz + cL
	fn = *(*int32)(unsafe.Add(a, _consts[20]))
	cM = *(*int32)(unsafe.Add(a, _consts[18]))
	if fn != cM+cL {
		goto az
	}
aA:
	fx = *(*int32)(unsafe.Add(a, _consts[21]))
	jD = *(*int32)(unsafe.Add(a, _consts[20]))
	al = fx
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = al + 4
	if fx+jD<<2 != w {
		goto aB
	}
	dk = *(*int32)(unsafe.Add(a, _consts[20]))
	dl = 4
	dm = dk - 1
aC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dm == 0 {
		goto aD
	}
	ko = *(*int32)(unsafe.Add(a, _consts[21]))
	fW = ko + dl
	dr = *(*int32)(unsafe.Add(a, uint32(fW)))
	if dr&3 != 0 {
		goto B
	}
	fX = *(*int32)(unsafe.Add(a, uint32(dr)+4))
	if -1073741825 < fX {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(dr)+4)) = fX&1073741823 | 1073741824
	kp = *(*int32)(unsafe.Add(a, uint32(fW)))
	m.StepsLeft = b - 1
	Fn4636(m, kp, d+8)
	a = m.M
	b = m.StepsLeft
	kq = m.ExcPending
	if kq != 0 {
		goto a
	}
B:
	dl = dl + 4
	dm = dm - 1
	goto aC
ay:
	iv = 0
	*(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[26]))) = iv
	*(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[27]))) = iv
	jw = m.G0
	bf = jw - 16
	m.G0 = bf
	jx = *(*int32)(unsafe.Add(a, _consts[17]))
	m.StepsLeft = b - 1
	fm = Fn10427(m, jx, 1, bf+8)
	a = m.M
	b = m.StepsLeft
	if fm != 0 {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[29]))) = 0
	iw = *(*int64)(unsafe.Add(a, uint32(bf)+8))
	ix = 1000000000
	iy = base.I64_div_u_s(iw, ix)
	*(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[27]))) = iy
	n8 = iw - iy*ix
	*(*uint32)(unsafe.Add(a, uint32(d)+uint32(_consts[26]))) = uint32(n8)
aF:
	m.G0 = bf + 16
	cw = d
	iZ = cx
	goto A
aE:
	*(*int32)(unsafe.Add(a, _consts[23])) = fm
	goto aF
az:
	if cM != 0 {
		goto aG
	}
	fw = 1
aH:
	*(*int32)(unsafe.Add(a, _consts[20])) = fw
	*(*int32)(unsafe.Add(a, _consts[22])) = 0
	goto aA
aG:
	bg = *(*int32)(unsafe.Add(a, _consts[21]))
	fo = 2
	fp = 4
	aj = bg + fp
	bh = bg + fn<<(uint(fo)%32) - fp
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(aj) < uint32(bh) {
		goto aI
	}
aJ:
	jC = *(*int32)(unsafe.Add(a, _consts[18]))
	fw = jC + 1
	goto aH
aI:
	cN = aj - 4
	fq = aj + (-4 - bg)
aK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fr = 4
	fs = fq + fr
	ak = cN + fr
	jA = *(*int32)(unsafe.Add(a, uint32(ak)))
	if jA&3 != 1 {
		cN = ak
		fq = fs
		goto aK
	}
	cO = bh
aL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bi = cO - 4
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	if cP&3 == 1 {
		cO = bi
		goto aL
	}
	ft = bi + 4
	if uint32(ft) <= uint32(ak) {
		aj = ak
		bh = ft
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = cP
	fu = cP & -4
	jB = *(*int32)(unsafe.Add(a, uint32(fu)+4))
	cQ = fs >> 2
	if 524288 <= uint32(cQ) {
		goto aM
	}
	fv = cQ
aN:
	*(*int32)(unsafe.Add(a, uint32(fu)+4)) = jB&-1073740801 + fv<<10
	if uint32(bg+cM<<(uint(fo)%32)) < uint32(bi) {
		aj = cN + 8
		bh = bi
		goto C
	}
	goto aJ
aM:
	fv = cQ&524287 | 524288
	goto aN
aB:
	cR = *(*int32)(unsafe.Add(a, uint32(w)))
	if cR&3 != 0 {
		al = w
		goto j
	}
	fy = *(*int32)(unsafe.Add(a, uint32(cR)+4))
	if uint32(fy) < 3221225472 {
		al = w
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(cR)+4)) = fy & -1073741825
	jE = *(*int32)(unsafe.Add(a, uint32(w)))
	am = jE
	i = d + 8
	j = 0
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jF = *(*int32)(unsafe.Add(a, uint32(am)+4))
	p = am
	bj = jF
aO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	switch bj&15 - 7 {
	case 0:
		bn = p
		bo = i
		bp = j
		goto D
	case 1:
		goto aP
	default:
		n = i
		q = j
	case 3:
		goto aQ
	}
b:
	if q == 0 {
		goto aR
	}
	fO = q - 1
	fP = n
	fQ = fO
	fR = n + fO<<2 + 8
aS:
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	if fS != 0 {
		am = fS
		i = fP
		j = fQ
		goto l
	}
	al = w
	goto j
aT:
	bx = df
	ax = dg
aU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bx == 0 {
		n = bv
		q = bw
		goto b
	}
	ke = int32(*(*uint8)(unsafe.Add(a, uint32(ax+9))))
	if ke&2 != 0 {
		goto aV
	}
aW:
	bx = bx - 1
	ax = ax + 16
	goto aU
m:
	goto aT
aQ:
	kc = int32(*(*uint8)(unsafe.Add(a, uint32(p)+17)))
	if kc&2 == 0 {
		n = i
		q = j
		goto b
	}
	aw = *(*int32)(unsafe.Add(a, uint32(p)+8))
	kd = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = kd - 1
	fK = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	if fK < -1073741824 {
		n = i
		q = j
		goto b
	}
	fL = fK&1073741823 | -2147483648
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = fL
	p = aw
	bj = fL
	goto aO
D:
	fG = *(*int32)(unsafe.Add(a, uint32(bn)+16))
	fH = *(*int32)(unsafe.Add(a, uint32(bn)+20))
	j1 = int32(*(*uint8)(unsafe.Add(a, uint32(bn)+8)))
	if j1&4 != 0 {
		df = fH
		dg = fG
		bv = bo
		bw = bp
		goto m
	}
	bq = fH
	S = fG
aX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bq == 0 {
		n = bo
		q = bp
		goto b
	}
	j2 = int32(*(*uint8)(unsafe.Add(a, uint32(S+8))))
	if j2 == 12 {
		goto aY
	}
	db = S
aZ:
	j4 = int32(*(*uint8)(unsafe.Add(a, uint32(db)+9)))
	if j4&2 == 0 {
		goto E
	}
	as = *(*int32)(unsafe.Add(a, uint32(db)))
	j5 = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(as))) = j5 - 1
	fI = *(*int32)(unsafe.Add(a, uint32(as)+4))
	if fI < -1073741824 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = fI&1073741823 | -2147483648
	br = bq
	at = S
	bs = bo
	bt = bp
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	au = at + 24
	bu = br - 1
	if bu == 0 {
		am = as
		i = bs
		j = bt
		goto l
	}
	j6 = int32(*(*uint8)(unsafe.Add(a, uint32(at+32))))
	if j6 == 12 {
		goto a0
	}
	dc = au
a1:
	j8 = int32(*(*uint8)(unsafe.Add(a, uint32(dc)+9)))
	if j8&2 == 0 {
		br = bu
		at = au
		goto n
	}
	av = *(*int32)(unsafe.Add(a, uint32(dc)))
	j9 = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(av))) = j9 - 1
	fJ = *(*int32)(unsafe.Add(a, uint32(av)+4))
	if fJ <= -1073741825 {
		br = bu
		at = au
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = fJ&1073741823 | -2147483648
	if bt == 1022 {
		goto a2
	}
	dd = bs
	de = bt
a3:
	*(*int32)(unsafe.Add(a, uint32(dd+de<<2)+8)) = av
	br = bu
	at = au
	bs = dd
	bt = de + 1
	goto n
aP:
	if bj&512 != 0 {
		n = i
		q = j
		goto b
	}
	if bj&128 == 0 {
		ao = i
		ap = j
		goto F
	}
	m.StepsLeft = b - 1
	Fn4603(m, p, d+4104, d+4124)
	a = m.M
	b = m.StepsLeft
	jG = m.ExcPending
	if jG != 0 {
		goto a
	}
	jH = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[27])))
	jI = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[30])))
	cS = jH
	cT = jI
	K = i
	L = j
a4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cT == 0 {
		ao = K
		ap = L
		goto F
	}
	bk = *(*int32)(unsafe.Add(a, uint32(cS)))
	jJ = int32(*(*uint8)(unsafe.Add(a, uint32(bk)+9)))
	if jJ&2 == 0 {
		cW = K
		cX = L
		goto G
	}
	fz = *(*int32)(unsafe.Add(a, uint32(bk)+8))
	*(*int32)(unsafe.Add(a, uint32(bk)+8)) = fz | 65536
	an = *(*int32)(unsafe.Add(a, uint32(bk)))
	if fz&131072 == 0 {
		goto a5
	}
a6:
	fA = *(*int32)(unsafe.Add(a, uint32(an)+4))
	if fA < -1073741824 {
		cW = K
		cX = L
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = fA&1073741823 | -2147483648
	if L == 1022 {
		goto a7
	}
	cU = K
	cV = L
a8:
	*(*int32)(unsafe.Add(a, uint32(cU+cV<<2)+8)) = an
	cW = cU
	cX = cV + 1
G:
	cS = cS + 32
	cT = cT - 2
	K = cW
	L = cX
	goto a4
F:
	jN = *(*int32)(unsafe.Add(a, uint32(p)+20))
	fB = *(*int32)(unsafe.Add(a, uint32(jN)+88))
	if fB == 2782 {
		goto a9
	}
	m.StepsLeft = b - 1
	P = m.T0[fB].(func(*base.Module, int32, int32, int32) int32)(m, p, d+4104, d+4124)
	a = m.M
	b = m.StepsLeft
	jV = m.ExcPending
	if jV != 0 {
		goto a
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[27])))
	c5 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[30])))
	if P == 0 {
		df = c5
		dg = c4
		bv = ao
		bw = ap
		goto m
	}
	jW = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(P))) = jW - 1
	fE = *(*int32)(unsafe.Add(a, uint32(P)+4))
	if fE < -1073741824 {
		df = c5
		dg = c4
		bv = ao
		bw = ap
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = fE&1073741823 | -2147483648
	c6 = c5
	bm = c4
	Q = ao
	R = ap
ba:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if c6 == 0 {
		bn = P
		bo = Q
		bp = R
		goto D
	}
	jX = int32(*(*uint8)(unsafe.Add(a, uint32(bm+9))))
	if jX&2 == 0 {
		c9 = Q
		da = R
		goto H
	}
	ar = *(*int32)(unsafe.Add(a, uint32(bm)))
	jY = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = jY - 1
	fF = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	if fF < -1073741824 {
		c9 = Q
		da = R
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = fF&1073741823 | -2147483648
	if R == 1022 {
		goto bb
	}
	c7 = Q
	c8 = R
bc:
	*(*int32)(unsafe.Add(a, uint32(c7+c8<<2)+8)) = ar
	c9 = c7
	da = c8 + 1
H:
	c6 = c6 - 1
	bm = bm + 16
	Q = c9
	R = da
	goto ba
a:
	m.StepsLeft = b
	return 0
a5:
	jK = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(an))) = jK - 1
	goto a6
a7:
	m.StepsLeft = b - 1
	jL = Fn4635(m, K)
	a = m.M
	b = m.StepsLeft
	jM = m.ExcPending
	if jM != 0 {
		goto a
	}
	cU = jL
	cV = 0
	goto a8
a9:
	m.StepsLeft = b - 1
	Fn4602(m, p, d+4104, d+4124)
	a = m.M
	b = m.StepsLeft
	jO = m.ExcPending
	if jO != 0 {
		goto a
	}
	jP = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[27])))
	jQ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[30])))
	cY = jQ
	cZ = jP
	N = ao
	O = ap
bd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cY == 0 {
		n = N
		q = O
		goto b
	}
	bl = *(*int32)(unsafe.Add(a, uint32(cZ)))
	jR = int32(*(*uint8)(unsafe.Add(a, uint32(bl)+9)))
	if jR&2 == 0 {
		c2 = N
		c3 = O
		goto I
	}
	fC = *(*int32)(unsafe.Add(a, uint32(bl)+8))
	*(*int32)(unsafe.Add(a, uint32(bl)+8)) = fC | 131072
	aq = *(*int32)(unsafe.Add(a, uint32(bl)))
	if fC&65536 == 0 {
		goto be
	}
bf:
	fD = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	if fD < -1073741824 {
		c2 = N
		c3 = O
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = fD&1073741823 | -2147483648
	if O == 1022 {
		goto bg
	}
	c0 = N
	c1 = O
bh:
	*(*int32)(unsafe.Add(a, uint32(c0+c1<<2)+8)) = aq
	c2 = c0
	c3 = c1 + 1
I:
	cY = cY - 1
	cZ = cZ + 16
	N = c2
	O = c3
	goto bd
be:
	jS = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = jS - 1
	goto bf
bg:
	m.StepsLeft = b - 1
	jT = Fn4635(m, N)
	a = m.M
	b = m.StepsLeft
	jU = m.ExcPending
	if jU != 0 {
		goto a
	}
	c0 = jT
	c1 = 0
	goto bh
bb:
	m.StepsLeft = b - 1
	jZ = Fn4635(m, Q)
	a = m.M
	b = m.StepsLeft
	j0 = m.ExcPending
	if j0 != 0 {
		goto a
	}
	c7 = jZ
	c8 = 0
	goto bc
aY:
	j3 = *(*int32)(unsafe.Add(a, uint32(S)))
	db = j3
	goto aZ
E:
	bq = bq - 1
	S = S + 24
	goto aX
a0:
	j7 = *(*int32)(unsafe.Add(a, uint32(au)))
	dc = j7
	goto a1
a2:
	m.StepsLeft = b - 1
	ka = Fn4635(m, bs)
	a = m.M
	b = m.StepsLeft
	kb = m.ExcPending
	if kb != 0 {
		goto a
	}
	dd = ka
	de = 0
	goto a3
bi:
	*(*int32)(unsafe.Add(a, uint32(ay)+4)) = fM&1073741823 | -2147483648
	by = bx
	az = ax
	bz = bv
	bA = bw
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bB = az + 16
	bC = by - 1
	if bC == 0 {
		am = ay
		i = bz
		j = bA
		goto l
	}
	kg = int32(*(*uint8)(unsafe.Add(a, uint32(az+25))))
	if kg&2 == 0 {
		by = bC
		az = bB
		goto o
	}
	aA = *(*int32)(unsafe.Add(a, uint32(bB)))
	kh = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = kh - 1
	fN = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	if fN <= -1073741825 {
		by = bC
		az = bB
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(aA)+4)) = fN&1073741823 | -2147483648
	if bA == 1022 {
		goto bj
	}
	dh = bz
	di = bA
bk:
	*(*int32)(unsafe.Add(a, uint32(dh+di<<2)+8)) = aA
	by = bC
	az = bB
	bz = dh
	bA = di + 1
	goto o
aV:
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	kf = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = kf - 1
	fM = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	if -1073741824 <= fM {
		goto bi
	}
	goto aW
bj:
	m.StepsLeft = b - 1
	ki = Fn4635(m, bz)
	a = m.M
	b = m.StepsLeft
	kj = m.ExcPending
	if kj != 0 {
		goto a
	}
	dh = ki
	di = 0
	goto bk
aR:
	dj = *(*int32)(unsafe.Add(a, uint32(n)))
	if dj == 0 {
		al = w
		goto j
	}
	fP = dj
	fQ = 1021
	fR = dj + 4092
	goto aS
bl:
	kr = *(*int32)(unsafe.Add(a, _consts[18]))
	ks = *(*int32)(unsafe.Add(a, _consts[22]))
	aC = 4
	bD = ks
	bE = kr
bm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aC != aB<<2 {
		goto bn
	}
	f4 = *(*int32)(unsafe.Add(a, _consts[20]))
	dv = *(*int32)(unsafe.Add(a, _consts[18]))
	if f4 != dv+1 {
		goto bo
	}
bp:
	ge = 0
	kw = *(*int32)(unsafe.Add(a, _consts[20]))
	c = d
	kx = kw
	bI = 1
	ky = cI
	gf = cJ
	aF = ge
	bJ = ge
	gg = cK
	cy = cx
bq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if kx != bI {
		goto br
	}
	lp = *(*int32)(unsafe.Add(a, _consts[18]))
	if lp != 0 {
		goto bs
	}
	m.StepsLeft = b - 1
	Fn4639(m, c+8)
	a = m.M
	b = m.StepsLeft
	nd = m.ExcPending
	if nd != 0 {
		goto a
	}
	ne = 0
	*(*uint8)(unsafe.Add(a, _consts[19])) = uint8(ne)
	J = c
	h9 = gg
	iU = cy
	goto ap
aD:
	kk = *(*int32)(unsafe.Add(a, _consts[20]))
	dn = dk
	do = dk << 2
	aB = kk
bt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fT = *(*int32)(unsafe.Add(a, _consts[21]))
	if dn == aB {
		goto bl
	}
	fU = do + fT
	dp = *(*int32)(unsafe.Add(a, uint32(fU)))
	if dp&3 != 0 {
		dq = aB
		goto J
	}
	fV = *(*int32)(unsafe.Add(a, uint32(dp)+4))
	if -1073741825 < fV {
		dq = aB
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(dp)+4)) = fV&1073741823 | 1073741824
	kl = *(*int32)(unsafe.Add(a, uint32(fU)))
	m.StepsLeft = b - 1
	Fn4636(m, kl, d+8)
	a = m.M
	b = m.StepsLeft
	km = m.ExcPending
	if km != 0 {
		goto a
	}
	kn = *(*int32)(unsafe.Add(a, _consts[20]))
	dq = kn
J:
	dn = dn + 1
	do = do + 4
	aB = dq
	goto bt
bn:
	fY = aC + fT
	ds = *(*int32)(unsafe.Add(a, uint32(fY)))
	if ds&3 != 0 {
		dt = bD
		du = bE
		goto K
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(ds)+4))
	if 1073741823 < uint32(fZ) {
		dt = bD
		du = bE
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(ds)+4)) = fZ & 1023
	f0 = 2
	f1 = 1
	*(*int32)(unsafe.Add(a, uint32(fY))) = bD<<(uint(f0)%32) | f1
	f2 = bE - f1
	*(*int32)(unsafe.Add(a, _consts[18])) = f2
	f3 = aC >> (uint(f0) % 32)
	*(*int32)(unsafe.Add(a, _consts[22])) = f3
	dt = f3
	du = f2
K:
	aC = aC + 4
	bD = dt
	bE = du
	goto bm
bo:
	if dv != 0 {
		goto bu
	}
	gd = 1
bv:
	*(*int32)(unsafe.Add(a, _consts[20])) = gd
	*(*int32)(unsafe.Add(a, _consts[22])) = 0
	goto bp
bu:
	bF = *(*int32)(unsafe.Add(a, _consts[21]))
	f5 = 2
	f6 = 4
	aD = bF + f6
	bG = bF + f4<<(uint(f5)%32) - f6
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(aD) < uint32(bG) {
		goto bw
	}
bx:
	kv = *(*int32)(unsafe.Add(a, _consts[18]))
	gd = kv + 1
	goto bv
bw:
	dw = aD - 4
	f7 = aD + (-4 - bF)
by:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f8 = 4
	f9 = f7 + f8
	aE = dw + f8
	kt = *(*int32)(unsafe.Add(a, uint32(aE)))
	if kt&3 != 1 {
		dw = aE
		f7 = f9
		goto by
	}
	dx = bG
bz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bH = dx - 4
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	if dy&3 == 1 {
		dx = bH
		goto bz
	}
	ga = bH + 4
	if uint32(ga) <= uint32(aE) {
		aD = aE
		bG = ga
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = dy
	gb = dy & -4
	ku = *(*int32)(unsafe.Add(a, uint32(gb)+4))
	dz = f9 >> 2
	if 524288 <= uint32(dz) {
		goto bA
	}
	gc = dz
bB:
	*(*int32)(unsafe.Add(a, uint32(gb)+4)) = ku&-1073740801 + gc<<10
	if uint32(bF+dv<<(uint(f5)%32)) < uint32(bH) {
		aD = dw + 8
		bG = bH
		goto L
	}
	goto bx
bA:
	gc = dz&524287 | 524288
	goto bB
br:
	kz = *(*int32)(unsafe.Add(a, _consts[21]))
	gh = 2
	gi = kz + bI<<(uint(gh)%32)
	bK = *(*int32)(unsafe.Add(a, uint32(gi)))
	*(*int32)(unsafe.Add(a, uint32(gi))) = bK | gh
	gj = *(*int32)(unsafe.Add(a, uint32(bK)+4))
	if gj&-1073741824 == 1073741824 {
		goto bC
	}
	gH = aF
	gI = bJ
bD:
	bI = bI + 1
	aF = gH
	bJ = gI
	goto bq
bC:
	gk = gj & 1073741823
	*(*int32)(unsafe.Add(a, uint32(bK)+4)) = gk
	gl = 0
	x = gk
	g = bK
	y = gl
	z = c + 8
	bL = gl
	A = bJ
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dA = x & 15
	switch dA - 7 {
	case 0:
		goto bE
	case 1:
		goto bF
	default:
	}
	lf = base.B2i32(dA != 10)
	if dA != 10 {
		goto p
	}
	lg = int32(*(*uint8)(unsafe.Add(a, uint32(g)+17)))
	if lg&2 == 0 {
		goto p
	}
	aV = *(*int32)(unsafe.Add(a, uint32(g)+8))
	lh = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = lh + 1
	gy = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	if gy&-1073741824 != 1073741824 {
		goto p
	}
	gz = gy & 1073741823
	*(*int32)(unsafe.Add(a, uint32(aV)+4)) = gz
	x = gz
	g = aV
	goto M
bG:
	gH = Y + aF
	gI = Z
	goto bD
N:
	goto bG
q:
	lo = *(*int32)(unsafe.Add(a, uint32(b9)+4))
	x = lo
	g = b9
	y = d1
	z = d2
	bL = d3
	A = d4
	goto M
e:
	if X == 0 {
		goto bH
	}
	gC = X - 1
	gD = gC
	gE = G
	gF = G + gC<<2 + 8
bI:
	gG = *(*int32)(unsafe.Add(a, uint32(gF)))
	if gG == 0 {
		goto N
	}
	b9 = gG
	d1 = gD
	d2 = gE
	d3 = Y
	d4 = Z
	goto q
r:
	aW = dW
	b3 = dX
bJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if b3 == 0 {
		X = bZ
		G = b0
		Y = b1
		Z = b2
		goto e
	}
	li = int32(*(*uint8)(unsafe.Add(a, uint32(aW+9))))
	if li&2 != 0 {
		goto bK
	}
bL:
	aW = aW + 16
	b3 = b3 - 1
	goto bJ
s:
	gu = *(*int32)(unsafe.Add(a, uint32(aM)+16))
	gv = *(*int32)(unsafe.Add(a, uint32(aM)+20))
	k4 = int32(*(*uint8)(unsafe.Add(a, uint32(aM)+8)))
	if k4&4 != 0 {
		dW = gu
		dX = gv
		bZ = aN
		b0 = aO
		b1 = aP
		b2 = aQ
		goto r
	}
	W = gu
	bU = gv
bM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bU == 0 {
		X = aN
		G = aO
		Y = aP
		Z = aQ
		goto e
	}
	k5 = int32(*(*uint8)(unsafe.Add(a, uint32(W+8))))
	if k5 == 12 {
		goto bN
	}
	dS = W
bO:
	k7 = int32(*(*uint8)(unsafe.Add(a, uint32(dS)+9)))
	if k7&2 == 0 {
		goto O
	}
	aR = *(*int32)(unsafe.Add(a, uint32(dS)))
	k8 = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = k8 + 1
	gw = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	if gw&-1073741824 != 1073741824 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(aR)+4)) = gw & 1073741823
	aS = W
	bV = bU
	bW = aN
	bX = aO
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aT = aS + 24
	bY = bV - 1
	if bY == 0 {
		b9 = aR
		d1 = bW
		d2 = bX
		d3 = aP
		d4 = aQ
		goto q
	}
	k9 = int32(*(*uint8)(unsafe.Add(a, uint32(aS+32))))
	if k9 == 12 {
		goto bP
	}
	dT = aT
bQ:
	lb = int32(*(*uint8)(unsafe.Add(a, uint32(dT)+9)))
	if lb&2 == 0 {
		aS = aT
		bV = bY
		goto t
	}
	aU = *(*int32)(unsafe.Add(a, uint32(dT)))
	lc = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = lc + 1
	gx = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	if gx&-1073741824 != 1073741824 {
		aS = aT
		bV = bY
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(aU)+4)) = gx & 1073741823
	if bW == 1022 {
		goto bR
	}
	dU = bW
	dV = bX
bS:
	*(*int32)(unsafe.Add(a, uint32(dV+dU<<2)+8)) = aU
	aS = aT
	bV = bY
	bW = dU + 1
	bX = dV
	goto t
bE:
	gt = bL + 1
	if 1023 < uint32(x) {
		aM = g
		aN = y
		aO = z
		aP = gt
		aQ = A
		goto s
	}
	m.StepsLeft = b - 1
	Fn4637(m, g)
	a = m.M
	b = m.StepsLeft
	k3 = m.ExcPending
	if k3 != 0 {
		goto a
	}
	aM = g
	aN = y
	aO = z
	aP = gt
	aQ = A
	goto s
bF:
	aG = bL + 1
	if x&512 != 0 {
		X = y
		G = z
		Y = aG
		Z = A
		goto e
	}
	if uint32(x) <= 1023 {
		goto bT
	}
	bM = x
bU:
	if bM&256 != 0 {
		dB = bM
		T = A
		goto P
	}
	kC = *(*int32)(unsafe.Add(a, uint32(g)+20))
	kD = *(*int32)(unsafe.Add(a, uint32(kC)+8))
	if kD == 2720 {
		goto bV
	}
bW:
	kG = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dB = kG
	T = 1
P:
	if dB&128 == 0 {
		aI = y
		aJ = z
		goto Q
	}
	m.StepsLeft = b - 1
	Fn4604(m, g, c+4124, c+4104)
	a = m.M
	b = m.StepsLeft
	kH = m.ExcPending
	if kH != 0 {
		goto a
	}
	kI = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[30])))
	kJ = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[27])))
	dC = kJ
	dD = kI
	B = y
	C = z
bX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dC == 0 {
		aI = B
		aJ = C
		goto Q
	}
	bN = *(*int32)(unsafe.Add(a, uint32(dD)))
	kK = int32(*(*uint8)(unsafe.Add(a, uint32(bN)+9)))
	if kK&2 == 0 {
		bO = B
		bP = C
		goto u
	}
	gm = *(*int32)(unsafe.Add(a, uint32(bN)+8))
	if gm&65536 == 0 {
		bO = B
		bP = C
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(bN)+8)) = gm & -196609
	aH = *(*int32)(unsafe.Add(a, uint32(bN)))
	kL = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = kL + 1
	gn = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	if gn&-1073741824 != 1073741824 {
		bO = B
		bP = C
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(aH)+4)) = gn & 1073741823
	if B == 1022 {
		goto bY
	}
	dE = B
	dF = C
bZ:
	*(*int32)(unsafe.Add(a, uint32(dF+dE<<2)+8)) = aH
	bO = dE + 1
	bP = dF
u:
	dC = dC - 1
	dD = dD + 16
	B = bO
	C = bP
	goto bX
bT:
	m.StepsLeft = b - 1
	Fn4637(m, g)
	a = m.M
	b = m.StepsLeft
	kA = m.ExcPending
	if kA != 0 {
		goto a
	}
	kB = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bM = kB
	goto bU
bV:
	kE = *(*int32)(unsafe.Add(a, uint32(g)+16))
	kF = *(*int32)(unsafe.Add(a, uint32(kE)+192))
	if kF == 0 {
		dB = bM
		T = A
		goto P
	}
	goto bW
Q:
	kO = *(*int32)(unsafe.Add(a, uint32(g)+20))
	gp = *(*int32)(unsafe.Add(a, uint32(kO)+88))
	if gp == 2782 {
		goto b0
	}
	m.StepsLeft = b - 1
	F = m.T0[gp].(func(*base.Module, int32, int32, int32) int32)(m, g, c+4124, c+4104)
	a = m.M
	b = m.StepsLeft
	kW = m.ExcPending
	if kW != 0 {
		goto a
	}
	dK = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[30])))
	dL = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[27])))
	if F == 0 {
		dW = dK
		dX = dL
		bZ = aI
		b0 = aJ
		b1 = aG
		b2 = T
		goto r
	}
	kX = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(F))) = kX + 1
	dM = *(*int32)(unsafe.Add(a, uint32(F)+4))
	if dM&-1073741824 != 1073741824 {
		dW = dK
		dX = dL
		bZ = aI
		b0 = aJ
		b1 = aG
		b2 = T
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = dM & 1073741823
	if dM&1073740800 == 0 {
		goto b1
	}
b2:
	bT = dK
	dN = dL
	U = aI
	V = aJ
b3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dN == 0 {
		aM = F
		aN = U
		aO = V
		aP = aG
		aQ = T
		goto s
	}
	kZ = int32(*(*uint8)(unsafe.Add(a, uint32(bT+9))))
	if kZ&2 == 0 {
		dQ = U
		dR = V
		goto R
	}
	aL = *(*int32)(unsafe.Add(a, uint32(bT)))
	k0 = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = k0 + 1
	gs = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	if gs&-1073741824 != 1073741824 {
		dQ = U
		dR = V
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(aL)+4)) = gs & 1073741823
	if U == 1022 {
		goto b4
	}
	dO = U
	dP = V
b5:
	*(*int32)(unsafe.Add(a, uint32(dP+dO<<2)+8)) = aL
	dQ = dO + 1
	dR = dP
R:
	bT = bT + 16
	dN = dN - 1
	U = dQ
	V = dR
	goto b3
bY:
	m.StepsLeft = b - 1
	kM = Fn4635(m, C)
	a = m.M
	b = m.StepsLeft
	kN = m.ExcPending
	if kN != 0 {
		goto a
	}
	dE = 0
	dF = kM
	goto bZ
b0:
	m.StepsLeft = b - 1
	Fn4602(m, g, c+4124, c+4104)
	a = m.M
	b = m.StepsLeft
	kP = m.ExcPending
	if kP != 0 {
		goto a
	}
	kQ = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[30])))
	kR = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[27])))
	dG = kR
	dH = kQ
	D = aI
	E = aJ
b6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dG == 0 {
		X = D
		G = E
		Y = aG
		Z = T
		goto e
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(dH)))
	kS = int32(*(*uint8)(unsafe.Add(a, uint32(bQ)+9)))
	if kS&2 == 0 {
		bR = D
		bS = E
		goto v
	}
	gq = *(*int32)(unsafe.Add(a, uint32(bQ)+8))
	if gq&131072 == 0 {
		bR = D
		bS = E
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(bQ)+8)) = gq & -196609
	aK = *(*int32)(unsafe.Add(a, uint32(bQ)))
	kT = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = kT + 1
	gr = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	if gr&-1073741824 != 1073741824 {
		bR = D
		bS = E
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(aK)+4)) = gr & 1073741823
	if D == 1022 {
		goto b7
	}
	dI = D
	dJ = E
b8:
	*(*int32)(unsafe.Add(a, uint32(dJ+dI<<2)+8)) = aK
	bR = dI + 1
	bS = dJ
v:
	dG = dG - 1
	dH = dH + 16
	D = bR
	E = bS
	goto b6
b7:
	m.StepsLeft = b - 1
	kU = Fn4635(m, E)
	a = m.M
	b = m.StepsLeft
	kV = m.ExcPending
	if kV != 0 {
		goto a
	}
	dI = 0
	dJ = kU
	goto b8
b1:
	m.StepsLeft = b - 1
	Fn4637(m, F)
	a = m.M
	b = m.StepsLeft
	kY = m.ExcPending
	if kY != 0 {
		goto a
	}
	goto b2
b4:
	m.StepsLeft = b - 1
	k1 = Fn4635(m, V)
	a = m.M
	b = m.StepsLeft
	k2 = m.ExcPending
	if k2 != 0 {
		goto a
	}
	dO = 0
	dP = k1
	goto b5
bN:
	k6 = *(*int32)(unsafe.Add(a, uint32(W)))
	dS = k6
	goto bO
O:
	W = W + 24
	bU = bU - 1
	goto bM
bP:
	la = *(*int32)(unsafe.Add(a, uint32(aT)))
	dT = la
	goto bQ
bR:
	m.StepsLeft = b - 1
	ld = Fn4635(m, bX)
	a = m.M
	b = m.StepsLeft
	le = m.ExcPending
	if le != 0 {
		goto a
	}
	dU = 0
	dV = ld
	goto bS
p:
	X = y
	G = z
	Y = lf + bL
	Z = A
	goto e
b9:
	*(*int32)(unsafe.Add(a, uint32(aX)+4)) = gA & 1073741823
	aY = aW
	b4 = b3
	b5 = bZ
	b6 = b0
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b7 = aY + 16
	b8 = b4 - 1
	if b8 == 0 {
		b9 = aX
		d1 = b5
		d2 = b6
		d3 = b1
		d4 = b2
		goto q
	}
	lk = int32(*(*uint8)(unsafe.Add(a, uint32(aY+25))))
	if lk&2 == 0 {
		aY = b7
		b4 = b8
		goto w
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(b7)))
	ll = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = ll + 1
	gB = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	if gB&-1073741824 != 1073741824 {
		aY = b7
		b4 = b8
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(aZ)+4)) = gB & 1073741823
	if b5 == 1022 {
		goto ca
	}
	dY = b5
	dZ = b6
cb:
	*(*int32)(unsafe.Add(a, uint32(dZ+dY<<2)+8)) = aZ
	aY = b7
	b4 = b8
	b5 = dY + 1
	b6 = dZ
	goto w
bK:
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	lj = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = lj + 1
	gA = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	if gA&-1073741824 == 1073741824 {
		goto b9
	}
	goto bL
ca:
	m.StepsLeft = b - 1
	lm = Fn4635(m, b6)
	a = m.M
	b = m.StepsLeft
	ln = m.ExcPending
	if ln != 0 {
		goto a
	}
	dY = 0
	dZ = lm
	goto cb
bH:
	d0 = *(*int32)(unsafe.Add(a, uint32(G)))
	if d0 == 0 {
		goto N
	}
	gD = 1021
	gE = d0
	gF = d0 + 4092
	goto bI
S:
	m.StepsLeft = b - 1
	Fn4639(m, f+8)
	a = m.M
	b = m.StepsLeft
	nf = m.ExcPending
	if nf != 0 {
		goto a
	}
	iM = 0
	*(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[26]))) = iM
	*(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[27]))) = iM
	ng = m.G0
	co = ng - 16
	m.G0 = co
	nh = *(*int32)(unsafe.Add(a, _consts[17]))
	m.StepsLeft = b - 1
	hI = Fn10427(m, nh, 1, co+8)
	a = m.M
	b = m.StepsLeft
	if hI != 0 {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[29]))) = 0
	iN = *(*int64)(unsafe.Add(a, uint32(co)+8))
	iO = 1000000000
	iP = base.I64_div_u_s(iN, iO)
	*(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[27]))) = iP
	oh = iN - iP*iO
	*(*uint32)(unsafe.Add(a, uint32(f)+uint32(_consts[26]))) = uint32(oh)
cd:
	m.G0 = co + 16
	oi = int64(*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[26]))))
	oj = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[27])))
	eN = 4
	eO = a0 - 1
ce:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hJ = *(*int32)(unsafe.Add(a, _consts[21]))
	if eO == 0 {
		goto cf
	}
	hK = hJ + eN
	hL = *(*int32)(unsafe.Add(a, uint32(hK)))
	if hL&3 != 2 {
		goto x
	}
	e = hL & -4
	hM = *(*int32)(unsafe.Add(a, uint32(e)+4))
	switch hM&15 - 7 {
	case 0:
		goto cg
	case 1:
		goto ch
	default:
	}
x:
	eN = eN + 4
	eO = eO - 1
	goto ce
bs:
	a0 = *(*int32)(unsafe.Add(a, _consts[20]))
	if bJ == 0 {
		f = c
		hG = ky
		hH = gf
		eM = aF
		iL = cy
		goto S
	}
	gJ = *(*int32)(unsafe.Add(a, _consts[21]))
	ca = gJ + 4
	d5 = 1
ci:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if d5 == a0 {
		goto cj
	}
	eL = *(*int32)(unsafe.Add(a, uint32(ca)))
	if eL&3 != 2 {
		goto T
	}
	a9 = eL & -4
	hE = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	if hE&271 != 8 {
		goto T
	}
	m8 = *(*int32)(unsafe.Add(a, uint32(a9)+20))
	m9 = *(*int32)(unsafe.Add(a, uint32(m8)+8))
	if m9 == 2720 {
		goto ck
	}
cl:
	*(*int32)(unsafe.Add(a, uint32(ca))) = eL | 3
	nc = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	hF = nc | -1073741824
cm:
	*(*int32)(unsafe.Add(a, uint32(a9)+4)) = hF
T:
	ca = ca + 4
	d5 = d5 + 1
	goto ci
cj:
	gK = gJ
	cb = aF
	d6 = 1
cn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if a0 != d6 {
		goto co
	}
	iz = 0
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[26]))) = iz
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[27]))) = iz
	mt = m.G0
	ck = mt - 16
	m.G0 = ck
	mu = *(*int32)(unsafe.Add(a, _consts[17]))
	m.StepsLeft = b - 1
	hn = Fn10427(m, mu, 1, ck+8)
	a = m.M
	b = m.StepsLeft
	if hn != 0 {
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[29]))) = 0
	iA = *(*int64)(unsafe.Add(a, uint32(ck)+8))
	iB = 1000000000
	iC = base.I64_div_u_s(iA, iB)
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[27]))) = iC
	n9 = iA - iC*iB
	*(*uint32)(unsafe.Add(a, uint32(c)+uint32(_consts[26]))) = uint32(n9)
cq:
	m.G0 = ck + 16
	oa = int64(*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[26]))))
	ob = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[27])))
	mv = *(*int32)(unsafe.Add(a, _consts[31]))
	if mv == 0 {
		goto cr
	}
	mC = m.G0
	t = mC - 16
	m.G0 = t
	*(*int32)(unsafe.Add(a, _consts[32])) = 1
	mD = *(*int32)(unsafe.Add(a, _consts[20]))
	*(*int32)(unsafe.Add(a, _consts[33])) = mD
	a8 = *(*int32)(unsafe.Add(a, _consts[34]))
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = 0
	mE = *(*int32)(unsafe.Add(a, _consts[8]))
	m.StepsLeft = b - 1
	Fn4640(m, t+12)
	a = m.M
	b = m.StepsLeft
	mF = m.ExcPending
	if mF != 0 {
		goto a
	}
	mG = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if a8 == 0 {
		goto cs
	}
	mJ = m.G0
	u = mJ - 32
	m.G0 = u
	mK = *(*int32)(unsafe.Add(a, uint32(a8)+184))
	hs = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(mK)+32)) = hs
	ht = *(*int32)(unsafe.Add(a, _consts[31]))
	if ht != 0 {
		goto ct
	}
cu:
	mL = *(*int32)(unsafe.Add(a, _consts[35]))
	*(*int32)(unsafe.Add(a, uint32(a8)+104)) = mL
	*(*int32)(unsafe.Add(a, _consts[31])) = a8
	cz = 0
	*(*int64)(unsafe.Add(a, uint32(u))) = cz
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = cz
	*(*int64)(unsafe.Add(a, uint32(u)+16)) = cz
	*(*int64)(unsafe.Add(a, uint32(u)+24)) = cz
	mM = *(*int32)(unsafe.Add(a, uint32(a8)+108))
	*(*int32)(unsafe.Add(a, uint32(u))) = mM
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = 1
	m.StepsLeft = b - 1
	Fn271(m, u)
	a = m.M
	b = m.StepsLeft
	mN = m.ExcPending
	if mN != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
U:
	gK = gL
	cb = hD
	d6 = d6 + 1
	goto cn
co:
	gL = gK + 4
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	gN = 3
	if gM&gN != gN {
		hD = cb
		goto U
	}
	d7 = 0
	d8 = d7
	h = gM & -4
	k = d7
	l = c + 8
	aa = d7
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if d8&1 != 0 {
		goto cv
	}
cw:
	ab = aa + 1
	ee = *(*int32)(unsafe.Add(a, uint32(h)+4))
	switch ee&15 - 7 {
	case 0:
		a3 = h
		a4 = k
		a5 = l
		goto y
	case 1:
		goto cx
	default:
		H = k
		s = l
		I = ab
	}
f:
	if H == 0 {
		goto cy
	}
	hi = H - 1
	hj = hi
	hk = s
	hl = s + hi<<2 + 8
cz:
	hm = *(*int32)(unsafe.Add(a, uint32(hl)))
	if hm != 0 {
		d8 = 1
		h = hm
		k = hj
		l = hk
		aa = I
		goto V
	}
cA:
	hD = cb - I
	goto U
z:
	d8 = 1
	h = eF
	k = eG
	l = eH
	aa = eI
	goto V
W:
	a7 = hg
	cg = hh
cB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cg == 0 {
		H = ex
		s = ey
		I = ab
		goto f
	}
	mn = int32(*(*uint8)(unsafe.Add(a, uint32(a7+9))))
	if mn&2 == 0 {
		goto cC
	}
	mo = *(*int32)(unsafe.Add(a, uint32(a7)))
	ch = a7
	ez = cg
	ci = ex
	cj = ey
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eA = ez - 1
	if eA == 0 {
		eF = mo
		eG = ci
		eH = cj
		eI = ab
		goto z
	}
	eB = ch + 16
	mp = int32(*(*uint8)(unsafe.Add(a, uint32(ch+25))))
	if mp&2 == 0 {
		ch = eB
		ez = eA
		goto X
	}
	mq = *(*int32)(unsafe.Add(a, uint32(eB)))
	if ci == 1022 {
		goto cD
	}
	eC = ci
	eD = cj
cE:
	*(*int32)(unsafe.Add(a, uint32(eD+eC<<2)+8)) = mq
	ch = eB
	ez = eA
	ci = eC + 1
	cj = eD
	goto X
y:
	ha = *(*int32)(unsafe.Add(a, uint32(a3)+16))
	hb = *(*int32)(unsafe.Add(a, uint32(a3)+20))
	mc = int32(*(*uint8)(unsafe.Add(a, uint32(a3)+8)))
	if mc&4 != 0 {
		hg = ha
		hh = hb
		ex = a4
		ey = a5
		goto W
	}
	ae = ha
	cd = hb
cF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cd == 0 {
		H = a4
		s = a5
		I = ab
		goto f
	}
	md = int32(*(*uint8)(unsafe.Add(a, uint32(ae+8))))
	if md == 12 {
		goto cG
	}
	es = ae
cH:
	mf = int32(*(*uint8)(unsafe.Add(a, uint32(es)+9)))
	if mf&2 != 0 {
		goto cI
	}
	ae = ae + 24
	cd = cd - 1
	goto cF
cx:
	if ee&512 != 0 {
		H = k
		s = l
		I = ab
		goto f
	}
	if ee&128 == 0 {
		ej = k
		ek = l
		goto Y
	}
	m.StepsLeft = b - 1
	Fn4604(m, h, c+4124, c+4104)
	a = m.M
	b = m.StepsLeft
	lI = m.ExcPending
	if lI != 0 {
		goto a
	}
	lJ = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[30])))
	lK = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[27])))
	ef = lK
	eg = lJ
	a1 = k
	a2 = l
cJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ef == 0 {
		ej = a1
		ek = a2
		goto Y
	}
	gV = *(*int32)(unsafe.Add(a, uint32(eg)))
	lL = int32(*(*uint8)(unsafe.Add(a, uint32(gV)+9)))
	if lL&2 != 0 {
		goto cK
	}
	gW = a1
	gX = a2
cL:
	ef = ef - 1
	eg = eg + 16
	a1 = gW
	a2 = gX
	goto cJ
cM:
	if d9&15 != 10 {
		H = k
		s = l
		I = aa
		goto f
	}
	lG = int32(*(*uint8)(unsafe.Add(a, uint32(h)+17)))
	if lG&2 == 0 {
		H = k
		s = l
		I = aa
		goto f
	}
	lH = *(*int32)(unsafe.Add(a, uint32(h)+8))
	eF = lH
	eG = k
	eH = l
	eI = aa
	goto z
cv:
	d9 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if base.B2i32(1073741823 < uint32(d9))|base.B2i32(d9&1073740800 == 0) != 0 {
		goto cM
	}
	gO = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = gO & 1023
	gP = int32(uint32(gO)>>10) & 1048575
	lq = *(*int32)(unsafe.Add(a, _consts[20]))
	if 524288 <= uint32(lq) {
		goto cN
	}
	lz = 12715352
	lA = *(*int32)(unsafe.Add(a, _consts[21]))
	ed = 2
	gT = lA + gP<<(uint(ed)%32)
	lB = 12715360
	lC = *(*int32)(unsafe.Add(a, _consts[22]))
	gU = 1
	*(*int32)(unsafe.Add(a, uint32(gT))) = lC<<(uint(ed)%32) | gU
	lD = 12715376
	lE = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*int32)(unsafe.Add(a, _consts[18])) = lE - gU
	lF = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, _consts[22])) = (gT - lF) >> (uint(ed) % 32)
cO:
	goto cw
cN:
	lr = *(*int32)(unsafe.Add(a, _consts[21]))
	ea = lr + gP<<2
	ls = *(*int32)(unsafe.Add(a, uint32(ea)))
	if ls&-4 != h {
		goto cP
	}
	ec = ea
cQ:
	lu = 12715360
	lv = *(*int32)(unsafe.Add(a, _consts[22]))
	gR = 2
	gS = 1
	*(*int32)(unsafe.Add(a, uint32(ec))) = lv<<(uint(gR)%32) | gS
	lw = 12715376
	lx = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*int32)(unsafe.Add(a, _consts[18])) = lx - gS
	ly = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, _consts[22])) = (ec - ly) >> (uint(gR) % 32)
	goto cO
cP:
	eb = ea
cR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gQ = eb + 2097152
	lt = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[25])))
	if h != lt&-4 {
		eb = gQ
		goto cR
	}
	ec = gQ
	goto cQ
Y:
	lP = *(*int32)(unsafe.Add(a, uint32(h)+20))
	lQ = *(*int32)(unsafe.Add(a, uint32(lP)+88))
	m.StepsLeft = b - 1
	r = m.T0[lQ].(func(*base.Module, int32, int32, int32) int32)(m, h, c+4124, c+4104)
	a = m.M
	b = m.StepsLeft
	lR = m.ExcPending
	if lR != 0 {
		goto a
	}
	gY = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[30])))
	gZ = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[27])))
	if r == 0 {
		hg = gY
		hh = gZ
		ex = ej
		ey = ek
		goto W
	}
	cc = gY
	el = gZ
	ac = ej
	ad = ek
cS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if el != 0 {
		goto cT
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if base.B2i32(1073741823 < uint32(g2))|base.B2i32(g2&1073740800 == 0) != 0 {
		a3 = r
		a4 = ac
		a5 = ad
		goto y
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = g3 & 1023
	g4 = int32(uint32(g3)>>10) & 1048575
	lW = *(*int32)(unsafe.Add(a, _consts[20]))
	if 524288 <= uint32(lW) {
		goto cU
	}
	l5 = 12715352
	l6 = *(*int32)(unsafe.Add(a, _consts[21]))
	er = 2
	g8 = l6 + g4<<(uint(er)%32)
	l7 = 12715360
	l8 = *(*int32)(unsafe.Add(a, _consts[22]))
	g9 = 1
	*(*int32)(unsafe.Add(a, uint32(g8))) = l8<<(uint(er)%32) | g9
	l9 = 12715376
	ma = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*int32)(unsafe.Add(a, _consts[18])) = ma - g9
	mb = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, _consts[22])) = (g8 - mb) >> (uint(er) % 32)
cV:
	a3 = r
	a4 = ac
	a5 = ad
	goto y
cK:
	lM = *(*int32)(unsafe.Add(a, uint32(gV)))
	if a1 == 1022 {
		goto cW
	}
	eh = a1
	ei = a2
cX:
	*(*int32)(unsafe.Add(a, uint32(ei+eh<<2)+8)) = lM
	gW = eh + 1
	gX = ei
	goto cL
cW:
	m.StepsLeft = b - 1
	lN = Fn4635(m, a2)
	a = m.M
	b = m.StepsLeft
	lO = m.ExcPending
	if lO != 0 {
		goto a
	}
	eh = 0
	ei = lN
	goto cX
cT:
	lS = int32(*(*uint8)(unsafe.Add(a, uint32(cc+9))))
	if lS&2 != 0 {
		goto cY
	}
	g0 = ac
	g1 = ad
cZ:
	cc = cc + 16
	el = el - 1
	ac = g0
	ad = g1
	goto cS
cY:
	lT = *(*int32)(unsafe.Add(a, uint32(cc)))
	if ac == 1022 {
		goto c0
	}
	em = ac
	en = ad
c1:
	*(*int32)(unsafe.Add(a, uint32(en+em<<2)+8)) = lT
	g0 = em + 1
	g1 = en
	goto cZ
c0:
	m.StepsLeft = b - 1
	lU = Fn4635(m, ad)
	a = m.M
	b = m.StepsLeft
	lV = m.ExcPending
	if lV != 0 {
		goto a
	}
	em = 0
	en = lU
	goto c1
cU:
	lX = *(*int32)(unsafe.Add(a, _consts[21]))
	eo = lX + g4<<2
	lY = *(*int32)(unsafe.Add(a, uint32(eo)))
	if lY&-4 != r {
		goto c2
	}
	eq = eo
c3:
	l0 = 12715360
	l1 = *(*int32)(unsafe.Add(a, _consts[22]))
	g6 = 2
	g7 = 1
	*(*int32)(unsafe.Add(a, uint32(eq))) = l1<<(uint(g6)%32) | g7
	l2 = 12715376
	l3 = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*int32)(unsafe.Add(a, _consts[18])) = l3 - g7
	l4 = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, _consts[22])) = (eq - l4) >> (uint(g6) % 32)
	goto cV
c2:
	ep = eo
c4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g5 = ep + 2097152
	lZ = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[25])))
	if r != lZ&-4 {
		ep = g5
		goto c4
	}
	eq = g5
	goto c3
cG:
	me = *(*int32)(unsafe.Add(a, uint32(ae)))
	es = me
	goto cH
cI:
	mg = *(*int32)(unsafe.Add(a, uint32(es)))
	hc = ae
	hd = cd
	ce = a4
	cf = a5
c5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a6 = hc + 24
	he = hd
c6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	et = he - 1
	if et == 0 {
		eF = mg
		eG = ce
		eH = cf
		eI = ab
		goto z
	}
	mh = int32(*(*uint8)(unsafe.Add(a, uint32(a6+8))))
	if mh == 12 {
		goto c7
	}
	eu = a6
c8:
	hf = a6 + 24
	mj = int32(*(*uint8)(unsafe.Add(a, uint32(eu)+9)))
	if mj&2 == 0 {
		a6 = hf
		he = et
		goto c6
	}
	mk = *(*int32)(unsafe.Add(a, uint32(eu)))
	if ce == 1022 {
		goto c9
	}
	ev = ce
	ew = cf
da:
	*(*int32)(unsafe.Add(a, uint32(ew+ev<<2)+8)) = mk
	hc = hf - 24
	hd = et
	ce = ev + 1
	cf = ew
	goto c5
c7:
	mi = *(*int32)(unsafe.Add(a, uint32(a6)))
	eu = mi
	goto c8
c9:
	m.StepsLeft = b - 1
	ml = Fn4635(m, cf)
	a = m.M
	b = m.StepsLeft
	mm = m.ExcPending
	if mm != 0 {
		goto a
	}
	ev = 0
	ew = ml
	goto da
cC:
	a7 = a7 + 16
	cg = cg - 1
	goto cB
cD:
	m.StepsLeft = b - 1
	mr = Fn4635(m, cj)
	a = m.M
	b = m.StepsLeft
	ms = m.ExcPending
	if ms != 0 {
		goto a
	}
	eC = 0
	eD = mr
	goto cE
cy:
	eE = *(*int32)(unsafe.Add(a, uint32(s)))
	if eE == 0 {
		goto cA
	}
	hj = 1021
	hk = eE
	hl = eE + 4092
	goto cz
cp:
	*(*int32)(unsafe.Add(a, _consts[23])) = hn
	goto cq
Z:
	iD = 0
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[26]))) = iD
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[27]))) = iD
	m1 = m.G0
	cm = m1 - 16
	m.G0 = cm
	m2 = *(*int32)(unsafe.Add(a, _consts[17]))
	m.StepsLeft = b - 1
	hA = Fn10427(m, m2, 1, cm+8)
	a = m.M
	b = m.StepsLeft
	if hA != 0 {
		goto db
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[29]))) = 0
	iE = *(*int64)(unsafe.Add(a, uint32(cm)+8))
	iF = 1000000000
	iG = base.I64_div_u_s(iE, iF)
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[27]))) = iG
	oc = iE - iG*iF
	*(*uint32)(unsafe.Add(a, uint32(c)+uint32(_consts[26]))) = uint32(oc)
dc:
	m.G0 = cm + 16
	m3 = 12715408
	od = *(*int64)(unsafe.Add(a, _consts[36]))
	oe = int64(*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[26]))))
	of = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, _consts[36])) = od + (oe - oa + (of-ob)*1000000000)
	hB = 1
	m4 = int32(*(*uint8)(unsafe.Add(a, _consts[37])))
	if m4 != hB {
		f = c
		hG = hB
		hH = gf
		eM = cb
		iL = cy
		goto S
	}
	m.StepsLeft = b - 1
	Fn4638(m)
	a = m.M
	b = m.StepsLeft
	m5 = m.ExcPending
	if m5 != 0 {
		goto a
	}
	iH = 0
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[26]))) = iH
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[27]))) = iH
	m6 = m.G0
	cn = m6 - 16
	m.G0 = cn
	m7 = *(*int32)(unsafe.Add(a, _consts[17]))
	m.StepsLeft = b - 1
	hC = Fn10427(m, m7, 1, cn+8)
	a = m.M
	b = m.StepsLeft
	if hC != 0 {
		goto dd
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[29]))) = 0
	iI = *(*int64)(unsafe.Add(a, uint32(cn)+8))
	iJ = 1000000000
	iK = base.I64_div_u_s(iI, iJ)
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[27]))) = iK
	og = iI - iK*iJ
	*(*uint32)(unsafe.Add(a, uint32(c)+uint32(_consts[26]))) = uint32(og)
de:
	m.G0 = cn + 16
	cw = c
	iZ = cy
	goto A
cr:
	eJ = a0 - 1
	eK = 4
df:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if eJ == 0 {
		goto Z
	}
	mw = *(*int32)(unsafe.Add(a, _consts[21]))
	ho = mw + eK
	hp = *(*int32)(unsafe.Add(a, uint32(ho)))
	hq = 3
	if hp&hq != hq {
		goto aa
	}
	o = hp & -4
	*(*int32)(unsafe.Add(a, uint32(ho))) = o
	hr = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if hr&256 != 0 {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = hr | 256
	mx = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = mx + 1
	my = *(*int32)(unsafe.Add(a, uint32(o)+20))
	mz = *(*int32)(unsafe.Add(a, uint32(my)+8))
	m.StepsLeft = b - 1
	m.T0[mz].(func(*base.Module, int32))(m, o)
	a = m.M
	b = m.StepsLeft
	mA = m.ExcPending
	if mA != 0 {
		goto a
	}
	mB = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = mB - 1
aa:
	eJ = eJ - 1
	eK = eK + 4
	goto df
dg:
	af = mH
dh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	Fn4640(m, t+12)
	a = m.M
	b = m.StepsLeft
	mO = m.ExcPending
	if mO != 0 {
		goto a
	}
	mP = int32(*(*uint8)(unsafe.Add(a, _consts[38])))
	if mP != 1 {
		goto di
	}
	mQ = 12715424
	mR = *(*int32)(unsafe.Add(a, _consts[32]))
	hu = 1
	*(*int32)(unsafe.Add(a, _consts[32])) = mR + hu
	hv = 0
	*(*int32)(unsafe.Add(a, _consts[34])) = hv
	mS = *(*int32)(unsafe.Add(a, uint32(af)))
	hw = mS - hu
	*(*int32)(unsafe.Add(a, uint32(af))) = hw
	if hw == hv {
		goto dj
	}
	mU = *(*int32)(unsafe.Add(a, uint32(af)+4))
	if mU&-1008 != 0 {
		goto ab
	}
	m.StepsLeft = b - 1
	Fn4630(m, af)
	a = m.M
	b = m.StepsLeft
	mV = m.ExcPending
	if mV != 0 {
		goto a
	}
ab:
	m.StepsLeft = b - 1
	Fn4640(m, t+12)
	a = m.M
	b = m.StepsLeft
	mW = m.ExcPending
	if mW != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	mX = Fn4641(m)
	a = m.M
	b = m.StepsLeft
	mY = m.ExcPending
	if mY != 0 {
		goto a
	}
	af = mX
	goto dh
cs:
	m.StepsLeft = b - 1
	mH = Fn4641(m)
	a = m.M
	b = m.StepsLeft
	mI = m.ExcPending
	if mI != 0 {
		goto a
	}
	goto dg
ct:
	*(*int32)(unsafe.Add(a, uint32(ht)+180)) = hs
	goto cu
di:
	*(*int32)(unsafe.Add(a, _consts[8])) = mE
	hx = *(*int32)(unsafe.Add(a, uint32(t)+12))
	*(*int32)(unsafe.Add(a, _consts[7])) = hx
	if base.B2i32(hx == 0)|mG != 0 {
		goto g
	}
	cl = *(*int32)(unsafe.Add(a, _consts[0]))
	if cl == 0 {
		goto g
	}
	hy = *(*int32)(unsafe.Add(a, uint32(cl)+12))
	if hy == 0 {
		goto g
	}
	mZ = int32(*(*uint8)(unsafe.Add(a, uint32(hy))))
	if mZ == 1 {
		goto g
	}
	hz = *(*int32)(unsafe.Add(a, uint32(cl)))
	m0 = int32(*(*uint8)(unsafe.Add(a, uint32(hz)+24)))
	if m0 == 149 {
		goto g
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = hz
	*(*int32)(unsafe.Add(a, uint32(cl))) = 12716576
g:
	m.G0 = t + 16
	goto Z
dj:
	m.StepsLeft = b - 1
	Fn4369(m, af)
	a = m.M
	b = m.StepsLeft
	mT = m.ExcPending
	if mT != 0 {
		goto a
	}
	goto ab
db:
	*(*int32)(unsafe.Add(a, _consts[23])) = hA
	goto dc
dd:
	*(*int32)(unsafe.Add(a, _consts[23])) = hC
	goto de
dk:
	hF = hE | 256
	goto cm
ck:
	na = *(*int32)(unsafe.Add(a, uint32(a9)+16))
	nb = *(*int32)(unsafe.Add(a, uint32(na)+192))
	if nb == 0 {
		goto dk
	}
	goto cl
cc:
	*(*int32)(unsafe.Add(a, _consts[23])) = hI
	goto cd
cf:
	hQ = 4
	hR = hJ + hQ
	cp = hR
	eP = hR
	eQ = a0<<2 - hQ
dl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if eQ != 0 {
		goto dm
	}
	iQ = 0
	*(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[26]))) = iQ
	*(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[27]))) = iQ
	nE = m.G0
	cq = nE - 16
	m.G0 = cq
	nF = *(*int32)(unsafe.Add(a, _consts[17]))
	m.StepsLeft = b - 1
	hV = Fn10427(m, nF, 1, cq+8)
	a = m.M
	b = m.StepsLeft
	if hV != 0 {
		goto dn
	}
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[29]))) = 0
	iR = *(*int64)(unsafe.Add(a, uint32(cq)+8))
	iS = 1000000000
	iT = base.I64_div_u_s(iR, iS)
	*(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[27]))) = iT
	ok = iR - iT*iS
	*(*uint32)(unsafe.Add(a, uint32(f)+uint32(_consts[26]))) = uint32(ok)
do:
	m.G0 = cq + 16
	nG = 12715384
	nH = *(*int32)(unsafe.Add(a, _consts[39]))
	*(*int32)(unsafe.Add(a, _consts[39])) = nH + eM
	nI = 12715416
	ol = *(*int64)(unsafe.Add(a, _consts[40]))
	om = int64(*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[26]))))
	on = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, _consts[40])) = ol + (om - oi + (on-oj)*1000000000)
	nJ = 0
	*(*uint8)(unsafe.Add(a, _consts[19])) = uint8(nJ)
	eS = f
	hW = hG
	hX = hH
	eT = eM + gg
	e3 = iL
	goto am
cg:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = hM&-32 | 17
	m.StepsLeft = b - 1
	Fn4563(m, e)
	a = m.M
	b = m.StepsLeft
	nx = m.ExcPending
	if nx != 0 {
		goto a
	}
	goto x
ch:
	ni = *(*int32)(unsafe.Add(a, _consts[41]))
	nj = *(*int32)(unsafe.Add(a, uint32(e)+8))
	hN = 2
	*(*int32)(unsafe.Add(a, uint32(ni+nj<<(uint(hN)%32)))) = e | 1
	nk = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = nk&-32 | 17
	nl = *(*int32)(unsafe.Add(a, uint32(e)+20))
	nm = *(*int32)(unsafe.Add(a, uint32(nl)))
	*(*int32)(unsafe.Add(a, uint32(hK))) = e - nm | hN
	hO = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if hO&512 == 0 {
		goto dp
	}
dq:
	ns = *(*int32)(unsafe.Add(a, _consts[41]))
	nt = *(*int32)(unsafe.Add(a, uint32(e)+8))
	nu = 12716520
	nv = *(*int32)(unsafe.Add(a, _consts[42]))
	hP = 1
	*(*int32)(unsafe.Add(a, uint32(ns+nt<<2))) = nv<<(uint(hP)%32) | hP
	nw = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, _consts[42])) = nw
	goto x
dp:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = hO | 512
	nn = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = nn + 1
	no = *(*int32)(unsafe.Add(a, uint32(e)+20))
	np = *(*int32)(unsafe.Add(a, uint32(no)+4))
	m.StepsLeft = b - 1
	m.T0[np].(func(*base.Module, int32))(m, e)
	a = m.M
	b = m.StepsLeft
	nq = m.ExcPending
	if nq != 0 {
		goto a
	}
	nr = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = nr - 1
	goto dq
dm:
	hS = *(*int32)(unsafe.Add(a, uint32(cp)))
	if hS&3 == 2 {
		goto dr
	}
ds:
	eR = 4
	cp = cp + eR
	eP = eP + eR
	eQ = eQ - eR
	goto dl
dr:
	ny = 12715360
	nz = *(*int32)(unsafe.Add(a, _consts[22]))
	hT = 2
	hU = 1
	*(*int32)(unsafe.Add(a, uint32(cp))) = nz<<(uint(hT)%32) | hU
	nA = 12715376
	nB = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*int32)(unsafe.Add(a, _consts[18])) = nB - hU
	nC = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, _consts[22])) = (eP - nC) >> (uint(hT) % 32)
	m.StepsLeft = b - 1
	Fn4930(m, hS&-4)
	a = m.M
	b = m.StepsLeft
	nD = m.ExcPending
	if nD != 0 {
		goto a
	}
	goto ds
dn:
	*(*int32)(unsafe.Add(a, _consts[23])) = hV
	goto do
an:
	if eU != 0 {
		goto dt
	}
	h8 = 1
du:
	*(*int32)(unsafe.Add(a, _consts[20])) = h8
	*(*int32)(unsafe.Add(a, _consts[22])) = 0
	goto ao
dt:
	cr = *(*int32)(unsafe.Add(a, _consts[21]))
	h0 = 2
	h1 = 4
	ba = cr + h1
	cs = cr + hZ<<(uint(h0)%32) - h1
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(ba) < uint32(cs) {
		goto dv
	}
dw:
	nM = *(*int32)(unsafe.Add(a, _consts[18]))
	h8 = nM + 1
	goto du
dv:
	eV = ba - 4
	h2 = ba + (-4 - cr)
dx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h3 = 4
	h4 = h2 + h3
	bb = eV + h3
	nK = *(*int32)(unsafe.Add(a, uint32(bb)))
	if nK&3 != 1 {
		eV = bb
		h2 = h4
		goto dx
	}
	eW = cs
dy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ct = eW - 4
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	if eX&3 == 1 {
		eW = ct
		goto dy
	}
	h5 = ct + 4
	if uint32(h5) <= uint32(bb) {
		ba = bb
		cs = h5
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = eX
	h6 = eX & -4
	nL = *(*int32)(unsafe.Add(a, uint32(h6)+4))
	eY = h4 >> 2
	if 524288 <= uint32(eY) {
		goto dz
	}
	h7 = eY
dA:
	*(*int32)(unsafe.Add(a, uint32(h6)+4)) = nL&-1073740801 + h7<<10
	if uint32(cr+eU<<(uint(h0)%32)) < uint32(ct) {
		ba = eV + 8
		cs = ct
		goto ac
	}
	goto dw
dz:
	h7 = eY&524287 | 524288
	goto dA
ar:
	bd = *(*int32)(unsafe.Add(a, uint32(bc)+12))
	if bd == 0 {
		goto h
	}
	nP = int32(*(*uint8)(unsafe.Add(a, uint32(bd))))
	if nP == 1 {
		goto h
	}
	ib = *(*int32)(unsafe.Add(a, uint32(bc)))
	nQ = int32(*(*uint8)(unsafe.Add(a, uint32(ib)+24)))
	if nQ == 149 {
		goto dB
	}
	id = ib
dC:
	nR = *(*int32)(unsafe.Add(a, uint32(bd)+68))
	ie = base.I32_div_s(id-nR, int32(28))
	ig = 0
	eZ = ig
	e0 = ig
dD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nS = *(*int32)(unsafe.Add(a, uint32(bd)+88))
	if uint32(nS) <= uint32(eZ) {
		goto h
	}
	nT = *(*int32)(unsafe.Add(a, uint32(bd)+96))
	e1 = nT + e0
	nU = *(*int32)(unsafe.Add(a, uint32(e1+4)))
	if uint32(ie) < uint32(nU) {
		goto h
	}
	nV = *(*int32)(unsafe.Add(a, uint32(e1+8)))
	if uint32(nV) <= uint32(ie) {
		goto i
	}
	ih = *(*int32)(unsafe.Add(a, uint32(e1)))
	if ih&6 != 0 {
		goto i
	}
	ii = bc + ih&-8
	nW = int32(*(*uint8)(unsafe.Add(a, uint32(ii)+9)))
	if nW&2 == 0 {
		goto i
	}
	cu = *(*int32)(unsafe.Add(a, uint32(ii)))
	ij = *(*int32)(unsafe.Add(a, uint32(cu)+4))
	if ij == 26 {
		goto dE
	}
	il = cu
	im = ij
dF:
	if im&-1008 != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn4630(m, il)
	a = m.M
	b = m.StepsLeft
	nZ = m.ExcPending
	if nZ != 0 {
		goto a
	}
i:
	eZ = eZ + 1
	e0 = e0 + 12
	goto dD
h:
	ia = bc + 32
	goto aq
dB:
	ic = *(*int32)(unsafe.Add(a, _consts[8]))
	if ic == 0 {
		goto h
	}
	id = ic
	goto dC
dE:
	nX = int32(*(*uint8)(unsafe.Add(a, uint32(cu)+17)))
	if nX&2 == 0 {
		goto i
	}
	ik = *(*int32)(unsafe.Add(a, uint32(cu)+8))
	nY = *(*int32)(unsafe.Add(a, uint32(ik)+4))
	il = ik
	im = nY
	goto dF
as:
	*(*int32)(unsafe.Add(a, _consts[23])) = io
	goto at
}
func Fn4804(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var cE, fH, c, cF, fI, y, az, q, u, z, J, cG, aA, cH, cI, aB int32
	var v, fJ, d, fK, cJ, fL, cK, cL, fM, cM, fN, fO, fP, K, fQ, fR int32
	var fS, fT, fU, Z, fV, fW, e, fX, i, L, fY, cN, fZ, cO, f0, cP int32
	var f1, aC, f2, f3, aD, f4, f5, cQ, aE, f6, f7, f8, f9, ga, gb, gc int32
	var l, gd, ge, gf, gg, gh, k, gi, gj, gk, gl, gm, gn, gp, gq, gr int32
	var gs, gt, gu, gv, gw, gx, gy, gz, aF, aG, cR, cS, cT, aH, cU, cV int32
	var gA, cW, aI, aJ, gB, cX, gC, aK, aL, cY, cZ, c0, aM, c1, c2, gD int32
	var c3, gE, gF, c4, aN, N, gG, aO, c5, c6, gH, gI, c7, gJ, gK, c8 int32
	var gL, gM, gN, A, gO, gP, gQ, gR, gS, B, gT, gU, gV, gW, gX, gY int32
	var aP, aa, gZ, g0, g1, g2, g3, g4, g5, c9, g6, g7, da, g8, g9, ha int32
	var hb, hc, ab, ac, db, dc, dd, de, df, hd, n, ad, j, he, dg, aQ int32
	var hf, C, hg, dh, di, dj, aR, aS, aT, aU, hh, hi, dk, dl, aV, hj int32
	var aW, aX, dm, dn, do, aY, dp, dq, dr, ds, dt, aZ, a0, a1, a2, hk int32
	var hl, du, dv, a3, hm, a4, dw, dx, a5, a6, a7, a8, hn, ho, dy, dz int32
	var a9, hp, ba, dA, dB, bb, bc, bd, be, hq, hr, dC, dD, bf, hs, ht int32
	var dE, dF, dG, bg, bh, bi, bj, hu, hv, dH, dI, bk, hw, hx, ae, af int32
	var dJ, hy, dK, hz, hA, dL, dM, hB, bl, hC, hD, hE, hF, dN, hG, hH int32
	var hI, hJ, hK, hL, hM, hN, hO, dO, bm, bn, bo, hP, hQ, dP, hR, hS int32
	var hT, hU, dQ, bp, hV, hW, hX, hY, bq, hZ, h0, h1, h2, br, bs, h3 int32
	var ag, w, h4, h5, bt, h6, bu, h7, dR, bv, bw, bx, dS, dT, dU, by int32
	var dV, bz, h8, h9, ia, dW, ib, ic, dX, id, dY, bA, ie, ig, ih, ii int32
	var ij, ik, h, dZ, bB, il, im, in, d0, d1, d2, d3, d4, d5, io, ip int32
	var iq, ir, is, it, iu, iv, iw, ix, iy, iz, d6, iA, d7, bC, bD, d8 int32
	var d9, ea, bE, eb, ec, ed, ah, bF, g, r, iB, iC, iD, bG, ee, O int32
	var iE, D, iF, iG, ef, iH, eg, iI, iJ, iK, x, eh, ai, aj, bH, E int32
	var bI, bJ, ak, F, bK, bL, s, al, am, G, t, iL, f, iM, an, iN int32
	var iO, iP, ei, iQ, iR, bM, ao, iS, ej, bN, bO, bP, ek, el, em, bQ int32
	var en, bR, bS, bT, eo, ep, eq, bU, er, es, iT, et, eu, ap, bV, ev int32
	var iU, iV, iW, iX, ew, ex, iY, iZ, aq, P, i0, i1, o, bW, bX, Q int32
	var i2, i3, bY, ey, ez, i4, bZ, i5, i6, i7, eA, R, eB, i8, b0, H int32
	var i9, ja, eC, jb, eD, jc, eE, jd, je, b1, jf, I, jg, jh, ji, jj int32
	var jk, eF, jl, eG, jm, jn, jo, ar, eH, as, jp, eI, eJ, jq, eK, eL int32
	var eM, b2, p, eN, jr, eO, js, eP, jt, ju, eQ, eR, jv, jw, b3, b4 int32
	var jx, eS, b5, eT, at, au, jy, eU, jz, jA, eV, b6, eW, b7, eX, jB int32
	var jC, b8, jD, jE, av, b9, ca, eY, S, cb, cc, jF, jG, eZ, jH, e0 int32
	var cd, ce, jI, cf, cg, jJ, aw, e1, jK, jL, jM, T, jN, jO, jP, e2 int32
	var jQ, jR, jS, e3, jT, jU, e4, e5, jV, jW, jX, jY, jZ, j0, j1, j2 int32
	var j3, j4, j5, j6, j7, j8, j9, ka, kb, kc, kd, ke, kf, kg, ch, U int32
	var kh, ki, ci, kj, kk, e6, V, kl, km, kn, ko, kp, kq, kr, ks, kt int32
	var e7, ku, e8, kv, e9, kw, kx, ky, kz, kA, cj, kB, kC, fa, kD, fb int32
	var kE, fc, kF, fd, kG, fe, ff, ck, cl, cm, cn, kH, kI, fg, fh, co int32
	var fi, kJ, kK, kL, kM, kN, kO, kP, fj, cp, cq, cr, kQ, kR, kS, cs int32
	var fk, ax, kT, ay, W, ct, fl, fm, cu, cv, kU, cw, cx, kV, cy, cz int32
	var cA, fn, fo, fp, cB, fq, cC, kW, fr, kX, kY, fs, kZ, k0, k1, k2 int32
	var k3, k4, k5, k6, k7, ft, k8, X, fu, cD, k9, la, fv, lb, lc, ld int32
	var le, Y, lf, fw, lg, fx, lh, fy, li, lj, lk, ll, lm, ln, lo, lp int32
	var lq, lr, ls, lt, lu, lv, lw, lx, ly, lz, lA, lB, lC, lD, lE, lF int32
	var lG, fz, lH, lI, lJ, fA, lK, lL, fB, lM, lN, lO int32
	var lP, lQ, fC, fD, lR, lS, fE, fF, fG, lT int64
	_, _, _, _, _, _, _ = im, iy, iX, jv, jV, lu, lD
	cE = 0
	fH = m.G0
	c = fH - 608
	m.G0 = c
	cF = *(*int32)(unsafe.Add(a, _consts[43]))
	fI = *(*int32)(unsafe.Add(a, _consts[44]))
	y = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	az = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	q = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	u = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	z = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	J = *(*int32)(unsafe.Add(a, _consts[45]))
	cG = *(*int32)(unsafe.Add(a, uint32(J)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(J)))
	if 160 <= uint32(cG-aA) {
		goto ac
	}
	cH = 176
	cI = cG - J
	if uint32(cI) <= uint32(cH) {
		goto ad
	}
	aB = cI
ae:
	m.StepsLeft = b - 1
	v = Fn4978(m, aB)
	a = m.M
	b = m.StepsLeft
	fJ = m.ExcPending
	if fJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = J
	*(*int32)(unsafe.Add(a, _consts[45])) = v
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = v + aB
	*(*int32)(unsafe.Add(a, uint32(v))) = v + 176
	d = v + 16
af:
	m.StepsLeft = b - 1
	Fn151(m, d, 2)
	a = m.M
	b = m.StepsLeft
	fK = m.ExcPending
	if fK != 0 {
		goto a
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fL = int32(*(*uint8)(unsafe.Add(a, _consts[46])))
	if fL&128 != 0 {
		goto ag
	}
	cL = cJ
ah:
	fM = *(*int32)(unsafe.Add(a, uint32(cF)+4))
	cM = cL | fM&-2147483648
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = cM
	fN = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = fN | cM
	fO = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = fO
	fP = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+112)) = fP
	K = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if K != 0 {
		goto ai
	}
aj:
	fS = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	switch fS - 69 {
	case 0, 3:
		goto ak
	default:
	}
al:
	if y == 73 {
		goto am
	}
	if y == 70 {
		goto an
	}
	gD = int32(*(*uint8)(unsafe.Add(a, uint32(d)+6)))
	if gD&64 != 0 {
		goto ao
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	m.StepsLeft = b - 1
	gJ = Fn4805(m, c7)
	a = m.M
	b = m.StepsLeft
	gK = m.ExcPending
	if gK != 0 {
		goto a
	}
	n = c7
	ad = gJ
ap:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ad
	m.StepsLeft = b - 1
	j = Fn4729(m, ad, 0)
	a = m.M
	b = m.StepsLeft
	he = m.ExcPending
	if he != 0 {
		goto a
	}
	dg = *(*int32)(unsafe.Add(a, _consts[47]))
	if dg == 0 {
		goto q
	}
	m.StepsLeft = b - 1
	aQ = Fn4502(m, dg, n)
	a = m.M
	b = m.StepsLeft
	hf = m.ExcPending
	if hf != 0 {
		goto a
	}
	if aQ == 0 {
		goto q
	}
	C = *(*int32)(unsafe.Add(a, uint32(aQ)+12))
	hg = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if C != hg {
		goto r
	}
	dh = 16
	di = j + dh
	dj = aQ + dh
	if di == dj {
		goto aq
	}
	aR = di
	aS = dj
	aT = C
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aT == 0 {
		goto as
	}
	aU = 1
	hh = int32(*(*uint8)(unsafe.Add(a, uint32(aS))))
	hi = int32(*(*uint8)(unsafe.Add(a, uint32(aR))))
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(hi)+uint32(_consts[48]))))
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(hh)+uint32(_consts[48]))))
	if dk == dl {
		aR = aR + aU
		aS = aS + aU
		aT = aT - aU
		goto ar
	}
	aV = dk - dl
s:
	if aV != 0 {
		goto r
	}
q:
	hj = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if hj == 10 {
		goto at
	}
au:
	dr = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if dr == 8 {
		goto av
	}
	a4 = dr
aw:
	if a4 == 3 {
		goto ax
	}
	ba = a4
ay:
	if ba != 2 {
		dE = ba
		goto az
	}
	dA = n + 16
	dB = 8445122
	if dA == dB {
		goto aA
	}
	bb = dA
	bc = dB
	bd = 2
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bd == 0 {
		goto aC
	}
	be = 1
	hq = int32(*(*uint8)(unsafe.Add(a, uint32(bc))))
	hr = int32(*(*uint8)(unsafe.Add(a, uint32(bb))))
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(hr)+uint32(_consts[48]))))
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(hq)+uint32(_consts[48]))))
	if dC == dD {
		bb = bb + be
		bc = bc + be
		bd = bd - be
		goto aB
	}
	bf = dC - dD
t:
	if bf != 0 {
		goto aD
	}
u:
	*(*int32)(unsafe.Add(a, uint32(c)+384)) = n
	m.StepsLeft = b - 1
	Fn4464(m, 8192, 8668565, c+384)
	a = m.M
	b = m.StepsLeft
	hs = m.ExcPending
	if hs != 0 {
		goto a
	}
aD:
	ht = *(*int32)(unsafe.Add(a, uint32(n)+12))
	dE = ht
az:
	if dE != 6 {
		goto v
	}
	dF = n + 16
	dG = 8409672
	if dF == dG {
		goto aE
	}
	bg = dF
	bh = dG
	bi = 6
aF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bi == 0 {
		goto aG
	}
	bj = 1
	hu = int32(*(*uint8)(unsafe.Add(a, uint32(bh))))
	hv = int32(*(*uint8)(unsafe.Add(a, uint32(bg))))
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(hv)+uint32(_consts[48]))))
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(hu)+uint32(_consts[48]))))
	if dH == dI {
		bg = bg + bj
		bh = bh + bj
		bi = bi - bj
		goto aF
	}
	bk = dH - dI
w:
	if bk != 0 {
		goto v
	}
	m.StepsLeft = b - 1
	Fn4464(m, 64, 8452842, 0)
	a = m.M
	b = m.StepsLeft
	hw = m.ExcPending
	if hw != 0 {
		goto a
	}
v:
	m.StepsLeft = b - 1
	Fn4806(m, j, 2)
	a = m.M
	b = m.StepsLeft
	hx = m.ExcPending
	if hx != 0 {
		goto a
	}
	if l2 != 1 {
		goto x
	}
	ae = *(*int32)(unsafe.Add(a, _consts[43]))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+120))
	dJ = af + 1
	*(*int32)(unsafe.Add(a, uint32(ae)+120)) = dJ
	hy = *(*int32)(unsafe.Add(a, uint32(ae)+128))
	m.StepsLeft = b - 1
	dK = Fn4979(m, hy, dJ<<2)
	a = m.M
	b = m.StepsLeft
	hz = m.ExcPending
	if hz != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(ae)+128)) = dK
	*(*int32)(unsafe.Add(a, uint32(dK+af<<2))) = d
	hA = int32(*(*uint8)(unsafe.Add(a, uint32(d)+6)))
	if hA&64 != 0 {
		goto aH
	}
	m.StepsLeft = b - 1
	bl = Fn4777(m)
	a = m.M
	b = m.StepsLeft
	hC = m.ExcPending
	if hC != 0 {
		goto a
	}
	hD = 397
	*(*uint16)(unsafe.Add(a, uint32(bl)+24)) = uint16(hD)
	hE = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if hE&64 != 0 {
		goto aI
	}
	hF = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = hF + 1
	dN = 262
aJ:
	*(*int32)(unsafe.Add(a, uint32(c)+496)) = dN
	*(*int32)(unsafe.Add(a, uint32(c)+488)) = j
	m.StepsLeft = b - 1
	hG = Fn4778(m, c+488)
	a = m.M
	b = m.StepsLeft
	hH = m.ExcPending
	if hH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(bl)+4)) = hG
	*(*int32)(unsafe.Add(a, uint32(bl)+8)) = af
x:
	hI = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	if hI == 72 {
		goto aK
	}
	if u == 0 {
		h = j
		goto c
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if hZ == 0 {
		h = j
		goto c
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(d)+76))
	if h0 == 0 {
		goto aL
	}
aM:
	br = 0
	bs = u + 12
aN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if uint32(h3) <= uint32(br) {
		h = j
		goto c
	}
	ag = *(*int32)(unsafe.Add(a, uint32(bs)))
	m.StepsLeft = b - 1
	w = Fn4751(m, ag+8)
	a = m.M
	b = m.StepsLeft
	h4 = m.ExcPending
	if h4 != 0 {
		goto a
	}
	h5 = *(*int32)(unsafe.Add(a, _consts[4]))
	bt = *(*int32)(unsafe.Add(a, uint32(h5)+88))
	if w == bt {
		goto y
	}
	h6 = int32(*(*uint16)(unsafe.Add(a, uint32(ag)+2)))
	bu = *(*int32)(unsafe.Add(a, uint32(w)+12))
	h7 = *(*int32)(unsafe.Add(a, uint32(bt)+12))
	if bu == h7 {
		goto aO
	}
aP:
	m.StepsLeft = b - 1
	h8 = Fn4769(m, w)
	a = m.M
	b = m.StepsLeft
	h9 = m.ExcPending
	if h9 != 0 {
		goto a
	}
	if h8 != 0 {
		goto aQ
	}
	ia = *(*int32)(unsafe.Add(a, uint32(d)+76))
	m.StepsLeft = b - 1
	dW = Fn4536(m, ia, w, 12715888)
	a = m.M
	b = m.StepsLeft
	ib = m.ExcPending
	if ib != 0 {
		goto a
	}
	if dW == 0 {
		goto aR
	}
	ic = int32(*(*uint16)(unsafe.Add(a, uint32(ag))))
	if ic&65534 == 64 {
		goto aS
	}
	dX = 4
aT:
	id = *(*int32)(unsafe.Add(a, uint32(ag+dX)))
	*(*int32)(unsafe.Add(a, _consts[49])) = id
	dY = 0
	m.StepsLeft = b - 1
	bA = Fn4776(m, dY, 182, l0, dY)
	a = m.M
	b = m.StepsLeft
	ie = m.ExcPending
	if ie != 0 {
		goto a
	}
	ig = 8
	*(*uint8)(unsafe.Add(a, uint32(bA)+26)) = uint8(ig)
	m.StepsLeft = b - 1
	ih = Fn4819(m, w)
	a = m.M
	b = m.StepsLeft
	ii = m.ExcPending
	if ii != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(bA)+8)) = ih
	ij = *(*int32)(unsafe.Add(a, uint32(d)+76))
	ik = *(*int32)(unsafe.Add(a, uint32(ij)+16))
	*(*int32)(unsafe.Add(a, uint32(bA)+16)) = dW - ik | h6
	br = br + 1
	bs = bs + 4
	goto aN
ac:
	*(*int32)(unsafe.Add(a, uint32(J))) = aA + 160
	d = aA
	goto af
ad:
	aB = cH
	goto ae
a:
	m.StepsLeft = b
	return 0
ag:
	cK = cJ | 1024
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = cK
	cL = cK
	goto ah
ai:
	fQ = int32(*(*uint8)(unsafe.Add(a, uint32(K)+4)))
	if fQ&64 == 0 {
		goto aU
	}
aV:
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = K
	goto aj
aU:
	fR = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(K))) = fR + 1
	goto aV
ak:
	fT = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = fT | 4194304
	goto al
z:
	kB = int32(*(*uint8)(unsafe.Add(a, uint32(cj)+7)))
	if kB&1 != 0 {
		goto aW
	}
aX:
	kO = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	if kO == 72 {
		goto aY
	}
	if u == 0 {
		X = q
		goto e
	}
	fk = *(*int32)(unsafe.Add(a, _consts[43]))
	ax = 0
aZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kT = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if uint32(kT) <= uint32(ax) {
		goto A
	}
	ay = *(*int32)(unsafe.Add(a, uint32(u+12+ax<<2)))
	W = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+592)) = 1
	ct = 0
	fl = *(*int32)(unsafe.Add(a, uint32(fk)+60))
	if ct < fl {
		goto a0
	}
	fm = ct
a1:
	cu = fm
	cv = ct
a2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cu != 0 {
		goto a3
	}
	kW = int32(*(*uint16)(unsafe.Add(a, uint32(ay))))
	if kW&65534 == 64 {
		goto a4
	}
	fr = 4
a5:
	kX = *(*int32)(unsafe.Add(a, uint32(ay+fr)))
	*(*int32)(unsafe.Add(a, _consts[49])) = kX
	kY = int32(*(*uint16)(unsafe.Add(a, uint32(ay)+2)))
	if kY != 0 {
		goto a6
	}
	fs = 4
a7:
	m.StepsLeft = b - 1
	Fn4818(m, W, c+584, fs)
	a = m.M
	b = m.StepsLeft
	kZ = m.ExcPending
	if kZ != 0 {
		goto a
	}
	ax = ax + 1
	goto aZ
r:
	*(*int32)(unsafe.Add(a, uint32(c)+400)) = ad
	m.StepsLeft = b - 1
	Fn4466(m, 64, 8688427, c+400)
	a = m.M
	b = m.StepsLeft
	kA = m.ExcPending
	if kA != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a8:
	m.StepsLeft = b - 1
	Fn4466(m, 64, 8601740, 0)
	a = m.M
	b = m.StepsLeft
	kz = m.ExcPending
	if kz != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	m.StepsLeft = b - 1
	Fn4466(m, 64, 8558697, 0)
	a = m.M
	b = m.StepsLeft
	ky = m.ExcPending
	if ky != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aQ:
	m.StepsLeft = b - 1
	Fn4466(m, 64, 8558734, 0)
	a = m.M
	b = m.StepsLeft
	kx = m.ExcPending
	if kx != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aR:
	*(*int32)(unsafe.Add(a, uint32(c)+368)) = w
	m.StepsLeft = b - 1
	Fn4466(m, 64, 8568024, c+368)
	a = m.M
	b = m.StepsLeft
	kw = m.ExcPending
	if kw != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int32)(unsafe.Add(a, _consts[43])) = d
	dZ = c + 488
	bB = 0
	il = 12715548
	base.MemoryCopy(m, dZ, il, int32(56))
	*(*uint8)(unsafe.Add(a, _consts[50])) = uint8(bB)
	*(*int64)(unsafe.Add(a, _consts[51])) = -1
	*(*int64)(unsafe.Add(a, _consts[52])) = -4294967296
	*(*int64)(unsafe.Add(a, _consts[53])) = 64
	*(*uint16)(unsafe.Add(a, _consts[54])) = uint16(bB)
	fC = 0
	*(*int64)(unsafe.Add(a, _consts[55])) = fC
	*(*int64)(unsafe.Add(a, _consts[56])) = fC
	*(*int32)(unsafe.Add(a, _consts[57])) = -1
	im = 12715552
	in = *(*int32)(unsafe.Add(a, _consts[58]))
	*(*int32)(unsafe.Add(a, _consts[58])) = d
	if in != 0 {
		goto a9
	}
	d0 = bB
ba:
	*(*int32)(unsafe.Add(a, _consts[59])) = d0
	*(*int32)(unsafe.Add(a, _consts[57])) = l4
	*(*int32)(unsafe.Add(a, _consts[60])) = l3
	d1 = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	if d1 == 0 {
		goto B
	}
	d2 = d + 32
	d3 = 4
	if y == 73 {
		goto bb
	}
	d4 = 2
bc:
	if y == 70 {
		goto bd
	}
	d5 = d4
be:
	m.StepsLeft = b - 1
	Fn4808(m, d2, d1, 0, d5, 0)
	a = m.M
	b = m.StepsLeft
	io = m.ExcPending
	if io != 0 {
		goto a
	}
	ip = *(*int32)(unsafe.Add(a, uint32(d)+32))
	m.StepsLeft = b - 1
	iq = Fn244(m, ip, 8565273, 8, 0)
	a = m.M
	b = m.StepsLeft
	if iq != 0 {
		goto bf
	}
bg:
	is = *(*int32)(unsafe.Add(a, uint32(d2)))
	m.StepsLeft = b - 1
	it = Fn244(m, is, 8587030, 10, 0)
	a = m.M
	b = m.StepsLeft
	if it == 0 {
		goto B
	}
	iu = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = iu | 2048
B:
	iv = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	if iv == 68 {
		goto bh
	}
bi:
	if l2 == 0 {
		goto bj
	}
bk:
	ix = 62
	*(*uint8)(unsafe.Add(a, uint32(c)+584)) = uint8(ix)
	m.StepsLeft = b - 1
	iy = Fn415(m, 12715448, c+584)
	a = m.M
	b = m.StepsLeft
	iz = m.ExcPending
	if iz != 0 {
		goto a
	}
	d6 = 0
	if y != 70 {
		ah = d6
		goto C
	}
	iA = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if iA != 10 {
		ah = d6
		goto C
	}
	d7 = 0
	bC = h + 16
	bD = 8524836
	d8 = 10
bl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(bC))))
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(bD))))
	if d9 == ea {
		goto bm
	}
	ec = d9 - ea
bn:
	if ec != 0 {
		goto bo
	}
	ed = 6
bp:
	ah = ed
C:
	bF = *(*int32)(unsafe.Add(a, uint32(z)+8))
	g = *(*int32)(unsafe.Add(a, _consts[43]))
	if ah|az != 0 {
		goto bq
	}
	if bF == 0 {
		cj = g
		goto z
	}
	m.StepsLeft = b - 1
	iJ = Fn4981(m, 20, bF, 0)
	a = m.M
	b = m.StepsLeft
	iK = m.ExcPending
	if iK != 0 {
		goto a
	}
	x = iJ
f:
	eh = *(*int32)(unsafe.Add(a, uint32(z)+8))
	ai = z + 12
	aj = 0
	bH = ai
	E = -1
br:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aj == eh {
		goto bs
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(bH)))
	ku = int32(*(*uint16)(unsafe.Add(a, uint32(e7)+2)))
	if int32(uint32(ku&16)>>4) != 0 {
		goto bt
	}
	e8 = aj
bu:
	kv = *(*int32)(unsafe.Add(a, uint32(e7)+16))
	if kv != 0 {
		goto bv
	}
	e9 = e8
bw:
	aj = aj + 1
	bH = bH + 4
	E = e9
	goto br
am:
	fU = *(*int32)(unsafe.Add(a, _consts[44]))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = fU
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	fV = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+4)))
	if fV&64 == 0 {
		goto bx
	}
by:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = Z
	h = cE
	goto c
bx:
	fW = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = fW + 1
	goto by
D:
	*(*int32)(unsafe.Add(a, uint32(c+432))) = gE
	*(*int32)(unsafe.Add(a, uint32(c)+428)) = dd
	*(*int32)(unsafe.Add(a, uint32(c)+424)) = dc
	*(*int32)(unsafe.Add(a, uint32(c)+420)) = db
	*(*int32)(unsafe.Add(a, uint32(c)+416)) = de
	m.StepsLeft = b - 1
	df = Fn4447(m, 0, 8388670, c+416)
	a = m.M
	b = m.StepsLeft
	hd = m.ExcPending
	if hd != 0 {
		goto a
	}
	n = df
	ad = df
	goto ap
h:
	db = c3
	dc = ab
	dd = ac
	de = c3
	goto D
E:
	ab = gF
	ac = c4
	goto h
bz:
	hb = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+244)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+240)) = hb
	m.StepsLeft = b - 1
	Fn4466(m, 64, 8701407, c+240)
	a = m.M
	b = m.StepsLeft
	hc = m.ExcPending
	if hc != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bA:
	g9 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+228)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+224)) = g9
	m.StepsLeft = b - 1
	Fn4466(m, 64, 8396489, c+224)
	a = m.M
	b = m.StepsLeft
	ha = m.ExcPending
	if ha != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bB:
	g7 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+264)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+260)) = g7
	if aD != 0 {
		goto bC
	}
	da = 8427015
bD:
	*(*int32)(unsafe.Add(a, uint32(c)+256)) = da
	m.StepsLeft = b - 1
	Fn4466(m, 64, 8396538, c+256)
	a = m.M
	b = m.StepsLeft
	g8 = m.ExcPending
	if g8 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bE:
	g5 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+280)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+276)) = g5
	if aD != 0 {
		goto bF
	}
	c9 = 8427015
bG:
	*(*int32)(unsafe.Add(a, uint32(c)+272)) = c9
	m.StepsLeft = b - 1
	Fn4466(m, 64, 8540074, c+272)
	a = m.M
	b = m.StepsLeft
	g6 = m.ExcPending
	if g6 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bH:
	g3 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+308)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+304)) = g3
	m.StepsLeft = b - 1
	Fn4466(m, 64, 8513032, c+304)
	a = m.M
	b = m.StepsLeft
	g4 = m.ExcPending
	if g4 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bI:
	g1 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+292)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+288)) = g1
	m.StepsLeft = b - 1
	Fn4466(m, 64, 8606130, c+288)
	a = m.M
	b = m.StepsLeft
	g2 = m.ExcPending
	if g2 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bJ:
	aP = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if aP&2 != 0 {
		goto bK
	}
	if aP&1 != 0 {
		goto bL
	}
	if aP&268435456 != 0 {
		goto bM
	}
	aa = 8437543
m:
	gZ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+344)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+340)) = gZ
	*(*int32)(unsafe.Add(a, uint32(c)+336)) = aa
	m.StepsLeft = b - 1
	Fn4466(m, 64, 8426765, c+336)
	a = m.M
	b = m.StepsLeft
	g0 = m.ExcPending
	if g0 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bN:
	*(*int32)(unsafe.Add(a, uint32(c)+352)) = i
	m.StepsLeft = b - 1
	Fn4466(m, 64, 8426807, c+352)
	a = m.M
	b = m.StepsLeft
	gY = m.ExcPending
	if gY != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bO:
	c8 = cW + 1
	*(*int32)(unsafe.Add(a, uint32(e)+272)) = c8
	gL = *(*int32)(unsafe.Add(a, uint32(e)+288))
	m.StepsLeft = b - 1
	gM = Fn4979(m, gL, c8<<3)
	a = m.M
	b = m.StepsLeft
	gN = m.ExcPending
	if gN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+288)) = gM
	m.StepsLeft = b - 1
	A = Fn4954(m)
	a = m.M
	b = m.StepsLeft
	gO = m.ExcPending
	if gO != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = 42949672960
	*(*int64)(unsafe.Add(a, uint32(A))) = 94489280513
	gP = 0
	*(*uint8)(unsafe.Add(a, uint32(A)+26)) = uint8(gP)
	lP = *(*int64)(unsafe.Add(a, _consts[61]))
	*(*int64)(unsafe.Add(a, uint32(A)+16)) = lP
	gQ = int32(*(*uint16)(unsafe.Add(a, _consts[62])))
	*(*uint16)(unsafe.Add(a, uint32(A)+24)) = uint16(gQ)
	gR = *(*int32)(unsafe.Add(a, uint32(e)+288))
	gS = *(*int32)(unsafe.Add(a, uint32(e)+272))
	*(*int32)(unsafe.Add(a, uint32(gR+gS<<3-8))) = A
	m.StepsLeft = b - 1
	B = Fn4954(m)
	a = m.M
	b = m.StepsLeft
	gT = m.ExcPending
	if gT != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = 42949672960
	*(*int64)(unsafe.Add(a, uint32(B))) = 94489280513
	gU = 0
	*(*uint8)(unsafe.Add(a, uint32(B)+26)) = uint8(gU)
	lQ = *(*int64)(unsafe.Add(a, _consts[63]))
	*(*int64)(unsafe.Add(a, uint32(B)+16)) = lQ
	gV = int32(*(*uint16)(unsafe.Add(a, _consts[64])))
	*(*uint16)(unsafe.Add(a, uint32(B)+24)) = uint16(gV)
	gW = *(*int32)(unsafe.Add(a, uint32(e)+288))
	gX = *(*int32)(unsafe.Add(a, uint32(e)+272))
	*(*int32)(unsafe.Add(a, uint32(gW+gX<<3-4))) = B
	h = l
	goto c
an:
	e = *(*int32)(unsafe.Add(a, _consts[44]))
	fX = *(*int32)(unsafe.Add(a, uint32(e)+16))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	L = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if L&128 != 0 {
		goto bP
	}
bQ:
	cN = 36
	if L&cN != cN {
		goto F
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if fZ == 11 {
		goto bR
	}
	cP = 1
bS:
	if cP == 0 {
		goto F
	}
	m.StepsLeft = b - 1
	Fn4464(m, 128, 8448783, 0)
	a = m.M
	b = m.StepsLeft
	f1 = m.ExcPending
	if f1 != 0 {
		goto a
	}
F:
	if L&64 == 0 {
		goto G
	}
	aC = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if aC&66 != 0 {
		goto G
	}
	if aC&4 != 0 {
		goto bN
	}
	if aC&268435457 != 0 {
		goto bJ
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+324)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+320)) = f2
	m.StepsLeft = b - 1
	Fn4466(m, 64, 8426905, c+320)
	a = m.M
	b = m.StepsLeft
	f3 = m.ExcPending
	if f3 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bP:
	m.StepsLeft = b - 1
	Fn4464(m, 64, 8472339, 0)
	a = m.M
	b = m.StepsLeft
	fY = m.ExcPending
	if fY != 0 {
		goto a
	}
	goto bQ
bR:
	cO = 11
	m.StepsLeft = b - 1
	f0 = Fn4695(m, i+16, cO, 8424016, cO)
	a = m.M
	b = m.StepsLeft
	cP = f0
	goto bS
G:
	aD = fX & 1
	if aD == 0 {
		goto bT
	}
	if L&1 == 0 {
		goto bI
	}
	if L&32 != 0 {
		goto bH
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cQ = f5 | 64
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = cQ
	aE = cQ
bU:
	if aE&64 != 0 {
		goto bV
	}
	if q == 0 {
		goto bA
	}
bW:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = e
	f8 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if f8&64 == 0 {
		goto bX
	}
bY:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = i
	m.StepsLeft = b - 1
	ga = Fn4729(m, i, 0)
	a = m.M
	b = m.StepsLeft
	gb = m.ExcPending
	if gb != 0 {
		goto a
	}
	gc = *(*int32)(unsafe.Add(a, _consts[65]))
	m.StepsLeft = b - 1
	l = m.T0[gc].(func(*base.Module, int32) int32)(m, ga)
	a = m.M
	b = m.StepsLeft
	gd = m.ExcPending
	if gd != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+496)) = 13
	*(*int32)(unsafe.Add(a, uint32(c)+488)) = d
	m.StepsLeft = b - 1
	ge = Fn4536(m, e+44, l, c+488)
	a = m.M
	b = m.StepsLeft
	gf = m.ExcPending
	if gf != 0 {
		goto a
	}
	if ge == 0 {
		goto bz
	}
	gg = int32(*(*uint8)(unsafe.Add(a, uint32(l)+16)))
	if gg != 95 {
		goto b
	}
	gh = int32(*(*uint8)(unsafe.Add(a, uint32(l)+17)))
	if gh != 95 {
		goto b
	}
	k = l + 16
	gi = *(*int32)(unsafe.Add(a, uint32(l)+12))
	switch gi - 5 {
	case 0:
		goto bZ
	case 1:
		goto b0
	case 2:
		goto b1
	default:
	case 5:
		goto b2
	case 6:
		goto b3
	case 7:
		goto b4
	case 8:
		goto b5
	}
b:
	gz = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if gz != 10 {
		h = l
		goto c
	}
	aF = l + 16
	aG = 8524836
	cR = 10
b6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(aG))))
	if cS == cT {
		goto b7
	}
	cV = cS - cT
b8:
	if cV != 0 {
		h = l
		goto c
	}
	gA = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if gA&2 != 0 {
		h = l
		goto c
	}
	cW = *(*int32)(unsafe.Add(a, uint32(e)+272))
	aI = cW
	aJ = 4
b9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aI == 0 {
		goto bO
	}
	gB = *(*int32)(unsafe.Add(a, uint32(e)+288))
	cX = *(*int32)(unsafe.Add(a, uint32(gB+aJ)))
	gC = *(*int32)(unsafe.Add(a, uint32(cX)+12))
	if gC == 10 {
		goto ca
	}
cb:
	aI = aI - 1
	aJ = aJ + 8
	goto b9
bT:
	f4 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aE = f4
	goto bU
bV:
	if aE&4 != 0 {
		goto cc
	}
cd:
	if q != 0 {
		goto bB
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = f7 | 16
	goto bW
cc:
	f6 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if f6&2 == 0 {
		goto bE
	}
	goto cd
bX:
	f9 = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = f9 + 1
	goto bY
g:
	gy = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = gy | 1073741824
	goto b
b5:
	m.StepsLeft = b - 1
	gx = Fn10583(m, k, 8532467, 13)
	a = m.M
	b = m.StepsLeft
	if gx != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e)+236)) = d
	goto b
ce:
	m.StepsLeft = b - 1
	gv = Fn10583(m, k, 8482391, 11)
	a = m.M
	b = m.StepsLeft
	if gv == 0 {
		goto cf
	}
	m.StepsLeft = b - 1
	gw = Fn10583(m, k, 8532509, 11)
	a = m.M
	b = m.StepsLeft
	if gw != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e)+232)) = d
	goto b
cg:
	m.StepsLeft = b - 1
	gu = Fn10583(m, k, 8524836, 10)
	a = m.M
	b = m.StepsLeft
	if gu != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e)+224)) = d
	goto b
b4:
	m.StepsLeft = b - 1
	gt = Fn10583(m, k, 8605505, 12)
	a = m.M
	b = m.StepsLeft
	if gt != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e)+220)) = d
	goto b
ch:
	m.StepsLeft = b - 1
	gr = Fn10583(m, k, 8421979, 7)
	a = m.M
	b = m.StepsLeft
	if gr == 0 {
		goto ci
	}
	m.StepsLeft = b - 1
	gs = Fn10583(m, k, 8421802, 7)
	a = m.M
	b = m.StepsLeft
	if gs != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e)+212)) = d
	goto g
b0:
	m.StepsLeft = b - 1
	gq = Fn10583(m, k, 8510486, 6)
	a = m.M
	b = m.StepsLeft
	if gq != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e)+216)) = d
	goto b
bZ:
	m.StepsLeft = b - 1
	gn = Fn10583(m, k, 8423604, 5)
	a = m.M
	b = m.StepsLeft
	if gn == 0 {
		goto cj
	}
	m.StepsLeft = b - 1
	gp = Fn10583(m, k, 8422674, 5)
	a = m.M
	b = m.StepsLeft
	if gp != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e)+204)) = d
	goto g
b2:
	m.StepsLeft = b - 1
	gm = Fn10583(m, k, 8424028, 10)
	a = m.M
	b = m.StepsLeft
	if gm != 0 {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(e)+192)) = d
	goto b
b3:
	m.StepsLeft = b - 1
	gk = Fn10583(m, k, 8424016, 11)
	a = m.M
	b = m.StepsLeft
	if gk != 0 {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(e)+188)) = d
	gl = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = gl | 2097152
	goto b
b1:
	m.StepsLeft = b - 1
	gj = Fn10583(m, k, 8550133, 7)
	a = m.M
	b = m.StepsLeft
	if gj != 0 {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(e)+196)) = d
	goto b
cj:
	*(*int32)(unsafe.Add(a, uint32(e)+200)) = d
	goto g
ci:
	*(*int32)(unsafe.Add(a, uint32(e)+208)) = d
	goto g
cf:
	*(*int32)(unsafe.Add(a, uint32(e)+228)) = d
	goto g
b7:
	aH = 1
	cU = cR - aH
	if cU != 0 {
		aF = aF + aH
		aG = aG + aH
		cR = cU
		goto b6
	}
	cV = 0
	goto b8
ca:
	aK = cX + 16
	aL = 8558877
	cY = 10
ck:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(aK))))
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(aL))))
	if cZ == c0 {
		goto cl
	}
	c2 = cZ - c0
cm:
	if c2 == 0 {
		h = l
		goto c
	}
	goto cb
cl:
	aM = 1
	c1 = cY - aM
	if c1 != 0 {
		aK = aK + aM
		aL = aL + aM
		cY = c1
		goto ck
	}
	c2 = 0
	goto cm
ao:
	c3 = *(*int32)(unsafe.Add(a, _consts[66]))
	gE = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	gF = *(*int32)(unsafe.Add(a, uint32(d)+104))
	c4 = 8762000
	aN = *(*int32)(unsafe.Add(a, _consts[43]))
	if aN == 0 {
		goto E
	}
	N = *(*int32)(unsafe.Add(a, uint32(aN)+8))
	if N == 0 {
		goto E
	}
	gG = int32(*(*uint8)(unsafe.Add(a, uint32(aN)+6)))
	if gG&64 != 0 {
		ab = N
		ac = c4
		goto h
	}
	aO = 8701806
	c5 = *(*int32)(unsafe.Add(a, _consts[44]))
	if c5 == 0 {
		ab = N
		ac = aO
		goto h
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)+4))
	if c6 == 0 {
		ab = N
		ac = aO
		goto h
	}
	gH = *(*int32)(unsafe.Add(a, _consts[4]))
	gI = *(*int32)(unsafe.Add(a, uint32(gH)+28))
	db = gI
	dc = N
	dd = aO
	de = c6
	goto D
bK:
	aa = 8420919
	goto m
bL:
	aa = 8569804
	goto m
bM:
	aa = 8505365
	goto m
bF:
	c9 = 8569804
	goto bG
bC:
	da = 8569804
	goto bD
aq:
	aV = 0
	goto s
as:
	aV = base.B2i32(uint32(C) < uint32(C)) - base.B2i32(uint32(C) < uint32(C))
	goto s
at:
	aW = j + 16
	aX = 8597289
	dm = 10
cn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(aW))))
	do = int32(*(*uint8)(unsafe.Add(a, uint32(aX))))
	if dn == do {
		goto co
	}
	dq = dn - do
cp:
	if dq == 0 {
		goto a8
	}
	goto au
co:
	aY = 1
	dp = dm - aY
	if dp != 0 {
		aW = aW + aY
		aX = aX + aY
		dm = dp
		goto cn
	}
	dq = 0
	goto cp
av:
	ds = n + 16
	dt = 8394710
	if ds == dt {
		goto cq
	}
	aZ = ds
	a0 = dt
	a1 = 8
cr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if a1 == 0 {
		goto cs
	}
	a2 = 1
	hk = int32(*(*uint8)(unsafe.Add(a, uint32(a0))))
	hl = int32(*(*uint8)(unsafe.Add(a, uint32(aZ))))
	du = int32(*(*uint8)(unsafe.Add(a, uint32(hl)+uint32(_consts[48]))))
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(hk)+uint32(_consts[48]))))
	if du == dv {
		aZ = aZ + a2
		a0 = a0 + a2
		a1 = a1 - a2
		goto cr
	}
	a3 = du - dv
H:
	if a3 == 0 {
		goto u
	}
	hm = *(*int32)(unsafe.Add(a, uint32(n)+12))
	a4 = hm
	goto aw
cq:
	a3 = 0
	goto H
cs:
	a3 = 0
	goto H
ax:
	dw = n + 16
	dx = 8422981
	if dw == dx {
		goto ct
	}
	a5 = dw
	a6 = dx
	a7 = 3
cu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if a7 == 0 {
		goto cv
	}
	a8 = 1
	hn = int32(*(*uint8)(unsafe.Add(a, uint32(a6))))
	ho = int32(*(*uint8)(unsafe.Add(a, uint32(a5))))
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(ho)+uint32(_consts[48]))))
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(hn)+uint32(_consts[48]))))
	if dy == dz {
		a5 = a5 + a8
		a6 = a6 + a8
		a7 = a7 - a8
		goto cu
	}
	a9 = dy - dz
I:
	if a9 == 0 {
		goto u
	}
	hp = *(*int32)(unsafe.Add(a, uint32(n)+12))
	ba = hp
	goto ay
ct:
	a9 = 0
	goto I
cv:
	a9 = 0
	goto I
aA:
	bf = 0
	goto t
aC:
	bf = 0
	goto t
aE:
	bk = 0
	goto w
aG:
	bk = 0
	goto w
aH:
	dL = 0
	m.StepsLeft = b - 1
	dM = Fn4831(m, l0, 142, dL, dL)
	a = m.M
	b = m.StepsLeft
	hB = m.ExcPending
	if hB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(dM)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(dM)+8)) = af
	goto x
aI:
	dN = 6
	goto aJ
aK:
	m.StepsLeft = b - 1
	Fn4867(m, c+440, z, q)
	a = m.M
	b = m.StepsLeft
	hJ = m.ExcPending
	if hJ != 0 {
		goto a
	}
	hK = *(*int32)(unsafe.Add(a, uint32(c)+464))
	if hK == 0 {
		h = j
		goto c
	}
	hL = *(*int32)(unsafe.Add(a, uint32(d)+76))
	if hL == 0 {
		goto cw
	}
cx:
	hO = *(*int32)(unsafe.Add(a, uint32(c)+460))
	dO = *(*int32)(unsafe.Add(a, uint32(c)+456))
	bm = hO * 24
	bn = dO
	bo = dO + 20
cy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bm == 0 {
		h = j
		goto c
	}
	hP = int32(*(*uint8)(unsafe.Add(a, uint32(bn)+8)))
	if hP != 0 {
		goto cz
	}
cA:
	bq = 24
	bm = bm - bq
	bn = bn + bq
	bo = bo + bq
	goto cy
cw:
	m.StepsLeft = b - 1
	hM = Fn4505(m)
	a = m.M
	b = m.StepsLeft
	hN = m.ExcPending
	if hN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = hM
	goto cx
cz:
	hQ = *(*int32)(unsafe.Add(a, uint32(d)+76))
	dP = *(*int32)(unsafe.Add(a, uint32(bo)))
	m.StepsLeft = b - 1
	hR = Fn4536(m, hQ, dP, 12715888)
	a = m.M
	b = m.StepsLeft
	hS = m.ExcPending
	if hS != 0 {
		goto a
	}
	hT = *(*int32)(unsafe.Add(a, uint32(d)+76))
	hU = *(*int32)(unsafe.Add(a, uint32(hT)+16))
	dQ = 0
	m.StepsLeft = b - 1
	bp = Fn4776(m, dQ, 182, l0, dQ)
	a = m.M
	b = m.StepsLeft
	hV = m.ExcPending
	if hV != 0 {
		goto a
	}
	hW = 8
	*(*uint8)(unsafe.Add(a, uint32(bp)+26)) = uint8(hW)
	m.StepsLeft = b - 1
	hX = Fn4819(m, dP)
	a = m.M
	b = m.StepsLeft
	hY = m.ExcPending
	if hY != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(bp)+16)) = hR - hU | 2
	*(*int32)(unsafe.Add(a, uint32(bp)+8)) = hX
	goto cA
aL:
	m.StepsLeft = b - 1
	h1 = Fn4505(m)
	a = m.M
	b = m.StepsLeft
	h2 = m.ExcPending
	if h2 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = h1
	goto aM
aO:
	dR = 16
	bv = 0
	if bu == bv {
		bz = bv
		goto J
	}
	bw = w + dR
	bx = bt + dR
	dS = bu
cB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(bw))))
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(bx))))
	if dT == dU {
		goto cC
	}
	bz = dT - dU
J:
	if bz == 0 {
		goto y
	}
	goto aP
cC:
	by = 1
	dV = dS - by
	if dV != 0 {
		bw = bw + by
		bx = bx + by
		dS = dV
		goto cB
	}
	bz = bv
	goto J
aS:
	dX = 20
	goto aT
a9:
	d0 = dZ
	goto ba
bb:
	d4 = d3
	goto bc
bd:
	d5 = d3
	goto be
bf:
	ir = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = ir | 268435456
	goto bg
bh:
	*(*int32)(unsafe.Add(a, _consts[44])) = 0
	goto bi
bj:
	iw = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = iw | 512
	goto bk
bm:
	bE = 1
	eb = d8 - bE
	if eb != 0 {
		bC = bC + bE
		bD = bD + bE
		d8 = eb
		goto bl
	}
	ec = d7
	goto bn
bo:
	ed = d7
	goto bp
bq:
	m.StepsLeft = b - 1
	r = Fn4981(m, 20, bF+1, 0)
	a = m.M
	b = m.StepsLeft
	iB = m.ExcPending
	if iB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = 0
	if az != 0 {
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = int32(1) << (uint(ah) % 32)
cE:
	bG = 0
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = bG
	ee = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = ee | 8192
	O = r + 20
	iE = int32(*(*uint8)(unsafe.Add(a, uint32(r)+9)))
	if base.B2i32(iE&64 == bG)|base.B2i32(ee&4096 == bG) != 0 {
		x = O
		goto f
	}
	m.StepsLeft = b - 1
	D = Fn3193(m, g)
	a = m.M
	b = m.StepsLeft
	iF = m.ExcPending
	if iF != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+208)) = D
	m.StepsLeft = b - 1
	Fn4464(m, 8192, 8584791, c+208)
	a = m.M
	b = m.StepsLeft
	iG = m.ExcPending
	if iG != 0 {
		goto a
	}
	ef = *(*int32)(unsafe.Add(a, uint32(D)+4))
	if ef&64 != 0 {
		x = O
		goto f
	}
	iH = *(*int32)(unsafe.Add(a, uint32(D)))
	eg = iH - 1
	*(*int32)(unsafe.Add(a, uint32(D))) = eg
	if eg != 0 {
		x = O
		goto f
	}
	if ef&128 != 0 {
		goto cF
	}
	m.StepsLeft = b - 1
	Fn4930(m, D)
	a = m.M
	b = m.StepsLeft
	iI = m.ExcPending
	if iI != 0 {
		goto a
	}
	x = O
	goto f
cD:
	m.StepsLeft = b - 1
	Fn4809(m, c+584, az)
	a = m.M
	b = m.StepsLeft
	iC = m.ExcPending
	if iC != 0 {
		goto a
	}
	fD = *(*int64)(unsafe.Add(a, uint32(c)+584))
	*(*int64)(unsafe.Add(a, uint32(r)+4)) = fD
	iD = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = base.I32_wrap_i64(int64(uint64(fD)>>32)) | iD<<13&33554432
	goto cE
cF:
	m.StepsLeft = b - 1
	Fn10608(m, D)
	a = m.M
	b = m.StepsLeft
	x = O
	goto f
bs:
	bI = c + 592
	bJ = ai
	ak = eh
	F = 1
	bK = cE
cG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bL = F - 1
	if uint32(bL) < uint32(ak) {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = x
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = ak
	jE = int32(*(*uint8)(unsafe.Add(a, uint32(g)+5)))
	if jE&64 != 0 {
		goto cI
	}
cJ:
	av = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+3)) = uint8(av)
	*(*uint16)(unsafe.Add(a, uint32(g)+1)) = uint16(av)
	b9 = *(*int32)(unsafe.Add(a, uint32(g)+28))
	if b9 == av {
		goto i
	}
	ca = 12
	eY = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if uint32(ca) <= uint32(eY) {
		goto cK
	}
	S = eY
cL:
	cb = b9 + 8
	cc = av
cM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cc != S<<1 {
		goto cN
	}
	jH = int32(*(*uint8)(unsafe.Add(a, uint32(g)+5)))
	if jH&64 == 0 {
		goto i
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(b9+S*20)+8))
	if e0&100663296 == 0 {
		goto i
	}
	cd = S<<1 + 2
	ce = ca - S
cO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ce == 0 {
		goto i
	}
	jI = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = int32(int64(jI) | int64(int32(uint32(e0)>>19)&192<<(uint(cd)%32)))
	cd = cd + 2
	ce = ce - 1
	goto cO
cP:
	ks = *(*int32)(unsafe.Add(a, uint32(p)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ks
	m.StepsLeft = b - 1
	Fn4466(m, 64, 8547031, c+16)
	a = m.M
	b = m.StepsLeft
	kt = m.ExcPending
	if kt != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
cQ:
	goto cP
j:
	kr = *(*int32)(unsafe.Add(a, uint32(z)+8))
	bJ = bJ + 4
	ak = kr
	F = F + 1
	bK = bK + 20
	goto cG
n:
	*(*int32)(unsafe.Add(a, uint32(c)+552)) = ch
	if al == 0 {
		goto cR
	}
	U = *(*int32)(unsafe.Add(a, uint32(al)+8))
	kh = int32(*(*uint8)(unsafe.Add(a, uint32(U)+4)))
	if kh&64 != 0 {
		ci = U
		goto K
	}
	ki = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(U))) = ki + 1
	ci = U
K:
	m.StepsLeft = b - 1
	kj = Fn4859(m, p, f, t)
	a = m.M
	b = m.StepsLeft
	kk = m.ExcPending
	if kk != 0 {
		goto a
	}
	lT = *(*int64)(unsafe.Add(a, uint32(c)+568))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = lT
	if kj != 0 {
		goto cS
	}
	e6 = 0
cT:
	m.StepsLeft = b - 1
	V = Fn771(m, p, f, c+544, b8|e6|256, ci, c+8)
	a = m.M
	b = m.StepsLeft
	kl = m.ExcPending
	if kl != 0 {
		goto a
	}
	if t != 0 {
		goto cU
	}
cV:
	if am == 0 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn4808(m, V+16, am, 0, 8, 32)
	a = m.M
	b = m.StepsLeft
	kn = m.ExcPending
	if kn != 0 {
		goto a
	}
	ko = *(*int32)(unsafe.Add(a, uint32(V)+16))
	m.StepsLeft = b - 1
	kp = Fn244(m, ko, 8565273, 8, 0)
	a = m.M
	b = m.StepsLeft
	if kp == 0 {
		goto j
	}
	kq = *(*int32)(unsafe.Add(a, uint32(V)+4))
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = kq | 268435456
	goto j
L:
	if b8&128 != 0 {
		goto cQ
	}
	ch = 1
	goto n
cW:
	fG = *(*int64)(unsafe.Add(a, uint32(o+4)))
	*(*int64)(unsafe.Add(a, uint32(c)+544)) = fG
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = fG
	m.StepsLeft = b - 1
	kd = Fn4761(m, c+56, 0)
	a = m.M
	b = m.StepsLeft
	ke = m.ExcPending
	if ke != 0 {
		goto a
	}
	kf = *(*int32)(unsafe.Add(a, uint32(p)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = kd
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = kf
	m.StepsLeft = b - 1
	Fn4466(m, 64, 8625099, c+32)
	a = m.M
	b = m.StepsLeft
	kg = m.ExcPending
	if kg != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
cX:
	kb = *(*int32)(unsafe.Add(a, uint32(p)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = kb
	m.StepsLeft = b - 1
	Fn4466(m, 64, 8621252, c - -64)
	a = m.M
	b = m.StepsLeft
	kc = m.ExcPending
	if kc != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
cY:
	m.StepsLeft = b - 1
	Fn4466(m, 64, 8389489, 0)
	a = m.M
	b = m.StepsLeft
	ka = m.ExcPending
	if ka != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
M:
	m.StepsLeft = b - 1
	Fn4466(m, 64, 8462479, 0)
	a = m.M
	b = m.StepsLeft
	j9 = m.ExcPending
	if j9 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
N:
	m.StepsLeft = b - 1
	Fn4466(m, 64, 8463167, 0)
	a = m.M
	b = m.StepsLeft
	j8 = m.ExcPending
	if j8 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
cZ:
	fF = *(*int64)(unsafe.Add(a, uint32(o+4)))
	*(*int64)(unsafe.Add(a, uint32(c)+544)) = fF
	*(*int64)(unsafe.Add(a, uint32(c)+112)) = fF
	m.StepsLeft = b - 1
	j4 = Fn4761(m, c+112, 0)
	a = m.M
	b = m.StepsLeft
	j5 = m.ExcPending
	if j5 != 0 {
		goto a
	}
	j6 = *(*int32)(unsafe.Add(a, uint32(R<<2)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = j4
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = j6
	m.StepsLeft = b - 1
	Fn4466(m, 64, 8624992, c+96)
	a = m.M
	b = m.StepsLeft
	j7 = m.ExcPending
	if j7 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c0:
	m.StepsLeft = b - 1
	Fn4466(m, 64, 8546411, 0)
	a = m.M
	b = m.StepsLeft
	j3 = m.ExcPending
	if j3 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c1:
	m.StepsLeft = b - 1
	Fn4466(m, 64, 8546452, 0)
	a = m.M
	b = m.StepsLeft
	j2 = m.ExcPending
	if j2 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c2:
	m.StepsLeft = b - 1
	Fn4466(m, 64, 8606332, 0)
	a = m.M
	b = m.StepsLeft
	j1 = m.ExcPending
	if j1 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
O:
	m.StepsLeft = b - 1
	Fn4466(m, 64, 8469760, 0)
	a = m.M
	b = m.StepsLeft
	j0 = m.ExcPending
	if j0 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c3:
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = f
	m.StepsLeft = b - 1
	Fn4466(m, 64, 8621309, c+144)
	a = m.M
	b = m.StepsLeft
	jZ = m.ExcPending
	if jZ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c4:
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	m.StepsLeft = b - 1
	Fn4466(m, 64, 8625257, c)
	a = m.M
	b = m.StepsLeft
	jY = m.ExcPending
	if jY != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
cH:
	s = *(*int32)(unsafe.Add(a, uint32(bJ)))
	al = *(*int32)(unsafe.Add(a, uint32(s)+24))
	am = *(*int32)(unsafe.Add(a, uint32(s)+20))
	G = *(*int32)(unsafe.Add(a, uint32(s)+8))
	t = *(*int32)(unsafe.Add(a, uint32(s)+28))
	iL = *(*int32)(unsafe.Add(a, uint32(s)+12))
	m.StepsLeft = b - 1
	f = Fn4751(m, iL+8)
	a = m.M
	b = m.StepsLeft
	iM = m.ExcPending
	if iM != 0 {
		goto a
	}
	an = int32(*(*uint16)(unsafe.Add(a, uint32(s)+2)))
	iN = *(*int32)(unsafe.Add(a, uint32(s)+4))
	*(*int32)(unsafe.Add(a, _consts[49])) = iN
	m.StepsLeft = b - 1
	iO = Fn4769(m, f)
	a = m.M
	b = m.StepsLeft
	iP = m.ExcPending
	if iP != 0 {
		goto a
	}
	if iO != 0 {
		goto c4
	}
	m.StepsLeft = b - 1
	ei = Fn4819(m, f)
	a = m.M
	b = m.StepsLeft
	iQ = m.ExcPending
	if iQ != 0 {
		goto a
	}
	if bL != int32(uint32(ei)>>4)-3 {
		goto c3
	}
	iR = *(*int32)(unsafe.Add(a, _consts[4]))
	bM = *(*int32)(unsafe.Add(a, uint32(iR)+88))
	if f == bM {
		goto O
	}
	ao = *(*int32)(unsafe.Add(a, uint32(f)+12))
	iS = *(*int32)(unsafe.Add(a, uint32(bM)+12))
	if ao == iS {
		goto c5
	}
c6:
	if ao != 20 {
		goto P
	}
	bS = f + 16
	bT = 8473964
	eo = 20
c7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(bS))))
	eq = int32(*(*uint8)(unsafe.Add(a, uint32(bT))))
	if ep == eq {
		goto c8
	}
	es = ep - eq
c9:
	if es != 0 {
		goto P
	}
	iT = 1
	*(*uint8)(unsafe.Add(a, _consts[50])) = uint8(iT)
P:
	et = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if et&16384 != 0 {
		goto c2
	}
	eu = 16
	ap = s + eu
	bV = an & eu
	if bV != 0 {
		goto da
	}
	iW = *(*int32)(unsafe.Add(a, uint32(ap)))
	if iW != 0 {
		goto db
	}
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = F
	iZ = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+584)) = uint8(iZ)
	aq = 63
Q:
	P = an & 7335
	i0 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if i0&64 == 0 {
		goto dc
	}
dd:
	o = x + bK
	*(*int32)(unsafe.Add(a, uint32(o))) = f
	bW = 0
	*(*int32)(unsafe.Add(a, uint32(o+12))) = bW
	bX = o + 4
	*(*int64)(unsafe.Add(a, uint32(bX))) = 0
	if al == bW {
		bY = bW
		goto R
	}
	Q = *(*int32)(unsafe.Add(a, uint32(al)+8))
	i2 = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+4)))
	if i2&64 != 0 {
		bY = Q
		goto R
	}
	i3 = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = i3 + 1
	bY = Q
R:
	ey = base.B2i32(t|P != 0)
	*(*int32)(unsafe.Add(a, uint32(o+16))) = bY
	if am != 0 {
		goto de
	}
df:
	bZ = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+583)) = uint8(bZ)
	if G == bZ {
		b1 = bZ
		goto S
	}
	i5 = *(*int32)(unsafe.Add(a, uint32(ap)))
	i6 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+600)))
	i7 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = i7 | 256
	eA = 0
	if i5 != 0 {
		goto dg
	}
	R = eA
dh:
	eB = base.B2i32(ey == eA) & base.B2i32(R == 1)
	m.StepsLeft = b - 1
	Fn4868(m, c+544, G, eB, c+583)
	a = m.M
	b = m.StepsLeft
	i8 = m.ExcPending
	if i8 != 0 {
		goto a
	}
	lR = *(*int64)(unsafe.Add(a, uint32(c)+544))
	*(*int64)(unsafe.Add(a, uint32(bX))) = lR
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+583)))
	if b0 != 1 {
		goto k
	}
	m.StepsLeft = b - 1
	H = Fn3193(m, g)
	a = m.M
	b = m.StepsLeft
	i9 = m.ExcPending
	if i9 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = H
	m.StepsLeft = b - 1
	Fn4464(m, 8192, 8600075, c+128)
	a = m.M
	b = m.StepsLeft
	ja = m.ExcPending
	if ja != 0 {
		goto a
	}
	eC = *(*int32)(unsafe.Add(a, uint32(H)+4))
	if eC&64 != 0 {
		goto k
	}
	jb = *(*int32)(unsafe.Add(a, uint32(H)))
	eD = jb - 1
	*(*int32)(unsafe.Add(a, uint32(H))) = eD
	if eD != 0 {
		goto k
	}
	if eC&128 != 0 {
		goto di
	}
	m.StepsLeft = b - 1
	Fn4930(m, H)
	a = m.M
	b = m.StepsLeft
	jc = m.ExcPending
	if jc != 0 {
		goto a
	}
k:
	eE = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if eE&16384 != 0 {
		goto c1
	}
	if eE&131072 != 0 {
		goto c0
	}
	if eB|base.B2i32(R == 0)|base.B2i32(R == 11) != 0 {
		b1 = b0
		goto S
	}
	lS = *(*int64)(unsafe.Add(a, uint32(bX)))
	*(*int64)(unsafe.Add(a, uint32(c)+120)) = lS
	m.StepsLeft = b - 1
	jd = Fn4858(m, c+120, bI)
	a = m.M
	b = m.StepsLeft
	je = m.ExcPending
	if je != 0 {
		goto a
	}
	if jd == 0 {
		goto cZ
	}
	b1 = b0
S:
	if base.B2i32(E == -1)|base.B2i32(uint32(E) <= uint32(bL)) != 0 {
		ar = aq
		goto T
	}
	jf = int32(*(*uint8)(unsafe.Add(a, uint32(c)+584)))
	if jf != 1 {
		ar = aq
		goto T
	}
	if b1 != 0 {
		goto l
	}
	m.StepsLeft = b - 1
	I = Fn3193(m, g)
	a = m.M
	b = m.StepsLeft
	jg = m.ExcPending
	if jg != 0 {
		goto a
	}
	jh = *(*int32)(unsafe.Add(a, uint32(ai+E<<2)))
	ji = *(*int32)(unsafe.Add(a, uint32(jh)+12))
	jj = *(*int32)(unsafe.Add(a, uint32(ji)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = jj
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = I
	m.StepsLeft = b - 1
	Fn4464(m, 8192, 8469862, c+80)
	a = m.M
	b = m.StepsLeft
	jk = m.ExcPending
	if jk != 0 {
		goto a
	}
	eF = *(*int32)(unsafe.Add(a, uint32(I)+4))
	if eF&64 != 0 {
		goto l
	}
	jl = *(*int32)(unsafe.Add(a, uint32(I)))
	eG = jl - 1
	*(*int32)(unsafe.Add(a, uint32(I))) = eG
	if eG != 0 {
		goto l
	}
	if eF&128 != 0 {
		goto dj
	}
	m.StepsLeft = b - 1
	Fn4930(m, I)
	a = m.M
	b = m.StepsLeft
	jm = m.ExcPending
	if jm != 0 {
		goto a
	}
l:
	jn = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+584)) = uint8(jn)
	m.StepsLeft = b - 1
	Fn4647(m, bI)
	a = m.M
	b = m.StepsLeft
	jo = m.ExcPending
	if jo != 0 {
		goto a
	}
	ar = 63
T:
	eH = 0
	m.StepsLeft = b - 1
	as = Fn4776(m, eH, ar, eH, c+584)
	a = m.M
	b = m.StepsLeft
	jp = m.ExcPending
	if jp != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(as)+12)) = ei
	eI = 8
	*(*uint8)(unsafe.Add(a, uint32(as)+27)) = uint8(eI)
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = F
	eJ = o + eI
	jq = *(*int32)(unsafe.Add(a, uint32(eJ)))
	if t|P != 0 {
		goto dk
	}
	eK = 0
dl:
	eL = jq | (an<<22&33554432 | bV<<23 | eK)
	*(*int32)(unsafe.Add(a, uint32(eJ))) = eL
	if ar == 63 {
		goto dm
	}
dn:
	if ey == 0 {
		goto j
	}
	b2 = *(*int32)(unsafe.Add(a, _consts[43]))
	p = *(*int32)(unsafe.Add(a, uint32(b2)+12))
	if p == 0 {
		goto N
	}
	eN = *(*int32)(unsafe.Add(a, uint32(b2)+8))
	jr = *(*int32)(unsafe.Add(a, uint32(eN)+12))
	if jr == 11 {
		goto do
	}
	eP = 1
dp:
	if base.B2i32(eP == 0) == 0 {
		goto N
	}
	jt = int32(*(*uint8)(unsafe.Add(a, uint32(b2)+4)))
	if jt&64 != 0 {
		goto M
	}
	ju = int32(*(*uint8)(unsafe.Add(a, uint32(p)+16)))
	if ju&1 != 0 {
		goto M
	}
	if bV != 0 {
		goto cY
	}
	eQ = p + 88
	eR = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if eR == 0 {
		goto dq
	}
	b3 = eR
dr:
	b4 = *(*int32)(unsafe.Add(a, uint32(eQ)+16))
	jx = *(*int32)(unsafe.Add(a, uint32(eQ)+12))
	eS = *(*int32)(unsafe.Add(a, uint32(b4+(jx|b3)<<2)))
	if eS == -1 {
		goto U
	}
	b5 = eS + b4
	eT = *(*int32)(unsafe.Add(a, uint32(b5)+20))
	if eT == f {
		b7 = b5
		goto V
	}
	at = b5
	au = eT
ds:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jy = *(*int32)(unsafe.Add(a, uint32(at)+16))
	if base.B2i32(au == 0)|base.B2i32(jy != b3) != 0 {
		goto W
	}
	eU = *(*int32)(unsafe.Add(a, uint32(au)+12))
	jz = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if eU != jz {
		goto W
	}
	m.StepsLeft = b - 1
	jA = Fn10583(m, au+16, f+16, eU)
	a = m.M
	b = m.StepsLeft
	if jA == 0 {
		b7 = at
		goto V
	}
W:
	eV = *(*int32)(unsafe.Add(a, uint32(at)+12))
	if eV == -1 {
		goto U
	}
	b6 = eV + b4
	eW = *(*int32)(unsafe.Add(a, uint32(b6)+20))
	if eW != f {
		at = b6
		au = eW
		goto ds
	}
	b7 = b6
V:
	eX = b7
dt:
	if eX != 0 {
		goto cX
	}
	jB = int32(*(*uint8)(unsafe.Add(a, uint32(o+9))))
	if jB&16 != 0 {
		goto cW
	}
	if an&128 == 0 {
		goto du
	}
	b8 = P
dv:
	*(*int64)(unsafe.Add(a, uint32(c)+568)) = 0
	if G != 0 {
		goto dw
	}
	if t == 0 {
		goto L
	}
	ch = 0
	goto n
c5:
	ej = 16
	bN = 0
	if ao == bN {
		bR = bN
		goto X
	}
	bO = f + ej
	bP = bM + ej
	ek = ao
dx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	el = int32(*(*uint8)(unsafe.Add(a, uint32(bO))))
	em = int32(*(*uint8)(unsafe.Add(a, uint32(bP))))
	if el == em {
		goto dy
	}
	bR = el - em
X:
	if bR == 0 {
		goto O
	}
	goto c6
dy:
	bQ = 1
	en = ek - bQ
	if en != 0 {
		bO = bO + bQ
		bP = bP + bQ
		ek = en
		goto dx
	}
	bR = bN
	goto X
c8:
	bU = 1
	er = eo - bU
	if er != 0 {
		bS = bS + bU
		bT = bT + bU
		eo = er
		goto c7
	}
	es = 0
	goto c9
da:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = et | 16384
	ev = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+584)) = uint8(ev)
	iU = *(*int32)(unsafe.Add(a, uint32(ap)))
	if iU == ev {
		aq = 164
		goto Q
	}
	m.StepsLeft = b - 1
	Fn4466(m, 64, 8536045, 0)
	a = m.M
	b = m.StepsLeft
	iV = m.ExcPending
	if iV != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
db:
	iX = 12715544
	ew = *(*int32)(unsafe.Add(a, _consts[68]))
	*(*int32)(unsafe.Add(a, _consts[68])) = ew | 320
	ex = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+584)) = uint8(ex)
	m.StepsLeft = b - 1
	Fn4784(m, bI, ap, ex)
	a = m.M
	b = m.StepsLeft
	iY = m.ExcPending
	if iY != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[68])) = ew
	aq = 64
	goto Q
dc:
	i1 = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = i1 + 1
	goto dd
de:
	if t|P != 0 {
		goto dz
	}
	ez = 0
dA:
	m.StepsLeft = b - 1
	Fn4808(m, g+32, am, F, 32, ez)
	a = m.M
	b = m.StepsLeft
	i4 = m.ExcPending
	if i4 != 0 {
		goto a
	}
	goto df
dz:
	ez = 8
	goto dA
dg:
	R = i6
	goto dh
di:
	m.StepsLeft = b - 1
	Fn10608(m, H)
	a = m.M
	b = m.StepsLeft
	goto k
dj:
	m.StepsLeft = b - 1
	Fn10608(m, I)
	a = m.M
	b = m.StepsLeft
	goto l
dk:
	eK = 268435456
	goto dl
dm:
	if G != 0 {
		goto dB
	}
	eM = 1022
dC:
	*(*int32)(unsafe.Add(a, uint32(as)+8)) = eM
	goto dn
dB:
	eM = eL
	goto dC
do:
	eO = 11
	m.StepsLeft = b - 1
	js = Fn4695(m, eN+16, eO, 8424016, eO)
	a = m.M
	b = m.StepsLeft
	eP = js
	goto dp
dq:
	m.StepsLeft = b - 1
	jv = Fn4485(m, f)
	a = m.M
	b = m.StepsLeft
	jw = *(*int32)(unsafe.Add(a, uint32(f)+8))
	b3 = jw
	goto dr
U:
	eX = 0
	goto dt
du:
	jC = *(*int32)(unsafe.Add(a, uint32(p)+16))
	b8 = int32(uint32(jC)>>9)&128 | P
	goto dv
dw:
	m.StepsLeft = b - 1
	Fn4809(m, c+544, G)
	a = m.M
	b = m.StepsLeft
	jD = m.ExcPending
	if jD != 0 {
		goto a
	}
	fE = *(*int64)(unsafe.Add(a, uint32(c)+544))
	*(*int64)(unsafe.Add(a, uint32(c)+568)) = fE
	if base.B2i32(fE&144115183780888576 != 0)|t != 0 {
		ch = 0
		goto n
	}
	goto L
cI:
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = ak - 1
	goto cJ
dD:
	cf = ai
	cg = 0
dE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jJ = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if uint32(cg) < uint32(jJ) {
		goto dF
	}
	jX = *(*int32)(unsafe.Add(a, _consts[43]))
	cj = jX
	goto z
i:
	goto dD
cK:
	S = ca
	goto cL
cN:
	jF = *(*int32)(unsafe.Add(a, uint32(g)))
	jG = *(*int32)(unsafe.Add(a, uint32(cb)))
	eZ = cc + 2
	*(*int32)(unsafe.Add(a, uint32(g))) = int32(int64(jF) | int64(int32(uint32(jG)>>19)&192<<(uint(eZ)%32)))
	cb = cb + 20
	cc = eZ
	goto cM
dF:
	aw = *(*int32)(unsafe.Add(a, uint32(cf)))
	e1 = int32(*(*uint16)(unsafe.Add(a, uint32(aw)+2)))
	if e1&7335 == 0 {
		goto dG
	}
dH:
	jL = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	*(*int32)(unsafe.Add(a, _consts[49])) = jL
	jM = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	T = *(*int32)(unsafe.Add(a, uint32(jM)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+592)) = T
	jN = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+584)) = uint8(jN)
	jO = int32(*(*uint8)(unsafe.Add(a, uint32(T)+4)))
	if jO&64 != 0 {
		goto dI
	}
	jP = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(T))) = jP + 1
	e2 = 262
dJ:
	*(*int32)(unsafe.Add(a, uint32(c)+600)) = e2
	jQ = 8
	*(*uint8)(unsafe.Add(a, uint32(c)+544)) = uint8(jQ)
	m.StepsLeft = b - 1
	jR = Fn4819(m, T)
	a = m.M
	b = m.StepsLeft
	jS = m.ExcPending
	if jS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+552)) = jR
	e3 = 0
	m.StepsLeft = b - 1
	jT = Fn4776(m, e3, e1&8+24, e3, c+584)
	a = m.M
	b = m.StepsLeft
	jU = m.ExcPending
	if jU != 0 {
		goto a
	}
	e4 = *(*int32)(unsafe.Add(a, _consts[43]))
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)+56))
	*(*int32)(unsafe.Add(a, uint32(e4)+56)) = e5 + 12
	*(*int32)(unsafe.Add(a, uint32(jT)+16)) = e5
	m.StepsLeft = b - 1
	jV = Fn4854(m, c+544)
	a = m.M
	b = m.StepsLeft
	jW = m.ExcPending
	if jW != 0 {
		goto a
	}
dK:
	cf = cf + 4
	cg = cg + 1
	goto dE
dG:
	jK = *(*int32)(unsafe.Add(a, uint32(aw)+28))
	if jK == 0 {
		goto dK
	}
	goto dH
dI:
	e2 = 6
	goto dJ
cR:
	ci = 0
	goto K
cS:
	e6 = 512
	goto cT
cU:
	m.StepsLeft = b - 1
	Fn4860(m, V, f, G, t)
	a = m.M
	b = m.StepsLeft
	km = m.ExcPending
	if km != 0 {
		goto a
	}
	goto cV
bt:
	e8 = E
	goto bu
bv:
	e9 = E
	goto bw
aW:
	kC = *(*int32)(unsafe.Add(a, _consts[44]))
	if kC == 0 {
		goto o
	}
	fa = *(*int32)(unsafe.Add(a, uint32(cj)+8))
	kD = *(*int32)(unsafe.Add(a, uint32(fa)+12))
	if kD == 11 {
		goto dL
	}
	fc = 1
dM:
	if fc == 0 {
		goto dN
	}
	kF = *(*int32)(unsafe.Add(a, _consts[43]))
	fd = *(*int32)(unsafe.Add(a, uint32(kF)+8))
	kG = *(*int32)(unsafe.Add(a, uint32(fd)+12))
	if kG != 10 {
		goto o
	}
	fe = fd + 16
	ff = 8424028
	if fe == ff {
		goto dO
	}
	ck = fe
	cl = ff
	cm = 10
dP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cm == 0 {
		goto dQ
	}
	cn = 1
	kH = int32(*(*uint8)(unsafe.Add(a, uint32(cl))))
	kI = int32(*(*uint8)(unsafe.Add(a, uint32(ck))))
	fg = int32(*(*uint8)(unsafe.Add(a, uint32(kI)+uint32(_consts[48]))))
	fh = int32(*(*uint8)(unsafe.Add(a, uint32(kH)+uint32(_consts[48]))))
	if fg == fh {
		ck = ck + cn
		cl = cl + cn
		cm = cm - cn
		goto dP
	}
	co = fg - fh
Y:
	if co != 0 {
		goto o
	}
	fi = 8584699
dR:
	m.StepsLeft = b - 1
	Fn4464(m, 8192, fi, 0)
	a = m.M
	b = m.StepsLeft
	kJ = m.ExcPending
	if kJ != 0 {
		goto a
	}
o:
	m.StepsLeft = b - 1
	Fn4869(m)
	a = m.M
	b = m.StepsLeft
	kK = m.ExcPending
	if kK != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	kL = Fn4777(m)
	a = m.M
	b = m.StepsLeft
	kM = m.ExcPending
	if kM != 0 {
		goto a
	}
	kN = 139
	*(*uint8)(unsafe.Add(a, uint32(kL)+24)) = uint8(kN)
	goto aX
dL:
	fb = 11
	m.StepsLeft = b - 1
	kE = Fn4695(m, fa+16, fb, 8424016, fb)
	a = m.M
	b = m.StepsLeft
	fc = kE
	goto dM
dN:
	fi = 8584652
	goto dR
dO:
	co = 0
	goto Y
dQ:
	co = 0
	goto Y
dS:
	lN = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, _consts[49])) = lN
	m.StepsLeft = b - 1
	Fn4759(m, h, d, 1)
	a = m.M
	b = m.StepsLeft
	lO = m.ExcPending
	if lO != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
dT:
	lL = *(*int32)(unsafe.Add(a, _consts[44]))
	if lL != 0 {
		goto dU
	}
	fB = 8489099
dV:
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = fB
	m.StepsLeft = b - 1
	Fn4466(m, 64, 8536376, c+160)
	a = m.M
	b = m.StepsLeft
	lM = m.ExcPending
	if lM != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
dW:
	lJ = *(*int32)(unsafe.Add(a, _consts[44]))
	if lJ != 0 {
		goto dX
	}
	fA = 8489099
dY:
	*(*int32)(unsafe.Add(a, uint32(c)+176)) = fA
	m.StepsLeft = b - 1
	Fn4466(m, 64, 8536464, c+176)
	a = m.M
	b = m.StepsLeft
	lK = m.ExcPending
	if lK != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = W
	m.StepsLeft = b - 1
	Fn4466(m, 64, 8553413, c+192)
	a = m.M
	b = m.StepsLeft
	lI = m.ExcPending
	if lI != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	fu = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cD = 0
	if base.B2i32(fu&536870912 == cD)|base.B2i32(fu&8192 == cD) == cD {
		goto dZ
	}
d0:
	m.StepsLeft = b - 1
	Fn4803(m, X)
	a = m.M
	b = m.StepsLeft
	lb = m.ExcPending
	if lb != 0 {
		goto a
	}
	lc = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	switch lc - 69 {
	case 0, 3:
		goto d1
	default:
	}
d:
	if y == 70 {
		goto d2
	}
	if l2 != 0 {
		goto d3
	}
	ll = *(*int32)(unsafe.Add(a, _consts[69]))
	*(*int32)(unsafe.Add(a, uint32(c)+592)) = 13
	*(*int32)(unsafe.Add(a, uint32(c)+584)) = d
	m.StepsLeft = b - 1
	lm = Fn4536(m, ll, h, c+584)
	a = m.M
	b = m.StepsLeft
	ln = m.ExcPending
	if ln != 0 {
		goto a
	}
	if lm == 0 {
		goto dS
	}
d4:
	lo = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, _consts[49])) = lo
	m.StepsLeft = b - 1
	Fn4813(m, 0)
	a = m.M
	b = m.StepsLeft
	lp = m.ExcPending
	if lp != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4774(m, 0)
	a = m.M
	b = m.StepsLeft
	lq = m.ExcPending
	if lq != 0 {
		goto a
	}
	lr = *(*int32)(unsafe.Add(a, _consts[43]))
	m.StepsLeft = b - 1
	Fn164(m, lr)
	a = m.M
	b = m.StepsLeft
	ls = m.ExcPending
	if ls != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4742(m, c+488)
	a = m.M
	b = m.StepsLeft
	lt = m.ExcPending
	if lt != 0 {
		goto a
	}
	lu = 12715448
	lv = *(*int32)(unsafe.Add(a, _consts[70]))
	*(*int32)(unsafe.Add(a, _consts[70])) = lv - 1
	if l2 != 0 {
		goto aa
	}
	m.StepsLeft = b - 1
	Fn4758(m, d, h)
	a = m.M
	b = m.StepsLeft
	lw = m.ExcPending
	if lw != 0 {
		goto a
	}
aa:
	if h == 0 {
		goto p
	}
	lF = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if lF&64 != 0 {
		goto p
	}
	lG = *(*int32)(unsafe.Add(a, uint32(h)))
	fz = lG - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = fz
	if fz != 0 {
		goto p
	}
	m.StepsLeft = b - 1
	Fn4930(m, h)
	a = m.M
	b = m.StepsLeft
	lH = m.ExcPending
	if lH != 0 {
		goto a
	}
p:
	*(*int32)(unsafe.Add(a, _consts[44])) = fI
	*(*int32)(unsafe.Add(a, _consts[43])) = cF
	m.G0 = c + 608
	m.StepsLeft = b
	return d
A:
	k1 = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	if k1 != 72 {
		X = q
		goto e
	}
	k2 = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	k3 = int32(*(*uint16)(unsafe.Add(a, uint32(k2))))
	if k3 == 278 {
		X = q
		goto e
	}
	k4 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	if k4&32 != 0 {
		goto d5
	}
d6:
	m.StepsLeft = b - 1
	ft = Fn582(m, 278, q)
	a = m.M
	b = m.StepsLeft
	k8 = m.ExcPending
	if k8 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = ft
	X = ft
	goto e
d7:
	m.StepsLeft = b - 1
	Fn4563(m, c+440)
	a = m.M
	b = m.StepsLeft
	k0 = m.ExcPending
	if k0 != 0 {
		goto a
	}
	goto A
aY:
	kP = *(*int32)(unsafe.Add(a, uint32(c)+460))
	fj = *(*int32)(unsafe.Add(a, uint32(c)+456))
	cp = kP * 24
	cq = fj
	cr = fj + 20
d8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cp == 0 {
		goto d7
	}
	kQ = int32(*(*uint8)(unsafe.Add(a, uint32(cq)+8)))
	if kQ != 0 {
		goto d9
	}
ea:
	cs = 24
	cp = cp - cs
	cq = cq + cs
	cr = cr + cs
	goto d8
d9:
	kR = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(c)+592)) = 1
	m.StepsLeft = b - 1
	Fn4818(m, kR, c+584, 2)
	a = m.M
	b = m.StepsLeft
	kS = m.ExcPending
	if kS != 0 {
		goto a
	}
	goto ea
a0:
	fm = fl
	goto a1
a3:
	kU = *(*int32)(unsafe.Add(a, uint32(fk)+80))
	cw = *(*int32)(unsafe.Add(a, uint32(kU+cv)))
	if cw == W {
		goto Z
	}
	cx = *(*int32)(unsafe.Add(a, uint32(cw)+12))
	kV = *(*int32)(unsafe.Add(a, uint32(W)+12))
	if cx == kV {
		goto eb
	}
ec:
	cu = cu - 1
	cv = cv + 4
	goto a2
eb:
	cy = 0
	if cx == cy {
		cC = cy
		goto ab
	}
	cz = cw + 16
	cA = W + 16
	fn = cx
ed:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fo = int32(*(*uint8)(unsafe.Add(a, uint32(cz))))
	fp = int32(*(*uint8)(unsafe.Add(a, uint32(cA))))
	if fo == fp {
		goto ee
	}
	cC = fo - fp
ab:
	if cC == 0 {
		goto Z
	}
	goto ec
ee:
	cB = 1
	fq = fn - cB
	if fq != 0 {
		cz = cz + cB
		cA = cA + cB
		fn = fq
		goto ed
	}
	cC = cy
	goto ab
a4:
	fr = 20
	goto a5
a6:
	fs = 5
	goto a7
d5:
	k5 = *(*int32)(unsafe.Add(a, _consts[43]))
	k6 = *(*int32)(unsafe.Add(a, uint32(k5)+28))
	k7 = int32(*(*uint8)(unsafe.Add(a, uint32(k6-10))))
	if k7&2 != 0 {
		X = q
		goto e
	}
	goto d6
dZ:
	k9 = *(*int32)(unsafe.Add(a, _consts[43]))
	la = *(*int32)(unsafe.Add(a, uint32(k9)+28))
	fv = *(*int32)(unsafe.Add(a, uint32(la-12)))
	if fv&16384 != 0 {
		goto dW
	}
	if fv&131072 != 0 {
		goto dT
	}
	goto d0
d1:
	ld = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if ld&16 == 0 {
		goto d
	}
	le = *(*int32)(unsafe.Add(a, uint32(d)+76))
	if le != 0 {
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)+492))
	lf = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	if lf == 0 {
		goto d
	}
	fw = *(*int32)(unsafe.Add(a, uint32(Y)+64))
	if fw == 0 {
		goto d
	}
	lg = *(*int32)(unsafe.Add(a, uint32(Y)+68))
	fx = lg + fw*28
	lh = int32(*(*uint8)(unsafe.Add(a, uint32(fx-4))))
	if lh != 142 {
		goto d
	}
	fy = *(*int32)(unsafe.Add(a, uint32(Y)+56))
	*(*int32)(unsafe.Add(a, uint32(fx-12))) = fy
	*(*int32)(unsafe.Add(a, uint32(Y)+56)) = fy + 8
	goto d
d3:
	lx = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, _consts[49])) = lx
	m.StepsLeft = b - 1
	Fn4813(m, 0)
	a = m.M
	b = m.StepsLeft
	ly = m.ExcPending
	if ly != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4774(m, 0)
	a = m.M
	b = m.StepsLeft
	lz = m.ExcPending
	if lz != 0 {
		goto a
	}
	lA = *(*int32)(unsafe.Add(a, _consts[43]))
	m.StepsLeft = b - 1
	Fn164(m, lA)
	a = m.M
	b = m.StepsLeft
	lB = m.ExcPending
	if lB != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4742(m, c+488)
	a = m.M
	b = m.StepsLeft
	lC = m.ExcPending
	if lC != 0 {
		goto a
	}
	lD = 12715448
	lE = *(*int32)(unsafe.Add(a, _consts[70]))
	*(*int32)(unsafe.Add(a, _consts[70])) = lE - 1
	goto aa
d2:
	li = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, _consts[49])) = li
	lj = *(*int32)(unsafe.Add(a, _consts[44]))
	m.StepsLeft = b - 1
	Fn748(m, lj, d, h, 64)
	a = m.M
	b = m.StepsLeft
	lk = m.ExcPending
	if lk != 0 {
		goto a
	}
	goto d4
dX:
	fA = 8571824
	goto dY
dU:
	fB = 8571824
	goto dV
}
func Fn5836(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	e8 = 8611803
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
	ga = 8562020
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
	gg = 8409380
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
	gm = 8550705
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
	gt = 8490473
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
	gw = 8611803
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
	gz = 8490473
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
	gC = 8611803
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
	ar = Fn5845(m, l0, e, 1)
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
	lJ = *(*int32)(unsafe.Add(a, _consts[71]))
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
	lL = *(*int32)(unsafe.Add(a, _consts[71]))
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
	fj = Fn5841(m, l0, J)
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
	ff = 8576377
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
	kf = Fn5983(m, 29)
	a = m.M
	b = m.StepsLeft
	kg = m.ExcPending
	if kg != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	X = Fn5842(m, l0, K, kf, 0)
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
	fl = 8568853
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
	fu = Fn5441(m, A)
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
	r = Fn5506(m, kn, bH, -1)
	a = m.M
	b = m.StepsLeft
	ko = m.ExcPending
	if ko != 0 {
		goto a
	}
	kp = *(*int32)(unsafe.Add(a, _consts[71]))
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
	fv = 8594674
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
	fA = 8594672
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
	Fn5843(m, l0, 1705, A, fD, 8692677, r, fD)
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
	fq = 8419642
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
	kl = Fn5022(m, 8762000)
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
	Fn5484(m, ks, kt, ku, 16, 0)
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
	fJ = Fn5441(m, C)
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
	s = Fn5506(m, kE, bP, -1)
	a = m.M
	b = m.StepsLeft
	kF = m.ExcPending
	if kF != 0 {
		goto a
	}
	kG = *(*int32)(unsafe.Add(a, _consts[71]))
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
	fK = 8594674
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
	fP = 8594672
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
	Fn5843(m, l0, 1701, C, fS, 8692677, s, fS)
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
	fF = 8419661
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
	kC = Fn5022(m, 8762000)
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
	Fn5484(m, kJ, kK, kL, 16, 0)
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
	fY = Fn5441(m, E)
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
	bY = Fn5506(m, kV, bX, -1)
	a = m.M
	b = m.StepsLeft
	kW = m.ExcPending
	if kW != 0 {
		goto a
	}
	kX = *(*int32)(unsafe.Add(a, _consts[71]))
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
	bZ = Fn5844(m, bY, w, 4, 8, -1, 16, 32)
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
	Fn5843(m, l0, 3037, E, fZ, 8696646, bY, fZ)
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
	fU = 8419682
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
	kT = Fn5022(m, 8762000)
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
	Fn5484(m, k0, k1, k2, 16, 0)
	a = m.M
	b = m.StepsLeft
	k3 = m.ExcPending
	if k3 != 0 {
		goto a
	}
	goto c3
c8:
	m.StepsLeft = b - 1
	f5 = Fn5441(m, F)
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
	b4 = Fn5506(m, lb, b3, -1)
	a = m.M
	b = m.StepsLeft
	lc = m.ExcPending
	if lc != 0 {
		goto a
	}
	ld = *(*int32)(unsafe.Add(a, _consts[71]))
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
	b5 = Fn5844(m, b4, w, 64, 128, 256, f6, f6)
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
	Fn5843(m, l0, 3037, F, f7, 8696460, b4, f7)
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
	f1 = 8419695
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
	k9 = Fn5022(m, 8762000)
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
	Fn5484(m, lg, lh, li, 16, 0)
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
	hy = 8548601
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
	hB = 8611803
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
	na = Fn5851(m, l0, l1, d, 1)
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
	jR = 8490473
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
	jU = 8611803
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
	bq = Fn5845(m, l0, j, 1)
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
	pM = *(*int32)(unsafe.Add(a, _consts[71]))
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
	pO = *(*int32)(unsafe.Add(a, _consts[71]))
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
	gd = 8611803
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
	gj = 8611803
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
	gq = 8611803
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
	gH = 8409380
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
	gK = 8611803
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
	lX = Fn5983(m, 29)
	a = m.M
	b = m.StepsLeft
	lY = m.ExcPending
	if lY != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	lZ = Fn5847(m, l0, e, 8568822, lX, c+136)
	a = m.M
	b = m.StepsLeft
	l3 = m.ExcPending
	if l3 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	g2 = Fn5983(m, 29)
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
	l8 = Fn5847(m, l0, e, 8492250, g2, c+132)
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
	g5 = 8490473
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
	g8 = 8611803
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
	mj = Fn5831(m, c+140, hc, e)
	a = m.M
	b = m.StepsLeft
	mk = m.ExcPending
	if mk != 0 {
		goto a
	}
	hd = 8695456
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = hd
	he = *(*int32)(unsafe.Add(a, uint32(c)+140))
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = he
	m.StepsLeft = b - 1
	Fn5839(m, l0, aA, 3033, 2, he, hd, 0, 8754587, c+112)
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
	mm = *(*int32)(unsafe.Add(a, _consts[71]))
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
	Fn5848(m, l0, 3065, aB, e, 8568562, aB, aB, aB)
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
	hm = 8562020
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
	hp = 8611803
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
	aG = Fn5850(m, l0, l1, e, 2)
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
	gY = 8611803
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
	Fn5846(m, l0, x)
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
	gP = 8576377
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
	gS = 8568822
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
	gV = 8492250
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
	Fn5843(m, l0, 3037, e, g2, g3, l5, g3)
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
	ma = Fn5983(m, 29)
	a = m.M
	b = m.StepsLeft
	mb = m.ExcPending
	if mb != 0 {
		goto a
	}
	g4 = 0
	mc = *(*int32)(unsafe.Add(a, uint32(c)+132))
	m.StepsLeft = b - 1
	Fn5843(m, l0, 3037, e, ma, g4, mc, g4)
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
	c5 = Fn5457(m, mw, e)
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
	mC = Fn5170(m, c4, c5)
	a = m.M
	b = m.StepsLeft
	mD = m.ExcPending
	if mD != 0 {
		goto a
	}
	mE = *(*int32)(unsafe.Add(a, _consts[71]))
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
	mG = Fn5506(m, mv, aC, -1)
	a = m.M
	b = m.StepsLeft
	mH = m.ExcPending
	if mH != 0 {
		goto a
	}
	mI = *(*int32)(unsafe.Add(a, _consts[71]))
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
	hi = Fn5835(m, l0, 1, aD, c7, c7, c7, e, G, L, c+128)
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
	mO = Fn5849(m, l0, l1, O)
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
	Fn5848(m, l0, 3064, c3, e, 8611429, G, c3, c3)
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
	mA = Fn5170(m, c4, mz)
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
	Fn5838(m, l0, 3084, e, 8409323, aD, hk, hk)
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
	hs = 8550705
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
	hv = 8611803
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
	aJ = Fn5850(m, l0, l1, e, 3)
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
	pB = Fn5831(m, c+140, jN, pA)
	a = m.M
	b = m.StepsLeft
	pC = m.ExcPending
	if pC != 0 {
		goto a
	}
	jO = 8696310
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = jO
	jP = *(*int32)(unsafe.Add(a, uint32(c)+140))
	*(*int32)(unsafe.Add(a, uint32(c))) = jP
	m.StepsLeft = b - 1
	Fn5839(m, l0, d, 3033, 2, jP, jO, 0, 8754587, c)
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
	pE = *(*int32)(unsafe.Add(a, _consts[71]))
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
	hE = 8549072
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
	hH = 8611803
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
	ng = Fn5852(m, l0, l1, d, 1)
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
	hK = 8418064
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
	hN = 8611803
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
	nm = Fn5853(m, l0, l1, d, 0, 1)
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
	hQ = 8538757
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
	hT = 8611803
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
	nu = Fn5831(m, c+140, h1, d)
	a = m.M
	b = m.StepsLeft
	nv = m.ExcPending
	if nv != 0 {
		goto a
	}
	h2 = 8553823
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = h2
	h3 = *(*int32)(unsafe.Add(a, uint32(c)+140))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = h3
	m.StepsLeft = b - 1
	Fn5839(m, l0, d, 3036, 2, h3, h2, 0, 8755231, c+48)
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
	nx = *(*int32)(unsafe.Add(a, _consts[71]))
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
	je = 8478378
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
	jh = 8611803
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
	Fn5859(m, l0, l1, d)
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
	nz = Fn5983(m, 22)
	a = m.M
	b = m.StepsLeft
	nA = m.ExcPending
	if nA != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	nB = Fn5842(m, l0, z, nz, c+136)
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
	h5 = 8443007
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
	ib = 8567761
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
	Fn5832(m, c+140, l0, d)
	a = m.M
	b = m.StepsLeft
	nO = m.ExcPending
	if nO != 0 {
		goto a
	}
	nP = *(*int32)(unsafe.Add(a, uint32(c)+140))
	m.StepsLeft = b - 1
	ie = Fn5036(m, nP, 8704349)
	a = m.M
	b = m.StepsLeft
	nQ = m.ExcPending
	if nQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = ie
	m.StepsLeft = b - 1
	ig = Fn5036(m, ie, 8756649)
	a = m.M
	b = m.StepsLeft
	nR = m.ExcPending
	if nR != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = ig
	aX = 0
	m.StepsLeft = b - 1
	Fn5823(m, l0, 2, 3057, d, aX, ig, 8567761, aX, aX, aX)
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
	nT = *(*int32)(unsafe.Add(a, _consts[71]))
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
	f = Fn5854(m, l0, aT, nV, d, 1)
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
	iz = 8611803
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
	Fn5846(m, l0, o)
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
	eg = Fn5471(m, d, 8577212)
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
	iP = Fn5506(m, oe, eg, -1)
	a = m.M
	b = m.StepsLeft
	of = m.ExcPending
	if of != 0 {
		goto a
	}
	og = *(*int32)(unsafe.Add(a, _consts[71]))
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
	iW = 8490473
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
	iZ = 8611803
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
	ot = Fn5845(m, l0, p, 1)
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
	i3 = 8549072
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
	i6 = 8611803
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
	oB = Fn5852(m, l0, l1, i, 0)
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
	oD = Fn5831(m, c+140, ja, d)
	a = m.M
	b = m.StepsLeft
	oE = m.ExcPending
	if oE != 0 {
		goto a
	}
	jb = 8695470
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = jb
	jc = *(*int32)(unsafe.Add(a, uint32(c)+140))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = jc
	m.StepsLeft = b - 1
	Fn5839(m, l0, bd, 3033, 2, jc, jb, 0, 8754587, c - -64)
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
	oG = *(*int32)(unsafe.Add(a, _consts[71]))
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
	hX = 8553823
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
	nE = Fn5983(m, 22)
	a = m.M
	b = m.StepsLeft
	nF = m.ExcPending
	if nF != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = 0
	m.StepsLeft = b - 1
	Fn5832(m, c+140, l0, z)
	a = m.M
	b = m.StepsLeft
	nG = m.ExcPending
	if nG != 0 {
		goto a
	}
	nH = *(*int32)(unsafe.Add(a, uint32(c)+140))
	m.StepsLeft = b - 1
	h8 = Fn5036(m, nH, 8702919)
	a = m.M
	b = m.StepsLeft
	nI = m.ExcPending
	if nI != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = h8
	m.StepsLeft = b - 1
	h9 = Fn5036(m, h8, 8756649)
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
	Fn5839(m, l0, z, 3056, 2, aV, aV, aV, h9, c+80)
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
	nL = *(*int32)(unsafe.Add(a, _consts[71]))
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
	n7 = Fn5855(m, l0, l1, P, d8, a4)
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
	ik = 8576377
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
	in = 8419624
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
	iq = 8577212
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
	it = 8553823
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
	iw = 8548588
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
	iE = 8548588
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
	ob = Fn5841(m, l0, Q)
	a = m.M
	b = m.StepsLeft
	oc = m.ExcPending
	if oc != 0 {
		goto a
	}
	goto a3
fM:
	ed = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	iL = 8576377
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
	on = Fn5857(m, l0, H)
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
	iS = 8419624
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
	Fn5856(m, l0, f, H)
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
	Fn5858(m, l0, 3055, d, i, 8534271, 0)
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
	jk = 8478345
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
	jn = 8611803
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
	Fn5860(m, l0, l1, d)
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
	jq = 8490475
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
	jt = 8611803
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
	eP = Fn5471(m, d, 8553823)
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
	Fn5839(m, l0, d, 1723, 2, eQ, eQ, eQ, 8741631, c+16)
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
	o3 = *(*int32)(unsafe.Add(a, _consts[72]))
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
	pc = Fn5861(m, pb+44, 5, u)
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
	jC = 8490473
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
	jF = 8611803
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
	pt = Fn5845(m, l0, q, 1)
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
	pv = Fn5831(m, c+140, jJ, d)
	a = m.M
	b = m.StepsLeft
	pw = m.ExcPending
	if pw != 0 {
		goto a
	}
	jK = 8695456
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = jK
	jL = *(*int32)(unsafe.Add(a, uint32(c)+140))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = jL
	m.StepsLeft = b - 1
	Fn5839(m, l0, bn, 3033, 2, jL, jK, 0, 8754587, c+32)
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
	py = *(*int32)(unsafe.Add(a, _consts[71]))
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
	jw = Fn5506(m, oX, eP, -1)
	a = m.M
	b = m.StepsLeft
	oY = m.ExcPending
	if oY != 0 {
		goto a
	}
	oZ = *(*int32)(unsafe.Add(a, _consts[71]))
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
	Fn5484(m, o6, o7, o8, 16, 0)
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
	Fn5484(m, pf, pg, ph, 16, 0)
	a = m.M
	b = m.StepsLeft
	pi = m.ExcPending
	if pi != 0 {
		goto a
	}
	pj = *(*int32)(unsafe.Add(a, _consts[71]))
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
	pn = Fn5841(m, l0, R)
	a = m.M
	b = m.StepsLeft
	po = m.ExcPending
	if po != 0 {
		goto a
	}
	goto a6
he:
	eR = *(*int32)(unsafe.Add(a, uint32(R)+8))
	jy = 8576377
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
func Fn5849(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	ah = *(*int32)(unsafe.Add(a, _consts[72]))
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
	ak = *(*int32)(unsafe.Add(a, _consts[72]))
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
	u = Fn5836(m, c, l1, l2)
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
	Fn5814(m, c)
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
	az = *(*int32)(unsafe.Add(a, _consts[71]))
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
	J = Fn5022(m, 8723703)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	L = Fn5036(m, J, 8605308)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	r = Fn5036(m, L, 8756649)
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
	Fn5823(m, l0, 2, w, e, e, r, 8605331, e, e, e)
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
	S = Fn5022(m, 8723703)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	U = Fn5036(m, S, 8605267)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	s = Fn5036(m, U, 8756649)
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
	Fn5823(m, l0, 2, x, f, f, s, 8605331, f, f, f)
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
	aa = Fn5022(m, 8723703)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ac = Fn5036(m, aa, 8463056)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	t = Fn5036(m, ac, 8756649)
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
	Fn5823(m, l0, 2, y, g, g, t, 8605331, g, g, g)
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
	Fn5484(m, l, l, l, 16, l)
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
	Fn5484(m, o, o, o, 16, o)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+128)) = 0
	an = *(*int32)(unsafe.Add(a, _consts[71]))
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
	aq = Fn5506(m, h, z, -1)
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
func Fn5850(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bV = 8611803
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
	Fn5846(m, l0, k)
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
	dS = Fn5831(m, g+-4, b9, l2)
	a = m.M
	b = m.StepsLeft
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	ca = 8492250
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = ca
	cb = *(*int32)(unsafe.Add(a, uint32(d)+60))
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = cb
	m.StepsLeft = b - 1
	Fn5839(m, l0, l2, 3036, 2, cb, ca, 0, 8755231, g+-32)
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
	dV = *(*int32)(unsafe.Add(a, _consts[71]))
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
	cj = Fn5835(m, l0, l3, l, B, B, B, l2, es, B, g+-12)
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
	Fn5832(m, g+-4, l0, l2)
	a = m.M
	b = m.StepsLeft
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	eD = *(*int32)(unsafe.Add(a, uint32(d)+60))
	m.StepsLeft = b - 1
	cn = Fn5036(m, eD, 8486910)
	a = m.M
	b = m.StepsLeft
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = cn
	m.StepsLeft = b - 1
	co = Fn5036(m, cn, 8756649)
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
	Fn5823(m, l0, 2, aD, l2, D, co, l, D, D, D)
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
	eH = *(*int32)(unsafe.Add(a, _consts[71]))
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
	eR = Fn5849(m, l0, l1, f)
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
	du = 8490473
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
	dx = 8611803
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
	fK = Fn5831(m, g+-4, dB, l2)
	a = m.M
	b = m.StepsLeft
	fL = m.ExcPending
	if fL != 0 {
		goto a
	}
	dC = 8695456
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = dC
	dD = *(*int32)(unsafe.Add(a, uint32(d)+60))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = dD
	bL = 3033
	m.StepsLeft = b - 1
	Fn5839(m, l0, ad, bL, 2, dD, dC, 0, 8754587, g+-48)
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
	fN = *(*int32)(unsafe.Add(a, _consts[71]))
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
	dX = Fn5983(m, 29)
	a = m.M
	b = m.StepsLeft
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	dZ = Fn5842(m, l0, q, dX, g+-8)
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
	av = Fn5457(m, d1, l2)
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
	d7 = Fn5170(m, cd, av)
	a = m.M
	b = m.StepsLeft
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	d9 = *(*int32)(unsafe.Add(a, _consts[71]))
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
	i = Fn5506(m, ek, A, -1)
	a = m.M
	b = m.StepsLeft
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = i
	em = *(*int32)(unsafe.Add(a, _consts[71]))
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
	Fn5848(m, l0, 3050, aB, l2, 8684958, i, aB, aB)
	a = m.M
	b = m.StepsLeft
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	goto e
W:
	ag = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bP = 8576377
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
	bS = 8492250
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
	dO = Fn5841(m, l0, p)
	a = m.M
	b = m.StepsLeft
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	goto af
ad:
	ap = *(*int32)(unsafe.Add(a, uint32(p)+8))
	b0 = 8576377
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
	b5 = 8492250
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
	d5 = Fn5170(m, cd, d4)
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
	eb = Fn5022(m, 8723703)
	a = m.M
	b = m.StepsLeft
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ed = Fn5036(m, eb, 8492218)
	a = m.M
	b = m.StepsLeft
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aw = Fn5036(m, ed, 8756649)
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
	ei = *(*int32)(unsafe.Add(a, _consts[71]))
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
	Fn5823(m, l0, 2, cf, r, r, aw, 8550714, r, r, r)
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
	Fn5848(m, l0, 3081, aA, l2, 8684909, i, aA, aA)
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
	Fn5832(m, g+-4, l0, l2)
	a = m.M
	b = m.StepsLeft
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
	ew = *(*int32)(unsafe.Add(a, uint32(d)+60))
	m.StepsLeft = b - 1
	ck = Fn5036(m, ew, 8492401)
	a = m.M
	b = m.StepsLeft
	ex = m.ExcPending
	if ex != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = ck
	m.StepsLeft = b - 1
	cl = Fn5036(m, ck, 8756649)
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
	Fn5823(m, l0, 2, aC, l2, C, cl, l, C, C, C)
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
	eA = *(*int32)(unsafe.Add(a, _consts[71]))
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
	Fn5848(m, l0, 3050, 0, l2, 8611533, eL, l, eM)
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
	Fn5822(m, l0, 3050, l2, F, 8568653, l, F, F, F)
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
	eT = Fn5849(m, l0, l1, f)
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
	fP = Fn5831(m, g+-4, ae, l2)
	a = m.M
	b = m.StepsLeft
	fQ = m.ExcPending
	if fQ != 0 {
		goto a
	}
	dF = 8686579
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = dF
	dG = *(*int32)(unsafe.Add(a, uint32(d)+60))
	*(*int32)(unsafe.Add(a, uint32(d))) = dG
	bM = 3033
	m.StepsLeft = b - 1
	Fn5839(m, l0, c, bM, 2, dG, dF, 0, 8754587, d)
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
	fS = *(*int32)(unsafe.Add(a, _consts[71]))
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
	cu = 8490473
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
	cA = 8549072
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
	cG = 8548601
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
	cM = 8478345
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
	cS = 8478378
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
	cV = 8611803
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
	cY = 8490473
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
	c4 = 8549072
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
	c7 = 8611803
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
	fo = Fn5852(m, l0, l1, c, 1)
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
	cx = 8611803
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
	cD = 8611803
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
	cJ = 8611803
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
	cP = 8611803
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
	c1 = 8611803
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
	da = 8548601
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
	dd = 8611803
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
	fu = Fn5851(m, l0, l1, c, 1)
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
	dg = 8478345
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
	dj = 8611803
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
	Fn5860(m, l0, l1, c)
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
	dm = 8478378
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
	dp = 8611803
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
	Fn5859(m, l0, l1, c)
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
func Fn5941(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ba, hJ, f, d1, am, d2, bM, d3, bN, bO, d4, hK, d5, bb, bP, d6 int32
	var bQ, bR, d7, hL, d8, bc, bS, d9, bT, bU, ea, hM, eb, bd, hN, ec int32
	var hO, g, hP, hQ, hR, hS, hT, hU, ed, h, hV, bV, ee, bW, bX, ef int32
	var hW, eg, be, eh, ei, hX, hY, ej, ek, hZ, el, h0, h1, em, h2, h3 int32
	var h4, bY, h5, en, h6, h7, h8, h9, ia, ib, ic, id, aL, ie, ig, ab int32
	var ih, eo, ii, ep, bZ, eq, ij, an, er, ik, aM, il, bf, es, ao, et int32
	var im, eu, in, ev, ew, io, ip, b0, b1, ex, ey, iq, ir, is, it, i int32
	var b2, iu, k, ap, ez, n, eA, eB, b3, eC, Q, ac, eD, aq, ar, eE int32
	var eF, eG, iv, eH, iw, z, ix, b4, eI, eJ, iy, aN, iz, iA, A, iB int32
	var b5, eK, eL, iC, e, s, b6, iD, d, iE, iF, l, b7, bg, b8, iG int32
	var eM, eN, iH, aO, iI, eO, aP, iJ, eP, b9, iK, iL, ca, iM, iN, cb int32
	var eQ, eR, iO, cc, cd, eS, iP, eT, eU, eV, iQ, iR, eW, iS, t, eX int32
	var eY, ce, iT, cf, iU, eZ, aQ, iV, e0, cg, iW, iX, ch, iY, iZ, i0 int32
	var as, ci, e1, e2, e3, i1, i2, e4, i3, i4, i5, e5, aR, i6, e6, cj int32
	var i7, i8, ck, i9, ja, jb, cl, e7, V, e8, e9, jc, fa, jd, fb, je int32
	var cm, fc, fd, aS, cn, fe, ff, co, cp, fg, fh, fi, fj, bh, cq, fk int32
	var jf, jg, jh, cr, ji, fl, jj, jk, jl, jm, jn, fm, R, fn, aT, jo int32
	var fo, cs, jp, jq, ct, jr, js, jt, cu, cv, fp, fq, fr, ju, cw, cx int32
	var fs, ft, jv, jw, jx, jy, bi, fu, fv, bj, p, B, bk, jz, jA, fw int32
	var cy, jB, jC, cz, jD, jE, jF, at, cA, fx, fy, fz, jG, fA, jH, jI int32
	var fB, cB, jJ, jK, cC, jL, jM, jN, cD, cE, fC, fD, fE, jO, fF, fG int32
	var cF, cG, fH, fI, jP, fJ, fK, cH, bl, jQ, fL, jR, jS, fM, fN, cI int32
	var fO, jT, jU, jV, bm, jW, fP, W, fQ, aU, jX, fR, cJ, jY, jZ, cK int32
	var j0, j1, j2, cL, cM, fS, fT, fU, j3, cN, cO, fV, fW, j4, j5, j6 int32
	var fX, ad, j7, j8, fY, j9, ka, fZ, f0, f1, f2, kb, f3, f4, f5, au int32
	var av, bn, f6, kc, kd, ke, kf, C, kg, kh, f7, ki, kj, kk, c, kl int32
	var f8, f9, ga, gb, km, gc, kn, aV, ko, gd, kp, ge, bo, ae, af, D int32
	var u, bp, X, v, aW, kq, gf, j, kr, gg, ag, ks, cP, cQ, cR, kt int32
	var gh, aX, ku, gi, cS, kv, kw, cT, kx, ky, aw, gj, gk, bq, cU, cV int32
	var br, cW, kz, kA, gl, aY, kB, gm, cX, kC, kD, cY, kE, kF, aZ, gn int32
	var bs, gp, ah, bt, cZ, ax, gq, gr, kG, gs, a0, kH, gt, c0, kI, kJ int32
	var c1, kK, kL, ay, c2, gu, gv, gw, kM, gx, a1, kN, gy, c3, kO, kP int32
	var c4, kQ, kR, az, gz, gA, bu, gB, c5, bv, c6, kS, kT, gC, a2, kU int32
	var gD, c7, kV, kW, c8, kX, kY, aA, gE, gF, bw, gG, c9, da, gH, a3 int32
	var kZ, gI, db, k0, k1, dc, k2, k3, aB, gJ, gK, dd, gL, k4, de, df int32
	var gM, q, w, x, y, r, gN, gO, k5, a4, gP, gQ, dg, k6, gR, gS int32
	var Y, ai, bx, k7, gT, k8, k9, dh, di, dj, dk, dl, dm, dn, do, dp int32
	var dq, dr, ds, la, lb, dt, lc, ld, gU, le, lf, lg, aj, aC, aD, by int32
	var lh, gV, bz, gW, ak, du, gX, gY, li, lj, gZ, dv, g0, g1, g2, g3 int32
	var g4, lk, bA, bB, a5, g5, dw, ll, lm, g6, ln, lo, aE, lp, g7, dx int32
	var dy, dz, dA, g8, bC, g9, ha, lq, dB, hb, hc, lr, hd, ls, he, lt int32
	var lu, dC, hf, lv, hg, hh, hi, hj, lw, lx, hk, bD, bE, hl, ly, lz int32
	var hm, lA, lB, lC, hn, E, F, G, H, I, J, K, L, N, O, P int32
	var lD, dD, lE, lF, dE, dF, dG, dH, dI, dJ, dK, dL, dM, dN, al, aF int32
	var aG, a6, aH, aI, S, aJ, ho, lG, lH, lI, hp, dO, lJ, lK, lL, lM int32
	var lN, lO, lP, lQ, lR, dP, lS, Z, aK, aa, o, T, hq, a7, lT, dQ int32
	var hr, dR, dS, hs, lU, ht, bF, hu, lV, lW, U, lX, dT, hv, dU, dV int32
	var hw, lY, hx, bG, lZ, dW, hy, dX, dY, hz, l4, hA, bH, l5, l6, l7 int32
	var hB, bI, hC, l8, l9, hD, hE, ma, hF, mb, mc, a8, a9 int32
	var hG, dZ, d0, bJ, bK, bL, hH, hI, md, me, mf int64
	_, _, _ = hX, lV, l8
	ba = 0
	hJ = m.G0
	f = hJ - 48
	m.G0 = f
	d1 = *(*int32)(unsafe.Add(a, uint32(l2)+44))
	if d1 != 0 {
		goto ad
	}
ae:
	hO = *(*int32)(unsafe.Add(a, _consts[72]))
	m.StepsLeft = b - 1
	g = m.T0[hO].(func(*base.Module, int32) int32)(m, 20)
	a = m.M
	b = m.StepsLeft
	hP = m.ExcPending
	if hP != 0 {
		goto a
	}
	if g == 0 {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 0
	hG = 0
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = hG
	*(*int64)(unsafe.Add(a, uint32(g))) = hG
	ed = *(*int32)(unsafe.Add(a, uint32(l2)+44))
	if ed != 0 {
		goto ag
	}
ah:
	ei = 0
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = ei
	m.StepsLeft = b - 1
	hX = Fn5831(m, f+44, ei, l2)
	a = m.M
	b = m.StepsLeft
	hY = m.ExcPending
	if hY != 0 {
		goto a
	}
	ej = 8553823
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = ej
	ek = *(*int32)(unsafe.Add(a, uint32(f)+44))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = ek
	m.StepsLeft = b - 1
	Fn5839(m, l0, l2, 3036, 2, ek, ej, 0, 8755231, f+16)
	a = m.M
	b = m.StepsLeft
	hZ = m.ExcPending
	if hZ != 0 {
		goto a
	}
	el = *(*int32)(unsafe.Add(a, uint32(f)+44))
	if el == 0 {
		Z = l0
		aK = l1
		aa = l2
		o = f
		T = g
		goto j
	}
	h0 = *(*int32)(unsafe.Add(a, _consts[71]))
	m.StepsLeft = b - 1
	m.T0[h0].(func(*base.Module, int32))(m, el)
	a = m.M
	b = m.StepsLeft
	h1 = m.ExcPending
	if h1 != 0 {
		goto a
	}
	Z = l0
	aK = l1
	aa = l2
	o = f
	T = g
j:
	hq = *(*int32)(unsafe.Add(a, uint32(aa)+44))
	if hq == 0 {
		goto H
	}
	a7 = hq
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lT = *(*int32)(unsafe.Add(a, uint32(a7)+36))
	if lT == 0 {
		goto aj
	}
ak:
	hu = *(*int32)(unsafe.Add(a, uint32(a7)+24))
	if hu != 0 {
		a7 = hu
		goto ai
	}
H:
	U = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	if U == 0 {
		a8 = o
		a9 = T
		goto l
	}
	lX = *(*int32)(unsafe.Add(a, uint32(U)+36))
	if lX == 0 {
		bI = U
		goto p
	}
	dT = *(*int32)(unsafe.Add(a, uint32(U)+8))
	hv = 8490473
	if dT == hv {
		goto al
	}
	if dT == 0 {
		goto am
	}
	dU = dT
	dV = hv
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hw = int32(*(*uint8)(unsafe.Add(a, uint32(dU))))
	lY = int32(*(*uint8)(unsafe.Add(a, uint32(dV))))
	if hw != lY {
		goto ao
	}
	hx = 1
	if hw != 0 {
		dU = dU + hx
		dV = dV + hx
		goto an
	}
	bG = 1
q:
	if bG == 0 {
		bI = U
		goto p
	}
	lZ = *(*int32)(unsafe.Add(a, uint32(U)+36))
	dW = *(*int32)(unsafe.Add(a, uint32(lZ)+8))
	hy = 8611803
	if dW == hy {
		goto ap
	}
	if dW == 0 {
		goto aq
	}
	dX = dW
	dY = hy
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hz = int32(*(*uint8)(unsafe.Add(a, uint32(dX))))
	l4 = int32(*(*uint8)(unsafe.Add(a, uint32(dY))))
	if hz != l4 {
		goto as
	}
	hA = 1
	if hz != 0 {
		dX = dX + hA
		dY = dY + hA
		goto ar
	}
	bH = 1
r:
	if bH == 0 {
		bI = U
		goto p
	}
	m.StepsLeft = b - 1
	l5 = Fn5845(m, Z, U, 1)
	a = m.M
	b = m.StepsLeft
	l6 = m.ExcPending
	if l6 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5928(m, aK, l5)
	a = m.M
	b = m.StepsLeft
	l7 = m.ExcPending
	if l7 != 0 {
		goto a
	}
	hB = *(*int32)(unsafe.Add(a, uint32(U)+24))
	if hB == 0 {
		a8 = o
		a9 = T
		goto l
	}
	bI = hB
p:
	hC = 0
	*(*int32)(unsafe.Add(a, uint32(o)+44)) = hC
	m.StepsLeft = b - 1
	l8 = Fn5831(m, o+44, hC, aa)
	a = m.M
	b = m.StepsLeft
	l9 = m.ExcPending
	if l9 != 0 {
		goto a
	}
	hD = 8695456
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = hD
	hE = *(*int32)(unsafe.Add(a, uint32(o)+44))
	*(*int32)(unsafe.Add(a, uint32(o))) = hE
	m.StepsLeft = b - 1
	Fn5839(m, Z, bI, 3033, 2, hE, hD, 0, 8754587, o)
	a = m.M
	b = m.StepsLeft
	ma = m.ExcPending
	if ma != 0 {
		goto a
	}
	hF = *(*int32)(unsafe.Add(a, uint32(o)+44))
	if hF == 0 {
		a8 = o
		a9 = T
		goto l
	}
	mb = *(*int32)(unsafe.Add(a, _consts[71]))
	m.StepsLeft = b - 1
	m.T0[mb].(func(*base.Module, int32))(m, hF)
	a = m.M
	b = m.StepsLeft
	mc = m.ExcPending
	if mc != 0 {
		goto a
	}
	a8 = o
	a9 = T
l:
	m.G0 = a8 + 48
	m.StepsLeft = b
	return a9
ad:
	am = d1
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(am)+36))
	if d2 == 0 {
		goto au
	}
	bS = *(*int32)(unsafe.Add(a, uint32(d2)+8))
	d9 = 8611803
	if bS == d9 {
		goto av
	}
	if bS == 0 {
		goto aw
	}
	bT = bS
	bU = d9
ax:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(bT))))
	hM = int32(*(*uint8)(unsafe.Add(a, uint32(bU))))
	if ea != hM {
		goto ay
	}
	eb = 1
	if ea != 0 {
		bT = bT + eb
		bU = bU + eb
		goto ax
	}
	bd = 1
s:
	if bd == 0 {
		goto t
	}
az:
	m.StepsLeft = b - 1
	Fn5846(m, l0, am)
	a = m.M
	b = m.StepsLeft
	hN = m.ExcPending
	if hN != 0 {
		goto a
	}
t:
	ec = *(*int32)(unsafe.Add(a, uint32(am)+24))
	if ec != 0 {
		am = ec
		goto at
	}
	goto ae
au:
	bM = *(*int32)(unsafe.Add(a, uint32(am)+8))
	d3 = 8576377
	if bM == d3 {
		goto aA
	}
	if bM == 0 {
		goto aB
	}
	bN = bM
	bO = d3
aC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(bN))))
	hK = int32(*(*uint8)(unsafe.Add(a, uint32(bO))))
	if d4 != hK {
		goto aD
	}
	d5 = 1
	if d4 != 0 {
		bN = bN + d5
		bO = bO + d5
		goto aC
	}
	bb = 1
u:
	if bb != 0 {
		goto t
	}
	bP = *(*int32)(unsafe.Add(a, uint32(am)+8))
	d6 = 8518991
	if bP == d6 {
		goto aE
	}
	if bP == 0 {
		goto aF
	}
	bQ = bP
	bR = d6
aG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(bQ))))
	hL = int32(*(*uint8)(unsafe.Add(a, uint32(bR))))
	if d7 != hL {
		goto aH
	}
	d8 = 1
	if d7 != 0 {
		bQ = bQ + d8
		bR = bR + d8
		goto aG
	}
	bc = 1
v:
	if bc == 0 {
		goto az
	}
	goto t
aA:
	bb = 1
	goto u
aB:
	bb = 0
	goto u
aD:
	bb = 0
	goto u
aE:
	bc = 1
	goto v
aF:
	bc = 0
	goto v
aH:
	bc = 0
	goto v
av:
	bd = 1
	goto s
aw:
	bd = 0
	goto s
ay:
	bd = 0
	goto s
a:
	m.StepsLeft = b
	return 0
af:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2
	hQ = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = hQ + 1
	hR = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	hS = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	hT = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	Fn5484(m, hR, hS, hT, 16, 0)
	a = m.M
	b = m.StepsLeft
	hU = m.ExcPending
	if hU != 0 {
		goto a
	}
	a8 = f
	a9 = g
	goto l
aI:
	m.StepsLeft = b - 1
	em = Fn5441(m, h)
	a = m.M
	b = m.StepsLeft
	h2 = m.ExcPending
	if h2 != 0 {
		goto a
	}
	if em == 0 {
		goto aJ
	}
	bY = em
aK:
	h5 = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	m.StepsLeft = b - 1
	en = Fn5506(m, h5, bY, -1)
	a = m.M
	b = m.StepsLeft
	h6 = m.ExcPending
	if h6 != 0 {
		goto a
	}
	h7 = *(*int32)(unsafe.Add(a, _consts[71]))
	m.StepsLeft = b - 1
	m.T0[h7].(func(*base.Module, int32))(m, bY)
	a = m.M
	b = m.StepsLeft
	h8 = m.ExcPending
	if h8 != 0 {
		goto a
	}
	if en == 0 {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = en
	ig = *(*int32)(unsafe.Add(a, uint32(h)+20))
	m.StepsLeft = b - 1
	ab = Fn5464(m, ig)
	a = m.M
	b = m.StepsLeft
	ih = m.ExcPending
	if ih != 0 {
		goto a
	}
	if ab != 0 {
		goto aM
	}
	i = ba
aN:
	b2 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	iu = m.G0
	k = iu - 16
	m.G0 = k
	if l3 != 0 {
		goto aO
	}
	ap = 2
aP:
	ez = 0
	n = k + 12
	if n == ez {
		al = l0
		aF = l1
		aG = l2
		a6 = h
		aH = f
		aI = i
		S = g
		aJ = k
		goto m
	}
	if b2 == 0 {
		goto aQ
	}
	eA = int32(*(*uint8)(unsafe.Add(a, uint32(b2))))
	if eA == 0 {
		goto aR
	}
	eB = 1
	b3 = ap | 512
	eC = eA
	Q = ez
	ac = b2
	eD = eB
	aq = ba
aS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ar = 0
	eE = eC
aT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eF = eE & 255
	if eF != 0 {
		goto aU
	}
	eH = 0
	iw = *(*int32)(unsafe.Add(a, _consts[72]))
	m.StepsLeft = b - 1
	z = m.T0[iw].(func(*base.Module, int32) int32)(m, 32)
	a = m.M
	b = m.StepsLeft
	ix = m.ExcPending
	if ix != 0 {
		goto a
	}
	if z == 0 {
		goto aV
	}
	dZ = 0
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = dZ
	*(*int64)(unsafe.Add(a, uint32(z)+24)) = dZ
	*(*int64)(unsafe.Add(a, uint32(z)+16)) = dZ
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(z))) = ac
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = 0
	if i != 0 {
		goto aW
	}
aX:
	*(*int32)(unsafe.Add(a, uint32(z)+24)) = i
	e = z
	s = eH
	b6 = ar + ac
aY:
	iD = *(*int32)(unsafe.Add(a, _consts[72]))
	m.StepsLeft = b - 1
	d = m.T0[iD].(func(*base.Module, int32) int32)(m, 36)
	a = m.M
	b = m.StepsLeft
	iE = m.ExcPending
	if iE != 0 {
		goto a
	}
	if d == 0 {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 0
	bJ = 0
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = bJ
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = bJ
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = bJ
	*(*int64)(unsafe.Add(a, uint32(d))) = bJ
	if Q != 0 {
		goto a0
	}
	l = d
a1:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = ap
	b7 = *(*int32)(unsafe.Add(a, uint32(e)))
	if ap&6 != 0 {
		goto a2
	}
	t = b7
a3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eX = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	switch eX - 9 {
	case 0, 1, 4, 23:
		goto a4
	default:
	case 37:
		goto a5
	case 38:
		goto a6
	}
	if ap&eB != 0 {
		ce = b3
		goto w
	}
	cf = eX
a7:
	switch cf&255 - 46 {
	case 0:
		goto a8
	case 1:
		goto a9
	default:
		bh = t
		cq = cf
	}
I:
	fk = cq&255 - 47
	if fk != 0 {
		goto ba
	}
	jn = *(*int32)(unsafe.Add(a, uint32(e)+16))
	fm = bh
	R = jn
bb:
	fn = *(*int32)(unsafe.Add(a, uint32(R)+20))
	aT = *(*int32)(unsafe.Add(a, uint32(R)+24))
	if fn < aT {
		goto bc
	}
	if aT <= 0 {
		goto bd
	}
	if 178956970 < uint32(aT) {
		goto d
	}
	fo = 1
	cs = int32(uint32(aT+fo)>>(uint(fo)%32)) + aT
be:
	jp = *(*int32)(unsafe.Add(a, uint32(R)+28))
	jq = *(*int32)(unsafe.Add(a, _consts[73]))
	m.StepsLeft = b - 1
	ct = m.T0[jq].(func(*base.Module, int32, int32) int32)(m, jp, cs*12)
	a = m.M
	b = m.StepsLeft
	jr = m.ExcPending
	if jr != 0 {
		goto a
	}
	if ct == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(R)+24)) = cs
	*(*int32)(unsafe.Add(a, uint32(R)+28)) = ct
	js = *(*int32)(unsafe.Add(a, uint32(e)))
	jt = *(*int32)(unsafe.Add(a, uint32(R)+20))
	cu = js
	cv = jt
	fp = ct
bf:
	*(*int32)(unsafe.Add(a, uint32(R)+20)) = cv + 1
	fq = fp + cv*12
	fr = 0
	*(*int32)(unsafe.Add(a, uint32(fq)+8)) = fr
	*(*int64)(unsafe.Add(a, uint32(fq))) = 1
	ju = int32(*(*uint8)(unsafe.Add(a, uint32(cu))))
	cw = cu
	cx = base.B2i32(ju == fr)
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cx == 0 {
		goto bg
	}
	jv = int32(*(*uint8)(unsafe.Add(a, uint32(cw))))
	switch jv {
	case 0:
		goto c
	default:
	case 9, 10, 13, 32:
		goto bh
	}
k:
	m.StepsLeft = b - 1
	Fn5655(m, e)
	a = m.M
	b = m.StepsLeft
	jw = m.ExcPending
	if jw != 0 {
		goto a
	}
	jx = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if jx != 0 {
		ad = l
		goto g
	}
	jy = *(*int32)(unsafe.Add(a, uint32(e)))
	bi = jy
bi:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fu = int32(*(*uint8)(unsafe.Add(a, uint32(bi))))
	switch fu - 9 {
	case 0, 1, 4, 23:
		goto bj
	default:
		cI = fu
	case 38:
		goto bk
	}
K:
	if cI&255 == 0 {
		goto n
	}
c:
	fX = 1
bl:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = fX
	ad = l
g:
	bK = -1
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = bK
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = bK
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = bK
	*(*int64)(unsafe.Add(a, uint32(e))) = bK
	dh = l0
	di = l1
	dj = l2
	dk = e
	dl = ad
	dm = h
	dn = f
	do = i
	dp = g
	dq = s
	dr = n
	ds = k
L:
	la = *(*int32)(unsafe.Add(a, _consts[71]))
	m.StepsLeft = b - 1
	m.T0[la].(func(*base.Module, int32))(m, dk)
	a = m.M
	b = m.StepsLeft
	lb = m.ExcPending
	if lb != 0 {
		goto a
	}
	E = dh
	F = di
	G = dj
	H = dl
	I = dm
	J = dn
	K = do
	L = dp
	N = dq
	O = dr
	P = ds
f:
	if H != 0 {
		goto bm
	}
bn:
	dD = 0
	if N == dD {
		dE = E
		dF = F
		dG = G
		dH = dD
		dI = I
		dJ = J
		dK = K
		dL = L
		dM = O
		dN = P
		goto M
	}
	lE = *(*int32)(unsafe.Add(a, _consts[71]))
	m.StepsLeft = b - 1
	m.T0[lE].(func(*base.Module, int32))(m, N)
	a = m.M
	b = m.StepsLeft
	lF = m.ExcPending
	if lF != 0 {
		goto a
	}
	dE = E
	dF = F
	dG = G
	dH = dD
	dI = I
	dJ = J
	dK = K
	dL = L
	dM = O
	dN = P
M:
	*(*int32)(unsafe.Add(a, uint32(dM))) = dH
	al = dE
	aF = dF
	aG = dG
	a6 = dI
	aH = dJ
	aI = dK
	S = dL
	aJ = dN
m:
	ho = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	m.G0 = aJ + 16
	*(*int32)(unsafe.Add(a, uint32(S)+16)) = ho
	if aI != 0 {
		goto bo
	}
	hp = ho
bp:
	if hp != 0 {
		Z = al
		aK = aF
		aa = aG
		o = aH
		T = S
		goto j
	}
	dO = 0
	lJ = *(*int32)(unsafe.Add(a, uint32(S)+12))
	m.StepsLeft = b - 1
	Fn5848(m, al, 3037, dO, a6, 8591590, lJ, dO, dO)
	a = m.M
	b = m.StepsLeft
	lK = m.ExcPending
	if lK != 0 {
		goto a
	}
	Z = al
	aK = aF
	aa = aG
	o = aH
	T = S
	goto j
ag:
	h = ed
bq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hV = *(*int32)(unsafe.Add(a, uint32(h)+36))
	if hV == 0 {
		goto br
	}
bs:
	eh = *(*int32)(unsafe.Add(a, uint32(h)+24))
	if eh != 0 {
		h = eh
		goto bq
	}
	goto ah
br:
	bV = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ee = 8518991
	if bV == ee {
		goto bt
	}
	if bV == 0 {
		goto bu
	}
	bW = bV
	bX = ee
bv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(bW))))
	hW = int32(*(*uint8)(unsafe.Add(a, uint32(bX))))
	if ef != hW {
		goto bw
	}
	eg = 1
	if ef != 0 {
		bW = bW + eg
		bX = bX + eg
		goto bv
	}
	be = 1
x:
	if be != 0 {
		goto aI
	}
	goto bs
bt:
	be = 1
	goto x
bu:
	be = 0
	goto x
bw:
	be = 0
	goto x
aJ:
	m.StepsLeft = b - 1
	h3 = Fn5022(m, 8762000)
	a = m.M
	b = m.StepsLeft
	h4 = m.ExcPending
	if h4 != 0 {
		goto a
	}
	bY = h3
	goto aK
aL:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2
	h9 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = h9 + 1
	ia = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	ib = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ic = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	Fn5484(m, ia, ib, ic, 16, 0)
	a = m.M
	b = m.StepsLeft
	id = m.ExcPending
	if id != 0 {
		goto a
	}
	aL = 0
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = aL
	m.StepsLeft = b - 1
	Fn5848(m, l0, 3037, aL, h, 8575985, aL, aL, aL)
	a = m.M
	b = m.StepsLeft
	ie = m.ExcPending
	if ie != 0 {
		goto a
	}
	Z = l0
	aK = l1
	aa = l2
	o = f
	T = g
	goto j
bx:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2
	lL = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = lL + 1
	lM = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	lN = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	lO = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	Fn5484(m, lM, lN, lO, 16, 0)
	a = m.M
	b = m.StepsLeft
	lP = m.ExcPending
	if lP != 0 {
		goto a
	}
	lQ = *(*int32)(unsafe.Add(a, _consts[71]))
	m.StepsLeft = b - 1
	m.T0[lQ].(func(*base.Module, int32))(m, ab)
	a = m.M
	b = m.StepsLeft
	lR = m.ExcPending
	if lR != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = 0
	dP = 0
	m.StepsLeft = b - 1
	Fn5839(m, l0, h, 3069, 2, dP, dP, dP, 8754809, f+32)
	a = m.M
	b = m.StepsLeft
	lS = m.ExcPending
	if lS != 0 {
		goto a
	}
	Z = l0
	aK = l1
	aa = l2
	o = f
	T = g
	goto j
aM:
	eo = 0
	ii = *(*int32)(unsafe.Add(a, uint32(ab)))
	if ii != 0 {
		goto by
	}
	an = eo
bz:
	er = an << 3
	ik = *(*int32)(unsafe.Add(a, _consts[72]))
	m.StepsLeft = b - 1
	aM = m.T0[ik].(func(*base.Module, int32) int32)(m, er|4)
	a = m.M
	b = m.StepsLeft
	il = m.ExcPending
	if il != 0 {
		goto a
	}
	if aM == 0 {
		goto bx
	}
	if an == 0 {
		goto N
	}
	if an != 1 {
		goto bA
	}
	b1 = ba
bB:
	ex = aM + b1<<3
	ey = *(*int32)(unsafe.Add(a, uint32(ab+b1<<2)))
	iq = *(*int32)(unsafe.Add(a, uint32(ey)+8))
	*(*int32)(unsafe.Add(a, uint32(ex))) = iq
	ir = *(*int32)(unsafe.Add(a, uint32(ey)+12))
	*(*int32)(unsafe.Add(a, uint32(ex)+4)) = ir
N:
	*(*int32)(unsafe.Add(a, uint32(er+aM))) = 0
	is = *(*int32)(unsafe.Add(a, _consts[71]))
	m.StepsLeft = b - 1
	m.T0[is].(func(*base.Module, int32))(m, ab)
	a = m.M
	b = m.StepsLeft
	it = m.ExcPending
	if it != 0 {
		goto a
	}
	i = aM
	goto aN
by:
	ep = eo
	bZ = ab + 4
bC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eq = ep + 1
	ij = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if ij != 0 {
		ep = eq
		bZ = bZ + 4
		goto bC
	}
	an = eq
	goto bz
bA:
	bf = ab
	es = ba
	ao = aM
bD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	et = *(*int32)(unsafe.Add(a, uint32(bf)))
	im = *(*int32)(unsafe.Add(a, uint32(et)+8))
	*(*int32)(unsafe.Add(a, uint32(ao))) = im
	eu = 4
	in = *(*int32)(unsafe.Add(a, uint32(et)+12))
	*(*int32)(unsafe.Add(a, uint32(ao+eu))) = in
	ev = 8
	ew = *(*int32)(unsafe.Add(a, uint32(bf+eu)))
	io = *(*int32)(unsafe.Add(a, uint32(ew)+8))
	*(*int32)(unsafe.Add(a, uint32(ao+ev))) = io
	ip = *(*int32)(unsafe.Add(a, uint32(ew)+12))
	*(*int32)(unsafe.Add(a, uint32(ao+12))) = ip
	b0 = es + 2
	if an&-2 != b0 {
		bf = bf + ev
		es = b0
		ao = ao + 16
		goto bD
	}
	if an&1 == 0 {
		goto N
	}
	b1 = b0
	goto bB
aO:
	ap = 4
	goto aP
aQ:
	*(*int32)(unsafe.Add(a, uint32(n))) = 0
	al = l0
	aF = l1
	aG = l2
	a6 = h
	aH = f
	aI = i
	S = g
	aJ = k
	goto m
aR:
	*(*int32)(unsafe.Add(a, uint32(n))) = 0
	al = l0
	aF = l1
	aG = l2
	a6 = h
	aH = f
	aI = i
	S = g
	aJ = k
	goto m
bE:
	if aj != 0 {
		goto bF
	}
	bD = l
bG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bE = *(*int32)(unsafe.Add(a, uint32(bD)+32))
	if bE != 0 {
		goto bH
	}
bI:
	hn = *(*int32)(unsafe.Add(a, uint32(bD)+8))
	if hn != 0 {
		bD = hn
		goto bG
	}
	dE = l0
	dF = l1
	dG = l2
	dH = l
	dI = h
	dJ = f
	dK = i
	dL = g
	dM = n
	dN = k
	goto M
bJ:
	m.StepsLeft = b - 1
	aN = Fn5021(m, ac, ar)
	a = m.M
	b = m.StepsLeft
	iz = m.ExcPending
	if iz != 0 {
		goto a
	}
	if aN == 0 {
		goto bK
	}
	iA = *(*int32)(unsafe.Add(a, _consts[72]))
	m.StepsLeft = b - 1
	A = m.T0[iA].(func(*base.Module, int32) int32)(m, 32)
	a = m.M
	b = m.StepsLeft
	iB = m.ExcPending
	if iB != 0 {
		goto a
	}
	if A == 0 {
		goto bL
	}
	d0 = 0
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = d0
	*(*int64)(unsafe.Add(a, uint32(A)+24)) = d0
	*(*int64)(unsafe.Add(a, uint32(A)+16)) = d0
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = aN
	*(*int32)(unsafe.Add(a, uint32(A))) = aN
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = 0
	if i != 0 {
		goto bM
	}
bN:
	*(*int32)(unsafe.Add(a, uint32(A)+24)) = i
	e = A
	s = aN
	b6 = ar + ac + 1
	goto aY
aU:
	if eF == 124 {
		goto bJ
	}
	eG = 1
	iv = int32(*(*uint8)(unsafe.Add(a, uint32(ar+ac+eG))))
	ar = ar + eG
	eE = iv
	goto aT
aV:
	E = l0
	F = l1
	G = l2
	H = Q
	I = h
	J = f
	K = i
	L = g
	N = eH
	O = n
	P = k
	goto f
aW:
	b4 = i
	eI = -1
bO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eJ = eI + 1
	iy = *(*int32)(unsafe.Add(a, uint32(b4)))
	if iy != 0 {
		b4 = b4 + 8
		eI = eJ
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(z)+28)) = eJ
	goto aX
bK:
	E = l0
	F = l1
	G = l2
	H = Q
	I = h
	J = f
	K = i
	L = g
	N = 0
	O = n
	P = k
	goto f
bL:
	E = l0
	F = l1
	G = l2
	H = Q
	I = h
	J = f
	K = i
	L = g
	N = aN
	O = n
	P = k
	goto f
bM:
	b5 = i
	eK = -1
bP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eL = eK + 1
	iC = *(*int32)(unsafe.Add(a, uint32(b5)))
	if iC != 0 {
		b5 = b5 + 8
		eK = eL
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(A)+28)) = eL
	goto bN
h:
	aD = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if aD <= 0 {
		goto bQ
	}
	by = *(*int32)(unsafe.Add(a, uint32(d)+28))
	lh = *(*int32)(unsafe.Add(a, uint32(by)))
	if lh != 6 {
		goto bR
	}
	if aD == 1 {
		bA = 0
		goto O
	}
	gV = 1
	bz = aD - gV
	gW = 0
	if aD != 2 {
		goto bS
	}
	g0 = gW
	g1 = gV
bT:
	g2 = 12
	g3 = by + g0*g2
	g4 = by + g1*g2
	lk = *(*int32)(unsafe.Add(a, uint32(g4)+8))
	*(*int32)(unsafe.Add(a, uint32(g3)+8)) = lk
	mf = *(*int64)(unsafe.Add(a, uint32(g4)))
	*(*int64)(unsafe.Add(a, uint32(g3))) = mf
	bA = bz
O:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = bA
	bB = bA
P:
	a5 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if a5 <= bB {
		goto bU
	}
	aE = bB
bV:
	if aE <= 1 {
		goto bW
	}
	g7 = 1
	dx = *(*int32)(unsafe.Add(a, uint32(d)+28))
	dy = aE * 12
	dz = g7
	dA = 0
	g8 = aE - g7
bX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bC = dA + dx
	g9 = 4
	ha = bC + g9
	lq = *(*int32)(unsafe.Add(a, uint32(ha)))
	dB = dy + dx
	hb = 8
	hc = dB - hb
	lr = *(*int32)(unsafe.Add(a, uint32(hc)))
	*(*int32)(unsafe.Add(a, uint32(ha))) = lr
	hd = bC + hb
	ls = *(*int32)(unsafe.Add(a, uint32(hd)))
	he = dB - g9
	lt = *(*int32)(unsafe.Add(a, uint32(he)))
	*(*int32)(unsafe.Add(a, uint32(hd))) = lt
	lu = *(*int32)(unsafe.Add(a, uint32(bC)))
	dC = 12
	hf = dB - dC
	lv = *(*int32)(unsafe.Add(a, uint32(hf)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = lv
	*(*int32)(unsafe.Add(a, uint32(hc))) = lq
	*(*int32)(unsafe.Add(a, uint32(he))) = ls
	*(*int32)(unsafe.Add(a, uint32(hf))) = lu
	hg = 1
	hh = g8 - hg
	if dz < hh {
		dy = dy - dC
		dz = dz + hg
		dA = dA + dC
		g8 = hh
		goto bX
	}
	hi = dx
bY:
	hj = hi + aE*12
	*(*int64)(unsafe.Add(a, uint32(hj))) = 0
	*(*int32)(unsafe.Add(a, uint32(hj)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = aE + 1
	if s != 0 {
		goto bZ
	}
b0:
	hk = int32(*(*uint8)(unsafe.Add(a, uint32(b6))))
	if hk != 0 {
		eC = hk
		Q = l
		ac = b6
		eD = aj
		aq = aC
		goto aS
	}
	goto bE
Q:
	if dt != 0 {
		goto b1
	}
b2:
	gU = *(*int32)(unsafe.Add(a, uint32(c)))
	if gU != 0 {
		goto b3
	}
b4:
	lf = *(*int32)(unsafe.Add(a, _consts[71]))
	m.StepsLeft = b - 1
	m.T0[lf].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	lg = m.ExcPending
	if lg != 0 {
		goto a
	}
	aj = au
	aC = av
	goto h
n:
	bL = -1
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = bL
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = bL
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = bL
	*(*int64)(unsafe.Add(a, uint32(e))) = bL
	j7 = *(*int32)(unsafe.Add(a, _consts[71]))
	m.StepsLeft = b - 1
	m.T0[j7].(func(*base.Module, int32))(m, e)
	a = m.M
	b = m.StepsLeft
	j8 = m.ExcPending
	if j8 != 0 {
		goto a
	}
	if eD == 0 {
		goto b5
	}
	if aq != 512 {
		goto b6
	}
	kb = *(*int32)(unsafe.Add(a, uint32(d)+16))
	f3 = kb & 256
	f4 = base.B2i32(int32(uint32(f3)>>8) == 0)
	f5 = 512
	if f3 != 0 {
		aj = f4
		aC = f5
		goto h
	}
	au = f4
	av = f5
y:
	bn = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if bn == 0 {
		E = l0
		F = l1
		G = l2
		H = l
		I = h
		J = f
		K = i
		L = g
		N = s
		O = n
		P = k
		goto f
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if f6 != 1 {
		goto o
	}
	kc = *(*int32)(unsafe.Add(a, uint32(bn)))
	if kc != 2 {
		goto o
	}
	kd = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	if kd != 0 {
		goto o
	}
	ke = *(*int32)(unsafe.Add(a, uint32(bn)+8))
	if ke != 0 {
		goto o
	}
	kf = *(*int32)(unsafe.Add(a, _consts[72]))
	m.StepsLeft = b - 1
	C = m.T0[kf].(func(*base.Module, int32) int32)(m, 20)
	a = m.M
	b = m.StepsLeft
	kg = m.ExcPending
	if kg != 0 {
		goto a
	}
	if C == 0 {
		E = l0
		F = l1
		G = l2
		H = l
		I = h
		J = f
		K = i
		L = g
		N = s
		O = n
		P = k
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = 0
	hH = 0
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = hH
	*(*int64)(unsafe.Add(a, uint32(C))) = hH
	kh = *(*int32)(unsafe.Add(a, _consts[72]))
	m.StepsLeft = b - 1
	f7 = m.T0[kh].(func(*base.Module, int32) int32)(m, 64)
	a = m.M
	b = m.StepsLeft
	ki = m.ExcPending
	if ki != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = f7
	if f7 == 0 {
		dh = l0
		di = l1
		dj = l2
		dk = C
		dl = l
		dm = h
		dn = f
		do = i
		dp = g
		dq = s
		dr = n
		ds = k
		goto L
	}
	*(*int64)(unsafe.Add(a, uint32(C)+4)) = 17179869184
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = C
	kj = *(*int32)(unsafe.Add(a, uint32(C)+16))
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = kj | 16384
	aj = au
	aC = av
	goto h
aZ:
	ad = Q
	goto g
a0:
	iF = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = iF
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = d
	l = Q
	goto a1
R:
	m.StepsLeft = b - 1
	Fn5655(m, e)
	a = m.M
	b = m.StepsLeft
	jT = m.ExcPending
	if jT != 0 {
		goto a
	}
	jU = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if jU != 0 {
		goto c
	}
b7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jV = *(*int32)(unsafe.Add(a, uint32(e)))
	bm = jV
b8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jW = int32(*(*uint8)(unsafe.Add(a, uint32(bm))))
	switch jW {
	case 0:
		goto n
	default:
		goto c
	case 9, 10, 13, 32:
		goto b9
	case 47:
		goto ca
	}
S:
	if fO == 0 {
		goto c
	}
	goto R
d:
	fX = -1
	goto bl
T:
	co = ff
	cp = eW
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if co == 0 {
		goto cb
	}
	fi = int32(*(*uint8)(unsafe.Add(a, uint32(cp))))
	fj = fi - 9
	if base.B2i32(23 < uint32(fj))|base.B2i32(int32(1)<<(uint(fj)%32)&8388627 == 0) != 0 {
		fO = fi
		goto S
	}
	co = 0
	goto U
V:
	aS = fc
	cn = fd
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cn == 0 {
		goto cc
	}
	fe = int32(*(*uint8)(unsafe.Add(a, uint32(aS))))
	switch fe {
	case 0:
		goto c
	default:
		bh = aS
		cq = fe
		goto I
	case 9, 10, 13, 32:
		goto cd
	}
z:
	fc = cm
	fd = 1
	goto V
ce:
	ff = 1
	goto T
a2:
	bg = b7
	b8 = b7 + 1
cf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iG = int32(*(*uint8)(unsafe.Add(a, uint32(bg))))
	switch iG - 9 {
	case 0, 1, 4, 23:
		goto cg
	default:
	case 38:
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = b3
	iH = int32(*(*uint8)(unsafe.Add(a, uint32(bg))))
	if iH != 46 {
		goto R
	}
	aO = b8
ch:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aO
	iI = int32(*(*uint8)(unsafe.Add(a, uint32(aO))))
	switch iI {
	case 0:
		goto ci
	default:
		goto c
	case 9, 10, 13, 32:
		goto cj
	case 47:
		goto ck
	}
cg:
	eM = 1
	eN = bg + eM
	*(*int32)(unsafe.Add(a, uint32(e))) = eN
	bg = eN
	b8 = b8 + eM
	goto cf
ck:
	cc = aO
cl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cd = cc + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = cd
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(cd))))
	switch eS - 9 {
	case 0, 1, 4, 23:
		goto cm
	default:
		fO = eS
		goto S
	case 38:
		goto cn
	}
ci:
	eO = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aP = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if eO < aP {
		goto co
	}
	if aP <= 0 {
		goto cp
	}
	if 178956970 < uint32(aP) {
		goto c
	}
	eP = 1
	b9 = int32(uint32(aP+eP)>>(uint(eP)%32)) + aP
cq:
	iK = *(*int32)(unsafe.Add(a, uint32(d)+28))
	iL = *(*int32)(unsafe.Add(a, _consts[73]))
	m.StepsLeft = b - 1
	ca = m.T0[iL].(func(*base.Module, int32, int32) int32)(m, iK, b9*12)
	a = m.M
	b = m.StepsLeft
	iM = m.ExcPending
	if iM != 0 {
		goto a
	}
	if ca == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = b9
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = ca
	iN = *(*int32)(unsafe.Add(a, uint32(d)+20))
	cb = iN
	eQ = ca
cr:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = cb + 1
	eR = eQ + cb*12
	*(*int32)(unsafe.Add(a, uint32(eR)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(eR))) = 2
	iO = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if iO != 0 {
		ad = l
		goto g
	}
	goto n
cj:
	aO = aO + 1
	goto ch
co:
	iJ = *(*int32)(unsafe.Add(a, uint32(d)+28))
	cb = eO
	eQ = iJ
	goto cr
cp:
	b9 = 10
	goto cq
cn:
	iP = int32(*(*uint8)(unsafe.Add(a, uint32(cc))))
	eT = iP - 9
	if int32(1)<<(uint(eT)%32)&8388627 != 0 {
		goto cs
	}
	eU = 0
ct:
	if eU != 0 {
		goto c
	}
	eV = 0
	m.StepsLeft = b - 1
	iQ = Fn5653(m, e, d, 6, eV, eV)
	a = m.M
	b = m.StepsLeft
	iR = m.ExcPending
	if iR != 0 {
		goto a
	}
	if iQ != 0 {
		goto c
	}
	eW = *(*int32)(unsafe.Add(a, uint32(e)))
	iS = int32(*(*uint8)(unsafe.Add(a, uint32(eW))))
	if iS == 0 {
		goto ce
	}
	ff = 0
	goto T
cm:
	cc = cd
	goto cl
cs:
	eU = base.B2i32(uint32(eT) <= 23)
	goto ct
w:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = ce
	iT = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	cf = iT
	goto a7
a5:
	ce = b3
	goto w
a6:
	ce = ap | 256
	goto w
a4:
	eY = t + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = eY
	t = eY
	goto a3
a8:
	i4 = int32(*(*uint8)(unsafe.Add(a, uint32(t+1))))
	if i4 != 47 {
		goto k
	}
	i5 = int32(*(*uint8)(unsafe.Add(a, uint32(t+2))))
	if i5 != 47 {
		goto k
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aR = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if e5 < aR {
		goto cu
	}
	if aR <= 0 {
		goto cv
	}
	if 178956970 < uint32(aR) {
		goto d
	}
	e6 = 1
	cj = int32(uint32(aR+e6)>>(uint(e6)%32)) + aR
cw:
	i7 = *(*int32)(unsafe.Add(a, uint32(d)+28))
	i8 = *(*int32)(unsafe.Add(a, _consts[73]))
	m.StepsLeft = b - 1
	ck = m.T0[i8].(func(*base.Module, int32, int32) int32)(m, i7, cj*12)
	a = m.M
	b = m.StepsLeft
	i9 = m.ExcPending
	if i9 != 0 {
		goto a
	}
	if ck == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = cj
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = ck
	ja = *(*int32)(unsafe.Add(a, uint32(d)+20))
	jb = *(*int32)(unsafe.Add(a, uint32(e)))
	cl = ja
	e7 = ck
	V = jb
cx:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = cl + 1
	e8 = e7 + cl*12
	e9 = 0
	*(*int32)(unsafe.Add(a, uint32(e8)+8)) = e9
	*(*int64)(unsafe.Add(a, uint32(e8))) = 6
	jc = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if jc == e9 {
		goto cy
	}
	fa = V + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = fa
	jd = int32(*(*uint8)(unsafe.Add(a, uint32(V)+1)))
	if jd == 0 {
		cm = fa
		goto z
	}
	fb = V + 2
	*(*int32)(unsafe.Add(a, uint32(e))) = fb
	je = int32(*(*uint8)(unsafe.Add(a, uint32(V)+2)))
	if je == 0 {
		cm = fb
		goto z
	}
	fc = V + 3
	fd = 0
	goto V
a9:
	iU = int32(*(*uint8)(unsafe.Add(a, uint32(t+1))))
	if iU != 47 {
		fm = t
		R = d
		goto bb
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if eZ < aQ {
		goto cz
	}
	if aQ <= 0 {
		goto cA
	}
	if 178956970 < uint32(aQ) {
		goto d
	}
	e0 = 1
	cg = int32(uint32(aQ+e0)>>(uint(e0)%32)) + aQ
cB:
	iW = *(*int32)(unsafe.Add(a, uint32(d)+28))
	iX = *(*int32)(unsafe.Add(a, _consts[73]))
	m.StepsLeft = b - 1
	ch = m.T0[iX].(func(*base.Module, int32, int32) int32)(m, iW, cg*12)
	a = m.M
	b = m.StepsLeft
	iY = m.ExcPending
	if iY != 0 {
		goto a
	}
	if ch == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = cg
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = ch
	iZ = *(*int32)(unsafe.Add(a, uint32(e)))
	i0 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	as = iZ
	ci = i0
	e1 = ch
cC:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = ci + 1
	e2 = e1 + ci*12
	e3 = 0
	*(*int32)(unsafe.Add(a, uint32(e2)+8)) = e3
	*(*int64)(unsafe.Add(a, uint32(e2))) = 6
	i1 = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	if i1 == e3 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = as + 1
	i2 = int32(*(*uint8)(unsafe.Add(a, uint32(as)+1)))
	if i2 == 0 {
		goto k
	}
	e4 = as + 2
	*(*int32)(unsafe.Add(a, uint32(e))) = e4
	i3 = int32(*(*uint8)(unsafe.Add(a, uint32(as)+2)))
	bh = e4
	cq = i3
	goto I
cz:
	iV = *(*int32)(unsafe.Add(a, uint32(d)+28))
	as = t
	ci = eZ
	e1 = iV
	goto cC
cA:
	cg = 10
	goto cB
cu:
	i6 = *(*int32)(unsafe.Add(a, uint32(d)+28))
	cl = e5
	e7 = i6
	V = t
	goto cx
cv:
	cj = 10
	goto cw
cy:
	cm = V
	goto z
cc:
	*(*int32)(unsafe.Add(a, uint32(e))) = aS
	cn = 1
	goto W
cd:
	aS = aS + 1
	cn = 0
	goto W
cb:
	fg = 1
	fh = cp + fg
	*(*int32)(unsafe.Add(a, uint32(e))) = fh
	co = fg
	cp = fh
	goto U
ba:
	if fk != 17 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bh + 1
	m.StepsLeft = b - 1
	Fn5654(m, e)
	a = m.M
	b = m.StepsLeft
	jf = m.ExcPending
	if jf != 0 {
		goto a
	}
	jg = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if jg != 0 {
		ad = l
		goto g
	}
	jh = *(*int32)(unsafe.Add(a, uint32(e)))
	cr = jh
cD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ji = int32(*(*uint8)(unsafe.Add(a, uint32(cr))))
	switch ji {
	case 0:
		goto n
	default:
	case 9, 10, 13, 32:
		goto cE
	}
	m.StepsLeft = b - 1
	Fn5655(m, e)
	a = m.M
	b = m.StepsLeft
	jj = m.ExcPending
	if jj != 0 {
		goto a
	}
	jk = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if jk != 0 {
		ad = l
		goto g
	}
	jl = *(*int32)(unsafe.Add(a, uint32(e)))
	jm = int32(*(*uint8)(unsafe.Add(a, uint32(jl))))
	cI = jm
	goto K
cE:
	fl = cr + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = fl
	cr = fl
	goto cD
bc:
	jo = *(*int32)(unsafe.Add(a, uint32(R)+28))
	cu = fm
	cv = fn
	fp = jo
	goto bf
bd:
	cs = 10
	goto be
bg:
	fs = 1
	ft = cw + fs
	*(*int32)(unsafe.Add(a, uint32(e))) = ft
	cw = ft
	cx = fs
	goto J
bh:
	cx = 0
	goto J
bk:
	bj = bi
cF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = *(*int32)(unsafe.Add(a, uint32(e)+16))
	B = *(*int32)(unsafe.Add(a, uint32(p)+24))
	bk = *(*int32)(unsafe.Add(a, uint32(p)+20))
	jz = int32(*(*uint8)(unsafe.Add(a, uint32(bj)+1)))
	if jz == 47 {
		goto cG
	}
	if bk < B {
		goto cH
	}
	if B <= 0 {
		goto cI
	}
	if 178956970 < uint32(B) {
		goto d
	}
	fB = 1
	cB = int32(uint32(B+fB)>>(uint(fB)%32)) + B
cJ:
	jJ = *(*int32)(unsafe.Add(a, uint32(p)+28))
	jK = *(*int32)(unsafe.Add(a, _consts[73]))
	m.StepsLeft = b - 1
	cC = m.T0[jK].(func(*base.Module, int32, int32) int32)(m, jJ, cB*12)
	a = m.M
	b = m.StepsLeft
	jL = m.ExcPending
	if jL != 0 {
		goto a
	}
	if cC == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = cB
	*(*int32)(unsafe.Add(a, uint32(p)+28)) = cC
	jM = *(*int32)(unsafe.Add(a, uint32(e)))
	jN = *(*int32)(unsafe.Add(a, uint32(p)+20))
	cD = jM
	cE = jN
	fC = cC
cK:
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = cE + 1
	fD = fC + cE*12
	fE = 0
	*(*int32)(unsafe.Add(a, uint32(fD)+8)) = fE
	*(*int64)(unsafe.Add(a, uint32(fD))) = 5
	jO = int32(*(*uint8)(unsafe.Add(a, uint32(cD))))
	if jO == fE {
		goto cL
	}
	fG = 0
cM:
	cF = cD
	cG = fG
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cG == 0 {
		goto cN
	}
	jP = int32(*(*uint8)(unsafe.Add(a, uint32(cF))))
	switch jP {
	case 0:
		goto c
	default:
	case 9, 10, 13, 32:
		goto cO
	}
cP:
	m.StepsLeft = b - 1
	Fn5655(m, e)
	a = m.M
	b = m.StepsLeft
	jR = m.ExcPending
	if jR != 0 {
		goto a
	}
	jS = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if jS != 0 {
		ad = l
		goto g
	}
	fM = *(*int32)(unsafe.Add(a, uint32(e)))
	fN = int32(*(*uint8)(unsafe.Add(a, uint32(fM))))
	if fN == 47 {
		bj = fM
		goto cF
	}
	cI = fN
	goto K
bj:
	fv = bi + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = fv
	bi = fv
	goto bi
Y:
	cH = fJ
	bl = fK
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cH == 0 {
		goto cQ
	}
	jQ = int32(*(*uint8)(unsafe.Add(a, uint32(bl))))
	fL = jQ - 9
	if base.B2i32(23 < uint32(fL))|base.B2i32(int32(1)<<(uint(fL)%32)&8388627 == 0) != 0 {
		goto cP
	}
	cH = 0
	bl = bl + 1
	goto Z
cL:
	fG = 1
	goto cM
aa:
	fJ = 1
	fK = fF
	goto Y
cG:
	if bk < B {
		goto cR
	}
	if B <= 0 {
		goto cS
	}
	if 178956970 < uint32(B) {
		goto d
	}
	fw = 1
	cy = int32(uint32(B+fw)>>(uint(fw)%32)) + B
cT:
	jB = *(*int32)(unsafe.Add(a, uint32(p)+28))
	jC = *(*int32)(unsafe.Add(a, _consts[73]))
	m.StepsLeft = b - 1
	cz = m.T0[jC].(func(*base.Module, int32, int32) int32)(m, jB, cy*12)
	a = m.M
	b = m.StepsLeft
	jD = m.ExcPending
	if jD != 0 {
		goto a
	}
	if cz == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = cy
	*(*int32)(unsafe.Add(a, uint32(p)+28)) = cz
	jE = *(*int32)(unsafe.Add(a, uint32(e)))
	jF = *(*int32)(unsafe.Add(a, uint32(p)+20))
	at = jE
	cA = jF
	fx = cz
cU:
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = cA + 1
	fy = fx + cA*12
	fz = 0
	*(*int32)(unsafe.Add(a, uint32(fy)+8)) = fz
	*(*int64)(unsafe.Add(a, uint32(fy))) = 6
	jG = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	if jG == fz {
		goto cV
	}
	fA = at + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = fA
	jH = int32(*(*uint8)(unsafe.Add(a, uint32(at)+1)))
	if jH == 0 {
		fF = fA
		goto aa
	}
	fJ = 0
	fK = at + 2
	goto Y
cR:
	jA = *(*int32)(unsafe.Add(a, uint32(p)+28))
	at = bj
	cA = bk
	fx = jA
	goto cU
cS:
	cy = 10
	goto cT
cV:
	fF = at
	goto aa
cH:
	jI = *(*int32)(unsafe.Add(a, uint32(p)+28))
	cD = bj
	cE = bk
	fC = jI
	goto cK
cI:
	cB = 10
	goto cJ
cN:
	fH = 1
	fI = cF + fH
	*(*int32)(unsafe.Add(a, uint32(e))) = fI
	cF = fI
	cG = fH
	goto X
cO:
	cG = 0
	goto X
cQ:
	*(*int32)(unsafe.Add(a, uint32(e))) = bl
	cH = 1
	goto Z
ca:
	W = *(*int32)(unsafe.Add(a, uint32(e)+16))
	fQ = *(*int32)(unsafe.Add(a, uint32(W)+20))
	aU = *(*int32)(unsafe.Add(a, uint32(W)+24))
	if fQ < aU {
		goto cW
	}
	if aU <= 0 {
		goto cX
	}
	if 178956970 < uint32(aU) {
		goto c
	}
	fR = 1
	cJ = int32(uint32(aU+fR)>>(uint(fR)%32)) + aU
cY:
	jY = *(*int32)(unsafe.Add(a, uint32(W)+28))
	jZ = *(*int32)(unsafe.Add(a, _consts[73]))
	m.StepsLeft = b - 1
	cK = m.T0[jZ].(func(*base.Module, int32, int32) int32)(m, jY, cJ*12)
	a = m.M
	b = m.StepsLeft
	j0 = m.ExcPending
	if j0 != 0 {
		goto a
	}
	if cK == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(W)+24)) = cJ
	*(*int32)(unsafe.Add(a, uint32(W)+28)) = cK
	j1 = *(*int32)(unsafe.Add(a, uint32(e)))
	j2 = *(*int32)(unsafe.Add(a, uint32(W)+20))
	cL = j1
	cM = j2
	fS = cK
cZ:
	*(*int32)(unsafe.Add(a, uint32(W)+20)) = cM + 1
	fT = fS + cM*12
	fU = 0
	*(*int32)(unsafe.Add(a, uint32(fT)+8)) = fU
	*(*int64)(unsafe.Add(a, uint32(fT))) = 5
	j3 = int32(*(*uint8)(unsafe.Add(a, uint32(cL))))
	cN = cL
	cO = base.B2i32(j3 == fU)
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cO == 0 {
		goto c0
	}
	j4 = int32(*(*uint8)(unsafe.Add(a, uint32(cN))))
	switch j4 {
	case 0, 47:
		goto c
	default:
	case 9, 10, 13, 32:
		goto c1
	}
	m.StepsLeft = b - 1
	Fn5655(m, e)
	a = m.M
	b = m.StepsLeft
	j5 = m.ExcPending
	if j5 != 0 {
		goto a
	}
	j6 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if j6 == 0 {
		goto b7
	}
	goto c
b9:
	fP = bm + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = fP
	bm = fP
	goto b8
cW:
	jX = *(*int32)(unsafe.Add(a, uint32(W)+28))
	cL = bm
	cM = fQ
	fS = jX
	goto cZ
cX:
	cJ = 10
	goto cY
c0:
	fV = 1
	fW = cN + fV
	*(*int32)(unsafe.Add(a, uint32(e))) = fW
	cN = fW
	cO = fV
	goto ab
c1:
	cO = 0
	goto ab
b5:
	aj = 0
	aC = aq
	goto h
b6:
	if aq != 256 {
		goto c2
	}
	ka = *(*int32)(unsafe.Add(a, uint32(d)+16))
	fZ = ka & 512
	f0 = 0
	f1 = base.B2i32(int32(uint32(fZ)>>9) == f0)
	f2 = 256
	if fZ == f0 {
		au = f1
		av = f2
		goto y
	}
	aj = f1
	aC = f2
	goto h
c2:
	fY = 1
	if aq != 0 {
		au = fY
		av = aq
		goto y
	}
	j9 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	au = fY
	av = j9 & 768
	goto y
o:
	kk = *(*int32)(unsafe.Add(a, _consts[72]))
	m.StepsLeft = b - 1
	c = m.T0[kk].(func(*base.Module, int32) int32)(m, 20)
	a = m.M
	b = m.StepsLeft
	kl = m.ExcPending
	if kl != 0 {
		goto a
	}
	if c == 0 {
		E = l0
		F = l1
		G = l2
		H = l
		I = h
		J = f
		K = i
		L = g
		N = s
		O = n
		P = k
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	hI = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = hI
	*(*int64)(unsafe.Add(a, uint32(c))) = hI
	f8 = 3
	f9 = base.I32_div_s(f6, int32(2))
	if f9 <= f8 {
		goto c3
	}
	ga = f9
c4:
	gb = ga + 1
	km = *(*int32)(unsafe.Add(a, _consts[72]))
	m.StepsLeft = b - 1
	gc = m.T0[km].(func(*base.Module, int32) int32)(m, gb<<4)
	a = m.M
	b = m.StepsLeft
	kn = m.ExcPending
	if kn != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = gc
	if gc == 0 {
		dh = l0
		di = l1
		dj = l2
		dk = c
		dl = l
		dm = h
		dn = f
		do = i
		dp = g
		dq = s
		dr = n
		ds = k
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = gb
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	aV = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if aV != 0 {
		goto c5
	}
c6:
	gd = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if gd&256 != 0 {
		goto c7
	}
c8:
	ge = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if ge <= 0 {
		goto c9
	}
	bo = 0
	ae = bo
	af = -1
	D = bo
	u = bo
	bp = ge
	X = bo
da:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)+28))
	aW = v + D*12
	kq = *(*int32)(unsafe.Add(a, uint32(aW)))
	switch kq - 1 {
	case 0:
		goto db
	case 1:
		ah = D
		bt = aW
		cZ = bp
		ax = X
		goto A
	case 2:
		c5 = D
		bv = aW
		c6 = X
		goto B
	case 3:
		cV = D
		br = aW
		cW = X
		goto C
	default:
		q = ae
		w = af
		x = D
		y = u
		r = X
	case 5:
		de = D
		df = X
		goto D
	case 6:
		cP = D
		cQ = aW
		cR = X
		goto E
	case 7:
		c9 = D
		da = X
		goto F
	}
e:
	gN = x + 1
	gO = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if gN < gO {
		ae = q
		af = w
		D = gN
		u = y
		bp = gO
		X = r
		goto da
	}
	if r != 0 {
		goto dc
	}
	k5 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	a4 = q
	gP = k5
dd:
	if gP&7 != 0 {
		goto de
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if gQ&65536 == 0 {
		goto df
	}
dg:
	dg = 1
	k6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if k6 <= 0 {
		Y = a4
		ai = dg
		goto i
	}
	gR = *(*int32)(unsafe.Add(a, uint32(c)+12))
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	if gS&1 != 0 {
		Y = a4
		ai = dg
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(gR))) = gS | 1
	Y = a4
	ai = dg
i:
	bx = *(*int32)(unsafe.Add(a, uint32(c)+12))
	k7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if k7 <= Y {
		dt = bx
		goto Q
	}
	gT = bx + Y<<4
	k8 = *(*int32)(unsafe.Add(a, uint32(gT)))
	*(*int32)(unsafe.Add(a, uint32(gT))) = k8 | 2
	if ai == 0 {
		goto dh
	}
di:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = c
	aj = au
	aC = av
	goto h
c3:
	ga = f8
	goto c4
c5:
	*(*int32)(unsafe.Add(a, uint32(c))) = aV
	if aV == 0 {
		goto dj
	}
	ko = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = ko + 1
dj:
	goto c6
c7:
	kp = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = kp | 32768
	goto c8
c9:
	a4 = 0
	gP = gd
	goto dd
D:
	if u != 0 {
		goto ac
	}
	gM = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if gM&65536 != 0 {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = gM | 65536
ac:
	q = ae
	w = af
	x = de
	y = 1
	r = df
	goto e
b:
	k4 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	dt = k4
	goto Q
F:
	gH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if gH < a3 {
		goto dk
	}
	if a3 <= 0 {
		goto dl
	}
	if 134217727 < uint32(a3) {
		goto b
	}
	gI = 1
	db = int32(uint32(a3+gI)>>(uint(gI)%32)) + a3
dm:
	k0 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	k1 = *(*int32)(unsafe.Add(a, _consts[73]))
	m.StepsLeft = b - 1
	dc = m.T0[k1].(func(*base.Module, int32, int32) int32)(m, k0, db<<4)
	a = m.M
	b = m.StepsLeft
	k2 = m.ExcPending
	if k2 != 0 {
		goto a
	}
	if dc == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = db
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = dc
	k3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aB = k3
	gJ = dc
dn:
	gK = 1
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aB + gK
	dd = gJ + aB<<4
	*(*int32)(unsafe.Add(a, uint32(dd)+12)) = gK
	*(*int64)(unsafe.Add(a, uint32(dd)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(dd))) = u
	gL = 0
	if gL <= aB {
		q = aB
		w = aB
		x = c9
		y = gL
		r = da
		goto e
	}
	goto b
B:
	kS = *(*int32)(unsafe.Add(a, uint32(bv)+8))
	kT = *(*int32)(unsafe.Add(a, uint32(bv)+4))
	gC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if gC < a2 {
		goto do
	}
	if a2 <= 0 {
		goto dp
	}
	if 134217727 < uint32(a2) {
		goto b
	}
	gD = 1
	c7 = int32(uint32(a2+gD)>>(uint(gD)%32)) + a2
dq:
	kV = *(*int32)(unsafe.Add(a, uint32(c)+12))
	kW = *(*int32)(unsafe.Add(a, _consts[73]))
	m.StepsLeft = b - 1
	c8 = m.T0[kW].(func(*base.Module, int32, int32) int32)(m, kV, c7<<4)
	a = m.M
	b = m.StepsLeft
	kX = m.ExcPending
	if kX != 0 {
		goto a
	}
	if c8 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c7
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c8
	kY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aA = kY
	gE = c8
dr:
	gF = 1
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aA + gF
	bw = gE + aA<<4
	*(*int32)(unsafe.Add(a, uint32(bw)+12)) = gF
	*(*int32)(unsafe.Add(a, uint32(bw)+8)) = kS
	*(*int32)(unsafe.Add(a, uint32(bw)+4)) = kT
	*(*int32)(unsafe.Add(a, uint32(bw))) = u
	gG = 0
	if aA < gG {
		goto b
	}
	q = aA
	w = aA
	x = c5
	y = gG
	r = c6
	goto e
ds:
	c5 = ag
	bv = v + 24
	c6 = j
	goto B
dt:
	c5 = j
	bv = v + 12
	c6 = j
	goto B
A:
	gq = *(*int32)(unsafe.Add(a, uint32(bt)+4))
	gr = *(*int32)(unsafe.Add(a, uint32(bt)+8))
	if gq|gr == 0 {
		goto du
	}
	gx = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if gx < a1 {
		goto dv
	}
	if a1 <= 0 {
		goto dw
	}
	if 134217727 < uint32(a1) {
		goto b
	}
	gy = 1
	c3 = int32(uint32(a1+gy)>>(uint(gy)%32)) + a1
dx:
	kO = *(*int32)(unsafe.Add(a, uint32(c)+12))
	kP = *(*int32)(unsafe.Add(a, _consts[73]))
	m.StepsLeft = b - 1
	c4 = m.T0[kP].(func(*base.Module, int32, int32) int32)(m, kO, c3<<4)
	a = m.M
	b = m.StepsLeft
	kQ = m.ExcPending
	if kQ != 0 {
		goto a
	}
	if c4 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c3
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c4
	kR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	az = kR
	gz = c4
dy:
	gA = 1
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = az + gA
	bu = gz + az<<4
	*(*int32)(unsafe.Add(a, uint32(bu)+12)) = gA
	*(*int32)(unsafe.Add(a, uint32(bu)+8)) = gr
	*(*int32)(unsafe.Add(a, uint32(bu)+4)) = gq
	*(*int32)(unsafe.Add(a, uint32(bu))) = u
	gB = 0
	if az < gB {
		goto b
	}
	q = az
	w = az
	x = ah
	y = gB
	r = ax
	goto e
dz:
	ah = ag
	bt = v + 24
	cZ = gg
	ax = j
	goto A
dA:
	ah = j
	bt = v + 12
	cZ = bp
	ax = j
	goto A
C:
	kz = *(*int32)(unsafe.Add(a, uint32(br)+8))
	kA = *(*int32)(unsafe.Add(a, uint32(br)+4))
	gl = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if gl < aY {
		goto dB
	}
	if aY <= 0 {
		goto dC
	}
	if 134217727 < uint32(aY) {
		goto b
	}
	gm = 1
	cX = int32(uint32(aY+gm)>>(uint(gm)%32)) + aY
dD:
	kC = *(*int32)(unsafe.Add(a, uint32(c)+12))
	kD = *(*int32)(unsafe.Add(a, _consts[73]))
	m.StepsLeft = b - 1
	cY = m.T0[kD].(func(*base.Module, int32, int32) int32)(m, kC, cX<<4)
	a = m.M
	b = m.StepsLeft
	kE = m.ExcPending
	if kE != 0 {
		goto a
	}
	if cY == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = cX
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = cY
	kF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aZ = kF
	gn = cY
dE:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aZ + 1
	bs = gn + aZ<<4
	*(*int32)(unsafe.Add(a, uint32(bs)+12)) = 2
	*(*int32)(unsafe.Add(a, uint32(bs)+8)) = kz
	*(*int32)(unsafe.Add(a, uint32(bs)+4)) = kA
	*(*int32)(unsafe.Add(a, uint32(bs))) = u | 8
	gp = 0
	if aZ < gp {
		goto b
	}
	q = aZ
	w = -1
	x = cV
	y = gp
	r = cW
	goto e
dF:
	cV = ag
	br = v + 24
	cW = j
	goto C
dG:
	cV = j
	br = v + 12
	cW = j
	goto C
E:
	kt = *(*int32)(unsafe.Add(a, uint32(cQ)+4))
	gh = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if gh < aX {
		goto dH
	}
	if aX <= 0 {
		goto dI
	}
	if 134217727 < uint32(aX) {
		goto b
	}
	gi = 1
	cS = int32(uint32(aX+gi)>>(uint(gi)%32)) + aX
dJ:
	kv = *(*int32)(unsafe.Add(a, uint32(c)+12))
	kw = *(*int32)(unsafe.Add(a, _consts[73]))
	m.StepsLeft = b - 1
	cT = m.T0[kw].(func(*base.Module, int32, int32) int32)(m, kv, cS<<4)
	a = m.M
	b = m.StepsLeft
	kx = m.ExcPending
	if kx != 0 {
		goto a
	}
	if cT == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = cS
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = cT
	ky = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aw = ky
	gj = cT
dK:
	gk = 1
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aw + gk
	bq = gj + aw<<4
	*(*int32)(unsafe.Add(a, uint32(bq)+12)) = gk
	*(*int32)(unsafe.Add(a, uint32(bq)+8)) = kt
	cU = 0
	*(*int32)(unsafe.Add(a, uint32(bq)+4)) = cU
	*(*int32)(unsafe.Add(a, uint32(bq))) = u
	if aw < cU {
		goto b
	}
	q = aw
	w = aw
	x = cP
	y = cU
	r = cR
	goto e
db:
	if D != 0 {
		goto b
	}
	gf = 0
	if bp < 2 {
		Y = ae
		ai = gf
		goto i
	}
	j = 1
	kr = *(*int32)(unsafe.Add(a, uint32(v)+12))
	switch kr - j {
	case 0:
		goto b
	case 1:
		goto dA
	case 2:
		goto dt
	case 3:
		goto dG
	default:
	case 5:
		de = j
		df = j
		goto D
	case 6:
		goto dL
	case 7:
		c9 = j
		da = j
		goto F
	}
	gg = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if gg < 3 {
		Y = ae
		ai = gf
		goto i
	}
	ag = 2
	ks = *(*int32)(unsafe.Add(a, uint32(v)+24))
	switch ks - 1 {
	case 0:
		goto b
	case 1:
		goto dz
	case 2:
		goto ds
	case 3:
		goto dF
	default:
		q = ae
		w = af
		x = ag
		y = u
		r = j
		goto e
	case 5:
		de = ag
		df = j
		goto D
	case 6:
	case 7:
		c9 = ag
		da = j
		goto F
	}
	cP = ag
	cQ = v + 24
	cR = j
	goto E
dL:
	cP = j
	cQ = v + 12
	cR = j
	goto E
dH:
	ku = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aw = gh
	gj = ku
	goto dK
dI:
	cS = 4
	goto dJ
dB:
	kB = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aZ = gl
	gn = kB
	goto dE
dC:
	cX = 4
	goto dD
du:
	if base.B2i32(u == 0)|base.B2i32(cZ != ah+1) != 0 {
		q = ae
		w = af
		x = ah
		y = u
		r = ax
		goto e
	}
	kG = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = kG | 16384
	gs = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if gs < a0 {
		goto dM
	}
	if a0 <= 0 {
		goto dN
	}
	if 134217727 < uint32(a0) {
		goto b
	}
	gt = 1
	c0 = int32(uint32(a0+gt)>>(uint(gt)%32)) + a0
dO:
	kI = *(*int32)(unsafe.Add(a, uint32(c)+12))
	kJ = *(*int32)(unsafe.Add(a, _consts[73]))
	m.StepsLeft = b - 1
	c1 = m.T0[kJ].(func(*base.Module, int32, int32) int32)(m, kI, c0<<4)
	a = m.M
	b = m.StepsLeft
	kK = m.ExcPending
	if kK != 0 {
		goto a
	}
	if c1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c1
	kL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ay = kL
	c2 = c1
dP:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ay + 1
	gu = c2 + ay<<4
	*(*int64)(unsafe.Add(a, uint32(gu)+8)) = 429496729600
	*(*int64)(unsafe.Add(a, uint32(gu))) = 17
	if ay < 0 {
		goto b
	}
	gv = 0
	if af == -1 {
		goto dQ
	}
	gw = c2 + af<<4
	kM = *(*int32)(unsafe.Add(a, uint32(gw)))
	*(*int32)(unsafe.Add(a, uint32(gw))) = kM | 32
	q = ay
	w = -1
	x = ah
	y = gv
	r = ax
	goto e
dM:
	kH = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ay = gs
	c2 = kH
	goto dP
dN:
	c0 = 4
	goto dO
dQ:
	q = ay
	w = -1
	x = ah
	y = gv
	r = ax
	goto e
dv:
	kN = *(*int32)(unsafe.Add(a, uint32(c)+12))
	az = gx
	gz = kN
	goto dy
dw:
	c3 = 4
	goto dx
do:
	kU = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aA = gC
	gE = kU
	goto dr
dp:
	c7 = 4
	goto dq
dk:
	kZ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aB = gH
	gJ = kZ
	goto dn
dl:
	db = 4
	goto dm
dc:
	Y = q
	ai = 0
	goto i
de:
	Y = a4
	ai = 1
	goto i
df:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = gQ | 65536
	goto dg
dh:
	k9 = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = k9 | 4
	goto di
b1:
	lc = *(*int32)(unsafe.Add(a, _consts[71]))
	m.StepsLeft = b - 1
	m.T0[lc].(func(*base.Module, int32))(m, dt)
	a = m.M
	b = m.StepsLeft
	ld = m.ExcPending
	if ld != 0 {
		goto a
	}
	goto b2
b3:
	m.StepsLeft = b - 1
	Fn5501(m, gU)
	a = m.M
	b = m.StepsLeft
	le = m.ExcPending
	if le != 0 {
		goto a
	}
	goto b4
bQ:
	bB = aD
	goto P
bR:
	bB = aD
	goto P
bS:
	ak = by
	du = gW
dR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gX = ak + 12
	md = *(*int64)(unsafe.Add(a, uint32(gX)))
	*(*int64)(unsafe.Add(a, uint32(ak))) = md
	gY = ak + 20
	li = *(*int32)(unsafe.Add(a, uint32(gY)))
	lj = *(*int32)(unsafe.Add(a, uint32(ak+32)))
	*(*int32)(unsafe.Add(a, uint32(gY))) = lj
	*(*int32)(unsafe.Add(a, uint32(ak+8))) = li
	gZ = ak + 24
	me = *(*int64)(unsafe.Add(a, uint32(gZ)))
	*(*int64)(unsafe.Add(a, uint32(gX))) = me
	dv = du + 2
	if bz&-2 != dv {
		ak = gZ
		du = dv
		goto dR
	}
	if bz&1 == 0 {
		bA = bz
		goto O
	}
	g0 = dv
	g1 = du + 3
	goto bT
bU:
	if a5 <= 0 {
		goto dS
	}
	if 178956970 < uint32(a5) {
		E = l0
		F = l1
		G = l2
		H = l
		I = h
		J = f
		K = i
		L = g
		N = s
		O = n
		P = k
		goto f
	}
	g5 = 1
	dw = int32(uint32(a5+g5)>>(uint(g5)%32)) + a5
dT:
	ll = *(*int32)(unsafe.Add(a, uint32(d)+28))
	lm = *(*int32)(unsafe.Add(a, _consts[73]))
	m.StepsLeft = b - 1
	g6 = m.T0[lm].(func(*base.Module, int32, int32) int32)(m, ll, dw*12)
	a = m.M
	b = m.StepsLeft
	ln = m.ExcPending
	if ln != 0 {
		goto a
	}
	if g6 == 0 {
		E = l0
		F = l1
		G = l2
		H = l
		I = h
		J = f
		K = i
		L = g
		N = s
		O = n
		P = k
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = dw
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = g6
	lo = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aE = lo
	goto bV
dS:
	dw = 10
	goto dT
bW:
	lp = *(*int32)(unsafe.Add(a, uint32(d)+28))
	hi = lp
	goto bY
bZ:
	lw = *(*int32)(unsafe.Add(a, _consts[71]))
	m.StepsLeft = b - 1
	m.T0[lw].(func(*base.Module, int32))(m, s)
	a = m.M
	b = m.StepsLeft
	lx = m.ExcPending
	if lx != 0 {
		goto a
	}
	goto b0
bF:
	*(*int32)(unsafe.Add(a, uint32(n))) = l
	al = l0
	aF = l1
	aG = l2
	a6 = h
	aH = f
	aI = i
	S = g
	aJ = k
	goto m
bH:
	hl = *(*int32)(unsafe.Add(a, uint32(bE)+12))
	if hl != 0 {
		goto dU
	}
dV:
	hm = *(*int32)(unsafe.Add(a, uint32(bE)))
	if hm != 0 {
		goto dW
	}
dX:
	lB = *(*int32)(unsafe.Add(a, _consts[71]))
	m.StepsLeft = b - 1
	m.T0[lB].(func(*base.Module, int32))(m, bE)
	a = m.M
	b = m.StepsLeft
	lC = m.ExcPending
	if lC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(bD)+32)) = 0
	goto bI
dU:
	ly = *(*int32)(unsafe.Add(a, _consts[71]))
	m.StepsLeft = b - 1
	m.T0[ly].(func(*base.Module, int32))(m, hl)
	a = m.M
	b = m.StepsLeft
	lz = m.ExcPending
	if lz != 0 {
		goto a
	}
	goto dV
dW:
	m.StepsLeft = b - 1
	Fn5501(m, hm)
	a = m.M
	b = m.StepsLeft
	lA = m.ExcPending
	if lA != 0 {
		goto a
	}
	goto dX
bm:
	m.StepsLeft = b - 1
	Fn5649(m, H)
	a = m.M
	b = m.StepsLeft
	lD = m.ExcPending
	if lD != 0 {
		goto a
	}
	goto bn
bo:
	lG = *(*int32)(unsafe.Add(a, _consts[71]))
	m.StepsLeft = b - 1
	m.T0[lG].(func(*base.Module, int32))(m, aI)
	a = m.M
	b = m.StepsLeft
	lH = m.ExcPending
	if lH != 0 {
		goto a
	}
	lI = *(*int32)(unsafe.Add(a, uint32(S)+16))
	hp = lI
	goto bp
dY:
	m.StepsLeft = b - 1
	lV = Fn5841(m, Z, a7)
	a = m.M
	b = m.StepsLeft
	lW = m.ExcPending
	if lW != 0 {
		goto a
	}
	goto H
aj:
	dQ = *(*int32)(unsafe.Add(a, uint32(a7)+8))
	hr = 8576377
	if dQ == hr {
		goto dZ
	}
	if dQ == 0 {
		goto d0
	}
	dR = dQ
	dS = hr
d1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hs = int32(*(*uint8)(unsafe.Add(a, uint32(dR))))
	lU = int32(*(*uint8)(unsafe.Add(a, uint32(dS))))
	if hs != lU {
		goto d2
	}
	ht = 1
	if hs != 0 {
		dR = dR + ht
		dS = dS + ht
		goto d1
	}
	bF = 1
G:
	if bF != 0 {
		goto dY
	}
	goto ak
dZ:
	bF = 1
	goto G
d0:
	bF = 0
	goto G
d2:
	bF = 0
	goto G
al:
	bG = 1
	goto q
am:
	bG = 0
	goto q
ao:
	bG = 0
	goto q
ap:
	bH = 1
	goto r
aq:
	bH = 0
	goto r
as:
	bH = 0
	goto r
}
func Fn6320(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var id, be, uW, uX, b, uY, cP, uZ, ie, u0, u1, u2, ig, u3, ih, ii int32
	var ij, u4, u5, ik, u6, u7, il, im, u8, u9, va, vb, in, e0, e1, al int32
	var vc, vd, ve, vf, vg, vh, e2, io, ip, vi, e3, e4, vj, iq, ir, dH int32
	var e5, vk, vl, vm, is, vn, e6, it, dI, vo, iu, vp, dJ, vq, iv, vr int32
	var iw, vs, vt, vu, ix, dK, vv, iy, vw, iz, vx, vy, iA, vz, iB, vA int32
	var iC, vB, aT, iD, iE, am, vC, vD, vE, vF, vG, vH, iF, vI, vJ, vK int32
	var e7, e8, vL, iG, e9, vM, vN, iH, vO, vP, iI, vQ, vR, cs, iJ, cQ int32
	var vS, cR, iK, vT, iL, vU, iM, vV, iN, vW, iO, iP, vX, iQ, iR, iS int32
	var iT, iU, vY, iV, vZ, v0, aU, iW, iX, an, v1, v2, v3, v4, v5, v6 int32
	var iY, v7, v8, iZ, i0, v9, wa, i1, wb, i2, wc, i3, wd, i4, we, i5 int32
	var wf, i6, dL, wg, wh, wi, i7, wj, wk, wl, wm, i8, wn, wo, wp, i9 int32
	var wq, wr, ws, ja, jb, wt, jc, jd, je, jf, jg, wu, jh, wv, ww, wx int32
	var fa, wy, ji, jj, wz, wA, jk, wB, wC, wD, wE, wF, jl, wG, wH, Z int32
	var bN, bO, dM, wI, wJ, fb, jm, jn, fc, jo, wK, fd, wL, fe, jp, ff int32
	var jq, wM, wN, fg, fh, jr, fi, js, wO, wP, jt, bP, ct, cu, fj, ju int32
	var bQ, jv, jw, jx, jy, jz, jA, wQ, dN, cS, Q, wR, cT, wS, cU, wT int32
	var cV, cW, wU, jB, wV, dO, wW, wX, wY, wZ, jC, w0, dP, w1, w2, w3 int32
	var w4, jD, w5, dQ, w6, w7, w8, w9, jE, xa, dR, xb, xc, xd, xe, jF int32
	var jG, jH, bR, jI, jJ, jK, jL, jM, xf, xg, xh, xi, xj, jN, q, r int32
	var s, xk, jO, xl, jP, xm, jQ, xn, jR, xo, jS, xp, jT, xq, jU, xr int32
	var jV, xs, jW, xt, jX, xu, jY, xv, jZ, xw, j0, xx, j1, xy, j2, xz int32
	var j3, xA, j4, xB, j5, xC, j6, xD, fk, dS, fl, ao, j7, fm, xE, bf int32
	var aV, xF, ap, j8, xG, xH, j9, xI, xJ, ka, xK, xL, kb, xM, xN, kc int32
	var xO, xP, kd, xQ, xR, ke, kf, xS, xT, kg, kh, fn, bg, bh, dT, xU int32
	var xV, fo, xW, ki, xX, fp, xY, xZ, fq, x0, x1, fr, x2, x3, fs, x4 int32
	var x5, ft, x6, x7, bi, kj, x8, kk, kl, km, kn, bS, x9, ko, fu, dU int32
	var ya, yb, yc, yd, fv, ye, yf, kp, yg, yh, aa, bT, bU, dV, yi, yj int32
	var fw, kq, kr, fx, ks, yk, fy, yl, fz, kt, fA, ku, ym, yn, fB, fC int32
	var kv, fD, kw, yo, yp, kx, bV, cv, cw, fE, ky, bW, kz, kA, kB, kC int32
	var kD, kE, yq, dW, cX, R, yr, cY, ys, cZ, yt, c0, c1, yu, kF, yv int32
	var dX, yw, yx, yy, yz, kG, yA, dY, yB, yC, yD, yE, kH, yF, dZ, yG int32
	var yH, yI, yJ, kI, yK, d0, yL, yM, yN, yO, kJ, kK, kL, bX, kM, kN int32
	var kO, kP, kQ, yP, yQ, yR, yS, yT, kR, t, u, v, yU, kS, yV, kT int32
	var yW, kU, yX, kV, yY, kW, yZ, kX, y0, kY, y1, kZ, y2, k0, y3, k1 int32
	var y4, k2, y5, k3, y6, k4, y7, k5, y8, k6, y9, k7, za, k8, zb, k9 int32
	var zc, la, zd, fF, d1, fG, aq, lb, fH, ze, bj, aW, zf, ar, lc, zg int32
	var zh, ld, zi, zj, le, zk, zl, lf, zm, zn, lg, zo, zp, lh, zq, zr int32
	var li, lj, zs, zt, lk, ll, fI, bk, bl, d2, zu, zv, fJ, zw, lm, zx int32
	var fK, zy, zz, fL, zA, zB, fM, zC, zD, fN, zE, zF, fO, zG, zH, bm int32
	var ln, zI, f, lo, lp, lq, zJ, zK, lr, zL, zM, ls, lt, zN, zO, zP int32
	var zQ, lu, lv, lw, as, zR, zS, zT, zU, zV, zW, lx, zX, zY, fP, ly int32
	var lz, c2, zZ, z0, z1, z2, aX, z3, z4, fQ, z5, ab, bY, d3, z6, z7 int32
	var fR, lA, lB, fS, lC, z8, fT, z9, fU, lD, fV, lE, Aa, Ab, fW, fX int32
	var lF, fY, lG, Ac, Ad, lH, bZ, cx, cy, fZ, lI, b0, lJ, lK, lL, lM int32
	var lN, lO, Ae, d4, c3, S, Af, c4, Ag, c5, Ah, c6, c7, Ai, lP, Aj int32
	var d5, Ak, Al, Am, An, lQ, Ao, d6, Ap, Aq, Ar, As, lR, At, d7, Au int32
	var Av, Aw, Ax, lS, Ay, d8, Az, AA, AB, AC, lT, lU, lV, b1, lW, lX int32
	var lY, lZ, l2, AD, AE, AF, AG, AH, l3, w, x, y, AI, l4, AJ, l5 int32
	var AK, l6, AL, l7, AM, l8, AN, l9, AO, ma, AP, mb, AQ, mc, AR, md int32
	var AS, me, AT, mf, AU, mg, AV, mh, AW, mi, AX, mj, AY, mk, AZ, ml int32
	var A0, mm, A1, f0, d9, f1, at, mn, f2, A2, bn, aY, A3, au, mo, A4 int32
	var A5, mp, A6, A7, mq, A8, A9, mr, Ba, Bb, ms, Bc, Bd, mt, Be, Bf int32
	var mu, mv, Bg, Bh, mw, mx, f3, bo, bp, ea, Bi, Bj, f4, Bk, my, Bl int32
	var f5, Bm, Bn, f6, Bo, Bp, f7, Bq, Br, f8, Bs, Bt, f9, Bu, Bv, bq int32
	var mz, Bw, g, mA, mB, mC, Bx, By, mD, Bz, BA, mE, mF, BB, BC, BD int32
	var BE, mG, mH, mI, av, BF, BG, BH, BI, BJ, BK, mJ, BL, BM, ga, mK int32
	var mL, BN, BO, BP, c8, eb, mM, mN, BQ, BR, gb, BS, BT, mO, BU, BV int32
	var ac, b2, b3, ec, BW, BX, gc, mP, mQ, gd, mR, BY, ge, BZ, gf, mS int32
	var gg, mT, B0, B1, gh, gi, mU, gj, mV, B2, B3, mW, b4, cz, cA, gk int32
	var mX, b5, mY, mZ, m0, m1, m2, m3, B4, ed, c9, T, B5, da, B6, db int32
	var B7, dc, dd, B8, m4, B9, ee, Ca, Cb, Cc, Cd, m5, Ce, ef, Cf, Cg int32
	var Ch, Ci, m6, Cj, eg, Ck, Cl, Cm, Cn, m7, Co, eh, Cp, Cq, Cr, Cs int32
	var m8, m9, na, b6, nb, nc, nd, ne, nf, Ct, Cu, Cv, Cw, Cx, ng, z int32
	var A, B, Cy, nh, Cz, ni, CA, nj, CB, nk, CC, nl, CD, nm, CE, nn int32
	var CF, no, CG, np, CH, nq, CI, nr, CJ, ns, CK, nt, CL, nu, CM, nv int32
	var CN, nw, CO, nx, CP, ny, CQ, nz, CR, gl, ei, gm, aw, nA, gn, CS int32
	var br, aZ, CT, ax, nB, CU, CV, nC, CW, CX, nD, CY, CZ, nE, C0, C1 int32
	var nF, C2, C3, nG, C4, C5, nH, nI, C6, C7, nJ, nK, gp, bs, bt, ej int32
	var C8, C9, gq, Da, nL, Db, gr, Dc, Dd, gs, De, Df, gt, Dg, Dh, gu int32
	var Di, Dj, gv, Dk, Dl, bu, nM, Dm, Dn, Do, de, nN, ek, Dp, Dq, nO int32
	var Dr, Ds, ad, b7, b8, el, Dt, Du, gw, nP, nQ, gx, nR, Dv, gy, Dw int32
	var gz, nS, gA, nT, Dx, Dy, gB, gC, nU, gD, nV, Dz, DA, nW, b9, cB int32
	var cC, gE, nX, ca, nY, nZ, n0, n1, n2, n3, DB, em, df, U, DC, dg int32
	var DD, dh, DE, di, dj, DF, n4, DG, en, DH, DI, DJ, DK, n5, DL, eo int32
	var DM, DN, DO, DP, n6, DQ, ep, DR, DS, DT, DU, n7, DV, eq, DW, DX int32
	var DY, DZ, n8, n9, oa, cb, ob, oc, od, oe, of, D0, D1, D2, D3, D4 int32
	var og, C, D, E, D5, oh, D6, oi, D7, oj, D8, ok, D9, ol, Ea, om int32
	var Eb, on, Ec, oo, Ed, op, Ee, oq, Ef, or, Eg, os, Eh, ot, Ei, ou int32
	var Ej, ov, Ek, ow, El, ox, Em, oy, En, oz, Eo, gF, er, gG, ay, oA int32
	var gH, Ep, bv, a0, Eq, az, oB, Er, Es, oC, Et, Eu, oD, Ev, Ew, oE int32
	var Ex, Ey, oF, Ez, EA, oG, EB, EC, oH, oI, ED, EE, oJ, oK, gI, bw int32
	var bx, es, EF, EG, gJ, EH, oL, EI, gK, EJ, EK, gL, EL, EM, gM, EN int32
	var EO, gN, EP, EQ, gO, ER, ES, by, oM, h, oN, oO, oP, ET, EU, oQ int32
	var EV, EW, oR, oS, EX, EY, EZ, E0, oT, oU, oV, aA, E1, E2, E3, E4 int32
	var E5, E6, oW, E7, E8, E9, oX, gP, dk, oY, oZ, o0, Fa, o1, Fb, Fc int32
	var Fd, o2, Fe, Ff, ae, cc, cd, et, Fg, Fh, gQ, o3, o4, gR, o5, Fi int32
	var gS, Fj, gT, o6, gU, o7, Fk, Fl, gV, gW, o8, gX, o9, Fm, Fn, pa int32
	var ce, cD, cE, gY, pb, cf, pc, pd, pe, pf, pg, ph, Fo, eu, dl, V int32
	var Fp, dm, Fq, dn, Fr, do, dp, Fs, pi, Ft, ev, Fu, Fv, Fw, Fx, pj int32
	var Fy, ew, Fz, FA, FB, FC, pk, FD, ex, FE, FF, FG, FH, pl, FI, ey int32
	var FJ, FK, FL, FM, pm, pn, po, cg, pp, pq, pr, ps, pt, FN, FO, FP int32
	var FQ, FR, pu, F, G, H, FS, pv, FT, pw, FU, px, FV, py, FW, pz int32
	var FX, pA, FY, pB, FZ, pC, F0, pD, F1, pE, F2, pF, F3, pG, F4, pH int32
	var F5, pI, F6, pJ, F7, pK, F8, pL, F9, pM, Ga, pN, Gb, gZ, ez, g0 int32
	var aB, pO, g1, Gc, bz, a1, Gd, aC, pP, Ge, Gf, pQ, Gg, Gh, pR, Gi int32
	var Gj, pS, Gk, Gl, pT, Gm, Gn, pU, Go, Gp, pV, pW, Gq, Gr, pX, pY int32
	var g2, bA, bB, eA, Gs, Gt, g3, Gu, pZ, Gv, g4, Gw, Gx, g5, Gy, Gz int32
	var g6, GA, GB, g7, GC, GD, g8, GE, GF, bC, p0, GG, GH, GI, dq, p1 int32
	var eB, GJ, GK, p2, GL, GM, af, ch, ci, eC, GN, GO, g9, p3, p4, ha int32
	var p5, GP, hb, GQ, hc, p6, hd, p7, GR, GS, he, hf, p8, hg, p9, GT int32
	var GU, qa, cj, cF, cG, hh, qb, ck, qc, qd, qe, qf, qg, qh, GV, eD int32
	var dr, W, GW, ds, GX, dt, GY, du, dv, GZ, qi, G0, eE, G1, G2, G3 int32
	var G4, qj, G5, eF, G6, G7, G8, G9, qk, Ha, eG, Hb, Hc, Hd, He, ql int32
	var Hf, eH, Hg, Hh, Hi, Hj, qm, qn, qo, cl, qp, qq, qr, qs, qt, Hk int32
	var Hl, Hm, Hn, Ho, qu, I, J, K, Hp, qv, Hq, qw, Hr, qx, Hs, qy int32
	var Ht, qz, Hu, qA, Hv, qB, Hw, qC, Hx, qD, Hy, qE, Hz, qF, HA, qG int32
	var HB, qH, HC, qI, HD, qJ, HE, qK, HF, qL, HG, qM, HH, qN, HI, hi int32
	var eI, hj, aD, qO, hk, HJ, bD, a2, HK, aE, qP, HL, HM, qQ, HN, HO int32
	var qR, HP, HQ, qS, HR, HS, qT, HT, HU, qU, HV, HW, qV, qW, HX, HY int32
	var qX, qY, hl, bE, bF, eJ, HZ, H0, hm, H1, qZ, H2, hn, H3, H4, ho int32
	var H5, H6, hp, H7, H8, hq, H9, Ia, hr, Ib, Ic, bG, q0, i, q1, q2 int32
	var q3, Id, Ie, q4, If, Ig, q5, q6, Ih, Ii, Ij, Ik, q7, q8, q9, aF int32
	var Il, Im, In, Io, Ip, Iq, ra, Ir, Is, It, rb, hs, dw, rc, rd, re int32
	var Iu, rf, Iv, Iw, Ix, rg, Iy, Iz, ag, cm, cn, eK, IA, IB, ht, rh int32
	var ri, hu, rj, IC, hv, ID, hw, rk, hx, rl, IE, IF, hy, hz, rm, hA int32
	var rn, IG, IH, ro, co, cH, cI, hB, rp, cp, rq, rr, rs, rt, ru, rv int32
	var II, eL, dx, X, IJ, dy, IK, dz, IL, dA, dB, IM, rw, IN, eM, IO int32
	var IP, IQ, IR, rx, IS, eN, IT, IU, IV, IW, ry, IX, eO, IY, IZ, I0 int32
	var I1, rz, I2, eP, I3, I4, I5, I6, rA, rB, rC, cq, rD, rE, rF, rG int32
	var rH, I7, I8, I9, Ja, Jb, rI, L, N, O, Jc, rJ, Jd, rK, Je, rL int32
	var Jf, rM, Jg, rN, Jh, rO, Ji, rP, Jj, rQ, Jk, rR, Jl, rS, Jm, rT int32
	var Jn, rU, Jo, rV, Jp, rW, Jq, rX, Jr, rY, Js, rZ, Jt, r0, Ju, r1 int32
	var Jv, hC, eQ, hD, aG, r2, hE, Jw, bH, a3, Jx, aH, r3, Jy, Jz, r4 int32
	var JA, JB, r5, JC, JD, r6, JE, JF, r7, JG, JH, r8, JI, JJ, r9, sa int32
	var JK, JL, sb, sc, hF, bI, bJ, eR, JM, JN, hG, JO, sd, JP, hH, JQ int32
	var JR, hI, JS, JT, hJ, JU, JV, hK, JW, JX, hL, JY, JZ, bK, se, J0 int32
	var J1, J2, sf, a4, sg, sh, aI, J3, J4, J5, J6, J7, J8, si, J9, Ka int32
	var hM, sj, Kb, Kc, sk, Kd, Ke, Kf, hN, Kg, a5, sl, sm, aJ, Kh, Ki int32
	var Kj, Kk, Kl, Km, sn, Kn, Ko, Kp, eS, dC, cJ, Kq, Kr, Y, ah, c int32
	var so, Ks, Kt, Ku, Kv, hO, Kw, Kx, sp, sq, cK, Ky, sr, Kz, ss, KA int32
	var st, KB, KC, KD, KE, su, KF, KG, hP, KH, sv, KI, a6, j, sw, sx int32
	var sy, KJ, KK, sz, KL, KM, sA, sB, KN, KO, KP, KQ, sC, sD, sE, aK int32
	var KR, KS, KT, KU, KV, KW, sF, KX, KY, KZ, hQ, K0, sG, K1, K2, a7 int32
	var k, sH, sI, sJ, K3, K4, sK, K5, K6, sL, sM, K7, K8, K9, La, sN int32
	var sO, sP, aL, Lb, Lc, Ld, Le, Lf, Lg, sQ, Lh, Li, Lj, sR, Lk, Ll int32
	var Lm, hR, Ln, sS, Lo, Lp, a8, l, sT, sU, sV, Lq, Lr, sW, Ls, Lt int32
	var sX, sY, Lu, Lv, Lw, Lx, sZ, s0, s1, aM, Ly, Lz, LA, LB, LC, LD int32
	var s2, LE, LF, LG, hS, dD, s3, LH, s4, eT, s5, aN, hT, s6, dE, ai int32
	var LI, LJ, LK, hU, hV, bL, s7, LL, s8, LM, s9, LN, ta, LO, tb, LP int32
	var tc, LQ, td, LR, te, LS, bM, tf, eU, hW, cL, LT, tg, LU, th, ti int32
	var LV, tj, tk, LW, tl, tm, LX, LY, LZ, tn, L0, L4, L5, L6, to, dF int32
	var L7, tp, hX, L8, tq, cM, Ma, tr, ts, Mb, tt, Mc, tu, Md, Me, Mf int32
	var Mg, tv, tw, Mh, Mi, hY, Mj, tx, Mk, a9, n, ty, tz, tA, Ml, Mm int32
	var tB, Mn, Mo, tC, tD, Mp, Mq, Mr, Ms, tE, tF, tG, aO, Mt, Mu, Mv int32
	var Mw, Mx, My, tH, Mz, MA, MB, hZ, MC, tI, MD, ME, ba, o, tJ, tK int32
	var tL, MF, MG, tM, MH, MI, tN, tO, MJ, MK, ML, MM, tP, tQ, tR, aP int32
	var MN, MO, MP, MQ, MR, MS, tS, MT, MU, MV, tT, MW, MX, MY, h0, MZ int32
	var tU, M0, M1, bb, p, tV, tW, tX, M2, M3, tY, M4, M5, tZ, t0, M6 int32
	var M7, M8, M9, t1, t2, t3, aQ, Na, Nb, Nc, Nd, Ne, Nf, t4, Ng, Nh int32
	var Ni, h1, dG, Nj, Nk, Nl, cN, Nm, Nn, h2, h3, t5, t6, No, t7, Np int32
	var Nq, t8, t9, h4, eV, ua, ub, Nr, uc, Ns, Nt, ud, Nu, h5, eW, ue int32
	var uf, Nv, ug, Nw, Nx, uh, ui, Ny, Nz, NA, uj, eX, eY, NB, uk, ul int32
	var um, NC, un, ND, NE, uo, up, NF, uq, h6, eZ, ur, us, NG, ut, NH int32
	var NI, uu, NJ, h7, NK, uv, cO, NL, uw, NM, ux, NN, NO, uy, NP, NQ int32
	var NR, NS, h8, uz, NT, NU, h9, bc, uA, uB, aR, NV, NW, NX, NY, NZ int32
	var N0, uC, N1, N2, P, ia, e, uD, ib, uE, cr, N3, uF, N4, N5, uG int32
	var N6, uH, N7, N8, uI, N9, Oa, uJ, Ob, Oc, uK, Od, Oe, Of, uL, Og int32
	var Oh, Oi, uM, ic, Oj, Ok, uN, Ol, Om, uO, On, uP, Oo, uQ, uR, Op int32
	var bd, uS, uT, aS, Oq, Or, Os, Ot, Ou, Ov, uU, Ow, uV, Ox, aj, Oy int32
	var ak int32
	id = 0
	be = -2
	if l0 == id {
		aj = be
		goto a
	}
	uW = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if uW == 0 {
		aj = be
		goto a
	}
	uX = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if uX == 0 {
		aj = be
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if b == 0 {
		aj = be
		goto a
	}
	uY = *(*int32)(unsafe.Add(a, uint32(b)))
	if uY != l0 {
		aj = be
		goto a
	}
	cP = *(*int32)(unsafe.Add(a, uint32(b)+4))
	switch cP - 57 {
	case 0, 12, 16, 34, 46, 56:
		goto G
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 14, 15, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 47, 48, 49, 50, 51, 52, 53, 54, 55:
		aj = be
		goto a
	default:
	}
	if cP == 666 {
		goto G
	}
	if cP != 42 {
		aj = be
		goto a
	}
G:
	if 5 < uint32(l1) {
		aj = be
		goto a
	}
	uZ = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uZ == 0 {
		goto H
	}
	ie = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if ie != 0 {
		goto am
	}
an:
	if base.B2i32(l1 == 4)|base.B2i32(cP != 666) != 0 {
		goto ao
	}
H:
	u1 = *(*int32)(unsafe.Add(a, _consts[74]))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = u1
	m.StepsLeft = d
	return -2
b:
	*(*int32)(unsafe.Add(a, uint32(ak)+40)) = -1
	m.StepsLeft = d
	return 0
x:
	Oy = *(*int32)(unsafe.Add(a, _consts[75]))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = Oy
	m.StepsLeft = d
	return -5
a:
	m.StepsLeft = d
	return aj
ao:
	u2 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if u2 == 0 {
		goto x
	}
	ig = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l1
	u3 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if u3 != 0 {
		goto ap
	}
	if l1 == 5 {
		goto aq
	}
	iq = 0
ar:
	if 4 < ig {
		goto as
	}
	ir = 0
at:
	if ie|(base.B2i32(l1 == 4)|base.B2i32(ig<<1+ir < l1<<1+iq)) != 0 {
		dH = cP
		e5 = id
		goto I
	}
	goto x
am:
	u0 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if u0 == 0 {
		goto H
	}
	goto an
I:
	if dH != 42 {
		goto au
	}
	vl = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if vl == 0 {
		goto av
	}
	vm = *(*int32)(unsafe.Add(a, uint32(b)+48))
	is = 0
	vn = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if 1 < vn {
		dI = is
		goto y
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if e6 < 2 {
		dI = is
		goto y
	}
	if uint32(e6) < 6 {
		dI = 64
		goto y
	}
	if e6 == 6 {
		goto aw
	}
	it = 192
ax:
	dI = it
y:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e5 + 1
	vo = *(*int32)(unsafe.Add(a, uint32(b)+8))
	iu = dI | (vm<<12 - 30720)
	vp = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if vp != 0 {
		goto ay
	}
	dJ = iu
az:
	vq = int32(uint32(dJ) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(vo+e5))) = uint8(vq)
	iv = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = iv + 1
	vr = *(*int32)(unsafe.Add(a, uint32(b)+8))
	iw = 31
	vs = base.I32_rem_u_s(dJ, iw)
	vt = vs | dJ ^ iw
	*(*uint8)(unsafe.Add(a, uint32(iv+vr))) = uint8(vt)
	vu = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if vu != 0 {
		goto aA
	}
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 113
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 1
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	m.StepsLeft = d - 1
	Fn6311(m, aT)
	a = m.M
	d = m.StepsLeft
	iD = *(*int32)(unsafe.Add(a, uint32(aT)+20))
	iE = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if uint32(iD) < uint32(iE) {
		goto aC
	}
	am = iE
aD:
	if am == 0 {
		goto J
	}
	if am != 0 {
		goto aE
	}
aF:
	vE = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = vE + am
	vF = *(*int32)(unsafe.Add(a, uint32(aT)+16))
	*(*int32)(unsafe.Add(a, uint32(aT)+16)) = vF + am
	vG = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = vG + am
	vH = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = vH - am
	iF = *(*int32)(unsafe.Add(a, uint32(aT)+20))
	*(*int32)(unsafe.Add(a, uint32(aT)+20)) = iF - am
	if iF != am {
		goto J
	}
	vI = *(*int32)(unsafe.Add(a, uint32(aT)+8))
	*(*int32)(unsafe.Add(a, uint32(aT)+16)) = vI
J:
	vJ = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if vJ != 0 {
		ak = b
		goto b
	}
	vK = *(*int32)(unsafe.Add(a, uint32(b)+4))
	e7 = vK
aG:
	if e7 == 57 {
		goto aH
	}
	kk = e7
aI:
	switch kk - 69 {
	case 0:
		goto K
	default:
	case 4:
		goto L
	case 22:
		goto M
	case 34:
		goto N
	}
O:
	Kp = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if Kp != 0 {
		Y = l0
		ah = l1
		c = b
		goto P
	}
	eS = l0
	dC = l1
	cJ = b
aJ:
	Kq = *(*int32)(unsafe.Add(a, uint32(cJ)+116))
	if Kq != 0 {
		Y = eS
		ah = dC
		c = cJ
		goto P
	}
	if dC == 0 {
		goto aK
	}
	Kr = *(*int32)(unsafe.Add(a, uint32(cJ)+4))
	if Kr == 666 {
		P = eS
		ia = dC
		e = cJ
		goto z
	}
	Y = eS
	ah = dC
	c = cJ
P:
	so = *(*int32)(unsafe.Add(a, uint32(c)+132))
	if so == 0 {
		goto aL
	}
	Kt = *(*int32)(unsafe.Add(a, uint32(c)+136))
	switch Kt - 2 {
	case 0:
		goto A
	case 1:
		goto B
	default:
	}
	Nj = *(*int32)(unsafe.Add(a, uint32(so*12)+uint32(_consts[76])))
	m.StepsLeft = d - 1
	Nk = m.T0[Nj].(func(*base.Module, int32, int32) int32)(m, c, ah)
	a = m.M
	d = m.StepsLeft
	Nl = m.ExcPending
	if Nl != 0 {
		goto aM
	}
	cN = Nk
C:
	if cN&-2 == 2 {
		goto aN
	}
aO:
	if cN&-3 == 0 {
		goto aP
	}
	if cN != 1 {
		P = Y
		ia = ah
		e = c
		goto z
	}
	switch ah - 1 {
	case 0:
		goto aQ
	default:
	case 4:
		goto m
	}
	eX = 0
	eY = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[77])))
	if 14 <= eY {
		goto aR
	}
	NF = int32(*(*uint16)(unsafe.Add(a, uint32(c)+uint32(_consts[78]))))
	uq = int32(int64(NF) | int64(eX<<(uint(eY)%32)))
	*(*uint16)(unsafe.Add(a, uint32(c)+uint32(_consts[78]))) = uint16(uq)
	h6 = uq
	eZ = eY + 3
aS:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[77]))) = eZ
	if 9 <= eZ {
		goto aT
	}
	if eZ <= 0 {
		goto Q
	}
	uu = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = uu + 1
	NJ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*uint8)(unsafe.Add(a, uint32(uu+NJ))) = uint8(h6)
Q:
	h7 = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+uint32(_consts[78]))) = uint16(h7)
	NK = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[77]))) = h7
	uv = *(*int32)(unsafe.Add(a, uint32(c)+20))
	cO = 1
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = uv + cO
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[79]))) = (NK-cO)&7 + cO
	NL = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*uint8)(unsafe.Add(a, uint32(uv+NL))) = uint8(eX)
	uw = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = uw + cO
	NM = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*uint8)(unsafe.Add(a, uint32(uw+NM))) = uint8(h7)
	ux = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ux + cO
	NN = *(*int32)(unsafe.Add(a, uint32(c)+8))
	NO = 65535
	*(*uint8)(unsafe.Add(a, uint32(ux+NN))) = uint8(NO)
	uy = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = uy + cO
	NP = *(*int32)(unsafe.Add(a, uint32(c)+8))
	NQ = 255
	*(*uint8)(unsafe.Add(a, uint32(uy+NP))) = uint8(NQ)
	NR = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = NR + eX
	if ah != 3 {
		goto m
	}
	NS = *(*int32)(unsafe.Add(a, uint32(c)+76))
	h8 = NS<<1 - 2
	uz = *(*int32)(unsafe.Add(a, uint32(c)+68))
	NT = 0
	*(*uint16)(unsafe.Add(a, uint32(h8+uz))) = uint16(NT)
	if h8 != 0 {
		goto aU
	}
aV:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[80]))) = 0
	NU = *(*int32)(unsafe.Add(a, uint32(c)+116))
	if NU != 0 {
		goto m
	}
	h9 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[81]))) = h9
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = h9
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = h9
m:
	bc = *(*int32)(unsafe.Add(a, uint32(Y)+28))
	m.StepsLeft = d - 1
	Fn6311(m, bc)
	a = m.M
	d = m.StepsLeft
	uA = *(*int32)(unsafe.Add(a, uint32(bc)+20))
	uB = *(*int32)(unsafe.Add(a, uint32(Y)+16))
	if uint32(uA) < uint32(uB) {
		goto aW
	}
	aR = uB
aX:
	if aR == 0 {
		goto R
	}
	if aR != 0 {
		goto aY
	}
aZ:
	NX = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = NX + aR
	NY = *(*int32)(unsafe.Add(a, uint32(bc)+16))
	*(*int32)(unsafe.Add(a, uint32(bc)+16)) = NY + aR
	NZ = *(*int32)(unsafe.Add(a, uint32(Y)+20))
	*(*int32)(unsafe.Add(a, uint32(Y)+20)) = NZ + aR
	N0 = *(*int32)(unsafe.Add(a, uint32(Y)+16))
	*(*int32)(unsafe.Add(a, uint32(Y)+16)) = N0 - aR
	uC = *(*int32)(unsafe.Add(a, uint32(bc)+20))
	*(*int32)(unsafe.Add(a, uint32(bc)+20)) = uC - aR
	if uC != aR {
		goto R
	}
	N1 = *(*int32)(unsafe.Add(a, uint32(bc)+8))
	*(*int32)(unsafe.Add(a, uint32(bc)+16)) = N1
R:
	N2 = *(*int32)(unsafe.Add(a, uint32(Y)+16))
	if N2 != 0 {
		P = Y
		ia = ah
		e = c
		goto z
	}
	ak = c
	goto b
ap:
	ih = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	if ih == 16 {
		goto a0
	}
	if ih < 8 {
		goto a1
	}
	im = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = im + 1
	u8 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	u9 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))))
	*(*uint8)(unsafe.Add(a, uint32(im+u8))) = uint8(u9)
	va = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = uint16(va)
	vb = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	in = vb - 8
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = in
a1:
	e0 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	e1 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if uint32(e0) < uint32(e1) {
		goto a3
	}
	al = e1
a4:
	if al == 0 {
		e3 = e1
		e4 = e0
		goto S
	}
	if al != 0 {
		goto a5
	}
a6:
	ve = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ve + al
	vf = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = vf + al
	vg = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = vg + al
	vh = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e2 = vh - al
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = e2
	io = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ip = io - al
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ip
	if al != io {
		e3 = e2
		e4 = ip
		goto S
	}
	vi = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = vi
	e3 = e2
	e4 = 0
S:
	if e3 != 0 {
		goto a7
	}
	ak = b
	goto b
a0:
	ii = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ij = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ii + ij
	u4 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	u5 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))))
	*(*uint8)(unsafe.Add(a, uint32(ii+u4))) = uint8(u5)
	ik = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ik + ij
	u6 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	u7 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))))
	*(*uint8)(unsafe.Add(a, uint32(ik+u6))) = uint8(u7)
	il = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = uint16(il)
	in = il
	goto a2
a3:
	al = e0
	goto a4
a5:
	vc = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	vd = *(*int32)(unsafe.Add(a, uint32(b)+16))
	base.MemoryCopy(m, vc, vd, al)
	goto a6
a7:
	vj = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dH = vj
	e5 = e4
	goto I
aq:
	iq = -9
	goto ar
as:
	ir = -9
	goto at
z:
	if ia != 4 {
		goto a8
	}
	uD = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if uD <= 0 {
		aj = 1
		goto a
	}
	ib = *(*int32)(unsafe.Add(a, uint32(P)+48))
	if uD == 2 {
		goto a9
	}
	uM = *(*int32)(unsafe.Add(a, uint32(e)+20))
	ic = 1
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = uM + ic
	Oj = *(*int32)(unsafe.Add(a, uint32(e)+8))
	Ok = int32(uint32(ib) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(uM+Oj))) = uint8(Ok)
	uN = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = uN + ic
	Ol = *(*int32)(unsafe.Add(a, uint32(e)+8))
	Om = int32(uint32(ib) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(uN+Ol))) = uint8(Om)
	uO = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = uO + ic
	On = *(*int32)(unsafe.Add(a, uint32(e)+8))
	uP = *(*int32)(unsafe.Add(a, uint32(P)+48))
	Oo = int32(uint32(uP) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(uO+On))) = uint8(Oo)
	uQ = uP
ba:
	uR = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = uR + 1
	Op = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*uint8)(unsafe.Add(a, uint32(uR+Op))) = uint8(uQ)
	bd = *(*int32)(unsafe.Add(a, uint32(P)+28))
	m.StepsLeft = d - 1
	Fn6311(m, bd)
	a = m.M
	d = m.StepsLeft
	uS = *(*int32)(unsafe.Add(a, uint32(bd)+20))
	uT = *(*int32)(unsafe.Add(a, uint32(P)+16))
	if uint32(uS) < uint32(uT) {
		goto bb
	}
	aS = uT
bc:
	if aS == 0 {
		goto T
	}
	if aS != 0 {
		goto bd
	}
be:
	Os = *(*int32)(unsafe.Add(a, uint32(P)+12))
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = Os + aS
	Ot = *(*int32)(unsafe.Add(a, uint32(bd)+16))
	*(*int32)(unsafe.Add(a, uint32(bd)+16)) = Ot + aS
	Ou = *(*int32)(unsafe.Add(a, uint32(P)+20))
	*(*int32)(unsafe.Add(a, uint32(P)+20)) = Ou + aS
	Ov = *(*int32)(unsafe.Add(a, uint32(P)+16))
	*(*int32)(unsafe.Add(a, uint32(P)+16)) = Ov - aS
	uU = *(*int32)(unsafe.Add(a, uint32(bd)+20))
	*(*int32)(unsafe.Add(a, uint32(bd)+20)) = uU - aS
	if uU != aS {
		goto T
	}
	Ow = *(*int32)(unsafe.Add(a, uint32(bd)+8))
	*(*int32)(unsafe.Add(a, uint32(bd)+16)) = Ow
T:
	uV = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if 0 < uV {
		goto bf
	}
bg:
	Ox = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aj = base.B2i32(Ox == 0)
	goto a
au:
	if dH != 666 {
		e7 = dH
		goto aG
	}
	vk = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if vk == 0 {
		eS = l0
		dC = l1
		cJ = b
		goto aJ
	}
	goto x
av:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 113
	goto O
aw:
	it = 128
	goto ax
ay:
	dJ = iu | 32
	goto az
aA:
	ix = *(*int32)(unsafe.Add(a, uint32(b)+20))
	dK = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ix + dK
	vv = *(*int32)(unsafe.Add(a, uint32(b)+8))
	iy = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	vw = int32(uint32(iy) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(ix+vv))) = uint8(vw)
	iz = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = iz + dK
	vx = *(*int32)(unsafe.Add(a, uint32(b)+8))
	vy = int32(uint32(iy) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(iz+vx))) = uint8(vy)
	iA = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = iA + dK
	vz = *(*int32)(unsafe.Add(a, uint32(b)+8))
	iB = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	vA = int32(uint32(iB) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(iA+vz))) = uint8(vA)
	iC = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = iC + dK
	vB = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*uint8)(unsafe.Add(a, uint32(iC+vB))) = uint8(iB)
	goto aB
aC:
	am = iD
	goto aD
aE:
	vC = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	vD = *(*int32)(unsafe.Add(a, uint32(aT)+16))
	base.MemoryCopy(m, vC, vD, am)
	goto aF
N:
	J0 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	J1 = *(*int32)(unsafe.Add(a, uint32(J0)+44))
	if J1 != 0 {
		goto bh
	}
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 113
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	m.StepsLeft = d - 1
	Fn6311(m, a5)
	a = m.M
	d = m.StepsLeft
	sl = *(*int32)(unsafe.Add(a, uint32(a5)+20))
	sm = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if uint32(sl) < uint32(sm) {
		goto bj
	}
	aJ = sm
bk:
	if aJ == 0 {
		goto U
	}
	if aJ != 0 {
		goto bl
	}
bm:
	Kj = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = Kj + aJ
	Kk = *(*int32)(unsafe.Add(a, uint32(a5)+16))
	*(*int32)(unsafe.Add(a, uint32(a5)+16)) = Kk + aJ
	Kl = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = Kl + aJ
	Km = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = Km - aJ
	sn = *(*int32)(unsafe.Add(a, uint32(a5)+20))
	*(*int32)(unsafe.Add(a, uint32(a5)+20)) = sn - aJ
	if sn != aJ {
		goto U
	}
	Kn = *(*int32)(unsafe.Add(a, uint32(a5)+8))
	*(*int32)(unsafe.Add(a, uint32(a5)+16)) = Kn
U:
	Ko = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if Ko == 0 {
		goto O
	}
	ak = b
	goto b
M:
	GG = *(*int32)(unsafe.Add(a, uint32(b)+28))
	GH = *(*int32)(unsafe.Add(a, uint32(GG)+36))
	if GH == 0 {
		goto D
	}
	GI = *(*int32)(unsafe.Add(a, uint32(b)+20))
	dq = GI
bn:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	p1 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	eB = *(*int32)(unsafe.Add(a, uint32(b)+20))
	GJ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if eB == GJ {
		goto bo
	}
	hs = eB
	dw = dq
	rc = p1
bp:
	rd = *(*int32)(unsafe.Add(a, uint32(b)+32))
	re = 1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = rd + re
	Iu = *(*int32)(unsafe.Add(a, uint32(rc)+36))
	rf = int32(*(*uint8)(unsafe.Add(a, uint32(rd+Iu))))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = hs + re
	Iv = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*uint8)(unsafe.Add(a, uint32(Iv+hs))) = uint8(rf)
	if rf != 0 {
		dq = dw
		goto bn
	}
	Iw = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Ix = *(*int32)(unsafe.Add(a, uint32(Iw)+44))
	if Ix == 0 {
		goto D
	}
	rg = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(rg) <= uint32(dw) {
		goto D
	}
	Iy = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	Iz = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ag = Iz + dw
	cm = rg - dw
	cn = 0
	if ag == cn {
		goto bq
	}
	eK = Iy ^ -1
	if 23 <= uint32(cm) {
		goto br
	}
	hC = ag
	eQ = cm
	hD = eK
bs:
	if 8 <= uint32(eQ) {
		goto bt
	}
	bI = hC
	bJ = eQ
	eR = hD
bu:
	if bJ == 0 {
		bK = eR
		goto c
	}
	JM = int32(*(*uint8)(unsafe.Add(a, uint32(bI))))
	JN = *(*int32)(unsafe.Add(a, uint32((JM^eR)&255<<2)+uint32(_consts[83])))
	hG = JN ^ int32(uint32(eR)>>8)
	if bJ == 1 {
		bK = hG
		goto c
	}
	JO = int32(*(*uint8)(unsafe.Add(a, uint32(bI)+1)))
	sd = 2
	JP = *(*int32)(unsafe.Add(a, uint32((JO^hG)&255<<(uint(sd)%32))+uint32(_consts[83])))
	hH = JP ^ int32(uint32(hG)>>8)
	if bJ == sd {
		bK = hH
		goto c
	}
	JQ = int32(*(*uint8)(unsafe.Add(a, uint32(bI)+2)))
	JR = *(*int32)(unsafe.Add(a, uint32((JQ^hH)&255<<2)+uint32(_consts[83])))
	hI = JR ^ int32(uint32(hH)>>8)
	if bJ == 3 {
		bK = hI
		goto c
	}
	JS = int32(*(*uint8)(unsafe.Add(a, uint32(bI)+3)))
	JT = *(*int32)(unsafe.Add(a, uint32((JS^hI)&255<<2)+uint32(_consts[83])))
	hJ = JT ^ int32(uint32(hI)>>8)
	if bJ == 4 {
		bK = hJ
		goto c
	}
	JU = int32(*(*uint8)(unsafe.Add(a, uint32(bI)+4)))
	JV = *(*int32)(unsafe.Add(a, uint32((JU^hJ)&255<<2)+uint32(_consts[83])))
	hK = JV ^ int32(uint32(hJ)>>8)
	if bJ == 5 {
		bK = hK
		goto c
	}
	JW = int32(*(*uint8)(unsafe.Add(a, uint32(bI)+5)))
	JX = *(*int32)(unsafe.Add(a, uint32((JW^hK)&255<<2)+uint32(_consts[83])))
	hL = JX ^ int32(uint32(hK)>>8)
	if bJ == 6 {
		bK = hL
		goto c
	}
	JY = int32(*(*uint8)(unsafe.Add(a, uint32(bI)+6)))
	JZ = *(*int32)(unsafe.Add(a, uint32((JY^hL)&255<<2)+uint32(_consts[83])))
	bK = JZ ^ int32(uint32(hL)>>8)
c:
	se = bK ^ -1
bv:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = se
D:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 103
	goto N
L:
	Dm = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Dn = *(*int32)(unsafe.Add(a, uint32(Dm)+28))
	if Dn != 0 {
		goto bw
	}
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 91
	goto M
K:
	kl = *(*int32)(unsafe.Add(a, uint32(b)+28))
	km = *(*int32)(unsafe.Add(a, uint32(kl)+16))
	if km != 0 {
		goto by
	}
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 73
	goto L
aH:
	e8 = 0
	m.StepsLeft = d - 1
	vL = Fn2087(m, e8, e8, e8)
	a = m.M
	d = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = vL
	iG = *(*int32)(unsafe.Add(a, uint32(b)+20))
	e9 = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = iG + e9
	vM = *(*int32)(unsafe.Add(a, uint32(b)+8))
	vN = 31
	*(*uint8)(unsafe.Add(a, uint32(iG+vM))) = uint8(vN)
	iH = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = iH + e9
	vO = *(*int32)(unsafe.Add(a, uint32(b)+8))
	vP = 139
	*(*uint8)(unsafe.Add(a, uint32(iH+vO))) = uint8(vP)
	iI = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = iI + e9
	vQ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	vR = 8
	*(*uint8)(unsafe.Add(a, uint32(iI+vQ))) = uint8(vR)
	cs = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if cs == 0 {
		goto bA
	}
	iZ = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = iZ + 1
	i0 = 2
	v9 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	wa = *(*int32)(unsafe.Add(a, uint32(cs)))
	i1 = 0
	wb = *(*int32)(unsafe.Add(a, uint32(cs)+44))
	if wb != 0 {
		goto bB
	}
	i2 = i1
bC:
	wc = *(*int32)(unsafe.Add(a, uint32(cs)+16))
	if wc != 0 {
		goto bD
	}
	i3 = 0
bE:
	wd = *(*int32)(unsafe.Add(a, uint32(cs)+28))
	if wd != 0 {
		goto bF
	}
	i4 = 0
bG:
	we = *(*int32)(unsafe.Add(a, uint32(cs)+36))
	if we != 0 {
		goto bH
	}
	i5 = 0
bI:
	wf = base.B2i32(wa != i1) | i2 | i3 | i4 | i5
	*(*uint8)(unsafe.Add(a, uint32(iZ+v9))) = uint8(wf)
	i6 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	dL = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i6 + dL
	wg = *(*int32)(unsafe.Add(a, uint32(b)+8))
	wh = *(*int32)(unsafe.Add(a, uint32(b)+28))
	wi = *(*int32)(unsafe.Add(a, uint32(wh)+4))
	*(*uint8)(unsafe.Add(a, uint32(i6+wg))) = uint8(wi)
	i7 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i7 + dL
	wj = *(*int32)(unsafe.Add(a, uint32(b)+8))
	wk = *(*int32)(unsafe.Add(a, uint32(b)+28))
	wl = *(*int32)(unsafe.Add(a, uint32(wk)+4))
	wm = int32(uint32(wl) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(i7+wj))) = uint8(wm)
	i8 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i8 + dL
	wn = *(*int32)(unsafe.Add(a, uint32(b)+8))
	wo = *(*int32)(unsafe.Add(a, uint32(b)+28))
	wp = int32(*(*uint16)(unsafe.Add(a, uint32(wo)+6)))
	*(*uint8)(unsafe.Add(a, uint32(i8+wn))) = uint8(wp)
	i9 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i9 + dL
	wq = *(*int32)(unsafe.Add(a, uint32(b)+8))
	wr = *(*int32)(unsafe.Add(a, uint32(b)+28))
	ws = int32(*(*uint8)(unsafe.Add(a, uint32(wr)+7)))
	*(*uint8)(unsafe.Add(a, uint32(i9+wq))) = uint8(ws)
	ja = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if ja != 9 {
		goto bJ
	}
	je = i0
bK:
	jf = *(*int32)(unsafe.Add(a, uint32(b)+20))
	jg = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = jf + jg
	wu = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*uint8)(unsafe.Add(a, uint32(jf+wu))) = uint8(je)
	jh = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = jh + jg
	wv = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ww = *(*int32)(unsafe.Add(a, uint32(b)+28))
	wx = *(*int32)(unsafe.Add(a, uint32(ww)+12))
	*(*uint8)(unsafe.Add(a, uint32(jh+wv))) = uint8(wx)
	fa = *(*int32)(unsafe.Add(a, uint32(b)+28))
	wy = *(*int32)(unsafe.Add(a, uint32(fa)+16))
	if wy != 0 {
		goto bL
	}
	jl = fa
bM:
	wG = *(*int32)(unsafe.Add(a, uint32(jl)+44))
	if wG != 0 {
		goto bN
	}
bO:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 69
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	goto K
bP:
	x8 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	kk = x8
	goto aI
bA:
	iJ = *(*int32)(unsafe.Add(a, uint32(b)+20))
	cQ = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = iJ + cQ
	vS = *(*int32)(unsafe.Add(a, uint32(b)+8))
	cR = 0
	*(*uint8)(unsafe.Add(a, uint32(iJ+vS))) = uint8(cR)
	iK = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = iK + cQ
	vT = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*uint8)(unsafe.Add(a, uint32(iK+vT))) = uint8(cR)
	iL = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = iL + cQ
	vU = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*uint8)(unsafe.Add(a, uint32(iL+vU))) = uint8(cR)
	iM = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = iM + cQ
	vV = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*uint8)(unsafe.Add(a, uint32(iM+vV))) = uint8(cR)
	iN = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = iN + cQ
	vW = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*uint8)(unsafe.Add(a, uint32(iN+vW))) = uint8(cR)
	iO = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if iO != 9 {
		goto bQ
	}
	iS = 2
bR:
	iT = *(*int32)(unsafe.Add(a, uint32(b)+20))
	iU = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = iT + iU
	vY = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*uint8)(unsafe.Add(a, uint32(iT+vY))) = uint8(iS)
	iV = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = iV + iU
	vZ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	v0 = 3
	*(*uint8)(unsafe.Add(a, uint32(iV+vZ))) = uint8(v0)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 113
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	m.StepsLeft = d - 1
	Fn6311(m, aU)
	a = m.M
	d = m.StepsLeft
	iW = *(*int32)(unsafe.Add(a, uint32(aU)+20))
	iX = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if uint32(iW) < uint32(iX) {
		goto bS
	}
	an = iX
bT:
	if an == 0 {
		goto V
	}
	if an != 0 {
		goto bU
	}
bV:
	v3 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = v3 + an
	v4 = *(*int32)(unsafe.Add(a, uint32(aU)+16))
	*(*int32)(unsafe.Add(a, uint32(aU)+16)) = v4 + an
	v5 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = v5 + an
	v6 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = v6 - an
	iY = *(*int32)(unsafe.Add(a, uint32(aU)+20))
	*(*int32)(unsafe.Add(a, uint32(aU)+20)) = iY - an
	if iY != an {
		goto V
	}
	v7 = *(*int32)(unsafe.Add(a, uint32(aU)+8))
	*(*int32)(unsafe.Add(a, uint32(aU)+16)) = v7
V:
	v8 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if v8 == 0 {
		goto bP
	}
	ak = b
	goto b
bQ:
	iP = 4
	vX = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if 1 < vX {
		goto bW
	}
	iQ = 0
bX:
	if iO < 2 {
		goto bY
	}
	iR = iQ
bZ:
	iS = iR
	goto bR
bW:
	iQ = iP
	goto bX
bY:
	iR = iP
	goto bZ
bS:
	an = iW
	goto bT
bU:
	v1 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	v2 = *(*int32)(unsafe.Add(a, uint32(aU)+16))
	base.MemoryCopy(m, v1, v2, an)
	goto bV
bB:
	i2 = i0
	goto bC
bD:
	i3 = 4
	goto bE
bF:
	i4 = 8
	goto bG
bH:
	i5 = 16
	goto bI
bJ:
	jb = 4
	wt = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if 1 < wt {
		goto b0
	}
	jc = 0
b1:
	if ja < 2 {
		goto b2
	}
	jd = jc
b3:
	je = jd
	goto bK
b0:
	jc = jb
	goto b1
b2:
	jd = jb
	goto b3
bL:
	ji = *(*int32)(unsafe.Add(a, uint32(b)+20))
	jj = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ji + jj
	wz = *(*int32)(unsafe.Add(a, uint32(b)+8))
	wA = *(*int32)(unsafe.Add(a, uint32(fa)+20))
	*(*uint8)(unsafe.Add(a, uint32(ji+wz))) = uint8(wA)
	jk = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = jk + jj
	wB = *(*int32)(unsafe.Add(a, uint32(b)+8))
	wC = *(*int32)(unsafe.Add(a, uint32(b)+28))
	wD = *(*int32)(unsafe.Add(a, uint32(wC)+20))
	wE = int32(uint32(wD) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(jk+wB))) = uint8(wE)
	wF = *(*int32)(unsafe.Add(a, uint32(b)+28))
	jl = wF
	goto bM
bN:
	wH = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	Z = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bN = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bO = 0
	if Z == bO {
		goto b4
	}
	dM = wH ^ -1
	if 23 <= uint32(bN) {
		goto b5
	}
	fk = Z
	dS = bN
	fl = dM
b6:
	if 8 <= uint32(dS) {
		goto b7
	}
	bg = fk
	bh = dS
	dT = fl
b8:
	if bh == 0 {
		bi = dT
		goto d
	}
	xU = int32(*(*uint8)(unsafe.Add(a, uint32(bg))))
	xV = *(*int32)(unsafe.Add(a, uint32((xU^dT)&255<<2)+uint32(_consts[83])))
	fo = xV ^ int32(uint32(dT)>>8)
	if bh == 1 {
		bi = fo
		goto d
	}
	xW = int32(*(*uint8)(unsafe.Add(a, uint32(bg)+1)))
	ki = 2
	xX = *(*int32)(unsafe.Add(a, uint32((xW^fo)&255<<(uint(ki)%32))+uint32(_consts[83])))
	fp = xX ^ int32(uint32(fo)>>8)
	if bh == ki {
		bi = fp
		goto d
	}
	xY = int32(*(*uint8)(unsafe.Add(a, uint32(bg)+2)))
	xZ = *(*int32)(unsafe.Add(a, uint32((xY^fp)&255<<2)+uint32(_consts[83])))
	fq = xZ ^ int32(uint32(fp)>>8)
	if bh == 3 {
		bi = fq
		goto d
	}
	x0 = int32(*(*uint8)(unsafe.Add(a, uint32(bg)+3)))
	x1 = *(*int32)(unsafe.Add(a, uint32((x0^fq)&255<<2)+uint32(_consts[83])))
	fr = x1 ^ int32(uint32(fq)>>8)
	if bh == 4 {
		bi = fr
		goto d
	}
	x2 = int32(*(*uint8)(unsafe.Add(a, uint32(bg)+4)))
	x3 = *(*int32)(unsafe.Add(a, uint32((x2^fr)&255<<2)+uint32(_consts[83])))
	fs = x3 ^ int32(uint32(fr)>>8)
	if bh == 5 {
		bi = fs
		goto d
	}
	x4 = int32(*(*uint8)(unsafe.Add(a, uint32(bg)+5)))
	x5 = *(*int32)(unsafe.Add(a, uint32((x4^fs)&255<<2)+uint32(_consts[83])))
	ft = x5 ^ int32(uint32(fs)>>8)
	if bh == 6 {
		bi = ft
		goto d
	}
	x6 = int32(*(*uint8)(unsafe.Add(a, uint32(bg)+6)))
	x7 = *(*int32)(unsafe.Add(a, uint32((x6^ft)&255<<2)+uint32(_consts[83])))
	bi = x7 ^ int32(uint32(ft)>>8)
d:
	kj = bi ^ -1
b9:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = kj
	goto bO
b4:
	kj = 0
	goto b9
b5:
	if Z&3 == 0 {
		bP = Z
		ct = bN
		cu = dM
		goto n
	}
	wI = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	wJ = *(*int32)(unsafe.Add(a, uint32((wI^dM)&255<<2)+uint32(_consts[83])))
	fb = wJ ^ int32(uint32(dM)>>8)
	jm = 1
	jn = bN - jm
	fc = 0
	jo = Z + jm
	if base.B2i32(jn == fc)|base.B2i32(jo&3 == fc) == fc {
		goto ca
	}
	bP = jo
	ct = jn
	cu = fb
n:
	fj = base.I32_div_u_s(ct, int32(20))
	ju = fj - 1
	if ju == 0 {
		goto cb
	}
	bQ = bP
	jv = cu
	jw = 0
	jx = ju
	jy = bO
	jz = bO
	jA = bO
cc:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	wQ = *(*int32)(unsafe.Add(a, uint32(bQ)))
	dN = wQ ^ jv
	cS = 22
	Q = 1020
	wR = *(*int32)(unsafe.Add(a, uint32(int32(uint32(dN)>>(uint(cS)%32))&Q)+uint32(_consts[84])))
	cT = 14
	wS = *(*int32)(unsafe.Add(a, uint32(int32(uint32(dN)>>(uint(cT)%32))&Q)+uint32(_consts[85])))
	cU = 6
	wT = *(*int32)(unsafe.Add(a, uint32(int32(uint32(dN)>>(uint(cU)%32))&Q)+uint32(_consts[86])))
	cV = 255
	cW = 2
	wU = *(*int32)(unsafe.Add(a, uint32(dN&cV<<(uint(cW)%32))+uint32(_consts[87])))
	jB = wR ^ (wS ^ (wT ^ wU))
	wV = *(*int32)(unsafe.Add(a, uint32(bQ+16)))
	dO = wV ^ jy
	wW = *(*int32)(unsafe.Add(a, uint32(int32(uint32(dO)>>(uint(cS)%32))&Q)+uint32(_consts[84])))
	wX = *(*int32)(unsafe.Add(a, uint32(int32(uint32(dO)>>(uint(cT)%32))&Q)+uint32(_consts[85])))
	wY = *(*int32)(unsafe.Add(a, uint32(int32(uint32(dO)>>(uint(cU)%32))&Q)+uint32(_consts[86])))
	wZ = *(*int32)(unsafe.Add(a, uint32(dO&cV<<(uint(cW)%32))+uint32(_consts[87])))
	jC = wW ^ (wX ^ (wY ^ wZ))
	w0 = *(*int32)(unsafe.Add(a, uint32(bQ+12)))
	dP = w0 ^ jz
	w1 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(dP)>>(uint(cS)%32))&Q)+uint32(_consts[84])))
	w2 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(dP)>>(uint(cT)%32))&Q)+uint32(_consts[85])))
	w3 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(dP)>>(uint(cU)%32))&Q)+uint32(_consts[86])))
	w4 = *(*int32)(unsafe.Add(a, uint32(dP&cV<<(uint(cW)%32))+uint32(_consts[87])))
	jD = w1 ^ (w2 ^ (w3 ^ w4))
	w5 = *(*int32)(unsafe.Add(a, uint32(bQ+8)))
	dQ = w5 ^ jw
	w6 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(dQ)>>(uint(cS)%32))&Q)+uint32(_consts[84])))
	w7 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(dQ)>>(uint(cT)%32))&Q)+uint32(_consts[85])))
	w8 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(dQ)>>(uint(cU)%32))&Q)+uint32(_consts[86])))
	w9 = *(*int32)(unsafe.Add(a, uint32(dQ&cV<<(uint(cW)%32))+uint32(_consts[87])))
	jE = w6 ^ (w7 ^ (w8 ^ w9))
	xa = *(*int32)(unsafe.Add(a, uint32(bQ+4)))
	dR = xa ^ jA
	xb = *(*int32)(unsafe.Add(a, uint32(int32(uint32(dR)>>(uint(cS)%32))&Q)+uint32(_consts[84])))
	xc = *(*int32)(unsafe.Add(a, uint32(int32(uint32(dR)>>(uint(cT)%32))&Q)+uint32(_consts[85])))
	xd = *(*int32)(unsafe.Add(a, uint32(int32(uint32(dR)>>(uint(cU)%32))&Q)+uint32(_consts[86])))
	xe = *(*int32)(unsafe.Add(a, uint32(dR&cV<<(uint(cW)%32))+uint32(_consts[87])))
	jF = xb ^ (xc ^ (xd ^ xe))
	jG = jx - 1
	if jG != 0 {
		bQ = bQ + 20
		jv = jB
		jw = jE
		jx = jG
		jy = jC
		jz = jD
		jA = jF
		goto cc
	}
	jH = 20
	bR = bP + fj*jH - jH
	jI = jB
	jJ = jE
	jK = jC
	jL = jD
	jM = jF
cd:
	xf = *(*int32)(unsafe.Add(a, uint32(bR)+16))
	xg = *(*int32)(unsafe.Add(a, uint32(bR)+12))
	xh = *(*int32)(unsafe.Add(a, uint32(bR)+8))
	xi = *(*int32)(unsafe.Add(a, uint32(bR)+4))
	xj = *(*int32)(unsafe.Add(a, uint32(bR)))
	jN = xj ^ jI
	q = 8
	r = 255
	s = 2
	xk = *(*int32)(unsafe.Add(a, uint32(jN&r<<(uint(s)%32))+uint32(_consts[83])))
	jO = int32(uint32(jN)>>(uint(q)%32)) ^ xk
	xl = *(*int32)(unsafe.Add(a, uint32(jO&r<<(uint(s)%32))+uint32(_consts[83])))
	jP = int32(uint32(jO)>>(uint(q)%32)) ^ xl
	xm = *(*int32)(unsafe.Add(a, uint32(jP&r<<(uint(s)%32))+uint32(_consts[83])))
	jQ = int32(uint32(jP)>>(uint(q)%32)) ^ xm
	xn = *(*int32)(unsafe.Add(a, uint32(jQ&r<<(uint(s)%32))+uint32(_consts[83])))
	jR = xi ^ (xn ^ jM) ^ int32(uint32(jQ)>>(uint(q)%32))
	xo = *(*int32)(unsafe.Add(a, uint32(jR&r<<(uint(s)%32))+uint32(_consts[83])))
	jS = int32(uint32(jR)>>(uint(q)%32)) ^ xo
	xp = *(*int32)(unsafe.Add(a, uint32(jS&r<<(uint(s)%32))+uint32(_consts[83])))
	jT = int32(uint32(jS)>>(uint(q)%32)) ^ xp
	xq = *(*int32)(unsafe.Add(a, uint32(jT&r<<(uint(s)%32))+uint32(_consts[83])))
	jU = int32(uint32(jT)>>(uint(q)%32)) ^ xq
	xr = *(*int32)(unsafe.Add(a, uint32(jU&r<<(uint(s)%32))+uint32(_consts[83])))
	jV = xh ^ (xr ^ jJ) ^ int32(uint32(jU)>>(uint(q)%32))
	xs = *(*int32)(unsafe.Add(a, uint32(jV&r<<(uint(s)%32))+uint32(_consts[83])))
	jW = int32(uint32(jV)>>(uint(q)%32)) ^ xs
	xt = *(*int32)(unsafe.Add(a, uint32(jW&r<<(uint(s)%32))+uint32(_consts[83])))
	jX = int32(uint32(jW)>>(uint(q)%32)) ^ xt
	xu = *(*int32)(unsafe.Add(a, uint32(jX&r<<(uint(s)%32))+uint32(_consts[83])))
	jY = int32(uint32(jX)>>(uint(q)%32)) ^ xu
	xv = *(*int32)(unsafe.Add(a, uint32(jY&r<<(uint(s)%32))+uint32(_consts[83])))
	jZ = xg ^ (xv ^ jL) ^ int32(uint32(jY)>>(uint(q)%32))
	xw = *(*int32)(unsafe.Add(a, uint32(jZ&r<<(uint(s)%32))+uint32(_consts[83])))
	j0 = int32(uint32(jZ)>>(uint(q)%32)) ^ xw
	xx = *(*int32)(unsafe.Add(a, uint32(j0&r<<(uint(s)%32))+uint32(_consts[83])))
	j1 = int32(uint32(j0)>>(uint(q)%32)) ^ xx
	xy = *(*int32)(unsafe.Add(a, uint32(j1&r<<(uint(s)%32))+uint32(_consts[83])))
	j2 = int32(uint32(j1)>>(uint(q)%32)) ^ xy
	xz = *(*int32)(unsafe.Add(a, uint32(j2&r<<(uint(s)%32))+uint32(_consts[83])))
	j3 = xf ^ (xz ^ jK) ^ int32(uint32(j2)>>(uint(q)%32))
	xA = *(*int32)(unsafe.Add(a, uint32(j3&r<<(uint(s)%32))+uint32(_consts[83])))
	j4 = int32(uint32(j3)>>(uint(q)%32)) ^ xA
	xB = *(*int32)(unsafe.Add(a, uint32(j4&r<<(uint(s)%32))+uint32(_consts[83])))
	j5 = int32(uint32(j4)>>(uint(q)%32)) ^ xB
	xC = *(*int32)(unsafe.Add(a, uint32(j5&r<<(uint(s)%32))+uint32(_consts[83])))
	j6 = int32(uint32(j5)>>(uint(q)%32)) ^ xC
	xD = *(*int32)(unsafe.Add(a, uint32(j6&r<<(uint(s)%32))+uint32(_consts[83])))
	fk = bR + 20
	dS = ct + fj*-20
	fl = int32(uint32(j6)>>(uint(q)%32)) ^ xD
	goto b6
ca:
	wK = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+1)))
	fd = 2
	wL = *(*int32)(unsafe.Add(a, uint32((wK^fb)&255<<(uint(fd)%32))+uint32(_consts[83])))
	fe = wL ^ int32(uint32(fb)>>8)
	jp = bN - fd
	ff = 0
	jq = Z + fd
	if base.B2i32(jp == ff)|base.B2i32(jq&3 == ff) != ff {
		bP = jq
		ct = jp
		cu = fe
		goto n
	}
	wM = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+2)))
	wN = *(*int32)(unsafe.Add(a, uint32((wM^fe)&255<<2)+uint32(_consts[83])))
	fg = wN ^ int32(uint32(fe)>>8)
	fh = 3
	jr = bN - fh
	fi = 0
	js = Z + fh
	if base.B2i32(jr == fi)|base.B2i32(js&fh == fi) != fi {
		bP = js
		ct = jr
		cu = fg
		goto n
	}
	wO = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+3)))
	wP = *(*int32)(unsafe.Add(a, uint32((wO^fg)&255<<2)+uint32(_consts[83])))
	jt = 4
	bP = Z + jt
	ct = bN - jt
	cu = wP ^ int32(uint32(fg)>>8)
	goto n
cb:
	bR = bP
	jI = cu
	jJ = 0
	jK = bO
	jL = bO
	jM = bO
	goto cd
b7:
	ao = fk
	j7 = dS
	fm = fl
ce:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	xE = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	bf = 255
	aV = 2
	xF = *(*int32)(unsafe.Add(a, uint32((xE^fm)&bf<<(uint(aV)%32))+uint32(_consts[83])))
	ap = 8
	j8 = xF ^ int32(uint32(fm)>>(uint(ap)%32))
	xG = int32(*(*uint8)(unsafe.Add(a, uint32(ao+1))))
	xH = *(*int32)(unsafe.Add(a, uint32((xG^j8)&bf<<(uint(aV)%32))+uint32(_consts[83])))
	j9 = int32(uint32(j8)>>(uint(ap)%32)) ^ xH
	xI = int32(*(*uint8)(unsafe.Add(a, uint32(ao+aV))))
	xJ = *(*int32)(unsafe.Add(a, uint32((xI^j9)&bf<<(uint(aV)%32))+uint32(_consts[83])))
	ka = int32(uint32(j9)>>(uint(ap)%32)) ^ xJ
	xK = int32(*(*uint8)(unsafe.Add(a, uint32(ao+3))))
	xL = *(*int32)(unsafe.Add(a, uint32((xK^ka)&bf<<(uint(aV)%32))+uint32(_consts[83])))
	kb = int32(uint32(ka)>>(uint(ap)%32)) ^ xL
	xM = int32(*(*uint8)(unsafe.Add(a, uint32(ao+4))))
	xN = *(*int32)(unsafe.Add(a, uint32((xM^kb)&bf<<(uint(aV)%32))+uint32(_consts[83])))
	kc = int32(uint32(kb)>>(uint(ap)%32)) ^ xN
	xO = int32(*(*uint8)(unsafe.Add(a, uint32(ao+5))))
	xP = *(*int32)(unsafe.Add(a, uint32((xO^kc)&bf<<(uint(aV)%32))+uint32(_consts[83])))
	kd = int32(uint32(kc)>>(uint(ap)%32)) ^ xP
	xQ = int32(*(*uint8)(unsafe.Add(a, uint32(ao+6))))
	xR = *(*int32)(unsafe.Add(a, uint32((xQ^kd)&bf<<(uint(aV)%32))+uint32(_consts[83])))
	ke = int32(uint32(kd)>>(uint(ap)%32)) ^ xR
	kf = 7
	xS = int32(*(*uint8)(unsafe.Add(a, uint32(ao+kf))))
	xT = *(*int32)(unsafe.Add(a, uint32((xS^ke)&bf<<(uint(aV)%32))+uint32(_consts[83])))
	kg = int32(uint32(ke)>>(uint(ap)%32)) ^ xT
	kh = ao + ap
	fn = j7 - ap
	if uint32(kf) < uint32(fn) {
		ao = kh
		j7 = fn
		fm = kg
		goto ce
	}
	bg = kh
	bh = fn
	dT = kg
	goto b8
by:
	kn = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bS = *(*int32)(unsafe.Add(a, uint32(b)+20))
	x9 = int32(*(*uint16)(unsafe.Add(a, uint32(kl)+20)))
	ko = *(*int32)(unsafe.Add(a, uint32(b)+32))
	fu = x9 - ko
	if uint32(kn) < uint32(bS+fu) {
		goto cf
	}
	c8 = bS
	eb = fu
	mM = ko
	mN = km
cg:
	if eb != 0 {
		goto ch
	}
ci:
	BR = *(*int32)(unsafe.Add(a, uint32(b)+20))
	gb = BR + eb
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = gb
	BS = *(*int32)(unsafe.Add(a, uint32(b)+28))
	BT = *(*int32)(unsafe.Add(a, uint32(BS)+44))
	mO = 0
	if base.B2i32(BT == mO)|base.B2i32(uint32(gb) <= uint32(c8)) == mO {
		goto cj
	}
ck:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	goto bz
cf:
	dU = kn - bS
	if dU != 0 {
		goto cl
	}
cm:
	fv = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = fv
	ye = *(*int32)(unsafe.Add(a, uint32(b)+28))
	yf = *(*int32)(unsafe.Add(a, uint32(ye)+44))
	kp = 0
	if base.B2i32(yf == kp)|base.B2i32(uint32(fv) <= uint32(bS)) == kp {
		goto cn
	}
co:
	zI = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = zI + dU
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	lo = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[77])))
	if lo == 16 {
		goto cp
	}
	if lo < 8 {
		goto cq
	}
	lt = *(*int32)(unsafe.Add(a, uint32(f)+20))
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = lt + 1
	zN = *(*int32)(unsafe.Add(a, uint32(f)+8))
	zO = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[78]))))
	*(*uint8)(unsafe.Add(a, uint32(lt+zN))) = uint8(zO)
	zP = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[82]))))
	*(*uint16)(unsafe.Add(a, uint32(f)+uint32(_consts[78]))) = uint16(zP)
	zQ = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[77])))
	lu = zQ - 8
cr:
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[77]))) = lu
cq:
	lv = *(*int32)(unsafe.Add(a, uint32(f)+20))
	lw = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if uint32(lv) < uint32(lw) {
		goto cs
	}
	as = lw
ct:
	if as == 0 {
		goto W
	}
	if as != 0 {
		goto cu
	}
cv:
	zT = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = zT + as
	zU = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = zU + as
	zV = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = zV + as
	zW = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = zW - as
	lx = *(*int32)(unsafe.Add(a, uint32(f)+20))
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = lx - as
	if as != lx {
		goto W
	}
	zX = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = zX
W:
	zY = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if zY != 0 {
		ak = b
		goto b
	}
	fP = fu - dU
	ly = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(ly) < uint32(fP) {
		goto cw
	}
	mL = fP
cx:
	BN = *(*int32)(unsafe.Add(a, uint32(b)+32))
	BO = *(*int32)(unsafe.Add(a, uint32(b)+28))
	BP = *(*int32)(unsafe.Add(a, uint32(BO)+16))
	c8 = 0
	eb = mL
	mM = BN
	mN = BP
	goto cg
cl:
	ya = *(*int32)(unsafe.Add(a, uint32(b)+8))
	yb = *(*int32)(unsafe.Add(a, uint32(b)+28))
	yc = *(*int32)(unsafe.Add(a, uint32(yb)+16))
	yd = *(*int32)(unsafe.Add(a, uint32(b)+32))
	base.MemoryCopy(m, ya+bS, yc+yd, dU)
	goto cm
cn:
	yg = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	yh = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aa = yh + bS
	bT = fv - bS
	bU = 0
	if aa == bU {
		goto cy
	}
	dV = yg ^ -1
	if 23 <= uint32(bT) {
		goto cz
	}
	fF = aa
	d1 = bT
	fG = dV
cA:
	if 8 <= uint32(d1) {
		goto cB
	}
	bk = fF
	bl = d1
	d2 = fG
cC:
	if bl == 0 {
		bm = d2
		goto e
	}
	zu = int32(*(*uint8)(unsafe.Add(a, uint32(bk))))
	zv = *(*int32)(unsafe.Add(a, uint32((zu^d2)&255<<2)+uint32(_consts[83])))
	fJ = zv ^ int32(uint32(d2)>>8)
	if bl == 1 {
		bm = fJ
		goto e
	}
	zw = int32(*(*uint8)(unsafe.Add(a, uint32(bk)+1)))
	lm = 2
	zx = *(*int32)(unsafe.Add(a, uint32((zw^fJ)&255<<(uint(lm)%32))+uint32(_consts[83])))
	fK = zx ^ int32(uint32(fJ)>>8)
	if bl == lm {
		bm = fK
		goto e
	}
	zy = int32(*(*uint8)(unsafe.Add(a, uint32(bk)+2)))
	zz = *(*int32)(unsafe.Add(a, uint32((zy^fK)&255<<2)+uint32(_consts[83])))
	fL = zz ^ int32(uint32(fK)>>8)
	if bl == 3 {
		bm = fL
		goto e
	}
	zA = int32(*(*uint8)(unsafe.Add(a, uint32(bk)+3)))
	zB = *(*int32)(unsafe.Add(a, uint32((zA^fL)&255<<2)+uint32(_consts[83])))
	fM = zB ^ int32(uint32(fL)>>8)
	if bl == 4 {
		bm = fM
		goto e
	}
	zC = int32(*(*uint8)(unsafe.Add(a, uint32(bk)+4)))
	zD = *(*int32)(unsafe.Add(a, uint32((zC^fM)&255<<2)+uint32(_consts[83])))
	fN = zD ^ int32(uint32(fM)>>8)
	if bl == 5 {
		bm = fN
		goto e
	}
	zE = int32(*(*uint8)(unsafe.Add(a, uint32(bk)+5)))
	zF = *(*int32)(unsafe.Add(a, uint32((zE^fN)&255<<2)+uint32(_consts[83])))
	fO = zF ^ int32(uint32(fN)>>8)
	if bl == 6 {
		bm = fO
		goto e
	}
	zG = int32(*(*uint8)(unsafe.Add(a, uint32(bk)+6)))
	zH = *(*int32)(unsafe.Add(a, uint32((zG^fO)&255<<2)+uint32(_consts[83])))
	bm = zH ^ int32(uint32(fO)>>8)
e:
	ln = bm ^ -1
cD:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = ln
	goto co
cy:
	ln = 0
	goto cD
cz:
	if aa&3 == 0 {
		bV = aa
		cv = bT
		cw = dV
		goto o
	}
	yi = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	yj = *(*int32)(unsafe.Add(a, uint32((yi^dV)&255<<2)+uint32(_consts[83])))
	fw = yj ^ int32(uint32(dV)>>8)
	kq = 1
	kr = bT - kq
	fx = 0
	ks = aa + kq
	if base.B2i32(kr == fx)|base.B2i32(ks&3 == fx) == fx {
		goto cE
	}
	bV = ks
	cv = kr
	cw = fw
o:
	fE = base.I32_div_u_s(cv, int32(20))
	ky = fE - 1
	if ky == 0 {
		goto cF
	}
	bW = bV
	kz = cw
	kA = 0
	kB = ky
	kC = bU
	kD = bU
	kE = bU
cG:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	yq = *(*int32)(unsafe.Add(a, uint32(bW)))
	dW = yq ^ kz
	cX = 22
	R = 1020
	yr = *(*int32)(unsafe.Add(a, uint32(int32(uint32(dW)>>(uint(cX)%32))&R)+uint32(_consts[84])))
	cY = 14
	ys = *(*int32)(unsafe.Add(a, uint32(int32(uint32(dW)>>(uint(cY)%32))&R)+uint32(_consts[85])))
	cZ = 6
	yt = *(*int32)(unsafe.Add(a, uint32(int32(uint32(dW)>>(uint(cZ)%32))&R)+uint32(_consts[86])))
	c0 = 255
	c1 = 2
	yu = *(*int32)(unsafe.Add(a, uint32(dW&c0<<(uint(c1)%32))+uint32(_consts[87])))
	kF = yr ^ (ys ^ (yt ^ yu))
	yv = *(*int32)(unsafe.Add(a, uint32(bW+16)))
	dX = yv ^ kC
	yw = *(*int32)(unsafe.Add(a, uint32(int32(uint32(dX)>>(uint(cX)%32))&R)+uint32(_consts[84])))
	yx = *(*int32)(unsafe.Add(a, uint32(int32(uint32(dX)>>(uint(cY)%32))&R)+uint32(_consts[85])))
	yy = *(*int32)(unsafe.Add(a, uint32(int32(uint32(dX)>>(uint(cZ)%32))&R)+uint32(_consts[86])))
	yz = *(*int32)(unsafe.Add(a, uint32(dX&c0<<(uint(c1)%32))+uint32(_consts[87])))
	kG = yw ^ (yx ^ (yy ^ yz))
	yA = *(*int32)(unsafe.Add(a, uint32(bW+12)))
	dY = yA ^ kD
	yB = *(*int32)(unsafe.Add(a, uint32(int32(uint32(dY)>>(uint(cX)%32))&R)+uint32(_consts[84])))
	yC = *(*int32)(unsafe.Add(a, uint32(int32(uint32(dY)>>(uint(cY)%32))&R)+uint32(_consts[85])))
	yD = *(*int32)(unsafe.Add(a, uint32(int32(uint32(dY)>>(uint(cZ)%32))&R)+uint32(_consts[86])))
	yE = *(*int32)(unsafe.Add(a, uint32(dY&c0<<(uint(c1)%32))+uint32(_consts[87])))
	kH = yB ^ (yC ^ (yD ^ yE))
	yF = *(*int32)(unsafe.Add(a, uint32(bW+8)))
	dZ = yF ^ kA
	yG = *(*int32)(unsafe.Add(a, uint32(int32(uint32(dZ)>>(uint(cX)%32))&R)+uint32(_consts[84])))
	yH = *(*int32)(unsafe.Add(a, uint32(int32(uint32(dZ)>>(uint(cY)%32))&R)+uint32(_consts[85])))
	yI = *(*int32)(unsafe.Add(a, uint32(int32(uint32(dZ)>>(uint(cZ)%32))&R)+uint32(_consts[86])))
	yJ = *(*int32)(unsafe.Add(a, uint32(dZ&c0<<(uint(c1)%32))+uint32(_consts[87])))
	kI = yG ^ (yH ^ (yI ^ yJ))
	yK = *(*int32)(unsafe.Add(a, uint32(bW+4)))
	d0 = yK ^ kE
	yL = *(*int32)(unsafe.Add(a, uint32(int32(uint32(d0)>>(uint(cX)%32))&R)+uint32(_consts[84])))
	yM = *(*int32)(unsafe.Add(a, uint32(int32(uint32(d0)>>(uint(cY)%32))&R)+uint32(_consts[85])))
	yN = *(*int32)(unsafe.Add(a, uint32(int32(uint32(d0)>>(uint(cZ)%32))&R)+uint32(_consts[86])))
	yO = *(*int32)(unsafe.Add(a, uint32(d0&c0<<(uint(c1)%32))+uint32(_consts[87])))
	kJ = yL ^ (yM ^ (yN ^ yO))
	kK = kB - 1
	if kK != 0 {
		bW = bW + 20
		kz = kF
		kA = kI
		kB = kK
		kC = kG
		kD = kH
		kE = kJ
		goto cG
	}
	kL = 20
	bX = bV + fE*kL - kL
	kM = kF
	kN = kI
	kO = kG
	kP = kH
	kQ = kJ
cH:
	yP = *(*int32)(unsafe.Add(a, uint32(bX)+16))
	yQ = *(*int32)(unsafe.Add(a, uint32(bX)+12))
	yR = *(*int32)(unsafe.Add(a, uint32(bX)+8))
	yS = *(*int32)(unsafe.Add(a, uint32(bX)+4))
	yT = *(*int32)(unsafe.Add(a, uint32(bX)))
	kR = yT ^ kM
	t = 8
	u = 255
	v = 2
	yU = *(*int32)(unsafe.Add(a, uint32(kR&u<<(uint(v)%32))+uint32(_consts[83])))
	kS = int32(uint32(kR)>>(uint(t)%32)) ^ yU
	yV = *(*int32)(unsafe.Add(a, uint32(kS&u<<(uint(v)%32))+uint32(_consts[83])))
	kT = int32(uint32(kS)>>(uint(t)%32)) ^ yV
	yW = *(*int32)(unsafe.Add(a, uint32(kT&u<<(uint(v)%32))+uint32(_consts[83])))
	kU = int32(uint32(kT)>>(uint(t)%32)) ^ yW
	yX = *(*int32)(unsafe.Add(a, uint32(kU&u<<(uint(v)%32))+uint32(_consts[83])))
	kV = yS ^ (yX ^ kQ) ^ int32(uint32(kU)>>(uint(t)%32))
	yY = *(*int32)(unsafe.Add(a, uint32(kV&u<<(uint(v)%32))+uint32(_consts[83])))
	kW = int32(uint32(kV)>>(uint(t)%32)) ^ yY
	yZ = *(*int32)(unsafe.Add(a, uint32(kW&u<<(uint(v)%32))+uint32(_consts[83])))
	kX = int32(uint32(kW)>>(uint(t)%32)) ^ yZ
	y0 = *(*int32)(unsafe.Add(a, uint32(kX&u<<(uint(v)%32))+uint32(_consts[83])))
	kY = int32(uint32(kX)>>(uint(t)%32)) ^ y0
	y1 = *(*int32)(unsafe.Add(a, uint32(kY&u<<(uint(v)%32))+uint32(_consts[83])))
	kZ = yR ^ (y1 ^ kN) ^ int32(uint32(kY)>>(uint(t)%32))
	y2 = *(*int32)(unsafe.Add(a, uint32(kZ&u<<(uint(v)%32))+uint32(_consts[83])))
	k0 = int32(uint32(kZ)>>(uint(t)%32)) ^ y2
	y3 = *(*int32)(unsafe.Add(a, uint32(k0&u<<(uint(v)%32))+uint32(_consts[83])))
	k1 = int32(uint32(k0)>>(uint(t)%32)) ^ y3
	y4 = *(*int32)(unsafe.Add(a, uint32(k1&u<<(uint(v)%32))+uint32(_consts[83])))
	k2 = int32(uint32(k1)>>(uint(t)%32)) ^ y4
	y5 = *(*int32)(unsafe.Add(a, uint32(k2&u<<(uint(v)%32))+uint32(_consts[83])))
	k3 = yQ ^ (y5 ^ kP) ^ int32(uint32(k2)>>(uint(t)%32))
	y6 = *(*int32)(unsafe.Add(a, uint32(k3&u<<(uint(v)%32))+uint32(_consts[83])))
	k4 = int32(uint32(k3)>>(uint(t)%32)) ^ y6
	y7 = *(*int32)(unsafe.Add(a, uint32(k4&u<<(uint(v)%32))+uint32(_consts[83])))
	k5 = int32(uint32(k4)>>(uint(t)%32)) ^ y7
	y8 = *(*int32)(unsafe.Add(a, uint32(k5&u<<(uint(v)%32))+uint32(_consts[83])))
	k6 = int32(uint32(k5)>>(uint(t)%32)) ^ y8
	y9 = *(*int32)(unsafe.Add(a, uint32(k6&u<<(uint(v)%32))+uint32(_consts[83])))
	k7 = yP ^ (y9 ^ kO) ^ int32(uint32(k6)>>(uint(t)%32))
	za = *(*int32)(unsafe.Add(a, uint32(k7&u<<(uint(v)%32))+uint32(_consts[83])))
	k8 = int32(uint32(k7)>>(uint(t)%32)) ^ za
	zb = *(*int32)(unsafe.Add(a, uint32(k8&u<<(uint(v)%32))+uint32(_consts[83])))
	k9 = int32(uint32(k8)>>(uint(t)%32)) ^ zb
	zc = *(*int32)(unsafe.Add(a, uint32(k9&u<<(uint(v)%32))+uint32(_consts[83])))
	la = int32(uint32(k9)>>(uint(t)%32)) ^ zc
	zd = *(*int32)(unsafe.Add(a, uint32(la&u<<(uint(v)%32))+uint32(_consts[83])))
	fF = bX + 20
	d1 = cv + fE*-20
	fG = int32(uint32(la)>>(uint(t)%32)) ^ zd
	goto cA
cE:
	yk = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+1)))
	fy = 2
	yl = *(*int32)(unsafe.Add(a, uint32((yk^fw)&255<<(uint(fy)%32))+uint32(_consts[83])))
	fz = yl ^ int32(uint32(fw)>>8)
	kt = bT - fy
	fA = 0
	ku = aa + fy
	if base.B2i32(kt == fA)|base.B2i32(ku&3 == fA) != fA {
		bV = ku
		cv = kt
		cw = fz
		goto o
	}
	ym = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+2)))
	yn = *(*int32)(unsafe.Add(a, uint32((ym^fz)&255<<2)+uint32(_consts[83])))
	fB = yn ^ int32(uint32(fz)>>8)
	fC = 3
	kv = bT - fC
	fD = 0
	kw = aa + fC
	if base.B2i32(kv == fD)|base.B2i32(kw&fC == fD) != fD {
		bV = kw
		cv = kv
		cw = fB
		goto o
	}
	yo = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+3)))
	yp = *(*int32)(unsafe.Add(a, uint32((yo^fB)&255<<2)+uint32(_consts[83])))
	kx = 4
	bV = aa + kx
	cv = bT - kx
	cw = yp ^ int32(uint32(fB)>>8)
	goto o
cF:
	bX = bV
	kM = cw
	kN = 0
	kO = bU
	kP = bU
	kQ = bU
	goto cH
cB:
	aq = fF
	lb = d1
	fH = fG
cI:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	ze = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	bj = 255
	aW = 2
	zf = *(*int32)(unsafe.Add(a, uint32((ze^fH)&bj<<(uint(aW)%32))+uint32(_consts[83])))
	ar = 8
	lc = zf ^ int32(uint32(fH)>>(uint(ar)%32))
	zg = int32(*(*uint8)(unsafe.Add(a, uint32(aq+1))))
	zh = *(*int32)(unsafe.Add(a, uint32((zg^lc)&bj<<(uint(aW)%32))+uint32(_consts[83])))
	ld = int32(uint32(lc)>>(uint(ar)%32)) ^ zh
	zi = int32(*(*uint8)(unsafe.Add(a, uint32(aq+aW))))
	zj = *(*int32)(unsafe.Add(a, uint32((zi^ld)&bj<<(uint(aW)%32))+uint32(_consts[83])))
	le = int32(uint32(ld)>>(uint(ar)%32)) ^ zj
	zk = int32(*(*uint8)(unsafe.Add(a, uint32(aq+3))))
	zl = *(*int32)(unsafe.Add(a, uint32((zk^le)&bj<<(uint(aW)%32))+uint32(_consts[83])))
	lf = int32(uint32(le)>>(uint(ar)%32)) ^ zl
	zm = int32(*(*uint8)(unsafe.Add(a, uint32(aq+4))))
	zn = *(*int32)(unsafe.Add(a, uint32((zm^lf)&bj<<(uint(aW)%32))+uint32(_consts[83])))
	lg = int32(uint32(lf)>>(uint(ar)%32)) ^ zn
	zo = int32(*(*uint8)(unsafe.Add(a, uint32(aq+5))))
	zp = *(*int32)(unsafe.Add(a, uint32((zo^lg)&bj<<(uint(aW)%32))+uint32(_consts[83])))
	lh = int32(uint32(lg)>>(uint(ar)%32)) ^ zp
	zq = int32(*(*uint8)(unsafe.Add(a, uint32(aq+6))))
	zr = *(*int32)(unsafe.Add(a, uint32((zq^lh)&bj<<(uint(aW)%32))+uint32(_consts[83])))
	li = int32(uint32(lh)>>(uint(ar)%32)) ^ zr
	lj = 7
	zs = int32(*(*uint8)(unsafe.Add(a, uint32(aq+lj))))
	zt = *(*int32)(unsafe.Add(a, uint32((zs^li)&bj<<(uint(aW)%32))+uint32(_consts[83])))
	lk = int32(uint32(li)>>(uint(ar)%32)) ^ zt
	ll = aq + ar
	fI = lb - ar
	if uint32(lj) < uint32(fI) {
		aq = ll
		lb = fI
		fH = lk
		goto cI
	}
	bk = ll
	bl = fI
	d2 = lk
	goto cC
cp:
	lp = *(*int32)(unsafe.Add(a, uint32(f)+20))
	lq = 1
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = lp + lq
	zJ = *(*int32)(unsafe.Add(a, uint32(f)+8))
	zK = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[78]))))
	*(*uint8)(unsafe.Add(a, uint32(lp+zJ))) = uint8(zK)
	lr = *(*int32)(unsafe.Add(a, uint32(f)+20))
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = lr + lq
	zL = *(*int32)(unsafe.Add(a, uint32(f)+8))
	zM = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[82]))))
	*(*uint8)(unsafe.Add(a, uint32(lr+zL))) = uint8(zM)
	ls = 0
	*(*uint16)(unsafe.Add(a, uint32(f)+uint32(_consts[78]))) = uint16(ls)
	lu = ls
	goto cr
cs:
	as = lv
	goto ct
cu:
	zR = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	zS = *(*int32)(unsafe.Add(a, uint32(f)+16))
	base.MemoryCopy(m, zR, zS, as)
	goto cv
cw:
	lz = fP
	c2 = ly
cJ:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if c2 != 0 {
		goto cK
	}
cL:
	aX = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aX
	z3 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	z4 = *(*int32)(unsafe.Add(a, uint32(z3)+44))
	fQ = 0
	if base.B2i32(z4 == fQ)|base.B2i32(aX == fQ) == fQ {
		goto cM
	}
cN:
	Bw = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Bw + c2
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	mA = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[77])))
	if mA == 16 {
		goto cO
	}
	if mA < 8 {
		goto cP
	}
	mF = *(*int32)(unsafe.Add(a, uint32(g)+20))
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = mF + 1
	BB = *(*int32)(unsafe.Add(a, uint32(g)+8))
	BC = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[78]))))
	*(*uint8)(unsafe.Add(a, uint32(mF+BB))) = uint8(BC)
	BD = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[82]))))
	*(*uint16)(unsafe.Add(a, uint32(g)+uint32(_consts[78]))) = uint16(BD)
	BE = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[77])))
	mG = BE - 8
cQ:
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[77]))) = mG
cP:
	mH = *(*int32)(unsafe.Add(a, uint32(g)+20))
	mI = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if uint32(mH) < uint32(mI) {
		goto cR
	}
	av = mI
cS:
	if av == 0 {
		goto X
	}
	if av != 0 {
		goto cT
	}
cU:
	BH = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = BH + av
	BI = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = BI + av
	BJ = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = BJ + av
	BK = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = BK - av
	mJ = *(*int32)(unsafe.Add(a, uint32(g)+20))
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = mJ - av
	if av != mJ {
		goto X
	}
	BL = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = BL
X:
	BM = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if BM != 0 {
		ak = b
		goto b
	}
	ga = lz - c2
	mK = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(mK) < uint32(ga) {
		lz = ga
		c2 = mK
		goto cJ
	}
	mL = ga
	goto cx
cK:
	zZ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	z0 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	z1 = *(*int32)(unsafe.Add(a, uint32(z0)+16))
	z2 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	base.MemoryCopy(m, zZ, z1+z2, c2)
	goto cL
cM:
	z5 = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	ab = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bY = 0
	if ab == bY {
		goto cV
	}
	d3 = z5 ^ -1
	if 23 <= uint32(aX) {
		goto cW
	}
	f0 = ab
	d9 = aX
	f1 = d3
cX:
	if 8 <= uint32(d9) {
		goto cY
	}
	bo = f0
	bp = d9
	ea = f1
cZ:
	if bp == 0 {
		bq = ea
		goto f
	}
	Bi = int32(*(*uint8)(unsafe.Add(a, uint32(bo))))
	Bj = *(*int32)(unsafe.Add(a, uint32((Bi^ea)&255<<2)+uint32(_consts[83])))
	f4 = Bj ^ int32(uint32(ea)>>8)
	if bp == 1 {
		bq = f4
		goto f
	}
	Bk = int32(*(*uint8)(unsafe.Add(a, uint32(bo)+1)))
	my = 2
	Bl = *(*int32)(unsafe.Add(a, uint32((Bk^f4)&255<<(uint(my)%32))+uint32(_consts[83])))
	f5 = Bl ^ int32(uint32(f4)>>8)
	if bp == my {
		bq = f5
		goto f
	}
	Bm = int32(*(*uint8)(unsafe.Add(a, uint32(bo)+2)))
	Bn = *(*int32)(unsafe.Add(a, uint32((Bm^f5)&255<<2)+uint32(_consts[83])))
	f6 = Bn ^ int32(uint32(f5)>>8)
	if bp == 3 {
		bq = f6
		goto f
	}
	Bo = int32(*(*uint8)(unsafe.Add(a, uint32(bo)+3)))
	Bp = *(*int32)(unsafe.Add(a, uint32((Bo^f6)&255<<2)+uint32(_consts[83])))
	f7 = Bp ^ int32(uint32(f6)>>8)
	if bp == 4 {
		bq = f7
		goto f
	}
	Bq = int32(*(*uint8)(unsafe.Add(a, uint32(bo)+4)))
	Br = *(*int32)(unsafe.Add(a, uint32((Bq^f7)&255<<2)+uint32(_consts[83])))
	f8 = Br ^ int32(uint32(f7)>>8)
	if bp == 5 {
		bq = f8
		goto f
	}
	Bs = int32(*(*uint8)(unsafe.Add(a, uint32(bo)+5)))
	Bt = *(*int32)(unsafe.Add(a, uint32((Bs^f8)&255<<2)+uint32(_consts[83])))
	f9 = Bt ^ int32(uint32(f8)>>8)
	if bp == 6 {
		bq = f9
		goto f
	}
	Bu = int32(*(*uint8)(unsafe.Add(a, uint32(bo)+6)))
	Bv = *(*int32)(unsafe.Add(a, uint32((Bu^f9)&255<<2)+uint32(_consts[83])))
	bq = Bv ^ int32(uint32(f9)>>8)
f:
	mz = bq ^ -1
c0:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = mz
	goto cN
cV:
	mz = 0
	goto c0
cW:
	if ab&3 == 0 {
		bZ = ab
		cx = aX
		cy = d3
		goto p
	}
	z6 = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	z7 = *(*int32)(unsafe.Add(a, uint32((z6^d3)&255<<2)+uint32(_consts[83])))
	fR = z7 ^ int32(uint32(d3)>>8)
	lA = 1
	lB = aX - lA
	fS = 0
	lC = ab + lA
	if base.B2i32(lB == fS)|base.B2i32(lC&3 == fS) == fS {
		goto c1
	}
	bZ = lC
	cx = lB
	cy = fR
p:
	fZ = base.I32_div_u_s(cx, int32(20))
	lI = fZ - 1
	if lI == 0 {
		goto c2
	}
	b0 = bZ
	lJ = cy
	lK = 0
	lL = lI
	lM = bY
	lN = bY
	lO = bY
c3:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	Ae = *(*int32)(unsafe.Add(a, uint32(b0)))
	d4 = Ae ^ lJ
	c3 = 22
	S = 1020
	Af = *(*int32)(unsafe.Add(a, uint32(int32(uint32(d4)>>(uint(c3)%32))&S)+uint32(_consts[84])))
	c4 = 14
	Ag = *(*int32)(unsafe.Add(a, uint32(int32(uint32(d4)>>(uint(c4)%32))&S)+uint32(_consts[85])))
	c5 = 6
	Ah = *(*int32)(unsafe.Add(a, uint32(int32(uint32(d4)>>(uint(c5)%32))&S)+uint32(_consts[86])))
	c6 = 255
	c7 = 2
	Ai = *(*int32)(unsafe.Add(a, uint32(d4&c6<<(uint(c7)%32))+uint32(_consts[87])))
	lP = Af ^ (Ag ^ (Ah ^ Ai))
	Aj = *(*int32)(unsafe.Add(a, uint32(b0+16)))
	d5 = Aj ^ lM
	Ak = *(*int32)(unsafe.Add(a, uint32(int32(uint32(d5)>>(uint(c3)%32))&S)+uint32(_consts[84])))
	Al = *(*int32)(unsafe.Add(a, uint32(int32(uint32(d5)>>(uint(c4)%32))&S)+uint32(_consts[85])))
	Am = *(*int32)(unsafe.Add(a, uint32(int32(uint32(d5)>>(uint(c5)%32))&S)+uint32(_consts[86])))
	An = *(*int32)(unsafe.Add(a, uint32(d5&c6<<(uint(c7)%32))+uint32(_consts[87])))
	lQ = Ak ^ (Al ^ (Am ^ An))
	Ao = *(*int32)(unsafe.Add(a, uint32(b0+12)))
	d6 = Ao ^ lN
	Ap = *(*int32)(unsafe.Add(a, uint32(int32(uint32(d6)>>(uint(c3)%32))&S)+uint32(_consts[84])))
	Aq = *(*int32)(unsafe.Add(a, uint32(int32(uint32(d6)>>(uint(c4)%32))&S)+uint32(_consts[85])))
	Ar = *(*int32)(unsafe.Add(a, uint32(int32(uint32(d6)>>(uint(c5)%32))&S)+uint32(_consts[86])))
	As = *(*int32)(unsafe.Add(a, uint32(d6&c6<<(uint(c7)%32))+uint32(_consts[87])))
	lR = Ap ^ (Aq ^ (Ar ^ As))
	At = *(*int32)(unsafe.Add(a, uint32(b0+8)))
	d7 = At ^ lK
	Au = *(*int32)(unsafe.Add(a, uint32(int32(uint32(d7)>>(uint(c3)%32))&S)+uint32(_consts[84])))
	Av = *(*int32)(unsafe.Add(a, uint32(int32(uint32(d7)>>(uint(c4)%32))&S)+uint32(_consts[85])))
	Aw = *(*int32)(unsafe.Add(a, uint32(int32(uint32(d7)>>(uint(c5)%32))&S)+uint32(_consts[86])))
	Ax = *(*int32)(unsafe.Add(a, uint32(d7&c6<<(uint(c7)%32))+uint32(_consts[87])))
	lS = Au ^ (Av ^ (Aw ^ Ax))
	Ay = *(*int32)(unsafe.Add(a, uint32(b0+4)))
	d8 = Ay ^ lO
	Az = *(*int32)(unsafe.Add(a, uint32(int32(uint32(d8)>>(uint(c3)%32))&S)+uint32(_consts[84])))
	AA = *(*int32)(unsafe.Add(a, uint32(int32(uint32(d8)>>(uint(c4)%32))&S)+uint32(_consts[85])))
	AB = *(*int32)(unsafe.Add(a, uint32(int32(uint32(d8)>>(uint(c5)%32))&S)+uint32(_consts[86])))
	AC = *(*int32)(unsafe.Add(a, uint32(d8&c6<<(uint(c7)%32))+uint32(_consts[87])))
	lT = Az ^ (AA ^ (AB ^ AC))
	lU = lL - 1
	if lU != 0 {
		b0 = b0 + 20
		lJ = lP
		lK = lS
		lL = lU
		lM = lQ
		lN = lR
		lO = lT
		goto c3
	}
	lV = 20
	b1 = bZ + fZ*lV - lV
	lW = lP
	lX = lS
	lY = lQ
	lZ = lR
	l2 = lT
c4:
	AD = *(*int32)(unsafe.Add(a, uint32(b1)+16))
	AE = *(*int32)(unsafe.Add(a, uint32(b1)+12))
	AF = *(*int32)(unsafe.Add(a, uint32(b1)+8))
	AG = *(*int32)(unsafe.Add(a, uint32(b1)+4))
	AH = *(*int32)(unsafe.Add(a, uint32(b1)))
	l3 = AH ^ lW
	w = 8
	x = 255
	y = 2
	AI = *(*int32)(unsafe.Add(a, uint32(l3&x<<(uint(y)%32))+uint32(_consts[83])))
	l4 = int32(uint32(l3)>>(uint(w)%32)) ^ AI
	AJ = *(*int32)(unsafe.Add(a, uint32(l4&x<<(uint(y)%32))+uint32(_consts[83])))
	l5 = int32(uint32(l4)>>(uint(w)%32)) ^ AJ
	AK = *(*int32)(unsafe.Add(a, uint32(l5&x<<(uint(y)%32))+uint32(_consts[83])))
	l6 = int32(uint32(l5)>>(uint(w)%32)) ^ AK
	AL = *(*int32)(unsafe.Add(a, uint32(l6&x<<(uint(y)%32))+uint32(_consts[83])))
	l7 = AG ^ (AL ^ l2) ^ int32(uint32(l6)>>(uint(w)%32))
	AM = *(*int32)(unsafe.Add(a, uint32(l7&x<<(uint(y)%32))+uint32(_consts[83])))
	l8 = int32(uint32(l7)>>(uint(w)%32)) ^ AM
	AN = *(*int32)(unsafe.Add(a, uint32(l8&x<<(uint(y)%32))+uint32(_consts[83])))
	l9 = int32(uint32(l8)>>(uint(w)%32)) ^ AN
	AO = *(*int32)(unsafe.Add(a, uint32(l9&x<<(uint(y)%32))+uint32(_consts[83])))
	ma = int32(uint32(l9)>>(uint(w)%32)) ^ AO
	AP = *(*int32)(unsafe.Add(a, uint32(ma&x<<(uint(y)%32))+uint32(_consts[83])))
	mb = AF ^ (AP ^ lX) ^ int32(uint32(ma)>>(uint(w)%32))
	AQ = *(*int32)(unsafe.Add(a, uint32(mb&x<<(uint(y)%32))+uint32(_consts[83])))
	mc = int32(uint32(mb)>>(uint(w)%32)) ^ AQ
	AR = *(*int32)(unsafe.Add(a, uint32(mc&x<<(uint(y)%32))+uint32(_consts[83])))
	md = int32(uint32(mc)>>(uint(w)%32)) ^ AR
	AS = *(*int32)(unsafe.Add(a, uint32(md&x<<(uint(y)%32))+uint32(_consts[83])))
	me = int32(uint32(md)>>(uint(w)%32)) ^ AS
	AT = *(*int32)(unsafe.Add(a, uint32(me&x<<(uint(y)%32))+uint32(_consts[83])))
	mf = AE ^ (AT ^ lZ) ^ int32(uint32(me)>>(uint(w)%32))
	AU = *(*int32)(unsafe.Add(a, uint32(mf&x<<(uint(y)%32))+uint32(_consts[83])))
	mg = int32(uint32(mf)>>(uint(w)%32)) ^ AU
	AV = *(*int32)(unsafe.Add(a, uint32(mg&x<<(uint(y)%32))+uint32(_consts[83])))
	mh = int32(uint32(mg)>>(uint(w)%32)) ^ AV
	AW = *(*int32)(unsafe.Add(a, uint32(mh&x<<(uint(y)%32))+uint32(_consts[83])))
	mi = int32(uint32(mh)>>(uint(w)%32)) ^ AW
	AX = *(*int32)(unsafe.Add(a, uint32(mi&x<<(uint(y)%32))+uint32(_consts[83])))
	mj = AD ^ (AX ^ lY) ^ int32(uint32(mi)>>(uint(w)%32))
	AY = *(*int32)(unsafe.Add(a, uint32(mj&x<<(uint(y)%32))+uint32(_consts[83])))
	mk = int32(uint32(mj)>>(uint(w)%32)) ^ AY
	AZ = *(*int32)(unsafe.Add(a, uint32(mk&x<<(uint(y)%32))+uint32(_consts[83])))
	ml = int32(uint32(mk)>>(uint(w)%32)) ^ AZ
	A0 = *(*int32)(unsafe.Add(a, uint32(ml&x<<(uint(y)%32))+uint32(_consts[83])))
	mm = int32(uint32(ml)>>(uint(w)%32)) ^ A0
	A1 = *(*int32)(unsafe.Add(a, uint32(mm&x<<(uint(y)%32))+uint32(_consts[83])))
	f0 = b1 + 20
	d9 = cx + fZ*-20
	f1 = int32(uint32(mm)>>(uint(w)%32)) ^ A1
	goto cX
c1:
	z8 = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+1)))
	fT = 2
	z9 = *(*int32)(unsafe.Add(a, uint32((z8^fR)&255<<(uint(fT)%32))+uint32(_consts[83])))
	fU = z9 ^ int32(uint32(fR)>>8)
	lD = aX - fT
	fV = 0
	lE = ab + fT
	if base.B2i32(lD == fV)|base.B2i32(lE&3 == fV) != fV {
		bZ = lE
		cx = lD
		cy = fU
		goto p
	}
	Aa = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+2)))
	Ab = *(*int32)(unsafe.Add(a, uint32((Aa^fU)&255<<2)+uint32(_consts[83])))
	fW = Ab ^ int32(uint32(fU)>>8)
	fX = 3
	lF = aX - fX
	fY = 0
	lG = ab + fX
	if base.B2i32(lF == fY)|base.B2i32(lG&fX == fY) != fY {
		bZ = lG
		cx = lF
		cy = fW
		goto p
	}
	Ac = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+3)))
	Ad = *(*int32)(unsafe.Add(a, uint32((Ac^fW)&255<<2)+uint32(_consts[83])))
	lH = 4
	bZ = ab + lH
	cx = aX - lH
	cy = Ad ^ int32(uint32(fW)>>8)
	goto p
c2:
	b1 = bZ
	lW = cy
	lX = 0
	lY = bY
	lZ = bY
	l2 = bY
	goto c4
cY:
	at = f0
	mn = d9
	f2 = f1
c5:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	A2 = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	bn = 255
	aY = 2
	A3 = *(*int32)(unsafe.Add(a, uint32((A2^f2)&bn<<(uint(aY)%32))+uint32(_consts[83])))
	au = 8
	mo = A3 ^ int32(uint32(f2)>>(uint(au)%32))
	A4 = int32(*(*uint8)(unsafe.Add(a, uint32(at+1))))
	A5 = *(*int32)(unsafe.Add(a, uint32((A4^mo)&bn<<(uint(aY)%32))+uint32(_consts[83])))
	mp = int32(uint32(mo)>>(uint(au)%32)) ^ A5
	A6 = int32(*(*uint8)(unsafe.Add(a, uint32(at+aY))))
	A7 = *(*int32)(unsafe.Add(a, uint32((A6^mp)&bn<<(uint(aY)%32))+uint32(_consts[83])))
	mq = int32(uint32(mp)>>(uint(au)%32)) ^ A7
	A8 = int32(*(*uint8)(unsafe.Add(a, uint32(at+3))))
	A9 = *(*int32)(unsafe.Add(a, uint32((A8^mq)&bn<<(uint(aY)%32))+uint32(_consts[83])))
	mr = int32(uint32(mq)>>(uint(au)%32)) ^ A9
	Ba = int32(*(*uint8)(unsafe.Add(a, uint32(at+4))))
	Bb = *(*int32)(unsafe.Add(a, uint32((Ba^mr)&bn<<(uint(aY)%32))+uint32(_consts[83])))
	ms = int32(uint32(mr)>>(uint(au)%32)) ^ Bb
	Bc = int32(*(*uint8)(unsafe.Add(a, uint32(at+5))))
	Bd = *(*int32)(unsafe.Add(a, uint32((Bc^ms)&bn<<(uint(aY)%32))+uint32(_consts[83])))
	mt = int32(uint32(ms)>>(uint(au)%32)) ^ Bd
	Be = int32(*(*uint8)(unsafe.Add(a, uint32(at+6))))
	Bf = *(*int32)(unsafe.Add(a, uint32((Be^mt)&bn<<(uint(aY)%32))+uint32(_consts[83])))
	mu = int32(uint32(mt)>>(uint(au)%32)) ^ Bf
	mv = 7
	Bg = int32(*(*uint8)(unsafe.Add(a, uint32(at+mv))))
	Bh = *(*int32)(unsafe.Add(a, uint32((Bg^mu)&bn<<(uint(aY)%32))+uint32(_consts[83])))
	mw = int32(uint32(mu)>>(uint(au)%32)) ^ Bh
	mx = at + au
	f3 = mn - au
	if uint32(mv) < uint32(f3) {
		at = mx
		mn = f3
		f2 = mw
		goto c5
	}
	bo = mx
	bp = f3
	ea = mw
	goto cZ
cO:
	mB = *(*int32)(unsafe.Add(a, uint32(g)+20))
	mC = 1
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = mB + mC
	Bx = *(*int32)(unsafe.Add(a, uint32(g)+8))
	By = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[78]))))
	*(*uint8)(unsafe.Add(a, uint32(mB+Bx))) = uint8(By)
	mD = *(*int32)(unsafe.Add(a, uint32(g)+20))
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = mD + mC
	Bz = *(*int32)(unsafe.Add(a, uint32(g)+8))
	BA = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[82]))))
	*(*uint8)(unsafe.Add(a, uint32(mD+Bz))) = uint8(BA)
	mE = 0
	*(*uint16)(unsafe.Add(a, uint32(g)+uint32(_consts[78]))) = uint16(mE)
	mG = mE
	goto cQ
cR:
	av = mH
	goto cS
cT:
	BF = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	BG = *(*int32)(unsafe.Add(a, uint32(g)+16))
	base.MemoryCopy(m, BF, BG, av)
	goto cU
ch:
	BQ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	base.MemoryCopy(m, BQ+c8, mM+mN, eb)
	goto ci
cj:
	BU = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	BV = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ac = BV + c8
	b2 = gb - c8
	b3 = 0
	if ac == b3 {
		goto c6
	}
	ec = BU ^ -1
	if 23 <= uint32(b2) {
		goto c7
	}
	gl = ac
	ei = b2
	gm = ec
c8:
	if 8 <= uint32(ei) {
		goto c9
	}
	bs = gl
	bt = ei
	ej = gm
da:
	if bt == 0 {
		bu = ej
		goto g
	}
	C8 = int32(*(*uint8)(unsafe.Add(a, uint32(bs))))
	C9 = *(*int32)(unsafe.Add(a, uint32((C8^ej)&255<<2)+uint32(_consts[83])))
	gq = C9 ^ int32(uint32(ej)>>8)
	if bt == 1 {
		bu = gq
		goto g
	}
	Da = int32(*(*uint8)(unsafe.Add(a, uint32(bs)+1)))
	nL = 2
	Db = *(*int32)(unsafe.Add(a, uint32((Da^gq)&255<<(uint(nL)%32))+uint32(_consts[83])))
	gr = Db ^ int32(uint32(gq)>>8)
	if bt == nL {
		bu = gr
		goto g
	}
	Dc = int32(*(*uint8)(unsafe.Add(a, uint32(bs)+2)))
	Dd = *(*int32)(unsafe.Add(a, uint32((Dc^gr)&255<<2)+uint32(_consts[83])))
	gs = Dd ^ int32(uint32(gr)>>8)
	if bt == 3 {
		bu = gs
		goto g
	}
	De = int32(*(*uint8)(unsafe.Add(a, uint32(bs)+3)))
	Df = *(*int32)(unsafe.Add(a, uint32((De^gs)&255<<2)+uint32(_consts[83])))
	gt = Df ^ int32(uint32(gs)>>8)
	if bt == 4 {
		bu = gt
		goto g
	}
	Dg = int32(*(*uint8)(unsafe.Add(a, uint32(bs)+4)))
	Dh = *(*int32)(unsafe.Add(a, uint32((Dg^gt)&255<<2)+uint32(_consts[83])))
	gu = Dh ^ int32(uint32(gt)>>8)
	if bt == 5 {
		bu = gu
		goto g
	}
	Di = int32(*(*uint8)(unsafe.Add(a, uint32(bs)+5)))
	Dj = *(*int32)(unsafe.Add(a, uint32((Di^gu)&255<<2)+uint32(_consts[83])))
	gv = Dj ^ int32(uint32(gu)>>8)
	if bt == 6 {
		bu = gv
		goto g
	}
	Dk = int32(*(*uint8)(unsafe.Add(a, uint32(bs)+6)))
	Dl = *(*int32)(unsafe.Add(a, uint32((Dk^gv)&255<<2)+uint32(_consts[83])))
	bu = Dl ^ int32(uint32(gv)>>8)
g:
	nM = bu ^ -1
db:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = nM
	goto ck
c6:
	nM = 0
	goto db
c7:
	if ac&3 == 0 {
		b4 = ac
		cz = b2
		cA = ec
		goto q
	}
	BW = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	BX = *(*int32)(unsafe.Add(a, uint32((BW^ec)&255<<2)+uint32(_consts[83])))
	gc = BX ^ int32(uint32(ec)>>8)
	mP = 1
	mQ = b2 - mP
	gd = 0
	mR = ac + mP
	if base.B2i32(mQ == gd)|base.B2i32(mR&3 == gd) == gd {
		goto dc
	}
	b4 = mR
	cz = mQ
	cA = gc
q:
	gk = base.I32_div_u_s(cz, int32(20))
	mX = gk - 1
	if mX == 0 {
		goto dd
	}
	b5 = b4
	mY = cA
	mZ = 0
	m0 = mX
	m1 = b3
	m2 = b3
	m3 = b3
de:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	B4 = *(*int32)(unsafe.Add(a, uint32(b5)))
	ed = B4 ^ mY
	c9 = 22
	T = 1020
	B5 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ed)>>(uint(c9)%32))&T)+uint32(_consts[84])))
	da = 14
	B6 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ed)>>(uint(da)%32))&T)+uint32(_consts[85])))
	db = 6
	B7 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ed)>>(uint(db)%32))&T)+uint32(_consts[86])))
	dc = 255
	dd = 2
	B8 = *(*int32)(unsafe.Add(a, uint32(ed&dc<<(uint(dd)%32))+uint32(_consts[87])))
	m4 = B5 ^ (B6 ^ (B7 ^ B8))
	B9 = *(*int32)(unsafe.Add(a, uint32(b5+16)))
	ee = B9 ^ m1
	Ca = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ee)>>(uint(c9)%32))&T)+uint32(_consts[84])))
	Cb = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ee)>>(uint(da)%32))&T)+uint32(_consts[85])))
	Cc = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ee)>>(uint(db)%32))&T)+uint32(_consts[86])))
	Cd = *(*int32)(unsafe.Add(a, uint32(ee&dc<<(uint(dd)%32))+uint32(_consts[87])))
	m5 = Ca ^ (Cb ^ (Cc ^ Cd))
	Ce = *(*int32)(unsafe.Add(a, uint32(b5+12)))
	ef = Ce ^ m2
	Cf = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ef)>>(uint(c9)%32))&T)+uint32(_consts[84])))
	Cg = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ef)>>(uint(da)%32))&T)+uint32(_consts[85])))
	Ch = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ef)>>(uint(db)%32))&T)+uint32(_consts[86])))
	Ci = *(*int32)(unsafe.Add(a, uint32(ef&dc<<(uint(dd)%32))+uint32(_consts[87])))
	m6 = Cf ^ (Cg ^ (Ch ^ Ci))
	Cj = *(*int32)(unsafe.Add(a, uint32(b5+8)))
	eg = Cj ^ mZ
	Ck = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eg)>>(uint(c9)%32))&T)+uint32(_consts[84])))
	Cl = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eg)>>(uint(da)%32))&T)+uint32(_consts[85])))
	Cm = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eg)>>(uint(db)%32))&T)+uint32(_consts[86])))
	Cn = *(*int32)(unsafe.Add(a, uint32(eg&dc<<(uint(dd)%32))+uint32(_consts[87])))
	m7 = Ck ^ (Cl ^ (Cm ^ Cn))
	Co = *(*int32)(unsafe.Add(a, uint32(b5+4)))
	eh = Co ^ m3
	Cp = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eh)>>(uint(c9)%32))&T)+uint32(_consts[84])))
	Cq = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eh)>>(uint(da)%32))&T)+uint32(_consts[85])))
	Cr = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eh)>>(uint(db)%32))&T)+uint32(_consts[86])))
	Cs = *(*int32)(unsafe.Add(a, uint32(eh&dc<<(uint(dd)%32))+uint32(_consts[87])))
	m8 = Cp ^ (Cq ^ (Cr ^ Cs))
	m9 = m0 - 1
	if m9 != 0 {
		b5 = b5 + 20
		mY = m4
		mZ = m7
		m0 = m9
		m1 = m5
		m2 = m6
		m3 = m8
		goto de
	}
	na = 20
	b6 = b4 + gk*na - na
	nb = m4
	nc = m7
	nd = m5
	ne = m6
	nf = m8
df:
	Ct = *(*int32)(unsafe.Add(a, uint32(b6)+16))
	Cu = *(*int32)(unsafe.Add(a, uint32(b6)+12))
	Cv = *(*int32)(unsafe.Add(a, uint32(b6)+8))
	Cw = *(*int32)(unsafe.Add(a, uint32(b6)+4))
	Cx = *(*int32)(unsafe.Add(a, uint32(b6)))
	ng = Cx ^ nb
	z = 8
	A = 255
	B = 2
	Cy = *(*int32)(unsafe.Add(a, uint32(ng&A<<(uint(B)%32))+uint32(_consts[83])))
	nh = int32(uint32(ng)>>(uint(z)%32)) ^ Cy
	Cz = *(*int32)(unsafe.Add(a, uint32(nh&A<<(uint(B)%32))+uint32(_consts[83])))
	ni = int32(uint32(nh)>>(uint(z)%32)) ^ Cz
	CA = *(*int32)(unsafe.Add(a, uint32(ni&A<<(uint(B)%32))+uint32(_consts[83])))
	nj = int32(uint32(ni)>>(uint(z)%32)) ^ CA
	CB = *(*int32)(unsafe.Add(a, uint32(nj&A<<(uint(B)%32))+uint32(_consts[83])))
	nk = Cw ^ (CB ^ nf) ^ int32(uint32(nj)>>(uint(z)%32))
	CC = *(*int32)(unsafe.Add(a, uint32(nk&A<<(uint(B)%32))+uint32(_consts[83])))
	nl = int32(uint32(nk)>>(uint(z)%32)) ^ CC
	CD = *(*int32)(unsafe.Add(a, uint32(nl&A<<(uint(B)%32))+uint32(_consts[83])))
	nm = int32(uint32(nl)>>(uint(z)%32)) ^ CD
	CE = *(*int32)(unsafe.Add(a, uint32(nm&A<<(uint(B)%32))+uint32(_consts[83])))
	nn = int32(uint32(nm)>>(uint(z)%32)) ^ CE
	CF = *(*int32)(unsafe.Add(a, uint32(nn&A<<(uint(B)%32))+uint32(_consts[83])))
	no = Cv ^ (CF ^ nc) ^ int32(uint32(nn)>>(uint(z)%32))
	CG = *(*int32)(unsafe.Add(a, uint32(no&A<<(uint(B)%32))+uint32(_consts[83])))
	np = int32(uint32(no)>>(uint(z)%32)) ^ CG
	CH = *(*int32)(unsafe.Add(a, uint32(np&A<<(uint(B)%32))+uint32(_consts[83])))
	nq = int32(uint32(np)>>(uint(z)%32)) ^ CH
	CI = *(*int32)(unsafe.Add(a, uint32(nq&A<<(uint(B)%32))+uint32(_consts[83])))
	nr = int32(uint32(nq)>>(uint(z)%32)) ^ CI
	CJ = *(*int32)(unsafe.Add(a, uint32(nr&A<<(uint(B)%32))+uint32(_consts[83])))
	ns = Cu ^ (CJ ^ ne) ^ int32(uint32(nr)>>(uint(z)%32))
	CK = *(*int32)(unsafe.Add(a, uint32(ns&A<<(uint(B)%32))+uint32(_consts[83])))
	nt = int32(uint32(ns)>>(uint(z)%32)) ^ CK
	CL = *(*int32)(unsafe.Add(a, uint32(nt&A<<(uint(B)%32))+uint32(_consts[83])))
	nu = int32(uint32(nt)>>(uint(z)%32)) ^ CL
	CM = *(*int32)(unsafe.Add(a, uint32(nu&A<<(uint(B)%32))+uint32(_consts[83])))
	nv = int32(uint32(nu)>>(uint(z)%32)) ^ CM
	CN = *(*int32)(unsafe.Add(a, uint32(nv&A<<(uint(B)%32))+uint32(_consts[83])))
	nw = Ct ^ (CN ^ nd) ^ int32(uint32(nv)>>(uint(z)%32))
	CO = *(*int32)(unsafe.Add(a, uint32(nw&A<<(uint(B)%32))+uint32(_consts[83])))
	nx = int32(uint32(nw)>>(uint(z)%32)) ^ CO
	CP = *(*int32)(unsafe.Add(a, uint32(nx&A<<(uint(B)%32))+uint32(_consts[83])))
	ny = int32(uint32(nx)>>(uint(z)%32)) ^ CP
	CQ = *(*int32)(unsafe.Add(a, uint32(ny&A<<(uint(B)%32))+uint32(_consts[83])))
	nz = int32(uint32(ny)>>(uint(z)%32)) ^ CQ
	CR = *(*int32)(unsafe.Add(a, uint32(nz&A<<(uint(B)%32))+uint32(_consts[83])))
	gl = b6 + 20
	ei = cz + gk*-20
	gm = int32(uint32(nz)>>(uint(z)%32)) ^ CR
	goto c8
dc:
	BY = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+1)))
	ge = 2
	BZ = *(*int32)(unsafe.Add(a, uint32((BY^gc)&255<<(uint(ge)%32))+uint32(_consts[83])))
	gf = BZ ^ int32(uint32(gc)>>8)
	mS = b2 - ge
	gg = 0
	mT = ac + ge
	if base.B2i32(mS == gg)|base.B2i32(mT&3 == gg) != gg {
		b4 = mT
		cz = mS
		cA = gf
		goto q
	}
	B0 = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+2)))
	B1 = *(*int32)(unsafe.Add(a, uint32((B0^gf)&255<<2)+uint32(_consts[83])))
	gh = B1 ^ int32(uint32(gf)>>8)
	gi = 3
	mU = b2 - gi
	gj = 0
	mV = ac + gi
	if base.B2i32(mU == gj)|base.B2i32(mV&gi == gj) != gj {
		b4 = mV
		cz = mU
		cA = gh
		goto q
	}
	B2 = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+3)))
	B3 = *(*int32)(unsafe.Add(a, uint32((B2^gh)&255<<2)+uint32(_consts[83])))
	mW = 4
	b4 = ac + mW
	cz = b2 - mW
	cA = B3 ^ int32(uint32(gh)>>8)
	goto q
dd:
	b6 = b4
	nb = cA
	nc = 0
	nd = b3
	ne = b3
	nf = b3
	goto df
c9:
	aw = gl
	nA = ei
	gn = gm
dg:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	CS = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	br = 255
	aZ = 2
	CT = *(*int32)(unsafe.Add(a, uint32((CS^gn)&br<<(uint(aZ)%32))+uint32(_consts[83])))
	ax = 8
	nB = CT ^ int32(uint32(gn)>>(uint(ax)%32))
	CU = int32(*(*uint8)(unsafe.Add(a, uint32(aw+1))))
	CV = *(*int32)(unsafe.Add(a, uint32((CU^nB)&br<<(uint(aZ)%32))+uint32(_consts[83])))
	nC = int32(uint32(nB)>>(uint(ax)%32)) ^ CV
	CW = int32(*(*uint8)(unsafe.Add(a, uint32(aw+aZ))))
	CX = *(*int32)(unsafe.Add(a, uint32((CW^nC)&br<<(uint(aZ)%32))+uint32(_consts[83])))
	nD = int32(uint32(nC)>>(uint(ax)%32)) ^ CX
	CY = int32(*(*uint8)(unsafe.Add(a, uint32(aw+3))))
	CZ = *(*int32)(unsafe.Add(a, uint32((CY^nD)&br<<(uint(aZ)%32))+uint32(_consts[83])))
	nE = int32(uint32(nD)>>(uint(ax)%32)) ^ CZ
	C0 = int32(*(*uint8)(unsafe.Add(a, uint32(aw+4))))
	C1 = *(*int32)(unsafe.Add(a, uint32((C0^nE)&br<<(uint(aZ)%32))+uint32(_consts[83])))
	nF = int32(uint32(nE)>>(uint(ax)%32)) ^ C1
	C2 = int32(*(*uint8)(unsafe.Add(a, uint32(aw+5))))
	C3 = *(*int32)(unsafe.Add(a, uint32((C2^nF)&br<<(uint(aZ)%32))+uint32(_consts[83])))
	nG = int32(uint32(nF)>>(uint(ax)%32)) ^ C3
	C4 = int32(*(*uint8)(unsafe.Add(a, uint32(aw+6))))
	C5 = *(*int32)(unsafe.Add(a, uint32((C4^nG)&br<<(uint(aZ)%32))+uint32(_consts[83])))
	nH = int32(uint32(nG)>>(uint(ax)%32)) ^ C5
	nI = 7
	C6 = int32(*(*uint8)(unsafe.Add(a, uint32(aw+nI))))
	C7 = *(*int32)(unsafe.Add(a, uint32((C6^nH)&br<<(uint(aZ)%32))+uint32(_consts[83])))
	nJ = int32(uint32(nH)>>(uint(ax)%32)) ^ C7
	nK = aw + ax
	gp = nA - ax
	if uint32(nI) < uint32(gp) {
		aw = nK
		nA = gp
		gn = nJ
		goto dg
	}
	bs = nK
	bt = gp
	ej = nJ
	goto da
bw:
	Do = *(*int32)(unsafe.Add(a, uint32(b)+20))
	de = Do
dh:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	nN = *(*int32)(unsafe.Add(a, uint32(b)+28))
	ek = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Dp = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if ek == Dp {
		goto di
	}
	gP = ek
	dk = de
	oY = nN
dj:
	oZ = *(*int32)(unsafe.Add(a, uint32(b)+32))
	o0 = 1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = oZ + o0
	Fa = *(*int32)(unsafe.Add(a, uint32(oY)+28))
	o1 = int32(*(*uint8)(unsafe.Add(a, uint32(oZ+Fa))))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = gP + o0
	Fb = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*uint8)(unsafe.Add(a, uint32(Fb+gP))) = uint8(o1)
	if o1 != 0 {
		de = dk
		goto dh
	}
	Fc = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Fd = *(*int32)(unsafe.Add(a, uint32(Fc)+44))
	if Fd == 0 {
		goto Y
	}
	o2 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(o2) <= uint32(dk) {
		goto Y
	}
	Fe = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	Ff = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ae = Ff + dk
	cc = o2 - dk
	cd = 0
	if ae == cd {
		goto dk
	}
	et = Fe ^ -1
	if 23 <= uint32(cc) {
		goto dl
	}
	gZ = ae
	ez = cc
	g0 = et
dm:
	if 8 <= uint32(ez) {
		goto dn
	}
	bA = gZ
	bB = ez
	eA = g0
do:
	if bB == 0 {
		bC = eA
		goto h
	}
	Gs = int32(*(*uint8)(unsafe.Add(a, uint32(bA))))
	Gt = *(*int32)(unsafe.Add(a, uint32((Gs^eA)&255<<2)+uint32(_consts[83])))
	g3 = Gt ^ int32(uint32(eA)>>8)
	if bB == 1 {
		bC = g3
		goto h
	}
	Gu = int32(*(*uint8)(unsafe.Add(a, uint32(bA)+1)))
	pZ = 2
	Gv = *(*int32)(unsafe.Add(a, uint32((Gu^g3)&255<<(uint(pZ)%32))+uint32(_consts[83])))
	g4 = Gv ^ int32(uint32(g3)>>8)
	if bB == pZ {
		bC = g4
		goto h
	}
	Gw = int32(*(*uint8)(unsafe.Add(a, uint32(bA)+2)))
	Gx = *(*int32)(unsafe.Add(a, uint32((Gw^g4)&255<<2)+uint32(_consts[83])))
	g5 = Gx ^ int32(uint32(g4)>>8)
	if bB == 3 {
		bC = g5
		goto h
	}
	Gy = int32(*(*uint8)(unsafe.Add(a, uint32(bA)+3)))
	Gz = *(*int32)(unsafe.Add(a, uint32((Gy^g5)&255<<2)+uint32(_consts[83])))
	g6 = Gz ^ int32(uint32(g5)>>8)
	if bB == 4 {
		bC = g6
		goto h
	}
	GA = int32(*(*uint8)(unsafe.Add(a, uint32(bA)+4)))
	GB = *(*int32)(unsafe.Add(a, uint32((GA^g6)&255<<2)+uint32(_consts[83])))
	g7 = GB ^ int32(uint32(g6)>>8)
	if bB == 5 {
		bC = g7
		goto h
	}
	GC = int32(*(*uint8)(unsafe.Add(a, uint32(bA)+5)))
	GD = *(*int32)(unsafe.Add(a, uint32((GC^g7)&255<<2)+uint32(_consts[83])))
	g8 = GD ^ int32(uint32(g7)>>8)
	if bB == 6 {
		bC = g8
		goto h
	}
	GE = int32(*(*uint8)(unsafe.Add(a, uint32(bA)+6)))
	GF = *(*int32)(unsafe.Add(a, uint32((GE^g8)&255<<2)+uint32(_consts[83])))
	bC = GF ^ int32(uint32(g8)>>8)
h:
	p0 = bC ^ -1
dp:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = p0
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	goto bx
di:
	Dq = *(*int32)(unsafe.Add(a, uint32(nN)+44))
	nO = 0
	if base.B2i32(Dq == nO)|base.B2i32(uint32(ek) <= uint32(de)) == nO {
		goto dq
	}
dr:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	oN = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[77])))
	if oN == 16 {
		goto ds
	}
	if oN < 8 {
		goto dt
	}
	oS = *(*int32)(unsafe.Add(a, uint32(h)+20))
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = oS + 1
	EX = *(*int32)(unsafe.Add(a, uint32(h)+8))
	EY = int32(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[78]))))
	*(*uint8)(unsafe.Add(a, uint32(oS+EX))) = uint8(EY)
	EZ = int32(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[82]))))
	*(*uint16)(unsafe.Add(a, uint32(h)+uint32(_consts[78]))) = uint16(EZ)
	E0 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[77])))
	oT = E0 - 8
du:
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[77]))) = oT
dt:
	oU = *(*int32)(unsafe.Add(a, uint32(h)+20))
	oV = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if uint32(oU) < uint32(oV) {
		goto dv
	}
	aA = oV
dw:
	if aA == 0 {
		goto Z
	}
	if aA != 0 {
		goto dx
	}
dy:
	E3 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = E3 + aA
	E4 = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = E4 + aA
	E5 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = E5 + aA
	E6 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = E6 - aA
	oW = *(*int32)(unsafe.Add(a, uint32(h)+20))
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = oW - aA
	if aA != oW {
		goto Z
	}
	E7 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = E7
Z:
	E8 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if E8 != 0 {
		ak = b
		goto b
	}
	E9 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	oX = 0
	gP = oX
	dk = oX
	oY = E9
	goto dj
dq:
	Dr = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	Ds = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ad = Ds + de
	b7 = ek - de
	b8 = 0
	if ad == b8 {
		goto dz
	}
	el = Dr ^ -1
	if 23 <= uint32(b7) {
		goto dA
	}
	gF = ad
	er = b7
	gG = el
dB:
	if 8 <= uint32(er) {
		goto dC
	}
	bw = gF
	bx = er
	es = gG
dD:
	if bx == 0 {
		by = es
		goto i
	}
	EF = int32(*(*uint8)(unsafe.Add(a, uint32(bw))))
	EG = *(*int32)(unsafe.Add(a, uint32((EF^es)&255<<2)+uint32(_consts[83])))
	gJ = EG ^ int32(uint32(es)>>8)
	if bx == 1 {
		by = gJ
		goto i
	}
	EH = int32(*(*uint8)(unsafe.Add(a, uint32(bw)+1)))
	oL = 2
	EI = *(*int32)(unsafe.Add(a, uint32((EH^gJ)&255<<(uint(oL)%32))+uint32(_consts[83])))
	gK = EI ^ int32(uint32(gJ)>>8)
	if bx == oL {
		by = gK
		goto i
	}
	EJ = int32(*(*uint8)(unsafe.Add(a, uint32(bw)+2)))
	EK = *(*int32)(unsafe.Add(a, uint32((EJ^gK)&255<<2)+uint32(_consts[83])))
	gL = EK ^ int32(uint32(gK)>>8)
	if bx == 3 {
		by = gL
		goto i
	}
	EL = int32(*(*uint8)(unsafe.Add(a, uint32(bw)+3)))
	EM = *(*int32)(unsafe.Add(a, uint32((EL^gL)&255<<2)+uint32(_consts[83])))
	gM = EM ^ int32(uint32(gL)>>8)
	if bx == 4 {
		by = gM
		goto i
	}
	EN = int32(*(*uint8)(unsafe.Add(a, uint32(bw)+4)))
	EO = *(*int32)(unsafe.Add(a, uint32((EN^gM)&255<<2)+uint32(_consts[83])))
	gN = EO ^ int32(uint32(gM)>>8)
	if bx == 5 {
		by = gN
		goto i
	}
	EP = int32(*(*uint8)(unsafe.Add(a, uint32(bw)+5)))
	EQ = *(*int32)(unsafe.Add(a, uint32((EP^gN)&255<<2)+uint32(_consts[83])))
	gO = EQ ^ int32(uint32(gN)>>8)
	if bx == 6 {
		by = gO
		goto i
	}
	ER = int32(*(*uint8)(unsafe.Add(a, uint32(bw)+6)))
	ES = *(*int32)(unsafe.Add(a, uint32((ER^gO)&255<<2)+uint32(_consts[83])))
	by = ES ^ int32(uint32(gO)>>8)
i:
	oM = by ^ -1
dE:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = oM
	goto dr
dz:
	oM = 0
	goto dE
dA:
	if ad&3 == 0 {
		b9 = ad
		cB = b7
		cC = el
		goto r
	}
	Dt = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	Du = *(*int32)(unsafe.Add(a, uint32((Dt^el)&255<<2)+uint32(_consts[83])))
	gw = Du ^ int32(uint32(el)>>8)
	nP = 1
	nQ = b7 - nP
	gx = 0
	nR = ad + nP
	if base.B2i32(nQ == gx)|base.B2i32(nR&3 == gx) == gx {
		goto dF
	}
	b9 = nR
	cB = nQ
	cC = gw
r:
	gE = base.I32_div_u_s(cB, int32(20))
	nX = gE - 1
	if nX == 0 {
		goto dG
	}
	ca = b9
	nY = cC
	nZ = 0
	n0 = nX
	n1 = b8
	n2 = b8
	n3 = b8
dH:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	DB = *(*int32)(unsafe.Add(a, uint32(ca)))
	em = DB ^ nY
	df = 22
	U = 1020
	DC = *(*int32)(unsafe.Add(a, uint32(int32(uint32(em)>>(uint(df)%32))&U)+uint32(_consts[84])))
	dg = 14
	DD = *(*int32)(unsafe.Add(a, uint32(int32(uint32(em)>>(uint(dg)%32))&U)+uint32(_consts[85])))
	dh = 6
	DE = *(*int32)(unsafe.Add(a, uint32(int32(uint32(em)>>(uint(dh)%32))&U)+uint32(_consts[86])))
	di = 255
	dj = 2
	DF = *(*int32)(unsafe.Add(a, uint32(em&di<<(uint(dj)%32))+uint32(_consts[87])))
	n4 = DC ^ (DD ^ (DE ^ DF))
	DG = *(*int32)(unsafe.Add(a, uint32(ca+16)))
	en = DG ^ n1
	DH = *(*int32)(unsafe.Add(a, uint32(int32(uint32(en)>>(uint(df)%32))&U)+uint32(_consts[84])))
	DI = *(*int32)(unsafe.Add(a, uint32(int32(uint32(en)>>(uint(dg)%32))&U)+uint32(_consts[85])))
	DJ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(en)>>(uint(dh)%32))&U)+uint32(_consts[86])))
	DK = *(*int32)(unsafe.Add(a, uint32(en&di<<(uint(dj)%32))+uint32(_consts[87])))
	n5 = DH ^ (DI ^ (DJ ^ DK))
	DL = *(*int32)(unsafe.Add(a, uint32(ca+12)))
	eo = DL ^ n2
	DM = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eo)>>(uint(df)%32))&U)+uint32(_consts[84])))
	DN = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eo)>>(uint(dg)%32))&U)+uint32(_consts[85])))
	DO = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eo)>>(uint(dh)%32))&U)+uint32(_consts[86])))
	DP = *(*int32)(unsafe.Add(a, uint32(eo&di<<(uint(dj)%32))+uint32(_consts[87])))
	n6 = DM ^ (DN ^ (DO ^ DP))
	DQ = *(*int32)(unsafe.Add(a, uint32(ca+8)))
	ep = DQ ^ nZ
	DR = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ep)>>(uint(df)%32))&U)+uint32(_consts[84])))
	DS = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ep)>>(uint(dg)%32))&U)+uint32(_consts[85])))
	DT = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ep)>>(uint(dh)%32))&U)+uint32(_consts[86])))
	DU = *(*int32)(unsafe.Add(a, uint32(ep&di<<(uint(dj)%32))+uint32(_consts[87])))
	n7 = DR ^ (DS ^ (DT ^ DU))
	DV = *(*int32)(unsafe.Add(a, uint32(ca+4)))
	eq = DV ^ n3
	DW = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eq)>>(uint(df)%32))&U)+uint32(_consts[84])))
	DX = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eq)>>(uint(dg)%32))&U)+uint32(_consts[85])))
	DY = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eq)>>(uint(dh)%32))&U)+uint32(_consts[86])))
	DZ = *(*int32)(unsafe.Add(a, uint32(eq&di<<(uint(dj)%32))+uint32(_consts[87])))
	n8 = DW ^ (DX ^ (DY ^ DZ))
	n9 = n0 - 1
	if n9 != 0 {
		ca = ca + 20
		nY = n4
		nZ = n7
		n0 = n9
		n1 = n5
		n2 = n6
		n3 = n8
		goto dH
	}
	oa = 20
	cb = b9 + gE*oa - oa
	ob = n4
	oc = n7
	od = n5
	oe = n6
	of = n8
dI:
	D0 = *(*int32)(unsafe.Add(a, uint32(cb)+16))
	D1 = *(*int32)(unsafe.Add(a, uint32(cb)+12))
	D2 = *(*int32)(unsafe.Add(a, uint32(cb)+8))
	D3 = *(*int32)(unsafe.Add(a, uint32(cb)+4))
	D4 = *(*int32)(unsafe.Add(a, uint32(cb)))
	og = D4 ^ ob
	C = 8
	D = 255
	E = 2
	D5 = *(*int32)(unsafe.Add(a, uint32(og&D<<(uint(E)%32))+uint32(_consts[83])))
	oh = int32(uint32(og)>>(uint(C)%32)) ^ D5
	D6 = *(*int32)(unsafe.Add(a, uint32(oh&D<<(uint(E)%32))+uint32(_consts[83])))
	oi = int32(uint32(oh)>>(uint(C)%32)) ^ D6
	D7 = *(*int32)(unsafe.Add(a, uint32(oi&D<<(uint(E)%32))+uint32(_consts[83])))
	oj = int32(uint32(oi)>>(uint(C)%32)) ^ D7
	D8 = *(*int32)(unsafe.Add(a, uint32(oj&D<<(uint(E)%32))+uint32(_consts[83])))
	ok = D3 ^ (D8 ^ of) ^ int32(uint32(oj)>>(uint(C)%32))
	D9 = *(*int32)(unsafe.Add(a, uint32(ok&D<<(uint(E)%32))+uint32(_consts[83])))
	ol = int32(uint32(ok)>>(uint(C)%32)) ^ D9
	Ea = *(*int32)(unsafe.Add(a, uint32(ol&D<<(uint(E)%32))+uint32(_consts[83])))
	om = int32(uint32(ol)>>(uint(C)%32)) ^ Ea
	Eb = *(*int32)(unsafe.Add(a, uint32(om&D<<(uint(E)%32))+uint32(_consts[83])))
	on = int32(uint32(om)>>(uint(C)%32)) ^ Eb
	Ec = *(*int32)(unsafe.Add(a, uint32(on&D<<(uint(E)%32))+uint32(_consts[83])))
	oo = D2 ^ (Ec ^ oc) ^ int32(uint32(on)>>(uint(C)%32))
	Ed = *(*int32)(unsafe.Add(a, uint32(oo&D<<(uint(E)%32))+uint32(_consts[83])))
	op = int32(uint32(oo)>>(uint(C)%32)) ^ Ed
	Ee = *(*int32)(unsafe.Add(a, uint32(op&D<<(uint(E)%32))+uint32(_consts[83])))
	oq = int32(uint32(op)>>(uint(C)%32)) ^ Ee
	Ef = *(*int32)(unsafe.Add(a, uint32(oq&D<<(uint(E)%32))+uint32(_consts[83])))
	or = int32(uint32(oq)>>(uint(C)%32)) ^ Ef
	Eg = *(*int32)(unsafe.Add(a, uint32(or&D<<(uint(E)%32))+uint32(_consts[83])))
	os = D1 ^ (Eg ^ oe) ^ int32(uint32(or)>>(uint(C)%32))
	Eh = *(*int32)(unsafe.Add(a, uint32(os&D<<(uint(E)%32))+uint32(_consts[83])))
	ot = int32(uint32(os)>>(uint(C)%32)) ^ Eh
	Ei = *(*int32)(unsafe.Add(a, uint32(ot&D<<(uint(E)%32))+uint32(_consts[83])))
	ou = int32(uint32(ot)>>(uint(C)%32)) ^ Ei
	Ej = *(*int32)(unsafe.Add(a, uint32(ou&D<<(uint(E)%32))+uint32(_consts[83])))
	ov = int32(uint32(ou)>>(uint(C)%32)) ^ Ej
	Ek = *(*int32)(unsafe.Add(a, uint32(ov&D<<(uint(E)%32))+uint32(_consts[83])))
	ow = D0 ^ (Ek ^ od) ^ int32(uint32(ov)>>(uint(C)%32))
	El = *(*int32)(unsafe.Add(a, uint32(ow&D<<(uint(E)%32))+uint32(_consts[83])))
	ox = int32(uint32(ow)>>(uint(C)%32)) ^ El
	Em = *(*int32)(unsafe.Add(a, uint32(ox&D<<(uint(E)%32))+uint32(_consts[83])))
	oy = int32(uint32(ox)>>(uint(C)%32)) ^ Em
	En = *(*int32)(unsafe.Add(a, uint32(oy&D<<(uint(E)%32))+uint32(_consts[83])))
	oz = int32(uint32(oy)>>(uint(C)%32)) ^ En
	Eo = *(*int32)(unsafe.Add(a, uint32(oz&D<<(uint(E)%32))+uint32(_consts[83])))
	gF = cb + 20
	er = cB + gE*-20
	gG = int32(uint32(oz)>>(uint(C)%32)) ^ Eo
	goto dB
dF:
	Dv = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+1)))
	gy = 2
	Dw = *(*int32)(unsafe.Add(a, uint32((Dv^gw)&255<<(uint(gy)%32))+uint32(_consts[83])))
	gz = Dw ^ int32(uint32(gw)>>8)
	nS = b7 - gy
	gA = 0
	nT = ad + gy
	if base.B2i32(nS == gA)|base.B2i32(nT&3 == gA) != gA {
		b9 = nT
		cB = nS
		cC = gz
		goto r
	}
	Dx = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+2)))
	Dy = *(*int32)(unsafe.Add(a, uint32((Dx^gz)&255<<2)+uint32(_consts[83])))
	gB = Dy ^ int32(uint32(gz)>>8)
	gC = 3
	nU = b7 - gC
	gD = 0
	nV = ad + gC
	if base.B2i32(nU == gD)|base.B2i32(nV&gC == gD) != gD {
		b9 = nV
		cB = nU
		cC = gB
		goto r
	}
	Dz = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+3)))
	DA = *(*int32)(unsafe.Add(a, uint32((Dz^gB)&255<<2)+uint32(_consts[83])))
	nW = 4
	b9 = ad + nW
	cB = b7 - nW
	cC = DA ^ int32(uint32(gB)>>8)
	goto r
dG:
	cb = b9
	ob = cC
	oc = 0
	od = b8
	oe = b8
	of = b8
	goto dI
dC:
	ay = gF
	oA = er
	gH = gG
dJ:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	Ep = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	bv = 255
	a0 = 2
	Eq = *(*int32)(unsafe.Add(a, uint32((Ep^gH)&bv<<(uint(a0)%32))+uint32(_consts[83])))
	az = 8
	oB = Eq ^ int32(uint32(gH)>>(uint(az)%32))
	Er = int32(*(*uint8)(unsafe.Add(a, uint32(ay+1))))
	Es = *(*int32)(unsafe.Add(a, uint32((Er^oB)&bv<<(uint(a0)%32))+uint32(_consts[83])))
	oC = int32(uint32(oB)>>(uint(az)%32)) ^ Es
	Et = int32(*(*uint8)(unsafe.Add(a, uint32(ay+a0))))
	Eu = *(*int32)(unsafe.Add(a, uint32((Et^oC)&bv<<(uint(a0)%32))+uint32(_consts[83])))
	oD = int32(uint32(oC)>>(uint(az)%32)) ^ Eu
	Ev = int32(*(*uint8)(unsafe.Add(a, uint32(ay+3))))
	Ew = *(*int32)(unsafe.Add(a, uint32((Ev^oD)&bv<<(uint(a0)%32))+uint32(_consts[83])))
	oE = int32(uint32(oD)>>(uint(az)%32)) ^ Ew
	Ex = int32(*(*uint8)(unsafe.Add(a, uint32(ay+4))))
	Ey = *(*int32)(unsafe.Add(a, uint32((Ex^oE)&bv<<(uint(a0)%32))+uint32(_consts[83])))
	oF = int32(uint32(oE)>>(uint(az)%32)) ^ Ey
	Ez = int32(*(*uint8)(unsafe.Add(a, uint32(ay+5))))
	EA = *(*int32)(unsafe.Add(a, uint32((Ez^oF)&bv<<(uint(a0)%32))+uint32(_consts[83])))
	oG = int32(uint32(oF)>>(uint(az)%32)) ^ EA
	EB = int32(*(*uint8)(unsafe.Add(a, uint32(ay+6))))
	EC = *(*int32)(unsafe.Add(a, uint32((EB^oG)&bv<<(uint(a0)%32))+uint32(_consts[83])))
	oH = int32(uint32(oG)>>(uint(az)%32)) ^ EC
	oI = 7
	ED = int32(*(*uint8)(unsafe.Add(a, uint32(ay+oI))))
	EE = *(*int32)(unsafe.Add(a, uint32((ED^oH)&bv<<(uint(a0)%32))+uint32(_consts[83])))
	oJ = int32(uint32(oH)>>(uint(az)%32)) ^ EE
	oK = ay + az
	gI = oA - az
	if uint32(oI) < uint32(gI) {
		ay = oK
		oA = gI
		gH = oJ
		goto dJ
	}
	bw = oK
	bx = gI
	es = oJ
	goto dD
ds:
	oO = *(*int32)(unsafe.Add(a, uint32(h)+20))
	oP = 1
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = oO + oP
	ET = *(*int32)(unsafe.Add(a, uint32(h)+8))
	EU = int32(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[78]))))
	*(*uint8)(unsafe.Add(a, uint32(oO+ET))) = uint8(EU)
	oQ = *(*int32)(unsafe.Add(a, uint32(h)+20))
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = oQ + oP
	EV = *(*int32)(unsafe.Add(a, uint32(h)+8))
	EW = int32(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[82]))))
	*(*uint8)(unsafe.Add(a, uint32(oQ+EV))) = uint8(EW)
	oR = 0
	*(*uint16)(unsafe.Add(a, uint32(h)+uint32(_consts[78]))) = uint16(oR)
	oT = oR
	goto du
dv:
	aA = oU
	goto dw
dx:
	E1 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	E2 = *(*int32)(unsafe.Add(a, uint32(h)+16))
	base.MemoryCopy(m, E1, E2, aA)
	goto dy
dk:
	p0 = 0
	goto dp
dl:
	if ae&3 == 0 {
		ce = ae
		cD = cc
		cE = et
		goto s
	}
	Fg = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	Fh = *(*int32)(unsafe.Add(a, uint32((Fg^et)&255<<2)+uint32(_consts[83])))
	gQ = Fh ^ int32(uint32(et)>>8)
	o3 = 1
	o4 = cc - o3
	gR = 0
	o5 = ae + o3
	if base.B2i32(o4 == gR)|base.B2i32(o5&3 == gR) == gR {
		goto dK
	}
	ce = o5
	cD = o4
	cE = gQ
s:
	gY = base.I32_div_u_s(cD, int32(20))
	pb = gY - 1
	if pb == 0 {
		goto dL
	}
	cf = ce
	pc = cE
	pd = 0
	pe = pb
	pf = cd
	pg = cd
	ph = cd
dM:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	Fo = *(*int32)(unsafe.Add(a, uint32(cf)))
	eu = Fo ^ pc
	dl = 22
	V = 1020
	Fp = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eu)>>(uint(dl)%32))&V)+uint32(_consts[84])))
	dm = 14
	Fq = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eu)>>(uint(dm)%32))&V)+uint32(_consts[85])))
	dn = 6
	Fr = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eu)>>(uint(dn)%32))&V)+uint32(_consts[86])))
	do = 255
	dp = 2
	Fs = *(*int32)(unsafe.Add(a, uint32(eu&do<<(uint(dp)%32))+uint32(_consts[87])))
	pi = Fp ^ (Fq ^ (Fr ^ Fs))
	Ft = *(*int32)(unsafe.Add(a, uint32(cf+16)))
	ev = Ft ^ pf
	Fu = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ev)>>(uint(dl)%32))&V)+uint32(_consts[84])))
	Fv = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ev)>>(uint(dm)%32))&V)+uint32(_consts[85])))
	Fw = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ev)>>(uint(dn)%32))&V)+uint32(_consts[86])))
	Fx = *(*int32)(unsafe.Add(a, uint32(ev&do<<(uint(dp)%32))+uint32(_consts[87])))
	pj = Fu ^ (Fv ^ (Fw ^ Fx))
	Fy = *(*int32)(unsafe.Add(a, uint32(cf+12)))
	ew = Fy ^ pg
	Fz = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ew)>>(uint(dl)%32))&V)+uint32(_consts[84])))
	FA = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ew)>>(uint(dm)%32))&V)+uint32(_consts[85])))
	FB = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ew)>>(uint(dn)%32))&V)+uint32(_consts[86])))
	FC = *(*int32)(unsafe.Add(a, uint32(ew&do<<(uint(dp)%32))+uint32(_consts[87])))
	pk = Fz ^ (FA ^ (FB ^ FC))
	FD = *(*int32)(unsafe.Add(a, uint32(cf+8)))
	ex = FD ^ pd
	FE = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ex)>>(uint(dl)%32))&V)+uint32(_consts[84])))
	FF = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ex)>>(uint(dm)%32))&V)+uint32(_consts[85])))
	FG = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ex)>>(uint(dn)%32))&V)+uint32(_consts[86])))
	FH = *(*int32)(unsafe.Add(a, uint32(ex&do<<(uint(dp)%32))+uint32(_consts[87])))
	pl = FE ^ (FF ^ (FG ^ FH))
	FI = *(*int32)(unsafe.Add(a, uint32(cf+4)))
	ey = FI ^ ph
	FJ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ey)>>(uint(dl)%32))&V)+uint32(_consts[84])))
	FK = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ey)>>(uint(dm)%32))&V)+uint32(_consts[85])))
	FL = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ey)>>(uint(dn)%32))&V)+uint32(_consts[86])))
	FM = *(*int32)(unsafe.Add(a, uint32(ey&do<<(uint(dp)%32))+uint32(_consts[87])))
	pm = FJ ^ (FK ^ (FL ^ FM))
	pn = pe - 1
	if pn != 0 {
		cf = cf + 20
		pc = pi
		pd = pl
		pe = pn
		pf = pj
		pg = pk
		ph = pm
		goto dM
	}
	po = 20
	cg = ce + gY*po - po
	pp = pi
	pq = pl
	pr = pj
	ps = pk
	pt = pm
dN:
	FN = *(*int32)(unsafe.Add(a, uint32(cg)+16))
	FO = *(*int32)(unsafe.Add(a, uint32(cg)+12))
	FP = *(*int32)(unsafe.Add(a, uint32(cg)+8))
	FQ = *(*int32)(unsafe.Add(a, uint32(cg)+4))
	FR = *(*int32)(unsafe.Add(a, uint32(cg)))
	pu = FR ^ pp
	F = 8
	G = 255
	H = 2
	FS = *(*int32)(unsafe.Add(a, uint32(pu&G<<(uint(H)%32))+uint32(_consts[83])))
	pv = int32(uint32(pu)>>(uint(F)%32)) ^ FS
	FT = *(*int32)(unsafe.Add(a, uint32(pv&G<<(uint(H)%32))+uint32(_consts[83])))
	pw = int32(uint32(pv)>>(uint(F)%32)) ^ FT
	FU = *(*int32)(unsafe.Add(a, uint32(pw&G<<(uint(H)%32))+uint32(_consts[83])))
	px = int32(uint32(pw)>>(uint(F)%32)) ^ FU
	FV = *(*int32)(unsafe.Add(a, uint32(px&G<<(uint(H)%32))+uint32(_consts[83])))
	py = FQ ^ (FV ^ pt) ^ int32(uint32(px)>>(uint(F)%32))
	FW = *(*int32)(unsafe.Add(a, uint32(py&G<<(uint(H)%32))+uint32(_consts[83])))
	pz = int32(uint32(py)>>(uint(F)%32)) ^ FW
	FX = *(*int32)(unsafe.Add(a, uint32(pz&G<<(uint(H)%32))+uint32(_consts[83])))
	pA = int32(uint32(pz)>>(uint(F)%32)) ^ FX
	FY = *(*int32)(unsafe.Add(a, uint32(pA&G<<(uint(H)%32))+uint32(_consts[83])))
	pB = int32(uint32(pA)>>(uint(F)%32)) ^ FY
	FZ = *(*int32)(unsafe.Add(a, uint32(pB&G<<(uint(H)%32))+uint32(_consts[83])))
	pC = FP ^ (FZ ^ pq) ^ int32(uint32(pB)>>(uint(F)%32))
	F0 = *(*int32)(unsafe.Add(a, uint32(pC&G<<(uint(H)%32))+uint32(_consts[83])))
	pD = int32(uint32(pC)>>(uint(F)%32)) ^ F0
	F1 = *(*int32)(unsafe.Add(a, uint32(pD&G<<(uint(H)%32))+uint32(_consts[83])))
	pE = int32(uint32(pD)>>(uint(F)%32)) ^ F1
	F2 = *(*int32)(unsafe.Add(a, uint32(pE&G<<(uint(H)%32))+uint32(_consts[83])))
	pF = int32(uint32(pE)>>(uint(F)%32)) ^ F2
	F3 = *(*int32)(unsafe.Add(a, uint32(pF&G<<(uint(H)%32))+uint32(_consts[83])))
	pG = FO ^ (F3 ^ ps) ^ int32(uint32(pF)>>(uint(F)%32))
	F4 = *(*int32)(unsafe.Add(a, uint32(pG&G<<(uint(H)%32))+uint32(_consts[83])))
	pH = int32(uint32(pG)>>(uint(F)%32)) ^ F4
	F5 = *(*int32)(unsafe.Add(a, uint32(pH&G<<(uint(H)%32))+uint32(_consts[83])))
	pI = int32(uint32(pH)>>(uint(F)%32)) ^ F5
	F6 = *(*int32)(unsafe.Add(a, uint32(pI&G<<(uint(H)%32))+uint32(_consts[83])))
	pJ = int32(uint32(pI)>>(uint(F)%32)) ^ F6
	F7 = *(*int32)(unsafe.Add(a, uint32(pJ&G<<(uint(H)%32))+uint32(_consts[83])))
	pK = FN ^ (F7 ^ pr) ^ int32(uint32(pJ)>>(uint(F)%32))
	F8 = *(*int32)(unsafe.Add(a, uint32(pK&G<<(uint(H)%32))+uint32(_consts[83])))
	pL = int32(uint32(pK)>>(uint(F)%32)) ^ F8
	F9 = *(*int32)(unsafe.Add(a, uint32(pL&G<<(uint(H)%32))+uint32(_consts[83])))
	pM = int32(uint32(pL)>>(uint(F)%32)) ^ F9
	Ga = *(*int32)(unsafe.Add(a, uint32(pM&G<<(uint(H)%32))+uint32(_consts[83])))
	pN = int32(uint32(pM)>>(uint(F)%32)) ^ Ga
	Gb = *(*int32)(unsafe.Add(a, uint32(pN&G<<(uint(H)%32))+uint32(_consts[83])))
	gZ = cg + 20
	ez = cD + gY*-20
	g0 = int32(uint32(pN)>>(uint(F)%32)) ^ Gb
	goto dm
dK:
	Fi = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+1)))
	gS = 2
	Fj = *(*int32)(unsafe.Add(a, uint32((Fi^gQ)&255<<(uint(gS)%32))+uint32(_consts[83])))
	gT = Fj ^ int32(uint32(gQ)>>8)
	o6 = cc - gS
	gU = 0
	o7 = ae + gS
	if base.B2i32(o6 == gU)|base.B2i32(o7&3 == gU) != gU {
		ce = o7
		cD = o6
		cE = gT
		goto s
	}
	Fk = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+2)))
	Fl = *(*int32)(unsafe.Add(a, uint32((Fk^gT)&255<<2)+uint32(_consts[83])))
	gV = Fl ^ int32(uint32(gT)>>8)
	gW = 3
	o8 = cc - gW
	gX = 0
	o9 = ae + gW
	if base.B2i32(o8 == gX)|base.B2i32(o9&gW == gX) != gX {
		ce = o9
		cD = o8
		cE = gV
		goto s
	}
	Fm = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+3)))
	Fn = *(*int32)(unsafe.Add(a, uint32((Fm^gV)&255<<2)+uint32(_consts[83])))
	pa = 4
	ce = ae + pa
	cD = cc - pa
	cE = Fn ^ int32(uint32(gV)>>8)
	goto s
dL:
	cg = ce
	pp = cE
	pq = 0
	pr = cd
	ps = cd
	pt = cd
	goto dN
dn:
	aB = gZ
	pO = ez
	g1 = g0
dO:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	Gc = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	bz = 255
	a1 = 2
	Gd = *(*int32)(unsafe.Add(a, uint32((Gc^g1)&bz<<(uint(a1)%32))+uint32(_consts[83])))
	aC = 8
	pP = Gd ^ int32(uint32(g1)>>(uint(aC)%32))
	Ge = int32(*(*uint8)(unsafe.Add(a, uint32(aB+1))))
	Gf = *(*int32)(unsafe.Add(a, uint32((Ge^pP)&bz<<(uint(a1)%32))+uint32(_consts[83])))
	pQ = int32(uint32(pP)>>(uint(aC)%32)) ^ Gf
	Gg = int32(*(*uint8)(unsafe.Add(a, uint32(aB+a1))))
	Gh = *(*int32)(unsafe.Add(a, uint32((Gg^pQ)&bz<<(uint(a1)%32))+uint32(_consts[83])))
	pR = int32(uint32(pQ)>>(uint(aC)%32)) ^ Gh
	Gi = int32(*(*uint8)(unsafe.Add(a, uint32(aB+3))))
	Gj = *(*int32)(unsafe.Add(a, uint32((Gi^pR)&bz<<(uint(a1)%32))+uint32(_consts[83])))
	pS = int32(uint32(pR)>>(uint(aC)%32)) ^ Gj
	Gk = int32(*(*uint8)(unsafe.Add(a, uint32(aB+4))))
	Gl = *(*int32)(unsafe.Add(a, uint32((Gk^pS)&bz<<(uint(a1)%32))+uint32(_consts[83])))
	pT = int32(uint32(pS)>>(uint(aC)%32)) ^ Gl
	Gm = int32(*(*uint8)(unsafe.Add(a, uint32(aB+5))))
	Gn = *(*int32)(unsafe.Add(a, uint32((Gm^pT)&bz<<(uint(a1)%32))+uint32(_consts[83])))
	pU = int32(uint32(pT)>>(uint(aC)%32)) ^ Gn
	Go = int32(*(*uint8)(unsafe.Add(a, uint32(aB+6))))
	Gp = *(*int32)(unsafe.Add(a, uint32((Go^pU)&bz<<(uint(a1)%32))+uint32(_consts[83])))
	pV = int32(uint32(pU)>>(uint(aC)%32)) ^ Gp
	pW = 7
	Gq = int32(*(*uint8)(unsafe.Add(a, uint32(aB+pW))))
	Gr = *(*int32)(unsafe.Add(a, uint32((Gq^pV)&bz<<(uint(a1)%32))+uint32(_consts[83])))
	pX = int32(uint32(pV)>>(uint(aC)%32)) ^ Gr
	pY = aB + aC
	g2 = pO - aC
	if uint32(pW) < uint32(g2) {
		aB = pY
		pO = g2
		g1 = pX
		goto dO
	}
	bA = pY
	bB = g2
	eA = pX
	goto do
bo:
	GK = *(*int32)(unsafe.Add(a, uint32(p1)+44))
	p2 = 0
	if base.B2i32(GK == p2)|base.B2i32(uint32(eB) <= uint32(dq)) == p2 {
		goto dP
	}
dQ:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	q1 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[77])))
	if q1 == 16 {
		goto dR
	}
	if q1 < 8 {
		goto dS
	}
	q6 = *(*int32)(unsafe.Add(a, uint32(i)+20))
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = q6 + 1
	Ih = *(*int32)(unsafe.Add(a, uint32(i)+8))
	Ii = int32(*(*uint8)(unsafe.Add(a, uint32(i)+uint32(_consts[78]))))
	*(*uint8)(unsafe.Add(a, uint32(q6+Ih))) = uint8(Ii)
	Ij = int32(*(*uint8)(unsafe.Add(a, uint32(i)+uint32(_consts[82]))))
	*(*uint16)(unsafe.Add(a, uint32(i)+uint32(_consts[78]))) = uint16(Ij)
	Ik = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[77])))
	q7 = Ik - 8
dT:
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[77]))) = q7
dS:
	q8 = *(*int32)(unsafe.Add(a, uint32(i)+20))
	q9 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if uint32(q8) < uint32(q9) {
		goto dU
	}
	aF = q9
dV:
	if aF == 0 {
		goto aa
	}
	if aF != 0 {
		goto dW
	}
dX:
	In = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = In + aF
	Io = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = Io + aF
	Ip = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = Ip + aF
	Iq = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = Iq - aF
	ra = *(*int32)(unsafe.Add(a, uint32(i)+20))
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = ra - aF
	if aF != ra {
		goto aa
	}
	Ir = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = Ir
aa:
	Is = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if Is != 0 {
		ak = b
		goto b
	}
	It = *(*int32)(unsafe.Add(a, uint32(b)+28))
	rb = 0
	hs = rb
	dw = rb
	rc = It
	goto bp
dP:
	GL = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	GM = *(*int32)(unsafe.Add(a, uint32(b)+8))
	af = GM + dq
	ch = eB - dq
	ci = 0
	if af == ci {
		goto dY
	}
	eC = GL ^ -1
	if 23 <= uint32(ch) {
		goto dZ
	}
	hi = af
	eI = ch
	hj = eC
d0:
	if 8 <= uint32(eI) {
		goto d1
	}
	bE = hi
	bF = eI
	eJ = hj
d2:
	if bF == 0 {
		bG = eJ
		goto j
	}
	HZ = int32(*(*uint8)(unsafe.Add(a, uint32(bE))))
	H0 = *(*int32)(unsafe.Add(a, uint32((HZ^eJ)&255<<2)+uint32(_consts[83])))
	hm = H0 ^ int32(uint32(eJ)>>8)
	if bF == 1 {
		bG = hm
		goto j
	}
	H1 = int32(*(*uint8)(unsafe.Add(a, uint32(bE)+1)))
	qZ = 2
	H2 = *(*int32)(unsafe.Add(a, uint32((H1^hm)&255<<(uint(qZ)%32))+uint32(_consts[83])))
	hn = H2 ^ int32(uint32(hm)>>8)
	if bF == qZ {
		bG = hn
		goto j
	}
	H3 = int32(*(*uint8)(unsafe.Add(a, uint32(bE)+2)))
	H4 = *(*int32)(unsafe.Add(a, uint32((H3^hn)&255<<2)+uint32(_consts[83])))
	ho = H4 ^ int32(uint32(hn)>>8)
	if bF == 3 {
		bG = ho
		goto j
	}
	H5 = int32(*(*uint8)(unsafe.Add(a, uint32(bE)+3)))
	H6 = *(*int32)(unsafe.Add(a, uint32((H5^ho)&255<<2)+uint32(_consts[83])))
	hp = H6 ^ int32(uint32(ho)>>8)
	if bF == 4 {
		bG = hp
		goto j
	}
	H7 = int32(*(*uint8)(unsafe.Add(a, uint32(bE)+4)))
	H8 = *(*int32)(unsafe.Add(a, uint32((H7^hp)&255<<2)+uint32(_consts[83])))
	hq = H8 ^ int32(uint32(hp)>>8)
	if bF == 5 {
		bG = hq
		goto j
	}
	H9 = int32(*(*uint8)(unsafe.Add(a, uint32(bE)+5)))
	Ia = *(*int32)(unsafe.Add(a, uint32((H9^hq)&255<<2)+uint32(_consts[83])))
	hr = Ia ^ int32(uint32(hq)>>8)
	if bF == 6 {
		bG = hr
		goto j
	}
	Ib = int32(*(*uint8)(unsafe.Add(a, uint32(bE)+6)))
	Ic = *(*int32)(unsafe.Add(a, uint32((Ib^hr)&255<<2)+uint32(_consts[83])))
	bG = Ic ^ int32(uint32(hr)>>8)
j:
	q0 = bG ^ -1
d3:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = q0
	goto dQ
dY:
	q0 = 0
	goto d3
dZ:
	if af&3 == 0 {
		cj = af
		cF = ch
		cG = eC
		goto t
	}
	GN = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	GO = *(*int32)(unsafe.Add(a, uint32((GN^eC)&255<<2)+uint32(_consts[83])))
	g9 = GO ^ int32(uint32(eC)>>8)
	p3 = 1
	p4 = ch - p3
	ha = 0
	p5 = af + p3
	if base.B2i32(p4 == ha)|base.B2i32(p5&3 == ha) == ha {
		goto d4
	}
	cj = p5
	cF = p4
	cG = g9
t:
	hh = base.I32_div_u_s(cF, int32(20))
	qb = hh - 1
	if qb == 0 {
		goto d5
	}
	ck = cj
	qc = cG
	qd = 0
	qe = qb
	qf = ci
	qg = ci
	qh = ci
d6:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	GV = *(*int32)(unsafe.Add(a, uint32(ck)))
	eD = GV ^ qc
	dr = 22
	W = 1020
	GW = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eD)>>(uint(dr)%32))&W)+uint32(_consts[84])))
	ds = 14
	GX = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eD)>>(uint(ds)%32))&W)+uint32(_consts[85])))
	dt = 6
	GY = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eD)>>(uint(dt)%32))&W)+uint32(_consts[86])))
	du = 255
	dv = 2
	GZ = *(*int32)(unsafe.Add(a, uint32(eD&du<<(uint(dv)%32))+uint32(_consts[87])))
	qi = GW ^ (GX ^ (GY ^ GZ))
	G0 = *(*int32)(unsafe.Add(a, uint32(ck+16)))
	eE = G0 ^ qf
	G1 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eE)>>(uint(dr)%32))&W)+uint32(_consts[84])))
	G2 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eE)>>(uint(ds)%32))&W)+uint32(_consts[85])))
	G3 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eE)>>(uint(dt)%32))&W)+uint32(_consts[86])))
	G4 = *(*int32)(unsafe.Add(a, uint32(eE&du<<(uint(dv)%32))+uint32(_consts[87])))
	qj = G1 ^ (G2 ^ (G3 ^ G4))
	G5 = *(*int32)(unsafe.Add(a, uint32(ck+12)))
	eF = G5 ^ qg
	G6 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eF)>>(uint(dr)%32))&W)+uint32(_consts[84])))
	G7 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eF)>>(uint(ds)%32))&W)+uint32(_consts[85])))
	G8 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eF)>>(uint(dt)%32))&W)+uint32(_consts[86])))
	G9 = *(*int32)(unsafe.Add(a, uint32(eF&du<<(uint(dv)%32))+uint32(_consts[87])))
	qk = G6 ^ (G7 ^ (G8 ^ G9))
	Ha = *(*int32)(unsafe.Add(a, uint32(ck+8)))
	eG = Ha ^ qd
	Hb = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eG)>>(uint(dr)%32))&W)+uint32(_consts[84])))
	Hc = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eG)>>(uint(ds)%32))&W)+uint32(_consts[85])))
	Hd = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eG)>>(uint(dt)%32))&W)+uint32(_consts[86])))
	He = *(*int32)(unsafe.Add(a, uint32(eG&du<<(uint(dv)%32))+uint32(_consts[87])))
	ql = Hb ^ (Hc ^ (Hd ^ He))
	Hf = *(*int32)(unsafe.Add(a, uint32(ck+4)))
	eH = Hf ^ qh
	Hg = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eH)>>(uint(dr)%32))&W)+uint32(_consts[84])))
	Hh = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eH)>>(uint(ds)%32))&W)+uint32(_consts[85])))
	Hi = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eH)>>(uint(dt)%32))&W)+uint32(_consts[86])))
	Hj = *(*int32)(unsafe.Add(a, uint32(eH&du<<(uint(dv)%32))+uint32(_consts[87])))
	qm = Hg ^ (Hh ^ (Hi ^ Hj))
	qn = qe - 1
	if qn != 0 {
		ck = ck + 20
		qc = qi
		qd = ql
		qe = qn
		qf = qj
		qg = qk
		qh = qm
		goto d6
	}
	qo = 20
	cl = cj + hh*qo - qo
	qp = qi
	qq = ql
	qr = qj
	qs = qk
	qt = qm
d7:
	Hk = *(*int32)(unsafe.Add(a, uint32(cl)+16))
	Hl = *(*int32)(unsafe.Add(a, uint32(cl)+12))
	Hm = *(*int32)(unsafe.Add(a, uint32(cl)+8))
	Hn = *(*int32)(unsafe.Add(a, uint32(cl)+4))
	Ho = *(*int32)(unsafe.Add(a, uint32(cl)))
	qu = Ho ^ qp
	I = 8
	J = 255
	K = 2
	Hp = *(*int32)(unsafe.Add(a, uint32(qu&J<<(uint(K)%32))+uint32(_consts[83])))
	qv = int32(uint32(qu)>>(uint(I)%32)) ^ Hp
	Hq = *(*int32)(unsafe.Add(a, uint32(qv&J<<(uint(K)%32))+uint32(_consts[83])))
	qw = int32(uint32(qv)>>(uint(I)%32)) ^ Hq
	Hr = *(*int32)(unsafe.Add(a, uint32(qw&J<<(uint(K)%32))+uint32(_consts[83])))
	qx = int32(uint32(qw)>>(uint(I)%32)) ^ Hr
	Hs = *(*int32)(unsafe.Add(a, uint32(qx&J<<(uint(K)%32))+uint32(_consts[83])))
	qy = Hn ^ (Hs ^ qt) ^ int32(uint32(qx)>>(uint(I)%32))
	Ht = *(*int32)(unsafe.Add(a, uint32(qy&J<<(uint(K)%32))+uint32(_consts[83])))
	qz = int32(uint32(qy)>>(uint(I)%32)) ^ Ht
	Hu = *(*int32)(unsafe.Add(a, uint32(qz&J<<(uint(K)%32))+uint32(_consts[83])))
	qA = int32(uint32(qz)>>(uint(I)%32)) ^ Hu
	Hv = *(*int32)(unsafe.Add(a, uint32(qA&J<<(uint(K)%32))+uint32(_consts[83])))
	qB = int32(uint32(qA)>>(uint(I)%32)) ^ Hv
	Hw = *(*int32)(unsafe.Add(a, uint32(qB&J<<(uint(K)%32))+uint32(_consts[83])))
	qC = Hm ^ (Hw ^ qq) ^ int32(uint32(qB)>>(uint(I)%32))
	Hx = *(*int32)(unsafe.Add(a, uint32(qC&J<<(uint(K)%32))+uint32(_consts[83])))
	qD = int32(uint32(qC)>>(uint(I)%32)) ^ Hx
	Hy = *(*int32)(unsafe.Add(a, uint32(qD&J<<(uint(K)%32))+uint32(_consts[83])))
	qE = int32(uint32(qD)>>(uint(I)%32)) ^ Hy
	Hz = *(*int32)(unsafe.Add(a, uint32(qE&J<<(uint(K)%32))+uint32(_consts[83])))
	qF = int32(uint32(qE)>>(uint(I)%32)) ^ Hz
	HA = *(*int32)(unsafe.Add(a, uint32(qF&J<<(uint(K)%32))+uint32(_consts[83])))
	qG = Hl ^ (HA ^ qs) ^ int32(uint32(qF)>>(uint(I)%32))
	HB = *(*int32)(unsafe.Add(a, uint32(qG&J<<(uint(K)%32))+uint32(_consts[83])))
	qH = int32(uint32(qG)>>(uint(I)%32)) ^ HB
	HC = *(*int32)(unsafe.Add(a, uint32(qH&J<<(uint(K)%32))+uint32(_consts[83])))
	qI = int32(uint32(qH)>>(uint(I)%32)) ^ HC
	HD = *(*int32)(unsafe.Add(a, uint32(qI&J<<(uint(K)%32))+uint32(_consts[83])))
	qJ = int32(uint32(qI)>>(uint(I)%32)) ^ HD
	HE = *(*int32)(unsafe.Add(a, uint32(qJ&J<<(uint(K)%32))+uint32(_consts[83])))
	qK = Hk ^ (HE ^ qr) ^ int32(uint32(qJ)>>(uint(I)%32))
	HF = *(*int32)(unsafe.Add(a, uint32(qK&J<<(uint(K)%32))+uint32(_consts[83])))
	qL = int32(uint32(qK)>>(uint(I)%32)) ^ HF
	HG = *(*int32)(unsafe.Add(a, uint32(qL&J<<(uint(K)%32))+uint32(_consts[83])))
	qM = int32(uint32(qL)>>(uint(I)%32)) ^ HG
	HH = *(*int32)(unsafe.Add(a, uint32(qM&J<<(uint(K)%32))+uint32(_consts[83])))
	qN = int32(uint32(qM)>>(uint(I)%32)) ^ HH
	HI = *(*int32)(unsafe.Add(a, uint32(qN&J<<(uint(K)%32))+uint32(_consts[83])))
	hi = cl + 20
	eI = cF + hh*-20
	hj = int32(uint32(qN)>>(uint(I)%32)) ^ HI
	goto d0
d4:
	GP = int32(*(*uint8)(unsafe.Add(a, uint32(af)+1)))
	hb = 2
	GQ = *(*int32)(unsafe.Add(a, uint32((GP^g9)&255<<(uint(hb)%32))+uint32(_consts[83])))
	hc = GQ ^ int32(uint32(g9)>>8)
	p6 = ch - hb
	hd = 0
	p7 = af + hb
	if base.B2i32(p6 == hd)|base.B2i32(p7&3 == hd) != hd {
		cj = p7
		cF = p6
		cG = hc
		goto t
	}
	GR = int32(*(*uint8)(unsafe.Add(a, uint32(af)+2)))
	GS = *(*int32)(unsafe.Add(a, uint32((GR^hc)&255<<2)+uint32(_consts[83])))
	he = GS ^ int32(uint32(hc)>>8)
	hf = 3
	p8 = ch - hf
	hg = 0
	p9 = af + hf
	if base.B2i32(p8 == hg)|base.B2i32(p9&hf == hg) != hg {
		cj = p9
		cF = p8
		cG = he
		goto t
	}
	GT = int32(*(*uint8)(unsafe.Add(a, uint32(af)+3)))
	GU = *(*int32)(unsafe.Add(a, uint32((GT^he)&255<<2)+uint32(_consts[83])))
	qa = 4
	cj = af + qa
	cF = ch - qa
	cG = GU ^ int32(uint32(he)>>8)
	goto t
d5:
	cl = cj
	qp = cG
	qq = 0
	qr = ci
	qs = ci
	qt = ci
	goto d7
d1:
	aD = hi
	qO = eI
	hk = hj
d8:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	HJ = int32(*(*uint8)(unsafe.Add(a, uint32(aD))))
	bD = 255
	a2 = 2
	HK = *(*int32)(unsafe.Add(a, uint32((HJ^hk)&bD<<(uint(a2)%32))+uint32(_consts[83])))
	aE = 8
	qP = HK ^ int32(uint32(hk)>>(uint(aE)%32))
	HL = int32(*(*uint8)(unsafe.Add(a, uint32(aD+1))))
	HM = *(*int32)(unsafe.Add(a, uint32((HL^qP)&bD<<(uint(a2)%32))+uint32(_consts[83])))
	qQ = int32(uint32(qP)>>(uint(aE)%32)) ^ HM
	HN = int32(*(*uint8)(unsafe.Add(a, uint32(aD+a2))))
	HO = *(*int32)(unsafe.Add(a, uint32((HN^qQ)&bD<<(uint(a2)%32))+uint32(_consts[83])))
	qR = int32(uint32(qQ)>>(uint(aE)%32)) ^ HO
	HP = int32(*(*uint8)(unsafe.Add(a, uint32(aD+3))))
	HQ = *(*int32)(unsafe.Add(a, uint32((HP^qR)&bD<<(uint(a2)%32))+uint32(_consts[83])))
	qS = int32(uint32(qR)>>(uint(aE)%32)) ^ HQ
	HR = int32(*(*uint8)(unsafe.Add(a, uint32(aD+4))))
	HS = *(*int32)(unsafe.Add(a, uint32((HR^qS)&bD<<(uint(a2)%32))+uint32(_consts[83])))
	qT = int32(uint32(qS)>>(uint(aE)%32)) ^ HS
	HT = int32(*(*uint8)(unsafe.Add(a, uint32(aD+5))))
	HU = *(*int32)(unsafe.Add(a, uint32((HT^qT)&bD<<(uint(a2)%32))+uint32(_consts[83])))
	qU = int32(uint32(qT)>>(uint(aE)%32)) ^ HU
	HV = int32(*(*uint8)(unsafe.Add(a, uint32(aD+6))))
	HW = *(*int32)(unsafe.Add(a, uint32((HV^qU)&bD<<(uint(a2)%32))+uint32(_consts[83])))
	qV = int32(uint32(qU)>>(uint(aE)%32)) ^ HW
	qW = 7
	HX = int32(*(*uint8)(unsafe.Add(a, uint32(aD+qW))))
	HY = *(*int32)(unsafe.Add(a, uint32((HX^qV)&bD<<(uint(a2)%32))+uint32(_consts[83])))
	qX = int32(uint32(qV)>>(uint(aE)%32)) ^ HY
	qY = aD + aE
	hl = qO - aE
	if uint32(qW) < uint32(hl) {
		aD = qY
		qO = hl
		hk = qX
		goto d8
	}
	bE = qY
	bF = hl
	eJ = qX
	goto d2
dR:
	q2 = *(*int32)(unsafe.Add(a, uint32(i)+20))
	q3 = 1
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = q2 + q3
	Id = *(*int32)(unsafe.Add(a, uint32(i)+8))
	Ie = int32(*(*uint8)(unsafe.Add(a, uint32(i)+uint32(_consts[78]))))
	*(*uint8)(unsafe.Add(a, uint32(q2+Id))) = uint8(Ie)
	q4 = *(*int32)(unsafe.Add(a, uint32(i)+20))
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = q4 + q3
	If = *(*int32)(unsafe.Add(a, uint32(i)+8))
	Ig = int32(*(*uint8)(unsafe.Add(a, uint32(i)+uint32(_consts[82]))))
	*(*uint8)(unsafe.Add(a, uint32(q4+If))) = uint8(Ig)
	q5 = 0
	*(*uint16)(unsafe.Add(a, uint32(i)+uint32(_consts[78]))) = uint16(q5)
	q7 = q5
	goto dT
dU:
	aF = q8
	goto dV
dW:
	Il = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Im = *(*int32)(unsafe.Add(a, uint32(i)+16))
	base.MemoryCopy(m, Il, Im, aF)
	goto dX
bq:
	se = 0
	goto bv
br:
	if ag&3 == 0 {
		co = ag
		cH = cm
		cI = eK
		goto u
	}
	IA = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	IB = *(*int32)(unsafe.Add(a, uint32((IA^eK)&255<<2)+uint32(_consts[83])))
	ht = IB ^ int32(uint32(eK)>>8)
	rh = 1
	ri = cm - rh
	hu = 0
	rj = ag + rh
	if base.B2i32(ri == hu)|base.B2i32(rj&3 == hu) == hu {
		goto d9
	}
	co = rj
	cH = ri
	cI = ht
u:
	hB = base.I32_div_u_s(cH, int32(20))
	rp = hB - 1
	if rp == 0 {
		goto ea
	}
	cp = co
	rq = cI
	rr = 0
	rs = rp
	rt = cn
	ru = cn
	rv = cn
eb:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	II = *(*int32)(unsafe.Add(a, uint32(cp)))
	eL = II ^ rq
	dx = 22
	X = 1020
	IJ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eL)>>(uint(dx)%32))&X)+uint32(_consts[84])))
	dy = 14
	IK = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eL)>>(uint(dy)%32))&X)+uint32(_consts[85])))
	dz = 6
	IL = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eL)>>(uint(dz)%32))&X)+uint32(_consts[86])))
	dA = 255
	dB = 2
	IM = *(*int32)(unsafe.Add(a, uint32(eL&dA<<(uint(dB)%32))+uint32(_consts[87])))
	rw = IJ ^ (IK ^ (IL ^ IM))
	IN = *(*int32)(unsafe.Add(a, uint32(cp+16)))
	eM = IN ^ rt
	IO = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eM)>>(uint(dx)%32))&X)+uint32(_consts[84])))
	IP = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eM)>>(uint(dy)%32))&X)+uint32(_consts[85])))
	IQ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eM)>>(uint(dz)%32))&X)+uint32(_consts[86])))
	IR = *(*int32)(unsafe.Add(a, uint32(eM&dA<<(uint(dB)%32))+uint32(_consts[87])))
	rx = IO ^ (IP ^ (IQ ^ IR))
	IS = *(*int32)(unsafe.Add(a, uint32(cp+12)))
	eN = IS ^ ru
	IT = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eN)>>(uint(dx)%32))&X)+uint32(_consts[84])))
	IU = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eN)>>(uint(dy)%32))&X)+uint32(_consts[85])))
	IV = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eN)>>(uint(dz)%32))&X)+uint32(_consts[86])))
	IW = *(*int32)(unsafe.Add(a, uint32(eN&dA<<(uint(dB)%32))+uint32(_consts[87])))
	ry = IT ^ (IU ^ (IV ^ IW))
	IX = *(*int32)(unsafe.Add(a, uint32(cp+8)))
	eO = IX ^ rr
	IY = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eO)>>(uint(dx)%32))&X)+uint32(_consts[84])))
	IZ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eO)>>(uint(dy)%32))&X)+uint32(_consts[85])))
	I0 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eO)>>(uint(dz)%32))&X)+uint32(_consts[86])))
	I1 = *(*int32)(unsafe.Add(a, uint32(eO&dA<<(uint(dB)%32))+uint32(_consts[87])))
	rz = IY ^ (IZ ^ (I0 ^ I1))
	I2 = *(*int32)(unsafe.Add(a, uint32(cp+4)))
	eP = I2 ^ rv
	I3 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eP)>>(uint(dx)%32))&X)+uint32(_consts[84])))
	I4 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eP)>>(uint(dy)%32))&X)+uint32(_consts[85])))
	I5 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eP)>>(uint(dz)%32))&X)+uint32(_consts[86])))
	I6 = *(*int32)(unsafe.Add(a, uint32(eP&dA<<(uint(dB)%32))+uint32(_consts[87])))
	rA = I3 ^ (I4 ^ (I5 ^ I6))
	rB = rs - 1
	if rB != 0 {
		cp = cp + 20
		rq = rw
		rr = rz
		rs = rB
		rt = rx
		ru = ry
		rv = rA
		goto eb
	}
	rC = 20
	cq = co + hB*rC - rC
	rD = rw
	rE = rz
	rF = rx
	rG = ry
	rH = rA
ec:
	I7 = *(*int32)(unsafe.Add(a, uint32(cq)+16))
	I8 = *(*int32)(unsafe.Add(a, uint32(cq)+12))
	I9 = *(*int32)(unsafe.Add(a, uint32(cq)+8))
	Ja = *(*int32)(unsafe.Add(a, uint32(cq)+4))
	Jb = *(*int32)(unsafe.Add(a, uint32(cq)))
	rI = Jb ^ rD
	L = 8
	N = 255
	O = 2
	Jc = *(*int32)(unsafe.Add(a, uint32(rI&N<<(uint(O)%32))+uint32(_consts[83])))
	rJ = int32(uint32(rI)>>(uint(L)%32)) ^ Jc
	Jd = *(*int32)(unsafe.Add(a, uint32(rJ&N<<(uint(O)%32))+uint32(_consts[83])))
	rK = int32(uint32(rJ)>>(uint(L)%32)) ^ Jd
	Je = *(*int32)(unsafe.Add(a, uint32(rK&N<<(uint(O)%32))+uint32(_consts[83])))
	rL = int32(uint32(rK)>>(uint(L)%32)) ^ Je
	Jf = *(*int32)(unsafe.Add(a, uint32(rL&N<<(uint(O)%32))+uint32(_consts[83])))
	rM = Ja ^ (Jf ^ rH) ^ int32(uint32(rL)>>(uint(L)%32))
	Jg = *(*int32)(unsafe.Add(a, uint32(rM&N<<(uint(O)%32))+uint32(_consts[83])))
	rN = int32(uint32(rM)>>(uint(L)%32)) ^ Jg
	Jh = *(*int32)(unsafe.Add(a, uint32(rN&N<<(uint(O)%32))+uint32(_consts[83])))
	rO = int32(uint32(rN)>>(uint(L)%32)) ^ Jh
	Ji = *(*int32)(unsafe.Add(a, uint32(rO&N<<(uint(O)%32))+uint32(_consts[83])))
	rP = int32(uint32(rO)>>(uint(L)%32)) ^ Ji
	Jj = *(*int32)(unsafe.Add(a, uint32(rP&N<<(uint(O)%32))+uint32(_consts[83])))
	rQ = I9 ^ (Jj ^ rE) ^ int32(uint32(rP)>>(uint(L)%32))
	Jk = *(*int32)(unsafe.Add(a, uint32(rQ&N<<(uint(O)%32))+uint32(_consts[83])))
	rR = int32(uint32(rQ)>>(uint(L)%32)) ^ Jk
	Jl = *(*int32)(unsafe.Add(a, uint32(rR&N<<(uint(O)%32))+uint32(_consts[83])))
	rS = int32(uint32(rR)>>(uint(L)%32)) ^ Jl
	Jm = *(*int32)(unsafe.Add(a, uint32(rS&N<<(uint(O)%32))+uint32(_consts[83])))
	rT = int32(uint32(rS)>>(uint(L)%32)) ^ Jm
	Jn = *(*int32)(unsafe.Add(a, uint32(rT&N<<(uint(O)%32))+uint32(_consts[83])))
	rU = I8 ^ (Jn ^ rG) ^ int32(uint32(rT)>>(uint(L)%32))
	Jo = *(*int32)(unsafe.Add(a, uint32(rU&N<<(uint(O)%32))+uint32(_consts[83])))
	rV = int32(uint32(rU)>>(uint(L)%32)) ^ Jo
	Jp = *(*int32)(unsafe.Add(a, uint32(rV&N<<(uint(O)%32))+uint32(_consts[83])))
	rW = int32(uint32(rV)>>(uint(L)%32)) ^ Jp
	Jq = *(*int32)(unsafe.Add(a, uint32(rW&N<<(uint(O)%32))+uint32(_consts[83])))
	rX = int32(uint32(rW)>>(uint(L)%32)) ^ Jq
	Jr = *(*int32)(unsafe.Add(a, uint32(rX&N<<(uint(O)%32))+uint32(_consts[83])))
	rY = I7 ^ (Jr ^ rF) ^ int32(uint32(rX)>>(uint(L)%32))
	Js = *(*int32)(unsafe.Add(a, uint32(rY&N<<(uint(O)%32))+uint32(_consts[83])))
	rZ = int32(uint32(rY)>>(uint(L)%32)) ^ Js
	Jt = *(*int32)(unsafe.Add(a, uint32(rZ&N<<(uint(O)%32))+uint32(_consts[83])))
	r0 = int32(uint32(rZ)>>(uint(L)%32)) ^ Jt
	Ju = *(*int32)(unsafe.Add(a, uint32(r0&N<<(uint(O)%32))+uint32(_consts[83])))
	r1 = int32(uint32(r0)>>(uint(L)%32)) ^ Ju
	Jv = *(*int32)(unsafe.Add(a, uint32(r1&N<<(uint(O)%32))+uint32(_consts[83])))
	hC = cq + 20
	eQ = cH + hB*-20
	hD = int32(uint32(r1)>>(uint(L)%32)) ^ Jv
	goto bs
d9:
	IC = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+1)))
	hv = 2
	ID = *(*int32)(unsafe.Add(a, uint32((IC^ht)&255<<(uint(hv)%32))+uint32(_consts[83])))
	hw = ID ^ int32(uint32(ht)>>8)
	rk = cm - hv
	hx = 0
	rl = ag + hv
	if base.B2i32(rk == hx)|base.B2i32(rl&3 == hx) != hx {
		co = rl
		cH = rk
		cI = hw
		goto u
	}
	IE = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+2)))
	IF = *(*int32)(unsafe.Add(a, uint32((IE^hw)&255<<2)+uint32(_consts[83])))
	hy = IF ^ int32(uint32(hw)>>8)
	hz = 3
	rm = cm - hz
	hA = 0
	rn = ag + hz
	if base.B2i32(rm == hA)|base.B2i32(rn&hz == hA) != hA {
		co = rn
		cH = rm
		cI = hy
		goto u
	}
	IG = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+3)))
	IH = *(*int32)(unsafe.Add(a, uint32((IG^hy)&255<<2)+uint32(_consts[83])))
	ro = 4
	co = ag + ro
	cH = cm - ro
	cI = IH ^ int32(uint32(hy)>>8)
	goto u
ea:
	cq = co
	rD = cI
	rE = 0
	rF = cn
	rG = cn
	rH = cn
	goto ec
bt:
	aG = hC
	r2 = eQ
	hE = hD
ed:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	Jw = int32(*(*uint8)(unsafe.Add(a, uint32(aG))))
	bH = 255
	a3 = 2
	Jx = *(*int32)(unsafe.Add(a, uint32((Jw^hE)&bH<<(uint(a3)%32))+uint32(_consts[83])))
	aH = 8
	r3 = Jx ^ int32(uint32(hE)>>(uint(aH)%32))
	Jy = int32(*(*uint8)(unsafe.Add(a, uint32(aG+1))))
	Jz = *(*int32)(unsafe.Add(a, uint32((Jy^r3)&bH<<(uint(a3)%32))+uint32(_consts[83])))
	r4 = int32(uint32(r3)>>(uint(aH)%32)) ^ Jz
	JA = int32(*(*uint8)(unsafe.Add(a, uint32(aG+a3))))
	JB = *(*int32)(unsafe.Add(a, uint32((JA^r4)&bH<<(uint(a3)%32))+uint32(_consts[83])))
	r5 = int32(uint32(r4)>>(uint(aH)%32)) ^ JB
	JC = int32(*(*uint8)(unsafe.Add(a, uint32(aG+3))))
	JD = *(*int32)(unsafe.Add(a, uint32((JC^r5)&bH<<(uint(a3)%32))+uint32(_consts[83])))
	r6 = int32(uint32(r5)>>(uint(aH)%32)) ^ JD
	JE = int32(*(*uint8)(unsafe.Add(a, uint32(aG+4))))
	JF = *(*int32)(unsafe.Add(a, uint32((JE^r6)&bH<<(uint(a3)%32))+uint32(_consts[83])))
	r7 = int32(uint32(r6)>>(uint(aH)%32)) ^ JF
	JG = int32(*(*uint8)(unsafe.Add(a, uint32(aG+5))))
	JH = *(*int32)(unsafe.Add(a, uint32((JG^r7)&bH<<(uint(a3)%32))+uint32(_consts[83])))
	r8 = int32(uint32(r7)>>(uint(aH)%32)) ^ JH
	JI = int32(*(*uint8)(unsafe.Add(a, uint32(aG+6))))
	JJ = *(*int32)(unsafe.Add(a, uint32((JI^r8)&bH<<(uint(a3)%32))+uint32(_consts[83])))
	r9 = int32(uint32(r8)>>(uint(aH)%32)) ^ JJ
	sa = 7
	JK = int32(*(*uint8)(unsafe.Add(a, uint32(aG+sa))))
	JL = *(*int32)(unsafe.Add(a, uint32((JK^r9)&bH<<(uint(a3)%32))+uint32(_consts[83])))
	sb = int32(uint32(r9)>>(uint(aH)%32)) ^ JL
	sc = aG + aH
	hF = r2 - aH
	if uint32(sa) < uint32(hF) {
		aG = sc
		r2 = hF
		hE = sb
		goto ed
	}
	bI = sc
	bJ = hF
	eR = sb
	goto bu
bh:
	J2 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	sf = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(J2) < uint32(sf+2) {
		goto ee
	}
	hM = sf
ef:
	sj = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = hM + sj
	Kb = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Kc = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*uint8)(unsafe.Add(a, uint32(Kb+hM))) = uint8(Kc)
	sk = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = sk + sj
	Kd = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Ke = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	Kf = int32(uint32(Ke) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(sk+Kd))) = uint8(Kf)
	hN = 0
	m.StepsLeft = d - 1
	Kg = Fn2087(m, hN, hN, hN)
	a = m.M
	d = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = Kg
	goto bi
ee:
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	m.StepsLeft = d - 1
	Fn6311(m, a4)
	a = m.M
	d = m.StepsLeft
	sg = *(*int32)(unsafe.Add(a, uint32(a4)+20))
	sh = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if uint32(sg) < uint32(sh) {
		goto eg
	}
	aI = sh
eh:
	if aI == 0 {
		goto ab
	}
	if aI != 0 {
		goto ei
	}
ej:
	J5 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = J5 + aI
	J6 = *(*int32)(unsafe.Add(a, uint32(a4)+16))
	*(*int32)(unsafe.Add(a, uint32(a4)+16)) = J6 + aI
	J7 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = J7 + aI
	J8 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = J8 - aI
	si = *(*int32)(unsafe.Add(a, uint32(a4)+20))
	*(*int32)(unsafe.Add(a, uint32(a4)+20)) = si - aI
	if si != aI {
		goto ab
	}
	J9 = *(*int32)(unsafe.Add(a, uint32(a4)+8))
	*(*int32)(unsafe.Add(a, uint32(a4)+16)) = J9
ab:
	Ka = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if Ka != 0 {
		ak = b
		goto b
	}
	hM = 0
	goto ef
eg:
	aI = sg
	goto eh
ei:
	J3 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	J4 = *(*int32)(unsafe.Add(a, uint32(a4)+16))
	base.MemoryCopy(m, J3, J4, aI)
	goto ej
bj:
	aJ = sl
	goto bk
bl:
	Kh = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Ki = *(*int32)(unsafe.Add(a, uint32(a5)+16))
	base.MemoryCopy(m, Kh, Ki, aJ)
	goto bm
aK:
	m.StepsLeft = d
	return 0
aL:
	m.StepsLeft = d - 1
	Ks = Fn6322(m, c, ah)
	a = m.M
	d = m.StepsLeft
	cN = Ks
	goto C
B:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	s3 = *(*int32)(unsafe.Add(a, uint32(c)+116))
	if 259 <= uint32(s3) {
		goto ek
	}
	m.StepsLeft = d - 1
	Fn6319(m, c)
	a = m.M
	d = m.StepsLeft
	s4 = 0
	eT = *(*int32)(unsafe.Add(a, uint32(c)+116))
	if ah|base.B2i32(259 <= uint32(eT)) == s4 {
		dG = s4
		goto v
	}
	if eT == 0 {
		goto el
	}
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = 0
	s5 = *(*int32)(unsafe.Add(a, uint32(c)+108))
	if uint32(eT) < 3 {
		dF = s5
		goto l
	}
	aN = s5
	hT = eT
em:
	if aN == 0 {
		dF = aN
		goto l
	}
	s6 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	dE = s6 + aN
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(dE-1))))
	LI = int32(*(*uint8)(unsafe.Add(a, uint32(dE))))
	if ai != LI {
		dF = aN
		goto l
	}
	LJ = int32(*(*uint8)(unsafe.Add(a, uint32(dE)+1)))
	if ai != LJ {
		dF = aN
		goto l
	}
	LK = int32(*(*uint8)(unsafe.Add(a, uint32(dE)+2)))
	if ai != LK {
		dF = aN
		goto l
	}
	hU = s6
	hV = 2
en:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	bL = aN + hU
	s7 = bL + 3
	LL = int32(*(*uint8)(unsafe.Add(a, uint32(s7))))
	if ai != LL {
		bM = s7
		goto k
	}
	s8 = bL + 4
	LM = int32(*(*uint8)(unsafe.Add(a, uint32(s8))))
	if ai != LM {
		bM = s8
		goto k
	}
	s9 = bL + 5
	LN = int32(*(*uint8)(unsafe.Add(a, uint32(s9))))
	if ai != LN {
		bM = s9
		goto k
	}
	ta = bL + 6
	LO = int32(*(*uint8)(unsafe.Add(a, uint32(ta))))
	if ai != LO {
		bM = ta
		goto k
	}
	tb = bL + 7
	LP = int32(*(*uint8)(unsafe.Add(a, uint32(tb))))
	if ai != LP {
		bM = tb
		goto k
	}
	tc = bL + 8
	LQ = int32(*(*uint8)(unsafe.Add(a, uint32(tc))))
	if ai != LQ {
		bM = tc
		goto k
	}
	td = bL + 9
	LR = int32(*(*uint8)(unsafe.Add(a, uint32(td))))
	if ai != LR {
		bM = td
		goto k
	}
	te = hU + 8
	LS = int32(*(*uint8)(unsafe.Add(a, uint32(bL+10))))
	if LS == ai {
		goto eo
	}
ep:
	bM = aN + te + 2
k:
	tf = bM - (dE + 258) + 258
	if uint32(tf) < uint32(hT) {
		goto eq
	}
	eU = hT
er:
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = eU
	hW = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[88])))
	if uint32(eU) < 3 {
		tp = aN
		hX = hW
		goto ac
	}
	cL = 1
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[88]))) = hW + cL
	LT = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[89])))
	*(*uint8)(unsafe.Add(a, uint32(LT+hW))) = uint8(cL)
	tg = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[88]))) = tg + cL
	LU = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[89])))
	th = 0
	*(*uint8)(unsafe.Add(a, uint32(tg+LU))) = uint8(th)
	ti = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[88]))) = ti + cL
	LV = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[89])))
	tj = eU - 3
	*(*uint8)(unsafe.Add(a, uint32(ti+LV))) = uint8(tj)
	tk = *(*int32)(unsafe.Add(a, uint32(c)+96))
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = th
	LW = int32(*(*uint8)(unsafe.Add(a, uint32(tj&255)+uint32(_consts[90]))))
	tl = 2
	tm = c + 1176 + LW<<(uint(tl)%32)
	LX = int32(*(*uint16)(unsafe.Add(a, uint32(tm))))
	LY = LX + cL
	*(*uint16)(unsafe.Add(a, uint32(tm))) = uint16(LY)
	LZ = int32(*(*uint8)(unsafe.Add(a, _consts[91])))
	tn = c + 2440 + LZ<<(uint(tl)%32)
	L0 = int32(*(*uint16)(unsafe.Add(a, uint32(tn))))
	L4 = L0 + cL
	*(*uint16)(unsafe.Add(a, uint32(tn))) = uint16(L4)
	L5 = *(*int32)(unsafe.Add(a, uint32(c)+116))
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = L5 - tk
	L6 = *(*int32)(unsafe.Add(a, uint32(c)+108))
	to = tk + L6
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = to
	tw = to
es:
	Mh = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[88])))
	Mi = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[92])))
	if Mh != Mi {
		goto B
	}
	hY = *(*int32)(unsafe.Add(a, uint32(c)+92))
	if 0 <= hY {
		goto et
	}
	tx = 0
eu:
	m.StepsLeft = d - 1
	Fn6312(m, c, tx, tw-hY, 0)
	a = m.M
	d = m.StepsLeft
	Mk = *(*int32)(unsafe.Add(a, uint32(c)+108))
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = Mk
	a9 = *(*int32)(unsafe.Add(a, uint32(c)))
	n = *(*int32)(unsafe.Add(a, uint32(a9)+28))
	ty = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[77])))
	if ty == 16 {
		goto ev
	}
	if ty < 8 {
		goto ew
	}
	tD = *(*int32)(unsafe.Add(a, uint32(n)+20))
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = tD + 1
	Mp = *(*int32)(unsafe.Add(a, uint32(n)+8))
	Mq = int32(*(*uint8)(unsafe.Add(a, uint32(n)+uint32(_consts[78]))))
	*(*uint8)(unsafe.Add(a, uint32(tD+Mp))) = uint8(Mq)
	Mr = int32(*(*uint8)(unsafe.Add(a, uint32(n)+uint32(_consts[82]))))
	*(*uint16)(unsafe.Add(a, uint32(n)+uint32(_consts[78]))) = uint16(Mr)
	Ms = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[77])))
	tE = Ms - 8
ex:
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[77]))) = tE
ew:
	tF = *(*int32)(unsafe.Add(a, uint32(n)+20))
	tG = *(*int32)(unsafe.Add(a, uint32(a9)+16))
	if uint32(tF) < uint32(tG) {
		goto ey
	}
	aO = tG
ez:
	if aO == 0 {
		goto ad
	}
	if aO != 0 {
		goto eA
	}
eB:
	Mv = *(*int32)(unsafe.Add(a, uint32(a9)+12))
	*(*int32)(unsafe.Add(a, uint32(a9)+12)) = Mv + aO
	Mw = *(*int32)(unsafe.Add(a, uint32(n)+16))
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = Mw + aO
	Mx = *(*int32)(unsafe.Add(a, uint32(a9)+20))
	*(*int32)(unsafe.Add(a, uint32(a9)+20)) = Mx + aO
	My = *(*int32)(unsafe.Add(a, uint32(a9)+16))
	*(*int32)(unsafe.Add(a, uint32(a9)+16)) = My - aO
	tH = *(*int32)(unsafe.Add(a, uint32(n)+20))
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = tH - aO
	if tH != aO {
		goto ad
	}
	Mz = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = Mz
ad:
	MA = *(*int32)(unsafe.Add(a, uint32(c)))
	MB = *(*int32)(unsafe.Add(a, uint32(MA)+16))
	if MB != 0 {
		goto B
	}
	dG = 0
v:
	cN = dG
	goto C
A:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	Ku = *(*int32)(unsafe.Add(a, uint32(c)+116))
	if Ku != 0 {
		goto ae
	}
	m.StepsLeft = d - 1
	Fn6319(m, c)
	a = m.M
	d = m.StepsLeft
	Kv = *(*int32)(unsafe.Add(a, uint32(c)+116))
	if Kv != 0 {
		goto ae
	}
	if ah != 0 {
		goto eC
	}
	dD = 0
w:
	cN = dD
	goto C
eC:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[81]))) = 0
	if ah == 4 {
		goto eD
	}
	Lm = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[88])))
	if Lm == 0 {
		goto af
	}
	hR = *(*int32)(unsafe.Add(a, uint32(c)+92))
	if 0 <= hR {
		goto eE
	}
	sS = 0
eF:
	Lo = *(*int32)(unsafe.Add(a, uint32(c)+108))
	m.StepsLeft = d - 1
	Fn6312(m, c, sS, Lo-hR, 0)
	a = m.M
	d = m.StepsLeft
	Lp = *(*int32)(unsafe.Add(a, uint32(c)+108))
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = Lp
	a8 = *(*int32)(unsafe.Add(a, uint32(c)))
	l = *(*int32)(unsafe.Add(a, uint32(a8)+28))
	sT = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[77])))
	if sT == 16 {
		goto eG
	}
	if sT < 8 {
		goto eH
	}
	sY = *(*int32)(unsafe.Add(a, uint32(l)+20))
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = sY + 1
	Lu = *(*int32)(unsafe.Add(a, uint32(l)+8))
	Lv = int32(*(*uint8)(unsafe.Add(a, uint32(l)+uint32(_consts[78]))))
	*(*uint8)(unsafe.Add(a, uint32(sY+Lu))) = uint8(Lv)
	Lw = int32(*(*uint8)(unsafe.Add(a, uint32(l)+uint32(_consts[82]))))
	*(*uint16)(unsafe.Add(a, uint32(l)+uint32(_consts[78]))) = uint16(Lw)
	Lx = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[77])))
	sZ = Lx - 8
eI:
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[77]))) = sZ
eH:
	s0 = *(*int32)(unsafe.Add(a, uint32(l)+20))
	s1 = *(*int32)(unsafe.Add(a, uint32(a8)+16))
	if uint32(s0) < uint32(s1) {
		goto eJ
	}
	aM = s1
eK:
	if aM == 0 {
		goto ag
	}
	if aM != 0 {
		goto eL
	}
eM:
	LA = *(*int32)(unsafe.Add(a, uint32(a8)+12))
	*(*int32)(unsafe.Add(a, uint32(a8)+12)) = LA + aM
	LB = *(*int32)(unsafe.Add(a, uint32(l)+16))
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = LB + aM
	LC = *(*int32)(unsafe.Add(a, uint32(a8)+20))
	*(*int32)(unsafe.Add(a, uint32(a8)+20)) = LC + aM
	LD = *(*int32)(unsafe.Add(a, uint32(a8)+16))
	*(*int32)(unsafe.Add(a, uint32(a8)+16)) = LD - aM
	s2 = *(*int32)(unsafe.Add(a, uint32(l)+20))
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = s2 - aM
	if s2 != aM {
		goto ag
	}
	LE = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = LE
ag:
	LF = *(*int32)(unsafe.Add(a, uint32(c)))
	LG = *(*int32)(unsafe.Add(a, uint32(LF)+16))
	if LG != 0 {
		goto af
	}
	dD = 0
	goto w
eN:
	dD = 0
	goto w
ae:
	hO = 0
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = hO
	Kw = *(*int32)(unsafe.Add(a, uint32(c)+56))
	Kx = *(*int32)(unsafe.Add(a, uint32(c)+108))
	sp = int32(*(*uint8)(unsafe.Add(a, uint32(Kw+Kx))))
	sq = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[88])))
	cK = 1
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[88]))) = sq + cK
	Ky = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[89])))
	*(*uint8)(unsafe.Add(a, uint32(sq+Ky))) = uint8(hO)
	sr = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[88]))) = sr + cK
	Kz = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[89])))
	*(*uint8)(unsafe.Add(a, uint32(sr+Kz))) = uint8(hO)
	ss = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[88]))) = ss + cK
	KA = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[89])))
	*(*uint8)(unsafe.Add(a, uint32(ss+KA))) = uint8(sp)
	st = c + 148 + sp<<2
	KB = int32(*(*uint16)(unsafe.Add(a, uint32(st))))
	KC = KB + cK
	*(*uint16)(unsafe.Add(a, uint32(st))) = uint16(KC)
	KD = *(*int32)(unsafe.Add(a, uint32(c)+116))
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = KD - cK
	KE = *(*int32)(unsafe.Add(a, uint32(c)+108))
	su = KE + cK
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = su
	KF = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[88])))
	KG = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[92])))
	if KF != KG {
		goto A
	}
	hP = *(*int32)(unsafe.Add(a, uint32(c)+92))
	if 0 <= hP {
		goto eO
	}
	sv = 0
eP:
	m.StepsLeft = d - 1
	Fn6312(m, c, sv, su-hP, 0)
	a = m.M
	d = m.StepsLeft
	KI = *(*int32)(unsafe.Add(a, uint32(c)+108))
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = KI
	a6 = *(*int32)(unsafe.Add(a, uint32(c)))
	j = *(*int32)(unsafe.Add(a, uint32(a6)+28))
	sw = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[77])))
	if sw == 16 {
		goto eQ
	}
	if sw < 8 {
		goto eR
	}
	sB = *(*int32)(unsafe.Add(a, uint32(j)+20))
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = sB + 1
	KN = *(*int32)(unsafe.Add(a, uint32(j)+8))
	KO = int32(*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[78]))))
	*(*uint8)(unsafe.Add(a, uint32(sB+KN))) = uint8(KO)
	KP = int32(*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[82]))))
	*(*uint16)(unsafe.Add(a, uint32(j)+uint32(_consts[78]))) = uint16(KP)
	KQ = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[77])))
	sC = KQ - 8
eS:
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[77]))) = sC
eR:
	sD = *(*int32)(unsafe.Add(a, uint32(j)+20))
	sE = *(*int32)(unsafe.Add(a, uint32(a6)+16))
	if uint32(sD) < uint32(sE) {
		goto eT
	}
	aK = sE
eU:
	if aK == 0 {
		goto ah
	}
	if aK != 0 {
		goto eV
	}
eW:
	KT = *(*int32)(unsafe.Add(a, uint32(a6)+12))
	*(*int32)(unsafe.Add(a, uint32(a6)+12)) = KT + aK
	KU = *(*int32)(unsafe.Add(a, uint32(j)+16))
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = KU + aK
	KV = *(*int32)(unsafe.Add(a, uint32(a6)+20))
	*(*int32)(unsafe.Add(a, uint32(a6)+20)) = KV + aK
	KW = *(*int32)(unsafe.Add(a, uint32(a6)+16))
	*(*int32)(unsafe.Add(a, uint32(a6)+16)) = KW - aK
	sF = *(*int32)(unsafe.Add(a, uint32(j)+20))
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = sF - aK
	if sF != aK {
		goto ah
	}
	KX = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = KX
ah:
	KY = *(*int32)(unsafe.Add(a, uint32(c)))
	KZ = *(*int32)(unsafe.Add(a, uint32(KY)+16))
	if KZ != 0 {
		goto A
	}
	goto eN
eO:
	KH = *(*int32)(unsafe.Add(a, uint32(c)+56))
	sv = KH + hP
	goto eP
eQ:
	sx = *(*int32)(unsafe.Add(a, uint32(j)+20))
	sy = 1
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = sx + sy
	KJ = *(*int32)(unsafe.Add(a, uint32(j)+8))
	KK = int32(*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[78]))))
	*(*uint8)(unsafe.Add(a, uint32(sx+KJ))) = uint8(KK)
	sz = *(*int32)(unsafe.Add(a, uint32(j)+20))
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = sz + sy
	KL = *(*int32)(unsafe.Add(a, uint32(j)+8))
	KM = int32(*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[82]))))
	*(*uint8)(unsafe.Add(a, uint32(sz+KL))) = uint8(KM)
	sA = 0
	*(*uint16)(unsafe.Add(a, uint32(j)+uint32(_consts[78]))) = uint16(sA)
	sC = sA
	goto eS
eT:
	aK = sD
	goto eU
eV:
	KR = *(*int32)(unsafe.Add(a, uint32(a6)+12))
	KS = *(*int32)(unsafe.Add(a, uint32(j)+16))
	base.MemoryCopy(m, KR, KS, aK)
	goto eW
E:
	dD = hS
	goto w
eD:
	hQ = *(*int32)(unsafe.Add(a, uint32(c)+92))
	if 0 <= hQ {
		goto eX
	}
	sG = 0
eY:
	K1 = *(*int32)(unsafe.Add(a, uint32(c)+108))
	m.StepsLeft = d - 1
	Fn6312(m, c, sG, K1-hQ, 1)
	a = m.M
	d = m.StepsLeft
	K2 = *(*int32)(unsafe.Add(a, uint32(c)+108))
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = K2
	a7 = *(*int32)(unsafe.Add(a, uint32(c)))
	k = *(*int32)(unsafe.Add(a, uint32(a7)+28))
	sH = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[77])))
	if sH == 16 {
		goto eZ
	}
	if sH < 8 {
		goto e0
	}
	sM = *(*int32)(unsafe.Add(a, uint32(k)+20))
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = sM + 1
	K7 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	K8 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[78]))))
	*(*uint8)(unsafe.Add(a, uint32(sM+K7))) = uint8(K8)
	K9 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[82]))))
	*(*uint16)(unsafe.Add(a, uint32(k)+uint32(_consts[78]))) = uint16(K9)
	La = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[77])))
	sN = La - 8
e1:
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[77]))) = sN
e0:
	sO = *(*int32)(unsafe.Add(a, uint32(k)+20))
	sP = *(*int32)(unsafe.Add(a, uint32(a7)+16))
	if uint32(sO) < uint32(sP) {
		goto e2
	}
	aL = sP
e3:
	if aL == 0 {
		goto ai
	}
	if aL != 0 {
		goto e4
	}
e5:
	Ld = *(*int32)(unsafe.Add(a, uint32(a7)+12))
	*(*int32)(unsafe.Add(a, uint32(a7)+12)) = Ld + aL
	Le = *(*int32)(unsafe.Add(a, uint32(k)+16))
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = Le + aL
	Lf = *(*int32)(unsafe.Add(a, uint32(a7)+20))
	*(*int32)(unsafe.Add(a, uint32(a7)+20)) = Lf + aL
	Lg = *(*int32)(unsafe.Add(a, uint32(a7)+16))
	*(*int32)(unsafe.Add(a, uint32(a7)+16)) = Lg - aL
	sQ = *(*int32)(unsafe.Add(a, uint32(k)+20))
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = sQ - aL
	if sQ != aL {
		goto ai
	}
	Lh = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = Lh
ai:
	Li = *(*int32)(unsafe.Add(a, uint32(c)))
	Lj = *(*int32)(unsafe.Add(a, uint32(Li)+16))
	if Lj == 0 {
		goto e6
	}
e7:
	dD = 3
	goto w
eX:
	K0 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	sG = K0 + hQ
	goto eY
eZ:
	sI = *(*int32)(unsafe.Add(a, uint32(k)+20))
	sJ = 1
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = sI + sJ
	K3 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	K4 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[78]))))
	*(*uint8)(unsafe.Add(a, uint32(sI+K3))) = uint8(K4)
	sK = *(*int32)(unsafe.Add(a, uint32(k)+20))
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = sK + sJ
	K5 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	K6 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[82]))))
	*(*uint8)(unsafe.Add(a, uint32(sK+K5))) = uint8(K6)
	sL = 0
	*(*uint16)(unsafe.Add(a, uint32(k)+uint32(_consts[78]))) = uint16(sL)
	sN = sL
	goto e1
e2:
	aL = sO
	goto e3
e4:
	Lb = *(*int32)(unsafe.Add(a, uint32(a7)+12))
	Lc = *(*int32)(unsafe.Add(a, uint32(k)+16))
	base.MemoryCopy(m, Lb, Lc, aL)
	goto e5
e6:
	sR = 2
	Lk = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if Lk != 0 {
		hS = sR
		goto E
	}
	Ll = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if Ll != 0 {
		hS = sR
		goto E
	}
	goto e7
af:
	hS = 1
	goto E
eE:
	Ln = *(*int32)(unsafe.Add(a, uint32(c)+56))
	sS = Ln + hR
	goto eF
eG:
	sU = *(*int32)(unsafe.Add(a, uint32(l)+20))
	sV = 1
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = sU + sV
	Lq = *(*int32)(unsafe.Add(a, uint32(l)+8))
	Lr = int32(*(*uint8)(unsafe.Add(a, uint32(l)+uint32(_consts[78]))))
	*(*uint8)(unsafe.Add(a, uint32(sU+Lq))) = uint8(Lr)
	sW = *(*int32)(unsafe.Add(a, uint32(l)+20))
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = sW + sV
	Ls = *(*int32)(unsafe.Add(a, uint32(l)+8))
	Lt = int32(*(*uint8)(unsafe.Add(a, uint32(l)+uint32(_consts[82]))))
	*(*uint8)(unsafe.Add(a, uint32(sW+Ls))) = uint8(Lt)
	sX = 0
	*(*uint16)(unsafe.Add(a, uint32(l)+uint32(_consts[78]))) = uint16(sX)
	sZ = sX
	goto eI
eJ:
	aM = s0
	goto eK
eL:
	Ly = *(*int32)(unsafe.Add(a, uint32(a8)+12))
	Lz = *(*int32)(unsafe.Add(a, uint32(l)+16))
	base.MemoryCopy(m, Ly, Lz, aM)
	goto eM
el:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[81]))) = 0
	if ah == 4 {
		goto e8
	}
	MY = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[88])))
	if MY == 0 {
		goto aj
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(c)+92))
	if 0 <= h0 {
		goto e9
	}
	tU = 0
fa:
	M0 = *(*int32)(unsafe.Add(a, uint32(c)+108))
	m.StepsLeft = d - 1
	Fn6312(m, c, tU, M0-h0, 0)
	a = m.M
	d = m.StepsLeft
	M1 = *(*int32)(unsafe.Add(a, uint32(c)+108))
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = M1
	bb = *(*int32)(unsafe.Add(a, uint32(c)))
	p = *(*int32)(unsafe.Add(a, uint32(bb)+28))
	tV = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[77])))
	if tV == 16 {
		goto fb
	}
	if tV < 8 {
		goto fc
	}
	t0 = *(*int32)(unsafe.Add(a, uint32(p)+20))
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = t0 + 1
	M6 = *(*int32)(unsafe.Add(a, uint32(p)+8))
	M7 = int32(*(*uint8)(unsafe.Add(a, uint32(p)+uint32(_consts[78]))))
	*(*uint8)(unsafe.Add(a, uint32(t0+M6))) = uint8(M7)
	M8 = int32(*(*uint8)(unsafe.Add(a, uint32(p)+uint32(_consts[82]))))
	*(*uint16)(unsafe.Add(a, uint32(p)+uint32(_consts[78]))) = uint16(M8)
	M9 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[77])))
	t1 = M9 - 8
fd:
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[77]))) = t1
fc:
	t2 = *(*int32)(unsafe.Add(a, uint32(p)+20))
	t3 = *(*int32)(unsafe.Add(a, uint32(bb)+16))
	if uint32(t2) < uint32(t3) {
		goto fe
	}
	aQ = t3
ff:
	if aQ == 0 {
		goto ak
	}
	if aQ != 0 {
		goto fg
	}
fh:
	Nc = *(*int32)(unsafe.Add(a, uint32(bb)+12))
	*(*int32)(unsafe.Add(a, uint32(bb)+12)) = Nc + aQ
	Nd = *(*int32)(unsafe.Add(a, uint32(p)+16))
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = Nd + aQ
	Ne = *(*int32)(unsafe.Add(a, uint32(bb)+20))
	*(*int32)(unsafe.Add(a, uint32(bb)+20)) = Ne + aQ
	Nf = *(*int32)(unsafe.Add(a, uint32(bb)+16))
	*(*int32)(unsafe.Add(a, uint32(bb)+16)) = Nf - aQ
	t4 = *(*int32)(unsafe.Add(a, uint32(p)+20))
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = t4 - aQ
	if t4 != aQ {
		goto ak
	}
	Ng = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = Ng
ak:
	Nh = *(*int32)(unsafe.Add(a, uint32(c)))
	Ni = *(*int32)(unsafe.Add(a, uint32(Nh)+16))
	if Ni != 0 {
		goto aj
	}
	dG = 0
	goto v
ac:
	L8 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	tq = int32(*(*uint8)(unsafe.Add(a, uint32(L8+tp))))
	cM = 1
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[88]))) = hX + cM
	Ma = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[89])))
	tr = 0
	*(*uint8)(unsafe.Add(a, uint32(Ma+hX))) = uint8(tr)
	ts = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[88]))) = ts + cM
	Mb = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[89])))
	*(*uint8)(unsafe.Add(a, uint32(ts+Mb))) = uint8(tr)
	tt = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[88]))) = tt + cM
	Mc = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[89])))
	*(*uint8)(unsafe.Add(a, uint32(tt+Mc))) = uint8(tq)
	tu = c + 148 + tq<<2
	Md = int32(*(*uint16)(unsafe.Add(a, uint32(tu))))
	Me = Md + cM
	*(*uint16)(unsafe.Add(a, uint32(tu))) = uint16(Me)
	Mf = *(*int32)(unsafe.Add(a, uint32(c)+116))
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = Mf - cM
	Mg = *(*int32)(unsafe.Add(a, uint32(c)+108))
	tv = Mg + cM
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = tv
	tw = tv
	goto es
l:
	L7 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[88])))
	tp = dF
	hX = L7
	goto ac
ek:
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = 0
	LH = *(*int32)(unsafe.Add(a, uint32(c)+108))
	aN = LH
	hT = s3
	goto em
eo:
	if uint32(hV) < 250 {
		hU = te
		hV = hV + 8
		goto en
	}
	goto ep
eq:
	eU = tf
	goto er
et:
	Mj = *(*int32)(unsafe.Add(a, uint32(c)+56))
	tx = Mj + hY
	goto eu
ev:
	tz = *(*int32)(unsafe.Add(a, uint32(n)+20))
	tA = 1
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = tz + tA
	Ml = *(*int32)(unsafe.Add(a, uint32(n)+8))
	Mm = int32(*(*uint8)(unsafe.Add(a, uint32(n)+uint32(_consts[78]))))
	*(*uint8)(unsafe.Add(a, uint32(tz+Ml))) = uint8(Mm)
	tB = *(*int32)(unsafe.Add(a, uint32(n)+20))
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = tB + tA
	Mn = *(*int32)(unsafe.Add(a, uint32(n)+8))
	Mo = int32(*(*uint8)(unsafe.Add(a, uint32(n)+uint32(_consts[82]))))
	*(*uint8)(unsafe.Add(a, uint32(tB+Mn))) = uint8(Mo)
	tC = 0
	*(*uint16)(unsafe.Add(a, uint32(n)+uint32(_consts[78]))) = uint16(tC)
	tE = tC
	goto ex
ey:
	aO = tF
	goto ez
eA:
	Mt = *(*int32)(unsafe.Add(a, uint32(a9)+12))
	Mu = *(*int32)(unsafe.Add(a, uint32(n)+16))
	base.MemoryCopy(m, Mt, Mu, aO)
	goto eB
F:
	dG = h1
	goto v
e8:
	hZ = *(*int32)(unsafe.Add(a, uint32(c)+92))
	if 0 <= hZ {
		goto fi
	}
	tI = 0
fj:
	MD = *(*int32)(unsafe.Add(a, uint32(c)+108))
	m.StepsLeft = d - 1
	Fn6312(m, c, tI, MD-hZ, 1)
	a = m.M
	d = m.StepsLeft
	ME = *(*int32)(unsafe.Add(a, uint32(c)+108))
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = ME
	ba = *(*int32)(unsafe.Add(a, uint32(c)))
	o = *(*int32)(unsafe.Add(a, uint32(ba)+28))
	tJ = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[77])))
	if tJ == 16 {
		goto fk
	}
	if tJ < 8 {
		goto fl
	}
	tO = *(*int32)(unsafe.Add(a, uint32(o)+20))
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = tO + 1
	MJ = *(*int32)(unsafe.Add(a, uint32(o)+8))
	MK = int32(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[78]))))
	*(*uint8)(unsafe.Add(a, uint32(tO+MJ))) = uint8(MK)
	ML = int32(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[82]))))
	*(*uint16)(unsafe.Add(a, uint32(o)+uint32(_consts[78]))) = uint16(ML)
	MM = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[77])))
	tP = MM - 8
fm:
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[77]))) = tP
fl:
	tQ = *(*int32)(unsafe.Add(a, uint32(o)+20))
	tR = *(*int32)(unsafe.Add(a, uint32(ba)+16))
	if uint32(tQ) < uint32(tR) {
		goto fn
	}
	aP = tR
fo:
	if aP == 0 {
		goto al
	}
	if aP != 0 {
		goto fp
	}
fq:
	MP = *(*int32)(unsafe.Add(a, uint32(ba)+12))
	*(*int32)(unsafe.Add(a, uint32(ba)+12)) = MP + aP
	MQ = *(*int32)(unsafe.Add(a, uint32(o)+16))
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = MQ + aP
	MR = *(*int32)(unsafe.Add(a, uint32(ba)+20))
	*(*int32)(unsafe.Add(a, uint32(ba)+20)) = MR + aP
	MS = *(*int32)(unsafe.Add(a, uint32(ba)+16))
	*(*int32)(unsafe.Add(a, uint32(ba)+16)) = MS - aP
	tS = *(*int32)(unsafe.Add(a, uint32(o)+20))
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = tS - aP
	if tS != aP {
		goto al
	}
	MT = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = MT
al:
	MU = *(*int32)(unsafe.Add(a, uint32(c)))
	MV = *(*int32)(unsafe.Add(a, uint32(MU)+16))
	if MV == 0 {
		goto fr
	}
fs:
	dG = 3
	goto v
fi:
	MC = *(*int32)(unsafe.Add(a, uint32(c)+56))
	tI = MC + hZ
	goto fj
fk:
	tK = *(*int32)(unsafe.Add(a, uint32(o)+20))
	tL = 1
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = tK + tL
	MF = *(*int32)(unsafe.Add(a, uint32(o)+8))
	MG = int32(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[78]))))
	*(*uint8)(unsafe.Add(a, uint32(tK+MF))) = uint8(MG)
	tM = *(*int32)(unsafe.Add(a, uint32(o)+20))
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = tM + tL
	MH = *(*int32)(unsafe.Add(a, uint32(o)+8))
	MI = int32(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[82]))))
	*(*uint8)(unsafe.Add(a, uint32(tM+MH))) = uint8(MI)
	tN = 0
	*(*uint16)(unsafe.Add(a, uint32(o)+uint32(_consts[78]))) = uint16(tN)
	tP = tN
	goto fm
fn:
	aP = tQ
	goto fo
fp:
	MN = *(*int32)(unsafe.Add(a, uint32(ba)+12))
	MO = *(*int32)(unsafe.Add(a, uint32(o)+16))
	base.MemoryCopy(m, MN, MO, aP)
	goto fq
fr:
	tT = 2
	MW = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if MW != 0 {
		h1 = tT
		goto F
	}
	MX = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if MX != 0 {
		h1 = tT
		goto F
	}
	goto fs
aj:
	h1 = 1
	goto F
e9:
	MZ = *(*int32)(unsafe.Add(a, uint32(c)+56))
	tU = MZ + h0
	goto fa
fb:
	tW = *(*int32)(unsafe.Add(a, uint32(p)+20))
	tX = 1
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = tW + tX
	M2 = *(*int32)(unsafe.Add(a, uint32(p)+8))
	M3 = int32(*(*uint8)(unsafe.Add(a, uint32(p)+uint32(_consts[78]))))
	*(*uint8)(unsafe.Add(a, uint32(tW+M2))) = uint8(M3)
	tY = *(*int32)(unsafe.Add(a, uint32(p)+20))
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = tY + tX
	M4 = *(*int32)(unsafe.Add(a, uint32(p)+8))
	M5 = int32(*(*uint8)(unsafe.Add(a, uint32(p)+uint32(_consts[82]))))
	*(*uint8)(unsafe.Add(a, uint32(tY+M4))) = uint8(M5)
	tZ = 0
	*(*uint16)(unsafe.Add(a, uint32(p)+uint32(_consts[78]))) = uint16(tZ)
	t1 = tZ
	goto fd
fe:
	aQ = t2
	goto ff
fg:
	Na = *(*int32)(unsafe.Add(a, uint32(bb)+12))
	Nb = *(*int32)(unsafe.Add(a, uint32(p)+16))
	base.MemoryCopy(m, Na, Nb, aQ)
	goto fh
aM:
	m.StepsLeft = d
	return 0
aN:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 666
	goto aO
aP:
	Nm = *(*int32)(unsafe.Add(a, uint32(Y)+16))
	if Nm != 0 {
		aj = 0
		goto a
	}
	ak = c
	goto b
aQ:
	Nn = int32(*(*uint16)(unsafe.Add(a, uint32(c)+uint32(_consts[78]))))
	h2 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[77])))
	h3 = int32(int64(Nn) | int64(int32(2)<<(uint(h2)%32)))
	*(*uint16)(unsafe.Add(a, uint32(c)+uint32(_consts[78]))) = uint16(h3)
	if 14 <= h2 {
		goto ft
	}
	h4 = h3
	eV = h2 + 3
fu:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[77]))) = eV
	if 10 <= eV {
		goto fv
	}
	h5 = h4
	eW = eV + 7
fw:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[77]))) = eW
	if eW == 16 {
		goto fx
	}
	if eW < 8 {
		goto fy
	}
	ui = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ui + 1
	Ny = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*uint8)(unsafe.Add(a, uint32(ui+Ny))) = uint8(h5)
	Nz = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[82]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+uint32(_consts[78]))) = uint16(Nz)
	NA = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[77])))
	uj = NA - 8
fz:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[77]))) = uj
fy:
	goto m
ft:
	t5 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	t6 = 1
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = t5 + t6
	No = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*uint8)(unsafe.Add(a, uint32(t5+No))) = uint8(h3)
	t7 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = t7 + t6
	Np = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Nq = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[82]))))
	*(*uint8)(unsafe.Add(a, uint32(t7+Np))) = uint8(Nq)
	t8 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[77])))
	t9 = int32(base.Ui32(int32(2)) >> (uint(16-t8) % 32))
	*(*uint16)(unsafe.Add(a, uint32(c)+uint32(_consts[78]))) = uint16(t9)
	h4 = t9
	eV = t8 - 13
	goto fu
fv:
	ua = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ub = 1
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ua + ub
	Nr = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*uint8)(unsafe.Add(a, uint32(ua+Nr))) = uint8(h4)
	uc = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = uc + ub
	Ns = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Nt = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[82]))))
	*(*uint8)(unsafe.Add(a, uint32(uc+Ns))) = uint8(Nt)
	ud = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+uint32(_consts[78]))) = uint16(ud)
	Nu = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[77])))
	h5 = ud
	eW = Nu - 9
	goto fw
fx:
	ue = *(*int32)(unsafe.Add(a, uint32(c)+20))
	uf = 1
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ue + uf
	Nv = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*uint8)(unsafe.Add(a, uint32(ue+Nv))) = uint8(h5)
	ug = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ug + uf
	Nw = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Nx = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[82]))))
	*(*uint8)(unsafe.Add(a, uint32(ug+Nw))) = uint8(Nx)
	uh = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+uint32(_consts[78]))) = uint16(uh)
	uj = uh
	goto fz
aR:
	NB = int32(*(*uint16)(unsafe.Add(a, uint32(c)+uint32(_consts[78]))))
	uk = int32(int64(NB) | int64(eX<<(uint(eY)%32)))
	*(*uint16)(unsafe.Add(a, uint32(c)+uint32(_consts[78]))) = uint16(uk)
	ul = *(*int32)(unsafe.Add(a, uint32(c)+20))
	um = 1
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ul + um
	NC = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*uint8)(unsafe.Add(a, uint32(ul+NC))) = uint8(uk)
	un = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = un + um
	ND = *(*int32)(unsafe.Add(a, uint32(c)+8))
	NE = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[82]))))
	*(*uint8)(unsafe.Add(a, uint32(un+ND))) = uint8(NE)
	uo = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[77])))
	up = int32(base.Ui32(int32(0)) >> (uint(16-uo) % 32))
	*(*uint16)(unsafe.Add(a, uint32(c)+uint32(_consts[78]))) = uint16(up)
	h6 = up
	eZ = uo - 13
	goto aS
aT:
	ur = *(*int32)(unsafe.Add(a, uint32(c)+20))
	us = 1
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ur + us
	NG = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*uint8)(unsafe.Add(a, uint32(ur+NG))) = uint8(h6)
	ut = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ut + us
	NH = *(*int32)(unsafe.Add(a, uint32(c)+8))
	NI = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[82]))))
	*(*uint8)(unsafe.Add(a, uint32(ut+NH))) = uint8(NI)
	goto Q
aU:
	base.MemoryFill(m, uz, int32(0), h8)
	goto aV
aW:
	aR = uA
	goto aX
aY:
	NV = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	NW = *(*int32)(unsafe.Add(a, uint32(bc)+16))
	base.MemoryCopy(m, NV, NW, aR)
	goto aZ
a8:
	m.StepsLeft = d
	return 0
a9:
	uE = *(*int32)(unsafe.Add(a, uint32(e)+20))
	cr = 1
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = uE + cr
	N3 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*uint8)(unsafe.Add(a, uint32(uE+N3))) = uint8(ib)
	uF = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = uF + cr
	N4 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	N5 = *(*int32)(unsafe.Add(a, uint32(P)+48))
	uG = 8
	N6 = int32(uint32(N5) >> (uint(uG) % 32))
	*(*uint8)(unsafe.Add(a, uint32(uF+N4))) = uint8(N6)
	uH = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = uH + cr
	N7 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	N8 = int32(*(*uint16)(unsafe.Add(a, uint32(P)+50)))
	*(*uint8)(unsafe.Add(a, uint32(uH+N7))) = uint8(N8)
	uI = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = uI + cr
	N9 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	Oa = int32(*(*uint8)(unsafe.Add(a, uint32(P)+51)))
	*(*uint8)(unsafe.Add(a, uint32(uI+N9))) = uint8(Oa)
	uJ = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = uJ + cr
	Ob = *(*int32)(unsafe.Add(a, uint32(e)+8))
	Oc = *(*int32)(unsafe.Add(a, uint32(P)+8))
	*(*uint8)(unsafe.Add(a, uint32(uJ+Ob))) = uint8(Oc)
	uK = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = uK + cr
	Od = *(*int32)(unsafe.Add(a, uint32(e)+8))
	Oe = *(*int32)(unsafe.Add(a, uint32(P)+8))
	Of = int32(uint32(Oe) >> (uint(uG) % 32))
	*(*uint8)(unsafe.Add(a, uint32(uK+Od))) = uint8(Of)
	uL = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = uL + cr
	Og = *(*int32)(unsafe.Add(a, uint32(e)+8))
	Oh = int32(*(*uint16)(unsafe.Add(a, uint32(P)+10)))
	*(*uint8)(unsafe.Add(a, uint32(uL+Og))) = uint8(Oh)
	Oi = int32(*(*uint8)(unsafe.Add(a, uint32(P)+11)))
	uQ = Oi
	goto ba
bb:
	aS = uS
	goto bc
bd:
	Oq = *(*int32)(unsafe.Add(a, uint32(P)+12))
	Or = *(*int32)(unsafe.Add(a, uint32(bd)+16))
	base.MemoryCopy(m, Oq, Or, aS)
	goto be
bf:
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 0 - uV
	goto bg
}
func Fn6878(m *base.Module, l0 int32, l1 int32) int32 {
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
	aC = Fn2365(m, aB)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	L = Fn6880(m, l0, 3514)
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
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 3514
e:
	m.StepsLeft = b
	return 0
d:
	m.StepsLeft = b - 1
	aH = Fn6881(m, l0, l1)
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
	Fn6904(m, l0, l1, 1)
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
	Fn6904(m, l0, l1, 28)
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
	ar = Fn2365(m, aq)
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
	ab = Fn2365(m, aa)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	y = Fn6880(m, l0, 3519)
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
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 3519
	goto e
n:
	X = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	m.StepsLeft = b - 1
	Y = Fn2365(m, X)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	x = Fn6880(m, l0, 3520)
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
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 3520
	goto e
q:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	m.StepsLeft = b - 1
	V = Fn2365(m, U)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	w = Fn6880(m, l0, 3524)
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
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 3524
	goto e
i:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	m.StepsLeft = b - 1
	S = Fn2365(m, R)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	v = Fn6880(m, l0, 3518)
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
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 3518
	goto e
r:
	if int32(1)<<(uint(u)%32)&8389121 != 0 {
		goto d
	}
	goto s
p:
	m.StepsLeft = b - 1
	P = Fn6889(m, l0, l1)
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
	if ap != 12719044 {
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
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 3516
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
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 3514
	goto a
U:
	s = H
	goto V
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 3514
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
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 3525
	goto a
P:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 3514
	goto a
R:
	if d == 1 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 3517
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
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 3518
	goto a
T:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 3524
	goto a
Q:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 3523
	goto a
L:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 3520
	goto a
O:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 3519
	goto a
M:
	if d == 1 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 3521
	goto a
X:
	aw = *(*int32)(unsafe.Add(a, uint32(t)))
	ax = *(*int32)(unsafe.Add(a, uint32(t)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(aw+ax*(J-1))))
	K = ay
	goto Y
W:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 3536
	goto a
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 16
	goto u
}
func Fn6881(m *base.Module, l0 int32, l1 int32) int32 {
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
	J = Fn6863(m, l0, l1)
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
	bY = Fn2339(m, bX)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 3525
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
	Fn6904(m, l0, l1, 13)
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
	aB = Fn2339(m, aA)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 3525
	goto c
a:
	m.StepsLeft = b
	return 0
D:
	m.StepsLeft = b - 1
	Fn6904(m, l0, l1, 12)
	a = m.M
	b = m.StepsLeft
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	goto c
I:
	m.StepsLeft = b - 1
	r = Fn6863(m, l0, l1)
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
	Y = Fn2338(m, bK, 12719044)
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
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 3528
	bO = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+41)) = uint8(bO)
	bP = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	m.StepsLeft = b - 1
	Z = Fn2364(m, bP)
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
	bR = Fn6710(m, r)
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
	Q = Fn6853(m, l0, 181, g+12)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	p = Fn6853(m, l0, 178, g+8)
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
	d = Fn6908(m, l0, l1, 2)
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
	U = Fn2338(m, bx, d)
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
	*(*int32)(unsafe.Add(a, uint32(bH))) = 3513
	bI = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = bI
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 3527
	goto c
n:
	m.StepsLeft = b - 1
	ba = Fn6916(m, l0, l1)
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
	a8 = Fn6863(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 3526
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
	a2 = Fn2339(m, a1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn6882(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	goto c
G:
	m.StepsLeft = b - 1
	aZ = Fn6863(m, l0, l1)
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
	aX = Fn6863(m, l0, l1)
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
	aG = Fn6737(m, l1)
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
	Fn6904(m, l0, l1, 10)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto c
z:
	m.StepsLeft = b - 1
	aD = Fn6915(m, l0, l1, 0)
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
	I = Fn6913(m, l0, e)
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
	aV = Fn6889(m, l0, l1)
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
	*(*int32)(unsafe.Add(a, uint32(aT))) = 3511
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = aU
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 3527
	goto K
ag:
	m.StepsLeft = b - 1
	a6 = Fn6916(m, l0, l1)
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
	bz = Fn6689(m, d)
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
	bM = Fn6710(m, r)
	a = m.M
	b = m.StepsLeft
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	goto d
W:
	*(*int32)(unsafe.Add(a, uint32(Z))) = 3528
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
	b6 = Fn2339(m, b5)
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
	Fn6904(m, l0, l1, 14)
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
	Fn6904(m, l0, l1, 15)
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
	if ci != 12719044 {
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
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 3516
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
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 3514
	goto b
aZ:
	E = au
	goto a0
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 3514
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
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 3525
	goto b
aU:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 3514
	goto b
aW:
	if j == 1 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 3517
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
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 3518
	goto b
aY:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 3524
	goto b
aV:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 3523
	goto b
aQ:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 3520
	goto b
aT:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 3519
	goto b
aR:
	if j == 1 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 3521
	goto b
a2:
	cn = *(*int32)(unsafe.Add(a, uint32(F)))
	co = *(*int32)(unsafe.Add(a, uint32(F)+12))
	cp = *(*int32)(unsafe.Add(a, uint32(cn+co*(aw-1))))
	ax = cp
	goto a3
a1:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 3536
	goto b
}
func Fn6889(m *base.Module, l0 int32, l1 int32) int32 {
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
	jY = Fn6857(m, l0)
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
	Fn6890(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	vc = m.ExcPending
	if vc != 0 {
		goto a
	}
	goto c
j:
	m.StepsLeft = b - 1
	Fn6924(m, l0, l1, l0+60)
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
	Fn6865(m, l0)
	a = m.M
	b = m.StepsLeft
	goto bW
e:
	mB = 1
	m.StepsLeft = b - 1
	Fn6904(m, l0, l1, mB)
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
	uW = Fn6886(m, mz, my, 8)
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
	uT = Fn6881(m, l0, l1)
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
	Fn6865(m, l0)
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
	um = Fn6886(m, lZ, lY, 32)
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
	uo = Fn6863(m, l0, l1)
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
	*(*int32)(unsafe.Add(a, uint32(uq))) = 3510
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
	t9 = Fn6886(m, lJ, lI, 8)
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
	lS = Fn6857(m, l0)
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
	ui = Fn6863(m, l0, l1)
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
	if aC == 12719044 {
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
	lg = Fn6857(m, l0)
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
	lh = Fn6863(m, l0, l1)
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
	Fn6858(m, l0, lh)
	a = m.M
	b = m.StepsLeft
	tU = m.ExcPending
	if tU != 0 {
		goto a
	}
	goto c
bz:
	m.StepsLeft = b - 1
	k5 = Fn6857(m, l0)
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
	tL = Fn6886(m, lc, lb, 8)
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
	lf = Fn6863(m, l0, l1)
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
	Fn6858(m, l0, lf)
	a = m.M
	b = m.StepsLeft
	tR = m.ExcPending
	if tR != 0 {
		goto a
	}
	goto c
bi:
	m.StepsLeft = b - 1
	k3 = Fn6857(m, l0)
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
	tE = Fn6863(m, l0, l1)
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
	k4 = Fn2338(m, tG, 12719044)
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
	ty = Fn6886(m, k1, k0, 32)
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
	Fn6923(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	tz = m.ExcPending
	if tz != 0 {
		goto a
	}
aa:
	m.StepsLeft = b - 1
	tA = Fn6863(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	tB = m.ExcPending
	if tB != 0 {
		goto a
	}
	if tA == 0 {
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 3518
	tC = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+41)) = uint8(tC)
	goto c
S:
	m.StepsLeft = b - 1
	kT = Fn6857(m, l0)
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
	tm = Fn6863(m, l0, l1)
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
	tp = Fn2339(m, to)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn6882(m, l0, l1)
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
	of = Fn6886(m, gl, gk, 8)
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
	Fn6865(m, l0)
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
	Fn6865(m, l0)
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
	nL = Fn6886(m, fP, fO, 8)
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
	Fn6865(m, l0)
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
	ny = Fn6886(m, fz, fy, 16)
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
	Fn6865(m, l0)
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
	ns = Fn6886(m, fr, fq, 32)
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
	Fn6904(m, l0, l1, 1)
	a = m.M
	b = m.StepsLeft
	nt = m.ExcPending
	if nt != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = 145
	m.StepsLeft = b - 1
	nu = Fn6863(m, l0, d)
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
	mV = Fn6886(m, eu, et, 8)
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
	mP = Fn6886(m, ed, ec, 8)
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
	Fn6904(m, l0, l1, 24)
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
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 3531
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
	Fn6904(m, l0, l1, 21)
	a = m.M
	b = m.StepsLeft
	mT = m.ExcPending
	if mT != 0 {
		goto a
	}
	goto dy
df:
	m.StepsLeft = b - 1
	Fn6904(m, l0, l1, 24)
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
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 3531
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
	Fn6904(m, l0, l1, 21)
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
	nf = Fn6886(m, fa, e9, 8)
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
	Fn6865(m, l0)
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
	Fn6865(m, l0)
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
	m6 = Fn6886(m, m4, m5, 8)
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
	Fn6904(m, l0, l1, 22)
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
	Fn6904(m, l0, l1, 22)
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
	Fn6923(m, l0, l1)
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
	Fn6904(m, l0, l1, 22)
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
	Fn6904(m, l0, l1, 22)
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
	n1 = *(*int32)(unsafe.Add(a, uint32(bq<<5)+uint32(_consts[93])))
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
	Fn6904(m, l0, l1, 22)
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
	Fn6904(m, l0, l1, 22)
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
	if ou != 12719044 {
		gz = gA
		bI = gB
		goto eH
	}
	goto eJ
eK:
	m.StepsLeft = b - 1
	Fn6890(m, l0, l1)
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
	Fn6704(m, ar, bP)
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
	Fn6707(m, as)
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
	Fn6706(m, e, f, bU)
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
	Fn6706(m, e, av, bU)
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
	Fn6904(m, l0, l1, 37)
	a = m.M
	b = m.StepsLeft
	s4 = m.ExcPending
	if s4 != 0 {
		goto a
	}
	goto c
bE:
	m.StepsLeft = b - 1
	sX = Fn6863(m, l0, l1)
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
	s0 = Fn2339(m, sZ)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn6882(m, l0, l1)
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
	sH = Fn6886(m, kf, ke, 32)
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
	sK = Fn6886(m, kn, km, 8)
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
	Fn6865(m, l0)
	a = m.M
	b = m.StepsLeft
	goto fw
bu:
	m.StepsLeft = b - 1
	Fn6904(m, l0, l1, 0)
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
	sz = Fn6863(m, l0, l1)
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
	*(*int32)(unsafe.Add(a, uint32(sC))) = 3511
	sD = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+41)) = uint8(sD)
	sE = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 3535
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
	st = Fn6886(m, j6, j5, 32)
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
	j8 = Fn6857(m, l0)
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
	sx = Fn6916(m, l0, l1)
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
	sq = Fn6916(m, l0, l1)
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
	sn = Fn6916(m, l0, l1)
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
	sf = Fn6916(m, l0, l1)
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
	Fn6904(m, l0, l1, 38)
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
	rL = Fn6886(m, ju, jt, 8)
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
		rW = Fn2339(m, rV)
		a = m.M
		b = m.StepsLeft
	}
G:
	m.StepsLeft = b - 1
	jL = Fn6857(m, l0)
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
	rY = Fn6863(m, l0, l1)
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
	ru = Fn6886(m, i6, i5, 8)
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
		rG = Fn2339(m, rF)
		a = m.M
		b = m.StepsLeft
	}
H:
	m.StepsLeft = b - 1
	jn = Fn6857(m, l0)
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
	rI = Fn6863(m, l0, l1)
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
	rj = Fn6886(m, iQ, iP, 8)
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
	Fn6904(m, l0, l1, 23)
	a = m.M
	b = m.StepsLeft
	rq = m.ExcPending
	if rq != 0 {
		goto a
	}
fT:
	m.StepsLeft = b - 1
	rr = Fn6863(m, l0, l1)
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
	rc = Fn6886(m, iD, iC, 8)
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
	Fn6904(m, l0, l1, 23)
	a = m.M
	b = m.StepsLeft
	rf = m.ExcPending
	if rf != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	rg = Fn6863(m, l0, l1)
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
	q9 = Fn2339(m, q8)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn6882(m, l0, l1)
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
	it = Fn6857(m, l0)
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
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 3534
	m.StepsLeft = b - 1
	q5 = Fn6907(m, l0, l1, 3)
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
	iq = Fn6857(m, l0)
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
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 3533
	m.StepsLeft = b - 1
	q1 = Fn6907(m, l0, l1, 4)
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
	Fn6904(m, l0, l1, 0)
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
	qo = Fn6886(m, hR, hQ, 32)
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
	qq = Fn6863(m, l0, l1)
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
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 3532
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
	qc = Fn6886(m, hI, hH, 32)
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
	ql = Fn6863(m, l0, l1)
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
	p7 = Fn6886(m, hA, hz, 32)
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
	p9 = Fn6863(m, l0, l1)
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
	Fn6904(m, l0, l1, 0)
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
	Fn6701(m, b3)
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
	pW = Fn6863(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	pX = m.ExcPending
	if pX != 0 {
		goto a
	}
	if pW == 0 {
		goto gv
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 3516
	c = J
	goto d
bk:
	m.StepsLeft = b - 1
	Fn6904(m, l0, l1, 0)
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
	Fn6904(m, l0, l1, g6)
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
	hb = Fn6911(m, l0, bZ, l1, py)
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
	Fn6904(m, l0, l1, 19)
	a = m.M
	b = m.StepsLeft
	pp = m.ExcPending
	if pp != 0 {
		goto a
	}
	goto c
be:
	m.StepsLeft = b - 1
	pn = Fn6915(m, l0, l1, 0)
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
	pe = Fn6735(m, l1, d, pd)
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
	pk = Fn6888(m, l0, d)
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
	Fn6904(m, l0, l1, 2)
	a = m.M
	b = m.StepsLeft
	o7 = m.ExcPending
	if o7 != 0 {
		goto a
	}
	o8 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	o9 = *(*int32)(unsafe.Add(a, uint32(o8)+88))
	m.StepsLeft = b - 1
	pa = Fn6736(m, l1, d, o9)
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
	Fn2570(m, d, pi)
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
	hg = Fn6911(m, l0, ax, l1, pI)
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
	p0 = Fn6878(m, l0, l1)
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
	Fn6904(m, l0, l1, 20)
	a = m.M
	b = m.StepsLeft
	p4 = m.ExcPending
	if p4 != 0 {
		goto a
	}
	goto gO
gg:
	m.StepsLeft = b - 1
	Fn6923(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	p8 = m.ExcPending
	if p8 != 0 {
		goto a
	}
	goto gh
gb:
	m.StepsLeft = b - 1
	Fn6923(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	qd = m.ExcPending
	if qd != 0 {
		goto a
	}
	goto gc
gd:
	m.StepsLeft = b - 1
	Fn6904(m, l0, l1, 22)
	a = m.M
	b = m.StepsLeft
	qi = m.ExcPending
	if qi != 0 {
		goto a
	}
	qj = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	qk = Fn2339(m, qj)
	a = m.M
	b = m.StepsLeft
	goto ge
f7:
	m.StepsLeft = b - 1
	Fn6923(m, l0, l1)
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
	qA = Fn6886(m, h2, h1, 32)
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
	h4 = Fn6863(m, l0, l1)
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
	Fn6904(m, l0, l1, 0)
	a = m.M
	b = m.StepsLeft
	qy = m.ExcPending
	if qy != 0 {
		goto a
	}
	goto c
gS:
	m.StepsLeft = b - 1
	Fn6923(m, l0, l1)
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
	qV = Fn6886(m, io, in, 32)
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
	qX = Fn6863(m, l0, l1)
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
	Fn6865(m, l0)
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
	Fn6904(m, l0, l1, 22)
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
	qQ = *(*int32)(unsafe.Add(a, uint32(cs<<5+12487520+cr<<2)))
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
	Fn6923(m, l0, l1)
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
	Fn6865(m, l0)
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
	Fn6865(m, l0)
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
	Fn6865(m, l0)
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
	rz = Fn6886(m, jj, 2, 8)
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
	Fn6904(m, l0, l1, 41)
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
	Fn6865(m, l0)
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
	rP = Fn6886(m, jH, jG, 8)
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
	Fn6904(m, l0, l1, 40)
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
	r4 = Fn6886(m, jS, jR, 8)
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
	jX = Fn6857(m, l0)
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
	sa = Fn6863(m, l0, l1)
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
	Fn6904(m, l0, l1, 36)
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
	si = Fn6863(m, l0, l1)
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
	Fn6923(m, l0, l1)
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
	Fn6923(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	sI = m.ExcPending
	if sI != 0 {
		goto a
	}
	goto fu
D:
	m.StepsLeft = b - 1
	sR = Fn6863(m, l0, l1)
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
	sU = Fn2339(m, sT)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn6882(m, l0, l1)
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
	sP = Fn6886(m, kA, 2, 8)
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
	Fn6904(m, l0, l1, 39)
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
	s6 = Fn6886(m, kI, kH, 8)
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
	kN = Fn6857(m, l0)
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
	kO = Fn6863(m, l0, l1)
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
	te = Fn2339(m, td)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn6882(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	tf = m.ExcPending
	if tf != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	kP = Fn6674(m, kO, 8548588, 4)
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
	Fn6904(m, l0, l1, 36)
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
	dl = 8502534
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
	Fn6904(m, l0, l1, 26)
	a = m.M
	b = m.StepsLeft
	tM = m.ExcPending
	if tM != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn6924(m, l0, l1, l0+60)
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
	le = Fn6857(m, l0)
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
	lB = Fn6857(m, l0)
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
	lC = Fn6863(m, l0, l1)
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
	Fn6858(m, l0, lC)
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
	Fn6904(m, l0, l1, 27)
	a = m.M
	b = m.StepsLeft
	tY = m.ExcPending
	if tY != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn6924(m, l0, l1, l0+60)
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
	Fn6904(m, l0, l1, 0)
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
	Fn6865(m, l0)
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
	Fn6923(m, l0, l1)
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
	uP = Fn6886(m, mr, mq, 32)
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
	uR = Fn6863(m, l0, l1)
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
	Fn6904(m, l0, l1, 22)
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
	Fn6865(m, l0)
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
	uG = *(*int32)(unsafe.Add(a, uint32(U<<5+12487520+aE<<2)))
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
	Fn6923(m, l0, l1)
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
	Fn6904(m, l0, l1, 22)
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
func Fn8204(m *base.Module, l0 int32) {
	aj := m.StepsLeft
	a := m.M
	var s, f6, f7, f8, f9, ga, gb, gc, gd, ge, gf, gg, gh, gi, gj, gk int32
	var gl, gm, gn, gp, gq, gr, gs, gt, gu, gv, gw, gx, gy, gz, gA, gB int32
	var gC, gD, gE, gF, gG, t, gH, d, ar, gI, gJ, gK, gL, gM, gN, gO int32
	var gP, gQ, gR, gS, c, u, gT, as, b, gU, gV, gW, gX, gY, gZ, v int32
	var at, g0, hJ, g1, w, e, au, av, x, ak, aw, ax, ay, az, g2, g3 int32
	var y, j, aA, g4, z, aB, g5, A, aC, g6, aD, hK, B, aE, aF, C int32
	var f, aG, aH, aI, aJ, al, aK, g, aL, am, aM, aN, aO, aP, h, aQ int32
	var aR, aS, an, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, k, a3, l int32
	var a4, a5, a6, a7, a8, ao, a9, ba, bb, n, bc, bd, o, be, bf, bg int32
	var bh, bi, bj, bk, bl, bm, bn, bo, bp, p, bq, q, br, bs, D, bt int32
	var bu, i, bv, bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI int32
	var bJ, r, bK, bL, bM, bN, bO, ap, bP, bQ, aq, bR, bS, bT, bU, bV int32
	var bW, bX, bY, bZ, b0, b1, b2, g7, g8, E, b3, g9, ha, F, b4, hb int32
	var G, b5, hc, hd, hL, H, b6, b7, he, I, b8, b9, ca, cb, hf, hg int32
	var J, cc, hh, K, cd, hi, L, ce, hj, cf, hM, N, cg, ch, O, ci int32
	var cj, ck, cl, cm, cn, co, cp, cq, cr, cs, ct, cu, cv, cw, cx, cy int32
	var cz, cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO int32
	var cP, cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4 int32
	var c5, c6, c7, c8, c9, da, db, dc, dd, de, df, dg, dh, di, dj, dk int32
	var dl, dm, dn, do, dp, dq, dr, ds, dt, du, dv, dw, dx, dy, dz, dA int32
	var dB, dC, dD, dE, hk, hl, P, dF, hm, hn, Q, dG, ho, R, dH, hp int32
	var hq, hN, hr, S, dI, T, dJ, dK, dL, dM, dN, hs, ht, U, dO, hu int32
	var V, dP, hv, W, dQ, hw, dR, hO, X, dS, Y, dT, dU, dV, dW, dX int32
	var dY, dZ, d0, d1, d2, d3, d4, d5, d6, d7, d8, d9, ea, eb, ec, ed int32
	var ee, ef, eg, eh, ei, ej, ek, el, em, en, eo, ep, eq, er, es, et int32
	var eu, ev, ew, ex, ey, ez, eA, eB, eC, eD, eE, eF, eG, eH, eI, eJ int32
	var eK, eL, eM, eN, eO, eP, eQ, eR, eS, eT, eU, eV, eW, eX, eY, eZ int32
	var e0, e1, e2, e3, e4, e5, e6, e7, e8, e9, fa, fb, fc, fd, fe, ff int32
	var fg, hx, hy, Z, fh, hz, hA, aa, fi, hB, ab, fj, hC, fk, hP, hD int32
	var ac, fl, ad, fm, hE, hF, ae, fn, hG, af, fo, hH, ag, fp, hI, hQ int32
	var fq, fr, ah, fs, ft, fu, ai, fv, fw, fx, fy, fz, fA, fB, fC, fD int32
	var fE, fF, fG, fH, fI, fJ, fK, fL, fM, fN, fO, fP, fQ, fR, fS, fT int32
	var fU, fV, fW, fX, fY, fZ, f0, f1, f2, f3, f4, f5, hR int32
	s = 10824480
	for {
		aj--
		if aj < 0 {
			aj = base.StepsOut(m, aj)
		}
		f6 = *(*int32)(unsafe.Add(a, uint32(l0)+196))
		f7 = *(*int32)(unsafe.Add(a, uint32(l0)+156))
		f8 = *(*int32)(unsafe.Add(a, uint32(l0)+116))
		f9 = *(*int32)(unsafe.Add(a, uint32(l0)+76))
		ga = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		gb = *(*int32)(unsafe.Add(a, uint32(l0)+188))
		gc = *(*int32)(unsafe.Add(a, uint32(l0)+108))
		gd = *(*int32)(unsafe.Add(a, uint32(l0)+68))
		ge = *(*int32)(unsafe.Add(a, uint32(l0)+28))
		gf = *(*int32)(unsafe.Add(a, uint32(l0)+168))
		gg = *(*int32)(unsafe.Add(a, uint32(l0)+128))
		gh = *(*int32)(unsafe.Add(a, uint32(l0)+88))
		gi = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		gj = *(*int32)(unsafe.Add(a, uint32(l0)+176))
		gk = *(*int32)(unsafe.Add(a, uint32(l0)+136))
		gl = *(*int32)(unsafe.Add(a, uint32(l0)+96))
		gm = *(*int32)(unsafe.Add(a, uint32(l0)+56))
		gn = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		gp = *(*int32)(unsafe.Add(a, uint32(l0)+148))
		gq = *(*int32)(unsafe.Add(a, uint32(l0)+164))
		gr = *(*int32)(unsafe.Add(a, uint32(l0)+124))
		gs = *(*int32)(unsafe.Add(a, uint32(l0)+84))
		gt = *(*int32)(unsafe.Add(a, uint32(l0)+44))
		gu = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		gv = *(*int32)(unsafe.Add(a, uint32(l0)+184))
		gw = *(*int32)(unsafe.Add(a, uint32(l0)+144))
		gx = *(*int32)(unsafe.Add(a, uint32(l0)+104))
		gy = *(*int32)(unsafe.Add(a, uint32(l0)+64))
		gz = *(*int32)(unsafe.Add(a, uint32(l0)+24))
		gA = gv ^ (gw ^ (gx ^ (gy ^ gz)))
		gB = *(*int32)(unsafe.Add(a, uint32(l0)+172))
		gC = *(*int32)(unsafe.Add(a, uint32(l0)+132))
		gD = *(*int32)(unsafe.Add(a, uint32(l0)+92))
		gE = *(*int32)(unsafe.Add(a, uint32(l0)+52))
		gF = *(*int32)(unsafe.Add(a, uint32(l0)+12))
		gG = gB ^ (gC ^ (gD ^ (gE ^ gF)))
		t = gA ^ gG
		gH = *(*int32)(unsafe.Add(a, uint32(l0)+100))
		d = 22
		ar = base.I32_rotl(t^gH, d)
		gI = *(*int32)(unsafe.Add(a, uint32(l0)+160))
		gJ = *(*int32)(unsafe.Add(a, uint32(l0)+120))
		gK = *(*int32)(unsafe.Add(a, uint32(l0)+80))
		gL = *(*int32)(unsafe.Add(a, uint32(l0)+40))
		gM = *(*int32)(unsafe.Add(a, uint32(l0)))
		gN = gI ^ (gJ ^ (gK ^ (gL ^ gM)))
		gO = *(*int32)(unsafe.Add(a, uint32(l0)+180))
		gP = *(*int32)(unsafe.Add(a, uint32(l0)+140))
		gQ = *(*int32)(unsafe.Add(a, uint32(l0)+60))
		gR = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		gS = gO ^ (gP ^ (gQ ^ gR ^ gH))
		c = 1
		u = gN ^ base.I32_rotl(gS, c)
		gT = *(*int32)(unsafe.Add(a, uint32(l0)+48))
		as = base.I32_rotl(u^gT, d)
		b = -1
		gU = *(*int32)(unsafe.Add(a, uint32(l0)+192))
		gV = *(*int32)(unsafe.Add(a, uint32(l0)+152))
		gW = *(*int32)(unsafe.Add(a, uint32(l0)+112))
		gX = *(*int32)(unsafe.Add(a, uint32(l0)+72))
		gY = *(*int32)(unsafe.Add(a, uint32(l0)+32))
		gZ = gU ^ (gV ^ (gW ^ (gX ^ gY)))
		v = gZ ^ base.I32_rotl(gG, c)
		at = gM ^ v
		g0 = ar&(as^b) ^ at
		*(*int32)(unsafe.Add(a, uint32(l0))) = g0
		hJ = *(*int32)(unsafe.Add(a, uint32(s)))
		g1 = gq ^ (gr ^ (gs ^ (gu ^ gt)))
		w = gA ^ base.I32_rotl(g1, c)
		e = 7
		au = base.I32_rotl(gU^w, e)
		av = au ^ as&(at^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+192)) = av
		x = gS ^ gZ
		ak = 11
		aw = base.I32_rotl(gp^x, ak)
		ax = aw ^ at&(au^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+148)) = ax
		ay = au&(aw^b) ^ ar
		*(*int32)(unsafe.Add(a, uint32(l0)+100)) = ay
		az = aw&(ar^b) ^ as
		*(*int32)(unsafe.Add(a, uint32(l0)+48)) = az
		g2 = gf ^ (gg ^ (gh ^ (gi ^ gT)))
		g3 = gb ^ (gp ^ (gc ^ (ge ^ gd)))
		y = g2 ^ base.I32_rotl(g3, c)
		j = 21
		aA = base.I32_rotl(gl^y, j)
		g4 = gj ^ (gk ^ (gl ^ (gm ^ gn)))
		z = g1 ^ g4
		aB = base.I32_rotl(gE^z, d)
		g5 = f6 ^ (f7 ^ (f8 ^ (f9 ^ ga)))
		A = g2 ^ g5
		aC = gu ^ A
		g6 = aA&(aB^b) ^ aC
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = g6
		aD = g0 ^ hJ
		*(*int32)(unsafe.Add(a, uint32(l0))) = aD
		hK = *(*int32)(unsafe.Add(a, uint32(s)+4))
		B = g3 ^ gN
		aE = base.I32_rotl(f6^B, e)
		aF = aE ^ aB&(aC^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+196)) = aF
		C = g4 ^ base.I32_rotl(g5, c)
		f = 10
		aG = base.I32_rotl(gw^C, f)
		aH = aG ^ aC&(aE^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+144)) = aH
		aI = aE&(aG^b) ^ aA
		*(*int32)(unsafe.Add(a, uint32(l0)+96)) = aI
		aJ = aG&(aA^b) ^ aB
		*(*int32)(unsafe.Add(a, uint32(l0)+52)) = aJ
		al = 2
		aK = base.I32_rotl(A^gs, al)
		g = 31
		aL = base.I32_rotl(t^gO, g)
		am = 23
		aM = base.I32_rotl(z^gC, am)
		aN = aK ^ aL&(aM^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+180)) = aN
		aO = base.I32_rotl(w^gX, f)
		aP = aO ^ aM&(aK^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+132)) = aP
		h = 14
		aQ = base.I32_rotl(C^gz, h)
		aR = aQ ^ aK&(aO^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+84)) = aR
		aS = base.I32_rotl(v^gK, c)
		an = 30
		aT = base.I32_rotl(y^gj, an)
		aU = base.I32_rotl(u^gg, d)
		aV = aS ^ aT&(aU^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+176)) = aV
		aW = base.I32_rotl(f9^B, f)
		aX = aW ^ aU&(aS^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+128)) = aX
		aY = base.I32_rotl(x^ge, h)
		aZ = aY ^ aS&(aW^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+80)) = aZ
		a0 = aO&(aQ^b) ^ aL
		*(*int32)(unsafe.Add(a, uint32(l0)+72)) = a0
		a1 = aQ&(aL^b) ^ aM
		*(*int32)(unsafe.Add(a, uint32(l0)+24)) = a1
		a2 = base.I32_rotl(z^gF, c)
		k = 13
		a3 = base.I32_rotl(x^gc, k)
		l = 3
		a4 = base.I32_rotl(y^gm, l)
		a5 = a2 ^ a3&(a4^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+160)) = a5
		a6 = aT ^ aW&(aY^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+76)) = a6
		a7 = aY&(aT^b) ^ aU
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = a7
		a8 = u ^ gi
		ao = 12
		a9 = base.I32_rotl(C^gx, ao)
		ba = base.I32_rotl(t^gQ, l)
		bb = a8 ^ a9&(ba^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+164)) = bb
		n = 9
		bc = base.I32_rotl(v^gI, n)
		bd = bc ^ a4&(a2^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+152)) = bd
		o = 4
		be = base.I32_rotl(w^gV, o)
		bf = be ^ a2&(bc^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+108)) = bf
		bg = bc&(be^b) ^ a3
		*(*int32)(unsafe.Add(a, uint32(l0)+56)) = bg
		bh = be&(a3^b) ^ a4
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bh
		bi = g6 ^ hK
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bi
		bj = base.I32_rotl(A^gq, n)
		bk = bj ^ ba&(a8^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+156)) = bk
		bl = base.I32_rotl(f7^B, o)
		bm = bl ^ a8&(bj^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+104)) = bm
		bn = bj&(bl^b) ^ a9
		*(*int32)(unsafe.Add(a, uint32(l0)+60)) = bn
		bo = ba ^ bl&(a9^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bo
		bp = base.I32_rotl(ga^B, h)
		p = 5
		bq = base.I32_rotl(u^gh, p)
		q = 18
		br = base.I32_rotl(v^gL, q)
		bs = bp ^ bq&(br^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+40)) = bs
		D = 8
		bt = base.I32_rotl(t^gP, D)
		bu = bt&(bq^b) ^ br
		*(*int32)(unsafe.Add(a, uint32(l0)+88)) = bu
		i = 28
		bv = base.I32_rotl(C^gv, i)
		bw = bq ^ bv&(bt^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+140)) = bw
		bx = bt ^ bp&(bv^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+184)) = bx
		by = bv ^ br&(bp^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = by
		bz = base.I32_rotl(w^gY, k)
		bA = base.I32_rotl(z^gD, p)
		bB = base.I32_rotl(A^gt, q)
		bC = bz ^ bA&(bB^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+44)) = bC
		bD = base.I32_rotl(y^gk, e)
		bE = bD&(bA^b) ^ bB
		*(*int32)(unsafe.Add(a, uint32(l0)+92)) = bE
		bF = base.I32_rotl(x^gb, i)
		bG = bF&(bD^b) ^ bA
		*(*int32)(unsafe.Add(a, uint32(l0)+136)) = bG
		bH = bz&(bF^b) ^ bD
		*(*int32)(unsafe.Add(a, uint32(l0)+188)) = bH
		bI = bB&(bz^b) ^ bF
		*(*int32)(unsafe.Add(a, uint32(l0)+32)) = bI
		bJ = base.I32_rotl(y^gn, g)
		r = 20
		bK = base.I32_rotl(f8^B, r)
		bL = base.I32_rotl(x^gd, i)
		bM = bJ ^ bK&(bL^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+124)) = bM
		bN = base.I32_rotl(A^gr, j)
		bO = bN&(bK^b) ^ bL
		*(*int32)(unsafe.Add(a, uint32(l0)+168)) = bO
		ap = 27
		bP = base.I32_rotl(C^gy, ap)
		bQ = base.I32_rotl(v^gJ, r)
		aq = 19
		bR = base.I32_rotl(w^gW, aq)
		bS = bP ^ bQ&(bR^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+172)) = bS
		bT = base.I32_rotl(t^gR, g)
		bU = bT ^ bR&(bP^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+120)) = bU
		bV = base.I32_rotl(u^gf, c)
		bW = bV ^ bL&(bJ^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+116)) = bW
		bX = bJ&(bV^b) ^ bN
		*(*int32)(unsafe.Add(a, uint32(l0)+68)) = bX
		bY = bK ^ bV&(bN^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = bY
		bZ = base.I32_rotl(z^gB, c)
		b0 = bZ ^ bP&(bT^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+112)) = b0
		b1 = bT&(bZ^b) ^ bQ
		*(*int32)(unsafe.Add(a, uint32(l0)+64)) = b1
		b2 = bR ^ bZ&(bQ^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+20)) = b2
		g7 = bX ^ (bf ^ (a1 ^ ax) ^ bx)
		g8 = bo ^ (aX ^ aJ) ^ bE ^ bS
		E = g7 ^ g8
		b3 = base.I32_rotl(E^bn, d)
		g9 = bs ^ (a5 ^ (aR ^ aD)) ^ bM
		ha = aV ^ aI ^ bn ^ bG ^ b2
		F = g9 ^ base.I32_rotl(ha, c)
		b4 = base.I32_rotl(F^aP, d)
		hb = bd ^ (a0 ^ av) ^ by ^ bW
		G = hb ^ base.I32_rotl(g8, c)
		b5 = aD ^ G
		hc = b3&(b4^b) ^ b5
		*(*int32)(unsafe.Add(a, uint32(l0))) = hc
		hd = s + D
		hL = *(*int32)(unsafe.Add(a, uint32(hd)))
		H = ha ^ hb
		b6 = base.I32_rotl(bH^H, ak)
		b7 = b6&(b3^b) ^ b4
		*(*int32)(unsafe.Add(a, uint32(l0)+132)) = b7
		he = bb ^ (bi ^ aZ) ^ bC ^ bU
		I = g7 ^ base.I32_rotl(he, c)
		b8 = base.I32_rotl(bW^I, e)
		b9 = b5&(b8^b) ^ b6
		*(*int32)(unsafe.Add(a, uint32(l0)+188)) = b9
		ca = b8&(b6^b) ^ b3
		*(*int32)(unsafe.Add(a, uint32(l0)+60)) = ca
		cb = b8 ^ b4&(b5^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+116)) = cb
		hf = bu ^ (bh ^ (az ^ aP)) ^ bO
		hg = bm ^ (a7 ^ aH) ^ bH ^ b1
		J = hf ^ base.I32_rotl(hg, c)
		cc = base.I32_rotl(bg^J, j)
		hh = bw ^ (bg ^ (aN ^ ay)) ^ bY
		K = he ^ hh
		cd = base.I32_rotl(aX^K, d)
		hi = bk ^ (a6 ^ aF) ^ bI ^ b0
		L = hf ^ hi
		ce = bi ^ L
		hj = cc&(cd^b) ^ ce
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = hj
		cf = hc ^ hL
		*(*int32)(unsafe.Add(a, uint32(l0))) = cf
		hM = *(*int32)(unsafe.Add(a, uint32(hd)+4))
		N = hh ^ base.I32_rotl(hi, c)
		cg = base.I32_rotl(bx^N, f)
		ch = cg&(cc^b) ^ cd
		*(*int32)(unsafe.Add(a, uint32(l0)+128)) = ch
		O = hg ^ g9
		ci = base.I32_rotl(b0^O, e)
		cj = cg ^ ce&(ci^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+184)) = cj
		ck = ci&(cg^b) ^ cc
		*(*int32)(unsafe.Add(a, uint32(l0)+56)) = ck
		cl = base.I32_rotl(N^ax, h)
		cm = base.I32_rotl(L^bb, al)
		cn = base.I32_rotl(I^a0, f)
		co = cl ^ cm&(cn^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+164)) = co
		cp = ci ^ cd&(ce^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+112)) = cp
		cq = base.I32_rotl(K^bE, am)
		cr = cn ^ cq&(cm^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+92)) = cr
		cs = base.I32_rotl(E^b2, g)
		ct = cl&(cs^b) ^ cq
		*(*int32)(unsafe.Add(a, uint32(l0)+148)) = ct
		cu = cs&(cq^b) ^ cm
		*(*int32)(unsafe.Add(a, uint32(l0)+20)) = cu
		cv = base.I32_rotl(H^aH, h)
		cw = base.I32_rotl(G^a5, c)
		cx = base.I32_rotl(O^a6, f)
		cy = cv ^ cw&(cx^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+160)) = cy
		cz = cn&(cl^b) ^ cs
		*(*int32)(unsafe.Add(a, uint32(l0)+72)) = cz
		cA = base.I32_rotl(F^bu, d)
		cB = cx ^ cA&(cw^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+88)) = cB
		cC = base.I32_rotl(J^bY, an)
		cD = cv&(cC^b) ^ cA
		*(*int32)(unsafe.Add(a, uint32(l0)+144)) = cD
		cE = cC&(cA^b) ^ cw
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = cE
		cF = base.I32_rotl(K^aJ, c)
		cG = base.I32_rotl(H^bm, k)
		cH = base.I32_rotl(J^aN, l)
		cI = cF ^ cG&(cH^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+124)) = cI
		cJ = cC ^ cx&(cv^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+76)) = cJ
		cK = base.I32_rotl(bM^G, n)
		cL = base.I32_rotl(by^I, o)
		cM = cK&(cL^b) ^ cG
		*(*int32)(unsafe.Add(a, uint32(l0)+180)) = cM
		cN = cL&(cG^b) ^ cH
		*(*int32)(unsafe.Add(a, uint32(l0)+52)) = cN
		cO = cL ^ cF&(cK^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+104)) = cO
		cP = hj ^ hM
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = cP
		cQ = F ^ az
		cR = base.I32_rotl(N^bf, ao)
		cS = base.I32_rotl(E^aV, l)
		cT = cQ ^ cR&(cS^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+120)) = cT
		cU = cH&(cF^b) ^ cK
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = cU
		cV = base.I32_rotl(bI^O, o)
		cW = cS ^ cV&(cR^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+48)) = cW
		cX = base.I32_rotl(L^bU, n)
		cY = cR ^ cX&(cV^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+176)) = cY
		cZ = cV ^ cQ&(cX^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+108)) = cZ
		c0 = base.I32_rotl(O^aF, h)
		c1 = base.I32_rotl(F^bh, p)
		c2 = base.I32_rotl(G^aR, q)
		c3 = c0 ^ c1&(c2^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+84)) = c3
		c4 = cS&(cQ^b) ^ cX
		*(*int32)(unsafe.Add(a, uint32(l0)+32)) = c4
		c5 = base.I32_rotl(bG^E, D)
		c6 = c5&(c1^b) ^ c2
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c6
		c7 = base.I32_rotl(N^bX, i)
		c8 = c1 ^ c7&(c5^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+136)) = c8
		c9 = c5 ^ c0&(c7^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+68)) = c9
		da = c7 ^ c2&(c0^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+196)) = da
		db = base.I32_rotl(K^bo, p)
		dc = base.I32_rotl(H^b1, i)
		dd = base.I32_rotl(J^bw, e)
		de = db ^ dc&(dd^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+140)) = de
		df = base.I32_rotl(I^av, k)
		dg = base.I32_rotl(L^aZ, q)
		dh = df ^ db&(dg^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+80)) = dh
		di = dd&(db^b) ^ dg
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = di
		dj = df&(dc^b) ^ dd
		*(*int32)(unsafe.Add(a, uint32(l0)+64)) = dj
		dk = dg&(df^b) ^ dc
		*(*int32)(unsafe.Add(a, uint32(l0)+192)) = dk
		dl = base.I32_rotl(J^ay, g)
		dm = base.I32_rotl(O^bk, r)
		dn = base.I32_rotl(H^a7, i)
		do = dl ^ dm&(dn^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+44)) = do
		dp = base.I32_rotl(L^bC, j)
		dq = dp&(dm^b) ^ dn
		*(*int32)(unsafe.Add(a, uint32(l0)+168)) = dq
		dr = base.I32_rotl(F^bO, c)
		ds = dm ^ dr&(dp^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+100)) = ds
		dt = dn&(dl^b) ^ dr
		*(*int32)(unsafe.Add(a, uint32(l0)+156)) = dt
		du = dl&(dr^b) ^ dp
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = du
		dv = base.I32_rotl(N^a1, ap)
		dw = base.I32_rotl(G^bs, r)
		dx = base.I32_rotl(I^bd, aq)
		dy = dv ^ dw&(dx^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+172)) = dy
		dz = base.I32_rotl(E^aI, g)
		dA = dz ^ dx&(dv^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+40)) = dA
		dB = base.I32_rotl(K^bS, c)
		dC = dx ^ dB&(dw^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+96)) = dC
		dD = dv&(dz^b) ^ dB
		*(*int32)(unsafe.Add(a, uint32(l0)+152)) = dD
		dE = dz&(dB^b) ^ dw
		*(*int32)(unsafe.Add(a, uint32(l0)+24)) = dE
		hk = du ^ (cO ^ (ct ^ b9) ^ c9)
		hl = cW ^ (cB ^ ch) ^ di ^ dy
		P = hk ^ hl
		dF = base.I32_rotl(P^cY, d)
		hm = c3 ^ (cI ^ (co ^ cf)) ^ do
		hn = cE ^ ck ^ cY ^ de ^ dC
		Q = hm ^ base.I32_rotl(hn, c)
		dG = base.I32_rotl(Q^cr, d)
		ho = cU ^ (cz ^ cb) ^ da ^ dt
		R = ho ^ base.I32_rotl(hl, c)
		dH = cf ^ R
		hp = dF&(dG^b) ^ dH
		*(*int32)(unsafe.Add(a, uint32(l0))) = hp
		hq = s + 16
		hN = *(*int32)(unsafe.Add(a, uint32(hq)))
		hr = cT ^ (cP ^ cy) ^ dh ^ dA
		S = hk ^ base.I32_rotl(hr, c)
		dI = base.I32_rotl(dt^S, e)
		T = hn ^ ho
		dJ = base.I32_rotl(dj^T, ak)
		dK = dI&(dJ^b) ^ dF
		*(*int32)(unsafe.Add(a, uint32(l0)+176)) = dK
		dL = dJ&(dF^b) ^ dG
		*(*int32)(unsafe.Add(a, uint32(l0)+92)) = dL
		dM = dI ^ dG&(dH^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+156)) = dM
		dN = dH&(dI^b) ^ dJ
		*(*int32)(unsafe.Add(a, uint32(l0)+64)) = dN
		hs = c6 ^ (cN ^ (b7 ^ cr)) ^ dq
		ht = cZ ^ (cD ^ cj) ^ dj ^ dE
		U = hs ^ base.I32_rotl(ht, c)
		dO = base.I32_rotl(cM^U, j)
		hu = c8 ^ (cM ^ (cu ^ ca)) ^ ds
		V = hr ^ hu
		dP = base.I32_rotl(cB^V, d)
		hv = c4 ^ (cJ ^ cp) ^ dk ^ dD
		W = hs ^ hv
		dQ = cP ^ W
		hw = dO&(dP^b) ^ dQ
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = hw
		dR = hp ^ hN
		*(*int32)(unsafe.Add(a, uint32(l0))) = dR
		hO = *(*int32)(unsafe.Add(a, uint32(hq)+4))
		X = ht ^ hm
		dS = base.I32_rotl(dD^X, e)
		Y = hu ^ base.I32_rotl(hv, c)
		dT = base.I32_rotl(c9^Y, f)
		dU = dS&(dT^b) ^ dO
		*(*int32)(unsafe.Add(a, uint32(l0)+180)) = dU
		dV = dT&(dO^b) ^ dP
		*(*int32)(unsafe.Add(a, uint32(l0)+88)) = dV
		dW = dS ^ dP&(dQ^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+152)) = dW
		dX = dT ^ dQ&(dS^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+68)) = dX
		dY = base.I32_rotl(Y^b9, h)
		dZ = base.I32_rotl(W^cT, al)
		d0 = base.I32_rotl(S^cz, f)
		d1 = dY ^ dZ&(d0^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+120)) = d1
		d2 = base.I32_rotl(di^V, am)
		d3 = base.I32_rotl(P^dC, g)
		d4 = d2 ^ dY&(d3^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+188)) = d4
		d5 = d3&(d2^b) ^ dZ
		*(*int32)(unsafe.Add(a, uint32(l0)+96)) = d5
		d6 = d0 ^ d2&(dZ^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d6
		d7 = base.I32_rotl(T^cj, h)
		d8 = base.I32_rotl(R^cI, c)
		d9 = base.I32_rotl(X^cJ, f)
		ea = d7 ^ d8&(d9^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+124)) = ea
		eb = d0&(dY^b) ^ d3
		*(*int32)(unsafe.Add(a, uint32(l0)+72)) = eb
		ec = base.I32_rotl(Q^c6, d)
		ed = base.I32_rotl(U^ds, an)
		ee = ec ^ d7&(ed^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+184)) = ee
		ef = ed&(ec^b) ^ d8
		*(*int32)(unsafe.Add(a, uint32(l0)+100)) = ef
		eg = d9 ^ ec&(d8^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = eg
		eh = ed ^ d9&(d7^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+76)) = eh
		ei = base.I32_rotl(U^cu, l)
		ej = base.I32_rotl(da^S, o)
		ek = base.I32_rotl(T^cZ, k)
		el = ei ^ ej&(ek^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+128)) = el
		em = base.I32_rotl(V^ch, c)
		en = em ^ ek&(ei^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+44)) = en
		eo = base.I32_rotl(R^do, n)
		ep = eo ^ ei&(em^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+196)) = ep
		eq = ej ^ em&(eo^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+108)) = eq
		er = eo&(ej^b) ^ ek
		*(*int32)(unsafe.Add(a, uint32(l0)+20)) = er
		es = hw ^ hO
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = es
		et = base.I32_rotl(P^cE, l)
		eu = base.I32_rotl(dk^X, o)
		ev = base.I32_rotl(Y^cO, ao)
		ew = et ^ eu&(ev^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+132)) = ew
		ex = Q ^ b7
		ey = ex ^ ev&(et^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+40)) = ey
		ez = base.I32_rotl(W^dA, n)
		eA = ev ^ ez&(eu^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = eA
		eB = eu ^ ex&(ez^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+104)) = eB
		eC = et&(ex^b) ^ ez
		*(*int32)(unsafe.Add(a, uint32(l0)+192)) = eC
		eD = base.I32_rotl(X^cp, h)
		eE = base.I32_rotl(Q^cN, p)
		eF = base.I32_rotl(R^co, q)
		eG = eD ^ eE&(eF^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+164)) = eG
		eH = base.I32_rotl(Y^du, i)
		eI = base.I32_rotl(de^P, D)
		eJ = eH&(eI^b) ^ eE
		*(*int32)(unsafe.Add(a, uint32(l0)+140)) = eJ
		eK = eI&(eE^b) ^ eF
		*(*int32)(unsafe.Add(a, uint32(l0)+52)) = eK
		eL = eI ^ eD&(eH^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = eL
		eM = eH ^ eF&(eD^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+112)) = eM
		eN = base.I32_rotl(S^cb, k)
		eO = base.I32_rotl(V^cW, p)
		eP = base.I32_rotl(W^cy, q)
		eQ = eN ^ eO&(eP^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+160)) = eQ
		eR = base.I32_rotl(U^c8, e)
		eS = eR&(eO^b) ^ eP
		*(*int32)(unsafe.Add(a, uint32(l0)+48)) = eS
		eT = base.I32_rotl(T^dE, i)
		eU = eO ^ eT&(eR^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+136)) = eU
		eV = eN&(eT^b) ^ eR
		*(*int32)(unsafe.Add(a, uint32(l0)+24)) = eV
		eW = eP&(eN^b) ^ eT
		*(*int32)(unsafe.Add(a, uint32(l0)+116)) = eW
		eX = base.I32_rotl(U^ca, g)
		eY = base.I32_rotl(X^c4, r)
		eZ = base.I32_rotl(T^cD, i)
		e0 = eX ^ eY&(eZ^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+80)) = e0
		e1 = base.I32_rotl(W^dh, j)
		e2 = e1&(eY^b) ^ eZ
		*(*int32)(unsafe.Add(a, uint32(l0)+168)) = e2
		e3 = base.I32_rotl(Q^dq, c)
		e4 = eY ^ e3&(e1^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+60)) = e4
		e5 = eX&(e3^b) ^ e1
		*(*int32)(unsafe.Add(a, uint32(l0)+144)) = e5
		e6 = base.I32_rotl(Y^ct, ap)
		e7 = base.I32_rotl(R^c3, r)
		e8 = base.I32_rotl(S^cU, aq)
		e9 = e6 ^ e7&(e8^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+172)) = e9
		fa = base.I32_rotl(P^ck, g)
		fb = fa ^ e8&(e6^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+84)) = fb
		fc = eZ&(eX^b) ^ e3
		*(*int32)(unsafe.Add(a, uint32(l0)+32)) = fc
		fd = base.I32_rotl(V^dy, c)
		fe = fa&(fd^b) ^ e7
		*(*int32)(unsafe.Add(a, uint32(l0)+148)) = fe
		ff = e8 ^ fd&(e7^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+56)) = ff
		fg = e6&(fa^b) ^ fd
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = fg
		hx = e5 ^ (eq ^ (d4 ^ dN) ^ eL)
		hy = ew ^ (eg ^ dV) ^ eS ^ e9
		Z = hx ^ hy
		fh = base.I32_rotl(Z^eA, d)
		hz = eG ^ (en ^ (d1 ^ dR)) ^ e0
		hA = ef ^ dU ^ eA ^ eU ^ ff
		aa = hz ^ base.I32_rotl(hA, c)
		fi = base.I32_rotl(aa^d6, d)
		hB = ep ^ (eb ^ dM) ^ eM ^ fc
		ab = hB ^ base.I32_rotl(hy, c)
		fj = dR ^ ab
		hC = fh&(fi^b) ^ fj
		*(*int32)(unsafe.Add(a, uint32(l0))) = hC
		fk = s + 24
		hP = *(*int32)(unsafe.Add(a, uint32(fk)))
		hD = ey ^ (ea ^ es) ^ eQ ^ fb
		ac = hx ^ base.I32_rotl(hD, c)
		fl = base.I32_rotl(fc^ac, e)
		*(*int32)(unsafe.Add(a, uint32(l0)+32)) = fl ^ fi&(fj^b)
		ad = hA ^ hB
		fm = base.I32_rotl(eV^ad, ak)
		*(*int32)(unsafe.Add(a, uint32(l0)+24)) = fm ^ fj&(fl^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = fl&(fm^b) ^ fh
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = fm&(fh^b) ^ fi
		hE = eK ^ (el ^ (dL ^ d6)) ^ e2
		hF = eB ^ (ee ^ dX) ^ eV ^ fe
		ae = hE ^ base.I32_rotl(hF, c)
		fn = base.I32_rotl(er^ae, j)
		hG = eJ ^ (er ^ (d5 ^ dK)) ^ e4
		af = hD ^ hG
		fo = base.I32_rotl(eg^af, d)
		hH = eC ^ (eh ^ dW) ^ eW ^ fg
		ag = hE ^ hH
		fp = es ^ ag
		hI = fn&(fo^b) ^ fp
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = hI
		*(*int32)(unsafe.Add(a, uint32(l0))) = hC ^ hP
		hQ = *(*int32)(unsafe.Add(a, uint32(fk)+4))
		fq = base.I32_rotl(ff^Z, g)
		fr = base.I32_rotl(ac^eb, f)
		ah = hG ^ base.I32_rotl(hH, c)
		fs = base.I32_rotl(dN^ah, h)
		*(*int32)(unsafe.Add(a, uint32(l0)+72)) = fq ^ fr&(fs^b)
		ft = base.I32_rotl(af^eS, am)
		*(*int32)(unsafe.Add(a, uint32(l0)+64)) = ft ^ fs&(fq^b)
		fu = base.I32_rotl(ey^ag, al)
		*(*int32)(unsafe.Add(a, uint32(l0)+56)) = fu ^ fq&(ft^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+48)) = fr ^ ft&(fu^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+40)) = fu&(fr^b) ^ fs
		ai = hF ^ hz
		fv = base.I32_rotl(fg^ai, e)
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = fv ^ fo&(fp^b)
		fw = base.I32_rotl(eL^ah, f)
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = fw ^ fp&(fv^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+20)) = fv&(fw^b) ^ fn
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = fw&(fn^b) ^ fo
		fx = base.I32_rotl(ab^e0, n)
		fy = base.I32_rotl(ae^d5, l)
		fz = base.I32_rotl(af^dV, c)
		*(*int32)(unsafe.Add(a, uint32(l0)+112)) = fx ^ fy&(fz^b)
		fA = base.I32_rotl(eM^ac, o)
		*(*int32)(unsafe.Add(a, uint32(l0)+104)) = fA ^ fz&(fx^b)
		fB = base.I32_rotl(ad^eB, k)
		*(*int32)(unsafe.Add(a, uint32(l0)+96)) = fB ^ fx&(fA^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+88)) = fA&(fB^b) ^ fy
		*(*int32)(unsafe.Add(a, uint32(l0)+80)) = fB&(fy^b) ^ fz
		fC = base.I32_rotl(ae^e4, an)
		fD = base.I32_rotl(ai^eh, f)
		fE = base.I32_rotl(ad^dX, h)
		*(*int32)(unsafe.Add(a, uint32(l0)+76)) = fC ^ fD&(fE^b)
		fF = base.I32_rotl(aa^eK, d)
		*(*int32)(unsafe.Add(a, uint32(l0)+68)) = fF ^ fE&(fC^b)
		fG = base.I32_rotl(ab^en, c)
		*(*int32)(unsafe.Add(a, uint32(l0)+60)) = fG ^ fC&(fF^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+52)) = fD ^ fF&(fG^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+44)) = fG&(fD^b) ^ fE
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = hQ ^ hI
		fH = base.I32_rotl(ah^e5, i)
		fI = base.I32_rotl(ab^d1, q)
		fJ = base.I32_rotl(ai^dW, h)
		*(*int32)(unsafe.Add(a, uint32(l0)+152)) = fH ^ fI&(fJ^b)
		fK = base.I32_rotl(eU^Z, D)
		*(*int32)(unsafe.Add(a, uint32(l0)+144)) = fK ^ fJ&(fH^b)
		fL = base.I32_rotl(aa^el, p)
		*(*int32)(unsafe.Add(a, uint32(l0)+136)) = fL ^ fH&(fK^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+128)) = fK&(fL^b) ^ fI
		*(*int32)(unsafe.Add(a, uint32(l0)+120)) = fJ ^ fL&(fI^b)
		fM = base.I32_rotl(ag^fb, n)
		fN = base.I32_rotl(Z^ef, l)
		fO = aa ^ dL
		*(*int32)(unsafe.Add(a, uint32(l0)+116)) = fM ^ fN&(fO^b)
		fP = base.I32_rotl(eW^ai, o)
		*(*int32)(unsafe.Add(a, uint32(l0)+108)) = fP ^ fO&(fM^b)
		fQ = base.I32_rotl(ah^eq, ao)
		*(*int32)(unsafe.Add(a, uint32(l0)+100)) = fQ ^ fM&(fP^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+92)) = fN ^ fP&(fQ^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+84)) = fQ&(fN^b) ^ fO
		fR = base.I32_rotl(ac^dM, k)
		fS = base.I32_rotl(af^ew, p)
		fT = base.I32_rotl(ag^ea, q)
		*(*int32)(unsafe.Add(a, uint32(l0)+124)) = fR ^ fS&(fT^b)
		fU = base.I32_rotl(ae^eJ, e)
		*(*int32)(unsafe.Add(a, uint32(l0)+132)) = fU&(fS^b) ^ fT
		fV = base.I32_rotl(ad^fe, i)
		*(*int32)(unsafe.Add(a, uint32(l0)+140)) = fS ^ fV&(fU^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+148)) = fR&(fV^b) ^ fU
		*(*int32)(unsafe.Add(a, uint32(l0)+156)) = fT&(fR^b) ^ fV
		fW = base.I32_rotl(ae^dK, g)
		fX = base.I32_rotl(ai^eC, r)
		fY = base.I32_rotl(ad^ee, i)
		*(*int32)(unsafe.Add(a, uint32(l0)+160)) = fW ^ fX&(fY^b)
		fZ = base.I32_rotl(ag^eQ, j)
		*(*int32)(unsafe.Add(a, uint32(l0)+168)) = fZ&(fX^b) ^ fY
		f0 = base.I32_rotl(aa^e2, c)
		*(*int32)(unsafe.Add(a, uint32(l0)+176)) = fX ^ f0&(fZ^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+184)) = fW&(f0^b) ^ fZ
		*(*int32)(unsafe.Add(a, uint32(l0)+192)) = fY&(fW^b) ^ f0
		f1 = base.I32_rotl(af^e9, c)
		f2 = base.I32_rotl(ah^d4, ap)
		f3 = base.I32_rotl(Z^dU, g)
		*(*int32)(unsafe.Add(a, uint32(l0)+196)) = f1 ^ f2&(f3^b)
		f4 = base.I32_rotl(ab^eG, r)
		*(*int32)(unsafe.Add(a, uint32(l0)+188)) = f4 ^ f3&(f1^b)
		f5 = base.I32_rotl(ac^ep, aq)
		*(*int32)(unsafe.Add(a, uint32(l0)+180)) = f5 ^ f1&(f4^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+172)) = f4&(f5^b) ^ f2
		*(*int32)(unsafe.Add(a, uint32(l0)+164)) = f5&(f2^b) ^ f3
		hR = *(*int32)(unsafe.Add(a, uint32(fk)+8))
		if hR != 255 {
			s = s + 32
			continue
		}
		break
		break
	}
	m.StepsLeft = aj
	return
}
func Fn8485(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var L, ak, h, c, d, q, e, j, r, al, am, s, N, f, O, t int32
	var P, u, Q, i, R, g, S, v, T, k, U, w, V, x, y, W int32
	var z, X, l, Y, A, Z, B, an, C, D, n, aa, E, F, G, H int32
	var ab, ac, I, ad, o, ae, J, af, K, ao, p, ag, ah, ai, aj, ap int32
	var aq int32
	L = *(*int32)(unsafe.Add(a, uint32(l0)))
	ak = *(*int32)(unsafe.Add(a, uint32(l1)))
	h = L + ak
	c = l2
	d = L
a:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if base.B2i32(uint32(h) <= uint32(d))|base.B2i32(uint32(l2+l3<<2-4) <= uint32(c)) == 0 {
		goto n
	}
	P = c
	u = d
o:
	*(*int32)(unsafe.Add(a, uint32(l1))) = h - u
	*(*int32)(unsafe.Add(a, uint32(l0))) = u
	m.StepsLeft = b
	return (P - l2) >> 2
b:
	c = c + 4
	d = Q
	goto a
e:
	c = c + 4
	d = q
	goto a
p:
	*(*int32)(unsafe.Add(a, uint32(c))) = -1
	goto e
f:
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	goto e
q:
	Q = d + 2
	i = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if uint32((i-127)&255) <= 161 {
		goto r
	}
	switch O - 2 {
	case 0:
		goto s
	case 1:
		goto t
	default:
	}
	ag = f*94 + i - 3102
	if uint32(ag) <= 7840 {
		goto u
	}
g:
	ai = -1
v:
	*(*int32)(unsafe.Add(a, uint32(c))) = ai
	goto b
n:
	q = d + 1
	e = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	if e < 0 {
		goto p
	}
	if e == 27 {
		goto w
	}
	f = e & 255
	if base.B2i32(e == 127)|base.B2i32(uint32(e) < 33) != 0 {
		goto f
	}
	O = *(*int32)(unsafe.Add(a, uint32(l4)))
	if O == 0 {
		goto f
	}
	if q != h {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = -1
	t = c + 4
h:
	P = t
	u = h
	goto o
w:
	if h-q <= 1 {
		goto x
	}
	j = d + 3
	r = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	switch al - 36 {
	case 0:
		goto y
	default:
	case 4:
		goto z
	}
	N = d + 2
A:
	*(*int32)(unsafe.Add(a, uint32(c))) = -1
	c = c + 4
	d = N
	goto a
x:
	*(*int32)(unsafe.Add(a, uint32(c))) = -1
	t = c + 4
	goto h
B:
	*(*int32)(unsafe.Add(a, uint32(c))) = -1
	t = c + 4
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(c))) = -1
	c = c + 4
	d = j
	goto a
z:
	if r != 66 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 0
	d = j
	goto a
y:
	if r != 40 {
		goto C
	}
	if j == h {
		goto B
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	s = d + 4
	switch am - 80 {
	case 0:
		goto D
	case 1:
		goto E
	default:
		N = s
		goto A
	}
C:
	if r != 66 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	d = j
	goto a
D:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 3
	d = s
	goto a
E:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 2
	d = s
	goto a
r:
	*(*int32)(unsafe.Add(a, uint32(c))) = -1
	goto b
F:
	aj = x << 2
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(aj)+uint32(_consts[94]))))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ap
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(aj)+uint32(_consts[95]))))
	*(*int32)(unsafe.Add(a, uint32(c))) = aq
	c = c + 8
	d = Q
	goto a
t:
	D = f - 33
	if base.B2i32(f&124 == 44)|base.B2i32(109 < uint32(e))|base.B2i32(D == 7)|base.B2i32(D != 1)&base.B2i32(uint32(e) < 38) == 0 {
		p = -1
		goto c
	}
	n = -52
	aa = e
	E = -5701 - (i + f*94)
	F = f*188 + i<<1 + 11256186
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if n == 0 {
		H = aa
		goto j
	}
	G = int32(*(*uint16)(unsafe.Add(a, uint32(n)+uint32(_consts[96]))))
	if D == G {
		H = G
		goto j
	}
	n = n + 2
	aa = G
	E = E - 94
	F = F + 188
	goto G
s:
	R = 8
	g = f<<(uint(R)%32) | i
	S = 0
	if base.B2i32(base.B2i32(uint32(g-9335) < 5)|base.B2i32(uint32(g-9591) < uint32(R))|(base.B2i32(g == 9848)|base.B2i32(g == 11076))|base.B2i32(g&32632 == 11080) == S)&base.B2i32(1 < uint32(g-11109)) == S {
		goto H
	}
I:
	y = f*94 + i - 3135
	W = int32(*(*uint16)(unsafe.Add(a, uint32(y<<1)+uint32(_consts[97]))))
	if W != 0 {
		C = W
		goto d
	}
	z = 303
	X = 0
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = X
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if z <= l {
		goto L
	}
	Y = l + (z - 1)
	A = int32(uint32(Y) >> 1)
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(Y&-2)+uint32(_consts[98]))))
	if y < Z {
		goto M
	}
	if uint32(y) <= uint32(Z) {
		B = A
		goto k
	}
	l = A + 1
	goto K
H:
	v = 25
	T = 0
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = T
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if v <= k {
		goto P
	}
	U = k + (v - 1)
	w = int32(uint32(U) >> 1)
	V = int32(*(*uint16)(unsafe.Add(a, uint32(U&-2)+uint32(_consts[99]))))
	if g < V {
		goto Q
	}
	if uint32(g) <= uint32(V) {
		x = w
		goto l
	}
	k = w + 1
	goto O
R:
	if 0 <= x {
		goto F
	}
	goto I
l:
	goto R
P:
	x = -1
	goto l
Q:
	v = w
	T = k
	goto N
d:
	*(*int32)(unsafe.Add(a, uint32(c))) = C
	goto b
S:
	if B < 0 {
		goto T
	}
	an = int32(*(*uint16)(unsafe.Add(a, uint32(B<<1)+uint32(_consts[100]))))
	C = an | 131072
	goto d
k:
	goto S
L:
	B = -1
	goto k
M:
	z = A
	X = l
	goto J
T:
	C = -1
	goto d
c:
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	goto b
U:
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(F+H*-188))))
	if ab != 0 {
		p = ab
		goto c
	}
	ac = H*-94 - E
	I = 303
	ad = 0
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = ad
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if I <= o {
		goto X
	}
	ae = o + (I - 1)
	J = int32(uint32(ae) >> 1)
	af = int32(*(*uint16)(unsafe.Add(a, uint32(ae&-2)+uint32(_consts[98]))))
	if ac < af {
		goto Y
	}
	if uint32(ac) <= uint32(af) {
		K = J
		goto m
	}
	o = J + 1
	goto W
j:
	goto U
Z:
	if K < 0 {
		p = -1
		goto c
	}
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(K<<1)+uint32(_consts[100]))))
	p = ao | 131072
	goto c
m:
	goto Z
X:
	K = -1
	goto m
Y:
	I = J
	ad = o
	goto V
u:
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(ag<<1)+uint32(_consts[101]))))
	if ah != 0 {
		ai = ah
		goto v
	}
	goto g
	goto g
}
