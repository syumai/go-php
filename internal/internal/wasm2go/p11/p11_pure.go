package p11

import (
	base "github.com/syumai/go-php/internal/internal/wasm2go/base"
	_ "github.com/syumai/go-php/internal/internal/wasm2go/p10"
	"math"
	"unsafe"
)

func Fn472(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, g, h, i, j, k, l, n, o, p, q, r, s, t, u int32
	var v, w, x, y, z, A, B, C, D, E, F, G, H, I, J, K int32
	var L, N, O, P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab int32
	var ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar int32
	var as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH int32
	var aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX int32
	var aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd int32
	var be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt int32
	var bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ int32
	var bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ int32
	var b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce, cf int32
	var cg, ch, ci, cj, ck, cl, cm, cn, co, cp, cq, cr, cs, ct, cu, cv int32
	var cw, cx, cy, cz, cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK, cL int32
	var cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0, c1 int32
	var c2, c3, c4, c5, c6, c7, c8, c9, da, db, dc, dd, de, df, dg, dh int32
	var di, dj, dk, dl, dm, dn, do, dp, dq, dr, ds, dt, du, dv, dw, dx int32
	var dy, dz, dA, dB, dC, dD, c, dE, dF, d, dG, dH, dI, dJ, dK, dL int32
	var dM, dN, dO, dP, dQ, dR, dS, dT, dU, dV, dW, dX, dY, dZ, d0, d1 int32
	var d2, d3, d4, d5, d6, d7, d8, d9, ea, eb, ec, ed, ee, ef, eg, eh int32
	var ei, ej, ek, el, em, en, eo, ep, eq, er, es, et, eu, ev, ew, ex int32
	var ey, ez, eA, eB, eC, eD, eE, eF, eG, eH, eI, eJ, eK, eL, eM int32
	switch l0 + -21 {
	case 0:
		goto c
	case 1:
		goto d
	case 2:
		goto e
	case 3:
		goto f
	case 4:
		goto g
	case 5:
		goto h
	case 6:
		goto i
	case 7:
		goto j
	case 8:
		goto k
	case 9:
		goto l
	case 10:
		goto m
	case 11:
		goto n
	default:
	case 169:
		goto o
	case 170:
		goto p
	case 171:
		goto q
	case 172:
		goto r
	case 173:
		goto s
	case 174:
		goto t
	case 175:
		goto u
	case 176:
		goto v
	case 177:
		goto w
	case 178:
		goto x
	case 179:
		goto y
	case 180:
		goto z
	case 181:
		goto A
	case 185:
		goto B
	case 186:
		goto C
	case 188:
		goto D
	case 189:
		goto E
	case 190:
		goto F
	case 191:
		goto G
	case 192:
		goto H
	case 193:
		goto I
	case 194:
		goto J
	case 195:
		goto K
	case 196:
		goto L
	case 197:
		goto M
	case 199:
		goto N
	case 200:
		goto O
	case 201:
		goto P
	case 202:
		goto Q
	case 203:
		goto R
	case 204:
		goto S
	case 205:
		goto T
	case 206:
		goto U
	case 209:
		goto V
	case 216:
		goto W
	case 218:
		goto X
	case 220:
		goto Y
	case 222:
		goto Z
	case 223:
		goto aa
	case 224:
		goto ab
	case 225:
		goto ac
	case 226:
		goto ad
	case 227:
		goto ae
	case 228:
		goto af
	case 229:
		goto ag
	case 230:
		goto ah
	case 231:
		goto ai
	case 232:
		goto aj
	case 233:
		goto ak
	case 234:
		goto al
	case 235:
		goto am
	case 236:
		goto an
	case 237:
		goto ao
	case 238:
		goto ap
	case 239:
		goto aq
	case 240:
		goto ar
	case 241:
		goto as
	case 242:
		goto at
	case 243:
		goto au
	case 244:
		goto av
	case 245:
		goto aw
	case 246:
		goto ax
	case 248:
		goto ay
	case 249:
		goto az
	case 250:
		goto aA
	case 251:
		goto aB
	case 252:
		goto aC
	case 253:
		goto aD
	case 254:
		goto aE
	case 255:
		goto aF
	case 256:
		goto aG
	case 257:
		goto aH
	case 258:
		goto aI
	case 259:
		goto aJ
	case 260:
		goto aK
	case 261:
		goto aL
	case 262:
		goto aM
	case 263:
		goto aN
	case 264:
		goto aO
	case 265:
		goto aP
	case 266:
		goto aQ
	case 267:
		goto aR
	case 268:
		goto aS
	case 269:
		goto aT
	case 270:
		goto aU
	case 271:
		goto aV
	case 272:
		goto aW
	case 273:
		goto aX
	case 274:
		goto aY
	case 275:
		goto aZ
	case 276:
		goto a0
	case 277:
		goto a1
	case 278:
		goto a2
	case 279:
		goto a3
	case 280:
		goto a4
	case 281:
		goto a5
	case 282:
		goto a6
	case 286:
		goto a7
	case 288:
		goto a8
	case 289:
		goto a9
	case 290:
		goto ba
	case 291:
		goto bb
	case 292:
		goto bc
	case 294:
		goto bd
	case 296:
		goto be
	case 297:
		goto bf
	case 298:
		goto bg
	case 299:
		goto bh
	case 300:
		goto bi
	case 301:
		goto bj
	case 302:
		goto bk
	case 303:
		goto bl
	case 304:
		goto bm
	case 305:
		goto bn
	case 306:
		goto bo
	case 308:
		goto bp
	case 309:
		goto bq
	case 310:
		goto br
	case 311:
		goto bs
	case 314:
		goto bt
	case 318:
		goto bu
	case 319:
		goto bv
	case 320:
		goto bw
	case 321:
		goto bx
	case 323:
		goto by
	case 324:
		goto bz
	case 325:
		goto bA
	case 326:
		goto bB
	case 327:
		goto bC
	case 328:
		goto bD
	case 329:
		goto bE
	case 330:
		goto bF
	case 331:
		goto bG
	case 332:
		goto bH
	case 333:
		goto bI
	case 334:
		goto bJ
	case 335:
		goto bK
	case 336:
		goto bL
	case 337:
		goto bM
	case 338:
		goto bN
	case 339:
		goto bO
	case 340:
		goto bP
	case 341:
		goto bQ
	case 342:
		goto bR
	case 343:
		goto bS
	case 344:
		goto bT
	case 345:
		goto bU
	case 346:
		goto bV
	case 347:
		goto bW
	case 348:
		goto bX
	case 349:
		goto bY
	case 350:
		goto bZ
	case 351:
		goto b0
	case 352:
		goto b1
	}
b:
	m.StepsLeft = a
	return
b1:
	eL = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	Fn447(m, eL)
	b = m.M
	a = m.StepsLeft
	eM = m.ExcPending
	if eM != 0 {
		goto a
	}
	goto b
b0:
	eJ = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	Fn447(m, eJ)
	b = m.M
	a = m.StepsLeft
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
	m.StepsLeft = a
	return
bZ:
	eH = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	Fn447(m, eH)
	b = m.M
	a = m.StepsLeft
	eI = m.ExcPending
	if eI != 0 {
		goto a
	}
	m.StepsLeft = a
	return
bY:
	eF = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	Fn447(m, eF)
	b = m.M
	a = m.StepsLeft
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	m.StepsLeft = a
	return
bX:
	eD = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	Fn447(m, eD)
	b = m.M
	a = m.StepsLeft
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
	m.StepsLeft = a
	return
bW:
	eB = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	Fn447(m, eB)
	b = m.M
	a = m.StepsLeft
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	m.StepsLeft = a
	return
bV:
	ez = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	Fn447(m, ez)
	b = m.M
	a = m.StepsLeft
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
	m.StepsLeft = a
	return
bU:
	ex = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	Fn447(m, ex)
	b = m.M
	a = m.StepsLeft
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
	m.StepsLeft = a
	return
bT:
	ev = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	Fn447(m, ev)
	b = m.M
	a = m.StepsLeft
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
	m.StepsLeft = a
	return
bS:
	et = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	Fn447(m, et)
	b = m.M
	a = m.StepsLeft
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	m.StepsLeft = a
	return
bR:
	er = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	Fn447(m, er)
	b = m.M
	a = m.StepsLeft
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	m.StepsLeft = a
	return
bQ:
	ep = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	Fn447(m, ep)
	b = m.M
	a = m.StepsLeft
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	m.StepsLeft = a
	return
bP:
	en = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	Fn447(m, en)
	b = m.M
	a = m.StepsLeft
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	m.StepsLeft = a
	return
bO:
	el = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	Fn447(m, el)
	b = m.M
	a = m.StepsLeft
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	m.StepsLeft = a
	return
bN:
	ej = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	Fn447(m, ej)
	b = m.M
	a = m.StepsLeft
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	m.StepsLeft = a
	return
bM:
	eh = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	Fn447(m, eh)
	b = m.M
	a = m.StepsLeft
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	m.StepsLeft = a
	return
bL:
	ef = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	Fn447(m, ef)
	b = m.M
	a = m.StepsLeft
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	m.StepsLeft = a
	return
bK:
	ed = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	Fn447(m, ed)
	b = m.M
	a = m.StepsLeft
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	m.StepsLeft = a
	return
bJ:
	eb = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	Fn447(m, eb)
	b = m.M
	a = m.StepsLeft
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	m.StepsLeft = a
	return
bI:
	d9 = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	Fn447(m, d9)
	b = m.M
	a = m.StepsLeft
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	m.StepsLeft = a
	return
bH:
	d7 = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	Fn447(m, d7)
	b = m.M
	a = m.StepsLeft
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	m.StepsLeft = a
	return
bG:
	d5 = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	Fn447(m, d5)
	b = m.M
	a = m.StepsLeft
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	m.StepsLeft = a
	return
bF:
	d3 = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	Fn447(m, d3)
	b = m.M
	a = m.StepsLeft
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	m.StepsLeft = a
	return
bE:
	d1 = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	Fn447(m, d1)
	b = m.M
	a = m.StepsLeft
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	m.StepsLeft = a
	return
bD:
	dZ = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	Fn447(m, dZ)
	b = m.M
	a = m.StepsLeft
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	m.StepsLeft = a
	return
bC:
	dX = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	Fn447(m, dX)
	b = m.M
	a = m.StepsLeft
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	m.StepsLeft = a
	return
bB:
	dV = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	Fn447(m, dV)
	b = m.M
	a = m.StepsLeft
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	m.StepsLeft = a
	return
bA:
	dT = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	Fn447(m, dT)
	b = m.M
	a = m.StepsLeft
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	m.StepsLeft = a
	return
bz:
	dR = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	Fn447(m, dR)
	b = m.M
	a = m.StepsLeft
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	m.StepsLeft = a
	return
by:
	dP = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	Fn447(m, dP)
	b = m.M
	a = m.StepsLeft
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	m.StepsLeft = a
	return
bx:
	dN = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	Fn447(m, dN)
	b = m.M
	a = m.StepsLeft
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	m.StepsLeft = a
	return
bw:
	dL = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	Fn447(m, dL)
	b = m.M
	a = m.StepsLeft
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	m.StepsLeft = a
	return
bv:
	dJ = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	Fn447(m, dJ)
	b = m.M
	a = m.StepsLeft
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	m.StepsLeft = a
	return
bu:
	dH = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	Fn447(m, dH)
	b = m.M
	a = m.StepsLeft
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	m.StepsLeft = a
	return
bt:
	c = *(*int32)(unsafe.Add(b, uint32(l1)))
	if c == 0 {
		goto b
	}
	dE = int32(*(*uint8)(unsafe.Add(b, uint32(c)+4)))
	if dE&64 != 0 {
		goto b
	}
	dF = *(*int32)(unsafe.Add(b, uint32(c)))
	d = dF + -1
	*(*int32)(unsafe.Add(b, uint32(c))) = d
	if d != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn5416(m, c)
	b = m.M
	a = m.StepsLeft
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	m.StepsLeft = a
	return
bs:
	dC = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	Fn447(m, dC)
	b = m.M
	a = m.StepsLeft
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	m.StepsLeft = a
	return
br:
	dA = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	Fn447(m, dA)
	b = m.M
	a = m.StepsLeft
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	m.StepsLeft = a
	return
bq:
	dy = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	Fn447(m, dy)
	b = m.M
	a = m.StepsLeft
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	m.StepsLeft = a
	return
bp:
	dw = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	Fn447(m, dw)
	b = m.M
	a = m.StepsLeft
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	m.StepsLeft = a
	return
bo:
	du = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	Fn447(m, du)
	b = m.M
	a = m.StepsLeft
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	m.StepsLeft = a
	return
bn:
	ds = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	Fn447(m, ds)
	b = m.M
	a = m.StepsLeft
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	m.StepsLeft = a
	return
bm:
	dq = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	Fn447(m, dq)
	b = m.M
	a = m.StepsLeft
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	m.StepsLeft = a
	return
bl:
	do = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	Fn447(m, do)
	b = m.M
	a = m.StepsLeft
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	m.StepsLeft = a
	return
bk:
	dm = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	Fn447(m, dm)
	b = m.M
	a = m.StepsLeft
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	m.StepsLeft = a
	return
bj:
	dk = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	Fn447(m, dk)
	b = m.M
	a = m.StepsLeft
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	m.StepsLeft = a
	return
bi:
	di = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	Fn447(m, di)
	b = m.M
	a = m.StepsLeft
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	m.StepsLeft = a
	return
bh:
	dg = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	Fn447(m, dg)
	b = m.M
	a = m.StepsLeft
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	m.StepsLeft = a
	return
bg:
	de = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	Fn447(m, de)
	b = m.M
	a = m.StepsLeft
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	m.StepsLeft = a
	return
bf:
	dc = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	Fn447(m, dc)
	b = m.M
	a = m.StepsLeft
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	m.StepsLeft = a
	return
be:
	da = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	Fn447(m, da)
	b = m.M
	a = m.StepsLeft
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	m.StepsLeft = a
	return
bd:
	c8 = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	Fn447(m, c8)
	b = m.M
	a = m.StepsLeft
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	m.StepsLeft = a
	return
bc:
	c6 = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	Fn447(m, c6)
	b = m.M
	a = m.StepsLeft
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	m.StepsLeft = a
	return
bb:
	c4 = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	Fn447(m, c4)
	b = m.M
	a = m.StepsLeft
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	m.StepsLeft = a
	return
ba:
	c2 = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	Fn447(m, c2)
	b = m.M
	a = m.StepsLeft
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	m.StepsLeft = a
	return
a9:
	c0 = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	Fn447(m, c0)
	b = m.M
	a = m.StepsLeft
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	m.StepsLeft = a
	return
a8:
	cY = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	Fn447(m, cY)
	b = m.M
	a = m.StepsLeft
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	m.StepsLeft = a
	return
a7:
	cW = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	Fn447(m, cW)
	b = m.M
	a = m.StepsLeft
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	m.StepsLeft = a
	return
a6:
	cU = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	Fn447(m, cU)
	b = m.M
	a = m.StepsLeft
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	m.StepsLeft = a
	return
a5:
	cS = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	Fn447(m, cS)
	b = m.M
	a = m.StepsLeft
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	m.StepsLeft = a
	return
a4:
	cQ = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	Fn447(m, cQ)
	b = m.M
	a = m.StepsLeft
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	m.StepsLeft = a
	return
a3:
	cO = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	Fn447(m, cO)
	b = m.M
	a = m.StepsLeft
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	m.StepsLeft = a
	return
a2:
	cM = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	Fn447(m, cM)
	b = m.M
	a = m.StepsLeft
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	m.StepsLeft = a
	return
a1:
	cK = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	Fn447(m, cK)
	b = m.M
	a = m.StepsLeft
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	m.StepsLeft = a
	return
a0:
	cI = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	Fn447(m, cI)
	b = m.M
	a = m.StepsLeft
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	m.StepsLeft = a
	return
aZ:
	cG = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	Fn447(m, cG)
	b = m.M
	a = m.StepsLeft
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	m.StepsLeft = a
	return
aY:
	cE = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	Fn447(m, cE)
	b = m.M
	a = m.StepsLeft
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	m.StepsLeft = a
	return
aX:
	cC = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	Fn447(m, cC)
	b = m.M
	a = m.StepsLeft
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	m.StepsLeft = a
	return
aW:
	cA = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	Fn447(m, cA)
	b = m.M
	a = m.StepsLeft
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	m.StepsLeft = a
	return
aV:
	cy = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	Fn447(m, cy)
	b = m.M
	a = m.StepsLeft
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	m.StepsLeft = a
	return
aU:
	cw = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	Fn447(m, cw)
	b = m.M
	a = m.StepsLeft
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	m.StepsLeft = a
	return
aT:
	cu = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	Fn447(m, cu)
	b = m.M
	a = m.StepsLeft
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	m.StepsLeft = a
	return
aS:
	cs = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	Fn447(m, cs)
	b = m.M
	a = m.StepsLeft
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	m.StepsLeft = a
	return
aR:
	cq = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	Fn447(m, cq)
	b = m.M
	a = m.StepsLeft
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	m.StepsLeft = a
	return
aQ:
	co = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	Fn447(m, co)
	b = m.M
	a = m.StepsLeft
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	m.StepsLeft = a
	return
aP:
	cm = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	Fn447(m, cm)
	b = m.M
	a = m.StepsLeft
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	m.StepsLeft = a
	return
aO:
	ck = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	Fn447(m, ck)
	b = m.M
	a = m.StepsLeft
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	m.StepsLeft = a
	return
aN:
	ci = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	Fn447(m, ci)
	b = m.M
	a = m.StepsLeft
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	m.StepsLeft = a
	return
aM:
	cg = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	Fn447(m, cg)
	b = m.M
	a = m.StepsLeft
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	m.StepsLeft = a
	return
aL:
	ce = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	Fn447(m, ce)
	b = m.M
	a = m.StepsLeft
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	m.StepsLeft = a
	return
aK:
	cc = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	Fn447(m, cc)
	b = m.M
	a = m.StepsLeft
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	m.StepsLeft = a
	return
aJ:
	ca = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	Fn447(m, ca)
	b = m.M
	a = m.StepsLeft
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	m.StepsLeft = a
	return
aI:
	b8 = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	Fn447(m, b8)
	b = m.M
	a = m.StepsLeft
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	m.StepsLeft = a
	return
aH:
	b6 = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	Fn447(m, b6)
	b = m.M
	a = m.StepsLeft
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	m.StepsLeft = a
	return
aG:
	b4 = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	Fn447(m, b4)
	b = m.M
	a = m.StepsLeft
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	m.StepsLeft = a
	return
aF:
	b2 = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	Fn447(m, b2)
	b = m.M
	a = m.StepsLeft
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	m.StepsLeft = a
	return
aE:
	b0 = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	Fn447(m, b0)
	b = m.M
	a = m.StepsLeft
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	m.StepsLeft = a
	return
aD:
	bY = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	Fn447(m, bY)
	b = m.M
	a = m.StepsLeft
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	m.StepsLeft = a
	return
aC:
	bW = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	Fn447(m, bW)
	b = m.M
	a = m.StepsLeft
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	m.StepsLeft = a
	return
aB:
	bU = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	Fn447(m, bU)
	b = m.M
	a = m.StepsLeft
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	m.StepsLeft = a
	return
aA:
	bS = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	Fn447(m, bS)
	b = m.M
	a = m.StepsLeft
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	m.StepsLeft = a
	return
az:
	bQ = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	Fn447(m, bQ)
	b = m.M
	a = m.StepsLeft
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	m.StepsLeft = a
	return
ay:
	bO = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	Fn447(m, bO)
	b = m.M
	a = m.StepsLeft
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	m.StepsLeft = a
	return
ax:
	bM = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	Fn447(m, bM)
	b = m.M
	a = m.StepsLeft
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	m.StepsLeft = a
	return
aw:
	bK = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	Fn447(m, bK)
	b = m.M
	a = m.StepsLeft
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	m.StepsLeft = a
	return
av:
	bI = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	Fn447(m, bI)
	b = m.M
	a = m.StepsLeft
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	m.StepsLeft = a
	return
au:
	bG = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	Fn447(m, bG)
	b = m.M
	a = m.StepsLeft
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	m.StepsLeft = a
	return
at:
	bE = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	Fn447(m, bE)
	b = m.M
	a = m.StepsLeft
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	m.StepsLeft = a
	return
as:
	bC = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	Fn447(m, bC)
	b = m.M
	a = m.StepsLeft
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	m.StepsLeft = a
	return
ar:
	bA = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	Fn447(m, bA)
	b = m.M
	a = m.StepsLeft
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	m.StepsLeft = a
	return
aq:
	by = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	Fn447(m, by)
	b = m.M
	a = m.StepsLeft
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	m.StepsLeft = a
	return
ap:
	bw = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	Fn447(m, bw)
	b = m.M
	a = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	m.StepsLeft = a
	return
ao:
	bu = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	Fn447(m, bu)
	b = m.M
	a = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	m.StepsLeft = a
	return
an:
	bs = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	Fn447(m, bs)
	b = m.M
	a = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	m.StepsLeft = a
	return
am:
	bq = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	Fn447(m, bq)
	b = m.M
	a = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	m.StepsLeft = a
	return
al:
	bo = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	Fn447(m, bo)
	b = m.M
	a = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	m.StepsLeft = a
	return
ak:
	bm = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	Fn447(m, bm)
	b = m.M
	a = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	m.StepsLeft = a
	return
aj:
	bk = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	Fn447(m, bk)
	b = m.M
	a = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	m.StepsLeft = a
	return
ai:
	bi = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	Fn447(m, bi)
	b = m.M
	a = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	m.StepsLeft = a
	return
ah:
	bg = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	Fn447(m, bg)
	b = m.M
	a = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	m.StepsLeft = a
	return
ag:
	be = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	Fn447(m, be)
	b = m.M
	a = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	m.StepsLeft = a
	return
af:
	bc = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	Fn447(m, bc)
	b = m.M
	a = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	m.StepsLeft = a
	return
ae:
	ba = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	Fn447(m, ba)
	b = m.M
	a = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	m.StepsLeft = a
	return
ad:
	a8 = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	Fn447(m, a8)
	b = m.M
	a = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	m.StepsLeft = a
	return
ac:
	a6 = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	Fn447(m, a6)
	b = m.M
	a = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	m.StepsLeft = a
	return
ab:
	a4 = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	Fn447(m, a4)
	b = m.M
	a = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	m.StepsLeft = a
	return
aa:
	a2 = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	Fn447(m, a2)
	b = m.M
	a = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	m.StepsLeft = a
	return
Z:
	a0 = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	Fn447(m, a0)
	b = m.M
	a = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	m.StepsLeft = a
	return
Y:
	aY = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	Fn447(m, aY)
	b = m.M
	a = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	m.StepsLeft = a
	return
X:
	aW = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	Fn447(m, aW)
	b = m.M
	a = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	m.StepsLeft = a
	return
W:
	aU = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	Fn447(m, aU)
	b = m.M
	a = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	m.StepsLeft = a
	return
V:
	aS = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	Fn447(m, aS)
	b = m.M
	a = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	m.StepsLeft = a
	return
U:
	aQ = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	Fn447(m, aQ)
	b = m.M
	a = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	m.StepsLeft = a
	return
T:
	aO = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	Fn447(m, aO)
	b = m.M
	a = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	m.StepsLeft = a
	return
S:
	aM = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	Fn447(m, aM)
	b = m.M
	a = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	m.StepsLeft = a
	return
R:
	aK = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	Fn447(m, aK)
	b = m.M
	a = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	m.StepsLeft = a
	return
Q:
	aI = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	Fn447(m, aI)
	b = m.M
	a = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	m.StepsLeft = a
	return
P:
	aG = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	Fn447(m, aG)
	b = m.M
	a = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	m.StepsLeft = a
	return
O:
	aE = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	Fn447(m, aE)
	b = m.M
	a = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	m.StepsLeft = a
	return
N:
	aC = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	Fn447(m, aC)
	b = m.M
	a = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	m.StepsLeft = a
	return
M:
	aA = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	Fn447(m, aA)
	b = m.M
	a = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	m.StepsLeft = a
	return
L:
	ay = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	Fn447(m, ay)
	b = m.M
	a = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	m.StepsLeft = a
	return
K:
	aw = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	Fn447(m, aw)
	b = m.M
	a = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	m.StepsLeft = a
	return
J:
	au = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	Fn447(m, au)
	b = m.M
	a = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	m.StepsLeft = a
	return
I:
	as = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	Fn447(m, as)
	b = m.M
	a = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	m.StepsLeft = a
	return
H:
	aq = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	Fn447(m, aq)
	b = m.M
	a = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	m.StepsLeft = a
	return
G:
	ao = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	Fn447(m, ao)
	b = m.M
	a = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	m.StepsLeft = a
	return
F:
	am = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	Fn447(m, am)
	b = m.M
	a = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	m.StepsLeft = a
	return
E:
	ak = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	Fn447(m, ak)
	b = m.M
	a = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	m.StepsLeft = a
	return
D:
	ai = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	Fn447(m, ai)
	b = m.M
	a = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	m.StepsLeft = a
	return
C:
	ag = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	Fn447(m, ag)
	b = m.M
	a = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	m.StepsLeft = a
	return
B:
	ae = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	Fn447(m, ae)
	b = m.M
	a = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	m.StepsLeft = a
	return
A:
	ac = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	Fn447(m, ac)
	b = m.M
	a = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	m.StepsLeft = a
	return
z:
	aa = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	Fn447(m, aa)
	b = m.M
	a = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	m.StepsLeft = a
	return
y:
	Y = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	Fn447(m, Y)
	b = m.M
	a = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	m.StepsLeft = a
	return
x:
	W = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	Fn447(m, W)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	m.StepsLeft = a
	return
w:
	U = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	Fn447(m, U)
	b = m.M
	a = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	m.StepsLeft = a
	return
v:
	S = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	Fn447(m, S)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	m.StepsLeft = a
	return
u:
	Q = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	Fn447(m, Q)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	m.StepsLeft = a
	return
t:
	O = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	Fn447(m, O)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	m.StepsLeft = a
	return
s:
	L = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	Fn447(m, L)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	m.StepsLeft = a
	return
r:
	J = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	Fn447(m, J)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	m.StepsLeft = a
	return
q:
	H = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	Fn447(m, H)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	m.StepsLeft = a
	return
p:
	F = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	Fn447(m, F)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	m.StepsLeft = a
	return
o:
	D = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	Fn447(m, D)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	m.StepsLeft = a
	return
n:
	B = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	Fn447(m, B)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	m.StepsLeft = a
	return
m:
	z = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	Fn447(m, z)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	m.StepsLeft = a
	return
l:
	x = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	Fn447(m, x)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	m.StepsLeft = a
	return
k:
	v = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	Fn447(m, v)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.StepsLeft = a
	return
j:
	t = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	Fn447(m, t)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = a
	return
i:
	r = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	Fn447(m, r)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	m.StepsLeft = a
	return
h:
	p = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	Fn447(m, p)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = a
	return
g:
	n = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	Fn447(m, n)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = a
	return
f:
	k = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	Fn447(m, k)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a
	return
e:
	i = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	Fn447(m, i)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a
	return
d:
	g = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	Fn447(m, g)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	m.StepsLeft = a
	return
c:
	e = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	Fn447(m, e)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f == 0 {
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
}
func Fn698(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var u, a8, b, ak, E, F, al, am, j, d, k, r, an, T, s, p int32
	var a9, ba, bb, ao, bc, bd, ap, be, bf, G, I, P, aq, ar, as, at int32
	var bg, bh, U, bi, w, x, y, z, bj, au, t, V, J, v, av, A int32
	var bk, bl, bm, bn, bo, bp, bq, br, H, bs, aw, W, bt, ax, X, bu int32
	var ay, Y, bv, az, Z, bw, aA, aa, bx, aB, aC, by, ab, aD, bz, aE int32
	var aF, Q, bA, ac, bB, bC, ad, aG, R, aH, bD, bE, bF, bG, aI, bH int32
	var bI, bJ, aJ, aK, f, g, ae, h, e, aL, i, bK, bL, bM, aM, bN int32
	var aN, bO, aO, n, o, K, bP, bQ, bR, B, aP, bS, bT, bU, aQ, bV int32
	var bW, bX, C, aR, bY, bZ, b0, aS, b1, af, b2, aT, aU, aV, aW, b3 int32
	var b4, aX, b5, b6, b7, L, b8, b9, aY, ca, q, N, cb, cc, cd, D int32
	var aZ, ce, cf, cg, a0, ch, ag, ci, S, ah, cj, a1, ck, cl, cm, l int32
	var cn, a2, co, cp, cq, a3, a4, ai, a5, a6, cr, aj, cs, ct, cu, cv int32
	var cw, cx, cy, cz, cA, a7, O int32
	var cB, cC int64
	_, _, _, _, _, _ = be, bj, bI, bL, ck, co
	u = 0
	a8 = m.G0
	b = a8 - 352
	m.G0 = b
	ak = -1
	E = u
	F = u
	al = u
	am = u
	j = u
	d = u
	k = u
	r = u
	an = u
t:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if ak != 1 {
		goto u
	}
	f = E
	g = F
	ae = al
	h = am
	e = r
	aL = an
v:
	if aL != 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = h
	i = ae & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+347)) = uint8(i)
	bK = *(*int32)(unsafe.Add(a, uint32(b)+316))
	m.StepsLeft = c - 1
	bL = Fn2970(m, bK, l6)
	a = m.M
	c = m.StepsLeft
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	if i != 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = h
	*(*uint8)(unsafe.Add(a, uint32(b)+347)) = uint8(i)
	m.StepsLeft = c - 1
	aM = Fn5445(m, l0)
	a = m.M
	c = m.StepsLeft
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	aO = aM
	n = j
	o = aM
y:
	K = *(*int32)(unsafe.Add(a, uint32(b)+316))
	*(*int32)(unsafe.Add(a, uint32(K)+88)) = aO
	if l3&1 != 0 {
		goto z
	}
	if l3&18 == 0 {
		S = K
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = h
	*(*uint8)(unsafe.Add(a, uint32(b)+347)) = uint8(i)
	m.StepsLeft = c - 1
	bP = Fn699(m, K, g, f, int32(uint32(l3)>>4)&1, h, b+312, l8)
	a = m.M
	c = m.StepsLeft
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	if bP == -1 {
		goto A
	}
	bR = *(*int32)(unsafe.Add(a, uint32(b)+316))
	S = bR
e:
	*(*int32)(unsafe.Add(a, _consts[0])) = e
	O = S
c:
	m.G0 = b + 352
	m.StepsLeft = c
	return O
f:
	O = 0
	goto c
B:
	a7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = a7
	O = a7
	goto c
a:
	cq = int32(m.ExcTag)
	cC = int64(m.ExcVals[0])
	m.ExcPending = 0
	if cq == 0 {
		goto C
	}
	m.ExcPending = 1
D:
	m.StepsLeft = c
	return 0
u:
	T = 0
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = 0
	cB = int64(*(*int32)(unsafe.Add(a, _consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cB
	s = base.B2i32(l4 == T)
	if l5 != 0 {
		goto E
	}
	p = b + 296
F:
	if l4 == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = F
	*(*uint8)(unsafe.Add(a, uint32(b)+347)) = uint8(s)
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = p
	m.StepsLeft = c - 1
	a9 = Fn2918(m, l4, b+316)
	a = m.M
	c = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	if a9 != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = F
	*(*uint8)(unsafe.Add(a, uint32(b)+347)) = uint8(s)
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = p
	bb = *(*int32)(unsafe.Add(a, uint32(b)+316))
	ao = 0
	m.StepsLeft = c - 1
	bc = Fn2933(m, bb, 12, ao, ao)
	a = m.M
	c = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(b)+316))
	if bc == 0 {
		O = ap
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = F
	*(*uint8)(unsafe.Add(a, uint32(b)+347)) = uint8(s)
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = p
	m.StepsLeft = c - 1
	be = Fn2924(m, ap, 19)
	a = m.M
	c = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = 0
i:
	G = l0
	I = 0
G:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = F
	*(*uint8)(unsafe.Add(a, uint32(b)+347)) = uint8(s)
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = p
	P = int32(*(*int8)(unsafe.Add(a, uint32(G))))
	if base.B2i32(uint32(P+-48) < 10)|base.B2i32(uint32(P|32+-97) < 26) != 0 {
		goto H
	}
	aq = P&255 + -43
	if 3 < uint32(aq) {
		goto j
	}
	if aq == 1 {
		goto j
	}
H:
	ar = 1
	G = G + ar
	I = I + ar
	goto G
E:
	p = l5
	goto F
I:
	as = 8447624
	at = 3
	if P != 58 {
		goto g
	}
	if uint32(I) < 2 {
		goto g
	}
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(G)+1)))
	if bg != 47 {
		goto g
	}
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(G)+2)))
	if bh != 47 {
		w = l1
		x = l0
		y = as
		z = at
		goto k
	}
	if l0 == 0 {
		goto J
	}
	w = l1 - I + -3
	x = G + 3
	y = l0
	z = I
k:
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = x
	*(*uint8)(unsafe.Add(a, uint32(b)+347)) = uint8(s)
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = p
	bj = 11164880
	au = 0
	t = 5381
	V = au
	J = au
K:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	v = y + V
	av = z + J
	if uint32(av) < 8 {
		goto L
	}
	A = 33
	bk = int32(*(*int8)(unsafe.Add(a, uint32(v))))
	bl = int32(*(*int8)(unsafe.Add(a, uint32(v+1))))
	bm = int32(*(*int8)(unsafe.Add(a, uint32(v+2))))
	bn = int32(*(*int8)(unsafe.Add(a, uint32(v+3))))
	bo = int32(*(*int8)(unsafe.Add(a, uint32(v+4))))
	bp = int32(*(*int8)(unsafe.Add(a, uint32(v+5))))
	bq = int32(*(*int8)(unsafe.Add(a, uint32(v+6))))
	br = int32(*(*int8)(unsafe.Add(a, uint32(v+7))))
	t = (((((((t*A+bk)*A+bl)*A+bm)*A+bn)*A+bo)*A+bp)*A+bq)*A + br
	V = V + 8
	J = J + -8
	goto K
j:
	goto I
g:
	w = l1
	x = l0
	y = as
	z = at
	goto k
J:
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = F
	*(*uint8)(unsafe.Add(a, uint32(b)+347)) = uint8(s)
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = p
	U = 0
	m.StepsLeft = c - 1
	Fn6840(m, U, 2, 8534618, U)
	a = m.M
	c = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	O = U
	goto c
M:
	if ad != 0 {
		goto N
	}
	aG = 31
	if uint32(z) < uint32(aG) {
		goto O
	}
	R = aG
P:
	if R == 0 {
		goto Q
	}
	base.MemoryCopy(m, b+256, y, R)
Q:
	aH = 0
	*(*uint8)(unsafe.Add(a, uint32(b+256+R))) = uint8(aH)
	if l7 == aH {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = x
	*(*uint8)(unsafe.Add(a, uint32(b)+347)) = uint8(s)
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b + 256
	m.StepsLeft = c - 1
	bD = Fn5314(m, 0, 8534251, b+64)
	a = m.M
	c = m.StepsLeft
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l7))) = bD
	goto f
L:
	H = y - J
	switch av {
	default:
		ab = t
	case 1:
		goto S
	case 2:
		aA = t
		aa = H
		goto l
	case 3:
		goto T
	case 4:
		ay = t
		Y = H
		goto m
	case 5:
		goto U
	case 6:
		aw = t
		W = H
		goto n
	case 7:
		goto V
	}
W:
	aD = *(*int32)(unsafe.Add(a, _consts[2]))
	bz = *(*int32)(unsafe.Add(a, _consts[3]))
	aE = aD + (bz|ab)<<2
X:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	if aF != -1 {
		goto Y
	}
	ad = 0
Z:
	goto M
o:
	by = int32(*(*int8)(unsafe.Add(a, uint32(aC))))
	ab = aB*33 + by
	goto W
l:
	bx = int32(*(*int8)(unsafe.Add(a, uint32(aa))))
	aB = aA*33 + bx
	aC = aa + 1
	goto o
p:
	bw = int32(*(*int8)(unsafe.Add(a, uint32(Z))))
	aA = az*33 + bw
	aa = Z + 1
	goto l
m:
	bv = int32(*(*int8)(unsafe.Add(a, uint32(Y))))
	az = ay*33 + bv
	Z = Y + 1
	goto p
q:
	bu = int32(*(*int8)(unsafe.Add(a, uint32(X))))
	ay = ax*33 + bu
	Y = X + 1
	goto m
n:
	bt = int32(*(*int8)(unsafe.Add(a, uint32(W))))
	ax = aw*33 + bt
	X = W + 1
	goto q
V:
	bs = int32(*(*int8)(unsafe.Add(a, uint32(v))))
	aw = t*33 + bs
	W = y - J + 1
	goto n
S:
	aB = t
	aC = H
	goto o
T:
	az = t
	Z = H
	goto p
U:
	ax = t
	X = H
	goto q
Y:
	Q = aD + aF
	bA = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	if bA != ab|-2147483648 {
		goto h
	}
	ac = *(*int32)(unsafe.Add(a, uint32(Q)+20))
	if ac == 0 {
		goto h
	}
	bB = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	if bB != z {
		goto h
	}
	m.StepsLeft = c - 1
	bC = Fn7207(m, ac+16, y, z)
	a = m.M
	c = m.StepsLeft
	if bC == 0 {
		ad = Q
		goto Z
	}
h:
	aE = Q + 12
	goto X
N:
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = x
	*(*uint8)(unsafe.Add(a, uint32(b)+347)) = uint8(s)
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = p
	bG = *(*int32)(unsafe.Add(a, uint32(ad)))
	m.StepsLeft = c - 1
	aI = m.T0[bG].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, y, z, x, w, l4, l2, l3, p, l6)
	a = m.M
	c = m.StepsLeft
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = aI
	if aI == 0 {
		goto f
	}
	bI = 256
	bJ = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 80
	aJ = b + 80
	aK = b + 76
	if aK == 0 {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(aJ)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aK
	f = w
	g = x
	ae = s
	h = p
	e = bJ
	aL = 0
	goto v
O:
	R = z
	goto P
R:
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = x
	*(*uint8)(unsafe.Add(a, uint32(b)+347)) = uint8(s)
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b + 256
	m.StepsLeft = c - 1
	Fn6840(m, 0, 2, 8534251, b+48)
	a = m.M
	c = m.StepsLeft
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	goto f
aa:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int32)(unsafe.Add(a, _consts[0])) = e
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = h
	*(*uint8)(unsafe.Add(a, uint32(b)+347)) = uint8(i)
	cn = *(*int32)(unsafe.Add(a, uint32(b)+316))
	if i != 0 {
		goto ab
	}
	a2 = 19
ac:
	m.StepsLeft = c - 1
	co = Fn2924(m, cn, a2)
	a = m.M
	c = m.StepsLeft
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	goto B
w:
	*(*int32)(unsafe.Add(a, _consts[0])) = e
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = h
	ah = ae & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+347)) = uint8(ah)
	cj = *(*int32)(unsafe.Add(a, uint32(b)+316))
	if ah != 0 {
		goto ad
	}
	a1 = 19
ae:
	m.StepsLeft = c - 1
	ck = Fn2924(m, cj, a1)
	a = m.M
	c = m.StepsLeft
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = h
	*(*uint8)(unsafe.Add(a, uint32(b)+347)) = uint8(ah)
	m.StepsLeft = c - 1
	Fn5330(m, 8515290, 193)
	a = m.M
	c = m.StepsLeft
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = h
	*(*uint8)(unsafe.Add(a, uint32(b)+347)) = uint8(i)
	m.StepsLeft = c - 1
	aN = Fn5425(m, l0)
	a = m.M
	c = m.StepsLeft
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	aO = aN
	n = aN
	o = k
	goto y
z:
	if l3&4 == 0 {
		S = K
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = h
	*(*uint8)(unsafe.Add(a, uint32(b)+347)) = uint8(i)
	m.StepsLeft = c - 1
	bW = Fn700(m, K, g, f, b+312)
	a = m.M
	c = m.StepsLeft
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	if bW == 0 {
		goto af
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+312))
	if l7 == 0 {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(l7))) = C
	l = d
	goto b
A:
	B = *(*int32)(unsafe.Add(a, uint32(b)+312))
	if l7 != 0 {
		*(*int32)(unsafe.Add(a, uint32(l7))) = B
		l = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = h
	*(*uint8)(unsafe.Add(a, uint32(b)+347)) = uint8(i)
	if B != 0 {
		goto ah
	}
	aP = 8439244
ai:
	*(*int32)(unsafe.Add(a, uint32(b))) = aP
	m.StepsLeft = c - 1
	Fn6840(m, 0, 2, 8434513, b)
	a = m.M
	c = m.StepsLeft
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	if B == 0 {
		l = d
		goto b
	}
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(B)+4)))
	if bT&64 != 0 {
		l = d
		goto b
	}
	bU = *(*int32)(unsafe.Add(a, uint32(B)))
	aQ = bU + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aQ
	if aQ != 0 {
		l = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = h
	*(*uint8)(unsafe.Add(a, uint32(b)+347)) = uint8(i)
	m.StepsLeft = c - 1
	Fn5416(m, B)
	a = m.M
	c = m.StepsLeft
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	l = d
	goto b
ah:
	aP = B + 16
	goto ai
af:
	if l3&8 == 0 {
		goto r
	}
	af = 32
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+316))
	aT = *(*int32)(unsafe.Add(a, uint32(b2)+92))
	if aT == 0 {
		q = d
		N = af
		goto d
	}
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+16))
	if aU == 0 {
		q = d
		N = af
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = h
	*(*uint8)(unsafe.Add(a, uint32(b)+347)) = uint8(i)
	aV = 8407716
	aW = 8470659
	b3 = *(*int32)(unsafe.Add(a, uint32(aU)+8))
	m.StepsLeft = c - 1
	b4 = Fn7221(m, aV)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	aX = Fn5196(m, b3, aV, b4)
	a = m.M
	c = m.StepsLeft
	if aX != 0 {
		goto aj
	}
	L = 0
ak:
	if L == 0 {
		q = d
		N = af
		goto d
	}
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(L)+8)))
	if b8 != 4 {
		goto al
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(L)))
	q = d
	N = b9
d:
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = h
	*(*uint8)(unsafe.Add(a, uint32(b)+347)) = uint8(i)
	cb = *(*int32)(unsafe.Add(a, uint32(b)+316))
	m.StepsLeft = c - 1
	cc = Fn701(m, cb, N, b+312)
	a = m.M
	c = m.StepsLeft
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	if cc == 0 {
		goto r
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+312))
	if l7 == 0 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(l7))) = D
	l = q
	goto b
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = h
	*(*uint8)(unsafe.Add(a, uint32(b)+347)) = uint8(i)
	if C != 0 {
		goto an
	}
	aR = 8439244
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aR
	m.StepsLeft = c - 1
	Fn6840(m, 0, 2, 8434554, b+32)
	a = m.M
	c = m.StepsLeft
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	if C == 0 {
		l = d
		goto b
	}
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(C)+4)))
	if bZ&64 != 0 {
		l = d
		goto b
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(C)))
	aS = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aS
	if aS != 0 {
		l = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = h
	*(*uint8)(unsafe.Add(a, uint32(b)+347)) = uint8(i)
	m.StepsLeft = c - 1
	Fn5416(m, C)
	a = m.M
	c = m.StepsLeft
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	l = d
	goto b
an:
	aR = C + 16
	goto ao
r:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+316))
	ci = *(*int32)(unsafe.Add(a, uint32(ag)+76))
	*(*int32)(unsafe.Add(a, uint32(ag)+76)) = ci | 1024
	S = ag
	goto e
aj:
	b5 = *(*int32)(unsafe.Add(a, uint32(aX)))
	m.StepsLeft = c - 1
	b6 = Fn7221(m, aW)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	b7 = Fn5196(m, b5, aW, b6)
	a = m.M
	c = m.StepsLeft
	L = b7
	goto ak
al:
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = h
	*(*uint8)(unsafe.Add(a, uint32(b)+347)) = uint8(i)
	m.StepsLeft = c - 1
	aY = Fn5109(m, L, 0)
	a = m.M
	c = m.StepsLeft
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	q = aY
	N = aY
	goto d
am:
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = h
	*(*uint8)(unsafe.Add(a, uint32(b)+347)) = uint8(i)
	if D != 0 {
		goto ap
	}
	aZ = 8439244
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aZ
	m.StepsLeft = c - 1
	Fn6840(m, 0, 2, 8434534, b+16)
	a = m.M
	c = m.StepsLeft
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	if D == 0 {
		l = q
		goto b
	}
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(D)+4)))
	if cf&64 != 0 {
		l = q
		goto b
	}
	cg = *(*int32)(unsafe.Add(a, uint32(D)))
	a0 = cg + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = a0
	if a0 != 0 {
		l = q
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = h
	*(*uint8)(unsafe.Add(a, uint32(b)+347)) = uint8(i)
	m.StepsLeft = c - 1
	Fn5416(m, D)
	a = m.M
	c = m.StepsLeft
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	l = q
	goto b
ap:
	aZ = D + 16
	goto aq
ad:
	a1 = 3
	goto ae
ab:
	a2 = 3
	goto ac
C:
	a3 = int32(cC)
	m.G0 = b
	a4 = *(*int32)(unsafe.Add(a, uint32(a3+4)))
	ai = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = b + 76
	a6 = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	if a6 == 0 {
		goto s
	}
	if a5 == 0 {
		goto s
	}
	cr = *(*int32)(unsafe.Add(a, uint32(ai)))
	if cr == a5 {
		goto ar
	}
	aj = 0
as:
	if aj != 0 {
		cs = *(*int32)(unsafe.Add(a, uint32(b)+348))
		ct = int32(*(*uint8)(unsafe.Add(a, uint32(b)+347)))
		cu = *(*int32)(unsafe.Add(a, uint32(b)+340))
		cv = *(*int32)(unsafe.Add(a, uint32(b)+336))
		cw = *(*int32)(unsafe.Add(a, uint32(b)+332))
		cx = *(*int32)(unsafe.Add(a, uint32(b)+328))
		cy = *(*int32)(unsafe.Add(a, uint32(b)+324))
		cz = *(*int32)(unsafe.Add(a, uint32(b)+320))
		ak = aj
		E = cv
		F = cu
		al = ct
		am = cs
		j = cy
		d = cz
		k = cx
		r = cw
		an = a4
		goto t
	}
	m.StepsLeft = c - 1
	Fn6904(m, ai, a4)
	a = m.M
	c = m.StepsLeft
	cA = m.ExcPending
	if cA != 0 {
		goto D
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	aj = a6
	goto as
}
func Fn730(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var b, e, f, h, q, k, K, y, L, r, N, O, z, an, s, P int32
	var A, Q, l, R, S, T, ao, n, U, V, W, B, X, C, D, E int32
	var Y, F, o, p, Z, G, t, aa, ab, ac, i, ad, H, u, I, ae int32
	var g, j, v, af, ag, w, ah, ai, aj, x, ak, ap, J, al, am, aq int32
	var c, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(l4))) = 0
	if l2 == b {
		*(*int32)(unsafe.Add(a, uint32(l3))) = l2 + 1
		*(*int32)(unsafe.Add(a, uint32(l4))) = -1
		return 0
	}
	e = l2 - b
	switch l0 {
	case 0:
		goto s
	default:
	case 9:
		goto t
	case 10:
		goto u
	case 11:
		goto v
	case 12:
		goto w
	case 13:
		goto x
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l1+b))))
	c = b + 1
	d = aq
a:
	*(*int32)(unsafe.Add(a, uint32(l3))) = c
	return d
g:
	*(*int32)(unsafe.Add(a, uint32(l3))) = b + 2
	*(*int32)(unsafe.Add(a, uint32(l4))) = -1
	return 0
h:
	if t == 255 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = G
	*(*int32)(unsafe.Add(a, uint32(l4))) = -1
	return 0
i:
	*(*int32)(unsafe.Add(a, uint32(l3))) = ab
	*(*int32)(unsafe.Add(a, uint32(l4))) = -1
	return 0
j:
	if p != 255 {
		c = ab
		d = p
		goto a
	}
	goto i
x:
	g = l1 + b
	j = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if 93 < uint32((j+95)&255) {
		goto y
	}
	if 1 < uint32(e) {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = b + 1
	*(*int32)(unsafe.Add(a, uint32(l4))) = -1
	return 0
w:
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l1+b))))
	if uint32((i+127)&255) < 31 {
		goto A
	}
	if 28 < uint32((i+32)&255) {
		goto B
	}
A:
	ad = 1
	H = b + ad
	if uint32(ad) < uint32(e) {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = H
	*(*int32)(unsafe.Add(a, uint32(l4))) = -1
	return 0
u:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l1+b))))
	if 93 < uint32((p+95)&255) {
		goto D
	}
	Z = 1
	G = b + Z
	if uint32(Z) < uint32(e) {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = G
	*(*int32)(unsafe.Add(a, uint32(l4))) = -1
	return 0
v:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l1+b))))
	if 125 < uint32((E+127)&255) {
		goto F
	}
	Y = 1
	F = b + Y
	if uint32(Y) < uint32(e) {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = F
	*(*int32)(unsafe.Add(a, uint32(l4))) = -1
	return 0
t:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l1+b))))
	if 125 < uint32((B+127)&255) {
		goto H
	}
	X = 1
	C = b + X
	if uint32(X) < uint32(e) {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = C
	*(*int32)(unsafe.Add(a, uint32(l4))) = -1
	return 0
s:
	f = l1 + b
	h = int32(*(*int8)(unsafe.Add(a, uint32(f))))
	q = h & 255
	if !(h < 0) {
		c = b + 1
		d = q
		goto a
	}
	if !(4294967233 < uint32(h)) {
		*(*int32)(unsafe.Add(a, uint32(l3))) = b + 1
		*(*int32)(unsafe.Add(a, uint32(l4))) = -1
		return 0
	}
	if 4294967263 < uint32(h) {
		goto J
	}
	if 1 < uint32(e) {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = b + 1
	*(*int32)(unsafe.Add(a, uint32(l4))) = -1
	return 0
J:
	if 4294967279 < uint32(h) {
		goto L
	}
	if uint32(e) < 3 {
		goto M
	}
	r = int32(*(*int8)(unsafe.Add(a, uint32(f+1))))
	if -65 < r {
		s = r
		goto c
	}
	N = int32(*(*int8)(unsafe.Add(a, uint32(f+2))))
	if -64 <= N {
		s = r
		goto c
	}
	O = q << 12 & 61440
	z = r&63<<6 | O
	if 2047 < uint32(z) {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = b + 3
	*(*int32)(unsafe.Add(a, uint32(l4))) = -1
	return 0
K:
	k = int32(*(*int8)(unsafe.Add(a, uint32(f+1))))
	if k < -64 {
		goto O
	}
	if k <= -1 {
		goto P
	}
	y = 1
k:
	*(*int32)(unsafe.Add(a, uint32(l3))) = y + b
	*(*int32)(unsafe.Add(a, uint32(l4))) = -1
	return 0
O:
	L = q << 6 & 1984
	if 127 < uint32(L) {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = b + 2
	*(*int32)(unsafe.Add(a, uint32(l4))) = -1
	return 0
P:
	if !(4294967234 <= uint32(k)) {
		y = 2
		goto k
	}
	if uint32(k) < 4294967285 {
		goto R
	}
	K = 2
S:
	y = K
	goto k
R:
	K = 1
	goto S
Q:
	c = b + 2
	d = L | k&63
	goto a
L:
	if 4294967284 < uint32(h) {
		goto T
	}
	if uint32(e) < 4 {
		goto U
	}
	l = int32(*(*int8)(unsafe.Add(a, uint32(f+1))))
	if -65 < l {
		n = l
		goto b
	}
	R = int32(*(*int8)(unsafe.Add(a, uint32(f+2))))
	if -65 < R {
		n = l
		goto b
	}
	S = int32(*(*int8)(unsafe.Add(a, uint32(f+3))))
	if -64 <= S {
		n = l
		goto b
	}
	T = l&63<<12 | q<<18&1835008
	if 4293918719 < uint32(T+-1114112) {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = b + 4
	*(*int32)(unsafe.Add(a, uint32(l4))) = -1
	return 0
N:
	A = b + 3
	Q = z | N&63
	if uint32(z) < 55296 {
		c = A
		d = Q
		goto a
	}
	if 57343 < uint32(O) {
		c = A
		d = Q
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = A
	*(*int32)(unsafe.Add(a, uint32(l4))) = -1
	return 0
W:
	if uint32(e) < 3 {
		goto l
	}
	P = int32(*(*int8)(unsafe.Add(a, uint32(f+2))))
	if -1 < P {
		goto l
	}
	if 50 < uint32((P+62)&255) {
		goto X
	}
l:
	*(*int32)(unsafe.Add(a, uint32(l3))) = b + 2
	*(*int32)(unsafe.Add(a, uint32(l4))) = -1
	return 0
d:
	*(*int32)(unsafe.Add(a, uint32(l3))) = b + 1
	*(*int32)(unsafe.Add(a, uint32(l4))) = -1
	return 0
c:
	if -1 < base.I32_extend8_s(s) {
		goto d
	}
	if 50 < uint32((s+62)&255) {
		goto W
	}
	goto d
M:
	if e != 2 {
		goto d
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(f+1))))
	s = an
	goto c
X:
	*(*int32)(unsafe.Add(a, uint32(l3))) = b + 3
	*(*int32)(unsafe.Add(a, uint32(l4))) = -1
	return 0
T:
	*(*int32)(unsafe.Add(a, uint32(l3))) = b + 1
	*(*int32)(unsafe.Add(a, uint32(l4))) = -1
	return 0
V:
	W = 63
	c = b + 4
	d = R&W<<6 | S&W | T
	goto a
Y:
	if e == 2 {
		goto m
	}
	U = int32(*(*int8)(unsafe.Add(a, uint32(f+2))))
	if -1 < U {
		goto m
	}
	if 50 < uint32((U+62)&255) {
		goto Z
	}
m:
	*(*int32)(unsafe.Add(a, uint32(l3))) = b + 2
	*(*int32)(unsafe.Add(a, uint32(l4))) = -1
	return 0
e:
	*(*int32)(unsafe.Add(a, uint32(l3))) = b + 1
	*(*int32)(unsafe.Add(a, uint32(l4))) = -1
	return 0
b:
	if -1 < base.I32_extend8_s(n) {
		goto e
	}
	if 50 < uint32((n+62)&255) {
		goto Y
	}
	goto e
U:
	if uint32(e) < 2 {
		goto e
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(f+1))))
	n = ao
	goto b
Z:
	if uint32(e) < 4 {
		goto n
	}
	V = int32(*(*int8)(unsafe.Add(a, uint32(f+3))))
	if -1 < V {
		goto n
	}
	if 50 < uint32((V+62)&255) {
		goto aa
	}
n:
	*(*int32)(unsafe.Add(a, uint32(l3))) = b + 3
	*(*int32)(unsafe.Add(a, uint32(l4))) = -1
	return 0
aa:
	*(*int32)(unsafe.Add(a, uint32(l3))) = b + 4
	*(*int32)(unsafe.Add(a, uint32(l4))) = -1
	return 0
H:
	c = b + 1
	d = B
	goto a
I:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l1+C))))
	if uint32((D+-64)&255) < 63 {
		goto ab
	}
	if 93 < uint32((D+95)&255) {
		goto ac
	}
ab:
	c = b + 2
	d = B<<8 | D
	goto a
ac:
	*(*int32)(unsafe.Add(a, uint32(l3))) = C
	*(*int32)(unsafe.Add(a, uint32(l4))) = -1
	return 0
F:
	c = b + 1
	d = E
	goto a
G:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l1+F))))
	if uint32((o+-64)&255) < 63 {
		goto ad
	}
	if 93 < uint32((o+95)&255) {
		goto ae
	}
ad:
	c = b + 2
	d = E<<8 | o
	goto a
ae:
	if o == 128 {
		goto af
	}
	if o != 255 {
		*(*int32)(unsafe.Add(a, uint32(l3))) = F
		*(*int32)(unsafe.Add(a, uint32(l4))) = -1
		return 0
	}
af:
	*(*int32)(unsafe.Add(a, uint32(l3))) = b + 2
	*(*int32)(unsafe.Add(a, uint32(l4))) = -1
	return 0
D:
	ab = b + 1
	ac = p + -142
	if 18 < uint32(ac) {
		goto j
	}
	if int32(1)<<(uint(ac)%32)&262147 == 0 {
		goto j
	}
	goto i
E:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l1+G))))
	if !(93 < uint32((t+95)&255)) {
		c = b + 2
		d = p<<8 | t
		goto a
	}
	aa = t + -142
	if 18 < uint32(aa) {
		goto h
	}
	if int32(1)<<(uint(aa)%32)&262147 == 0 {
		goto h
	}
	goto g
B:
	I = b + 1
	ae = base.I32_extend8_s(i)
	if -1 < ae {
		c = I
		d = i
		goto a
	}
	if uint32((ae+95)&255) < 63 {
		c = I
		d = i
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = I
	*(*int32)(unsafe.Add(a, uint32(l4))) = -1
	return 0
C:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l1+H))))
	if u == 127 {
		goto ag
	}
	if !(188 < uint32((u+-64)&255)) {
		c = b + 2
		d = i<<8 | u
		goto a
	}
ag:
	if !(252 < uint32(u)) {
		*(*int32)(unsafe.Add(a, uint32(l3))) = H
		*(*int32)(unsafe.Add(a, uint32(l4))) = -1
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = b + 2
	*(*int32)(unsafe.Add(a, uint32(l4))) = -1
	return 0
y:
	switch j + -142 {
	case 0:
		goto ah
	case 1:
		goto ai
	default:
	}
	if j == 160 {
		goto o
	}
	if j == 255 {
		goto o
	}
	c = b + 1
	d = j
	goto a
z:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(g+1))))
	if uint32((v+95)&255) < 94 {
		goto aj
	}
	if v != 255 {
		goto ak
	}
	af = 2
al:
	if v != 160 {
		goto am
	}
	ag = 2
an:
	*(*int32)(unsafe.Add(a, uint32(l3))) = ag + b
	*(*int32)(unsafe.Add(a, uint32(l4))) = -1
	return 0
aj:
	c = b + 2
	d = j<<8 | v
	goto a
ak:
	af = 1
	goto al
am:
	ag = af
	goto an
o:
	*(*int32)(unsafe.Add(a, uint32(l3))) = b + 1
	*(*int32)(unsafe.Add(a, uint32(l4))) = -1
	return 0
ai:
	if uint32(e) < 3 {
		goto ao
	}
	aj = 1
	x = int32(*(*uint8)(unsafe.Add(a, uint32(g+aj))))
	if uint32((x+aj)&255) < 162 {
		J = x
		goto f
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(g+2))))
	if uint32((ak+1)&255) < 162 {
		J = x
		goto f
	}
	c = b + 3
	d = x<<8 | ak | 9371648
	goto a
ah:
	if !(1 < uint32(e)) {
		*(*int32)(unsafe.Add(a, uint32(l3))) = b + 1
		*(*int32)(unsafe.Add(a, uint32(l4))) = -1
		return 0
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(g+1))))
	if uint32((w+95)&255) < 63 {
		goto ap
	}
	if w != 255 {
		goto aq
	}
	ah = 2
ar:
	if w != 160 {
		goto as
	}
	ai = 2
at:
	*(*int32)(unsafe.Add(a, uint32(l3))) = ai + b
	*(*int32)(unsafe.Add(a, uint32(l4))) = -1
	return 0
ap:
	c = b + 2
	d = w | 36352
	goto a
aq:
	ah = 1
	goto ar
as:
	ai = ah
	goto at
p:
	if uint32(e) < 3 {
		goto au
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(g+2))))
	if am == 160 {
		goto q
	}
	if am == 255 {
		goto q
	}
au:
	*(*int32)(unsafe.Add(a, uint32(l3))) = b + 2
	*(*int32)(unsafe.Add(a, uint32(l4))) = -1
	return 0
r:
	*(*int32)(unsafe.Add(a, uint32(l3))) = b + 1
	*(*int32)(unsafe.Add(a, uint32(l4))) = -1
	return 0
f:
	al = J & 255
	if al == 160 {
		goto p
	}
	if al == 255 {
		goto p
	}
	goto r
ao:
	if e != 2 {
		goto r
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(g+1))))
	J = ap
	goto f
q:
	*(*int32)(unsafe.Add(a, uint32(l3))) = b + 3
	*(*int32)(unsafe.Add(a, uint32(l4))) = -1
	return 0
}
func Fn1641(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var kS, c, gs, gt, kT, dp, gu, gv, aW, gw, gx, dq, al, dr, aX, gy int32
	var gz, gA, gB, a7, a8, gC, gD, kU, gE, kV, gF, gG, gH, gI, ds, B int32
	var gJ, kW, kX, D, dt, kY, kZ, du, dv, gK, k0, gL, gM, gN, dw, dx int32
	var k1, dy, gO, a9, gP, k2, ba, k3, bb, k4, gQ, bc, k5, dz, am, gR int32
	var gS, gT, gU, dA, gV, gW, gX, dB, gY, gZ, k6, aY, e, g0, dC, k7 int32
	var k8, k9, dD, g1, dE, dF, g, dG, dH, dI, g2, f, g3, g4, bd, be int32
	var la, dJ, i, dK, dL, g5, j, bf, bg, g6, an, dM, g7, lb, dN, ao int32
	var E, g8, bh, dO, dP, g9, ha, dQ, hb, bi, dR, hc, dS, bj, dT, k int32
	var bk, bl, hd, ap, dU, he, lc, dV, aq, F, hf, bm, dW, dX, hg, hh int32
	var dY, hi, bn, dZ, hj, d0, bo, d1, hk, l, bp, bq, hl, ar, d2, hm int32
	var ld, d3, as, G, hn, br, d4, d5, ho, hp, d6, hq, bs, d7, hr, d8 int32
	var bt, d9, n, bu, bv, hs, at, ea, ht, le, eb, au, H, hu, bw, ec int32
	var ed, hv, hw, ee, hx, bx, ef, hy, eg, by, eh, o, bz, bA, hz, av int32
	var ei, hA, lf, ej, aw, I, hB, bB, ek, el, hC, hD, em, hE, bC, en int32
	var hF, eo, bD, ep, X, d, hG, bE, Y, hH, hI, bF, eq, hJ, bG, hK int32
	var hL, hM, hN, hO, hP, hQ, hR, aZ, hS, hT, Z, bH, p, bI, bJ, hU int32
	var ax, er, hV, lg, es, ay, J, hW, bK, et, eu, hX, hY, ev, hZ, bL int32
	var ew, h0, ex, bM, ey, q, bN, bO, h1, az, ez, h2, lh, eA, aA, K int32
	var h3, bP, eB, eC, h4, h5, eD, h6, bQ, eE, h7, eF, bR, eG, bS, bT int32
	var r, bU, bV, h8, aB, eH, h9, li, eI, aC, L, ia, bW, eJ, eK, ib int32
	var ic, eL, id, bX, eM, ie, eN, bY, eO, s, bZ, b0, ig, aD, eP, ih int32
	var lj, eQ, aE, N, ii, b1, eR, eS, ij, ik, eT, il, b2, eU, im, eV int32
	var b3, eW, aa, in, b4, ab, io, ip, b5, eX, iq, b6, ir, is, it, iu int32
	var iv, iw, ix, iy, a0, iz, iA, eY, t, b7, b8, iB, aF, eZ, iC, lk int32
	var e0, aG, O, iD, b9, e1, e2, iE, iF, e3, iG, ca, e4, iH, e5, cb int32
	var e6, ac, C, iI, cc, ad, iJ, iK, cd, e7, iL, ce, iM, iN, iO, iP int32
	var iQ, iR, iS, iT, a1, iU, iV, ll, lm, e8, iW, h, ae, a2, iX, e9 int32
	var ln, u, cf, cg, iY, aH, fa, iZ, lo, fb, aI, P, i0, ch, fc, fd int32
	var i1, i2, fe, i3, ci, ff, i4, fg, cj, fh, af, i5, ck, ag, i6, i7 int32
	var cl, fi, i8, cm, i9, ja, jb, jc, jd, je, jf, jg, a3, jh, ji, aJ int32
	var Q, lp, lq, jj, jk, v, cn, co, jl, aK, fj, jm, lr, fk, aL, R int32
	var jn, cp, fl, fm, jo, jp, fn, jq, cq, fo, jr, fp, cr, fq, cs, w int32
	var ct, cu, js, aM, fr, jt, ls, fs, aN, S, ju, cv, ft, fu, jv, jw int32
	var fv, jx, cw, fw, jy, fx, cx, fy, x, cy, cz, jz, aO, fz, jA, lt int32
	var fA, aP, T, jB, cA, fB, fC, jC, jD, fD, jE, cB, fE, jF, fF, cC int32
	var fG, y, cD, cE, jG, aQ, fH, jH, lu, fI, aR, U, jI, cF, fJ, fK int32
	var jJ, jK, fL, jL, cG, fM, jM, fN, cH, fO, cI, z, cJ, cK, jN, aS int32
	var fP, jO, lv, fQ, aT, V, jP, cL, fR, fS, jQ, jR, fT, jS, cM, fU int32
	var jT, fV, cN, fW, A, cO, cP, jU, aU, fX, jV, lw, fY, aV, W, jW int32
	var cQ, fZ, f0, jX, jY, f1, jZ, cR, f2, j0, f3, cS, f4, ah, j1, cT int32
	var ai, j2, j3, cU, f5, j4, cV, j5, j6, j7, j8, j9, ka, kb, kc, a4 int32
	var kd, ke, cW, kf, kg, cX, kh, lx, ki, f6, kj, kk, kl, ly, cY, km int32
	var kn, f7, a5, ko, lz, kp, f8, f9, lA, kq, kr, lB, lC, lD, cZ, c0 int32
	var ga, ks, lE, lF, lG, lH, c1, gb, c2, kt, lI, lJ, lK, lL, c3, c4 int32
	var gc, gd, ku, lM, lN, lO, lP, c5, ge, c6, kv, lQ, lR, lS, lT, c7 int32
	var gf, c8, kw, lU, lV, lW, lX, c9, da, gg, gh, kx, lY, lZ, l4, l5 int32
	var db, gi, dc, ky, l6, l7, l8, l9, dd, gj, de, kz, ma, mb, mc, md int32
	var df, dg, gk, gl, kA, me, mf, mg, mh, dh, gm, di, kB, mi, mj, dj int32
	var dk, gn, kC, mk, kD, ml, gp, aj, kE, dl, ak, kF, kG, dm, gq, kH int32
	var dn, kI, kJ, kK, kL, kM, kN, kO, kP, a6, kQ, kR, mm, mn, mo, gr int32
	var do, mp, mq, mr, ms int64
	_ = kW
	kS = m.G0
	c = kS - 416
	m.G0 = c
	gs = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if gs == 36 {
		goto aY
	}
	dp = 36 - gs
g:
	gu = 0
	if dp != 0 {
		goto aZ
	}
	gv = 3
a0:
	aW = l1 + gv
	gw = 9199301
	gx = int32(*(*uint8)(unsafe.Add(a, uint32(aW))))
	if gx != 0 {
		goto a1
	}
	gC = gw
	gD = 0
a2:
	kU = int32(*(*uint8)(unsafe.Add(a, uint32(gC))))
	if gD-kU == 0 {
		goto a3
	}
	ds = 5000
	B = aW
	gJ = 0
a4:
	kW = 8564967
	kX = m.G0
	D = kX - 32
	m.G0 = D
	dt = int32(*(*uint8)(unsafe.Add(a, _consts[4])))
	if dt == 0 {
		goto a5
	}
	kY = int32(*(*uint8)(unsafe.Add(a, _consts[5])))
	if kY != 0 {
		goto a6
	}
a5:
	m.StepsLeft = b - 1
	kZ = Fn7212(m, B, base.I32_extend8_s(dt))
	a = m.M
	b = m.StepsLeft
	a9 = kZ
d:
	m.G0 = D + 32
	gP = a9 - B
	if l0&3 == 0 {
		am = l0
		goto b
	}
	k2 = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if k2 != 0 {
		goto a7
	}
	e = l0 - l0
a8:
	if l0&3 != 0 {
		goto a9
	}
	g0 = 0
	g = l0
	dG = c
	dH = gu
	dI = g0
	g2 = g0
ba:
	if uint32(gP) < 16 {
		goto bb
	}
	f = 16
bc:
	g3 = B & 3
	if g3 != 0 {
		goto bd
	}
	g4 = 0
	dJ = dG
	i = B
	dK = g4
	dL = g4
be:
	*(*int64)(unsafe.Add(a, uint32(c)+204)) = 6620516960021240235
	*(*int64)(unsafe.Add(a, uint32(c)+196)) = -7276294671082564993
	*(*int64)(unsafe.Add(a, uint32(c)+188)) = -6534734903820487822
	*(*int64)(unsafe.Add(a, uint32(c)+180)) = -4942790177982912921
	g5 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+220)) = g5
	*(*int64)(unsafe.Add(a, uint32(c)+212)) = 0
	j = c + 180
	bf = *(*int32)(unsafe.Add(a, uint32(j)+40))
	if bf == g5 {
		ao = g
		E = e
		goto bf
	}
	bg = c + 224
	g6 = 128 - bf
	if uint32(g6) < uint32(e) {
		goto bg
	}
	an = e
bh:
	if an == 0 {
		goto bi
	}
	base.MemoryCopy(m, bg+bf, g, an)
bi:
	dM = an + bf
	*(*int32)(unsafe.Add(a, uint32(j)+40)) = dM
	if uint32(dM) < 65 {
		goto h
	}
	g7 = dM & -64
	m.StepsLeft = b - 1
	Fn1644(m, bg, g7, j)
	a = m.M
	b = m.StepsLeft
	lb = *(*int32)(unsafe.Add(a, uint32(j)+40))
	dN = lb & 63
	*(*int32)(unsafe.Add(a, uint32(j)+40)) = dN
	if dN == 0 {
		goto h
	}
	base.MemoryCopy(m, bg, bg+g7, dN)
h:
	ao = g + an
	E = e - an
bf:
	if uint32(E) < 64 {
		ha = ao
		dQ = E
		goto i
	}
	if ao&3 == 0 {
		goto bj
	}
	g8 = c + 224
	bh = ao
	dO = E
bk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(dO) < 65 {
		goto bl
	}
	dP = 64
	base.MemoryCopy(m, g8, bh, dP)
	m.StepsLeft = b - 1
	Fn1644(m, g8, dP, j)
	a = m.M
	b = m.StepsLeft
	bh = bh + dP
	dO = dO + -64
	goto bk
aY:
	gt = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if gt != 53 {
		dp = 53 - gt
		goto g
	}
	kT = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	dp = 36 - kT
	goto g
e:
	m.G0 = c + 416
	m.StepsLeft = b
	return gr
bm:
	gr = 0
	goto e
a3:
	m.StepsLeft = b - 1
	gE = Fn7203(m, aW+7, c+180, 10)
	a = m.M
	b = m.StepsLeft
	kV = m.ExcPending
	if kV != 0 {
		goto a
	}
	gF = *(*int32)(unsafe.Add(a, uint32(c)+180))
	gG = int32(*(*uint8)(unsafe.Add(a, uint32(gF))))
	if gG != 36 {
		gH = 5000
		gI = aW
		goto bn
	}
	if uint32(gE+-1000000000) < 3294968296 {
		goto bm
	}
	gH = gE
	gI = gF + 1
bn:
	ds = gH
	B = gI
	gJ = base.B2i32(gG == 36)
	goto a4
aZ:
	gv = gu
	goto a0
a1:
	dq = aW + 1
	al = gw
	dr = 6
	aX = gx
bo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gy = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	if aX&255 != gy {
		a7 = al
		a8 = aX
		goto f
	}
	if gy == 0 {
		a7 = al
		a8 = aX
		goto f
	}
	if dr == 0 {
		a7 = al
		a8 = aX
		goto f
	}
	gz = 1
	gA = al + gz
	gB = int32(*(*uint8)(unsafe.Add(a, uint32(dq))))
	if gB != 0 {
		dq = dq + gz
		al = gA
		dr = dr + -1
		aX = gB
		goto bo
	}
	a7 = gA
	a8 = 0
f:
	gC = a7
	gD = a8 & 255
	goto a2
a:
	m.StepsLeft = b
	return 0
a6:
	do = 0
	*(*int64)(unsafe.Add(a, uint32(D)+24)) = do
	*(*int64)(unsafe.Add(a, uint32(D)+16)) = do
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = do
	*(*int64)(unsafe.Add(a, uint32(D))) = do
	du = 8564968
	dv = dt
bp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gK = D + int32(uint32(dv)>>3)&28
	k0 = *(*int32)(unsafe.Add(a, uint32(gK)))
	gL = 1
	*(*int32)(unsafe.Add(a, uint32(gK))) = int32(int64(k0) | int64(gL<<(uint(dv)%32)))
	gM = int32(*(*uint8)(unsafe.Add(a, uint32(du))))
	if gM != 0 {
		du = du + gL
		dv = gM
		goto bp
	}
	gN = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if gN == 0 {
		a9 = B
		goto d
	}
	dw = B
	dx = gN
bq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k1 = *(*int32)(unsafe.Add(a, uint32(D+int32(uint32(dx)>>3)&28)))
	if int32(uint32(k1)>>(uint(dx)%32))&1 != 0 {
		a9 = dw
		goto d
	}
	dy = dw + 1
	gO = int32(*(*uint8)(unsafe.Add(a, uint32(dy))))
	if gO != 0 {
		dw = dy
		dx = gO
		goto bq
	}
	a9 = dy
	goto d
c:
	e = aY - l0
	goto a8
b:
	gR = am + -5
	gS = am + -4
br:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gT = 4
	gU = gR + gT
	dA = gS + gT
	gV = *(*int32)(unsafe.Add(a, uint32(dA)))
	gW = -2139062144
	if (16843008-gV|gV)&gW == gW {
		gR = gU
		gS = dA
		goto br
	}
	gX = gU
	dB = dA
bs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gY = 1
	gZ = gX + gY
	k6 = int32(*(*uint8)(unsafe.Add(a, uint32(dB))))
	if k6 != 0 {
		gX = gZ
		dB = dB + gY
		goto bs
	}
	aY = gZ
	goto c
a7:
	ba = l0 + 1
	if ba&3 == 0 {
		am = ba
		goto b
	}
	k3 = int32(*(*uint8)(unsafe.Add(a, uint32(ba))))
	if k3 == 0 {
		aY = ba
		goto c
	}
	bb = l0 + 2
	if bb&3 == 0 {
		am = bb
		goto b
	}
	k4 = int32(*(*uint8)(unsafe.Add(a, uint32(bb))))
	if k4 == 0 {
		aY = bb
		goto c
	}
	gQ = 3
	bc = l0 + gQ
	if bc&gQ == 0 {
		am = bc
		goto b
	}
	k5 = int32(*(*uint8)(unsafe.Add(a, uint32(bc))))
	if k5 == 0 {
		aY = bc
		goto c
	}
	dz = l0 + 4
	if dz&3 != 0 {
		aY = dz
		goto c
	}
	am = dz
	goto b
a9:
	dC = e + 4
	k7 = base.B2i32(uint32(dC) < 32769)
	if uint32(dC) < 32769 {
		goto bt
	}
	m.StepsLeft = b - 1
	k8 = Fn5415(m, dC)
	a = m.M
	b = m.StepsLeft
	k9 = m.ExcPending
	if k9 != 0 {
		goto a
	}
	g1 = c
	dE = k8
bu:
	dF = dE&-4 + 4
	if e == 0 {
		goto bv
	}
	base.MemoryCopy(m, dF, l0, e)
bv:
	g = dF
	dG = g1
	dH = dF
	dI = dE
	g2 = k7
	goto ba
bt:
	dD = c - (e+19)&-16
	m.G0 = dD
	g1 = dD
	dE = dD
	goto bu
bb:
	f = gP
	goto bc
bd:
	bd = dG - (f+20)&-16
	be = bd + 4
	m.G0 = bd
	if f == 0 {
		goto bw
	}
	base.MemoryCopy(m, be, B, f)
bw:
	la = 0
	*(*uint8)(unsafe.Add(a, uint32(be+f))) = uint8(la)
	dJ = bd
	i = be
	dK = be
	dL = bd
	goto be
bx:
	k = c + 180
	bk = *(*int32)(unsafe.Add(a, uint32(k)+40))
	if bk == 0 {
		aq = i
		F = f
		goto by
	}
	bl = c + 224
	hd = 128 - bk
	if uint32(hd) < uint32(f) {
		goto bz
	}
	ap = f
bA:
	if ap == 0 {
		goto bB
	}
	base.MemoryCopy(m, bl+bk, i, ap)
bB:
	dU = ap + bk
	*(*int32)(unsafe.Add(a, uint32(k)+40)) = dU
	if uint32(dU) < 65 {
		goto j
	}
	he = dU & -64
	m.StepsLeft = b - 1
	Fn1644(m, bl, he, k)
	a = m.M
	b = m.StepsLeft
	lc = *(*int32)(unsafe.Add(a, uint32(k)+40))
	dV = lc & 63
	*(*int32)(unsafe.Add(a, uint32(k)+40)) = dV
	if dV == 0 {
		goto j
	}
	base.MemoryCopy(m, bl, bl+he, dV)
j:
	aq = i + ap
	F = f - ap
by:
	if uint32(F) < 64 {
		hh = aq
		dY = F
		goto k
	}
	if aq&3 == 0 {
		goto bC
	}
	hf = c + 224
	bm = aq
	dW = F
bD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(dW) < 65 {
		goto bE
	}
	dX = 64
	base.MemoryCopy(m, hf, bm, dX)
	m.StepsLeft = b - 1
	Fn1644(m, hf, dX, k)
	a = m.M
	b = m.StepsLeft
	bm = bm + dX
	dW = dW + -64
	goto bD
bg:
	an = g6
	goto bh
l:
	goto bx
m:
	dR = c + 224
	hc = *(*int32)(unsafe.Add(a, uint32(j)+40))
	if bi == 0 {
		goto bF
	}
	base.MemoryCopy(m, dR+hc, hb, bi)
bF:
	dS = hc + bi
	if uint32(dS) < 64 {
		dT = dS
		goto n
	}
	m.StepsLeft = b - 1
	Fn1644(m, dR, 64, j)
	a = m.M
	b = m.StepsLeft
	bj = dS + -64
	if bj == 0 {
		dT = bj
		goto n
	}
	base.MemoryCopy(m, dR, c+288, bj)
	dT = bj
n:
	*(*int32)(unsafe.Add(a, uint32(j)+40)) = dT
	goto l
bl:
	hb = bh
	bi = E - (E+-1)&-64
	goto m
i:
	if dQ != 0 {
		hb = ha
		bi = dQ
		goto m
	}
	goto l
bj:
	g9 = E & -64
	m.StepsLeft = b - 1
	Fn1644(m, ao, g9, j)
	a = m.M
	b = m.StepsLeft
	ha = ao + g9
	dQ = E & 63
	goto i
bG:
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = 6620516960021240235
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = -7276294671082564993
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = -6534734903820487822
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = -4942790177982912921
	hk = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = hk
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = 0
	l = c + 8
	bp = *(*int32)(unsafe.Add(a, uint32(l)+40))
	if bp == hk {
		as = g
		G = e
		goto bH
	}
	bq = c + 52
	hl = 128 - bp
	if uint32(hl) < uint32(e) {
		goto bI
	}
	ar = e
bJ:
	if ar == 0 {
		goto bK
	}
	base.MemoryCopy(m, bq+bp, g, ar)
bK:
	d2 = ar + bp
	*(*int32)(unsafe.Add(a, uint32(l)+40)) = d2
	if uint32(d2) < 65 {
		goto o
	}
	hm = d2 & -64
	m.StepsLeft = b - 1
	Fn1644(m, bq, hm, l)
	a = m.M
	b = m.StepsLeft
	ld = *(*int32)(unsafe.Add(a, uint32(l)+40))
	d3 = ld & 63
	*(*int32)(unsafe.Add(a, uint32(l)+40)) = d3
	if d3 == 0 {
		goto o
	}
	base.MemoryCopy(m, bq, bq+hm, d3)
o:
	as = g + ar
	G = e - ar
bH:
	if uint32(G) < 64 {
		hp = as
		d6 = G
		goto p
	}
	if as&3 == 0 {
		goto bL
	}
	hn = c + 52
	br = as
	d4 = G
bM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(d4) < 65 {
		goto bN
	}
	d5 = 64
	base.MemoryCopy(m, hn, br, d5)
	m.StepsLeft = b - 1
	Fn1644(m, hn, d5, l)
	a = m.M
	b = m.StepsLeft
	br = br + d5
	d4 = d4 + -64
	goto bM
bz:
	ap = hd
	goto bA
q:
	goto bG
r:
	dZ = c + 224
	hj = *(*int32)(unsafe.Add(a, uint32(k)+40))
	if bn == 0 {
		goto bO
	}
	base.MemoryCopy(m, dZ+hj, hi, bn)
bO:
	d0 = hj + bn
	if uint32(d0) < 64 {
		d1 = d0
		goto s
	}
	m.StepsLeft = b - 1
	Fn1644(m, dZ, 64, k)
	a = m.M
	b = m.StepsLeft
	bo = d0 + -64
	if bo == 0 {
		d1 = bo
		goto s
	}
	base.MemoryCopy(m, dZ, c+288, bo)
	d1 = bo
s:
	*(*int32)(unsafe.Add(a, uint32(k)+40)) = d1
	goto q
bE:
	hi = bm
	bn = F - (F+-1)&-64
	goto r
k:
	if dY != 0 {
		hi = hh
		bn = dY
		goto r
	}
	goto q
bC:
	hg = F & -64
	m.StepsLeft = b - 1
	Fn1644(m, aq, hg, k)
	a = m.M
	b = m.StepsLeft
	hh = aq + hg
	dY = F & 63
	goto k
bP:
	n = c + 8
	bu = *(*int32)(unsafe.Add(a, uint32(n)+40))
	if bu == 0 {
		au = i
		H = f
		goto bQ
	}
	bv = c + 52
	hs = 128 - bu
	if uint32(hs) < uint32(f) {
		goto bR
	}
	at = f
bS:
	if at == 0 {
		goto bT
	}
	base.MemoryCopy(m, bv+bu, i, at)
bT:
	ea = at + bu
	*(*int32)(unsafe.Add(a, uint32(n)+40)) = ea
	if uint32(ea) < 65 {
		goto t
	}
	ht = ea & -64
	m.StepsLeft = b - 1
	Fn1644(m, bv, ht, n)
	a = m.M
	b = m.StepsLeft
	le = *(*int32)(unsafe.Add(a, uint32(n)+40))
	eb = le & 63
	*(*int32)(unsafe.Add(a, uint32(n)+40)) = eb
	if eb == 0 {
		goto t
	}
	base.MemoryCopy(m, bv, bv+ht, eb)
t:
	au = i + at
	H = f - at
bQ:
	if uint32(H) < 64 {
		hw = au
		ee = H
		goto u
	}
	if au&3 == 0 {
		goto bU
	}
	hu = c + 52
	bw = au
	ec = H
bV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(ec) < 65 {
		goto bW
	}
	ed = 64
	base.MemoryCopy(m, hu, bw, ed)
	m.StepsLeft = b - 1
	Fn1644(m, hu, ed, n)
	a = m.M
	b = m.StepsLeft
	bw = bw + ed
	ec = ec + -64
	goto bV
bI:
	ar = hl
	goto bJ
v:
	goto bP
w:
	d7 = c + 52
	hr = *(*int32)(unsafe.Add(a, uint32(l)+40))
	if bs == 0 {
		goto bX
	}
	base.MemoryCopy(m, d7+hr, hq, bs)
bX:
	d8 = hr + bs
	if uint32(d8) < 64 {
		d9 = d8
		goto x
	}
	m.StepsLeft = b - 1
	Fn1644(m, d7, 64, l)
	a = m.M
	b = m.StepsLeft
	bt = d8 + -64
	if bt == 0 {
		d9 = bt
		goto x
	}
	base.MemoryCopy(m, d7, c+116, bt)
	d9 = bt
x:
	*(*int32)(unsafe.Add(a, uint32(l)+40)) = d9
	goto v
bN:
	hq = br
	bs = G - (G+-1)&-64
	goto w
p:
	if d6 != 0 {
		hq = hp
		bs = d6
		goto w
	}
	goto v
bL:
	ho = G & -64
	m.StepsLeft = b - 1
	Fn1644(m, as, ho, l)
	a = m.M
	b = m.StepsLeft
	hp = as + ho
	d6 = G & 63
	goto p
bY:
	o = c + 8
	bz = *(*int32)(unsafe.Add(a, uint32(o)+40))
	if bz == 0 {
		aw = g
		I = e
		goto bZ
	}
	bA = c + 52
	hz = 128 - bz
	if uint32(hz) < uint32(e) {
		goto b0
	}
	av = e
b1:
	if av == 0 {
		goto b2
	}
	base.MemoryCopy(m, bA+bz, g, av)
b2:
	ei = av + bz
	*(*int32)(unsafe.Add(a, uint32(o)+40)) = ei
	if uint32(ei) < 65 {
		goto y
	}
	hA = ei & -64
	m.StepsLeft = b - 1
	Fn1644(m, bA, hA, o)
	a = m.M
	b = m.StepsLeft
	lf = *(*int32)(unsafe.Add(a, uint32(o)+40))
	ej = lf & 63
	*(*int32)(unsafe.Add(a, uint32(o)+40)) = ej
	if ej == 0 {
		goto y
	}
	base.MemoryCopy(m, bA, bA+hA, ej)
y:
	aw = g + av
	I = e - av
bZ:
	if uint32(I) < 64 {
		hD = aw
		em = I
		goto z
	}
	if aw&3 == 0 {
		goto b3
	}
	hB = c + 52
	bB = aw
	ek = I
b4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(ek) < 65 {
		goto b5
	}
	el = 64
	base.MemoryCopy(m, hB, bB, el)
	m.StepsLeft = b - 1
	Fn1644(m, hB, el, o)
	a = m.M
	b = m.StepsLeft
	bB = bB + el
	ek = ek + -64
	goto b4
bR:
	at = hs
	goto bS
A:
	goto bY
B:
	ef = c + 52
	hy = *(*int32)(unsafe.Add(a, uint32(n)+40))
	if bx == 0 {
		goto b6
	}
	base.MemoryCopy(m, ef+hy, hx, bx)
b6:
	eg = hy + bx
	if uint32(eg) < 64 {
		eh = eg
		goto C
	}
	m.StepsLeft = b - 1
	Fn1644(m, ef, 64, n)
	a = m.M
	b = m.StepsLeft
	by = eg + -64
	if by == 0 {
		eh = by
		goto C
	}
	base.MemoryCopy(m, ef, c+116, by)
	eh = by
C:
	*(*int32)(unsafe.Add(a, uint32(n)+40)) = eh
	goto A
bW:
	hx = bw
	bx = H - (H+-1)&-64
	goto B
u:
	if ee != 0 {
		hx = hw
		bx = ee
		goto B
	}
	goto A
bU:
	hv = H & -64
	m.StepsLeft = b - 1
	Fn1644(m, au, hv, n)
	a = m.M
	b = m.StepsLeft
	hw = au + hv
	ee = H & 63
	goto u
b7:
	X = c + 8
	d = c + 384
	hG = *(*int32)(unsafe.Add(a, uint32(X)+32))
	bE = *(*int32)(unsafe.Add(a, uint32(X)+40))
	Y = hG + bE
	*(*int32)(unsafe.Add(a, uint32(X)+32)) = Y
	hH = *(*int32)(unsafe.Add(a, uint32(X)+36))
	if uint32(hG) <= uint32(Y) {
		bF = hH
		goto b8
	}
	hI = hH + 1
	*(*int32)(unsafe.Add(a, uint32(X)+36)) = hI
	bF = hI
b8:
	eq = c + 52
	hJ = 56
	if uint32(bE) < uint32(hJ) {
		goto b9
	}
	bG = 120
ca:
	hK = bG - bE
	if hK == 0 {
		goto cb
	}
	base.MemoryCopy(m, eq+bE, int32(9199632), hK)
cb:
	hL = eq + bG
	hM = 11
	hN = 16711680
	hO = 5
	hP = 65280
	*(*int32)(unsafe.Add(a, uint32(hL)+4)) = Y<<(uint(hM)%32)&hN | Y<<27 | int32(uint32(Y)>>(uint(hO)%32))&hP | int32(uint32(Y)>>21)&255
	hQ = bF << 3
	hR = 24
	*(*int32)(unsafe.Add(a, uint32(hL))) = bF<<(uint(hM)%32)&hN | (hQ|int32(uint32(Y)>>29))<<(uint(hR)%32) | int32(uint32(bF)>>(uint(hO)%32))&hP | int32(uint32(hQ)>>(uint(hR)%32))
	m.StepsLeft = b - 1
	Fn1644(m, eq, bG+8, X)
	a = m.M
	b = m.StepsLeft
	aZ = 0
cc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aZ == 32 {
		goto cd
	}
	hS = *(*int32)(unsafe.Add(a, uint32(X+aZ)))
	hT = 16711935
	*(*int32)(unsafe.Add(a, uint32(d+aZ))) = base.I32_rotr(hS&hT, int32(8)) | base.I32_rotr(hS, int32(24))&hT
	aZ = aZ + 4
	goto cc
b0:
	av = hz
	goto b1
D:
	goto b7
E:
	en = c + 52
	hF = *(*int32)(unsafe.Add(a, uint32(o)+40))
	if bC == 0 {
		goto ce
	}
	base.MemoryCopy(m, en+hF, hE, bC)
ce:
	eo = hF + bC
	if uint32(eo) < 64 {
		ep = eo
		goto F
	}
	m.StepsLeft = b - 1
	Fn1644(m, en, 64, o)
	a = m.M
	b = m.StepsLeft
	bD = eo + -64
	if bD == 0 {
		ep = bD
		goto F
	}
	base.MemoryCopy(m, en, c+116, bD)
	ep = bD
F:
	*(*int32)(unsafe.Add(a, uint32(o)+40)) = ep
	goto D
b5:
	hE = bB
	bC = I - (I+-1)&-64
	goto E
z:
	if em != 0 {
		hE = hD
		bC = em
		goto E
	}
	goto D
b3:
	hC = I & -64
	m.StepsLeft = b - 1
	Fn1644(m, aw, hC, o)
	a = m.M
	b = m.StepsLeft
	hD = aw + hC
	em = I & 63
	goto z
cd:
	Z = e
cf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(Z) < 33 {
		goto cg
	}
	bH = 32
	p = c + 180
	bI = *(*int32)(unsafe.Add(a, uint32(p)+40))
	if bI == 0 {
		ay = d
		J = bH
		goto ch
	}
	bJ = c + 224
	hU = 128 - bI
	if uint32(hU) < uint32(bH) {
		goto ci
	}
	ax = bH
cj:
	if ax == 0 {
		goto ck
	}
	base.MemoryCopy(m, bJ+bI, d, ax)
ck:
	er = ax + bI
	*(*int32)(unsafe.Add(a, uint32(p)+40)) = er
	if uint32(er) < 65 {
		goto G
	}
	hV = er & -64
	m.StepsLeft = b - 1
	Fn1644(m, bJ, hV, p)
	a = m.M
	b = m.StepsLeft
	lg = *(*int32)(unsafe.Add(a, uint32(p)+40))
	es = lg & 63
	*(*int32)(unsafe.Add(a, uint32(p)+40)) = es
	if es == 0 {
		goto G
	}
	base.MemoryCopy(m, bJ, bJ+hV, es)
G:
	ay = d + ax
	J = bH - ax
ch:
	if uint32(J) < 64 {
		hY = ay
		ev = J
		goto H
	}
	if ay&3 == 0 {
		goto cl
	}
	hW = c + 224
	bK = ay
	et = J
cm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(et) < 65 {
		goto cn
	}
	eu = 64
	base.MemoryCopy(m, hW, bK, eu)
	m.StepsLeft = b - 1
	Fn1644(m, hW, eu, p)
	a = m.M
	b = m.StepsLeft
	bK = bK + eu
	et = et + -64
	goto cm
b9:
	bG = hJ
	goto ca
cg:
	q = c + 180
	bN = *(*int32)(unsafe.Add(a, uint32(q)+40))
	if bN == 0 {
		aA = d
		K = Z
		goto co
	}
	bO = c + 224
	h1 = 128 - bN
	if uint32(h1) < uint32(Z) {
		goto cp
	}
	az = Z
cq:
	if az == 0 {
		goto cr
	}
	base.MemoryCopy(m, bO+bN, d, az)
cr:
	ez = az + bN
	*(*int32)(unsafe.Add(a, uint32(q)+40)) = ez
	if uint32(ez) < 65 {
		goto I
	}
	h2 = ez & -64
	m.StepsLeft = b - 1
	Fn1644(m, bO, h2, q)
	a = m.M
	b = m.StepsLeft
	lh = *(*int32)(unsafe.Add(a, uint32(q)+40))
	eA = lh & 63
	*(*int32)(unsafe.Add(a, uint32(q)+40)) = eA
	if eA == 0 {
		goto I
	}
	base.MemoryCopy(m, bO, bO+h2, eA)
I:
	aA = d + az
	K = Z - az
co:
	if uint32(K) < 64 {
		h5 = aA
		eD = K
		goto J
	}
	if aA&3 == 0 {
		goto cs
	}
	h3 = c + 224
	bP = aA
	eB = K
ct:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(eB) < 65 {
		goto cu
	}
	eC = 64
	base.MemoryCopy(m, h3, bP, eC)
	m.StepsLeft = b - 1
	Fn1644(m, h3, eC, q)
	a = m.M
	b = m.StepsLeft
	bP = bP + eC
	eB = eB + -64
	goto ct
cv:
	Z = Z + -32
	goto cf
ci:
	ax = hU
	goto cj
K:
	goto cv
L:
	ew = c + 224
	h0 = *(*int32)(unsafe.Add(a, uint32(p)+40))
	if bL == 0 {
		goto cw
	}
	base.MemoryCopy(m, ew+h0, hZ, bL)
cw:
	ex = h0 + bL
	if uint32(ex) < 64 {
		ey = ex
		goto M
	}
	m.StepsLeft = b - 1
	Fn1644(m, ew, 64, p)
	a = m.M
	b = m.StepsLeft
	bM = ex + -64
	if bM == 0 {
		ey = bM
		goto M
	}
	base.MemoryCopy(m, ew, c+288, bM)
	ey = bM
M:
	*(*int32)(unsafe.Add(a, uint32(p)+40)) = ey
	goto K
cn:
	hZ = bK
	bL = J - (J+-1)&-64
	goto L
H:
	if ev != 0 {
		hZ = hY
		bL = ev
		goto L
	}
	goto K
cl:
	hX = J & -64
	m.StepsLeft = b - 1
	Fn1644(m, ay, hX, p)
	a = m.M
	b = m.StepsLeft
	hY = ay + hX
	ev = J & 63
	goto H
cx:
	bS = e
cy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bS == 0 {
		goto cz
	}
	if bS&1 == 0 {
		goto cA
	}
	bT = 32
	r = c + 180
	bU = *(*int32)(unsafe.Add(a, uint32(r)+40))
	if bU == 0 {
		aC = d
		L = bT
		goto cB
	}
	bV = c + 224
	h8 = 128 - bU
	if uint32(h8) < uint32(bT) {
		goto cC
	}
	aB = bT
cD:
	if aB == 0 {
		goto cE
	}
	base.MemoryCopy(m, bV+bU, d, aB)
cE:
	eH = aB + bU
	*(*int32)(unsafe.Add(a, uint32(r)+40)) = eH
	if uint32(eH) < 65 {
		goto N
	}
	h9 = eH & -64
	m.StepsLeft = b - 1
	Fn1644(m, bV, h9, r)
	a = m.M
	b = m.StepsLeft
	li = *(*int32)(unsafe.Add(a, uint32(r)+40))
	eI = li & 63
	*(*int32)(unsafe.Add(a, uint32(r)+40)) = eI
	if eI == 0 {
		goto N
	}
	base.MemoryCopy(m, bV, bV+h9, eI)
N:
	aC = d + aB
	L = bT - aB
cB:
	if uint32(L) < 64 {
		ic = aC
		eL = L
		goto O
	}
	if aC&3 == 0 {
		goto cF
	}
	ia = c + 224
	bW = aC
	eJ = L
cG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(eJ) < 65 {
		goto cH
	}
	eK = 64
	base.MemoryCopy(m, ia, bW, eK)
	m.StepsLeft = b - 1
	Fn1644(m, ia, eK, r)
	a = m.M
	b = m.StepsLeft
	bW = bW + eK
	eJ = eJ + -64
	goto cG
cp:
	az = h1
	goto cq
P:
	goto cx
Q:
	eE = c + 224
	h7 = *(*int32)(unsafe.Add(a, uint32(q)+40))
	if bQ == 0 {
		goto cI
	}
	base.MemoryCopy(m, eE+h7, h6, bQ)
cI:
	eF = h7 + bQ
	if uint32(eF) < 64 {
		eG = eF
		goto R
	}
	m.StepsLeft = b - 1
	Fn1644(m, eE, 64, q)
	a = m.M
	b = m.StepsLeft
	bR = eF + -64
	if bR == 0 {
		eG = bR
		goto R
	}
	base.MemoryCopy(m, eE, c+288, bR)
	eG = bR
R:
	*(*int32)(unsafe.Add(a, uint32(q)+40)) = eG
	goto P
cu:
	h6 = bP
	bQ = K - (K+-1)&-64
	goto Q
J:
	if eD != 0 {
		h6 = h5
		bQ = eD
		goto Q
	}
	goto P
cs:
	h4 = K & -64
	m.StepsLeft = b - 1
	Fn1644(m, aA, h4, q)
	a = m.M
	b = m.StepsLeft
	h5 = aA + h4
	eD = K & 63
	goto J
cz:
	aa = c + 180
	in = *(*int32)(unsafe.Add(a, uint32(aa)+32))
	b4 = *(*int32)(unsafe.Add(a, uint32(aa)+40))
	ab = in + b4
	*(*int32)(unsafe.Add(a, uint32(aa)+32)) = ab
	io = *(*int32)(unsafe.Add(a, uint32(aa)+36))
	if uint32(in) <= uint32(ab) {
		b5 = io
		goto cJ
	}
	ip = io + 1
	*(*int32)(unsafe.Add(a, uint32(aa)+36)) = ip
	b5 = ip
cJ:
	eX = c + 224
	iq = 56
	if uint32(b4) < uint32(iq) {
		goto cK
	}
	b6 = 120
cL:
	ir = b6 - b4
	if ir == 0 {
		goto cM
	}
	base.MemoryCopy(m, eX+b4, int32(9199632), ir)
cM:
	is = eX + b6
	it = 11
	iu = 16711680
	iv = 5
	iw = 65280
	*(*int32)(unsafe.Add(a, uint32(is)+4)) = ab<<(uint(it)%32)&iu | ab<<27 | int32(uint32(ab)>>(uint(iv)%32))&iw | int32(uint32(ab)>>21)&255
	ix = b5 << 3
	iy = 24
	*(*int32)(unsafe.Add(a, uint32(is))) = b5<<(uint(it)%32)&iu | (ix|int32(uint32(ab)>>29))<<(uint(iy)%32) | int32(uint32(b5)>>(uint(iv)%32))&iw | int32(uint32(ix)>>(uint(iy)%32))
	m.StepsLeft = b - 1
	Fn1644(m, eX, b6+8, aa)
	a = m.M
	b = m.StepsLeft
	a0 = 0
cN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if a0 == 32 {
		goto cO
	}
	iz = *(*int32)(unsafe.Add(a, uint32(aa+a0)))
	iA = 16711935
	*(*int32)(unsafe.Add(a, uint32(d+a0))) = base.I32_rotr(iz&iA, int32(8)) | base.I32_rotr(iz, int32(24))&iA
	a0 = a0 + 4
	goto cN
S:
	bS = int32(uint32(bS) >> 1)
	goto cy
cA:
	s = c + 180
	bZ = *(*int32)(unsafe.Add(a, uint32(s)+40))
	if bZ == 0 {
		aE = g
		N = e
		goto cP
	}
	b0 = c + 224
	ig = 128 - bZ
	if uint32(ig) < uint32(e) {
		goto cQ
	}
	aD = e
cR:
	if aD == 0 {
		goto cS
	}
	base.MemoryCopy(m, b0+bZ, g, aD)
cS:
	eP = aD + bZ
	*(*int32)(unsafe.Add(a, uint32(s)+40)) = eP
	if uint32(eP) < 65 {
		goto T
	}
	ih = eP & -64
	m.StepsLeft = b - 1
	Fn1644(m, b0, ih, s)
	a = m.M
	b = m.StepsLeft
	lj = *(*int32)(unsafe.Add(a, uint32(s)+40))
	eQ = lj & 63
	*(*int32)(unsafe.Add(a, uint32(s)+40)) = eQ
	if eQ == 0 {
		goto T
	}
	base.MemoryCopy(m, b0, b0+ih, eQ)
T:
	aE = g + aD
	N = e - aD
cP:
	if uint32(N) < 64 {
		ik = aE
		eT = N
		goto U
	}
	if aE&3 == 0 {
		goto cT
	}
	ii = c + 224
	b1 = aE
	eR = N
cU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(eR) < 65 {
		goto cV
	}
	eS = 64
	base.MemoryCopy(m, ii, b1, eS)
	m.StepsLeft = b - 1
	Fn1644(m, ii, eS, s)
	a = m.M
	b = m.StepsLeft
	b1 = b1 + eS
	eR = eR + -64
	goto cU
cC:
	aB = h8
	goto cD
V:
	goto S
W:
	eM = c + 224
	ie = *(*int32)(unsafe.Add(a, uint32(r)+40))
	if bX == 0 {
		goto cW
	}
	base.MemoryCopy(m, eM+ie, id, bX)
cW:
	eN = ie + bX
	if uint32(eN) < 64 {
		eO = eN
		goto X
	}
	m.StepsLeft = b - 1
	Fn1644(m, eM, 64, r)
	a = m.M
	b = m.StepsLeft
	bY = eN + -64
	if bY == 0 {
		eO = bY
		goto X
	}
	base.MemoryCopy(m, eM, c+288, bY)
	eO = bY
X:
	*(*int32)(unsafe.Add(a, uint32(r)+40)) = eO
	goto V
cH:
	id = bW
	bX = L - (L+-1)&-64
	goto W
O:
	if eL != 0 {
		id = ic
		bX = eL
		goto W
	}
	goto V
cF:
	ib = L & -64
	m.StepsLeft = b - 1
	Fn1644(m, aC, ib, r)
	a = m.M
	b = m.StepsLeft
	ic = aC + ib
	eL = L & 63
	goto O
cQ:
	aD = ig
	goto cR
Y:
	goto S
Z:
	eU = c + 224
	im = *(*int32)(unsafe.Add(a, uint32(s)+40))
	if b2 == 0 {
		goto cX
	}
	base.MemoryCopy(m, eU+im, il, b2)
cX:
	eV = im + b2
	if uint32(eV) < 64 {
		eW = eV
		goto aa
	}
	m.StepsLeft = b - 1
	Fn1644(m, eU, 64, s)
	a = m.M
	b = m.StepsLeft
	b3 = eV + -64
	if b3 == 0 {
		eW = b3
		goto aa
	}
	base.MemoryCopy(m, eU, c+288, b3)
	eW = b3
aa:
	*(*int32)(unsafe.Add(a, uint32(s)+40)) = eW
	goto Y
cV:
	il = b1
	b2 = N - (N+-1)&-64
	goto Z
U:
	if eT != 0 {
		il = ik
		b2 = eT
		goto Z
	}
	goto Y
cT:
	ij = N & -64
	m.StepsLeft = b - 1
	Fn1644(m, aE, ij, s)
	a = m.M
	b = m.StepsLeft
	ik = aE + ij
	eT = N & 63
	goto U
cO:
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = 6620516960021240235
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = -7276294671082564993
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = -6534734903820487822
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = -4942790177982912921
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = 0
	eY = e
cY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if eY == 0 {
		goto cZ
	}
	t = c + 8
	b7 = *(*int32)(unsafe.Add(a, uint32(t)+40))
	if b7 == 0 {
		aG = g
		O = e
		goto c0
	}
	b8 = c + 52
	iB = 128 - b7
	if uint32(iB) < uint32(e) {
		goto c1
	}
	aF = e
c2:
	if aF == 0 {
		goto c3
	}
	base.MemoryCopy(m, b8+b7, g, aF)
c3:
	eZ = aF + b7
	*(*int32)(unsafe.Add(a, uint32(t)+40)) = eZ
	if uint32(eZ) < 65 {
		goto ab
	}
	iC = eZ & -64
	m.StepsLeft = b - 1
	Fn1644(m, b8, iC, t)
	a = m.M
	b = m.StepsLeft
	lk = *(*int32)(unsafe.Add(a, uint32(t)+40))
	e0 = lk & 63
	*(*int32)(unsafe.Add(a, uint32(t)+40)) = e0
	if e0 == 0 {
		goto ab
	}
	base.MemoryCopy(m, b8, b8+iC, e0)
ab:
	aG = g + aF
	O = e - aF
c0:
	if uint32(O) < 64 {
		iF = aG
		e3 = O
		goto ac
	}
	if aG&3 == 0 {
		goto c4
	}
	iD = c + 52
	b9 = aG
	e1 = O
c5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(e1) < 65 {
		goto c6
	}
	e2 = 64
	base.MemoryCopy(m, iD, b9, e2)
	m.StepsLeft = b - 1
	Fn1644(m, iD, e2, t)
	a = m.M
	b = m.StepsLeft
	b9 = b9 + e2
	e1 = e1 + -64
	goto c5
cK:
	b6 = iq
	goto cL
cZ:
	ac = c + 8
	C = c + 352
	iI = *(*int32)(unsafe.Add(a, uint32(ac)+32))
	cc = *(*int32)(unsafe.Add(a, uint32(ac)+40))
	ad = iI + cc
	*(*int32)(unsafe.Add(a, uint32(ac)+32)) = ad
	iJ = *(*int32)(unsafe.Add(a, uint32(ac)+36))
	if uint32(iI) <= uint32(ad) {
		cd = iJ
		goto c7
	}
	iK = iJ + 1
	*(*int32)(unsafe.Add(a, uint32(ac)+36)) = iK
	cd = iK
c7:
	e7 = c + 52
	iL = 56
	if uint32(cc) < uint32(iL) {
		goto c8
	}
	ce = 120
c9:
	iM = ce - cc
	if iM == 0 {
		goto da
	}
	base.MemoryCopy(m, e7+cc, int32(9199632), iM)
da:
	iN = e7 + ce
	iO = 11
	iP = 16711680
	iQ = 5
	iR = 65280
	*(*int32)(unsafe.Add(a, uint32(iN)+4)) = ad<<(uint(iO)%32)&iP | ad<<27 | int32(uint32(ad)>>(uint(iQ)%32))&iR | int32(uint32(ad)>>21)&255
	iS = cd << 3
	iT = 24
	*(*int32)(unsafe.Add(a, uint32(iN))) = cd<<(uint(iO)%32)&iP | (iS|int32(uint32(ad)>>29))<<(uint(iT)%32) | int32(uint32(cd)>>(uint(iQ)%32))&iR | int32(uint32(iS)>>(uint(iT)%32))
	m.StepsLeft = b - 1
	Fn1644(m, e7, ce+8, ac)
	a = m.M
	b = m.StepsLeft
	a1 = 0
db:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if a1 == 32 {
		goto dc
	}
	iU = *(*int32)(unsafe.Add(a, uint32(ac+a1)))
	iV = 16711935
	*(*int32)(unsafe.Add(a, uint32(C+a1))) = base.I32_rotr(iU&iV, int32(8)) | base.I32_rotr(iU, int32(24))&iV
	a1 = a1 + 4
	goto db
dd:
	eY = eY + -1
	goto cY
c1:
	aF = iB
	goto c2
ad:
	goto dd
ae:
	e4 = c + 52
	iH = *(*int32)(unsafe.Add(a, uint32(t)+40))
	if ca == 0 {
		goto de
	}
	base.MemoryCopy(m, e4+iH, iG, ca)
de:
	e5 = iH + ca
	if uint32(e5) < 64 {
		e6 = e5
		goto af
	}
	m.StepsLeft = b - 1
	Fn1644(m, e4, 64, t)
	a = m.M
	b = m.StepsLeft
	cb = e5 + -64
	if cb == 0 {
		e6 = cb
		goto af
	}
	base.MemoryCopy(m, e4, c+116, cb)
	e6 = cb
af:
	*(*int32)(unsafe.Add(a, uint32(t)+40)) = e6
	goto ad
c6:
	iG = b9
	ca = O - (O+-1)&-64
	goto ae
ac:
	if e3 != 0 {
		iG = iF
		ca = e3
		goto ae
	}
	goto ad
c4:
	iE = O & -64
	m.StepsLeft = b - 1
	Fn1644(m, aG, iE, t)
	a = m.M
	b = m.StepsLeft
	iF = aG + iE
	e3 = O & 63
	goto ac
dc:
	if uint32(e) < 32769 {
		goto df
	}
	m.StepsLeft = b - 1
	ll = Fn5415(m, e)
	a = m.M
	b = m.StepsLeft
	lm = m.ExcPending
	if lm != 0 {
		goto a
	}
	iW = dJ
	h = ll
dg:
	ae = h
	a2 = e
dh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(a2) < 32 {
		goto di
	}
	mp = *(*int64)(unsafe.Add(a, uint32(C)+24))
	*(*int64)(unsafe.Add(a, uint32(ae)+24)) = mp
	mq = *(*int64)(unsafe.Add(a, uint32(C)+16))
	*(*int64)(unsafe.Add(a, uint32(ae)+16)) = mq
	mr = *(*int64)(unsafe.Add(a, uint32(C)+8))
	*(*int64)(unsafe.Add(a, uint32(ae)+8)) = mr
	ms = *(*int64)(unsafe.Add(a, uint32(C)))
	*(*int64)(unsafe.Add(a, uint32(ae))) = ms
	ae = ae + 32
	a2 = a2 + -32
	goto dh
c8:
	ce = iL
	goto c9
df:
	e8 = dJ - (e+15)&-16
	m.G0 = e8
	iW = e8
	h = e8
	goto dg
di:
	if a2 == 0 {
		goto dj
	}
	base.MemoryCopy(m, ae, C, a2)
dj:
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = 6620516960021240235
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = -7276294671082564993
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = -6534734903820487822
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = -4942790177982912921
	iX = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = iX
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = 0
	e9 = iX
dk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ln = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if uint32(ln+16) <= uint32(e9) {
		goto dl
	}
	u = c + 8
	cf = *(*int32)(unsafe.Add(a, uint32(u)+40))
	if cf == 0 {
		aI = i
		P = f
		goto dm
	}
	cg = c + 52
	iY = 128 - cf
	if uint32(iY) < uint32(f) {
		goto dn
	}
	aH = f
do:
	if aH == 0 {
		goto dp
	}
	base.MemoryCopy(m, cg+cf, i, aH)
dp:
	fa = aH + cf
	*(*int32)(unsafe.Add(a, uint32(u)+40)) = fa
	if uint32(fa) < 65 {
		goto ag
	}
	iZ = fa & -64
	m.StepsLeft = b - 1
	Fn1644(m, cg, iZ, u)
	a = m.M
	b = m.StepsLeft
	lo = *(*int32)(unsafe.Add(a, uint32(u)+40))
	fb = lo & 63
	*(*int32)(unsafe.Add(a, uint32(u)+40)) = fb
	if fb == 0 {
		goto ag
	}
	base.MemoryCopy(m, cg, cg+iZ, fb)
ag:
	aI = i + aH
	P = f - aH
dm:
	if uint32(P) < 64 {
		i2 = aI
		fe = P
		goto ah
	}
	if aI&3 == 0 {
		goto dq
	}
	i0 = c + 52
	ch = aI
	fc = P
dr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(fc) < 65 {
		goto ds
	}
	fd = 64
	base.MemoryCopy(m, i0, ch, fd)
	m.StepsLeft = b - 1
	Fn1644(m, i0, fd, u)
	a = m.M
	b = m.StepsLeft
	ch = ch + fd
	fc = fc + -64
	goto dr
dl:
	af = c + 8
	i5 = *(*int32)(unsafe.Add(a, uint32(af)+32))
	ck = *(*int32)(unsafe.Add(a, uint32(af)+40))
	ag = i5 + ck
	*(*int32)(unsafe.Add(a, uint32(af)+32)) = ag
	i6 = *(*int32)(unsafe.Add(a, uint32(af)+36))
	if uint32(i5) <= uint32(ag) {
		cl = i6
		goto dt
	}
	i7 = i6 + 1
	*(*int32)(unsafe.Add(a, uint32(af)+36)) = i7
	cl = i7
dt:
	fi = c + 52
	i8 = 56
	if uint32(ck) < uint32(i8) {
		goto du
	}
	cm = 120
dv:
	i9 = cm - ck
	if i9 == 0 {
		goto dw
	}
	base.MemoryCopy(m, fi+ck, int32(9199632), i9)
dw:
	ja = fi + cm
	jb = 11
	jc = 16711680
	jd = 5
	je = 65280
	*(*int32)(unsafe.Add(a, uint32(ja)+4)) = ag<<(uint(jb)%32)&jc | ag<<27 | int32(uint32(ag)>>(uint(jd)%32))&je | int32(uint32(ag)>>21)&255
	jf = cl << 3
	jg = 24
	*(*int32)(unsafe.Add(a, uint32(ja))) = cl<<(uint(jb)%32)&jc | (jf|int32(uint32(ag)>>29))<<(uint(jg)%32) | int32(uint32(cl)>>(uint(jd)%32))&je | int32(uint32(jf)>>(uint(jg)%32))
	m.StepsLeft = b - 1
	Fn1644(m, fi, cm+8, af)
	a = m.M
	b = m.StepsLeft
	a3 = 0
dx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if a3 == 32 {
		goto dy
	}
	jh = *(*int32)(unsafe.Add(a, uint32(af+a3)))
	ji = 16711935
	*(*int32)(unsafe.Add(a, uint32(C+a3))) = base.I32_rotr(jh&ji, int32(8)) | base.I32_rotr(jh, int32(24))&ji
	a3 = a3 + 4
	goto dx
dz:
	e9 = e9 + 1
	goto dk
dn:
	aH = iY
	goto do
ai:
	goto dz
aj:
	ff = c + 52
	i4 = *(*int32)(unsafe.Add(a, uint32(u)+40))
	if ci == 0 {
		goto dA
	}
	base.MemoryCopy(m, ff+i4, i3, ci)
dA:
	fg = i4 + ci
	if uint32(fg) < 64 {
		fh = fg
		goto ak
	}
	m.StepsLeft = b - 1
	Fn1644(m, ff, 64, u)
	a = m.M
	b = m.StepsLeft
	cj = fg + -64
	if cj == 0 {
		fh = cj
		goto ak
	}
	base.MemoryCopy(m, ff, c+116, cj)
	fh = cj
ak:
	*(*int32)(unsafe.Add(a, uint32(u)+40)) = fh
	goto ai
ds:
	i3 = ch
	ci = P - (P+-1)&-64
	goto aj
ah:
	if fe != 0 {
		i3 = i2
		ci = fe
		goto aj
	}
	goto ai
dq:
	i1 = P & -64
	m.StepsLeft = b - 1
	Fn1644(m, aI, i1, u)
	a = m.M
	b = m.StepsLeft
	i2 = aI + i1
	fe = P & 63
	goto ah
dy:
	aJ = iW - (f+15)&-16
	m.G0 = aJ
	if f == 0 {
		goto dB
	}
	base.MemoryCopy(m, aJ, C, f)
dB:
	Q = 0
dC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lp = base.I32_div_u_s(Q, int32(7))
	lq = base.I32_div_u_s(Q, int32(3))
	if ds == Q {
		goto dD
	}
	*(*int64)(unsafe.Add(a, uint32(c)+204)) = 6620516960021240235
	*(*int64)(unsafe.Add(a, uint32(c)+196)) = -7276294671082564993
	*(*int64)(unsafe.Add(a, uint32(c)+188)) = -6534734903820487822
	*(*int64)(unsafe.Add(a, uint32(c)+180)) = -4942790177982912921
	jj = 0
	*(*int32)(unsafe.Add(a, uint32(c)+220)) = jj
	*(*int64)(unsafe.Add(a, uint32(c)+212)) = 0
	jk = Q & 1
	if jk == jj {
		goto dE
	}
	v = c + 180
	cn = *(*int32)(unsafe.Add(a, uint32(v)+40))
	if cn == 0 {
		aL = h
		R = e
		goto dF
	}
	co = c + 224
	jl = 128 - cn
	if uint32(jl) < uint32(e) {
		goto dG
	}
	aK = e
dH:
	if aK == 0 {
		goto dI
	}
	base.MemoryCopy(m, co+cn, h, aK)
dI:
	fj = aK + cn
	*(*int32)(unsafe.Add(a, uint32(v)+40)) = fj
	if uint32(fj) < 65 {
		goto al
	}
	jm = fj & -64
	m.StepsLeft = b - 1
	Fn1644(m, co, jm, v)
	a = m.M
	b = m.StepsLeft
	lr = *(*int32)(unsafe.Add(a, uint32(v)+40))
	fk = lr & 63
	*(*int32)(unsafe.Add(a, uint32(v)+40)) = fk
	if fk == 0 {
		goto al
	}
	base.MemoryCopy(m, co, co+jm, fk)
al:
	aL = h + aK
	R = e - aK
dF:
	if uint32(R) < 64 {
		jp = aL
		fn = R
		goto am
	}
	if aL&3 == 0 {
		goto dJ
	}
	jn = c + 224
	cp = aL
	fl = R
dK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(fl) < 65 {
		goto dL
	}
	fm = 64
	base.MemoryCopy(m, jn, cp, fm)
	m.StepsLeft = b - 1
	Fn1644(m, jn, fm, v)
	a = m.M
	b = m.StepsLeft
	cp = cp + fm
	fl = fl + -64
	goto dK
du:
	cm = i8
	goto dv
dD:
	cW = l3 + -3
	kf = 9199297
	kg = 0
	if kg < l3 {
		goto dM
	}
	cX = kg
dN:
	m.StepsLeft = b - 1
	kh = Fn7221(m, kf)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	lx = Fn7225(m, l2, kf, cX)
	a = m.M
	b = m.StepsLeft
	if uint32(kh) < uint32(cX) {
		goto dO
	}
	ki = cX
dP:
	f6 = lx + ki
	if gJ == 0 {
		cY = cW
		km = f6
		goto dQ
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ds
	*(*int32)(unsafe.Add(a, uint32(c))) = 9199301
	kj = 0
	if kj < cW {
		goto dR
	}
	kk = kj
dS:
	m.StepsLeft = b - 1
	kl = Fn536(m, f6, kk, 8564932, c)
	a = m.M
	b = m.StepsLeft
	ly = m.ExcPending
	if ly != 0 {
		goto a
	}
	cY = cW - kl
	km = f6 + kl
dQ:
	kn = 0
	if kn < cY {
		goto dT
	}
	f7 = kn
dU:
	if uint32(f7) < uint32(f) {
		goto dV
	}
	a5 = f
dW:
	m.StepsLeft = b - 1
	ko = Fn7221(m, i)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	lz = Fn7225(m, km, i, a5)
	a = m.M
	b = m.StepsLeft
	if uint32(ko) < uint32(a5) {
		goto dX
	}
	kp = a5
dY:
	f8 = lz + kp
	f9 = cY - a5
	if f9 < 1 {
		kq = f8
		kr = f9
		goto dZ
	}
	lA = 36
	*(*uint8)(unsafe.Add(a, uint32(f8))) = uint8(lA)
	kq = f8 + 1
	kr = f9 + -1
dZ:
	lB = int32(*(*uint8)(unsafe.Add(a, uint32(d)+10)))
	lC = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	lD = int32(*(*uint8)(unsafe.Add(a, uint32(d)+20)))
	cZ = 0
	c0 = kq
	ga = lB<<8 | lC<<16 | lD
d0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ks = kr + cZ
	if cZ == -4 {
		goto an
	}
	if ks < 1 {
		goto an
	}
	lE = int32(*(*uint8)(unsafe.Add(a, uint32(ga&63)+uint32(_consts[6]))))
	*(*uint8)(unsafe.Add(a, uint32(c0))) = uint8(lE)
	cZ = cZ + -1
	c0 = c0 + 1
	ga = int32(uint32(ga) >> 6)
	goto d0
ao:
	if lq*3 == Q {
		goto ap
	}
	x = c + 180
	cy = *(*int32)(unsafe.Add(a, uint32(x)+40))
	if cy == 0 {
		aP = aJ
		T = f
		goto d1
	}
	cz = c + 224
	jz = 128 - cy
	if uint32(jz) < uint32(f) {
		goto d2
	}
	aO = f
d3:
	if aO == 0 {
		goto d4
	}
	base.MemoryCopy(m, cz+cy, aJ, aO)
d4:
	fz = aO + cy
	*(*int32)(unsafe.Add(a, uint32(x)+40)) = fz
	if uint32(fz) < 65 {
		goto aq
	}
	jA = fz & -64
	m.StepsLeft = b - 1
	Fn1644(m, cz, jA, x)
	a = m.M
	b = m.StepsLeft
	lt = *(*int32)(unsafe.Add(a, uint32(x)+40))
	fA = lt & 63
	*(*int32)(unsafe.Add(a, uint32(x)+40)) = fA
	if fA == 0 {
		goto aq
	}
	base.MemoryCopy(m, cz, cz+jA, fA)
aq:
	aP = aJ + aO
	T = f - aO
d1:
	if uint32(T) < 64 {
		jD = aP
		fD = T
		goto ar
	}
	if aP&3 == 0 {
		goto d5
	}
	jB = c + 224
	cA = aP
	fB = T
d6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(fB) < 65 {
		goto d7
	}
	fC = 64
	base.MemoryCopy(m, jB, cA, fC)
	m.StepsLeft = b - 1
	Fn1644(m, jB, fC, x)
	a = m.M
	b = m.StepsLeft
	cA = cA + fC
	fB = fB + -64
	goto d6
dE:
	cs = 32
	w = c + 180
	ct = *(*int32)(unsafe.Add(a, uint32(w)+40))
	if ct == 0 {
		aN = d
		S = cs
		goto d8
	}
	cu = c + 224
	js = 128 - ct
	if uint32(js) < uint32(cs) {
		goto d9
	}
	aM = cs
ea:
	if aM == 0 {
		goto eb
	}
	base.MemoryCopy(m, cu+ct, d, aM)
eb:
	fr = aM + ct
	*(*int32)(unsafe.Add(a, uint32(w)+40)) = fr
	if uint32(fr) < 65 {
		goto as
	}
	jt = fr & -64
	m.StepsLeft = b - 1
	Fn1644(m, cu, jt, w)
	a = m.M
	b = m.StepsLeft
	ls = *(*int32)(unsafe.Add(a, uint32(w)+40))
	fs = ls & 63
	*(*int32)(unsafe.Add(a, uint32(w)+40)) = fs
	if fs == 0 {
		goto as
	}
	base.MemoryCopy(m, cu, cu+jt, fs)
as:
	aN = d + aM
	S = cs - aM
d8:
	if uint32(S) < 64 {
		jw = aN
		fv = S
		goto at
	}
	if aN&3 == 0 {
		goto ec
	}
	ju = c + 224
	cv = aN
	ft = S
ed:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(ft) < 65 {
		goto ee
	}
	fu = 64
	base.MemoryCopy(m, ju, cv, fu)
	m.StepsLeft = b - 1
	Fn1644(m, ju, fu, w)
	a = m.M
	b = m.StepsLeft
	cv = cv + fu
	ft = ft + -64
	goto ed
dG:
	aK = jl
	goto dH
au:
	goto ao
av:
	fo = c + 224
	jr = *(*int32)(unsafe.Add(a, uint32(v)+40))
	if cq == 0 {
		goto ef
	}
	base.MemoryCopy(m, fo+jr, jq, cq)
ef:
	fp = jr + cq
	if uint32(fp) < 64 {
		fq = fp
		goto aw
	}
	m.StepsLeft = b - 1
	Fn1644(m, fo, 64, v)
	a = m.M
	b = m.StepsLeft
	cr = fp + -64
	if cr == 0 {
		fq = cr
		goto aw
	}
	base.MemoryCopy(m, fo, c+288, cr)
	fq = cr
aw:
	*(*int32)(unsafe.Add(a, uint32(v)+40)) = fq
	goto au
dL:
	jq = cp
	cq = R - (R+-1)&-64
	goto av
am:
	if fn != 0 {
		jq = jp
		cq = fn
		goto av
	}
	goto au
dJ:
	jo = R & -64
	m.StepsLeft = b - 1
	Fn1644(m, aL, jo, v)
	a = m.M
	b = m.StepsLeft
	jp = aL + jo
	fn = R & 63
	goto am
d9:
	aM = js
	goto ea
ax:
	goto ao
ay:
	fw = c + 224
	jy = *(*int32)(unsafe.Add(a, uint32(w)+40))
	if cw == 0 {
		goto eg
	}
	base.MemoryCopy(m, fw+jy, jx, cw)
eg:
	fx = jy + cw
	if uint32(fx) < 64 {
		fy = fx
		goto az
	}
	m.StepsLeft = b - 1
	Fn1644(m, fw, 64, w)
	a = m.M
	b = m.StepsLeft
	cx = fx + -64
	if cx == 0 {
		fy = cx
		goto az
	}
	base.MemoryCopy(m, fw, c+288, cx)
	fy = cx
az:
	*(*int32)(unsafe.Add(a, uint32(w)+40)) = fy
	goto ax
ee:
	jx = cv
	cw = S - (S+-1)&-64
	goto ay
at:
	if fv != 0 {
		jx = jw
		cw = fv
		goto ay
	}
	goto ax
ec:
	jv = S & -64
	m.StepsLeft = b - 1
	Fn1644(m, aN, jv, w)
	a = m.M
	b = m.StepsLeft
	jw = aN + jv
	fv = S & 63
	goto at
ap:
	if lp*7 == Q {
		goto aA
	}
	y = c + 180
	cD = *(*int32)(unsafe.Add(a, uint32(y)+40))
	if cD == 0 {
		aR = h
		U = e
		goto eh
	}
	cE = c + 224
	jG = 128 - cD
	if uint32(jG) < uint32(e) {
		goto ei
	}
	aQ = e
ej:
	if aQ == 0 {
		goto ek
	}
	base.MemoryCopy(m, cE+cD, h, aQ)
ek:
	fH = aQ + cD
	*(*int32)(unsafe.Add(a, uint32(y)+40)) = fH
	if uint32(fH) < 65 {
		goto aB
	}
	jH = fH & -64
	m.StepsLeft = b - 1
	Fn1644(m, cE, jH, y)
	a = m.M
	b = m.StepsLeft
	lu = *(*int32)(unsafe.Add(a, uint32(y)+40))
	fI = lu & 63
	*(*int32)(unsafe.Add(a, uint32(y)+40)) = fI
	if fI == 0 {
		goto aB
	}
	base.MemoryCopy(m, cE, cE+jH, fI)
aB:
	aR = h + aQ
	U = e - aQ
eh:
	if uint32(U) < 64 {
		jK = aR
		fL = U
		goto aC
	}
	if aR&3 == 0 {
		goto el
	}
	jI = c + 224
	cF = aR
	fJ = U
em:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(fJ) < 65 {
		goto en
	}
	fK = 64
	base.MemoryCopy(m, jI, cF, fK)
	m.StepsLeft = b - 1
	Fn1644(m, jI, fK, y)
	a = m.M
	b = m.StepsLeft
	cF = cF + fK
	fJ = fJ + -64
	goto em
d2:
	aO = jz
	goto d3
aD:
	goto ap
aE:
	fE = c + 224
	jF = *(*int32)(unsafe.Add(a, uint32(x)+40))
	if cB == 0 {
		goto eo
	}
	base.MemoryCopy(m, fE+jF, jE, cB)
eo:
	fF = jF + cB
	if uint32(fF) < 64 {
		fG = fF
		goto aF
	}
	m.StepsLeft = b - 1
	Fn1644(m, fE, 64, x)
	a = m.M
	b = m.StepsLeft
	cC = fF + -64
	if cC == 0 {
		fG = cC
		goto aF
	}
	base.MemoryCopy(m, fE, c+288, cC)
	fG = cC
aF:
	*(*int32)(unsafe.Add(a, uint32(x)+40)) = fG
	goto aD
d7:
	jE = cA
	cB = T - (T+-1)&-64
	goto aE
ar:
	if fD != 0 {
		jE = jD
		cB = fD
		goto aE
	}
	goto aD
d5:
	jC = T & -64
	m.StepsLeft = b - 1
	Fn1644(m, aP, jC, x)
	a = m.M
	b = m.StepsLeft
	jD = aP + jC
	fD = T & 63
	goto ar
aA:
	if jk == 0 {
		goto ep
	}
	cI = 32
	z = c + 180
	cJ = *(*int32)(unsafe.Add(a, uint32(z)+40))
	if cJ == 0 {
		aT = d
		V = cI
		goto eq
	}
	cK = c + 224
	jN = 128 - cJ
	if uint32(jN) < uint32(cI) {
		goto er
	}
	aS = cI
es:
	if aS == 0 {
		goto et
	}
	base.MemoryCopy(m, cK+cJ, d, aS)
et:
	fP = aS + cJ
	*(*int32)(unsafe.Add(a, uint32(z)+40)) = fP
	if uint32(fP) < 65 {
		goto aG
	}
	jO = fP & -64
	m.StepsLeft = b - 1
	Fn1644(m, cK, jO, z)
	a = m.M
	b = m.StepsLeft
	lv = *(*int32)(unsafe.Add(a, uint32(z)+40))
	fQ = lv & 63
	*(*int32)(unsafe.Add(a, uint32(z)+40)) = fQ
	if fQ == 0 {
		goto aG
	}
	base.MemoryCopy(m, cK, cK+jO, fQ)
aG:
	aT = d + aS
	V = cI - aS
eq:
	if uint32(V) < 64 {
		jR = aT
		fT = V
		goto aH
	}
	if aT&3 == 0 {
		goto eu
	}
	jP = c + 224
	cL = aT
	fR = V
ev:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(fR) < 65 {
		goto ew
	}
	fS = 64
	base.MemoryCopy(m, jP, cL, fS)
	m.StepsLeft = b - 1
	Fn1644(m, jP, fS, z)
	a = m.M
	b = m.StepsLeft
	cL = cL + fS
	fR = fR + -64
	goto ev
ei:
	aQ = jG
	goto ej
aI:
	goto aA
aJ:
	fM = c + 224
	jM = *(*int32)(unsafe.Add(a, uint32(y)+40))
	if cG == 0 {
		goto ex
	}
	base.MemoryCopy(m, fM+jM, jL, cG)
ex:
	fN = jM + cG
	if uint32(fN) < 64 {
		fO = fN
		goto aK
	}
	m.StepsLeft = b - 1
	Fn1644(m, fM, 64, y)
	a = m.M
	b = m.StepsLeft
	cH = fN + -64
	if cH == 0 {
		fO = cH
		goto aK
	}
	base.MemoryCopy(m, fM, c+288, cH)
	fO = cH
aK:
	*(*int32)(unsafe.Add(a, uint32(y)+40)) = fO
	goto aI
en:
	jL = cF
	cG = U - (U+-1)&-64
	goto aJ
aC:
	if fL != 0 {
		jL = jK
		cG = fL
		goto aJ
	}
	goto aI
el:
	jJ = U & -64
	m.StepsLeft = b - 1
	Fn1644(m, aR, jJ, y)
	a = m.M
	b = m.StepsLeft
	jK = aR + jJ
	fL = U & 63
	goto aC
aL:
	ah = c + 180
	j1 = *(*int32)(unsafe.Add(a, uint32(ah)+32))
	cT = *(*int32)(unsafe.Add(a, uint32(ah)+40))
	ai = j1 + cT
	*(*int32)(unsafe.Add(a, uint32(ah)+32)) = ai
	j2 = *(*int32)(unsafe.Add(a, uint32(ah)+36))
	if uint32(j1) <= uint32(ai) {
		cU = j2
		goto ey
	}
	j3 = j2 + 1
	*(*int32)(unsafe.Add(a, uint32(ah)+36)) = j3
	cU = j3
ey:
	f5 = c + 224
	j4 = 56
	if uint32(cT) < uint32(j4) {
		goto ez
	}
	cV = 120
eA:
	j5 = cV - cT
	if j5 == 0 {
		goto eB
	}
	base.MemoryCopy(m, f5+cT, int32(9199632), j5)
eB:
	j6 = f5 + cV
	j7 = 11
	j8 = 16711680
	j9 = 5
	ka = 65280
	*(*int32)(unsafe.Add(a, uint32(j6)+4)) = ai<<(uint(j7)%32)&j8 | ai<<27 | int32(uint32(ai)>>(uint(j9)%32))&ka | int32(uint32(ai)>>21)&255
	kb = cU << 3
	kc = 24
	*(*int32)(unsafe.Add(a, uint32(j6))) = cU<<(uint(j7)%32)&j8 | (kb|int32(uint32(ai)>>29))<<(uint(kc)%32) | int32(uint32(cU)>>(uint(j9)%32))&ka | int32(uint32(kb)>>(uint(kc)%32))
	m.StepsLeft = b - 1
	Fn1644(m, f5, cV+8, ah)
	a = m.M
	b = m.StepsLeft
	a4 = 0
eC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if a4 == 32 {
		goto eD
	}
	kd = *(*int32)(unsafe.Add(a, uint32(ah+a4)))
	ke = 16711935
	*(*int32)(unsafe.Add(a, uint32(d+a4))) = base.I32_rotr(kd&ke, int32(8)) | base.I32_rotr(kd, int32(24))&ke
	a4 = a4 + 4
	goto eC
ep:
	A = c + 180
	cO = *(*int32)(unsafe.Add(a, uint32(A)+40))
	if cO == 0 {
		aV = h
		W = e
		goto eE
	}
	cP = c + 224
	jU = 128 - cO
	if uint32(jU) < uint32(e) {
		goto eF
	}
	aU = e
eG:
	if aU == 0 {
		goto eH
	}
	base.MemoryCopy(m, cP+cO, h, aU)
eH:
	fX = aU + cO
	*(*int32)(unsafe.Add(a, uint32(A)+40)) = fX
	if uint32(fX) < 65 {
		goto aM
	}
	jV = fX & -64
	m.StepsLeft = b - 1
	Fn1644(m, cP, jV, A)
	a = m.M
	b = m.StepsLeft
	lw = *(*int32)(unsafe.Add(a, uint32(A)+40))
	fY = lw & 63
	*(*int32)(unsafe.Add(a, uint32(A)+40)) = fY
	if fY == 0 {
		goto aM
	}
	base.MemoryCopy(m, cP, cP+jV, fY)
aM:
	aV = h + aU
	W = e - aU
eE:
	if uint32(W) < 64 {
		jY = aV
		f1 = W
		goto aN
	}
	if aV&3 == 0 {
		goto eI
	}
	jW = c + 224
	cQ = aV
	fZ = W
eJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(fZ) < 65 {
		goto eK
	}
	f0 = 64
	base.MemoryCopy(m, jW, cQ, f0)
	m.StepsLeft = b - 1
	Fn1644(m, jW, f0, A)
	a = m.M
	b = m.StepsLeft
	cQ = cQ + f0
	fZ = fZ + -64
	goto eJ
er:
	aS = jN
	goto es
aO:
	goto aL
aP:
	fU = c + 224
	jT = *(*int32)(unsafe.Add(a, uint32(z)+40))
	if cM == 0 {
		goto eL
	}
	base.MemoryCopy(m, fU+jT, jS, cM)
eL:
	fV = jT + cM
	if uint32(fV) < 64 {
		fW = fV
		goto aQ
	}
	m.StepsLeft = b - 1
	Fn1644(m, fU, 64, z)
	a = m.M
	b = m.StepsLeft
	cN = fV + -64
	if cN == 0 {
		fW = cN
		goto aQ
	}
	base.MemoryCopy(m, fU, c+288, cN)
	fW = cN
aQ:
	*(*int32)(unsafe.Add(a, uint32(z)+40)) = fW
	goto aO
ew:
	jS = cL
	cM = V - (V+-1)&-64
	goto aP
aH:
	if fT != 0 {
		jS = jR
		cM = fT
		goto aP
	}
	goto aO
eu:
	jQ = V & -64
	m.StepsLeft = b - 1
	Fn1644(m, aT, jQ, z)
	a = m.M
	b = m.StepsLeft
	jR = aT + jQ
	fT = V & 63
	goto aH
eF:
	aU = jU
	goto eG
aR:
	goto aL
aS:
	f2 = c + 224
	j0 = *(*int32)(unsafe.Add(a, uint32(A)+40))
	if cR == 0 {
		goto eM
	}
	base.MemoryCopy(m, f2+j0, jZ, cR)
eM:
	f3 = j0 + cR
	if uint32(f3) < 64 {
		f4 = f3
		goto aT
	}
	m.StepsLeft = b - 1
	Fn1644(m, f2, 64, A)
	a = m.M
	b = m.StepsLeft
	cS = f3 + -64
	if cS == 0 {
		f4 = cS
		goto aT
	}
	base.MemoryCopy(m, f2, c+288, cS)
	f4 = cS
aT:
	*(*int32)(unsafe.Add(a, uint32(A)+40)) = f4
	goto aR
eK:
	jZ = cQ
	cR = W - (W+-1)&-64
	goto aS
aN:
	if f1 != 0 {
		jZ = jY
		cR = f1
		goto aS
	}
	goto aR
eI:
	jX = W & -64
	m.StepsLeft = b - 1
	Fn1644(m, aV, jX, A)
	a = m.M
	b = m.StepsLeft
	jY = aV + jX
	f1 = W & 63
	goto aN
eD:
	Q = Q + 1
	goto dC
ez:
	cV = j4
	goto eA
dM:
	cX = l3
	goto dN
dO:
	ki = kh
	goto dP
dR:
	kk = cW
	goto dS
dT:
	f7 = cY
	goto dU
dV:
	a5 = f7
	goto dW
dX:
	kp = ko
	goto dY
an:
	lF = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	lG = int32(*(*uint8)(unsafe.Add(a, uint32(d)+21)))
	lH = int32(*(*uint8)(unsafe.Add(a, uint32(d)+11)))
	c1 = c0
	gb = lF<<8 | lG<<16 | lH
	c2 = 0
eN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kt = ks + c2
	if c2 == -4 {
		goto eO
	}
	if !(kt < 1) {
		lI = int32(*(*uint8)(unsafe.Add(a, uint32(gb&63)+uint32(_consts[6]))))
		*(*uint8)(unsafe.Add(a, uint32(c1))) = uint8(lI)
		c1 = c1 + 1
		gb = int32(uint32(gb) >> 6)
		c2 = c2 + -1
		goto eN
	}
eO:
	lJ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+22)))
	lK = int32(*(*uint8)(unsafe.Add(a, uint32(d)+12)))
	lL = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	c3 = kt
	c4 = c1
	gc = lJ<<8 | lK<<16 | lL
	gd = 4
eP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if gd == 0 {
		goto eQ
	}
	if !(c3 < 1) {
		ku = -1
		lM = int32(*(*uint8)(unsafe.Add(a, uint32(gc&63)+uint32(_consts[6]))))
		*(*uint8)(unsafe.Add(a, uint32(c4))) = uint8(lM)
		c3 = c3 + ku
		c4 = c4 + 1
		gc = int32(uint32(gc) >> 6)
		gd = gd + ku
		goto eP
	}
eQ:
	lN = int32(*(*uint8)(unsafe.Add(a, uint32(d)+13)))
	lO = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	lP = int32(*(*uint8)(unsafe.Add(a, uint32(d)+23)))
	c5 = c4
	ge = lN<<8 | lO<<16 | lP
	c6 = 0
eR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kv = c3 + c6
	if c6 == -4 {
		goto eS
	}
	if !(kv < 1) {
		lQ = int32(*(*uint8)(unsafe.Add(a, uint32(ge&63)+uint32(_consts[6]))))
		*(*uint8)(unsafe.Add(a, uint32(c5))) = uint8(lQ)
		c5 = c5 + 1
		ge = int32(uint32(ge) >> 6)
		c6 = c6 + -1
		goto eR
	}
eS:
	lR = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	lS = int32(*(*uint8)(unsafe.Add(a, uint32(d)+24)))
	lT = int32(*(*uint8)(unsafe.Add(a, uint32(d)+14)))
	c7 = c5
	gf = lR<<8 | lS<<16 | lT
	c8 = 0
eT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kw = kv + c8
	if c8 == -4 {
		goto eU
	}
	if !(kw < 1) {
		lU = int32(*(*uint8)(unsafe.Add(a, uint32(gf&63)+uint32(_consts[6]))))
		*(*uint8)(unsafe.Add(a, uint32(c7))) = uint8(lU)
		c7 = c7 + 1
		gf = int32(uint32(gf) >> 6)
		c8 = c8 + -1
		goto eT
	}
eU:
	lV = int32(*(*uint8)(unsafe.Add(a, uint32(d)+25)))
	lW = int32(*(*uint8)(unsafe.Add(a, uint32(d)+15)))
	lX = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	c9 = kw
	da = c7
	gg = lV<<8 | lW<<16 | lX
	gh = 4
eV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if gh == 0 {
		goto eW
	}
	if !(c9 < 1) {
		kx = -1
		lY = int32(*(*uint8)(unsafe.Add(a, uint32(gg&63)+uint32(_consts[6]))))
		*(*uint8)(unsafe.Add(a, uint32(da))) = uint8(lY)
		c9 = c9 + kx
		da = da + 1
		gg = int32(uint32(gg) >> 6)
		gh = gh + kx
		goto eV
	}
eW:
	lZ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	l4 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+6)))
	l5 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+26)))
	db = da
	gi = lZ<<8 | l4<<16 | l5
	dc = 0
eX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ky = c9 + dc
	if dc == -4 {
		goto eY
	}
	if !(ky < 1) {
		l6 = int32(*(*uint8)(unsafe.Add(a, uint32(gi&63)+uint32(_consts[6]))))
		*(*uint8)(unsafe.Add(a, uint32(db))) = uint8(l6)
		db = db + 1
		gi = int32(uint32(gi) >> 6)
		dc = dc + -1
		goto eX
	}
eY:
	l7 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+7)))
	l8 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+27)))
	l9 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+17)))
	dd = db
	gj = l7<<8 | l8<<16 | l9
	de = 0
eZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kz = ky + de
	if de == -4 {
		goto e0
	}
	if !(kz < 1) {
		ma = int32(*(*uint8)(unsafe.Add(a, uint32(gj&63)+uint32(_consts[6]))))
		*(*uint8)(unsafe.Add(a, uint32(dd))) = uint8(ma)
		dd = dd + 1
		gj = int32(uint32(gj) >> 6)
		de = de + -1
		goto eZ
	}
e0:
	mb = int32(*(*uint8)(unsafe.Add(a, uint32(d)+28)))
	mc = int32(*(*uint8)(unsafe.Add(a, uint32(d)+18)))
	md = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	df = kz
	dg = dd
	gk = mb<<8 | mc<<16 | md
	gl = 4
e1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if gl == 0 {
		goto e2
	}
	if !(df < 1) {
		kA = -1
		me = int32(*(*uint8)(unsafe.Add(a, uint32(gk&63)+uint32(_consts[6]))))
		*(*uint8)(unsafe.Add(a, uint32(dg))) = uint8(me)
		df = df + kA
		dg = dg + 1
		gk = int32(uint32(gk) >> 6)
		gl = gl + kA
		goto e1
	}
e2:
	mf = int32(*(*uint8)(unsafe.Add(a, uint32(d)+19)))
	mg = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	mh = int32(*(*uint8)(unsafe.Add(a, uint32(d)+29)))
	dh = dg
	gm = mf<<8 | mg<<16 | mh
	di = 0
e3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kB = df + di
	if di == -4 {
		goto e4
	}
	if !(kB < 1) {
		mi = int32(*(*uint8)(unsafe.Add(a, uint32(gm&63)+uint32(_consts[6]))))
		*(*uint8)(unsafe.Add(a, uint32(dh))) = uint8(mi)
		dh = dh + 1
		gm = int32(uint32(gm) >> 6)
		di = di + -1
		goto e3
	}
e4:
	mj = int32(*(*uint16)(unsafe.Add(a, uint32(d)+30)))
	dj = 0
	dk = dh
	gn = mj
e5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kC = kB + dj
	if dj == -3 {
		goto e6
	}
	if !(kC < 1) {
		mk = int32(*(*uint8)(unsafe.Add(a, uint32(gn&63)+uint32(_consts[6]))))
		*(*uint8)(unsafe.Add(a, uint32(dk))) = uint8(mk)
		dj = dj + -1
		dk = dk + 1
		gn = int32(uint32(gn) >> 6)
		goto e5
	}
e6:
	kD = 0
	if kD < kC {
		goto e7
	}
	*(*int32)(unsafe.Add(a, _consts[7])) = 68
	gp = kD
e8:
	*(*int64)(unsafe.Add(a, uint32(c)+204)) = 6620516960021240235
	*(*int64)(unsafe.Add(a, uint32(c)+196)) = -7276294671082564993
	*(*int64)(unsafe.Add(a, uint32(c)+188)) = -6534734903820487822
	*(*int64)(unsafe.Add(a, uint32(c)+180)) = -4942790177982912921
	*(*int32)(unsafe.Add(a, uint32(c)+220)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+212)) = 0
	aj = c + 180
	kE = *(*int32)(unsafe.Add(a, uint32(aj)+32))
	dl = *(*int32)(unsafe.Add(a, uint32(aj)+40))
	ak = kE + dl
	*(*int32)(unsafe.Add(a, uint32(aj)+32)) = ak
	kF = *(*int32)(unsafe.Add(a, uint32(aj)+36))
	if uint32(kE) <= uint32(ak) {
		dm = kF
		goto e9
	}
	kG = kF + 1
	*(*int32)(unsafe.Add(a, uint32(aj)+36)) = kG
	dm = kG
e9:
	gq = c + 224
	kH = 56
	if uint32(dl) < uint32(kH) {
		goto fa
	}
	dn = 120
fb:
	kI = dn - dl
	if kI == 0 {
		goto fc
	}
	base.MemoryCopy(m, gq+dl, int32(9199632), kI)
fc:
	kJ = gq + dn
	kK = 11
	kL = 16711680
	kM = 5
	kN = 65280
	*(*int32)(unsafe.Add(a, uint32(kJ)+4)) = ak<<(uint(kK)%32)&kL | ak<<27 | int32(uint32(ak)>>(uint(kM)%32))&kN | int32(uint32(ak)>>21)&255
	kO = dm << 3
	kP = 24
	*(*int32)(unsafe.Add(a, uint32(kJ))) = dm<<(uint(kK)%32)&kL | (kO|int32(uint32(ak)>>29))<<(uint(kP)%32) | int32(uint32(dm)>>(uint(kM)%32))&kN | int32(uint32(kO)>>(uint(kP)%32))
	m.StepsLeft = b - 1
	Fn1644(m, gq, dn+8, aj)
	a = m.M
	b = m.StepsLeft
	a6 = 0
fd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if a6 == 32 {
		goto aU
	}
	kQ = *(*int32)(unsafe.Add(a, uint32(aj+a6)))
	kR = 16711935
	*(*int32)(unsafe.Add(a, uint32(d+a6))) = base.I32_rotr(kQ&kR, int32(8)) | base.I32_rotr(kQ, int32(24))&kR
	a6 = a6 + 4
	goto fd
e7:
	ml = 0
	*(*uint8)(unsafe.Add(a, uint32(dk))) = uint8(ml)
	gp = l2
	goto e8
aU:
	base.MemoryFill(m, C, int32(0), int32(32))
	if e == 0 {
		goto fe
	}
	base.MemoryFill(m, h, int32(0), e)
fe:
	if f == 0 {
		goto ff
	}
	base.MemoryFill(m, aJ, int32(0), f)
ff:
	base.MemoryFill(m, c+180, int32(0), int32(172))
	base.MemoryFill(m, c+8, int32(0), int32(172))
	if dH == 0 {
		goto aV
	}
	if e == 0 {
		goto aV
	}
	base.MemoryFill(m, dH, int32(0), e)
aV:
	if dK == 0 {
		goto aW
	}
	if f == 0 {
		goto aW
	}
	base.MemoryFill(m, dK, int32(0), f)
aW:
	if base.B2i32(dI == 0)|g2 != 0 {
		goto fg
	}
	m.StepsLeft = b - 1
	Fn5416(m, dI)
	a = m.M
	b = m.StepsLeft
	mm = m.ExcPending
	if mm != 0 {
		goto a
	}
fg:
	if g3 != 0 {
		goto aX
	}
	if dL == 0 {
		goto aX
	}
	m.StepsLeft = b - 1
	Fn5416(m, dL)
	a = m.M
	b = m.StepsLeft
	mn = m.ExcPending
	if mn != 0 {
		goto a
	}
aX:
	if uint32(e) < 32769 {
		gr = gp
		goto e
	}
	m.StepsLeft = b - 1
	Fn5416(m, h)
	a = m.M
	b = m.StepsLeft
	mo = m.ExcPending
	if mo != 0 {
		goto a
	}
	gr = gp
	goto e
fa:
	dn = kH
	goto fb
	goto aU
}
func Fn2536(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var cH, c, au, cI, av, l, o, u, j, bb, cJ, L, bc, bd, N, cK int32
	var O, be, bf, P, cL, Q, bg, bh, bi, R, cM, bj, v, p, q, cN int32
	var ac, aw, cO, bk, bl, bm, ax, ay, ad, E, F, ae, bn, cP, bo, G int32
	var cQ, cR, cS, az, bp, bq, br, cT, bs, aA, bt, S, cU, cV, cW, s int32
	var w, A, x, H, af, cX, aB, aC, aD, aE, bu, bv, bw, bx, by, bz int32
	var cY, aF, T, bA, aG, bB, bC, cZ, bD, bE, c0, bF, c1, bG, c2, c3 int32
	var c4, aH, bH, c5, c6, y, I, ag, c7, bI, bJ, bK, c8, U, aI, bL int32
	var aJ, bM, bN, c9, bO, bP, da, bQ, db, bR, bS, dc, dd, aK, aL, aM int32
	var aN, aO, aP, aQ, aR, ah, f, r, aS, V, B, t, k, z, aT, de int32
	var bT, df, e, dg, g, W, bU, ai, C, dh, d, di, dj, dk, dl, bV int32
	var dm, aU, J, dn, bW, do, dp, dq, bX, dr, ds, dt, du, dv, X, dw int32
	var bY, aj, Y, bZ, b0, dx, aV, b1, aW, b2, b3, dy, dz, dA, dB, dC int32
	var b4, b5, ak, al, b6, b7, dD, aX, b8, b9, am, dE, dF, dG, dH, an int32
	var ca, cb, dI, Z, cc, aY, dJ, aZ, cd, a0, ce, dK, aa, a1, cf, dL int32
	var dM, cg, dN, dO, dP, dQ, ch, dR, ci, dS, cj, ck, dT, dU, cl, cm int32
	var cn, dV, dW, co, dX, dY, n, dZ, ao, d0, ap, d1, cp, aq, d2, a2 int32
	var K, cq, cr, cs, ct, a3, cu, cv, cw, a4, cx, cy, d3, ab, cz, a5 int32
	var a6, ar, a7, a8, a9, cA, d4, d5, d6, d7, d8, cB, d9, ea, eb, ec int32
	var ed, cC, ee, ef, eg, eh, ei, cD, ej, ek, el, em, en, cE, eo, ep int32
	var eq, er, es, cF, et, ba, eu, ev, h, i, ew, as, at, ex, ey, ez int32
	var cG int32
	var eA, eB, D float64
	cH = m.G0
	c = cH - 656
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = l0
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = 0
	m.StepsLeft = b - 1
	au = Fn5403(m)
	a = m.M
	b = m.StepsLeft
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(au)+8)) = 1030792151040
	*(*int64)(unsafe.Add(a, uint32(au))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = au
	av = c + 144 | 1
	l = l1
	o = -1
	u = 0
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l == 0 {
		goto A
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+132))
	bb = 0
	if j&3 == bb {
		goto p
	}
	if l == 0 {
		goto p
	}
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if cJ != 37 {
		goto B
	}
	E = j
	F = l
e:
	ae = E
	bn = F
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	if cP != 37 {
		goto D
	}
	G = ae
E:
	if G != 0 {
		goto F
	}
	m.StepsLeft = b - 1
	Fn2537(m, c+120, c+124, j, l)
	a = m.M
	b = m.StepsLeft
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
A:
	if o < 0 {
		goto G
	}
	if l4 != -1 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(c))) = o + 1
	m.StepsLeft = b - 1
	Fn5355(m, 8459298, c)
	a = m.M
	b = m.StepsLeft
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
c:
	ey = *(*int32)(unsafe.Add(a, uint32(c)+120))
	m.StepsLeft = b - 1
	Fn5416(m, ey)
	a = m.M
	b = m.StepsLeft
	ez = m.ExcPending
	if ez != 0 {
		goto a
	}
	cG = 0
I:
	m.G0 = c + 656
	m.StepsLeft = b
	return cG
a:
	m.StepsLeft = b
	return 0
h:
	ex = *(*int32)(unsafe.Add(a, uint32(c)+128))
	l = ex
	o = as
	u = at
	goto z
b:
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = h + 1
	ew = *(*int32)(unsafe.Add(a, uint32(c)+128))
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = ew + -1
	as = o
	at = i
	goto h
i:
	aT = *(*int32)(unsafe.Add(a, uint32(c)+132))
	de = int32(*(*uint8)(unsafe.Add(a, uint32(aT))))
	if de != 108 {
		e = aT
		goto J
	}
	bT = aT + 1
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = bT
	df = *(*int32)(unsafe.Add(a, uint32(c)+128))
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = df + -1
	e = bT
J:
	dg = base.B2i32(V == -1)
	g = ah + dg
	if V == -1 {
		goto K
	}
	W = V
L:
	if W < l3 {
		goto M
	}
	if W < o {
		goto N
	}
	bU = W
O:
	as = bU
	at = g
	goto h
j:
	ah = aK
	f = aL
	r = aM
	aS = aN
	V = aO
	B = aP
	t = aQ
	k = aR
	z = 0
	goto i
k:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+132))
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	if c7 == 46 {
		goto P
	}
	aK = y
	aL = A
	aM = I
	aN = 1
	aO = S
	aP = 0
	aQ = x
	aR = H
	goto j
Q:
	m.StepsLeft = b - 1
	Fn5355(m, 8441786, 0)
	a = m.M
	b = m.StepsLeft
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	goto c
G:
	aH = *(*int32)(unsafe.Add(a, uint32(c)+120))
	bH = *(*int32)(unsafe.Add(a, uint32(c)+124))
	*(*int32)(unsafe.Add(a, uint32(aH)+12)) = bH
	c5 = 0
	*(*uint8)(unsafe.Add(a, uint32(aH+bH)+16)) = uint8(c5)
	cG = aH
	goto I
H:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l4 + l3
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l4 + o + 1
	m.StepsLeft = b - 1
	Fn5354(m, 8459441, c+16)
	a = m.M
	b = m.StepsLeft
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	goto c
F:
	if G != j {
		goto R
	}
	az = j
	bp = l
S:
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = bp + -1
	bq = az + 1
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = bq
	br = int32(*(*uint8)(unsafe.Add(a, uint32(az)+1)))
	if br != 37 {
		goto T
	}
	m.StepsLeft = b - 1
	Fn2538(m, c+120, c+124, 37)
	a = m.M
	b = m.StepsLeft
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	h = bq
	i = u
	goto b
l:
	G = 0
	goto E
d:
	if v == 0 {
		goto l
	}
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if cN == 37 {
		ay = p
		ad = q
		goto q
	}
	if uint32(q) < 4 {
		ay = p
		ad = q
		goto q
	}
	ac = p
	aw = q
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cO = *(*int32)(unsafe.Add(a, uint32(ac)))
	bk = cO ^ 623191333
	bl = -2139062144
	if (16843008-bk|bk)&bl != bl {
		E = ac
		F = aw
		goto e
	}
	bm = ac + 4
	ax = aw + -4
	if 3 < uint32(ax) {
		ac = bm
		aw = ax
		goto U
	}
	ay = bm
	ad = ax
q:
	if ad == 0 {
		goto l
	}
	E = ay
	F = ad
	goto e
p:
	v = base.B2i32(l != bb)
	p = j
	q = l
	goto d
B:
	L = l + -1
	bc = 0
	bd = base.B2i32(L != bc)
	N = j + 1
	if N&3 == bc {
		v = bd
		p = N
		q = L
		goto d
	}
	if L == 0 {
		v = bd
		p = N
		q = L
		goto d
	}
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if cK == 37 {
		E = N
		F = L
		goto e
	}
	O = l + -2
	be = 0
	bf = base.B2i32(O != be)
	P = j + 2
	if P&3 == be {
		v = bf
		p = P
		q = O
		goto d
	}
	if O == 0 {
		v = bf
		p = P
		q = O
		goto d
	}
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if cL == 37 {
		E = P
		F = O
		goto e
	}
	Q = l + -3
	bg = 0
	bh = base.B2i32(Q != bg)
	bi = 3
	R = j + bi
	if R&bi == bg {
		v = bh
		p = R
		q = Q
		goto d
	}
	if Q == 0 {
		v = bh
		p = R
		q = Q
		goto d
	}
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if cM == 37 {
		E = R
		F = Q
		goto e
	}
	bj = l + -4
	v = base.B2i32(bj != 0)
	p = j + 4
	q = bj
	goto d
D:
	bo = bn + -1
	if bo != 0 {
		ae = ae + 1
		bn = bo
		goto C
	}
	goto l
R:
	m.StepsLeft = b - 1
	Fn2537(m, c+120, c+124, j, G-j)
	a = m.M
	b = m.StepsLeft
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	az = G
	bp = l + j - G
	goto S
T:
	bs = 32
	if !(26 <= uint32(base.I32_extend8_s(br|bs)+-97)) {
		aA = 0
		bt = 1
		aK = u
		aL = bs
		aM = aA
		aN = bt
		aO = -1
		aP = aA
		aQ = aA
		aR = bt
		goto j
	}
	m.StepsLeft = b - 1
	S = Fn2533(m, c+132, c+128)
	a = m.M
	b = m.StepsLeft
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	if S == -2 {
		goto c
	}
	cV = *(*int32)(unsafe.Add(a, uint32(c)+128))
	cW = *(*int32)(unsafe.Add(a, uint32(c)+132))
	s = cW
	w = cV
	A = 32
	x = 0
	H = 1
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	switch af + -39 {
	case 0:
		goto W
	case 1, 2, 5, 7, 8:
		goto r
	case 3:
		goto X
	case 4:
		goto Y
	case 6:
		bu = s
		bv = 0
		bw = w
		bx = A
		by = x
		goto Z
	case 9:
		goto aa
	default:
	}
	if af != 32 {
		goto r
	}
aa:
	aB = s
	aC = w
	aD = af
	aE = x
s:
	bu = aB
	bv = H
	bw = aC
	bx = aD
	by = aE
Z:
	s = bu + 1
	w = bw + -1
	A = bx
	x = by
	H = bv
	goto V
r:
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = w
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = s
	if uint32(base.I32_extend8_s(af)+-48) <= 9 {
		goto ab
	}
	y = u
	I = 0
	goto k
X:
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = w + -1
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = s + 1
	m.StepsLeft = b - 1
	bz = Fn2533(m, c+132, c+128)
	a = m.M
	b = m.StepsLeft
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	switch bz + 2 {
	case 0:
		goto c
	case 1:
		goto ac
	default:
		aF = u
		T = bz
	}
ad:
	if T < l3 {
		goto ae
	}
	if T < o {
		goto af
	}
	bA = T
ag:
	as = bA
	at = aF
	goto h
Y:
	aB = s
	aC = w
	aD = A
	aE = 1
	goto s
W:
	if uint32(w) < 2 {
		goto Q
	}
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(s)+1)))
	aB = s + 1
	aC = w + -1
	aD = cX
	aE = x
	goto s
ac:
	aF = u + 1
	T = u
	goto ad
ae:
	aG = l2 + T<<4
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(aG)+8)))
	if bB != 10 {
		bD = bB
		bE = aG
		goto ah
	}
	bC = *(*int32)(unsafe.Add(a, uint32(aG)))
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(bC)+16)))
	bD = cZ
	bE = bC + 8
ah:
	if bD&255 == 4 {
		goto ai
	}
	m.StepsLeft = b - 1
	Fn5355(m, 8443236, 0)
	a = m.M
	b = m.StepsLeft
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	goto c
af:
	bA = o
	goto ag
ai:
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	if -1 < bF {
		y = aF
		I = bF
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = 2147483647
	m.StepsLeft = b - 1
	Fn5355(m, 8513686, c+112)
	a = m.M
	b = m.StepsLeft
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	goto c
ab:
	m.StepsLeft = b - 1
	bG = Fn2534(m, c+132, c+128)
	a = m.M
	b = m.StepsLeft
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	if -1 < bG {
		y = u
		I = bG
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 2147483647
	m.StepsLeft = b - 1
	Fn5355(m, 8513686, c+64)
	a = m.M
	b = m.StepsLeft
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	goto c
P:
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = ag + 1
	bI = *(*int32)(unsafe.Add(a, uint32(c)+128))
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = bI + -1
	bJ = int32(*(*int8)(unsafe.Add(a, uint32(ag)+1)))
	if bJ != 42 {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = bI + -2
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = ag + 2
	m.StepsLeft = b - 1
	bK = Fn2533(m, c+132, c+128)
	a = m.M
	b = m.StepsLeft
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	switch bK + 2 {
	case 0:
		goto c
	case 1:
		goto ak
	default:
		U = bK
		aI = y
	}
al:
	if U < l3 {
		goto am
	}
	if U < o {
		goto an
	}
	bL = U
ao:
	as = bL
	at = aI
	goto h
aj:
	bR = 0
	if uint32(bJ+-48) <= 9 {
		goto ap
	}
	aK = y
	aL = A
	aM = I
	aN = bR
	aO = S
	aP = 0
	aQ = x
	aR = H
	goto j
ak:
	U = y
	aI = y + 1
	goto al
am:
	aJ = l2 + U<<4
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(aJ)+8)))
	if bM != 10 {
		bO = bM
		bP = aJ
		goto aq
	}
	bN = *(*int32)(unsafe.Add(a, uint32(aJ)))
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(bN)+16)))
	bO = c9
	bP = bN + 8
aq:
	if bO&255 == 4 {
		goto ar
	}
	m.StepsLeft = b - 1
	Fn5355(m, 8443207, 0)
	a = m.M
	b = m.StepsLeft
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	goto c
an:
	bL = o
	goto ao
ar:
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	if !(bQ <= -2) {
		ah = aI
		f = A
		r = I
		aS = 0
		V = S
		B = bQ
		t = x
		k = H
		z = 1
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = 2147483647
	m.StepsLeft = b - 1
	Fn5355(m, 8513615, c+80)
	a = m.M
	b = m.StepsLeft
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	goto c
ap:
	m.StepsLeft = b - 1
	bS = Fn2534(m, c+132, c+128)
	a = m.M
	b = m.StepsLeft
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	if -1 < bS {
		ah = y
		f = A
		r = I
		aS = bR
		V = S
		B = bS
		t = x
		k = H
		z = 1
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = 2147483647
	m.StepsLeft = b - 1
	Fn5355(m, 8513651, c+96)
	a = m.M
	b = m.StepsLeft
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	goto c
M:
	ai = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	C = ai & 255
	if base.B2i32(B != -1)|(z^1) != 0 {
		goto m
	}
	if uint32(C+-71) < 2 {
		goto m
	}
	if uint32(C+-103) < 2 {
		goto m
	}
	m.StepsLeft = b - 1
	Fn5355(m, 8529642, 0)
	a = m.M
	b = m.StepsLeft
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	goto c
K:
	W = ah
	goto L
N:
	bU = o
	goto O
m:
	d = l2 + W<<4
	switch C + -98 {
	case 0:
		goto as
	case 1:
		goto at
	case 2:
		goto au
	case 3, 4, 5, 6:
		goto t
	case 7, 8, 9, 10, 11, 12, 14, 15, 16, 18, 20, 21:
		ba = ai
		goto n
	case 13:
		goto av
	case 17:
		goto aw
	case 19:
		goto ax
	case 22:
		goto ay
	default:
	}
	if uint32(C+-69) < 4 {
		goto t
	}
	if C == 37 {
		goto az
	}
	if C == 88 {
		goto aA
	}
	if C != 0 {
		ba = ai
		goto n
	}
	di = *(*int32)(unsafe.Add(a, uint32(c)+128))
	if di != 0 {
		ba = 0
		goto n
	}
	m.StepsLeft = b - 1
	Fn5355(m, 8472187, 0)
	a = m.M
	b = m.StepsLeft
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	goto c
az:
	m.StepsLeft = b - 1
	Fn2538(m, c+120, c+124, 37)
	a = m.M
	b = m.StepsLeft
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
	h = e
	i = g
	goto b
n:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = ba
	m.StepsLeft = b - 1
	Fn5355(m, 8566179, c+32)
	a = m.M
	b = m.StepsLeft
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	goto c
as:
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if ep != 4 {
		goto aB
	}
	eq = *(*int32)(unsafe.Add(a, uint32(d)))
	cF = eq
aC:
	m.StepsLeft = b - 1
	Fn2540(m, c+120, c+124, cF, r, base.I32_extend8_s(f), k, 1, 10115504, z)
	a = m.M
	b = m.StepsLeft
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	h = e
	i = g
	goto b
aA:
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if ek != 4 {
		goto aD
	}
	el = *(*int32)(unsafe.Add(a, uint32(d)))
	cE = el
aE:
	m.StepsLeft = b - 1
	Fn2540(m, c+120, c+124, cE, r, base.I32_extend8_s(f), k, 4, 10115536, z)
	a = m.M
	b = m.StepsLeft
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	h = e
	i = g
	goto b
ay:
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if ef != 4 {
		goto aF
	}
	eg = *(*int32)(unsafe.Add(a, uint32(d)))
	cD = eg
aG:
	m.StepsLeft = b - 1
	Fn2540(m, c+120, c+124, cD, r, base.I32_extend8_s(f), k, 4, 10115504, z)
	a = m.M
	b = m.StepsLeft
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	h = e
	i = g
	goto b
av:
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if ea != 4 {
		goto aH
	}
	eb = *(*int32)(unsafe.Add(a, uint32(d)))
	cC = eb
aI:
	m.StepsLeft = b - 1
	Fn2540(m, c+120, c+124, cC, r, base.I32_extend8_s(f), k, 3, 10115504, z)
	a = m.M
	b = m.StepsLeft
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	h = e
	i = g
	goto b
at:
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if d5 != 4 {
		goto aJ
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(d)))
	cB = d6
aK:
	m.StepsLeft = b - 1
	Fn2538(m, c+120, c+124, base.I32_extend8_s(cB))
	a = m.M
	b = m.StepsLeft
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	h = e
	i = g
	goto b
t:
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if dF != 5 {
		goto aL
	}
	eA = *(*float64)(unsafe.Add(a, uint32(d)))
	an = ai
	D = eA
aM:
	ca = 0
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = ca
	*(*uint8)(unsafe.Add(a, uint32(c)+139)) = uint8(ca)
	if aS != 0 {
		Z = 6
		goto u
	}
	if 54 <= B {
		goto aN
	}
	Z = B
u:
	if base.F64_eq(D, D) != 0 {
		goto aO
	}
	cc = 3
	aY = 0
	m.StepsLeft = b - 1
	Fn2539(m, c+120, c+124, 8526771, cc, aY, base.I32_extend8_s(f), k, cc, aY, aY, t)
	a = m.M
	b = m.StepsLeft
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	h = e
	i = g
	goto b
ax:
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if dz != 4 {
		goto aP
	}
	dA = *(*int32)(unsafe.Add(a, uint32(d)))
	b4 = dA
aQ:
	b5 = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+643)) = uint8(b5)
	ak = b4
	al = b5
aR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b6 = 10
	b7 = base.I32_div_u_s(ak, b6)
	dD = b7*246 + ak + 48
	*(*uint8)(unsafe.Add(a, uint32(c+144+al+498))) = uint8(dD)
	aX = al + -1
	if uint32(ak) < uint32(b6) {
		goto aS
	}
	if al != -498 {
		ak = b7
		al = aX
		goto aR
	}
aS:
	if k != 0 {
		goto aT
	}
	b8 = 32
aU:
	if f&255 == 48 {
		goto aV
	}
	b9 = f
aW:
	am = 0
	m.StepsLeft = b - 1
	Fn2539(m, c+120, c+124, c+144+aX+499, r, 0, base.I32_extend8_s(b9), k, am-aX, am, am, am)
	a = m.M
	b = m.StepsLeft
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	h = e
	i = g
	goto b
au:
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if ds != 4 {
		goto aX
	}
	dt = *(*int32)(unsafe.Add(a, uint32(d)))
	X = dt
aY:
	dw = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+643)) = uint8(dw)
	bY = X >> 31
	aj = X ^ bY - bY
	Y = 498
aZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bZ = 10
	b0 = base.I32_div_u_s(aj, bZ)
	dx = b0*246 + aj + 48
	*(*uint8)(unsafe.Add(a, uint32(c+144+Y))) = uint8(dx)
	aV = Y + -1
	if uint32(aj) < uint32(bZ) {
		goto a0
	}
	if 2 < uint32(Y+1) {
		aj = b0
		Y = aV
		goto aZ
	}
a0:
	if 0 <= X {
		goto a1
	}
	b1 = 45
a2:
	*(*uint8)(unsafe.Add(a, uint32(c+144+aV))) = uint8(b1)
	aW = aV
a3:
	if k != 0 {
		goto a4
	}
	b2 = 32
a5:
	if f&255 == 48 {
		goto a6
	}
	b3 = f
a7:
	m.StepsLeft = b - 1
	Fn2539(m, c+120, c+124, c+144+aW, r, 0, base.I32_extend8_s(b3), k, 499-aW, int32(uint32(X)>>31), 0, t)
	a = m.M
	b = m.StepsLeft
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	h = e
	i = g
	goto b
aw:
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if dk != 6 {
		goto a8
	}
	dl = *(*int32)(unsafe.Add(a, uint32(d)))
	aU = dl
	J = 0
a9:
	dn = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	bW = 0
	m.StepsLeft = b - 1
	Fn2539(m, c+120, c+124, aU+16, r, B, base.I32_extend8_s(f), k, dn, bW, z, bW)
	a = m.M
	b = m.StepsLeft
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	if J == 0 {
		h = e
		i = g
		goto b
	}
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(J)+4)))
	if dp&64 != 0 {
		h = e
		i = g
		goto b
	}
	dq = *(*int32)(unsafe.Add(a, uint32(J)))
	bX = dq + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bX
	if bX != 0 {
		h = e
		i = g
		goto b
	}
	m.StepsLeft = b - 1
	Fn5416(m, J)
	a = m.M
	b = m.StepsLeft
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	h = e
	i = g
	goto b
a8:
	m.StepsLeft = b - 1
	bV = Fn5123(m, d)
	a = m.M
	b = m.StepsLeft
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	aU = bV
	J = bV
	goto a9
aX:
	m.StepsLeft = b - 1
	du = Fn5109(m, d, 0)
	a = m.M
	b = m.StepsLeft
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	X = du
	goto aY
a1:
	if t == 0 {
		aW = Y + 0
		goto a3
	}
	b1 = 43
	goto a2
a4:
	b2 = f
	goto a5
a6:
	b3 = b2
	goto a7
aP:
	m.StepsLeft = b - 1
	dB = Fn5109(m, d, 0)
	a = m.M
	b = m.StepsLeft
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	b4 = dB
	goto aQ
aT:
	b8 = f
	goto aU
aV:
	b9 = b8
	goto aW
aL:
	m.StepsLeft = b - 1
	eB = Fn5122(m, d)
	a = m.M
	b = m.StepsLeft
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	an = dH
	D = eB
	goto aM
aN:
	cb = 53
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = cb
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = B
	m.StepsLeft = b - 1
	Fn6840(m, 0, 8, 8414485, c+48)
	a = m.M
	b = m.StepsLeft
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	Z = cb
	goto u
aO:
	if base.F64_ne(base.F64_abs(D), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto ba
	}
	aZ = base.F64_lt(D, float64(0))
	if aZ != 0 {
		goto bb
	}
	cd = 8530353
bc:
	if aZ != 0 {
		goto bd
	}
	a0 = 3
be:
	ce = 0
	m.StepsLeft = b - 1
	Fn2539(m, c+120, c+124, cd, a0, ce, base.I32_extend8_s(f), k, a0, aZ, ce, t)
	a = m.M
	b = m.StepsLeft
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	h = e
	i = g
	goto b
ba:
	aa = an & 255
	switch aa + -69 {
	case 0, 1:
		goto v
	case 2, 3:
		goto w
	default:
	}
	a1 = 0
	switch aa + -101 {
	case 0, 1:
		goto v
	case 2, 3:
		goto w
	default:
		a7 = a1
		a8 = a1
		a9 = a1
	}
x:
	cA = 0
	m.StepsLeft = b - 1
	Fn2539(m, c+120, c+124, a7, r, cA, base.I32_extend8_s(f), k, a9, a8, cA, t)
	a = m.M
	b = m.StepsLeft
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	h = e
	i = g
	goto b
bb:
	cd = 8530352
	goto bc
bd:
	a0 = 4
	goto be
o:
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = ar
	a7 = a5
	a8 = a6
	a9 = ar
	goto x
w:
	cj = 1
	if uint32(cj) < uint32(Z) {
		goto bf
	}
	ck = cj
bg:
	if an&223 != 71 {
		cl = 46
		goto bh
	}
	dT = *(*int32)(unsafe.Add(a, _consts[8]))
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(dT))))
	cl = dU
bh:
	if uint32(aa) < 73 {
		goto bi
	}
	cm = 101
bj:
	m.StepsLeft = b - 1
	cn = Fn167(m, D, ck, base.I32_extend8_s(cl), cm, av)
	a = m.M
	b = m.StepsLeft
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	dW = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+139)) = uint8(dW)
	co = int32(*(*uint8)(unsafe.Add(a, uint32(cn))))
	if co != 45 {
		goto bk
	}
	dX = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+139)) = uint8(dX)
	n = av
y:
	if n&3 == 0 {
		K = n
		goto f
	}
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if dZ != 0 {
		goto bl
	}
	cz = n - n
bm:
	a5 = n
	a6 = base.B2i32(co == 45)
	ar = cz
	goto o
v:
	if aa == 102 {
		goto bn
	}
	cf = an
bo:
	if aa != 102 {
		cg = 46
		goto bp
	}
	dL = *(*int32)(unsafe.Add(a, _consts[8]))
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(dL))))
	cg = dM
bp:
	m.StepsLeft = b - 1
	dN = Fn531(m, base.I32_extend8_s(cf), D, 0, Z, base.I32_extend8_s(cg), c+139, av, c+140)
	a = m.M
	b = m.StepsLeft
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(c)+139)))
	if dP != 1 {
		goto bq
	}
	dQ = 45
	*(*uint8)(unsafe.Add(a, uint32(c)+144)) = uint8(dQ)
	ch = 1
	dR = *(*int32)(unsafe.Add(a, uint32(c)+140))
	a5 = c + 144
	a6 = ch
	ar = dR + ch
	goto o
bn:
	cf = 70
	goto bo
bq:
	ci = *(*int32)(unsafe.Add(a, uint32(c)+140))
	if t == 0 {
		a7 = dN
		a8 = 0
		a9 = ci
		goto x
	}
	dS = 43
	*(*uint8)(unsafe.Add(a, uint32(c)+144)) = uint8(dS)
	a5 = c + 144
	a6 = 0
	ar = ci + 1
	goto o
bf:
	ck = Z
	goto bg
bi:
	cm = 69
	goto bj
bk:
	if t == 0 {
		n = cn
		goto y
	}
	dY = 43
	*(*uint8)(unsafe.Add(a, uint32(c)+144)) = uint8(dY)
	n = c + 144
	goto y
g:
	cz = ab - n
	goto bm
f:
	cq = K + -5
	cr = K + -4
br:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cs = 4
	ct = cq + cs
	a3 = cr + cs
	cu = *(*int32)(unsafe.Add(a, uint32(a3)))
	cv = -2139062144
	if (16843008-cu|cu)&cv == cv {
		cq = ct
		cr = a3
		goto br
	}
	cw = ct
	a4 = a3
bs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cx = 1
	cy = cw + cx
	d3 = int32(*(*uint8)(unsafe.Add(a, uint32(a4))))
	if d3 != 0 {
		cw = cy
		a4 = a4 + cx
		goto bs
	}
	ab = cy
	goto g
bl:
	ao = n + 1
	if ao&3 == 0 {
		K = ao
		goto f
	}
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	if d0 == 0 {
		ab = ao
		goto g
	}
	ap = n + 2
	if ap&3 == 0 {
		K = ap
		goto f
	}
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	if d1 == 0 {
		ab = ap
		goto g
	}
	cp = 3
	aq = n + cp
	if aq&cp == 0 {
		K = aq
		goto f
	}
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	if d2 == 0 {
		ab = aq
		goto g
	}
	a2 = n + 4
	if a2&3 != 0 {
		ab = a2
		goto g
	}
	K = a2
	goto f
aJ:
	m.StepsLeft = b - 1
	d7 = Fn5109(m, d, 0)
	a = m.M
	b = m.StepsLeft
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	cB = d7
	goto aK
aH:
	m.StepsLeft = b - 1
	ec = Fn5109(m, d, 0)
	a = m.M
	b = m.StepsLeft
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	cC = ec
	goto aI
aF:
	m.StepsLeft = b - 1
	eh = Fn5109(m, d, 0)
	a = m.M
	b = m.StepsLeft
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	cD = eh
	goto aG
aD:
	m.StepsLeft = b - 1
	em = Fn5109(m, d, 0)
	a = m.M
	b = m.StepsLeft
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	cE = em
	goto aE
aB:
	m.StepsLeft = b - 1
	er = Fn5109(m, d, 0)
	a = m.M
	b = m.StepsLeft
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	cF = er
	goto aC
}
func Fn2573(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aP, ce, c, aQ, cf, al, cg, ch, aR, ci, cj, am, ck, cl, aS, cm int32
	var cn, an, co, cp, aT, cq, cr, aU, aV, aW, W, aX, aY, cs, aZ, ct int32
	var cu, cv, r, a0, a1, g, x, B, a2, X, C, l, a3, a4, a5, a6 int32
	var cw, cx, Y, Z, cy, h, n, D, ao, s, E, cz, a7, a8, ap, aq int32
	var a9, cA, cB, cC, cD, cE, cF, F, G, i, ba, bb, bc, bd, p, e int32
	var d, o, cG, cH, cI, H, cJ, ar, be, cK, cL, cM, bf, aa, as, at int32
	var bg, cN, au, bh, cO, cP, ab, f, t, I, cQ, bi, bj, cR, J, ac int32
	var bk, bl, bm, bn, bo, cS, cT, cU, bp, bq, br, bs, cV, bt, K, L int32
	var bu, bv, av, bw, bx, cW, ad, by, aw, bz, bA, cX, cY, bB, cZ, c0 int32
	var bC, ax, bD, bE, bF, bG, N, u, c1, ay, bH, ae, az, aA, aB, aC int32
	var aD, af, aE, c2, aF, bI, bJ, bK, c3, c4, bL, bM, ag, bN, aG, bO int32
	var O, c5, y, P, c6, bP, bQ, c7, z, Q, c8, bR, bS, c9, j, k int32
	var ah, aH, aI, aJ, da, ai, bT, aj, db, aK, aL, bU, ak, A, dc, bV int32
	var bW, dd, bX, v, de, df, dg, dh, di, dj, dk, R, S, T, dl, dm int32
	var bY, dn, U, w, V, bZ, b0, do, aM, b1, b2, b3, b4, b5, b6, dp int32
	var dq, q, b7, b8, b9, ca, cb, cc, cd, dr, aN int64
	var ds, dt, aO float32
	_, _, _ = df, dh, dj
	aP = 0
	ce = m.G0
	c = ce - 160
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+148)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if aQ&-2 == 2 {
		goto z
	}
	m.StepsLeft = b - 1
	Fn3420(m, 2, 3)
	a = m.M
	b = m.StepsLeft
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	aU = 1
	aV = aP
	aW = 0
A:
	b3 = aU
	b4 = aV
	b5 = 0
	b6 = aW
B:
	m.StepsLeft = b - 1
	Fn3421(m, b3, b4, 0, b5, b6)
	a = m.M
	b = m.StepsLeft
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
c:
	m.G0 = c + 160
	m.StepsLeft = b
	return
q:
	b3 = 9
	b4 = b1
	b5 = 4
	b6 = b2
	goto B
k:
	W = *(*int32)(unsafe.Add(a, uint32(c)+148))
	if W < 0 {
		goto C
	}
	aX = *(*int32)(unsafe.Add(a, uint32(c)+152))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+12))
	if W <= aY {
		goto D
	}
C:
	m.StepsLeft = b - 1
	Fn3433(m, 3, 8561873, 0)
	a = m.M
	b = m.StepsLeft
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	goto c
z:
	al = l0 + 48
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if cg != 6 {
		goto E
	}
	ch = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = ch
F:
	am = l0 + 64
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if ck != 6 {
		goto G
	}
	cl = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = cl
H:
	if aQ == 2 {
		goto k
	}
	an = l0 + 80
	co = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if co != 4 {
		goto I
	}
	cp = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(c)+148)) = cp
	goto k
a:
	m.StepsLeft = b
	return
E:
	aR = 1
	m.StepsLeft = b - 1
	ci = Fn3453(m, al, c+156, aR)
	a = m.M
	b = m.StepsLeft
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	if ci == 0 {
		b1 = aR
		b2 = al
		goto q
	}
	goto F
G:
	aS = 2
	m.StepsLeft = b - 1
	cm = Fn3453(m, am, c+152, aS)
	a = m.M
	b = m.StepsLeft
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	if cm == 0 {
		b1 = aS
		b2 = am
		goto q
	}
	goto H
I:
	aT = 3
	m.StepsLeft = b - 1
	cq = Fn3446(m, an, c+148, aT)
	a = m.M
	b = m.StepsLeft
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	if cq != 0 {
		goto k
	}
	aU = 9
	aV = aT
	aW = an
	goto A
D:
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+156))
	ct = *(*int32)(unsafe.Add(a, uint32(aZ)+12))
	m.StepsLeft = b - 1
	cu = Fn5200(m)
	a = m.M
	b = m.StepsLeft
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = cu
	r = aY - W
	a0 = 16
	a1 = aX + W
	g = a1 + a0
	x = ct
	B = aZ + a0
	a2 = 0
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if x < 1 {
		goto c
	}
	X = 1
	C = B + X
	l = int32(*(*int8)(unsafe.Add(a, uint32(B))))
	if x != X {
		goto K
	}
	h = X
	n = C
	D = 0
h:
	ao = l & 255
	s = 0
	E = D
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 1 <= E {
		goto M
	}
	a7 = 0
N:
	a8 = ao + -64
	switch a8 {
	case 0:
		G = 0
		i = h
		goto e
	case 1, 26, 33:
		goto O
	default:
	case 3, 35, 56:
		goto P
	case 5, 36, 37:
		goto Q
	case 7, 9, 12, 14, 22, 38, 39, 41, 44:
		goto R
	case 8, 40:
		goto S
	case 10, 16, 17, 49:
		goto T
	case 19, 46, 51, 54:
		goto U
	case 24:
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	m.StepsLeft = b - 1
	Fn5355(m, 8515499, c)
	a = m.M
	b = m.StepsLeft
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	goto c
e:
	ba = 0
	if l == 104 {
		goto W
	}
	bb = 4
X:
	bc = i + -1
	bd = 200
	if s < bd {
		goto Y
	}
	p = bd
Z:
	e = G
	d = a2
	o = ba
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if o == i {
		goto r
	}
	if 4294967293 < uint32(e+-1) {
		goto s
	}
	if d <= -2147483648-e {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l
	m.StepsLeft = b - 1
	Fn6840(m, 0, 2, 8396104, c+16)
	a = m.M
	b = m.StepsLeft
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	cH = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	Fn5253(m, cH)
	a = m.M
	b = m.StepsLeft
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
f:
	G = F
	i = h
	goto e
ab:
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = l
	m.StepsLeft = b - 1
	Fn6840(m, 0, 2, 8396104, c+112)
	a = m.M
	b = m.StepsLeft
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	cE = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	Fn5253(m, cE)
	a = m.M
	b = m.StepsLeft
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
K:
	a3 = x + -1
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if 9 < uint32((a4+-48)&255) {
		goto ac
	}
	a5 = 0
	*(*int32)(unsafe.Add(a, _consts[7])) = a5
	m.StepsLeft = b - 1
	a6 = Fn7204(m, C, a5, 10)
	a = m.M
	b = m.StepsLeft
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	cx = *(*int32)(unsafe.Add(a, _consts[7]))
	if cx != 0 {
		goto ab
	}
	Y = C
	Z = a3
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 1 <= Z {
		goto ae
	}
	h = a6
	n = B + x
	D = 0
	goto h
ac:
	if a4&255 != 42 {
		h = X
		n = C
		D = a3
		goto h
	}
	h = -1
	n = B + 2
	D = x + -2
	goto h
ae:
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	if 9 < uint32((cy+-48)&255) {
		h = a6
		n = Y
		D = Z
		goto h
	}
	Y = Y + 1
	Z = Z + -1
	goto ad
af:
	s = s + 1
	E = E + -1
	goto L
M:
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(n+s))))
	if cz != 47 {
		goto af
	}
	a7 = E
	goto N
ag:
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = 88
	m.StepsLeft = b - 1
	Fn6840(m, 0, 2, 8505775, c+96)
	a = m.M
	b = m.StepsLeft
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	G = ap
	i = 1
	goto e
Q:
	F = 8
	goto f
T:
	m.StepsLeft = b - 1
	Fn5355(m, 8525901, 0)
	a = m.M
	b = m.StepsLeft
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	goto c
R:
	F = 4
	goto f
U:
	F = 2
	goto f
P:
	F = 1
	goto f
S:
	aq = 1
	if 0 < h {
		goto ah
	}
	a9 = h
ai:
	G = a9
	i = aq
	goto e
O:
	G = h
	i = 1
	goto e
V:
	ap = -1
	if h <= ap {
		goto ag
	}
	F = ap
	goto f
ah:
	a9 = int32(uint32(h+aq) >> (uint(aq) % 32))
	goto ai
W:
	bb = ba
	goto X
Y:
	p = s
	goto Z
g:
	bZ = w + U
	if -1 < bZ {
		aM = bZ
		goto t
	}
	if w != -1 {
		goto aj
	}
	aM = 0
t:
	e = w
	d = aM
	o = V + 1
	goto aa
l:
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if dl&64 != 0 {
		U = R
		w = S
		V = T
		goto g
	}
	dm = *(*int32)(unsafe.Add(a, uint32(f)))
	bY = dm + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bY
	if bY != 0 {
		U = R
		w = S
		V = T
		goto g
	}
	m.StepsLeft = b - 1
	Fn5416(m, f)
	a = m.M
	b = m.StepsLeft
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	U = R
	w = S
	V = T
	goto g
u:
	aH = *(*int32)(unsafe.Add(a, uint32(l1)))
	if f == 0 {
		goto ak
	}
	aI = int32(*(*int8)(unsafe.Add(a, uint32(f)+16)))
	if 57 < aI {
		goto i
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if 47 < aI {
		goto al
	}
	if aI != 45 {
		goto i
	}
	da = int32(*(*uint8)(unsafe.Add(a, uint32(f)+17)))
	if uint32((da+-58)&255) < 246 {
		goto i
	}
al:
	ai = f + 16
	bT = c + 116
	aj = 0
	db = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	aK = base.B2i32(db == 45)
	aL = int32(*(*int8)(unsafe.Add(a, uint32(ai+aK))))
	if uint32(aJ) < 2 {
		goto am
	}
	if aL == 48 {
		v = aj
		goto d
	}
am:
	bU = aJ - aK
	if 10 < bU {
		v = aj
		goto d
	}
	if aL < 51 {
		goto an
	}
	if bU == 10 {
		v = aj
		goto d
	}
an:
	ak = aK + 1
	A = aL + -48
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(bT))) = A
	if aJ != ak {
		goto ap
	}
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	if dc != 45 {
		goto aq
	}
	bV = 0
	if A+-1 < bV {
		v = bV
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(bT))) = 0 - A
ar:
	v = 1
d:
	if v == 0 {
		goto i
	}
	de = *(*int32)(unsafe.Add(a, uint32(c)+116))
	m.StepsLeft = b - 1
	df = Fn5242(m, aH, de, c+128)
	a = m.M
	b = m.StepsLeft
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	R = d
	S = ah
	T = o
	goto l
b:
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = j
	ah = k
	goto u
v:
	m.StepsLeft = b - 1
	Q = Fn5415(m, z&-8+24)
	a = m.M
	b = m.StepsLeft
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = z
	bR = 0
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = bR
	*(*int64)(unsafe.Add(a, uint32(Q))) = 94489280513
	bS = Q + 16
	if z == bR {
		goto as
	}
	base.MemoryCopy(m, bS, g+d, z)
as:
	c9 = 0
	*(*uint8)(unsafe.Add(a, uint32(bS+z))) = uint8(c9)
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = Q
	j = 262
	k = J
	goto b
at:
	bM = 0
	if e < bM {
		goto au
	}
	ag = e
av:
	bN = 0
	if bN < ag {
		goto aw
	}
	aG = bN
ax:
	bO = g + d
	O = bM
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aG == O {
		y = aG
		goto az
	}
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(bO+O))))
	if c5 != 0 {
		goto aA
	}
	y = O
az:
	m.StepsLeft = b - 1
	P = Fn5415(m, y&2147483640+24)
	a = m.M
	b = m.StepsLeft
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = y
	bP = 0
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = bP
	*(*int64)(unsafe.Add(a, uint32(P))) = 94489280513
	bQ = P + 16
	if y == bP {
		goto aB
	}
	base.MemoryCopy(m, bQ, bO, y)
aB:
	c7 = 0
	*(*uint8)(unsafe.Add(a, uint32(bQ+y))) = uint8(c7)
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = P
	j = 262
	k = ag
	goto b
aC:
	if e < 1073741824 {
		goto aD
	}
	if f == 0 {
		goto m
	}
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if cX&64 != 0 {
		goto m
	}
	cY = *(*int32)(unsafe.Add(a, uint32(f)))
	bB = cY + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bB
	if bB != 0 {
		goto m
	}
	m.StepsLeft = b - 1
	Fn5416(m, f)
	a = m.M
	b = m.StepsLeft
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
m:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 1073741823
	m.StepsLeft = b - 1
	Fn3433(m, 1, 8513128, c+64)
	a = m.M
	b = m.StepsLeft
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	goto c
aE:
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(g+d))))
	if l == 99 {
		goto aF
	}
	bA = bz
aG:
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = bA
	j = 4
	k = e
	goto b
aH:
	ad = int32(*(*int16)(unsafe.Add(a, uint32(g+d))))
	if ao == 110 {
		goto aI
	}
	if base.B2i32(ao != 115) == 0 {
		aw = ad
		goto w
	}
	aw = ad & 65535
w:
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = aw
	j = 4
	k = e
	goto b
aJ:
	cW = *(*int32)(unsafe.Add(a, uint32(g+d)))
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = cW
	j = 4
	k = e
	goto b
aK:
	av = *(*int32)(unsafe.Add(a, uint32(g+d)))
	bw = 16711935
	if l == 78 {
		goto aL
	}
	bx = av
aM:
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = bx
	j = 4
	k = e
	goto b
n:
	*(*float64)(unsafe.Add(a, uint32(c)+128)) = base.F64_promote_f32(aO)
	j = 5
	k = e
	goto b
aN:
	dt = *(*float32)(unsafe.Add(a, uint32(g+d)))
	aO = dt
	goto n
aO:
	bu = *(*int32)(unsafe.Add(a, uint32(g+d)))
	bv = 16711935
	aO = base.F32_reinterpret_i32(base.I32_rotr(bu&bv, int32(8)) | base.I32_rotr(bu, int32(24))&bv)
	goto n
aP:
	ds = *(*float32)(unsafe.Add(a, uint32(g+d)))
	aO = ds
	goto n
o:
	*(*int64)(unsafe.Add(a, uint32(c)+128)) = aN
	j = 5
	k = e
	goto b
aQ:
	dr = *(*int64)(unsafe.Add(a, uint32(g+d)))
	aN = dr
	goto o
aR:
	q = *(*int64)(unsafe.Add(a, uint32(g+d)))
	b7 = 56
	b8 = 65280
	b9 = 40
	ca = 16711680
	cb = 24
	cc = 4278190080
	cd = 8
	aN = q<<(uint(b7)%64) | q&b8<<(uint(b9)%64) | (q&ca<<(uint(cb)%64) | q&cc<<(uint(cd)%64)) | (int64(uint64(q)>>(uint(cd)%64))&cc | int64(uint64(q)>>(uint(cb)%64))&ca | (int64(uint64(q)>>(uint(b9)%64))&b8 | int64(uint64(q)>>(uint(b7)%64))))
	goto o
aS:
	dq = *(*int64)(unsafe.Add(a, uint32(g+d)))
	aN = dq
	goto o
j:
	if f == 0 {
		U = K
		w = e
		V = L
		goto g
	}
	R = K
	S = e
	T = L
	goto l
x:
	K = bt
	L = bc
	goto j
y:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = bs
	m.StepsLeft = b - 1
	Fn6840(m, 0, 2, 8472160, c+80)
	a = m.M
	b = m.StepsLeft
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	bt = br
	goto x
aT:
	if e <= d {
		K = d
		L = o
		goto j
	}
	bq = 0 - e
	if i <= -1 {
		bt = bq
		goto x
	}
	br = bq
	bs = 88
	goto y
aU:
	if i <= r {
		K = i
		L = bc
		goto j
	}
	br = d
	bs = 64
	goto y
r:
	bp = base.B2i32(0 < E)
	x = a7 - bp
	B = n + bp + s
	a2 = d
	goto J
s:
	if r < d+e {
		goto aV
	}
	if s != 0 {
		goto aW
	}
	ab = o + 1
	f = 0
p:
	switch a8 {
	case 0:
		goto aU
	case 1:
		goto aX
	default:
		ah = e
		goto u
	case 3, 35:
		goto aE
	case 5:
		goto aR
	case 7:
		goto aO
	case 8, 40:
		goto aC
	case 9, 41:
		goto aJ
	case 12, 14, 22, 44:
		goto aK
	case 19, 46, 51, 54:
		goto aH
	case 24:
		goto aT
	case 26:
		goto at
	case 33:
		goto aY
	case 36:
		goto aS
	case 37:
		goto aQ
	case 38:
		goto aP
	case 39:
		goto aN
	case 56:
		K = d
		L = o
		goto j
	}
aV:
	if i < 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l
	bn = r - d
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = bn
	if bn == 1 {
		goto aZ
	}
	bo = 8482718
a0:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = bo
	m.StepsLeft = b - 1
	Fn6840(m, 0, 2, 8508559, c+32)
	a = m.M
	b = m.StepsLeft
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	cT = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	Fn5253(m, cT)
	a = m.M
	b = m.StepsLeft
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
aW:
	if i != 1 {
		goto a1
	}
	if uint32(p) < 2 {
		goto a2
	}
	m.StepsLeft = b - 1
	H = Fn5415(m, p&-8+24)
	a = m.M
	b = m.StepsLeft
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = p
	ar = 0
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = ar
	*(*int64)(unsafe.Add(a, uint32(H))) = 94489280513
	be = H + 16
	if p == ar {
		goto a3
	}
	base.MemoryCopy(m, be, n, p)
a3:
	cK = 0
	*(*uint8)(unsafe.Add(a, uint32(be+p))) = uint8(cK)
	ab = ar
	f = H
	goto p
a1:
	bf = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+127)) = uint8(bf)
	aa = o + 1
	as = bf
a4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	at = 10
	bg = base.I32_div_u_s(aa, at)
	cN = aa - bg*at | 48
	*(*uint8)(unsafe.Add(a, uint32(c+116+as+at))) = uint8(cN)
	au = as + -1
	if 9 < uint32(aa) {
		aa = bg
		as = au
		goto a4
	}
	bh = 0
	m.StepsLeft = b - 1
	cO = Fn5300(m, n, p, c+116+au+11, bh-au)
	a = m.M
	b = m.StepsLeft
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	ab = bh
	f = cO
	goto p
a2:
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	cM = *(*int32)(unsafe.Add(a, uint32(cL<<2)+uint32(_consts[9])))
	ab = 0
	f = cM
	goto p
aX:
	if e < 0 {
		goto a5
	}
	J = e
a6:
	ac = J + 15
a7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bk = ac + -15
	if 1 <= bk {
		goto a8
	}
	z = J >> 31 & J
	goto v
aY:
	if e < 0 {
		goto a9
	}
	t = e
ba:
	m.StepsLeft = b - 1
	I = Fn5415(m, t&-8+24)
	a = m.M
	b = m.StepsLeft
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = t
	bi = 0
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = bi
	*(*int64)(unsafe.Add(a, uint32(I))) = 94489280513
	bj = I + 16
	if t == bi {
		goto bb
	}
	base.MemoryCopy(m, bj, g+d, t)
bb:
	cR = 0
	*(*uint8)(unsafe.Add(a, uint32(bj+t))) = uint8(cR)
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = I
	j = 262
	k = t
	goto b
a9:
	t = r - d
	goto ba
a5:
	J = r - d
	goto a6
a8:
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(a1+d+ac))))
	bm = bl + -9
	if 23 < uint32(bm) {
		goto bc
	}
	if int32(1)<<(uint(bm)%32)&8388627 != 0 {
		goto bd
	}
bc:
	if bl != 0 {
		z = bk
		goto v
	}
bd:
	ac = ac + -1
	goto a7
aZ:
	bo = 8425989
	goto a0
aL:
	bx = base.I32_rotr(av&bw, int32(8)) | base.I32_rotr(av, int32(24))&bw
	goto aM
aI:
	by = 8
	aw = (ad<<(uint(by)%32) | int32(uint32(ad&65280)>>(uint(by)%32))) & 65535
	goto w
aF:
	bA = base.I32_extend8_s(bz)
	goto aG
aD:
	bC = 0
	if e < bC {
		goto be
	}
	ax = e
bf:
	bD = 0
	if bD < h {
		goto bg
	}
	bE = bD
bh:
	bF = 0
	if bF < ax {
		goto bi
	}
	bG = bF
bj:
	N = ax<<1 - bG
	m.StepsLeft = b - 1
	u = Fn5415(m, N&-8+24)
	a = m.M
	b = m.StepsLeft
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = N
	ay = 0
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = ay
	*(*int64)(unsafe.Add(a, uint32(u))) = 94489280513
	if ay < N {
		goto bk
	}
	bH = ay
bl:
	az = 0
	aB = bb
	aD = bC
	aE = 1
	ae = az
	aA = aB
	aC = aD
	af = aE
bm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bH == ae {
		goto bn
	}
	c2 = int32(*(*int8)(unsafe.Add(a, uint32(g+d+aC))))
	aF = c2 >> (uint(aA) % 32) & 15
	if uint32(aF) < 10 {
		goto bo
	}
	bI = aF + 87
bp:
	*(*uint8)(unsafe.Add(a, uint32(u+ae+16))) = uint8(bI)
	bJ = 1
	if af != 0 {
		goto bq
	}
	bK = bJ
br:
	az = ae + bJ
	aB = aA ^ 4
	aD = aC + base.B2i32(af == 0)
	aE = bK
	ae = az
	aA = aB
	aC = aD
	af = aE
	goto bm
be:
	ax = r - d
	goto bf
bg:
	bE = h & 1
	goto bh
bi:
	bG = bE
	goto bj
bk:
	bH = N
	goto bl
bn:
	c3 = 0
	*(*uint8)(unsafe.Add(a, uint32(u+16+N))) = uint8(c3)
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = u
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(u)+4)))
	if c4&64 != 0 {
		goto bs
	}
	bL = 262
bt:
	j = bL
	k = e
	goto b
bo:
	bI = aF | 48
	goto bp
bq:
	bK = af + -1
	goto br
bs:
	bL = 6
	goto bt
au:
	ag = r - d
	goto av
aw:
	aG = ag
	goto ax
aA:
	O = O + 1
	goto ay
ak:
	m.StepsLeft = b - 1
	dj = Fn5242(m, aH, ab, c+128)
	a = m.M
	b = m.StepsLeft
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	U = d
	w = ah
	V = o
	goto g
i:
	m.StepsLeft = b - 1
	dh = Fn5226(m, aH, f, c+128)
	a = m.M
	b = m.StepsLeft
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	R = d
	S = ah
	T = o
	goto l
ap:
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(ai+ak))))
	bX = (dd + -48) & 255
	if 9 < uint32(bX) {
		v = aj
		goto d
	}
	ak = ak + 1
	A = A*10 + bX
	goto ao
aq:
	bW = 0
	if A < bW {
		v = bW
		goto d
	}
	goto ar
aj:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = l
	b0 = 0
	m.StepsLeft = b - 1
	Fn6840(m, b0, 2, 8472160, c+48)
	a = m.M
	b = m.StepsLeft
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	aM = b0
	goto t
}
func Fn2692(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f1, f2, z, cI, f3, cJ, f4, c, f5, aA, A, aB, cK, aC, f6, aD int32
	var f7, cL, f8, cM, cN, cO, cP, f9, ga, aE, gb, B, aF, cQ, aG, gc int32
	var aH, gd, cR, ge, cS, cT, cU, cV, gf, Y, cW, cX, cY, aI, aJ, aK int32
	var gg, gh, cZ, c0, c1, aL, c2, gi, c3, c4, c5, c6, aM, aN, aO, gj int32
	var gk, c7, c8, c9, aP, aQ, C, aR, da, aS, gl, aT, gm, db, gn, dc int32
	var dd, de, df, gp, dg, aU, d, gq, dh, gr, gs, aV, aW, gt, di, aX int32
	var dj, Z, aa, gu, dk, gv, gw, dl, aY, dm, aZ, dn, gx, do, gy, dp int32
	var gz, a0, D, a1, dq, a2, gA, a3, gB, dr, gC, ds, dt, du, dv, gD int32
	var gE, dw, gF, gG, gH, gI, a4, E, a5, dx, a6, gJ, a7, gK, dy, gL int32
	var dz, dA, dB, dC, gM, a8, gN, a9, gO, ba, gP, gQ, bb, dD, gR, gS int32
	var bc, gT, bd, gU, be, gV, gW, bf, dE, gX, gY, bg, F, bh, dF, bi int32
	var gZ, bj, g0, dG, g1, dH, dI, dJ, dK, g2, l, e, g3, ab, g4, ac int32
	var g5, ad, g6, bk, n, dL, dM, dN, dO, bl, dP, dQ, dR, bm, dS, dT int32
	var g7, G, H, bn, dU, bo, g8, bp, g9, dV, ha, dW, dX, dY, hb, bq int32
	var dZ, br, hc, bs, hd, d0, he, d1, d2, d3, d4, hf, hg, hh, d5, hi int32
	var hj, bt, d6, bu, hk, bv, hl, d7, hm, d8, d9, ea, hn, eb, ho, o int32
	var f, hp, ae, hq, af, hr, ag, hs, bw, p, ec, ed, ee, ef, bx, eg int32
	var eh, ei, by, ej, ek, ht, I, J, bz, el, bA, hu, bB, hv, em, hw int32
	var en, eo, ep, hx, q, g, hy, ah, hz, ai, hA, aj, hB, bC, r, eq int32
	var er, es, et, bD, eu, ev, ew, bE, ex, ey, hC, K, L, bF, ez, bG int32
	var hD, bH, hE, eA, hF, eB, eC, eD, hG, bI, hH, bJ, hI, bK, hJ, hK int32
	var bL, eE, hL, hM, bM, hN, bN, hO, bO, hP, hQ, bP, eF, hR, hS, s int32
	var h, hT, ak, hU, al, hV, am, hW, bQ, t, eG, eH, eI, eJ, bR, eK int32
	var eL, eM, bS, eN, eO, hX, N, O, bT, eP, bU, hY, bV, hZ, eQ, h0 int32
	var eR, eS, eT, h1, h2, bW, h3, bX, h4, bY, h5, h6, bZ, eU, h7, h8 int32
	var h9, eV, an, b0, eW, eX, ia, ao, b1, b2, eY, b3, ib, b4, ic, eZ int32
	var id, e0, e1, e2, ie, u, i, ig, ap, ih, aq, ii, ar, ij, b5, v int32
	var e3, e4, e5, e6, b6, e7, e8, e9, b7, fa, fb, ik, P, Q, b8, fc int32
	var b9, il, ca, im, fd, in, fe, ff, fg, io, cb, ip, cc, iq, cd, ir int32
	var is, ce, fh, it, iu, w, j, iv, as, iw, at, ix, au, iy, cf, x int32
	var fi, fj, fk, fl, cg, fm, fn, fo, ch, fp, fq, iz, R, S, ci, fr int32
	var cj, iA, ck, iB, fs, iC, ft, fu, fv, iD, av, cl, fw, cm, iE, cn int32
	var iF, fx, iG, fy, fz, fA, fB, iH, co, T, cp, fC, cq, iI, cr, iJ int32
	var fD, iK, fE, cs, fF, fG, ct, U, cu, fH, cv, iL, cw, iM, fI, iN int32
	var fJ, cx, fK, fL, aw, iO, iP, cy, iQ, cz, iR, cA, iS, iT, cB, fM int32
	var iU, iV, V, k, iW, ax, iX, ay, iY, az, iZ, cC, y, fN, fO, fP int32
	var fQ, cD, fR, fS, fT, cE, fU, fV, i0, W, X, cF, fW, cG, i1, cH int32
	var i2, fX, i3, fY, fZ, f0, i4, i5 int32
	_, _ = gr, hf
	f1 = 0
	f2 = m.G0
	z = f2 - 32
	m.G0 = z
	cI = *(*int32)(unsafe.Add(a, uint32(l0)))
	f3 = *(*int32)(unsafe.Add(a, uint32(cI)+12))
	*(*uint8)(unsafe.Add(a, uint32(cI+f3)+16)) = uint8(f1)
	cJ = *(*int32)(unsafe.Add(a, uint32(l0)))
	f4 = *(*int32)(unsafe.Add(a, uint32(cJ)+12))
	m.StepsLeft = b - 1
	c = Fn271(m, cJ+16, f4)
	a = m.M
	b = m.StepsLeft
	f5 = m.ExcPending
	if f5 != 0 {
		goto a
	}
	if c != 0 {
		goto F
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aA == 0 {
		goto s
	}
	A = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	if A == 0 {
		goto s
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aB == 0 {
		aD = A
		goto G
	}
	cK = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	aC = cK + A
	f6 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(aC) < uint32(f6) {
		cM = aC
		cN = cK
		cO = aB
		goto H
	}
	aD = aC
G:
	m.StepsLeft = b - 1
	Fn5447(m, l1, aD)
	a = m.M
	b = m.StepsLeft
	f7 = m.ExcPending
	if f7 != 0 {
		goto a
	}
	cL = *(*int32)(unsafe.Add(a, uint32(l1)))
	f8 = *(*int32)(unsafe.Add(a, uint32(cL)+12))
	cM = aD
	cN = f8
	cO = cL
H:
	if A == 0 {
		goto I
	}
	cP = 16
	base.MemoryCopy(m, cO+cN+cP, aA+cP, A)
I:
	f9 = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(f9)+12)) = cM
s:
	m.G0 = z + 32
	m.StepsLeft = b
	return
F:
	ga = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if ga == 0 {
		goto x
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l0)))
	gb = int32(*(*uint8)(unsafe.Add(a, uint32(aE)+16)))
	if gb != 35 {
		goto x
	}
	B = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	if B == 0 {
		goto b
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aF == 0 {
		aH = B
		goto J
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	aG = cQ + B
	gc = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(aG) < uint32(gc) {
		cS = cQ
		cT = aG
		cU = aF
		goto K
	}
	aH = aG
J:
	m.StepsLeft = b - 1
	Fn5447(m, l1, aH)
	a = m.M
	b = m.StepsLeft
	gd = m.ExcPending
	if gd != 0 {
		goto a
	}
	cR = *(*int32)(unsafe.Add(a, uint32(l1)))
	ge = *(*int32)(unsafe.Add(a, uint32(cR)+12))
	cS = ge
	cT = aH
	cU = cR
K:
	if B == 0 {
		goto L
	}
	cV = 16
	base.MemoryCopy(m, cU+cS+cV, aE+cV, B)
L:
	gf = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(gf)+12)) = cT
b:
	m.StepsLeft = b - 1
	Fn270(m, c)
	a = m.M
	b = m.StepsLeft
	i5 = m.ExcPending
	if i5 == 0 {
		goto s
	}
a:
	m.StepsLeft = b
	return
x:
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	if Y == 0 {
		goto t
	}
	cW = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	if cW != 4 {
		c3 = Y
		c4 = cW
		goto M
	}
	cX = Y + 16
	cY = 8446967
	if cX != cY {
		goto N
	}
	aL = 0
y:
	if aL == 0 {
		goto t
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(c)))
	gi = *(*int32)(unsafe.Add(a, uint32(c2)+12))
	c3 = c2
	c4 = gi
M:
	if c4 != 5 {
		goto O
	}
	c5 = c3 + 16
	c6 = 8418514
	if c5 != c6 {
		goto P
	}
	aP = 0
z:
	if aP == 0 {
		goto t
	}
O:
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aQ == 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(aQ)+12))
	if C == 0 {
		goto b
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aR == 0 {
		aT = C
		goto Q
	}
	da = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	aS = da + C
	gl = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(aS) < uint32(gl) {
		dc = da
		dd = aS
		de = aR
		goto R
	}
	aT = aS
Q:
	m.StepsLeft = b - 1
	Fn5447(m, l1, aT)
	a = m.M
	b = m.StepsLeft
	gm = m.ExcPending
	if gm != 0 {
		goto a
	}
	db = *(*int32)(unsafe.Add(a, uint32(l1)))
	gn = *(*int32)(unsafe.Add(a, uint32(db)+12))
	dc = gn
	dd = aT
	de = db
R:
	if C == 0 {
		goto S
	}
	df = 16
	base.MemoryCopy(m, de+dc+df, aQ+df, C)
S:
	gp = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(gp)+12)) = dd
	goto b
t:
	dg = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if dg == 0 {
		goto q
	}
	if l4 != 0 {
		goto T
	}
	aU = 1004
U:
	m.StepsLeft = b - 1
	d = Fn5184(m, dg, 0)
	a = m.M
	b = m.StepsLeft
	gq = m.ExcPending
	if gq != 0 {
		goto a
	}
	dh = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if dh != 0 {
		aV = dh
		goto V
	}
	m.StepsLeft = b - 1
	gr = Fn5285(m, d)
	a = m.M
	b = m.StepsLeft
	gs = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aV = gs
V:
	aW = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[10])))
	gt = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[11])))
	di = *(*int32)(unsafe.Add(a, uint32(aW+(gt|aV)<<2)))
	if di == -1 {
		goto A
	}
	aX = aW + di
	dj = *(*int32)(unsafe.Add(a, uint32(aX)+20))
	if dj == d {
		aZ = aX
		goto B
	}
	Z = aX
	aa = dj
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gu = *(*int32)(unsafe.Add(a, uint32(Z)+16))
	if gu != aV {
		goto u
	}
	if aa == 0 {
		goto u
	}
	dk = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	gv = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if dk != gv {
		goto u
	}
	m.StepsLeft = b - 1
	gw = Fn7207(m, aa+16, d+16, dk)
	a = m.M
	b = m.StepsLeft
	if gw == 0 {
		aZ = Z
		goto B
	}
u:
	dl = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	if dl == -1 {
		goto A
	}
	aY = aW + dl
	dm = *(*int32)(unsafe.Add(a, uint32(aY)+20))
	if dm != d {
		Z = aY
		aa = dm
		goto W
	}
	aZ = aY
B:
	dn = aZ
X:
	gx = *(*int32)(unsafe.Add(a, uint32(d)+4))
	do = gx & 64
	if dn != 0 {
		goto Y
	}
	if do != 0 {
		goto C
	}
	gy = *(*int32)(unsafe.Add(a, uint32(d)))
	dp = gy + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dp
	if dp != 0 {
		goto C
	}
	m.StepsLeft = b - 1
	Fn5416(m, d)
	a = m.M
	b = m.StepsLeft
	gz = m.ExcPending
	if gz != 0 {
		goto a
	}
C:
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if a0 == 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(a0)+12))
	if D == 0 {
		goto b
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if a1 == 0 {
		a3 = D
		goto Z
	}
	dq = *(*int32)(unsafe.Add(a, uint32(a1)+12))
	a2 = dq + D
	gA = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(a2) < uint32(gA) {
		ds = dq
		dt = a2
		du = a1
		goto aa
	}
	a3 = a2
Z:
	m.StepsLeft = b - 1
	Fn5447(m, l1, a3)
	a = m.M
	b = m.StepsLeft
	gB = m.ExcPending
	if gB != 0 {
		goto a
	}
	dr = *(*int32)(unsafe.Add(a, uint32(l1)))
	gC = *(*int32)(unsafe.Add(a, uint32(dr)+12))
	ds = gC
	dt = a3
	du = dr
aa:
	if D == 0 {
		goto ab
	}
	dv = 16
	base.MemoryCopy(m, du+ds+dv, a0+dv, D)
ab:
	gD = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(gD)+12)) = dt
	goto b
N:
	aI = cX
	aJ = cY
	aK = 4
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aK == 0 {
		goto ad
	}
	gg = int32(*(*uint8)(unsafe.Add(a, uint32(aJ))))
	gh = int32(*(*uint8)(unsafe.Add(a, uint32(aI))))
	cZ = 1
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(gh)+uint32(_consts[12]))))
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(gg)+uint32(_consts[12]))))
	if c0 == c1 {
		aI = aI + cZ
		aJ = aJ + cZ
		aK = aK + -1
		goto ac
	}
	aL = c0 - c1
	goto y
ad:
	aL = 0
	goto y
P:
	aM = c5
	aN = c6
	aO = 5
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aO == 0 {
		goto af
	}
	gj = int32(*(*uint8)(unsafe.Add(a, uint32(aN))))
	gk = int32(*(*uint8)(unsafe.Add(a, uint32(aM))))
	c7 = 1
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(gk)+uint32(_consts[12]))))
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(gj)+uint32(_consts[12]))))
	if c8 == c9 {
		aM = aM + c7
		aN = aN + c7
		aO = aO + -1
		goto ae
	}
	aP = c8 - c9
	goto z
af:
	aP = 0
	goto z
q:
	gG = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if gG != 0 {
		goto v
	}
	gH = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if gH != 0 {
		goto v
	}
	gI = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if gI != 0 {
		goto v
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if a4 == 0 {
		goto D
	}
	E = *(*int32)(unsafe.Add(a, uint32(a4)+12))
	if E == 0 {
		goto D
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if a5 == 0 {
		a7 = E
		goto ag
	}
	dx = *(*int32)(unsafe.Add(a, uint32(a5)+12))
	a6 = dx + E
	gJ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(a6) < uint32(gJ) {
		dz = dx
		dA = a6
		dB = a5
		goto ah
	}
	a7 = a6
ag:
	m.StepsLeft = b - 1
	Fn5447(m, l1, a7)
	a = m.M
	b = m.StepsLeft
	gK = m.ExcPending
	if gK != 0 {
		goto a
	}
	dy = *(*int32)(unsafe.Add(a, uint32(l1)))
	gL = *(*int32)(unsafe.Add(a, uint32(dy)+12))
	dz = gL
	dA = a7
	dB = dy
ah:
	if E == 0 {
		goto ai
	}
	dC = 16
	base.MemoryCopy(m, dB+dz+dC, a4+dC, E)
ai:
	gM = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(gM)+12)) = dA
D:
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if a8 != 0 {
		goto aj
	}
	ba = 1
ak:
	m.StepsLeft = b - 1
	Fn5447(m, l1, ba)
	a = m.M
	b = m.StepsLeft
	gP = m.ExcPending
	if gP != 0 {
		goto a
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(l1)))
	bb = ba
	dD = gQ
al:
	gR = 47
	*(*uint8)(unsafe.Add(a, uint32(dD+bb+15))) = uint8(gR)
	gS = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(gS)+12)) = bb
	bc = *(*int32)(unsafe.Add(a, uint32(l1)))
	if bc != 0 {
		goto am
	}
	be = 1
an:
	m.StepsLeft = b - 1
	Fn5447(m, l1, be)
	a = m.M
	b = m.StepsLeft
	gV = m.ExcPending
	if gV != 0 {
		goto a
	}
	gW = *(*int32)(unsafe.Add(a, uint32(l1)))
	bf = be
	dE = gW
ao:
	gX = 63
	*(*uint8)(unsafe.Add(a, uint32(dE+bf+15))) = uint8(gX)
	gY = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(gY)+12)) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(l2)))
	if bg == 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(bg)+12))
	if F == 0 {
		goto b
	}
	bh = *(*int32)(unsafe.Add(a, uint32(l1)))
	if bh == 0 {
		bj = F
		goto ap
	}
	dF = *(*int32)(unsafe.Add(a, uint32(bh)+12))
	bi = dF + F
	gZ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(bi) < uint32(gZ) {
		dH = dF
		dI = bi
		dJ = bh
		goto aq
	}
	bj = bi
ap:
	m.StepsLeft = b - 1
	Fn5447(m, l1, bj)
	a = m.M
	b = m.StepsLeft
	g0 = m.ExcPending
	if g0 != 0 {
		goto a
	}
	dG = *(*int32)(unsafe.Add(a, uint32(l1)))
	g1 = *(*int32)(unsafe.Add(a, uint32(dG)+12))
	dH = g1
	dI = bj
	dJ = dG
aq:
	if F == 0 {
		goto ar
	}
	dK = 16
	base.MemoryCopy(m, dJ+dH+dK, bg+dK, F)
ar:
	g2 = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(g2)+12)) = dI
	goto b
T:
	aU = 868
	goto U
A:
	dn = 0
	goto X
Y:
	if do != 0 {
		goto q
	}
	gE = *(*int32)(unsafe.Add(a, uint32(d)))
	dw = gE + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dw
	if dw != 0 {
		goto q
	}
	m.StepsLeft = b - 1
	Fn5416(m, d)
	a = m.M
	b = m.StepsLeft
	gF = m.ExcPending
	if gF != 0 {
		goto a
	}
	goto q
v:
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	if l == 0 {
		goto as
	}
	e = l + 16
	if e&3 == 0 {
		n = e
		goto c
	}
	g3 = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if g3 != 0 {
		goto at
	}
	H = e - e
au:
	bn = *(*int32)(unsafe.Add(a, uint32(l1)))
	if bn == 0 {
		bp = H
		goto av
	}
	dU = *(*int32)(unsafe.Add(a, uint32(bn)+12))
	bo = dU + H
	g8 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(bo) < uint32(g8) {
		dW = bn
		dX = bo
		dY = dU
		goto aw
	}
	bp = bo
av:
	m.StepsLeft = b - 1
	Fn5447(m, l1, bp)
	a = m.M
	b = m.StepsLeft
	g9 = m.ExcPending
	if g9 != 0 {
		goto a
	}
	dV = *(*int32)(unsafe.Add(a, uint32(l1)))
	ha = *(*int32)(unsafe.Add(a, uint32(dV)+12))
	dW = dV
	dX = bp
	dY = ha
aw:
	if H == 0 {
		goto ax
	}
	base.MemoryCopy(m, dW+dY+16, e, H)
ax:
	hb = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(hb)+12)) = dX
	bq = *(*int32)(unsafe.Add(a, uint32(l1)))
	if bq != 0 {
		goto ay
	}
	bs = 3
az:
	m.StepsLeft = b - 1
	Fn5447(m, l1, bs)
	a = m.M
	b = m.StepsLeft
	hd = m.ExcPending
	if hd != 0 {
		goto a
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(l1)))
	he = *(*int32)(unsafe.Add(a, uint32(d0)+12))
	d1 = d0
	d2 = he
	d3 = bs
aA:
	d4 = d1 + d2
	hf = 0
	hg = int32(*(*uint8)(unsafe.Add(a, _consts[13])))
	*(*uint8)(unsafe.Add(a, uint32(d4)+18)) = uint8(hg)
	hh = int32(*(*uint16)(unsafe.Add(a, _consts[14])))
	*(*uint16)(unsafe.Add(a, uint32(d4)+16)) = uint16(hh)
	eb = d3
aB:
	ho = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(ho)+12)) = eb
E:
	o = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if o == 0 {
		goto aC
	}
	f = o + 16
	if f&3 == 0 {
		p = f
		goto d
	}
	hp = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if hp != 0 {
		goto aD
	}
	J = f - f
aE:
	bz = *(*int32)(unsafe.Add(a, uint32(l1)))
	if bz == 0 {
		bB = J
		goto aF
	}
	el = *(*int32)(unsafe.Add(a, uint32(bz)+12))
	bA = el + J
	hu = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(bA) < uint32(hu) {
		en = bz
		eo = bA
		ep = el
		goto aG
	}
	bB = bA
aF:
	m.StepsLeft = b - 1
	Fn5447(m, l1, bB)
	a = m.M
	b = m.StepsLeft
	hv = m.ExcPending
	if hv != 0 {
		goto a
	}
	em = *(*int32)(unsafe.Add(a, uint32(l1)))
	hw = *(*int32)(unsafe.Add(a, uint32(em)+12))
	en = em
	eo = bB
	ep = hw
aG:
	if J == 0 {
		goto aH
	}
	base.MemoryCopy(m, en+ep+16, f, J)
aH:
	hx = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(hx)+12)) = eo
	q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if q == 0 {
		goto aI
	}
	g = q + 16
	if g&3 == 0 {
		r = g
		goto e
	}
	hy = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if hy != 0 {
		goto aJ
	}
	L = g - g
aK:
	bF = *(*int32)(unsafe.Add(a, uint32(l1)))
	if bF == 0 {
		bH = L
		goto aL
	}
	ez = *(*int32)(unsafe.Add(a, uint32(bF)+12))
	bG = ez + L
	hD = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(bG) < uint32(hD) {
		eB = bF
		eC = bG
		eD = ez
		goto aM
	}
	bH = bG
aL:
	m.StepsLeft = b - 1
	Fn5447(m, l1, bH)
	a = m.M
	b = m.StepsLeft
	hE = m.ExcPending
	if hE != 0 {
		goto a
	}
	eA = *(*int32)(unsafe.Add(a, uint32(l1)))
	hF = *(*int32)(unsafe.Add(a, uint32(eA)+12))
	eB = eA
	eC = bH
	eD = hF
aM:
	if L == 0 {
		goto aN
	}
	base.MemoryCopy(m, eB+eD+16, g, L)
aN:
	hG = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(hG)+12)) = eC
	bI = *(*int32)(unsafe.Add(a, uint32(l1)))
	if bI != 0 {
		goto aO
	}
	bK = 1
aP:
	m.StepsLeft = b - 1
	Fn5447(m, l1, bK)
	a = m.M
	b = m.StepsLeft
	hJ = m.ExcPending
	if hJ != 0 {
		goto a
	}
	hK = *(*int32)(unsafe.Add(a, uint32(l1)))
	bL = bK
	eE = hK
aQ:
	hL = 58
	*(*uint8)(unsafe.Add(a, uint32(eE+bL+15))) = uint8(hL)
	hM = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(hM)+12)) = bL
aI:
	bM = *(*int32)(unsafe.Add(a, uint32(l1)))
	if bM != 0 {
		goto aR
	}
	bO = 1
aS:
	m.StepsLeft = b - 1
	Fn5447(m, l1, bO)
	a = m.M
	b = m.StepsLeft
	hP = m.ExcPending
	if hP != 0 {
		goto a
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(l1)))
	bP = bO
	eF = hQ
aT:
	hR = 64
	*(*uint8)(unsafe.Add(a, uint32(eF+bP+15))) = uint8(hR)
	hS = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(hS)+12)) = bP
aC:
	s = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if s == 0 {
		goto aU
	}
	h = s + 16
	if h&3 == 0 {
		t = h
		goto f
	}
	hT = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if hT != 0 {
		goto aV
	}
	O = h - h
aW:
	bT = *(*int32)(unsafe.Add(a, uint32(l1)))
	if bT == 0 {
		bV = O
		goto aX
	}
	eP = *(*int32)(unsafe.Add(a, uint32(bT)+12))
	bU = eP + O
	hY = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(bU) < uint32(hY) {
		eR = bT
		eS = bU
		eT = eP
		goto aY
	}
	bV = bU
aX:
	m.StepsLeft = b - 1
	Fn5447(m, l1, bV)
	a = m.M
	b = m.StepsLeft
	hZ = m.ExcPending
	if hZ != 0 {
		goto a
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(l1)))
	h0 = *(*int32)(unsafe.Add(a, uint32(eQ)+12))
	eR = eQ
	eS = bV
	eT = h0
aY:
	if O == 0 {
		goto aZ
	}
	base.MemoryCopy(m, eR+eT+16, h, O)
aZ:
	h1 = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(h1)+12)) = eS
aU:
	h2 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+16)))
	if h2 == 0 {
		goto a0
	}
	bW = *(*int32)(unsafe.Add(a, uint32(l1)))
	if bW != 0 {
		goto a1
	}
	bY = 1
a2:
	m.StepsLeft = b - 1
	Fn5447(m, l1, bY)
	a = m.M
	b = m.StepsLeft
	h5 = m.ExcPending
	if h5 != 0 {
		goto a
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bZ = bY
	eU = h6
a3:
	h7 = 58
	*(*uint8)(unsafe.Add(a, uint32(eU+bZ+15))) = uint8(h7)
	h8 = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(h8)+12)) = bZ
	h9 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+16)))
	eV = 0
	*(*uint8)(unsafe.Add(a, uint32(z)+31)) = uint8(eV)
	an = h9
	b0 = eV
a4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eW = 10
	eX = base.I32_div_u_s(an, eW)
	ia = an - eX*eW | 48
	*(*uint8)(unsafe.Add(a, uint32(z+b0+30))) = uint8(ia)
	ao = b0 + -1
	if 9 < uint32(an) {
		an = eX
		b0 = ao
		goto a4
	}
	b1 = 0 - ao
	b2 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if b2 != 0 {
		goto a5
	}
	b4 = b1
a6:
	m.StepsLeft = b - 1
	Fn5447(m, l1, b4)
	a = m.M
	b = m.StepsLeft
	ic = m.ExcPending
	if ic != 0 {
		goto a
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(l1)))
	id = *(*int32)(unsafe.Add(a, uint32(eZ)+12))
	e0 = eZ
	e1 = b4
	e2 = id
a7:
	if b1 == 0 {
		goto a8
	}
	base.MemoryCopy(m, e0+e2+16, z+ao+31, b1)
a8:
	ie = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(ie)+12)) = e1
a0:
	u = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if u == 0 {
		goto a9
	}
	i = u + 16
	if i&3 == 0 {
		v = i
		goto g
	}
	ig = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if ig != 0 {
		goto ba
	}
	Q = i - i
bb:
	b8 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if b8 == 0 {
		ca = Q
		goto bc
	}
	fc = *(*int32)(unsafe.Add(a, uint32(b8)+12))
	b9 = fc + Q
	il = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(b9) < uint32(il) {
		fe = b8
		ff = b9
		fg = fc
		goto bd
	}
	ca = b9
bc:
	m.StepsLeft = b - 1
	Fn5447(m, l1, ca)
	a = m.M
	b = m.StepsLeft
	im = m.ExcPending
	if im != 0 {
		goto a
	}
	fd = *(*int32)(unsafe.Add(a, uint32(l1)))
	in = *(*int32)(unsafe.Add(a, uint32(fd)+12))
	fe = fd
	ff = ca
	fg = in
bd:
	if Q == 0 {
		goto be
	}
	base.MemoryCopy(m, fe+fg+16, i, Q)
be:
	io = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(io)+12)) = ff
a9:
	cb = *(*int32)(unsafe.Add(a, uint32(l1)))
	if cb != 0 {
		goto bf
	}
	cd = 1
bg:
	m.StepsLeft = b - 1
	Fn5447(m, l1, cd)
	a = m.M
	b = m.StepsLeft
	ir = m.ExcPending
	if ir != 0 {
		goto a
	}
	is = *(*int32)(unsafe.Add(a, uint32(l1)))
	ce = cd
	fh = is
bh:
	it = 63
	*(*uint8)(unsafe.Add(a, uint32(fh+ce+15))) = uint8(it)
	iu = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(iu)+12)) = ce
	w = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if w == 0 {
		goto bi
	}
	j = w + 16
	if j&3 == 0 {
		x = j
		goto h
	}
	iv = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if iv != 0 {
		goto bj
	}
	S = j - j
bk:
	ci = *(*int32)(unsafe.Add(a, uint32(l1)))
	if ci == 0 {
		ck = S
		goto bl
	}
	fr = *(*int32)(unsafe.Add(a, uint32(ci)+12))
	cj = fr + S
	iA = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(cj) < uint32(iA) {
		ft = ci
		fu = cj
		fv = fr
		goto bm
	}
	ck = cj
bl:
	m.StepsLeft = b - 1
	Fn5447(m, l1, ck)
	a = m.M
	b = m.StepsLeft
	iB = m.ExcPending
	if iB != 0 {
		goto a
	}
	fs = *(*int32)(unsafe.Add(a, uint32(l1)))
	iC = *(*int32)(unsafe.Add(a, uint32(fs)+12))
	ft = fs
	fu = ck
	fv = iC
bm:
	if S == 0 {
		goto bn
	}
	base.MemoryCopy(m, ft+fv+16, j, S)
bn:
	iD = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(iD)+12)) = fu
	av = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	cl = *(*int32)(unsafe.Add(a, uint32(l1)))
	if cl == 0 {
		cn = av
		goto bo
	}
	fw = *(*int32)(unsafe.Add(a, uint32(cl)+12))
	cm = fw + av
	iE = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(cm) < uint32(iE) {
		fy = cl
		fz = cm
		fA = fw
		goto bp
	}
	cn = cm
bo:
	m.StepsLeft = b - 1
	Fn5447(m, l1, cn)
	a = m.M
	b = m.StepsLeft
	iF = m.ExcPending
	if iF != 0 {
		goto a
	}
	fx = *(*int32)(unsafe.Add(a, uint32(l1)))
	iG = *(*int32)(unsafe.Add(a, uint32(fx)+12))
	fy = fx
	fz = cn
	fA = iG
bp:
	if av == 0 {
		goto bq
	}
	fB = 16
	base.MemoryCopy(m, fy+fA+fB, l3+fB, av)
bq:
	iH = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(iH)+12)) = fz
	co = *(*int32)(unsafe.Add(a, uint32(l2)))
	if co == 0 {
		goto r
	}
	T = *(*int32)(unsafe.Add(a, uint32(co)+12))
	if T == 0 {
		goto r
	}
	cp = *(*int32)(unsafe.Add(a, uint32(l1)))
	if cp == 0 {
		cr = T
		goto br
	}
	fC = *(*int32)(unsafe.Add(a, uint32(cp)+12))
	cq = fC + T
	iI = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(cq) < uint32(iI) {
		fE = fC
		cs = cq
		fF = cp
		goto bs
	}
	cr = cq
br:
	m.StepsLeft = b - 1
	Fn5447(m, l1, cr)
	a = m.M
	b = m.StepsLeft
	iJ = m.ExcPending
	if iJ != 0 {
		goto a
	}
	fD = *(*int32)(unsafe.Add(a, uint32(l1)))
	iK = *(*int32)(unsafe.Add(a, uint32(fD)+12))
	fE = iK
	cs = cr
	fF = fD
bs:
	if T == 0 {
		aw = cs
		goto w
	}
	fG = 16
	base.MemoryCopy(m, fF+fE+fG, co+fG, T)
	aw = cs
w:
	iO = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(iO)+12)) = aw
r:
	iP = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if iP == 0 {
		goto b
	}
	cy = *(*int32)(unsafe.Add(a, uint32(l1)))
	if cy != 0 {
		goto bt
	}
	cA = 1
bu:
	m.StepsLeft = b - 1
	Fn5447(m, l1, cA)
	a = m.M
	b = m.StepsLeft
	iS = m.ExcPending
	if iS != 0 {
		goto a
	}
	iT = *(*int32)(unsafe.Add(a, uint32(l1)))
	cB = cA
	fM = iT
bv:
	iU = 35
	*(*uint8)(unsafe.Add(a, uint32(fM+cB+15))) = uint8(iU)
	iV = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(iV)+12)) = cB
	V = *(*int32)(unsafe.Add(a, uint32(c)+28))
	k = V + 16
	if k&3 == 0 {
		y = k
		goto i
	}
	iW = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if iW != 0 {
		goto bw
	}
	X = k - k
bx:
	cF = *(*int32)(unsafe.Add(a, uint32(l1)))
	if cF == 0 {
		cH = X
		goto by
	}
	fW = *(*int32)(unsafe.Add(a, uint32(cF)+12))
	cG = fW + X
	i1 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(cG) < uint32(i1) {
		fY = cF
		fZ = cG
		f0 = fW
		goto bz
	}
	cH = cG
by:
	m.StepsLeft = b - 1
	Fn5447(m, l1, cH)
	a = m.M
	b = m.StepsLeft
	i2 = m.ExcPending
	if i2 != 0 {
		goto a
	}
	fX = *(*int32)(unsafe.Add(a, uint32(l1)))
	i3 = *(*int32)(unsafe.Add(a, uint32(fX)+12))
	fY = fX
	fZ = cH
	f0 = i3
bz:
	if X == 0 {
		goto bA
	}
	base.MemoryCopy(m, fY+f0+16, k, X)
bA:
	i4 = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(i4)+12)) = fZ
	goto b
aj:
	gN = *(*int32)(unsafe.Add(a, uint32(a8)+12))
	a9 = gN + 1
	gO = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(a9) < uint32(gO) {
		bb = a9
		dD = a8
		goto al
	}
	ba = a9
	goto ak
am:
	gT = *(*int32)(unsafe.Add(a, uint32(bc)+12))
	bd = gT + 1
	gU = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(bd) < uint32(gU) {
		bf = bd
		dE = bc
		goto ao
	}
	be = bd
	goto an
as:
	d5 = *(*int32)(unsafe.Add(a, uint32(l0)))
	hi = int32(*(*uint8)(unsafe.Add(a, uint32(d5)+16)))
	if hi != 47 {
		goto E
	}
	hj = int32(*(*uint8)(unsafe.Add(a, uint32(d5)+17)))
	if hj != 47 {
		goto E
	}
	bt = *(*int32)(unsafe.Add(a, uint32(l1)))
	if bt != 0 {
		goto bB
	}
	bv = 2
bC:
	m.StepsLeft = b - 1
	Fn5447(m, l1, bv)
	a = m.M
	b = m.StepsLeft
	hl = m.ExcPending
	if hl != 0 {
		goto a
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(l1)))
	hm = *(*int32)(unsafe.Add(a, uint32(d7)+12))
	d8 = d7
	d9 = hm
	ea = bv
bD:
	hn = 12079
	*(*uint16)(unsafe.Add(a, uint32(d8+d9)+16)) = uint16(hn)
	eb = ea
	goto aB
j:
	H = G - e
	goto au
c:
	dL = n + -5
	dM = n + -4
bE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dN = 4
	dO = dL + dN
	bl = dM + dN
	dP = *(*int32)(unsafe.Add(a, uint32(bl)))
	dQ = -2139062144
	if (16843008-dP|dP)&dQ == dQ {
		dL = dO
		dM = bl
		goto bE
	}
	dR = dO
	bm = bl
bF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dS = 1
	dT = dR + dS
	g7 = int32(*(*uint8)(unsafe.Add(a, uint32(bm))))
	if g7 != 0 {
		dR = dT
		bm = bm + dS
		goto bF
	}
	G = dT
	goto j
at:
	ab = l + 17
	if ab&3 == 0 {
		n = ab
		goto c
	}
	g4 = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if g4 == 0 {
		G = ab
		goto j
	}
	ac = l + 18
	if ac&3 == 0 {
		n = ac
		goto c
	}
	g5 = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	if g5 == 0 {
		G = ac
		goto j
	}
	ad = l + 19
	if ad&3 == 0 {
		n = ad
		goto c
	}
	g6 = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	if g6 == 0 {
		G = ad
		goto j
	}
	bk = l + 20
	if bk&3 != 0 {
		G = bk
		goto j
	}
	n = bk
	goto c
ay:
	dZ = *(*int32)(unsafe.Add(a, uint32(bq)+12))
	br = dZ + 3
	hc = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(br) < uint32(hc) {
		d1 = bq
		d2 = dZ
		d3 = br
		goto aA
	}
	bs = br
	goto az
bB:
	d6 = *(*int32)(unsafe.Add(a, uint32(bt)+12))
	bu = d6 + 2
	hk = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(bu) < uint32(hk) {
		d8 = bt
		d9 = d6
		ea = bu
		goto bD
	}
	bv = bu
	goto bC
k:
	J = I - f
	goto aE
d:
	ec = p + -5
	ed = p + -4
bG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ee = 4
	ef = ec + ee
	bx = ed + ee
	eg = *(*int32)(unsafe.Add(a, uint32(bx)))
	eh = -2139062144
	if (16843008-eg|eg)&eh == eh {
		ec = ef
		ed = bx
		goto bG
	}
	ei = ef
	by = bx
bH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ej = 1
	ek = ei + ej
	ht = int32(*(*uint8)(unsafe.Add(a, uint32(by))))
	if ht != 0 {
		ei = ek
		by = by + ej
		goto bH
	}
	I = ek
	goto k
aD:
	ae = o + 17
	if ae&3 == 0 {
		p = ae
		goto d
	}
	hq = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	if hq == 0 {
		I = ae
		goto k
	}
	af = o + 18
	if af&3 == 0 {
		p = af
		goto d
	}
	hr = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	if hr == 0 {
		I = af
		goto k
	}
	ag = o + 19
	if ag&3 == 0 {
		p = ag
		goto d
	}
	hs = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	if hs == 0 {
		I = ag
		goto k
	}
	bw = o + 20
	if bw&3 != 0 {
		I = bw
		goto k
	}
	p = bw
	goto d
l:
	L = K - g
	goto aK
e:
	eq = r + -5
	er = r + -4
bI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	es = 4
	et = eq + es
	bD = er + es
	eu = *(*int32)(unsafe.Add(a, uint32(bD)))
	ev = -2139062144
	if (16843008-eu|eu)&ev == ev {
		eq = et
		er = bD
		goto bI
	}
	ew = et
	bE = bD
bJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ex = 1
	ey = ew + ex
	hC = int32(*(*uint8)(unsafe.Add(a, uint32(bE))))
	if hC != 0 {
		ew = ey
		bE = bE + ex
		goto bJ
	}
	K = ey
	goto l
aJ:
	ah = q + 17
	if ah&3 == 0 {
		r = ah
		goto e
	}
	hz = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	if hz == 0 {
		K = ah
		goto l
	}
	ai = q + 18
	if ai&3 == 0 {
		r = ai
		goto e
	}
	hA = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	if hA == 0 {
		K = ai
		goto l
	}
	aj = q + 19
	if aj&3 == 0 {
		r = aj
		goto e
	}
	hB = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	if hB == 0 {
		K = aj
		goto l
	}
	bC = q + 20
	if bC&3 != 0 {
		K = bC
		goto l
	}
	r = bC
	goto e
aO:
	hH = *(*int32)(unsafe.Add(a, uint32(bI)+12))
	bJ = hH + 1
	hI = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(bJ) < uint32(hI) {
		bL = bJ
		eE = bI
		goto aQ
	}
	bK = bJ
	goto aP
aR:
	hN = *(*int32)(unsafe.Add(a, uint32(bM)+12))
	bN = hN + 1
	hO = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(bN) < uint32(hO) {
		bP = bN
		eF = bM
		goto aT
	}
	bO = bN
	goto aS
m:
	O = N - h
	goto aW
f:
	eG = t + -5
	eH = t + -4
bK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eI = 4
	eJ = eG + eI
	bR = eH + eI
	eK = *(*int32)(unsafe.Add(a, uint32(bR)))
	eL = -2139062144
	if (16843008-eK|eK)&eL == eL {
		eG = eJ
		eH = bR
		goto bK
	}
	eM = eJ
	bS = bR
bL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eN = 1
	eO = eM + eN
	hX = int32(*(*uint8)(unsafe.Add(a, uint32(bS))))
	if hX != 0 {
		eM = eO
		bS = bS + eN
		goto bL
	}
	N = eO
	goto m
aV:
	ak = s + 17
	if ak&3 == 0 {
		t = ak
		goto f
	}
	hU = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	if hU == 0 {
		N = ak
		goto m
	}
	al = s + 18
	if al&3 == 0 {
		t = al
		goto f
	}
	hV = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	if hV == 0 {
		N = al
		goto m
	}
	am = s + 19
	if am&3 == 0 {
		t = am
		goto f
	}
	hW = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	if hW == 0 {
		N = am
		goto m
	}
	bQ = s + 20
	if bQ&3 != 0 {
		N = bQ
		goto m
	}
	t = bQ
	goto f
a1:
	h3 = *(*int32)(unsafe.Add(a, uint32(bW)+12))
	bX = h3 + 1
	h4 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(bX) < uint32(h4) {
		bZ = bX
		eU = bW
		goto a3
	}
	bY = bX
	goto a2
a5:
	eY = *(*int32)(unsafe.Add(a, uint32(b2)+12))
	b3 = eY - ao
	ib = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(b3) < uint32(ib) {
		e0 = b2
		e1 = b3
		e2 = eY
		goto a7
	}
	b4 = b3
	goto a6
n:
	Q = P - i
	goto bb
g:
	e3 = v + -5
	e4 = v + -4
bM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e5 = 4
	e6 = e3 + e5
	b6 = e4 + e5
	e7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	e8 = -2139062144
	if (16843008-e7|e7)&e8 == e8 {
		e3 = e6
		e4 = b6
		goto bM
	}
	e9 = e6
	b7 = b6
bN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fa = 1
	fb = e9 + fa
	ik = int32(*(*uint8)(unsafe.Add(a, uint32(b7))))
	if ik != 0 {
		e9 = fb
		b7 = b7 + fa
		goto bN
	}
	P = fb
	goto n
ba:
	ap = u + 17
	if ap&3 == 0 {
		v = ap
		goto g
	}
	ih = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	if ih == 0 {
		P = ap
		goto n
	}
	aq = u + 18
	if aq&3 == 0 {
		v = aq
		goto g
	}
	ii = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	if ii == 0 {
		P = aq
		goto n
	}
	ar = u + 19
	if ar&3 == 0 {
		v = ar
		goto g
	}
	ij = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	if ij == 0 {
		P = ar
		goto n
	}
	b5 = u + 20
	if b5&3 != 0 {
		P = b5
		goto n
	}
	v = b5
	goto g
bf:
	ip = *(*int32)(unsafe.Add(a, uint32(cb)+12))
	cc = ip + 1
	iq = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(cc) < uint32(iq) {
		ce = cc
		fh = cb
		goto bh
	}
	cd = cc
	goto bg
bi:
	ct = *(*int32)(unsafe.Add(a, uint32(l2)))
	if ct == 0 {
		goto r
	}
	U = *(*int32)(unsafe.Add(a, uint32(ct)+12))
	if U == 0 {
		goto r
	}
	cu = *(*int32)(unsafe.Add(a, uint32(l1)))
	if cu == 0 {
		cw = U
		goto bO
	}
	fH = *(*int32)(unsafe.Add(a, uint32(cu)+12))
	cv = fH + U
	iL = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(cv) < uint32(iL) {
		fJ = fH
		cx = cv
		fK = cu
		goto bP
	}
	cw = cv
bO:
	m.StepsLeft = b - 1
	Fn5447(m, l1, cw)
	a = m.M
	b = m.StepsLeft
	iM = m.ExcPending
	if iM != 0 {
		goto a
	}
	fI = *(*int32)(unsafe.Add(a, uint32(l1)))
	iN = *(*int32)(unsafe.Add(a, uint32(fI)+12))
	fJ = iN
	cx = cw
	fK = fI
bP:
	if U == 0 {
		aw = cx
		goto w
	}
	fL = 16
	base.MemoryCopy(m, fK+fJ+fL, ct+fL, U)
	aw = cx
	goto w
o:
	S = R - j
	goto bk
h:
	fi = x + -5
	fj = x + -4
bQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fk = 4
	fl = fi + fk
	cg = fj + fk
	fm = *(*int32)(unsafe.Add(a, uint32(cg)))
	fn = -2139062144
	if (16843008-fm|fm)&fn == fn {
		fi = fl
		fj = cg
		goto bQ
	}
	fo = fl
	ch = cg
bR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fp = 1
	fq = fo + fp
	iz = int32(*(*uint8)(unsafe.Add(a, uint32(ch))))
	if iz != 0 {
		fo = fq
		ch = ch + fp
		goto bR
	}
	R = fq
	goto o
bj:
	as = w + 17
	if as&3 == 0 {
		x = as
		goto h
	}
	iw = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	if iw == 0 {
		R = as
		goto o
	}
	at = w + 18
	if at&3 == 0 {
		x = at
		goto h
	}
	ix = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	if ix == 0 {
		R = at
		goto o
	}
	au = w + 19
	if au&3 == 0 {
		x = au
		goto h
	}
	iy = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	if iy == 0 {
		R = au
		goto o
	}
	cf = w + 20
	if cf&3 != 0 {
		R = cf
		goto o
	}
	x = cf
	goto h
bt:
	iQ = *(*int32)(unsafe.Add(a, uint32(cy)+12))
	cz = iQ + 1
	iR = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(cz) < uint32(iR) {
		cB = cz
		fM = cy
		goto bv
	}
	cA = cz
	goto bu
p:
	X = W - k
	goto bx
i:
	fN = y + -5
	fO = y + -4
bS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fP = 4
	fQ = fN + fP
	cD = fO + fP
	fR = *(*int32)(unsafe.Add(a, uint32(cD)))
	fS = -2139062144
	if (16843008-fR|fR)&fS == fS {
		fN = fQ
		fO = cD
		goto bS
	}
	fT = fQ
	cE = cD
bT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fU = 1
	fV = fT + fU
	i0 = int32(*(*uint8)(unsafe.Add(a, uint32(cE))))
	if i0 != 0 {
		fT = fV
		cE = cE + fU
		goto bT
	}
	W = fV
	goto p
bw:
	ax = V + 17
	if ax&3 == 0 {
		y = ax
		goto i
	}
	iX = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	if iX == 0 {
		W = ax
		goto p
	}
	ay = V + 18
	if ay&3 == 0 {
		y = ay
		goto i
	}
	iY = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	if iY == 0 {
		W = ay
		goto p
	}
	az = V + 19
	if az&3 == 0 {
		y = az
		goto i
	}
	iZ = int32(*(*uint8)(unsafe.Add(a, uint32(az))))
	if iZ == 0 {
		W = az
		goto p
	}
	cC = V + 20
	if cC&3 != 0 {
		W = cC
		goto p
	}
	y = cC
	goto i
}
func Fn3040(m *base.Module, l0 int32) int32 {
	return l0 + 48
}
func Fn3071(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bz, c, f, aq, bA, bB, ar, bC, as, at, au, h, bD, bE, av, bF int32
	var bG, bH, H, aw, ax, ay, bI, bJ, bK, bL, I, bM, J, bN, az, K int32
	var L, N, aA, bO, bP, bQ, aB, bR, bS, bT, bU, t, bV, u, O, bW int32
	var bX, aC, bY, bZ, aD, i, v, b0, aE, w, x, aF, P, aG, b1, y int32
	var aH, aI, Q, b2, b3, aJ, aK, b4, b5, aL, b6, b7, R, aM, aN, aO int32
	var b8, b9, ca, cb, S, T, cc, aP, aQ, U, V, W, aR, aS, z, aT int32
	var aU, cd, aV, aW, ce, cf, cg, aX, ch, ci, cj, ck, A, cl, X, aY int32
	var cm, cn, B, aZ, a0, a1, a2, co, cp, Y, cq, cr, a3, cs, ct, cu int32
	var cv, cw, cx, cy, cz, cA, cB, C, Z, cC, j, cD, cE, cF, cG, a4 int32
	var cH, a5, a6, cI, cJ, cK, cL, k, aa, cM, cN, cO, cP, cQ, cR, cS int32
	var l, ab, cT, ac, cU, cV, cW, cX, a7, ad, cY, cZ, c0, c1, n, ae int32
	var c2, o, e, af, c3, a8, a9, ag, ba, D, E, c4, bb, c5, c6, bc int32
	var ah, bd, ai, be, c7, c8, c9, da, db, dc, dd, p, bf, aj, bg, bh int32
	var ak, g, de, q, df, al, dg, bi, dh, bj, bk, di, bl, r, dj, dk int32
	var dl, dm, dn, do, dp, bm, dq, dr, bn, ds, dt, du, dv, dw, bo, bp int32
	var am, dx, dy, dz, bq, dA, dB, dC, br, dD, dE, dF, bs, bt, dG, bu int32
	var dH, dI, bv, dJ, dK, s, an, dL, dM, dN, dO, d, dP, dQ, dR, dS int32
	var dT, dU, dV, dW, dX, dY, dZ, d0, d1, d2, d3, d4, d5, d6, d7, d8 int32
	var d9, ea, eb, ec, ed, ee, ef, eg, eh, ei, ej, F, bw, ek, el, em int32
	var en, eo, G, ep, eq, er, es, et, ao, bx, ap, eu int32
	var ev, ew, by, ex, ey int64
	_ = c7
	bz = m.G0
	c = bz - 96
	m.G0 = c
	f = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aq&1 == 0 {
		goto r
	}
	if f&1 != 0 {
		goto c
	}
	bA = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bB = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ar = 16
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = bB + ar
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = bA + ar
	m.StepsLeft = b - 1
	Fn5345(m, 64, 8430025, c+80)
	a = m.M
	b = m.StepsLeft
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bu = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	if bu == 0 {
		goto k
	}
	dH = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	m.StepsLeft = b - 1
	Fn5212(m, l0+40, dH+bu, 0)
	a = m.M
	b = m.StepsLeft
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	if l2 != 0 {
		goto s
	}
	bv = 125
t:
	dJ = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	dK = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	s = dK
	an = dJ * 24
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if an == 0 {
		goto k
	}
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(s+8))))
	if dL == 0 {
		goto v
	}
	dM = *(*int32)(unsafe.Add(a, uint32(s+20)))
	dN = *(*int32)(unsafe.Add(a, uint32(s)))
	m.StepsLeft = b - 1
	Fn3074(m, dM, dN, l0, 0, bv)
	a = m.M
	b = m.StepsLeft
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
v:
	s = s + 24
	an = an + -24
	goto u
w:
	dE = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dF = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bs = 16
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = dF + bs
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = dE + bs
	bt = 64
	m.StepsLeft = b - 1
	Fn5345(m, bt, 8431534, c+bt)
	a = m.M
	b = m.StepsLeft
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	dB = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dC = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	br = 16
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = dC + br
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = dB + br
	m.StepsLeft = b - 1
	Fn5345(m, 64, 8429850, c+48)
	a = m.M
	b = m.StepsLeft
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	dy = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dz = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = dz + 16
	if f&1 != 0 {
		goto z
	}
	bq = 8406502
A:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = bq
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = dy + 16
	m.StepsLeft = b - 1
	Fn5345(m, 64, 8430228, c+32)
	a = m.M
	b = m.StepsLeft
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	as = 65536
	at = aq & as
	au = f & as
	if at != au {
		goto B
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if h == 0 {
		goto d
	}
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if bD&64 != 0 {
		goto d
	}
	bE = *(*int32)(unsafe.Add(a, uint32(h)))
	av = bE + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = av
	if av != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn5416(m, h)
	a = m.M
	b = m.StepsLeft
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
	bG = *(*int32)(unsafe.Add(a, uint32(l1)+236))
	*(*int32)(unsafe.Add(a, uint32(l0)+236)) = bG
	bH = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = bH | 131072
	H = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if H == 0 {
		goto C
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if ax == 0 {
		goto D
	}
	ay = (ax + H) << 4
	if aw&255 != 1 {
		goto E
	}
	m.StepsLeft = b - 1
	bI = Fn5420(m, ay)
	a = m.M
	b = m.StepsLeft
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	I = bI
F:
	bM = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	J = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = I
	bN = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	az = 4
	K = bN << (uint(az) % 32)
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	L = K + -16
	N = L + (I + bM<<(uint(az)%32))
	aA = J + -16 + K
	ev = *(*int64)(unsafe.Add(a, uint32(aA)+8))
	*(*int64)(unsafe.Add(a, uint32(N)+8)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(aA)))
	*(*int64)(unsafe.Add(a, uint32(N))) = ew
	if L != 0 {
		K = L
		goto G
	}
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if bO != 1 {
		goto H
	}
	m.StepsLeft = b - 1
	Fn7239(m, J)
	a = m.M
	b = m.StepsLeft
I:
	bQ = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	u = N
	O = bQ
J:
	bW = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	bX = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	aC = bW + bX<<4
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if bY == bZ {
		goto K
	}
	aD = -16
	i = u + aD
	v = aC + aD
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	by = *(*int64)(unsafe.Add(a, uint32(v)+8))
	*(*int64)(unsafe.Add(a, uint32(i+8))) = by
	ex = *(*int64)(unsafe.Add(a, uint32(v)))
	*(*int64)(unsafe.Add(a, uint32(i))) = ex
	if base.I32_wrap_i64(by)&255 != 11 {
		goto M
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = b0&-33558529 | 33554432
M:
	aE = -16
	if base.B2i32(i == O) == 0 {
		i = i + aE
		v = v + aE
		goto L
	}
N:
	b6 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	b7 = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = b6 + b7
C:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if R == 0 {
		goto b
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if aN == 0 {
		goto O
	}
	aO = (aN + R) << 4
	if aM&255 != 1 {
		goto P
	}
	m.StepsLeft = b - 1
	b8 = Fn5420(m, aO)
	a = m.M
	b = m.StepsLeft
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	S = b8
Q:
	T = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	cc = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = S
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	aQ = 4
	U = aP << (uint(aQ) % 32)
	V = S + cc<<(uint(aQ)%32)
	W = T
	aR = 0
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aS = W + U
	z = -16
	ey = *(*int64)(unsafe.Add(a, uint32(aS+z)))
	aT = V + U
	aU = -8
	cd = *(*int32)(unsafe.Add(a, uint32(aS+aU)))
	*(*int32)(unsafe.Add(a, uint32(aT+aU))) = cd
	*(*int64)(unsafe.Add(a, uint32(aT+z))) = ey
	aV = V + z
	aW = aR + 16
	if U != aW {
		V = aV
		W = W + z
		aR = aW
		goto R
	}
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if ce != 1 {
		goto S
	}
	m.StepsLeft = b - 1
	Fn7239(m, T)
	a = m.M
	b = m.StepsLeft
T:
	cg = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	X = aV + aP<<4
	aY = cg
U:
	cm = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	cn = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	B = 0
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aZ = cm + cn<<4 + B
	a0 = -16
	a1 = aZ + a0
	a2 = X + B
	co = int32(*(*uint8)(unsafe.Add(a, uint32(aZ+-8))))
	if co != 12 {
		Y = a1
		goto W
	}
	cp = *(*int32)(unsafe.Add(a, uint32(a1)))
	Y = cp
W:
	*(*int32)(unsafe.Add(a, uint32(a2+a0))) = Y
	*(*int32)(unsafe.Add(a, uint32(a2+-8))) = 12
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+8)))
	if cq != 11 {
		goto X
	}
	cr = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = cr&-67112961 | 67108864
X:
	a3 = B + -16
	if X+a3 != aY {
		B = a3
		goto V
	}
	cs = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	ct = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = cs + ct
	cu = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if cu != 0 {
		goto b
	}
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if cv != 1 {
		goto b
	}
	cw = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(cw)+76)))
	if cx != 1 {
		goto b
	}
	m.StepsLeft = b - 1
	cy = Fn5359(m)
	a = m.M
	b = m.StepsLeft
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = cy
b:
	cA = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	cB = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	C = cB
	Z = cA * 24
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if Z == 0 {
		goto Z
	}
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(C+8))))
	if cC == 0 {
		goto e
	}
	j = *(*int32)(unsafe.Add(a, uint32(C)))
	cD = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if cD != l0 {
		goto e
	}
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if cE&16 == 0 {
		goto aa
	}
	cF = *(*int32)(unsafe.Add(a, uint32(j)))
	cG = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	a5 = cF + cG
ab:
	*(*int32)(unsafe.Add(a, uint32(j))) = a5
e:
	C = C + 24
	Z = Z + -24
	goto Y
r:
	if f&268435491 == 0 {
		goto c
	}
	if f&268435456 != 0 {
		goto w
	}
	if f&32 != 0 {
		goto x
	}
	if f&3 != 0 {
		goto y
	}
	goto c
a:
	m.StepsLeft = b
	return
B:
	dv = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dw = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if au != 0 {
		goto ac
	}
	bo = 8391534
ad:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bo
	if at != 0 {
		goto ae
	}
	bp = 8391547
af:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bp
	am = 16
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = dw + am
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = dv + am
	m.StepsLeft = b - 1
	Fn5345(m, 64, 8429448, c+am)
	a = m.M
	b = m.StepsLeft
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	aB = H << 4
	if aw&255 != 1 {
		goto ag
	}
	m.StepsLeft = b - 1
	bR = Fn5420(m, aB)
	a = m.M
	b = m.StepsLeft
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	t = bR
ah:
	bV = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = t
	u = t + bV<<4
	O = t
	goto J
E:
	m.StepsLeft = b - 1
	bK = Fn5415(m, ay)
	a = m.M
	b = m.StepsLeft
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	I = bK
	goto F
H:
	m.StepsLeft = b - 1
	Fn5416(m, J)
	a = m.M
	b = m.StepsLeft
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	goto I
ag:
	m.StepsLeft = b - 1
	bT = Fn5415(m, aB)
	a = m.M
	b = m.StepsLeft
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	t = bT
	goto ah
K:
	w = 0
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = aC + w
	aF = -16
	P = *(*int32)(unsafe.Add(a, uint32(x+aF)))
	aG = -12
	b1 = *(*int32)(unsafe.Add(a, uint32(x+aG)))
	y = u + w
	aH = -8
	aI = y + aH
	Q = *(*int32)(unsafe.Add(a, uint32(x+aH)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = Q
	*(*int32)(unsafe.Add(a, uint32(y+aG))) = b1
	*(*int32)(unsafe.Add(a, uint32(y+aF))) = P
	if Q&65280 == 0 {
		aJ = Q
		goto aj
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(P))) = b2 + 1
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(aI))))
	aJ = b3
aj:
	aK = -4
	b4 = *(*int32)(unsafe.Add(a, uint32(x+aK)))
	*(*int32)(unsafe.Add(a, uint32(y+aK))) = b4
	if aJ&255 != 11 {
		goto ak
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = b5&-33558529 | 33554432
ak:
	aL = w + -16
	if u+aL != O {
		w = aL
		goto ai
	}
	goto N
O:
	aX = R << 4
	if aM&255 != 1 {
		goto al
	}
	m.StepsLeft = b - 1
	ch = Fn5420(m, aX)
	a = m.M
	b = m.StepsLeft
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	A = ch
am:
	cl = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = A
	X = A + cl<<4
	aY = A
	goto U
P:
	m.StepsLeft = b - 1
	ca = Fn5415(m, aO)
	a = m.M
	b = m.StepsLeft
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	S = ca
	goto Q
S:
	m.StepsLeft = b - 1
	Fn5416(m, T)
	a = m.M
	b = m.StepsLeft
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	goto T
al:
	m.StepsLeft = b - 1
	cj = Fn5415(m, aX)
	a = m.M
	b = m.StepsLeft
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	A = cj
	goto am
Z:
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)+108))
	if a6 == 0 {
		goto l
	}
	cI = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	m.StepsLeft = b - 1
	Fn5212(m, l0+84, cI+a6, 0)
	a = m.M
	b = m.StepsLeft
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	cK = *(*int32)(unsafe.Add(a, uint32(l1)+104))
	cL = *(*int32)(unsafe.Add(a, uint32(l1)+100))
	k = cL
	aa = cK * 24
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aa == 0 {
		goto l
	}
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(k+8))))
	if cM == 0 {
		goto ao
	}
	cN = *(*int32)(unsafe.Add(a, uint32(k)))
	cO = *(*int32)(unsafe.Add(a, uint32(k+20)))
	m.StepsLeft = b - 1
	Fn3072(m, cN, cO, l0)
	a = m.M
	b = m.StepsLeft
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
ao:
	k = k + 24
	aa = aa + -24
	goto an
aa:
	a4 = *(*int32)(unsafe.Add(a, uint32(j)))
	if a4 == -1 {
		goto e
	}
	cH = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	a5 = cH<<4 + a4
	goto ab
l:
	cQ = *(*int32)(unsafe.Add(a, uint32(l0)+276))
	if cQ == 0 {
		goto m
	}
	cR = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	cS = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	l = cS
	ab = cR * 24
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ab == 0 {
		goto m
	}
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(l+8))))
	if cT == 0 {
		goto f
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l)))
	cU = *(*int32)(unsafe.Add(a, uint32(ac)+20))
	if cU != l0 {
		goto f
	}
	cV = *(*int32)(unsafe.Add(a, uint32(ac)+36))
	if cV == 0 {
		goto f
	}
	cW = *(*int32)(unsafe.Add(a, uint32(l+20)))
	m.StepsLeft = b - 1
	Fn3067(m, l0, ac, cW)
	a = m.M
	b = m.StepsLeft
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
f:
	l = l + 24
	ab = ab + -24
	goto ap
m:
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)+152))
	if a7 == 0 {
		goto j
	}
	ad = l0 + 128
	cY = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	m.StepsLeft = b - 1
	Fn5212(m, ad, cY+a7, 0)
	a = m.M
	b = m.StepsLeft
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(l1)+148))
	c1 = *(*int32)(unsafe.Add(a, uint32(l1)+144))
	n = c1
	ae = c0 * 24
aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ae == 0 {
		goto j
	}
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(n+8))))
	if c2 == 0 {
		goto g
	}
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	e = *(*int32)(unsafe.Add(a, uint32(n+20)))
	af = *(*int32)(unsafe.Add(a, uint32(ad)+16))
	c3 = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	a8 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	a9 = *(*int32)(unsafe.Add(a, uint32(af+(c3|a8)<<2)))
	if a9 == -1 {
		goto n
	}
	ag = af + a9
	ba = *(*int32)(unsafe.Add(a, uint32(ag)+20))
	if ba == e {
		ai = ag
		goto o
	}
	D = ag
	E = ba
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(D)+16))
	if c4 != a8 {
		goto h
	}
	if E == 0 {
		goto h
	}
	bb = *(*int32)(unsafe.Add(a, uint32(E)+12))
	c5 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if bb != c5 {
		goto h
	}
	m.StepsLeft = b - 1
	c6 = Fn7207(m, E+16, e+16, bb)
	a = m.M
	b = m.StepsLeft
	if c6 == 0 {
		ai = D
		goto o
	}
h:
	bc = *(*int32)(unsafe.Add(a, uint32(D)+12))
	if bc == -1 {
		goto n
	}
	ah = af + bc
	bd = *(*int32)(unsafe.Add(a, uint32(ah)+20))
	if bd != e {
		D = ah
		E = bd
		goto ar
	}
	ai = ah
o:
	be = ai
as:
	if be == 0 {
		goto at
	}
	m.StepsLeft = b - 1
	c7 = Fn3073(m, l0, o, e)
	a = m.M
	b = m.StepsLeft
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
g:
	n = n + 24
	ae = ae + -24
	goto aq
at:
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(o)+12)))
	if c9&4 != 0 {
		goto g
	}
	da = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	if da != 11 {
		goto p
	}
	db = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = db&-16781313 | 16777216
	dc = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(dc)+16)))
	if dd&128 == 0 {
		goto p
	}
	p = *(*int32)(unsafe.Add(a, _consts[15]))
	bf = *(*int32)(unsafe.Add(a, uint32(p)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(p)))
	if uint32(bf-aj) < 40 {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aj + 40
	q = aj
av:
	base.MemoryCopy(m, q, o, int32(40))
	df = *(*int32)(unsafe.Add(a, uint32(q)+12))
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = df | 8
	al = q
aw:
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if dg&1 != 0 {
		goto ax
	}
	bj = al
ay:
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	*(*int32)(unsafe.Add(a, uint32(l0)+148)) = bk + 1
	di = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	bl = bk * 24
	r = di + bl
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(r))) = bj
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if dj&64 != 0 {
		goto az
	}
	dk = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	*(*int32)(unsafe.Add(a, uint32(l0)+136)) = dk & -17
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if dl&64 != 0 {
		goto aA
	}
	dm = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = dm + 1
aA:
	dn = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if dn == 0 {
		do = *(*int32)(unsafe.Add(a, uint32(e)+12))
		m.StepsLeft = b - 1
		dp = Fn5286(m, e+16, do)
		a = m.M
		b = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(e)+8)) = dp
	}
az:
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = e
	bm = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = bm
	dq = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	dr = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	bn = (bm | dr) << 2
	ds = *(*int32)(unsafe.Add(a, uint32(dq+bn)))
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = ds
	dt = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	*(*int32)(unsafe.Add(a, uint32(dt+bn))) = bl
	du = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	*(*int32)(unsafe.Add(a, uint32(l0)+152)) = du + 1
	goto g
n:
	be = 0
	goto as
p:
	al = o
	goto aw
au:
	bg = bf - p
	bh = 56
	if uint32(bh) < uint32(bg) {
		goto aB
	}
	ak = bh
aC:
	m.StepsLeft = b - 1
	g = Fn5415(m, ak)
	a = m.M
	b = m.StepsLeft
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = p
	*(*int32)(unsafe.Add(a, _consts[15])) = g
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = g + ak
	*(*int32)(unsafe.Add(a, uint32(g))) = g + 56
	q = g + 16
	goto av
aB:
	ak = bg
	goto aC
ax:
	m.StepsLeft = b - 1
	bi = Fn5420(m, 40)
	a = m.M
	b = m.StepsLeft
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	base.MemoryCopy(m, bi, al, int32(40))
	bj = bi
	goto ay
ac:
	bo = 8391655
	goto ad
ae:
	bp = 8391664
	goto af
z:
	bq = 8495726
	goto A
k:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	dP = *(*int32)(unsafe.Add(a, uint32(d)+248))
	*(*int32)(unsafe.Add(a, uint32(l0)+248)) = dP
	dQ = *(*int32)(unsafe.Add(a, uint32(l0)+252))
	if dQ != 0 {
		goto aD
	}
	dR = *(*int32)(unsafe.Add(a, uint32(d)+252))
	*(*int32)(unsafe.Add(a, uint32(l0)+252)) = dR
aD:
	dS = *(*int32)(unsafe.Add(a, uint32(l0)+196))
	if dS != 0 {
		goto aE
	}
	dT = *(*int32)(unsafe.Add(a, uint32(d)+196))
	*(*int32)(unsafe.Add(a, uint32(l0)+196)) = dT
aE:
	dU = *(*int32)(unsafe.Add(a, uint32(l0)+200))
	if dU != 0 {
		goto aF
	}
	dV = *(*int32)(unsafe.Add(a, uint32(d)+200))
	*(*int32)(unsafe.Add(a, uint32(l0)+200)) = dV
aF:
	dW = *(*int32)(unsafe.Add(a, uint32(l0)+204))
	if dW != 0 {
		goto aG
	}
	dX = *(*int32)(unsafe.Add(a, uint32(d)+204))
	*(*int32)(unsafe.Add(a, uint32(l0)+204)) = dX
aG:
	dY = *(*int32)(unsafe.Add(a, uint32(l0)+208))
	if dY != 0 {
		goto aH
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(d)+208))
	*(*int32)(unsafe.Add(a, uint32(l0)+208)) = dZ
aH:
	d0 = *(*int32)(unsafe.Add(a, uint32(l0)+212))
	if d0 != 0 {
		goto aI
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(d)+212))
	*(*int32)(unsafe.Add(a, uint32(l0)+212)) = d1
aI:
	d2 = *(*int32)(unsafe.Add(a, uint32(l0)+216))
	if d2 != 0 {
		goto aJ
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(d)+216))
	*(*int32)(unsafe.Add(a, uint32(l0)+216)) = d3
aJ:
	d4 = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	if d4 != 0 {
		goto aK
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(d)+220))
	*(*int32)(unsafe.Add(a, uint32(l0)+220)) = d5
aK:
	d6 = *(*int32)(unsafe.Add(a, uint32(l0)+192))
	if d6 != 0 {
		goto aL
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(d)+192))
	*(*int32)(unsafe.Add(a, uint32(l0)+192)) = d7
aL:
	d8 = *(*int32)(unsafe.Add(a, uint32(l0)+228))
	if d8 != 0 {
		goto aM
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(d)+228))
	*(*int32)(unsafe.Add(a, uint32(l0)+228)) = d9
aM:
	ea = *(*int32)(unsafe.Add(a, uint32(l0)+232))
	if ea != 0 {
		goto aN
	}
	eb = *(*int32)(unsafe.Add(a, uint32(d)+232))
	*(*int32)(unsafe.Add(a, uint32(l0)+232)) = eb
aN:
	ec = *(*int32)(unsafe.Add(a, uint32(l0)+260))
	if ec != 0 {
		goto aO
	}
	ed = *(*int32)(unsafe.Add(a, uint32(d)+260))
	*(*int32)(unsafe.Add(a, uint32(l0)+260)) = ed
aO:
	ee = *(*int32)(unsafe.Add(a, uint32(l0)+264))
	if ee != 0 {
		goto aP
	}
	ef = *(*int32)(unsafe.Add(a, uint32(d)+264))
	*(*int32)(unsafe.Add(a, uint32(l0)+264)) = ef
aP:
	eg = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	if eg != 0 {
		goto aQ
	}
	eh = *(*int32)(unsafe.Add(a, uint32(d)+188))
	*(*int32)(unsafe.Add(a, uint32(l0)+188)) = eh
aQ:
	ei = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	if ei != 0 {
		goto aR
	}
	ej = *(*int32)(unsafe.Add(a, uint32(d)+224))
	*(*int32)(unsafe.Add(a, uint32(l0)+224)) = ej
aR:
	F = *(*int32)(unsafe.Add(a, uint32(d)+184))
	bw = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	if bw == 0 {
		goto aS
	}
	if F == 0 {
		goto i
	}
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(F)+4)))
	if ek&32 == 0 {
		goto i
	}
	el = *(*int32)(unsafe.Add(a, uint32(d)+4))
	em = *(*int32)(unsafe.Add(a, uint32(F)+8))
	en = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	eo = *(*int32)(unsafe.Add(a, uint32(bw)+8))
	G = 16
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = eo + G
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = en + G
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = em + G
	*(*int32)(unsafe.Add(a, uint32(c))) = el + G
	m.StepsLeft = b - 1
	Fn5345(m, 1, 8562939, c)
	a = m.M
	b = m.StepsLeft
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	bv = 113
	goto t
i:
	eq = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if eq == 1 {
		goto aT
	}
	er = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ap = er
q:
	eu = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = ap | eu&1612759296
	m.G0 = c + 96
	m.StepsLeft = b
	return
aS:
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = F
	goto i
aT:
	es = *(*int32)(unsafe.Add(a, uint32(l1)+268))
	if es == 0 {
		goto aU
	}
	m.StepsLeft = b - 1
	Fn3075(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	et = m.ExcPending
	if et != 0 {
		goto a
	}
aU:
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ao&16 == 0 {
		ap = ao
		goto q
	}
	bx = ao | 64
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = bx
	ap = bx
	goto q
}
func Fn3106(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var br, ef, bs, b, eg, eh, bt, ei, ej, bu, i, ai, o, k, ek, el int32
	var G, em, H, en, I, eo, aj, p, bv, bw, bx, by, ak, bz, bA, bB int32
	var al, bC, bD, ep, x, y, bE, am, eq, J, bF, an, er, bG, bH, ao int32
	var es, ap, K, aq, et, bI, eu, ar, z, L, as, bJ, N, ev, ew, bK int32
	var ex, bL, bM, ey, bN, bO, ez, bP, O, at, au, av, eA, bQ, aw, bR int32
	var eB, bS, eC, bT, ax, bU, ay, bV, bW, P, eD, eE, eF, bX, eG, bY int32
	var bZ, eH, eI, b0, eJ, j, A, eK, b1, az, eL, aA, eM, aB, eN, eO int32
	var aC, b2, eP, eQ, eR, b3, q, b4, aD, eS, aE, eT, b5, eU, b6, aF int32
	var b7, b8, eV, eW, eX, b9, eY, ca, cb, aG, eZ, aH, e0, e1, cc, l int32
	var e2, aI, g, e3, e4, Q, e5, R, e6, cd, S, e7, aJ, r, ce, cf int32
	var cg, ch, aK, ci, cj, ck, aL, cl, cm, e8, B, T, U, e9, fa, cn int32
	var fb, co, cp, aM, V, fc, fd, cq, fe, cr, cs, ct, f, cu, ff, e int32
	var fg, fh, cv, fi, cw, cx, cy, fj, fk, fl, d, fm, h, fn, W, fo int32
	var X, fp, cz, Y, fq, aN, s, cA, cB, cC, cD, aO, cE, cF, cG, aP int32
	var cH, cI, fr, C, Z, aQ, fs, ft, cJ, fu, cK, cL, fv, aR, fw, fx int32
	var cM, fy, cN, aS, cO, fz, fA, cP, fB, t, n, fC, fD, cQ, cR, fE int32
	var fF, u, fG, aT, fH, aU, fI, cS, fJ, cT, cU, cV, cW, fK, fL, fM int32
	var fN, aV, fO, aW, fP, cX, fQ, cY, cZ, c0, fR, aX, fS, aY, fT, c1 int32
	var fU, c2, c3, c4, fV, aZ, fW, a0, fX, fY, D, c5, fZ, c6, c7, c8 int32
	var c9, aa, v, f0, f1, da, f2, db, dc, dd, a1, f3, f4, ab, f5, f6 int32
	var de, f7, df, dg, dh, f8, f9, ga, di, dj, dk, ac, gb, gc, gd, dl int32
	var ge, gf, gg, gh, a2, gi, a3, gj, dm, gk, dn, do, dp, gl, gm, a4 int32
	var gn, a5, gp, dq, gq, dr, ds, dt, du, gr, gs, gt, gu, ad, dv, dw int32
	var ae, a6, gv, a7, gw, dx, gx, dy, dz, dA, dB, gy, gz, dC, af, a8 int32
	var gA, a9, gB, dD, gC, ag, dE, dF, dG, dH, E, gD, gE, dI, gF, dJ int32
	var dK, gG, dL, gH, dM, ba, bb, gI, gJ, dN, gK, dO, dP, dQ, gL, bc int32
	var gM, bd, gN, dR, gO, dS, dT, be, dU, gP, gQ, w, gR, ah, bf, dV int32
	var bg, gS, bh, gT, dW, gU, dX, dY, dZ, d0, gV, gW, gX, d1, gY, d2 int32
	var bi, d3, bj, gZ, bk, g0, d4, g1, d5, d6, d7, g2, g3, d8, bl, g4 int32
	var bm, g5, bn, g6, g7, F, d9, g8, bo, g9, bp, ha, hb, ea, hc, eb int32
	var ec, hd, he, hf, hg, ed, bq, hh, hi, hj, ee int32
	var hk, hl int64
	_, _, _, _, _, _, _ = eV, fj, fz, fK, f8, gr, gP
	br = 0
	ef = m.G0
	bs = 16
	b = ef - bs
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+5)))
	if eg&bs == br {
		i = br
		goto q
	}
	m.StepsLeft = c - 1
	Fn5447(m, b+8, 2)
	a = m.M
	c = m.StepsLeft
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	bt = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ei = *(*int32)(unsafe.Add(a, uint32(bt)+12))
	ej = 8230
	*(*uint16)(unsafe.Add(a, uint32(bt+ei)+16)) = uint16(ej)
	bu = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(bu)+12)) = 2
	i = bu
q:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if ai == 0 {
		goto r
	}
	o = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	k = o + 16
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+16)))
	if ek&4 == 0 {
		goto s
	}
	if k&3 == 0 {
		p = k
		goto c
	}
	el = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if el != 0 {
		goto t
	}
	y = k - k
u:
	if i == 0 {
		ap = y
		goto k
	}
	bE = *(*int32)(unsafe.Add(a, uint32(i)+12))
	am = bE + y
	eq = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(eq) <= uint32(am) {
		K = am
		aq = y
		goto i
	}
	ar = i
	z = am
	L = y
	as = bE
l:
	if L == 0 {
		goto v
	}
	base.MemoryCopy(m, ar+as+16, k, L)
v:
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(bJ)+12)) = z
	N = z + 2
	ev = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(N) < uint32(ev) {
		bL = bJ
		bM = z
		goto w
	}
	m.StepsLeft = c - 1
	Fn5447(m, b+8, N)
	a = m.M
	c = m.StepsLeft
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
	bK = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ex = *(*int32)(unsafe.Add(a, uint32(bK)+12))
	bL = bK
	bM = ex
w:
	ey = 14906
	*(*uint16)(unsafe.Add(a, uint32(bL+bM)+16)) = uint16(ey)
	bN = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(bN)+12)) = N
	bO = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ez = *(*int32)(unsafe.Add(a, uint32(bO)+12))
	bP = bN
	O = ez
	at = N
	au = bO + 16
x:
	av = at + O
	eA = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(av) < uint32(eA) {
		bT = bP
		ax = O
		bU = at
		ay = av
		bV = au
		goto y
	}
	bQ = O
	aw = av
	bR = au
z:
	m.StepsLeft = c - 1
	Fn5447(m, b+8, aw)
	a = m.M
	c = m.StepsLeft
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
	bS = *(*int32)(unsafe.Add(a, uint32(b)+8))
	eC = *(*int32)(unsafe.Add(a, uint32(bS)+12))
	bT = bS
	ax = bQ
	bU = eC
	ay = aw
	bV = bR
y:
	if ax == 0 {
		goto A
	}
	base.MemoryCopy(m, bT+bU+16, bV, ax)
A:
	bW = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(bW)+12)) = ay
	P = ay + 1
	eD = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(P) < uint32(eD) {
		bX = bW
		goto B
	}
	m.StepsLeft = c - 1
	Fn5447(m, b+8, P)
	a = m.M
	c = m.StepsLeft
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
	eF = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bX = eF
B:
	eG = 40
	*(*uint8)(unsafe.Add(a, uint32(bX+P+15))) = uint8(eG)
	bY = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(bY)+12)) = P
	bZ = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if bZ == 0 {
		bl = bY
		goto m
	}
	eH = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	eI = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	b0 = int32(uint32(eH)>>14)&1 + eI
	eJ = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	j = bZ
	A = 0
C:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if A == b0 {
		goto D
	}
	m.StepsLeft = c - 1
	Fn3109(m, b+8, l1, j, 0)
	a = m.M
	c = m.StepsLeft
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if b1&100663296 == 0 {
		b3 = b1
		goto E
	}
	az = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if az != 0 {
		goto F
	}
	aB = 1
G:
	m.StepsLeft = c - 1
	Fn5447(m, b+8, aB)
	a = m.M
	c = m.StepsLeft
	eN = m.ExcPending
	if eN != 0 {
		goto a
	}
	eO = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aC = aB
	b2 = eO
H:
	eP = 38
	*(*uint8)(unsafe.Add(a, uint32(b2+aC+15))) = uint8(eP)
	eQ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(eQ)+12)) = aC
	eR = *(*int32)(unsafe.Add(a, uint32(j)+8))
	b3 = eR
E:
	q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if b3&134217728 == 0 {
		goto I
	}
	if q != 0 {
		goto J
	}
	aE = 3
K:
	m.StepsLeft = c - 1
	Fn5447(m, b+8, aE)
	a = m.M
	c = m.StepsLeft
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	eU = *(*int32)(unsafe.Add(a, uint32(b5)+12))
	b6 = b5
	aF = aE
	b7 = eU
L:
	b8 = b6 + b7
	eV = 0
	eW = int32(*(*uint8)(unsafe.Add(a, _consts[16])))
	*(*uint8)(unsafe.Add(a, uint32(b8)+18)) = uint8(eW)
	eX = int32(*(*uint16)(unsafe.Add(a, _consts[17])))
	*(*uint16)(unsafe.Add(a, uint32(b8)+16)) = uint16(eX)
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b9)+12)) = aF
	ca = b9
	cb = aF
M:
	aG = cb + 1
	eZ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(aG) < uint32(eZ) {
		cc = ca
		l = aG
		goto N
	}
	aH = aG
O:
	m.StepsLeft = c - 1
	Fn5447(m, b+8, aH)
	a = m.M
	c = m.StepsLeft
	e0 = m.ExcPending
	if e0 != 0 {
		goto a
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	cc = e1
	l = aH
N:
	e2 = 36
	*(*uint8)(unsafe.Add(a, uint32(cc+l+15))) = uint8(e2)
	aI = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(aI)+12)) = l
	g = *(*int32)(unsafe.Add(a, uint32(j)))
	e3 = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if e3 != 1 {
		goto P
	}
	if g&3 == 0 {
		r = g
		goto d
	}
	e4 = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if e4 != 0 {
		goto Q
	}
	T = g - g
R:
	U = T + l
	e9 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(U) < uint32(e9) {
		co = l
		cp = aI
		goto S
	}
	m.StepsLeft = c - 1
	Fn5447(m, b+8, U)
	a = m.M
	c = m.StepsLeft
	fa = m.ExcPending
	if fa != 0 {
		goto a
	}
	cn = *(*int32)(unsafe.Add(a, uint32(b)+8))
	fb = *(*int32)(unsafe.Add(a, uint32(cn)+12))
	co = fb
	cp = cn
S:
	if T == 0 {
		f = U
		goto j
	}
	base.MemoryCopy(m, cp+co+16, g, T)
	f = U
j:
	cu = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(cu)+12)) = f
	if uint32(A) < uint32(eJ) {
		goto b
	}
	ff = int32(*(*uint8)(unsafe.Add(a, uint32(j)+11)))
	if ff&8 != 0 {
		goto b
	}
	e = f + 3
	fg = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(e) < uint32(fg) {
		cw = cu
		cx = f
		goto T
	}
	m.StepsLeft = c - 1
	Fn5447(m, b+8, e)
	a = m.M
	c = m.StepsLeft
	fh = m.ExcPending
	if fh != 0 {
		goto a
	}
	cv = *(*int32)(unsafe.Add(a, uint32(b)+8))
	fi = *(*int32)(unsafe.Add(a, uint32(cv)+12))
	cw = cv
	cx = fi
T:
	cy = cw + cx
	fj = 0
	fk = int32(*(*uint8)(unsafe.Add(a, _consts[18])))
	*(*uint8)(unsafe.Add(a, uint32(cy)+18)) = uint8(fk)
	fl = int32(*(*uint16)(unsafe.Add(a, _consts[19])))
	*(*uint16)(unsafe.Add(a, uint32(cy)+16)) = uint16(fl)
	d = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = e
	fm = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if fm != 1 {
		goto U
	}
	h = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if h == 0 {
		goto V
	}
	if h&3 == 0 {
		s = h
		goto e
	}
	fn = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if fn != 0 {
		goto W
	}
	Z = h - h
X:
	aQ = Z + e
	fs = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(aQ) < uint32(fs) {
		cK = e
		cL = d
		goto Y
	}
	m.StepsLeft = c - 1
	Fn5447(m, b+8, aQ)
	a = m.M
	c = m.StepsLeft
	ft = m.ExcPending
	if ft != 0 {
		goto a
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	fu = *(*int32)(unsafe.Add(a, uint32(cJ)+12))
	cK = fu
	cL = cJ
Y:
	if Z == 0 {
		goto Z
	}
	base.MemoryCopy(m, cL+cK+16, h, Z)
Z:
	fv = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(fv)+12)) = aQ
b:
	d2 = A + 1
	if uint32(b0) <= uint32(d2) {
		goto aa
	}
	bi = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if bi != 0 {
		goto ab
	}
	bk = 2
ac:
	m.StepsLeft = c - 1
	Fn5447(m, b+8, bk)
	a = m.M
	c = m.StepsLeft
	g0 = m.ExcPending
	if g0 != 0 {
		goto a
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	g1 = *(*int32)(unsafe.Add(a, uint32(d4)+12))
	d5 = d4
	d6 = bk
	d7 = g1
ad:
	g2 = 8236
	*(*uint16)(unsafe.Add(a, uint32(d5+d7)+16)) = uint16(g2)
	g3 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(g3)+12)) = d6
aa:
	j = j + 16
	A = d2
	goto C
a:
	m.StepsLeft = c
	return 0
i:
	m.StepsLeft = c - 1
	Fn5447(m, b+8, K)
	a = m.M
	c = m.StepsLeft
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	bI = *(*int32)(unsafe.Add(a, uint32(b)+8))
	eu = *(*int32)(unsafe.Add(a, uint32(bI)+12))
	ar = bI
	z = K
	L = aq
	as = eu
	goto l
k:
	K = ap
	aq = ap
	goto i
r:
	bG = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bH = bG + 16
	ao = *(*int32)(unsafe.Add(a, uint32(bG)+12))
	if i != 0 {
		goto ae
	}
	bQ = ao
	aw = ao
	bR = bH
	goto z
s:
	J = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if i == 0 {
		ap = J
		goto k
	}
	bF = *(*int32)(unsafe.Add(a, uint32(i)+12))
	an = bF + J
	er = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(an) < uint32(er) {
		ar = i
		z = an
		L = J
		as = bF
		goto l
	}
	K = an
	aq = J
	goto i
f:
	y = x - k
	goto u
c:
	bv = p + -5
	bw = p + -4
af:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bx = 4
	by = bv + bx
	ak = bw + bx
	bz = *(*int32)(unsafe.Add(a, uint32(ak)))
	bA = -2139062144
	if (16843008-bz|bz)&bA == bA {
		bv = by
		bw = ak
		goto af
	}
	bB = by
	al = ak
ag:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bC = 1
	bD = bB + bC
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	if ep != 0 {
		bB = bD
		al = al + bC
		goto ag
	}
	x = bD
	goto f
t:
	G = o + 17
	if G&3 == 0 {
		p = G
		goto c
	}
	em = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if em == 0 {
		x = G
		goto f
	}
	H = o + 18
	if H&3 == 0 {
		p = H
		goto c
	}
	en = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if en == 0 {
		x = H
		goto f
	}
	I = o + 19
	if I&3 == 0 {
		p = I
		goto c
	}
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if eo == 0 {
		x = I
		goto f
	}
	aj = o + 20
	if aj&3 != 0 {
		x = aj
		goto f
	}
	p = aj
	goto c
ae:
	es = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bP = i
	O = ao
	at = es
	au = bH
	goto x
n:
	g8 = 41
	*(*uint8)(unsafe.Add(a, uint32(d9+F+15))) = uint8(g8)
	bo = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(bo)+12)) = F
	g9 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+5)))
	if g9&32 == 0 {
		bq = bo
		goto o
	}
	bp = F + 2
	ha = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(bp) < uint32(ha) {
		eb = F
		ec = bo
		goto ah
	}
	m.StepsLeft = c - 1
	Fn5447(m, b+8, bp)
	a = m.M
	c = m.StepsLeft
	hb = m.ExcPending
	if hb != 0 {
		goto a
	}
	ea = *(*int32)(unsafe.Add(a, uint32(b)+8))
	hc = *(*int32)(unsafe.Add(a, uint32(ea)+12))
	eb = hc
	ec = ea
ah:
	hd = 8250
	*(*uint16)(unsafe.Add(a, uint32(ec+eb)+16)) = uint16(hd)
	he = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(he)+12)) = bp
	hf = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	m.StepsLeft = c - 1
	Fn3109(m, b+8, l1, hf+-16, 1)
	a = m.M
	c = m.StepsLeft
	hg = m.ExcPending
	if hg != 0 {
		goto a
	}
	ed = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if ed != 0 {
		bq = ed
		goto o
	}
	ee = 0
ai:
	m.G0 = b + 16
	m.StepsLeft = c
	return ee
p:
	m.StepsLeft = c - 1
	Fn5447(m, b+8, bn)
	a = m.M
	c = m.StepsLeft
	g6 = m.ExcPending
	if g6 != 0 {
		goto a
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	F = bn
	d9 = g7
	goto n
m:
	g4 = *(*int32)(unsafe.Add(a, uint32(bl)+12))
	bm = g4 + 1
	g5 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(bm) < uint32(g5) {
		F = bm
		d9 = bl
		goto n
	}
	bn = bm
	goto p
D:
	d8 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if d8 != 0 {
		bl = d8
		goto m
	}
	bn = 1
	goto p
F:
	eL = *(*int32)(unsafe.Add(a, uint32(az)+12))
	aA = eL + 1
	eM = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(aA) < uint32(eM) {
		aC = aA
		b2 = az
		goto H
	}
	aB = aA
	goto G
I:
	if q != 0 {
		goto aj
	}
	aH = 1
	goto O
J:
	b4 = *(*int32)(unsafe.Add(a, uint32(q)+12))
	aD = b4 + 3
	eS = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(aD) < uint32(eS) {
		b6 = q
		aF = aD
		b7 = b4
		goto L
	}
	aE = aD
	goto K
aj:
	eY = *(*int32)(unsafe.Add(a, uint32(q)+12))
	ca = q
	cb = eY
	goto M
P:
	aM = *(*int32)(unsafe.Add(a, uint32(g)+12))
	V = aM + l
	fc = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(V) < uint32(fc) {
		cr = l
		cs = aI
		goto ak
	}
	m.StepsLeft = c - 1
	Fn5447(m, b+8, V)
	a = m.M
	c = m.StepsLeft
	fd = m.ExcPending
	if fd != 0 {
		goto a
	}
	cq = *(*int32)(unsafe.Add(a, uint32(b)+8))
	fe = *(*int32)(unsafe.Add(a, uint32(cq)+12))
	cr = fe
	cs = cq
ak:
	if aM == 0 {
		f = V
		goto j
	}
	ct = 16
	base.MemoryCopy(m, cs+cr+ct, g+ct, aM)
	f = V
	goto j
g:
	T = B - g
	goto R
d:
	ce = r + -5
	cf = r + -4
al:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	cg = 4
	ch = ce + cg
	aK = cf + cg
	ci = *(*int32)(unsafe.Add(a, uint32(aK)))
	cj = -2139062144
	if (16843008-ci|ci)&cj == cj {
		ce = ch
		cf = aK
		goto al
	}
	ck = ch
	aL = aK
am:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	cl = 1
	cm = ck + cl
	e8 = int32(*(*uint8)(unsafe.Add(a, uint32(aL))))
	if e8 != 0 {
		ck = cm
		aL = aL + cl
		goto am
	}
	B = cm
	goto g
Q:
	Q = g + 1
	if Q&3 == 0 {
		r = Q
		goto d
	}
	e5 = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if e5 == 0 {
		B = Q
		goto g
	}
	R = g + 2
	if R&3 == 0 {
		r = R
		goto d
	}
	e6 = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if e6 == 0 {
		B = R
		goto g
	}
	cd = 3
	S = g + cd
	if S&cd == 0 {
		r = S
		goto d
	}
	e7 = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if e7 == 0 {
		B = S
		goto g
	}
	aJ = g + 4
	if aJ&3 != 0 {
		B = aJ
		goto g
	}
	r = aJ
	goto d
U:
	cP = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	fB = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	t = cP
	n = 0
an:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(cP+fB*28) <= uint32(t) {
		goto ao
	}
	fC = int32(*(*uint8)(unsafe.Add(a, uint32(t+24))))
	if 1 < uint32((fC+-63)&255) {
		cR = n
		goto ap
	}
	fD = *(*int32)(unsafe.Add(a, uint32(t+4)))
	if fD == A+1 {
		goto aq
	}
	cQ = n
ar:
	cR = cQ
ap:
	t = t + 28
	n = cR
	goto an
V:
	aR = f + 12
	fw = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(aR) < uint32(fw) {
		cN = e
		aS = d
		goto as
	}
	m.StepsLeft = c - 1
	Fn5447(m, b+8, aR)
	a = m.M
	c = m.StepsLeft
	fx = m.ExcPending
	if fx != 0 {
		goto a
	}
	cM = *(*int32)(unsafe.Add(a, uint32(b)+8))
	fy = *(*int32)(unsafe.Add(a, uint32(cM)+12))
	cN = fy
	aS = cM
as:
	*(*int32)(unsafe.Add(a, uint32(aS)+12)) = aR
	cO = aS + cN
	fz = 0
	fA = int32(*(*uint8)(unsafe.Add(a, _consts[20])))
	*(*uint8)(unsafe.Add(a, uint32(cO)+24)) = uint8(fA)
	hk = *(*int64)(unsafe.Add(a, _consts[21]))
	*(*int64)(unsafe.Add(a, uint32(cO)+16)) = hk
	goto b
h:
	Z = C - h
	goto X
e:
	cA = s + -5
	cB = s + -4
at:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	cC = 4
	cD = cA + cC
	aO = cB + cC
	cE = *(*int32)(unsafe.Add(a, uint32(aO)))
	cF = -2139062144
	if (16843008-cE|cE)&cF == cF {
		cA = cD
		cB = aO
		goto at
	}
	cG = cD
	aP = aO
au:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	cH = 1
	cI = cG + cH
	fr = int32(*(*uint8)(unsafe.Add(a, uint32(aP))))
	if fr != 0 {
		cG = cI
		aP = aP + cH
		goto au
	}
	C = cI
	goto h
W:
	W = h + 1
	if W&3 == 0 {
		s = W
		goto e
	}
	fo = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	if fo == 0 {
		C = W
		goto h
	}
	X = h + 2
	if X&3 == 0 {
		s = X
		goto e
	}
	fp = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if fp == 0 {
		C = X
		goto h
	}
	cz = 3
	Y = h + cz
	if Y&cz == 0 {
		s = Y
		goto e
	}
	fq = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	if fq == 0 {
		C = Y
		goto h
	}
	aN = h + 4
	if aN&3 != 0 {
		C = aN
		goto h
	}
	s = aN
	goto e
ao:
	if n == 0 {
		goto b
	}
	fE = int32(*(*uint8)(unsafe.Add(a, uint32(n)+24)))
	if fE != 64 {
		goto b
	}
	fF = int32(*(*uint8)(unsafe.Add(a, uint32(n)+26)))
	if fF == 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(n)+8))
	fG = int32(*(*uint8)(unsafe.Add(a, uint32(u)+8)))
	switch fG + -1 {
	case 0:
		goto av
	case 1:
		goto aw
	case 2:
		goto ax
	default:
	case 5:
		goto ay
	case 6:
		goto az
	case 10:
		goto aA
	}
	m.StepsLeft = c - 1
	w = Fn5123(m, u)
	a = m.M
	c = m.StepsLeft
	gR = m.ExcPending
	if gR != 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(w)+12))
	bf = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if bf == 0 {
		bh = ah
		goto aB
	}
	dV = *(*int32)(unsafe.Add(a, uint32(bf)+12))
	bg = dV + ah
	gS = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(bg) < uint32(gS) {
		dX = bg
		dY = dV
		dZ = bf
		goto aC
	}
	bh = bg
aB:
	m.StepsLeft = c - 1
	Fn5447(m, b+8, bh)
	a = m.M
	c = m.StepsLeft
	gT = m.ExcPending
	if gT != 0 {
		goto a
	}
	dW = *(*int32)(unsafe.Add(a, uint32(b)+8))
	gU = *(*int32)(unsafe.Add(a, uint32(dW)+12))
	dX = bh
	dY = gU
	dZ = dW
aC:
	if ah == 0 {
		goto aD
	}
	d0 = 16
	base.MemoryCopy(m, dZ+dY+d0, w+d0, ah)
aD:
	gV = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(gV)+12)) = dX
	gW = int32(*(*uint8)(unsafe.Add(a, uint32(w)+4)))
	if gW&64 != 0 {
		goto b
	}
	gX = *(*int32)(unsafe.Add(a, uint32(w)))
	d1 = gX + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = d1
	if d1 != 0 {
		goto b
	}
	m.StepsLeft = c - 1
	Fn5416(m, w)
	a = m.M
	c = m.StepsLeft
	gY = m.ExcPending
	if gY != 0 {
		goto a
	}
	goto b
aq:
	cQ = t
	goto ar
aA:
	ad = *(*int32)(unsafe.Add(a, uint32(u)))
	dv = int32(*(*uint16)(unsafe.Add(a, uint32(ad)+8)))
	if dv == 517 {
		goto aE
	}
	if dv != 65 {
		goto aF
	}
	dw = *(*int32)(unsafe.Add(a, uint32(ad)+16))
	ae = *(*int32)(unsafe.Add(a, uint32(dw)+12))
	if d == 0 {
		a7 = ae
		goto aG
	}
	a6 = ae + e
	gv = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(a6) < uint32(gv) {
		dy = a6
		dz = e
		dA = d
		goto aH
	}
	a7 = a6
aG:
	m.StepsLeft = c - 1
	Fn5447(m, b+8, a7)
	a = m.M
	c = m.StepsLeft
	gw = m.ExcPending
	if gw != 0 {
		goto a
	}
	dx = *(*int32)(unsafe.Add(a, uint32(b)+8))
	gx = *(*int32)(unsafe.Add(a, uint32(dx)+12))
	dy = a7
	dz = gx
	dA = dx
aH:
	if ae == 0 {
		goto aI
	}
	dB = 16
	base.MemoryCopy(m, dA+dz+dB, dw+dB, ae)
aI:
	gy = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(gy)+12)) = dy
	goto b
az:
	gg = *(*int32)(unsafe.Add(a, uint32(u)))
	gh = *(*int32)(unsafe.Add(a, uint32(gg)+24))
	if gh != 0 {
		goto aJ
	}
	if d != 0 {
		goto aK
	}
	a3 = 2
aL:
	m.StepsLeft = c - 1
	Fn5447(m, b+8, a3)
	a = m.M
	c = m.StepsLeft
	gj = m.ExcPending
	if gj != 0 {
		goto a
	}
	dm = *(*int32)(unsafe.Add(a, uint32(b)+8))
	gk = *(*int32)(unsafe.Add(a, uint32(dm)+12))
	dn = a3
	do = gk
	dp = dm
aM:
	gl = 23899
	*(*uint16)(unsafe.Add(a, uint32(dp+do)+16)) = uint16(gl)
	gm = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(gm)+12)) = dn
	goto b
ay:
	if d != 0 {
		goto aN
	}
	a0 = 1
aO:
	m.StepsLeft = c - 1
	Fn5447(m, b+8, a0)
	a = m.M
	c = m.StepsLeft
	fX = m.ExcPending
	if fX != 0 {
		goto a
	}
	fY = *(*int32)(unsafe.Add(a, uint32(b)+8))
	D = a0
	c5 = fY
aP:
	fZ = 39
	*(*uint8)(unsafe.Add(a, uint32(c5+D+15))) = uint8(fZ)
	c6 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(c6)+12)) = D
	c7 = *(*int32)(unsafe.Add(a, uint32(u)))
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)+12))
	c9 = 10
	if uint32(c8) < uint32(c9) {
		goto aQ
	}
	aa = c9
aR:
	v = aa + D
	f0 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(v) < uint32(f0) {
		db = D
		dc = c6
		goto aS
	}
	m.StepsLeft = c - 1
	Fn5447(m, b+8, v)
	a = m.M
	c = m.StepsLeft
	f1 = m.ExcPending
	if f1 != 0 {
		goto a
	}
	da = *(*int32)(unsafe.Add(a, uint32(b)+8))
	f2 = *(*int32)(unsafe.Add(a, uint32(da)+12))
	db = f2
	dc = da
aS:
	if aa == 0 {
		goto aT
	}
	dd = 16
	base.MemoryCopy(m, dc+db+dd, c7+dd, aa)
aT:
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(a1)+12)) = v
	f3 = *(*int32)(unsafe.Add(a, uint32(u)))
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)+12))
	if 11 <= uint32(f4) {
		goto aU
	}
	dj = v
	dk = a1
aV:
	ac = dj + 1
	gb = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(ac) < uint32(gb) {
		dl = dk
		goto aW
	}
	m.StepsLeft = c - 1
	Fn5447(m, b+8, ac)
	a = m.M
	c = m.StepsLeft
	gc = m.ExcPending
	if gc != 0 {
		goto a
	}
	gd = *(*int32)(unsafe.Add(a, uint32(b)+8))
	dl = gd
aW:
	ge = 39
	*(*uint8)(unsafe.Add(a, uint32(dl+ac+15))) = uint8(ge)
	gf = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(gf)+12)) = ac
	goto b
av:
	if d != 0 {
		goto aX
	}
	aY = 4
aY:
	m.StepsLeft = c - 1
	Fn5447(m, b+8, aY)
	a = m.M
	c = m.StepsLeft
	fT = m.ExcPending
	if fT != 0 {
		goto a
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	fU = *(*int32)(unsafe.Add(a, uint32(c1)+12))
	c2 = aY
	c3 = fU
	c4 = c1
aZ:
	*(*int32)(unsafe.Add(a, uint32(c4+c3)+16)) = 1819047278
	fV = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(fV)+12)) = c2
	goto b
ax:
	if d != 0 {
		goto a0
	}
	aW = 4
a1:
	m.StepsLeft = c - 1
	Fn5447(m, b+8, aW)
	a = m.M
	c = m.StepsLeft
	fP = m.ExcPending
	if fP != 0 {
		goto a
	}
	cX = *(*int32)(unsafe.Add(a, uint32(b)+8))
	fQ = *(*int32)(unsafe.Add(a, uint32(cX)+12))
	cY = aW
	cZ = fQ
	c0 = cX
a2:
	*(*int32)(unsafe.Add(a, uint32(c0+cZ)+16)) = 1702195828
	fR = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(fR)+12)) = cY
	goto b
aw:
	if d != 0 {
		goto a3
	}
	aU = 5
a4:
	m.StepsLeft = c - 1
	Fn5447(m, b+8, aU)
	a = m.M
	c = m.StepsLeft
	fI = m.ExcPending
	if fI != 0 {
		goto a
	}
	cS = *(*int32)(unsafe.Add(a, uint32(b)+8))
	fJ = *(*int32)(unsafe.Add(a, uint32(cS)+12))
	cT = aU
	cU = fJ
	cV = cS
a5:
	cW = cV + cU
	fK = 0
	fL = int32(*(*uint8)(unsafe.Add(a, _consts[22])))
	*(*uint8)(unsafe.Add(a, uint32(cW)+20)) = uint8(fL)
	fM = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, uint32(cW)+16)) = fM
	fN = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(fN)+12)) = cT
	goto b
a3:
	aT = f + 8
	fH = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(aT) < uint32(fH) {
		cT = aT
		cU = e
		cV = d
		goto a5
	}
	aU = aT
	goto a4
a0:
	aV = f + 7
	fO = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(aV) < uint32(fO) {
		cY = aV
		cZ = e
		c0 = d
		goto a2
	}
	aW = aV
	goto a1
aX:
	aX = f + 7
	fS = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(aX) < uint32(fS) {
		c2 = aX
		c3 = e
		c4 = d
		goto aZ
	}
	aY = aX
	goto aY
aN:
	aZ = f + 4
	fW = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(aZ) < uint32(fW) {
		D = aZ
		c5 = d
		goto aP
	}
	a0 = aZ
	goto aO
aQ:
	aa = c8
	goto aR
aU:
	ab = v + 3
	f5 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(ab) < uint32(f5) {
		df = a1
		dg = v
		goto a6
	}
	m.StepsLeft = c - 1
	Fn5447(m, b+8, ab)
	a = m.M
	c = m.StepsLeft
	f6 = m.ExcPending
	if f6 != 0 {
		goto a
	}
	de = *(*int32)(unsafe.Add(a, uint32(b)+8))
	f7 = *(*int32)(unsafe.Add(a, uint32(de)+12))
	df = de
	dg = f7
a6:
	dh = df + dg
	f8 = 0
	f9 = int32(*(*uint8)(unsafe.Add(a, _consts[16])))
	*(*uint8)(unsafe.Add(a, uint32(dh)+18)) = uint8(f9)
	ga = int32(*(*uint16)(unsafe.Add(a, _consts[17])))
	*(*uint16)(unsafe.Add(a, uint32(dh)+16)) = uint16(ga)
	di = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(di)+12)) = ab
	dj = ab
	dk = di
	goto aV
aJ:
	if d != 0 {
		goto a7
	}
	a5 = 5
a8:
	m.StepsLeft = c - 1
	Fn5447(m, b+8, a5)
	a = m.M
	c = m.StepsLeft
	gp = m.ExcPending
	if gp != 0 {
		goto a
	}
	dq = *(*int32)(unsafe.Add(a, uint32(b)+8))
	gq = *(*int32)(unsafe.Add(a, uint32(dq)+12))
	dr = a5
	ds = gq
	dt = dq
a9:
	du = dt + ds
	gr = 0
	gs = int32(*(*uint8)(unsafe.Add(a, _consts[24])))
	*(*uint8)(unsafe.Add(a, uint32(du)+20)) = uint8(gs)
	gt = *(*int32)(unsafe.Add(a, _consts[25]))
	*(*int32)(unsafe.Add(a, uint32(du)+16)) = gt
	gu = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(gu)+12)) = dr
	goto b
aK:
	a2 = f + 5
	gi = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(a2) < uint32(gi) {
		dn = a2
		do = e
		dp = d
		goto aM
	}
	a3 = a2
	goto aL
a7:
	a4 = f + 8
	gn = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(a4) < uint32(gn) {
		dr = a4
		ds = e
		dt = d
		goto a9
	}
	a5 = a4
	goto a8
aF:
	if d != 0 {
		goto ba
	}
	bd = 12
bb:
	m.StepsLeft = c - 1
	Fn5447(m, b+8, bd)
	a = m.M
	c = m.StepsLeft
	gN = m.ExcPending
	if gN != 0 {
		goto a
	}
	dR = *(*int32)(unsafe.Add(a, uint32(b)+8))
	gO = *(*int32)(unsafe.Add(a, uint32(dR)+12))
	dS = bd
	dT = gO
	be = dR
bc:
	*(*int32)(unsafe.Add(a, uint32(be)+12)) = dS
	dU = be + dT
	gP = 0
	gQ = *(*int32)(unsafe.Add(a, _consts[26]))
	*(*int32)(unsafe.Add(a, uint32(dU)+24)) = gQ
	hl = *(*int64)(unsafe.Add(a, _consts[27]))
	*(*int64)(unsafe.Add(a, uint32(dU)+16)) = hl
	goto b
aE:
	gz = *(*int32)(unsafe.Add(a, uint32(ad)+16))
	dC = *(*int32)(unsafe.Add(a, uint32(gz)+8))
	af = *(*int32)(unsafe.Add(a, uint32(dC)+12))
	if d == 0 {
		a9 = af
		goto bd
	}
	a8 = af + e
	gA = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(a8) < uint32(gA) {
		ag = a8
		dE = e
		dF = d
		goto be
	}
	a9 = a8
bd:
	m.StepsLeft = c - 1
	Fn5447(m, b+8, a9)
	a = m.M
	c = m.StepsLeft
	gB = m.ExcPending
	if gB != 0 {
		goto a
	}
	dD = *(*int32)(unsafe.Add(a, uint32(b)+8))
	gC = *(*int32)(unsafe.Add(a, uint32(dD)+12))
	ag = a9
	dE = gC
	dF = dD
be:
	if af == 0 {
		goto bf
	}
	dG = 16
	base.MemoryCopy(m, dF+dE+dG, dC+dG, af)
bf:
	dH = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(dH)+12)) = ag
	E = ag + 2
	gD = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(E) < uint32(gD) {
		dJ = ag
		dK = dH
		goto bg
	}
	m.StepsLeft = c - 1
	Fn5447(m, b+8, E)
	a = m.M
	c = m.StepsLeft
	gE = m.ExcPending
	if gE != 0 {
		goto a
	}
	dI = *(*int32)(unsafe.Add(a, uint32(b)+8))
	gF = *(*int32)(unsafe.Add(a, uint32(dI)+12))
	dJ = gF
	dK = dI
bg:
	gG = 14906
	*(*uint16)(unsafe.Add(a, uint32(dK+dJ)+16)) = uint16(gG)
	dL = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(dL)+12)) = E
	gH = *(*int32)(unsafe.Add(a, uint32(ad)+20))
	dM = *(*int32)(unsafe.Add(a, uint32(gH)+8))
	ba = *(*int32)(unsafe.Add(a, uint32(dM)+12))
	bb = ba + E
	gI = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(bb) < uint32(gI) {
		dO = E
		dP = dL
		goto bh
	}
	m.StepsLeft = c - 1
	Fn5447(m, b+8, bb)
	a = m.M
	c = m.StepsLeft
	gJ = m.ExcPending
	if gJ != 0 {
		goto a
	}
	dN = *(*int32)(unsafe.Add(a, uint32(b)+8))
	gK = *(*int32)(unsafe.Add(a, uint32(dN)+12))
	dO = gK
	dP = dN
bh:
	if ba == 0 {
		goto bi
	}
	dQ = 16
	base.MemoryCopy(m, dP+dO+dQ, dM+dQ, ba)
bi:
	gL = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(gL)+12)) = bb
	goto b
ba:
	bc = f + 15
	gM = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(bc) < uint32(gM) {
		dS = bc
		dT = e
		be = d
		goto bc
	}
	bd = bc
	goto bb
ab:
	d3 = *(*int32)(unsafe.Add(a, uint32(bi)+12))
	bj = d3 + 2
	gZ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(bj) < uint32(gZ) {
		d5 = bi
		d6 = bj
		d7 = d3
		goto ad
	}
	bk = bj
	goto ac
o:
	hh = *(*int32)(unsafe.Add(a, uint32(bq)+12))
	hi = 0
	*(*uint8)(unsafe.Add(a, uint32(bq+hh)+16)) = uint8(hi)
	hj = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ee = hj
	goto ai
}
func Fn3402(m *base.Module) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var ac, ad, b, ae, af, ag, ah, h, ai, aj, t, ak, al, am, u, d int32
	var an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, v, aB int32
	var aC, aD, aE, aF, aG, aH, aI, aJ, aK, w, aL, aM, aN, aO, aP, aQ int32
	var aR, aS, aT, f, aU, x, y, aV, aW, aX, aY, aZ, a0, a1, a2, i int32
	var a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, z, e, be, bf, bg int32
	var bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, A, bs, bt, bu, bv int32
	var bw, bx, by, bz, bA, bB, B, bC, bD, bE, bF, bG, bH, bI, bJ, bK int32
	var g, bL, C, bM, bN, bO, bP, bQ, bR, bS, bT, D, j, bU, bV, bW int32
	var bX, bY, E, n, bZ, b0, b1, b2, b3, b4, F, k, b5, b6, b7, b8 int32
	var b9, G, o, ca, cb, cc, cd, ce, cf, H, p, cg, ch, ci, cj, ck int32
	var cl, I, l, cm, cn, co, cp, cq, J, q, cr, cs, ct, cu, cv, cw int32
	var K, r, cx, cy, cz, cA, cB, cC, L, s, cD, cE, cF, cG, cH, N int32
	var cI, cJ, cK, cL int32
	var O, P, Q, R, S, T, U, cM, V, W, X, Y, Z, aa, ab, cN int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = at, az, aD, aJ, aN, aS, aX, a7, bk, bq, bu, bA, bE, bJ, bO
	ac = 0
	ad = m.G0
	b = ad - 672
	m.G0 = b
	ae = *(*int32)(unsafe.Add(a, _consts[28]))
	base.MemoryFill(m, b+344, ac, int32(328))
	af = *(*int32)(unsafe.Add(a, _consts[29]))
	m.StepsLeft = c - 1
	ag = m.T0[af].(func(*base.Module, int32, int32, int32) int32)(m, 8488945, 9, 1)
	a = m.M
	c = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = 10152816
	*(*int32)(unsafe.Add(a, uint32(b)+580)) = 10147600
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = ag
	m.StepsLeft = c - 1
	h = Fn3530(m, b+344)
	a = m.M
	c = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ae
	m.StepsLeft = c - 1
	Fn3528(m, h, 1, b+160)
	a = m.M
	c = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	t = 0
	*(*int32)(unsafe.Add(a, _consts[30])) = h
	*(*int32)(unsafe.Add(a, uint32(h)+248)) = 1627
	base.MemoryCopy(m, int32(11250108), int32(10147600), int32(104))
	*(*int32)(unsafe.Add(a, _consts[31])) = t
	base.MemoryFill(m, b+344, t, int32(328))
	ak = *(*int32)(unsafe.Add(a, _consts[29]))
	m.StepsLeft = c - 1
	al = m.T0[ak].(func(*base.Module, int32, int32, int32) int32)(m, 8452239, 9, 1)
	a = m.M
	c = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = 10153120
	*(*int32)(unsafe.Add(a, uint32(b)+580)) = 10147600
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = al
	u = 0
	m.StepsLeft = c - 1
	d = Fn3526(m, b+344, u, u)
	a = m.M
	c = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = h
	m.StepsLeft = c - 1
	Fn3528(m, d, 1, b+144)
	a = m.M
	c = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	O = 0
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = 6
	ap = 0
	aq = *(*int32)(unsafe.Add(a, _consts[32]))
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = aq
	ar = *(*int32)(unsafe.Add(a, _consts[33]))
	as = *(*int32)(unsafe.Add(a, uint32(ar)+108))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = O
	m.StepsLeft = c - 1
	at = Fn3541(m, d, as, b+328, 2, ap, b+136)
	a = m.M
	c = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	P = 274877906944
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = 6
	av = 0
	aw = *(*int32)(unsafe.Add(a, _consts[32]))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = aw
	ax = *(*int32)(unsafe.Add(a, _consts[33]))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+116))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = P
	m.StepsLeft = c - 1
	az = Fn3541(m, d, ay, b+304, 4, av, b+128)
	a = m.M
	c = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	Q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = 4
	v = 0
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = v
	aB = *(*int32)(unsafe.Add(a, _consts[33]))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = Q
	m.StepsLeft = c - 1
	aD = Fn3541(m, d, aC, b+280, 2, v, b+120)
	a = m.M
	c = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = 6
	aF = 0
	aG = *(*int32)(unsafe.Add(a, _consts[32]))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = aG
	R = 274877906944
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = R
	aH = *(*int32)(unsafe.Add(a, _consts[33]))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = R
	m.StepsLeft = c - 1
	aJ = Fn3541(m, d, aI, b+256, 2, aF, b+112)
	a = m.M
	c = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = 4
	S = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = S
	w = 0
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = w
	aL = *(*int32)(unsafe.Add(a, _consts[33]))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = S
	m.StepsLeft = c - 1
	aN = Fn3541(m, d, aM, b+232, 2, w, b+104)
	a = m.M
	c = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	T = 549755813888
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = 7
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = 10170688
	aP = 0
	aQ = *(*int32)(unsafe.Add(a, _consts[33]))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = T
	m.StepsLeft = c - 1
	aS = Fn3541(m, d, aR, b+208, 4, aP, b+96)
	a = m.M
	c = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 1
	m.StepsLeft = c - 1
	f = Fn5420(m, 32)
	a = m.M
	c = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 38654705664
	*(*int64)(unsafe.Add(a, uint32(f))) = 644245094401
	x = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+25)) = uint8(x)
	U = *(*int64)(unsafe.Add(a, _consts[34]))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = U
	y = int32(*(*uint8)(unsafe.Add(a, _consts[35])))
	*(*uint8)(unsafe.Add(a, uint32(f)+24)) = uint8(y)
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 16777218
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = f
	aV = *(*int32)(unsafe.Add(a, _consts[33]))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+100))
	cM = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cM
	m.StepsLeft = c - 1
	aX = Fn3541(m, d, aW, b+184, 4, x, b+88)
	a = m.M
	c = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	aZ = 0
	*(*int32)(unsafe.Add(a, _consts[36])) = d
	*(*int32)(unsafe.Add(a, uint32(d)+248)) = 1628
	*(*int32)(unsafe.Add(a, uint32(d)+236)) = 11250108
	base.MemoryFill(m, b+344, aZ, int32(328))
	a0 = *(*int32)(unsafe.Add(a, _consts[29]))
	m.StepsLeft = c - 1
	a1 = m.T0[a0].(func(*base.Module, int32, int32, int32) int32)(m, 8451774, 14, 1)
	a = m.M
	c = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = 10153552
	*(*int32)(unsafe.Add(a, uint32(b)+580)) = 10147600
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = a1
	m.StepsLeft = c - 1
	i = Fn3526(m, b+344, d, 0)
	a = m.M
	c = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	V = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = 1
	a4 = 0
	a5 = *(*int32)(unsafe.Add(a, _consts[33]))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = V
	m.StepsLeft = c - 1
	a7 = Fn3541(m, i, a6, b+328, 2, a4, b+80)
	a = m.M
	c = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	a9 = 0
	*(*int32)(unsafe.Add(a, _consts[37])) = i
	*(*int32)(unsafe.Add(a, uint32(i)+248)) = 1628
	*(*int32)(unsafe.Add(a, uint32(i)+236)) = 11250108
	ba = *(*int32)(unsafe.Add(a, _consts[30]))
	base.MemoryFill(m, b+344, a9, int32(328))
	bb = *(*int32)(unsafe.Add(a, _consts[29]))
	m.StepsLeft = c - 1
	bc = m.T0[bb].(func(*base.Module, int32, int32, int32) int32)(m, 8439661, 5, 1)
	a = m.M
	c = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = 10153760
	*(*int32)(unsafe.Add(a, uint32(b)+580)) = 10147600
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = bc
	z = 0
	m.StepsLeft = c - 1
	e = Fn3526(m, b+344, z, z)
	a = m.M
	c = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ba
	m.StepsLeft = c - 1
	Fn3528(m, e, 1, b+64)
	a = m.M
	c = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	W = 0
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = 6
	bg = 0
	bh = *(*int32)(unsafe.Add(a, _consts[32]))
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = bh
	bi = *(*int32)(unsafe.Add(a, _consts[33]))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)+108))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = W
	m.StepsLeft = c - 1
	bk = Fn3541(m, e, bj, b+328, 2, bg, b+56)
	a = m.M
	c = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	X = 274877906944
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = 6
	bm = 0
	bn = *(*int32)(unsafe.Add(a, _consts[32]))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = bn
	bo = *(*int32)(unsafe.Add(a, _consts[33]))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)+116))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = X
	m.StepsLeft = c - 1
	bq = Fn3541(m, e, bp, b+304, 4, bm, b+48)
	a = m.M
	c = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	Y = 0
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = 4
	A = 0
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = A
	bs = *(*int32)(unsafe.Add(a, _consts[33]))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = Y
	m.StepsLeft = c - 1
	bu = Fn3541(m, e, bt, b+280, 2, A, b+40)
	a = m.M
	c = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = 6
	bw = 0
	bx = *(*int32)(unsafe.Add(a, _consts[32]))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = bx
	Z = 274877906944
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = Z
	by = *(*int32)(unsafe.Add(a, _consts[33]))
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = Z
	m.StepsLeft = c - 1
	bA = Fn3541(m, e, bz, b+256, 2, bw, b+32)
	a = m.M
	c = m.StepsLeft
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	B = 0
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = B
	aa = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aa
	bC = *(*int32)(unsafe.Add(a, _consts[33]))
	bD = *(*int32)(unsafe.Add(a, uint32(bC)+4))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aa
	m.StepsLeft = c - 1
	bE = Fn3541(m, e, bD, b+232, 2, B, b+24)
	a = m.M
	c = m.StepsLeft
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	ab = 549755813888
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = 7
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = 10170688
	bG = 0
	bH = *(*int32)(unsafe.Add(a, _consts[33]))
	bI = *(*int32)(unsafe.Add(a, uint32(bH)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ab
	m.StepsLeft = c - 1
	bJ = Fn3541(m, e, bI, b+208, 4, bG, b+16)
	a = m.M
	c = m.StepsLeft
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 1
	m.StepsLeft = c - 1
	g = Fn5420(m, 32)
	a = m.M
	c = m.StepsLeft
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 38654705664
	*(*int64)(unsafe.Add(a, uint32(g))) = 644245094401
	C = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+25)) = uint8(C)
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = U
	*(*uint8)(unsafe.Add(a, uint32(g)+24)) = uint8(y)
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 16777218
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = g
	bM = *(*int32)(unsafe.Add(a, _consts[33]))
	bN = *(*int32)(unsafe.Add(a, uint32(bM)+100))
	cN = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cN
	m.StepsLeft = c - 1
	bO = Fn3541(m, e, bN, b+184, 4, C, b+8)
	a = m.M
	c = m.StepsLeft
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	bQ = 0
	*(*int32)(unsafe.Add(a, _consts[38])) = e
	*(*int32)(unsafe.Add(a, uint32(e)+248)) = 1628
	*(*int32)(unsafe.Add(a, uint32(e)+236)) = 11250108
	base.MemoryFill(m, b+344, bQ, int32(328))
	bR = *(*int32)(unsafe.Add(a, _consts[29]))
	m.StepsLeft = c - 1
	bS = m.T0[bR].(func(*base.Module, int32, int32, int32) int32)(m, 8439498, 12, 1)
	a = m.M
	c = m.StepsLeft
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	D = 0
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+580)) = 10147600
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = bS
	m.StepsLeft = c - 1
	j = Fn3526(m, b+344, e, D)
	a = m.M
	c = m.StepsLeft
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[39])) = j
	*(*int32)(unsafe.Add(a, uint32(j)+248)) = 1628
	*(*int32)(unsafe.Add(a, uint32(j)+236)) = 11250108
	bV = 0
	base.MemoryFill(m, b+344, bV, int32(328))
	bW = *(*int32)(unsafe.Add(a, _consts[29]))
	m.StepsLeft = c - 1
	bX = m.T0[bW].(func(*base.Module, int32, int32, int32) int32)(m, 8439446, 10, 1)
	a = m.M
	c = m.StepsLeft
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	E = 0
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+580)) = 10147600
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = bX
	m.StepsLeft = c - 1
	n = Fn3526(m, b+344, j, E)
	a = m.M
	c = m.StepsLeft
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[40])) = n
	*(*int32)(unsafe.Add(a, uint32(n)+248)) = 1628
	*(*int32)(unsafe.Add(a, uint32(n)+236)) = 11250108
	b0 = 0
	b1 = *(*int32)(unsafe.Add(a, _consts[38]))
	base.MemoryFill(m, b+344, b0, int32(328))
	b2 = *(*int32)(unsafe.Add(a, _consts[29]))
	m.StepsLeft = c - 1
	b3 = m.T0[b2].(func(*base.Module, int32, int32, int32) int32)(m, 8439457, 9, 1)
	a = m.M
	c = m.StepsLeft
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	F = 0
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+580)) = 10147600
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = b3
	m.StepsLeft = c - 1
	k = Fn3526(m, b+344, b1, F)
	a = m.M
	c = m.StepsLeft
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[41])) = k
	*(*int32)(unsafe.Add(a, uint32(k)+248)) = 1628
	*(*int32)(unsafe.Add(a, uint32(k)+236)) = 11250108
	b6 = 0
	base.MemoryFill(m, b+344, b6, int32(328))
	b7 = *(*int32)(unsafe.Add(a, _consts[29]))
	m.StepsLeft = c - 1
	b8 = m.T0[b7].(func(*base.Module, int32, int32, int32) int32)(m, 8439262, 18, 1)
	a = m.M
	c = m.StepsLeft
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	G = 0
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+580)) = 10147600
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = b8
	m.StepsLeft = c - 1
	o = Fn3526(m, b+344, k, G)
	a = m.M
	c = m.StepsLeft
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[42])) = o
	*(*int32)(unsafe.Add(a, uint32(o)+248)) = 1628
	*(*int32)(unsafe.Add(a, uint32(o)+236)) = 11250108
	cb = 0
	cc = *(*int32)(unsafe.Add(a, _consts[38]))
	base.MemoryFill(m, b+344, cb, int32(328))
	cd = *(*int32)(unsafe.Add(a, _consts[29]))
	m.StepsLeft = c - 1
	ce = m.T0[cd].(func(*base.Module, int32, int32, int32) int32)(m, 8439425, 10, 1)
	a = m.M
	c = m.StepsLeft
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	H = 0
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+580)) = 10147600
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = ce
	m.StepsLeft = c - 1
	p = Fn3526(m, b+344, cc, H)
	a = m.M
	c = m.StepsLeft
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[43])) = p
	*(*int32)(unsafe.Add(a, uint32(p)+248)) = 1628
	*(*int32)(unsafe.Add(a, uint32(p)+236)) = 11250108
	ch = 0
	ci = *(*int32)(unsafe.Add(a, _consts[38]))
	base.MemoryFill(m, b+344, ch, int32(328))
	cj = *(*int32)(unsafe.Add(a, _consts[29]))
	m.StepsLeft = c - 1
	ck = m.T0[cj].(func(*base.Module, int32, int32, int32) int32)(m, 8439526, 15, 1)
	a = m.M
	c = m.StepsLeft
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	I = 0
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+580)) = 10147600
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = ck
	m.StepsLeft = c - 1
	l = Fn3526(m, b+344, ci, I)
	a = m.M
	c = m.StepsLeft
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[44])) = l
	*(*int32)(unsafe.Add(a, uint32(l)+248)) = 1628
	*(*int32)(unsafe.Add(a, uint32(l)+236)) = 11250108
	cn = 0
	base.MemoryFill(m, b+344, cn, int32(328))
	co = *(*int32)(unsafe.Add(a, _consts[29]))
	m.StepsLeft = c - 1
	cp = m.T0[co].(func(*base.Module, int32, int32, int32) int32)(m, 8439308, 19, 1)
	a = m.M
	c = m.StepsLeft
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	J = 0
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+580)) = 10147600
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = cp
	m.StepsLeft = c - 1
	q = Fn3526(m, b+344, l, J)
	a = m.M
	c = m.StepsLeft
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[45])) = q
	*(*int32)(unsafe.Add(a, uint32(q)+248)) = 1628
	*(*int32)(unsafe.Add(a, uint32(q)+236)) = 11250108
	cs = 0
	ct = *(*int32)(unsafe.Add(a, _consts[38]))
	base.MemoryFill(m, b+344, cs, int32(328))
	cu = *(*int32)(unsafe.Add(a, _consts[29]))
	m.StepsLeft = c - 1
	cv = m.T0[cu].(func(*base.Module, int32, int32, int32) int32)(m, 8439405, 19, 1)
	a = m.M
	c = m.StepsLeft
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	K = 0
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+580)) = 10147600
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = cv
	m.StepsLeft = c - 1
	r = Fn3526(m, b+344, ct, K)
	a = m.M
	c = m.StepsLeft
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[46])) = r
	*(*int32)(unsafe.Add(a, uint32(r)+248)) = 1628
	*(*int32)(unsafe.Add(a, uint32(r)+236)) = 11250108
	cy = 0
	cz = *(*int32)(unsafe.Add(a, _consts[36]))
	base.MemoryFill(m, b+344, cy, int32(328))
	cA = *(*int32)(unsafe.Add(a, _consts[29]))
	m.StepsLeft = c - 1
	cB = m.T0[cA].(func(*base.Module, int32, int32, int32) int32)(m, 8451640, 25, 1)
	a = m.M
	c = m.StepsLeft
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	L = 0
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+580)) = 10147600
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = cB
	m.StepsLeft = c - 1
	s = Fn3526(m, b+344, cz, L)
	a = m.M
	c = m.StepsLeft
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[47])) = s
	*(*int32)(unsafe.Add(a, uint32(s)+248)) = 1628
	*(*int32)(unsafe.Add(a, uint32(s)+236)) = 11250108
	cE = 0
	base.MemoryFill(m, int32(11250240), cE, int32(328))
	cF = *(*int32)(unsafe.Add(a, _consts[29]))
	m.StepsLeft = c - 1
	cG = m.T0[cF].(func(*base.Module, int32, int32, int32) int32)(m, 8405863, 10, 1)
	a = m.M
	c = m.StepsLeft
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	N = 0
	*(*int32)(unsafe.Add(a, _consts[48])) = 10147600
	*(*int32)(unsafe.Add(a, _consts[49])) = cG
	*(*int32)(unsafe.Add(a, _consts[50])) = N
	base.MemoryFill(m, int32(11250568), N, int32(328))
	cI = *(*int32)(unsafe.Add(a, _consts[29]))
	m.StepsLeft = c - 1
	cJ = m.T0[cI].(func(*base.Module, int32, int32, int32) int32)(m, 8405850, 12, 1)
	a = m.M
	c = m.StepsLeft
	cK = m.ExcPending
	if cK == 0 {
		cL = 0
		*(*int32)(unsafe.Add(a, _consts[51])) = 10147600
		*(*int32)(unsafe.Add(a, _consts[52])) = cJ
		*(*int32)(unsafe.Add(a, _consts[53])) = cL
		m.G0 = b + 672
		m.StepsLeft = c
		return
	}
a:
	m.StepsLeft = c
	return
}
func Fn3456(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aD, cO, d, aE, cP, cQ, c, q, e, r, j, y, aF, k, aG, F int32
	var cR, z, cS, cT, cU, cV, cW, ag, G, aH, aI, aJ, cX, cY, aK, cZ int32
	var c0, c1, c2, aL, H, aM, aN, c3, c4, c5, aO, c6, c7, c8, aP, aQ int32
	var aR, aS, aT, aU, c9, da, aV, I, aW, db, aX, dc, dd, de, df, A int32
	var aY, dg, aZ, J, a0, dh, a1, a2, di, dj, a3, h, dk, l, dl, K int32
	var dm, L, dn, N, do, ah, s, a4, a5, a6, a7, ai, a8, a9, ba, aj int32
	var bb, bc, dp, B, bd, dq, dr, be, ds, dt, bf, bg, bh, bi, ak, bj int32
	var du, bk, al, dv, dw, dx, i, dy, t, dz, O, dA, P, dB, Q, dC int32
	var am, u, bl, bm, bn, bo, an, bp, bq, br, ao, bs, bt, dD, C, bu int32
	var dE, bv, dF, dG, bw, bx, by, bz, dH, bA, bB, dI, dJ, bC, R, S int32
	var bD, bE, dK, bF, bG, dL, dM, bH, dN, dO, dP, dQ, bI, bJ, dR, bK int32
	var bL, bM, bN, bO, dS, ap, bP, aq, bQ, bR, ar, as, dT, D, E, bS int32
	var dU, dV, bT, dW, dX, dY, dZ, d0, d1, bU, bV, bW, d2, bX, bY, bZ int32
	var b0, T, d3, b1, g, d4, d5, U, d6, b2, b3, at, au, b4, b5, d7 int32
	var d8, b6, V, b7, W, b8, d9, ea, b9, ca, eb, cb, cc, cd, ec, ed int32
	var ee, ef, ce, X, eg, eh, ei, cf, v, ej, cg, ch, n, ek, el, em int32
	var o, en, eo, ci, cj, av, aw, ck, cl, ep, eq, cm, Y, cn, Z, co int32
	var er, cp, es, cq, cr, et, eu, aa, cs, ax, ct, ev, cu, cv, ew, ex int32
	var ey, cw, cx, cy, ez, eA, eB, eC, cz, cA, eD, eE, ay, cB, eF, eG int32
	var cC, cD, eH, eI, f, w, eJ, x, eK, az, ab, aA, aB, aC, ac, cE int32
	var ad, ae, eL, eM, eN, eO, cF, cG, eP, cH, cI, cJ, eQ, eR, eS, eT int32
	var cK, af, eU, cL, eV, cM, p int32
	var eW, cN float64
	_, _, _, _, _, _ = ds, dF, eg, et, ez, eH
	aD = 0
	cO = m.G0
	d = cO - 112
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+104)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(l3)))
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if cP != 10 {
		c = l1
		goto I
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = cQ + 8
I:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(aE))))
	e = aD
	r = aE
	j = l1
	y = 0
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aF = 1
	k = r + aF
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if aG == 33 {
		e = aF
		r = k
		goto e
	}
	if aG != 47 {
		goto J
	}
	F = 1
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if cR != 7 {
		r = k
		j = c
		y = F
		goto e
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	cS = *(*int32)(unsafe.Add(a, uint32(z)))
	if uint32(cS) < 2 {
		r = k
		j = c
		y = F
		goto e
	}
	m.StepsLeft = b - 1
	cT = Fn5221(m, z)
	a = m.M
	b = m.StepsLeft
	cU = m.ExcPending
	if cU != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(c))) = cT
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(z)+4)))
	if cV&64 != 0 {
		r = k
		j = c
		y = F
		goto e
	}
	cW = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = cW + -1
	r = k
	j = c
	y = F
	goto e
J:
	ag = 8449676
	switch q + -97 {
	case 0:
		goto q
	case 1:
		goto K
	case 2, 4, 6, 8, 9, 10, 12, 16, 19, 20, 21, 22, 23, 24:
		f = ag
		goto c
	case 3:
		goto L
	case 5:
		goto r
	case 7:
		goto s
	case 11:
		goto M
	case 13:
		goto N
	case 14:
		goto O
	case 15:
		goto P
	case 17:
		goto Q
	case 18:
		goto R
	case 25:
		goto S
	default:
	}
	switch q + -65 {
	case 0:
		goto q
	case 1, 3, 4, 6:
		f = ag
		goto c
	case 2:
		goto T
	case 5:
		goto r
	case 7:
		goto s
	default:
	}
	switch q + -79 {
	case 0:
		goto U
	case 1:
		goto V
	default:
		f = ag
	case 4:
		goto W
	}
c:
	w = -1
	eJ = *(*int32)(unsafe.Add(a, _consts[54]))
	if eJ != 0 {
		p = w
		goto d
	}
	if l4&2 != 0 {
		goto X
	}
	x = *(*int32)(unsafe.Add(a, uint32(d)+104))
	eK = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if eK != 0 {
		goto Y
	}
	if x == 0 {
		p = w
		goto d
	}
Y:
	if x == 0 {
		goto Z
	}
	az = int32(*(*uint8)(unsafe.Add(a, _consts[55])))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if ab == 0 {
		ad = az
		ae = ab
		goto l
	}
	if ab != az&255 {
		ad = az
		ae = ab
		goto l
	}
	aA = x + 1
	aB = 8422046
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(aA))))
	if ac == 0 {
		ad = aC
		ae = ac
		goto l
	}
	cE = 1
	if ac == aC&255 {
		aA = aA + cE
		aB = aB + cE
		goto aa
	}
	ad = aC
	ae = ac
l:
	if ae-ad&255 != 0 {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = x
	m.StepsLeft = b - 1
	Fn3433(m, l0, 8435481, d)
	a = m.M
	b = m.StepsLeft
	eL = m.ExcPending
	if eL != 0 {
		goto b
	}
ac:
	eN = *(*int32)(unsafe.Add(a, uint32(d)+104))
	m.StepsLeft = b - 1
	Fn5416(m, eN)
	a = m.M
	b = m.StepsLeft
	eO = m.ExcPending
	if eO != 0 {
		goto b
	}
	p = w
d:
	m.G0 = d + 112
	m.StepsLeft = b
	return p
b:
	m.StepsLeft = b
	return 0
a:
	*(*int32)(unsafe.Add(a, uint32(l3))) = k
	p = 0
	goto d
t:
	*(*int32)(unsafe.Add(a, uint32(d3))) = cM
	goto a
m:
	cM = c
	goto t
u:
	eF = *(*int32)(unsafe.Add(a, uint32(n)+4))
	eG = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = eG + 16
	cC = 8581403
	if e&1 != 0 {
		goto ad
	}
	cD = cC
ae:
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = cD
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = eF + 16
	m.StepsLeft = b - 1
	eH = Fn5312(m, d+104, 0, 8457958, d+80)
	a = m.M
	b = m.StepsLeft
	eI = m.ExcPending
	if eI != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = 0
	f = cC
	goto c
af:
	if e&1 != 0 {
		goto ag
	}
	cB = 8472906
ah:
	f = cB
	goto c
S:
	cA = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = cA + 4
	eD = *(*int32)(unsafe.Add(a, uint32(cA)))
	if e&1 == 0 {
		ay = j
		goto v
	}
	eE = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if eE != 1 {
		ay = j
		goto v
	}
	ay = 0
v:
	*(*int32)(unsafe.Add(a, uint32(eD))) = ay
	goto a
r:
	aa = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = aa + 4
	cs = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = aa + 8
	ax = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	ct = 0
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = ct
	if e&1 == ct {
		goto w
	}
	ev = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if ev != 1 {
		goto w
	}
	cu = 0
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu
	*(*int32)(unsafe.Add(a, uint32(ax))) = cu
	goto a
T:
	cf = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = cf + 4
	v = *(*int32)(unsafe.Add(a, uint32(cf)))
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	cg = ej & 255
	ch = 1
	if e&base.B2i32(cg == ch) != ch {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = 0
	goto a
U:
	T = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = T + 4
	d3 = *(*int32)(unsafe.Add(a, uint32(T)))
	b1 = 8
	*(*int32)(unsafe.Add(a, uint32(l2))) = T + b1
	g = *(*int32)(unsafe.Add(a, uint32(T)+4))
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if d4 != b1 {
		goto aj
	}
	if g == 0 {
		goto m
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(c)))
	U = *(*int32)(unsafe.Add(a, uint32(d5)+16))
	if U == g {
		goto m
	}
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	if d6&1 == 0 {
		goto ak
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(U)+268))
	if b2 != 0 {
		goto al
	}
	b8 = 0
am:
	if b8 != 0 {
		goto m
	}
aj:
	if e&1 == 0 {
		goto an
	}
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if d9 == 1 {
		cM = 0
		goto t
	}
	if g != 0 {
		goto ao
	}
	f = 8408555
	goto c
O:
	bW = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = bW + 4
	d2 = *(*int32)(unsafe.Add(a, uint32(bW)))
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if bX == 8 {
		bZ = c
		goto ap
	}
	bY = 1
	if (e^-1|base.B2i32(bX != bY))&bY != 0 {
		goto aq
	}
	bZ = 0
ap:
	*(*int32)(unsafe.Add(a, uint32(d2))) = bZ
	goto a
s:
	bR = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = bR + 4
	ar = *(*int32)(unsafe.Add(a, uint32(bR)))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if as != 7 {
		goto ar
	}
	dT = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = dT
	goto a
q:
	bO = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = bO + 4
	dS = *(*int32)(unsafe.Add(a, uint32(bO)))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if ap == 7 {
		aq = c
		goto x
	}
	if q != 65 {
		goto as
	}
	if ap == 8 {
		aq = c
		goto x
	}
as:
	bP = 1
	if (e^-1|base.B2i32(ap != bP))&bP != 0 {
		goto at
	}
	aq = 0
x:
	*(*int32)(unsafe.Add(a, uint32(dS))) = aq
	goto a
Q:
	bJ = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = bJ + 4
	dR = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if bK == 9 {
		bM = c
		goto au
	}
	bL = 1
	if (e^-1|base.B2i32(bK != bL))&bL != 0 {
		goto av
	}
	bM = 0
au:
	*(*int32)(unsafe.Add(a, uint32(dR))) = bM
	goto a
K:
	R = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = R + 4
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	bD = 0
	if e&1 == bD {
		bF = bD
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = R + 8
	bE = *(*int32)(unsafe.Add(a, uint32(R)+4))
	dK = 0
	*(*uint8)(unsafe.Add(a, uint32(bE))) = uint8(dK)
	bF = bE
aw:
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch bG + -2 {
	case 0:
		goto ax
	case 1:
		goto ay
	default:
	}
	bH = 1
	if (e^-1|base.B2i32(bG != bH))&bH != 0 {
		goto az
	}
	dN = 1
	*(*uint8)(unsafe.Add(a, uint32(bF))) = uint8(dN)
	dO = 0
	*(*uint8)(unsafe.Add(a, uint32(S))) = uint8(dO)
	goto a
W:
	bx = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = bx + 4
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if bz != 6 {
		goto aA
	}
	dH = *(*int32)(unsafe.Add(a, uint32(c)))
	bB = dH
aB:
	*(*int32)(unsafe.Add(a, uint32(by))) = bB
	goto a
V:
	bi = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = bi + 4
	ak = *(*int32)(unsafe.Add(a, uint32(bi)))
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if bj != 6 {
		goto aC
	}
	du = *(*int32)(unsafe.Add(a, uint32(c)))
	al = du
aD:
	*(*int32)(unsafe.Add(a, uint32(ak))) = al
	i = al
aE:
	if i == 0 {
		goto a
	}
	dy = *(*int32)(unsafe.Add(a, uint32(i)+12))
	t = i + 16
	if t&3 == 0 {
		u = t
		goto f
	}
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if dz != 0 {
		goto aF
	}
	bu = t - t
aG:
	if dy == bu {
		goto a
	}
aH:
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if dE != 6 {
		goto aI
	}
	bv = 0
	m.StepsLeft = b - 1
	dF = Fn5312(m, d+104, bv, 8422045, bv)
	a = m.M
	b = m.StepsLeft
	dG = m.ExcPending
	if dG != 0 {
		goto b
	}
	f = 8581403
	goto c
P:
	J = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = J + 4
	a0 = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = J + 8
	dh = *(*int32)(unsafe.Add(a, uint32(J)+4))
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if a1 == 6 {
		a3 = c
		goto aJ
	}
	if e&base.B2i32(a1 == 1) != 0 {
		goto y
	}
	a2 = d + 108
	m.StepsLeft = b - 1
	di = Fn3453(m, c, a2, l0)
	a = m.M
	b = m.StepsLeft
	dj = m.ExcPending
	if dj != 0 {
		goto b
	}
	if di == 0 {
		goto z
	}
	a3 = a2
aJ:
	h = *(*int32)(unsafe.Add(a, uint32(a3)))
	if h == 0 {
		goto y
	}
	dk = *(*int32)(unsafe.Add(a, uint32(h)+12))
	l = h + 16
	if l&3 == 0 {
		s = l
		goto g
	}
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if dl != 0 {
		goto aK
	}
	bd = l - l
aL:
	if dk != bd {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = l
	dq = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bh = dq
aM:
	*(*int32)(unsafe.Add(a, uint32(dh))) = bh
	goto a
R:
	I = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = I + 4
	aW = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = I + 8
	db = *(*int32)(unsafe.Add(a, uint32(I)+4))
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if aX != 6 {
		goto aN
	}
	dc = *(*int32)(unsafe.Add(a, uint32(c)))
	A = dc
A:
	if e&base.B2i32(A == 0) != 1 {
		goto aO
	}
	aY = 0
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY
	aZ = aY
aP:
	*(*int32)(unsafe.Add(a, uint32(db))) = aZ
	goto a
N:
	aP = *(*int32)(unsafe.Add(a, uint32(l2)))
	aQ = 4
	*(*int32)(unsafe.Add(a, uint32(l2))) = aP + aQ
	aR = *(*int32)(unsafe.Add(a, uint32(aP)))
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if aS&254 != aQ {
		goto aQ
	}
	aU = c
aR:
	*(*int32)(unsafe.Add(a, uint32(aR))) = aU
	goto a
L:
	H = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = H + 4
	aM = *(*int32)(unsafe.Add(a, uint32(H)))
	if e&1 == 0 {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = H + 8
	aN = *(*int32)(unsafe.Add(a, uint32(H)+4))
	c3 = 0
	*(*uint8)(unsafe.Add(a, uint32(aN))) = uint8(c3)
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch c4 + -1 {
	case 0:
		goto aT
	default:
		aO = 8410727
	case 4:
		goto B
	}
aU:
	m.StepsLeft = b - 1
	c6 = Fn3449(m, c, aM, l0)
	a = m.M
	b = m.StepsLeft
	c7 = m.ExcPending
	if c7 != 0 {
		goto b
	}
	if c6 != 0 {
		goto a
	}
	f = aO
	goto c
M:
	G = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = G + 4
	aH = *(*int32)(unsafe.Add(a, uint32(G)))
	if e&1 == 0 {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = G + 8
	aI = 0
	aJ = *(*int32)(unsafe.Add(a, uint32(G)+4))
	*(*uint8)(unsafe.Add(a, uint32(aJ))) = uint8(aI)
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch cX + -1 {
	case 0:
		goto aW
	default:
		aK = 8403141
	case 3:
		goto C
	}
aX:
	m.StepsLeft = b - 1
	cZ = Fn3446(m, c, aH, l0)
	a = m.M
	b = m.StepsLeft
	c0 = m.ExcPending
	if c0 != 0 {
		goto b
	}
	if cZ != 0 {
		goto a
	}
	f = aK
	goto c
D:
	*(*int32)(unsafe.Add(a, uint32(aH))) = aL
	goto a
aW:
	c2 = 1
	*(*uint8)(unsafe.Add(a, uint32(aJ))) = uint8(c2)
	aL = aI
	goto D
C:
	c1 = *(*int32)(unsafe.Add(a, uint32(c)))
	aL = c1
	goto D
aV:
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if cY == 4 {
		goto C
	}
	aK = 8403215
	goto aX
E:
	*(*float64)(unsafe.Add(a, uint32(aM))) = cN
	goto a
aT:
	c8 = 1
	*(*uint8)(unsafe.Add(a, uint32(aN))) = uint8(c8)
	cN = float64(0)
	goto E
B:
	eW = *(*float64)(unsafe.Add(a, uint32(c)))
	cN = eW
	goto E
aS:
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if c5 == 5 {
		goto B
	}
	aO = 8410742
	goto aU
aY:
	m.StepsLeft = b - 1
	c9 = Fn3450(m, c, aR, l0)
	a = m.M
	b = m.StepsLeft
	da = m.ExcPending
	if da != 0 {
		goto b
	}
	if c9 != 0 {
		goto a
	}
	if e&1 != 0 {
		goto aZ
	}
	aV = 8410691
a0:
	f = aV
	goto c
aQ:
	aT = 1
	if (e^-1|base.B2i32(aS != aT))&aT != 0 {
		goto aY
	}
	aU = 0
	goto aR
aZ:
	aV = 8463738
	goto a0
aN:
	if e&base.B2i32(aX == 1) != 0 {
		A = 0
		goto A
	}
	m.StepsLeft = b - 1
	dd = Fn3453(m, c, d+108, l0)
	a = m.M
	b = m.StepsLeft
	de = m.ExcPending
	if de != 0 {
		goto b
	}
	if dd == 0 {
		goto af
	}
	df = *(*int32)(unsafe.Add(a, uint32(d)+108))
	A = df
	goto A
aO:
	*(*int32)(unsafe.Add(a, uint32(aW))) = A + 16
	dg = *(*int32)(unsafe.Add(a, uint32(A)+12))
	aZ = dg
	goto aP
y:
	bg = 0
	*(*int32)(unsafe.Add(a, uint32(a0))) = bg
	bh = bg
	goto aM
z:
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if dr != 6 {
		goto a1
	}
	be = 0
	m.StepsLeft = b - 1
	ds = Fn5312(m, d+104, be, 8422045, be)
	a = m.M
	b = m.StepsLeft
	dt = m.ExcPending
	if dt != 0 {
		goto b
	}
	f = 8581403
	goto c
h:
	bd = B - l
	goto aL
g:
	a4 = s + -5
	a5 = s + -4
a2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a6 = 4
	a7 = a4 + a6
	ai = a5 + a6
	a8 = *(*int32)(unsafe.Add(a, uint32(ai)))
	a9 = -2139062144
	if (16843008-a8|a8)&a9 == a9 {
		a4 = a7
		a5 = ai
		goto a2
	}
	ba = a7
	aj = ai
a3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bb = 1
	bc = ba + bb
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	if dp != 0 {
		ba = bc
		aj = aj + bb
		goto a3
	}
	B = bc
	goto h
aK:
	K = h + 17
	if K&3 == 0 {
		s = K
		goto g
	}
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if dm == 0 {
		B = K
		goto h
	}
	L = h + 18
	if L&3 == 0 {
		s = L
		goto g
	}
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if dn == 0 {
		B = L
		goto h
	}
	N = h + 19
	if N&3 == 0 {
		s = N
		goto g
	}
	do = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if do == 0 {
		B = N
		goto h
	}
	ah = h + 20
	if ah&3 != 0 {
		B = ah
		goto h
	}
	s = ah
	goto g
a1:
	if e&1 != 0 {
		goto a4
	}
	bf = 8472906
a5:
	f = bf
	goto c
a4:
	bf = 8471793
	goto a5
a6:
	m.StepsLeft = b - 1
	dv = Fn3453(m, c, ak, l0)
	a = m.M
	b = m.StepsLeft
	dw = m.ExcPending
	if dw != 0 {
		goto b
	}
	if dv == 0 {
		goto aH
	}
	dx = *(*int32)(unsafe.Add(a, uint32(ak)))
	i = dx
	goto aE
aC:
	bk = 1
	if (e^-1|base.B2i32(bj != bk))&bk != 0 {
		goto a6
	}
	al = 0
	goto aD
i:
	bu = C - t
	goto aG
f:
	bl = u + -5
	bm = u + -4
a7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bn = 4
	bo = bl + bn
	an = bm + bn
	bp = *(*int32)(unsafe.Add(a, uint32(an)))
	bq = -2139062144
	if (16843008-bp|bp)&bq == bq {
		bl = bo
		bm = an
		goto a7
	}
	br = bo
	ao = an
a8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bs = 1
	bt = br + bs
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	if dD != 0 {
		br = bt
		ao = ao + bs
		goto a8
	}
	C = bt
	goto i
aF:
	O = i + 17
	if O&3 == 0 {
		u = O
		goto f
	}
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if dA == 0 {
		C = O
		goto i
	}
	P = i + 18
	if P&3 == 0 {
		u = P
		goto f
	}
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if dB == 0 {
		C = P
		goto i
	}
	Q = i + 19
	if Q&3 == 0 {
		u = Q
		goto f
	}
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if dC == 0 {
		C = Q
		goto i
	}
	am = i + 20
	if am&3 != 0 {
		C = am
		goto i
	}
	u = am
	goto f
aI:
	if e&1 != 0 {
		goto a9
	}
	bw = 8472906
ba:
	f = bw
	goto c
a9:
	bw = 8471793
	goto ba
bb:
	m.StepsLeft = b - 1
	dI = Fn3453(m, c, by, l0)
	a = m.M
	b = m.StepsLeft
	dJ = m.ExcPending
	if dJ != 0 {
		goto b
	}
	if dI != 0 {
		goto a
	}
	if e&1 != 0 {
		goto bc
	}
	bC = 8472906
bd:
	f = bC
	goto c
aA:
	bA = 1
	if (e^-1|base.B2i32(bz != bA))&bA != 0 {
		goto bb
	}
	bB = 0
	goto aB
bc:
	bC = 8471793
	goto bd
ax:
	dM = 0
	*(*uint8)(unsafe.Add(a, uint32(S))) = uint8(dM)
	goto a
ay:
	dL = 1
	*(*uint8)(unsafe.Add(a, uint32(S))) = uint8(dL)
	goto a
az:
	m.StepsLeft = b - 1
	dP = Fn3443(m, c, S, l0)
	a = m.M
	b = m.StepsLeft
	dQ = m.ExcPending
	if dQ != 0 {
		goto b
	}
	if dP != 0 {
		goto a
	}
	if e&1 != 0 {
		goto be
	}
	bI = 8463449
bf:
	f = bI
	goto c
be:
	bI = 8463385
	goto bf
av:
	if e&1 != 0 {
		goto bg
	}
	bN = 8493378
bh:
	f = bN
	goto c
bg:
	bN = 8464013
	goto bh
at:
	if e&1 != 0 {
		goto bi
	}
	bQ = 8394175
bj:
	f = bQ
	goto c
bi:
	bQ = 8393621
	goto bj
ar:
	if q != 72 {
		goto F
	}
	if as != 8 {
		goto F
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	if y&1 == 0 {
		goto n
	}
	E = *(*int32)(unsafe.Add(a, uint32(D)+24))
	if E == 0 {
		goto n
	}
	bS = *(*int32)(unsafe.Add(a, uint32(E)))
	if uint32(bS) < 2 {
		goto n
	}
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(E)+4)))
	if dU&64 != 0 {
		bT = E
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = bS + -1
	dV = *(*int32)(unsafe.Add(a, uint32(D)+24))
	bT = dV
bk:
	m.StepsLeft = b - 1
	dW = Fn5221(m, bT)
	a = m.M
	b = m.StepsLeft
	dX = m.ExcPending
	if dX != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(D)+24)) = dW
n:
	dY = *(*int32)(unsafe.Add(a, uint32(D)+20))
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)+56))
	m.StepsLeft = b - 1
	d0 = m.T0[dZ].(func(*base.Module, int32) int32)(m, D)
	a = m.M
	b = m.StepsLeft
	d1 = m.ExcPending
	if d1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = d0
	goto a
F:
	bU = 1
	if (e^-1|base.B2i32(as != bU))&bU == 0 {
		*(*int32)(unsafe.Add(a, uint32(ar))) = 0
		goto a
	}
	if e&1 != 0 {
		goto bl
	}
	bV = 8394175
bm:
	f = bV
	goto c
bl:
	bV = 8393621
	goto bm
aq:
	if e&1 != 0 {
		goto bn
	}
	b0 = 8409709
bo:
	f = b0
	goto c
bn:
	b0 = 8408555
	goto bo
j:
	b8 = W
	goto am
ak:
	b6 = U
bp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	V = *(*int32)(unsafe.Add(a, uint32(b6)+8))
	b7 = base.B2i32(V == g)
	if V == g {
		W = b7
		goto j
	}
	if V != 0 {
		b6 = V
		goto bp
	}
	W = b7
	goto j
al:
	b3 = b2 + 1
	at = 0
bq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	au = b3 + -1
	b4 = 0
	b5 = base.B2i32(au != b4)
	if au == b4 {
		W = b5
		goto j
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(U)+284))
	d8 = *(*int32)(unsafe.Add(a, uint32(d7+at)))
	if d8 != g {
		b3 = au
		at = at + 4
		goto bq
	}
	W = b5
	goto j
br:
	ei = *(*int32)(unsafe.Add(a, uint32(g)+4))
	f = ei + 16
	goto c
ao:
	ea = *(*int32)(unsafe.Add(a, uint32(g)+4))
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if b9 != 10 {
		cb = c
		cc = b9
		goto bs
	}
	ca = *(*int32)(unsafe.Add(a, uint32(c)))
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(ca)+16)))
	cb = ca + 8
	cc = eb
bs:
	cd = cc & 255
	switch cd {
	case 0:
		ce = 8464064
		goto G
	default:
	case 2:
		goto bt
	case 3:
		goto bu
	case 8:
		goto bv
	}
	m.StepsLeft = b - 1
	ef = Fn3416(m, cd)
	a = m.M
	b = m.StepsLeft
	X = ef
o:
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = X
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = ea + 16
	m.StepsLeft = b - 1
	eg = Fn5312(m, d+104, 0, 8458046, d+48)
	a = m.M
	b = m.StepsLeft
	eh = m.ExcPending
	if eh != 0 {
		goto b
	}
	f = 8581403
	goto c
an:
	if g != 0 {
		goto br
	}
	f = 8409709
	goto c
G:
	X = ce
	goto o
bu:
	ce = 8477836
	goto G
bt:
	X = 8481809
	goto o
bv:
	ec = *(*int32)(unsafe.Add(a, uint32(cb)))
	ed = *(*int32)(unsafe.Add(a, uint32(ec)+16))
	ee = *(*int32)(unsafe.Add(a, uint32(ed)+4))
	X = ee + 16
	goto o
ai:
	n = *(*int32)(unsafe.Add(a, uint32(v)))
	if cg == 6 {
		goto bw
	}
	m.StepsLeft = b - 1
	ek = Fn5117(m, c)
	a = m.M
	b = m.StepsLeft
	el = m.ExcPending
	if el != 0 {
		goto b
	}
	if ek == 0 {
		*(*int32)(unsafe.Add(a, uint32(v))) = 0
		f = 8581403
		goto c
	}
bw:
	em = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	o = Fn4823(m, em)
	a = m.M
	b = m.StepsLeft
	en = m.ExcPending
	if en != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = o
	if n == 0 {
		cp = o
		goto bx
	}
	if o == 0 {
		goto u
	}
	if o == n {
		goto a
	}
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(n)+16)))
	if eo&1 == 0 {
		goto by
	}
	ci = *(*int32)(unsafe.Add(a, uint32(o)+268))
	if ci != 0 {
		goto bz
	}
	co = 0
bA:
	if co == 0 {
		goto u
	}
	er = *(*int32)(unsafe.Add(a, uint32(v)))
	cp = er
bx:
	if cp != 0 {
		goto a
	}
	es = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = es + 16
	cq = 8581403
	if e&1 != 0 {
		goto bB
	}
	cr = cq
bC:
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = cr
	m.StepsLeft = b - 1
	et = Fn5312(m, d+104, 0, 8458007, d+64)
	a = m.M
	b = m.StepsLeft
	eu = m.ExcPending
	if eu != 0 {
		goto b
	}
	f = cq
	goto c
k:
	co = Z
	goto bA
by:
	cm = o
bD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Y = *(*int32)(unsafe.Add(a, uint32(cm)+8))
	cn = base.B2i32(Y == n)
	if Y == n {
		Z = cn
		goto k
	}
	if Y != 0 {
		cm = Y
		goto bD
	}
	Z = cn
	goto k
bz:
	cj = ci + 1
	av = 0
bE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aw = cj + -1
	ck = 0
	cl = base.B2i32(aw != ck)
	if aw == ck {
		Z = cl
		goto k
	}
	ep = *(*int32)(unsafe.Add(a, uint32(o)+284))
	eq = *(*int32)(unsafe.Add(a, uint32(ep+av)))
	if eq != n {
		cj = aw
		av = av + 4
		goto bE
	}
	Z = cl
	goto k
bB:
	cr = 8464060
	goto bC
w:
	cv = 0
	m.StepsLeft = b - 1
	ew = Fn3457(m, c, cv, cs, ax, cv, d+108)
	a = m.M
	b = m.StepsLeft
	ex = m.ExcPending
	if ex != 0 {
		goto b
	}
	if ew != 0 {
		goto bF
	}
	if q != 102 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn3458(m, ax)
	a = m.M
	b = m.StepsLeft
	ey = m.ExcPending
	if ey != 0 {
		goto b
	}
	goto a
bF:
	cw = *(*int32)(unsafe.Add(a, uint32(d)+108))
	if cw == 0 {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(d)+100)) = cw
	cx = 8581403
	if e&1 != 0 {
		goto bH
	}
	cy = cx
bI:
	*(*int32)(unsafe.Add(a, uint32(d)+96)) = cy
	m.StepsLeft = b - 1
	ez = Fn5312(m, d+104, 0, 8435067, d+96)
	a = m.M
	b = m.StepsLeft
	eA = m.ExcPending
	if eA != 0 {
		goto b
	}
	eB = *(*int32)(unsafe.Add(a, uint32(d)+108))
	m.StepsLeft = b - 1
	Fn5416(m, eB)
	a = m.M
	b = m.StepsLeft
	eC = m.ExcPending
	if eC != 0 {
		goto b
	}
	f = cx
	goto c
bG:
	if e&1 != 0 {
		goto bJ
	}
	cz = 8467558
bK:
	f = cz
	goto c
bH:
	cy = 8464060
	goto bI
bJ:
	cz = 8463980
	goto bK
ag:
	cB = 8471793
	goto ah
ad:
	cD = 8464060
	goto ae
X:
	cL = *(*int32)(unsafe.Add(a, uint32(d)+104))
	if cL == 0 {
		p = w
		goto d
	}
	m.StepsLeft = b - 1
	Fn5416(m, cL)
	a = m.M
	b = m.StepsLeft
	eV = m.ExcPending
	if eV != 0 {
		goto b
	}
	p = w
	goto d
Z:
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if cF != 10 {
		cH = l1
		cI = cF
		goto bL
	}
	cG = *(*int32)(unsafe.Add(a, uint32(l1)))
	eP = int32(*(*uint8)(unsafe.Add(a, uint32(cG)+16)))
	cH = cG + 8
	cI = eP
bL:
	cJ = cI & 255
	switch cJ {
	case 0:
		cK = 8464064
		goto H
	default:
	case 2:
		goto bM
	case 3:
		goto bN
	case 8:
		goto bO
	}
	m.StepsLeft = b - 1
	eT = Fn3416(m, cJ)
	a = m.M
	b = m.StepsLeft
	af = eT
p:
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = af
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = f
	m.StepsLeft = b - 1
	Fn3432(m, l0, 8458123, d+32)
	a = m.M
	b = m.StepsLeft
	eU = m.ExcPending
	if eU != 0 {
		goto b
	}
	p = w
	goto d
ab:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = x
	m.StepsLeft = b - 1
	Fn3432(m, l0, 8435481, d+16)
	a = m.M
	b = m.StepsLeft
	eM = m.ExcPending
	if eM != 0 {
		goto b
	}
	goto ac
H:
	af = cK
	goto p
bN:
	cK = 8477836
	goto H
bM:
	af = 8481809
	goto p
bO:
	eQ = *(*int32)(unsafe.Add(a, uint32(cH)))
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)+16))
	eS = *(*int32)(unsafe.Add(a, uint32(eR)+4))
	af = eS + 16
	goto p
}
func Fn3535(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ef, eg, c, d, l, e, r, eh, aF, bF, bG, bH, x, ei, aG, ej int32
	var ek, p, el, em, en, bI, eo, bJ, ep, bK, bL, V, eq, er, y, H int32
	var aH, es, et, eu, bM, ev, bN, ew, bO, bP, W, ex, ey, z, ez, eA int32
	var bQ, bR, eB, aI, X, eC, eD, bS, bT, eE, aJ, bU, eF, eG, bV, eH int32
	var aK, bW, bX, eI, aL, eJ, eK, eL, eM, bY, eN, bZ, b0, b1, eO, b2 int32
	var aM, eP, eQ, eR, eS, aN, eT, eU, eV, aO, eW, eX, q, aP, f, aQ int32
	var eY, eZ, Y, e0, e1, b3, u, b4, e2, e3, b5, b6, b7, b8, e4, b9 int32
	var Z, ca, e5, e6, e7, cb, e8, cc, e9, fa, fb, cd, aR, fc, fd, ce int32
	var v, cf, cg, aS, ch, ci, cj, aa, ck, fe, ff, fg, cl, fh, cm, cn int32
	var fi, ab, co, A, B, cp, aT, cq, cr, fj, aU, aV, fk, aW, fl, fm int32
	var aX, aY, cs, fn, j, ct, fo, fp, o, fq, fr, cu, fs, ft, cv, aZ int32
	var C, ac, fu, fv, a0, fw, fx, fy, w, ad, fz, cw, cx, a1, a2, cy int32
	var cz, fA, fB, cA, ae, cB, af, cC, I, fC, cD, cE, a3, a4, cF, cG int32
	var fD, fE, cH, ag, cI, ah, cJ, cK, J, fF, fG, fH, fI, a5, fJ, fK int32
	var cL, fL, fM, fN, cM, fO, fP, fQ, fR, cN, fS, D, fT, cO, cP, a6 int32
	var a7, cQ, cR, fU, fV, cS, ai, cT, aj, cU, fW, fX, fY, cV, cW, fZ int32
	var f0, f1, f2, cX, f3, f4, K, L, f5, cY, cZ, f6, c0, n, g, f7 int32
	var f8, c1, f9, a8, a9, c2, c3, c4, c5, c6, c7, c8, c9, ga, gb, ba int32
	var bb, gc, da, bc, db, ak, al, gd, dc, ge, gf, dd, bd, de, be, bf int32
	var bg, gg, gh, df, s, am, gi, dg, dh, bh, bi, di, dj, gj, gk, dk int32
	var an, dl, ao, dm, dn, do, gl, gm, bj, bk, gn, dp, bl, dq, ap, aq int32
	var gp, dr, gq, gr, ds, bm, dt, bn, bo, bp, gs, gt, ar, bq, du, br int32
	var gu, gv, gw, as, dv, dw, gx, N, dx, dy, gy, bs, at, O, dz, gz int32
	var bt, gA, P, dA, gB, gC, gD, gE, gF, gG, Q, gH, gI, E, gJ, dB int32
	var dC, bu, bv, dD, dE, gK, gL, dF, au, dG, av, dH, gM, bw, gN, dI int32
	var gO, gP, gQ, gR, aw, gS, ax, gT, F, ay, gU, gV, bx, gW, gX, gY int32
	var G, az, R, gZ, dJ, dK, by, bz, dL, dM, g0, g1, dN, aA, dO, aB int32
	var dP, dQ, t, dR, bA, S, aC, g2, g3, dS, dT, g4, g5, g6, g7, g8 int32
	var dU, dV, g9, ha, aD, bB, dW, hb, T, dX, dY, hc, bC, aE, U, dZ int32
	var hd, bD, he, d0, hf, hg, d1, d2, d3, hh, hi, hj, hk, d4, d5, hl int32
	var hm, hn, d6, ho, bE, d7, hp, hq, d8, hr, hs, h, ht, hu, d9, hv int32
	var hw, hx, ea, hy, eb, hz, ec, hA, k, ed, hB, i int32
	var ee int64
	_, _, _, _, _, _, _, _, _ = fO, fZ, ga, gl, g4, g9, hl, hp, hr
	ef = 0
	eg = m.G0
	c = eg - 144
	m.G0 = c
	*(*uint8)(unsafe.Add(a, uint32(c)+119)) = uint8(ef)
	if l4 != 0 {
		goto ak
	}
	d = c + 120
al:
	if l5 == 0 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = 0
am:
	ee = 0
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = ee
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = ee
	l = d + 12
	e = d + 4
	r = l0
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eh = int32(*(*uint8)(unsafe.Add(a, uint32(r)+8)))
	switch eh + -6 {
	case 0:
		goto ao
	case 1:
		goto ap
	case 2:
		goto aq
	default:
	case 4:
		goto ar
	}
	aO = 0
	if l5 == aO {
		i = aO
		goto b
	}
	m.StepsLeft = b - 1
	eW = Fn5425(m, 8459021)
	a = m.M
	b = m.StepsLeft
	eX = m.ExcPending
	if eX != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = eW
	i = aO
b:
	m.G0 = c + 144
	m.StepsLeft = b
	return i
ak:
	d = l4
	goto al
B:
	m.StepsLeft = b - 1
	Fn3458(m, d)
	a = m.M
	b = m.StepsLeft
	hB = m.ExcPending
	if hB != 0 {
		goto a
	}
	i = ed
	goto b
p:
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+143)) = uint8(aP)
	if f != 0 {
		goto C
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(q)))
	eY = int32(*(*uint8)(unsafe.Add(a, uint32(aQ)+16)))
	if eY != 92 {
		goto as
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(aQ)+12))
	Y = (eZ + 23) & -8
	if uint32(Y) < 32769 {
		goto at
	}
	m.StepsLeft = b - 1
	e0 = Fn5415(m, Y)
	a = m.M
	b = m.StepsLeft
	e1 = m.ExcPending
	if e1 != 0 {
		goto a
	}
	u = e0
au:
	b4 = 0
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = b4
	*(*int64)(unsafe.Add(a, uint32(u))) = 94489280513
	e2 = *(*int32)(unsafe.Add(a, uint32(q)))
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)+12))
	b5 = -1
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = e3 + b5
	b6 = u + 16
	b7 = *(*int32)(unsafe.Add(a, uint32(q)))
	b8 = b7 + 17
	e4 = *(*int32)(unsafe.Add(a, uint32(b7)+12))
	b9 = e4 + b5
	Z = b4
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ca = b8 + Z
	if uint32(b8+b9) <= uint32(ca) {
		goto aw
	}
	e5 = int32(*(*uint8)(unsafe.Add(a, uint32(ca))))
	e6 = int32(*(*uint8)(unsafe.Add(a, uint32(e5)+uint32(_consts[12]))))
	*(*uint8)(unsafe.Add(a, uint32(b6+Z))) = uint8(e6)
	Z = Z + 1
	goto av
ar:
	eV = *(*int32)(unsafe.Add(a, uint32(r)))
	r = eV + 8
	goto an
aq:
	b1 = *(*int32)(unsafe.Add(a, uint32(r)))
	eO = *(*int32)(unsafe.Add(a, uint32(b1)+20))
	b2 = *(*int32)(unsafe.Add(a, uint32(eO)+84))
	if b2 == 0 {
		goto D
	}
	aM = 1
	m.StepsLeft = b - 1
	eP = m.T0[b2].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, b1, e, d, l, aM)
	a = m.M
	b = m.StepsLeft
	eQ = m.ExcPending
	if eQ != 0 {
		goto a
	}
	if eP != 0 {
		goto D
	}
	eR = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = eR
	eS = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = eS
	if d == c+120 {
		ed = aM
		goto B
	}
	i = aM
	goto b
ap:
	x = *(*int32)(unsafe.Add(a, uint32(r)))
	ei = *(*int32)(unsafe.Add(a, uint32(x)+24))
	if ei == 2 {
		goto ax
	}
	aG = 0
	if l5 == aG {
		i = aG
		goto b
	}
	m.StepsLeft = b - 1
	ej = Fn5425(m, 8418078)
	a = m.M
	b = m.StepsLeft
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = ej
	i = aG
	goto b
ao:
	aF = 0
	if l1 == aF {
		bG = aF
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = l1
	bF = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(e))) = bF
	bG = bF
ay:
	bH = 1
	if l3&bH == 0 {
		q = r
		aP = aF
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bG
	i = bH
	goto b
ax:
	p = 0
	el = int32(*(*uint8)(unsafe.Add(a, uint32(x)+8)))
	if el&4 == p {
		goto az
	}
	em = *(*int32)(unsafe.Add(a, uint32(x)+20))
	if uint32(em) <= uint32(p) {
		goto E
	}
	en = *(*int32)(unsafe.Add(a, uint32(x)+16))
	bI = en + 0
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(bI)+8)))
	if eo != 0 {
		y = bI
		goto F
	}
E:
	y = 0
F:
	H = *(*int32)(unsafe.Add(a, uint32(r)))
	aH = 1
	es = int32(*(*uint8)(unsafe.Add(a, uint32(H)+8)))
	if es&4 == 0 {
		goto aA
	}
	et = *(*int32)(unsafe.Add(a, uint32(H)+20))
	if uint32(et) <= uint32(aH) {
		goto G
	}
	eu = *(*int32)(unsafe.Add(a, uint32(H)+16))
	bM = eu + 16
	ev = int32(*(*uint8)(unsafe.Add(a, uint32(bM)+8)))
	if ev != 0 {
		z = bM
		goto H
	}
G:
	z = 0
H:
	if y == 0 {
		goto aB
	}
	if z != 0 {
		goto aC
	}
aB:
	if l5 == 0 {
		i = p
		goto b
	}
	m.StepsLeft = b - 1
	ez = Fn5425(m, 8554573)
	a = m.M
	b = m.StepsLeft
	eA = m.ExcPending
	if eA == 0 {
		*(*int32)(unsafe.Add(a, uint32(l5))) = ez
		i = p
		goto b
	}
a:
	m.StepsLeft = b
	return 0
az:
	bJ = *(*int32)(unsafe.Add(a, uint32(x)+16))
	ep = *(*int32)(unsafe.Add(a, uint32(x)+12))
	bK = bJ + (ep|p)<<2
aD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	if bL == -1 {
		goto E
	}
	V = bJ + bL
	eq = *(*int32)(unsafe.Add(a, uint32(V)+16))
	if eq != p {
		goto aE
	}
	er = *(*int32)(unsafe.Add(a, uint32(V)+20))
	if er == 0 {
		y = V
		goto F
	}
aE:
	bK = V + 12
	goto aD
aA:
	bN = *(*int32)(unsafe.Add(a, uint32(H)+16))
	ew = *(*int32)(unsafe.Add(a, uint32(H)+12))
	bO = bN + (ew|aH)<<2
aF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	if bP == -1 {
		goto G
	}
	W = bN + bP
	ex = *(*int32)(unsafe.Add(a, uint32(W)+16))
	if ex != aH {
		goto aG
	}
	ey = *(*int32)(unsafe.Add(a, uint32(W)+20))
	if ey == 0 {
		z = W
		goto H
	}
aG:
	bO = W + 12
	goto aF
aC:
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(y)+8)))
	if bQ != 10 {
		aI = bQ
		X = y
		goto aH
	}
	bR = *(*int32)(unsafe.Add(a, uint32(y)))
	eB = int32(*(*uint8)(unsafe.Add(a, uint32(bR)+16)))
	aI = eB
	X = bR + 8
aH:
	switch aI&255 + -6 {
	case 0, 2:
		goto aI
	default:
	}
	if l5 == 0 {
		i = p
		goto b
	}
	m.StepsLeft = b - 1
	eC = Fn5425(m, 8408742)
	a = m.M
	b = m.StepsLeft
	eD = m.ExcPending
	if eD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = eC
	i = p
	goto b
aI:
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(z)+8)))
	if bS != 10 {
		aJ = z
		bU = bS
		goto aJ
	}
	bT = *(*int32)(unsafe.Add(a, uint32(z)))
	eE = int32(*(*uint8)(unsafe.Add(a, uint32(bT)+16)))
	aJ = bT + 8
	bU = eE
aJ:
	if bU&255 == 6 {
		goto aK
	}
	if l5 == 0 {
		i = p
		goto b
	}
	m.StepsLeft = b - 1
	eF = Fn5425(m, 8496410)
	a = m.M
	b = m.StepsLeft
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = eF
	i = p
	goto b
aK:
	if aI&255 != 6 {
		goto aL
	}
	bV = 1
	if l3&bV != 0 {
		i = bV
		goto b
	}
	eH = *(*int32)(unsafe.Add(a, uint32(X)))
	aK = 0
	if l2 == aK {
		aL = aK
		goto I
	}
	bW = 0
	bX = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if bX == bW {
		aL = bW
		goto I
	}
	eI = *(*int32)(unsafe.Add(a, uint32(bX)+12))
	aL = eI
I:
	m.StepsLeft = b - 1
	eJ = Fn3536(m, eH, aL, l2, d, c+119, l5, int32(uint32(l3&2)>>1))
	a = m.M
	b = m.StepsLeft
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
	if eJ == 0 {
		i = aK
		goto b
	}
	eL = int32(*(*uint8)(unsafe.Add(a, uint32(c)+119)))
	q = aJ
	aP = eL
	goto p
aL:
	eM = *(*int32)(unsafe.Add(a, uint32(X)))
	bY = *(*int32)(unsafe.Add(a, uint32(eM)+16))
	*(*int32)(unsafe.Add(a, uint32(e))) = bY
	eN = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(l))) = eN
	bZ = 1
	b0 = 0
	if l3&bZ == b0 {
		q = aJ
		aP = b0
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bY
	i = bZ
	goto b
D:
	aN = 0
	if l5 == aN {
		i = aN
		goto b
	}
	m.StepsLeft = b - 1
	eT = Fn5425(m, 8459021)
	a = m.M
	b = m.StepsLeft
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = eT
	i = aN
	goto b
d:
	if d != c+120 {
		i = k
		goto b
	}
	ed = k
	goto B
C:
	A = *(*int32)(unsafe.Add(a, uint32(q)))
	B = A + 16
	cp = *(*int32)(unsafe.Add(a, uint32(A)+12))
	aT = cp
aM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aT != 0 {
		goto aN
	}
	aU = 0
aO:
	if uint32(aU) <= uint32(B) {
		goto J
	}
	aV = aU + -1
	fk = int32(*(*uint8)(unsafe.Add(a, uint32(aV))))
	if fk != 58 {
		goto J
	}
	if aV != B {
		goto aP
	}
	aW = 0
	if l5 == aW {
		k = aW
		goto d
	}
	m.StepsLeft = b - 1
	fl = Fn5425(m, 8487376)
	a = m.M
	b = m.StepsLeft
	fm = m.ExcPending
	if fm != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = fl
	k = aW
	goto d
K:
	*(*int32)(unsafe.Add(a, uint32(d))) = co
	k = 1
	goto d
q:
	if ab == 0 {
		goto C
	}
	co = ab
	goto K
L:
	m.StepsLeft = b - 1
	Fn5416(m, cm)
	a = m.M
	b = m.StepsLeft
	fi = m.ExcPending
	if fi != 0 {
		goto a
	}
	ab = cn
	goto q
as:
	m.StepsLeft = b - 1
	cc = Fn3643(m, aQ)
	a = m.M
	b = m.StepsLeft
	e9 = m.ExcPending
	if e9 != 0 {
		goto a
	}
	if cc != 0 {
		co = cc
		goto K
	}
	fa = *(*int32)(unsafe.Add(a, uint32(q)))
	fb = *(*int32)(unsafe.Add(a, uint32(fa)+12))
	cd = fb & -8
	aR = cd + 24
	if uint32(aR) < 32769 {
		goto aQ
	}
	m.StepsLeft = b - 1
	fc = Fn5415(m, aR)
	a = m.M
	b = m.StepsLeft
	fd = m.ExcPending
	if fd != 0 {
		goto a
	}
	v = fc
aR:
	cf = 0
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = cf
	*(*int64)(unsafe.Add(a, uint32(v))) = 94489280513
	cg = *(*int32)(unsafe.Add(a, uint32(q)))
	aS = *(*int32)(unsafe.Add(a, uint32(cg)+12))
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = aS
	ch = 16
	ci = v + ch
	cj = cg + ch
	aa = cf
aS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ck = cj + aa
	if uint32(cj+aS) <= uint32(ck) {
		goto aT
	}
	fe = int32(*(*uint8)(unsafe.Add(a, uint32(ck))))
	ff = int32(*(*uint8)(unsafe.Add(a, uint32(fe)+uint32(_consts[12]))))
	*(*uint8)(unsafe.Add(a, uint32(ci+aa))) = uint8(ff)
	aa = aa + 1
	goto aS
at:
	b3 = c - (Y+15)&-16
	m.G0 = b3
	u = b3
	goto au
aU:
	m.StepsLeft = b - 1
	cb = Fn3643(m, u)
	a = m.M
	b = m.StepsLeft
	e8 = m.ExcPending
	if e8 != 0 {
		goto a
	}
	if 32768 < uint32(Y) {
		cm = u
		cn = cb
		goto L
	}
	ab = cb
	goto q
aw:
	e7 = 0
	*(*uint8)(unsafe.Add(a, uint32(b6+b9))) = uint8(e7)
	goto aU
aQ:
	ce = c - (cd+39)&-16
	m.G0 = ce
	v = ce
	goto aR
aV:
	m.StepsLeft = b - 1
	cl = Fn3643(m, v)
	a = m.M
	b = m.StepsLeft
	fh = m.ExcPending
	if fh != 0 {
		goto a
	}
	if uint32(aR) < 32769 {
		ab = cl
		goto q
	}
	cm = v
	cn = cl
	goto L
aT:
	fg = 0
	*(*uint8)(unsafe.Add(a, uint32(ci+aS))) = uint8(fg)
	goto aV
M:
	m.StepsLeft = b - 1
	g = Fn5184(m, n, 0)
	a = m.M
	b = m.StepsLeft
	f7 = m.ExcPending
	if f7 != 0 {
		goto a
	}
	f8 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+143)))
	if f8 != 1 {
		goto r
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(e)))
	if c1 == 0 {
		goto r
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if f9 != 11 {
		goto r
	}
	a8 = g + 16
	a9 = 8408287
	c2 = 11
aW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(a8))))
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(a9))))
	if c3 != c4 {
		goto aX
	}
	c5 = 1
	c6 = c2 + -1
	if c6 != 0 {
		a8 = a8 + c5
		a9 = a9 + c5
		c2 = c6
		goto aW
	}
	c7 = 0
aY:
	if c7 == 0 {
		goto aZ
	}
r:
	c8 = c0 + 40
	c9 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if c9 != 0 {
		ba = c9
		goto a0
	}
	m.StepsLeft = b - 1
	ga = Fn5285(m, g)
	a = m.M
	b = m.StepsLeft
	gb = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ba = gb
a0:
	bb = *(*int32)(unsafe.Add(a, uint32(c8)+16))
	gc = *(*int32)(unsafe.Add(a, uint32(c8)+12))
	da = *(*int32)(unsafe.Add(a, uint32(bb+(gc|ba)<<2)))
	if da == -1 {
		goto N
	}
	bc = bb + da
	db = *(*int32)(unsafe.Add(a, uint32(bc)+20))
	if db == g {
		be = bc
		goto O
	}
	ak = bc
	al = db
a1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gd = *(*int32)(unsafe.Add(a, uint32(ak)+16))
	if gd != ba {
		goto s
	}
	if al == 0 {
		goto s
	}
	dc = *(*int32)(unsafe.Add(a, uint32(al)+12))
	ge = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if dc != ge {
		goto s
	}
	m.StepsLeft = b - 1
	gf = Fn7207(m, al+16, g+16, dc)
	a = m.M
	b = m.StepsLeft
	if gf == 0 {
		be = ak
		goto O
	}
s:
	dd = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	if dd == -1 {
		goto N
	}
	bd = bb + dd
	de = *(*int32)(unsafe.Add(a, uint32(bd)+20))
	if de != g {
		ak = bd
		al = de
		goto a1
	}
	be = bd
O:
	bf = be
a2:
	if bf == 0 {
		goto P
	}
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(d))) = bg
	if l2 == 0 {
		goto e
	}
	gg = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	if gg&8 == 0 {
		goto e
	}
	gh = int32(*(*uint8)(unsafe.Add(a, uint32(c)+143)))
	if gh&1 != 0 {
		goto e
	}
	df = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if df == 0 {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(df)+12))
	if s == 0 {
		goto e
	}
	am = *(*int32)(unsafe.Add(a, uint32(bg)+12))
	if am == s {
		goto a3
	}
	gi = int32(*(*uint8)(unsafe.Add(a, uint32(s)+16)))
	if gi&1 == 0 {
		goto a4
	}
	dg = *(*int32)(unsafe.Add(a, uint32(am)+268))
	if dg != 0 {
		goto a5
	}
	dm = 0
a6:
	if dm == 0 {
		goto e
	}
a3:
	dn = s + 40
	do = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if do != 0 {
		bj = do
		goto a7
	}
	m.StepsLeft = b - 1
	gl = Fn5285(m, g)
	a = m.M
	b = m.StepsLeft
	gm = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bj = gm
a7:
	bk = *(*int32)(unsafe.Add(a, uint32(dn)+16))
	gn = *(*int32)(unsafe.Add(a, uint32(dn)+12))
	dp = *(*int32)(unsafe.Add(a, uint32(bk+(gn|bj)<<2)))
	if dp == -1 {
		goto Q
	}
	bl = bk + dp
	dq = *(*int32)(unsafe.Add(a, uint32(bl)+20))
	if dq == g {
		bn = bl
		goto R
	}
	ap = bl
	aq = dq
a8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gp = *(*int32)(unsafe.Add(a, uint32(ap)+16))
	if gp != bj {
		goto t
	}
	if aq == 0 {
		goto t
	}
	dr = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	gq = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if dr != gq {
		goto t
	}
	m.StepsLeft = b - 1
	gr = Fn7207(m, aq+16, g+16, dr)
	a = m.M
	b = m.StepsLeft
	if gr == 0 {
		bn = ap
		goto R
	}
t:
	ds = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	if ds == -1 {
		goto Q
	}
	bm = bk + ds
	dt = *(*int32)(unsafe.Add(a, uint32(bm)+20))
	if dt != g {
		ap = bm
		aq = dt
		goto a8
	}
	bn = bm
R:
	bo = bn
a9:
	if bo == 0 {
		goto e
	}
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	gs = int32(*(*uint8)(unsafe.Add(a, uint32(bp)+4)))
	if gs&4 == 0 {
		goto e
	}
	gt = *(*int32)(unsafe.Add(a, uint32(bp)+12))
	if gt != s {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bp
e:
	ar = 0
	bq = *(*int32)(unsafe.Add(a, uint32(d)))
	du = *(*int32)(unsafe.Add(a, uint32(bq)+4))
	if du&1 != 0 {
		t = ar
		goto f
	}
	br = *(*int32)(unsafe.Add(a, uint32(e)))
	if br == 0 {
		t = ar
		goto f
	}
	gu = *(*int32)(unsafe.Add(a, uint32(l)))
	if gu == 0 {
		goto ba
	}
	gv = *(*int32)(unsafe.Add(a, uint32(br)+212))
	if gv != 0 {
		goto S
	}
	t = ar
f:
	dR = 1
	bA = *(*int32)(unsafe.Add(a, uint32(e)))
	if bA == 0 {
		h = dR
		goto c
	}
	if t != 0 {
		h = dR
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(d)))
	aC = *(*int32)(unsafe.Add(a, uint32(S)+4))
	if aC&64 == 0 {
		goto bb
	}
	if l5 == 0 {
		goto h
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(bA)+4))
	g3 = *(*int32)(unsafe.Add(a, uint32(S)+8))
	dS = 16
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = g3 + dS
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = g2 + dS
	dT = 0
	m.StepsLeft = b - 1
	g4 = Fn5312(m, l5, dT, 8563010, c+64)
	a = m.M
	b = m.StepsLeft
	g5 = m.ExcPending
	if g5 != 0 {
		goto a
	}
	h = dT
c:
	ht = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if ht&64 != 0 {
		goto T
	}
	hu = *(*int32)(unsafe.Add(a, uint32(g)))
	d9 = hu + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = d9
	if d9 != 0 {
		goto T
	}
	m.StepsLeft = b - 1
	Fn5416(m, g)
	a = m.M
	b = m.StepsLeft
	hv = m.ExcPending
	if hv != 0 {
		goto a
	}
T:
	hw = int32(*(*uint8)(unsafe.Add(a, uint32(n)+4)))
	if hw&64 != 0 {
		goto U
	}
	hx = *(*int32)(unsafe.Add(a, uint32(n)))
	ea = hx + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ea
	if ea != 0 {
		goto U
	}
	m.StepsLeft = b - 1
	Fn5416(m, n)
	a = m.M
	b = m.StepsLeft
	hy = m.ExcPending
	if hy != 0 {
		goto a
	}
U:
	eb = *(*int32)(unsafe.Add(a, uint32(l)))
	if eb == 0 {
		k = h
		goto d
	}
	hz = *(*int32)(unsafe.Add(a, uint32(eb)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = hz
	ec = *(*int32)(unsafe.Add(a, uint32(d)))
	if ec == 0 {
		k = h
		goto d
	}
	hA = int32(*(*uint8)(unsafe.Add(a, uint32(ec)+4)))
	if hA&16 == 0 {
		k = h
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = 0
	k = h
	goto d
u:
	f4 = *(*int32)(unsafe.Add(a, uint32(q)))
	K = cp - aX + -2
	m.StepsLeft = b - 1
	L = Fn5415(m, K&-8+24)
	a = m.M
	b = m.StepsLeft
	f5 = m.ExcPending
	if f5 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = K
	cY = 0
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = cY
	*(*int64)(unsafe.Add(a, uint32(L))) = 94489280513
	cZ = L + 16
	if K == cY {
		goto bc
	}
	base.MemoryCopy(m, cZ, f4+aX+18, K)
bc:
	f6 = 0
	*(*uint8)(unsafe.Add(a, uint32(cZ+K))) = uint8(f6)
	c0 = D
	n = L
	goto M
V:
	if ct != 0 {
		goto u
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	f2 = *(*int32)(unsafe.Add(a, uint32(q)))
	cX = 16
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = f2 + cX
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = f1 + cX
	m.StepsLeft = b - 1
	Fn5342(m, 8192, 8504431, c+80)
	a = m.M
	b = m.StepsLeft
	f3 = m.ExcPending
	if f3 != 0 {
		goto a
	}
	goto u
bd:
	fW = *(*int32)(unsafe.Add(a, uint32(e)))
	fX = *(*int32)(unsafe.Add(a, uint32(fW)+4))
	fY = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cV = 16
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = fY + cV
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = fX + cV
	cW = 0
	m.StepsLeft = b - 1
	fZ = Fn5312(m, l5, cW, 8431808, c+96)
	a = m.M
	b = m.StepsLeft
	f0 = m.ExcPending
	if f0 != 0 {
		goto a
	}
	k = cW
	goto d
W:
	k = 0
	goto d
X:
	fQ = int32(*(*uint8)(unsafe.Add(a, uint32(o)+4)))
	if fQ&64 != 0 {
		goto Y
	}
	fR = *(*int32)(unsafe.Add(a, uint32(o)))
	cN = fR + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cN
	if cN != 0 {
		goto Y
	}
	m.StepsLeft = b - 1
	Fn5416(m, o)
	a = m.M
	b = m.StepsLeft
	fS = m.ExcPending
	if fS != 0 {
		goto a
	}
Y:
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	if f == 0 {
		goto u
	}
	if f == D {
		goto V
	}
	fT = int32(*(*uint8)(unsafe.Add(a, uint32(D)+16)))
	if fT&1 == 0 {
		goto be
	}
	cO = *(*int32)(unsafe.Add(a, uint32(f)+268))
	if cO != 0 {
		goto bf
	}
	cU = 0
bg:
	if cU != 0 {
		goto V
	}
	if l5 != 0 {
		goto bd
	}
	goto W
J:
	if f == 0 {
		goto bh
	}
	fM = int32(*(*uint8)(unsafe.Add(a, uint32(A)+4)))
	if fM&64 != 0 {
		goto bi
	}
	fN = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = fN + 1
bi:
	*(*int32)(unsafe.Add(a, uint32(e))) = f
	c0 = f
	n = A
	goto M
bj:
	aU = cr
	goto aO
aN:
	cq = aT + -1
	cr = cq + B
	fj = int32(*(*uint8)(unsafe.Add(a, uint32(cr))))
	if fj != 58 {
		aT = cq
		goto aM
	}
	goto bj
aP:
	aX = aV - B
	if f != 0 {
		j = f
		goto v
	}
	aY = 0
	if l2 == aY {
		j = aY
		goto v
	}
	cs = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if cs == 0 {
		j = aY
		goto v
	}
	fn = *(*int32)(unsafe.Add(a, uint32(cs)+12))
	j = fn
v:
	ct = l3 & 2
	fo = 0
	fp = *(*int32)(unsafe.Add(a, _consts[29]))
	m.StepsLeft = b - 1
	o = m.T0[fp].(func(*base.Module, int32, int32, int32) int32)(m, B, aX, fo)
	a = m.M
	b = m.StepsLeft
	fq = m.ExcPending
	if fq != 0 {
		goto a
	}
	fr = int32(*(*uint8)(unsafe.Add(a, uint32(o)+4)))
	if fr&32 == 0 {
		goto w
	}
	cu = *(*int32)(unsafe.Add(a, uint32(o)))
	fs = *(*int32)(unsafe.Add(a, _consts[56]))
	if uint32(fs) <= uint32(int32(uint32(cu+-1)>>2)) {
		goto w
	}
	ft = *(*int32)(unsafe.Add(a, _consts[57]))
	cv = *(*int32)(unsafe.Add(a, uint32(ft+cu)))
	if cv == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cv
	aZ = *(*int32)(unsafe.Add(a, uint32(l)))
	if j == 0 {
		goto Z
	}
	if aZ != 0 {
		goto Z
	}
	C = l2
bk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ac = 0
	if C == ac {
		w = ac
		goto x
	}
	fu = int32(*(*uint8)(unsafe.Add(a, uint32(C)+24)))
	if fu != 8 {
		goto bl
	}
	fv = *(*int32)(unsafe.Add(a, uint32(C)+16))
	w = fv
x:
	if w == 0 {
		J = e
		goto i
	}
	ad = *(*int32)(unsafe.Add(a, uint32(w)+16))
	if ad == j {
		goto bm
	}
	fz = int32(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	if fz&1 == 0 {
		goto bn
	}
	cw = *(*int32)(unsafe.Add(a, uint32(ad)+268))
	if cw != 0 {
		goto bo
	}
	cC = 0
bp:
	if cC == 0 {
		J = e
		goto i
	}
bm:
	I = *(*int32)(unsafe.Add(a, uint32(e)))
	if j == I {
		goto bq
	}
	fC = int32(*(*uint8)(unsafe.Add(a, uint32(I)+16)))
	if fC&1 == 0 {
		goto br
	}
	cD = *(*int32)(unsafe.Add(a, uint32(j)+268))
	if cD != 0 {
		goto bs
	}
	cJ = 0
bt:
	if cJ == 0 {
		J = e
		goto i
	}
bq:
	*(*int32)(unsafe.Add(a, uint32(l))) = w
	J = w + 16
i:
	fF = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = fF
	fG = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+143)) = uint8(fG)
	goto X
w:
	m.StepsLeft = b - 1
	fH = Fn3536(m, o, j, l2, d, c+143, l5, base.B2i32(ct|f != 0))
	a = m.M
	b = m.StepsLeft
	fI = m.ExcPending
	if fI != 0 {
		goto a
	}
	if fH != 0 {
		goto X
	}
	a5 = 0
	fJ = int32(*(*uint8)(unsafe.Add(a, uint32(o)+4)))
	if fJ&64 != 0 {
		k = a5
		goto d
	}
	fK = *(*int32)(unsafe.Add(a, uint32(o)))
	cL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cL
	if cL != 0 {
		k = a5
		goto d
	}
	m.StepsLeft = b - 1
	Fn5416(m, o)
	a = m.M
	b = m.StepsLeft
	fL = m.ExcPending
	if fL != 0 {
		goto a
	}
	k = a5
	goto d
Z:
	if aZ != 0 {
		goto bu
	}
	cK = e
bv:
	J = cK
	goto i
bl:
	a0 = *(*int32)(unsafe.Add(a, uint32(C)+12))
	if a0 == 0 {
		goto bw
	}
	fw = int32(*(*uint8)(unsafe.Add(a, uint32(a0))))
	if fw != 1 {
		w = ac
		goto x
	}
	fx = *(*int32)(unsafe.Add(a, uint32(a0)+12))
	if fx != 0 {
		w = ac
		goto x
	}
bw:
	fy = *(*int32)(unsafe.Add(a, uint32(C)+32))
	C = fy
	goto bk
j:
	cC = af
	goto bp
bn:
	cA = ad
bx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ae = *(*int32)(unsafe.Add(a, uint32(cA)+8))
	cB = base.B2i32(ae == j)
	if ae == j {
		af = cB
		goto j
	}
	if ae != 0 {
		cA = ae
		goto bx
	}
	af = cB
	goto j
bo:
	cx = cw + 1
	a1 = 0
by:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a2 = cx + -1
	cy = 0
	cz = base.B2i32(a2 != cy)
	if a2 == cy {
		af = cz
		goto j
	}
	fA = *(*int32)(unsafe.Add(a, uint32(ad)+284))
	fB = *(*int32)(unsafe.Add(a, uint32(fA+a1)))
	if fB != j {
		cx = a2
		a1 = a1 + 4
		goto by
	}
	af = cz
	goto j
k:
	cJ = ah
	goto bt
br:
	cH = j
bz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ag = *(*int32)(unsafe.Add(a, uint32(cH)+8))
	cI = base.B2i32(ag == I)
	if ag == I {
		ah = cI
		goto k
	}
	if ag != 0 {
		cH = ag
		goto bz
	}
	ah = cI
	goto k
bs:
	cE = cD + 1
	a3 = 0
bA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a4 = cE + -1
	cF = 0
	cG = base.B2i32(a4 != cF)
	if a4 == cF {
		ah = cG
		goto k
	}
	fD = *(*int32)(unsafe.Add(a, uint32(j)+284))
	fE = *(*int32)(unsafe.Add(a, uint32(fD+a3)))
	if fE != I {
		cE = a4
		a3 = a3 + 4
		goto bA
	}
	ah = cG
	goto k
bu:
	cK = aZ + 16
	goto bv
bh:
	if l5 == 0 {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = B
	cM = 0
	m.StepsLeft = b - 1
	fO = Fn5312(m, l5, cM, 8487349, c+112)
	a = m.M
	b = m.StepsLeft
	fP = m.ExcPending
	if fP != 0 {
		goto a
	}
	k = cM
	goto d
l:
	cU = aj
	goto bg
be:
	cS = f
bB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ai = *(*int32)(unsafe.Add(a, uint32(cS)+8))
	cT = base.B2i32(ai == D)
	if ai == D {
		aj = cT
		goto l
	}
	if ai != 0 {
		cS = ai
		goto bB
	}
	aj = cT
	goto l
bf:
	cP = cO + 1
	a6 = 0
bC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a7 = cP + -1
	cQ = 0
	cR = base.B2i32(a7 != cQ)
	if a7 == cQ {
		aj = cR
		goto l
	}
	fU = *(*int32)(unsafe.Add(a, uint32(f)+284))
	fV = *(*int32)(unsafe.Add(a, uint32(fU+a6)))
	if fV != D {
		cP = a7
		a6 = a6 + 4
		goto bC
	}
	aj = cR
	goto l
h:
	h = 0
	goto c
g:
	if l5 == 0 {
		goto h
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(e)))
	if d6 == 0 {
		goto bD
	}
	ho = *(*int32)(unsafe.Add(a, uint32(d6)+4))
	bE = 16
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = n + bE
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ho + bE
	d7 = 0
	m.StepsLeft = b - 1
	hp = Fn5312(m, l5, d7, 8565655, c+bE)
	a = m.M
	b = m.StepsLeft
	hq = m.ExcPending
	if hq != 0 {
		goto a
	}
	h = d7
	goto c
aa:
	m.StepsLeft = b - 1
	Fn3458(m, d)
	a = m.M
	b = m.StepsLeft
	hn = m.ExcPending
	if hn != 0 {
		goto a
	}
	goto g
ab:
	t = 0
	goto f
aZ:
	dQ = *(*int32)(unsafe.Add(a, uint32(c1)+184))
	*(*int32)(unsafe.Add(a, uint32(d))) = dQ
	if dQ == 0 {
		goto g
	}
	goto ab
aX:
	c7 = c3 - c4
	goto aY
P:
	P = *(*int32)(unsafe.Add(a, uint32(e)))
	dA = *(*int32)(unsafe.Add(a, uint32(l)))
	if dA == 0 {
		goto ac
	}
	if P != f {
		goto ac
	}
	gB = int32(*(*uint8)(unsafe.Add(a, uint32(c)+143)))
	if gB != 1 {
		goto ad
	}
	gC = *(*int32)(unsafe.Add(a, uint32(f)+212))
	if gC == 0 {
		goto ad
	}
	m.StepsLeft = b - 1
	gD = Fn3152(m, f, n, 0)
	a = m.M
	b = m.StepsLeft
	gE = m.ExcPending
	if gE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = gD
	h = 1
	goto c
N:
	bf = 0
	goto a2
m:
	dm = ao
	goto a6
a4:
	dk = am
bE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	an = *(*int32)(unsafe.Add(a, uint32(dk)+8))
	dl = base.B2i32(an == s)
	if an == s {
		ao = dl
		goto m
	}
	if an != 0 {
		dk = an
		goto bE
	}
	ao = dl
	goto m
a5:
	dh = dg + 1
	bh = 0
bF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bi = dh + -1
	di = 0
	dj = base.B2i32(bi != di)
	if bi == di {
		ao = dj
		goto m
	}
	gj = *(*int32)(unsafe.Add(a, uint32(am)+284))
	gk = *(*int32)(unsafe.Add(a, uint32(gj+bh)))
	if gk != s {
		dh = bi
		bh = bh + 4
		goto bF
	}
	ao = dj
	goto m
Q:
	bo = 0
	goto a9
S:
	as = 0
	if l2 == as {
		N = as
		goto ae
	}
	dv = 0
	dw = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if dw == dv {
		N = dv
		goto ae
	}
	gx = *(*int32)(unsafe.Add(a, uint32(dw)+12))
	N = gx
ae:
	dx = *(*int32)(unsafe.Add(a, uint32(bq)+12))
	if dx == N {
		t = as
		goto f
	}
	if du&4 != 0 {
		goto af
	}
	dy = *(*int32)(unsafe.Add(a, uint32(bq)+16))
	if dy == 0 {
		bs = dx
		goto bG
	}
	gy = *(*int32)(unsafe.Add(a, uint32(dy)+12))
	bs = gy
bG:
	at = bs
bH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if at != 0 {
		goto bI
	}
	O = N
bJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dz = base.B2i32(O != 0)
	if O == bs {
		bt = dz
		goto y
	}
	if O == 0 {
		bt = dz
		goto y
	}
	gz = *(*int32)(unsafe.Add(a, uint32(O)+8))
	O = gz
	goto bJ
ba:
	gw = *(*int32)(unsafe.Add(a, uint32(br)+216))
	if gw == 0 {
		t = ar
		goto f
	}
	goto S
af:
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
	goto P
bK:
	if bt != 0 {
		t = as
		goto f
	}
	goto af
bL:
	gA = *(*int32)(unsafe.Add(a, uint32(at)+8))
	at = gA
	goto bH
y:
	goto bK
bI:
	if at != N {
		goto bL
	}
	bt = 1
	goto y
ac:
	if P == 0 {
		goto g
	}
	dI = *(*int32)(unsafe.Add(a, uint32(P)+256))
	if dI == 0 {
		goto bM
	}
	m.StepsLeft = b - 1
	gO = m.T0[dI].(func(*base.Module, int32, int32) int32)(m, P, n)
	a = m.M
	b = m.StepsLeft
	gP = m.ExcPending
	if gP != 0 {
		goto a
	}
	aw = gO
bN:
	*(*int32)(unsafe.Add(a, uint32(d))) = aw
	if aw == 0 {
		goto g
	}
	gS = int32(*(*uint8)(unsafe.Add(a, uint32(aw)+6)))
	if gS&4 == 0 {
		goto ab
	}
	ax = 1
	gT = *(*int32)(unsafe.Add(a, uint32(l)))
	if gT != 0 {
		h = ax
		goto c
	}
	F = l2
bO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ay = 0
	if F == ay {
		G = ay
		goto z
	}
	gU = int32(*(*uint8)(unsafe.Add(a, uint32(F)+24)))
	if gU != 8 {
		goto bP
	}
	gV = *(*int32)(unsafe.Add(a, uint32(F)+16))
	G = gV
z:
	if G == 0 {
		h = ax
		goto c
	}
	az = *(*int32)(unsafe.Add(a, uint32(G)+16))
	R = *(*int32)(unsafe.Add(a, uint32(e)))
	if az == R {
		goto bQ
	}
	gZ = int32(*(*uint8)(unsafe.Add(a, uint32(R)+16)))
	if gZ&1 == 0 {
		goto bR
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(az)+268))
	if dJ != 0 {
		goto bS
	}
	dP = 0
bT:
	if dP == 0 {
		h = ax
		goto c
	}
bQ:
	*(*int32)(unsafe.Add(a, uint32(l))) = G
	h = ax
	goto c
ad:
	gF = *(*int32)(unsafe.Add(a, uint32(dA)+20))
	gG = *(*int32)(unsafe.Add(a, uint32(gF)+60))
	m.StepsLeft = b - 1
	Q = m.T0[gG].(func(*base.Module, int32, int32, int32) int32)(m, l, n, 0)
	a = m.M
	b = m.StepsLeft
	gH = m.ExcPending
	if gH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = Q
	if Q == 0 {
		goto g
	}
	gI = int32(*(*uint8)(unsafe.Add(a, uint32(c)+143)))
	if gI != 1 {
		bw = Q
		goto ag
	}
	E = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	if E == 0 {
		goto aa
	}
	if f == E {
		bw = Q
		goto ag
	}
	gJ = int32(*(*uint8)(unsafe.Add(a, uint32(E)+16)))
	if gJ&1 == 0 {
		goto bU
	}
	dB = *(*int32)(unsafe.Add(a, uint32(f)+268))
	if dB != 0 {
		goto bV
	}
	dH = 0
bW:
	if dH == 0 {
		goto aa
	}
	gM = *(*int32)(unsafe.Add(a, uint32(d)))
	bw = gM
ag:
	gN = int32(*(*uint8)(unsafe.Add(a, uint32(bw)+6)))
	t = int32(uint32(gN&4) >> 2)
	goto f
n:
	dH = av
	goto bW
bU:
	dF = f
bX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	au = *(*int32)(unsafe.Add(a, uint32(dF)+8))
	dG = base.B2i32(au == E)
	if au == E {
		av = dG
		goto n
	}
	if au != 0 {
		dF = au
		goto bX
	}
	av = dG
	goto n
bV:
	dC = dB + 1
	bu = 0
bY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bv = dC + -1
	dD = 0
	dE = base.B2i32(bv != dD)
	if bv == dD {
		av = dE
		goto n
	}
	gK = *(*int32)(unsafe.Add(a, uint32(f)+284))
	gL = *(*int32)(unsafe.Add(a, uint32(gK+bu)))
	if gL != E {
		dC = bv
		bu = bu + 4
		goto bY
	}
	av = dE
	goto n
bM:
	m.StepsLeft = b - 1
	gQ = Fn3160(m, P, n, 0)
	a = m.M
	b = m.StepsLeft
	gR = m.ExcPending
	if gR != 0 {
		goto a
	}
	aw = gQ
	goto bN
bP:
	bx = *(*int32)(unsafe.Add(a, uint32(F)+12))
	if bx == 0 {
		goto bZ
	}
	gW = int32(*(*uint8)(unsafe.Add(a, uint32(bx))))
	if gW != 1 {
		G = ay
		goto z
	}
	gX = *(*int32)(unsafe.Add(a, uint32(bx)+12))
	if gX != 0 {
		G = ay
		goto z
	}
bZ:
	gY = *(*int32)(unsafe.Add(a, uint32(F)+32))
	F = gY
	goto bO
o:
	dP = aB
	goto bT
bR:
	dN = az
b0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aA = *(*int32)(unsafe.Add(a, uint32(dN)+8))
	dO = base.B2i32(aA == R)
	if aA == R {
		aB = dO
		goto o
	}
	if aA != 0 {
		dN = aA
		goto b0
	}
	aB = dO
	goto o
bS:
	dK = dJ + 1
	by = 0
b1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bz = dK + -1
	dL = 0
	dM = base.B2i32(bz != dL)
	if bz == dL {
		aB = dM
		goto o
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(az)+284))
	g1 = *(*int32)(unsafe.Add(a, uint32(g0+by)))
	if g1 != R {
		dK = bz
		by = by + 4
		goto b1
	}
	aB = dM
	goto o
bb:
	if aC&16 != 0 {
		goto ah
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(l)))
	if g6 != 0 {
		goto ah
	}
	if l5 == 0 {
		goto h
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(bA)+4))
	g8 = *(*int32)(unsafe.Add(a, uint32(S)+8))
	dU = 16
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = g8 + dU
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = g7 + dU
	dV = 0
	m.StepsLeft = b - 1
	g9 = Fn5312(m, l5, dV, 8391852, c+32)
	a = m.M
	b = m.StepsLeft
	ha = m.ExcPending
	if ha != 0 {
		goto a
	}
	h = dV
	goto c
ah:
	aD = 1
	if aC&aD != 0 {
		h = aD
		goto c
	}
	bB = 0
	if l2 == bB {
		T = bB
		goto ai
	}
	dW = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if dW == 0 {
		T = bB
		goto ai
	}
	hb = *(*int32)(unsafe.Add(a, uint32(dW)+12))
	T = hb
ai:
	dX = *(*int32)(unsafe.Add(a, uint32(S)+12))
	if dX == T {
		h = aD
		goto c
	}
	if aC&4 != 0 {
		goto aj
	}
	dY = *(*int32)(unsafe.Add(a, uint32(S)+16))
	if dY == 0 {
		bC = dX
		goto b2
	}
	hc = *(*int32)(unsafe.Add(a, uint32(dY)+12))
	bC = hc
b2:
	aE = bC
b3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aE != 0 {
		goto b4
	}
	U = T
b5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dZ = base.B2i32(U != 0)
	if U == bC {
		bD = dZ
		goto A
	}
	if U == 0 {
		bD = dZ
		goto A
	}
	hd = *(*int32)(unsafe.Add(a, uint32(U)+8))
	U = hd
	goto b5
aj:
	if l5 == 0 {
		goto h
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(l5)))
	if d0 == 0 {
		goto b6
	}
	m.StepsLeft = b - 1
	Fn5416(m, d0)
	a = m.M
	b = m.StepsLeft
	hf = m.ExcPending
	if hf != 0 {
		goto a
	}
b6:
	hg = *(*int32)(unsafe.Add(a, uint32(d)))
	d1 = *(*int32)(unsafe.Add(a, uint32(hg)+4))
	if d1&4 != 0 {
		goto b7
	}
	d2 = 8502116
b8:
	if d1&1 != 0 {
		goto b9
	}
	d3 = d2
ca:
	hh = *(*int32)(unsafe.Add(a, uint32(e)))
	hi = *(*int32)(unsafe.Add(a, uint32(hh)+4))
	hj = *(*int32)(unsafe.Add(a, uint32(d)))
	hk = *(*int32)(unsafe.Add(a, uint32(hj)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = d3
	d4 = 16
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = hk + d4
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = hi + d4
	d5 = 0
	m.StepsLeft = b - 1
	hl = Fn5312(m, l5, d5, 8563126, c+48)
	a = m.M
	b = m.StepsLeft
	hm = m.ExcPending
	if hm != 0 {
		goto a
	}
	h = d5
	goto c
cb:
	if bD != 0 {
		h = aD
		goto c
	}
	goto aj
cc:
	he = *(*int32)(unsafe.Add(a, uint32(aE)+8))
	aE = he
	goto b3
A:
	goto cb
b4:
	if aE != T {
		goto cc
	}
	bD = 1
	goto A
b7:
	d2 = 8480924
	goto b8
b9:
	d3 = 8514846
	goto ca
bD:
	*(*int32)(unsafe.Add(a, uint32(c))) = n + 16
	d8 = 0
	m.StepsLeft = b - 1
	hr = Fn5312(m, l5, d8, 8399451, c)
	a = m.M
	b = m.StepsLeft
	hs = m.ExcPending
	if hs != 0 {
		goto a
	}
	h = d8
	goto c
}
func Fn4543(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var cD, c, aO, J, ab, aP, aQ, ac, g, e, aR, cE, aS, n, ad, cF int32
	var cG, cH, w, cI, cJ, cK, x, ae, af, aT, cL, cM, j, aU, cN, cO int32
	var k, cP, K, aV, cQ, aW, ag, y, ah, ai, cR, aj, ak, al, aX, aY int32
	var aZ, a0, a1, am, an, L, cS, h, cT, N, cU, O, cV, a2, P, cW int32
	var ao, s, a3, a4, a5, a6, ap, a7, a8, a9, aq, ba, bb, cX, z, Q int32
	var ar, as, at, bc, bd, be, bf, bg, au, cY, bh, bi, R, av, aw, bj int32
	var cZ, bk, c0, c1, bl, bm, c2, c3, c4, c5, o, c6, c7, bn, d, ax int32
	var ay, bo, c8, c9, A, bp, da, bq, db, dc, dd, az, de, br, df, bs int32
	var dg, dh, di, bt, dj, dk, dl, aA, dm, bu, dn, bv, do, dp, aB, dq int32
	var bw, i, B, bx, dr, aC, by, ds, bz, dt, du, dv, bA, dw, dx, dy int32
	var t, dz, dA, bB, dB, dC, bC, dD, C, dE, dF, bD, bE, bF, dG, aD int32
	var bG, dH, S, dI, T, bH, dJ, U, bI, bJ, bK, dK, bL, bM, bN, dL int32
	var dM, dN, dO, bO, V, dP, l, dQ, dR, dS, aE, dT, bP, dU, bQ, dV int32
	var dW, dX, dY, bR, dZ, d0, D, bS, d1, bT, E, d2, d3, d4, d5, d6 int32
	var u, d7, d8, bU, d9, ea, eb, f, aF, aG, ec, W, bV, X, ed, aH int32
	var aI, bW, Y, v, ee, bX, bY, ef, bZ, p, Z, eg, b0, eh, b1, ei int32
	var ej, q, ek, b2, el, aJ, b3, em, F, b4, en, b5, eo, ep, b6, b7 int32
	var eq, b8, b9, er, es, G, et, eu, ev, ca, cb, ew, cc, ex, ey, cd int32
	var ez, aK, eA, ce, eB, eC, cf, eD, aL, eE, eF, r, eG, cg, eH, eI int32
	var ch, aM, H, ci, eJ, cj, eK, eL, ck, cl, eM, cm, cn, eN, eO, I int32
	var eP, eQ, eR, co, cp, eS, cq, cr, eT, eU, cs, eV, eW, ct, cu, eX int32
	var cv, cw, cx, eY, eZ, e0, e1, cy, aa, e2, cz, e3, e4, e5, e6, e7 int32
	var aN, e8, cA, e9, cB, fa, fb, fc, fd, cC int32
	var fe, ff, fg, fh, fi, fj, fk int64
	_ = dZ
	cD = m.G0
	c = cD - 112
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if J&6 != 0 {
		goto r
	}
	if J == 8 {
		goto r
	}
	if J != 1 {
		ab = 0
		goto s
	}
	ab = aO
s:
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)+28))
	ac = aQ + 1
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = ac
	g = l0 + 4
	e = ab
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	switch aR + -7 {
	case 0:
		goto H
	case 1:
		goto I
	default:
	case 3:
		goto J
	}
	if J != 8 {
		goto t
	}
	if aR != 0 {
		goto t
	}
	m.StepsLeft = b - 1
	Fn3620(m, l0)
	a = m.M
	b = m.StepsLeft
	eW = m.ExcPending
	if eW != 0 {
		goto a
	}
t:
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if ct != 10 {
		cv = e
		cw = ct
		goto K
	}
	cu = *(*int32)(unsafe.Add(a, uint32(e)))
	eX = int32(*(*uint8)(unsafe.Add(a, uint32(cu)+16)))
	cv = cu + 8
	cw = eX
K:
	cx = cw & 255
	switch cx {
	case 0:
		cy = 8464064
		goto u
	default:
	case 2:
		goto L
	case 3:
		goto M
	case 8:
		goto N
	}
	m.StepsLeft = b - 1
	e1 = Fn3416(m, cx)
	a = m.M
	b = m.StepsLeft
	aa = e1
j:
	*(*int32)(unsafe.Add(a, uint32(c))) = aa
	m.StepsLeft = b - 1
	Fn5353(m, 8458858, c)
	a = m.M
	b = m.StepsLeft
	e2 = m.ExcPending
	if e2 != 0 {
		goto a
	}
k:
	e6 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if e6&6 == 0 {
		goto l
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aN = l0 + e7
	e8 = int32(*(*uint8)(unsafe.Add(a, uint32(aN)+9)))
	if e8 == 0 {
		goto l
	}
	cA = *(*int32)(unsafe.Add(a, uint32(aN)))
	e9 = *(*int32)(unsafe.Add(a, uint32(cA)))
	cB = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(cA))) = cB
	if cB != 0 {
		goto l
	}
	fa = *(*int32)(unsafe.Add(a, uint32(aN)))
	m.StepsLeft = b - 1
	Fn5094(m, fa)
	a = m.M
	b = m.StepsLeft
	fb = m.ExcPending
	if fb != 0 {
		goto a
	}
l:
	fc = *(*int32)(unsafe.Add(a, uint32(l0)))
	cC = fc + 28
O:
	m.G0 = c + 112
	m.StepsLeft = b
	return cC
r:
	ab = l0 + aO
	goto s
b:
	fd = *(*int32)(unsafe.Add(a, uint32(l0)))
	cC = fd
	goto O
c:
	m.StepsLeft = b - 1
	Fn333(m, l)
	a = m.M
	b = m.StepsLeft
	e5 = m.ExcPending
	if e5 != 0 {
		goto a
	}
	goto k
P:
	cz = 0
	m.StepsLeft = b - 1
	Fn5351(m, cz, 8473677, cz)
	a = m.M
	b = m.StepsLeft
	e3 = m.ExcPending
	if e3 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5095(m, c+88)
	a = m.M
	b = m.StepsLeft
	e4 = m.ExcPending
	if e4 != 0 {
		goto a
	}
	goto c
J:
	eV = *(*int32)(unsafe.Add(a, uint32(e)))
	e = eV + 8
	goto G
I:
	dJ = *(*int32)(unsafe.Add(a, uint32(e)))
	U = *(*int32)(unsafe.Add(a, uint32(dJ)+16))
	if U == 0 {
		goto Q
	}
	bI = *(*int32)(unsafe.Add(a, uint32(U)+252))
	if bI != 0 {
		goto R
	}
Q:
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if bJ != 10 {
		bL = e
		bM = bJ
		goto S
	}
	bK = *(*int32)(unsafe.Add(a, uint32(e)))
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(bK)+16)))
	bL = bK + 8
	bM = dK
S:
	bN = bM & 255
	switch bN {
	case 0:
		bO = 8464064
		goto v
	default:
	case 2:
		goto T
	case 3:
		goto U
	case 8:
		goto V
	}
	m.StepsLeft = b - 1
	dO = Fn3416(m, bN)
	a = m.M
	b = m.StepsLeft
	V = dO
m:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = V
	m.StepsLeft = b - 1
	Fn5353(m, 8458858, c+16)
	a = m.M
	b = m.StepsLeft
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	goto k
H:
	cE = *(*int32)(unsafe.Add(a, _consts[58]))
	aS = *(*int32)(unsafe.Add(a, _consts[59]))
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	ad = *(*int32)(unsafe.Add(a, uint32(n)+24))
	if uint32((cE-aS)>>4) <= uint32(ad) {
		goto W
	}
	*(*int32)(unsafe.Add(a, _consts[59])) = aS + ad<<4
X:
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if cH&12 == 0 {
		o = n
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	cI = *(*int32)(unsafe.Add(a, uint32(w)))
	if uint32(cI) < 2 {
		o = n
		goto e
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(n)+20))
	cK = *(*int32)(unsafe.Add(a, uint32(n)+16))
	x = cK
	ae = cJ
	af = ac
	aT = 0
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ae == 0 {
		o = n
		goto e
	}
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if cL&4 == 0 {
		goto Z
	}
	j = aT
	aU = x + 16
aa:
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(x)+8)))
	if cN == 0 {
		bl = af
		goto ab
	}
	cO = *(*int32)(unsafe.Add(a, uint32(g)))
	k = *(*int32)(unsafe.Add(a, uint32(cO)+12))
	if j != 0 {
		goto ac
	}
	cP = *(*int32)(unsafe.Add(a, uint32(k)+20))
	av = cP
	aw = af
ad:
	bj = aw + -1
	if uint32(bj) < uint32(av) {
		bk = bj
		goto ae
	}
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(k)+5)))
	if cZ&64 == 0 {
		goto af
	}
	bk = av
ae:
	c0 = *(*int32)(unsafe.Add(a, uint32(k)+28))
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(c0+bk<<4)+11)))
	if c1&6 != 0 {
		goto ag
	}
af:
	bl = aw + 1
ab:
	x = aU
	ae = ae + -1
	af = bl
	aT = j
	goto Y
W:
	m.StepsLeft = b - 1
	cF = Fn3648(m, aP, aQ, ad)
	a = m.M
	b = m.StepsLeft
	cG = m.ExcPending
	if cG == 0 {
		*(*int32)(unsafe.Add(a, uint32(g))) = cF
		goto X
	}
a:
	m.StepsLeft = b
	return 0
e:
	c6 = *(*int32)(unsafe.Add(a, uint32(o)+20))
	c7 = *(*int32)(unsafe.Add(a, uint32(o)+16))
	bn = 0
	d = c7
	ax = c6
	ay = bn
	bo = bn
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ax == 0 {
		goto k
	}
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	if c8&4 == 0 {
		goto ai
	}
	A = bo
	bp = d + 16
aj:
	da = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if da == 0 {
		bH = ay
		goto w
	}
	if A == 0 {
		goto ak
	}
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = 0
	m.StepsLeft = b - 1
	bq = Fn3655(m, g, A, c+108, c+88)
	a = m.M
	b = m.StepsLeft
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	if bq != 0 {
		goto al
	}
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if dc&6 == 0 {
		goto b
	}
	dd = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	az = l0 + dd
	de = int32(*(*uint8)(unsafe.Add(a, uint32(az)+9)))
	if de == 0 {
		goto b
	}
	br = *(*int32)(unsafe.Add(a, uint32(az)))
	df = *(*int32)(unsafe.Add(a, uint32(br)))
	bs = df + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = bs
	if bs != 0 {
		goto b
	}
	dg = *(*int32)(unsafe.Add(a, uint32(az)))
	m.StepsLeft = b - 1
	Fn5094(m, dg)
	a = m.M
	b = m.StepsLeft
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	goto b
ag:
	m.StepsLeft = b - 1
	bm = Fn5221(m, w)
	a = m.M
	b = m.StepsLeft
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(e))) = bm
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(w)+4)))
	if c3&64 != 0 {
		o = bm
		goto e
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = c4 + -1
	c5 = *(*int32)(unsafe.Add(a, uint32(e)))
	o = c5
	goto e
Z:
	cM = *(*int32)(unsafe.Add(a, uint32(x)+20))
	j = cM
	aU = x + 24
	goto aa
ac:
	K = *(*int32)(unsafe.Add(a, uint32(k)+20))
	aV = *(*int32)(unsafe.Add(a, uint32(k)+28))
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if cQ == 2 {
		goto am
	}
	aW = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if aW&67108864 == 0 {
		goto an
	}
am:
	ag = aV
	y = 0
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if K == y {
		goto ap
	}
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	if j == ah {
		R = y
		goto h
	}
	ai = *(*int32)(unsafe.Add(a, uint32(j)+12))
	cR = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	if ai != cR {
		goto aq
	}
	aj = 0
	if ai == aj {
		am = aj
		goto x
	}
	ak = j + 16
	al = ah + 16
	aX = ai
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	if aY != aZ {
		goto as
	}
	a0 = 1
	a1 = aX + -1
	if a1 != 0 {
		ak = ak + a0
		al = al + a0
		aX = a1
		goto ar
	}
	am = aj
x:
	if am == 0 {
		R = y
		goto h
	}
aq:
	ag = ag + 16
	y = y + 1
	goto ao
h:
	av = K
	aw = R + 1
	goto ad
y:
	if bh&16384 != 0 {
		goto at
	}
	bi = -1
au:
	R = bi
	goto h
ap:
	cY = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bh = cY
	goto y
an:
	an = aV
	L = 0
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if K == L {
		bh = aW
		goto y
	}
	cS = *(*int32)(unsafe.Add(a, uint32(j)+12))
	h = *(*int32)(unsafe.Add(a, uint32(an)))
	if h&3 == 0 {
		s = h
		goto f
	}
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if cT != 0 {
		goto aw
	}
	Q = h - h
ax:
	if cS != Q {
		goto ay
	}
	ar = 0
	if Q == ar {
		au = ar
		goto z
	}
	as = j + 16
	at = h
	bc = Q
az:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	be = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	if bd != be {
		goto aA
	}
	bf = 1
	bg = bc + -1
	if bg != 0 {
		as = as + bf
		at = at + bf
		bc = bg
		goto az
	}
	au = ar
z:
	if au == 0 {
		R = L
		goto h
	}
ay:
	an = an + 16
	L = L + 1
	goto av
as:
	am = aY - aZ
	goto x
g:
	Q = z - h
	goto ax
f:
	a3 = s + -5
	a4 = s + -4
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a5 = 4
	a6 = a3 + a5
	ap = a4 + a5
	a7 = *(*int32)(unsafe.Add(a, uint32(ap)))
	a8 = -2139062144
	if (16843008-a7|a7)&a8 == a8 {
		a3 = a6
		a4 = ap
		goto aB
	}
	a9 = a6
	aq = ap
aC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ba = 1
	bb = a9 + ba
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	if cX != 0 {
		a9 = bb
		aq = aq + ba
		goto aC
	}
	z = bb
	goto g
aw:
	N = h + 1
	if N&3 == 0 {
		s = N
		goto f
	}
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if cU == 0 {
		z = N
		goto g
	}
	O = h + 2
	if O&3 == 0 {
		s = O
		goto f
	}
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if cV == 0 {
		z = O
		goto g
	}
	a2 = 3
	P = h + a2
	if P&a2 == 0 {
		s = P
		goto f
	}
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if cW == 0 {
		z = P
		goto g
	}
	ao = h + 4
	if ao&3 != 0 {
		z = ao
		goto g
	}
	s = ao
	goto f
aA:
	au = bd - be
	goto z
at:
	bi = K
	goto au
ai:
	c9 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	A = c9
	bp = d + 24
	goto aj
w:
	d = bp
	ax = ax + -1
	ay = bH
	bo = A
	goto ah
A:
	bx = B + -1
	dr = *(*int32)(unsafe.Add(a, uint32(g)))
	aC = *(*int32)(unsafe.Add(a, uint32(dr)+12))
	by = *(*int32)(unsafe.Add(a, uint32(aC)+20))
	if uint32(bx) < uint32(by) {
		bz = bx
		goto aD
	}
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(aC)+5)))
	if ds&64 == 0 {
		goto B
	}
	bz = by
aD:
	dt = *(*int32)(unsafe.Add(a, uint32(aC)+28))
	du = int32(*(*uint8)(unsafe.Add(a, uint32(dt+bz<<4)+11)))
	if du&6 == 0 {
		goto B
	}
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if dv != 10 {
		goto aE
	}
	bA = *(*int32)(unsafe.Add(a, uint32(d)))
	dw = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = dw + 1
	dx = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(i))) = dx
	T = B
n:
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = T + 1
	bH = base.B2i32(A != 0)
	goto w
ak:
	if ay&1 == 0 {
		goto aF
	}
	bt = 0
	m.StepsLeft = b - 1
	Fn5351(m, bt, 8473735, bt)
	a = m.M
	b = m.StepsLeft
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if dk&6 == 0 {
		goto b
	}
	dl = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aA = l0 + dl
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(aA)+9)))
	if dm == 0 {
		goto b
	}
	bu = *(*int32)(unsafe.Add(a, uint32(aA)))
	dn = *(*int32)(unsafe.Add(a, uint32(bu)))
	bv = dn + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = bv
	if bv != 0 {
		goto b
	}
	do = *(*int32)(unsafe.Add(a, uint32(aA)))
	m.StepsLeft = b - 1
	Fn5094(m, do)
	a = m.M
	b = m.StepsLeft
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	goto b
al:
	di = *(*int32)(unsafe.Add(a, uint32(c)+108))
	i = bq
	B = di
	goto A
aF:
	aB = *(*int32)(unsafe.Add(a, uint32(g)))
	dq = *(*int32)(unsafe.Add(a, uint32(aB)+28))
	*(*int32)(unsafe.Add(a, uint32(aB)+28)) = dq + 1
	bw = *(*int32)(unsafe.Add(a, uint32(c)+108))
	i = aB + bw<<4 + 32
	B = bw
	goto A
B:
	bD = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bD&65280 == 0 {
		S = d
		goto C
	}
	if bD&255 != 10 {
		aD = d
		goto aG
	}
	bE = *(*int32)(unsafe.Add(a, uint32(d)))
	bF = bE + 8
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(bE)+17)))
	if dG == 0 {
		S = bF
		goto C
	}
	aD = bF
aG:
	bG = *(*int32)(unsafe.Add(a, uint32(aD)))
	dH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = dH + 1
	S = aD
C:
	fg = *(*int64)(unsafe.Add(a, uint32(S)))
	dI = *(*int32)(unsafe.Add(a, uint32(S)+8))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = dI
	*(*int64)(unsafe.Add(a, uint32(i))) = fg
	T = B
	goto n
aE:
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if dy&12 == 0 {
		goto aH
	}
	m.StepsLeft = b - 1
	t = Fn5391(m)
	a = m.M
	b = m.StepsLeft
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(t))) = 111669149698
	fe = *(*int64)(unsafe.Add(a, uint32(d)))
	dA = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(t)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = dA
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = fe
	bB = 778
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bB
	*(*int32)(unsafe.Add(a, uint32(d))) = t
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = bB
	*(*int32)(unsafe.Add(a, uint32(i))) = t
	dB = *(*int32)(unsafe.Add(a, uint32(c)+108))
	T = dB
	goto n
aH:
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if dC == 0 {
		goto aI
	}
	bC = *(*int32)(unsafe.Add(a, uint32(d)))
	dD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = dD + 1
aI:
	m.StepsLeft = b - 1
	C = Fn5391(m)
	a = m.M
	b = m.StepsLeft
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(C))) = 111669149697
	ff = *(*int64)(unsafe.Add(a, uint32(d)))
	dF = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(C)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = dF
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = ff
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(i))) = C
	T = B
	goto n
R:
	m.StepsLeft = b - 1
	l = m.T0[bI].(func(*base.Module, int32, int32, int32) int32)(m, U, e, 0)
	a = m.M
	b = m.StepsLeft
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	if l != 0 {
		goto aJ
	}
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if dR&6 == 0 {
		goto o
	}
	dS = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aE = l0 + dS
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(aE)+9)))
	if dT == 0 {
		goto o
	}
	bP = *(*int32)(unsafe.Add(a, uint32(aE)))
	dU = *(*int32)(unsafe.Add(a, uint32(bP)))
	bQ = dU + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = bQ
	if bQ != 0 {
		goto o
	}
	dV = *(*int32)(unsafe.Add(a, uint32(aE)))
	m.StepsLeft = b - 1
	Fn5094(m, dV)
	a = m.M
	b = m.StepsLeft
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
o:
	dX = *(*int32)(unsafe.Add(a, _consts[54]))
	if dX != 0 {
		goto b
	}
	dY = *(*int32)(unsafe.Add(a, uint32(U)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = dY + 16
	bR = 0
	m.StepsLeft = b - 1
	dZ = Fn3405(m, bR, bR, 8438233, c+32)
	a = m.M
	b = m.StepsLeft
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	goto b
v:
	V = bO
	goto m
U:
	bO = 8477836
	goto v
T:
	V = 8481809
	goto m
V:
	dL = *(*int32)(unsafe.Add(a, uint32(bL)))
	dM = *(*int32)(unsafe.Add(a, uint32(dL)+16))
	dN = *(*int32)(unsafe.Add(a, uint32(dM)+4))
	V = dN + 16
	goto m
aJ:
	D = *(*int32)(unsafe.Add(a, uint32(l)+64))
	bS = *(*int32)(unsafe.Add(a, uint32(D)+20))
	if bS == 0 {
		goto aK
	}
	m.StepsLeft = b - 1
	m.T0[bS].(func(*base.Module, int32))(m, l)
	a = m.M
	b = m.StepsLeft
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
aK:
	bT = 0
	E = ac
aL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(D)+4))
	m.StepsLeft = b - 1
	d3 = m.T0[d2].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	b = m.StepsLeft
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	if d3 != 0 {
		goto c
	}
	d5 = *(*int32)(unsafe.Add(a, _consts[54]))
	if d5 != 0 {
		goto c
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(D)+8))
	m.StepsLeft = b - 1
	u = m.T0[d6].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	b = m.StepsLeft
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	d8 = *(*int32)(unsafe.Add(a, _consts[54]))
	if d8 != 0 {
		goto c
	}
	bU = *(*int32)(unsafe.Add(a, uint32(D)+12))
	if bU == 0 {
		goto p
	}
	m.StepsLeft = b - 1
	m.T0[bU].(func(*base.Module, int32, int32))(m, l, c+88)
	a = m.M
	b = m.StepsLeft
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	ea = *(*int32)(unsafe.Add(a, _consts[54]))
	if ea != 0 {
		goto c
	}
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(c)+96)))
	switch eb + -4 {
	case 0:
		goto p
	default:
		goto P
	case 2:
		goto aM
	}
D:
	eT = *(*int32)(unsafe.Add(a, uint32(D)+16))
	m.StepsLeft = b - 1
	m.T0[eT].(func(*base.Module, int32))(m, l)
	a = m.M
	b = m.StepsLeft
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
	cs = cr + 1
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = cs
	bT = cq
	E = cs
	goto aL
p:
	if bT&1 == 0 {
		goto aN
	}
	cd = 0
	m.StepsLeft = b - 1
	Fn5351(m, cd, 8473735, cd)
	a = m.M
	b = m.StepsLeft
	ez = m.ExcPending
	if ez != 0 {
		goto a
	}
	goto c
aM:
	f = *(*int32)(unsafe.Add(a, uint32(c)+88))
	aF = int32(*(*int8)(unsafe.Add(a, uint32(f)+16)))
	if 57 < aF {
		goto q
	}
	aG = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if 47 < aF {
		goto aO
	}
	if aF != 45 {
		goto q
	}
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(f)+17)))
	if uint32((ec+-58)&255) < 246 {
		goto q
	}
aO:
	W = f + 16
	bV = c + 84
	X = 0
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	aH = base.B2i32(ed == 45)
	aI = int32(*(*int8)(unsafe.Add(a, uint32(W+aH))))
	if uint32(aG) < 2 {
		goto aP
	}
	if aI == 48 {
		p = X
		goto d
	}
aP:
	bW = aG - aH
	if 10 < bW {
		p = X
		goto d
	}
	if aI < 51 {
		goto aQ
	}
	if bW == 10 {
		p = X
		goto d
	}
aQ:
	Y = aH + 1
	v = aI + -48
aR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(bV))) = v
	if aG != Y {
		goto aS
	}
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	if ee != 45 {
		goto aT
	}
	bX = 0
	if v+-1 < bX {
		p = bX
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(bV))) = 0 - v
aU:
	p = 1
d:
	if p != 0 {
		goto p
	}
q:
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = 0
	m.StepsLeft = b - 1
	Z = Fn3655(m, g, f, c+108, c+88)
	a = m.M
	b = m.StepsLeft
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	if Z != 0 {
		goto aV
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if b0&64 != 0 {
		goto c
	}
	eh = *(*int32)(unsafe.Add(a, uint32(f)))
	b1 = eh + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = b1
	if b1 != 0 {
		goto c
	}
	if b0&128 == 0 {
		goto aW
	}
	m.StepsLeft = b - 1
	Fn7239(m, f)
	a = m.M
	b = m.StepsLeft
	goto c
aS:
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(W+Y))))
	bZ = (ef + -48) & 255
	if 9 < uint32(bZ) {
		p = X
		goto d
	}
	Y = Y + 1
	v = v*10 + bZ
	goto aR
aT:
	bY = 0
	if v < bY {
		p = bY
		goto d
	}
	goto aU
i:
	cq = 1
	cr = aJ
	goto D
aX:
	m.StepsLeft = b - 1
	Fn5416(m, f)
	a = m.M
	b = m.StepsLeft
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
	goto i
aW:
	m.StepsLeft = b - 1
	Fn5416(m, f)
	a = m.M
	b = m.StepsLeft
	ex = m.ExcPending
	if ex != 0 {
		goto a
	}
	goto c
aV:
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(u)+8)))
	if ei != 10 {
		q = u
		goto aY
	}
	ej = *(*int32)(unsafe.Add(a, uint32(u)))
	q = ej + 8
aY:
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(q)+9)))
	if ek == 0 {
		goto aZ
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(q)))
	el = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = el + 1
aZ:
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+108))
	b3 = aJ + -1
	em = *(*int32)(unsafe.Add(a, uint32(g)))
	F = *(*int32)(unsafe.Add(a, uint32(em)+12))
	b4 = *(*int32)(unsafe.Add(a, uint32(F)+20))
	if uint32(b3) < uint32(b4) {
		b5 = b3
		goto a0
	}
	en = int32(*(*uint8)(unsafe.Add(a, uint32(F)+5)))
	if en&64 == 0 {
		goto E
	}
	b5 = b4
a0:
	eo = *(*int32)(unsafe.Add(a, uint32(F)+28))
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(eo+b5<<4)+11)))
	if ep&2 == 0 {
		goto E
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(F)+12))
	if b6 != 0 {
		goto a1
	}
	b7 = 8581403
	b8 = b7
	b9 = b7
a2:
	er = *(*int32)(unsafe.Add(a, uint32(F)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = b8
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = b9
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = aJ
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = er + 16
	m.StepsLeft = b - 1
	Fn5342(m, 2, 8510108, c+64)
	a = m.M
	b = m.StepsLeft
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	G = Fn5391(m)
	a = m.M
	b = m.StepsLeft
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(G))) = 111669149697
	fh = *(*int64)(unsafe.Add(a, uint32(q)))
	eu = *(*int32)(unsafe.Add(a, uint32(q)+8))
	*(*int32)(unsafe.Add(a, uint32(G)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = eu
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = fh
	*(*int32)(unsafe.Add(a, uint32(Z))) = G
	ca = 778
a3:
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = ca
	cb = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if cb&64 != 0 {
		goto i
	}
	ew = *(*int32)(unsafe.Add(a, uint32(f)))
	cc = ew + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cc
	if cc != 0 {
		goto i
	}
	if cb&128 == 0 {
		goto aX
	}
	m.StepsLeft = b - 1
	Fn7239(m, f)
	a = m.M
	b = m.StepsLeft
	goto i
E:
	ev = *(*int32)(unsafe.Add(a, uint32(q)+8))
	fi = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(Z))) = fi
	ca = ev
	goto a3
a1:
	eq = *(*int32)(unsafe.Add(a, uint32(b6)+4))
	b8 = 8550478
	b9 = eq + 16
	goto a2
aN:
	aK = E + -1
	eA = *(*int32)(unsafe.Add(a, _consts[58]))
	ce = *(*int32)(unsafe.Add(a, _consts[59]))
	if uint32(eA-ce) < 17 {
		goto a4
	}
	*(*int32)(unsafe.Add(a, _consts[59])) = ce + 16
	eB = *(*int32)(unsafe.Add(a, uint32(g)))
	aL = eB
a5:
	eE = int32(*(*uint8)(unsafe.Add(a, uint32(u)+8)))
	if eE != 10 {
		r = u
		goto a6
	}
	eF = *(*int32)(unsafe.Add(a, uint32(u)))
	r = eF + 8
a6:
	eG = int32(*(*uint8)(unsafe.Add(a, uint32(r)+9)))
	if eG == 0 {
		ch = aL
		goto a7
	}
	cg = *(*int32)(unsafe.Add(a, uint32(r)))
	eH = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = eH + 1
	eI = *(*int32)(unsafe.Add(a, uint32(g)))
	ch = eI
a7:
	aM = aL + E<<4
	H = *(*int32)(unsafe.Add(a, uint32(ch)+12))
	ci = *(*int32)(unsafe.Add(a, uint32(H)+20))
	if uint32(aK) < uint32(ci) {
		cj = aK
		goto a8
	}
	eJ = int32(*(*uint8)(unsafe.Add(a, uint32(H)+5)))
	if eJ&64 == 0 {
		goto F
	}
	cj = ci
a8:
	eK = *(*int32)(unsafe.Add(a, uint32(H)+28))
	eL = int32(*(*uint8)(unsafe.Add(a, uint32(eK+cj<<4)+11)))
	if eL&2 == 0 {
		goto F
	}
	ck = *(*int32)(unsafe.Add(a, uint32(H)+12))
	if ck != 0 {
		goto a9
	}
	cl = 8581403
	cm = cl
	cn = cl
ba:
	eN = *(*int32)(unsafe.Add(a, uint32(H)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = cn
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = cm
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = E
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = eN + 16
	m.StepsLeft = b - 1
	Fn5342(m, 2, 8510108, c+48)
	a = m.M
	b = m.StepsLeft
	eO = m.ExcPending
	if eO != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	I = Fn5391(m)
	a = m.M
	b = m.StepsLeft
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(I))) = 111669149697
	fj = *(*int64)(unsafe.Add(a, uint32(r)))
	eQ = *(*int32)(unsafe.Add(a, uint32(r)+8))
	*(*int32)(unsafe.Add(a, uint32(I)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = eQ
	*(*int64)(unsafe.Add(a, uint32(I)+8)) = fj
	*(*int32)(unsafe.Add(a, uint32(aM+32))) = I
	co = 778
bb:
	*(*int32)(unsafe.Add(a, uint32(aM+40))) = co
	cp = *(*int32)(unsafe.Add(a, uint32(g)))
	eS = *(*int32)(unsafe.Add(a, uint32(cp)+28))
	*(*int32)(unsafe.Add(a, uint32(cp)+28)) = eS + 1
	cq = 0
	cr = E
	goto D
a4:
	eC = *(*int32)(unsafe.Add(a, uint32(g)))
	m.StepsLeft = b - 1
	cf = Fn3648(m, eC, aK, 1)
	a = m.M
	b = m.StepsLeft
	eD = m.ExcPending
	if eD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = cf
	aL = cf
	goto a5
F:
	eR = *(*int32)(unsafe.Add(a, uint32(r)+8))
	fk = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(aM+32))) = fk
	co = eR
	goto bb
a9:
	eM = *(*int32)(unsafe.Add(a, uint32(ck)+4))
	cm = eM + 16
	cn = 8550478
	goto ba
u:
	aa = cy
	goto j
M:
	cy = 8477836
	goto u
L:
	aa = 8481809
	goto j
N:
	eY = *(*int32)(unsafe.Add(a, uint32(cv)))
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)+16))
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)+4))
	aa = e0 + 16
	goto j
}
func Fn4816(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bz, c, bA, bB, bC, L, bD, ai, D, N, aj, ak, bE, bF, bG, bH int32
	var r, bI, bJ, bK, bL, bM, bN, bO, al, bP, bQ, s, d, bR, am, bS int32
	var O, an, E, bT, ao, bU, bV, ap, aq, ar, P, bW, Q, bX, bY, k int32
	var as, bZ, b0, b1, at, b2, b3, au, R, b4, b5, b6, av, t, g, b7 int32
	var b8, l, aw, ax, h, ay, S, az, b9, u, ca, cb, aA, aB, cc, cd int32
	var aC, aD, ce, cf, cg, ch, ci, cj, i, ck, aE, T, cl, aF, cm, aG int32
	var cn, n, co, cp, cq, cr, aH, F, cs, ct, cu, aI, e, U, aJ, V int32
	var cv, cw, cx, v, aK, cy, aL, cz, cA, aM, cB, cC, aN, cD, cE, cF int32
	var aO, cG, aP, aQ, o, W, w, x, cH, cI, aR, aS, cJ, cK, cL, aT int32
	var aU, cM, cN, cO, cP, aV, cQ, y, cR, cS, cT, cU, cV, j, X, cW int32
	var aW, cX, aX, cY, aY, cZ, Y, G, c0, c1, c2, Z, aZ, z, a0, c3 int32
	var a1, c4, a2, c5, c6, a3, c7, aa, c8, c9, a4, ab, da, db, dc, ac int32
	var a5, dd, a6, de, df, a7, dg, dh, di, dj, dk, dl, dm, dn, do, dp int32
	var dq, dr, ds, dt, ad, du, dv, dw, dx, a8, dy, a9, dz, dA, dB, H int32
	var dC, dD, dE, dF, dG, p, dH, ba, A, bb, dI, bc, dJ, bd, dK, dL int32
	var be, dM, ae, dN, I, dO, dP, bf, dQ, dR, dS, dT, dU, dV, dW, bg int32
	var dX, dY, bh, dZ, d0, bi, d1, B, d2, bj, d3, d4, d5, bk, d6, d7 int32
	var bl, af, d8, d9, ea, q, eb, J, bm, ec, bn, ed, bo, ee, ef, ag int32
	var bp, C, bq, eg, br, eh, bs, ei, ej, bt, ek, K, bu, el, em, bv int32
	var en, bw, bx, eo, by, ah, ep, eq, er, es, f int32
	var et int64
	_, _, _, _, _, _, _, _, _ = b3, ca, cH, c9, dg, du, dV, d7, eo
	bz = m.G0
	c = bz - 48
	m.G0 = c
	bA = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(bA)+8)) = 0
	bB = int32(*(*uint8)(unsafe.Add(a, _consts[60])))
	if bB != 1 {
		f = -1
		goto b
	}
	bC = *(*int32)(unsafe.Add(a, _consts[54]))
	if bC == 0 {
		goto v
	}
	L = 0
	if l1 == L {
		f = L
		goto b
	}
	m.StepsLeft = b - 1
	Fn3458(m, l1)
	a = m.M
	b = m.StepsLeft
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	f = L
b:
	m.G0 = c + 48
	m.StepsLeft = b
	return f
v:
	if l1 != 0 {
		goto w
	}
	D = c + 24
x:
	N = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = N
	aj = 8
	ak = l0 + aj
	bE = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	m.StepsLeft = b - 1
	bF = Fn3537(m, ak, bE, N, N, D, c+aj)
	a = m.M
	b = m.StepsLeft
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	if bF != 0 {
		goto y
	}
	bH = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	m.StepsLeft = b - 1
	r = Fn3534(m, ak, bH)
	a = m.M
	b = m.StepsLeft
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = r + 16
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bJ
	m.StepsLeft = b - 1
	Fn5351(m, 0, 8435098, c)
	a = m.M
	b = m.StepsLeft
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	bL = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	Fn5416(m, bL)
	a = m.M
	b = m.StepsLeft
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(r)+4)))
	if bN&64 != 0 {
		goto c
	}
	bO = *(*int32)(unsafe.Add(a, uint32(r)))
	al = bO + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = al
	if al != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn5416(m, r)
	a = m.M
	b = m.StepsLeft
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
c:
	f = 0
	goto b
a:
	m.StepsLeft = b
	return 0
j:
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if bR&16 != 0 {
		goto z
	}
	am = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if am != 0 {
		O = 33686280
		an = am
		goto A
	}
z:
	bS = *(*int32)(unsafe.Add(a, uint32(s)+8))
	O = 33685504
	an = bS
A:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	bT = *(*int32)(unsafe.Add(a, uint32(d)+44))
	ao = E + bT + 3
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if bU == 1 {
		ar = ao
		goto B
	}
	bV = *(*int32)(unsafe.Add(a, uint32(d)+56))
	ap = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(ap) < uint32(E) {
		goto C
	}
	aq = E
D:
	ar = bV + ao - aq
B:
	P = ar << 4
	bW = *(*int32)(unsafe.Add(a, _consts[58]))
	Q = *(*int32)(unsafe.Add(a, _consts[59]))
	if uint32(P) <= uint32(bW-Q) {
		goto E
	}
	m.StepsLeft = b - 1
	bX = Fn3574(m, P)
	a = m.M
	b = m.StepsLeft
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	k = bX
	as = O | 262144
F:
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = E
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = as
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = an
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = k
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	if bZ&8 == 0 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn3601(m, d)
	a = m.M
	b = m.StepsLeft
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	b1 = *(*int32)(unsafe.Add(a, _consts[54]))
	if b1 == 0 {
		goto k
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)+44))
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(at)+26)))
	if b2&4 == 0 {
		goto G
	}
	b3 = 312
	au = *(*int32)(unsafe.Add(a, _consts[61]))
	R = *(*int32)(unsafe.Add(a, uint32(au)+8))
	b4 = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, _consts[59])) = b4
	b5 = *(*int32)(unsafe.Add(a, uint32(R)+4))
	*(*int32)(unsafe.Add(a, _consts[58])) = b5
	*(*int32)(unsafe.Add(a, _consts[61])) = R
	m.StepsLeft = b - 1
	Fn5416(m, au)
	a = m.M
	b = m.StepsLeft
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	goto c
w:
	ai = *(*int32)(unsafe.Add(a, uint32(l1)))
	if ai != 0 {
		s = l1
		d = ai
		goto j
	}
	D = l1
	goto x
y:
	bQ = *(*int32)(unsafe.Add(a, uint32(D)))
	s = D
	d = bQ
	goto j
C:
	aq = ap
	goto D
E:
	*(*int32)(unsafe.Add(a, _consts[59])) = Q + P
	k = Q
	as = O
	goto F
k:
	av = 0
	t = av
	g = av
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if uint32(b7) <= uint32(g) {
		goto I
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	l = b8 + t
	aw = g + 1
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	h = ax + t
	ay = h + 8
	S = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	if S != 0 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(l+56))) = 0
	az = *(*int32)(unsafe.Add(a, uint32(c)+44))
	b9 = *(*int32)(unsafe.Add(a, uint32(az)+24))
	*(*int32)(unsafe.Add(a, uint32(az)+24)) = b9 | 67108864
h:
	t = t + 16
	g = aw
	goto H
G:
	*(*int32)(unsafe.Add(a, _consts[59])) = at
	goto c
f:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+44))
	bp = *(*int32)(unsafe.Add(a, uint32(ag)+28))
	if bp == 0 {
		K = ag
		goto K
	}
	C = ag + 48
	bq = bp
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(C+9))))
	if eg == 0 {
		goto l
	}
	br = *(*int32)(unsafe.Add(a, uint32(C)))
	eh = *(*int32)(unsafe.Add(a, uint32(br)))
	bs = eh + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = bs
	if bs != 0 {
		goto l
	}
	ei = *(*int32)(unsafe.Add(a, uint32(C)))
	m.StepsLeft = b - 1
	Fn5094(m, ei)
	a = m.M
	b = m.StepsLeft
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
l:
	bt = bq + -1
	if bt != 0 {
		C = C + 16
		bq = bt
		goto L
	}
	ek = *(*int32)(unsafe.Add(a, uint32(c)+44))
	K = ek
K:
	bu = *(*int32)(unsafe.Add(a, uint32(K)+24))
	if bu&134217728 == 0 {
		bw = K
		bx = bu
		goto M
	}
	el = *(*int32)(unsafe.Add(a, uint32(K)+44))
	m.StepsLeft = b - 1
	Fn3653(m, el)
	a = m.M
	b = m.StepsLeft
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	bv = *(*int32)(unsafe.Add(a, uint32(c)+44))
	en = *(*int32)(unsafe.Add(a, uint32(bv)+24))
	bw = bv
	bx = en
M:
	if bx&262144 == 0 {
		goto N
	}
	eo = 312
	by = *(*int32)(unsafe.Add(a, _consts[61]))
	ah = *(*int32)(unsafe.Add(a, uint32(by)+8))
	ep = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, _consts[59])) = ep
	eq = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	*(*int32)(unsafe.Add(a, _consts[58])) = eq
	*(*int32)(unsafe.Add(a, _consts[61])) = ah
	m.StepsLeft = b - 1
	Fn5416(m, by)
	a = m.M
	b = m.StepsLeft
	er = m.ExcPending
	if er != 0 {
		goto a
	}
O:
	m.StepsLeft = b - 1
	Fn3458(m, s)
	a = m.M
	b = m.StepsLeft
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	goto c
I:
	aH = *(*int32)(unsafe.Add(a, uint32(c)+44))
	F = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if F == 0 {
		G = aH
		goto P
	}
	cs = *(*int32)(unsafe.Add(a, uint32(aH)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = cs + 1
	ct = *(*int32)(unsafe.Add(a, uint32(F)+20))
	cu = *(*int32)(unsafe.Add(a, uint32(F)+16))
	aI = 0
	e = cu
	U = aI
	aJ = aI
	V = ct
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if V != 0 {
		goto R
	}
	cv = *(*int32)(unsafe.Add(a, uint32(c)+44))
	G = cv
P:
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(G)+27)))
	if c0&4 == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(G)+32)) = 0
	m.StepsLeft = b - 1
	c1 = Fn3656(m, G)
	a = m.M
	b = m.StepsLeft
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	if c1 != -1 {
		goto m
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)+44))
	aZ = *(*int32)(unsafe.Add(a, uint32(Z)+28))
	if aZ == 0 {
		aa = Z
		goto S
	}
	z = Z + 48
	a0 = aZ
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(z+9))))
	if c3 == 0 {
		goto n
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(z)))
	c4 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a2 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = a2
	if a2 != 0 {
		goto n
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(z)))
	m.StepsLeft = b - 1
	Fn5094(m, c5)
	a = m.M
	b = m.StepsLeft
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
n:
	a3 = a0 + -1
	if a3 != 0 {
		z = z + 16
		a0 = a3
		goto T
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	aa = c7
S:
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+26)))
	if c8&4 == 0 {
		goto U
	}
	c9 = 312
	a4 = *(*int32)(unsafe.Add(a, _consts[61]))
	ab = *(*int32)(unsafe.Add(a, uint32(a4)+8))
	da = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, _consts[59])) = da
	db = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	*(*int32)(unsafe.Add(a, _consts[58])) = db
	*(*int32)(unsafe.Add(a, _consts[61])) = ab
	m.StepsLeft = b - 1
	Fn5416(m, a4)
	a = m.M
	b = m.StepsLeft
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	goto c
J:
	u = *(*int32)(unsafe.Add(a, uint32(d)+20))
	ca = base.B2i32(uint32(g) < uint32(u))
	if uint32(g) < uint32(u) {
		aA = g
		goto V
	}
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	if cb&64 == 0 {
		goto o
	}
	aA = u
V:
	aB = *(*int32)(unsafe.Add(a, uint32(d)+28))
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(aB+aA<<4)+11)))
	if cc&6 == 0 {
		goto o
	}
	if S == 10 {
		i = h
		goto d
	}
	if uint32(g) < uint32(u) {
		aC = g
		goto W
	}
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	if cd&64 == 0 {
		goto X
	}
	aC = u
W:
	aD = 4
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(aB+aC<<(uint(aD)%32))+11)))
	if ce&aD != 0 {
		i = h
		goto d
	}
X:
	m.StepsLeft = b - 1
	Fn3614(m, d, aw)
	a = m.M
	b = m.StepsLeft
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	cg = *(*int32)(unsafe.Add(a, _consts[54]))
	if cg != 0 {
		ch = *(*int32)(unsafe.Add(a, uint32(c)+44))
		*(*int32)(unsafe.Add(a, uint32(ch)+28)) = g
		goto f
	}
	aF = ax + t
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(aF+9))))
	if cm == 0 {
		goto Y
	}
	aG = *(*int32)(unsafe.Add(a, uint32(h)))
	cn = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = cn + 1
Y:
	m.StepsLeft = b - 1
	n = Fn5391(m)
	a = m.M
	b = m.StepsLeft
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(n))) = 111669149697
	cp = *(*int32)(unsafe.Add(a, uint32(aF+4)))
	cq = *(*int32)(unsafe.Add(a, uint32(ay)))
	cr = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = cq
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = cp
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = cr
	*(*int32)(unsafe.Add(a, uint32(l+56))) = 778
	*(*int32)(unsafe.Add(a, uint32(l+48))) = n
	goto h
d:
	ck = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(i)+8))
	T = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(l+48))) = T
	*(*int32)(unsafe.Add(a, uint32(l+56))) = aE
	*(*int32)(unsafe.Add(a, uint32(l+52))) = ck
	if aE&65280 == 0 {
		goto h
	}
	cl = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(T))) = cl + 1
	goto h
o:
	if S != 10 {
		i = h
		goto d
	}
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(d)+6)))
	if ci&4 != 0 {
		i = h
		goto d
	}
	cj = *(*int32)(unsafe.Add(a, uint32(h)))
	i = cj + 8
	goto d
R:
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(F)+8)))
	if cw&4 == 0 {
		goto Z
	}
	v = aJ
	aK = e + 16
aa:
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if cy == 0 {
		Y = U
		goto p
	}
	if v == 0 {
		goto ab
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	m.StepsLeft = b - 1
	aL = Fn3655(m, c+44, v, c+20, c+8)
	a = m.M
	b = m.StepsLeft
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	if aL == 0 {
		goto f
	}
	cA = *(*int32)(unsafe.Add(a, uint32(c)+20))
	o = aL
	W = cA
ac:
	w = W + -1
	x = *(*int32)(unsafe.Add(a, uint32(d)+20))
	cH = base.B2i32(uint32(w) < uint32(x))
	if uint32(w) < uint32(x) {
		aR = w
		goto ad
	}
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	if cI&64 == 0 {
		goto q
	}
	aR = x
ad:
	aS = *(*int32)(unsafe.Add(a, uint32(d)+28))
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(aS+aR<<4)+11)))
	if cJ&6 == 0 {
		goto q
	}
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if cK == 10 {
		j = e
		goto e
	}
	if uint32(w) < uint32(x) {
		aT = w
		goto ae
	}
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	if cL&64 == 0 {
		goto af
	}
	aT = x
ae:
	aU = 4
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(aS+aT<<(uint(aU)%32))+11)))
	if cM&aU != 0 {
		j = e
		goto e
	}
af:
	m.StepsLeft = b - 1
	Fn3614(m, d, W)
	a = m.M
	b = m.StepsLeft
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	cO = *(*int32)(unsafe.Add(a, _consts[54]))
	if cO != 0 {
		goto f
	}
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if cP == 0 {
		goto ag
	}
	aV = *(*int32)(unsafe.Add(a, uint32(e)))
	cQ = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = cQ + 1
ag:
	m.StepsLeft = b - 1
	y = Fn5391(m)
	a = m.M
	b = m.StepsLeft
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(y))) = 111669149697
	et = *(*int64)(unsafe.Add(a, uint32(e)))
	cS = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(y)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = cS
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = et
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(o))) = y
r:
	if v != 0 {
		Y = 1
		goto p
	}
	aX = *(*int32)(unsafe.Add(a, uint32(c)+44))
	cY = *(*int32)(unsafe.Add(a, uint32(aX)+28))
	aY = 1
	*(*int32)(unsafe.Add(a, uint32(aX)+28)) = cY + aY
	cZ = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = cZ + aY
	Y = 0
p:
	e = aK
	U = Y
	aJ = v
	V = V + -1
	goto Q
Z:
	cx = *(*int32)(unsafe.Add(a, uint32(e)+20))
	v = cx
	aK = e + 24
	goto aa
ab:
	if U&1 == 0 {
		goto ah
	}
	aM = 0
	m.StepsLeft = b - 1
	Fn5351(m, aM, 8404057, aM)
	a = m.M
	b = m.StepsLeft
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	goto f
ah:
	cC = *(*int32)(unsafe.Add(a, _consts[58]))
	aN = *(*int32)(unsafe.Add(a, _consts[59]))
	if uint32(cC-aN) < 17 {
		goto ai
	}
	*(*int32)(unsafe.Add(a, _consts[59])) = aN + 16
	cD = *(*int32)(unsafe.Add(a, uint32(c)+44))
	aP = cD
aj:
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+20))
	o = aP + aQ<<4 + 32
	W = aQ
	goto ac
ai:
	cE = *(*int32)(unsafe.Add(a, uint32(c)+44))
	cF = *(*int32)(unsafe.Add(a, uint32(c)+20))
	m.StepsLeft = b - 1
	aO = Fn3648(m, cE, cF+-1, 1)
	a = m.M
	b = m.StepsLeft
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = aO
	aP = aO
	goto aj
e:
	X = *(*int32)(unsafe.Add(a, uint32(j)))
	cW = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = aW
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = cW
	*(*int32)(unsafe.Add(a, uint32(o))) = X
	if aW&65280 == 0 {
		goto r
	}
	cX = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(X))) = cX + 1
	goto r
q:
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if cT != 10 {
		j = e
		goto e
	}
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(d)+6)))
	if cU&4 != 0 {
		j = e
		goto e
	}
	cV = *(*int32)(unsafe.Add(a, uint32(e)))
	j = cV + 8
	goto e
m:
	ac = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if ac&4194304 == 0 {
		a7 = ac
		goto ak
	}
	a5 = d + -48
	dd = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = dd + 1
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	de = *(*int32)(unsafe.Add(a, uint32(a6)+24))
	*(*int32)(unsafe.Add(a, uint32(a6)+24)) = de | ac&12582912
	df = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a7 = df
ak:
	if a7&262144 == 0 {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = 0
al:
	dg = 324
	dh = *(*int32)(unsafe.Add(a, _consts[62]))
	*(*int32)(unsafe.Add(a, _consts[62])) = 0
	di = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if di != 2 {
		goto am
	}
	dj = *(*int32)(unsafe.Add(a, _consts[63]))
	dk = *(*int32)(unsafe.Add(a, uint32(c)+44))
	dl = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	m.StepsLeft = b - 1
	Fn3645(m, dk, d, dl)
	a = m.M
	b = m.StepsLeft
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	dn = *(*int32)(unsafe.Add(a, _consts[64]))
	if dn == -1 {
		goto an
	}
	do = *(*int32)(unsafe.Add(a, uint32(c)+44))
	m.StepsLeft = b - 1
	Fn388(m, do)
	a = m.M
	b = m.StepsLeft
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
an:
	dq = *(*int32)(unsafe.Add(a, uint32(c)+44))
	dr = *(*int32)(unsafe.Add(a, _consts[65]))
	m.StepsLeft = b - 1
	m.T0[dr].(func(*base.Module, int32))(m, dq)
	a = m.M
	b = m.StepsLeft
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[63])) = dj
g:
	*(*int32)(unsafe.Add(a, _consts[62])) = dh
	bk = *(*int32)(unsafe.Add(a, uint32(c)+44))
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(bk)+26)))
	if d6&4 == 0 {
		goto ao
	}
	d7 = 312
	bl = *(*int32)(unsafe.Add(a, _consts[61]))
	af = *(*int32)(unsafe.Add(a, uint32(bl)+8))
	d8 = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, _consts[59])) = d8
	d9 = *(*int32)(unsafe.Add(a, uint32(af)+4))
	*(*int32)(unsafe.Add(a, _consts[58])) = d9
	*(*int32)(unsafe.Add(a, _consts[61])) = af
	m.StepsLeft = b - 1
	Fn5416(m, bl)
	a = m.M
	b = m.StepsLeft
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
ap:
	q = 0
	eb = *(*int32)(unsafe.Add(a, _consts[54]))
	if eb == q {
		f = q
		goto b
	}
	J = *(*int32)(unsafe.Add(a, _consts[66]))
	if J != 0 {
		goto aq
	}
	bm = 0
	m.StepsLeft = b - 1
	Fn3379(m, bm)
	a = m.M
	b = m.StepsLeft
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	f = bm
	goto b
U:
	*(*int32)(unsafe.Add(a, _consts[59])) = aa
	goto c
ar:
	m.StepsLeft = b - 1
	Fn4817(m)
	a = m.M
	b = m.StepsLeft
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
am:
	dt = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(dt)+8)) = 1
	ad = *(*int32)(unsafe.Add(a, uint32(c)+44))
	du = 320
	dv = *(*int32)(unsafe.Add(a, _consts[66]))
	*(*int32)(unsafe.Add(a, uint32(ad)+32)) = dv
	*(*int32)(unsafe.Add(a, _consts[66])) = ad
	dw = *(*int32)(unsafe.Add(a, _consts[64]))
	if dw == -1 {
		goto as
	}
	m.StepsLeft = b - 1
	Fn388(m, ad)
	a = m.M
	b = m.StepsLeft
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
as:
	a8 = *(*int32)(unsafe.Add(a, _consts[67]))
	if a8 != 0 {
		a9 = a8
		goto at
	}
	dy = *(*int32)(unsafe.Add(a, uint32(d)+52))
	a9 = dy
at:
	dz = *(*int32)(unsafe.Add(a, uint32(c)+44))
	dA = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	m.StepsLeft = b - 1
	m.T0[a9].(func(*base.Module, int32, int32))(m, dz, dA)
	a = m.M
	b = m.StepsLeft
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)+44))
	dC = *(*int32)(unsafe.Add(a, _consts[64]))
	if dC == -1 {
		p = H
		goto s
	}
	dD = *(*int32)(unsafe.Add(a, _consts[68]))
	if H != dD {
		p = H
		goto s
	}
	dE = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	m.StepsLeft = b - 1
	Fn389(m, H, dE)
	a = m.M
	b = m.StepsLeft
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	dG = *(*int32)(unsafe.Add(a, uint32(c)+44))
	p = dG
s:
	dH = *(*int32)(unsafe.Add(a, uint32(p)+32))
	*(*int32)(unsafe.Add(a, _consts[66])) = dH
	ba = *(*int32)(unsafe.Add(a, uint32(p)+28))
	if ba == 0 {
		ae = p
		goto au
	}
	A = p + 48
	bb = ba
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(A+9))))
	if dI == 0 {
		goto t
	}
	bc = *(*int32)(unsafe.Add(a, uint32(A)))
	dJ = *(*int32)(unsafe.Add(a, uint32(bc)))
	bd = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = bd
	if bd != 0 {
		goto t
	}
	dK = *(*int32)(unsafe.Add(a, uint32(A)))
	m.StepsLeft = b - 1
	Fn5094(m, dK)
	a = m.M
	b = m.StepsLeft
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
t:
	be = bb + -1
	if be != 0 {
		A = A + 16
		bb = be
		goto av
	}
	dM = *(*int32)(unsafe.Add(a, uint32(c)+44))
	ae = dM
au:
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+27)))
	if dN&8 == 0 {
		goto i
	}
	I = *(*int32)(unsafe.Add(a, uint32(ae)+44))
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(I)+4)))
	if dO&64 != 0 {
		goto i
	}
	dP = *(*int32)(unsafe.Add(a, uint32(I)))
	bf = dP + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bf
	if bf != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn5253(m, I)
	a = m.M
	b = m.StepsLeft
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
i:
	dR = *(*int32)(unsafe.Add(a, _consts[54]))
	if dR == 0 {
		goto aw
	}
	dS = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	m.StepsLeft = b - 1
	Fn5095(m, dS)
	a = m.M
	b = m.StepsLeft
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	dU = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(dU)+8)) = 0
aw:
	dV = 358
	dW = int32(*(*uint8)(unsafe.Add(a, _consts[69])))
	bg = 0
	*(*uint8)(unsafe.Add(a, _consts[69])) = uint8(bg)
	if dW&1 == bg {
		goto u
	}
	dX = int32(*(*uint8)(unsafe.Add(a, _consts[70])))
	if dX == 1 {
		goto ar
	}
	dY = 0
	bh = *(*int32)(unsafe.Add(a, _consts[71]))
	if bh == dY {
		goto u
	}
	dZ = *(*int32)(unsafe.Add(a, _consts[66]))
	m.StepsLeft = b - 1
	m.T0[bh].(func(*base.Module, int32))(m, dZ)
	a = m.M
	b = m.StepsLeft
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
u:
	bi = *(*int32)(unsafe.Add(a, uint32(c)+44))
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(bi)+26)))
	if d1&32 == 0 {
		goto g
	}
	B = *(*int32)(unsafe.Add(a, uint32(bi)+16))
	d2 = *(*int32)(unsafe.Add(a, uint32(B)))
	bj = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bj
	if bj != 0 {
		goto ax
	}
	m.StepsLeft = b - 1
	Fn3232(m, B)
	a = m.M
	b = m.StepsLeft
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	goto g
ax:
	d4 = *(*int32)(unsafe.Add(a, uint32(B)+4))
	if d4&-1008 != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn5072(m, B)
	a = m.M
	b = m.StepsLeft
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	goto g
ao:
	*(*int32)(unsafe.Add(a, _consts[59])) = bk
	goto ap
aq:
	bn = *(*int32)(unsafe.Add(a, uint32(J)+12))
	if bn == 0 {
		f = q
		goto b
	}
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(bn))))
	if ed == 1 {
		f = q
		goto b
	}
	bo = *(*int32)(unsafe.Add(a, uint32(J)))
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(bo)+24)))
	if ee == 149 {
		f = q
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[72])) = bo
	*(*int32)(unsafe.Add(a, uint32(J))) = 11253092
	f = q
	goto b
N:
	*(*int32)(unsafe.Add(a, _consts[59])) = bw
	goto O
}
func Fn5487(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var cf, g, aV, aW, B, aX, J, ab, l, ac, aY, cg, ch, ci, O, cj int32
	var ck, ad, aZ, q, y, a0, a1, ae, cl, a2, P, cm, cn, af, co, cp int32
	var cq, cr, cs, ct, C, ag, ah, ai, cu, cv, cw, cx, cy, K, cz, cA int32
	var cB, a3, cC, cD, cE, cF, cG, d, cH, v, i, k, cI, a4, cJ, a5 int32
	var cK, aj, ak, al, am, L, cL, a6, an, cM, a7, cN, a8, cO, a9, cP int32
	var ao, Q, ba, R, cQ, cR, bb, cS, ap, bc, S, cT, cU, bd, cV, cW int32
	var be, aq, bf, cX, cY, N, cZ, bg, c0, c1, c2, bh, c3, bi, c4, c5 int32
	var c6, c7, bj, c8, c9, da, db, bk, bl, ar, as, dc, dd, de, at, df int32
	var bm, bn, au, av, dg, dh, di, aw, dj, bo, ax, ay, dk, az, dl, bp int32
	var dm, dn, do, aA, dp, bq, aB, aC, dq, aD, dr, br, ds, dt, du, aE int32
	var dv, bs, dw, dx, bt, aF, z, bu, aG, aH, bv, dy, b, aI, r, dz int32
	var bw, aJ, bx, dA, by, aK, bz, dB, dC, dD, dE, dF, dG, dH, dI, dJ int32
	var dK, dL, dM, bA, bB, dN, dO, w, o, D, dP, bC, dQ, dR, dS, dT int32
	var dU, dV, dW, dX, dY, bD, dZ, d0, d1, aL, bE, d2, d3, d4, T, U int32
	var V, bF, d5, d6, bG, bH, bI, aM, bJ, bK, bL, bM, d7, f, bN, bO int32
	var s, d8, d9, W, ea, eb, bP, ec, ed, aN, bQ, ee, bR, ef, bS, bT int32
	var eg, E, F, bU, t, eh, ei, X, ej, ek, bV, el, em, aO, bW, en int32
	var bX, eo, bY, bZ, ep, j, G, b0, u, eq, er, Y, es, et, b1, eu int32
	var ev, aP, b2, ew, b3, ex, b4, n, ey, ez, p, eA, b5, eB, eC, eD int32
	var eE, eF, eG, eH, aQ, eI, eJ, eK, eL, b6, aR, b7, eM, eN, eO, b8 int32
	var eP, Z, eQ, b9, ca, H, aS, eR, aT, eS, cb, cc, eT, A, I, eU int32
	var eV, aa, aU, cd, eW, eX, h, ce, eY, x, c int32
	_, _ = cI, d7
	cf = m.G0
	g = cf - 32
	m.G0 = g
	aV = *(*int32)(unsafe.Add(a, uint32(l6)))
	*(*int32)(unsafe.Add(a, uint32(l6))) = aV + -1
	if aV < 2 {
		goto t
	}
	aW = 12
	B = l4 + aW
	aX = 8
	J = l4 + aX
	ab = g | aX
	l = l0
	ac = 0
g:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	switch aY + -118 {
	case 0:
		goto M
	case 1:
		goto N
	case 2:
		goto O
	default:
		q = l
		y = aY
	}
P:
	a0 = y + -133
	if 19 < uint32(a0) {
		goto u
	}
	a1 = int32(1) << (uint(a0) % 32)
	if a1&21 != 0 {
		goto Q
	}
	if a1&786432 == 0 {
		goto u
	}
	ae = 0
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(q)+1)))
	a2 = cl + -133
	if 4 < uint32(a2) {
		c = ae
		goto a
	}
	if int32(1)<<(uint(a2)%32)&21 == 0 {
		c = ae
		goto a
	}
	P = q + 1
R:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(P)+1)))
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(P)+2)))
	af = P + cm<<8 + cn
	co = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	if co == 120 {
		P = af
		goto R
	}
	m.StepsLeft = e - 1
	cp = Fn5487(m, af+3, l1, l2, l3, l4, l5, l6)
	a = m.M
	e = m.StepsLeft
	if cp == 0 {
		c = ae
		goto a
	}
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(y)+uint32(_consts[73]))))
	l = q + cq
	goto g
a:
	m.G0 = g + 32
	m.StepsLeft = e
	return c
t:
	c = 0
	goto a
S:
	c = 1
	goto a
O:
	O = l
T:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(O)+1)))
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(O)+2)))
	ad = O + cj<<8 + ck
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	if aZ == 120 {
		O = ad
		goto T
	}
	q = ad
	y = aZ
	goto P
N:
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(l)+5)))
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(l)+6)))
	l = l + ch<<8 + ci
	goto g
M:
	cg = int32(*(*uint8)(unsafe.Add(a, _consts[74])))
	l = l + cg
	goto g
u:
	switch y + -121 {
	case 0, 3:
		goto U
	case 1, 2:
		goto v
	default:
	}
	if y != 0 {
		goto v
	}
	cy = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	c = base.B2i32(cy != 0)
	goto a
Q:
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(y)+uint32(_consts[73]))))
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(q)+1)))
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(q)+2)))
	ag = q + cs<<8 + ct
	ai = q + cr
	C = ag
	ah = ai
V:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if cu != 120 {
		l = ah
		ac = 1
		goto g
	}
	m.StepsLeft = e - 1
	cv = Fn5487(m, ah, l1, l2, l3, l4, l5, l6)
	a = m.M
	e = m.StepsLeft
	if cv == 0 {
		goto t
	}
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(C)+1)))
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(C)+2)))
	ag = C + cw<<8 + cx
	ai = C + 3
	C = ag
	ah = ai
	goto V
v:
	d = 0
	cH = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	m.StepsLeft = e - 1
	v = Fn5486(m, q, l1, l2, cH, g)
	a = m.M
	e = m.StepsLeft
	if v == d {
		c = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l4)))
	if i == 29 {
		aF = g
		z = ab
		bu = g | aW
		aG = J
		goto w
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)))
	if k == 29 {
		aF = l4
		z = J
		bu = B
		aG = ab
		goto w
	}
	cI = base.B2i32(i == 110)
	if i == 110 {
		goto p
	}
	if k == 110 {
		goto p
	}
	if l1 != 0 {
		goto x
	}
	if i == 111 {
		goto p
	}
	if k != 111 {
		goto x
	}
p:
	if i == 110 {
		goto W
	}
	a4 = 0
	if base.B2i32(l1 == a4)&base.B2i32(i == 111) == a4 {
		goto X
	}
W:
	cJ = *(*int32)(unsafe.Add(a, uint32(J)))
	aj = ab
	ak = l5 - cJ
	al = v
	am = k
Y:
	L = 0
	switch am + -6 {
	case 0:
		goto Z
	case 1:
		a7 = L
		goto y
	case 2:
		goto aa
	case 3:
		a8 = L
		goto z
	case 4:
		goto ab
	case 5:
		a9 = L
		goto A
	default:
	}
	switch am + -110 {
	case 0, 1:
		goto ac
	case 2:
		goto ad
	default:
		c = L
		goto a
	}
U:
	K = 0
	cz = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	if cz == K {
		c = K
		goto a
	}
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(q)+1)))
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(q)+2)))
	a3 = q - (cA<<8 | cB)
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(a3))))
	switch cC + -127 {
	case 0, 1, 6:
		goto ae
	case 2, 3:
		goto af
	case 4, 5:
		c = K
		goto a
	case 7:
		goto ag
	default:
	case 10, 11, 15, 16:
		goto ah
	}
B:
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(y)+uint32(_consts[73]))))
	l = q + cG
	goto g
ah:
	cF = *(*int32)(unsafe.Add(a, uint32(l3)+180))
	if cF != 0 {
		c = K
		goto a
	}
	goto B
af:
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(a3)+3)))
	c = base.B2i32(cE != 126) & base.B2i32(ac == 0)
	goto a
ae:
	c = ac ^ 1
	goto a
ag:
	cD = *(*int32)(unsafe.Add(a, uint32(l4)))
	if uint32(cD+-29) < 2 {
		goto B
	}
	c = K
	goto a
m:
	goto S
h:
	if x == 3 {
		l = v
		goto g
	}
	goto m
w:
	if aF == g {
		goto ai
	}
	aH = l5
aj:
	bv = z + 4
	dy = *(*int32)(unsafe.Add(a, uint32(aG)))
	b = dy
	aI = aG
ak:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	r = *(*int32)(unsafe.Add(a, uint32(aF)))
	switch r + -6 {
	case 0:
		goto al
	case 1:
		goto am
	case 2:
		goto an
	case 3:
		goto ao
	case 4:
		goto ap
	case 5:
		goto aq
	case 6, 7, 8, 16, 20, 21, 22, 24:
		c = d
		goto a
	case 9, 10:
		goto ar
	case 11, 15:
		goto as
	case 12:
		goto at
	case 13:
		goto au
	case 14:
		goto av
	case 17, 19:
		goto aw
	case 18:
		goto b
	case 23:
		goto ax
	case 25:
		goto ay
	default:
	}
	switch r + -110 {
	case 0:
		goto az
	case 1:
		goto aA
	case 2:
		goto aB
	default:
		c = d
		goto a
	}
x:
	if 1 < uint32(i+-15) {
		goto aC
	}
	if k != 24 {
		goto aD
	}
	cW = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if cW != 0 {
		l = v
		goto g
	}
	goto m
X:
	if l4 == g {
		goto aE
	}
	a5 = l5
aF:
	cK = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aj = J
	ak = v - cK
	al = a5
	am = i
	goto Y
aE:
	a5 = v
	goto aF
C:
	cV = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if cV != 0 {
		l = v
		goto g
	}
	goto m
q:
	bc = 0
	S = bc
aG:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(ap+S))))
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(ak+S))))
	if cT&cU != 0 {
		c = bc
		goto a
	}
	bd = S + 1
	if bd != 32 {
		S = bd
		goto aG
	}
	goto C
ac:
	cS = *(*int32)(unsafe.Add(a, uint32(aj)))
	ap = al - cS
	goto q
r:
	if ao == 0 {
		ap = Q
		goto q
	}
	ba = 0
	R = ba
aH:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(Q+R))))
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(ak+R))))
	if (cQ^-1)&cR != 0 {
		c = ba
		goto a
	}
	bb = R + 1
	if bb != 32 {
		R = bb
		goto aH
	}
	goto C
A:
	cP = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	ao = a9
	Q = cP + 160
	goto r
ab:
	a9 = 1
	goto A
z:
	cO = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	ao = a8
	Q = cO
	goto r
aa:
	a8 = 1
	goto z
y:
	cN = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	ao = a7
	Q = cN + 64
	goto r
Z:
	a7 = 1
	goto y
ad:
	cL = *(*int32)(unsafe.Add(a, uint32(aj)))
	a6 = al - cL
	an = int32(*(*uint8)(unsafe.Add(a, uint32(a6)+2)))
	if an&4 != 0 {
		c = L
		goto a
	}
	if an&2 != 0 {
		goto aI
	}
	cM = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if cM != 0 {
		l = v
		goto g
	}
	c = (an ^ -1) & 1
	goto a
aI:
	ap = a6 + 3
	goto q
aC:
	if 16 < uint32(i+-6) {
		c = d
		goto a
	}
	if 20 < uint32(k+-6) {
		c = d
		goto a
	}
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(i*21+k)+uint32(_consts[75]))))
	if dw == 0 {
		c = d
		goto a
	}
	dx = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if dx != 0 {
		goto aJ
	}
	bt = 1
aK:
	x = bt
	goto h
aD:
	if 1 < uint32(k+-15) {
		c = d
		goto a
	}
	be = 16
	aq = base.B2i32(k == be)
	bf = base.B2i32(i == be)
	cX = *(*int32)(unsafe.Add(a, uint32(J)))
	cY = *(*int32)(unsafe.Add(a, uint32(g)+8))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(cX*14+cY)+uint32(_consts[76]))))
	switch N + -1 {
	case 0:
		goto aL
	case 1:
		goto aM
	case 2:
		goto aN
	case 3:
		goto aO
	case 4:
		goto aP
	case 5, 6, 7:
		goto aQ
	case 8, 9, 10:
		goto aR
	case 11, 12, 13:
		goto aS
	case 14, 15, 16:
	default:
		c = d
		goto a
	}
	if i != 16 {
		c = d
		goto a
	}
	aB = 0
	aC = N << 2
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(aC)+uint32(_consts[77]))))
	aD = *(*int32)(unsafe.Add(a, uint32(B)))
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(dq*30+aD)+uint32(_consts[78]))))
	if dr == aB {
		aE = aB
		goto D
	}
	br = 0
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(aC)+uint32(_consts[79]))))
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(ds*30+aD)+uint32(_consts[78]))))
	if dt == br {
		aE = br
		goto D
	}
	du = int32(*(*uint8)(unsafe.Add(a, uint32(aC)+uint32(_consts[80]))))
	aE = base.B2i32(aD != du) | base.B2i32(k != 16)
D:
	if aE != aq {
		c = aB
		goto a
	}
	dv = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if dv != 0 {
		goto aT
	}
	bs = 1
aU:
	x = bs
	goto h
aS:
	if k != 16 {
		c = d
		goto a
	}
	ax = 0
	ay = N << 2
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(ay)+uint32(_consts[81]))))
	az = *(*int32)(unsafe.Add(a, uint32(g)+12))
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(dk*30+az)+uint32(_consts[78]))))
	if dl == ax {
		aA = ax
		goto E
	}
	bp = 0
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(ay)+uint32(_consts[82]))))
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(dm*30+az)+uint32(_consts[78]))))
	if dn == bp {
		aA = bp
		goto E
	}
	do = int32(*(*uint8)(unsafe.Add(a, uint32(ay)+uint32(_consts[83]))))
	aA = base.B2i32(az != do) | base.B2i32(i != 16)
E:
	if aA != bf {
		c = ax
		goto a
	}
	dp = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if dp != 0 {
		goto aV
	}
	bq = 1
aW:
	x = bq
	goto h
aR:
	if i != 16 {
		c = d
		goto a
	}
	bn = 0
	au = *(*int32)(unsafe.Add(a, uint32(B)))
	av = N << 2
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(av)+uint32(_consts[84]))))
	if au == dg {
		aw = bn
		goto F
	}
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(av)+uint32(_consts[85]))))
	if au == dh {
		aw = 0
		goto F
	}
	di = int32(*(*uint8)(unsafe.Add(a, uint32(av)+uint32(_consts[86]))))
	aw = base.B2i32(au != di) | base.B2i32(k != 16)
F:
	if aw != aq {
		c = bn
		goto a
	}
	dj = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if dj != 0 {
		goto aX
	}
	bo = 1
aY:
	x = bo
	goto h
aQ:
	if k != 16 {
		c = d
		goto a
	}
	bl = 0
	ar = *(*int32)(unsafe.Add(a, uint32(g)+12))
	as = N << 2
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(as)+uint32(_consts[87]))))
	if ar == dc {
		at = bl
		goto G
	}
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(as)+uint32(_consts[88]))))
	if ar == dd {
		at = 0
		goto G
	}
	de = int32(*(*uint8)(unsafe.Add(a, uint32(as)+uint32(_consts[89]))))
	at = base.B2i32(ar != de) | base.B2i32(i != 16)
G:
	if at != bf {
		c = bl
		goto a
	}
	df = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if df != 0 {
		goto aZ
	}
	bm = 1
a0:
	x = bm
	goto h
aP:
	if i != 16 {
		c = d
		goto a
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	c9 = *(*int32)(unsafe.Add(a, uint32(B)))
	da = int32(*(*uint8)(unsafe.Add(a, uint32(c8*30+c9)+uint32(_consts[78]))))
	if da != base.B2i32(i == k) {
		c = d
		goto a
	}
	db = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if db != 0 {
		goto a1
	}
	bk = 1
a2:
	x = bk
	goto h
aO:
	if k != 16 {
		c = d
		goto a
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(B)))
	c5 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(c4*30+c5)+uint32(_consts[78]))))
	if c6 != base.B2i32(i == k) {
		c = d
		goto a
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if c7 != 0 {
		goto a3
	}
	bj = 1
a4:
	x = bj
	goto h
aN:
	if i == k {
		c = d
		goto a
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if c3 != 0 {
		goto a5
	}
	bi = 1
a6:
	x = bi
	goto h
aM:
	c0 = *(*int32)(unsafe.Add(a, uint32(B)))
	c1 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if base.B2i32(i == k)^base.B2i32(c0 == c1) == 0 {
		c = d
		goto a
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if c2 != 0 {
		goto a7
	}
	bh = 1
a8:
	x = bh
	goto h
aL:
	if i != 16 {
		c = d
		goto a
	}
	if aq == 0 {
		c = d
		goto a
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if cZ != 0 {
		goto a9
	}
	bg = 1
ba:
	x = bg
	goto h
a9:
	bg = 3
	goto ba
a7:
	bh = 3
	goto a8
a5:
	bi = 3
	goto a6
a3:
	bj = 3
	goto a4
a1:
	bk = 3
	goto a2
aZ:
	bm = 3
	goto a0
aX:
	bo = 3
	goto aY
aV:
	bq = 3
	goto aW
aT:
	bs = 3
	goto aU
aJ:
	bt = 3
	goto aK
ai:
	aH = v
	goto aj
bb:
	eY = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if eY != 0 {
		l = v
		goto g
	}
	goto m
b:
	ce = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	if ce != -1 {
		b = ce
		aI = aI + 4
		goto ak
	}
	goto bb
c:
	if h == 0 {
		c = d
		goto a
	}
	goto b
H:
	cd = b + -8232
	if 7 < uint32(cd) {
		goto bc
	}
	if int32(1)<<(uint(cd)%32)&131 != 0 {
		h = o
		goto c
	}
bc:
	if b == 133 {
		h = o
		goto c
	}
	if b == 160 {
		h = o
		goto c
	}
	if b == 5760 {
		h = o
		goto c
	}
	if b == 6158 {
		h = o
		goto c
	}
	if b == 8287 {
		h = o
		goto c
	}
	if b == 12288 {
		h = o
		goto c
	}
	eW = int32(*(*uint8)(unsafe.Add(a, uint32(w)+uint32(_consts[90]))))
	eX = *(*int32)(unsafe.Add(a, uint32(eW<<2)+uint32(_consts[91])))
	h = base.B2i32(r == 15) ^ base.B2i32(eX != 6)
	goto c
aB:
	d4 = *(*int32)(unsafe.Add(a, uint32(z)))
	T = aH - d4 + 2
	U = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	V = U & 1
	if 255 < uint32(b) {
		goto s
	}
	bF = U & 2
	if U&4 != 0 {
		goto bd
	}
	if bF == 0 {
		aa = V
		goto n
	}
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(T+int32(uint32(b)>>3))+1)))
	aU = int32(uint32(d5)>>(uint(b&7)%32)) & 1
I:
	if aU != 0 {
		c = d
		goto a
	}
	goto b
J:
	d2 = *(*int32)(unsafe.Add(a, uint32(z)))
	d3 = int32(*(*uint8)(unsafe.Add(a, uint32(aH-d2+int32(uint32(b)>>3)))))
	if int32(uint32(d3)>>(uint(b&7)%32))&1 == 0 {
		goto b
	}
	c = d
	goto a
az:
	if 255 < uint32(b) {
		goto b
	}
	goto J
aA:
	if uint32(b) <= 255 {
		goto J
	}
	c = d
	goto a
ar:
	bA = base.I32_div_s(b, int32(128))
	bB = 1
	dN = int32(*(*uint16)(unsafe.Add(a, uint32(bA<<(uint(bB)%32))+uint32(_consts[92]))))
	dO = int32(*(*uint16)(unsafe.Add(a, uint32(10226128+dN<<8+(b-bA<<7)<<(uint(bB)%32)))))
	w = dO * 12
	o = base.B2i32(r == 15)
	D = *(*int32)(unsafe.Add(a, uint32(bu)))
	dP = *(*int32)(unsafe.Add(a, uint32(z)))
	switch dP + -1 {
	case 0:
		goto be
	case 1:
		goto bf
	case 2:
		goto bg
	case 3:
		goto bh
	case 4:
		goto bi
	case 5:
		goto bj
	case 6, 7:
		goto bk
	case 8:
		goto bl
	case 9:
		goto bm
	default:
		c = d
		goto a
	}
aw:
	if uint32(b+-10) < 4 {
		c = d
		goto a
	}
	if uint32(b+-8232) < 2 {
		c = d
		goto a
	}
	if b != 133 {
		goto b
	}
	c = d
	goto a
av:
	if uint32(b+-10) < 4 {
		goto b
	}
	if uint32(b+-8232) < 2 {
		goto b
	}
	if b == 133 {
		goto b
	}
	c = d
	goto a
as:
	if uint32(b+-10) < 4 {
		c = d
		goto a
	}
	if uint32(b+-8232) < 2 {
		c = d
		goto a
	}
	if b != 133 {
		goto b
	}
	c = d
	goto a
at:
	if uint32(b+-8192) < 11 {
		goto b
	}
	if b == 9 {
		goto b
	}
	if b == 32 {
		goto b
	}
	if b == 160 {
		goto b
	}
	if b == 5760 {
		goto b
	}
	if b == 6158 {
		goto b
	}
	if b == 8239 {
		goto b
	}
	if b == 8287 {
		goto b
	}
	if b == 12288 {
		goto b
	}
	c = d
	goto a
au:
	if uint32(b+-8192) < 11 {
		c = d
		goto a
	}
	if b == 9 {
		c = d
		goto a
	}
	if b == 32 {
		c = d
		goto a
	}
	if b == 160 {
		c = d
		goto a
	}
	if b == 5760 {
		c = d
		goto a
	}
	if b == 6158 {
		c = d
		goto a
	}
	if b == 8239 {
		c = d
		goto a
	}
	if b == 8287 {
		c = d
		goto a
	}
	if b != 12288 {
		goto b
	}
	c = d
	goto a
ap:
	if 255 < uint32(b) {
		c = d
		goto a
	}
	dL = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(dL+b))))
	if dM&16 != 0 {
		goto b
	}
	c = d
	goto a
aq:
	if 254 < uint32(b) {
		goto b
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(dJ+b))))
	if dK&16 == 0 {
		goto b
	}
	c = d
	goto a
an:
	if 255 < uint32(b) {
		c = d
		goto a
	}
	dH = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(dH+b))))
	if dI&1 != 0 {
		goto b
	}
	c = d
	goto a
ao:
	if 255 < uint32(b) {
		goto b
	}
	dF = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(dF+b))))
	if dG&1 == 0 {
		goto b
	}
	c = d
	goto a
al:
	if 255 < uint32(b) {
		c = d
		goto a
	}
	dD = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(dD+b))))
	if dE&8 != 0 {
		goto b
	}
	c = d
	goto a
am:
	if 255 < uint32(b) {
		goto b
	}
	dB = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(dB+b))))
	if dC&8 == 0 {
		goto b
	}
	c = d
	goto a
ay:
	dA = *(*int32)(unsafe.Add(a, uint32(z)))
	by = dA
	aK = bv
bn:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	if b == by {
		goto bo
	}
	bz = *(*int32)(unsafe.Add(a, uint32(aK)))
	if bz != -1 {
		by = bz
		aK = aK + 4
		goto bn
	}
	c = d
	goto a
ax:
	dz = *(*int32)(unsafe.Add(a, uint32(z)))
	bw = dz
	aJ = bv
bp:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	if b == bw {
		c = d
		goto a
	}
	bx = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if bx != -1 {
		bw = bx
		aJ = aJ + 4
		goto bp
	}
	goto b
bo:
	if b != -1 {
		goto b
	}
	c = d
	goto a
bm:
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(w)+uint32(_consts[93]))))
	aL = 10188704 + d1<<2
bq:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	bE = *(*int32)(unsafe.Add(a, uint32(aL)))
	if uint32(bE) <= uint32(b) {
		goto br
	}
	h = o ^ 1
	goto c
bl:
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(w)+uint32(_consts[90]))))
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ<<2)+uint32(_consts[91])))
	switch d0 + -1 {
	case 0, 2:
		h = o
		goto c
	default:
	}
	h = base.B2i32(b != 95) ^ base.B2i32(r == 15)
	goto c
bk:
	if uint32(b+-8192) < 11 {
		h = o
		goto c
	}
	bD = b + -9
	if 23 < uint32(bD) {
		goto H
	}
	if int32(1)<<(uint(bD)%32)&8388639 == 0 {
		goto H
	}
	h = o
	goto c
bj:
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(w)+uint32(_consts[90]))))
	dY = *(*int32)(unsafe.Add(a, uint32(dX<<2)+uint32(_consts[91])))
	h = base.B2i32(r == 15) ^ base.B2i32(dY&-3 != 1)
	goto c
bi:
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(w)+uint32(_consts[94]))))
	if D == dU {
		h = o
		goto c
	}
	dV = int32(*(*uint16)(unsafe.Add(a, uint32(w)+uint32(_consts[95]))))
	dW = *(*int32)(unsafe.Add(a, uint32(10189440+dV&1023<<2+int32(uint32(D)>>3)&536870908)))
	h = (base.B2i32(r == 15) ^ int32(uint32(dW)>>(uint(D)%32)) ^ -1) & 1
	goto c
bh:
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(w)+uint32(_consts[94]))))
	h = base.B2i32(r == 15) ^ base.B2i32(D != dT)
	goto c
bg:
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(w)+uint32(_consts[90]))))
	h = base.B2i32(r == 15) ^ base.B2i32(D != dS)
	goto c
bf:
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(w)+uint32(_consts[90]))))
	dR = *(*int32)(unsafe.Add(a, uint32(dQ<<2)+uint32(_consts[91])))
	h = base.B2i32(r == 15) ^ base.B2i32(D != dR)
	goto c
be:
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(w)+uint32(_consts[90]))))
	switch bC + -5 {
	case 0, 4:
		h = o
		goto c
	default:
	}
	h = base.B2i32(r == 15) ^ base.B2i32(bC != 8)
	goto c
br:
	if b != bE {
		aL = aL + 4
		goto bq
	}
	h = o
	goto c
n:
	aU = aa
	goto I
s:
	bG = base.B2i32(uint32(b+-8298) < 4294967292)
	bH = 6
	bI = 10
	aM = 1
	bJ = base.I32_div_s(b, int32(128))
	if U&2 != 0 {
		goto bs
	}
	bK = aM
bt:
	bL = b + -9
	bM = b + -8232
	d7 = base.B2i32(b == 6158)
	f = T + bK
o:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	switch bN {
	case 0:
		aa = V
		goto n
	case 1:
		goto bu
	case 2:
		goto bv
	default:
	}
	n = base.B2i32(bN == 3)
	ey = int32(*(*uint16)(unsafe.Add(a, uint32(bJ<<(uint(aM)%32))+uint32(_consts[92]))))
	ez = int32(*(*uint16)(unsafe.Add(a, uint32(10226128+(b-bJ<<7)<<1+ey<<8))))
	p = ez * 12
	eA = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	switch eA {
	case 0:
		goto d
	case 1:
		goto bw
	case 2:
		goto bx
	case 3:
		goto by
	case 4:
		goto bz
	case 5:
		goto bA
	case 6:
		goto bB
	case 7, 8:
		goto bC
	case 9:
		goto bD
	default:
		aa = 0
		goto n
	case 11:
		goto bE
	case 12:
		goto bF
	case 13:
		goto bG
	case 14:
		goto bH
	case 15:
		goto bI
	case 16:
		goto bJ
	case 17:
		goto bK
	}
bd:
	if bF == 0 {
		goto s
	}
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(T+int32(uint32(b)>>3))+1)))
	if int32(uint32(d6)>>(uint(b&7)%32))&1 == 0 {
		goto s
	}
	aU = V ^ 1
	goto I
bs:
	bK = 33
	goto bt
f:
	f = f + 3
	goto o
e:
	aa = V ^ aM
	goto n
d:
	if n == 0 {
		goto f
	}
	goto e
K:
	if 7 < uint32(bM) {
		goto bL
	}
	if int32(1)<<(uint(bM)%32)&131 != 0 {
		goto d
	}
bL:
	if b == 133 {
		goto d
	}
	if b == 160 {
		goto d
	}
	if b == 5760 {
		goto d
	}
	if b == 6158 {
		goto d
	}
	if b == 12288 {
		goto d
	}
	if base.B2i32(b != 8287) == 0 {
		goto d
	}
	eU = int32(*(*uint8)(unsafe.Add(a, uint32(p)+uint32(_consts[90]))))
	eV = *(*int32)(unsafe.Add(a, uint32(eU<<2)+uint32(_consts[91])))
	if n^base.B2i32(eV != 6) == 0 {
		goto f
	}
	goto e
bM:
	if int32(1)<<(uint(bL)%32)&8388639 != 0 {
		goto d
	}
	goto K
i:
	if uint32(b) < uint32(G) {
		f = A
		goto o
	}
	if uint32(I) < uint32(b) {
		f = A
		goto o
	}
	goto e
bN:
	cc = 6
	eT = int32(*(*uint8)(unsafe.Add(a, uint32(j)+5)))
	A = j + cc
	I = Y<<24 | u<<30&1073741824 | b4<<18 | b3<<12 | b2<<(uint(cc)%32) | eT&63
	goto i
bv:
	bU = f + 2
	t = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if uint32(t) < 192 {
		j = bU
		G = t
		goto j
	}
	if t&32 != 0 {
		goto bO
	}
	eh = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	j = f + 3
	G = t<<6&1984 | eh&63
j:
	b0 = j + 1
	u = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if uint32(u) < 192 {
		A = b0
		I = u
		goto i
	}
	if u&32 != 0 {
		goto bP
	}
	eq = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	A = j + 2
	I = u<<6&1984 | eq&63
	goto i
bu:
	bO = f + 2
	s = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if 192 <= uint32(s) {
		goto bQ
	}
	E = bO
	F = s
k:
	if b != F {
		f = E
		goto o
	}
	goto e
bQ:
	if s&32 == 0 {
		d8 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
		E = f + 3
		F = s<<6&1984 | d8&63
		goto k
	}
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(bO))))
	W = d9 & 63
	if s&16 == 0 {
		ea = int32(*(*uint8)(unsafe.Add(a, uint32(f)+3)))
		E = f + 4
		F = W<<6 | s<<12&61440 | ea&63
		goto k
	}
	if s&8 == 0 {
		eb = int32(*(*uint8)(unsafe.Add(a, uint32(f)+3)))
		bP = 63
		ec = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
		E = f + 5
		F = W<<12 | s<<18&1835008 | eb&bP<<6 | ec&bP
		goto k
	}
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(f)+5)))
	aN = 63
	bQ = ed & aN
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	bR = ee & aN
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(f)+3)))
	bS = ef & aN
	if s&4 == 0 {
		bT = 6
		E = f + bT
		F = W<<18 | s<<24&50331648 | bS<<12 | bR<<(uint(bT)%32) | bQ
		goto k
	}
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(f)+6)))
	E = f + 7
	F = W<<24 | s<<30&1073741824 | bS<<18 | bR<<12 | bQ<<6 | eg&63
	goto k
bO:
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(bU))))
	X = ei & 63
	if t&16 == 0 {
		ej = int32(*(*uint8)(unsafe.Add(a, uint32(f)+3)))
		j = f + 4
		G = X<<6 | t<<12&61440 | ej&63
		goto j
	}
	if t&8 == 0 {
		ek = int32(*(*uint8)(unsafe.Add(a, uint32(f)+3)))
		bV = 63
		el = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
		j = f + 5
		G = X<<12 | t<<18&1835008 | ek&bV<<6 | el&bV
		goto j
	}
	em = int32(*(*uint8)(unsafe.Add(a, uint32(f)+5)))
	aO = 63
	bW = em & aO
	en = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	bX = en & aO
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(f)+3)))
	bY = eo & aO
	if t&4 == 0 {
		bZ = 6
		j = f + bZ
		G = X<<18 | t<<24&50331648 | bY<<12 | bX<<(uint(bZ)%32) | bW
		goto j
	}
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(f)+6)))
	j = f + 7
	G = X<<24 | t<<30&1073741824 | bY<<18 | bX<<12 | bW<<6 | ep&63
	goto j
bP:
	er = int32(*(*uint8)(unsafe.Add(a, uint32(b0))))
	Y = er & 63
	if u&16 == 0 {
		es = int32(*(*uint8)(unsafe.Add(a, uint32(j)+2)))
		A = j + 3
		I = Y<<6 | u<<12&61440 | es&63
		goto i
	}
	if u&8 == 0 {
		et = int32(*(*uint8)(unsafe.Add(a, uint32(j)+2)))
		b1 = 63
		eu = int32(*(*uint8)(unsafe.Add(a, uint32(j)+3)))
		A = j + 4
		I = Y<<12 | u<<18&1835008 | et&b1<<6 | eu&b1
		goto i
	}
	ev = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	aP = 63
	b2 = ev & aP
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(j)+3)))
	b3 = ew & aP
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(j)+2)))
	b4 = ex & aP
	if u&4 != 0 {
		goto bN
	}
	A = j + 5
	I = Y<<18 | u<<24&50331648 | b4<<12 | b3<<6 | b2
	goto i
bR:
	if n^base.B2i32(b5 != 8) != 0 {
		goto e
	}
	goto f
bK:
	if base.B2i32(uint32(b+-65313) < uint32(bH))|(base.B2i32(uint32(b+-65296) < uint32(bI))|(base.B2i32(uint32(b+-48) < uint32(bI))|base.B2i32(uint32(b&-33+-65) < uint32(bH)))) != 0 {
		goto d
	}
	if base.B2i32(uint32(b+-65351) < 4294967290)^n == 0 {
		goto f
	}
	goto e
bJ:
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(p)+uint32(_consts[90]))))
	cb = *(*int32)(unsafe.Add(a, uint32(eS<<2)+uint32(_consts[91])))
	if base.B2i32(cb != 4)&(base.B2i32(127 < uint32(b))|base.B2i32(cb != 5))^n == 0 {
		goto f
	}
	goto e
bI:
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(p)+uint32(_consts[90]))))
	if uint32((aS+-29)&255) <= 253 {
		goto bS
	}
	aT = 0
L:
	if aT != n {
		goto f
	}
	goto e
bH:
	Z = 0
	eQ = int32(*(*uint8)(unsafe.Add(a, uint32(p)+uint32(_consts[90]))))
	b9 = eQ & 255
	ca = *(*int32)(unsafe.Add(a, uint32(b9<<2)+uint32(_consts[91])))
	if ca == 6 {
		H = Z
		goto l
	}
	if ca != 0 {
		goto bT
	}
	if b9 != 1 {
		H = Z
		goto l
	}
	if b == 1564 {
		H = Z
		goto l
	}
	if b == 6158 {
		H = Z
		goto l
	}
	H = bG
l:
	if H != n {
		goto f
	}
	goto e
bG:
	eO = int32(*(*uint16)(unsafe.Add(a, uint32(p)+uint32(_consts[96]))))
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	eP = *(*int32)(unsafe.Add(a, uint32(10190208+eO&4095<<2+int32(uint32(b8)>>3)&28)))
	if (n^int32(uint32(eP)>>(uint(b8)%32)))&1 != 0 {
		goto f
	}
	goto e
bF:
	eM = int32(*(*uint16)(unsafe.Add(a, uint32(p)+uint32(_consts[95]))))
	eN = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	if n^base.B2i32(int32(uint32(eM)>>11) != eN) == 0 {
		goto f
	}
	goto e
bE:
	if 159 < uint32(b) {
		goto bU
	}
	if b == 36 {
		goto d
	}
	if b == 64 {
		goto d
	}
	if base.B2i32(b != 96)^n == 0 {
		goto f
	}
	goto e
bD:
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(p)+uint32(_consts[90]))))
	b7 = *(*int32)(unsafe.Add(a, uint32(aR<<2)+uint32(_consts[91])))
	if b7 == 1 {
		goto d
	}
	if aR == 12 {
		goto d
	}
	if b7 == 3 {
		goto d
	}
	if n^base.B2i32(aR != 16) == 0 {
		goto f
	}
	goto e
bC:
	if uint32(b+-8192) < 11 {
		goto d
	}
	if base.B2i32(23 < uint32(bL)) == 0 {
		goto bM
	}
	goto K
bB:
	eL = int32(*(*uint8)(unsafe.Add(a, uint32(p)+uint32(_consts[90]))))
	b6 = *(*int32)(unsafe.Add(a, uint32(eL<<2)+uint32(_consts[91])))
	if b6 == 1 {
		goto d
	}
	if n^base.B2i32(b6 != 3) == 0 {
		goto f
	}
	goto e
bA:
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	eI = int32(*(*uint8)(unsafe.Add(a, uint32(p)+uint32(_consts[94]))))
	if aQ == eI {
		goto d
	}
	eJ = int32(*(*uint16)(unsafe.Add(a, uint32(p)+uint32(_consts[95]))))
	eK = *(*int32)(unsafe.Add(a, uint32(10189440+eJ&1023<<2+int32(uint32(aQ)>>3)&28)))
	if (n^int32(uint32(eK)>>(uint(aQ)%32)))&1 != 0 {
		goto f
	}
	goto e
bz:
	eG = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	eH = int32(*(*uint8)(unsafe.Add(a, uint32(p)+uint32(_consts[94]))))
	if n^base.B2i32(eG != eH) == 0 {
		goto f
	}
	goto e
by:
	eE = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	eF = int32(*(*uint8)(unsafe.Add(a, uint32(p)+uint32(_consts[90]))))
	if n^base.B2i32(eE != eF) == 0 {
		goto f
	}
	goto e
bx:
	eB = int32(*(*uint8)(unsafe.Add(a, uint32(p)+uint32(_consts[90]))))
	eC = *(*int32)(unsafe.Add(a, uint32(eB<<2)+uint32(_consts[91])))
	eD = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	if n^base.B2i32(eC != eD) == 0 {
		goto f
	}
	goto e
bw:
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(p)+uint32(_consts[90]))))
	switch b5 + -5 {
	case 0, 4:
		goto d
	default:
		goto bR
	}
bU:
	if base.B2i32(b&-2048 == 55296)^n == 0 {
		goto f
	}
	goto e
bT:
	H = 1
	goto l
bS:
	eR = *(*int32)(unsafe.Add(a, uint32(aS<<2)+uint32(_consts[91])))
	if eR != 0 {
		aT = 1
		goto L
	}
	aT = base.B2i32(aS == 1) & (base.B2i32(b != 1564) & bG)
	goto L
}
func Fn5497(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ch, e, i, aa, j, n, a4, ci, cj, ab, a5, ck, a6, cl, a7, cm int32
	var cn, ar, a8, co, a9, cp, ba, bb, bc, bd, cq, f, g, h, N, ac int32
	var cr, ad, cs, r, as, be, ct, cu, bf, cv, cw, bg, bh, bi, bj, bk int32
	var ae, y, bl, s, af, cx, bm, at, bn, cy, au, ag, av, cz, bo, cA int32
	var bp, ah, bq, O, br, ai, aw, cB, bs, B, cC, z, P, bt, bu, bv int32
	var ax, bw, bx, ay, az, t, k, by, Q, cD, cE, bz, cF, aj, bA, aA int32
	var cG, bB, u, bC, cH, bD, A, R, aB, bE, aC, aD, aE, v, l, bF int32
	var S, cI, bG, cJ, T, bH, bI, bJ, ak, aF, cK, U, aG, bK, bL, aH int32
	var bM, bN, bO, aI, al, cL, cM, am, an, aJ, bP, o, aK, V, bQ, bR int32
	var C, aL, ao, D, bS, cN, aM, bT, bU, bV, aN, W, aO, aP, cO, p int32
	var w, bW, bX, aQ, aR, bY, bZ, E, F, G, aS, cP, X, aT, cQ, b0 int32
	var b1, H, aU, ap, I, b2, cR, aV, b3, b4, b5, aW, Y, aX, aY, cS int32
	var q, x, b6, b7, aZ, a0, b8, b9, J, K, L, a1, cT, ca, cb, cc int32
	var cU, cd, cV, ce, cW, cf, a2, Z, cg, a3, c, d, cX, aq int32
	ch = m.G0
	e = ch - 16
	m.G0 = e
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	if uint32(i) < uint32(l1) {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 101
	aq = 0
g:
	m.G0 = e + 16
	m.StepsLeft = b
	return aq
ab:
	aa = i + 1
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aa
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	n = l4 & 524288
	if n == 0 {
		f = aa
		g = j
		goto b
	}
	if uint32(j) < 192 {
		f = aa
		g = j
		goto b
	}
	if j&32 != 0 {
		goto ac
	}
	a4 = i + 2
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = a4
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	f = a4
	g = j<<6&1984 | ci&63
b:
	h = 0
	*(*int32)(unsafe.Add(a, uint32(l3))) = h
	if uint32(g+-123) < 4294967221 {
		c = h
		d = g
		goto a
	}
	N = g + -48
	ac = int32(*(*int16)(unsafe.Add(a, uint32(N<<1)+uint32(_consts[97]))))
	if ac == 0 {
		goto ad
	}
	if ac < 1 {
		goto ae
	}
	if N == 66 {
		goto af
	}
	c = h
	d = ac
a:
	cX = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(l0))) = cX
	*(*int32)(unsafe.Add(a, uint32(l2))) = d
	aq = c
	goto g
ac:
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	ab = cj & 63
	if j&16 == 0 {
		a5 = i + 3
		*(*int32)(unsafe.Add(a, uint32(e)+12)) = a5
		ck = int32(*(*uint8)(unsafe.Add(a, uint32(i)+2)))
		f = a5
		g = ab<<6 | j<<12&61440 | ck&63
		goto b
	}
	if j&8 == 0 {
		a6 = i + 4
		*(*int32)(unsafe.Add(a, uint32(e)+12)) = a6
		cl = int32(*(*uint8)(unsafe.Add(a, uint32(i)+2)))
		a7 = 63
		cm = int32(*(*uint8)(unsafe.Add(a, uint32(i)+3)))
		f = a6
		g = ab<<12 | j<<18&1835008 | cl&a7<<6 | cm&a7
		goto b
	}
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	ar = 63
	a8 = cn & ar
	co = int32(*(*uint8)(unsafe.Add(a, uint32(i)+3)))
	a9 = co & ar
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(i)+2)))
	ba = cp & ar
	if j&4 == 0 {
		bb = i + 5
		*(*int32)(unsafe.Add(a, uint32(e)+12)) = bb
		f = bb
		g = ab<<18 | j<<24&50331648 | ba<<12 | a9<<6 | a8
		goto b
	}
	bc = 6
	bd = i + bc
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = bd
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(i)+5)))
	f = bd
	g = ab<<24 | j<<30&1073741824 | ba<<18 | a9<<12 | a8<<(uint(bc)%32) | cq&63
	goto b
l:
	c = ad
	d = 78
	goto a
h:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = a3 + 1
	c = 29
	d = y
	goto a
m:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = cg
	if n == 0 {
		goto ag
	}
	if uint32(Z) < 1114112 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 177
c:
	c = h
	d = Z
	goto a
n:
	if l1-f < 4 {
		c = h
		d = y
		goto a
	}
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(bl)+uint32(_consts[98]))))
	if cc == 255 {
		c = h
		d = y
		goto a
	}
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(cU)+uint32(_consts[98]))))
	if cd == 255 {
		c = h
		d = y
		goto a
	}
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(cV)+uint32(_consts[98]))))
	if ce == 255 {
		c = h
		d = y
		goto a
	}
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(f)+3)))
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(cW)+uint32(_consts[98]))))
	if cf == 255 {
		c = h
		d = y
		goto a
	}
	a2 = 4
	Z = (cd<<(uint(a2)%32)|cc<<8|ce)<<(uint(a2)%32) | cf
	cg = f + a2
	goto m
ai:
	if ae == 0 {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 137
aj:
	c = h
	d = 85
	goto a
ak:
	o = 103
	if l6 != 0 {
		c = h
		d = o
		goto a
	}
	if uint32(f) < uint32(l1) {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 157
	c = h
	d = o
	goto a
o:
	am = 0
	an = N
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aJ = f + am
	if 1 < uint32(am) {
		goto i
	}
	if uint32(l1) <= uint32(aJ) {
		goto i
	}
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(aJ))))
	if bP&248 != 48 {
		goto i
	}
	am = am + 1
	an = an<<3 + bP + -48
	goto am
an:
	if l6 != 0 {
		goto p
	}
	bI = f + -1
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = bI
	bJ = e + 12
	ak = 0
	aF = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = ak
	if uint32(l1) <= uint32(aF) {
		aI = ak
		goto q
	}
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	if 9 < uint32((cK+-48)&255) {
		aI = ak
		goto q
	}
	U = aF
	aG = 0
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(l1) <= uint32(U) {
		goto r
	}
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if 9 < uint32((bK+-48)&255) {
		goto r
	}
	bL = U + 1
	aH = aG*10 + bK + -48
	if uint32(aH) <= 214748363 {
		U = bL
		aG = aH
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = ak
	bM = bL
	bN = 0
	bO = aH
ap:
	*(*int32)(unsafe.Add(a, uint32(e+4))) = bO
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bM
	aI = bN
q:
	if aI == 0 {
		goto s
	}
	al = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if al < 10 {
		goto t
	}
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(bI))))
	if 55 < uint32(cL) {
		goto aq
	}
	cM = *(*int32)(unsafe.Add(a, uint32(l7)+112))
	if cM < al {
		goto s
	}
aq:
	if uint32(al) < 65536 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 161
	c = 0
	d = g
	goto a
ar:
	if uint32(l1) <= uint32(f) {
		bB = f
		goto as
	}
	aA = f + 1
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aA
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if cG == 123 {
		goto at
	}
	bB = aA
as:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 155
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = bB + -1
au:
	c = 0
	d = 111
	goto a
u:
	c = ah
	d = 0
	goto a
j:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = B
	if uint32(l1) <= uint32(B) {
		goto v
	}
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if cC == 125 {
		goto v
	}
	z = B
	P = 0
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(l1) <= uint32(z) {
		goto x
	}
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(bt)+uint32(_consts[98]))))
	if bu == 255 {
		goto x
	}
	bv = z + 1
	if P != 0 {
		goto av
	}
	if bt == 48 {
		z = bv
		P = 0
		goto w
	}
av:
	ax = P << 4
	bw = ax | bu
	if base.B2i32(n != 0)&base.B2i32(1114111 < uint32(ax)) != 0 {
		goto aw
	}
	bx = 0
	if base.B2i32(n == bx)&base.B2i32(255 < uint32(ax)) == bx {
		z = bv
		P = bw
		goto w
	}
aw:
	ay = z + 1
	az = 0
	t = bw
ax:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ay
	k = ay
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(l1) <= uint32(k) {
		goto az
	}
	by = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if by == 32 {
		goto aA
	}
	if by != 9 {
		goto aB
	}
aA:
	k = k + 1
	goto ay
y:
	switch g + -48 {
	case 0:
		goto o
	case 1, 2, 3, 4, 5, 6, 7, 8, 9:
		goto an
	case 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 23, 24, 25, 26, 27:
		goto f
	case 22, 28:
		goto z
	default:
	}
	switch g + -99 {
	case 0:
		goto aC
	case 1, 2, 3:
		goto f
	case 4:
		goto ak
	default:
	}
	switch g + -108 {
	case 0:
		goto z
	case 1, 2:
		goto f
	case 3:
		goto ar
	default:
	}
	switch g + -117 {
	case 0:
		goto aD
	case 1, 2:
		goto f
	case 3:
		goto aE
	default:
	}
	if g == 85 {
		goto ai
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 103
	*(*int32)(unsafe.Add(a, uint32(l0))) = f + -1
	aq = 0
	goto g
af:
	if l5&16 != 0 {
		goto aF
	}
	bk = 13
aG:
	c = h
	d = bk
	goto a
ad:
	bh = l5 & 32
	if l7 == 0 {
		goto aH
	}
	ae = base.B2i32(bh|l4&2 == 0)
	goto y
ae:
	if l7 == 0 {
		goto A
	}
	if g&95 == 80 {
		goto aI
	}
	if N != 40 {
		goto A
	}
aI:
	cr = *(*int32)(unsafe.Add(a, uint32(l7)+108))
	*(*int32)(unsafe.Add(a, uint32(l7)+108)) = cr | 1048576
A:
	if N != 30 {
		c = 0 - ac
		d = g
		goto a
	}
	ad = 12
	if uint32(l1) <= uint32(f) {
		goto l
	}
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if cs != 123 {
		goto l
	}
	r = f + 1
	as = f ^ -1 + l1
aJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(l1) <= uint32(r) {
		goto B
	}
	be = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if be == 32 {
		goto aK
	}
	if be != 9 {
		goto B
	}
aK:
	r = r + 1
	as = as + -1
	goto aJ
B:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = r
	if as < 2 {
		goto k
	}
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if ct != 85 {
		goto k
	}
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(r+1))))
	if cu != 43 {
		goto k
	}
	if n != 0 {
		goto aL
	}
	bg = 193
aM:
	*(*int32)(unsafe.Add(a, uint32(l3))) = bg
	c = ad
	d = g
	goto a
aL:
	B = r + 2
	goto j
k:
	bf = 0
	m.StepsLeft = b - 1
	cv = Fn5498(m, e+8, l1, bf, bf, l3)
	a = m.M
	b = m.StepsLeft
	if cv != 0 {
		c = ad
		d = g
		goto a
	}
	cw = *(*int32)(unsafe.Add(a, uint32(l3)))
	if cw != 0 {
		c = ad
		d = g
		goto a
	}
	bg = 137
	goto aM
aH:
	bi = g + -99
	if 21 < uint32(bi) {
		goto aN
	}
	bj = 1
	if bj<<(uint(bi)%32)&2101249 != 0 {
		ae = bj
		goto y
	}
aN:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 103
	aq = 0
	goto g
aF:
	bk = 10
	goto aG
aE:
	if ae != 0 {
		goto aO
	}
	av = 120
	if l1-f < 2 {
		c = h
		d = av
		goto a
	}
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(cz)+uint32(_consts[98]))))
	if bo == 255 {
		c = h
		d = av
		goto a
	}
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(cA)+uint32(_consts[98]))))
	if bp == 255 {
		c = h
		d = av
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = f + 2
	c = h
	d = bo<<4 | bp
	goto a
aC:
	if uint32(f) < uint32(l1) {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 102
	c = h
	d = 99
	goto a
aD:
	if ae == 0 {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 137
	c = h
	d = 117
	goto a
z:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 137
	c = 0
	d = g
	goto a
aQ:
	y = 117
	if uint32(l1) <= uint32(f) {
		c = h
		d = y
		goto a
	}
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if bh == 0 {
		goto n
	}
	if bl != 123 {
		goto n
	}
	s = f + 1
	af = 0
aR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if !(uint32(s) < uint32(l1)) {
		a3 = f
		goto h
	}
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(cx)+uint32(_consts[98]))))
	if bm == 255 {
		at = f
		goto aS
	}
	if uint32(af) < 268435456 {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 177
	at = s
aS:
	bn = s + -1
	if bn == at {
		a3 = bn
		goto h
	}
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if cy != 125 {
		a3 = at
		goto h
	}
	Z = af
	cg = s + 1
	goto m
aT:
	s = s + 1
	af = af<<4 | bm
	goto aR
aP:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if uint32((au+-97)&255) < 26 {
		goto aU
	}
	ag = au
aV:
	if !(4294967200 < uint32(ag+-127)) {
		*(*int32)(unsafe.Add(a, uint32(l3))) = 168
		c = h
		d = ag
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = f + 1
	c = h
	d = ag ^ 64
	goto a
aU:
	ag = au + -32
	goto aV
aO:
	ah = 0
	if uint32(l1) <= uint32(f) {
		goto u
	}
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if bq != 123 {
		goto aW
	}
	O = f + 1
aX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(O) < uint32(l1) {
		goto aY
	}
	B = l1
	goto j
aW:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(bq)+uint32(_consts[98]))))
	if ai == 255 {
		goto u
	}
	aw = f + 1
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aw
	if uint32(l1) <= uint32(aw) {
		c = ah
		d = ai
		goto a
	}
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(cB)+uint32(_consts[98]))))
	if bs == 255 {
		c = ah
		d = ai
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = f + 2
	c = ah
	d = ai<<4 | bs
	goto a
aY:
	br = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if br == 32 {
		goto aZ
	}
	if br != 9 {
		B = O
		goto j
	}
aZ:
	O = O + 1
	goto aX
x:
	ay = z
	az = 1
	t = P
	goto ax
v:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 178
	c = 0
	d = g
	goto a
C:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 167
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = bA + -1
	c = 0
	d = t
	goto a
a0:
	bz = k + 1
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = bz
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if cF != 125 {
		bA = bz
		goto C
	}
	aj = 0
	if l5&1 != 0 {
		c = aj
		d = t
		goto a
	}
	if n == 0 {
		c = aj
		d = t
		goto a
	}
	if t&-2048 != 55296 {
		c = aj
		d = t
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 173
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = k
	c = aj
	d = t
	goto a
D:
	Q = k
a1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(l1) <= uint32(Q) {
		goto E
	}
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(cD)+uint32(_consts[98]))))
	if cE == 255 {
		goto E
	}
	Q = Q + 1
	goto a1
aB:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = k
	if az != 0 {
		goto a0
	}
	goto D
az:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = k
	if az == 0 {
		goto D
	}
	bA = k
	goto C
E:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 134
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = Q
	c = 0
	d = t
	goto a
F:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aD
	l = aD
a2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(l1) <= uint32(l) {
		goto a3
	}
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if bF == 32 {
		goto a4
	}
	if bF != 9 {
		goto a5
	}
a4:
	l = l + 1
	goto a2
G:
	aD = A
	aE = 1
	v = R
	goto F
at:
	u = aA
a6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(l1) <= uint32(u) {
		goto a7
	}
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if bC == 32 {
		goto a8
	}
	if bC != 9 {
		goto a9
	}
a8:
	u = u + 1
	goto a6
H:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 178
	goto au
a7:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = u
	goto H
a9:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = u
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if cH == 125 {
		goto H
	}
	if n != 0 {
		goto ba
	}
	bD = 255
bb:
	A = u
	R = 0
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(l1) <= uint32(A) {
		goto G
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if aB&248 != 48 {
		goto G
	}
	bE = A + 1
	if R != 0 {
		goto bc
	}
	if aB == 48 {
		A = bE
		R = 0
		goto I
	}
bc:
	aC = aB + R<<3 + -48
	if uint32(aC) <= uint32(bD) {
		A = bE
		R = aC
		goto I
	}
	aD = A + 1
	aE = 0
	v = aC
	goto F
ba:
	bD = 1114111
	goto bb
J:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 164
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = bH + -1
	c = 0
	d = v
	goto a
bd:
	bG = l + 1
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = bG
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if cJ != 125 {
		bH = bG
		goto J
	}
	T = 0
	if n == T {
		c = T
		d = v
		goto a
	}
	if l5&1 != 0 {
		c = T
		d = v
		goto a
	}
	if v&-2048 != 55296 {
		c = T
		d = v
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 173
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l
	c = T
	d = v
	goto a
K:
	S = l
be:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(l1) <= uint32(S) {
		goto L
	}
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if cI&248 != 48 {
		goto L
	}
	S = S + 1
	goto be
a5:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l
	if aE != 0 {
		goto bd
	}
	goto K
a3:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l
	if aE == 0 {
		goto K
	}
	bH = l
	goto J
L:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 134
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = S
	c = 0
	d = v
	goto a
p:
	if 55 < uint32(g) {
		c = 0
		d = g
		goto a
	}
	goto o
s:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = f
	goto p
r:
	bM = U
	bN = 1
	bO = aG
	goto ap
t:
	c = 0 - al
	d = g
	goto a
i:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aJ
	if n != 0 {
		goto M
	}
	if uint32(an) < 256 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 151
M:
	c = 0
	d = an
	goto a
al:
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if aK == 39 {
		goto N
	}
	if aK == 60 {
		goto N
	}
	if aK != 123 {
		goto bf
	}
	V = f + 1
bg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(l1) <= uint32(V) {
		goto O
	}
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if bQ == 32 {
		goto bh
	}
	if bQ != 9 {
		goto O
	}
bh:
	V = V + 1
	goto bg
N:
	c = 27
	d = o
	goto a
P:
	ca = 0
	cb = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if ca < cb {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 115
	c = ca
	d = o
	goto a
bf:
	b1 = e + 12
	H = *(*int32)(unsafe.Add(a, uint32(l7)+112))
	aU = 65535
	ap = 0
	I = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = ap
	if H < ap {
		goto Q
	}
	if uint32(l1) <= uint32(I) {
		goto Q
	}
	b2 = 0
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	switch cR + -43 {
	case 0:
		goto bj
	default:
		aW = aU
		Y = I
		aX = b2
		aY = b2
	case 2:
		goto bk
	}
R:
	if uint32(l1) <= uint32(Y) {
		a1 = ap
		goto S
	}
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	if 9 < uint32((cS+-48)&255) {
		a1 = ap
		goto S
	}
	q = Y
	x = 0
bl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(l1) <= uint32(q) {
		goto T
	}
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if 9 < uint32((b6+-48)&255) {
		goto T
	}
	b7 = q + 1
	aZ = x*10 + b6 + -48
	if uint32(aZ) <= uint32(aW) {
		q = b7
		x = aZ
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 161
	J = b7
	K = 0
	L = aZ
d:
	*(*int32)(unsafe.Add(a, uint32(e+4))) = L
	*(*int32)(unsafe.Add(a, uint32(b1))) = J
	a1 = K
S:
	if a1 != 0 {
		goto P
	}
	cT = *(*int32)(unsafe.Add(a, uint32(l3)))
	if cT != 0 {
		c = h
		d = o
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 157
	c = h
	d = o
	goto a
O:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = V
	bR = e + 8
	C = *(*int32)(unsafe.Add(a, uint32(l7)+112))
	aL = 65535
	ao = 0
	D = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = ao
	if C < ao {
		goto U
	}
	if uint32(l1) <= uint32(D) {
		goto U
	}
	bS = 0
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	switch cN + -43 {
	case 0:
		goto bm
	default:
		aN = aL
		W = D
		aO = bS
		aP = bS
	case 2:
		goto bn
	}
V:
	if uint32(l1) <= uint32(W) {
		aS = ao
		goto W
	}
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	if 9 < uint32((cO+-48)&255) {
		aS = ao
		goto W
	}
	p = W
	w = 0
bo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(l1) <= uint32(p) {
		goto X
	}
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if 9 < uint32((bW+-48)&255) {
		goto X
	}
	bX = p + 1
	aQ = w*10 + bW + -48
	if uint32(aQ) <= uint32(aN) {
		p = bX
		w = aQ
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 161
	E = bX
	F = 0
	G = aQ
e:
	*(*int32)(unsafe.Add(a, uint32(e+4))) = G
	*(*int32)(unsafe.Add(a, uint32(bR))) = E
	aS = F
W:
	if aS == 0 {
		goto bp
	}
	cP = *(*int32)(unsafe.Add(a, uint32(e)+8))
	X = cP
bq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(l1) <= uint32(X) {
		goto br
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if aT == 9 {
		goto Y
	}
	if aT == 32 {
		goto Y
	}
	if aT == 125 {
		goto bs
	}
br:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 157
	c = 0
	d = o
	goto a
bp:
	cQ = *(*int32)(unsafe.Add(a, uint32(l3)))
	if cQ != 0 {
		goto bt
	}
	b0 = 28
bu:
	c = b0
	d = o
	goto a
Z:
	aN = aL
	W = bU
	aO = bV
	aP = 0
	goto V
U:
	bU = D
	bV = 0
	goto Z
bn:
	bT = 1
	bU = D + bT
	bV = bT
	goto Z
bm:
	aM = 1
	aN = aL - C
	W = D + aM
	aO = aM
	aP = aM
	goto V
X:
	aR = 1
	if base.B2i32(C < 0)|(aO^aR) != 0 {
		E = p
		F = aR
		G = w
		goto e
	}
	if w == 0 {
		*(*int32)(unsafe.Add(a, uint32(l3))) = 126
		bY = 0
		E = p
		F = bY
		G = bY
		goto e
	}
	if aP != 0 {
		E = p
		F = aR
		G = w + C
		goto e
	}
	if !(w <= C) {
		*(*int32)(unsafe.Add(a, uint32(l3))) = 115
		E = p
		F = 0
		G = w
		goto e
	}
	bZ = 1
	E = p
	F = bZ
	G = C - w + bZ
	goto e
Y:
	X = X + 1
	goto bq
bs:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = X + 1
	goto P
bt:
	b0 = 0
	goto bu
aa:
	aW = aU
	Y = b4
	aX = b5
	aY = 0
	goto R
Q:
	b4 = I
	b5 = 0
	goto aa
bk:
	b3 = 1
	b4 = I + b3
	b5 = b3
	goto aa
bj:
	aV = 1
	aW = aU - H
	Y = I + aV
	aX = aV
	aY = aV
	goto R
T:
	a0 = 1
	if base.B2i32(H < 0)|(aX^a0) != 0 {
		J = q
		K = a0
		L = x
		goto d
	}
	if x == 0 {
		*(*int32)(unsafe.Add(a, uint32(l3))) = 126
		b8 = 0
		J = q
		K = b8
		L = b8
		goto d
	}
	if aY != 0 {
		J = q
		K = a0
		L = x + H
		goto d
	}
	if !(x <= H) {
		*(*int32)(unsafe.Add(a, uint32(l3))) = 115
		J = q
		K = 0
		L = x
		goto d
	}
	b9 = 1
	J = q
	K = b9
	L = H - x + b9
	goto d
bi:
	c = 0 - cb
	d = o
	goto a
ag:
	if uint32(Z) < 256 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 177
	goto c
ah:
	if l5&1 != 0 {
		goto c
	}
	if Z&2095104 != 55296 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 173
	goto c
}
func Fn5741(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	a := m.M
	var c7, ah, br, bs, bt, bu, bv, bw, bx, by, ai, d, Q, u, R, S int32
	var T, n, U, o, V, p, W, aj, bz, ak, bA, al, bB, bC, bD, bE int32
	var X, c8, c9, am, f7, f8, f9, ga, gb, da, db, dc, dd, de, df, dg int32
	var dh, di, an, dj, dk, dl, dm, ao, ap, aq, ar, dn, c, as, e, v int32
	var f, g, h, i, j, k, l, w, x, bF, do, bG, dp, bH, dq, bI int32
	var dr, bJ, at, bK, au, bL, av, bM, bN, bO, ds, dt, du, dv, dw, dx int32
	var dy, dz, dA, dB, dC, dD, dE, aw, dF, dG, dH, Y, ax, y, bP, dI int32
	var bQ, dJ, bR, dK, bS, bT, bU, ay, bV, az, bW, aA, bX, bY, bZ, dL int32
	var dM, dN, dO, dP, dQ, dR, dS, dT, dU, dV, dW, dX, dY, dZ, aB, d0 int32
	var d1, d2, d3, z, b0, d4, b1, d5, b2, d6, b3, aC, b4, aD, b5, aE int32
	var b6, aF, b7, b8, b9, d7, d8, d9, ea, eb, ec, ed, aG, ee, ef, eg int32
	var eh, gc, ei, ej, ek, el, aH, aI, A, ca, em, cb, en, cc, cd, ce int32
	var aJ, cf, aK, cg, aL, ch, aM, ci, cj, ck, eo, ep, eq, er, es, et int32
	var eu, ev, ew, ex, ey, ez, aN, eA, eB, eC, eD, eE, eF, aO, aP, B int32
	var cl, cm, cn, aQ, co, aR, cp, aS, cq, aT, cr, aU, cs, aV, ct, cu int32
	var cv, eG, eH, eI, eJ, eK, eL, eM, eN, eO, aW, eP, eQ, eR, eS, eT int32
	var aX, aY, C, cw, eU, cx, cy, cz, aZ, cA, a0, cB, a1, cC, a2, cD int32
	var a3, cE, cF, cG, eV, eW, eX, eY, eZ, e0, e1, e2, e3, e4, e5, a4 int32
	var e6, e7, e8, e9, fa, fb, fc, fd, fe, ff, fg, fh, fi, D, cH, fj int32
	var cI, a5, cJ, a6, cK, a7, cL, a8, cM, a9, cN, ba, cO, cP, cQ, fk int32
	var fl, fm, fn, fo, fp, fq, fr, bb, gd, ge, gf, fs, ft, fu, fv, fw int32
	var fx, fy, fz, fA, fB, fC, E, cR, fD, cS, fE, cT, bc, cU, bd, cV int32
	var be, cW, bf, cX, bg, cY, cZ, c0, fF, fG, fH, fI, fJ, bh, fK, fL int32
	var fM, fN, gg, gh, fO, fP, fQ, G, H, I, J, K, L, N, O, P int32
	var q, Z, F, aa, ab, ac, r, ad, s, ae, t, af, bi, c1, bj, c2 int32
	var bk, c3, c4, c5, c6, ag, fR, fS, bl, gi, gj, gk, gl, gm, fT, fU int32
	var fV, fW, fX, fY, fZ, f0, f1, bm, f2, f3, f4, f5, bn, bo, bp, bq int32
	var f6 int32
	c7 = 0
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	br = ah & 15
	bs = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bt = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(l1)))
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bw = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bx = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	by = *(*int32)(unsafe.Add(a, uint32(l0)))
	ai = (c7 - l2) & 3
	if ai == c7 {
		c = l2
		as = l3
		e = ah
		v = br
		f = bs
		g = bt
		h = bu
		i = bv
		j = bw
		k = bx
		l = by
		goto d
	}
	if l3 < ai {
		c = l2
		as = l3
		e = ah
		v = br
		f = bs
		g = bt
		h = bu
		i = bv
		j = bw
		k = bx
		l = by
		goto d
	}
	Q = l2
	R = ah
	T = br
	U = bs
	V = bt
	W = bu
	bz = bv
	bA = bw
	bB = bx
	bD = by
	X = ai
	d = Q
	u = R
	S = T
	n = U
	o = V
	p = W
	aj = bz
	ak = bA
	al = bB
	bC = bD
	bE = X
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c8 = 0 - bE
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c9 = 1
	am = c8 + c9
	if am == c9 {
		goto k
	}
	switch S {
	case 0, 1, 2, 3:
		goto l
	case 4, 5, 6, 7:
		goto m
	case 8, 9, 10, 11:
		goto n
	case 12, 13, 14:
		goto o
	case 15:
		goto p
	default:
		c8 = am
		goto j
	}
d:
	w = c + as&-16
	switch v {
	case 0:
		goto q
	case 1, 2, 3:
		goto r
	case 4:
		goto s
	case 5, 6, 7:
		goto t
	case 8:
		fu = c
		fv = e
		fw = f
		fx = g
		fy = h
		fz = i
		fA = j
		fB = k
		fC = l
		goto f
	case 9, 10, 11:
		goto u
	case 12:
		fa = c
		fb = e
		fc = f
		fd = g
		fe = h
		ff = i
		fg = j
		fh = k
		fi = l
		goto g
	default:
	}
	eF = v << 3
	aO = 128 - eF
	aP = eF + -96
	cl = c
	cn = e
	co = f
	cp = g
	cq = h
	cr = i
	cs = j
	ct = k
	cv = l
	B = cl
	cm = cn
	aQ = co
	aR = cp
	aS = cq
	aT = cr
	aU = cs
	aV = ct
	cu = cv
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(w) <= uint32(B) {
		G = B
		H = cm
		I = aQ
		J = aR
		K = aS
		L = aT
		N = aU
		O = aV
		P = cu
		goto a
	}
	eG = 597399067
	eH = 17
	eI = -1425107063
	eJ = *(*int32)(unsafe.Add(a, uint32(B+4)))
	eK = *(*int32)(unsafe.Add(a, uint32(B)))
	eL = 951274213
	eM = 15
	eN = -1578923117
	eO = 16
	aW = 5
	eP = *(*int32)(unsafe.Add(a, uint32(B+12)))
	eQ = *(*int32)(unsafe.Add(a, uint32(B+8)))
	eR = int32(int64(int32(uint32(cm)>>(uint(aO)%32))) | int64(eK<<(uint(aP)%32)))
	eS = (base.I32_rotl(cu^(int32(uint32(aS*eG)>>(uint(eH)%32))|aS*-888307712)*eI, int32(19))+aV)*aW + 1444728091
	cl = B + eO
	cn = eP
	co = int32(int64(eP<<(uint(aP)%32)) | int64(int32(uint32(eQ)>>(uint(aO)%32))))
	cp = int32(int64(eQ<<(uint(aP)%32)) | int64(int32(uint32(eJ)>>(uint(aO)%32))))
	cq = int32(int64(eJ<<(uint(aP)%32)) | int64(int32(uint32(eK)>>(uint(aO)%32))))
	cr = (base.I32_rotl((int32(uint32(eR*eN)>>14)|eR*776732672)*eG^aT, int32(13))+eS)*aW + 850148119
	cs = (base.I32_rotl(aU^(int32(uint32(aQ*eL)>>(uint(eM)%32))|aQ*-1781923840)*eN, eM)+aT)*aW + -1764942795
	ct = (base.I32_rotl(aV^(int32(uint32(aR*eI)>>(uint(eO)%32))|aR*-1752629248)*eL, eH)+aU)*aW + 197830471
	cv = eS
	B = cl
	cm = cn
	aQ = co
	aR = cp
	aS = cq
	aT = cr
	aU = cs
	aV = ct
	cu = cv
	goto v
b:
	dn = 1
	Q = d + dn
	R = ao
	T = S + dn
	U = ap
	V = aq
	W = ar
	X = 0 - am
	d = Q
	u = R
	S = T
	n = U
	o = V
	p = W
	bE = X
	goto e
k:
	c = d
	as = l3 - ai
	e = u
	v = S
	f = n
	g = o
	h = p
	i = aj
	j = ak
	k = al
	l = bC
	goto d
p:
	gb = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	da = 597399067
	db = 17
	dc = -1425107063
	dd = (int32(uint32(p*da)>>(uint(db)%32)) | p*-888307712) * dc
	de = 951274213
	df = 15
	dg = -1578923117
	dh = (int32(uint32(n*de)>>(uint(df)%32)) | n*-1781923840) * dg
	di = (int32(uint32(o*dc)>>16) | o*-1752629248) * de
	an = 5
	dj = 0
	dk = gb<<24 | int32(uint32(u)>>8)
	dl = (int32(uint32(dk*dg)>>14) | dk*776732672) * da
	dm = (base.I32_rotl(bC^dd, int32(19))+al)*an + 1444728091
	Q = d + 1
	R = dl
	T = dj
	U = dh
	V = di
	W = dd
	bz = (base.I32_rotl(dl^aj, int32(13))+dm)*an + 850148119
	bA = (base.I32_rotl(ak^dh, df)+aj)*an + -1764942795
	bB = (base.I32_rotl(al^di, db)+ak)*an + 197830471
	bD = dm
	X = dj - am
	d = Q
	u = R
	S = T
	n = U
	o = V
	p = W
	aj = bz
	ak = bA
	al = bB
	bC = bD
	bE = X
	goto e
o:
	ga = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	ao = ga<<24 | int32(uint32(u)>>8)
	ap = n
	aq = o
	ar = p
	goto b
n:
	f9 = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	ao = u
	ap = f9<<24 | int32(uint32(n)>>8)
	aq = o
	ar = p
	goto b
m:
	f8 = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	ao = u
	ap = n
	aq = f8<<24 | int32(uint32(o)>>8)
	ar = p
	goto b
l:
	f7 = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	ao = u
	ap = n
	aq = o
	ar = f7<<24 | int32(uint32(p)>>8)
	goto b
a:
	Z = G
	aa = H
	ac = v
	ad = I
	ae = J
	af = K
	c1 = L
	c2 = N
	c3 = O
	c5 = P
	ag = as & 15
	q = Z
	F = aa
	ab = ac
	r = ad
	s = ae
	t = af
	bi = c1
	bj = c2
	bk = c3
	c4 = c5
	c6 = ag
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fR = 0 - c6
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fS = 1
	bl = fR + fS
	if bl == fS {
		goto x
	}
	switch ab {
	case 0, 1, 2, 3:
		goto i
	case 4, 5, 6, 7:
		goto y
	case 8, 9, 10, 11:
		goto z
	case 12, 13, 14:
		goto A
	case 15:
		goto B
	default:
		fR = bl
		goto w
	}
f:
	cR = fu
	cS = fv
	cT = fw
	cU = fx
	cV = fy
	cW = fz
	cX = fA
	cY = fB
	c0 = fC
	E = cR
	fD = cS
	fE = cT
	bc = cU
	bd = cV
	be = cW
	bf = cX
	bg = cY
	cZ = c0
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(w) <= uint32(E) {
		G = E
		H = fD
		I = fE
		J = bc
		K = bd
		L = be
		N = bf
		O = bg
		P = cZ
		goto a
	}
	fF = 597399067
	fG = 17
	fH = -1425107063
	fI = 16
	fJ = 951274213
	bh = 5
	fK = *(*int32)(unsafe.Add(a, uint32(E)))
	fL = 15
	fM = -1578923117
	fN = (int32(uint32(fK*fJ)>>(uint(fL)%32)) | fK*-1781923840) * fM
	gg = *(*int32)(unsafe.Add(a, uint32(E+12)))
	gh = *(*int32)(unsafe.Add(a, uint32(E+8)))
	fO = *(*int32)(unsafe.Add(a, uint32(E+4)))
	fP = (int32(uint32(fO*fM)>>14) | fO*776732672) * fF
	fQ = (base.I32_rotl(cZ^(int32(uint32(bd*fF)>>(uint(fG)%32))|bd*-888307712)*fH, int32(19))+bg)*bh + 1444728091
	cR = E + fI
	cS = fP
	cT = fN
	cU = gg
	cV = gh
	cW = (base.I32_rotl(fP^be, int32(13))+fQ)*bh + 850148119
	cX = (base.I32_rotl(fN^bf, fL)+be)*bh + -1764942795
	cY = (base.I32_rotl(bg^(int32(uint32(bc*fH)>>(uint(fI)%32))|bc*-1752629248)*fJ, fG)+bf)*bh + 197830471
	c0 = fQ
	E = cR
	fD = cS
	fE = cT
	bc = cU
	bd = cV
	be = cW
	bf = cX
	bg = cY
	cZ = c0
	goto C
g:
	cH = fa
	cI = fb
	cJ = fc
	cK = fd
	cL = fe
	cM = ff
	cN = fg
	cO = fh
	cQ = fi
	D = cH
	fj = cI
	a5 = cJ
	a6 = cK
	a7 = cL
	a8 = cM
	a9 = cN
	ba = cO
	cP = cQ
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(w) <= uint32(D) {
		G = D
		H = fj
		I = a5
		J = a6
		K = a7
		L = a8
		N = a9
		O = ba
		P = cP
		goto a
	}
	fk = *(*int32)(unsafe.Add(a, uint32(D)))
	fl = 597399067
	fm = 17
	fn = -1425107063
	fo = 951274213
	fp = 15
	fq = -1578923117
	fr = 16
	bb = 5
	gd = *(*int32)(unsafe.Add(a, uint32(D+12)))
	ge = *(*int32)(unsafe.Add(a, uint32(D+8)))
	gf = *(*int32)(unsafe.Add(a, uint32(D+4)))
	fs = (int32(uint32(fk*fq)>>14) | fk*776732672) * fl
	ft = (base.I32_rotl(cP^(int32(uint32(a7*fl)>>(uint(fm)%32))|a7*-888307712)*fn, int32(19))+ba)*bb + 1444728091
	cH = D + fr
	cI = fs
	cJ = gd
	cK = ge
	cL = gf
	cM = (base.I32_rotl(fs^a8, int32(13))+ft)*bb + 850148119
	cN = (base.I32_rotl(a9^(int32(uint32(a5*fo)>>(uint(fp)%32))|a5*-1781923840)*fq, fp)+a8)*bb + -1764942795
	cO = (base.I32_rotl(ba^(int32(uint32(a6*fn)>>(uint(fr)%32))|a6*-1752629248)*fo, fm)+a9)*bb + 197830471
	cQ = ft
	D = cH
	fj = cI
	a5 = cJ
	a6 = cK
	a7 = cL
	a8 = cM
	a9 = cN
	ba = cO
	cP = cQ
	goto D
u:
	eT = v << 3
	aX = 96 - eT
	aY = eT + -64
	cw = c
	cx = e
	cz = f
	cA = g
	cB = h
	cC = i
	cD = j
	cE = k
	cG = l
	C = cw
	eU = cx
	cy = cz
	aZ = cA
	a0 = cB
	a1 = cC
	a2 = cD
	a3 = cE
	cF = cG
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(w) <= uint32(C) {
		fa = C
		fb = eU
		fc = cy
		fd = aZ
		fe = a0
		ff = a1
		fg = a2
		fh = a3
		fi = cF
		goto g
	}
	eV = *(*int32)(unsafe.Add(a, uint32(C)))
	eW = int32(int64(eV<<(uint(aY)%32)) | int64(int32(uint32(cy)>>(uint(aX)%32))))
	eX = 951274213
	eY = 15
	eZ = -1578923117
	e0 = *(*int32)(unsafe.Add(a, uint32(C+4)))
	e1 = int32(int64(e0<<(uint(aY)%32)) | int64(int32(uint32(eV)>>(uint(aX)%32))))
	e2 = 597399067
	e3 = (int32(uint32(e1*eZ)>>14) | e1*776732672) * e2
	e4 = 17
	e5 = -1425107063
	a4 = 5
	e6 = (base.I32_rotl(cF^(int32(uint32(a0*e2)>>(uint(e4)%32))|a0*-888307712)*e5, int32(19))+a3)*a4 + 1444728091
	e7 = *(*int32)(unsafe.Add(a, uint32(C+8)))
	e8 = 16
	e9 = *(*int32)(unsafe.Add(a, uint32(C+12)))
	cw = C + e8
	cx = e3
	cz = e9
	cA = int32(int64(e9<<(uint(aY)%32)) | int64(int32(uint32(e7)>>(uint(aX)%32))))
	cB = int32(int64(e7<<(uint(aY)%32)) | int64(int32(uint32(e0)>>(uint(aX)%32))))
	cC = (base.I32_rotl(e3^a1, int32(13))+e6)*a4 + 850148119
	cD = (base.I32_rotl((int32(uint32(eW*eX)>>(uint(eY)%32))|eW*-1781923840)*eZ^a2, eY)+a1)*a4 + -1764942795
	cE = (base.I32_rotl(a3^(int32(uint32(aZ*e5)>>(uint(e8)%32))|aZ*-1752629248)*eX, e4)+a2)*a4 + 197830471
	cG = e6
	C = cw
	eU = cx
	cy = cz
	aZ = cA
	a0 = cB
	a1 = cC
	a2 = cD
	a3 = cE
	cF = cG
	goto E
t:
	el = v << 3
	aH = 64 - el
	aI = el + -32
	ca = c
	cb = e
	cc = f
	ce = g
	cf = h
	cg = i
	ch = j
	ci = k
	ck = l
	A = ca
	em = cb
	en = cc
	cd = ce
	aJ = cf
	aK = cg
	aL = ch
	aM = ci
	cj = ck
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(w) <= uint32(A) {
		fu = A
		fv = em
		fw = en
		fx = cd
		fy = aJ
		fz = aK
		fA = aL
		fB = aM
		fC = cj
		goto f
	}
	eo = *(*int32)(unsafe.Add(a, uint32(A)))
	ep = int32(int64(eo<<(uint(aI)%32)) | int64(int32(uint32(cd)>>(uint(aH)%32))))
	eq = -1425107063
	er = 16
	es = 951274213
	et = 17
	eu = 597399067
	ev = *(*int32)(unsafe.Add(a, uint32(A+4)))
	ew = int32(int64(ev<<(uint(aI)%32)) | int64(int32(uint32(eo)>>(uint(aH)%32))))
	ex = 15
	ey = -1578923117
	ez = (int32(uint32(ew*es)>>(uint(ex)%32)) | ew*-1781923840) * ey
	aN = 5
	eA = *(*int32)(unsafe.Add(a, uint32(A+12)))
	eB = *(*int32)(unsafe.Add(a, uint32(A+8)))
	eC = int32(int64(eB<<(uint(aI)%32)) | int64(int32(uint32(ev)>>(uint(aH)%32))))
	eD = (int32(uint32(eC*ey)>>14) | eC*776732672) * eu
	eE = (base.I32_rotl(cj^(aJ*-888307712|int32(uint32(aJ*eu)>>(uint(et)%32)))*eq, int32(19))+aM)*aN + 1444728091
	ca = A + er
	cb = eD
	cc = ez
	ce = eA
	cf = int32(int64(eA<<(uint(aI)%32)) | int64(int32(uint32(eB)>>(uint(aH)%32))))
	cg = (base.I32_rotl(eD^aK, int32(13))+eE)*aN + 850148119
	ch = (base.I32_rotl(ez^aL, ex)+aK)*aN + -1764942795
	ci = (base.I32_rotl((int32(uint32(ep*eq)>>(uint(er)%32))|ep*-1752629248)*es^aM, et)+aL)*aN + 197830471
	ck = eE
	A = ca
	em = cb
	en = cc
	cd = ce
	aJ = cf
	aK = cg
	aL = ch
	aM = ci
	cj = ck
	goto F
s:
	b0 = c
	b1 = e
	b2 = f
	b3 = g
	b4 = h
	b5 = i
	b6 = j
	b7 = k
	b9 = l
	z = b0
	d4 = b1
	d5 = b2
	d6 = b3
	aC = b4
	aD = b5
	aE = b6
	aF = b7
	b8 = b9
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(w) <= uint32(z) {
		G = z
		H = d4
		I = d5
		J = d6
		K = aC
		L = aD
		N = aE
		O = aF
		P = b8
		goto a
	}
	d7 = 597399067
	d8 = 17
	d9 = -1425107063
	ea = *(*int32)(unsafe.Add(a, uint32(z)))
	eb = 16
	ec = 951274213
	ed = (int32(uint32(ea*d9)>>(uint(eb)%32)) | ea*-1752629248) * ec
	aG = 5
	ee = *(*int32)(unsafe.Add(a, uint32(z+4)))
	ef = 15
	eg = -1578923117
	eh = (int32(uint32(ee*ec)>>(uint(ef)%32)) | ee*-1781923840) * eg
	gc = *(*int32)(unsafe.Add(a, uint32(z+12)))
	ei = *(*int32)(unsafe.Add(a, uint32(z+8)))
	ej = (int32(uint32(ei*eg)>>14) | ei*776732672) * d7
	ek = (base.I32_rotl(b8^(int32(uint32(aC*d7)>>(uint(d8)%32))|aC*-888307712)*d9, int32(19))+aF)*aG + 1444728091
	b0 = z + eb
	b1 = ej
	b2 = eh
	b3 = ed
	b4 = gc
	b5 = (base.I32_rotl(ej^aD, int32(13))+ek)*aG + 850148119
	b6 = (base.I32_rotl(eh^aE, ef)+aD)*aG + -1764942795
	b7 = (base.I32_rotl(ed^aF, d8)+aE)*aG + 197830471
	b9 = ek
	z = b0
	d4 = b1
	d5 = b2
	d6 = b3
	aC = b4
	aD = b5
	aE = b6
	aF = b7
	b8 = b9
	goto G
r:
	Y = v << 3
	ax = 32 - Y
	bP = c
	bQ = e
	bR = f
	bS = g
	bU = h
	bV = i
	bW = j
	bX = k
	bZ = l
	y = bP
	dI = bQ
	dJ = bR
	dK = bS
	bT = bU
	ay = bV
	az = bW
	aA = bX
	bY = bZ
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(w) <= uint32(y) {
		G = y
		H = dI
		I = dJ
		J = dK
		K = bT
		L = ay
		N = az
		O = aA
		P = bY
		goto a
	}
	dL = *(*int32)(unsafe.Add(a, uint32(y)))
	dM = int32(int64(dL<<(uint(Y)%32)) | int64(int32(uint32(bT)>>(uint(ax)%32))))
	dN = 597399067
	dO = 17
	dP = -1425107063
	dQ = *(*int32)(unsafe.Add(a, uint32(y+8)))
	dR = *(*int32)(unsafe.Add(a, uint32(y+4)))
	dS = int32(int64(dQ<<(uint(Y)%32)) | int64(int32(uint32(dR)>>(uint(ax)%32))))
	dT = 951274213
	dU = 15
	dV = -1578923117
	dW = (int32(uint32(dS*dT)>>(uint(dU)%32)) | dS*-1781923840) * dV
	dX = int32(int64(dR<<(uint(Y)%32)) | int64(int32(uint32(dL)>>(uint(ax)%32))))
	dY = 16
	dZ = (int32(uint32(dX*dP)>>(uint(dY)%32)) | dX*-1752629248) * dT
	aB = 5
	d0 = *(*int32)(unsafe.Add(a, uint32(y+12)))
	d1 = int32(int64(d0<<(uint(Y)%32)) | int64(int32(uint32(dQ)>>(uint(ax)%32))))
	d2 = (int32(uint32(d1*dV)>>14) | d1*776732672) * dN
	d3 = (base.I32_rotl((int32(uint32(dM*dN)>>(uint(dO)%32))|dM*-888307712)*dP^bY, int32(19))+aA)*aB + 1444728091
	bP = y + dY
	bQ = d2
	bR = dW
	bS = dZ
	bU = d0
	bV = (base.I32_rotl(d2^ay, int32(13))+d3)*aB + 850148119
	bW = (base.I32_rotl(dW^az, dU)+ay)*aB + -1764942795
	bX = (base.I32_rotl(dZ^aA, dO)+az)*aB + 197830471
	bZ = d3
	y = bP
	dI = bQ
	dJ = bR
	dK = bS
	bT = bU
	ay = bV
	az = bW
	aA = bX
	bY = bZ
	goto H
q:
	bF = c
	bG = e
	bH = f
	bI = g
	bJ = h
	bK = i
	bL = j
	bM = k
	bO = l
	x = bF
	do = bG
	dp = bH
	dq = bI
	dr = bJ
	at = bK
	au = bL
	av = bM
	bN = bO
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(w) <= uint32(x) {
		G = x
		H = do
		I = dp
		J = dq
		K = dr
		L = at
		N = au
		O = av
		P = bN
		goto a
	}
	ds = *(*int32)(unsafe.Add(a, uint32(x)))
	dt = 597399067
	du = 17
	dv = -1425107063
	dw = (int32(uint32(ds*dt)>>(uint(du)%32)) | ds*-888307712) * dv
	dx = *(*int32)(unsafe.Add(a, uint32(x+8)))
	dy = 951274213
	dz = 15
	dA = -1578923117
	dB = (int32(uint32(dx*dy)>>(uint(dz)%32)) | dx*-1781923840) * dA
	dC = *(*int32)(unsafe.Add(a, uint32(x+4)))
	dD = 16
	dE = (int32(uint32(dC*dv)>>(uint(dD)%32)) | dC*-1752629248) * dy
	aw = 5
	dF = *(*int32)(unsafe.Add(a, uint32(x+12)))
	dG = (int32(uint32(dF*dA)>>14) | dF*776732672) * dt
	dH = (base.I32_rotl(dw^bN, int32(19))+av)*aw + 1444728091
	bF = x + dD
	bG = dG
	bH = dB
	bI = dE
	bJ = dw
	bK = (base.I32_rotl(dG^at, int32(13))+dH)*aw + 850148119
	bL = (base.I32_rotl(dB^au, dz)+at)*aw + -1764942795
	bM = (base.I32_rotl(dE^av, du)+au)*aw + 197830471
	bO = dH
	x = bF
	do = bG
	dp = bH
	dq = bI
	dr = bJ
	at = bK
	au = bL
	av = bM
	bN = bO
	goto I
c:
	f6 = 1
	Z = q + f6
	aa = bn
	ac = ab + f6
	ad = bo
	ae = bp
	af = bq
	ag = 0 - bl
	q = Z
	F = aa
	ab = ac
	r = ad
	s = ae
	t = af
	c6 = ag
	goto h
x:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bi
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bj
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bk
	*(*int32)(unsafe.Add(a, uint32(l0))) = c4
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(l1))) = t
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = F&-256 | ab
	m.StepsLeft = b
	return
B:
	gm = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	fT = 597399067
	fU = 17
	fV = -1425107063
	fW = (int32(uint32(t*fT)>>(uint(fU)%32)) | t*-888307712) * fV
	fX = 951274213
	fY = 15
	fZ = -1578923117
	f0 = (int32(uint32(r*fX)>>(uint(fY)%32)) | r*-1781923840) * fZ
	f1 = (int32(uint32(s*fV)>>16) | s*-1752629248) * fX
	bm = 5
	f2 = 0
	f3 = gm<<24 | int32(uint32(F)>>8)
	f4 = (int32(uint32(f3*fZ)>>14) | f3*776732672) * fT
	f5 = (base.I32_rotl(c4^fW, int32(19))+bk)*bm + 1444728091
	Z = q + 1
	aa = f4
	ac = f2
	ad = f0
	ae = f1
	af = fW
	c1 = (base.I32_rotl(f4^bi, int32(13))+f5)*bm + 850148119
	c2 = (base.I32_rotl(bj^f0, fY)+bi)*bm + -1764942795
	c3 = (base.I32_rotl(bk^f1, fU)+bj)*bm + 197830471
	c5 = f5
	ag = f2 - bl
	q = Z
	F = aa
	ab = ac
	r = ad
	s = ae
	t = af
	bi = c1
	bj = c2
	bk = c3
	c4 = c5
	c6 = ag
	goto h
A:
	gl = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	bn = gl<<24 | int32(uint32(F)>>8)
	bo = r
	bp = s
	bq = t
	goto c
z:
	gk = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	bn = F
	bo = gk<<24 | int32(uint32(r)>>8)
	bp = s
	bq = t
	goto c
y:
	gj = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	bn = F
	bo = r
	bp = gj<<24 | int32(uint32(s)>>8)
	bq = t
	goto c
i:
	gi = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	bn = F
	bo = r
	bp = s
	bq = gi<<24 | int32(uint32(t)>>8)
	goto c
	goto i
}
func Fn5911(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var dy, c, dz, bb, dA, dB, t, dC, u, dD, bc, v, dE, F, g, bd int32
	var be, bf, bg, G, bh, bi, bj, H, bk, bl, dF, n, o, I, bm, J int32
	var dG, K, dH, bn, dI, bo, bp, bq, dJ, dK, dL, br, d, dM, w, dN int32
	var x, dO, bs, y, dP, L, h, bt, bu, bv, bw, N, bx, by, bz, O int32
	var bA, bB, dQ, p, q, P, bC, Q, dR, R, dS, bD, dT, bE, bF, bG int32
	var dU, S, dV, r, T, bH, U, dW, V, dX, bI, dY, bJ, bK, bL, bM int32
	var dZ, d0, W, bN, X, d1, Y, d2, bO, d3, bP, bQ, bR, bS, d4, d5 int32
	var d6, d7, bT, d8, d9, z, ea, eb, ec, ed, f, ee, ef, eg, bU, bV int32
	var eh, ei, Z, aa, ej, bW, ab, bX, A, B, ek, bY, el, em, bZ, ac int32
	var b0, ad, ae, en, b1, b2, eo, ep, eq, er, es, b3, et, b4, b5, eu int32
	var ev, ew, af, b6, ag, ex, ah, ey, b7, ez, b8, b9, ca, cb, eA, eB int32
	var eC, eD, ai, cc, aj, eE, ak, eF, cd, eG, ce, cf, cg, eH, eI, ch int32
	var al, ci, am, eJ, an, eK, cj, eL, ck, cl, cm, cn, eM, eN, eO, eP int32
	var ao, ap, co, aq, eQ, ar, eR, cp, eS, cq, cr, cs, ct, eT, eU, eV int32
	var eW, eX, cu, as, cv, at, eY, au, eZ, cw, e0, cx, cy, cz, cA, e1 int32
	var e2, e3, e4, e5, cB, e, e6, cC, av, e7, aw, e8, cD, e9, cE, cF int32
	var cG, cH, fa, fb, fc, cI, ax, fd, ay, fe, cJ, ff, cK, cL, cM, cN int32
	var az, fg, aA, fh, cO, fi, cP, cQ, cR, cS, fj, fk, cT, aB, fl, aC int32
	var fm, cU, fn, cV, cW, cX, aD, fo, fp, C, fq, aE, cY, aF, fr, aG int32
	var fs, cZ, ft, c0, c1, c2, c3, fu, fv, fw, aH, c4, aI, fx, aJ, fy int32
	var c5, fz, c6, c7, c8, c9, fA, fB, da, fC, fD, aK, fE, aL, fF, aM int32
	var fG, fH, aN, db, fI, fJ, fK, fL, fM, fN, fO, fP, aO, fQ, fR, fS int32
	var i, fT, fU, fV, aP, fW, fX, D, dc, aQ, aR, fY, aS, fZ, aT, f0 int32
	var f1, aU, dd, f2, f3, f4, f5, de, aV, aW, aX, E, f6, f7, f8, df int32
	var dg, f9, ga, j, dh, aY, gb, di, gc, gd, dj, aZ, ge, a0, gf, a1 int32
	var gg, gh, a2, dk, gi, gj, gk, s, a3, gl, gm, a4, gn, a5, gp, a6 int32
	var gq, gr, a7, dl, gs, gt, gu, gv, k, gw, gx, dm, gy, dn, gz, gA int32
	var gB, do, gC, dp, gD, l, gE, dq, gF, dr, gG, ds, gH, a8, dt, a9 int32
	var gI, ba, gJ, du, gK, dv, dw, dx, gL, gM, gN int32
	var gO, gP, gQ, gR, gS, gT, gU, gV int64
	_, _, _, _, _, _, _, _, _, _, _, _ = dV, d4, eh, eA, eM, eT, e1, fa, fj, fo, fu, fA
	dy = m.G0
	c = dy - 272
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(c)+264)) = 0
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	switch dz + -1 {
	case 0, 1:
		goto s
	default:
	}
l:
	if l3&3 == 0 {
		g = l3
		goto c
	}
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(l3))))
	if dB != 0 {
		goto t
	}
	o = l3 - l3
u:
	I = *(*int32)(unsafe.Add(a, uint32(l0)))
	if I == 0 {
		K = o
		goto v
	}
	bm = *(*int32)(unsafe.Add(a, uint32(I)+12))
	J = bm + o
	dG = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(J) < uint32(dG) {
		bo = J
		bp = I
		bq = bm
		goto w
	}
	K = J
v:
	m.StepsLeft = b - 1
	Fn5447(m, l0, K)
	a = m.M
	b = m.StepsLeft
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	bn = *(*int32)(unsafe.Add(a, uint32(l0)))
	dI = *(*int32)(unsafe.Add(a, uint32(bn)+12))
	bo = K
	bp = bn
	bq = dI
w:
	if o == 0 {
		goto x
	}
	base.MemoryCopy(m, bp+bq+16, l3, o)
x:
	dJ = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(dJ)+12)) = bo
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+6)))
	if dK&64 != 0 {
		d = 8569907
		goto y
	}
	dL = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if dL != 0 {
		goto z
	}
	br = 8569867
A:
	d = br
y:
	if d&3 == 0 {
		h = d
		goto d
	}
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if dM != 0 {
		goto B
	}
	q = d - d
C:
	P = *(*int32)(unsafe.Add(a, uint32(l0)))
	if P == 0 {
		R = q
		goto D
	}
	bC = *(*int32)(unsafe.Add(a, uint32(P)+12))
	Q = bC + q
	dR = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(Q) < uint32(dR) {
		bE = Q
		bF = P
		bG = bC
		goto E
	}
	R = Q
D:
	m.StepsLeft = b - 1
	Fn5447(m, l0, R)
	a = m.M
	b = m.StepsLeft
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	bD = *(*int32)(unsafe.Add(a, uint32(l0)))
	dT = *(*int32)(unsafe.Add(a, uint32(bD)+12))
	bE = R
	bF = bD
	bG = dT
E:
	if q == 0 {
		goto F
	}
	base.MemoryCopy(m, bF+bG+16, d, q)
F:
	dU = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(dU)+12)) = bE
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	dV = base.B2i32(S == 2)
	if S == 2 {
		goto G
	}
	r = 9
H:
	T = *(*int32)(unsafe.Add(a, uint32(l0)))
	if T == 0 {
		V = r
		goto I
	}
	bH = *(*int32)(unsafe.Add(a, uint32(T)+12))
	U = bH + r
	dW = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(U) < uint32(dW) {
		bJ = U
		bK = T
		bL = bH
		goto J
	}
	V = U
I:
	m.StepsLeft = b - 1
	Fn5447(m, l0, V)
	a = m.M
	b = m.StepsLeft
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	bI = *(*int32)(unsafe.Add(a, uint32(l0)))
	dY = *(*int32)(unsafe.Add(a, uint32(bI)+12))
	bJ = V
	bK = bI
	bL = dY
J:
	if r == 0 {
		goto K
	}
	if S == 2 {
		goto L
	}
	bM = 8465967
M:
	base.MemoryCopy(m, bK+bL+16, bM, r)
K:
	dZ = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(dZ)+12)) = bJ
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+5)))
	if d0&8 == 0 {
		goto N
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)))
	if W != 0 {
		goto O
	}
	Y = 12
P:
	m.StepsLeft = b - 1
	Fn5447(m, l0, Y)
	a = m.M
	b = m.StepsLeft
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	bO = *(*int32)(unsafe.Add(a, uint32(l0)))
	d3 = *(*int32)(unsafe.Add(a, uint32(bO)+12))
	bP = bO
	bQ = Y
	bR = d3
Q:
	bS = bP + bR
	d4 = 0
	d5 = *(*int32)(unsafe.Add(a, _consts[99]))
	*(*int32)(unsafe.Add(a, uint32(bS)+24)) = d5
	gO = *(*int64)(unsafe.Add(a, _consts[100]))
	*(*int64)(unsafe.Add(a, uint32(bS)+16)) = gO
	d6 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(d6)+12)) = bQ
N:
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if d7 != 1 {
		goto m
	}
	bT = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	if bT == 0 {
		goto m
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(bT)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+240)) = d8
	m.StepsLeft = b - 1
	Fn5450(m, l0, 8427402, c+240)
	a = m.M
	b = m.StepsLeft
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
m:
	if l2 == 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if z == 0 {
		goto b
	}
	if z == l2 {
		goto R
	}
	ea = *(*int32)(unsafe.Add(a, uint32(z)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+224)) = ea + 16
	m.StepsLeft = b - 1
	Fn5450(m, l0, 8429288, c+224)
	a = m.M
	b = m.StepsLeft
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
b:
	b4 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if b4 == 0 {
		goto n
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)+12))
	if b5 == 0 {
		goto n
	}
	eu = *(*int32)(unsafe.Add(a, uint32(b5)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = eu + 16
	m.StepsLeft = b - 1
	Fn5450(m, l0, 8432017, c+192)
	a = m.M
	b = m.StepsLeft
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
n:
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+6)))
	if ew&32 == 0 {
		goto S
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0)))
	if af != 0 {
		goto T
	}
	ah = 6
U:
	m.StepsLeft = b - 1
	Fn5447(m, l0, ah)
	a = m.M
	b = m.StepsLeft
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(l0)))
	ez = *(*int32)(unsafe.Add(a, uint32(b7)+12))
	b8 = b7
	b9 = ah
	ca = ez
V:
	cb = b8 + ca
	eA = 0
	eB = int32(*(*uint16)(unsafe.Add(a, _consts[101])))
	*(*uint16)(unsafe.Add(a, uint32(cb)+20)) = uint16(eB)
	eC = *(*int32)(unsafe.Add(a, _consts[102]))
	*(*int32)(unsafe.Add(a, uint32(cb)+16)) = eC
	eD = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(eD)+12)) = b9
S:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ai != 0 {
		goto W
	}
	ak = 2
X:
	m.StepsLeft = b - 1
	Fn5447(m, l0, ak)
	a = m.M
	b = m.StepsLeft
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
	cd = *(*int32)(unsafe.Add(a, uint32(l0)))
	eG = *(*int32)(unsafe.Add(a, uint32(cd)+12))
	ce = cd
	cf = ak
	cg = eG
Y:
	eH = 8254
	*(*uint16)(unsafe.Add(a, uint32(ce+cg)+16)) = uint16(eH)
	eI = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(eI)+12)) = cf
	ch = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if ch&64 == 0 {
		ao = ch
		goto Z
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)))
	if al != 0 {
		goto aa
	}
	an = 9
ab:
	m.StepsLeft = b - 1
	Fn5447(m, l0, an)
	a = m.M
	b = m.StepsLeft
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
	cj = *(*int32)(unsafe.Add(a, uint32(l0)))
	eL = *(*int32)(unsafe.Add(a, uint32(cj)+12))
	ck = cj
	cl = an
	cm = eL
ac:
	cn = ck + cm
	eM = 0
	eN = int32(*(*uint8)(unsafe.Add(a, _consts[103])))
	*(*uint8)(unsafe.Add(a, uint32(cn)+24)) = uint8(eN)
	gP = *(*int64)(unsafe.Add(a, _consts[104]))
	*(*int64)(unsafe.Add(a, uint32(cn)+16)) = gP
	eO = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(eO)+12)) = cl
	eP = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ao = eP
Z:
	if ao&32 == 0 {
		cu = ao
		goto ad
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ap != 0 {
		goto ae
	}
	ar = 6
af:
	m.StepsLeft = b - 1
	Fn5447(m, l0, ar)
	a = m.M
	b = m.StepsLeft
	eR = m.ExcPending
	if eR != 0 {
		goto a
	}
	cp = *(*int32)(unsafe.Add(a, uint32(l0)))
	eS = *(*int32)(unsafe.Add(a, uint32(cp)+12))
	cq = cp
	cr = ar
	cs = eS
ag:
	ct = cq + cs
	eT = 0
	eU = int32(*(*uint16)(unsafe.Add(a, _consts[105])))
	*(*uint16)(unsafe.Add(a, uint32(ct)+20)) = uint16(eU)
	eV = *(*int32)(unsafe.Add(a, _consts[106]))
	*(*int32)(unsafe.Add(a, uint32(ct)+16)) = eV
	eW = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(eW)+12)) = cr
	eX = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cu = eX
ad:
	if cu&16 == 0 {
		goto ah
	}
	as = *(*int32)(unsafe.Add(a, uint32(l0)))
	if as != 0 {
		goto ai
	}
	au = 7
aj:
	m.StepsLeft = b - 1
	Fn5447(m, l0, au)
	a = m.M
	b = m.StepsLeft
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
	cw = *(*int32)(unsafe.Add(a, uint32(l0)))
	e0 = *(*int32)(unsafe.Add(a, uint32(cw)+12))
	cx = cw
	cy = au
	cz = e0
ak:
	cA = cx + cz
	e1 = 0
	e2 = *(*int32)(unsafe.Add(a, _consts[107]))
	*(*int32)(unsafe.Add(a, uint32(cA)+19)) = e2
	e3 = *(*int32)(unsafe.Add(a, _consts[108]))
	*(*int32)(unsafe.Add(a, uint32(cA)+16)) = e3
	e4 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(e4)+12)) = cy
ah:
	e5 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if e5 == 0 {
		goto al
	}
	cB = 7
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	e6 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	switch e6&cB + -1 {
	case 0:
		goto am
	case 1:
		goto an
	default:
	case 3:
		goto ao
	}
	if e != 0 {
		goto ap
	}
	aC = 19
aq:
	m.StepsLeft = b - 1
	Fn5447(m, l0, aC)
	a = m.M
	b = m.StepsLeft
	fm = m.ExcPending
	if fm != 0 {
		goto a
	}
	cU = *(*int32)(unsafe.Add(a, uint32(l0)))
	fn = *(*int32)(unsafe.Add(a, uint32(cU)+12))
	cV = cU
	cW = aC
	cX = fn
ar:
	aD = cV + cX
	fo = 0
	fp = *(*int32)(unsafe.Add(a, _consts[109]))
	*(*int32)(unsafe.Add(a, uint32(aD)+31)) = fp
	gR = *(*int64)(unsafe.Add(a, _consts[110]))
	*(*int64)(unsafe.Add(a, uint32(aD)+24)) = gR
	gS = *(*int64)(unsafe.Add(a, _consts[111]))
	*(*int64)(unsafe.Add(a, uint32(aD)+16)) = gS
	C = cW
i:
	fq = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(fq)+12)) = C
	aE = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aE != 0 {
		goto as
	}
	aG = 7
at:
	m.StepsLeft = b - 1
	Fn5447(m, l0, aG)
	a = m.M
	b = m.StepsLeft
	fs = m.ExcPending
	if fs != 0 {
		goto a
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(l0)))
	ft = *(*int32)(unsafe.Add(a, uint32(cZ)+12))
	c0 = aG
	c1 = cZ
	c2 = ft
au:
	c3 = c1 + c2
	fu = 0
	fv = *(*int32)(unsafe.Add(a, _consts[112]))
	*(*int32)(unsafe.Add(a, uint32(c3)+19)) = fv
	fw = *(*int32)(unsafe.Add(a, _consts[113]))
	*(*int32)(unsafe.Add(a, uint32(c3)+16)) = fw
	da = c0
av:
	fC = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(fC)+12)) = da
	fD = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+5)))
	if fD&16 == 0 {
		goto aw
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aK != 0 {
		goto ax
	}
	aM = 1
ay:
	m.StepsLeft = b - 1
	Fn5447(m, l0, aM)
	a = m.M
	b = m.StepsLeft
	fG = m.ExcPending
	if fG != 0 {
		goto a
	}
	fH = *(*int32)(unsafe.Add(a, uint32(l0)))
	aN = aM
	db = fH
az:
	fI = 38
	*(*uint8)(unsafe.Add(a, uint32(db+aN+15))) = uint8(fI)
	fJ = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(fJ)+12)) = aN
aw:
	fK = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+176)) = fK + 16
	m.StepsLeft = b - 1
	Fn5450(m, l0, 8572408, c+176)
	a = m.M
	b = m.StepsLeft
	fL = m.ExcPending
	if fL != 0 {
		goto a
	}
	fM = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if fM != 2 {
		goto aA
	}
	fN = *(*int32)(unsafe.Add(a, uint32(l1)+100))
	gU = *(*int64)(unsafe.Add(a, uint32(l1)+104))
	*(*int64)(unsafe.Add(a, uint32(c)+168)) = gU
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = fN + 16
	m.StepsLeft = b - 1
	Fn5450(m, l0, 8573202, c+160)
	a = m.M
	b = m.StepsLeft
	fO = m.ExcPending
	if fO != 0 {
		goto a
	}
aA:
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = l3
	m.StepsLeft = b - 1
	Fn5450(m, c+264, 8570547, c+144)
	a = m.M
	b = m.StepsLeft
	fP = m.ExcPending
	if fP != 0 {
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(c)+264))
	if aO != 0 {
		goto aB
	}
	i = 0
aC:
	fT = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+6)))
	if fT&64 == 0 {
		j = i
		goto e
	}
	fU = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if fU != 2 {
		j = i
		goto e
	}
	fV = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	if fV == 0 {
		j = i
		goto e
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+68))
	if aP&1 == 0 {
		D = aP
		goto aD
	}
	fW = *(*int32)(unsafe.Add(a, _consts[57]))
	fX = *(*int32)(unsafe.Add(a, uint32(fW+aP)))
	D = fX
aD:
	dc = *(*int32)(unsafe.Add(a, uint32(D)+24))
	if dc == 0 {
		j = i
		goto e
	}
	aQ = i + 16
	aR = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aR != 0 {
		goto aE
	}
	aT = 1
aF:
	m.StepsLeft = b - 1
	Fn5447(m, l0, aT)
	a = m.M
	b = m.StepsLeft
	f0 = m.ExcPending
	if f0 != 0 {
		goto a
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(l0)))
	aU = aT
	dd = f1
aG:
	f2 = 10
	*(*uint8)(unsafe.Add(a, uint32(dd+aU+15))) = uint8(f2)
	f3 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(f3)+12)) = aU
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = dc
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = aQ
	m.StepsLeft = b - 1
	Fn5450(m, l0, 8572122, c+128)
	a = m.M
	b = m.StepsLeft
	f4 = m.ExcPending
	if f4 != 0 {
		goto a
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(D)+20))
	de = *(*int32)(unsafe.Add(a, uint32(D)+16))
	aV = f5 * 24
	aW = de
	aX = de + 20
	E = 0
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aV == 0 {
		goto aI
	}
	f6 = int32(*(*uint8)(unsafe.Add(a, uint32(aW)+8)))
	if f6 == 0 {
		df = E
		goto aJ
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = aQ
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = f7 + 16
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = E
	m.StepsLeft = b - 1
	Fn5450(m, l0, 8573269, c+112)
	a = m.M
	b = m.StepsLeft
	f8 = m.ExcPending
	if f8 != 0 {
		goto a
	}
	df = E + 1
aJ:
	dg = 24
	aV = aV + -24
	aW = aW + dg
	aX = aX + dg
	E = df
	goto aH
s:
	bb = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	if bb == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(c)+256)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+260)) = bb + 16
	m.StepsLeft = b - 1
	Fn5450(m, l0, 8572788, c+256)
	a = m.M
	b = m.StepsLeft
	dA = m.ExcPending
	if dA == 0 {
		goto l
	}
a:
	m.StepsLeft = b
	return
f:
	o = n - l3
	goto u
c:
	bd = g + -5
	be = g + -4
aK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bf = 4
	bg = bd + bf
	G = be + bf
	bh = *(*int32)(unsafe.Add(a, uint32(G)))
	bi = -2139062144
	if (16843008-bh|bh)&bi == bi {
		bd = bg
		be = G
		goto aK
	}
	bj = bg
	H = G
aL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bk = 1
	bl = bj + bk
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if dF != 0 {
		bj = bl
		H = H + bk
		goto aL
	}
	n = bl
	goto f
t:
	t = l3 + 1
	if t&3 == 0 {
		g = t
		goto c
	}
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if dC == 0 {
		n = t
		goto f
	}
	u = l3 + 2
	if u&3 == 0 {
		g = u
		goto c
	}
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if dD == 0 {
		n = u
		goto f
	}
	bc = 3
	v = l3 + bc
	if v&bc == 0 {
		g = v
		goto c
	}
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if dE == 0 {
		n = v
		goto f
	}
	F = l3 + 4
	if F&3 != 0 {
		n = F
		goto f
	}
	g = F
	goto c
z:
	br = 8569918
	goto A
g:
	q = p - d
	goto C
d:
	bt = h + -5
	bu = h + -4
aM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bv = 4
	bw = bt + bv
	N = bu + bv
	bx = *(*int32)(unsafe.Add(a, uint32(N)))
	by = -2139062144
	if (16843008-bx|bx)&by == by {
		bt = bw
		bu = N
		goto aM
	}
	bz = bw
	O = N
aN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bA = 1
	bB = bz + bA
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if dQ != 0 {
		bz = bB
		O = O + bA
		goto aN
	}
	p = bB
	goto g
B:
	w = d + 1
	if w&3 == 0 {
		h = w
		goto d
	}
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if dN == 0 {
		p = w
		goto g
	}
	x = d + 2
	if x&3 == 0 {
		h = x
		goto d
	}
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if dO == 0 {
		p = x
		goto g
	}
	bs = 3
	y = d + bs
	if y&bs == 0 {
		h = y
		goto d
	}
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if dP == 0 {
		p = y
		goto g
	}
	L = d + 4
	if L&3 != 0 {
		p = L
		goto g
	}
	h = L
	goto d
G:
	r = 5
	goto H
L:
	bM = 8442010
	goto M
O:
	bN = *(*int32)(unsafe.Add(a, uint32(W)+12))
	X = bN + 12
	d1 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(X) < uint32(d1) {
		bP = W
		bQ = X
		bR = bN
		goto Q
	}
	Y = X
	goto P
R:
	ec = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if ec == 0 {
		goto b
	}
	ed = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	f = Fn5184(m, ed, 0)
	a = m.M
	b = m.StepsLeft
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	ef = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	eg = *(*int32)(unsafe.Add(a, uint32(ef)+8))
	bU = eg + 40
	bV = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if bV != 0 {
		Z = bV
		goto aO
	}
	m.StepsLeft = b - 1
	eh = Fn5285(m, f)
	a = m.M
	b = m.StepsLeft
	ei = *(*int32)(unsafe.Add(a, uint32(f)+8))
	Z = ei
aO:
	aa = *(*int32)(unsafe.Add(a, uint32(bU)+16))
	ej = *(*int32)(unsafe.Add(a, uint32(bU)+12))
	bW = *(*int32)(unsafe.Add(a, uint32(aa+(ej|Z)<<2)))
	if bW == -1 {
		goto o
	}
	ab = aa + bW
	bX = *(*int32)(unsafe.Add(a, uint32(ab)+20))
	if bX == f {
		ad = ab
		goto p
	}
	A = ab
	B = bX
aP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ek = *(*int32)(unsafe.Add(a, uint32(A)+16))
	if ek != Z {
		goto j
	}
	if B == 0 {
		goto j
	}
	bY = *(*int32)(unsafe.Add(a, uint32(B)+12))
	el = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if bY != el {
		goto j
	}
	m.StepsLeft = b - 1
	em = Fn7207(m, B+16, f+16, bY)
	a = m.M
	b = m.StepsLeft
	if em == 0 {
		ad = A
		goto p
	}
j:
	bZ = *(*int32)(unsafe.Add(a, uint32(A)+12))
	if bZ == -1 {
		goto o
	}
	ac = aa + bZ
	b0 = *(*int32)(unsafe.Add(a, uint32(ac)+20))
	if b0 != f {
		A = ac
		B = b0
		goto aP
	}
	ad = ac
p:
	ae = ad
aQ:
	if ae == 0 {
		goto k
	}
	en = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	b1 = *(*int32)(unsafe.Add(a, uint32(ae)))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)+12))
	if en == b2 {
		goto k
	}
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(b1)+4)))
	if eo&4 != 0 {
		goto k
	}
	ep = *(*int32)(unsafe.Add(a, uint32(b2)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+208)) = ep + 16
	m.StepsLeft = b - 1
	Fn5450(m, l0, 8430061, c+208)
	a = m.M
	b = m.StepsLeft
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
k:
	er = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if er&64 != 0 {
		goto b
	}
	es = *(*int32)(unsafe.Add(a, uint32(f)))
	b3 = es + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = b3
	if b3 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn5416(m, f)
	a = m.M
	b = m.StepsLeft
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	goto b
o:
	ae = 0
	goto aQ
T:
	b6 = *(*int32)(unsafe.Add(a, uint32(af)+12))
	ag = b6 + 6
	ex = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(ag) < uint32(ex) {
		b8 = af
		b9 = ag
		ca = b6
		goto V
	}
	ah = ag
	goto U
W:
	cc = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	aj = cc + 2
	eE = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(aj) < uint32(eE) {
		ce = ai
		cf = aj
		cg = cc
		goto Y
	}
	ak = aj
	goto X
aa:
	ci = *(*int32)(unsafe.Add(a, uint32(al)+12))
	am = ci + 9
	eJ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(am) < uint32(eJ) {
		ck = al
		cl = am
		cm = ci
		goto ac
	}
	an = am
	goto ab
ae:
	co = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	aq = co + 6
	eQ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(aq) < uint32(eQ) {
		cq = ap
		cr = aq
		cs = co
		goto ag
	}
	ar = aq
	goto af
ai:
	cv = *(*int32)(unsafe.Add(a, uint32(as)+12))
	at = cv + 7
	eY = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(at) < uint32(eY) {
		cx = as
		cy = at
		cz = cv
		goto ak
	}
	au = at
	goto aj
al:
	aH = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aH != 0 {
		goto aR
	}
	aJ = 9
aS:
	m.StepsLeft = b - 1
	Fn5447(m, l0, aJ)
	a = m.M
	b = m.StepsLeft
	fy = m.ExcPending
	if fy != 0 {
		goto a
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(l0)))
	fz = *(*int32)(unsafe.Add(a, uint32(c5)+12))
	c6 = aJ
	c7 = c5
	c8 = fz
aT:
	c9 = c7 + c8
	fA = 0
	fB = int32(*(*uint8)(unsafe.Add(a, _consts[114])))
	*(*uint8)(unsafe.Add(a, uint32(c9)+24)) = uint8(fB)
	gT = *(*int64)(unsafe.Add(a, _consts[115]))
	*(*int64)(unsafe.Add(a, uint32(c9)+16)) = gT
	da = c6
	goto av
an:
	if e != 0 {
		goto aU
	}
	aA = 10
aV:
	m.StepsLeft = b - 1
	Fn5447(m, l0, aA)
	a = m.M
	b = m.StepsLeft
	fh = m.ExcPending
	if fh != 0 {
		goto a
	}
	cO = *(*int32)(unsafe.Add(a, uint32(l0)))
	fi = *(*int32)(unsafe.Add(a, uint32(cO)+12))
	cP = cO
	cQ = aA
	cR = fi
aW:
	cS = cP + cR
	fj = 0
	fk = int32(*(*uint16)(unsafe.Add(a, _consts[116])))
	*(*uint16)(unsafe.Add(a, uint32(cS)+24)) = uint16(fk)
	gQ = *(*int64)(unsafe.Add(a, _consts[117]))
	*(*int64)(unsafe.Add(a, uint32(cS)+16)) = gQ
	C = cQ
	goto i
ao:
	if e != 0 {
		goto aX
	}
	ay = 8
aY:
	m.StepsLeft = b - 1
	Fn5447(m, l0, ay)
	a = m.M
	b = m.StepsLeft
	fe = m.ExcPending
	if fe != 0 {
		goto a
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(l0)))
	ff = *(*int32)(unsafe.Add(a, uint32(cJ)+12))
	cK = cJ
	cL = ay
	cM = ff
aZ:
	*(*int64)(unsafe.Add(a, uint32(cK+cM)+16)) = 2334399943808742000
	C = cL
	goto i
am:
	if e == 0 {
		aw = cB
		goto a0
	}
	cC = *(*int32)(unsafe.Add(a, uint32(e)+12))
	av = cC + 7
	e7 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(av) < uint32(e7) {
		cE = e
		cF = av
		cG = cC
		goto a1
	}
	aw = av
a0:
	m.StepsLeft = b - 1
	Fn5447(m, l0, aw)
	a = m.M
	b = m.StepsLeft
	e8 = m.ExcPending
	if e8 != 0 {
		goto a
	}
	cD = *(*int32)(unsafe.Add(a, uint32(l0)))
	e9 = *(*int32)(unsafe.Add(a, uint32(cD)+12))
	cE = cD
	cF = aw
	cG = e9
a1:
	cH = cE + cG
	fa = 0
	fb = *(*int32)(unsafe.Add(a, _consts[118]))
	*(*int32)(unsafe.Add(a, uint32(cH)+19)) = fb
	fc = *(*int32)(unsafe.Add(a, _consts[119]))
	*(*int32)(unsafe.Add(a, uint32(cH)+16)) = fc
	C = cF
	goto i
aX:
	cI = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ax = cI + 8
	fd = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(ax) < uint32(fd) {
		cK = e
		cL = ax
		cM = cI
		goto aZ
	}
	ay = ax
	goto aY
aU:
	cN = *(*int32)(unsafe.Add(a, uint32(e)+12))
	az = cN + 10
	fg = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(az) < uint32(fg) {
		cP = e
		cQ = az
		cR = cN
		goto aW
	}
	aA = az
	goto aV
ap:
	cT = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aB = cT + 19
	fl = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(aB) < uint32(fl) {
		cV = e
		cW = aB
		cX = cT
		goto ar
	}
	aC = aB
	goto aq
as:
	cY = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	aF = cY + 7
	fr = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(aF) < uint32(fr) {
		c0 = aF
		c1 = aE
		c2 = cY
		goto au
	}
	aG = aF
	goto at
aR:
	c4 = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	aI = c4 + 9
	fx = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(aI) < uint32(fx) {
		c6 = aI
		c7 = aH
		c8 = c4
		goto aT
	}
	aJ = aI
	goto aS
ax:
	fE = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	aL = fE + 1
	fF = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(aL) < uint32(fF) {
		aN = aL
		db = aK
		goto az
	}
	aM = aL
	goto ay
aB:
	fQ = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	fR = 0
	*(*uint8)(unsafe.Add(a, uint32(aO+fQ)+16)) = uint8(fR)
	fS = *(*int32)(unsafe.Add(a, uint32(c)+264))
	i = fS
	goto aC
e:
	dh = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if dh == 0 {
		k = j
		goto q
	}
	aY = j + 16
	gb = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	di = 1
	gc = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	gd = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	dj = int32(uint32(gc)>>14)&di + gd
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aZ == 0 {
		a1 = di
		goto a2
	}
	ge = *(*int32)(unsafe.Add(a, uint32(aZ)+12))
	a0 = ge + 1
	gf = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(a0) < uint32(gf) {
		a2 = a0
		dk = aZ
		goto a3
	}
	a1 = a0
a2:
	m.StepsLeft = b - 1
	Fn5447(m, l0, a1)
	a = m.M
	b = m.StepsLeft
	gg = m.ExcPending
	if gg != 0 {
		goto a
	}
	gh = *(*int32)(unsafe.Add(a, uint32(l0)))
	a2 = a1
	dk = gh
a3:
	gi = 10
	*(*uint8)(unsafe.Add(a, uint32(dk+a2+15))) = uint8(gi)
	gj = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(gj)+12)) = a2
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = dj
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = aY
	m.StepsLeft = b - 1
	Fn5450(m, l0, 8572219, c+80)
	a = m.M
	b = m.StepsLeft
	gk = m.ExcPending
	if gk != 0 {
		goto a
	}
	s = 0
	a3 = dh
a4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dj == s {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = aY
	m.StepsLeft = b - 1
	Fn5450(m, l0, 8570547, c+64)
	a = m.M
	b = m.StepsLeft
	gl = m.ExcPending
	if gl != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5912(m, l0, l1, a3, s, base.B2i32(uint32(s) < uint32(gb)))
	a = m.M
	b = m.StepsLeft
	gm = m.ExcPending
	if gm != 0 {
		goto a
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if a4 != 0 {
		goto a6
	}
	a6 = 1
a7:
	m.StepsLeft = b - 1
	Fn5447(m, l0, a6)
	a = m.M
	b = m.StepsLeft
	gq = m.ExcPending
	if gq != 0 {
		goto a
	}
	gr = *(*int32)(unsafe.Add(a, uint32(l0)))
	a7 = a6
	dl = gr
a8:
	gs = 10
	*(*uint8)(unsafe.Add(a, uint32(dl+a7+15))) = uint8(gs)
	gt = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(gt)+12)) = a7
	s = s + 1
	a3 = a3 + 16
	goto a4
aE:
	fY = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	aS = fY + 1
	fZ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(aS) < uint32(fZ) {
		aU = aS
		dd = aR
		goto aG
	}
	aT = aS
	goto aF
aI:
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = aQ
	m.StepsLeft = b - 1
	Fn5450(m, l0, 8570580, c+96)
	a = m.M
	b = m.StepsLeft
	f9 = m.ExcPending
	if f9 != 0 {
		goto a
	}
	ga = *(*int32)(unsafe.Add(a, uint32(c)+264))
	j = ga
	goto e
q:
	if k == 0 {
		goto a9
	}
	gw = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if gw&64 != 0 {
		goto r
	}
	gx = *(*int32)(unsafe.Add(a, uint32(k)))
	dm = gx + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dm
	if dm != 0 {
		goto r
	}
	m.StepsLeft = b - 1
	Fn5416(m, k)
	a = m.M
	b = m.StepsLeft
	gy = m.ExcPending
	if gy != 0 {
		goto a
	}
r:
	*(*int32)(unsafe.Add(a, uint32(c)+264)) = 0
a9:
	dn = 0
	*(*int32)(unsafe.Add(a, uint32(c)+268)) = dn
	gz = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+5)))
	if gz&32 == dn {
		goto ba
	}
	gA = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	gB = *(*int32)(unsafe.Add(a, uint32(gA+-8)))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l3
	if gB&536870912 != 0 {
		goto bb
	}
	do = 8450234
bc:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = do
	m.StepsLeft = b - 1
	Fn5450(m, l0, 8569855, c+32)
	a = m.M
	b = m.StepsLeft
	gC = m.ExcPending
	if gC != 0 {
		goto a
	}
	dp = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	gD = *(*int32)(unsafe.Add(a, uint32(dp+-8)))
	if gD&33554431 == 0 {
		goto h
	}
	gV = *(*int64)(unsafe.Add(a, uint32(dp+-12)))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = gV
	m.StepsLeft = b - 1
	l = Fn4904(m, c+24)
	a = m.M
	b = m.StepsLeft
	gE = m.ExcPending
	if gE != 0 {
		goto a
	}
	dq = 16
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l + dq
	m.StepsLeft = b - 1
	Fn5450(m, l0, 8569409, c+dq)
	a = m.M
	b = m.StepsLeft
	gF = m.ExcPending
	if gF != 0 {
		goto a
	}
	dr = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if dr&64 != 0 {
		goto h
	}
	gG = *(*int32)(unsafe.Add(a, uint32(l)))
	ds = gG + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ds
	if ds != 0 {
		goto h
	}
	if dr&128 == 0 {
		goto bd
	}
	m.StepsLeft = b - 1
	Fn7239(m, l)
	a = m.M
	b = m.StepsLeft
h:
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if a8 != 0 {
		goto be
	}
	ba = 2
bf:
	m.StepsLeft = b - 1
	Fn5447(m, l0, ba)
	a = m.M
	b = m.StepsLeft
	gJ = m.ExcPending
	if gJ != 0 {
		goto a
	}
	du = *(*int32)(unsafe.Add(a, uint32(l0)))
	gK = *(*int32)(unsafe.Add(a, uint32(du)+12))
	dv = du
	dw = ba
	dx = gK
bg:
	gL = 2653
	*(*uint16)(unsafe.Add(a, uint32(dv+dx)+16)) = uint16(gL)
	gM = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(gM)+12)) = dw
ba:
	*(*int32)(unsafe.Add(a, uint32(c))) = l3
	m.StepsLeft = b - 1
	Fn5450(m, l0, 8570580, c)
	a = m.M
	b = m.StepsLeft
	gN = m.ExcPending
	if gN != 0 {
		goto a
	}
	m.G0 = c + 272
	m.StepsLeft = b
	return
a5:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = aY
	m.StepsLeft = b - 1
	Fn5450(m, l0, 8570580, c+48)
	a = m.M
	b = m.StepsLeft
	gu = m.ExcPending
	if gu != 0 {
		goto a
	}
	gv = *(*int32)(unsafe.Add(a, uint32(c)+264))
	k = gv
	goto q
a6:
	gn = *(*int32)(unsafe.Add(a, uint32(a4)+12))
	a5 = gn + 1
	gp = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(a5) < uint32(gp) {
		a7 = a5
		dl = a4
		goto a8
	}
	a6 = a5
	goto a7
bb:
	do = 8450214
	goto bc
bd:
	m.StepsLeft = b - 1
	Fn5416(m, l)
	a = m.M
	b = m.StepsLeft
	gH = m.ExcPending
	if gH != 0 {
		goto a
	}
	goto h
be:
	dt = *(*int32)(unsafe.Add(a, uint32(a8)+12))
	a9 = dt + 2
	gI = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(a9) < uint32(gI) {
		dv = a8
		dw = a9
		dx = dt
		goto bg
	}
	ba = a9
	goto bf
}
func Fn6811(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var as, c, at, au, av, aw, ax, ay, h, az, aA, aB, i, aC, aD, aE int32
	var j, aF, aG, aH, k, aI, aJ, aK, l, aL, aM, aN, n, aO, aP, aQ int32
	var o, aR, aS, aT, p, aU, aV, aW, q, aX, aY, aZ, r, a0, a1, a2 int32
	var s, a3, a4, a5, t, a6, a7, a8, u, a9, ba, bb, v, bc, bd, be int32
	var w, bf, bg, bh, x, bi, bj, bk, y, bl, bm, bn, z, bo, bp, bq int32
	var A, br, bs, bt, B, bu, bv, bw, C, bx, by, bz, D, bA, bB, bC int32
	var E, bD, bE, bF, F, bG, bH, bI, G, bJ, bK, bL, H, bM, bN, bO int32
	var I, bP, bQ, bR, J, bS, bT, bU, K, bV, bW, bX, L, bY, bZ, b0 int32
	var N, b1, b2, b3, O, b4, b5, b6, P, b7, b8, b9, Q, ca, cb, cc int32
	var R, cd, ce, cf, S, cg, ch, ci, T, cj, ck, cl, U, cm, cn, co int32
	var V, cp, cq, cr, W, cs, ct, cu, X, cv, cw, cx, Y, cy, cz, cA int32
	var Z, cB, cC, cD, aa, cE, cF, cG, ab, cH, cI, cJ, ac, cK, cL, cM int32
	var ad, cN, cO, cP, ae, cQ, cR, cS, af, cT, cU, cV, ag, cW, cX, cY int32
	var ah, cZ, c0, c1, ai, c2, c3, c4, aj, c5, c6, c7, ak, c8, c9, da int32
	var al, db, dc, dd, am, de, df, d, f, dg, dh, di, dj, an, ao, dk int32
	var dl, dm, dn, do, dp, dq, dr, ds, dt, du, dv, dw, dx, dy, dz, dA int32
	var dB, dC, dD, dE, dF, dG, dH, dI, dJ, dK, dL, dM, dN, dO, dP, dQ int32
	var dR, dS, dT, dU, dV, dW, dX, dY, dZ, d0, d1, d2, d3, d4, d5, d6 int32
	var d7, d8, d9, ea, eb, ec, ed, ee, ef, eg, eh, ei, ej, ek, el, em int32
	var en, eo, ep, eq, er, es, et, eu, ev, ew, ex, ey, ez, eA, eB, eC int32
	var eD, eE, eF, eG, eH, eI, eJ, eK, eL, eM, eN, eO, eP, eQ, eR, eS int32
	var eT, eU, eV, eW, eX, eY, eZ, e0, e1, e2, e3, e4, e5, e6, e7, e8 int32
	var e9, fa, fb, fc, fd, fe, ff, fg, fh, fi, fj, fk, fl, fm, fn, fo int32
	var fp, fq, fr, fs, ft, fu, fv, fw, fx, fy, fz, fA, fB, fC, fD, fE int32
	var fF, fG, fH, fI, fJ, fK, fL, fM, fN, fO, fP, fQ, fR, fS, fT, fU int32
	var fV, fW, fX, fY, fZ, f0, f1, f2, f3, f4, ap, f5, f6, e, g, f7 int32
	var f8, f9, ga, aq, ar, gb, gc, gd int32
	as = m.G0
	c = as - 64
	m.G0 = c
	m.StepsLeft = a - 1
	Fn751(m)
	b = m.M
	a = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+36)) = 8507718
	*(*int32)(unsafe.Add(b, uint32(c)+32)) = 8401114
	m.StepsLeft = a - 1
	Fn754(m, 2, c+32)
	b = m.M
	a = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	av = Fn5200(m)
	b = m.M
	a = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+56)) = 775
	*(*int32)(unsafe.Add(b, uint32(c)+48)) = av
	ax = 0
	ay = *(*int32)(unsafe.Add(b, _consts[120]))
	h = 1
	m.StepsLeft = a - 1
	Fn6230(m, ay, c+48, ax, h, h)
	b = m.M
	a = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	aA = 0
	aB = *(*int32)(unsafe.Add(b, _consts[121]))
	i = 1
	m.StepsLeft = a - 1
	Fn6230(m, aB, c+48, aA, i, i)
	b = m.M
	a = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	aD = 0
	aE = *(*int32)(unsafe.Add(b, _consts[122]))
	j = 1
	m.StepsLeft = a - 1
	Fn6230(m, aE, c+48, aD, j, j)
	b = m.M
	a = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	aG = 0
	aH = *(*int32)(unsafe.Add(b, _consts[123]))
	k = 1
	m.StepsLeft = a - 1
	Fn6230(m, aH, c+48, aG, k, k)
	b = m.M
	a = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	aJ = 0
	aK = *(*int32)(unsafe.Add(b, _consts[124]))
	l = 1
	m.StepsLeft = a - 1
	Fn6230(m, aK, c+48, aJ, l, l)
	b = m.M
	a = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	aM = 0
	aN = *(*int32)(unsafe.Add(b, _consts[125]))
	n = 1
	m.StepsLeft = a - 1
	Fn6230(m, aN, c+48, aM, n, n)
	b = m.M
	a = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	aP = 0
	aQ = *(*int32)(unsafe.Add(b, _consts[126]))
	o = 1
	m.StepsLeft = a - 1
	Fn6230(m, aQ, c+48, aP, o, o)
	b = m.M
	a = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	aS = 0
	aT = *(*int32)(unsafe.Add(b, _consts[127]))
	p = 1
	m.StepsLeft = a - 1
	Fn6230(m, aT, c+48, aS, p, p)
	b = m.M
	a = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	aV = 0
	aW = *(*int32)(unsafe.Add(b, _consts[128]))
	q = 1
	m.StepsLeft = a - 1
	Fn6230(m, aW, c+48, aV, q, q)
	b = m.M
	a = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	aY = 0
	aZ = *(*int32)(unsafe.Add(b, _consts[129]))
	r = 1
	m.StepsLeft = a - 1
	Fn6230(m, aZ, c+48, aY, r, r)
	b = m.M
	a = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	a1 = 0
	a2 = *(*int32)(unsafe.Add(b, _consts[130]))
	s = 1
	m.StepsLeft = a - 1
	Fn6230(m, a2, c+48, a1, s, s)
	b = m.M
	a = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	a4 = 0
	a5 = *(*int32)(unsafe.Add(b, _consts[131]))
	t = 1
	m.StepsLeft = a - 1
	Fn6230(m, a5, c+48, a4, t, t)
	b = m.M
	a = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	a7 = 0
	a8 = *(*int32)(unsafe.Add(b, _consts[132]))
	u = 1
	m.StepsLeft = a - 1
	Fn6230(m, a8, c+48, a7, u, u)
	b = m.M
	a = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	ba = 0
	bb = *(*int32)(unsafe.Add(b, _consts[133]))
	v = 1
	m.StepsLeft = a - 1
	Fn6230(m, bb, c+48, ba, v, v)
	b = m.M
	a = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	bd = 0
	be = *(*int32)(unsafe.Add(b, _consts[134]))
	w = 1
	m.StepsLeft = a - 1
	Fn6230(m, be, c+48, bd, w, w)
	b = m.M
	a = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	bg = 0
	bh = *(*int32)(unsafe.Add(b, _consts[135]))
	x = 1
	m.StepsLeft = a - 1
	Fn6230(m, bh, c+48, bg, x, x)
	b = m.M
	a = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	bj = 0
	bk = *(*int32)(unsafe.Add(b, _consts[136]))
	y = 1
	m.StepsLeft = a - 1
	Fn6230(m, bk, c+48, bj, y, y)
	b = m.M
	a = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	bm = 0
	bn = *(*int32)(unsafe.Add(b, _consts[137]))
	z = 1
	m.StepsLeft = a - 1
	Fn6230(m, bn, c+48, bm, z, z)
	b = m.M
	a = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	bp = 0
	bq = *(*int32)(unsafe.Add(b, _consts[138]))
	A = 1
	m.StepsLeft = a - 1
	Fn6230(m, bq, c+48, bp, A, A)
	b = m.M
	a = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	bs = 0
	bt = *(*int32)(unsafe.Add(b, _consts[139]))
	B = 1
	m.StepsLeft = a - 1
	Fn6230(m, bt, c+48, bs, B, B)
	b = m.M
	a = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	bv = 0
	bw = *(*int32)(unsafe.Add(b, _consts[140]))
	C = 1
	m.StepsLeft = a - 1
	Fn6230(m, bw, c+48, bv, C, C)
	b = m.M
	a = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	by = 0
	bz = *(*int32)(unsafe.Add(b, _consts[141]))
	D = 1
	m.StepsLeft = a - 1
	Fn6230(m, bz, c+48, by, D, D)
	b = m.M
	a = m.StepsLeft
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	bB = 0
	bC = *(*int32)(unsafe.Add(b, _consts[142]))
	E = 1
	m.StepsLeft = a - 1
	Fn6230(m, bC, c+48, bB, E, E)
	b = m.M
	a = m.StepsLeft
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	bE = 0
	bF = *(*int32)(unsafe.Add(b, _consts[143]))
	F = 1
	m.StepsLeft = a - 1
	Fn6230(m, bF, c+48, bE, F, F)
	b = m.M
	a = m.StepsLeft
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	bH = 0
	bI = *(*int32)(unsafe.Add(b, _consts[144]))
	G = 1
	m.StepsLeft = a - 1
	Fn6230(m, bI, c+48, bH, G, G)
	b = m.M
	a = m.StepsLeft
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	bK = 0
	bL = *(*int32)(unsafe.Add(b, _consts[145]))
	H = 1
	m.StepsLeft = a - 1
	Fn6230(m, bL, c+48, bK, H, H)
	b = m.M
	a = m.StepsLeft
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	bN = 0
	bO = *(*int32)(unsafe.Add(b, _consts[146]))
	I = 1
	m.StepsLeft = a - 1
	Fn6230(m, bO, c+48, bN, I, I)
	b = m.M
	a = m.StepsLeft
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	bQ = 0
	bR = *(*int32)(unsafe.Add(b, _consts[147]))
	J = 1
	m.StepsLeft = a - 1
	Fn6230(m, bR, c+48, bQ, J, J)
	b = m.M
	a = m.StepsLeft
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	bT = 0
	bU = *(*int32)(unsafe.Add(b, _consts[148]))
	K = 1
	m.StepsLeft = a - 1
	Fn6230(m, bU, c+48, bT, K, K)
	b = m.M
	a = m.StepsLeft
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	bW = 0
	bX = *(*int32)(unsafe.Add(b, _consts[149]))
	L = 1
	m.StepsLeft = a - 1
	Fn6230(m, bX, c+48, bW, L, L)
	b = m.M
	a = m.StepsLeft
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	bZ = 0
	b0 = *(*int32)(unsafe.Add(b, _consts[150]))
	N = 1
	m.StepsLeft = a - 1
	Fn6230(m, b0, c+48, bZ, N, N)
	b = m.M
	a = m.StepsLeft
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	b2 = 0
	b3 = *(*int32)(unsafe.Add(b, _consts[151]))
	O = 1
	m.StepsLeft = a - 1
	Fn6230(m, b3, c+48, b2, O, O)
	b = m.M
	a = m.StepsLeft
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	b5 = 0
	b6 = *(*int32)(unsafe.Add(b, _consts[152]))
	P = 1
	m.StepsLeft = a - 1
	Fn6230(m, b6, c+48, b5, P, P)
	b = m.M
	a = m.StepsLeft
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	b8 = 0
	b9 = *(*int32)(unsafe.Add(b, _consts[153]))
	Q = 1
	m.StepsLeft = a - 1
	Fn6230(m, b9, c+48, b8, Q, Q)
	b = m.M
	a = m.StepsLeft
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	cb = 0
	cc = *(*int32)(unsafe.Add(b, _consts[154]))
	R = 1
	m.StepsLeft = a - 1
	Fn6230(m, cc, c+48, cb, R, R)
	b = m.M
	a = m.StepsLeft
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	ce = 0
	cf = *(*int32)(unsafe.Add(b, _consts[155]))
	S = 1
	m.StepsLeft = a - 1
	Fn6230(m, cf, c+48, ce, S, S)
	b = m.M
	a = m.StepsLeft
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	ch = 0
	ci = *(*int32)(unsafe.Add(b, _consts[156]))
	T = 1
	m.StepsLeft = a - 1
	Fn6230(m, ci, c+48, ch, T, T)
	b = m.M
	a = m.StepsLeft
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	ck = 0
	cl = *(*int32)(unsafe.Add(b, _consts[157]))
	U = 1
	m.StepsLeft = a - 1
	Fn6230(m, cl, c+48, ck, U, U)
	b = m.M
	a = m.StepsLeft
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	cn = 0
	co = *(*int32)(unsafe.Add(b, _consts[158]))
	V = 1
	m.StepsLeft = a - 1
	Fn6230(m, co, c+48, cn, V, V)
	b = m.M
	a = m.StepsLeft
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	cq = 0
	cr = *(*int32)(unsafe.Add(b, _consts[159]))
	W = 1
	m.StepsLeft = a - 1
	Fn6230(m, cr, c+48, cq, W, W)
	b = m.M
	a = m.StepsLeft
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	ct = 0
	cu = *(*int32)(unsafe.Add(b, _consts[160]))
	X = 1
	m.StepsLeft = a - 1
	Fn6230(m, cu, c+48, ct, X, X)
	b = m.M
	a = m.StepsLeft
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	cw = 0
	cx = *(*int32)(unsafe.Add(b, _consts[161]))
	Y = 1
	m.StepsLeft = a - 1
	Fn6230(m, cx, c+48, cw, Y, Y)
	b = m.M
	a = m.StepsLeft
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	cz = 0
	cA = *(*int32)(unsafe.Add(b, _consts[162]))
	Z = 1
	m.StepsLeft = a - 1
	Fn6230(m, cA, c+48, cz, Z, Z)
	b = m.M
	a = m.StepsLeft
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	cC = 0
	cD = *(*int32)(unsafe.Add(b, _consts[163]))
	aa = 1
	m.StepsLeft = a - 1
	Fn6230(m, cD, c+48, cC, aa, aa)
	b = m.M
	a = m.StepsLeft
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	cF = 0
	cG = *(*int32)(unsafe.Add(b, _consts[164]))
	ab = 1
	m.StepsLeft = a - 1
	Fn6230(m, cG, c+48, cF, ab, ab)
	b = m.M
	a = m.StepsLeft
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	cI = 0
	cJ = *(*int32)(unsafe.Add(b, _consts[165]))
	ac = 1
	m.StepsLeft = a - 1
	Fn6230(m, cJ, c+48, cI, ac, ac)
	b = m.M
	a = m.StepsLeft
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	cL = 0
	cM = *(*int32)(unsafe.Add(b, _consts[166]))
	ad = 1
	m.StepsLeft = a - 1
	Fn6230(m, cM, c+48, cL, ad, ad)
	b = m.M
	a = m.StepsLeft
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	cO = 0
	cP = *(*int32)(unsafe.Add(b, _consts[167]))
	ae = 1
	m.StepsLeft = a - 1
	Fn6230(m, cP, c+48, cO, ae, ae)
	b = m.M
	a = m.StepsLeft
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	cR = 0
	cS = *(*int32)(unsafe.Add(b, _consts[168]))
	af = 1
	m.StepsLeft = a - 1
	Fn6230(m, cS, c+48, cR, af, af)
	b = m.M
	a = m.StepsLeft
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	cU = 0
	cV = *(*int32)(unsafe.Add(b, _consts[169]))
	ag = 1
	m.StepsLeft = a - 1
	Fn6230(m, cV, c+48, cU, ag, ag)
	b = m.M
	a = m.StepsLeft
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	cX = 0
	cY = *(*int32)(unsafe.Add(b, _consts[170]))
	ah = 1
	m.StepsLeft = a - 1
	Fn6230(m, cY, c+48, cX, ah, ah)
	b = m.M
	a = m.StepsLeft
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	c0 = 0
	c1 = *(*int32)(unsafe.Add(b, _consts[171]))
	ai = 1
	m.StepsLeft = a - 1
	Fn6230(m, c1, c+48, c0, ai, ai)
	b = m.M
	a = m.StepsLeft
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	c3 = 0
	c4 = *(*int32)(unsafe.Add(b, _consts[172]))
	aj = 1
	m.StepsLeft = a - 1
	Fn6230(m, c4, c+48, c3, aj, aj)
	b = m.M
	a = m.StepsLeft
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	c6 = 0
	c7 = *(*int32)(unsafe.Add(b, _consts[173]))
	ak = 1
	m.StepsLeft = a - 1
	Fn6230(m, c7, c+48, c6, ak, ak)
	b = m.M
	a = m.StepsLeft
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	c9 = 0
	da = *(*int32)(unsafe.Add(b, _consts[174]))
	al = 1
	m.StepsLeft = a - 1
	Fn6230(m, da, c+48, c9, al, al)
	b = m.M
	a = m.StepsLeft
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	dc = Fn5425(m, 8581403)
	b = m.M
	a = m.StepsLeft
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+44)) = dc
	am = *(*int32)(unsafe.Add(b, uint32(c)+48))
	de = *(*int32)(unsafe.Add(b, uint32(am)+20))
	df = *(*int32)(unsafe.Add(b, uint32(am)+16))
	d = df
	f = de * 24
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if f == 0 {
		goto c
	}
	dg = int32(*(*uint8)(unsafe.Add(b, uint32(d+8))))
	if dg == 0 {
		goto d
	}
	m.StepsLeft = a - 1
	Fn6812(m, d, c+44)
	b = m.M
	a = m.StepsLeft
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
d:
	d = d + 24
	f = f + -24
	goto b
a:
	m.StepsLeft = a
	return
c:
	di = *(*int32)(unsafe.Add(b, uint32(c)+48))
	m.StepsLeft = a - 1
	Fn5253(m, di)
	b = m.M
	a = m.StepsLeft
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = 8425188
	an = *(*int32)(unsafe.Add(b, uint32(c)+44))
	ao = 2
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = an + ao
	m.StepsLeft = a - 1
	Fn754(m, ao, c+16)
	b = m.M
	a = m.StepsLeft
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn5416(m, an)
	b = m.M
	a = m.StepsLeft
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	dm = Fn5200(m)
	b = m.M
	a = m.StepsLeft
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+56)) = 775
	*(*int32)(unsafe.Add(b, uint32(c)+48)) = dm
	do = 0
	dp = *(*int32)(unsafe.Add(b, _consts[120]))
	m.StepsLeft = a - 1
	Fn6230(m, dp, c+48, do, -1, 1)
	b = m.M
	a = m.StepsLeft
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	dr = 0
	ds = *(*int32)(unsafe.Add(b, _consts[121]))
	m.StepsLeft = a - 1
	Fn6230(m, ds, c+48, dr, -1, 1)
	b = m.M
	a = m.StepsLeft
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	du = 0
	dv = *(*int32)(unsafe.Add(b, _consts[122]))
	m.StepsLeft = a - 1
	Fn6230(m, dv, c+48, du, -1, 1)
	b = m.M
	a = m.StepsLeft
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	dx = 0
	dy = *(*int32)(unsafe.Add(b, _consts[123]))
	m.StepsLeft = a - 1
	Fn6230(m, dy, c+48, dx, -1, 1)
	b = m.M
	a = m.StepsLeft
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	dA = 0
	dB = *(*int32)(unsafe.Add(b, _consts[124]))
	m.StepsLeft = a - 1
	Fn6230(m, dB, c+48, dA, -1, 1)
	b = m.M
	a = m.StepsLeft
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	dD = 0
	dE = *(*int32)(unsafe.Add(b, _consts[125]))
	m.StepsLeft = a - 1
	Fn6230(m, dE, c+48, dD, -1, 1)
	b = m.M
	a = m.StepsLeft
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	dG = 0
	dH = *(*int32)(unsafe.Add(b, _consts[126]))
	m.StepsLeft = a - 1
	Fn6230(m, dH, c+48, dG, -1, 1)
	b = m.M
	a = m.StepsLeft
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	dJ = 0
	dK = *(*int32)(unsafe.Add(b, _consts[127]))
	m.StepsLeft = a - 1
	Fn6230(m, dK, c+48, dJ, -1, 1)
	b = m.M
	a = m.StepsLeft
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	dM = 0
	dN = *(*int32)(unsafe.Add(b, _consts[128]))
	m.StepsLeft = a - 1
	Fn6230(m, dN, c+48, dM, -1, 1)
	b = m.M
	a = m.StepsLeft
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	dP = 0
	dQ = *(*int32)(unsafe.Add(b, _consts[129]))
	m.StepsLeft = a - 1
	Fn6230(m, dQ, c+48, dP, -1, 1)
	b = m.M
	a = m.StepsLeft
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	dS = 0
	dT = *(*int32)(unsafe.Add(b, _consts[130]))
	m.StepsLeft = a - 1
	Fn6230(m, dT, c+48, dS, -1, 1)
	b = m.M
	a = m.StepsLeft
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	dV = 0
	dW = *(*int32)(unsafe.Add(b, _consts[131]))
	m.StepsLeft = a - 1
	Fn6230(m, dW, c+48, dV, -1, 1)
	b = m.M
	a = m.StepsLeft
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	dY = 0
	dZ = *(*int32)(unsafe.Add(b, _consts[132]))
	m.StepsLeft = a - 1
	Fn6230(m, dZ, c+48, dY, -1, 1)
	b = m.M
	a = m.StepsLeft
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	d1 = 0
	d2 = *(*int32)(unsafe.Add(b, _consts[133]))
	m.StepsLeft = a - 1
	Fn6230(m, d2, c+48, d1, -1, 1)
	b = m.M
	a = m.StepsLeft
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	d4 = 0
	d5 = *(*int32)(unsafe.Add(b, _consts[134]))
	m.StepsLeft = a - 1
	Fn6230(m, d5, c+48, d4, -1, 1)
	b = m.M
	a = m.StepsLeft
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	d7 = 0
	d8 = *(*int32)(unsafe.Add(b, _consts[135]))
	m.StepsLeft = a - 1
	Fn6230(m, d8, c+48, d7, -1, 1)
	b = m.M
	a = m.StepsLeft
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	ea = 0
	eb = *(*int32)(unsafe.Add(b, _consts[136]))
	m.StepsLeft = a - 1
	Fn6230(m, eb, c+48, ea, -1, 1)
	b = m.M
	a = m.StepsLeft
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	ed = 0
	ee = *(*int32)(unsafe.Add(b, _consts[137]))
	m.StepsLeft = a - 1
	Fn6230(m, ee, c+48, ed, -1, 1)
	b = m.M
	a = m.StepsLeft
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	eg = 0
	eh = *(*int32)(unsafe.Add(b, _consts[138]))
	m.StepsLeft = a - 1
	Fn6230(m, eh, c+48, eg, -1, 1)
	b = m.M
	a = m.StepsLeft
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	ej = 0
	ek = *(*int32)(unsafe.Add(b, _consts[139]))
	m.StepsLeft = a - 1
	Fn6230(m, ek, c+48, ej, -1, 1)
	b = m.M
	a = m.StepsLeft
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	em = 0
	en = *(*int32)(unsafe.Add(b, _consts[140]))
	m.StepsLeft = a - 1
	Fn6230(m, en, c+48, em, -1, 1)
	b = m.M
	a = m.StepsLeft
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	ep = 0
	eq = *(*int32)(unsafe.Add(b, _consts[141]))
	m.StepsLeft = a - 1
	Fn6230(m, eq, c+48, ep, -1, 1)
	b = m.M
	a = m.StepsLeft
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	es = 0
	et = *(*int32)(unsafe.Add(b, _consts[142]))
	m.StepsLeft = a - 1
	Fn6230(m, et, c+48, es, -1, 1)
	b = m.M
	a = m.StepsLeft
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	ev = 0
	ew = *(*int32)(unsafe.Add(b, _consts[143]))
	m.StepsLeft = a - 1
	Fn6230(m, ew, c+48, ev, -1, 1)
	b = m.M
	a = m.StepsLeft
	ex = m.ExcPending
	if ex != 0 {
		goto a
	}
	ey = 0
	ez = *(*int32)(unsafe.Add(b, _consts[144]))
	m.StepsLeft = a - 1
	Fn6230(m, ez, c+48, ey, -1, 1)
	b = m.M
	a = m.StepsLeft
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
	eB = 0
	eC = *(*int32)(unsafe.Add(b, _consts[145]))
	m.StepsLeft = a - 1
	Fn6230(m, eC, c+48, eB, -1, 1)
	b = m.M
	a = m.StepsLeft
	eD = m.ExcPending
	if eD != 0 {
		goto a
	}
	eE = 0
	eF = *(*int32)(unsafe.Add(b, _consts[146]))
	m.StepsLeft = a - 1
	Fn6230(m, eF, c+48, eE, -1, 1)
	b = m.M
	a = m.StepsLeft
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	eH = 0
	eI = *(*int32)(unsafe.Add(b, _consts[147]))
	m.StepsLeft = a - 1
	Fn6230(m, eI, c+48, eH, -1, 1)
	b = m.M
	a = m.StepsLeft
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	eK = 0
	eL = *(*int32)(unsafe.Add(b, _consts[148]))
	m.StepsLeft = a - 1
	Fn6230(m, eL, c+48, eK, -1, 1)
	b = m.M
	a = m.StepsLeft
	eM = m.ExcPending
	if eM != 0 {
		goto a
	}
	eN = 0
	eO = *(*int32)(unsafe.Add(b, _consts[149]))
	m.StepsLeft = a - 1
	Fn6230(m, eO, c+48, eN, -1, 1)
	b = m.M
	a = m.StepsLeft
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
	eQ = 0
	eR = *(*int32)(unsafe.Add(b, _consts[150]))
	m.StepsLeft = a - 1
	Fn6230(m, eR, c+48, eQ, -1, 1)
	b = m.M
	a = m.StepsLeft
	eS = m.ExcPending
	if eS != 0 {
		goto a
	}
	eT = 0
	eU = *(*int32)(unsafe.Add(b, _consts[151]))
	m.StepsLeft = a - 1
	Fn6230(m, eU, c+48, eT, -1, 1)
	b = m.M
	a = m.StepsLeft
	eV = m.ExcPending
	if eV != 0 {
		goto a
	}
	eW = 0
	eX = *(*int32)(unsafe.Add(b, _consts[152]))
	m.StepsLeft = a - 1
	Fn6230(m, eX, c+48, eW, -1, 1)
	b = m.M
	a = m.StepsLeft
	eY = m.ExcPending
	if eY != 0 {
		goto a
	}
	eZ = 0
	e0 = *(*int32)(unsafe.Add(b, _consts[153]))
	m.StepsLeft = a - 1
	Fn6230(m, e0, c+48, eZ, -1, 1)
	b = m.M
	a = m.StepsLeft
	e1 = m.ExcPending
	if e1 != 0 {
		goto a
	}
	e2 = 0
	e3 = *(*int32)(unsafe.Add(b, _consts[154]))
	m.StepsLeft = a - 1
	Fn6230(m, e3, c+48, e2, -1, 1)
	b = m.M
	a = m.StepsLeft
	e4 = m.ExcPending
	if e4 != 0 {
		goto a
	}
	e5 = 0
	e6 = *(*int32)(unsafe.Add(b, _consts[155]))
	m.StepsLeft = a - 1
	Fn6230(m, e6, c+48, e5, -1, 1)
	b = m.M
	a = m.StepsLeft
	e7 = m.ExcPending
	if e7 != 0 {
		goto a
	}
	e8 = 0
	e9 = *(*int32)(unsafe.Add(b, _consts[156]))
	m.StepsLeft = a - 1
	Fn6230(m, e9, c+48, e8, -1, 1)
	b = m.M
	a = m.StepsLeft
	fa = m.ExcPending
	if fa != 0 {
		goto a
	}
	fb = 0
	fc = *(*int32)(unsafe.Add(b, _consts[157]))
	m.StepsLeft = a - 1
	Fn6230(m, fc, c+48, fb, -1, 1)
	b = m.M
	a = m.StepsLeft
	fd = m.ExcPending
	if fd != 0 {
		goto a
	}
	fe = 0
	ff = *(*int32)(unsafe.Add(b, _consts[158]))
	m.StepsLeft = a - 1
	Fn6230(m, ff, c+48, fe, -1, 1)
	b = m.M
	a = m.StepsLeft
	fg = m.ExcPending
	if fg != 0 {
		goto a
	}
	fh = 0
	fi = *(*int32)(unsafe.Add(b, _consts[159]))
	m.StepsLeft = a - 1
	Fn6230(m, fi, c+48, fh, -1, 1)
	b = m.M
	a = m.StepsLeft
	fj = m.ExcPending
	if fj != 0 {
		goto a
	}
	fk = 0
	fl = *(*int32)(unsafe.Add(b, _consts[160]))
	m.StepsLeft = a - 1
	Fn6230(m, fl, c+48, fk, -1, 1)
	b = m.M
	a = m.StepsLeft
	fm = m.ExcPending
	if fm != 0 {
		goto a
	}
	fn = 0
	fo = *(*int32)(unsafe.Add(b, _consts[161]))
	m.StepsLeft = a - 1
	Fn6230(m, fo, c+48, fn, -1, 1)
	b = m.M
	a = m.StepsLeft
	fp = m.ExcPending
	if fp != 0 {
		goto a
	}
	fq = 0
	fr = *(*int32)(unsafe.Add(b, _consts[162]))
	m.StepsLeft = a - 1
	Fn6230(m, fr, c+48, fq, -1, 1)
	b = m.M
	a = m.StepsLeft
	fs = m.ExcPending
	if fs != 0 {
		goto a
	}
	ft = 0
	fu = *(*int32)(unsafe.Add(b, _consts[163]))
	m.StepsLeft = a - 1
	Fn6230(m, fu, c+48, ft, -1, 1)
	b = m.M
	a = m.StepsLeft
	fv = m.ExcPending
	if fv != 0 {
		goto a
	}
	fw = 0
	fx = *(*int32)(unsafe.Add(b, _consts[164]))
	m.StepsLeft = a - 1
	Fn6230(m, fx, c+48, fw, -1, 1)
	b = m.M
	a = m.StepsLeft
	fy = m.ExcPending
	if fy != 0 {
		goto a
	}
	fz = 0
	fA = *(*int32)(unsafe.Add(b, _consts[165]))
	m.StepsLeft = a - 1
	Fn6230(m, fA, c+48, fz, -1, 1)
	b = m.M
	a = m.StepsLeft
	fB = m.ExcPending
	if fB != 0 {
		goto a
	}
	fC = 0
	fD = *(*int32)(unsafe.Add(b, _consts[166]))
	m.StepsLeft = a - 1
	Fn6230(m, fD, c+48, fC, -1, 1)
	b = m.M
	a = m.StepsLeft
	fE = m.ExcPending
	if fE != 0 {
		goto a
	}
	fF = 0
	fG = *(*int32)(unsafe.Add(b, _consts[167]))
	m.StepsLeft = a - 1
	Fn6230(m, fG, c+48, fF, -1, 1)
	b = m.M
	a = m.StepsLeft
	fH = m.ExcPending
	if fH != 0 {
		goto a
	}
	fI = 0
	fJ = *(*int32)(unsafe.Add(b, _consts[168]))
	m.StepsLeft = a - 1
	Fn6230(m, fJ, c+48, fI, -1, 1)
	b = m.M
	a = m.StepsLeft
	fK = m.ExcPending
	if fK != 0 {
		goto a
	}
	fL = 0
	fM = *(*int32)(unsafe.Add(b, _consts[169]))
	m.StepsLeft = a - 1
	Fn6230(m, fM, c+48, fL, -1, 1)
	b = m.M
	a = m.StepsLeft
	fN = m.ExcPending
	if fN != 0 {
		goto a
	}
	fO = 0
	fP = *(*int32)(unsafe.Add(b, _consts[170]))
	m.StepsLeft = a - 1
	Fn6230(m, fP, c+48, fO, -1, 1)
	b = m.M
	a = m.StepsLeft
	fQ = m.ExcPending
	if fQ != 0 {
		goto a
	}
	fR = 0
	fS = *(*int32)(unsafe.Add(b, _consts[171]))
	m.StepsLeft = a - 1
	Fn6230(m, fS, c+48, fR, -1, 1)
	b = m.M
	a = m.StepsLeft
	fT = m.ExcPending
	if fT != 0 {
		goto a
	}
	fU = 0
	fV = *(*int32)(unsafe.Add(b, _consts[172]))
	m.StepsLeft = a - 1
	Fn6230(m, fV, c+48, fU, -1, 1)
	b = m.M
	a = m.StepsLeft
	fW = m.ExcPending
	if fW != 0 {
		goto a
	}
	fX = 0
	fY = *(*int32)(unsafe.Add(b, _consts[173]))
	m.StepsLeft = a - 1
	Fn6230(m, fY, c+48, fX, -1, 1)
	b = m.M
	a = m.StepsLeft
	fZ = m.ExcPending
	if fZ != 0 {
		goto a
	}
	f0 = 0
	f1 = *(*int32)(unsafe.Add(b, _consts[174]))
	m.StepsLeft = a - 1
	Fn6230(m, f1, c+48, f0, -1, 1)
	b = m.M
	a = m.StepsLeft
	f2 = m.ExcPending
	if f2 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	f3 = Fn5425(m, 8581403)
	b = m.M
	a = m.StepsLeft
	f4 = m.ExcPending
	if f4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+44)) = f3
	ap = *(*int32)(unsafe.Add(b, uint32(c)+48))
	f5 = *(*int32)(unsafe.Add(b, uint32(ap)+20))
	f6 = *(*int32)(unsafe.Add(b, uint32(ap)+16))
	e = f6
	g = f5 * 24
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if g == 0 {
		goto f
	}
	f7 = int32(*(*uint8)(unsafe.Add(b, uint32(e+8))))
	if f7 == 0 {
		goto g
	}
	m.StepsLeft = a - 1
	Fn6812(m, e, c+44)
	b = m.M
	a = m.StepsLeft
	f8 = m.ExcPending
	if f8 != 0 {
		goto a
	}
g:
	e = e + 24
	g = g + -24
	goto e
f:
	f9 = *(*int32)(unsafe.Add(b, uint32(c)+48))
	m.StepsLeft = a - 1
	Fn5253(m, f9)
	b = m.M
	a = m.StepsLeft
	ga = m.ExcPending
	if ga != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = 8422979
	aq = *(*int32)(unsafe.Add(b, uint32(c)+44))
	ar = 2
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = aq + ar
	m.StepsLeft = a - 1
	Fn754(m, ar, c)
	b = m.M
	a = m.StepsLeft
	gb = m.ExcPending
	if gb != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn5416(m, aq)
	b = m.M
	a = m.StepsLeft
	gc = m.ExcPending
	if gc != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn753(m)
	b = m.M
	a = m.StepsLeft
	gd = m.ExcPending
	if gd != 0 {
		goto a
	}
	m.G0 = c + 64
	m.StepsLeft = a
	return
}
func Fn7192(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bd, cr, c, cs, ct, cu, cv, be, bf, h, p, l, B, C, cw, aa int32
	var at, bg, cx, cy, cz, au, cA, cB, cC, cD, av, bh, bi, bj, cE, aw int32
	var cF, cG, cH, cI, ax, cJ, cK, cL, cM, ab, ay, cN, cO, cP, cQ, ac int32
	var ad, cR, cS, cT, cU, bk, cV, az, cW, cX, L, v, e, aA, bl, bm int32
	var bn, bo, bp, bq, br, aB, aC, ae, N, aD, aE, cY, bs, o, w, f int32
	var g, O, aF, cZ, bt, bu, aG, c0, bv, bw, d, D, P, c1, E, s int32
	var bx, by, c2, c3, c4, aH, c5, c6, c7, c8, aI, bz, bA, bB, c9, af int32
	var da, aJ, aK, aL, bC, db, dc, dd, de, df, aM, aN, ag, dg, bD, bE int32
	var bF, bG, bH, bI, ah, dh, di, dj, dk, dl, dm, bJ, aO, q, aP, bK int32
	var ai, bL, aj, bM, bN, aQ, bO, bP, bQ, ak, al, Q, dn, R, bR, bS int32
	var bT, u, aR, F, aS, do, dp, dq, dr, aT, ds, G, aU, bU, S, am int32
	var aV, aW, bV, bW, bX, dt, bY, du, bZ, b0, an, b1, b2, aX, ao, b3 int32
	var b4, dv, b5, b6, x, dw, T, b7, b8, b9, ca, cb, dx, cc, cd, ce int32
	var H, aY, ap, aZ, dy, dz, dA, dB, a0, dC, a1, cf, cg, ch, aq, a2 int32
	var dD, dE, dF, dG, a3, dH, a4, dI, dJ, dK, dL, ci, dM, ar, U, as int32
	var t, r, cj, ck, cl, dN, dO, i, j, k, dP, dQ, a5, a6, a7, a8 int32
	var cm, cn, y, z, A, co, I, V, W, X, cp, J, K int32
	var n, dR, dS, dT, dU, dV, dW, a9, Y, dX, Z, dY, dZ, ba, bb, d0 int64
	var d1, cq, d2, bc int64
	var d3 float32
	var d4 float64
	_, _, _, _ = ct, cZ, c0, c1
	bd = 0
	cr = m.G0
	c = cr - 320
	m.G0 = c
	cs = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if cs != 0 {
		goto H
	}
	m.StepsLeft = b - 1
	ct = Fn7153(m, l0)
	a = m.M
	b = m.StepsLeft
	cu = m.ExcPending
	if cu != 0 {
		goto b
	}
	cv = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if cv == 0 {
		cp = c
		goto I
	}
H:
	be = c + 32
	bf = be | 10
	h = l1
	p = l2
	l = 0
	n = 0
	B = bd
	C = bd
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	switch cw {
	case 0:
		J = c
		K = l
		goto f
	default:
	case 9, 10, 11, 12, 13, 32:
		goto J
	case 37:
		goto K
	}
L:
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = 0
	cF = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	cG = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = base.I64_extend_i32_s(cF - cG)
	cH = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = cH
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if cI != 37 {
		goto M
	}
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cJ = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if ax == cJ {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ax + 1
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	ab = cK
O:
	if uint32(ab+-9) < 5 {
		goto p
	}
	if ab == 32 {
		goto p
	}
	ac = h + 1
	ad = ab
q:
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	if ad == cR {
		goto P
	}
	dT = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if dT < 0 {
		goto Q
	}
	cS = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = cS + -1
Q:
	if -1 < ad {
		J = c
		K = l
		goto f
	}
	if l != 0 {
		J = c
		K = l
		goto f
	}
	cp = c
I:
	J = cp
	K = -1
f:
	m.G0 = J + 320
	m.StepsLeft = b
	return K
b:
	m.StepsLeft = b
	return 0
g:
	if V == 0 {
		J = c
		K = I
		goto f
	}
	m.StepsLeft = b - 1
	Fn7239(m, W)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn7239(m, X)
	a = m.M
	b = m.StepsLeft
	J = c
	K = I
	goto f
d:
	if l != 0 {
		goto R
	}
	co = -1
S:
	I = co
	V = y
	W = z
	X = A
	goto g
r:
	cn = 0
	y = 1
	z = cn
	A = cn
	goto d
s:
	y = o
	z = cm
	A = u
	goto d
T:
	cm = 0
	goto s
m:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if uint32((aA+-48)&255) <= 9 {
		goto U
	}
	ae = L
	N = 0
	aD = aA
V:
	if aD&255 == 109 {
		goto W
	}
	bs = aD
	o = 0
	w = ae
	f = B
	g = C
X:
	O = w + 1
	switch bs&255 + -65 {
	case 0, 2, 4, 5, 6, 18, 23, 26, 32, 34, 35, 36, 37, 38, 40, 45, 46, 47, 50, 52, 55:
		goto Y
	default:
		y = o
		z = f
		A = g
		goto d
	case 11:
		goto Z
	case 39:
		goto aa
	case 41:
		d = O
		D = 3
		goto e
	case 43:
		goto ab
	case 51, 57:
		goto ac
	}
ad:
	bk = aw + -48
	if 9 < uint32(bk) {
		goto t
	}
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(h)+2)))
	if cV != 36 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(c)+316)) = p
	if 49 < uint32(aw) {
		goto ae
	}
	az = p
af:
	*(*int32)(unsafe.Add(a, uint32(c)+312)) = az + 4
	cW = *(*int32)(unsafe.Add(a, uint32(az)))
	L = h + 3
	v = p
	e = cW
	goto m
ag:
	L = h + 2
	v = p
	e = 0
	goto m
K:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	switch aw + -37 {
	case 0:
		goto L
	default:
		goto ad
	case 5:
		goto ag
	}
J:
	aa = h
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	at = aa + 1
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	if uint32(bg+-9) < 5 {
		aa = at
		goto u
	}
	if bg == 32 {
		aa = at
		goto u
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = 0
	cx = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	cy = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = base.I64_extend_i32_s(cx - cy)
	cz = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = cz
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	au = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cA = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if au == cA {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = au + 1
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	av = cB
ai:
	if uint32(av+-9) < 5 {
		goto v
	}
	if av == 32 {
		goto v
	}
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dR = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if dR < 0 {
		bj = bh
		goto aj
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bi
	bj = bi
aj:
	dS = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	cE = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	h = aa + 1
	n = dS + n + base.I64_extend_i32_s(bj-cE)
	goto c
ah:
	m.StepsLeft = b - 1
	cC = Fn7047(m, l0)
	a = m.M
	b = m.StepsLeft
	cD = m.ExcPending
	if cD != 0 {
		goto b
	}
	av = cC
	goto ai
M:
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cN = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if ay == cN {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ay + 1
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	ac = h
	ad = cO
	goto q
N:
	m.StepsLeft = b - 1
	cL = Fn7047(m, l0)
	a = m.M
	b = m.StepsLeft
	cM = m.ExcPending
	if cM != 0 {
		goto b
	}
	ab = cL
	goto O
ak:
	m.StepsLeft = b - 1
	cP = Fn7047(m, l0)
	a = m.M
	b = m.StepsLeft
	cQ = m.ExcPending
	if cQ != 0 {
		goto b
	}
	ac = h
	ad = cP
	goto q
P:
	dU = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	cT = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cU = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	h = ac + 1
	n = dU + n + base.I64_extend_i32_s(cT-cU)
	goto c
t:
	cX = *(*int32)(unsafe.Add(a, uint32(p)))
	L = h + 1
	v = p + 4
	e = cX
	goto m
ae:
	az = p + bk<<2 + -4
	goto af
U:
	bl = L
	bm = 0
	bn = aA
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bo = 10
	bp = 255
	bq = -48
	br = bm*bo + bn&bp + bq
	aB = bl + 1
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	if uint32((aC+bq)&bp) < uint32(bo) {
		bl = aB
		bm = br
		bn = aC
		goto al
	}
	ae = aB
	N = br
	aD = aC
	goto V
W:
	aE = 0
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+1)))
	bs = cY
	o = base.B2i32(e != aE)
	w = ae + 1
	f = aE
	g = aE
	goto X
e:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	c1 = base.B2i32(P&47 == 3)
	if P&47 == 3 {
		goto am
	}
	E = D
an:
	if P&47 == 3 {
		goto ao
	}
	s = P
ap:
	switch s + -91 {
	case 0:
		a9 = n
		af = N
		goto w
	default:
	case 8:
		goto aq
	case 19:
		goto ar
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = 0
	c2 = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	c3 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = base.I64_extend_i32_s(c2 - c3)
	c4 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = c4
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c5 = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if aH == c5 {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aH + 1
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
	aI = c6
at:
	if uint32(aI+-9) < 5 {
		goto x
	}
	if aI == 32 {
		goto x
	}
	bz = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dV = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if dV < 0 {
		bB = bz
		goto au
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bA
	bB = bA
au:
	dW = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	c9 = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	a9 = dW + n + base.I64_extend_i32_s(bB-c9)
	af = N
w:
	Y = base.I64_extend_i32_s(af)
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = Y
	da = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = base.I64_extend_i32_s(da - aJ)
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if Y == 0 {
		aL = aK
		goto y
	}
	if base.I64_extend_i32_s(aK-aJ) <= Y {
		aL = aK
		goto y
	}
	aL = aJ + base.I32_wrap_i64(Y)
y:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = aL
	bC = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	db = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if bC == db {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bC + 1
aw:
	dX = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if dX < 0 {
		goto ax
	}
	de = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = de + -1
ax:
	switch s + -65 {
	case 0, 4, 5, 6, 32, 36, 37, 38:
		goto ay
	default:
		i = f
		j = g
		k = d
	case 23, 47, 55:
		ah = 16
		goto i
	case 26, 34, 50:
		goto az
	case 35, 52:
		goto aA
	case 40:
		goto aB
	case 46:
		goto aC
	}
a:
	d2 = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	dP = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dQ = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	a5 = l + base.B2i32(e != 0)
	bc = d2 + a9 + base.I64_extend_i32_s(dP-dQ)
	a6 = i
	a7 = j
	a8 = k
z:
	h = a8 + 1
	p = v
	l = a5
	n = bc
	B = a6
	C = a7
	goto c
Y:
	d = w
	D = 0
	goto e
Z:
	d = O
	D = 2
	goto e
ac:
	d = O
	D = 1
	goto e
ab:
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(w)+1)))
	c0 = base.B2i32(aG == 108)
	if aG == 108 {
		goto aD
	}
	bv = O
aE:
	if aG == 108 {
		goto aF
	}
	bw = 1
aG:
	d = bv
	D = bw
	goto e
aa:
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(w)+1)))
	cZ = base.B2i32(aF == 104)
	if aF == 104 {
		goto aH
	}
	bt = O
aI:
	if aF == 104 {
		goto aJ
	}
	bu = -1
aK:
	d = bt
	D = bu
	goto e
aH:
	bt = w + 2
	goto aI
aJ:
	bu = -2
	goto aK
aD:
	bv = w + 2
	goto aE
aF:
	bw = 3
	goto aG
am:
	E = 1
	goto an
ar:
	if e == 0 {
		a5 = l
		bc = n
		a6 = f
		a7 = g
		a8 = d
		goto z
	}
	switch E + 2 {
	case 0:
		goto aL
	case 1:
		goto aM
	case 2, 3:
		goto aN
	default:
		a5 = l
		bc = n
		a6 = f
		a7 = g
		a8 = d
		goto z
	case 5:
		goto aO
	}
aq:
	bx = 1
	if bx < N {
		goto aP
	}
	by = bx
aQ:
	a9 = n
	af = by
	goto w
ao:
	s = P | 32
	goto ap
aP:
	by = N
	goto aQ
aO:
	*(*int64)(unsafe.Add(a, uint32(e))) = n
	h = d + 1
	p = v
	B = f
	C = g
	goto c
aN:
	*(*uint32)(unsafe.Add(a, uint32(e))) = uint32(n)
	h = d + 1
	p = v
	B = f
	C = g
	goto c
aM:
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(n)
	h = d + 1
	p = v
	B = f
	C = g
	goto c
aL:
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(n)
	h = d + 1
	p = v
	B = f
	C = g
	goto c
as:
	m.StepsLeft = b - 1
	c7 = Fn7047(m, l0)
	a = m.M
	b = m.StepsLeft
	c8 = m.ExcPending
	if c8 != 0 {
		goto b
	}
	aI = c7
	goto at
av:
	m.StepsLeft = b - 1
	dc = Fn7047(m, l0)
	a = m.M
	b = m.StepsLeft
	dd = m.ExcPending
	if dd != 0 {
		goto b
	}
	if dc < 0 {
		y = o
		z = f
		A = g
		goto d
	}
	goto aw
n:
	dn = base.B2i32(s != 99)
	if s != 99 {
		goto aR
	}
	R = af + 1
aS:
	if E != 1 {
		goto aT
	}
	if o == 0 {
		bS = e
		goto aU
	}
	m.StepsLeft = b - 1
	bR = Fn7236(m, R<<2)
	a = m.M
	b = m.StepsLeft
	if bR == 0 {
		goto r
	}
	bS = bR
aU:
	*(*int64)(unsafe.Add(a, uint32(c)+304)) = 0
	bT = 0
	u = bS
	aR = R
aV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	F = bT
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	do = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if aS == do {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aS + 1
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(aS))))
	aT = dp
aX:
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(c+32+aT+1))))
	if ds == 0 {
		goto aY
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+27)) = uint8(aT)
	G = c + 28
	aU = c + 27
	bU = c + 304
	if bU != 0 {
		goto aZ
	}
	S = 28037144
a0:
	am = *(*int32)(unsafe.Add(a, uint32(S)))
	if aU != 0 {
		goto a1
	}
	if am != 0 {
		goto j
	}
	x = 0
h:
	if x == -2 {
		goto o
	}
	if x == -1 {
		goto T
	}
	if u == 0 {
		T = F
		goto a2
	}
	dw = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(u+F<<2))) = dw
	T = F + 1
a2:
	if o == 0 {
		F = T
		goto o
	}
	if T != aR {
		F = T
		goto o
	}
	b7 = 1
	b8 = aR<<(uint(b7)%32) | b7
	m.StepsLeft = b - 1
	b9 = Fn7241(m, u, b8<<2)
	a = m.M
	b = m.StepsLeft
	if b9 != 0 {
		bT = T
		u = b9
		aR = b8
		goto aV
	}
	y = 1
	z = 0
	A = u
	goto d
A:
	q = bD
	aP = bJ
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	switch aP {
	case 0:
		goto a3
	default:
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if ai == 45 {
		goto a4
	}
	if ai == 0 {
		y = o
		z = f
		A = g
		goto d
	}
	if ai != 93 {
		ak = q
		al = ai
		goto k
	}
	Q = q
	goto n
a5:
	bJ = 1
	aO = ag ^ 1
	goto A
ay:
	m.StepsLeft = b - 1
	Fn779(m, c, l0, E, 0)
	a = m.M
	b = m.StepsLeft
	dk = m.ExcPending
	if dk != 0 {
		goto b
	}
	dZ = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	dl = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dm = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if dZ == 0-base.I64_extend_i32_s(dl-dm) {
		I = l
		V = o
		W = f
		X = g
		goto g
	}
	if e == 0 {
		i = f
		j = g
		k = d
		goto a
	}
	ba = *(*int64)(unsafe.Add(a, uint32(c)+8))
	bb = *(*int64)(unsafe.Add(a, uint32(c)))
	switch E {
	case 0:
		goto a6
	case 1:
		goto a7
	case 2:
		goto a8
	default:
		i = f
		j = g
		k = d
		goto a
	}
i:
	m.StepsLeft = b - 1
	Z = Fn7189(m, l0, ah, 0, -1)
	a = m.M
	b = m.StepsLeft
	dh = m.ExcPending
	if dh != 0 {
		goto b
	}
	dY = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	di = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dj = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if dY == 0-base.I64_extend_i32_s(di-dj) {
		I = l
		V = o
		W = f
		X = g
		goto g
	}
	if s != 112 {
		goto C
	}
	if e == 0 {
		goto C
	}
	*(*uint32)(unsafe.Add(a, uint32(e))) = uint32(Z)
	i = f
	j = g
	k = d
	goto a
aB:
	ah = 0
	goto i
aA:
	ah = 10
	goto i
aC:
	ah = 8
	goto i
az:
	switch s + -99 {
	case 0, 16:
		goto a9
	default:
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	ag = base.B2i32(aN == 94)
	base.MemoryFill(m, c+32, ag, int32(257))
	dg = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(dg)
	if aN == 94 {
		goto ba
	}
	bD = d + 1
bb:
	if aN == 94 {
		goto bc
	}
	bE = 1
bd:
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(d+bE))))
	if bF == 45 {
		goto be
	}
	if bF == 93 {
		goto bf
	}
	goto a5
a9:
	base.MemoryFill(m, c+32, int32(255), int32(257))
	df = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(df)
	if s != 115 {
		Q = d
		goto n
	}
	aM = 0
	*(*int32)(unsafe.Add(a, uint32(bf))) = aM
	*(*uint8)(unsafe.Add(a, uint32(bf)+4)) = uint8(aM)
	*(*uint8)(unsafe.Add(a, uint32(c)+65)) = uint8(aM)
	Q = d
	goto n
ba:
	bD = d + 2
	goto bb
D:
	bJ = 0
	aO = bI
	goto A
bf:
	bH = ag ^ 1
	*(*uint8)(unsafe.Add(a, uint32(c)+126)) = uint8(bH)
	bI = bH
	goto D
be:
	bG = ag ^ 1
	*(*uint8)(unsafe.Add(a, uint32(c)+78)) = uint8(bG)
	bI = bG
	goto D
bc:
	bE = 2
	goto bd
C:
	if e == 0 {
		i = f
		j = g
		k = d
		goto a
	}
	switch E + 2 {
	case 0:
		goto bg
	case 1:
		goto bh
	case 2, 3:
		goto bi
	default:
		i = f
		j = g
		k = d
		goto a
	case 5:
	}
	*(*int64)(unsafe.Add(a, uint32(e))) = Z
	i = f
	j = g
	k = d
	goto a
bi:
	*(*uint32)(unsafe.Add(a, uint32(e))) = uint32(Z)
	i = f
	j = g
	k = d
	goto a
bh:
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(Z)
	i = f
	j = g
	k = d
	goto a
bg:
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(Z)
	i = f
	j = g
	k = d
	goto a
a8:
	*(*int64)(unsafe.Add(a, uint32(e))) = bb
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = ba
	i = f
	j = g
	k = d
	goto a
a7:
	m.StepsLeft = b - 1
	d4 = Fn7258(m, bb, ba)
	a = m.M
	b = m.StepsLeft
	*(*float64)(unsafe.Add(a, uint32(e))) = d4
	i = f
	j = g
	k = d
	goto a
a6:
	m.StepsLeft = b - 1
	d3 = Fn7259(m, bb, ba)
	a = m.M
	b = m.StepsLeft
	*(*float32)(unsafe.Add(a, uint32(e))) = d3
	i = f
	j = g
	k = d
	goto a
a3:
	bK = 1
	q = q + bK
	aP = bK
	goto B
k:
	*(*uint8)(unsafe.Add(a, uint32(c+32+al)+1)) = uint8(aO)
	q = ak
	aP = 0
	goto B
a4:
	bL = 45
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(q)+1)))
	if aj == 0 {
		ak = q
		al = bL
		goto k
	}
	if aj == 93 {
		ak = q
		al = bL
		goto k
	}
	bM = q + 1
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(q+-1))))
	if uint32(bN) < uint32(aj) {
		goto bj
	}
	bQ = aj
bk:
	ak = bM
	al = bQ
	goto k
bj:
	aQ = bN
bl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*uint8)(unsafe.Add(a, uint32(be|1+aQ))) = uint8(aO)
	bO = aQ + 1
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(bM))))
	if uint32(bO) < uint32(bP) {
		aQ = bO
		goto bl
	}
	bQ = bP
	goto bk
aR:
	R = 31
	goto aS
l:
	cj = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d0 = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if d0 < 0 {
		cl = cj
		goto bm
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ck
	cl = ck
bm:
	d1 = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	dN = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	cq = d1 + base.I64_extend_i32_s(cl-dN)
	if cq == 0 {
		I = l
		V = o
		W = t
		X = r
		goto g
	}
	if dn|base.B2i32(cq == Y) == 0 {
		I = l
		V = o
		W = t
		X = r
		goto g
	}
	if o == 0 {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = as
bn:
	if s == 99 {
		i = t
		j = r
		k = Q
		goto a
	}
	if r == 0 {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(r+U<<2))) = 0
bo:
	if t != 0 {
		goto bp
	}
	i = 0
	j = r
	k = Q
	goto a
aT:
	if o == 0 {
		goto bq
	}
	m.StepsLeft = b - 1
	cd = Fn7236(m, R)
	a = m.M
	b = m.StepsLeft
	if cd == 0 {
		goto r
	}
	ce = 0
	H = cd
	aY = R
br:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ap = ce
bs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dy = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if aZ == dy {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aZ + 1
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(aZ))))
	a0 = dz
bu:
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(c+32+a0+1))))
	if dC != 0 {
		goto bv
	}
	U = ap
	as = H
	t = H
	r = 0
	goto l
aY:
	ca = 0
	cb = c + 304
	if cb != 0 {
		goto bw
	}
	cc = 1
bx:
	if cc != 0 {
		U = F
		as = u
		t = ca
		r = u
		goto l
	}
	cm = ca
	goto s
aW:
	m.StepsLeft = b - 1
	dq = Fn7047(m, l0)
	a = m.M
	b = m.StepsLeft
	dr = m.ExcPending
	if dr != 0 {
		goto b
	}
	aT = dq
	goto aX
aZ:
	S = bU
	goto a0
E:
	*(*int32)(unsafe.Add(a, uint32(S))) = b6
	x = -2
	goto h
F:
	x = b5
	goto h
j:
	dv = 0
	*(*int32)(unsafe.Add(a, _consts[7])) = 25
	*(*int32)(unsafe.Add(a, uint32(S))) = dv
	b5 = -1
	goto F
a1:
	if am == 0 {
		goto by
	}
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(aU))))
	b0 = int32(uint32(bZ) >> 3)
	if 7 < uint32(b0+-16|(am>>26+b0)) {
		goto j
	}
	an = 0
	b1 = am
	b2 = bZ
	aX = c + 28
bz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ao = b2&255 + -128 | b1<<6
	if ao < 0 {
		goto bA
	}
	b3 = 0
	*(*int32)(unsafe.Add(a, uint32(S))) = b3
	if G == b3 {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ao
bB:
	x = 1 - an
	goto h
by:
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(aU))))
	aW = base.I32_extend8_s(aV)
	if aW < 0 {
		goto bC
	}
	if G == 0 {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aV
bD:
	x = base.B2i32(aW != 0)
	goto h
bC:
	bV = *(*int32)(unsafe.Add(a, _consts[175]))
	if bV != 0 {
		bX = bV
		goto bE
	}
	bW = 28034768
	*(*int32)(unsafe.Add(a, _consts[175])) = bW
	bX = bW
bE:
	dt = *(*int32)(unsafe.Add(a, uint32(bX)))
	if dt != 0 {
		goto bF
	}
	if G == 0 {
		b5 = 1
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aW & 57343
	x = 1
	goto h
bF:
	bY = aV + -194
	if 50 < uint32(bY) {
		goto j
	}
	du = *(*int32)(unsafe.Add(a, uint32(bY<<2)+uint32(_consts[176])))
	b6 = du
	goto E
bA:
	if an == 0 {
		b6 = ao
		goto E
	}
	b4 = int32(*(*int8)(unsafe.Add(a, uint32(aX))))
	if b4 < -64 {
		an = an + -1
		b1 = ao
		b2 = b4
		aX = aX + 1
		goto bz
	}
	goto j
bw:
	dx = *(*int32)(unsafe.Add(a, uint32(cb)))
	cc = base.B2i32(dx == 0)
	goto bx
bq:
	if e == 0 {
		goto G
	}
	aq = 0
bG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dD = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if a2 == dD {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = a2 + 1
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(a2))))
	a3 = dE
bI:
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(c+32+a3+1))))
	if dH != 0 {
		goto bJ
	}
	U = aq
	as = e
	t = e
	r = 0
	goto l
bK:
	y = 1
	z = H
	A = 0
	goto d
bL:
	cf = 1
	cg = aY<<(uint(cf)%32) | cf
	m.StepsLeft = b - 1
	ch = Fn7241(m, H, cg)
	a = m.M
	b = m.StepsLeft
	if ch != 0 {
		ce = a1
		H = ch
		aY = cg
		goto br
	}
	goto bK
bt:
	m.StepsLeft = b - 1
	dA = Fn7047(m, l0)
	a = m.M
	b = m.StepsLeft
	dB = m.ExcPending
	if dB != 0 {
		goto b
	}
	a0 = dA
	goto bu
bv:
	*(*uint8)(unsafe.Add(a, uint32(H+ap))) = uint8(a0)
	a1 = ap + 1
	if aY != a1 {
		ap = a1
		goto bs
	}
	goto bL
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dI = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if a4 == dI {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = a4 + 1
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(a4))))
	ci = dJ
bN:
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(c+32+ci+1))))
	if dM != 0 {
		goto G
	}
	ar = 0
	U = ar
	as = ar
	t = ar
	r = ar
	goto l
bH:
	m.StepsLeft = b - 1
	dF = Fn7047(m, l0)
	a = m.M
	b = m.StepsLeft
	dG = m.ExcPending
	if dG != 0 {
		goto b
	}
	a3 = dF
	goto bI
bJ:
	*(*uint8)(unsafe.Add(a, uint32(e+aq))) = uint8(a3)
	aq = aq + 1
	goto bG
bM:
	m.StepsLeft = b - 1
	dK = Fn7047(m, l0)
	a = m.M
	b = m.StepsLeft
	dL = m.ExcPending
	if dL != 0 {
		goto b
	}
	ci = dK
	goto bN
bp:
	dO = 0
	*(*uint8)(unsafe.Add(a, uint32(t+U))) = uint8(dO)
	i = t
	j = r
	k = Q
	goto a
R:
	co = l
	goto S
}
