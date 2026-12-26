package p9

import (
	base "github.com/syumai/go-php/internal/internal/wasm2go/base"
	_ "github.com/syumai/go-php/internal/internal/wasm2go/p8"
	"math"
	"unsafe"
)

func Fn226(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var a3, c, a4, a5, a6, a7, a8, d, a9, F, ba, f, bb, bc, bd, G int32
	var be, H, bf, bg, g, bh, bi, bj, I, bk, J, bl, K, bm, h, bn int32
	var bo, bp, L, bq, N, br, bs, i, bt, bu, bv, O, bw, P, bx, by int32
	var j, bz, bA, bB, Q, bC, R, bD, bE, k, bF, bG, bH, S, bI, T int32
	var bJ, bK, l, bL, bM, bN, U, bO, V, bP, bQ, n, bR, bS, bT, W int32
	var bU, X, bV, bW, o, bX, bY, bZ, Y, b0, Z, b1, e, b2, aa, b3 int32
	var b4, b5, b6, ab, b7, ac, b8, b9, p, ca, cb, ad, ae, cc, af, cd int32
	var ag, ce, cf, cg, ch, ci, cj, ck, z, cl, cm, q, cn, co, ah, ai int32
	var cp, aj, cq, ak, cr, al, cs, ct, cu, cv, cw, cx, A, cy, cz, r int32
	var cA, cB, am, an, cC, ao, cD, ap, cE, cF, cG, cH, cI, cJ, cK, B int32
	var cL, cM, s, cN, cO, aq, ar, cP, as, cQ, at, cR, cS, cT, cU, cV int32
	var cW, cX, E, cY, au, cZ, c0, c1, c2, c3, c4, c5, c6, C, c7, c8 int32
	var t, c9, da, av, aw, db, ax, dc, ay, dd, de, df, dg, dh, di, dj int32
	var u, dk, az, dl, dm, dn, do, aA, dp, dq, dr, ds, dt, v, du, dv int32
	var aB, aC, dw, aD, dx, aE, dy, dz, dA, dB, dC, dD, dE, y, dF, aF int32
	var dG, dH, dI, dJ, dK, w, dL, dM, aG, aH, dN, aI, dO, aJ, dP, dQ int32
	var dR, dS, dT, dU, dV, aK, D, dW, dX, x, dY, dZ, aL, aM, d0, aN int32
	var d1, aO, d2, d3, d4 int32
	var aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2 int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = bc, bi, bo, bu, bA, bG, bM, bS, bY, b5, cs, cS, c1, de, dn, dr
	_, _ = dI, d3
	a3 = m.G0
	c = a3 - 688
	m.G0 = c
	m.StepsLeft = b - 1
	Fn5199(m, 11159452, 8, 9, 1)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	a5 = 0
	base.MemoryFill(m, c+360, a5, int32(328))
	a6 = *(*int32)(unsafe.Add(a, _consts[0]))
	m.StepsLeft = b - 1
	a7 = m.T0[a6].(func(*base.Module, int32, int32, int32) int32)(m, 8480291, 9, 1)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+676)) = 8581744
	*(*int32)(unsafe.Add(a, uint32(c)+596)) = 10147600
	*(*int32)(unsafe.Add(a, uint32(c)+364)) = a7
	m.StepsLeft = b - 1
	d = Fn3526(m, c+360, 0, 32)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+352)) = 4
	F = 1
	*(*int32)(unsafe.Add(a, uint32(c)+344)) = F
	ba = *(*int32)(unsafe.Add(a, _consts[0]))
	m.StepsLeft = b - 1
	f = m.T0[ba].(func(*base.Module, int32, int32, int32) int32)(m, 8522427, 12, F)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	aP = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+112)) = aP
	*(*int64)(unsafe.Add(a, uint32(c)+320)) = aP
	m.StepsLeft = b - 1
	bc = Fn3553(m, d, f, c+344, 1, 0, c+112)
	a = m.M
	b = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if G&64 != 0 {
		goto c
	}
	be = *(*int32)(unsafe.Add(a, uint32(f)))
	H = be + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = H
	if H != 0 {
		goto c
	}
	if G&128 == 0 {
		goto t
	}
	m.StepsLeft = b - 1
	Fn7239(m, f)
	a = m.M
	b = m.StepsLeft
c:
	*(*int32)(unsafe.Add(a, uint32(c)+336)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+328)) = 2
	bg = *(*int32)(unsafe.Add(a, _consts[0]))
	m.StepsLeft = b - 1
	g = m.T0[bg].(func(*base.Module, int32, int32, int32) int32)(m, 8527017, 15, 1)
	a = m.M
	b = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	aQ = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+104)) = aQ
	*(*int64)(unsafe.Add(a, uint32(c)+312)) = aQ
	m.StepsLeft = b - 1
	bi = Fn3553(m, d, g, c+328, 1, 0, c+104)
	a = m.M
	b = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if I&64 != 0 {
		goto d
	}
	bk = *(*int32)(unsafe.Add(a, uint32(g)))
	J = bk + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = J
	if J != 0 {
		goto d
	}
	if I&128 == 0 {
		goto u
	}
	m.StepsLeft = b - 1
	Fn7239(m, g)
	a = m.M
	b = m.StepsLeft
d:
	K = 4
	*(*int32)(unsafe.Add(a, uint32(c)+304)) = K
	*(*int32)(unsafe.Add(a, uint32(c)+296)) = K
	bm = *(*int32)(unsafe.Add(a, _consts[0]))
	m.StepsLeft = b - 1
	h = m.T0[bm].(func(*base.Module, int32, int32, int32) int32)(m, 8532737, 13, 1)
	a = m.M
	b = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	aR = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = aR
	*(*int64)(unsafe.Add(a, uint32(c)+288)) = aR
	m.StepsLeft = b - 1
	bo = Fn3553(m, d, h, c+296, 1, 0, c+96)
	a = m.M
	b = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if L&64 != 0 {
		goto e
	}
	bq = *(*int32)(unsafe.Add(a, uint32(h)))
	N = bq + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = N
	if N != 0 {
		goto e
	}
	if L&128 == 0 {
		goto v
	}
	m.StepsLeft = b - 1
	Fn7239(m, h)
	a = m.M
	b = m.StepsLeft
e:
	*(*int32)(unsafe.Add(a, uint32(c)+280)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+272)) = 8
	bs = *(*int32)(unsafe.Add(a, _consts[0]))
	m.StepsLeft = b - 1
	i = m.T0[bs].(func(*base.Module, int32, int32, int32) int32)(m, 8519263, 15, 1)
	a = m.M
	b = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	aS = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = aS
	*(*int64)(unsafe.Add(a, uint32(c)+264)) = aS
	m.StepsLeft = b - 1
	bu = Fn3553(m, d, i, c+272, 1, 0, c+88)
	a = m.M
	b = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if O&64 != 0 {
		goto f
	}
	bw = *(*int32)(unsafe.Add(a, uint32(i)))
	P = bw + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = P
	if P != 0 {
		goto f
	}
	if O&128 == 0 {
		goto w
	}
	m.StepsLeft = b - 1
	Fn7239(m, i)
	a = m.M
	b = m.StepsLeft
f:
	*(*int32)(unsafe.Add(a, uint32(c)+256)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+248)) = 16
	by = *(*int32)(unsafe.Add(a, _consts[0]))
	m.StepsLeft = b - 1
	j = m.T0[by].(func(*base.Module, int32, int32, int32) int32)(m, 8521231, 21, 1)
	a = m.M
	b = m.StepsLeft
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	aT = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = aT
	*(*int64)(unsafe.Add(a, uint32(c)+240)) = aT
	m.StepsLeft = b - 1
	bA = Fn3553(m, d, j, c+248, 1, 0, c+80)
	a = m.M
	b = m.StepsLeft
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if Q&64 != 0 {
		goto g
	}
	bC = *(*int32)(unsafe.Add(a, uint32(j)))
	R = bC + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = R
	if R != 0 {
		goto g
	}
	if Q&128 == 0 {
		goto x
	}
	m.StepsLeft = b - 1
	Fn7239(m, j)
	a = m.M
	b = m.StepsLeft
g:
	*(*int32)(unsafe.Add(a, uint32(c)+232)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+224)) = 32
	bE = *(*int32)(unsafe.Add(a, _consts[0]))
	m.StepsLeft = b - 1
	k = m.T0[bE].(func(*base.Module, int32, int32, int32) int32)(m, 8525048, 16, 1)
	a = m.M
	b = m.StepsLeft
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	aU = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = aU
	*(*int64)(unsafe.Add(a, uint32(c)+216)) = aU
	m.StepsLeft = b - 1
	bG = Fn3553(m, d, k, c+224, 1, 0, c+72)
	a = m.M
	b = m.StepsLeft
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if S&64 != 0 {
		goto h
	}
	bI = *(*int32)(unsafe.Add(a, uint32(k)))
	T = bI + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = T
	if T != 0 {
		goto h
	}
	if S&128 == 0 {
		goto y
	}
	m.StepsLeft = b - 1
	Fn7239(m, k)
	a = m.M
	b = m.StepsLeft
h:
	*(*int32)(unsafe.Add(a, uint32(c)+208)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+200)) = 64
	bK = *(*int32)(unsafe.Add(a, _consts[0]))
	m.StepsLeft = b - 1
	l = m.T0[bK].(func(*base.Module, int32, int32, int32) int32)(m, 8521215, 15, 1)
	a = m.M
	b = m.StepsLeft
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	aV = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = aV
	*(*int64)(unsafe.Add(a, uint32(c)+192)) = aV
	m.StepsLeft = b - 1
	bM = Fn3553(m, d, l, c+200, 1, 0, c+64)
	a = m.M
	b = m.StepsLeft
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if U&64 != 0 {
		goto i
	}
	bO = *(*int32)(unsafe.Add(a, uint32(l)))
	V = bO + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = V
	if V != 0 {
		goto i
	}
	if U&128 == 0 {
		goto z
	}
	m.StepsLeft = b - 1
	Fn7239(m, l)
	a = m.M
	b = m.StepsLeft
i:
	*(*int32)(unsafe.Add(a, uint32(c)+184)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+176)) = 127
	bQ = *(*int32)(unsafe.Add(a, _consts[0]))
	m.StepsLeft = b - 1
	n = m.T0[bQ].(func(*base.Module, int32, int32, int32) int32)(m, 8528075, 10, 1)
	a = m.M
	b = m.StepsLeft
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	aW = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = aW
	*(*int64)(unsafe.Add(a, uint32(c)+168)) = aW
	m.StepsLeft = b - 1
	bS = Fn3553(m, d, n, c+176, 1, 0, c+56)
	a = m.M
	b = m.StepsLeft
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if W&64 != 0 {
		goto j
	}
	bU = *(*int32)(unsafe.Add(a, uint32(n)))
	X = bU + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = X
	if X != 0 {
		goto j
	}
	if W&128 == 0 {
		goto A
	}
	m.StepsLeft = b - 1
	Fn7239(m, n)
	a = m.M
	b = m.StepsLeft
j:
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = 128
	bW = *(*int32)(unsafe.Add(a, _consts[0]))
	m.StepsLeft = b - 1
	o = m.T0[bW].(func(*base.Module, int32, int32, int32) int32)(m, 8532100, 13, 1)
	a = m.M
	b = m.StepsLeft
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	aX = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = aX
	*(*int64)(unsafe.Add(a, uint32(c)+144)) = aX
	m.StepsLeft = b - 1
	bY = Fn3553(m, d, o, c+152, 1, 0, c+48)
	a = m.M
	b = m.StepsLeft
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if Y&64 != 0 {
		goto k
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(o)))
	Z = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = Z
	if Z != 0 {
		goto k
	}
	if Y&128 == 0 {
		goto B
	}
	m.StepsLeft = b - 1
	Fn7239(m, o)
	a = m.M
	b = m.StepsLeft
k:
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = 0
	m.StepsLeft = b - 1
	e = Fn5420(m, 24)
	a = m.M
	b = m.StepsLeft
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 21474836480
	*(*int64)(unsafe.Add(a, uint32(e))) = 644245094401
	aa = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+21)) = uint8(aa)
	b3 = int32(*(*uint8)(unsafe.Add(a, _consts[1])))
	*(*uint8)(unsafe.Add(a, uint32(e)+20)) = uint8(b3)
	b4 = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = b4
	aY = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+120)) = aY
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = aY
	m.StepsLeft = b - 1
	b5 = Fn3541(m, d, e, c+128, 1, aa, c+40)
	a = m.M
	b = m.StepsLeft
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if ab&64 != 0 {
		goto l
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(e)))
	ac = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ac
	if ac != 0 {
		goto l
	}
	if ab&128 == 0 {
		goto C
	}
	m.StepsLeft = b - 1
	Fn7239(m, e)
	a = m.M
	b = m.StepsLeft
l:
	b9 = *(*int32)(unsafe.Add(a, _consts[0]))
	m.StepsLeft = b - 1
	p = m.T0[b9].(func(*base.Module, int32, int32, int32) int32)(m, 8480291, 9, 1)
	a = m.M
	b = m.StepsLeft
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	ad = 0
	m.StepsLeft = b - 1
	ae = Fn222(m, d+300, p, 1, base.B2i32(cb != 2), ad, ad)
	a = m.M
	b = m.StepsLeft
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if af&64 != 0 {
		goto m
	}
	cd = *(*int32)(unsafe.Add(a, uint32(p)))
	ag = cd + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ag
	if ag != 0 {
		goto m
	}
	if af&128 == 0 {
		goto D
	}
	m.StepsLeft = b - 1
	Fn7239(m, p)
	a = m.M
	b = m.StepsLeft
m:
	*(*int32)(unsafe.Add(a, uint32(ae)+48)) = 4
	*(*int32)(unsafe.Add(a, uint32(ae)+40)) = 1
	*(*int32)(unsafe.Add(a, _consts[3])) = d
	m.StepsLeft = b - 1
	cf = Fn224(m, d)
	a = m.M
	b = m.StepsLeft
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(cf)+8)) = 10
	ch = 0
	base.MemoryFill(m, c+360, ch, int32(328))
	ci = *(*int32)(unsafe.Add(a, _consts[0]))
	m.StepsLeft = b - 1
	cj = m.T0[ci].(func(*base.Module, int32, int32, int32) int32)(m, 8491091, 20, 1)
	a = m.M
	b = m.StepsLeft
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+676)) = 8581840
	*(*int32)(unsafe.Add(a, uint32(c)+596)) = 10147600
	*(*int32)(unsafe.Add(a, uint32(c)+364)) = cj
	m.StepsLeft = b - 1
	z = Fn3526(m, c+360, 0, 32)
	a = m.M
	b = m.StepsLeft
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	cm = *(*int32)(unsafe.Add(a, _consts[0]))
	m.StepsLeft = b - 1
	q = m.T0[cm].(func(*base.Module, int32, int32, int32) int32)(m, 8480291, 9, 1)
	a = m.M
	b = m.StepsLeft
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	co = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	ah = 0
	m.StepsLeft = b - 1
	ai = Fn222(m, z+300, q, 1, base.B2i32(co != 2), ah, ah)
	a = m.M
	b = m.StepsLeft
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if aj&64 != 0 {
		goto n
	}
	cq = *(*int32)(unsafe.Add(a, uint32(q)))
	ak = cq + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ak
	if ak != 0 {
		goto n
	}
	if aj&128 == 0 {
		goto E
	}
	m.StepsLeft = b - 1
	Fn7239(m, q)
	a = m.M
	b = m.StepsLeft
n:
	al = 4
	*(*int32)(unsafe.Add(a, uint32(ai)+48)) = al
	*(*int32)(unsafe.Add(a, uint32(ai)+40)) = al
	*(*int32)(unsafe.Add(a, _consts[4])) = z
	m.StepsLeft = b - 1
	cs = Fn224(m, z)
	a = m.M
	b = m.StepsLeft
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	cu = 0
	base.MemoryFill(m, c+360, cu, int32(328))
	cv = *(*int32)(unsafe.Add(a, _consts[0]))
	m.StepsLeft = b - 1
	cw = m.T0[cv].(func(*base.Module, int32, int32, int32) int32)(m, 8424487, 22, 1)
	a = m.M
	b = m.StepsLeft
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+676)) = 8581920
	*(*int32)(unsafe.Add(a, uint32(c)+596)) = 10147600
	*(*int32)(unsafe.Add(a, uint32(c)+364)) = cw
	m.StepsLeft = b - 1
	A = Fn3526(m, c+360, 0, 32)
	a = m.M
	b = m.StepsLeft
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	cz = *(*int32)(unsafe.Add(a, _consts[0]))
	m.StepsLeft = b - 1
	r = m.T0[cz].(func(*base.Module, int32, int32, int32) int32)(m, 8480291, 9, 1)
	a = m.M
	b = m.StepsLeft
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	am = 0
	m.StepsLeft = b - 1
	an = Fn222(m, A+300, r, 1, base.B2i32(cB != 2), am, am)
	a = m.M
	b = m.StepsLeft
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if ao&64 != 0 {
		goto o
	}
	cD = *(*int32)(unsafe.Add(a, uint32(r)))
	ap = cD + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ap
	if ap != 0 {
		goto o
	}
	if ao&128 == 0 {
		goto F
	}
	m.StepsLeft = b - 1
	Fn7239(m, r)
	a = m.M
	b = m.StepsLeft
o:
	*(*int32)(unsafe.Add(a, uint32(an)+48)) = 4
	*(*int32)(unsafe.Add(a, uint32(an)+40)) = 1
	*(*int32)(unsafe.Add(a, _consts[5])) = A
	m.StepsLeft = b - 1
	cF = Fn224(m, A)
	a = m.M
	b = m.StepsLeft
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(cF)+8)) = 11
	cH = 0
	base.MemoryFill(m, c+360, cH, int32(328))
	cI = *(*int32)(unsafe.Add(a, _consts[0]))
	m.StepsLeft = b - 1
	cJ = m.T0[cI].(func(*base.Module, int32, int32, int32) int32)(m, 8441695, 18, 1)
	a = m.M
	b = m.StepsLeft
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+676)) = 8581984
	*(*int32)(unsafe.Add(a, uint32(c)+596)) = 10147600
	*(*int32)(unsafe.Add(a, uint32(c)+364)) = cJ
	m.StepsLeft = b - 1
	B = Fn3526(m, c+360, 0, 8224)
	a = m.M
	b = m.StepsLeft
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	cM = *(*int32)(unsafe.Add(a, _consts[0]))
	m.StepsLeft = b - 1
	s = m.T0[cM].(func(*base.Module, int32, int32, int32) int32)(m, 8480291, 9, 1)
	a = m.M
	b = m.StepsLeft
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	aq = 0
	m.StepsLeft = b - 1
	ar = Fn222(m, B+300, s, 1, base.B2i32(cO != 2), aq, aq)
	a = m.M
	b = m.StepsLeft
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if as&64 != 0 {
		goto p
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(s)))
	at = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = at
	if at != 0 {
		goto p
	}
	if as&128 == 0 {
		goto G
	}
	m.StepsLeft = b - 1
	Fn7239(m, s)
	a = m.M
	b = m.StepsLeft
p:
	*(*int32)(unsafe.Add(a, uint32(ar)+48)) = 4
	*(*int32)(unsafe.Add(a, uint32(ar)+40)) = 32
	*(*int32)(unsafe.Add(a, _consts[6])) = B
	m.StepsLeft = b - 1
	cS = Fn224(m, B)
	a = m.M
	b = m.StepsLeft
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	base.MemoryCopy(m, int32(11159508), int32(10147600), int32(100))
	cU = 0
	*(*int32)(unsafe.Add(a, _consts[7])) = 12
	base.MemoryFill(m, c+360, cU, int32(328))
	cV = *(*int32)(unsafe.Add(a, _consts[0]))
	m.StepsLeft = b - 1
	cW = m.T0[cV].(func(*base.Module, int32, int32, int32) int32)(m, 8479577, 23, 1)
	a = m.M
	b = m.StepsLeft
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+676)) = 8582048
	*(*int32)(unsafe.Add(a, uint32(c)+596)) = 10147600
	*(*int32)(unsafe.Add(a, uint32(c)+364)) = cW
	m.StepsLeft = b - 1
	E = Fn3526(m, c+360, 0, 536879136)
	a = m.M
	b = m.StepsLeft
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	aZ = 4389456576512
	*(*int64)(unsafe.Add(a, uint32(c)+328)) = aZ
	au = 0
	*(*int32)(unsafe.Add(a, uint32(c)+352)) = au
	cZ = *(*int32)(unsafe.Add(a, _consts[8]))
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)+88))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = aZ
	m.StepsLeft = b - 1
	c1 = Fn3541(m, E, c0, c+344, 132, au, c+32)
	a = m.M
	b = m.StepsLeft
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	c3 = 0
	*(*int32)(unsafe.Add(a, _consts[9])) = E
	*(*int32)(unsafe.Add(a, uint32(E)+236)) = 11159508
	base.MemoryFill(m, c+360, c3, int32(328))
	c4 = *(*int32)(unsafe.Add(a, _consts[0]))
	m.StepsLeft = b - 1
	c5 = m.T0[c4].(func(*base.Module, int32, int32, int32) int32)(m, 8492952, 8, 1)
	a = m.M
	b = m.StepsLeft
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+676)) = 8582224
	*(*int32)(unsafe.Add(a, uint32(c)+596)) = 10147600
	*(*int32)(unsafe.Add(a, uint32(c)+364)) = c5
	m.StepsLeft = b - 1
	C = Fn3526(m, c+360, 0, 8224)
	a = m.M
	b = m.StepsLeft
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	c8 = *(*int32)(unsafe.Add(a, _consts[0]))
	m.StepsLeft = b - 1
	t = m.T0[c8].(func(*base.Module, int32, int32, int32) int32)(m, 8480291, 9, 1)
	a = m.M
	b = m.StepsLeft
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	da = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	av = 0
	m.StepsLeft = b - 1
	aw = Fn222(m, C+300, t, 1, base.B2i32(da != 2), av, av)
	a = m.M
	b = m.StepsLeft
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if ax&64 != 0 {
		goto q
	}
	dc = *(*int32)(unsafe.Add(a, uint32(t)))
	ay = dc + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ay
	if ay != 0 {
		goto q
	}
	if ax&128 == 0 {
		goto H
	}
	m.StepsLeft = b - 1
	Fn7239(m, t)
	a = m.M
	b = m.StepsLeft
q:
	*(*int32)(unsafe.Add(a, uint32(aw)+48)) = 4
	*(*int32)(unsafe.Add(a, uint32(aw)+40)) = 12
	*(*int32)(unsafe.Add(a, _consts[10])) = C
	m.StepsLeft = b - 1
	de = Fn224(m, C)
	a = m.M
	b = m.StepsLeft
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	dg = 0
	base.MemoryFill(m, c+360, dg, int32(328))
	dh = *(*int32)(unsafe.Add(a, _consts[0]))
	m.StepsLeft = b - 1
	di = m.T0[dh].(func(*base.Module, int32, int32, int32) int32)(m, 8504496, 10, 1)
	a = m.M
	b = m.StepsLeft
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+676)) = 8582288
	*(*int32)(unsafe.Add(a, uint32(c)+596)) = 10147600
	*(*int32)(unsafe.Add(a, uint32(c)+364)) = di
	m.StepsLeft = b - 1
	u = Fn3526(m, c+360, 0, 8224)
	a = m.M
	b = m.StepsLeft
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	a0 = 283467841536
	*(*int64)(unsafe.Add(a, uint32(c)+296)) = a0
	az = 0
	*(*int32)(unsafe.Add(a, uint32(c)+352)) = az
	dl = *(*int32)(unsafe.Add(a, _consts[8]))
	dm = *(*int32)(unsafe.Add(a, uint32(dl)+108))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = a0
	m.StepsLeft = b - 1
	dn = Fn3541(m, u, dm, c+344, 129, az, c+24)
	a = m.M
	b = m.StepsLeft
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	a1 = 283467841536
	*(*int64)(unsafe.Add(a, uint32(c)+272)) = a1
	aA = 0
	*(*int32)(unsafe.Add(a, uint32(c)+336)) = aA
	dp = *(*int32)(unsafe.Add(a, _consts[8]))
	dq = *(*int32)(unsafe.Add(a, uint32(dp)+316))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = a1
	m.StepsLeft = b - 1
	dr = Fn3541(m, u, dq, c+328, 129, aA, c+16)
	a = m.M
	b = m.StepsLeft
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	dt = *(*int32)(unsafe.Add(a, _consts[0]))
	m.StepsLeft = b - 1
	v = m.T0[dt].(func(*base.Module, int32, int32, int32) int32)(m, 8480291, 9, 1)
	a = m.M
	b = m.StepsLeft
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	aB = 0
	m.StepsLeft = b - 1
	aC = Fn222(m, u+300, v, 1, base.B2i32(dv != 2), aB, aB)
	a = m.M
	b = m.StepsLeft
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if aD&64 != 0 {
		goto r
	}
	dx = *(*int32)(unsafe.Add(a, uint32(v)))
	aE = dx + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aE
	if aE != 0 {
		goto r
	}
	if aD&128 == 0 {
		goto I
	}
	m.StepsLeft = b - 1
	Fn7239(m, v)
	a = m.M
	b = m.StepsLeft
r:
	*(*int32)(unsafe.Add(a, uint32(aC)+48)) = 4
	*(*int32)(unsafe.Add(a, uint32(aC)+40)) = 87
	*(*int32)(unsafe.Add(a, _consts[11])) = u
	m.StepsLeft = b - 1
	dz = Fn224(m, u)
	a = m.M
	b = m.StepsLeft
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(dz)+8)) = 13
	dB = 0
	base.MemoryFill(m, c+360, dB, int32(328))
	dC = *(*int32)(unsafe.Add(a, _consts[0]))
	m.StepsLeft = b - 1
	dD = m.T0[dC].(func(*base.Module, int32, int32, int32) int32)(m, 8496198, 9, 1)
	a = m.M
	b = m.StepsLeft
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+676)) = 8582400
	*(*int32)(unsafe.Add(a, uint32(c)+596)) = 10147600
	*(*int32)(unsafe.Add(a, uint32(c)+364)) = dD
	m.StepsLeft = b - 1
	y = Fn3526(m, c+360, 0, 8224)
	a = m.M
	b = m.StepsLeft
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	a2 = 283467841536
	*(*int64)(unsafe.Add(a, uint32(c)+328)) = a2
	aF = 0
	*(*int32)(unsafe.Add(a, uint32(c)+352)) = aF
	dG = *(*int32)(unsafe.Add(a, _consts[8]))
	dH = *(*int32)(unsafe.Add(a, uint32(dG)+108))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = a2
	m.StepsLeft = b - 1
	dI = Fn3541(m, y, dH, c+344, 129, aF, c+8)
	a = m.M
	b = m.StepsLeft
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	dK = *(*int32)(unsafe.Add(a, _consts[0]))
	m.StepsLeft = b - 1
	w = m.T0[dK].(func(*base.Module, int32, int32, int32) int32)(m, 8480291, 9, 1)
	a = m.M
	b = m.StepsLeft
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	aG = 0
	m.StepsLeft = b - 1
	aH = Fn222(m, y+300, w, 1, base.B2i32(dM != 2), aG, aG)
	a = m.M
	b = m.StepsLeft
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if aI&64 != 0 {
		goto s
	}
	dO = *(*int32)(unsafe.Add(a, uint32(w)))
	aJ = dO + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aJ
	if aJ != 0 {
		goto s
	}
	if aI&128 == 0 {
		goto J
	}
	m.StepsLeft = b - 1
	Fn7239(m, w)
	a = m.M
	b = m.StepsLeft
s:
	*(*int32)(unsafe.Add(a, uint32(aH)+48)) = 4
	*(*int32)(unsafe.Add(a, uint32(aH)+40)) = 6
	*(*int32)(unsafe.Add(a, _consts[12])) = y
	m.StepsLeft = b - 1
	dQ = Fn224(m, y)
	a = m.M
	b = m.StepsLeft
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(dQ)+8)) = 14
	dS = 0
	base.MemoryFill(m, c+360, dS, int32(328))
	dT = *(*int32)(unsafe.Add(a, _consts[0]))
	m.StepsLeft = b - 1
	dU = m.T0[dT].(func(*base.Module, int32, int32, int32) int32)(m, 8454321, 23, 1)
	a = m.M
	b = m.StepsLeft
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	aK = 0
	*(*int32)(unsafe.Add(a, uint32(c)+676)) = aK
	*(*int32)(unsafe.Add(a, uint32(c)+596)) = 10147600
	*(*int32)(unsafe.Add(a, uint32(c)+364)) = dU
	m.StepsLeft = b - 1
	D = Fn3526(m, c+360, aK, 8224)
	a = m.M
	b = m.StepsLeft
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	dX = *(*int32)(unsafe.Add(a, _consts[0]))
	m.StepsLeft = b - 1
	x = m.T0[dX].(func(*base.Module, int32, int32, int32) int32)(m, 8480291, 9, 1)
	a = m.M
	b = m.StepsLeft
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	aL = 0
	m.StepsLeft = b - 1
	aM = Fn222(m, D+300, x, 1, base.B2i32(dZ != 2), aL, aL)
	a = m.M
	b = m.StepsLeft
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if aN&64 != 0 {
		goto b
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(x)))
	aO = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aO
	if aO != 0 {
		goto b
	}
	if aN&128 == 0 {
		goto K
	}
	m.StepsLeft = b - 1
	Fn7239(m, x)
	a = m.M
	b = m.StepsLeft
b:
	*(*int32)(unsafe.Add(a, uint32(aM)+48)) = 4
	*(*int32)(unsafe.Add(a, uint32(aM)+40)) = 127
	*(*int32)(unsafe.Add(a, _consts[13])) = D
	m.StepsLeft = b - 1
	d3 = Fn224(m, D)
	a = m.M
	b = m.StepsLeft
	d4 = m.ExcPending
	if d4 == 0 {
		m.G0 = c + 688
		m.StepsLeft = b
		return
	}
a:
	m.StepsLeft = b
	return
t:
	m.StepsLeft = b - 1
	Fn5416(m, f)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	goto c
u:
	m.StepsLeft = b - 1
	Fn5416(m, g)
	a = m.M
	b = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	goto d
v:
	m.StepsLeft = b - 1
	Fn5416(m, h)
	a = m.M
	b = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	goto e
w:
	m.StepsLeft = b - 1
	Fn5416(m, i)
	a = m.M
	b = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	goto f
x:
	m.StepsLeft = b - 1
	Fn5416(m, j)
	a = m.M
	b = m.StepsLeft
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	goto g
y:
	m.StepsLeft = b - 1
	Fn5416(m, k)
	a = m.M
	b = m.StepsLeft
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	goto h
z:
	m.StepsLeft = b - 1
	Fn5416(m, l)
	a = m.M
	b = m.StepsLeft
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	goto i
A:
	m.StepsLeft = b - 1
	Fn5416(m, n)
	a = m.M
	b = m.StepsLeft
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	goto j
B:
	m.StepsLeft = b - 1
	Fn5416(m, o)
	a = m.M
	b = m.StepsLeft
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	goto k
C:
	m.StepsLeft = b - 1
	Fn5416(m, e)
	a = m.M
	b = m.StepsLeft
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	goto l
D:
	m.StepsLeft = b - 1
	Fn5416(m, p)
	a = m.M
	b = m.StepsLeft
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	goto m
E:
	m.StepsLeft = b - 1
	Fn5416(m, q)
	a = m.M
	b = m.StepsLeft
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	goto n
F:
	m.StepsLeft = b - 1
	Fn5416(m, r)
	a = m.M
	b = m.StepsLeft
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	goto o
G:
	m.StepsLeft = b - 1
	Fn5416(m, s)
	a = m.M
	b = m.StepsLeft
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	goto p
H:
	m.StepsLeft = b - 1
	Fn5416(m, t)
	a = m.M
	b = m.StepsLeft
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	goto q
I:
	m.StepsLeft = b - 1
	Fn5416(m, v)
	a = m.M
	b = m.StepsLeft
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	goto r
J:
	m.StepsLeft = b - 1
	Fn5416(m, w)
	a = m.M
	b = m.StepsLeft
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	goto s
K:
	m.StepsLeft = b - 1
	Fn5416(m, x)
	a = m.M
	b = m.StepsLeft
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn670(m *base.Module) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aS, cw, cx, cy, cz, cA, cB, cC, cD, aT, cE, cF, cG, cH, cI, cJ int64
	var cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ int64
	var c0, c1, c2, c3, c4, c5, c6, c7, c8, c9, da, db, dc, dd, de, df int64
	var dg, dh, di, dj, dk, dl, dm, dn, do, dp int64
	var dq, c, aU, aV, z, g, l, aj, R, r, h, aW, aX, aY, A, s int32
	var ak, al, dr, aZ, am, an, a0, a1, a2, t, n, a3, d, a4, ds, dt int32
	var o, a5, du, B, S, ao, dv, ap, i, a6, a7, T, aq, a8, a9, ba int32
	var bb, dw, dx, dy, C, bc, dz, bd, dA, be, bf, dB, dC, dD, D, bg int32
	var dE, bh, dF, bi, bj, bk, dG, dH, dI, E, bl, dJ, bm, dK, dL, bn int32
	var bo, dM, dN, dO, F, bp, dP, bq, dQ, dR, dS, dT, dU, ar, dV, dW int32
	var br, as, dX, dY, dZ, bs, bt, bu, d0, d1, d2, d3, at, bv, d4, d5 int32
	var au, bw, d6, d7, bx, d8, av, by, d9, ea, aw, bz, eb, bA, ec, ax int32
	var bB, ed, bC, ee, ay, bD, ef, eg, az, bE, eh, bF, ei, aA, bG, ej int32
	var ek, el, em, en, eo, bH, bI, ep, aB, bJ, eq, bK, bL, er, aC, bM int32
	var es, aD, bN, et, eu, p, U, j, bO, ev, G, bP, bQ, H, ew, I int32
	var bR, bS, J, ex, K, bT, bU, L, ey, bV, k, e, f, ez, V, aE int32
	var eA, bW, bX, bY, aF, aG, W, u, v, X, bZ, eB, b0, b1, w, eC int32
	var eD, Y, eE, b2, b3, eF, eG, b4, eH, eI, eJ, b5, b6, eK, Z, b7 int32
	var N, b8, eL, eM, eN, eO, eP, q, b9, ca, cb, eQ, O, cc, eR, cd int32
	var eS, aH, ce, eT, cf, eU, aI, aJ, cg, ch, eV, ci, eW, aa, eX, ab int32
	var P, ac, eY, cj, ck, ad, ae, cl, eZ, e0, cm, e1, e2, aK, cn, co int32
	var cp, e3, aL, e4, cq, e5, cr, cs, ct, cu, aM, aN, aO, aP, aQ, e6 int32
	var af, ag, ah, x, Q, y, e7, cv, e8, ai, aR, e9, fa, fb int32
	_ = eH
	aS = 0
	dq = m.G0
	c = dq - 3600
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(c)+3568)) = aS
	*(*int64)(unsafe.Add(a, uint32(c)+3560)) = aS
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c + 16
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 128
	aU = c + 3360
	aV = c + 160
	z = 200
	g = aU
	l = aU
	aj = aV
	R = aV
	r = 0
	h = -2
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(r)
	if uint32(l) < uint32(g+z+-1) {
		a2 = z
		t = g
		n = l
		a3 = aj
		d = R
		goto z
	}
	aW = c + 16
	if 9999 < z {
		aM = g
		aN = l
		aO = R
		aP = h
		aQ = aW
		goto g
	}
	aX = z << 1
	aY = 10000
	if aX < aY {
		goto A
	}
	A = aY
B:
	m.StepsLeft = b - 1
	s = Fn7236(m, A*17+15)
	a = m.M
	b = m.StepsLeft
	if s == 0 {
		aM = g
		aN = l
		aO = R
		aP = h
		aQ = aW
		goto g
	}
	ak = l - g
	al = ak + 1
	if al == 0 {
		goto C
	}
	base.MemoryCopy(m, s, g, al)
C:
	dr = base.I32_div_s(A+15, int32(16))
	aZ = 4
	am = s + dr<<(uint(aZ)%32)
	an = al << (uint(aZ) % 32)
	if an == 0 {
		goto D
	}
	base.MemoryCopy(m, am, aj, an)
D:
	if g != c+3360 {
		m.StepsLeft = b - 1
		Fn7239(m, g)
		a = m.M
		b = m.StepsLeft
	}
	a0 = s + ak
	a1 = am + an + -16
	if A+-1 <= ak {
		goto E
	}
	a2 = A
	t = s
	n = a0
	a3 = am
	d = a1
z:
	if r != 2 {
		goto F
	}
	af = n
	ag = d
	ah = 0
	x = h
	Q = c + 16
	y = t
h:
	if x == -2 {
		goto G
	}
	if 273 < uint32(x) {
		cv = 2
		goto H
	}
	e7 = int32(*(*int8)(unsafe.Add(a, uint32(x)+uint32(_consts[14]))))
	cv = e7
H:
	m.StepsLeft = b - 1
	Fn678(m, cv, c+3560)
	a = m.M
	b = m.StepsLeft
	e8 = m.ExcPending
	if e8 != 0 {
		goto b
	}
G:
	ai = af
	aR = ag
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ai == y {
		goto J
	}
	e9 = int32(*(*int8)(unsafe.Add(a, uint32(ai))))
	fa = int32(*(*int8)(unsafe.Add(a, uint32(e9)+uint32(_consts[15]))))
	m.StepsLeft = b - 1
	Fn678(m, fa, aR)
	a = m.M
	b = m.StepsLeft
	fb = m.ExcPending
	if fb != 0 {
		goto b
	}
	ai = ai + -1
	aR = aR + -16
	goto I
g:
	m.StepsLeft = b - 1
	Fn677(m, 8500906)
	a = m.M
	b = m.StepsLeft
	e6 = m.ExcPending
	if e6 != 0 {
		goto b
	}
	af = aN
	ag = aO
	ah = 2
	x = aP
	Q = aQ
	y = aM
	goto h
m:
	z = a2
	g = t
	l = cr + 1
	aj = a3
	R = cs
	r = ct
	h = cu
	goto y
a:
	aK = d - aq<<4
	do = *(*int64)(unsafe.Add(a, uint32(c)+152))
	*(*int64)(unsafe.Add(a, uint32(aK)+24)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(c)+144))
	*(*int64)(unsafe.Add(a, uint32(aK)+16)) = dp
	cn = n - aq
	co = int32(*(*int8)(unsafe.Add(a, uint32(cn))))
	cp = int32(*(*int8)(unsafe.Add(a, uint32(T)+uint32(_consts[16]))))
	e3 = int32(*(*int8)(unsafe.Add(a, uint32(cp)+uint32(_consts[17]))))
	aL = co + e3
	if 143 < uint32(aL) {
		goto n
	}
	e4 = int32(*(*uint8)(unsafe.Add(a, uint32(aL)+uint32(_consts[18]))))
	if e4 != co&255 {
		goto n
	}
	cq = aL + 9006496
K:
	e5 = int32(*(*int8)(unsafe.Add(a, uint32(cq))))
	cr = cn
	cs = aK + 16
	ct = e5
	cu = a7
	goto m
d:
	m.StepsLeft = b - 1
	Fn671(m, d)
	a = m.M
	b = m.StepsLeft
	e2 = m.ExcPending
	if e2 != 0 {
		goto b
	}
	goto a
E:
	af = a0
	ag = a1
	ah = 1
	x = h
	Q = c + 16
	y = s
	goto h
A:
	A = aX
	goto B
F:
	a4 = int32(*(*int8)(unsafe.Add(a, uint32(r)+uint32(_consts[19]))))
	if a4 == -46 {
		i = h
		goto i
	}
	if h != -2 {
		o = h
		goto L
	}
	m.StepsLeft = b - 1
	ds = Fn665(m, c+3560)
	a = m.M
	b = m.StepsLeft
	dt = m.ExcPending
	if dt != 0 {
		goto b
	}
	o = ds
L:
	if 1 <= o {
		goto M
	}
	a5 = 0
	B = a5
	S = a5
o:
	ao = S + a4
	if 143 < uint32(ao) {
		i = B
		goto i
	}
	dv = int32(*(*int8)(unsafe.Add(a, uint32(ao)+uint32(_consts[18]))))
	if S != dv {
		i = B
		goto i
	}
	ap = int32(*(*int8)(unsafe.Add(a, uint32(ao)+uint32(_consts[20]))))
	if ap <= 0 {
		goto N
	}
	cw = *(*int64)(unsafe.Add(a, uint32(c)+3568))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(c)+3560))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = cx
	cr = n
	cs = d + 16
	ct = ap
	cu = -2
	goto m
p:
	ad = n
	ae = d
	cl = r
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ad != t {
		goto P
	}
	af = ad
	ag = ae
	ah = 1
	x = cj
	Q = ck
	y = t
	goto h
Q:
	cf = -2
	if i == cf {
		aI = cf
		goto q
	}
	if 273 < uint32(i) {
		aI = 2
		goto q
	}
	eU = int32(*(*int8)(unsafe.Add(a, uint32(i)+uint32(_consts[14]))))
	aI = eU
q:
	*(*int32)(unsafe.Add(a, uint32(c)+3588)) = aI
	*(*int32)(unsafe.Add(a, uint32(c)+3584)) = n
	aJ = 1
	cg = 8439040
	ch = c + 16
	m.StepsLeft = b - 1
	eV = Fn676(m, c+8, c+12, c+3584)
	a = m.M
	b = m.StepsLeft
	switch eV + aJ {
	case 0:
		goto R
	case 1:
		goto S
	default:
		ab = cg
		P = ch
		ac = aJ
	}
j:
	m.StepsLeft = b - 1
	Fn677(m, ab)
	a = m.M
	b = m.StepsLeft
	eY = m.ExcPending
	if eY != 0 {
		goto b
	}
	if ac != 0 {
		aM = t
		aN = n
		aO = d
		aP = i
		aQ = P
		goto g
	}
	cj = i
	ck = P
	goto p
r:
	aq = int32(*(*int8)(unsafe.Add(a, uint32(T)+uint32(_consts[21]))))
	a8 = d + (1-aq)<<4
	cy = *(*int64)(unsafe.Add(a, uint32(a8)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+152)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(a8)))
	*(*int64)(unsafe.Add(a, uint32(c)+144)) = cz
	switch T + -4 {
	case 0:
		goto T
	case 1:
		goto U
	case 2:
		goto V
	case 3:
		goto W
	default:
		goto a
	case 5:
		goto X
	case 6:
		goto Y
	case 7:
		goto Z
	case 8:
		goto aa
	case 9:
		goto ab
	case 10:
		goto ac
	case 11:
		goto ad
	case 12:
		goto ae
	case 13:
		goto af
	case 14:
		goto ag
	case 15:
		goto ah
	case 16:
		goto ai
	case 17:
		goto aj
	case 18:
		goto ak
	case 19:
		goto al
	case 20:
		goto am
	case 21:
		goto an
	case 22:
		goto ao
	case 23:
		goto ap
	case 24:
		goto aq
	case 25:
		goto ar
	case 26:
		goto as
	case 27:
		goto at
	case 28:
		goto au
	case 29:
		goto av
	case 30:
		goto aw
	case 31:
		goto ax
	case 32:
		goto ay
	case 33:
		goto az
	case 34:
		goto aA
	case 35:
		goto aB
	case 36:
		goto aC
	case 37:
		goto aD
	case 38:
		goto aE
	case 39:
		goto aF
	case 40:
		goto aG
	case 41:
		goto aH
	case 42:
		goto aI
	case 43:
		goto aJ
	case 44:
		goto aK
	case 45:
		goto aL
	case 46:
		goto aM
	case 47:
		goto aN
	case 48:
		goto aO
	case 49:
		goto aP
	}
i:
	a6 = int32(*(*int8)(unsafe.Add(a, uint32(r)+uint32(_consts[22]))))
	if a6 == 0 {
		goto Q
	}
	a7 = i
	T = a6
	goto r
b:
	m.StepsLeft = b
	return 0
M:
	if o == 256 {
		cj = 257
		ck = c + 16
		goto p
	}
	if !(uint32(o) <= 273) {
		B = o
		S = 2
		goto o
	}
	du = int32(*(*int8)(unsafe.Add(a, uint32(o)+uint32(_consts[14]))))
	B = o
	S = du
	goto o
N:
	a7 = B
	T = 0 - ap
	goto r
aP:
	dm = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+152)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(c)+144)) = dn
	goto a
aO:
	dk = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+152)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(c)+144)) = dl
	goto a
aN:
	di = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+152)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(c)+144)) = dj
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = 1
	goto a
aM:
	dg = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+152)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(c)+144)) = dh
	goto a
aL:
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	U = p + 16
	j = *(*int32)(unsafe.Add(a, uint32(p)+12))
	bO = 0
	if U&3 == bO {
		goto s
	}
	if j == 0 {
		goto s
	}
	ev = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if ev != 58 {
		goto aQ
	}
	u = U
	v = j
e:
	X = u
	bZ = v
aR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eB = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if eB != 58 {
		goto aS
	}
	b1 = X
aT:
	if b1 != 0 {
		goto t
	}
	m.StepsLeft = b - 1
	w = Fn250(m, p)
	a = m.M
	b = m.StepsLeft
	eC = m.ExcPending
	if eC != 0 {
		goto b
	}
	if w == 0 {
		goto t
	}
	eD = int32(*(*uint8)(unsafe.Add(a, uint32(w)+8)))
	if eD == 6 {
		Z = w
		goto u
	}
	Y = *(*int32)(unsafe.Add(a, uint32(w)))
	eE = *(*int32)(unsafe.Add(a, uint32(w)+4))
	b2 = *(*int32)(unsafe.Add(a, uint32(w)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+3592)) = b2
	*(*int32)(unsafe.Add(a, uint32(c)+3588)) = eE
	*(*int32)(unsafe.Add(a, uint32(c)+3584)) = Y
	if b2&65280 == 0 {
		goto v
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	if b3&128 == 0 {
		goto aU
	}
	if b3&15 != 8 {
		goto aV
	}
aU:
	eF = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = eF + 1
v:
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3592)))
	if b4 != 11 {
		b5 = b4
		goto aW
	}
	m.StepsLeft = b - 1
	eH = Fn4814(m, c+3584, 0)
	a = m.M
	b = m.StepsLeft
	eI = m.ExcPending
	if eI != 0 {
		goto b
	}
	eJ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3592)))
	b5 = eJ
aW:
	b6 = c + 3584
	if b5&255 == 6 {
		Z = b6
		goto u
	}
	m.StepsLeft = b - 1
	Fn5114(m, c+3584)
	a = m.M
	b = m.StepsLeft
	eK = m.ExcPending
	if eK != 0 {
		goto b
	}
	Z = b6
u:
	b7 = *(*int32)(unsafe.Add(a, uint32(Z)))
	N = *(*int32)(unsafe.Add(a, uint32(b7)+12))
	b8 = N&-8 + 24
	eL = int32(*(*uint8)(unsafe.Add(a, _consts[23])))
	if eL != 1 {
		goto aX
	}
	m.StepsLeft = b - 1
	eM = Fn5420(m, b8)
	a = m.M
	b = m.StepsLeft
	eN = m.ExcPending
	if eN != 0 {
		goto b
	}
	q = eM
	b9 = 150
aY:
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = N
	ca = 0
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = ca
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = b9
	*(*int32)(unsafe.Add(a, uint32(q))) = 1
	cb = q + 16
	if N == ca {
		goto aZ
	}
	base.MemoryCopy(m, cb, b7+16, N)
aZ:
	eQ = 0
	*(*uint8)(unsafe.Add(a, uint32(cb+N))) = uint8(eQ)
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = 262
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = q
	if Z != c+3584 {
		goto f
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)+3584))
	cc = *(*int32)(unsafe.Add(a, uint32(O)+4))
	if cc&64 != 0 {
		goto f
	}
	eR = *(*int32)(unsafe.Add(a, uint32(O)))
	cd = eR + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cd
	if cd != 0 {
		goto f
	}
	if cc&128 == 0 {
		goto a0
	}
	m.StepsLeft = b - 1
	Fn7239(m, O)
	a = m.M
	b = m.StepsLeft
f:
	aH = *(*int32)(unsafe.Add(a, uint32(d)))
	ce = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	if ce&64 != 0 {
		goto a
	}
	if ce&128 == 0 {
		goto a1
	}
	m.StepsLeft = b - 1
	Fn7239(m, aH)
	a = m.M
	b = m.StepsLeft
	goto a
aK:
	dc = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+152)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(c)+144)) = dd
	goto a
aJ:
	da = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+152)) = da
	db = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(c)+144)) = db
	goto a
aI:
	c8 = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+152)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(c)+144)) = c9
	goto a
aH:
	c6 = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+152)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(c)+144)) = c7
	goto a
aG:
	c4 = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+152)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(c)+144)) = c5
	goto a
aF:
	m.StepsLeft = b - 1
	Fn672(m, c+144)
	a = m.M
	b = m.StepsLeft
	eu = m.ExcPending
	if eu != 0 {
		goto b
	}
	goto a
aE:
	c2 = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+152)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(c)+144)) = c3
	goto a
aD:
	bK = d + -48
	bL = d + -16
	m.StepsLeft = b - 1
	Fn675(m, c+144, bK, bL)
	a = m.M
	b = m.StepsLeft
	er = m.ExcPending
	if er != 0 {
		goto b
	}
	aC = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	if bM&64 != 0 {
		goto w
	}
	if bM&128 == 0 {
		goto a2
	}
	m.StepsLeft = b - 1
	Fn7239(m, aC)
	a = m.M
	b = m.StepsLeft
w:
	aD = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	if bN&64 != 0 {
		goto a
	}
	if bN&128 == 0 {
		goto a3
	}
	m.StepsLeft = b - 1
	Fn7239(m, aD)
	a = m.M
	b = m.StepsLeft
	goto a
aC:
	bI = d + -16
	m.StepsLeft = b - 1
	Fn675(m, c+144, bI, 0)
	a = m.M
	b = m.StepsLeft
	ep = m.ExcPending
	if ep != 0 {
		goto b
	}
	aB = *(*int32)(unsafe.Add(a, uint32(bI)))
	bJ = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	if bJ&64 != 0 {
		goto a
	}
	if bJ&128 == 0 {
		goto a4
	}
	m.StepsLeft = b - 1
	Fn7239(m, aB)
	a = m.M
	b = m.StepsLeft
	goto a
aB:
	bH = d + -16
	c0 = *(*int64)(unsafe.Add(a, uint32(bH)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+152)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(bH)))
	*(*int64)(unsafe.Add(a, uint32(c)+144)) = c1
	goto a
aA:
	m.StepsLeft = b - 1
	Fn674(m, 33, c+144, d, 0)
	a = m.M
	b = m.StepsLeft
	eo = m.ExcPending
	if eo != 0 {
		goto b
	}
	goto a
az:
	m.StepsLeft = b - 1
	Fn674(m, 126, c+144, d, 0)
	a = m.M
	b = m.StepsLeft
	en = m.ExcPending
	if en != 0 {
		goto b
	}
	goto a
ay:
	m.StepsLeft = b - 1
	Fn674(m, 94, c+144, d+-32, d)
	a = m.M
	b = m.StepsLeft
	em = m.ExcPending
	if em != 0 {
		goto b
	}
	goto a
ax:
	m.StepsLeft = b - 1
	Fn674(m, 38, c+144, d+-32, d)
	a = m.M
	b = m.StepsLeft
	el = m.ExcPending
	if el != 0 {
		goto b
	}
	goto a
aw:
	m.StepsLeft = b - 1
	Fn674(m, 124, c+144, d+-32, d)
	a = m.M
	b = m.StepsLeft
	ek = m.ExcPending
	if ek != 0 {
		goto b
	}
	goto a
av:
	cY = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+152)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(c)+144)) = cZ
	goto a
au:
	bF = d + -16
	m.StepsLeft = b - 1
	Fn673(m, c+144, d+-48, bF)
	a = m.M
	b = m.StepsLeft
	ei = m.ExcPending
	if ei != 0 {
		goto b
	}
	aA = *(*int32)(unsafe.Add(a, uint32(bF)))
	bG = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	if bG&64 != 0 {
		goto a
	}
	if bG&128 == 0 {
		goto a5
	}
	m.StepsLeft = b - 1
	Fn7239(m, aA)
	a = m.M
	b = m.StepsLeft
	goto a
at:
	m.StepsLeft = b - 1
	Fn673(m, c+144, d+-16, d)
	a = m.M
	b = m.StepsLeft
	eg = m.ExcPending
	if eg != 0 {
		goto b
	}
	az = *(*int32)(unsafe.Add(a, uint32(d)))
	bE = *(*int32)(unsafe.Add(a, uint32(az)+4))
	if bE&64 != 0 {
		goto a
	}
	if bE&128 == 0 {
		goto a6
	}
	m.StepsLeft = b - 1
	Fn7239(m, az)
	a = m.M
	b = m.StepsLeft
	goto a
as:
	m.StepsLeft = b - 1
	Fn673(m, c+144, d+-16, d)
	a = m.M
	b = m.StepsLeft
	ee = m.ExcPending
	if ee != 0 {
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(d)))
	bD = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	if bD&64 != 0 {
		goto a
	}
	if bD&128 == 0 {
		goto a7
	}
	m.StepsLeft = b - 1
	Fn7239(m, ay)
	a = m.M
	b = m.StepsLeft
	goto a
ar:
	bC = d + -16
	cW = *(*int64)(unsafe.Add(a, uint32(bC)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+152)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(bC)))
	*(*int64)(unsafe.Add(a, uint32(c)+144)) = cX
	goto a
aq:
	cU = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+152)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(c)+144)) = cV
	goto a
ap:
	cS = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+152)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(c)+144)) = cT
	goto a
ao:
	bA = d + -16
	m.StepsLeft = b - 1
	Fn673(m, c+144, d+-48, bA)
	a = m.M
	b = m.StepsLeft
	ec = m.ExcPending
	if ec != 0 {
		goto b
	}
	ax = *(*int32)(unsafe.Add(a, uint32(bA)))
	bB = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	if bB&64 != 0 {
		goto a
	}
	if bB&128 == 0 {
		goto a8
	}
	m.StepsLeft = b - 1
	Fn7239(m, ax)
	a = m.M
	b = m.StepsLeft
	goto a
an:
	m.StepsLeft = b - 1
	Fn673(m, c+144, d+-16, d)
	a = m.M
	b = m.StepsLeft
	ea = m.ExcPending
	if ea != 0 {
		goto b
	}
	aw = *(*int32)(unsafe.Add(a, uint32(d)))
	bz = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	if bz&64 != 0 {
		goto a
	}
	if bz&128 == 0 {
		goto a9
	}
	m.StepsLeft = b - 1
	Fn7239(m, aw)
	a = m.M
	b = m.StepsLeft
	goto a
am:
	m.StepsLeft = b - 1
	Fn673(m, c+144, d+-16, d)
	a = m.M
	b = m.StepsLeft
	d8 = m.ExcPending
	if d8 != 0 {
		goto b
	}
	av = *(*int32)(unsafe.Add(a, uint32(d)))
	by = *(*int32)(unsafe.Add(a, uint32(av)+4))
	if by&64 != 0 {
		goto a
	}
	if by&128 == 0 {
		goto ba
	}
	m.StepsLeft = b - 1
	Fn7239(m, av)
	a = m.M
	b = m.StepsLeft
	goto a
al:
	bx = d + -16
	cQ = *(*int64)(unsafe.Add(a, uint32(bx)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+152)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(bx)))
	*(*int64)(unsafe.Add(a, uint32(c)+144)) = cR
	goto a
ak:
	cO = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+152)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(c)+144)) = cP
	goto a
aj:
	cM = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+152)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(c)+144)) = cN
	goto a
ai:
	m.StepsLeft = b - 1
	Fn672(m, c+144)
	a = m.M
	b = m.StepsLeft
	d7 = m.ExcPending
	if d7 != 0 {
		goto b
	}
	goto a
ah:
	m.StepsLeft = b - 1
	Fn673(m, c+144, d+-16, d)
	a = m.M
	b = m.StepsLeft
	d5 = m.ExcPending
	if d5 != 0 {
		goto b
	}
	au = *(*int32)(unsafe.Add(a, uint32(d)))
	bw = *(*int32)(unsafe.Add(a, uint32(au)+4))
	if bw&64 != 0 {
		goto a
	}
	if bw&128 == 0 {
		goto bb
	}
	m.StepsLeft = b - 1
	Fn7239(m, au)
	a = m.M
	b = m.StepsLeft
	goto a
ag:
	m.StepsLeft = b - 1
	Fn673(m, c+144, d+-16, d)
	a = m.M
	b = m.StepsLeft
	d3 = m.ExcPending
	if d3 != 0 {
		goto b
	}
	at = *(*int32)(unsafe.Add(a, uint32(d)))
	bv = *(*int32)(unsafe.Add(a, uint32(at)+4))
	if bv&64 != 0 {
		goto a
	}
	if bv&128 == 0 {
		goto bc
	}
	m.StepsLeft = b - 1
	Fn7239(m, at)
	a = m.M
	b = m.StepsLeft
	goto a
af:
	m.StepsLeft = b - 1
	Fn672(m, c+144)
	a = m.M
	b = m.StepsLeft
	d2 = m.ExcPending
	if d2 != 0 {
		goto b
	}
	goto a
ae:
	cK = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+152)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(c)+144)) = cL
	goto a
ad:
	m.StepsLeft = b - 1
	Fn672(m, c+144)
	a = m.M
	b = m.StepsLeft
	d1 = m.ExcPending
	if d1 != 0 {
		goto b
	}
	goto a
ac:
	cI = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+152)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(c)+144)) = cJ
	goto a
ab:
	cG = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+152)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(c)+144)) = cH
	goto a
aa:
	cE = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+152)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(c)+144)) = cF
	goto a
Z:
	cC = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+152)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(c)+144)) = cD
	dS = *(*int32)(unsafe.Add(a, _consts[24]))
	if dS != 2 {
		goto a
	}
	dT = *(*int32)(unsafe.Add(a, uint32(c)+156))
	if dT == 0 {
		goto a
	}
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(c)+152)))
	if dU&255 != 6 {
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)+144))
	dV = int32(*(*int8)(unsafe.Add(a, uint32(ar)+16)))
	if 57 < dV {
		goto a
	}
	dW = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	br = 0
	m.StepsLeft = b - 1
	as = Fn5102(m, ar+16, dW, c+3576, c+3584, br, c+3580, br)
	a = m.M
	b = m.StepsLeft
	dX = m.ExcPending
	if dX != 0 {
		goto b
	}
	switch as {
	case 0:
		goto a
	default:
	case 4:
		goto bd
	}
	if as != 5 {
		goto a
	}
	dY = *(*int32)(unsafe.Add(a, uint32(c)+3580))
	if dY != 0 {
		goto a
	}
	aT = *(*int64)(unsafe.Add(a, uint32(c)+3584))
	bs = base.I32_wrap_i64(int64(uint64(aT) >> 32))
	bt = base.I32_wrap_i64(aT)
	bu = 5
be:
	m.StepsLeft = b - 1
	Fn5095(m, c+144)
	a = m.M
	b = m.StepsLeft
	d0 = m.ExcPending
	if d0 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = bu
	*(*int32)(unsafe.Add(a, uint32(c)+148)) = bs
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = bt
	goto a
Y:
	m.StepsLeft = b - 1
	Fn672(m, c+144)
	a = m.M
	b = m.StepsLeft
	dR = m.ExcPending
	if dR != 0 {
		goto b
	}
	goto a
X:
	cA = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+152)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(c)+144)) = cB
	goto a
W:
	bn = 0
	bo = *(*int32)(unsafe.Add(a, _consts[25]))
	dM = *(*int32)(unsafe.Add(a, uint32(bo)+4))
	dN = *(*int32)(unsafe.Add(a, uint32(bo)))
	m.StepsLeft = b - 1
	m.T0[dN].(func(*base.Module, int32, int32, int32, int32, int32))(m, d, bn, bn, 1, dM)
	a = m.M
	b = m.StepsLeft
	dO = m.ExcPending
	if dO != 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	bp = *(*int32)(unsafe.Add(a, uint32(F)+4))
	if bp&64 != 0 {
		goto a
	}
	dP = *(*int32)(unsafe.Add(a, uint32(F)))
	bq = dP + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bq
	if bq != 0 {
		goto a
	}
	if bp&128 == 0 {
		goto bf
	}
	m.StepsLeft = b - 1
	Fn7239(m, F)
	a = m.M
	b = m.StepsLeft
	goto a
V:
	bi = d + -64
	bj = d + -48
	bk = *(*int32)(unsafe.Add(a, _consts[25]))
	dG = *(*int32)(unsafe.Add(a, uint32(bk)+4))
	dH = *(*int32)(unsafe.Add(a, uint32(bk)))
	m.StepsLeft = b - 1
	m.T0[dH].(func(*base.Module, int32, int32, int32, int32, int32))(m, bi, d, bj, 3, dG)
	a = m.M
	b = m.StepsLeft
	dI = m.ExcPending
	if dI != 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(bi)))
	bl = *(*int32)(unsafe.Add(a, uint32(E)+4))
	if bl&64 != 0 {
		goto k
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(E)))
	bm = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bm
	if bm != 0 {
		goto k
	}
	if bl&128 == 0 {
		goto bg
	}
	m.StepsLeft = b - 1
	Fn7239(m, E)
	a = m.M
	b = m.StepsLeft
k:
	m.StepsLeft = b - 1
	Fn671(m, bj)
	a = m.M
	b = m.StepsLeft
	dL = m.ExcPending
	if dL != 0 {
		goto b
	}
	goto d
U:
	be = d + -32
	bf = *(*int32)(unsafe.Add(a, _consts[25]))
	dB = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	dC = *(*int32)(unsafe.Add(a, uint32(bf)))
	m.StepsLeft = b - 1
	m.T0[dC].(func(*base.Module, int32, int32, int32, int32, int32))(m, be, d, 0, 1, dB)
	a = m.M
	b = m.StepsLeft
	dD = m.ExcPending
	if dD != 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = *(*int32)(unsafe.Add(a, uint32(D)+4))
	if bg&64 != 0 {
		goto d
	}
	dE = *(*int32)(unsafe.Add(a, uint32(D)))
	bh = dE + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bh
	if bh != 0 {
		goto d
	}
	if bg&128 == 0 {
		goto bh
	}
	m.StepsLeft = b - 1
	Fn7239(m, D)
	a = m.M
	b = m.StepsLeft
	goto d
T:
	a9 = d + -16
	ba = 0
	bb = *(*int32)(unsafe.Add(a, _consts[25]))
	dw = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	dx = *(*int32)(unsafe.Add(a, uint32(bb)))
	m.StepsLeft = b - 1
	m.T0[dx].(func(*base.Module, int32, int32, int32, int32, int32))(m, a9, ba, ba, 2, dw)
	a = m.M
	b = m.StepsLeft
	dy = m.ExcPending
	if dy != 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(a9)))
	bc = *(*int32)(unsafe.Add(a, uint32(C)+4))
	if bc&64 != 0 {
		goto a
	}
	dz = *(*int32)(unsafe.Add(a, uint32(C)))
	bd = dz + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bd
	if bd != 0 {
		goto a
	}
	if bc&128 != 0 {
		m.StepsLeft = b - 1
		Fn7239(m, C)
		a = m.M
		b = m.StepsLeft
		goto a
	}
	m.StepsLeft = b - 1
	Fn5416(m, C)
	a = m.M
	b = m.StepsLeft
	dA = m.ExcPending
	if dA != 0 {
		goto b
	}
	goto a
bh:
	m.StepsLeft = b - 1
	Fn5416(m, D)
	a = m.M
	b = m.StepsLeft
	dF = m.ExcPending
	if dF != 0 {
		goto b
	}
	goto d
bg:
	m.StepsLeft = b - 1
	Fn5416(m, E)
	a = m.M
	b = m.StepsLeft
	dK = m.ExcPending
	if dK != 0 {
		goto b
	}
	goto k
bf:
	m.StepsLeft = b - 1
	Fn5416(m, F)
	a = m.M
	b = m.StepsLeft
	dQ = m.ExcPending
	if dQ != 0 {
		goto b
	}
	goto a
bd:
	dZ = *(*int32)(unsafe.Add(a, uint32(c)+3576))
	bs = as
	bt = dZ
	bu = 4
	goto be
bc:
	m.StepsLeft = b - 1
	Fn5416(m, at)
	a = m.M
	b = m.StepsLeft
	d4 = m.ExcPending
	if d4 != 0 {
		goto b
	}
	goto a
bb:
	m.StepsLeft = b - 1
	Fn5416(m, au)
	a = m.M
	b = m.StepsLeft
	d6 = m.ExcPending
	if d6 != 0 {
		goto b
	}
	goto a
ba:
	m.StepsLeft = b - 1
	Fn5416(m, av)
	a = m.M
	b = m.StepsLeft
	d9 = m.ExcPending
	if d9 != 0 {
		goto b
	}
	goto a
a9:
	m.StepsLeft = b - 1
	Fn5416(m, aw)
	a = m.M
	b = m.StepsLeft
	eb = m.ExcPending
	if eb != 0 {
		goto b
	}
	goto a
a8:
	m.StepsLeft = b - 1
	Fn5416(m, ax)
	a = m.M
	b = m.StepsLeft
	ed = m.ExcPending
	if ed != 0 {
		goto b
	}
	goto a
a7:
	m.StepsLeft = b - 1
	Fn5416(m, ay)
	a = m.M
	b = m.StepsLeft
	ef = m.ExcPending
	if ef != 0 {
		goto b
	}
	goto a
a6:
	m.StepsLeft = b - 1
	Fn5416(m, az)
	a = m.M
	b = m.StepsLeft
	eh = m.ExcPending
	if eh != 0 {
		goto b
	}
	goto a
a5:
	m.StepsLeft = b - 1
	Fn5416(m, aA)
	a = m.M
	b = m.StepsLeft
	ej = m.ExcPending
	if ej != 0 {
		goto b
	}
	goto a
a4:
	m.StepsLeft = b - 1
	Fn5416(m, aB)
	a = m.M
	b = m.StepsLeft
	eq = m.ExcPending
	if eq != 0 {
		goto b
	}
	goto a
a2:
	m.StepsLeft = b - 1
	Fn5416(m, aC)
	a = m.M
	b = m.StepsLeft
	es = m.ExcPending
	if es != 0 {
		goto b
	}
	goto w
a3:
	m.StepsLeft = b - 1
	Fn5416(m, aD)
	a = m.M
	b = m.StepsLeft
	et = m.ExcPending
	if et != 0 {
		goto b
	}
	goto a
t:
	de = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+152)) = de
	df = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(c)+144)) = df
	goto a
l:
	b1 = 0
	goto aT
c:
	if k == 0 {
		goto l
	}
	ez = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if ez == 58 {
		aG = e
		W = f
		goto x
	}
	if uint32(f) < 4 {
		aG = e
		W = f
		goto x
	}
	V = e
	aE = f
bi:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eA = *(*int32)(unsafe.Add(a, uint32(V)))
	bW = eA ^ 976894522
	bX = -2139062144
	if (16843008-bW|bW)&bX != bX {
		u = V
		v = aE
		goto e
	}
	bY = V + 4
	aF = aE + -4
	if 3 < uint32(aF) {
		V = bY
		aE = aF
		goto bi
	}
	aG = bY
	W = aF
x:
	if W == 0 {
		goto l
	}
	u = aG
	v = W
	goto e
s:
	k = base.B2i32(j != bO)
	e = U
	f = j
	goto c
aQ:
	G = j + -1
	bP = 0
	bQ = base.B2i32(G != bP)
	H = p + 17
	if H&3 == bP {
		k = bQ
		e = H
		f = G
		goto c
	}
	if G == 0 {
		k = bQ
		e = H
		f = G
		goto c
	}
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if ew == 58 {
		u = H
		v = G
		goto e
	}
	I = j + -2
	bR = 0
	bS = base.B2i32(I != bR)
	J = p + 18
	if J&3 == bR {
		k = bS
		e = J
		f = I
		goto c
	}
	if I == 0 {
		k = bS
		e = J
		f = I
		goto c
	}
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if ex == 58 {
		u = J
		v = I
		goto e
	}
	K = j + -3
	bT = 0
	bU = base.B2i32(K != bT)
	L = p + 19
	if L&3 == bT {
		k = bU
		e = L
		f = K
		goto c
	}
	if K == 0 {
		k = bU
		e = L
		f = K
		goto c
	}
	ey = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if ey == 58 {
		u = L
		v = K
		goto e
	}
	bV = j + -4
	k = base.B2i32(bV != 0)
	e = p + 20
	f = bV
	goto c
aS:
	b0 = bZ + -1
	if b0 != 0 {
		X = X + 1
		bZ = b0
		goto aR
	}
	goto l
aV:
	m.StepsLeft = b - 1
	Fn5099(m, c+3584)
	a = m.M
	b = m.StepsLeft
	eG = m.ExcPending
	if eG != 0 {
		goto b
	}
	goto v
aX:
	m.StepsLeft = b - 1
	eO = Fn5415(m, b8)
	a = m.M
	b = m.StepsLeft
	eP = m.ExcPending
	if eP != 0 {
		goto b
	}
	q = eO
	b9 = 22
	goto aY
a0:
	m.StepsLeft = b - 1
	Fn5416(m, O)
	a = m.M
	b = m.StepsLeft
	eS = m.ExcPending
	if eS != 0 {
		goto b
	}
	goto f
a1:
	m.StepsLeft = b - 1
	Fn5416(m, aH)
	a = m.M
	b = m.StepsLeft
	eT = m.ExcPending
	if eT != 0 {
		goto b
	}
	goto a
R:
	eW = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	aa = Fn7236(m, eW)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aa
	if aa == 0 {
		goto bj
	}
	m.StepsLeft = b - 1
	eX = Fn676(m, c+8, c+12, c+3584)
	a = m.M
	b = m.StepsLeft
	ab = aa
	P = aa
	ac = base.B2i32(eX == -2)
	goto j
S:
	ci = c + 16
	ab = ci
	P = ci
	ac = 0
	goto j
bj:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 128
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c + 16
	ab = cg
	P = ch
	ac = aJ
	goto j
P:
	eZ = int32(*(*int8)(unsafe.Add(a, uint32(cl)+uint32(_consts[15]))))
	m.StepsLeft = b - 1
	Fn678(m, eZ, ae)
	a = m.M
	b = m.StepsLeft
	e0 = m.ExcPending
	if e0 != 0 {
		goto b
	}
	cm = ad + -1
	e1 = int32(*(*int8)(unsafe.Add(a, uint32(cm))))
	ad = cm
	ae = ae + -16
	cl = e1
	goto O
n:
	cq = cp + 9006807
	goto K
J:
	if y != c+3360 {
		m.StepsLeft = b - 1
		Fn7239(m, y)
		a = m.M
		b = m.StepsLeft
	}
	if Q != c+16 {
		m.StepsLeft = b - 1
		Fn7239(m, Q)
		a = m.M
		b = m.StepsLeft
	}
	m.G0 = c + 3600
	m.StepsLeft = b
	return ah
}
func Fn805(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var cA, f3, c, aX, f4, aY, f5, cB, f6, f7, f8, f9, ga, gb, E, W int32
	var X, aZ, a0, d, a1, e, f, p, x, a2, a3, h, u, a4, gc, gd int32
	var cC, g, n, F, cD, cE, ge, a5, cF, gf, gg, Y, a6, gh, gi, gj int32
	var cG, cH, gk, Z, a7, gl, cI, cJ, cK, a8, cL, a9, ba, bb, aa, cM int32
	var gm, cN, cO, gn, gp, gq, gr, gs, y, cP, cQ, gt, gu, gv, gw, gx int32
	var gy, gz, gA, gB, gC, cR, cS, gD, ab, bc, gE, cT, cU, cV, bd, cW int32
	var be, bf, bg, ac, cX, gF, cY, cZ, gG, gH, gI, gJ, gK, bh, gL, gM int32
	var gN, gO, c0, c1, gP, ad, bi, gQ, c2, c3, c4, bj, c5, bk, bl, bm int32
	var ae, c6, gR, c7, c8, gS, gT, gU, gV, gW, c9, gX, gY, da, gZ, g0 int32
	var db, dc, g1, af, bn, g2, dd, de, df, bo, dg, bp, bq, br, ag, dh int32
	var g3, di, dj, g4, g5, g6, g7, ah, g8, g9, ha, dk, dl, hb, ai, bs int32
	var hc, dm, dn, do, bt, dp, bu, bv, bw, aj, dq, hd, dr, ds, he, hf int32
	var hg, hh, hi, hj, hk, hl, hm, hn, ho, dt, du, hp, ak, bx, hq, dv int32
	var dw, dx, by, dy, bz, G, H, al, dz, hr, dA, dB, hs, ht, hu, hv int32
	var hw, hx, hy, dC, dD, hz, am, bA, hA, dE, dF, dG, bB, dH, bC, bD int32
	var bE, an, dI, hB, dJ, dK, hC, hD, hE, hF, dL, hG, hH, hI, dM, dN int32
	var hJ, ao, bF, hK, dO, dP, dQ, bG, dR, bH, bI, bJ, ap, dS, hL, dT int32
	var dU, hM, hN, hO, hP, hQ, dV, hR, dW, bK, bL, I, z, dX, hS, hT int32
	var hU, hV, hW, hX, hY, hZ, aq, ar, as, dY, h0, dZ, d0, d1, at, bM int32
	var d2, h1, bN, h2, h3, h4, h5, d3, d4, h6, au, bO, h7, d5, d6, d7 int32
	var bP, d8, bQ, bR, bS, av, d9, h8, ea, eb, h9, ia, ib, ic, ec, id int32
	var ie, ed, ee, ig, aw, bT, ih, ef, eg, eh, bU, ei, bV, bW, bX, ax int32
	var ej, ii, ek, el, ij, ik, il, im, em, in, io, en, eo, ip, ay, bY int32
	var iq, ep, eq, er, bZ, es, b0, b1, b2, az, et, ir, eu, ev, is, it int32
	var iu, ew, iv, iw, ix, iy, ex, ey, iz, aA, b3, iA, ez, eA, eB, b4 int32
	var eC, b5, b6, b7, aB, eD, iB, eE, eF, iC, iD, iE, eG, iF, iG, eH int32
	var iH, A, eI, aC, iI, iJ, iK, aD, eJ, iL, iM, iN, iO, iP, iQ, eK int32
	var eL, iR, aE, b8, iS, eM, eN, eO, b9, eP, ca, J, K, aF, eQ, iT int32
	var eR, eS, iU, iV, o, L, iW, N, iX, cb, iY, iZ, eT, O, eU, eV int32
	var i0, cc, i1, i2, s, q, eW, i3, eX, i4, aG, P, i5, i6, i7, i8 int32
	var eY, eZ, i9, aH, cd, ja, e0, e1, e2, ce, e3, cf, aI, aJ, aK, e4 int32
	var jb, e5, e6, jc, e7, jd, je, jf, cg, jg, e8, jh, ji, jj, ch, jk int32
	var e9, jl, jm, fa, jn, jo, jp, fb, jq, jr, ci, aL, js, jt, fc, fd int32
	var ju, jv, fe, jw, jx, jy, ff, fg, cj, fh, ck, Q, fi, fj, jz, R int32
	var fk, t, r, jA, aM, jB, v, jC, aN, jD, aO, jE, S, cl, jF, aP int32
	var jG, jH, B, fl, fm, cm, fn, cn, fo, co, cp, jI, cq, jJ, cr, jK int32
	var cs, fp, ct, jL, fq, jM, jN, cu, fr, i, j, k, l, fs, ft, fu int32
	var fv, fw, jO, fx, fy int32
	var fz, w, fA, jP, fB, jQ, fC, fD, fE, T, fF, fG, fH, jR, fI, fJ int64
	var jS, U, fK, fL, fM, fN, fO, fP, fQ, fR, V, jT, jU, fS, aQ, jV int64
	var jW, jX, jY, jZ, j0, j1, j2, j3, j4, fT, aR, j5, j6, j7, j8, j9 int64
	var ka, kb, kc, kd, ke, kf, kg, kh, ki, kj, kk, kl, km, C, kn, ko int64
	var kp, fU, aS, aT, D, aU, cv, kq, kr, cw, aV, fV, aW, ks, fW, fX int64
	var cx, fY, fZ, f0, f1, f2, cy, cz, kt int64
	var ku, kv float64
	_ = iZ
	cA = 0
	f3 = m.G0
	c = f3 - 64
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = l1
	aX = *(*int32)(unsafe.Add(a, uint32(l6)))
	f4 = int32(*(*uint8)(unsafe.Add(a, uint32(l6)+4)))
	base.MemoryFill(m, c+12, cA, int32(48))
	m.StepsLeft = b - 1
	aY = Fn5389(m)
	a = m.M
	b = m.StepsLeft
	f5 = m.ExcPending
	if f5 != 0 {
		goto a
	}
	fz = 0
	*(*int64)(unsafe.Add(a, uint32(aY))) = fz
	*(*int64)(unsafe.Add(a, uint32(aY)+8)) = fz
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = aY
	m.StepsLeft = b - 1
	cB = Fn643(m)
	a = m.M
	b = m.StepsLeft
	f6 = m.ExcPending
	if f6 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = cB
	w = -9999999
	*(*int64)(unsafe.Add(a, uint32(cB))) = w
	f7 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int64)(unsafe.Add(a, uint32(f7)+16)) = w
	f8 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int64)(unsafe.Add(a, uint32(f8)+8)) = w
	f9 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int64)(unsafe.Add(a, uint32(f9)+24)) = w
	ga = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int64)(unsafe.Add(a, uint32(ga)+32)) = w
	gb = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int64)(unsafe.Add(a, uint32(gb)+40)) = w
	E = -9999999
	W = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(W)+68)) = E
	*(*int32)(unsafe.Add(a, uint32(W)+56)) = E
	*(*int64)(unsafe.Add(a, uint32(W)+48)) = w
	*(*int64)(unsafe.Add(a, uint32(W)+212)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = l4
	X = f4 & 255
	aZ = l0
	a0 = cA
	d = E
	a1 = l1
	e = E
	f = E
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = a1
	x = aZ
	a2 = 0
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	h = base.I32_extend8_s(a3)
	u = int32(*(*int8)(unsafe.Add(a, uint32(x))))
	if u == 0 {
		goto al
	}
	if h == 0 {
		fg = u
		goto r
	}
	if X == 0 {
		g = aZ
		n = a1
		goto s
	}
	a4 = u & 255
	gc = base.B2i32(a4 == X)
	if (a2|gc)&1 == 0 {
		goto am
	}
	if a2&1 == 0 {
		goto an
	}
	if a4 != X {
		goto t
	}
am:
	if u == h {
		goto ao
	}
	m.StepsLeft = b - 1
	Fn806(m, c+12, 548, 8496632, l1, p)
	a = m.M
	b = m.StepsLeft
	gd = m.ExcPending
	if gd != 0 {
		goto a
	}
ao:
	cC = p + 1
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = cC
	fx = cC
	fy = 0
ap:
	p = fx
	x = x + 1
	a2 = fy
	goto ak
a:
	m.StepsLeft = b
	return 0
u:
	jO = *(*int32)(unsafe.Add(a, uint32(c)+60))
	aZ = fs + 1
	a0 = ft
	d = fu
	a1 = jO
	e = fv
	f = fw
	goto aj
b:
	fs = i
	ft = a0
	fu = j
	fv = k
	fw = l
	goto u
j:
	fr = 1
	*(*int32)(unsafe.Add(a, uint32(bK)+184)) = fr
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = cu + fr
	if U == -9999999 {
		i = g
		j = d
		k = e
		l = f
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(bK)+24)) = fN + U
	i = g
	j = d
	k = e
	l = f
	goto b
c:
	v = *(*int32)(unsafe.Add(a, uint32(c)+52))
	kc = *(*int64)(unsafe.Add(a, uint32(v)+24))
	if kc != -9999999 {
		aN = v
		goto aq
	}
	kd = *(*int64)(unsafe.Add(a, uint32(v)+32))
	if kd != -9999999 {
		goto v
	}
	ke = *(*int64)(unsafe.Add(a, uint32(v)+40))
	if ke != -9999999 {
		goto v
	}
	kf = *(*int64)(unsafe.Add(a, uint32(v)+48))
	if kf == -9999999 {
		cl = v
		goto w
	}
v:
	*(*int64)(unsafe.Add(a, uint32(v)+24)) = 0
	jC = *(*int32)(unsafe.Add(a, uint32(c)+52))
	aN = jC
aq:
	kg = *(*int64)(unsafe.Add(a, uint32(aN)+32))
	if kg != -9999999 {
		aO = aN
		goto ar
	}
	*(*int64)(unsafe.Add(a, uint32(aN)+32)) = 0
	jD = *(*int32)(unsafe.Add(a, uint32(c)+52))
	aO = jD
ar:
	kh = *(*int64)(unsafe.Add(a, uint32(aO)+40))
	if kh != -9999999 {
		S = aO
		goto as
	}
	*(*int64)(unsafe.Add(a, uint32(aO)+40)) = 0
	jE = *(*int32)(unsafe.Add(a, uint32(c)+52))
	S = jE
as:
	ki = *(*int64)(unsafe.Add(a, uint32(S)+48))
	if ki != -9999999 {
		cl = S
		goto w
	}
	*(*int64)(unsafe.Add(a, uint32(S)+48)) = 0
	cl = S
w:
	kj = *(*int64)(unsafe.Add(a, uint32(cl)))
	if kj == -9999999 {
		goto at
	}
	if e != -9999999 {
		goto x
	}
	if f != -9999999 {
		goto x
	}
	if d == -9999999 {
		goto y
	}
x:
	m.StepsLeft = b - 1
	Fn806(m, c+12, 549, 8500133, l1, p)
	a = m.M
	b = m.StepsLeft
	jF = m.ExcPending
	if jF != 0 {
		goto a
	}
at:
	if f == -9999999 {
		goto y
	}
	aP = *(*int32)(unsafe.Add(a, uint32(c)+52))
	kk = *(*int64)(unsafe.Add(a, uint32(aP)))
	if kk != -9999999 {
		goto z
	}
	kl = *(*int64)(unsafe.Add(a, uint32(aP)+8))
	if kl != -9999999 {
		goto z
	}
	km = *(*int64)(unsafe.Add(a, uint32(aP)+16))
	if km == -9999999 {
		B = aP
		goto au
	}
z:
	m.StepsLeft = b - 1
	Fn806(m, c+12, 549, 8500133, l1, p)
	a = m.M
	b = m.StepsLeft
	jG = m.ExcPending
	if jG != 0 {
		goto a
	}
	jH = *(*int32)(unsafe.Add(a, uint32(c)+52))
	B = jH
au:
	C = base.I64_extend_i32_s(f)
	if e == -9999999 {
		goto av
	}
	fl = e
aw:
	if d == -9999999 {
		goto ax
	}
	fm = d
ay:
	m.StepsLeft = b - 1
	kn = Fn601(m, C, base.I64_extend_i32_s(fl), base.I64_extend_i32_s(fm))
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(B))) = C
	if C&3 == 0 {
		goto az
	}
	cm = 0
A:
	fU = 1
	aS = C + fU
	aT = kn + fU
	fn = cm
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aT < 1 {
		goto aB
	}
	D = aS
	aU = aT
	cn = fn
aC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cn&1 != 0 {
		goto aD
	}
	cv = 365
aE:
	if aU <= cv {
		goto aF
	}
	*(*int64)(unsafe.Add(a, uint32(B))) = D
	if D&3 == 0 {
		goto aG
	}
	cp = 0
B:
	D = D + 1
	aU = aU - cv
	cn = cp
	goto aC
r:
	cj = fg
	fh = 0
	ck = x + 1
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if fh != 0 {
		goto c
	}
	if cj&255 == 0 {
		goto c
	}
	Q = aX
aI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fi = 15
	if Q == 0 {
		R = fi
		goto C
	}
	fj = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if fj == 0 {
		R = fi
		goto C
	}
	if fj != base.I32_extend8_s(cj)&255 {
		goto aJ
	}
	jz = *(*int32)(unsafe.Add(a, uint32(Q+4)))
	R = jz
C:
	switch R + -23 {
	case 0:
		goto aK
	case 1:
		goto aL
	default:
	}
	if R == 0 {
		aM = R
		goto k
	}
	m.StepsLeft = b - 1
	Fn806(m, c+12, 539, 8410895, l1, p)
	a = m.M
	b = m.StepsLeft
	jA = m.ExcPending
	if jA != 0 {
		goto a
	}
	aM = 1
k:
	jB = int32(*(*uint8)(unsafe.Add(a, uint32(ck))))
	cj = jB
	fh = aM
	ck = ck + 1
	goto aH
al:
	if h == 0 {
		goto c
	}
	if a0&1 == 0 {
		goto aM
	}
	m.StepsLeft = b - 1
	Fn809(m, c+12, 282, 8516504, l1, p)
	a = m.M
	b = m.StepsLeft
	jx = m.ExcPending
	if jx != 0 {
		goto a
	}
aN:
	ff = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if ff == 0 {
		goto c
	}
	fg = ff
	goto r
s:
	F = aX
aO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cD = 15
	if F == 0 {
		a5 = cD
		goto D
	}
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if cE == 0 {
		a5 = cD
		goto D
	}
	if cE != u&255 {
		goto aP
	}
	ge = *(*int32)(unsafe.Add(a, uint32(F+4)))
	a5 = ge
D:
	switch a5 {
	case 0:
		fs = g
		ft = 1
		fu = d
		fv = e
		fw = f
		goto u
	case 1:
		goto aQ
	case 2, 3:
		goto aR
	case 4:
		goto aS
	default:
	case 6:
		goto aT
	case 7:
		goto aU
	case 9:
		goto aV
	case 10:
		goto aW
	case 11, 12:
		goto aX
	case 13, 14:
		goto aY
	case 16:
		goto aZ
	case 17:
		goto a0
	case 18:
		goto a1
	case 19:
		goto a2
	case 20, 21:
		goto a3
	case 22:
		goto a4
	case 23:
		goto a5
	case 24:
		goto a6
	case 25:
		goto a7
	case 26:
		goto a8
	case 27:
		goto a9
	case 28, 29:
		goto ba
	case 30, 31:
		goto bb
	case 32:
		goto bc
	case 33:
		goto bd
	case 34:
		goto be
	case 36:
		goto bf
	case 37:
		goto bg
	case 38:
		goto bh
	case 39:
		goto bi
	case 40:
		goto bj
	}
	if u == h {
		goto bk
	}
	m.StepsLeft = b - 1
	Fn806(m, c+12, 537, 8470249, l1, n)
	a = m.M
	b = m.StepsLeft
	jw = m.ExcPending
	if jw != 0 {
		goto a
	}
bk:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = n + 1
	i = g
	j = d
	k = e
	l = f
	goto b
t:
	g = x
	n = p
	goto s
an:
	if a4 == X {
		fx = p
		fy = 1
		goto ap
	}
	goto t
bd:
	ci = *(*int32)(unsafe.Add(a, uint32(c)+52))
	switch a3 + -43 {
	case 0, 2:
		goto bl
	default:
	}
bm:
	*(*int32)(unsafe.Add(a, uint32(ci)+56)) = -9999999
	m.StepsLeft = b - 1
	Fn806(m, c+12, 547, 8422599, l1, n)
	a = m.M
	b = m.StepsLeft
	jt = m.ExcPending
	if jt != 0 {
		goto a
	}
	i = g
	j = d
	k = e
	l = f
	goto b
bc:
	fa = *(*int32)(unsafe.Add(a, uint32(c)+52))
	jn = *(*int32)(unsafe.Add(a, uint32(c)+56))
	m.StepsLeft = b - 1
	jo = Fn783(m, c+60, fa+68, fa, c+8, jn, l5)
	a = m.M
	b = m.StepsLeft
	jp = m.ExcPending
	if jp != 0 {
		goto a
	}
	fb = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(fb)+56)) = jo
	jq = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if jq == 0 {
		goto bn
	}
	m.StepsLeft = b - 1
	Fn806(m, c+12, 514, 8482023, l1, n)
	a = m.M
	b = m.StepsLeft
	jr = m.ExcPending
	if jr != 0 {
		goto a
	}
	i = g
	j = d
	k = e
	l = f
	goto b
aS:
	m.StepsLeft = b - 1
	j4 = Fn793(m, c+60, 1)
	a = m.M
	b = m.StepsLeft
	jj = m.ExcPending
	if jj != 0 {
		goto a
	}
	ch = base.I32_wrap_i64(j4)
	if ch != -9999999 {
		goto bo
	}
	m.StepsLeft = b - 1
	Fn806(m, c+12, 544, 8497476, l1, n)
	a = m.M
	b = m.StepsLeft
	jk = m.ExcPending
	if jk != 0 {
		goto a
	}
	i = g
	j = -9999999
	k = e
	l = f
	goto b
be:
	m.StepsLeft = b - 1
	j3 = Fn793(m, c+60, 2)
	a = m.M
	b = m.StepsLeft
	jf = m.ExcPending
	if jf != 0 {
		goto a
	}
	cg = base.I32_wrap_i64(j3)
	if cg != -9999999 {
		goto bp
	}
	m.StepsLeft = b - 1
	Fn806(m, c+12, 542, 8497522, l1, n)
	a = m.M
	b = m.StepsLeft
	jg = m.ExcPending
	if jg != 0 {
		goto a
	}
	i = g
	j = d
	k = -9999999
	l = f
	goto b
bj:
	m.StepsLeft = b - 1
	j2 = Fn793(m, c+60, 4)
	a = m.M
	b = m.StepsLeft
	jc = m.ExcPending
	if jc != 0 {
		goto a
	}
	e7 = base.I32_wrap_i64(j2)
	if e7 != -9999999 {
		goto bq
	}
	m.StepsLeft = b - 1
	Fn806(m, c+12, 541, 8497364, l1, n)
	a = m.M
	b = m.StepsLeft
	jd = m.ExcPending
	if jd != 0 {
		goto a
	}
	i = g
	j = d
	k = e
	l = -9999999
	goto b
a9:
	aG = n + 1
br:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = aG
	P = int32(*(*int8)(unsafe.Add(a, uint32(aG))))
	i5 = 8550518
	i6 = int32(*(*uint8)(unsafe.Add(a, _consts[26])))
	if i6 != P&255 {
		goto bs
	}
	aI = i5
	aJ = 19
l:
	aK = aI
	e4 = aJ
bt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jb = int32(*(*uint8)(unsafe.Add(a, uint32(aK))))
	if jb != P&255 {
		goto bu
	}
	e6 = aK
bv:
	if e6 == 0 {
		aG = aG + 1
		goto br
	}
	i = g
	j = d
	k = e
	l = f
	goto b
aW:
	eW = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if eW != 0 {
		goto bw
	}
	m.StepsLeft = b - 1
	Fn806(m, c+12, 535, 8502251, l1, n)
	a = m.M
	b = m.StepsLeft
	i3 = m.ExcPending
	if i3 != 0 {
		goto a
	}
	i = g
	j = d
	k = e
	l = f
	goto b
a4:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = n + 1
	i = g
	j = d
	k = e
	l = f
	goto b
a6:
	q = *(*int32)(unsafe.Add(a, uint32(c)+52))
	jV = *(*int64)(unsafe.Add(a, uint32(q)))
	if jV != -9999999 {
		goto bx
	}
	*(*int64)(unsafe.Add(a, uint32(q))) = 1970
bx:
	jW = *(*int64)(unsafe.Add(a, uint32(q)+8))
	if jW != -9999999 {
		goto by
	}
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = 1
by:
	jX = *(*int64)(unsafe.Add(a, uint32(q)+16))
	if jX != -9999999 {
		goto bz
	}
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = 1
bz:
	jY = *(*int64)(unsafe.Add(a, uint32(q)+24))
	if jY != -9999999 {
		goto bA
	}
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = 0
bA:
	jZ = *(*int64)(unsafe.Add(a, uint32(q)+32))
	if jZ != -9999999 {
		goto bB
	}
	*(*int64)(unsafe.Add(a, uint32(q)+32)) = 0
bB:
	j0 = *(*int64)(unsafe.Add(a, uint32(q)+40))
	if j0 != -9999999 {
		goto bC
	}
	*(*int64)(unsafe.Add(a, uint32(q)+40)) = 0
bC:
	j1 = *(*int64)(unsafe.Add(a, uint32(q)+48))
	if j1 != -9999999 {
		goto bD
	}
	*(*int64)(unsafe.Add(a, uint32(q)+48)) = 0
bD:
	i = g
	j = d
	k = e
	l = f
	goto b
a5:
	s = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(s)+64)) = 0
	fS = 1
	*(*int64)(unsafe.Add(a, uint32(s)+16)) = fS
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = fS
	*(*int64)(unsafe.Add(a, uint32(s))) = 1970
	aQ = 0
	*(*int64)(unsafe.Add(a, uint32(s)+24)) = aQ
	*(*int64)(unsafe.Add(a, uint32(s)+32)) = aQ
	*(*int64)(unsafe.Add(a, uint32(s)+40)) = aQ
	*(*int64)(unsafe.Add(a, uint32(s)+48)) = aQ
	i = g
	j = d
	k = e
	l = f
	goto b
a8:
	if h == u {
		goto bE
	}
	m.StepsLeft = b - 1
	Fn806(m, c+12, 534, 8497435, l1, n)
	a = m.M
	b = m.StepsLeft
	i2 = m.ExcPending
	if i2 != 0 {
		goto a
	}
	i = g
	j = d
	k = e
	l = f
	goto b
aQ:
	O = aX
bF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eU = 15
	if O == 0 {
		cc = eU
		goto E
	}
	eV = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if eV == 0 {
		cc = eU
		goto E
	}
	if eV != h&255 {
		goto bG
	}
	i0 = *(*int32)(unsafe.Add(a, uint32(O+4)))
	cc = i0
E:
	if cc == 26 {
		goto bH
	}
	m.StepsLeft = b - 1
	Fn806(m, c+12, 534, 8497853, l1, n)
	a = m.M
	b = m.StepsLeft
	i1 = m.ExcPending
	if i1 != 0 {
		goto a
	}
	i = g
	j = d
	k = e
	l = f
	goto b
aV:
	iL = 8550537
	iM = int32(*(*uint8)(unsafe.Add(a, _consts[27])))
	if iM != h&255 {
		goto bI
	}
	J = iL
	K = 13
d:
	aF = J
	eQ = K
bJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iT = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	if iT != h&255 {
		goto bK
	}
	eS = aF
bL:
	if eS != 0 {
		goto bM
	}
	m.StepsLeft = b - 1
	Fn806(m, c+12, 519, 8557697, l1, n)
	a = m.M
	b = m.StepsLeft
	iU = m.ExcPending
	if iU != 0 {
		goto a
	}
bM:
	m.StepsLeft = b - 1
	V = Fn795(m, c+12, c+60, 24)
	a = m.M
	b = m.StepsLeft
	iV = m.ExcPending
	if iV != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(o)+192)) = 1
	*(*int64)(unsafe.Add(a, uint32(o)+212)) = 4294967297
	*(*int64)(unsafe.Add(a, uint32(o)+176)) = V
	L = 0
	*(*int32)(unsafe.Add(a, uint32(o)+68)) = L
	*(*int32)(unsafe.Add(a, uint32(o)+56)) = L
	iW = m.G0
	N = iW - 16
	m.G0 = N
	iX = *(*int32)(unsafe.Add(a, uint32(o)+216))
	switch iX + -1 {
	case 0, 1:
		goto bN
	case 2:
		goto bO
	default:
	}
	m.StepsLeft = b - 1
	Fn606(m, o, V)
	a = m.M
	b = m.StepsLeft
F:
	eT = 1
	*(*int32)(unsafe.Add(a, uint32(o)+212)) = eT
	*(*int64)(unsafe.Add(a, uint32(o)+176)) = V
	*(*int32)(unsafe.Add(a, uint32(o)+192)) = eT
	*(*int32)(unsafe.Add(a, uint32(o)+68)) = L
	*(*int32)(unsafe.Add(a, uint32(o)+56)) = L
	m.G0 = N + 16
	i = g
	j = d
	k = e
	l = f
	goto b
bf:
	eH = c + 60
	iH = *(*int32)(unsafe.Add(a, uint32(eH)))
	A = iH
bP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eI = 1
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if aC == 9 {
		aD = eI
		goto m
	}
	if aC == 32 {
		aD = eI
		goto m
	}
	if aC == 194 {
		goto bQ
	}
	if aC != 226 {
		goto e
	}
	iI = int32(*(*uint8)(unsafe.Add(a, uint32(A)+1)))
	if iI != 128 {
		goto e
	}
	iJ = int32(*(*uint8)(unsafe.Add(a, uint32(A)+2)))
	if iJ != 175 {
		goto e
	}
	aD = 3
m:
	eJ = A + aD
	*(*int32)(unsafe.Add(a, uint32(eH))) = eJ
	A = eJ
	goto bP
a1:
	ix = 8550539
	iy = int32(*(*uint8)(unsafe.Add(a, _consts[28])))
	if iy != h&255 {
		goto bR
	}
	b6 = ix
	b7 = 11
G:
	aB = b6
	eD = b7
bS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iB = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	if iB != h&255 {
		goto bT
	}
	eF = aB
bU:
	if eF != 0 {
		goto bV
	}
	m.StepsLeft = b - 1
	Fn806(m, c+12, 519, 8557697, l1, n)
	a = m.M
	b = m.StepsLeft
	iC = m.ExcPending
	if iC != 0 {
		goto a
	}
bV:
	m.StepsLeft = b - 1
	fR = Fn793(m, c+60, 3)
	a = m.M
	b = m.StepsLeft
	iD = m.ExcPending
	if iD != 0 {
		goto a
	}
	if fR == -9999999 {
		goto bW
	}
	iE = *(*int32)(unsafe.Add(a, uint32(c)+60))
	eG = iE - n
	if 0 < eG {
		goto bX
	}
bW:
	m.StepsLeft = b - 1
	Fn806(m, c+12, 540, 8497770, l1, n)
	a = m.M
	b = m.StepsLeft
	iF = m.ExcPending
	if iF != 0 {
		goto a
	}
	i = g
	j = d
	k = e
	l = f
	goto b
a0:
	in = 8550539
	io = int32(*(*uint8)(unsafe.Add(a, _consts[28])))
	if io != h&255 {
		goto bY
	}
	b1 = in
	b2 = 11
H:
	az = b1
	et = b2
bZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ir = int32(*(*uint8)(unsafe.Add(a, uint32(az))))
	if ir != h&255 {
		goto b0
	}
	ev = az
b1:
	if ev != 0 {
		goto b2
	}
	m.StepsLeft = b - 1
	Fn806(m, c+12, 519, 8557697, l1, n)
	a = m.M
	b = m.StepsLeft
	is = m.ExcPending
	if is != 0 {
		goto a
	}
b2:
	m.StepsLeft = b - 1
	fQ = Fn793(m, c+60, 6)
	a = m.M
	b = m.StepsLeft
	it = m.ExcPending
	if it != 0 {
		goto a
	}
	if fQ == -9999999 {
		goto b3
	}
	iu = *(*int32)(unsafe.Add(a, uint32(c)+60))
	ew = iu - n
	if 0 < ew {
		goto b4
	}
b3:
	m.StepsLeft = b - 1
	Fn806(m, c+12, 533, 8497727, l1, n)
	a = m.M
	b = m.StepsLeft
	iv = m.ExcPending
	if iv != 0 {
		goto a
	}
	i = g
	j = d
	k = e
	l = f
	goto b
a7:
	id = 8550539
	ie = int32(*(*uint8)(unsafe.Add(a, _consts[28])))
	if ie != h&255 {
		goto b5
	}
	bW = id
	bX = 11
I:
	ax = bW
	ej = bX
b6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ii = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	if ii != h&255 {
		goto b7
	}
	el = ax
b8:
	if el != 0 {
		goto b9
	}
	m.StepsLeft = b - 1
	Fn806(m, c+12, 519, 8557697, l1, n)
	a = m.M
	b = m.StepsLeft
	ij = m.ExcPending
	if ij != 0 {
		goto a
	}
b9:
	m.StepsLeft = b - 1
	fP = Fn794(m, c+60, 2, c+8)
	a = m.M
	b = m.StepsLeft
	ik = m.ExcPending
	if ik != 0 {
		goto a
	}
	if fP == -9999999 {
		goto ca
	}
	il = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if il == 2 {
		goto cb
	}
ca:
	m.StepsLeft = b - 1
	Fn806(m, c+12, 532, 8497815, l1, n)
	a = m.M
	b = m.StepsLeft
	im = m.ExcPending
	if im != 0 {
		goto a
	}
	i = g
	j = d
	k = e
	l = f
	goto b
a2:
	h4 = 8550539
	h5 = int32(*(*uint8)(unsafe.Add(a, _consts[28])))
	if h5 != h&255 {
		goto cc
	}
	bR = h4
	bS = 11
J:
	av = bR
	d9 = bS
cd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h8 = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	if h8 != h&255 {
		goto ce
	}
	eb = av
cf:
	if eb != 0 {
		goto cg
	}
	m.StepsLeft = b - 1
	Fn806(m, c+12, 519, 8557697, l1, n)
	a = m.M
	b = m.StepsLeft
	h9 = m.ExcPending
	if h9 != 0 {
		goto a
	}
cg:
	m.StepsLeft = b - 1
	fO = Fn794(m, c+60, 2, c+8)
	a = m.M
	b = m.StepsLeft
	ia = m.ExcPending
	if ia != 0 {
		goto a
	}
	if fO == -9999999 {
		goto ch
	}
	ib = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ib == 2 {
		goto ci
	}
ch:
	m.StepsLeft = b - 1
	Fn806(m, c+12, 531, 8497634, l1, n)
	a = m.M
	b = m.StepsLeft
	ic = m.ExcPending
	if ic != 0 {
		goto a
	}
	i = g
	j = d
	k = e
	l = f
	goto b
aZ:
	dV = *(*int32)(unsafe.Add(a, uint32(c)+52))
	fJ = *(*int64)(unsafe.Add(a, uint32(dV)+24))
	if fJ != -9999999 {
		bK = dV
		U = fJ
		goto cj
	}
	m.StepsLeft = b - 1
	Fn806(m, c+12, 529, 8496861, l1, n)
	a = m.M
	b = m.StepsLeft
	hR = m.ExcPending
	if hR != 0 {
		goto a
	}
	dW = *(*int32)(unsafe.Add(a, uint32(c)+52))
	jS = *(*int64)(unsafe.Add(a, uint32(dW)+24))
	bK = dW
	U = jS
cj:
	bL = 0
ck:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = n + bL
	z = int32(*(*int8)(unsafe.Add(a, uint32(I))))
	dX = z & 255
	if dX == 0 {
		goto f
	}
	hS = 8447973
	hT = int32(*(*uint8)(unsafe.Add(a, _consts[29])))
	if hT != z&255 {
		goto cl
	}
	aq = hS
	ar = 5
n:
	as = aq
	dY = ar
cm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h0 = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	if h0 != z&255 {
		goto cn
	}
	d0 = as
co:
	if d0 != 0 {
		goto cp
	}
	d1 = 1
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = I + d1
	bL = bL + d1
	goto ck
aY:
	hH = 8550539
	hI = int32(*(*uint8)(unsafe.Add(a, _consts[28])))
	if hI != h&255 {
		goto cq
	}
	bI = hH
	bJ = 11
K:
	ap = bI
	dS = bJ
cr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hL = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	if hL != h&255 {
		goto cs
	}
	dU = ap
ct:
	if dU != 0 {
		goto cu
	}
	m.StepsLeft = b - 1
	Fn806(m, c+12, 519, 8557697, l1, n)
	a = m.M
	b = m.StepsLeft
	hM = m.ExcPending
	if hM != 0 {
		goto a
	}
cu:
	m.StepsLeft = b - 1
	fI = Fn793(m, c+60, 2)
	a = m.M
	b = m.StepsLeft
	hN = m.ExcPending
	if hN != 0 {
		goto a
	}
	hO = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int64)(unsafe.Add(a, uint32(hO)+24)) = fI
	if fI != -9999999 {
		goto cv
	}
	m.StepsLeft = b - 1
	Fn806(m, c+12, 527, 8497127, l1, n)
	a = m.M
	b = m.StepsLeft
	hP = m.ExcPending
	if hP != 0 {
		goto a
	}
	i = g
	j = d
	k = e
	l = f
	goto b
aX:
	hx = 8550539
	hy = int32(*(*uint8)(unsafe.Add(a, _consts[28])))
	if hy != h&255 {
		goto cw
	}
	bD = hx
	bE = 11
L:
	an = bD
	dI = bE
cx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hB = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	if hB != h&255 {
		goto cy
	}
	dK = an
cz:
	if dK != 0 {
		goto cA
	}
	m.StepsLeft = b - 1
	Fn806(m, c+12, 519, 8557697, l1, n)
	a = m.M
	b = m.StepsLeft
	hC = m.ExcPending
	if hC != 0 {
		goto a
	}
cA:
	m.StepsLeft = b - 1
	fH = Fn793(m, c+60, 2)
	a = m.M
	b = m.StepsLeft
	hD = m.ExcPending
	if hD != 0 {
		goto a
	}
	hE = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int64)(unsafe.Add(a, uint32(hE)+24)) = fH
	if fH != -9999999 {
		goto cB
	}
	m.StepsLeft = b - 1
	Fn806(m, c+12, 527, 8497127, l1, n)
	a = m.M
	b = m.StepsLeft
	hF = m.ExcPending
	if hF != 0 {
		goto a
	}
	i = g
	j = d
	k = e
	l = f
	goto b
bi:
	hj = 8550537
	hk = int32(*(*uint8)(unsafe.Add(a, _consts[27])))
	if hk != h&255 {
		goto cC
	}
	G = hj
	H = 13
g:
	al = G
	dz = H
cD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hr = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	if hr != h&255 {
		goto cE
	}
	dB = al
cF:
	if dB != 0 {
		goto cG
	}
	m.StepsLeft = b - 1
	Fn806(m, c+12, 519, 8557697, l1, n)
	a = m.M
	b = m.StepsLeft
	hs = m.ExcPending
	if hs != 0 {
		goto a
	}
cG:
	m.StepsLeft = b - 1
	fG = Fn795(m, c+12, c+60, 19)
	a = m.M
	b = m.StepsLeft
	ht = m.ExcPending
	if ht != 0 {
		goto a
	}
	hu = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int64)(unsafe.Add(a, uint32(hu))) = fG
	if fG != -9999999 {
		goto cH
	}
	m.StepsLeft = b - 1
	Fn806(m, c+12, 526, 8497322, l1, n)
	a = m.M
	b = m.StepsLeft
	hv = m.ExcPending
	if hv != 0 {
		goto a
	}
	i = g
	j = d
	k = e
	l = f
	goto b
bh:
	g9 = 8550539
	ha = int32(*(*uint8)(unsafe.Add(a, _consts[28])))
	if ha != h&255 {
		goto cI
	}
	bv = g9
	bw = 11
M:
	aj = bv
	dq = bw
cJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hd = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	if hd != h&255 {
		goto cK
	}
	ds = aj
cL:
	if ds != 0 {
		goto cM
	}
	m.StepsLeft = b - 1
	Fn806(m, c+12, 519, 8557697, l1, n)
	a = m.M
	b = m.StepsLeft
	he = m.ExcPending
	if he != 0 {
		goto a
	}
cM:
	m.StepsLeft = b - 1
	fF = Fn793(m, c+60, 4)
	a = m.M
	b = m.StepsLeft
	hf = m.ExcPending
	if hf != 0 {
		goto a
	}
	hg = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int64)(unsafe.Add(a, uint32(hg))) = fF
	if fF != -9999999 {
		goto cN
	}
	m.StepsLeft = b - 1
	Fn806(m, c+12, 526, 8497249, l1, n)
	a = m.M
	b = m.StepsLeft
	hh = m.ExcPending
	if hh != 0 {
		goto a
	}
	i = g
	j = d
	k = e
	l = f
	goto b
bg:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	gZ = 8550539
	g0 = int32(*(*uint8)(unsafe.Add(a, _consts[28])))
	if g0 != h&255 {
		goto cO
	}
	bq = gZ
	br = 11
N:
	ag = bq
	dh = br
cP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g3 = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	if g3 != h&255 {
		goto cQ
	}
	dj = ag
cR:
	if dj != 0 {
		goto cS
	}
	m.StepsLeft = b - 1
	Fn806(m, c+12, 519, 8557697, l1, n)
	a = m.M
	b = m.StepsLeft
	g4 = m.ExcPending
	if g4 != 0 {
		goto a
	}
cS:
	m.StepsLeft = b - 1
	fE = Fn794(m, c+60, 2, c+8)
	a = m.M
	b = m.StepsLeft
	g5 = m.ExcPending
	if g5 != 0 {
		goto a
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int64)(unsafe.Add(a, uint32(g6))) = fE
	if fE != -9999999 {
		goto cT
	}
	m.StepsLeft = b - 1
	Fn806(m, c+12, 525, 8497286, l1, n)
	a = m.M
	b = m.StepsLeft
	g7 = m.ExcPending
	if g7 != 0 {
		goto a
	}
	i = g
	j = d
	k = e
	l = f
	goto b
bb:
	m.StepsLeft = b - 1
	c9 = Fn802(m, c+60)
	a = m.M
	b = m.StepsLeft
	gX = m.ExcPending
	if gX != 0 {
		goto a
	}
	if c9 != 0 {
		goto cU
	}
	m.StepsLeft = b - 1
	Fn806(m, c+12, 524, 8497599, l1, n)
	a = m.M
	b = m.StepsLeft
	gY = m.ExcPending
	if gY != 0 {
		goto a
	}
	i = g
	j = d
	k = e
	l = f
	goto b
a3:
	gN = 8550539
	gO = int32(*(*uint8)(unsafe.Add(a, _consts[28])))
	if gO != h&255 {
		goto cV
	}
	bl = gN
	bm = 11
O:
	ae = bl
	c6 = bm
cW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gR = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	if gR != h&255 {
		goto cX
	}
	c8 = ae
cY:
	if c8 != 0 {
		goto cZ
	}
	m.StepsLeft = b - 1
	Fn806(m, c+12, 519, 8557697, l1, n)
	a = m.M
	b = m.StepsLeft
	gS = m.ExcPending
	if gS != 0 {
		goto a
	}
cZ:
	m.StepsLeft = b - 1
	fD = Fn793(m, c+60, 2)
	a = m.M
	b = m.StepsLeft
	gT = m.ExcPending
	if gT != 0 {
		goto a
	}
	gU = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int64)(unsafe.Add(a, uint32(gU)+8)) = fD
	if fD != -9999999 {
		goto c0
	}
	m.StepsLeft = b - 1
	Fn806(m, c+12, 523, 8497562, l1, n)
	a = m.M
	b = m.StepsLeft
	gV = m.ExcPending
	if gV != 0 {
		goto a
	}
	i = g
	j = d
	k = e
	l = f
	goto b
aT:
	gB = 8550539
	gC = int32(*(*uint8)(unsafe.Add(a, _consts[28])))
	if gC != h&255 {
		goto c1
	}
	bf = gB
	bg = 11
P:
	ac = bf
	cX = bg
c2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gF = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	if gF != h&255 {
		goto c3
	}
	cZ = ac
c4:
	if cZ != 0 {
		goto c5
	}
	m.StepsLeft = b - 1
	Fn806(m, c+12, 519, 8557697, l1, n)
	a = m.M
	b = m.StepsLeft
	gG = m.ExcPending
	if gG != 0 {
		goto a
	}
c5:
	gH = *(*int32)(unsafe.Add(a, uint32(c)+52))
	jP = *(*int64)(unsafe.Add(a, uint32(gH)))
	if jP != -9999999 {
		goto c6
	}
	m.StepsLeft = b - 1
	Fn806(m, c+12, 529, 8496913, l1, n)
	a = m.M
	b = m.StepsLeft
	gI = m.ExcPending
	if gI != 0 {
		goto a
	}
c6:
	m.StepsLeft = b - 1
	fB = Fn793(m, c+60, 3)
	a = m.M
	b = m.StepsLeft
	gJ = m.ExcPending
	if gJ != 0 {
		goto a
	}
	if fB != -9999999 {
		goto c7
	}
	m.StepsLeft = b - 1
	Fn806(m, c+12, 522, 8497204, l1, n)
	a = m.M
	b = m.StepsLeft
	gK = m.ExcPending
	if gK != 0 {
		goto a
	}
	i = g
	j = d
	k = e
	l = f
	goto b
aU:
	y = c + 60
	cP = *(*int32)(unsafe.Add(a, uint32(y)))
	cQ = int32(*(*int8)(unsafe.Add(a, uint32(cP))))
	if cQ == 32 {
		goto o
	}
	if 4294967290 < uint32(cQ+-14) {
		goto o
	}
	m.StepsLeft = b - 1
	gt = Fn658(m, cP, 8498593, 2)
	a = m.M
	b = m.StepsLeft
	if gt == 0 {
		goto p
	}
	gu = *(*int32)(unsafe.Add(a, uint32(y)))
	m.StepsLeft = b - 1
	gv = Fn658(m, gu, 8496205, 2)
	a = m.M
	b = m.StepsLeft
	if gv == 0 {
		goto p
	}
	gw = *(*int32)(unsafe.Add(a, uint32(y)))
	m.StepsLeft = b - 1
	gx = Fn658(m, gw, 8400917, 2)
	a = m.M
	b = m.StepsLeft
	if gx == 0 {
		goto p
	}
	gy = *(*int32)(unsafe.Add(a, uint32(y)))
	m.StepsLeft = b - 1
	gz = Fn658(m, gy, 8469661, 2)
	a = m.M
	b = m.StepsLeft
	if gz != 0 {
		goto o
	}
p:
	gA = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = gA + 2
o:
	i = g
	j = d
	k = e
	l = f
	goto b
aR:
	gi = 8550539
	gj = int32(*(*uint8)(unsafe.Add(a, _consts[28])))
	if gj != h&255 {
		goto c8
	}
	ba = gi
	bb = 11
Q:
	aa = ba
	cM = bb
c9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gm = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	if gm != h&255 {
		goto da
	}
	cO = aa
db:
	if cO != 0 {
		goto dc
	}
	m.StepsLeft = b - 1
	Fn806(m, c+12, 519, 8557697, l1, n)
	a = m.M
	b = m.StepsLeft
	gn = m.ExcPending
	if gn != 0 {
		goto a
	}
dc:
	m.StepsLeft = b - 1
	fA = Fn793(m, c+60, 2)
	a = m.M
	b = m.StepsLeft
	gp = m.ExcPending
	if gp != 0 {
		goto a
	}
	gq = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int64)(unsafe.Add(a, uint32(gq)+16)) = fA
	if fA != -9999999 {
		goto dd
	}
	m.StepsLeft = b - 1
	Fn806(m, c+12, 521, 8497002, l1, n)
	a = m.M
	b = m.StepsLeft
	gr = m.ExcPending
	if gr != 0 {
		goto a
	}
	i = g
	j = d
	k = e
	l = f
	goto b
ba:
	m.StepsLeft = b - 1
	cF = Fn803(m, c+60)
	a = m.M
	b = m.StepsLeft
	gf = m.ExcPending
	if gf != 0 {
		goto a
	}
	if cF != 0 {
		goto de
	}
	m.StepsLeft = b - 1
	Fn806(m, c+12, 520, 8497037, l1, n)
	a = m.M
	b = m.StepsLeft
	gg = m.ExcPending
	if gg != 0 {
		goto a
	}
	i = g
	j = d
	k = e
	l = f
	goto b
aP:
	F = F + 8
	goto aO
de:
	Y = *(*int32)(unsafe.Add(a, uint32(c)+52))
	a6 = 1
	*(*int32)(unsafe.Add(a, uint32(Y)+196)) = a6
	*(*int32)(unsafe.Add(a, uint32(Y)+168)) = a6
	gh = *(*int32)(unsafe.Add(a, uint32(cF)+8))
	*(*int32)(unsafe.Add(a, uint32(Y)+128)) = gh
	*(*int32)(unsafe.Add(a, uint32(Y)+132)) = a6
	i = g
	j = d
	k = e
	l = f
	goto b
R:
	cO = 0
	goto db
df:
	gk = int32(*(*uint8)(unsafe.Add(a, _consts[30])))
	if gk == h&255 {
		cL = cH
		a9 = cG
		goto dg
	}
	Z = cH
	a7 = cG
dh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gl = *(*int32)(unsafe.Add(a, uint32(Z)))
	cI = gl ^ h&255*16843009
	cJ = -2139062144
	if (16843008-cI|cI)&cJ != cJ {
		ba = Z
		bb = a7
		goto Q
	}
	cK = Z + 4
	a8 = a7 + -4
	if 3 < uint32(a8) {
		Z = cK
		a7 = a8
		goto dh
	}
	cL = cK
	a9 = a8
dg:
	if a9 == 0 {
		goto R
	}
	ba = cL
	bb = a9
	goto Q
c8:
	cG = 10
	cH = 8550540
	goto df
da:
	cN = cM + -1
	if cN != 0 {
		aa = aa + 1
		cM = cN
		goto c9
	}
	goto R
dd:
	gs = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(gs)+188)) = 1
	i = g
	j = d
	k = e
	l = f
	goto b
S:
	cZ = 0
	goto c4
di:
	gD = int32(*(*uint8)(unsafe.Add(a, _consts[30])))
	if gD == h&255 {
		cW = cS
		be = cR
		goto dj
	}
	ab = cS
	bc = cR
dk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gE = *(*int32)(unsafe.Add(a, uint32(ab)))
	cT = gE ^ h&255*16843009
	cU = -2139062144
	if (16843008-cT|cT)&cU != cU {
		bf = ab
		bg = bc
		goto P
	}
	cV = ab + 4
	bd = bc + -4
	if 3 < uint32(bd) {
		ab = cV
		bc = bd
		goto dk
	}
	cW = cV
	be = bd
dj:
	if be == 0 {
		goto S
	}
	bf = cW
	bg = be
	goto P
c1:
	cR = 10
	cS = 8550540
	goto di
c3:
	cY = cX + -1
	if cY != 0 {
		ac = ac + 1
		cX = cY
		goto c2
	}
	goto S
c7:
	bh = *(*int32)(unsafe.Add(a, uint32(c)+52))
	jQ = *(*int64)(unsafe.Add(a, uint32(bh)))
	if jQ == -9999999 {
		i = g
		j = d
		k = e
		l = f
		goto b
	}
	fC = 1
	*(*int64)(unsafe.Add(a, uint32(bh)+8)) = fC
	*(*int32)(unsafe.Add(a, uint32(bh)+188)) = 1
	gL = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int64)(unsafe.Add(a, uint32(gL)+16)) = fB + fC
	gM = *(*int32)(unsafe.Add(a, uint32(c)+52))
	m.StepsLeft = b - 1
	Fn640(m, gM)
	a = m.M
	b = m.StepsLeft
	i = g
	j = d
	k = e
	l = f
	goto b
T:
	c8 = 0
	goto cY
dl:
	gP = int32(*(*uint8)(unsafe.Add(a, _consts[30])))
	if gP == h&255 {
		c5 = c1
		bk = c0
		goto dm
	}
	ad = c1
	bi = c0
dn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(ad)))
	c2 = gQ ^ h&255*16843009
	c3 = -2139062144
	if (16843008-c2|c2)&c3 != c3 {
		bl = ad
		bm = bi
		goto O
	}
	c4 = ad + 4
	bj = bi + -4
	if 3 < uint32(bj) {
		ad = c4
		bi = bj
		goto dn
	}
	c5 = c4
	bk = bj
dm:
	if bk == 0 {
		goto T
	}
	bl = c5
	bm = bk
	goto O
cV:
	c0 = 10
	c1 = 8550540
	goto dl
cX:
	c7 = c6 + -1
	if c7 != 0 {
		ae = ae + 1
		c6 = c7
		goto cW
	}
	goto T
c0:
	gW = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(gW)+188)) = 1
	i = g
	j = d
	k = e
	l = f
	goto b
cU:
	da = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(da)+188)) = 1
	*(*int64)(unsafe.Add(a, uint32(da)+8)) = base.I64_extend_i32_s(c9)
	i = g
	j = d
	k = e
	l = f
	goto b
U:
	dj = 0
	goto cR
do:
	g1 = int32(*(*uint8)(unsafe.Add(a, _consts[30])))
	if g1 == h&255 {
		dg = dc
		bp = db
		goto dp
	}
	af = dc
	bn = db
dq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(af)))
	dd = g2 ^ h&255*16843009
	de = -2139062144
	if (16843008-dd|dd)&de != de {
		bq = af
		br = bn
		goto N
	}
	df = af + 4
	bo = bn + -4
	if 3 < uint32(bo) {
		af = df
		bn = bo
		goto dq
	}
	dg = df
	bp = bo
dp:
	if bp == 0 {
		goto U
	}
	bq = dg
	br = bp
	goto N
cO:
	db = 10
	dc = 8550540
	goto do
cQ:
	di = dh + -1
	if di != 0 {
		ag = ag + 1
		dh = di
		goto cP
	}
	goto U
cT:
	ah = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(ah)+188)) = 1
	T = *(*int64)(unsafe.Add(a, uint32(ah)))
	if 99 < T {
		i = g
		j = d
		k = e
		l = f
		goto b
	}
	if T == -9999999 {
		i = g
		j = d
		k = e
		l = f
		goto b
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 3 < g8 {
		i = g
		j = d
		k = e
		l = f
		goto b
	}
	if !(69 < T) {
		*(*int64)(unsafe.Add(a, uint32(ah))) = T + 2000
		i = g
		j = d
		k = e
		l = f
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(ah))) = T + 1900
	i = g
	j = d
	k = e
	l = f
	goto b
V:
	ds = 0
	goto cL
dr:
	hb = int32(*(*uint8)(unsafe.Add(a, _consts[30])))
	if hb == h&255 {
		dp = dl
		bu = dk
		goto ds
	}
	ai = dl
	bs = dk
dt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hc = *(*int32)(unsafe.Add(a, uint32(ai)))
	dm = hc ^ h&255*16843009
	dn = -2139062144
	if (16843008-dm|dm)&dn != dn {
		bv = ai
		bw = bs
		goto M
	}
	do = ai + 4
	bt = bs + -4
	if 3 < uint32(bt) {
		ai = do
		bs = bt
		goto dt
	}
	dp = do
	bu = bt
ds:
	if bu == 0 {
		goto V
	}
	bv = dp
	bw = bu
	goto M
cI:
	dk = 10
	dl = 8550540
	goto dr
cK:
	dr = dq + -1
	if dr != 0 {
		aj = aj + 1
		dq = dr
		goto cJ
	}
	goto V
cN:
	hi = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(hi)+188)) = 1
	i = g
	j = d
	k = e
	l = f
	goto b
W:
	dB = 0
	goto cF
du:
	hp = int32(*(*uint8)(unsafe.Add(a, _consts[30])))
	if hp == h&255 {
		dy = du
		bz = dt
		goto dv
	}
	ak = du
	bx = dt
dw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hq = *(*int32)(unsafe.Add(a, uint32(ak)))
	dv = hq ^ h&255*16843009
	dw = -2139062144
	if (16843008-dv|dv)&dw != dw {
		G = ak
		H = bx
		goto g
	}
	dx = ak + 4
	by = bx + -4
	if 3 < uint32(by) {
		ak = dx
		bx = by
		goto dw
	}
	dy = dx
	bz = by
dv:
	if bz == 0 {
		goto W
	}
	G = dy
	H = bz
	goto g
cC:
	hl = 8550538
	hm = int32(*(*uint8)(unsafe.Add(a, _consts[31])))
	if hm == h&255 {
		G = hl
		H = 12
		goto g
	}
	hn = 8550539
	ho = int32(*(*uint8)(unsafe.Add(a, _consts[28])))
	if ho == h&255 {
		G = hn
		H = 11
		goto g
	}
	dt = 10
	du = 8550540
	goto du
cE:
	dA = dz + -1
	if dA != 0 {
		al = al + 1
		dz = dA
		goto cD
	}
	goto W
cH:
	hw = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(hw)+188)) = 1
	i = g
	j = d
	k = e
	l = f
	goto b
X:
	dK = 0
	goto cz
dx:
	hz = int32(*(*uint8)(unsafe.Add(a, _consts[30])))
	if hz == h&255 {
		dH = dD
		bC = dC
		goto dy
	}
	am = dD
	bA = dC
dz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hA = *(*int32)(unsafe.Add(a, uint32(am)))
	dE = hA ^ h&255*16843009
	dF = -2139062144
	if (16843008-dE|dE)&dF != dF {
		bD = am
		bE = bA
		goto L
	}
	dG = am + 4
	bB = bA + -4
	if 3 < uint32(bB) {
		am = dG
		bA = bB
		goto dz
	}
	dH = dG
	bC = bB
dy:
	if bC == 0 {
		goto X
	}
	bD = dH
	bE = bC
	goto L
cw:
	dC = 10
	dD = 8550540
	goto dx
cy:
	dJ = dI + -1
	if dJ != 0 {
		an = an + 1
		dI = dJ
		goto cx
	}
	goto X
cB:
	dL = *(*int32)(unsafe.Add(a, uint32(c)+52))
	jR = *(*int64)(unsafe.Add(a, uint32(dL)+24))
	if jR < 13 {
		goto dA
	}
	m.StepsLeft = b - 1
	Fn806(m, c+12, 528, 8554009, l1, n)
	a = m.M
	b = m.StepsLeft
	hG = m.ExcPending
	if hG != 0 {
		goto a
	}
	i = g
	j = d
	k = e
	l = f
	goto b
dA:
	*(*int32)(unsafe.Add(a, uint32(dL)+184)) = 1
	i = g
	j = d
	k = e
	l = f
	goto b
Y:
	dU = 0
	goto ct
dB:
	hJ = int32(*(*uint8)(unsafe.Add(a, _consts[30])))
	if hJ == h&255 {
		dR = dN
		bH = dM
		goto dC
	}
	ao = dN
	bF = dM
dD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hK = *(*int32)(unsafe.Add(a, uint32(ao)))
	dO = hK ^ h&255*16843009
	dP = -2139062144
	if (16843008-dO|dO)&dP != dP {
		bI = ao
		bJ = bF
		goto K
	}
	dQ = ao + 4
	bG = bF + -4
	if 3 < uint32(bG) {
		ao = dQ
		bF = bG
		goto dD
	}
	dR = dQ
	bH = bG
dC:
	if bH == 0 {
		goto Y
	}
	bI = dR
	bJ = bH
	goto K
cq:
	dM = 10
	dN = 8550540
	goto dB
cs:
	dT = dS + -1
	if dT != 0 {
		ap = ap + 1
		dS = dT
		goto cr
	}
	goto Y
cv:
	hQ = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(hQ)+184)) = 1
	i = g
	j = d
	k = e
	l = f
	goto b
f:
	m.StepsLeft = b - 1
	Fn806(m, c+12, 530, 8497405, l1, n)
	a = m.M
	b = m.StepsLeft
	h3 = m.ExcPending
	if h3 != 0 {
		goto a
	}
	i = g
	j = d
	k = e
	l = f
	goto b
cp:
	if dX|32 != 97 {
		goto dE
	}
	if U == 12 {
		goto dF
	}
	fK = 0
dG:
	fN = fK
dH:
	at = I + 1
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = at
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	if bM == 46 {
		goto dI
	}
	if bM == 109 {
		cu = at
		goto j
	}
	if bM != 77 {
		goto f
	}
	cu = at
	goto j
dJ:
	d0 = 0
	goto co
dK:
	hZ = int32(*(*uint8)(unsafe.Add(a, _consts[32])))
	if hZ != z&255 {
	}
	aq = hY
	ar = 2
	goto n
cl:
	hU = 8447974
	hV = int32(*(*uint8)(unsafe.Add(a, _consts[33])))
	if hV == z&255 {
		aq = hU
		ar = 4
		goto n
	}
	hW = 8447975
	hX = int32(*(*uint8)(unsafe.Add(a, _consts[34])))
	if hX == z&255 {
		aq = hW
		ar = 3
		goto n
	}
	hY = 8447976
	goto dK
cn:
	dZ = dY + -1
	if dZ != 0 {
		as = as + 1
		dY = dZ
		goto cm
	}
	goto dJ
dE:
	fL = 12
	if U == fL {
		goto dL
	}
	fM = fL
dM:
	fN = fM
	goto dH
dF:
	fK = -12
	goto dG
dL:
	fM = 0
	goto dM
dI:
	d2 = I + 2
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = d2
	h1 = int32(*(*uint8)(unsafe.Add(a, uint32(d2))))
	if h1|32 != 109 {
		goto f
	}
	bN = I + 3
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = bN
	h2 = int32(*(*uint8)(unsafe.Add(a, uint32(bN))))
	if h2 == 46 {
		cu = bN
		goto j
	}
	goto f
Z:
	eb = 0
	goto cf
dN:
	h6 = int32(*(*uint8)(unsafe.Add(a, _consts[30])))
	if h6 == h&255 {
		d8 = d4
		bQ = d3
		goto dO
	}
	au = d4
	bO = d3
dP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(au)))
	d5 = h7 ^ h&255*16843009
	d6 = -2139062144
	if (16843008-d5|d5)&d6 != d6 {
		bR = au
		bS = bO
		goto J
	}
	d7 = au + 4
	bP = bO + -4
	if 3 < uint32(bP) {
		au = d7
		bO = bP
		goto dP
	}
	d8 = d7
	bQ = bP
dO:
	if bQ == 0 {
		goto Z
	}
	bR = d8
	bS = bQ
	goto J
cc:
	d3 = 10
	d4 = 8550540
	goto dN
ce:
	ea = d9 + -1
	if ea != 0 {
		av = av + 1
		d9 = ea
		goto cd
	}
	goto Z
ci:
	ec = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(ec)+184)) = 1
	*(*int64)(unsafe.Add(a, uint32(ec)+32)) = fO
	i = g
	j = d
	k = e
	l = f
	goto b
aa:
	el = 0
	goto b8
dQ:
	ig = int32(*(*uint8)(unsafe.Add(a, _consts[30])))
	if ig == h&255 {
		ei = ee
		bV = ed
		goto dR
	}
	aw = ee
	bT = ed
dS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ih = *(*int32)(unsafe.Add(a, uint32(aw)))
	ef = ih ^ h&255*16843009
	eg = -2139062144
	if (16843008-ef|ef)&eg != eg {
		bW = aw
		bX = bT
		goto I
	}
	eh = aw + 4
	bU = bT + -4
	if 3 < uint32(bU) {
		aw = eh
		bT = bU
		goto dS
	}
	ei = eh
	bV = bU
dR:
	if bV == 0 {
		goto aa
	}
	bW = ei
	bX = bV
	goto I
b5:
	ed = 10
	ee = 8550540
	goto dQ
b7:
	ek = ej + -1
	if ek != 0 {
		ax = ax + 1
		ej = ek
		goto b6
	}
	goto aa
cb:
	em = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(em)+184)) = 1
	*(*int64)(unsafe.Add(a, uint32(em)+40)) = fP
	i = g
	j = d
	k = e
	l = f
	goto b
ab:
	ev = 0
	goto b1
dT:
	ip = int32(*(*uint8)(unsafe.Add(a, _consts[30])))
	if ip == h&255 {
		es = eo
		b0 = en
		goto dU
	}
	ay = eo
	bY = en
dV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iq = *(*int32)(unsafe.Add(a, uint32(ay)))
	ep = iq ^ h&255*16843009
	eq = -2139062144
	if (16843008-ep|ep)&eq != eq {
		b1 = ay
		b2 = bY
		goto H
	}
	er = ay + 4
	bZ = bY + -4
	if 3 < uint32(bZ) {
		ay = er
		bY = bZ
		goto dV
	}
	es = er
	b0 = bZ
dU:
	if b0 == 0 {
		goto ab
	}
	b1 = es
	b2 = b0
	goto H
bY:
	en = 10
	eo = 8550540
	goto dT
b0:
	eu = et + -1
	if eu != 0 {
		az = az + 1
		et = eu
		goto bZ
	}
	goto ab
b4:
	m.StepsLeft = b - 1
	ku = Fn7129(m, float64(10), base.F64_convert_i32_s(6-ew))
	a = m.M
	b = m.StepsLeft
	iw = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int64)(unsafe.Add(a, uint32(iw)+48)) = base.I64_trunc_sat_f64_s(base.F64_mul(ku, base.F64_convert_i64_s(fQ)))
	i = g
	j = d
	k = e
	l = f
	goto b
ac:
	eF = 0
	goto bU
dW:
	iz = int32(*(*uint8)(unsafe.Add(a, _consts[30])))
	if iz == h&255 {
		eC = ey
		b5 = ex
		goto dX
	}
	aA = ey
	b3 = ex
dY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iA = *(*int32)(unsafe.Add(a, uint32(aA)))
	ez = iA ^ h&255*16843009
	eA = -2139062144
	if (16843008-ez|ez)&eA != eA {
		b6 = aA
		b7 = b3
		goto G
	}
	eB = aA + 4
	b4 = b3 + -4
	if 3 < uint32(b4) {
		aA = eB
		b3 = b4
		goto dY
	}
	eC = eB
	b5 = b4
dX:
	if b5 == 0 {
		goto ac
	}
	b6 = eC
	b7 = b5
	goto G
bR:
	ex = 10
	ey = 8550540
	goto dW
bT:
	eE = eD + -1
	if eE != 0 {
		aB = aB + 1
		eD = eE
		goto bS
	}
	goto ac
bX:
	m.StepsLeft = b - 1
	kv = Fn7129(m, float64(10), base.F64_convert_i32_s(3-eG))
	a = m.M
	b = m.StepsLeft
	iG = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int64)(unsafe.Add(a, uint32(iG)+48)) = base.I64_trunc_sat_f64_s(base.F64_mul(base.F64_mul(kv, base.F64_convert_i64_s(fR)), float64(1000)))
	i = g
	j = d
	k = e
	l = f
	goto b
dZ:
	i = g
	j = d
	k = e
	l = f
	goto b
e:
	goto dZ
bQ:
	iK = int32(*(*uint8)(unsafe.Add(a, uint32(A)+1)))
	if iK != 160 {
		goto e
	}
	aD = 2
	goto m
ad:
	eS = 0
	goto bL
d0:
	iR = int32(*(*uint8)(unsafe.Add(a, _consts[30])))
	if iR == h&255 {
		eP = eL
		ca = eK
		goto d1
	}
	aE = eL
	b8 = eK
d2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iS = *(*int32)(unsafe.Add(a, uint32(aE)))
	eM = iS ^ h&255*16843009
	eN = -2139062144
	if (16843008-eM|eM)&eN != eN {
		J = aE
		K = b8
		goto d
	}
	eO = aE + 4
	b9 = b8 + -4
	if 3 < uint32(b9) {
		aE = eO
		b8 = b9
		goto d2
	}
	eP = eO
	ca = b9
d1:
	if ca == 0 {
		goto ad
	}
	J = eP
	K = ca
	goto d
bI:
	iN = 8550538
	iO = int32(*(*uint8)(unsafe.Add(a, _consts[31])))
	if iO == h&255 {
		J = iN
		K = 12
		goto d
	}
	iP = 8550539
	iQ = int32(*(*uint8)(unsafe.Add(a, _consts[28])))
	if iQ == h&255 {
		J = iP
		K = 11
		goto d
	}
	eK = 10
	eL = 8550540
	goto d0
bK:
	eR = eQ + -1
	if eR != 0 {
		aF = aF + 1
		eQ = eR
		goto bJ
	}
	goto ad
bO:
	cb = 0
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = cb
	iY = *(*int32)(unsafe.Add(a, uint32(o)+64))
	m.StepsLeft = b - 1
	iZ = Fn635(m, V, iY, N+12, cb, cb)
	a = m.M
	b = m.StepsLeft
	jT = *(*int64)(unsafe.Add(a, uint32(o)+176))
	jU = int64(*(*int32)(unsafe.Add(a, uint32(N)+12)))
	m.StepsLeft = b - 1
	Fn606(m, o, jT+jU)
	a = m.M
	b = m.StepsLeft
	goto F
bN:
	m.StepsLeft = b - 1
	Fn606(m, o, V+base.I64_extend_i32_s(L)+base.I64_extend_i32_s(int32(0)))
	a = m.M
	b = m.StepsLeft
	goto F
bH:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = n + 1
	i = g
	j = d
	k = e
	l = f
	goto b
bG:
	O = O + 8
	goto bF
bE:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = n + 1
	i = g
	j = d
	k = e
	l = f
	goto b
bw:
	eX = g + 1
	if h&255 == eW {
		goto d3
	}
	m.StepsLeft = b - 1
	Fn806(m, c+12, 536, 8497163, l1, n)
	a = m.M
	b = m.StepsLeft
	i4 = m.ExcPending
	if i4 != 0 {
		goto a
	}
	i = eX
	j = d
	k = e
	l = f
	goto b
d3:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = n + 1
	i = eX
	j = d
	k = e
	l = f
	goto b
ae:
	e6 = 0
	goto bv
d4:
	i9 = int32(*(*uint8)(unsafe.Add(a, _consts[35])))
	if i9 == P&255 {
		e3 = eZ
		cf = eY
		goto d5
	}
	aH = eZ
	cd = eY
d6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ja = *(*int32)(unsafe.Add(a, uint32(aH)))
	e0 = ja ^ P&255*16843009
	e1 = -2139062144
	if (16843008-e0|e0)&e1 != e1 {
		aI = aH
		aJ = cd
		goto l
	}
	e2 = aH + 4
	ce = cd + -4
	if 3 < uint32(ce) {
		aH = e2
		cd = ce
		goto d6
	}
	e3 = e2
	cf = ce
d5:
	if cf == 0 {
		goto ae
	}
	aI = e3
	aJ = cf
	goto l
bs:
	i7 = 8550519
	i8 = int32(*(*uint8)(unsafe.Add(a, _consts[36])))
	if i8 == P&255 {
		aI = i7
		aJ = 18
		goto l
	}
	eY = 17
	eZ = 8550520
	goto d4
bu:
	e5 = e4 + -1
	if e5 != 0 {
		aK = aK + 1
		e4 = e5
		goto bt
	}
	goto ae
bq:
	je = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(je)+188)) = 1
	i = g
	j = d
	k = e
	l = e7
	goto b
bp:
	e8 = -54
	if uint32(e8) < uint32(cg+e8) {
		goto d7
	}
	m.StepsLeft = b - 1
	Fn806(m, c+12, 543, 8553261, l1, n)
	a = m.M
	b = m.StepsLeft
	jh = m.ExcPending
	if jh != 0 {
		goto a
	}
d8:
	i = g
	j = d
	k = cg
	l = f
	goto b
d7:
	ji = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(ji)+188)) = 1
	goto d8
bo:
	e9 = -8
	if uint32(e9) < uint32(ch+e9) {
		goto d9
	}
	m.StepsLeft = b - 1
	Fn806(m, c+12, 545, 8551791, l1, n)
	a = m.M
	b = m.StepsLeft
	jl = m.ExcPending
	if jl != 0 {
		goto a
	}
ea:
	i = g
	j = ch
	k = e
	l = f
	goto b
d9:
	jm = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(jm)+188)) = 1
	goto ea
bn:
	*(*int32)(unsafe.Add(a, uint32(fb)+192)) = 1
	i = g
	j = d
	k = e
	l = f
	goto b
af:
	fd = 0
	*(*int32)(unsafe.Add(a, uint32(ci)+68)) = fd
	*(*int64)(unsafe.Add(a, uint32(ci)+212)) = 4294967297
	m.StepsLeft = b - 1
	ju = Fn7204(m, n+1, fd, 10)
	a = m.M
	b = m.StepsLeft
	jv = m.ExcPending
	if jv != 0 {
		goto a
	}
	fe = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(fe)+192)) = 1
	*(*int32)(unsafe.Add(a, uint32(fe)+56)) = ju * fc
	i = g
	j = d
	k = e
	l = f
	goto b
eb:
	fc = -60
	goto af
bl:
	aL = n + 1
ec:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = aL
	js = int32(*(*int8)(unsafe.Add(a, uint32(aL))))
	if uint32(js+-48) < 10 {
		aL = aL + 1
		goto ec
	}
	switch a3 + -43 {
	case 0:
		fc = 60
		goto af
	default:
		goto bm
	case 2:
		goto eb
	}
aM:
	m.StepsLeft = b - 1
	Fn806(m, c+12, 538, 8516504, l1, p)
	a = m.M
	b = m.StepsLeft
	jy = m.ExcPending
	if jy != 0 {
		goto a
	}
	goto aN
aL:
	r = *(*int32)(unsafe.Add(a, uint32(c)+52))
	j5 = *(*int64)(unsafe.Add(a, uint32(r)))
	if j5 != -9999999 {
		goto ed
	}
	*(*int64)(unsafe.Add(a, uint32(r))) = 1970
ed:
	j6 = *(*int64)(unsafe.Add(a, uint32(r)+8))
	if j6 != -9999999 {
		goto ee
	}
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = 1
ee:
	j7 = *(*int64)(unsafe.Add(a, uint32(r)+16))
	if j7 != -9999999 {
		goto ef
	}
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = 1
ef:
	j8 = *(*int64)(unsafe.Add(a, uint32(r)+24))
	if j8 != -9999999 {
		goto eg
	}
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = 0
eg:
	j9 = *(*int64)(unsafe.Add(a, uint32(r)+32))
	if j9 != -9999999 {
		goto eh
	}
	*(*int64)(unsafe.Add(a, uint32(r)+32)) = 0
eh:
	ka = *(*int64)(unsafe.Add(a, uint32(r)+40))
	if ka != -9999999 {
		goto ei
	}
	*(*int64)(unsafe.Add(a, uint32(r)+40)) = 0
ei:
	kb = *(*int64)(unsafe.Add(a, uint32(r)+48))
	if kb != -9999999 {
		goto ej
	}
	*(*int64)(unsafe.Add(a, uint32(r)+48)) = 0
ej:
	aM = 0
	goto k
aK:
	fk = 0
	t = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(t)+64)) = fk
	fT = 1
	*(*int64)(unsafe.Add(a, uint32(t)+16)) = fT
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = fT
	*(*int64)(unsafe.Add(a, uint32(t))) = 1970
	aR = 0
	*(*int64)(unsafe.Add(a, uint32(t)+24)) = aR
	*(*int64)(unsafe.Add(a, uint32(t)+32)) = aR
	*(*int64)(unsafe.Add(a, uint32(t)+40)) = aR
	*(*int64)(unsafe.Add(a, uint32(t)+48)) = aR
	aM = fk
	goto k
aJ:
	Q = Q + 8
	goto aI
q:
	cr = *(*int32)(unsafe.Add(a, uint32(c)+52))
	fY = *(*int64)(unsafe.Add(a, uint32(cr)+24))
	if fY == -9999999 {
		goto h
	}
	fZ = *(*int64)(unsafe.Add(a, uint32(cr)+32))
	if fZ == -9999999 {
		goto h
	}
	f0 = *(*int64)(unsafe.Add(a, uint32(cr)+40))
	if f0 == -9999999 {
		goto h
	}
	f1 = 60
	if base.B2i32(uint64(fY) < 24)&base.B2i32(uint64(fZ) < uint64(f1))&base.B2i32(uint64(f0) < uint64(f1)) != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn809(m, c+12, 258, 8499077, l1, p)
	a = m.M
	b = m.StepsLeft
	jK = m.ExcPending
	if jK != 0 {
		goto a
	}
h:
	cs = *(*int32)(unsafe.Add(a, uint32(c)+52))
	f2 = *(*int64)(unsafe.Add(a, uint32(cs)))
	if f2 == -9999999 {
		goto i
	}
	cy = *(*int64)(unsafe.Add(a, uint32(cs)+8))
	if cy == -9999999 {
		goto i
	}
	cz = *(*int64)(unsafe.Add(a, uint32(cs)+16))
	if cz == -9999999 {
		goto i
	}
	fp = 0
	if uint64(cy+-13) < 18446744073709551604 {
		ct = fp
		goto ag
	}
	if cz < 1 {
		ct = fp
		goto ag
	}
	m.StepsLeft = b - 1
	kt = Fn599(m, f2, cy)
	a = m.M
	b = m.StepsLeft
	ct = base.B2i32(cz <= kt)
ag:
	if ct != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn809(m, c+12, 259, 8499049, l1, p)
	a = m.M
	b = m.StepsLeft
	jL = m.ExcPending
	if jL != 0 {
		goto a
	}
i:
	fq = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if l3 == 0 {
		goto ek
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = fq
ah:
	jN = *(*int32)(unsafe.Add(a, uint32(c)+52))
	m.G0 = c + 64
	m.StepsLeft = b
	return jN
y:
	if e != -9999999 {
		goto el
	}
	if d == -9999999 {
		goto q
	}
el:
	m.StepsLeft = b - 1
	Fn809(m, c+12, 259, 8499049, l1, p)
	a = m.M
	b = m.StepsLeft
	jJ = m.ExcPending
	if jJ != 0 {
		goto a
	}
	goto q
av:
	fl = 1
	goto aw
ax:
	fm = 1
	goto ay
az:
	ko = base.I64_rem_s(C, int64(100))
	if ko != 0 {
		cm = 1
		goto A
	}
	kp = base.I64_rem_s(C, int64(400))
	cm = base.B2i32(kp == 0)
	goto A
aB:
	aW = aS + -2
	*(*int64)(unsafe.Add(a, uint32(B))) = aW
	if aW&3 == 0 {
		goto em
	}
	cx = 365
	cq = 0
ai:
	aS = aS + -1
	aT = cx + aT
	fn = cq
	goto aA
aF:
	if cn&1 != 0 {
		goto en
	}
	fo = 8643616
eo:
	cw = 1
	aV = aU
	co = fo + 4
ep:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int64)(unsafe.Add(a, uint32(B+8))) = cw
	fV = int64(*(*int32)(unsafe.Add(a, uint32(co))))
	if aV <= fV {
		goto eq
	}
	cw = cw + 1
	aV = aV - fV
	co = co + 4
	goto ep
aD:
	cv = 366
	goto aE
aG:
	kq = base.I64_rem_s(D, int64(100))
	if kq != 0 {
		cp = 1
		goto B
	}
	kr = base.I64_rem_s(D, int64(400))
	cp = base.B2i32(kr == 0)
	goto B
en:
	fo = 8643552
	goto eo
eq:
	*(*int64)(unsafe.Add(a, uint32(B+16))) = aV
	goto q
em:
	ks = base.I64_rem_s(aW, int64(100))
	if ks != 0 {
		cx = 366
		cq = 1
		goto ai
	}
	fW = base.I64_rem_s(aW, int64(400))
	jI = base.B2i32(fW == 0)
	if fW == 0 {
		goto er
	}
	fX = 365
es:
	cx = fX
	cq = jI
	goto ai
er:
	fX = 366
	goto es
ek:
	m.StepsLeft = b - 1
	Fn653(m, fq)
	a = m.M
	b = m.StepsLeft
	jM = m.ExcPending
	if jM != 0 {
		goto a
	}
	goto ah
	goto ah
}
func Fn822(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bs, c, ad, bt, ae, E, aN, aO, aP, F, aQ, af, aR, ag, bu, aS int32
	var bv, ah, G, bw, ai, aT, bx, by, bz, bA, bB, bC, P, aU, aV, bD int32
	var bE, bF, bG, bH, bI, Q, aW, aX, bJ, bK, bL, bM, bN, bO, aj, bP int32
	var d, r, aY, g, aZ, a0, bQ, ak, bR, f, al, bS, H, bT, a1, bU int32
	var bV, bW, bX, bY, R, am, bZ, S, i, T, j, U, k, a2, b0, b1 int32
	var b2, an, b3, ao, y, a3, l, a4, b4, b5, b6, ap, b7, b8, b9, aq int32
	var ca, cb, cc, cd, ce, cf, cg, ch, a5, ci, cj, ck, cl, cm, cn, co int32
	var cp, cq, cr, cs, ct, cu, cv, cw, cx, cy, cz, cA, V, cB, cC, cD int32
	var cE, ar, cF, cG, cH, cI, s, n, as, at, z, t, o, A, au, av int32
	var I, W, p, u, aw, ax, a6, ay, az, q, a7, cJ, h, J, cK, a8 int32
	var K, aA, aB, aC, v, a9, ba, L, cL, aD, N, X, Y, Z, cM, O int32
	var aE, aF, cN, cO, bb, cP, bc, cQ, cR, bd, cS, cT, be, cU, cV, cW int32
	var cX, cY, aa, cZ, c0, c1, c2, aG, c3, c4, c5, c6, c7, c8, bf, ab int32
	var c9, da, db, dc, dd, bg, bh, bi, B, bj, de, df, dg, dh, di, dj int32
	var dk, dl, e, ac, dm, dn, aH, bk, aI, do, bl, aJ, dp, dq, aK, aL int32
	var dr, bm, bn, ds, dt, du, bo, bp, dv, dw, bq, dx, aM, dy int32
	var br, C, D, w, dz, dA, dB, dC, dD, dE, dF, dG, dH, dI, dJ, dK int64
	var dL, x, dM, dN int64
	bs = m.G0
	c = bs - 80
	m.G0 = c
	base.MemoryFill(m, c, int32(0), int32(76))
	m.StepsLeft = b - 1
	ad = Fn5389(m)
	a = m.M
	b = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto c
	}
	br = 0
	*(*int64)(unsafe.Add(a, uint32(ad))) = br
	*(*int64)(unsafe.Add(a, uint32(ad)+8)) = br
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = ad
	ae = l0 + l1 + -1
	if l1 == 0 {
		af = l0
		aR = ae
		goto C
	}
	E = l0
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aN = 1
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if base.B2i32(aO&255 == 32)|base.B2i32(uint32(base.I32_extend8_s(aO)+-9) < 5) != aN {
		goto E
	}
	if uint32(E) < uint32(ae) {
		E = E + aN
		goto D
	}
E:
	aP = E + 0
	F = ae
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(F) <= uint32(aP) {
		goto G
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if base.B2i32(aQ&255 == 32)|base.B2i32(uint32(base.I32_extend8_s(aQ)+-9) < 5) != 0 {
		F = F + -1
		goto F
	}
G:
	af = aP
	aR = F + 0
C:
	ag = aR - af
	if -1 < ag {
		goto H
	}
	m.StepsLeft = b - 1
	Fn823(m, c, 8471929)
	a = m.M
	b = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto c
	}
	aS = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if l6 == 0 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(l6))) = aS
n:
	m.G0 = c + 80
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b
	return
H:
	ah = ag + 21
	m.StepsLeft = b - 1
	G = Fn5415(m, ah)
	a = m.M
	b = m.StepsLeft
	bw = m.ExcPending
	if bw != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = G
	if ah == 0 {
		goto J
	}
	base.MemoryFill(m, G, int32(0), ah)
J:
	ai = ag + 1
	if ai == 0 {
		goto K
	}
	base.MemoryCopy(m, G, af, ai)
K:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = G
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = G + ai + 20
	m.StepsLeft = b - 1
	aT = Fn643(m)
	a = m.M
	b = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = aT
	C = -9999999
	*(*int64)(unsafe.Add(a, uint32(aT))) = C
	by = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(by)+16)) = C
	bz = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(bz)+8)) = C
	bA = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(bA)+24)) = C
	bB = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(bB)+32)) = C
	bC = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(bC)+40)) = C
	P = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(P)+212)) = 4294967296
	aU = 0
	*(*int32)(unsafe.Add(a, uint32(P)+68)) = aU
	*(*int32)(unsafe.Add(a, uint32(P)+56)) = aU
	*(*int64)(unsafe.Add(a, uint32(P)+48)) = 0
	m.StepsLeft = b - 1
	aV = Fn643(m)
	a = m.M
	b = m.StepsLeft
	bD = m.ExcPending
	if bD != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = aV
	D = -9999999
	*(*int64)(unsafe.Add(a, uint32(aV))) = D
	bE = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int64)(unsafe.Add(a, uint32(bE)+16)) = D
	bF = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int64)(unsafe.Add(a, uint32(bF)+8)) = D
	bG = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int64)(unsafe.Add(a, uint32(bG)+24)) = D
	bH = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int64)(unsafe.Add(a, uint32(bH)+32)) = D
	bI = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int64)(unsafe.Add(a, uint32(bI)+40)) = D
	Q = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int64)(unsafe.Add(a, uint32(Q)+212)) = 4294967296
	aW = 0
	*(*int32)(unsafe.Add(a, uint32(Q)+68)) = aW
	*(*int32)(unsafe.Add(a, uint32(Q)+56)) = aW
	*(*int64)(unsafe.Add(a, uint32(Q)+48)) = 0
	m.StepsLeft = b - 1
	aX = Fn647(m)
	a = m.M
	b = m.StepsLeft
	bJ = m.ExcPending
	if bJ != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = aX
	w = 0
	*(*int64)(unsafe.Add(a, uint32(aX))) = w
	bK = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(bK)+16)) = w
	bL = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(bL)+8)) = w
	bM = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(bM)+24)) = w
	bN = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(bN)+32)) = w
	bO = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(bO)+40)) = w
	aj = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(aj)+72)) = -9999999
	*(*int32)(unsafe.Add(a, uint32(aj)+64)) = 0
	*(*int64)(unsafe.Add(a, uint32(aj)+56)) = w
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = 1
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bP = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = 0
	d = bP
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = d
	r = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aY = r - d
	if aY < 20 {
		goto d
	}
	g = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if 44 < uint32(g) {
		goto L
	}
	if 10 < uint32(g) {
		goto M
	}
	if g == 0 {
		goto N
	}
	if uint32(g) < 9 {
		goto g
	}
	if g != 10 {
		goto l
	}
N:
	aZ = 1
	a0 = d + aZ
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = a0
	bQ = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = bQ + aZ
	d = a0
	goto o
I:
	m.StepsLeft = b - 1
	Fn653(m, aS)
	a = m.M
	b = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto c
	}
	goto n
l:
	d = d + 1
	goto o
p:
	m.StepsLeft = b - 1
	Fn823(m, c, 8441875)
	a = m.M
	b = m.StepsLeft
	dy = m.ExcPending
	if dy != 0 {
		goto c
	}
	d = aM
	goto o
g:
	aM = d + 1
	goto p
b:
	aM = ak
	goto p
a:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = e
	m.StepsLeft = b - 1
	ac = Fn824(m, c)
	a = m.M
	b = m.StepsLeft
	dm = m.ExcPending
	if dm != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = ac + 1
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+1)))
	aH = dn
	bk = 0
	aI = ac
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aH&255 != 84 {
		bl = aH
		aJ = bk
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = aI + 2
	do = int32(*(*uint8)(unsafe.Add(a, uint32(aI)+2)))
	bl = do
	aJ = 1
P:
	if bl&255 != 0 {
		goto Q
	}
	m.StepsLeft = b - 1
	Fn823(m, c, 8401646)
	a = m.M
	b = m.StepsLeft
	dp = m.ExcPending
	if dp != 0 {
		goto c
	}
r:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 1
	m.StepsLeft = b - 1
	Fn5416(m, ac)
	a = m.M
	b = m.StepsLeft
	dx = m.ExcPending
	if dx != 0 {
		goto c
	}
	goto k
s:
	ab = d + bf
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+1)))
	if 6 <= uint32((c9+-48)&255) {
		goto b
	}
	da = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+2)))
	if 10 <= uint32((da+-48)&255) {
		goto b
	}
	db = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+3)))
	if db != 90 {
		aM = ak
		goto p
	}
	dc = *(*int32)(unsafe.Add(a, uint32(c)+64))
	dd = *(*int32)(unsafe.Add(a, uint32(c)+56))
	bg = dc | dd
	if bg != 0 {
		goto R
	}
	bh = 68
S:
	*(*int32)(unsafe.Add(a, uint32(c+bh))) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ab + 4
	if bg != 0 {
		goto T
	}
	bi = c + 40
U:
	B = *(*int32)(unsafe.Add(a, uint32(bi)))
	m.StepsLeft = b - 1
	bj = Fn824(m, c)
	a = m.M
	b = m.StepsLeft
	de = m.ExcPending
	if de != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = bj
	m.StepsLeft = b - 1
	dG = Fn826(m, c+76, 4)
	a = m.M
	b = m.StepsLeft
	df = m.ExcPending
	if df != 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(B))) = dG
	m.StepsLeft = b - 1
	dH = Fn826(m, c+76, 2)
	a = m.M
	b = m.StepsLeft
	dg = m.ExcPending
	if dg != 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = dH
	m.StepsLeft = b - 1
	dI = Fn826(m, c+76, 2)
	a = m.M
	b = m.StepsLeft
	dh = m.ExcPending
	if dh != 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(B)+16)) = dI
	m.StepsLeft = b - 1
	dJ = Fn826(m, c+76, 2)
	a = m.M
	b = m.StepsLeft
	di = m.ExcPending
	if di != 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(B)+24)) = dJ
	m.StepsLeft = b - 1
	dK = Fn826(m, c+76, 2)
	a = m.M
	b = m.StepsLeft
	dj = m.ExcPending
	if dj != 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(B)+32)) = dK
	m.StepsLeft = b - 1
	dL = Fn826(m, c+76, 2)
	a = m.M
	b = m.StepsLeft
	dk = m.ExcPending
	if dk != 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(B)+40)) = dL
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 1
	m.StepsLeft = b - 1
	Fn5416(m, bj)
	a = m.M
	b = m.StepsLeft
	dl = m.ExcPending
	if dl != 0 {
		goto c
	}
	goto k
t:
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(d)+7)))
	if cY != 45 {
		goto b
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if uint32(aa) < 48 {
		goto b
	}
	if aa == 48 {
		goto V
	}
	if uint32(aa) < 51 {
		goto W
	}
	if aa != 51 {
		goto b
	}
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if cZ&254 != 48 {
		goto b
	}
u:
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+10)))
	if c2 != 84 {
		goto b
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(d)+11)))
	if uint32(aG) < 48 {
		goto b
	}
	if uint32(aG) < 50 {
		goto X
	}
	if aG != 50 {
		goto b
	}
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+12)))
	if 5 <= uint32((c3+-48)&255) {
		goto b
	}
Y:
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+13)))
	if c5 != 58 {
		goto b
	}
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+14)))
	if 6 <= uint32((c6+-48)&255) {
		goto b
	}
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+15)))
	if 10 <= uint32((c7+-48)&255) {
		goto b
	}
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if c8 != 58 {
		goto b
	}
	bf = 16
	goto s
v:
	e = J
	goto a
w:
	e = L
	goto a
d:
	cN = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	Fn5416(m, cN)
	a = m.M
	b = m.StepsLeft
	cO = m.ExcPending
	if cO != 0 {
		goto c
	}
	bb = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if l6 == 0 {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(l6))) = bb
aa:
	bc = *(*int32)(unsafe.Add(a, uint32(c)+40))
	cQ = *(*int32)(unsafe.Add(a, uint32(c)+68))
	if cQ == 0 {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = bc
ac:
	bd = *(*int32)(unsafe.Add(a, uint32(c)+44))
	cS = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if cS == 0 {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = bd
ae:
	be = *(*int32)(unsafe.Add(a, uint32(c)+48))
	cU = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if cU == 0 {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = be
ag:
	cW = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if cW == 0 {
		goto n
	}
	cX = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(l5))) = cX
	goto n
L:
	if 79 < uint32(g) {
		goto ah
	}
	if g == 45 {
		goto g
	}
	if uint32(g) < 48 {
		goto l
	}
	if uint32(g) < 58 {
		goto ai
	}
	goto g
M:
	if g == 32 {
		goto l
	}
	if g != 44 {
		goto g
	}
	goto l
i:
	J = h + 1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = J
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	if 9 < uint32((cK+-48)&255) {
		goto v
	}
	a8 = r - h
	K = h + 2
	aA = a8 + -2
	aB = h + 4
	aC = a8 + -4
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aA < 2 {
		goto d
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if 72 < uint32(v) {
		goto ak
	}
	if uint32(v) < 48 {
		goto v
	}
	a9 = -1
	ba = 1
	L = K + ba
	if uint32(v) < 58 {
		K = L
		aA = aA + a9
		aB = aB + ba
		aC = aC + a9
		goto aj
	}
	if v != 72 {
		e = J
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = L
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if uint32((cL+-48)&255) <= 9 {
		goto al
	}
	goto w
am:
	if aw != 84 {
		e = u
		goto a
	}
	h = u
	goto i
e:
	a7 = q + 1
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(q)+1)))
	if cJ != 84 {
		e = a7
		goto a
	}
	h = a7
	goto i
h:
	u = p + 1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = u
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(p)+1)))
	if uint32(aw) < 48 {
		e = u
		goto a
	}
	if 57 < uint32(aw) {
		goto am
	}
	ax = r - p + -2
	a6 = u
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ax < 3 {
		goto d
	}
	ay = a6 + 1
	az = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	if uint32(az) < 48 {
		e = u
		goto a
	}
	if uint32(az) < 58 {
		ax = ax + -1
		a6 = ay
		goto an
	}
	if az != 68 {
		e = u
		goto a
	}
	q = ay
	goto e
j:
	A = o + 1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = A
	au = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	if uint32(au) < 48 {
		e = A
		goto a
	}
	if 57 < uint32(au) {
		goto ao
	}
	av = r - o + -2
	I = o + 2
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if av < 3 {
		goto d
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if 67 < uint32(W) {
		goto aq
	}
	if 10 <= uint32((W+-48)&255) {
		e = A
		goto a
	}
	av = av + -1
	I = I + 1
	goto ap
m:
	n = s + 1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = n
	as = int32(*(*uint8)(unsafe.Add(a, uint32(s)+1)))
	if uint32(as) < 48 {
		e = n
		goto a
	}
	if 57 < uint32(as) {
		goto ar
	}
	at = r - s + -2
	z = s + 2
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if at < 3 {
		goto d
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if 68 < uint32(t) {
		goto at
	}
	if uint32(t) < 48 {
		e = n
		goto a
	}
	if uint32(t) < 58 {
		at = at + -1
		z = z + 1
		goto as
	}
	if t != 68 {
		e = n
		goto a
	}
	q = z + 0
	goto e
x:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(d)+6)))
	if uint32(V) < 48 {
		goto b
	}
	if V == 48 {
		goto au
	}
	if uint32(V) < 51 {
		goto av
	}
	if V != 51 {
		goto b
	}
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(d)+7)))
	if cB&254 != 48 {
		goto b
	}
y:
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if cE != 84 {
		goto b
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if uint32(ar) < 48 {
		goto b
	}
	if uint32(ar) < 50 {
		goto aw
	}
	if ar != 50 {
		goto b
	}
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(d)+10)))
	if 5 <= uint32((cF+-48)&255) {
		goto b
	}
ax:
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(d)+11)))
	if 6 <= uint32((cH+-48)&255) {
		goto b
	}
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(d)+12)))
	if 10 <= uint32((cI+-48)&255) {
		goto b
	}
	bf = 12
	goto s
z:
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if b6 != 45 {
		e = f
		goto a
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if uint32(ap) < 48 {
		e = f
		goto a
	}
	if uint32(ap) < 51 {
		goto ay
	}
	if ap != 51 {
		e = f
		goto a
	}
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+10)))
	if b7&254 != 48 {
		e = f
		goto a
	}
az:
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+11)))
	if b9 != 84 {
		e = f
		goto a
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(d)+12)))
	if uint32(aq) < 48 {
		e = f
		goto a
	}
	if uint32(aq) < 50 {
		goto aA
	}
	if aq != 50 {
		e = f
		goto a
	}
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(d)+13)))
	if 5 <= uint32((ca+-48)&255) {
		e = f
		goto a
	}
aB:
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(d)+14)))
	if cc != 58 {
		e = f
		goto a
	}
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(d)+15)))
	if 6 <= uint32((cd+-48)&255) {
		e = f
		goto a
	}
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if uint32((ce+-58)&255) < 246 {
		e = f
		goto a
	}
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(d)+17)))
	if cf != 58 {
		e = f
		goto a
	}
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(d)+18)))
	if uint32((cg+-54)&255) < 250 {
		e = f
		goto a
	}
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(d)+19)))
	if uint32((ch+-58)&255) < 246 {
		e = f
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = d + 20
	m.StepsLeft = b - 1
	a5 = Fn824(m, c)
	a = m.M
	b = m.StepsLeft
	ci = m.ExcPending
	if ci != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = a5
	m.StepsLeft = b - 1
	dA = Fn825(m, c+76, 4)
	a = m.M
	b = m.StepsLeft
	cj = m.ExcPending
	if cj != 0 {
		goto c
	}
	ck = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(ck))) = dA
	cl = *(*int32)(unsafe.Add(a, uint32(c)+76))
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = cl + 1
	m.StepsLeft = b - 1
	dB = Fn825(m, c+76, 2)
	a = m.M
	b = m.StepsLeft
	cm = m.ExcPending
	if cm != 0 {
		goto c
	}
	cn = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(cn)+8)) = dB
	co = *(*int32)(unsafe.Add(a, uint32(c)+76))
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = co + 1
	m.StepsLeft = b - 1
	dC = Fn825(m, c+76, 2)
	a = m.M
	b = m.StepsLeft
	cp = m.ExcPending
	if cp != 0 {
		goto c
	}
	cq = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(cq)+16)) = dC
	cr = *(*int32)(unsafe.Add(a, uint32(c)+76))
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = cr + 1
	m.StepsLeft = b - 1
	dD = Fn825(m, c+76, 2)
	a = m.M
	b = m.StepsLeft
	cs = m.ExcPending
	if cs != 0 {
		goto c
	}
	ct = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(ct)+24)) = dD
	cu = *(*int32)(unsafe.Add(a, uint32(c)+76))
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = cu + 1
	m.StepsLeft = b - 1
	dE = Fn825(m, c+76, 2)
	a = m.M
	b = m.StepsLeft
	cv = m.ExcPending
	if cv != 0 {
		goto c
	}
	cw = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(cw)+32)) = dE
	cx = *(*int32)(unsafe.Add(a, uint32(c)+76))
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = cx + 1
	m.StepsLeft = b - 1
	dF = Fn825(m, c+76, 2)
	a = m.M
	b = m.StepsLeft
	cy = m.ExcPending
	if cy != 0 {
		goto c
	}
	cz = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(cz)+40)) = dF
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 1
	m.StepsLeft = b - 1
	Fn5416(m, a5)
	a = m.M
	b = m.StepsLeft
	cA = m.ExcPending
	if cA != 0 {
		goto c
	}
	goto k
aC:
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+7)))
	if 10 <= uint32((b5+-48)&255) {
		e = f
		goto a
	}
	goto z
aD:
	ao = aY + -6
	y = d + 5
	a3 = a2
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = a3 & 255
	if 76 < uint32(l) {
		goto aF
	}
	if 57 < uint32(l) {
		goto aG
	}
	if uint32(l) < 48 {
		e = f
		goto a
	}
	if ao < 3 {
		goto d
	}
	a4 = y + 1
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(a4))))
	ao = ao + -1
	y = a4
	a3 = b4
	goto aE
aH:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(d)+6)))
	if uint32(an) < 48 {
		e = f
		goto a
	}
	if an == 48 {
		goto aC
	}
	if 50 <= uint32(an) {
		e = f
		goto a
	}
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+7)))
	if 3 <= uint32((b3+-48)&255) {
		e = f
		goto a
	}
	goto z
aI:
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+6)))
	if 9 <= uint32((b2+-49)&255) {
		goto b
	}
	goto t
aJ:
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	if 9 <= uint32((b1+-49)&255) {
		goto b
	}
	goto x
aK:
	if 87 < uint32(k) {
		goto aL
	}
	if k == 77 {
		o = U
		goto j
	}
	if k != 87 {
		e = f
		goto a
	}
	p = U
	goto h
aM:
	if k != 68 {
		e = f
		goto a
	}
	q = U
	goto e
aN:
	if R == 48 {
		goto aJ
	}
	if 50 <= uint32(R) {
		goto b
	}
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	if 3 <= uint32((b0+-48)&255) {
		goto b
	}
	goto x
aO:
	S = d + 2
	i = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if 76 < uint32(i) {
		goto aP
	}
	if 57 < uint32(i) {
		goto aQ
	}
	if uint32(i) < 48 {
		e = f
		goto a
	}
	T = d + 3
	j = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	if 76 < uint32(j) {
		goto aR
	}
	if 57 < uint32(j) {
		goto aS
	}
	if uint32(j) < 48 {
		e = f
		goto a
	}
	U = d + 4
	k = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if 76 < uint32(k) {
		goto aK
	}
	if 57 < uint32(k) {
		goto aM
	}
	if uint32(k) < 48 {
		e = f
		goto a
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	if a2 == 45 {
		goto aH
	}
	goto aD
aT:
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if 10 <= uint32((bX+-48)&255) {
		goto b
	}
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	if 10 <= uint32((bY+-48)&255) {
		goto b
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if 47 < uint32(R) {
		goto aN
	}
	if R != 45 {
		goto b
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	if uint32(am) < 48 {
		goto b
	}
	if am == 48 {
		goto aI
	}
	if 50 <= uint32(am) {
		goto b
	}
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+6)))
	if 3 <= uint32((bZ+-48)&255) {
		goto b
	}
	goto t
aU:
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if uint32((bS+-58)&255) < 246 {
		goto g
	}
	H = d + 2
aV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(r) <= uint32(H) {
		goto d
	}
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if 245 < uint32((bT+-58)&255) {
		H = H + 1
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = H + 0
	m.StepsLeft = b - 1
	a1 = Fn824(m, c)
	a = m.M
	b = m.StepsLeft
	bU = m.ExcPending
	if bU != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = a1 + 1
	m.StepsLeft = b - 1
	dz = Fn825(m, c+76, 9)
	a = m.M
	b = m.StepsLeft
	bV = m.ExcPending
	if bV != 0 {
		goto c
	}
	*(*uint32)(unsafe.Add(a, uint32(c)+52)) = uint32(dz)
	m.StepsLeft = b - 1
	Fn5416(m, a1)
	a = m.M
	b = m.StepsLeft
	bW = m.ExcPending
	if bW != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = 1
	goto k
aW:
	f = d + 1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f
	al = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if uint32(al) < 48 {
		e = f
		goto a
	}
	if uint32(al) < 58 {
		goto aO
	}
	if al == 84 {
		h = f
		goto i
	}
	e = f
	goto a
ai:
	ak = d + 1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ak
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if uint32((bR+-48)&255) < 10 {
		goto aT
	}
	goto b
ah:
	switch g + -80 {
	case 0:
		goto aW
	default:
		goto g
	case 2:
		goto aU
	}
aX:
	if i != 89 {
		e = f
		goto a
	}
	s = S
	goto m
aQ:
	if i != 68 {
		e = f
		goto a
	}
	q = S
	goto e
aR:
	if 87 < uint32(j) {
		goto aY
	}
	if j == 77 {
		o = T
		goto j
	}
	if j != 87 {
		e = f
		goto a
	}
	p = T
	goto h
aS:
	if j != 68 {
		e = f
		goto a
	}
	q = T
	goto e
aP:
	if 87 < uint32(i) {
		goto aX
	}
	if i == 77 {
		o = S
		goto j
	}
	if i != 87 {
		e = f
		goto a
	}
	p = S
	goto h
aY:
	if j != 89 {
		e = f
		goto a
	}
	s = T
	goto m
aL:
	if k != 89 {
		e = f
		goto a
	}
	s = U
	goto m
aF:
	if 87 < uint32(l) {
		goto aZ
	}
	if l == 87 {
		p = y
		goto h
	}
	if l != 77 {
		e = f
		goto a
	}
	o = y
	goto j
aG:
	if l != 68 {
		e = f
		goto a
	}
	q = y
	goto e
aZ:
	if l != 89 {
		e = f
		goto a
	}
	s = y
	goto m
ay:
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+10)))
	if 10 <= uint32((b8+-48)&255) {
		e = f
		goto a
	}
	goto az
aA:
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(d)+13)))
	if 10 <= uint32((cb+-48)&255) {
		e = f
		goto a
	}
	goto aB
av:
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(d)+7)))
	if 10 <= uint32((cD+-48)&255) {
		goto b
	}
	goto y
au:
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(d)+7)))
	if 9 <= uint32((cC+-49)&255) {
		goto b
	}
	goto y
aw:
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(d)+10)))
	if 10 <= uint32((cG+-48)&255) {
		goto b
	}
	goto ax
at:
	if 77 < uint32(t) {
		goto a0
	}
	if t != 77 {
		e = n
		goto a
	}
	o = z
	goto j
ar:
	if as != 84 {
		e = n
		goto a
	}
	h = n
	goto i
a0:
	if t != 87 {
		e = n
		goto a
	}
	p = z
	goto h
ao:
	if au != 84 {
		e = A
		goto a
	}
	h = A
	goto i
aq:
	if W == 87 {
		p = I
		goto h
	}
	if W != 68 {
		e = A
		goto a
	}
	q = I
	goto e
q:
	e = aF + 1
	goto a
A:
	Z = Y + 2
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = Z
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+2)))
	if 9 < uint32((cM+-48)&255) {
		e = Z
		goto a
	}
	O = Y + 3
a1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(r) <= uint32(O) {
		goto d
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if uint32(aE) < 48 {
		e = Z
		goto a
	}
	if uint32(aE) < 58 {
		O = O + 1
		goto a1
	}
	if aE != 83 {
		e = Z
		goto a
	}
	aF = O + 0
	goto q
al:
	aD = aC
	N = aB
a2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aD < 2 {
		goto d
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if 76 < uint32(X) {
		goto a3
	}
	if 10 <= uint32((X+-48)&255) {
		goto w
	}
	aD = aD + -1
	N = N + 1
	goto a2
ak:
	if 77 < uint32(v) {
		goto a4
	}
	if v != 77 {
		e = J
		goto a
	}
	Y = K + -1
	goto A
a4:
	if v != 83 {
		e = J
		goto a
	}
	aF = K
	goto q
a3:
	if X == 77 {
		Y = N + -1
		goto A
	}
	if X != 83 {
		e = L
		goto a
	}
	aF = N
	goto q
Z:
	m.StepsLeft = b - 1
	Fn653(m, bb)
	a = m.M
	b = m.StepsLeft
	cP = m.ExcPending
	if cP != 0 {
		goto c
	}
	goto aa
ab:
	m.StepsLeft = b - 1
	Fn644(m, bc)
	a = m.M
	b = m.StepsLeft
	cR = m.ExcPending
	if cR != 0 {
		goto c
	}
	goto ac
ad:
	m.StepsLeft = b - 1
	Fn644(m, bd)
	a = m.M
	b = m.StepsLeft
	cT = m.ExcPending
	if cT != 0 {
		goto c
	}
	goto ae
af:
	m.StepsLeft = b - 1
	Fn648(m, be)
	a = m.M
	b = m.StepsLeft
	cV = m.ExcPending
	if cV != 0 {
		goto c
	}
	goto ag
W:
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if 10 <= uint32((c1+-48)&255) {
		goto b
	}
	goto u
V:
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if 9 <= uint32((c0+-49)&255) {
		goto b
	}
	goto u
X:
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+12)))
	if 10 <= uint32((c4+-48)&255) {
		goto b
	}
	goto Y
R:
	bh = 72
	goto S
T:
	bi = c + 44
	goto U
Q:
	m.StepsLeft = b - 1
	x = Fn825(m, c+76, 12)
	a = m.M
	b = m.StepsLeft
	dq = m.ExcPending
	if dq != 0 {
		goto c
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c)+76))
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(aK))))
	switch aL + -83 {
	case 0:
		goto a5
	case 1, 2, 3, 5:
		goto B
	case 4:
		goto a6
	case 6:
		goto a7
	default:
	}
	switch aL + -68 {
	case 0:
		goto a8
	case 1, 2, 3:
		goto B
	case 4:
		goto a9
	default:
	}
	if aL == 77 {
		goto ba
	}
B:
	m.StepsLeft = b - 1
	Fn823(m, c, 8442882)
	a = m.M
	b = m.StepsLeft
	du = m.ExcPending
	if du != 0 {
		goto c
	}
f:
	bp = aK + 1
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = bp
	dv = *(*int32)(unsafe.Add(a, uint32(c)+36))
	dw = *(*int32)(unsafe.Add(a, uint32(dv)+8))
	if dw != 0 {
		goto r
	}
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(bp))))
	if bq != 0 {
		aH = bq
		bk = aJ
		aI = aK
		goto O
	}
	goto r
ba:
	bo = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if aJ == 0 {
		goto bb
	}
	*(*int64)(unsafe.Add(a, uint32(bo)+32)) = x
	goto f
a5:
	dt = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(dt)+40)) = x
	goto f
a9:
	ds = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(ds)+24)) = x
	goto f
a8:
	bn = *(*int32)(unsafe.Add(a, uint32(c)+48))
	dN = *(*int64)(unsafe.Add(a, uint32(bn)+16))
	*(*int64)(unsafe.Add(a, uint32(bn)+16)) = dN + x
	goto f
a6:
	bm = *(*int32)(unsafe.Add(a, uint32(c)+48))
	dM = *(*int64)(unsafe.Add(a, uint32(bm)+16))
	*(*int64)(unsafe.Add(a, uint32(bm)+16)) = dM + x*7
	goto f
a7:
	dr = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(dr))) = x
	goto f
bb:
	*(*int64)(unsafe.Add(a, uint32(bo)+8)) = x
	goto f
}
func Fn1013(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var by, ao, ap, k, d, K, bz, s, dI, dJ, dK, dL, dM, dN, dO, dP int32
	var A, dQ, bA, aq, dR, bB, ar, dS, bC, as, dT, bD, at, dU, bE, au int32
	var dV, bF, bG, dW, av, bH, dX, bI, bJ, V, dY, aw, dZ, d0, z, bK int32
	var d1, bL, W, L, d2, bM, bN, ax, ay, bO, bP, d3, d4, bQ, X, bR int32
	var Y, bS, d5, bT, bU, bV, bW, d6, d7, bX, d8, d9, ea, eb, ec, bY int32
	var az, aA, bZ, l, e, N, b0, t, ed, ee, ef, eg, eh, ei, ej, ek int32
	var B, el, b1, aB, em, b2, aC, en, b3, aD, eo, b4, aE, ep, b5, aF int32
	var eq, b6, b7, er, aG, b8, es, b9, ca, Z, et, aH, eu, ev, C, cb int32
	var ew, cc, aa, O, ex, cd, ce, aI, aJ, cf, cg, ey, ez, ch, ab, ci int32
	var ac, cj, eA, ck, cl, cm, cn, eB, eC, co, eD, eE, eF, cp, aK, aL int32
	var cq, n, f, P, cr, u, eG, eH, eI, eJ, eK, eL, eM, eN, D, eO int32
	var cs, aM, eP, ct, aN, eQ, cu, aO, eR, cv, aP, eS, cw, aQ, eT, cx int32
	var cy, eU, aR, cz, eV, cA, cB, ad, eW, aS, eX, eY, E, cC, eZ, cD int32
	var ae, Q, e0, cE, cF, aT, aU, cG, cH, e1, e2, cI, af, cJ, ag, cK int32
	var e3, cL, cM, cN, cO, e4, e5, cP, e6, e7, e8, cQ, aV, aW, cR, o int32
	var g, R, cS, v, e9, fa, fb, fc, fd, fe, ff, fg, F, fh, cT, aX int32
	var fi, cU, aY, fj, cV, aZ, fk, cW, a0, fl, cX, a1, fm, cY, cZ, fn int32
	var a2, c0, fo, c1, c2, ah, fp, a3, fq, fr, ai, fs, aj, a4, ft, fu int32
	var fv, c3, fw, fx, fy, fz, a5, a6, c4, p, h, S, c5, w, fA, fB int32
	var fC, fD, fE, fF, fG, fH, G, fI, c6, a7, fJ, c7, a8, fK, c8, a9 int32
	var fL, c9, ba, fM, da, bb, fN, db, dc, fO, bc, dd, fP, de, df, ak int32
	var fQ, bd, fR, fS, al, fT, H, dg, be, bf, dh, q, i, T, di, x int32
	var fU, fV, fW, fX, fY, fZ, f0, f1, I, f2, dj, bg, f3, dk, bh, f4 int32
	var dl, bi, f5, dm, bj, f6, dn, bk, f7, do, dp, f8, bl, dq, f9, dr int32
	var ds, am, ga, bm, gb, gc, bn, dt, bo, bp, du, r, j, U, dv, y int32
	var gd, ge, gf, gg, gh, gi, gj, gk, J, gl, dw, bq, gm, dx, br, gn int32
	var dy, bs, gp, dz, bt, gq, dA, bu, gr, dB, dC, gs, bv, dD, gt, dE int32
	var dF, an, gu, bw, gv, gw, bx, dG, dH, c int32
	by = 0
	ao = 8401593
	ap = 5
	k = 5381
	d = by
	K = by
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bz = ap + K
	if uint32(bz) < 8 {
		goto ah
	}
	s = 33
	dI = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[37]))))
	dJ = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[38]))))
	dK = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[39]))))
	dL = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[40]))))
	dM = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[41]))))
	dN = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[42]))))
	dO = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[43]))))
	dP = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[44]))))
	k = (((((((k*s+dI)*s+dJ)*s+dK)*s+dL)*s+dM)*s+dN)*s+dO)*s + dP
	d = d + 8
	K = K + -8
	goto ag
c:
	m.StepsLeft = b
	return 0
ai:
	if z == 0 {
		goto c
	}
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(z)+8)))
	if bK != 8 {
		bY = bK
		goto n
	}
	d1 = 0
	bL = *(*int32)(unsafe.Add(a, uint32(z)))
	W = *(*int32)(unsafe.Add(a, uint32(bL)+16))
	L = *(*int32)(unsafe.Add(a, _consts[45]))
	if W == L {
		bT = bL
		goto aj
	}
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(L)+16)))
	if d2&1 == 0 {
		goto ak
	}
	bM = *(*int32)(unsafe.Add(a, uint32(W)+268))
	if bM != 0 {
		goto al
	}
	bS = 0
am:
	if bS == 0 {
		goto an
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(z)))
	bT = d5
aj:
	bU = bT + -8
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	if bV == 0 {
		c = d1
		goto a
	}
	bW = *(*int32)(unsafe.Add(a, uint32(l0)))
	if bW == 0 {
		bX = bV
		goto ao
	}
	m.StepsLeft = b - 1
	Fn644(m, bW)
	a = m.M
	b = m.StepsLeft
	d6 = m.ExcPending
	if d6 != 0 {
		goto b
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(bU)))
	bX = d7
ao:
	m.StepsLeft = b - 1
	d8 = Fn646(m, bX)
	a = m.M
	b = m.StepsLeft
	d9 = m.ExcPending
	if d9 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = d8
	ea = *(*int32)(unsafe.Add(a, uint32(z)))
	eb = *(*int32)(unsafe.Add(a, uint32(ea)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = eb
ap:
	az = 8498334
	aA = 3
	bZ = 0
	l = 5381
	e = bZ
	N = bZ
aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b0 = aA + N
	if uint32(b0) < 8 {
		goto ar
	}
	t = 33
	ed = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[46]))))
	ee = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[47]))))
	ef = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[48]))))
	eg = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[49]))))
	eh = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[50]))))
	ei = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[51]))))
	ej = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[52]))))
	ek = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[53]))))
	l = (((((((l*t+ed)*t+ee)*t+ef)*t+eg)*t+eh)*t+ei)*t+ej)*t + ek
	e = e + 8
	N = N + -8
	goto aq
ah:
	A = ao - K
	switch bz {
	default:
		av = k
	case 1:
		goto as
	case 2:
		bE = k
		au = A
		goto o
	case 3:
		goto at
	case 4:
		bC = k
		as = A
		goto p
	case 5:
		goto au
	case 6:
		bA = k
		aq = A
		goto q
	case 7:
		goto av
	}
aw:
	bH = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	dX = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bI = bH + (dX|av)<<2
ax:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	if bJ != -1 {
		goto ay
	}
	z = 0
az:
	goto ai
r:
	dW = int32(*(*int8)(unsafe.Add(a, uint32(bG))))
	av = bF*33 + dW
	goto aw
o:
	dV = int32(*(*int8)(unsafe.Add(a, uint32(au))))
	bF = bE*33 + dV
	bG = au + 1
	goto r
s:
	dU = int32(*(*int8)(unsafe.Add(a, uint32(at))))
	bE = bD*33 + dU
	au = at + 1
	goto o
p:
	dT = int32(*(*int8)(unsafe.Add(a, uint32(as))))
	bD = bC*33 + dT
	at = as + 1
	goto s
t:
	dS = int32(*(*int8)(unsafe.Add(a, uint32(ar))))
	bC = bB*33 + dS
	as = ar + 1
	goto p
q:
	dR = int32(*(*int8)(unsafe.Add(a, uint32(aq))))
	bB = bA*33 + dR
	ar = aq + 1
	goto t
av:
	dQ = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[37]))))
	bA = k*33 + dQ
	aq = ao - K + 1
	goto q
as:
	bF = k
	bG = A
	goto r
at:
	bD = k
	at = A
	goto s
au:
	bB = k
	ar = A
	goto t
ay:
	V = bH + bJ
	dY = *(*int32)(unsafe.Add(a, uint32(V)+16))
	if dY != av|-2147483648 {
		goto g
	}
	aw = *(*int32)(unsafe.Add(a, uint32(V)+20))
	if aw == 0 {
		goto g
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	if dZ != ap {
		goto g
	}
	m.StepsLeft = b - 1
	d0 = Fn7207(m, aw+16, ao, ap)
	a = m.M
	b = m.StepsLeft
	if d0 == 0 {
		z = V
		goto az
	}
g:
	bI = V + 12
	goto ax
a:
	m.StepsLeft = b
	return c
n:
	if bY&255 != 1 {
		goto c
	}
	goto ap
an:
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(z)+8)))
	bY = ec
	goto n
d:
	bS = Y
	goto am
ak:
	bQ = W
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	X = *(*int32)(unsafe.Add(a, uint32(bQ)+8))
	bR = base.B2i32(X == L)
	if X == L {
		Y = bR
		goto d
	}
	if X != 0 {
		bQ = X
		goto aA
	}
	Y = bR
	goto d
al:
	bN = bM + 1
	ax = 0
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ay = bN + -1
	bO = 0
	bP = base.B2i32(ay != bO)
	if ay == bO {
		Y = bP
		goto d
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(W)+284))
	d4 = *(*int32)(unsafe.Add(a, uint32(d3+ax)))
	if d4 != L {
		bN = ay
		ax = ax + 4
		goto aB
	}
	Y = bP
	goto d
b:
	m.StepsLeft = b
	return 0
aC:
	if C == 0 {
		goto c
	}
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(C)+8)))
	if cb != 8 {
		cp = cb
		goto u
	}
	ew = 0
	cc = *(*int32)(unsafe.Add(a, uint32(C)))
	aa = *(*int32)(unsafe.Add(a, uint32(cc)+16))
	O = *(*int32)(unsafe.Add(a, _consts[45]))
	if aa == O {
		ck = cc
		goto aD
	}
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(O)+16)))
	if ex&1 == 0 {
		goto aE
	}
	cd = *(*int32)(unsafe.Add(a, uint32(aa)+268))
	if cd != 0 {
		goto aF
	}
	cj = 0
aG:
	if cj == 0 {
		goto aH
	}
	eA = *(*int32)(unsafe.Add(a, uint32(C)))
	ck = eA
aD:
	cl = ck + -8
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	if cm == 0 {
		c = ew
		goto a
	}
	cn = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if cn == 0 {
		co = cm
		goto aI
	}
	m.StepsLeft = b - 1
	Fn644(m, cn)
	a = m.M
	b = m.StepsLeft
	eB = m.ExcPending
	if eB != 0 {
		goto b
	}
	eC = *(*int32)(unsafe.Add(a, uint32(cl)))
	co = eC
aI:
	m.StepsLeft = b - 1
	eD = Fn646(m, co)
	a = m.M
	b = m.StepsLeft
	eE = m.ExcPending
	if eE != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = eD
aJ:
	aK = 8403488
	aL = 7
	cq = 0
	n = 5381
	f = cq
	P = cq
aK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cr = aL + P
	if uint32(cr) < 8 {
		goto aL
	}
	u = 33
	eG = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[54]))))
	eH = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[55]))))
	eI = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[56]))))
	eJ = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[57]))))
	eK = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[58]))))
	eL = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[59]))))
	eM = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[60]))))
	eN = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[61]))))
	n = (((((((n*u+eG)*u+eH)*u+eI)*u+eJ)*u+eK)*u+eL)*u+eM)*u + eN
	f = f + 8
	P = P + -8
	goto aK
ar:
	B = az - N
	switch b0 {
	default:
		aG = l
	case 1:
		goto aM
	case 2:
		b5 = l
		aF = B
		goto v
	case 3:
		goto aN
	case 4:
		b3 = l
		aD = B
		goto w
	case 5:
		goto aO
	case 6:
		b1 = l
		aB = B
		goto x
	case 7:
		goto aP
	}
aQ:
	b8 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	es = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	b9 = b8 + (es|aG)<<2
aR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	if ca != -1 {
		goto aS
	}
	C = 0
aT:
	goto aC
y:
	er = int32(*(*int8)(unsafe.Add(a, uint32(b7))))
	aG = b6*33 + er
	goto aQ
v:
	eq = int32(*(*int8)(unsafe.Add(a, uint32(aF))))
	b6 = b5*33 + eq
	b7 = aF + 1
	goto y
z:
	ep = int32(*(*int8)(unsafe.Add(a, uint32(aE))))
	b5 = b4*33 + ep
	aF = aE + 1
	goto v
w:
	eo = int32(*(*int8)(unsafe.Add(a, uint32(aD))))
	b4 = b3*33 + eo
	aE = aD + 1
	goto z
A:
	en = int32(*(*int8)(unsafe.Add(a, uint32(aC))))
	b3 = b2*33 + en
	aD = aC + 1
	goto w
x:
	em = int32(*(*int8)(unsafe.Add(a, uint32(aB))))
	b2 = b1*33 + em
	aC = aB + 1
	goto A
aP:
	el = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[46]))))
	b1 = l*33 + el
	aB = az - N + 1
	goto x
aM:
	b6 = l
	b7 = B
	goto y
aN:
	b4 = l
	aE = B
	goto z
aO:
	b2 = l
	aC = B
	goto A
aS:
	Z = b8 + ca
	et = *(*int32)(unsafe.Add(a, uint32(Z)+16))
	if et != aG|-2147483648 {
		goto h
	}
	aH = *(*int32)(unsafe.Add(a, uint32(Z)+20))
	if aH == 0 {
		goto h
	}
	eu = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	if eu != aA {
		goto h
	}
	m.StepsLeft = b - 1
	ev = Fn7207(m, aH+16, az, aA)
	a = m.M
	b = m.StepsLeft
	if ev == 0 {
		C = Z
		goto aT
	}
h:
	b9 = Z + 12
	goto aR
u:
	if cp&255 != 1 {
		goto c
	}
	goto aJ
aH:
	eF = int32(*(*uint8)(unsafe.Add(a, uint32(C)+8)))
	cp = eF
	goto u
e:
	cj = ac
	goto aG
aE:
	ch = aa
aU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ab = *(*int32)(unsafe.Add(a, uint32(ch)+8))
	ci = base.B2i32(ab == O)
	if ab == O {
		ac = ci
		goto e
	}
	if ab != 0 {
		ch = ab
		goto aU
	}
	ac = ci
	goto e
aF:
	ce = cd + 1
	aI = 0
aV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aJ = ce + -1
	cf = 0
	cg = base.B2i32(aJ != cf)
	if aJ == cf {
		ac = cg
		goto e
	}
	ey = *(*int32)(unsafe.Add(a, uint32(aa)+284))
	ez = *(*int32)(unsafe.Add(a, uint32(ey+aI)))
	if ez != O {
		ce = aJ
		aI = aI + 4
		goto aV
	}
	ac = cg
	goto e
aW:
	if E == 0 {
		goto c
	}
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(E)+8)))
	if cC != 8 {
		cQ = cC
		goto B
	}
	eZ = 0
	cD = *(*int32)(unsafe.Add(a, uint32(E)))
	ae = *(*int32)(unsafe.Add(a, uint32(cD)+16))
	Q = *(*int32)(unsafe.Add(a, _consts[45]))
	if ae == Q {
		cL = cD
		goto aX
	}
	e0 = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+16)))
	if e0&1 == 0 {
		goto aY
	}
	cE = *(*int32)(unsafe.Add(a, uint32(ae)+268))
	if cE != 0 {
		goto aZ
	}
	cK = 0
a0:
	if cK == 0 {
		goto a1
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(E)))
	cL = e3
aX:
	cM = cL + -8
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	if cN == 0 {
		c = eZ
		goto a
	}
	cO = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if cO == 0 {
		cP = cN
		goto a2
	}
	m.StepsLeft = b - 1
	Fn644(m, cO)
	a = m.M
	b = m.StepsLeft
	e4 = m.ExcPending
	if e4 != 0 {
		goto b
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(cM)))
	cP = e5
a2:
	m.StepsLeft = b - 1
	e6 = Fn646(m, cP)
	a = m.M
	b = m.StepsLeft
	e7 = m.ExcPending
	if e7 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e6
a3:
	aV = 8465268
	aW = 8
	cR = 0
	o = 5381
	g = cR
	R = cR
a4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cS = aW + R
	if uint32(cS) < 8 {
		goto a5
	}
	v = 33
	e9 = int32(*(*int8)(unsafe.Add(a, uint32(g)+uint32(_consts[62]))))
	fa = int32(*(*int8)(unsafe.Add(a, uint32(g)+uint32(_consts[63]))))
	fb = int32(*(*int8)(unsafe.Add(a, uint32(g)+uint32(_consts[64]))))
	fc = int32(*(*int8)(unsafe.Add(a, uint32(g)+uint32(_consts[65]))))
	fd = int32(*(*int8)(unsafe.Add(a, uint32(g)+uint32(_consts[66]))))
	fe = int32(*(*int8)(unsafe.Add(a, uint32(g)+uint32(_consts[67]))))
	ff = int32(*(*int8)(unsafe.Add(a, uint32(g)+uint32(_consts[68]))))
	fg = int32(*(*int8)(unsafe.Add(a, uint32(g)+uint32(_consts[69]))))
	o = (((((((o*v+e9)*v+fa)*v+fb)*v+fc)*v+fd)*v+fe)*v+ff)*v + fg
	g = g + 8
	R = R + -8
	goto a4
aL:
	D = aK - P
	switch cr {
	default:
		aR = n
	case 1:
		goto a6
	case 2:
		cw = n
		aQ = D
		goto C
	case 3:
		goto a7
	case 4:
		cu = n
		aO = D
		goto D
	case 5:
		goto a8
	case 6:
		cs = n
		aM = D
		goto E
	case 7:
		goto a9
	}
ba:
	cz = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	eV = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	cA = cz + (eV|aR)<<2
bb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	if cB != -1 {
		goto bc
	}
	E = 0
bd:
	goto aW
F:
	eU = int32(*(*int8)(unsafe.Add(a, uint32(cy))))
	aR = cx*33 + eU
	goto ba
C:
	eT = int32(*(*int8)(unsafe.Add(a, uint32(aQ))))
	cx = cw*33 + eT
	cy = aQ + 1
	goto F
G:
	eS = int32(*(*int8)(unsafe.Add(a, uint32(aP))))
	cw = cv*33 + eS
	aQ = aP + 1
	goto C
D:
	eR = int32(*(*int8)(unsafe.Add(a, uint32(aO))))
	cv = cu*33 + eR
	aP = aO + 1
	goto G
H:
	eQ = int32(*(*int8)(unsafe.Add(a, uint32(aN))))
	cu = ct*33 + eQ
	aO = aN + 1
	goto D
E:
	eP = int32(*(*int8)(unsafe.Add(a, uint32(aM))))
	ct = cs*33 + eP
	aN = aM + 1
	goto H
a9:
	eO = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[54]))))
	cs = n*33 + eO
	aM = aK - P + 1
	goto E
a6:
	cx = n
	cy = D
	goto F
a7:
	cv = n
	aP = D
	goto G
a8:
	ct = n
	aN = D
	goto H
bc:
	ad = cz + cB
	eW = *(*int32)(unsafe.Add(a, uint32(ad)+16))
	if eW != aR|-2147483648 {
		goto i
	}
	aS = *(*int32)(unsafe.Add(a, uint32(ad)+20))
	if aS == 0 {
		goto i
	}
	eX = *(*int32)(unsafe.Add(a, uint32(aS)+12))
	if eX != aL {
		goto i
	}
	m.StepsLeft = b - 1
	eY = Fn7207(m, aS+16, aK, aL)
	a = m.M
	b = m.StepsLeft
	if eY == 0 {
		E = ad
		goto bd
	}
i:
	cA = ad + 12
	goto bb
B:
	if cQ&255 != 1 {
		goto c
	}
	goto a3
a1:
	e8 = int32(*(*uint8)(unsafe.Add(a, uint32(E)+8)))
	cQ = e8
	goto B
f:
	cK = ag
	goto a0
aY:
	cI = ae
be:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	af = *(*int32)(unsafe.Add(a, uint32(cI)+8))
	cJ = base.B2i32(af == Q)
	if af == Q {
		ag = cJ
		goto f
	}
	if af != 0 {
		cI = af
		goto be
	}
	ag = cJ
	goto f
aZ:
	cF = cE + 1
	aT = 0
bf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aU = cF + -1
	cG = 0
	cH = base.B2i32(aU != cG)
	if aU == cG {
		ag = cH
		goto f
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(ae)+284))
	e2 = *(*int32)(unsafe.Add(a, uint32(e1+aT)))
	if e2 != Q {
		cF = aU
		aT = aT + 4
		goto bf
	}
	ag = cH
	goto f
bg:
	if ai == 0 {
		goto c
	}
	fs = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+8)))
	if fs != 8 {
		c = 0
		goto a
	}
	aj = 0
	a4 = *(*int32)(unsafe.Add(a, uint32(ai)))
	ft = *(*int32)(unsafe.Add(a, uint32(a4)+16))
	fu = *(*int32)(unsafe.Add(a, _consts[70]))
	if ft != fu {
		c = aj
		goto a
	}
	fv = int32(*(*uint8)(unsafe.Add(a, uint32(a4+-8))))
	if fv != 1 {
		c = aj
		goto a
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if c3 == 0 {
		goto bh
	}
	m.StepsLeft = b - 1
	Fn648(m, c3)
	a = m.M
	b = m.StepsLeft
	fw = m.ExcPending
	if fw != 0 {
		goto b
	}
bh:
	fx = *(*int32)(unsafe.Add(a, uint32(a4+-16)))
	m.StepsLeft = b - 1
	fy = Fn649(m, fx)
	a = m.M
	b = m.StepsLeft
	fz = m.ExcPending
	if fz != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = fy
	a5 = 8424945
	a6 = 11
	c4 = 0
	p = 5381
	h = c4
	S = c4
bi:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c5 = a6 + S
	if uint32(c5) < 8 {
		goto bj
	}
	w = 33
	fA = int32(*(*int8)(unsafe.Add(a, uint32(h)+uint32(_consts[71]))))
	fB = int32(*(*int8)(unsafe.Add(a, uint32(h)+uint32(_consts[72]))))
	fC = int32(*(*int8)(unsafe.Add(a, uint32(h)+uint32(_consts[73]))))
	fD = int32(*(*int8)(unsafe.Add(a, uint32(h)+uint32(_consts[74]))))
	fE = int32(*(*int8)(unsafe.Add(a, uint32(h)+uint32(_consts[75]))))
	fF = int32(*(*int8)(unsafe.Add(a, uint32(h)+uint32(_consts[76]))))
	fG = int32(*(*int8)(unsafe.Add(a, uint32(h)+uint32(_consts[77]))))
	fH = int32(*(*int8)(unsafe.Add(a, uint32(h)+uint32(_consts[78]))))
	p = (((((((p*w+fA)*w+fB)*w+fC)*w+fD)*w+fE)*w+fF)*w+fG)*w + fH
	h = h + 8
	S = S + -8
	goto bi
a5:
	F = aV - R
	switch cS {
	default:
		a2 = o
	case 1:
		goto bk
	case 2:
		cX = o
		a1 = F
		goto I
	case 3:
		goto bl
	case 4:
		cV = o
		aZ = F
		goto J
	case 5:
		goto bm
	case 6:
		cT = o
		aX = F
		goto K
	case 7:
		goto bn
	}
bo:
	c0 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	fo = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	c1 = c0 + (fo|a2)<<2
bp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	if c2 != -1 {
		goto bq
	}
	ai = 0
br:
	goto bg
L:
	fn = int32(*(*int8)(unsafe.Add(a, uint32(cZ))))
	a2 = cY*33 + fn
	goto bo
I:
	fm = int32(*(*int8)(unsafe.Add(a, uint32(a1))))
	cY = cX*33 + fm
	cZ = a1 + 1
	goto L
M:
	fl = int32(*(*int8)(unsafe.Add(a, uint32(a0))))
	cX = cW*33 + fl
	a1 = a0 + 1
	goto I
J:
	fk = int32(*(*int8)(unsafe.Add(a, uint32(aZ))))
	cW = cV*33 + fk
	a0 = aZ + 1
	goto M
N:
	fj = int32(*(*int8)(unsafe.Add(a, uint32(aY))))
	cV = cU*33 + fj
	aZ = aY + 1
	goto J
K:
	fi = int32(*(*int8)(unsafe.Add(a, uint32(aX))))
	cU = cT*33 + fi
	aY = aX + 1
	goto N
bn:
	fh = int32(*(*int8)(unsafe.Add(a, uint32(g)+uint32(_consts[62]))))
	cT = o*33 + fh
	aX = aV - R + 1
	goto K
bk:
	cY = o
	cZ = F
	goto L
bl:
	cW = o
	a0 = F
	goto M
bm:
	cU = o
	aY = F
	goto N
bq:
	ah = c0 + c2
	fp = *(*int32)(unsafe.Add(a, uint32(ah)+16))
	if fp != a2|-2147483648 {
		goto j
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(ah)+20))
	if a3 == 0 {
		goto j
	}
	fq = *(*int32)(unsafe.Add(a, uint32(a3)+12))
	if fq != aW {
		goto j
	}
	m.StepsLeft = b - 1
	fr = Fn7207(m, a3+16, aV, aW)
	a = m.M
	b = m.StepsLeft
	if fr == 0 {
		ai = ah
		goto br
	}
j:
	c1 = ah + 12
	goto bp
bs:
	if al == 0 {
		c = aj
		goto a
	}
	fT = int32(*(*uint8)(unsafe.Add(a, uint32(al)+8)))
	if fT != 4 {
		c = aj
		goto a
	}
	H = 0
	dg = *(*int32)(unsafe.Add(a, uint32(al)))
	if dg < H {
		c = H
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = dg
	be = 8481320
	bf = 18
	dh = 0
	q = 5381
	i = dh
	T = dh
bt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	di = bf + T
	if uint32(di) < 8 {
		goto bu
	}
	x = 33
	fU = int32(*(*int8)(unsafe.Add(a, uint32(i)+uint32(_consts[79]))))
	fV = int32(*(*int8)(unsafe.Add(a, uint32(i)+uint32(_consts[80]))))
	fW = int32(*(*int8)(unsafe.Add(a, uint32(i)+uint32(_consts[81]))))
	fX = int32(*(*int8)(unsafe.Add(a, uint32(i)+uint32(_consts[82]))))
	fY = int32(*(*int8)(unsafe.Add(a, uint32(i)+uint32(_consts[83]))))
	fZ = int32(*(*int8)(unsafe.Add(a, uint32(i)+uint32(_consts[84]))))
	f0 = int32(*(*int8)(unsafe.Add(a, uint32(i)+uint32(_consts[85]))))
	f1 = int32(*(*int8)(unsafe.Add(a, uint32(i)+uint32(_consts[86]))))
	q = (((((((q*x+fU)*x+fV)*x+fW)*x+fX)*x+fY)*x+fZ)*x+f0)*x + f1
	i = i + 8
	T = T + -8
	goto bt
bj:
	G = a5 - S
	switch c5 {
	default:
		bc = p
	case 1:
		goto bv
	case 2:
		da = p
		bb = G
		goto O
	case 3:
		goto bw
	case 4:
		c8 = p
		a9 = G
		goto P
	case 5:
		goto bx
	case 6:
		c6 = p
		a7 = G
		goto Q
	case 7:
		goto by
	}
bz:
	dd = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	fP = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	de = dd + (fP|bc)<<2
bA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	if df != -1 {
		goto bB
	}
	al = 0
bC:
	goto bs
R:
	fO = int32(*(*int8)(unsafe.Add(a, uint32(dc))))
	bc = db*33 + fO
	goto bz
O:
	fN = int32(*(*int8)(unsafe.Add(a, uint32(bb))))
	db = da*33 + fN
	dc = bb + 1
	goto R
S:
	fM = int32(*(*int8)(unsafe.Add(a, uint32(ba))))
	da = c9*33 + fM
	bb = ba + 1
	goto O
P:
	fL = int32(*(*int8)(unsafe.Add(a, uint32(a9))))
	c9 = c8*33 + fL
	ba = a9 + 1
	goto S
T:
	fK = int32(*(*int8)(unsafe.Add(a, uint32(a8))))
	c8 = c7*33 + fK
	a9 = a8 + 1
	goto P
Q:
	fJ = int32(*(*int8)(unsafe.Add(a, uint32(a7))))
	c7 = c6*33 + fJ
	a8 = a7 + 1
	goto T
by:
	fI = int32(*(*int8)(unsafe.Add(a, uint32(h)+uint32(_consts[71]))))
	c6 = p*33 + fI
	a7 = a5 - S + 1
	goto Q
bv:
	db = p
	dc = G
	goto R
bw:
	c9 = p
	ba = G
	goto S
bx:
	c7 = p
	a8 = G
	goto T
bB:
	ak = dd + df
	fQ = *(*int32)(unsafe.Add(a, uint32(ak)+16))
	if fQ != bc|-2147483648 {
		goto k
	}
	bd = *(*int32)(unsafe.Add(a, uint32(ak)+20))
	if bd == 0 {
		goto k
	}
	fR = *(*int32)(unsafe.Add(a, uint32(bd)+12))
	if fR != a6 {
		goto k
	}
	m.StepsLeft = b - 1
	fS = Fn7207(m, bd+16, a5, a6)
	a = m.M
	b = m.StepsLeft
	if fS == 0 {
		al = ak
		goto bC
	}
k:
	de = ak + 12
	goto bA
bD:
	if bn == 0 {
		c = H
		goto a
	}
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(bn)+8)))
	if dt&254 != 2 {
		c = H
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(l0)+25)) = uint8(base.B2i32(dt == 3))
	bo = 8481339
	bp = 16
	du = 0
	r = 5381
	j = du
	U = du
bE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dv = bp + U
	if uint32(dv) < 8 {
		goto bF
	}
	y = 33
	gd = int32(*(*int8)(unsafe.Add(a, uint32(j)+uint32(_consts[87]))))
	ge = int32(*(*int8)(unsafe.Add(a, uint32(j)+uint32(_consts[88]))))
	gf = int32(*(*int8)(unsafe.Add(a, uint32(j)+uint32(_consts[89]))))
	gg = int32(*(*int8)(unsafe.Add(a, uint32(j)+uint32(_consts[90]))))
	gh = int32(*(*int8)(unsafe.Add(a, uint32(j)+uint32(_consts[91]))))
	gi = int32(*(*int8)(unsafe.Add(a, uint32(j)+uint32(_consts[92]))))
	gj = int32(*(*int8)(unsafe.Add(a, uint32(j)+uint32(_consts[93]))))
	gk = int32(*(*int8)(unsafe.Add(a, uint32(j)+uint32(_consts[94]))))
	r = (((((((r*y+gd)*y+ge)*y+gf)*y+gg)*y+gh)*y+gi)*y+gj)*y + gk
	j = j + 8
	U = U + -8
	goto bE
bu:
	I = be - T
	switch di {
	default:
		bl = q
	case 1:
		goto bG
	case 2:
		dn = q
		bk = I
		goto U
	case 3:
		goto bH
	case 4:
		dl = q
		bi = I
		goto V
	case 5:
		goto bI
	case 6:
		dj = q
		bg = I
		goto W
	case 7:
		goto bJ
	}
bK:
	dq = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	f9 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	dr = dq + (f9|bl)<<2
bL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	if ds != -1 {
		goto bM
	}
	bn = 0
bN:
	goto bD
X:
	f8 = int32(*(*int8)(unsafe.Add(a, uint32(dp))))
	bl = do*33 + f8
	goto bK
U:
	f7 = int32(*(*int8)(unsafe.Add(a, uint32(bk))))
	do = dn*33 + f7
	dp = bk + 1
	goto X
Y:
	f6 = int32(*(*int8)(unsafe.Add(a, uint32(bj))))
	dn = dm*33 + f6
	bk = bj + 1
	goto U
V:
	f5 = int32(*(*int8)(unsafe.Add(a, uint32(bi))))
	dm = dl*33 + f5
	bj = bi + 1
	goto Y
Z:
	f4 = int32(*(*int8)(unsafe.Add(a, uint32(bh))))
	dl = dk*33 + f4
	bi = bh + 1
	goto V
W:
	f3 = int32(*(*int8)(unsafe.Add(a, uint32(bg))))
	dk = dj*33 + f3
	bh = bg + 1
	goto Z
bJ:
	f2 = int32(*(*int8)(unsafe.Add(a, uint32(i)+uint32(_consts[79]))))
	dj = q*33 + f2
	bg = be - T + 1
	goto W
bG:
	do = q
	dp = I
	goto X
bH:
	dm = q
	bj = I
	goto Y
bI:
	dk = q
	bh = I
	goto Z
bM:
	am = dq + ds
	ga = *(*int32)(unsafe.Add(a, uint32(am)+16))
	if ga != bl|-2147483648 {
		goto l
	}
	bm = *(*int32)(unsafe.Add(a, uint32(am)+20))
	if bm == 0 {
		goto l
	}
	gb = *(*int32)(unsafe.Add(a, uint32(bm)+12))
	if gb != bf {
		goto l
	}
	m.StepsLeft = b - 1
	gc = Fn7207(m, bm+16, be, bf)
	a = m.M
	b = m.StepsLeft
	if gc == 0 {
		bn = am
		goto bN
	}
l:
	dr = am + 12
	goto bL
bO:
	if bx == 0 {
		c = H
		goto a
	}
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(bx)+8)))
	if dG&254 != 2 {
		c = H
		goto a
	}
	dH = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+24)) = uint8(dH)
	*(*uint8)(unsafe.Add(a, uint32(l0)+26)) = uint8(base.B2i32(dG == 3))
	c = dH
	goto a
bF:
	J = bo - U
	switch dv {
	default:
		bv = r
	case 1:
		goto bP
	case 2:
		dA = r
		bu = J
		goto aa
	case 3:
		goto bQ
	case 4:
		dy = r
		bs = J
		goto ab
	case 5:
		goto bR
	case 6:
		dw = r
		bq = J
		goto ac
	case 7:
		goto bS
	}
bT:
	dD = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	gt = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	dE = dD + (gt|bv)<<2
bU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	if dF != -1 {
		goto bV
	}
	bx = 0
bW:
	goto bO
ad:
	gs = int32(*(*int8)(unsafe.Add(a, uint32(dC))))
	bv = dB*33 + gs
	goto bT
aa:
	gr = int32(*(*int8)(unsafe.Add(a, uint32(bu))))
	dB = dA*33 + gr
	dC = bu + 1
	goto ad
ae:
	gq = int32(*(*int8)(unsafe.Add(a, uint32(bt))))
	dA = dz*33 + gq
	bu = bt + 1
	goto aa
ab:
	gp = int32(*(*int8)(unsafe.Add(a, uint32(bs))))
	dz = dy*33 + gp
	bt = bs + 1
	goto ae
af:
	gn = int32(*(*int8)(unsafe.Add(a, uint32(br))))
	dy = dx*33 + gn
	bs = br + 1
	goto ab
ac:
	gm = int32(*(*int8)(unsafe.Add(a, uint32(bq))))
	dx = dw*33 + gm
	br = bq + 1
	goto af
bS:
	gl = int32(*(*int8)(unsafe.Add(a, uint32(j)+uint32(_consts[87]))))
	dw = r*33 + gl
	bq = bo - U + 1
	goto ac
bP:
	dB = r
	dC = J
	goto ad
bQ:
	dz = r
	bt = J
	goto ae
bR:
	dx = r
	br = J
	goto af
bV:
	an = dD + dF
	gu = *(*int32)(unsafe.Add(a, uint32(an)+16))
	if gu != bv|-2147483648 {
		goto m
	}
	bw = *(*int32)(unsafe.Add(a, uint32(an)+20))
	if bw == 0 {
		goto m
	}
	gv = *(*int32)(unsafe.Add(a, uint32(bw)+12))
	if gv != bp {
		goto m
	}
	m.StepsLeft = b - 1
	gw = Fn7207(m, bw+16, bo, bp)
	a = m.M
	b = m.StepsLeft
	if gw == 0 {
		bx = an
		goto bW
	}
m:
	dE = an + 12
	goto bU
}
func Fn1645(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var nq, c, hh, hi, nr, dy, hj, hk, a9, hl, hm, dz, aM, dA, ba, hn int32
	var ho, hp, hq, bk, bl, hr, hs, ns, ht, nt, hu, hv, hw, hx, dB, H int32
	var hy, nu, nv, I, dC, nw, nx, dD, dE, hz, ny, hA, hB, hC, dF, dG int32
	var nz, dH, hD, bm, hE, nA, bn, nB, bo, nC, hF, bp, nD, dI, aN, hG int32
	var hH, hI, hJ, dJ, hK, hL, hM, dK, hN, hO, nE, bb, e, hP, dL, nF int32
	var nG, nH, dM, hQ, dN, dO, g, dP, dQ, dR, hR, f, hS, hT, bq, br int32
	var nI, dS, i, dT, dU, q, bs, dV, hU, ao, hV, aO, J, hW, bt, dW int32
	var dX, hX, hY, dY, hZ, bu, dZ, h0, d0, bv, d1, r, bw, d2, h1, ap int32
	var h2, aP, K, h3, bx, d3, d4, h4, h5, d5, h6, by, d6, h7, d7, bz int32
	var d8, s, bA, d9, h8, aq, h9, aQ, L, ia, bB, ea, eb, ib, ic, ec int32
	var id, bC, ed, ie, ee, bD, ef, t, bE, eg, ig, ar, ih, aR, N, ii int32
	var bF, eh, ei, ij, ik, ej, il, bG, ek, im, el, bH, em, u, bI, en int32
	var in, as, io, aS, O, ip, bJ, eo, ep, iq, ir, eq, is, bK, er, it int32
	var es, bL, et, at, aT, aU, d, eu, bM, iu, iv, iw, bc, au, bN, v int32
	var bO, ev, ix, av, iy, aV, P, iz, bP, ew, ex, iA, iB, ey, iC, bQ int32
	var ez, iD, eA, bR, eB, w, bS, eC, iE, aw, iF, aW, Q, iG, bT, eD int32
	var eE, iH, iI, eF, iJ, bU, eG, iK, eH, bV, eI, bW, bX, x, bY, eJ int32
	var iL, ax, iM, aX, R, iN, bZ, eK, eL, iO, iP, eM, iQ, b0, eN, iR int32
	var eO, b1, eP, y, b2, eQ, iS, ay, iT, aY, S, iU, b3, eR, eS, iV int32
	var iW, eT, iX, b4, eU, iY, eV, b5, eW, az, eX, b6, iZ, i0, i1, bd int32
	var eY, z, b7, eZ, i2, aA, i3, aZ, T, i4, b8, e0, e1, i5, i6, e2 int32
	var i7, b9, e3, i8, e4, ca, e5, aB, a0, e6, cb, i9, ja, jb, be, nJ int32
	var nK, e7, jc, h, cc, bf, jd, e8, nL, A, cd, e9, je, aC, jf, a1 int32
	var U, jg, ce, fa, fb, jh, ji, fc, jj, cf, fd, jk, fe, cg, ff, aD int32
	var fg, ch, jl, jm, jn, bg, a2, V, nM, nN, jo, B, ci, fh, jp, aE int32
	var jq, a3, W, jr, cj, fi, fj, js, jt, fk, ju, ck, fl, jv, fm, cl int32
	var fn, cm, C, cn, fo, jw, aF, jx, a4, X, jy, co, fp, fq, jz, jA int32
	var fr, jB, cp, fs, jC, ft, cq, fu, D, cr, fv, jD, aG, jE, a5, Y int32
	var jF, cs, fw, fx, jG, jH, fy, jI, ct, fz, jJ, fA, cu, fB, E, cv int32
	var fC, jK, aH, jL, a6, Z, jM, cw, fD, fE, jN, jO, fF, jP, cx, fG int32
	var jQ, fH, cy, fI, cz, F, cA, fJ, jR, aI, jS, a7, aa, jT, cB, fK int32
	var fL, jU, jV, fM, jW, cC, fN, jX, fO, cD, fP, G, cE, fQ, jY, aJ int32
	var jZ, a8, ab, j0, cF, fR, fS, j1, j2, fT, j3, cG, fU, j4, fV, cH int32
	var fW, aK, fX, cI, j5, j6, j7, bh, cJ, j8, j9, cK, ka, nO, kb, fY int32
	var kc, kd, ke, nP, cL, kf, kg, fZ, bi, kh, nQ, ki, f0, f1, nR, kj int32
	var kk, nS, nT, nU, cM, cN, f2, f3, kl, nV, nW, nX, nY, cO, f4, cP int32
	var km, nZ, n0, n1, n2, cQ, f5, cR, kn, n3, n4, n5, n6, cS, cT, f6 int32
	var f7, ko, n7, n8, n9, oa, cU, f8, cV, kp, ob, oc, od, oe, cW, f9 int32
	var cX, kq, of, og, oh, oi, cY, cZ, ga, gb, kr, oj, ok, ol, om, c0 int32
	var gc, c1, ks, on, oo, op, oq, c2, gd, c3, kt, or, os, ot, ou, c4 int32
	var c5, ge, gf, ku, ov, ow, ox, oy, c6, gg, c7, kv, oz, oA, oB, oC int32
	var c8, gh, c9, kw, oD, oE, oF, oG, da, db, gi, gj, kx, oH, oI, oJ int32
	var oK, dc, gk, dd, ky, oL, oM, oN, oO, de, gl, df, kz, oP, oQ, oR int32
	var oS, dg, dh, gm, gn, kA, oT, oU, oV, oW, di, gp, dj, kB, oX, oY int32
	var oZ, o0, dk, gq, dl, kC, o1, o2, o3, o4, dm, dn, gr, gs, kD, o5 int32
	var o6, o7, o8, do, gt, dp, kE, o9, pa, pb, pc, dq, gu, dr, kF, pd int32
	var pe, ds, gv, dt, kG, pf, kH, pg, gw, aL, gx, du, kI, kJ, kK, bj int32
	var ph, pi, pj, gy int32
	var dv, dw, gz, gA, pk, kL, gB, gC, pl, kM, dx, gD, gE, pm, kN, gF int64
	var gG, pn, kO, gH, gI, po, kP, kQ, gJ, j, kR, kS, ac, kT, kU, kV int64
	var kW, kX, kY, kZ, k0, k1, k2, k3, k4, k5, k6, ad, k7, k8, k9, la int64
	var lb, lc, ld, gK, gL, pp, le, gM, gN, pq, lf, gO, gP, pr, lg, gQ int64
	var gR, ps, lh, li, gS, k, lj, lk, ae, ll, lm, ln, lo, lp, lq, lr int64
	var ls, lt, lu, lv, lw, lx, ly, af, lz, lA, lB, lC, lD, lE, lF, gT int64
	var gU, gV, pt, lG, lH, gW, l, lI, lJ, ag, lK, lL, lM, lN, lO, lP int64
	var lQ, lR, lS, lT, lU, lV, lW, lX, ah, lY, lZ, l4, l5, l6, l7, l8 int64
	var gX, gY, gZ, pu, l9, ma, g0, n, mb, mc, ai, md, me, mf, mg, mh int64
	var mi, mj, mk, ml, mm, mn, mo, mp, mq, aj, mr, ms, mt, mu, mv, mw int64
	var mx, g1, g2, g3, pv, my, g4, g5, pw, mz, g6, g7, px, mA, g8, g9 int64
	var py, mB, ha, hb, pz, mC, hc, hd, pA, mD, mE, he, o, mF, mG, ak int64
	var mH, mI, mJ, mK, mL, mM, mN, mO, mP, mQ, mR, mS, mT, mU, al, mV int64
	var mW, mX, mY, mZ, m0, m1, hf, m2, hg, p, m3, m4, am, m5, m6, m7 int64
	var m8, m9, na, nb, nc, nd, ne, nf, ng, nh, ni, an, nj, nk, nl, nm int64
	var nn, no, np int64
	_ = nu
	nq = m.G0
	c = nq - 832
	m.G0 = c
	hh = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if hh == 36 {
		goto aY
	}
	dy = 36 - hh
g:
	hj = 0
	if dy != 0 {
		goto aZ
	}
	hk = 3
a0:
	a9 = l1 + hk
	hl = 9199700
	hm = int32(*(*uint8)(unsafe.Add(a, uint32(a9))))
	if hm != 0 {
		goto a1
	}
	hr = hl
	hs = 0
a2:
	ns = int32(*(*uint8)(unsafe.Add(a, uint32(hr))))
	if hs-ns == 0 {
		goto a3
	}
	dB = 5000
	H = a9
	hy = 0
a4:
	nu = 8564967
	nv = m.G0
	I = nv - 32
	m.G0 = I
	dC = int32(*(*uint8)(unsafe.Add(a, _consts[95])))
	if dC == 0 {
		goto a5
	}
	nw = int32(*(*uint8)(unsafe.Add(a, _consts[96])))
	if nw != 0 {
		goto a6
	}
a5:
	m.StepsLeft = b - 1
	nx = Fn7212(m, H, base.I32_extend8_s(dC))
	a = m.M
	b = m.StepsLeft
	bm = nx
d:
	m.G0 = I + 32
	hE = bm - H
	if l0&3 == 0 {
		aN = l0
		goto b
	}
	nA = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if nA != 0 {
		goto a7
	}
	e = l0 - l0
a8:
	if l0&7 != 0 {
		goto a9
	}
	hP = 0
	g = l0
	dP = c
	dQ = hj
	dR = hP
	hR = hP
ba:
	if uint32(hE) < 16 {
		goto bb
	}
	f = 16
bc:
	hS = H & 7
	if hS != 0 {
		goto bd
	}
	hT = 0
	dS = dP
	i = H
	dT = hT
	dU = hT
be:
	dw = 0
	*(*int64)(unsafe.Add(a, uint32(c)+424)) = dw
	*(*int64)(unsafe.Add(a, uint32(c)+416)) = 6620516959819538809
	*(*int64)(unsafe.Add(a, uint32(c)+408)) = 2270897969802886507
	*(*int64)(unsafe.Add(a, uint32(c)+400)) = -7276294671716946913
	*(*int64)(unsafe.Add(a, uint32(c)+392)) = 5840696475078001361
	*(*int64)(unsafe.Add(a, uint32(c)+384)) = -6534734903238641935
	*(*int64)(unsafe.Add(a, uint32(c)+376)) = 4354685564936845355
	*(*int64)(unsafe.Add(a, uint32(c)+368)) = -4942790177534073029
	*(*int64)(unsafe.Add(a, uint32(c)+360)) = 7640891576956012808
	*(*int64)(unsafe.Add(a, uint32(c)+432)) = dw
	*(*int64)(unsafe.Add(a, uint32(c)+440)) = dw
	q = c + 360
	gz = *(*int64)(unsafe.Add(a, uint32(q)+80))
	if gz == dw {
		aO = g
		J = e
		goto bf
	}
	bs = c + 448
	dV = base.I32_wrap_i64(gz)
	hU = 256 - dV
	if uint32(hU) < uint32(e) {
		goto bg
	}
	ao = e
bh:
	if ao == 0 {
		goto bi
	}
	base.MemoryCopy(m, bs+dV, g, ao)
bi:
	gA = gz + base.I64_extend_i32_u(ao)
	*(*int64)(unsafe.Add(a, uint32(q)+80)) = gA
	if uint64(gA) < 129 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn1648(m, bs, base.I32_wrap_i64(gA)&-128, q)
	a = m.M
	b = m.StepsLeft
	pk = *(*int64)(unsafe.Add(a, uint32(q)+80))
	kL = pk & 127
	*(*int64)(unsafe.Add(a, uint32(q)+80)) = kL
	hV = base.I32_wrap_i64(kL)
	if hV == 0 {
		goto h
	}
	base.MemoryCopy(m, bs, bs+(ao+dV)&-128, hV)
h:
	aO = g + ao
	J = e - ao
bf:
	if uint32(J) < 128 {
		hY = aO
		dY = J
		goto i
	}
	if aO&7 == 0 {
		goto bj
	}
	hW = c + 448
	bt = aO
	dW = J
bk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(dW) < 129 {
		goto bl
	}
	dX = 128
	base.MemoryCopy(m, hW, bt, dX)
	m.StepsLeft = b - 1
	Fn1648(m, hW, dX, q)
	a = m.M
	b = m.StepsLeft
	bt = bt + dX
	dW = dW + -128
	goto bk
aY:
	hi = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if hi != 54 {
		dy = 54 - hi
		goto g
	}
	nr = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	dy = 36 - nr
	goto g
e:
	m.G0 = c + 832
	m.StepsLeft = b
	return gy
bm:
	gy = 0
	goto e
a3:
	m.StepsLeft = b - 1
	ht = Fn7203(m, a9+7, c+360, 10)
	a = m.M
	b = m.StepsLeft
	nt = m.ExcPending
	if nt != 0 {
		goto a
	}
	hu = *(*int32)(unsafe.Add(a, uint32(c)+360))
	hv = int32(*(*uint8)(unsafe.Add(a, uint32(hu))))
	if hv != 36 {
		hw = 5000
		hx = a9
		goto bn
	}
	if uint32(ht+-1000000000) < 3294968296 {
		goto bm
	}
	hw = ht
	hx = hu + 1
bn:
	dB = hw
	H = hx
	hy = base.B2i32(hv == 36)
	goto a4
aZ:
	hk = hj
	goto a0
a1:
	dz = a9 + 1
	aM = hl
	dA = 6
	ba = hm
bo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hn = int32(*(*uint8)(unsafe.Add(a, uint32(aM))))
	if ba&255 != hn {
		bk = aM
		bl = ba
		goto f
	}
	if hn == 0 {
		bk = aM
		bl = ba
		goto f
	}
	if dA == 0 {
		bk = aM
		bl = ba
		goto f
	}
	ho = 1
	hp = aM + ho
	hq = int32(*(*uint8)(unsafe.Add(a, uint32(dz))))
	if hq != 0 {
		dz = dz + ho
		aM = hp
		dA = dA + -1
		ba = hq
		goto bo
	}
	bk = hp
	bl = 0
f:
	hr = bk
	hs = bl & 255
	goto a2
a:
	m.StepsLeft = b
	return 0
a6:
	dv = 0
	*(*int64)(unsafe.Add(a, uint32(I)+24)) = dv
	*(*int64)(unsafe.Add(a, uint32(I)+16)) = dv
	*(*int64)(unsafe.Add(a, uint32(I)+8)) = dv
	*(*int64)(unsafe.Add(a, uint32(I))) = dv
	dD = 8564968
	dE = dC
bp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hz = I + int32(uint32(dE)>>3)&28
	ny = *(*int32)(unsafe.Add(a, uint32(hz)))
	hA = 1
	*(*int32)(unsafe.Add(a, uint32(hz))) = int32(int64(ny) | int64(hA<<(uint(dE)%32)))
	hB = int32(*(*uint8)(unsafe.Add(a, uint32(dD))))
	if hB != 0 {
		dD = dD + hA
		dE = hB
		goto bp
	}
	hC = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if hC == 0 {
		bm = H
		goto d
	}
	dF = H
	dG = hC
bq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nz = *(*int32)(unsafe.Add(a, uint32(I+int32(uint32(dG)>>3)&28)))
	if int32(uint32(nz)>>(uint(dG)%32))&1 != 0 {
		bm = dF
		goto d
	}
	dH = dF + 1
	hD = int32(*(*uint8)(unsafe.Add(a, uint32(dH))))
	if hD != 0 {
		dF = dH
		dG = hD
		goto bq
	}
	bm = dH
	goto d
c:
	e = bb - l0
	goto a8
b:
	hG = aN + -5
	hH = aN + -4
br:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hI = 4
	hJ = hG + hI
	dJ = hH + hI
	hK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	hL = -2139062144
	if (16843008-hK|hK)&hL == hL {
		hG = hJ
		hH = dJ
		goto br
	}
	hM = hJ
	dK = dJ
bs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hN = 1
	hO = hM + hN
	nE = int32(*(*uint8)(unsafe.Add(a, uint32(dK))))
	if nE != 0 {
		hM = hO
		dK = dK + hN
		goto bs
	}
	bb = hO
	goto c
a7:
	bn = l0 + 1
	if bn&3 == 0 {
		aN = bn
		goto b
	}
	nB = int32(*(*uint8)(unsafe.Add(a, uint32(bn))))
	if nB == 0 {
		bb = bn
		goto c
	}
	bo = l0 + 2
	if bo&3 == 0 {
		aN = bo
		goto b
	}
	nC = int32(*(*uint8)(unsafe.Add(a, uint32(bo))))
	if nC == 0 {
		bb = bo
		goto c
	}
	hF = 3
	bp = l0 + hF
	if bp&hF == 0 {
		aN = bp
		goto b
	}
	nD = int32(*(*uint8)(unsafe.Add(a, uint32(bp))))
	if nD == 0 {
		bb = bp
		goto c
	}
	dI = l0 + 4
	if dI&3 != 0 {
		bb = dI
		goto c
	}
	aN = dI
	goto b
a9:
	dL = e + 8
	nF = base.B2i32(uint32(dL) < 32769)
	if uint32(dL) < 32769 {
		goto bt
	}
	m.StepsLeft = b - 1
	nG = Fn5415(m, dL)
	a = m.M
	b = m.StepsLeft
	nH = m.ExcPending
	if nH != 0 {
		goto a
	}
	hQ = c
	dN = nG
bu:
	dO = dN&-8 + 8
	if e == 0 {
		goto bv
	}
	base.MemoryCopy(m, dO, l0, e)
bv:
	g = dO
	dP = hQ
	dQ = dO
	dR = dN
	hR = nF
	goto ba
bt:
	dM = c - (e+23)&-16
	m.G0 = dM
	hQ = dM
	dN = dM
	goto bu
bb:
	f = hE
	goto bc
bd:
	bq = dP - (f+24)&-16
	br = bq + 8
	m.G0 = bq
	if f == 0 {
		goto bw
	}
	base.MemoryCopy(m, br, H, f)
bw:
	nI = 0
	*(*uint8)(unsafe.Add(a, uint32(br+f))) = uint8(nI)
	dS = bq
	i = br
	dT = br
	dU = bq
	goto be
bx:
	r = c + 360
	gB = *(*int64)(unsafe.Add(a, uint32(r)+80))
	if gB == 0 {
		aP = i
		K = f
		goto by
	}
	bw = c + 448
	d2 = base.I32_wrap_i64(gB)
	h1 = 256 - d2
	if uint32(h1) < uint32(f) {
		goto bz
	}
	ap = f
bA:
	if ap == 0 {
		goto bB
	}
	base.MemoryCopy(m, bw+d2, i, ap)
bB:
	gC = gB + base.I64_extend_i32_u(ap)
	*(*int64)(unsafe.Add(a, uint32(r)+80)) = gC
	if uint64(gC) < 129 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn1648(m, bw, base.I32_wrap_i64(gC)&-128, r)
	a = m.M
	b = m.StepsLeft
	pl = *(*int64)(unsafe.Add(a, uint32(r)+80))
	kM = pl & 127
	*(*int64)(unsafe.Add(a, uint32(r)+80)) = kM
	h2 = base.I32_wrap_i64(kM)
	if h2 == 0 {
		goto j
	}
	base.MemoryCopy(m, bw, bw+(ap+d2)&-128, h2)
j:
	aP = i + ap
	K = f - ap
by:
	if uint32(K) < 128 {
		h5 = aP
		d5 = K
		goto k
	}
	if aP&7 == 0 {
		goto bC
	}
	h3 = c + 448
	bx = aP
	d3 = K
bD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(d3) < 129 {
		goto bE
	}
	d4 = 128
	base.MemoryCopy(m, h3, bx, d4)
	m.StepsLeft = b - 1
	Fn1648(m, h3, d4, r)
	a = m.M
	b = m.StepsLeft
	bx = bx + d4
	d3 = d3 + -128
	goto bD
bg:
	ao = hU
	goto bh
l:
	goto bx
m:
	dZ = c + 448
	h0 = *(*int32)(unsafe.Add(a, uint32(q)+80))
	if bu == 0 {
		goto bF
	}
	base.MemoryCopy(m, dZ+h0, hZ, bu)
bF:
	d0 = bu + h0
	if uint32(d0) < 128 {
		d1 = d0
		goto n
	}
	m.StepsLeft = b - 1
	Fn1648(m, dZ, 128, q)
	a = m.M
	b = m.StepsLeft
	bv = d0 + -128
	if bv == 0 {
		d1 = bv
		goto n
	}
	base.MemoryCopy(m, dZ, c+576, bv)
	d1 = bv
n:
	*(*int64)(unsafe.Add(a, uint32(q)+80)) = base.I64_extend_i32_u(d1)
	goto l
bl:
	hZ = bt
	bu = J - (J+-1)&-128
	goto m
i:
	if dY != 0 {
		hZ = hY
		bu = dY
		goto m
	}
	goto l
bj:
	hX = J & -128
	m.StepsLeft = b - 1
	Fn1648(m, aO, hX, q)
	a = m.M
	b = m.StepsLeft
	hY = aO + hX
	dY = J & 127
	goto i
bG:
	dx = 0
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = dx
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = 6620516959819538809
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = 2270897969802886507
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = -7276294671716946913
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = 5840696475078001361
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = -6534734903238641935
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = 4354685564936845355
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = -4942790177534073029
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 7640891576956012808
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = dx
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = dx
	s = c + 16
	gD = *(*int64)(unsafe.Add(a, uint32(s)+80))
	if gD == dx {
		aQ = g
		L = e
		goto bH
	}
	bA = c + 104
	d9 = base.I32_wrap_i64(gD)
	h8 = 256 - d9
	if uint32(h8) < uint32(e) {
		goto bI
	}
	aq = e
bJ:
	if aq == 0 {
		goto bK
	}
	base.MemoryCopy(m, bA+d9, g, aq)
bK:
	gE = gD + base.I64_extend_i32_u(aq)
	*(*int64)(unsafe.Add(a, uint32(s)+80)) = gE
	if uint64(gE) < 129 {
		goto o
	}
	m.StepsLeft = b - 1
	Fn1648(m, bA, base.I32_wrap_i64(gE)&-128, s)
	a = m.M
	b = m.StepsLeft
	pm = *(*int64)(unsafe.Add(a, uint32(s)+80))
	kN = pm & 127
	*(*int64)(unsafe.Add(a, uint32(s)+80)) = kN
	h9 = base.I32_wrap_i64(kN)
	if h9 == 0 {
		goto o
	}
	base.MemoryCopy(m, bA, bA+(aq+d9)&-128, h9)
o:
	aQ = g + aq
	L = e - aq
bH:
	if uint32(L) < 128 {
		ic = aQ
		ec = L
		goto p
	}
	if aQ&7 == 0 {
		goto bL
	}
	ia = c + 104
	bB = aQ
	ea = L
bM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(ea) < 129 {
		goto bN
	}
	eb = 128
	base.MemoryCopy(m, ia, bB, eb)
	m.StepsLeft = b - 1
	Fn1648(m, ia, eb, s)
	a = m.M
	b = m.StepsLeft
	bB = bB + eb
	ea = ea + -128
	goto bM
bz:
	ap = h1
	goto bA
q:
	goto bG
r:
	d6 = c + 448
	h7 = *(*int32)(unsafe.Add(a, uint32(r)+80))
	if by == 0 {
		goto bO
	}
	base.MemoryCopy(m, d6+h7, h6, by)
bO:
	d7 = by + h7
	if uint32(d7) < 128 {
		d8 = d7
		goto s
	}
	m.StepsLeft = b - 1
	Fn1648(m, d6, 128, r)
	a = m.M
	b = m.StepsLeft
	bz = d7 + -128
	if bz == 0 {
		d8 = bz
		goto s
	}
	base.MemoryCopy(m, d6, c+576, bz)
	d8 = bz
s:
	*(*int64)(unsafe.Add(a, uint32(r)+80)) = base.I64_extend_i32_u(d8)
	goto q
bE:
	h6 = bx
	by = K - (K+-1)&-128
	goto r
k:
	if d5 != 0 {
		h6 = h5
		by = d5
		goto r
	}
	goto q
bC:
	h4 = K & -128
	m.StepsLeft = b - 1
	Fn1648(m, aP, h4, r)
	a = m.M
	b = m.StepsLeft
	h5 = aP + h4
	d5 = K & 127
	goto k
bP:
	t = c + 16
	gF = *(*int64)(unsafe.Add(a, uint32(t)+80))
	if gF == 0 {
		aR = i
		N = f
		goto bQ
	}
	bE = c + 104
	eg = base.I32_wrap_i64(gF)
	ig = 256 - eg
	if uint32(ig) < uint32(f) {
		goto bR
	}
	ar = f
bS:
	if ar == 0 {
		goto bT
	}
	base.MemoryCopy(m, bE+eg, i, ar)
bT:
	gG = gF + base.I64_extend_i32_u(ar)
	*(*int64)(unsafe.Add(a, uint32(t)+80)) = gG
	if uint64(gG) < 129 {
		goto t
	}
	m.StepsLeft = b - 1
	Fn1648(m, bE, base.I32_wrap_i64(gG)&-128, t)
	a = m.M
	b = m.StepsLeft
	pn = *(*int64)(unsafe.Add(a, uint32(t)+80))
	kO = pn & 127
	*(*int64)(unsafe.Add(a, uint32(t)+80)) = kO
	ih = base.I32_wrap_i64(kO)
	if ih == 0 {
		goto t
	}
	base.MemoryCopy(m, bE, bE+(ar+eg)&-128, ih)
t:
	aR = i + ar
	N = f - ar
bQ:
	if uint32(N) < 128 {
		ik = aR
		ej = N
		goto u
	}
	if aR&7 == 0 {
		goto bU
	}
	ii = c + 104
	bF = aR
	eh = N
bV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(eh) < 129 {
		goto bW
	}
	ei = 128
	base.MemoryCopy(m, ii, bF, ei)
	m.StepsLeft = b - 1
	Fn1648(m, ii, ei, t)
	a = m.M
	b = m.StepsLeft
	bF = bF + ei
	eh = eh + -128
	goto bV
bI:
	aq = h8
	goto bJ
v:
	goto bP
w:
	ed = c + 104
	ie = *(*int32)(unsafe.Add(a, uint32(s)+80))
	if bC == 0 {
		goto bX
	}
	base.MemoryCopy(m, ed+ie, id, bC)
bX:
	ee = bC + ie
	if uint32(ee) < 128 {
		ef = ee
		goto x
	}
	m.StepsLeft = b - 1
	Fn1648(m, ed, 128, s)
	a = m.M
	b = m.StepsLeft
	bD = ee + -128
	if bD == 0 {
		ef = bD
		goto x
	}
	base.MemoryCopy(m, ed, c+232, bD)
	ef = bD
x:
	*(*int64)(unsafe.Add(a, uint32(s)+80)) = base.I64_extend_i32_u(ef)
	goto v
bN:
	id = bB
	bC = L - (L+-1)&-128
	goto w
p:
	if ec != 0 {
		id = ic
		bC = ec
		goto w
	}
	goto v
bL:
	ib = L & -128
	m.StepsLeft = b - 1
	Fn1648(m, aQ, ib, s)
	a = m.M
	b = m.StepsLeft
	ic = aQ + ib
	ec = L & 127
	goto p
bY:
	u = c + 16
	gH = *(*int64)(unsafe.Add(a, uint32(u)+80))
	if gH == 0 {
		aS = g
		O = e
		goto bZ
	}
	bI = c + 104
	en = base.I32_wrap_i64(gH)
	in = 256 - en
	if uint32(in) < uint32(e) {
		goto b0
	}
	as = e
b1:
	if as == 0 {
		goto b2
	}
	base.MemoryCopy(m, bI+en, g, as)
b2:
	gI = gH + base.I64_extend_i32_u(as)
	*(*int64)(unsafe.Add(a, uint32(u)+80)) = gI
	if uint64(gI) < 129 {
		goto y
	}
	m.StepsLeft = b - 1
	Fn1648(m, bI, base.I32_wrap_i64(gI)&-128, u)
	a = m.M
	b = m.StepsLeft
	po = *(*int64)(unsafe.Add(a, uint32(u)+80))
	kP = po & 127
	*(*int64)(unsafe.Add(a, uint32(u)+80)) = kP
	io = base.I32_wrap_i64(kP)
	if io == 0 {
		goto y
	}
	base.MemoryCopy(m, bI, bI+(as+en)&-128, io)
y:
	aS = g + as
	O = e - as
bZ:
	if uint32(O) < 128 {
		ir = aS
		eq = O
		goto z
	}
	if aS&7 == 0 {
		goto b3
	}
	ip = c + 104
	bJ = aS
	eo = O
b4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(eo) < 129 {
		goto b5
	}
	ep = 128
	base.MemoryCopy(m, ip, bJ, ep)
	m.StepsLeft = b - 1
	Fn1648(m, ip, ep, u)
	a = m.M
	b = m.StepsLeft
	bJ = bJ + ep
	eo = eo + -128
	goto b4
bR:
	ar = ig
	goto bS
A:
	goto bY
B:
	ek = c + 104
	im = *(*int32)(unsafe.Add(a, uint32(t)+80))
	if bG == 0 {
		goto b6
	}
	base.MemoryCopy(m, ek+im, il, bG)
b6:
	el = bG + im
	if uint32(el) < 128 {
		em = el
		goto C
	}
	m.StepsLeft = b - 1
	Fn1648(m, ek, 128, t)
	a = m.M
	b = m.StepsLeft
	bH = el + -128
	if bH == 0 {
		em = bH
		goto C
	}
	base.MemoryCopy(m, ek, c+232, bH)
	em = bH
C:
	*(*int64)(unsafe.Add(a, uint32(t)+80)) = base.I64_extend_i32_u(em)
	goto A
bW:
	il = bF
	bG = N - (N+-1)&-128
	goto B
u:
	if ej != 0 {
		il = ik
		bG = ej
		goto B
	}
	goto A
bU:
	ij = N & -128
	m.StepsLeft = b - 1
	Fn1648(m, aR, ij, t)
	a = m.M
	b = m.StepsLeft
	ik = aR + ij
	ej = N & 127
	goto u
b7:
	at = c + 16
	aT = c + 80
	aU = c + 424
	d = c + 768
	kQ = *(*int64)(unsafe.Add(a, uint32(at)+64))
	gJ = *(*int64)(unsafe.Add(a, uint32(at)+80))
	j = kQ + gJ
	*(*int64)(unsafe.Add(a, uint32(at)+64)) = j
	kR = *(*int64)(unsafe.Add(a, uint32(at)+72))
	if uint64(kQ) <= uint64(j) {
		ac = kR
		goto b8
	}
	kS = kR + 1
	*(*int64)(unsafe.Add(a, uint32(at)+72)) = kS
	ac = kS
b8:
	eu = c + 104
	if 111 < uint64(gJ) {
		goto b9
	}
	bM = 112
ca:
	iu = base.I32_wrap_i64(gJ)
	iv = bM - iu
	if iv == 0 {
		goto cb
	}
	base.MemoryCopy(m, eu+iu, int32(9200416), iv)
cb:
	iw = eu + bM
	kT = 43
	kU = 71776119061217280
	kV = 27
	kW = 280375465082880
	kX = 11
	kY = 1095216660480
	kZ = 5
	k0 = 4278190080
	k1 = 21
	k2 = 16711680
	k3 = 37
	k4 = 65280
	*(*int64)(unsafe.Add(a, uint32(iw+8))) = j<<(uint(kT)%64)&kU | j<<59 | j<<(uint(kV)%64)&kW | j<<(uint(kX)%64)&kY | int64(uint64(j)>>(uint(kZ)%64))&k0 | int64(uint64(j)>>(uint(k1)%64))&k2 | int64(uint64(j)>>(uint(k3)%64))&k4 | int64(uint64(j)>>53)&255
	k5 = ac << 3
	k6 = 56
	*(*int64)(unsafe.Add(a, uint32(iw))) = ac<<(uint(kT)%64)&kU | (k5|int64(uint64(j)>>61))<<(uint(k6)%64) | ac<<(uint(kV)%64)&kW | ac<<(uint(kX)%64)&kY | int64(uint64(ac)>>(uint(kZ)%64))&k0 | int64(uint64(ac)>>(uint(k1)%64))&k2 | int64(uint64(ac)>>(uint(k3)%64))&k4 | int64(uint64(k5)>>(uint(k6)%64))
	m.StepsLeft = b - 1
	Fn1648(m, eu, bM+16, at)
	a = m.M
	b = m.StepsLeft
	bc = 0
cc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bc == 64 {
		goto cd
	}
	ad = *(*int64)(unsafe.Add(a, uint32(at+bc)))
	k7 = 56
	k8 = 65280
	k9 = 40
	la = 16711680
	lb = 24
	lc = 4278190080
	ld = 8
	*(*int64)(unsafe.Add(a, uint32(d+bc))) = ad<<(uint(k7)%64) | ad&k8<<(uint(k9)%64) | (ad&la<<(uint(lb)%64) | ad&lc<<(uint(ld)%64)) | (int64(uint64(ad)>>(uint(ld)%64))&lc | int64(uint64(ad)>>(uint(lb)%64))&la | (int64(uint64(ad)>>(uint(k9)%64))&k8 | int64(uint64(ad)>>(uint(k7)%64))))
	bc = bc + 8
	goto cc
b0:
	as = in
	goto b1
D:
	goto b7
E:
	er = c + 104
	it = *(*int32)(unsafe.Add(a, uint32(u)+80))
	if bK == 0 {
		goto ce
	}
	base.MemoryCopy(m, er+it, is, bK)
ce:
	es = bK + it
	if uint32(es) < 128 {
		et = es
		goto F
	}
	m.StepsLeft = b - 1
	Fn1648(m, er, 128, u)
	a = m.M
	b = m.StepsLeft
	bL = es + -128
	if bL == 0 {
		et = bL
		goto F
	}
	base.MemoryCopy(m, er, c+232, bL)
	et = bL
F:
	*(*int64)(unsafe.Add(a, uint32(u)+80)) = base.I64_extend_i32_u(et)
	goto D
b5:
	is = bJ
	bK = O - (O+-1)&-128
	goto E
z:
	if eq != 0 {
		is = ir
		bK = eq
		goto E
	}
	goto D
b3:
	iq = O & -128
	m.StepsLeft = b - 1
	Fn1648(m, aS, iq, u)
	a = m.M
	b = m.StepsLeft
	ir = aS + iq
	eq = O & 127
	goto z
cd:
	au = e
cf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(au) < 65 {
		goto cg
	}
	bN = 64
	v = c + 360
	gK = *(*int64)(unsafe.Add(a, uint32(v)+80))
	if gK == 0 {
		aV = d
		P = bN
		goto ch
	}
	bO = c + 448
	ev = base.I32_wrap_i64(gK)
	ix = 256 - ev
	if uint32(ix) < uint32(bN) {
		goto ci
	}
	av = bN
cj:
	if av == 0 {
		goto ck
	}
	base.MemoryCopy(m, bO+ev, d, av)
ck:
	gL = gK + base.I64_extend_i32_u(av)
	*(*int64)(unsafe.Add(a, uint32(v)+80)) = gL
	if uint64(gL) < 129 {
		goto G
	}
	m.StepsLeft = b - 1
	Fn1648(m, bO, base.I32_wrap_i64(gL)&-128, v)
	a = m.M
	b = m.StepsLeft
	pp = *(*int64)(unsafe.Add(a, uint32(v)+80))
	le = pp & 127
	*(*int64)(unsafe.Add(a, uint32(v)+80)) = le
	iy = base.I32_wrap_i64(le)
	if iy == 0 {
		goto G
	}
	base.MemoryCopy(m, bO, bO+(av+ev)&-128, iy)
G:
	aV = d + av
	P = bN - av
ch:
	if uint32(P) < 128 {
		iB = aV
		ey = P
		goto H
	}
	if aV&7 == 0 {
		goto cl
	}
	iz = c + 448
	bP = aV
	ew = P
cm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(ew) < 129 {
		goto cn
	}
	ex = 128
	base.MemoryCopy(m, iz, bP, ex)
	m.StepsLeft = b - 1
	Fn1648(m, iz, ex, v)
	a = m.M
	b = m.StepsLeft
	bP = bP + ex
	ew = ew + -128
	goto cm
b9:
	bM = 240
	goto ca
cg:
	w = c + 360
	gM = *(*int64)(unsafe.Add(a, uint32(w)+80))
	if gM == 0 {
		aW = d
		Q = au
		goto co
	}
	bS = c + 448
	eC = base.I32_wrap_i64(gM)
	iE = 256 - eC
	if uint32(iE) < uint32(au) {
		goto cp
	}
	aw = au
cq:
	if aw == 0 {
		goto cr
	}
	base.MemoryCopy(m, bS+eC, d, aw)
cr:
	gN = gM + base.I64_extend_i32_u(aw)
	*(*int64)(unsafe.Add(a, uint32(w)+80)) = gN
	if uint64(gN) < 129 {
		goto I
	}
	m.StepsLeft = b - 1
	Fn1648(m, bS, base.I32_wrap_i64(gN)&-128, w)
	a = m.M
	b = m.StepsLeft
	pq = *(*int64)(unsafe.Add(a, uint32(w)+80))
	lf = pq & 127
	*(*int64)(unsafe.Add(a, uint32(w)+80)) = lf
	iF = base.I32_wrap_i64(lf)
	if iF == 0 {
		goto I
	}
	base.MemoryCopy(m, bS, bS+(aw+eC)&-128, iF)
I:
	aW = d + aw
	Q = au - aw
co:
	if uint32(Q) < 128 {
		iI = aW
		eF = Q
		goto J
	}
	if aW&7 == 0 {
		goto cs
	}
	iG = c + 448
	bT = aW
	eD = Q
ct:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(eD) < 129 {
		goto cu
	}
	eE = 128
	base.MemoryCopy(m, iG, bT, eE)
	m.StepsLeft = b - 1
	Fn1648(m, iG, eE, w)
	a = m.M
	b = m.StepsLeft
	bT = bT + eE
	eD = eD + -128
	goto ct
cv:
	au = au + -64
	goto cf
ci:
	av = ix
	goto cj
K:
	goto cv
L:
	ez = c + 448
	iD = *(*int32)(unsafe.Add(a, uint32(v)+80))
	if bQ == 0 {
		goto cw
	}
	base.MemoryCopy(m, ez+iD, iC, bQ)
cw:
	eA = bQ + iD
	if uint32(eA) < 128 {
		eB = eA
		goto M
	}
	m.StepsLeft = b - 1
	Fn1648(m, ez, 128, v)
	a = m.M
	b = m.StepsLeft
	bR = eA + -128
	if bR == 0 {
		eB = bR
		goto M
	}
	base.MemoryCopy(m, ez, c+576, bR)
	eB = bR
M:
	*(*int64)(unsafe.Add(a, uint32(v)+80)) = base.I64_extend_i32_u(eB)
	goto K
cn:
	iC = bP
	bQ = P - (P+-1)&-128
	goto L
H:
	if ey != 0 {
		iC = iB
		bQ = ey
		goto L
	}
	goto K
cl:
	iA = P & -128
	m.StepsLeft = b - 1
	Fn1648(m, aV, iA, v)
	a = m.M
	b = m.StepsLeft
	iB = aV + iA
	ey = P & 127
	goto H
cx:
	bW = e
cy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bW == 0 {
		goto cz
	}
	if bW&1 == 0 {
		goto cA
	}
	bX = 64
	x = c + 360
	gO = *(*int64)(unsafe.Add(a, uint32(x)+80))
	if gO == 0 {
		aX = d
		R = bX
		goto cB
	}
	bY = c + 448
	eJ = base.I32_wrap_i64(gO)
	iL = 256 - eJ
	if uint32(iL) < uint32(bX) {
		goto cC
	}
	ax = bX
cD:
	if ax == 0 {
		goto cE
	}
	base.MemoryCopy(m, bY+eJ, d, ax)
cE:
	gP = gO + base.I64_extend_i32_u(ax)
	*(*int64)(unsafe.Add(a, uint32(x)+80)) = gP
	if uint64(gP) < 129 {
		goto N
	}
	m.StepsLeft = b - 1
	Fn1648(m, bY, base.I32_wrap_i64(gP)&-128, x)
	a = m.M
	b = m.StepsLeft
	pr = *(*int64)(unsafe.Add(a, uint32(x)+80))
	lg = pr & 127
	*(*int64)(unsafe.Add(a, uint32(x)+80)) = lg
	iM = base.I32_wrap_i64(lg)
	if iM == 0 {
		goto N
	}
	base.MemoryCopy(m, bY, bY+(ax+eJ)&-128, iM)
N:
	aX = d + ax
	R = bX - ax
cB:
	if uint32(R) < 128 {
		iP = aX
		eM = R
		goto O
	}
	if aX&7 == 0 {
		goto cF
	}
	iN = c + 448
	bZ = aX
	eK = R
cG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(eK) < 129 {
		goto cH
	}
	eL = 128
	base.MemoryCopy(m, iN, bZ, eL)
	m.StepsLeft = b - 1
	Fn1648(m, iN, eL, x)
	a = m.M
	b = m.StepsLeft
	bZ = bZ + eL
	eK = eK + -128
	goto cG
cp:
	aw = iE
	goto cq
P:
	goto cx
Q:
	eG = c + 448
	iK = *(*int32)(unsafe.Add(a, uint32(w)+80))
	if bU == 0 {
		goto cI
	}
	base.MemoryCopy(m, eG+iK, iJ, bU)
cI:
	eH = bU + iK
	if uint32(eH) < 128 {
		eI = eH
		goto R
	}
	m.StepsLeft = b - 1
	Fn1648(m, eG, 128, w)
	a = m.M
	b = m.StepsLeft
	bV = eH + -128
	if bV == 0 {
		eI = bV
		goto R
	}
	base.MemoryCopy(m, eG, c+576, bV)
	eI = bV
R:
	*(*int64)(unsafe.Add(a, uint32(w)+80)) = base.I64_extend_i32_u(eI)
	goto P
cu:
	iJ = bT
	bU = Q - (Q+-1)&-128
	goto Q
J:
	if eF != 0 {
		iJ = iI
		bU = eF
		goto Q
	}
	goto P
cs:
	iH = Q & -128
	m.StepsLeft = b - 1
	Fn1648(m, aW, iH, w)
	a = m.M
	b = m.StepsLeft
	iI = aW + iH
	eF = Q & 127
	goto J
cz:
	az = c + 360
	li = *(*int64)(unsafe.Add(a, uint32(az)+64))
	gS = *(*int64)(unsafe.Add(a, uint32(az)+80))
	k = li + gS
	*(*int64)(unsafe.Add(a, uint32(az)+64)) = k
	lj = *(*int64)(unsafe.Add(a, uint32(az)+72))
	if uint64(li) <= uint64(k) {
		ae = lj
		goto cJ
	}
	lk = lj + 1
	*(*int64)(unsafe.Add(a, uint32(az)+72)) = lk
	ae = lk
cJ:
	eX = c + 448
	if 111 < uint64(gS) {
		goto cK
	}
	b6 = 112
cL:
	iZ = base.I32_wrap_i64(gS)
	i0 = b6 - iZ
	if i0 == 0 {
		goto cM
	}
	base.MemoryCopy(m, eX+iZ, int32(9200416), i0)
cM:
	i1 = eX + b6
	ll = 43
	lm = 71776119061217280
	ln = 27
	lo = 280375465082880
	lp = 11
	lq = 1095216660480
	lr = 5
	ls = 4278190080
	lt = 21
	lu = 16711680
	lv = 37
	lw = 65280
	*(*int64)(unsafe.Add(a, uint32(i1+8))) = k<<(uint(ll)%64)&lm | k<<59 | k<<(uint(ln)%64)&lo | k<<(uint(lp)%64)&lq | int64(uint64(k)>>(uint(lr)%64))&ls | int64(uint64(k)>>(uint(lt)%64))&lu | int64(uint64(k)>>(uint(lv)%64))&lw | int64(uint64(k)>>53)&255
	lx = ae << 3
	ly = 56
	*(*int64)(unsafe.Add(a, uint32(i1))) = ae<<(uint(ll)%64)&lm | (lx|int64(uint64(k)>>61))<<(uint(ly)%64) | ae<<(uint(ln)%64)&lo | ae<<(uint(lp)%64)&lq | int64(uint64(ae)>>(uint(lr)%64))&ls | int64(uint64(ae)>>(uint(lt)%64))&lu | int64(uint64(ae)>>(uint(lv)%64))&lw | int64(uint64(lx)>>(uint(ly)%64))
	m.StepsLeft = b - 1
	Fn1648(m, eX, b6+16, az)
	a = m.M
	b = m.StepsLeft
	bd = 0
cN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bd == 64 {
		goto cO
	}
	af = *(*int64)(unsafe.Add(a, uint32(az+bd)))
	lz = 56
	lA = 65280
	lB = 40
	lC = 16711680
	lD = 24
	lE = 4278190080
	lF = 8
	*(*int64)(unsafe.Add(a, uint32(d+bd))) = af<<(uint(lz)%64) | af&lA<<(uint(lB)%64) | (af&lC<<(uint(lD)%64) | af&lE<<(uint(lF)%64)) | (int64(uint64(af)>>(uint(lF)%64))&lE | int64(uint64(af)>>(uint(lD)%64))&lC | (int64(uint64(af)>>(uint(lB)%64))&lA | int64(uint64(af)>>(uint(lz)%64))))
	bd = bd + 8
	goto cN
S:
	bW = int32(uint32(bW) >> 1)
	goto cy
cA:
	y = c + 360
	gQ = *(*int64)(unsafe.Add(a, uint32(y)+80))
	if gQ == 0 {
		aY = g
		S = e
		goto cP
	}
	b2 = c + 448
	eQ = base.I32_wrap_i64(gQ)
	iS = 256 - eQ
	if uint32(iS) < uint32(e) {
		goto cQ
	}
	ay = e
cR:
	if ay == 0 {
		goto cS
	}
	base.MemoryCopy(m, b2+eQ, g, ay)
cS:
	gR = gQ + base.I64_extend_i32_u(ay)
	*(*int64)(unsafe.Add(a, uint32(y)+80)) = gR
	if uint64(gR) < 129 {
		goto T
	}
	m.StepsLeft = b - 1
	Fn1648(m, b2, base.I32_wrap_i64(gR)&-128, y)
	a = m.M
	b = m.StepsLeft
	ps = *(*int64)(unsafe.Add(a, uint32(y)+80))
	lh = ps & 127
	*(*int64)(unsafe.Add(a, uint32(y)+80)) = lh
	iT = base.I32_wrap_i64(lh)
	if iT == 0 {
		goto T
	}
	base.MemoryCopy(m, b2, b2+(ay+eQ)&-128, iT)
T:
	aY = g + ay
	S = e - ay
cP:
	if uint32(S) < 128 {
		iW = aY
		eT = S
		goto U
	}
	if aY&7 == 0 {
		goto cT
	}
	iU = c + 448
	b3 = aY
	eR = S
cU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(eR) < 129 {
		goto cV
	}
	eS = 128
	base.MemoryCopy(m, iU, b3, eS)
	m.StepsLeft = b - 1
	Fn1648(m, iU, eS, y)
	a = m.M
	b = m.StepsLeft
	b3 = b3 + eS
	eR = eR + -128
	goto cU
cC:
	ax = iL
	goto cD
V:
	goto S
W:
	eN = c + 448
	iR = *(*int32)(unsafe.Add(a, uint32(x)+80))
	if b0 == 0 {
		goto cW
	}
	base.MemoryCopy(m, eN+iR, iQ, b0)
cW:
	eO = b0 + iR
	if uint32(eO) < 128 {
		eP = eO
		goto X
	}
	m.StepsLeft = b - 1
	Fn1648(m, eN, 128, x)
	a = m.M
	b = m.StepsLeft
	b1 = eO + -128
	if b1 == 0 {
		eP = b1
		goto X
	}
	base.MemoryCopy(m, eN, c+576, b1)
	eP = b1
X:
	*(*int64)(unsafe.Add(a, uint32(x)+80)) = base.I64_extend_i32_u(eP)
	goto V
cH:
	iQ = bZ
	b0 = R - (R+-1)&-128
	goto W
O:
	if eM != 0 {
		iQ = iP
		b0 = eM
		goto W
	}
	goto V
cF:
	iO = R & -128
	m.StepsLeft = b - 1
	Fn1648(m, aX, iO, x)
	a = m.M
	b = m.StepsLeft
	iP = aX + iO
	eM = R & 127
	goto O
cQ:
	ay = iS
	goto cR
Y:
	goto S
Z:
	eU = c + 448
	iY = *(*int32)(unsafe.Add(a, uint32(y)+80))
	if b4 == 0 {
		goto cX
	}
	base.MemoryCopy(m, eU+iY, iX, b4)
cX:
	eV = b4 + iY
	if uint32(eV) < 128 {
		eW = eV
		goto aa
	}
	m.StepsLeft = b - 1
	Fn1648(m, eU, 128, y)
	a = m.M
	b = m.StepsLeft
	b5 = eV + -128
	if b5 == 0 {
		eW = b5
		goto aa
	}
	base.MemoryCopy(m, eU, c+576, b5)
	eW = b5
aa:
	*(*int64)(unsafe.Add(a, uint32(y)+80)) = base.I64_extend_i32_u(eW)
	goto Y
cV:
	iX = b3
	b4 = S - (S+-1)&-128
	goto Z
U:
	if eT != 0 {
		iX = iW
		b4 = eT
		goto Z
	}
	goto Y
cT:
	iV = S & -128
	m.StepsLeft = b - 1
	Fn1648(m, aY, iV, y)
	a = m.M
	b = m.StepsLeft
	iW = aY + iV
	eT = S & 127
	goto U
cO:
	gT = 0
	*(*int64)(unsafe.Add(a, uint32(aT))) = gT
	*(*int64)(unsafe.Add(a, uint32(aT)+8)) = gT
	*(*int64)(unsafe.Add(a, uint32(aT)+16)) = gT
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = 6620516959819538809
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = 2270897969802886507
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = -7276294671716946913
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = 5840696475078001361
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = -6534734903238641935
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = 4354685564936845355
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = -4942790177534073029
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 7640891576956012808
	eY = e
cY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if eY == 0 {
		goto cZ
	}
	z = c + 16
	gU = *(*int64)(unsafe.Add(a, uint32(z)+80))
	if gU == 0 {
		aZ = g
		T = e
		goto c0
	}
	b7 = c + 104
	eZ = base.I32_wrap_i64(gU)
	i2 = 256 - eZ
	if uint32(i2) < uint32(e) {
		goto c1
	}
	aA = e
c2:
	if aA == 0 {
		goto c3
	}
	base.MemoryCopy(m, b7+eZ, g, aA)
c3:
	gV = gU + base.I64_extend_i32_u(aA)
	*(*int64)(unsafe.Add(a, uint32(z)+80)) = gV
	if uint64(gV) < 129 {
		goto ab
	}
	m.StepsLeft = b - 1
	Fn1648(m, b7, base.I32_wrap_i64(gV)&-128, z)
	a = m.M
	b = m.StepsLeft
	pt = *(*int64)(unsafe.Add(a, uint32(z)+80))
	lG = pt & 127
	*(*int64)(unsafe.Add(a, uint32(z)+80)) = lG
	i3 = base.I32_wrap_i64(lG)
	if i3 == 0 {
		goto ab
	}
	base.MemoryCopy(m, b7, b7+(aA+eZ)&-128, i3)
ab:
	aZ = g + aA
	T = e - aA
c0:
	if uint32(T) < 128 {
		i6 = aZ
		e2 = T
		goto ac
	}
	if aZ&7 == 0 {
		goto c4
	}
	i4 = c + 104
	b8 = aZ
	e0 = T
c5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(e0) < 129 {
		goto c6
	}
	e1 = 128
	base.MemoryCopy(m, i4, b8, e1)
	m.StepsLeft = b - 1
	Fn1648(m, i4, e1, z)
	a = m.M
	b = m.StepsLeft
	b8 = b8 + e1
	e0 = e0 + -128
	goto c5
cK:
	b6 = 240
	goto cL
cZ:
	aB = c + 16
	a0 = c + 704
	lH = *(*int64)(unsafe.Add(a, uint32(aB)+64))
	gW = *(*int64)(unsafe.Add(a, uint32(aB)+80))
	l = lH + gW
	*(*int64)(unsafe.Add(a, uint32(aB)+64)) = l
	lI = *(*int64)(unsafe.Add(a, uint32(aB)+72))
	if uint64(lH) <= uint64(l) {
		ag = lI
		goto c7
	}
	lJ = lI + 1
	*(*int64)(unsafe.Add(a, uint32(aB)+72)) = lJ
	ag = lJ
c7:
	e6 = c + 104
	if 111 < uint64(gW) {
		goto c8
	}
	cb = 112
c9:
	i9 = base.I32_wrap_i64(gW)
	ja = cb - i9
	if ja == 0 {
		goto da
	}
	base.MemoryCopy(m, e6+i9, int32(9200416), ja)
da:
	jb = e6 + cb
	lK = 43
	lL = 71776119061217280
	lM = 27
	lN = 280375465082880
	lO = 11
	lP = 1095216660480
	lQ = 5
	lR = 4278190080
	lS = 21
	lT = 16711680
	lU = 37
	lV = 65280
	*(*int64)(unsafe.Add(a, uint32(jb+8))) = l<<(uint(lK)%64)&lL | l<<59 | l<<(uint(lM)%64)&lN | l<<(uint(lO)%64)&lP | int64(uint64(l)>>(uint(lQ)%64))&lR | int64(uint64(l)>>(uint(lS)%64))&lT | int64(uint64(l)>>(uint(lU)%64))&lV | int64(uint64(l)>>53)&255
	lW = ag << 3
	lX = 56
	*(*int64)(unsafe.Add(a, uint32(jb))) = ag<<(uint(lK)%64)&lL | (lW|int64(uint64(l)>>61))<<(uint(lX)%64) | ag<<(uint(lM)%64)&lN | ag<<(uint(lO)%64)&lP | int64(uint64(ag)>>(uint(lQ)%64))&lR | int64(uint64(ag)>>(uint(lS)%64))&lT | int64(uint64(ag)>>(uint(lU)%64))&lV | int64(uint64(lW)>>(uint(lX)%64))
	m.StepsLeft = b - 1
	Fn1648(m, e6, cb+16, aB)
	a = m.M
	b = m.StepsLeft
	be = 0
db:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if be == 64 {
		goto dc
	}
	ah = *(*int64)(unsafe.Add(a, uint32(aB+be)))
	lY = 56
	lZ = 65280
	l4 = 40
	l5 = 16711680
	l6 = 24
	l7 = 4278190080
	l8 = 8
	*(*int64)(unsafe.Add(a, uint32(a0+be))) = ah<<(uint(lY)%64) | ah&lZ<<(uint(l4)%64) | (ah&l5<<(uint(l6)%64) | ah&l7<<(uint(l8)%64)) | (int64(uint64(ah)>>(uint(l8)%64))&l7 | int64(uint64(ah)>>(uint(l6)%64))&l5 | (int64(uint64(ah)>>(uint(l4)%64))&lZ | int64(uint64(ah)>>(uint(lY)%64))))
	be = be + 8
	goto db
dd:
	eY = eY + -1
	goto cY
c1:
	aA = i2
	goto c2
ad:
	goto dd
ae:
	e3 = c + 104
	i8 = *(*int32)(unsafe.Add(a, uint32(z)+80))
	if b9 == 0 {
		goto de
	}
	base.MemoryCopy(m, e3+i8, i7, b9)
de:
	e4 = b9 + i8
	if uint32(e4) < 128 {
		e5 = e4
		goto af
	}
	m.StepsLeft = b - 1
	Fn1648(m, e3, 128, z)
	a = m.M
	b = m.StepsLeft
	ca = e4 + -128
	if ca == 0 {
		e5 = ca
		goto af
	}
	base.MemoryCopy(m, e3, c+232, ca)
	e5 = ca
af:
	*(*int64)(unsafe.Add(a, uint32(z)+80)) = base.I64_extend_i32_u(e5)
	goto ad
c6:
	i7 = b8
	b9 = T - (T+-1)&-128
	goto ae
ac:
	if e2 != 0 {
		i7 = i6
		b9 = e2
		goto ae
	}
	goto ad
c4:
	i5 = T & -128
	m.StepsLeft = b - 1
	Fn1648(m, aZ, i5, z)
	a = m.M
	b = m.StepsLeft
	i6 = aZ + i5
	e2 = T & 127
	goto ac
dc:
	if uint32(e) < 32769 {
		goto df
	}
	m.StepsLeft = b - 1
	nJ = Fn5415(m, e)
	a = m.M
	b = m.StepsLeft
	nK = m.ExcPending
	if nK != 0 {
		goto a
	}
	jc = dS
	h = nJ
dg:
	cc = h
	bf = e
dh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(bf) < 64 {
		goto di
	}
	jd = 64
	base.MemoryCopy(m, cc, a0, jd)
	cc = cc + jd
	bf = bf + -64
	goto dh
c8:
	cb = 240
	goto c9
df:
	e7 = dS - (e+15)&-16
	m.G0 = e7
	jc = e7
	h = e7
	goto dg
di:
	if bf == 0 {
		goto dj
	}
	base.MemoryCopy(m, cc, a0, bf)
dj:
	gX = 0
	*(*int64)(unsafe.Add(a, uint32(aT))) = gX
	*(*int64)(unsafe.Add(a, uint32(aT)+8)) = gX
	*(*int64)(unsafe.Add(a, uint32(aT)+16)) = gX
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = 6620516959819538809
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = 2270897969802886507
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = -7276294671716946913
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = 5840696475078001361
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = -6534734903238641935
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = 4354685564936845355
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = -4942790177534073029
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 7640891576956012808
	e8 = 0
dk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nL = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if uint32(nL+16) <= uint32(e8) {
		goto dl
	}
	A = c + 16
	gY = *(*int64)(unsafe.Add(a, uint32(A)+80))
	if gY == 0 {
		a1 = i
		U = f
		goto dm
	}
	cd = c + 104
	e9 = base.I32_wrap_i64(gY)
	je = 256 - e9
	if uint32(je) < uint32(f) {
		goto dn
	}
	aC = f
do:
	if aC == 0 {
		goto dp
	}
	base.MemoryCopy(m, cd+e9, i, aC)
dp:
	gZ = gY + base.I64_extend_i32_u(aC)
	*(*int64)(unsafe.Add(a, uint32(A)+80)) = gZ
	if uint64(gZ) < 129 {
		goto ag
	}
	m.StepsLeft = b - 1
	Fn1648(m, cd, base.I32_wrap_i64(gZ)&-128, A)
	a = m.M
	b = m.StepsLeft
	pu = *(*int64)(unsafe.Add(a, uint32(A)+80))
	l9 = pu & 127
	*(*int64)(unsafe.Add(a, uint32(A)+80)) = l9
	jf = base.I32_wrap_i64(l9)
	if jf == 0 {
		goto ag
	}
	base.MemoryCopy(m, cd, cd+(aC+e9)&-128, jf)
ag:
	a1 = i + aC
	U = f - aC
dm:
	if uint32(U) < 128 {
		ji = a1
		fc = U
		goto ah
	}
	if a1&7 == 0 {
		goto dq
	}
	jg = c + 104
	ce = a1
	fa = U
dr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(fa) < 129 {
		goto ds
	}
	fb = 128
	base.MemoryCopy(m, jg, ce, fb)
	m.StepsLeft = b - 1
	Fn1648(m, jg, fb, A)
	a = m.M
	b = m.StepsLeft
	ce = ce + fb
	fa = fa + -128
	goto dr
dl:
	aD = c + 16
	ma = *(*int64)(unsafe.Add(a, uint32(aD)+64))
	g0 = *(*int64)(unsafe.Add(a, uint32(aD)+80))
	n = ma + g0
	*(*int64)(unsafe.Add(a, uint32(aD)+64)) = n
	mb = *(*int64)(unsafe.Add(a, uint32(aD)+72))
	if uint64(ma) <= uint64(n) {
		ai = mb
		goto dt
	}
	mc = mb + 1
	*(*int64)(unsafe.Add(a, uint32(aD)+72)) = mc
	ai = mc
dt:
	fg = c + 104
	if 111 < uint64(g0) {
		goto du
	}
	ch = 112
dv:
	jl = base.I32_wrap_i64(g0)
	jm = ch - jl
	if jm == 0 {
		goto dw
	}
	base.MemoryCopy(m, fg+jl, int32(9200416), jm)
dw:
	jn = fg + ch
	md = 43
	me = 71776119061217280
	mf = 27
	mg = 280375465082880
	mh = 11
	mi = 1095216660480
	mj = 5
	mk = 4278190080
	ml = 21
	mm = 16711680
	mn = 37
	mo = 65280
	*(*int64)(unsafe.Add(a, uint32(jn+8))) = n<<(uint(md)%64)&me | n<<59 | n<<(uint(mf)%64)&mg | n<<(uint(mh)%64)&mi | int64(uint64(n)>>(uint(mj)%64))&mk | int64(uint64(n)>>(uint(ml)%64))&mm | int64(uint64(n)>>(uint(mn)%64))&mo | int64(uint64(n)>>53)&255
	mp = ai << 3
	mq = 56
	*(*int64)(unsafe.Add(a, uint32(jn))) = ai<<(uint(md)%64)&me | (mp|int64(uint64(n)>>61))<<(uint(mq)%64) | ai<<(uint(mf)%64)&mg | ai<<(uint(mh)%64)&mi | int64(uint64(ai)>>(uint(mj)%64))&mk | int64(uint64(ai)>>(uint(ml)%64))&mm | int64(uint64(ai)>>(uint(mn)%64))&mo | int64(uint64(mp)>>(uint(mq)%64))
	m.StepsLeft = b - 1
	Fn1648(m, fg, ch+16, aD)
	a = m.M
	b = m.StepsLeft
	bg = 0
dx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bg == 64 {
		goto dy
	}
	aj = *(*int64)(unsafe.Add(a, uint32(aD+bg)))
	mr = 56
	ms = 65280
	mt = 40
	mu = 16711680
	mv = 24
	mw = 4278190080
	mx = 8
	*(*int64)(unsafe.Add(a, uint32(a0+bg))) = aj<<(uint(mr)%64) | aj&ms<<(uint(mt)%64) | (aj&mu<<(uint(mv)%64) | aj&mw<<(uint(mx)%64)) | (int64(uint64(aj)>>(uint(mx)%64))&mw | int64(uint64(aj)>>(uint(mv)%64))&mu | (int64(uint64(aj)>>(uint(mt)%64))&ms | int64(uint64(aj)>>(uint(mr)%64))))
	bg = bg + 8
	goto dx
dz:
	e8 = e8 + 1
	goto dk
dn:
	aC = je
	goto do
ai:
	goto dz
aj:
	fd = c + 104
	jk = *(*int32)(unsafe.Add(a, uint32(A)+80))
	if cf == 0 {
		goto dA
	}
	base.MemoryCopy(m, fd+jk, jj, cf)
dA:
	fe = cf + jk
	if uint32(fe) < 128 {
		ff = fe
		goto ak
	}
	m.StepsLeft = b - 1
	Fn1648(m, fd, 128, A)
	a = m.M
	b = m.StepsLeft
	cg = fe + -128
	if cg == 0 {
		ff = cg
		goto ak
	}
	base.MemoryCopy(m, fd, c+232, cg)
	ff = cg
ak:
	*(*int64)(unsafe.Add(a, uint32(A)+80)) = base.I64_extend_i32_u(ff)
	goto ai
ds:
	jj = ce
	cf = U - (U+-1)&-128
	goto aj
ah:
	if fc != 0 {
		jj = ji
		cf = fc
		goto aj
	}
	goto ai
dq:
	jh = U & -128
	m.StepsLeft = b - 1
	Fn1648(m, a1, jh, A)
	a = m.M
	b = m.StepsLeft
	ji = a1 + jh
	fc = U & 127
	goto ah
dy:
	a2 = jc - (f+15)&-16
	m.G0 = a2
	if f == 0 {
		goto dB
	}
	base.MemoryCopy(m, a2, a0, f)
dB:
	V = 0
dC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nM = base.I32_div_u_s(V, int32(7))
	nN = base.I32_div_u_s(V, int32(3))
	if dB == V {
		goto dD
	}
	g1 = 0
	*(*int64)(unsafe.Add(a, uint32(aU))) = g1
	*(*int64)(unsafe.Add(a, uint32(aU)+8)) = g1
	*(*int64)(unsafe.Add(a, uint32(aU)+16)) = g1
	*(*int64)(unsafe.Add(a, uint32(c)+416)) = 6620516959819538809
	*(*int64)(unsafe.Add(a, uint32(c)+408)) = 2270897969802886507
	*(*int64)(unsafe.Add(a, uint32(c)+400)) = -7276294671716946913
	*(*int64)(unsafe.Add(a, uint32(c)+392)) = 5840696475078001361
	*(*int64)(unsafe.Add(a, uint32(c)+384)) = -6534734903238641935
	*(*int64)(unsafe.Add(a, uint32(c)+376)) = 4354685564936845355
	*(*int64)(unsafe.Add(a, uint32(c)+368)) = -4942790177534073029
	*(*int64)(unsafe.Add(a, uint32(c)+360)) = 7640891576956012808
	jo = V & 1
	if jo == 0 {
		goto dE
	}
	B = c + 360
	g2 = *(*int64)(unsafe.Add(a, uint32(B)+80))
	if g2 == 0 {
		a3 = h
		W = e
		goto dF
	}
	ci = c + 448
	fh = base.I32_wrap_i64(g2)
	jp = 256 - fh
	if uint32(jp) < uint32(e) {
		goto dG
	}
	aE = e
dH:
	if aE == 0 {
		goto dI
	}
	base.MemoryCopy(m, ci+fh, h, aE)
dI:
	g3 = g2 + base.I64_extend_i32_u(aE)
	*(*int64)(unsafe.Add(a, uint32(B)+80)) = g3
	if uint64(g3) < 129 {
		goto al
	}
	m.StepsLeft = b - 1
	Fn1648(m, ci, base.I32_wrap_i64(g3)&-128, B)
	a = m.M
	b = m.StepsLeft
	pv = *(*int64)(unsafe.Add(a, uint32(B)+80))
	my = pv & 127
	*(*int64)(unsafe.Add(a, uint32(B)+80)) = my
	jq = base.I32_wrap_i64(my)
	if jq == 0 {
		goto al
	}
	base.MemoryCopy(m, ci, ci+(aE+fh)&-128, jq)
al:
	a3 = h + aE
	W = e - aE
dF:
	if uint32(W) < 128 {
		jt = a3
		fk = W
		goto am
	}
	if a3&7 == 0 {
		goto dJ
	}
	jr = c + 448
	cj = a3
	fi = W
dK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(fi) < 129 {
		goto dL
	}
	fj = 128
	base.MemoryCopy(m, jr, cj, fj)
	m.StepsLeft = b - 1
	Fn1648(m, jr, fj, B)
	a = m.M
	b = m.StepsLeft
	cj = cj + fj
	fi = fi + -128
	goto dK
du:
	ch = 240
	goto dv
dD:
	cJ = l3 + -3
	j8 = 9199696
	j9 = 0
	if j9 < l3 {
		goto dM
	}
	cK = j9
dN:
	m.StepsLeft = b - 1
	ka = Fn7221(m, j8)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	nO = Fn7225(m, l2, j8, cK)
	a = m.M
	b = m.StepsLeft
	if uint32(ka) < uint32(cK) {
		goto dO
	}
	kb = cK
dP:
	fY = nO + kb
	if hy == 0 {
		cL = cJ
		kf = fY
		goto dQ
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = dB
	*(*int32)(unsafe.Add(a, uint32(c))) = 9199700
	kc = 0
	if kc < cJ {
		goto dR
	}
	kd = kc
dS:
	m.StepsLeft = b - 1
	ke = Fn536(m, fY, kd, 8564932, c)
	a = m.M
	b = m.StepsLeft
	nP = m.ExcPending
	if nP != 0 {
		goto a
	}
	cL = cJ - ke
	kf = fY + ke
dQ:
	kg = 0
	if kg < cL {
		goto dT
	}
	fZ = kg
dU:
	if uint32(fZ) < uint32(f) {
		goto dV
	}
	bi = f
dW:
	m.StepsLeft = b - 1
	kh = Fn7221(m, i)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	nQ = Fn7225(m, kf, i, bi)
	a = m.M
	b = m.StepsLeft
	if uint32(kh) < uint32(bi) {
		goto dX
	}
	ki = bi
dY:
	f0 = nQ + ki
	f1 = cL - bi
	if f1 < 1 {
		kj = f1
		kk = f0
		goto dZ
	}
	nR = 36
	*(*uint8)(unsafe.Add(a, uint32(f0))) = uint8(nR)
	kj = f1 + -1
	kk = f0 + 1
dZ:
	nS = int32(*(*uint8)(unsafe.Add(a, uint32(d)+21)))
	nT = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	nU = int32(*(*uint8)(unsafe.Add(a, uint32(d)+42)))
	cM = kj
	cN = kk
	f2 = nS<<8 | nT<<16 | nU
	f3 = 4
d0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if f3 == 0 {
		goto an
	}
	if cM < 1 {
		goto an
	}
	kl = -1
	nV = int32(*(*uint8)(unsafe.Add(a, uint32(f2&63)+uint32(_consts[97]))))
	*(*uint8)(unsafe.Add(a, uint32(cN))) = uint8(nV)
	cM = cM + kl
	cN = cN + 1
	f2 = int32(uint32(f2) >> 6)
	f3 = f3 + kl
	goto d0
ao:
	if nN*3 == V {
		goto ap
	}
	D = c + 360
	g6 = *(*int64)(unsafe.Add(a, uint32(D)+80))
	if g6 == 0 {
		a5 = a2
		Y = f
		goto d1
	}
	cr = c + 448
	fv = base.I32_wrap_i64(g6)
	jD = 256 - fv
	if uint32(jD) < uint32(f) {
		goto d2
	}
	aG = f
d3:
	if aG == 0 {
		goto d4
	}
	base.MemoryCopy(m, cr+fv, a2, aG)
d4:
	g7 = g6 + base.I64_extend_i32_u(aG)
	*(*int64)(unsafe.Add(a, uint32(D)+80)) = g7
	if uint64(g7) < 129 {
		goto aq
	}
	m.StepsLeft = b - 1
	Fn1648(m, cr, base.I32_wrap_i64(g7)&-128, D)
	a = m.M
	b = m.StepsLeft
	px = *(*int64)(unsafe.Add(a, uint32(D)+80))
	mA = px & 127
	*(*int64)(unsafe.Add(a, uint32(D)+80)) = mA
	jE = base.I32_wrap_i64(mA)
	if jE == 0 {
		goto aq
	}
	base.MemoryCopy(m, cr, cr+(aG+fv)&-128, jE)
aq:
	a5 = a2 + aG
	Y = f - aG
d1:
	if uint32(Y) < 128 {
		jH = a5
		fy = Y
		goto ar
	}
	if a5&7 == 0 {
		goto d5
	}
	jF = c + 448
	cs = a5
	fw = Y
d6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(fw) < 129 {
		goto d7
	}
	fx = 128
	base.MemoryCopy(m, jF, cs, fx)
	m.StepsLeft = b - 1
	Fn1648(m, jF, fx, D)
	a = m.M
	b = m.StepsLeft
	cs = cs + fx
	fw = fw + -128
	goto d6
dE:
	cm = 64
	C = c + 360
	g4 = *(*int64)(unsafe.Add(a, uint32(C)+80))
	if g4 == 0 {
		a4 = d
		X = cm
		goto d8
	}
	cn = c + 448
	fo = base.I32_wrap_i64(g4)
	jw = 256 - fo
	if uint32(jw) < uint32(cm) {
		goto d9
	}
	aF = cm
ea:
	if aF == 0 {
		goto eb
	}
	base.MemoryCopy(m, cn+fo, d, aF)
eb:
	g5 = g4 + base.I64_extend_i32_u(aF)
	*(*int64)(unsafe.Add(a, uint32(C)+80)) = g5
	if uint64(g5) < 129 {
		goto as
	}
	m.StepsLeft = b - 1
	Fn1648(m, cn, base.I32_wrap_i64(g5)&-128, C)
	a = m.M
	b = m.StepsLeft
	pw = *(*int64)(unsafe.Add(a, uint32(C)+80))
	mz = pw & 127
	*(*int64)(unsafe.Add(a, uint32(C)+80)) = mz
	jx = base.I32_wrap_i64(mz)
	if jx == 0 {
		goto as
	}
	base.MemoryCopy(m, cn, cn+(aF+fo)&-128, jx)
as:
	a4 = d + aF
	X = cm - aF
d8:
	if uint32(X) < 128 {
		jA = a4
		fr = X
		goto at
	}
	if a4&7 == 0 {
		goto ec
	}
	jy = c + 448
	co = a4
	fp = X
ed:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(fp) < 129 {
		goto ee
	}
	fq = 128
	base.MemoryCopy(m, jy, co, fq)
	m.StepsLeft = b - 1
	Fn1648(m, jy, fq, C)
	a = m.M
	b = m.StepsLeft
	co = co + fq
	fp = fp + -128
	goto ed
dG:
	aE = jp
	goto dH
au:
	goto ao
av:
	fl = c + 448
	jv = *(*int32)(unsafe.Add(a, uint32(B)+80))
	if ck == 0 {
		goto ef
	}
	base.MemoryCopy(m, fl+jv, ju, ck)
ef:
	fm = ck + jv
	if uint32(fm) < 128 {
		fn = fm
		goto aw
	}
	m.StepsLeft = b - 1
	Fn1648(m, fl, 128, B)
	a = m.M
	b = m.StepsLeft
	cl = fm + -128
	if cl == 0 {
		fn = cl
		goto aw
	}
	base.MemoryCopy(m, fl, c+576, cl)
	fn = cl
aw:
	*(*int64)(unsafe.Add(a, uint32(B)+80)) = base.I64_extend_i32_u(fn)
	goto au
dL:
	ju = cj
	ck = W - (W+-1)&-128
	goto av
am:
	if fk != 0 {
		ju = jt
		ck = fk
		goto av
	}
	goto au
dJ:
	js = W & -128
	m.StepsLeft = b - 1
	Fn1648(m, a3, js, B)
	a = m.M
	b = m.StepsLeft
	jt = a3 + js
	fk = W & 127
	goto am
d9:
	aF = jw
	goto ea
ax:
	goto ao
ay:
	fs = c + 448
	jC = *(*int32)(unsafe.Add(a, uint32(C)+80))
	if cp == 0 {
		goto eg
	}
	base.MemoryCopy(m, fs+jC, jB, cp)
eg:
	ft = cp + jC
	if uint32(ft) < 128 {
		fu = ft
		goto az
	}
	m.StepsLeft = b - 1
	Fn1648(m, fs, 128, C)
	a = m.M
	b = m.StepsLeft
	cq = ft + -128
	if cq == 0 {
		fu = cq
		goto az
	}
	base.MemoryCopy(m, fs, c+576, cq)
	fu = cq
az:
	*(*int64)(unsafe.Add(a, uint32(C)+80)) = base.I64_extend_i32_u(fu)
	goto ax
ee:
	jB = co
	cp = X - (X+-1)&-128
	goto ay
at:
	if fr != 0 {
		jB = jA
		cp = fr
		goto ay
	}
	goto ax
ec:
	jz = X & -128
	m.StepsLeft = b - 1
	Fn1648(m, a4, jz, C)
	a = m.M
	b = m.StepsLeft
	jA = a4 + jz
	fr = X & 127
	goto at
ap:
	if nM*7 == V {
		goto aA
	}
	E = c + 360
	g8 = *(*int64)(unsafe.Add(a, uint32(E)+80))
	if g8 == 0 {
		a6 = h
		Z = e
		goto eh
	}
	cv = c + 448
	fC = base.I32_wrap_i64(g8)
	jK = 256 - fC
	if uint32(jK) < uint32(e) {
		goto ei
	}
	aH = e
ej:
	if aH == 0 {
		goto ek
	}
	base.MemoryCopy(m, cv+fC, h, aH)
ek:
	g9 = g8 + base.I64_extend_i32_u(aH)
	*(*int64)(unsafe.Add(a, uint32(E)+80)) = g9
	if uint64(g9) < 129 {
		goto aB
	}
	m.StepsLeft = b - 1
	Fn1648(m, cv, base.I32_wrap_i64(g9)&-128, E)
	a = m.M
	b = m.StepsLeft
	py = *(*int64)(unsafe.Add(a, uint32(E)+80))
	mB = py & 127
	*(*int64)(unsafe.Add(a, uint32(E)+80)) = mB
	jL = base.I32_wrap_i64(mB)
	if jL == 0 {
		goto aB
	}
	base.MemoryCopy(m, cv, cv+(aH+fC)&-128, jL)
aB:
	a6 = h + aH
	Z = e - aH
eh:
	if uint32(Z) < 128 {
		jO = a6
		fF = Z
		goto aC
	}
	if a6&7 == 0 {
		goto el
	}
	jM = c + 448
	cw = a6
	fD = Z
em:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(fD) < 129 {
		goto en
	}
	fE = 128
	base.MemoryCopy(m, jM, cw, fE)
	m.StepsLeft = b - 1
	Fn1648(m, jM, fE, E)
	a = m.M
	b = m.StepsLeft
	cw = cw + fE
	fD = fD + -128
	goto em
d2:
	aG = jD
	goto d3
aD:
	goto ap
aE:
	fz = c + 448
	jJ = *(*int32)(unsafe.Add(a, uint32(D)+80))
	if ct == 0 {
		goto eo
	}
	base.MemoryCopy(m, fz+jJ, jI, ct)
eo:
	fA = ct + jJ
	if uint32(fA) < 128 {
		fB = fA
		goto aF
	}
	m.StepsLeft = b - 1
	Fn1648(m, fz, 128, D)
	a = m.M
	b = m.StepsLeft
	cu = fA + -128
	if cu == 0 {
		fB = cu
		goto aF
	}
	base.MemoryCopy(m, fz, c+576, cu)
	fB = cu
aF:
	*(*int64)(unsafe.Add(a, uint32(D)+80)) = base.I64_extend_i32_u(fB)
	goto aD
d7:
	jI = cs
	ct = Y - (Y+-1)&-128
	goto aE
ar:
	if fy != 0 {
		jI = jH
		ct = fy
		goto aE
	}
	goto aD
d5:
	jG = Y & -128
	m.StepsLeft = b - 1
	Fn1648(m, a5, jG, D)
	a = m.M
	b = m.StepsLeft
	jH = a5 + jG
	fy = Y & 127
	goto ar
aA:
	if jo == 0 {
		goto ep
	}
	cz = 64
	F = c + 360
	ha = *(*int64)(unsafe.Add(a, uint32(F)+80))
	if ha == 0 {
		a7 = d
		aa = cz
		goto eq
	}
	cA = c + 448
	fJ = base.I32_wrap_i64(ha)
	jR = 256 - fJ
	if uint32(jR) < uint32(cz) {
		goto er
	}
	aI = cz
es:
	if aI == 0 {
		goto et
	}
	base.MemoryCopy(m, cA+fJ, d, aI)
et:
	hb = ha + base.I64_extend_i32_u(aI)
	*(*int64)(unsafe.Add(a, uint32(F)+80)) = hb
	if uint64(hb) < 129 {
		goto aG
	}
	m.StepsLeft = b - 1
	Fn1648(m, cA, base.I32_wrap_i64(hb)&-128, F)
	a = m.M
	b = m.StepsLeft
	pz = *(*int64)(unsafe.Add(a, uint32(F)+80))
	mC = pz & 127
	*(*int64)(unsafe.Add(a, uint32(F)+80)) = mC
	jS = base.I32_wrap_i64(mC)
	if jS == 0 {
		goto aG
	}
	base.MemoryCopy(m, cA, cA+(aI+fJ)&-128, jS)
aG:
	a7 = d + aI
	aa = cz - aI
eq:
	if uint32(aa) < 128 {
		jV = a7
		fM = aa
		goto aH
	}
	if a7&7 == 0 {
		goto eu
	}
	jT = c + 448
	cB = a7
	fK = aa
ev:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(fK) < 129 {
		goto ew
	}
	fL = 128
	base.MemoryCopy(m, jT, cB, fL)
	m.StepsLeft = b - 1
	Fn1648(m, jT, fL, F)
	a = m.M
	b = m.StepsLeft
	cB = cB + fL
	fK = fK + -128
	goto ev
ei:
	aH = jK
	goto ej
aI:
	goto aA
aJ:
	fG = c + 448
	jQ = *(*int32)(unsafe.Add(a, uint32(E)+80))
	if cx == 0 {
		goto ex
	}
	base.MemoryCopy(m, fG+jQ, jP, cx)
ex:
	fH = cx + jQ
	if uint32(fH) < 128 {
		fI = fH
		goto aK
	}
	m.StepsLeft = b - 1
	Fn1648(m, fG, 128, E)
	a = m.M
	b = m.StepsLeft
	cy = fH + -128
	if cy == 0 {
		fI = cy
		goto aK
	}
	base.MemoryCopy(m, fG, c+576, cy)
	fI = cy
aK:
	*(*int64)(unsafe.Add(a, uint32(E)+80)) = base.I64_extend_i32_u(fI)
	goto aI
en:
	jP = cw
	cx = Z - (Z+-1)&-128
	goto aJ
aC:
	if fF != 0 {
		jP = jO
		cx = fF
		goto aJ
	}
	goto aI
el:
	jN = Z & -128
	m.StepsLeft = b - 1
	Fn1648(m, a6, jN, E)
	a = m.M
	b = m.StepsLeft
	jO = a6 + jN
	fF = Z & 127
	goto aC
aL:
	aK = c + 360
	mE = *(*int64)(unsafe.Add(a, uint32(aK)+64))
	he = *(*int64)(unsafe.Add(a, uint32(aK)+80))
	o = mE + he
	*(*int64)(unsafe.Add(a, uint32(aK)+64)) = o
	mF = *(*int64)(unsafe.Add(a, uint32(aK)+72))
	if uint64(mE) <= uint64(o) {
		ak = mF
		goto ey
	}
	mG = mF + 1
	*(*int64)(unsafe.Add(a, uint32(aK)+72)) = mG
	ak = mG
ey:
	fX = c + 448
	if 111 < uint64(he) {
		goto ez
	}
	cI = 112
eA:
	j5 = base.I32_wrap_i64(he)
	j6 = cI - j5
	if j6 == 0 {
		goto eB
	}
	base.MemoryCopy(m, fX+j5, int32(9200416), j6)
eB:
	j7 = fX + cI
	mH = 43
	mI = 71776119061217280
	mJ = 27
	mK = 280375465082880
	mL = 11
	mM = 1095216660480
	mN = 5
	mO = 4278190080
	mP = 21
	mQ = 16711680
	mR = 37
	mS = 65280
	*(*int64)(unsafe.Add(a, uint32(j7+8))) = o<<(uint(mH)%64)&mI | o<<59 | o<<(uint(mJ)%64)&mK | o<<(uint(mL)%64)&mM | int64(uint64(o)>>(uint(mN)%64))&mO | int64(uint64(o)>>(uint(mP)%64))&mQ | int64(uint64(o)>>(uint(mR)%64))&mS | int64(uint64(o)>>53)&255
	mT = ak << 3
	mU = 56
	*(*int64)(unsafe.Add(a, uint32(j7))) = ak<<(uint(mH)%64)&mI | (mT|int64(uint64(o)>>61))<<(uint(mU)%64) | ak<<(uint(mJ)%64)&mK | ak<<(uint(mL)%64)&mM | int64(uint64(ak)>>(uint(mN)%64))&mO | int64(uint64(ak)>>(uint(mP)%64))&mQ | int64(uint64(ak)>>(uint(mR)%64))&mS | int64(uint64(mT)>>(uint(mU)%64))
	m.StepsLeft = b - 1
	Fn1648(m, fX, cI+16, aK)
	a = m.M
	b = m.StepsLeft
	bh = 0
eC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bh == 64 {
		goto eD
	}
	al = *(*int64)(unsafe.Add(a, uint32(aK+bh)))
	mV = 56
	mW = 65280
	mX = 40
	mY = 16711680
	mZ = 24
	m0 = 4278190080
	m1 = 8
	*(*int64)(unsafe.Add(a, uint32(d+bh))) = al<<(uint(mV)%64) | al&mW<<(uint(mX)%64) | (al&mY<<(uint(mZ)%64) | al&m0<<(uint(m1)%64)) | (int64(uint64(al)>>(uint(m1)%64))&m0 | int64(uint64(al)>>(uint(mZ)%64))&mY | (int64(uint64(al)>>(uint(mX)%64))&mW | int64(uint64(al)>>(uint(mV)%64))))
	bh = bh + 8
	goto eC
ep:
	G = c + 360
	hc = *(*int64)(unsafe.Add(a, uint32(G)+80))
	if hc == 0 {
		a8 = h
		ab = e
		goto eE
	}
	cE = c + 448
	fQ = base.I32_wrap_i64(hc)
	jY = 256 - fQ
	if uint32(jY) < uint32(e) {
		goto eF
	}
	aJ = e
eG:
	if aJ == 0 {
		goto eH
	}
	base.MemoryCopy(m, cE+fQ, h, aJ)
eH:
	hd = hc + base.I64_extend_i32_u(aJ)
	*(*int64)(unsafe.Add(a, uint32(G)+80)) = hd
	if uint64(hd) < 129 {
		goto aM
	}
	m.StepsLeft = b - 1
	Fn1648(m, cE, base.I32_wrap_i64(hd)&-128, G)
	a = m.M
	b = m.StepsLeft
	pA = *(*int64)(unsafe.Add(a, uint32(G)+80))
	mD = pA & 127
	*(*int64)(unsafe.Add(a, uint32(G)+80)) = mD
	jZ = base.I32_wrap_i64(mD)
	if jZ == 0 {
		goto aM
	}
	base.MemoryCopy(m, cE, cE+(aJ+fQ)&-128, jZ)
aM:
	a8 = h + aJ
	ab = e - aJ
eE:
	if uint32(ab) < 128 {
		j2 = a8
		fT = ab
		goto aN
	}
	if a8&7 == 0 {
		goto eI
	}
	j0 = c + 448
	cF = a8
	fR = ab
eJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(fR) < 129 {
		goto eK
	}
	fS = 128
	base.MemoryCopy(m, j0, cF, fS)
	m.StepsLeft = b - 1
	Fn1648(m, j0, fS, G)
	a = m.M
	b = m.StepsLeft
	cF = cF + fS
	fR = fR + -128
	goto eJ
er:
	aI = jR
	goto es
aO:
	goto aL
aP:
	fN = c + 448
	jX = *(*int32)(unsafe.Add(a, uint32(F)+80))
	if cC == 0 {
		goto eL
	}
	base.MemoryCopy(m, fN+jX, jW, cC)
eL:
	fO = cC + jX
	if uint32(fO) < 128 {
		fP = fO
		goto aQ
	}
	m.StepsLeft = b - 1
	Fn1648(m, fN, 128, F)
	a = m.M
	b = m.StepsLeft
	cD = fO + -128
	if cD == 0 {
		fP = cD
		goto aQ
	}
	base.MemoryCopy(m, fN, c+576, cD)
	fP = cD
aQ:
	*(*int64)(unsafe.Add(a, uint32(F)+80)) = base.I64_extend_i32_u(fP)
	goto aO
ew:
	jW = cB
	cC = aa - (aa+-1)&-128
	goto aP
aH:
	if fM != 0 {
		jW = jV
		cC = fM
		goto aP
	}
	goto aO
eu:
	jU = aa & -128
	m.StepsLeft = b - 1
	Fn1648(m, a7, jU, F)
	a = m.M
	b = m.StepsLeft
	jV = a7 + jU
	fM = aa & 127
	goto aH
eF:
	aJ = jY
	goto eG
aR:
	goto aL
aS:
	fU = c + 448
	j4 = *(*int32)(unsafe.Add(a, uint32(G)+80))
	if cG == 0 {
		goto eM
	}
	base.MemoryCopy(m, fU+j4, j3, cG)
eM:
	fV = cG + j4
	if uint32(fV) < 128 {
		fW = fV
		goto aT
	}
	m.StepsLeft = b - 1
	Fn1648(m, fU, 128, G)
	a = m.M
	b = m.StepsLeft
	cH = fV + -128
	if cH == 0 {
		fW = cH
		goto aT
	}
	base.MemoryCopy(m, fU, c+576, cH)
	fW = cH
aT:
	*(*int64)(unsafe.Add(a, uint32(G)+80)) = base.I64_extend_i32_u(fW)
	goto aR
eK:
	j3 = cF
	cG = ab - (ab+-1)&-128
	goto aS
aN:
	if fT != 0 {
		j3 = j2
		cG = fT
		goto aS
	}
	goto aR
eI:
	j1 = ab & -128
	m.StepsLeft = b - 1
	Fn1648(m, a8, j1, G)
	a = m.M
	b = m.StepsLeft
	j2 = a8 + j1
	fT = ab & 127
	goto aN
eD:
	V = V + 1
	goto dC
ez:
	cI = 240
	goto eA
dM:
	cK = l3
	goto dN
dO:
	kb = ka
	goto dP
dR:
	kd = cJ
	goto dS
dT:
	fZ = cL
	goto dU
dV:
	bi = fZ
	goto dW
dX:
	ki = kh
	goto dY
an:
	nW = int32(*(*uint8)(unsafe.Add(a, uint32(d)+43)))
	nX = int32(*(*uint8)(unsafe.Add(a, uint32(d)+22)))
	nY = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	cO = cN
	f4 = nW<<8 | nX<<16 | nY
	cP = 0
eN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	km = cM + cP
	if cP == -4 {
		goto eO
	}
	if !(km < 1) {
		nZ = int32(*(*uint8)(unsafe.Add(a, uint32(f4&63)+uint32(_consts[97]))))
		*(*uint8)(unsafe.Add(a, uint32(cO))) = uint8(nZ)
		cO = cO + 1
		f4 = int32(uint32(f4) >> 6)
		cP = cP + -1
		goto eN
	}
eO:
	n0 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	n1 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+44)))
	n2 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+23)))
	cQ = cO
	f5 = n0<<8 | n1<<16 | n2
	cR = 0
eP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kn = km + cR
	if cR == -4 {
		goto eQ
	}
	if !(kn < 1) {
		n3 = int32(*(*uint8)(unsafe.Add(a, uint32(f5&63)+uint32(_consts[97]))))
		*(*uint8)(unsafe.Add(a, uint32(cQ))) = uint8(n3)
		cQ = cQ + 1
		f5 = int32(uint32(f5) >> 6)
		cR = cR + -1
		goto eP
	}
eQ:
	n4 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+24)))
	n5 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	n6 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+45)))
	cS = kn
	cT = cQ
	f6 = n4<<8 | n5<<16 | n6
	f7 = 4
eR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if f7 == 0 {
		goto eS
	}
	if !(cS < 1) {
		ko = -1
		n7 = int32(*(*uint8)(unsafe.Add(a, uint32(f6&63)+uint32(_consts[97]))))
		*(*uint8)(unsafe.Add(a, uint32(cT))) = uint8(n7)
		cS = cS + ko
		cT = cT + 1
		f6 = int32(uint32(f6) >> 6)
		f7 = f7 + ko
		goto eR
	}
eS:
	n8 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+46)))
	n9 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+25)))
	oa = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	cU = cT
	f8 = n8<<8 | n9<<16 | oa
	cV = 0
eT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kp = cS + cV
	if cV == -4 {
		goto eU
	}
	if !(kp < 1) {
		ob = int32(*(*uint8)(unsafe.Add(a, uint32(f8&63)+uint32(_consts[97]))))
		*(*uint8)(unsafe.Add(a, uint32(cU))) = uint8(ob)
		cU = cU + 1
		f8 = int32(uint32(f8) >> 6)
		cV = cV + -1
		goto eT
	}
eU:
	oc = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	od = int32(*(*uint8)(unsafe.Add(a, uint32(d)+47)))
	oe = int32(*(*uint8)(unsafe.Add(a, uint32(d)+26)))
	cW = cU
	f9 = oc<<8 | od<<16 | oe
	cX = 0
eV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kq = kp + cX
	if cX == -4 {
		goto eW
	}
	if !(kq < 1) {
		of = int32(*(*uint8)(unsafe.Add(a, uint32(f9&63)+uint32(_consts[97]))))
		*(*uint8)(unsafe.Add(a, uint32(cW))) = uint8(of)
		cW = cW + 1
		f9 = int32(uint32(f9) >> 6)
		cX = cX + -1
		goto eV
	}
eW:
	og = int32(*(*uint8)(unsafe.Add(a, uint32(d)+27)))
	oh = int32(*(*uint8)(unsafe.Add(a, uint32(d)+6)))
	oi = int32(*(*uint8)(unsafe.Add(a, uint32(d)+48)))
	cY = kq
	cZ = cW
	ga = og<<8 | oh<<16 | oi
	gb = 4
eX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if gb == 0 {
		goto eY
	}
	if !(cY < 1) {
		kr = -1
		oj = int32(*(*uint8)(unsafe.Add(a, uint32(ga&63)+uint32(_consts[97]))))
		*(*uint8)(unsafe.Add(a, uint32(cZ))) = uint8(oj)
		cY = cY + kr
		cZ = cZ + 1
		ga = int32(uint32(ga) >> 6)
		gb = gb + kr
		goto eX
	}
eY:
	ok = int32(*(*uint8)(unsafe.Add(a, uint32(d)+49)))
	ol = int32(*(*uint8)(unsafe.Add(a, uint32(d)+28)))
	om = int32(*(*uint8)(unsafe.Add(a, uint32(d)+7)))
	c0 = cZ
	gc = ok<<8 | ol<<16 | om
	c1 = 0
eZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ks = cY + c1
	if c1 == -4 {
		goto e0
	}
	if !(ks < 1) {
		on = int32(*(*uint8)(unsafe.Add(a, uint32(gc&63)+uint32(_consts[97]))))
		*(*uint8)(unsafe.Add(a, uint32(c0))) = uint8(on)
		c0 = c0 + 1
		gc = int32(uint32(gc) >> 6)
		c1 = c1 + -1
		goto eZ
	}
e0:
	oo = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	op = int32(*(*uint8)(unsafe.Add(a, uint32(d)+50)))
	oq = int32(*(*uint8)(unsafe.Add(a, uint32(d)+29)))
	c2 = c0
	gd = oo<<8 | op<<16 | oq
	c3 = 0
e1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kt = ks + c3
	if c3 == -4 {
		goto e2
	}
	if !(kt < 1) {
		or = int32(*(*uint8)(unsafe.Add(a, uint32(gd&63)+uint32(_consts[97]))))
		*(*uint8)(unsafe.Add(a, uint32(c2))) = uint8(or)
		c2 = c2 + 1
		gd = int32(uint32(gd) >> 6)
		c3 = c3 + -1
		goto e1
	}
e2:
	os = int32(*(*uint8)(unsafe.Add(a, uint32(d)+30)))
	ot = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	ou = int32(*(*uint8)(unsafe.Add(a, uint32(d)+51)))
	c4 = kt
	c5 = c2
	ge = os<<8 | ot<<16 | ou
	gf = 4
e3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if gf == 0 {
		goto e4
	}
	if !(c4 < 1) {
		ku = -1
		ov = int32(*(*uint8)(unsafe.Add(a, uint32(ge&63)+uint32(_consts[97]))))
		*(*uint8)(unsafe.Add(a, uint32(c5))) = uint8(ov)
		c4 = c4 + ku
		c5 = c5 + 1
		ge = int32(uint32(ge) >> 6)
		gf = gf + ku
		goto e3
	}
e4:
	ow = int32(*(*uint8)(unsafe.Add(a, uint32(d)+52)))
	ox = int32(*(*uint8)(unsafe.Add(a, uint32(d)+31)))
	oy = int32(*(*uint8)(unsafe.Add(a, uint32(d)+10)))
	c6 = c5
	gg = ow<<8 | ox<<16 | oy
	c7 = 0
e5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kv = c4 + c7
	if c7 == -4 {
		goto e6
	}
	if !(kv < 1) {
		oz = int32(*(*uint8)(unsafe.Add(a, uint32(gg&63)+uint32(_consts[97]))))
		*(*uint8)(unsafe.Add(a, uint32(c6))) = uint8(oz)
		c6 = c6 + 1
		gg = int32(uint32(gg) >> 6)
		c7 = c7 + -1
		goto e5
	}
e6:
	oA = int32(*(*uint8)(unsafe.Add(a, uint32(d)+11)))
	oB = int32(*(*uint8)(unsafe.Add(a, uint32(d)+53)))
	oC = int32(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	c8 = c6
	gh = oA<<8 | oB<<16 | oC
	c9 = 0
e7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kw = kv + c9
	if c9 == -4 {
		goto e8
	}
	if !(kw < 1) {
		oD = int32(*(*uint8)(unsafe.Add(a, uint32(gh&63)+uint32(_consts[97]))))
		*(*uint8)(unsafe.Add(a, uint32(c8))) = uint8(oD)
		c8 = c8 + 1
		gh = int32(uint32(gh) >> 6)
		c9 = c9 + -1
		goto e7
	}
e8:
	oE = int32(*(*uint8)(unsafe.Add(a, uint32(d)+33)))
	oF = int32(*(*uint8)(unsafe.Add(a, uint32(d)+12)))
	oG = int32(*(*uint8)(unsafe.Add(a, uint32(d)+54)))
	da = kw
	db = c8
	gi = oE<<8 | oF<<16 | oG
	gj = 4
e9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if gj == 0 {
		goto fa
	}
	if !(da < 1) {
		kx = -1
		oH = int32(*(*uint8)(unsafe.Add(a, uint32(gi&63)+uint32(_consts[97]))))
		*(*uint8)(unsafe.Add(a, uint32(db))) = uint8(oH)
		da = da + kx
		db = db + 1
		gi = int32(uint32(gi) >> 6)
		gj = gj + kx
		goto e9
	}
fa:
	oI = int32(*(*uint8)(unsafe.Add(a, uint32(d)+55)))
	oJ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+34)))
	oK = int32(*(*uint8)(unsafe.Add(a, uint32(d)+13)))
	dc = db
	gk = oI<<8 | oJ<<16 | oK
	dd = 0
fb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ky = da + dd
	if dd == -4 {
		goto fc
	}
	if !(ky < 1) {
		oL = int32(*(*uint8)(unsafe.Add(a, uint32(gk&63)+uint32(_consts[97]))))
		*(*uint8)(unsafe.Add(a, uint32(dc))) = uint8(oL)
		dc = dc + 1
		gk = int32(uint32(gk) >> 6)
		dd = dd + -1
		goto fb
	}
fc:
	oM = int32(*(*uint8)(unsafe.Add(a, uint32(d)+14)))
	oN = int32(*(*uint8)(unsafe.Add(a, uint32(d)+56)))
	oO = int32(*(*uint8)(unsafe.Add(a, uint32(d)+35)))
	de = dc
	gl = oM<<8 | oN<<16 | oO
	df = 0
fd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kz = ky + df
	if df == -4 {
		goto fe
	}
	if !(kz < 1) {
		oP = int32(*(*uint8)(unsafe.Add(a, uint32(gl&63)+uint32(_consts[97]))))
		*(*uint8)(unsafe.Add(a, uint32(de))) = uint8(oP)
		de = de + 1
		gl = int32(uint32(gl) >> 6)
		df = df + -1
		goto fd
	}
fe:
	oQ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+36)))
	oR = int32(*(*uint8)(unsafe.Add(a, uint32(d)+15)))
	oS = int32(*(*uint8)(unsafe.Add(a, uint32(d)+57)))
	dg = kz
	dh = de
	gm = oQ<<8 | oR<<16 | oS
	gn = 4
ff:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if gn == 0 {
		goto fg
	}
	if !(dg < 1) {
		kA = -1
		oT = int32(*(*uint8)(unsafe.Add(a, uint32(gm&63)+uint32(_consts[97]))))
		*(*uint8)(unsafe.Add(a, uint32(dh))) = uint8(oT)
		dg = dg + kA
		dh = dh + 1
		gm = int32(uint32(gm) >> 6)
		gn = gn + kA
		goto ff
	}
fg:
	oU = int32(*(*uint8)(unsafe.Add(a, uint32(d)+58)))
	oV = int32(*(*uint8)(unsafe.Add(a, uint32(d)+37)))
	oW = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	di = dh
	gp = oU<<8 | oV<<16 | oW
	dj = 0
fh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kB = dg + dj
	if dj == -4 {
		goto fi
	}
	if !(kB < 1) {
		oX = int32(*(*uint8)(unsafe.Add(a, uint32(gp&63)+uint32(_consts[97]))))
		*(*uint8)(unsafe.Add(a, uint32(di))) = uint8(oX)
		di = di + 1
		gp = int32(uint32(gp) >> 6)
		dj = dj + -1
		goto fh
	}
fi:
	oY = int32(*(*uint8)(unsafe.Add(a, uint32(d)+17)))
	oZ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+59)))
	o0 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+38)))
	dk = di
	gq = oY<<8 | oZ<<16 | o0
	dl = 0
fj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kC = kB + dl
	if dl == -4 {
		goto fk
	}
	if !(kC < 1) {
		o1 = int32(*(*uint8)(unsafe.Add(a, uint32(gq&63)+uint32(_consts[97]))))
		*(*uint8)(unsafe.Add(a, uint32(dk))) = uint8(o1)
		dk = dk + 1
		gq = int32(uint32(gq) >> 6)
		dl = dl + -1
		goto fj
	}
fk:
	o2 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+39)))
	o3 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+18)))
	o4 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+60)))
	dm = kC
	dn = dk
	gr = o2<<8 | o3<<16 | o4
	gs = 4
fl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if gs == 0 {
		goto fm
	}
	if !(dm < 1) {
		kD = -1
		o5 = int32(*(*uint8)(unsafe.Add(a, uint32(gr&63)+uint32(_consts[97]))))
		*(*uint8)(unsafe.Add(a, uint32(dn))) = uint8(o5)
		dm = dm + kD
		dn = dn + 1
		gr = int32(uint32(gr) >> 6)
		gs = gs + kD
		goto fl
	}
fm:
	o6 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+61)))
	o7 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+40)))
	o8 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+19)))
	do = dn
	gt = o6<<8 | o7<<16 | o8
	dp = 0
fn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kE = dm + dp
	if dp == -4 {
		goto fo
	}
	if !(kE < 1) {
		o9 = int32(*(*uint8)(unsafe.Add(a, uint32(gt&63)+uint32(_consts[97]))))
		*(*uint8)(unsafe.Add(a, uint32(do))) = uint8(o9)
		do = do + 1
		gt = int32(uint32(gt) >> 6)
		dp = dp + -1
		goto fn
	}
fo:
	pa = int32(*(*uint8)(unsafe.Add(a, uint32(d)+20)))
	pb = int32(*(*uint8)(unsafe.Add(a, uint32(d)+62)))
	pc = int32(*(*uint8)(unsafe.Add(a, uint32(d)+41)))
	dq = do
	gu = pa<<8 | pb<<16 | pc
	dr = 0
fp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kF = kE + dr
	if dr == -4 {
		goto fq
	}
	if !(kF < 1) {
		pd = int32(*(*uint8)(unsafe.Add(a, uint32(gu&63)+uint32(_consts[97]))))
		*(*uint8)(unsafe.Add(a, uint32(dq))) = uint8(pd)
		dq = dq + 1
		gu = int32(uint32(gu) >> 6)
		dr = dr + -1
		goto fp
	}
fq:
	pe = int32(*(*uint8)(unsafe.Add(a, uint32(d)+63)))
	ds = kF
	gv = pe
	dt = 0
fr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kG = dq + dt
	if dt == 2 {
		goto fs
	}
	if !(ds < 1) {
		pf = int32(*(*uint8)(unsafe.Add(a, uint32(gv&63)+uint32(_consts[97]))))
		*(*uint8)(unsafe.Add(a, uint32(kG))) = uint8(pf)
		ds = ds + -1
		gv = int32(uint32(gv) >> 6)
		dt = dt + 1
		goto fr
	}
fs:
	kH = 0
	if kH < ds {
		goto ft
	}
	*(*int32)(unsafe.Add(a, _consts[98])) = 68
	gw = kH
fu:
	hf = 0
	*(*int64)(unsafe.Add(a, uint32(aU))) = hf
	*(*int64)(unsafe.Add(a, uint32(aU)+8)) = hf
	*(*int64)(unsafe.Add(a, uint32(aU)+16)) = hf
	*(*int64)(unsafe.Add(a, uint32(c)+416)) = 6620516959819538809
	*(*int64)(unsafe.Add(a, uint32(c)+408)) = 2270897969802886507
	*(*int64)(unsafe.Add(a, uint32(c)+400)) = -7276294671716946913
	*(*int64)(unsafe.Add(a, uint32(c)+392)) = 5840696475078001361
	*(*int64)(unsafe.Add(a, uint32(c)+384)) = -6534734903238641935
	*(*int64)(unsafe.Add(a, uint32(c)+376)) = 4354685564936845355
	*(*int64)(unsafe.Add(a, uint32(c)+368)) = -4942790177534073029
	*(*int64)(unsafe.Add(a, uint32(c)+360)) = 7640891576956012808
	aL = c + 360
	m2 = *(*int64)(unsafe.Add(a, uint32(aL)+64))
	hg = *(*int64)(unsafe.Add(a, uint32(aL)+80))
	p = m2 + hg
	*(*int64)(unsafe.Add(a, uint32(aL)+64)) = p
	m3 = *(*int64)(unsafe.Add(a, uint32(aL)+72))
	if uint64(m2) <= uint64(p) {
		am = m3
		goto fv
	}
	m4 = m3 + 1
	*(*int64)(unsafe.Add(a, uint32(aL)+72)) = m4
	am = m4
fv:
	gx = c + 448
	if 111 < uint64(hg) {
		goto fw
	}
	du = 112
fx:
	kI = base.I32_wrap_i64(hg)
	kJ = du - kI
	if kJ == 0 {
		goto fy
	}
	base.MemoryCopy(m, gx+kI, int32(9200416), kJ)
fy:
	kK = gx + du
	m5 = 43
	m6 = 71776119061217280
	m7 = 27
	m8 = 280375465082880
	m9 = 11
	na = 1095216660480
	nb = 5
	nc = 4278190080
	nd = 21
	ne = 16711680
	nf = 37
	ng = 65280
	*(*int64)(unsafe.Add(a, uint32(kK+8))) = p<<(uint(m5)%64)&m6 | p<<59 | p<<(uint(m7)%64)&m8 | p<<(uint(m9)%64)&na | int64(uint64(p)>>(uint(nb)%64))&nc | int64(uint64(p)>>(uint(nd)%64))&ne | int64(uint64(p)>>(uint(nf)%64))&ng | int64(uint64(p)>>53)&255
	nh = am << 3
	ni = 56
	*(*int64)(unsafe.Add(a, uint32(kK))) = am<<(uint(m5)%64)&m6 | (nh|int64(uint64(p)>>61))<<(uint(ni)%64) | am<<(uint(m7)%64)&m8 | am<<(uint(m9)%64)&na | int64(uint64(am)>>(uint(nb)%64))&nc | int64(uint64(am)>>(uint(nd)%64))&ne | int64(uint64(am)>>(uint(nf)%64))&ng | int64(uint64(nh)>>(uint(ni)%64))
	m.StepsLeft = b - 1
	Fn1648(m, gx, du+16, aL)
	a = m.M
	b = m.StepsLeft
	bj = 0
fz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bj == 64 {
		goto aU
	}
	an = *(*int64)(unsafe.Add(a, uint32(aL+bj)))
	nj = 56
	nk = 65280
	nl = 40
	nm = 16711680
	nn = 24
	no = 4278190080
	np = 8
	*(*int64)(unsafe.Add(a, uint32(d+bj))) = an<<(uint(nj)%64) | an&nk<<(uint(nl)%64) | (an&nm<<(uint(nn)%64) | an&no<<(uint(np)%64)) | (int64(uint64(an)>>(uint(np)%64))&no | int64(uint64(an)>>(uint(nn)%64))&nm | (int64(uint64(an)>>(uint(nl)%64))&nk | int64(uint64(an)>>(uint(nj)%64))))
	bj = bj + 8
	goto fz
ft:
	pg = 0
	*(*uint8)(unsafe.Add(a, uint32(kG))) = uint8(pg)
	gw = l2
	goto fu
aU:
	base.MemoryFill(m, a0, int32(0), int32(64))
	if e == 0 {
		goto fA
	}
	base.MemoryFill(m, h, int32(0), e)
fA:
	if f == 0 {
		goto fB
	}
	base.MemoryFill(m, a2, int32(0), f)
fB:
	base.MemoryFill(m, c+360, int32(0), int32(344))
	base.MemoryFill(m, c+16, int32(0), int32(344))
	if dQ == 0 {
		goto aV
	}
	if e == 0 {
		goto aV
	}
	base.MemoryFill(m, dQ, int32(0), e)
aV:
	if dT == 0 {
		goto aW
	}
	if f == 0 {
		goto aW
	}
	base.MemoryFill(m, dT, int32(0), f)
aW:
	if base.B2i32(dR == 0)|hR != 0 {
		goto fC
	}
	m.StepsLeft = b - 1
	Fn5416(m, dR)
	a = m.M
	b = m.StepsLeft
	ph = m.ExcPending
	if ph != 0 {
		goto a
	}
fC:
	if hS != 0 {
		goto aX
	}
	if dU == 0 {
		goto aX
	}
	m.StepsLeft = b - 1
	Fn5416(m, dU)
	a = m.M
	b = m.StepsLeft
	pi = m.ExcPending
	if pi != 0 {
		goto a
	}
aX:
	if uint32(e) < 32769 {
		gy = gw
		goto e
	}
	m.StepsLeft = b - 1
	Fn5416(m, h)
	a = m.M
	b = m.StepsLeft
	pj = m.ExcPending
	if pj != 0 {
		goto a
	}
	gy = gw
	goto e
fw:
	du = 240
	goto fx
	goto aU
}
func Fn2704(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, ct, fT, fU, i, aR, cu, aS, cv, fV, aT, cw, fW, cx, fX, cy int32
	var cz, cA, s, e, fY, cB, aU, fZ, d, k, f0, R, aV, S, aW, l int32
	var aX, cC, aY, cD, f1, aZ, f2, cE, f3, cF, cG, cH, cI, f4, a0, cJ int32
	var a1, cK, f5, a2, f6, cL, f7, cM, cN, cO, f8, cP, f9, ga, gb, gc int32
	var gd, T, ge, gf, cQ, gg, cR, cS, U, gh, gi, cT, gj, cU, gk, gl int32
	var z, A, t, c, f, q, gm, V, gn, cV, gp, cW, gq, gr, gs, a3 int32
	var cX, B, gt, gu, cY, cZ, c0, a4, c1, a5, c2, gv, am, gw, c3, gx int32
	var c4, c5, c6, gy, an, a6, ao, c7, a7, c8, c9, da, ap, db, n, a8 int32
	var W, r, dc, u, gz, gA, gB, gC, gD, gE, gF, gG, H, gH, dd, a9 int32
	var gI, de, ba, gJ, df, bb, gK, dg, bc, gL, dh, bd, gM, di, dj, gN int32
	var be, dk, gO, dl, dm, aq, gP, bf, gQ, gR, bg, dn, do, gS, bh, gT int32
	var dp, dq, bi, I, bj, bk, ar, bl, gU, gV, dr, ds, dt, du, as, at int32
	var gW, gX, gY, dv, dw, dx, gZ, g0, dy, au, bm, dz, g, C, g1, X int32
	var g2, g3, dA, g4, bn, dB, g5, bo, dC, D, g6, g7, dD, g8, dE, J int32
	var dF, dG, bp, dH, bq, dI, g9, av, ha, dJ, hb, dK, dL, dM, hc, dN int32
	var hd, br, dO, dP, dQ, bs, K, bt, bu, aw, bv, he, hf, dR, dS, dT int32
	var dU, ax, ay, hg, hh, hi, dV, dW, dX, dY, dZ, d0, hj, bw, hk, d1 int32
	var d2, hl, hm, hn, bx, ho, d3, d4, by, L, bz, bA, az, bB, hp, hq int32
	var d5, d6, d7, d8, aA, aB, hr, hs, ht, d9, bC, ea, eb, ec, v, hu int32
	var bD, aC, ed, ee, ef, bE, bF, bG, hv, hw, eg, eh, ei, bH, ej, hx int32
	var ek, el, em, en, bI, bJ, bK, hy, hz, eo, ep, eq, bL, hA, er, es int32
	var hB, hC, hD, E, et, hE, hF, bM, bN, hG, eu, bO, ev, aD, aE, hH int32
	var ew, hI, hJ, ex, bP, ey, bQ, aF, hK, ez, bR, bS, eA, o, j, Y int32
	var eB, w, hL, hM, hN, hO, hP, hQ, hR, hS, N, hT, eC, bT, hU, eD int32
	var bU, hV, eE, bV, hW, eF, bW, hX, eG, bX, hY, eH, eI, hZ, bY, eJ int32
	var h0, eK, eL, aG, h1, bZ, h2, h3, aH, h4, eM, eN, Z, x, h5, eO int32
	var aa, eP, eQ, eR, h6, aI, h7, b0, eS, b1, ab, b2, b3, b4, h8, h9 int32
	var eT, eU, eV, aJ, aK, ia, ib, ic, id, F, eW, ie, ig, b5, b6, ih int32
	var eX, b7, eY, aL, aM, ii, eZ, ij, ik, e0, b8, e1, b9, e2, il, im int32
	var ca, ac, cb, e3, cc, e4, in, cd, io, e5, ip, e6, e7, e8, iq, ad int32
	var e9, ce, ae, ir, fa, is, aN, it, af, iu, iv, fb, iw, fc, fd, fe int32
	var ff, cf, O, fg, ix, iy, cg, P, fh, iz, Q, iA, iB, y, fi, iC int32
	var fj, aO, fk, fl, ch, h, fm, ag, iD, fn, ci, p, cj, fo, fp, iE int32
	var iF, fq, ck, iG, ah, fr, fs, ft, aP, fu, cl, aQ, fv, cm, fw, iH int32
	var fx, iI, fy, fz, cn, fA, fB, fC, co, iJ, fD, iK, fE, fF, fG, cp int32
	var fH, fI, iL, ai, iM, iN, iO, fJ, iP, fK, cq, aj, iQ, iR, fL, iS int32
	var fM, cr, ak, iT, iU, fN, iV, fO, iW, fP, cs, iX, iY, iZ, al, i0 int32
	var i1, fQ, i2, fR, fS int32
	_, _, _ = hC, hE, ie
	G = 0
	if l5 != 0 {
		goto aj
	}
	ct = 11248304
ak:
	fT = *(*int32)(unsafe.Add(a, uint32(ct)))
	fU = *(*int32)(unsafe.Add(a, uint32(fT)+12))
	if fU == 0 {
		goto al
	}
	if l5 != 0 {
		goto am
	}
	i = 936
an:
	aR = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[99])))
	if aR == 0 {
		aT = l1
		goto ao
	}
	cu = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	aS = cu + l1
	if l5 != 0 {
		goto ap
	}
	cv = 940
aq:
	fV = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[99])))
	if uint32(aS) < uint32(fV) {
		cy = aS
		cz = aR
		cA = cu
		goto ar
	}
	aT = aS
ao:
	if l5 != 0 {
		goto as
	}
	cw = 11248280
at:
	m.StepsLeft = b - 1
	Fn5447(m, cw, aT)
	a = m.M
	b = m.StepsLeft
	fW = m.ExcPending
	if fW != 0 {
		goto a
	}
	cx = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[99])))
	fX = *(*int32)(unsafe.Add(a, uint32(cx)+12))
	cy = aT
	cz = cx
	cA = fX
ar:
	if l1 == 0 {
		goto au
	}
	base.MemoryCopy(m, cz+cA+16, l0, l1)
au:
	if l5 != 0 {
		goto av
	}
	s = 912
aw:
	if l5 != 0 {
		goto ax
	}
	e = 11248256
ay:
	fY = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(fY)+12)) = cy
	cB = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[99])))
	aU = cB + 16
	fZ = *(*int32)(unsafe.Add(a, uint32(cB)+12))
	d = aU + fZ
	if l5 != 0 {
		goto az
	}
	k = 976
aA:
	f0 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[99])))
	switch f0 {
	case 0:
		goto aB
	case 1:
		goto aC
	case 2:
		goto aD
	case 3:
		goto aE
	case 4:
		goto aF
	case 5:
		goto aG
	default:
	}
	z = 0
	A = G
f:
	t = z
	c = aU
	f = A
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	switch t {
	case 0:
		goto aH
	case 1:
		goto aI
	case 2:
		goto aJ
	case 3:
		goto aK
	case 4:
		goto aL
	case 5:
		goto aM
	default:
	}
	if d-f < 2 {
		goto h
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	it = int32(*(*uint8)(unsafe.Add(a, uint32(aN)+uint32(_consts[100]))))
	if it&32 == 0 {
		goto aN
	}
	af = f + 1
aO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(d) <= uint32(af) {
		goto h
	}
	iu = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	iv = int32(*(*uint8)(unsafe.Add(a, uint32(iu)+uint32(_consts[100]))))
	if iv&32 != 0 {
		af = af + 1
		goto aO
	}
	fS = 0
	fb = af + fS
	m.StepsLeft = b - 1
	Fn2706(m, e, f, fb, fS, 32)
	a = m.M
	b = m.StepsLeft
	iw = m.ExcPending
	if iw != 0 {
		goto a
	}
	y = fb
e:
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[99]))) = 2
	fl = y
aP:
	t = 3
	c = fl
	goto d
aG:
	z = 6
	A = aU
	goto f
aF:
	z = 5
	A = G
	goto f
aE:
	z = 4
	A = G
	goto f
aD:
	z = 3
	A = G
	goto f
aC:
	z = 2
	A = G
	goto f
aB:
	z = 1
	A = G
	goto f
al:
	if l5 != 0 {
		goto aQ
	}
	R = 936
aR:
	aV = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[99])))
	if aV == 0 {
		goto w
	}
	S = *(*int32)(unsafe.Add(a, uint32(aV)+12))
	if S == 0 {
		goto w
	}
	if l5 != 0 {
		goto aS
	}
	aW = 11248288
aT:
	if l5 != 0 {
		goto aU
	}
	l = 944
aV:
	aX = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[99])))
	if aX == 0 {
		aZ = S
		goto aW
	}
	cC = *(*int32)(unsafe.Add(a, uint32(aX)+12))
	aY = cC + S
	if l5 != 0 {
		goto aX
	}
	cD = 948
aY:
	f1 = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[99])))
	if uint32(aY) < uint32(f1) {
		cF = cC
		cG = aX
		cH = aY
		goto aZ
	}
	aZ = aY
aW:
	m.StepsLeft = b - 1
	Fn5447(m, aW, aZ)
	a = m.M
	b = m.StepsLeft
	f2 = m.ExcPending
	if f2 != 0 {
		goto a
	}
	cE = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[99])))
	f3 = *(*int32)(unsafe.Add(a, uint32(cE)+12))
	cF = f3
	cG = cE
	cH = aZ
aZ:
	if S == 0 {
		goto a0
	}
	cI = 16
	base.MemoryCopy(m, cG+cF+cI, aV+cI, S)
a0:
	f4 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(f4)+12)) = cH
	a0 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[99])))
	if a0 == 0 {
		a2 = l1
		goto a1
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(a0)+12))
	a1 = cJ + l1
	if l5 != 0 {
		goto a2
	}
	cK = 948
a3:
	f5 = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[99])))
	if uint32(a1) < uint32(f5) {
		cM = a1
		cN = a0
		cO = cJ
		goto a4
	}
	a2 = a1
a1:
	m.StepsLeft = b - 1
	Fn5447(m, aW, a2)
	a = m.M
	b = m.StepsLeft
	f6 = m.ExcPending
	if f6 != 0 {
		goto a
	}
	cL = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[99])))
	f7 = *(*int32)(unsafe.Add(a, uint32(cL)+12))
	cM = a2
	cN = cL
	cO = f7
a4:
	if l1 == 0 {
		goto a5
	}
	base.MemoryCopy(m, cN+cO+16, l0, l1)
a5:
	f8 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(f8)+12)) = cM
	cP = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[99])))
	f9 = *(*int32)(unsafe.Add(a, uint32(cP)+12))
	m.StepsLeft = b - 1
	ga = Fn5426(m, cP+16, f9)
	a = m.M
	b = m.StepsLeft
	gb = m.ExcPending
	if gb != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = ga
	gc = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[99])))
	gd = *(*int32)(unsafe.Add(a, uint32(gc)+12))
	*(*int32)(unsafe.Add(a, uint32(l3))) = gd + l1
	T = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[99])))
	if T == 0 {
		goto a6
	}
	ge = int32(*(*uint8)(unsafe.Add(a, uint32(T)+4)))
	if ge&64 != 0 {
		goto x
	}
	gf = *(*int32)(unsafe.Add(a, uint32(T)))
	cQ = gf + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cQ
	if cQ != 0 {
		goto x
	}
	m.StepsLeft = b - 1
	Fn5416(m, T)
	a = m.M
	b = m.StepsLeft
	gg = m.ExcPending
	if gg != 0 {
		goto a
	}
x:
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[99]))) = 0
a6:
	if l5 != 0 {
		goto a7
	}
	cR = 940
a8:
	cS = 0
	*(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[99]))) = cS
	U = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[99])))
	if U == cS {
		goto a9
	}
	gh = int32(*(*uint8)(unsafe.Add(a, uint32(U)+4)))
	if gh&64 != 0 {
		goto y
	}
	gi = *(*int32)(unsafe.Add(a, uint32(U)))
	cT = gi + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cT
	if cT != 0 {
		goto y
	}
	m.StepsLeft = b - 1
	Fn5416(m, U)
	a = m.M
	b = m.StepsLeft
	gj = m.ExcPending
	if gj != 0 {
		goto a
	}
y:
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[99]))) = 0
a9:
	if l5 != 0 {
		goto ba
	}
	cU = 948
bb:
	*(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[99]))) = 0
	m.StepsLeft = b
	return
aj:
	ct = 11248168
	goto ak
am:
	i = 800
	goto an
ap:
	cv = 804
	goto aq
as:
	cw = 11248144
	goto at
a:
	m.StepsLeft = b
	return
av:
	s = 776
	goto aw
ax:
	e = 11248120
	goto ay
az:
	k = 840
	goto aA
w:
	*(*int32)(unsafe.Add(a, uint32(l3))) = l1
	m.StepsLeft = b - 1
	gk = Fn5426(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	gl = m.ExcPending
	if gl != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = gk
	m.StepsLeft = b
	return
aQ:
	R = 800
	goto aR
aS:
	aW = 11248152
	goto aT
aU:
	l = 808
	goto aV
aX:
	cD = 812
	goto aY
a2:
	cK = 812
	goto a3
a7:
	cR = 804
	goto a8
ba:
	cU = 812
	goto bb
b:
	fm = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[99])))
	if uint32(d) < uint32(h) {
		goto bc
	}
	ag = d - h
bd:
	if ag == 0 {
		fn = fm
		goto be
	}
	if ag == 0 {
		goto bf
	}
	base.MemoryCopy(m, fm+16, h, ag)
bf:
	iD = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[99])))
	fn = iD
be:
	*(*int32)(unsafe.Add(a, uint32(fn)+12)) = ag
	if l5 != 0 {
		goto bg
	}
	ci = 11248288
bh:
	if l5 != 0 {
		goto bi
	}
	p = 944
bj:
	cj = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[99])))
	if cj == 0 {
		goto bk
	}
	fo = *(*int32)(unsafe.Add(a, uint32(cj)+12))
	ah = fo
	fr = cj
	fs = fo
bl:
	ft = 0
	*(*uint8)(unsafe.Add(a, uint32(fr+fs)+16)) = uint8(ft)
	aP = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[99])))
	if l4&12 == ft {
		fP = ah
		cs = aP
		goto bm
	}
	fu = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[99])))
	cl = fu + 16
	aQ = *(*int32)(unsafe.Add(a, uint32(fu)+12))
	if aP == 0 {
		fy = ah
		fz = cl
		cn = aQ
		goto z
	}
	fv = *(*int32)(unsafe.Add(a, uint32(aP)+12))
	cm = fv + aQ
	if l5 != 0 {
		goto bn
	}
	fw = 948
bo:
	iH = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[99])))
	if uint32(cm) < uint32(iH) {
		fE = ah
		fF = cl
		fG = aP
		cp = aQ
		fH = fv
		fI = cm
		goto bp
	}
	fA = ah
	fB = cl
	fC = aQ
	co = cm
bq:
	m.StepsLeft = b - 1
	Fn5447(m, ci, co)
	a = m.M
	b = m.StepsLeft
	iJ = m.ExcPending
	if iJ != 0 {
		goto a
	}
	fD = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[99])))
	iK = *(*int32)(unsafe.Add(a, uint32(fD)+12))
	fE = fA
	fF = fB
	fG = fD
	cp = fC
	fH = iK
	fI = co
bp:
	if cp == 0 {
		goto br
	}
	base.MemoryCopy(m, fG+fH+16, fF, cp)
br:
	iL = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(iL)+12)) = fI
	ai = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[99])))
	iM = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	iN = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+4)))
	if iN&64 != 0 {
		goto A
	}
	iO = *(*int32)(unsafe.Add(a, uint32(ai)))
	fJ = iO + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = fJ
	if fJ != 0 {
		goto A
	}
	m.StepsLeft = b - 1
	Fn5416(m, ai)
	a = m.M
	b = m.StepsLeft
	iP = m.ExcPending
	if iP != 0 {
		goto a
	}
A:
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[99]))) = 0
	if l5 != 0 {
		goto bs
	}
	fK = 940
bt:
	*(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[99]))) = 0
	if l5 != 0 {
		goto bu
	}
	cq = 928
bv:
	aj = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[99])))
	if aj == 0 {
		goto bw
	}
	iQ = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+4)))
	if iQ&64 != 0 {
		goto B
	}
	iR = *(*int32)(unsafe.Add(a, uint32(aj)))
	fL = iR + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = fL
	if fL != 0 {
		goto B
	}
	m.StepsLeft = b - 1
	Fn5416(m, aj)
	a = m.M
	b = m.StepsLeft
	iS = m.ExcPending
	if iS != 0 {
		goto a
	}
B:
	*(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[99]))) = 0
bw:
	if l5 != 0 {
		goto bx
	}
	fM = 932
by:
	*(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[99]))) = 0
	if l5 != 0 {
		goto bz
	}
	cr = 984
bA:
	ak = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[99])))
	if ak == 0 {
		goto bB
	}
	iT = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+4)))
	if iT&64 != 0 {
		goto C
	}
	iU = *(*int32)(unsafe.Add(a, uint32(ak)))
	fN = iU + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = fN
	if fN != 0 {
		goto C
	}
	m.StepsLeft = b - 1
	Fn5416(m, ak)
	a = m.M
	b = m.StepsLeft
	iV = m.ExcPending
	if iV != 0 {
		goto a
	}
C:
	*(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[99]))) = 0
bB:
	if l5 != 0 {
		goto bC
	}
	fO = 988
bD:
	*(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[99]))) = 0
	iW = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[99])))
	fP = iM + fE
	cs = iW
bm:
	iX = *(*int32)(unsafe.Add(a, uint32(cs)+12))
	m.StepsLeft = b - 1
	iY = Fn5426(m, cs+16, iX)
	a = m.M
	b = m.StepsLeft
	iZ = m.ExcPending
	if iZ != 0 {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[99])))
	if al == 0 {
		goto bE
	}
	i0 = int32(*(*uint8)(unsafe.Add(a, uint32(al)+4)))
	if i0&64 != 0 {
		goto D
	}
	i1 = *(*int32)(unsafe.Add(a, uint32(al)))
	fQ = i1 + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = fQ
	if fQ != 0 {
		goto D
	}
	m.StepsLeft = b - 1
	Fn5416(m, al)
	a = m.M
	b = m.StepsLeft
	i2 = m.ExcPending
	if i2 != 0 {
		goto a
	}
D:
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[99]))) = 0
bE:
	if l5 != 0 {
		goto bF
	}
	fR = 948
bG:
	*(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[99]))) = 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = iY
	*(*int32)(unsafe.Add(a, uint32(l3))) = fP
	m.StepsLeft = b
	return
h:
	h = f
	goto b
k:
	t = 0
	c = ch
	goto d
bH:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	t = 1
	c = fk
	goto d
F:
	switch fj + -3 {
	default:
		fk = aO
		goto E
	case 1, 3, 4, 5:
		goto bH
	case 2:
		fl = aO
		goto aP
	case 6:
		ch = aO
		goto k
	}
bI:
	fi = c + 1
	m.StepsLeft = b - 1
	Fn2705(m, e, c, fi)
	a = m.M
	b = m.StepsLeft
	iC = m.ExcPending
	if iC != 0 {
		goto a
	}
	fj = 9
	aO = fi
	goto F
l:
	ae = ce + 1
bJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(d) <= uint32(ae) {
		h = c
		goto b
	}
	ir = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	if ir == 32 {
		ae = ae + 1
		goto bJ
	}
	fa = ae + 0
	m.StepsLeft = b - 1
	Fn2705(m, e, c, fa)
	a = m.M
	b = m.StepsLeft
	is = m.ExcPending
	if is != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[99]))) = 5
	t = 6
	f = fa
	goto d
bK:
	if dZ != 32 {
		y = c
		goto e
	}
	ad = c + 2
bL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(d) <= uint32(ad) {
		h = c
		goto b
	}
	e9 = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	if e9 == 32 {
		ad = ad + 1
		goto bL
	}
	if e9 != 61 {
		y = c
		goto e
	}
	ce = ad + 0
	goto l
G:
	d2 = d1 + 1
	m.StepsLeft = b - 1
	Fn2705(m, e, g, d2)
	a = m.M
	b = m.StepsLeft
	hl = m.ExcPending
	if hl != 0 {
		goto a
	}
	hm = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[99])))
	hn = *(*int32)(unsafe.Add(a, uint32(hm)+12))
	if hn == 0 {
		goto c
	}
	bx = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[99])))
	ho = *(*int32)(unsafe.Add(a, uint32(bx)+12))
	if ho != 4 {
		goto c
	}
	d3 = 8461290
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(bx+16))))
	if d4 == 0 {
		d8 = d3
		goto bM
	}
	by = bx + 17
	L = d3
	bz = 3
	bA = d4
bN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	az = bA & 255
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if bB == 0 {
		aA = L
		aB = az
		goto m
	}
	if bz == 0 {
		aA = L
		aB = az
		goto m
	}
	if bA&255 == bB {
		goto bO
	}
	m.StepsLeft = b - 1
	hp = Fn7086(m, az)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	hq = Fn7086(m, bB)
	a = m.M
	b = m.StepsLeft
	if hp != hq {
		aA = L
		aB = az
		goto m
	}
bO:
	d5 = 1
	d6 = L + d5
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(by))))
	if d7 != 0 {
		by = by + d5
		L = d6
		bz = bz + -1
		bA = d7
		goto bN
	}
	d8 = d6
bM:
	aA = d8
	aB = 0
m:
	m.StepsLeft = b - 1
	hr = Fn7086(m, aB)
	a = m.M
	b = m.StepsLeft
	hs = int32(*(*uint8)(unsafe.Add(a, uint32(aA))))
	m.StepsLeft = b - 1
	ht = Fn7086(m, hs)
	a = m.M
	b = m.StepsLeft
	if hr-ht != 0 {
		goto c
	}
	if l5 != 0 {
		goto bP
	}
	d9 = 11248328
bQ:
	bC = *(*int32)(unsafe.Add(a, uint32(d9)))
	if bC == 0 {
		goto i
	}
	ea = *(*int32)(unsafe.Add(a, uint32(bC)+12))
	if ea == 0 {
		goto i
	}
	if l5 != 0 {
		goto bR
	}
	eb = 11248324
bS:
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	m.StepsLeft = b - 1
	v = Fn271(m, bC+16, ea)
	a = m.M
	b = m.StepsLeft
	hu = m.ExcPending
	if hu != 0 {
		goto a
	}
	if v == 0 {
		goto c
	}
	if ec != 0 {
		goto bT
	}
	bD = 1004
bU:
	aC = *(*int32)(unsafe.Add(a, uint32(v)))
	if aC == 0 {
		goto n
	}
	ed = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	if ed != 4 {
		ek = aC
		el = ed
		goto bV
	}
	ee = aC + 16
	ef = 8446967
	if ee != ef {
		goto bW
	}
	bH = 0
H:
	if bH == 0 {
		goto n
	}
	ej = *(*int32)(unsafe.Add(a, uint32(v)))
	hx = *(*int32)(unsafe.Add(a, uint32(ej)+12))
	ek = ej
	el = hx
bV:
	if el != 5 {
		goto bX
	}
	em = ek + 16
	en = 8418514
	if em != en {
		goto bY
	}
	bL = 0
I:
	if bL == 0 {
		goto n
	}
bX:
	m.StepsLeft = b - 1
	Fn270(m, v)
	a = m.M
	b = m.StepsLeft
	hA = m.ExcPending
	if hA != 0 {
		goto a
	}
c:
	ch = d2
	goto k
J:
	m.StepsLeft = b - 1
	Fn2705(m, e, g, bw)
	a = m.M
	b = m.StepsLeft
	hk = m.ExcPending
	if hk != 0 {
		goto a
	}
	ch = bw
	goto k
bZ:
	d0 = g + 1
	hj = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if hj == 62 {
		d1 = d0
		goto G
	}
	bw = d0
	goto J
o:
	bw = g + 1
	goto J
K:
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[99]))) = 3
	t = 4
	c = g
	goto d
b0:
	if 26 <= uint32((C+-97)&255) {
		goto o
	}
	goto K
aM:
	if d-c < 2 {
		h = c
		goto b
	}
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if dY == 61 {
		ce = c
		goto l
	}
	if dY != 32 {
		y = c
		goto e
	}
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if dZ != 61 {
		goto bK
	}
	ce = c + 1
	goto l
aL:
	if uint32(d) <= uint32(c) {
		h = c
		goto b
	}
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if uint32(bn) < 65 {
		goto b1
	}
	if uint32(bn) < 91 {
		goto L
	}
	if uint32((bn+-97)&255) <= 25 {
		goto L
	}
b1:
	dB = c + 1
	m.StepsLeft = b - 1
	Fn2705(m, e, c, dB)
	a = m.M
	b = m.StepsLeft
	g5 = m.ExcPending
	if g5 != 0 {
		goto a
	}
	y = dB
	goto e
aK:
	if l5 != 0 {
		goto b2
	}
	au = 944
b3:
	if l5 != 0 {
		goto b4
	}
	bm = 952
b5:
	if l5 != 0 {
		goto b6
	}
	dz = 11248288
b7:
	g = c
b8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if d-g < 2 {
		h = g
		goto b
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	g1 = int32(*(*int8)(unsafe.Add(a, uint32(C)+uint32(_consts[101]))))
	if -1 < g1 {
		goto b9
	}
	X = g + 1
ca:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(d) <= uint32(X) {
		h = g
		goto b
	}
	g2 = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	g3 = int32(*(*int8)(unsafe.Add(a, uint32(g2)+uint32(_consts[101]))))
	if g3 <= -1 {
		X = X + 1
		goto ca
	}
	dA = X + 0
	m.StepsLeft = b - 1
	Fn2705(m, e, g, dA)
	a = m.M
	b = m.StepsLeft
	g4 = m.ExcPending
	if g4 != 0 {
		goto a
	}
	g = dA
	goto b8
aJ:
	if uint32(d) <= uint32(c) {
		h = c
		goto b
	}
	gr = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	gs = int32(*(*int8)(unsafe.Add(a, uint32(gr)+uint32(_consts[102]))))
	if -1 < gs {
		goto bI
	}
	a3 = 0
cb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cX = c + a3 + 1
	if uint32(d) <= uint32(cX) {
		h = c
		goto b
	}
	B = a3 + 1
	gt = int32(*(*uint8)(unsafe.Add(a, uint32(cX))))
	gu = int32(*(*int8)(unsafe.Add(a, uint32(gt)+uint32(_consts[102]))))
	if gu < 0 {
		a3 = B
		goto cb
	}
	cY = c + B
	cZ = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[99])))
	if cZ == 0 {
		am = B
		goto M
	}
	c0 = 0
	*(*int32)(unsafe.Add(a, uint32(cZ)+12)) = c0
	a4 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[99])))
	if a4 == c0 {
		am = B
		goto M
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(a4)+12))
	a5 = c1 + B
	if l5 != 0 {
		goto cc
	}
	c2 = 916
cd:
	gv = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[99])))
	if uint32(a5) < uint32(gv) {
		c4 = a5
		c5 = a4
		c6 = c1
		goto ce
	}
	am = a5
M:
	m.StepsLeft = b - 1
	Fn5447(m, e, am)
	a = m.M
	b = m.StepsLeft
	gw = m.ExcPending
	if gw != 0 {
		goto a
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[99])))
	gx = *(*int32)(unsafe.Add(a, uint32(c3)+12))
	c4 = am
	c5 = c3
	c6 = gx
ce:
	if B == 0 {
		goto cf
	}
	base.MemoryCopy(m, c5+c6+16, c, B)
cf:
	gy = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(gy)+12)) = c4
	an = 16
cg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[99])))
	ao = *(*int32)(unsafe.Add(a, uint32(a6)+12))
	if uint32(ao) <= uint32(an+-16) {
		goto ch
	}
	c7 = a6 + an
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(c7))))
	if uint32(a7+-65) < 26 {
		goto ci
	}
	c8 = a7
cj:
	*(*uint8)(unsafe.Add(a, uint32(c7))) = uint8(c8)
	an = an + 1
	goto cg
aI:
	q = c
ck:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(d) <= uint32(q) {
		h = q
		goto b
	}
	gm = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if gm == 60 {
		goto cl
	}
	V = q + 1
cm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(d) <= uint32(V) {
		h = q
		goto b
	}
	gn = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if gn != 60 {
		V = V + 1
		goto cm
	}
	cV = V + 0
	m.StepsLeft = b - 1
	Fn2705(m, e, q, cV)
	a = m.M
	b = m.StepsLeft
	gp = m.ExcPending
	if gp != 0 {
		goto a
	}
	q = cV
	goto ck
aH:
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[99]))) = 0
	fk = c
	goto E
cl:
	cW = q + 1
	m.StepsLeft = b - 1
	Fn2705(m, e, q, cW)
	a = m.M
	b = m.StepsLeft
	gq = m.ExcPending
	if gq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[99]))) = 1
	t = 2
	c = cW
	goto d
cc:
	c2 = 780
	goto cd
ch:
	if l5 != 0 {
		goto cn
	}
	c9 = 1000
co:
	da = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[99])))
	ap = a6 + 16
	db = 0
	n = 5381
	a8 = db
	W = db
cp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = ap + a8
	dc = ao + W
	if uint32(dc) < 8 {
		goto cq
	}
	u = 33
	gz = int32(*(*int8)(unsafe.Add(a, uint32(r))))
	gA = int32(*(*int8)(unsafe.Add(a, uint32(r+1))))
	gB = int32(*(*int8)(unsafe.Add(a, uint32(r+2))))
	gC = int32(*(*int8)(unsafe.Add(a, uint32(r+3))))
	gD = int32(*(*int8)(unsafe.Add(a, uint32(r+4))))
	gE = int32(*(*int8)(unsafe.Add(a, uint32(r+5))))
	gF = int32(*(*int8)(unsafe.Add(a, uint32(r+6))))
	gG = int32(*(*int8)(unsafe.Add(a, uint32(r+7))))
	n = (((((((n*u+gz)*u+gA)*u+gB)*u+gC)*u+gD)*u+gE)*u+gF)*u + gG
	a8 = a8 + 8
	W = W + -8
	goto cp
ci:
	c8 = a7 | 32
	goto cj
N:
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[99]))) = dx
	m.StepsLeft = b - 1
	Fn2705(m, e, c, cY)
	a = m.M
	b = m.StepsLeft
	gZ = m.ExcPending
	if gZ != 0 {
		goto a
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[99])))
	if g0 != 0 {
		goto cr
	}
	dy = 3
cs:
	fj = dy
	aO = cY
	goto F
ct:
	if l5 != 0 {
		goto cu
	}
	do = 972
cv:
	gS = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[99]))) = gS
	bh = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[99])))
	gT = *(*int32)(unsafe.Add(a, uint32(bh)+12))
	if gT != 4 {
		goto O
	}
	dp = 8461290
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(bh+16))))
	if dq == 0 {
		du = dp
		goto cw
	}
	bi = bh + 17
	I = dp
	bj = 3
	bk = dq
cx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ar = bk & 255
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if bl == 0 {
		as = I
		at = ar
		goto p
	}
	if bj == 0 {
		as = I
		at = ar
		goto p
	}
	if bk&255 == bl {
		goto cy
	}
	m.StepsLeft = b - 1
	gU = Fn7086(m, ar)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	gV = Fn7086(m, bl)
	a = m.M
	b = m.StepsLeft
	if gU != gV {
		as = I
		at = ar
		goto p
	}
cy:
	dr = 1
	ds = I + dr
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(bi))))
	if dt != 0 {
		bi = bi + dr
		I = ds
		bj = bj + -1
		bk = dt
		goto cx
	}
	du = ds
cw:
	as = du
	at = 0
p:
	m.StepsLeft = b - 1
	gW = Fn7086(m, at)
	a = m.M
	b = m.StepsLeft
	gX = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	m.StepsLeft = b - 1
	gY = Fn7086(m, gX)
	a = m.M
	b = m.StepsLeft
	if gW-gY != 0 {
		goto O
	}
	if l5 != 0 {
		goto cz
	}
	dv = 992
cA:
	*(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[99]))) = 1
cB:
	dx = 2
	goto N
cn:
	c9 = 864
	goto co
cC:
	if bg != 0 {
		goto ct
	}
	if l5 != 0 {
		goto cD
	}
	dn = 972
cE:
	*(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[99]))) = 0
	dx = 0
	goto N
cq:
	H = ap - W
	switch dc {
	default:
		be = n
	case 1:
		goto cF
	case 2:
		dh = n
		bd = H
		goto P
	case 3:
		goto cG
	case 4:
		df = n
		bb = H
		goto Q
	case 5:
		goto cH
	case 6:
		dd = n
		a9 = H
		goto R
	case 7:
		goto cI
	}
cJ:
	dk = *(*int32)(unsafe.Add(a, uint32(da)+16))
	gO = *(*int32)(unsafe.Add(a, uint32(da)+12))
	dl = dk + (gO|be)<<2
cK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	if dm != -1 {
		goto cL
	}
	bg = 0
cM:
	goto cC
S:
	gN = int32(*(*int8)(unsafe.Add(a, uint32(dj))))
	be = di*33 + gN
	goto cJ
P:
	gM = int32(*(*int8)(unsafe.Add(a, uint32(bd))))
	di = dh*33 + gM
	dj = bd + 1
	goto S
T:
	gL = int32(*(*int8)(unsafe.Add(a, uint32(bc))))
	dh = dg*33 + gL
	bd = bc + 1
	goto P
Q:
	gK = int32(*(*int8)(unsafe.Add(a, uint32(bb))))
	dg = df*33 + gK
	bc = bb + 1
	goto T
U:
	gJ = int32(*(*int8)(unsafe.Add(a, uint32(ba))))
	df = de*33 + gJ
	bb = ba + 1
	goto Q
R:
	gI = int32(*(*int8)(unsafe.Add(a, uint32(a9))))
	de = dd*33 + gI
	ba = a9 + 1
	goto U
cI:
	gH = int32(*(*int8)(unsafe.Add(a, uint32(r))))
	dd = n*33 + gH
	a9 = ap - W + 1
	goto R
cF:
	di = n
	dj = H
	goto S
cG:
	dg = n
	bc = H
	goto T
cH:
	de = n
	ba = H
	goto U
cL:
	aq = dk + dm
	gP = *(*int32)(unsafe.Add(a, uint32(aq)+16))
	if gP != be|-2147483648 {
		goto q
	}
	bf = *(*int32)(unsafe.Add(a, uint32(aq)+20))
	if bf == 0 {
		goto q
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(bf)+12))
	if gQ != ao {
		goto q
	}
	m.StepsLeft = b - 1
	gR = Fn7207(m, bf+16, ap, ao)
	a = m.M
	b = m.StepsLeft
	if gR == 0 {
		bg = aq
		goto cM
	}
q:
	dl = aq + 12
	goto cK
cD:
	dn = 836
	goto cE
cu:
	do = 836
	goto cv
O:
	if l5 != 0 {
		goto cN
	}
	dw = 992
cO:
	*(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[99]))) = 0
	goto cB
cz:
	dv = 856
	goto cA
cN:
	dw = 856
	goto cO
cr:
	dy = 5
	goto cs
b2:
	au = 808
	goto b3
b4:
	bm = 816
	goto b5
b6:
	dz = 11248152
	goto b7
b9:
	if 62 < uint32(C) {
		goto cP
	}
	if C == 47 {
		goto bZ
	}
	if C != 62 {
		goto o
	}
	d1 = g
	goto G
cP:
	if 90 < uint32(C) {
		goto b0
	}
	if uint32(C) <= 64 {
		goto o
	}
	goto K
L:
	bo = 0
cQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dC = c + bo + 1
	if uint32(d) <= uint32(dC) {
		h = c
		goto b
	}
	D = bo + 1
	g6 = int32(*(*uint8)(unsafe.Add(a, uint32(dC))))
	g7 = int32(*(*int8)(unsafe.Add(a, uint32(g6)+uint32(_consts[103]))))
	if g7 < 0 {
		bo = D
		goto cQ
	}
	dD = c + D
	m.StepsLeft = b - 1
	Fn2705(m, e, c, dD)
	a = m.M
	b = m.StepsLeft
	g8 = m.ExcPending
	if g8 != 0 {
		goto a
	}
	if l5 != 0 {
		goto cR
	}
	dE = 11248264
cS:
	if l5 != 0 {
		goto cT
	}
	J = 920
cU:
	dF = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[99])))
	if dF == 0 {
		av = D
		goto V
	}
	dG = 0
	*(*int32)(unsafe.Add(a, uint32(dF)+12)) = dG
	bp = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[99])))
	if bp == dG {
		av = D
		goto V
	}
	dH = *(*int32)(unsafe.Add(a, uint32(bp)+12))
	bq = dH + D
	if l5 != 0 {
		goto cV
	}
	dI = 924
cW:
	g9 = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[99])))
	if uint32(bq) < uint32(g9) {
		dK = bq
		dL = bp
		dM = dH
		goto cX
	}
	av = bq
V:
	m.StepsLeft = b - 1
	Fn5447(m, dE, av)
	a = m.M
	b = m.StepsLeft
	ha = m.ExcPending
	if ha != 0 {
		goto a
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[99])))
	hb = *(*int32)(unsafe.Add(a, uint32(dJ)+12))
	dK = av
	dL = dJ
	dM = hb
cX:
	if D == 0 {
		goto cY
	}
	base.MemoryCopy(m, dL+dM+16, c, D)
cY:
	hc = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(hc)+12)) = dK
	if l5 != 0 {
		goto cZ
	}
	dN = 992
c0:
	hd = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[99])))
	if hd != 1 {
		goto c1
	}
	br = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[99])))
	dO = 8453056
	dP = *(*int32)(unsafe.Add(a, uint32(br)+12))
	if dP != 0 {
		goto c2
	}
	dV = 0
c3:
	if dV == 0 {
		dW = 1
		goto c4
	}
c1:
	dW = 0
c4:
	if l5 != 0 {
		goto c5
	}
	dX = 996
c6:
	*(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[99]))) = dW
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[99]))) = 4
	t = 5
	c = dD
	goto d
cR:
	dE = 11248128
	goto cS
cT:
	J = 784
	goto cU
cV:
	dI = 788
	goto cW
cZ:
	dN = 856
	goto c0
c2:
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(br+16))))
	if dQ == 0 {
		dU = dO
		goto c7
	}
	bs = br + 17
	K = dO
	bt = dP + -1
	bu = dQ
c8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aw = bu & 255
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if bv == 0 {
		ax = K
		ay = aw
		goto r
	}
	if bt == 0 {
		ax = K
		ay = aw
		goto r
	}
	if bu&255 == bv {
		goto c9
	}
	m.StepsLeft = b - 1
	he = Fn7086(m, aw)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	hf = Fn7086(m, bv)
	a = m.M
	b = m.StepsLeft
	if he != hf {
		ax = K
		ay = aw
		goto r
	}
c9:
	dR = 1
	dS = K + dR
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(bs))))
	if dT != 0 {
		bs = bs + dR
		K = dS
		bt = bt + -1
		bu = dT
		goto c8
	}
	dU = dS
c7:
	ax = dU
	ay = 0
r:
	m.StepsLeft = b - 1
	hg = Fn7086(m, ay)
	a = m.M
	b = m.StepsLeft
	hh = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	m.StepsLeft = b - 1
	hi = Fn7086(m, hh)
	a = m.M
	b = m.StepsLeft
	dV = hg - hi
	goto c3
c5:
	dX = 860
	goto c6
i:
	ca = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[99])))
	if ca == 0 {
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(ca)+12))
	if ac == 0 {
		goto c
	}
	cb = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[99])))
	if cb == 0 {
		cd = ac
		goto da
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(cb)+12))
	cc = e3 + ac
	if l5 != 0 {
		goto db
	}
	e4 = 948
dc:
	in = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[99])))
	if uint32(cc) < uint32(in) {
		e6 = cc
		e7 = e3
		e8 = cb
		goto dd
	}
	cd = cc
da:
	m.StepsLeft = b - 1
	Fn5447(m, dz, cd)
	a = m.M
	b = m.StepsLeft
	io = m.ExcPending
	if io != 0 {
		goto a
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[99])))
	ip = *(*int32)(unsafe.Add(a, uint32(e5)+12))
	e6 = cd
	e7 = ip
	e8 = e5
dd:
	if ac == 0 {
		goto de
	}
	base.MemoryCopy(m, e8+e7+16, ca+16, ac)
de:
	iq = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(iq)+12)) = e6
	goto c
bP:
	d9 = 11248192
	goto bQ
bR:
	eb = 11248188
	goto bS
bT:
	bD = 868
	goto bU
n:
	er = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if er == 0 {
		goto W
	}
	if ec != 0 {
		goto df
	}
	es = 1028
dg:
	hB = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[99])))
	if hB != 0 {
		goto g
	}
	hC = 11252608
	hD = *(*int32)(unsafe.Add(a, _consts[8]))
	E = *(*int32)(unsafe.Add(a, uint32(hD)+288))
	et = *(*int32)(unsafe.Add(a, uint32(E)+8))
	if et != 0 {
		bM = et
		goto dh
	}
	m.StepsLeft = b - 1
	hE = Fn5285(m, E)
	a = m.M
	b = m.StepsLeft
	hF = *(*int32)(unsafe.Add(a, uint32(E)+8))
	bM = hF
dh:
	bN = *(*int32)(unsafe.Add(a, _consts[104]))
	hG = *(*int32)(unsafe.Add(a, _consts[105]))
	eu = *(*int32)(unsafe.Add(a, uint32(bN+(hG|bM)<<2)))
	if eu == -1 {
		goto X
	}
	bO = bN + eu
	ev = *(*int32)(unsafe.Add(a, uint32(bO)+20))
	if ev == E {
		bQ = bO
		goto Y
	}
	aD = bO
	aE = ev
di:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hH = *(*int32)(unsafe.Add(a, uint32(aD)+16))
	if hH != bM {
		goto s
	}
	if aE == 0 {
		goto s
	}
	ew = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	hI = *(*int32)(unsafe.Add(a, uint32(E)+12))
	if ew != hI {
		goto s
	}
	m.StepsLeft = b - 1
	hJ = Fn7207(m, aE+16, E+16, ew)
	a = m.M
	b = m.StepsLeft
	if hJ == 0 {
		bQ = aD
		goto Y
	}
s:
	ex = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	if ex == -1 {
		goto X
	}
	bP = bN + ex
	ey = *(*int32)(unsafe.Add(a, uint32(bP)+20))
	if ey != E {
		aD = bP
		aE = ey
		goto di
	}
	bQ = bP
Y:
	aF = bQ
dj:
	if aF == 0 {
		goto g
	}
	hK = int32(*(*uint8)(unsafe.Add(a, uint32(aF)+8)))
	if hK != 7 {
		goto g
	}
	ez = *(*int32)(unsafe.Add(a, uint32(aF)))
	bR = 8520324
	bS = 9
	eA = 0
	o = 5381
	j = eA
	Y = eA
dk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eB = bS + Y
	if uint32(eB) < 8 {
		goto dl
	}
	w = 33
	hL = int32(*(*int8)(unsafe.Add(a, uint32(j)+uint32(_consts[106]))))
	hM = int32(*(*int8)(unsafe.Add(a, uint32(j)+uint32(_consts[107]))))
	hN = int32(*(*int8)(unsafe.Add(a, uint32(j)+uint32(_consts[108]))))
	hO = int32(*(*int8)(unsafe.Add(a, uint32(j)+uint32(_consts[109]))))
	hP = int32(*(*int8)(unsafe.Add(a, uint32(j)+uint32(_consts[110]))))
	hQ = int32(*(*int8)(unsafe.Add(a, uint32(j)+uint32(_consts[111]))))
	hR = int32(*(*int8)(unsafe.Add(a, uint32(j)+uint32(_consts[112]))))
	hS = int32(*(*int8)(unsafe.Add(a, uint32(j)+uint32(_consts[113]))))
	o = (((((((o*w+hL)*w+hM)*w+hN)*w+hO)*w+hP)*w+hQ)*w+hR)*w + hS
	j = j + 8
	Y = Y + -8
	goto dk
bW:
	bE = ee
	bF = ef
	bG = 4
dm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bG == 0 {
		goto dn
	}
	hv = int32(*(*uint8)(unsafe.Add(a, uint32(bF))))
	hw = int32(*(*uint8)(unsafe.Add(a, uint32(bE))))
	eg = 1
	eh = int32(*(*uint8)(unsafe.Add(a, uint32(hw)+uint32(_consts[114]))))
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(hv)+uint32(_consts[114]))))
	if eh == ei {
		bE = bE + eg
		bF = bF + eg
		bG = bG + -1
		goto dm
	}
	bH = eh - ei
	goto H
dn:
	bH = 0
	goto H
bY:
	bI = em
	bJ = en
	bK = 5
do:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bK == 0 {
		goto dp
	}
	hy = int32(*(*uint8)(unsafe.Add(a, uint32(bJ))))
	hz = int32(*(*uint8)(unsafe.Add(a, uint32(bI))))
	eo = 1
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(hz)+uint32(_consts[114]))))
	eq = int32(*(*uint8)(unsafe.Add(a, uint32(hy)+uint32(_consts[114]))))
	if ep == eq {
		bI = bI + eo
		bJ = bJ + eo
		bK = bK + -1
		goto do
	}
	bL = ep - eq
	goto I
dp:
	bL = 0
	goto I
W:
	m.StepsLeft = b - 1
	Fn270(m, v)
	a = m.M
	b = m.StepsLeft
	im = m.ExcPending
	if im != 0 {
		goto a
	}
	goto i
g:
	F = *(*int32)(unsafe.Add(a, uint32(v)+12))
	eW = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if eW != 0 {
		b5 = eW
		goto dq
	}
	m.StepsLeft = b - 1
	ie = Fn5285(m, F)
	a = m.M
	b = m.StepsLeft
	ig = *(*int32)(unsafe.Add(a, uint32(F)+8))
	b5 = ig
dq:
	b6 = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[115])))
	ih = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[116])))
	eX = *(*int32)(unsafe.Add(a, uint32(b6+(ih|b5)<<2)))
	if eX == -1 {
		goto Z
	}
	b7 = b6 + eX
	eY = *(*int32)(unsafe.Add(a, uint32(b7)+20))
	if eY == F {
		b9 = b7
		goto aa
	}
	aL = b7
	aM = eY
dr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ii = *(*int32)(unsafe.Add(a, uint32(aL)+16))
	if ii != b5 {
		goto t
	}
	if aM == 0 {
		goto t
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	ij = *(*int32)(unsafe.Add(a, uint32(F)+12))
	if eZ != ij {
		goto t
	}
	m.StepsLeft = b - 1
	ik = Fn7207(m, aM+16, F+16, eZ)
	a = m.M
	b = m.StepsLeft
	if ik == 0 {
		b9 = aL
		goto aa
	}
t:
	e0 = *(*int32)(unsafe.Add(a, uint32(aL)+12))
	if e0 == -1 {
		goto Z
	}
	b8 = b6 + e0
	e1 = *(*int32)(unsafe.Add(a, uint32(b8)+20))
	if e1 != F {
		aL = b8
		aM = e1
		goto dr
	}
	b9 = b8
aa:
	e2 = b9
ds:
	m.StepsLeft = b - 1
	Fn270(m, v)
	a = m.M
	b = m.StepsLeft
	il = m.ExcPending
	if il != 0 {
		goto a
	}
	if e2 == 0 {
		goto c
	}
	goto i
df:
	es = 892
	goto dg
X:
	aF = 0
	goto dj
dt:
	if aH == 0 {
		goto g
	}
	h4 = int32(*(*uint8)(unsafe.Add(a, uint32(aH)+8)))
	if h4 != 6 {
		goto g
	}
	eM = er + 16
	eN = *(*int32)(unsafe.Add(a, uint32(aH)))
	Z = *(*int32)(unsafe.Add(a, uint32(eN)+12))
	m.StepsLeft = b - 1
	x = Fn5415(m, Z&-8+24)
	a = m.M
	b = m.StepsLeft
	h5 = m.ExcPending
	if h5 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = Z
	eO = 0
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = eO
	*(*int64)(unsafe.Add(a, uint32(x))) = 94489280513
	aa = x + 16
	if Z == eO {
		goto du
	}
	base.MemoryCopy(m, aa, eN+16, Z)
du:
	eP = 0
	*(*uint8)(unsafe.Add(a, uint32(aa+Z))) = uint8(eP)
	eQ = 58
	m.StepsLeft = b - 1
	eR = Fn7212(m, aa, eQ)
	a = m.M
	b = m.StepsLeft
	h6 = int32(*(*uint8)(unsafe.Add(a, uint32(eR))))
	if h6 == eQ {
		goto dv
	}
	aI = eP
dw:
	if aI == 0 {
		goto dx
	}
	h7 = 0
	*(*uint8)(unsafe.Add(a, uint32(aI))) = uint8(h7)
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = aI - aa
dx:
	b0 = 0
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	if eS == b0 {
		aJ = eM
		aK = b0
		goto u
	}
	b1 = x + 17
	ab = eM
	b2 = eS
dy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b3 = b2 & 255
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if b4 != 0 {
		goto dz
	}
	aJ = ab
	aK = b3
u:
	m.StepsLeft = b - 1
	ia = Fn7086(m, aK)
	a = m.M
	b = m.StepsLeft
	ib = int32(*(*uint8)(unsafe.Add(a, uint32(aJ))))
	m.StepsLeft = b - 1
	ic = Fn7086(m, ib)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(x))) = 0
	m.StepsLeft = b - 1
	Fn5416(m, x)
	a = m.M
	b = m.StepsLeft
	id = m.ExcPending
	if id != 0 {
		goto a
	}
	if ia-ic == 0 {
		goto W
	}
	goto g
dl:
	N = bR - Y
	switch eB {
	default:
		bY = o
	case 1:
		goto dA
	case 2:
		eG = o
		bX = N
		goto ab
	case 3:
		goto dB
	case 4:
		eE = o
		bV = N
		goto ac
	case 5:
		goto dC
	case 6:
		eC = o
		bT = N
		goto ad
	case 7:
		goto dD
	}
dE:
	eJ = *(*int32)(unsafe.Add(a, uint32(ez)+16))
	h0 = *(*int32)(unsafe.Add(a, uint32(ez)+12))
	eK = eJ + (h0|bY)<<2
dF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	if eL != -1 {
		goto dG
	}
	aH = 0
dH:
	goto dt
ae:
	hZ = int32(*(*int8)(unsafe.Add(a, uint32(eI))))
	bY = eH*33 + hZ
	goto dE
ab:
	hY = int32(*(*int8)(unsafe.Add(a, uint32(bX))))
	eH = eG*33 + hY
	eI = bX + 1
	goto ae
af:
	hX = int32(*(*int8)(unsafe.Add(a, uint32(bW))))
	eG = eF*33 + hX
	bX = bW + 1
	goto ab
ac:
	hW = int32(*(*int8)(unsafe.Add(a, uint32(bV))))
	eF = eE*33 + hW
	bW = bV + 1
	goto af
ag:
	hV = int32(*(*int8)(unsafe.Add(a, uint32(bU))))
	eE = eD*33 + hV
	bV = bU + 1
	goto ac
ad:
	hU = int32(*(*int8)(unsafe.Add(a, uint32(bT))))
	eD = eC*33 + hU
	bU = bT + 1
	goto ag
dD:
	hT = int32(*(*int8)(unsafe.Add(a, uint32(j)+uint32(_consts[106]))))
	eC = o*33 + hT
	bT = bR - Y + 1
	goto ad
dA:
	eH = o
	eI = N
	goto ae
dB:
	eF = o
	bW = N
	goto af
dC:
	eD = o
	bU = N
	goto ag
dG:
	aG = eJ + eL
	h1 = *(*int32)(unsafe.Add(a, uint32(aG)+16))
	if h1 != bY|-2147483648 {
		goto v
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(aG)+20))
	if bZ == 0 {
		goto v
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(bZ)+12))
	if h2 != bS {
		goto v
	}
	m.StepsLeft = b - 1
	h3 = Fn7207(m, bZ+16, bR, bS)
	a = m.M
	b = m.StepsLeft
	if h3 == 0 {
		aH = aG
		goto dH
	}
v:
	eK = aG + 12
	goto dF
dv:
	aI = eR
	goto dw
dI:
	aJ = eU
	aK = b0
	goto u
dz:
	if b2&255 == b4 {
		goto dJ
	}
	m.StepsLeft = b - 1
	h8 = Fn7086(m, b3)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	h9 = Fn7086(m, b4)
	a = m.M
	b = m.StepsLeft
	if h8 != h9 {
		aJ = ab
		aK = b3
		goto u
	}
dJ:
	eT = 1
	eU = ab + eT
	eV = int32(*(*uint8)(unsafe.Add(a, uint32(b1))))
	if eV != 0 {
		b1 = b1 + eT
		ab = eU
		b2 = eV
		goto dy
	}
	goto dI
Z:
	e2 = 0
	goto ds
db:
	e4 = 812
	goto dc
aN:
	if uint32(aN) < 33 {
		goto dK
	}
	if uint32(aN) < 35 {
		goto dL
	}
	if uint32(aN) < 40 {
		goto dM
	}
dK:
	Q = f + 1
j:
	m.StepsLeft = b - 1
	Fn2705(m, e, f, Q)
	a = m.M
	b = m.StepsLeft
	iA = m.ExcPending
	if iA != 0 {
		goto a
	}
	y = Q
	goto e
dN:
	m.StepsLeft = b - 1
	Fn2706(m, e, f, P, 1, 39)
	a = m.M
	b = m.StepsLeft
	iB = m.ExcPending
	if iB != 0 {
		goto a
	}
	y = P
	goto e
dO:
	cg = ff
	P = f + 2
dP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fh = cg & 255
	if fh == 39 {
		goto ah
	}
	if fh == 62 {
		goto ah
	}
	if uint32(d) <= uint32(P) {
		goto h
	}
	iz = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	cg = iz
	P = P + 1
	goto dP
dQ:
	cf = fd
	O = f + 2
dR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fg = cf & 255
	if fg == 34 {
		goto ai
	}
	if fg == 62 {
		goto ai
	}
	if uint32(d) <= uint32(O) {
		goto h
	}
	ix = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	cf = ix
	O = O + 1
	goto dR
dM:
	fe = f + 1
	ff = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if ff == 62 {
		Q = fe
		goto j
	}
	goto dO
dL:
	fc = f + 1
	fd = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if fd == 62 {
		Q = fc
		goto j
	}
	goto dQ
ai:
	if 34 < uint32(cf&255) {
		Q = fc
		goto j
	}
	m.StepsLeft = b - 1
	Fn2706(m, e, f, O, 1, 34)
	a = m.M
	b = m.StepsLeft
	iy = m.ExcPending
	if iy != 0 {
		goto a
	}
	y = O
	goto e
ah:
	if uint32(cg&255) <= 39 {
		goto dN
	}
	Q = fe
	goto j
bc:
	ag = 0
	goto bd
bg:
	ci = 11248152
	goto bh
z:
	fA = fy
	fB = fz
	fC = cn
	co = cn
	goto bq
dS:
	fx = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[99])))
	iI = *(*int32)(unsafe.Add(a, uint32(fx)+12))
	fy = 0
	fz = fx + 16
	cn = iI
	goto z
bk:
	fp = 0
	m.StepsLeft = b - 1
	Fn5447(m, ci, fp)
	a = m.M
	b = m.StepsLeft
	iE = m.ExcPending
	if iE != 0 {
		goto a
	}
	iF = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[99])))
	fq = 0
	*(*int32)(unsafe.Add(a, uint32(iF)+12)) = fq
	ck = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[99])))
	if ck == fq {
		goto dS
	}
	iG = *(*int32)(unsafe.Add(a, uint32(ck)+12))
	ah = fp
	fr = ck
	fs = iG
	goto bl
bi:
	p = 808
	goto bj
bn:
	fw = 812
	goto bo
bs:
	fK = 804
	goto bt
bu:
	cq = 792
	goto bv
bx:
	fM = 796
	goto by
bz:
	cr = 848
	goto bA
bC:
	fO = 852
	goto bD
bF:
	fR = 812
	goto bG
}
func Fn3398(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var dr, hq, y, aZ, a0, hr, hs, z, A, c, B, C, D, p, q, r int32
	var a1, s, ab, e, ht, hu, ds, ac, ad, dt, hv, d, a2, hw, a3, hx int32
	var a4, hy, hz, a5, du, hA, a6, dv, ae, a7, dw, dx, hB, a8, hC, hD int32
	var af, dy, a9, dz, dA, hE, ba, bb, dB, ag, hF, hG, dC, hH, dD, dE int32
	var dF, ah, hI, hJ, hK, dG, hL, hM, hN, E, bc, hO, dH, dI, bd, dJ int32
	var ai, aj, hP, dK, hQ, hR, dL, be, dM, bf, ak, hS, hT, bg, dN, bh int32
	var hU, bi, hV, dO, hW, bj, dP, dQ, dR, hX, hY, hZ, F, bk, h0, dS int32
	var dT, bl, dU, al, am, h1, dV, h2, h3, dW, bm, dX, bn, an, h4, h5 int32
	var dY, h6, G, dZ, ao, bo, d0, bp, h7, bq, h8, d1, h9, br, d2, d3 int32
	var d4, d5, ap, ia, ib, ic, d6, id, bs, d7, aq, bt, d8, d9, ie, bu int32
	var ig, ih, ar, ea, bv, eb, ec, ii, bw, bx, ed, H, ij, ik, ee, il int32
	var ef, eg, eh, by, im, in, ei, io, ej, ek, el, ip, iq, ir, is, bz int32
	var em, bA, it, bB, iu, en, iv, bC, eo, ep, bD, iw, bE, bF, ix, h int32
	var eq, iy, iz, bG, bH, iA, er, bI, es, as, at, iB, et, iC, iD, eu int32
	var bJ, ev, bK, au, iE, iF, iG, iH, bL, ew, bM, iI, bN, iJ, ex, iK int32
	var bO, ey, ez, eA, iL, iM, I, i, iN, av, iO, aw, iP, ax, iQ, bP int32
	var t, eB, eC, eD, eE, bQ, eF, eG, eH, bR, eI, eJ, iR, J, K, bS int32
	var eK, bT, iS, bU, iT, eL, iU, eM, eN, eO, iV, eP, eQ, iW, j, eR int32
	var iX, iY, bV, bW, iZ, eS, bX, eT, ay, az, i0, eU, i1, i2, eV, bY int32
	var eW, bZ, aA, i3, i4, i5, i6, b0, eX, b1, i7, b2, i8, eY, i9, b3 int32
	var eZ, e0, e1, ja, jb, L, k, jc, aB, jd, aC, je, aD, jf, b4, u int32
	var e2, e3, e4, e5, b5, e6, e7, e8, b6, e9, fa, jg, N, O, b7, fb int32
	var b8, jh, b9, ji, fc, jj, fd, fe, ff, jk, fg, fh, jl, l, fi, jm int32
	var jn, ca, cb, jo, fj, cc, fk, aE, aF, jp, fl, jq, jr, fm, cd, fn int32
	var ce, aG, js, jt, ju, fo, jv, cf, fp, cg, jw, ch, jx, fq, jy, ci int32
	var fr, fs, ft, jz, jA, P, n, jB, aH, jC, aI, jD, aJ, jE, cj, v int32
	var fu, fv, fw, fx, ck, fy, fz, fA, cl, fB, fC, jF, Q, R, cm, fD int32
	var cn, jG, co, jH, fE, jI, fF, fG, fH, jJ, cp, cq, cr, jK, fI, fJ int32
	var cs, jL, ct, jM, jN, fK, cu, jO, jP, jQ, S, cv, jR, fL, fM, cw int32
	var fN, aK, aL, jS, fO, jT, jU, fP, cx, fQ, cy, aM, jV, jW, fR, cz int32
	var jX, jY, cA, fS, g, jZ, j0, T, fT, fU, aN, cB, fV, cC, j1, cD int32
	var j2, fW, j3, aO, fX, fY, fZ, f0, cE, j4, j5, f1, j6, f2, f3, j7 int32
	var j8, j9, f4, ka, U, kb, kc, kd, cF, f5, cG, ke, cH, kf, f6, kg int32
	var f7, f8, f9, kh, ki, kj, cI, ga, cJ, kk, cK, kl, gb, km, gc, gd int32
	var V, ge, kn, ko, cL, gf, aP, cM, gg, gh, kp, cN, kq, kr, aQ, gi int32
	var cO, gj, gk, ks, cP, cQ, gl, W, kt, ku, gm, kv, gn, gp, gq, cR int32
	var kw, kx, gr, ky, gs, gt, kz, kA, cS, gu, cT, kB, cU, kC, gv, kD int32
	var gw, gx, gy, gz, kE, kF, kG, kH, gA, kI, kJ, f, kK, cV, gB, cW int32
	var kL, cX, kM, gC, kN, gD, aR, gE, gF, kO, kP, kQ, gG, o, kR, aS int32
	var kS, aT, kT, aU, kU, cY, w, gH, gI, gJ, gK, cZ, gL, gM, gN, c0 int32
	var gO, gP, kV, X, aV, Y, kW, kX, gQ, kY, gR, gS, gT, c1, kZ, k0 int32
	var gU, k1, gV, gW, gX, k2, k3, k4, k5, k6, k7, gY, k8, c2, gZ, k9 int32
	var c3, la, g0, c4, c5, lb, c6, lc, g1, ld, g2, g3, g4, le, lf, c7 int32
	var c8, c9, da, db, dc, dd, de, df, dg, dh, di, x, lg, dj, lh, dk int32
	var li, lj, g5, Z, lk, g6, g7, g8, dl, aW, g9, ha, ll, dm, lm, ln int32
	var hb, aX, dn, hc, hd, lo, do, dp, aa, lp, lq, he, lr, hf, hg, hh int32
	var aY, ls, lt, hi, lu, hj, hk, hl, lv, lw, lx, hm, ly, hn, ho, lz int32
	var lA, dq, lB, hp int32
	var lC, lD, lE, lF, lG, lH, lI, lJ, lK, lL int64
	_, _, _, _, _, _, _, _, _, _, _, _, _ = hX, ip, iw, iy, iL, iX, ja, jm, jz, kn, kE, k2, lv
	dr = 0
	hq = m.G0
	y = hq - 96
	m.G0 = y
	*(*int64)(unsafe.Add(a, uint32(y)+56)) = 0
	aZ = y + 94
	a0 = y + 95
	hr = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	hs = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	z = l0
	A = l1
	c = y
	B = aZ
	C = aZ
	D = aZ
	p = a0
	q = a0
	r = a0
	a1 = hr
	s = hs
	ab = dr
	e = dr
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if a1 == 0 {
		goto K
	}
	ht = int32(*(*uint8)(unsafe.Add(a, uint32(z)+8)))
	if ht&4 == 0 {
		goto L
	}
	ds = ab
	ac = ab + 1
	ad = s + 16
M:
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(s)+8)))
	if dt == 7 {
		goto N
	}
	if dt == 0 {
		c7 = z
		c8 = A
		c9 = c
		da = B
		db = C
		dc = D
		dd = p
		de = q
		df = r
		dg = e
		dh = ac
		di = ad
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ds
	m.StepsLeft = b - 1
	Fn5342(m, 2, 8397376, c)
	a = m.M
	b = m.StepsLeft
	hv = m.ExcPending
	if hv != 0 {
		goto a
	}
	c7 = z
	c8 = A
	c9 = c
	da = B
	db = C
	dc = D
	dd = p
	de = q
	df = r
	dg = e
	dh = ac
	di = ad
r:
	z = c7
	A = c8
	c = c9
	B = da
	C = db
	D = dc
	p = dd
	q = de
	r = df
	a1 = a1 + -1
	s = di
	ab = dh
	e = dg
	goto J
K:
	x = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if A == 0 {
		goto O
	}
	if x != 0 {
		goto P
	}
	dk = 1
Q:
	m.StepsLeft = b - 1
	Fn5447(m, c+56, dk)
	a = m.M
	b = m.StepsLeft
	li = m.ExcPending
	if li != 0 {
		goto a
	}
	lj = *(*int32)(unsafe.Add(a, uint32(c)+56))
	g5 = lj
	Z = dk
R:
	lk = 35
	*(*uint8)(unsafe.Add(a, uint32(g5+Z+15))) = uint8(lk)
	g6 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(g6)+12)) = Z
	g7 = c + 95
	if -1 < e {
		goto S
	}
	g8 = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+95)) = uint8(g8)
	dl = c + 94
	aW = g8 - e
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g9 = 10
	ha = base.I32_div_u_s(aW, g9)
	ll = aW - ha*g9 | 48
	*(*uint8)(unsafe.Add(a, uint32(dl))) = uint8(ll)
	dm = dl + -1
	if 9 < uint32(aW) {
		dl = dm
		aW = ha
		goto T
	}
	lm = 45
	*(*uint8)(unsafe.Add(a, uint32(dm))) = uint8(lm)
	do = dm
U:
	dp = g7 - do
	aa = dp + Z
	lp = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if uint32(aa) < uint32(lp) {
		hf = Z
		hg = g6
		goto V
	}
	m.StepsLeft = b - 1
	Fn5447(m, c+56, aa)
	a = m.M
	b = m.StepsLeft
	lq = m.ExcPending
	if lq != 0 {
		goto a
	}
	he = *(*int32)(unsafe.Add(a, uint32(c)+56))
	lr = *(*int32)(unsafe.Add(a, uint32(he)+12))
	hf = lr
	hg = he
V:
	if dp == 0 {
		goto W
	}
	base.MemoryCopy(m, hg+hf+16, do, dp)
W:
	hh = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(hh)+12)) = aa
	aY = aa + 7
	ls = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if uint32(aY) < uint32(ls) {
		hj = hh
		hk = aa
		goto X
	}
	m.StepsLeft = b - 1
	Fn5447(m, c+56, aY)
	a = m.M
	b = m.StepsLeft
	lt = m.ExcPending
	if lt != 0 {
		goto a
	}
	hi = *(*int32)(unsafe.Add(a, uint32(c)+56))
	lu = *(*int32)(unsafe.Add(a, uint32(hi)+12))
	hj = hi
	hk = lu
X:
	hl = hj + hk
	lv = 0
	lw = *(*int32)(unsafe.Add(a, _consts[117]))
	*(*int32)(unsafe.Add(a, uint32(hl)+19)) = lw
	lx = *(*int32)(unsafe.Add(a, _consts[118]))
	*(*int32)(unsafe.Add(a, uint32(hl)+16)) = lx
	hm = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(hm)+12)) = aY
	hn = hm
	ho = aY
Y:
	lz = 0
	*(*uint8)(unsafe.Add(a, uint32(hn+ho)+16)) = uint8(lz)
	lA = *(*int32)(unsafe.Add(a, uint32(c)+56))
	dq = lA
Z:
	lB = *(*int32)(unsafe.Add(a, _consts[119]))
	m.G0 = c + 96
	if dq != 0 {
		goto aa
	}
	hp = lB
ab:
	m.StepsLeft = b
	return hp
L:
	hu = *(*int32)(unsafe.Add(a, uint32(s)+16))
	ds = hu
	ac = ab
	ad = s + 24
	goto M
N:
	d = *(*int32)(unsafe.Add(a, uint32(s)))
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if a2 == 0 {
		a4 = 1
		goto ac
	}
	hw = *(*int32)(unsafe.Add(a, uint32(a2)+12))
	a3 = hw + 1
	hx = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if uint32(a3) < uint32(hx) {
		a5 = a3
		du = a2
		goto ad
	}
	a4 = a3
ac:
	m.StepsLeft = b - 1
	Fn5447(m, c+56, a4)
	a = m.M
	b = m.StepsLeft
	hy = m.ExcPending
	if hy != 0 {
		goto a
	}
	hz = *(*int32)(unsafe.Add(a, uint32(c)+56))
	a5 = a4
	du = hz
ad:
	hA = 35
	*(*uint8)(unsafe.Add(a, uint32(du+a5+15))) = uint8(hA)
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(a6)+12)) = a5
	if -1 < e {
		goto ae
	}
	dv = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+95)) = uint8(dv)
	ae = dv - e
	a7 = D
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dw = 10
	dx = base.I32_div_u_s(ae, dw)
	hB = ae - dx*dw | 48
	*(*uint8)(unsafe.Add(a, uint32(a7))) = uint8(hB)
	a8 = a7 + -1
	if 9 < uint32(ae) {
		ae = dx
		a7 = a8
		goto af
	}
	hC = 45
	*(*uint8)(unsafe.Add(a, uint32(a8))) = uint8(hC)
	ba = a8
ag:
	bb = r - ba
	dB = *(*int32)(unsafe.Add(a, uint32(a6)+12))
	ag = bb + dB
	hF = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if uint32(ag) < uint32(hF) {
		dD = a6
		dE = dB
		goto ah
	}
	m.StepsLeft = b - 1
	Fn5447(m, c+56, ag)
	a = m.M
	b = m.StepsLeft
	hG = m.ExcPending
	if hG != 0 {
		goto a
	}
	dC = *(*int32)(unsafe.Add(a, uint32(c)+56))
	hH = *(*int32)(unsafe.Add(a, uint32(dC)+12))
	dD = dC
	dE = hH
ah:
	if bb == 0 {
		goto ai
	}
	base.MemoryCopy(m, dD+dE+16, ba, bb)
ai:
	dF = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(dF)+12)) = ag
	ah = ag + 1
	hI = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if uint32(ah) < uint32(hI) {
		dG = dF
		goto aj
	}
	m.StepsLeft = b - 1
	Fn5447(m, c+56, ah)
	a = m.M
	b = m.StepsLeft
	hJ = m.ExcPending
	if hJ != 0 {
		goto a
	}
	hK = *(*int32)(unsafe.Add(a, uint32(c)+56))
	dG = hK
aj:
	hL = 32
	*(*uint8)(unsafe.Add(a, uint32(dG+ah+15))) = uint8(hL)
	hM = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(hM)+12)) = ah
	hN = *(*int32)(unsafe.Add(a, _consts[8]))
	E = *(*int32)(unsafe.Add(a, uint32(hN)))
	bc = *(*int32)(unsafe.Add(a, uint32(d)+16))
	hO = *(*int32)(unsafe.Add(a, uint32(d)+12))
	dH = *(*int32)(unsafe.Add(a, uint32(E)+8))
	dI = *(*int32)(unsafe.Add(a, uint32(bc+(hO|dH)<<2)))
	if dI == -1 {
		goto s
	}
	bd = bc + dI
	dJ = *(*int32)(unsafe.Add(a, uint32(bd)+20))
	if dJ == E {
		bf = bd
		goto t
	}
	ai = bd
	aj = dJ
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hP = *(*int32)(unsafe.Add(a, uint32(ai)+16))
	if hP != dH {
		goto k
	}
	if aj == 0 {
		goto k
	}
	dK = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	hQ = *(*int32)(unsafe.Add(a, uint32(E)+12))
	if dK != hQ {
		goto k
	}
	m.StepsLeft = b - 1
	hR = Fn7207(m, aj+16, E+16, dK)
	a = m.M
	b = m.StepsLeft
	if hR == 0 {
		bf = ai
		goto t
	}
k:
	dL = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	if dL == -1 {
		goto s
	}
	be = bc + dL
	dM = *(*int32)(unsafe.Add(a, uint32(be)+20))
	if dM != E {
		ai = be
		aj = dM
		goto ak
	}
	bf = be
t:
	ak = bf
al:
	if ak == 0 {
		goto am
	}
	hS = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+8)))
	if hS == 6 {
		goto an
	}
	m.StepsLeft = b - 1
	Fn5342(m, 2, 8472418, 0)
	a = m.M
	b = m.StepsLeft
	hT = m.ExcPending
	if hT != 0 {
		goto a
	}
	bg = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if bg != 0 {
		goto ao
	}
	bi = 16
ap:
	m.StepsLeft = b - 1
	Fn5447(m, c+56, bi)
	a = m.M
	b = m.StepsLeft
	hV = m.ExcPending
	if hV != 0 {
		goto a
	}
	dO = *(*int32)(unsafe.Add(a, uint32(c)+56))
	hW = *(*int32)(unsafe.Add(a, uint32(dO)+12))
	bj = dO
	dP = bi
	dQ = hW
aq:
	dR = bj + dQ
	hX = 0
	lC = *(*int64)(unsafe.Add(a, _consts[120]))
	*(*int64)(unsafe.Add(a, uint32(dR)+24)) = lC
	lD = *(*int64)(unsafe.Add(a, _consts[121]))
	*(*int64)(unsafe.Add(a, uint32(dR)+16)) = lD
	bE = bj
	bF = dP
u:
	*(*int32)(unsafe.Add(a, uint32(bE)+12)) = bF
	ix = *(*int32)(unsafe.Add(a, _consts[8]))
	h = *(*int32)(unsafe.Add(a, uint32(ix)+12))
	eq = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if eq != 0 {
		bG = eq
		goto ar
	}
	m.StepsLeft = b - 1
	iy = Fn5285(m, h)
	a = m.M
	b = m.StepsLeft
	iz = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bG = iz
ar:
	bH = *(*int32)(unsafe.Add(a, uint32(d)+16))
	iA = *(*int32)(unsafe.Add(a, uint32(d)+12))
	er = *(*int32)(unsafe.Add(a, uint32(bH+(iA|bG)<<2)))
	if er == -1 {
		goto v
	}
	bI = bH + er
	es = *(*int32)(unsafe.Add(a, uint32(bI)+20))
	if es == h {
		bK = bI
		goto w
	}
	as = bI
	at = es
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iB = *(*int32)(unsafe.Add(a, uint32(as)+16))
	if iB != bG {
		goto l
	}
	if at == 0 {
		goto l
	}
	et = *(*int32)(unsafe.Add(a, uint32(at)+12))
	iC = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if et != iC {
		goto l
	}
	m.StepsLeft = b - 1
	iD = Fn7207(m, at+16, h+16, et)
	a = m.M
	b = m.StepsLeft
	if iD == 0 {
		bK = as
		goto w
	}
l:
	eu = *(*int32)(unsafe.Add(a, uint32(as)+12))
	if eu == -1 {
		goto v
	}
	bJ = bH + eu
	ev = *(*int32)(unsafe.Add(a, uint32(bJ)+20))
	if ev != h {
		as = bJ
		at = ev
		goto as
	}
	bK = bJ
w:
	au = bK
at:
	if au == 0 {
		goto au
	}
	iE = int32(*(*uint8)(unsafe.Add(a, uint32(au)+8)))
	if iE == 6 {
		goto av
	}
	iF = *(*int32)(unsafe.Add(a, _consts[8]))
	iG = *(*int32)(unsafe.Add(a, uint32(iF)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = iG + 16
	m.StepsLeft = b - 1
	Fn5342(m, 2, 8472389, c+48)
	a = m.M
	b = m.StepsLeft
	iH = m.ExcPending
	if iH != 0 {
		goto a
	}
	bL = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if bL != 0 {
		goto aw
	}
	bN = 9
ax:
	m.StepsLeft = b - 1
	Fn5447(m, c+56, bN)
	a = m.M
	b = m.StepsLeft
	iJ = m.ExcPending
	if iJ != 0 {
		goto a
	}
	ex = *(*int32)(unsafe.Add(a, uint32(c)+56))
	iK = *(*int32)(unsafe.Add(a, uint32(ex)+12))
	bO = ex
	ey = bN
	ez = iK
ay:
	eA = bO + ez
	iL = 0
	iM = int32(*(*uint8)(unsafe.Add(a, _consts[122])))
	*(*uint8)(unsafe.Add(a, uint32(eA)+24)) = uint8(iM)
	lH = *(*int64)(unsafe.Add(a, _consts[123]))
	*(*int64)(unsafe.Add(a, uint32(eA)+16)) = lH
	eP = bO
	eQ = ey
az:
	*(*int32)(unsafe.Add(a, uint32(eP)+12)) = eQ
au:
	iW = *(*int32)(unsafe.Add(a, _consts[8]))
	j = *(*int32)(unsafe.Add(a, uint32(iW)+20))
	eR = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if eR != 0 {
		bV = eR
		goto aA
	}
	m.StepsLeft = b - 1
	iX = Fn5285(m, j)
	a = m.M
	b = m.StepsLeft
	iY = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bV = iY
aA:
	bW = *(*int32)(unsafe.Add(a, uint32(d)+16))
	iZ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	eS = *(*int32)(unsafe.Add(a, uint32(bW+(iZ|bV)<<2)))
	if eS == -1 {
		goto x
	}
	bX = bW + eS
	eT = *(*int32)(unsafe.Add(a, uint32(bX)+20))
	if eT == j {
		bZ = bX
		goto y
	}
	ay = bX
	az = eT
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i0 = *(*int32)(unsafe.Add(a, uint32(ay)+16))
	if i0 != bV {
		goto m
	}
	if az == 0 {
		goto m
	}
	eU = *(*int32)(unsafe.Add(a, uint32(az)+12))
	i1 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if eU != i1 {
		goto m
	}
	m.StepsLeft = b - 1
	i2 = Fn7207(m, az+16, j+16, eU)
	a = m.M
	b = m.StepsLeft
	if i2 == 0 {
		bZ = ay
		goto y
	}
m:
	eV = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	if eV == -1 {
		goto x
	}
	bY = bW + eV
	eW = *(*int32)(unsafe.Add(a, uint32(bY)+20))
	if eW != j {
		ay = bY
		az = eW
		goto aB
	}
	bZ = bY
y:
	aA = bZ
aC:
	if aA == 0 {
		goto aD
	}
	i3 = int32(*(*uint8)(unsafe.Add(a, uint32(aA)+8)))
	if i3 == 6 {
		goto aE
	}
	i4 = *(*int32)(unsafe.Add(a, _consts[8]))
	i5 = *(*int32)(unsafe.Add(a, uint32(i4)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = i5 + 16
	m.StepsLeft = b - 1
	Fn5342(m, 2, 8472389, c+32)
	a = m.M
	b = m.StepsLeft
	i6 = m.ExcPending
	if i6 != 0 {
		goto a
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if b0 != 0 {
		goto aF
	}
	b2 = 9
aG:
	m.StepsLeft = b - 1
	Fn5447(m, c+56, b2)
	a = m.M
	b = m.StepsLeft
	i8 = m.ExcPending
	if i8 != 0 {
		goto a
	}
	eY = *(*int32)(unsafe.Add(a, uint32(c)+56))
	i9 = *(*int32)(unsafe.Add(a, uint32(eY)+12))
	b3 = eY
	eZ = b2
	e0 = i9
aH:
	e1 = b3 + e0
	ja = 0
	jb = int32(*(*uint8)(unsafe.Add(a, _consts[122])))
	*(*uint8)(unsafe.Add(a, uint32(e1)+24)) = uint8(jb)
	lI = *(*int64)(unsafe.Add(a, _consts[123]))
	*(*int64)(unsafe.Add(a, uint32(e1)+16)) = lI
	fg = b3
	fh = eZ
aI:
	*(*int32)(unsafe.Add(a, uint32(fg)+12)) = fh
aD:
	jl = *(*int32)(unsafe.Add(a, _consts[8]))
	l = *(*int32)(unsafe.Add(a, uint32(jl)+8))
	fi = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if fi != 0 {
		ca = fi
		goto aJ
	}
	m.StepsLeft = b - 1
	jm = Fn5285(m, l)
	a = m.M
	b = m.StepsLeft
	jn = *(*int32)(unsafe.Add(a, uint32(l)+8))
	ca = jn
aJ:
	cb = *(*int32)(unsafe.Add(a, uint32(d)+16))
	jo = *(*int32)(unsafe.Add(a, uint32(d)+12))
	fj = *(*int32)(unsafe.Add(a, uint32(cb+(jo|ca)<<2)))
	if fj == -1 {
		goto z
	}
	cc = cb + fj
	fk = *(*int32)(unsafe.Add(a, uint32(cc)+20))
	if fk == l {
		ce = cc
		goto A
	}
	aE = cc
	aF = fk
aK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jp = *(*int32)(unsafe.Add(a, uint32(aE)+16))
	if jp != ca {
		goto n
	}
	if aF == 0 {
		goto n
	}
	fl = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	jq = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if fl != jq {
		goto n
	}
	m.StepsLeft = b - 1
	jr = Fn7207(m, aF+16, l+16, fl)
	a = m.M
	b = m.StepsLeft
	if jr == 0 {
		ce = aE
		goto A
	}
n:
	fm = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	if fm == -1 {
		goto z
	}
	cd = cb + fm
	fn = *(*int32)(unsafe.Add(a, uint32(cd)+20))
	if fn != l {
		aE = cd
		aF = fn
		goto aK
	}
	ce = cd
A:
	aG = ce
aL:
	if aG == 0 {
		goto aM
	}
	js = int32(*(*uint8)(unsafe.Add(a, uint32(aG)+8)))
	if js == 6 {
		goto aN
	}
	jt = *(*int32)(unsafe.Add(a, _consts[8]))
	ju = *(*int32)(unsafe.Add(a, uint32(jt)+8))
	fo = 16
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ju + fo
	m.StepsLeft = b - 1
	Fn5342(m, 2, 8472389, c+fo)
	a = m.M
	b = m.StepsLeft
	jv = m.ExcPending
	if jv != 0 {
		goto a
	}
	cf = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if cf != 0 {
		goto aO
	}
	ch = 9
aP:
	m.StepsLeft = b - 1
	Fn5447(m, c+56, ch)
	a = m.M
	b = m.StepsLeft
	jx = m.ExcPending
	if jx != 0 {
		goto a
	}
	fq = *(*int32)(unsafe.Add(a, uint32(c)+56))
	jy = *(*int32)(unsafe.Add(a, uint32(fq)+12))
	ci = fq
	fr = ch
	fs = jy
aQ:
	ft = ci + fs
	jz = 0
	jA = int32(*(*uint8)(unsafe.Add(a, _consts[122])))
	*(*uint8)(unsafe.Add(a, uint32(ft)+24)) = uint8(jA)
	lJ = *(*int64)(unsafe.Add(a, _consts[123]))
	*(*int64)(unsafe.Add(a, uint32(ft)+16)) = lJ
	cp = ci
	cq = fr
aR:
	*(*int32)(unsafe.Add(a, uint32(cp)+12)) = cq
	fI = cp
	fJ = cq
aS:
	cs = fJ + 1
	jL = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if uint32(cs) < uint32(jL) {
		fK = fI
		cu = cs
		goto aT
	}
	ct = cs
aU:
	m.StepsLeft = b - 1
	Fn5447(m, c+56, ct)
	a = m.M
	b = m.StepsLeft
	jM = m.ExcPending
	if jM != 0 {
		goto a
	}
	jN = *(*int32)(unsafe.Add(a, uint32(c)+56))
	fK = jN
	cu = ct
aT:
	jO = 40
	*(*uint8)(unsafe.Add(a, uint32(fK+cu+15))) = uint8(jO)
	jP = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(jP)+12)) = cu
	jQ = *(*int32)(unsafe.Add(a, _consts[8]))
	S = *(*int32)(unsafe.Add(a, uint32(jQ)+32))
	cv = *(*int32)(unsafe.Add(a, uint32(d)+16))
	jR = *(*int32)(unsafe.Add(a, uint32(d)+12))
	fL = *(*int32)(unsafe.Add(a, uint32(S)+8))
	fM = *(*int32)(unsafe.Add(a, uint32(cv+(jR|fL)<<2)))
	if fM == -1 {
		goto B
	}
	cw = cv + fM
	fN = *(*int32)(unsafe.Add(a, uint32(cw)+20))
	if fN == S {
		cy = cw
		goto C
	}
	aK = cw
	aL = fN
aV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jS = *(*int32)(unsafe.Add(a, uint32(aK)+16))
	if jS != fL {
		goto o
	}
	if aL == 0 {
		goto o
	}
	fO = *(*int32)(unsafe.Add(a, uint32(aL)+12))
	jT = *(*int32)(unsafe.Add(a, uint32(S)+12))
	if fO != jT {
		goto o
	}
	m.StepsLeft = b - 1
	jU = Fn7207(m, aL+16, S+16, fO)
	a = m.M
	b = m.StepsLeft
	if jU == 0 {
		cy = aK
		goto C
	}
o:
	fP = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	if fP == -1 {
		goto B
	}
	cx = cv + fP
	fQ = *(*int32)(unsafe.Add(a, uint32(cx)+20))
	if fQ != S {
		aK = cx
		aL = fQ
		goto aV
	}
	cy = cx
C:
	aM = cy
aW:
	if aM == 0 {
		goto p
	}
	jV = int32(*(*uint8)(unsafe.Add(a, uint32(aM)+8)))
	if jV != 7 {
		goto aX
	}
	jW = *(*int32)(unsafe.Add(a, uint32(c)+56))
	fR = *(*int32)(unsafe.Add(a, uint32(jW)+12))
	cz = *(*int32)(unsafe.Add(a, uint32(aM)))
	jX = *(*int32)(unsafe.Add(a, uint32(cz)+20))
	jY = *(*int32)(unsafe.Add(a, uint32(cz)+16))
	cA = jX
	fS = 0
	g = jY
aY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cA == 0 {
		goto aZ
	}
	jZ = int32(*(*uint8)(unsafe.Add(a, uint32(cz)+8)))
	if jZ&4 == 0 {
		goto a0
	}
	T = fS
	fT = g + 16
a1:
	fU = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if fU == 0 {
		goto b
	}
	if T == 0 {
		f4 = fU
		goto a2
	}
	aN = *(*int32)(unsafe.Add(a, uint32(T)+12))
	cB = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if cB == 0 {
		cD = aN
		goto a3
	}
	fV = *(*int32)(unsafe.Add(a, uint32(cB)+12))
	cC = fV + aN
	j1 = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if uint32(cC) < uint32(j1) {
		aO = cC
		fX = cB
		fY = fV
		goto a4
	}
	cD = cC
a3:
	m.StepsLeft = b - 1
	Fn5447(m, c+56, cD)
	a = m.M
	b = m.StepsLeft
	j2 = m.ExcPending
	if j2 != 0 {
		goto a
	}
	fW = *(*int32)(unsafe.Add(a, uint32(c)+56))
	j3 = *(*int32)(unsafe.Add(a, uint32(fW)+12))
	aO = cD
	fX = fW
	fY = j3
a4:
	if aN == 0 {
		goto a5
	}
	fZ = 16
	base.MemoryCopy(m, fX+fY+fZ, T+fZ, aN)
a5:
	f0 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(f0)+12)) = aO
	cE = aO + 2
	j4 = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if uint32(cE) < uint32(j4) {
		f2 = aO
		f3 = f0
		goto a6
	}
	m.StepsLeft = b - 1
	Fn5447(m, c+56, cE)
	a = m.M
	b = m.StepsLeft
	j5 = m.ExcPending
	if j5 != 0 {
		goto a
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	j6 = *(*int32)(unsafe.Add(a, uint32(f1)+12))
	f2 = j6
	f3 = f1
a6:
	j7 = 8250
	*(*uint16)(unsafe.Add(a, uint32(f3+f2)+16)) = uint16(j7)
	j8 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(j8)+12)) = cE
	j9 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	f4 = j9
a2:
	if f4&255 != 10 {
		U = g
		goto a7
	}
	ka = *(*int32)(unsafe.Add(a, uint32(g)))
	U = ka + 8
a7:
	kb = *(*int32)(unsafe.Add(a, _consts[124]))
	m.StepsLeft = b - 1
	kc = Fn5454(m, c+56, U, kb)
	a = m.M
	b = m.StepsLeft
	kd = m.ExcPending
	if kd != 0 {
		goto a
	}
	if kc != 0 {
		goto a8
	}
	cF = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if cF != 0 {
		goto a9
	}
	cH = 2
ba:
	m.StepsLeft = b - 1
	Fn5447(m, c+56, cH)
	a = m.M
	b = m.StepsLeft
	kf = m.ExcPending
	if kf != 0 {
		goto a
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	kg = *(*int32)(unsafe.Add(a, uint32(f6)+12))
	f7 = f6
	f8 = cH
	f9 = kg
bb:
	kh = 8236
	*(*uint16)(unsafe.Add(a, uint32(f7+f9)+16)) = uint16(kh)
	ki = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(ki)+12)) = f8
b:
	cA = cA + -1
	fS = T
	g = fT
	goto aY
a:
	m.StepsLeft = b
	return 0
ae:
	hD = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+95)) = uint8(hD)
	af = e
	dy = r
bc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a9 = dy + -1
	dz = 10
	dA = base.I32_div_u_s(af, dz)
	hE = af - dA*dz | 48
	*(*uint8)(unsafe.Add(a, uint32(a9))) = uint8(hE)
	if 9 < uint32(af) {
		af = dA
		dy = a9
		goto bc
	}
	ba = a9
	goto ag
am:
	bz = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if bz != 0 {
		goto bd
	}
	bB = 21
be:
	m.StepsLeft = b - 1
	Fn5447(m, c+56, bB)
	a = m.M
	b = m.StepsLeft
	iu = m.ExcPending
	if iu != 0 {
		goto a
	}
	en = *(*int32)(unsafe.Add(a, uint32(c)+56))
	iv = *(*int32)(unsafe.Add(a, uint32(en)+12))
	bC = en
	eo = bB
	ep = iv
bf:
	bD = bC + ep
	iw = 0
	lE = *(*int64)(unsafe.Add(a, _consts[125]))
	*(*int64)(unsafe.Add(a, uint32(bD)+29)) = lE
	lF = *(*int64)(unsafe.Add(a, _consts[126]))
	*(*int64)(unsafe.Add(a, uint32(bD)+24)) = lF
	lG = *(*int64)(unsafe.Add(a, _consts[127]))
	*(*int64)(unsafe.Add(a, uint32(bD)+16)) = lG
	bE = bC
	bF = eo
	goto u
s:
	ak = 0
	goto al
an:
	hY = 0
	hZ = *(*int32)(unsafe.Add(a, _consts[8]))
	F = *(*int32)(unsafe.Add(a, uint32(hZ)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(d)+16))
	h0 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	dS = *(*int32)(unsafe.Add(a, uint32(F)+8))
	dT = *(*int32)(unsafe.Add(a, uint32(bk+(h0|dS)<<2)))
	if dT == -1 {
		goto D
	}
	bl = bk + dT
	dU = *(*int32)(unsafe.Add(a, uint32(bl)+20))
	if dU == F {
		bn = bl
		goto E
	}
	al = bl
	am = dU
bg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(al)+16))
	if h1 != dS {
		goto q
	}
	if am == 0 {
		goto q
	}
	dV = *(*int32)(unsafe.Add(a, uint32(am)+12))
	h2 = *(*int32)(unsafe.Add(a, uint32(F)+12))
	if dV != h2 {
		goto q
	}
	m.StepsLeft = b - 1
	h3 = Fn7207(m, am+16, F+16, dV)
	a = m.M
	b = m.StepsLeft
	if h3 == 0 {
		bn = al
		goto E
	}
q:
	dW = *(*int32)(unsafe.Add(a, uint32(al)+12))
	if dW == -1 {
		goto D
	}
	bm = bk + dW
	dX = *(*int32)(unsafe.Add(a, uint32(bm)+20))
	if dX != F {
		al = bm
		am = dX
		goto bg
	}
	bn = bm
E:
	an = bn
bh:
	if an == 0 {
		G = hY
		goto F
	}
	h4 = int32(*(*uint8)(unsafe.Add(a, uint32(an)+8)))
	if h4 != 4 {
		goto bi
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(an)))
	G = h5
F:
	dZ = *(*int32)(unsafe.Add(a, uint32(ak)))
	ao = *(*int32)(unsafe.Add(a, uint32(dZ)+12))
	bo = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if bo == 0 {
		bq = ao
		goto bj
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(bo)+12))
	bp = d0 + ao
	h7 = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if uint32(bp) < uint32(h7) {
		br = bp
		d2 = d0
		d3 = bo
		goto bk
	}
	bq = bp
bj:
	m.StepsLeft = b - 1
	Fn5447(m, c+56, bq)
	a = m.M
	b = m.StepsLeft
	h8 = m.ExcPending
	if h8 != 0 {
		goto a
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	h9 = *(*int32)(unsafe.Add(a, uint32(d1)+12))
	br = bq
	d2 = h9
	d3 = d1
bk:
	if ao == 0 {
		goto bl
	}
	d4 = 16
	base.MemoryCopy(m, d3+d2+d4, dZ+d4, ao)
bl:
	d5 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(d5)+12)) = br
	ap = br + 1
	ia = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if uint32(ap) < uint32(ia) {
		d6 = d5
		goto bm
	}
	m.StepsLeft = b - 1
	Fn5447(m, c+56, ap)
	a = m.M
	b = m.StepsLeft
	ib = m.ExcPending
	if ib != 0 {
		goto a
	}
	ic = *(*int32)(unsafe.Add(a, uint32(c)+56))
	d6 = ic
bm:
	id = 40
	*(*uint8)(unsafe.Add(a, uint32(d6+ap+15))) = uint8(id)
	bs = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(bs)+12)) = ap
	if -1 < G {
		goto bn
	}
	d7 = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+95)) = uint8(d7)
	aq = d7 - G
	bt = C
bo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d8 = 10
	d9 = base.I32_div_u_s(aq, d8)
	ie = aq - d9*d8 | 48
	*(*uint8)(unsafe.Add(a, uint32(bt))) = uint8(ie)
	bu = bt + -1
	if 9 < uint32(aq) {
		aq = d9
		bt = bu
		goto bo
	}
	ig = 45
	*(*uint8)(unsafe.Add(a, uint32(bu))) = uint8(ig)
	bw = bu
bp:
	bx = q - bw
	ed = *(*int32)(unsafe.Add(a, uint32(bs)+12))
	H = bx + ed
	ij = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if uint32(H) < uint32(ij) {
		ef = bs
		eg = ed
		goto bq
	}
	m.StepsLeft = b - 1
	Fn5447(m, c+56, H)
	a = m.M
	b = m.StepsLeft
	ik = m.ExcPending
	if ik != 0 {
		goto a
	}
	ee = *(*int32)(unsafe.Add(a, uint32(c)+56))
	il = *(*int32)(unsafe.Add(a, uint32(ee)+12))
	ef = ee
	eg = il
bq:
	if bx == 0 {
		goto br
	}
	base.MemoryCopy(m, ef+eg+16, bw, bx)
br:
	eh = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(eh)+12)) = H
	by = H + 3
	im = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if uint32(by) < uint32(im) {
		ej = eh
		ek = H
		goto bs
	}
	m.StepsLeft = b - 1
	Fn5447(m, c+56, by)
	a = m.M
	b = m.StepsLeft
	in = m.ExcPending
	if in != 0 {
		goto a
	}
	ei = *(*int32)(unsafe.Add(a, uint32(c)+56))
	io = *(*int32)(unsafe.Add(a, uint32(ei)+12))
	ej = ei
	ek = io
bs:
	el = ej + ek
	ip = 0
	iq = int32(*(*uint8)(unsafe.Add(a, _consts[128])))
	*(*uint8)(unsafe.Add(a, uint32(el)+18)) = uint8(iq)
	ir = int32(*(*uint16)(unsafe.Add(a, _consts[129])))
	*(*uint16)(unsafe.Add(a, uint32(el)+16)) = uint16(ir)
	is = *(*int32)(unsafe.Add(a, uint32(c)+56))
	bE = is
	bF = by
	goto u
ao:
	dN = *(*int32)(unsafe.Add(a, uint32(bg)+12))
	bh = dN + 16
	hU = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if uint32(bh) < uint32(hU) {
		bj = bg
		dP = bh
		dQ = dN
		goto aq
	}
	bi = bh
	goto ap
D:
	an = 0
	goto bh
bi:
	dY = 0
	m.StepsLeft = b - 1
	Fn5342(m, 2, 8403146, dY)
	a = m.M
	b = m.StepsLeft
	h6 = m.ExcPending
	if h6 != 0 {
		goto a
	}
	G = dY
	goto F
bn:
	ih = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+95)) = uint8(ih)
	ar = G
	ea = q
bt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bv = ea + -1
	eb = 10
	ec = base.I32_div_u_s(ar, eb)
	ii = ar - ec*eb | 48
	*(*uint8)(unsafe.Add(a, uint32(bv))) = uint8(ii)
	if 9 < uint32(ar) {
		ar = ec
		ea = bv
		goto bt
	}
	bw = bv
	goto bp
bd:
	em = *(*int32)(unsafe.Add(a, uint32(bz)+12))
	bA = em + 21
	it = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if uint32(bA) < uint32(it) {
		bC = bz
		eo = bA
		ep = em
		goto bf
	}
	bB = bA
	goto be
v:
	au = 0
	goto at
av:
	I = *(*int32)(unsafe.Add(a, uint32(au)))
	i = I + 16
	if i&3 == 0 {
		t = i
		goto c
	}
	iN = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if iN != 0 {
		goto bu
	}
	K = i - i
bv:
	bS = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if bS == 0 {
		bU = K
		goto bw
	}
	eK = *(*int32)(unsafe.Add(a, uint32(bS)+12))
	bT = eK + K
	iS = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if uint32(bT) < uint32(iS) {
		eM = bT
		eN = bS
		eO = eK
		goto bx
	}
	bU = bT
bw:
	m.StepsLeft = b - 1
	Fn5447(m, c+56, bU)
	a = m.M
	b = m.StepsLeft
	iT = m.ExcPending
	if iT != 0 {
		goto a
	}
	eL = *(*int32)(unsafe.Add(a, uint32(c)+56))
	iU = *(*int32)(unsafe.Add(a, uint32(eL)+12))
	eM = bU
	eN = eL
	eO = iU
bx:
	if K == 0 {
		goto by
	}
	base.MemoryCopy(m, eN+eO+16, i, K)
by:
	iV = *(*int32)(unsafe.Add(a, uint32(c)+56))
	eP = iV
	eQ = eM
	goto az
aw:
	ew = *(*int32)(unsafe.Add(a, uint32(bL)+12))
	bM = ew + 9
	iI = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if uint32(bM) < uint32(iI) {
		bO = bL
		ey = bM
		ez = ew
		goto ay
	}
	bN = bM
	goto ax
d:
	K = J - i
	goto bv
c:
	eB = t + -5
	eC = t + -4
bz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eD = 4
	eE = eB + eD
	bQ = eC + eD
	eF = *(*int32)(unsafe.Add(a, uint32(bQ)))
	eG = -2139062144
	if (16843008-eF|eF)&eG == eG {
		eB = eE
		eC = bQ
		goto bz
	}
	eH = eE
	bR = bQ
bA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eI = 1
	eJ = eH + eI
	iR = int32(*(*uint8)(unsafe.Add(a, uint32(bR))))
	if iR != 0 {
		eH = eJ
		bR = bR + eI
		goto bA
	}
	J = eJ
	goto d
bu:
	av = I + 17
	if av&3 == 0 {
		t = av
		goto c
	}
	iO = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	if iO == 0 {
		J = av
		goto d
	}
	aw = I + 18
	if aw&3 == 0 {
		t = aw
		goto c
	}
	iP = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	if iP == 0 {
		J = aw
		goto d
	}
	ax = I + 19
	if ax&3 == 0 {
		t = ax
		goto c
	}
	iQ = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	if iQ == 0 {
		J = ax
		goto d
	}
	bP = I + 20
	if bP&3 != 0 {
		J = bP
		goto d
	}
	t = bP
	goto c
x:
	aA = 0
	goto aC
aE:
	L = *(*int32)(unsafe.Add(a, uint32(aA)))
	k = L + 16
	if k&3 == 0 {
		u = k
		goto e
	}
	jc = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if jc != 0 {
		goto bB
	}
	O = k - k
bC:
	b7 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if b7 == 0 {
		b9 = O
		goto bD
	}
	fb = *(*int32)(unsafe.Add(a, uint32(b7)+12))
	b8 = fb + O
	jh = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if uint32(b8) < uint32(jh) {
		fd = b8
		fe = b7
		ff = fb
		goto bE
	}
	b9 = b8
bD:
	m.StepsLeft = b - 1
	Fn5447(m, c+56, b9)
	a = m.M
	b = m.StepsLeft
	ji = m.ExcPending
	if ji != 0 {
		goto a
	}
	fc = *(*int32)(unsafe.Add(a, uint32(c)+56))
	jj = *(*int32)(unsafe.Add(a, uint32(fc)+12))
	fd = b9
	fe = fc
	ff = jj
bE:
	if O == 0 {
		goto bF
	}
	base.MemoryCopy(m, fe+ff+16, k, O)
bF:
	jk = *(*int32)(unsafe.Add(a, uint32(c)+56))
	fg = jk
	fh = fd
	goto aI
aF:
	eX = *(*int32)(unsafe.Add(a, uint32(b0)+12))
	b1 = eX + 9
	i7 = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if uint32(b1) < uint32(i7) {
		b3 = b0
		eZ = b1
		e0 = eX
		goto aH
	}
	b2 = b1
	goto aG
f:
	O = N - k
	goto bC
e:
	e2 = u + -5
	e3 = u + -4
bG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e4 = 4
	e5 = e2 + e4
	b5 = e3 + e4
	e6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	e7 = -2139062144
	if (16843008-e6|e6)&e7 == e7 {
		e2 = e5
		e3 = b5
		goto bG
	}
	e8 = e5
	b6 = b5
bH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e9 = 1
	fa = e8 + e9
	jg = int32(*(*uint8)(unsafe.Add(a, uint32(b6))))
	if jg != 0 {
		e8 = fa
		b6 = b6 + e9
		goto bH
	}
	N = fa
	goto f
bB:
	aB = L + 17
	if aB&3 == 0 {
		u = aB
		goto e
	}
	jd = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	if jd == 0 {
		N = aB
		goto f
	}
	aC = L + 18
	if aC&3 == 0 {
		u = aC
		goto e
	}
	je = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	if je == 0 {
		N = aC
		goto f
	}
	aD = L + 19
	if aD&3 == 0 {
		u = aD
		goto e
	}
	jf = int32(*(*uint8)(unsafe.Add(a, uint32(aD))))
	if jf == 0 {
		N = aD
		goto f
	}
	b4 = L + 20
	if b4&3 != 0 {
		N = b4
		goto f
	}
	u = b4
	goto e
aM:
	cr = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if cr != 0 {
		goto bI
	}
	ct = 1
	goto aU
z:
	aG = 0
	goto aL
aN:
	P = *(*int32)(unsafe.Add(a, uint32(aG)))
	n = P + 16
	if n&3 == 0 {
		v = n
		goto g
	}
	jB = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if jB != 0 {
		goto bJ
	}
	R = n - n
bK:
	cm = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if cm == 0 {
		co = R
		goto bL
	}
	fD = *(*int32)(unsafe.Add(a, uint32(cm)+12))
	cn = fD + R
	jG = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if uint32(cn) < uint32(jG) {
		fF = cn
		fG = cm
		fH = fD
		goto bM
	}
	co = cn
bL:
	m.StepsLeft = b - 1
	Fn5447(m, c+56, co)
	a = m.M
	b = m.StepsLeft
	jH = m.ExcPending
	if jH != 0 {
		goto a
	}
	fE = *(*int32)(unsafe.Add(a, uint32(c)+56))
	jI = *(*int32)(unsafe.Add(a, uint32(fE)+12))
	fF = co
	fG = fE
	fH = jI
bM:
	if R == 0 {
		goto bN
	}
	base.MemoryCopy(m, fG+fH+16, n, R)
bN:
	jJ = *(*int32)(unsafe.Add(a, uint32(c)+56))
	cp = jJ
	cq = fF
	goto aR
aO:
	fp = *(*int32)(unsafe.Add(a, uint32(cf)+12))
	cg = fp + 9
	jw = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if uint32(cg) < uint32(jw) {
		ci = cf
		fr = cg
		fs = fp
		goto aQ
	}
	ch = cg
	goto aP
h:
	R = Q - n
	goto bK
g:
	fu = v + -5
	fv = v + -4
bO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fw = 4
	fx = fu + fw
	ck = fv + fw
	fy = *(*int32)(unsafe.Add(a, uint32(ck)))
	fz = -2139062144
	if (16843008-fy|fy)&fz == fz {
		fu = fx
		fv = ck
		goto bO
	}
	fA = fx
	cl = ck
bP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fB = 1
	fC = fA + fB
	jF = int32(*(*uint8)(unsafe.Add(a, uint32(cl))))
	if jF != 0 {
		fA = fC
		cl = cl + fB
		goto bP
	}
	Q = fC
	goto h
bJ:
	aH = P + 17
	if aH&3 == 0 {
		v = aH
		goto g
	}
	jC = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
	if jC == 0 {
		Q = aH
		goto h
	}
	aI = P + 18
	if aI&3 == 0 {
		v = aI
		goto g
	}
	jD = int32(*(*uint8)(unsafe.Add(a, uint32(aI))))
	if jD == 0 {
		Q = aI
		goto h
	}
	aJ = P + 19
	if aJ&3 == 0 {
		v = aJ
		goto g
	}
	jE = int32(*(*uint8)(unsafe.Add(a, uint32(aJ))))
	if jE == 0 {
		Q = aJ
		goto h
	}
	cj = P + 20
	if cj&3 != 0 {
		Q = cj
		goto h
	}
	v = cj
	goto g
bI:
	jK = *(*int32)(unsafe.Add(a, uint32(cr)+12))
	fI = cr
	fJ = jK
	goto aS
G:
	le = 2601
	*(*uint16)(unsafe.Add(a, uint32(g2+g4)+16)) = uint16(le)
	lf = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(lf)+12)) = g3
	c7 = z
	c8 = A
	c9 = c
	da = B
	db = C
	dc = D
	dd = p
	de = q
	df = r
	dg = e + 1
	dh = ac
	di = ad
	goto r
H:
	m.StepsLeft = b - 1
	Fn5447(m, c+56, c6)
	a = m.M
	b = m.StepsLeft
	lc = m.ExcPending
	if lc != 0 {
		goto a
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	ld = *(*int32)(unsafe.Add(a, uint32(g1)+12))
	g2 = g1
	g3 = c6
	g4 = ld
	goto G
I:
	c5 = c4 + 2
	lb = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if uint32(c5) < uint32(lb) {
		g2 = g0
		g3 = c5
		g4 = c4
		goto G
	}
	c6 = c5
	goto H
p:
	c3 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if c3 != 0 {
		goto bQ
	}
	c6 = 2
	goto H
B:
	aM = 0
	goto aW
aX:
	m.StepsLeft = b - 1
	Fn5342(m, 2, 8393742, 0)
	a = m.M
	b = m.StepsLeft
	k9 = m.ExcPending
	if k9 != 0 {
		goto a
	}
	goto p
aZ:
	c2 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	gZ = *(*int32)(unsafe.Add(a, uint32(c2)+12))
	if fR == gZ {
		g0 = c2
		c4 = fR
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(c2)+12)) = gZ + -2
	goto p
a0:
	j0 = *(*int32)(unsafe.Add(a, uint32(g)+20))
	T = j0
	fT = g + 24
	goto a1
a8:
	kj = int32(*(*uint8)(unsafe.Add(a, uint32(U)+8)))
	switch kj + -7 {
	case 0:
		goto bR
	case 1:
		goto bS
	case 2:
		goto bT
	default:
		goto b
	}
a9:
	f5 = *(*int32)(unsafe.Add(a, uint32(cF)+12))
	cG = f5 + 2
	ke = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if uint32(cG) < uint32(ke) {
		f7 = cF
		f8 = cG
		f9 = f5
		goto bb
	}
	cH = cG
	goto ba
bS:
	gA = *(*int32)(unsafe.Add(a, uint32(U)))
	kI = *(*int32)(unsafe.Add(a, uint32(gA)+20))
	kJ = *(*int32)(unsafe.Add(a, uint32(kI)+68))
	m.StepsLeft = b - 1
	f = m.T0[kJ].(func(*base.Module, int32) int32)(m, gA)
	a = m.M
	b = m.StepsLeft
	kK = m.ExcPending
	if kK != 0 {
		goto a
	}
	cV = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if cV != 0 {
		goto bU
	}
	cX = 7
bV:
	m.StepsLeft = b - 1
	Fn5447(m, c+56, cX)
	a = m.M
	b = m.StepsLeft
	kM = m.ExcPending
	if kM != 0 {
		goto a
	}
	gC = *(*int32)(unsafe.Add(a, uint32(c)+56))
	kN = *(*int32)(unsafe.Add(a, uint32(gC)+12))
	gD = gC
	aR = cX
	gE = kN
bW:
	gF = gD + gE
	kO = 0
	kP = *(*int32)(unsafe.Add(a, _consts[130]))
	*(*int32)(unsafe.Add(a, uint32(gF)+19)) = kP
	kQ = *(*int32)(unsafe.Add(a, _consts[131]))
	*(*int32)(unsafe.Add(a, uint32(gF)+16)) = kQ
	gG = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(gG)+12)) = aR
	o = f + 16
	if o&3 == kO {
		w = o
		goto i
	}
	kR = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if kR != 0 {
		goto bX
	}
	aV = o - o
bY:
	Y = aV + aR
	kW = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if uint32(Y) < uint32(kW) {
		gR = aR
		gS = gG
		goto bZ
	}
	m.StepsLeft = b - 1
	Fn5447(m, c+56, Y)
	a = m.M
	b = m.StepsLeft
	kX = m.ExcPending
	if kX != 0 {
		goto a
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(c)+56))
	kY = *(*int32)(unsafe.Add(a, uint32(gQ)+12))
	gR = kY
	gS = gQ
bZ:
	if aV == 0 {
		goto b0
	}
	base.MemoryCopy(m, gS+gR+16, o, aV)
b0:
	gT = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(gT)+12)) = Y
	c1 = Y + 3
	kZ = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if uint32(c1) < uint32(kZ) {
		gV = Y
		gW = gT
		goto b1
	}
	m.StepsLeft = b - 1
	Fn5447(m, c+56, c1)
	a = m.M
	b = m.StepsLeft
	k0 = m.ExcPending
	if k0 != 0 {
		goto a
	}
	gU = *(*int32)(unsafe.Add(a, uint32(c)+56))
	k1 = *(*int32)(unsafe.Add(a, uint32(gU)+12))
	gV = k1
	gW = gU
b1:
	gX = gW + gV
	k2 = 0
	k3 = int32(*(*uint8)(unsafe.Add(a, _consts[132])))
	*(*uint8)(unsafe.Add(a, uint32(gX)+18)) = uint8(k3)
	k4 = int32(*(*uint16)(unsafe.Add(a, _consts[133])))
	*(*uint16)(unsafe.Add(a, uint32(gX)+16)) = uint16(k4)
	k5 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(k5)+12)) = c1
	k6 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if k6&64 != 0 {
		goto b
	}
	k7 = *(*int32)(unsafe.Add(a, uint32(f)))
	gY = k7 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = gY
	if gY != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn5416(m, f)
	a = m.M
	b = m.StepsLeft
	k8 = m.ExcPending
	if k8 != 0 {
		goto a
	}
	goto b
bR:
	cS = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if cS != 0 {
		goto b2
	}
	cU = 7
b3:
	m.StepsLeft = b - 1
	Fn5447(m, c+56, cU)
	a = m.M
	b = m.StepsLeft
	kC = m.ExcPending
	if kC != 0 {
		goto a
	}
	gv = *(*int32)(unsafe.Add(a, uint32(c)+56))
	kD = *(*int32)(unsafe.Add(a, uint32(gv)+12))
	gw = gv
	gx = cU
	gy = kD
b4:
	gz = gw + gy
	kE = 0
	kF = *(*int32)(unsafe.Add(a, _consts[134]))
	*(*int32)(unsafe.Add(a, uint32(gz)+19)) = kF
	kG = *(*int32)(unsafe.Add(a, _consts[135]))
	*(*int32)(unsafe.Add(a, uint32(gz)+16)) = kG
	kH = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(kH)+12)) = gx
	goto b
bT:
	cI = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if cI != 0 {
		goto b5
	}
	cK = 13
b6:
	m.StepsLeft = b - 1
	Fn5447(m, c+56, cK)
	a = m.M
	b = m.StepsLeft
	kl = m.ExcPending
	if kl != 0 {
		goto a
	}
	gb = *(*int32)(unsafe.Add(a, uint32(c)+56))
	km = *(*int32)(unsafe.Add(a, uint32(gb)+12))
	gc = cK
	gd = km
	V = gb
b7:
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = gc
	ge = V + gd
	kn = 0
	lK = *(*int64)(unsafe.Add(a, _consts[136]))
	*(*int64)(unsafe.Add(a, uint32(ge)+21)) = lK
	lL = *(*int64)(unsafe.Add(a, _consts[137]))
	*(*int64)(unsafe.Add(a, uint32(ge)+16)) = lL
	ko = *(*int32)(unsafe.Add(a, uint32(U)))
	cL = *(*int32)(unsafe.Add(a, uint32(ko)+8))
	if -1 < cL {
		goto b8
	}
	gf = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+95)) = uint8(gf)
	aP = gf - cL
	cM = B
b9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gg = 10
	gh = base.I32_div_u_s(aP, gg)
	kp = aP - gh*gg | 48
	*(*uint8)(unsafe.Add(a, uint32(cM))) = uint8(kp)
	cN = cM + -1
	if 9 < uint32(aP) {
		aP = gh
		cM = cN
		goto b9
	}
	kq = 45
	*(*uint8)(unsafe.Add(a, uint32(cN))) = uint8(kq)
	cP = cN
ca:
	cQ = p - cP
	gl = *(*int32)(unsafe.Add(a, uint32(V)+12))
	W = cQ + gl
	kt = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if uint32(W) < uint32(kt) {
		gn = gl
		gp = V
		goto cb
	}
	m.StepsLeft = b - 1
	Fn5447(m, c+56, W)
	a = m.M
	b = m.StepsLeft
	ku = m.ExcPending
	if ku != 0 {
		goto a
	}
	gm = *(*int32)(unsafe.Add(a, uint32(c)+56))
	kv = *(*int32)(unsafe.Add(a, uint32(gm)+12))
	gn = kv
	gp = gm
cb:
	if cQ == 0 {
		goto cc
	}
	base.MemoryCopy(m, gp+gn+16, cP, cQ)
cc:
	gq = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(gq)+12)) = W
	cR = W + 2
	kw = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if uint32(cR) < uint32(kw) {
		gs = gq
		gt = W
		goto cd
	}
	m.StepsLeft = b - 1
	Fn5447(m, c+56, cR)
	a = m.M
	b = m.StepsLeft
	kx = m.ExcPending
	if kx != 0 {
		goto a
	}
	gr = *(*int32)(unsafe.Add(a, uint32(c)+56))
	ky = *(*int32)(unsafe.Add(a, uint32(gr)+12))
	gs = gr
	gt = ky
cd:
	kz = 8236
	*(*uint16)(unsafe.Add(a, uint32(gs+gt)+16)) = uint16(kz)
	kA = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(kA)+12)) = cR
	goto b
b5:
	ga = *(*int32)(unsafe.Add(a, uint32(cI)+12))
	cJ = ga + 13
	kk = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if uint32(cJ) < uint32(kk) {
		gc = cJ
		gd = ga
		V = cI
		goto b7
	}
	cK = cJ
	goto b6
b8:
	kr = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+95)) = uint8(kr)
	aQ = cL
	gi = p
ce:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cO = gi + -1
	gj = 10
	gk = base.I32_div_u_s(aQ, gj)
	ks = aQ - gk*gj | 48
	*(*uint8)(unsafe.Add(a, uint32(cO))) = uint8(ks)
	if 9 < uint32(aQ) {
		aQ = gk
		gi = cO
		goto ce
	}
	cP = cO
	goto ca
b2:
	gu = *(*int32)(unsafe.Add(a, uint32(cS)+12))
	cT = gu + 7
	kB = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if uint32(cT) < uint32(kB) {
		gw = cS
		gx = cT
		gy = gu
		goto b4
	}
	cU = cT
	goto b3
bU:
	gB = *(*int32)(unsafe.Add(a, uint32(cV)+12))
	cW = gB + 7
	kL = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if uint32(cW) < uint32(kL) {
		gD = cV
		aR = cW
		gE = gB
		goto bW
	}
	cX = cW
	goto bV
j:
	aV = X - o
	goto bY
i:
	gH = w + -5
	gI = w + -4
cf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gJ = 4
	gK = gH + gJ
	cZ = gI + gJ
	gL = *(*int32)(unsafe.Add(a, uint32(cZ)))
	gM = -2139062144
	if (16843008-gL|gL)&gM == gM {
		gH = gK
		gI = cZ
		goto cf
	}
	gN = gK
	c0 = cZ
cg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gO = 1
	gP = gN + gO
	kV = int32(*(*uint8)(unsafe.Add(a, uint32(c0))))
	if kV != 0 {
		gN = gP
		c0 = c0 + gO
		goto cg
	}
	X = gP
	goto j
bX:
	aS = f + 17
	if aS&3 == 0 {
		w = aS
		goto i
	}
	kS = int32(*(*uint8)(unsafe.Add(a, uint32(aS))))
	if kS == 0 {
		X = aS
		goto j
	}
	aT = f + 18
	if aT&3 == 0 {
		w = aT
		goto i
	}
	kT = int32(*(*uint8)(unsafe.Add(a, uint32(aT))))
	if kT == 0 {
		X = aT
		goto j
	}
	aU = f + 19
	if aU&3 == 0 {
		w = aU
		goto i
	}
	kU = int32(*(*uint8)(unsafe.Add(a, uint32(aU))))
	if kU == 0 {
		X = aU
		goto j
	}
	cY = f + 20
	if cY&3 != 0 {
		X = cY
		goto j
	}
	w = cY
	goto i
bQ:
	la = *(*int32)(unsafe.Add(a, uint32(c3)+12))
	g0 = c3
	c4 = la
	goto I
O:
	if x != 0 {
		goto ch
	}
	dq = 0
	goto Z
P:
	lg = *(*int32)(unsafe.Add(a, uint32(x)+12))
	dj = lg + 1
	lh = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if uint32(dj) < uint32(lh) {
		g5 = x
		Z = dj
		goto R
	}
	dk = dj
	goto Q
S:
	ln = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+95)) = uint8(ln)
	hb = g7
	aX = e
ci:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dn = hb + -1
	hc = 10
	hd = base.I32_div_u_s(aX, hc)
	lo = aX - hd*hc | 48
	*(*uint8)(unsafe.Add(a, uint32(dn))) = uint8(lo)
	if 9 < uint32(aX) {
		hb = dn
		aX = hd
		goto ci
	}
	do = dn
	goto U
ch:
	ly = *(*int32)(unsafe.Add(a, uint32(x)+12))
	hn = x
	ho = ly
	goto Y
aa:
	hp = dq
	goto ab
}
func Fn5457(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bs, f3, aV, c, n, bt, cT, d, i, r, o, cU, g, cV, f4, ad int32
	var w, aw, ax, aW, cW, ay, f5, cX, f6, f7, f8, cY, bu, f9, bv, ga int32
	var bw, gb, gc, cZ, bx, gd, c0, by, bz, bA, ae, bB, af, ag, ah, ai int32
	var aj, bC, aX, aY, aZ, a0, c1, c2, c3, c4, c5, ge, c6, a1, bD, c7 int32
	var c8, c9, bE, bF, da, db, gf, bG, dc, dd, de, a2, bH, bI, bJ, bK int32
	var gg, ak, P, df, dg, dh, di, dj, dk, a3, bL, gh, dl, dm, bM, bN int32
	var dn, do, gi, dp, dq, dr, ds, az, aA, aB, aC, aD, j, e, f, K int32
	var bO, p, aE, a4, a5, bP, x, al, bQ, gj, dt, du, dv, bR, gk, gl int32
	var dw, Q, am, gm, h, R, s, aF, bS, gn, gp, dx, gq, bT, dy, bU int32
	var dz, dA, dB, bV, dC, dD, dE, dF, dG, dH, bW, aG, L, dI, dJ, dK int32
	var bX, bY, gr, gs, bZ, dL, dM, gt, gu, dN, aH, gv, gw, dO, dP, dQ int32
	var aI, dR, b0, b1, gx, gy, b2, dS, dT, gz, gA, dU, a6, dV, gB, dW int32
	var gC, gD, dX, dY, aJ, dZ, d0, b3, b4, gE, gF, d1, b5, d2, gG, gH int32
	var d3, a7, d4, gI, d5, gJ, gK, k, d6, gL, a8, gM, a9, gN, d7, ba int32
	var gO, b6, an, d8, d9, ea, eb, b7, ec, ed, ee, b8, ef, eg, gP, aK int32
	var eh, ei, ej, ek, b9, el, ao, em, gQ, aL, ca, en, eo, gR, gS, ep int32
	var eq, cb, gT, gU, er, cc, es, ap, et, eu, ev, ew, ex, gV, aM, cd int32
	var aN, ey, ez, gW, gX, ce, eA, eB, gY, eC, gZ, l, g0, bb, g1, bc int32
	var g2, eD, bd, g3, cf, aq, eE, eF, eG, eH, cg, eI, eJ, eK, ch, eL int32
	var eM, g4, aO, be, eN, eO, bf, eP, eQ, g5, eR, g6, g7, g8, eS, eT int32
	var g9, eU, ha, hb, bg, eV, eW, eX, ci, cj, hc, eY, eZ, hd, he, hf int32
	var hg, hh, bh, bi, bj, bk, bl, bm, bn, bo, ck, cl, cm, e0, cn, co int32
	var cp, cq, cr, cs, ct, cu, cv, cw, e1, cx, cy, cz, cA, cB, e2, e3 int32
	var hi, y, z, A, B, C, D, E, F, e4, e5, e6, e7, e8, e9, fa int32
	var fb, fc, G, H, I, J, t, u, v, ar, bp, fd, aP, fe, hj, ff int32
	var hk, hl, hm, fg, cC, hn, cD, ho, cE, hp, hq, fh, cF, hr, hs, fi int32
	var fj, N, cG, fk, as, aQ, ht, fl, hu, hv, hw, hx, cH, fm, fn, fo int32
	var hy, fp, fq, hz, fr, hA, hB, fs, hC, cI, ft, fu, fv, fw, hD, fx int32
	var fy, at, fz, hE, fA, hF, hG, hH, cJ, fB, fC, fD, aR, cK, fE, cL int32
	var hI, cM, hJ, fF, hK, fG, fH, fI, hL, q, fJ, au, aS, hM, fK, hN int32
	var hO, hP, hQ, cN, fL, fM, hR, hS, fN, fO, hT, fP, hU, hV, fQ, hW int32
	var cO, fR, fS, fT, hX, hY, hZ, h0, fU, h1, S, T, U, V, W, X int32
	var Y, Z, aa, ab, ac int32
	var h2, h3, h4, h5, h6, h7, h8, cP, O, fV, fW, fX, bq, fY, h9, ia int64
	var ib, ic, br, cQ, fZ, id, ie, ig, ih, aT, cR, f0, ii, ij, ik, il int64
	var f1, cS, f2 int64
	var im, in, aU, io, ip, av float64
	_ = gj
	bs = 0
	f3 = m.G0
	aV = f3 - 1104
	m.G0 = aV
	c = l0
	n = l1
	bt = l2
	cT = l3
	d = aV
	i = l0 + 4
	r = aV + 16 | 1
	o = aV + 1093
	cU = bs
	g = bs
	cV = bs
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f4 = int32(*(*uint8)(unsafe.Add(a, uint32(bt))))
	ad = bt
	w = cT
	aw = cU
	ax = cV
	aW = f4
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cW = aW & 255
	if cW == 37 {
		goto R
	}
	if cW == 0 {
		goto S
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	if n == 0 {
		goto T
	}
	if ay == 0 {
		goto U
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if 1 < uint32(f5-cX) {
		cY = ay
		bu = cX
		goto V
	}
U:
	m.StepsLeft = b - 1
	Fn5451(m, c, 1)
	a = m.M
	b = m.StepsLeft
	f6 = m.ExcPending
	if f6 != 0 {
		goto a
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(c)))
	f8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cY = f7
	bu = f8
V:
	*(*int32)(unsafe.Add(a, uint32(i))) = bu + 1
	*(*uint8)(unsafe.Add(a, uint32(cY+bu))) = uint8(aW)
	S = c
	T = n
	U = ad
	V = w
	W = d
	X = i
	Y = r
	Z = o
	aa = aw
	ab = g
	ac = ax
c:
	c = S
	n = T
	bt = U + 1
	cT = V
	d = W
	i = X
	r = Y
	o = Z
	cU = aa
	g = ab
	cV = ac
	goto P
d:
	bp = *(*int32)(unsafe.Add(a, uint32(d)+1100))
	fd = 1
	if bP&base.B2i32(bO == fd) != fd {
		goto y
	}
	if uint32(K) <= uint32(bp) {
		goto y
	}
	if ar^1|base.B2i32(u&255 != 48) != 0 {
		N = K
		cG = t
		fk = bp
		goto W
	}
	aP = *(*int32)(unsafe.Add(a, uint32(c)))
	fe = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if n == 0 {
		goto X
	}
	if aP == 0 {
		goto Y
	}
	hj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ff = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if 1 < uint32(hj-ff) {
		fg = aP
		cC = ff
		goto Z
	}
Y:
	m.StepsLeft = b - 1
	Fn5451(m, c, 1)
	a = m.M
	b = m.StepsLeft
	hk = m.ExcPending
	if hk != 0 {
		goto a
	}
	hl = *(*int32)(unsafe.Add(a, uint32(c)))
	hm = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fg = hl
	cC = hm
Z:
	*(*int32)(unsafe.Add(a, uint32(i))) = cC + 1
	*(*uint8)(unsafe.Add(a, uint32(fg+cC))) = uint8(fe)
aa:
	hs = *(*int32)(unsafe.Add(a, uint32(d)+1100))
	fi = -1
	fj = hs + fi
	*(*int32)(unsafe.Add(a, uint32(d)+1100)) = fj
	N = K + fi
	cG = t + 1
	fk = fj
W:
	as = N - fk
	aQ = *(*int32)(unsafe.Add(a, uint32(c)))
	if n == 0 {
		goto ab
	}
	if aQ == 0 {
		goto ac
	}
	ht = *(*int32)(unsafe.Add(a, uint32(c)+8))
	fl = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if uint32(as) < uint32(ht-fl) {
		cH = as
		fm = aQ
		fn = fl
		goto ad
	}
ac:
	m.StepsLeft = b - 1
	Fn5451(m, c, as)
	a = m.M
	b = m.StepsLeft
	hu = m.ExcPending
	if hu != 0 {
		goto a
	}
	hv = *(*int32)(unsafe.Add(a, uint32(d)+1100))
	hw = *(*int32)(unsafe.Add(a, uint32(c)))
	hx = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cH = N - hv
	fm = hw
	fn = hx
ad:
	if cH == 0 {
		goto ae
	}
	base.MemoryFill(m, fm+fn, u, cH)
ae:
	fo = *(*int32)(unsafe.Add(a, uint32(d)+1100))
	hy = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = N - fo + hy
	fx = N
	fy = cG
	at = fo
af:
	fz = *(*int32)(unsafe.Add(a, uint32(c)))
	if fz == 0 {
		goto ag
	}
	hE = *(*int32)(unsafe.Add(a, uint32(c)+8))
	fA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if uint32(at) < uint32(hE-fA) {
		cJ = fA
		fB = fz
		goto ah
	}
ag:
	m.StepsLeft = b - 1
	Fn5451(m, c, at)
	a = m.M
	b = m.StepsLeft
	hF = m.ExcPending
	if hF != 0 {
		goto a
	}
	hG = *(*int32)(unsafe.Add(a, uint32(c)))
	hH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cJ = hH
	fB = hG
ah:
	if at == 0 {
		goto ai
	}
	base.MemoryCopy(m, fB+cJ, fy, at)
ai:
	*(*int32)(unsafe.Add(a, uint32(i))) = cJ + at
	q = fx
aj:
	if bP&base.B2i32(bO == 0) != 1 {
		goto p
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(d)+1100))
	if uint32(q) <= uint32(fJ) {
		goto p
	}
	au = q - fJ
	aS = *(*int32)(unsafe.Add(a, uint32(c)))
	if n == 0 {
		goto ak
	}
	if aS == 0 {
		goto al
	}
	hM = *(*int32)(unsafe.Add(a, uint32(c)+8))
	fK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if uint32(au) < uint32(hM-fK) {
		cN = au
		fL = aS
		fM = fK
		goto am
	}
al:
	m.StepsLeft = b - 1
	Fn5451(m, c, au)
	a = m.M
	b = m.StepsLeft
	hN = m.ExcPending
	if hN != 0 {
		goto a
	}
	hO = *(*int32)(unsafe.Add(a, uint32(d)+1100))
	hP = *(*int32)(unsafe.Add(a, uint32(c)))
	hQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cN = q - hO
	fL = hP
	fM = hQ
am:
	if cN == 0 {
		goto an
	}
	base.MemoryFill(m, fL+fM, u, cN)
an:
	hR = *(*int32)(unsafe.Add(a, uint32(d)+1100))
	hS = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = q - hR + hS
p:
	if v == 0 {
		S = c
		T = n
		U = G
		V = H
		W = d
		X = i
		Y = r
		Z = o
		aa = I
		ab = J
		ac = q
		goto c
	}
	hZ = int32(*(*uint8)(unsafe.Add(a, uint32(v)+4)))
	if hZ&64 != 0 {
		S = c
		T = n
		U = G
		V = H
		W = d
		X = i
		Y = r
		Z = o
		aa = I
		ab = J
		ac = q
		goto c
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(v)))
	fU = h0 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = fU
	if fU != 0 {
		S = c
		T = n
		U = G
		V = H
		W = d
		X = i
		Y = r
		Z = o
		aa = I
		ab = J
		ac = q
		goto c
	}
	m.StepsLeft = b - 1
	Fn5416(m, v)
	a = m.M
	b = m.StepsLeft
	h1 = m.ExcPending
	if h1 != 0 {
		goto a
	}
	S = c
	T = n
	U = G
	V = H
	W = d
	X = i
	Y = r
	Z = o
	aa = I
	ab = J
	ac = q
	goto c
z:
	*(*int32)(unsafe.Add(a, uint32(d)+1100)) = e9
	G = e4
	H = e5
	I = e6
	J = e7
	t = e8
	u = fa
	v = fb
	ar = fc
	goto d
b:
	e4 = y
	e5 = z
	e6 = A
	e7 = B
	e8 = C
	e9 = D
	fa = E
	fb = 0
	fc = F
	goto z
q:
	e2 = cA + -1
	*(*uint8)(unsafe.Add(a, uint32(e2))) = uint8(cB)
	e3 = 1
	hi = *(*int32)(unsafe.Add(a, uint32(d)+1100))
	y = h
	z = cx
	A = cy
	B = cz
	C = e2
	D = hi + e3
	E = p
	F = e3
	goto b
ao:
	e1 = 0
	G = h
	H = cr
	I = cn
	J = co
	t = cp
	u = p
	v = e1
	ar = e1
	goto d
r:
	cx = cw
	cy = cs
	cz = ct
	cA = cu
	cB = cv
	goto q
A:
	if cq == 0 {
		goto ao
	}
	cs = cn
	ct = co
	cu = cp
	cv = cq
	cw = cr
	goto r
B:
	G = h
	H = aI
	I = f
	J = g
	t = a6
	u = p
	v = 0
	ar = e0
	goto d
s:
	y = h
	z = e + 4
	A = f
	B = g
	C = ck
	D = cl
	E = 32
	F = cm
	goto b
l:
	y = h
	z = bm
	A = f
	B = g
	C = bn
	D = bo
	E = p
	F = 0
	goto b
m:
	cn = bi
	co = bj
	cp = bk
	cq = bl
	cr = bh
	goto A
ap:
	cx = ao
	cy = f
	cz = aL
	cA = cb
	cB = 43
	goto q
t:
	hg = 37
	*(*uint8)(unsafe.Add(a, uint32(d)+14)) = uint8(hg)
	hh = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	*(*uint8)(unsafe.Add(a, uint32(d)+15)) = uint8(hh)
	y = h
	z = e
	A = f
	B = g
	C = d + 14
	D = 2
	E = 32
	F = 0
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(d))) = aF
	m.StepsLeft = b - 1
	Fn5342(m, 1, 8464487, d)
	a = m.M
	b = m.StepsLeft
	hf = m.ExcPending
	if hf != 0 {
		goto a
	}
	goto t
u:
	eV = 4
	eW = e + eV
	f1 = int64(*(*uint32)(unsafe.Add(a, uint32(e))))
	cS = f1
	eX = 0
aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ci = eX + -1
	cj = ci + o
	hc = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(cS)&15)+uint32(_consts[138]))))
	*(*uint8)(unsafe.Add(a, uint32(cj))) = uint8(hc)
	f2 = int64(uint64(cS) >> (uint(base.I64_extend_i32_u(eV)) % 64))
	if f2 != 0 {
		cS = f2
		eX = ci
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(d+1100))) = 0 - ci
	if base.B2i32(f1 == 0) == 0 {
		goto ar
	}
	eY = 0
	G = bg
	H = eW
	I = f
	J = g
	t = cj
	u = 32
	v = eY
	ar = eY
	goto d
as:
	switch aF + -83 {
	case 0:
		goto at
	case 1, 2, 3, 4, 6, 8, 9, 10, 11, 12, 13, 14, 15, 21, 23, 25, 26, 30, 31, 33, 35, 36:
		goto t
	case 5, 37:
		goto au
	case 7:
		goto av
	case 16:
		goto aw
	case 17, 22:
		goto ax
	case 18, 19:
		goto C
	case 20, 24:
		goto D
	case 27:
		goto ay
	case 28:
		goto az
	case 29:
		bg = h
		goto u
	case 32:
		goto aA
	case 34:
		goto aB
	default:
	}
	switch aF + -69 {
	case 0, 1:
		goto C
	case 2, 3:
		goto D
	default:
	}
	if aF != 37 {
		goto t
	}
	g8 = 37
	*(*uint8)(unsafe.Add(a, uint32(d)+14)) = uint8(g8)
	eS = e
	eT = d + 14
aC:
	y = h
	z = eS
	A = f
	B = g
	C = eT
	D = 1
	E = 32
	F = 0
	goto b
E:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	switch al + -104 {
	case 0:
		goto aD
	case 1, 3, 5, 6, 7:
		h = j
		R = al
		s = by
		goto F
	case 2:
		goto aE
	case 4:
		goto aF
	case 8:
		goto aG
	default:
	}
	if al == 122 {
		goto aH
	}
	if al == 116 {
		goto aI
	}
	if al != 76 {
		h = j
		R = al
		s = by
		goto F
	}
	Q = j + 1
	am = 6
f:
	gm = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	h = Q
	R = gm
	s = am
F:
	aF = R & 255
	if aF == 0 {
		ad = h
		w = e
		aw = f
		ax = K
		aW = R
		goto Q
	}
	goto as
G:
	aD = 0
	j = ad + c0
	e = w
	f = aw
	K = ax
	bO = c0
	p = 32
	aE = aD
	a4 = aD
	a5 = aD
	bP = aD
	x = aD
	goto E
S:
	m.G0 = d + 1104
	m.StepsLeft = b
	return
R:
	c0 = 1
	by = 0
	bz = int32(*(*int8)(unsafe.Add(a, uint32(ad)+1)))
	if bz < by {
		goto G
	}
	if uint32((bz+-97)&255) < 26 {
		goto G
	}
	bA = 0
	ae = ad + 2
	bB = bz
	af = 1
	ag = 32
	ah = bA
	ai = bA
	aj = bA
aJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bC = bB & 255
	switch bC + -43 {
	case 0:
		goto aK
	case 1, 3, 4:
		goto aL
	case 2:
		c1 = 0
		c2 = ag
		c3 = ah
		c4 = ai
		c5 = aj
		goto H
	case 5:
		goto aM
	default:
	}
	switch bC + -32 {
	case 0:
		goto aN
	default:
	case 3:
		goto aO
	}
aL:
	c6 = base.I32_extend8_s(bB) + -48
	if 9 < uint32(c6) {
		goto aP
	}
	a1 = ae
	bD = c6
aQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c7 = int32(*(*int8)(unsafe.Add(a, uint32(a1))))
	c8 = c7 + -48
	if uint32(c8) <= 9 {
		goto aR
	}
	ak = a1
	P = w
	df = bD
	dg = af
	dh = 1
	di = c7
aS:
	if di&255 == 46 {
		goto aT
	}
	az = ak
	aA = P
	aB = aw
	aC = 0
n:
	j = az
	e = aA
	f = aB
	K = df
	bO = dg
	p = ag
	aE = ah
	a4 = ai
	a5 = aj
	bP = dh
	x = aC
	goto E
T:
	if ay != 0 {
		goto aU
	}
	bw = 1
aV:
	m.StepsLeft = b - 1
	Fn5447(m, c, bw)
	a = m.M
	b = m.StepsLeft
	gb = m.ExcPending
	if gb != 0 {
		goto a
	}
	gc = *(*int32)(unsafe.Add(a, uint32(c)))
	cZ = gc
	bx = bw
aW:
	*(*uint8)(unsafe.Add(a, uint32(cZ+bx+15))) = uint8(aW)
	gd = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(gd)+12)) = bx
	S = c
	T = n
	U = ad
	V = w
	W = d
	X = i
	Y = r
	Z = o
	aa = aw
	ab = g
	ac = ax
	goto c
a:
	m.StepsLeft = b
	return
aU:
	f9 = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	bv = f9 + 1
	ga = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(bv) < uint32(ga) {
		cZ = ay
		bx = bv
		goto aW
	}
	bw = bv
	goto aV
H:
	ge = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	ae = ae + 1
	bB = ge
	af = c1
	ag = c2
	ah = c3
	ai = c4
	aj = c5
	goto aJ
o:
	c1 = af
	c2 = aX
	c3 = aY
	c4 = aZ
	c5 = a0
	goto H
aM:
	aX = 48
	aY = ah
	aZ = ai
	a0 = aj
	goto o
aN:
	aX = ag
	aY = ah
	aZ = ai
	a0 = 1
	goto o
aO:
	aX = ag
	aY = 1
	aZ = ai
	a0 = aj
	goto o
aK:
	aX = ag
	aY = ah
	aZ = 1
	a0 = aj
	goto o
v:
	gg = int32(*(*uint8)(unsafe.Add(a, uint32(a2))))
	ak = a2
	P = bH
	df = bI
	dg = bJ
	dh = bK
	di = gg
	goto aS
aP:
	if bC == 42 {
		goto aX
	}
	a2 = ae + -1
	bH = w
	bI = ax
	bJ = af
	bK = 0
	goto v
aY:
	bF = c9
aZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	da = 1
	db = bF + da
	gf = int32(*(*int8)(unsafe.Add(a, uint32(bF))))
	if uint32(gf+-48) < 10 {
		bF = db
		goto aZ
	}
	a2 = db
	bH = w
	bI = bE
	bJ = af
	bK = da
	goto v
aR:
	c9 = a1 + 1
	bE = c8 + bD*10
	if bE < 214748364 {
		a1 = c9
		bD = bE
		goto aQ
	}
	goto aY
aX:
	bG = *(*int32)(unsafe.Add(a, uint32(w)))
	dc = bG >> 31
	dd = 0
	if bG < dd {
		goto a0
	}
	de = af
a1:
	a2 = ae
	bH = w + 4
	bI = bG ^ dc - dc
	bJ = de
	bK = 1
	goto v
a0:
	de = dd
	goto a1
aT:
	dj = int32(*(*int8)(unsafe.Add(a, uint32(ak)+1)))
	dk = dj + -48
	if 9 < uint32(dk) {
		goto a2
	}
	a3 = ak + 2
	bL = dk
a3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gh = int32(*(*int8)(unsafe.Add(a, uint32(a3))))
	dl = gh + -48
	if uint32(dl) <= 9 {
		goto a4
	}
	az = a3
	aA = P
	aB = bL
	aC = 1
	goto n
a2:
	dp = 1
	if dj == 42 {
		goto a5
	}
	az = ak + 1
	aA = P
	aB = 0
	aC = dp
	goto n
a6:
	bN = dm
a7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dn = 1
	do = bN + dn
	gi = int32(*(*int8)(unsafe.Add(a, uint32(bN))))
	if uint32(gi+-48) < 10 {
		bN = do
		goto a7
	}
	az = do
	aA = P
	aB = bM
	aC = dn
	goto n
a4:
	dm = a3 + 1
	bM = dl + bL*10
	if bM < 214748364 {
		a3 = dm
		bL = bM
		goto a3
	}
	goto a6
a5:
	dq = *(*int32)(unsafe.Add(a, uint32(P)))
	dr = -1
	if dr < dq {
		goto a8
	}
	ds = dr
a9:
	az = ak + 2
	aA = P + 4
	aB = ds
	aC = dp
	goto n
a8:
	ds = dq
	goto a9
aD:
	gl = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	if gl == 104 {
		goto ba
	}
	dw = j + 1
bb:
	Q = dw
	am = 0
	goto f
aG:
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	switch bR + -117 {
	case 0, 3:
		goto I
	case 1, 2:
		bg = j
		goto u
	default:
	}
	if bR == 111 {
		goto I
	}
	if bR != 100 {
		bg = j
		goto u
	}
I:
	m.StepsLeft = b - 1
	Fn5345(m, 16, 8521362, 0)
	a = m.M
	b = m.StepsLeft
	gk = m.ExcPending
	if gk != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aI:
	Q = j + 1
	am = 2
	goto f
aE:
	dv = 1
	Q = j + dv
	am = dv
	goto f
aH:
	Q = j + 1
	am = 4
	goto f
aF:
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	gj = base.B2i32(bQ == 108)
	if bQ == 108 {
		goto bc
	}
	dt = j + 1
bd:
	if bQ == 108 {
		goto be
	}
	du = 5
bf:
	Q = dt
	am = du
	goto f
bc:
	dt = j + 2
	goto bd
be:
	du = 3
	goto bf
ba:
	dw = j + 2
	goto bb
ay:
	if n != 0 {
		eU = i
		goto bg
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(c)))
	eU = g9 + 12
bg:
	ha = *(*int32)(unsafe.Add(a, uint32(e)))
	hb = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(ha))) = hb
	S = c
	T = n
	U = h
	V = e + 4
	W = d
	X = i
	Y = r
	Z = o
	aa = f
	ab = g
	ac = K
	goto c
aw:
	g7 = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*uint8)(unsafe.Add(a, uint32(d)+14)) = uint8(g7)
	eS = e + 4
	eT = d + 14
	goto aC
D:
	if s == 0 {
		goto bh
	}
	if s != 6 {
		goto e
	}
	cc = (e + 15) & -16
	ik = *(*int64)(unsafe.Add(a, uint32(cc)))
	il = *(*int64)(unsafe.Add(a, uint32(cc)+8))
	m.StepsLeft = b - 1
	io = Fn7258(m, ik, il)
	a = m.M
	b = m.StepsLeft
	ap = cc + 16
	av = io
bi:
	if base.F64_eq(av, av) != 0 {
		goto bj
	}
	y = h
	z = ap
	A = f
	B = g
	C = 8527406
	D = 3
	E = p
	F = 0
	goto b
C:
	if s == 0 {
		goto bk
	}
	if s != 6 {
		goto e
	}
	b9 = (e + 15) & -16
	ii = *(*int64)(unsafe.Add(a, uint32(b9)))
	ij = *(*int64)(unsafe.Add(a, uint32(b9)+8))
	m.StepsLeft = b - 1
	im = Fn7258(m, ii, ij)
	a = m.M
	b = m.StepsLeft
	ao = b9 + 16
	aU = im
bl:
	em = 3
	if base.F64_eq(aU, aU) != 0 {
		goto bm
	}
	bm = ao
	bn = 8460668
	bo = em
	goto l
aA:
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	if k != 0 {
		goto bn
	}
	ck = 8560737
	cl = 6
	cm = 0
	goto s
au:
	switch s + -1 {
	case 0:
		goto bo
	case 1:
		goto bp
	case 2:
		goto bq
	default:
	case 5:
		goto e
	}
	id = int64(*(*uint32)(unsafe.Add(a, uint32(e))))
	aJ = e + 4
	aT = id
w:
	if base.I32_extend8_s(R) == 88 {
		goto br
	}
	dZ = 8642528
bs:
	cR = aT
	d0 = 0
bt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b3 = d0 + -1
	b4 = b3 + o
	gE = int32(*(*uint8)(unsafe.Add(a, uint32(dZ+base.I32_wrap_i64(cR)&15))))
	*(*uint8)(unsafe.Add(a, uint32(b4))) = uint8(gE)
	f0 = int64(uint64(cR) >> (uint(base.I64_extend_i32_u(int32(4))) % 64))
	if f0 != 0 {
		cR = f0
		d0 = b3
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(d+1100))) = 0 - b3
	if x == 0 {
		a7 = b4
		goto J
	}
	gF = *(*int32)(unsafe.Add(a, uint32(d)+1100))
	d1 = gF
	b5 = b4
bu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(f) <= uint32(d1) {
		a7 = b5
		goto J
	}
	d2 = b5 + -1
	gG = 48
	*(*uint8)(unsafe.Add(a, uint32(d2))) = uint8(gG)
	gH = *(*int32)(unsafe.Add(a, uint32(d)+1100))
	d3 = gH + 1
	*(*int32)(unsafe.Add(a, uint32(d)+1100)) = d3
	d1 = d3
	b5 = d2
	goto bu
az:
	switch s + -1 {
	case 0:
		goto bv
	case 1:
		goto bw
	case 2:
		goto bx
	default:
	case 5:
		goto e
	}
	h9 = int64(*(*uint32)(unsafe.Add(a, uint32(e))))
	aI = e + 4
	br = h9
x:
	cQ = br
	dR = 0
by:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b0 = dR + -1
	b1 = b0 + o
	gx = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(cQ)&7)+uint32(_consts[138]))))
	*(*uint8)(unsafe.Add(a, uint32(b1))) = uint8(gx)
	fZ = int64(uint64(cQ) >> (uint(base.I64_extend_i32_u(int32(3))) % 64))
	if fZ != 0 {
		cQ = fZ
		dR = b0
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(d+1100))) = 0 - b0
	if x == 0 {
		a6 = b1
		goto K
	}
	gy = *(*int32)(unsafe.Add(a, uint32(d)+1100))
	b2 = b1
	dS = gy
bz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(f) <= uint32(dS) {
		a6 = b2
		goto K
	}
	dT = b2 + -1
	gz = 48
	*(*uint8)(unsafe.Add(a, uint32(dT))) = uint8(gz)
	gA = *(*int32)(unsafe.Add(a, uint32(d)+1100))
	dU = gA + 1
	*(*int32)(unsafe.Add(a, uint32(d)+1100)) = dU
	b2 = dT
	dS = dU
	goto bz
g:
	dI = 0
	if aG == dI {
		goto bA
	}
	dJ = 0
	fX = O
bB:
	*(*uint8)(unsafe.Add(a, uint32(d+13))) = uint8(dJ)
	dK = dI
	bq = fX
bC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bX = dK + -1
	bY = bX + o
	fY = base.I64_div_u_s(bq, int64(10))
	gr = base.I32_wrap_i64(fY*246+bq) + 48
	*(*uint8)(unsafe.Add(a, uint32(bY))) = uint8(gr)
	if 9 < uint64(bq) {
		dK = bX
		bq = fY
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(d+1100))) = 0 - bX
	if x == 0 {
		aH = bY
		goto L
	}
	gs = *(*int32)(unsafe.Add(a, uint32(d)+1100))
	bZ = bY
	dL = gs
bD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(f) <= uint32(dL) {
		aH = bZ
		goto L
	}
	dM = bZ + -1
	gt = 48
	*(*uint8)(unsafe.Add(a, uint32(dM))) = uint8(gt)
	gu = *(*int32)(unsafe.Add(a, uint32(d)+1100))
	dN = gu + 1
	*(*int32)(unsafe.Add(a, uint32(d)+1100)) = dN
	bZ = dM
	dL = dN
	goto bD
ax:
	switch s + -1 {
	case 0:
		goto bE
	default:
	case 2:
		goto bF
	case 5:
		goto e
	}
	h8 = int64(*(*int32)(unsafe.Add(a, uint32(e))))
	bW = e + 4
	cP = h8
M:
	aG = 0
	L = bW
	O = cP
	goto g
aB:
	switch s + -1 {
	case 0:
		goto bG
	case 1:
		goto bH
	case 2:
		goto bI
	default:
	case 5:
		goto e
	}
	h2 = int64(*(*uint32)(unsafe.Add(a, uint32(e))))
	aG = 1
	L = e + 4
	O = h2
	goto g
at:
	dB = *(*int32)(unsafe.Add(a, uint32(e)))
	bV = *(*int32)(unsafe.Add(a, uint32(dB)+12))
	if uint32(f) < uint32(bV) {
		goto bJ
	}
	dC = bV
bK:
	if x != 0 {
		goto bL
	}
	dD = bV
bM:
	bm = e + 4
	bn = dB + 16
	bo = dD
	goto l
av:
	bS = *(*int32)(unsafe.Add(a, uint32(e)))
	gn = int32(*(*uint8)(unsafe.Add(a, uint32(bS)+8)))
	if gn != 6 {
		goto bN
	}
	gp = *(*int32)(unsafe.Add(a, uint32(bS)))
	bT = gp
	dy = 0
bO:
	bU = *(*int32)(unsafe.Add(a, uint32(bT)+12))
	if uint32(f) < uint32(bU) {
		goto bP
	}
	dz = bU
bQ:
	if x != 0 {
		goto bR
	}
	dA = bU
bS:
	e4 = h
	e5 = e + 4
	e6 = f
	e7 = g
	e8 = bT + 16
	e9 = dA
	fa = p
	fb = dy
	fc = 0
	goto z
bN:
	m.StepsLeft = b - 1
	dx = Fn5123(m, bS)
	a = m.M
	b = m.StepsLeft
	gq = m.ExcPending
	if gq != 0 {
		goto a
	}
	bT = dx
	dy = dx
	goto bO
bP:
	dz = f
	goto bQ
bR:
	dA = dz
	goto bS
bJ:
	dC = f
	goto bK
bL:
	dD = dC
	goto bM
bH:
	h5 = int64(*(*int32)(unsafe.Add(a, uint32(e))))
	aG = 1
	L = e + 4
	O = h5
	goto g
bG:
	dF = (e + 7) & -8
	h4 = *(*int64)(unsafe.Add(a, uint32(dF)))
	aG = 1
	L = dF + 8
	O = h4
	goto g
bI:
	dE = (e + 7) & -8
	h3 = *(*int64)(unsafe.Add(a, uint32(dE)))
	aG = 1
	L = dE + 8
	O = h3
	goto g
bE:
	dH = (e + 7) & -8
	h7 = *(*int64)(unsafe.Add(a, uint32(dH)))
	bW = dH + 8
	cP = h7
	goto M
bF:
	dG = (e + 7) & -8
	h6 = *(*int64)(unsafe.Add(a, uint32(dG)))
	bW = dG + 8
	cP = h6
	goto M
bA:
	fV = 63
	fW = O >> (uint(fV) % 64)
	dJ = base.I32_wrap_i64(int64(uint64(O) >> (uint(fV) % 64)))
	fX = O ^ fW - fW
	goto bB
L:
	gv = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if gv == 117 {
		G = h
		H = L
		I = f
		J = g
		t = aH
		u = p
		v = 0
		ar = 0
		goto d
	}
	gw = int32(*(*uint8)(unsafe.Add(a, uint32(d)+13)))
	if gw != 0 {
		cs = f
		ct = g
		cu = aH
		cv = 45
		cw = L
		goto r
	}
	if a4&1 != 0 {
		goto bT
	}
	if a5&1 != 0 {
		goto bU
	}
	dO = 0
bV:
	cn = f
	co = g
	cp = aH
	cq = dO
	cr = L
	goto A
bT:
	cs = f
	ct = g
	cu = aH
	cv = 43
	cw = L
	goto r
bU:
	dO = 32
	goto bV
bw:
	ic = int64(*(*int32)(unsafe.Add(a, uint32(e))))
	aI = e + 4
	br = ic
	goto x
bv:
	dQ = (e + 7) & -8
	ib = *(*int64)(unsafe.Add(a, uint32(dQ)))
	aI = dQ + 8
	br = ib
	goto x
bx:
	dP = (e + 7) & -8
	ia = *(*int64)(unsafe.Add(a, uint32(dP)))
	aI = dP + 8
	br = ia
	goto x
K:
	dV = 0
	if aE&1 == dV {
		e0 = dV
		goto B
	}
	gB = int32(*(*uint8)(unsafe.Add(a, uint32(a6))))
	if gB == 48 {
		e0 = 0
		goto B
	}
	dW = a6 + -1
	gC = 48
	*(*uint8)(unsafe.Add(a, uint32(dW))) = uint8(gC)
	gD = *(*int32)(unsafe.Add(a, uint32(d)+1100))
	y = h
	z = aI
	A = f
	B = g
	C = dW
	D = gD + 1
	E = p
	F = 0
	goto b
bp:
	ih = int64(*(*int32)(unsafe.Add(a, uint32(e))))
	aJ = e + 4
	aT = ih
	goto w
bo:
	dY = (e + 7) & -8
	ig = *(*int64)(unsafe.Add(a, uint32(dY)))
	aJ = dY + 8
	aT = ig
	goto w
bq:
	dX = (e + 7) & -8
	ie = *(*int64)(unsafe.Add(a, uint32(dX)))
	aJ = dX + 8
	aT = ie
	goto w
br:
	dZ = 8642560
	goto bs
J:
	d4 = 0
	if (aE^-1|base.B2i32(aT == 0))&1 != d4 {
		G = h
		H = aJ
		I = f
		J = g
		t = a7
		u = p
		v = 0
		ar = d4
		goto d
	}
	gI = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	d5 = a7 + -2
	gJ = 48
	*(*uint8)(unsafe.Add(a, uint32(d5))) = uint8(gJ)
	*(*uint8)(unsafe.Add(a, uint32(a7+-1))) = uint8(gI)
	gK = *(*int32)(unsafe.Add(a, uint32(d)+1100))
	y = h
	z = aJ
	A = f
	B = g
	C = d5
	D = gK + 2
	E = p
	F = 0
	goto b
bn:
	if x != 0 {
		goto bW
	}
	d6 = 0
	if k&3 == d6 {
		an = k
		goto h
	}
	gL = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if gL != 0 {
		goto bX
	}
	eh = k - k
bY:
	ck = k
	cl = eh
	cm = d6
	goto s
bW:
	ei = 0
	m.StepsLeft = b - 1
	ej = Fn7206(m, k, ei, f)
	a = m.M
	b = m.StepsLeft
	if ej != 0 {
		goto bZ
	}
	ek = f
b0:
	ck = k
	cl = ek
	cm = ei
	goto s
i:
	eh = aK - k
	goto bY
h:
	d8 = an + -5
	d9 = an + -4
b1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ea = 4
	eb = d8 + ea
	b7 = d9 + ea
	ec = *(*int32)(unsafe.Add(a, uint32(b7)))
	ed = -2139062144
	if (16843008-ec|ec)&ed == ed {
		d8 = eb
		d9 = b7
		goto b1
	}
	ee = eb
	b8 = b7
b2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ef = 1
	eg = ee + ef
	gP = int32(*(*uint8)(unsafe.Add(a, uint32(b8))))
	if gP != 0 {
		ee = eg
		b8 = b8 + ef
		goto b2
	}
	aK = eg
	goto i
bX:
	a8 = k + 1
	if a8&3 == 0 {
		an = a8
		goto h
	}
	gM = int32(*(*uint8)(unsafe.Add(a, uint32(a8))))
	if gM == 0 {
		aK = a8
		goto i
	}
	a9 = k + 2
	if a9&3 == 0 {
		an = a9
		goto h
	}
	gN = int32(*(*uint8)(unsafe.Add(a, uint32(a9))))
	if gN == 0 {
		aK = a9
		goto i
	}
	d7 = 3
	ba = k + d7
	if ba&d7 == 0 {
		an = ba
		goto h
	}
	gO = int32(*(*uint8)(unsafe.Add(a, uint32(ba))))
	if gO == 0 {
		aK = ba
		goto i
	}
	b6 = k + 4
	if b6&3 != 0 {
		aK = b6
		goto i
	}
	an = b6
	goto h
bZ:
	ek = ej - k
	goto b0
bk:
	el = (e + 7) & -8
	in = *(*float64)(unsafe.Add(a, uint32(el)))
	ao = el + 8
	aU = in
	goto bl
bm:
	if base.F64_ne(base.F64_abs(aU), math.Float64frombits(uint64(0x7ff0000000000000))) == 0 {
		bm = ao
		bn = 8475189
		bo = em
		goto l
	}
	if g != 0 {
		aL = g
		ca = R
		goto b3
	}
	gQ = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	aL = 10416756
	ca = gQ
b3:
	en = ca & 255
	if en == 102 {
		goto b4
	}
	eo = ca
b5:
	if en != 102 {
		ep = 46
		goto b6
	}
	gR = *(*int32)(unsafe.Add(a, uint32(aL)))
	gS = int32(*(*uint8)(unsafe.Add(a, uint32(gR))))
	ep = gS
b6:
	if x != 0 {
		goto b7
	}
	eq = 6
b8:
	m.StepsLeft = b - 1
	cb = Fn531(m, base.I32_extend8_s(eo), aU, aE&1, eq, base.I32_extend8_s(ep), d+13, r, d+1100)
	a = m.M
	b = m.StepsLeft
	gT = m.ExcPending
	if gT != 0 {
		goto a
	}
	gU = int32(*(*uint8)(unsafe.Add(a, uint32(d)+13)))
	if gU == 0 {
		goto b9
	}
	cx = ao
	cy = f
	cz = aL
	cA = cb
	cB = 45
	goto q
b4:
	eo = 70
	goto b5
b7:
	eq = f
	goto b8
b9:
	if a4&1 != 0 {
		goto ap
	}
	if a5&1 != 0 {
		goto ca
	}
	er = 0
cb:
	bh = ao
	bi = f
	bj = aL
	bk = cb
	bl = er
	goto m
ca:
	er = 32
	goto cb
bh:
	es = (e + 7) & -8
	ip = *(*float64)(unsafe.Add(a, uint32(es)))
	ap = es + 8
	av = ip
	goto bi
bj:
	if base.F64_ne(base.F64_abs(av), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto cc
	}
	et = base.F64_gt(av, float64(0))
	if et != 0 {
		goto cd
	}
	eu = 8530352
ce:
	if et != 0 {
		goto cf
	}
	ev = 4
cg:
	bm = ap
	bn = eu
	bo = ev
	goto l
cc:
	ew = 1
	if uint32(ew) < uint32(f) {
		goto ch
	}
	ex = ew
ci:
	if g != 0 {
		aM = g
		cd = R
		goto cj
	}
	gV = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	aM = 10416756
	cd = gV
cj:
	if x != 0 {
		goto ck
	}
	aN = 6
cl:
	ey = 46
	ez = cd & 255
	if ez == 72 {
		ce = ey
		goto N
	}
	if ez == 107 {
		ce = ey
		goto N
	}
	gW = *(*int32)(unsafe.Add(a, uint32(aM)))
	gX = int32(*(*uint8)(unsafe.Add(a, uint32(gW))))
	ce = gX
N:
	if uint32((cd+-71)&255) < 2 {
		goto cm
	}
	eA = 101
cn:
	m.StepsLeft = b - 1
	eB = Fn167(m, av, aN, base.I32_extend8_s(ce), eA, r)
	a = m.M
	b = m.StepsLeft
	gY = m.ExcPending
	if gY != 0 {
		goto a
	}
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(eB))))
	gZ = base.B2i32(eC == 45)
	l = eB + gZ
	if l&3 == 0 {
		aq = l
		goto j
	}
	g0 = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if g0 != 0 {
		goto co
	}
	be = l - l
cp:
	*(*int32)(unsafe.Add(a, uint32(d)+1100)) = be
	if a5&1 != 0 {
		goto cq
	}
	eN = 0
cr:
	if a4&1 != 0 {
		goto cs
	}
	eO = eN
ct:
	if eC == 45 {
		goto cu
	}
	bf = eO
cv:
	if aE&1 == 0 {
		bh = ap
		bi = aN
		bj = aM
		bk = l
		bl = bf
		goto m
	}
	eP = 46
	m.StepsLeft = b - 1
	eQ = Fn7212(m, l, eP)
	a = m.M
	b = m.StepsLeft
	g5 = int32(*(*uint8)(unsafe.Add(a, uint32(eQ))))
	if g5 == eP {
		goto cw
	}
	eR = 0
cx:
	if eR != 0 {
		bh = ap
		bi = aN
		bj = aM
		bk = l
		bl = bf
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(d)+1100)) = be + 1
	g6 = 46
	*(*uint8)(unsafe.Add(a, uint32(l+be))) = uint8(g6)
	bh = ap
	bi = aN
	bj = aM
	bk = l
	bl = bf
	goto m
cd:
	eu = 8530353
	goto ce
cf:
	ev = 3
	goto cg
ch:
	ex = f
	goto ci
ck:
	aN = ex
	goto cl
cm:
	eA = 69
	goto cn
k:
	be = aO - l
	goto cp
j:
	eE = aq + -5
	eF = aq + -4
cy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eG = 4
	eH = eE + eG
	cg = eF + eG
	eI = *(*int32)(unsafe.Add(a, uint32(cg)))
	eJ = -2139062144
	if (16843008-eI|eI)&eJ == eJ {
		eE = eH
		eF = cg
		goto cy
	}
	eK = eH
	ch = cg
cz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eL = 1
	eM = eK + eL
	g4 = int32(*(*uint8)(unsafe.Add(a, uint32(ch))))
	if g4 != 0 {
		eK = eM
		ch = ch + eL
		goto cz
	}
	aO = eM
	goto k
co:
	bb = l + 1
	if bb&3 == 0 {
		aq = bb
		goto j
	}
	g1 = int32(*(*uint8)(unsafe.Add(a, uint32(bb))))
	if g1 == 0 {
		aO = bb
		goto k
	}
	bc = l + 2
	if bc&3 == 0 {
		aq = bc
		goto j
	}
	g2 = int32(*(*uint8)(unsafe.Add(a, uint32(bc))))
	if g2 == 0 {
		aO = bc
		goto k
	}
	eD = 3
	bd = l + eD
	if bd&eD == 0 {
		aq = bd
		goto j
	}
	g3 = int32(*(*uint8)(unsafe.Add(a, uint32(bd))))
	if g3 == 0 {
		aO = bd
		goto k
	}
	cf = l + 4
	if cf&3 != 0 {
		aO = cf
		goto k
	}
	aq = cf
	goto j
cq:
	eN = 32
	goto cr
cs:
	eO = 43
	goto ct
cu:
	bf = 45
	goto cv
cw:
	eR = eQ
	goto cx
ar:
	eZ = cj + -2
	hd = 30768
	*(*uint16)(unsafe.Add(a, uint32(eZ))) = uint16(hd)
	he = *(*int32)(unsafe.Add(a, uint32(d)+1100))
	y = bg
	z = eW
	A = f
	B = g
	C = eZ
	D = he + 2
	E = 32
	F = 0
	goto b
O:
	cK = *(*int32)(unsafe.Add(a, uint32(c)))
	if cK == 0 {
		cM = aR
		goto cA
	}
	fE = *(*int32)(unsafe.Add(a, uint32(cK)+12))
	cL = fE + aR
	hI = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(cL) < uint32(hI) {
		fG = cL
		fH = cK
		fI = fE
		goto cB
	}
	cM = cL
cA:
	m.StepsLeft = b - 1
	Fn5447(m, c, cM)
	a = m.M
	b = m.StepsLeft
	hJ = m.ExcPending
	if hJ != 0 {
		goto a
	}
	fF = *(*int32)(unsafe.Add(a, uint32(c)))
	hK = *(*int32)(unsafe.Add(a, uint32(fF)+12))
	fG = cM
	fH = fF
	fI = hK
cB:
	if aR == 0 {
		goto cC
	}
	base.MemoryCopy(m, fH+fI+16, fD, aR)
cC:
	hL = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(hL)+12)) = fG
	q = fC
	goto aj
y:
	if n == 0 {
		fC = K
		fD = t
		aR = bp
		goto O
	}
	fx = K
	fy = t
	at = bp
	goto af
X:
	if aP != 0 {
		goto cD
	}
	cE = 1
cE:
	m.StepsLeft = b - 1
	Fn5447(m, c, cE)
	a = m.M
	b = m.StepsLeft
	hp = m.ExcPending
	if hp != 0 {
		goto a
	}
	hq = *(*int32)(unsafe.Add(a, uint32(c)))
	fh = hq
	cF = cE
cF:
	*(*uint8)(unsafe.Add(a, uint32(fh+cF+15))) = uint8(fe)
	hr = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(hr)+12)) = cF
	goto aa
cD:
	hn = *(*int32)(unsafe.Add(a, uint32(aP)+12))
	cD = hn + 1
	ho = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(cD) < uint32(ho) {
		fh = aP
		cF = cD
		goto cF
	}
	cE = cD
	goto cE
ab:
	if aQ != 0 {
		goto cG
	}
	fr = as
cH:
	m.StepsLeft = b - 1
	Fn5447(m, c, fr)
	a = m.M
	b = m.StepsLeft
	hA = m.ExcPending
	if hA != 0 {
		goto a
	}
	hB = *(*int32)(unsafe.Add(a, uint32(d)+1100))
	fs = *(*int32)(unsafe.Add(a, uint32(c)))
	hC = *(*int32)(unsafe.Add(a, uint32(fs)+12))
	cI = N - hB
	ft = fs
	fu = hC
cI:
	if cI == 0 {
		goto cJ
	}
	base.MemoryFill(m, ft+fu+16, u, cI)
cJ:
	fv = *(*int32)(unsafe.Add(a, uint32(c)))
	fw = *(*int32)(unsafe.Add(a, uint32(d)+1100))
	hD = *(*int32)(unsafe.Add(a, uint32(fv)+12))
	*(*int32)(unsafe.Add(a, uint32(fv)+12)) = N - fw + hD
	fC = N
	fD = cG
	aR = fw
	goto O
cG:
	fp = *(*int32)(unsafe.Add(a, uint32(aQ)+12))
	fq = fp + as
	hz = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(fq) < uint32(hz) {
		cI = as
		ft = aQ
		fu = fp
		goto cI
	}
	fr = fq
	goto cH
ak:
	if aS != 0 {
		goto cK
	}
	fP = au
cL:
	m.StepsLeft = b - 1
	Fn5447(m, c, fP)
	a = m.M
	b = m.StepsLeft
	hU = m.ExcPending
	if hU != 0 {
		goto a
	}
	hV = *(*int32)(unsafe.Add(a, uint32(d)+1100))
	fQ = *(*int32)(unsafe.Add(a, uint32(c)))
	hW = *(*int32)(unsafe.Add(a, uint32(fQ)+12))
	cO = q - hV
	fR = fQ
	fS = hW
cM:
	if cO == 0 {
		goto cN
	}
	base.MemoryFill(m, fR+fS+16, u, cO)
cN:
	fT = *(*int32)(unsafe.Add(a, uint32(c)))
	hX = *(*int32)(unsafe.Add(a, uint32(d)+1100))
	hY = *(*int32)(unsafe.Add(a, uint32(fT)+12))
	*(*int32)(unsafe.Add(a, uint32(fT)+12)) = q - hX + hY
	goto p
cK:
	fN = *(*int32)(unsafe.Add(a, uint32(aS)+12))
	fO = fN + au
	hT = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(fO) < uint32(hT) {
		cO = au
		fR = aS
		fS = fN
		goto cM
	}
	fP = fO
	goto cL
}
func Fn5531(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h8, d, dq, x, cv, h9, aP, eq, ia, er, dr, bu, ib, bv, ic, id int32
	var ie, ig, ih, ii, ij, cw, n, aQ, ax, ds, es, ay, et, ik, il, eu int32
	var cx, im, a0, cy, ev, ew, aR, in, dt, a1, g, du, h, ex, cz, O int32
	var ey, a2, ez, cA, aS, dv, cB, io, ip, cC, iq, ir, is, cD, it, eA int32
	var iu, iv, iw, cE, ix, eB, bw, bx, cF, cG, k, eC, eD, eE, aT, iy int32
	var a3, cH, cI, dw, iz, a4, eF, dx, dy, dz, eG, eH, iA, iB, eI, eJ int32
	var iC, iD, iE, iF, iG, eK, eL, cJ, eM, eN, eO, eP, eQ, eR, iH, cK int32
	var eS, eT, dA, eU, cL, iI, iJ, iK, iL, iM, iN, iO, iP, dB, iQ, eV int32
	var eW, dC, eX, eY, eZ, dD, dE, by, cM, ar, bz, dF, dG, iR, iS, iT int32
	var e0, e1, a5, a6, aU, bA, e2, as, dH, dI, iU, iV, iW, a7, a8, e3 int32
	var cN, bB, iX, dJ, iY, iZ, i0, i1, i2, i, i3, c, i4, ad, i5, i6 int32
	var i7, dK, bC, cO, i8, q, i9, cP, ja, dL, bD, jb, jc, dM, bE, dN int32
	var bF, ae, jd, bG, je, e4, jf, jg, jh, ji, jj, at, jk, jl, jm, jn int32
	var jo, e5, jp, cQ, jq, e6, jr, y, js, jt, ju, jv, jw, jx, jy, az int32
	var jz, aA, jA, jB, jC, jD, jE, bH, bI, a9, ba, e, bJ, af, ag, jF int32
	var r, cR, e7, F, jG, bK, jH, jI, e8, jJ, jK, dO, e9, jL, fa, jM int32
	var fb, jN, ah, fc, jO, fd, fe, jP, ff, fg, aB, fh, fi, fj, jQ, jR int32
	var jS, jT, bb, jU, s, cS, fk, G, jV, bL, jW, jX, fl, jY, jZ, dP int32
	var fm, j0, fn, j1, fo, j2, ai, fp, j3, fq, fr, j4, fs, ft, aC, fu int32
	var fv, fw, j5, j6, j7, j8, t, dQ, j9, cT, fx, ka, o, fy, kb, bM int32
	var fz, fA, bN, kc, bO, fB, fC, bP, kd, bQ, fD, fE, fF, bR, ke, fG int32
	var aD, P, Q, kf, cU, dR, kg, fH, fI, fJ, dS, dT, cV, bc, bd, cW int32
	var fK, kh, fL, cX, fM, fN, bS, dU, fO, ki, bT, fP, fQ, bU, kj, bV int32
	var fR, fS, bW, kk, bX, fT, fU, fV, bY, kl, fW, aE, R, S, km, cY int32
	var dV, kn, fX, fY, fZ, dW, dX, cZ, be, bf, c0, f0, ko, f1, c1, f2 int32
	var f3, bg, dY, f4, f5, f6, f7, kp, bZ, f8, f9, b0, kq, b1, ga, gb int32
	var b2, kr, b3, gc, gd, ge, b4, ks, gf, aF, T, U, kt, c2, dZ, ku int32
	var gg, gh, gi, d0, d1, c3, bh, bi, c4, gj, kv, gk, d2, gl, b5, d3 int32
	var d4, gm, gn, kw, C, c5, gp, aj, aG, H, kx, b6, ky, kz, gq, kA int32
	var kB, d5, gr, kC, gs, kD, gt, kE, gu, kF, ak, al, gv, kG, gw, gx int32
	var kH, gy, gz, aH, gA, gB, d6, gC, kI, kJ, kK, kL, bj, kM, D, c6 int32
	var gD, am, aI, I, kN, b7, kO, kP, gE, kQ, kR, d7, gF, kS, gG, kT int32
	var gH, kU, gI, kV, an, ao, gJ, kW, gK, gL, kX, gM, gN, aJ, gO, gP int32
	var c7, kY, kZ, k0, k1, aV, gQ, gR, k2, gS, gT, A, k3, k4, k5, au int32
	var k6, k7, d8, B, V, aW, aX, gU, d9, k8, w, z, gV, k9, b8, gW int32
	var gX, b9, la, ca, gY, gZ, cb, lb, cc, g0, g1, g2, cd, lc, g3, aK int32
	var W, X, ld, c8, ea, le, g4, g5, g6, eb, ec, c9, bk, bl, da, g7 int32
	var lf, g8, ce, g9, lg, cf, ha, hb, cg, lh, ch, hc, hd, ci, li, cj int32
	var he, hf, hg, ck, lj, hh, aL, Y, Z, lk, db, ed, ll, hi, hj, hk int32
	var ee, ef, dc, bm, bn, dd, hl, lm, hm, eg, hn, ho, de, bo, bp, bq int32
	var cl, cm, cn, co, av, J, f, hp, hq, cp, eh, ln, lo, lp, ei, lq int32
	var lr, hr, hs, aM, ls, aN, ht, hu, hv, br, lt, lu, K, df, hw, L int32
	var lv, cq, lw, lx, hx, ly, lz, ej, hy, lA, hz, lB, hA, lC, ap, hB int32
	var lD, hC, hD, lE, hE, hF, aO, hG, hH, hI, lF, lG, lH, lI, hJ, lJ int32
	var lK, lL, lM, hK, lN, hL, N, aq, aw, E, aa, ab, bs, ek, hM, hN int32
	var cr, lO, l, el, j, hO, dg, ac, hP, bt, hQ, dh, aY, em, di, lP int32
	var lQ, dj, lR, lS, lT, dk, lU, hR, lV, lW, lX, dl, lY, hS, cs, ct int32
	var dm, dn, p, hT, hU, hV, hW, aZ, do, dp, cu, hX, lZ, hY, l7, l8 int32
	var en, l9, hZ, h0, h1, eo, ma, mb, ep, mc, h2, md, me, mf, mg, h3 int32
	var h4, h5, h6, u, v int32
	var mh, mi, h7 int64
	h8 = m.G0
	d = h8 - 240
	m.G0 = d
	if l4&536584128 != 0 {
		u = d
		v = -34
		goto c
	}
	dq = -51
	if l5 == 0 {
		u = d
		v = dq
		goto c
	}
	if l0 == 0 {
		u = d
		v = dq
		goto c
	}
	if l1|l2 != 0 {
		goto aN
	}
	x = 8581403
aO:
	if x == 0 {
		u = d
		v = dq
		goto c
	}
	if l2 != -1 {
		aP = l2
		eq = 0
		goto ae
	}
	cv = 0
aP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h9 = int32(*(*uint8)(unsafe.Add(a, uint32(x+cv))))
	if h9 == 0 {
		goto aQ
	}
	cv = cv + 1
	goto aP
c:
	m.G0 = u + 240
	m.StepsLeft = b
	return v
aN:
	x = l1
	goto aO
ae:
	if uint32(l3) <= uint32(aP) {
		goto aR
	}
	u = d
	v = -33
	goto c
aQ:
	aP = cv
	eq = 1
	goto ae
aR:
	ia = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if ia != 1346589253 {
		u = d
		v = -31
		goto c
	}
	er = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if er&7 != 1 {
		u = d
		v = -32
		goto c
	}
	if l4&32 != 0 {
		goto aS
	}
	dr = int32(uint32(l4)>>4) & 1
aT:
	*(*uint16)(unsafe.Add(a, uint32(d)+68)) = uint16(dr)
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if dr == 0 {
		goto aU
	}
	if (bu|l4)&536870912 != 0 {
		u = d
		v = -34
		goto c
	}
aU:
	if l6 == 0 {
		goto V
	}
	ib = *(*int32)(unsafe.Add(a, uint32(l6)+28))
	if ib == -1 {
		goto V
	}
	if bu&8388608 != 0 {
		goto V
	}
	u = d
	v = -56
	goto c
aS:
	dr = 2
	goto aT
V:
	bv = bu & 524288
	ic = int32(*(*uint8)(unsafe.Add(a, uint32(l5)+49)))
	if ic&1 == 0 {
		goto aV
	}
	id = *(*int32)(unsafe.Add(a, uint32(l5)+16))
	ie = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	ig = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	m.StepsLeft = b - 1
	m.T0[ig].(func(*base.Module, int32, int32))(m, id, ie)
	a = m.M
	b = m.StepsLeft
	ih = m.ExcPending
	if ih != 0 {
		goto w
	}
	ii = int32(*(*uint8)(unsafe.Add(a, uint32(l5)+49)))
	ij = ii & 254
	*(*uint8)(unsafe.Add(a, uint32(l5)+49)) = uint8(ij)
aV:
	cw = 0
	*(*int32)(unsafe.Add(a, uint32(l5)+44)) = cw
	*(*int32)(unsafe.Add(a, uint32(l5)+16)) = cw
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = x
	n = l5 + 44
	aQ = x + aP
	ax = x + l3
	if bv == cw {
		a3 = aQ
		cH = ax
		cI = cw
		goto K
	}
	ds = bu & 67108864
	if l4&1073741824 == 0 {
		goto aW
	}
	es = 0
	if ds == es {
		a3 = aQ
		cH = ax
		cI = es
		goto K
	}
aW:
	if ds == 0 {
		goto aX
	}
	ay = ax
	et = 1
aY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(aQ) <= uint32(ay) {
		goto af
	}
	ik = int32(*(*int8)(unsafe.Add(a, uint32(ay))))
	if -65 < ik {
		goto af
	}
	ay = ay + 1
	et = 0
	goto aY
w:
	m.StepsLeft = b
	return 0
K:
	*(*int32)(unsafe.Add(a, uint32(d)+200)) = x
	*(*int32)(unsafe.Add(a, uint32(d)+176)) = 2
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = x
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = l3
	if l6 != 0 {
		goto aZ
	}
	dw = l0
a0:
	iz = *(*int32)(unsafe.Add(a, uint32(dw)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = iz
	mh = *(*int64)(unsafe.Add(a, uint32(dw)))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = mh
	*(*int32)(unsafe.Add(a, uint32(d)+92)) = a3
	*(*int32)(unsafe.Add(a, uint32(d)+204)) = a3 - x
	if l6 != 0 {
		goto a1
	}
	a4 = 10181408
a2:
	mi = *(*int64)(unsafe.Add(a, uint32(a4)+12))
	*(*int64)(unsafe.Add(a, uint32(d)+164)) = base.I64_rotl(mi, int64(32))
	eF = *(*int32)(unsafe.Add(a, uint32(a4)+28))
	dx = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	*(*int32)(unsafe.Add(a, uint32(d)+160)) = d + 176
	*(*int32)(unsafe.Add(a, uint32(d)+236)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+96)) = aQ
	dy = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	dz = 1
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = int32(uint32(dx)>>12) & dz
	h7 = 0
	*(*int64)(unsafe.Add(a, uint32(d)+144)) = h7
	*(*int32)(unsafe.Add(a, uint32(d)+136)) = dy
	*(*int64)(unsafe.Add(a, uint32(d)+112)) = h7
	eG = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+110)))
	*(*uint16)(unsafe.Add(a, uint32(d)+72)) = uint16(eG)
	eH = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+108)))
	*(*uint16)(unsafe.Add(a, uint32(d)+74)) = uint16(eH)
	iA = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+96)))
	*(*uint16)(unsafe.Add(a, uint32(d)+70)) = uint16(iA)
	iB = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+100)))
	if iB != 0 {
		goto a3
	}
	eI = int32(uint32(dx)>>13) & dz
a4:
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = eI
	eJ = l0 + 112
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = eJ
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = eJ + eH*eG
	iC = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+98)))
	switch iC + -1 {
	case 0:
		goto a5
	case 1:
		goto a6
	case 2:
		goto a7
	case 3:
		goto a8
	case 4:
		goto a9
	case 5:
		goto ba
	default:
		u = d
		v = -44
		goto c
	}
W:
	g = dt
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	du = x + aP - g
	h = g
bb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if du != 0 {
		goto bc
	}
	k = 0
a:
	*(*int32)(unsafe.Add(a, uint32(l5)+52)) = k
	if k != 0 {
		goto bd
	}
	a3 = aQ
	cH = a1
	cI = 0
	goto K
ah:
	im = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+100)))
	a0 = cx
	cy = im
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cy == 0 {
		dt = a0
		a1 = cx
		goto W
	}
	if uint32(a0) <= uint32(x) {
		dt = a0
		a1 = cx
		goto W
	}
	ev = -1
	ew = cy + ev
	aR = a0 + ev
be:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = aR
	if uint32(aR) <= uint32(x) {
		a0 = aR
		cy = ew
		goto ai
	}
	in = int32(*(*int8)(unsafe.Add(a, uint32(aR))))
	if -64 <= in {
		a0 = aR
		cy = ew
		goto ai
	}
	aR = aR + -1
	goto be
af:
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = ay
	if et&1 == 0 {
		dt = ay
		a1 = ay
		goto W
	}
	cx = ay
	goto ah
aX:
	if uint32(aP) <= uint32(l3) {
		goto aj
	}
	il = int32(*(*int8)(unsafe.Add(a, uint32(ax))))
	if -65 < il {
		goto aj
	}
	if l3 != 0 {
		goto bf
	}
	eu = -22
bg:
	u = d
	v = eu
	goto c
aj:
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = ax
	cx = ax
	goto ah
bf:
	eu = -36
	goto bg
bc:
	ex = -1
	cz = du + ex
	O = int32(*(*int8)(unsafe.Add(a, uint32(h))))
	if ex < O {
		cF = cz
		cG = h
		goto L
	}
	if 4294967231 < uint32(O) {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = h - g
	k = -22
	goto a
L:
	du = cF
	h = cG + 1
	goto bb
bh:
	if !(uint32(O) < 4294967294) {
		*(*int32)(unsafe.Add(a, uint32(n))) = h - g
		k = -23
		goto a
	}
	ey = O & 255
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(ey&63)+uint32(_consts[139]))))
	if uint32(a2) <= uint32(cz) {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = h - g
	ez = a2 + (cz ^ -1)
	if uint32(ez&255) < 5 {
		goto bj
	}
bi:
	cA = h + 1
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	if aS&192 == 128 {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = cA + (g ^ -1)
	k = -8
	goto a
ak:
	cF = dv
	cG = cA
	goto L
al:
	cF = dv
	cG = cB
	goto L
am:
	cF = dv
	cG = cC
	goto L
bj:
	k = -3 - ez&255
	goto a
bk:
	dv = cz - a2
	switch a2 + -1 {
	case 0:
		goto bl
	case 1:
		goto bm
	case 2:
		goto bn
	case 3:
		goto bo
	case 4:
		goto bp
	default:
	}
	if uint32(a2) < 4 {
		goto ak
	}
	bw = -14
	bx = cA
M:
	*(*int32)(unsafe.Add(a, uint32(n))) = bx - (a2 + g)
	k = bw
	goto a
bp:
	iu = int32(*(*int8)(unsafe.Add(a, uint32(h)+2)))
	if iu < -64 {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = h + 2 - g + -2
	k = -9
	goto a
bo:
	ir = int32(*(*int8)(unsafe.Add(a, uint32(h)+2)))
	if ir < -64 {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = h + 2 - g + -2
	k = -9
	goto a
bn:
	ip = int32(*(*int8)(unsafe.Add(a, uint32(h)+2)))
	if ip < -64 {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = h - g
	k = -9
	goto a
bm:
	cB = h + 2
	io = int32(*(*int8)(unsafe.Add(a, uint32(h)+2)))
	if io < -64 {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = cB - g + -2
	k = -9
	goto a
bl:
	if ey&62 != 0 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = cA + (g ^ -1)
	k = -17
	goto a
bt:
	if O != -32 {
		goto bu
	}
	if aS&32 == 0 {
		*(*int32)(unsafe.Add(a, uint32(n))) = cB - g + -2
		k = -18
		goto a
	}
bu:
	if O != -19 {
		goto al
	}
	if uint32(aS) < 160 {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = cB - g + -2
	k = -16
	goto a
bs:
	cC = h + 3
	iq = int32(*(*int8)(unsafe.Add(a, uint32(h)+3)))
	if !(iq < -64) {
		*(*int32)(unsafe.Add(a, uint32(n))) = cC - g + -3
		k = -10
		goto a
	}
	if O != -16 {
		goto bv
	}
	if aS&48 == 0 {
		*(*int32)(unsafe.Add(a, uint32(n))) = cC - g + -3
		k = -19
		goto a
	}
bv:
	if 4294967284 < uint32(O) {
		goto bw
	}
	if O != -12 {
		goto am
	}
	if uint32(aS) < 144 {
		goto am
	}
bw:
	*(*int32)(unsafe.Add(a, uint32(n))) = cC - g + -3
	k = -15
	goto a
br:
	is = int32(*(*int8)(unsafe.Add(a, uint32(h)+3)))
	if !(is < -64) {
		*(*int32)(unsafe.Add(a, uint32(n))) = h + 3 - g + -3
		k = -10
		goto a
	}
	cD = h + 4
	it = int32(*(*int8)(unsafe.Add(a, uint32(h)+4)))
	if !(it < -64) {
		*(*int32)(unsafe.Add(a, uint32(n))) = cD - g + -4
		k = -11
		goto a
	}
	eA = -13
	if O != -8 {
		bw = eA
		bx = cD
		goto M
	}
	if aS&56 != 0 {
		bw = eA
		bx = cD
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = cD - g + -4
	k = -20
	goto a
bq:
	iv = int32(*(*int8)(unsafe.Add(a, uint32(h)+3)))
	if !(iv < -64) {
		*(*int32)(unsafe.Add(a, uint32(n))) = h + 3 - g + -3
		k = -10
		goto a
	}
	iw = int32(*(*int8)(unsafe.Add(a, uint32(h)+4)))
	if !(iw < -64) {
		*(*int32)(unsafe.Add(a, uint32(n))) = h + 4 - g + -4
		k = -11
		goto a
	}
	cE = h + 5
	ix = int32(*(*int8)(unsafe.Add(a, uint32(h)+5)))
	if !(ix < -64) {
		*(*int32)(unsafe.Add(a, uint32(n))) = cE - g + -5
		k = -12
		goto a
	}
	eB = -14
	if O != -4 {
		bw = eB
		bx = cE
		goto M
	}
	if aS&60 != 0 {
		bw = eB
		bx = cE
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = cE - g + -5
	k = -21
	goto a
bd:
	eC = *(*int32)(unsafe.Add(a, uint32(n)))
	eD = g - x + eC
	*(*int32)(unsafe.Add(a, uint32(n))) = eD
	if ds == 0 {
		u = d
		v = k
		goto c
	}
	if 0 < k {
		u = d
		v = k
		goto c
	}
	eE = x + eD
	if !(uint32(eE) < uint32(a1)) {
		a3 = eE
		cH = a1
		cI = 2
		goto K
	}
	aT = 1 + (eC + g)
bx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = aT
	if !(uint32(aT) < uint32(a1)) {
		g = aT
		goto ag
	}
	iy = int32(*(*int8)(unsafe.Add(a, uint32(aT))))
	if -64 <= iy {
		g = aT
		goto ag
	}
	aT = aT + 1
	goto bx
aZ:
	dw = l6
	goto a0
a1:
	a4 = l6
	goto a2
a3:
	eI = dz
	goto a4
q:
	eK = *(*int32)(unsafe.Add(a, uint32(a4)+32))
	eL = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if uint32(eK) < uint32(eL) {
		goto by
	}
	cJ = eL
bz:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = cJ
	eM = *(*int32)(unsafe.Add(a, uint32(a4)+36))
	eN = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if uint32(eM) < uint32(eN) {
		goto bA
	}
	eO = eN
bB:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = eO
	eP = *(*int32)(unsafe.Add(a, uint32(a4)+40))
	eQ = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if uint32(eP) < uint32(eQ) {
		goto bC
	}
	eR = eQ
bD:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = eR
	iH = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+104)))
	cK = (iH<<3 + 91) & 1048568
	eS = cK * 10
	eT = 20480
	if uint32(eT) < uint32(eS) {
		goto bE
	}
	dA = eT
bF:
	if uint32(int32(uint32(dA)>>10)) <= uint32(cJ) {
		cL = dA
		goto an
	}
	eU = cJ << 10
	if uint32(cK) <= uint32(eU) {
		cL = eU
		goto an
	}
	u = d
	v = -63
	goto c
a9:
	*(*int32)(unsafe.Add(a, uint32(d)+148)) = 2
	goto q
a8:
	*(*int32)(unsafe.Add(a, uint32(d)+148)) = 1
	goto q
a7:
	iG = 2573
	*(*uint16)(unsafe.Add(a, uint32(d)+156)) = uint16(iG)
	*(*int32)(unsafe.Add(a, uint32(d)+152)) = 2
	goto q
ba:
	iF = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+156)) = uint8(iF)
	*(*int32)(unsafe.Add(a, uint32(d)+152)) = 1
	goto q
a6:
	iE = 10
	*(*uint8)(unsafe.Add(a, uint32(d)+156)) = uint8(iE)
	*(*int32)(unsafe.Add(a, uint32(d)+152)) = 1
	goto q
a5:
	iD = 13
	*(*uint8)(unsafe.Add(a, uint32(d)+156)) = uint8(iD)
	*(*int32)(unsafe.Add(a, uint32(d)+152)) = 1
	goto q
by:
	cJ = eK
	goto bz
bA:
	eO = eM
	goto bB
bC:
	eR = eP
	goto bD
an:
	iI = *(*int32)(unsafe.Add(a, uint32(l5)+28))
	if uint32(iI) < uint32(cL) {
		goto bG
	}
	iJ = *(*int32)(unsafe.Add(a, uint32(l5)+24))
	eV = iJ
bH:
	eW = cK + -88
	if eW == 0 {
		goto bI
	}
	base.MemoryFill(m, eV+88, int32(255), eW)
bI:
	dC = dy | l4
	eX = 256
	eY = bu & 131072
	eZ = dx & 512
	dD = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = dD
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = dD + 832
	dE = dD + eX
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = dE
	by = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	cM = by & 16
	if cM == 0 {
		goto bJ
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	bz = 0
	if by&32 != 0 {
		goto bK
	}
	a5 = ar
	a6 = ar
	aU = bz
x:
	bA = 0
	e2 = by & 128
	if e2 == bA {
		a7 = bA
		a8 = bA
		goto y
	}
	as = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if by&256 != 0 {
		goto bL
	}
	a7 = as
	a8 = as
y:
	if eF == -1 {
		goto bM
	}
	e3 = x + eF
bN:
	cN = 255
	iX = l0
	iY = aP
	i0 = l3
	i2 = l4
	i3 = l5
	i4 = d
	i5 = x
	i7 = eq
	bC = ax + -1
	i8 = bv
	i9 = n
	ja = aQ
	bD = a3
	jc = ax
	bE = cH
	bF = cI
	jd = int32(uint32(bv) >> 19)
	je = d + 152
	jf = base.B2i32(dC < bA) | base.B2i32(dy&eX == bA)
	jh = cK
	jj = dC
	jk = a6 & cN
	jm = eZ
	jo = e3
	jp = cM
	jq = aU
	jr = base.B2i32(-1 < dC)
	js = a5 & cN
	ju = e2
	jw = x + aP
	jy = int32(uint32(er)>>14)&12 | l4
	jz = a8 & cN
	jA = a7 & cN
	jC = int32(uint32(cM) >> 4)
	jE = base.B2i32(cM|aU != 0)
	bB = iX
	dJ = iY
	iZ = i0
	i1 = i2
	i = i3
	c = i4
	ad = i5
	i6 = i7
	dK = bC
	cO = i8
	q = i9
	cP = ja
	dL = bD
	jb = jc
	dM = bE
	dN = bF
	ae = jd
	bG = je
	e4 = jf
	jg = jh
	ji = jj
	at = jk
	jl = jm
	jn = jo
	e5 = jp
	cQ = jq
	e6 = jr
	y = js
	jt = ju
	jv = jw
	jx = jy
	az = jz
	aA = jA
	jB = jC
	jD = jE
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bH = 0
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = bH
	bI = dK
	a9 = bH
	ba = dL
	e = dM
	bJ = bH
	af = bH
	ag = bH
bO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jF = int32(*(*uint8)(unsafe.Add(a, uint32(bB)+66)))
	if jF&1 != 0 {
		cl = ba
		cm = e
		cn = af
		co = ag
		goto z
	}
	if e4 != 0 {
		t = ba
		goto X
	}
	if cO == 0 {
		goto bP
	}
	r = e
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(ba) <= uint32(r) {
		goto N
	}
	cR = *(*int32)(unsafe.Add(a, uint32(c)+92))
	e7 = *(*int32)(unsafe.Add(a, uint32(c)+148))
	if e7 == 0 {
		goto bQ
	}
	if uint32(cR) <= uint32(r) {
		goto O
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if ae == 0 {
		ah = F
		goto r
	}
	if uint32(F) < 192 {
		ah = F
		goto r
	}
	jG = int32(*(*uint8)(unsafe.Add(a, uint32(r)+1)))
	bK = jG & 63
	if F&32 != 0 {
		goto bR
	}
	ah = F<<6&1984 | bK
r:
	if e7 != 2 {
		goto bS
	}
	fc = 1
	switch ah + -10 {
	case 0:
		aB = fc
		goto e
	default:
		fh = 0
	case 3:
		goto bT
	}
bU:
	fi = fh
bV:
	if fi != 0 {
		goto N
	}
O:
	bb = r + 1
bW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(bb) < uint32(ba) {
		goto bX
	}
	r = bb
	goto ap
bE:
	dA = eS
	goto bF
bY:
	mg = *(*int32)(unsafe.Add(a, uint32(c)+116))
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = mg
	switch aZ + 2 {
	case 0, 2:
		goto bZ
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(i)+52)) = aZ
	u = c
	v = aZ
	goto c
b0:
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = ad
	u = c
	v = en
	goto c
b1:
	if eo == 0 {
		goto b2
	}
	base.MemoryCopy(m, ep, ad, eo)
b2:
	md = int32(*(*uint8)(unsafe.Add(a, uint32(i)+49)))
	me = md | 1
	*(*uint8)(unsafe.Add(a, uint32(i)+49)) = uint8(me)
	mf = *(*int32)(unsafe.Add(a, uint32(i)+52))
	u = c
	v = mf
	goto c
aq:
	u = h2
	v = -48
	goto c
bG:
	iK = *(*int32)(unsafe.Add(a, uint32(l5)+24))
	iL = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	iM = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	m.StepsLeft = b - 1
	m.T0[iM].(func(*base.Module, int32, int32))(m, iK, iL)
	a = m.M
	b = m.StepsLeft
	iN = m.ExcPending
	if iN != 0 {
		goto w
	}
	iO = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	iP = *(*int32)(unsafe.Add(a, uint32(l5)))
	m.StepsLeft = b - 1
	dB = m.T0[iP].(func(*base.Module, int32, int32) int32)(m, cL, iO)
	a = m.M
	b = m.StepsLeft
	iQ = m.ExcPending
	if iQ != 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l5)+24)) = dB
	if dB == 0 {
		*(*int32)(unsafe.Add(a, uint32(l5)+28)) = 0
		h2 = d
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(l5)+28)) = cL
	eV = dB
	goto bH
bJ:
	e0 = 0
	if eZ != 0 {
		goto b3
	}
	e1 = by << 25 >> 31 & (l0 + 20)
b4:
	a5 = e0
	a6 = 0
	aU = e1
	goto x
bK:
	dF = ar & 255
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(dE+dF))))
	if uint32(dF) < 128 {
		a5 = ar
		a6 = dG
		aU = bz
		goto x
	}
	if eY == 0 {
		a5 = ar
		a6 = dG
		aU = bz
		goto x
	}
	if bv != 0 {
		a5 = ar
		a6 = dG
		aU = bz
		goto x
	}
	iR = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(dF)>>6)&2)+uint32(_consts[140]))))
	iS = int32(*(*uint16)(unsafe.Add(a, uint32(10226128+iR<<8+ar&127<<1))))
	iT = *(*int32)(unsafe.Add(a, uint32(iS*12)+uint32(_consts[141])))
	a5 = ar
	a6 = iT + ar
	aU = bz
	goto x
b3:
	e1 = e0
	goto b4
bL:
	dH = as & 255
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(dE+dH))))
	if uint32(dH) < 128 {
		a7 = as
		a8 = dI
		goto y
	}
	if eY == 0 {
		a7 = as
		a8 = dI
		goto y
	}
	if bv != 0 {
		a7 = as
		a8 = dI
		goto y
	}
	iU = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(dH)>>6)&2)+uint32(_consts[140]))))
	iV = int32(*(*uint16)(unsafe.Add(a, uint32(10226128+iU<<8+as&127<<1))))
	iW = *(*int32)(unsafe.Add(a, uint32(iV*12)+uint32(_consts[141])))
	a7 = as
	a8 = iW + as
	goto y
bM:
	e3 = aQ
	goto bN
P:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = bB
	hX = 0
	*(*uint8)(unsafe.Add(a, uint32(i)+48)) = uint8(hX)
	lZ = *(*int32)(unsafe.Add(a, uint32(c)+112))
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = lZ
	if aZ != 1 {
		goto bY
	}
	hY = *(*int32)(unsafe.Add(a, uint32(c)+64))
	l7 = int32(*(*uint16)(unsafe.Add(a, uint32(i)+50)))
	if l7<<1 <= hY {
		en = hX
		goto b5
	}
	l8 = base.I32_div_s(hY, int32(2))
	en = l8 + 1
b5:
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = dJ
	*(*int32)(unsafe.Add(a, uint32(i)+52)) = en
	*(*int32)(unsafe.Add(a, uint32(i)+44)) = dp - ad
	l9 = *(*int32)(unsafe.Add(a, uint32(c)+104))
	*(*int32)(unsafe.Add(a, uint32(i)+36)) = l9 - ad
	hZ = *(*int32)(unsafe.Add(a, uint32(c)+108))
	h0 = *(*int32)(unsafe.Add(a, uint32(c)+100))
	if uint32(h0) < uint32(hZ) {
		goto b6
	}
	h1 = h0
b7:
	*(*int32)(unsafe.Add(a, uint32(i)+40)) = h1 - ad
	if i1&16384 == 0 {
		goto b0
	}
	eo = dJ + i6
	ma = *(*int32)(unsafe.Add(a, uint32(i)+8))
	mb = *(*int32)(unsafe.Add(a, uint32(i)))
	m.StepsLeft = b - 1
	ep = m.T0[mb].(func(*base.Module, int32, int32) int32)(m, eo, ma)
	a = m.M
	b = m.StepsLeft
	mc = m.ExcPending
	if mc != 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = ep
	if ep != 0 {
		goto b1
	}
	h2 = c
	goto aq
b8:
	hW = 0
	aZ = hW
	do = bs
	dp = hM + 1
	cu = hW
	goto P
d:
	if cO == 0 {
		aZ = N
		do = E
		dp = aa
		cu = ab
		goto P
	}
	if E == cP {
		aZ = N
		do = E
		dp = aa
		cu = ab
		goto P
	}
	switch N + 2 {
	case 0, 2:
		goto b9
	default:
		aZ = N
		do = E
		dp = aa
		cu = ab
		goto P
	}
ca:
	N = hJ
	aq = av
	aw = aN
	E = J
	aa = K
	ab = aM
	goto d
ar:
	cp = 0
	if uint32(jn) < uint32(f) {
		N = cp
		aq = av
		aw = a9
		E = J
		aa = f
		ab = bJ
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = dN | jx
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = f
	eh = 0
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = eh
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = eh
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = eh
	*(*int32)(unsafe.Add(a, uint32(c)+208)) = f - ad
	ln = *(*int32)(unsafe.Add(a, uint32(c)+236))
	*(*int32)(unsafe.Add(a, uint32(c)+236)) = ln | 1
	lo = *(*int32)(unsafe.Add(a, uint32(c)+80))
	lp = int32(*(*uint16)(unsafe.Add(a, uint32(bB)+104)))
	m.StepsLeft = b - 1
	ei = Fn5532(m, f, lo, lp, jg, i, c+8)
	a = m.M
	b = m.StepsLeft
	lq = m.ExcPending
	if lq != 0 {
		goto w
	}
	lr = *(*int32)(unsafe.Add(a, uint32(c)+36))
	hr = 0
	hs = base.B2i32(lr != hr) & base.B2i32(a9 == hr)
	if hs != 0 {
		goto cb
	}
	aM = bJ
cc:
	ls = *(*int32)(unsafe.Add(a, uint32(c)+104))
	if hs != 0 {
		goto cd
	}
	aN = a9
ce:
	switch ei + 997 {
	case 0:
		N = cp
		aq = av
		aw = aN
		E = J
		aa = f
		ab = aM
		goto d
	case 1, 4:
		goto Y
	case 2:
		goto cf
	case 3:
		goto cg
	default:
	}
	if ei == 0 {
		goto Y
	}
	N = ei
	aq = av
	aw = aN
	E = J
	aa = f
	ab = aM
	goto d
z:
	av = bI
	J = cl
	f = cm
	hp = cn
	hq = co
	goto ar
X:
	if e6 != 0 {
		goto ch
	}
	if jD == 0 {
		au = e
		goto f
	}
	dQ = 0
	if uint32(t) <= uint32(e) {
		bo = dQ
		bp = t
		bq = e
		goto A
	}
	j9 = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	cT = j9 & 255
	fx = base.B2i32(e5 != 0) & (base.B2i32(cT == y) | base.B2i32(cT == at))
	if fx != 0 {
		goto as
	}
	if cQ == 0 {
		goto as
	}
	ka = int32(*(*uint8)(unsafe.Add(a, uint32(cQ+int32(uint32(cT)>>3)))))
	if int32(uint32(ka)>>(uint(cT&7)%32))&1 == 0 {
		bo = dQ
		bp = t
		bq = e
		goto A
	}
	au = e
f:
	k6 = *(*int32)(unsafe.Add(a, uint32(c)+92))
	k7 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+68)))
	d8 = k7
	B = k6
	V = au
	aW = af
	aX = ag
at:
	if d8&65535 != 0 {
		cl = B
		cm = V
		cn = aW
		co = aX
		goto z
	}
	gU = 0
	d9 = B - V
	k8 = int32(*(*uint16)(unsafe.Add(a, uint32(bB)+102)))
	if d9 < k8 {
		bo = gU
		bp = B
		bq = V
		goto A
	}
	if jt == 0 {
		cl = B
		cm = V
		cn = aW
		co = aX
		goto z
	}
	w = V + jB
	if uint32(w) <= uint32(bI) {
		cl = B
		cm = V
		cn = aW
		co = aX
		goto z
	}
	if uint32(d9) < 5000 {
		goto ci
	}
	if e6&base.B2i32(uint32(d9) < 5000000) == 0 {
		cl = B
		cm = V
		cn = aW
		co = aX
		goto z
	}
ci:
	z = B - w
	gV = 0
	if w&3 == gV {
		goto au
	}
	if z == 0 {
		goto au
	}
	k9 = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if k9 != aA&255 {
		goto cj
	}
	bk = w
	bl = z
B:
	da = bk
	g7 = bl
ck:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lf = int32(*(*uint8)(unsafe.Add(a, uint32(da))))
	if lf != aA&255 {
		goto cl
	}
	ce = da
cm:
	if aA == az {
		goto cn
	}
	if ce != 0 {
		de = ce
		goto av
	}
	g9 = 0
	if w&3 == g9 {
		goto aw
	}
	if z == 0 {
		goto aw
	}
	lg = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if lg != az&255 {
		goto co
	}
	bm = w
	bn = z
C:
	dd = bm
	hl = bn
cp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lm = int32(*(*uint8)(unsafe.Add(a, uint32(dd))))
	if lm != az&255 {
		goto cq
	}
	eg = dd
cr:
	if eg != 0 {
		goto cs
	}
	hn = B
ct:
	de = hn
av:
	if uint32(de) < uint32(B) {
		av = de
		J = B
		f = V
		hp = aW
		hq = aX
		goto ar
	}
	bo = gU
	bp = B
	bq = V
A:
	N = bo
	aq = bI
	aw = a9
	E = bp
	aa = bq
	ab = bJ
	goto d
N:
	t = r
	goto X
bP:
	s = e
cu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(ba) <= uint32(s) {
		goto Q
	}
	cS = *(*int32)(unsafe.Add(a, uint32(c)+92))
	fk = *(*int32)(unsafe.Add(a, uint32(c)+148))
	if fk == 0 {
		goto cv
	}
	if uint32(cS) <= uint32(s) {
		goto R
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if ae == 0 {
		ai = G
		goto s
	}
	if uint32(G) < 192 {
		ai = G
		goto s
	}
	jV = int32(*(*uint8)(unsafe.Add(a, uint32(s)+1)))
	bL = jV & 63
	if G&32 != 0 {
		goto cw
	}
	ai = G<<6&1984 | bL
s:
	if fk != 2 {
		goto cx
	}
	fp = 1
	switch ai + -10 {
	case 0:
		aC = fp
		goto g
	default:
		fu = 0
	case 3:
		goto cy
	}
cz:
	fv = fu
cA:
	if fv != 0 {
		goto Q
	}
R:
	s = s + 1
	goto cu
bQ:
	fj = *(*int32)(unsafe.Add(a, uint32(c)+152))
	if uint32(cR-fj) < uint32(r) {
		goto O
	}
	jQ = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	jR = int32(*(*uint8)(unsafe.Add(a, uint32(c)+156)))
	if jQ != jR {
		goto O
	}
	if fj == 1 {
		goto N
	}
	jS = int32(*(*uint8)(unsafe.Add(a, uint32(r)+1)))
	jT = int32(*(*uint8)(unsafe.Add(a, uint32(c)+157)))
	if jS == jT {
		goto N
	}
	goto O
bR:
	if F&16 == 0 {
		jH = int32(*(*uint8)(unsafe.Add(a, uint32(r)+2)))
		ah = bK<<6 | F<<12&61440 | jH&63
		goto r
	}
	if F&8 == 0 {
		jI = int32(*(*uint8)(unsafe.Add(a, uint32(r)+2)))
		e8 = 63
		jJ = int32(*(*uint8)(unsafe.Add(a, uint32(r)+3)))
		ah = bK<<12 | F<<18&1835008 | jI&e8<<6 | jJ&e8
		goto r
	}
	jK = int32(*(*uint8)(unsafe.Add(a, uint32(r)+4)))
	dO = 63
	e9 = jK & dO
	jL = int32(*(*uint8)(unsafe.Add(a, uint32(r)+3)))
	fa = jL & dO
	jM = int32(*(*uint8)(unsafe.Add(a, uint32(r)+2)))
	fb = jM & dO
	if F&4 == 0 {
		ah = bK<<18 | F<<24&50331648 | fb<<12 | fa<<6 | e9
		goto r
	}
	jN = int32(*(*uint8)(unsafe.Add(a, uint32(r)+5)))
	ah = bK<<24 | F<<30&1073741824 | fb<<18 | fa<<12 | e9<<6 | jN&63
	goto r
e:
	*(*int32)(unsafe.Add(a, uint32(bG))) = aB
	fh = 1
	goto bU
bS:
	fe = 1
	switch ah + -10 {
	case 0, 1, 2:
		aB = fe
		goto e
	case 3:
		goto cB
	default:
	}
	if uint32(ah+-8232) < 2 {
		goto cC
	}
	if ah == 133 {
		goto cD
	}
	fi = 0
	goto bV
bT:
	if uint32(cR+-1) <= uint32(r) {
		aB = fc
		goto e
	}
	jO = int32(*(*uint8)(unsafe.Add(a, uint32(r)+1)))
	if jO == 10 {
		goto cE
	}
	fd = 1
cF:
	aB = fd
	goto e
cE:
	fd = 2
	goto cF
cC:
	aB = 3
	goto e
cD:
	if ae != 0 {
		goto cG
	}
	fg = 1
cH:
	aB = fg
	goto e
cB:
	if uint32(cR+-1) <= uint32(r) {
		aB = fe
		goto e
	}
	jP = int32(*(*uint8)(unsafe.Add(a, uint32(r)+1)))
	if jP == 10 {
		goto cI
	}
	ff = 1
cJ:
	aB = ff
	goto e
cI:
	ff = 2
	goto cJ
cG:
	fg = 2
	goto cH
bX:
	jU = int32(*(*int8)(unsafe.Add(a, uint32(bb))))
	if -64 <= jU {
		r = bb
		goto ap
	}
	bb = bb + 1
	goto bW
Q:
	t = s
	goto X
cv:
	fw = *(*int32)(unsafe.Add(a, uint32(c)+152))
	if uint32(cS-fw) < uint32(s) {
		goto R
	}
	j5 = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	j6 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+156)))
	if j5 != j6 {
		goto R
	}
	if fw == 1 {
		goto Q
	}
	j7 = int32(*(*uint8)(unsafe.Add(a, uint32(s+1))))
	j8 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+157)))
	if j7 == j8 {
		goto Q
	}
	goto R
cw:
	if G&16 == 0 {
		jW = int32(*(*uint8)(unsafe.Add(a, uint32(s)+2)))
		ai = bL<<6 | G<<12&61440 | jW&63
		goto s
	}
	if G&8 == 0 {
		jX = int32(*(*uint8)(unsafe.Add(a, uint32(s)+2)))
		fl = 63
		jY = int32(*(*uint8)(unsafe.Add(a, uint32(s)+3)))
		ai = bL<<12 | G<<18&1835008 | jX&fl<<6 | jY&fl
		goto s
	}
	jZ = int32(*(*uint8)(unsafe.Add(a, uint32(s)+4)))
	dP = 63
	fm = jZ & dP
	j0 = int32(*(*uint8)(unsafe.Add(a, uint32(s)+3)))
	fn = j0 & dP
	j1 = int32(*(*uint8)(unsafe.Add(a, uint32(s)+2)))
	fo = j1 & dP
	if G&4 == 0 {
		ai = bL<<18 | G<<24&50331648 | fo<<12 | fn<<6 | fm
		goto s
	}
	j2 = int32(*(*uint8)(unsafe.Add(a, uint32(s)+5)))
	ai = bL<<24 | G<<30&1073741824 | fo<<18 | fn<<12 | fm<<6 | j2&63
	goto s
g:
	*(*int32)(unsafe.Add(a, uint32(bG))) = aC
	fu = 1
	goto cz
cx:
	fr = 1
	switch ai + -10 {
	case 0, 1, 2:
		aC = fr
		goto g
	case 3:
		goto cK
	default:
	}
	if uint32(ai+-8232) < 2 {
		goto cL
	}
	if ai == 133 {
		goto cM
	}
	fv = 0
	goto cA
cy:
	if uint32(cS+-1) <= uint32(s) {
		aC = fp
		goto g
	}
	j3 = int32(*(*uint8)(unsafe.Add(a, uint32(s)+1)))
	if j3 == 10 {
		goto cN
	}
	fq = 1
cO:
	aC = fq
	goto g
cN:
	fq = 2
	goto cO
cL:
	aC = 3
	goto g
cM:
	if ae != 0 {
		goto cP
	}
	ft = 1
cQ:
	aC = ft
	goto g
cK:
	if uint32(cS+-1) <= uint32(s) {
		aC = fr
		goto g
	}
	j4 = int32(*(*uint8)(unsafe.Add(a, uint32(s)+1)))
	if j4 == 10 {
		goto cR
	}
	fs = 1
cS:
	aC = fs
	goto g
cR:
	fs = 2
	goto cS
cP:
	ft = 2
	goto cQ
ax:
	d8 = gn
	B = gm
	V = b5
	aW = d3
	aX = d4
	goto at
ch:
	if e5 == 0 {
		goto cT
	}
	o = t - e
	if y == at {
		goto cU
	}
	if ag == 0 {
		goto cV
	}
	if uint32(e) <= uint32(ag) {
		goto cW
	}
cV:
	fy = 0
	if e&3 == fy {
		goto ay
	}
	if o == 0 {
		goto ay
	}
	kb = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if kb != y&255 {
		goto cX
	}
	bc = e
	bd = o
D:
	cW = bc
	fK = bd
cY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kh = int32(*(*uint8)(unsafe.Add(a, uint32(cW))))
	if kh != y&255 {
		goto cZ
	}
	cX = cW
c0:
	if cX != 0 {
		goto c1
	}
	fM = t
c2:
	bS = cX
	dU = fM
c3:
	if af == 0 {
		goto c4
	}
	if uint32(e) <= uint32(af) {
		goto c5
	}
c4:
	fO = 0
	if e&3 == fO {
		goto az
	}
	if o == 0 {
		goto az
	}
	ki = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if ki != at&255 {
		goto c6
	}
	be = e
	bf = o
E:
	c0 = be
	f0 = bf
c7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ko = int32(*(*uint8)(unsafe.Add(a, uint32(c0))))
	if ko != at&255 {
		goto c8
	}
	c1 = c0
c9:
	if c1 != 0 {
		goto da
	}
	f2 = t
db:
	bg = c1
	dY = f2
dc:
	if bS != 0 {
		goto dd
	}
	if bg != 0 {
		goto de
	}
	f4 = t
df:
	b5 = f4
	d3 = dY
	d4 = dU
aA:
	gm = *(*int32)(unsafe.Add(a, uint32(c)+92))
	gn = int32(*(*uint16)(unsafe.Add(a, uint32(c)+68)))
	if gn != 0 {
		goto ax
	}
	if uint32(b5) < uint32(gm) {
		goto ax
	}
	bo = 0
	bp = t
	bq = b5
	goto A
as:
	if fx == 0 {
		bo = dQ
		bp = t
		bq = e
		goto A
	}
	au = e
	goto f
cT:
	if jl == 0 {
		goto dg
	}
	kw = *(*int32)(unsafe.Add(a, uint32(c)+84))
	if uint32(e) <= uint32(kw+iZ) {
		au = e
		goto f
	}
	if cO == 0 {
		goto dh
	}
	C = e
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(t) <= uint32(C) {
		A = C
		goto p
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(c)+84))
	gp = *(*int32)(unsafe.Add(a, uint32(c)+148))
	if gp == 0 {
		goto di
	}
	if uint32(C) <= uint32(c5) {
		goto F
	}
	if ae == 0 {
		goto dj
	}
	aj = C
dk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aG = aj + -1
	H = int32(*(*uint8)(unsafe.Add(a, uint32(aG))))
	if H&192 == 128 {
		aj = aG
		goto dk
	}
	if uint32(H) < 192 {
		ak = aG
		al = H
		goto t
	}
	kx = int32(*(*uint8)(unsafe.Add(a, uint32(aj+0))))
	b6 = kx & 63
	if H&32 != 0 {
		goto dl
	}
	ak = aG
	al = H<<6&1984 | b6
t:
	if gp != 2 {
		goto dm
	}
	gv = 1
	switch al + -10 {
	case 0:
		goto dn
	default:
		gA = 0
	case 3:
		aH = gv
		goto h
	}
do:
	gB = gA
dp:
	if gB == 0 {
		goto F
	}
	A = C
p:
	k3 = int32(*(*uint8)(unsafe.Add(a, uint32(A+-1))))
	if k3 != 13 {
		au = A
		goto f
	}
	k4 = *(*int32)(unsafe.Add(a, uint32(c)+148))
	if 1 < uint32(k4+-1) {
		au = A
		goto f
	}
	if uint32(t) <= uint32(A) {
		au = A
		goto f
	}
	k5 = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	au = A + base.B2i32(k5 == 10)
	goto f
cU:
	f7 = 0
	if e&3 == f7 {
		goto aC
	}
	if o == 0 {
		goto aC
	}
	kp = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if kp != y&255 {
		goto dq
	}
	bh = e
	bi = o
G:
	c4 = bh
	gj = bi
dr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kv = int32(*(*uint8)(unsafe.Add(a, uint32(c4))))
	if kv != y&255 {
		goto ds
	}
	d2 = c4
dt:
	if d2 != 0 {
		goto du
	}
	gl = t
dv:
	b5 = gl
	d3 = af
	d4 = ag
	goto aA
cW:
	if ag == t {
		goto dw
	}
	fN = ag
dx:
	bS = fN
	dU = ag
	goto c3
Z:
	cX = 0
	goto c0
i:
	if aD == 0 {
		goto Z
	}
	kf = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if kf == y&255 {
		dT = P
		cV = Q
		goto aD
	}
	if uint32(Q) < 4 {
		dT = P
		cV = Q
		goto aD
	}
	cU = P
	dR = Q
dy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kg = *(*int32)(unsafe.Add(a, uint32(cU)))
	fH = kg ^ y&255*16843009
	fI = -2139062144
	if (16843008-fH|fH)&fI != fI {
		bc = cU
		bd = dR
		goto D
	}
	fJ = cU + 4
	dS = dR + -4
	if 3 < uint32(dS) {
		cU = fJ
		dR = dS
		goto dy
	}
	dT = fJ
	cV = dS
aD:
	if cV == 0 {
		goto Z
	}
	bc = dT
	bd = cV
	goto D
ay:
	aD = base.B2i32(o != fy)
	P = e
	Q = o
	goto i
cX:
	bM = o + -1
	fz = 0
	fA = base.B2i32(bM != fz)
	bN = e + 1
	if bN&3 == fz {
		aD = fA
		P = bN
		Q = bM
		goto i
	}
	if bM == 0 {
		aD = fA
		P = bN
		Q = bM
		goto i
	}
	kc = int32(*(*uint8)(unsafe.Add(a, uint32(bN))))
	if kc == y&255 {
		bc = bN
		bd = bM
		goto D
	}
	bO = o + -2
	fB = 0
	fC = base.B2i32(bO != fB)
	bP = e + 2
	if bP&3 == fB {
		aD = fC
		P = bP
		Q = bO
		goto i
	}
	if bO == 0 {
		aD = fC
		P = bP
		Q = bO
		goto i
	}
	kd = int32(*(*uint8)(unsafe.Add(a, uint32(bP))))
	if kd == y&255 {
		bc = bP
		bd = bO
		goto D
	}
	bQ = o + -3
	fD = 0
	fE = base.B2i32(bQ != fD)
	fF = 3
	bR = e + fF
	if bR&fF == fD {
		aD = fE
		P = bR
		Q = bQ
		goto i
	}
	if bQ == 0 {
		aD = fE
		P = bR
		Q = bQ
		goto i
	}
	ke = int32(*(*uint8)(unsafe.Add(a, uint32(bR))))
	if ke == y&255 {
		bc = bR
		bd = bQ
		goto D
	}
	fG = o + -4
	aD = base.B2i32(fG != 0)
	P = e + 4
	Q = fG
	goto i
cZ:
	fL = fK + -1
	if fL != 0 {
		cW = cW + 1
		fK = fL
		goto cY
	}
	goto Z
c1:
	fM = cX
	goto c2
dw:
	fN = 0
	goto dx
c5:
	if af == t {
		goto dz
	}
	f3 = af
dA:
	bg = f3
	dY = af
	goto dc
aa:
	c1 = 0
	goto c9
j:
	if aE == 0 {
		goto aa
	}
	km = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if km == at&255 {
		dX = R
		cZ = S
		goto aE
	}
	if uint32(S) < 4 {
		dX = R
		cZ = S
		goto aE
	}
	cY = R
	dV = S
dB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kn = *(*int32)(unsafe.Add(a, uint32(cY)))
	fX = kn ^ at&255*16843009
	fY = -2139062144
	if (16843008-fX|fX)&fY != fY {
		be = cY
		bf = dV
		goto E
	}
	fZ = cY + 4
	dW = dV + -4
	if 3 < uint32(dW) {
		cY = fZ
		dV = dW
		goto dB
	}
	dX = fZ
	cZ = dW
aE:
	if cZ == 0 {
		goto aa
	}
	be = dX
	bf = cZ
	goto E
az:
	aE = base.B2i32(o != fO)
	R = e
	S = o
	goto j
c6:
	bT = o + -1
	fP = 0
	fQ = base.B2i32(bT != fP)
	bU = e + 1
	if bU&3 == fP {
		aE = fQ
		R = bU
		S = bT
		goto j
	}
	if bT == 0 {
		aE = fQ
		R = bU
		S = bT
		goto j
	}
	kj = int32(*(*uint8)(unsafe.Add(a, uint32(bU))))
	if kj == at&255 {
		be = bU
		bf = bT
		goto E
	}
	bV = o + -2
	fR = 0
	fS = base.B2i32(bV != fR)
	bW = e + 2
	if bW&3 == fR {
		aE = fS
		R = bW
		S = bV
		goto j
	}
	if bV == 0 {
		aE = fS
		R = bW
		S = bV
		goto j
	}
	kk = int32(*(*uint8)(unsafe.Add(a, uint32(bW))))
	if kk == at&255 {
		be = bW
		bf = bV
		goto E
	}
	bX = o + -3
	fT = 0
	fU = base.B2i32(bX != fT)
	fV = 3
	bY = e + fV
	if bY&fV == fT {
		aE = fU
		R = bY
		S = bX
		goto j
	}
	if bX == 0 {
		aE = fU
		R = bY
		S = bX
		goto j
	}
	kl = int32(*(*uint8)(unsafe.Add(a, uint32(bY))))
	if kl == at&255 {
		be = bY
		bf = bX
		goto E
	}
	fW = o + -4
	aE = base.B2i32(fW != 0)
	R = e + 4
	S = fW
	goto j
c8:
	f1 = f0 + -1
	if f1 != 0 {
		c0 = c0 + 1
		f0 = f1
		goto c7
	}
	goto aa
da:
	f2 = c1
	goto db
dz:
	f3 = 0
	goto dA
dd:
	if uint32(bS) < uint32(bg) {
		goto dC
	}
	f5 = bg
dD:
	if bg != 0 {
		goto dE
	}
	f6 = bS
dF:
	b5 = f6
	d3 = dY
	d4 = dU
	goto aA
de:
	f4 = bg
	goto df
dC:
	f5 = bS
	goto dD
dE:
	f6 = f5
	goto dF
ab:
	d2 = 0
	goto dt
k:
	if aF == 0 {
		goto ab
	}
	kt = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if kt == y&255 {
		d1 = T
		c3 = U
		goto aF
	}
	if uint32(U) < 4 {
		d1 = T
		c3 = U
		goto aF
	}
	c2 = T
	dZ = U
dG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ku = *(*int32)(unsafe.Add(a, uint32(c2)))
	gg = ku ^ y&255*16843009
	gh = -2139062144
	if (16843008-gg|gg)&gh != gh {
		bh = c2
		bi = dZ
		goto G
	}
	gi = c2 + 4
	d0 = dZ + -4
	if 3 < uint32(d0) {
		c2 = gi
		dZ = d0
		goto dG
	}
	d1 = gi
	c3 = d0
aF:
	if c3 == 0 {
		goto ab
	}
	bh = d1
	bi = c3
	goto G
aC:
	aF = base.B2i32(o != f7)
	T = e
	U = o
	goto k
dq:
	bZ = o + -1
	f8 = 0
	f9 = base.B2i32(bZ != f8)
	b0 = e + 1
	if b0&3 == f8 {
		aF = f9
		T = b0
		U = bZ
		goto k
	}
	if bZ == 0 {
		aF = f9
		T = b0
		U = bZ
		goto k
	}
	kq = int32(*(*uint8)(unsafe.Add(a, uint32(b0))))
	if kq == y&255 {
		bh = b0
		bi = bZ
		goto G
	}
	b1 = o + -2
	ga = 0
	gb = base.B2i32(b1 != ga)
	b2 = e + 2
	if b2&3 == ga {
		aF = gb
		T = b2
		U = b1
		goto k
	}
	if b1 == 0 {
		aF = gb
		T = b2
		U = b1
		goto k
	}
	kr = int32(*(*uint8)(unsafe.Add(a, uint32(b2))))
	if kr == y&255 {
		bh = b2
		bi = b1
		goto G
	}
	b3 = o + -3
	gc = 0
	gd = base.B2i32(b3 != gc)
	ge = 3
	b4 = e + ge
	if b4&ge == gc {
		aF = gd
		T = b4
		U = b3
		goto k
	}
	if b3 == 0 {
		aF = gd
		T = b4
		U = b3
		goto k
	}
	ks = int32(*(*uint8)(unsafe.Add(a, uint32(b4))))
	if ks == y&255 {
		bh = b4
		bi = b3
		goto G
	}
	gf = o + -4
	aF = base.B2i32(gf != 0)
	T = e + 4
	U = gf
	goto k
ds:
	gk = gj + -1
	if gk != 0 {
		c4 = c4 + 1
		gj = gk
		goto dr
	}
	goto ab
du:
	gl = d2
	goto dv
dg:
	if cQ == 0 {
		au = e
		goto f
	}
	aV = e
dH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(t) <= uint32(aV) {
		goto dI
	}
	gQ = 1
	gR = int32(*(*uint8)(unsafe.Add(a, uint32(aV))))
	k2 = int32(*(*uint8)(unsafe.Add(a, uint32(cQ+int32(uint32(gR)>>3)))))
	if int32(uint32(k2)>>(uint(gR&7)%32))&gQ == 0 {
		aV = aV + gQ
		goto dH
	}
dI:
	gS = *(*int32)(unsafe.Add(a, uint32(c)+92))
	gT = int32(*(*uint16)(unsafe.Add(a, uint32(c)+68)))
	if gT != 0 {
		goto aG
	}
	if uint32(aV) < uint32(gS) {
		goto aG
	}
	N = 0
	aq = bI
	aw = a9
	E = t
	aa = aV
	ab = bJ
	goto d
dh:
	D = e
dJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(t) <= uint32(D) {
		A = D
		goto p
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(c)+84))
	gD = *(*int32)(unsafe.Add(a, uint32(c)+148))
	if gD == 0 {
		goto dK
	}
	if uint32(D) <= uint32(c6) {
		goto S
	}
	if ae == 0 {
		goto dL
	}
	am = D
dM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aI = am + -1
	I = int32(*(*uint8)(unsafe.Add(a, uint32(aI))))
	if I&192 == 128 {
		am = aI
		goto dM
	}
	if uint32(I) < 192 {
		an = aI
		ao = I
		goto u
	}
	kN = int32(*(*uint8)(unsafe.Add(a, uint32(am+0))))
	b7 = kN & 63
	if I&32 != 0 {
		goto dN
	}
	an = aI
	ao = I<<6&1984 | b7
u:
	if gD != 2 {
		goto dO
	}
	gJ = 1
	switch ao + -10 {
	case 0:
		goto dP
	default:
		gO = 0
	case 3:
		aJ = gJ
		goto l
	}
dQ:
	gP = gO
dR:
	if gP != 0 {
		A = D
		goto p
	}
S:
	D = D + 1
	goto dJ
F:
	bj = C + 1
dS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(bj) < uint32(t) {
		goto dT
	}
	C = bj
	goto aB
di:
	d6 = *(*int32)(unsafe.Add(a, uint32(c)+152))
	if uint32(C) < uint32(c5+d6) {
		goto F
	}
	gC = C - d6
	kI = int32(*(*uint8)(unsafe.Add(a, uint32(gC))))
	kJ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+156)))
	if kI != kJ {
		goto F
	}
	if d6 == 1 {
		A = C
		goto p
	}
	kK = int32(*(*uint8)(unsafe.Add(a, uint32(gC)+1)))
	kL = int32(*(*uint8)(unsafe.Add(a, uint32(c)+157)))
	if kK == kL {
		A = C
		goto p
	}
	goto F
dj:
	gu = C + -1
	kF = int32(*(*uint8)(unsafe.Add(a, uint32(gu))))
	ak = gu
	al = kF
	goto t
dl:
	if H&16 == 0 {
		ky = int32(*(*uint8)(unsafe.Add(a, uint32(aj+1))))
		ak = aG
		al = b6<<6 | H<<12&61440 | ky&63
		goto t
	}
	if H&8 == 0 {
		kz = int32(*(*uint8)(unsafe.Add(a, uint32(aj+1))))
		gq = 63
		kA = int32(*(*uint8)(unsafe.Add(a, uint32(aj+2))))
		ak = aG
		al = b6<<12 | H<<18&1835008 | kz&gq<<6 | kA&gq
		goto t
	}
	kB = int32(*(*uint8)(unsafe.Add(a, uint32(aj+3))))
	d5 = 63
	gr = kB & d5
	kC = int32(*(*uint8)(unsafe.Add(a, uint32(aj+2))))
	gs = kC & d5
	kD = int32(*(*uint8)(unsafe.Add(a, uint32(aj+1))))
	gt = kD & d5
	if H&4 == 0 {
		ak = aG
		al = b6<<18 | H<<24&50331648 | gt<<12 | gs<<6 | gr
		goto t
	}
	kE = int32(*(*uint8)(unsafe.Add(a, uint32(aj+4))))
	ak = aG
	al = b6<<24 | H<<30&1073741824 | gt<<18 | gs<<12 | gr<<6 | kE&63
	goto t
h:
	*(*int32)(unsafe.Add(a, uint32(bG))) = aH
	gA = 1
	goto do
dm:
	gx = 1
	switch al + -10 {
	case 0:
		goto dU
	case 1, 2, 3:
		aH = gx
		goto h
	default:
	}
	if uint32(al+-8232) < 2 {
		goto dV
	}
	if al == 133 {
		goto dW
	}
	gB = 0
	goto dp
dn:
	if uint32(ak) <= uint32(c5) {
		aH = gv
		goto h
	}
	kG = int32(*(*uint8)(unsafe.Add(a, uint32(ak+-1))))
	if kG == 13 {
		goto dX
	}
	gw = 1
dY:
	aH = gw
	goto h
dX:
	gw = 2
	goto dY
dV:
	aH = 3
	goto h
dW:
	if ae != 0 {
		goto dZ
	}
	gz = 1
d0:
	aH = gz
	goto h
dU:
	if uint32(ak) <= uint32(c5) {
		aH = gx
		goto h
	}
	kH = int32(*(*uint8)(unsafe.Add(a, uint32(ak+-1))))
	if kH == 13 {
		goto d1
	}
	gy = 1
d2:
	aH = gy
	goto h
d1:
	gy = 2
	goto d2
dZ:
	gz = 2
	goto d0
dT:
	kM = int32(*(*int8)(unsafe.Add(a, uint32(bj))))
	if -64 <= kM {
		C = bj
		goto aB
	}
	bj = bj + 1
	goto dS
dK:
	c7 = *(*int32)(unsafe.Add(a, uint32(c)+152))
	if uint32(D) < uint32(c6+c7) {
		goto S
	}
	kY = int32(*(*uint8)(unsafe.Add(a, uint32(D-c7))))
	kZ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+156)))
	if kY != kZ {
		goto S
	}
	if c7 == 1 {
		A = D
		goto p
	}
	k0 = int32(*(*uint8)(unsafe.Add(a, uint32(D+(0-c7)+1))))
	k1 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+157)))
	if k0 == k1 {
		A = D
		goto p
	}
	goto S
dL:
	gI = D + -1
	kV = int32(*(*uint8)(unsafe.Add(a, uint32(gI))))
	an = gI
	ao = kV
	goto u
dN:
	if I&16 == 0 {
		kO = int32(*(*uint8)(unsafe.Add(a, uint32(am+1))))
		an = aI
		ao = b7<<6 | I<<12&61440 | kO&63
		goto u
	}
	if I&8 == 0 {
		kP = int32(*(*uint8)(unsafe.Add(a, uint32(am+1))))
		gE = 63
		kQ = int32(*(*uint8)(unsafe.Add(a, uint32(am+2))))
		an = aI
		ao = b7<<12 | I<<18&1835008 | kP&gE<<6 | kQ&gE
		goto u
	}
	kR = int32(*(*uint8)(unsafe.Add(a, uint32(am+3))))
	d7 = 63
	gF = kR & d7
	kS = int32(*(*uint8)(unsafe.Add(a, uint32(am+2))))
	gG = kS & d7
	kT = int32(*(*uint8)(unsafe.Add(a, uint32(am+1))))
	gH = kT & d7
	if I&4 == 0 {
		an = aI
		ao = b7<<18 | I<<24&50331648 | gH<<12 | gG<<6 | gF
		goto u
	}
	kU = int32(*(*uint8)(unsafe.Add(a, uint32(am+4))))
	an = aI
	ao = b7<<24 | I<<30&1073741824 | gH<<18 | gG<<12 | gF<<6 | kU&63
	goto u
l:
	*(*int32)(unsafe.Add(a, uint32(bG))) = aJ
	gO = 1
	goto dQ
dO:
	gL = 1
	switch ao + -10 {
	case 0:
		goto d3
	case 1, 2, 3:
		aJ = gL
		goto l
	default:
	}
	if uint32(ao+-8232) < 2 {
		goto d4
	}
	if ao == 133 {
		goto d5
	}
	gP = 0
	goto dR
dP:
	if uint32(an) <= uint32(c6) {
		aJ = gJ
		goto l
	}
	kW = int32(*(*uint8)(unsafe.Add(a, uint32(an+-1))))
	if kW == 13 {
		goto d6
	}
	gK = 1
d7:
	aJ = gK
	goto l
d6:
	gK = 2
	goto d7
d4:
	aJ = 3
	goto l
d5:
	if ae != 0 {
		goto d8
	}
	gN = 1
d9:
	aJ = gN
	goto l
d3:
	if uint32(an) <= uint32(c6) {
		aJ = gL
		goto l
	}
	kX = int32(*(*uint8)(unsafe.Add(a, uint32(an+-1))))
	if kX == 13 {
		goto ea
	}
	gM = 1
eb:
	aJ = gM
	goto l
ea:
	gM = 2
	goto eb
d8:
	gN = 2
	goto d9
aG:
	d8 = gT
	B = gS
	V = aV
	aW = af
	aX = ag
	goto at
ac:
	ce = 0
	goto cm
m:
	if aK == 0 {
		goto ac
	}
	ld = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	if ld == aA&255 {
		ec = W
		c9 = X
		goto aH
	}
	if uint32(X) < 4 {
		ec = W
		c9 = X
		goto aH
	}
	c8 = W
	ea = X
ec:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	le = *(*int32)(unsafe.Add(a, uint32(c8)))
	g4 = le ^ aA&255*16843009
	g5 = -2139062144
	if (16843008-g4|g4)&g5 != g5 {
		bk = c8
		bl = ea
		goto B
	}
	g6 = c8 + 4
	eb = ea + -4
	if 3 < uint32(eb) {
		c8 = g6
		ea = eb
		goto ec
	}
	ec = g6
	c9 = eb
aH:
	if c9 == 0 {
		goto ac
	}
	bk = ec
	bl = c9
	goto B
au:
	aK = base.B2i32(z != gV)
	W = w
	X = z
	goto m
cj:
	b8 = z + -1
	gW = 0
	gX = base.B2i32(b8 != gW)
	b9 = w + 1
	if b9&3 == gW {
		aK = gX
		W = b9
		X = b8
		goto m
	}
	if b8 == 0 {
		aK = gX
		W = b9
		X = b8
		goto m
	}
	la = int32(*(*uint8)(unsafe.Add(a, uint32(b9))))
	if la == aA&255 {
		bk = b9
		bl = b8
		goto B
	}
	ca = z + -2
	gY = 0
	gZ = base.B2i32(ca != gY)
	cb = w + 2
	if cb&3 == gY {
		aK = gZ
		W = cb
		X = ca
		goto m
	}
	if ca == 0 {
		aK = gZ
		W = cb
		X = ca
		goto m
	}
	lb = int32(*(*uint8)(unsafe.Add(a, uint32(cb))))
	if lb == aA&255 {
		bk = cb
		bl = ca
		goto B
	}
	cc = z + -3
	g0 = 0
	g1 = base.B2i32(cc != g0)
	g2 = 3
	cd = w + g2
	if cd&g2 == g0 {
		aK = g1
		W = cd
		X = cc
		goto m
	}
	if cc == 0 {
		aK = g1
		W = cd
		X = cc
		goto m
	}
	lc = int32(*(*uint8)(unsafe.Add(a, uint32(cd))))
	if lc == aA&255 {
		bk = cd
		bl = cc
		goto B
	}
	g3 = z + -4
	aK = base.B2i32(g3 != 0)
	W = w + 4
	X = g3
	goto m
cl:
	g8 = g7 + -1
	if g8 != 0 {
		da = da + 1
		g7 = g8
		goto ck
	}
	goto ac
cn:
	if ce != 0 {
		goto ed
	}
	ho = B
ee:
	de = ho
	goto av
ad:
	eg = 0
	goto cr
n:
	if aL == 0 {
		goto ad
	}
	lk = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	if lk == az&255 {
		ef = Y
		dc = Z
		goto aI
	}
	if uint32(Z) < 4 {
		ef = Y
		dc = Z
		goto aI
	}
	db = Y
	ed = Z
ef:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ll = *(*int32)(unsafe.Add(a, uint32(db)))
	hi = ll ^ az&255*16843009
	hj = -2139062144
	if (16843008-hi|hi)&hj != hj {
		bm = db
		bn = ed
		goto C
	}
	hk = db + 4
	ee = ed + -4
	if 3 < uint32(ee) {
		db = hk
		ed = ee
		goto ef
	}
	ef = hk
	dc = ee
aI:
	if dc == 0 {
		goto ad
	}
	bm = ef
	bn = dc
	goto C
aw:
	aL = base.B2i32(z != g9)
	Y = w
	Z = z
	goto n
co:
	cf = z + -1
	ha = 0
	hb = base.B2i32(cf != ha)
	cg = w + 1
	if cg&3 == ha {
		aL = hb
		Y = cg
		Z = cf
		goto n
	}
	if cf == 0 {
		aL = hb
		Y = cg
		Z = cf
		goto n
	}
	lh = int32(*(*uint8)(unsafe.Add(a, uint32(cg))))
	if lh == az&255 {
		bm = cg
		bn = cf
		goto C
	}
	ch = z + -2
	hc = 0
	hd = base.B2i32(ch != hc)
	ci = w + 2
	if ci&3 == hc {
		aL = hd
		Y = ci
		Z = ch
		goto n
	}
	if ch == 0 {
		aL = hd
		Y = ci
		Z = ch
		goto n
	}
	li = int32(*(*uint8)(unsafe.Add(a, uint32(ci))))
	if li == az&255 {
		bm = ci
		bn = ch
		goto C
	}
	cj = z + -3
	he = 0
	hf = base.B2i32(cj != he)
	hg = 3
	ck = w + hg
	if ck&hg == he {
		aL = hf
		Y = ck
		Z = cj
		goto n
	}
	if cj == 0 {
		aL = hf
		Y = ck
		Z = cj
		goto n
	}
	lj = int32(*(*uint8)(unsafe.Add(a, uint32(ck))))
	if lj == az&255 {
		bm = ck
		bn = cj
		goto C
	}
	hh = z + -4
	aL = base.B2i32(hh != 0)
	Y = w + 4
	Z = hh
	goto n
cq:
	hm = hl + -1
	if hm != 0 {
		dd = dd + 1
		hl = hm
		goto cp
	}
	goto ad
cs:
	hn = eg
	goto ct
ed:
	ho = ce
	goto ee
cb:
	aM = f
	goto cc
cd:
	aN = ls
	goto ce
H:
	if e4 != 0 {
		goto I
	}
	df = *(*int32)(unsafe.Add(a, uint32(c)+92))
	hw = *(*int32)(unsafe.Add(a, uint32(c)+148))
	if hw == 0 {
		goto eg
	}
	if uint32(df) <= uint32(f) {
		goto I
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if ae == 0 {
		ap = L
		goto v
	}
	if uint32(L) < 192 {
		ap = L
		goto v
	}
	lv = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	cq = lv & 63
	if L&32 != 0 {
		goto eh
	}
	ap = L<<6&1984 | cq
v:
	if hw != 2 {
		goto ei
	}
	hB = 1
	switch ap + -10 {
	case 0:
		aO = hB
		goto o
	default:
		hG = 0
	case 3:
		goto ej
	}
ek:
	hH = hG
el:
	if hH != 0 {
		N = cp
		aq = av
		aw = aN
		E = J
		aa = f
		ab = aM
		goto d
	}
I:
	hJ = 0
	if ji < hJ {
		goto aJ
	}
	if uint32(J) < uint32(K) {
		goto aJ
	}
	if uint32(K) <= uint32(jb) {
		goto J
	}
	lJ = int32(*(*uint8)(unsafe.Add(a, uint32(K+-1))))
	if lJ != 13 {
		goto J
	}
	if uint32(J) <= uint32(K) {
		goto J
	}
	lK = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if lK != 10 {
		goto J
	}
	lL = int32(*(*uint8)(unsafe.Add(a, uint32(bB)+73)))
	if lL&8 != 0 {
		goto J
	}
	lM = *(*int32)(unsafe.Add(a, uint32(c)+148))
	hK = 2
	lN = *(*int32)(unsafe.Add(a, uint32(c)+152))
	hL = K + (base.B2i32(uint32(lM+-1) < uint32(hK)) | base.B2i32(lN == hK))
em:
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = 0
	bI = av
	a9 = aN
	ba = J
	e = hL
	bJ = aM
	af = hp
	ag = hq
	goto bO
cg:
	lu = *(*int32)(unsafe.Add(a, uint32(c)+140))
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = lu
	K = f
	goto H
Y:
	hu = 0
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = hu
	hv = f + 1
	if cO == hu {
		K = hv
		goto H
	}
	br = hv
en:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(J) <= uint32(br) {
		K = br
		goto H
	}
	lt = int32(*(*int8)(unsafe.Add(a, uint32(br))))
	if -65 < lt {
		K = br
		goto H
	}
	br = br + 1
	goto en
cf:
	ht = *(*int32)(unsafe.Add(a, uint32(c)+124))
	if uint32(f) < uint32(ht) {
		K = ht
		goto H
	}
	goto Y
eg:
	hI = *(*int32)(unsafe.Add(a, uint32(c)+152))
	if uint32(df-hI) < uint32(f) {
		goto I
	}
	lF = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	lG = int32(*(*uint8)(unsafe.Add(a, uint32(c)+156)))
	if lF != lG {
		goto I
	}
	if hI == 1 {
		N = cp
		aq = av
		aw = aN
		E = J
		aa = f
		ab = aM
		goto d
	}
	lH = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	lI = int32(*(*uint8)(unsafe.Add(a, uint32(c)+157)))
	if lH == lI {
		N = cp
		aq = av
		aw = aN
		E = J
		aa = f
		ab = aM
		goto d
	}
	goto I
eh:
	if L&16 == 0 {
		lw = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
		ap = cq<<6 | L<<12&61440 | lw&63
		goto v
	}
	if L&8 == 0 {
		lx = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
		hx = 63
		ly = int32(*(*uint8)(unsafe.Add(a, uint32(f)+3)))
		ap = cq<<12 | L<<18&1835008 | lx&hx<<6 | ly&hx
		goto v
	}
	lz = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	ej = 63
	hy = lz & ej
	lA = int32(*(*uint8)(unsafe.Add(a, uint32(f)+3)))
	hz = lA & ej
	lB = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	hA = lB & ej
	if L&4 == 0 {
		ap = cq<<18 | L<<24&50331648 | hA<<12 | hz<<6 | hy
		goto v
	}
	lC = int32(*(*uint8)(unsafe.Add(a, uint32(f)+5)))
	ap = cq<<24 | L<<30&1073741824 | hA<<18 | hz<<12 | hy<<6 | lC&63
	goto v
o:
	*(*int32)(unsafe.Add(a, uint32(bG))) = aO
	hG = 1
	goto ek
ei:
	hD = 1
	switch ap + -10 {
	case 0, 1, 2:
		aO = hD
		goto o
	case 3:
		goto eo
	default:
	}
	if uint32(ap+-8232) < 2 {
		goto ep
	}
	if ap == 133 {
		goto eq
	}
	hH = 0
	goto el
ej:
	if uint32(df+-1) <= uint32(f) {
		aO = hB
		goto o
	}
	lD = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if lD == 10 {
		goto er
	}
	hC = 1
es:
	aO = hC
	goto o
er:
	hC = 2
	goto es
ep:
	aO = 3
	goto o
eq:
	if ae != 0 {
		goto et
	}
	hF = 1
eu:
	aO = hF
	goto o
eo:
	if uint32(df+-1) <= uint32(f) {
		aO = hD
		goto o
	}
	lE = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if lE == 10 {
		goto ev
	}
	hE = 1
ew:
	aO = hE
	goto o
ev:
	hE = 2
	goto ew
et:
	hF = 2
	goto eu
aJ:
	goto ca
J:
	hL = K
	goto em
b9:
	bs = E
ex:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
ey:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ek = 0
ez:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hM = bs + ek
	hN = hM + 1
	if uint32(cP) <= uint32(hN) {
		goto b8
	}
	cr = ek + 1
	lO = int32(*(*int8)(unsafe.Add(a, uint32(hN))))
	if lO < -64 {
		ek = cr
		goto ez
	}
	l = bs + cr
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = l
	el = jv - bs - cr
	j = l
eA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if el != 0 {
		goto eB
	}
	p = 0
b:
	if p != 0 {
		goto eC
	}
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = cP
	bC = aq
	bD = cP
	bE = l
	bF = 1
	dK = bC
	dL = bD
	dM = bE
	dN = bF
	goto ao
eD:
	bC = aq
	bD = hU + cr
	bE = l
	bF = 3
	dK = bC
	dL = bD
	dM = bE
	dN = bF
	goto ao
eE:
	hT = *(*int32)(unsafe.Add(a, uint32(q)))
	hU = bs + hT
	hV = hU + cr
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = hV
	if hT == 0 {
		bs = hV
		goto ex
	}
	goto eD
eC:
	if -1 < p {
		goto ey
	}
	goto eE
eB:
	hO = -1
	dg = el + hO
	ac = int32(*(*int8)(unsafe.Add(a, uint32(j))))
	if hO < ac {
		dm = dg
		dn = j
		goto T
	}
	if 4294967231 < uint32(ac) {
		goto eF
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = j - l
	p = -22
	goto b
T:
	el = dm
	j = dn + 1
	goto eA
eF:
	if !(uint32(ac) < 4294967294) {
		*(*int32)(unsafe.Add(a, uint32(q))) = j - l
		p = -23
		goto b
	}
	hP = ac & 255
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(hP&63)+uint32(_consts[139]))))
	if uint32(bt) <= uint32(dg) {
		goto eG
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = j - l
	hQ = bt + (dg ^ -1)
	if uint32(hQ&255) < 5 {
		goto eH
	}
eG:
	dh = j + 1
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	if aY&192 == 128 {
		goto eI
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = dh + (l ^ -1)
	p = -8
	goto b
aK:
	dm = em
	dn = dh
	goto T
aL:
	dm = em
	dn = di
	goto T
aM:
	dm = em
	dn = dj
	goto T
eH:
	p = -3 - hQ&255
	goto b
eI:
	em = dg - bt
	switch bt + -1 {
	case 0:
		goto eJ
	case 1:
		goto eK
	case 2:
		goto eL
	case 3:
		goto eM
	case 4:
		goto eN
	default:
	}
	if uint32(bt) < 4 {
		goto aK
	}
	cs = -14
	ct = dh
U:
	*(*int32)(unsafe.Add(a, uint32(q))) = ct - (bt + l)
	p = cs
	goto b
eN:
	lV = int32(*(*int8)(unsafe.Add(a, uint32(j)+2)))
	if lV < -64 {
		goto eO
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = j + 2 - l + -2
	p = -9
	goto b
eM:
	lS = int32(*(*int8)(unsafe.Add(a, uint32(j)+2)))
	if lS < -64 {
		goto eP
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = j + 2 - l + -2
	p = -9
	goto b
eL:
	lQ = int32(*(*int8)(unsafe.Add(a, uint32(j)+2)))
	if lQ < -64 {
		goto eQ
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = j - l
	p = -9
	goto b
eK:
	di = j + 2
	lP = int32(*(*int8)(unsafe.Add(a, uint32(j)+2)))
	if lP < -64 {
		goto eR
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = di - l + -2
	p = -9
	goto b
eJ:
	if hP&62 != 0 {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = dh + (l ^ -1)
	p = -17
	goto b
eR:
	if ac != -32 {
		goto eS
	}
	if aY&32 == 0 {
		*(*int32)(unsafe.Add(a, uint32(q))) = di - l + -2
		p = -18
		goto b
	}
eS:
	if ac != -19 {
		goto aL
	}
	if uint32(aY) < 160 {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = di - l + -2
	p = -16
	goto b
eQ:
	dj = j + 3
	lR = int32(*(*int8)(unsafe.Add(a, uint32(j)+3)))
	if !(lR < -64) {
		*(*int32)(unsafe.Add(a, uint32(q))) = dj - l + -3
		p = -10
		goto b
	}
	if ac != -16 {
		goto eT
	}
	if aY&48 == 0 {
		*(*int32)(unsafe.Add(a, uint32(q))) = dj - l + -3
		p = -19
		goto b
	}
eT:
	if 4294967284 < uint32(ac) {
		goto eU
	}
	if ac != -12 {
		goto aM
	}
	if uint32(aY) < 144 {
		goto aM
	}
eU:
	*(*int32)(unsafe.Add(a, uint32(q))) = dj - l + -3
	p = -15
	goto b
eP:
	lT = int32(*(*int8)(unsafe.Add(a, uint32(j)+3)))
	if !(lT < -64) {
		*(*int32)(unsafe.Add(a, uint32(q))) = j + 3 - l + -3
		p = -10
		goto b
	}
	dk = j + 4
	lU = int32(*(*int8)(unsafe.Add(a, uint32(j)+4)))
	if !(lU < -64) {
		*(*int32)(unsafe.Add(a, uint32(q))) = dk - l + -4
		p = -11
		goto b
	}
	hR = -13
	if ac != -8 {
		cs = hR
		ct = dk
		goto U
	}
	if aY&56 != 0 {
		cs = hR
		ct = dk
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = dk - l + -4
	p = -20
	goto b
eO:
	lW = int32(*(*int8)(unsafe.Add(a, uint32(j)+3)))
	if !(lW < -64) {
		*(*int32)(unsafe.Add(a, uint32(q))) = j + 3 - l + -3
		p = -10
		goto b
	}
	lX = int32(*(*int8)(unsafe.Add(a, uint32(j)+4)))
	if !(lX < -64) {
		*(*int32)(unsafe.Add(a, uint32(q))) = j + 4 - l + -4
		p = -11
		goto b
	}
	dl = j + 5
	lY = int32(*(*int8)(unsafe.Add(a, uint32(j)+5)))
	if !(lY < -64) {
		*(*int32)(unsafe.Add(a, uint32(q))) = dl - l + -5
		p = -12
		goto b
	}
	hS = -14
	if ac != -4 {
		cs = hS
		ct = dl
		goto U
	}
	if aY&60 != 0 {
		cs = hS
		ct = dl
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = dl - l + -5
	p = -21
	goto b
b6:
	h1 = hZ
	goto b7
bZ:
	if cu != 0 {
		*(*int32)(unsafe.Add(a, uint32(i)+32)) = dJ
		*(*int32)(unsafe.Add(a, uint32(i)+16)) = ad
		h3 = -2
		*(*int32)(unsafe.Add(a, uint32(i)+52)) = h3
		h4 = do - ad
		*(*int32)(unsafe.Add(a, uint32(i)+60)) = h4
		h5 = cu - ad
		*(*int32)(unsafe.Add(a, uint32(i)+56)) = h5
		*(*int32)(unsafe.Add(a, uint32(i)+44)) = h5
		*(*int32)(unsafe.Add(a, uint32(i)+40)) = h4
		*(*int32)(unsafe.Add(a, uint32(i)+36)) = aw - ad
		u = c
		v = h3
		goto c
	}
	h6 = -1
	*(*int32)(unsafe.Add(a, uint32(i)+52)) = h6
	u = c
	v = h6
	goto c
}
func Fn5711(m *base.Module, l0 int32, l1 int32) {
	ac := m.StepsLeft
	a := m.M
	var bE, dj, o, e, f, g, h, bF, bG, bH, bI, bJ, bK, bL, bM, bN int32
	var bO, bP, bQ, bR, bS, bT, bU, u, ad, ae, af, G, H, I, J, ag int32
	var ah, ai, v, w, K, L, N, O, bj, bV, bW, aj, n, p, ak, d int32
	var al, q, r, am, P, an, ao, i, dk, bX, dl, j, b, dm, k, dn int32
	var l, do, bY, x, ap, aq, dp, dq, dr, ds, bZ, ar, as, dt, du, dv int32
	var dw, b0, at, au, dx, dy, dz, dA, b1, av, aw, ax, ay, az, aA, dB int32
	var dC, dD, dE, b2, aB, aC, dF, dG, dH, dI, b3, aD, aE, dJ, dK, dL int32
	var dM, b4, aF, aG, dN, dO, dP, dQ, b5, aH, dR, dS, dT, dU, b6, aI int32
	var dV, dW, dX, dY, b7, aJ, dZ, d0, d1, d2, b8, aK, d3, d4, d5, d6 int32
	var b9, aL, d7, d8, d9, ea, ca, aM, eb, ec, ed, ee, cb, aN, ef, eg int32
	var eh, ei, cc, aO, ej, ek, el, em, cd, aP, en, eo, ep, eq, ce, aQ int32
	var er, es, et, eu, cf, aR, ev, ew, ex, ey, cg, aS, ez, eA, eB, eC int32
	var ch, aT, eD, eE, eF, eG, ci, aU, eH, eI, eJ, eK, cj, aV, eL, eM int32
	var eN, eO, ck, aW, eP, eQ, eR, eS, cl, aX, eT, eU, eV, eW, cm, aY int32
	var eX, eY, eZ, e0, cn, aZ, e1, e2, e3, e4, co, a0, e5, e6, e7, e8 int32
	var cp, a1, e9, fa, fb, fc, cq, a2, fd, fe, ff, fg, cr, a3, fh, fi int32
	var fj, fk, cs, a4, fl, fm, fn, fo, ct, cu, cv, cw, cx, cy, cz, cA int32
	var cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO, cP, cQ int32
	var cR, cS, cT, cU, cV, Q, c, cW, y, bk, bl, z, cX, bm, s, a5 int32
	var bn, bo, bp, A, bq, br, cY, a6, a7, bs, t, cZ, c0, a8, bt, c1 int32
	var bu, a9, c2, ba, c3, R, B, bb, c4, bv, bw, bx, by, bc, bz, c5 int32
	var c6, bd, bA, S, c7, bB, c8, be, c9, da, db, dc, T, dd, de, C int32
	var bf, D, df, dg, bC, bg, dh, U, bh, V, W, X, bD, bi, Y, Z int32
	var aa, ab, E, F, di int32
	bE = 0
	dj = m.G0
	o = dj - 32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	f = e + 3072
	g = e + 2048
	h = e + 1024
	bF = *(*int32)(unsafe.Add(a, uint32(l0)))
	bG = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	bH = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	bI = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	bJ = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bK = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bL = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bM = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bN = *(*int32)(unsafe.Add(a, uint32(l1)))
	bO = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bP = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bQ = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bR = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bS = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	bT = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	bU = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	u = bE
	ad = bF
	ae = bG
	af = bH
	G = bI
	H = bJ
	I = bK
	J = bL
	ag = bM
	ah = bN
	ai = bO
	v = bP
	w = bQ
	K = bR
	L = bS
	N = bT
	O = bU
	bj = bE
	for {
		ac--
		if ac < 0 {
			ac = base.StepsOut(m, ac)
		}
		if 7 < uint32(bj) {
			break
		}
		bV = l0 + u
		bW = *(*int32)(unsafe.Add(a, uint32(bV)))
		aj = v ^ J
		n = 8
		p = 65280
		ak = ah ^ ad
		d = 255
		al = K ^ H
		q = 16
		r = 16711680
		am = N ^ af
		P = 24
		an = aj<<(uint(n)%32)&p | ak&d | al<<(uint(q)%32)&r | am<<(uint(P)%32)
		ao = bW + an
		i = 2
		dk = *(*int32)(unsafe.Add(a, uint32(e+ao&d<<(uint(i)%32))))
		bX = 4
		dl = *(*int32)(unsafe.Add(a, uint32(bV+bX)))
		j = 6
		b = 1020
		dm = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(ao)>>(uint(j)%32))&b)))
		k = 14
		dn = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(ao)>>(uint(k)%32))&b)))
		l = 22
		do = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(ao)>>(uint(l)%32))&b)))
		bY = dk ^ dl ^ dm ^ dn ^ do
		x = -16777216
		ap = aj&p | int32(uint32(ak)>>(uint(n)%32))&d | al<<(uint(n)%32)&r | am<<(uint(q)%32)&x
		aq = bY + ap
		dp = *(*int32)(unsafe.Add(a, uint32(e+aq&d<<(uint(i)%32))))
		dq = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(aq)>>(uint(j)%32))&b)))
		dr = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(aq)>>(uint(k)%32))&b)))
		ds = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(aq)>>(uint(l)%32))&b)))
		bZ = dp ^ dq ^ dr ^ ds ^ bW
		ar = int32(uint32(aj)>>(uint(n)%32))&p | int32(uint32(ak)>>(uint(q)%32))&d | al&r | am<<(uint(n)%32)&x
		as = bZ + ar
		dt = *(*int32)(unsafe.Add(a, uint32(e+as&d<<(uint(i)%32))))
		du = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(as)>>(uint(j)%32))&b)))
		dv = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(as)>>(uint(k)%32))&b)))
		dw = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(as)>>(uint(l)%32))&b)))
		b0 = dt ^ du ^ dv ^ dw ^ bY
		at = int32(uint32(aj)>>(uint(q)%32))&p | int32(uint32(ak)>>(uint(P)%32)) | int32(uint32(al)>>(uint(n)%32))&r | am&x
		au = b0 + at
		dx = *(*int32)(unsafe.Add(a, uint32(e+au&d<<(uint(i)%32))))
		dy = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(au)>>(uint(j)%32))&b)))
		dz = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(au)>>(uint(k)%32))&b)))
		dA = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(au)>>(uint(l)%32))&b)))
		b1 = dx ^ dy ^ dz ^ dA ^ bZ
		av = w ^ I
		aw = ai ^ ag
		ax = L ^ G
		ay = O ^ ae
		az = av<<(uint(n)%32)&p | aw&d | ax<<(uint(q)%32)&r | ay<<(uint(P)%32)
		aA = b1 + az
		dB = *(*int32)(unsafe.Add(a, uint32(e+aA&d<<(uint(i)%32))))
		dC = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(aA)>>(uint(j)%32))&b)))
		dD = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(aA)>>(uint(k)%32))&b)))
		dE = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(aA)>>(uint(l)%32))&b)))
		b2 = dB ^ dC ^ dD ^ dE ^ b0
		aB = av&p | int32(uint32(aw)>>(uint(n)%32))&d | ax<<(uint(n)%32)&r | ay<<(uint(q)%32)&x
		aC = b2 + aB
		dF = *(*int32)(unsafe.Add(a, uint32(e+aC&d<<(uint(i)%32))))
		dG = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(aC)>>(uint(j)%32))&b)))
		dH = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(aC)>>(uint(k)%32))&b)))
		dI = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(aC)>>(uint(l)%32))&b)))
		b3 = dF ^ dG ^ dH ^ dI ^ b1
		aD = int32(uint32(av)>>(uint(n)%32))&p | int32(uint32(aw)>>(uint(q)%32))&d | ax&r | ay<<(uint(n)%32)&x
		aE = b3 + aD
		dJ = *(*int32)(unsafe.Add(a, uint32(e+aE&d<<(uint(i)%32))))
		dK = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(aE)>>(uint(j)%32))&b)))
		dL = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(aE)>>(uint(k)%32))&b)))
		dM = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(aE)>>(uint(l)%32))&b)))
		b4 = dJ ^ dK ^ dL ^ dM ^ b2
		aF = int32(uint32(av)>>(uint(q)%32))&p | int32(uint32(aw)>>(uint(P)%32)) | int32(uint32(ax)>>(uint(n)%32))&r | ay&x
		aG = b4 + aF
		dN = *(*int32)(unsafe.Add(a, uint32(e+aG&d<<(uint(i)%32))))
		dO = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(aG)>>(uint(j)%32))&b)))
		dP = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(aG)>>(uint(k)%32))&b)))
		dQ = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(aG)>>(uint(l)%32))&b)))
		b5 = dN ^ dO ^ dP ^ dQ ^ b3
		aH = b5 + an
		dR = *(*int32)(unsafe.Add(a, uint32(e+aH&d<<(uint(i)%32))))
		dS = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(aH)>>(uint(j)%32))&b)))
		dT = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(aH)>>(uint(k)%32))&b)))
		dU = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(aH)>>(uint(l)%32))&b)))
		b6 = dR ^ dS ^ dT ^ dU ^ b4
		aI = b6 + ap
		dV = *(*int32)(unsafe.Add(a, uint32(e+aI&d<<(uint(i)%32))))
		dW = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(aI)>>(uint(j)%32))&b)))
		dX = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(aI)>>(uint(k)%32))&b)))
		dY = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(aI)>>(uint(l)%32))&b)))
		b7 = dV ^ dW ^ dX ^ dY ^ b5
		aJ = b7 + ar
		dZ = *(*int32)(unsafe.Add(a, uint32(e+aJ&d<<(uint(i)%32))))
		d0 = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(aJ)>>(uint(j)%32))&b)))
		d1 = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(aJ)>>(uint(k)%32))&b)))
		d2 = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(aJ)>>(uint(l)%32))&b)))
		b8 = dZ ^ d0 ^ d1 ^ d2 ^ b6
		aK = b8 + at
		d3 = *(*int32)(unsafe.Add(a, uint32(e+aK&d<<(uint(i)%32))))
		d4 = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(aK)>>(uint(j)%32))&b)))
		d5 = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(aK)>>(uint(k)%32))&b)))
		d6 = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(aK)>>(uint(l)%32))&b)))
		b9 = d3 ^ d4 ^ d5 ^ d6 ^ b7
		aL = b9 + az
		d7 = *(*int32)(unsafe.Add(a, uint32(e+aL&d<<(uint(i)%32))))
		d8 = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(aL)>>(uint(j)%32))&b)))
		d9 = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(aL)>>(uint(k)%32))&b)))
		ea = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(aL)>>(uint(l)%32))&b)))
		ca = d7 ^ d8 ^ d9 ^ ea ^ b8
		aM = ca + aB
		eb = *(*int32)(unsafe.Add(a, uint32(e+aM&d<<(uint(i)%32))))
		ec = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(aM)>>(uint(j)%32))&b)))
		ed = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(aM)>>(uint(k)%32))&b)))
		ee = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(aM)>>(uint(l)%32))&b)))
		cb = eb ^ ec ^ ed ^ ee ^ b9
		aN = cb + aD
		ef = *(*int32)(unsafe.Add(a, uint32(e+aN&d<<(uint(i)%32))))
		eg = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(aN)>>(uint(j)%32))&b)))
		eh = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(aN)>>(uint(k)%32))&b)))
		ei = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(aN)>>(uint(l)%32))&b)))
		cc = ef ^ eg ^ eh ^ ei ^ ca
		aO = cc + aF
		ej = *(*int32)(unsafe.Add(a, uint32(e+aO&d<<(uint(i)%32))))
		ek = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(aO)>>(uint(j)%32))&b)))
		el = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(aO)>>(uint(k)%32))&b)))
		em = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(aO)>>(uint(l)%32))&b)))
		cd = ej ^ ek ^ el ^ em ^ cb
		aP = cd + an
		en = *(*int32)(unsafe.Add(a, uint32(e+aP&d<<(uint(i)%32))))
		eo = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(aP)>>(uint(j)%32))&b)))
		ep = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(aP)>>(uint(k)%32))&b)))
		eq = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(aP)>>(uint(l)%32))&b)))
		ce = en ^ eo ^ ep ^ eq ^ cc
		aQ = ce + ap
		er = *(*int32)(unsafe.Add(a, uint32(e+aQ&d<<(uint(i)%32))))
		es = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(aQ)>>(uint(j)%32))&b)))
		et = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(aQ)>>(uint(k)%32))&b)))
		eu = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(aQ)>>(uint(l)%32))&b)))
		cf = er ^ es ^ et ^ eu ^ cd
		aR = cf + ar
		ev = *(*int32)(unsafe.Add(a, uint32(e+aR&d<<(uint(i)%32))))
		ew = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(aR)>>(uint(j)%32))&b)))
		ex = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(aR)>>(uint(k)%32))&b)))
		ey = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(aR)>>(uint(l)%32))&b)))
		cg = ev ^ ew ^ ex ^ ey ^ ce
		aS = cg + at
		ez = *(*int32)(unsafe.Add(a, uint32(e+aS&d<<(uint(i)%32))))
		eA = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(aS)>>(uint(j)%32))&b)))
		eB = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(aS)>>(uint(k)%32))&b)))
		eC = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(aS)>>(uint(l)%32))&b)))
		ch = ez ^ eA ^ eB ^ eC ^ cf
		aT = ch + az
		eD = *(*int32)(unsafe.Add(a, uint32(e+aT&d<<(uint(i)%32))))
		eE = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(aT)>>(uint(j)%32))&b)))
		eF = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(aT)>>(uint(k)%32))&b)))
		eG = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(aT)>>(uint(l)%32))&b)))
		ci = eD ^ eE ^ eF ^ eG ^ cg
		aU = ci + aB
		eH = *(*int32)(unsafe.Add(a, uint32(e+aU&d<<(uint(i)%32))))
		eI = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(aU)>>(uint(j)%32))&b)))
		eJ = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(aU)>>(uint(k)%32))&b)))
		eK = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(aU)>>(uint(l)%32))&b)))
		cj = eH ^ eI ^ eJ ^ eK ^ ch
		aV = cj + aD
		eL = *(*int32)(unsafe.Add(a, uint32(e+aV&d<<(uint(i)%32))))
		eM = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(aV)>>(uint(j)%32))&b)))
		eN = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(aV)>>(uint(k)%32))&b)))
		eO = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(aV)>>(uint(l)%32))&b)))
		ck = eL ^ eM ^ eN ^ eO ^ ci
		aW = ck + aF
		eP = *(*int32)(unsafe.Add(a, uint32(e+aW&d<<(uint(i)%32))))
		eQ = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(aW)>>(uint(j)%32))&b)))
		eR = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(aW)>>(uint(k)%32))&b)))
		eS = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(aW)>>(uint(l)%32))&b)))
		cl = eP ^ eQ ^ eR ^ eS ^ cj
		aX = cl + aF
		eT = *(*int32)(unsafe.Add(a, uint32(e+aX&d<<(uint(i)%32))))
		eU = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(aX)>>(uint(j)%32))&b)))
		eV = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(aX)>>(uint(k)%32))&b)))
		eW = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(aX)>>(uint(l)%32))&b)))
		cm = eT ^ eU ^ eV ^ eW ^ ck
		aY = cm + aD
		eX = *(*int32)(unsafe.Add(a, uint32(e+aY&d<<(uint(i)%32))))
		eY = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(aY)>>(uint(j)%32))&b)))
		eZ = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(aY)>>(uint(k)%32))&b)))
		e0 = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(aY)>>(uint(l)%32))&b)))
		cn = eX ^ eY ^ eZ ^ e0 ^ cl
		aZ = cn + aB
		e1 = *(*int32)(unsafe.Add(a, uint32(e+aZ&d<<(uint(i)%32))))
		e2 = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(aZ)>>(uint(j)%32))&b)))
		e3 = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(aZ)>>(uint(k)%32))&b)))
		e4 = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(aZ)>>(uint(l)%32))&b)))
		co = e1 ^ e2 ^ e3 ^ e4 ^ cm
		a0 = co + az
		e5 = *(*int32)(unsafe.Add(a, uint32(e+a0&d<<(uint(i)%32))))
		e6 = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(a0)>>(uint(j)%32))&b)))
		e7 = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(a0)>>(uint(k)%32))&b)))
		e8 = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(a0)>>(uint(l)%32))&b)))
		cp = e5 ^ e6 ^ e7 ^ e8 ^ cn
		a1 = cp + at
		e9 = *(*int32)(unsafe.Add(a, uint32(e+a1&d<<(uint(i)%32))))
		fa = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(a1)>>(uint(j)%32))&b)))
		fb = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(a1)>>(uint(k)%32))&b)))
		fc = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(a1)>>(uint(l)%32))&b)))
		cq = e9 ^ fa ^ fb ^ fc ^ co
		a2 = cq + ar
		fd = *(*int32)(unsafe.Add(a, uint32(e+a2&d<<(uint(i)%32))))
		fe = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(a2)>>(uint(j)%32))&b)))
		ff = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(a2)>>(uint(k)%32))&b)))
		fg = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(a2)>>(uint(l)%32))&b)))
		cr = fd ^ fe ^ ff ^ fg ^ cp
		a3 = cr + ap
		fh = *(*int32)(unsafe.Add(a, uint32(e+a3&d<<(uint(i)%32))))
		fi = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(a3)>>(uint(j)%32))&b)))
		fj = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(a3)>>(uint(k)%32))&b)))
		fk = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(a3)>>(uint(l)%32))&b)))
		cs = fh ^ fi ^ fj ^ fk ^ cq
		a4 = cs + an
		fl = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(a4)>>(uint(l)%32))&b)))
		fm = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(a4)>>(uint(k)%32))&b)))
		fn = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(a4)>>(uint(j)%32))&b)))
		fo = *(*int32)(unsafe.Add(a, uint32(e+a4&d<<(uint(i)%32))))
		ct = o + u
		*(*int32)(unsafe.Add(a, uint32(ct))) = cs
		*(*int32)(unsafe.Add(a, uint32(ct+bX))) = fl ^ (fm ^ (fo ^ fn)) ^ cr
		if u == P {
			cG = ad
			cH = ae
			cI = af
			cJ = G
			cK = H
			cL = I
			cM = J
			cN = ag
			cO = ah
			cP = ai
			cQ = v
			cR = w
			cS = K
			cT = L
			cU = N
			cV = O
		} else {
			cu = w ^ ai
			cv = v ^ ad
			if u == 8 {
				cw = -16711936
				cx = 16711935
				cy = v ^ cw
				cz = w ^ cw
				cA = K ^ cx
				cB = L ^ cx
				cC = N ^ 16776960
				cD = O ^ -16776961
				cE = cv ^ 255
				cF = cu ^ -16711681
			} else {
				cy = v
				cz = w
				cA = K
				cB = L
				cC = N
				cD = O
				cE = cv
				cF = cu
			}
			cG = cy
			cH = I ^ G
			cI = J ^ H
			cJ = ag ^ I
			cK = ah ^ J
			cL = ae
			cM = af
			cN = G
			cO = H
			cP = cz
			cQ = cA
			cR = cB
			cS = cC
			cT = cD
			cU = cE
			cV = cF
		}
		u = u + 8
		ad = cG
		ae = cH
		af = cI
		G = cJ
		H = cK
		I = cL
		J = cM
		ag = cN
		ah = cO
		ai = cP
		v = cQ
		w = cR
		K = cS
		L = cT
		N = cU
		O = cV
		bj = bj + 2
		continue
		break
	}
	Q = *(*int32)(unsafe.Add(a, uint32(o)+4))
	c = 16
	cW = int32(uint32(Q) >> (uint(c) % 32))
	y = *(*int32)(unsafe.Add(a, uint32(o)))
	bk = y << (uint(c) % 32)
	bl = cW | bk
	z = *(*int32)(unsafe.Add(a, uint32(o)+24))
	cX = bl ^ bL ^ z
	bm = int32(uint32(y) >> (uint(c) % 32))
	s = *(*int32)(unsafe.Add(a, uint32(o)+28))
	a5 = int32(uint32(s) >> (uint(c) % 32))
	bn = (cX^bm^y^Q^a5)<<(uint(c)%32) ^ bO
	bo = s ^ bM
	bp = bn ^ int32(uint32(bo)>>(uint(c)%32))
	A = 65535
	bq = z ^ bN
	br = int32(uint32(bq)>>(uint(c)%32)) ^ bF
	cY = bo << (uint(c) % 32)
	a6 = br ^ cY
	a7 = int32(uint32(a6) >> (uint(c) % 32))
	bs = br << (uint(c) % 32)
	t = -65536
	cZ = a6 & t
	c0 = a7 | bs ^ cZ
	a8 = int32(uint32(z) >> (uint(c) % 32))
	bt = Q & A
	c1 = Q << (uint(c) % 32)
	bu = *(*int32)(unsafe.Add(a, uint32(o)+8))
	a9 = bu << (uint(c) % 32)
	c2 = bK ^ y&A ^ bl ^ z ^ bt ^ c1 ^ a9
	ba = int32(uint32(bu) >> (uint(c) % 32))
	c3 = (a8^(c2^ba)^a5^s)<<(uint(c)%32) ^ bP
	R = z << (uint(c) % 32)
	B = c3 ^ int32(uint32(R^(cX^a9)^s)>>(uint(c)%32))
	bb = int32(uint32(c3) >> (uint(c) % 32))
	c4 = a5 ^ a8
	bv = *(*int32)(unsafe.Add(a, uint32(o)+16))
	bw = int32(uint32(bv) >> (uint(c) % 32))
	bx = y & t
	by = *(*int32)(unsafe.Add(a, uint32(o)+12))
	bc = by << (uint(c) % 32)
	bz = int32(uint32(by) >> (uint(c) % 32))
	c5 = s&t ^ bI ^ bk ^ bm ^ bx ^ bt ^ bu ^ ba ^ bc ^ bz
	c6 = (c4^bw^c5)<<(uint(c)%32) ^ bR
	bd = int32(uint32(c6) >> (uint(c) % 32))
	bA = bv << (uint(c) % 32)
	S = s << (uint(c) % 32)
	c7 = *(*int32)(unsafe.Add(a, uint32(o)+20))
	bB = c7 << (uint(c) % 32)
	c8 = int32(uint32(R^(c5^bA)^S^bB)>>(uint(c)%32)) ^ bS
	be = c8 << (uint(c) % 32)
	c9 = int32(uint32(c7) >> (uint(c) % 32))
	da = bG ^ (bx | s&A) ^ a8 ^ bk ^ bt ^ c1 ^ ba ^ bc ^ bv ^ bw ^ bB ^ c9
	db = (da^a5)<<(uint(c)%32) ^ bT
	dc = z ^ bH ^ y ^ cW ^ a9 ^ by ^ bz
	T = db ^ int32(uint32(R^(dc^bA^bB)^S)>>(uint(c)%32))
	dd = bl ^ Q&t ^ bJ ^ bx ^ bm ^ a9 ^ ba
	de = (c4^s^bz^dd)<<(uint(c)%32) ^ bQ
	C = de ^ int32(uint32(R^(c2^bc)^S)>>(uint(c)%32))
	bf = C << (uint(c) % 32)
	D = T << (uint(c) % 32)
	df = da ^ S
	dg = (dc ^ bw ^ c9 ^ a8) << (uint(c) % 32)
	bC = int32(uint32(df)>>(uint(c)%32)) | (bq&t ^ bq<<(uint(c)%32)) ^ bU
	bg = cY ^ (df^bo)&t ^ dg ^ bC
	dh = bg & t
	U = int32(uint32(bg) >> (uint(c) % 32))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bp&A ^ c0 ^ B ^ bb ^ bd ^ be ^ T ^ bf ^ D ^ dh ^ U
	bh = bn & t
	V = int32(uint32(bn) >> (uint(c) % 32))
	W = c6 ^ int32(uint32(R^(dd^bc)^S^bA)>>(uint(c)%32))
	X = B << (uint(c) % 32)
	bD = bC & A
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bh ^ c0 ^ V ^ bb ^ B ^ bd ^ W ^ be ^ X ^ bf ^ D ^ bD ^ U
	bi = bp << (uint(c) % 32)
	Y = int32(uint32(de) >> (uint(c) % 32))
	Z = W << (uint(c) % 32)
	aa = c8 ^ dg
	ab = int32(uint32(aa) >> (uint(c) % 32))
	E = int32(uint32(db) >> (uint(c) % 32))
	F = bC << (uint(c) % 32)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = V ^ (br&A | bs) ^ bh ^ bi ^ X ^ Y ^ C ^ Z ^ ab ^ T ^ E ^ bD ^ F ^ U
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = bi | a7 ^ bp ^ bb ^ B ^ aa ^ Y ^ C ^ Z ^ ab ^ E ^ bf ^ D ^ F
	di = cZ ^ bs
	*(*int32)(unsafe.Add(a, uint32(l0))) = V ^ (di | a7) ^ bh ^ aa ^ X ^ Y ^ Z ^ ab ^ E ^ F ^ bD ^ U
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = a7 ^ a6 ^ V ^ bi ^ W ^ aa ^ X ^ Y ^ C ^ Z ^ ab ^ E ^ D ^ F ^ bg
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = B ^ a6 ^ bb ^ W ^ bd ^ be ^ aa ^ C ^ ab ^ E ^ T ^ bf ^ D ^ F ^ bg
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = bi ^ di | V ^ bh ^ B ^ bd ^ W ^ be ^ X ^ Y ^ C ^ Z ^ E ^ T ^ D ^ F ^ U ^ dh
	m.StepsLeft = ac
	return
}
func Fn5864(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bM, c, e, bN, v, av, w, bO, x, bP, aw, bQ, ax, ay, az, bR int32
	var y, aA, z, bS, A, bT, aB, bU, aC, aD, aE, bV, B, aF, C, bW int32
	var D, bX, aG, bY, aH, aI, aJ, bZ, aK, b0, b1, b2, aL, E, aM, p int32
	var F, aN, aO, b3, G, b4, b5, q, aP, H, aQ, aR, b6, I, r, J int32
	var aS, K, b7, L, b8, aT, b9, aU, aV, aW, ca, cb, N, cc, O, cd int32
	var P, ce, cf, Q, aX, cg, ch, aY, ci, cj, ck, aZ, k, l, cl, a0 int32
	var a1, R, S, a2, a3, cm, cn, a4, s, a5, t, a6, T, U, V, n int32
	var a7, a8, co, cp, h, a9, ba, W, bb, X, cq, Y, cr, bc, cs, bd int32
	var be, bf, ct, bg, Z, aa, bh, g, f, o, bi, i, cu, cv, cw, cx int32
	var cy, cz, cA, cB, j, cC, bj, ab, cD, bk, ac, cE, bl, ad, cF, bm int32
	var ae, cG, bn, af, cH, bo, bp, cI, ag, bq, cJ, br, bs, u, cK, ah int32
	var cL, cM, bt, cN, ai, cO, bu, aj, bv, ak, cP, al, cQ, bw, cR, bx int32
	var by, bz, cS, cT, cU, cV, cW, cX, cY, cZ, c0, bA, c1, c2, c3, am int32
	var c4, an, c5, ao, c6, c7, ap, bB, c8, c9, aq, da, bC, db, ar, dc int32
	var dd, bD, de, bE, df, dg, dh, bF, as, bG, at, di, au, dj, bH, dk int32
	var bI, bJ, bK, dl, d int32
	var bL float64
	bM = m.G0
	c = bM - 32
	m.G0 = c
	e = l1
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	switch bN + -1 {
	case 0:
		goto n
	case 1:
		goto o
	case 2:
		goto p
	case 3:
		goto q
	case 4:
		goto r
	case 5:
		goto s
	case 6:
		goto f
	case 7:
		goto t
	default:
	case 9:
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = 8
	bF = -1
	if l2&512 == 0 {
		d = bF
		goto b
	}
	as = *(*int32)(unsafe.Add(a, uint32(l0)))
	if as != 0 {
		goto v
	}
	au = 4
w:
	m.StepsLeft = b - 1
	Fn5447(m, l0, au)
	a = m.M
	b = m.StepsLeft
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	bH = *(*int32)(unsafe.Add(a, uint32(l0)))
	dk = *(*int32)(unsafe.Add(a, uint32(bH)+12))
	bI = bH
	bJ = au
	bK = dk
x:
	*(*int32)(unsafe.Add(a, uint32(bI+bK)+16)) = 1819047278
	dl = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(dl)+12)) = bJ
	d = bF
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return d
u:
	dh = *(*int32)(unsafe.Add(a, uint32(e)))
	e = dh + 8
	goto e
f:
	aq = *(*int32)(unsafe.Add(a, uint32(e)))
	da = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bC = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bC
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = da
	*(*int32)(unsafe.Add(a, uint32(c))) = aq
	if bC&65280 == 0 {
		goto y
	}
	db = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = db + 1
y:
	m.StepsLeft = b - 1
	ar = Fn5865(m, l0, c, l2, l3)
	a = m.M
	b = m.StepsLeft
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if dd == 0 {
		d = ar
		goto b
	}
	bD = *(*int32)(unsafe.Add(a, uint32(c)))
	de = *(*int32)(unsafe.Add(a, uint32(bD)))
	bE = de + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = bE
	if bE != 0 {
		d = ar
		goto b
	}
	df = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn5094(m, df)
	a = m.M
	b = m.StepsLeft
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	d = ar
	goto b
t:
	aZ = *(*int32)(unsafe.Add(a, uint32(e)))
	k = *(*int32)(unsafe.Add(a, uint32(aZ)+16))
	l = *(*int32)(unsafe.Add(a, _consts[142]))
	if k == l {
		V = k
		n = aZ
		goto z
	}
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(l)+16)))
	if cl&1 == 0 {
		goto A
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(k)+268))
	if a0 != 0 {
		goto B
	}
	a6 = 0
C:
	T = *(*int32)(unsafe.Add(a, uint32(e)))
	U = *(*int32)(unsafe.Add(a, uint32(T)+16))
	if a6 == 0 {
		goto D
	}
	V = U
	n = T
z:
	a7 = 0
	a8 = *(*int32)(unsafe.Add(a, uint32(n)+16))
	co = int32(*(*uint8)(unsafe.Add(a, uint32(a8)+19)))
	if co&64 == a7 {
		h = a7
		goto E
	}
	cp = *(*int32)(unsafe.Add(a, uint32(a8)+20))
	h = n + cp<<4 + 44
E:
	a9 = *(*int32)(unsafe.Add(a, uint32(h)))
	if a9&128 == 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = 6
	ba = -1
	if l2&512 == 0 {
		d = ba
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)))
	if W != 0 {
		goto G
	}
	Y = 4
H:
	m.StepsLeft = b - 1
	Fn5447(m, l0, Y)
	a = m.M
	b = m.StepsLeft
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l0)))
	cs = *(*int32)(unsafe.Add(a, uint32(bc)+12))
	bd = bc
	be = Y
	bf = cs
I:
	*(*int32)(unsafe.Add(a, uint32(bd+bf)+16)) = 1819047278
	ct = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(ct)+12)) = be
	d = ba
	goto b
s:
	aY = *(*int32)(unsafe.Add(a, uint32(e)))
	ci = *(*int32)(unsafe.Add(a, uint32(aY)+12))
	m.StepsLeft = b - 1
	cj = Fn5862(m, l0, aY+16, ci, l2, l3)
	a = m.M
	b = m.StepsLeft
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	d = cj
	goto b
r:
	bL = *(*float64)(unsafe.Add(a, uint32(e)))
	if 9218868437227405311 < base.I64_reinterpret_f64(bL)&9223372036854775807 {
		goto J
	}
	m.StepsLeft = b - 1
	Fn5863(m, l0, bL, l2)
	a = m.M
	b = m.StepsLeft
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	d = 0
	goto b
q:
	aL = c + 31
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	if -1 < E {
		goto K
	}
	aM = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+31)) = uint8(aM)
	p = aM - E
	F = c + 30
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aN = 10
	aO = base.I32_div_u_s(p, aN)
	b3 = p - aO*aN | 48
	*(*uint8)(unsafe.Add(a, uint32(F))) = uint8(b3)
	G = F + -1
	if 9 < uint32(p) {
		p = aO
		F = G
		goto L
	}
	b4 = 45
	*(*uint8)(unsafe.Add(a, uint32(G))) = uint8(b4)
	I = G
M:
	r = aL - I
	J = *(*int32)(unsafe.Add(a, uint32(l0)))
	if J == 0 {
		L = r
		goto N
	}
	aS = *(*int32)(unsafe.Add(a, uint32(J)+12))
	K = aS + r
	b7 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(K) < uint32(b7) {
		aU = aS
		aV = K
		aW = J
		goto O
	}
	L = K
N:
	m.StepsLeft = b - 1
	Fn5447(m, l0, L)
	a = m.M
	b = m.StepsLeft
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l0)))
	b9 = *(*int32)(unsafe.Add(a, uint32(aT)+12))
	aU = b9
	aV = L
	aW = aT
O:
	if r == 0 {
		goto P
	}
	base.MemoryCopy(m, aW+aU+16, I, r)
P:
	ca = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(ca)+12)) = aV
	d = 0
	goto b
o:
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	if B != 0 {
		goto Q
	}
	D = 5
R:
	m.StepsLeft = b - 1
	Fn5447(m, l0, D)
	a = m.M
	b = m.StepsLeft
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l0)))
	bY = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	aH = aG
	aI = D
	aJ = bY
S:
	bZ = 0
	aK = aH + aJ
	b0 = int32(*(*uint8)(unsafe.Add(a, _consts[143])))
	*(*uint8)(unsafe.Add(a, uint32(aK)+20)) = uint8(b0)
	b1 = *(*int32)(unsafe.Add(a, _consts[144]))
	*(*int32)(unsafe.Add(a, uint32(aK)+16)) = b1
	b2 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b2)+12)) = aI
	d = bZ
	goto b
p:
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	if y != 0 {
		goto T
	}
	A = 4
U:
	m.StepsLeft = b - 1
	Fn5447(m, l0, A)
	a = m.M
	b = m.StepsLeft
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l0)))
	bU = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	aC = aB
	aD = A
	aE = bU
V:
	*(*int32)(unsafe.Add(a, uint32(aC+aE)+16)) = 1702195828
	bV = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(bV)+12)) = aD
	d = 0
	goto b
n:
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	if v != 0 {
		goto W
	}
	x = 4
X:
	m.StepsLeft = b - 1
	Fn5447(m, l0, x)
	a = m.M
	b = m.StepsLeft
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l0)))
	bQ = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	ax = aw
	ay = x
	az = bQ
Y:
	*(*int32)(unsafe.Add(a, uint32(ax+az)+16)) = 1819047278
	bR = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(bR)+12)) = ay
	d = 0
	goto b
W:
	av = *(*int32)(unsafe.Add(a, uint32(v)+12))
	w = av + 4
	bO = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(w) < uint32(bO) {
		ax = v
		ay = w
		az = av
		goto Y
	}
	x = w
	goto X
a:
	m.StepsLeft = b
	return 0
T:
	aA = *(*int32)(unsafe.Add(a, uint32(y)+12))
	z = aA + 4
	bS = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(z) < uint32(bS) {
		aC = y
		aD = z
		aE = aA
		goto V
	}
	A = z
	goto U
Q:
	aF = *(*int32)(unsafe.Add(a, uint32(B)+12))
	C = aF + 5
	bW = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(C) < uint32(bW) {
		aH = B
		aI = C
		aJ = aF
		goto S
	}
	D = C
	goto R
K:
	b5 = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+31)) = uint8(b5)
	q = E
	aP = aL
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	H = aP + -1
	aQ = 10
	aR = base.I32_div_u_s(q, aQ)
	b6 = q - aR*aQ | 48
	*(*uint8)(unsafe.Add(a, uint32(H))) = uint8(b6)
	if 9 < uint32(q) {
		q = aR
		aP = H
		goto Z
	}
	I = H
	goto M
J:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = 7
	N = *(*int32)(unsafe.Add(a, uint32(l0)))
	if N != 0 {
		goto aa
	}
	P = 1
ab:
	m.StepsLeft = b - 1
	Fn5447(m, l0, P)
	a = m.M
	b = m.StepsLeft
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	cf = *(*int32)(unsafe.Add(a, uint32(l0)))
	Q = P
	aX = cf
ac:
	cg = 48
	*(*uint8)(unsafe.Add(a, uint32(aX+Q+15))) = uint8(cg)
	ch = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(ch)+12)) = Q
	d = 0
	goto b
aa:
	cc = *(*int32)(unsafe.Add(a, uint32(N)+12))
	O = cc + 1
	cd = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(O) < uint32(cd) {
		Q = O
		aX = N
		goto ac
	}
	P = O
	goto ab
D:
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(U)+19)))
	if c2&16 == 0 {
		goto f
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(U)+304))
	if c3 != 0 {
		e = T + 48
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = 11
	am = *(*int32)(unsafe.Add(a, uint32(l0)))
	if am != 0 {
		goto ad
	}
	ao = 1
ae:
	m.StepsLeft = b - 1
	Fn5447(m, l0, ao)
	a = m.M
	b = m.StepsLeft
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(l0)))
	ap = ao
	bB = c7
af:
	c8 = 48
	*(*uint8)(unsafe.Add(a, uint32(bB+ap+15))) = uint8(c8)
	c9 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(c9)+12)) = ap
	d = -1
	goto b
c:
	a6 = t
	goto C
A:
	a4 = k
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = *(*int32)(unsafe.Add(a, uint32(a4)+8))
	a5 = base.B2i32(s == l)
	if s == l {
		t = a5
		goto c
	}
	if s != 0 {
		a4 = s
		goto ag
	}
	t = a5
	goto c
B:
	a1 = a0 + 1
	R = 0
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	S = a1 + -1
	a2 = 0
	a3 = base.B2i32(S != a2)
	if S == a2 {
		t = a3
		goto c
	}
	cm = *(*int32)(unsafe.Add(a, uint32(k)+284))
	cn = *(*int32)(unsafe.Add(a, uint32(cm+R)))
	if cn != l {
		a1 = S
		R = R + 4
		goto ah
	}
	t = a3
	goto c
F:
	*(*int32)(unsafe.Add(a, uint32(h))) = a9 | 128
	bg = V + 40
	Z = 8476587
	aa = 13
	bh = 0
	g = 5381
	f = bh
	o = bh
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bi = aa + o
	if uint32(bi) < 8 {
		goto aj
	}
	i = 33
	cu = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[145]))))
	cv = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[146]))))
	cw = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[147]))))
	cx = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[148]))))
	cy = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[149]))))
	cz = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[150]))))
	cA = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[151]))))
	cB = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[152]))))
	g = (((((((g*i+cu)*i+cv)*i+cw)*i+cx)*i+cy)*i+cz)*i+cA)*i + cB
	f = f + 8
	o = o + -8
	goto ai
G:
	bb = *(*int32)(unsafe.Add(a, uint32(W)+12))
	X = bb + 4
	cq = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(X) < uint32(cq) {
		bd = W
		be = X
		bf = bb
		goto I
	}
	Y = X
	goto H
ak:
	cN = *(*int32)(unsafe.Add(a, uint32(bt)))
	ai = 0
	m.StepsLeft = b - 1
	Fn4818(m, cN, n, V, c, ai, ai, ai)
	a = m.M
	b = m.StepsLeft
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if bu != 0 {
		goto al
	}
	if l2&512 == 0 {
		goto am
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aj != 0 {
		goto an
	}
	al = 4
ao:
	m.StepsLeft = b - 1
	Fn5447(m, l0, al)
	a = m.M
	b = m.StepsLeft
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	bw = *(*int32)(unsafe.Add(a, uint32(l0)))
	cR = *(*int32)(unsafe.Add(a, uint32(bw)+12))
	bx = bw
	by = al
	bz = cR
ap:
	*(*int32)(unsafe.Add(a, uint32(bx+bz)+16)) = 1819047278
	cS = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(cS)+12)) = by
am:
	cT = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = cT & -129
	d = -1
	goto b
aj:
	j = Z - o
	switch bi {
	default:
		ag = g
	case 1:
		goto aq
	case 2:
		bn = g
		af = j
		goto g
	case 3:
		goto ar
	case 4:
		bl = g
		ad = j
		goto h
	case 5:
		goto as
	case 6:
		bj = g
		ab = j
		goto i
	case 7:
		goto at
	}
au:
	bq = *(*int32)(unsafe.Add(a, uint32(bg)+16))
	cJ = *(*int32)(unsafe.Add(a, uint32(bg)+12))
	br = bq + (cJ|ag)<<2
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	if bs != -1 {
		goto aw
	}
	bt = 0
ax:
	goto ak
j:
	cI = int32(*(*int8)(unsafe.Add(a, uint32(bp))))
	ag = bo*33 + cI
	goto au
g:
	cH = int32(*(*int8)(unsafe.Add(a, uint32(af))))
	bo = bn*33 + cH
	bp = af + 1
	goto j
k:
	cG = int32(*(*int8)(unsafe.Add(a, uint32(ae))))
	bn = bm*33 + cG
	af = ae + 1
	goto g
h:
	cF = int32(*(*int8)(unsafe.Add(a, uint32(ad))))
	bm = bl*33 + cF
	ae = ad + 1
	goto k
l:
	cE = int32(*(*int8)(unsafe.Add(a, uint32(ac))))
	bl = bk*33 + cE
	ad = ac + 1
	goto h
i:
	cD = int32(*(*int8)(unsafe.Add(a, uint32(ab))))
	bk = bj*33 + cD
	ac = ab + 1
	goto l
at:
	cC = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[145]))))
	bj = g*33 + cC
	ab = Z - o + 1
	goto i
aq:
	bo = g
	bp = j
	goto j
ar:
	bm = g
	ae = j
	goto k
as:
	bk = g
	ac = j
	goto l
aw:
	u = bq + bs
	cK = *(*int32)(unsafe.Add(a, uint32(u)+16))
	if cK != ag|-2147483648 {
		goto d
	}
	ah = *(*int32)(unsafe.Add(a, uint32(u)+20))
	if ah == 0 {
		goto d
	}
	cL = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	if cL != aa {
		goto d
	}
	m.StepsLeft = b - 1
	cM = Fn7207(m, ah+16, Z, aa)
	a = m.M
	b = m.StepsLeft
	if cM == 0 {
		bt = u
		goto ax
	}
d:
	br = u + 12
	goto av
al:
	if bu != 8 {
		goto m
	}
	cU = *(*int32)(unsafe.Add(a, uint32(c)))
	if cU != n {
		goto m
	}
	cV = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = cV & -129
	m.StepsLeft = b - 1
	cW = Fn5865(m, l0, c, l2, l3)
	a = m.M
	b = m.StepsLeft
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	bA = cW
ay:
	m.StepsLeft = b - 1
	Fn5095(m, c)
	a = m.M
	b = m.StepsLeft
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	d = bA
	goto b
an:
	bv = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	ak = bv + 4
	cP = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(ak) < uint32(cP) {
		bx = aj
		by = ak
		bz = bv
		goto ap
	}
	al = ak
	goto ao
m:
	m.StepsLeft = b - 1
	cY = Fn5864(m, l0, c, l2, l3)
	a = m.M
	b = m.StepsLeft
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = c0 & -129
	bA = cY
	goto ay
ad:
	c4 = *(*int32)(unsafe.Add(a, uint32(am)+12))
	an = c4 + 1
	c5 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(an) < uint32(c5) {
		ap = an
		bB = am
		goto af
	}
	ao = an
	goto ae
v:
	bG = *(*int32)(unsafe.Add(a, uint32(as)+12))
	at = bG + 4
	di = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(at) < uint32(di) {
		bI = as
		bJ = at
		bK = bG
		goto x
	}
	au = at
	goto w
}
func Fn5865(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var dS, f, dT, i, cn, co, dU, cp, dV, Z, aa, aP, aQ, ab, cq, cr int32
	var dW, cs, dX, ct, ac, ad, ae, aR, af, cu, aS, dY, dZ, d0, cv, cw int32
	var k, d1, cx, d2, d3, aT, d4, d5, aU, aV, cy, aW, d6, aX, d7, cz int32
	var d8, cA, cB, cC, d9, aY, ea, aZ, eb, a0, ec, ed, a1, cD, ee, ef int32
	var eg, a2, a3, F, a4, a5, eh, ei, ag, cE, ej, ek, el, cF, em, a6 int32
	var en, a7, eo, a8, ep, eq, cG, a9, er, es, et, eu, cH, ev, ew, ex int32
	var ba, ey, bb, cI, bc, ez, bd, eA, cJ, eB, cK, cL, cM, eC, eD, be int32
	var eE, bf, eF, cN, cO, eG, cP, eH, eI, bg, eJ, bh, eK, bi, eL, eM int32
	var bj, cQ, eN, eO, bk, eP, eQ, bl, cR, eR, eS, eT, cS, eU, eV, cT int32
	var cU, P, cV, ah, eW, eX, eY, t, u, v, ai, bm, bn, cW, cX, z int32
	var aj, bo, bp, cY, bq, eZ, br, e0, cZ, e1, c0, c1, c2, e2, c3, e3 int32
	var bs, e4, c4, c5, G, c6, ak, al, am, bt, c7, c8, e5, bu, e6, bv int32
	var c9, bw, da, e7, bx, e8, an, Q, ao, e9, fa, by, ap, bz, R, fb int32
	var fc, bA, fd, fe, ff, bB, c, A, j, n, d, H, e, w, s, p int32
	var db, bC, x, B, C, I, J, D, S, fg, dc, dd, de, fh, fi, T int32
	var y, o, K, L, fj, bD, fk, bE, fl, bF, fm, fn, bG, df, fo, fp int32
	var fq, fr, fs, ft, fu, fv, aq, fw, fx, fy, fz, fA, fB, fC, fD, fE int32
	var dg, fF, fG, dh, fH, U, bH, fI, bI, fJ, bJ, fK, fL, di, bK, fM int32
	var fN, fO, fP, fQ, fR, fS, bL, fT, bM, dj, bN, fU, bO, fV, dk, fW int32
	var dl, dm, dn, fX, bP, fY, bQ, fZ, bR, f0, f1, do, bS, f2, f3, f4 int32
	var f5, bT, f6, bU, f7, bV, f8, f9, dp, bW, ga, gb, dq, ar, bX, dr int32
	var ds, gc, bY, gd, ge, as, dt, bZ, du, dv, gf, b0, at, b1, dw, b2 int32
	var gg, b3, gh, dx, gi, dy, dz, dA, gj, b4, gk, b5, gl, b6, gm, gn int32
	var b7, dB, gp, dC, dD, gq, V, b8, gr, b9, gs, dE, ca, dF, gt, gu int32
	var cb, dG, dH, gv, gw, gx, dI, gy, gz, dJ, gA, gB, dK, gC, gD, gE int32
	var au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ int32
	var aK, aL, q, W, E, r, l, cc, aM, cd, ce, dL, dM, gF, dN, gG int32
	var cf, gH, dO, gI, gJ, N, dP, gK, cg, gL, dQ, gM, ch, gN, aN, X int32
	var gO, gP, ci, cj, aO, gQ, Y, gR, gS, dR, ck, cl, cm, gT, O, g int32
	var h int32
	dS = m.G0
	f = dS - 48
	m.G0 = f
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if dT != 7 {
		goto F
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	if l2&16 == 0 {
		goto G
	}
	t = i
	u = 1
	v = 0
c:
	if t == 0 {
		goto H
	}
	ai = t
	bm = u
	bn = v
n:
	cW = ai
	cX = bm
	z = bn
	aj = ai
I:
	bo = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	if bo&32 == 0 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = 6
	bp = *(*int32)(unsafe.Add(a, uint32(l0)))
	if bp != 0 {
		goto K
	}
	br = 4
L:
	m.StepsLeft = b - 1
	Fn5447(m, l0, br)
	a = m.M
	b = m.StepsLeft
	e0 = m.ExcPending
	if e0 != 0 {
		goto a
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(l0)))
	e1 = *(*int32)(unsafe.Add(a, uint32(cZ)+12))
	c0 = e1
	c1 = cZ
	c2 = br
M:
	*(*int32)(unsafe.Add(a, uint32(c1+c0)+16)) = 1819047278
	e2 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(e2)+12)) = c2
	c3 = -1
	if z == 0 {
		g = f
		h = c3
		goto b
	}
	e3 = int32(*(*uint8)(unsafe.Add(a, uint32(z)+4)))
	if e3&64 != 0 {
		g = f
		h = c3
		goto b
	}
	bs = -1
	e4 = *(*int32)(unsafe.Add(a, uint32(z)))
	c4 = e4 + bs
	*(*int32)(unsafe.Add(a, uint32(z))) = c4
	if c4 == 0 {
		ck = f
		cl = z
		cm = bs
		goto h
	}
	g = f
	h = bs
b:
	m.G0 = g + 48
	m.StepsLeft = b
	return h
d:
	g = O
	h = -1
	goto b
h:
	m.StepsLeft = b - 1
	Fn5253(m, cl)
	a = m.M
	b = m.StepsLeft
	gT = m.ExcPending
	if gT != 0 {
		goto a
	}
	g = ck
	h = cm
	goto b
o:
	if c6 != 0 {
		goto N
	}
	bt = *(*int32)(unsafe.Add(a, uint32(l0)))
	if bt != 0 {
		goto O
	}
	an = 91
	Q = 1
	ao = 0
i:
	m.StepsLeft = b - 1
	Fn5447(m, l0, Q)
	a = m.M
	b = m.StepsLeft
	e9 = m.ExcPending
	if e9 != 0 {
		goto a
	}
	fa = *(*int32)(unsafe.Add(a, uint32(l0)))
	by = an
	ap = Q
	bz = fa
	R = ao
p:
	*(*uint8)(unsafe.Add(a, uint32(bz+ap+15))) = uint8(by)
	fb = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(fb)+12)) = ap
	fc = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = fc + 1
	bA = 0
	if G == bA {
		q = l0
		W = l2
		E = l3
		r = f
		l = ak
		cc = bA
		aM = al
		cd = am
		ce = R
		goto j
	}
	fd = *(*int32)(unsafe.Add(a, uint32(G)+24))
	if fd == 0 {
		q = l0
		W = l2
		E = l3
		r = f
		l = ak
		cc = bA
		aM = al
		cd = am
		ce = R
		goto j
	}
	fe = *(*int32)(unsafe.Add(a, uint32(G)+20))
	ff = *(*int32)(unsafe.Add(a, uint32(G)+16))
	bB = 0
	c = l0
	A = l1
	j = l2
	n = l3
	d = f
	H = G
	e = ak
	w = bB
	s = ff
	p = al
	db = bB
	bC = fe
	x = am
	B = R
	C = l2 & 512
	I = l2 & -33
	J = f + 46
	D = f + 47
	S = bB
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bC == 0 {
		q = c
		W = j
		E = n
		r = d
		l = e
		cc = w
		aM = p
		cd = x
		ce = B
		goto j
	}
	fg = int32(*(*uint8)(unsafe.Add(a, uint32(H)+8)))
	if fg&4 == 0 {
		goto Q
	}
	T = S
	y = s
	o = db
	K = s + 16
	L = S + 1
q:
	fj = int32(*(*uint8)(unsafe.Add(a, uint32(y)+8)))
	if fj == 0 {
		au = c
		av = A
		aw = j
		ax = n
		ay = d
		az = H
		aA = e
		aB = w
		aC = p
		aD = o
		aE = K
		aF = x
		aG = B
		aH = C
		aI = I
		aJ = J
		aK = D
		aL = L
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	if B != 0 {
		goto R
	}
	if w&1 == 0 {
		goto S
	}
	bD = *(*int32)(unsafe.Add(a, uint32(c)))
	if bD != 0 {
		goto T
	}
	bF = 1
U:
	m.StepsLeft = b - 1
	Fn5447(m, c, bF)
	a = m.M
	b = m.StepsLeft
	fm = m.ExcPending
	if fm != 0 {
		goto a
	}
	fn = *(*int32)(unsafe.Add(a, uint32(c)))
	bG = bF
	df = fn
V:
	fo = 44
	*(*uint8)(unsafe.Add(a, uint32(df+bG+15))) = uint8(fo)
	fp = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(fp)+12)) = bG
S:
	m.StepsLeft = b - 1
	Fn5866(m, c, j, 10)
	a = m.M
	b = m.StepsLeft
	fq = m.ExcPending
	if fq != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5867(m, c, j, n)
	a = m.M
	b = m.StepsLeft
	fr = m.ExcPending
	if fr != 0 {
		goto a
	}
	dI = y
W:
	m.StepsLeft = b - 1
	gy = Fn5864(m, c, dI, j, n)
	a = m.M
	b = m.StepsLeft
	gz = m.ExcPending
	if gz != 0 {
		goto a
	}
	if C != 0 {
		goto r
	}
	if gy != -1 {
		goto r
	}
	if x != 0 {
		goto s
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if dJ&64 != 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = dJ & -97
s:
	if e == 0 {
		goto k
	}
	gA = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if gA&64 != 0 {
		goto k
	}
	gB = *(*int32)(unsafe.Add(a, uint32(e)))
	dK = gB + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dK
	if dK != 0 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn5253(m, e)
	a = m.M
	b = m.StepsLeft
	gC = m.ExcPending
	if gC != 0 {
		goto a
	}
k:
	m.StepsLeft = b - 1
	Fn5095(m, d)
	a = m.M
	b = m.StepsLeft
	gD = m.ExcPending
	if gD != 0 {
		goto a
	}
	O = d
	goto d
H:
	c5 = 0
	G = c5
	c6 = u
	ak = v
	al = c5
	am = 1
	goto o
F:
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	d1 = *(*int32)(unsafe.Add(a, uint32(k)+24))
	if d1 != 0 {
		goto e
	}
	cx = *(*int32)(unsafe.Add(a, uint32(k)+20))
	d2 = *(*int32)(unsafe.Add(a, uint32(cx)+100))
	if d2 != 0 {
		goto e
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(cx)+56))
	if d3 != 86 {
		goto e
	}
	aT = *(*int32)(unsafe.Add(a, uint32(k)+16))
	d4 = *(*int32)(unsafe.Add(a, uint32(aT)+276))
	if d4 != 0 {
		goto e
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if 1073741823 < uint32(d5) {
		goto e
	}
	aU = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if aU&32 == 0 {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = 6
	aV = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aV != 0 {
		goto Y
	}
	aX = 4
Z:
	m.StepsLeft = b - 1
	Fn5447(m, l0, aX)
	a = m.M
	b = m.StepsLeft
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	cz = *(*int32)(unsafe.Add(a, uint32(l0)))
	d8 = *(*int32)(unsafe.Add(a, uint32(cz)+12))
	cA = d8
	cB = cz
	cC = aX
aa:
	*(*int32)(unsafe.Add(a, uint32(cB+cA)+16)) = 1819047278
	d9 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(d9)+12)) = cC
	O = f
	goto d
G:
	cn = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if cn == 0 {
		co = 0
		ai = i
		bm = co
		bn = co
		goto n
	}
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if dU&4 == 0 {
		goto ab
	}
	cp = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if cp != cn {
		goto ac
	}
	ai = i
	bm = 0
	bn = 0
	goto n
ab:
	dX = *(*int32)(unsafe.Add(a, uint32(i)+20))
	ct = *(*int32)(unsafe.Add(a, uint32(i)+16))
	ac = 0
	ad = dX * 24
	ae = ct + 20
	aR = ct
	af = ac
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cu = 0
	aS = base.B2i32(ad != cu)
	if ad == cu {
		t = i
		u = aS
		v = ac
		goto c
	}
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(aR)+8)))
	if dY == 0 {
		cv = af
		goto ae
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(ae)))
	if dZ != 0 {
		t = i
		u = aS
		v = ac
		goto c
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(ae+-4)))
	if d0 != af {
		t = i
		u = aS
		v = ac
		goto c
	}
	cv = af + 1
ae:
	cw = 24
	ad = ad + -24
	ae = ae + cw
	aR = aR + cw
	af = cv
	goto ad
ac:
	dV = *(*int32)(unsafe.Add(a, uint32(i)+16))
	Z = 0
	aa = cp << 4
	aP = dV
	aQ = Z
	ab = Z
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cq = 0
	cr = base.B2i32(aa != cq)
	if aa == cq {
		t = i
		u = cr
		v = Z
		goto c
	}
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(aP)+8)))
	if dW == 0 {
		cs = ab
		goto ag
	}
	if aQ != ab {
		t = i
		u = cr
		v = Z
		goto c
	}
	cs = ab + 1
ag:
	aa = aa + -16
	aP = aP + 16
	aQ = aQ + 1
	ab = cs
	goto af
e:
	cV = 1
	m.StepsLeft = b - 1
	ah = Fn3173(m, l1, 4)
	a = m.M
	b = m.StepsLeft
	eW = m.ExcPending
	if eW != 0 {
		goto a
	}
	eX = *(*int32)(unsafe.Add(a, uint32(k)+16))
	eY = *(*int32)(unsafe.Add(a, uint32(eX)+276))
	if eY != 0 {
		cW = ah
		cX = cV
		z = ah
		aj = k
		goto I
	}
	t = ah
	u = cV
	v = ah
	goto c
X:
	if aU&64 != 0 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = aU | 32
ah:
	aY = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aY != 0 {
		goto ai
	}
	a0 = 1
aj:
	m.StepsLeft = b - 1
	Fn5447(m, l0, a0)
	a = m.M
	b = m.StepsLeft
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	ed = *(*int32)(unsafe.Add(a, uint32(l0)))
	a1 = a0
	cD = ed
ak:
	ee = 123
	*(*uint8)(unsafe.Add(a, uint32(cD+a1+15))) = uint8(ee)
	ef = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(ef)+12)) = a1
	eg = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = eg + 1
	a2 = l2 & 512
	a3 = 0
	F = a3
	a4 = a3
	a5 = a3
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eh = *(*int32)(unsafe.Add(a, uint32(aT)+20))
	if eh <= a4 {
		goto am
	}
	ei = *(*int32)(unsafe.Add(a, uint32(aT)+180))
	ag = *(*int32)(unsafe.Add(a, uint32(ei+a5)))
	if ag == 0 {
		P = F
		goto f
	}
	cE = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(cE)+16)))
	if ej != 0 {
		goto an
	}
	ek = *(*int32)(unsafe.Add(a, uint32(cE)+12))
	if ek != 0 {
		P = F
		goto f
	}
an:
	el = *(*int32)(unsafe.Add(a, uint32(ag)))
	cF = k + el
	em = int32(*(*uint8)(unsafe.Add(a, uint32(cF)+8)))
	if em == 0 {
		P = F
		goto f
	}
	if F&1 == 0 {
		goto ao
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if a6 != 0 {
		goto ap
	}
	a8 = 1
aq:
	m.StepsLeft = b - 1
	Fn5447(m, l0, a8)
	a = m.M
	b = m.StepsLeft
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	eq = *(*int32)(unsafe.Add(a, uint32(l0)))
	cG = eq
	a9 = a8
ar:
	er = 44
	*(*uint8)(unsafe.Add(a, uint32(cG+a9+15))) = uint8(er)
	es = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(es)+12)) = a9
ao:
	m.StepsLeft = b - 1
	Fn5866(m, l0, l2, 10)
	a = m.M
	b = m.StepsLeft
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5867(m, l0, l2, l3)
	a = m.M
	b = m.StepsLeft
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	cH = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	ev = *(*int32)(unsafe.Add(a, uint32(cH)+12))
	m.StepsLeft = b - 1
	ew = Fn5862(m, l0, cH+16, ev, l2&-33, l3)
	a = m.M
	b = m.StepsLeft
	ex = m.ExcPending
	if ex != 0 {
		goto a
	}
	if a2 == 0 {
		goto t
	}
	if ew != -1 {
		goto t
	}
	ba = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ba == 0 {
		goto u
	}
	ey = *(*int32)(unsafe.Add(a, uint32(ba)+12))
	*(*int32)(unsafe.Add(a, uint32(ba)+12)) = ey + -4
	bb = *(*int32)(unsafe.Add(a, uint32(l0)))
	if bb != 0 {
		goto as
	}
	bd = 2
at:
	m.StepsLeft = b - 1
	Fn5447(m, l0, bd)
	a = m.M
	b = m.StepsLeft
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(l0)))
	eB = *(*int32)(unsafe.Add(a, uint32(cJ)+12))
	cK = eB
	cL = cJ
	cM = bd
au:
	eC = 8738
	*(*uint16)(unsafe.Add(a, uint32(cL+cK)+16)) = uint16(eC)
	eD = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(eD)+12)) = cM
t:
	be = *(*int32)(unsafe.Add(a, uint32(l0)))
	if be == 0 {
		goto u
	}
	eE = *(*int32)(unsafe.Add(a, uint32(be)+12))
	bf = eE + 1
	eF = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(bf) < uint32(eF) {
		bl = bf
		cR = be
		goto av
	}
	bk = bf
aw:
	m.StepsLeft = b - 1
	Fn5447(m, l0, bk)
	a = m.M
	b = m.StepsLeft
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(l0)))
	bl = bk
	cR = eQ
av:
	eR = 58
	*(*uint8)(unsafe.Add(a, uint32(cR+bl+15))) = uint8(eR)
	eS = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(eS)+12)) = bl
	m.StepsLeft = b - 1
	Fn5866(m, l0, l2, 32)
	a = m.M
	b = m.StepsLeft
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
	cS = 1
	m.StepsLeft = b - 1
	eU = Fn5864(m, l0, cF, l2, l3)
	a = m.M
	b = m.StepsLeft
	eV = m.ExcPending
	if eV != 0 {
		goto a
	}
	if a2 != 0 {
		P = cS
		goto f
	}
	if eU != -1 {
		P = cS
		goto f
	}
	cT = -1
	cU = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if cU&64 != 0 {
		g = f
		h = cT
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = cU & -97
	g = f
	h = cT
	goto b
Y:
	cy = *(*int32)(unsafe.Add(a, uint32(aV)+12))
	aW = cy + 4
	d6 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(aW) < uint32(d6) {
		cA = cy
		cB = aV
		cC = aW
		goto aa
	}
	aX = aW
	goto Z
a:
	m.StepsLeft = b
	return 0
ai:
	ea = *(*int32)(unsafe.Add(a, uint32(aY)+12))
	aZ = ea + 1
	eb = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(aZ) < uint32(eb) {
		a1 = aZ
		cD = aY
		goto ak
	}
	a0 = aZ
	goto aj
f:
	F = P
	a4 = a4 + 1
	a5 = a5 + 4
	goto al
u:
	bk = 1
	goto aw
am:
	cN = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if cN&64 != 0 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = cN & -97
ax:
	cO = *(*int32)(unsafe.Add(a, uint32(l3)))
	eG = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if cO <= eG {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = 1
	if a2 == 0 {
		g = f
		h = -1
		goto b
	}
ay:
	*(*int32)(unsafe.Add(a, uint32(l3))) = cO + -1
	cP = 1
	if F&cP == 0 {
		goto az
	}
	m.StepsLeft = b - 1
	Fn5866(m, l0, l2, 10)
	a = m.M
	b = m.StepsLeft
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5867(m, l0, l2, l3)
	a = m.M
	b = m.StepsLeft
	eI = m.ExcPending
	if eI != 0 {
		goto a
	}
az:
	bg = *(*int32)(unsafe.Add(a, uint32(l0)))
	if bg == 0 {
		bi = cP
		goto aA
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(bg)+12))
	bh = eJ + 1
	eK = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(bh) < uint32(eK) {
		bj = bh
		cQ = bg
		goto aB
	}
	bi = bh
aA:
	m.StepsLeft = b - 1
	Fn5447(m, l0, bi)
	a = m.M
	b = m.StepsLeft
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
	eM = *(*int32)(unsafe.Add(a, uint32(l0)))
	bj = bi
	cQ = eM
aB:
	eN = 125
	*(*uint8)(unsafe.Add(a, uint32(cQ+bj+15))) = uint8(eN)
	eO = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(eO)+12)) = bj
	g = f
	h = 0
	goto b
ap:
	en = *(*int32)(unsafe.Add(a, uint32(a6)+12))
	a7 = en + 1
	eo = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(a7) < uint32(eo) {
		cG = a6
		a9 = a7
		goto ar
	}
	a8 = a7
	goto aq
as:
	cI = *(*int32)(unsafe.Add(a, uint32(bb)+12))
	bc = cI + 2
	ez = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(bc) < uint32(ez) {
		cK = cI
		cL = bb
		cM = bc
		goto au
	}
	bd = bc
	goto at
J:
	if bo&64 != 0 {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = bo | 32
aC:
	G = cW
	c6 = cX
	ak = z
	al = aj
	am = 0
	goto o
K:
	cY = *(*int32)(unsafe.Add(a, uint32(bp)+12))
	bq = cY + 4
	eZ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(bq) < uint32(eZ) {
		c0 = cY
		c1 = bp
		c2 = bq
		goto M
	}
	br = bq
	goto L
N:
	bv = *(*int32)(unsafe.Add(a, uint32(l0)))
	if bv != 0 {
		goto aD
	}
	c9 = 1
	an = 123
	Q = c9
	ao = c9
	goto i
O:
	c7 = 0
	c8 = 91
	e5 = *(*int32)(unsafe.Add(a, uint32(bt)+12))
	bu = e5 + 1
	e6 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(e6) <= uint32(bu) {
		an = c8
		Q = bu
		ao = c7
		goto i
	}
	by = c8
	ap = bu
	bz = bt
	R = c7
	goto p
aD:
	bw = 1
	da = 123
	e7 = *(*int32)(unsafe.Add(a, uint32(bv)+12))
	bx = e7 + bw
	e8 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(bx) < uint32(e8) {
		by = da
		ap = bx
		bz = bv
		R = bw
		goto p
	}
	an = da
	Q = bx
	ao = bw
	goto i
j:
	if cd != 0 {
		goto v
	}
	dL = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	if dL&64 != 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(aM)+4)) = dL & -97
v:
	dM = *(*int32)(unsafe.Add(a, uint32(E)))
	gF = *(*int32)(unsafe.Add(a, uint32(E)+4))
	if dM <= gF {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = 1
	if W&512 != 0 {
		goto w
	}
	dN = -1
	if l == 0 {
		g = r
		h = dN
		goto b
	}
	gG = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	if gG&64 != 0 {
		g = r
		h = dN
		goto b
	}
	cf = -1
	gH = *(*int32)(unsafe.Add(a, uint32(l)))
	dO = gH + cf
	*(*int32)(unsafe.Add(a, uint32(l))) = dO
	if dO == 0 {
		ck = r
		cl = l
		cm = cf
		goto h
	}
	g = r
	h = cf
	goto b
Q:
	dc = s + 24
	dd = *(*int32)(unsafe.Add(a, uint32(s)+20))
	de = *(*int32)(unsafe.Add(a, uint32(s)+16))
	fh = int32(*(*uint8)(unsafe.Add(a, uint32(s)+8)))
	if fh != 12 {
		T = de
		y = s
		o = dd
		K = dc
		L = S
		goto q
	}
	fi = *(*int32)(unsafe.Add(a, uint32(s)))
	T = de
	y = fi
	o = dd
	K = dc
	L = S
	goto q
g:
	c = au
	A = av
	j = aw
	n = ax
	d = ay
	H = az
	e = aA
	w = aB
	s = aE
	p = aC
	db = aD
	bC = bC + -1
	x = aF
	B = aG
	C = aH
	I = aI
	J = aJ
	D = aK
	S = aL
	goto P
R:
	if o == 0 {
		goto aE
	}
	fs = int32(*(*uint8)(unsafe.Add(a, uint32(o)+16)))
	if fs != 0 {
		goto x
	}
	ft = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if ft == 0 {
		goto x
	}
	fu = int32(*(*uint8)(unsafe.Add(a, uint32(A)+8)))
	if fu == 8 {
		au = c
		av = A
		aw = j
		ax = n
		ay = d
		az = H
		aA = e
		aB = w
		aC = p
		aD = o
		aE = K
		aF = x
		aG = B
		aH = C
		aI = I
		aJ = J
		aK = D
		aL = L
		goto g
	}
x:
	fv = int32(*(*uint8)(unsafe.Add(a, uint32(y)+8)))
	if fv != 13 {
		U = y
		goto y
	}
	aq = *(*int32)(unsafe.Add(a, uint32(y)))
	fw = int32(*(*uint8)(unsafe.Add(a, uint32(aq)+5)))
	if fw&2 == 0 {
		goto aF
	}
	fx = *(*int32)(unsafe.Add(a, uint32(aq)+36))
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	if fy == 0 {
		au = c
		av = A
		aw = j
		ax = n
		ay = d
		az = H
		aA = e
		aB = w
		aC = p
		aD = o
		aE = K
		aF = x
		aG = B
		aH = C
		aI = I
		aJ = J
		aK = D
		aL = L
		goto g
	}
aF:
	fz = *(*int32)(unsafe.Add(a, uint32(aq)+20))
	fA = *(*int32)(unsafe.Add(a, uint32(A)))
	fB = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	m.StepsLeft = b - 1
	fC = Fn3563(m, fz, fA, fB, 1, d)
	a = m.M
	b = m.StepsLeft
	fD = m.ExcPending
	if fD != 0 {
		goto a
	}
	fE = *(*int32)(unsafe.Add(a, _consts[153]))
	if fE == 0 {
		U = fC
		goto y
	}
	if x != 0 {
		goto z
	}
	dg = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if dg&64 != 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = dg & -97
z:
	if e == 0 {
		O = d
		goto d
	}
	fF = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if fF&64 != 0 {
		O = d
		goto d
	}
	fG = *(*int32)(unsafe.Add(a, uint32(e)))
	dh = fG + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dh
	if dh != 0 {
		O = d
		goto d
	}
	m.StepsLeft = b - 1
	Fn5253(m, e)
	a = m.M
	b = m.StepsLeft
	fH = m.ExcPending
	if fH != 0 {
		goto a
	}
	O = d
	goto d
T:
	fk = *(*int32)(unsafe.Add(a, uint32(bD)+12))
	bE = fk + 1
	fl = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if uint32(bE) < uint32(fl) {
		bG = bE
		df = bD
		goto V
	}
	bF = bE
	goto U
A:
	gv = 58
	*(*uint8)(unsafe.Add(a, uint32(dG+cb+15))) = uint8(gv)
	gw = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(gw)+12)) = cb
	m.StepsLeft = b - 1
	Fn5866(m, c, j, 32)
	a = m.M
	b = m.StepsLeft
	gx = m.ExcPending
	if gx != 0 {
		goto a
	}
	dI = dH
	goto W
B:
	m.StepsLeft = b - 1
	Fn5447(m, c, ca)
	a = m.M
	b = m.StepsLeft
	gt = m.ExcPending
	if gt != 0 {
		goto a
	}
	gu = *(*int32)(unsafe.Add(a, uint32(c)))
	cb = ca
	dG = gu
	dH = dF
	goto A
C:
	ca = 1
	dF = dE
	goto B
l:
	b8 = *(*int32)(unsafe.Add(a, uint32(c)))
	if b8 == 0 {
		dE = V
		goto C
	}
	gr = *(*int32)(unsafe.Add(a, uint32(b8)+12))
	b9 = gr + 1
	gs = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if uint32(b9) < uint32(gs) {
		cb = b9
		dG = b8
		dH = V
		goto A
	}
	ca = b9
	dF = V
	goto B
D:
	gq = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(gq)+12)) = dC
	V = dD
	goto l
aE:
	if w&1 == 0 {
		goto aG
	}
	bP = *(*int32)(unsafe.Add(a, uint32(c)))
	if bP != 0 {
		goto aH
	}
	bR = 1
aI:
	m.StepsLeft = b - 1
	Fn5447(m, c, bR)
	a = m.M
	b = m.StepsLeft
	f0 = m.ExcPending
	if f0 != 0 {
		goto a
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(c)))
	do = f1
	bS = bR
aJ:
	f2 = 44
	*(*uint8)(unsafe.Add(a, uint32(do+bS+15))) = uint8(f2)
	f3 = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(f3)+12)) = bS
aG:
	m.StepsLeft = b - 1
	Fn5866(m, c, j, 10)
	a = m.M
	b = m.StepsLeft
	f4 = m.ExcPending
	if f4 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5867(m, c, j, n)
	a = m.M
	b = m.StepsLeft
	f5 = m.ExcPending
	if f5 != 0 {
		goto a
	}
	bT = *(*int32)(unsafe.Add(a, uint32(c)))
	if bT != 0 {
		goto aK
	}
	bV = 1
aL:
	m.StepsLeft = b - 1
	Fn5447(m, c, bV)
	a = m.M
	b = m.StepsLeft
	f8 = m.ExcPending
	if f8 != 0 {
		goto a
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(c)))
	dp = f9
	bW = bV
aM:
	ga = 34
	*(*uint8)(unsafe.Add(a, uint32(dp+bW+15))) = uint8(ga)
	gb = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(gb)+12)) = bW
	if -1 < T {
		goto aN
	}
	dq = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+47)) = uint8(dq)
	ar = dq - T
	bX = J
aO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dr = 10
	ds = base.I32_div_u_s(ar, dr)
	gc = ar - ds*dr | 48
	*(*uint8)(unsafe.Add(a, uint32(bX))) = uint8(gc)
	bY = bX + -1
	if 9 < uint32(ar) {
		ar = ds
		bX = bY
		goto aO
	}
	gd = 45
	*(*uint8)(unsafe.Add(a, uint32(bY))) = uint8(gd)
	b0 = bY
aP:
	at = D - b0
	b1 = *(*int32)(unsafe.Add(a, uint32(c)))
	if b1 == 0 {
		b3 = at
		goto aQ
	}
	dw = *(*int32)(unsafe.Add(a, uint32(b1)+12))
	b2 = dw + at
	gg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if uint32(b2) < uint32(gg) {
		dy = b2
		dz = b1
		dA = dw
		goto aR
	}
	b3 = b2
aQ:
	m.StepsLeft = b - 1
	Fn5447(m, c, b3)
	a = m.M
	b = m.StepsLeft
	gh = m.ExcPending
	if gh != 0 {
		goto a
	}
	dx = *(*int32)(unsafe.Add(a, uint32(c)))
	gi = *(*int32)(unsafe.Add(a, uint32(dx)+12))
	dy = b3
	dz = dx
	dA = gi
aR:
	if at == 0 {
		goto aS
	}
	base.MemoryCopy(m, dz+dA+16, b0, at)
aS:
	gj = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(gj)+12)) = dy
	b4 = *(*int32)(unsafe.Add(a, uint32(c)))
	if b4 != 0 {
		goto aT
	}
	b6 = 1
aU:
	m.StepsLeft = b - 1
	Fn5447(m, c, b6)
	a = m.M
	b = m.StepsLeft
	gm = m.ExcPending
	if gm != 0 {
		goto a
	}
	gn = *(*int32)(unsafe.Add(a, uint32(c)))
	b7 = b6
	dB = gn
aV:
	gp = 34
	*(*uint8)(unsafe.Add(a, uint32(dB+b7+15))) = uint8(gp)
	dC = b7
	dD = y
	goto D
y:
	if w&1 == 0 {
		goto aW
	}
	bH = *(*int32)(unsafe.Add(a, uint32(c)))
	if bH != 0 {
		goto aX
	}
	bJ = 1
aY:
	m.StepsLeft = b - 1
	Fn5447(m, c, bJ)
	a = m.M
	b = m.StepsLeft
	fK = m.ExcPending
	if fK != 0 {
		goto a
	}
	fL = *(*int32)(unsafe.Add(a, uint32(c)))
	di = fL
	bK = bJ
aZ:
	fM = 44
	*(*uint8)(unsafe.Add(a, uint32(di+bK+15))) = uint8(fM)
	fN = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(fN)+12)) = bK
aW:
	m.StepsLeft = b - 1
	Fn5866(m, c, j, 10)
	a = m.M
	b = m.StepsLeft
	fO = m.ExcPending
	if fO != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5867(m, c, j, n)
	a = m.M
	b = m.StepsLeft
	fP = m.ExcPending
	if fP != 0 {
		goto a
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(o)+12))
	m.StepsLeft = b - 1
	fR = Fn5862(m, c, o+16, fQ, I, n)
	a = m.M
	b = m.StepsLeft
	fS = m.ExcPending
	if fS != 0 {
		goto a
	}
	if C == 0 {
		V = U
		goto l
	}
	if fR != -1 {
		V = U
		goto l
	}
	bL = *(*int32)(unsafe.Add(a, uint32(c)))
	if bL == 0 {
		dE = U
		goto C
	}
	fT = *(*int32)(unsafe.Add(a, uint32(bL)+12))
	*(*int32)(unsafe.Add(a, uint32(bL)+12)) = fT + -4
	bM = *(*int32)(unsafe.Add(a, uint32(c)))
	if bM != 0 {
		goto a0
	}
	bO = 2
a1:
	m.StepsLeft = b - 1
	Fn5447(m, c, bO)
	a = m.M
	b = m.StepsLeft
	fV = m.ExcPending
	if fV != 0 {
		goto a
	}
	dk = *(*int32)(unsafe.Add(a, uint32(c)))
	fW = *(*int32)(unsafe.Add(a, uint32(dk)+12))
	dl = fW
	dm = bO
	dn = dk
a2:
	fX = 8738
	*(*uint16)(unsafe.Add(a, uint32(dn+dl)+16)) = uint16(fX)
	dC = dm
	dD = U
	goto D
aX:
	fI = *(*int32)(unsafe.Add(a, uint32(bH)+12))
	bI = fI + 1
	fJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if uint32(bI) < uint32(fJ) {
		di = bH
		bK = bI
		goto aZ
	}
	bJ = bI
	goto aY
a0:
	dj = *(*int32)(unsafe.Add(a, uint32(bM)+12))
	bN = dj + 2
	fU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if uint32(bN) < uint32(fU) {
		dl = dj
		dm = bN
		dn = bM
		goto a2
	}
	bO = bN
	goto a1
aH:
	fY = *(*int32)(unsafe.Add(a, uint32(bP)+12))
	bQ = fY + 1
	fZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if uint32(bQ) < uint32(fZ) {
		do = bP
		bS = bQ
		goto aJ
	}
	bR = bQ
	goto aI
aK:
	f6 = *(*int32)(unsafe.Add(a, uint32(bT)+12))
	bU = f6 + 1
	f7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if uint32(bU) < uint32(f7) {
		dp = bT
		bW = bU
		goto aM
	}
	bV = bU
	goto aL
aN:
	ge = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+47)) = uint8(ge)
	as = T
	dt = D
a3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bZ = dt + -1
	du = 10
	dv = base.I32_div_u_s(as, du)
	gf = as - dv*du | 48
	*(*uint8)(unsafe.Add(a, uint32(bZ))) = uint8(gf)
	if 9 < uint32(as) {
		as = dv
		dt = bZ
		goto a3
	}
	b0 = bZ
	goto aP
aT:
	gk = *(*int32)(unsafe.Add(a, uint32(b4)+12))
	b5 = gk + 1
	gl = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if uint32(b5) < uint32(gl) {
		b7 = b5
		dB = b4
		goto aV
	}
	b6 = b5
	goto aU
r:
	m.StepsLeft = b - 1
	Fn5095(m, d)
	a = m.M
	b = m.StepsLeft
	gE = m.ExcPending
	if gE != 0 {
		goto a
	}
	au = c
	av = A
	aw = j
	ax = n
	ay = d
	az = H
	aA = e
	aB = 1
	aC = p
	aD = o
	aE = K
	aF = x
	aG = B
	aH = C
	aI = I
	aJ = J
	aK = D
	aL = L
	goto g
w:
	*(*int32)(unsafe.Add(a, uint32(E))) = dM + -1
	if cc&1 == 0 {
		goto a4
	}
	m.StepsLeft = b - 1
	Fn5866(m, q, W, 10)
	a = m.M
	b = m.StepsLeft
	gI = m.ExcPending
	if gI != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5867(m, q, W, E)
	a = m.M
	b = m.StepsLeft
	gJ = m.ExcPending
	if gJ != 0 {
		goto a
	}
a4:
	N = *(*int32)(unsafe.Add(a, uint32(q)))
	if ce != 0 {
		goto a5
	}
	if N != 0 {
		goto a6
	}
	aN = 93
	X = 1
m:
	m.StepsLeft = b - 1
	Fn5447(m, q, X)
	a = m.M
	b = m.StepsLeft
	gO = m.ExcPending
	if gO != 0 {
		goto a
	}
	gP = *(*int32)(unsafe.Add(a, uint32(q)))
	ci = aN
	cj = gP
	aO = X
E:
	*(*uint8)(unsafe.Add(a, uint32(cj+aO+15))) = uint8(ci)
	gQ = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(gQ)+12)) = aO
	Y = 0
	if l == Y {
		g = r
		h = Y
		goto b
	}
	gR = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	if gR&64 != 0 {
		g = r
		h = Y
		goto b
	}
	gS = *(*int32)(unsafe.Add(a, uint32(l)))
	dR = gS + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dR
	if dR != 0 {
		g = r
		h = Y
		goto b
	}
	ck = r
	cl = l
	cm = Y
	goto h
a5:
	if N != 0 {
		goto a7
	}
	aN = 125
	X = 1
	goto m
a6:
	dP = 93
	gK = *(*int32)(unsafe.Add(a, uint32(N)+12))
	cg = gK + 1
	gL = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if uint32(gL) <= uint32(cg) {
		aN = dP
		X = cg
		goto m
	}
	ci = dP
	cj = N
	aO = cg
	goto E
a7:
	dQ = 125
	gM = *(*int32)(unsafe.Add(a, uint32(N)+12))
	ch = gM + 1
	gN = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if uint32(ch) < uint32(gN) {
		ci = dQ
		cj = N
		aO = ch
		goto E
	}
	aN = dQ
	X = ch
	goto m
}
func Fn6160(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var dj, b, dk, dl, dm, e, bd, dn, do, be, dp, dq, bf, O, bg, P int32
	var dr, Q, ds, bh, dt, R, bi, bj, bk, du, dv, dw, bl, S, bm, T int32
	var dx, U, dy, bn, dz, V, bo, bp, bq, dA, dB, br, dC, dD, bs, dE int32
	var bt, W, bu, X, dF, Y, dG, bv, dH, Z, bw, bx, aa, dI, dJ, k int32
	var by, dK, d, dL, bz, ab, dM, ac, dN, bA, dO, bB, bC, bD, bE, ad int32
	var dP, ae, dQ, bF, dR, bG, bH, bI, bJ, dS, dT, bK, af, dU, ag, dV int32
	var bL, dW, bM, bN, bO, bP, ah, dX, ai, dY, bQ, dZ, bR, bS, bT, bU int32
	var d0, d1, d2, z, d3, bV, d4, bW, d5, aj, bX, ak, d6, al, d7, bY int32
	var d8, bZ, b0, b1, d9, ea, b2, eb, ec, A, am, ed, ee, h, ef, eg int32
	var eh, an, ao, b3, ap, ei, aq, ej, b4, ek, ar, b5, b6, b7, el, em int32
	var en, b8, as, b9, at, eo, au, ep, ca, eq, cb, cc, cd, er, es, av int32
	var aw, et, eu, ce, cf, ev, ax, ew, ay, cg, az, ex, aA, ey, ch, ez int32
	var ci, cj, ck, eA, cl, cm, cn, eB, eC, co, cp, cq, eD, eE, B, eF int32
	var aB, cr, aC, eG, aD, eH, cs, eI, eJ, C, D, E, ct, cu, eK, eL int32
	var F, aE, eM, eN, cv, eO, cw, cx, cy, eP, eQ, cz, q, eR, eS, cA int32
	var eT, cB, eU, eV, G, aF, l, eW, aG, eX, eY, eZ, e0, aH, e1, aI int32
	var r, aJ, cC, aK, e2, aL, e3, cD, e4, cE, cF, cG, cH, e5, e6, s int32
	var e7, e8, cI, e9, cJ, fa, fb, H, aM, n, fc, aN, fd, fe, aO, cK int32
	var aP, ff, aQ, fg, cL, fh, aR, cM, cN, aS, fi, fj, cO, fk, I, fl int32
	var t, fm, cP, fn, fo, u, aT, f, fp, J, fq, cQ, cR, cS, cT, aU int32
	var cU, aV, v, aW, aX, aY, fr, fs, cV, cW, cX, K, L, ft, fu, fv int32
	var cY, o, fw, cZ, c0, c1, aZ, a0, a1, fx, fy, c2, c3, c4, a2, a3 int32
	var fz, a4, fA, a5, fB, fC, a6, c5, fD, fE, fF, j, fG, a7, w, a8 int32
	var c6, a9, fH, ba, fI, c7, fJ, c8, c9, da, db, fK, fL, x, fM, fN int32
	var dc, fO, fP, fQ, dd, fR, fS, bb, fT, fU, fV, g, i, fW, fX, y int32
	var fY, fZ, p, f0, de, df, dg, dh, f1, f2, bc, f3, N, f4, di int32
	var f5, f6, f7, f8, f9, ga, gb, gc int64
	_, _, _, _, _, _, _ = du, dA, dI, dS, d0, el, fi
	dj = m.G0
	b = dj - 336
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = 0
	dk = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if dk == 0 {
		goto u
	}
	m.StepsLeft = c - 1
	Fn3419(m)
	a = m.M
	c = m.StepsLeft
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
d:
	m.G0 = b + 336
	m.StepsLeft = c
	return
u:
	dm = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e = *(*int32)(unsafe.Add(a, uint32(dm+-16)))
	if e != 0 {
		goto v
	}
	bd = *(*int32)(unsafe.Add(a, _consts[153]))
	if bd == 0 {
		goto w
	}
	dn = *(*int32)(unsafe.Add(a, uint32(bd)+16))
	do = *(*int32)(unsafe.Add(a, _consts[154]))
	if dn == do {
		goto d
	}
w:
	be = 0
	m.StepsLeft = c - 1
	Fn5351(m, be, 8408976, be)
	a = m.M
	c = m.StepsLeft
	dp = m.ExcPending
	if dp == 0 {
		goto d
	}
a:
	m.StepsLeft = c
	return
v:
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = 8581403
	m.StepsLeft = c - 1
	Fn5450(m, b+320, 8569879, b+304)
	a = m.M
	c = m.StepsLeft
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(e)+76)))
	if bf != 1 {
		bl = bf
		goto x
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+320))
	if O != 0 {
		goto y
	}
	Q = 12
z:
	m.StepsLeft = c - 1
	Fn5447(m, b+320, Q)
	a = m.M
	c = m.StepsLeft
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	bh = *(*int32)(unsafe.Add(a, uint32(b)+320))
	dt = *(*int32)(unsafe.Add(a, uint32(bh)+12))
	R = bh
	bi = Q
	bj = dt
A:
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = bi
	bk = R + bj
	du = 0
	dv = *(*int32)(unsafe.Add(a, _consts[155]))
	*(*int32)(unsafe.Add(a, uint32(bk)+24)) = dv
	f5 = *(*int64)(unsafe.Add(a, _consts[156]))
	*(*int64)(unsafe.Add(a, uint32(bk)+16)) = f5
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(e)+76)))
	bl = dw
x:
	if bl&255 != 2 {
		goto B
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)+320))
	if S != 0 {
		goto C
	}
	U = 11
D:
	m.StepsLeft = c - 1
	Fn5447(m, b+320, U)
	a = m.M
	c = m.StepsLeft
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	bn = *(*int32)(unsafe.Add(a, uint32(b)+320))
	dz = *(*int32)(unsafe.Add(a, uint32(bn)+12))
	V = bn
	bo = U
	bp = dz
E:
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = bo
	bq = V + bp
	dA = 0
	dB = *(*int32)(unsafe.Add(a, _consts[157]))
	*(*int32)(unsafe.Add(a, uint32(bq)+23)) = dB
	f6 = *(*int64)(unsafe.Add(a, _consts[158]))
	*(*int64)(unsafe.Add(a, uint32(bq)+16)) = f6
B:
	br = *(*int32)(unsafe.Add(a, uint32(e)+48))
	dC = *(*int32)(unsafe.Add(a, uint32(e)+84))
	dD = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = dD
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = dC
	if br != 0 {
		goto F
	}
	bs = 8534718
G:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = bs
	m.StepsLeft = c - 1
	Fn5450(m, b+320, 8572382, b+288)
	a = m.M
	c = m.StepsLeft
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	bt = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if bt == 0 {
		goto i
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)+320))
	if W != 0 {
		goto H
	}
	Y = 20
I:
	m.StepsLeft = c - 1
	Fn5447(m, b+320, Y)
	a = m.M
	c = m.StepsLeft
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	bv = *(*int32)(unsafe.Add(a, uint32(b)+320))
	dH = *(*int32)(unsafe.Add(a, uint32(bv)+12))
	Z = bv
	bw = Y
	bx = dH
J:
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = bw
	aa = Z + bx
	dI = 0
	dJ = *(*int32)(unsafe.Add(a, _consts[159]))
	*(*int32)(unsafe.Add(a, uint32(aa)+32)) = dJ
	f7 = *(*int64)(unsafe.Add(a, _consts[160]))
	*(*int64)(unsafe.Add(a, uint32(aa)+24)) = f7
	f8 = *(*int64)(unsafe.Add(a, _consts[161]))
	*(*int64)(unsafe.Add(a, uint32(aa)+16)) = f8
	k = bt
K:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	by = *(*int32)(unsafe.Add(a, uint32(k)))
	if by == 0 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = by
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = 8581403
	m.StepsLeft = c - 1
	Fn5450(m, b+320, 8563857, b+272)
	a = m.M
	c = m.StepsLeft
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+320))
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(k+12))))
	switch dL + -1 {
	case 0:
		goto M
	case 1:
		goto N
	case 2:
		goto O
	default:
	}
	if d != 0 {
		goto P
	}
	ai = 5
Q:
	m.StepsLeft = c - 1
	Fn5447(m, b+320, ai)
	a = m.M
	c = m.StepsLeft
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+320))
	dZ = *(*int32)(unsafe.Add(a, uint32(bQ)+12))
	bR = bQ
	bS = ai
	bT = dZ
R:
	bU = bR + bT
	d0 = 0
	d1 = int32(*(*uint8)(unsafe.Add(a, _consts[162])))
	*(*uint8)(unsafe.Add(a, uint32(bU)+20)) = uint8(d1)
	d2 = *(*int32)(unsafe.Add(a, _consts[163]))
	*(*int32)(unsafe.Add(a, uint32(bU)+16)) = d2
	z = bS
e:
	d3 = *(*int32)(unsafe.Add(a, uint32(b)+320))
	*(*int32)(unsafe.Add(a, uint32(d3)+12)) = z
	bV = *(*int32)(unsafe.Add(a, uint32(k+4)))
	if bV == 0 {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = bV
	m.StepsLeft = c - 1
	Fn5450(m, b+320, 8435314, b+256)
	a = m.M
	c = m.StepsLeft
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
S:
	bW = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if bW == 0 {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = bW
	m.StepsLeft = c - 1
	Fn5450(m, b+320, 8435314, b+240)
	a = m.M
	c = m.StepsLeft
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
T:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+320))
	if aj != 0 {
		goto U
	}
	al = 4
V:
	m.StepsLeft = c - 1
	Fn5447(m, b+320, al)
	a = m.M
	c = m.StepsLeft
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	bY = *(*int32)(unsafe.Add(a, uint32(b)+320))
	d8 = *(*int32)(unsafe.Add(a, uint32(bY)+12))
	bZ = bY
	b0 = al
	b1 = d8
W:
	*(*int32)(unsafe.Add(a, uint32(bZ+b1)+16)) = 173875241
	d9 = *(*int32)(unsafe.Add(a, uint32(b)+320))
	*(*int32)(unsafe.Add(a, uint32(d9)+12)) = b0
	k = k + 16
	goto K
y:
	bg = *(*int32)(unsafe.Add(a, uint32(O)+12))
	P = bg + 12
	dr = *(*int32)(unsafe.Add(a, uint32(b)+324))
	if uint32(P) < uint32(dr) {
		R = O
		bi = P
		bj = bg
		goto A
	}
	Q = P
	goto z
C:
	bm = *(*int32)(unsafe.Add(a, uint32(S)+12))
	T = bm + 11
	dx = *(*int32)(unsafe.Add(a, uint32(b)+324))
	if uint32(T) < uint32(dx) {
		V = S
		bo = T
		bp = bm
		goto E
	}
	U = T
	goto D
F:
	bs = br
	goto G
i:
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = 0
	b2 = *(*int32)(unsafe.Add(a, _consts[164]))
	eb = *(*int32)(unsafe.Add(a, uint32(b2)+20))
	ec = *(*int32)(unsafe.Add(a, uint32(b2)+16))
	A = ec
	am = eb * 24
X:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if am == 0 {
		goto Y
	}
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(A+8))))
	if ed == 0 {
		goto j
	}
	ee = *(*int32)(unsafe.Add(a, uint32(e)+84))
	h = *(*int32)(unsafe.Add(a, uint32(A)))
	ef = *(*int32)(unsafe.Add(a, uint32(h)+32))
	if ee != ef {
		goto j
	}
	eg = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = 8581403
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = eg + 16
	m.StepsLeft = c - 1
	Fn5450(m, b+328, 8550160, b+208)
	a = m.M
	c = m.StepsLeft
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(h)+36)))
	if an != 7 {
		goto Z
	}
	ao = *(*int32)(unsafe.Add(a, uint32(b)+328))
	if ao != 0 {
		goto aa
	}
	aq = 3
ab:
	m.StepsLeft = c - 1
	Fn5447(m, b+328, aq)
	a = m.M
	c = m.StepsLeft
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+328))
	ek = *(*int32)(unsafe.Add(a, uint32(b4)+12))
	ar = aq
	b5 = b4
	b6 = ek
ac:
	b7 = b5 + b6
	el = 0
	em = int32(*(*uint8)(unsafe.Add(a, _consts[165])))
	*(*uint8)(unsafe.Add(a, uint32(b7)+18)) = uint8(em)
	en = int32(*(*uint16)(unsafe.Add(a, _consts[166])))
	*(*uint16)(unsafe.Add(a, uint32(b7)+16)) = uint16(en)
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+328))
	*(*int32)(unsafe.Add(a, uint32(b8)+12)) = ar
	ay = ar
	cg = b8
ad:
	az = ay + 4
	ex = *(*int32)(unsafe.Add(a, uint32(b)+332))
	if uint32(az) < uint32(ex) {
		ci = ay
		cj = cg
		ck = az
		goto ae
	}
	aA = az
af:
	m.StepsLeft = c - 1
	Fn5447(m, b+328, aA)
	a = m.M
	c = m.StepsLeft
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
	ch = *(*int32)(unsafe.Add(a, uint32(b)+328))
	ez = *(*int32)(unsafe.Add(a, uint32(ch)+12))
	ci = ez
	cj = ch
	ck = aA
ae:
	*(*int32)(unsafe.Add(a, uint32(cj+ci)+16)) = 173875262
	eA = *(*int32)(unsafe.Add(a, uint32(b)+328))
	*(*int32)(unsafe.Add(a, uint32(eA)+12)) = ck
	cl = *(*int32)(unsafe.Add(a, uint32(h)+20))
	cm = 8581403
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cm
	if cl != 0 {
		goto ag
	}
	cn = cm
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cn
	m.StepsLeft = c - 1
	Fn5450(m, b+328, 8580684, b+160)
	a = m.M
	c = m.StepsLeft
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(h)+38)))
	if eC == 0 {
		goto ai
	}
	co = *(*int32)(unsafe.Add(a, uint32(h)+24))
	cp = 8581403
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cp
	if co != 0 {
		goto aj
	}
	cq = cp
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cq
	m.StepsLeft = c - 1
	Fn5450(m, b+328, 8580708, b+144)
	a = m.M
	c = m.StepsLeft
	eD = m.ExcPending
	if eD != 0 {
		goto a
	}
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 8581403
	m.StepsLeft = c - 1
	Fn5450(m, b+328, 8570576, b+128)
	a = m.M
	c = m.StepsLeft
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
j:
	A = A + 24
	am = am + -24
	goto X
H:
	bu = *(*int32)(unsafe.Add(a, uint32(W)+12))
	X = bu + 20
	dF = *(*int32)(unsafe.Add(a, uint32(b)+324))
	if uint32(X) < uint32(dF) {
		Z = W
		bw = X
		bx = bu
		goto J
	}
	Y = X
	goto I
L:
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = 8581403
	m.StepsLeft = c - 1
	Fn5450(m, b+320, 8571613, b+224)
	a = m.M
	c = m.StepsLeft
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	goto i
O:
	if d != 0 {
		goto al
	}
	ag = 8
am:
	m.StepsLeft = c - 1
	Fn5447(m, b+320, ag)
	a = m.M
	c = m.StepsLeft
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	bL = *(*int32)(unsafe.Add(a, uint32(b)+320))
	dW = *(*int32)(unsafe.Add(a, uint32(bL)+12))
	bM = bL
	bN = ag
	bO = dW
an:
	*(*int64)(unsafe.Add(a, uint32(bM+bO)+16)) = 7809644653626814543
	z = bN
	goto e
N:
	if d != 0 {
		goto ao
	}
	ae = 9
ap:
	m.StepsLeft = c - 1
	Fn5447(m, b+320, ae)
	a = m.M
	c = m.StepsLeft
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	bF = *(*int32)(unsafe.Add(a, uint32(b)+320))
	dR = *(*int32)(unsafe.Add(a, uint32(bF)+12))
	bG = bF
	bH = ae
	bI = dR
aq:
	bJ = bG + bI
	dS = 0
	dT = int32(*(*uint8)(unsafe.Add(a, _consts[167])))
	*(*uint8)(unsafe.Add(a, uint32(bJ)+24)) = uint8(dT)
	f9 = *(*int64)(unsafe.Add(a, _consts[168]))
	*(*int64)(unsafe.Add(a, uint32(bJ)+16)) = f9
	z = bH
	goto e
M:
	if d != 0 {
		goto ar
	}
	ac = 8
as:
	m.StepsLeft = c - 1
	Fn5447(m, b+320, ac)
	a = m.M
	c = m.StepsLeft
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	bA = *(*int32)(unsafe.Add(a, uint32(b)+320))
	dO = *(*int32)(unsafe.Add(a, uint32(bA)+12))
	bB = bA
	bC = ac
	bD = dO
at:
	*(*int64)(unsafe.Add(a, uint32(bB+bD)+16)) = 7234314173708068178
	z = bC
	goto e
ar:
	bz = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ab = bz + 8
	dM = *(*int32)(unsafe.Add(a, uint32(b)+324))
	if uint32(ab) < uint32(dM) {
		bB = d
		bC = ab
		bD = bz
		goto at
	}
	ac = ab
	goto as
ao:
	bE = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ad = bE + 9
	dP = *(*int32)(unsafe.Add(a, uint32(b)+324))
	if uint32(ad) < uint32(dP) {
		bG = d
		bH = ad
		bI = bE
		goto aq
	}
	ae = ad
	goto ap
al:
	bK = *(*int32)(unsafe.Add(a, uint32(d)+12))
	af = bK + 8
	dU = *(*int32)(unsafe.Add(a, uint32(b)+324))
	if uint32(af) < uint32(dU) {
		bM = d
		bN = af
		bO = bK
		goto an
	}
	ag = af
	goto am
P:
	bP = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ah = bP + 5
	dX = *(*int32)(unsafe.Add(a, uint32(b)+324))
	if uint32(ah) < uint32(dX) {
		bR = d
		bS = ah
		bT = bP
		goto R
	}
	ai = ah
	goto Q
U:
	bX = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	ak = bX + 4
	d6 = *(*int32)(unsafe.Add(a, uint32(b)+324))
	if uint32(ak) < uint32(d6) {
		bZ = aj
		b0 = ak
		b1 = bX
		goto W
	}
	al = ak
	goto V
Y:
	B = *(*int32)(unsafe.Add(a, uint32(b)+328))
	if B == 0 {
		goto c
	}
	eF = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if eF == 0 {
		q = B
		goto au
	}
	aB = *(*int32)(unsafe.Add(a, uint32(b)+320))
	if aB != 0 {
		goto av
	}
	aD = 11
aw:
	m.StepsLeft = c - 1
	Fn5447(m, b+320, aD)
	a = m.M
	c = m.StepsLeft
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
	cs = *(*int32)(unsafe.Add(a, uint32(b)+320))
	eI = *(*int32)(unsafe.Add(a, uint32(cs)+12))
	eJ = *(*int32)(unsafe.Add(a, uint32(b)+328))
	C = eJ
	D = cs
	E = aD
	ct = eI
ax:
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = E
	cu = D + ct
	eK = 0
	eL = *(*int32)(unsafe.Add(a, _consts[169]))
	*(*int32)(unsafe.Add(a, uint32(cu)+23)) = eL
	ga = *(*int64)(unsafe.Add(a, _consts[170]))
	*(*int64)(unsafe.Add(a, uint32(cu)+16)) = ga
	if C == eK {
		goto k
	}
	F = *(*int32)(unsafe.Add(a, uint32(C)+12))
	if F == 0 {
		goto k
	}
	aE = F + E
	eM = *(*int32)(unsafe.Add(a, uint32(b)+324))
	if uint32(aE) < uint32(eM) {
		cw = D
		cx = E
		goto ay
	}
	m.StepsLeft = c - 1
	Fn5447(m, b+320, aE)
	a = m.M
	c = m.StepsLeft
	eN = m.ExcPending
	if eN != 0 {
		goto a
	}
	cv = *(*int32)(unsafe.Add(a, uint32(b)+320))
	eO = *(*int32)(unsafe.Add(a, uint32(cv)+12))
	cw = cv
	cx = eO
ay:
	if F == 0 {
		goto az
	}
	cy = 16
	base.MemoryCopy(m, cw+cx+cy, C+cy, F)
az:
	eP = *(*int32)(unsafe.Add(a, uint32(b)+320))
	*(*int32)(unsafe.Add(a, uint32(eP)+12)) = aE
k:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 8581403
	m.StepsLeft = c - 1
	Fn5450(m, b+320, 8571613, b+112)
	a = m.M
	c = m.StepsLeft
	eQ = m.ExcPending
	if eQ != 0 {
		goto a
	}
	cz = *(*int32)(unsafe.Add(a, uint32(b)+328))
	if cz == 0 {
		goto c
	}
	q = cz
au:
	eR = int32(*(*uint8)(unsafe.Add(a, uint32(q)+4)))
	if eR&64 != 0 {
		goto c
	}
	eS = *(*int32)(unsafe.Add(a, uint32(q)))
	cA = eS + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cA
	if cA != 0 {
		goto c
	}
	m.StepsLeft = c - 1
	Fn5416(m, q)
	a = m.M
	c = m.StepsLeft
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
c:
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = 0
	cB = *(*int32)(unsafe.Add(a, _consts[171]))
	eU = *(*int32)(unsafe.Add(a, uint32(cB)+20))
	eV = *(*int32)(unsafe.Add(a, uint32(cB)+16))
	G = eV
	aF = eU * 24
	l = 0
aA:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if aF == 0 {
		goto aB
	}
	eW = int32(*(*uint8)(unsafe.Add(a, uint32(G+8))))
	if eW == 0 {
		aH = l
		goto l
	}
	aG = *(*int32)(unsafe.Add(a, uint32(G)))
	eX = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	eY = *(*int32)(unsafe.Add(a, uint32(e)+84))
	if int32(uint32(eX)>>8) != eY {
		aH = l
		goto l
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(aG)+16))
	m.StepsLeft = c - 1
	Fn6161(m, b+328, eZ+16, aG, 8570554)
	a = m.M
	c = m.StepsLeft
	e0 = m.ExcPending
	if e0 != 0 {
		goto a
	}
	aH = l + 1
l:
	G = G + 24
	aF = aF + -24
	l = aH
	goto aA
Z:
	if an&1 == 0 {
		av = an
		aw = 8581403
		goto aC
	}
	as = *(*int32)(unsafe.Add(a, uint32(b)+328))
	if as != 0 {
		goto aD
	}
	au = 4
aE:
	m.StepsLeft = c - 1
	Fn5447(m, b+328, au)
	a = m.M
	c = m.StepsLeft
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	ca = *(*int32)(unsafe.Add(a, uint32(b)+328))
	eq = *(*int32)(unsafe.Add(a, uint32(ca)+12))
	cb = ca
	cc = au
	cd = eq
aF:
	*(*int32)(unsafe.Add(a, uint32(cb+cd)+16)) = 1380275029
	er = *(*int32)(unsafe.Add(a, uint32(b)+328))
	*(*int32)(unsafe.Add(a, uint32(er)+12)) = cc
	es = int32(*(*uint8)(unsafe.Add(a, uint32(h)+36)))
	av = es
	aw = 8558091
aC:
	if av&2 == 0 {
		ce = av
		cf = aw
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = aw
	m.StepsLeft = c - 1
	Fn5450(m, b+328, 8524609, b+192)
	a = m.M
	c = m.StepsLeft
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(h)+36)))
	ce = eu
	cf = 8558091
aG:
	if ce&4 == 0 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = cf
	m.StepsLeft = c - 1
	Fn5450(m, b+328, 8527555, b+176)
	a = m.M
	c = m.StepsLeft
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
aH:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+328))
	if ax != 0 {
		goto aI
	}
	aA = 4
	goto af
aa:
	b3 = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	ap = b3 + 3
	ei = *(*int32)(unsafe.Add(a, uint32(b)+332))
	if uint32(ap) < uint32(ei) {
		ar = ap
		b5 = ao
		b6 = b3
		goto ac
	}
	aq = ap
	goto ab
aD:
	b9 = *(*int32)(unsafe.Add(a, uint32(as)+12))
	at = b9 + 4
	eo = *(*int32)(unsafe.Add(a, uint32(b)+332))
	if uint32(at) < uint32(eo) {
		cb = as
		cc = at
		cd = b9
		goto aF
	}
	au = at
	goto aE
aI:
	ew = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	ay = ew
	cg = ax
	goto ad
ag:
	cn = cl + 16
	goto ah
aj:
	cq = co + 16
	goto ak
av:
	cr = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	aC = cr + 11
	eG = *(*int32)(unsafe.Add(a, uint32(b)+324))
	if uint32(aC) < uint32(eG) {
		C = B
		D = aB
		E = aC
		ct = cr
		goto ax
	}
	aD = aC
	goto aw
aB:
	if l == 0 {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = l
	m.StepsLeft = c - 1
	Fn5450(m, b+320, 8572196, b+96)
	a = m.M
	c = m.StepsLeft
	e1 = m.ExcPending
	if e1 != 0 {
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(b)+328))
	if aI == 0 {
		goto m
	}
	r = *(*int32)(unsafe.Add(a, uint32(aI)+12))
	if r == 0 {
		goto m
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+320))
	if aJ == 0 {
		aL = r
		goto aK
	}
	cC = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	aK = cC + r
	e2 = *(*int32)(unsafe.Add(a, uint32(b)+324))
	if uint32(aK) < uint32(e2) {
		cE = aK
		cF = aJ
		cG = cC
		goto aL
	}
	aL = aK
aK:
	m.StepsLeft = c - 1
	Fn5447(m, b+320, aL)
	a = m.M
	c = m.StepsLeft
	e3 = m.ExcPending
	if e3 != 0 {
		goto a
	}
	cD = *(*int32)(unsafe.Add(a, uint32(b)+320))
	e4 = *(*int32)(unsafe.Add(a, uint32(cD)+12))
	cE = aL
	cF = cD
	cG = e4
aL:
	if r == 0 {
		goto aM
	}
	cH = 16
	base.MemoryCopy(m, cF+cG+cH, aI+cH, r)
aM:
	e5 = *(*int32)(unsafe.Add(a, uint32(b)+320))
	*(*int32)(unsafe.Add(a, uint32(e5)+12)) = cE
m:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 8581403
	m.StepsLeft = c - 1
	Fn5450(m, b+320, 8571613, b+80)
	a = m.M
	c = m.StepsLeft
	e6 = m.ExcPending
	if e6 != 0 {
		goto a
	}
aJ:
	s = *(*int32)(unsafe.Add(a, uint32(b)+328))
	if s == 0 {
		goto f
	}
	e7 = int32(*(*uint8)(unsafe.Add(a, uint32(s)+4)))
	if e7&64 != 0 {
		goto f
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(s)))
	cI = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cI
	if cI != 0 {
		goto f
	}
	m.StepsLeft = c - 1
	Fn5416(m, s)
	a = m.M
	c = m.StepsLeft
	e9 = m.ExcPending
	if e9 != 0 {
		goto a
	}
f:
	cJ = *(*int32)(unsafe.Add(a, _consts[172]))
	fa = *(*int32)(unsafe.Add(a, uint32(cJ)+20))
	fb = *(*int32)(unsafe.Add(a, uint32(cJ)+16))
	H = fb
	aM = fa * 24
	n = 1
aN:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if aM == 0 {
		goto aO
	}
	fc = int32(*(*uint8)(unsafe.Add(a, uint32(H+8))))
	if fc == 0 {
		I = n
		goto g
	}
	aN = *(*int32)(unsafe.Add(a, uint32(H)))
	fd = int32(*(*uint8)(unsafe.Add(a, uint32(aN))))
	if fd != 1 {
		I = n
		goto g
	}
	fe = *(*int32)(unsafe.Add(a, uint32(aN)+56))
	if fe != e {
		I = n
		goto g
	}
	if n == 0 {
		goto aP
	}
	aO = *(*int32)(unsafe.Add(a, uint32(b)+320))
	if aO != 0 {
		goto aQ
	}
	aQ = 17
aR:
	m.StepsLeft = c - 1
	Fn5447(m, b+320, aQ)
	a = m.M
	c = m.StepsLeft
	fg = m.ExcPending
	if fg != 0 {
		goto a
	}
	cL = *(*int32)(unsafe.Add(a, uint32(b)+320))
	fh = *(*int32)(unsafe.Add(a, uint32(cL)+12))
	aR = cL
	cM = aQ
	cN = fh
aS:
	*(*int32)(unsafe.Add(a, uint32(aR)+12)) = cM
	aS = aR + cN
	fi = 0
	fj = int32(*(*uint8)(unsafe.Add(a, _consts[173])))
	*(*uint8)(unsafe.Add(a, uint32(aS)+32)) = uint8(fj)
	gb = *(*int64)(unsafe.Add(a, _consts[174]))
	*(*int64)(unsafe.Add(a, uint32(aS)+24)) = gb
	gc = *(*int64)(unsafe.Add(a, _consts[175]))
	*(*int64)(unsafe.Add(a, uint32(aS)+16)) = gc
aP:
	cO = 0
	m.StepsLeft = c - 1
	Fn5911(m, b+320, aN, cO, 8570554)
	a = m.M
	c = m.StepsLeft
	fk = m.ExcPending
	if fk != 0 {
		goto a
	}
	I = cO
g:
	H = H + 24
	aM = aM + -24
	n = I
	goto aN
aO:
	if n != 0 {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 8581403
	m.StepsLeft = c - 1
	Fn5450(m, b+320, 8571613, b+64)
	a = m.M
	c = m.StepsLeft
	fl = m.ExcPending
	if fl != 0 {
		goto a
	}
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 8581403
	m.StepsLeft = c - 1
	t = Fn5314(m, 0, 8570552, b+48)
	a = m.M
	c = m.StepsLeft
	fm = m.ExcPending
	if fm != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = 0
	cP = *(*int32)(unsafe.Add(a, _consts[176]))
	fn = *(*int32)(unsafe.Add(a, uint32(cP)+20))
	fo = *(*int32)(unsafe.Add(a, uint32(cP)+16))
	u = fo
	aT = fn * 24
	f = 0
aU:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if aT == 0 {
		goto aV
	}
	fp = int32(*(*uint8)(unsafe.Add(a, uint32(u+8))))
	if fp == 0 {
		j = f
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(u)))
	fq = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if fq != 1 {
		j = f
		goto b
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(J)+320))
	if cQ == 0 {
		j = f
		goto b
	}
	cR = *(*int32)(unsafe.Add(a, uint32(u+20)))
	cS = *(*int32)(unsafe.Add(a, uint32(cQ)+20))
	cT = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aU = 0
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(cS))))
	if cU == aU {
		K = cT
		L = aU
		goto h
	}
	aV = cS + 1
	v = cT
	aW = cU
aW:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aX = aW & 255
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if aY != 0 {
		goto aX
	}
	K = v
	L = aX
h:
	m.StepsLeft = c - 1
	ft = Fn7086(m, L)
	a = m.M
	c = m.StepsLeft
	fu = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	m.StepsLeft = c - 1
	fv = Fn7086(m, fu)
	a = m.M
	c = m.StepsLeft
	if ft-fv != 0 {
		j = f
		goto b
	}
	cY = *(*int32)(unsafe.Add(a, uint32(J)+4))
	o = *(*int32)(unsafe.Add(a, uint32(cY)+12))
	fw = *(*int32)(unsafe.Add(a, uint32(cR)+12))
	if o != fw {
		j = f
		goto b
	}
	cZ = 16
	c0 = cY + cZ
	c1 = cR + cZ
	if c0 != c1 {
		goto aY
	}
	a2 = 0
n:
	if a2 != 0 {
		j = f
		goto b
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+328))
	if a3 != 0 {
		goto aZ
	}
	a5 = 1
a0:
	m.StepsLeft = c - 1
	Fn5447(m, b+328, a5)
	a = m.M
	c = m.StepsLeft
	fB = m.ExcPending
	if fB != 0 {
		goto a
	}
	fC = *(*int32)(unsafe.Add(a, uint32(b)+328))
	a6 = a5
	c5 = fC
a1:
	fD = 10
	*(*uint8)(unsafe.Add(a, uint32(c5+a6+15))) = uint8(fD)
	fE = *(*int32)(unsafe.Add(a, uint32(b)+328))
	*(*int32)(unsafe.Add(a, uint32(fE)+12)) = a6
	m.StepsLeft = c - 1
	Fn6050(m, b+328, J, 0, t+16)
	a = m.M
	c = m.StepsLeft
	fF = m.ExcPending
	if fF != 0 {
		goto a
	}
	j = f + 1
b:
	u = u + 24
	aT = aT + -24
	f = j
	goto aU
aQ:
	cK = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	aP = cK + 17
	ff = *(*int32)(unsafe.Add(a, uint32(b)+324))
	if uint32(aP) < uint32(ff) {
		aR = aO
		cM = aP
		cN = cK
		goto aS
	}
	aQ = aP
	goto aR
aV:
	if f == 0 {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f
	m.StepsLeft = c - 1
	Fn5450(m, b+320, 8388843, b+32)
	a = m.M
	c = m.StepsLeft
	fG = m.ExcPending
	if fG != 0 {
		goto a
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+328))
	if a7 == 0 {
		goto o
	}
	w = *(*int32)(unsafe.Add(a, uint32(a7)+12))
	if w == 0 {
		goto o
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+320))
	if a8 == 0 {
		ba = w
		goto a3
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(a8)+12))
	a9 = c6 + w
	fH = *(*int32)(unsafe.Add(a, uint32(b)+324))
	if uint32(a9) < uint32(fH) {
		c8 = a8
		c9 = a9
		da = c6
		goto a4
	}
	ba = a9
a3:
	m.StepsLeft = c - 1
	Fn5447(m, b+320, ba)
	a = m.M
	c = m.StepsLeft
	fI = m.ExcPending
	if fI != 0 {
		goto a
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(b)+320))
	fJ = *(*int32)(unsafe.Add(a, uint32(c7)+12))
	c8 = c7
	c9 = ba
	da = fJ
a4:
	if w == 0 {
		goto a5
	}
	db = 16
	base.MemoryCopy(m, c8+da+db, a7+db, w)
a5:
	fK = *(*int32)(unsafe.Add(a, uint32(b)+320))
	*(*int32)(unsafe.Add(a, uint32(fK)+12)) = c9
o:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 8581403
	m.StepsLeft = c - 1
	Fn5450(m, b+320, 8571613, b+16)
	a = m.M
	c = m.StepsLeft
	fL = m.ExcPending
	if fL != 0 {
		goto a
	}
a2:
	x = *(*int32)(unsafe.Add(a, uint32(b)+328))
	if x == 0 {
		goto a6
	}
	fM = int32(*(*uint8)(unsafe.Add(a, uint32(x)+4)))
	if fM&64 != 0 {
		goto p
	}
	fN = *(*int32)(unsafe.Add(a, uint32(x)))
	dc = fN + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dc
	if dc != 0 {
		goto p
	}
	m.StepsLeft = c - 1
	Fn5416(m, x)
	a = m.M
	c = m.StepsLeft
	fO = m.ExcPending
	if fO != 0 {
		goto a
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = 0
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = 0
	fP = int32(*(*uint8)(unsafe.Add(a, uint32(t)+4)))
	if fP&64 != 0 {
		goto q
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(t)))
	dd = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dd
	if dd != 0 {
		goto q
	}
	m.StepsLeft = c - 1
	Fn5416(m, t)
	a = m.M
	c = m.StepsLeft
	fR = m.ExcPending
	if fR != 0 {
		goto a
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b))) = 8581403
	m.StepsLeft = c - 1
	Fn5450(m, b+320, 8570580, b)
	a = m.M
	c = m.StepsLeft
	fS = m.ExcPending
	if fS != 0 {
		goto a
	}
	bb = *(*int32)(unsafe.Add(a, uint32(b)+320))
	if bb == 0 {
		goto a7
	}
	fT = *(*int32)(unsafe.Add(a, uint32(bb)+12))
	fU = 0
	*(*uint8)(unsafe.Add(a, uint32(bb+fT)+16)) = uint8(fU)
	fV = *(*int32)(unsafe.Add(a, uint32(b)+324))
	g = *(*int32)(unsafe.Add(a, uint32(b)+320))
	i = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if uint32(i) < uint32(fV) {
		goto a8
	}
	N = g
r:
	*(*int32)(unsafe.Add(a, uint32(l1))) = N
	f4 = *(*int32)(unsafe.Add(a, uint32(N)+4))
	if f4&64 != 0 {
		goto a9
	}
	di = 262
ba:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = di
	goto d
bb:
	K = cW
	L = aU
	goto h
aX:
	if aW&255 == aY {
		goto bc
	}
	m.StepsLeft = c - 1
	fr = Fn7086(m, aX)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	fs = Fn7086(m, aY)
	a = m.M
	c = m.StepsLeft
	if fr != fs {
		K = v
		L = aX
		goto h
	}
bc:
	cV = 1
	cW = v + cV
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(aV))))
	if cX != 0 {
		aV = aV + cV
		v = cW
		aW = cX
		goto aW
	}
	goto bb
aY:
	aZ = c0
	a0 = c1
	a1 = o
bd:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if a1 == 0 {
		goto be
	}
	fx = int32(*(*uint8)(unsafe.Add(a, uint32(a0))))
	fy = int32(*(*uint8)(unsafe.Add(a, uint32(aZ))))
	c2 = 1
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(fy)+uint32(_consts[114]))))
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(fx)+uint32(_consts[114]))))
	if c3 == c4 {
		aZ = aZ + c2
		a0 = a0 + c2
		a1 = a1 + -1
		goto bd
	}
	a2 = c3 - c4
	goto n
be:
	a2 = base.B2i32(uint32(o) < uint32(o)) - base.B2i32(uint32(o) < uint32(o))
	goto n
aZ:
	fz = *(*int32)(unsafe.Add(a, uint32(a3)+12))
	a4 = fz + 1
	fA = *(*int32)(unsafe.Add(a, uint32(b)+332))
	if uint32(a4) < uint32(fA) {
		a6 = a4
		c5 = a3
		goto a1
	}
	a5 = a4
	goto a0
a7:
	f3 = *(*int32)(unsafe.Add(a, _consts[119]))
	N = f3
	goto r
a8:
	fW = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if fW&64 != 0 {
		goto s
	}
	fX = *(*int32)(unsafe.Add(a, uint32(g)))
	if fX != 1 {
		goto s
	}
	m.StepsLeft = c - 1
	y = Fn5417(m, g, i&-8+24)
	a = m.M
	c = m.StepsLeft
	fY = m.ExcPending
	if fY != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = i
	fZ = *(*int32)(unsafe.Add(a, uint32(y)+4))
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = fZ & -513
	bc = y
t:
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = i
	N = bc
	goto r
s:
	m.StepsLeft = c - 1
	p = Fn5415(m, i&-8+24)
	a = m.M
	c = m.StepsLeft
	f0 = m.ExcPending
	if f0 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(p))) = 94489280513
	de = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if uint32(i) < uint32(de) {
		goto bf
	}
	df = de
bg:
	dg = df + 1
	if dg == 0 {
		goto bh
	}
	dh = 16
	base.MemoryCopy(m, p+dh, g+dh, dg)
bh:
	f1 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if f1&64 != 0 {
		bc = p
		goto t
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = f2 + -1
	bc = p
	goto t
bf:
	df = i
	goto bg
a9:
	di = 6
	goto ba
}
func Fn6856(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var V, cv, c, aZ, d, f, a0, a1, cw, cx, cy, cz, a2, W, a3, s int32
	var t, u, a4, cA, cB, cC, cD, X, cE, cF, Y, Z, cG, cH, cI, cJ int32
	var aa, cK, cL, ab, cM, v, cN, a5, a6, a7, cO, a8, G, a9, H, ac int32
	var cP, cQ, ad, ba, ae, af, cR, bb, cS, bc, y, ag, bd, I, cT, be int32
	var J, bf, ah, cU, z, cV, bg, cW, ai, cX, cY, K, aj, j, cZ, c0 int32
	var c1, c2, c3, c4, ak, bh, bi, c5, c6, c7, bj, c8, al, bk, bl, c9 int32
	var da, db, bm, dc, bn, L, am, dd, A, de, bo, df, an, dg, dh, B int32
	var di, dj, dk, dl, dm, ao, bp, bq, dn, do, dp, br, N, bs, e, ap int32
	var dq, dr, ds, dt, du, dv, bt, dw, dx, dy, dz, dA, dB, dC, dD, bu int32
	var dE, dF, bv, dG, dH, dI, dJ, dK, dL, dM, dN, dO, dP, dQ, dR, dS int32
	var dT, dU, dV, dW, dX, dY, dZ, d0, d1, d2, d3, d4, d5, d6, d7, d8 int32
	var d9, ea, eb, ec, ed, ee, ef, eg, eh, ei, ej, ek, el, em, en, eo int32
	var ep, eq, er, es, et, eu, ev, ew, ex, ey, ez, bw, eA, eB, bx, eC int32
	var eD, eE, eF, eG, eH, eI, eJ, by, eK, eL, eM, eN, eO, eP, eQ, eR int32
	var eS, eT, eU, eV, eW, eX, eY, eZ, e0, e1, bz, e2, e3, bA, e4, e5 int32
	var e6, e7, e8, e9, fa, fb, fc, fd, fe, ff, fg, fh, fi, fj, fk, fl int32
	var bB, bC, fm, fn, fo, fp, fq, fr, fs, bD, ft, bE, fu, fv, fw, fx int32
	var fy, fz, fA, fB, fC, fD, fE, O, bF, fF, fG, fH, fI, fJ, fK, fL int32
	var fM, fN, fO, fP, fQ, fR, aq, ar, bG, k, h, C, bH, q, fS, fT int32
	var fU, fV, fW, fX, fY, fZ, w, f0, bI, as, f1, bJ, at, f2, bK, au int32
	var f3, bL, av, f4, bM, aw, f5, bN, bO, f6, ax, bP, f7, bQ, bR, P int32
	var f8, ay, f9, ga, az, gb, bS, gc, gd, ge, bT, bU, bV, gf, gg, aA int32
	var aB, bW, l, i, D, bX, r, gh, gi, gj, gk, gl, gm, gn, gp, x int32
	var gq, bY, aC, gr, bZ, aD, gs, b0, aE, gt, b1, aF, gu, b2, aG, gv int32
	var b3, b4, gw, aH, b5, gx, b6, b7, Q, gy, aI, gz, gA, aJ, b8, gB int32
	var b9, gC, ca, aK, gD, gE, gF, aL, gG, gH, gI, R, aM, gJ, cb, gK int32
	var cc, cd, gL, E, gM, ce, gN, gO, S, aN, gP, cf, gQ, gR, gS, gT int32
	var g, gU, aO, gV, cg, aP, gW, ch, aQ, gX, gY, ci, cj, gZ, g0, g1 int32
	var T, ck, F, aR, cl, g2, g3, g4, g5, g6, g7, g8, g9, ha, hb, cm int32
	var cn, n, o, co, cp, U, aS, aT, aU, hc, hd, he, hf, hg, hh, cq int32
	var hi, hj, hk, hl, hm, hn, ho, hp, hq, hr, hs, ht, hu, cr, cs, aV int32
	var ct, cu, hv, aW, hw, hx, hy, aX int32
	var aY, p, hz int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = cC, c0, dq, ds, du, dw, dy, dA, dC, dE, dG, dI, dK, dM, dO, dQ
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = dS, dU, dW, dY, d0, d2, d4, d6, d8, ea, ec, ee, eg, ei, ek, em
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = eo, eq, es, eu, ew, ey, eA, eC, eE, eG, eI, eK, eM, eO, eQ, eS
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = eU, eW, eY, e0, e2, e4, e6, e8, fa, fc, fe, fg, fk, fm, fq, fx
	_, _, _, _, _, _, _, _, _, _, _, _ = fC, fD, fE, fJ, fR, gd, gg, gC, ha, ho, hq, hs
	V = 0
	cv = m.G0
	c = cv - 4528
	m.G0 = c
	aZ = -1
	d = V
	f = V
	a0 = V
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aZ == 1 {
		n = d
		o = f
		co = a0
		goto m
	}
	a1 = 0
	*(*uint8)(unsafe.Add(a, _consts[177])) = uint8(a1)
	*(*uint8)(unsafe.Add(a, _consts[178])) = uint8(a1)
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[179]))) = d
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[180]))) = f
	aY = 0
	*(*int64)(unsafe.Add(a, _consts[181])) = aY
	*(*int64)(unsafe.Add(a, _consts[182])) = aY
	*(*int64)(unsafe.Add(a, _consts[183])) = aY
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[180]))) = f
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[179]))) = d
	m.StepsLeft = b - 1
	Fn2787(m)
	a = m.M
	b = m.StepsLeft
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	cx = 0
	cy = int32(*(*uint8)(unsafe.Add(a, _consts[184])))
	if cy != 0 {
		aX = cx
		goto e
	}
	base.MemoryCopy(m, int32(11248576), l0, int32(148))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[180]))) = f
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[179]))) = d
	m.StepsLeft = b - 1
	Fn2714(m)
	a = m.M
	b = m.StepsLeft
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	a2 = 0
	base.MemoryFill(m, int32(11257032), a2, int32(408))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[180]))) = f
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[179]))) = d
	m.StepsLeft = b - 1
	Fn131(m, 11257200, 8, a2, 1)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[180]))) = f
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[179]))) = d
	W = 0
	a3 = 1
	*(*uint8)(unsafe.Add(a, _consts[185])) = uint8(a3)
	p = 0
	*(*int64)(unsafe.Add(a, _consts[186])) = p
	*(*int64)(unsafe.Add(a, _consts[187])) = p
	*(*int64)(unsafe.Add(a, _consts[188])) = p
	*(*int64)(unsafe.Add(a, _consts[189])) = p
	*(*int64)(unsafe.Add(a, _consts[190])) = p
	*(*int64)(unsafe.Add(a, _consts[191])) = p
	*(*int64)(unsafe.Add(a, _consts[192])) = p
	*(*int64)(unsafe.Add(a, _consts[193])) = p
	*(*int64)(unsafe.Add(a, _consts[194])) = p
	*(*int32)(unsafe.Add(a, _consts[195])) = a3
	*(*uint16)(unsafe.Add(a, _consts[196])) = uint16(W)
	*(*int32)(unsafe.Add(a, _consts[197])) = W
	*(*uint8)(unsafe.Add(a, _consts[198])) = uint8(W)
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[180]))) = f
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[179]))) = d
	s = 4
	t = 0
	u = 1
	m.StepsLeft = b - 1
	Fn131(m, 11164220, s, t, u)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn131(m, 11164248, s, t, u)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn131(m, 11164276, s, t, u)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn131(m, 11164304, s, t, u)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn131(m, 11164332, s, t, u)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn131(m, 11164360, s, t, u)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn131(m, 11164388, s, t, u)
	a = m.M
	b = m.StepsLeft
	a4 = -1
	*(*int32)(unsafe.Add(a, _consts[199])) = a4
	*(*int32)(unsafe.Add(a, _consts[200])) = a4
	*(*int32)(unsafe.Add(a, uint32(c)+260)) = 3744
	*(*int32)(unsafe.Add(a, uint32(c)+256)) = 3745
	*(*int32)(unsafe.Add(a, uint32(c)+252)) = 3746
	*(*int32)(unsafe.Add(a, uint32(c)+248)) = 3747
	*(*int32)(unsafe.Add(a, uint32(c)+244)) = 3748
	*(*int32)(unsafe.Add(a, uint32(c)+240)) = 3749
	*(*int32)(unsafe.Add(a, uint32(c)+236)) = 3750
	*(*int32)(unsafe.Add(a, uint32(c)+232)) = 3751
	*(*int32)(unsafe.Add(a, uint32(c)+228)) = 3752
	*(*int32)(unsafe.Add(a, uint32(c)+224)) = 3753
	*(*int32)(unsafe.Add(a, uint32(c)+220)) = 3754
	*(*int32)(unsafe.Add(a, uint32(c)+216)) = 3755
	*(*int32)(unsafe.Add(a, uint32(c)+212)) = 3756
	*(*int32)(unsafe.Add(a, uint32(c)+208)) = 3757
	*(*int32)(unsafe.Add(a, uint32(c)+204)) = 3758
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[179]))) = d
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[180]))) = f
	m.StepsLeft = b - 1
	Fn5320(m, c+204)
	a = m.M
	b = m.StepsLeft
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[180]))) = f
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[179]))) = d
	m.StepsLeft = b - 1
	cB = Fn7096(m, 0, 8551391)
	a = m.M
	b = m.StepsLeft
	if cB != 0 {
		goto J
	}
	m.StepsLeft = b - 1
	cC = Fn7096(m, 0, 8533991)
	a = m.M
	b = m.StepsLeft
J:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[180]))) = f
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[179]))) = d
	m.StepsLeft = b - 1
	cD = Fn7073(m)
	a = m.M
	b = m.StepsLeft
	if uint32(cD) < 2 {
		goto K
	}
	m.StepsLeft = b - 1
	X = Fn7091(m, 14)
	a = m.M
	b = m.StepsLeft
	cE = 1
	*(*uint16)(unsafe.Add(a, _consts[201])) = uint16(cE)
	if X == 0 {
		goto n
	}
	m.StepsLeft = b - 1
	cF = Fn7221(m, X)
	a = m.M
	b = m.StepsLeft
	Y = 10170656
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	if Z == 0 {
		goto n
	}
	m.StepsLeft = b - 1
	cG = Fn7221(m, Z)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	cH = Fn5150(m, X, cF, Z, cG)
	a = m.M
	b = m.StepsLeft
	if cH != 0 {
		Y = Y + 4
		goto L
	}
M:
	cJ = 1
	*(*uint8)(unsafe.Add(a, _consts[202])) = uint8(cJ)
n:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[180]))) = f
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[179]))) = d
	aa = 0
	m.StepsLeft = b - 1
	cK = Fn4859(m, aa, aa, 8441014, aa)
	a = m.M
	b = m.StepsLeft
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	ab = 0
	*(*int32)(unsafe.Add(a, _consts[203])) = cK
	cM = *(*int32)(unsafe.Add(a, _consts[204]))
	if cM == ab {
		e = f
		ap = ab
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[180]))) = f
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[179]))) = d
	m.StepsLeft = b - 1
	v = Fn5420(m, 4096)
	a = m.M
	b = m.StepsLeft
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[179]))) = d
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[180]))) = f
	a5 = *(*int32)(unsafe.Add(a, _consts[204]))
	a6 = 47
	m.StepsLeft = b - 1
	a7 = Fn7212(m, a5, a6)
	a = m.M
	b = m.StepsLeft
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(a7))))
	if cO == a6 {
		goto N
	}
	a8 = 0
O:
	if a8 != 0 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[180]))) = f
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[179]))) = d
	G = 8529440
	m.StepsLeft = b - 1
	Fn7003(m)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	a9 = Fn7212(m, G, 61)
	a = m.M
	b = m.StepsLeft
	if a9 != G {
		goto Q
	}
	ag = 0
R:
	if ag == 0 {
		N = f
		goto b
	}
	bd = 0
	*(*int32)(unsafe.Add(a, uint32(c)+412)) = bd
	base.MemoryFill(m, c+264, bd, int32(144))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[180]))) = f
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[179]))) = d
	m.StepsLeft = b - 1
	I = Fn5425(m, ag)
	a = m.M
	b = m.StepsLeft
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[180]))) = f
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[179]))) = d
	be = 8550484
	J = c + 412
	if I != 0 {
		ah = I
		goto o
	}
	bf = *(*int32)(unsafe.Add(a, uint32(J)))
	if bf != 0 {
		ah = bf
		goto o
	}
	K = 0
g:
	aj = K
	j = f
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aj == 0 {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[179]))) = d
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[180]))) = j
	cZ = *(*int32)(unsafe.Add(a, _consts[204]))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = cZ
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aj
	m.StepsLeft = b - 1
	c0 = Fn536(m, c+416, 4096, 8427406, c+16)
	a = m.M
	b = m.StepsLeft
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[180]))) = j
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[179]))) = d
	m.StepsLeft = b - 1
	c2 = Fn269(m, c+416, v)
	a = m.M
	b = m.StepsLeft
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	if c2 == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[180]))) = j
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[179]))) = d
	c4 = m.G0
	ak = c4 - 16
	m.G0 = ak
	m.StepsLeft = b - 1
	bh = Fn7001(m, v, ak+12, 28034728, 28034732, 1)
	a = m.M
	b = m.StepsLeft
	bi = -1
	if bh != bi {
		goto U
	}
	*(*int32)(unsafe.Add(a, _consts[98])) = 44
	bj = bi
V:
	m.G0 = ak + 16
	if bj != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[180]))) = j
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[179]))) = d
	c8 = m.G0
	al = c8 - 16
	m.G0 = al
	m.StepsLeft = b - 1
	bk = Fn7001(m, v, al+12, 28034728, 28034732, 1)
	a = m.M
	b = m.StepsLeft
	bl = -1
	if bk != bl {
		goto W
	}
	*(*int32)(unsafe.Add(a, _consts[98])) = 44
	bm = bl
X:
	m.G0 = al + 16
	if bm != 0 {
		goto h
	}
	dc = *(*int32)(unsafe.Add(a, uint32(c)+288))
	if dc&61440 == 32768 {
		goto Y
	}
h:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[180]))) = j
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[179]))) = d
	bn = 8550484
	L = c + 412
	am = *(*int32)(unsafe.Add(a, uint32(L)))
	if am != 0 {
		goto Z
	}
	B = 0
i:
	aj = B
	j = B
	goto S
e:
	m.G0 = c + 4528
	m.StepsLeft = b
	return aX
aa:
	aX = -1
	goto e
c:
	goto aa
a:
	hu = int32(m.ExcTag)
	hz = int64(m.ExcVals[0])
	m.ExcPending = 0
	if hu == 0 {
		goto ab
	}
	m.ExcPending = 1
ac:
	m.StepsLeft = b
	return 0
m:
	if co != 0 {
		cq = -1
		goto p
	}
	cp = 0
	U = cp
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if U == 2 {
		cq = cp
		goto p
	}
	aS = U * 84
	aT = aS + 10409208
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	if aU == 0 {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[179]))) = n
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[180]))) = o
	m.StepsLeft = b - 1
	hc = Fn694(m, aU, c+28)
	a = m.M
	b = m.StepsLeft
	hd = m.ExcPending
	if hd != 0 {
		goto a
	}
	if hc != 0 {
		goto q
	}
	he = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if he == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[180]))) = o
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[179]))) = n
	*(*int32)(unsafe.Add(a, uint32(c))) = aU
	hf = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[205])))
	hg = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[206])))
	m.StepsLeft = b - 1
	Fn5342(m, hf, hg, c)
	a = m.M
	b = m.StepsLeft
	hh = m.ExcPending
	if hh != 0 {
		goto a
	}
q:
	aT = aT + 4
	goto ae
K:
	cI = 0
	*(*uint8)(unsafe.Add(a, _consts[201])) = uint8(cI)
	goto M
f:
	*(*int32)(unsafe.Add(a, _consts[207])) = ap
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[179]))) = d
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[180]))) = e
	m.StepsLeft = b - 1
	dq = Fn240(m, 8527148, 11, 8555299, 1, 0)
	a = m.M
	b = m.StepsLeft
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[180]))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[179]))) = d
	m.StepsLeft = b - 1
	ds = Fn238(m, 8527130, 17, 8, 1, 0)
	a = m.M
	b = m.StepsLeft
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[180]))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[179]))) = d
	m.StepsLeft = b - 1
	du = Fn238(m, 8527112, 17, 5, 1, 0)
	a = m.M
	b = m.StepsLeft
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[180]))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[179]))) = d
	bt = 0
	m.StepsLeft = b - 1
	dw = Fn238(m, 8527160, 19, bt, 1, bt)
	a = m.M
	b = m.StepsLeft
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[180]))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[179]))) = d
	m.StepsLeft = b - 1
	dy = Fn240(m, 8527193, 17, 8581403, 1, 0)
	a = m.M
	b = m.StepsLeft
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[180]))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[179]))) = d
	m.StepsLeft = b - 1
	dA = Fn238(m, 8532913, 14, 80500, 1, 0)
	a = m.M
	b = m.StepsLeft
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[180]))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[179]))) = d
	m.StepsLeft = b - 1
	dC = Fn240(m, 8531169, 14, 10409168, 1, 0)
	a = m.M
	b = m.StepsLeft
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[180]))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[179]))) = d
	bu = 0
	m.StepsLeft = b - 1
	dE = Fn239(m, 8522124, 7, bu, 1, bu)
	a = m.M
	b = m.StepsLeft
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[180]))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[179]))) = d
	bv = 0
	m.StepsLeft = b - 1
	dG = Fn239(m, 8529699, 9, bv, 1, bv)
	a = m.M
	b = m.StepsLeft
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[180]))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[179]))) = d
	m.StepsLeft = b - 1
	dI = Fn240(m, 8522526, 6, 8456079, 1, 0)
	a = m.M
	b = m.StepsLeft
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[180]))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[179]))) = d
	m.StepsLeft = b - 1
	dK = Fn240(m, 8519637, 13, 8449684, 1, 0)
	a = m.M
	b = m.StepsLeft
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[180]))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[179]))) = d
	m.StepsLeft = b - 1
	dM = Fn240(m, 8529402, 20, 8550483, 1, 0)
	a = m.M
	b = m.StepsLeft
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[180]))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[179]))) = d
	m.StepsLeft = b - 1
	dO = Fn240(m, 8524579, 16, 8581403, 1, 0)
	a = m.M
	b = m.StepsLeft
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[180]))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[179]))) = d
	m.StepsLeft = b - 1
	dQ = Fn240(m, 8524500, 18, 8552434, 1, 0)
	a = m.M
	b = m.StepsLeft
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[180]))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[179]))) = d
	m.StepsLeft = b - 1
	dS = Fn240(m, 8524519, 17, 8552434, 1, 0)
	a = m.M
	b = m.StepsLeft
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[180]))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[179]))) = d
	m.StepsLeft = b - 1
	dU = Fn240(m, 8519878, 10, 8466342, 1, 0)
	a = m.M
	b = m.StepsLeft
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[180]))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[179]))) = d
	m.StepsLeft = b - 1
	dW = Fn240(m, 8524636, 10, 8456479, 1, 0)
	a = m.M
	b = m.StepsLeft
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[180]))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[179]))) = d
	m.StepsLeft = b - 1
	dY = Fn240(m, 8524647, 11, 8456436, 1, 0)
	a = m.M
	b = m.StepsLeft
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[180]))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[179]))) = d
	m.StepsLeft = b - 1
	d0 = Fn240(m, 8524659, 10, 8460752, 1, 0)
	a = m.M
	b = m.StepsLeft
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[180]))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[179]))) = d
	m.StepsLeft = b - 1
	d2 = Fn240(m, 8524703, 10, 8447524, 1, 0)
	a = m.M
	b = m.StepsLeft
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[180]))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[179]))) = d
	m.StepsLeft = b - 1
	d4 = Fn240(m, 8524714, 11, 8447503, 1, 0)
	a = m.M
	b = m.StepsLeft
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[180]))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[179]))) = d
	m.StepsLeft = b - 1
	d6 = Fn240(m, 8524670, 14, 8513787, 1, 0)
	a = m.M
	b = m.StepsLeft
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[180]))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[179]))) = d
	m.StepsLeft = b - 1
	d8 = Fn240(m, 8524685, 17, 8445202, 1, 0)
	a = m.M
	b = m.StepsLeft
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[180]))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[179]))) = d
	m.StepsLeft = b - 1
	ea = Fn240(m, 8529381, 20, 8515727, 1, 0)
	a = m.M
	b = m.StepsLeft
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[180]))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[179]))) = d
	m.StepsLeft = b - 1
	ec = Fn240(m, 8524554, 24, 8581403, 1, 0)
	a = m.M
	b = m.StepsLeft
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[180]))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[179]))) = d
	m.StepsLeft = b - 1
	ee = Fn240(m, 8519861, 16, 8448358, 1, 0)
	a = m.M
	b = m.StepsLeft
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[180]))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[179]))) = d
	m.StepsLeft = b - 1
	eg = Fn240(m, 8527865, 7, 8581385, 1, 0)
	a = m.M
	b = m.StepsLeft
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[180]))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[179]))) = d
	m.StepsLeft = b - 1
	ei = Fn238(m, 8527373, 14, 4096, 1, 0)
	a = m.M
	b = m.StepsLeft
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[180]))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[179]))) = d
	m.StepsLeft = b - 1
	ek = Fn238(m, 8519915, 11, 2147483647, 1, 0)
	a = m.M
	b = m.StepsLeft
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[180]))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[179]))) = d
	m.StepsLeft = b - 1
	em = Fn238(m, 8527267, 11, -2147483648, 1, 0)
	a = m.M
	b = m.StepsLeft
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[180]))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[179]))) = d
	m.StepsLeft = b - 1
	eo = Fn238(m, 8530689, 12, 4, 1, 0)
	a = m.M
	b = m.StepsLeft
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[180]))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[179]))) = d
	m.StepsLeft = b - 1
	eq = Fn238(m, 8530757, 14, 1024, 1, 0)
	a = m.M
	b = m.StepsLeft
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[180]))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[179]))) = d
	m.StepsLeft = b - 1
	es = Fn238(m, 8530182, 13, 15, 1, 0)
	a = m.M
	b = m.StepsLeft
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[180]))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[179]))) = d
	m.StepsLeft = b - 1
	eu = Fn244(m, 8526962, 17, float64(2.220446049250313e-16), 1, 0)
	a = m.M
	b = m.StepsLeft
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[180]))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[179]))) = d
	m.StepsLeft = b - 1
	ew = Fn244(m, 8519927, 13, float64(1.7976931348623157e+308), 1, 0)
	a = m.M
	b = m.StepsLeft
	ex = m.ExcPending
	if ex != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[180]))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[179]))) = d
	m.StepsLeft = b - 1
	ey = Fn244(m, 8527279, 13, float64(2.2250738585072014e-308), 1, 0)
	a = m.M
	b = m.StepsLeft
	ez = m.ExcPending
	if ez != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[180]))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[179]))) = d
	bw = 1
	m.StepsLeft = b - 1
	eA = Fn238(m, 8520648, 24, bw, bw, 0)
	a = m.M
	b = m.StepsLeft
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[180]))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[179]))) = d
	bx = 0
	m.StepsLeft = b - 1
	eC = Fn238(m, 8531046, 24, bx, 1, bx)
	a = m.M
	b = m.StepsLeft
	eD = m.ExcPending
	if eD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[180]))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[179]))) = d
	m.StepsLeft = b - 1
	eE = Fn238(m, 8529453, 24, 4, 1, 0)
	a = m.M
	b = m.StepsLeft
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[180]))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[179]))) = d
	m.StepsLeft = b - 1
	eG = Fn238(m, 8527417, 24, 2, 1, 0)
	a = m.M
	b = m.StepsLeft
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[180]))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[179]))) = d
	m.StepsLeft = b - 1
	eI = Fn238(m, 8528561, 24, 8, 1, 0)
	a = m.M
	b = m.StepsLeft
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[180]))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[179]))) = d
	by = 0
	m.StepsLeft = b - 1
	eK = Fn238(m, 8520719, 23, by, 1, by)
	a = m.M
	b = m.StepsLeft
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[180]))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[179]))) = d
	m.StepsLeft = b - 1
	eM = Fn238(m, 8532783, 22, 8, 1, 0)
	a = m.M
	b = m.StepsLeft
	eN = m.ExcPending
	if eN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[180]))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[179]))) = d
	m.StepsLeft = b - 1
	eO = Fn238(m, 8532114, 28, 16, 1, 0)
	a = m.M
	b = m.StepsLeft
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[180]))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[179]))) = d
	m.StepsLeft = b - 1
	eQ = Fn238(m, 8532165, 28, 32, 1, 0)
	a = m.M
	b = m.StepsLeft
	eR = m.ExcPending
	if eR != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[180]))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[179]))) = d
	m.StepsLeft = b - 1
	eS = Fn238(m, 8532071, 28, 64, 1, 0)
	a = m.M
	b = m.StepsLeft
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[180]))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[179]))) = d
	m.StepsLeft = b - 1
	eU = Fn238(m, 8522775, 27, 112, 1, 0)
	a = m.M
	b = m.StepsLeft
	eV = m.ExcPending
	if eV != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[180]))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[179]))) = d
	m.StepsLeft = b - 1
	eW = Fn238(m, 8532999, 26, 4096, 1, 0)
	a = m.M
	b = m.StepsLeft
	eX = m.ExcPending
	if eX != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[180]))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[179]))) = d
	m.StepsLeft = b - 1
	eY = Fn238(m, 8533293, 27, 8192, 1, 0)
	a = m.M
	b = m.StepsLeft
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[180]))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[179]))) = d
	m.StepsLeft = b - 1
	e0 = Fn238(m, 8533208, 28, 16384, 1, 0)
	a = m.M
	b = m.StepsLeft
	e1 = m.ExcPending
	if e1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[180]))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[179]))) = d
	bz = 0
	m.StepsLeft = b - 1
	e2 = Fn238(m, 8528773, 13, bz, 1, bz)
	a = m.M
	b = m.StepsLeft
	e3 = m.ExcPending
	if e3 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[180]))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[179]))) = d
	bA = 1
	m.StepsLeft = b - 1
	e4 = Fn238(m, 8530723, 19, bA, bA, 0)
	a = m.M
	b = m.StepsLeft
	e5 = m.ExcPending
	if e5 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[180]))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[179]))) = d
	m.StepsLeft = b - 1
	e6 = Fn238(m, 8530702, 20, 2, 1, 0)
	a = m.M
	b = m.StepsLeft
	e7 = m.ExcPending
	if e7 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[180]))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[179]))) = d
	m.StepsLeft = b - 1
	e8 = Fn238(m, 8528653, 18, 3, 1, 0)
	a = m.M
	b = m.StepsLeft
	e9 = m.ExcPending
	if e9 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[180]))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[179]))) = d
	m.StepsLeft = b - 1
	fa = Fn238(m, 8531969, 18, 4, 1, 0)
	a = m.M
	b = m.StepsLeft
	fb = m.ExcPending
	if fb != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[180]))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[179]))) = d
	m.StepsLeft = b - 1
	fc = Fn238(m, 8524478, 21, 6, 1, 0)
	a = m.M
	b = m.StepsLeft
	fd = m.ExcPending
	if fd != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[180]))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[179]))) = d
	m.StepsLeft = b - 1
	fe = Fn238(m, 8531004, 21, 7, 1, 0)
	a = m.M
	b = m.StepsLeft
	ff = m.ExcPending
	if ff != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[180]))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[179]))) = d
	m.StepsLeft = b - 1
	fg = Fn238(m, 8527211, 20, 8, 1, 0)
	a = m.M
	b = m.StepsLeft
	fh = m.ExcPending
	if fh != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[179]))) = d
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[180]))) = e
	fi = 0
	fj = *(*int32)(unsafe.Add(a, _consts[208]))
	m.StepsLeft = b - 1
	fk = Fn240(m, 8529080, 8, fj, 3, fi)
	a = m.M
	b = m.StepsLeft
	fl = m.ExcPending
	if fl != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[179]))) = d
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[180]))) = e
	bB = *(*int32)(unsafe.Add(a, _consts[207]))
	if bB != 0 {
		goto ag
	}
	bC = 8581403
ah:
	m.StepsLeft = b - 1
	fm = Fn240(m, 8519490, 10, bC, 3, 0)
	a = m.M
	b = m.StepsLeft
	fn = m.ExcPending
	if fn != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[180]))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[179]))) = d
	m.StepsLeft = b - 1
	Fn131(m, 11252112, 40, 39, 0)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[180]))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[179]))) = d
	m.StepsLeft = b - 1
	Fn685(m)
	a = m.M
	b = m.StepsLeft
	fo = m.ExcPending
	if fo != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[180]))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[179]))) = d
	m.StepsLeft = b - 1
	Fn330(m)
	a = m.M
	b = m.StepsLeft
	fp = m.ExcPending
	if fp != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[180]))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[179]))) = d
	m.StepsLeft = b - 1
	fq = Fn176(m, 10409376, 0, 1)
	a = m.M
	b = m.StepsLeft
	fr = m.ExcPending
	if fr != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[180]))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[179]))) = d
	m.StepsLeft = b - 1
	Fn5325(m)
	a = m.M
	b = m.StepsLeft
	fs = m.ExcPending
	if fs != 0 {
		goto a
	}
	bD = *(*int32)(unsafe.Add(a, _consts[209]))
	if bD == 0 {
		goto r
	}
	ft = int32(*(*uint8)(unsafe.Add(a, uint32(bD))))
	if ft == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, _consts[210])) = 0
r:
	bE = 0
	*(*uint8)(unsafe.Add(a, _consts[211])) = uint8(bE)
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[179]))) = d
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[180]))) = e
	m.StepsLeft = b - 1
	fu = Fn2951(m, bE)
	a = m.M
	b = m.StepsLeft
	fv = m.ExcPending
	if fv != 0 {
		goto a
	}
	if fu != -1 {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[180]))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[179]))) = d
	fw = *(*int32)(unsafe.Add(a, _consts[212]))
	m.StepsLeft = b - 1
	fx = Fn7176(m, 8580200, 48, 1, fw)
	a = m.M
	b = m.StepsLeft
	fy = m.ExcPending
	if fy != 0 {
		goto a
	}
	goto c
N:
	a8 = a7
	goto O
s:
	e = bs
	ap = v
	goto f
b:
	m.StepsLeft = b - 1
	Fn7239(m, v)
	a = m.M
	b = m.StepsLeft
	e = N
	ap = ab
	goto f
P:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[180]))) = f
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[179]))) = d
	m.StepsLeft = b - 1
	dk = Fn269(m, a5, v)
	a = m.M
	b = m.StepsLeft
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	if dk == 0 {
		N = f
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[180]))) = f
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[179]))) = d
	dm = m.G0
	ao = dm - 16
	m.G0 = ao
	m.StepsLeft = b - 1
	bp = Fn7001(m, v, ao+12, 28034728, 28034732, 1)
	a = m.M
	b = m.StepsLeft
	bq = -1
	if bp != bq {
		goto aj
	}
	*(*int32)(unsafe.Add(a, _consts[98])) = 44
	br = bq
ak:
	m.G0 = ao + 16
	if br == 0 {
		bs = f
		goto s
	}
	N = f
	goto b
Q:
	H = 0
	ac = a9 - G
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+uint32(_consts[213]))))
	if cP != 0 {
		y = H
		goto d
	}
	cQ = 0
	ad = *(*int32)(unsafe.Add(a, _consts[214]))
	if ad == cQ {
		y = H
		goto d
	}
	ba = *(*int32)(unsafe.Add(a, uint32(ad)))
	if ba == 0 {
		y = H
		goto d
	}
	ae = ba
	af = ad + 4
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	cR = Fn7223(m, G, ae, ac)
	a = m.M
	b = m.StepsLeft
	if cR != 0 {
		goto am
	}
	bb = ae + ac
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(bb))))
	if cS == 61 {
		goto an
	}
am:
	bc = *(*int32)(unsafe.Add(a, uint32(af)))
	if bc != 0 {
		ae = bc
		af = af + 4
		goto al
	}
	y = H
d:
	ag = y
	goto R
an:
	y = bb + 1
	goto d
o:
	m.StepsLeft = b - 1
	cU = Fn7229(m, ah, be)
	a = m.M
	b = m.StepsLeft
	z = ah + cU
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if cV == 0 {
		bg = 0
		*(*int32)(unsafe.Add(a, uint32(J))) = bg
		K = bg
		goto g
	}
	m.StepsLeft = b - 1
	cW = Fn7216(m, z, be)
	a = m.M
	b = m.StepsLeft
	ai = z + cW
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	if cX != 0 {
		cY = 0
		*(*uint8)(unsafe.Add(a, uint32(ai))) = uint8(cY)
		*(*int32)(unsafe.Add(a, uint32(J))) = ai + 1
		K = z
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = 0
	K = z
	goto g
T:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[180]))) = j
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[179]))) = d
	m.StepsLeft = b - 1
	Fn5416(m, I)
	a = m.M
	b = m.StepsLeft
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	N = j
	goto b
Y:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[180]))) = j
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[179]))) = d
	m.StepsLeft = b - 1
	Fn5416(m, I)
	a = m.M
	b = m.StepsLeft
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	bs = j
	goto s
U:
	c5 = 0
	c6 = *(*int32)(unsafe.Add(a, _consts[215]))
	m.StepsLeft = b - 1
	c7 = Fn6991(m, bh, c6, 1, c5)
	a = m.M
	b = m.StepsLeft
	bj = c7
	goto V
W:
	c9 = 0
	da = *(*int32)(unsafe.Add(a, _consts[215]))
	m.StepsLeft = b - 1
	db = Fn6992(m, bk, da, c+264, c9)
	a = m.M
	b = m.StepsLeft
	bm = db
	goto X
Z:
	m.StepsLeft = b - 1
	dd = Fn7229(m, am, bn)
	a = m.M
	b = m.StepsLeft
	A = am + dd
	de = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if de == 0 {
		bo = 0
		*(*int32)(unsafe.Add(a, uint32(L))) = bo
		B = bo
		goto i
	}
	m.StepsLeft = b - 1
	df = Fn7216(m, A, bn)
	a = m.M
	b = m.StepsLeft
	an = A + df
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	if dg != 0 {
		dh = 0
		*(*uint8)(unsafe.Add(a, uint32(an))) = uint8(dh)
		*(*int32)(unsafe.Add(a, uint32(L))) = an + 1
		B = A
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = 0
	B = A
	goto i
aj:
	dn = 0
	do = *(*int32)(unsafe.Add(a, _consts[215]))
	m.StepsLeft = b - 1
	dp = Fn6991(m, bp, do, 1, dn)
	a = m.M
	b = m.StepsLeft
	br = dp
	goto ak
ag:
	bC = bB
	goto ah
ai:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[179]))) = d
	fz = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+203)) = uint8(fz)
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[180]))) = e
	m.StepsLeft = b - 1
	Fn302(m)
	a = m.M
	b = m.StepsLeft
	fA = m.ExcPending
	if fA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[180]))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[179]))) = d
	fB = int32(*(*uint8)(unsafe.Add(a, uint32(c+203))))
	*(*uint8)(unsafe.Add(a, _consts[216])) = uint8(fB)
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[180]))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[179]))) = d
	m.StepsLeft = b - 1
	fC = Fn2801(m, 107)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	fD = Fn2802(m, 108)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	fE = Fn2803(m, 109, 0)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[180]))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[179]))) = d
	O = 11249272
	bF = 0
	m.StepsLeft = b - 1
	Fn2986(m, O, bF)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn2984(m, O, 8555299, 5)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn2984(m, O, 8522308, 16)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn2984(m, O, 8551466, 17)
	a = m.M
	b = m.StepsLeft
	*(*uint8)(unsafe.Add(a, _consts[217])) = uint8(bF)
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[179]))) = d
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[180]))) = e
	fF = *(*int32)(unsafe.Add(a, _consts[218]))
	m.StepsLeft = b - 1
	fG = m.T0[fF].(func(*base.Module) int32)(m)
	a = m.M
	b = m.StepsLeft
	fH = m.ExcPending
	if fH != 0 {
		goto a
	}
	if fG != -1 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[180]))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[179]))) = d
	fI = *(*int32)(unsafe.Add(a, _consts[212]))
	m.StepsLeft = b - 1
	fJ = Fn7176(m, 8572675, 32, 1, fI)
	a = m.M
	b = m.StepsLeft
	fK = m.ExcPending
	if fK != 0 {
		goto a
	}
	goto c
ao:
	if l1 == 0 {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[180]))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[179]))) = d
	m.StepsLeft = b - 1
	fL = Fn3512(m, l1)
	a = m.M
	b = m.StepsLeft
	fM = m.ExcPending
	if fM != 0 {
		goto a
	}
	if fL == 0 {
		goto c
	}
ap:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[180]))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[179]))) = d
	m.StepsLeft = b - 1
	Fn689(m)
	a = m.M
	b = m.StepsLeft
	fN = m.ExcPending
	if fN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[180]))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[179]))) = d
	m.StepsLeft = b - 1
	Fn3503(m)
	a = m.M
	b = m.StepsLeft
	fO = m.ExcPending
	if fO != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[180]))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[179]))) = d
	m.StepsLeft = b - 1
	Fn2994(m)
	a = m.M
	b = m.StepsLeft
	fP = m.ExcPending
	if fP != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[180]))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[179]))) = d
	m.StepsLeft = b - 1
	Fn3502(m)
	a = m.M
	b = m.StepsLeft
	fQ = *(*int32)(unsafe.Add(a, _consts[219]))
	if fQ == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[180]))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[179]))) = d
	fR = 11250896
	aq = 8496179
	ar = 8
	bG = 0
	k = 5381
	h = bG
	C = bG
aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bH = ar + C
	if uint32(bH) < 8 {
		goto ar
	}
	q = 33
	fS = int32(*(*int8)(unsafe.Add(a, uint32(h)+uint32(_consts[220]))))
	fT = int32(*(*int8)(unsafe.Add(a, uint32(h)+uint32(_consts[221]))))
	fU = int32(*(*int8)(unsafe.Add(a, uint32(h)+uint32(_consts[222]))))
	fV = int32(*(*int8)(unsafe.Add(a, uint32(h)+uint32(_consts[223]))))
	fW = int32(*(*int8)(unsafe.Add(a, uint32(h)+uint32(_consts[224]))))
	fX = int32(*(*int8)(unsafe.Add(a, uint32(h)+uint32(_consts[225]))))
	fY = int32(*(*int8)(unsafe.Add(a, uint32(h)+uint32(_consts[226]))))
	fZ = int32(*(*int8)(unsafe.Add(a, uint32(h)+uint32(_consts[227]))))
	k = (((((((k*q+fS)*q+fT)*q+fU)*q+fV)*q+fW)*q+fX)*q+fY)*q + fZ
	h = h + 8
	C = C + -8
	goto aq
j:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[180]))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[179]))) = d
	bT = 0
	m.StepsLeft = b - 1
	bU = Fn185(m, 8419004, 17, 0, bT)
	a = m.M
	b = m.StepsLeft
	if bU != 0 {
		goto as
	}
	bV = bT
at:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[180]))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[179]))) = d
	m.StepsLeft = b - 1
	Fn3532(m, bV)
	a = m.M
	b = m.StepsLeft
	gf = m.ExcPending
	if gf != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[180]))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[179]))) = d
	gg = 11250896
	aA = 8482683
	aB = 4
	bW = 0
	l = 5381
	i = bW
	D = bW
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bX = aB + D
	if uint32(bX) < 8 {
		goto av
	}
	r = 33
	gh = int32(*(*int8)(unsafe.Add(a, uint32(i)+uint32(_consts[228]))))
	gi = int32(*(*int8)(unsafe.Add(a, uint32(i)+uint32(_consts[229]))))
	gj = int32(*(*int8)(unsafe.Add(a, uint32(i)+uint32(_consts[230]))))
	gk = int32(*(*int8)(unsafe.Add(a, uint32(i)+uint32(_consts[231]))))
	gl = int32(*(*int8)(unsafe.Add(a, uint32(i)+uint32(_consts[232]))))
	gm = int32(*(*int8)(unsafe.Add(a, uint32(i)+uint32(_consts[233]))))
	gn = int32(*(*int8)(unsafe.Add(a, uint32(i)+uint32(_consts[234]))))
	gp = int32(*(*int8)(unsafe.Add(a, uint32(i)+uint32(_consts[235]))))
	l = (((((((l*r+gh)*r+gi)*r+gj)*r+gk)*r+gl)*r+gm)*r+gn)*r + gp
	i = i + 8
	D = D + -8
	goto au
aw:
	if az == 0 {
		goto j
	}
	gb = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, _consts[236])) = gb
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[179]))) = d
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[180]))) = e
	bS = 0
	gc = *(*int32)(unsafe.Add(a, _consts[219]))
	m.StepsLeft = b - 1
	gd = Fn3508(m, bS, gc, bS, 1)
	a = m.M
	b = m.StepsLeft
	ge = m.ExcPending
	if ge != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[236])) = 0
	goto j
ar:
	w = aq - C
	switch bH {
	default:
		ax = k
	case 1:
		goto ax
	case 2:
		bM = k
		aw = w
		goto t
	case 3:
		goto ay
	case 4:
		bK = k
		au = w
		goto u
	case 5:
		goto az
	case 6:
		bI = k
		as = w
		goto v
	case 7:
		goto aA
	}
aB:
	bP = *(*int32)(unsafe.Add(a, _consts[237]))
	f7 = *(*int32)(unsafe.Add(a, _consts[238]))
	bQ = bP + (f7|ax)<<2
aC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if bR != -1 {
		goto aD
	}
	az = 0
aE:
	goto aw
w:
	f6 = int32(*(*int8)(unsafe.Add(a, uint32(bO))))
	ax = bN*33 + f6
	goto aB
t:
	f5 = int32(*(*int8)(unsafe.Add(a, uint32(aw))))
	bN = bM*33 + f5
	bO = aw + 1
	goto w
x:
	f4 = int32(*(*int8)(unsafe.Add(a, uint32(av))))
	bM = bL*33 + f4
	aw = av + 1
	goto t
u:
	f3 = int32(*(*int8)(unsafe.Add(a, uint32(au))))
	bL = bK*33 + f3
	av = au + 1
	goto x
y:
	f2 = int32(*(*int8)(unsafe.Add(a, uint32(at))))
	bK = bJ*33 + f2
	au = at + 1
	goto u
v:
	f1 = int32(*(*int8)(unsafe.Add(a, uint32(as))))
	bJ = bI*33 + f1
	at = as + 1
	goto y
aA:
	f0 = int32(*(*int8)(unsafe.Add(a, uint32(h)+uint32(_consts[220]))))
	bI = k*33 + f0
	as = aq - C + 1
	goto v
ax:
	bN = k
	bO = w
	goto w
ay:
	bL = k
	av = w
	goto x
az:
	bJ = k
	at = w
	goto y
aD:
	P = bP + bR
	f8 = *(*int32)(unsafe.Add(a, uint32(P)+16))
	if f8 != ax|-2147483648 {
		goto k
	}
	ay = *(*int32)(unsafe.Add(a, uint32(P)+20))
	if ay == 0 {
		goto k
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	if f9 != ar {
		goto k
	}
	m.StepsLeft = b - 1
	ga = Fn7207(m, ay+16, aq, ar)
	a = m.M
	b = m.StepsLeft
	if ga == 0 {
		az = P
		goto aE
	}
k:
	bQ = P + 12
	goto aC
as:
	bV = bU + 16
	goto at
aF:
	if aJ == 0 {
		goto aG
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(b8)+44)) = 3759
	*(*int32)(unsafe.Add(a, uint32(b8)+48)) = 8555299
aG:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[180]))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[179]))) = d
	gB = 0
	b9 = *(*int32)(unsafe.Add(a, _consts[239]))
	if b9 == gB {
		goto z
	}
	gC = 0
	ca = 8440705
	aK = 1
	m.StepsLeft = b - 1
	gD = Fn2999(m, ca, b9<<(uint(aK)%32))
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[200])) = gD
	gE = *(*int32)(unsafe.Add(a, _consts[239]))
	m.StepsLeft = b - 1
	gF = Fn3000(m, ca, gE<<(uint(aK)%32))
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[199])) = gF
	m.StepsLeft = b - 1
	Fn4777(m, 11253548)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4777(m, 11253092)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4777(m, 11253120)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4777(m, 11253148)
	a = m.M
	b = m.StepsLeft
	aL = *(*int32)(unsafe.Add(a, _consts[172]))
	gG = *(*int32)(unsafe.Add(a, uint32(aL)+8))
	gH = *(*int32)(unsafe.Add(a, uint32(aL)+16))
	gI = *(*int32)(unsafe.Add(a, uint32(aL)+20))
	R = gH
	aM = gI
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aM == 0 {
		goto aI
	}
	gJ = int32(*(*uint8)(unsafe.Add(a, uint32(R+8))))
	if gJ == 0 {
		goto aJ
	}
	cb = *(*int32)(unsafe.Add(a, uint32(R)))
	gK = *(*int32)(unsafe.Add(a, uint32(cb)+44))
	*(*int32)(unsafe.Add(a, uint32(cb)+44)) = gK + 1
aJ:
	R = R + (gG<<(uint(aK)%32)&8 ^ 24)
	aM = aM + -1
	goto aH
av:
	x = aA - D
	switch bX {
	default:
		aH = l
	case 1:
		goto aK
	case 2:
		b2 = l
		aG = x
		goto A
	case 3:
		goto aL
	case 4:
		b0 = l
		aE = x
		goto B
	case 5:
		goto aM
	case 6:
		bY = l
		aC = x
		goto C
	case 7:
		goto aN
	}
aO:
	b5 = *(*int32)(unsafe.Add(a, _consts[237]))
	gx = *(*int32)(unsafe.Add(a, _consts[238]))
	b6 = b5 + (gx|aH)<<2
aP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	if b7 != -1 {
		goto aQ
	}
	aJ = 0
aR:
	goto aF
D:
	gw = int32(*(*int8)(unsafe.Add(a, uint32(b4))))
	aH = b3*33 + gw
	goto aO
A:
	gv = int32(*(*int8)(unsafe.Add(a, uint32(aG))))
	b3 = b2*33 + gv
	b4 = aG + 1
	goto D
E:
	gu = int32(*(*int8)(unsafe.Add(a, uint32(aF))))
	b2 = b1*33 + gu
	aG = aF + 1
	goto A
B:
	gt = int32(*(*int8)(unsafe.Add(a, uint32(aE))))
	b1 = b0*33 + gt
	aF = aE + 1
	goto E
F:
	gs = int32(*(*int8)(unsafe.Add(a, uint32(aD))))
	b0 = bZ*33 + gs
	aE = aD + 1
	goto B
C:
	gr = int32(*(*int8)(unsafe.Add(a, uint32(aC))))
	bZ = bY*33 + gr
	aD = aC + 1
	goto F
aN:
	gq = int32(*(*int8)(unsafe.Add(a, uint32(i)+uint32(_consts[228]))))
	bY = l*33 + gq
	aC = aA - D + 1
	goto C
aK:
	b3 = l
	b4 = x
	goto D
aL:
	b1 = l
	aF = x
	goto E
aM:
	bZ = l
	aD = x
	goto F
aQ:
	Q = b5 + b7
	gy = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	if gy != aH|-2147483648 {
		goto l
	}
	aI = *(*int32)(unsafe.Add(a, uint32(Q)+20))
	if aI == 0 {
		goto l
	}
	gz = *(*int32)(unsafe.Add(a, uint32(aI)+12))
	if gz != aB {
		goto l
	}
	m.StepsLeft = b - 1
	gA = Fn7207(m, aI+16, aA, aB)
	a = m.M
	b = m.StepsLeft
	if gA == 0 {
		aJ = Q
		goto aR
	}
l:
	b6 = Q + 12
	goto aP
aS:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[180]))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[179]))) = d
	m.StepsLeft = b - 1
	Fn3002(m)
	a = m.M
	b = m.StepsLeft
	gR = m.ExcPending
	if gR != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[180]))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[179]))) = d
	gS = 0
	gT = m.G0
	g = gT - 32
	m.G0 = g
	gU = *(*int32)(unsafe.Add(a, _consts[240]))
	aO = base.B2i32(gU != gS)
	*(*uint8)(unsafe.Add(a, uint32(g)+15)) = uint8(aO)
	gV = *(*int32)(unsafe.Add(a, _consts[241]))
	if gV == 1425 {
		aP = aO
		goto aT
	}
	cg = aO | 2
	*(*uint8)(unsafe.Add(a, uint32(g)+15)) = uint8(cg)
	aP = cg
aT:
	gW = *(*int32)(unsafe.Add(a, _consts[242]))
	if gW == 1426 {
		aQ = aP
		goto aU
	}
	ch = aP | 4
	*(*uint8)(unsafe.Add(a, uint32(g)+15)) = uint8(ch)
	aQ = ch
aU:
	gX = 0
	gY = *(*int32)(unsafe.Add(a, _consts[243]))
	if gY == gX {
		cj = aQ
		goto aV
	}
	ci = aQ | 8
	*(*uint8)(unsafe.Add(a, uint32(g)+15)) = uint8(ci)
	cj = ci
aV:
	gZ = 0
	g0 = *(*int32)(unsafe.Add(a, _consts[244]))
	if g0 == gZ {
		goto aW
	}
	g1 = cj | 16
	*(*uint8)(unsafe.Add(a, uint32(g)+15)) = uint8(g1)
aW:
	m.StepsLeft = b - 1
	Fn2984(m, 11249272, g+15, 1)
	a = m.M
	b = m.StepsLeft
	T = 0
aX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*uint16)(unsafe.Add(a, uint32(g)+16)) = uint16(T)
	if base.I32_extend16_s(T) < 256 {
		goto aY
	}
	ck = g + 16
	m.StepsLeft = b - 1
	Fn2985(m, ck, 11249272)
	a = m.M
	b = m.StepsLeft
	F = -32
	aR = ck
aZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if F == 0 {
		goto a0
	}
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(aR))))
	g2 = int32(*(*uint8)(unsafe.Add(a, uint32(cl&15)+uint32(_consts[245]))))
	*(*uint8)(unsafe.Add(a, uint32(F)+uint32(_consts[246]))) = uint8(g2)
	g3 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(cl)>>4))+uint32(_consts[245]))))
	*(*uint8)(unsafe.Add(a, uint32(F)+uint32(_consts[247]))) = uint8(g3)
	F = F + 2
	aR = aR + 1
	goto aZ
z:
	goto aS
aI:
	cc = *(*int32)(unsafe.Add(a, _consts[248]))
	cd = *(*int32)(unsafe.Add(a, uint32(cc)+16))
	gL = *(*int32)(unsafe.Add(a, uint32(cc)+20))
	E = cd
a1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if E == cd+gL*24 {
		goto z
	}
	gM = int32(*(*uint8)(unsafe.Add(a, uint32(E)+8)))
	if gM == 0 {
		goto G
	}
	ce = *(*int32)(unsafe.Add(a, uint32(E)))
	gN = *(*int32)(unsafe.Add(a, uint32(ce)+60))
	gO = *(*int32)(unsafe.Add(a, uint32(ce)+56))
	S = gO
	aN = gN * 24
a2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aN == 0 {
		goto G
	}
	gP = int32(*(*uint8)(unsafe.Add(a, uint32(S+8))))
	if gP == 0 {
		goto a3
	}
	cf = *(*int32)(unsafe.Add(a, uint32(S)))
	gQ = *(*int32)(unsafe.Add(a, uint32(cf)+44))
	*(*int32)(unsafe.Add(a, uint32(cf)+44)) = gQ + 1
a3:
	S = S + 24
	aN = aN + -24
	goto a2
G:
	E = E + 24
	goto a1
a4:
	g7 = 1
	*(*uint8)(unsafe.Add(a, _consts[184])) = uint8(g7)
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[179]))) = d
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[180]))) = e
	m.StepsLeft = b - 1
	g8 = Fn5326(m)
	a = m.M
	b = m.StepsLeft
	g9 = m.ExcPending
	if g9 != 0 {
		goto a
	}
	if g8 != 0 {
		goto c
	}
	ha = 256
	hb = *(*int32)(unsafe.Add(a, _consts[249]))
	*(*int32)(unsafe.Add(a, _consts[249])) = c + 32
	cm = c + 32
	cn = c + 24
	if cn == 0 {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(cm)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(cm))) = cn
	n = hb
	o = e
	co = 0
	goto m
aY:
	m.StepsLeft = b - 1
	g5 = Fn4780(m, T&255)
	a = m.M
	b = m.StepsLeft
	if g5 == 0 {
		goto a6
	}
	m.StepsLeft = b - 1
	Fn2984(m, 11249272, g+16, 2)
	a = m.M
	b = m.StepsLeft
a6:
	g6 = int32(*(*uint16)(unsafe.Add(a, uint32(g)+16)))
	T = g6 + 1
	goto aX
a0:
	g4 = 1
	*(*uint8)(unsafe.Add(a, _consts[250])) = uint8(g4)
	m.G0 = g + 32
	goto a4
a5:
	base.Wasm_trap_unreachable()
	for {
	}
p:
	*(*int32)(unsafe.Add(a, _consts[249])) = n
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[179]))) = n
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[180]))) = o
	m.StepsLeft = b - 1
	Fn259(m)
	a = m.M
	b = m.StepsLeft
	hi = m.ExcPending
	if hi != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[180]))) = o
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[179]))) = n
	m.StepsLeft = b - 1
	Fn2791(m)
	a = m.M
	b = m.StepsLeft
	hj = m.ExcPending
	if hj != 0 {
		goto a
	}
	hk = 1
	*(*uint8)(unsafe.Add(a, _consts[178])) = uint8(hk)
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[179]))) = n
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[180]))) = o
	m.StepsLeft = b - 1
	Fn6853(m)
	a = m.M
	b = m.StepsLeft
	hl = m.ExcPending
	if hl != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[180]))) = o
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[179]))) = n
	m.StepsLeft = b - 1
	Fn5433(m, 1, 0)
	a = m.M
	b = m.StepsLeft
	hm = m.ExcPending
	if hm != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[180]))) = o
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[179]))) = n
	m.StepsLeft = b - 1
	Fn258(m)
	a = m.M
	b = m.StepsLeft
	hn = m.ExcPending
	if hn != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[180]))) = o
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[179]))) = n
	ho = 0
	hp = *(*int32)(unsafe.Add(a, _consts[251]))
	*(*int32)(unsafe.Add(a, _consts[252])) = hp
	hq = 0
	hr = *(*int32)(unsafe.Add(a, _consts[253]))
	*(*int32)(unsafe.Add(a, _consts[0])) = hr
	hs = 0
	ht = *(*int32)(unsafe.Add(a, _consts[254]))
	*(*int32)(unsafe.Add(a, _consts[255])) = ht
	aX = cq
	goto e
af:
	U = U + 1
	goto ad
ab:
	cr = int32(hz)
	m.G0 = c
	cs = *(*int32)(unsafe.Add(a, uint32(cr+4)))
	aV = *(*int32)(unsafe.Add(a, uint32(cr)))
	ct = c + 24
	cu = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	if cu == 0 {
		goto H
	}
	if ct == 0 {
		goto H
	}
	hv = *(*int32)(unsafe.Add(a, uint32(aV)))
	if hv == ct {
		goto a7
	}
	aW = 0
a8:
	if aW != 0 {
		hw = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[180])))
		hx = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[179])))
		aZ = aW
		d = hx
		f = hw
		a0 = cs
		goto I
	}
	m.StepsLeft = b - 1
	Fn6904(m, aV, cs)
	a = m.M
	b = m.StepsLeft
	hy = m.ExcPending
	if hy != 0 {
		goto ac
	}
	base.Wasm_trap_unreachable()
	for {
	}
H:
	base.Wasm_trap_unreachable()
	for {
	}
a7:
	aW = cu
	goto a8
}
func Fn7236(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var eR, au, bR, bS, bT, bU, bV, bW, eS, bX, aM, l, bY, bZ, b0, b1 int32
	var b2, eT, eU, b3, B, Q, p, b4, av, aw, b5, b6, ad, b7, ax, aN int32
	var b8, eV, C, b9, ca, ae, cb, af, aO, cc, aP, aQ, cd, aR, ce, ay int32
	var cf, eW, aS, eX, eY, aT, aU, eZ, aV, v, h, cg, ch, az, e0, aA int32
	var e1, ci, cj, ag, aB, ck, cl, cm, cn, co, D, ah, aW, ai, cp, cq int32
	var cr, q, e2, E, cs, ct, aj, cu, cv, cw, cx, cy, F, aX, aY, aZ int32
	var cz, e3, a0, a1, a2, a3, a4, cA, a5, a6, a7, a8, a9, cB, cC, e4 int32
	var ba, bb, cD, cE, cF, ak, al, cG, e5, aC, e6, cH, e7, bc, bd, be int32
	var k, i, e8, am, aD, cI, cJ, cK, cL, cM, G, an, bf, ao, cN, cO int32
	var e, ap, R, aE, cP, cQ, e9, cR, cS, cT, fa, bg, cU, cV, fb, fc int32
	var fd, fe, bh, cW, bi, cX, cY, cZ, c0, A, ff, c1, c2, c3, fg, fh int32
	var S, c4, fi, c5, T, fj, c6, c7, y, fk, c8, c9, da, db, dc, dd int32
	var aF, H, de, df, dg, U, fl, fm, V, I, fn, dh, W, di, dj, dk int32
	var bj, aG, dl, dm, fo, fp, fq, dn, do, dp, X, bk, dq, n, g, fr int32
	var fs, bl, ft, fu, d, Y, dr, ds, dt, fv, du, fw, fx, o, dv, dw int32
	var dx, dy, dz, dA, dB, dC, dD, fy, fz, fA, dE, dF, fB, fC, dG, dH int32
	var fD, fE, J, bm, dI, fF, aH, dJ, fG, aI, fH, dK, dL, dM, dN, dO int32
	var dP, w, fI, fJ, bn, dQ, fK, z, bo, dR, dS, dT, fL, bp, dU, dV int32
	var Z, bq, dW, dX, dY, fM, br, K, fN, dZ, d0, d1, bs, bt, bu, bv int32
	var d2, fO, bw, d3, d4, fP, fQ, d5, d6, bx, j, c, aJ, fR, fS, fT int32
	var d7, fU, fV, fW, aK, aq, d8, L, by, fX, fY, ar, d9, ea, eb, ec int32
	var ed, N, as, bz, at, ee, ef, r, eg, eh, fZ, f0, f1, f2, bA, bB int32
	var ei, f3, s, ej, ek, bC, el, em, en, f4, bD, eo, ep, aa, bE, eq int32
	var er, es, f5, bF, O, f6, et, eu, ev, t, ew, ex, f7, ey, f8, bG int32
	var bH, ab, ez, eA, f9, f, bI, eB, eC, eD, ga, bJ, eE, eF, ac, bK int32
	var eG, eH, gb, P, bL, gc, eI, eJ, eK, u, eL, eM, gd, ge, bM, bN int32
	var eN, eO, gf, bO, bP, eP, aL, eQ, gg, bQ, gh, x int32
	var gi, gj int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = eS, eT, eX, e1, e6, fa, fb, fp, fr, fy, fB, fO, fS, fV, fX, f0
	_ = gh
	eR = m.G0
	au = eR - 16
	m.G0 = au
	bR = *(*int32)(unsafe.Add(a, _consts[256]))
	if bR != 0 {
		B = bR
		goto L
	}
	bS = *(*int32)(unsafe.Add(a, _consts[257]))
	if bS != 0 {
		bW = bS
		goto M
	}
	bT = 0
	bU = 65536
	*(*int32)(unsafe.Add(a, _consts[258])) = bU
	*(*int64)(unsafe.Add(a, _consts[259])) = -1
	*(*int32)(unsafe.Add(a, _consts[260])) = bU
	bV = (au+8)&-16 ^ 1431655768
	*(*int32)(unsafe.Add(a, _consts[257])) = bV
	*(*int32)(unsafe.Add(a, _consts[261])) = bT
	*(*int32)(unsafe.Add(a, _consts[262])) = bT
	bW = bV
M:
	eS = 0
	bX = 28037648
	*(*int32)(unsafe.Add(a, _consts[263])) = bX
	*(*int32)(unsafe.Add(a, _consts[264])) = bX
	*(*int32)(unsafe.Add(a, _consts[265])) = bW
	*(*int32)(unsafe.Add(a, _consts[266])) = -1
	aM = 11760
	*(*int32)(unsafe.Add(a, _consts[267])) = aM
	*(*int32)(unsafe.Add(a, _consts[268])) = aM
	*(*int32)(unsafe.Add(a, _consts[269])) = aM
	l = -256
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bY = l + 28037452
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[270]))) = bY
	bZ = l + 28037444
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[271]))) = bZ
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[272]))) = bZ
	b0 = l + 28037460
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[273]))) = b0
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[274]))) = bY
	b1 = l + 28037468
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[275]))) = b1
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[276]))) = b0
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[277]))) = b1
	b2 = l + 32
	if b2 != 0 {
		l = b2
		goto N
	}
	*(*int32)(unsafe.Add(a, _consts[278])) = 56
	eT = 0
	eU = *(*int32)(unsafe.Add(a, _consts[279]))
	*(*int32)(unsafe.Add(a, _consts[280])) = eU
	b3 = 28037656
	*(*int32)(unsafe.Add(a, _consts[256])) = b3
	*(*int32)(unsafe.Add(a, _consts[281])) = 11696
	*(*int32)(unsafe.Add(a, _consts[282])) = 11697
	B = b3
L:
	if 236 < uint32(l0) {
		goto O
	}
	Q = *(*int32)(unsafe.Add(a, _consts[283]))
	if uint32(l0) < 11 {
		goto P
	}
	p = (l0 + 19) & 496
Q:
	b4 = 3
	av = int32(uint32(p) >> (uint(b4) % 32))
	aw = int32(uint32(Q) >> (uint(av) % 32))
	if aw&b4 == 0 {
		goto R
	}
	b5 = 1
	b6 = aw&b5 | av ^ b5
	ad = b6 << 3
	b7 = ad + 28037188
	ax = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[284])))
	aN = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	if b7 != aN {
		goto S
	}
	*(*int32)(unsafe.Add(a, _consts[283])) = Q & base.I32_rotl(int32(-2), b6)
T:
	*(*int32)(unsafe.Add(a, uint32(ax)+4)) = ad | 3
	b8 = ax + ad
	eV = *(*int32)(unsafe.Add(a, uint32(b8)+4))
	*(*int32)(unsafe.Add(a, uint32(b8)+4)) = eV | 1
	x = ax + 8
a:
	m.G0 = au + 16
	m.StepsLeft = b
	return x
l:
	if ag == 0 {
		goto h
	}
	eL = *(*int32)(unsafe.Add(a, uint32(h)+28))
	eM = eL << 2
	gd = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[271])))
	if h != gd {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[271]))) = u
	if u != 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, _consts[285])) = aT & base.I32_rotl(int32(-2), eL)
h:
	if 15 < uint32(v) {
		goto V
	}
	eN = v | p
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = eN | 3
	eO = h + eN
	gf = *(*int32)(unsafe.Add(a, uint32(eO)+4))
	*(*int32)(unsafe.Add(a, uint32(eO)+4)) = gf | 1
W:
	x = h + 8
	goto a
m:
	if am == 0 {
		ab = E
		goto i
	}
	ew = *(*int32)(unsafe.Add(a, uint32(i)+28))
	ex = ew << 2
	f7 = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[271])))
	if i != f7 {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[271]))) = t
	if t != 0 {
		goto p
	}
	ey = E & base.I32_rotl(int32(-2), ew)
	*(*int32)(unsafe.Add(a, _consts[285])) = ey
	ab = ey
i:
	if 15 < uint32(k) {
		goto Y
	}
	ez = k | q
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = ez | 3
	eA = i + ez
	f9 = *(*int32)(unsafe.Add(a, uint32(eA)+4))
	*(*int32)(unsafe.Add(a, uint32(eA)+4)) = f9 | 1
j:
	x = i + 8
	goto a
Z:
	*(*int32)(unsafe.Add(a, uint32(J))) = g
	fQ = *(*int32)(unsafe.Add(a, uint32(J)+4))
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = fQ + n
	d5 = -8
	d6 = 15
	bx = g + (d5-g)&d6
	*(*int32)(unsafe.Add(a, uint32(bx)+4)) = e | 3
	j = bm + (d5-bm)&d6
	c = bx + e
	aJ = j - c
	fR = *(*int32)(unsafe.Add(a, _consts[256]))
	if j != fR {
		goto aa
	}
	fS = 0
	*(*int32)(unsafe.Add(a, _consts[256])) = c
	fT = *(*int32)(unsafe.Add(a, _consts[281]))
	d7 = fT + aJ
	*(*int32)(unsafe.Add(a, _consts[281])) = d7
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = d7 | 1
g:
	x = bx + 8
	goto a
d:
	fP = 0
	*(*int32)(unsafe.Add(a, _consts[98])) = 48
	x = fP
	goto a
e:
	fr = 0
	fs = *(*int32)(unsafe.Add(a, _consts[269]))
	bl = fs + n
	*(*int32)(unsafe.Add(a, _consts[269])) = bl
	ft = *(*int32)(unsafe.Add(a, _consts[268]))
	if uint32(bl) <= uint32(ft) {
		goto ab
	}
	*(*int32)(unsafe.Add(a, _consts[268])) = bl
ab:
	fu = 0
	d = *(*int32)(unsafe.Add(a, _consts[256]))
	if d == fu {
		goto ac
	}
	Y = 28037596
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dr = *(*int32)(unsafe.Add(a, uint32(Y)))
	ds = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	if g == dr+ds {
		goto ae
	}
	dt = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	if dt != 0 {
		Y = dt
		goto ad
	}
n:
	fE = *(*int32)(unsafe.Add(a, _consts[264]))
	if uint32(fE) <= uint32(g) {
		goto af
	}
	*(*int32)(unsafe.Add(a, _consts[264])) = g
af:
	J = 28037596
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bm = *(*int32)(unsafe.Add(a, uint32(J)))
	if bm == g+n {
		goto ah
	}
	dI = *(*int32)(unsafe.Add(a, uint32(J)+8))
	if dI != 0 {
		J = dI
		goto ag
	}
ai:
	aH = 28037596
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(aH)))
	if uint32(d) < uint32(dJ) {
		goto ak
	}
	fG = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	aI = dJ + fG
	if uint32(d) < uint32(aI) {
		goto al
	}
ak:
	fH = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	aH = fH
	goto aj
q:
	if 2147483646 < uint32(A) {
		goto d
	}
	if A != 0 {
		goto am
	}
	X = base.MemorySize(m) * 65536
r:
	bk = base.MemorySize(m) * 65536
	if X == -1 {
		goto d
	}
	if bk == -1 {
		goto d
	}
	if uint32(bk) <= uint32(X) {
		goto d
	}
	dq = bk - X
	if uint32(dq) <= uint32(e+56) {
		goto d
	}
	n = dq
	g = X
	goto e
b:
	fp = 0
	fq = *(*int32)(unsafe.Add(a, _consts[262]))
	*(*int32)(unsafe.Add(a, _consts[262])) = fq | 4
	goto q
an:
	if U != -1 {
		n = H
		g = U
		goto e
	}
	goto b
ao:
	t = 0
	goto m
ap:
	u = 0
	goto l
c:
	ap = *(*int32)(unsafe.Add(a, _consts[286]))
	if uint32(ap) < uint32(e) {
		goto aq
	}
	R = *(*int32)(unsafe.Add(a, _consts[287]))
	aE = ap - e
	if uint32(aE) < 16 {
		goto ar
	}
	cP = R + e
	*(*int32)(unsafe.Add(a, uint32(cP)+4)) = aE | 1
	*(*int32)(unsafe.Add(a, uint32(R+ap))) = aE
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = e | 3
	cS = aE
	cT = cP
as:
	fa = 0
	*(*int32)(unsafe.Add(a, _consts[286])) = cS
	*(*int32)(unsafe.Add(a, _consts[287])) = cT
	x = R + 8
	goto a
O:
	if 4294967231 < uint32(l0) {
		e = -1
		goto c
	}
	cr = l0 + 19
	q = cr & -16
	e2 = 0
	E = *(*int32)(unsafe.Add(a, _consts[285]))
	if E == e2 {
		e = q
		goto c
	}
	if 16777196 < uint32(l0) {
		aj = 31
		goto at
	}
	cs = base.I32_clz(int32(uint32(cr) >> 8))
	ct = 1
	aj = int32(uint32(q)>>(uint(38-cs)%32))&ct - cs<<(uint(ct)%32) + 62
at:
	cu = 0 - q
	cv = *(*int32)(unsafe.Add(a, uint32(aj<<2)+uint32(_consts[271])))
	if cv != 0 {
		goto au
	}
	cw = 0
	a6 = cw
	a7 = cu
	a8 = cw
av:
	if a6|a8 != 0 {
		ba = a6
		bb = a8
		goto aw
	}
	a9 = 0
	cB = int32(2) << (uint(aj) % 32)
	cC = int32(int64(cB)|int64(a9-cB)) & E
	if cC == a9 {
		e = q
		goto c
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(base.I32_ctz(cC)<<2)+uint32(_consts[271])))
	ba = e4
	bb = a9
aw:
	if ba == 0 {
		k = a7
		i = bb
		goto ax
	}
	cD = ba
	cE = a7
	cF = bb
ay:
	ak = cD
	al = cE
	cG = cF
az:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	aC = e5&-8 - q
	e6 = base.B2i32(uint32(aC) < uint32(al))
	cH = *(*int32)(unsafe.Add(a, uint32(ak)+16))
	if cH != 0 {
		bc = cH
		goto aA
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(ak)+20))
	bc = e7
aA:
	if uint32(aC) < uint32(al) {
		goto aB
	}
	bd = al
aC:
	if uint32(aC) < uint32(al) {
		goto aD
	}
	be = cG
aE:
	if bc != 0 {
		ak = bc
		al = bd
		cG = be
		goto az
	}
	k = bd
	i = be
ax:
	if i == 0 {
		e = q
		goto c
	}
	e8 = *(*int32)(unsafe.Add(a, _consts[286]))
	if uint32(e8-q) <= uint32(k) {
		e = q
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(i)+24))
	aD = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if aD == i {
		goto aF
	}
	cI = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(cI)+12)) = aD
	*(*int32)(unsafe.Add(a, uint32(aD)+8)) = cI
	t = aD
	goto m
R:
	C = *(*int32)(unsafe.Add(a, _consts[286]))
	if uint32(p) <= uint32(C) {
		e = p
		goto c
	}
	if aw == 0 {
		goto aG
	}
	b9 = int32(2) << (uint(av) % 32)
	ca = base.I32_ctz(aw << (uint(av) % 32) & int32(int64(b9)|int64(0-b9)))
	ae = ca << 3
	cb = ae + 28037188
	af = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[284])))
	aO = *(*int32)(unsafe.Add(a, uint32(af)+8))
	if cb != aO {
		goto aH
	}
	cc = Q & base.I32_rotl(int32(-2), ca)
	*(*int32)(unsafe.Add(a, _consts[283])) = cc
	aP = cc
aI:
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = p | 3
	aQ = ae - p
	*(*int32)(unsafe.Add(a, uint32(af+ae))) = aQ
	cd = af + p
	*(*int32)(unsafe.Add(a, uint32(cd)+4)) = aQ | 1
	if C == 0 {
		goto aJ
	}
	aR = C & -8
	ce = aR + 28037188
	ay = *(*int32)(unsafe.Add(a, _consts[287]))
	cf = int32(1) << (uint(int32(uint32(C)>>3)) % 32)
	if aP&cf != 0 {
		goto aK
	}
	*(*int32)(unsafe.Add(a, _consts[283])) = int32(int64(aP) | int64(cf))
	aS = ce
aL:
	*(*int32)(unsafe.Add(a, uint32(aS)+12)) = ay
	*(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[284]))) = ay
	*(*int32)(unsafe.Add(a, uint32(ay)+12)) = ce
	*(*int32)(unsafe.Add(a, uint32(ay)+8)) = aS
aJ:
	eX = 0
	*(*int32)(unsafe.Add(a, _consts[287])) = cd
	*(*int32)(unsafe.Add(a, _consts[286])) = aQ
	x = af + 8
	goto a
P:
	p = 16
	goto Q
S:
	*(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[284]))) = aN
	*(*int32)(unsafe.Add(a, uint32(aN)+12)) = b7
	goto T
aG:
	eY = 0
	aT = *(*int32)(unsafe.Add(a, _consts[285]))
	if aT == eY {
		e = p
		goto c
	}
	aU = *(*int32)(unsafe.Add(a, uint32(base.I32_ctz(aT)<<2)+uint32(_consts[271])))
	eZ = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	aV = aU
	v = eZ&-8 - p
	h = aU
aM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cg = *(*int32)(unsafe.Add(a, uint32(aV)+16))
	if cg != 0 {
		az = cg
		goto aN
	}
	ch = *(*int32)(unsafe.Add(a, uint32(aV)+20))
	if ch == 0 {
		goto aO
	}
	az = ch
aN:
	e0 = *(*int32)(unsafe.Add(a, uint32(az)+4))
	aA = e0&-8 - p
	e1 = base.B2i32(uint32(aA) < uint32(v))
	if uint32(aA) < uint32(v) {
		goto aP
	}
	ci = v
aQ:
	if uint32(aA) < uint32(v) {
		goto aR
	}
	cj = h
aS:
	aV = az
	v = ci
	h = cj
	goto aM
aH:
	*(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[284]))) = aO
	*(*int32)(unsafe.Add(a, uint32(aO)+12)) = cb
	aP = Q
	goto aI
aK:
	eW = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[284])))
	aS = eW
	goto aL
aO:
	ag = *(*int32)(unsafe.Add(a, uint32(h)+24))
	aB = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if aB == h {
		goto aT
	}
	ck = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(ck)+12)) = aB
	*(*int32)(unsafe.Add(a, uint32(aB)+8)) = ck
	u = aB
	goto l
aP:
	ci = aA
	goto aQ
aR:
	cj = az
	goto aS
aT:
	cl = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if cl == 0 {
		goto aU
	}
	cn = cl
	co = h + 20
aV:
	ah = cn
	ai = co
	D = ah
	aW = ai
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cp = *(*int32)(unsafe.Add(a, uint32(D)+20))
	if cp != 0 {
		ah = cp
		ai = D + 20
		D = ah
		aW = ai
		goto s
	}
	cq = *(*int32)(unsafe.Add(a, uint32(D)+16))
	if cq != 0 {
		ah = cq
		ai = D + 16
		D = ah
		aW = ai
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = 0
	u = D
	goto l
aU:
	cm = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if cm == 0 {
		goto ap
	}
	cn = cm
	co = h + 16
	goto aV
au:
	cx = 0
	if aj == 31 {
		goto aW
	}
	cy = 25 - int32(uint32(aj)>>1)
aX:
	F = cv
	aX = cx
	aY = cu
	aZ = q << (uint(cy) % 32)
	cz = 0
aY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(F)+4))
	a0 = e3&-8 - q
	if uint32(aY) <= uint32(a0) {
		a1 = aY
		a2 = cz
		goto t
	}
	if a0 != 0 {
		a1 = a0
		a2 = F
		goto t
	}
	cD = F
	cE = 0
	cF = F
	goto ay
aW:
	cy = cx
	goto aX
aZ:
	a6 = a5
	a7 = a1
	a8 = a2
	goto av
t:
	a3 = *(*int32)(unsafe.Add(a, uint32(F)+20))
	a4 = *(*int32)(unsafe.Add(a, uint32(F+int32(uint32(aZ)>>29)&4)+16))
	if a3 == a4 {
		goto a0
	}
	cA = a3
a1:
	if a3 != 0 {
		goto a2
	}
	a5 = aX
a3:
	if a4 != 0 {
		F = a4
		aX = a5
		aY = a1
		aZ = aZ << 1
		cz = a2
		goto aY
	}
	goto aZ
a0:
	cA = aX
	goto a1
a2:
	a5 = cA
	goto a3
aB:
	bd = aC
	goto aC
aD:
	be = ak
	goto aE
aF:
	cJ = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if cJ == 0 {
		goto a4
	}
	cL = cJ
	cM = i + 20
a5:
	an = cL
	ao = cM
	G = an
	bf = ao
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cN = *(*int32)(unsafe.Add(a, uint32(G)+20))
	if cN != 0 {
		an = cN
		ao = G + 20
		G = an
		bf = ao
		goto u
	}
	cO = *(*int32)(unsafe.Add(a, uint32(G)+16))
	if cO != 0 {
		an = cO
		ao = G + 16
		G = an
		bf = ao
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = 0
	t = G
	goto m
a4:
	cK = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if cK == 0 {
		goto ao
	}
	cL = cK
	cM = i + 16
	goto a5
aq:
	bg = *(*int32)(unsafe.Add(a, _consts[281]))
	if uint32(bg) <= uint32(e) {
		goto a6
	}
	cU = B + e
	cV = bg - e
	*(*int32)(unsafe.Add(a, uint32(cU)+4)) = cV | 1
	fb = 0
	*(*int32)(unsafe.Add(a, _consts[256])) = cU
	*(*int32)(unsafe.Add(a, _consts[281])) = cV
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = e | 3
	x = B + 8
	goto a
ar:
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = ap | 3
	cQ = R + ap
	e9 = *(*int32)(unsafe.Add(a, uint32(cQ)+4))
	*(*int32)(unsafe.Add(a, uint32(cQ)+4)) = e9 | 1
	cR = 0
	cS = cR
	cT = cR
	goto as
a6:
	fc = 0
	fd = *(*int32)(unsafe.Add(a, _consts[257]))
	if fd == fc {
		goto a7
	}
	fe = *(*int32)(unsafe.Add(a, _consts[258]))
	bi = fe
a8:
	cX = 0
	cY = e + 71
	cZ = bi + cY
	c0 = cX - bi
	A = cZ & c0
	if uint32(e) < uint32(A) {
		goto a9
	}
	*(*int32)(unsafe.Add(a, _consts[98])) = 48
	x = cX
	goto a
a7:
	bh = 65536
	cW = 0
	*(*int32)(unsafe.Add(a, _consts[258])) = bh
	*(*int64)(unsafe.Add(a, _consts[259])) = -1
	*(*int32)(unsafe.Add(a, _consts[260])) = bh
	*(*int32)(unsafe.Add(a, _consts[257])) = (au+12)&-16 ^ 1431655768
	*(*int32)(unsafe.Add(a, _consts[261])) = cW
	*(*int32)(unsafe.Add(a, _consts[262])) = cW
	bi = bh
	goto a8
a9:
	ff = 0
	c1 = *(*int32)(unsafe.Add(a, _consts[288]))
	if c1 == ff {
		goto v
	}
	c2 = *(*int32)(unsafe.Add(a, _consts[269]))
	c3 = c2 + A
	if uint32(c3) <= uint32(c2) {
		goto ba
	}
	if uint32(c3) <= uint32(c1) {
		goto v
	}
ba:
	fg = 0
	*(*int32)(unsafe.Add(a, _consts[98])) = 48
	x = fg
	goto a
v:
	fh = int32(*(*uint8)(unsafe.Add(a, _consts[262])))
	if fh&4 != 0 {
		goto q
	}
	if B == 0 {
		goto bb
	}
	S = 28037596
bc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(S)))
	if uint32(B) < uint32(c4) {
		goto bd
	}
	fi = *(*int32)(unsafe.Add(a, uint32(S)+4))
	if uint32(B) < uint32(c4+fi) {
		goto be
	}
bd:
	c5 = *(*int32)(unsafe.Add(a, uint32(S)+8))
	if c5 != 0 {
		S = c5
		goto bc
	}
bb:
	T = base.MemorySize(m) * 65536
	if T == -1 {
		goto b
	}
	fj = 0
	c6 = *(*int32)(unsafe.Add(a, _consts[260]))
	c7 = c6 + -1
	if c7&T == fj {
		y = A
		goto bf
	}
	y = A - T + (c7+T)&(0-c6)
bf:
	if uint32(y) <= uint32(e) {
		goto b
	}
	if 2147483646 < uint32(y) {
		goto b
	}
	fk = 0
	c8 = *(*int32)(unsafe.Add(a, _consts[288]))
	if c8 == fk {
		goto bg
	}
	c9 = *(*int32)(unsafe.Add(a, _consts[269]))
	da = c9 + y
	if uint32(da) <= uint32(c9) {
		goto b
	}
	if uint32(c8) < uint32(da) {
		goto b
	}
bg:
	if y != 0 {
		goto bh
	}
	aF = base.MemorySize(m) * 65536
w:
	if aF != T {
		V = aF
		I = y
		goto x
	}
	n = y
	g = T
	goto e
x:
	if uint32(e+72) <= uint32(I) {
		goto y
	}
	if V == -1 {
		goto y
	}
	fn = 0
	dh = *(*int32)(unsafe.Add(a, _consts[258]))
	W = (cY - I + dh) & (fn - dh)
	if uint32(W) <= 2147483646 {
		goto bi
	}
	n = I
	g = V
	goto e
be:
	H = (cZ - bg) & c0
	if 2147483646 < uint32(H) {
		goto b
	}
	if H != 0 {
		goto bj
	}
	U = base.MemorySize(m) * 65536
z:
	fl = *(*int32)(unsafe.Add(a, uint32(S)))
	fm = *(*int32)(unsafe.Add(a, uint32(S)+4))
	if U == fl+fm {
		goto an
	}
	V = U
	I = H
	goto x
bh:
	db = 65536
	dc = base.I32_div_u_s(y, db)
	if y-dc*db != 0 {
		goto A
	}
	if y <= -1 {
		goto A
	}
	dd = base.MemoryGrow(m, dc)
	a = m.M
	if dd != -1 {
		goto bk
	}
	*(*int32)(unsafe.Add(a, _consts[98])) = 48
	aF = -1
	goto w
A:
	m.StepsLeft = b - 1
	Fn6983(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bk:
	aF = dd * 65536
	goto w
bj:
	de = 65536
	df = base.I32_div_u_s(H, de)
	if H-df*de != 0 {
		goto B
	}
	if H <= -1 {
		goto B
	}
	dg = base.MemoryGrow(m, df)
	a = m.M
	if dg != -1 {
		goto bl
	}
	*(*int32)(unsafe.Add(a, _consts[98])) = 48
	U = -1
	goto z
B:
	m.StepsLeft = b - 1
	Fn6983(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bl:
	U = dg * 65536
	goto z
y:
	if V != -1 {
		n = I
		g = V
		goto e
	}
	goto b
bi:
	if W != 0 {
		goto bm
	}
	bj = base.MemorySize(m) * 65536
C:
	if bj != -1 {
		n = W + I
		g = V
		goto e
	}
	aG = 0 - I
	if aG != 0 {
		goto bn
	}
D:
	goto b
bm:
	di = 65536
	dj = base.I32_div_u_s(W, di)
	if W-dj*di != 0 {
		goto E
	}
	if W <= -1 {
		goto E
	}
	dk = base.MemoryGrow(m, dj)
	a = m.M
	if dk != -1 {
		goto bo
	}
	*(*int32)(unsafe.Add(a, _consts[98])) = 48
	bj = -1
	goto C
E:
	m.StepsLeft = b - 1
	Fn6983(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bo:
	bj = dk * 65536
	goto C
bn:
	dl = 65536
	dm = base.I32_div_u_s(aG, dl)
	if aG-dm*dl != 0 {
		goto F
	}
	if aG <= -1 {
		goto F
	}
	fo = base.MemoryGrow(m, dm)
	a = m.M
	if fo != -1 {
		goto bp
	}
	*(*int32)(unsafe.Add(a, _consts[98])) = 48
	goto D
F:
	m.StepsLeft = b - 1
	Fn6983(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bp:
	goto D
am:
	dn = 65536
	do = base.I32_div_u_s(A, dn)
	if A-do*dn != 0 {
		goto G
	}
	if A <= -1 {
		goto G
	}
	dp = base.MemoryGrow(m, do)
	a = m.M
	if dp != -1 {
		goto bq
	}
	*(*int32)(unsafe.Add(a, _consts[98])) = 48
	X = -1
	goto r
G:
	m.StepsLeft = b - 1
	Fn6983(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bq:
	X = dp * 65536
	goto r
k:
	d2 = *(*int32)(unsafe.Add(a, _consts[281]))
	if uint32(d2) <= uint32(e) {
		goto d
	}
	fO = 0
	bw = *(*int32)(unsafe.Add(a, _consts[256]))
	d3 = bw + e
	d4 = d2 - e
	*(*int32)(unsafe.Add(a, uint32(d3)+4)) = d4 | 1
	*(*int32)(unsafe.Add(a, _consts[281])) = d4
	*(*int32)(unsafe.Add(a, _consts[256])) = d3
	*(*int32)(unsafe.Add(a, uint32(bw)+4)) = e | 3
	x = bw + 8
	goto a
ae:
	if uint32(g) <= uint32(d) {
		goto n
	}
	if uint32(d) < uint32(dr) {
		goto n
	}
	fA = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	if fA&8 != 0 {
		goto n
	}
	dE = (-8 - d) & 15
	dF = d + dE
	fB = 0
	fC = *(*int32)(unsafe.Add(a, _consts[281]))
	dG = fC + n
	dH = dG - dE
	*(*int32)(unsafe.Add(a, uint32(dF)+4)) = dH | 1
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = ds + n
	fD = *(*int32)(unsafe.Add(a, _consts[279]))
	*(*int32)(unsafe.Add(a, _consts[280])) = fD
	*(*int32)(unsafe.Add(a, _consts[281])) = dH
	*(*int32)(unsafe.Add(a, _consts[256])) = dF
	*(*int32)(unsafe.Add(a, uint32(d+dG)+4)) = 56
	goto k
ac:
	fv = 0
	du = *(*int32)(unsafe.Add(a, _consts[264]))
	if du == fv {
		goto br
	}
	if uint32(du) <= uint32(g) {
		goto bs
	}
br:
	*(*int32)(unsafe.Add(a, _consts[264])) = g
bs:
	fw = 0
	*(*int32)(unsafe.Add(a, _consts[267])) = n
	*(*int32)(unsafe.Add(a, _consts[263])) = g
	*(*int32)(unsafe.Add(a, _consts[266])) = -1
	fx = *(*int32)(unsafe.Add(a, _consts[257]))
	*(*int32)(unsafe.Add(a, _consts[265])) = fx
	*(*int32)(unsafe.Add(a, _consts[289])) = fw
	o = -256
bt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dv = o + 28037452
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[270]))) = dv
	dw = o + 28037444
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[271]))) = dw
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[272]))) = dw
	dx = o + 28037460
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[273]))) = dx
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[274]))) = dv
	dy = o + 28037468
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[275]))) = dy
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[276]))) = dx
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[277]))) = dy
	dz = o + 32
	if dz != 0 {
		o = dz
		goto bt
	}
	dA = (-8 - g) & 15
	dB = g + dA
	dC = n + -56
	dD = dC - dA
	*(*int32)(unsafe.Add(a, uint32(dB)+4)) = dD | 1
	fy = 0
	fz = *(*int32)(unsafe.Add(a, _consts[279]))
	*(*int32)(unsafe.Add(a, _consts[280])) = fz
	*(*int32)(unsafe.Add(a, _consts[281])) = dD
	*(*int32)(unsafe.Add(a, _consts[256])) = dB
	*(*int32)(unsafe.Add(a, uint32(g+dC)+4)) = 56
	goto k
ah:
	fF = int32(*(*uint8)(unsafe.Add(a, uint32(J)+12)))
	if fF&8 == 0 {
		goto Z
	}
	goto ai
al:
	dK = 15
	dL = (-8 - g) & dK
	dM = g + dL
	dN = n + -56
	dO = dN - dL
	*(*int32)(unsafe.Add(a, uint32(dM)+4)) = dO | 1
	*(*int32)(unsafe.Add(a, uint32(g+dN)+4)) = 56
	dP = aI + (55-aI)&dK + -63
	if uint32(dP) < uint32(d+16) {
		goto bu
	}
	w = dP
bv:
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = 35
	fI = 0
	fJ = *(*int32)(unsafe.Add(a, _consts[279]))
	*(*int32)(unsafe.Add(a, _consts[280])) = fJ
	*(*int32)(unsafe.Add(a, _consts[281])) = dO
	*(*int32)(unsafe.Add(a, _consts[256])) = dM
	gi = *(*int64)(unsafe.Add(a, _consts[290]))
	*(*int64)(unsafe.Add(a, uint32(w)+16)) = gi
	gj = *(*int64)(unsafe.Add(a, _consts[263]))
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = gj
	*(*int32)(unsafe.Add(a, _consts[290])) = w + 8
	*(*int32)(unsafe.Add(a, _consts[267])) = n
	*(*int32)(unsafe.Add(a, _consts[263])) = g
	*(*int32)(unsafe.Add(a, _consts[289])) = fI
	bn = w + 36
bw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = 7
	dQ = bn + 4
	if uint32(dQ) < uint32(aI) {
		bn = dQ
		goto bw
	}
	if w == d {
		goto k
	}
	fK = *(*int32)(unsafe.Add(a, uint32(w)+4))
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = fK & -2
	z = w - d
	*(*int32)(unsafe.Add(a, uint32(w))) = z
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = z | 1
	if 255 < uint32(z) {
		goto bx
	}
	bo = z & 248
	dR = bo + 28037188
	dS = *(*int32)(unsafe.Add(a, _consts[283]))
	dT = int32(1) << (uint(int32(uint32(z)>>3)) % 32)
	if dS&dT != 0 {
		goto by
	}
	*(*int32)(unsafe.Add(a, _consts[283])) = int32(int64(dS) | int64(dT))
	bp = dR
bz:
	*(*int32)(unsafe.Add(a, uint32(bp)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[284]))) = d
	bs = bp
	bt = dR
	bu = 12
	bv = 8
H:
	*(*int32)(unsafe.Add(a, uint32(d+bv))) = bs
	*(*int32)(unsafe.Add(a, uint32(d+bu))) = bt
	goto k
bu:
	w = d
	goto bv
bx:
	if 16777215 < uint32(z) {
		Z = 31
		goto bA
	}
	dU = base.I32_clz(int32(uint32(z) >> 8))
	dV = 1
	Z = int32(uint32(z)>>(uint(38-dU)%32))&dV | dU<<(uint(dV)%32) ^ 62
bA:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = Z
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	bq = Z << 2
	dW = *(*int32)(unsafe.Add(a, _consts[285]))
	dX = int32(1) << (uint(Z) % 32)
	if dW&dX != 0 {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[271]))) = d
	*(*int32)(unsafe.Add(a, _consts[285])) = int32(int64(dW) | int64(dX))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = bq + 28037452
bC:
	bs = d
	bt = d
	bu = 8
	bv = 12
	goto H
by:
	fL = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[284])))
	bp = fL
	goto bz
bD:
	d1 = *(*int32)(unsafe.Add(a, uint32(K)+8))
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(d1)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = d1
	bs = K
	bt = 0
	bu = 24
	bv = 12
	goto H
bB:
	if Z == 31 {
		goto bE
	}
	dY = 25 - int32(uint32(Z)>>1)
bF:
	fM = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[271])))
	br = z << (uint(dY) % 32)
	K = fM
bG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fN = *(*int32)(unsafe.Add(a, uint32(K)+4))
	if fN&-8 == z {
		goto bD
	}
	dZ = K + int32(uint32(br)>>29)&4
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)+16))
	if d0 != 0 {
		br = br << 1
		K = d0
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(dZ+16))) = d
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = K
	goto bC
bE:
	dY = 0
	goto bF
aa:
	fU = *(*int32)(unsafe.Add(a, _consts[287]))
	if j == fU {
		fV = 0
		*(*int32)(unsafe.Add(a, _consts[287])) = c
		fW = *(*int32)(unsafe.Add(a, _consts[286]))
		aK = fW + aJ
		*(*int32)(unsafe.Add(a, _consts[286])) = aK
		*(*int32)(unsafe.Add(a, uint32(c)+4)) = aK | 1
		*(*int32)(unsafe.Add(a, uint32(c+aK))) = aK
		goto g
	}
	aq = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if aq&3 != 1 {
		s = aJ
		ej = aq
		ek = j
		goto bH
	}
	d8 = aq & -8
	L = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if 255 < uint32(aq) {
		goto bI
	}
	by = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if L != by {
		goto bJ
	}
	fX = 0
	fY = *(*int32)(unsafe.Add(a, _consts[283]))
	*(*int32)(unsafe.Add(a, _consts[283])) = fY & base.I32_rotl(int32(-2), int32(uint32(aq)>>3))
f:
	ei = j + d8
	f3 = *(*int32)(unsafe.Add(a, uint32(ei)+4))
	s = d8 + aJ
	ej = f3
	ek = ei
bH:
	*(*int32)(unsafe.Add(a, uint32(ek)+4)) = ej & -2
	*(*int32)(unsafe.Add(a, uint32(c+s))) = s
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = s | 1
	if 255 < uint32(s) {
		goto bK
	}
	bC = s & 248
	el = bC + 28037188
	em = *(*int32)(unsafe.Add(a, _consts[283]))
	en = int32(1) << (uint(int32(uint32(s)>>3)) % 32)
	if em&en != 0 {
		goto bL
	}
	*(*int32)(unsafe.Add(a, _consts[283])) = int32(int64(em) | int64(en))
	bD = el
bM:
	*(*int32)(unsafe.Add(a, uint32(bD)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[284]))) = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = el
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bD
	goto g
bI:
	ar = *(*int32)(unsafe.Add(a, uint32(j)+24))
	if L == j {
		goto bN
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(d9)+12)) = L
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = d9
	r = L
I:
	if ar == 0 {
		goto f
	}
	eg = *(*int32)(unsafe.Add(a, uint32(j)+28))
	eh = eg << 2
	fZ = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[271])))
	if j != fZ {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[271]))) = r
	if r != 0 {
		goto J
	}
	f0 = 0
	f1 = *(*int32)(unsafe.Add(a, _consts[285]))
	*(*int32)(unsafe.Add(a, _consts[285])) = f1 & base.I32_rotl(int32(-2), eg)
	goto f
bJ:
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = by
	*(*int32)(unsafe.Add(a, uint32(by)+12)) = L
	goto f
bN:
	ea = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if ea == 0 {
		goto bP
	}
	ec = ea
	ed = j + 20
bQ:
	as = ec
	at = ed
	N = as
	bz = at
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ee = *(*int32)(unsafe.Add(a, uint32(N)+20))
	if ee != 0 {
		as = ee
		at = N + 20
		N = as
		bz = at
		goto K
	}
	ef = *(*int32)(unsafe.Add(a, uint32(N)+16))
	if ef != 0 {
		as = ef
		at = N + 16
		N = as
		bz = at
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = 0
	r = N
	goto I
bR:
	r = 0
	goto I
bP:
	eb = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if eb == 0 {
		goto bR
	}
	ec = eb
	ed = j + 16
	goto bQ
J:
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = ar
	bA = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if bA == 0 {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = bA
	*(*int32)(unsafe.Add(a, uint32(bA)+24)) = r
bS:
	bB = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if bB == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = bB
	*(*int32)(unsafe.Add(a, uint32(bB)+24)) = r
	goto f
bO:
	f2 = *(*int32)(unsafe.Add(a, uint32(ar)+16))
	if f2 != j {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(ar)+16)) = r
bU:
	if r == 0 {
		goto f
	}
	goto J
bT:
	*(*int32)(unsafe.Add(a, uint32(ar)+20)) = r
	goto bU
bK:
	if 16777215 < uint32(s) {
		aa = 31
		goto bV
	}
	eo = base.I32_clz(int32(uint32(s) >> 8))
	ep = 1
	aa = int32(uint32(s)>>(uint(38-eo)%32))&ep | eo<<(uint(ep)%32) ^ 62
bV:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = aa
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	bE = aa << 2
	eq = *(*int32)(unsafe.Add(a, _consts[285]))
	er = int32(1) << (uint(aa) % 32)
	if eq&er != 0 {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[271]))) = c
	*(*int32)(unsafe.Add(a, _consts[285])) = int32(int64(eq) | int64(er))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bE + 28037452
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c
	goto g
bL:
	f4 = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[284])))
	bD = f4
	goto bM
bW:
	if aa == 31 {
		goto bX
	}
	es = 25 - int32(uint32(aa)>>1)
bY:
	f5 = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[271])))
	bF = s << (uint(es) % 32)
	O = f5
bZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(O)+4))
	if f6&-8 == s {
		goto b0
	}
	et = O + int32(uint32(bF)>>29)&4
	eu = *(*int32)(unsafe.Add(a, uint32(et)+16))
	if eu != 0 {
		bF = bF << 1
		O = eu
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(et+16))) = c
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = O
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c
	goto g
bX:
	es = 0
	goto bY
b0:
	ev = *(*int32)(unsafe.Add(a, uint32(O)+8))
	*(*int32)(unsafe.Add(a, uint32(ev)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = O
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ev
	goto g
p:
	*(*int32)(unsafe.Add(a, uint32(t)+24)) = am
	bG = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if bG == 0 {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = bG
	*(*int32)(unsafe.Add(a, uint32(bG)+24)) = t
b1:
	bH = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if bH == 0 {
		ab = E
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = bH
	*(*int32)(unsafe.Add(a, uint32(bH)+24)) = t
	ab = E
	goto i
X:
	f8 = *(*int32)(unsafe.Add(a, uint32(am)+16))
	if f8 != i {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(am)+16)) = t
b3:
	if t == 0 {
		ab = E
		goto i
	}
	goto p
b2:
	*(*int32)(unsafe.Add(a, uint32(am)+20)) = t
	goto b3
Y:
	f = i + q
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = k | 1
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = q | 3
	*(*int32)(unsafe.Add(a, uint32(f+k))) = k
	if 255 < uint32(k) {
		goto b4
	}
	bI = k & 248
	eB = bI + 28037188
	eC = *(*int32)(unsafe.Add(a, _consts[283]))
	eD = int32(1) << (uint(int32(uint32(k)>>3)) % 32)
	if eC&eD != 0 {
		goto b5
	}
	*(*int32)(unsafe.Add(a, _consts[283])) = int32(int64(eC) | int64(eD))
	bJ = eB
b6:
	*(*int32)(unsafe.Add(a, uint32(bJ)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[284]))) = f
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = eB
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = bJ
	goto j
b4:
	if 16777215 < uint32(k) {
		ac = 31
		goto b7
	}
	eE = base.I32_clz(int32(uint32(k) >> 8))
	eF = 1
	ac = int32(uint32(k)>>(uint(38-eE)%32))&eF | eE<<(uint(eF)%32) ^ 62
b7:
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = ac
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = 0
	bK = ac << 2
	eG = int32(1) << (uint(ac) % 32)
	if ab&eG != 0 {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[271]))) = f
	*(*int32)(unsafe.Add(a, _consts[285])) = int32(int64(ab) | int64(eG))
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = bK + 28037452
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = f
	goto j
b5:
	ga = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[284])))
	bJ = ga
	goto b6
b8:
	if ac == 31 {
		goto b9
	}
	eH = 25 - int32(uint32(ac)>>1)
ca:
	gb = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[271])))
	P = gb
	bL = k << (uint(eH) % 32)
cb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gc = *(*int32)(unsafe.Add(a, uint32(P)+4))
	if gc&-8 == k {
		goto cc
	}
	eI = P + int32(uint32(bL)>>29)&4
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)+16))
	if eJ != 0 {
		P = eJ
		bL = bL << 1
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(eI+16))) = f
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = P
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = f
	goto j
b9:
	eH = 0
	goto ca
cc:
	eK = *(*int32)(unsafe.Add(a, uint32(P)+8))
	*(*int32)(unsafe.Add(a, uint32(eK)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = P
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = eK
	goto j
o:
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = ag
	bM = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if bM == 0 {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = bM
	*(*int32)(unsafe.Add(a, uint32(bM)+24)) = u
cd:
	bN = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if bN == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = bN
	*(*int32)(unsafe.Add(a, uint32(bN)+24)) = u
	goto h
U:
	ge = *(*int32)(unsafe.Add(a, uint32(ag)+16))
	if ge != h {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(ag)+16)) = u
cf:
	if u == 0 {
		goto h
	}
	goto o
ce:
	*(*int32)(unsafe.Add(a, uint32(ag)+20)) = u
	goto cf
V:
	bO = h + p
	*(*int32)(unsafe.Add(a, uint32(bO)+4)) = v | 1
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = p | 3
	*(*int32)(unsafe.Add(a, uint32(bO+v))) = v
	if C == 0 {
		goto cg
	}
	bP = C & -8
	eP = bP + 28037188
	aL = *(*int32)(unsafe.Add(a, _consts[287]))
	eQ = int32(1) << (uint(int32(uint32(C)>>3)) % 32)
	if eQ&Q != 0 {
		goto ch
	}
	*(*int32)(unsafe.Add(a, _consts[283])) = int32(int64(eQ) | int64(Q))
	bQ = eP
ci:
	*(*int32)(unsafe.Add(a, uint32(bQ)+12)) = aL
	*(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[284]))) = aL
	*(*int32)(unsafe.Add(a, uint32(aL)+12)) = eP
	*(*int32)(unsafe.Add(a, uint32(aL)+8)) = bQ
cg:
	gh = 0
	*(*int32)(unsafe.Add(a, _consts[287])) = bO
	*(*int32)(unsafe.Add(a, _consts[286])) = v
	goto W
ch:
	gg = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[284])))
	bQ = gg
	goto ci
}
