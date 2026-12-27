//go:build !arm64 && !amd64

package p20

import (
	base "github.com/syumai/go-php/internal/internal/wasm2go/base"
	_ "github.com/syumai/go-php/internal/internal/wasm2go/p14"
	"unsafe"
)

func Fn492(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	gw = Fn4510(m)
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
	f = Fn4510(m)
	a = m.M
	b = m.StepsLeft
	hT = m.ExcPending
	if hT != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4521(m, f)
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
	ib = 13432292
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
	iv = Fn4564(m, ae, iu)
	a = m.M
	b = m.StepsLeft
	iw = m.ExcPending
	if iw != 0 {
		goto a
	}
	ix = *(*int32)(unsafe.Add(a, _consts[4]))
	iy = *(*int32)(unsafe.Add(a, uint32(ix)+4))
	m.StepsLeft = b - 1
	iz = Fn4564(m, ae, iy)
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
	i4 = Fn4557(m, i3, c)
	a = m.M
	b = m.StepsLeft
	i5 = m.ExcPending
	if i5 != 0 {
		goto a
	}
b:
	m.StepsLeft = b - 1
	d = Fn4510(m)
	a = m.M
	b = m.StepsLeft
	i6 = m.ExcPending
	if i6 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4521(m, d)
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
	jd = 13432292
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
	fH = 10621884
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
	mu = Fn246(m, mt, 8527994, 18, mr)
	a = m.M
	b = m.StepsLeft
	ax = *(*int32)(unsafe.Add(a, uint32(c)))
	mv = *(*int32)(unsafe.Add(a, uint32(ax)))
	if uint32(mv) < 2 {
		goto C
	}
	m.StepsLeft = b - 1
	mw = Fn4538(m, ax)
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
	mZ = Fn4559(m, mY, c)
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
	gy = 13435396
	*(*int64)(unsafe.Add(a, _consts[1])) = -4294967296
	b8 = *(*int32)(unsafe.Add(a, _consts[1]))
	if b8 != 0 {
		goto aR
	}
	b9 = 13434448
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
	h = Fn4510(m)
	a = m.M
	b = m.StepsLeft
	gI = m.ExcPending
	if gI != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4521(m, h)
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
	gO = 13432292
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
	hg = Fn4557(m, hf, c)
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
	cc = 13434448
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
	Fn4570(m, d)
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
	Fn4652(m, c)
	a = m.M
	b = m.StepsLeft
	m6 = m.ExcPending
	if m6 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 10621884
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
	C = Fn4510(m)
	a = m.M
	b = m.StepsLeft
	iB = m.ExcPending
	if iB != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4521(m, C)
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
	iH = Fn4557(m, C, aJ)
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
	iN = Fn4557(m, C, aK)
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
	iT = Fn4557(m, C, aL)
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
	jA = 13432292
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
	Fn4570(m, d)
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
	eV = Fn4510(m)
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
	kn = Fn4557(m, eV, c)
	a = m.M
	b = m.StepsLeft
	ko = m.ExcPending
	if ko != 0 {
		goto a
	}
	kp = 13432292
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
	lA = Fn17657(m, a0+16, au+16, fN)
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
	bR = Fn246(m, lE, 8527994, 18, at)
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
	g = Fn4514(m, u)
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
	k5 = Fn4518(m, g, fx, fx)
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
	bI = Fn246(m, ld, 8527994, 18, as)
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
	Fn4936(m, g)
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
	lk = Fn719(m, fD, lj)
	a = m.M
	b = m.StepsLeft
	ll = m.ExcPending
	if ll != 0 {
		goto a
	}
	lm = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	Fn238(m, lm, c+32)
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
	Fn4652(m, fD)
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
	lM = Fn719(m, fS, lL)
	a = m.M
	b = m.StepsLeft
	lN = m.ExcPending
	if lN != 0 {
		goto a
	}
	lO = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	Fn238(m, lO, c+32)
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
	Fn4652(m, fS)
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
	mg = Fn719(m, gb, mf)
	a = m.M
	b = m.StepsLeft
	mh = m.ExcPending
	if mh != 0 {
		goto a
	}
	mi = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	Fn238(m, mi, c+32)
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
	Fn4652(m, gb)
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
	f3 = Fn246(m, l5, 8527994, 18, f2)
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
	mO = Fn4546(m, mN, gi, ay)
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
	mE = Fn719(m, gj, mD)
	a = m.M
	b = m.StepsLeft
	mF = m.ExcPending
	if mF != 0 {
		goto a
	}
	mG = *(*int32)(unsafe.Add(a, uint32(c)+32))
	m.StepsLeft = b - 1
	Fn238(m, mG, ay)
	a = m.M
	b = m.StepsLeft
	mH = m.ExcPending
	if mH != 0 {
		goto a
	}
	mI = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	mJ = Fn4546(m, mI, gi, gj)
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
func Fn1912(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, gM, c, i, gN, ag, cZ, ah, gO, ai, gP, gQ, c0, gR, c1, c2 int32
	var c3, c4, gS, gT, gU, aj, c5, ak, gV, al, gW, gX, c6, gY, c7, c8 int32
	var c9, gZ, am, da, an, g0, ao, g1, g2, db, g3, dc, dd, de, g4, z int32
	var g5, A, ap, df, dg, g6, B, dh, g7, aq, ar, di, as, g8, at, g9 int32
	var ha, dj, hb, dk, dl, dm, hc, au, dn, av, hd, aw, he, hf, do, hg int32
	var dp, dq, dr, hh, hi, ds, dt, C, ax, du, dv, hj, ay, hk, hl, D int32
	var dw, az, dx, dy, hm, aA, E, aB, dz, aC, hn, aD, ho, hp, dA, hq int32
	var dB, dC, dD, hr, hs, ht, hu, p, hv, hw, q, hx, aE, hy, aF, hz int32
	var aG, hA, hB, hC, aH, dE, hD, hE, F, aI, dF, aJ, hF, aK, hG, hH int32
	var dG, hI, dH, dI, dJ, dK, hJ, aL, hK, aM, hL, aN, hM, hN, hO, aO int32
	var dL, hP, hQ, dM, hR, aP, dN, hS, g, aQ, aR, dO, aS, hT, aT, hU int32
	var hV, dP, hW, dQ, dR, dS, hX, dT, hY, hZ, aU, h0, aV, h1, aW, h2 int32
	var h3, h4, aX, dU, h5, h6, G, h7, h8, aY, dV, aZ, h9, a0, ia, ib int32
	var dW, ic, dX, dY, dZ, id, ie, ig, a1, d0, a2, ih, a3, ii, ij, d1 int32
	var ik, d2, d3, d4, il, d5, d6, im, in, H, l, a4, d7, io, ip, iq int32
	var I, d8, J, d9, ir, K, is, it, a5, ea, a6, iu, a7, iv, iw, eb int32
	var ix, ec, ed, ee, iy, iz, iA, ef, L, a8, eg, eh, iB, a9, iC, iD int32
	var N, ei, ba, ej, ek, iE, bb, O, bc, el, bd, iF, be, iG, iH, em int32
	var iI, en, eo, ep, iJ, bf, eq, bg, iK, bh, iL, iM, er, iN, es, et int32
	var eu, iO, r, iP, iQ, s, iR, ev, P, iS, iT, bi, ew, bj, iU, bk int32
	var iV, iW, ex, iX, ey, ez, eA, iY, iZ, i0, bl, i1, bm, i2, bn, i3 int32
	var i4, i5, bo, eB, i6, i7, Q, bp, eC, bq, i8, br, i9, ja, eD, jb int32
	var eE, eF, eG, eH, jc, bs, eI, bt, jd, bu, je, jf, eJ, jg, eK, eL int32
	var eM, eN, jh, ji, jj, eO, jk, eP, jl, jm, jn, bv, jo, bw, jp, bx int32
	var jq, jr, js, by, eQ, jt, ju, bz, jv, bA, jw, bB, jx, jy, jz, bC int32
	var eR, jA, jB, eS, eT, jC, eU, jD, R, jE, jF, bD, eV, bE, jG, bF int32
	var jH, jI, eW, jJ, eX, eY, eZ, jK, jL, jM, bG, jN, bH, jO, bI, jP int32
	var jQ, jR, bJ, e0, jS, jT, h, e1, jU, jV, f, e2, e3, bK, e4, bL int32
	var jW, bM, jX, jY, e5, jZ, e6, e7, e8, j0, e9, j1, d, j2, j3, j4 int32
	var j5, S, j6, j7, fa, j8, bN, j9, bO, ka, bP, kb, kc, kd, bQ, fb int32
	var ke, kf, T, kg, kh, bR, fc, bS, ki, bT, kj, kk, fd, kl, fe, ff int32
	var fg, km, kn, ko, kp, U, kq, V, n, kr, fh, bU, ks, bV, kt, ku int32
	var fi, kv, fj, fk, fl, fm, kw, kx, bW, ky, bX, kz, kA, kB, fn, bY int32
	var kC, kD, fo, W, bZ, fp, b0, kE, b1, kF, kG, fq, kH, fr, fs, ft int32
	var fu, kI, kJ, b2, fv, b3, kK, b4, kL, kM, fw, kN, fx, fy, fz, kO int32
	var kP, fA, X, b5, fB, b6, kQ, b7, kR, kS, fC, kT, fD, fE, fF, fG int32
	var kU, b8, fH, b9, kV, ca, kW, kX, fI, kY, fJ, fK, fL, cb, kZ, fM int32
	var fN, k0, k1, j, t, cc, fO, k2, fP, fQ, fR, k3, k4, u, v, cd int32
	var ce, w, fS, Y, k5, k6, k7, k8, k9, la, fT, x, k, lb, fU, lc int32
	var ld, le, lf, lg, lh, fV, li, lj, lk, ll, lm, ln, fW, Z, aa, lo int32
	var lp, cf, fX, cg, lq, ch, lr, ls, fY, lt, fZ, f0, f1, lu, lv, lw int32
	var lx, ly, lz, lA, o, lB, ci, lC, cj, lD, ck, lE, lF, lG, cl, f2 int32
	var lH, lI, ab, cm, f3, cn, lJ, co, lK, lL, f4, lM, f5, f6, f7, f8 int32
	var lN, cp, lO, cq, lP, cr, lQ, lR, lS, cs, f9, lT, lU, lV, lW, ga int32
	var lX, gb, ac, ct, gc, gd, lY, cu, lZ, l3, ad, ge, cv, gf, gg, l4 int32
	var cw, ae, cx, gh, cy, l5, cz, l6, l7, gi, l8, gj, gk, gl, l9, cA int32
	var gm, cB, ma, cC, mb, mc, gn, md, gp, gq, gr, me, mf, mg, cD, mh int32
	var cE, mi, cF, mj, mk, ml, cG, gs, mm, mn, cH, mo, cI, mp, cJ, mq int32
	var mr, ms, cK, gt, mt, mu, mv, mw, mx, my, mz, gu, mA, mB, cL, gv int32
	var cM, mC, cN, mD, mE, gw, mF, gx, gy, gz, mG, mH, mI, gA, mJ, mK int32
	var mL, af, mM, mN, cO, gB, cP, mO, cQ, mP, mQ, gC, mR, gD, gE, gF int32
	var mS, mT, mU, cR, mV, cS, mW, cT, mX, cU, mY, mZ, m0, cV, gG, m1 int32
	var m2, cW, gH, cX, m3, cY, m4, m5, gI, m6, gJ, gK, gL, m7, m8, e int32
	var m9 float64
	var na, nb, nc, nd, ne int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = gP, gW, g1, g9, he, ho, hA, hG, hM, hU, h2, ia, ii, iv, iG, iL
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = iV, i3, i9, je, jq, jx, jH, jP, jX, kb, kj, kt, kz, kF, kL, kR
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = kW, k9, lr, lx, lE, lK, lQ, l6, mb, mj, mq, mD, mP, mY, m4
	y = 0
	gM = m.G0
	c = gM - 160
	m.G0 = c
	i = l0
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gN = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	switch gN - 1 {
	case 0:
		goto s
	case 1:
		goto t
	case 2:
		goto u
	case 3:
		goto v
	case 4:
		goto w
	case 5:
		goto x
	case 6:
		goto y
	case 7:
		goto z
	default:
	case 9:
		goto A
	}
	cL = *(*int32)(unsafe.Add(a, uint32(l2)))
	if cL == 0 {
		goto B
	}
	gv = *(*int32)(unsafe.Add(a, uint32(cL)+12))
	cM = gv + 4
	mC = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if uint32(cM) < uint32(mC) {
		gx = cL
		gy = cM
		gz = gv
		goto C
	}
	cN = cM
D:
	m.StepsLeft = b - 1
	mD = Fn5017(m, l2, cN, 0)
	a = m.M
	b = m.StepsLeft
	mE = m.ExcPending
	if mE != 0 {
		goto a
	}
	gw = *(*int32)(unsafe.Add(a, uint32(l2)))
	mF = *(*int32)(unsafe.Add(a, uint32(gw)+12))
	gx = gw
	gy = cN
	gz = mF
C:
	*(*int32)(unsafe.Add(a, uint32(gx+gz)+16)) = 1280070990
	mG = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(mG)+12)) = gy
c:
	e = 0
b:
	m.G0 = c + 160
	m.StepsLeft = b
	return e
d:
	if f != 0 {
		goto E
	}
	mL = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = mL & -33
F:
	if base.B2i32(l1 < 2)|V == 0 {
		goto G
	}
H:
	cR = 0
	mV = *(*int32)(unsafe.Add(a, _consts[10]))
	if mV == U {
		goto I
	}
	if V != 0 {
		e = cR
		goto b
	}
	cW = *(*int32)(unsafe.Add(a, uint32(l2)))
	if cW == 0 {
		goto J
	}
	gH = *(*int32)(unsafe.Add(a, uint32(cW)+12))
	cX = gH + 2
	m3 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if uint32(cX) < uint32(m3) {
		gJ = cW
		gK = cX
		gL = gH
		goto K
	}
	cY = cX
L:
	m.StepsLeft = b - 1
	m4 = Fn5017(m, l2, cY, 0)
	a = m.M
	b = m.StepsLeft
	m5 = m.ExcPending
	if m5 != 0 {
		goto a
	}
	gI = *(*int32)(unsafe.Add(a, uint32(l2)))
	m6 = *(*int32)(unsafe.Add(a, uint32(gI)+12))
	gJ = gI
	gK = cY
	gL = m6
K:
	m7 = 10537
	*(*uint16)(unsafe.Add(a, uint32(gJ+gL)+16)) = uint16(m7)
	m8 = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(m8)+12)) = gK
	e = cR
	goto b
f:
	mH = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if mH&64 != 0 {
		goto d
	}
	mI = *(*int32)(unsafe.Add(a, uint32(d)))
	gA = mI - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = gA
	if gA != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn4570(m, d)
	a = m.M
	b = m.StepsLeft
	mJ = m.ExcPending
	if mJ != 0 {
		goto a
	}
	goto d
A:
	mB = *(*int32)(unsafe.Add(a, uint32(i)))
	i = mB + 8
	goto r
z:
	h = *(*int32)(unsafe.Add(a, uint32(i)))
	e1 = *(*int32)(unsafe.Add(a, uint32(h)+16))
	jU = int32(*(*uint8)(unsafe.Add(a, uint32(e1)+19)))
	if jU&64 != 0 {
		goto M
	}
	f = 0
N:
	if f != 0 {
		goto O
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if e3&32 == 0 {
		goto P
	}
Q:
	bK = *(*int32)(unsafe.Add(a, uint32(l2)))
	if bK == 0 {
		goto R
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(bK)+12))
	bL = e4 + 4
	jW = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if uint32(bL) < uint32(jW) {
		e6 = bK
		e7 = bL
		e8 = e4
		goto S
	}
	bM = bL
T:
	m.StepsLeft = b - 1
	jX = Fn5017(m, l2, bM, 0)
	a = m.M
	b = m.StepsLeft
	jY = m.ExcPending
	if jY != 0 {
		goto a
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(l2)))
	jZ = *(*int32)(unsafe.Add(a, uint32(e5)+12))
	e6 = e5
	e7 = bM
	e8 = jZ
S:
	*(*int32)(unsafe.Add(a, uint32(e6+e8)+16)) = 1280070990
	j0 = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(j0)+12)) = e7
	e9 = 0
	m.StepsLeft = b - 1
	Fn4469(m, 2, 8498225, e9)
	a = m.M
	b = m.StepsLeft
	j1 = m.ExcPending
	if j1 != 0 {
		goto a
	}
	e = e9
	goto b
y:
	g = *(*int32)(unsafe.Add(a, uint32(i)))
	aQ = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if aQ&64 == 0 {
		goto U
	}
V:
	if 2 <= l1 {
		goto W
	}
X:
	a1 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if a1 == 0 {
		goto Y
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(a1)+12))
	a2 = d0 + 8
	ih = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if uint32(a2) < uint32(ih) {
		d2 = a1
		d3 = a2
		d4 = d0
		goto Z
	}
	a3 = a2
aa:
	m.StepsLeft = b - 1
	ii = Fn5017(m, l2, a3, 0)
	a = m.M
	b = m.StepsLeft
	ij = m.ExcPending
	if ij != 0 {
		goto a
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(l2)))
	ik = *(*int32)(unsafe.Add(a, uint32(d1)+12))
	d2 = d1
	d3 = a3
	d4 = ik
Z:
	*(*int64)(unsafe.Add(a, uint32(d2+d4)+16)) = 731870645145727585
	il = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(il)+12)) = d3
	d5 = l1 + 1
	d6 = c + 159
	im = *(*int32)(unsafe.Add(a, uint32(g)+20))
	in = *(*int32)(unsafe.Add(a, uint32(g)+16))
	H = 0
	l = in
	a4 = im
	d7 = y
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if a4 != 0 {
		goto ac
	}
	eU = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if eU&64 == 0 {
		goto ad
	}
ae:
	if 2 <= l1 {
		goto af
	}
ag:
	bG = *(*int32)(unsafe.Add(a, uint32(l2)))
	if bG == 0 {
		goto ah
	}
	jN = *(*int32)(unsafe.Add(a, uint32(bG)+12))
	bH = jN + 1
	jO = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if uint32(bH) < uint32(jO) {
		bJ = bH
		e0 = bG
		goto ai
	}
	bI = bH
aj:
	m.StepsLeft = b - 1
	jP = Fn5017(m, l2, bI, 0)
	a = m.M
	b = m.StepsLeft
	jQ = m.ExcPending
	if jQ != 0 {
		goto a
	}
	jR = *(*int32)(unsafe.Add(a, uint32(l2)))
	bJ = bI
	e0 = jR
ai:
	jS = 41
	*(*uint8)(unsafe.Add(a, uint32(bJ+e0+15))) = uint8(jS)
	jT = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(jT)+12)) = bJ
	goto c
x:
	hu = *(*int32)(unsafe.Add(a, uint32(i)))
	m.StepsLeft = b - 1
	p = Fn1649(m, hu)
	a = m.M
	b = m.StepsLeft
	hv = m.ExcPending
	if hv != 0 {
		goto a
	}
	hw = *(*int32)(unsafe.Add(a, uint32(p)+12))
	m.StepsLeft = b - 1
	q = Fn1632(m, p+16, hw)
	a = m.M
	b = m.StepsLeft
	hx = m.ExcPending
	if hx != 0 {
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l2)))
	if aE != 0 {
		goto ak
	}
	aG = 1
al:
	m.StepsLeft = b - 1
	hA = Fn5017(m, l2, aG, 0)
	a = m.M
	b = m.StepsLeft
	hB = m.ExcPending
	if hB != 0 {
		goto a
	}
	hC = *(*int32)(unsafe.Add(a, uint32(l2)))
	aH = aG
	dE = hC
am:
	hD = 39
	*(*uint8)(unsafe.Add(a, uint32(aH+dE+15))) = uint8(hD)
	hE = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(hE)+12)) = aH
	F = *(*int32)(unsafe.Add(a, uint32(q)+12))
	aI = *(*int32)(unsafe.Add(a, uint32(l2)))
	if aI != 0 {
		goto an
	}
	aK = F
ao:
	m.StepsLeft = b - 1
	hG = Fn5017(m, l2, aK, 0)
	a = m.M
	b = m.StepsLeft
	hH = m.ExcPending
	if hH != 0 {
		goto a
	}
	dG = *(*int32)(unsafe.Add(a, uint32(l2)))
	hI = *(*int32)(unsafe.Add(a, uint32(dG)+12))
	dH = aK
	dI = dG
	dJ = hI
ap:
	if F != 0 {
		goto aq
	}
ar:
	hJ = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(hJ)+12)) = dH
	aL = *(*int32)(unsafe.Add(a, uint32(l2)))
	if aL == 0 {
		goto as
	}
	hK = *(*int32)(unsafe.Add(a, uint32(aL)+12))
	aM = hK + 1
	hL = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if uint32(aM) < uint32(hL) {
		aO = aM
		dL = aL
		goto at
	}
	aN = aM
au:
	m.StepsLeft = b - 1
	hM = Fn5017(m, l2, aN, 0)
	a = m.M
	b = m.StepsLeft
	hN = m.ExcPending
	if hN != 0 {
		goto a
	}
	hO = *(*int32)(unsafe.Add(a, uint32(l2)))
	aO = aN
	dL = hO
at:
	hP = 39
	*(*uint8)(unsafe.Add(a, uint32(aO+dL+15))) = uint8(hP)
	hQ = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(hQ)+12)) = aO
	dM = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if dM&64 != 0 {
		goto j
	}
	if dM&128 != 0 {
		goto av
	}
	m.StepsLeft = b - 1
	Fn4936(m, p)
	a = m.M
	b = m.StepsLeft
	hR = m.ExcPending
	if hR != 0 {
		goto a
	}
j:
	aP = 0
	dN = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if dN&64 != 0 {
		e = aP
		goto b
	}
	if dN&128 != 0 {
		goto aw
	}
	m.StepsLeft = b - 1
	Fn4936(m, q)
	a = m.M
	b = m.StepsLeft
	hS = m.ExcPending
	if hS != 0 {
		goto a
	}
	e = aP
	goto b
w:
	m9 = *(*float64)(unsafe.Add(a, uint32(i)))
	hs = *(*int32)(unsafe.Add(a, _consts[11]))
	m.StepsLeft = b - 1
	Fn5019(m, l2, m9, hs, 1)
	a = m.M
	b = m.StepsLeft
	ht = m.ExcPending
	if ht != 0 {
		goto a
	}
	goto c
v:
	z = *(*int32)(unsafe.Add(a, uint32(i)))
	if z == -2147483648 {
		goto ax
	}
	ds = c + 159
	if z < 0 {
		goto ay
	}
	hl = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+159)) = uint8(hl)
	D = z
	dw = ds
az:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	az = dw - 1
	dx = 10
	dy = base.I32_div_u_s(D, dx)
	hm = D - dy*dx | 48
	*(*uint8)(unsafe.Add(a, uint32(az))) = uint8(hm)
	if 9 < uint32(D) {
		D = dy
		dw = az
		goto az
	}
	aA = az
aA:
	E = ds - aA
	aB = *(*int32)(unsafe.Add(a, uint32(l2)))
	if aB != 0 {
		goto aB
	}
	aD = E
aC:
	m.StepsLeft = b - 1
	ho = Fn5017(m, l2, aD, 0)
	a = m.M
	b = m.StepsLeft
	hp = m.ExcPending
	if hp != 0 {
		goto a
	}
	dA = *(*int32)(unsafe.Add(a, uint32(l2)))
	hq = *(*int32)(unsafe.Add(a, uint32(dA)+12))
	dB = aD
	dC = dA
	dD = hq
aD:
	if E != 0 {
		goto aE
	}
aF:
	hr = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(hr)+12)) = dB
	goto c
s:
	am = *(*int32)(unsafe.Add(a, uint32(l2)))
	if am == 0 {
		goto aG
	}
	da = *(*int32)(unsafe.Add(a, uint32(am)+12))
	an = da + 4
	g0 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if uint32(an) < uint32(g0) {
		dc = am
		dd = an
		de = da
		goto aH
	}
	ao = an
aI:
	m.StepsLeft = b - 1
	g1 = Fn5017(m, l2, ao, 0)
	a = m.M
	b = m.StepsLeft
	g2 = m.ExcPending
	if g2 != 0 {
		goto a
	}
	db = *(*int32)(unsafe.Add(a, uint32(l2)))
	g3 = *(*int32)(unsafe.Add(a, uint32(db)+12))
	dc = db
	dd = ao
	de = g3
aH:
	*(*int32)(unsafe.Add(a, uint32(dc+de)+16)) = 1280070990
	g4 = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(g4)+12)) = dd
	goto c
u:
	aj = *(*int32)(unsafe.Add(a, uint32(l2)))
	if aj == 0 {
		goto aJ
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	ak = c5 + 4
	gV = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if uint32(ak) < uint32(gV) {
		c7 = aj
		c8 = ak
		c9 = c5
		goto aK
	}
	al = ak
aL:
	m.StepsLeft = b - 1
	gW = Fn5017(m, l2, al, 0)
	a = m.M
	b = m.StepsLeft
	gX = m.ExcPending
	if gX != 0 {
		goto a
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(l2)))
	gY = *(*int32)(unsafe.Add(a, uint32(c6)+12))
	c7 = c6
	c8 = al
	c9 = gY
aK:
	*(*int32)(unsafe.Add(a, uint32(c7+c9)+16)) = 1702195828
	gZ = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(gZ)+12)) = c8
	goto c
t:
	ag = *(*int32)(unsafe.Add(a, uint32(l2)))
	if ag == 0 {
		goto aM
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	ah = cZ + 5
	gO = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if uint32(ah) < uint32(gO) {
		c1 = ag
		c2 = ah
		c3 = cZ
		goto aN
	}
	ai = ah
aO:
	m.StepsLeft = b - 1
	gP = Fn5017(m, l2, ai, 0)
	a = m.M
	b = m.StepsLeft
	gQ = m.ExcPending
	if gQ != 0 {
		goto a
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(l2)))
	gR = *(*int32)(unsafe.Add(a, uint32(c0)+12))
	c1 = c0
	c2 = ai
	c3 = gR
aN:
	c4 = c1 + c3
	gS = int32(*(*uint8)(unsafe.Add(a, _consts[12])))
	*(*uint8)(unsafe.Add(a, uint32(c4)+20)) = uint8(gS)
	gT = *(*int32)(unsafe.Add(a, _consts[13]))
	*(*int32)(unsafe.Add(a, uint32(c4)+16)) = gT
	gU = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(gU)+12)) = c2
	e = 0
	goto b
aM:
	ai = 5
	goto aO
a:
	m.StepsLeft = b
	return 0
aJ:
	al = 4
	goto aL
aG:
	ao = 4
	goto aI
ax:
	g5 = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+159)) = uint8(g5)
	A = 2147483647
	ap = y
aP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	df = 10
	dg = base.I32_div_u_s(A, df)
	g6 = A - dg*df | 48
	*(*uint8)(unsafe.Add(a, uint32(ap+(c+158)))) = uint8(g6)
	B = ap - 1
	if 9 < uint32(A) {
		A = dg
		ap = B
		goto aP
	}
	dh = B + c + 158
	g7 = 45
	*(*uint8)(unsafe.Add(a, uint32(dh))) = uint8(g7)
	aq = 1 - B
	ar = *(*int32)(unsafe.Add(a, uint32(l2)))
	if ar == 0 {
		goto aQ
	}
	di = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	as = di - B + 1
	g8 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if uint32(as) < uint32(g8) {
		dk = as
		dl = ar
		dm = di
		goto aR
	}
	at = as
aS:
	m.StepsLeft = b - 1
	g9 = Fn5017(m, l2, at, 0)
	a = m.M
	b = m.StepsLeft
	ha = m.ExcPending
	if ha != 0 {
		goto a
	}
	dj = *(*int32)(unsafe.Add(a, uint32(l2)))
	hb = *(*int32)(unsafe.Add(a, uint32(dj)+12))
	dk = at
	dl = dj
	dm = hb
aR:
	if aq != 0 {
		goto aT
	}
aU:
	hc = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(hc)+12)) = dk
	au = *(*int32)(unsafe.Add(a, uint32(l2)))
	if au == 0 {
		goto aV
	}
	dn = *(*int32)(unsafe.Add(a, uint32(au)+12))
	av = dn + 2
	hd = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if uint32(av) < uint32(hd) {
		dp = au
		dq = av
		dr = dn
		goto aW
	}
	aw = av
aX:
	m.StepsLeft = b - 1
	he = Fn5017(m, l2, aw, 0)
	a = m.M
	b = m.StepsLeft
	hf = m.ExcPending
	if hf != 0 {
		goto a
	}
	do = *(*int32)(unsafe.Add(a, uint32(l2)))
	hg = *(*int32)(unsafe.Add(a, uint32(do)+12))
	dp = do
	dq = aw
	dr = hg
aW:
	hh = 12589
	*(*uint16)(unsafe.Add(a, uint32(dp+dr)+16)) = uint16(hh)
	hi = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(hi)+12)) = dq
	goto c
aQ:
	at = aq
	goto aS
aT:
	base.MemoryCopy(m, dl+dm+16, dh, aq)
	goto aU
aV:
	aw = 2
	goto aX
ay:
	dt = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+159)) = uint8(dt)
	C = dt - z
	ax = c + 158
aY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	du = 10
	dv = base.I32_div_u_s(C, du)
	hj = C - dv*du | 48
	*(*uint8)(unsafe.Add(a, uint32(ax))) = uint8(hj)
	ay = ax - 1
	if 9 < uint32(C) {
		C = dv
		ax = ay
		goto aY
	}
	hk = 45
	*(*uint8)(unsafe.Add(a, uint32(ay))) = uint8(hk)
	aA = ay
	goto aA
aB:
	dz = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	aC = dz + E
	hn = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if uint32(aC) < uint32(hn) {
		dB = aC
		dC = aB
		dD = dz
		goto aD
	}
	aD = aC
	goto aC
aE:
	base.MemoryCopy(m, dC+dD+16, aA, E)
	goto aF
ak:
	hy = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	aF = hy + 1
	hz = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if uint32(aF) < uint32(hz) {
		aH = aF
		dE = aE
		goto am
	}
	aG = aF
	goto al
an:
	dF = *(*int32)(unsafe.Add(a, uint32(aI)+12))
	aJ = dF + F
	hF = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if uint32(aJ) < uint32(hF) {
		dH = aJ
		dI = aI
		dJ = dF
		goto ap
	}
	aK = aJ
	goto ao
aq:
	dK = 16
	base.MemoryCopy(m, dI+dJ+dK, q+dK, F)
	goto ar
as:
	aN = 1
	goto au
av:
	m.StepsLeft = b - 1
	Fn17682(m, p)
	a = m.M
	b = m.StepsLeft
	goto j
aw:
	m.StepsLeft = b - 1
	Fn17682(m, q)
	a = m.M
	b = m.StepsLeft
	e = aP
	goto b
U:
	if aQ&32 == 0 {
		*(*int32)(unsafe.Add(a, uint32(g)+4)) = aQ | 32
		hZ = *(*int32)(unsafe.Add(a, uint32(g)))
		*(*int32)(unsafe.Add(a, uint32(g))) = hZ + 1
		goto V
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l2)))
	if aR == 0 {
		goto aZ
	}
	dO = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	aS = dO + 4
	hT = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if uint32(aS) < uint32(hT) {
		dQ = aR
		dR = aS
		dS = dO
		goto a0
	}
	aT = aS
a1:
	m.StepsLeft = b - 1
	hU = Fn5017(m, l2, aT, 0)
	a = m.M
	b = m.StepsLeft
	hV = m.ExcPending
	if hV != 0 {
		goto a
	}
	dP = *(*int32)(unsafe.Add(a, uint32(l2)))
	hW = *(*int32)(unsafe.Add(a, uint32(dP)+12))
	dQ = dP
	dR = aT
	dS = hW
a0:
	*(*int32)(unsafe.Add(a, uint32(dQ+dS)+16)) = 1280070990
	hX = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(hX)+12)) = dR
	dT = 0
	m.StepsLeft = b - 1
	Fn4469(m, 2, 8498225, dT)
	a = m.M
	b = m.StepsLeft
	hY = m.ExcPending
	if hY != 0 {
		goto a
	}
	e = dT
	goto b
aZ:
	aT = 4
	goto a1
W:
	aU = *(*int32)(unsafe.Add(a, uint32(l2)))
	if aU == 0 {
		goto a2
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	aV = h0 + 1
	h1 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if uint32(aV) < uint32(h1) {
		aX = aV
		dU = aU
		goto a3
	}
	aW = aV
a4:
	m.StepsLeft = b - 1
	h2 = Fn5017(m, l2, aW, 0)
	a = m.M
	b = m.StepsLeft
	h3 = m.ExcPending
	if h3 != 0 {
		goto a
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(l2)))
	aX = aW
	dU = h4
a3:
	h5 = 10
	*(*uint8)(unsafe.Add(a, uint32(aX+dU+15))) = uint8(h5)
	h6 = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(h6)+12)) = aX
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = l1 - 1
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = 32
	m.StepsLeft = b - 1
	G = Fn4450(m, c+128, 0, 8761970, c+48)
	a = m.M
	b = m.StepsLeft
	h7 = m.ExcPending
	if h7 != 0 {
		goto a
	}
	h8 = *(*int32)(unsafe.Add(a, uint32(c)+128))
	aY = *(*int32)(unsafe.Add(a, uint32(l2)))
	if aY != 0 {
		goto a5
	}
	a0 = G
a6:
	m.StepsLeft = b - 1
	ia = Fn5017(m, l2, a0, 0)
	a = m.M
	b = m.StepsLeft
	ib = m.ExcPending
	if ib != 0 {
		goto a
	}
	dW = *(*int32)(unsafe.Add(a, uint32(l2)))
	ic = *(*int32)(unsafe.Add(a, uint32(dW)+12))
	dX = a0
	dY = dW
	dZ = ic
a7:
	if G != 0 {
		goto a8
	}
a9:
	id = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(id)+12)) = dX
	ie = *(*int32)(unsafe.Add(a, uint32(c)+128))
	m.StepsLeft = b - 1
	Fn4936(m, ie)
	a = m.M
	b = m.StepsLeft
	ig = m.ExcPending
	if ig != 0 {
		goto a
	}
	goto X
a2:
	aW = 1
	goto a4
a5:
	dV = *(*int32)(unsafe.Add(a, uint32(aY)+12))
	aZ = dV + G
	h9 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if uint32(aZ) < uint32(h9) {
		dX = aZ
		dY = aY
		dZ = dV
		goto a7
	}
	a0 = aZ
	goto a6
a8:
	base.MemoryCopy(m, dY+dZ+16, h8, G)
	goto a9
Y:
	a3 = 8
	goto aa
ac:
	io = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if io&4 != 0 {
		goto ba
	}
	ip = *(*int32)(unsafe.Add(a, uint32(l)+20))
	iq = *(*int32)(unsafe.Add(a, uint32(l)+16))
	I = iq
	d8 = H
	J = ip
	d9 = l + 24
bb:
	ir = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if ir == 0 {
		goto k
	}
	if J == 0 {
		goto bc
	}
	m.StepsLeft = b - 1
	r = Fn1649(m, J)
	a = m.M
	b = m.StepsLeft
	iP = m.ExcPending
	if iP != 0 {
		goto a
	}
	iQ = *(*int32)(unsafe.Add(a, uint32(r)+12))
	m.StepsLeft = b - 1
	s = Fn1632(m, r+16, iQ)
	a = m.M
	b = m.StepsLeft
	iR = m.ExcPending
	if iR != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = d5
	ev = 32
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = ev
	m.StepsLeft = b - 1
	P = Fn4450(m, c+128, 0, 8761970, c+ev)
	a = m.M
	b = m.StepsLeft
	iS = m.ExcPending
	if iS != 0 {
		goto a
	}
	iT = *(*int32)(unsafe.Add(a, uint32(c)+128))
	bi = *(*int32)(unsafe.Add(a, uint32(l2)))
	if bi != 0 {
		goto bd
	}
	bk = P
be:
	m.StepsLeft = b - 1
	iV = Fn5017(m, l2, bk, 0)
	a = m.M
	b = m.StepsLeft
	iW = m.ExcPending
	if iW != 0 {
		goto a
	}
	ex = *(*int32)(unsafe.Add(a, uint32(l2)))
	iX = *(*int32)(unsafe.Add(a, uint32(ex)+12))
	ey = iX
	ez = bk
	eA = ex
bf:
	if P != 0 {
		goto bg
	}
bh:
	iY = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(iY)+12)) = ez
	iZ = *(*int32)(unsafe.Add(a, uint32(c)+128))
	m.StepsLeft = b - 1
	Fn4936(m, iZ)
	a = m.M
	b = m.StepsLeft
	i0 = m.ExcPending
	if i0 != 0 {
		goto a
	}
	bl = *(*int32)(unsafe.Add(a, uint32(l2)))
	if bl == 0 {
		goto bi
	}
	i1 = *(*int32)(unsafe.Add(a, uint32(bl)+12))
	bm = i1 + 1
	i2 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if uint32(bm) < uint32(i2) {
		bo = bm
		eB = bl
		goto bj
	}
	bn = bm
bk:
	m.StepsLeft = b - 1
	i3 = Fn5017(m, l2, bn, 0)
	a = m.M
	b = m.StepsLeft
	i4 = m.ExcPending
	if i4 != 0 {
		goto a
	}
	i5 = *(*int32)(unsafe.Add(a, uint32(l2)))
	bo = bn
	eB = i5
bj:
	i6 = 39
	*(*uint8)(unsafe.Add(a, uint32(bo+eB+15))) = uint8(i6)
	i7 = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(i7)+12)) = bo
	Q = *(*int32)(unsafe.Add(a, uint32(s)+12))
	bp = *(*int32)(unsafe.Add(a, uint32(l2)))
	if bp != 0 {
		goto bl
	}
	br = Q
bm:
	m.StepsLeft = b - 1
	i9 = Fn5017(m, l2, br, 0)
	a = m.M
	b = m.StepsLeft
	ja = m.ExcPending
	if ja != 0 {
		goto a
	}
	eD = *(*int32)(unsafe.Add(a, uint32(l2)))
	jb = *(*int32)(unsafe.Add(a, uint32(eD)+12))
	eE = jb
	eF = br
	eG = eD
bn:
	if Q != 0 {
		goto bo
	}
bp:
	jc = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(jc)+12)) = eF
	bs = *(*int32)(unsafe.Add(a, uint32(l2)))
	if bs == 0 {
		goto bq
	}
	eI = *(*int32)(unsafe.Add(a, uint32(bs)+12))
	bt = eI + 5
	jd = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if uint32(bt) < uint32(jd) {
		eK = bs
		eL = bt
		eM = eI
		goto br
	}
	bu = bt
bs:
	m.StepsLeft = b - 1
	je = Fn5017(m, l2, bu, 0)
	a = m.M
	b = m.StepsLeft
	jf = m.ExcPending
	if jf != 0 {
		goto a
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(l2)))
	jg = *(*int32)(unsafe.Add(a, uint32(eJ)+12))
	eK = eJ
	eL = bu
	eM = jg
br:
	eN = eK + eM
	jh = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	*(*uint8)(unsafe.Add(a, uint32(eN)+20)) = uint8(jh)
	ji = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(eN)+16)) = ji
	jj = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(jj)+12)) = eL
	eO = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if eO&64 != 0 {
		goto l
	}
	if eO&128 != 0 {
		goto bt
	}
	m.StepsLeft = b - 1
	Fn4936(m, r)
	a = m.M
	b = m.StepsLeft
	jk = m.ExcPending
	if jk != 0 {
		goto a
	}
l:
	eP = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if eP&64 != 0 {
		goto g
	}
	if eP&128 != 0 {
		goto bu
	}
	m.StepsLeft = b - 1
	Fn4936(m, s)
	a = m.M
	b = m.StepsLeft
	jl = m.ExcPending
	if jl != 0 {
		goto a
	}
g:
	m.StepsLeft = b - 1
	jm = Fn1912(m, l, l1+2, l2)
	a = m.M
	b = m.StepsLeft
	jn = m.ExcPending
	if jn != 0 {
		goto a
	}
	bv = *(*int32)(unsafe.Add(a, uint32(l2)))
	if bv == 0 {
		goto bv
	}
	jo = *(*int32)(unsafe.Add(a, uint32(bv)+12))
	bw = jo + 1
	jp = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if uint32(bw) < uint32(jp) {
		by = bw
		eQ = bv
		goto bw
	}
	bx = bw
bx:
	m.StepsLeft = b - 1
	jq = Fn5017(m, l2, bx, 0)
	a = m.M
	b = m.StepsLeft
	jr = m.ExcPending
	if jr != 0 {
		goto a
	}
	js = *(*int32)(unsafe.Add(a, uint32(l2)))
	by = bx
	eQ = js
bw:
	jt = 44
	*(*uint8)(unsafe.Add(a, uint32(by+eQ+15))) = uint8(jt)
	ju = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(ju)+12)) = by
	bz = *(*int32)(unsafe.Add(a, uint32(l2)))
	if bz == 0 {
		goto by
	}
	jv = *(*int32)(unsafe.Add(a, uint32(bz)+12))
	bA = jv + 1
	jw = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if uint32(bA) < uint32(jw) {
		bC = bA
		eR = bz
		goto bz
	}
	bB = bA
bA:
	m.StepsLeft = b - 1
	jx = Fn5017(m, l2, bB, 0)
	a = m.M
	b = m.StepsLeft
	jy = m.ExcPending
	if jy != 0 {
		goto a
	}
	jz = *(*int32)(unsafe.Add(a, uint32(l2)))
	bC = bB
	eR = jz
bz:
	jA = 10
	*(*uint8)(unsafe.Add(a, uint32(bC+eR+15))) = uint8(jA)
	jB = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(jB)+12)) = bC
	if jm != -1 {
		goto k
	}
	eS = -1
	eT = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if eT&64 != 0 {
		e = eS
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = eT & -97
	jC = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = jC - 1
	e = eS
	goto b
ba:
	I = H
	d8 = H + 1
	J = d7
	d9 = l + 16
	goto bb
k:
	H = d8
	l = d9
	a4 = a4 - 1
	d7 = J
	goto ab
bc:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = d5
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 32
	m.StepsLeft = b - 1
	K = Fn4450(m, c+128, 0, 8761970, c+16)
	a = m.M
	b = m.StepsLeft
	is = m.ExcPending
	if is != 0 {
		goto a
	}
	it = *(*int32)(unsafe.Add(a, uint32(c)+128))
	a5 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if a5 != 0 {
		goto bB
	}
	a7 = K
bC:
	m.StepsLeft = b - 1
	iv = Fn5017(m, l2, a7, 0)
	a = m.M
	b = m.StepsLeft
	iw = m.ExcPending
	if iw != 0 {
		goto a
	}
	eb = *(*int32)(unsafe.Add(a, uint32(l2)))
	ix = *(*int32)(unsafe.Add(a, uint32(eb)+12))
	ec = a7
	ed = eb
	ee = ix
bD:
	if K != 0 {
		goto bE
	}
bF:
	iy = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(iy)+12)) = ec
	iz = *(*int32)(unsafe.Add(a, uint32(c)+128))
	m.StepsLeft = b - 1
	Fn4936(m, iz)
	a = m.M
	b = m.StepsLeft
	iA = m.ExcPending
	if iA != 0 {
		goto a
	}
	if I < 0 {
		goto bG
	}
	iD = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+159)) = uint8(iD)
	N = I
	ei = d6
bH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ba = ei - 1
	ej = 10
	ek = base.I32_div_u_s(N, ej)
	iE = N - ek*ej | 48
	*(*uint8)(unsafe.Add(a, uint32(ba))) = uint8(iE)
	if 9 < uint32(N) {
		N = ek
		ei = ba
		goto bH
	}
	bb = ba
bI:
	O = d6 - bb
	bc = *(*int32)(unsafe.Add(a, uint32(l2)))
	if bc != 0 {
		goto bJ
	}
	be = O
bK:
	m.StepsLeft = b - 1
	iG = Fn5017(m, l2, be, 0)
	a = m.M
	b = m.StepsLeft
	iH = m.ExcPending
	if iH != 0 {
		goto a
	}
	em = *(*int32)(unsafe.Add(a, uint32(l2)))
	iI = *(*int32)(unsafe.Add(a, uint32(em)+12))
	en = be
	eo = em
	ep = iI
bL:
	if O != 0 {
		goto bM
	}
bN:
	iJ = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(iJ)+12)) = en
	bf = *(*int32)(unsafe.Add(a, uint32(l2)))
	if bf == 0 {
		goto bO
	}
	eq = *(*int32)(unsafe.Add(a, uint32(bf)+12))
	bg = eq + 4
	iK = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if uint32(bg) < uint32(iK) {
		es = bf
		et = bg
		eu = eq
		goto bP
	}
	bh = bg
bQ:
	m.StepsLeft = b - 1
	iL = Fn5017(m, l2, bh, 0)
	a = m.M
	b = m.StepsLeft
	iM = m.ExcPending
	if iM != 0 {
		goto a
	}
	er = *(*int32)(unsafe.Add(a, uint32(l2)))
	iN = *(*int32)(unsafe.Add(a, uint32(er)+12))
	es = er
	et = bh
	eu = iN
bP:
	*(*int32)(unsafe.Add(a, uint32(es+eu)+16)) = 540949792
	iO = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(iO)+12)) = et
	goto g
bB:
	ea = *(*int32)(unsafe.Add(a, uint32(a5)+12))
	a6 = ea + K
	iu = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if uint32(a6) < uint32(iu) {
		ec = a6
		ed = a5
		ee = ea
		goto bD
	}
	a7 = a6
	goto bC
bE:
	base.MemoryCopy(m, ed+ee+16, it, K)
	goto bF
bG:
	ef = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+159)) = uint8(ef)
	L = ef - I
	a8 = c + 158
bR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eg = 10
	eh = base.I32_div_u_s(L, eg)
	iB = L - eh*eg | 48
	*(*uint8)(unsafe.Add(a, uint32(a8))) = uint8(iB)
	a9 = a8 - 1
	if 9 < uint32(L) {
		L = eh
		a8 = a9
		goto bR
	}
	iC = 45
	*(*uint8)(unsafe.Add(a, uint32(a9))) = uint8(iC)
	bb = a9
	goto bI
bJ:
	el = *(*int32)(unsafe.Add(a, uint32(bc)+12))
	bd = el + O
	iF = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if uint32(bd) < uint32(iF) {
		en = bd
		eo = bc
		ep = el
		goto bL
	}
	be = bd
	goto bK
bM:
	base.MemoryCopy(m, eo+ep+16, bb, O)
	goto bN
bO:
	bh = 4
	goto bQ
bd:
	ew = *(*int32)(unsafe.Add(a, uint32(bi)+12))
	bj = ew + P
	iU = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if uint32(bj) < uint32(iU) {
		ey = ew
		ez = bj
		eA = bi
		goto bf
	}
	bk = bj
	goto be
bg:
	base.MemoryCopy(m, ey+eA+16, iT, P)
	goto bh
bi:
	bn = 1
	goto bk
bl:
	eC = *(*int32)(unsafe.Add(a, uint32(bp)+12))
	bq = eC + Q
	i8 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if uint32(bq) < uint32(i8) {
		eE = eC
		eF = bq
		eG = bp
		goto bn
	}
	br = bq
	goto bm
bo:
	eH = 16
	base.MemoryCopy(m, eE+eG+eH, s+eH, Q)
	goto bp
bq:
	bu = 5
	goto bs
bt:
	m.StepsLeft = b - 1
	Fn17682(m, r)
	a = m.M
	b = m.StepsLeft
	goto l
bu:
	m.StepsLeft = b - 1
	Fn17682(m, s)
	a = m.M
	b = m.StepsLeft
	goto g
bv:
	bx = 1
	goto bx
by:
	bB = 1
	goto bA
ad:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = eU & -97
	jD = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = jD - 1
	goto ae
af:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 32
	*(*int32)(unsafe.Add(a, uint32(c))) = l1 - 1
	m.StepsLeft = b - 1
	R = Fn4450(m, c+128, 0, 8761970, c)
	a = m.M
	b = m.StepsLeft
	jE = m.ExcPending
	if jE != 0 {
		goto a
	}
	jF = *(*int32)(unsafe.Add(a, uint32(c)+128))
	bD = *(*int32)(unsafe.Add(a, uint32(l2)))
	if bD != 0 {
		goto bS
	}
	bF = R
bT:
	m.StepsLeft = b - 1
	jH = Fn5017(m, l2, bF, 0)
	a = m.M
	b = m.StepsLeft
	jI = m.ExcPending
	if jI != 0 {
		goto a
	}
	eW = *(*int32)(unsafe.Add(a, uint32(l2)))
	jJ = *(*int32)(unsafe.Add(a, uint32(eW)+12))
	eX = bF
	eY = eW
	eZ = jJ
bU:
	if R != 0 {
		goto bV
	}
bW:
	jK = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(jK)+12)) = eX
	jL = *(*int32)(unsafe.Add(a, uint32(c)+128))
	m.StepsLeft = b - 1
	Fn4936(m, jL)
	a = m.M
	b = m.StepsLeft
	jM = m.ExcPending
	if jM != 0 {
		goto a
	}
	goto ag
bS:
	eV = *(*int32)(unsafe.Add(a, uint32(bD)+12))
	bE = eV + R
	jG = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if uint32(bE) < uint32(jG) {
		eX = bE
		eY = bD
		eZ = eV
		goto bU
	}
	bF = bE
	goto bT
bV:
	base.MemoryCopy(m, eY+eZ+16, jF, R)
	goto bW
ah:
	bI = 1
	goto aj
m:
	m.StepsLeft = b - 1
	d = Fn4445(m, i, 3)
	a = m.M
	b = m.StepsLeft
	j2 = m.ExcPending
	if j2 != 0 {
		goto a
	}
	j3 = *(*int32)(unsafe.Add(a, _consts[7]))
	if j3 != 0 {
		goto bX
	}
	if 2 <= l1 {
		goto bY
	}
bZ:
	kp = *(*int32)(unsafe.Add(a, uint32(i)))
	U = *(*int32)(unsafe.Add(a, uint32(kp)+16))
	kq = *(*int32)(unsafe.Add(a, uint32(U)+16))
	V = kq & 268435456
	n = *(*int32)(unsafe.Add(a, uint32(l2)))
	kr = *(*int32)(unsafe.Add(a, _consts[10]))
	if kr == U {
		goto b0
	}
	if n == 0 {
		goto b1
	}
	kx = *(*int32)(unsafe.Add(a, uint32(n)+12))
	bW = kx + 1
	ky = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if uint32(bW) < uint32(ky) {
		fn = n
		bY = bW
		goto b2
	}
	bX = bW
b3:
	m.StepsLeft = b - 1
	kz = Fn5017(m, l2, bX, 0)
	a = m.M
	b = m.StepsLeft
	kA = m.ExcPending
	if kA != 0 {
		goto a
	}
	kB = *(*int32)(unsafe.Add(a, uint32(l2)))
	fn = kB
	bY = bX
b2:
	kC = 92
	*(*uint8)(unsafe.Add(a, uint32(fn+bY+15))) = uint8(kC)
	kD = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(kD)+12)) = bY
	fo = *(*int32)(unsafe.Add(a, uint32(U)+4))
	W = *(*int32)(unsafe.Add(a, uint32(fo)+12))
	bZ = *(*int32)(unsafe.Add(a, uint32(l2)))
	if bZ != 0 {
		goto b4
	}
	b1 = W
b5:
	m.StepsLeft = b - 1
	kF = Fn5017(m, l2, b1, 0)
	a = m.M
	b = m.StepsLeft
	kG = m.ExcPending
	if kG != 0 {
		goto a
	}
	fq = *(*int32)(unsafe.Add(a, uint32(l2)))
	kH = *(*int32)(unsafe.Add(a, uint32(fq)+12))
	fr = b1
	fs = fq
	ft = kH
b6:
	if W != 0 {
		goto b7
	}
b8:
	kI = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(kI)+12)) = fr
	if V != 0 {
		goto b9
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if b8 == 0 {
		goto ca
	}
	fH = *(*int32)(unsafe.Add(a, uint32(b8)+12))
	b9 = fH + 21
	kV = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if uint32(b9) < uint32(kV) {
		fJ = b8
		fK = b9
		fL = fH
		goto cb
	}
	ca = b9
cc:
	m.StepsLeft = b - 1
	kW = Fn5017(m, l2, ca, 0)
	a = m.M
	b = m.StepsLeft
	kX = m.ExcPending
	if kX != 0 {
		goto a
	}
	fI = *(*int32)(unsafe.Add(a, uint32(l2)))
	kY = *(*int32)(unsafe.Add(a, uint32(fI)+12))
	fJ = fI
	fK = ca
	fL = kY
cb:
	cb = fJ + fL
	nc = *(*int64)(unsafe.Add(a, _consts[16]))
	*(*int64)(unsafe.Add(a, uint32(cb)+29)) = nc
	nd = *(*int64)(unsafe.Add(a, _consts[17]))
	*(*int64)(unsafe.Add(a, uint32(cb)+24)) = nd
	ne = *(*int64)(unsafe.Add(a, _consts[18]))
	*(*int64)(unsafe.Add(a, uint32(cb)+16)) = ne
	kZ = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(kZ)+12)) = fK
	if d == 0 {
		goto d
	}
cd:
	fM = l1 + 2
	fN = c + 159
	k0 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	k1 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	j = k1
	t = y
	cc = k0
	fO = y
ce:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cc == 0 {
		goto f
	}
	k2 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if k2&4 != 0 {
		goto cf
	}
	fP = j + 24
	fQ = *(*int32)(unsafe.Add(a, uint32(j)+20))
	fR = *(*int32)(unsafe.Add(a, uint32(j)+16))
	k3 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if k3 != 12 {
		u = fR
		v = j
		cd = fP
		ce = t
		w = fQ
		goto n
	}
	k4 = *(*int32)(unsafe.Add(a, uint32(j)))
	u = fR
	v = k4
	cd = fP
	ce = t
	w = fQ
n:
	fS = int32(*(*uint8)(unsafe.Add(a, uint32(v)+8)))
	if fS == 0 {
		goto h
	}
	if fS != 13 {
		Z = v
		goto o
	}
	Y = *(*int32)(unsafe.Add(a, uint32(v)))
	k5 = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+5)))
	if k5&2 != 0 {
		goto cg
	}
ch:
	k8 = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	m.StepsLeft = b - 1
	k9 = Fn4773(m, k8, c+128, c+124, 0)
	a = m.M
	b = m.StepsLeft
	la = m.ExcPending
	if la != 0 {
		goto a
	}
	fT = *(*int32)(unsafe.Add(a, uint32(c)+124))
	m.StepsLeft = b - 1
	x = Fn17670(m, fT)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	k = Fn4984(m, x&-8+24)
	a = m.M
	b = m.StepsLeft
	lb = m.ExcPending
	if lb != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(k))) = 94489280513
	fU = k + 16
	if x != 0 {
		goto ci
	}
cj:
	lc = 0
	*(*uint8)(unsafe.Add(a, uint32(x+fU))) = uint8(lc)
	ld = *(*int32)(unsafe.Add(a, uint32(Y)+20))
	m.StepsLeft = b - 1
	le = Fn798(m, ld, h, k, 1, c+104)
	a = m.M
	b = m.StepsLeft
	lf = m.ExcPending
	if lf != 0 {
		goto a
	}
	lg = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if lg&64 != 0 {
		goto p
	}
	lh = *(*int32)(unsafe.Add(a, uint32(k)))
	fV = lh - 1
	*(*int32)(unsafe.Add(a, uint32(k))) = fV
	if fV != 0 {
		goto p
	}
	m.StepsLeft = b - 1
	Fn4936(m, k)
	a = m.M
	b = m.StepsLeft
	li = m.ExcPending
	if li != 0 {
		goto a
	}
p:
	lj = *(*int32)(unsafe.Add(a, _consts[7]))
	if lj == 0 {
		Z = le
		goto o
	}
	if f != 0 {
		goto ck
	}
	ll = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = ll & -33
cl:
	lm = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if lm&64 != 0 {
		goto e
	}
	ln = *(*int32)(unsafe.Add(a, uint32(d)))
	fW = ln - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = fW
	if fW == 0 {
		goto q
	}
e:
	e = -1
	goto b
P:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = e3 | 32
	goto m
M:
	jV = *(*int32)(unsafe.Add(a, uint32(e1)+24))
	f = h + jV<<4 + 44
	goto N
O:
	e2 = *(*int32)(unsafe.Add(a, uint32(f)))
	if e2&64 != 0 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = e2 | 64
	goto m
R:
	bM = 4
	goto T
bX:
	if f != 0 {
		goto cm
	}
	j5 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = j5 & -33
cn:
	S = -1
	if d == 0 {
		e = S
		goto b
	}
	j6 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if j6&64 != 0 {
		e = S
		goto b
	}
	j7 = *(*int32)(unsafe.Add(a, uint32(d)))
	fa = j7 - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = fa
	if fa != 0 {
		e = S
		goto b
	}
	m.StepsLeft = b - 1
	Fn4570(m, d)
	a = m.M
	b = m.StepsLeft
	j8 = m.ExcPending
	if j8 != 0 {
		goto a
	}
	e = S
	goto b
cm:
	j4 = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = j4 & -65
	goto cn
bY:
	bN = *(*int32)(unsafe.Add(a, uint32(l2)))
	if bN == 0 {
		goto co
	}
	j9 = *(*int32)(unsafe.Add(a, uint32(bN)+12))
	bO = j9 + 1
	ka = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if uint32(bO) < uint32(ka) {
		bQ = bO
		fb = bN
		goto cp
	}
	bP = bO
cq:
	m.StepsLeft = b - 1
	kb = Fn5017(m, l2, bP, 0)
	a = m.M
	b = m.StepsLeft
	kc = m.ExcPending
	if kc != 0 {
		goto a
	}
	kd = *(*int32)(unsafe.Add(a, uint32(l2)))
	bQ = bP
	fb = kd
cp:
	ke = 10
	*(*uint8)(unsafe.Add(a, uint32(bQ+fb+15))) = uint8(ke)
	kf = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(kf)+12)) = bQ
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = l1 - 1
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = 32
	m.StepsLeft = b - 1
	T = Fn4450(m, c+128, 0, 8761970, c+96)
	a = m.M
	b = m.StepsLeft
	kg = m.ExcPending
	if kg != 0 {
		goto a
	}
	kh = *(*int32)(unsafe.Add(a, uint32(c)+128))
	bR = *(*int32)(unsafe.Add(a, uint32(l2)))
	if bR != 0 {
		goto cr
	}
	bT = T
cs:
	m.StepsLeft = b - 1
	kj = Fn5017(m, l2, bT, 0)
	a = m.M
	b = m.StepsLeft
	kk = m.ExcPending
	if kk != 0 {
		goto a
	}
	fd = *(*int32)(unsafe.Add(a, uint32(l2)))
	kl = *(*int32)(unsafe.Add(a, uint32(fd)+12))
	fe = bT
	ff = fd
	fg = kl
ct:
	if T != 0 {
		goto cu
	}
cv:
	km = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(km)+12)) = fe
	kn = *(*int32)(unsafe.Add(a, uint32(c)+128))
	m.StepsLeft = b - 1
	Fn4936(m, kn)
	a = m.M
	b = m.StepsLeft
	ko = m.ExcPending
	if ko != 0 {
		goto a
	}
	goto bZ
co:
	bP = 1
	goto cq
cr:
	fc = *(*int32)(unsafe.Add(a, uint32(bR)+12))
	bS = fc + T
	ki = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if uint32(bS) < uint32(ki) {
		fe = bS
		ff = bR
		fg = fc
		goto ct
	}
	bT = bS
	goto cs
cu:
	base.MemoryCopy(m, ff+fg+16, kh, T)
	goto cv
b0:
	if n == 0 {
		goto cw
	}
	fh = *(*int32)(unsafe.Add(a, uint32(n)+12))
	bU = fh + 16
	ks = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if uint32(bU) < uint32(ks) {
		fj = bU
		fk = n
		fl = fh
		goto cx
	}
	bV = bU
cy:
	m.StepsLeft = b - 1
	kt = Fn5017(m, l2, bV, 0)
	a = m.M
	b = m.StepsLeft
	ku = m.ExcPending
	if ku != 0 {
		goto a
	}
	fi = *(*int32)(unsafe.Add(a, uint32(l2)))
	kv = *(*int32)(unsafe.Add(a, uint32(fi)+12))
	fj = bV
	fk = fi
	fl = kv
cx:
	fm = fk + fl
	na = *(*int64)(unsafe.Add(a, _consts[19]))
	*(*int64)(unsafe.Add(a, uint32(fm)+24)) = na
	nb = *(*int64)(unsafe.Add(a, _consts[20]))
	*(*int64)(unsafe.Add(a, uint32(fm)+16)) = nb
	kw = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(kw)+12)) = fj
	if d == 0 {
		goto d
	}
	if V == 0 {
		goto cd
	}
	goto f
cw:
	bV = 16
	goto cy
b1:
	bX = 1
	goto b3
b4:
	fp = *(*int32)(unsafe.Add(a, uint32(bZ)+12))
	b0 = fp + W
	kE = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if uint32(b0) < uint32(kE) {
		fr = b0
		fs = bZ
		ft = fp
		goto b6
	}
	b1 = b0
	goto b5
b7:
	fu = 16
	base.MemoryCopy(m, fs+ft+fu, fo+fu, W)
	goto b8
b9:
	kJ = *(*int32)(unsafe.Add(a, uint32(i)))
	b2 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if b2 == 0 {
		goto cz
	}
	fv = *(*int32)(unsafe.Add(a, uint32(b2)+12))
	b3 = fv + 2
	kK = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if uint32(b3) < uint32(kK) {
		fx = b2
		fy = b3
		fz = fv
		goto cA
	}
	b4 = b3
cB:
	m.StepsLeft = b - 1
	kL = Fn5017(m, l2, b4, 0)
	a = m.M
	b = m.StepsLeft
	kM = m.ExcPending
	if kM != 0 {
		goto a
	}
	fw = *(*int32)(unsafe.Add(a, uint32(l2)))
	kN = *(*int32)(unsafe.Add(a, uint32(fw)+12))
	fx = fw
	fy = b4
	fz = kN
cA:
	kO = 14906
	*(*uint16)(unsafe.Add(a, uint32(fx+fz)+16)) = uint16(kO)
	kP = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(kP)+12)) = fy
	fA = *(*int32)(unsafe.Add(a, uint32(kJ)+32))
	X = *(*int32)(unsafe.Add(a, uint32(fA)+12))
	b5 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if b5 != 0 {
		goto cC
	}
	b7 = X
cD:
	m.StepsLeft = b - 1
	kR = Fn5017(m, l2, b7, 0)
	a = m.M
	b = m.StepsLeft
	kS = m.ExcPending
	if kS != 0 {
		goto a
	}
	fC = *(*int32)(unsafe.Add(a, uint32(l2)))
	kT = *(*int32)(unsafe.Add(a, uint32(fC)+12))
	fD = b7
	fE = fC
	fF = kT
cE:
	if X != 0 {
		goto cF
	}
cG:
	kU = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(kU)+12)) = fD
	if d != 0 {
		goto f
	}
	goto d
cz:
	b4 = 2
	goto cB
cC:
	fB = *(*int32)(unsafe.Add(a, uint32(b5)+12))
	b6 = fB + X
	kQ = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if uint32(b6) < uint32(kQ) {
		fD = b6
		fE = b5
		fF = fB
		goto cE
	}
	b7 = b6
	goto cD
cF:
	fG = 16
	base.MemoryCopy(m, fE+fF+fG, fA+fG, X)
	goto cG
ca:
	ca = 21
	goto cc
cf:
	u = t
	v = j
	cd = j + 16
	ce = t + 1
	w = fO
	goto n
h:
	j = cd
	t = ce
	cc = cc - 1
	fO = w
	goto ce
q:
	m.StepsLeft = b - 1
	Fn4570(m, d)
	a = m.M
	b = m.StepsLeft
	mA = m.ExcPending
	if mA != 0 {
		goto a
	}
	goto e
o:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = fM
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = 32
	m.StepsLeft = b - 1
	aa = Fn4450(m, c+128, 0, 8761970, c+80)
	a = m.M
	b = m.StepsLeft
	lo = m.ExcPending
	if lo != 0 {
		goto a
	}
	lp = *(*int32)(unsafe.Add(a, uint32(c)+128))
	cf = *(*int32)(unsafe.Add(a, uint32(l2)))
	if cf != 0 {
		goto cH
	}
	ch = aa
cI:
	m.StepsLeft = b - 1
	lr = Fn5017(m, l2, ch, 0)
	a = m.M
	b = m.StepsLeft
	ls = m.ExcPending
	if ls != 0 {
		goto a
	}
	fY = *(*int32)(unsafe.Add(a, uint32(l2)))
	lt = *(*int32)(unsafe.Add(a, uint32(fY)+12))
	fZ = ch
	f0 = fY
	f1 = lt
cJ:
	if aa != 0 {
		goto cK
	}
cL:
	lu = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(lu)+12)) = fZ
	lv = *(*int32)(unsafe.Add(a, uint32(c)+128))
	m.StepsLeft = b - 1
	Fn4936(m, lv)
	a = m.M
	b = m.StepsLeft
	lw = m.ExcPending
	if lw != 0 {
		goto a
	}
	if w != 0 {
		goto cM
	}
	if u < 0 {
		goto cN
	}
	l3 = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+159)) = uint8(l3)
	ad = u
	ge = fN
cO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cv = ge - 1
	gf = 10
	gg = base.I32_div_u_s(ad, gf)
	l4 = ad - gg*gf | 48
	*(*uint8)(unsafe.Add(a, uint32(cv))) = uint8(l4)
	if 9 < uint32(ad) {
		ad = gg
		ge = cv
		goto cO
	}
	cw = cv
cP:
	ae = fN - cw
	cx = *(*int32)(unsafe.Add(a, uint32(l2)))
	if cx != 0 {
		goto cQ
	}
	cz = ae
cR:
	m.StepsLeft = b - 1
	l6 = Fn5017(m, l2, cz, 0)
	a = m.M
	b = m.StepsLeft
	l7 = m.ExcPending
	if l7 != 0 {
		goto a
	}
	gi = *(*int32)(unsafe.Add(a, uint32(l2)))
	l8 = *(*int32)(unsafe.Add(a, uint32(gi)+12))
	gj = cz
	gk = gi
	gl = l8
cS:
	if ae != 0 {
		goto cT
	}
cU:
	l9 = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l9)+12)) = gj
i:
	cA = *(*int32)(unsafe.Add(a, uint32(l2)))
	if cA == 0 {
		goto cV
	}
	gm = *(*int32)(unsafe.Add(a, uint32(cA)+12))
	cB = gm + 4
	ma = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if uint32(cB) < uint32(ma) {
		gp = cA
		gq = cB
		gr = gm
		goto cW
	}
	cC = cB
cX:
	m.StepsLeft = b - 1
	mb = Fn5017(m, l2, cC, 0)
	a = m.M
	b = m.StepsLeft
	mc = m.ExcPending
	if mc != 0 {
		goto a
	}
	gn = *(*int32)(unsafe.Add(a, uint32(l2)))
	md = *(*int32)(unsafe.Add(a, uint32(gn)+12))
	gp = gn
	gq = cC
	gr = md
cW:
	*(*int32)(unsafe.Add(a, uint32(gp+gr)+16)) = 540949792
	me = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(me)+12)) = gq
	m.StepsLeft = b - 1
	mf = Fn1912(m, Z, fM, l2)
	a = m.M
	b = m.StepsLeft
	mg = m.ExcPending
	if mg != 0 {
		goto a
	}
	cD = *(*int32)(unsafe.Add(a, uint32(l2)))
	if cD == 0 {
		goto cY
	}
	mh = *(*int32)(unsafe.Add(a, uint32(cD)+12))
	cE = mh + 1
	mi = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if uint32(cE) < uint32(mi) {
		cG = cE
		gs = cD
		goto cZ
	}
	cF = cE
c0:
	m.StepsLeft = b - 1
	mj = Fn5017(m, l2, cF, 0)
	a = m.M
	b = m.StepsLeft
	mk = m.ExcPending
	if mk != 0 {
		goto a
	}
	ml = *(*int32)(unsafe.Add(a, uint32(l2)))
	cG = cF
	gs = ml
cZ:
	mm = 44
	*(*uint8)(unsafe.Add(a, uint32(cG+gs+15))) = uint8(mm)
	mn = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(mn)+12)) = cG
	cH = *(*int32)(unsafe.Add(a, uint32(l2)))
	if cH == 0 {
		goto c1
	}
	mo = *(*int32)(unsafe.Add(a, uint32(cH)+12))
	cI = mo + 1
	mp = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if uint32(cI) < uint32(mp) {
		cK = cI
		gt = cH
		goto c2
	}
	cJ = cI
c3:
	m.StepsLeft = b - 1
	mq = Fn5017(m, l2, cJ, 0)
	a = m.M
	b = m.StepsLeft
	mr = m.ExcPending
	if mr != 0 {
		goto a
	}
	ms = *(*int32)(unsafe.Add(a, uint32(l2)))
	cK = cJ
	gt = ms
c2:
	mt = 10
	*(*uint8)(unsafe.Add(a, uint32(cK+gt+15))) = uint8(mt)
	mu = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(mu)+12)) = cK
	if c+104 == Z {
		goto c4
	}
c5:
	if mf != -1 {
		goto h
	}
	if f != 0 {
		goto c6
	}
	mx = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = mx & -33
c7:
	my = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if my&64 != 0 {
		goto e
	}
	mz = *(*int32)(unsafe.Add(a, uint32(d)))
	gu = mz - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = gu
	if gu != 0 {
		goto e
	}
	goto q
cg:
	k6 = *(*int32)(unsafe.Add(a, uint32(Y)+36))
	k7 = *(*int32)(unsafe.Add(a, uint32(k6)))
	if k7 == 0 {
		goto h
	}
	goto ch
ci:
	base.MemoryCopy(m, fU, fT, x)
	goto cj
ck:
	lk = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = lk & -65
	goto cl
cH:
	fX = *(*int32)(unsafe.Add(a, uint32(cf)+12))
	cg = fX + aa
	lq = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if uint32(cg) < uint32(lq) {
		fZ = cg
		f0 = cf
		f1 = fX
		goto cJ
	}
	ch = cg
	goto cI
cK:
	base.MemoryCopy(m, f0+f1+16, lp, aa)
	goto cL
cM:
	m.StepsLeft = b - 1
	lx = Fn4773(m, w, c+128, c+124, c+120)
	a = m.M
	b = m.StepsLeft
	ly = m.ExcPending
	if ly != 0 {
		goto a
	}
	lz = *(*int32)(unsafe.Add(a, uint32(c)+124))
	lA = *(*int32)(unsafe.Add(a, uint32(c)+120))
	m.StepsLeft = b - 1
	o = Fn1644(m, lz, lA, 8774632, 2)
	a = m.M
	b = m.StepsLeft
	lB = m.ExcPending
	if lB != 0 {
		goto a
	}
	ci = *(*int32)(unsafe.Add(a, uint32(l2)))
	if ci == 0 {
		goto c8
	}
	lC = *(*int32)(unsafe.Add(a, uint32(ci)+12))
	cj = lC + 1
	lD = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if uint32(cj) < uint32(lD) {
		cl = cj
		f2 = ci
		goto c9
	}
	ck = cj
da:
	m.StepsLeft = b - 1
	lE = Fn5017(m, l2, ck, 0)
	a = m.M
	b = m.StepsLeft
	lF = m.ExcPending
	if lF != 0 {
		goto a
	}
	lG = *(*int32)(unsafe.Add(a, uint32(l2)))
	cl = ck
	f2 = lG
c9:
	lH = 39
	*(*uint8)(unsafe.Add(a, uint32(cl+f2+15))) = uint8(lH)
	lI = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(lI)+12)) = cl
	ab = *(*int32)(unsafe.Add(a, uint32(o)+12))
	cm = *(*int32)(unsafe.Add(a, uint32(l2)))
	if cm != 0 {
		goto db
	}
	co = ab
dc:
	m.StepsLeft = b - 1
	lK = Fn5017(m, l2, co, 0)
	a = m.M
	b = m.StepsLeft
	lL = m.ExcPending
	if lL != 0 {
		goto a
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(l2)))
	lM = *(*int32)(unsafe.Add(a, uint32(f4)+12))
	f5 = co
	f6 = f4
	f7 = lM
dd:
	if ab != 0 {
		goto de
	}
df:
	lN = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(lN)+12)) = f5
	cp = *(*int32)(unsafe.Add(a, uint32(l2)))
	if cp == 0 {
		goto dg
	}
	lO = *(*int32)(unsafe.Add(a, uint32(cp)+12))
	cq = lO + 1
	lP = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if uint32(cq) < uint32(lP) {
		cs = cq
		f9 = cp
		goto dh
	}
	cr = cq
di:
	m.StepsLeft = b - 1
	lQ = Fn5017(m, l2, cr, 0)
	a = m.M
	b = m.StepsLeft
	lR = m.ExcPending
	if lR != 0 {
		goto a
	}
	lS = *(*int32)(unsafe.Add(a, uint32(l2)))
	cs = cr
	f9 = lS
dh:
	lT = 39
	*(*uint8)(unsafe.Add(a, uint32(cs+f9+15))) = uint8(lT)
	lU = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(lU)+12)) = cs
	lV = int32(*(*uint8)(unsafe.Add(a, uint32(o)+4)))
	if lV&64 != 0 {
		goto i
	}
	lW = *(*int32)(unsafe.Add(a, uint32(o)))
	ga = lW - 1
	*(*int32)(unsafe.Add(a, uint32(o))) = ga
	if ga != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn4936(m, o)
	a = m.M
	b = m.StepsLeft
	lX = m.ExcPending
	if lX != 0 {
		goto a
	}
	goto i
c8:
	ck = 1
	goto da
db:
	f3 = *(*int32)(unsafe.Add(a, uint32(cm)+12))
	cn = f3 + ab
	lJ = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if uint32(cn) < uint32(lJ) {
		f5 = cn
		f6 = cm
		f7 = f3
		goto dd
	}
	co = cn
	goto dc
de:
	f8 = 16
	base.MemoryCopy(m, f6+f7+f8, o+f8, ab)
	goto df
dg:
	cr = 1
	goto di
cN:
	gb = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+159)) = uint8(gb)
	ac = gb - u
	ct = c + 158
dj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gc = 10
	gd = base.I32_div_u_s(ac, gc)
	lY = ac - gd*gc | 48
	*(*uint8)(unsafe.Add(a, uint32(ct))) = uint8(lY)
	cu = ct - 1
	if 9 < uint32(ac) {
		ac = gd
		ct = cu
		goto dj
	}
	lZ = 45
	*(*uint8)(unsafe.Add(a, uint32(cu))) = uint8(lZ)
	cw = cu
	goto cP
cQ:
	gh = *(*int32)(unsafe.Add(a, uint32(cx)+12))
	cy = gh + ae
	l5 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if uint32(cy) < uint32(l5) {
		gj = cy
		gk = cx
		gl = gh
		goto cS
	}
	cz = cy
	goto cR
cT:
	base.MemoryCopy(m, gk+gl+16, cw, ae)
	goto cU
cV:
	cC = 4
	goto cX
cY:
	cF = 1
	goto c0
c1:
	cJ = 1
	goto c3
c4:
	m.StepsLeft = b - 1
	Fn4652(m, Z)
	a = m.M
	b = m.StepsLeft
	mv = m.ExcPending
	if mv != 0 {
		goto a
	}
	goto c5
c6:
	mw = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = mw & -65
	goto c7
B:
	cN = 4
	goto D
E:
	mK = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = mK & -65
	goto F
G:
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = 32
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = l1 - 1
	m.StepsLeft = b - 1
	af = Fn4450(m, c+128, 0, 8761970, c - -64)
	a = m.M
	b = m.StepsLeft
	mM = m.ExcPending
	if mM != 0 {
		goto a
	}
	mN = *(*int32)(unsafe.Add(a, uint32(c)+128))
	cO = *(*int32)(unsafe.Add(a, uint32(l2)))
	if cO != 0 {
		goto dk
	}
	cQ = af
dl:
	m.StepsLeft = b - 1
	mP = Fn5017(m, l2, cQ, 0)
	a = m.M
	b = m.StepsLeft
	mQ = m.ExcPending
	if mQ != 0 {
		goto a
	}
	gC = *(*int32)(unsafe.Add(a, uint32(l2)))
	mR = *(*int32)(unsafe.Add(a, uint32(gC)+12))
	gD = cQ
	gE = gC
	gF = mR
dm:
	if af != 0 {
		goto dn
	}
do:
	mS = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(mS)+12)) = gD
	mT = *(*int32)(unsafe.Add(a, uint32(c)+128))
	m.StepsLeft = b - 1
	Fn4936(m, mT)
	a = m.M
	b = m.StepsLeft
	mU = m.ExcPending
	if mU != 0 {
		goto a
	}
	goto H
dk:
	gB = *(*int32)(unsafe.Add(a, uint32(cO)+12))
	cP = gB + af
	mO = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if uint32(cP) < uint32(mO) {
		gD = cP
		gE = cO
		gF = gB
		goto dm
	}
	cQ = cP
	goto dl
dn:
	base.MemoryCopy(m, gE+gF+16, mN, af)
	goto do
I:
	cS = *(*int32)(unsafe.Add(a, uint32(l2)))
	if cS == 0 {
		goto dp
	}
	mW = *(*int32)(unsafe.Add(a, uint32(cS)+12))
	cT = mW + 1
	mX = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if uint32(cT) < uint32(mX) {
		cV = cT
		gG = cS
		goto dq
	}
	cU = cT
dr:
	m.StepsLeft = b - 1
	mY = Fn5017(m, l2, cU, 0)
	a = m.M
	b = m.StepsLeft
	mZ = m.ExcPending
	if mZ != 0 {
		goto a
	}
	m0 = *(*int32)(unsafe.Add(a, uint32(l2)))
	cV = cU
	gG = m0
dq:
	m1 = 41
	*(*uint8)(unsafe.Add(a, uint32(cV+gG+15))) = uint8(m1)
	m2 = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(m2)+12)) = cV
	e = cR
	goto b
dp:
	cU = 1
	goto dr
J:
	cY = 2
	goto L
}
func Fn4638(m *base.Module) int32 {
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
	i2 = *(*int32)(unsafe.Add(a, _consts[21]))
	m.StepsLeft = b - 1
	e6 = Fn17498(m, i2, 1, be+e5)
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
	i3 = *(*int32)(unsafe.Add(a, _consts[22]))
	if i3 == 0 {
		goto k
	}
	i4 = int32(*(*uint8)(unsafe.Add(a, _consts[23])))
	if i4&1 != 0 {
		goto k
	}
	e7 = 13434448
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
	je = *(*int32)(unsafe.Add(a, _consts[24]))
	if 524288 <= uint32(je) {
		goto aj
	}
	jn = 13433592
	jo = *(*int32)(unsafe.Add(a, _consts[25]))
	cH = 2
	fk = jo + fg<<(uint(cH)%32)
	jp = 13433600
	jq = *(*int32)(unsafe.Add(a, _consts[26]))
	fl = 1
	*(*int32)(unsafe.Add(a, uint32(fk))) = jq<<(uint(cH)%32) | fl
	jr = 13433616
	js = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, _consts[22])) = js - fl
	jt = *(*int32)(unsafe.Add(a, _consts[25]))
	*(*int32)(unsafe.Add(a, _consts[26])) = (fk - jt) >> (uint(cH) % 32)
d:
	cB = cB + 1
	cC = cC + 12
	goto ai
ad:
	*(*int32)(unsafe.Add(a, _consts[27])) = e6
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
	ju = *(*int32)(unsafe.Add(a, _consts[22]))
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
	hZ = *(*int32)(unsafe.Add(a, _consts[24]))
	eU = *(*int32)(unsafe.Add(a, _consts[22]))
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
	Fn4643(m)
	a = m.M
	b = m.StepsLeft
	nN = m.ExcPending
	if nN != 0 {
		goto a
	}
	nO = 1
	*(*uint8)(unsafe.Add(a, _consts[23])) = uint8(nO)
	ia = 13434448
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
	*(*uint8)(unsafe.Add(a, _consts[23])) = uint8(n0)
	iV = 0
	*(*int64)(unsafe.Add(a, uint32(J)+16)) = iV
	*(*int64)(unsafe.Add(a, uint32(J)+8)) = iV
	in = 8
	e2 = J + in
	n1 = m.G0
	cv = n1 - 16
	m.G0 = cv
	n2 = *(*int32)(unsafe.Add(a, _consts[21]))
	m.StepsLeft = b - 1
	io = Fn17498(m, n2, 1, cv+in)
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
	n3 = 13433640
	op = *(*int64)(unsafe.Add(a, _consts[28]))
	oq = int64(*(*int32)(unsafe.Add(a, uint32(J)+16)))
	or = *(*int64)(unsafe.Add(a, uint32(J)+8))
	*(*int64)(unsafe.Add(a, _consts[28])) = op + (oq + (or*1000000000 + iU))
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
	jf = *(*int32)(unsafe.Add(a, _consts[25]))
	cE = jf + fg<<2
	jg = *(*int32)(unsafe.Add(a, uint32(cE)))
	if jg&-4 != ai {
		goto av
	}
	cG = cE
aw:
	ji = 13433600
	jj = *(*int32)(unsafe.Add(a, _consts[26]))
	fi = 2
	fj = 1
	*(*int32)(unsafe.Add(a, uint32(cG))) = jj<<(uint(fi)%32) | fj
	jk = 13433616
	jl = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, _consts[22])) = jl - fj
	jm = *(*int32)(unsafe.Add(a, _consts[25]))
	*(*int32)(unsafe.Add(a, _consts[26])) = (cG - jm) >> (uint(fi) % 32)
	goto d
av:
	cF = cE
ax:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fh = cF + 2097152
	jh = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[29])))
	if ai != jh&-4 {
		cF = fh
		goto ax
	}
	cG = fh
	goto aw
A:
	n4 = 13433640
	os = *(*int64)(unsafe.Add(a, _consts[28]))
	ot = int64(*(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[30]))))
	ou = *(*int64)(unsafe.Add(a, uint32(cw)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, _consts[28])) = os + (ot + (ou*1000000000 + iZ))
	ip = cw
	iq = 0
	goto au
al:
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 0
	jv = int32(*(*uint8)(unsafe.Add(a, _consts[23])))
	if jv == 1 {
		goto ay
	}
	cL = 1
	*(*uint8)(unsafe.Add(a, _consts[23])) = uint8(cL)
	jy = 13433620
	jz = *(*int32)(unsafe.Add(a, _consts[32]))
	*(*int32)(unsafe.Add(a, _consts[32])) = jz + cL
	fn = *(*int32)(unsafe.Add(a, _consts[24]))
	cM = *(*int32)(unsafe.Add(a, _consts[22]))
	if fn != cM+cL {
		goto az
	}
aA:
	fx = *(*int32)(unsafe.Add(a, _consts[25]))
	jD = *(*int32)(unsafe.Add(a, _consts[24]))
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
	dk = *(*int32)(unsafe.Add(a, _consts[24]))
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
	ko = *(*int32)(unsafe.Add(a, _consts[25]))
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
	Fn4641(m, kp, d+8)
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
	*(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[30]))) = iv
	*(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[31]))) = iv
	jw = m.G0
	bf = jw - 16
	m.G0 = bf
	jx = *(*int32)(unsafe.Add(a, _consts[21]))
	m.StepsLeft = b - 1
	fm = Fn17498(m, jx, 1, bf+8)
	a = m.M
	b = m.StepsLeft
	if fm != 0 {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[33]))) = 0
	iw = *(*int64)(unsafe.Add(a, uint32(bf)+8))
	ix = 1000000000
	iy = base.I64_div_u_s(iw, ix)
	*(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[31]))) = iy
	n8 = iw - iy*ix
	*(*uint32)(unsafe.Add(a, uint32(d)+uint32(_consts[30]))) = uint32(n8)
aF:
	m.G0 = bf + 16
	cw = d
	iZ = cx
	goto A
aE:
	*(*int32)(unsafe.Add(a, _consts[27])) = fm
	goto aF
az:
	if cM != 0 {
		goto aG
	}
	fw = 1
aH:
	*(*int32)(unsafe.Add(a, _consts[24])) = fw
	*(*int32)(unsafe.Add(a, _consts[26])) = 0
	goto aA
aG:
	bg = *(*int32)(unsafe.Add(a, _consts[25]))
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
	jC = *(*int32)(unsafe.Add(a, _consts[22]))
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
	Fn4608(m, p, d+4104, d+4124)
	a = m.M
	b = m.StepsLeft
	jG = m.ExcPending
	if jG != 0 {
		goto a
	}
	jH = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[31])))
	jI = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[34])))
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
	c4 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[31])))
	c5 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[34])))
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
	jL = Fn4640(m, K)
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
	Fn4607(m, p, d+4104, d+4124)
	a = m.M
	b = m.StepsLeft
	jO = m.ExcPending
	if jO != 0 {
		goto a
	}
	jP = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[31])))
	jQ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[34])))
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
	jT = Fn4640(m, N)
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
	jZ = Fn4640(m, Q)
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
	ka = Fn4640(m, bs)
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
	ki = Fn4640(m, bz)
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
	kr = *(*int32)(unsafe.Add(a, _consts[22]))
	ks = *(*int32)(unsafe.Add(a, _consts[26]))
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
	f4 = *(*int32)(unsafe.Add(a, _consts[24]))
	dv = *(*int32)(unsafe.Add(a, _consts[22]))
	if f4 != dv+1 {
		goto bo
	}
bp:
	ge = 0
	kw = *(*int32)(unsafe.Add(a, _consts[24]))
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
	lp = *(*int32)(unsafe.Add(a, _consts[22]))
	if lp != 0 {
		goto bs
	}
	m.StepsLeft = b - 1
	Fn4644(m, c+8)
	a = m.M
	b = m.StepsLeft
	nd = m.ExcPending
	if nd != 0 {
		goto a
	}
	ne = 0
	*(*uint8)(unsafe.Add(a, _consts[23])) = uint8(ne)
	J = c
	h9 = gg
	iU = cy
	goto ap
aD:
	kk = *(*int32)(unsafe.Add(a, _consts[24]))
	dn = dk
	do = dk << 2
	aB = kk
bt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fT = *(*int32)(unsafe.Add(a, _consts[25]))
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
	Fn4641(m, kl, d+8)
	a = m.M
	b = m.StepsLeft
	km = m.ExcPending
	if km != 0 {
		goto a
	}
	kn = *(*int32)(unsafe.Add(a, _consts[24]))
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
	*(*int32)(unsafe.Add(a, _consts[22])) = f2
	f3 = aC >> (uint(f0) % 32)
	*(*int32)(unsafe.Add(a, _consts[26])) = f3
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
	*(*int32)(unsafe.Add(a, _consts[24])) = gd
	*(*int32)(unsafe.Add(a, _consts[26])) = 0
	goto bp
bu:
	bF = *(*int32)(unsafe.Add(a, _consts[25]))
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
	kv = *(*int32)(unsafe.Add(a, _consts[22]))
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
	kz = *(*int32)(unsafe.Add(a, _consts[25]))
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
	Fn4642(m, g)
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
	Fn4609(m, g, c+4124, c+4104)
	a = m.M
	b = m.StepsLeft
	kH = m.ExcPending
	if kH != 0 {
		goto a
	}
	kI = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[34])))
	kJ = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[31])))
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
	Fn4642(m, g)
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
	dK = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[34])))
	dL = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[31])))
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
	kM = Fn4640(m, C)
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
	Fn4607(m, g, c+4124, c+4104)
	a = m.M
	b = m.StepsLeft
	kP = m.ExcPending
	if kP != 0 {
		goto a
	}
	kQ = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[34])))
	kR = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[31])))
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
	kU = Fn4640(m, E)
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
	Fn4642(m, F)
	a = m.M
	b = m.StepsLeft
	kY = m.ExcPending
	if kY != 0 {
		goto a
	}
	goto b2
b4:
	m.StepsLeft = b - 1
	k1 = Fn4640(m, V)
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
	ld = Fn4640(m, bX)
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
	lm = Fn4640(m, b6)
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
	Fn4644(m, f+8)
	a = m.M
	b = m.StepsLeft
	nf = m.ExcPending
	if nf != 0 {
		goto a
	}
	iM = 0
	*(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[30]))) = iM
	*(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[31]))) = iM
	ng = m.G0
	co = ng - 16
	m.G0 = co
	nh = *(*int32)(unsafe.Add(a, _consts[21]))
	m.StepsLeft = b - 1
	hI = Fn17498(m, nh, 1, co+8)
	a = m.M
	b = m.StepsLeft
	if hI != 0 {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[33]))) = 0
	iN = *(*int64)(unsafe.Add(a, uint32(co)+8))
	iO = 1000000000
	iP = base.I64_div_u_s(iN, iO)
	*(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[31]))) = iP
	oh = iN - iP*iO
	*(*uint32)(unsafe.Add(a, uint32(f)+uint32(_consts[30]))) = uint32(oh)
cd:
	m.G0 = co + 16
	oi = int64(*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[30]))))
	oj = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[31])))
	eN = 4
	eO = a0 - 1
ce:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hJ = *(*int32)(unsafe.Add(a, _consts[25]))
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
	a0 = *(*int32)(unsafe.Add(a, _consts[24]))
	if bJ == 0 {
		f = c
		hG = ky
		hH = gf
		eM = aF
		iL = cy
		goto S
	}
	gJ = *(*int32)(unsafe.Add(a, _consts[25]))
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
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[30]))) = iz
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[31]))) = iz
	mt = m.G0
	ck = mt - 16
	m.G0 = ck
	mu = *(*int32)(unsafe.Add(a, _consts[21]))
	m.StepsLeft = b - 1
	hn = Fn17498(m, mu, 1, ck+8)
	a = m.M
	b = m.StepsLeft
	if hn != 0 {
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[33]))) = 0
	iA = *(*int64)(unsafe.Add(a, uint32(ck)+8))
	iB = 1000000000
	iC = base.I64_div_u_s(iA, iB)
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[31]))) = iC
	n9 = iA - iC*iB
	*(*uint32)(unsafe.Add(a, uint32(c)+uint32(_consts[30]))) = uint32(n9)
cq:
	m.G0 = ck + 16
	oa = int64(*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[30]))))
	ob = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[31])))
	mv = *(*int32)(unsafe.Add(a, _consts[35]))
	if mv == 0 {
		goto cr
	}
	mC = m.G0
	t = mC - 16
	m.G0 = t
	*(*int32)(unsafe.Add(a, _consts[36])) = 1
	mD = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int32)(unsafe.Add(a, _consts[37])) = mD
	a8 = *(*int32)(unsafe.Add(a, _consts[38]))
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = 0
	mE = *(*int32)(unsafe.Add(a, _consts[8]))
	m.StepsLeft = b - 1
	Fn4645(m, t+12)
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
	ht = *(*int32)(unsafe.Add(a, _consts[35]))
	if ht != 0 {
		goto ct
	}
cu:
	mL = *(*int32)(unsafe.Add(a, _consts[39]))
	*(*int32)(unsafe.Add(a, uint32(a8)+104)) = mL
	*(*int32)(unsafe.Add(a, _consts[35])) = a8
	cz = 0
	*(*int64)(unsafe.Add(a, uint32(u))) = cz
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = cz
	*(*int64)(unsafe.Add(a, uint32(u)+16)) = cz
	*(*int64)(unsafe.Add(a, uint32(u)+24)) = cz
	mM = *(*int32)(unsafe.Add(a, uint32(a8)+108))
	*(*int32)(unsafe.Add(a, uint32(u))) = mM
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = 1
	m.StepsLeft = b - 1
	Fn272(m, u)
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
	Fn4609(m, h, c+4124, c+4104)
	a = m.M
	b = m.StepsLeft
	lI = m.ExcPending
	if lI != 0 {
		goto a
	}
	lJ = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[34])))
	lK = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[31])))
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
	lq = *(*int32)(unsafe.Add(a, _consts[24]))
	if 524288 <= uint32(lq) {
		goto cN
	}
	lz = 13433592
	lA = *(*int32)(unsafe.Add(a, _consts[25]))
	ed = 2
	gT = lA + gP<<(uint(ed)%32)
	lB = 13433600
	lC = *(*int32)(unsafe.Add(a, _consts[26]))
	gU = 1
	*(*int32)(unsafe.Add(a, uint32(gT))) = lC<<(uint(ed)%32) | gU
	lD = 13433616
	lE = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, _consts[22])) = lE - gU
	lF = *(*int32)(unsafe.Add(a, _consts[25]))
	*(*int32)(unsafe.Add(a, _consts[26])) = (gT - lF) >> (uint(ed) % 32)
cO:
	goto cw
cN:
	lr = *(*int32)(unsafe.Add(a, _consts[25]))
	ea = lr + gP<<2
	ls = *(*int32)(unsafe.Add(a, uint32(ea)))
	if ls&-4 != h {
		goto cP
	}
	ec = ea
cQ:
	lu = 13433600
	lv = *(*int32)(unsafe.Add(a, _consts[26]))
	gR = 2
	gS = 1
	*(*int32)(unsafe.Add(a, uint32(ec))) = lv<<(uint(gR)%32) | gS
	lw = 13433616
	lx = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, _consts[22])) = lx - gS
	ly = *(*int32)(unsafe.Add(a, _consts[25]))
	*(*int32)(unsafe.Add(a, _consts[26])) = (ec - ly) >> (uint(gR) % 32)
	goto cO
cP:
	eb = ea
cR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gQ = eb + 2097152
	lt = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[29])))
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
	gY = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[34])))
	gZ = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[31])))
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
	lW = *(*int32)(unsafe.Add(a, _consts[24]))
	if 524288 <= uint32(lW) {
		goto cU
	}
	l5 = 13433592
	l6 = *(*int32)(unsafe.Add(a, _consts[25]))
	er = 2
	g8 = l6 + g4<<(uint(er)%32)
	l7 = 13433600
	l8 = *(*int32)(unsafe.Add(a, _consts[26]))
	g9 = 1
	*(*int32)(unsafe.Add(a, uint32(g8))) = l8<<(uint(er)%32) | g9
	l9 = 13433616
	ma = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, _consts[22])) = ma - g9
	mb = *(*int32)(unsafe.Add(a, _consts[25]))
	*(*int32)(unsafe.Add(a, _consts[26])) = (g8 - mb) >> (uint(er) % 32)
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
	lN = Fn4640(m, a2)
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
	lU = Fn4640(m, ad)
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
	lX = *(*int32)(unsafe.Add(a, _consts[25]))
	eo = lX + g4<<2
	lY = *(*int32)(unsafe.Add(a, uint32(eo)))
	if lY&-4 != r {
		goto c2
	}
	eq = eo
c3:
	l0 = 13433600
	l1 = *(*int32)(unsafe.Add(a, _consts[26]))
	g6 = 2
	g7 = 1
	*(*int32)(unsafe.Add(a, uint32(eq))) = l1<<(uint(g6)%32) | g7
	l2 = 13433616
	l3 = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, _consts[22])) = l3 - g7
	l4 = *(*int32)(unsafe.Add(a, _consts[25]))
	*(*int32)(unsafe.Add(a, _consts[26])) = (eq - l4) >> (uint(g6) % 32)
	goto cV
c2:
	ep = eo
c4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g5 = ep + 2097152
	lZ = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[29])))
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
	ml = Fn4640(m, cf)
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
	mr = Fn4640(m, cj)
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
	*(*int32)(unsafe.Add(a, _consts[27])) = hn
	goto cq
Z:
	iD = 0
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[30]))) = iD
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[31]))) = iD
	m1 = m.G0
	cm = m1 - 16
	m.G0 = cm
	m2 = *(*int32)(unsafe.Add(a, _consts[21]))
	m.StepsLeft = b - 1
	hA = Fn17498(m, m2, 1, cm+8)
	a = m.M
	b = m.StepsLeft
	if hA != 0 {
		goto db
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[33]))) = 0
	iE = *(*int64)(unsafe.Add(a, uint32(cm)+8))
	iF = 1000000000
	iG = base.I64_div_u_s(iE, iF)
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[31]))) = iG
	oc = iE - iG*iF
	*(*uint32)(unsafe.Add(a, uint32(c)+uint32(_consts[30]))) = uint32(oc)
dc:
	m.G0 = cm + 16
	m3 = 13433648
	od = *(*int64)(unsafe.Add(a, _consts[40]))
	oe = int64(*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[30]))))
	of = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, _consts[40])) = od + (oe - oa + (of-ob)*1000000000)
	hB = 1
	m4 = int32(*(*uint8)(unsafe.Add(a, _consts[41])))
	if m4 != hB {
		f = c
		hG = hB
		hH = gf
		eM = cb
		iL = cy
		goto S
	}
	m.StepsLeft = b - 1
	Fn4643(m)
	a = m.M
	b = m.StepsLeft
	m5 = m.ExcPending
	if m5 != 0 {
		goto a
	}
	iH = 0
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[30]))) = iH
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[31]))) = iH
	m6 = m.G0
	cn = m6 - 16
	m.G0 = cn
	m7 = *(*int32)(unsafe.Add(a, _consts[21]))
	m.StepsLeft = b - 1
	hC = Fn17498(m, m7, 1, cn+8)
	a = m.M
	b = m.StepsLeft
	if hC != 0 {
		goto dd
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[33]))) = 0
	iI = *(*int64)(unsafe.Add(a, uint32(cn)+8))
	iJ = 1000000000
	iK = base.I64_div_u_s(iI, iJ)
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[31]))) = iK
	og = iI - iK*iJ
	*(*uint32)(unsafe.Add(a, uint32(c)+uint32(_consts[30]))) = uint32(og)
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
	mw = *(*int32)(unsafe.Add(a, _consts[25]))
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
	Fn4645(m, t+12)
	a = m.M
	b = m.StepsLeft
	mO = m.ExcPending
	if mO != 0 {
		goto a
	}
	mP = int32(*(*uint8)(unsafe.Add(a, _consts[42])))
	if mP != 1 {
		goto di
	}
	mQ = 13433664
	mR = *(*int32)(unsafe.Add(a, _consts[36]))
	hu = 1
	*(*int32)(unsafe.Add(a, _consts[36])) = mR + hu
	hv = 0
	*(*int32)(unsafe.Add(a, _consts[38])) = hv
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
	Fn4635(m, af)
	a = m.M
	b = m.StepsLeft
	mV = m.ExcPending
	if mV != 0 {
		goto a
	}
ab:
	m.StepsLeft = b - 1
	Fn4645(m, t+12)
	a = m.M
	b = m.StepsLeft
	mW = m.ExcPending
	if mW != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	mX = Fn4646(m)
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
	mH = Fn4646(m)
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
	*(*int32)(unsafe.Add(a, uint32(cl))) = 13434816
g:
	m.G0 = t + 16
	goto Z
dj:
	m.StepsLeft = b - 1
	Fn4374(m, af)
	a = m.M
	b = m.StepsLeft
	mT = m.ExcPending
	if mT != 0 {
		goto a
	}
	goto ab
db:
	*(*int32)(unsafe.Add(a, _consts[27])) = hA
	goto dc
dd:
	*(*int32)(unsafe.Add(a, _consts[27])) = hC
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
	*(*int32)(unsafe.Add(a, _consts[27])) = hI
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
	*(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[30]))) = iQ
	*(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[31]))) = iQ
	nE = m.G0
	cq = nE - 16
	m.G0 = cq
	nF = *(*int32)(unsafe.Add(a, _consts[21]))
	m.StepsLeft = b - 1
	hV = Fn17498(m, nF, 1, cq+8)
	a = m.M
	b = m.StepsLeft
	if hV != 0 {
		goto dn
	}
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[33]))) = 0
	iR = *(*int64)(unsafe.Add(a, uint32(cq)+8))
	iS = 1000000000
	iT = base.I64_div_u_s(iR, iS)
	*(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[31]))) = iT
	ok = iR - iT*iS
	*(*uint32)(unsafe.Add(a, uint32(f)+uint32(_consts[30]))) = uint32(ok)
do:
	m.G0 = cq + 16
	nG = 13433624
	nH = *(*int32)(unsafe.Add(a, _consts[43]))
	*(*int32)(unsafe.Add(a, _consts[43])) = nH + eM
	nI = 13433656
	ol = *(*int64)(unsafe.Add(a, _consts[44]))
	om = int64(*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[30]))))
	on = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, _consts[44])) = ol + (om - oi + (on-oj)*1000000000)
	nJ = 0
	*(*uint8)(unsafe.Add(a, _consts[23])) = uint8(nJ)
	eS = f
	hW = hG
	hX = hH
	eT = eM + gg
	e3 = iL
	goto am
cg:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = hM&-32 | 17
	m.StepsLeft = b - 1
	Fn4568(m, e)
	a = m.M
	b = m.StepsLeft
	nx = m.ExcPending
	if nx != 0 {
		goto a
	}
	goto x
ch:
	ni = *(*int32)(unsafe.Add(a, _consts[45]))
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
	ns = *(*int32)(unsafe.Add(a, _consts[45]))
	nt = *(*int32)(unsafe.Add(a, uint32(e)+8))
	nu = 13434760
	nv = *(*int32)(unsafe.Add(a, _consts[46]))
	hP = 1
	*(*int32)(unsafe.Add(a, uint32(ns+nt<<2))) = nv<<(uint(hP)%32) | hP
	nw = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, _consts[46])) = nw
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
	ny = 13433600
	nz = *(*int32)(unsafe.Add(a, _consts[26]))
	hT = 2
	hU = 1
	*(*int32)(unsafe.Add(a, uint32(cp))) = nz<<(uint(hT)%32) | hU
	nA = 13433616
	nB = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, _consts[22])) = nB - hU
	nC = *(*int32)(unsafe.Add(a, _consts[25]))
	*(*int32)(unsafe.Add(a, _consts[26])) = (eP - nC) >> (uint(hT) % 32)
	m.StepsLeft = b - 1
	Fn4936(m, hS&-4)
	a = m.M
	b = m.StepsLeft
	nD = m.ExcPending
	if nD != 0 {
		goto a
	}
	goto ds
dn:
	*(*int32)(unsafe.Add(a, _consts[27])) = hV
	goto do
an:
	if eU != 0 {
		goto dt
	}
	h8 = 1
du:
	*(*int32)(unsafe.Add(a, _consts[24])) = h8
	*(*int32)(unsafe.Add(a, _consts[26])) = 0
	goto ao
dt:
	cr = *(*int32)(unsafe.Add(a, _consts[25]))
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
	nM = *(*int32)(unsafe.Add(a, _consts[22]))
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
	Fn4635(m, il)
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
	*(*int32)(unsafe.Add(a, _consts[27])) = io
	goto at
}
func Fn4810(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	cF = *(*int32)(unsafe.Add(a, _consts[47]))
	fI = *(*int32)(unsafe.Add(a, _consts[48]))
	y = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	az = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	q = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	u = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	z = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	J = *(*int32)(unsafe.Add(a, _consts[49]))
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
	v = Fn4984(m, aB)
	a = m.M
	b = m.StepsLeft
	fJ = m.ExcPending
	if fJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = J
	*(*int32)(unsafe.Add(a, _consts[49])) = v
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = v + aB
	*(*int32)(unsafe.Add(a, uint32(v))) = v + 176
	d = v + 16
af:
	m.StepsLeft = b - 1
	Fn152(m, d, 2)
	a = m.M
	b = m.StepsLeft
	fK = m.ExcPending
	if fK != 0 {
		goto a
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fL = int32(*(*uint8)(unsafe.Add(a, _consts[50])))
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
	gJ = Fn4811(m, c7)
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
	j = Fn4735(m, ad, 0)
	a = m.M
	b = m.StepsLeft
	he = m.ExcPending
	if he != 0 {
		goto a
	}
	dg = *(*int32)(unsafe.Add(a, _consts[51]))
	if dg == 0 {
		goto q
	}
	m.StepsLeft = b - 1
	aQ = Fn4507(m, dg, n)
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
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(hi)+uint32(_consts[52]))))
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(hh)+uint32(_consts[52]))))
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
	dB = 8486396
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
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(hr)+uint32(_consts[52]))))
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(hq)+uint32(_consts[52]))))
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
	Fn4469(m, 8192, 8861135, c+384)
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
	dG = 8428292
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
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(hv)+uint32(_consts[52]))))
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(hu)+uint32(_consts[52]))))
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
	Fn4469(m, 64, 8499479, 0)
	a = m.M
	b = m.StepsLeft
	hw = m.ExcPending
	if hw != 0 {
		goto a
	}
v:
	m.StepsLeft = b - 1
	Fn4812(m, j, 2)
	a = m.M
	b = m.StepsLeft
	hx = m.ExcPending
	if hx != 0 {
		goto a
	}
	if l2 != 1 {
		goto x
	}
	ae = *(*int32)(unsafe.Add(a, _consts[47]))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+120))
	dJ = af + 1
	*(*int32)(unsafe.Add(a, uint32(ae)+120)) = dJ
	hy = *(*int32)(unsafe.Add(a, uint32(ae)+128))
	m.StepsLeft = b - 1
	dK = Fn4985(m, hy, dJ<<2)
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
	bl = Fn4783(m)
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
	hG = Fn4784(m, c+488)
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
	w = Fn4757(m, ag+8)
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
	h8 = Fn4775(m, w)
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
	dW = Fn4541(m, ia, w, 13434128)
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
	*(*int32)(unsafe.Add(a, _consts[53])) = id
	dY = 0
	m.StepsLeft = b - 1
	bA = Fn4782(m, dY, 182, l0, dY)
	a = m.M
	b = m.StepsLeft
	ie = m.ExcPending
	if ie != 0 {
		goto a
	}
	ig = 8
	*(*uint8)(unsafe.Add(a, uint32(bA)+26)) = uint8(ig)
	m.StepsLeft = b - 1
	ih = Fn4825(m, w)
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
	fk = *(*int32)(unsafe.Add(a, _consts[47]))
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
	*(*int32)(unsafe.Add(a, _consts[53])) = kX
	kY = int32(*(*uint16)(unsafe.Add(a, uint32(ay)+2)))
	if kY != 0 {
		goto a6
	}
	fs = 4
a7:
	m.StepsLeft = b - 1
	Fn4824(m, W, c+584, fs)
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
	Fn4471(m, 64, 8899671, c+400)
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
	Fn4471(m, 64, 8751510, 0)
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
	Fn4471(m, 64, 8678398, 0)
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
	Fn4471(m, 64, 8678435, 0)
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
	Fn4471(m, 64, 8701401, c+368)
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
	*(*int32)(unsafe.Add(a, _consts[47])) = d
	dZ = c + 488
	bB = 0
	il = 13433788
	base.MemoryCopy(m, dZ, il, int32(56))
	*(*uint8)(unsafe.Add(a, _consts[54])) = uint8(bB)
	*(*int64)(unsafe.Add(a, _consts[55])) = -1
	*(*int64)(unsafe.Add(a, _consts[56])) = -4294967296
	*(*int64)(unsafe.Add(a, _consts[57])) = 64
	*(*uint16)(unsafe.Add(a, _consts[58])) = uint16(bB)
	fC = 0
	*(*int64)(unsafe.Add(a, _consts[59])) = fC
	*(*int64)(unsafe.Add(a, _consts[60])) = fC
	*(*int32)(unsafe.Add(a, _consts[61])) = -1
	im = 13433792
	in = *(*int32)(unsafe.Add(a, _consts[62]))
	*(*int32)(unsafe.Add(a, _consts[62])) = d
	if in != 0 {
		goto a9
	}
	d0 = bB
ba:
	*(*int32)(unsafe.Add(a, _consts[63])) = d0
	*(*int32)(unsafe.Add(a, _consts[61])) = l4
	*(*int32)(unsafe.Add(a, _consts[64])) = l3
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
	Fn4814(m, d2, d1, 0, d5, 0)
	a = m.M
	b = m.StepsLeft
	io = m.ExcPending
	if io != 0 {
		goto a
	}
	ip = *(*int32)(unsafe.Add(a, uint32(d)+32))
	m.StepsLeft = b - 1
	iq = Fn245(m, ip, 8698059, 8, 0)
	a = m.M
	b = m.StepsLeft
	if iq != 0 {
		goto bf
	}
bg:
	is = *(*int32)(unsafe.Add(a, uint32(d2)))
	m.StepsLeft = b - 1
	it = Fn245(m, is, 8729946, 10, 0)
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
	iy = Fn416(m, 13433688, c+584)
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
	bD = 8622043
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
	g = *(*int32)(unsafe.Add(a, _consts[47]))
	if ah|az != 0 {
		goto bq
	}
	if bF == 0 {
		cj = g
		goto z
	}
	m.StepsLeft = b - 1
	iJ = Fn4987(m, 20, bF, 0)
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
	fU = *(*int32)(unsafe.Add(a, _consts[48]))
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
	df = Fn4452(m, 0, 8388670, c+416)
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
	Fn4471(m, 64, 8916775, c+240)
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
	Fn4471(m, 64, 8405197, c+224)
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
	da = 8456243
bD:
	*(*int32)(unsafe.Add(a, uint32(c)+256)) = da
	m.StepsLeft = b - 1
	Fn4471(m, 64, 8405246, c+256)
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
	c9 = 8456243
bG:
	*(*int32)(unsafe.Add(a, uint32(c)+272)) = c9
	m.StepsLeft = b - 1
	Fn4471(m, 64, 8644920, c+272)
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
	Fn4471(m, 64, 8601961, c+304)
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
	Fn4471(m, 64, 8758784, c+288)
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
	aa = 8471841
m:
	gZ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+344)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+340)) = gZ
	*(*int32)(unsafe.Add(a, uint32(c)+336)) = aa
	m.StepsLeft = b - 1
	Fn4471(m, 64, 8455993, c+336)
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
	Fn4471(m, 64, 8456035, c+352)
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
	gM = Fn4985(m, gL, c8<<3)
	a = m.M
	b = m.StepsLeft
	gN = m.ExcPending
	if gN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+288)) = gM
	m.StepsLeft = b - 1
	A = Fn4960(m)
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
	lP = *(*int64)(unsafe.Add(a, _consts[65]))
	*(*int64)(unsafe.Add(a, uint32(A)+16)) = lP
	gQ = int32(*(*uint16)(unsafe.Add(a, _consts[66])))
	*(*uint16)(unsafe.Add(a, uint32(A)+24)) = uint16(gQ)
	gR = *(*int32)(unsafe.Add(a, uint32(e)+288))
	gS = *(*int32)(unsafe.Add(a, uint32(e)+272))
	*(*int32)(unsafe.Add(a, uint32(gR+gS<<3-8))) = A
	m.StepsLeft = b - 1
	B = Fn4960(m)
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
	lQ = *(*int64)(unsafe.Add(a, _consts[67]))
	*(*int64)(unsafe.Add(a, uint32(B)+16)) = lQ
	gV = int32(*(*uint16)(unsafe.Add(a, _consts[68])))
	*(*uint16)(unsafe.Add(a, uint32(B)+24)) = uint16(gV)
	gW = *(*int32)(unsafe.Add(a, uint32(e)+288))
	gX = *(*int32)(unsafe.Add(a, uint32(e)+272))
	*(*int32)(unsafe.Add(a, uint32(gW+gX<<3-4))) = B
	h = l
	goto c
an:
	e = *(*int32)(unsafe.Add(a, _consts[48]))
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
	Fn4469(m, 128, 8491953, 0)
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
	Fn4471(m, 64, 8456133, c+320)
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
	Fn4469(m, 64, 8532766, 0)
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
	f0 = Fn4701(m, i+16, cO, 8452366, cO)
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
	ga = Fn4735(m, i, 0)
	a = m.M
	b = m.StepsLeft
	gb = m.ExcPending
	if gb != 0 {
		goto a
	}
	gc = *(*int32)(unsafe.Add(a, _consts[69]))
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
	ge = Fn4541(m, e+44, l, c+488)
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
	aG = 8622043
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
	gx = Fn17657(m, k, 8634397, 13)
	a = m.M
	b = m.StepsLeft
	if gx != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e)+236)) = d
	goto b
ce:
	m.StepsLeft = b - 1
	gv = Fn17657(m, k, 8548931, 11)
	a = m.M
	b = m.StepsLeft
	if gv == 0 {
		goto cf
	}
	m.StepsLeft = b - 1
	gw = Fn17657(m, k, 8634439, 11)
	a = m.M
	b = m.StepsLeft
	if gw != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e)+232)) = d
	goto b
cg:
	m.StepsLeft = b - 1
	gu = Fn17657(m, k, 8622043, 10)
	a = m.M
	b = m.StepsLeft
	if gu != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e)+224)) = d
	goto b
b4:
	m.StepsLeft = b - 1
	gt = Fn17657(m, k, 8758088, 12)
	a = m.M
	b = m.StepsLeft
	if gt != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e)+220)) = d
	goto b
ch:
	m.StepsLeft = b - 1
	gr = Fn17657(m, k, 8448129, 7)
	a = m.M
	b = m.StepsLeft
	if gr == 0 {
		goto ci
	}
	m.StepsLeft = b - 1
	gs = Fn17657(m, k, 8447952, 7)
	a = m.M
	b = m.StepsLeft
	if gs != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e)+212)) = d
	goto g
b0:
	m.StepsLeft = b - 1
	gq = Fn17657(m, k, 8597851, 6)
	a = m.M
	b = m.StepsLeft
	if gq != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e)+216)) = d
	goto b
bZ:
	m.StepsLeft = b - 1
	gn = Fn17657(m, k, 8450913, 5)
	a = m.M
	b = m.StepsLeft
	if gn == 0 {
		goto cj
	}
	m.StepsLeft = b - 1
	gp = Fn17657(m, k, 8448972, 5)
	a = m.M
	b = m.StepsLeft
	if gp != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e)+204)) = d
	goto g
b2:
	m.StepsLeft = b - 1
	gm = Fn17657(m, k, 8452378, 10)
	a = m.M
	b = m.StepsLeft
	if gm != 0 {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(e)+192)) = d
	goto b
b3:
	m.StepsLeft = b - 1
	gk = Fn17657(m, k, 8452366, 11)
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
	gj = Fn17657(m, k, 8664905, 7)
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
	aL = 8678606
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
	c3 = *(*int32)(unsafe.Add(a, _consts[70]))
	gE = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	gF = *(*int32)(unsafe.Add(a, uint32(d)+104))
	c4 = 8986334
	aN = *(*int32)(unsafe.Add(a, _consts[47]))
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
	aO = 8917211
	c5 = *(*int32)(unsafe.Add(a, _consts[48]))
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
	aa = 8446757
	goto m
bL:
	aa = 8703901
	goto m
bM:
	aa = 8587712
	goto m
bF:
	c9 = 8703901
	goto bG
bC:
	da = 8703901
	goto bD
aq:
	aV = 0
	goto s
as:
	aV = base.B2i32(uint32(C) < uint32(C)) - base.B2i32(uint32(C) < uint32(C))
	goto s
at:
	aW = j + 16
	aX = 8746105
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
	dt = 8398070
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
	du = int32(*(*uint8)(unsafe.Add(a, uint32(hl)+uint32(_consts[52]))))
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(hk)+uint32(_consts[52]))))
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
	dx = 8450031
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
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(ho)+uint32(_consts[52]))))
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(hn)+uint32(_consts[52]))))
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
	dM = Fn4837(m, l0, 142, dL, dL)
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
	Fn4873(m, c+440, z, q)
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
	hM = Fn4510(m)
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
	hR = Fn4541(m, hQ, dP, 13434128)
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
	bp = Fn4782(m, dQ, 182, l0, dQ)
	a = m.M
	b = m.StepsLeft
	hV = m.ExcPending
	if hV != 0 {
		goto a
	}
	hW = 8
	*(*uint8)(unsafe.Add(a, uint32(bp)+26)) = uint8(hW)
	m.StepsLeft = b - 1
	hX = Fn4825(m, dP)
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
	h1 = Fn4510(m)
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
	*(*int32)(unsafe.Add(a, _consts[48])) = 0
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
	r = Fn4987(m, 20, bF+1, 0)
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
	D = Fn3198(m, g)
	a = m.M
	b = m.StepsLeft
	iF = m.ExcPending
	if iF != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+208)) = D
	m.StepsLeft = b - 1
	Fn4469(m, 8192, 8727568, c+208)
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
	Fn4936(m, D)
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
	Fn4815(m, c+584, az)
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
	Fn17682(m, D)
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
	Fn4471(m, 64, 8660698, c+16)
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
	kj = Fn4865(m, p, f, t)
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
	V = Fn774(m, p, f, c+544, b8|e6|256, ci, c+8)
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
	Fn4814(m, V+16, am, 0, 8, 32)
	a = m.M
	b = m.StepsLeft
	kn = m.ExcPending
	if kn != 0 {
		goto a
	}
	ko = *(*int32)(unsafe.Add(a, uint32(V)+16))
	m.StepsLeft = b - 1
	kp = Fn245(m, ko, 8698059, 8, 0)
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
	kd = Fn4767(m, c+56, 0)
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
	Fn4471(m, 64, 8790143, c+32)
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
	Fn4471(m, 64, 8786296, c - -64)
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
	Fn4471(m, 64, 8389648, 0)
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
	Fn4471(m, 64, 8516068, 0)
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
	Fn4471(m, 64, 8517078, 0)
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
	j4 = Fn4767(m, c+112, 0)
	a = m.M
	b = m.StepsLeft
	j5 = m.ExcPending
	if j5 != 0 {
		goto a
	}
	j6 = *(*int32)(unsafe.Add(a, uint32(R<<2)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = j4
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = j6
	m.StepsLeft = b - 1
	Fn4471(m, 64, 8790036, c+96)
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
	Fn4471(m, 64, 8659611, 0)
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
	Fn4471(m, 64, 8659652, 0)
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
	Fn4471(m, 64, 8759727, 0)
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
	Fn4471(m, 64, 8528273, 0)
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
	Fn4471(m, 64, 8786353, c+144)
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
	Fn4471(m, 64, 8790341, c)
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
	f = Fn4757(m, iL+8)
	a = m.M
	b = m.StepsLeft
	iM = m.ExcPending
	if iM != 0 {
		goto a
	}
	an = int32(*(*uint16)(unsafe.Add(a, uint32(s)+2)))
	iN = *(*int32)(unsafe.Add(a, uint32(s)+4))
	*(*int32)(unsafe.Add(a, _consts[53])) = iN
	m.StepsLeft = b - 1
	iO = Fn4775(m, f)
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
	ei = Fn4825(m, f)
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
	bT = 8536138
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
	*(*uint8)(unsafe.Add(a, _consts[54])) = uint8(iT)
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
	Fn4874(m, c+544, G, eB, c+583)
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
	H = Fn3198(m, g)
	a = m.M
	b = m.StepsLeft
	i9 = m.ExcPending
	if i9 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = H
	m.StepsLeft = b - 1
	Fn4469(m, 8192, 8749181, c+128)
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
	Fn4936(m, H)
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
	jd = Fn4864(m, c+120, bI)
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
	I = Fn3198(m, g)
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
	Fn4469(m, 8192, 8528513, c+80)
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
	Fn4936(m, I)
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
	Fn4652(m, bI)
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
	as = Fn4782(m, eH, ar, eH, c+584)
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
	b2 = *(*int32)(unsafe.Add(a, _consts[47]))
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
	jA = Fn17657(m, au+16, f+16, eU)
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
	Fn4471(m, 64, 8639268, 0)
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
	iX = 13433784
	ew = *(*int32)(unsafe.Add(a, _consts[72]))
	*(*int32)(unsafe.Add(a, _consts[72])) = ew | 320
	ex = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+584)) = uint8(ex)
	m.StepsLeft = b - 1
	Fn4790(m, bI, ap, ex)
	a = m.M
	b = m.StepsLeft
	iY = m.ExcPending
	if iY != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[72])) = ew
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
	Fn4814(m, g+32, am, F, 32, ez)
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
	Fn17682(m, H)
	a = m.M
	b = m.StepsLeft
	goto k
dj:
	m.StepsLeft = b - 1
	Fn17682(m, I)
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
	js = Fn4701(m, eN+16, eO, 8452366, eO)
	a = m.M
	b = m.StepsLeft
	eP = js
	goto dp
dq:
	m.StepsLeft = b - 1
	jv = Fn4490(m, f)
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
	Fn4815(m, c+544, G)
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
	jX = *(*int32)(unsafe.Add(a, _consts[47]))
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
	*(*int32)(unsafe.Add(a, _consts[53])) = jL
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
	jR = Fn4825(m, T)
	a = m.M
	b = m.StepsLeft
	jS = m.ExcPending
	if jS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+552)) = jR
	e3 = 0
	m.StepsLeft = b - 1
	jT = Fn4782(m, e3, e1&8+24, e3, c+584)
	a = m.M
	b = m.StepsLeft
	jU = m.ExcPending
	if jU != 0 {
		goto a
	}
	e4 = *(*int32)(unsafe.Add(a, _consts[47]))
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)+56))
	*(*int32)(unsafe.Add(a, uint32(e4)+56)) = e5 + 12
	*(*int32)(unsafe.Add(a, uint32(jT)+16)) = e5
	m.StepsLeft = b - 1
	jV = Fn4860(m, c+544)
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
	Fn4866(m, V, f, G, t)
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
	kC = *(*int32)(unsafe.Add(a, _consts[48]))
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
	kF = *(*int32)(unsafe.Add(a, _consts[47]))
	fd = *(*int32)(unsafe.Add(a, uint32(kF)+8))
	kG = *(*int32)(unsafe.Add(a, uint32(fd)+12))
	if kG != 10 {
		goto o
	}
	fe = fd + 16
	ff = 8452378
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
	fg = int32(*(*uint8)(unsafe.Add(a, uint32(kI)+uint32(_consts[52]))))
	fh = int32(*(*uint8)(unsafe.Add(a, uint32(kH)+uint32(_consts[52]))))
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
	fi = 8727476
dR:
	m.StepsLeft = b - 1
	Fn4469(m, 8192, fi, 0)
	a = m.M
	b = m.StepsLeft
	kJ = m.ExcPending
	if kJ != 0 {
		goto a
	}
o:
	m.StepsLeft = b - 1
	Fn4875(m)
	a = m.M
	b = m.StepsLeft
	kK = m.ExcPending
	if kK != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	kL = Fn4783(m)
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
	kE = Fn4701(m, fa+16, fb, 8452366, fb)
	a = m.M
	b = m.StepsLeft
	fc = kE
	goto dM
dN:
	fi = 8727429
	goto dR
dO:
	co = 0
	goto Y
dQ:
	co = 0
	goto Y
dS:
	lN = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, _consts[53])) = lN
	m.StepsLeft = b - 1
	Fn4765(m, h, d, 1)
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
	lL = *(*int32)(unsafe.Add(a, _consts[48]))
	if lL != 0 {
		goto dU
	}
	fB = 8561069
dV:
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = fB
	m.StepsLeft = b - 1
	Fn4471(m, 64, 8639833, c+160)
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
	lJ = *(*int32)(unsafe.Add(a, _consts[48]))
	if lJ != 0 {
		goto dX
	}
	fA = 8561069
dY:
	*(*int32)(unsafe.Add(a, uint32(c)+176)) = fA
	m.StepsLeft = b - 1
	Fn4471(m, 64, 8639921, c+176)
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
	Fn4471(m, 64, 8670217, c+192)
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
	Fn4809(m, X)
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
	ll = *(*int32)(unsafe.Add(a, _consts[73]))
	*(*int32)(unsafe.Add(a, uint32(c)+592)) = 13
	*(*int32)(unsafe.Add(a, uint32(c)+584)) = d
	m.StepsLeft = b - 1
	lm = Fn4541(m, ll, h, c+584)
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
	*(*int32)(unsafe.Add(a, _consts[53])) = lo
	m.StepsLeft = b - 1
	Fn4819(m, 0)
	a = m.M
	b = m.StepsLeft
	lp = m.ExcPending
	if lp != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4780(m, 0)
	a = m.M
	b = m.StepsLeft
	lq = m.ExcPending
	if lq != 0 {
		goto a
	}
	lr = *(*int32)(unsafe.Add(a, _consts[47]))
	m.StepsLeft = b - 1
	Fn165(m, lr)
	a = m.M
	b = m.StepsLeft
	ls = m.ExcPending
	if ls != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4748(m, c+488)
	a = m.M
	b = m.StepsLeft
	lt = m.ExcPending
	if lt != 0 {
		goto a
	}
	lu = 13433688
	lv = *(*int32)(unsafe.Add(a, _consts[74]))
	*(*int32)(unsafe.Add(a, _consts[74])) = lv - 1
	if l2 != 0 {
		goto aa
	}
	m.StepsLeft = b - 1
	Fn4764(m, d, h)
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
	Fn4936(m, h)
	a = m.M
	b = m.StepsLeft
	lH = m.ExcPending
	if lH != 0 {
		goto a
	}
p:
	*(*int32)(unsafe.Add(a, _consts[48])) = fI
	*(*int32)(unsafe.Add(a, _consts[47])) = cF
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
	ft = Fn583(m, 278, q)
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
	Fn4568(m, c+440)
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
	Fn4824(m, kR, c+584, 2)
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
	k5 = *(*int32)(unsafe.Add(a, _consts[47]))
	k6 = *(*int32)(unsafe.Add(a, uint32(k5)+28))
	k7 = int32(*(*uint8)(unsafe.Add(a, uint32(k6-10))))
	if k7&2 != 0 {
		X = q
		goto e
	}
	goto d6
dZ:
	k9 = *(*int32)(unsafe.Add(a, _consts[47]))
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
	*(*int32)(unsafe.Add(a, _consts[53])) = lx
	m.StepsLeft = b - 1
	Fn4819(m, 0)
	a = m.M
	b = m.StepsLeft
	ly = m.ExcPending
	if ly != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4780(m, 0)
	a = m.M
	b = m.StepsLeft
	lz = m.ExcPending
	if lz != 0 {
		goto a
	}
	lA = *(*int32)(unsafe.Add(a, _consts[47]))
	m.StepsLeft = b - 1
	Fn165(m, lA)
	a = m.M
	b = m.StepsLeft
	lB = m.ExcPending
	if lB != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4748(m, c+488)
	a = m.M
	b = m.StepsLeft
	lC = m.ExcPending
	if lC != 0 {
		goto a
	}
	lD = 13433688
	lE = *(*int32)(unsafe.Add(a, _consts[74]))
	*(*int32)(unsafe.Add(a, _consts[74])) = lE - 1
	goto aa
d2:
	li = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, _consts[53])) = li
	lj = *(*int32)(unsafe.Add(a, _consts[48]))
	m.StepsLeft = b - 1
	Fn751(m, lj, d, h, 64)
	a = m.M
	b = m.StepsLeft
	lk = m.ExcPending
	if lk != 0 {
		goto a
	}
	goto d4
dX:
	fA = 8706709
	goto dY
dU:
	fB = 8706709
	goto dV
}
func Fn5843(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bl, kn, d, e, eC, ko, f, eD, p, Z, aB, b5, aQ, bm, eE, b6 int32
	var eF, kp, b7, eG, B, kq, kr, ks, kt, ku, kv, kw, eH, eI, kx, b8 int32
	var b9, ky, eJ, eK, kz, n, eL, ca, eM, eN, aa, kA, bn, cb, kB, eO int32
	var eP, o, eQ, bo, eR, eS, kC, kD, kE, kF, eT, kG, kH, kI, kJ, eU int32
	var eV, eW, eX, eY, kK, kL, kM, kN, cc, kO, kP, eZ, aR, kQ, kR, kS int32
	var e0, kT, cd, e1, e2, ab, kU, bp, kV, kW, kX, kY, e3, kZ, e4, k0 int32
	var bq, k1, e5, k2, k3, e6, k4, k5, e7, k6, k7, ce, cf, e8, k8, k9 int32
	var e9, la, fa, lb, cg, lc, fb, ld, le, lf, lg, fc, lh, li, fd, fe int32
	var w, C, ch, c, ci, lj, lk, ll, lm, ln, lo, ff, lp, lq, fg, lr int32
	var fh, fi, ac, br, ls, fj, fk, fl, bs, lt, lu, lv, lw, lx, cj, ly int32
	var lz, lA, ck, cl, fm, fn, cm, cn, lB, aC, lC, lD, lE, lF, lG, lH int32
	var fo, fp, lI, fq, lJ, lK, bt, lL, lM, lN, fr, lO, lP, lQ, lR, bu int32
	var lS, I, lT, fs, aD, lU, bv, bw, lV, lW, lX, ft, lY, lZ, l2, fu int32
	var fv, l3, l4, l5, l6, bx, aE, co, fw, fx, ad, l7, cp, l8, l9, ma int32
	var mb, cq, by, mc, md, fy, fz, ae, me, cr, aS, mf, fA, mg, fB, mh int32
	var mi, bz, mj, mk, ml, mm, mn, mo, mp, mq, mr, ms, aF, mt, aT, cs int32
	var ct, mu, mv, mw, fC, mx, my, mz, fD, fE, mA, mB, mC, cu, aU, mD int32
	var mE, mF, mG, mH, mI, mJ, aV, x, aW, cv, cw, cx, fF, mK, fG, aX int32
	var aY, af, fH, fI, fJ, fK, fL, fM, fN, cy, fO, cz, fP, fQ, cA, fR int32
	var fS, fT, fU, cB, cC, cD, cE, fV, fW, cF, fX, fY, fZ, J, cG, f0 int32
	var mL, f1, mM, mN, mO, mP, mQ, f2, cH, cI, f3, mR, ag, f4, mS, f5 int32
	var aZ, aG, ah, f6, f7, f8, f9, ga, gb, gc, cJ, gd, cK, ge, gf, cL int32
	var gg, gh, gi, gj, cM, cN, cO, cP, gk, gl, cQ, gm, gn, gp, K, cR int32
	var gq, mT, gr, mU, mV, mW, mX, mY, gs, cS, cT, gt, mZ, ai, m0, a0 int32
	var aj, gu, gv, gw, gx, gy, gz, gA, cU, gB, cV, gC, gD, cW, gE, gF int32
	var gG, gH, cX, cY, cZ, c0, gI, gJ, c1, gK, gL, gM, L, c2, gN, m1 int32
	var gO, m2, m3, m4, m5, m6, gP, c3, c4, gQ, m7, ak, gR, m8, m9, na int32
	var nb, nc, gS, nd, gT, E, N, ne, gU, aH, nf, bA, bB, ng, nh, ni int32
	var gV, nj, nk, nl, gW, gX, nm, nn, no, np, bC, O, c5, gY, al, nq int32
	var c6, nr, ns, nt, nu, nv, gZ, nw, g0, g1, am, nx, bD, ny, nz, g2 int32
	var nA, g3, nB, a1, nC, g4, nD, nE, g5, nF, g6, y, a2, a3, c7, c8 int32
	var c9, g7, nG, g8, a4, a5, an, g9, ha, hb, hc, hd, he, hf, da, hg int32
	var db, hh, hi, dc, hj, hk, hl, hm, dd, de, df, dg, hn, ho, dh, hp int32
	var hq, hr, P, di, hs, nH, ht, nI, nJ, nK, nL, nM, hu, dj, dk, hv int32
	var nN, Q, nO, hw, nP, hx, a6, aI, ao, hy, hz, hA, hB, hC, hD, hE int32
	var dl, hF, dm, hG, hH, dn, hI, hJ, hK, hL, do, dp, dq, dr, hM, hN int32
	var ds, hO, hP, hQ, R, dt, hR, nQ, hS, nR, nS, nT, nU, nV, hT, du int32
	var dv, hU, nW, ap, hV, nX, a7, aq, hW, hX, hY, hZ, h0, h1, h2, dw int32
	var h3, dx, h4, h5, dy, h6, h7, h8, h9, dz, dA, dB, dC, ia, ib, dD int32
	var ic, id, ie, S, dE, ig, nY, ih, nZ, n0, n1, n2, n3, ii, dF, dG int32
	var ij, n4, T, ik, dH, n5, n6, n7, n8, a8, dI, dJ, n9, oa, ob, il int32
	var oc, od, oe, im, in, of, og, oh, dK, bE, io, oi, oj, ok, ol, om int32
	var on, oo, op, oq, a9, or, ba, os, ot, ou, ov, bF, ip, iq, bG, ow int32
	var ox, oy, oz, oA, ir, oB, oC, oD, is, oE, oF, bH, dL, oG, oH, oI int32
	var oJ, oK, it, oL, z, dM, iu, v, oM, iv, oN, oO, oP, oQ, iw, ix int32
	var bI, F, oR, iy, iz, iA, oS, iB, oT, oU, iC, iD, dN, bb, iE, iF int32
	var ar, oV, bJ, bK, iG, dO, oW, oX, oY, oZ, o0, iH, o1, o2, o3, bc int32
	var o4, dP, iI, o5, aJ, as, dQ, iJ, bL, o6, o7, at, dR, iK, iL, iM int32
	var o8, o9, pa, au, aK, iN, aL, bM, iO, av, pb, dS, pc, pd, iP, pe int32
	var iQ, pf, pg, ph, pi, iR, pj, pk, bN, dT, pl, pm, pn, po, pp, iS int32
	var dU, iT, pq, iU, bO, dV, pr, ps, iV, iW, dW, iX, aM, pt, iY, iZ int32
	var pu, pv, pw, i0, px, i1, dX, dY, py, pz, pA, pB, pC, i2, pD, i3 int32
	var dZ, bP, pE, i4, pF, pG, pH, pI, i5, pJ, i6, d0, d1, pK, pL, pM int32
	var pN, pO, i7, pP, i8, d2, aw, pQ, d3, i9, bQ, ja, d4, jb, pR, jc int32
	var jd, pS, pT, pU, pV, pW, d5, pX, pY, je, bd, pZ, p0, p1, be, p2 int32
	var bf, p3, p4, jf, p5, jg, d6, u, p6, p7, jh, ax, p8, p9, qa, qb int32
	var bR, qc, ji, qd, d7, bS, jj, d8, jk, qe, jl, jm, qf, qg, bT, jn int32
	var qh, qi, qj, qk, d9, ql, qm, qn, qo, bg, qp, bh, qq, qr, jo, qs int32
	var jp, ea, ay, qt, jq, qu, eb, qv, U, l, V, jr, W, bU, bi, bj int32
	var X, bV, ec, js, jt, ju, aN, bW, jv, qw, jw, ed, qx, jx, qy, qz int32
	var qA, qB, qC, qD, ee, qE, jy, qF, qG, qH, az, jz, jA, ef, qI, jB int32
	var jC, qJ, eg, eh, jD, jE, aO, qK, jF, ei, qL, qM, jG, jH, qN, qO int32
	var jI, jJ, qP, qQ, jK, jL, qR, jM, ej, jN, qS, jO, bX, jP, ek, jQ int32
	var qT, qU, qV, el, qW, jR, qX, qY, jS, Y, qZ, q0, jT, jU, em, q1 int32
	var jV, jW, q2, en, eo, jX, aP, q3, jY, ep, q4, q5, jZ, j0, q6, q7 int32
	var j1, j2, q8, q9, j3, j4, ra, j5, aA, bY, j6, rb, j7, rc, rd, g int32
	var G, bZ, A, H, re, eq, b0, bk, b1, rf, rg, rh, ri, rj, rk, rl int32
	var j8, rm, er, j9, rn, ro, es, rp, rq, rr, rs, rt, ka, ru, et, kb int32
	var eu, kc, kd, ev, ew, rv, rw, rx, ry, ke, rz, kf, ex, D, rA, rB int32
	var rC, rD, b2, rE, rF, rG, rH, rI, rJ, rK, kg, rL, rM, rN, rO, kh int32
	var ki, rP, ey, rQ, rR, ez, rS, rT, rU, rV, eA, rW, rX, rY, kj, rZ int32
	var q, r, s, t, r0, i, j, h, k, r1, kk, r2, kl, eB, km, r3 int32
	var r4, b3, b4 int32
	_, _, _, _, _, _, _, _ = lh, oN, pu, pA, pG, pM, rr, rM
	bl = 0
	kn = m.G0
	d = kn - 16
	m.G0 = d
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	eC = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if eC == bl {
		b3 = bl
		b4 = d
		goto N
	}
	ko = *(*int32)(unsafe.Add(a, uint32(eC)+4))
	if ko == 0 {
		b3 = bl
		b4 = d
		goto N
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if f == 0 {
		goto bl
	}
bm:
	eD = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if eD == 0 {
		goto O
	}
	p = eD
bn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Z = *(*int32)(unsafe.Add(a, uint32(p)+24))
	aB = *(*int32)(unsafe.Add(a, uint32(p)+4))
	b5 = *(*int32)(unsafe.Add(a, uint32(aB)))
	aQ = *(*int32)(unsafe.Add(a, uint32(p)+16))
	bm = *(*int32)(unsafe.Add(a, uint32(p)+20))
	eE = 0
	if base.B2i32(Z == eE)|base.B2i32(aQ == eE) != 0 {
		goto P
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(Z)+44))
	if b6 == 0 {
		goto Q
	}
	eF = *(*int32)(unsafe.Add(a, uint32(b6)+4))
	if eF <= 0 {
		goto Q
	}
	kp = *(*int32)(unsafe.Add(a, uint32(b6)))
	b7 = kp
	eG = eF
bo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = *(*int32)(unsafe.Add(a, uint32(b7)))
	kq = *(*int32)(unsafe.Add(a, uint32(B)))
	if kq != b5 {
		goto j
	}
	switch b5 - 4 {
	case 0, 1:
		goto bp
	default:
		n = 0
	case 12:
		goto bq
	case 13:
		goto br
	}
w:
	if n == 0 {
		goto bs
	}
	kJ = *(*int32)(unsafe.Add(a, uint32(aB)))
	switch kJ - 4 {
	case 0, 1:
		goto bt
	default:
	case 12:
		goto bu
	case 13:
		goto bv
	}
	m.StepsLeft = b - 1
	kK = Fn5028(m, 8945089)
	a = m.M
	b = m.StepsLeft
	kL = m.ExcPending
	if kL != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	kM = Fn5042(m, kK, 8659165)
	a = m.M
	b = m.StepsLeft
	kN = m.ExcPending
	if kN != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	cc = Fn5042(m, kM, 8980603)
	a = m.M
	b = m.StepsLeft
	kO = m.ExcPending
	if kO != 0 {
		goto a
	}
	kP = *(*int32)(unsafe.Add(a, uint32(l0)))
	switch kP - 1 {
	case 0:
		goto bw
	case 1:
		eZ = 1818
		goto av
	default:
	}
bx:
	if cc == 0 {
		goto O
	}
	kR = *(*int32)(unsafe.Add(a, _consts[75]))
	m.StepsLeft = b - 1
	m.T0[kR].(func(*base.Module, int32))(m, cc)
	a = m.M
	b = m.StepsLeft
	kS = m.ExcPending
	if kS != 0 {
		goto a
	}
O:
	m.StepsLeft = b - 1
	lh = Fn5871(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	li = m.ExcPending
	if li != 0 {
		goto a
	}
	fd = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = fd
	fe = *(*int32)(unsafe.Add(a, uint32(e)+20))
	w = *(*int32)(unsafe.Add(a, uint32(fe)+4))
	if fd < w {
		goto by
	}
	rd = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if rd != 0 {
		q = l0
		r = d
		s = e
		t = f
		goto e
	}
	g = l0
	G = d
	bZ = l0 + 20
	A = e
	H = f
bz:
	re = *(*int32)(unsafe.Add(a, uint32(g)+28))
	eq = *(*int32)(unsafe.Add(a, uint32(re)+28))
	if eq != 0 {
		goto bA
	}
bB:
	if 0 < w {
		goto bC
	}
bD:
	et = 0
	kb = *(*int32)(unsafe.Add(a, uint32(A)+20))
	eu = *(*int32)(unsafe.Add(a, uint32(kb)+4))
	if eu <= et {
		i = et
		j = G
		h = A
		k = H
		goto b
	}
	kc = *(*int32)(unsafe.Add(a, uint32(kb)))
	kd = eu
	ev = kc
bE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	rv = *(*int32)(unsafe.Add(a, uint32(ew)))
	if rv != 14 {
		goto R
	}
	rw = int32(*(*uint8)(unsafe.Add(a, uint32(ew)+50)))
	if rw&4 != 0 {
		goto R
	}
	m.StepsLeft = b - 1
	Fn5886(m, ew, g)
	a = m.M
	b = m.StepsLeft
	rx = m.ExcPending
	if rx != 0 {
		goto a
	}
	ry = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if ry != 3069 {
		goto R
	}
	i = -1
	j = G
	h = A
	k = H
b:
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = k
	r1 = *(*int32)(unsafe.Add(a, uint32(h)+20))
	*(*int32)(unsafe.Add(a, uint32(r1)+4)) = 0
	kk = *(*int32)(unsafe.Add(a, uint32(h)+24))
	if kk != 0 {
		goto bF
	}
bG:
	kl = *(*int32)(unsafe.Add(a, uint32(h)+28))
	if kl == 0 {
		b3 = i
		b4 = j
		goto N
	}
	eB = kl
bH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	km = *(*int32)(unsafe.Add(a, uint32(eB)))
	r3 = *(*int32)(unsafe.Add(a, _consts[75]))
	m.StepsLeft = b - 1
	m.T0[r3].(func(*base.Module, int32))(m, eB)
	a = m.M
	b = m.StepsLeft
	r4 = m.ExcPending
	if r4 != 0 {
		goto a
	}
	if km != 0 {
		eB = km
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = 0
	b3 = i
	b4 = j
N:
	m.G0 = b4 + 16
	m.StepsLeft = b
	return b3
bl:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = l1
	goto bm
h:
	fc = *(*int32)(unsafe.Add(a, uint32(p)))
	if fc != 0 {
		p = fc
		goto bn
	}
	goto O
aw:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	m.StepsLeft = b - 1
	Fn5838(m, d+12, l0, bn)
	a = m.M
	b = m.StepsLeft
	k8 = m.ExcPending
	if k8 != 0 {
		goto a
	}
	k9 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.StepsLeft = b - 1
	e9 = Fn5042(m, k9, 8771576)
	a = m.M
	b = m.StepsLeft
	la = m.ExcPending
	if la != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = e9
	m.StepsLeft = b - 1
	fa = Fn5042(m, e9, 8980603)
	a = m.M
	b = m.StepsLeft
	lb = m.ExcPending
	if lb != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = fa
	cg = 0
	m.StepsLeft = b - 1
	Fn5829(m, l0, 2, 3081, bn, cg, fa, eQ, e8, cg, cg)
	a = m.M
	b = m.StepsLeft
	lc = m.ExcPending
	if lc != 0 {
		goto a
	}
	fb = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if fb != 0 {
		goto bI
	}
bJ:
	if cf == 0 {
		goto h
	}
	lf = *(*int32)(unsafe.Add(a, _consts[75]))
	m.StepsLeft = b - 1
	m.T0[lf].(func(*base.Module, int32))(m, cf)
	a = m.M
	b = m.StepsLeft
	lg = m.ExcPending
	if lg != 0 {
		goto a
	}
	goto h
ax:
	cf = ce
	e8 = ce
	goto aw
ay:
	m.StepsLeft = b - 1
	k6 = Fn5042(m, e7, 8909130)
	a = m.M
	b = m.StepsLeft
	k7 = m.ExcPending
	if k7 != 0 {
		goto a
	}
	ce = k6
	goto ax
P:
	n = 0
	goto w
Q:
	eI = *(*int32)(unsafe.Add(a, uint32(Z)+24))
	if eI == 0 {
		goto P
	}
	kx = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = kx | 1
	b8 = eI
bK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)+12))
	if b9 == 0 {
		goto az
	}
	ky = int32(*(*uint8)(unsafe.Add(a, uint32(b9)+4)))
	if ky&1 != 0 {
		goto az
	}
	m.StepsLeft = b - 1
	eJ = Fn5868(m, b9, b5, aQ, bm)
	a = m.M
	b = m.StepsLeft
	if eJ != 0 {
		n = eJ
		goto w
	}
az:
	eK = *(*int32)(unsafe.Add(a, uint32(b8)))
	if eK != 0 {
		b8 = eK
		goto bK
	}
	kz = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = kz ^ 1
	goto P
j:
	eH = eG - 1
	if eH != 0 {
		b7 = b7 + 4
		eG = eH
		goto bo
	}
	goto Q
bq:
	kv = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if kv != aQ {
		goto j
	}
	kw = *(*int32)(unsafe.Add(a, uint32(B)+52))
	if kw == bm {
		n = B
		goto w
	}
	goto j
br:
	kt = *(*int32)(unsafe.Add(a, uint32(B)+16))
	if kt != aQ {
		goto j
	}
	ku = *(*int32)(unsafe.Add(a, uint32(B)+20))
	if ku != bm {
		goto j
	}
	n = B
	goto w
bp:
	kr = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if kr != aQ {
		goto j
	}
	ks = *(*int32)(unsafe.Add(a, uint32(B)+112))
	if ks != bm {
		goto j
	}
	n = B
	goto w
bs:
	eL = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if eL != 0 {
		goto bL
	}
	ca = aB
bM:
	eM = 0
	eN = *(*int32)(unsafe.Add(a, uint32(ca)))
	switch eN - 2 {
	case 0, 19, 20, 21, 22:
		goto bN
	case 1, 7, 8, 9, 10, 11, 16, 17, 18:
		bn = eM
		goto aA
	case 2, 3, 12:
		aa = 36
		goto k
	case 4, 5, 6:
		goto bO
	case 13:
		goto bP
	case 14:
		goto bQ
	case 15, 23:
		goto bR
	case 24:
		goto bS
	default:
	}
	if eN != 2000 {
		bn = eM
		goto aA
	}
bS:
	aa = 20
k:
	kA = *(*int32)(unsafe.Add(a, uint32(ca+aa)))
	bn = kA
aA:
	cb = *(*int32)(unsafe.Add(a, uint32(aB)))
	if cb == 1 {
		goto bT
	}
	switch cb - 1 {
	case 0, 3:
		eP = 8558878
		goto bU
	case 1:
		goto bV
	case 2, 8, 9, 10, 11, 12, 18, 19, 20:
		goto bW
	case 4:
		goto bX
	case 5:
		goto bY
	case 6:
		goto bZ
	case 7:
		goto b0
	case 13:
		goto b1
	case 14:
		goto b2
	case 15:
		goto b3
	case 16:
		goto b4
	case 17:
		goto b5
	case 21:
		goto b6
	case 22:
		goto b7
	case 23:
		goto b8
	case 24:
		goto b9
	case 25:
		goto ca
	default:
	}
	switch cb - 2000 {
	case 0:
		goto cb
	case 1:
		goto cc
	default:
	}
bW:
	eP = 8437157
bU:
	o = eP
d:
	eQ = o
cd:
	bo = *(*int32)(unsafe.Add(a, uint32(p)+16))
	eR = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if eR == 0 {
		goto ce
	}
	m.StepsLeft = b - 1
	kC = Fn5028(m, 8389038)
	a = m.M
	b = m.StepsLeft
	kD = m.ExcPending
	if kD != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	kE = Fn5042(m, kC, eR)
	a = m.M
	b = m.StepsLeft
	kF = m.ExcPending
	if kF != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	eT = Fn5042(m, kE, 8388869)
	a = m.M
	b = m.StepsLeft
	kG = m.ExcPending
	if kG != 0 {
		goto a
	}
	if bo == 0 {
		e7 = eT
		goto ay
	}
	m.StepsLeft = b - 1
	kH = Fn5042(m, eT, bo)
	a = m.M
	b = m.StepsLeft
	kI = m.ExcPending
	if kI != 0 {
		goto a
	}
	ce = kH
	goto ax
bL:
	ca = eL
	goto bM
bQ:
	aa = 32
	goto k
bO:
	aa = 16
	goto k
bR:
	aa = 24
	goto k
bN:
	aa = 12
	goto k
bP:
	aa = 52
	goto k
bT:
	kB = *(*int32)(unsafe.Add(a, uint32(aB)+88))
	if kB == 45 {
		goto cf
	}
	eO = 8558878
cg:
	eQ = eO
	goto cd
cf:
	eO = 8558592
	goto cg
cc:
	o = 8559864
	goto d
cb:
	o = 8700556
	goto d
bV:
	o = 8898187
	goto d
b8:
	o = 8433357
	goto d
b7:
	o = 8433333
	goto d
b6:
	o = 8433384
	goto d
b9:
	o = 8675727
	goto d
b0:
	o = 8903242
	goto d
bZ:
	o = 8904658
	goto d
bY:
	o = 8904635
	goto d
b5:
	o = 8566797
	goto d
b3:
	o = 8558483
	goto d
b4:
	o = 8558460
	goto d
b2:
	o = 8566818
	goto d
ca:
	o = 8650146
	goto d
b1:
	o = 8566777
	goto d
bX:
	o = 8558592
	goto d
ce:
	eS = 0
	if bo != 0 {
		cf = eS
		e8 = bo
		goto aw
	}
	e7 = eS
	goto ay
a:
	m.StepsLeft = b
	return 0
S:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	e0 = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if e0 != 0 {
		goto ch
	}
	kT = *(*int32)(unsafe.Add(a, uint32(p)+4))
	cd = kT
ci:
	e1 = 0
	e2 = *(*int32)(unsafe.Add(a, uint32(cd)))
	switch e2 - 2 {
	case 0, 19, 20, 21, 22:
		goto cj
	case 1, 7, 8, 9, 10, 11, 16, 17, 18:
		bp = e1
		goto aB
	case 2, 3, 12:
		ab = 36
		goto l
	case 4, 5, 6:
		goto ck
	case 13:
		goto cl
	case 14:
		goto cm
	case 15, 23:
		goto cn
	case 24:
		goto co
	default:
	}
	if e2 != 2000 {
		bp = e1
		goto aB
	}
co:
	ab = 20
l:
	kU = *(*int32)(unsafe.Add(a, uint32(cd+ab)))
	bp = kU
aB:
	m.StepsLeft = b - 1
	kV = Fn5870(m, d+8, n)
	a = m.M
	b = m.StepsLeft
	kW = m.ExcPending
	if kW != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	m.StepsLeft = b - 1
	Fn5838(m, d+12, l0, bp)
	a = m.M
	b = m.StepsLeft
	kX = m.ExcPending
	if kX != 0 {
		goto a
	}
	kY = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.StepsLeft = b - 1
	e3 = Fn5042(m, kY, 8720545)
	a = m.M
	b = m.StepsLeft
	kZ = m.ExcPending
	if kZ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = e3
	m.StepsLeft = b - 1
	e4 = Fn5042(m, e3, 8980603)
	a = m.M
	b = m.StepsLeft
	k0 = m.ExcPending
	if k0 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = e4
	bq = 0
	m.StepsLeft = b - 1
	Fn5829(m, l0, 2, 3081, bp, bq, e4, kV, bq, bq, bq)
	a = m.M
	b = m.StepsLeft
	k1 = m.ExcPending
	if k1 != 0 {
		goto a
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if e5 != 0 {
		goto cp
	}
cq:
	e6 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if e6 == 0 {
		goto h
	}
	k4 = *(*int32)(unsafe.Add(a, _consts[75]))
	m.StepsLeft = b - 1
	m.T0[k4].(func(*base.Module, int32))(m, e6)
	a = m.M
	b = m.StepsLeft
	k5 = m.ExcPending
	if k5 != 0 {
		goto a
	}
	goto h
bu:
	eX = *(*int32)(unsafe.Add(a, uint32(n)+36))
	if eX&8 != 0 {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(n)+36)) = eX | 8
	eY = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if eY != 0 {
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = n
	goto h
bv:
	eV = *(*int32)(unsafe.Add(a, uint32(n)+28))
	if eV&2 != 0 {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(n)+28)) = eV | 2
	eW = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if eW != 0 {
		goto cs
	}
ct:
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = n
	goto h
bt:
	eU = *(*int32)(unsafe.Add(a, uint32(n)+48))
	if eU&1073741824 != 0 {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(aB)+64)) = n
	*(*int32)(unsafe.Add(a, uint32(n)+48)) = eU | 1073741824
	goto h
cs:
	*(*int32)(unsafe.Add(a, uint32(eW)+12)) = n
	goto ct
cr:
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(eY)+4)) = n
	goto h
av:
	aR = 0
	m.StepsLeft = b - 1
	Fn5829(m, l0, 2, eZ, aR, aR, cc, 8498307, aR, aR, aR)
	a = m.M
	b = m.StepsLeft
	kQ = m.ExcPending
	if kQ != 0 {
		goto a
	}
	goto bx
bw:
	eZ = 3069
	goto av
ch:
	cd = e0
	goto ci
cm:
	ab = 32
	goto l
ck:
	ab = 16
	goto l
cn:
	ab = 24
	goto l
cj:
	ab = 12
	goto l
cl:
	ab = 52
	goto l
cp:
	k2 = *(*int32)(unsafe.Add(a, _consts[75]))
	m.StepsLeft = b - 1
	m.T0[k2].(func(*base.Module, int32))(m, e5)
	a = m.M
	b = m.StepsLeft
	k3 = m.ExcPending
	if k3 != 0 {
		goto a
	}
	goto cq
bI:
	ld = *(*int32)(unsafe.Add(a, _consts[75]))
	m.StepsLeft = b - 1
	m.T0[ld].(func(*base.Module, int32))(m, fb)
	a = m.M
	b = m.StepsLeft
	le = m.ExcPending
	if le != 0 {
		goto a
	}
	goto bJ
e:
	r0 = *(*int32)(unsafe.Add(a, uint32(q)+16))
	i = r0
	j = r
	h = s
	k = t
	goto b
by:
	C = *(*int32)(unsafe.Add(a, uint32(fe)))
	ch = bl
cu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c = *(*int32)(unsafe.Add(a, uint32(C+ch<<2)))
	ci = *(*int32)(unsafe.Add(a, uint32(c)))
	switch ci - 4 {
	case 0, 1:
		goto cv
	case 2, 3, 4:
		goto cw
	case 5, 6, 7, 8, 9, 12, 13, 14, 15, 16, 17, 21:
		goto g
	case 10:
		goto cx
	case 11:
		goto cy
	case 18, 19:
		goto i
	case 20:
		goto cz
	case 22:
		goto cA
	default:
	}
	switch ci - 2000 {
	case 0:
		goto cB
	case 1:
		goto cC
	default:
	}
g:
	it = ch + 1
	if it != w {
		ch = it
		goto cu
	}
	oL = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if oL != 0 {
		q = l0
		r = d
		s = e
		t = f
		goto e
	}
	z = l0 + 20
	dM = C
	iu = w
cD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = *(*int32)(unsafe.Add(a, uint32(dM)))
	oM = *(*int32)(unsafe.Add(a, uint32(v)))
	switch oM - 4 {
	case 0, 1:
		goto cE
	default:
	case 12:
		goto cF
	case 13:
		goto cG
	}
T:
	iS = iu - 1
	if iS != 0 {
		dM = dM + 4
		iu = iS
		goto cD
	}
	dU = 0
cH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iT = *(*int32)(unsafe.Add(a, uint32(C+dU<<2)))
	pq = *(*int32)(unsafe.Add(a, uint32(iT)))
	if pq&-2 != 6 {
		goto aC
	}
	iU = *(*int32)(unsafe.Add(a, uint32(iT)+12))
	if iU == 0 {
		goto aC
	}
	bO = iU
cI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dV = *(*int32)(unsafe.Add(a, uint32(bO)+12))
	if dV == 0 {
		goto aD
	}
	pr = *(*int32)(unsafe.Add(a, uint32(dV)))
	if pr != 17 {
		goto aD
	}
	ps = *(*int32)(unsafe.Add(a, uint32(dV)+12))
	*(*int32)(unsafe.Add(a, uint32(bO)+12)) = ps
aD:
	iV = *(*int32)(unsafe.Add(a, uint32(bO)+8))
	if iV != 0 {
		bO = iV
		goto cI
	}
aC:
	iW = dU + 1
	if iW != w {
		dU = iW
		goto cH
	}
	dW = C
	iX = w
cJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aM = *(*int32)(unsafe.Add(a, uint32(dW)))
	pt = *(*int32)(unsafe.Add(a, uint32(aM)))
	if pt != 16 {
		goto U
	}
	iY = *(*int32)(unsafe.Add(a, uint32(aM)+36))
	if iY&17 != 16 {
		goto U
	}
	iZ = *(*int32)(unsafe.Add(a, uint32(aM)+56))
	if iZ != 0 {
		goto cK
	}
cL:
	pw = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if pw != 3069 {
		goto U
	}
	i = -1
	j = d
	h = e
	k = f
	goto b
c:
	oK = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if oK != 3069 {
		goto g
	}
	i = -1
	j = d
	h = e
	k = f
	goto b
i:
	oJ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if oJ != 3069 {
		goto g
	}
	i = -1
	j = d
	h = e
	k = f
	goto b
aE:
	or = *(*int32)(unsafe.Add(a, uint32(a9)))
	if or == 24 {
		goto cM
	}
	ou = *(*int32)(unsafe.Add(a, uint32(c)+32))
	ov = *(*int32)(unsafe.Add(a, uint32(a9)+32))
	if ou == ov {
		goto i
	}
	bF = *(*int32)(unsafe.Add(a, uint32(a9)+16))
	ip = 0
	iq = *(*int32)(unsafe.Add(a, uint32(a9)+20))
	if iq == ip {
		goto cN
	}
	m.StepsLeft = b - 1
	ox = Fn5028(m, 8389038)
	a = m.M
	b = m.StepsLeft
	oy = m.ExcPending
	if oy != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	oz = Fn5042(m, ox, iq)
	a = m.M
	b = m.StepsLeft
	oA = m.ExcPending
	if oA != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ir = Fn5042(m, oz, 8388869)
	a = m.M
	b = m.StepsLeft
	oB = m.ExcPending
	if oB != 0 {
		goto a
	}
	if bF == 0 {
		is = ir
		goto aF
	}
	m.StepsLeft = b - 1
	oC = Fn5042(m, ir, bF)
	a = m.M
	b = m.StepsLeft
	oD = m.ExcPending
	if oD != 0 {
		goto a
	}
	bH = oC
cO:
	dL = 0
	m.StepsLeft = b - 1
	Fn5828(m, l0, 3080, ip, c, 8920649, bH, dL, dL, dL)
	a = m.M
	b = m.StepsLeft
	oG = m.ExcPending
	if oG != 0 {
		goto a
	}
	if bH == 0 {
		goto i
	}
	oH = *(*int32)(unsafe.Add(a, _consts[75]))
	m.StepsLeft = b - 1
	m.T0[oH].(func(*base.Module, int32))(m, bH)
	a = m.M
	b = m.StepsLeft
	oI = m.ExcPending
	if oI != 0 {
		goto a
	}
	goto i
cP:
	on = *(*int32)(unsafe.Add(a, uint32(c)+36))
	oo = *(*int32)(unsafe.Add(a, uint32(c)+56))
	op = *(*int32)(unsafe.Add(a, uint32(c)+60))
	m.StepsLeft = b - 1
	Fn5874(m, l0, c, on, 8652653, oo, op, 4, 0)
	a = m.M
	b = m.StepsLeft
	oq = m.ExcPending
	if oq != 0 {
		goto a
	}
	goto c
cC:
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	dI = *(*int32)(unsafe.Add(a, uint32(c)+8))
	dJ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if a8 == 0 {
		goto cQ
	}
	if dI == 0 {
		goto cR
	}
	n9 = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	m.StepsLeft = b - 1
	oa = Fn5031(m, dJ, n9)
	a = m.M
	b = m.StepsLeft
	if oa != 0 {
		goto cS
	}
cT:
	oc = *(*int32)(unsafe.Add(a, uint32(a8)+48))
	m.StepsLeft = b - 1
	od = Fn5125(m, oc)
	a = m.M
	b = m.StepsLeft
	if od < 2 {
		goto cU
	}
	oe = *(*int32)(unsafe.Add(a, uint32(a8)+48))
	if dJ != 0 {
		goto cV
	}
	im = 8925670
cW:
	m.StepsLeft = b - 1
	in = Fn5118(m, oe, im)
	a = m.M
	b = m.StepsLeft
	if in == 0 {
		dK = 0
		goto aG
	}
	of = *(*int32)(unsafe.Add(a, uint32(in)+52))
	og = *(*int32)(unsafe.Add(a, uint32(of)+32))
	m.StepsLeft = b - 1
	oh = Fn5118(m, og, dI)
	a = m.M
	b = m.StepsLeft
	dK = oh
aG:
	bE = dK
V:
	if bE == 0 {
		goto cX
	}
cY:
	om = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if om != 3069 {
		goto g
	}
	i = -1
	j = d
	h = e
	k = f
	goto b
cz:
	g6 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	y = *(*int32)(unsafe.Add(a, uint32(g6)+12))
	if y == 0 {
		goto i
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if a2 == 0 {
		goto W
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(g6)+16))
	c7 = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	if a3 == c7 {
		goto cZ
	}
	if a3 == 0 {
		goto c0
	}
	if c7 == 0 {
		goto c1
	}
	c8 = a3
	c9 = c7
c2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g7 = int32(*(*uint8)(unsafe.Add(a, uint32(c8))))
	nG = int32(*(*uint8)(unsafe.Add(a, uint32(c9))))
	if g7 != nG {
		goto c3
	}
	g8 = 1
	if g7 != 0 {
		c8 = c8 + g8
		c9 = c9 + g8
		goto c2
	}
	a4 = 1
F:
	if a4 == 0 {
		goto aH
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(a2)+76))
	an = 0
	if base.B2i32(a5 == an)|base.B2i32(y == an) != 0 {
		Q = an
		goto x
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	if g9 == 0 {
		Q = an
		goto x
	}
	ha = *(*int32)(unsafe.Add(a, uint32(a5)+16))
	hb = base.I32_rotl(ha, int32(15))
	hc = ha ^ 15104
	hd = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if hd != 0 {
		goto c4
	}
	dc = hc
	hj = hb
c5:
	hk = *(*int32)(unsafe.Add(a, uint32(a5)))
	hl = dc * 81
	hm = 7
	dd = 5
	de = base.I32_rotl(hl+base.I32_rotl(hj+dc*9, hm)*dd, hm) * dd
	df = de ^ hl + base.I32_rotl(de, int32(14))
	dg = df ^ de + base.I32_rotl(df, int32(26))
	hn = dg ^ df + base.I32_rotl(dg, dd)
	ho = hn ^ dg + base.I32_rotl(hn, int32(24))
	dh = g9 - 1
	hp = ho & dh
	hq = hk + hp*20
	hr = *(*int32)(unsafe.Add(a, uint32(hq)))
	if hr == 0 {
		Q = an
		goto x
	}
	P = hq
	di = 0
	hs = hr
c6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if hs != ho|-2147483648 {
		goto X
	}
	nH = *(*int32)(unsafe.Add(a, uint32(a5)+12))
	ht = *(*int32)(unsafe.Add(a, uint32(P)+4))
	if base.B2i32(nH == 0)|base.B2i32(ht != y) != 0 {
		goto aI
	}
	nI = *(*int32)(unsafe.Add(a, uint32(P)+8))
	if nI != 0 {
		goto aI
	}
	nJ = *(*int32)(unsafe.Add(a, uint32(P)+12))
	if nJ == 0 {
		goto aJ
	}
aI:
	m.StepsLeft = b - 1
	nK = Fn17663(m, ht, y)
	a = m.M
	b = m.StepsLeft
	if nK != 0 {
		goto X
	}
	nL = *(*int32)(unsafe.Add(a, uint32(P)+8))
	if nL != 0 {
		goto X
	}
	nM = *(*int32)(unsafe.Add(a, uint32(P)+12))
	if nM == 0 {
		goto aJ
	}
X:
	hu = di + (hp + 1)
	if hu&dh != 0 {
		goto c7
	}
	dj = hk
c8:
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	if dk == 0 {
		Q = an
		goto x
	}
	hv = di + 1
	if uint32(hv) <= uint32((hu-dk)&dh) {
		P = dj
		di = hv
		hs = dk
		goto c6
	}
	Q = an
x:
	if Q == 0 {
		goto aH
	}
	nO = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(nO)+4)) = Q
	a9 = Q
	goto aE
cw:
	gT = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if gT != 0 {
		goto c9
	}
da:
	nF = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if nF != 3069 {
		goto g
	}
	i = -1
	j = d
	h = e
	k = f
	goto b
cB:
	mI = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if mI != 16 {
		goto Y
	}
	mJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if mJ != 0 {
		goto Y
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if aV == 0 {
		goto G
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if x == 0 {
		goto G
	}
	aW = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cv = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	if aW == cv {
		goto db
	}
	if aW == 0 {
		goto dc
	}
	if cv == 0 {
		goto dd
	}
	cw = aW
	cx = cv
de:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fF = int32(*(*uint8)(unsafe.Add(a, uint32(cw))))
	mK = int32(*(*uint8)(unsafe.Add(a, uint32(cx))))
	if fF != mK {
		goto df
	}
	fG = 1
	if fF != 0 {
		cw = cw + fG
		cx = cx + fG
		goto de
	}
	aX = 1
H:
	if aX != 0 {
		goto dg
	}
dh:
	f4 = *(*int32)(unsafe.Add(a, uint32(aV)+48))
	if f4 == 0 {
		goto di
	}
	mS = *(*int32)(unsafe.Add(a, uint32(f4)+8))
	f5 = mS
dj:
	if f5 < 2 {
		goto G
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(aV)+48))
	if aW != 0 {
		goto dk
	}
	aG = 8925670
dl:
	ah = 0
	if base.B2i32(aZ == ah)|base.B2i32(aG == ah) != 0 {
		ai = ah
		goto y
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	if f6 == 0 {
		ai = ah
		goto y
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(aZ)+16))
	f8 = base.I32_rotl(f7, int32(15))
	f9 = f7 ^ 15104
	ga = int32(*(*uint8)(unsafe.Add(a, uint32(aG))))
	if ga != 0 {
		goto dm
	}
	cL = f9
	gg = f8
dn:
	gh = *(*int32)(unsafe.Add(a, uint32(aZ)))
	gi = cL * 81
	gj = 7
	cM = 5
	cN = base.I32_rotl(gi+base.I32_rotl(gg+cL*9, gj)*cM, gj) * cM
	cO = cN ^ gi + base.I32_rotl(cN, int32(14))
	cP = cO ^ cN + base.I32_rotl(cO, int32(26))
	gk = cP ^ cO + base.I32_rotl(cP, cM)
	gl = gk ^ cP + base.I32_rotl(gk, int32(24))
	cQ = f6 - 1
	gm = gl & cQ
	gn = gh + gm*20
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	if gp == 0 {
		ai = ah
		goto y
	}
	K = gn
	cR = 0
	gq = gp
do:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if gq != gl|-2147483648 {
		goto Z
	}
	mT = *(*int32)(unsafe.Add(a, uint32(aZ)+12))
	gr = *(*int32)(unsafe.Add(a, uint32(K)+4))
	if base.B2i32(mT == 0)|base.B2i32(gr != aG) != 0 {
		goto aK
	}
	mU = *(*int32)(unsafe.Add(a, uint32(K)+8))
	if mU != 0 {
		goto aK
	}
	mV = *(*int32)(unsafe.Add(a, uint32(K)+12))
	if mV == 0 {
		goto aL
	}
aK:
	m.StepsLeft = b - 1
	mW = Fn17663(m, gr, aG)
	a = m.M
	b = m.StepsLeft
	if mW != 0 {
		goto Z
	}
	mX = *(*int32)(unsafe.Add(a, uint32(K)+8))
	if mX != 0 {
		goto Z
	}
	mY = *(*int32)(unsafe.Add(a, uint32(K)+12))
	if mY == 0 {
		goto aL
	}
Z:
	gs = cR + (gm + 1)
	if gs&cQ != 0 {
		goto dp
	}
	cS = gh
dq:
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	if cT == 0 {
		ai = ah
		goto y
	}
	gt = cR + 1
	if uint32(gt) <= uint32((gs-cT)&cQ) {
		K = cS
		cR = gt
		gq = cT
		goto do
	}
	ai = ah
y:
	if ai == 0 {
		goto G
	}
	m0 = *(*int32)(unsafe.Add(a, uint32(ai)+52))
	a0 = *(*int32)(unsafe.Add(a, uint32(m0)+36))
	aj = 0
	if base.B2i32(a0 == aj)|base.B2i32(x == aj) != 0 {
		ak = aj
		goto z
	}
	gu = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	if gu == 0 {
		ak = aj
		goto z
	}
	gv = *(*int32)(unsafe.Add(a, uint32(a0)+16))
	gw = base.I32_rotl(gv, int32(15))
	gx = gv ^ 15104
	gy = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if gy != 0 {
		goto dr
	}
	cW = gx
	gE = gw
ds:
	gF = *(*int32)(unsafe.Add(a, uint32(a0)))
	gG = cW * 81
	gH = 7
	cX = 5
	cY = base.I32_rotl(gG+base.I32_rotl(gE+cW*9, gH)*cX, gH) * cX
	cZ = cY ^ gG + base.I32_rotl(cY, int32(14))
	c0 = cZ ^ cY + base.I32_rotl(cZ, int32(26))
	gI = c0 ^ cZ + base.I32_rotl(c0, cX)
	gJ = gI ^ c0 + base.I32_rotl(gI, int32(24))
	c1 = gu - 1
	gK = gJ & c1
	gL = gF + gK*20
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	if gM == 0 {
		ak = aj
		goto z
	}
	L = gL
	c2 = 0
	gN = gM
dt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if gN != gJ|-2147483648 {
		goto aa
	}
	m1 = *(*int32)(unsafe.Add(a, uint32(a0)+12))
	gO = *(*int32)(unsafe.Add(a, uint32(L)+4))
	if base.B2i32(m1 == 0)|base.B2i32(gO != x) != 0 {
		goto aM
	}
	m2 = *(*int32)(unsafe.Add(a, uint32(L)+8))
	if m2 != 0 {
		goto aM
	}
	m3 = *(*int32)(unsafe.Add(a, uint32(L)+12))
	if m3 == 0 {
		goto aN
	}
aM:
	m.StepsLeft = b - 1
	m4 = Fn17663(m, gO, x)
	a = m.M
	b = m.StepsLeft
	if m4 != 0 {
		goto aa
	}
	m5 = *(*int32)(unsafe.Add(a, uint32(L)+8))
	if m5 != 0 {
		goto aa
	}
	m6 = *(*int32)(unsafe.Add(a, uint32(L)+12))
	if m6 == 0 {
		goto aN
	}
aa:
	gP = c2 + (gK + 1)
	if gP&c1 != 0 {
		goto du
	}
	c3 = gF
dv:
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	if c4 == 0 {
		ak = aj
		goto z
	}
	gQ = c2 + 1
	if uint32(gQ) <= uint32((gP-c4)&c1) {
		L = c3
		c2 = gQ
		gN = c4
		goto dt
	}
	ak = aj
z:
	if ak != 0 {
		gS = ak
		goto aO
	}
G:
	gR = 0
	m8 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	m9 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	na = *(*int32)(unsafe.Add(a, uint32(c)+16))
	nb = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	Fn5874(m, l0, gR, m8, 8632704, m9, na, nb, gR)
	a = m.M
	b = m.StepsLeft
	nc = m.ExcPending
	if nc != 0 {
		goto a
	}
Y:
	nd = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if nd != 3069 {
		goto g
	}
	i = -1
	j = d
	h = e
	k = f
	goto b
cA:
	aF = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if aF == 0 {
		goto ab
	}
	mt = *(*int32)(unsafe.Add(a, uint32(aF)))
	if mt != 2000 {
		goto ab
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	cs = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	ct = *(*int32)(unsafe.Add(a, uint32(aF)+16))
	if aT == 0 {
		goto dw
	}
	if cs == 0 {
		goto dx
	}
	mu = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	m.StepsLeft = b - 1
	mv = Fn5031(m, ct, mu)
	a = m.M
	b = m.StepsLeft
	if mv != 0 {
		goto dy
	}
dz:
	mx = *(*int32)(unsafe.Add(a, uint32(aT)+48))
	m.StepsLeft = b - 1
	my = Fn5125(m, mx)
	a = m.M
	b = m.StepsLeft
	if my < 2 {
		goto dA
	}
	mz = *(*int32)(unsafe.Add(a, uint32(aT)+48))
	if ct != 0 {
		goto dB
	}
	fD = 8925670
dC:
	m.StepsLeft = b - 1
	fE = Fn5118(m, mz, fD)
	a = m.M
	b = m.StepsLeft
	if fE == 0 {
		cu = 0
		goto aP
	}
	mA = *(*int32)(unsafe.Add(a, uint32(fE)+52))
	mB = *(*int32)(unsafe.Add(a, uint32(mA)+32))
	m.StepsLeft = b - 1
	mC = Fn5118(m, mB, cs)
	a = m.M
	b = m.StepsLeft
	cu = mC
aP:
	aU = cu
ac:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aU
	if aU != 0 {
		goto ab
	}
	mD = *(*int32)(unsafe.Add(a, uint32(c)+20))
	mE = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	mF = *(*int32)(unsafe.Add(a, uint32(aF)+16))
	m.StepsLeft = b - 1
	Fn5874(m, l0, c, mD, 8632704, mE, mF, 15, 0)
	a = m.M
	b = m.StepsLeft
	mG = m.ExcPending
	if mG != 0 {
		goto a
	}
ab:
	mH = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if mH != 3069 {
		goto g
	}
	i = -1
	j = d
	h = e
	k = f
	goto b
cy:
	fA = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if fA&256 != 0 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = fA | 256
	mg = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if mg != 0 {
		goto I
	}
	fB = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if fB != 0 {
		goto dD
	}
	m.StepsLeft = b - 1
	mq = Fn5989(m, 46)
	a = m.M
	b = m.StepsLeft
	mr = m.ExcPending
	if mr != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = mq
I:
	ms = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ms != 3069 {
		goto g
	}
	i = -1
	j = d
	h = e
	k = f
	goto b
cv:
	ll = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if ll != 0 {
		goto dE
	}
	lm = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	ln = *(*int32)(unsafe.Add(a, uint32(c)+56))
	lo = *(*int32)(unsafe.Add(a, uint32(c)+60))
	m.StepsLeft = b - 1
	ff = Fn5873(m, lm, ln, lo)
	a = m.M
	b = m.StepsLeft
	lp = m.ExcPending
	if lp != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = ff
	if ff == 0 {
		goto cP
	}
	lq = *(*int32)(unsafe.Add(a, uint32(c)))
	fg = lq
dF:
	switch fg - 1 {
	case 0:
		goto dG
	default:
	case 3:
		goto aQ
	}
dH:
	bu = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if bu == 0 {
		goto c
	}
	lS = *(*int32)(unsafe.Add(a, uint32(bu)))
	if lS != 25 {
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(bu)+12))
	if I == 0 {
		goto c
	}
	lT = *(*int32)(unsafe.Add(a, uint32(I)))
	if lT != 2000 {
		goto c
	}
	fs = 0
	*(*int32)(unsafe.Add(a, uint32(bu)+12)) = fs
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	lU = *(*int32)(unsafe.Add(a, uint32(I)+8))
	bv = *(*int32)(unsafe.Add(a, uint32(I)+12))
	bw = *(*int32)(unsafe.Add(a, uint32(I)+16))
	switch lU - 14 {
	case 0:
		goto dI
	default:
		bx = fs
	case 3:
		goto dJ
	}
ad:
	aE = bx
J:
	if aE == 0 {
		goto dK
	}
	cq = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	if cq == 0 {
		goto dL
	}
	by = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(by)+12)) = cq
	mc = *(*int32)(unsafe.Add(a, uint32(cq)))
	if mc != 8 {
		goto c
	}
	md = *(*int32)(unsafe.Add(a, uint32(by)+20))
	if md == 1 {
		goto c
	}
	fy = 0
	fz = *(*int32)(unsafe.Add(a, uint32(by)))
	switch fz - 2 {
	case 0, 19, 20, 21, 22:
		goto dM
	case 1, 7, 8, 9, 10, 11, 16, 17, 18:
		cr = fy
		goto aR
	case 2, 3, 12:
		ae = 36
		goto m
	case 4, 5, 6:
		goto dN
	case 13:
		goto dO
	case 14:
		goto dP
	case 15, 23:
		goto dQ
	case 24:
		goto dR
	default:
	}
	if fz != 2000 {
		cr = fy
		goto aR
	}
dR:
	ae = 20
m:
	me = *(*int32)(unsafe.Add(a, uint32(by+ae)))
	cr = me
aR:
	aS = 0
	m.StepsLeft = b - 1
	Fn5828(m, l0, 3091, cr, aS, 8541993, aS, aS, aS, aS)
	a = m.M
	b = m.StepsLeft
	mf = m.ExcPending
	if mf != 0 {
		goto a
	}
	goto c
cx:
	m.StepsLeft = b - 1
	Fn5872(m, c, l0)
	a = m.M
	b = m.StepsLeft
	lj = m.ExcPending
	if lj != 0 {
		goto a
	}
	lk = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if lk != 3069 {
		goto g
	}
	i = -1
	j = d
	h = e
	k = f
	goto b
aQ:
	fh = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if fh&128 != 0 {
		goto dS
	}
	if fh&64 == 0 {
		goto c
	}
	lI = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if lI != 0 {
		goto c
	}
	fq = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if fq == 0 {
		goto c
	}
	lJ = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	lK = *(*int32)(unsafe.Add(a, uint32(c)+60))
	m.StepsLeft = b - 1
	bt = Fn5873(m, lJ, fq, lK)
	a = m.M
	b = m.StepsLeft
	lL = m.ExcPending
	if lL != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = bt
	if bt == 0 {
		goto aS
	}
	lM = *(*int32)(unsafe.Add(a, uint32(bt)))
	switch lM - 1 {
	case 0:
		goto dT
	default:
	case 3:
		goto c
	}
aS:
	fr = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = fr
	lO = *(*int32)(unsafe.Add(a, uint32(c)+36))
	lP = *(*int32)(unsafe.Add(a, uint32(c)+56))
	lQ = *(*int32)(unsafe.Add(a, uint32(c)+60))
	m.StepsLeft = b - 1
	Fn5874(m, l0, c, lO, 8663332, lP, lQ, 4, fr)
	a = m.M
	b = m.StepsLeft
	lR = m.ExcPending
	if lR != 0 {
		goto a
	}
	goto c
dG:
	lr = *(*int32)(unsafe.Add(a, uint32(c)+88))
	if lr == 45 {
		goto dH
	}
	goto aQ
dE:
	fg = ci
	goto dF
dS:
	fi = *(*int32)(unsafe.Add(a, uint32(c)+92))
	if fi == 0 {
		goto dU
	}
	ac = fi
	br = 0
dV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ls = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	fj = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	fk = *(*int32)(unsafe.Add(a, uint32(fj)+12))
	fl = *(*int32)(unsafe.Add(a, uint32(fj)+16))
	m.StepsLeft = b - 1
	bs = Fn5873(m, ls, fk, fl)
	a = m.M
	b = m.StepsLeft
	lt = m.ExcPending
	if lt != 0 {
		goto a
	}
	if bs == 0 {
		goto aT
	}
	lu = *(*int32)(unsafe.Add(a, uint32(bs)))
	switch lu - 1 {
	case 0:
		goto dW
	default:
	case 3:
		goto aU
	}
aT:
	lw = *(*int32)(unsafe.Add(a, uint32(c)+36))
	m.StepsLeft = b - 1
	Fn5874(m, l0, c, lw, 8492861, fk, fl, 4, 0)
	a = m.M
	b = m.StepsLeft
	lx = m.ExcPending
	if lx != 0 {
		goto a
	}
	cj = *(*int32)(unsafe.Add(a, uint32(ac)))
	if br == 0 {
		goto dX
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = cj
dY:
	ly = *(*int32)(unsafe.Add(a, _consts[75]))
	m.StepsLeft = b - 1
	m.T0[ly].(func(*base.Module, int32))(m, ac)
	a = m.M
	b = m.StepsLeft
	lz = m.ExcPending
	if lz != 0 {
		goto a
	}
	ck = br
	cl = cj
dZ:
	if cl != 0 {
		ac = cl
		br = ck
		goto dV
	}
	fm = ck
d0:
	fn = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if fn == 0 {
		goto c
	}
	cm = fn
	cn = fm
d1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lB = *(*int32)(unsafe.Add(a, _consts[76]))
	m.StepsLeft = b - 1
	aC = m.T0[lB].(func(*base.Module, int32) int32)(m, 8)
	a = m.M
	b = m.StepsLeft
	lC = m.ExcPending
	if lC != 0 {
		goto a
	}
	if aC == 0 {
		goto d2
	}
	fo = 0
	*(*int32)(unsafe.Add(a, uint32(aC))) = fo
	*(*int32)(unsafe.Add(a, uint32(aC)+4)) = cm
	if cn == fo {
		goto d3
	}
	*(*int32)(unsafe.Add(a, uint32(cn))) = aC
d4:
	fp = *(*int32)(unsafe.Add(a, uint32(cm)+4))
	if fp != 0 {
		cm = fp
		cn = aC
		goto d1
	}
	goto c
dU:
	fm = 0
	goto d0
aU:
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = bs
	lA = *(*int32)(unsafe.Add(a, uint32(ac)))
	ck = ac
	cl = lA
	goto dZ
dW:
	lv = *(*int32)(unsafe.Add(a, uint32(bs)+88))
	if lv != 45 {
		goto aU
	}
	goto aT
dX:
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = cj
	goto dY
d2:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2
	lD = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = lD + 1
	lE = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	lF = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	lG = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	Fn5490(m, lE, lF, lG, 16, 0)
	a = m.M
	b = m.StepsLeft
	lH = m.ExcPending
	if lH != 0 {
		goto a
	}
	goto c
d3:
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = aC
	goto d4
dT:
	lN = *(*int32)(unsafe.Add(a, uint32(bt)+88))
	if lN != 45 {
		goto c
	}
	goto aS
dI:
	m.StepsLeft = b - 1
	l6 = Fn5954(m, aD, bv, bw)
	a = m.M
	b = m.StepsLeft
	bx = l6
	goto ad
dJ:
	if aD == 0 {
		goto d5
	}
	if bv == 0 {
		goto d6
	}
	lV = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	m.StepsLeft = b - 1
	lW = Fn5031(m, bw, lV)
	a = m.M
	b = m.StepsLeft
	if lW != 0 {
		goto d7
	}
d8:
	lY = *(*int32)(unsafe.Add(a, uint32(aD)+48))
	m.StepsLeft = b - 1
	lZ = Fn5125(m, lY)
	a = m.M
	b = m.StepsLeft
	if lZ < 2 {
		goto d9
	}
	l2 = *(*int32)(unsafe.Add(a, uint32(aD)+48))
	if bw != 0 {
		goto ea
	}
	fu = 8925670
eb:
	m.StepsLeft = b - 1
	fv = Fn5118(m, l2, fu)
	a = m.M
	b = m.StepsLeft
	if fv == 0 {
		bx = 0
		goto ad
	}
	l3 = *(*int32)(unsafe.Add(a, uint32(fv)+52))
	l4 = *(*int32)(unsafe.Add(a, uint32(l3)+56))
	m.StepsLeft = b - 1
	l5 = Fn5118(m, l4, bv)
	a = m.M
	b = m.StepsLeft
	aE = l5
	goto J
d5:
	aE = 0
	goto J
d6:
	aE = 0
	goto J
d7:
	lX = *(*int32)(unsafe.Add(a, uint32(aD)+56))
	m.StepsLeft = b - 1
	ft = Fn5118(m, lX, bv)
	a = m.M
	b = m.StepsLeft
	if ft != 0 {
		bx = ft
		goto ad
	}
	goto d8
d9:
	aE = 0
	goto J
ea:
	fu = bw
	goto eb
dK:
	co = 0
	fw = *(*int32)(unsafe.Add(a, uint32(c)+28))
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	switch fx - 2 {
	case 0, 19, 20, 21, 22:
		goto ec
	case 1, 7, 8, 9, 10, 11, 16, 17, 18:
		cp = co
		goto aV
	case 2, 3, 12:
		ad = 36
		goto n
	case 4, 5, 6:
		goto ed
	case 13:
		goto ee
	case 14:
		goto ef
	case 15, 23:
		goto eg
	case 24:
		goto eh
	default:
	}
	if fx != 2000 {
		cp = co
		goto aV
	}
eh:
	ad = 20
n:
	l7 = *(*int32)(unsafe.Add(a, uint32(fw+ad)))
	cp = l7
aV:
	l8 = *(*int32)(unsafe.Add(a, uint32(I)+12))
	l9 = *(*int32)(unsafe.Add(a, uint32(I)+16))
	ma = *(*int32)(unsafe.Add(a, uint32(I)+8))
	m.StepsLeft = b - 1
	Fn5874(m, l0, co, cp, 8632704, l8, l9, ma, 0)
	a = m.M
	b = m.StepsLeft
	mb = m.ExcPending
	if mb != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	goto c
ef:
	ad = 32
	goto n
ed:
	ad = 16
	goto n
eg:
	ad = 24
	goto n
ec:
	ad = 12
	goto n
ee:
	ad = 52
	goto n
dL:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	goto c
dP:
	ae = 32
	goto m
dN:
	ae = 16
	goto m
dQ:
	ae = 24
	goto m
dM:
	ae = 12
	goto m
dO:
	ae = 52
	goto m
dD:
	mh = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	mi = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.StepsLeft = b - 1
	bz = Fn5873(m, mh, fB, mi)
	a = m.M
	b = m.StepsLeft
	mj = m.ExcPending
	if mj != 0 {
		goto a
	}
	if bz == 0 {
		goto aW
	}
	mk = *(*int32)(unsafe.Add(a, uint32(bz)))
	switch mk - 1 {
	case 0:
		goto ei
	default:
	case 3:
		goto aX
	}
aW:
	mm = *(*int32)(unsafe.Add(a, uint32(c)+52))
	mn = *(*int32)(unsafe.Add(a, uint32(c)+24))
	mo = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.StepsLeft = b - 1
	Fn5874(m, l0, c, mm, 8662809, mn, mo, 4, 0)
	a = m.M
	b = m.StepsLeft
	mp = m.ExcPending
	if mp != 0 {
		goto a
	}
	goto I
aX:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = bz
	goto I
ei:
	ml = *(*int32)(unsafe.Add(a, uint32(bz)+88))
	if ml == 45 {
		goto aW
	}
	goto aX
dw:
	aU = 0
	goto ac
dx:
	aU = 0
	goto ac
dy:
	mw = *(*int32)(unsafe.Add(a, uint32(aT)+32))
	m.StepsLeft = b - 1
	fC = Fn5118(m, mw, cs)
	a = m.M
	b = m.StepsLeft
	if fC != 0 {
		cu = fC
		goto aP
	}
	goto dz
dA:
	aU = 0
	goto ac
dB:
	fD = ct
	goto dC
aO:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = gS
	goto Y
db:
	aX = 1
	goto H
dc:
	aX = 0
	goto H
dd:
	aX = 0
	goto H
df:
	aX = 0
	goto H
dg:
	aY = *(*int32)(unsafe.Add(a, uint32(aV)+36))
	af = 0
	if base.B2i32(aY == af)|base.B2i32(x == af) != 0 {
		ag = af
		goto A
	}
	fH = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	if fH == 0 {
		ag = af
		goto A
	}
	fI = *(*int32)(unsafe.Add(a, uint32(aY)+16))
	fJ = base.I32_rotl(fI, int32(15))
	fK = fI ^ 15104
	fL = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if fL != 0 {
		goto ej
	}
	cA = fK
	fR = fJ
ek:
	fS = *(*int32)(unsafe.Add(a, uint32(aY)))
	fT = cA * 81
	fU = 7
	cB = 5
	cC = base.I32_rotl(fT+base.I32_rotl(fR+cA*9, fU)*cB, fU) * cB
	cD = cC ^ fT + base.I32_rotl(cC, int32(14))
	cE = cD ^ cC + base.I32_rotl(cD, int32(26))
	fV = cE ^ cD + base.I32_rotl(cE, cB)
	fW = fV ^ cE + base.I32_rotl(fV, int32(24))
	cF = fH - 1
	fX = fW & cF
	fY = fS + fX*20
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	if fZ == 0 {
		ag = af
		goto A
	}
	J = fY
	cG = 0
	f0 = fZ
el:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if f0 != fW|-2147483648 {
		goto ae
	}
	mL = *(*int32)(unsafe.Add(a, uint32(aY)+12))
	f1 = *(*int32)(unsafe.Add(a, uint32(J)+4))
	if base.B2i32(mL == 0)|base.B2i32(f1 != x) != 0 {
		goto aY
	}
	mM = *(*int32)(unsafe.Add(a, uint32(J)+8))
	if mM != 0 {
		goto aY
	}
	mN = *(*int32)(unsafe.Add(a, uint32(J)+12))
	if mN == 0 {
		goto aZ
	}
aY:
	m.StepsLeft = b - 1
	mO = Fn17663(m, f1, x)
	a = m.M
	b = m.StepsLeft
	if mO != 0 {
		goto ae
	}
	mP = *(*int32)(unsafe.Add(a, uint32(J)+8))
	if mP != 0 {
		goto ae
	}
	mQ = *(*int32)(unsafe.Add(a, uint32(J)+12))
	if mQ == 0 {
		goto aZ
	}
ae:
	f2 = cG + (fX + 1)
	if f2&cF != 0 {
		goto em
	}
	cH = fS
en:
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	if cI == 0 {
		ag = af
		goto A
	}
	f3 = cG + 1
	if uint32(f3) <= uint32((f2-cI)&cF) {
		J = cH
		cG = f3
		f0 = cI
		goto el
	}
	ag = af
A:
	if ag != 0 {
		gS = ag
		goto aO
	}
	goto dh
ej:
	fM = fL
	fN = fK
	cy = x + 1
	fO = fJ
eo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cz = (fN + fM&255) * 9
	fP = base.I32_rotl(cz+fO, int32(7)) * 5
	fQ = int32(*(*uint8)(unsafe.Add(a, uint32(cy))))
	if fQ != 0 {
		fM = fQ
		fN = cz
		cy = cy + 1
		fO = fP
		goto eo
	}
	cA = cz
	fR = fP
	goto ek
ep:
	mR = *(*int32)(unsafe.Add(a, uint32(J)+16))
	ag = mR
	goto A
aZ:
	goto ep
em:
	cH = J + 20
	goto en
di:
	f5 = -1
	goto dj
dk:
	aG = aW
	goto dl
dm:
	gb = ga
	gc = f9
	cJ = aG + 1
	gd = f8
eq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cK = (gc + gb&255) * 9
	ge = base.I32_rotl(cK+gd, int32(7)) * 5
	gf = int32(*(*uint8)(unsafe.Add(a, uint32(cJ))))
	if gf != 0 {
		gb = gf
		gc = cK
		cJ = cJ + 1
		gd = ge
		goto eq
	}
	cL = cK
	gg = ge
	goto dn
er:
	mZ = *(*int32)(unsafe.Add(a, uint32(K)+16))
	ai = mZ
	goto y
aL:
	goto er
dp:
	cS = K + 20
	goto dq
dr:
	gz = gy
	gA = gx
	cU = x + 1
	gB = gw
es:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cV = (gA + gz&255) * 9
	gC = base.I32_rotl(cV+gB, int32(7)) * 5
	gD = int32(*(*uint8)(unsafe.Add(a, uint32(cU))))
	if gD != 0 {
		gz = gD
		gA = cV
		cU = cU + 1
		gB = gC
		goto es
	}
	cW = cV
	gE = gC
	goto ds
et:
	m7 = *(*int32)(unsafe.Add(a, uint32(L)+16))
	ak = m7
	goto z
aN:
	goto et
du:
	c3 = L + 20
	goto dv
c9:
	E = gT
eu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = *(*int32)(unsafe.Add(a, uint32(E)+12))
	if N == 0 {
		goto o
	}
	ne = *(*int32)(unsafe.Add(a, uint32(N)))
	if ne != 2000 {
		goto o
	}
	gU = 0
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = gU
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	nf = *(*int32)(unsafe.Add(a, uint32(N)+8))
	bA = *(*int32)(unsafe.Add(a, uint32(N)+12))
	bB = *(*int32)(unsafe.Add(a, uint32(N)+16))
	switch nf - 14 {
	case 0:
		goto ev
	default:
		bC = gU
	case 3:
		goto ew
	}
af:
	O = bC
K:
	if O == 0 {
		goto ex
	}
	nv = *(*int32)(unsafe.Add(a, uint32(O)))
	if nv != 17 {
		goto a0
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(O)+12))
	if gZ == 0 {
		goto o
	}
	nw = *(*int32)(unsafe.Add(a, uint32(gZ)))
	if nw != 8 {
		goto a0
	}
	g0 = 0
	g1 = *(*int32)(unsafe.Add(a, uint32(E)))
	switch g1 - 2 {
	case 0, 19, 20, 21, 22:
		goto ey
	case 1, 7, 8, 9, 10, 11, 16, 17, 18:
		bD = g0
		goto a1
	case 2, 3, 12:
		am = 36
		goto p
	case 4, 5, 6:
		goto ez
	case 13:
		goto eA
	case 14:
		goto eB
	case 15, 23:
		goto eC
	case 24:
		goto eD
	default:
	}
	if g1 != 2000 {
		bD = g0
		goto a1
	}
eD:
	am = 20
p:
	nx = *(*int32)(unsafe.Add(a, uint32(E+am)))
	bD = nx
a1:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	m.StepsLeft = b - 1
	Fn5838(m, d+12, l0, bD)
	a = m.M
	b = m.StepsLeft
	ny = m.ExcPending
	if ny != 0 {
		goto a
	}
	nz = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.StepsLeft = b - 1
	g2 = Fn5042(m, nz, 8476840)
	a = m.M
	b = m.StepsLeft
	nA = m.ExcPending
	if nA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = g2
	m.StepsLeft = b - 1
	g3 = Fn5042(m, g2, 8980603)
	a = m.M
	b = m.StepsLeft
	nB = m.ExcPending
	if nB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = g3
	a1 = 0
	m.StepsLeft = b - 1
	Fn5829(m, l0, 2, 3091, bD, a1, g3, a1, a1, a1, a1)
	a = m.M
	b = m.StepsLeft
	nC = m.ExcPending
	if nC != 0 {
		goto a
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if g4 == 0 {
		goto o
	}
	nD = *(*int32)(unsafe.Add(a, _consts[75]))
	m.StepsLeft = b - 1
	m.T0[nD].(func(*base.Module, int32))(m, g4)
	a = m.M
	b = m.StepsLeft
	nE = m.ExcPending
	if nE != 0 {
		goto a
	}
o:
	g5 = *(*int32)(unsafe.Add(a, uint32(E)+8))
	if g5 != 0 {
		E = g5
		goto eu
	}
	goto da
ev:
	m.StepsLeft = b - 1
	np = Fn5954(m, aH, bA, bB)
	a = m.M
	b = m.StepsLeft
	bC = np
	goto af
ew:
	if aH == 0 {
		goto eE
	}
	if bA == 0 {
		goto eF
	}
	ng = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	m.StepsLeft = b - 1
	nh = Fn5031(m, bB, ng)
	a = m.M
	b = m.StepsLeft
	if nh != 0 {
		goto eG
	}
eH:
	nj = *(*int32)(unsafe.Add(a, uint32(aH)+48))
	m.StepsLeft = b - 1
	nk = Fn5125(m, nj)
	a = m.M
	b = m.StepsLeft
	if nk < 2 {
		goto eI
	}
	nl = *(*int32)(unsafe.Add(a, uint32(aH)+48))
	if bB != 0 {
		goto eJ
	}
	gW = 8925670
eK:
	m.StepsLeft = b - 1
	gX = Fn5118(m, nl, gW)
	a = m.M
	b = m.StepsLeft
	if gX == 0 {
		bC = 0
		goto af
	}
	nm = *(*int32)(unsafe.Add(a, uint32(gX)+52))
	nn = *(*int32)(unsafe.Add(a, uint32(nm)+56))
	m.StepsLeft = b - 1
	no = Fn5118(m, nn, bA)
	a = m.M
	b = m.StepsLeft
	O = no
	goto K
eE:
	O = 0
	goto K
eF:
	O = 0
	goto K
eG:
	ni = *(*int32)(unsafe.Add(a, uint32(aH)+56))
	m.StepsLeft = b - 1
	gV = Fn5118(m, ni, bA)
	a = m.M
	b = m.StepsLeft
	if gV != 0 {
		bC = gV
		goto af
	}
	goto eH
eI:
	O = 0
	goto K
eJ:
	gW = bB
	goto eK
ex:
	c5 = 0
	gY = *(*int32)(unsafe.Add(a, uint32(E)))
	switch gY - 2 {
	case 0, 19, 20, 21, 22:
		goto eL
	case 1, 7, 8, 9, 10, 11, 16, 17, 18:
		c6 = c5
		goto a2
	case 2, 3, 12:
		al = 36
		goto q
	case 4, 5, 6:
		goto eM
	case 13:
		goto eN
	case 14:
		goto eO
	case 15, 23:
		goto eP
	case 24:
		goto eQ
	default:
	}
	if gY != 2000 {
		c6 = c5
		goto a2
	}
eQ:
	al = 20
q:
	nq = *(*int32)(unsafe.Add(a, uint32(E+al)))
	c6 = nq
a2:
	nr = *(*int32)(unsafe.Add(a, uint32(N)+12))
	ns = *(*int32)(unsafe.Add(a, uint32(N)+16))
	nt = *(*int32)(unsafe.Add(a, uint32(N)+8))
	m.StepsLeft = b - 1
	Fn5874(m, l0, c5, c6, 8632704, nr, ns, nt, 0)
	a = m.M
	b = m.StepsLeft
	nu = m.ExcPending
	if nu != 0 {
		goto a
	}
	goto o
eO:
	al = 32
	goto q
eM:
	al = 16
	goto q
eP:
	al = 24
	goto q
eL:
	al = 12
	goto q
eN:
	al = 52
	goto q
a0:
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = O
	goto o
eB:
	am = 32
	goto p
ez:
	am = 16
	goto p
eC:
	am = 24
	goto p
ey:
	am = 12
	goto p
eA:
	am = 52
	goto p
a3:
	n5 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	n6 = *(*int32)(unsafe.Add(a, uint32(dH)+12))
	n7 = *(*int32)(unsafe.Add(a, uint32(dH)+16))
	m.StepsLeft = b - 1
	Fn5874(m, l0, c, n5, 8534959, n6, n7, 23, 0)
	a = m.M
	b = m.StepsLeft
	n8 = m.ExcPending
	if n8 != 0 {
		goto a
	}
	goto i
eR:
	nX = *(*int32)(unsafe.Add(a, uint32(ap)+52))
	a7 = *(*int32)(unsafe.Add(a, uint32(nX)+76))
	aq = 0
	if base.B2i32(a7 == aq)|base.B2i32(y == aq) != 0 {
		T = aq
		goto B
	}
	hW = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	if hW == 0 {
		T = aq
		goto B
	}
	hX = *(*int32)(unsafe.Add(a, uint32(a7)+16))
	hY = base.I32_rotl(hX, int32(15))
	hZ = hX ^ 15104
	h0 = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if h0 != 0 {
		goto eS
	}
	dy = hZ
	h6 = hY
eT:
	h7 = *(*int32)(unsafe.Add(a, uint32(a7)))
	h8 = dy * 81
	h9 = 7
	dz = 5
	dA = base.I32_rotl(h8+base.I32_rotl(h6+dy*9, h9)*dz, h9) * dz
	dB = dA ^ h8 + base.I32_rotl(dA, int32(14))
	dC = dB ^ dA + base.I32_rotl(dB, int32(26))
	ia = dC ^ dB + base.I32_rotl(dC, dz)
	ib = ia ^ dC + base.I32_rotl(ia, int32(24))
	dD = hW - 1
	ic = ib & dD
	id = h7 + ic*20
	ie = *(*int32)(unsafe.Add(a, uint32(id)))
	if ie == 0 {
		T = aq
		goto B
	}
	S = id
	dE = 0
	ig = ie
eU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ig != ib|-2147483648 {
		goto ag
	}
	nY = *(*int32)(unsafe.Add(a, uint32(a7)+12))
	ih = *(*int32)(unsafe.Add(a, uint32(S)+4))
	if base.B2i32(nY == 0)|base.B2i32(ih != y) != 0 {
		goto a4
	}
	nZ = *(*int32)(unsafe.Add(a, uint32(S)+8))
	if nZ != 0 {
		goto a4
	}
	n0 = *(*int32)(unsafe.Add(a, uint32(S)+12))
	if n0 == 0 {
		goto a5
	}
a4:
	m.StepsLeft = b - 1
	n1 = Fn17663(m, ih, y)
	a = m.M
	b = m.StepsLeft
	if n1 != 0 {
		goto ag
	}
	n2 = *(*int32)(unsafe.Add(a, uint32(S)+8))
	if n2 != 0 {
		goto ag
	}
	n3 = *(*int32)(unsafe.Add(a, uint32(S)+12))
	if n3 == 0 {
		goto a5
	}
ag:
	ii = dE + (ic + 1)
	if ii&dD != 0 {
		goto eV
	}
	dF = h7
eW:
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	if dG == 0 {
		T = aq
		goto B
	}
	ij = dE + 1
	if uint32(ij) <= uint32((ii-dG)&dD) {
		S = dF
		dE = ij
		ig = dG
		goto eU
	}
	T = aq
B:
	ik = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(ik)+4)) = T
	if T != 0 {
		a9 = T
		goto aE
	}
	dH = ik
	goto a3
W:
	hV = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(hV)+4)) = 0
	dH = hV
	goto a3
aH:
	hw = *(*int32)(unsafe.Add(a, uint32(a2)+48))
	if hw == 0 {
		goto eX
	}
	nP = *(*int32)(unsafe.Add(a, uint32(hw)+8))
	hx = nP
eY:
	if hx < 2 {
		goto W
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(a2)+48))
	if a3 != 0 {
		goto eZ
	}
	aI = 8925670
e0:
	ao = 0
	if base.B2i32(a6 == ao)|base.B2i32(aI == ao) != 0 {
		ap = ao
		goto C
	}
	hy = *(*int32)(unsafe.Add(a, uint32(a6)+4))
	if hy == 0 {
		ap = ao
		goto C
	}
	hz = *(*int32)(unsafe.Add(a, uint32(a6)+16))
	hA = base.I32_rotl(hz, int32(15))
	hB = hz ^ 15104
	hC = int32(*(*uint8)(unsafe.Add(a, uint32(aI))))
	if hC != 0 {
		goto e1
	}
	dn = hB
	hI = hA
e2:
	hJ = *(*int32)(unsafe.Add(a, uint32(a6)))
	hK = dn * 81
	hL = 7
	do = 5
	dp = base.I32_rotl(hK+base.I32_rotl(hI+dn*9, hL)*do, hL) * do
	dq = dp ^ hK + base.I32_rotl(dp, int32(14))
	dr = dq ^ dp + base.I32_rotl(dq, int32(26))
	hM = dr ^ dq + base.I32_rotl(dr, do)
	hN = hM ^ dr + base.I32_rotl(hM, int32(24))
	ds = hy - 1
	hO = hN & ds
	hP = hJ + hO*20
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)))
	if hQ == 0 {
		ap = ao
		goto C
	}
	R = hP
	dt = 0
	hR = hQ
e3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if hR != hN|-2147483648 {
		goto ah
	}
	nQ = *(*int32)(unsafe.Add(a, uint32(a6)+12))
	hS = *(*int32)(unsafe.Add(a, uint32(R)+4))
	if base.B2i32(nQ == 0)|base.B2i32(hS != aI) != 0 {
		goto a6
	}
	nR = *(*int32)(unsafe.Add(a, uint32(R)+8))
	if nR != 0 {
		goto a6
	}
	nS = *(*int32)(unsafe.Add(a, uint32(R)+12))
	if nS == 0 {
		goto a7
	}
a6:
	m.StepsLeft = b - 1
	nT = Fn17663(m, hS, aI)
	a = m.M
	b = m.StepsLeft
	if nT != 0 {
		goto ah
	}
	nU = *(*int32)(unsafe.Add(a, uint32(R)+8))
	if nU != 0 {
		goto ah
	}
	nV = *(*int32)(unsafe.Add(a, uint32(R)+12))
	if nV == 0 {
		goto a7
	}
ah:
	hT = dt + (hO + 1)
	if hT&ds != 0 {
		goto e4
	}
	du = hJ
e5:
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	if dv == 0 {
		ap = ao
		goto C
	}
	hU = dt + 1
	if uint32(hU) <= uint32((hT-dv)&ds) {
		R = du
		dt = hU
		hR = dv
		goto e3
	}
	ap = ao
C:
	if ap != 0 {
		goto eR
	}
	goto W
cZ:
	a4 = 1
	goto F
c0:
	a4 = 0
	goto F
c1:
	a4 = 0
	goto F
c3:
	a4 = 0
	goto F
c4:
	he = hd
	hf = hc
	da = y + 1
	hg = hb
e6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	db = (hf + he&255) * 9
	hh = base.I32_rotl(db+hg, int32(7)) * 5
	hi = int32(*(*uint8)(unsafe.Add(a, uint32(da))))
	if hi != 0 {
		he = hi
		hf = db
		da = da + 1
		hg = hh
		goto e6
	}
	dc = db
	hj = hh
	goto c5
e7:
	nN = *(*int32)(unsafe.Add(a, uint32(P)+16))
	Q = nN
	goto x
aJ:
	goto e7
c7:
	dj = P + 20
	goto c8
eX:
	hx = -1
	goto eY
eZ:
	aI = a3
	goto e0
e1:
	hD = hC
	hE = hB
	dl = aI + 1
	hF = hA
e8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dm = (hE + hD&255) * 9
	hG = base.I32_rotl(dm+hF, int32(7)) * 5
	hH = int32(*(*uint8)(unsafe.Add(a, uint32(dl))))
	if hH != 0 {
		hD = hH
		hE = dm
		dl = dl + 1
		hF = hG
		goto e8
	}
	dn = dm
	hI = hG
	goto e2
e9:
	nW = *(*int32)(unsafe.Add(a, uint32(R)+16))
	ap = nW
	goto C
a7:
	goto e9
e4:
	du = R + 20
	goto e5
eS:
	h1 = h0
	h2 = hZ
	dw = y + 1
	h3 = hY
fa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dx = (h2 + h1&255) * 9
	h4 = base.I32_rotl(dx+h3, int32(7)) * 5
	h5 = int32(*(*uint8)(unsafe.Add(a, uint32(dw))))
	if h5 != 0 {
		h1 = h5
		h2 = dx
		dw = dw + 1
		h3 = h4
		goto fa
	}
	dy = dx
	h6 = h4
	goto eT
fb:
	n4 = *(*int32)(unsafe.Add(a, uint32(S)+16))
	T = n4
	goto B
a5:
	goto fb
eV:
	dF = S + 20
	goto eW
cQ:
	bE = 0
	goto V
cR:
	bE = 0
	goto V
cS:
	ob = *(*int32)(unsafe.Add(a, uint32(a8)+32))
	m.StepsLeft = b - 1
	il = Fn5118(m, ob, dI)
	a = m.M
	b = m.StepsLeft
	if il != 0 {
		dK = il
		goto aG
	}
	goto cT
cU:
	bE = 0
	goto V
cV:
	im = dJ
	goto cW
cX:
	io = 0
	oi = *(*int32)(unsafe.Add(a, uint32(c)+4))
	oj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ok = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	Fn5874(m, l0, io, oi, 8632704, oj, ok, 15, io)
	a = m.M
	b = m.StepsLeft
	ol = m.ExcPending
	if ol != 0 {
		goto a
	}
	goto cY
cM:
	ba = 0
	m.StepsLeft = b - 1
	Fn5828(m, l0, 3080, ba, c, 8632590, ba, ba, ba, ba)
	a = m.M
	b = m.StepsLeft
	os = m.ExcPending
	if os != 0 {
		goto a
	}
	ot = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(ot)+4)) = 0
	goto i
aF:
	m.StepsLeft = b - 1
	oE = Fn5042(m, is, 8909130)
	a = m.M
	b = m.StepsLeft
	oF = m.ExcPending
	if oF != 0 {
		goto a
	}
	bH = oE
	goto cO
cN:
	if bF == 0 {
		goto fc
	}
	bG = 0
	m.StepsLeft = b - 1
	Fn5828(m, l0, 3080, bG, c, 8920649, bF, bG, bG, bG)
	a = m.M
	b = m.StepsLeft
	ow = m.ExcPending
	if ow != 0 {
		goto a
	}
	goto i
fc:
	is = 0
	goto aF
ai:
	po = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if po == 3069 {
		goto fd
	}
	pp = *(*int32)(unsafe.Add(a, uint32(z)))
	if pp != 0 {
		q = l0
		r = d
		s = e
		t = f
		goto e
	}
	goto T
aj:
	*(*int32)(unsafe.Add(a, uint32(bb)+12)) = 0
	goto ai
a8:
	dT = 0
	m.StepsLeft = b - 1
	Fn5854(m, l0, 3075, dT, bJ, 8735365, bN, dT, dT)
	a = m.M
	b = m.StepsLeft
	pl = m.ExcPending
	if pl != 0 {
		goto a
	}
	if bN == 0 {
		goto aj
	}
	pm = *(*int32)(unsafe.Add(a, _consts[75]))
	m.StepsLeft = b - 1
	m.T0[pm].(func(*base.Module, int32))(m, bN)
	a = m.M
	b = m.StepsLeft
	pn = m.ExcPending
	if pn != 0 {
		goto a
	}
	goto aj
a9:
	m.StepsLeft = b - 1
	pj = Fn5042(m, iR, 8909130)
	a = m.M
	b = m.StepsLeft
	pk = m.ExcPending
	if pk != 0 {
		goto a
	}
	bN = pj
	goto a8
cF:
	bc = *(*int32)(unsafe.Add(a, uint32(v)+56))
	if bc == 0 {
		goto ak
	}
	o4 = int32(*(*uint8)(unsafe.Add(a, uint32(v)+36)))
	if o4&16 == 0 {
		goto ak
	}
	dP = 0
	iI = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	if dP < iI {
		goto fe
	}
ff:
	aL = 0
ba:
	if aL == 0 {
		goto ak
	}
	bM = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = bM
	iO = *(*int32)(unsafe.Add(a, uint32(aL)))
	switch iO - 2 {
	case 0, 19, 20, 21, 22:
		goto fg
	case 1, 7, 8, 9, 10, 11, 16, 17, 18:
		dS = bM
		goto bb
	case 2, 3, 12:
		av = 36
		goto r
	case 4, 5, 6:
		goto fh
	case 13:
		goto fi
	case 14:
		goto fj
	case 15, 23:
		goto fk
	case 24:
		goto fl
	default:
	}
	if iO != 2000 {
		dS = bM
		goto bb
	}
fl:
	av = 20
r:
	pb = *(*int32)(unsafe.Add(a, uint32(aL+av)))
	dS = pb
bb:
	m.StepsLeft = b - 1
	pc = Fn5880(m, d+12, v)
	a = m.M
	b = m.StepsLeft
	pd = m.ExcPending
	if pd != 0 {
		goto a
	}
	iP = 0
	m.StepsLeft = b - 1
	Fn5854(m, l0, 3073, bM, dS, 8735310, pc, iP, iP)
	a = m.M
	b = m.StepsLeft
	pe = m.ExcPending
	if pe != 0 {
		goto a
	}
	iQ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if iQ != 0 {
		goto fm
	}
fn:
	*(*int32)(unsafe.Add(a, uint32(aL)+4)) = 0
ak:
	ph = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ph == 3069 {
		goto fo
	}
	pi = *(*int32)(unsafe.Add(a, uint32(z)))
	if pi != 0 {
		q = l0
		r = d
		s = e
		t = f
		goto e
	}
	goto T
cG:
	iw = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if iw == 0 {
		goto ai
	}
	ix = *(*int32)(unsafe.Add(a, uint32(iw)+12))
	if ix != 0 {
		goto fp
	}
fq:
	dN = 0
bc:
	bb = dN
fr:
	if bb == 0 {
		goto ai
	}
	iE = 0
	iF = *(*int32)(unsafe.Add(a, uint32(bb)))
	switch iF - 2 {
	case 0, 19, 20, 21, 22:
		goto fs
	case 1, 7, 8, 9, 10, 11, 16, 17, 18:
		bJ = iE
		goto bd
	case 2, 3, 12:
		ar = 36
		goto s
	case 4, 5, 6:
		goto ft
	case 13:
		goto fu
	case 14:
		goto fv
	case 15, 23:
		goto fw
	case 24:
		goto fx
	default:
	}
	if iF != 2000 {
		bJ = iE
		goto bd
	}
fx:
	ar = 20
s:
	oV = *(*int32)(unsafe.Add(a, uint32(bb+ar)))
	bJ = oV
bd:
	bK = *(*int32)(unsafe.Add(a, uint32(v)+16))
	iG = *(*int32)(unsafe.Add(a, uint32(v)+20))
	if iG == 0 {
		goto fy
	}
	m.StepsLeft = b - 1
	oX = Fn5028(m, 8389038)
	a = m.M
	b = m.StepsLeft
	oY = m.ExcPending
	if oY != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	oZ = Fn5042(m, oX, iG)
	a = m.M
	b = m.StepsLeft
	o0 = m.ExcPending
	if o0 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	iH = Fn5042(m, oZ, 8388869)
	a = m.M
	b = m.StepsLeft
	o1 = m.ExcPending
	if o1 != 0 {
		goto a
	}
	if bK == 0 {
		iR = iH
		goto a9
	}
	m.StepsLeft = b - 1
	o2 = Fn5042(m, iH, bK)
	a = m.M
	b = m.StepsLeft
	o3 = m.ExcPending
	if o3 != 0 {
		goto a
	}
	bN = o2
	goto a8
cE:
	iv = *(*int32)(unsafe.Add(a, uint32(v)+64))
	if iv != 0 {
		goto fz
	}
fA:
	oP = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if oP == 3069 {
		goto fB
	}
	oQ = *(*int32)(unsafe.Add(a, uint32(z)))
	if oQ == 0 {
		goto T
	}
	q = l0
	r = d
	s = e
	t = f
	goto e
fz:
	m.StepsLeft = b - 1
	oN = Fn5877(m, l0, v, iv)
	a = m.M
	b = m.StepsLeft
	oO = m.ExcPending
	if oO != 0 {
		goto a
	}
	goto fA
fB:
	i = -1
	j = d
	h = e
	k = f
	goto b
fp:
	bI = ix
fC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	F = *(*int32)(unsafe.Add(a, uint32(bI)+12))
	if F == 0 {
		goto D
	}
	oR = *(*int32)(unsafe.Add(a, uint32(F)))
	switch oR - 6 {
	case 0, 1, 2:
		goto fD
	default:
	case 11:
		goto fE
	}
D:
	iD = *(*int32)(unsafe.Add(a, uint32(bI)+8))
	if iD != 0 {
		bI = iD
		goto fC
	}
	goto fq
fD:
	oU = *(*int32)(unsafe.Add(a, uint32(F)+12))
	m.StepsLeft = b - 1
	iC = Fn5878(m, v, oU)
	a = m.M
	b = m.StepsLeft
	if iC != 0 {
		dN = iC
		goto bc
	}
	goto D
fE:
	if v == F {
		goto fF
	}
	iy = *(*int32)(unsafe.Add(a, uint32(F)+28))
	if iy&1 != 0 {
		goto D
	}
	iz = *(*int32)(unsafe.Add(a, uint32(F)+12))
	if iz == 0 {
		goto D
	}
	iA = 1
	*(*int32)(unsafe.Add(a, uint32(F)+28)) = iy | iA
	oS = *(*int32)(unsafe.Add(a, uint32(iz)+12))
	m.StepsLeft = b - 1
	iB = Fn5878(m, v, oS)
	a = m.M
	b = m.StepsLeft
	oT = *(*int32)(unsafe.Add(a, uint32(F)+28))
	*(*int32)(unsafe.Add(a, uint32(F)+28)) = oT ^ iA
	if iB == 0 {
		goto D
	}
	dN = iB
	goto bc
fF:
	bb = bI
	goto fr
fv:
	ar = 32
	goto s
ft:
	ar = 16
	goto s
fw:
	ar = 24
	goto s
fs:
	ar = 12
	goto s
fu:
	ar = 52
	goto s
fy:
	if bK == 0 {
		goto fG
	}
	dO = 0
	m.StepsLeft = b - 1
	Fn5854(m, l0, 3075, dO, bJ, 8735365, bK, dO, dO)
	a = m.M
	b = m.StepsLeft
	oW = m.ExcPending
	if oW != 0 {
		goto a
	}
	goto aj
fG:
	iR = 0
	goto a9
fe:
	o5 = *(*int32)(unsafe.Add(a, uint32(bc)))
	aJ = iI
	as = o5
	dQ = dP
	iJ = dP
fH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bL = *(*int32)(unsafe.Add(a, uint32(as+dQ)))
	o6 = *(*int32)(unsafe.Add(a, uint32(bL)))
	if o6 != 2000 {
		au = aJ
		aK = as
		goto E
	}
	o7 = *(*int32)(unsafe.Add(a, uint32(bL)+8))
	if o7 != 16 {
		au = aJ
		aK = as
		goto E
	}
	at = *(*int32)(unsafe.Add(a, uint32(bL)+4))
	if at == 0 {
		au = aJ
		aK = as
		goto E
	}
	if v == at {
		aL = bL
		goto ba
	}
	dR = *(*int32)(unsafe.Add(a, uint32(at)+36))
	if dR&4|base.B2i32(dR&16 == 0) != 0 {
		au = aJ
		aK = as
		goto E
	}
	iK = *(*int32)(unsafe.Add(a, uint32(at)+56))
	if iK == 0 {
		au = aJ
		aK = as
		goto E
	}
	iL = 4
	*(*int32)(unsafe.Add(a, uint32(at)+36)) = dR | iL
	m.StepsLeft = b - 1
	iM = Fn5879(m, v, iK)
	a = m.M
	b = m.StepsLeft
	o8 = *(*int32)(unsafe.Add(a, uint32(at)+36))
	*(*int32)(unsafe.Add(a, uint32(at)+36)) = o8 ^ iL
	if iM != 0 {
		aL = iM
		goto ba
	}
	o9 = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	pa = *(*int32)(unsafe.Add(a, uint32(bc)))
	au = o9
	aK = pa
E:
	iN = iJ + 1
	if iN < au {
		aJ = au
		as = aK
		dQ = dQ + 4
		iJ = iN
		goto fH
	}
	goto ff
fj:
	av = 32
	goto r
fh:
	av = 16
	goto r
fk:
	av = 24
	goto r
fg:
	av = 12
	goto r
fi:
	av = 52
	goto r
fm:
	pf = *(*int32)(unsafe.Add(a, _consts[75]))
	m.StepsLeft = b - 1
	m.T0[pf].(func(*base.Module, int32))(m, iQ)
	a = m.M
	b = m.StepsLeft
	pg = m.ExcPending
	if pg != 0 {
		goto a
	}
	goto fn
fo:
	i = -1
	j = d
	h = e
	k = f
	goto b
fd:
	i = -1
	j = d
	h = e
	k = f
	goto b
fI:
	px = *(*int32)(unsafe.Add(a, uint32(z)))
	if px != 0 {
		q = l0
		r = d
		s = e
		t = f
		goto e
	}
	i1 = w
	dX = C
fJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	py = *(*int32)(unsafe.Add(a, uint32(dY)))
	if py != 4 {
		goto al
	}
	pz = int32(*(*uint8)(unsafe.Add(a, uint32(dY)+51)))
	if pz&32 != 0 {
		goto al
	}
	m.StepsLeft = b - 1
	pA = Fn5882(m, l0, dY)
	a = m.M
	b = m.StepsLeft
	pB = m.ExcPending
	if pB != 0 {
		goto a
	}
	pC = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if pC != 3069 {
		goto al
	}
	i = -1
	j = d
	h = e
	k = f
	goto b
U:
	i0 = iX - 1
	if i0 != 0 {
		dW = dW + 4
		iX = i0
		goto cJ
	}
	goto fI
cK:
	*(*int32)(unsafe.Add(a, uint32(aM)+36)) = iY | 1
	m.StepsLeft = b - 1
	pu = Fn5881(m, l0, aM, aM+40, iZ, 0)
	a = m.M
	b = m.StepsLeft
	pv = m.ExcPending
	if pv != 0 {
		goto a
	}
	goto cL
fK:
	pD = *(*int32)(unsafe.Add(a, uint32(z)))
	if pD != 0 {
		q = l0
		r = d
		s = e
		t = f
		goto e
	}
	i3 = w
	dZ = C
fL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bP = *(*int32)(unsafe.Add(a, uint32(dZ)))
	pE = *(*int32)(unsafe.Add(a, uint32(bP)))
	if pE != 4 {
		goto am
	}
	i4 = *(*int32)(unsafe.Add(a, uint32(bP)+92))
	if i4 == 0 {
		goto am
	}
	pF = int32(*(*uint8)(unsafe.Add(a, uint32(bP)+48)))
	if pF&128 != 0 {
		goto fM
	}
fN:
	pI = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if pI != 3069 {
		goto am
	}
	i = -1
	j = d
	h = e
	k = f
	goto b
al:
	i2 = i1 - 1
	if i2 != 0 {
		i1 = i2
		dX = dX + 4
		goto fJ
	}
	goto fK
fO:
	pJ = *(*int32)(unsafe.Add(a, uint32(z)))
	if pJ != 0 {
		q = l0
		r = d
		s = e
		t = f
		goto e
	}
	i6 = w
	d0 = C
fP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	pK = *(*int32)(unsafe.Add(a, uint32(d1)))
	if pK != 4 {
		goto an
	}
	pL = int32(*(*uint8)(unsafe.Add(a, uint32(d1)+50)))
	if pL&64 != 0 {
		goto an
	}
	m.StepsLeft = b - 1
	pM = Fn5884(m, l0, d1)
	a = m.M
	b = m.StepsLeft
	pN = m.ExcPending
	if pN != 0 {
		goto a
	}
	pO = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if pO != 3069 {
		goto an
	}
	i = -1
	j = d
	h = e
	k = f
	goto b
am:
	i5 = i3 - 1
	if i5 != 0 {
		i3 = i5
		dZ = dZ + 4
		goto fL
	}
	goto fO
fM:
	m.StepsLeft = b - 1
	pG = Fn5883(m, l0, bP, i4)
	a = m.M
	b = m.StepsLeft
	pH = m.ExcPending
	if pH != 0 {
		goto a
	}
	goto fN
fQ:
	pP = *(*int32)(unsafe.Add(a, uint32(z)))
	if pP != 0 {
		q = l0
		r = d
		s = e
		t = f
		goto e
	}
	i8 = w
	d2 = C
fR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aw = *(*int32)(unsafe.Add(a, uint32(d2)))
	pQ = *(*int32)(unsafe.Add(a, uint32(aw)))
	if pQ != 15 {
		goto be
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(aw)+48))
	if d3 == 0 {
		goto t
	}
	i9 = *(*int32)(unsafe.Add(a, uint32(aw)+44))
	if i9 == 0 {
		goto t
	}
	bQ = d3
fS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ja = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if ja == 5 {
		goto ao
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(bQ)+88))
	if d4 == 45 {
		goto ao
	}
	if ja == 1 {
		goto fT
	}
fU:
	jb = *(*int32)(unsafe.Add(a, uint32(bQ)+28))
	if jb != 0 {
		bQ = jb
		goto fS
	}
ao:
	pR = *(*int32)(unsafe.Add(a, uint32(aw)+52))
	jc = 1
	m.StepsLeft = b - 1
	jd = Fn5827(m, l0, pR, d3, i9, aw+68, jc, jc, 0)
	a = m.M
	b = m.StepsLeft
	pS = m.ExcPending
	if pS != 0 {
		goto a
	}
	if jd == 0 {
		goto t
	}
	if jd < 0 {
		goto fV
	}
	be = 0
	m.StepsLeft = b - 1
	Fn5828(m, l0, 3079, be, aw, 8715126, be, be, be, be)
	a = m.M
	b = m.StepsLeft
	p2 = m.ExcPending
	if p2 != 0 {
		goto a
	}
t:
	p4 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p4 != 3069 {
		goto be
	}
	i = -1
	j = d
	h = e
	k = f
	goto b
an:
	i7 = i6 - 1
	if i7 != 0 {
		i6 = i7
		d0 = d0 + 4
		goto fP
	}
	goto fQ
fW:
	p5 = *(*int32)(unsafe.Add(a, uint32(z)))
	if p5 != 0 {
		q = l0
		r = d
		s = e
		t = f
		goto e
	}
	jg = w
	d6 = C
fX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = *(*int32)(unsafe.Add(a, uint32(d6)))
	p6 = *(*int32)(unsafe.Add(a, uint32(u)))
	if p6 != 26 {
		goto ap
	}
	p7 = *(*int32)(unsafe.Add(a, uint32(u)+28))
	if p7 == 0 {
		goto ap
	}
	if u == 0 {
		goto f
	}
	jh = *(*int32)(unsafe.Add(a, uint32(u)+28))
	if jh == 0 {
		goto f
	}
	ax = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if ax == 0 {
		goto f
	}
	p8 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if p8 != 15 {
		goto f
	}
	p9 = *(*int32)(unsafe.Add(a, uint32(ax)+44))
	if p9 == 0 {
		goto aq
	}
	qa = int32(*(*uint8)(unsafe.Add(a, uint32(ax)+61)))
	if qa&2 == 0 {
		goto aq
	}
	qb = int32(*(*uint8)(unsafe.Add(a, uint32(u)+16)))
	if qb&1 != 0 {
		goto aq
	}
	bR = 0
	m.StepsLeft = b - 1
	Fn5854(m, l0, 3078, u, bR, 8433642, bR, bR, bR)
	a = m.M
	b = m.StepsLeft
	qc = m.ExcPending
	if qc != 0 {
		goto a
	}
f:
	qr = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if qr != 3069 {
		goto ap
	}
	i = -1
	j = d
	h = e
	k = f
	goto b
be:
	jf = i8 - 1
	if jf != 0 {
		i8 = jf
		d2 = d2 + 4
		goto fR
	}
	goto fW
fY:
	bf = 0
	m.StepsLeft = b - 1
	Fn5828(m, l0, 3090, bf, aw, 8821724, bf, bf, bf, bf)
	a = m.M
	b = m.StepsLeft
	p3 = m.ExcPending
	if p3 != 0 {
		goto a
	}
	goto t
fT:
	if d4 == 23 {
		goto fY
	}
	if d4 == 46 {
		goto ao
	}
	goto fU
fV:
	m.StepsLeft = b - 1
	pT = Fn5028(m, 8945089)
	a = m.M
	b = m.StepsLeft
	pU = m.ExcPending
	if pU != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	pV = Fn5042(m, pT, 8915969)
	a = m.M
	b = m.StepsLeft
	pW = m.ExcPending
	if pW != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	d5 = Fn5042(m, pV, 8980603)
	a = m.M
	b = m.StepsLeft
	pX = m.ExcPending
	if pX != 0 {
		goto a
	}
	pY = *(*int32)(unsafe.Add(a, uint32(l0)))
	switch pY - 1 {
	case 0:
		goto fZ
	case 1:
		je = 1818
		goto bf
	default:
	}
f0:
	if d5 == 0 {
		goto t
	}
	p0 = *(*int32)(unsafe.Add(a, _consts[75]))
	m.StepsLeft = b - 1
	m.T0[p0].(func(*base.Module, int32))(m, d5)
	a = m.M
	b = m.StepsLeft
	p1 = m.ExcPending
	if p1 != 0 {
		goto a
	}
	goto t
bf:
	bd = 0
	m.StepsLeft = b - 1
	Fn5829(m, l0, 2, je, bd, bd, d5, 8452860, bd, bd, bd)
	a = m.M
	b = m.StepsLeft
	pZ = m.ExcPending
	if pZ != 0 {
		goto a
	}
	goto f0
fZ:
	je = 3069
	goto bf
f1:
	qs = *(*int32)(unsafe.Add(a, uint32(z)))
	if qs != 0 {
		q = l0
		r = d
		s = e
		t = f
		goto e
	}
	jp = w
	ea = C
f2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ay = *(*int32)(unsafe.Add(a, uint32(ea)))
	qt = *(*int32)(unsafe.Add(a, uint32(ay)))
	if qt != 16 {
		goto L
	}
	jq = *(*int32)(unsafe.Add(a, uint32(ay)+56))
	if jq == 0 {
		goto L
	}
	qu = *(*int32)(unsafe.Add(a, uint32(jq)+4))
	if qu < 2 {
		goto L
	}
	eb = 0
	qv = m.G0
	U = qv - 16
	m.G0 = U
	l = *(*int32)(unsafe.Add(a, uint32(ay)+56))
	if l == eb {
		goto u
	}
	V = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if V < 2 {
		goto u
	}
	jr = V << 2
	W = V
	bU = jr
	bi = V - 1
	bj = eb
	X = eb
	bV = 0 - V
	ec = jr - 8
f3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	js = bj - V
	jt = *(*int32)(unsafe.Add(a, uint32(l)))
	ju = 1
	aN = W - ju
	bW = *(*int32)(unsafe.Add(a, uint32(jt+aN<<2)))
	if W != ju {
		goto f4
	}
f5:
	qS = *(*int32)(unsafe.Add(a, uint32(bW)+12))
	jO = *(*int32)(unsafe.Add(a, uint32(qS)+48))
	if jO == 0 {
		aA = X
		goto v
	}
	bX = jO
f6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jP = *(*int32)(unsafe.Add(a, uint32(bX)))
	if jP == 5 {
		aA = X
		goto v
	}
	ek = *(*int32)(unsafe.Add(a, uint32(bX)+88))
	if ek == 45 {
		aA = X
		goto v
	}
	if jP == 1 {
		goto f7
	}
f8:
	jQ = *(*int32)(unsafe.Add(a, uint32(bX)+28))
	if jQ != 0 {
		bX = jQ
		goto f6
	}
	aA = X
v:
	bY = 1
	j6 = 4
	if bY < W {
		W = aN
		bU = bU - j6
		bi = bi - bY
		bj = bj + bY
		X = aA
		bV = bV + bY
		ec = ec - j6
		goto f3
	}
u:
	m.G0 = U + 16
	rb = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if rb != 3069 {
		goto L
	}
	i = -1
	j = d
	h = e
	k = f
	goto b
ap:
	jo = jg - 1
	if jo != 0 {
		jg = jo
		d6 = d6 + 4
		goto fX
	}
	goto f1
aq:
	ji = u + 32
	qd = *(*int32)(unsafe.Add(a, uint32(u)+32))
	if qd == 0 {
		bT = ax
		goto bg
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(ax)+48))
	if d7 == 0 {
		bT = ax
		goto bg
	}
	bS = d7
f9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jj = *(*int32)(unsafe.Add(a, uint32(bS)))
	if jj == 5 {
		goto ar
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(bS)+88))
	if d8 == 45 {
		goto ar
	}
	if jj == 1 {
		goto ga
	}
gb:
	jk = *(*int32)(unsafe.Add(a, uint32(bS)+28))
	if jk != 0 {
		bS = jk
		goto f9
	}
ar:
	qe = *(*int32)(unsafe.Add(a, uint32(u)+20))
	jl = 1
	m.StepsLeft = b - 1
	jm = Fn5827(m, l0, qe, d7, jh, ji, jl, jl, 0)
	a = m.M
	b = m.StepsLeft
	qf = m.ExcPending
	if qf != 0 {
		goto a
	}
	if jm != 0 {
		goto gc
	}
	qg = *(*int32)(unsafe.Add(a, uint32(u)+12))
	bT = qg
bg:
	jn = *(*int32)(unsafe.Add(a, uint32(bT)+68))
	if jn == 0 {
		goto f
	}
	qh = int32(*(*uint8)(unsafe.Add(a, uint32(bT)+60)))
	if qh&1 != 0 {
		goto f
	}
	qi = *(*int32)(unsafe.Add(a, uint32(ji)))
	m.StepsLeft = b - 1
	qj = Fn5958(m, qi, jn)
	a = m.M
	b = m.StepsLeft
	qk = m.ExcPending
	if qk != 0 {
		goto a
	}
	if qj != 0 {
		goto f
	}
	d9 = 0
	ql = *(*int32)(unsafe.Add(a, uint32(u)+12))
	qm = *(*int32)(unsafe.Add(a, uint32(ql)+44))
	m.StepsLeft = b - 1
	Fn5854(m, l0, 3078, u, d9, 8919338, qm, d9, d9)
	a = m.M
	b = m.StepsLeft
	qn = m.ExcPending
	if qn != 0 {
		goto a
	}
	goto f
gd:
	bh = 0
	m.StepsLeft = b - 1
	Fn5828(m, l0, 3089, bh, u, 8821724, bh, bh, bh, bh)
	a = m.M
	b = m.StepsLeft
	qq = m.ExcPending
	if qq != 0 {
		goto a
	}
	goto f
gc:
	if jm < 0 {
		goto ge
	}
	bg = 0
	m.StepsLeft = b - 1
	Fn5828(m, l0, 3089, bg, u, 8715126, bg, bg, bg, bg)
	a = m.M
	b = m.StepsLeft
	qp = m.ExcPending
	if qp != 0 {
		goto a
	}
	goto f
ga:
	if d8 == 23 {
		goto gd
	}
	if d8 == 46 {
		goto ar
	}
	goto gb
ge:
	m.StepsLeft = b - 1
	Fn5826(m, l0, 8452891, 8915969)
	a = m.M
	b = m.StepsLeft
	qo = m.ExcPending
	if qo != 0 {
		goto a
	}
	goto f
gf:
	rc = *(*int32)(unsafe.Add(a, uint32(z)))
	if rc != 0 {
		q = l0
		r = d
		s = e
		t = f
		goto e
	}
	g = l0
	G = d
	bZ = z
	A = e
	H = f
	goto bz
L:
	j7 = jp - 1
	if j7 != 0 {
		jp = j7
		ea = ea + 4
		goto f2
	}
	goto gf
f4:
	jv = *(*int32)(unsafe.Add(a, uint32(bW)+12))
	qw = *(*int32)(unsafe.Add(a, uint32(jv)+8))
	jw = bi
	ed = jt + ec
gg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qx = *(*int32)(unsafe.Add(a, uint32(ed)))
	jx = *(*int32)(unsafe.Add(a, uint32(qx)+12))
	qy = *(*int32)(unsafe.Add(a, uint32(jx)+8))
	if qw != qy {
		goto bh
	}
	qz = *(*int32)(unsafe.Add(a, uint32(jv)+56))
	qA = *(*int32)(unsafe.Add(a, uint32(jx)+56))
	if qz != qA {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = 0
	qB = *(*int32)(unsafe.Add(a, uint32(ay)+32))
	m.StepsLeft = b - 1
	qC = Fn5870(m, U+12, bW)
	a = m.M
	b = m.StepsLeft
	qD = m.ExcPending
	if qD != 0 {
		goto a
	}
	ee = 0
	m.StepsLeft = b - 1
	Fn5828(m, l0, 3087, qB, ay, 8507773, qC, ee, ee, ee)
	a = m.M
	b = m.StepsLeft
	qE = m.ExcPending
	if qE != 0 {
		goto a
	}
	jy = *(*int32)(unsafe.Add(a, uint32(U)+12))
	if jy != 0 {
		goto gh
	}
gi:
	qH = *(*int32)(unsafe.Add(a, uint32(l)))
	if qH == 0 {
		goto u
	}
	az = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if az < W {
		goto u
	}
	if az == W {
		ej = aN
		goto bi
	}
	if (az+js)&3 != 0 {
		goto gj
	}
	eh = aN
gk:
	jD = az - 1
	if 4294967292 < uint32(V-(az+bj)) {
		ej = jD
		goto bi
	}
	jE = eh ^ -1 + az
	aO = eh << 2
gl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qK = *(*int32)(unsafe.Add(a, uint32(l)))
	jF = qK + aO
	ei = 4
	qL = *(*int32)(unsafe.Add(a, uint32(jF+ei)))
	*(*int32)(unsafe.Add(a, uint32(jF))) = qL
	qM = *(*int32)(unsafe.Add(a, uint32(l)))
	jG = qM + aO
	jH = 8
	qN = *(*int32)(unsafe.Add(a, uint32(jG+jH)))
	*(*int32)(unsafe.Add(a, uint32(jG+ei))) = qN
	qO = *(*int32)(unsafe.Add(a, uint32(l)))
	jI = qO + aO
	jJ = 12
	qP = *(*int32)(unsafe.Add(a, uint32(jI+jJ)))
	*(*int32)(unsafe.Add(a, uint32(jI+jH))) = qP
	qQ = *(*int32)(unsafe.Add(a, uint32(l)))
	jK = qQ + aO
	jL = 16
	qR = *(*int32)(unsafe.Add(a, uint32(jK+jL)))
	*(*int32)(unsafe.Add(a, uint32(jK+jJ))) = qR
	jM = jE - ei
	if jM != 0 {
		jE = jM
		aO = aO + jL
		goto gl
	}
	ej = jD
bi:
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = ej
	aA = X
	goto v
bh:
	jN = jw - 1
	if 0 < jN {
		jw = jN
		ed = ed - 4
		goto gg
	}
	goto f5
gh:
	qF = *(*int32)(unsafe.Add(a, _consts[75]))
	m.StepsLeft = b - 1
	m.T0[qF].(func(*base.Module, int32))(m, jy)
	a = m.M
	b = m.StepsLeft
	qG = m.ExcPending
	if qG != 0 {
		goto a
	}
	goto gi
gj:
	jz = 0
	jA = jz
	ef = bU
gm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qI = *(*int32)(unsafe.Add(a, uint32(l)))
	jB = qI + ef
	jC = 4
	qJ = *(*int32)(unsafe.Add(a, uint32(jB)))
	*(*int32)(unsafe.Add(a, uint32(jB-jC))) = qJ
	eg = jA - 1
	if jz-(az+bV)&3 != eg {
		jA = eg
		ef = ef + jC
		goto gm
	}
	eh = bi - eg
	goto gk
gn:
	if X == 0 {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = 0
	qT = *(*int32)(unsafe.Add(a, uint32(ay)+32))
	m.StepsLeft = b - 1
	qU = Fn5870(m, U+8, bW)
	a = m.M
	b = m.StepsLeft
	qV = m.ExcPending
	if qV != 0 {
		goto a
	}
	el = 0
	m.StepsLeft = b - 1
	Fn5828(m, l0, 3087, qT, ay, 8433411, qU, el, el, el)
	a = m.M
	b = m.StepsLeft
	qW = m.ExcPending
	if qW != 0 {
		goto a
	}
	jR = *(*int32)(unsafe.Add(a, uint32(U)+8))
	if jR != 0 {
		goto gp
	}
gq:
	jS = *(*int32)(unsafe.Add(a, uint32(l)))
	if jS == 0 {
		goto u
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if Y < W {
		goto u
	}
	if Y == 1 {
		goto gr
	}
	if Y != W {
		goto gs
	}
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = aN
as:
	aA = 1
	goto v
f7:
	if ek == 23 {
		goto gn
	}
	if ek == 46 {
		aA = X
		goto v
	}
	goto f8
gp:
	qX = *(*int32)(unsafe.Add(a, _consts[75]))
	m.StepsLeft = b - 1
	m.T0[qX].(func(*base.Module, int32))(m, jR)
	a = m.M
	b = m.StepsLeft
	qY = m.ExcPending
	if qY != 0 {
		goto a
	}
	goto gq
gr:
	qZ = *(*int32)(unsafe.Add(a, _consts[75]))
	m.StepsLeft = b - 1
	m.T0[qZ].(func(*base.Module, int32))(m, jS)
	a = m.M
	b = m.StepsLeft
	q0 = m.ExcPending
	if q0 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(l))) = 0
	goto as
gs:
	if (Y+js)&3 != 0 {
		goto gt
	}
	eo = aN
gu:
	if uint32(V-(Y+bj)) <= 4294967292 {
		goto gv
	}
gw:
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = Y - 1
	goto as
gt:
	jT = 0
	jU = jT
	em = bU
gx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q1 = *(*int32)(unsafe.Add(a, uint32(l)))
	jV = q1 + em
	jW = 4
	q2 = *(*int32)(unsafe.Add(a, uint32(jV)))
	*(*int32)(unsafe.Add(a, uint32(jV-jW))) = q2
	en = jU - 1
	if jT-(Y+bV)&3 != en {
		jU = en
		em = em + jW
		goto gx
	}
	eo = bi - en
	goto gu
gv:
	jX = eo ^ -1 + Y
	aP = eo << 2
gy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q3 = *(*int32)(unsafe.Add(a, uint32(l)))
	jY = q3 + aP
	ep = 4
	q4 = *(*int32)(unsafe.Add(a, uint32(jY+ep)))
	*(*int32)(unsafe.Add(a, uint32(jY))) = q4
	q5 = *(*int32)(unsafe.Add(a, uint32(l)))
	jZ = q5 + aP
	j0 = 8
	q6 = *(*int32)(unsafe.Add(a, uint32(jZ+j0)))
	*(*int32)(unsafe.Add(a, uint32(jZ+ep))) = q6
	q7 = *(*int32)(unsafe.Add(a, uint32(l)))
	j1 = q7 + aP
	j2 = 12
	q8 = *(*int32)(unsafe.Add(a, uint32(j1+j2)))
	*(*int32)(unsafe.Add(a, uint32(j1+j0))) = q8
	q9 = *(*int32)(unsafe.Add(a, uint32(l)))
	j3 = q9 + aP
	j4 = 16
	ra = *(*int32)(unsafe.Add(a, uint32(j3+j4)))
	*(*int32)(unsafe.Add(a, uint32(j3+j2))) = ra
	j5 = jX - ep
	if j5 != 0 {
		jX = j5
		aP = aP + j4
		goto gy
	}
	goto gw
bA:
	if eq == 0 {
		goto bj
	}
	b0 = eq
gz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bk = *(*int32)(unsafe.Add(a, uint32(b0)+12))
	if bk == 0 {
		goto at
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)+4))
	rf = *(*int32)(unsafe.Add(a, uint32(b1)))
	switch rf - 4 {
	case 0, 1:
		goto gA
	default:
	case 12:
		goto gB
	}
at:
	j8 = *(*int32)(unsafe.Add(a, uint32(b0)))
	if j8 != 0 {
		b0 = j8
		goto gz
	}
bj:
	rm = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if rm != 0 {
		q = g
		r = G
		s = A
		t = H
		goto e
	}
	goto bB
gB:
	rg = *(*int32)(unsafe.Add(a, uint32(b1)+56))
	rh = *(*int32)(unsafe.Add(a, uint32(bk)+56))
	ri = *(*int32)(unsafe.Add(a, uint32(b1)+40))
	rj = *(*int32)(unsafe.Add(a, uint32(bk)+40))
	m.StepsLeft = b - 1
	rk = Fn5959(m, g, 1, b1, bk, rg, rh, ri, rj)
	a = m.M
	b = m.StepsLeft
	rl = m.ExcPending
	if rl != 0 {
		goto a
	}
	if rk == -1 {
		goto bj
	}
	goto at
gA:
	*(*int32)(unsafe.Add(a, uint32(bk)+8)) = 0
	goto at
bC:
	er = 0
	j9 = w
gC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rn = *(*int32)(unsafe.Add(a, uint32(A)+20))
	ro = *(*int32)(unsafe.Add(a, uint32(rn)))
	es = *(*int32)(unsafe.Add(a, uint32(ro+er)))
	rp = *(*int32)(unsafe.Add(a, uint32(es)))
	if rp != 5 {
		goto au
	}
	rq = int32(*(*uint8)(unsafe.Add(a, uint32(es)+50)))
	if rq&64 != 0 {
		goto au
	}
	m.StepsLeft = b - 1
	rr = Fn5885(m, g, es)
	a = m.M
	b = m.StepsLeft
	rs = m.ExcPending
	if rs != 0 {
		goto a
	}
	rt = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if rt != 3069 {
		goto au
	}
	i = -1
	j = G
	h = A
	k = H
	goto b
gD:
	ru = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if ru != 0 {
		q = g
		r = G
		s = A
		t = H
		goto e
	}
	goto bD
au:
	ka = j9 - 1
	if ka != 0 {
		er = er + 4
		j9 = ka
		goto gC
	}
	goto gD
gE:
	rz = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if rz != 0 {
		q = g
		r = G
		s = A
		t = H
		goto e
	}
	kf = eu
	ex = kc
gF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = *(*int32)(unsafe.Add(a, uint32(ex)))
	rA = *(*int32)(unsafe.Add(a, uint32(D)))
	if rA == 5 {
		goto gG
	}
gH:
	kj = kf - 1
	if kj != 0 {
		kf = kj
		ex = ex + 4
		goto gF
	}
	rZ = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if rZ == 0 {
		i = et
		j = G
		h = A
		k = H
		goto b
	}
	q = g
	r = G
	s = A
	t = H
	goto e
R:
	ke = kd - 1
	if ke != 0 {
		kd = ke
		ev = ev + 4
		goto bE
	}
	goto gE
gG:
	rB = *(*int32)(unsafe.Add(a, uint32(D)))
	if rB != 5 {
		goto M
	}
	rC = *(*int32)(unsafe.Add(a, uint32(D)+108))
	if rC != 0 {
		goto M
	}
	rD = *(*int32)(unsafe.Add(a, uint32(D)+52))
	if rD&-2 != 2 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(g)+64)) = 0
	m.StepsLeft = b - 1
	b2 = Fn5076(m)
	a = m.M
	b = m.StepsLeft
	rE = m.ExcPending
	if rE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+64)) = b2
	if b2 == 0 {
		goto gI
	}
	if b2 == 0 {
		goto gJ
	}
	rK = *(*int32)(unsafe.Add(a, uint32(b2)+20))
	kg = rK
gK:
	*(*int32)(unsafe.Add(a, uint32(g)+76)) = kg
	rL = *(*int32)(unsafe.Add(a, uint32(D)+28))
	m.StepsLeft = b - 1
	rM = Fn5963(m, g, rL)
	a = m.M
	b = m.StepsLeft
	rN = m.ExcPending
	if rN != 0 {
		goto a
	}
	rO = *(*int32)(unsafe.Add(a, uint32(g)+64))
	kh = *(*int32)(unsafe.Add(a, uint32(g)+76))
	ki = 0
	if base.B2i32(rO == ki)|base.B2i32(kh == ki) != 0 {
		goto gL
	}
	*(*int32)(unsafe.Add(a, uint32(kh))) = 2
gL:
	rP = *(*int32)(unsafe.Add(a, uint32(g)+64))
	m.StepsLeft = b - 1
	ey = Fn5095(m, rP)
	a = m.M
	b = m.StepsLeft
	rQ = m.ExcPending
	if rQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(D)+108)) = ey
	if ey == 0 {
		goto gM
	}
	m.StepsLeft = b - 1
	rT = Fn5071(m, ey)
	a = m.M
	b = m.StepsLeft
	rU = m.ExcPending
	if rU != 0 {
		goto a
	}
	if rT == 1 {
		goto bk
	}
	rV = *(*int32)(unsafe.Add(a, uint32(D)+36))
	eA = 0
	m.StepsLeft = b - 1
	Fn5854(m, g, 3070, D, rV, 8422790, eA, eA, eA)
	a = m.M
	b = m.StepsLeft
	rW = m.ExcPending
	if rW != 0 {
		goto a
	}
bk:
	*(*int32)(unsafe.Add(a, uint32(g)+76)) = 0
	rX = *(*int32)(unsafe.Add(a, uint32(g)+64))
	m.StepsLeft = b - 1
	Fn5080(m, rX)
	a = m.M
	b = m.StepsLeft
	rY = m.ExcPending
	if rY != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+64)) = 0
M:
	goto gH
gI:
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 2
	rF = *(*int32)(unsafe.Add(a, uint32(g)+20))
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = rF + 1
	rG = *(*int32)(unsafe.Add(a, uint32(g)+24))
	rH = *(*int32)(unsafe.Add(a, uint32(g)+8))
	rI = *(*int32)(unsafe.Add(a, uint32(g)+4))
	m.StepsLeft = b - 1
	Fn5490(m, rG, rH, rI, 16, 0)
	a = m.M
	b = m.StepsLeft
	rJ = m.ExcPending
	if rJ != 0 {
		goto a
	}
	goto M
gJ:
	kg = 0
	goto gK
gM:
	rR = *(*int32)(unsafe.Add(a, uint32(D)+36))
	ez = 0
	m.StepsLeft = b - 1
	Fn5854(m, g, 3069, D, rR, 8599493, ez, ez, ez)
	a = m.M
	b = m.StepsLeft
	rS = m.ExcPending
	if rS != 0 {
		goto a
	}
	goto bk
bF:
	m.StepsLeft = b - 1
	Fn5108(m, kk, 2980)
	a = m.M
	b = m.StepsLeft
	r2 = m.ExcPending
	if r2 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = 0
	goto bG
}
func Fn12181(m *base.Module, l0 int32, l1 int32) int32 {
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
	u1 = *(*int32)(unsafe.Add(a, _consts[77]))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = u1
	m.StepsLeft = d
	return -2
b:
	*(*int32)(unsafe.Add(a, uint32(ak)+40)) = -1
	m.StepsLeft = d
	return 0
x:
	Oy = *(*int32)(unsafe.Add(a, _consts[78]))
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
	Fn12172(m, aT)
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
	Nj = *(*int32)(unsafe.Add(a, uint32(so*12)+uint32(_consts[79])))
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
	eY = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[80])))
	if 14 <= eY {
		goto aR
	}
	NF = int32(*(*uint16)(unsafe.Add(a, uint32(c)+uint32(_consts[81]))))
	uq = int32(int64(NF) | int64(eX<<(uint(eY)%32)))
	*(*uint16)(unsafe.Add(a, uint32(c)+uint32(_consts[81]))) = uint16(uq)
	h6 = uq
	eZ = eY + 3
aS:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[80]))) = eZ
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
	*(*uint16)(unsafe.Add(a, uint32(c)+uint32(_consts[81]))) = uint16(h7)
	NK = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[80]))) = h7
	uv = *(*int32)(unsafe.Add(a, uint32(c)+20))
	cO = 1
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = uv + cO
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[82]))) = (NK-cO)&7 + cO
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
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[83]))) = 0
	NU = *(*int32)(unsafe.Add(a, uint32(c)+116))
	if NU != 0 {
		goto m
	}
	h9 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[84]))) = h9
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = h9
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = h9
m:
	bc = *(*int32)(unsafe.Add(a, uint32(Y)+28))
	m.StepsLeft = d - 1
	Fn12172(m, bc)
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
	ih = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	if ih == 16 {
		goto a0
	}
	if ih < 8 {
		goto a1
	}
	im = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = im + 1
	u8 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	u9 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))))
	*(*uint8)(unsafe.Add(a, uint32(im+u8))) = uint8(u9)
	va = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = uint16(va)
	vb = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	in = vb - 8
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = in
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
	u5 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))))
	*(*uint8)(unsafe.Add(a, uint32(ii+u4))) = uint8(u5)
	ik = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ik + ij
	u6 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	u7 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))))
	*(*uint8)(unsafe.Add(a, uint32(ik+u6))) = uint8(u7)
	il = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = uint16(il)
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
	Fn12172(m, bd)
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
	Fn12172(m, a5)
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
	JN = *(*int32)(unsafe.Add(a, uint32((JM^eR)&255<<2)+uint32(_consts[86])))
	hG = JN ^ int32(uint32(eR)>>8)
	if bJ == 1 {
		bK = hG
		goto c
	}
	JO = int32(*(*uint8)(unsafe.Add(a, uint32(bI)+1)))
	sd = 2
	JP = *(*int32)(unsafe.Add(a, uint32((JO^hG)&255<<(uint(sd)%32))+uint32(_consts[86])))
	hH = JP ^ int32(uint32(hG)>>8)
	if bJ == sd {
		bK = hH
		goto c
	}
	JQ = int32(*(*uint8)(unsafe.Add(a, uint32(bI)+2)))
	JR = *(*int32)(unsafe.Add(a, uint32((JQ^hH)&255<<2)+uint32(_consts[86])))
	hI = JR ^ int32(uint32(hH)>>8)
	if bJ == 3 {
		bK = hI
		goto c
	}
	JS = int32(*(*uint8)(unsafe.Add(a, uint32(bI)+3)))
	JT = *(*int32)(unsafe.Add(a, uint32((JS^hI)&255<<2)+uint32(_consts[86])))
	hJ = JT ^ int32(uint32(hI)>>8)
	if bJ == 4 {
		bK = hJ
		goto c
	}
	JU = int32(*(*uint8)(unsafe.Add(a, uint32(bI)+4)))
	JV = *(*int32)(unsafe.Add(a, uint32((JU^hJ)&255<<2)+uint32(_consts[86])))
	hK = JV ^ int32(uint32(hJ)>>8)
	if bJ == 5 {
		bK = hK
		goto c
	}
	JW = int32(*(*uint8)(unsafe.Add(a, uint32(bI)+5)))
	JX = *(*int32)(unsafe.Add(a, uint32((JW^hK)&255<<2)+uint32(_consts[86])))
	hL = JX ^ int32(uint32(hK)>>8)
	if bJ == 6 {
		bK = hL
		goto c
	}
	JY = int32(*(*uint8)(unsafe.Add(a, uint32(bI)+6)))
	JZ = *(*int32)(unsafe.Add(a, uint32((JY^hL)&255<<2)+uint32(_consts[86])))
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
	vL = Fn2092(m, e8, e8, e8)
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
	Fn12172(m, aU)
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
	xV = *(*int32)(unsafe.Add(a, uint32((xU^dT)&255<<2)+uint32(_consts[86])))
	fo = xV ^ int32(uint32(dT)>>8)
	if bh == 1 {
		bi = fo
		goto d
	}
	xW = int32(*(*uint8)(unsafe.Add(a, uint32(bg)+1)))
	ki = 2
	xX = *(*int32)(unsafe.Add(a, uint32((xW^fo)&255<<(uint(ki)%32))+uint32(_consts[86])))
	fp = xX ^ int32(uint32(fo)>>8)
	if bh == ki {
		bi = fp
		goto d
	}
	xY = int32(*(*uint8)(unsafe.Add(a, uint32(bg)+2)))
	xZ = *(*int32)(unsafe.Add(a, uint32((xY^fp)&255<<2)+uint32(_consts[86])))
	fq = xZ ^ int32(uint32(fp)>>8)
	if bh == 3 {
		bi = fq
		goto d
	}
	x0 = int32(*(*uint8)(unsafe.Add(a, uint32(bg)+3)))
	x1 = *(*int32)(unsafe.Add(a, uint32((x0^fq)&255<<2)+uint32(_consts[86])))
	fr = x1 ^ int32(uint32(fq)>>8)
	if bh == 4 {
		bi = fr
		goto d
	}
	x2 = int32(*(*uint8)(unsafe.Add(a, uint32(bg)+4)))
	x3 = *(*int32)(unsafe.Add(a, uint32((x2^fr)&255<<2)+uint32(_consts[86])))
	fs = x3 ^ int32(uint32(fr)>>8)
	if bh == 5 {
		bi = fs
		goto d
	}
	x4 = int32(*(*uint8)(unsafe.Add(a, uint32(bg)+5)))
	x5 = *(*int32)(unsafe.Add(a, uint32((x4^fs)&255<<2)+uint32(_consts[86])))
	ft = x5 ^ int32(uint32(fs)>>8)
	if bh == 6 {
		bi = ft
		goto d
	}
	x6 = int32(*(*uint8)(unsafe.Add(a, uint32(bg)+6)))
	x7 = *(*int32)(unsafe.Add(a, uint32((x6^ft)&255<<2)+uint32(_consts[86])))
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
	wJ = *(*int32)(unsafe.Add(a, uint32((wI^dM)&255<<2)+uint32(_consts[86])))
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
	wR = *(*int32)(unsafe.Add(a, uint32(int32(uint32(dN)>>(uint(cS)%32))&Q)+uint32(_consts[87])))
	cT = 14
	wS = *(*int32)(unsafe.Add(a, uint32(int32(uint32(dN)>>(uint(cT)%32))&Q)+uint32(_consts[88])))
	cU = 6
	wT = *(*int32)(unsafe.Add(a, uint32(int32(uint32(dN)>>(uint(cU)%32))&Q)+uint32(_consts[89])))
	cV = 255
	cW = 2
	wU = *(*int32)(unsafe.Add(a, uint32(dN&cV<<(uint(cW)%32))+uint32(_consts[90])))
	jB = wR ^ (wS ^ (wT ^ wU))
	wV = *(*int32)(unsafe.Add(a, uint32(bQ+16)))
	dO = wV ^ jy
	wW = *(*int32)(unsafe.Add(a, uint32(int32(uint32(dO)>>(uint(cS)%32))&Q)+uint32(_consts[87])))
	wX = *(*int32)(unsafe.Add(a, uint32(int32(uint32(dO)>>(uint(cT)%32))&Q)+uint32(_consts[88])))
	wY = *(*int32)(unsafe.Add(a, uint32(int32(uint32(dO)>>(uint(cU)%32))&Q)+uint32(_consts[89])))
	wZ = *(*int32)(unsafe.Add(a, uint32(dO&cV<<(uint(cW)%32))+uint32(_consts[90])))
	jC = wW ^ (wX ^ (wY ^ wZ))
	w0 = *(*int32)(unsafe.Add(a, uint32(bQ+12)))
	dP = w0 ^ jz
	w1 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(dP)>>(uint(cS)%32))&Q)+uint32(_consts[87])))
	w2 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(dP)>>(uint(cT)%32))&Q)+uint32(_consts[88])))
	w3 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(dP)>>(uint(cU)%32))&Q)+uint32(_consts[89])))
	w4 = *(*int32)(unsafe.Add(a, uint32(dP&cV<<(uint(cW)%32))+uint32(_consts[90])))
	jD = w1 ^ (w2 ^ (w3 ^ w4))
	w5 = *(*int32)(unsafe.Add(a, uint32(bQ+8)))
	dQ = w5 ^ jw
	w6 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(dQ)>>(uint(cS)%32))&Q)+uint32(_consts[87])))
	w7 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(dQ)>>(uint(cT)%32))&Q)+uint32(_consts[88])))
	w8 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(dQ)>>(uint(cU)%32))&Q)+uint32(_consts[89])))
	w9 = *(*int32)(unsafe.Add(a, uint32(dQ&cV<<(uint(cW)%32))+uint32(_consts[90])))
	jE = w6 ^ (w7 ^ (w8 ^ w9))
	xa = *(*int32)(unsafe.Add(a, uint32(bQ+4)))
	dR = xa ^ jA
	xb = *(*int32)(unsafe.Add(a, uint32(int32(uint32(dR)>>(uint(cS)%32))&Q)+uint32(_consts[87])))
	xc = *(*int32)(unsafe.Add(a, uint32(int32(uint32(dR)>>(uint(cT)%32))&Q)+uint32(_consts[88])))
	xd = *(*int32)(unsafe.Add(a, uint32(int32(uint32(dR)>>(uint(cU)%32))&Q)+uint32(_consts[89])))
	xe = *(*int32)(unsafe.Add(a, uint32(dR&cV<<(uint(cW)%32))+uint32(_consts[90])))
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
	xk = *(*int32)(unsafe.Add(a, uint32(jN&r<<(uint(s)%32))+uint32(_consts[86])))
	jO = int32(uint32(jN)>>(uint(q)%32)) ^ xk
	xl = *(*int32)(unsafe.Add(a, uint32(jO&r<<(uint(s)%32))+uint32(_consts[86])))
	jP = int32(uint32(jO)>>(uint(q)%32)) ^ xl
	xm = *(*int32)(unsafe.Add(a, uint32(jP&r<<(uint(s)%32))+uint32(_consts[86])))
	jQ = int32(uint32(jP)>>(uint(q)%32)) ^ xm
	xn = *(*int32)(unsafe.Add(a, uint32(jQ&r<<(uint(s)%32))+uint32(_consts[86])))
	jR = xi ^ (xn ^ jM) ^ int32(uint32(jQ)>>(uint(q)%32))
	xo = *(*int32)(unsafe.Add(a, uint32(jR&r<<(uint(s)%32))+uint32(_consts[86])))
	jS = int32(uint32(jR)>>(uint(q)%32)) ^ xo
	xp = *(*int32)(unsafe.Add(a, uint32(jS&r<<(uint(s)%32))+uint32(_consts[86])))
	jT = int32(uint32(jS)>>(uint(q)%32)) ^ xp
	xq = *(*int32)(unsafe.Add(a, uint32(jT&r<<(uint(s)%32))+uint32(_consts[86])))
	jU = int32(uint32(jT)>>(uint(q)%32)) ^ xq
	xr = *(*int32)(unsafe.Add(a, uint32(jU&r<<(uint(s)%32))+uint32(_consts[86])))
	jV = xh ^ (xr ^ jJ) ^ int32(uint32(jU)>>(uint(q)%32))
	xs = *(*int32)(unsafe.Add(a, uint32(jV&r<<(uint(s)%32))+uint32(_consts[86])))
	jW = int32(uint32(jV)>>(uint(q)%32)) ^ xs
	xt = *(*int32)(unsafe.Add(a, uint32(jW&r<<(uint(s)%32))+uint32(_consts[86])))
	jX = int32(uint32(jW)>>(uint(q)%32)) ^ xt
	xu = *(*int32)(unsafe.Add(a, uint32(jX&r<<(uint(s)%32))+uint32(_consts[86])))
	jY = int32(uint32(jX)>>(uint(q)%32)) ^ xu
	xv = *(*int32)(unsafe.Add(a, uint32(jY&r<<(uint(s)%32))+uint32(_consts[86])))
	jZ = xg ^ (xv ^ jL) ^ int32(uint32(jY)>>(uint(q)%32))
	xw = *(*int32)(unsafe.Add(a, uint32(jZ&r<<(uint(s)%32))+uint32(_consts[86])))
	j0 = int32(uint32(jZ)>>(uint(q)%32)) ^ xw
	xx = *(*int32)(unsafe.Add(a, uint32(j0&r<<(uint(s)%32))+uint32(_consts[86])))
	j1 = int32(uint32(j0)>>(uint(q)%32)) ^ xx
	xy = *(*int32)(unsafe.Add(a, uint32(j1&r<<(uint(s)%32))+uint32(_consts[86])))
	j2 = int32(uint32(j1)>>(uint(q)%32)) ^ xy
	xz = *(*int32)(unsafe.Add(a, uint32(j2&r<<(uint(s)%32))+uint32(_consts[86])))
	j3 = xf ^ (xz ^ jK) ^ int32(uint32(j2)>>(uint(q)%32))
	xA = *(*int32)(unsafe.Add(a, uint32(j3&r<<(uint(s)%32))+uint32(_consts[86])))
	j4 = int32(uint32(j3)>>(uint(q)%32)) ^ xA
	xB = *(*int32)(unsafe.Add(a, uint32(j4&r<<(uint(s)%32))+uint32(_consts[86])))
	j5 = int32(uint32(j4)>>(uint(q)%32)) ^ xB
	xC = *(*int32)(unsafe.Add(a, uint32(j5&r<<(uint(s)%32))+uint32(_consts[86])))
	j6 = int32(uint32(j5)>>(uint(q)%32)) ^ xC
	xD = *(*int32)(unsafe.Add(a, uint32(j6&r<<(uint(s)%32))+uint32(_consts[86])))
	fk = bR + 20
	dS = ct + fj*-20
	fl = int32(uint32(j6)>>(uint(q)%32)) ^ xD
	goto b6
ca:
	wK = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+1)))
	fd = 2
	wL = *(*int32)(unsafe.Add(a, uint32((wK^fb)&255<<(uint(fd)%32))+uint32(_consts[86])))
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
	wN = *(*int32)(unsafe.Add(a, uint32((wM^fe)&255<<2)+uint32(_consts[86])))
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
	wP = *(*int32)(unsafe.Add(a, uint32((wO^fg)&255<<2)+uint32(_consts[86])))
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
	xF = *(*int32)(unsafe.Add(a, uint32((xE^fm)&bf<<(uint(aV)%32))+uint32(_consts[86])))
	ap = 8
	j8 = xF ^ int32(uint32(fm)>>(uint(ap)%32))
	xG = int32(*(*uint8)(unsafe.Add(a, uint32(ao+1))))
	xH = *(*int32)(unsafe.Add(a, uint32((xG^j8)&bf<<(uint(aV)%32))+uint32(_consts[86])))
	j9 = int32(uint32(j8)>>(uint(ap)%32)) ^ xH
	xI = int32(*(*uint8)(unsafe.Add(a, uint32(ao+aV))))
	xJ = *(*int32)(unsafe.Add(a, uint32((xI^j9)&bf<<(uint(aV)%32))+uint32(_consts[86])))
	ka = int32(uint32(j9)>>(uint(ap)%32)) ^ xJ
	xK = int32(*(*uint8)(unsafe.Add(a, uint32(ao+3))))
	xL = *(*int32)(unsafe.Add(a, uint32((xK^ka)&bf<<(uint(aV)%32))+uint32(_consts[86])))
	kb = int32(uint32(ka)>>(uint(ap)%32)) ^ xL
	xM = int32(*(*uint8)(unsafe.Add(a, uint32(ao+4))))
	xN = *(*int32)(unsafe.Add(a, uint32((xM^kb)&bf<<(uint(aV)%32))+uint32(_consts[86])))
	kc = int32(uint32(kb)>>(uint(ap)%32)) ^ xN
	xO = int32(*(*uint8)(unsafe.Add(a, uint32(ao+5))))
	xP = *(*int32)(unsafe.Add(a, uint32((xO^kc)&bf<<(uint(aV)%32))+uint32(_consts[86])))
	kd = int32(uint32(kc)>>(uint(ap)%32)) ^ xP
	xQ = int32(*(*uint8)(unsafe.Add(a, uint32(ao+6))))
	xR = *(*int32)(unsafe.Add(a, uint32((xQ^kd)&bf<<(uint(aV)%32))+uint32(_consts[86])))
	ke = int32(uint32(kd)>>(uint(ap)%32)) ^ xR
	kf = 7
	xS = int32(*(*uint8)(unsafe.Add(a, uint32(ao+kf))))
	xT = *(*int32)(unsafe.Add(a, uint32((xS^ke)&bf<<(uint(aV)%32))+uint32(_consts[86])))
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
	lo = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[80])))
	if lo == 16 {
		goto cp
	}
	if lo < 8 {
		goto cq
	}
	lt = *(*int32)(unsafe.Add(a, uint32(f)+20))
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = lt + 1
	zN = *(*int32)(unsafe.Add(a, uint32(f)+8))
	zO = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[81]))))
	*(*uint8)(unsafe.Add(a, uint32(lt+zN))) = uint8(zO)
	zP = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[85]))))
	*(*uint16)(unsafe.Add(a, uint32(f)+uint32(_consts[81]))) = uint16(zP)
	zQ = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[80])))
	lu = zQ - 8
cr:
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[80]))) = lu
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
	zv = *(*int32)(unsafe.Add(a, uint32((zu^d2)&255<<2)+uint32(_consts[86])))
	fJ = zv ^ int32(uint32(d2)>>8)
	if bl == 1 {
		bm = fJ
		goto e
	}
	zw = int32(*(*uint8)(unsafe.Add(a, uint32(bk)+1)))
	lm = 2
	zx = *(*int32)(unsafe.Add(a, uint32((zw^fJ)&255<<(uint(lm)%32))+uint32(_consts[86])))
	fK = zx ^ int32(uint32(fJ)>>8)
	if bl == lm {
		bm = fK
		goto e
	}
	zy = int32(*(*uint8)(unsafe.Add(a, uint32(bk)+2)))
	zz = *(*int32)(unsafe.Add(a, uint32((zy^fK)&255<<2)+uint32(_consts[86])))
	fL = zz ^ int32(uint32(fK)>>8)
	if bl == 3 {
		bm = fL
		goto e
	}
	zA = int32(*(*uint8)(unsafe.Add(a, uint32(bk)+3)))
	zB = *(*int32)(unsafe.Add(a, uint32((zA^fL)&255<<2)+uint32(_consts[86])))
	fM = zB ^ int32(uint32(fL)>>8)
	if bl == 4 {
		bm = fM
		goto e
	}
	zC = int32(*(*uint8)(unsafe.Add(a, uint32(bk)+4)))
	zD = *(*int32)(unsafe.Add(a, uint32((zC^fM)&255<<2)+uint32(_consts[86])))
	fN = zD ^ int32(uint32(fM)>>8)
	if bl == 5 {
		bm = fN
		goto e
	}
	zE = int32(*(*uint8)(unsafe.Add(a, uint32(bk)+5)))
	zF = *(*int32)(unsafe.Add(a, uint32((zE^fN)&255<<2)+uint32(_consts[86])))
	fO = zF ^ int32(uint32(fN)>>8)
	if bl == 6 {
		bm = fO
		goto e
	}
	zG = int32(*(*uint8)(unsafe.Add(a, uint32(bk)+6)))
	zH = *(*int32)(unsafe.Add(a, uint32((zG^fO)&255<<2)+uint32(_consts[86])))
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
	yj = *(*int32)(unsafe.Add(a, uint32((yi^dV)&255<<2)+uint32(_consts[86])))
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
	yr = *(*int32)(unsafe.Add(a, uint32(int32(uint32(dW)>>(uint(cX)%32))&R)+uint32(_consts[87])))
	cY = 14
	ys = *(*int32)(unsafe.Add(a, uint32(int32(uint32(dW)>>(uint(cY)%32))&R)+uint32(_consts[88])))
	cZ = 6
	yt = *(*int32)(unsafe.Add(a, uint32(int32(uint32(dW)>>(uint(cZ)%32))&R)+uint32(_consts[89])))
	c0 = 255
	c1 = 2
	yu = *(*int32)(unsafe.Add(a, uint32(dW&c0<<(uint(c1)%32))+uint32(_consts[90])))
	kF = yr ^ (ys ^ (yt ^ yu))
	yv = *(*int32)(unsafe.Add(a, uint32(bW+16)))
	dX = yv ^ kC
	yw = *(*int32)(unsafe.Add(a, uint32(int32(uint32(dX)>>(uint(cX)%32))&R)+uint32(_consts[87])))
	yx = *(*int32)(unsafe.Add(a, uint32(int32(uint32(dX)>>(uint(cY)%32))&R)+uint32(_consts[88])))
	yy = *(*int32)(unsafe.Add(a, uint32(int32(uint32(dX)>>(uint(cZ)%32))&R)+uint32(_consts[89])))
	yz = *(*int32)(unsafe.Add(a, uint32(dX&c0<<(uint(c1)%32))+uint32(_consts[90])))
	kG = yw ^ (yx ^ (yy ^ yz))
	yA = *(*int32)(unsafe.Add(a, uint32(bW+12)))
	dY = yA ^ kD
	yB = *(*int32)(unsafe.Add(a, uint32(int32(uint32(dY)>>(uint(cX)%32))&R)+uint32(_consts[87])))
	yC = *(*int32)(unsafe.Add(a, uint32(int32(uint32(dY)>>(uint(cY)%32))&R)+uint32(_consts[88])))
	yD = *(*int32)(unsafe.Add(a, uint32(int32(uint32(dY)>>(uint(cZ)%32))&R)+uint32(_consts[89])))
	yE = *(*int32)(unsafe.Add(a, uint32(dY&c0<<(uint(c1)%32))+uint32(_consts[90])))
	kH = yB ^ (yC ^ (yD ^ yE))
	yF = *(*int32)(unsafe.Add(a, uint32(bW+8)))
	dZ = yF ^ kA
	yG = *(*int32)(unsafe.Add(a, uint32(int32(uint32(dZ)>>(uint(cX)%32))&R)+uint32(_consts[87])))
	yH = *(*int32)(unsafe.Add(a, uint32(int32(uint32(dZ)>>(uint(cY)%32))&R)+uint32(_consts[88])))
	yI = *(*int32)(unsafe.Add(a, uint32(int32(uint32(dZ)>>(uint(cZ)%32))&R)+uint32(_consts[89])))
	yJ = *(*int32)(unsafe.Add(a, uint32(dZ&c0<<(uint(c1)%32))+uint32(_consts[90])))
	kI = yG ^ (yH ^ (yI ^ yJ))
	yK = *(*int32)(unsafe.Add(a, uint32(bW+4)))
	d0 = yK ^ kE
	yL = *(*int32)(unsafe.Add(a, uint32(int32(uint32(d0)>>(uint(cX)%32))&R)+uint32(_consts[87])))
	yM = *(*int32)(unsafe.Add(a, uint32(int32(uint32(d0)>>(uint(cY)%32))&R)+uint32(_consts[88])))
	yN = *(*int32)(unsafe.Add(a, uint32(int32(uint32(d0)>>(uint(cZ)%32))&R)+uint32(_consts[89])))
	yO = *(*int32)(unsafe.Add(a, uint32(d0&c0<<(uint(c1)%32))+uint32(_consts[90])))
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
	yU = *(*int32)(unsafe.Add(a, uint32(kR&u<<(uint(v)%32))+uint32(_consts[86])))
	kS = int32(uint32(kR)>>(uint(t)%32)) ^ yU
	yV = *(*int32)(unsafe.Add(a, uint32(kS&u<<(uint(v)%32))+uint32(_consts[86])))
	kT = int32(uint32(kS)>>(uint(t)%32)) ^ yV
	yW = *(*int32)(unsafe.Add(a, uint32(kT&u<<(uint(v)%32))+uint32(_consts[86])))
	kU = int32(uint32(kT)>>(uint(t)%32)) ^ yW
	yX = *(*int32)(unsafe.Add(a, uint32(kU&u<<(uint(v)%32))+uint32(_consts[86])))
	kV = yS ^ (yX ^ kQ) ^ int32(uint32(kU)>>(uint(t)%32))
	yY = *(*int32)(unsafe.Add(a, uint32(kV&u<<(uint(v)%32))+uint32(_consts[86])))
	kW = int32(uint32(kV)>>(uint(t)%32)) ^ yY
	yZ = *(*int32)(unsafe.Add(a, uint32(kW&u<<(uint(v)%32))+uint32(_consts[86])))
	kX = int32(uint32(kW)>>(uint(t)%32)) ^ yZ
	y0 = *(*int32)(unsafe.Add(a, uint32(kX&u<<(uint(v)%32))+uint32(_consts[86])))
	kY = int32(uint32(kX)>>(uint(t)%32)) ^ y0
	y1 = *(*int32)(unsafe.Add(a, uint32(kY&u<<(uint(v)%32))+uint32(_consts[86])))
	kZ = yR ^ (y1 ^ kN) ^ int32(uint32(kY)>>(uint(t)%32))
	y2 = *(*int32)(unsafe.Add(a, uint32(kZ&u<<(uint(v)%32))+uint32(_consts[86])))
	k0 = int32(uint32(kZ)>>(uint(t)%32)) ^ y2
	y3 = *(*int32)(unsafe.Add(a, uint32(k0&u<<(uint(v)%32))+uint32(_consts[86])))
	k1 = int32(uint32(k0)>>(uint(t)%32)) ^ y3
	y4 = *(*int32)(unsafe.Add(a, uint32(k1&u<<(uint(v)%32))+uint32(_consts[86])))
	k2 = int32(uint32(k1)>>(uint(t)%32)) ^ y4
	y5 = *(*int32)(unsafe.Add(a, uint32(k2&u<<(uint(v)%32))+uint32(_consts[86])))
	k3 = yQ ^ (y5 ^ kP) ^ int32(uint32(k2)>>(uint(t)%32))
	y6 = *(*int32)(unsafe.Add(a, uint32(k3&u<<(uint(v)%32))+uint32(_consts[86])))
	k4 = int32(uint32(k3)>>(uint(t)%32)) ^ y6
	y7 = *(*int32)(unsafe.Add(a, uint32(k4&u<<(uint(v)%32))+uint32(_consts[86])))
	k5 = int32(uint32(k4)>>(uint(t)%32)) ^ y7
	y8 = *(*int32)(unsafe.Add(a, uint32(k5&u<<(uint(v)%32))+uint32(_consts[86])))
	k6 = int32(uint32(k5)>>(uint(t)%32)) ^ y8
	y9 = *(*int32)(unsafe.Add(a, uint32(k6&u<<(uint(v)%32))+uint32(_consts[86])))
	k7 = yP ^ (y9 ^ kO) ^ int32(uint32(k6)>>(uint(t)%32))
	za = *(*int32)(unsafe.Add(a, uint32(k7&u<<(uint(v)%32))+uint32(_consts[86])))
	k8 = int32(uint32(k7)>>(uint(t)%32)) ^ za
	zb = *(*int32)(unsafe.Add(a, uint32(k8&u<<(uint(v)%32))+uint32(_consts[86])))
	k9 = int32(uint32(k8)>>(uint(t)%32)) ^ zb
	zc = *(*int32)(unsafe.Add(a, uint32(k9&u<<(uint(v)%32))+uint32(_consts[86])))
	la = int32(uint32(k9)>>(uint(t)%32)) ^ zc
	zd = *(*int32)(unsafe.Add(a, uint32(la&u<<(uint(v)%32))+uint32(_consts[86])))
	fF = bX + 20
	d1 = cv + fE*-20
	fG = int32(uint32(la)>>(uint(t)%32)) ^ zd
	goto cA
cE:
	yk = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+1)))
	fy = 2
	yl = *(*int32)(unsafe.Add(a, uint32((yk^fw)&255<<(uint(fy)%32))+uint32(_consts[86])))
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
	yn = *(*int32)(unsafe.Add(a, uint32((ym^fz)&255<<2)+uint32(_consts[86])))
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
	yp = *(*int32)(unsafe.Add(a, uint32((yo^fB)&255<<2)+uint32(_consts[86])))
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
	zf = *(*int32)(unsafe.Add(a, uint32((ze^fH)&bj<<(uint(aW)%32))+uint32(_consts[86])))
	ar = 8
	lc = zf ^ int32(uint32(fH)>>(uint(ar)%32))
	zg = int32(*(*uint8)(unsafe.Add(a, uint32(aq+1))))
	zh = *(*int32)(unsafe.Add(a, uint32((zg^lc)&bj<<(uint(aW)%32))+uint32(_consts[86])))
	ld = int32(uint32(lc)>>(uint(ar)%32)) ^ zh
	zi = int32(*(*uint8)(unsafe.Add(a, uint32(aq+aW))))
	zj = *(*int32)(unsafe.Add(a, uint32((zi^ld)&bj<<(uint(aW)%32))+uint32(_consts[86])))
	le = int32(uint32(ld)>>(uint(ar)%32)) ^ zj
	zk = int32(*(*uint8)(unsafe.Add(a, uint32(aq+3))))
	zl = *(*int32)(unsafe.Add(a, uint32((zk^le)&bj<<(uint(aW)%32))+uint32(_consts[86])))
	lf = int32(uint32(le)>>(uint(ar)%32)) ^ zl
	zm = int32(*(*uint8)(unsafe.Add(a, uint32(aq+4))))
	zn = *(*int32)(unsafe.Add(a, uint32((zm^lf)&bj<<(uint(aW)%32))+uint32(_consts[86])))
	lg = int32(uint32(lf)>>(uint(ar)%32)) ^ zn
	zo = int32(*(*uint8)(unsafe.Add(a, uint32(aq+5))))
	zp = *(*int32)(unsafe.Add(a, uint32((zo^lg)&bj<<(uint(aW)%32))+uint32(_consts[86])))
	lh = int32(uint32(lg)>>(uint(ar)%32)) ^ zp
	zq = int32(*(*uint8)(unsafe.Add(a, uint32(aq+6))))
	zr = *(*int32)(unsafe.Add(a, uint32((zq^lh)&bj<<(uint(aW)%32))+uint32(_consts[86])))
	li = int32(uint32(lh)>>(uint(ar)%32)) ^ zr
	lj = 7
	zs = int32(*(*uint8)(unsafe.Add(a, uint32(aq+lj))))
	zt = *(*int32)(unsafe.Add(a, uint32((zs^li)&bj<<(uint(aW)%32))+uint32(_consts[86])))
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
	zK = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[81]))))
	*(*uint8)(unsafe.Add(a, uint32(lp+zJ))) = uint8(zK)
	lr = *(*int32)(unsafe.Add(a, uint32(f)+20))
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = lr + lq
	zL = *(*int32)(unsafe.Add(a, uint32(f)+8))
	zM = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[85]))))
	*(*uint8)(unsafe.Add(a, uint32(lr+zL))) = uint8(zM)
	ls = 0
	*(*uint16)(unsafe.Add(a, uint32(f)+uint32(_consts[81]))) = uint16(ls)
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
	mA = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[80])))
	if mA == 16 {
		goto cO
	}
	if mA < 8 {
		goto cP
	}
	mF = *(*int32)(unsafe.Add(a, uint32(g)+20))
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = mF + 1
	BB = *(*int32)(unsafe.Add(a, uint32(g)+8))
	BC = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[81]))))
	*(*uint8)(unsafe.Add(a, uint32(mF+BB))) = uint8(BC)
	BD = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[85]))))
	*(*uint16)(unsafe.Add(a, uint32(g)+uint32(_consts[81]))) = uint16(BD)
	BE = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[80])))
	mG = BE - 8
cQ:
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[80]))) = mG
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
	Bj = *(*int32)(unsafe.Add(a, uint32((Bi^ea)&255<<2)+uint32(_consts[86])))
	f4 = Bj ^ int32(uint32(ea)>>8)
	if bp == 1 {
		bq = f4
		goto f
	}
	Bk = int32(*(*uint8)(unsafe.Add(a, uint32(bo)+1)))
	my = 2
	Bl = *(*int32)(unsafe.Add(a, uint32((Bk^f4)&255<<(uint(my)%32))+uint32(_consts[86])))
	f5 = Bl ^ int32(uint32(f4)>>8)
	if bp == my {
		bq = f5
		goto f
	}
	Bm = int32(*(*uint8)(unsafe.Add(a, uint32(bo)+2)))
	Bn = *(*int32)(unsafe.Add(a, uint32((Bm^f5)&255<<2)+uint32(_consts[86])))
	f6 = Bn ^ int32(uint32(f5)>>8)
	if bp == 3 {
		bq = f6
		goto f
	}
	Bo = int32(*(*uint8)(unsafe.Add(a, uint32(bo)+3)))
	Bp = *(*int32)(unsafe.Add(a, uint32((Bo^f6)&255<<2)+uint32(_consts[86])))
	f7 = Bp ^ int32(uint32(f6)>>8)
	if bp == 4 {
		bq = f7
		goto f
	}
	Bq = int32(*(*uint8)(unsafe.Add(a, uint32(bo)+4)))
	Br = *(*int32)(unsafe.Add(a, uint32((Bq^f7)&255<<2)+uint32(_consts[86])))
	f8 = Br ^ int32(uint32(f7)>>8)
	if bp == 5 {
		bq = f8
		goto f
	}
	Bs = int32(*(*uint8)(unsafe.Add(a, uint32(bo)+5)))
	Bt = *(*int32)(unsafe.Add(a, uint32((Bs^f8)&255<<2)+uint32(_consts[86])))
	f9 = Bt ^ int32(uint32(f8)>>8)
	if bp == 6 {
		bq = f9
		goto f
	}
	Bu = int32(*(*uint8)(unsafe.Add(a, uint32(bo)+6)))
	Bv = *(*int32)(unsafe.Add(a, uint32((Bu^f9)&255<<2)+uint32(_consts[86])))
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
	z7 = *(*int32)(unsafe.Add(a, uint32((z6^d3)&255<<2)+uint32(_consts[86])))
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
	Af = *(*int32)(unsafe.Add(a, uint32(int32(uint32(d4)>>(uint(c3)%32))&S)+uint32(_consts[87])))
	c4 = 14
	Ag = *(*int32)(unsafe.Add(a, uint32(int32(uint32(d4)>>(uint(c4)%32))&S)+uint32(_consts[88])))
	c5 = 6
	Ah = *(*int32)(unsafe.Add(a, uint32(int32(uint32(d4)>>(uint(c5)%32))&S)+uint32(_consts[89])))
	c6 = 255
	c7 = 2
	Ai = *(*int32)(unsafe.Add(a, uint32(d4&c6<<(uint(c7)%32))+uint32(_consts[90])))
	lP = Af ^ (Ag ^ (Ah ^ Ai))
	Aj = *(*int32)(unsafe.Add(a, uint32(b0+16)))
	d5 = Aj ^ lM
	Ak = *(*int32)(unsafe.Add(a, uint32(int32(uint32(d5)>>(uint(c3)%32))&S)+uint32(_consts[87])))
	Al = *(*int32)(unsafe.Add(a, uint32(int32(uint32(d5)>>(uint(c4)%32))&S)+uint32(_consts[88])))
	Am = *(*int32)(unsafe.Add(a, uint32(int32(uint32(d5)>>(uint(c5)%32))&S)+uint32(_consts[89])))
	An = *(*int32)(unsafe.Add(a, uint32(d5&c6<<(uint(c7)%32))+uint32(_consts[90])))
	lQ = Ak ^ (Al ^ (Am ^ An))
	Ao = *(*int32)(unsafe.Add(a, uint32(b0+12)))
	d6 = Ao ^ lN
	Ap = *(*int32)(unsafe.Add(a, uint32(int32(uint32(d6)>>(uint(c3)%32))&S)+uint32(_consts[87])))
	Aq = *(*int32)(unsafe.Add(a, uint32(int32(uint32(d6)>>(uint(c4)%32))&S)+uint32(_consts[88])))
	Ar = *(*int32)(unsafe.Add(a, uint32(int32(uint32(d6)>>(uint(c5)%32))&S)+uint32(_consts[89])))
	As = *(*int32)(unsafe.Add(a, uint32(d6&c6<<(uint(c7)%32))+uint32(_consts[90])))
	lR = Ap ^ (Aq ^ (Ar ^ As))
	At = *(*int32)(unsafe.Add(a, uint32(b0+8)))
	d7 = At ^ lK
	Au = *(*int32)(unsafe.Add(a, uint32(int32(uint32(d7)>>(uint(c3)%32))&S)+uint32(_consts[87])))
	Av = *(*int32)(unsafe.Add(a, uint32(int32(uint32(d7)>>(uint(c4)%32))&S)+uint32(_consts[88])))
	Aw = *(*int32)(unsafe.Add(a, uint32(int32(uint32(d7)>>(uint(c5)%32))&S)+uint32(_consts[89])))
	Ax = *(*int32)(unsafe.Add(a, uint32(d7&c6<<(uint(c7)%32))+uint32(_consts[90])))
	lS = Au ^ (Av ^ (Aw ^ Ax))
	Ay = *(*int32)(unsafe.Add(a, uint32(b0+4)))
	d8 = Ay ^ lO
	Az = *(*int32)(unsafe.Add(a, uint32(int32(uint32(d8)>>(uint(c3)%32))&S)+uint32(_consts[87])))
	AA = *(*int32)(unsafe.Add(a, uint32(int32(uint32(d8)>>(uint(c4)%32))&S)+uint32(_consts[88])))
	AB = *(*int32)(unsafe.Add(a, uint32(int32(uint32(d8)>>(uint(c5)%32))&S)+uint32(_consts[89])))
	AC = *(*int32)(unsafe.Add(a, uint32(d8&c6<<(uint(c7)%32))+uint32(_consts[90])))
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
	AI = *(*int32)(unsafe.Add(a, uint32(l3&x<<(uint(y)%32))+uint32(_consts[86])))
	l4 = int32(uint32(l3)>>(uint(w)%32)) ^ AI
	AJ = *(*int32)(unsafe.Add(a, uint32(l4&x<<(uint(y)%32))+uint32(_consts[86])))
	l5 = int32(uint32(l4)>>(uint(w)%32)) ^ AJ
	AK = *(*int32)(unsafe.Add(a, uint32(l5&x<<(uint(y)%32))+uint32(_consts[86])))
	l6 = int32(uint32(l5)>>(uint(w)%32)) ^ AK
	AL = *(*int32)(unsafe.Add(a, uint32(l6&x<<(uint(y)%32))+uint32(_consts[86])))
	l7 = AG ^ (AL ^ l2) ^ int32(uint32(l6)>>(uint(w)%32))
	AM = *(*int32)(unsafe.Add(a, uint32(l7&x<<(uint(y)%32))+uint32(_consts[86])))
	l8 = int32(uint32(l7)>>(uint(w)%32)) ^ AM
	AN = *(*int32)(unsafe.Add(a, uint32(l8&x<<(uint(y)%32))+uint32(_consts[86])))
	l9 = int32(uint32(l8)>>(uint(w)%32)) ^ AN
	AO = *(*int32)(unsafe.Add(a, uint32(l9&x<<(uint(y)%32))+uint32(_consts[86])))
	ma = int32(uint32(l9)>>(uint(w)%32)) ^ AO
	AP = *(*int32)(unsafe.Add(a, uint32(ma&x<<(uint(y)%32))+uint32(_consts[86])))
	mb = AF ^ (AP ^ lX) ^ int32(uint32(ma)>>(uint(w)%32))
	AQ = *(*int32)(unsafe.Add(a, uint32(mb&x<<(uint(y)%32))+uint32(_consts[86])))
	mc = int32(uint32(mb)>>(uint(w)%32)) ^ AQ
	AR = *(*int32)(unsafe.Add(a, uint32(mc&x<<(uint(y)%32))+uint32(_consts[86])))
	md = int32(uint32(mc)>>(uint(w)%32)) ^ AR
	AS = *(*int32)(unsafe.Add(a, uint32(md&x<<(uint(y)%32))+uint32(_consts[86])))
	me = int32(uint32(md)>>(uint(w)%32)) ^ AS
	AT = *(*int32)(unsafe.Add(a, uint32(me&x<<(uint(y)%32))+uint32(_consts[86])))
	mf = AE ^ (AT ^ lZ) ^ int32(uint32(me)>>(uint(w)%32))
	AU = *(*int32)(unsafe.Add(a, uint32(mf&x<<(uint(y)%32))+uint32(_consts[86])))
	mg = int32(uint32(mf)>>(uint(w)%32)) ^ AU
	AV = *(*int32)(unsafe.Add(a, uint32(mg&x<<(uint(y)%32))+uint32(_consts[86])))
	mh = int32(uint32(mg)>>(uint(w)%32)) ^ AV
	AW = *(*int32)(unsafe.Add(a, uint32(mh&x<<(uint(y)%32))+uint32(_consts[86])))
	mi = int32(uint32(mh)>>(uint(w)%32)) ^ AW
	AX = *(*int32)(unsafe.Add(a, uint32(mi&x<<(uint(y)%32))+uint32(_consts[86])))
	mj = AD ^ (AX ^ lY) ^ int32(uint32(mi)>>(uint(w)%32))
	AY = *(*int32)(unsafe.Add(a, uint32(mj&x<<(uint(y)%32))+uint32(_consts[86])))
	mk = int32(uint32(mj)>>(uint(w)%32)) ^ AY
	AZ = *(*int32)(unsafe.Add(a, uint32(mk&x<<(uint(y)%32))+uint32(_consts[86])))
	ml = int32(uint32(mk)>>(uint(w)%32)) ^ AZ
	A0 = *(*int32)(unsafe.Add(a, uint32(ml&x<<(uint(y)%32))+uint32(_consts[86])))
	mm = int32(uint32(ml)>>(uint(w)%32)) ^ A0
	A1 = *(*int32)(unsafe.Add(a, uint32(mm&x<<(uint(y)%32))+uint32(_consts[86])))
	f0 = b1 + 20
	d9 = cx + fZ*-20
	f1 = int32(uint32(mm)>>(uint(w)%32)) ^ A1
	goto cX
c1:
	z8 = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+1)))
	fT = 2
	z9 = *(*int32)(unsafe.Add(a, uint32((z8^fR)&255<<(uint(fT)%32))+uint32(_consts[86])))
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
	Ab = *(*int32)(unsafe.Add(a, uint32((Aa^fU)&255<<2)+uint32(_consts[86])))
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
	Ad = *(*int32)(unsafe.Add(a, uint32((Ac^fW)&255<<2)+uint32(_consts[86])))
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
	A3 = *(*int32)(unsafe.Add(a, uint32((A2^f2)&bn<<(uint(aY)%32))+uint32(_consts[86])))
	au = 8
	mo = A3 ^ int32(uint32(f2)>>(uint(au)%32))
	A4 = int32(*(*uint8)(unsafe.Add(a, uint32(at+1))))
	A5 = *(*int32)(unsafe.Add(a, uint32((A4^mo)&bn<<(uint(aY)%32))+uint32(_consts[86])))
	mp = int32(uint32(mo)>>(uint(au)%32)) ^ A5
	A6 = int32(*(*uint8)(unsafe.Add(a, uint32(at+aY))))
	A7 = *(*int32)(unsafe.Add(a, uint32((A6^mp)&bn<<(uint(aY)%32))+uint32(_consts[86])))
	mq = int32(uint32(mp)>>(uint(au)%32)) ^ A7
	A8 = int32(*(*uint8)(unsafe.Add(a, uint32(at+3))))
	A9 = *(*int32)(unsafe.Add(a, uint32((A8^mq)&bn<<(uint(aY)%32))+uint32(_consts[86])))
	mr = int32(uint32(mq)>>(uint(au)%32)) ^ A9
	Ba = int32(*(*uint8)(unsafe.Add(a, uint32(at+4))))
	Bb = *(*int32)(unsafe.Add(a, uint32((Ba^mr)&bn<<(uint(aY)%32))+uint32(_consts[86])))
	ms = int32(uint32(mr)>>(uint(au)%32)) ^ Bb
	Bc = int32(*(*uint8)(unsafe.Add(a, uint32(at+5))))
	Bd = *(*int32)(unsafe.Add(a, uint32((Bc^ms)&bn<<(uint(aY)%32))+uint32(_consts[86])))
	mt = int32(uint32(ms)>>(uint(au)%32)) ^ Bd
	Be = int32(*(*uint8)(unsafe.Add(a, uint32(at+6))))
	Bf = *(*int32)(unsafe.Add(a, uint32((Be^mt)&bn<<(uint(aY)%32))+uint32(_consts[86])))
	mu = int32(uint32(mt)>>(uint(au)%32)) ^ Bf
	mv = 7
	Bg = int32(*(*uint8)(unsafe.Add(a, uint32(at+mv))))
	Bh = *(*int32)(unsafe.Add(a, uint32((Bg^mu)&bn<<(uint(aY)%32))+uint32(_consts[86])))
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
	By = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[81]))))
	*(*uint8)(unsafe.Add(a, uint32(mB+Bx))) = uint8(By)
	mD = *(*int32)(unsafe.Add(a, uint32(g)+20))
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = mD + mC
	Bz = *(*int32)(unsafe.Add(a, uint32(g)+8))
	BA = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[85]))))
	*(*uint8)(unsafe.Add(a, uint32(mD+Bz))) = uint8(BA)
	mE = 0
	*(*uint16)(unsafe.Add(a, uint32(g)+uint32(_consts[81]))) = uint16(mE)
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
	C9 = *(*int32)(unsafe.Add(a, uint32((C8^ej)&255<<2)+uint32(_consts[86])))
	gq = C9 ^ int32(uint32(ej)>>8)
	if bt == 1 {
		bu = gq
		goto g
	}
	Da = int32(*(*uint8)(unsafe.Add(a, uint32(bs)+1)))
	nL = 2
	Db = *(*int32)(unsafe.Add(a, uint32((Da^gq)&255<<(uint(nL)%32))+uint32(_consts[86])))
	gr = Db ^ int32(uint32(gq)>>8)
	if bt == nL {
		bu = gr
		goto g
	}
	Dc = int32(*(*uint8)(unsafe.Add(a, uint32(bs)+2)))
	Dd = *(*int32)(unsafe.Add(a, uint32((Dc^gr)&255<<2)+uint32(_consts[86])))
	gs = Dd ^ int32(uint32(gr)>>8)
	if bt == 3 {
		bu = gs
		goto g
	}
	De = int32(*(*uint8)(unsafe.Add(a, uint32(bs)+3)))
	Df = *(*int32)(unsafe.Add(a, uint32((De^gs)&255<<2)+uint32(_consts[86])))
	gt = Df ^ int32(uint32(gs)>>8)
	if bt == 4 {
		bu = gt
		goto g
	}
	Dg = int32(*(*uint8)(unsafe.Add(a, uint32(bs)+4)))
	Dh = *(*int32)(unsafe.Add(a, uint32((Dg^gt)&255<<2)+uint32(_consts[86])))
	gu = Dh ^ int32(uint32(gt)>>8)
	if bt == 5 {
		bu = gu
		goto g
	}
	Di = int32(*(*uint8)(unsafe.Add(a, uint32(bs)+5)))
	Dj = *(*int32)(unsafe.Add(a, uint32((Di^gu)&255<<2)+uint32(_consts[86])))
	gv = Dj ^ int32(uint32(gu)>>8)
	if bt == 6 {
		bu = gv
		goto g
	}
	Dk = int32(*(*uint8)(unsafe.Add(a, uint32(bs)+6)))
	Dl = *(*int32)(unsafe.Add(a, uint32((Dk^gv)&255<<2)+uint32(_consts[86])))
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
	BX = *(*int32)(unsafe.Add(a, uint32((BW^ec)&255<<2)+uint32(_consts[86])))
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
	B5 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ed)>>(uint(c9)%32))&T)+uint32(_consts[87])))
	da = 14
	B6 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ed)>>(uint(da)%32))&T)+uint32(_consts[88])))
	db = 6
	B7 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ed)>>(uint(db)%32))&T)+uint32(_consts[89])))
	dc = 255
	dd = 2
	B8 = *(*int32)(unsafe.Add(a, uint32(ed&dc<<(uint(dd)%32))+uint32(_consts[90])))
	m4 = B5 ^ (B6 ^ (B7 ^ B8))
	B9 = *(*int32)(unsafe.Add(a, uint32(b5+16)))
	ee = B9 ^ m1
	Ca = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ee)>>(uint(c9)%32))&T)+uint32(_consts[87])))
	Cb = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ee)>>(uint(da)%32))&T)+uint32(_consts[88])))
	Cc = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ee)>>(uint(db)%32))&T)+uint32(_consts[89])))
	Cd = *(*int32)(unsafe.Add(a, uint32(ee&dc<<(uint(dd)%32))+uint32(_consts[90])))
	m5 = Ca ^ (Cb ^ (Cc ^ Cd))
	Ce = *(*int32)(unsafe.Add(a, uint32(b5+12)))
	ef = Ce ^ m2
	Cf = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ef)>>(uint(c9)%32))&T)+uint32(_consts[87])))
	Cg = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ef)>>(uint(da)%32))&T)+uint32(_consts[88])))
	Ch = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ef)>>(uint(db)%32))&T)+uint32(_consts[89])))
	Ci = *(*int32)(unsafe.Add(a, uint32(ef&dc<<(uint(dd)%32))+uint32(_consts[90])))
	m6 = Cf ^ (Cg ^ (Ch ^ Ci))
	Cj = *(*int32)(unsafe.Add(a, uint32(b5+8)))
	eg = Cj ^ mZ
	Ck = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eg)>>(uint(c9)%32))&T)+uint32(_consts[87])))
	Cl = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eg)>>(uint(da)%32))&T)+uint32(_consts[88])))
	Cm = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eg)>>(uint(db)%32))&T)+uint32(_consts[89])))
	Cn = *(*int32)(unsafe.Add(a, uint32(eg&dc<<(uint(dd)%32))+uint32(_consts[90])))
	m7 = Ck ^ (Cl ^ (Cm ^ Cn))
	Co = *(*int32)(unsafe.Add(a, uint32(b5+4)))
	eh = Co ^ m3
	Cp = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eh)>>(uint(c9)%32))&T)+uint32(_consts[87])))
	Cq = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eh)>>(uint(da)%32))&T)+uint32(_consts[88])))
	Cr = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eh)>>(uint(db)%32))&T)+uint32(_consts[89])))
	Cs = *(*int32)(unsafe.Add(a, uint32(eh&dc<<(uint(dd)%32))+uint32(_consts[90])))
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
	Cy = *(*int32)(unsafe.Add(a, uint32(ng&A<<(uint(B)%32))+uint32(_consts[86])))
	nh = int32(uint32(ng)>>(uint(z)%32)) ^ Cy
	Cz = *(*int32)(unsafe.Add(a, uint32(nh&A<<(uint(B)%32))+uint32(_consts[86])))
	ni = int32(uint32(nh)>>(uint(z)%32)) ^ Cz
	CA = *(*int32)(unsafe.Add(a, uint32(ni&A<<(uint(B)%32))+uint32(_consts[86])))
	nj = int32(uint32(ni)>>(uint(z)%32)) ^ CA
	CB = *(*int32)(unsafe.Add(a, uint32(nj&A<<(uint(B)%32))+uint32(_consts[86])))
	nk = Cw ^ (CB ^ nf) ^ int32(uint32(nj)>>(uint(z)%32))
	CC = *(*int32)(unsafe.Add(a, uint32(nk&A<<(uint(B)%32))+uint32(_consts[86])))
	nl = int32(uint32(nk)>>(uint(z)%32)) ^ CC
	CD = *(*int32)(unsafe.Add(a, uint32(nl&A<<(uint(B)%32))+uint32(_consts[86])))
	nm = int32(uint32(nl)>>(uint(z)%32)) ^ CD
	CE = *(*int32)(unsafe.Add(a, uint32(nm&A<<(uint(B)%32))+uint32(_consts[86])))
	nn = int32(uint32(nm)>>(uint(z)%32)) ^ CE
	CF = *(*int32)(unsafe.Add(a, uint32(nn&A<<(uint(B)%32))+uint32(_consts[86])))
	no = Cv ^ (CF ^ nc) ^ int32(uint32(nn)>>(uint(z)%32))
	CG = *(*int32)(unsafe.Add(a, uint32(no&A<<(uint(B)%32))+uint32(_consts[86])))
	np = int32(uint32(no)>>(uint(z)%32)) ^ CG
	CH = *(*int32)(unsafe.Add(a, uint32(np&A<<(uint(B)%32))+uint32(_consts[86])))
	nq = int32(uint32(np)>>(uint(z)%32)) ^ CH
	CI = *(*int32)(unsafe.Add(a, uint32(nq&A<<(uint(B)%32))+uint32(_consts[86])))
	nr = int32(uint32(nq)>>(uint(z)%32)) ^ CI
	CJ = *(*int32)(unsafe.Add(a, uint32(nr&A<<(uint(B)%32))+uint32(_consts[86])))
	ns = Cu ^ (CJ ^ ne) ^ int32(uint32(nr)>>(uint(z)%32))
	CK = *(*int32)(unsafe.Add(a, uint32(ns&A<<(uint(B)%32))+uint32(_consts[86])))
	nt = int32(uint32(ns)>>(uint(z)%32)) ^ CK
	CL = *(*int32)(unsafe.Add(a, uint32(nt&A<<(uint(B)%32))+uint32(_consts[86])))
	nu = int32(uint32(nt)>>(uint(z)%32)) ^ CL
	CM = *(*int32)(unsafe.Add(a, uint32(nu&A<<(uint(B)%32))+uint32(_consts[86])))
	nv = int32(uint32(nu)>>(uint(z)%32)) ^ CM
	CN = *(*int32)(unsafe.Add(a, uint32(nv&A<<(uint(B)%32))+uint32(_consts[86])))
	nw = Ct ^ (CN ^ nd) ^ int32(uint32(nv)>>(uint(z)%32))
	CO = *(*int32)(unsafe.Add(a, uint32(nw&A<<(uint(B)%32))+uint32(_consts[86])))
	nx = int32(uint32(nw)>>(uint(z)%32)) ^ CO
	CP = *(*int32)(unsafe.Add(a, uint32(nx&A<<(uint(B)%32))+uint32(_consts[86])))
	ny = int32(uint32(nx)>>(uint(z)%32)) ^ CP
	CQ = *(*int32)(unsafe.Add(a, uint32(ny&A<<(uint(B)%32))+uint32(_consts[86])))
	nz = int32(uint32(ny)>>(uint(z)%32)) ^ CQ
	CR = *(*int32)(unsafe.Add(a, uint32(nz&A<<(uint(B)%32))+uint32(_consts[86])))
	gl = b6 + 20
	ei = cz + gk*-20
	gm = int32(uint32(nz)>>(uint(z)%32)) ^ CR
	goto c8
dc:
	BY = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+1)))
	ge = 2
	BZ = *(*int32)(unsafe.Add(a, uint32((BY^gc)&255<<(uint(ge)%32))+uint32(_consts[86])))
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
	B1 = *(*int32)(unsafe.Add(a, uint32((B0^gf)&255<<2)+uint32(_consts[86])))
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
	B3 = *(*int32)(unsafe.Add(a, uint32((B2^gh)&255<<2)+uint32(_consts[86])))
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
	CT = *(*int32)(unsafe.Add(a, uint32((CS^gn)&br<<(uint(aZ)%32))+uint32(_consts[86])))
	ax = 8
	nB = CT ^ int32(uint32(gn)>>(uint(ax)%32))
	CU = int32(*(*uint8)(unsafe.Add(a, uint32(aw+1))))
	CV = *(*int32)(unsafe.Add(a, uint32((CU^nB)&br<<(uint(aZ)%32))+uint32(_consts[86])))
	nC = int32(uint32(nB)>>(uint(ax)%32)) ^ CV
	CW = int32(*(*uint8)(unsafe.Add(a, uint32(aw+aZ))))
	CX = *(*int32)(unsafe.Add(a, uint32((CW^nC)&br<<(uint(aZ)%32))+uint32(_consts[86])))
	nD = int32(uint32(nC)>>(uint(ax)%32)) ^ CX
	CY = int32(*(*uint8)(unsafe.Add(a, uint32(aw+3))))
	CZ = *(*int32)(unsafe.Add(a, uint32((CY^nD)&br<<(uint(aZ)%32))+uint32(_consts[86])))
	nE = int32(uint32(nD)>>(uint(ax)%32)) ^ CZ
	C0 = int32(*(*uint8)(unsafe.Add(a, uint32(aw+4))))
	C1 = *(*int32)(unsafe.Add(a, uint32((C0^nE)&br<<(uint(aZ)%32))+uint32(_consts[86])))
	nF = int32(uint32(nE)>>(uint(ax)%32)) ^ C1
	C2 = int32(*(*uint8)(unsafe.Add(a, uint32(aw+5))))
	C3 = *(*int32)(unsafe.Add(a, uint32((C2^nF)&br<<(uint(aZ)%32))+uint32(_consts[86])))
	nG = int32(uint32(nF)>>(uint(ax)%32)) ^ C3
	C4 = int32(*(*uint8)(unsafe.Add(a, uint32(aw+6))))
	C5 = *(*int32)(unsafe.Add(a, uint32((C4^nG)&br<<(uint(aZ)%32))+uint32(_consts[86])))
	nH = int32(uint32(nG)>>(uint(ax)%32)) ^ C5
	nI = 7
	C6 = int32(*(*uint8)(unsafe.Add(a, uint32(aw+nI))))
	C7 = *(*int32)(unsafe.Add(a, uint32((C6^nH)&br<<(uint(aZ)%32))+uint32(_consts[86])))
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
	Gt = *(*int32)(unsafe.Add(a, uint32((Gs^eA)&255<<2)+uint32(_consts[86])))
	g3 = Gt ^ int32(uint32(eA)>>8)
	if bB == 1 {
		bC = g3
		goto h
	}
	Gu = int32(*(*uint8)(unsafe.Add(a, uint32(bA)+1)))
	pZ = 2
	Gv = *(*int32)(unsafe.Add(a, uint32((Gu^g3)&255<<(uint(pZ)%32))+uint32(_consts[86])))
	g4 = Gv ^ int32(uint32(g3)>>8)
	if bB == pZ {
		bC = g4
		goto h
	}
	Gw = int32(*(*uint8)(unsafe.Add(a, uint32(bA)+2)))
	Gx = *(*int32)(unsafe.Add(a, uint32((Gw^g4)&255<<2)+uint32(_consts[86])))
	g5 = Gx ^ int32(uint32(g4)>>8)
	if bB == 3 {
		bC = g5
		goto h
	}
	Gy = int32(*(*uint8)(unsafe.Add(a, uint32(bA)+3)))
	Gz = *(*int32)(unsafe.Add(a, uint32((Gy^g5)&255<<2)+uint32(_consts[86])))
	g6 = Gz ^ int32(uint32(g5)>>8)
	if bB == 4 {
		bC = g6
		goto h
	}
	GA = int32(*(*uint8)(unsafe.Add(a, uint32(bA)+4)))
	GB = *(*int32)(unsafe.Add(a, uint32((GA^g6)&255<<2)+uint32(_consts[86])))
	g7 = GB ^ int32(uint32(g6)>>8)
	if bB == 5 {
		bC = g7
		goto h
	}
	GC = int32(*(*uint8)(unsafe.Add(a, uint32(bA)+5)))
	GD = *(*int32)(unsafe.Add(a, uint32((GC^g7)&255<<2)+uint32(_consts[86])))
	g8 = GD ^ int32(uint32(g7)>>8)
	if bB == 6 {
		bC = g8
		goto h
	}
	GE = int32(*(*uint8)(unsafe.Add(a, uint32(bA)+6)))
	GF = *(*int32)(unsafe.Add(a, uint32((GE^g8)&255<<2)+uint32(_consts[86])))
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
	oN = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[80])))
	if oN == 16 {
		goto ds
	}
	if oN < 8 {
		goto dt
	}
	oS = *(*int32)(unsafe.Add(a, uint32(h)+20))
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = oS + 1
	EX = *(*int32)(unsafe.Add(a, uint32(h)+8))
	EY = int32(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[81]))))
	*(*uint8)(unsafe.Add(a, uint32(oS+EX))) = uint8(EY)
	EZ = int32(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[85]))))
	*(*uint16)(unsafe.Add(a, uint32(h)+uint32(_consts[81]))) = uint16(EZ)
	E0 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[80])))
	oT = E0 - 8
du:
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[80]))) = oT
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
	EG = *(*int32)(unsafe.Add(a, uint32((EF^es)&255<<2)+uint32(_consts[86])))
	gJ = EG ^ int32(uint32(es)>>8)
	if bx == 1 {
		by = gJ
		goto i
	}
	EH = int32(*(*uint8)(unsafe.Add(a, uint32(bw)+1)))
	oL = 2
	EI = *(*int32)(unsafe.Add(a, uint32((EH^gJ)&255<<(uint(oL)%32))+uint32(_consts[86])))
	gK = EI ^ int32(uint32(gJ)>>8)
	if bx == oL {
		by = gK
		goto i
	}
	EJ = int32(*(*uint8)(unsafe.Add(a, uint32(bw)+2)))
	EK = *(*int32)(unsafe.Add(a, uint32((EJ^gK)&255<<2)+uint32(_consts[86])))
	gL = EK ^ int32(uint32(gK)>>8)
	if bx == 3 {
		by = gL
		goto i
	}
	EL = int32(*(*uint8)(unsafe.Add(a, uint32(bw)+3)))
	EM = *(*int32)(unsafe.Add(a, uint32((EL^gL)&255<<2)+uint32(_consts[86])))
	gM = EM ^ int32(uint32(gL)>>8)
	if bx == 4 {
		by = gM
		goto i
	}
	EN = int32(*(*uint8)(unsafe.Add(a, uint32(bw)+4)))
	EO = *(*int32)(unsafe.Add(a, uint32((EN^gM)&255<<2)+uint32(_consts[86])))
	gN = EO ^ int32(uint32(gM)>>8)
	if bx == 5 {
		by = gN
		goto i
	}
	EP = int32(*(*uint8)(unsafe.Add(a, uint32(bw)+5)))
	EQ = *(*int32)(unsafe.Add(a, uint32((EP^gN)&255<<2)+uint32(_consts[86])))
	gO = EQ ^ int32(uint32(gN)>>8)
	if bx == 6 {
		by = gO
		goto i
	}
	ER = int32(*(*uint8)(unsafe.Add(a, uint32(bw)+6)))
	ES = *(*int32)(unsafe.Add(a, uint32((ER^gO)&255<<2)+uint32(_consts[86])))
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
	Du = *(*int32)(unsafe.Add(a, uint32((Dt^el)&255<<2)+uint32(_consts[86])))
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
	DC = *(*int32)(unsafe.Add(a, uint32(int32(uint32(em)>>(uint(df)%32))&U)+uint32(_consts[87])))
	dg = 14
	DD = *(*int32)(unsafe.Add(a, uint32(int32(uint32(em)>>(uint(dg)%32))&U)+uint32(_consts[88])))
	dh = 6
	DE = *(*int32)(unsafe.Add(a, uint32(int32(uint32(em)>>(uint(dh)%32))&U)+uint32(_consts[89])))
	di = 255
	dj = 2
	DF = *(*int32)(unsafe.Add(a, uint32(em&di<<(uint(dj)%32))+uint32(_consts[90])))
	n4 = DC ^ (DD ^ (DE ^ DF))
	DG = *(*int32)(unsafe.Add(a, uint32(ca+16)))
	en = DG ^ n1
	DH = *(*int32)(unsafe.Add(a, uint32(int32(uint32(en)>>(uint(df)%32))&U)+uint32(_consts[87])))
	DI = *(*int32)(unsafe.Add(a, uint32(int32(uint32(en)>>(uint(dg)%32))&U)+uint32(_consts[88])))
	DJ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(en)>>(uint(dh)%32))&U)+uint32(_consts[89])))
	DK = *(*int32)(unsafe.Add(a, uint32(en&di<<(uint(dj)%32))+uint32(_consts[90])))
	n5 = DH ^ (DI ^ (DJ ^ DK))
	DL = *(*int32)(unsafe.Add(a, uint32(ca+12)))
	eo = DL ^ n2
	DM = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eo)>>(uint(df)%32))&U)+uint32(_consts[87])))
	DN = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eo)>>(uint(dg)%32))&U)+uint32(_consts[88])))
	DO = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eo)>>(uint(dh)%32))&U)+uint32(_consts[89])))
	DP = *(*int32)(unsafe.Add(a, uint32(eo&di<<(uint(dj)%32))+uint32(_consts[90])))
	n6 = DM ^ (DN ^ (DO ^ DP))
	DQ = *(*int32)(unsafe.Add(a, uint32(ca+8)))
	ep = DQ ^ nZ
	DR = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ep)>>(uint(df)%32))&U)+uint32(_consts[87])))
	DS = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ep)>>(uint(dg)%32))&U)+uint32(_consts[88])))
	DT = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ep)>>(uint(dh)%32))&U)+uint32(_consts[89])))
	DU = *(*int32)(unsafe.Add(a, uint32(ep&di<<(uint(dj)%32))+uint32(_consts[90])))
	n7 = DR ^ (DS ^ (DT ^ DU))
	DV = *(*int32)(unsafe.Add(a, uint32(ca+4)))
	eq = DV ^ n3
	DW = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eq)>>(uint(df)%32))&U)+uint32(_consts[87])))
	DX = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eq)>>(uint(dg)%32))&U)+uint32(_consts[88])))
	DY = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eq)>>(uint(dh)%32))&U)+uint32(_consts[89])))
	DZ = *(*int32)(unsafe.Add(a, uint32(eq&di<<(uint(dj)%32))+uint32(_consts[90])))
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
	D5 = *(*int32)(unsafe.Add(a, uint32(og&D<<(uint(E)%32))+uint32(_consts[86])))
	oh = int32(uint32(og)>>(uint(C)%32)) ^ D5
	D6 = *(*int32)(unsafe.Add(a, uint32(oh&D<<(uint(E)%32))+uint32(_consts[86])))
	oi = int32(uint32(oh)>>(uint(C)%32)) ^ D6
	D7 = *(*int32)(unsafe.Add(a, uint32(oi&D<<(uint(E)%32))+uint32(_consts[86])))
	oj = int32(uint32(oi)>>(uint(C)%32)) ^ D7
	D8 = *(*int32)(unsafe.Add(a, uint32(oj&D<<(uint(E)%32))+uint32(_consts[86])))
	ok = D3 ^ (D8 ^ of) ^ int32(uint32(oj)>>(uint(C)%32))
	D9 = *(*int32)(unsafe.Add(a, uint32(ok&D<<(uint(E)%32))+uint32(_consts[86])))
	ol = int32(uint32(ok)>>(uint(C)%32)) ^ D9
	Ea = *(*int32)(unsafe.Add(a, uint32(ol&D<<(uint(E)%32))+uint32(_consts[86])))
	om = int32(uint32(ol)>>(uint(C)%32)) ^ Ea
	Eb = *(*int32)(unsafe.Add(a, uint32(om&D<<(uint(E)%32))+uint32(_consts[86])))
	on = int32(uint32(om)>>(uint(C)%32)) ^ Eb
	Ec = *(*int32)(unsafe.Add(a, uint32(on&D<<(uint(E)%32))+uint32(_consts[86])))
	oo = D2 ^ (Ec ^ oc) ^ int32(uint32(on)>>(uint(C)%32))
	Ed = *(*int32)(unsafe.Add(a, uint32(oo&D<<(uint(E)%32))+uint32(_consts[86])))
	op = int32(uint32(oo)>>(uint(C)%32)) ^ Ed
	Ee = *(*int32)(unsafe.Add(a, uint32(op&D<<(uint(E)%32))+uint32(_consts[86])))
	oq = int32(uint32(op)>>(uint(C)%32)) ^ Ee
	Ef = *(*int32)(unsafe.Add(a, uint32(oq&D<<(uint(E)%32))+uint32(_consts[86])))
	or = int32(uint32(oq)>>(uint(C)%32)) ^ Ef
	Eg = *(*int32)(unsafe.Add(a, uint32(or&D<<(uint(E)%32))+uint32(_consts[86])))
	os = D1 ^ (Eg ^ oe) ^ int32(uint32(or)>>(uint(C)%32))
	Eh = *(*int32)(unsafe.Add(a, uint32(os&D<<(uint(E)%32))+uint32(_consts[86])))
	ot = int32(uint32(os)>>(uint(C)%32)) ^ Eh
	Ei = *(*int32)(unsafe.Add(a, uint32(ot&D<<(uint(E)%32))+uint32(_consts[86])))
	ou = int32(uint32(ot)>>(uint(C)%32)) ^ Ei
	Ej = *(*int32)(unsafe.Add(a, uint32(ou&D<<(uint(E)%32))+uint32(_consts[86])))
	ov = int32(uint32(ou)>>(uint(C)%32)) ^ Ej
	Ek = *(*int32)(unsafe.Add(a, uint32(ov&D<<(uint(E)%32))+uint32(_consts[86])))
	ow = D0 ^ (Ek ^ od) ^ int32(uint32(ov)>>(uint(C)%32))
	El = *(*int32)(unsafe.Add(a, uint32(ow&D<<(uint(E)%32))+uint32(_consts[86])))
	ox = int32(uint32(ow)>>(uint(C)%32)) ^ El
	Em = *(*int32)(unsafe.Add(a, uint32(ox&D<<(uint(E)%32))+uint32(_consts[86])))
	oy = int32(uint32(ox)>>(uint(C)%32)) ^ Em
	En = *(*int32)(unsafe.Add(a, uint32(oy&D<<(uint(E)%32))+uint32(_consts[86])))
	oz = int32(uint32(oy)>>(uint(C)%32)) ^ En
	Eo = *(*int32)(unsafe.Add(a, uint32(oz&D<<(uint(E)%32))+uint32(_consts[86])))
	gF = cb + 20
	er = cB + gE*-20
	gG = int32(uint32(oz)>>(uint(C)%32)) ^ Eo
	goto dB
dF:
	Dv = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+1)))
	gy = 2
	Dw = *(*int32)(unsafe.Add(a, uint32((Dv^gw)&255<<(uint(gy)%32))+uint32(_consts[86])))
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
	Dy = *(*int32)(unsafe.Add(a, uint32((Dx^gz)&255<<2)+uint32(_consts[86])))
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
	DA = *(*int32)(unsafe.Add(a, uint32((Dz^gB)&255<<2)+uint32(_consts[86])))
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
	Eq = *(*int32)(unsafe.Add(a, uint32((Ep^gH)&bv<<(uint(a0)%32))+uint32(_consts[86])))
	az = 8
	oB = Eq ^ int32(uint32(gH)>>(uint(az)%32))
	Er = int32(*(*uint8)(unsafe.Add(a, uint32(ay+1))))
	Es = *(*int32)(unsafe.Add(a, uint32((Er^oB)&bv<<(uint(a0)%32))+uint32(_consts[86])))
	oC = int32(uint32(oB)>>(uint(az)%32)) ^ Es
	Et = int32(*(*uint8)(unsafe.Add(a, uint32(ay+a0))))
	Eu = *(*int32)(unsafe.Add(a, uint32((Et^oC)&bv<<(uint(a0)%32))+uint32(_consts[86])))
	oD = int32(uint32(oC)>>(uint(az)%32)) ^ Eu
	Ev = int32(*(*uint8)(unsafe.Add(a, uint32(ay+3))))
	Ew = *(*int32)(unsafe.Add(a, uint32((Ev^oD)&bv<<(uint(a0)%32))+uint32(_consts[86])))
	oE = int32(uint32(oD)>>(uint(az)%32)) ^ Ew
	Ex = int32(*(*uint8)(unsafe.Add(a, uint32(ay+4))))
	Ey = *(*int32)(unsafe.Add(a, uint32((Ex^oE)&bv<<(uint(a0)%32))+uint32(_consts[86])))
	oF = int32(uint32(oE)>>(uint(az)%32)) ^ Ey
	Ez = int32(*(*uint8)(unsafe.Add(a, uint32(ay+5))))
	EA = *(*int32)(unsafe.Add(a, uint32((Ez^oF)&bv<<(uint(a0)%32))+uint32(_consts[86])))
	oG = int32(uint32(oF)>>(uint(az)%32)) ^ EA
	EB = int32(*(*uint8)(unsafe.Add(a, uint32(ay+6))))
	EC = *(*int32)(unsafe.Add(a, uint32((EB^oG)&bv<<(uint(a0)%32))+uint32(_consts[86])))
	oH = int32(uint32(oG)>>(uint(az)%32)) ^ EC
	oI = 7
	ED = int32(*(*uint8)(unsafe.Add(a, uint32(ay+oI))))
	EE = *(*int32)(unsafe.Add(a, uint32((ED^oH)&bv<<(uint(a0)%32))+uint32(_consts[86])))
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
	EU = int32(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[81]))))
	*(*uint8)(unsafe.Add(a, uint32(oO+ET))) = uint8(EU)
	oQ = *(*int32)(unsafe.Add(a, uint32(h)+20))
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = oQ + oP
	EV = *(*int32)(unsafe.Add(a, uint32(h)+8))
	EW = int32(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[85]))))
	*(*uint8)(unsafe.Add(a, uint32(oQ+EV))) = uint8(EW)
	oR = 0
	*(*uint16)(unsafe.Add(a, uint32(h)+uint32(_consts[81]))) = uint16(oR)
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
	Fh = *(*int32)(unsafe.Add(a, uint32((Fg^et)&255<<2)+uint32(_consts[86])))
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
	Fp = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eu)>>(uint(dl)%32))&V)+uint32(_consts[87])))
	dm = 14
	Fq = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eu)>>(uint(dm)%32))&V)+uint32(_consts[88])))
	dn = 6
	Fr = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eu)>>(uint(dn)%32))&V)+uint32(_consts[89])))
	do = 255
	dp = 2
	Fs = *(*int32)(unsafe.Add(a, uint32(eu&do<<(uint(dp)%32))+uint32(_consts[90])))
	pi = Fp ^ (Fq ^ (Fr ^ Fs))
	Ft = *(*int32)(unsafe.Add(a, uint32(cf+16)))
	ev = Ft ^ pf
	Fu = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ev)>>(uint(dl)%32))&V)+uint32(_consts[87])))
	Fv = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ev)>>(uint(dm)%32))&V)+uint32(_consts[88])))
	Fw = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ev)>>(uint(dn)%32))&V)+uint32(_consts[89])))
	Fx = *(*int32)(unsafe.Add(a, uint32(ev&do<<(uint(dp)%32))+uint32(_consts[90])))
	pj = Fu ^ (Fv ^ (Fw ^ Fx))
	Fy = *(*int32)(unsafe.Add(a, uint32(cf+12)))
	ew = Fy ^ pg
	Fz = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ew)>>(uint(dl)%32))&V)+uint32(_consts[87])))
	FA = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ew)>>(uint(dm)%32))&V)+uint32(_consts[88])))
	FB = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ew)>>(uint(dn)%32))&V)+uint32(_consts[89])))
	FC = *(*int32)(unsafe.Add(a, uint32(ew&do<<(uint(dp)%32))+uint32(_consts[90])))
	pk = Fz ^ (FA ^ (FB ^ FC))
	FD = *(*int32)(unsafe.Add(a, uint32(cf+8)))
	ex = FD ^ pd
	FE = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ex)>>(uint(dl)%32))&V)+uint32(_consts[87])))
	FF = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ex)>>(uint(dm)%32))&V)+uint32(_consts[88])))
	FG = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ex)>>(uint(dn)%32))&V)+uint32(_consts[89])))
	FH = *(*int32)(unsafe.Add(a, uint32(ex&do<<(uint(dp)%32))+uint32(_consts[90])))
	pl = FE ^ (FF ^ (FG ^ FH))
	FI = *(*int32)(unsafe.Add(a, uint32(cf+4)))
	ey = FI ^ ph
	FJ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ey)>>(uint(dl)%32))&V)+uint32(_consts[87])))
	FK = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ey)>>(uint(dm)%32))&V)+uint32(_consts[88])))
	FL = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ey)>>(uint(dn)%32))&V)+uint32(_consts[89])))
	FM = *(*int32)(unsafe.Add(a, uint32(ey&do<<(uint(dp)%32))+uint32(_consts[90])))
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
	FS = *(*int32)(unsafe.Add(a, uint32(pu&G<<(uint(H)%32))+uint32(_consts[86])))
	pv = int32(uint32(pu)>>(uint(F)%32)) ^ FS
	FT = *(*int32)(unsafe.Add(a, uint32(pv&G<<(uint(H)%32))+uint32(_consts[86])))
	pw = int32(uint32(pv)>>(uint(F)%32)) ^ FT
	FU = *(*int32)(unsafe.Add(a, uint32(pw&G<<(uint(H)%32))+uint32(_consts[86])))
	px = int32(uint32(pw)>>(uint(F)%32)) ^ FU
	FV = *(*int32)(unsafe.Add(a, uint32(px&G<<(uint(H)%32))+uint32(_consts[86])))
	py = FQ ^ (FV ^ pt) ^ int32(uint32(px)>>(uint(F)%32))
	FW = *(*int32)(unsafe.Add(a, uint32(py&G<<(uint(H)%32))+uint32(_consts[86])))
	pz = int32(uint32(py)>>(uint(F)%32)) ^ FW
	FX = *(*int32)(unsafe.Add(a, uint32(pz&G<<(uint(H)%32))+uint32(_consts[86])))
	pA = int32(uint32(pz)>>(uint(F)%32)) ^ FX
	FY = *(*int32)(unsafe.Add(a, uint32(pA&G<<(uint(H)%32))+uint32(_consts[86])))
	pB = int32(uint32(pA)>>(uint(F)%32)) ^ FY
	FZ = *(*int32)(unsafe.Add(a, uint32(pB&G<<(uint(H)%32))+uint32(_consts[86])))
	pC = FP ^ (FZ ^ pq) ^ int32(uint32(pB)>>(uint(F)%32))
	F0 = *(*int32)(unsafe.Add(a, uint32(pC&G<<(uint(H)%32))+uint32(_consts[86])))
	pD = int32(uint32(pC)>>(uint(F)%32)) ^ F0
	F1 = *(*int32)(unsafe.Add(a, uint32(pD&G<<(uint(H)%32))+uint32(_consts[86])))
	pE = int32(uint32(pD)>>(uint(F)%32)) ^ F1
	F2 = *(*int32)(unsafe.Add(a, uint32(pE&G<<(uint(H)%32))+uint32(_consts[86])))
	pF = int32(uint32(pE)>>(uint(F)%32)) ^ F2
	F3 = *(*int32)(unsafe.Add(a, uint32(pF&G<<(uint(H)%32))+uint32(_consts[86])))
	pG = FO ^ (F3 ^ ps) ^ int32(uint32(pF)>>(uint(F)%32))
	F4 = *(*int32)(unsafe.Add(a, uint32(pG&G<<(uint(H)%32))+uint32(_consts[86])))
	pH = int32(uint32(pG)>>(uint(F)%32)) ^ F4
	F5 = *(*int32)(unsafe.Add(a, uint32(pH&G<<(uint(H)%32))+uint32(_consts[86])))
	pI = int32(uint32(pH)>>(uint(F)%32)) ^ F5
	F6 = *(*int32)(unsafe.Add(a, uint32(pI&G<<(uint(H)%32))+uint32(_consts[86])))
	pJ = int32(uint32(pI)>>(uint(F)%32)) ^ F6
	F7 = *(*int32)(unsafe.Add(a, uint32(pJ&G<<(uint(H)%32))+uint32(_consts[86])))
	pK = FN ^ (F7 ^ pr) ^ int32(uint32(pJ)>>(uint(F)%32))
	F8 = *(*int32)(unsafe.Add(a, uint32(pK&G<<(uint(H)%32))+uint32(_consts[86])))
	pL = int32(uint32(pK)>>(uint(F)%32)) ^ F8
	F9 = *(*int32)(unsafe.Add(a, uint32(pL&G<<(uint(H)%32))+uint32(_consts[86])))
	pM = int32(uint32(pL)>>(uint(F)%32)) ^ F9
	Ga = *(*int32)(unsafe.Add(a, uint32(pM&G<<(uint(H)%32))+uint32(_consts[86])))
	pN = int32(uint32(pM)>>(uint(F)%32)) ^ Ga
	Gb = *(*int32)(unsafe.Add(a, uint32(pN&G<<(uint(H)%32))+uint32(_consts[86])))
	gZ = cg + 20
	ez = cD + gY*-20
	g0 = int32(uint32(pN)>>(uint(F)%32)) ^ Gb
	goto dm
dK:
	Fi = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+1)))
	gS = 2
	Fj = *(*int32)(unsafe.Add(a, uint32((Fi^gQ)&255<<(uint(gS)%32))+uint32(_consts[86])))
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
	Fl = *(*int32)(unsafe.Add(a, uint32((Fk^gT)&255<<2)+uint32(_consts[86])))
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
	Fn = *(*int32)(unsafe.Add(a, uint32((Fm^gV)&255<<2)+uint32(_consts[86])))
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
	Gd = *(*int32)(unsafe.Add(a, uint32((Gc^g1)&bz<<(uint(a1)%32))+uint32(_consts[86])))
	aC = 8
	pP = Gd ^ int32(uint32(g1)>>(uint(aC)%32))
	Ge = int32(*(*uint8)(unsafe.Add(a, uint32(aB+1))))
	Gf = *(*int32)(unsafe.Add(a, uint32((Ge^pP)&bz<<(uint(a1)%32))+uint32(_consts[86])))
	pQ = int32(uint32(pP)>>(uint(aC)%32)) ^ Gf
	Gg = int32(*(*uint8)(unsafe.Add(a, uint32(aB+a1))))
	Gh = *(*int32)(unsafe.Add(a, uint32((Gg^pQ)&bz<<(uint(a1)%32))+uint32(_consts[86])))
	pR = int32(uint32(pQ)>>(uint(aC)%32)) ^ Gh
	Gi = int32(*(*uint8)(unsafe.Add(a, uint32(aB+3))))
	Gj = *(*int32)(unsafe.Add(a, uint32((Gi^pR)&bz<<(uint(a1)%32))+uint32(_consts[86])))
	pS = int32(uint32(pR)>>(uint(aC)%32)) ^ Gj
	Gk = int32(*(*uint8)(unsafe.Add(a, uint32(aB+4))))
	Gl = *(*int32)(unsafe.Add(a, uint32((Gk^pS)&bz<<(uint(a1)%32))+uint32(_consts[86])))
	pT = int32(uint32(pS)>>(uint(aC)%32)) ^ Gl
	Gm = int32(*(*uint8)(unsafe.Add(a, uint32(aB+5))))
	Gn = *(*int32)(unsafe.Add(a, uint32((Gm^pT)&bz<<(uint(a1)%32))+uint32(_consts[86])))
	pU = int32(uint32(pT)>>(uint(aC)%32)) ^ Gn
	Go = int32(*(*uint8)(unsafe.Add(a, uint32(aB+6))))
	Gp = *(*int32)(unsafe.Add(a, uint32((Go^pU)&bz<<(uint(a1)%32))+uint32(_consts[86])))
	pV = int32(uint32(pU)>>(uint(aC)%32)) ^ Gp
	pW = 7
	Gq = int32(*(*uint8)(unsafe.Add(a, uint32(aB+pW))))
	Gr = *(*int32)(unsafe.Add(a, uint32((Gq^pV)&bz<<(uint(a1)%32))+uint32(_consts[86])))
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
	q1 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[80])))
	if q1 == 16 {
		goto dR
	}
	if q1 < 8 {
		goto dS
	}
	q6 = *(*int32)(unsafe.Add(a, uint32(i)+20))
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = q6 + 1
	Ih = *(*int32)(unsafe.Add(a, uint32(i)+8))
	Ii = int32(*(*uint8)(unsafe.Add(a, uint32(i)+uint32(_consts[81]))))
	*(*uint8)(unsafe.Add(a, uint32(q6+Ih))) = uint8(Ii)
	Ij = int32(*(*uint8)(unsafe.Add(a, uint32(i)+uint32(_consts[85]))))
	*(*uint16)(unsafe.Add(a, uint32(i)+uint32(_consts[81]))) = uint16(Ij)
	Ik = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[80])))
	q7 = Ik - 8
dT:
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[80]))) = q7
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
	H0 = *(*int32)(unsafe.Add(a, uint32((HZ^eJ)&255<<2)+uint32(_consts[86])))
	hm = H0 ^ int32(uint32(eJ)>>8)
	if bF == 1 {
		bG = hm
		goto j
	}
	H1 = int32(*(*uint8)(unsafe.Add(a, uint32(bE)+1)))
	qZ = 2
	H2 = *(*int32)(unsafe.Add(a, uint32((H1^hm)&255<<(uint(qZ)%32))+uint32(_consts[86])))
	hn = H2 ^ int32(uint32(hm)>>8)
	if bF == qZ {
		bG = hn
		goto j
	}
	H3 = int32(*(*uint8)(unsafe.Add(a, uint32(bE)+2)))
	H4 = *(*int32)(unsafe.Add(a, uint32((H3^hn)&255<<2)+uint32(_consts[86])))
	ho = H4 ^ int32(uint32(hn)>>8)
	if bF == 3 {
		bG = ho
		goto j
	}
	H5 = int32(*(*uint8)(unsafe.Add(a, uint32(bE)+3)))
	H6 = *(*int32)(unsafe.Add(a, uint32((H5^ho)&255<<2)+uint32(_consts[86])))
	hp = H6 ^ int32(uint32(ho)>>8)
	if bF == 4 {
		bG = hp
		goto j
	}
	H7 = int32(*(*uint8)(unsafe.Add(a, uint32(bE)+4)))
	H8 = *(*int32)(unsafe.Add(a, uint32((H7^hp)&255<<2)+uint32(_consts[86])))
	hq = H8 ^ int32(uint32(hp)>>8)
	if bF == 5 {
		bG = hq
		goto j
	}
	H9 = int32(*(*uint8)(unsafe.Add(a, uint32(bE)+5)))
	Ia = *(*int32)(unsafe.Add(a, uint32((H9^hq)&255<<2)+uint32(_consts[86])))
	hr = Ia ^ int32(uint32(hq)>>8)
	if bF == 6 {
		bG = hr
		goto j
	}
	Ib = int32(*(*uint8)(unsafe.Add(a, uint32(bE)+6)))
	Ic = *(*int32)(unsafe.Add(a, uint32((Ib^hr)&255<<2)+uint32(_consts[86])))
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
	GO = *(*int32)(unsafe.Add(a, uint32((GN^eC)&255<<2)+uint32(_consts[86])))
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
	GW = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eD)>>(uint(dr)%32))&W)+uint32(_consts[87])))
	ds = 14
	GX = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eD)>>(uint(ds)%32))&W)+uint32(_consts[88])))
	dt = 6
	GY = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eD)>>(uint(dt)%32))&W)+uint32(_consts[89])))
	du = 255
	dv = 2
	GZ = *(*int32)(unsafe.Add(a, uint32(eD&du<<(uint(dv)%32))+uint32(_consts[90])))
	qi = GW ^ (GX ^ (GY ^ GZ))
	G0 = *(*int32)(unsafe.Add(a, uint32(ck+16)))
	eE = G0 ^ qf
	G1 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eE)>>(uint(dr)%32))&W)+uint32(_consts[87])))
	G2 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eE)>>(uint(ds)%32))&W)+uint32(_consts[88])))
	G3 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eE)>>(uint(dt)%32))&W)+uint32(_consts[89])))
	G4 = *(*int32)(unsafe.Add(a, uint32(eE&du<<(uint(dv)%32))+uint32(_consts[90])))
	qj = G1 ^ (G2 ^ (G3 ^ G4))
	G5 = *(*int32)(unsafe.Add(a, uint32(ck+12)))
	eF = G5 ^ qg
	G6 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eF)>>(uint(dr)%32))&W)+uint32(_consts[87])))
	G7 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eF)>>(uint(ds)%32))&W)+uint32(_consts[88])))
	G8 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eF)>>(uint(dt)%32))&W)+uint32(_consts[89])))
	G9 = *(*int32)(unsafe.Add(a, uint32(eF&du<<(uint(dv)%32))+uint32(_consts[90])))
	qk = G6 ^ (G7 ^ (G8 ^ G9))
	Ha = *(*int32)(unsafe.Add(a, uint32(ck+8)))
	eG = Ha ^ qd
	Hb = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eG)>>(uint(dr)%32))&W)+uint32(_consts[87])))
	Hc = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eG)>>(uint(ds)%32))&W)+uint32(_consts[88])))
	Hd = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eG)>>(uint(dt)%32))&W)+uint32(_consts[89])))
	He = *(*int32)(unsafe.Add(a, uint32(eG&du<<(uint(dv)%32))+uint32(_consts[90])))
	ql = Hb ^ (Hc ^ (Hd ^ He))
	Hf = *(*int32)(unsafe.Add(a, uint32(ck+4)))
	eH = Hf ^ qh
	Hg = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eH)>>(uint(dr)%32))&W)+uint32(_consts[87])))
	Hh = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eH)>>(uint(ds)%32))&W)+uint32(_consts[88])))
	Hi = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eH)>>(uint(dt)%32))&W)+uint32(_consts[89])))
	Hj = *(*int32)(unsafe.Add(a, uint32(eH&du<<(uint(dv)%32))+uint32(_consts[90])))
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
	Hp = *(*int32)(unsafe.Add(a, uint32(qu&J<<(uint(K)%32))+uint32(_consts[86])))
	qv = int32(uint32(qu)>>(uint(I)%32)) ^ Hp
	Hq = *(*int32)(unsafe.Add(a, uint32(qv&J<<(uint(K)%32))+uint32(_consts[86])))
	qw = int32(uint32(qv)>>(uint(I)%32)) ^ Hq
	Hr = *(*int32)(unsafe.Add(a, uint32(qw&J<<(uint(K)%32))+uint32(_consts[86])))
	qx = int32(uint32(qw)>>(uint(I)%32)) ^ Hr
	Hs = *(*int32)(unsafe.Add(a, uint32(qx&J<<(uint(K)%32))+uint32(_consts[86])))
	qy = Hn ^ (Hs ^ qt) ^ int32(uint32(qx)>>(uint(I)%32))
	Ht = *(*int32)(unsafe.Add(a, uint32(qy&J<<(uint(K)%32))+uint32(_consts[86])))
	qz = int32(uint32(qy)>>(uint(I)%32)) ^ Ht
	Hu = *(*int32)(unsafe.Add(a, uint32(qz&J<<(uint(K)%32))+uint32(_consts[86])))
	qA = int32(uint32(qz)>>(uint(I)%32)) ^ Hu
	Hv = *(*int32)(unsafe.Add(a, uint32(qA&J<<(uint(K)%32))+uint32(_consts[86])))
	qB = int32(uint32(qA)>>(uint(I)%32)) ^ Hv
	Hw = *(*int32)(unsafe.Add(a, uint32(qB&J<<(uint(K)%32))+uint32(_consts[86])))
	qC = Hm ^ (Hw ^ qq) ^ int32(uint32(qB)>>(uint(I)%32))
	Hx = *(*int32)(unsafe.Add(a, uint32(qC&J<<(uint(K)%32))+uint32(_consts[86])))
	qD = int32(uint32(qC)>>(uint(I)%32)) ^ Hx
	Hy = *(*int32)(unsafe.Add(a, uint32(qD&J<<(uint(K)%32))+uint32(_consts[86])))
	qE = int32(uint32(qD)>>(uint(I)%32)) ^ Hy
	Hz = *(*int32)(unsafe.Add(a, uint32(qE&J<<(uint(K)%32))+uint32(_consts[86])))
	qF = int32(uint32(qE)>>(uint(I)%32)) ^ Hz
	HA = *(*int32)(unsafe.Add(a, uint32(qF&J<<(uint(K)%32))+uint32(_consts[86])))
	qG = Hl ^ (HA ^ qs) ^ int32(uint32(qF)>>(uint(I)%32))
	HB = *(*int32)(unsafe.Add(a, uint32(qG&J<<(uint(K)%32))+uint32(_consts[86])))
	qH = int32(uint32(qG)>>(uint(I)%32)) ^ HB
	HC = *(*int32)(unsafe.Add(a, uint32(qH&J<<(uint(K)%32))+uint32(_consts[86])))
	qI = int32(uint32(qH)>>(uint(I)%32)) ^ HC
	HD = *(*int32)(unsafe.Add(a, uint32(qI&J<<(uint(K)%32))+uint32(_consts[86])))
	qJ = int32(uint32(qI)>>(uint(I)%32)) ^ HD
	HE = *(*int32)(unsafe.Add(a, uint32(qJ&J<<(uint(K)%32))+uint32(_consts[86])))
	qK = Hk ^ (HE ^ qr) ^ int32(uint32(qJ)>>(uint(I)%32))
	HF = *(*int32)(unsafe.Add(a, uint32(qK&J<<(uint(K)%32))+uint32(_consts[86])))
	qL = int32(uint32(qK)>>(uint(I)%32)) ^ HF
	HG = *(*int32)(unsafe.Add(a, uint32(qL&J<<(uint(K)%32))+uint32(_consts[86])))
	qM = int32(uint32(qL)>>(uint(I)%32)) ^ HG
	HH = *(*int32)(unsafe.Add(a, uint32(qM&J<<(uint(K)%32))+uint32(_consts[86])))
	qN = int32(uint32(qM)>>(uint(I)%32)) ^ HH
	HI = *(*int32)(unsafe.Add(a, uint32(qN&J<<(uint(K)%32))+uint32(_consts[86])))
	hi = cl + 20
	eI = cF + hh*-20
	hj = int32(uint32(qN)>>(uint(I)%32)) ^ HI
	goto d0
d4:
	GP = int32(*(*uint8)(unsafe.Add(a, uint32(af)+1)))
	hb = 2
	GQ = *(*int32)(unsafe.Add(a, uint32((GP^g9)&255<<(uint(hb)%32))+uint32(_consts[86])))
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
	GS = *(*int32)(unsafe.Add(a, uint32((GR^hc)&255<<2)+uint32(_consts[86])))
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
	GU = *(*int32)(unsafe.Add(a, uint32((GT^he)&255<<2)+uint32(_consts[86])))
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
	HK = *(*int32)(unsafe.Add(a, uint32((HJ^hk)&bD<<(uint(a2)%32))+uint32(_consts[86])))
	aE = 8
	qP = HK ^ int32(uint32(hk)>>(uint(aE)%32))
	HL = int32(*(*uint8)(unsafe.Add(a, uint32(aD+1))))
	HM = *(*int32)(unsafe.Add(a, uint32((HL^qP)&bD<<(uint(a2)%32))+uint32(_consts[86])))
	qQ = int32(uint32(qP)>>(uint(aE)%32)) ^ HM
	HN = int32(*(*uint8)(unsafe.Add(a, uint32(aD+a2))))
	HO = *(*int32)(unsafe.Add(a, uint32((HN^qQ)&bD<<(uint(a2)%32))+uint32(_consts[86])))
	qR = int32(uint32(qQ)>>(uint(aE)%32)) ^ HO
	HP = int32(*(*uint8)(unsafe.Add(a, uint32(aD+3))))
	HQ = *(*int32)(unsafe.Add(a, uint32((HP^qR)&bD<<(uint(a2)%32))+uint32(_consts[86])))
	qS = int32(uint32(qR)>>(uint(aE)%32)) ^ HQ
	HR = int32(*(*uint8)(unsafe.Add(a, uint32(aD+4))))
	HS = *(*int32)(unsafe.Add(a, uint32((HR^qS)&bD<<(uint(a2)%32))+uint32(_consts[86])))
	qT = int32(uint32(qS)>>(uint(aE)%32)) ^ HS
	HT = int32(*(*uint8)(unsafe.Add(a, uint32(aD+5))))
	HU = *(*int32)(unsafe.Add(a, uint32((HT^qT)&bD<<(uint(a2)%32))+uint32(_consts[86])))
	qU = int32(uint32(qT)>>(uint(aE)%32)) ^ HU
	HV = int32(*(*uint8)(unsafe.Add(a, uint32(aD+6))))
	HW = *(*int32)(unsafe.Add(a, uint32((HV^qU)&bD<<(uint(a2)%32))+uint32(_consts[86])))
	qV = int32(uint32(qU)>>(uint(aE)%32)) ^ HW
	qW = 7
	HX = int32(*(*uint8)(unsafe.Add(a, uint32(aD+qW))))
	HY = *(*int32)(unsafe.Add(a, uint32((HX^qV)&bD<<(uint(a2)%32))+uint32(_consts[86])))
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
	Ie = int32(*(*uint8)(unsafe.Add(a, uint32(i)+uint32(_consts[81]))))
	*(*uint8)(unsafe.Add(a, uint32(q2+Id))) = uint8(Ie)
	q4 = *(*int32)(unsafe.Add(a, uint32(i)+20))
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = q4 + q3
	If = *(*int32)(unsafe.Add(a, uint32(i)+8))
	Ig = int32(*(*uint8)(unsafe.Add(a, uint32(i)+uint32(_consts[85]))))
	*(*uint8)(unsafe.Add(a, uint32(q4+If))) = uint8(Ig)
	q5 = 0
	*(*uint16)(unsafe.Add(a, uint32(i)+uint32(_consts[81]))) = uint16(q5)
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
	IB = *(*int32)(unsafe.Add(a, uint32((IA^eK)&255<<2)+uint32(_consts[86])))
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
	IJ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eL)>>(uint(dx)%32))&X)+uint32(_consts[87])))
	dy = 14
	IK = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eL)>>(uint(dy)%32))&X)+uint32(_consts[88])))
	dz = 6
	IL = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eL)>>(uint(dz)%32))&X)+uint32(_consts[89])))
	dA = 255
	dB = 2
	IM = *(*int32)(unsafe.Add(a, uint32(eL&dA<<(uint(dB)%32))+uint32(_consts[90])))
	rw = IJ ^ (IK ^ (IL ^ IM))
	IN = *(*int32)(unsafe.Add(a, uint32(cp+16)))
	eM = IN ^ rt
	IO = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eM)>>(uint(dx)%32))&X)+uint32(_consts[87])))
	IP = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eM)>>(uint(dy)%32))&X)+uint32(_consts[88])))
	IQ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eM)>>(uint(dz)%32))&X)+uint32(_consts[89])))
	IR = *(*int32)(unsafe.Add(a, uint32(eM&dA<<(uint(dB)%32))+uint32(_consts[90])))
	rx = IO ^ (IP ^ (IQ ^ IR))
	IS = *(*int32)(unsafe.Add(a, uint32(cp+12)))
	eN = IS ^ ru
	IT = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eN)>>(uint(dx)%32))&X)+uint32(_consts[87])))
	IU = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eN)>>(uint(dy)%32))&X)+uint32(_consts[88])))
	IV = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eN)>>(uint(dz)%32))&X)+uint32(_consts[89])))
	IW = *(*int32)(unsafe.Add(a, uint32(eN&dA<<(uint(dB)%32))+uint32(_consts[90])))
	ry = IT ^ (IU ^ (IV ^ IW))
	IX = *(*int32)(unsafe.Add(a, uint32(cp+8)))
	eO = IX ^ rr
	IY = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eO)>>(uint(dx)%32))&X)+uint32(_consts[87])))
	IZ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eO)>>(uint(dy)%32))&X)+uint32(_consts[88])))
	I0 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eO)>>(uint(dz)%32))&X)+uint32(_consts[89])))
	I1 = *(*int32)(unsafe.Add(a, uint32(eO&dA<<(uint(dB)%32))+uint32(_consts[90])))
	rz = IY ^ (IZ ^ (I0 ^ I1))
	I2 = *(*int32)(unsafe.Add(a, uint32(cp+4)))
	eP = I2 ^ rv
	I3 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eP)>>(uint(dx)%32))&X)+uint32(_consts[87])))
	I4 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eP)>>(uint(dy)%32))&X)+uint32(_consts[88])))
	I5 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eP)>>(uint(dz)%32))&X)+uint32(_consts[89])))
	I6 = *(*int32)(unsafe.Add(a, uint32(eP&dA<<(uint(dB)%32))+uint32(_consts[90])))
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
	Jc = *(*int32)(unsafe.Add(a, uint32(rI&N<<(uint(O)%32))+uint32(_consts[86])))
	rJ = int32(uint32(rI)>>(uint(L)%32)) ^ Jc
	Jd = *(*int32)(unsafe.Add(a, uint32(rJ&N<<(uint(O)%32))+uint32(_consts[86])))
	rK = int32(uint32(rJ)>>(uint(L)%32)) ^ Jd
	Je = *(*int32)(unsafe.Add(a, uint32(rK&N<<(uint(O)%32))+uint32(_consts[86])))
	rL = int32(uint32(rK)>>(uint(L)%32)) ^ Je
	Jf = *(*int32)(unsafe.Add(a, uint32(rL&N<<(uint(O)%32))+uint32(_consts[86])))
	rM = Ja ^ (Jf ^ rH) ^ int32(uint32(rL)>>(uint(L)%32))
	Jg = *(*int32)(unsafe.Add(a, uint32(rM&N<<(uint(O)%32))+uint32(_consts[86])))
	rN = int32(uint32(rM)>>(uint(L)%32)) ^ Jg
	Jh = *(*int32)(unsafe.Add(a, uint32(rN&N<<(uint(O)%32))+uint32(_consts[86])))
	rO = int32(uint32(rN)>>(uint(L)%32)) ^ Jh
	Ji = *(*int32)(unsafe.Add(a, uint32(rO&N<<(uint(O)%32))+uint32(_consts[86])))
	rP = int32(uint32(rO)>>(uint(L)%32)) ^ Ji
	Jj = *(*int32)(unsafe.Add(a, uint32(rP&N<<(uint(O)%32))+uint32(_consts[86])))
	rQ = I9 ^ (Jj ^ rE) ^ int32(uint32(rP)>>(uint(L)%32))
	Jk = *(*int32)(unsafe.Add(a, uint32(rQ&N<<(uint(O)%32))+uint32(_consts[86])))
	rR = int32(uint32(rQ)>>(uint(L)%32)) ^ Jk
	Jl = *(*int32)(unsafe.Add(a, uint32(rR&N<<(uint(O)%32))+uint32(_consts[86])))
	rS = int32(uint32(rR)>>(uint(L)%32)) ^ Jl
	Jm = *(*int32)(unsafe.Add(a, uint32(rS&N<<(uint(O)%32))+uint32(_consts[86])))
	rT = int32(uint32(rS)>>(uint(L)%32)) ^ Jm
	Jn = *(*int32)(unsafe.Add(a, uint32(rT&N<<(uint(O)%32))+uint32(_consts[86])))
	rU = I8 ^ (Jn ^ rG) ^ int32(uint32(rT)>>(uint(L)%32))
	Jo = *(*int32)(unsafe.Add(a, uint32(rU&N<<(uint(O)%32))+uint32(_consts[86])))
	rV = int32(uint32(rU)>>(uint(L)%32)) ^ Jo
	Jp = *(*int32)(unsafe.Add(a, uint32(rV&N<<(uint(O)%32))+uint32(_consts[86])))
	rW = int32(uint32(rV)>>(uint(L)%32)) ^ Jp
	Jq = *(*int32)(unsafe.Add(a, uint32(rW&N<<(uint(O)%32))+uint32(_consts[86])))
	rX = int32(uint32(rW)>>(uint(L)%32)) ^ Jq
	Jr = *(*int32)(unsafe.Add(a, uint32(rX&N<<(uint(O)%32))+uint32(_consts[86])))
	rY = I7 ^ (Jr ^ rF) ^ int32(uint32(rX)>>(uint(L)%32))
	Js = *(*int32)(unsafe.Add(a, uint32(rY&N<<(uint(O)%32))+uint32(_consts[86])))
	rZ = int32(uint32(rY)>>(uint(L)%32)) ^ Js
	Jt = *(*int32)(unsafe.Add(a, uint32(rZ&N<<(uint(O)%32))+uint32(_consts[86])))
	r0 = int32(uint32(rZ)>>(uint(L)%32)) ^ Jt
	Ju = *(*int32)(unsafe.Add(a, uint32(r0&N<<(uint(O)%32))+uint32(_consts[86])))
	r1 = int32(uint32(r0)>>(uint(L)%32)) ^ Ju
	Jv = *(*int32)(unsafe.Add(a, uint32(r1&N<<(uint(O)%32))+uint32(_consts[86])))
	hC = cq + 20
	eQ = cH + hB*-20
	hD = int32(uint32(r1)>>(uint(L)%32)) ^ Jv
	goto bs
d9:
	IC = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+1)))
	hv = 2
	ID = *(*int32)(unsafe.Add(a, uint32((IC^ht)&255<<(uint(hv)%32))+uint32(_consts[86])))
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
	IF = *(*int32)(unsafe.Add(a, uint32((IE^hw)&255<<2)+uint32(_consts[86])))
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
	IH = *(*int32)(unsafe.Add(a, uint32((IG^hy)&255<<2)+uint32(_consts[86])))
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
	Jx = *(*int32)(unsafe.Add(a, uint32((Jw^hE)&bH<<(uint(a3)%32))+uint32(_consts[86])))
	aH = 8
	r3 = Jx ^ int32(uint32(hE)>>(uint(aH)%32))
	Jy = int32(*(*uint8)(unsafe.Add(a, uint32(aG+1))))
	Jz = *(*int32)(unsafe.Add(a, uint32((Jy^r3)&bH<<(uint(a3)%32))+uint32(_consts[86])))
	r4 = int32(uint32(r3)>>(uint(aH)%32)) ^ Jz
	JA = int32(*(*uint8)(unsafe.Add(a, uint32(aG+a3))))
	JB = *(*int32)(unsafe.Add(a, uint32((JA^r4)&bH<<(uint(a3)%32))+uint32(_consts[86])))
	r5 = int32(uint32(r4)>>(uint(aH)%32)) ^ JB
	JC = int32(*(*uint8)(unsafe.Add(a, uint32(aG+3))))
	JD = *(*int32)(unsafe.Add(a, uint32((JC^r5)&bH<<(uint(a3)%32))+uint32(_consts[86])))
	r6 = int32(uint32(r5)>>(uint(aH)%32)) ^ JD
	JE = int32(*(*uint8)(unsafe.Add(a, uint32(aG+4))))
	JF = *(*int32)(unsafe.Add(a, uint32((JE^r6)&bH<<(uint(a3)%32))+uint32(_consts[86])))
	r7 = int32(uint32(r6)>>(uint(aH)%32)) ^ JF
	JG = int32(*(*uint8)(unsafe.Add(a, uint32(aG+5))))
	JH = *(*int32)(unsafe.Add(a, uint32((JG^r7)&bH<<(uint(a3)%32))+uint32(_consts[86])))
	r8 = int32(uint32(r7)>>(uint(aH)%32)) ^ JH
	JI = int32(*(*uint8)(unsafe.Add(a, uint32(aG+6))))
	JJ = *(*int32)(unsafe.Add(a, uint32((JI^r8)&bH<<(uint(a3)%32))+uint32(_consts[86])))
	r9 = int32(uint32(r8)>>(uint(aH)%32)) ^ JJ
	sa = 7
	JK = int32(*(*uint8)(unsafe.Add(a, uint32(aG+sa))))
	JL = *(*int32)(unsafe.Add(a, uint32((JK^r9)&bH<<(uint(a3)%32))+uint32(_consts[86])))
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
	Kg = Fn2092(m, hN, hN, hN)
	a = m.M
	d = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = Kg
	goto bi
ee:
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	m.StepsLeft = d - 1
	Fn12172(m, a4)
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
	Ks = Fn12183(m, c, ah)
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
	Fn12180(m, c)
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
	hW = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[91])))
	if uint32(eU) < 3 {
		tp = aN
		hX = hW
		goto ac
	}
	cL = 1
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[91]))) = hW + cL
	LT = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[92])))
	*(*uint8)(unsafe.Add(a, uint32(LT+hW))) = uint8(cL)
	tg = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[91]))) = tg + cL
	LU = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[92])))
	th = 0
	*(*uint8)(unsafe.Add(a, uint32(tg+LU))) = uint8(th)
	ti = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[91]))) = ti + cL
	LV = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[92])))
	tj = eU - 3
	*(*uint8)(unsafe.Add(a, uint32(ti+LV))) = uint8(tj)
	tk = *(*int32)(unsafe.Add(a, uint32(c)+96))
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = th
	LW = int32(*(*uint8)(unsafe.Add(a, uint32(tj&255)+uint32(_consts[93]))))
	tl = 2
	tm = c + 1176 + LW<<(uint(tl)%32)
	LX = int32(*(*uint16)(unsafe.Add(a, uint32(tm))))
	LY = LX + cL
	*(*uint16)(unsafe.Add(a, uint32(tm))) = uint16(LY)
	LZ = int32(*(*uint8)(unsafe.Add(a, _consts[94])))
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
	Mh = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[91])))
	Mi = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[95])))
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
	Fn12173(m, c, tx, tw-hY, 0)
	a = m.M
	d = m.StepsLeft
	Mk = *(*int32)(unsafe.Add(a, uint32(c)+108))
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = Mk
	a9 = *(*int32)(unsafe.Add(a, uint32(c)))
	n = *(*int32)(unsafe.Add(a, uint32(a9)+28))
	ty = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[80])))
	if ty == 16 {
		goto ev
	}
	if ty < 8 {
		goto ew
	}
	tD = *(*int32)(unsafe.Add(a, uint32(n)+20))
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = tD + 1
	Mp = *(*int32)(unsafe.Add(a, uint32(n)+8))
	Mq = int32(*(*uint8)(unsafe.Add(a, uint32(n)+uint32(_consts[81]))))
	*(*uint8)(unsafe.Add(a, uint32(tD+Mp))) = uint8(Mq)
	Mr = int32(*(*uint8)(unsafe.Add(a, uint32(n)+uint32(_consts[85]))))
	*(*uint16)(unsafe.Add(a, uint32(n)+uint32(_consts[81]))) = uint16(Mr)
	Ms = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[80])))
	tE = Ms - 8
ex:
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[80]))) = tE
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
	Fn12180(m, c)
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
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[84]))) = 0
	if ah == 4 {
		goto eD
	}
	Lm = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[91])))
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
	Fn12173(m, c, sS, Lo-hR, 0)
	a = m.M
	d = m.StepsLeft
	Lp = *(*int32)(unsafe.Add(a, uint32(c)+108))
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = Lp
	a8 = *(*int32)(unsafe.Add(a, uint32(c)))
	l = *(*int32)(unsafe.Add(a, uint32(a8)+28))
	sT = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[80])))
	if sT == 16 {
		goto eG
	}
	if sT < 8 {
		goto eH
	}
	sY = *(*int32)(unsafe.Add(a, uint32(l)+20))
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = sY + 1
	Lu = *(*int32)(unsafe.Add(a, uint32(l)+8))
	Lv = int32(*(*uint8)(unsafe.Add(a, uint32(l)+uint32(_consts[81]))))
	*(*uint8)(unsafe.Add(a, uint32(sY+Lu))) = uint8(Lv)
	Lw = int32(*(*uint8)(unsafe.Add(a, uint32(l)+uint32(_consts[85]))))
	*(*uint16)(unsafe.Add(a, uint32(l)+uint32(_consts[81]))) = uint16(Lw)
	Lx = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[80])))
	sZ = Lx - 8
eI:
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[80]))) = sZ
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
	sq = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[91])))
	cK = 1
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[91]))) = sq + cK
	Ky = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[92])))
	*(*uint8)(unsafe.Add(a, uint32(sq+Ky))) = uint8(hO)
	sr = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[91]))) = sr + cK
	Kz = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[92])))
	*(*uint8)(unsafe.Add(a, uint32(sr+Kz))) = uint8(hO)
	ss = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[91]))) = ss + cK
	KA = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[92])))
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
	KF = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[91])))
	KG = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[95])))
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
	Fn12173(m, c, sv, su-hP, 0)
	a = m.M
	d = m.StepsLeft
	KI = *(*int32)(unsafe.Add(a, uint32(c)+108))
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = KI
	a6 = *(*int32)(unsafe.Add(a, uint32(c)))
	j = *(*int32)(unsafe.Add(a, uint32(a6)+28))
	sw = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[80])))
	if sw == 16 {
		goto eQ
	}
	if sw < 8 {
		goto eR
	}
	sB = *(*int32)(unsafe.Add(a, uint32(j)+20))
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = sB + 1
	KN = *(*int32)(unsafe.Add(a, uint32(j)+8))
	KO = int32(*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[81]))))
	*(*uint8)(unsafe.Add(a, uint32(sB+KN))) = uint8(KO)
	KP = int32(*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[85]))))
	*(*uint16)(unsafe.Add(a, uint32(j)+uint32(_consts[81]))) = uint16(KP)
	KQ = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[80])))
	sC = KQ - 8
eS:
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[80]))) = sC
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
	KK = int32(*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[81]))))
	*(*uint8)(unsafe.Add(a, uint32(sx+KJ))) = uint8(KK)
	sz = *(*int32)(unsafe.Add(a, uint32(j)+20))
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = sz + sy
	KL = *(*int32)(unsafe.Add(a, uint32(j)+8))
	KM = int32(*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[85]))))
	*(*uint8)(unsafe.Add(a, uint32(sz+KL))) = uint8(KM)
	sA = 0
	*(*uint16)(unsafe.Add(a, uint32(j)+uint32(_consts[81]))) = uint16(sA)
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
	Fn12173(m, c, sG, K1-hQ, 1)
	a = m.M
	d = m.StepsLeft
	K2 = *(*int32)(unsafe.Add(a, uint32(c)+108))
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = K2
	a7 = *(*int32)(unsafe.Add(a, uint32(c)))
	k = *(*int32)(unsafe.Add(a, uint32(a7)+28))
	sH = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[80])))
	if sH == 16 {
		goto eZ
	}
	if sH < 8 {
		goto e0
	}
	sM = *(*int32)(unsafe.Add(a, uint32(k)+20))
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = sM + 1
	K7 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	K8 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[81]))))
	*(*uint8)(unsafe.Add(a, uint32(sM+K7))) = uint8(K8)
	K9 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[85]))))
	*(*uint16)(unsafe.Add(a, uint32(k)+uint32(_consts[81]))) = uint16(K9)
	La = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[80])))
	sN = La - 8
e1:
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[80]))) = sN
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
	K4 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[81]))))
	*(*uint8)(unsafe.Add(a, uint32(sI+K3))) = uint8(K4)
	sK = *(*int32)(unsafe.Add(a, uint32(k)+20))
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = sK + sJ
	K5 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	K6 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[85]))))
	*(*uint8)(unsafe.Add(a, uint32(sK+K5))) = uint8(K6)
	sL = 0
	*(*uint16)(unsafe.Add(a, uint32(k)+uint32(_consts[81]))) = uint16(sL)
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
	Lr = int32(*(*uint8)(unsafe.Add(a, uint32(l)+uint32(_consts[81]))))
	*(*uint8)(unsafe.Add(a, uint32(sU+Lq))) = uint8(Lr)
	sW = *(*int32)(unsafe.Add(a, uint32(l)+20))
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = sW + sV
	Ls = *(*int32)(unsafe.Add(a, uint32(l)+8))
	Lt = int32(*(*uint8)(unsafe.Add(a, uint32(l)+uint32(_consts[85]))))
	*(*uint8)(unsafe.Add(a, uint32(sW+Ls))) = uint8(Lt)
	sX = 0
	*(*uint16)(unsafe.Add(a, uint32(l)+uint32(_consts[81]))) = uint16(sX)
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
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[84]))) = 0
	if ah == 4 {
		goto e8
	}
	MY = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[91])))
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
	Fn12173(m, c, tU, M0-h0, 0)
	a = m.M
	d = m.StepsLeft
	M1 = *(*int32)(unsafe.Add(a, uint32(c)+108))
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = M1
	bb = *(*int32)(unsafe.Add(a, uint32(c)))
	p = *(*int32)(unsafe.Add(a, uint32(bb)+28))
	tV = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[80])))
	if tV == 16 {
		goto fb
	}
	if tV < 8 {
		goto fc
	}
	t0 = *(*int32)(unsafe.Add(a, uint32(p)+20))
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = t0 + 1
	M6 = *(*int32)(unsafe.Add(a, uint32(p)+8))
	M7 = int32(*(*uint8)(unsafe.Add(a, uint32(p)+uint32(_consts[81]))))
	*(*uint8)(unsafe.Add(a, uint32(t0+M6))) = uint8(M7)
	M8 = int32(*(*uint8)(unsafe.Add(a, uint32(p)+uint32(_consts[85]))))
	*(*uint16)(unsafe.Add(a, uint32(p)+uint32(_consts[81]))) = uint16(M8)
	M9 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[80])))
	t1 = M9 - 8
fd:
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[80]))) = t1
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
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[91]))) = hX + cM
	Ma = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[92])))
	tr = 0
	*(*uint8)(unsafe.Add(a, uint32(Ma+hX))) = uint8(tr)
	ts = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[91]))) = ts + cM
	Mb = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[92])))
	*(*uint8)(unsafe.Add(a, uint32(ts+Mb))) = uint8(tr)
	tt = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[91]))) = tt + cM
	Mc = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[92])))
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
	L7 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[91])))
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
	Mm = int32(*(*uint8)(unsafe.Add(a, uint32(n)+uint32(_consts[81]))))
	*(*uint8)(unsafe.Add(a, uint32(tz+Ml))) = uint8(Mm)
	tB = *(*int32)(unsafe.Add(a, uint32(n)+20))
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = tB + tA
	Mn = *(*int32)(unsafe.Add(a, uint32(n)+8))
	Mo = int32(*(*uint8)(unsafe.Add(a, uint32(n)+uint32(_consts[85]))))
	*(*uint8)(unsafe.Add(a, uint32(tB+Mn))) = uint8(Mo)
	tC = 0
	*(*uint16)(unsafe.Add(a, uint32(n)+uint32(_consts[81]))) = uint16(tC)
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
	Fn12173(m, c, tI, MD-hZ, 1)
	a = m.M
	d = m.StepsLeft
	ME = *(*int32)(unsafe.Add(a, uint32(c)+108))
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = ME
	ba = *(*int32)(unsafe.Add(a, uint32(c)))
	o = *(*int32)(unsafe.Add(a, uint32(ba)+28))
	tJ = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[80])))
	if tJ == 16 {
		goto fk
	}
	if tJ < 8 {
		goto fl
	}
	tO = *(*int32)(unsafe.Add(a, uint32(o)+20))
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = tO + 1
	MJ = *(*int32)(unsafe.Add(a, uint32(o)+8))
	MK = int32(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[81]))))
	*(*uint8)(unsafe.Add(a, uint32(tO+MJ))) = uint8(MK)
	ML = int32(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[85]))))
	*(*uint16)(unsafe.Add(a, uint32(o)+uint32(_consts[81]))) = uint16(ML)
	MM = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[80])))
	tP = MM - 8
fm:
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[80]))) = tP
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
	MG = int32(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[81]))))
	*(*uint8)(unsafe.Add(a, uint32(tK+MF))) = uint8(MG)
	tM = *(*int32)(unsafe.Add(a, uint32(o)+20))
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = tM + tL
	MH = *(*int32)(unsafe.Add(a, uint32(o)+8))
	MI = int32(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[85]))))
	*(*uint8)(unsafe.Add(a, uint32(tM+MH))) = uint8(MI)
	tN = 0
	*(*uint16)(unsafe.Add(a, uint32(o)+uint32(_consts[81]))) = uint16(tN)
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
	M3 = int32(*(*uint8)(unsafe.Add(a, uint32(p)+uint32(_consts[81]))))
	*(*uint8)(unsafe.Add(a, uint32(tW+M2))) = uint8(M3)
	tY = *(*int32)(unsafe.Add(a, uint32(p)+20))
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = tY + tX
	M4 = *(*int32)(unsafe.Add(a, uint32(p)+8))
	M5 = int32(*(*uint8)(unsafe.Add(a, uint32(p)+uint32(_consts[85]))))
	*(*uint8)(unsafe.Add(a, uint32(tY+M4))) = uint8(M5)
	tZ = 0
	*(*uint16)(unsafe.Add(a, uint32(p)+uint32(_consts[81]))) = uint16(tZ)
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
	Nn = int32(*(*uint16)(unsafe.Add(a, uint32(c)+uint32(_consts[81]))))
	h2 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[80])))
	h3 = int32(int64(Nn) | int64(int32(2)<<(uint(h2)%32)))
	*(*uint16)(unsafe.Add(a, uint32(c)+uint32(_consts[81]))) = uint16(h3)
	if 14 <= h2 {
		goto ft
	}
	h4 = h3
	eV = h2 + 3
fu:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[80]))) = eV
	if 10 <= eV {
		goto fv
	}
	h5 = h4
	eW = eV + 7
fw:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[80]))) = eW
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
	Nz = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[85]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+uint32(_consts[81]))) = uint16(Nz)
	NA = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[80])))
	uj = NA - 8
fz:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[80]))) = uj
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
	Nq = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[85]))))
	*(*uint8)(unsafe.Add(a, uint32(t7+Np))) = uint8(Nq)
	t8 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[80])))
	t9 = int32(base.Ui32(int32(2)) >> (uint(16-t8) % 32))
	*(*uint16)(unsafe.Add(a, uint32(c)+uint32(_consts[81]))) = uint16(t9)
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
	Nt = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[85]))))
	*(*uint8)(unsafe.Add(a, uint32(uc+Ns))) = uint8(Nt)
	ud = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+uint32(_consts[81]))) = uint16(ud)
	Nu = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[80])))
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
	Nx = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[85]))))
	*(*uint8)(unsafe.Add(a, uint32(ug+Nw))) = uint8(Nx)
	uh = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+uint32(_consts[81]))) = uint16(uh)
	uj = uh
	goto fz
aR:
	NB = int32(*(*uint16)(unsafe.Add(a, uint32(c)+uint32(_consts[81]))))
	uk = int32(int64(NB) | int64(eX<<(uint(eY)%32)))
	*(*uint16)(unsafe.Add(a, uint32(c)+uint32(_consts[81]))) = uint16(uk)
	ul = *(*int32)(unsafe.Add(a, uint32(c)+20))
	um = 1
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ul + um
	NC = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*uint8)(unsafe.Add(a, uint32(ul+NC))) = uint8(uk)
	un = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = un + um
	ND = *(*int32)(unsafe.Add(a, uint32(c)+8))
	NE = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[85]))))
	*(*uint8)(unsafe.Add(a, uint32(un+ND))) = uint8(NE)
	uo = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[80])))
	up = int32(base.Ui32(int32(0)) >> (uint(16-uo) % 32))
	*(*uint16)(unsafe.Add(a, uint32(c)+uint32(_consts[81]))) = uint16(up)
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
	NI = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[85]))))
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
func Fn14064(m *base.Module, l0 int32) {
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
	s = 11241408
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
func Fn15324(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, k, u, O, P, Q, R, S, T, U, V, v, c, W, l, w int32
	var X, x, Y, Z, aa, ab, n, ac, ad, ae, af, ag, y, ah, ai, aj int32
	var ak, al, am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, z, ay int32
	var az, A, B, j, C, o, aA, D, E, aB, F, p, q, aC, e, aD int32
	var aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT int32
	var G, aU, H, f, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6 int32
	var a7, a8, a9, ba, bb, r, bc, s, I, g, bd, be, bf, bg, bh, bi int32
	var bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, J, bu, bv, d, bw int32
	var bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM int32
	var bN, K, bO, bP, L, bQ, h, bR, bS, bT, bU, bV, bW, bX, bY, bZ int32
	var b0, b1, b2, b3, b4, b5, b6, b7, i, b8, b9, ca, cb, cc, cd, ce int32
	var cf, cg, ch, ci, cj, ck, cl, cm, cn, co, N, cp, cq, cr, cs, ct int32
	var cu, cv, cw, cx, cy, cz, cA, cB, cC, cD, cE, cF, cG int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = S, Z, as, au, aO, aQ, a6, a8, bo, bq, bH, bJ, b2, b4, cj, cl
	_, _ = cB, cD
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if t != 0 {
		goto B
	}
C:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+43)))
	switch V {
	case 0:
		goto D
	case 1:
		goto E
	default:
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if z == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn15730(m, l0, z, 1)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
b:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if r == 0 {
		goto h
	}
	bc = int32(*(*int16)(unsafe.Add(a, uint32(l1)+34)))
	if 0 < bc {
		goto F
	}
	d = r
G:
	bw = *(*int32)(unsafe.Add(a, uint32(l0)+364))
	if uint32(bw) <= uint32(d) {
		goto j
	}
	bx = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	if uint32(bx) <= uint32(d) {
		goto H
	}
	bz = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	if uint32(d) < uint32(bz) {
		goto j
	}
	bA = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	*(*int32)(unsafe.Add(a, uint32(d))) = bA
	*(*int32)(unsafe.Add(a, uint32(l0)+344)) = d
d:
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+43)))
	if bN != 0 {
		goto k
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	if K == 0 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn15505(m, l0, K)
	a = m.M
	b = m.StepsLeft
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
k:
	bP = *(*int32)(unsafe.Add(a, uint32(l0)+536))
	if bP != 0 {
		goto h
	}
	L = 0
	*(*uint16)(unsafe.Add(a, uint32(l1)+34)) = uint16(L)
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = L
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+43)))
	if bQ != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = 0
h:
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	if h == 0 {
		goto e
	}
	if l0 == 0 {
		goto l
	}
	bR = *(*int32)(unsafe.Add(a, uint32(l0)+364))
	if uint32(bR) <= uint32(h) {
		goto m
	}
	bS = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	if uint32(bS) <= uint32(h) {
		goto I
	}
	bU = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	if uint32(h) < uint32(bU) {
		goto m
	}
	bV = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	*(*int32)(unsafe.Add(a, uint32(h))) = bV
	*(*int32)(unsafe.Add(a, uint32(l0)+344)) = h
e:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if i == 0 {
		goto f
	}
	if l0 == 0 {
		goto n
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(l0)+364))
	if uint32(b8) <= uint32(i) {
		goto o
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	if uint32(b9) <= uint32(i) {
		goto J
	}
	cb = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	if uint32(i) < uint32(cb) {
		goto o
	}
	cc = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	*(*int32)(unsafe.Add(a, uint32(i))) = cc
	*(*int32)(unsafe.Add(a, uint32(l0)+344)) = i
f:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if N != 0 {
		goto K
	}
L:
	if l0 == 0 {
		goto p
	}
	cq = *(*int32)(unsafe.Add(a, uint32(l0)+364))
	if uint32(cq) <= uint32(l1) {
		goto q
	}
	cr = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	if uint32(cr) <= uint32(l1) {
		goto M
	}
	ct = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	if uint32(l1) < uint32(ct) {
		goto q
	}
	cu = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	*(*int32)(unsafe.Add(a, uint32(l1))) = cu
	*(*int32)(unsafe.Add(a, uint32(l0)+344)) = l1
	m.StepsLeft = b
	return
B:
	k = t
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = *(*int32)(unsafe.Add(a, uint32(k)+20))
	O = *(*int32)(unsafe.Add(a, uint32(l0)+536))
	if O != 0 {
		goto r
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+43)))
	if P == 1 {
		goto r
	}
	Q = *(*int32)(unsafe.Add(a, uint32(k)+24))
	R = *(*int32)(unsafe.Add(a, uint32(k)))
	m.StepsLeft = b - 1
	S = Fn15532(m, Q+24, R, 0)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
r:
	m.StepsLeft = b - 1
	Fn15670(m, l0, k)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if u != 0 {
		k = u
		goto N
	}
	goto C
a:
	m.StepsLeft = b
	return
E:
	az = *(*int32)(unsafe.Add(a, uint32(l0)+536))
	if az != 0 {
		goto s
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	B = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = B
	if A == B {
		goto s
	}
	j = A
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	C = *(*int32)(unsafe.Add(a, uint32(j)+24))
	o = *(*int32)(unsafe.Add(a, uint32(j)))
	if o == 0 {
		goto P
	}
	aA = *(*int32)(unsafe.Add(a, uint32(o)+420))
	*(*int32)(unsafe.Add(a, uint32(o)+420)) = j
	D = aA
Q:
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = D
	if C != 0 {
		j = C
		goto O
	}
s:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if E == 0 {
		goto b
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if 0 < aB {
		goto R
	}
	f = E
S:
	if l0 == 0 {
		goto t
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+364))
	if uint32(aV) <= uint32(f) {
		goto u
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	if uint32(aW) <= uint32(f) {
		goto T
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	if uint32(f) < uint32(aY) {
		goto u
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	*(*int32)(unsafe.Add(a, uint32(f))) = aZ
	*(*int32)(unsafe.Add(a, uint32(l0)+344)) = f
	goto b
D:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if v == 0 {
		goto b
	}
	c = v
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)+536))
	if W != 0 {
		goto v
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+12))
	w = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if w != 0 {
		goto V
	}
	X = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	if l != 0 {
		goto W
	}
	x = c
X:
	Y = *(*int32)(unsafe.Add(a, uint32(x)+8))
	m.StepsLeft = b - 1
	Z = Fn15532(m, X+56, Y, l)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)+12))
	n = ab
Y:
	if n == 0 {
		goto v
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = ac
v:
	ad = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.StepsLeft = b - 1
	Fn15699(m, l0, ad)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)+32))
	m.StepsLeft = b - 1
	Fn15699(m, l0, af)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+364))
	if uint32(ah) <= uint32(c) {
		goto w
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	if uint32(ai) <= uint32(c) {
		goto Z
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	if uint32(c) < uint32(ak) {
		goto w
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	*(*int32)(unsafe.Add(a, uint32(c))) = al
	*(*int32)(unsafe.Add(a, uint32(l0)+344)) = c
i:
	if y != 0 {
		c = y
		goto U
	}
	goto b
V:
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = l
	n = l
	goto Y
W:
	x = l
	goto X
w:
	am = *(*int32)(unsafe.Add(a, uint32(l0)+536))
	if am != 0 {
		goto aa
	}
	ao = *(*int32)(unsafe.Add(a, _consts[96]))
	if ao != 0 {
		goto ab
	}
ac:
	aw = *(*int32)(unsafe.Add(a, _consts[97]))
	m.StepsLeft = b - 1
	m.T0[aw].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto i
Z:
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	*(*int32)(unsafe.Add(a, uint32(c))) = aj
	*(*int32)(unsafe.Add(a, uint32(l0)+352)) = c
	goto i
aa:
	m.StepsLeft = b - 1
	Fn15327(m, l0, c)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto i
ab:
	ap = *(*int32)(unsafe.Add(a, _consts[98]))
	m.StepsLeft = b - 1
	aq = m.T0[ap].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	as = 13453036
	at = *(*int32)(unsafe.Add(a, _consts[99]))
	*(*int32)(unsafe.Add(a, _consts[99])) = at - aq
	au = 13453072
	av = *(*int32)(unsafe.Add(a, _consts[100]))
	*(*int32)(unsafe.Add(a, _consts[100])) = av - 1
	goto ac
P:
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = j
	D = 0
	goto Q
R:
	F = 0
	p = F
	q = F
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if p == 1 {
		goto c
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	e = *(*int32)(unsafe.Add(a, uint32(aC+q)))
	if e == 0 {
		goto c
	}
	if l0 == 0 {
		goto x
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+364))
	if uint32(aD) <= uint32(e) {
		goto y
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	if uint32(aE) <= uint32(e) {
		goto ae
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	if uint32(e) < uint32(aG) {
		goto y
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	*(*int32)(unsafe.Add(a, uint32(e))) = aH
	*(*int32)(unsafe.Add(a, uint32(l0)+344)) = e
c:
	G = p + 1
	aU = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if G < aU {
		p = G
		q = q + 4
		goto ad
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if H == 0 {
		goto b
	}
	f = H
	goto S
x:
	aK = *(*int32)(unsafe.Add(a, _consts[96]))
	if aK != 0 {
		goto af
	}
ag:
	aS = *(*int32)(unsafe.Add(a, _consts[97]))
	m.StepsLeft = b - 1
	m.T0[aS].(func(*base.Module, int32))(m, e)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	goto c
y:
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+536))
	if aI == 0 {
		goto x
	}
	m.StepsLeft = b - 1
	Fn15327(m, l0, e)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto c
ae:
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	*(*int32)(unsafe.Add(a, uint32(e))) = aF
	*(*int32)(unsafe.Add(a, uint32(l0)+352)) = e
	goto c
af:
	aL = *(*int32)(unsafe.Add(a, _consts[98]))
	m.StepsLeft = b - 1
	aM = m.T0[aL].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	aO = 13453036
	aP = *(*int32)(unsafe.Add(a, _consts[99]))
	*(*int32)(unsafe.Add(a, _consts[99])) = aP - aM
	aQ = 13453072
	aR = *(*int32)(unsafe.Add(a, _consts[100]))
	*(*int32)(unsafe.Add(a, _consts[100])) = aR - 1
	goto ag
t:
	a2 = *(*int32)(unsafe.Add(a, _consts[96]))
	if a2 != 0 {
		goto ah
	}
ai:
	ba = *(*int32)(unsafe.Add(a, _consts[97]))
	m.StepsLeft = b - 1
	m.T0[ba].(func(*base.Module, int32))(m, f)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	goto b
u:
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+536))
	if a0 == 0 {
		goto t
	}
	m.StepsLeft = b - 1
	Fn15327(m, l0, f)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	goto b
T:
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	*(*int32)(unsafe.Add(a, uint32(f))) = aX
	*(*int32)(unsafe.Add(a, uint32(l0)+352)) = f
	goto b
ah:
	a3 = *(*int32)(unsafe.Add(a, _consts[98]))
	m.StepsLeft = b - 1
	a4 = m.T0[a3].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	a6 = 13453036
	a7 = *(*int32)(unsafe.Add(a, _consts[99]))
	*(*int32)(unsafe.Add(a, _consts[99])) = a7 - a4
	a8 = 13453072
	a9 = *(*int32)(unsafe.Add(a, _consts[100]))
	*(*int32)(unsafe.Add(a, _consts[100])) = a9 - 1
	goto ai
F:
	s = r
	I = 0
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = *(*int32)(unsafe.Add(a, uint32(s)))
	if g == 0 {
		goto g
	}
	if l0 == 0 {
		goto z
	}
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+364))
	if uint32(bd) <= uint32(g) {
		goto A
	}
	be = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	if uint32(be) <= uint32(g) {
		goto ak
	}
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	if uint32(g) < uint32(bg) {
		goto A
	}
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	*(*int32)(unsafe.Add(a, uint32(g))) = bh
	*(*int32)(unsafe.Add(a, uint32(l0)+344)) = g
g:
	J = I + 1
	bu = int32(*(*int16)(unsafe.Add(a, uint32(l1)+34)))
	if J < bu {
		s = s + 12
		I = J
		goto aj
	}
	bv = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = bv
	goto G
z:
	bk = *(*int32)(unsafe.Add(a, _consts[96]))
	if bk != 0 {
		goto al
	}
am:
	bs = *(*int32)(unsafe.Add(a, _consts[97]))
	m.StepsLeft = b - 1
	m.T0[bs].(func(*base.Module, int32))(m, g)
	a = m.M
	b = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	goto g
A:
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+536))
	if bi == 0 {
		goto z
	}
	m.StepsLeft = b - 1
	Fn15327(m, l0, g)
	a = m.M
	b = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	goto g
ak:
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	*(*int32)(unsafe.Add(a, uint32(g))) = bf
	*(*int32)(unsafe.Add(a, uint32(l0)+352)) = g
	goto g
al:
	bl = *(*int32)(unsafe.Add(a, _consts[98]))
	m.StepsLeft = b - 1
	bm = m.T0[bl].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	b = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	bo = 13453036
	bp = *(*int32)(unsafe.Add(a, _consts[99]))
	*(*int32)(unsafe.Add(a, _consts[99])) = bp - bm
	bq = 13453072
	br = *(*int32)(unsafe.Add(a, _consts[100]))
	*(*int32)(unsafe.Add(a, _consts[100])) = br - 1
	goto am
j:
	bB = *(*int32)(unsafe.Add(a, uint32(l0)+536))
	if bB != 0 {
		goto an
	}
	if d == 0 {
		goto d
	}
	bD = *(*int32)(unsafe.Add(a, _consts[96]))
	if bD != 0 {
		goto ao
	}
ap:
	bL = *(*int32)(unsafe.Add(a, _consts[97]))
	m.StepsLeft = b - 1
	m.T0[bL].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	goto d
H:
	by = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	*(*int32)(unsafe.Add(a, uint32(d))) = by
	*(*int32)(unsafe.Add(a, uint32(l0)+352)) = d
	goto d
an:
	m.StepsLeft = b - 1
	Fn15327(m, l0, d)
	a = m.M
	b = m.StepsLeft
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	goto d
ao:
	bE = *(*int32)(unsafe.Add(a, _consts[98]))
	m.StepsLeft = b - 1
	bF = m.T0[bE].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	bH = 13453036
	bI = *(*int32)(unsafe.Add(a, _consts[99]))
	*(*int32)(unsafe.Add(a, _consts[99])) = bI - bF
	bJ = 13453072
	bK = *(*int32)(unsafe.Add(a, _consts[100]))
	*(*int32)(unsafe.Add(a, _consts[100])) = bK - 1
	goto ap
l:
	bY = *(*int32)(unsafe.Add(a, _consts[96]))
	if bY != 0 {
		goto aq
	}
ar:
	b6 = *(*int32)(unsafe.Add(a, _consts[97]))
	m.StepsLeft = b - 1
	m.T0[b6].(func(*base.Module, int32))(m, h)
	a = m.M
	b = m.StepsLeft
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	goto e
m:
	bW = *(*int32)(unsafe.Add(a, uint32(l0)+536))
	if bW == 0 {
		goto l
	}
	m.StepsLeft = b - 1
	Fn15327(m, l0, h)
	a = m.M
	b = m.StepsLeft
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	goto e
I:
	bT = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	*(*int32)(unsafe.Add(a, uint32(h))) = bT
	*(*int32)(unsafe.Add(a, uint32(l0)+352)) = h
	goto e
aq:
	bZ = *(*int32)(unsafe.Add(a, _consts[98]))
	m.StepsLeft = b - 1
	b0 = m.T0[bZ].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	b = m.StepsLeft
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	b2 = 13453036
	b3 = *(*int32)(unsafe.Add(a, _consts[99]))
	*(*int32)(unsafe.Add(a, _consts[99])) = b3 - b0
	b4 = 13453072
	b5 = *(*int32)(unsafe.Add(a, _consts[100]))
	*(*int32)(unsafe.Add(a, _consts[100])) = b5 - 1
	goto ar
n:
	cf = *(*int32)(unsafe.Add(a, _consts[96]))
	if cf != 0 {
		goto as
	}
at:
	cn = *(*int32)(unsafe.Add(a, _consts[97]))
	m.StepsLeft = b - 1
	m.T0[cn].(func(*base.Module, int32))(m, i)
	a = m.M
	b = m.StepsLeft
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	goto f
o:
	cd = *(*int32)(unsafe.Add(a, uint32(l0)+536))
	if cd == 0 {
		goto n
	}
	m.StepsLeft = b - 1
	Fn15327(m, l0, i)
	a = m.M
	b = m.StepsLeft
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	goto f
J:
	ca = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	*(*int32)(unsafe.Add(a, uint32(i))) = ca
	*(*int32)(unsafe.Add(a, uint32(l0)+352)) = i
	goto f
as:
	cg = *(*int32)(unsafe.Add(a, _consts[98]))
	m.StepsLeft = b - 1
	ch = m.T0[cg].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	b = m.StepsLeft
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	cj = 13453036
	ck = *(*int32)(unsafe.Add(a, _consts[99]))
	*(*int32)(unsafe.Add(a, _consts[99])) = ck - ch
	cl = 13453072
	cm = *(*int32)(unsafe.Add(a, _consts[100]))
	*(*int32)(unsafe.Add(a, _consts[100])) = cm - 1
	goto at
K:
	m.StepsLeft = b - 1
	Fn15505(m, l0, N)
	a = m.M
	b = m.StepsLeft
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	goto L
p:
	cx = *(*int32)(unsafe.Add(a, _consts[96]))
	if cx != 0 {
		goto au
	}
av:
	cF = *(*int32)(unsafe.Add(a, _consts[97]))
	m.StepsLeft = b - 1
	m.T0[cF].(func(*base.Module, int32))(m, l1)
	a = m.M
	b = m.StepsLeft
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	m.StepsLeft = b
	return
q:
	cv = *(*int32)(unsafe.Add(a, uint32(l0)+536))
	if cv == 0 {
		goto p
	}
	m.StepsLeft = b - 1
	Fn15327(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	m.StepsLeft = b
	return
M:
	cs = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	*(*int32)(unsafe.Add(a, uint32(l1))) = cs
	*(*int32)(unsafe.Add(a, uint32(l0)+352)) = l1
	m.StepsLeft = b
	return
au:
	cy = *(*int32)(unsafe.Add(a, _consts[98]))
	m.StepsLeft = b - 1
	cz = m.T0[cy].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	b = m.StepsLeft
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	cB = 13453036
	cC = *(*int32)(unsafe.Add(a, _consts[99]))
	*(*int32)(unsafe.Add(a, _consts[99])) = cC - cz
	cD = 13453072
	cE = *(*int32)(unsafe.Add(a, _consts[100]))
	*(*int32)(unsafe.Add(a, _consts[100])) = cE - 1
	goto av
}
func Fn15328(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, c, g, h, j, o, f, p, q, r, k, s, t, e, u, v int32
	var w, l, x, y, z, A, B, C, D, E, F, G, H, I, J, K int32
	var L, N, O, n, P, d, Q, R, S, T, U, V, W, X, Y, Z int32
	var aa, ab, ac, ad, ae, af, ag, ah int32
	_, _, _, _ = I, K, ac, ae
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if i&8454144 != 0 {
		d = l1
		goto b
	}
	c = l1
	g = i
	h = l1 + 4
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if j != 0 {
		goto h
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if g&4096 != 0 {
		goto i
	}
	if f != 0 {
		goto j
	}
	k = g
k:
	if k&16777216 == 0 {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+44))
	m.StepsLeft = b - 1
	Fn15731(m, l0, s)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
c:
	e = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if e == 0 {
		goto l
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if u == 178 {
		goto m
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(h)+3)))
	if v&8 != 0 {
		goto e
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(e)+7)))
	if w&8 != 0 {
		goto e
	}
	l = e + 4
	x = *(*int32)(unsafe.Add(a, uint32(l0)+364))
	if uint32(x) <= uint32(c) {
		goto f
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	if uint32(y) <= uint32(c) {
		goto n
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	if uint32(c) < uint32(A) {
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	*(*int32)(unsafe.Add(a, uint32(l0)+344)) = c
d:
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	if n&8454144 == 0 {
		c = e
		g = n
		h = l
		goto g
	}
	d = e
b:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(d)+7)))
	if Q&8 == 0 {
		goto o
	}
p:
	m.StepsLeft = b
	return
q:
	m.StepsLeft = b - 1
	Fn15328(m, l0, e)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	d = c
	goto b
h:
	m.StepsLeft = b - 1
	Fn15328(m, l0, j)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		goto c
	}
a:
	m.StepsLeft = b
	return
i:
	if f == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn15730(m, l0, f, 1)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto c
j:
	m.StepsLeft = b - 1
	Fn15505(m, l0, f)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	k = r
	goto k
l:
	d = c
	goto b
m:
	d = c
	goto b
e:
	goto q
f:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+536))
	if C != 0 {
		goto r
	}
	E = *(*int32)(unsafe.Add(a, _consts[96]))
	if E != 0 {
		goto s
	}
t:
	N = *(*int32)(unsafe.Add(a, _consts[97]))
	m.StepsLeft = b - 1
	m.T0[N].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto d
n:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	*(*int32)(unsafe.Add(a, uint32(c))) = z
	*(*int32)(unsafe.Add(a, uint32(l0)+352)) = c
	goto d
r:
	m.StepsLeft = b - 1
	Fn15327(m, l0, c)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto d
s:
	F = *(*int32)(unsafe.Add(a, _consts[98]))
	m.StepsLeft = b - 1
	G = m.T0[F].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = 13453036
	J = *(*int32)(unsafe.Add(a, _consts[99]))
	*(*int32)(unsafe.Add(a, _consts[99])) = J - G
	K = 13453072
	L = *(*int32)(unsafe.Add(a, _consts[100]))
	*(*int32)(unsafe.Add(a, _consts[100])) = L - 1
	goto t
o:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+364))
	if uint32(R) <= uint32(d) {
		goto u
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	if uint32(S) <= uint32(d) {
		goto v
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	if !(uint32(d) < uint32(U)) {
		V = *(*int32)(unsafe.Add(a, uint32(l0)+344))
		*(*int32)(unsafe.Add(a, uint32(d))) = V
		*(*int32)(unsafe.Add(a, uint32(l0)+344)) = d
		m.StepsLeft = b
		return
	}
u:
	W = *(*int32)(unsafe.Add(a, uint32(l0)+536))
	if W != 0 {
		goto w
	}
	Y = *(*int32)(unsafe.Add(a, _consts[96]))
	if Y != 0 {
		goto x
	}
y:
	ag = *(*int32)(unsafe.Add(a, _consts[97]))
	m.StepsLeft = b - 1
	m.T0[ag].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto p
v:
	T = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	*(*int32)(unsafe.Add(a, uint32(d))) = T
	*(*int32)(unsafe.Add(a, uint32(l0)+352)) = d
	m.StepsLeft = b
	return
w:
	m.StepsLeft = b - 1
	Fn15327(m, l0, d)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	m.StepsLeft = b
	return
x:
	Z = *(*int32)(unsafe.Add(a, _consts[98]))
	m.StepsLeft = b - 1
	aa = m.T0[Z].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = 13453036
	ad = *(*int32)(unsafe.Add(a, _consts[99]))
	*(*int32)(unsafe.Add(a, _consts[99])) = ad - aa
	ae = 13453072
	af = *(*int32)(unsafe.Add(a, _consts[100]))
	*(*int32)(unsafe.Add(a, _consts[100])) = af - 1
	goto y
}
func Fn15441(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, cy, aT, X, aU, cz, cA, aV, aW, cB, H, Y, aX, aY, aZ, cC int32
	var a0, cD, a1, Z, a2, cE, cF, cG, a3, g, cH, a4, a5, a6, aa, a7 int32
	var a8, a9, cI, cJ, cK, ab, ba, cL, bb, cM, cN, cO, cP, cQ, n, cR int32
	var cS, cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6, c7 int32
	var bc, c8, c9, da, db, I, bd, y, ac, ad, dc, dd, be, J, K, bf int32
	var ae, de, df, af, dg, dh, bg, bh, ag, ah, di, dj, bi, ai, aj, bj int32
	var bk, bl, bm, dk, dl, ak, dm, dn, al, do, dp, z, s, t, dq, dr int32
	var ds, dt, du, bn, dv, bo, dw, dx, dy, dz, d, am, an, bp, bq, dA int32
	var ao, dB, L, dC, br, dD, dE, dF, N, ap, O, A, q, dG, bs, dH int32
	var bt, P, dI, bu, dJ, o, dK, dL, dM, dN, u, bv, aq, bw, dO, bx int32
	var dP, dQ, ar, dR, dS, dT, dU, dV, dW, by, dX, dY, dZ, bz, d0, d1 int32
	var d2, B, bA, d3, bB, as, d4, at, bC, bD, d5, au, d6, av, d7, d8 int32
	var d9, Q, aw, bE, bF, ea, ax, eb, ay, ec, ed, ee, R, ef, h, eg int32
	var bG, bH, az, eh, bI, bJ, bK, e, ei, bL, ej, bM, k, ek, el, bN int32
	var em, aA, en, eo, ep, eq, bO, er, es, et, aB, eu, ev, bP, bQ, ew int32
	var bR, ex, ey, ez, bS, eA, eB, eC, aC, eD, eE, r, aD, aE, v, eF int32
	var eG, bT, eH, eI, eJ, eK, eL, eM, eN, eO, eP, eQ, eR, S, i, bU int32
	var T, aF, bV, eS, aG, eT, eU, eV, U, eW, eX, eY, C, eZ, e0, e1 int32
	var D, bW, e2, e3, e4, e5, E, e6, e7, e8, e9, fa, fb, fc, fd, fe int32
	var ff, fg, fh, fi, fj, fk, fl, fm, bX, fn, fo, fp, fq, fr, fs, ft int32
	var fu, fv, fw, fx, fy, fz, bY, fA, fB, fC, fD, fE, fF, fG, fH, fI int32
	var fJ, fK, fL, fM, fN, fO, fP, fQ, fR, fS, fT, fU, bZ, fV, fW, b0 int32
	var fX, fY, fZ, aH, b1, b2, f0, f1, b3, f2, f3, aI, f4, f5, f6, b4 int32
	var f7, b5, f8, f9, b6, ga, b7, b8, aJ, b9, gb, ca, gc, gd, ge, aK int32
	var cb, cc, gf, gg, aL, aM, V, aN, aO, f, cd, gh, ce, cf, cg, gi int32
	var gj, ch, F, gk, gl, gm, gn, ci, gp, cj, gq, gr, w, gs, gt, gu int32
	var ck, gv, cl, cm, l, gw, gx, gy, gz, gA, gB, gC, gD, gE, gF, gG int32
	var gH, gI, gJ, gK, gL, gM, gN, gO, gP, gQ, aP, cn, gR, gS, gT, gU int32
	var co, G, aQ, cp, p, j, gV, cq, cr, gW, gX, cs, gY, gZ, g0, g1 int32
	var ct, g2, cu, g3, cv, aR int32
	var g4, g5, g6, cw, x, W, cx, g7, g8, aS, g9 int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = cz, c2, c4, do, dw, ex, eA, eM, eO, fh, fj, fo, fu, fw, fA, fN
	_, _, _, _, _ = fP, fX, gc, gH, gJ
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(c)+83)))
	if cy != 0 {
		goto R
	}
S:
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+208))
	if aT != 0 {
		goto T
	}
U:
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if 0 < aW {
		goto V
	}
W:
	cE = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	cF = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	m.StepsLeft = b - 1
	Fn15330(m, cE, cF)
	a = m.M
	b = m.StepsLeft
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+212))
	if a3 != 0 {
		goto X
	}
Y:
	c8 = *(*int32)(unsafe.Add(a, uint32(l0)+232))
	if c8 != 0 {
		goto Z
	}
aa:
	db = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+153)))
	if db&32 == 0 {
		p = l0
		j = c
		goto f
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	if I == 0 {
		goto c
	}
	bd = *(*int32)(unsafe.Add(a, uint32(l0)))
	y = *(*int32)(unsafe.Add(a, uint32(bd)+20))
	if y <= 0 {
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(bd)+16))
	if I&1 == 0 {
		goto s
	}
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	if ad == 0 {
		goto s
	}
	dc = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	dd = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(dc)+4)) = dd
s:
	if uint32(y) < 3 {
		goto c
	}
	be = 2
	if y != 3 {
		goto ab
	}
	ag = be
ac:
	if int32(uint32(I)>>(uint(ag)%32))&1 == 0 {
		goto c
	}
	ah = *(*int32)(unsafe.Add(a, uint32(ac+ag<<4)+4))
	if ah == 0 {
		goto c
	}
	di = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	dj = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(di)+4)) = dj
c:
	bi = 0
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if ai == bi {
		al = bi
		goto t
	}
	aj = ai & 255
	bj = 0
	if base.B2i32(18 < uint32(aj))|base.B2i32(int32(1)<<(uint(aj)%32)&272000 == bj) == bj {
		goto ad
	}
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+148)))
	if dn != 3 {
		goto ae
	}
	al = 0
t:
	g4 = *(*int64)(unsafe.Add(a, uint32(l0)+64))
	if base.B2i32(g4 == 0) == 0 {
		goto af
	}
ag:
	z = al
	s = 1
	t = 0
g:
	dq = *(*int32)(unsafe.Add(a, uint32(c)+392))
	if 0 < dq {
		goto ah
	}
ai:
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(c)+81)))
	if ds == 0 {
		goto j
	}
	dt = *(*int32)(unsafe.Add(a, uint32(c)+216))
	du = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+153)))
	if dt != base.B2i32(du&16 == 0) {
		goto j
	}
	bn = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if bn != 0 {
		goto aj
	}
ak:
	bo = *(*int32)(unsafe.Add(a, uint32(l0)))
	g5 = *(*int64)(unsafe.Add(a, uint32(bo)+520))
	g6 = *(*int64)(unsafe.Add(a, uint32(bo)+528))
	if g5 != 0-g6 {
		goto al
	}
	cw = *(*int64)(unsafe.Add(a, uint32(c)+32))
	if base.B2i32(cw&8589934592 == 0) == 0 {
		goto am
	}
	dz = m.G0
	d = dz - 112
	m.G0 = d
	am = *(*int32)(unsafe.Add(a, uint32(c)+416))
	*(*int32)(unsafe.Add(a, uint32(c)+416)) = 0
	an = am
	bp = -1
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bq = bp + 1
	dA = *(*int32)(unsafe.Add(a, uint32(c)+392))
	if dA <= bq {
		goto ao
	}
	ao = 0
	dB = *(*int32)(unsafe.Add(a, uint32(an)))
	L = *(*int32)(unsafe.Add(a, uint32(dB)+8))
	if L == ao {
		N = ao
		goto u
	}
	dC = *(*int32)(unsafe.Add(a, uint32(L)))
	br = *(*int32)(unsafe.Add(a, uint32(dC)+60))
	if br == 0 {
		N = ao
		goto u
	}
	m.StepsLeft = b - 1
	dD = m.T0[br].(func(*base.Module, int32) int32)(m, L)
	a = m.M
	b = m.StepsLeft
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn15640(m, l0, L)
	a = m.M
	b = m.StepsLeft
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	N = dD
u:
	if N == 0 {
		an = an + 4
		bp = bq
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(c)+416)) = am
	f = N
b:
	m.G0 = d + 112
	switch f {
	case 0:
		goto ap
	default:
	case 5:
		goto aq
	}
	if base.B2i32(f == 3082)|base.B2i32(f&251 != 10) != 0 {
		F = f
		goto h
	}
	ce = *(*int32)(unsafe.Add(a, uint32(c)))
	cf = *(*int32)(unsafe.Add(a, uint32(ce)+68))
	if cf != 0 {
		goto ar
	}
	ch = 0
as:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = ch
	F = f
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = F
	m.StepsLeft = b - 1
	Fn15435(m, c, 0)
	a = m.M
	b = m.StepsLeft
	gk = m.ExcPending
	if gk != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = 0
k:
	ci = 0
	*(*int32)(unsafe.Add(a, uint32(c)+516)) = ci
	if s == ci {
		w = t
		goto d
	}
	gp = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+153)))
	if gp&4 != 0 {
		aP = l0
		cn = c
		goto v
	}
	p = l0
	j = c
f:
	gV = *(*int32)(unsafe.Add(a, uint32(j)+208))
	cq = gV - 1
	*(*int32)(unsafe.Add(a, uint32(j)+208)) = cq
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(p)+153)))
	if cr&16 != 0 {
		goto at
	}
	gW = *(*int32)(unsafe.Add(a, uint32(j)+216))
	*(*int32)(unsafe.Add(a, uint32(j)+216)) = gW - 1
	gX = int32(*(*uint8)(unsafe.Add(a, uint32(p)+153)))
	cs = gX
au:
	if cs&32 != 0 {
		goto av
	}
aw:
	gZ = 3
	*(*uint8)(unsafe.Add(a, uint32(p)+151)) = uint8(gZ)
	g0 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+83)))
	if g0 != 0 {
		goto ax
	}
ay:
	g1 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+95)))
	ct = 0
	if base.B2i32(g1 == ct)|cq == ct {
		goto az
	}
aA:
	cu = 5
	g3 = *(*int32)(unsafe.Add(a, uint32(p)+36))
	if g3 == cu {
		goto aB
	}
	cv = 0
aC:
	aR = cv
w:
	m.StepsLeft = b
	return aR
R:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 7
	goto S
T:
	X = aT
aD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aU = *(*int32)(unsafe.Add(a, uint32(X)+4))
	if aU != 0 {
		X = aU
		goto aD
	}
	m.StepsLeft = b - 1
	cz = Fn15635(m, X)
	a = m.M
	b = m.StepsLeft
	cA = m.ExcPending
	if cA == 0 {
		aV = 0
		*(*int32)(unsafe.Add(a, uint32(l0)+216)) = aV
		*(*int32)(unsafe.Add(a, uint32(l0)+208)) = aV
		goto U
	}
a:
	m.StepsLeft = b
	return 0
V:
	cB = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	H = 0
	Y = cB
	aX = aW
	aY = 0
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(H+Y)))
	if aZ != 0 {
		goto aF
	}
	a1 = Y
	Z = aX
aG:
	a2 = aY + 1
	if a2 < Z {
		H = H + 4
		Y = a1
		aX = Z
		aY = a2
		goto aE
	}
	goto W
aF:
	m.StepsLeft = b - 1
	Fn15636(m, l0, aZ)
	a = m.M
	b = m.StepsLeft
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	*(*int32)(unsafe.Add(a, uint32(a0+H))) = 0
	cD = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	a1 = a0
	Z = cD
	goto aG
X:
	g = a3
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cH = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+212)) = cH
	a4 = *(*int32)(unsafe.Add(a, uint32(g)+60))
	a5 = g + 88
	a6 = *(*int32)(unsafe.Add(a, uint32(g)+64))
	if 0 < a6 {
		goto aI
	}
	bb = a4
aJ:
	m.StepsLeft = b - 1
	Fn15330(m, a5, bb)
	a = m.M
	b = m.StepsLeft
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	cN = *(*int32)(unsafe.Add(a, uint32(g)))
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	m.StepsLeft = b - 1
	Fn15637(m, cO, g+40, -1, 0)
	a = m.M
	b = m.StepsLeft
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(g)))
	n = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if n == 0 {
		goto x
	}
	cR = *(*int32)(unsafe.Add(a, uint32(n)+364))
	if uint32(cR) <= uint32(g) {
		goto y
	}
	cS = *(*int32)(unsafe.Add(a, uint32(n)+356))
	if uint32(cS) <= uint32(g) {
		goto aK
	}
	cU = *(*int32)(unsafe.Add(a, uint32(n)+360))
	if uint32(g) < uint32(cU) {
		goto y
	}
	cV = *(*int32)(unsafe.Add(a, uint32(n)+344))
	*(*int32)(unsafe.Add(a, uint32(g))) = cV
	*(*int32)(unsafe.Add(a, uint32(n)+344)) = g
l:
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+212))
	if bc != 0 {
		g = bc
		goto aH
	}
	goto Y
aI:
	aa = a5 + a4*40
	a7 = a6
	a8 = 0
aL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if a9 != 0 {
		goto aM
	}
	ab = a7
aN:
	ba = a8 + 1
	if ba < ab {
		aa = aa + 4
		a7 = ab
		a8 = ba
		goto aL
	}
	cL = *(*int32)(unsafe.Add(a, uint32(g)+60))
	bb = cL
	goto aJ
aM:
	cI = *(*int32)(unsafe.Add(a, uint32(g)))
	m.StepsLeft = b - 1
	Fn15636(m, cI, a9)
	a = m.M
	b = m.StepsLeft
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	cK = *(*int32)(unsafe.Add(a, uint32(g)+64))
	ab = cK
	goto aN
x:
	cY = *(*int32)(unsafe.Add(a, _consts[96]))
	if cY != 0 {
		goto aO
	}
aP:
	c6 = *(*int32)(unsafe.Add(a, _consts[97]))
	m.StepsLeft = b - 1
	m.T0[c6].(func(*base.Module, int32))(m, g)
	a = m.M
	b = m.StepsLeft
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	goto l
y:
	cW = *(*int32)(unsafe.Add(a, uint32(n)+536))
	if cW == 0 {
		goto x
	}
	m.StepsLeft = b - 1
	Fn15327(m, n, g)
	a = m.M
	b = m.StepsLeft
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	goto l
aK:
	cT = *(*int32)(unsafe.Add(a, uint32(n)+352))
	*(*int32)(unsafe.Add(a, uint32(g))) = cT
	*(*int32)(unsafe.Add(a, uint32(n)+352)) = g
	goto l
aO:
	cZ = *(*int32)(unsafe.Add(a, _consts[98]))
	m.StepsLeft = b - 1
	c0 = m.T0[cZ].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	b = m.StepsLeft
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	c2 = 13453036
	c3 = *(*int32)(unsafe.Add(a, _consts[99]))
	*(*int32)(unsafe.Add(a, _consts[99])) = c3 - c0
	c4 = 13453072
	c5 = *(*int32)(unsafe.Add(a, _consts[100]))
	*(*int32)(unsafe.Add(a, _consts[100])) = c5 - 1
	goto aP
Z:
	c9 = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn15637(m, c9, l0+232, -1, 0)
	a = m.M
	b = m.StepsLeft
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	goto aa
ab:
	J = ac + 52
	K = be
aQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bf = int32(uint32(I) >> (uint(K) % 32))
	if bf&1 == 0 {
		goto z
	}
	ae = *(*int32)(unsafe.Add(a, uint32(J-16)))
	if ae == 0 {
		goto z
	}
	de = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	df = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(de)+4)) = df
z:
	if bf&2 == 0 {
		goto A
	}
	af = *(*int32)(unsafe.Add(a, uint32(J)))
	if af == 0 {
		goto A
	}
	dg = *(*int32)(unsafe.Add(a, uint32(af)+4))
	dh = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(dg)+4)) = dh
A:
	bg = 2
	bh = K + bg
	if K-bg != y&2147483646-4 {
		J = J + 32
		K = bh
		goto aQ
	}
	if y&1 == 0 {
		goto c
	}
	ag = bh
	goto ac
ae:
	z = 0
	s = 1
	t = 0
	goto g
ad:
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+153)))
	if bk&16 != 0 {
		goto aR
	}
	bm = ai & 255
	if base.B2i32(18 < uint32(bm))|base.B2i32(int32(1)<<(uint(bm)%32)&270464 == 0) != 0 {
		goto B
	}
aS:
	if bk&8 != 0 {
		z = 1
		s = 0
		t = 2
		goto g
	}
B:
	m.StepsLeft = b - 1
	Fn15435(m, c, 516)
	a = m.M
	b = m.StepsLeft
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn15436(m, c)
	a = m.M
	b = m.StepsLeft
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = 0
	ak = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+81)) = uint8(ak)
	dm = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if dm == 0 {
		al = ak
		goto t
	}
	z = 1
	s = ak
	t = 0
	goto g
aR:
	bl = 1
	switch aj - 7 {
	case 0, 6:
		goto aS
	default:
		goto B
	case 2, 11:
		z = bl
		s = bl
		t = 0
		goto g
	}
af:
	m.StepsLeft = b - 1
	do = Fn15638(m, l0)
	a = m.M
	b = m.StepsLeft
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	goto ag
C:
	*(*int64)(unsafe.Add(a, uint32(aQ)+40)) = 0
	p = aQ
	j = cp
	goto f
D:
	*(*int64)(unsafe.Add(a, uint32(G)+104)) = aS
	g9 = *(*int64)(unsafe.Add(a, uint32(G)+112))
	*(*int64)(unsafe.Add(a, uint32(G)+112)) = g9 + aS
	aQ = co
	cp = G
	goto C
aT:
	m.StepsLeft = b - 1
	Fn15435(m, c, 516)
	a = m.M
	b = m.StepsLeft
	gR = m.ExcPending
	if gR != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn15436(m, c)
	a = m.M
	b = m.StepsLeft
	gS = m.ExcPending
	if gS != 0 {
		goto a
	}
	gT = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+81)) = uint8(gT)
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = 0
	gU = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+153)))
	if gU&4 == 0 {
		p = l0
		j = c
		goto f
	}
	co = l0
	G = c
	aS = 0
	goto D
aU:
	*(*int64)(unsafe.Add(a, uint32(c)+104)) = 0
	aQ = l0
	cp = c
	goto C
v:
	g8 = *(*int64)(unsafe.Add(a, uint32(aP)+40))
	co = aP
	G = cn
	aS = g8
	goto D
d:
	gs = *(*int32)(unsafe.Add(a, uint32(l0)))
	gt = *(*int32)(unsafe.Add(a, uint32(gs)+516))
	if gt == 0 {
		goto m
	}
	gu = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if gu == 0 {
		goto m
	}
	m.StepsLeft = b - 1
	ck = Fn15639(m, l0, w)
	a = m.M
	b = m.StepsLeft
	gv = m.ExcPending
	if gv != 0 {
		goto a
	}
	if ck == 0 {
		goto m
	}
	cl = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if cl&255 != 19 {
		goto aV
	}
	cm = 0
aW:
	if cm == 0 {
		goto aX
	}
aY:
	m.StepsLeft = b - 1
	Fn15435(m, c, 516)
	a = m.M
	b = m.StepsLeft
	gN = m.ExcPending
	if gN != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn15436(m, c)
	a = m.M
	b = m.StepsLeft
	gO = m.ExcPending
	if gO != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = 0
	gP = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+81)) = uint8(gP)
m:
	gQ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+153)))
	if gQ&4 == 0 {
		p = l0
		j = c
		goto f
	}
	if w == 2 {
		goto aU
	}
	aP = l0
	cn = c
	goto v
j:
	if s == 0 {
		w = t
		goto d
	}
	cj = 1
	gq = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if gq == 0 {
		w = cj
		goto d
	}
	gr = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+148)))
	switch gr - 2 {
	case 0:
		goto aZ
	case 1:
		w = cj
		goto d
	default:
		goto aT
	}
ah:
	dr = *(*int32)(unsafe.Add(a, uint32(c)+416))
	if dr == 0 {
		goto j
	}
	goto ai
a0:
	if bn != 17 {
		goto E
	}
	gm = *(*int32)(unsafe.Add(a, uint32(c)+208))
	if gm < 2 {
		goto E
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = 0
	goto k
aj:
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+148)))
	if z|base.B2i32(dv != 3) != 0 {
		goto a0
	}
	goto ak
ap:
	cx = 0
	*(*int64)(unsafe.Add(a, uint32(c)+528)) = cx
	*(*int64)(unsafe.Add(a, uint32(c)+520)) = cx
	g7 = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = g7 & -524289
	gl = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = gl & -2
	goto k
al:
	m.StepsLeft = b - 1
	dw = Fn15638(m, l0)
	a = m.M
	b = m.StepsLeft
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+153)))
	if dy&16 == 0 {
		F = 787
		goto h
	}
	aR = 1
	goto w
am:
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = cw & -8589934593
	F = 11
	goto h
ao:
	*(*int32)(unsafe.Add(a, uint32(c)+416)) = am
	ap = 0
	O = ap
	A = ap
	q = ap
a1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dG = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if O < dG {
		goto a2
	}
	if A == 0 {
		goto n
	}
	by = *(*int32)(unsafe.Add(a, uint32(c)+248))
	if by == 0 {
		goto n
	}
	dX = *(*int32)(unsafe.Add(a, uint32(c)+244))
	m.StepsLeft = b - 1
	dY = m.T0[by].(func(*base.Module, int32) int32)(m, dX)
	a = m.M
	b = m.StepsLeft
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	if dY == 0 {
		goto n
	}
	f = 531
	goto b
a3:
	f = V
	goto b
o:
	if V == 0 {
		O = O + 1
		A = aN
		q = aO
		goto a1
	}
	goto a3
p:
	V = 0
	aN = aL
	aO = aM
	goto o
a2:
	bs = 0
	dH = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bt = dH + O<<4
	P = *(*int32)(unsafe.Add(a, uint32(bt)+4))
	if P == bs {
		aL = A
		aM = q
		goto p
	}
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(P)+8)))
	if dI != 2 {
		V = bs
		aN = A
		aO = q
		goto o
	}
	bu = *(*int32)(unsafe.Add(a, uint32(P)+4))
	dJ = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(bu)+4)) = dJ
	o = *(*int32)(unsafe.Add(a, uint32(bu)))
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(bt)+8)))
	if dK == 1 {
		u = q
		goto q
	}
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(o)+5)))
	if int32(1)<<(uint(dL)%32)&52 != 0 {
		u = q
		goto q
	}
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(o)+12)))
	if dM != 0 {
		u = q
		goto q
	}
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(o)+16)))
	u = q + base.B2i32(dN == 0)
q:
	bv = *(*int32)(unsafe.Add(a, uint32(o)+44))
	if bv != 0 {
		f = bv
		goto b
	}
a4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aq = 1
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(o)+18)))
	if base.B2i32(4 <= uint32(bw))&base.B2i32(bw != 5) != 0 {
		aL = aq
		aM = u
		goto p
	}
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(o)+13)))
	if dO == 0 {
		goto a5
	}
a6:
	dS = 4
	*(*uint8)(unsafe.Add(a, uint32(o)+18)) = uint8(dS)
	aL = aq
	aM = u
	goto p
a7:
	f = 5
	goto b
a8:
	dT = *(*int32)(unsafe.Add(a, uint32(o)+196))
	dU = *(*int32)(unsafe.Add(a, uint32(o)+192))
	m.StepsLeft = b - 1
	dV = m.T0[dU].(func(*base.Module, int32) int32)(m, dT)
	a = m.M
	b = m.StepsLeft
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	if dV != 0 {
		goto a4
	}
	goto a7
a5:
	bx = *(*int32)(unsafe.Add(a, uint32(o)+64))
	dP = *(*int32)(unsafe.Add(a, uint32(bx)))
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)+28))
	m.StepsLeft = b - 1
	ar = m.T0[dQ].(func(*base.Module, int32, int32) int32)(m, bx, 4)
	a = m.M
	b = m.StepsLeft
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	if ar == 5 {
		goto a8
	}
	if ar != 0 {
		V = ar
		aN = aq
		aO = u
		goto o
	}
	goto a6
n:
	bz = 12119944
	d0 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)+4))
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)+4))
	B = *(*int32)(unsafe.Add(a, uint32(d2)))
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(B)+15)))
	if bA != 0 {
		as = bz
		goto F
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(B)))
	if d3 == 13330556 {
		as = bz
		goto F
	}
	bB = *(*int32)(unsafe.Add(a, uint32(B)+184))
	if bB == 0 {
		goto G
	}
	as = bB
F:
	m.StepsLeft = b - 1
	d4 = Fn17670(m, as)
	a = m.M
	b = m.StepsLeft
	if d4&1073741823 == 0 {
		goto G
	}
	if 1 < q {
		goto a9
	}
G:
	if A == 0 {
		goto H
	}
	at = 4
	bC = -1
ba:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bD = bC + 1
	d5 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if d5 <= bD {
		goto H
	}
	au = 0
	d6 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	av = *(*int32)(unsafe.Add(a, uint32(d6+at)))
	if av == au {
		Q = au
		goto I
	}
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(av)+8)))
	if uint32(d7) < 2 {
		Q = au
		goto I
	}
	m.StepsLeft = b - 1
	d8 = Fn15416(m, av, 0)
	a = m.M
	b = m.StepsLeft
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	Q = d8
I:
	if Q == 0 {
		at = at + 16
		bC = bD
		goto ba
	}
	f = Q
	goto b
a9:
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	if bA == 0 {
		goto bb
	}
bc:
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = 0
	az = 12119944
bd:
	m.StepsLeft = b - 1
	eh = Fn17670(m, az)
	a = m.M
	b = m.StepsLeft
	bI = az
	bJ = eh & 1073741823
be:
	bK = 0
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = bK
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = bI
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = bK
	m.StepsLeft = b - 1
	e = Fn15483(m, c, 8761502, d+80)
	a = m.M
	b = m.StepsLeft
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	if e == 0 {
		goto bf
	}
	bL = d + 100
	m.StepsLeft = b - 1
	Fn15354(m, 4, bL)
	a = m.M
	b = m.StepsLeft
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	bM = *(*int32)(unsafe.Add(a, uint32(d)+100))
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = int32(uint32(bM) >> 8)
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = bM & 255
	k = e + 4
	m.StepsLeft = b - 1
	ek = Fn15353(m, 13, k+bJ, 8778828, d - -64)
	a = m.M
	b = m.StepsLeft
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	bN = d + 104
	em = *(*int32)(unsafe.Add(a, uint32(h)+32))
	m.StepsLeft = b - 1
	aA = m.T0[em].(func(*base.Module, int32, int32, int32, int32) int32)(m, h, k, 0, bN)
	a = m.M
	b = m.StepsLeft
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	if aA != 0 {
		r = aA
		goto e
	}
	eo = *(*int32)(unsafe.Add(a, uint32(d)+104))
	if eo == 0 {
		r = aA
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = k
	m.StepsLeft = b - 1
	Fn15322(m, 13, 8511187, d+48)
	a = m.M
	b = m.StepsLeft
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn15354(m, 4, bL)
	a = m.M
	b = m.StepsLeft
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	bO = *(*int32)(unsafe.Add(a, uint32(d)+100))
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = int32(uint32(bO) >> 8)
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = bO & 255
	m.StepsLeft = b - 1
	er = Fn15353(m, 13, ek, 8778828, d+32)
	a = m.M
	b = m.StepsLeft
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	et = *(*int32)(unsafe.Add(a, uint32(h)+32))
	m.StepsLeft = b - 1
	aB = m.T0[et].(func(*base.Module, int32, int32, int32, int32) int32)(m, h, k, 0, bN)
	a = m.M
	b = m.StepsLeft
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	if aB != 0 {
		r = aB
		goto e
	}
	ev = *(*int32)(unsafe.Add(a, uint32(d)+104))
	if ev == 0 {
		r = aB
		goto e
	}
	bP = 1
bg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bQ = bP + 1
	if 101 <= uint32(bQ) {
		goto bh
	}
	m.StepsLeft = b - 1
	Fn15354(m, 4, d+100)
	a = m.M
	b = m.StepsLeft
	ez = m.ExcPending
	if ez != 0 {
		goto a
	}
	bS = *(*int32)(unsafe.Add(a, uint32(d)+100))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = int32(uint32(bS) >> 8)
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = bS & 255
	m.StepsLeft = b - 1
	eA = Fn15353(m, 13, er, 8778828, d+16)
	a = m.M
	b = m.StepsLeft
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
	eC = *(*int32)(unsafe.Add(a, uint32(h)+32))
	m.StepsLeft = b - 1
	aC = m.T0[eC].(func(*base.Module, int32, int32, int32, int32) int32)(m, h, k, 0, d+104)
	a = m.M
	b = m.StepsLeft
	eD = m.ExcPending
	if eD != 0 {
		goto a
	}
	if aC != 0 {
		r = aC
		goto e
	}
	eE = *(*int32)(unsafe.Add(a, uint32(d)+104))
	if eE != 0 {
		bP = bQ
		goto bg
	}
	r = aC
e:
	if r != 0 {
		E = r
		goto J
	}
K:
	aD = d + 108
	aE = *(*int32)(unsafe.Add(a, uint32(h)+4))
	m.StepsLeft = b - 1
	v = Fn15333(m, base.I64_extend_i32_s(aE))
	a = m.M
	b = m.StepsLeft
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
	if v == 0 {
		goto bi
	}
	if aE != 0 {
		goto bj
	}
bk:
	eG = *(*int32)(unsafe.Add(a, uint32(h)+24))
	m.StepsLeft = b - 1
	bT = m.T0[eG].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, h, k, v, 16406, 0)
	a = m.M
	b = m.StepsLeft
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
	if bT == 0 {
		goto bl
	}
	eI = *(*int32)(unsafe.Add(a, _consts[96]))
	if eI != 0 {
		goto bm
	}
bn:
	eQ = *(*int32)(unsafe.Add(a, _consts[97]))
	m.StepsLeft = b - 1
	m.T0[eQ].(func(*base.Module, int32))(m, v)
	a = m.M
	b = m.StepsLeft
	eR = m.ExcPending
	if eR != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = 0
	S = bT
L:
	if S != 0 {
		E = S
		goto J
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+108))
	bU = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if 0 < bU {
		goto bo
	}
bp:
	e2 = *(*int32)(unsafe.Add(a, uint32(i)))
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)+48))
	m.StepsLeft = b - 1
	e4 = m.T0[e3].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	b = m.StepsLeft
	e5 = m.ExcPending
	if e5 != 0 {
		goto a
	}
	if e4&1024 == 0 {
		goto bq
	}
br:
	aH = 4
	b1 = -1
bs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b2 = b1 + 1
	f0 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if f0 <= b2 {
		goto bt
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	b3 = *(*int32)(unsafe.Add(a, uint32(f1+aH)))
	if b3 != 0 {
		goto bu
	}
	aI = 0
bv:
	if aI == 0 {
		aH = aH + 16
		b1 = b2
		goto bs
	}
	m.StepsLeft = b - 1
	Fn15641(m, i)
	a = m.M
	b = m.StepsLeft
	f4 = m.ExcPending
	if f4 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn15349(m, c, e)
	a = m.M
	b = m.StepsLeft
	f5 = m.ExcPending
	if f5 != 0 {
		goto a
	}
	f = aI
	goto b
H:
	aw = 4
	bE = -1
bw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bF = bE + 1
	ea = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if bF < ea {
		goto bx
	}
	m.StepsLeft = b - 1
	Fn15525(m, c, 64)
	a = m.M
	b = m.StepsLeft
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	f = 0
	goto b
bx:
	ax = 0
	eb = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ay = *(*int32)(unsafe.Add(a, uint32(eb+aw)))
	if ay == ax {
		R = ax
		goto M
	}
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(ay)+8)))
	if ec == 0 {
		R = ax
		goto M
	}
	m.StepsLeft = b - 1
	ed = Fn15415(m, ay, 0)
	a = m.M
	b = m.StepsLeft
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	R = ed
M:
	if R == 0 {
		aw = aw + 16
		bE = bF
		goto bw
	}
	f = R
	goto b
by:
	bG = *(*int32)(unsafe.Add(a, uint32(B)+184))
	bH = 0
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = bH
	if bG != 0 {
		az = bG
		goto bd
	}
	bI = 0
	bJ = bH
	goto be
bb:
	eg = *(*int32)(unsafe.Add(a, uint32(B)))
	if eg != 13330556 {
		goto by
	}
	goto bc
bf:
	f = 7
	goto b
bq:
	fT = *(*int32)(unsafe.Add(a, uint32(i)))
	fU = *(*int32)(unsafe.Add(a, uint32(fT)+20))
	m.StepsLeft = b - 1
	bZ = m.T0[fU].(func(*base.Module, int32, int32) int32)(m, i, 2)
	a = m.M
	b = m.StepsLeft
	fV = m.ExcPending
	if fV != 0 {
		goto a
	}
	if bZ == 0 {
		goto br
	}
	m.StepsLeft = b - 1
	Fn15641(m, i)
	a = m.M
	b = m.StepsLeft
	fW = m.ExcPending
	if fW != 0 {
		goto a
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(h)+28))
	if b0 != 0 {
		goto bz
	}
bA:
	m.StepsLeft = b - 1
	Fn15349(m, c, e)
	a = m.M
	b = m.StepsLeft
	fZ = m.ExcPending
	if fZ != 0 {
		goto a
	}
	f = bZ
	goto b
bB:
	bX = *(*int32)(unsafe.Add(a, uint32(i)))
	if bX != 0 {
		goto bC
	}
bD:
	fq = *(*int32)(unsafe.Add(a, _consts[96]))
	if fq != 0 {
		goto bE
	}
bF:
	fy = *(*int32)(unsafe.Add(a, _consts[97]))
	m.StepsLeft = b - 1
	m.T0[fy].(func(*base.Module, int32))(m, i)
	a = m.M
	b = m.StepsLeft
	fz = m.ExcPending
	if fz != 0 {
		goto a
	}
	bY = *(*int32)(unsafe.Add(a, uint32(h)+28))
	if bY != 0 {
		goto bG
	}
bH:
	fC = *(*int32)(unsafe.Add(a, uint32(c)+364))
	if uint32(fC) <= uint32(e) {
		goto N
	}
	fD = *(*int32)(unsafe.Add(a, uint32(c)+356))
	if uint32(fD) <= uint32(e) {
		goto bI
	}
	fF = *(*int32)(unsafe.Add(a, uint32(c)+360))
	if uint32(e) < uint32(fF) {
		goto N
	}
	fG = *(*int32)(unsafe.Add(a, uint32(c)+344))
	*(*int32)(unsafe.Add(a, uint32(e))) = fG
	*(*int32)(unsafe.Add(a, uint32(c)+344)) = e
	f = C
	goto b
J:
	if c == 0 {
		goto O
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(c)+364))
	if uint32(e6) <= uint32(e) {
		goto P
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(c)+356))
	if uint32(e7) <= uint32(e) {
		goto bJ
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(c)+360))
	if uint32(e) < uint32(e9) {
		goto P
	}
	fa = *(*int32)(unsafe.Add(a, uint32(c)+344))
	*(*int32)(unsafe.Add(a, uint32(e))) = fa
	*(*int32)(unsafe.Add(a, uint32(c)+344)) = e
	f = E
	goto b
bh:
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	m.StepsLeft = b - 1
	Fn15322(m, 13, 8510566, d)
	a = m.M
	b = m.StepsLeft
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
	bR = *(*int32)(unsafe.Add(a, uint32(h)+28))
	if bR == 0 {
		goto K
	}
	m.StepsLeft = b - 1
	ex = m.T0[bR].(func(*base.Module, int32, int32, int32) int32)(m, h, k, 0)
	a = m.M
	b = m.StepsLeft
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
	goto K
bi:
	*(*int32)(unsafe.Add(a, uint32(aD))) = 0
	S = 7
	goto L
bj:
	base.MemoryFill(m, v, int32(0), aE)
	goto bk
bl:
	*(*int32)(unsafe.Add(a, uint32(aD))) = v
	S = 0
	goto L
bm:
	eJ = *(*int32)(unsafe.Add(a, _consts[98]))
	m.StepsLeft = b - 1
	eK = m.T0[eJ].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	b = m.StepsLeft
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
	eM = 13453036
	eN = *(*int32)(unsafe.Add(a, _consts[99]))
	*(*int32)(unsafe.Add(a, _consts[99])) = eN - eK
	eO = 13453072
	eP = *(*int32)(unsafe.Add(a, _consts[100]))
	*(*int32)(unsafe.Add(a, _consts[100])) = eP - 1
	goto bn
bo:
	T = bU
	aF = 4
	bV = 0
	x = 0
bK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eS = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aG = *(*int32)(unsafe.Add(a, uint32(eS+aF)))
	if aG == 0 {
		D = T
		W = x
		goto r
	}
	eT = int32(*(*uint8)(unsafe.Add(a, uint32(aG)+8)))
	if eT != 2 {
		D = T
		W = x
		goto r
	}
	eU = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	U = *(*int32)(unsafe.Add(a, uint32(eV)+188))
	if U == 0 {
		D = T
		W = x
		goto r
	}
	m.StepsLeft = b - 1
	eW = Fn17670(m, U)
	a = m.M
	b = m.StepsLeft
	eX = *(*int32)(unsafe.Add(a, uint32(i)))
	eY = *(*int32)(unsafe.Add(a, uint32(eX)+12))
	m.StepsLeft = b - 1
	C = m.T0[eY].(func(*base.Module, int32, int32, int32, int64) int32)(m, i, U, eW&1073741823+1, x)
	a = m.M
	b = m.StepsLeft
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
	if C != 0 {
		goto bB
	}
	m.StepsLeft = b - 1
	e0 = Fn17670(m, U)
	a = m.M
	b = m.StepsLeft
	e1 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	D = e1
	W = x + base.I64_extend_i32_u(e0&1073741823+1)
r:
	bW = bV + 1
	if bW < D {
		T = D
		aF = aF + 16
		bV = bW
		x = W
		goto bK
	}
	goto bp
O:
	fd = *(*int32)(unsafe.Add(a, _consts[96]))
	if fd != 0 {
		goto bL
	}
bM:
	fl = *(*int32)(unsafe.Add(a, _consts[97]))
	m.StepsLeft = b - 1
	m.T0[fl].(func(*base.Module, int32))(m, e)
	a = m.M
	b = m.StepsLeft
	fm = m.ExcPending
	if fm != 0 {
		goto a
	}
	f = E
	goto b
P:
	fb = *(*int32)(unsafe.Add(a, uint32(c)+536))
	if fb == 0 {
		goto O
	}
	m.StepsLeft = b - 1
	Fn15327(m, c, e)
	a = m.M
	b = m.StepsLeft
	fc = m.ExcPending
	if fc != 0 {
		goto a
	}
	f = E
	goto b
bJ:
	e8 = *(*int32)(unsafe.Add(a, uint32(c)+352))
	*(*int32)(unsafe.Add(a, uint32(e))) = e8
	*(*int32)(unsafe.Add(a, uint32(c)+352)) = e
	f = E
	goto b
bL:
	fe = *(*int32)(unsafe.Add(a, _consts[98]))
	m.StepsLeft = b - 1
	ff = m.T0[fe].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	b = m.StepsLeft
	fg = m.ExcPending
	if fg != 0 {
		goto a
	}
	fh = 13453036
	fi = *(*int32)(unsafe.Add(a, _consts[99]))
	*(*int32)(unsafe.Add(a, _consts[99])) = fi - ff
	fj = 13453072
	fk = *(*int32)(unsafe.Add(a, _consts[100]))
	*(*int32)(unsafe.Add(a, _consts[100])) = fk - 1
	goto bM
bC:
	fn = *(*int32)(unsafe.Add(a, uint32(bX)+4))
	m.StepsLeft = b - 1
	fo = m.T0[fn].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	b = m.StepsLeft
	fp = m.ExcPending
	if fp != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = 0
	goto bD
bE:
	fr = *(*int32)(unsafe.Add(a, _consts[98]))
	m.StepsLeft = b - 1
	fs = m.T0[fr].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	b = m.StepsLeft
	ft = m.ExcPending
	if ft != 0 {
		goto a
	}
	fu = 13453036
	fv = *(*int32)(unsafe.Add(a, _consts[99]))
	*(*int32)(unsafe.Add(a, _consts[99])) = fv - fs
	fw = 13453072
	fx = *(*int32)(unsafe.Add(a, _consts[100]))
	*(*int32)(unsafe.Add(a, _consts[100])) = fx - 1
	goto bF
bG:
	m.StepsLeft = b - 1
	fA = m.T0[bY].(func(*base.Module, int32, int32, int32) int32)(m, h, k, 0)
	a = m.M
	b = m.StepsLeft
	fB = m.ExcPending
	if fB != 0 {
		goto a
	}
	goto bH
N:
	fH = *(*int32)(unsafe.Add(a, uint32(c)+536))
	if fH != 0 {
		goto bN
	}
	fJ = *(*int32)(unsafe.Add(a, _consts[96]))
	if fJ != 0 {
		goto bO
	}
bP:
	fR = *(*int32)(unsafe.Add(a, _consts[97]))
	m.StepsLeft = b - 1
	m.T0[fR].(func(*base.Module, int32))(m, e)
	a = m.M
	b = m.StepsLeft
	fS = m.ExcPending
	if fS != 0 {
		goto a
	}
	f = C
	goto b
bI:
	fE = *(*int32)(unsafe.Add(a, uint32(c)+352))
	*(*int32)(unsafe.Add(a, uint32(e))) = fE
	*(*int32)(unsafe.Add(a, uint32(c)+352)) = e
	f = C
	goto b
bN:
	m.StepsLeft = b - 1
	Fn15327(m, c, e)
	a = m.M
	b = m.StepsLeft
	fI = m.ExcPending
	if fI != 0 {
		goto a
	}
	f = C
	goto b
bO:
	fK = *(*int32)(unsafe.Add(a, _consts[98]))
	m.StepsLeft = b - 1
	fL = m.T0[fK].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	b = m.StepsLeft
	fM = m.ExcPending
	if fM != 0 {
		goto a
	}
	fN = 13453036
	fO = *(*int32)(unsafe.Add(a, _consts[99]))
	*(*int32)(unsafe.Add(a, _consts[99])) = fO - fL
	fP = 13453072
	fQ = *(*int32)(unsafe.Add(a, _consts[100]))
	*(*int32)(unsafe.Add(a, _consts[100])) = fQ - 1
	goto bP
bz:
	m.StepsLeft = b - 1
	fX = m.T0[b0].(func(*base.Module, int32, int32, int32) int32)(m, h, k, 0)
	a = m.M
	b = m.StepsLeft
	fY = m.ExcPending
	if fY != 0 {
		goto a
	}
	goto bA
bt:
	m.StepsLeft = b - 1
	Fn15641(m, i)
	a = m.M
	b = m.StepsLeft
	f6 = m.ExcPending
	if f6 != 0 {
		goto a
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(h)+28))
	if b4 == 0 {
		goto bQ
	}
	m.StepsLeft = b - 1
	b5 = m.T0[b4].(func(*base.Module, int32, int32, int32) int32)(m, h, k, 1)
	a = m.M
	b = m.StepsLeft
	f8 = m.ExcPending
	if f8 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn15349(m, c, e)
	a = m.M
	b = m.StepsLeft
	f9 = m.ExcPending
	if f9 != 0 {
		goto a
	}
	if b5 != 0 {
		f = b5
		goto b
	}
bR:
	b6 = *(*int32)(unsafe.Add(a, _consts[101]))
	if b6 != 0 {
		goto bS
	}
bT:
	b7 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if 0 < b7 {
		goto bU
	}
bV:
	cc = *(*int32)(unsafe.Add(a, _consts[102]))
	if cc != 0 {
		goto bW
	}
bX:
	m.StepsLeft = b - 1
	Fn15525(m, c, 64)
	a = m.M
	b = m.StepsLeft
	gg = m.ExcPending
	if gg != 0 {
		goto a
	}
	f = 0
	goto b
bu:
	m.StepsLeft = b - 1
	f2 = Fn15416(m, b3, k)
	a = m.M
	b = m.StepsLeft
	f3 = m.ExcPending
	if f3 != 0 {
		goto a
	}
	aI = f2
	goto bv
bQ:
	m.StepsLeft = b - 1
	Fn15349(m, c, e)
	a = m.M
	b = m.StepsLeft
	f7 = m.ExcPending
	if f7 != 0 {
		goto a
	}
	goto bR
bS:
	m.StepsLeft = b - 1
	m.T0[b6].(func(*base.Module))(m)
	a = m.M
	b = m.StepsLeft
	ga = m.ExcPending
	if ga != 0 {
		goto a
	}
	goto bT
bU:
	b8 = 0
	aJ = 4
	b9 = b7
bY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gb = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ca = *(*int32)(unsafe.Add(a, uint32(gb+aJ)))
	if ca != 0 {
		goto bZ
	}
	aK = b9
b0:
	cb = b8 + 1
	if cb < aK {
		b8 = cb
		aJ = aJ + 16
		b9 = aK
		goto bY
	}
	goto bV
bZ:
	m.StepsLeft = b - 1
	gc = Fn15415(m, ca, 1)
	a = m.M
	b = m.StepsLeft
	gd = m.ExcPending
	if gd != 0 {
		goto a
	}
	ge = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aK = ge
	goto b0
bW:
	m.StepsLeft = b - 1
	m.T0[cc].(func(*base.Module))(m)
	a = m.M
	b = m.StepsLeft
	gf = m.ExcPending
	if gf != 0 {
		goto a
	}
	goto bX
aq:
	cd = 5
	gh = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+153)))
	if gh&16 == 0 {
		F = cd
		goto h
	}
	aR = cd
	goto w
ar:
	cg = 0
	m.StepsLeft = b - 1
	gi = m.T0[cf].(func(*base.Module, int32, int32, int32) int32)(m, ce, cg, cg)
	a = m.M
	b = m.StepsLeft
	gj = m.ExcPending
	if gj != 0 {
		goto a
	}
	ch = gi
	goto as
E:
	m.StepsLeft = b - 1
	Fn15435(m, c, 0)
	a = m.M
	b = m.StepsLeft
	gn = m.ExcPending
	if gn != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = 0
	goto k
aZ:
	w = 2
	goto d
aV:
	cm = cl
	goto aW
aX:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = ck
	l = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if l == 0 {
		goto i
	}
	gw = *(*int32)(unsafe.Add(a, uint32(c)+364))
	if uint32(gw) <= uint32(l) {
		goto Q
	}
	gx = *(*int32)(unsafe.Add(a, uint32(c)+356))
	if uint32(gx) <= uint32(l) {
		goto b1
	}
	gz = *(*int32)(unsafe.Add(a, uint32(c)+360))
	if uint32(l) < uint32(gz) {
		goto Q
	}
	gA = *(*int32)(unsafe.Add(a, uint32(c)+344))
	*(*int32)(unsafe.Add(a, uint32(l))) = gA
	*(*int32)(unsafe.Add(a, uint32(c)+344)) = l
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 0
	goto aY
Q:
	gB = *(*int32)(unsafe.Add(a, uint32(c)+536))
	if gB != 0 {
		goto b2
	}
	gD = *(*int32)(unsafe.Add(a, _consts[96]))
	if gD != 0 {
		goto b3
	}
b4:
	gL = *(*int32)(unsafe.Add(a, _consts[97]))
	m.StepsLeft = b - 1
	m.T0[gL].(func(*base.Module, int32))(m, l)
	a = m.M
	b = m.StepsLeft
	gM = m.ExcPending
	if gM != 0 {
		goto a
	}
	goto i
b1:
	gy = *(*int32)(unsafe.Add(a, uint32(c)+352))
	*(*int32)(unsafe.Add(a, uint32(l))) = gy
	*(*int32)(unsafe.Add(a, uint32(c)+352)) = l
	goto i
b2:
	m.StepsLeft = b - 1
	Fn15327(m, c, l)
	a = m.M
	b = m.StepsLeft
	gC = m.ExcPending
	if gC != 0 {
		goto a
	}
	goto i
b3:
	gE = *(*int32)(unsafe.Add(a, _consts[98]))
	m.StepsLeft = b - 1
	gF = m.T0[gE].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	b = m.StepsLeft
	gG = m.ExcPending
	if gG != 0 {
		goto a
	}
	gH = 13453036
	gI = *(*int32)(unsafe.Add(a, _consts[99]))
	*(*int32)(unsafe.Add(a, _consts[99])) = gI - gF
	gJ = 13453072
	gK = *(*int32)(unsafe.Add(a, _consts[100]))
	*(*int32)(unsafe.Add(a, _consts[100])) = gK - 1
	goto b4
at:
	cs = cr
	goto au
av:
	gY = *(*int32)(unsafe.Add(a, uint32(j)+212))
	*(*int32)(unsafe.Add(a, uint32(j)+212)) = gY - 1
	goto aw
ax:
	*(*int32)(unsafe.Add(a, uint32(p)+36)) = 7
	goto ay
az:
	m.StepsLeft = b - 1
	Fn15513(m, j, -1, 0)
	a = m.M
	b = m.StepsLeft
	g2 = m.ExcPending
	if g2 != 0 {
		goto a
	}
	goto aA
aB:
	cv = cu
	goto aC
}
func Fn15505(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, d, e, f, j, c, k, l, n, o, p, q, r, s, t, u int32
	var v, w, x, y, z, A, B, g, h, C, D, E, F, G, H, I int32
	var J, K, L, N, O, P, Q, R, S, T int32
	_, _, _, _ = w, y, O, Q
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = l1 + 8
	e = i + 1
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	if f != 0 {
		goto f
	}
g:
	c = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if c == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+364))
	if uint32(k) <= uint32(c) {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	if uint32(l) <= uint32(c) {
		goto h
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	if uint32(c) < uint32(o) {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	*(*int32)(unsafe.Add(a, uint32(l0)+344)) = c
b:
	g = 1
	h = e - g
	if g < h {
		d = d + 16
		e = h
		goto e
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+364))
	if uint32(C) <= uint32(l1) {
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	if uint32(D) <= uint32(l1) {
		goto i
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	if uint32(l1) < uint32(F) {
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	*(*int32)(unsafe.Add(a, uint32(l1))) = G
	*(*int32)(unsafe.Add(a, uint32(l0)+344)) = l1
	m.StepsLeft = b
	return
f:
	m.StepsLeft = b - 1
	Fn15328(m, l0, f)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		goto g
	}
a:
	m.StepsLeft = b
	return
c:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+536))
	if q != 0 {
		goto j
	}
	s = *(*int32)(unsafe.Add(a, _consts[96]))
	if s != 0 {
		goto k
	}
l:
	A = *(*int32)(unsafe.Add(a, _consts[97]))
	m.StepsLeft = b - 1
	m.T0[A].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto b
h:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	*(*int32)(unsafe.Add(a, uint32(l0)+352)) = c
	goto b
j:
	m.StepsLeft = b - 1
	Fn15327(m, l0, c)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto b
k:
	t = *(*int32)(unsafe.Add(a, _consts[98]))
	m.StepsLeft = b - 1
	u = m.T0[t].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = 13453036
	x = *(*int32)(unsafe.Add(a, _consts[99]))
	*(*int32)(unsafe.Add(a, _consts[99])) = x - u
	y = 13453072
	z = *(*int32)(unsafe.Add(a, _consts[100]))
	*(*int32)(unsafe.Add(a, _consts[100])) = z - 1
	goto l
d:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+536))
	if H != 0 {
		goto m
	}
	J = *(*int32)(unsafe.Add(a, _consts[96]))
	if J != 0 {
		goto n
	}
o:
	S = *(*int32)(unsafe.Add(a, _consts[97]))
	m.StepsLeft = b - 1
	m.T0[S].(func(*base.Module, int32))(m, l1)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	m.StepsLeft = b
	return
i:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	*(*int32)(unsafe.Add(a, uint32(l1))) = E
	*(*int32)(unsafe.Add(a, uint32(l0)+352)) = l1
	m.StepsLeft = b
	return
m:
	m.StepsLeft = b - 1
	Fn15327(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	m.StepsLeft = b
	return
n:
	K = *(*int32)(unsafe.Add(a, _consts[98]))
	m.StepsLeft = b - 1
	L = m.T0[K].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = 13453036
	P = *(*int32)(unsafe.Add(a, _consts[99]))
	*(*int32)(unsafe.Add(a, _consts[99])) = P - L
	Q = 13453072
	R = *(*int32)(unsafe.Add(a, _consts[100]))
	*(*int32)(unsafe.Add(a, _consts[100])) = R - 1
	goto o
}
func Fn15670(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, g, f, h, c, i, j, k, l, n, o, p, q, r, s, t int32
	var u, v, w, x, y, z, A, d, B, C, D, E, F, G, H, I int32
	var J, K, L, N, O, P, Q, R, S, T, U, V, W, X, Y, Z int32
	var aa, ab, ac, ad, ae, af, ag, ah, ai, aj int32
	_, _, _, _, _, _ = u, w, N, P, ae, ag
	e = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if e != 0 {
		goto k
	}
l:
	f = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	if f != 0 {
		goto m
	}
n:
	c = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if c == 0 {
		goto b
	}
	if l0 == 0 {
		goto e
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+364))
	if uint32(i) <= uint32(c) {
		goto f
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	if uint32(j) <= uint32(c) {
		goto o
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	if uint32(c) < uint32(l) {
		goto f
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	*(*int32)(unsafe.Add(a, uint32(l0)+344)) = c
b:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+55)))
	if A&16 == 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if d == 0 {
		goto c
	}
	if l0 == 0 {
		goto g
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+364))
	if uint32(B) <= uint32(d) {
		goto h
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	if uint32(C) <= uint32(d) {
		goto p
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	if uint32(d) < uint32(E) {
		goto h
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	*(*int32)(unsafe.Add(a, uint32(d))) = F
	*(*int32)(unsafe.Add(a, uint32(l0)+344)) = d
d:
	T = *(*int32)(unsafe.Add(a, uint32(l0)+364))
	if uint32(T) <= uint32(l1) {
		goto i
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	if uint32(U) <= uint32(l1) {
		goto q
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	if uint32(l1) < uint32(W) {
		goto i
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	*(*int32)(unsafe.Add(a, uint32(l1))) = X
	*(*int32)(unsafe.Add(a, uint32(l0)+344)) = l1
	m.StepsLeft = b
	return
k:
	m.StepsLeft = b - 1
	Fn15328(m, l0, e)
	a = m.M
	b = m.StepsLeft
	g = m.ExcPending
	if g == 0 {
		goto l
	}
a:
	m.StepsLeft = b
	return
m:
	m.StepsLeft = b - 1
	Fn15505(m, l0, f)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	goto n
e:
	q = *(*int32)(unsafe.Add(a, _consts[96]))
	if q != 0 {
		goto r
	}
s:
	y = *(*int32)(unsafe.Add(a, _consts[97]))
	m.StepsLeft = b - 1
	m.T0[y].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto b
f:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+536))
	if o == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn15327(m, l0, c)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto b
o:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+352)) = c
	goto b
r:
	r = *(*int32)(unsafe.Add(a, _consts[98]))
	m.StepsLeft = b - 1
	s = m.T0[r].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = 13453036
	v = *(*int32)(unsafe.Add(a, _consts[99]))
	*(*int32)(unsafe.Add(a, _consts[99])) = v - s
	w = 13453072
	x = *(*int32)(unsafe.Add(a, _consts[100]))
	*(*int32)(unsafe.Add(a, _consts[100])) = x - 1
	goto s
j:
	aa = *(*int32)(unsafe.Add(a, _consts[96]))
	if aa != 0 {
		goto t
	}
u:
	ai = *(*int32)(unsafe.Add(a, _consts[97]))
	m.StepsLeft = b - 1
	m.T0[ai].(func(*base.Module, int32))(m, l1)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	m.StepsLeft = b
	return
c:
	if l0 == 0 {
		goto j
	}
	goto d
g:
	I = *(*int32)(unsafe.Add(a, _consts[96]))
	if I != 0 {
		goto v
	}
w:
	R = *(*int32)(unsafe.Add(a, _consts[97]))
	m.StepsLeft = b - 1
	m.T0[R].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto c
h:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+536))
	if G == 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn15327(m, l0, d)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto d
p:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	*(*int32)(unsafe.Add(a, uint32(d))) = D
	*(*int32)(unsafe.Add(a, uint32(l0)+352)) = d
	goto d
v:
	J = *(*int32)(unsafe.Add(a, _consts[98]))
	m.StepsLeft = b - 1
	K = m.T0[J].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = 13453036
	O = *(*int32)(unsafe.Add(a, _consts[99]))
	*(*int32)(unsafe.Add(a, _consts[99])) = O - K
	P = 13453072
	Q = *(*int32)(unsafe.Add(a, _consts[100]))
	*(*int32)(unsafe.Add(a, _consts[100])) = Q - 1
	goto w
i:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+536))
	if Y == 0 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn15327(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	m.StepsLeft = b
	return
q:
	V = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	*(*int32)(unsafe.Add(a, uint32(l1))) = V
	*(*int32)(unsafe.Add(a, uint32(l0)+352)) = l1
	m.StepsLeft = b
	return
t:
	ab = *(*int32)(unsafe.Add(a, _consts[98]))
	m.StepsLeft = b - 1
	ac = m.T0[ab].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = 13453036
	af = *(*int32)(unsafe.Add(a, _consts[99]))
	*(*int32)(unsafe.Add(a, _consts[99])) = af - ac
	ag = 13453072
	ah = *(*int32)(unsafe.Add(a, _consts[100]))
	*(*int32)(unsafe.Add(a, _consts[100])) = ah - 1
	goto u
}
func Fn15699(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, h, i, d, j, e, k, f, l, g, n, o, p, q, r, s int32
	var t, u, v, w, x, y, z, A, B, C, D, E int32
	_, _ = z, B
	if l1 != 0 {
		goto d
	}
e:
	m.StepsLeft = b
	return
d:
	c = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	h = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	Fn15729(m, l0, h)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if d != 0 {
		goto f
	}
g:
	e = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if e != 0 {
		goto h
	}
i:
	f = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if f != 0 {
		goto j
	}
k:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if g != 0 {
		goto l
	}
m:
	if l0 == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+364))
	if uint32(o) <= uint32(l1) {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	if uint32(p) <= uint32(l1) {
		goto n
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	if uint32(l1) < uint32(r) {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	*(*int32)(unsafe.Add(a, uint32(l1))) = s
	*(*int32)(unsafe.Add(a, uint32(l0)+344)) = l1
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
f:
	m.StepsLeft = b - 1
	Fn15328(m, l0, d)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	goto g
h:
	m.StepsLeft = b - 1
	Fn15505(m, l0, e)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	goto i
j:
	m.StepsLeft = b - 1
	Fn15730(m, l0, f, 1)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto k
l:
	m.StepsLeft = b - 1
	Fn15328(m, l0, g)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto m
b:
	v = *(*int32)(unsafe.Add(a, _consts[96]))
	if v != 0 {
		goto o
	}
p:
	D = *(*int32)(unsafe.Add(a, _consts[97]))
	m.StepsLeft = b - 1
	m.T0[D].(func(*base.Module, int32))(m, l1)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto e
c:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+536))
	if t == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn15327(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = b
	return
n:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	*(*int32)(unsafe.Add(a, uint32(l1))) = q
	*(*int32)(unsafe.Add(a, uint32(l0)+352)) = l1
	m.StepsLeft = b
	return
o:
	w = *(*int32)(unsafe.Add(a, _consts[98]))
	m.StepsLeft = b - 1
	x = m.T0[w].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = 13453036
	A = *(*int32)(unsafe.Add(a, _consts[99]))
	*(*int32)(unsafe.Add(a, _consts[99])) = A - x
	B = 13453072
	C = *(*int32)(unsafe.Add(a, _consts[100]))
	*(*int32)(unsafe.Add(a, _consts[100])) = C - 1
	goto p
}
func Fn15729(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, h, n, i, c, t, u, v, w, x, y, z, A, B, C, D int32
	var E, F, G, H, I, J, d, K, L, N, O, P, Q, R, S, T int32
	var U, V, W, X, Y, Z, aa, ab, k, ac, e, o, ad, ae, af, ag int32
	var ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au, av, f int32
	var aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL int32
	var aM, aN, g, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0 int32
	var a1, a2, a3, a4, a5, p, a6, j, a7, a8, q, a9, l, ba, bb, bc int32
	var r, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br int32
	var bs, bt, bu int32
	_, _, _, _, _, _, _, _, _, _, _, _ = E, G, W, Y, ap, ar, aH, aJ, aZ, a1, bp, br
	if l1 != 0 {
		goto q
	}
r:
	m.StepsLeft = b
	return
q:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < s {
		goto s
	}
t:
	be = *(*int32)(unsafe.Add(a, uint32(l0)+364))
	if uint32(be) <= uint32(l1) {
		goto f
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	if uint32(bf) <= uint32(l1) {
		goto u
	}
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	if uint32(l1) < uint32(bh) {
		goto f
	}
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	*(*int32)(unsafe.Add(a, uint32(l1))) = bi
	*(*int32)(unsafe.Add(a, uint32(l0)+344)) = l1
	m.StepsLeft = b
	return
s:
	h = l1 + 52
	n = 0
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = h - 44
	c = *(*int32)(unsafe.Add(a, uint32(i)))
	if c == 0 {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+364))
	if uint32(t) <= uint32(c) {
		goto g
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	if uint32(u) <= uint32(c) {
		goto w
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	if uint32(c) < uint32(w) {
		goto g
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	*(*int32)(unsafe.Add(a, uint32(c))) = x
	*(*int32)(unsafe.Add(a, uint32(l0)+344)) = c
d:
	d = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if d == 0 {
		goto e
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+364))
	if uint32(K) <= uint32(d) {
		goto h
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	if uint32(L) <= uint32(d) {
		goto x
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	if uint32(d) < uint32(O) {
		goto h
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	*(*int32)(unsafe.Add(a, uint32(d))) = P
	*(*int32)(unsafe.Add(a, uint32(l0)+344)) = d
e:
	k = i + 13
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if ac&4 != 0 {
		goto y
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(h-29))))
	if av&1 != 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(h)))
	if f == 0 {
		goto b
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+364))
	if uint32(aw) <= uint32(f) {
		goto i
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	if uint32(ax) <= uint32(f) {
		goto z
	}
	az = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	if uint32(f) < uint32(az) {
		goto i
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	*(*int32)(unsafe.Add(a, uint32(f))) = aA
	*(*int32)(unsafe.Add(a, uint32(l0)+344)) = f
b:
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if aN&2 == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(h-12)))
	if g == 0 {
		goto c
	}
	if l0 == 0 {
		goto j
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+364))
	if uint32(aO) <= uint32(g) {
		goto k
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	if uint32(aP) <= uint32(g) {
		goto A
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	if uint32(g) < uint32(aR) {
		goto k
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	*(*int32)(unsafe.Add(a, uint32(g))) = aS
	*(*int32)(unsafe.Add(a, uint32(l0)+344)) = g
c:
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if a5&8 == 0 {
		goto l
	}
	p = *(*int32)(unsafe.Add(a, uint32(h-12)))
	if p == 0 {
		goto l
	}
	m.StepsLeft = b - 1
	Fn15505(m, l0, p)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
l:
	j = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if j == 0 {
		goto m
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+536))
	if a7 == 0 {
		goto B
	}
C:
	m.StepsLeft = b - 1
	Fn15324(m, l0, j)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
m:
	l = *(*int32)(unsafe.Add(a, uint32(i+40)))
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(i+14))))
	if ba&8 != 0 {
		goto D
	}
	if l == 0 {
		goto n
	}
	m.StepsLeft = b - 1
	Fn15328(m, l0, l)
	a = m.M
	b = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
n:
	r = n + 1
	bd = *(*int32)(unsafe.Add(a, uint32(l1)))
	if r < bd {
		h = h + 48
		n = r
		goto v
	}
	goto t
g:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+536))
	if y != 0 {
		goto E
	}
	A = *(*int32)(unsafe.Add(a, _consts[96]))
	if A != 0 {
		goto F
	}
G:
	I = *(*int32)(unsafe.Add(a, _consts[97]))
	m.StepsLeft = b - 1
	m.T0[I].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto d
w:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	*(*int32)(unsafe.Add(a, uint32(c))) = v
	*(*int32)(unsafe.Add(a, uint32(l0)+352)) = c
	goto d
E:
	m.StepsLeft = b - 1
	Fn15327(m, l0, c)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z == 0 {
		goto d
	}
a:
	m.StepsLeft = b
	return
F:
	B = *(*int32)(unsafe.Add(a, _consts[98]))
	m.StepsLeft = b - 1
	C = m.T0[B].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = 13453036
	F = *(*int32)(unsafe.Add(a, _consts[99]))
	*(*int32)(unsafe.Add(a, _consts[99])) = F - C
	G = 13453072
	H = *(*int32)(unsafe.Add(a, _consts[100]))
	*(*int32)(unsafe.Add(a, _consts[100])) = H - 1
	goto G
h:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+536))
	if Q != 0 {
		goto H
	}
	S = *(*int32)(unsafe.Add(a, _consts[96]))
	if S != 0 {
		goto I
	}
J:
	aa = *(*int32)(unsafe.Add(a, _consts[97]))
	m.StepsLeft = b - 1
	m.T0[aa].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto e
x:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	*(*int32)(unsafe.Add(a, uint32(d))) = N
	*(*int32)(unsafe.Add(a, uint32(l0)+352)) = d
	goto e
H:
	m.StepsLeft = b - 1
	Fn15327(m, l0, d)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto e
I:
	T = *(*int32)(unsafe.Add(a, _consts[98]))
	m.StepsLeft = b - 1
	U = m.T0[T].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = 13453036
	X = *(*int32)(unsafe.Add(a, _consts[99]))
	*(*int32)(unsafe.Add(a, _consts[99])) = X - U
	Y = 13453072
	Z = *(*int32)(unsafe.Add(a, _consts[100]))
	*(*int32)(unsafe.Add(a, _consts[100])) = Z - 1
	goto J
y:
	e = *(*int32)(unsafe.Add(a, uint32(h)))
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	if o != 0 {
		goto K
	}
L:
	if l0 == 0 {
		goto o
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+364))
	if uint32(ae) <= uint32(e) {
		goto p
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	if uint32(af) <= uint32(e) {
		goto M
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	if uint32(e) < uint32(ah) {
		goto p
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	*(*int32)(unsafe.Add(a, uint32(e))) = ai
	*(*int32)(unsafe.Add(a, uint32(l0)+344)) = e
	goto b
K:
	m.StepsLeft = b - 1
	Fn15730(m, l0, o, 1)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto L
o:
	al = *(*int32)(unsafe.Add(a, _consts[96]))
	if al != 0 {
		goto N
	}
O:
	at = *(*int32)(unsafe.Add(a, _consts[97]))
	m.StepsLeft = b - 1
	m.T0[at].(func(*base.Module, int32))(m, e)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto b
p:
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+536))
	if aj == 0 {
		goto o
	}
	m.StepsLeft = b - 1
	Fn15327(m, l0, e)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto b
M:
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	*(*int32)(unsafe.Add(a, uint32(e))) = ag
	*(*int32)(unsafe.Add(a, uint32(l0)+352)) = e
	goto b
N:
	am = *(*int32)(unsafe.Add(a, _consts[98]))
	m.StepsLeft = b - 1
	an = m.T0[am].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = 13453036
	aq = *(*int32)(unsafe.Add(a, _consts[99]))
	*(*int32)(unsafe.Add(a, _consts[99])) = aq - an
	ar = 13453072
	as = *(*int32)(unsafe.Add(a, _consts[100]))
	*(*int32)(unsafe.Add(a, _consts[100])) = as - 1
	goto O
i:
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+536))
	if aB != 0 {
		goto P
	}
	aD = *(*int32)(unsafe.Add(a, _consts[96]))
	if aD != 0 {
		goto Q
	}
R:
	aL = *(*int32)(unsafe.Add(a, _consts[97]))
	m.StepsLeft = b - 1
	m.T0[aL].(func(*base.Module, int32))(m, f)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	goto b
z:
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	*(*int32)(unsafe.Add(a, uint32(f))) = ay
	*(*int32)(unsafe.Add(a, uint32(l0)+352)) = f
	goto b
P:
	m.StepsLeft = b - 1
	Fn15327(m, l0, f)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto b
Q:
	aE = *(*int32)(unsafe.Add(a, _consts[98]))
	m.StepsLeft = b - 1
	aF = m.T0[aE].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	aH = 13453036
	aI = *(*int32)(unsafe.Add(a, _consts[99]))
	*(*int32)(unsafe.Add(a, _consts[99])) = aI - aF
	aJ = 13453072
	aK = *(*int32)(unsafe.Add(a, _consts[100]))
	*(*int32)(unsafe.Add(a, _consts[100])) = aK - 1
	goto R
j:
	aV = *(*int32)(unsafe.Add(a, _consts[96]))
	if aV != 0 {
		goto S
	}
T:
	a3 = *(*int32)(unsafe.Add(a, _consts[97]))
	m.StepsLeft = b - 1
	m.T0[a3].(func(*base.Module, int32))(m, g)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	goto c
k:
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+536))
	if aT == 0 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn15327(m, l0, g)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	goto c
A:
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	*(*int32)(unsafe.Add(a, uint32(g))) = aQ
	*(*int32)(unsafe.Add(a, uint32(l0)+352)) = g
	goto c
S:
	aW = *(*int32)(unsafe.Add(a, _consts[98]))
	m.StepsLeft = b - 1
	aX = m.T0[aW].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	aZ = 13453036
	a0 = *(*int32)(unsafe.Add(a, _consts[99]))
	*(*int32)(unsafe.Add(a, _consts[99])) = a0 - aX
	a1 = 13453072
	a2 = *(*int32)(unsafe.Add(a, _consts[100]))
	*(*int32)(unsafe.Add(a, _consts[100])) = a2 - 1
	goto T
B:
	a8 = *(*int32)(unsafe.Add(a, uint32(j)+24))
	q = a8 - 1
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = q
	if q != 0 {
		goto m
	}
	goto C
D:
	m.StepsLeft = b - 1
	Fn15329(m, l0, l)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	goto n
f:
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+536))
	if bj != 0 {
		goto U
	}
	bl = *(*int32)(unsafe.Add(a, _consts[96]))
	if bl != 0 {
		goto V
	}
W:
	bt = *(*int32)(unsafe.Add(a, _consts[97]))
	m.StepsLeft = b - 1
	m.T0[bt].(func(*base.Module, int32))(m, l1)
	a = m.M
	b = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	goto r
u:
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	*(*int32)(unsafe.Add(a, uint32(l1))) = bg
	*(*int32)(unsafe.Add(a, uint32(l0)+352)) = l1
	m.StepsLeft = b
	return
U:
	m.StepsLeft = b - 1
	Fn15327(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	m.StepsLeft = b
	return
V:
	bm = *(*int32)(unsafe.Add(a, _consts[98]))
	m.StepsLeft = b - 1
	bn = m.T0[bm].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	b = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	bp = 13453036
	bq = *(*int32)(unsafe.Add(a, _consts[99]))
	*(*int32)(unsafe.Add(a, _consts[99])) = bq - bn
	br = 13453072
	bs = *(*int32)(unsafe.Add(a, _consts[100]))
	*(*int32)(unsafe.Add(a, _consts[100])) = bs - 1
	goto W
}
func Fn15730(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, k, l, n, y, z, A, o, B, p, C, q, D, r, E, s int32
	var F, d, G, f, t, H, u, I, J, K, L, N, O, P, Q, R int32
	var S, T, U, V, W, X, Y, Z, aa, v, g, w, ab, x, e, h int32
	var i, ac, j, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap int32
	var aq, ar, as, at int32
	_, _, _, _ = V, X, ao, aq
	if l1 != 0 {
		goto g
	}
h:
	m.StepsLeft = b
	return
g:
	c = l1
	k = base.B2i32(l2 == 0)
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+44))
	n = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if n != 0 {
		goto j
	}
k:
	z = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	Fn15729(m, l0, z)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if o != 0 {
		goto l
	}
m:
	p = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if p != 0 {
		goto n
	}
o:
	q = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if q != 0 {
		goto p
	}
q:
	r = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if r != 0 {
		goto r
	}
s:
	s = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if s != 0 {
		goto t
	}
u:
	d = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if d == 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < G {
		goto v
	}
w:
	if l0 == 0 {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+364))
	if uint32(J) <= uint32(d) {
		goto e
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	if uint32(K) <= uint32(d) {
		goto x
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	if uint32(d) < uint32(N) {
		goto e
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	*(*int32)(unsafe.Add(a, uint32(d))) = O
	*(*int32)(unsafe.Add(a, uint32(l0)+344)) = d
b:
	v = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if v != 0 {
		goto y
	}
z:
	x = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if x != 0 {
		goto A
	}
B:
	if k != 0 {
		goto c
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+364))
	if uint32(ad) <= uint32(c) {
		goto f
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	if uint32(ae) <= uint32(c) {
		goto C
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	if uint32(c) < uint32(ag) {
		goto f
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	*(*int32)(unsafe.Add(a, uint32(c))) = ah
	*(*int32)(unsafe.Add(a, uint32(l0)+344)) = c
c:
	if l != 0 {
		c = l
		k = 0
		goto i
	}
	goto h
j:
	m.StepsLeft = b - 1
	Fn15505(m, l0, n)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y == 0 {
		goto k
	}
a:
	m.StepsLeft = b
	return
l:
	m.StepsLeft = b - 1
	Fn15328(m, l0, o)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto m
n:
	m.StepsLeft = b - 1
	Fn15505(m, l0, p)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto o
p:
	m.StepsLeft = b - 1
	Fn15328(m, l0, q)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto q
r:
	m.StepsLeft = b - 1
	Fn15505(m, l0, r)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto s
t:
	m.StepsLeft = b - 1
	Fn15328(m, l0, s)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto u
v:
	f = d + 12
	t = 0
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	Fn15732(m, l0, f)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	u = t + 1
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	if u < I {
		f = f + 24
		t = u
		goto D
	}
	goto w
d:
	R = *(*int32)(unsafe.Add(a, _consts[96]))
	if R != 0 {
		goto E
	}
F:
	Z = *(*int32)(unsafe.Add(a, _consts[97]))
	m.StepsLeft = b - 1
	m.T0[Z].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto b
e:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+536))
	if P == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn15327(m, l0, d)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto b
x:
	L = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	*(*int32)(unsafe.Add(a, uint32(d))) = L
	*(*int32)(unsafe.Add(a, uint32(l0)+352)) = d
	goto b
E:
	S = *(*int32)(unsafe.Add(a, _consts[98]))
	m.StepsLeft = b - 1
	T = m.T0[S].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = 13453036
	W = *(*int32)(unsafe.Add(a, _consts[99]))
	*(*int32)(unsafe.Add(a, _consts[99])) = W - T
	X = 13453072
	Y = *(*int32)(unsafe.Add(a, _consts[100]))
	*(*int32)(unsafe.Add(a, _consts[100])) = Y - 1
	goto F
y:
	g = v
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = *(*int32)(unsafe.Add(a, uint32(g)+36))
	m.StepsLeft = b - 1
	Fn15731(m, l0, g)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if w != 0 {
		g = w
		goto G
	}
	goto z
A:
	e = x
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)+32))
	if h != 0 {
		goto I
	}
	j = e
J:
	if j != 0 {
		e = j
		goto H
	}
	goto B
I:
	i = *(*int32)(unsafe.Add(a, uint32(e)+36))
	*(*int32)(unsafe.Add(a, uint32(h))) = i
	if i != 0 {
		goto K
	}
L:
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = 0
	ac = *(*int32)(unsafe.Add(a, uint32(c)+60))
	j = ac
	goto J
K:
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = h
	goto L
f:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+536))
	if ai != 0 {
		goto M
	}
	ak = *(*int32)(unsafe.Add(a, _consts[96]))
	if ak != 0 {
		goto N
	}
O:
	as = *(*int32)(unsafe.Add(a, _consts[97]))
	m.StepsLeft = b - 1
	m.T0[as].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto c
C:
	af = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	*(*int32)(unsafe.Add(a, uint32(l0)+352)) = c
	goto c
M:
	m.StepsLeft = b - 1
	Fn15327(m, l0, c)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto c
N:
	al = *(*int32)(unsafe.Add(a, _consts[98]))
	m.StepsLeft = b - 1
	am = m.T0[al].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = 13453036
	ap = *(*int32)(unsafe.Add(a, _consts[99]))
	*(*int32)(unsafe.Add(a, _consts[99])) = ap - am
	aq = 13453072
	ar = *(*int32)(unsafe.Add(a, _consts[100]))
	*(*int32)(unsafe.Add(a, _consts[100])) = ar - 1
	goto O
}
func Fn15731(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, f, g, l, h, n, i, o, j, p, k, q, c, r, s, t int32
	var u, v, w, x, y, z, A, B, C, D, E, F, G, H, d, I int32
	var J, K, L, N, O, P, Q, R, S, T, U, V, W, X, Y, Z int32
	var aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap int32
	var aq int32
	_, _, _, _, _, _ = C, E, U, W, al, an
	if l1 != 0 {
		goto j
	}
k:
	m.StepsLeft = b
	return
j:
	e = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if e != 0 {
		goto l
	}
m:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	if g != 0 {
		goto n
	}
o:
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if h != 0 {
		goto p
	}
q:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if i != 0 {
		goto r
	}
s:
	j = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if j != 0 {
		goto t
	}
u:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if k != 0 {
		goto v
	}
w:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if c == 0 {
		goto b
	}
	if l0 == 0 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+364))
	if uint32(r) <= uint32(c) {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	if uint32(s) <= uint32(c) {
		goto x
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	if uint32(c) < uint32(u) {
		goto e
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	*(*int32)(unsafe.Add(a, uint32(c))) = v
	*(*int32)(unsafe.Add(a, uint32(l0)+344)) = c
b:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if d != 0 {
		goto y
	}
z:
	if l0 == 0 {
		goto f
	}
c:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+364))
	if uint32(aa) <= uint32(l1) {
		goto g
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	if uint32(ab) <= uint32(l1) {
		goto A
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	if uint32(l1) < uint32(ad) {
		goto g
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	*(*int32)(unsafe.Add(a, uint32(l1))) = ae
	*(*int32)(unsafe.Add(a, uint32(l0)+344)) = l1
	m.StepsLeft = b
	return
l:
	f = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	*(*int32)(unsafe.Add(a, uint32(e))) = f
	if f != 0 {
		goto B
	}
C:
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = 0
	goto m
B:
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = e
	goto C
n:
	m.StepsLeft = b - 1
	Fn15328(m, l0, g)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		goto o
	}
a:
	m.StepsLeft = b
	return
p:
	m.StepsLeft = b - 1
	Fn15505(m, l0, h)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto q
r:
	m.StepsLeft = b - 1
	Fn15505(m, l0, i)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto s
t:
	m.StepsLeft = b - 1
	Fn15328(m, l0, j)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto u
v:
	m.StepsLeft = b - 1
	Fn15328(m, l0, k)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto w
d:
	y = *(*int32)(unsafe.Add(a, _consts[96]))
	if y != 0 {
		goto D
	}
E:
	G = *(*int32)(unsafe.Add(a, _consts[97]))
	m.StepsLeft = b - 1
	m.T0[G].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto b
e:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+536))
	if w == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn15327(m, l0, c)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto b
x:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	*(*int32)(unsafe.Add(a, uint32(c))) = t
	*(*int32)(unsafe.Add(a, uint32(l0)+352)) = c
	goto b
D:
	z = *(*int32)(unsafe.Add(a, _consts[98]))
	m.StepsLeft = b - 1
	A = m.T0[z].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = 13453036
	D = *(*int32)(unsafe.Add(a, _consts[99]))
	*(*int32)(unsafe.Add(a, _consts[99])) = D - A
	E = 13453072
	F = *(*int32)(unsafe.Add(a, _consts[100]))
	*(*int32)(unsafe.Add(a, _consts[100])) = F - 1
	goto E
f:
	ah = *(*int32)(unsafe.Add(a, _consts[96]))
	if ah != 0 {
		goto F
	}
G:
	ap = *(*int32)(unsafe.Add(a, _consts[97]))
	m.StepsLeft = b - 1
	m.T0[ap].(func(*base.Module, int32))(m, l1)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto k
y:
	if l0 == 0 {
		goto h
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+364))
	if uint32(I) <= uint32(d) {
		goto i
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	if uint32(J) <= uint32(d) {
		goto H
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	if uint32(d) < uint32(L) {
		goto i
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	*(*int32)(unsafe.Add(a, uint32(d))) = N
	*(*int32)(unsafe.Add(a, uint32(l0)+344)) = d
	goto c
h:
	Q = *(*int32)(unsafe.Add(a, _consts[96]))
	if Q != 0 {
		goto I
	}
J:
	Y = *(*int32)(unsafe.Add(a, _consts[97]))
	m.StepsLeft = b - 1
	m.T0[Y].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto z
i:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+536))
	if O == 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn15327(m, l0, d)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto c
H:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	*(*int32)(unsafe.Add(a, uint32(d))) = K
	*(*int32)(unsafe.Add(a, uint32(l0)+352)) = d
	goto c
I:
	R = *(*int32)(unsafe.Add(a, _consts[98]))
	m.StepsLeft = b - 1
	S = m.T0[R].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = 13453036
	V = *(*int32)(unsafe.Add(a, _consts[99]))
	*(*int32)(unsafe.Add(a, _consts[99])) = V - S
	W = 13453072
	X = *(*int32)(unsafe.Add(a, _consts[100]))
	*(*int32)(unsafe.Add(a, _consts[100])) = X - 1
	goto J
g:
	af = *(*int32)(unsafe.Add(a, uint32(l0)+536))
	if af == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn15327(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	m.StepsLeft = b
	return
A:
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	*(*int32)(unsafe.Add(a, uint32(l1))) = ac
	*(*int32)(unsafe.Add(a, uint32(l0)+352)) = l1
	m.StepsLeft = b
	return
F:
	ai = *(*int32)(unsafe.Add(a, _consts[98]))
	m.StepsLeft = b - 1
	aj = m.T0[ai].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = 13453036
	am = *(*int32)(unsafe.Add(a, _consts[99]))
	*(*int32)(unsafe.Add(a, _consts[99])) = am - aj
	an = 13453072
	ao = *(*int32)(unsafe.Add(a, _consts[100]))
	*(*int32)(unsafe.Add(a, _consts[100])) = ao - 1
	goto G
}
func Fn15732(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, f, e, g, c, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w, x, y int32
	_, _ = t, v
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if d != 0 {
		goto d
	}
e:
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if e != 0 {
		goto f
	}
g:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if c != 0 {
		goto h
	}
i:
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	Fn15505(m, l0, d)
	a = m.M
	b = m.StepsLeft
	f = m.ExcPending
	if f == 0 {
		goto e
	}
a:
	m.StepsLeft = b
	return
f:
	m.StepsLeft = b - 1
	Fn15730(m, l0, e, 1)
	a = m.M
	b = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	goto g
h:
	if l0 == 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+364))
	if uint32(h) <= uint32(c) {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	if uint32(i) <= uint32(c) {
		goto j
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	if uint32(c) < uint32(k) {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	*(*int32)(unsafe.Add(a, uint32(l0)+344)) = c
	m.StepsLeft = b
	return
b:
	p = *(*int32)(unsafe.Add(a, _consts[96]))
	if p != 0 {
		goto k
	}
l:
	x = *(*int32)(unsafe.Add(a, _consts[97]))
	m.StepsLeft = b - 1
	m.T0[x].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto i
c:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+536))
	if n == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn15327(m, l0, c)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = b
	return
j:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	*(*int32)(unsafe.Add(a, uint32(c))) = j
	*(*int32)(unsafe.Add(a, uint32(l0)+352)) = c
	m.StepsLeft = b
	return
k:
	q = *(*int32)(unsafe.Add(a, _consts[98]))
	m.StepsLeft = b - 1
	r = m.T0[q].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = 13453036
	u = *(*int32)(unsafe.Add(a, _consts[99]))
	*(*int32)(unsafe.Add(a, _consts[99])) = u - r
	v = 13453072
	w = *(*int32)(unsafe.Add(a, _consts[100]))
	*(*int32)(unsafe.Add(a, _consts[100])) = w - 1
	goto l
}
func Fn15835(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var N, O, il, dx, dy, bh, ah, ai, dz, bi, dA, dB, t, u, P, bj int64
	var bk, dC, aj, bl, dD, bm, bn, bo, dE, ak, bp, dF, bq, dG, dH, dI int64
	var al, am, br, dJ, dK, dL, an, dM, dN, dO, ao, x, dP, im, in, dQ int64
	var dR, dS, dT, dU, dV int64
	var io, j, e, s, dW, ip, dX, bs, dY, dZ, iq, d0, ir, is, it, iu int32
	var ap, iv, bt, iw, ix, iy, iz, y, iA, d1, bu, bv, bw, iB, T, d2 int32
	var bx, aq, d3, iC, iD, iE, iF, iG, iH, iI, iJ, iK, iL, ar, d4, by int32
	var iM, iN, iO, d5, U, bz, iP, d6, bA, d7, bB, iQ, d8, iR, d9, ea int32
	var iS, iT, as, eb, iU, ec, iV, iW, iX, ed, bC, ee, iY, bD, iZ, V int32
	var n, i0, i1, i2, bE, i3, i4, at, i5, i6, ef, i7, au, i8, eg, i9 int32
	var ja, v, jb, jc, jd, eh, av, je, ei, ej, aw, jf, ek, o, el, em int32
	var jg, Q, z, ax, en, eo, jh, ay, ji, ep, eq, jj, jk, bF, bG, bH int32
	var er, jl, jm, jn, jo, es, et, eu, ev, jp, ew, jq, bI, ex, jr, js int32
	var bJ, ey, bK, ez, eA, p, eB, jt, ju, jv, bL, eC, jw, jx, jy, eD int32
	var jz, jA, eE, bM, eF, eG, eH, eI, J, l, eJ, eK, eL, az, eM, jB int32
	var jC, eN, eO, aA, bN, jD, jE, aB, jF, jG, eP, jH, jI, jJ, bO, bP int32
	var bQ, eQ, jK, jL, eR, eS, aC, eT, jM, jN, jO, jP, eU, eV, eW, R int32
	var W, jQ, eX, eY, aD, jR, jS, eZ, jT, jU, jV, bR, bS, bT, e0, jW int32
	var jX, e1, e2, jY, e3, jZ, j0, j1, j2, j3, j4, e4, e5, j5, e6, aE int32
	var bU, bV, bW, bX, w, A, bY, bZ, aF, b0, e7, j6, e8, aG, b1, b2 int32
	var e9, fa, j7, j8, j9, b3, fb, fc, ka, kb, fd, fe, X, b4, K, b5 int32
	var ff, fg, kc, kd, fh, b6, b7, fi, fj, fk, ke, fl, b8, kf, fm, kg int32
	var aH, b9, fn, ca, fo, kh, ki, cb, fp, aI, kj, kk, fq, fr, cc, cd int32
	var ce, cf, cg, ch, ci, cj, ck, kl, fs, ft, fu, fv, fw, fx, fy, fz int32
	var fA, f, cl, cm, fB, Y, d, c, g, cn, co, km, cp, fC, fD, kn int32
	var L, fE, ko, kp, kq, kr, fF, ks, kt, ku, fG, kv, fH, kw, aJ, cq int32
	var aK, aL, fI, kx, fJ, ky, Z, cr, kz, cs, kA, kB, aa, kC, kD, kE int32
	var kF, kG, fK, kH, kI, kJ, q, kK, kL, kM, kN, aM, fL, fM, kO, ab int32
	var fN, ct, fO, fP, cu, B, kP, kQ, kR, kS, kT, kU, kV, kW, cv, cw int32
	var fQ, fR, cx, fS, fT, kX, fU, fV, cy, kY, aN, fW, fX, fY, cz, fZ int32
	var f0, f1, cA, kZ, f2, f3, S, f4, aO, k0, cB, f5, aP, aQ, f6, f7 int32
	var f8, f9, k1, ga, gb, k2, gc, cC, cD, gd, ge, gf, k3, gg, gh, aR int32
	var gi, gj, gk, cE, gl, gm, gn, cF, k4, cG, gp, k5, gq, k6, k7, k8 int32
	var gr, k9, i, la, lb, gs, lc, gt, ld, ac, cH, cI, gu, cJ, le, lf int32
	var lg, lh, li, aS, lj, lk, gv, cK, ll, lm, ln, C, lo, gw, lp, cL int32
	var lq, lr, gx, ls, lt, lu, lv, lw, gy, lx, ly, lz, lA, lB, gz, lC int32
	var gA, lD, lE, lF, lG, lH, lI, lJ, lK, lL, lM, lN, lO, lP, lQ, lR int32
	var gB, lS, lT, gC, lU, r, ad, gD, aT, gE, lV, cM, gF, lW, cN, gG int32
	var gH, gI, gJ, lX, cO, gK, lY, cP, gL, h, lZ, l5, l6, l7, l8, gM int32
	var l9, gN, ma, gO, gP, ae, mb, gQ, mc, af, gR, D, cQ, aU, gS, aV int32
	var gT, md, gU, gV, gW, gX, gY, E, gZ, me, mf, g0, mg, mh, g1, g2 int32
	var aW, mi, cR, mj, mk, ml, cS, cT, mm, mn, g3, g4, mo, g5, mp, g6 int32
	var mq, cU, cV, g7, cW, aX, g8, g9, mr, ms, cX, ha, hb, aY, mt, cY int32
	var mu, hc, mv, cZ, mw, c0, aZ, hd, he, F, a0, c1, a1, hf, a2, hg int32
	var mx, hh, hi, hj, hk, hl, G, hm, my, mz, hn, mA, mB, ho, hp, a3 int32
	var mC, c2, mD, mE, mF, c3, c4, mG, mH, hq, hr, mI, hs, mJ, ht, mK int32
	var c5, c6, hu, c7, a4, hv, hw, mL, mM, c8, hx, hy, a5, mN, c9, mO int32
	var mP, da, mQ, a6, hz, hA, mR, hB, a7, a8, db, hC, hD, H, a9, dc int32
	var ba, hE, bb, hF, mS, hG, hH, hI, hJ, hK, I, hL, mT, mU, hM, mV int32
	var mW, hN, hO, bc, mX, dd, mY, mZ, m0, de, df, m1, m2, hP, hQ, m3 int32
	var hR, m4, hS, m5, dg, dh, hT, di, bd, hU, hV, m6, m7, dj, hW, hX int32
	var be, m8, dk, m9, na, dl, nb, bf, hY, dm, hZ, nc, dn, do, h0, dp int32
	var h1, h2, h3, nd, ne, h4, h5, nf, ng, dq, nh, ni, h6, nj, nk, h7 int32
	var nl, nm, nn, no, np, nq, h8, nr, ns, nt, nu, nv, nw, nx, ny, nz int32
	var nA, nB, nC, h9, nD, nE, nF, nG, nH, nI, nJ, nK, nL, nM, nN, nO int32
	var nP, ia, nQ, ib, nR, ic, id, ag, nS, ie, ig, nT, ih, dr, ii, ds int32
	var dt, du, bg, ij, dv, dw, nU, nV, nW, ik, nX, nY, k int32
	_, _, _, _, _, _, _, _, _, _, _ = ks, la, lh, ll, lu, lG, lJ, lL, lS, mc, nF
	N = 0
	io = m.G0
	j = io - 240
	m.G0 = j
	if l2|l4 == 0 {
		k = j
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+268))
	if e == 0 {
		k = j
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	if l4 == 0 {
		goto R
	}
	ix = int32(*(*uint8)(unsafe.Add(a, uint32(s)+201)))
	if ix != 0 {
		goto o
	}
	y = s + 201
d:
	if l3&65536 == 0 {
		goto p
	}
	iA = *(*int32)(unsafe.Add(a, uint32(e)+28))
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = iA | 65536
	d1 = int32(*(*int16)(unsafe.Add(a, uint32(e)+34)))
	if d1 <= 0 {
		goto p
	}
	bu = 10
	bv = d1
	bw = 0
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iB = *(*int32)(unsafe.Add(a, uint32(e)+4))
	T = iB + bu
	d2 = T - 6
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(d2))))
	switch int32(uint32(bx) >> 4) {
	case 0:
		goto T
	case 1:
		goto U
	default:
	}
V:
	iH = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if base.B2i32(iH&1 == 0)|bx&15 != 0 {
		ar = bv
		goto q
	}
	iI = int32(*(*int16)(unsafe.Add(a, uint32(e)+32)))
	if bw == iI {
		ar = bv
		goto q
	}
	iJ = bx | 2
	*(*uint8)(unsafe.Add(a, uint32(d2))) = uint8(iJ)
	iK = *(*int32)(unsafe.Add(a, uint32(e)+28))
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = iK | 2048
	iL = int32(*(*uint16)(unsafe.Add(a, uint32(e)+34)))
	ar = iL
q:
	d4 = bw + 1
	if d4 < base.I32_extend16_s(ar) {
		bu = bu + 12
		bv = ar
		bw = d4
		goto S
	}
p:
	if l3&128 != 0 {
		goto W
	}
	f = l0
	cl = l1
	cm = l2
	fB = l3
	Y = l4
	d = e
	c = j
	g = s
	cn = y
	dB = N
X:
	co = *(*int32)(unsafe.Add(a, uint32(d)+60))
	if co == 0 {
		goto Y
	}
	km = *(*int32)(unsafe.Add(a, uint32(g)+16))
	cp = km + 12
	fC = -1
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fD = fC + 1
	kn = *(*int32)(unsafe.Add(a, uint32(cp)))
	if co != kn {
		cp = cp + 16
		fC = fD
		goto Z
	}
	L = fD
aa:
	fE = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if fE == 0 {
		goto r
	}
	t = 0
	*(*int64)(unsafe.Add(a, uint32(c)+168)) = t
	*(*int64)(unsafe.Add(a, uint32(c)+144)) = t
	*(*int64)(unsafe.Add(a, uint32(c)+160)) = t
	*(*int64)(unsafe.Add(a, uint32(c)+212)) = t
	*(*int64)(unsafe.Add(a, uint32(c)+220)) = t
	*(*int64)(unsafe.Add(a, uint32(c)+228)) = t
	*(*int32)(unsafe.Add(a, uint32(c)+236)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+192)) = t
	*(*int64)(unsafe.Add(a, uint32(c)+184)) = t
	*(*int64)(unsafe.Add(a, uint32(c)+176)) = t
	*(*int64)(unsafe.Add(a, uint32(c)+152)) = t
	*(*int32)(unsafe.Add(a, uint32(c)+168)) = -1
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = d
	ko = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = ko
	kp = *(*int32)(unsafe.Add(a, uint32(f)))
	kq = *(*int32)(unsafe.Add(a, uint32(kp)+16))
	kr = *(*int32)(unsafe.Add(a, uint32(kq)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+204)) = f
	if co == kr {
		goto ab
	}
	fF = 327684
ac:
	*(*int32)(unsafe.Add(a, uint32(c)+228)) = fF
	*(*int32)(unsafe.Add(a, uint32(c)+208)) = c + 144
	m.StepsLeft = b - 1
	ks = Fn15908(m, c+204, fE)
	a = m.M
	b = m.StepsLeft
	kt = m.ExcPending
	if kt != 0 {
		goto a
	}
	ku = *(*int32)(unsafe.Add(a, uint32(f)+40))
	if ku == 0 {
		goto r
	}
	fG = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if fG != 0 {
		goto ad
	}
ae:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 0
r:
	fH = int32(*(*int16)(unsafe.Add(a, uint32(d)+34)))
	kw = int32(*(*uint8)(unsafe.Add(a, uint32(d)+28)))
	if kw&96 == 0 {
		ab = fH
		goto s
	}
	if 0 < fH {
		goto af
	}
ag:
	m.StepsLeft = b - 1
	Fn15384(m, f, 8575011, 0)
	a = m.M
	b = m.StepsLeft
	kO = m.ExcPending
	if kO != 0 {
		goto a
	}
	k = c
b:
	m.G0 = k + 240
	m.StepsLeft = b
	return
ah:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = bt
	if bt != 1 {
		y = ap
		goto d
	}
	iz = *(*int32)(unsafe.Add(a, uint32(e)+28))
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = iz | 1
	y = ap
	goto d
o:
	m.StepsLeft = b - 1
	Fn15384(m, l0, 8986334, 0)
	a = m.M
	b = m.StepsLeft
	iy = m.ExcPending
	if iy != 0 {
		goto a
	}
	k = j
	goto b
R:
	dW = *(*int32)(unsafe.Add(a, uint32(s)+16))
	ip = *(*int32)(unsafe.Add(a, uint32(e)))
	dX = *(*int32)(unsafe.Add(a, uint32(e)+60))
	if dX == 0 {
		goto ai
	}
	bs = dW + 12
	dY = -1
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dZ = dY + 1
	iq = *(*int32)(unsafe.Add(a, uint32(bs)))
	if dX != iq {
		bs = bs + 16
		dY = dZ
		goto aj
	}
	d0 = dZ
ak:
	ir = *(*int32)(unsafe.Add(a, uint32(dW+d0<<4)))
	m.StepsLeft = b - 1
	is = Fn15907(m, s, ip, ir)
	a = m.M
	b = m.StepsLeft
	it = m.ExcPending
	if it != 0 {
		goto a
	}
	if is != 0 {
		goto al
	}
am:
	ap = s + 201
	iv = int32(*(*uint8)(unsafe.Add(a, uint32(s)+201)))
	if iv == 0 {
		y = ap
		goto d
	}
	bt = *(*int32)(unsafe.Add(a, uint32(s)+196))
	iw = int32(*(*uint8)(unsafe.Add(a, uint32(e)+43)))
	if iw == 0 {
		goto ah
	}
	if bt != 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = 0
	y = ap
	goto d
ai:
	d0 = -32768
	goto ak
a:
	m.StepsLeft = b
	return
al:
	iu = *(*int32)(unsafe.Add(a, uint32(e)+28))
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = iu | 4096
	goto am
U:
	iG = 65
	*(*uint8)(unsafe.Add(a, uint32(T-5))) = uint8(iG)
	goto V
T:
	aq = *(*int32)(unsafe.Add(a, uint32(T-10)))
	d3 = *(*int32)(unsafe.Add(a, uint32(e)))
	iC = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if iC&4 != 0 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(j)+116)) = aq
	*(*int32)(unsafe.Add(a, uint32(j)+112)) = d3
	m.StepsLeft = b - 1
	Fn15384(m, l0, 8504324, j+112)
	a = m.M
	b = m.StepsLeft
	iF = m.ExcPending
	if iF != 0 {
		goto a
	}
	k = j
	goto b
an:
	m.StepsLeft = b - 1
	iD = Fn17670(m, aq)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(j)+132)) = aq
	*(*int32)(unsafe.Add(a, uint32(j)+128)) = d3
	*(*int32)(unsafe.Add(a, uint32(j)+136)) = aq + iD + 1
	m.StepsLeft = b - 1
	Fn15384(m, l0, 8932799, j+128)
	a = m.M
	b = m.StepsLeft
	iE = m.ExcPending
	if iE != 0 {
		goto a
	}
	k = j
	goto b
W:
	by = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if by&8 != 0 {
		goto ao
	}
	if by&4 == 0 {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = by | 640
	d5 = 0
	U = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bz = *(*int32)(unsafe.Add(a, uint32(l0)))
	iP = int32(*(*uint8)(unsafe.Add(a, uint32(bz)+202)))
	if iP&6 == d5 {
		goto aq
	}
ar:
	ec = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	if ec != 0 {
		goto as
	}
at:
	bC = 0
	ee = int32(*(*int16)(unsafe.Add(a, uint32(e)+32)))
	if bC <= ee {
		goto au
	}
	ej = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if ej == 0 {
		o = bC
		goto t
	}
	aw = ej
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jf = int32(*(*uint16)(unsafe.Add(a, uint32(aw)+55)))
	if jf&3 == 2 {
		goto aw
	}
	ek = *(*int32)(unsafe.Add(a, uint32(aw)+20))
	if ek != 0 {
		aw = ek
		goto av
	}
	o = bC
t:
	el = 1
	em = int32(*(*uint16)(unsafe.Add(a, uint32(o)+50)))
	if 2 <= uint32(em) {
		goto ax
	}
	eA = el
ay:
	*(*uint16)(unsafe.Add(a, uint32(o)+50)) = uint16(eA)
	p = o
i:
	eB = int32(*(*uint16)(unsafe.Add(a, uint32(p)+55)))
	jt = eB | 32
	*(*uint16)(unsafe.Add(a, uint32(p)+55)) = uint16(jt)
	ju = int32(*(*uint8)(unsafe.Add(a, uint32(bz)+202)))
	if ju&6 == 0 {
		goto az
	}
aA:
	bL = int32(*(*uint16)(unsafe.Add(a, uint32(p)+50)))
	*(*uint16)(unsafe.Add(a, uint32(p)+52)) = uint16(bL)
	if U == 0 {
		goto u
	}
	eC = *(*int32)(unsafe.Add(a, uint32(p)+44))
	if eC == 0 {
		goto u
	}
	jw = *(*int32)(unsafe.Add(a, uint32(U)))
	jx = int32(*(*uint8)(unsafe.Add(a, uint32(jw)+83)))
	if jx != 0 {
		goto aB
	}
	jy = *(*int32)(unsafe.Add(a, uint32(U)+104))
	eD = jy + eC*20
aC:
	jz = 9
	*(*uint8)(unsafe.Add(a, uint32(eD))) = uint8(jz)
u:
	jA = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(p)+44)) = jA
	eE = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if eE != 0 {
		goto aD
	}
	aE = l0
	bU = l1
	bV = l2
	bW = l3
	bX = l4
	w = p
	A = e
	bY = j
	bZ = s
	aF = bL
	b0 = y
	dy = N
	bh = N
aE:
	e7 = int32(*(*int16)(unsafe.Add(a, uint32(A)+34)))
	if e7 <= 0 {
		goto aF
	}
	j6 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	e8 = 0
	aG = e8
	b1 = e8
aG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b2 = j6
	e9 = aF + 1
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fa = e9 - 1
	if 0 < fa {
		goto aI
	}
	j8 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	j9 = int32(*(*uint8)(unsafe.Add(a, uint32(j8+aG*12)+10)))
	b3 = b1 + base.B2i32(j9&32 == 0)
aJ:
	fb = aG + 1
	if fb != e7 {
		aG = fb
		b1 = b3
		goto aG
	}
	fc = b3
aK:
	m.StepsLeft = b - 1
	ka = Fn16100(m, aE, w, fc+aF)
	a = m.M
	b = m.StepsLeft
	kb = m.ExcPending
	if kb != 0 {
		goto a
	}
	if ka != 0 {
		cc = aE
		cd = bU
		ce = bV
		cf = bW
		cg = bX
		ch = A
		ci = bY
		cj = bZ
		ck = b0
		bi = bh
		goto v
	}
	fd = int32(*(*int16)(unsafe.Add(a, uint32(A)+34)))
	if 0 < fd {
		goto aL
	}
aM:
	ca = int32(*(*uint16)(unsafe.Add(a, uint32(w)+52)))
	if ca != 0 {
		goto aN
	}
	dz = -1
aO:
	*(*int64)(unsafe.Add(a, uint32(w)+64)) = dz
	cc = aE
	cd = bU
	ce = bV
	cf = bW
	cg = bX
	ch = A
	ci = bY
	cj = bZ
	ck = b0
	bi = bh
v:
	fs = cc
	ft = cd
	fu = ce
	fv = cf
	fw = cg
	fx = ch
	fy = ci
	fz = cj
	fA = ck
	dA = bi
aP:
	f = fs
	cl = ft
	cm = fu
	fB = fv
	Y = fw
	d = fx
	c = fy
	g = fz
	cn = fA
	dB = dA
	goto X
ao:
	m.StepsLeft = b - 1
	Fn15384(m, l0, 8495392, 0)
	a = m.M
	b = m.StepsLeft
	iM = m.ExcPending
	if iM != 0 {
		goto a
	}
	k = j
	goto b
ap:
	iN = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(j)+96)) = iN
	m.StepsLeft = b - 1
	Fn15384(m, l0, 8508333, j+96)
	a = m.M
	b = m.StepsLeft
	iO = m.ExcPending
	if iO != 0 {
		goto a
	}
	k = j
	goto b
aq:
	d6 = int32(*(*int16)(unsafe.Add(a, uint32(e)+34)))
	if 0 < d6 {
		goto aQ
	}
aR:
	iU = *(*int32)(unsafe.Add(a, uint32(e)+28))
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = iU | 2048
	goto ar
aQ:
	bA = 10
	d7 = d5
	bB = d6
aS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iQ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	d8 = iQ + bA
	iR = int32(*(*uint8)(unsafe.Add(a, uint32(d8))))
	if iR&1 == 0 {
		as = bB
		goto w
	}
	d9 = d8 - 6
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(d9))))
	if ea&15 != 0 {
		as = bB
		goto w
	}
	iS = ea | 2
	*(*uint8)(unsafe.Add(a, uint32(d9))) = uint8(iS)
	iT = int32(*(*uint16)(unsafe.Add(a, uint32(e)+34)))
	as = iT
w:
	eb = d7 + 1
	if eb < base.I32_extend16_s(as) {
		bA = bA + 12
		d7 = eb
		bB = as
		goto aS
	}
	goto aR
as:
	iV = *(*int32)(unsafe.Add(a, uint32(U)))
	iW = int32(*(*uint8)(unsafe.Add(a, uint32(iV)+83)))
	if iW != 0 {
		goto aT
	}
	iX = *(*int32)(unsafe.Add(a, uint32(U)+104))
	ed = iX + ec*20
aU:
	*(*int32)(unsafe.Add(a, uint32(ed)+12)) = 2
	goto at
aT:
	ed = 13453448
	goto aU
x:
	kl = *(*int32)(unsafe.Add(a, uint32(e)+28))
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = kl & -129
	fs = l0
	ft = l1
	fu = l2
	fv = l3
	fw = l4
	fx = e
	fy = j
	fz = s
	fA = y
	dA = N
	goto aP
au:
	iY = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bD = *(*int32)(unsafe.Add(a, uint32(iY+ee*12)))
	if bD != 0 {
		goto aV
	}
	V = 0
aW:
	m.StepsLeft = b - 1
	n = Fn15347(m, bz, base.I64_extend_i32_u(V+53))
	a = m.M
	b = m.StepsLeft
	i0 = m.ExcPending
	if i0 != 0 {
		goto a
	}
	if n != 0 {
		goto aX
	}
aY:
	i4 = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	at = Fn15860(m, i4, n)
	a = m.M
	b = m.StepsLeft
	i5 = m.ExcPending
	if i5 != 0 {
		goto a
	}
	if at == 0 {
		goto x
	}
	i6 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+242)))
	if uint32(i6) < 2 {
		goto j
	}
	ef = *(*int32)(unsafe.Add(a, uint32(l0)+300))
	if ef == 0 {
		goto j
	}
	i7 = *(*int32)(unsafe.Add(a, uint32(at)+8))
	au = ef
aZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(au)))
	if e+32 == i8 {
		goto a0
	}
	eg = *(*int32)(unsafe.Add(a, uint32(au)+12))
	if eg != 0 {
		au = eg
		goto aZ
	}
j:
	i9 = 65535
	*(*uint16)(unsafe.Add(a, uint32(e)+32)) = uint16(i9)
	ja = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+240)))
	*(*uint8)(unsafe.Add(a, uint32(at)+16)) = uint8(ja)
	v = 0
	jb = int32(*(*uint8)(unsafe.Add(a, uint32(e)+42)))
	m.StepsLeft = b - 1
	Fn15842(m, l0, v, v, v, at, jb, v, v, v, v, 2)
	a = m.M
	b = m.StepsLeft
	jc = m.ExcPending
	if jc != 0 {
		goto a
	}
	jd = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if jd != 0 {
		goto x
	}
	eh = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if eh == 0 {
		p = v
		goto i
	}
	av = eh
a1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	je = int32(*(*uint16)(unsafe.Add(a, uint32(av)+55)))
	if je&3 == 2 {
		goto a2
	}
	ei = *(*int32)(unsafe.Add(a, uint32(av)+20))
	if ei != 0 {
		av = ei
		goto a1
	}
	p = v
	goto i
aV:
	m.StepsLeft = b - 1
	iZ = Fn17670(m, bD)
	a = m.M
	b = m.StepsLeft
	V = iZ & 1073741823
	goto aW
aX:
	O = 0
	*(*int64)(unsafe.Add(a, uint32(n)+32)) = O
	*(*int64)(unsafe.Add(a, uint32(n))) = O
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(n)+48)) = 0
	*(*int64)(unsafe.Add(a, uint32(n)+40)) = O
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = O
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = O
	i1 = 65535
	*(*uint16)(unsafe.Add(a, uint32(n)+34)) = uint16(i1)
	i2 = 60
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(i2)
	bE = n + 52
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = bE
	if V != 0 {
		goto a3
	}
a4:
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = 1
	i3 = 0
	*(*uint8)(unsafe.Add(a, uint32(V+bE))) = uint8(i3)
	goto aY
a3:
	base.MemoryCopy(m, bE, bD, V)
	goto a4
a0:
	*(*int32)(unsafe.Add(a, uint32(au))) = i7
	goto j
a2:
	p = av
	goto i
aw:
	o = aw
	goto t
ax:
	jg = *(*int32)(unsafe.Add(a, uint32(o)+4))
	Q = 1
	z = el
	ax = jg
	en = em
a5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eo = Q << 1
	if 0 < z {
		goto a6
	}
a7:
	eu = *(*int32)(unsafe.Add(a, uint32(o)+32))
	ev = 2
	jp = *(*int32)(unsafe.Add(a, uint32(eu+Q<<(uint(ev)%32))))
	*(*int32)(unsafe.Add(a, uint32(eu+z<<(uint(ev)%32)))) = jp
	ew = *(*int32)(unsafe.Add(a, uint32(o)+28))
	jq = int32(*(*uint8)(unsafe.Add(a, uint32(ew+Q))))
	*(*uint8)(unsafe.Add(a, uint32(ew+z))) = uint8(jq)
	bI = *(*int32)(unsafe.Add(a, uint32(o)+4))
	ex = 1
	jr = int32(*(*uint16)(unsafe.Add(a, uint32(bI+eo))))
	*(*uint16)(unsafe.Add(a, uint32(bI+z<<(uint(ex)%32)))) = uint16(jr)
	js = int32(*(*uint16)(unsafe.Add(a, uint32(o)+50)))
	bJ = z + ex
	ey = bI
	bK = js
a8:
	ez = Q + 1
	if uint32(ez) < uint32(bK&65535) {
		Q = ez
		z = bJ
		ax = ey
		en = bK
		goto a5
	}
	eA = bJ
	goto ay
a6:
	jh = int32(*(*uint16)(unsafe.Add(a, uint32(ax+eo))))
	ay = 0
a9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ji = int32(*(*uint16)(unsafe.Add(a, uint32(ax+ay<<1))))
	if ji != jh {
		goto y
	}
	ep = *(*int32)(unsafe.Add(a, uint32(o)+32))
	eq = 2
	jj = *(*int32)(unsafe.Add(a, uint32(ep+Q<<(uint(eq)%32))))
	jk = *(*int32)(unsafe.Add(a, uint32(ep+ay<<(uint(eq)%32))))
	bF = jj
	bG = jk
ba:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(bG))))
	er = int32(*(*uint8)(unsafe.Add(a, uint32(bF))))
	if bH == er {
		goto bb
	}
	jn = int32(*(*uint8)(unsafe.Add(a, uint32(bH)+uint32(_consts[103]))))
	jo = int32(*(*uint8)(unsafe.Add(a, uint32(er)+uint32(_consts[103]))))
	if jn != jo {
		goto y
	}
bc:
	es = 1
	bF = bF + es
	bG = bG + es
	goto ba
y:
	et = ay + 1
	if et != z {
		ay = et
		goto a9
	}
	goto a7
bb:
	if bH != 0 {
		goto bc
	}
	jl = int32(*(*uint16)(unsafe.Add(a, uint32(o)+52)))
	jm = jl - 1
	*(*uint16)(unsafe.Add(a, uint32(o)+52)) = uint16(jm)
	bJ = z
	ey = ax
	bK = en
	goto a8
az:
	jv = eB | 40
	*(*uint16)(unsafe.Add(a, uint32(p)+55)) = uint16(jv)
	goto aA
aB:
	eD = 13453448
	goto aC
aD:
	bM = l0
	eF = l1
	eG = l2
	eH = l3
	eI = l4
	J = p
	l = eE
	eJ = e
	eK = j
	eL = s
	az = bL
	eM = y
	il = N
	dx = N
bd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jB = int32(*(*uint16)(unsafe.Add(a, uint32(l)+55)))
	if jB&3 == 2 {
		goto z
	}
	if az != 0 {
		goto be
	}
bf:
	jM = int32(*(*uint16)(unsafe.Add(a, uint32(l)+50)))
	*(*uint16)(unsafe.Add(a, uint32(l)+52)) = uint16(jM)
z:
	e6 = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if e6 != 0 {
		l = e6
		goto bd
	}
	aE = bM
	bU = eF
	bV = eG
	bW = eH
	bX = eI
	w = J
	A = eJ
	bY = eK
	bZ = eL
	aF = az
	b0 = eM
	dy = il
	bh = dx
	goto aE
bg:
	jN = int32(*(*uint16)(unsafe.Add(a, uint32(l)+50)))
	m.StepsLeft = b - 1
	jO = Fn16100(m, bM, l, aC+jN)
	a = m.M
	b = m.StepsLeft
	jP = m.ExcPending
	if jP != 0 {
		goto a
	}
	if jO != 0 {
		cc = bM
		cd = eF
		ce = eG
		cf = eH
		cg = eI
		ch = eJ
		ci = eK
		cj = eL
		ck = eM
		bi = dx
		goto v
	}
	eU = *(*int32)(unsafe.Add(a, uint32(l)+4))
	eV = int32(*(*uint16)(unsafe.Add(a, uint32(l)+50)))
	eW = eV
	R = 0
	W = eV
bh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jQ = *(*int32)(unsafe.Add(a, uint32(J)+4))
	eX = int32(*(*uint16)(unsafe.Add(a, uint32(jQ+R<<1))))
	eY = eW & 65535
	if eY != 0 {
		goto bi
	}
bj:
	jY = *(*int32)(unsafe.Add(a, uint32(l)+32))
	e3 = 2
	jZ = *(*int32)(unsafe.Add(a, uint32(J)+32))
	j0 = *(*int32)(unsafe.Add(a, uint32(jZ+R<<(uint(e3)%32))))
	*(*int32)(unsafe.Add(a, uint32(jY+W<<(uint(e3)%32)))) = j0
	*(*uint16)(unsafe.Add(a, uint32(eU+W<<1))) = uint16(eX)
	j1 = *(*int32)(unsafe.Add(a, uint32(J)+28))
	j2 = int32(*(*uint8)(unsafe.Add(a, uint32(j1+R))))
	if j2 != 0 {
		goto bk
	}
bl:
	e4 = W + 1
bm:
	e5 = R + 1
	if e5 == az {
		goto z
	}
	j5 = int32(*(*uint16)(unsafe.Add(a, uint32(l)+50)))
	eW = j5
	R = e5
	W = e4
	goto bh
be:
	jC = *(*int32)(unsafe.Add(a, uint32(J)+4))
	eN = int32(*(*uint16)(unsafe.Add(a, uint32(l)+50)))
	eO = 0
	aA = eO
	bN = eO
bn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if eN != 0 {
		goto bo
	}
bp:
	aC = bN + 1
bq:
	eT = aA + 1
	if eT != az {
		aA = eT
		bN = aC
		goto bn
	}
	if aC != 0 {
		goto bg
	}
	goto bf
bo:
	jD = *(*int32)(unsafe.Add(a, uint32(l)+4))
	jE = int32(*(*uint16)(unsafe.Add(a, uint32(jC+aA<<1))))
	aB = 0
br:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jF = int32(*(*uint16)(unsafe.Add(a, uint32(jD+aB<<1))))
	if jF != jE {
		goto A
	}
	jG = *(*int32)(unsafe.Add(a, uint32(J)+32))
	eP = 2
	jH = *(*int32)(unsafe.Add(a, uint32(jG+aA<<(uint(eP)%32))))
	jI = *(*int32)(unsafe.Add(a, uint32(l)+32))
	jJ = *(*int32)(unsafe.Add(a, uint32(jI+aB<<(uint(eP)%32))))
	bO = jH
	bP = jJ
bs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(bP))))
	eQ = int32(*(*uint8)(unsafe.Add(a, uint32(bO))))
	if bQ == eQ {
		goto bt
	}
	jK = int32(*(*uint8)(unsafe.Add(a, uint32(bQ)+uint32(_consts[103]))))
	jL = int32(*(*uint8)(unsafe.Add(a, uint32(eQ)+uint32(_consts[103]))))
	if jK != jL {
		goto A
	}
bu:
	eR = 1
	bO = bO + eR
	bP = bP + eR
	goto bs
A:
	eS = aB + 1
	if eS != eN {
		aB = eS
		goto br
	}
	goto bp
bt:
	if bQ != 0 {
		goto bu
	}
	aC = bN
	goto bq
bi:
	aD = 0
bv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jR = int32(*(*uint16)(unsafe.Add(a, uint32(eU+aD<<1))))
	if jR != eX {
		goto B
	}
	jS = *(*int32)(unsafe.Add(a, uint32(J)+32))
	eZ = 2
	jT = *(*int32)(unsafe.Add(a, uint32(jS+R<<(uint(eZ)%32))))
	jU = *(*int32)(unsafe.Add(a, uint32(l)+32))
	jV = *(*int32)(unsafe.Add(a, uint32(jU+aD<<(uint(eZ)%32))))
	bR = jT
	bS = jV
bw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(bS))))
	e0 = int32(*(*uint8)(unsafe.Add(a, uint32(bR))))
	if bT == e0 {
		goto bx
	}
	jW = int32(*(*uint8)(unsafe.Add(a, uint32(bT)+uint32(_consts[103]))))
	jX = int32(*(*uint8)(unsafe.Add(a, uint32(e0)+uint32(_consts[103]))))
	if jW != jX {
		goto B
	}
by:
	e1 = 1
	bR = bR + e1
	bS = bS + e1
	goto bw
B:
	e2 = aD + 1
	if e2 != eY {
		aD = e2
		goto bv
	}
	goto bj
bx:
	if bT != 0 {
		goto by
	}
	e4 = W
	goto bm
bk:
	j3 = int32(*(*uint16)(unsafe.Add(a, uint32(l)+55)))
	j4 = j3 | 512
	*(*uint16)(unsafe.Add(a, uint32(l)+55)) = uint16(j4)
	goto bl
aF:
	fc = 0
	goto aK
aI:
	j7 = int32(*(*int16)(unsafe.Add(a, uint32(b2))))
	if aG != j7 {
		b2 = b2 + 2
		e9 = fa
		goto aH
	}
	b3 = b1
	goto aJ
aL:
	fe = *(*int32)(unsafe.Add(a, uint32(w)+4))
	X = 0
	b4 = fd
	K = aF
bz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b5 = fe
	ff = K + 1
bA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fg = ff - 1
	if 0 < fg {
		goto bB
	}
	kd = *(*int32)(unsafe.Add(a, uint32(A)+4))
	fh = kd + X*12
	b6 = int32(*(*uint16)(unsafe.Add(a, uint32(fh)+10)))
	if b6&32 != 0 {
		aH = b4
		b9 = K
		goto C
	}
	if b6&512 != 0 {
		goto bC
	}
	b8 = 0
bD:
	*(*uint16)(unsafe.Add(a, uint32(fe+K<<1))) = uint16(X)
	kf = *(*int32)(unsafe.Add(a, uint32(w)+32))
	if b8 != 0 {
		goto bE
	}
	fm = 12118896
bF:
	*(*int32)(unsafe.Add(a, uint32(kf+K<<2))) = fm
	kg = int32(*(*uint16)(unsafe.Add(a, uint32(A)+34)))
	aH = kg
	b9 = K + 1
C:
	fn = X + 1
	if fn < base.I32_extend16_s(aH) {
		X = fn
		b4 = aH
		K = b9
		goto bz
	}
	goto aM
bB:
	kc = int32(*(*int16)(unsafe.Add(a, uint32(b5))))
	if kc != X {
		b5 = b5 + 2
		ff = fg
		goto bA
	}
	aH = b4
	b9 = K
	goto C
bC:
	b7 = *(*int32)(unsafe.Add(a, uint32(fh)))
	m.StepsLeft = b - 1
	fi = Fn17670(m, b7)
	a = m.M
	b = m.StepsLeft
	fj = fi + b7
	if b6&4 != 0 {
		goto bG
	}
	fl = fj
bH:
	b8 = fl + 1
	goto bD
bG:
	fk = 1
	m.StepsLeft = b - 1
	ke = Fn17670(m, fj+fk)
	a = m.M
	b = m.StepsLeft
	fl = ke + b7 + fi + fk
	goto bH
bE:
	fm = b8
	goto bF
aN:
	fo = 1
	kh = *(*int32)(unsafe.Add(a, uint32(w)+4))
	ki = *(*int32)(unsafe.Add(a, uint32(w)+12))
	cb = kh + ca<<(uint(fo)%32) - 2
	fp = ca + fo
	ah = dy
bI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aI = int32(*(*int16)(unsafe.Add(a, uint32(cb))))
	if base.B2i32(aI < 0)|base.B2i32(62 < uint32(aI)) != 0 {
		ai = ah
		goto D
	}
	kj = *(*int32)(unsafe.Add(a, uint32(ki)+4))
	kk = int32(*(*uint16)(unsafe.Add(a, uint32(kj+aI*12)+10)))
	if kk&32 != 0 {
		ai = ah
		goto D
	}
	ai = int64(1)<<(uint(base.I64_extend_i32_u(aI))%64) | ah
D:
	fq = 1
	fr = fp - fq
	if uint32(fq) < uint32(fr) {
		cb = cb - 2
		fp = fr
		ah = ai
		goto bI
	}
	dz = ai ^ -1
	goto aO
Y:
	L = -32768
	goto aa
ab:
	fF = 65540
	goto ac
ad:
	m.StepsLeft = b - 1
	Fn15505(m, g, fG)
	a = m.M
	b = m.StepsLeft
	kv = m.ExcPending
	if kv != 0 {
		goto a
	}
	goto ae
s:
	if ab <= 0 {
		goto bJ
	}
	fN = ab & 7
	ct = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fO = 0
	if 8 <= uint32(ab) {
		goto bK
	}
	fQ = fO
	fR = ct
bL:
	cx = fR + 6
	fS = fN
	fT = fQ
bM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kX = int32(*(*uint8)(unsafe.Add(a, uint32(cx))))
	fU = fT + kX
	fV = fS - 1
	if fV != 0 {
		cx = cx + 12
		fS = fV
		fT = fU
		goto bM
	}
	cy = fU
E:
	kY = int32(*(*uint16)(unsafe.Add(a, uint32(d)+32)))
	aN = (cy + int32(uint32(kY)>>15)) << 2
	bj = base.I64_extend_i32_u(aN)
	if 8 <= uint32(aN) {
		goto bN
	}
	f1 = 0
	if aN == f1 {
		f2 = f1
		goto bO
	}
	cA = 30
	bm = bj << 1
F:
	kZ = int32(*(*uint16)(unsafe.Add(a, uint32(base.I32_wrap_i64(bm)&7<<1)+uint32(_consts[104]))))
	f2 = cA + kZ - 10
bO:
	*(*uint16)(unsafe.Add(a, uint32(d)+40)) = uint16(f2)
	f3 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if f3 != 0 {
		goto bP
	}
bQ:
	k5 = int32(*(*uint8)(unsafe.Add(a, uint32(cn))))
	if k5 == 0 {
		goto bR
	}
bS:
	nI = *(*int32)(unsafe.Add(a, uint32(d)+60))
	nJ = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	nK = Fn15532(m, nI+8, nJ, d)
	a = m.M
	b = m.StepsLeft
	nL = m.ExcPending
	if nL != 0 {
		goto a
	}
	if nK != 0 {
		goto bT
	}
	ig = 0
	*(*int32)(unsafe.Add(a, uint32(f)+268)) = ig
	nT = *(*int32)(unsafe.Add(a, uint32(g)+24))
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = nT | 1
	ih = *(*int32)(unsafe.Add(a, uint32(d)))
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(ih))))
	ii = int32(*(*uint8)(unsafe.Add(a, _consts[105])))
	if base.B2i32(dr == ig)|base.B2i32(dr != ii) != 0 {
		dv = dr
		dw = ii
		goto G
	}
	ds = ih + 1
	dt = 8699132
bU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	du = int32(*(*uint8)(unsafe.Add(a, uint32(dt))))
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(ds))))
	if bg == 0 {
		dv = bg
		dw = du
		goto G
	}
	ij = 1
	if bg == du {
		ds = ds + ij
		dt = dt + ij
		goto bU
	}
	dv = bg
	dw = du
G:
	if dv-dw != 0 {
		goto H
	}
	nU = *(*int32)(unsafe.Add(a, uint32(d)+60))
	*(*int32)(unsafe.Add(a, uint32(nU)+72)) = d
H:
	if Y != 0 {
		k = c
		goto b
	}
	nV = int32(*(*uint8)(unsafe.Add(a, uint32(d)+43)))
	if nV != 0 {
		k = c
		goto b
	}
	nW = *(*int32)(unsafe.Add(a, uint32(cl)))
	if nW != 0 {
		goto bV
	}
	ik = cm
bW:
	nX = *(*int32)(unsafe.Add(a, uint32(ik)))
	nY = *(*int32)(unsafe.Add(a, uint32(f)+212))
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = nX - nY + 13
	k = c
	goto b
af:
	aJ = c + 212
	cq = 0
	aK = cq
	aL = cq
	fI = cq
bX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kx = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fJ = kx + aK
	ky = int32(*(*uint8)(unsafe.Add(a, uint32(fJ+10))))
	if ky&96 != 0 {
		goto bY
	}
	aM = aL + 1
I:
	fL = fI + 1
	fM = int32(*(*int16)(unsafe.Add(a, uint32(d)+34)))
	if fL < fM {
		aK = aK + 12
		aL = aM
		fI = fL
		goto bX
	}
	if aM != 0 {
		ab = fM
		goto s
	}
	goto ag
bY:
	Z = 0
	cr = int32(*(*uint16)(unsafe.Add(a, uint32(fJ+8))))
	if cr == Z {
		aa = Z
		goto e
	}
	kz = int32(*(*uint8)(unsafe.Add(a, uint32(d)+43)))
	if kz != 0 {
		aa = Z
		goto e
	}
	cs = *(*int32)(unsafe.Add(a, uint32(d)+52))
	if cs == 0 {
		aa = Z
		goto e
	}
	kA = *(*int32)(unsafe.Add(a, uint32(cs)))
	if kA < cr {
		aa = Z
		goto e
	}
	kB = *(*int32)(unsafe.Add(a, uint32(cs+cr<<4-8)))
	aa = kB
e:
	*(*int32)(unsafe.Add(a, uint32(aJ)+24)) = 0
	u = 0
	*(*int64)(unsafe.Add(a, uint32(aJ)+16)) = u
	*(*int64)(unsafe.Add(a, uint32(aJ)+8)) = u
	*(*int64)(unsafe.Add(a, uint32(aJ))) = u
	*(*int64)(unsafe.Add(a, uint32(c)+168)) = u
	*(*int64)(unsafe.Add(a, uint32(c)+144)) = u
	*(*int64)(unsafe.Add(a, uint32(c)+160)) = u
	*(*int64)(unsafe.Add(a, uint32(c)+192)) = u
	*(*int64)(unsafe.Add(a, uint32(c)+184)) = u
	*(*int64)(unsafe.Add(a, uint32(c)+176)) = u
	*(*int64)(unsafe.Add(a, uint32(c)+152)) = u
	*(*int32)(unsafe.Add(a, uint32(c)+168)) = -1
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = d
	kC = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = kC
	kD = *(*int32)(unsafe.Add(a, uint32(f)))
	kE = *(*int32)(unsafe.Add(a, uint32(kD)+16))
	kF = *(*int32)(unsafe.Add(a, uint32(kE)+28))
	kG = *(*int32)(unsafe.Add(a, uint32(d)+60))
	*(*int32)(unsafe.Add(a, uint32(c)+204)) = f
	if kF == kG {
		goto bZ
	}
	fK = 327688
b0:
	*(*int32)(unsafe.Add(a, uint32(c)+228)) = fK
	*(*int32)(unsafe.Add(a, uint32(c)+208)) = c + 144
	m.StepsLeft = b - 1
	kH = Fn15909(m, c+204, aa)
	a = m.M
	b = m.StepsLeft
	kI = m.ExcPending
	if kI != 0 {
		goto a
	}
	if kH == 0 {
		aM = aL
		goto I
	}
	kJ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	m.StepsLeft = b - 1
	q = Fn15347(m, g, 52)
	a = m.M
	b = m.StepsLeft
	kK = m.ExcPending
	if kK != 0 {
		goto a
	}
	if q != 0 {
		goto b1
	}
b2:
	m.StepsLeft = b - 1
	Fn15910(m, f, d, kJ+aK, q)
	a = m.M
	b = m.StepsLeft
	kN = m.ExcPending
	if kN != 0 {
		goto a
	}
	aM = aL
	goto I
bZ:
	fK = 65544
	goto b0
b1:
	P = 0
	*(*int64)(unsafe.Add(a, uint32(q)+32)) = P
	*(*int64)(unsafe.Add(a, uint32(q))) = P
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = P
	*(*int32)(unsafe.Add(a, uint32(q)+48)) = 0
	*(*int64)(unsafe.Add(a, uint32(q)+40)) = P
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = P
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = P
	kL = 65535
	*(*uint16)(unsafe.Add(a, uint32(q)+34)) = uint16(kL)
	kM = 122
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(kM)
	*(*int32)(unsafe.Add(a, uint32(q)+24)) = 1
	goto b2
bJ:
	cy = 0
	goto E
bK:
	fP = fO
	cu = 0
b3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = ct + cu
	kP = int32(*(*uint8)(unsafe.Add(a, uint32(B+6))))
	kQ = int32(*(*uint8)(unsafe.Add(a, uint32(B+18))))
	kR = int32(*(*uint8)(unsafe.Add(a, uint32(B+30))))
	kS = int32(*(*uint8)(unsafe.Add(a, uint32(B+42))))
	kT = int32(*(*uint8)(unsafe.Add(a, uint32(B+54))))
	kU = int32(*(*uint8)(unsafe.Add(a, uint32(B+66))))
	kV = int32(*(*uint8)(unsafe.Add(a, uint32(B+78))))
	kW = int32(*(*uint8)(unsafe.Add(a, uint32(B+90))))
	cv = fP + kP + kQ + kR + kS + kT + kU + kV + kW
	cw = cu + 96
	if int32(uint32(ab)>>3)&4095*96 != cw {
		fP = cv
		cu = cw
		goto b3
	}
	if fN == 0 {
		cy = cv
		goto E
	}
	fQ = cv
	fR = ct + cw
	goto bL
bN:
	fW = 40
	if 256 <= uint32(aN) {
		goto b4
	}
	cz = fW
	aj = bj
b5:
	if uint64(aj) < 16 {
		cA = cz
		bm = aj
		goto F
	}
	fZ = cz
	bl = aj
b6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dD = int64(uint64(bl) >> 1)
	f0 = fZ + 10
	if 31 < uint64(bl) {
		fZ = f0
		bl = dD
		goto b6
	}
	cA = f0
	bm = dD
	goto F
b4:
	fX = fW
	bk = bj
b7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dC = int64(uint64(bk) >> 4)
	fY = fX + 40
	if 4095 < uint64(bk) {
		fX = fY
		bk = dC
		goto b7
	}
	cz = fY
	aj = dC
	goto b5
bP:
	S = f3
b8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f4 = 0
	aO = int32(*(*uint16)(unsafe.Add(a, uint32(S)+52)))
	if aO == f4 {
		cG = f4
		goto J
	}
	k0 = *(*int32)(unsafe.Add(a, uint32(S)+12))
	cB = *(*int32)(unsafe.Add(a, uint32(k0)+4))
	f5 = *(*int32)(unsafe.Add(a, uint32(S)+4))
	aP = 0
	if aO != 1 {
		goto b9
	}
	gd = aP
	ge = aP
ca:
	gf = int32(*(*int16)(unsafe.Add(a, uint32(f5+gd<<1))))
	if 0 <= gf {
		goto cb
	}
	gg = 1
cc:
	gh = gg + ge
cd:
	aR = gh << 2
	bn = base.I64_extend_i32_u(aR)
	if 8 <= uint32(aR) {
		goto ce
	}
	gn = 0
	if aR == gn {
		cG = gn
		goto J
	}
	cF = 30
	bq = bn << 1
K:
	k4 = int32(*(*uint16)(unsafe.Add(a, uint32(base.I32_wrap_i64(bq)&7<<1)+uint32(_consts[104]))))
	cG = cF + k4 - 10
J:
	*(*uint16)(unsafe.Add(a, uint32(S)+48)) = uint16(cG)
	gp = *(*int32)(unsafe.Add(a, uint32(S)+20))
	if gp != 0 {
		S = gp
		goto b8
	}
	goto bQ
b9:
	aQ = f5
	f6 = aP
	f7 = aP
cf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f8 = 1
	f9 = int32(*(*int16)(unsafe.Add(a, uint32(aQ))))
	if 0 <= f9 {
		goto cg
	}
	ga = f8
ch:
	gb = int32(*(*int16)(unsafe.Add(a, uint32(aQ+2))))
	if 0 <= gb {
		goto ci
	}
	gc = f8
cj:
	cC = ga + f7 + gc
	cD = f6 + 2
	if aO&65534 != cD {
		aQ = aQ + 4
		f6 = cD
		f7 = cC
		goto cf
	}
	if aO&1 == 0 {
		gh = cC
		goto cd
	}
	gd = cD
	ge = cC
	goto ca
cg:
	k1 = int32(*(*uint8)(unsafe.Add(a, uint32(cB+f9*12)+6)))
	ga = k1
	goto ch
ci:
	k2 = int32(*(*uint8)(unsafe.Add(a, uint32(cB+gb*12)+6)))
	gc = k2
	goto cj
cb:
	k3 = int32(*(*uint8)(unsafe.Add(a, uint32(cB+gf*12)+6)))
	gg = k3
	goto cc
ce:
	gi = 40
	if 256 <= uint32(aR) {
		goto ck
	}
	cE = gi
	ak = bn
cl:
	if uint64(ak) < 16 {
		cF = cE
		bq = ak
		goto K
	}
	gl = cE
	bp = ak
cm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dF = int64(uint64(bp) >> 1)
	gm = gl + 10
	if 31 < uint64(bp) {
		gl = gm
		bp = dF
		goto cm
	}
	cF = gm
	bq = dF
	goto K
ck:
	gj = gi
	bo = bn
cn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dE = int64(uint64(bo) >> 4)
	gk = gj + 40
	if 4095 < uint64(bo) {
		gj = gk
		bo = dE
		goto cn
	}
	cE = gk
	ak = dE
	goto cl
bR:
	gq = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if gq == 0 {
		goto co
	}
	i = gq
cp:
	m.StepsLeft = b - 1
	la = Fn15904(m, i, 123, 0)
	a = m.M
	b = m.StepsLeft
	lb = m.ExcPending
	if lb != 0 {
		goto a
	}
	gs = int32(*(*uint8)(unsafe.Add(a, uint32(d)+43)))
	if Y != 0 {
		goto cq
	}
	if fB != 0 {
		goto cr
	}
	dp = cm
cs:
	h1 = *(*int32)(unsafe.Add(a, uint32(dp)))
	h2 = *(*int32)(unsafe.Add(a, uint32(f)+212))
	h3 = h1 - h2
	nd = int32(*(*uint8)(unsafe.Add(a, uint32(h1))))
	if nd != 59 {
		goto ct
	}
	h4 = h3
cu:
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = h2
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = h4
	if gs != 0 {
		goto cv
	}
	h5 = 8818658
cw:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = h5
	m.StepsLeft = b - 1
	nf = Fn15483(m, g, 8501562, c+80)
	a = m.M
	b = m.StepsLeft
	ng = m.ExcPending
	if ng != 0 {
		goto a
	}
	dq = nf
cx:
	nh = *(*int32)(unsafe.Add(a, uint32(g)+16))
	ni = *(*int32)(unsafe.Add(a, uint32(nh+L<<4)))
	h6 = *(*int32)(unsafe.Add(a, uint32(d)))
	nj = *(*int32)(unsafe.Add(a, uint32(f)+184))
	nk = *(*int32)(unsafe.Add(a, uint32(f)+180))
	*(*int32)(unsafe.Add(a, uint32(c+72))) = nk
	*(*int32)(unsafe.Add(a, uint32(c+68))) = dq
	*(*int32)(unsafe.Add(a, uint32(c - -64))) = nj
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = h6
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = h6
	if gs != 0 {
		goto cy
	}
	h7 = 8676657
cz:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = h7
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = ni
	m.StepsLeft = b - 1
	Fn15915(m, f, 8753873, c+48)
	a = m.M
	b = m.StepsLeft
	nl = m.ExcPending
	if nl != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn15349(m, g, dq)
	a = m.M
	b = m.StepsLeft
	nm = m.ExcPending
	if nm != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn15916(m, f, L)
	a = m.M
	b = m.StepsLeft
	nn = m.ExcPending
	if nn != 0 {
		goto a
	}
	no = int32(*(*uint8)(unsafe.Add(a, uint32(d)+28)))
	if no&8 == 0 {
		goto k
	}
	np = int32(*(*uint8)(unsafe.Add(a, uint32(f)+242)))
	if np != 0 {
		goto k
	}
	nq = *(*int32)(unsafe.Add(a, uint32(g)+16))
	h8 = nq + L<<4
	nr = *(*int32)(unsafe.Add(a, uint32(h8)+12))
	ns = *(*int32)(unsafe.Add(a, uint32(nr)+72))
	if ns != 0 {
		goto k
	}
	nt = *(*int32)(unsafe.Add(a, uint32(h8)))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = nt
	m.StepsLeft = b - 1
	Fn15915(m, f, 8902733, c+32)
	a = m.M
	b = m.StepsLeft
	nu = m.ExcPending
	if nu != 0 {
		goto a
	}
k:
	nv = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = nv
	m.StepsLeft = b - 1
	nw = Fn15483(m, g, 8921249, c+16)
	a = m.M
	b = m.StepsLeft
	nx = m.ExcPending
	if nx != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn15917(m, i, L, nw, 0)
	a = m.M
	b = m.StepsLeft
	ny = m.ExcPending
	if ny != 0 {
		goto a
	}
	nz = int32(*(*uint8)(unsafe.Add(a, uint32(d)+28)))
	if nz&96 != 0 {
		goto cA
	}
cB:
	nH = int32(*(*uint8)(unsafe.Add(a, uint32(cn))))
	if nH == 0 {
		goto H
	}
	goto bS
co:
	k6 = *(*int32)(unsafe.Add(a, uint32(f)+112))
	if k6 == 0 {
		goto cC
	}
cD:
	m.StepsLeft = b - 1
	gr = Fn15486(m, f)
	a = m.M
	b = m.StepsLeft
	k9 = m.ExcPending
	if k9 != 0 {
		goto a
	}
	if gr == 0 {
		k = c
		goto b
	}
	i = gr
	goto cp
cC:
	k7 = int32(*(*uint16)(unsafe.Add(a, uint32(f)+27)))
	k8 = k7 | 128
	*(*uint16)(unsafe.Add(a, uint32(f)+27)) = uint16(k8)
	goto cD
cq:
	lc = int32(*(*uint8)(unsafe.Add(a, uint32(f)+242)))
	if lc != 0 {
		goto cE
	}
	ac = *(*int32)(unsafe.Add(a, uint32(f)+44))
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = ac + 1
	cH = *(*int32)(unsafe.Add(a, uint32(f)+48))
	cI = cH + 3
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = cI
	gu = *(*int32)(unsafe.Add(a, uint32(f)+112))
	if gu != 0 {
		goto cF
	}
	cJ = f
cG:
	le = int32(*(*uint16)(unsafe.Add(a, uint32(cJ)+27)))
	lf = le | 2
	*(*uint16)(unsafe.Add(a, uint32(cJ)+27)) = uint16(lf)
	lg = *(*int32)(unsafe.Add(a, uint32(f)+184))
	m.StepsLeft = b - 1
	lh = Fn15766(m, i, 114, ac, lg, L)
	a = m.M
	b = m.StepsLeft
	li = m.ExcPending
	if li != 0 {
		goto a
	}
	aS = *(*int32)(unsafe.Add(a, uint32(i)+108))
	if 0 < aS {
		goto cH
	}
cI:
	gv = 1
	cK = cH + gv
	m.StepsLeft = b - 1
	ll = Fn15766(m, i, 11, cK, 0, aS+gv)
	a = m.M
	b = m.StepsLeft
	lm = m.ExcPending
	if lm != 0 {
		goto a
	}
	ln = *(*int32)(unsafe.Add(a, uint32(f)+40))
	if ln != 0 {
		k = c
		goto b
	}
	m.StepsLeft = b - 1
	C = Fn15911(m, f, Y, 65)
	a = m.M
	b = m.StepsLeft
	lo = m.ExcPending
	if lo != 0 {
		goto a
	}
	if C == 0 {
		k = c
		goto b
	}
	gw = int32(*(*uint16)(unsafe.Add(a, uint32(C)+34)))
	*(*uint16)(unsafe.Add(a, uint32(d)+34)) = uint16(gw)
	lp = *(*int32)(unsafe.Add(a, uint32(C)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = lp
	*(*uint16)(unsafe.Add(a, uint32(d)+36)) = uint16(gw)
	cL = 0
	*(*uint16)(unsafe.Add(a, uint32(C)+34)) = uint16(cL)
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = cL
	lq = *(*int32)(unsafe.Add(a, uint32(g)+536))
	if lq == cL {
		goto cJ
	}
cK:
	m.StepsLeft = b - 1
	Fn15324(m, g, C)
	a = m.M
	b = m.StepsLeft
	ls = m.ExcPending
	if ls != 0 {
		goto a
	}
cL:
	dG = 0
	*(*int64)(unsafe.Add(a, uint32(c)+152)) = dG
	*(*int32)(unsafe.Add(a, uint32(c)+148)) = cK
	lt = 11
	*(*uint8)(unsafe.Add(a, uint32(c)+144)) = uint8(lt)
	*(*int64)(unsafe.Add(a, uint32(c)+160)) = dG
	m.StepsLeft = b - 1
	lu = Fn15847(m, f, Y, c+144)
	a = m.M
	b = m.StepsLeft
	lv = m.ExcPending
	if lv != 0 {
		goto a
	}
	lw = *(*int32)(unsafe.Add(a, uint32(f)+40))
	if lw != 0 {
		k = c
		goto b
	}
	gy = cH + 2
	m.StepsLeft = b - 1
	Fn15912(m, i, cK)
	a = m.M
	b = m.StepsLeft
	lx = m.ExcPending
	if lx != 0 {
		goto a
	}
	ly = *(*int32)(unsafe.Add(a, uint32(i)+108))
	lz = *(*int32)(unsafe.Add(a, uint32(i)))
	lA = int32(*(*uint8)(unsafe.Add(a, uint32(lz)+83)))
	if lA != 0 {
		goto cM
	}
	lB = *(*int32)(unsafe.Add(a, uint32(i)+104))
	gz = lB + aS*20
cN:
	*(*int32)(unsafe.Add(a, uint32(gz)+8)) = ly
	lC = *(*int32)(unsafe.Add(a, uint32(c)+148))
	m.StepsLeft = b - 1
	gA = Fn15904(m, i, 12, lC)
	a = m.M
	b = m.StepsLeft
	lD = m.ExcPending
	if lD != 0 {
		goto a
	}
	lE = *(*int32)(unsafe.Add(a, uint32(c)+156))
	lF = *(*int32)(unsafe.Add(a, uint32(c)+160))
	m.StepsLeft = b - 1
	lG = Fn15766(m, i, 98, lE, lF, gy)
	a = m.M
	b = m.StepsLeft
	lH = m.ExcPending
	if lH != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn15913(m, i, d, 0)
	a = m.M
	b = m.StepsLeft
	lI = m.ExcPending
	if lI != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	lJ = Fn15765(m, i, 128, ac, cI)
	a = m.M
	b = m.StepsLeft
	lK = m.ExcPending
	if lK != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	lL = Fn15766(m, i, 129, ac, gy, cI)
	a = m.M
	b = m.StepsLeft
	lM = m.ExcPending
	if lM != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn15914(m, i, gA)
	a = m.M
	b = m.StepsLeft
	lN = m.ExcPending
	if lN != 0 {
		goto a
	}
	lO = *(*int32)(unsafe.Add(a, uint32(i)+108))
	lP = *(*int32)(unsafe.Add(a, uint32(i)))
	lQ = int32(*(*uint8)(unsafe.Add(a, uint32(lP)+83)))
	if lQ != 0 {
		goto cO
	}
	lR = *(*int32)(unsafe.Add(a, uint32(i)+104))
	gB = lR + gA*20
cP:
	*(*int32)(unsafe.Add(a, uint32(gB)+8)) = lO
	m.StepsLeft = b - 1
	lS = Fn15904(m, i, 123, ac)
	a = m.M
	b = m.StepsLeft
	lT = m.ExcPending
	if lT != 0 {
		goto a
	}
	gC = 0
	dH = 0
	lU = m.G0
	r = lU - 16
	m.G0 = r
	ad = int32(*(*int16)(unsafe.Add(a, uint32(d)+34)))
	if ad <= gC {
		goto cQ
	}
	gD = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if ad == 1 {
		gJ = gD
		dL = dH
		goto L
	}
	aT = gD
	gE = gC
	dI = dH
cR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lV = *(*int32)(unsafe.Add(a, uint32(aT)))
	cM = lV
	al = 0
cS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gF = int32(*(*uint8)(unsafe.Add(a, uint32(cM))))
	if gF != 34 {
		goto cT
	}
	dK = al + 1
cU:
	cM = cM + 1
	al = dK + 1
	goto cS
cE:
	gt = 1
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = gt
	ld = *(*int32)(unsafe.Add(a, uint32(f)+40))
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = ld + gt
	k = c
	goto b
cF:
	cJ = gu
	goto cG
cH:
	lj = *(*int32)(unsafe.Add(a, uint32(i)+104))
	lk = 16
	*(*uint16)(unsafe.Add(a, uint32(lj+aS*20-18))) = uint16(lk)
	goto cI
cJ:
	lr = *(*int32)(unsafe.Add(a, uint32(C)+24))
	gx = lr - 1
	*(*int32)(unsafe.Add(a, uint32(C)+24)) = gx
	if gx != 0 {
		goto cL
	}
	goto cK
cM:
	gz = 13453448
	goto cN
cO:
	gB = 13453448
	goto cP
cQ:
	dO = 2
cV:
	lY = *(*int32)(unsafe.Add(a, uint32(d)))
	cP = lY
	ao = 0
cW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gL = int32(*(*uint8)(unsafe.Add(a, uint32(cP))))
	if gL != 34 {
		goto cX
	}
	dP = ao + 1
cY:
	cP = cP + 1
	ao = dP + 1
	goto cW
M:
	dO = dN + 2
	goto cV
L:
	lX = *(*int32)(unsafe.Add(a, uint32(gJ)))
	cO = lX
	an = dB
cZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gK = int32(*(*uint8)(unsafe.Add(a, uint32(cO))))
	if gK != 34 {
		goto c0
	}
	dM = an + 1
c1:
	cO = cO + 1
	an = dM + 1
	goto cZ
cT:
	if gF != 0 {
		dK = al
		goto cU
	}
	lW = *(*int32)(unsafe.Add(a, uint32(aT)+12))
	cN = lW
	am = 0
c2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gG = int32(*(*uint8)(unsafe.Add(a, uint32(cN))))
	if gG != 34 {
		goto c3
	}
	dJ = am + 1
c4:
	cN = cN + 1
	am = dJ + 1
	goto c2
c3:
	if gG != 0 {
		dJ = am
		goto c4
	}
	gH = aT + 24
	br = am + (al + dI + 7) + 7
	gI = gE + 2
	if gI != ad&32766 {
		aT = gH
		gE = gI
		dI = br
		goto cR
	}
	if ad&1 == 0 {
		dN = br
		goto M
	}
	gJ = gH
	dL = br
	goto L
c0:
	if gK != 0 {
		dM = an
		goto c1
	}
	dN = dL + an + 7
	goto M
c:
	m.G0 = r + 16
	dq = h
	goto cx
c5:
	mc = base.B2i32(x < 50)
	af = 0
	im = *(*int64)(unsafe.Add(a, _consts[106]))
	*(*int64)(unsafe.Add(a, uint32(h)+5)) = im
	in = *(*int64)(unsafe.Add(a, _consts[107]))
	*(*int64)(unsafe.Add(a, uint32(h))) = in
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = 13
	gR = r + 12
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	cQ = *(*int32)(unsafe.Add(a, uint32(gR)))
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if aU != 0 {
		goto c6
	}
	E = af
	gZ = af
c7:
	if E < 2 {
		goto l
	}
	me = int32(*(*uint8)(unsafe.Add(a, uint32(D+E-1))))
	mf = int32(*(*uint8)(unsafe.Add(a, uint32(me)+uint32(_consts[103]))))
	g0 = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	mg = int32(*(*uint8)(unsafe.Add(a, uint32(g0)+uint32(_consts[103]))))
	mh = base.I32_rem_u_s(mf*3^mg<<2^E, int32(127))
	g1 = int32(*(*uint8)(unsafe.Add(a, uint32(mh)+uint32(_consts[108]))))
	if g1 == 0 {
		goto l
	}
	g2 = g1
c8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aW = g2 & 255
	mi = int32(*(*uint8)(unsafe.Add(a, uint32(aW)+uint32(_consts[109]))))
	if E != mi {
		goto f
	}
	cR = int32(*(*uint16)(unsafe.Add(a, uint32(aW<<1)+uint32(_consts[110]))))
	mj = int32(*(*uint8)(unsafe.Add(a, uint32(cR)+uint32(_consts[111]))))
	if g0&223 != mj {
		goto f
	}
	mk = int32(*(*uint8)(unsafe.Add(a, uint32(cR)+uint32(_consts[112]))))
	ml = int32(*(*uint8)(unsafe.Add(a, uint32(D)+1)))
	if mk != ml&223 {
		goto f
	}
	if E == 2 {
		goto c9
	}
	cS = D + 2
	cT = cR + 12116402
	dQ = base.I64_extend_i32_u(E) - 2
da:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mm = int32(*(*uint8)(unsafe.Add(a, uint32(cT))))
	mn = int32(*(*uint8)(unsafe.Add(a, uint32(cS))))
	if mm != mn&223 {
		goto f
	}
	g3 = 1
	dR = dQ - 1
	if base.B2i32(dR == 0) == 0 {
		cS = cS + g3
		cT = cT + g3
		dQ = dR
		goto da
	}
c9:
	mo = int32(*(*uint8)(unsafe.Add(a, uint32(aW)+uint32(_consts[113]))))
	g5 = mo
db:
	if gZ|base.B2i32(E == 0) != 0 {
		goto N
	}
	if g5 == 60 {
		cU = cQ
		cV = aU
		g7 = af
		goto dc
	}
N:
	mp = 34
	*(*uint8)(unsafe.Add(a, uint32(h+cQ))) = uint8(mp)
	g6 = 1
	mq = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	cU = cQ + g6
	cV = mq
	g7 = g6
dc:
	if cV != 0 {
		goto dd
	}
	aY = cU
de:
	if g7 != 0 {
		goto df
	}
	cY = aY
dg:
	mu = 0
	*(*uint8)(unsafe.Add(a, uint32(h+cY))) = uint8(mu)
	*(*int32)(unsafe.Add(a, uint32(gR))) = cY
	hc = *(*int32)(unsafe.Add(a, uint32(r)+12))
	mv = 40
	*(*uint8)(unsafe.Add(a, uint32(h+hc))) = uint8(mv)
	cZ = hc + 1
	mw = int32(*(*int16)(unsafe.Add(a, uint32(d)+34)))
	if mw <= 0 {
		dn = cZ
		goto O
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if x < 50 {
		goto dh
	}
	aZ = 3
di:
	if aZ != 0 {
		goto dj
	}
dk:
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = cZ + aZ
	he = r + 12
	F = *(*int32)(unsafe.Add(a, uint32(c0)))
	a0 = 0
	c1 = *(*int32)(unsafe.Add(a, uint32(he)))
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if a1 != 0 {
		goto dl
	}
	G = a0
	hm = a0
dm:
	if G < 2 {
		goto m
	}
	my = int32(*(*uint8)(unsafe.Add(a, uint32(F+G-1))))
	mz = int32(*(*uint8)(unsafe.Add(a, uint32(my)+uint32(_consts[103]))))
	hn = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	mA = int32(*(*uint8)(unsafe.Add(a, uint32(hn)+uint32(_consts[103]))))
	mB = base.I32_rem_u_s(mz*3^mA<<2^G, int32(127))
	ho = int32(*(*uint8)(unsafe.Add(a, uint32(mB)+uint32(_consts[108]))))
	if ho == 0 {
		goto m
	}
	hp = ho
dn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a3 = hp & 255
	mC = int32(*(*uint8)(unsafe.Add(a, uint32(a3)+uint32(_consts[109]))))
	if G != mC {
		goto g
	}
	c2 = int32(*(*uint16)(unsafe.Add(a, uint32(a3<<1)+uint32(_consts[110]))))
	mD = int32(*(*uint8)(unsafe.Add(a, uint32(c2)+uint32(_consts[111]))))
	if hn&223 != mD {
		goto g
	}
	mE = int32(*(*uint8)(unsafe.Add(a, uint32(c2)+uint32(_consts[112]))))
	mF = int32(*(*uint8)(unsafe.Add(a, uint32(F)+1)))
	if mE != mF&223 {
		goto g
	}
	if G == 2 {
		goto do
	}
	c3 = F + 2
	c4 = c2 + 12116402
	dS = base.I64_extend_i32_u(G) - 2
dp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mG = int32(*(*uint8)(unsafe.Add(a, uint32(c4))))
	mH = int32(*(*uint8)(unsafe.Add(a, uint32(c3))))
	if mG != mH&223 {
		goto g
	}
	hq = 1
	dT = dS - 1
	if base.B2i32(dT == 0) == 0 {
		c3 = c3 + hq
		c4 = c4 + hq
		dS = dT
		goto dp
	}
do:
	mI = int32(*(*uint8)(unsafe.Add(a, uint32(a3)+uint32(_consts[113]))))
	hs = mI
dq:
	if hm|base.B2i32(G == 0) != 0 {
		goto P
	}
	if hs == 60 {
		c5 = c1
		c6 = a1
		hu = a0
		goto dr
	}
P:
	mJ = 34
	*(*uint8)(unsafe.Add(a, uint32(h+c1))) = uint8(mJ)
	ht = 1
	mK = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	c5 = c1 + ht
	c6 = mK
	hu = ht
dr:
	if c6 != 0 {
		goto ds
	}
	a5 = c5
dt:
	if hu != 0 {
		goto du
	}
	c9 = a5
dv:
	mO = 0
	*(*uint8)(unsafe.Add(a, uint32(h+c9))) = uint8(mO)
	*(*int32)(unsafe.Add(a, uint32(he))) = c9
	mP = int32(*(*int8)(unsafe.Add(a, uint32(c0)+5)))
	da = *(*int32)(unsafe.Add(a, uint32(mP<<2)+uint32(_consts[114])))
	if da != 0 {
		goto dw
	}
	a6 = af
dx:
	hz = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if a6 != 0 {
		goto dy
	}
dz:
	hA = a6 + hz
	mR = int32(*(*int16)(unsafe.Add(a, uint32(d)+34)))
	if mR < 2 {
		dn = hA
		goto O
	}
	if x < 50 {
		goto dA
	}
	hB = 8945662
dB:
	if x < 50 {
		goto dC
	}
	a7 = 4
dD:
	a8 = c0 + 17
	db = hA
	hC = 1
dE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if a7 != 0 {
		goto dF
	}
dG:
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = db + a7
	hD = r + 12
	H = *(*int32)(unsafe.Add(a, uint32(a8-5)))
	a9 = 0
	dc = *(*int32)(unsafe.Add(a, uint32(hD)))
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if ba != 0 {
		goto dH
	}
	I = a9
	hL = a9
dI:
	if I < 2 {
		goto n
	}
	mT = int32(*(*uint8)(unsafe.Add(a, uint32(H+I-1))))
	mU = int32(*(*uint8)(unsafe.Add(a, uint32(mT)+uint32(_consts[103]))))
	hM = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	mV = int32(*(*uint8)(unsafe.Add(a, uint32(hM)+uint32(_consts[103]))))
	mW = base.I32_rem_u_s(mU*3^mV<<2^I, int32(127))
	hN = int32(*(*uint8)(unsafe.Add(a, uint32(mW)+uint32(_consts[108]))))
	if hN == 0 {
		goto n
	}
	hO = hN
dJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bc = hO & 255
	mX = int32(*(*uint8)(unsafe.Add(a, uint32(bc)+uint32(_consts[109]))))
	if I != mX {
		goto h
	}
	dd = int32(*(*uint16)(unsafe.Add(a, uint32(bc<<1)+uint32(_consts[110]))))
	mY = int32(*(*uint8)(unsafe.Add(a, uint32(dd)+uint32(_consts[111]))))
	if hM&223 != mY {
		goto h
	}
	mZ = int32(*(*uint8)(unsafe.Add(a, uint32(dd)+uint32(_consts[112]))))
	m0 = int32(*(*uint8)(unsafe.Add(a, uint32(H)+1)))
	if mZ != m0&223 {
		goto h
	}
	if I == 2 {
		goto dK
	}
	de = H + 2
	df = dd + 12116402
	dU = base.I64_extend_i32_u(I) - 2
dL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m1 = int32(*(*uint8)(unsafe.Add(a, uint32(df))))
	m2 = int32(*(*uint8)(unsafe.Add(a, uint32(de))))
	if m1 != m2&223 {
		goto h
	}
	hP = 1
	dV = dU - 1
	if base.B2i32(dV == 0) == 0 {
		de = de + hP
		df = df + hP
		dU = dV
		goto dL
	}
dK:
	m3 = int32(*(*uint8)(unsafe.Add(a, uint32(bc)+uint32(_consts[113]))))
	hR = m3
dM:
	if hL|base.B2i32(I == 0) != 0 {
		goto Q
	}
	if hR == 60 {
		dg = dc
		dh = ba
		hT = a9
		goto dN
	}
Q:
	m4 = 34
	*(*uint8)(unsafe.Add(a, uint32(h+dc))) = uint8(m4)
	hS = 1
	m5 = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	dg = dc + hS
	dh = m5
	hT = hS
dN:
	if dh != 0 {
		goto dO
	}
	be = dg
dP:
	if hT != 0 {
		goto dQ
	}
	dk = be
dR:
	m9 = 0
	*(*uint8)(unsafe.Add(a, uint32(h+dk))) = uint8(m9)
	*(*int32)(unsafe.Add(a, uint32(hD))) = dk
	na = int32(*(*int8)(unsafe.Add(a, uint32(a8))))
	dl = *(*int32)(unsafe.Add(a, uint32(na<<2)+uint32(_consts[114])))
	if dl != 0 {
		goto dS
	}
	bf = 0
dT:
	hY = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if bf != 0 {
		goto dU
	}
dV:
	dm = bf + hY
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = dm
	hZ = hC + 1
	nc = int32(*(*int16)(unsafe.Add(a, uint32(d)+34)))
	if hZ < nc {
		a8 = a8 + 12
		db = dm
		hC = hZ
		goto dE
	}
	dn = dm
O:
	if x < 50 {
		goto dW
	}
	do = 3
dX:
	if do == 0 {
		goto c
	}
	if x < 50 {
		goto dY
	}
	h0 = 8918407
dZ:
	base.MemoryCopy(m, h+dn, h0, do)
	goto c
cX:
	if gL != 0 {
		dP = ao
		goto cY
	}
	x = ao + dO
	m.StepsLeft = b - 1
	h = Fn15333(m, x+base.I64_extend_i32_s(ad)*6+35)
	a = m.M
	b = m.StepsLeft
	lZ = m.ExcPending
	if lZ != 0 {
		goto a
	}
	if h != 0 {
		goto c5
	}
	l5 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+83)))
	if l5 != 0 {
		goto c
	}
	l6 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+84)))
	if l6 != 0 {
		goto c
	}
	l7 = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+83)) = uint8(l7)
	l8 = *(*int32)(unsafe.Add(a, uint32(g)+220))
	if 0 < l8 {
		goto d0
	}
d1:
	gM = 0
	*(*uint16)(unsafe.Add(a, uint32(g)+316)) = uint16(gM)
	l9 = *(*int32)(unsafe.Add(a, uint32(g)+312))
	*(*int32)(unsafe.Add(a, uint32(g)+312)) = l9 + 1
	gN = *(*int32)(unsafe.Add(a, uint32(g)+280))
	if gN == gM {
		goto c
	}
	m.StepsLeft = b - 1
	Fn15384(m, gN, 8394575, 0)
	a = m.M
	b = m.StepsLeft
	ma = m.ExcPending
	if ma != 0 {
		goto a
	}
	gO = *(*int32)(unsafe.Add(a, uint32(g)+280))
	*(*int32)(unsafe.Add(a, uint32(gO)+12)) = 7
	gP = *(*int32)(unsafe.Add(a, uint32(gO)+164))
	if gP == 0 {
		goto c
	}
	ae = gP
d2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = 7
	mb = *(*int32)(unsafe.Add(a, uint32(ae)+40))
	*(*int32)(unsafe.Add(a, uint32(ae)+40)) = mb + 1
	gQ = *(*int32)(unsafe.Add(a, uint32(ae)+164))
	if gQ != 0 {
		ae = gQ
		goto d2
	}
	goto c
d0:
	*(*int32)(unsafe.Add(a, uint32(g)+304)) = 1
	goto d1
c6:
	gS = aU
	aV = af
d3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gT = gS & 255
	md = int32(*(*uint8)(unsafe.Add(a, uint32(gT)+uint32(_consts[115]))))
	gU = 0
	gV = base.B2i32(gT != 95) & base.B2i32(md&6 == gU)
	if gV == gU {
		goto d4
	}
	gY = aV
d5:
	if 245 < uint32((aU-58)&255) {
		goto N
	}
	E = gY
	gZ = gV
	goto c7
d4:
	gW = aV + 1
	gX = int32(*(*uint8)(unsafe.Add(a, uint32(aV+(D+1)))))
	if gX != 0 {
		gS = gX
		aV = gW
		goto d3
	}
	gY = gW
	goto d5
l:
	g5 = 60
	goto db
f:
	g4 = int32(*(*uint8)(unsafe.Add(a, uint32(aW)+uint32(_consts[116]))))
	if g4 != 0 {
		g2 = g4
		goto c8
	}
	goto l
dd:
	cW = D
	aX = cU
	g8 = cV
d6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*uint8)(unsafe.Add(a, uint32(h+aX))) = uint8(g8)
	g9 = aX + 1
	mr = int32(*(*uint8)(unsafe.Add(a, uint32(cW))))
	if mr != 34 {
		goto d7
	}
	ms = 34
	*(*uint8)(unsafe.Add(a, uint32(h+g9))) = uint8(ms)
	cX = aX + 2
d8:
	ha = cW + 1
	hb = int32(*(*uint8)(unsafe.Add(a, uint32(ha))))
	if hb != 0 {
		cW = ha
		aX = cX
		g8 = hb
		goto d6
	}
	aY = cX
	goto de
d7:
	cX = g9
	goto d8
df:
	mt = 34
	*(*uint8)(unsafe.Add(a, uint32(h+aY))) = uint8(mt)
	cY = aY + 1
	goto dg
dh:
	aZ = 0
	goto di
dj:
	if x < 50 {
		goto d9
	}
	hd = 8945663
ea:
	base.MemoryCopy(m, h+cZ, hd, aZ)
	goto dk
d9:
	hd = 8986334
	goto ea
dl:
	hf = a1
	a2 = a0
eb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hg = hf & 255
	mx = int32(*(*uint8)(unsafe.Add(a, uint32(hg)+uint32(_consts[115]))))
	hh = 0
	hi = base.B2i32(hg != 95) & base.B2i32(mx&6 == hh)
	if hi == hh {
		goto ec
	}
	hl = a2
ed:
	if 245 < uint32((a1-58)&255) {
		goto P
	}
	G = hl
	hm = hi
	goto dm
ec:
	hj = a2 + 1
	hk = int32(*(*uint8)(unsafe.Add(a, uint32(a2+(F+1)))))
	if hk != 0 {
		hf = hk
		a2 = hj
		goto eb
	}
	hl = hj
	goto ed
m:
	hs = 60
	goto dq
g:
	hr = int32(*(*uint8)(unsafe.Add(a, uint32(a3)+uint32(_consts[116]))))
	if hr != 0 {
		hp = hr
		goto dn
	}
	goto m
ds:
	c7 = F
	a4 = c5
	hv = c6
ee:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*uint8)(unsafe.Add(a, uint32(h+a4))) = uint8(hv)
	hw = a4 + 1
	mL = int32(*(*uint8)(unsafe.Add(a, uint32(c7))))
	if mL != 34 {
		goto ef
	}
	mM = 34
	*(*uint8)(unsafe.Add(a, uint32(h+hw))) = uint8(mM)
	c8 = a4 + 2
eg:
	hx = c7 + 1
	hy = int32(*(*uint8)(unsafe.Add(a, uint32(hx))))
	if hy != 0 {
		c7 = hx
		a4 = c8
		hv = hy
		goto ee
	}
	a5 = c8
	goto dt
ef:
	c8 = hw
	goto eg
du:
	mN = 34
	*(*uint8)(unsafe.Add(a, uint32(h+a5))) = uint8(mN)
	c9 = a5 + 1
	goto dv
dw:
	m.StepsLeft = b - 1
	mQ = Fn17670(m, da)
	a = m.M
	b = m.StepsLeft
	a6 = mQ & 1073741823
	goto dx
dy:
	base.MemoryCopy(m, h+hz, da, a6)
	goto dz
dA:
	hB = 8897258
	goto dB
dC:
	a7 = 1
	goto dD
dF:
	base.MemoryCopy(m, h+db, hB, a7)
	goto dG
dH:
	hE = ba
	bb = a9
eh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hF = hE & 255
	mS = int32(*(*uint8)(unsafe.Add(a, uint32(hF)+uint32(_consts[115]))))
	hG = 0
	hH = base.B2i32(hF != 95) & base.B2i32(mS&6 == hG)
	if hH == hG {
		goto ei
	}
	hK = bb
ej:
	if 245 < uint32((ba-58)&255) {
		goto Q
	}
	I = hK
	hL = hH
	goto dI
ei:
	hI = bb + 1
	hJ = int32(*(*uint8)(unsafe.Add(a, uint32(bb+(H+1)))))
	if hJ != 0 {
		hE = hJ
		bb = hI
		goto eh
	}
	hK = hI
	goto ej
n:
	hR = 60
	goto dM
h:
	hQ = int32(*(*uint8)(unsafe.Add(a, uint32(bc)+uint32(_consts[116]))))
	if hQ != 0 {
		hO = hQ
		goto dJ
	}
	goto n
dO:
	di = H
	bd = dg
	hU = dh
ek:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*uint8)(unsafe.Add(a, uint32(h+bd))) = uint8(hU)
	hV = bd + 1
	m6 = int32(*(*uint8)(unsafe.Add(a, uint32(di))))
	if m6 != 34 {
		goto el
	}
	m7 = 34
	*(*uint8)(unsafe.Add(a, uint32(h+hV))) = uint8(m7)
	dj = bd + 2
em:
	hW = di + 1
	hX = int32(*(*uint8)(unsafe.Add(a, uint32(hW))))
	if hX != 0 {
		di = hW
		bd = dj
		hU = hX
		goto ek
	}
	be = dj
	goto dP
el:
	dj = hV
	goto em
dQ:
	m8 = 34
	*(*uint8)(unsafe.Add(a, uint32(h+be))) = uint8(m8)
	dk = be + 1
	goto dR
dS:
	m.StepsLeft = b - 1
	nb = Fn17670(m, dl)
	a = m.M
	b = m.StepsLeft
	bf = nb & 1073741823
	goto dT
dU:
	base.MemoryCopy(m, h+hY, dl, bf)
	goto dV
dW:
	do = 2
	goto dX
dY:
	h0 = 8918408
	goto dZ
cr:
	dp = f + 204
	goto cs
ct:
	ne = *(*int32)(unsafe.Add(a, uint32(dp)+4))
	h4 = ne + h3
	goto cu
cv:
	h5 = 8779430
	goto cw
cy:
	h7 = 8414194
	goto cz
cA:
	nA = *(*int32)(unsafe.Add(a, uint32(g)+16))
	nB = *(*int32)(unsafe.Add(a, uint32(nA+L<<4)))
	nC = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = nC
	*(*int32)(unsafe.Add(a, uint32(c))) = nB
	h9 = 0
	m.StepsLeft = b - 1
	nD = Fn15483(m, g, 8925713, c)
	a = m.M
	b = m.StepsLeft
	nE = m.ExcPending
	if nE != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	nF = Fn15896(m, i, 152, 1, h9, h9, nD, -7)
	a = m.M
	b = m.StepsLeft
	nG = m.ExcPending
	if nG != 0 {
		goto a
	}
	goto cB
bT:
	nM = int32(*(*uint8)(unsafe.Add(a, uint32(g)+83)))
	if nM != 0 {
		k = c
		goto b
	}
	nN = int32(*(*uint8)(unsafe.Add(a, uint32(g)+84)))
	if nN != 0 {
		k = c
		goto b
	}
	nO = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+83)) = uint8(nO)
	nP = *(*int32)(unsafe.Add(a, uint32(g)+220))
	if 0 < nP {
		goto en
	}
eo:
	ia = 0
	*(*uint16)(unsafe.Add(a, uint32(g)+316)) = uint16(ia)
	nQ = *(*int32)(unsafe.Add(a, uint32(g)+312))
	*(*int32)(unsafe.Add(a, uint32(g)+312)) = nQ + 1
	ib = *(*int32)(unsafe.Add(a, uint32(g)+280))
	if ib == ia {
		k = c
		goto b
	}
	m.StepsLeft = b - 1
	Fn15384(m, ib, 8394575, 0)
	a = m.M
	b = m.StepsLeft
	nR = m.ExcPending
	if nR != 0 {
		goto a
	}
	ic = *(*int32)(unsafe.Add(a, uint32(g)+280))
	*(*int32)(unsafe.Add(a, uint32(ic)+12)) = 7
	id = *(*int32)(unsafe.Add(a, uint32(ic)+164))
	if id == 0 {
		k = c
		goto b
	}
	ag = id
ep:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = 7
	nS = *(*int32)(unsafe.Add(a, uint32(ag)+40))
	*(*int32)(unsafe.Add(a, uint32(ag)+40)) = nS + 1
	ie = *(*int32)(unsafe.Add(a, uint32(ag)+164))
	if ie != 0 {
		ag = ie
		goto ep
	}
	k = c
	goto b
en:
	*(*int32)(unsafe.Add(a, uint32(g)+304)) = 1
	goto eo
bV:
	ik = cl
	goto bW
}
