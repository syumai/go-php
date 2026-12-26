package p10

import (
	base "github.com/syumai/go-php/internal/internal/wasm2go/base"
	_ "github.com/syumai/go-php/internal/internal/wasm2go/p4"
	"math"
	"unsafe"
)

func Fn544(m *base.Module, l0 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var h, b, d, e, i, j, f, k, l, n, o, p, q, r, s, t int32
	var u, g, v, w, x, y, z, A, B, C, D, E, F, G, H, I int32
	var J, K, L, N, O, P, Q, R, S, T, U, V, W, X, Y, Z int32
	var aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap int32
	var aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF int32
	var aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV int32
	var aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb int32
	var bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br int32
	var bs, bt, bu, bv, bw, bx, by, bz int32
	_, _, _ = k, n, by
	h = m.G0
	b = h - 1584
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	e = l0 & 32
	if d|base.B2i32(e == 0) != 0 {
		goto d
	}
	m.StepsLeft = c - 1
	Fn571(m)
	a = m.M
	c = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	f = j
e:
	if f == 0 {
		goto f
	}
	m.StepsLeft = c - 1
	n = Fn2229(m, 8572650, 12)
	a = m.M
	c = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
g:
	if l0&1 != 0 {
		goto h
	}
i:
	if l0&2 != 0 {
		goto j
	}
k:
	if l0&4 != 0 {
		goto l
	}
m:
	if l0&8 != 0 {
		goto n
	}
o:
	if l0&16 != 0 {
		goto p
	}
q:
	if l0&64 != 0 {
		goto r
	}
s:
	if l0&128 != 0 {
		goto t
	}
b:
	if e == 0 {
		goto c
	}
	bx = *(*int32)(unsafe.Add(a, _consts[0]))
	if bx != 0 {
		goto c
	}
	m.StepsLeft = c - 1
	by = Fn2229(m, 8573449, 21)
	a = m.M
	c = m.StepsLeft
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
c:
	m.G0 = b + 1584
	m.StepsLeft = c
	return
d:
	f = d
	goto e
a:
	m.StepsLeft = c
	return
f:
	m.StepsLeft = c - 1
	k = Fn2229(m, 8579853, 21)
	a = m.M
	c = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto g
h:
	m.StepsLeft = c - 1
	Fn566(m)
	a = m.M
	c = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1568)) = 8446818
	m.StepsLeft = c - 1
	Fn567(m, 1, b+1568)
	a = m.M
	c = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1552)) = 8468313
	m.StepsLeft = c - 1
	Fn569(m, 1, b+1552)
	a = m.M
	c = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn568(m)
	a = m.M
	c = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto i
j:
	m.StepsLeft = c - 1
	Fn566(m)
	a = m.M
	c = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	if u != 0 {
		goto u
	}
	g = 8402118
v:
	*(*int32)(unsafe.Add(a, uint32(b)+1536)) = g
	m.StepsLeft = c - 1
	Fn567(m, 1, b+1536)
	a = m.M
	c = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1520)) = 8442988
	m.StepsLeft = c - 1
	Fn569(m, 1, b+1520)
	a = m.M
	c = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn568(m)
	a = m.M
	c = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn566(m)
	a = m.M
	c = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn579(m, 8416640)
	a = m.M
	c = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1508)) = 8416644
	*(*int32)(unsafe.Add(a, uint32(b)+1504)) = 8451151
	m.StepsLeft = c - 1
	Fn567(m, 2, b+1504)
	a = m.M
	c = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1492)) = 8396361
	*(*int32)(unsafe.Add(a, uint32(b)+1488)) = 8485349
	m.StepsLeft = c - 1
	Fn569(m, 2, b+1488)
	a = m.M
	c = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1476)) = 8468269
	*(*int32)(unsafe.Add(a, uint32(b)+1472)) = 8529100
	m.StepsLeft = c - 1
	Fn569(m, 2, b+1472)
	a = m.M
	c = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1460)) = 8402248
	*(*int32)(unsafe.Add(a, uint32(b)+1456)) = 8453063
	m.StepsLeft = c - 1
	Fn569(m, 2, b+1456)
	a = m.M
	c = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1444)) = 8459753
	*(*int32)(unsafe.Add(a, uint32(b)+1440)) = 8401188
	m.StepsLeft = c - 1
	Fn569(m, 2, b+1440)
	a = m.M
	c = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1428)) = 8468603
	*(*int32)(unsafe.Add(a, uint32(b)+1424)) = 8440589
	m.StepsLeft = c - 1
	Fn569(m, 2, b+1424)
	a = m.M
	c = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1412)) = 8450892
	*(*int32)(unsafe.Add(a, uint32(b)+1408)) = 8440563
	m.StepsLeft = c - 1
	Fn569(m, 2, b+1408)
	a = m.M
	c = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1396)) = 8392198
	*(*int32)(unsafe.Add(a, uint32(b)+1392)) = 8440540
	m.StepsLeft = c - 1
	Fn569(m, 2, b+1392)
	a = m.M
	c = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1380)) = 8442236
	*(*int32)(unsafe.Add(a, uint32(b)+1376)) = 8442581
	m.StepsLeft = c - 1
	Fn569(m, 2, b+1376)
	a = m.M
	c = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1364)) = 8468543
	*(*int32)(unsafe.Add(a, uint32(b)+1360)) = 8401013
	m.StepsLeft = c - 1
	Fn569(m, 2, b+1360)
	a = m.M
	c = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn568(m)
	a = m.M
	c = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto k
u:
	g = 8402148
	goto v
l:
	m.StepsLeft = c - 1
	Fn566(m)
	a = m.M
	c = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn579(m, 8423644)
	a = m.M
	c = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1348)) = 8416644
	*(*int32)(unsafe.Add(a, uint32(b)+1344)) = 8451151
	m.StepsLeft = c - 1
	Fn567(m, 2, b+1344)
	a = m.M
	c = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1332)) = 8560902
	*(*int32)(unsafe.Add(a, uint32(b)+1328)) = 8442596
	m.StepsLeft = c - 1
	Fn569(m, 2, b+1328)
	a = m.M
	c = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1316)) = 8396521
	*(*int32)(unsafe.Add(a, uint32(b)+1312)) = 8529171
	m.StepsLeft = c - 1
	Fn569(m, 2, b+1312)
	a = m.M
	c = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1300)) = 8467729
	*(*int32)(unsafe.Add(a, uint32(b)+1296)) = 8529129
	m.StepsLeft = c - 1
	Fn569(m, 2, b+1296)
	a = m.M
	c = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1284)) = 8514621
	*(*int32)(unsafe.Add(a, uint32(b)+1280)) = 8509154
	m.StepsLeft = c - 1
	Fn569(m, 2, b+1280)
	a = m.M
	c = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1268)) = 8406903
	*(*int32)(unsafe.Add(a, uint32(b)+1264)) = 8443316
	m.StepsLeft = c - 1
	Fn569(m, 2, b+1264)
	a = m.M
	c = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1252)) = 8474385
	*(*int32)(unsafe.Add(a, uint32(b)+1248)) = 8508180
	m.StepsLeft = c - 1
	Fn569(m, 2, b+1248)
	a = m.M
	c = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1236)) = 8498383
	*(*int32)(unsafe.Add(a, uint32(b)+1232)) = 8474550
	m.StepsLeft = c - 1
	Fn569(m, 2, b+1232)
	a = m.M
	c = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn568(m)
	a = m.M
	c = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto m
n:
	m.StepsLeft = c - 1
	Fn566(m)
	a = m.M
	c = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn579(m, 8416625)
	a = m.M
	c = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1220)) = 8416644
	*(*int32)(unsafe.Add(a, uint32(b)+1216)) = 8487849
	m.StepsLeft = c - 1
	Fn567(m, 2, b+1216)
	a = m.M
	c = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1204)) = 8419966
	*(*int32)(unsafe.Add(a, uint32(b)+1200)) = 8469656
	m.StepsLeft = c - 1
	Fn569(m, 2, b+1200)
	a = m.M
	c = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1188)) = 8424772
	*(*int32)(unsafe.Add(a, uint32(b)+1184)) = 8553559
	m.StepsLeft = c - 1
	Fn569(m, 2, b+1184)
	a = m.M
	c = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1172)) = 8470726
	*(*int32)(unsafe.Add(a, uint32(b)+1168)) = 8445728
	m.StepsLeft = c - 1
	Fn569(m, 2, b+1168)
	a = m.M
	c = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1156)) = 8470777
	*(*int32)(unsafe.Add(a, uint32(b)+1152)) = 8408152
	m.StepsLeft = c - 1
	Fn569(m, 2, b+1152)
	a = m.M
	c = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1140)) = 8491413
	*(*int32)(unsafe.Add(a, uint32(b)+1136)) = 8483045
	m.StepsLeft = c - 1
	Fn569(m, 2, b+1136)
	a = m.M
	c = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1124)) = 8424772
	*(*int32)(unsafe.Add(a, uint32(b)+1120)) = 8527716
	m.StepsLeft = c - 1
	Fn569(m, 2, b+1120)
	a = m.M
	c = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1108)) = 8419979
	*(*int32)(unsafe.Add(a, uint32(b)+1104)) = 8401245
	m.StepsLeft = c - 1
	Fn569(m, 2, b+1104)
	a = m.M
	c = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1092)) = 8388938
	*(*int32)(unsafe.Add(a, uint32(b)+1088)) = 8560871
	m.StepsLeft = c - 1
	Fn569(m, 2, b+1088)
	a = m.M
	c = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1076)) = 8442956
	*(*int32)(unsafe.Add(a, uint32(b)+1072)) = 8534165
	m.StepsLeft = c - 1
	Fn569(m, 2, b+1072)
	a = m.M
	c = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1060)) = 8490508
	*(*int32)(unsafe.Add(a, uint32(b)+1056)) = 8527510
	m.StepsLeft = c - 1
	Fn569(m, 2, b+1056)
	a = m.M
	c = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1044)) = 8392162
	*(*int32)(unsafe.Add(a, uint32(b)+1040)) = 8405349
	m.StepsLeft = c - 1
	Fn569(m, 2, b+1040)
	a = m.M
	c = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1028)) = 8443047
	*(*int32)(unsafe.Add(a, uint32(b)+1024)) = 8530387
	m.StepsLeft = c - 1
	Fn569(m, 2, b+1024)
	a = m.M
	c = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1012)) = 8396565
	*(*int32)(unsafe.Add(a, uint32(b)+1008)) = 8529185
	m.StepsLeft = c - 1
	Fn569(m, 2, b+1008)
	a = m.M
	c = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+996)) = 8468460
	*(*int32)(unsafe.Add(a, uint32(b)+992)) = 8449073
	m.StepsLeft = c - 1
	Fn569(m, 2, b+992)
	a = m.M
	c = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+980)) = 8464942
	*(*int32)(unsafe.Add(a, uint32(b)+976)) = 8526632
	m.StepsLeft = c - 1
	Fn569(m, 2, b+976)
	a = m.M
	c = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+964)) = 8468574
	*(*int32)(unsafe.Add(a, uint32(b)+960)) = 8525646
	m.StepsLeft = c - 1
	Fn569(m, 2, b+960)
	a = m.M
	c = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+948)) = 8464227
	*(*int32)(unsafe.Add(a, uint32(b)+944)) = 8473961
	m.StepsLeft = c - 1
	Fn569(m, 2, b+944)
	a = m.M
	c = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+932)) = 8467387
	*(*int32)(unsafe.Add(a, uint32(b)+928)) = 8398212
	m.StepsLeft = c - 1
	Fn569(m, 2, b+928)
	a = m.M
	c = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+916)) = 8396777
	*(*int32)(unsafe.Add(a, uint32(b)+912)) = 8401098
	m.StepsLeft = c - 1
	Fn569(m, 2, b+912)
	a = m.M
	c = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+900)) = 8468142
	*(*int32)(unsafe.Add(a, uint32(b)+896)) = 8396600
	m.StepsLeft = c - 1
	Fn569(m, 2, b+896)
	a = m.M
	c = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+884)) = 8392130
	*(*int32)(unsafe.Add(a, uint32(b)+880)) = 8441151
	m.StepsLeft = c - 1
	Fn569(m, 2, b+880)
	a = m.M
	c = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+868)) = 8445414
	*(*int32)(unsafe.Add(a, uint32(b)+864)) = 8453152
	m.StepsLeft = c - 1
	Fn569(m, 2, b+864)
	a = m.M
	c = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+852)) = 8445813
	*(*int32)(unsafe.Add(a, uint32(b)+848)) = 8526922
	m.StepsLeft = c - 1
	Fn569(m, 2, b+848)
	a = m.M
	c = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+836)) = 8426380
	*(*int32)(unsafe.Add(a, uint32(b)+832)) = 8526392
	m.StepsLeft = c - 1
	Fn569(m, 2, b+832)
	a = m.M
	c = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+820)) = 8449337
	*(*int32)(unsafe.Add(a, uint32(b)+816)) = 8527883
	m.StepsLeft = c - 1
	Fn569(m, 2, b+816)
	a = m.M
	c = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+804)) = 8515924
	*(*int32)(unsafe.Add(a, uint32(b)+800)) = 8419170
	m.StepsLeft = c - 1
	Fn569(m, 2, b+800)
	a = m.M
	c = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+788)) = 8441229
	*(*int32)(unsafe.Add(a, uint32(b)+784)) = 8526656
	m.StepsLeft = c - 1
	Fn569(m, 2, b+784)
	a = m.M
	c = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+772)) = 8465105
	*(*int32)(unsafe.Add(a, uint32(b)+768)) = 8468865
	m.StepsLeft = c - 1
	Fn569(m, 2, b+768)
	a = m.M
	c = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+756)) = 8440781
	*(*int32)(unsafe.Add(a, uint32(b)+752)) = 8498571
	m.StepsLeft = c - 1
	Fn569(m, 2, b+752)
	a = m.M
	c = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+740)) = 8470777
	*(*int32)(unsafe.Add(a, uint32(b)+736)) = 8526703
	m.StepsLeft = c - 1
	Fn569(m, 2, b+736)
	a = m.M
	c = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+724)) = 8391993
	*(*int32)(unsafe.Add(a, uint32(b)+720)) = 8533935
	m.StepsLeft = c - 1
	Fn569(m, 2, b+720)
	a = m.M
	c = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+708)) = 8467654
	*(*int32)(unsafe.Add(a, uint32(b)+704)) = 8490608
	m.StepsLeft = c - 1
	Fn569(m, 2, b+704)
	a = m.M
	c = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = 8445659
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = 8527701
	m.StepsLeft = c - 1
	Fn569(m, 2, b+688)
	a = m.M
	c = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = 8514280
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = 8463077
	m.StepsLeft = c - 1
	Fn569(m, 2, b+672)
	a = m.M
	c = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = 8468444
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = 8418477
	m.StepsLeft = c - 1
	Fn569(m, 2, b+656)
	a = m.M
	c = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+644)) = 8442925
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = 8477681
	m.StepsLeft = c - 1
	Fn569(m, 2, b+640)
	a = m.M
	c = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+628)) = 8392198
	*(*int32)(unsafe.Add(a, uint32(b)+624)) = 8415036
	m.StepsLeft = c - 1
	Fn569(m, 2, b+624)
	a = m.M
	c = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+612)) = 8445737
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = 8470027
	m.StepsLeft = c - 1
	Fn569(m, 2, b+608)
	a = m.M
	c = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+596)) = 8447051
	*(*int32)(unsafe.Add(a, uint32(b)+592)) = 8394705
	m.StepsLeft = c - 1
	Fn569(m, 2, b+592)
	a = m.M
	c = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+580)) = 8392282
	*(*int32)(unsafe.Add(a, uint32(b)+576)) = 8526677
	m.StepsLeft = c - 1
	Fn569(m, 2, b+576)
	a = m.M
	c = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = 8485129
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = 8527850
	m.StepsLeft = c - 1
	Fn569(m, 2, b+560)
	a = m.M
	c = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = 8416272
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = 8461446
	m.StepsLeft = c - 1
	Fn569(m, 2, b+544)
	a = m.M
	c = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = 8456844
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = 8485252
	m.StepsLeft = c - 1
	Fn569(m, 2, b+528)
	a = m.M
	c = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = 8441300
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = 8452967
	m.StepsLeft = c - 1
	Fn569(m, 2, b+512)
	a = m.M
	c = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = 8468236
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = 8419774
	m.StepsLeft = c - 1
	Fn569(m, 2, b+496)
	a = m.M
	c = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = 8392063
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = 8419400
	m.StepsLeft = c - 1
	Fn569(m, 2, b+480)
	a = m.M
	c = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = 8425274
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = 8527873
	m.StepsLeft = c - 1
	Fn569(m, 2, b+464)
	a = m.M
	c = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = 8456186
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = 8525650
	m.StepsLeft = c - 1
	Fn569(m, 2, b+448)
	a = m.M
	c = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = 8396475
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = 8526387
	m.StepsLeft = c - 1
	Fn569(m, 2, b+432)
	a = m.M
	c = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = 8485517
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = 8414801
	m.StepsLeft = c - 1
	Fn569(m, 2, b+416)
	a = m.M
	c = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = 8420626
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = 8461181
	m.StepsLeft = c - 1
	Fn569(m, 2, b+400)
	a = m.M
	c = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = 8415132
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = 8527861
	m.StepsLeft = c - 1
	Fn569(m, 2, b+384)
	a = m.M
	c = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = 8470777
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = 8526606
	m.StepsLeft = c - 1
	Fn569(m, 2, b+368)
	a = m.M
	c = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = 8445077
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = 8553143
	m.StepsLeft = c - 1
	Fn569(m, 2, b+352)
	a = m.M
	c = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = 8470777
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = 8533619
	m.StepsLeft = c - 1
	Fn569(m, 2, b+336)
	a = m.M
	c = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = 8394467
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = 8423054
	m.StepsLeft = c - 1
	Fn569(m, 2, b+320)
	a = m.M
	c = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = 8411679
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = 8391044
	m.StepsLeft = c - 1
	Fn569(m, 2, b+304)
	a = m.M
	c = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = 8392096
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = 8392988
	m.StepsLeft = c - 1
	Fn569(m, 2, b+288)
	a = m.M
	c = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = 8441350
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = 8440437
	m.StepsLeft = c - 1
	Fn569(m, 2, b+272)
	a = m.M
	c = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = 8426099
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = 8467930
	m.StepsLeft = c - 1
	Fn569(m, 2, b+256)
	a = m.M
	c = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = 8424741
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = 8527886
	m.StepsLeft = c - 1
	Fn569(m, 2, b+240)
	a = m.M
	c = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = 8425307
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = 8444160
	m.StepsLeft = c - 1
	Fn569(m, 2, b+224)
	a = m.M
	c = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = 8476758
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = 8441187
	m.StepsLeft = c - 1
	Fn569(m, 2, b+208)
	a = m.M
	c = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = 8425242
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 8527697
	m.StepsLeft = c - 1
	Fn569(m, 2, b+192)
	a = m.M
	c = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 8407562
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 8447473
	m.StepsLeft = c - 1
	Fn569(m, 2, b+176)
	a = m.M
	c = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 8442300
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 8515722
	m.StepsLeft = c - 1
	Fn569(m, 2, b+160)
	a = m.M
	c = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn568(m)
	a = m.M
	c = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	goto o
p:
	m.StepsLeft = c - 1
	Fn566(m)
	a = m.M
	c = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn579(m, 8453784)
	a = m.M
	c = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 8392380
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 8416644
	m.StepsLeft = c - 1
	Fn569(m, 2, b+144)
	a = m.M
	c = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 8450241
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 8436336
	m.StepsLeft = c - 1
	Fn569(m, 2, b+128)
	a = m.M
	c = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 8518088
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 8417325
	m.StepsLeft = c - 1
	Fn569(m, 2, b+112)
	a = m.M
	c = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 8556825
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 8416253
	m.StepsLeft = c - 1
	Fn569(m, 2, b+96)
	a = m.M
	c = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn568(m)
	a = m.M
	c = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	goto q
r:
	m.StepsLeft = c - 1
	Fn566(m)
	a = m.M
	c = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 8462800
	m.StepsLeft = c - 1
	Fn567(m, 1, b+80)
	a = m.M
	c = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 8425677
	m.StepsLeft = c - 1
	Fn569(m, 1, b - -64)
	a = m.M
	c = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn568(m)
	a = m.M
	c = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	goto s
t:
	m.StepsLeft = c - 1
	Fn566(m)
	a = m.M
	c = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn579(m, 8462119)
	a = m.M
	c = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 8450517
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 8462782
	m.StepsLeft = c - 1
	Fn569(m, 2, b+48)
	a = m.M
	c = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 8449645
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 8417307
	m.StepsLeft = c - 1
	Fn569(m, 2, b+32)
	a = m.M
	c = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 8449659
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 8482400
	m.StepsLeft = c - 1
	Fn569(m, 2, b+16)
	a = m.M
	c = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 8442667
	*(*int32)(unsafe.Add(a, uint32(b))) = 8482377
	m.StepsLeft = c - 1
	Fn569(m, 2, b)
	a = m.M
	c = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn568(m)
	a = m.M
	c = m.StepsLeft
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn548(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var x, N, i, O, n, P, o, Q, c, R, j, S, k, T, y, l int32
	var U, p, e, z, A, B, C, q, D, E, F, r, G, H, V, g int32
	var d, f, W, I, s, t, u, v, X, Y, J, K, w, L, Z, aa int32
	var h int32
	x = 0
	N = m.G0
	i = N - 16
	m.G0 = i
	if l0 != 0 {
		goto f
	}
g:
	n = *(*int32)(unsafe.Add(b, _consts[1]))
	if n != 0 {
		goto h
	}
i:
	o = *(*int32)(unsafe.Add(b, _consts[2]))
	if o == 0 {
		h = x
		goto a
	}
	Q = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	if Q == 0 {
		h = x
		goto a
	}
	c = o
d:
	if c&3 == 0 {
		e = c
		goto b
	}
	R = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if R == 0 {
		goto j
	}
	j = c + 1
	if j&3 == 0 {
		e = j
		goto b
	}
	S = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if S == 0 {
		g = j
		goto c
	}
	k = c + 2
	if k&3 == 0 {
		e = k
		goto b
	}
	T = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	if T == 0 {
		g = k
		goto c
	}
	y = 3
	l = c + y
	if l&y == 0 {
		e = l
		goto b
	}
	U = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	if U == 0 {
		g = l
		goto c
	}
	p = c + 4
	if p&3 != 0 {
		g = p
		goto c
	}
	e = p
b:
	z = e - 5
	A = e - 4
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	B = 4
	C = z + B
	q = A + B
	D = *(*int32)(unsafe.Add(b, uint32(q)))
	E = -2139062144
	if (16843008-D|D)&E == E {
		z = C
		A = q
		goto k
	}
	F = C
	r = q
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	G = 1
	H = F + G
	V = int32(*(*uint8)(unsafe.Add(b, uint32(r))))
	if V != 0 {
		F = H
		r = r + G
		goto l
	}
	g = H
c:
	d = g - c
m:
	f = -396
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if f != 0 {
		goto o
	}
	L = 0
	if l1 != 0 {
		h = L
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(i))) = c
	m.StepsLeft = a - 1
	Fn5906(m, 0, 2, 8551399, i)
	b = m.M
	a = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto p
	}
	h = L
a:
	m.G0 = i + 16
	m.StepsLeft = a
	return h
f:
	O = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if O != 0 {
		c = l0
		goto d
	}
	goto g
h:
	P = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	if P != 0 {
		c = n
		goto d
	}
	goto i
j:
	d = 0
	goto m
q:
	aa = *(*int32)(unsafe.Add(b, uint32(f)+uint32(_consts[3])))
	h = aa
	goto a
o:
	W = *(*int32)(unsafe.Add(b, uint32(f)+uint32(_consts[4])))
	if W == d {
		goto r
	}
s:
	f = f + 12
	goto n
r:
	I = *(*int32)(unsafe.Add(b, uint32(f)+uint32(_consts[5])))
	if c == I {
		goto t
	}
	s = c
	t = I
	u = d
u:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if u == 0 {
		goto v
	}
	v = 1
	X = int32(*(*uint8)(unsafe.Add(b, uint32(t))))
	Y = int32(*(*uint8)(unsafe.Add(b, uint32(s))))
	J = int32(*(*uint8)(unsafe.Add(b, uint32(Y)+uint32(_consts[6]))))
	K = int32(*(*uint8)(unsafe.Add(b, uint32(X)+uint32(_consts[6]))))
	if J == K {
		s = s + v
		t = t + v
		u = u - v
		goto u
	}
	w = J - K
e:
	if w == 0 {
		goto q
	}
	goto s
t:
	w = 0
	goto e
v:
	w = base.B2i32(uint32(d) < uint32(d)) - base.B2i32(uint32(d) < uint32(d))
	goto e
p:
	m.StepsLeft = a
	return 0
}
func Fn555(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, dH, e, J, C, dI, bQ, dJ, bR, a1, dK, a2, aA, a3, a4, S int32
	var dL, a5, aB, bS, bT, ac, bU, a6, aC, dM, ad, bV, bW, bX, aD, s int32
	var K, i, x, a7, c, j, t, T, aE, ae, bY, a8, bZ, aF, b0, b1 int32
	var a9, dN, aG, b2, b3, af, b4, b5, b6, dO, ag, b7, b8, b9, ba, ca int32
	var bb, bc, cb, bd, cc, be, ah, cd, ai, ce, bf, aH, cf, cg, bg, ch int32
	var aj, ci, cj, bh, aI, ck, cl, L, U, bi, bj, cm, aJ, cn, dP, bk int32
	var co, cp, cq, dQ, k, l, u, bl, cr, cs, ct, q, dR, dS, ak, dT int32
	var cu, dU, al, dV, aK, cv, cw, cx, cy, dW, dX, g, r, dY, dZ, d0 int32
	var am, an, ao, d1, cz, N, d2, d3, ap, d4, d5, d6, y, bm, d, n int32
	var v, V, aL, aq, cA, bn, cB, aM, cC, cD, bo, d7, aN, cE, cF, ar int32
	var cG, cH, cI, d8, as, cJ, cK, cL, bp, cM, bq, br, cN, bs, cO, bt int32
	var at, cP, au, cQ, bu, aO, cR, cS, bv, cT, av, cU, cV, bw, aP, cW int32
	var cX, O, W, bx, by, cY, aQ, cZ, d9, bz, c0, c1, c2, ea, o, p int32
	var w, bA, c3, c4, c5, bB, eb, bC, ec, aR, bD, ed, ee, ef, c6, eg int32
	var eh, z, bE, ei, ej, f, c7, aS, c8, c9, da, X, bF, ek, A, aT int32
	var db, el, dc, B, bG, aw, D, dd, em, en, eo, ep, eq, er, es, et int32
	var F, de, Y, eu, df, bH, ev, dg, bI, ew, dh, bJ, ex, di, bK, ey int32
	var dj, bL, ez, dk, dl, eA, dm, eB, eC, eD, eE, Z, dn, eF, eG, eH int32
	var eI, do, eJ, eK, eL, G, aU, eM, eN, ax, eO, dp, eP, ay, eQ, aV int32
	var dq, dr, ds, dt, eR, eS, aW, bM, bN, eT, du, eU, dv, eV, eW, dw int32
	var eX, dx, dy, eY, eZ, dz, e0, e1, az, aX, aY, bO, e2, dA, bP, dB int32
	var e3, H, e4, e5, h, aZ, dC, dD, dE, aa, a0, dF, dG, ab, I, e6 int32
	var P, Q, R, e7, e8 int32
	E = 0
	dH = m.G0
	e = dH - 32
	m.G0 = e
	J = l3 & 48
	m.StepsLeft = b - 1
	C = Fn548(m, l4, l6)
	a = m.M
	b = m.StepsLeft
	dI = m.ExcPending
	if dI != 0 {
		goto g
	}
	if l2 == 0 {
		goto u
	}
	if l6|base.B2i32(uint32(C) < 9) == 0 {
		goto ad
	}
	if J == 16 {
		goto u
	}
	if uint32(C) < 9 {
		goto ae
	}
u:
	if J != 0 {
		goto af
	}
	bR = 9160832
ag:
	a2 = base.B2i32(uint32(C) < 2)
	aA = 1
	a3 = bR
	a4 = E
	S = 0
A:
	if l5 == 0 {
		goto ah
	}
	a5 = E
ai:
	if 64 <= uint32(l1) {
		goto aj
	}
	aB = 128
ak:
	if C != 0 {
		goto al
	}
	bS = 3
am:
	bT = l3 & 136
	if bT != 0 {
		goto an
	}
	ac = 0
ao:
	if C != 0 {
		goto ap
	}
	bU = 8388622
aq:
	if bT != 0 {
		goto ar
	}
	a6 = 0
as:
	m.StepsLeft = b - 1
	aC = Fn4609(m, aB&-8+24)
	a = m.M
	b = m.StepsLeft
	dM = m.ExcPending
	if dM != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(aC)+12)) = aB
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(aC)+8)) = ad
	*(*int64)(unsafe.Add(a, uint32(aC))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = ad
	bV = 1
	bW = 4
	bX = l3 & 128
	aD = ad
	s = aC
	K = aB
	i = E
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(aD) < uint32(l1) {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = i
	eX = 0
	*(*uint8)(unsafe.Add(a, uint32(s+i)+16)) = uint8(eX)
	dx = s
av:
	m.G0 = e + 32
	m.StepsLeft = b
	return dx
g:
	m.StepsLeft = b
	return 0
ae:
	if J == 48 {
		goto aw
	}
	a1 = 9098752
ax:
	if uint32(C) < 2 {
		goto ay
	}
	dK = *(*int32)(unsafe.Add(a, uint32(C<<2)+uint32(_consts[7])))
	a2 = E
	aA = E
	a3 = E
	a4 = a1
	S = dK
	goto A
ad:
	bQ = 0
	m.StepsLeft = b - 1
	Fn5906(m, bQ, 8, 8418305, bQ)
	a = m.M
	b = m.StepsLeft
	dJ = m.ExcPending
	if dJ != 0 {
		goto g
	}
	goto u
af:
	bR = 9095584
	goto ag
aw:
	a1 = 9098624
	goto ax
ay:
	a2 = 1
	aA = E
	a3 = E
	a4 = a1
	S = 0
	goto A
ah:
	dL = *(*int32)(unsafe.Add(a, uint32(int32(uint32(l3&48)>>2))+uint32(_consts[8])))
	a5 = dL
	goto ai
az:
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(e))) = 8424523
	m.StepsLeft = b - 1
	Fn4547(m, 1, 8558695, e)
	a = m.M
	b = m.StepsLeft
	e8 = m.ExcPending
	if e8 != 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	if l1 < 0 {
		goto az
	}
	aB = l1 << 1
	goto ak
al:
	bS = 8
	goto am
an:
	ac = bS
	goto ao
ap:
	bU = 8550219
	goto aq
ar:
	a6 = bU
	goto as
m:
	e7 = *(*int32)(unsafe.Add(a, uint32(e)+24))
	aD = e7
	s = P
	K = Q
	i = R
	goto at
n:
	if 2 <= uint32(I) {
		goto aA
	}
	e6 = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	*(*uint8)(unsafe.Add(a, uint32(g+i)+16)) = uint8(e6)
	P = g
	Q = r
	R = i + 1
	goto m
v:
	if bX == 0 {
		ab = ao
		I = an
		goto n
	}
	if a2 != 0 {
		h = H
		goto w
	}
	if S != 0 {
		goto aB
	}
	if 125 < uint32(H) {
		ab = ao
		I = an
		goto n
	}
	h = H
w:
	aZ = 1
	switch base.I32_rotl(J, int32(28)) {
	case 0:
		goto aC
	case 1, 2:
		goto aD
	case 3:
		goto aE
	default:
		aa = aZ
	}
o:
	a0 = aa
B:
	if a0 != 0 {
		goto aF
	}
	dF = ac
aG:
	if a0 != 0 {
		goto aH
	}
	dG = a6
aI:
	ab = dG
	I = dF
	goto n
s:
	if az == 0 {
		H = aX
		goto v
	}
	bO = g + 16
	e2 = 38
	*(*uint8)(unsafe.Add(a, uint32(bO+i))) = uint8(e2)
	dA = i + 1
	bP = aY & 65535
	if bP != 0 {
		goto aJ
	}
aK:
	dB = dA + bP
	e3 = 59
	*(*uint8)(unsafe.Add(a, uint32(bO+dB))) = uint8(e3)
	P = g
	Q = r
	R = dB + 1
	goto m
h:
	dz = g + i
	e0 = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
	*(*uint8)(unsafe.Add(a, uint32(dz)+20)) = uint8(e0)
	e1 = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(dz)+16)) = e1
	P = g
	Q = r
	R = i + 5
	goto m
x:
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = am
	dy = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	eY = *(*int32)(unsafe.Add(a, uint32(dy)))
	eZ = int32(*(*uint16)(unsafe.Add(a, uint32(dy)+8)))
	az = eY
	aX = N
	aY = eZ
	goto s
au:
	x = e + 24
	a7 = e + 20
	c = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = 0
	if l1 == c {
		goto aL
	}
	j = l1 - c
	switch C {
	case 0:
		goto aM
	default:
	case 9:
		goto aN
	case 10:
		goto aO
	case 11:
		goto aP
	case 12:
		goto aQ
	case 13:
		goto aR
	}
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(l0+c))))
	k = c + 1
	l = dQ
a:
	*(*int32)(unsafe.Add(a, uint32(x))) = k
	q = l
C:
	if uint32(i) <= uint32(K-40) {
		g = s
		r = K
		goto D
	}
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(s)+4)))
	if dR&64 != 0 {
		goto E
	}
	dS = *(*int32)(unsafe.Add(a, uint32(s)))
	if dS != 1 {
		goto E
	}
	m.StepsLeft = b - 1
	ak = Fn4615(m, s, K, 1, 152)
	a = m.M
	b = m.StepsLeft
	dT = m.ExcPending
	if dT != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(ak)+8)) = 0
	cu = K + 128
	*(*int32)(unsafe.Add(a, uint32(ak)+12)) = cu
	dU = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = dU & -513
	g = ak
	r = cu
D:
	dY = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if dY == -1 {
		goto aS
	}
	am = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if q != 38 {
		goto aT
	}
	if l5 != 0 {
		goto h
	}
	z = l0 + am
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if bE == 35 {
		goto aU
	}
	A = 0
	aT = bE
aV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	db = 255
	if base.B2i32(25 < uint32((aT&-33-65)&db))&base.B2i32(10 <= uint32((aT-48)&db)) == 0 {
		goto aW
	}
	if base.B2i32(A == 0)|base.B2i32(aT&255 != 59) != 0 {
		goto h
	}
	dc = 0
	B = 5381
	bG = dc
	aw = dc
aX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = z + bG
	dd = A + aw
	if 8 <= uint32(dd) {
		goto aY
	}
	Y = z - aw
	switch dd - 1 {
	case 0:
		goto aZ
	case 1:
		dj = B
		bL = Y
		goto F
	case 2:
		goto a0
	case 3:
		dh = B
		bJ = Y
		goto G
	case 4:
		goto a1
	case 5:
		df = B
		bH = Y
		goto H
	case 6:
		goto a2
	default:
		dm = B
	}
a3:
	eB = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	eC = *(*int32)(unsafe.Add(a, uint32(a5)))
	eD = base.I32_rem_u_s(dm|-2147483648, eC)
	eE = *(*int32)(unsafe.Add(a, uint32(eB+eD<<2)))
	Z = eE
a4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dn = *(*int32)(unsafe.Add(a, uint32(Z)))
	if dn == 0 {
		goto a5
	}
	eF = int32(*(*uint16)(unsafe.Add(a, uint32(Z+4))))
	if A != eF {
		goto I
	}
	m.StepsLeft = b - 1
	eG = Fn6131(m, z, dn, A)
	a = m.M
	b = m.StepsLeft
	if eG != 0 {
		goto I
	}
	eH = *(*int32)(unsafe.Add(a, uint32(Z+8)))
	*(*int32)(unsafe.Add(a, uint32(e+28))) = eH
	eI = *(*int32)(unsafe.Add(a, uint32(Z+12)))
	*(*int32)(unsafe.Add(a, uint32(e+16))) = eI
	do = 0
a6:
	if do != -1 {
		G = A
		goto J
	}
	if base.B2i32(bE != 97)|base.B2i32(J != 32)|base.B2i32(A != 4) != 0 {
		goto h
	}
	eJ = int32(*(*uint8)(unsafe.Add(a, uint32(z)+1)))
	if eJ != 112 {
		goto h
	}
	eK = int32(*(*uint8)(unsafe.Add(a, uint32(z)+2)))
	if eK != 111 {
		goto h
	}
	eL = int32(*(*uint8)(unsafe.Add(a, uint32(z)+3)))
	if eL != 115 {
		goto h
	}
	G = A
J:
	if uint32(G+2) <= uint32(r-i) {
		aW = g
		bM = r
		goto K
	}
	aU = G + 128
	eM = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if eM&64 != 0 {
		goto L
	}
	eN = *(*int32)(unsafe.Add(a, uint32(g)))
	if eN != 1 {
		goto L
	}
	m.StepsLeft = b - 1
	ax = Fn4615(m, g, r, 1, aU&-8+24)
	a = m.M
	b = m.StepsLeft
	eO = m.ExcPending
	if eO != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(ax)+8)) = 0
	dp = aU + r
	*(*int32)(unsafe.Add(a, uint32(ax)+12)) = dp
	eP = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	*(*int32)(unsafe.Add(a, uint32(ax)+4)) = eP & -513
	aW = ax
	bM = dp
K:
	bN = aW + 16
	eT = 38
	*(*uint8)(unsafe.Add(a, uint32(bN+i))) = uint8(eT)
	du = i + 1
	if G != 0 {
		goto a7
	}
a8:
	dv = G + du
	eV = 59
	*(*uint8)(unsafe.Add(a, uint32(bN+dv))) = uint8(eV)
	eW = *(*int32)(unsafe.Add(a, uint32(e)+24))
	dw = 1
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = G + eW + dw
	P = aW
	Q = bM
	R = dv + dw
	goto m
i:
	*(*int32)(unsafe.Add(a, uint32(a7))) = -1
	q = 0
	goto C
aL:
	*(*int32)(unsafe.Add(a, uint32(x))) = l1 + 1
	goto i
M:
	cr = 2
	if bl != 255 {
		goto a9
	}
	cs = cr
ba:
	if bl == 160 {
		goto bb
	}
	ct = cs
bc:
	*(*int32)(unsafe.Add(a, uint32(x))) = ct + c
	goto i
N:
	*(*int32)(unsafe.Add(a, uint32(x))) = c + 4
	goto i
c:
	*(*int32)(unsafe.Add(a, uint32(x))) = u
	goto i
p:
	*(*int32)(unsafe.Add(a, uint32(x))) = c + 3
	goto i
j:
	*(*int32)(unsafe.Add(a, uint32(x))) = c + 2
	goto i
d:
	*(*int32)(unsafe.Add(a, uint32(x))) = c + 1
	goto i
O:
	*(*int32)(unsafe.Add(a, uint32(x))) = c + 2
	*(*int32)(unsafe.Add(a, uint32(a7))) = -1
	q = 0
	goto C
bd:
	if aH == 255 {
		goto O
	}
	u = bf
	goto c
be:
	if ai != 255 {
		k = bg
		l = ai
		goto a
	}
	u = bg
	goto c
aR:
	L = l0 + c
	U = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if uint32((U+95)&255) <= 93 {
		goto bf
	}
	switch U - 142 {
	case 0:
		goto bg
	case 1:
		goto bh
	default:
	}
	if base.B2i32(U == 160)|base.B2i32(U == 255) != 0 {
		goto d
	}
	k = c + 1
	l = U
	goto a
aQ:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0+c))))
	ci = 255
	if base.B2i32(31 <= uint32((aj+127)&ci))&base.B2i32(28 < uint32((aj+32)&ci)) == 0 {
		goto bi
	}
	ck = c + 1
	cl = base.I32_extend8_s(aj)
	if base.B2i32(0 <= cl)|base.B2i32(uint32((cl+95)&255) < 63) != 0 {
		k = ck
		l = aj
		goto a
	}
	u = ck
	goto c
aO:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l0+c))))
	if uint32((ai+95)&255) <= 93 {
		goto bj
	}
	cg = 1
	bg = c + cg
	ch = ai - 142
	if base.B2i32(18 < uint32(ch))|base.B2i32(cg<<(uint(ch)%32)&262147 == 0) != 0 {
		goto be
	}
	u = bg
	goto c
aP:
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(l0+c))))
	if uint32((bd+127)&255) <= 125 {
		goto bk
	}
	k = c + 1
	l = bd
	goto a
aN:
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(l0+c))))
	if uint32((ba+127)&255) <= 125 {
		goto bl
	}
	k = c + 1
	l = ba
	goto a
aM:
	t = l0 + c
	T = int32(*(*int8)(unsafe.Add(a, uint32(t))))
	aE = T & 255
	if 0 <= T {
		goto bm
	}
	if uint32(T) <= 4294967233 {
		goto d
	}
	if uint32(T) <= 4294967263 {
		goto bn
	}
	if uint32(T) <= 4294967279 {
		goto bo
	}
	if uint32(T) <= 4294967284 {
		goto bp
	}
	goto d
bm:
	k = c + 1
	l = aE
	goto a
bn:
	if uint32(j) <= 1 {
		goto d
	}
	ae = int32(*(*int8)(unsafe.Add(a, uint32(t+1))))
	if -64 <= ae {
		goto bq
	}
	bZ = aE << 6 & 1984
	if uint32(bZ) <= 127 {
		goto j
	}
	k = c + 2
	l = bZ | ae&63
	goto a
bq:
	if 0 <= ae {
		a8 = 1
		goto P
	}
	if uint32(ae) < 4294967234 {
		a8 = 2
		goto P
	}
	if uint32(ae) < 4294967285 {
		goto br
	}
	bY = 2
bs:
	a8 = bY
P:
	*(*int32)(unsafe.Add(a, uint32(x))) = a8 + c
	goto i
br:
	bY = 1
	goto bs
bo:
	if 3 <= uint32(j) {
		goto bt
	}
	if j != 2 {
		goto d
	}
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(t+1))))
	aG = dN
Q:
	if base.B2i32(uint32((aG+62)&255) <= 50)|base.B2i32(0 <= base.I32_extend8_s(aG)) != 0 {
		goto d
	}
	if uint32(j) < 3 {
		goto j
	}
	b2 = int32(*(*int8)(unsafe.Add(a, uint32(t+2))))
	if base.B2i32(0 <= b2)|base.B2i32(uint32((b2+62)&255) <= 50) != 0 {
		goto j
	}
	goto p
bu:
	b3 = c + 3
	if base.B2i32(uint32(a9) < 55296)|base.B2i32(57343 < uint32(b1)) != 0 {
		k = b3
		l = a9 | b0&63
		goto a
	}
	u = b3
	goto c
bt:
	aF = int32(*(*int8)(unsafe.Add(a, uint32(t+1))))
	if -65 < aF {
		aG = aF
		goto Q
	}
	b0 = int32(*(*int8)(unsafe.Add(a, uint32(t+2))))
	if -64 <= b0 {
		aG = aF
		goto Q
	}
	b1 = aE << 12 & 61440
	a9 = b1 | aF&63<<6
	if 2047 < uint32(a9) {
		goto bu
	}
	goto p
bp:
	if 4 <= uint32(j) {
		goto bv
	}
	if uint32(j) < 2 {
		goto d
	}
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(t+1))))
	ag = dO
y:
	if base.B2i32(uint32((ag+62)&255) <= 50)|base.B2i32(0 <= base.I32_extend8_s(ag)) != 0 {
		goto d
	}
	if j == 2 {
		goto j
	}
	b7 = int32(*(*int8)(unsafe.Add(a, uint32(t+2))))
	if base.B2i32(0 <= b7)|base.B2i32(uint32((b7+62)&255) <= 50) != 0 {
		goto j
	}
	if uint32(j) < 4 {
		goto p
	}
	b8 = int32(*(*int8)(unsafe.Add(a, uint32(t+3))))
	if base.B2i32(0 <= b8)|base.B2i32(uint32((b8+62)&255) <= 50) != 0 {
		goto p
	}
	goto N
bw:
	b9 = 63
	k = c + 4
	l = b5&b9 | b4&b9<<6 | b6
	goto a
bv:
	af = int32(*(*int8)(unsafe.Add(a, uint32(t+1))))
	if -65 < af {
		ag = af
		goto y
	}
	b4 = int32(*(*int8)(unsafe.Add(a, uint32(t+2))))
	if -65 < b4 {
		ag = af
		goto y
	}
	b5 = int32(*(*int8)(unsafe.Add(a, uint32(t+3))))
	if -64 <= b5 {
		ag = af
		goto y
	}
	b6 = aE<<18&1835008 | af&63<<12
	if 4293918719 < uint32(b6-1114112) {
		goto bw
	}
	goto N
bl:
	ca = 1
	bb = c + ca
	if uint32(j) <= uint32(ca) {
		u = bb
		goto c
	}
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(bb+l0))))
	cb = 255
	if base.B2i32(63 <= uint32((bc+-64)&cb))&base.B2i32(93 < uint32((bc+95)&cb)) != 0 {
		u = bb
		goto c
	}
	k = c + 2
	l = ba<<8 | bc
	goto a
bk:
	cc = 1
	be = c + cc
	if uint32(j) <= uint32(cc) {
		u = be
		goto c
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(be+l0))))
	cd = 255
	if base.B2i32(63 <= uint32((ah+-64)&cd))&base.B2i32(93 < uint32((ah+95)&cd)) == 0 {
		goto bx
	}
	if base.B2i32(ah == 128)|base.B2i32(ah == 255) == 0 {
		u = be
		goto c
	}
	goto j
bx:
	k = c + 2
	l = bd<<8 | ah
	goto a
bj:
	ce = 1
	bf = c + ce
	if uint32(j) <= uint32(ce) {
		u = bf
		goto c
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(bf+l0))))
	if uint32((aH+95)&255) <= 93 {
		goto by
	}
	cf = aH - 142
	if base.B2i32(18 < uint32(cf))|base.B2i32(int32(1)<<(uint(cf)%32)&262147 == 0) != 0 {
		goto bd
	}
	goto O
by:
	k = c + 2
	l = ai<<8 | aH
	goto a
bi:
	cj = 1
	bh = c + cj
	if uint32(j) <= uint32(cj) {
		u = bh
		goto c
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(bh+l0))))
	if base.B2i32(aI == 127)|base.B2i32(188 < uint32((aI+-64)&255)) == 0 {
		goto bz
	}
	if uint32(aI) <= 252 {
		u = bh
		goto c
	}
	goto j
bz:
	k = c + 2
	l = aj<<8 | aI
	goto a
bf:
	if uint32(j) <= 1 {
		goto d
	}
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(L+1))))
	if 94 <= uint32((bi+95)&255) {
		bl = bi
		goto M
	}
	k = c + 2
	l = U<<8 | bi
	goto a
bh:
	if 3 <= uint32(j) {
		goto bA
	}
	if j != 2 {
		goto d
	}
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(L+1))))
	bk = dP
R:
	co = 255
	cp = bk & co
	if base.B2i32(cp == 160)|base.B2i32(cp == co) == 0 {
		goto d
	}
	if 3 <= uint32(j) {
		goto bB
	}
bC:
	goto j
bg:
	if uint32(j) <= 1 {
		goto d
	}
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(L+1))))
	if 63 <= uint32((bj+95)&255) {
		bl = bj
		goto M
	}
	k = c + 2
	l = bj | 36352
	goto a
bA:
	cm = 1
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(L+cm))))
	if uint32((aJ+cm)&255) < 162 {
		bk = aJ
		goto R
	}
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(L+2))))
	if uint32((cn+1)&255) < 162 {
		bk = aJ
		goto R
	}
	k = c + 3
	l = aJ<<8 | cn | 9371648
	goto a
bB:
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(L+2))))
	if base.B2i32(cq == 160)|base.B2i32(cq == 255) != 0 {
		goto p
	}
	goto bC
a9:
	cs = 1
	goto ba
bb:
	ct = cr
	goto bc
E:
	m.StepsLeft = b - 1
	al = Fn4613(m, K, 1, 152)
	a = m.M
	b = m.StepsLeft
	dV = m.ExcPending
	if dV != 0 {
		goto g
	}
	aK = K + 128
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = aK
	*(*int32)(unsafe.Add(a, uint32(al)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(al))) = 94489280513
	cv = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if uint32(aK) < uint32(cv) {
		goto bD
	}
	cw = cv
bE:
	cx = cw + 1
	if cx != 0 {
		goto bF
	}
bG:
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(s)+4)))
	if dW&64 == 0 {
		goto bH
	}
bI:
	g = al
	r = aK
	goto D
bD:
	cw = aK
	goto bE
bF:
	cy = 16
	base.MemoryCopy(m, al+cy, s+cy, cx)
	goto bG
bH:
	dX = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = dX - 1
	goto bI
aS:
	if l3&bW != 0 {
		P = g
		Q = r
		R = i
		goto m
	}
	if l3&8 != 0 {
		goto bJ
	}
	m.StepsLeft = b - 1
	Fn4610(m, g)
	a = m.M
	b = m.StepsLeft
	dZ = m.ExcPending
	if dZ != 0 {
		goto g
	}
	d0 = *(*int32)(unsafe.Add(a, _consts[11]))
	dx = d0
	goto av
bJ:
	if ac != 0 {
		goto bK
	}
bL:
	P = g
	Q = r
	R = i + ac
	goto m
bK:
	base.MemoryCopy(m, g+i+16, a6, ac)
	goto bL
aT:
	an = am - aD
	ao = l0 + aD
	if base.B2i32(l3&bV == ad)&base.B2i32(q == 39)|base.B2i32(l3&2 == ad)&base.B2i32(q == 34) != 0 {
		ab = ao
		I = an
		goto n
	}
	if aA == 0 {
		goto bM
	}
	if 63 < uint32(q) {
		H = q
		goto v
	}
	c6 = a3 + q*12
	eg = int32(*(*uint16)(unsafe.Add(a, uint32(c6)+8)))
	eh = *(*int32)(unsafe.Add(a, uint32(c6)+4))
	az = eh
	aX = q
	aY = eg
	goto s
bM:
	if S != 0 {
		goto bN
	}
	if 122879 < uint32(q) {
		H = q
		goto v
	}
	N = q
bO:
	d2 = *(*int32)(unsafe.Add(a, uint32(a4+int32(uint32(N)>>10)&16380)))
	d3 = *(*int32)(unsafe.Add(a, uint32(d2+int32(uint32(N)>>4)&252)))
	ap = d3 + N&63*12
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	if d4 == 0 {
		goto bP
	}
	if uint32(l1) <= uint32(am) {
		goto x
	}
	y = e + 24
	bm = e + 28
	d = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = 0
	if l1 == d {
		goto bQ
	}
	n = l1 - d
	switch C {
	case 0:
		goto bR
	default:
	case 9:
		goto bS
	case 10:
		goto bT
	case 11:
		goto bU
	case 12:
		goto bV
	case 13:
		goto bW
	}
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(l0+d))))
	o = d + 1
	p = ea
b:
	*(*int32)(unsafe.Add(a, uint32(y))) = o
	bB = p
S:
	eb = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if eb == -1 {
		goto x
	}
	bC = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	ec = *(*int32)(unsafe.Add(a, uint32(bC)+4))
	aR = bC
bX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bD = aR + 12
	if uint32(bC+ec*12) < uint32(bD) {
		goto x
	}
	ed = *(*int32)(unsafe.Add(a, uint32(aR+16)))
	if ed != bB {
		aR = bD
		goto bX
	}
	ee = int32(*(*uint16)(unsafe.Add(a, uint32(aR+20))))
	ef = *(*int32)(unsafe.Add(a, uint32(bD)))
	az = ef
	aX = N
	aY = ee
	goto s
bN:
	d1 = *(*int32)(unsafe.Add(a, uint32(S+int32(uint32(q)>>4)&12)))
	cz = int32(*(*uint16)(unsafe.Add(a, uint32(d1+q&63<<1))))
	if cz != 65535 {
		N = cz
		goto bO
	}
	ab = ao
	I = an
	goto n
bP:
	d5 = int32(*(*uint16)(unsafe.Add(a, uint32(ap)+8)))
	d6 = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	az = d6
	aX = N
	aY = d5
	goto s
k:
	*(*int32)(unsafe.Add(a, uint32(bm))) = -1
	bB = 0
	goto S
bQ:
	*(*int32)(unsafe.Add(a, uint32(y))) = l1 + 1
	goto k
T:
	c3 = 2
	if bA != 255 {
		goto bY
	}
	c4 = c3
bZ:
	if bA == 160 {
		goto b0
	}
	c5 = c4
b1:
	*(*int32)(unsafe.Add(a, uint32(y))) = c5 + d
	goto k
U:
	*(*int32)(unsafe.Add(a, uint32(y))) = d + 4
	goto k
e:
	*(*int32)(unsafe.Add(a, uint32(y))) = w
	goto k
q:
	*(*int32)(unsafe.Add(a, uint32(y))) = d + 3
	goto k
l:
	*(*int32)(unsafe.Add(a, uint32(y))) = d + 2
	goto k
f:
	*(*int32)(unsafe.Add(a, uint32(y))) = d + 1
	goto k
V:
	*(*int32)(unsafe.Add(a, uint32(y))) = d + 2
	*(*int32)(unsafe.Add(a, uint32(bm))) = -1
	bB = 0
	goto S
b2:
	if aO == 255 {
		goto V
	}
	w = bu
	goto e
b3:
	if au != 255 {
		o = bv
		p = au
		goto b
	}
	w = bv
	goto e
bW:
	O = l0 + d
	W = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if uint32((W+95)&255) <= 93 {
		goto b4
	}
	switch W - 142 {
	case 0:
		goto b5
	case 1:
		goto b6
	default:
	}
	if base.B2i32(W == 160)|base.B2i32(W == 255) != 0 {
		goto f
	}
	o = d + 1
	p = W
	goto b
bV:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(l0+d))))
	cU = 255
	if base.B2i32(31 <= uint32((av+127)&cU))&base.B2i32(28 < uint32((av+32)&cU)) == 0 {
		goto b7
	}
	cW = d + 1
	cX = base.I32_extend8_s(av)
	if base.B2i32(0 <= cX)|base.B2i32(uint32((cX+95)&255) < 63) != 0 {
		o = cW
		p = av
		goto b
	}
	w = cW
	goto e
bT:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(l0+d))))
	if uint32((au+95)&255) <= 93 {
		goto b8
	}
	cS = 1
	bv = d + cS
	cT = au - 142
	if base.B2i32(18 < uint32(cT))|base.B2i32(cS<<(uint(cT)%32)&262147 == 0) != 0 {
		goto b3
	}
	w = bv
	goto e
bU:
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(l0+d))))
	if uint32((bs+127)&255) <= 125 {
		goto b9
	}
	o = d + 1
	p = bs
	goto b
bS:
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(l0+d))))
	if uint32((bp+127)&255) <= 125 {
		goto ca
	}
	o = d + 1
	p = bp
	goto b
bR:
	v = l0 + d
	V = int32(*(*int8)(unsafe.Add(a, uint32(v))))
	aL = V & 255
	if 0 <= V {
		goto cb
	}
	if uint32(V) <= 4294967233 {
		goto f
	}
	if uint32(V) <= 4294967263 {
		goto cc
	}
	if uint32(V) <= 4294967279 {
		goto cd
	}
	if uint32(V) <= 4294967284 {
		goto ce
	}
	goto f
cb:
	o = d + 1
	p = aL
	goto b
cc:
	if uint32(n) <= 1 {
		goto f
	}
	aq = int32(*(*int8)(unsafe.Add(a, uint32(v+1))))
	if -64 <= aq {
		goto cf
	}
	cB = aL << 6 & 1984
	if uint32(cB) <= 127 {
		goto l
	}
	o = d + 2
	p = cB | aq&63
	goto b
cf:
	if 0 <= aq {
		bn = 1
		goto W
	}
	if uint32(aq) < 4294967234 {
		bn = 2
		goto W
	}
	if uint32(aq) < 4294967285 {
		goto cg
	}
	cA = 2
ch:
	bn = cA
W:
	*(*int32)(unsafe.Add(a, uint32(y))) = bn + d
	goto k
cg:
	cA = 1
	goto ch
cd:
	if 3 <= uint32(n) {
		goto ci
	}
	if n != 2 {
		goto f
	}
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(v+1))))
	aN = d7
X:
	if base.B2i32(uint32((aN+62)&255) <= 50)|base.B2i32(0 <= base.I32_extend8_s(aN)) != 0 {
		goto f
	}
	if uint32(n) < 3 {
		goto l
	}
	cE = int32(*(*int8)(unsafe.Add(a, uint32(v+2))))
	if base.B2i32(0 <= cE)|base.B2i32(uint32((cE+62)&255) <= 50) != 0 {
		goto l
	}
	goto q
cj:
	cF = d + 3
	if base.B2i32(uint32(bo) < 55296)|base.B2i32(57343 < uint32(cD)) != 0 {
		o = cF
		p = bo | cC&63
		goto b
	}
	w = cF
	goto e
ci:
	aM = int32(*(*int8)(unsafe.Add(a, uint32(v+1))))
	if -65 < aM {
		aN = aM
		goto X
	}
	cC = int32(*(*int8)(unsafe.Add(a, uint32(v+2))))
	if -64 <= cC {
		aN = aM
		goto X
	}
	cD = aL << 12 & 61440
	bo = cD | aM&63<<6
	if 2047 < uint32(bo) {
		goto cj
	}
	goto q
ce:
	if 4 <= uint32(n) {
		goto ck
	}
	if uint32(n) < 2 {
		goto f
	}
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(v+1))))
	as = d8
z:
	if base.B2i32(uint32((as+62)&255) <= 50)|base.B2i32(0 <= base.I32_extend8_s(as)) != 0 {
		goto f
	}
	if n == 2 {
		goto l
	}
	cJ = int32(*(*int8)(unsafe.Add(a, uint32(v+2))))
	if base.B2i32(0 <= cJ)|base.B2i32(uint32((cJ+62)&255) <= 50) != 0 {
		goto l
	}
	if uint32(n) < 4 {
		goto q
	}
	cK = int32(*(*int8)(unsafe.Add(a, uint32(v+3))))
	if base.B2i32(0 <= cK)|base.B2i32(uint32((cK+62)&255) <= 50) != 0 {
		goto q
	}
	goto U
cl:
	cL = 63
	o = d + 4
	p = cH&cL | cG&cL<<6 | cI
	goto b
ck:
	ar = int32(*(*int8)(unsafe.Add(a, uint32(v+1))))
	if -65 < ar {
		as = ar
		goto z
	}
	cG = int32(*(*int8)(unsafe.Add(a, uint32(v+2))))
	if -65 < cG {
		as = ar
		goto z
	}
	cH = int32(*(*int8)(unsafe.Add(a, uint32(v+3))))
	if -64 <= cH {
		as = ar
		goto z
	}
	cI = aL<<18&1835008 | ar&63<<12
	if 4293918719 < uint32(cI-1114112) {
		goto cl
	}
	goto U
ca:
	cM = 1
	bq = d + cM
	if uint32(n) <= uint32(cM) {
		w = bq
		goto e
	}
	br = int32(*(*uint8)(unsafe.Add(a, uint32(bq+l0))))
	cN = 255
	if base.B2i32(63 <= uint32((br+-64)&cN))&base.B2i32(93 < uint32((br+95)&cN)) != 0 {
		w = bq
		goto e
	}
	o = d + 2
	p = bp<<8 | br
	goto b
b9:
	cO = 1
	bt = d + cO
	if uint32(n) <= uint32(cO) {
		w = bt
		goto e
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(bt+l0))))
	cP = 255
	if base.B2i32(63 <= uint32((at+-64)&cP))&base.B2i32(93 < uint32((at+95)&cP)) == 0 {
		goto cm
	}
	if base.B2i32(at == 128)|base.B2i32(at == 255) == 0 {
		w = bt
		goto e
	}
	goto l
cm:
	o = d + 2
	p = bs<<8 | at
	goto b
b8:
	cQ = 1
	bu = d + cQ
	if uint32(n) <= uint32(cQ) {
		w = bu
		goto e
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(bu+l0))))
	if uint32((aO+95)&255) <= 93 {
		goto cn
	}
	cR = aO - 142
	if base.B2i32(18 < uint32(cR))|base.B2i32(int32(1)<<(uint(cR)%32)&262147 == 0) != 0 {
		goto b2
	}
	goto V
cn:
	o = d + 2
	p = au<<8 | aO
	goto b
b7:
	cV = 1
	bw = d + cV
	if uint32(n) <= uint32(cV) {
		w = bw
		goto e
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(bw+l0))))
	if base.B2i32(aP == 127)|base.B2i32(188 < uint32((aP+-64)&255)) == 0 {
		goto co
	}
	if uint32(aP) <= 252 {
		w = bw
		goto e
	}
	goto l
co:
	o = d + 2
	p = av<<8 | aP
	goto b
b4:
	if uint32(n) <= 1 {
		goto f
	}
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(O+1))))
	if 94 <= uint32((bx+95)&255) {
		bA = bx
		goto T
	}
	o = d + 2
	p = W<<8 | bx
	goto b
b6:
	if 3 <= uint32(n) {
		goto cp
	}
	if n != 2 {
		goto f
	}
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(O+1))))
	bz = d9
Y:
	c0 = 255
	c1 = bz & c0
	if base.B2i32(c1 == 160)|base.B2i32(c1 == c0) == 0 {
		goto f
	}
	if 3 <= uint32(n) {
		goto cq
	}
cr:
	goto l
b5:
	if uint32(n) <= 1 {
		goto f
	}
	by = int32(*(*uint8)(unsafe.Add(a, uint32(O+1))))
	if 63 <= uint32((by+95)&255) {
		bA = by
		goto T
	}
	o = d + 2
	p = by | 36352
	goto b
cp:
	cY = 1
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(O+cY))))
	if uint32((aQ+cY)&255) < 162 {
		bz = aQ
		goto Y
	}
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(O+2))))
	if uint32((cZ+1)&255) < 162 {
		bz = aQ
		goto Y
	}
	o = d + 3
	p = aQ<<8 | cZ | 9371648
	goto b
cq:
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(O+2))))
	if base.B2i32(c2 == 160)|base.B2i32(c2 == 255) != 0 {
		goto q
	}
	goto cr
bY:
	c4 = 1
	goto bZ
b0:
	c5 = c3
	goto b1
aU:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = z + 1
	m.StepsLeft = b - 1
	ei = Fn550(m, e+16, e+28)
	a = m.M
	b = m.StepsLeft
	ej = m.ExcPending
	if ej != 0 {
		goto g
	}
	if ei == -1 {
		goto h
	}
	if bX == 0 {
		goto t
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)+28))
	switch int32(uint32(J)>>(uint(bW)%32)) - 1 {
	case 0, 1:
		goto cs
	case 2:
		goto ct
	default:
	}
	if 1114112 <= uint32(f) {
		goto h
	}
t:
	ek = *(*int32)(unsafe.Add(a, uint32(e)+16))
	G = ek - z
	goto J
cs:
	aS = 1
	switch base.I32_rotl(J, int32(28)) {
	case 0:
		goto cu
	case 1, 2:
		goto cv
	case 3:
		goto cw
	default:
		X = aS
	}
r:
	bF = X
Z:
	if bF == 0 {
		goto h
	}
	goto t
ct:
	if base.B2i32(f != 11)&base.B2i32(uint32(f-9) < 4)|base.B2i32(uint32(f-32) < 95) != 0 {
		goto t
	}
	c7 = 65534
	if base.B2i32(f&c7 == c7)|base.B2i32(uint32(f-1114112) < 4293853344)|base.B2i32(uint32(f-64976) < 32) != 0 {
		goto h
	}
	goto t
cv:
	if int32(1)<<(uint(f)%32)&9728 != 0 {
		goto cx
	}
	da = 0
cy:
	if base.B2i32(uint32(f-32) < 55264)|da != 0 {
		X = aS
		goto r
	}
	X = base.B2i32(uint32(f-65536) < 4294967294) & base.B2i32(uint32(f-57344) < 1056768)
	goto r
cw:
	if base.B2i32(f != 11)&base.B2i32(uint32(f-9) < 5)|(base.B2i32(uint32(f-32) < 95)|base.B2i32(uint32(f-160) < 55136)) != 0 {
		X = aS
		goto r
	}
	c9 = 65534
	if base.B2i32(f&c9 == c9)|base.B2i32(uint32(f-1114112) < 4293910528) != 0 {
		X = 0
		goto r
	}
	bF = base.B2i32(uint32(f-65008) < 4294967264)
	goto Z
cu:
	if int32(1)<<(uint(f)%32)&9728 != 0 {
		goto cz
	}
	c8 = 0
cA:
	if base.B2i32(uint32(f-32) < 95)|c8|base.B2i32(uint32(f-160) < 55136) != 0 {
		X = aS
		goto r
	}
	bF = base.B2i32(uint32(f-57344) < 1056768)
	goto Z
cz:
	c8 = base.B2i32(uint32(f) <= 13)
	goto cA
cx:
	da = base.B2i32(uint32(f) <= 13)
	goto cy
aW:
	el = int32(*(*uint8)(unsafe.Add(a, uint32(A+(am+(l0+bV))))))
	A = A + 1
	aT = el
	goto aV
aY:
	em = int32(*(*int8)(unsafe.Add(a, uint32(D+7))))
	en = int32(*(*int8)(unsafe.Add(a, uint32(D+6))))
	eo = int32(*(*int8)(unsafe.Add(a, uint32(D+5))))
	ep = int32(*(*int8)(unsafe.Add(a, uint32(D+4))))
	eq = int32(*(*int8)(unsafe.Add(a, uint32(D+3))))
	er = int32(*(*int8)(unsafe.Add(a, uint32(D+2))))
	es = int32(*(*int8)(unsafe.Add(a, uint32(D+1))))
	et = int32(*(*int8)(unsafe.Add(a, uint32(D))))
	F = 33
	de = 8
	B = em + (en+(eo+(ep+(eq+(er+(es+(et+B*F)*F)*F)*F)*F)*F)*F)*F
	bG = bG + de
	aw = aw - de
	goto aX
aa:
	eA = int32(*(*int8)(unsafe.Add(a, uint32(dl))))
	dm = eA + dk*33
	goto a3
F:
	ez = int32(*(*int8)(unsafe.Add(a, uint32(bL))))
	dk = ez + dj*33
	dl = bL + 1
	goto aa
ab:
	ey = int32(*(*int8)(unsafe.Add(a, uint32(bK))))
	dj = ey + di*33
	bL = bK + 1
	goto F
G:
	ex = int32(*(*int8)(unsafe.Add(a, uint32(bJ))))
	di = ex + dh*33
	bK = bJ + 1
	goto ab
ac:
	ew = int32(*(*int8)(unsafe.Add(a, uint32(bI))))
	dh = ew + dg*33
	bJ = bI + 1
	goto G
H:
	ev = int32(*(*int8)(unsafe.Add(a, uint32(bH))))
	dg = ev + df*33
	bI = bH + 1
	goto ac
a2:
	eu = int32(*(*int8)(unsafe.Add(a, uint32(D))))
	df = eu + B*33
	bH = z - aw + 1
	goto H
aZ:
	dk = B
	dl = Y
	goto aa
a0:
	di = B
	bK = Y
	goto ab
a1:
	dg = B
	bI = Y
	goto ac
a5:
	do = -1
	goto a6
I:
	Z = Z + 16
	goto a4
L:
	m.StepsLeft = b - 1
	ay = Fn4613(m, r, 1, aU&-8+24)
	a = m.M
	b = m.StepsLeft
	eQ = m.ExcPending
	if eQ != 0 {
		goto g
	}
	aV = aU + r
	*(*int32)(unsafe.Add(a, uint32(ay)+12)) = aV
	*(*int32)(unsafe.Add(a, uint32(ay)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(ay))) = 94489280513
	dq = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if uint32(aV) < uint32(dq) {
		goto cB
	}
	dr = dq
cC:
	ds = dr + 1
	if ds != 0 {
		goto cD
	}
cE:
	eR = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if eR&64 == 0 {
		goto cF
	}
cG:
	aW = ay
	bM = aV
	goto K
cB:
	dr = aV
	goto cC
cD:
	dt = 16
	base.MemoryCopy(m, ay+dt, g+dt, ds)
	goto cE
cF:
	eS = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = eS - 1
	goto cG
a7:
	eU = *(*int32)(unsafe.Add(a, uint32(e)+24))
	base.MemoryCopy(m, bN+du, l0+eU, G)
	goto a8
aJ:
	base.MemoryCopy(m, bO+dA, az, bP)
	goto aK
aB:
	if aA == 0 {
		h = H
		goto w
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(S+int32(uint32(H)>>4)&12)))
	e5 = int32(*(*uint16)(unsafe.Add(a, uint32(e4+H&63<<1))))
	h = e5
	goto w
aD:
	if int32(1)<<(uint(h)%32)&9728 != 0 {
		goto cH
	}
	dE = 0
cI:
	if base.B2i32(uint32(h-32) < 55264)|dE != 0 {
		aa = aZ
		goto o
	}
	aa = base.B2i32(uint32(h-65536) < 4294967294) & base.B2i32(uint32(h-57344) < 1056768)
	goto o
aE:
	if base.B2i32(h != 11)&base.B2i32(uint32(h-9) < 5)|(base.B2i32(uint32(h-32) < 95)|base.B2i32(uint32(h-160) < 55136)) != 0 {
		aa = aZ
		goto o
	}
	dD = 65534
	if base.B2i32(h&dD == dD)|base.B2i32(uint32(h-1114112) < 4293910528) != 0 {
		aa = 0
		goto o
	}
	a0 = base.B2i32(uint32(h-65008) < 4294967264)
	goto B
aC:
	if int32(1)<<(uint(h)%32)&9728 != 0 {
		goto cJ
	}
	dC = 0
cK:
	if base.B2i32(uint32(h-32) < 95)|dC|base.B2i32(uint32(h-160) < 55136) != 0 {
		aa = aZ
		goto o
	}
	a0 = base.B2i32(uint32(h-57344) < 1056768)
	goto B
cJ:
	dC = base.B2i32(uint32(h) <= 13)
	goto cK
cH:
	dE = base.B2i32(uint32(h) <= 13)
	goto cI
aF:
	dF = an
	goto aG
aH:
	dG = ao
	goto aI
aA:
	if I != 0 {
		goto cL
	}
cM:
	P = g
	Q = r
	R = i + I
	goto m
cL:
	base.MemoryCopy(m, g+i+16, ab, I)
	goto cM
}
func Fn673(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var r, cn, b, co, p, cp, cq, cr, cs, ct, cu, cv, q, cw, cx, au int32
	var cy, B, av, aw, C, ax, ay, cz, az, aA, cA, cB, cC, cD, cE, cF int32
	var cG, i, aB, d, f, aC, cH, cI, cJ, aD, cK, cL, cM, cN, cO, aE int32
	var cP, cQ, aF, cR, D, cS, cT, cU, cV, cW, cX, aG, cY, cZ, E, s int32
	var aH, t, F, l, aI, aJ, aK, G, aL, aM, H, c0, c1, c2, I, u int32
	var aN, v, J, n, aO, aP, aQ, K, aR, aS, L, c3, c4, c5, c6, c7 int32
	var c8, c9, da, db, dc, dd, de, df, dg, dh, aT, di, dj, N, dk, dl int32
	var O, dm, dn, do, dp, aU, dq, dr, aV, aW, ds, dt, aX, du, dv, aY int32
	var dw, dx, aZ, dy, dz, dA, a0, a1, dB, dC, dD, dE, a2, dF, a3, dG int32
	var dH, dI, dJ, a4, dK, a5, dL, dM, dN, dO, dP, dQ, dR, dS, dT, dU int32
	var dV, dW, dX, a6, dY, dZ, o, P, a7, Q, R, S, w, a8, T, U int32
	var d0, d1, V, a9, W, X, Y, x, ba, Z, aa, d2, d3, bb, bc, ab int32
	var bd, ac, be, bf, d4, bg, bh, bi, bj, bk, bl, d5, d6, d7, bm, d8 int32
	var d9, ea, eb, ec, ed, ee, ef, eg, eh, ei, ej, ad, bn, bo, ae, bp int32
	var bq, ek, br, bs, el, em, en, bt, eo, ep, eq, er, es, et, eu, ev int32
	var bu, af, bv, ag, bw, bx, ew, by, bz, bA, bB, bC, bD, ex, ey, ez int32
	var bE, eA, eB, eC, eD, eE, eF, eG, bF, ah, bG, ai, bH, bI, eH, bJ int32
	var bK, bL, bM, bN, bO, eI, eJ, eK, eL, bP, eM, bQ, bR, eN, e, g int32
	var h, aj, bS, ak, eO, al, eP, bT, eQ, bU, bV, bW, eR, am, eS, eT int32
	var bX, eU, an, eV int32
	var eW, eX, eY, eZ, e0, bY, e1, e2, e3, e4, bZ, b0, b1, e5, b2, e6 int64
	var e7, e8, e9, fa, fb, fc, fd, ao, fe, ff, fg, b3, fh, fi, fj, j int64
	var ap, b4, fk, fl, y, fm, fn, fo, b5, b6, b7, fp, b8, b9, fq, k int64
	var aq, ca, fr, fs, z, ft, fu, fv, cb, cc, cd, fw, ce, cf, fx, fy int64
	var fz, ar, fA, fB, cg, fC, fD, fE, fF, as, ch, A, ci, at, cj, fG int64
	var fH, ck, fI, fJ, cl, fK, fL, fM, fN, fO, fP, fQ, fR, fS, fT, cm int64
	var fU int64
	_ = cA
	r = 0
	cn = m.G0
	b = cn - 896
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = 0
	if l1 == r {
		goto r
	}
	if l3 == 0 {
		i = r
		goto c
	}
	co = *(*int32)(unsafe.Add(a, uint32(l2)+216))
	switch co - 1 {
	case 0:
		goto s
	case 1:
		goto t
	case 2:
		goto u
	default:
	}
	m.StepsLeft = c - 1
	cF = Fn495(m)
	a = m.M
	c = m.StepsLeft
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	i = cF
c:
	aB = r
	d = 0
	f = r
v:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(d) < uint32(l1) {
		goto w
	}
	am = *(*int32)(unsafe.Add(a, uint32(b)+888))
	if am != 0 {
		goto x
	}
y:
	bX = b + 888
	if l3 == 0 {
		an = bX
		goto e
	}
	m.StepsLeft = c - 1
	Fn496(m, i)
	a = m.M
	c = m.StepsLeft
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
	an = bX
e:
	eV = *(*int32)(unsafe.Add(a, uint32(an)))
	m.G0 = b + 896
	m.StepsLeft = c
	return eV
r:
	an = 11253836
	goto e
u:
	eW = *(*int64)(unsafe.Add(a, uint32(l2)+176))
	cC = *(*int32)(unsafe.Add(a, uint32(l2)+64))
	m.StepsLeft = c - 1
	cD = Fn480(m, eW, cC)
	a = m.M
	c = m.StepsLeft
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	i = cD
	goto c
s:
	m.StepsLeft = c - 1
	q = Fn495(m)
	a = m.M
	c = m.StepsLeft
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	cx = *(*int32)(unsafe.Add(a, uint32(l2)+56))
	*(*int64)(unsafe.Add(a, uint32(q)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(q))) = cx
	m.StepsLeft = c - 1
	au = Fn4586(m)
	a = m.M
	c = m.StepsLeft
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = au
	B = *(*int32)(unsafe.Add(a, uint32(q)))
	if B < 0 {
		goto z
	}
	av = 43
A:
	*(*int32)(unsafe.Add(a, uint32(b)+752)) = av
	aw = 3600
	C = base.I32_div_s(B, aw)
	ax = 31
	ay = C >> (uint(ax) % 32)
	*(*int32)(unsafe.Add(a, uint32(b)+756)) = C ^ ay - ay
	cz = base.I32_div_s(base.I32_extend16_s(B-C*aw), int32(60))
	az = base.I32_extend16_s(cz)
	aA = az >> (uint(ax) % 32)
	*(*int32)(unsafe.Add(a, uint32(b)+760)) = az ^ aA - aA
	m.StepsLeft = c - 1
	cA = Fn399(m, au, 9, 8512465, b+752)
	a = m.M
	c = m.StepsLeft
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	i = q
	goto c
t:
	m.StepsLeft = c - 1
	p = Fn495(m)
	a = m.M
	c = m.StepsLeft
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	cq = *(*int32)(unsafe.Add(a, uint32(l2)+56))
	cr = *(*int32)(unsafe.Add(a, uint32(l2)+68))
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(p))) = cq + cr*3600
	cs = *(*int32)(unsafe.Add(a, uint32(l2)+68))
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = cs
	ct = *(*int32)(unsafe.Add(a, uint32(l2)+60))
	m.StepsLeft = c - 1
	cu = Fn4619(m, ct)
	a = m.M
	c = m.StepsLeft
	cv = m.ExcPending
	if cv == 0 {
		*(*int32)(unsafe.Add(a, uint32(p)+12)) = cu
		i = p
		goto c
	}
a:
	m.StepsLeft = c
	return 0
z:
	av = 45
	goto A
w:
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(l0+d))))
	switch aC - 65 {
	case 0:
		goto B
	case 1:
		goto C
	default:
		bQ = aC
		bR = d
	case 3:
		goto D
	case 5:
		goto E
	case 6:
		goto F
	case 7:
		goto G
	case 8:
		goto H
	case 11:
		goto I
	case 12:
		goto J
	case 13:
		goto K
	case 14:
		bb = 8581403
		goto f
	case 15:
		goto g
	case 18:
		goto L
	case 19:
		goto M
	case 20:
		goto N
	case 22:
		goto O
	case 23:
		goto P
	case 24:
		goto Q
	case 25:
		goto R
	case 27:
		goto S
	case 32:
		goto T
	case 34:
		goto U
	case 35:
		goto V
	case 36:
		goto W
	case 38:
		goto X
	case 39:
		goto Y
	case 40:
		goto Z
	case 41:
		goto aa
	case 43:
		goto ab
	case 44:
		goto ac
	case 45:
		goto ad
	case 46:
		goto ae
	case 47:
		goto af
	case 49:
		goto ag
	case 50:
		goto ah
	case 51:
		goto ai
	case 52:
		goto aj
	case 53:
		goto ak
	case 54:
		goto al
	case 55:
		goto am
	case 56:
		goto an
	case 57:
		goto ao
	}
ap:
	eN = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+785)) = uint8(eN)
	*(*uint8)(unsafe.Add(a, uint32(b)+784)) = uint8(bQ)
	e = 1
	g = bR
	h = f
b:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+888))
	if aj != 0 {
		goto aq
	}
	al = e
ar:
	m.StepsLeft = c - 1
	Fn4634(m, b+888, al)
	a = m.M
	c = m.StepsLeft
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
	bT = *(*int32)(unsafe.Add(a, uint32(b)+888))
	eQ = *(*int32)(unsafe.Add(a, uint32(bT)+12))
	bU = al
	bV = bT
	bW = eQ
as:
	if e != 0 {
		goto at
	}
au:
	eR = *(*int32)(unsafe.Add(a, uint32(b)+888))
	*(*int32)(unsafe.Add(a, uint32(eR)+12)) = bU
	aB = e
	d = g + 1
	f = h
	goto v
S:
	bP = d + 1
	eM = int32(*(*uint8)(unsafe.Add(a, uint32(l0+bP))))
	bQ = eM
	bR = bP
	goto ap
N:
	fU = *(*int64)(unsafe.Add(a, uint32(l2)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = fU
	m.StepsLeft = c - 1
	eK = Fn397(m, b+784, 97, 8498667, b+736)
	a = m.M
	c = m.StepsLeft
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
	e = eK
	g = d
	h = f
	goto b
ag:
	fR = *(*int64)(unsafe.Add(a, uint32(l2)))
	fS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	fT = *(*int64)(unsafe.Add(a, uint32(l2)+16))
	m.StepsLeft = c - 1
	cm = Fn450(m, fR, fS, fT)
	a = m.M
	c = m.StepsLeft
	if cm < 0 {
		goto av
	}
	ez = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(cm)<<2)+uint32(_consts[12])))
	bE = ez
aw:
	eA = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	eB = *(*int32)(unsafe.Add(a, uint32(eA<<2)+uint32(_consts[13])))
	eC = *(*int32)(unsafe.Add(a, uint32(l2)+40))
	eD = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	eE = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	eF = *(*int32)(unsafe.Add(a, uint32(l2)))
	eG = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if l3 == 0 {
		goto ax
	}
	ah = *(*int32)(unsafe.Add(a, uint32(i)))
	bG = 3600
	ai = base.I32_div_s(ah, bG)
	bH = 31
	bI = ai >> (uint(bH) % 32)
	eH = base.I32_div_s(base.I32_extend16_s(ah-ai*bG), int32(60))
	bJ = base.I32_extend16_s(eH)
	bK = bJ >> (uint(bH) % 32)
	if ah < 0 {
		goto ay
	}
	bL = 43
az:
	bM = ai ^ bI - bI
	bN = bJ ^ bK - bK
	bO = bL
aA:
	*(*int32)(unsafe.Add(a, uint32(b+724))) = bN
	*(*int32)(unsafe.Add(a, uint32(b+720))) = bM
	*(*int32)(unsafe.Add(a, uint32(b+716))) = bO
	*(*int32)(unsafe.Add(a, uint32(b+712))) = eC
	*(*int32)(unsafe.Add(a, uint32(b+708))) = eD
	*(*int32)(unsafe.Add(a, uint32(b+704))) = eE
	*(*int32)(unsafe.Add(a, uint32(b)+700)) = eF
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = eB
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = eG
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = bE
	m.StepsLeft = c - 1
	eI = Fn397(m, b+784, 97, 8512479, b+688)
	a = m.M
	c = m.StepsLeft
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	e = eI
	g = d
	h = f
	goto b
U:
	eq = *(*int32)(unsafe.Add(a, uint32(l2)+40))
	er = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	es = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	et = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	eu = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	ev = *(*int32)(unsafe.Add(a, uint32(l2)))
	if l3 == 0 {
		goto aB
	}
	af = *(*int32)(unsafe.Add(a, uint32(i)))
	bv = 3600
	ag = base.I32_div_s(af, bv)
	bw = 31
	bx = ag >> (uint(bw) % 32)
	ew = base.I32_div_s(base.I32_extend16_s(af-ag*bv), int32(60))
	by = base.I32_extend16_s(ew)
	bz = by >> (uint(bw) % 32)
	if af < 0 {
		goto aC
	}
	bA = 43
aD:
	bB = ag ^ bx - bx
	bC = by ^ bz - bz
	bD = bA
aE:
	*(*int32)(unsafe.Add(a, uint32(b+672))) = bC
	*(*int32)(unsafe.Add(a, uint32(b+668))) = bB
	*(*int32)(unsafe.Add(a, uint32(b+664))) = bD
	*(*int32)(unsafe.Add(a, uint32(b+660))) = eq
	*(*int32)(unsafe.Add(a, uint32(b+656))) = er
	*(*int32)(unsafe.Add(a, uint32(b)+652)) = es
	*(*int32)(unsafe.Add(a, uint32(b)+648)) = et
	*(*int32)(unsafe.Add(a, uint32(b)+644)) = eu
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = ev
	m.StepsLeft = c - 1
	ex = Fn397(m, b+784, 97, 8512524, b+640)
	a = m.M
	c = m.StepsLeft
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
	e = ex
	g = d
	h = f
	goto b
R:
	if l3 != 0 {
		goto aF
	}
	bt = 0
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+624)) = bt
	m.StepsLeft = c - 1
	eo = Fn397(m, b+784, 97, 8513758, b+624)
	a = m.M
	c = m.StepsLeft
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	e = eo
	g = d
	h = f
	goto b
W:
	if l3 == 0 {
		goto aH
	}
	ec = *(*int32)(unsafe.Add(a, uint32(l2)+216))
	switch ec - 1 {
	case 0:
		goto aI
	case 1:
		goto aJ
	case 2:
		goto aK
	default:
		e = aB
		g = d
		h = f
		goto b
	}
M:
	if l3 != 0 {
		goto aL
	}
	bm = 8521336
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = bm
	m.StepsLeft = c - 1
	d8 = Fn397(m, b+784, 97, 8435481, b+544)
	a = m.M
	c = m.StepsLeft
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	e = d8
	g = d
	h = f
	goto b
f:
	if l3 == 0 {
		goto aN
	}
	ab = *(*int32)(unsafe.Add(a, uint32(i)))
	bd = 3600
	ac = base.I32_div_s(ab, bd)
	be = 31
	bf = ac >> (uint(be) % 32)
	d4 = base.I32_div_s(base.I32_extend16_s(ab-ac*bd), int32(60))
	bg = base.I32_extend16_s(d4)
	bh = bg >> (uint(be) % 32)
	if ab < 0 {
		goto aO
	}
	bi = 43
aP:
	bj = ac ^ bf - bf
	bk = bg ^ bh - bh
	bl = bi
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = bb
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = bl
	m.StepsLeft = c - 1
	d5 = Fn397(m, b+784, 97, 8512452, b+528)
	a = m.M
	c = m.StepsLeft
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	e = d5
	g = d
	h = f
	goto b
g:
	bb = 8550484
	goto f
af:
	if l3 == 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(i)+12))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	a7 = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	if base.B2i32(P == 0)|base.B2i32(P != a7) != 0 {
		T = P
		U = a7
		goto h
	}
	Q = o + 1
	R = 8533577
aR:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if w == 0 {
		T = w
		U = S
		goto h
	}
	a8 = 1
	if w == S {
		Q = Q + a8
		R = R + a8
		goto aR
	}
	T = w
	U = S
h:
	if T-U == 0 {
		goto d
	}
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if d0 == 90 {
		goto aS
	}
aT:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	a9 = int32(*(*uint8)(unsafe.Add(a, _consts[15])))
	if base.B2i32(V == 0)|base.B2i32(V != a9) != 0 {
		Z = V
		aa = a9
		goto i
	}
	W = o + 1
	X = 8555188
aU:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	if x == 0 {
		Z = x
		aa = Y
		goto i
	}
	ba = 1
	if x == Y {
		W = W + ba
		X = X + ba
		goto aU
	}
	Z = x
	aa = Y
i:
	if Z-aa != 0 {
		goto g
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = 8519250
	m.StepsLeft = c - 1
	d2 = Fn397(m, b+784, 97, 8435481, b+512)
	a = m.M
	c = m.StepsLeft
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	e = d2
	g = d
	h = f
	goto b
H:
	if l3 != 0 {
		goto aV
	}
	a6 = 0
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = a6
	m.StepsLeft = c - 1
	dY = Fn397(m, b+784, 97, 8513758, b+496)
	a = m.M
	c = m.StepsLeft
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	e = dY
	g = d
	h = f
	goto b
ak:
	fP = *(*int64)(unsafe.Add(a, uint32(l2)+48))
	fQ = base.I64_div_s(fP, int64(1000))
	*(*uint32)(unsafe.Add(a, uint32(b)+480)) = uint32(fQ)
	m.StepsLeft = c - 1
	dV = Fn397(m, b+784, 97, 8512447, b+480)
	a = m.M
	c = m.StepsLeft
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	e = dV
	g = d
	h = f
	goto b
aj:
	fO = *(*int64)(unsafe.Add(a, uint32(l2)+48))
	*(*uint32)(unsafe.Add(a, uint32(b)+464)) = uint32(fO)
	m.StepsLeft = c - 1
	dT = Fn397(m, b+784, 97, 8512433, b+464)
	a = m.M
	c = m.StepsLeft
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	e = dT
	g = d
	h = f
	goto b
ah:
	fN = *(*int64)(unsafe.Add(a, uint32(l2)+40))
	*(*uint32)(unsafe.Add(a, uint32(b)+448)) = uint32(fN)
	m.StepsLeft = c - 1
	dR = Fn397(m, b+784, 97, 8512577, b+448)
	a = m.M
	c = m.StepsLeft
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	e = dR
	g = d
	h = f
	goto b
Z:
	fM = *(*int64)(unsafe.Add(a, uint32(l2)+32))
	*(*uint32)(unsafe.Add(a, uint32(b)+432)) = uint32(fM)
	m.StepsLeft = c - 1
	dP = Fn397(m, b+784, 97, 8512577, b+432)
	a = m.M
	c = m.StepsLeft
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	e = dP
	g = d
	h = f
	goto b
G:
	fL = *(*int64)(unsafe.Add(a, uint32(l2)+24))
	*(*uint32)(unsafe.Add(a, uint32(b)+416)) = uint32(fL)
	m.StepsLeft = c - 1
	dN = Fn397(m, b+784, 97, 8512577, b+416)
	a = m.M
	c = m.StepsLeft
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	e = dN
	g = d
	h = f
	goto b
Y:
	a4 = 12
	cl = *(*int64)(unsafe.Add(a, uint32(l2)+24))
	dK = base.I32_rem_s(base.I32_wrap_i64(cl), a4)
	fK = base.I64_rem_s(cl, int64(12))
	if fK == 0 {
		goto aX
	}
	a5 = dK
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = a5
	m.StepsLeft = c - 1
	dL = Fn397(m, b+784, 97, 8512577, b+400)
	a = m.M
	c = m.StepsLeft
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	e = dL
	g = d
	h = f
	goto b
F:
	fJ = *(*int64)(unsafe.Add(a, uint32(l2)+24))
	*(*uint32)(unsafe.Add(a, uint32(b)+384)) = uint32(fJ)
	m.StepsLeft = c - 1
	dI = Fn397(m, b+784, 97, 8513758, b+384)
	a = m.M
	c = m.StepsLeft
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	e = dI
	g = d
	h = f
	goto b
X:
	a2 = 12
	ck = *(*int64)(unsafe.Add(a, uint32(l2)+24))
	dF = base.I32_rem_s(base.I32_wrap_i64(ck), a2)
	fI = base.I64_rem_s(ck, int64(12))
	if fI == 0 {
		goto aZ
	}
	a3 = dF
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = a3
	m.StepsLeft = c - 1
	dG = Fn397(m, b+784, 97, 8513758, b+368)
	a = m.M
	c = m.StepsLeft
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	e = dG
	g = d
	h = f
	goto b
C:
	dA = *(*int32)(unsafe.Add(a, uint32(l2)+176))
	a0 = base.I32_rem_s(dA, int32(86400))
	if a0 < -3600 {
		goto a1
	}
	a1 = 36000
a2:
	dB = base.I32_div_u_s(a1+a0*10, int32(864))
	dC = base.I32_rem_u_s(dB, int32(1000))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = dC
	m.StepsLeft = c - 1
	dD = Fn397(m, b+784, 97, 8512447, b+352)
	a = m.M
	c = m.StepsLeft
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	e = dD
	g = d
	h = f
	goto b
B:
	fH = *(*int64)(unsafe.Add(a, uint32(l2)+24))
	if 11 < fH {
		goto a3
	}
	aZ = 8527645
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = aZ
	m.StepsLeft = c - 1
	dy = Fn397(m, b+784, 97, 8435481, b+336)
	a = m.M
	c = m.StepsLeft
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	e = dy
	g = d
	h = f
	goto b
T:
	fG = *(*int64)(unsafe.Add(a, uint32(l2)+24))
	if 11 < fG {
		goto a5
	}
	aY = 8462862
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = aY
	m.StepsLeft = c - 1
	dw = Fn397(m, b+784, 97, 8435481, b+320)
	a = m.M
	c = m.StepsLeft
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	e = dw
	g = d
	h = f
	goto b
P:
	at = *(*int64)(unsafe.Add(a, uint32(l2)))
	if at < 0 {
		goto a7
	}
	aX = 8558109
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = aX
	cj = at >> 63
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = at ^ cj - cj
	m.StepsLeft = c - 1
	du = Fn397(m, b+784, 97, 8498644, b+304)
	a = m.M
	c = m.StepsLeft
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	e = du
	g = d
	h = f
	goto b
am:
	A = *(*int64)(unsafe.Add(a, uint32(l2)))
	ci = A >> 63
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = A ^ ci - ci
	if 9999 < A {
		goto a9
	}
	aV = 8581403
ba:
	if A < 0 {
		goto bb
	}
	aW = aV
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = aW
	m.StepsLeft = c - 1
	ds = Fn397(m, b+784, 97, 8498644, b+288)
	a = m.M
	c = m.StepsLeft
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	e = ds
	g = d
	h = f
	goto b
Q:
	as = *(*int64)(unsafe.Add(a, uint32(l2)))
	if as < 0 {
		goto bd
	}
	aU = 8581403
be:
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = aU
	ch = as >> 63
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = as ^ ch - ch
	m.StepsLeft = c - 1
	dq = Fn397(m, b+784, 97, 8498644, b+272)
	a = m.M
	c = m.StepsLeft
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	e = dq
	g = d
	h = f
	goto b
an:
	fE = *(*int64)(unsafe.Add(a, uint32(l2)))
	fF = base.I64_rem_s(fE, int64(100))
	*(*uint32)(unsafe.Add(a, uint32(b)+256)) = uint32(fF)
	m.StepsLeft = c - 1
	do = Fn397(m, b+784, 97, 8512577, b+256)
	a = m.M
	c = m.StepsLeft
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	e = do
	g = d
	h = f
	goto b
I:
	N = *(*int32)(unsafe.Add(a, uint32(l2)))
	if N&3 != 0 {
		O = 0
		goto j
	}
	dk = base.I32_rem_s(N, int32(100))
	if dk != 0 {
		O = 1
		goto j
	}
	dl = base.I32_rem_s(N, int32(400))
	O = base.B2i32(dl == 0)
j:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = O
	m.StepsLeft = c - 1
	dm = Fn397(m, b+784, 97, 8513758, b+240)
	a = m.M
	c = m.StepsLeft
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	e = dm
	g = d
	h = f
	goto b
ai:
	ar = *(*int64)(unsafe.Add(a, uint32(l2)))
	fA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ar&3 == 0 {
		goto bf
	}
bg:
	aT = 8643616
bh:
	fD = int64(*(*int32)(unsafe.Add(a, uint32(aT+base.I32_wrap_i64(fA)<<2))))
	*(*uint32)(unsafe.Add(a, uint32(b)+224)) = uint32(fD)
	m.StepsLeft = c - 1
	di = Fn397(m, b+784, 97, 8513758, b+224)
	a = m.M
	c = m.StepsLeft
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	e = di
	g = d
	h = f
	goto b
ad:
	fz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint32)(unsafe.Add(a, uint32(b)+208)) = uint32(fz)
	m.StepsLeft = c - 1
	dg = Fn397(m, b+784, 97, 8513758, b+208)
	a = m.M
	c = m.StepsLeft
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	e = dg
	g = d
	h = f
	goto b
J:
	dc = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	dd = *(*int32)(unsafe.Add(a, uint32(dc<<2)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = dd
	m.StepsLeft = c - 1
	de = Fn397(m, b+784, 97, 8435481, b+192)
	a = m.M
	c = m.StepsLeft
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	e = de
	g = d
	h = f
	goto b
ac:
	fy = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint32)(unsafe.Add(a, uint32(b)+176)) = uint32(fy)
	m.StepsLeft = c - 1
	da = Fn397(m, b+784, 97, 8512577, b+176)
	a = m.M
	c = m.StepsLeft
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	e = da
	g = d
	h = f
	goto b
E:
	c6 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	c7 = *(*int32)(unsafe.Add(a, uint32(c6<<2)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = c7
	m.StepsLeft = c - 1
	c8 = Fn397(m, b+784, 97, 8435481, b+160)
	a = m.M
	c = m.StepsLeft
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	e = c8
	g = d
	h = f
	goto b
ae:
	if f == 0 {
		goto bi
	}
bj:
	fx = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*uint32)(unsafe.Add(a, uint32(b)+144)) = uint32(fx)
	m.StepsLeft = c - 1
	c4 = Fn397(m, b+784, 97, 8513758, b+144)
	a = m.M
	c = m.StepsLeft
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	e = c4
	g = d
	h = 1
	goto b
O:
	if f == 0 {
		goto bk
	}
bl:
	fq = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*uint32)(unsafe.Add(a, uint32(b)+128)) = uint32(fq)
	m.StepsLeft = c - 1
	c1 = Fn397(m, b+784, 97, 8512577, b+128)
	a = m.M
	c = m.StepsLeft
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	e = c1
	g = d
	h = 1
	goto b
ao:
	ao = *(*int64)(unsafe.Add(a, uint32(l2)))
	fe = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	ff = *(*int64)(unsafe.Add(a, uint32(l2)+16))
	if ao&3 == 0 {
		goto bm
	}
bn:
	aG = 8643488
bo:
	fi = int64(*(*int32)(unsafe.Add(a, uint32(aG+base.I32_wrap_i64(fe)<<2))))
	fj = ff + fi - 1
	*(*uint32)(unsafe.Add(a, uint32(b)+112)) = uint32(fj)
	m.StepsLeft = c - 1
	cY = Fn397(m, b+784, 97, 8513758, b+112)
	a = m.M
	c = m.StepsLeft
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	e = cY
	g = d
	h = f
	goto b
K:
	fa = *(*int64)(unsafe.Add(a, uint32(l2)))
	fb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	fc = *(*int64)(unsafe.Add(a, uint32(l2)+16))
	m.StepsLeft = c - 1
	fd = Fn451(m, fa, fb, fc, 1)
	a = m.M
	c = m.StepsLeft
	*(*uint32)(unsafe.Add(a, uint32(b)+96)) = uint32(fd)
	m.StepsLeft = c - 1
	cW = Fn397(m, b+784, 97, 8513758, b+96)
	a = m.M
	c = m.StepsLeft
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	e = cW
	g = d
	h = f
	goto b
al:
	e6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	e7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	e8 = *(*int64)(unsafe.Add(a, uint32(l2)+16))
	m.StepsLeft = c - 1
	e9 = Fn451(m, e6, e7, e8, 0)
	a = m.M
	c = m.StepsLeft
	*(*uint32)(unsafe.Add(a, uint32(b)+80)) = uint32(e9)
	m.StepsLeft = c - 1
	cU = Fn397(m, b+784, 97, 8513758, b+80)
	a = m.M
	c = m.StepsLeft
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	e = cU
	g = d
	h = f
	goto b
L:
	aF = 8469661
	b0 = *(*int64)(unsafe.Add(a, uint32(l2)+16))
	b1 = 10
	if uint64(b0-b1) < uint64(b1) {
		D = aF
		goto k
	}
	e5 = base.I64_rem_s(b0, int64(10))
	b2 = e5 - 1
	if 2 < uint64(b2) {
		D = aF
		goto k
	}
	cR = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(b2)<<2)+uint32(_consts[17])))
	D = cR
k:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = D
	m.StepsLeft = c - 1
	cS = Fn397(m, b+784, 97, 8435481, b - -64)
	a = m.M
	c = m.StepsLeft
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	e = cS
	g = d
	h = f
	goto b
ab:
	e2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	e3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	e4 = *(*int64)(unsafe.Add(a, uint32(l2)+16))
	m.StepsLeft = c - 1
	bZ = Fn450(m, e2, e3, e4)
	a = m.M
	c = m.StepsLeft
	if bZ < 0 {
		goto bp
	}
	cO = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(bZ)<<2)+uint32(_consts[18])))
	aE = cO
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aE
	m.StepsLeft = c - 1
	cP = Fn397(m, b+784, 97, 8435481, b+48)
	a = m.M
	c = m.StepsLeft
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	e = cP
	g = d
	h = f
	goto b
aa:
	e1 = *(*int64)(unsafe.Add(a, uint32(l2)+16))
	*(*uint32)(unsafe.Add(a, uint32(b)+32)) = uint32(e1)
	m.StepsLeft = c - 1
	cM = Fn397(m, b+784, 97, 8513758, b+32)
	a = m.M
	c = m.StepsLeft
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	e = cM
	g = d
	h = f
	goto b
D:
	eY = *(*int64)(unsafe.Add(a, uint32(l2)))
	eZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	e0 = *(*int64)(unsafe.Add(a, uint32(l2)+16))
	m.StepsLeft = c - 1
	bY = Fn450(m, eY, eZ, e0)
	a = m.M
	c = m.StepsLeft
	if bY < 0 {
		goto br
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(bY)<<2)+uint32(_consts[12])))
	aD = cJ
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aD
	m.StepsLeft = c - 1
	cK = Fn397(m, b+784, 97, 8435481, b+16)
	a = m.M
	c = m.StepsLeft
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	e = cK
	g = d
	h = f
	goto b
V:
	eX = *(*int64)(unsafe.Add(a, uint32(l2)+16))
	*(*uint32)(unsafe.Add(a, uint32(b))) = uint32(eX)
	m.StepsLeft = c - 1
	cH = Fn397(m, b+784, 97, 8512577, b)
	a = m.M
	c = m.StepsLeft
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	e = cH
	g = d
	h = f
	goto b
br:
	aD = 8449684
	goto bs
bp:
	aE = 8449684
	goto bq
bm:
	fg = base.I64_rem_s(ao, int64(400))
	b3 = 0
	fh = base.I64_rem_s(ao, int64(100))
	if base.B2i32(fg == b3)|base.B2i32(fh != b3) != 0 {
		aG = 8643424
		goto bo
	}
	goto bn
bk:
	j = *(*int64)(unsafe.Add(a, uint32(l2)))
	ap = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	b4 = *(*int64)(unsafe.Add(a, uint32(l2)+16))
	E = b + 776
	s = b + 768
	aH = 0
	if j&3 != 0 {
		t = aH
		goto l
	}
	fk = base.I64_rem_s(j, int64(100))
	if fk != 0 {
		t = 1
		goto l
	}
	fl = base.I64_rem_s(j, int64(400))
	t = base.B2i32(fl == 0)
l:
	y = j - 1
	if y&3 != 0 {
		F = aH
		goto m
	}
	fm = base.I64_rem_s(y, int64(100))
	if fm != 0 {
		F = 1
		goto m
	}
	fn = base.I64_rem_s(y, int64(400))
	F = base.B2i32(fn == 0)
m:
	m.StepsLeft = c - 1
	fo = Fn453(m, j, ap, b4)
	a = m.M
	c = m.StepsLeft
	b5 = 1
	m.StepsLeft = c - 1
	b6 = Fn450(m, j, b5, b5)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	b7 = Fn450(m, j, ap, b4)
	a = m.M
	c = m.StepsLeft
	if b6 == 0 {
		goto bt
	}
	l = base.I32_wrap_i64(b6)
bu:
	aI = 1
	if t != 0 {
		goto bv
	}
	aJ = aI
bw:
	if ap <= 2 {
		goto bx
	}
	aK = aJ
by:
	G = base.I32_wrap_i64(fo) + aK
	if base.B2i32(l < 5)|base.B2i32(8-l < G) == 0 {
		goto bz
	}
	*(*int64)(unsafe.Add(a, uint32(s))) = j
n:
	fp = *(*int64)(unsafe.Add(a, uint32(s)))
	if j == fp {
		goto bA
	}
bB:
	goto bl
bt:
	l = 7
	goto bu
bv:
	aJ = 2
	goto bw
bx:
	aK = aI
	goto by
bz:
	*(*int64)(unsafe.Add(a, uint32(s))) = y
	aL = 0
	if base.B2i32(F&base.B2i32(l == 6) == aL)&base.B2i32(l != 5) != aL {
		*(*int64)(unsafe.Add(a, uint32(E))) = 52
		goto n
	}
	*(*int64)(unsafe.Add(a, uint32(E))) = 53
	goto n
bA:
	if t != 0 {
		goto bC
	}
	aM = 365
bD:
	if b7 == 0 {
		goto bE
	}
	H = base.I32_wrap_i64(b7)
bF:
	if aM-G < 4-H {
		goto bG
	}
	c0 = base.I32_div_s(l+G-H+6, int32(7))
	b9 = base.I64_extend_i32_s(c0) - base.I64_extend_i32_u(base.B2i32(4 < l))
bH:
	*(*int64)(unsafe.Add(a, uint32(E))) = b9
	goto bB
bC:
	aM = 367
	goto bD
bE:
	H = 7
	goto bF
bG:
	b8 = 1
	*(*int64)(unsafe.Add(a, uint32(s))) = j + b8
	b9 = b8
	goto bH
bi:
	k = *(*int64)(unsafe.Add(a, uint32(l2)))
	aq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	ca = *(*int64)(unsafe.Add(a, uint32(l2)+16))
	I = b + 776
	u = b + 768
	aN = 0
	if k&3 != 0 {
		v = aN
		goto o
	}
	fr = base.I64_rem_s(k, int64(100))
	if fr != 0 {
		v = 1
		goto o
	}
	fs = base.I64_rem_s(k, int64(400))
	v = base.B2i32(fs == 0)
o:
	z = k - 1
	if z&3 != 0 {
		J = aN
		goto p
	}
	ft = base.I64_rem_s(z, int64(100))
	if ft != 0 {
		J = 1
		goto p
	}
	fu = base.I64_rem_s(z, int64(400))
	J = base.B2i32(fu == 0)
p:
	m.StepsLeft = c - 1
	fv = Fn453(m, k, aq, ca)
	a = m.M
	c = m.StepsLeft
	cb = 1
	m.StepsLeft = c - 1
	cc = Fn450(m, k, cb, cb)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	cd = Fn450(m, k, aq, ca)
	a = m.M
	c = m.StepsLeft
	if cc == 0 {
		goto bI
	}
	n = base.I32_wrap_i64(cc)
bJ:
	aO = 1
	if v != 0 {
		goto bK
	}
	aP = aO
bL:
	if aq <= 2 {
		goto bM
	}
	aQ = aP
bN:
	K = base.I32_wrap_i64(fv) + aQ
	if base.B2i32(n < 5)|base.B2i32(8-n < K) == 0 {
		goto bO
	}
	*(*int64)(unsafe.Add(a, uint32(u))) = k
q:
	fw = *(*int64)(unsafe.Add(a, uint32(u)))
	if k == fw {
		goto bP
	}
bQ:
	goto bj
bI:
	n = 7
	goto bJ
bK:
	aP = 2
	goto bL
bM:
	aQ = aO
	goto bN
bO:
	*(*int64)(unsafe.Add(a, uint32(u))) = z
	aR = 0
	if base.B2i32(J&base.B2i32(n == 6) == aR)&base.B2i32(n != 5) != aR {
		*(*int64)(unsafe.Add(a, uint32(I))) = 52
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(I))) = 53
	goto q
bP:
	if v != 0 {
		goto bR
	}
	aS = 365
bS:
	if cd == 0 {
		goto bT
	}
	L = base.I32_wrap_i64(cd)
bU:
	if aS-K < 4-L {
		goto bV
	}
	c3 = base.I32_div_s(n+K-L+6, int32(7))
	cf = base.I64_extend_i32_s(c3) - base.I64_extend_i32_u(base.B2i32(4 < n))
bW:
	*(*int64)(unsafe.Add(a, uint32(I))) = cf
	goto bQ
bR:
	aS = 367
	goto bS
bT:
	L = 7
	goto bU
bV:
	ce = 1
	*(*int64)(unsafe.Add(a, uint32(u))) = k + ce
	cf = ce
	goto bW
bf:
	fB = base.I64_rem_s(ar, int64(400))
	cg = 0
	fC = base.I64_rem_s(ar, int64(100))
	if base.B2i32(fB == cg)|base.B2i32(fC != cg) != 0 {
		aT = 8643552
		goto bh
	}
	goto bg
bd:
	aU = 8558088
	goto be
a9:
	aV = 8558109
	goto ba
bb:
	aW = 8558088
	goto bc
a7:
	aX = 8558088
	goto a8
a5:
	aY = 8461360
	goto a6
a3:
	aZ = 8527484
	goto a4
a1:
	a1 = 900000
	goto a2
aZ:
	a3 = a2
	goto a0
aX:
	a5 = a4
	goto aY
aV:
	dX = *(*int32)(unsafe.Add(a, uint32(i)+8))
	a6 = dX
	goto aW
aS:
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	if d1 == 0 {
		goto d
	}
	goto aT
aN:
	bc = 0
	bj = bc
	bk = bc
	bl = 43
	goto aQ
aO:
	bi = 45
	goto aP
aL:
	d7 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bm = d7
	goto aM
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = 8533576
	m.StepsLeft = c - 1
	ea = Fn397(m, b+784, 97, 8435481, b+608)
	a = m.M
	c = m.StepsLeft
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	e = ea
	g = d
	h = f
	goto b
aI:
	ad = *(*int32)(unsafe.Add(a, uint32(i)))
	if ad < 0 {
		goto bX
	}
	bn = 43
bY:
	*(*int32)(unsafe.Add(a, uint32(b)+592)) = bn
	bo = 3600
	ae = base.I32_div_s(ad, bo)
	bp = 31
	bq = ae >> (uint(bp) % 32)
	*(*int32)(unsafe.Add(a, uint32(b)+596)) = ae ^ bq - bq
	ek = base.I32_div_s(base.I32_extend16_s(ad-ae*bo), int32(60))
	br = base.I32_extend16_s(ek)
	bs = br >> (uint(bp) % 32)
	*(*int32)(unsafe.Add(a, uint32(b)+600)) = br ^ bs - bs
	m.StepsLeft = c - 1
	el = Fn397(m, b+784, 97, 8512553, b+592)
	a = m.M
	c = m.StepsLeft
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	e = el
	g = d
	h = f
	goto b
aJ:
	eh = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+576)) = eh
	m.StepsLeft = c - 1
	ei = Fn397(m, b+784, 97, 8435481, b+576)
	a = m.M
	c = m.StepsLeft
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	e = ei
	g = d
	h = f
	goto b
aK:
	ed = *(*int32)(unsafe.Add(a, uint32(l2)+64))
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = ee
	m.StepsLeft = c - 1
	ef = Fn397(m, b+784, 97, 8435481, b+560)
	a = m.M
	c = m.StepsLeft
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	e = ef
	g = d
	h = f
	goto b
bX:
	bn = 45
	goto bY
aF:
	en = *(*int32)(unsafe.Add(a, uint32(i)))
	bt = en
	goto aG
aB:
	bu = 0
	bB = bu
	bC = bu
	bD = 43
	goto aE
aC:
	bA = 45
	goto aD
av:
	bE = 8449684
	goto aw
ax:
	bF = 0
	bM = bF
	bN = bF
	bO = 43
	goto aA
ay:
	bL = 45
	goto az
aq:
	bS = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	ak = bS + e
	eO = *(*int32)(unsafe.Add(a, uint32(b)+892))
	if uint32(ak) < uint32(eO) {
		bU = ak
		bV = aj
		bW = bS
		goto as
	}
	al = ak
	goto ar
at:
	base.MemoryCopy(m, bV+bW+16, b+784, e)
	goto au
x:
	eS = *(*int32)(unsafe.Add(a, uint32(am)+12))
	eT = 0
	*(*uint8)(unsafe.Add(a, uint32(am+eS)+16)) = uint8(eT)
	goto y
}
func Fn826(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, j, d, p, cj, fJ, ag, fK, fL, ck, fM, fN, ah, fO, fP, cl int32
	var fQ, fR, G, fS, fT, cm, fU, fV, fW, z, ai, fX, fY, cn, fZ, f0 int32
	var aj, f1, f2, co, f3, f4, f5, cp, cq, cr, f6, f7, f8, cs, ct, cu int32
	var f9, ga, cv, cw, gb, ak, al, cx, gc, am, gd, cy, cz, cA, ge, an int32
	var cB, gf, gg, gh, cC, e, ao, h, i, gi, gj, f, cD, gk, ap, aq int32
	var cE, gl, ar, gm, cF, cG, cH, gn, as, cI, gp, cJ, cK, cL, at, au int32
	var av, aw, gq, gr, cM, cN, ax, gs, gt, gu, gv, cO, gw, ay, cP, cQ int32
	var az, aA, aB, aC, gx, gy, cR, cS, aD, gz, aE, H, cT, aF, aG, aH int32
	var aI, gA, gB, cU, cV, aJ, gC, A, gD, gE, gF, B, gG, gH, gI, gJ int32
	var aK, gK, gL, aL, cW, cX, aM, aN, aO, aP, gM, gN, cY, cZ, aQ, gO int32
	var gP, gQ, I, J, c0, aR, aS, aT, aU, gR, gS, c1, c2, aV, gT, gU int32
	var c3, c4, aW, aX, aY, aZ, gV, gW, c5, c6, a0, gX, C, gY, gZ, g0 int32
	var a1, c7, c8, a2, a3, a4, a5, g1, g2, c9, da, a6, g3, g4, a7, a8 int32
	var db, g5, a9, g6, dc, dd, de, g7, ba, df, g8, g9, ha, k, l, bb int32
	var bc, bd, be, bf, bg, bh, bi, bj, hb, r, dg, dh, K, s, t, u int32
	var di, hc, dj, dk, dl, hd, c, dm, he, hf, L, hg, dn, hh, do, hi int32
	var dp, hj, dq, hk, dr, hl, ds, hm, dt, hn, du, bk, bl, dv, ho, bm int32
	var hp, dw, dx, dy, hq, bn, dz, hr, dA, hs, dB, ht, dC, bo, bp, dD int32
	var hu, bq, hv, dE, dF, dG, hw, br, dH, hx, dI, bs, bt, dJ, hy, bu int32
	var hz, dK, dL, dM, hA, bv, dN, hB, hC, dO, dP, hD, N, hE, dQ, dR int32
	var hF, hG, O, P, hH, dS, hI, dT, dU, dV, bw, hJ, hK, dW, hL, bx int32
	var dX, dY, dZ, hM, Q, hN, d0, d1, hO, hP, R, by, hQ, d2, hR, d3 int32
	var d4, d5, v, hS, hT, hU, d6, hV, d7, d8, S, w, hW, T, bz, d9 int32
	var bA, hX, bB, hY, ea, hZ, eb, ec, ed, ee, h0, h1, h2, ef, h3, bC int32
	var h4, h5, eg, h6, eh, ei, h7, bD, ej, bE, h8, bF, h9, ek, ia, bG int32
	var el, em, en, ib, D, ic, U, bH, eo, bI, id, bJ, ie, ep, ig, eq int32
	var er, es, et, ih, eu, ii, ij, V, ik, bK, ev, bL, il, bM, im, ew int32
	var in, ex, ey, E, ez, io, eA, bN, eB, W, bO, eC, eD, ip, bP, iq int32
	var ir, X, eE, bQ, eF, eG, is, bR, bS, eH, bT, it, iu, eI, iv, eJ int32
	var eK, iw, ix, bU, eL, bV, iy, bW, iz, eM, iA, Y, eN, eO, eP, iB int32
	var iC, eQ, bX, bY, iD, iE, eR, iF, eS, eT, eU, iG, iH, bZ, eV, b0 int32
	var eW, b1, iI, eX, iJ, iK, Z, aa, eY, eZ, e0, iL, b2, b3, iM, e1 int32
	var iN, e2, e3, e4, iO, b4, e5, b5, iP, b6, iQ, e6, iR, e7, e8, e9 int32
	var iS, b7, fa, b8, iT, b9, iU, fb, iV, ca, fc, fd, fe, iW, iX, ab int32
	var iY, ff, cb, fg, cc, iZ, fh, i0, i1, ac, ad, fi, fj, fk, i2, cd int32
	var ce, i3, fl, i4, fm, fn, fo, fp, q, i5, fq, cf, i6, cg, i7, fr int32
	var i8, ae, ch, fs, ft, fu, fv, af, i9, F, fw, ja, fx, jb, n, fy int32
	var o, x, fz, jc, fA, jd, y, fB, je, fC, jf, fD, jg, fE, jh int32
	var ci, fF, ji, jj, jk, jl, jm, fG, jn, jo, jp, jq, jr, js int64
	var fH, fI float64
	g = 0
	j = m.G0
	d = j + -64
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = g
	*(*uint8)(unsafe.Add(a, uint32(d)+43)) = uint8(g)
	*(*uint8)(unsafe.Add(a, uint32(d)+42)) = uint8(g)
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(p-8) <= 4294967288 {
		goto Z
	}
	ag = l0 + 48
	fK = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if fK == 6 {
		goto aa
	}
	ck = 1
	m.StepsLeft = b - 1
	fM = Fn2829(m, ag, j+-8, ck)
	a = m.M
	b = m.StepsLeft
	fN = m.ExcPending
	if fN != 0 {
		goto a
	}
	if fM == 0 {
		bb = ag
		bc = ck
		goto h
	}
ab:
	if p == 1 {
		goto i
	}
	ah = l0 - -64
	fO = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if fO == 6 {
		goto ac
	}
	cl = 2
	m.StepsLeft = b - 1
	fQ = Fn2829(m, ah, j+-12, cl)
	a = m.M
	b = m.StepsLeft
	fR = m.ExcPending
	if fR != 0 {
		goto a
	}
	if fQ == 0 {
		bb = ah
		bc = cl
		goto h
	}
ad:
	if uint32(p) < 3 {
		goto i
	}
	G = l0 + 80
	fS = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	switch fS - 4 {
	case 0:
		goto ae
	default:
	case 3:
		goto af
	}
	cm = 3
	m.StepsLeft = b - 1
	fU = Fn2822(m, G, j+-4, cm)
	a = m.M
	b = m.StepsLeft
	fV = m.ExcPending
	if fV != 0 {
		goto a
	}
	if fU != 0 {
		goto m
	}
	bd = G
	be = cm
	bf = 8
n:
	bg = 9
	bh = bd
	bi = bf
	bj = be
o:
	m.StepsLeft = b - 1
	Fn2807(m, bg, bj, 0, bi, bh)
	a = m.M
	b = m.StepsLeft
	hb = m.ExcPending
	if hb != 0 {
		goto a
	}
d:
	m.G0 = d - -64
	m.StepsLeft = b
	return
j:
	x = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if x == 0 {
		goto f
	}
	fz = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if fz&64 != 0 {
		goto f
	}
	jc = *(*int32)(unsafe.Add(a, uint32(x)))
	fA = jc - 1
	*(*int32)(unsafe.Add(a, uint32(x))) = fA
	if fA != 0 {
		goto f
	}
	if fz&128 != 0 {
		goto ag
	}
	m.StepsLeft = b - 1
	Fn4610(m, x)
	a = m.M
	b = m.StepsLeft
	jd = m.ExcPending
	if jd != 0 {
		goto a
	}
f:
	y = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if y == 0 {
		goto g
	}
	fB = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if fB&64 != 0 {
		goto g
	}
	je = *(*int32)(unsafe.Add(a, uint32(y)))
	fC = je - 1
	*(*int32)(unsafe.Add(a, uint32(y))) = fC
	if fC != 0 {
		goto g
	}
	if fB&128 != 0 {
		goto ah
	}
	m.StepsLeft = b - 1
	Fn4610(m, y)
	a = m.M
	b = m.StepsLeft
	jf = m.ExcPending
	if jf != 0 {
		goto a
	}
g:
	if o == 0 {
		goto d
	}
	fD = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if fD&64 != 0 {
		goto d
	}
	jg = *(*int32)(unsafe.Add(a, uint32(o)))
	fE = jg - 1
	*(*int32)(unsafe.Add(a, uint32(o))) = fE
	if fE != 0 {
		goto d
	}
	if fD&128 != 0 {
		goto ai
	}
	m.StepsLeft = b - 1
	Fn4610(m, o)
	a = m.M
	b = m.StepsLeft
	jh = m.ExcPending
	if jh != 0 {
		goto a
	}
	goto d
p:
	K = *(*int32)(unsafe.Add(a, uint32(d)+56))
	s = *(*int32)(unsafe.Add(a, uint32(d)+52))
	ci = int64(*(*int32)(unsafe.Add(a, uint32(d)+60)))
	t = *(*int32)(unsafe.Add(a, uint32(d)+48))
	u = *(*int32)(unsafe.Add(a, uint32(d)+44))
	di = int32(*(*uint8)(unsafe.Add(a, uint32(d)+43)))
	hc = int32(*(*uint8)(unsafe.Add(a, uint32(d)+42)))
	dj = 1
	dk = dg & dj
	dl = l2 ^ dj
	hd = m.G0
	c = hd - 96
	m.G0 = c
	dm = 0
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = dm
	fF = 0
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = fF
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = fF
	he = *(*int32)(unsafe.Add(a, uint32(K)+12))
	if he == dm {
		goto aj
	}
	L = K + 16
	m.StepsLeft = b - 1
	hg = Fn6139(m, L, 8570559)
	a = m.M
	b = m.StepsLeft
	dn = hg + L
	hh = int32(*(*uint8)(unsafe.Add(a, uint32(dn))))
	if hh != 0 {
		goto ak
	}
	do = 0
al:
	if do != 0 {
		goto am
	}
	if base.B2i32(s == 0)|dl != 0 {
		goto q
	}
	dp = s + 16
	m.StepsLeft = b - 1
	hj = Fn6139(m, dp, 8570560)
	a = m.M
	b = m.StepsLeft
	dq = hj + dp
	hk = int32(*(*uint8)(unsafe.Add(a, uint32(dq))))
	if hk != 0 {
		goto an
	}
	dr = 0
ao:
	if dr == 0 {
		goto q
	}
	m.StepsLeft = b - 1
	Fn2810(m, 2, 8566512, 0)
	a = m.M
	b = m.StepsLeft
	hl = m.ExcPending
	if hl != 0 {
		goto a
	}
	n = -1
b:
	m.G0 = c + 96
	if n != 0 {
		goto ap
	}
	fy = 3
aq:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = fy
	if dh != 0 {
		goto d
	}
	o = r
	goto j
i:
	r = g
	dg = g
	dh = 1
	goto p
Z:
	cj = 1
	m.StepsLeft = b - 1
	Fn2806(m, cj, 7)
	a = m.M
	b = m.StepsLeft
	fJ = m.ExcPending
	if fJ == 0 {
		bg = cj
		bh = g
		bi = g
		bj = g
		goto o
	}
a:
	m.StepsLeft = b
	return
h:
	bd = bb
	be = bc
	bf = 4
	goto n
aa:
	fL = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = fL
	goto ab
ac:
	fP = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = fP
	goto ad
r:
	if p == 3 {
		goto e
	}
	ai = l0 + 96
	fX = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if fX == 6 {
		goto ar
	}
	cn = 4
	m.StepsLeft = b - 1
	fZ = Fn2829(m, ai, j+-16, cn)
	a = m.M
	b = m.StepsLeft
	f0 = m.ExcPending
	if f0 != 0 {
		goto a
	}
	if fZ != 0 {
		goto s
	}
	bg = 9
	bh = ai
	bi = 4
	bj = cn
	goto o
m:
	z = 0
	goto r
ae:
	fW = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = fW
	goto m
af:
	fT = *(*int32)(unsafe.Add(a, uint32(G)))
	z = fT
	goto r
e:
	if z == 0 {
		goto i
	}
	gb = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 4 <= uint32(gb) {
		goto as
	}
	gg = *(*int32)(unsafe.Add(a, uint32(z)+20))
	gh = *(*int32)(unsafe.Add(a, uint32(z)+16))
	cC = 0
	e = gh
	ao = gg
	h = g
	i = g
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ao == 0 {
		r = h
		dg = i
		dh = g
		goto p
	}
	gi = int32(*(*uint8)(unsafe.Add(a, uint32(z)+8)))
	if gi&4 != 0 {
		goto au
	}
	gj = *(*int32)(unsafe.Add(a, uint32(e)+20))
	f = gj
	cD = e + 24
av:
	gk = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if gk == 0 {
		k = h
		l = i
		goto c
	}
	if f == 0 {
		goto aw
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if cJ == 7 {
		goto ax
	}
	ay = cJ
ay:
	if ay == 4 {
		goto az
	}
	aE = ay
aA:
	if aE != 6 {
		I = aE
		goto k
	}
	H = f + 16
	cT = 8456565
	if H == cT {
		goto aB
	}
	aF = H
	aG = cT
	aH = 6
aC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aH == 0 {
		goto aD
	}
	aI = 1
	gA = int32(*(*uint8)(unsafe.Add(a, uint32(aG))))
	gB = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(gB)+uint32(_consts[6]))))
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(gA)+uint32(_consts[6]))))
	if cU == cV {
		aF = aF + aI
		aG = aG + aI
		aH = aH - aI
		goto aC
	}
	aJ = cU - cV
t:
	if aJ != 0 {
		goto aE
	}
	gC = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if gC != 6 {
		goto aF
	}
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	gD = int32(*(*uint8)(unsafe.Add(a, uint32(A)+4)))
	if gD&64 != 0 {
		aL = A
		goto u
	}
	gE = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = gE + 1
	aL = A
u:
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = aL
	k = h
	l = i
c:
	cC = f
	e = cD
	ao = ao - 1
	h = k
	i = l
	goto at
s:
	if uint32(p) < 5 {
		goto e
	}
	aj = l0 + 112
	f1 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if f1 == 6 {
		goto aG
	}
	co = 5
	m.StepsLeft = b - 1
	f3 = Fn2829(m, aj, j+-20, co)
	a = m.M
	b = m.StepsLeft
	f4 = m.ExcPending
	if f4 != 0 {
		goto a
	}
	if f3 == 0 {
		bb = aj
		bc = co
		goto h
	}
aH:
	if p == 5 {
		goto e
	}
	f5 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+136)))
	switch f5 - 2 {
	case 0:
		goto aI
	case 1:
		cp = 1
		goto v
	default:
	}
	cq = 6
	cr = l0 + 128
	m.StepsLeft = b - 1
	f6 = Fn2819(m, cr, j+-21, cq)
	a = m.M
	b = m.StepsLeft
	f7 = m.ExcPending
	if f7 != 0 {
		goto a
	}
	if f6 == 0 {
		cv = cr
		cw = cq
		goto aJ
	}
aK:
	if p != 7 {
		goto e
	}
	f8 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+152)))
	switch f8 - 2 {
	case 0:
		goto aL
	case 1:
		cs = 1
		goto w
	default:
	}
	ct = 7
	cu = l0 + 144
	m.StepsLeft = b - 1
	f9 = Fn2819(m, cu, j+-22, ct)
	a = m.M
	b = m.StepsLeft
	ga = m.ExcPending
	if ga != 0 {
		goto a
	}
	if f9 != 0 {
		goto e
	}
	cv = cu
	cw = ct
aJ:
	bd = cv
	be = cw
	bf = 2
	goto n
ar:
	fY = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = fY
	goto s
aG:
	f2 = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = f2
	goto aH
v:
	*(*uint8)(unsafe.Add(a, uint32(d)+43)) = uint8(cp)
	goto aK
aI:
	cp = 0
	goto v
w:
	*(*uint8)(unsafe.Add(a, uint32(d)+42)) = uint8(cs)
	goto e
aL:
	cs = 0
	goto w
as:
	ak = 0
	al = *(*int32)(unsafe.Add(a, _consts[19]))
	if al == ak {
		an = ak
		goto x
	}
	cx = *(*int32)(unsafe.Add(a, uint32(al)+12))
	gc = int32(*(*uint8)(unsafe.Add(a, uint32(cx))))
	if gc == 1 {
		cA = cx
		goto y
	}
	m.StepsLeft = b - 1
	am = Fn4095(m, al)
	a = m.M
	b = m.StepsLeft
	gd = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	switch gd - 1 {
	case 0:
		cA = am
		goto y
	case 1:
		goto aM
	default:
		an = ak
	}
x:
	cB = an
aN:
	*(*int32)(unsafe.Add(a, uint32(d))) = cB
	m.StepsLeft = b - 1
	Fn4554(m, 8393771, d)
	a = m.M
	b = m.StepsLeft
	gf = m.ExcPending
	if gf != 0 {
		goto a
	}
	goto d
y:
	ge = *(*int32)(unsafe.Add(a, uint32(cA)+8))
	an = ge + 16
	goto x
aM:
	cy = *(*int32)(unsafe.Add(a, uint32(am)+8))
	if cy != 0 {
		goto aO
	}
	cz = 8456567
aP:
	cB = cz
	goto aN
aO:
	cz = cy + 16
	goto aP
au:
	f = cC
	cD = e + 16
	goto av
aw:
	ap = 0
	aq = *(*int32)(unsafe.Add(a, _consts[19]))
	if aq == ap {
		as = ap
		goto z
	}
	cE = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	gl = int32(*(*uint8)(unsafe.Add(a, uint32(cE))))
	if gl == 1 {
		cH = cE
		goto A
	}
	m.StepsLeft = b - 1
	ar = Fn4095(m, aq)
	a = m.M
	b = m.StepsLeft
	gm = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	switch gm - 1 {
	case 0:
		cH = ar
		goto A
	case 1:
		goto aQ
	default:
		as = ap
	}
z:
	cI = as
aR:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = cI
	m.StepsLeft = b - 1
	Fn4555(m, 8411298, j+-48)
	a = m.M
	b = m.StepsLeft
	gp = m.ExcPending
	if gp != 0 {
		goto a
	}
	o = h
	goto j
A:
	gn = *(*int32)(unsafe.Add(a, uint32(cH)+8))
	as = gn + 16
	goto z
aQ:
	cF = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	if cF != 0 {
		goto aS
	}
	cG = 8456567
aT:
	cI = cG
	goto aR
aS:
	cG = cF + 16
	goto aT
ax:
	cK = f + 16
	cL = 8423074
	if cK == cL {
		goto aU
	}
	at = cK
	au = cL
	av = 7
aV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if av == 0 {
		goto aW
	}
	aw = 1
	gq = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	gr = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(gr)+uint32(_consts[6]))))
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(gq)+uint32(_consts[6]))))
	if cM == cN {
		at = at + aw
		au = au + aw
		av = av - aw
		goto aV
	}
	ax = cM - cN
B:
	if ax == 0 {
		goto aX
	}
	gw = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ay = gw
	goto ay
aU:
	ax = 0
	goto B
aW:
	ax = 0
	goto B
aX:
	gs = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if gs == 4 {
		goto aY
	}
	m.StepsLeft = b - 1
	gu = Fn4350(m, e, 0)
	a = m.M
	b = m.StepsLeft
	gv = m.ExcPending
	if gv != 0 {
		goto a
	}
	cO = gu
aZ:
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = cO
	k = h
	l = i
	goto c
aY:
	gt = *(*int32)(unsafe.Add(a, uint32(e)))
	cO = gt
	goto aZ
k:
	if I != 8 {
		a1 = I
		goto C
	}
	J = f + 16
	c0 = 8391525
	if J == c0 {
		goto a0
	}
	aR = J
	aS = c0
	aT = 8
a1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aT == 0 {
		goto a2
	}
	aU = 1
	gR = int32(*(*uint8)(unsafe.Add(a, uint32(aS))))
	gS = int32(*(*uint8)(unsafe.Add(a, uint32(aR))))
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(gS)+uint32(_consts[6]))))
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(gR)+uint32(_consts[6]))))
	if c1 == c2 {
		aR = aR + aU
		aS = aS + aU
		aT = aT - aU
		goto a1
	}
	aV = c1 - c2
D:
	if aV == 0 {
		goto a3
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if c3 != 8 {
		a1 = c3
		goto C
	}
	c4 = 8480436
	if J == c4 {
		goto a4
	}
	aW = J
	aX = c4
	aY = 8
a5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aY == 0 {
		goto a6
	}
	aZ = 1
	gV = int32(*(*uint8)(unsafe.Add(a, uint32(aX))))
	gW = int32(*(*uint8)(unsafe.Add(a, uint32(aW))))
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(gW)+uint32(_consts[6]))))
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(gV)+uint32(_consts[6]))))
	if c5 == c6 {
		aW = aW + aZ
		aX = aX + aZ
		aY = aY - aZ
		goto a5
	}
	a0 = c5 - c6
E:
	if a0 == 0 {
		goto a7
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	a1 = g0
C:
	if a1 != 11 {
		goto F
	}
	c7 = f + 16
	c8 = 8506564
	if c7 == c8 {
		goto a8
	}
	a2 = c7
	a3 = c8
	a4 = 11
a9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if a4 == 0 {
		goto ba
	}
	a5 = 1
	g1 = int32(*(*uint8)(unsafe.Add(a, uint32(a3))))
	g2 = int32(*(*uint8)(unsafe.Add(a, uint32(a2))))
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(g2)+uint32(_consts[6]))))
	da = int32(*(*uint8)(unsafe.Add(a, uint32(g1)+uint32(_consts[6]))))
	if c9 == da {
		a2 = a2 + a5
		a3 = a3 + a5
		a4 = a4 - a5
		goto a9
	}
	a6 = c9 - da
G:
	if a6 != 0 {
		goto F
	}
	m.StepsLeft = b - 1
	g3 = Fn4375(m, e)
	a = m.M
	b = m.StepsLeft
	g4 = m.ExcPending
	if g4 != 0 {
		goto a
	}
	k = h
	l = g3
	goto c
aE:
	cW = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if cW != 6 {
		I = cW
		goto k
	}
	cX = 8482496
	if H == cX {
		goto bb
	}
	aM = H
	aN = cX
	aO = 6
bc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aO == 0 {
		goto bd
	}
	aP = 1
	gM = int32(*(*uint8)(unsafe.Add(a, uint32(aN))))
	gN = int32(*(*uint8)(unsafe.Add(a, uint32(aM))))
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(gN)+uint32(_consts[6]))))
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(gM)+uint32(_consts[6]))))
	if cY == cZ {
		aM = aM + aP
		aN = aN + aP
		aO = aO - aP
		goto bc
	}
	aQ = cY - cZ
H:
	if aQ == 0 {
		goto be
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(f)+12))
	I = gQ
	goto k
aF:
	m.StepsLeft = b - 1
	gK = Fn4361(m, e)
	a = m.M
	b = m.StepsLeft
	gL = m.ExcPending
	if gL != 0 {
		goto a
	}
	aL = gK
	goto u
bf:
	gF = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if gF == 6 {
		goto bg
	}
	m.StepsLeft = b - 1
	gI = Fn4361(m, e)
	a = m.M
	b = m.StepsLeft
	gJ = m.ExcPending
	if gJ != 0 {
		goto a
	}
	aK = gI
I:
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = aK
	k = h
	l = i
	goto c
az:
	cP = f + 16
	cQ = 8469532
	if cP == cQ {
		goto bh
	}
	az = cP
	aA = cQ
	aB = 4
bi:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aB == 0 {
		goto bj
	}
	aC = 1
	gx = int32(*(*uint8)(unsafe.Add(a, uint32(aA))))
	gy = int32(*(*uint8)(unsafe.Add(a, uint32(az))))
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(gy)+uint32(_consts[6]))))
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(gx)+uint32(_consts[6]))))
	if cR == cS {
		az = az + aC
		aA = aA + aC
		aB = aB - aC
		goto bi
	}
	aD = cR - cS
J:
	if aD == 0 {
		goto bf
	}
	gz = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aE = gz
	goto aA
bh:
	aD = 0
	goto J
bj:
	aD = 0
	goto J
aB:
	aJ = 0
	goto t
aD:
	aJ = 0
	goto t
bg:
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	gG = int32(*(*uint8)(unsafe.Add(a, uint32(B)+4)))
	if gG&64 != 0 {
		aK = B
		goto I
	}
	gH = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B))) = gH + 1
	aK = B
	goto I
bb:
	aQ = 0
	goto H
bd:
	aQ = 0
	goto H
be:
	m.StepsLeft = b - 1
	gO = Fn4375(m, e)
	a = m.M
	b = m.StepsLeft
	gP = m.ExcPending
	if gP != 0 {
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(d)+43)) = uint8(gO)
	k = h
	l = i
	goto c
bk:
	m.StepsLeft = b - 1
	g9 = Fn4361(m, e)
	a = m.M
	b = m.StepsLeft
	ha = m.ExcPending
	if ha != 0 {
		goto a
	}
	k = g9
	l = i
	goto c
a0:
	aV = 0
	goto D
a2:
	aV = 0
	goto D
a3:
	m.StepsLeft = b - 1
	gT = Fn4375(m, e)
	a = m.M
	b = m.StepsLeft
	gU = m.ExcPending
	if gU != 0 {
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(d)+42)) = uint8(gT)
	k = h
	l = i
	goto c
a4:
	a0 = 0
	goto E
a6:
	a0 = 0
	goto E
a7:
	gX = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if gX != 6 {
		goto bk
	}
	C = *(*int32)(unsafe.Add(a, uint32(e)))
	gY = int32(*(*uint8)(unsafe.Add(a, uint32(C)+4)))
	if gY&64 != 0 {
		k = C
		l = i
		goto c
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(C))) = gZ + 1
	k = C
	l = i
	goto c
F:
	a7 = 0
	a8 = *(*int32)(unsafe.Add(a, _consts[19]))
	if a8 == a7 {
		ba = a7
		goto K
	}
	db = *(*int32)(unsafe.Add(a, uint32(a8)+12))
	g5 = int32(*(*uint8)(unsafe.Add(a, uint32(db))))
	if g5 == 1 {
		de = db
		goto L
	}
	m.StepsLeft = b - 1
	a9 = Fn4095(m, a8)
	a = m.M
	b = m.StepsLeft
	g6 = int32(*(*uint8)(unsafe.Add(a, uint32(a9))))
	switch g6 - 1 {
	case 0:
		de = a9
		goto L
	case 1:
		goto bl
	default:
		ba = a7
	}
K:
	df = ba
bm:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = df
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = f + 16
	m.StepsLeft = b - 1
	Fn4555(m, 8499020, j+-32)
	a = m.M
	b = m.StepsLeft
	g8 = m.ExcPending
	if g8 != 0 {
		goto a
	}
	o = h
	goto j
a8:
	a6 = 0
	goto G
ba:
	a6 = 0
	goto G
L:
	g7 = *(*int32)(unsafe.Add(a, uint32(de)+8))
	ba = g7 + 16
	goto K
bl:
	dc = *(*int32)(unsafe.Add(a, uint32(a9)+8))
	if dc != 0 {
		goto bn
	}
	dd = 8456567
bo:
	df = dd
	goto bm
bn:
	dd = dc + 16
	goto bo
aj:
	m.StepsLeft = b - 1
	Fn2813(m, 1)
	a = m.M
	b = m.StepsLeft
	hf = m.ExcPending
	if hf != 0 {
		goto a
	}
	n = -1
	goto b
ak:
	do = dn
	goto al
am:
	m.StepsLeft = b - 1
	Fn2810(m, 1, 8566578, 0)
	a = m.M
	b = m.StepsLeft
	hi = m.ExcPending
	if hi != 0 {
		goto a
	}
	n = -1
	goto b
q:
	if t == 0 {
		goto M
	}
	ds = t + 16
	m.StepsLeft = b - 1
	hm = Fn6139(m, ds, 8570560)
	a = m.M
	b = m.StepsLeft
	dt = hm + ds
	hn = int32(*(*uint8)(unsafe.Add(a, uint32(dt))))
	if hn != 0 {
		goto bp
	}
	du = 0
bq:
	if du == 0 {
		goto M
	}
	bk = 0
	bl = *(*int32)(unsafe.Add(a, _consts[19]))
	if bl == bk {
		bn = bk
		goto N
	}
	dv = *(*int32)(unsafe.Add(a, uint32(bl)+12))
	ho = int32(*(*uint8)(unsafe.Add(a, uint32(dv))))
	if ho == 1 {
		dy = dv
		goto O
	}
	m.StepsLeft = b - 1
	bm = Fn4095(m, bl)
	a = m.M
	b = m.StepsLeft
	hp = int32(*(*uint8)(unsafe.Add(a, uint32(bm))))
	switch hp - 1 {
	case 0:
		dy = bm
		goto O
	case 1:
		goto br
	default:
		bn = bk
	}
N:
	dz = bn
bs:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = dz
	m.StepsLeft = b - 1
	Fn4555(m, 8566492, c+32)
	a = m.M
	b = m.StepsLeft
	hr = m.ExcPending
	if hr != 0 {
		goto a
	}
	n = -1
	goto b
an:
	dr = dq
	goto ao
M:
	if u == 0 {
		goto P
	}
	dA = u + 16
	m.StepsLeft = b - 1
	hs = Fn6139(m, dA, 8570560)
	a = m.M
	b = m.StepsLeft
	dB = hs + dA
	ht = int32(*(*uint8)(unsafe.Add(a, uint32(dB))))
	if ht != 0 {
		goto bt
	}
	dC = 0
bu:
	if dC == 0 {
		goto P
	}
	bo = 0
	bp = *(*int32)(unsafe.Add(a, _consts[19]))
	if bp == bo {
		br = bo
		goto Q
	}
	dD = *(*int32)(unsafe.Add(a, uint32(bp)+12))
	hu = int32(*(*uint8)(unsafe.Add(a, uint32(dD))))
	if hu == 1 {
		dG = dD
		goto R
	}
	m.StepsLeft = b - 1
	bq = Fn4095(m, bp)
	a = m.M
	b = m.StepsLeft
	hv = int32(*(*uint8)(unsafe.Add(a, uint32(bq))))
	switch hv - 1 {
	case 0:
		dG = bq
		goto R
	case 1:
		goto bv
	default:
		br = bo
	}
Q:
	dH = br
bw:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = dH
	m.StepsLeft = b - 1
	Fn4555(m, 8566404, c+16)
	a = m.M
	b = m.StepsLeft
	hx = m.ExcPending
	if hx != 0 {
		goto a
	}
	n = -1
	goto b
bp:
	du = dt
	goto bq
O:
	hq = *(*int32)(unsafe.Add(a, uint32(dy)+8))
	bn = hq + 16
	goto N
br:
	dw = *(*int32)(unsafe.Add(a, uint32(bm)+8))
	if dw != 0 {
		goto bx
	}
	dx = 8456567
by:
	dz = dx
	goto bs
bx:
	dx = dw + 16
	goto by
P:
	dI = 0
	if di|base.B2i32(dk == dI) == dI {
		goto bz
	}
	if s != 0 {
		goto bA
	}
bB:
	dO = 12
	dP = c + 40
	m.StepsLeft = b - 1
	Fn4634(m, dP, dO)
	a = m.M
	b = m.StepsLeft
	hD = m.ExcPending
	if hD != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)+40))
	hE = *(*int32)(unsafe.Add(a, uint32(N)+12))
	dQ = 12
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = dQ
	dR = N + hE
	hF = *(*int32)(unsafe.Add(a, _consts[20]))
	*(*int32)(unsafe.Add(a, uint32(dR)+24)) = hF
	hG = *(*int32)(unsafe.Add(a, uint32(c)+44))
	ji = *(*int64)(unsafe.Add(a, _consts[21]))
	*(*int64)(unsafe.Add(a, uint32(dR)+16)) = ji
	O = *(*int32)(unsafe.Add(a, uint32(K)+12))
	P = O + dQ
	if uint32(hG) <= uint32(P) {
		goto bC
	}
	dT = N
	dU = dO
bD:
	if O != 0 {
		goto bE
	}
bF:
	dV = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(dV)+12)) = P
	bw = O + 70
	hJ = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if uint32(hJ) <= uint32(bw) {
		goto bG
	}
	bx = dV
	dX = P
bH:
	base.MemoryCopy(m, bx+dX+16, int32(8554815), int32(58))
	*(*int32)(unsafe.Add(a, uint32(bx)+12)) = bw
S:
	if t == 0 {
		goto T
	}
	ix = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if ix == 0 {
		goto T
	}
	bU = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if bU == 0 {
		goto bI
	}
	eL = *(*int32)(unsafe.Add(a, uint32(bU)+12))
	bV = eL + 7
	iy = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if uint32(bV) < uint32(iy) {
		Y = bV
		eN = bU
		eO = eL
		goto bJ
	}
	bW = bV
bK:
	m.StepsLeft = b - 1
	Fn4634(m, c+40, bW)
	a = m.M
	b = m.StepsLeft
	iz = m.ExcPending
	if iz != 0 {
		goto a
	}
	eM = *(*int32)(unsafe.Add(a, uint32(c)+40))
	iA = *(*int32)(unsafe.Add(a, uint32(eM)+12))
	Y = bW
	eN = eM
	eO = iA
bJ:
	eP = eN + eO
	iB = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, uint32(eP)+19)) = iB
	iC = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, uint32(eP)+16)) = iC
	eQ = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(eQ)+12)) = Y
	bX = *(*int32)(unsafe.Add(a, uint32(t)+12))
	bY = bX + Y
	iD = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if uint32(iD) <= uint32(bY) {
		goto bL
	}
	eS = Y
	eT = eQ
bM:
	if bX != 0 {
		goto bN
	}
bO:
	iG = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(iG)+12)) = bY
T:
	if u == 0 {
		goto U
	}
	iH = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if iH == 0 {
		goto U
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if bZ == 0 {
		goto bP
	}
	eV = *(*int32)(unsafe.Add(a, uint32(bZ)+12))
	b0 = eV + 9
	eW = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if uint32(b0) < uint32(eW) {
		Z = bZ
		aa = b0
		eY = eW
		eZ = eV
		goto bQ
	}
	b1 = b0
bR:
	m.StepsLeft = b - 1
	Fn4634(m, c+40, b1)
	a = m.M
	b = m.StepsLeft
	iI = m.ExcPending
	if iI != 0 {
		goto a
	}
	eX = *(*int32)(unsafe.Add(a, uint32(c)+40))
	iJ = *(*int32)(unsafe.Add(a, uint32(eX)+12))
	iK = *(*int32)(unsafe.Add(a, uint32(c)+44))
	Z = eX
	aa = b1
	eY = iK
	eZ = iJ
bQ:
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = aa
	e0 = Z + eZ
	iL = int32(*(*uint8)(unsafe.Add(a, _consts[24])))
	*(*uint8)(unsafe.Add(a, uint32(e0)+24)) = uint8(iL)
	jo = *(*int64)(unsafe.Add(a, _consts[25]))
	*(*int64)(unsafe.Add(a, uint32(e0)+16)) = jo
	b2 = *(*int32)(unsafe.Add(a, uint32(u)+12))
	b3 = b2 + aa
	if uint32(eY) <= uint32(b3) {
		goto bS
	}
	e2 = Z
	e3 = aa
bT:
	if b2 != 0 {
		goto bU
	}
bV:
	iO = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(iO)+12)) = b3
U:
	if di != 0 {
		goto bW
	}
bX:
	if hc != 0 {
		goto bY
	}
bZ:
	if r == 0 {
		goto b0
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)+40))
	iY = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if iY == 0 {
		q = ab
		goto V
	}
	if ab == 0 {
		goto b1
	}
	ff = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	cb = ff + 11
	fg = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if uint32(cb) < uint32(fg) {
		ac = ab
		ad = cb
		fi = fg
		fj = ff
		goto b2
	}
	cc = cb
b3:
	m.StepsLeft = b - 1
	Fn4634(m, c+40, cc)
	a = m.M
	b = m.StepsLeft
	iZ = m.ExcPending
	if iZ != 0 {
		goto a
	}
	fh = *(*int32)(unsafe.Add(a, uint32(c)+40))
	i0 = *(*int32)(unsafe.Add(a, uint32(fh)+12))
	i1 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	ac = fh
	ad = cc
	fi = i1
	fj = i0
b2:
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = ad
	fk = ac + fj
	i2 = *(*int32)(unsafe.Add(a, _consts[26]))
	*(*int32)(unsafe.Add(a, uint32(fk)+23)) = i2
	jq = *(*int64)(unsafe.Add(a, _consts[27]))
	*(*int64)(unsafe.Add(a, uint32(fk)+16)) = jq
	cd = *(*int32)(unsafe.Add(a, uint32(r)+12))
	ce = cd + ad
	if uint32(fi) <= uint32(ce) {
		goto b4
	}
	fm = ac
	fn = ad
b5:
	if cd != 0 {
		goto b6
	}
b7:
	fp = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(fp)+12)) = ce
	q = fp
V:
	if dk == 0 {
		goto b8
	}
	if q == 0 {
		goto b9
	}
	fq = *(*int32)(unsafe.Add(a, uint32(q)+12))
	cf = fq + 13
	i6 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if uint32(cf) < uint32(i6) {
		ae = q
		ch = cf
		fs = fq
		goto ca
	}
	cg = cf
cb:
	m.StepsLeft = b - 1
	Fn4634(m, c+40, cg)
	a = m.M
	b = m.StepsLeft
	i7 = m.ExcPending
	if i7 != 0 {
		goto a
	}
	fr = *(*int32)(unsafe.Add(a, uint32(c)+40))
	i8 = *(*int32)(unsafe.Add(a, uint32(fr)+12))
	ae = fr
	ch = cg
	fs = i8
ca:
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = ch
	ft = ae + fs
	jr = *(*int64)(unsafe.Add(a, _consts[28]))
	*(*int64)(unsafe.Add(a, uint32(ft)+21)) = jr
	js = *(*int64)(unsafe.Add(a, _consts[29]))
	*(*int64)(unsafe.Add(a, uint32(ft)+16)) = js
	fu = ae
	fv = ch
cc:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = fv
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = fu + 16
	m.StepsLeft = b - 1
	af = Fn2276(m, 1, c+48)
	a = m.M
	b = m.StepsLeft
	i9 = m.ExcPending
	if i9 != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)+40))
	fw = *(*int32)(unsafe.Add(a, uint32(F)+4))
	if fw&64 != 0 {
		n = af
		goto b
	}
	ja = *(*int32)(unsafe.Add(a, uint32(F)))
	fx = ja - 1
	*(*int32)(unsafe.Add(a, uint32(F))) = fx
	if fx != 0 {
		n = af
		goto b
	}
	if fw&128 != 0 {
		goto cd
	}
	m.StepsLeft = b - 1
	Fn4610(m, F)
	a = m.M
	b = m.StepsLeft
	jb = m.ExcPending
	if jb != 0 {
		goto a
	}
	n = af
	goto b
bt:
	dC = dB
	goto bu
R:
	hw = *(*int32)(unsafe.Add(a, uint32(dG)+8))
	br = hw + 16
	goto Q
bv:
	dE = *(*int32)(unsafe.Add(a, uint32(bq)+8))
	if dE != 0 {
		goto ce
	}
	dF = 8456567
cf:
	dH = dF
	goto bw
ce:
	dF = dE + 16
	goto cf
bz:
	bs = 0
	bt = *(*int32)(unsafe.Add(a, _consts[19]))
	if bt == bs {
		bv = bs
		goto W
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(bt)+12))
	hy = int32(*(*uint8)(unsafe.Add(a, uint32(dJ))))
	if hy == 1 {
		dM = dJ
		goto X
	}
	m.StepsLeft = b - 1
	bu = Fn4095(m, bt)
	a = m.M
	b = m.StepsLeft
	hz = int32(*(*uint8)(unsafe.Add(a, uint32(bu))))
	switch hz - 1 {
	case 0:
		dM = bu
		goto X
	case 1:
		goto cg
	default:
		bv = bs
	}
W:
	dN = bv
ch:
	*(*int32)(unsafe.Add(a, uint32(c))) = dN
	m.StepsLeft = b - 1
	Fn4555(m, 8451426, c)
	a = m.M
	b = m.StepsLeft
	hB = m.ExcPending
	if hB != 0 {
		goto a
	}
	n = -1
	goto b
X:
	hA = *(*int32)(unsafe.Add(a, uint32(dM)+8))
	bv = hA + 16
	goto W
cg:
	dK = *(*int32)(unsafe.Add(a, uint32(bu)+8))
	if dK != 0 {
		goto ci
	}
	dL = 8456567
cj:
	dN = dL
	goto ch
ci:
	dL = dK + 16
	goto cj
ck:
	dY = 12
	dZ = c + 40
	m.StepsLeft = b - 1
	Fn4634(m, dZ, dY)
	a = m.M
	b = m.StepsLeft
	hM = m.ExcPending
	if hM != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)+40))
	hN = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	d0 = 12
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = d0
	d1 = Q + hN
	hO = *(*int32)(unsafe.Add(a, _consts[20]))
	*(*int32)(unsafe.Add(a, uint32(d1)+24)) = hO
	hP = *(*int32)(unsafe.Add(a, uint32(c)+44))
	jj = *(*int64)(unsafe.Add(a, _consts[21]))
	*(*int64)(unsafe.Add(a, uint32(d1)+16)) = jj
	R = *(*int32)(unsafe.Add(a, uint32(K)+12))
	by = R + d0
	if uint32(hP) <= uint32(by) {
		goto cl
	}
	d3 = Q
	d4 = dY
cm:
	if R != 0 {
		goto cn
	}
co:
	d5 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(d5)+12)) = by
	v = R + 13
	hS = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if uint32(hS) <= uint32(v) {
		goto cp
	}
	d6 = d5
cq:
	hV = 61
	*(*uint8)(unsafe.Add(a, uint32(v+d6+15))) = uint8(hV)
	d7 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(d7)+12)) = v
	d8 = s + 16
	S = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if dl != 0 {
		goto cr
	}
	bC = v + S
	h4 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if uint32(h4) <= uint32(bC) {
		goto cs
	}
	eh = v
	ei = d7
ct:
	if S != 0 {
		goto cu
	}
cv:
	h7 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(h7)+12)) = bC
l:
	if ci <= 0 {
		goto S
	}
	bD = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if bD == 0 {
		goto cw
	}
	ej = *(*int32)(unsafe.Add(a, uint32(bD)+12))
	bE = ej + 10
	h8 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if uint32(bE) < uint32(h8) {
		bG = bD
		el = bE
		em = ej
		goto cx
	}
	bF = bE
cy:
	m.StepsLeft = b - 1
	Fn4634(m, c+40, bF)
	a = m.M
	b = m.StepsLeft
	h9 = m.ExcPending
	if h9 != 0 {
		goto a
	}
	ek = *(*int32)(unsafe.Add(a, uint32(c)+40))
	ia = *(*int32)(unsafe.Add(a, uint32(ek)+12))
	bG = ek
	el = bF
	em = ia
cx:
	*(*int32)(unsafe.Add(a, uint32(bG)+12)) = el
	en = bG + em
	ib = int32(*(*uint16)(unsafe.Add(a, _consts[30])))
	*(*uint16)(unsafe.Add(a, uint32(en)+24)) = uint16(ib)
	jk = *(*int64)(unsafe.Add(a, _consts[31]))
	*(*int64)(unsafe.Add(a, uint32(en)+16)) = jk
	m.StepsLeft = b - 1
	D = Fn676(m, 8520123, 21, ci, 0)
	a = m.M
	b = m.StepsLeft
	ic = m.ExcPending
	if ic != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(D)+12))
	bH = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if bH != 0 {
		goto cz
	}
	bJ = U
cA:
	m.StepsLeft = b - 1
	Fn4634(m, c+40, bJ)
	a = m.M
	b = m.StepsLeft
	ie = m.ExcPending
	if ie != 0 {
		goto a
	}
	ep = *(*int32)(unsafe.Add(a, uint32(c)+40))
	ig = *(*int32)(unsafe.Add(a, uint32(ep)+12))
	eq = bJ
	er = ep
	es = ig
cB:
	if U != 0 {
		goto cC
	}
cD:
	ih = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(ih)+12)) = eq
	eu = *(*int32)(unsafe.Add(a, uint32(D)+4))
	if eu&64 != 0 {
		goto Y
	}
	if eu&128 != 0 {
		goto cE
	}
	m.StepsLeft = b - 1
	Fn4610(m, D)
	a = m.M
	b = m.StepsLeft
	ii = m.ExcPending
	if ii != 0 {
		goto a
	}
Y:
	ij = m.G0
	V = ij - 16
	m.G0 = V
	m.StepsLeft = b - 1
	ik = Fn5974(m, V)
	a = m.M
	b = m.StepsLeft
	if ik != 0 {
		goto cF
	}
	jm = *(*int64)(unsafe.Add(a, uint32(V)))
	fG = jm
cG:
	m.G0 = V + 16
	fH = base.F64_convert_i64_s(ci - fG)
	if base.F64_lt(fH, float64(0)) != 0 {
		goto cH
	}
	fI = fH
cI:
	bK = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if bK == 0 {
		goto cJ
	}
	ev = *(*int32)(unsafe.Add(a, uint32(bK)+12))
	bL = ev + 10
	il = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if uint32(bL) < uint32(il) {
		ex = bL
		ey = ev
		E = bK
		goto cK
	}
	bM = bL
cL:
	m.StepsLeft = b - 1
	Fn4634(m, c+40, bM)
	a = m.M
	b = m.StepsLeft
	im = m.ExcPending
	if im != 0 {
		goto a
	}
	ew = *(*int32)(unsafe.Add(a, uint32(c)+40))
	in = *(*int32)(unsafe.Add(a, uint32(ew)+12))
	ex = bM
	ey = in
	E = ew
cK:
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = ex
	ez = ey + E
	io = int32(*(*uint16)(unsafe.Add(a, _consts[32])))
	*(*uint16)(unsafe.Add(a, uint32(ez)+24)) = uint16(io)
	jn = *(*int64)(unsafe.Add(a, _consts[33]))
	*(*int64)(unsafe.Add(a, uint32(ez)+16)) = jn
	eA = c + 95
	bN = base.I32_trunc_sat_f64_s(fI)
	if bN < 0 {
		goto cM
	}
	ir = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+95)) = uint8(ir)
	X = bN
	eE = eA
cN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bQ = eE - 1
	eF = 10
	eG = base.I32_div_u_s(X, eF)
	is = X - eG*eF | 48
	*(*uint8)(unsafe.Add(a, uint32(bQ))) = uint8(is)
	if 9 < uint32(X) {
		X = eG
		eE = bQ
		goto cN
	}
	bR = bQ
cO:
	bS = eA - bR
	eH = *(*int32)(unsafe.Add(a, uint32(E)+12))
	bT = bS + eH
	it = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if uint32(it) <= uint32(bT) {
		goto cP
	}
	eJ = eH
	eK = E
cQ:
	if bS != 0 {
		goto cR
	}
cS:
	iw = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(iw)+12)) = bT
	goto S
bA:
	hC = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if hC != 0 {
		goto ck
	}
	goto bB
bC:
	m.StepsLeft = b - 1
	Fn4634(m, dP, P)
	a = m.M
	b = m.StepsLeft
	hH = m.ExcPending
	if hH != 0 {
		goto a
	}
	dS = *(*int32)(unsafe.Add(a, uint32(c)+40))
	hI = *(*int32)(unsafe.Add(a, uint32(dS)+12))
	dT = dS
	dU = hI
	goto bD
bE:
	base.MemoryCopy(m, dT+dU+16, L, O)
	goto bF
bG:
	m.StepsLeft = b - 1
	Fn4634(m, c+40, bw)
	a = m.M
	b = m.StepsLeft
	hK = m.ExcPending
	if hK != 0 {
		goto a
	}
	dW = *(*int32)(unsafe.Add(a, uint32(c)+40))
	hL = *(*int32)(unsafe.Add(a, uint32(dW)+12))
	bx = dW
	dX = hL
	goto bH
cl:
	m.StepsLeft = b - 1
	Fn4634(m, dZ, by)
	a = m.M
	b = m.StepsLeft
	hQ = m.ExcPending
	if hQ != 0 {
		goto a
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	hR = *(*int32)(unsafe.Add(a, uint32(d2)+12))
	d3 = d2
	d4 = hR
	goto cm
cn:
	base.MemoryCopy(m, d3+d4+16, L, R)
	goto co
cp:
	m.StepsLeft = b - 1
	Fn4634(m, c+40, v)
	a = m.M
	b = m.StepsLeft
	hT = m.ExcPending
	if hT != 0 {
		goto a
	}
	hU = *(*int32)(unsafe.Add(a, uint32(c)+40))
	d6 = hU
	goto cq
cr:
	m.StepsLeft = b - 1
	w = Fn199(m, d8, S)
	a = m.M
	b = m.StepsLeft
	hW = m.ExcPending
	if hW != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(w)+12))
	bz = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if bz != 0 {
		goto cT
	}
	bB = T
cU:
	m.StepsLeft = b - 1
	Fn4634(m, c+40, bB)
	a = m.M
	b = m.StepsLeft
	hY = m.ExcPending
	if hY != 0 {
		goto a
	}
	ea = *(*int32)(unsafe.Add(a, uint32(c)+40))
	hZ = *(*int32)(unsafe.Add(a, uint32(ea)+12))
	eb = ea
	ec = bB
	ed = hZ
cV:
	if T != 0 {
		goto cW
	}
cX:
	h0 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(h0)+12)) = ec
	h1 = int32(*(*uint8)(unsafe.Add(a, uint32(w)+4)))
	if h1&64 != 0 {
		goto l
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(w)))
	ef = h2 - 1
	*(*int32)(unsafe.Add(a, uint32(w))) = ef
	if ef != 0 {
		goto l
	}
	m.StepsLeft = b - 1
	Fn4610(m, w)
	a = m.M
	b = m.StepsLeft
	h3 = m.ExcPending
	if h3 != 0 {
		goto a
	}
	goto l
cT:
	d9 = *(*int32)(unsafe.Add(a, uint32(bz)+12))
	bA = d9 + T
	hX = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if uint32(bA) < uint32(hX) {
		eb = bz
		ec = bA
		ed = d9
		goto cV
	}
	bB = bA
	goto cU
cW:
	ee = 16
	base.MemoryCopy(m, eb+ed+ee, w+ee, T)
	goto cX
cs:
	m.StepsLeft = b - 1
	Fn4634(m, c+40, bC)
	a = m.M
	b = m.StepsLeft
	h5 = m.ExcPending
	if h5 != 0 {
		goto a
	}
	eg = *(*int32)(unsafe.Add(a, uint32(c)+40))
	h6 = *(*int32)(unsafe.Add(a, uint32(eg)+12))
	eh = h6
	ei = eg
	goto ct
cu:
	base.MemoryCopy(m, eh+ei+16, d8, S)
	goto cv
cw:
	bF = 10
	goto cy
cz:
	eo = *(*int32)(unsafe.Add(a, uint32(bH)+12))
	bI = eo + U
	id = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if uint32(bI) < uint32(id) {
		eq = bI
		er = bH
		es = eo
		goto cB
	}
	bJ = bI
	goto cA
cC:
	et = 16
	base.MemoryCopy(m, er+es+et, D+et, U)
	goto cD
cE:
	m.StepsLeft = b - 1
	Fn6156(m, D)
	a = m.M
	b = m.StepsLeft
	goto Y
cF:
	m.StepsLeft = b - 1
	jl = Fn5978(m, 0)
	a = m.M
	b = m.StepsLeft
	fG = jl
	goto cG
cH:
	fI = float64(0)
	goto cI
cJ:
	bM = 10
	goto cL
cM:
	eB = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+95)) = uint8(eB)
	W = eB - bN
	bO = c + 94
cY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eC = 10
	eD = base.I32_div_u_s(W, eC)
	ip = W - eD*eC | 48
	*(*uint8)(unsafe.Add(a, uint32(bO))) = uint8(ip)
	bP = bO - 1
	if 9 < uint32(W) {
		W = eD
		bO = bP
		goto cY
	}
	iq = 45
	*(*uint8)(unsafe.Add(a, uint32(bP))) = uint8(iq)
	bR = bP
	goto cO
cP:
	m.StepsLeft = b - 1
	Fn4634(m, c+40, bT)
	a = m.M
	b = m.StepsLeft
	iu = m.ExcPending
	if iu != 0 {
		goto a
	}
	eI = *(*int32)(unsafe.Add(a, uint32(c)+40))
	iv = *(*int32)(unsafe.Add(a, uint32(eI)+12))
	eJ = iv
	eK = eI
	goto cQ
cR:
	base.MemoryCopy(m, eJ+eK+16, bR, bS)
	goto cS
bI:
	bW = 7
	goto bK
bL:
	m.StepsLeft = b - 1
	Fn4634(m, c+40, bY)
	a = m.M
	b = m.StepsLeft
	iE = m.ExcPending
	if iE != 0 {
		goto a
	}
	eR = *(*int32)(unsafe.Add(a, uint32(c)+40))
	iF = *(*int32)(unsafe.Add(a, uint32(eR)+12))
	eS = iF
	eT = eR
	goto bM
bN:
	eU = 16
	base.MemoryCopy(m, eS+eT+eU, t+eU, bX)
	goto bO
bP:
	b1 = 9
	goto bR
bS:
	m.StepsLeft = b - 1
	Fn4634(m, c+40, b3)
	a = m.M
	b = m.StepsLeft
	iM = m.ExcPending
	if iM != 0 {
		goto a
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	iN = *(*int32)(unsafe.Add(a, uint32(e1)+12))
	e2 = e1
	e3 = iN
	goto bT
bU:
	e4 = 16
	base.MemoryCopy(m, e2+e3+e4, u+e4, b2)
	goto bV
bW:
	b4 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if b4 == 0 {
		goto cZ
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(b4)+12))
	b5 = e5 + 8
	iP = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if uint32(b5) < uint32(iP) {
		e7 = b4
		e8 = b5
		e9 = e5
		goto c0
	}
	b6 = b5
c1:
	m.StepsLeft = b - 1
	Fn4634(m, c+40, b6)
	a = m.M
	b = m.StepsLeft
	iQ = m.ExcPending
	if iQ != 0 {
		goto a
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	iR = *(*int32)(unsafe.Add(a, uint32(e6)+12))
	e7 = e6
	e8 = b6
	e9 = iR
c0:
	*(*int64)(unsafe.Add(a, uint32(e7+e9)+16)) = 7310034214939992123
	iS = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(iS)+12)) = e8
	goto bX
cZ:
	b6 = 8
	goto c1
bY:
	b7 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if b7 == 0 {
		goto c2
	}
	fa = *(*int32)(unsafe.Add(a, uint32(b7)+12))
	b8 = fa + 10
	iT = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if uint32(b8) < uint32(iT) {
		ca = b7
		fc = b8
		fd = fa
		goto c3
	}
	b9 = b8
c4:
	m.StepsLeft = b - 1
	Fn4634(m, c+40, b9)
	a = m.M
	b = m.StepsLeft
	iU = m.ExcPending
	if iU != 0 {
		goto a
	}
	fb = *(*int32)(unsafe.Add(a, uint32(c)+40))
	iV = *(*int32)(unsafe.Add(a, uint32(fb)+12))
	ca = fb
	fc = b9
	fd = iV
c3:
	*(*int32)(unsafe.Add(a, uint32(ca)+12)) = fc
	fe = ca + fd
	iW = int32(*(*uint16)(unsafe.Add(a, _consts[34])))
	*(*uint16)(unsafe.Add(a, uint32(fe)+24)) = uint16(iW)
	jp = *(*int64)(unsafe.Add(a, _consts[35]))
	*(*int64)(unsafe.Add(a, uint32(fe)+16)) = jp
	goto bZ
c2:
	b9 = 10
	goto c4
b0:
	iX = *(*int32)(unsafe.Add(a, uint32(c)+40))
	q = iX
	goto V
b1:
	cc = 11
	goto b3
b4:
	m.StepsLeft = b - 1
	Fn4634(m, c+40, ce)
	a = m.M
	b = m.StepsLeft
	i3 = m.ExcPending
	if i3 != 0 {
		goto a
	}
	fl = *(*int32)(unsafe.Add(a, uint32(c)+40))
	i4 = *(*int32)(unsafe.Add(a, uint32(fl)+12))
	fm = fl
	fn = i4
	goto b5
b6:
	fo = 16
	base.MemoryCopy(m, fm+fn+fo, r+fo, cd)
	goto b7
b8:
	i5 = *(*int32)(unsafe.Add(a, uint32(q)+12))
	fu = q
	fv = i5
	goto cc
b9:
	cg = 13
	goto cb
cd:
	m.StepsLeft = b - 1
	Fn6156(m, F)
	a = m.M
	b = m.StepsLeft
	n = af
	goto b
ap:
	fy = 2
	goto aq
ag:
	m.StepsLeft = b - 1
	Fn6156(m, x)
	a = m.M
	b = m.StepsLeft
	goto f
ah:
	m.StepsLeft = b - 1
	Fn6156(m, y)
	a = m.M
	b = m.StepsLeft
	goto g
ai:
	m.StepsLeft = b - 1
	Fn6156(m, o)
	a = m.M
	b = m.StepsLeft
	goto d
}
func Fn919(m *base.Module, l0 int32, l1 int32) {
	ao := m.StepsLeft
	d := m.M
	var du, e, dk, ap, j, by, aq, k, dl, dm, l, ar, bz, n, bA, dn int32
	var c, o, as, bB, bC, p, q, at, do, r, au, bD, s, t, u, av int32
	var v, w, bE, x, y, z, A, B, C, D, E, F, G, H, I, J int32
	var K, L, N, O, P, Q, R, S, T, U, V, W, X, Y, Z, aa int32
	var ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, aw, am, an, ax, ay int32
	var az, aA, aB, bF, bG, bH, bI, bJ, dp, dq, dr, a, f, bK, b, aC int32
	var aD, bL, aE, bM, bN, aF, aG, bO, bP, aH, aI, bQ, aJ, bR, bS, aK int32
	var aL, bT, bU, aM, aN, bV, aO, bW, bX, aP, aQ, bY, bZ, aR, aS, aT int32
	var b0, b1, b2, b3, b4, b5, g, b6, b7, b8, b9, ca, cb, cc, cd, ce int32
	var cf, cg, ch, ci, cj, ck, cl, cm, cn, co, cp, cq, cr, cs, ct, cu int32
	var cv, cw, cx, cy, cz, cA, cB, cC, cD, cE, cF, aU, aV, cG, aW, h int32
	var aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc int32
	var bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs int32
	var bt, bu, bv, bw, cH, bx, cI, cJ, i, cK, cL, cM, cN, cO, cP, cQ int32
	var cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6 int32
	var c7, c8, c9, da, db, dc, dd, de, df, dg, dh, ds, di, dj, dt int32
	du = m.G0
	e = du + -64
	m.G0 = e
	dk = *(*int32)(unsafe.Add(d, uint32(l0)+16))
	ap = *(*int32)(unsafe.Add(d, uint32(l0)+12))
	j = *(*int32)(unsafe.Add(d, uint32(l0)+8))
	by = *(*int32)(unsafe.Add(d, uint32(l0)+4))
	aq = *(*int32)(unsafe.Add(d, uint32(l0)))
	k = 0
	for {
		ao--
		if ao < 0 {
			ao = base.StepsOut(m, ao)
		}
		if k != 64 {
			dl = *(*int32)(unsafe.Add(d, uint32(l1+k)))
			dm = 16711935
			*(*int32)(unsafe.Add(d, uint32(k+e))) = base.I32_rotr(dl&dm, int32(8)) | base.I32_rotr(dl, int32(24))&dm
			k = k + 4
			continue
		}
		break
		break
	}
	l = *(*int32)(unsafe.Add(d, uint32(e)+56))
	ar = *(*int32)(unsafe.Add(d, uint32(e)+32))
	bz = *(*int32)(unsafe.Add(d, uint32(e)+24))
	n = *(*int32)(unsafe.Add(d, uint32(e)+52))
	bA = *(*int32)(unsafe.Add(d, uint32(e)+8))
	dn = *(*int32)(unsafe.Add(d, uint32(e)))
	c = 1
	o = base.I32_rotl(n^(bA^dn^ar), c)
	as = *(*int32)(unsafe.Add(d, uint32(e)+44))
	bB = *(*int32)(unsafe.Add(d, uint32(e)+20))
	bC = *(*int32)(unsafe.Add(d, uint32(e)+12))
	p = base.I32_rotl(o^(as^(bB^bC)), c)
	q = base.I32_rotl(l^(ar^bz)^p, c)
	at = *(*int32)(unsafe.Add(d, uint32(e)+36))
	do = *(*int32)(unsafe.Add(d, uint32(e)+4))
	r = base.I32_rotl(at^(bC^do)^l, c)
	au = *(*int32)(unsafe.Add(d, uint32(e)+48))
	bD = *(*int32)(unsafe.Add(d, uint32(e)+16))
	s = base.I32_rotl(r^(au^(bz^bD)), c)
	t = base.I32_rotl(at^as^r^q, c)
	u = base.I32_rotl(t^(l^au^s), c)
	av = *(*int32)(unsafe.Add(d, uint32(e)+40))
	v = *(*int32)(unsafe.Add(d, uint32(e)+60))
	w = base.I32_rotl(v^(bA^bD^av), c)
	bE = *(*int32)(unsafe.Add(d, uint32(e)+28))
	x = base.I32_rotl(w^(bE^bB^n), c)
	y = base.I32_rotl(av^ar^o^x, c)
	z = base.I32_rotl(y^(n^as^p), c)
	A = base.I32_rotl(z^(l^o^q), c)
	B = base.I32_rotl(A^(p^r^t), c)
	C = base.I32_rotl(q^s^u^B, c)
	D = base.I32_rotl(at^bE^v^s, c)
	E = base.I32_rotl(D^(av^au^w), c)
	F = base.I32_rotl(r^v^D^u, c)
	G = base.I32_rotl(E^(s^w)^F, c)
	H = base.I32_rotl(t^D^F^C, c)
	I = base.I32_rotl(H^(u^E^G), c)
	J = base.I32_rotl(n^v^x^E, c)
	K = base.I32_rotl(J^(o^w^y), c)
	L = base.I32_rotl(K^(p^x^z), c)
	N = base.I32_rotl(L^(q^y^A), c)
	O = base.I32_rotl(N^(t^z^B), c)
	P = base.I32_rotl(O^(u^A^C), c)
	Q = base.I32_rotl(P^(B^F^H), c)
	R = base.I32_rotl(C^G^I^Q, c)
	S = base.I32_rotl(x^D^J^G, c)
	T = base.I32_rotl(S^(y^E^K), c)
	U = base.I32_rotl(F^J^S^I, c)
	V = base.I32_rotl(T^(G^K)^U, c)
	W = base.I32_rotl(H^S^U^R, c)
	X = base.I32_rotl(W^(I^T^V), c)
	Y = base.I32_rotl(z^J^L^T, c)
	Z = base.I32_rotl(Y^(A^K^N), c)
	aa = base.I32_rotl(Z^(B^L^O), c)
	ab = base.I32_rotl(aa^(C^N^P), c)
	ac = base.I32_rotl(ab^(H^O^Q), c)
	ad = base.I32_rotl(ac^(I^P^R), c)
	ae = base.I32_rotl(ad^(Q^U^W), c)
	af = base.I32_rotl(R^V^X^ae, c)
	*(*int32)(unsafe.Add(d, uint32(e))) = af
	ag = base.I32_rotl(L^S^Y^V, c)
	ah = base.I32_rotl(N^T^Z^ag, c)
	ai = base.I32_rotl(ah^(O^Y^aa), c)
	aj = base.I32_rotl(U^Y^ag^X, c)
	ak = base.I32_rotl(aj^(V^Z^ah), c)
	al = base.I32_rotl(ag^aa^ai^ak, c)
	*(*int32)(unsafe.Add(d, uint32(e)+4)) = al
	aw = base.I32_rotl(W^ag^aj^af, c)
	*(*int32)(unsafe.Add(d, uint32(e)+12)) = aw
	am = base.I32_rotl(P^Z^ab^ai, c)
	an = base.I32_rotl(am^(Q^aa^ac), c)
	ax = base.I32_rotl(an^(R^ab^ad), c)
	*(*int32)(unsafe.Add(d, uint32(e)+8)) = ax
	ay = base.I32_rotl(ab^ah^am^al, c)
	*(*int32)(unsafe.Add(d, uint32(e)+16)) = ay
	az = base.I32_rotl(W^ac^ae^ax, c)
	*(*int32)(unsafe.Add(d, uint32(e)+20)) = az
	aA = base.I32_rotl(ac^ai^an^ay, c)
	*(*int32)(unsafe.Add(d, uint32(e)+28)) = aA
	aB = base.I32_rotl(X^ah^ak^aw, c)
	*(*int32)(unsafe.Add(d, uint32(e)+24)) = aB
	bF = base.I32_rotl(X^ad^af^az, c)
	*(*int32)(unsafe.Add(d, uint32(e)+32)) = bF
	bG = base.I32_rotl(ai^aj^al^aB, c)
	*(*int32)(unsafe.Add(d, uint32(e)+36)) = bG
	bH = base.I32_rotl(ae^aj^aw^bF, c)
	*(*int32)(unsafe.Add(d, uint32(e)+44)) = bH
	bI = base.I32_rotl(ad^am^ax^aA, c)
	*(*int32)(unsafe.Add(d, uint32(e)+40)) = bI
	bJ = base.I32_rotl(ak^am^ay^bG, c)
	*(*int32)(unsafe.Add(d, uint32(e)+48)) = bJ
	dp = base.I32_rotl(al^an^aA^bJ, c)
	*(*int32)(unsafe.Add(d, uint32(e)+60)) = dp
	dq = base.I32_rotl(af^ak^aB^bH, c)
	*(*int32)(unsafe.Add(d, uint32(e)+56)) = dq
	dr = base.I32_rotl(ae^an^az^bI, c)
	*(*int32)(unsafe.Add(d, uint32(e)+52)) = dr
	a = 5
	f = 1518500249
	bK = dn + (base.I32_rotl(aq, a) + dk + ((ap^j)&by ^ ap)) + f
	b = 30
	aC = base.I32_rotl(bK, b)
	aD = base.I32_rotl(by, b)
	bL = do + (ap + ((aD^j)&aq ^ j)) + base.I32_rotl(bK, a) + f
	aE = base.I32_rotl(aq, b)
	bM = bA + j + (bK&(aD^aE) ^ aD) + base.I32_rotl(bL, a) + f
	bN = bC + aD + (bL&(aC^aE) ^ aE) + base.I32_rotl(bM, a) + f
	aF = base.I32_rotl(bM, b)
	aG = base.I32_rotl(bL, b)
	bO = aE + bD + (bM&(aC^aG) ^ aC) + base.I32_rotl(bN, a) + f
	bP = bB + aC + (bN&(aF^aG) ^ aG) + base.I32_rotl(bO, a) + f
	aH = base.I32_rotl(bP, b)
	aI = base.I32_rotl(bN, b)
	bQ = aG + bz + (bO&(aF^aI) ^ aF) + base.I32_rotl(bP, a) + f
	aJ = base.I32_rotl(bO, b)
	bR = aF + bE + (bP&(aJ^aI) ^ aI) + base.I32_rotl(bQ, a) + f
	bS = ar + aI + (bQ&(aH^aJ) ^ aJ) + base.I32_rotl(bR, a) + f
	aK = base.I32_rotl(bR, b)
	aL = base.I32_rotl(bQ, b)
	bT = aJ + at + (bR&(aL^aH) ^ aH) + base.I32_rotl(bS, a) + f
	bU = av + aH + (bS&(aK^aL) ^ aL) + base.I32_rotl(bT, a) + f
	aM = base.I32_rotl(bU, b)
	aN = base.I32_rotl(bS, b)
	bV = aL + as + (bT&(aN^aK) ^ aK) + base.I32_rotl(bU, a) + f
	aO = base.I32_rotl(bT, b)
	bW = aK + au + (bU&(aO^aN) ^ aN) + base.I32_rotl(bV, a) + f
	bX = n + aN + (bV&(aM^aO) ^ aO) + base.I32_rotl(bW, a) + f
	aP = base.I32_rotl(bW, b)
	aQ = base.I32_rotl(bV, b)
	bY = l + aO + (bW&(aM^aQ) ^ aM) + base.I32_rotl(bX, a) + f
	bZ = v + aM + (bX&(aP^aQ) ^ aQ) + base.I32_rotl(bY, a) + f
	aR = base.I32_rotl(bZ, b)
	aS = base.I32_rotl(bY, b)
	aT = base.I32_rotl(bX, b)
	b0 = o + aQ + (bY&(aT^aP) ^ aP) + base.I32_rotl(bZ, a) + f
	b1 = r + aP + (bZ&(aS^aT) ^ aT) + base.I32_rotl(b0, a) + f
	b2 = base.I32_rotl(b1, b)
	b3 = base.I32_rotl(b0, b)
	b4 = aT + w + (b0&(aR^aS) ^ aS) + base.I32_rotl(b1, a) + f
	b5 = aS + p + (b1&(aR^b3) ^ aR) + base.I32_rotl(b4, a) + f
	g = 1859775393
	b6 = s + aR + (b2 ^ b3 ^ b4) + base.I32_rotl(b5, a) + g
	b7 = base.I32_rotl(b6, b)
	b8 = base.I32_rotl(b5, b)
	b9 = base.I32_rotl(b4, b)
	ca = b3 + x + (b9 ^ b2 ^ b5) + base.I32_rotl(b6, a) + g
	cb = q + b2 + (b8 ^ b9 ^ b6) + base.I32_rotl(ca, a) + g
	cc = base.I32_rotl(cb, b)
	cd = base.I32_rotl(ca, b)
	ce = b9 + D + (b8 ^ b7 ^ ca) + base.I32_rotl(cb, a) + g
	cf = b8 + y + (b7 ^ cd ^ cb) + base.I32_rotl(ce, a) + g
	cg = t + b7 + (cc ^ cd ^ ce) + base.I32_rotl(cf, a) + g
	ch = base.I32_rotl(cg, b)
	ci = base.I32_rotl(cf, b)
	cj = base.I32_rotl(ce, b)
	ck = cd + E + (cj ^ cc ^ cf) + base.I32_rotl(cg, a) + g
	cl = cc + z + (ci ^ cj ^ cg) + base.I32_rotl(ck, a) + g
	cm = base.I32_rotl(cl, b)
	cn = base.I32_rotl(ck, b)
	co = cj + u + (ci ^ ch ^ ck) + base.I32_rotl(cl, a) + g
	cp = ci + J + (ch ^ cn ^ cl) + base.I32_rotl(co, a) + g
	cq = A + ch + (cm ^ cn ^ co) + base.I32_rotl(cp, a) + g
	cr = base.I32_rotl(cq, b)
	cs = base.I32_rotl(cp, b)
	ct = base.I32_rotl(co, b)
	cu = cn + F + (ct ^ cm ^ cp) + base.I32_rotl(cq, a) + g
	cv = cm + K + (cs ^ ct ^ cq) + base.I32_rotl(cu, a) + g
	cw = base.I32_rotl(cv, b)
	cx = base.I32_rotl(cu, b)
	cy = ct + B + (cs ^ cr ^ cu) + base.I32_rotl(cv, a) + g
	cz = cs + G + (cr ^ cx ^ cv) + base.I32_rotl(cy, a) + g
	cA = L + cr + (cw ^ cx ^ cy) + base.I32_rotl(cz, a) + g
	cB = base.I32_rotl(cA, b)
	cC = base.I32_rotl(cy, b)
	cD = cx + C + (cC ^ cw ^ cz) + base.I32_rotl(cA, a) + g
	cE = base.I32_rotl(cz, b)
	cF = cw + S + (cC ^ cE ^ cA) + base.I32_rotl(cD, a) + g
	aU = N + cC + (cD ^ (cB ^ cE)) + base.I32_rotl(cF, a) + g
	aV = base.I32_rotl(cF, b)
	cG = base.I32_rotl(cD, b)
	aW = cE + H + (cB ^ cG ^ cF) + base.I32_rotl(aU, a) + g
	h = 1894007588
	aX = T + cB + ((aU|aV)&cG | aU&aV) + base.I32_rotl(aW, a) - h
	aY = base.I32_rotl(aX, b)
	aZ = base.I32_rotl(aU, b)
	a0 = base.I32_rotl(aW, b)
	a1 = cG + O + ((aZ|aW)&aV | aZ&aW) + base.I32_rotl(aX, a) - h
	a2 = aV + I + ((aX|a0)&aZ | aX&a0) + base.I32_rotl(a1, a) - h
	a3 = Y + aZ + (a0&(a1|aY) | a1&aY) + base.I32_rotl(a2, a) - h
	a4 = base.I32_rotl(a2, b)
	a5 = base.I32_rotl(a1, b)
	a6 = a0 + P + ((a2|a5)&aY | a2&a5) + base.I32_rotl(a3, a) - h
	a7 = U + aY + ((a3|a4)&a5 | a3&a4) + base.I32_rotl(a6, a) - h
	a8 = base.I32_rotl(a7, b)
	a9 = base.I32_rotl(a3, b)
	ba = base.I32_rotl(a6, b)
	bb = a5 + Z + ((a6|a9)&a4 | a6&a9) + base.I32_rotl(a7, a) - h
	bc = a4 + Q + ((a7|ba)&a9 | a7&ba) + base.I32_rotl(bb, a) - h
	bd = V + a9 + (ba&(bb|a8) | bb&a8) + base.I32_rotl(bc, a) - h
	be = base.I32_rotl(bc, b)
	bf = base.I32_rotl(bb, b)
	bg = ba + aa + ((bf|bc)&a8 | bf&bc) + base.I32_rotl(bd, a) - h
	bh = R + a8 + ((bd|be)&bf | bd&be) + base.I32_rotl(bg, a) - h
	bi = base.I32_rotl(bh, b)
	bj = base.I32_rotl(bd, b)
	bk = base.I32_rotl(bg, b)
	bl = bf + ag + ((bg|bj)&be | bg&bj) + base.I32_rotl(bh, a) - h
	bm = be + ab + ((bh|bk)&bj | bh&bk) + base.I32_rotl(bl, a) - h
	bn = W + bj + (bk&(bl|bi) | bl&bi) + base.I32_rotl(bm, a) - h
	bo = base.I32_rotl(bm, b)
	bp = base.I32_rotl(bl, b)
	bq = bk + ah + ((bp|bm)&bi | bp&bm) + base.I32_rotl(bn, a) - h
	br = ac + bi + ((bn|bo)&bp | bn&bo) + base.I32_rotl(bq, a) - h
	bs = base.I32_rotl(br, b)
	bt = base.I32_rotl(bn, b)
	bu = base.I32_rotl(bq, b)
	bv = bp + X + ((bq|bt)&bo | bq&bt) + base.I32_rotl(br, a) - h
	bw = bo + ai + (bt&(br|bu) | br&bu) + base.I32_rotl(bv, a) - h
	cH = base.I32_rotl(bw, b)
	bx = base.I32_rotl(bv, b)
	cI = bt + ad + ((bv|bs)&bu | bv&bs) + base.I32_rotl(bw, a) - h
	cJ = bu + aj + ((bw|bx)&bs | bw&bx) + base.I32_rotl(cI, a) - h
	i = 899497514
	cK = am + bs + (cH ^ bx ^ cI) + base.I32_rotl(cJ, a) - i
	cL = base.I32_rotl(cK, b)
	cM = base.I32_rotl(cJ, b)
	cN = base.I32_rotl(cI, b)
	cO = bx + ae + (cN ^ cH ^ cJ) + base.I32_rotl(cK, a) - i
	cP = cH + ak + (cM ^ cN ^ cK) + base.I32_rotl(cO, a) - i
	cQ = base.I32_rotl(cP, b)
	cR = base.I32_rotl(cO, b)
	cS = cN + an + (cL ^ cM ^ cO) + base.I32_rotl(cP, a) - i
	cT = cM + af + (cR ^ cL ^ cP) + base.I32_rotl(cS, a) - i
	cU = al + cL + (cQ ^ cR ^ cS) + base.I32_rotl(cT, a) - i
	cV = base.I32_rotl(cU, b)
	cW = base.I32_rotl(cT, b)
	cX = base.I32_rotl(cS, b)
	cY = cR + ax + (cX ^ cQ ^ cT) + base.I32_rotl(cU, a) - i
	cZ = cQ + aw + (cW ^ cX ^ cU) + base.I32_rotl(cY, a) - i
	c0 = base.I32_rotl(cZ, b)
	c1 = base.I32_rotl(cY, b)
	c2 = cX + ay + (cV ^ cW ^ cY) + base.I32_rotl(cZ, a) - i
	c3 = cW + az + (c1 ^ cV ^ cZ) + base.I32_rotl(c2, a) - i
	c4 = aB + cV + (c0 ^ c1 ^ c2) + base.I32_rotl(c3, a) - i
	c5 = base.I32_rotl(c4, b)
	c6 = base.I32_rotl(c3, b)
	c7 = base.I32_rotl(c2, b)
	c8 = c1 + aA + (c7 ^ c0 ^ c3) + base.I32_rotl(c4, a) - i
	c9 = c0 + bF + (c6 ^ c7 ^ c4) + base.I32_rotl(c8, a) - i
	da = base.I32_rotl(c9, b)
	db = base.I32_rotl(c8, b)
	dc = c7 + bG + (c5 ^ c6 ^ c8) + base.I32_rotl(c9, a) - i
	dd = c6 + bI + (db ^ c5 ^ c9) + base.I32_rotl(dc, a) - i
	de = bH + c5 + (da ^ db ^ dc) + base.I32_rotl(dd, a) - i
	df = base.I32_rotl(de, b)
	*(*int32)(unsafe.Add(d, uint32(l0)+16)) = dk + df
	dg = base.I32_rotl(dc, b)
	dh = db + bJ + (dg ^ da ^ dd) + base.I32_rotl(de, a) - i
	ds = base.I32_rotl(dh, b)
	*(*int32)(unsafe.Add(d, uint32(l0)+12)) = ap + ds
	di = base.I32_rotl(dd, b)
	dj = da + dr + (di ^ dg ^ de) + base.I32_rotl(dh, a) - i
	*(*int32)(unsafe.Add(d, uint32(l0)+8)) = j + base.I32_rotl(dj, b)
	dt = dg + dq + (df ^ di ^ dh) + base.I32_rotl(dj, a) - i
	*(*int32)(unsafe.Add(d, uint32(l0)+4)) = dt + by
	*(*int32)(unsafe.Add(d, uint32(l0))) = aq + dp + di + (df ^ ds ^ dj) + base.I32_rotl(dt, a) - i
	base.MemoryFill(m, e, int32(0), int32(64))
	m.G0 = e - -64
	m.StepsLeft = ao
	return
}
func Fn2099(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var u, cu, d, ap, a5, cv, Q, cw, a6, a7, cx, cy, a8, v, cz, a9 int32
	var aq, ar, as, at, cA, o, au, ba, D, l, cB, n, cC, x, q, y int32
	var w, av, R, bb, bc, aw, S, ax, bd, be, bf, cD, bg, bh, bi, bj int32
	var bk, ay, bl, bm, bn, bo, cE, bp, az, aA, aB, T, cF, r, E, cG int32
	var cH, cI, cJ, aC, cK, cL, cM, cN, cO, cP, cQ, bq, cR, cS, cT, U int32
	var br, cU, cV, cW, cX, cY, cZ, c0, aD, j, F, V, aE, g, s, bs int32
	var aF, bt, c1, c2, c3, bu, c4, c5, c6, bv, c7, c8, c9, bw, da, db int32
	var dc, bx, dd, de, df, by, dg, dh, di, bz, dj, dk, dl, bA, bB, dm int32
	var p, bC, z, dn, W, k, f, e, G, bD, c, H, bE, bF, aG, aH int32
	var do, dp, bG, dq, A, aI, bH, bI, bJ, bK, aJ, X, Y, dr, ds, bL int32
	var dt, aK, du, dv, bM, dw, B, Z, bN, dx, dy, dz, bO, bP, aL, aa int32
	var aM, aN, aO, I, bQ, C, bR, bS, dA, ab, dB, aP, bT, aQ, bU, bV int32
	var bW, dC, ac, dD, dE, bX, dF, bY, ad, aR, aS, dG, bZ, b0, b1, ae int32
	var aT, aU, dH, b2, af, aV, aW, dI, b3, b4, ag, aX, aY, dJ, b5, ah int32
	var aZ, J, dK, dL, b6, ai, a0, K, dM, dN, b7, aj, a1, L, dO, dP int32
	var b8, b9, ca, ak, a2, N, dQ, dR, cb, al, a3, O, dS, dT, cc, am int32
	var a4, P, dU, dV, cd, ce, cf, cg, h, i, dW, dX, dY, an, ao int32
	var dZ, d0, ch, d1, d2, ci, d3, d4, cj, d5, d6, ck, d7, d8, cl, d9 float64
	var ea, cm float64
	var t, cn, co, cp, cq, cr, cs, ct int64
	u = 0
	cu = m.G0
	d = cu - 240
	m.G0 = d
	ap = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if ap == u {
		goto p
	}
	Q = l0 + 48
	cw = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if cw == 6 {
		a8 = Q
		goto h
	}
	a6 = 1
	a7 = d + 236
	m.StepsLeft = a - 1
	cx = Fn2829(m, Q, a7, a6)
	b = m.M
	a = m.StepsLeft
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	if cx != 0 {
		a8 = a7
		goto h
	}
	aq = 9
	ar = Q
	as = a6
	at = 4
i:
	m.StepsLeft = a - 1
	Fn2807(m, aq, as, 0, at, ar)
	b = m.M
	a = m.StepsLeft
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
c:
	m.G0 = d + 240
	m.StepsLeft = a
	return
q:
	if v != 0 {
		goto r
	}
	o = 0
s:
	au = *(*int32)(unsafe.Add(b, uint32(a8)))
	ba = au + 16
	D = *(*int32)(unsafe.Add(b, uint32(au)+12))
	m.StepsLeft = a - 1
	l = Fn4613(m, D, 1, 0)
	b = m.M
	a = m.StepsLeft
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	n = Fn4613(m, D, 4, 0)
	b = m.M
	a = m.StepsLeft
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	x = 0
	q = u
	y = u
t:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(x) < uint32(D) {
		goto u
	}
	if q < v {
		goto v
	}
w:
	aD = 0
	j = aD
	F = aD
	V = aD
	aE = n
x:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if V != y {
		goto y
	}
	m.StepsLeft = a - 1
	z = Fn4609(m, F&-8+24)
	b = m.M
	a = m.StepsLeft
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(z)+12)) = F
	W = 0
	*(*int32)(unsafe.Add(b, uint32(z)+8)) = W
	*(*int64)(unsafe.Add(b, uint32(z))) = 94489280513
	k = z + 16
	f = W
	e = W
	G = W
z:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if y != G {
		goto A
	}
	m.StepsLeft = a - 1
	Fn4610(m, l)
	b = m.M
	a = m.StepsLeft
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4610(m, n)
	b = m.M
	a = m.StepsLeft
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	dY = 0
	*(*uint8)(unsafe.Add(b, uint32(f+k))) = uint8(dY)
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(b, uint32(l1))) = z
	*(*int32)(unsafe.Add(b, uint32(z)+12)) = f
	goto c
p:
	a5 = 1
	m.StepsLeft = a - 1
	Fn2806(m, a5, -1)
	b = m.M
	a = m.StepsLeft
	cv = m.ExcPending
	if cv == 0 {
		aq = a5
		ar = u
		as = u
		at = u
		goto i
	}
a:
	m.StepsLeft = a
	return
h:
	v = ap - 1
	cz = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+27)))
	if cz&8 == 0 {
		goto q
	}
	if v != 0 {
		goto B
	}
	a9 = 1
C:
	aq = 11
	ar = Q
	as = a9
	at = u
	goto i
B:
	a9 = ap
	goto C
r:
	o = l0 - -64
	goto s
e:
	*(*uint8)(unsafe.Add(b, uint32(l+y))) = uint8(w)
	*(*int32)(unsafe.Add(b, uint32(n+y<<2))) = an
	x = E
	q = ao
	y = y + 1
	goto t
u:
	w = int32(*(*int8)(unsafe.Add(b, uint32(x+ba))))
	av = 1
	R = x + av
	if uint32(D) <= uint32(R) {
		r = av
		E = R
		goto f
	}
	bb = R + ba
	bc = int32(*(*uint8)(unsafe.Add(b, uint32(bb))))
	if bc == 42 {
		goto D
	}
	if 9 < uint32((bc-48)&255) {
		r = av
		E = R
		goto f
	}
	aw = bb
E:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	S = aw + 1
	ax = int32(*(*int8)(unsafe.Add(b, uint32(aw))))
	bd = ax & 255
	if base.B2i32(bd == 32)|base.B2i32(4294967290 < uint32(ax-14)) != 0 {
		aw = S
		goto E
	}
	be = 1
	switch bd - 43 {
	case 0:
		bf = be
		goto j
	default:
	case 2:
		goto F
	}
	bg = S - 1
	bh = ax
	bi = be
G:
	bj = 0
	bk = bh - 48
	if uint32(bk) <= 9 {
		goto H
	}
	az = bj
I:
	if bi != 0 {
		goto J
	}
	aA = az
K:
	aB = x
L:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	T = aB + 1
	cF = int32(*(*uint8)(unsafe.Add(b, uint32(aB+(au+17)))))
	if 9 < uint32((cF-48)&255) {
		r = aA
		E = T
		goto f
	}
	if uint32(T) < uint32(D) {
		aB = T
		goto L
	}
	r = aA
	E = T
f:
	switch w&255 + -64 {
	case 0, 24, 56:
		goto M
	case 1, 8, 26, 33, 40:
		goto N
	default:
	case 3, 5, 7, 9, 12, 14, 19, 22, 35, 36, 37, 38, 39, 41, 44, 46, 51, 54:
		goto O
	case 10, 16, 17, 49:
		goto P
	}
	m.StepsLeft = a - 1
	Fn4610(m, l)
	b = m.M
	a = m.StepsLeft
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4610(m, n)
	b = m.M
	a = m.StepsLeft
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(d))) = w
	m.StepsLeft = a - 1
	Fn4555(m, 8492530, d)
	b = m.M
	a = m.StepsLeft
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	goto c
D:
	r = -1
	E = x + 2
	goto f
j:
	cD = int32(*(*int8)(unsafe.Add(b, uint32(S))))
	bg = S
	bh = cD
	bi = bf
	goto G
F:
	bf = 0
	goto j
H:
	ay = bg + 1
	bl = bk
	bm = bj
Q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bn = 10
	bo = bm*bn - bl
	cE = int32(*(*int8)(unsafe.Add(b, uint32(ay))))
	bp = cE - 48
	if uint32(bp) < uint32(bn) {
		ay = ay + 1
		bl = bp
		bm = bo
		goto Q
	}
	az = bo
	goto I
J:
	aA = 0 - az
	goto K
O:
	if r < 0 {
		goto R
	}
	U = r
S:
	if q <= U^2147483647 {
		goto T
	}
U:
	m.StepsLeft = a - 1
	Fn4610(m, l)
	b = m.M
	a = m.StepsLeft
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4610(m, n)
	b = m.M
	a = m.StepsLeft
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(d)+48)) = w
	m.StepsLeft = a - 1
	Fn4555(m, 8413316, d+48)
	b = m.M
	a = m.StepsLeft
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	goto c
P:
	m.StepsLeft = a - 1
	Fn4610(m, l)
	b = m.M
	a = m.StepsLeft
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4610(m, n)
	b = m.M
	a = m.StepsLeft
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4555(m, 8525901, 0)
	b = m.M
	a = m.StepsLeft
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	goto c
N:
	if v <= q {
		goto V
	}
	if r < 0 {
		goto W
	}
	bq = r
X:
	an = bq
	ao = q + 1
	goto e
M:
	if 0 <= r {
		an = r
		ao = q
		goto e
	}
	*(*int32)(unsafe.Add(b, uint32(d)+16)) = w
	m.StepsLeft = a - 1
	Fn5906(m, 0, 2, 8505775, d+16)
	b = m.M
	a = m.StepsLeft
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	an = 1
	ao = q
	goto e
V:
	m.StepsLeft = a - 1
	Fn4610(m, l)
	b = m.M
	a = m.StepsLeft
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4610(m, n)
	b = m.M
	a = m.StepsLeft
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(d)+32)) = w
	m.StepsLeft = a - 1
	Fn4555(m, 8413644, d+32)
	b = m.M
	a = m.StepsLeft
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	goto c
W:
	aC = o + q<<4
	cK = int32(*(*uint8)(unsafe.Add(b, uint32(aC)+8)))
	if cK == 6 {
		goto k
	}
	m.StepsLeft = a - 1
	cL = Fn4357(m, aC)
	b = m.M
	a = m.StepsLeft
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	if cL != 0 {
		goto k
	}
	m.StepsLeft = a - 1
	Fn4610(m, l)
	b = m.M
	a = m.StepsLeft
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4610(m, n)
	b = m.M
	a = m.StepsLeft
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	goto c
k:
	cP = *(*int32)(unsafe.Add(b, uint32(aC)))
	cQ = *(*int32)(unsafe.Add(b, uint32(cP)+12))
	bq = cQ + base.B2i32(w == 90)
	goto X
R:
	U = v - q
	goto S
T:
	br = U + q
	if br <= v {
		an = U
		ao = br
		goto e
	}
	goto U
v:
	*(*int32)(unsafe.Add(b, uint32(d)+224)) = v - q
	m.StepsLeft = a - 1
	Fn5906(m, 0, 2, 8504507, d+224)
	b = m.M
	a = m.StepsLeft
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	goto w
y:
	g = *(*int32)(unsafe.Add(b, uint32(aE)))
	s = int32(*(*uint8)(unsafe.Add(b, uint32(V+l))))
	switch s + -64 {
	case 0:
		goto Y
	case 1, 3, 26, 33, 35, 56:
		goto Z
	default:
		p = j
	case 5, 36, 37:
		goto aa
	case 7, 38, 39:
		goto ab
	case 8, 40:
		goto ac
	case 9, 41:
		goto ad
	case 12, 14, 22, 44:
		goto ae
	case 19, 46, 51, 54:
		goto af
	case 24:
		goto ag
	}
d:
	if p < F {
		goto ah
	}
	bC = p
ai:
	j = p
	F = bC
	V = V + 1
	aE = aE + 4
	goto x
Y:
	p = g
	goto d
ag:
	bA = j - g
	if 0 <= bA {
		p = bA
		goto d
	}
	*(*int32)(unsafe.Add(b, uint32(d)+208)) = 88
	bB = 0
	m.StepsLeft = a - 1
	Fn5906(m, bB, 2, 8472160, d+208)
	b = m.M
	a = m.StepsLeft
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	p = bB
	goto d
aa:
	bz = 0
	if base.B2i32(bz <= g)&base.B2i32(uint32(g) <= uint32(int32(uint32(j^2147483640)>>3))) == bz {
		goto aj
	}
	p = g<<3 + j
	goto d
ab:
	by = 0
	if base.B2i32(by <= g)&base.B2i32(uint32(g) <= uint32(int32(uint32(j^2147483644)>>2))) == by {
		goto ak
	}
	p = g<<2 + j
	goto d
ae:
	bx = 0
	if base.B2i32(bx <= g)&base.B2i32(uint32(g) <= uint32(int32(uint32(j^2147483644)>>2))) == bx {
		goto al
	}
	p = g<<2 + j
	goto d
ad:
	bw = 0
	if base.B2i32(bw <= g)&base.B2i32(uint32(g) <= uint32(int32(uint32(j^2147483644)>>2))) == bw {
		goto am
	}
	p = g<<2 + j
	goto d
af:
	bv = 0
	if base.B2i32(bv <= g)&base.B2i32(uint32(g) <= uint32(int32(uint32(j^2147483646)>>1))) == bv {
		goto an
	}
	p = g<<1 + j
	goto d
Z:
	bu = 0
	if base.B2i32(g <= j^2147483647)&base.B2i32(bu <= g) == bu {
		goto ao
	}
	p = j + g
	goto d
ac:
	bs = base.I32_div_s(g, int32(2))
	aF = bs + (g - bs<<1)
	bt = 0
	if base.B2i32(bt <= aF)&base.B2i32(aF <= j^2147483647) != bt {
		p = j + aF
		goto d
	}
	m.StepsLeft = a - 1
	Fn4610(m, l)
	b = m.M
	a = m.StepsLeft
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4610(m, n)
	b = m.M
	a = m.StepsLeft
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(d)+96)) = s
	m.StepsLeft = a - 1
	Fn4555(m, 8471955, d+96)
	b = m.M
	a = m.StepsLeft
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	goto c
ao:
	m.StepsLeft = a - 1
	Fn4610(m, l)
	b = m.M
	a = m.StepsLeft
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4610(m, n)
	b = m.M
	a = m.StepsLeft
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(d)+112)) = s
	m.StepsLeft = a - 1
	Fn4555(m, 8471955, d+112)
	b = m.M
	a = m.StepsLeft
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	goto c
an:
	m.StepsLeft = a - 1
	Fn4610(m, l)
	b = m.M
	a = m.StepsLeft
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4610(m, n)
	b = m.M
	a = m.StepsLeft
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(d)+128)) = s
	m.StepsLeft = a - 1
	Fn4555(m, 8471955, d+128)
	b = m.M
	a = m.StepsLeft
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	goto c
am:
	m.StepsLeft = a - 1
	Fn4610(m, l)
	b = m.M
	a = m.StepsLeft
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4610(m, n)
	b = m.M
	a = m.StepsLeft
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(d)+144)) = s
	m.StepsLeft = a - 1
	Fn4555(m, 8471955, d+144)
	b = m.M
	a = m.StepsLeft
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	goto c
al:
	m.StepsLeft = a - 1
	Fn4610(m, l)
	b = m.M
	a = m.StepsLeft
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4610(m, n)
	b = m.M
	a = m.StepsLeft
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(d)+160)) = s
	m.StepsLeft = a - 1
	Fn4555(m, 8471955, d+160)
	b = m.M
	a = m.StepsLeft
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	goto c
ak:
	m.StepsLeft = a - 1
	Fn4610(m, l)
	b = m.M
	a = m.StepsLeft
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4610(m, n)
	b = m.M
	a = m.StepsLeft
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(d)+176)) = s
	m.StepsLeft = a - 1
	Fn4555(m, 8471955, d+176)
	b = m.M
	a = m.StepsLeft
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	goto c
aj:
	m.StepsLeft = a - 1
	Fn4610(m, l)
	b = m.M
	a = m.StepsLeft
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4610(m, n)
	b = m.M
	a = m.StepsLeft
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(d)+192)) = s
	m.StepsLeft = a - 1
	Fn4555(m, 8471955, d+192)
	b = m.M
	a = m.StepsLeft
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	goto c
ah:
	bC = F
	goto ai
A:
	bD = 1
	c = *(*int32)(unsafe.Add(b, uint32(n+G<<2)))
	H = int32(*(*uint8)(unsafe.Add(b, uint32(l+G))))
	switch H + -64 {
	case 0:
		goto ap
	case 1, 33:
		aG = c
		goto l
	default:
		h = f
		i = e
	case 3, 35:
		goto aq
	case 5:
		goto ar
	case 7:
		goto as
	case 8, 40:
		goto at
	case 9, 41:
		goto au
	case 12, 22, 44:
		goto av
	case 14:
		b3 = bD
		goto m
	case 19, 51, 54:
		goto aw
	case 24:
		goto ax
	case 26:
		goto ay
	case 36:
		goto az
	case 37:
		goto aA
	case 38:
		goto aB
	case 39:
		goto aC
	case 46:
		b0 = bD
		goto n
	case 56:
		goto aD
	}
b:
	f = h
	e = i
	G = G + 1
	goto z
ap:
	if c <= f {
		goto o
	}
	cg = c - f
	if cg == 0 {
		goto o
	}
	base.MemoryFill(m, f+k, int32(0), cg)
o:
	h = c
	i = e
	goto b
ax:
	cd = f - c
	ce = 0
	if ce < cd {
		goto aE
	}
	cf = ce
aF:
	h = cf
	i = e
	goto b
aD:
	if c != 0 {
		goto aG
	}
aH:
	h = f + c
	i = e
	goto b
ar:
	cc = c >> 31 & c
	am = f
	a4 = c - cc
	P = o + e<<4
aI:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if a4 == 0 {
		goto aJ
	}
	dU = int32(*(*uint8)(unsafe.Add(b, uint32(P+8))))
	if dU == 5 {
		goto aK
	}
	m.StepsLeft = a - 1
	ea = Fn4360(m, P)
	b = m.M
	a = m.StepsLeft
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	cm = ea
aL:
	t = base.I64_reinterpret_f64(cm)
	cn = 56
	co = 65280
	cp = 40
	cq = 16711680
	cr = 24
	cs = 4278190080
	ct = 8
	*(*int64)(unsafe.Add(b, uint32(am+k))) = t<<(uint(cn)%64) | t&co<<(uint(cp)%64) | (t&cq<<(uint(cr)%64) | t&cs<<(uint(ct)%64)) | (int64(uint64(t)>>(uint(ct)%64))&cs | int64(uint64(t)>>(uint(cr)%64))&cq | (int64(uint64(t)>>(uint(cp)%64))&co | int64(uint64(t)>>(uint(cn)%64))))
	am = am + 8
	a4 = a4 - 1
	P = P + 16
	goto aI
aA:
	cb = c >> 31 & c
	al = f
	a3 = c - cb
	O = o + e<<4
aM:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if a3 == 0 {
		goto aN
	}
	dS = int32(*(*uint8)(unsafe.Add(b, uint32(O+8))))
	if dS == 5 {
		goto aO
	}
	m.StepsLeft = a - 1
	d8 = Fn4360(m, O)
	b = m.M
	a = m.StepsLeft
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	cl = d8
aP:
	*(*float64)(unsafe.Add(b, uint32(al+k))) = cl
	al = al + 8
	a3 = a3 - 1
	O = O + 16
	goto aM
az:
	ca = c >> 31 & c
	ak = f
	a2 = c - ca
	N = o + e<<4
aQ:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if a2 == 0 {
		goto aR
	}
	dQ = int32(*(*uint8)(unsafe.Add(b, uint32(N+8))))
	if dQ == 5 {
		goto aS
	}
	m.StepsLeft = a - 1
	d6 = Fn4360(m, N)
	b = m.M
	a = m.StepsLeft
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	ck = d6
aT:
	*(*float64)(unsafe.Add(b, uint32(ak+k))) = ck
	ak = ak + 8
	a2 = a2 - 1
	N = N + 16
	goto aQ
as:
	b7 = c >> 31 & c
	aj = f
	a1 = c - b7
	L = o + e<<4
aU:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if a1 == 0 {
		goto aV
	}
	dO = int32(*(*uint8)(unsafe.Add(b, uint32(L+8))))
	if dO == 5 {
		goto aW
	}
	m.StepsLeft = a - 1
	d4 = Fn4360(m, L)
	b = m.M
	a = m.StepsLeft
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	cj = d4
aX:
	b8 = base.I32_reinterpret_f32(base.F32_demote_f64(cj))
	b9 = 16711935
	*(*int32)(unsafe.Add(b, uint32(aj+k))) = base.I32_rotr(b8&b9, int32(8)) | base.I32_rotr(b8, int32(24))&b9
	aj = aj + 4
	a1 = a1 - 1
	L = L + 16
	goto aU
aC:
	b6 = c >> 31 & c
	ai = f
	a0 = c - b6
	K = o + e<<4
aY:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if a0 == 0 {
		goto aZ
	}
	dM = int32(*(*uint8)(unsafe.Add(b, uint32(K+8))))
	if dM == 5 {
		goto a0
	}
	m.StepsLeft = a - 1
	d2 = Fn4360(m, K)
	b = m.M
	a = m.StepsLeft
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	ci = d2
a1:
	*(*float32)(unsafe.Add(b, uint32(ai+k))) = base.F32_demote_f64(ci)
	ai = ai + 4
	a0 = a0 - 1
	K = K + 16
	goto aY
aB:
	b5 = c >> 31 & c
	ah = f
	aZ = c - b5
	J = o + e<<4
a2:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if aZ == 0 {
		goto a3
	}
	dK = int32(*(*uint8)(unsafe.Add(b, uint32(J+8))))
	if dK == 5 {
		goto a4
	}
	m.StepsLeft = a - 1
	d0 = Fn4360(m, J)
	b = m.M
	a = m.StepsLeft
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	ch = d0
a5:
	*(*float32)(unsafe.Add(b, uint32(ah+k))) = base.F32_demote_f64(ch)
	ah = ah + 4
	aZ = aZ - 1
	J = J + 16
	goto a2
m:
	b4 = c >> 31 & c
	ag = f
	aX = c - b4
	aY = o + e<<4
a6:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if aX == 0 {
		goto a7
	}
	m.StepsLeft = a - 1
	Fn2100(m, aY, 4, b3, ag+k)
	b = m.M
	a = m.StepsLeft
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	ag = ag + 4
	aX = aX - 1
	aY = aY + 16
	goto a6
av:
	b3 = 0
	goto m
au:
	b2 = c >> 31 & c
	af = f
	aV = c - b2
	aW = o + e<<4
a8:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if aV == 0 {
		goto a9
	}
	m.StepsLeft = a - 1
	Fn2100(m, aW, 4, 0, af+k)
	b = m.M
	a = m.StepsLeft
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	af = af + 4
	aV = aV - 1
	aW = aW + 16
	goto a8
n:
	b1 = c >> 31 & c
	ae = f
	aT = c - b1
	aU = o + e<<4
ba:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if aT == 0 {
		goto bb
	}
	m.StepsLeft = a - 1
	Fn2100(m, aU, 2, b0, ae+k)
	b = m.M
	a = m.StepsLeft
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	ae = ae + 2
	aT = aT - 1
	aU = aU + 16
	goto ba
aw:
	b0 = 0
	goto n
aq:
	bY = c >> 31 & c
	ad = f
	aR = c - bY
	aS = o + e<<4
bc:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if aR == 0 {
		goto bd
	}
	m.StepsLeft = a - 1
	Fn2100(m, aS, 1, 0, ad+k)
	b = m.M
	a = m.StepsLeft
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	bZ = 1
	ad = ad + bZ
	aR = aR - bZ
	aS = aS + 16
	goto bc
at:
	aK = o + e<<4
	du = int32(*(*uint8)(unsafe.Add(b, uint32(aK)+8)))
	if du == 6 {
		goto be
	}
	m.StepsLeft = a - 1
	bM = Fn4361(m, aK)
	b = m.M
	a = m.StepsLeft
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	B = bM
	Z = bM
bf:
	bN = base.I32_extend8_s(H)
	dx = *(*int32)(unsafe.Add(b, uint32(Z)+12))
	if uint32(dx) < uint32(c) {
		goto bg
	}
	bO = c
bh:
	if H != 104 {
		goto bi
	}
	bP = 0
bj:
	aL = 1
	aa = e + aL
	aM = Z + 16
	aN = bO
	aO = bP
	I = f - aL
	bQ = aL
bk:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if 0 < aN {
		goto bl
	}
	ac = I + 1
	if B == 0 {
		h = ac
		i = aa
		goto b
	}
	dD = int32(*(*uint8)(unsafe.Add(b, uint32(B)+4)))
	if dD&64 != 0 {
		h = ac
		i = aa
		goto b
	}
	dE = *(*int32)(unsafe.Add(b, uint32(B)))
	bX = dE - 1
	*(*int32)(unsafe.Add(b, uint32(B))) = bX
	if bX != 0 {
		h = ac
		i = aa
		goto b
	}
	m.StepsLeft = a - 1
	Fn4610(m, B)
	b = m.M
	a = m.StepsLeft
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	h = ac
	i = aa
	goto b
l:
	aH = o + e<<4
	do = int32(*(*uint8)(unsafe.Add(b, uint32(aH)+8)))
	if do == 6 {
		goto bm
	}
	m.StepsLeft = a - 1
	bG = Fn4361(m, aH)
	b = m.M
	a = m.StepsLeft
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	A = bG
	aI = bG
bn:
	bH = f + k
	if c != 0 {
		goto bo
	}
bp:
	bK = *(*int32)(unsafe.Add(b, uint32(aI)+12))
	if uint32(bK) < uint32(aG) {
		goto bq
	}
	aJ = aG
br:
	if aJ != 0 {
		goto bs
	}
bt:
	X = e + 1
	Y = f + c
	if A == 0 {
		h = Y
		i = X
		goto b
	}
	dr = int32(*(*uint8)(unsafe.Add(b, uint32(A)+4)))
	if dr&64 != 0 {
		h = Y
		i = X
		goto b
	}
	ds = *(*int32)(unsafe.Add(b, uint32(A)))
	bL = ds - 1
	*(*int32)(unsafe.Add(b, uint32(A))) = bL
	if bL != 0 {
		h = Y
		i = X
		goto b
	}
	m.StepsLeft = a - 1
	Fn4610(m, A)
	b = m.M
	a = m.StepsLeft
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	h = Y
	i = X
	goto b
ay:
	bE = 1
	if c <= bE {
		goto bu
	}
	bF = c
bv:
	aG = bF - 1
	goto l
bu:
	bF = bE
	goto bv
bm:
	dp = *(*int32)(unsafe.Add(b, uint32(aH)))
	A = 0
	aI = dp
	goto bn
bo:
	if H != 90 {
		goto bw
	}
	bI = 0
bx:
	if H != 97 {
		goto by
	}
	bJ = 0
bz:
	base.MemoryFill(m, bH, bJ, c)
	goto bp
bw:
	bI = 32
	goto bx
by:
	bJ = bI
	goto bz
bq:
	aJ = bK
	goto br
bs:
	base.MemoryCopy(m, bH, aI+16, aJ)
	goto bt
be:
	dv = *(*int32)(unsafe.Add(b, uint32(aK)))
	B = 0
	Z = dv
	goto bf
bg:
	*(*int32)(unsafe.Add(b, uint32(d)+80)) = bN
	m.StepsLeft = a - 1
	Fn5906(m, 0, 2, 8472079, d+80)
	b = m.M
	a = m.StepsLeft
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	dz = *(*int32)(unsafe.Add(b, uint32(Z)+12))
	bO = dz
	goto bh
bi:
	bP = 4
	goto bj
bl:
	C = int32(*(*int8)(unsafe.Add(b, uint32(aM))))
	bR = C - 48
	if uint32(bR&255) < 10 {
		ab = bR
		goto g
	}
	if uint32((C-65)&255) <= 5 {
		goto bA
	}
	if uint32((C-97)&255) <= 5 {
		goto bB
	}
	*(*int32)(unsafe.Add(b, uint32(d)+68)) = C
	*(*int32)(unsafe.Add(b, uint32(d)+64)) = bN
	bS = 0
	m.StepsLeft = a - 1
	Fn5906(m, bS, 2, 8515469, d - -64)
	b = m.M
	a = m.StepsLeft
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	ab = bS
g:
	if bQ == 0 {
		goto bC
	}
	aP = 0
	bT = I + 1
	*(*uint8)(unsafe.Add(b, uint32(k+bT))) = uint8(aP)
	aQ = bT
	bU = aP
	bV = aP
bD:
	bW = 1
	dC = int32(int64(bV) | int64(ab<<(uint(aO)%32)))
	*(*uint8)(unsafe.Add(b, uint32(aQ+k))) = uint8(dC)
	aM = aM + bW
	aN = aN - bW
	aO = aO ^ 4
	I = aQ
	bQ = bU
	goto bk
bA:
	ab = C - 55
	goto g
bB:
	ab = C - 87
	goto g
bC:
	dB = int32(*(*uint8)(unsafe.Add(b, uint32(I+k))))
	aQ = I
	bU = 1
	bV = dB
	goto bD
bd:
	h = ad
	i = c + e - bY
	goto b
bb:
	h = ae
	i = c + e - b1
	goto b
a9:
	h = af
	i = c + e - b2
	goto b
a7:
	h = ag
	i = c + e - b4
	goto b
a3:
	h = ah
	i = c + e - b5
	goto b
a4:
	dZ = *(*float64)(unsafe.Add(b, uint32(J)))
	ch = dZ
	goto a5
aZ:
	h = ai
	i = c + e - b6
	goto b
a0:
	d1 = *(*float64)(unsafe.Add(b, uint32(K)))
	ci = d1
	goto a1
aV:
	h = aj
	i = c + e - b7
	goto b
aW:
	d3 = *(*float64)(unsafe.Add(b, uint32(L)))
	cj = d3
	goto aX
aR:
	h = ak
	i = c + e - ca
	goto b
aS:
	d5 = *(*float64)(unsafe.Add(b, uint32(N)))
	ck = d5
	goto aT
aN:
	h = al
	i = c + e - cb
	goto b
aO:
	d7 = *(*float64)(unsafe.Add(b, uint32(O)))
	cl = d7
	goto aP
aJ:
	h = am
	i = c + e - cc
	goto b
aK:
	d9 = *(*float64)(unsafe.Add(b, uint32(P)))
	cm = d9
	goto aL
aG:
	base.MemoryFill(m, f+k, int32(0), c)
	goto aH
aE:
	cf = cd
	goto aF
}
func Fn2214(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, cu, fX, fY, i, aM, cv, aN, cw, fZ, aO, cx, f0, cy, f1, cz int32
	var cA, cB, s, e, f2, cC, aP, f3, d, k, f4, O, aQ, P, aR, l int32
	var aS, cD, aT, cE, f5, aU, f6, cF, f7, cG, cH, cI, cJ, f8, aV, cK int32
	var aW, cL, f9, aX, ga, cM, gb, cN, cO, cP, gc, cQ, gd, ge, gf, gg int32
	var gh, Q, gi, gj, cR, gk, cS, R, gl, gm, cT, gn, cU, gp, gq, z int32
	var A, t, c, f, q, gr, al, gs, cV, cW, gt, cX, gu, gv, gw, aY int32
	var cY, B, gx, gy, cZ, c0, c1, aZ, c2, a0, c3, gz, am, gA, c4, gB int32
	var c5, c6, c7, gC, an, a1, ao, c8, a2, c9, da, db, ap, dc, n, a3 int32
	var S, r, dd, gD, gE, gF, gG, gH, gI, gJ, gK, u, de, H, gL, df int32
	var a4, gM, dg, a5, gN, dh, a6, gO, di, a7, gP, dj, a8, gQ, dk, dl int32
	var gR, a9, dm, gS, dn, do, aq, gT, ba, gU, gV, bb, dp, dq, dr, gW int32
	var bc, gX, ds, dt, bd, T, be, U, bf, du, gY, gZ, bg, dv, dw, dx int32
	var bh, bi, g0, g1, g2, dy, dz, dA, g3, g4, dB, ar, bj, dC, g, C int32
	var g5, as, g6, dD, g7, dE, g8, bk, dF, g9, bl, dG, D, ha, hb, dH int32
	var hc, dI, I, dJ, dK, bm, dL, bn, dM, hd, at, he, dN, hf, dO, dP int32
	var dQ, hg, dR, hh, bo, dS, dT, dU, bp, V, bq, W, br, dV, hi, hj int32
	var bs, dW, dX, dY, bt, bu, hk, hl, hm, dZ, d0, d1, d2, d3, d4, hn int32
	var bv, ho, d5, d6, hp, hq, hr, bw, hs, d7, d8, bx, X, by, Y, bz int32
	var d9, ht, hu, bA, ea, eb, ec, bB, bC, hv, hw, hx, ed, bD, ee, ef int32
	var eg, v, hy, bE, au, eh, ei, ej, bF, bG, bH, bI, hz, hA, ek, el int32
	var bJ, em, hB, en, eo, ep, eq, bK, bL, bM, bN, hC, hD, er, es, bO int32
	var hE, et, eu, hF, hG, hH, E, ev, hI, hJ, bP, bQ, hK, ew, bR, ex int32
	var av, aw, hL, ey, hM, hN, ez, bS, eA, bT, ax, hO, eB, bU, bV, eC int32
	var o, j, Z, eD, hP, hQ, hR, hS, hT, hU, hV, hW, w, eE, J, hX int32
	var eF, bW, hY, eG, bX, hZ, eH, bY, h0, eI, bZ, h1, eJ, b0, h2, eK int32
	var eL, h3, b1, eM, h4, eN, eO, ay, h5, b2, h6, h7, az, h8, eP, eQ int32
	var aa, x, h9, ab, eR, eS, eT, ia, aA, ib, b3, eU, b4, ac, ad, b5 int32
	var ic, id, eV, eW, eX, aB, aC, ie, ig, ih, ii, F, eY, ij, ik, b6 int32
	var b7, il, eZ, b8, e0, aD, aE, im, e1, in, io, e2, b9, e3, ca, e4 int32
	var ip, iq, cb, ae, cc, e5, cd, e6, ir, ce, is, e7, it, e8, e9, fa int32
	var iu, aF, fb, fc, cf, aG, iv, fd, fe, iw, aH, ix, aI, iy, ff, iz int32
	var fg, iA, fh, fi, fj, fk, cg, K, fl, iB, iC, ch, L, fm, iD, N int32
	var iE, iF, y, fn, iG, aJ, fo, fp, fq, ci, h, fr, af, iH, fs, cj int32
	var p, ck, ft, fu, iI, iJ, fv, cl, iK, ag, fw, fx, fy, aK, fz, cm int32
	var aL, fA, cn, fB, iL, fC, iM, fD, fE, co, fF, fG, fH, cp, iN, fI int32
	var iO, fJ, fK, cq, fL, fM, fN, iP, ah, iQ, iR, iS, fO, iT, fP, cr int32
	var ai, iU, iV, fQ, iW, fR, cs, aj, iX, iY, fS, iZ, fT, i0, fU, ct int32
	var i1, i2, i3, ak, i4, i5, fV, i6, fW int32
	_, _, _ = hG, hI, ij
	G = 0
	if l5 != 0 {
		goto aj
	}
	cu = 11248304
ak:
	fX = *(*int32)(unsafe.Add(a, uint32(cu)))
	fY = *(*int32)(unsafe.Add(a, uint32(fX)+12))
	if fY != 0 {
		goto al
	}
	if l5 != 0 {
		goto am
	}
	O = 936
an:
	aQ = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[36])))
	if aQ == 0 {
		goto r
	}
	P = *(*int32)(unsafe.Add(a, uint32(aQ)+12))
	if P == 0 {
		goto r
	}
	if l5 != 0 {
		goto ao
	}
	aR = 11248288
ap:
	if l5 != 0 {
		goto aq
	}
	l = 944
ar:
	aS = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[36])))
	if aS != 0 {
		goto as
	}
	aU = P
at:
	m.StepsLeft = b - 1
	Fn4634(m, aR, aU)
	a = m.M
	b = m.StepsLeft
	f6 = m.ExcPending
	if f6 != 0 {
		goto a
	}
	cF = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[36])))
	f7 = *(*int32)(unsafe.Add(a, uint32(cF)+12))
	cG = f7
	cH = cF
	cI = aU
au:
	if P != 0 {
		goto av
	}
aw:
	f8 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(f8)+12)) = cI
	aV = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[36])))
	if aV != 0 {
		goto ax
	}
	aX = l1
ay:
	m.StepsLeft = b - 1
	Fn4634(m, aR, aX)
	a = m.M
	b = m.StepsLeft
	ga = m.ExcPending
	if ga != 0 {
		goto a
	}
	cM = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[36])))
	gb = *(*int32)(unsafe.Add(a, uint32(cM)+12))
	cN = cM
	cO = aX
	cP = gb
az:
	if l1 != 0 {
		goto aA
	}
aB:
	gc = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(gc)+12)) = cO
	cQ = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[36])))
	gd = *(*int32)(unsafe.Add(a, uint32(cQ)+12))
	m.StepsLeft = b - 1
	ge = Fn4620(m, cQ+16, gd)
	a = m.M
	b = m.StepsLeft
	gf = m.ExcPending
	if gf != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = ge
	gg = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[36])))
	gh = *(*int32)(unsafe.Add(a, uint32(gg)+12))
	*(*int32)(unsafe.Add(a, uint32(l3))) = gh + l1
	Q = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[36])))
	if Q != 0 {
		goto aC
	}
aD:
	if l5 != 0 {
		goto aE
	}
	cS = 11248284
aF:
	*(*int32)(unsafe.Add(a, uint32(cS))) = 0
	R = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[36])))
	if R != 0 {
		goto aG
	}
aH:
	if l5 != 0 {
		goto aI
	}
	cU = 11248292
aJ:
	*(*int32)(unsafe.Add(a, uint32(cU))) = 0
	m.StepsLeft = b
	return
d:
	t = A
	c = aP
	f = z
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	switch t {
	case 0:
		goto aK
	case 1:
		goto aL
	case 2:
		goto aM
	case 3:
		goto aN
	case 4:
		goto aO
	case 5:
		goto aP
	default:
	}
	if d-f < 2 {
		goto h
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	ix = int32(*(*uint8)(unsafe.Add(a, uint32(aH)+uint32(_consts[37]))))
	if ix&32 != 0 {
		goto aQ
	}
	if 33 <= uint32(aH) {
		goto aR
	}
aS:
	N = f + 1
i:
	m.StepsLeft = b - 1
	Fn2215(m, e, f, N)
	a = m.M
	b = m.StepsLeft
	iE = m.ExcPending
	if iE != 0 {
		goto a
	}
	y = N
f:
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[36]))) = 2
	fq = y
aT:
	t = 3
	c = fq
	goto e
aU:
	z = aP
	A = 6
	goto d
aV:
	z = G
	A = 5
	goto d
aW:
	z = G
	A = 4
	goto d
aX:
	z = G
	A = 3
	goto d
aY:
	z = G
	A = 2
	goto d
aZ:
	z = G
	A = 1
	goto d
a0:
	z = G
	A = 0
	goto d
aj:
	cu = 11248168
	goto ak
al:
	if l5 != 0 {
		goto a1
	}
	i = 936
a2:
	aM = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[36])))
	if aM != 0 {
		goto a3
	}
	aO = l1
a4:
	if l5 != 0 {
		goto a5
	}
	cx = 11248280
a6:
	m.StepsLeft = b - 1
	Fn4634(m, cx, aO)
	a = m.M
	b = m.StepsLeft
	f0 = m.ExcPending
	if f0 != 0 {
		goto a
	}
	cy = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[36])))
	f1 = *(*int32)(unsafe.Add(a, uint32(cy)+12))
	cz = cy
	cA = aO
	cB = f1
a7:
	if l1 != 0 {
		goto a8
	}
a9:
	if l5 != 0 {
		goto ba
	}
	s = 912
bb:
	if l5 != 0 {
		goto bc
	}
	e = 11248256
bd:
	f2 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(f2)+12)) = cA
	cC = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[36])))
	aP = cC + 16
	f3 = *(*int32)(unsafe.Add(a, uint32(cC)+12))
	d = aP + f3
	if l5 != 0 {
		goto be
	}
	k = 976
bf:
	f4 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[36])))
	switch f4 {
	case 0:
		goto aZ
	case 1:
		goto aY
	case 2:
		goto aX
	case 3:
		goto aW
	case 4:
		goto aV
	case 5:
		goto aU
	default:
		goto a0
	}
a1:
	i = 800
	goto a2
a3:
	cv = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	aN = cv + l1
	if l5 != 0 {
		goto bg
	}
	cw = 940
bh:
	fZ = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[36])))
	if uint32(aN) < uint32(fZ) {
		cz = aM
		cA = aN
		cB = cv
		goto a7
	}
	aO = aN
	goto a4
bg:
	cw = 804
	goto bh
a5:
	cx = 11248144
	goto a6
a:
	m.StepsLeft = b
	return
a8:
	base.MemoryCopy(m, cz+cB+16, l0, l1)
	goto a9
ba:
	s = 776
	goto bb
bc:
	e = 11248120
	goto bd
be:
	k = 840
	goto bf
r:
	*(*int32)(unsafe.Add(a, uint32(l3))) = l1
	m.StepsLeft = b - 1
	gp = Fn4620(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	gq = m.ExcPending
	if gq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = gp
	m.StepsLeft = b
	return
am:
	O = 800
	goto an
ao:
	aR = 11248152
	goto ap
aq:
	l = 808
	goto ar
as:
	cD = *(*int32)(unsafe.Add(a, uint32(aS)+12))
	aT = cD + P
	if l5 != 0 {
		goto bi
	}
	cE = 948
bj:
	f5 = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[36])))
	if uint32(aT) < uint32(f5) {
		cG = cD
		cH = aS
		cI = aT
		goto au
	}
	aU = aT
	goto at
bi:
	cE = 812
	goto bj
av:
	cJ = 16
	base.MemoryCopy(m, cG+cH+cJ, aQ+cJ, P)
	goto aw
ax:
	cK = *(*int32)(unsafe.Add(a, uint32(aV)+12))
	aW = cK + l1
	if l5 != 0 {
		goto bk
	}
	cL = 948
bl:
	f9 = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[36])))
	if uint32(aW) < uint32(f9) {
		cN = aV
		cO = aW
		cP = cK
		goto az
	}
	aX = aW
	goto ay
bk:
	cL = 812
	goto bl
aA:
	base.MemoryCopy(m, cN+cP+16, l0, l1)
	goto aB
aC:
	gi = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+4)))
	if gi&64 != 0 {
		goto s
	}
	gj = *(*int32)(unsafe.Add(a, uint32(Q)))
	cR = gj - 1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cR
	if cR != 0 {
		goto s
	}
	m.StepsLeft = b - 1
	Fn4610(m, Q)
	a = m.M
	b = m.StepsLeft
	gk = m.ExcPending
	if gk != 0 {
		goto a
	}
s:
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[36]))) = 0
	goto aD
aE:
	cS = 11248148
	goto aF
aG:
	gl = int32(*(*uint8)(unsafe.Add(a, uint32(R)+4)))
	if gl&64 != 0 {
		goto t
	}
	gm = *(*int32)(unsafe.Add(a, uint32(R)))
	cT = gm - 1
	*(*int32)(unsafe.Add(a, uint32(R))) = cT
	if cT != 0 {
		goto t
	}
	m.StepsLeft = b - 1
	Fn4610(m, R)
	a = m.M
	b = m.StepsLeft
	gn = m.ExcPending
	if gn != 0 {
		goto a
	}
t:
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[36]))) = 0
	goto aH
aI:
	cU = 11248156
	goto aJ
b:
	fr = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[36])))
	if uint32(h) <= uint32(d) {
		goto bm
	}
	af = 0
bn:
	if af != 0 {
		goto bo
	}
	fs = fr
bp:
	*(*int32)(unsafe.Add(a, uint32(fs)+12)) = af
	if l5 != 0 {
		goto bq
	}
	cj = 11248288
br:
	if l5 != 0 {
		goto bs
	}
	p = 944
bt:
	ck = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[36])))
	if ck != 0 {
		goto bu
	}
	fu = 0
	m.StepsLeft = b - 1
	Fn4634(m, cj, fu)
	a = m.M
	b = m.StepsLeft
	iI = m.ExcPending
	if iI != 0 {
		goto a
	}
	iJ = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[36])))
	fv = 0
	*(*int32)(unsafe.Add(a, uint32(iJ)+12)) = fv
	cl = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[36])))
	if cl == fv {
		goto bv
	}
	iK = *(*int32)(unsafe.Add(a, uint32(cl)+12))
	ag = fu
	fw = iK
	fx = cl
bw:
	fy = 0
	*(*uint8)(unsafe.Add(a, uint32(fw+fx)+16)) = uint8(fy)
	aK = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[36])))
	if l4&12 == fy {
		fU = ag
		ct = aK
		goto bx
	}
	fz = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[36])))
	cm = fz + 16
	aL = *(*int32)(unsafe.Add(a, uint32(fz)+12))
	if aK == 0 {
		fD = ag
		fE = cm
		co = aL
		goto u
	}
	fA = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	cn = fA + aL
	if l5 != 0 {
		goto by
	}
	fB = 948
bz:
	iL = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[36])))
	if uint32(cn) < uint32(iL) {
		fJ = ag
		fK = cm
		cq = aL
		fL = aK
		fM = fA
		fN = cn
		goto bA
	}
	fF = ag
	fG = cm
	fH = aL
	cp = cn
bB:
	m.StepsLeft = b - 1
	Fn4634(m, cj, cp)
	a = m.M
	b = m.StepsLeft
	iN = m.ExcPending
	if iN != 0 {
		goto a
	}
	fI = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[36])))
	iO = *(*int32)(unsafe.Add(a, uint32(fI)+12))
	fJ = fF
	fK = fG
	cq = fH
	fL = fI
	fM = iO
	fN = cp
bA:
	if cq != 0 {
		goto bC
	}
bD:
	iP = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(iP)+12)) = fN
	ah = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[36])))
	iQ = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	iR = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+4)))
	if iR&64 != 0 {
		goto v
	}
	iS = *(*int32)(unsafe.Add(a, uint32(ah)))
	fO = iS - 1
	*(*int32)(unsafe.Add(a, uint32(ah))) = fO
	if fO != 0 {
		goto v
	}
	m.StepsLeft = b - 1
	Fn4610(m, ah)
	a = m.M
	b = m.StepsLeft
	iT = m.ExcPending
	if iT != 0 {
		goto a
	}
v:
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[36]))) = 0
	if l5 != 0 {
		goto bE
	}
	fP = 11248284
bF:
	*(*int32)(unsafe.Add(a, uint32(fP))) = 0
	if l5 != 0 {
		goto bG
	}
	cr = 928
bH:
	ai = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[36])))
	if ai != 0 {
		goto bI
	}
bJ:
	if l5 != 0 {
		goto bK
	}
	fR = 11248276
bL:
	*(*int32)(unsafe.Add(a, uint32(fR))) = 0
	if l5 != 0 {
		goto bM
	}
	cs = 984
bN:
	aj = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[36])))
	if aj != 0 {
		goto bO
	}
bP:
	if l5 != 0 {
		goto bQ
	}
	fT = 11248332
bR:
	*(*int32)(unsafe.Add(a, uint32(fT))) = 0
	i0 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[36])))
	fU = fJ + iQ
	ct = i0
bx:
	i1 = *(*int32)(unsafe.Add(a, uint32(ct)+12))
	m.StepsLeft = b - 1
	i2 = Fn4620(m, ct+16, i1)
	a = m.M
	b = m.StepsLeft
	i3 = m.ExcPending
	if i3 != 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[36])))
	if ak != 0 {
		goto bS
	}
bT:
	if l5 != 0 {
		goto bU
	}
	fW = 11248292
bV:
	*(*int32)(unsafe.Add(a, uint32(fW))) = 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = i2
	*(*int32)(unsafe.Add(a, uint32(l3))) = fU
	m.StepsLeft = b
	return
bW:
	h = f
	goto b
h:
	goto bW
k:
	t = 0
	c = ci
	goto e
bX:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	t = 1
	c = fp
	goto e
x:
	switch fo - 4 {
	case 0, 2, 3, 4:
		goto bX
	case 1:
		fq = aJ
		goto aT
	case 5:
		ci = aJ
		goto k
	default:
		fp = aJ
		goto w
	}
bY:
	fn = c + 1
	m.StepsLeft = b - 1
	Fn2215(m, e, c, fn)
	a = m.M
	b = m.StepsLeft
	iG = m.ExcPending
	if iG != 0 {
		goto a
	}
	aJ = fn
	fo = 9
	goto x
l:
	aG = cf + 1
bZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(d) <= uint32(aG) {
		h = c
		goto b
	}
	iv = int32(*(*uint8)(unsafe.Add(a, uint32(aG))))
	fd = aG + 1
	if iv == 32 {
		aG = fd
		goto bZ
	}
	fe = fd - 1
	m.StepsLeft = b - 1
	Fn2215(m, e, c, fe)
	a = m.M
	b = m.StepsLeft
	iw = m.ExcPending
	if iw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[36]))) = 5
	t = 6
	f = fe
	goto e
b0:
	if d3 != 32 {
		y = c
		goto f
	}
	aF = c + 2
b1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(d) <= uint32(aF) {
		h = c
		goto b
	}
	fb = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	fc = aF + 1
	if fb == 32 {
		aF = fc
		goto b1
	}
	if fb != 61 {
		y = c
		goto f
	}
	cf = fc - 1
	goto l
y:
	d6 = d5 + 1
	m.StepsLeft = b - 1
	Fn2215(m, e, g, d6)
	a = m.M
	b = m.StepsLeft
	hp = m.ExcPending
	if hp != 0 {
		goto a
	}
	hq = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[36])))
	hr = *(*int32)(unsafe.Add(a, uint32(hq)+12))
	if hr == 0 {
		goto c
	}
	bw = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[36])))
	hs = *(*int32)(unsafe.Add(a, uint32(bw)+12))
	if hs != 4 {
		goto c
	}
	d7 = 8461290
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(bw+16))))
	if d8 != 0 {
		goto b2
	}
	ec = d7
b3:
	bB = ec
	bC = 0
z:
	m.StepsLeft = b - 1
	hv = Fn6049(m, bC)
	a = m.M
	b = m.StepsLeft
	hw = int32(*(*uint8)(unsafe.Add(a, uint32(bB))))
	m.StepsLeft = b - 1
	hx = Fn6049(m, hw)
	a = m.M
	b = m.StepsLeft
	if hv-hx != 0 {
		goto c
	}
	if l5 != 0 {
		goto b4
	}
	ed = 11248328
b5:
	bD = *(*int32)(unsafe.Add(a, uint32(ed)))
	if bD == 0 {
		goto j
	}
	ee = *(*int32)(unsafe.Add(a, uint32(bD)+12))
	if ee == 0 {
		goto j
	}
	if l5 != 0 {
		goto b6
	}
	ef = 11248324
b7:
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	m.StepsLeft = b - 1
	v = Fn187(m, bD+16, ee)
	a = m.M
	b = m.StepsLeft
	hy = m.ExcPending
	if hy != 0 {
		goto a
	}
	if v == 0 {
		goto c
	}
	if eg != 0 {
		goto b8
	}
	bE = 11248348
b9:
	au = *(*int32)(unsafe.Add(a, uint32(v)))
	if au == 0 {
		goto m
	}
	eh = *(*int32)(unsafe.Add(a, uint32(au)+12))
	if eh == 4 {
		goto ca
	}
	en = au
	eo = eh
cb:
	if eo == 5 {
		goto cc
	}
cd:
	m.StepsLeft = b - 1
	Fn186(m, v)
	a = m.M
	b = m.StepsLeft
	hE = m.ExcPending
	if hE != 0 {
		goto a
	}
c:
	ci = d6
	goto k
A:
	m.StepsLeft = b - 1
	Fn2215(m, e, g, bv)
	a = m.M
	b = m.StepsLeft
	ho = m.ExcPending
	if ho != 0 {
		goto a
	}
	ci = bv
	goto k
ce:
	d4 = g + 1
	hn = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if hn == 62 {
		d5 = d4
		goto y
	}
	bv = d4
	goto A
n:
	bv = g + 1
	goto A
B:
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[36]))) = 3
	t = 4
	c = g
	goto e
cf:
	if 26 <= uint32((C-97)&255) {
		goto n
	}
	goto B
aP:
	if d-c < 2 {
		h = c
		goto b
	}
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if d2 == 61 {
		cf = c
		goto l
	}
	if d2 != 32 {
		y = c
		goto f
	}
	d3 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if d3 != 61 {
		goto b0
	}
	cf = c + 1
	goto l
aO:
	if uint32(d) <= uint32(c) {
		h = c
		goto b
	}
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if base.B2i32(65 <= uint32(bk))&(base.B2i32(uint32(bk) < 91)|base.B2i32(uint32((bk-97)&255) <= 25)) == 0 {
		goto cg
	}
	bl = 0
ch:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dG = bl + c + 1
	if uint32(d) <= uint32(dG) {
		h = c
		goto b
	}
	D = bl + 1
	ha = int32(*(*uint8)(unsafe.Add(a, uint32(dG))))
	hb = int32(*(*int8)(unsafe.Add(a, uint32(ha)+uint32(_consts[38]))))
	if hb < 0 {
		bl = D
		goto ch
	}
	dH = D + c
	m.StepsLeft = b - 1
	Fn2215(m, e, c, dH)
	a = m.M
	b = m.StepsLeft
	hc = m.ExcPending
	if hc != 0 {
		goto a
	}
	if l5 != 0 {
		goto ci
	}
	dI = 11248264
cj:
	if l5 != 0 {
		goto ck
	}
	I = 920
cl:
	dJ = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[36])))
	if dJ == 0 {
		at = D
		goto C
	}
	dK = 0
	*(*int32)(unsafe.Add(a, uint32(dJ)+12)) = dK
	bm = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[36])))
	if bm == dK {
		at = D
		goto C
	}
	dL = *(*int32)(unsafe.Add(a, uint32(bm)+12))
	bn = dL + D
	if l5 != 0 {
		goto cm
	}
	dM = 924
cn:
	hd = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[36])))
	if uint32(bn) < uint32(hd) {
		dO = bn
		dP = bm
		dQ = dL
		goto co
	}
	at = bn
C:
	m.StepsLeft = b - 1
	Fn4634(m, dI, at)
	a = m.M
	b = m.StepsLeft
	he = m.ExcPending
	if he != 0 {
		goto a
	}
	dN = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[36])))
	hf = *(*int32)(unsafe.Add(a, uint32(dN)+12))
	dO = at
	dP = dN
	dQ = hf
co:
	if D != 0 {
		goto cp
	}
cq:
	hg = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(hg)+12)) = dO
	if l5 != 0 {
		goto cr
	}
	dR = 992
cs:
	hh = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[36])))
	if hh == 1 {
		goto ct
	}
cu:
	d0 = 0
cv:
	if l5 != 0 {
		goto cw
	}
	d1 = 11248340
cx:
	*(*int32)(unsafe.Add(a, uint32(d1))) = d0
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[36]))) = 4
	t = 5
	c = dH
	goto e
aN:
	if l5 != 0 {
		goto cy
	}
	ar = 944
cz:
	if l5 != 0 {
		goto cA
	}
	bj = 952
cB:
	if l5 != 0 {
		goto cC
	}
	dC = 11248288
cD:
	g = c
cE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if d-g < 2 {
		h = g
		goto b
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	g5 = int32(*(*int8)(unsafe.Add(a, uint32(C)+uint32(_consts[39]))))
	if g5 < 0 {
		goto cF
	}
	if uint32(C) <= 62 {
		goto cG
	}
	if 90 < uint32(C) {
		goto cf
	}
	if uint32(C) <= 64 {
		goto n
	}
	goto B
aM:
	if uint32(d) <= uint32(c) {
		h = c
		goto b
	}
	gv = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	gw = int32(*(*int8)(unsafe.Add(a, uint32(gv)+uint32(_consts[40]))))
	if 0 <= gw {
		goto bY
	}
	aY = 0
cH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cY = aY + c + 1
	if uint32(d) <= uint32(cY) {
		h = c
		goto b
	}
	B = aY + 1
	gx = int32(*(*uint8)(unsafe.Add(a, uint32(cY))))
	gy = int32(*(*int8)(unsafe.Add(a, uint32(gx)+uint32(_consts[40]))))
	if gy < 0 {
		aY = B
		goto cH
	}
	cZ = B + c
	c0 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[36])))
	if c0 == 0 {
		am = B
		goto D
	}
	c1 = 0
	*(*int32)(unsafe.Add(a, uint32(c0)+12)) = c1
	aZ = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[36])))
	if aZ == c1 {
		am = B
		goto D
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(aZ)+12))
	a0 = c2 + B
	if l5 != 0 {
		goto cI
	}
	c3 = 916
cJ:
	gz = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[36])))
	if uint32(a0) < uint32(gz) {
		c5 = a0
		c6 = aZ
		c7 = c2
		goto cK
	}
	am = a0
D:
	m.StepsLeft = b - 1
	Fn4634(m, e, am)
	a = m.M
	b = m.StepsLeft
	gA = m.ExcPending
	if gA != 0 {
		goto a
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[36])))
	gB = *(*int32)(unsafe.Add(a, uint32(c4)+12))
	c5 = am
	c6 = c4
	c7 = gB
cK:
	if B != 0 {
		goto cL
	}
cM:
	gC = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(gC)+12)) = c5
	an = 16
cN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[36])))
	ao = *(*int32)(unsafe.Add(a, uint32(a1)+12))
	if uint32(an-16) < uint32(ao) {
		goto cO
	}
	if l5 != 0 {
		goto cP
	}
	da = 1000
cQ:
	db = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[36])))
	ap = a1 + 16
	dc = 0
	n = 5381
	a3 = dc
	S = dc
cR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = ap + a3
	dd = ao + S
	if 8 <= uint32(dd) {
		goto cS
	}
	H = ap - S
	switch dd - 1 {
	case 0:
		goto cT
	case 1:
		dj = n
		a8 = H
		goto E
	case 2:
		goto cU
	case 3:
		dh = n
		a6 = H
		goto F
	case 4:
		goto cV
	case 5:
		df = n
		a4 = H
		goto G
	case 6:
		goto cW
	default:
		a9 = n
	}
cX:
	dm = *(*int32)(unsafe.Add(a, uint32(db)+16))
	gS = *(*int32)(unsafe.Add(a, uint32(db)+12))
	dn = dm + (gS|a9)<<2
cY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	if do == -1 {
		goto cZ
	}
	aq = do + dm
	gT = *(*int32)(unsafe.Add(a, uint32(aq)+16))
	if gT != a9|-2147483648 {
		goto o
	}
	ba = *(*int32)(unsafe.Add(a, uint32(aq)+20))
	if ba == 0 {
		goto o
	}
	gU = *(*int32)(unsafe.Add(a, uint32(ba)+12))
	if gU != ao {
		goto o
	}
	m.StepsLeft = b - 1
	gV = Fn6131(m, ba+16, ap, ao)
	a = m.M
	b = m.StepsLeft
	if gV == 0 {
		bb = aq
		goto H
	}
o:
	dn = aq + 12
	goto cY
aL:
	q = c
c0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(d) <= uint32(q) {
		h = q
		goto b
	}
	gr = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if gr != 60 {
		goto c1
	}
	cX = q + 1
	m.StepsLeft = b - 1
	Fn2215(m, e, q, cX)
	a = m.M
	b = m.StepsLeft
	gu = m.ExcPending
	if gu != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[36]))) = 1
	t = 2
	c = cX
	goto e
aK:
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[36]))) = 0
	fp = c
	goto w
c1:
	al = q + 1
c2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(d) <= uint32(al) {
		h = q
		goto b
	}
	gs = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	cV = al + 1
	if gs != 60 {
		al = cV
		goto c2
	}
	cW = cV - 1
	m.StepsLeft = b - 1
	Fn2215(m, e, q, cW)
	a = m.M
	b = m.StepsLeft
	gt = m.ExcPending
	if gt != 0 {
		goto a
	}
	q = cW
	goto c0
cI:
	c3 = 780
	goto cJ
cL:
	base.MemoryCopy(m, c6+c7+16, c, B)
	goto cM
cO:
	c8 = a1 + an
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(c8))))
	if uint32(a2-65) < 26 {
		goto c3
	}
	c9 = a2
c4:
	*(*uint8)(unsafe.Add(a, uint32(c8))) = uint8(c9)
	an = an + 1
	goto cN
c3:
	c9 = a2 | 32
	goto c4
I:
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[36]))) = dA
	m.StepsLeft = b - 1
	Fn2215(m, e, c, cZ)
	a = m.M
	b = m.StepsLeft
	g3 = m.ExcPending
	if g3 != 0 {
		goto a
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[36])))
	if g4 != 0 {
		goto c5
	}
	dB = 3
c6:
	aJ = cZ
	fo = dB
	goto x
cP:
	da = 864
	goto cQ
c7:
	if bb == 0 {
		goto c8
	}
	if l5 != 0 {
		goto c9
	}
	dr = 11248316
da:
	gW = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = gW
	bc = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[36])))
	gX = *(*int32)(unsafe.Add(a, uint32(bc)+12))
	if gX != 4 {
		goto J
	}
	ds = 8461290
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(bc+16))))
	if dt != 0 {
		goto db
	}
	dx = ds
dc:
	bh = dx
	bi = 0
K:
	m.StepsLeft = b - 1
	g0 = Fn6049(m, bi)
	a = m.M
	b = m.StepsLeft
	g1 = int32(*(*uint8)(unsafe.Add(a, uint32(bh))))
	m.StepsLeft = b - 1
	g2 = Fn6049(m, g1)
	a = m.M
	b = m.StepsLeft
	if g0-g2 != 0 {
		goto J
	}
	if l5 != 0 {
		goto dd
	}
	dy = 11248336
de:
	*(*int32)(unsafe.Add(a, uint32(dy))) = 1
df:
	dA = 2
	goto I
cS:
	gD = int32(*(*int8)(unsafe.Add(a, uint32(r+7))))
	gE = int32(*(*int8)(unsafe.Add(a, uint32(r+6))))
	gF = int32(*(*int8)(unsafe.Add(a, uint32(r+5))))
	gG = int32(*(*int8)(unsafe.Add(a, uint32(r+4))))
	gH = int32(*(*int8)(unsafe.Add(a, uint32(r+3))))
	gI = int32(*(*int8)(unsafe.Add(a, uint32(r+2))))
	gJ = int32(*(*int8)(unsafe.Add(a, uint32(r+1))))
	gK = int32(*(*int8)(unsafe.Add(a, uint32(r))))
	u = 33
	de = 8
	n = gD + (gE+(gF+(gG+(gH+(gI+(gJ+(gK+n*u)*u)*u)*u)*u)*u)*u)*u
	a3 = a3 + de
	S = S - de
	goto cR
L:
	gR = int32(*(*int8)(unsafe.Add(a, uint32(dl))))
	a9 = gR + dk*33
	goto cX
E:
	gQ = int32(*(*int8)(unsafe.Add(a, uint32(a8))))
	dk = gQ + dj*33
	dl = a8 + 1
	goto L
M:
	gP = int32(*(*int8)(unsafe.Add(a, uint32(a7))))
	dj = gP + di*33
	a8 = a7 + 1
	goto E
F:
	gO = int32(*(*int8)(unsafe.Add(a, uint32(a6))))
	di = gO + dh*33
	a7 = a6 + 1
	goto M
N:
	gN = int32(*(*int8)(unsafe.Add(a, uint32(a5))))
	dh = gN + dg*33
	a6 = a5 + 1
	goto F
G:
	gM = int32(*(*int8)(unsafe.Add(a, uint32(a4))))
	dg = gM + df*33
	a5 = a4 + 1
	goto N
cW:
	gL = int32(*(*int8)(unsafe.Add(a, uint32(r))))
	df = gL + n*33
	a4 = ap - S + 1
	goto G
cT:
	dk = n
	dl = H
	goto L
cU:
	di = n
	a7 = H
	goto M
cV:
	dg = n
	a5 = H
	goto N
H:
	goto c7
cZ:
	bb = 0
	goto H
c8:
	if l5 != 0 {
		goto dg
	}
	dp = 11248316
dh:
	dq = 0
	*(*int32)(unsafe.Add(a, uint32(dp))) = dq
	dA = dq
	goto I
dg:
	dp = 11248180
	goto dh
c9:
	dr = 11248180
	goto da
J:
	if l5 != 0 {
		goto di
	}
	dz = 11248336
dj:
	*(*int32)(unsafe.Add(a, uint32(dz))) = 0
	goto df
db:
	bd = bc + 17
	T = ds
	be = 3
	U = dt
dk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	du = 0
	if base.B2i32(bf == du)|base.B2i32(be == du) != 0 {
		bh = T
		bi = U
		goto K
	}
	if U != bf {
		goto dl
	}
dm:
	bg = 1
	dv = T + bg
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(bd))))
	if dw != 0 {
		bd = bd + bg
		T = dv
		be = be - bg
		U = dw
		goto dk
	}
	dx = dv
	goto dc
dl:
	m.StepsLeft = b - 1
	gY = Fn6049(m, U)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	gZ = Fn6049(m, bf)
	a = m.M
	b = m.StepsLeft
	if gY != gZ {
		bh = T
		bi = U
		goto K
	}
	goto dm
dd:
	dy = 11248200
	goto de
di:
	dz = 11248200
	goto dj
c5:
	dB = 5
	goto c6
cy:
	ar = 808
	goto cz
cA:
	bj = 816
	goto cB
cC:
	dC = 11248152
	goto cD
cF:
	as = g + 1
dn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(d) <= uint32(as) {
		h = g
		goto b
	}
	g6 = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	dD = as + 1
	g7 = int32(*(*int8)(unsafe.Add(a, uint32(g6)+uint32(_consts[39]))))
	if g7 < 0 {
		as = dD
		goto dn
	}
	dE = dD - 1
	m.StepsLeft = b - 1
	Fn2215(m, e, g, dE)
	a = m.M
	b = m.StepsLeft
	g8 = m.ExcPending
	if g8 != 0 {
		goto a
	}
	g = dE
	goto cE
cG:
	if C == 47 {
		goto ce
	}
	if C != 62 {
		goto n
	}
	d5 = g
	goto y
cg:
	dF = c + 1
	m.StepsLeft = b - 1
	Fn2215(m, e, c, dF)
	a = m.M
	b = m.StepsLeft
	g9 = m.ExcPending
	if g9 != 0 {
		goto a
	}
	y = dF
	goto f
ci:
	dI = 11248128
	goto cj
ck:
	I = 784
	goto cl
cm:
	dM = 788
	goto cn
cp:
	base.MemoryCopy(m, dP+dQ+16, c, D)
	goto cq
cr:
	dR = 856
	goto cs
ct:
	bo = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[36])))
	dS = 8453056
	dT = *(*int32)(unsafe.Add(a, uint32(bo)+12))
	if dT == 0 {
		goto do
	}
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(bo+16))))
	if dU != 0 {
		goto dp
	}
	dY = dS
dq:
	bt = dY
	bu = 0
O:
	m.StepsLeft = b - 1
	hk = Fn6049(m, bu)
	a = m.M
	b = m.StepsLeft
	hl = int32(*(*uint8)(unsafe.Add(a, uint32(bt))))
	m.StepsLeft = b - 1
	hm = Fn6049(m, hl)
	a = m.M
	b = m.StepsLeft
	dZ = hk - hm
dr:
	if dZ == 0 {
		d0 = 1
		goto cv
	}
	goto cu
do:
	dZ = 0
	goto dr
dp:
	bp = bo + 17
	V = dS
	bq = dT - 1
	W = dU
ds:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	br = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	dV = 0
	if base.B2i32(br == dV)|base.B2i32(bq == dV) != 0 {
		bt = V
		bu = W
		goto O
	}
	if W != br {
		goto dt
	}
du:
	bs = 1
	dW = V + bs
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(bp))))
	if dX != 0 {
		bp = bp + bs
		V = dW
		bq = bq - bs
		W = dX
		goto ds
	}
	dY = dW
	goto dq
dt:
	m.StepsLeft = b - 1
	hi = Fn6049(m, W)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	hj = Fn6049(m, br)
	a = m.M
	b = m.StepsLeft
	if hi != hj {
		bt = V
		bu = W
		goto O
	}
	goto du
cw:
	d1 = 11248204
	goto cx
b2:
	bx = bw + 17
	X = d7
	by = 3
	Y = d8
dv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	d9 = 0
	if base.B2i32(bz == d9)|base.B2i32(by == d9) != 0 {
		bB = X
		bC = Y
		goto z
	}
	if Y != bz {
		goto dw
	}
dx:
	bA = 1
	ea = X + bA
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(bx))))
	if eb != 0 {
		bx = bx + bA
		X = ea
		by = by - bA
		Y = eb
		goto dv
	}
	ec = ea
	goto b3
dw:
	m.StepsLeft = b - 1
	ht = Fn6049(m, Y)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	hu = Fn6049(m, bz)
	a = m.M
	b = m.StepsLeft
	if ht != hu {
		bB = X
		bC = Y
		goto z
	}
	goto dx
j:
	cb = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[36])))
	if cb == 0 {
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(cb)+12))
	if ae == 0 {
		goto c
	}
	cc = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[36])))
	if cc != 0 {
		goto dy
	}
	ce = ae
dz:
	m.StepsLeft = b - 1
	Fn4634(m, dC, ce)
	a = m.M
	b = m.StepsLeft
	is = m.ExcPending
	if is != 0 {
		goto a
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[36])))
	it = *(*int32)(unsafe.Add(a, uint32(e7)+12))
	e8 = ce
	e9 = it
	fa = e7
dA:
	if ae != 0 {
		goto dB
	}
dC:
	iu = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(iu)+12)) = e8
	goto c
b4:
	ed = 11248192
	goto b5
b6:
	ef = 11248188
	goto b7
b8:
	bE = 11248212
	goto b9
m:
	et = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if et == 0 {
		goto P
	}
	if eg != 0 {
		goto dD
	}
	eu = 1028
dE:
	hF = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[36])))
	if hF != 0 {
		goto g
	}
	hG = 11252608
	hH = *(*int32)(unsafe.Add(a, _consts[41]))
	E = *(*int32)(unsafe.Add(a, uint32(hH)+288))
	ev = *(*int32)(unsafe.Add(a, uint32(E)+8))
	if ev == 0 {
		goto dF
	}
	bP = ev
dG:
	bQ = *(*int32)(unsafe.Add(a, _consts[42]))
	hK = *(*int32)(unsafe.Add(a, _consts[43]))
	ew = *(*int32)(unsafe.Add(a, uint32(bQ+(hK|bP)<<2)))
	if ew == -1 {
		goto Q
	}
	bR = ew + bQ
	ex = *(*int32)(unsafe.Add(a, uint32(bR)+20))
	if ex == E {
		bT = bR
		goto R
	}
	av = bR
	aw = ex
dH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hL = *(*int32)(unsafe.Add(a, uint32(av)+16))
	if base.B2i32(aw == 0)|base.B2i32(hL != bP) != 0 {
		goto S
	}
	ey = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	hM = *(*int32)(unsafe.Add(a, uint32(E)+12))
	if ey != hM {
		goto S
	}
	m.StepsLeft = b - 1
	hN = Fn6131(m, aw+16, E+16, ey)
	a = m.M
	b = m.StepsLeft
	if hN == 0 {
		bT = av
		goto R
	}
S:
	ez = *(*int32)(unsafe.Add(a, uint32(av)+12))
	if ez == -1 {
		goto Q
	}
	bS = ez + bQ
	eA = *(*int32)(unsafe.Add(a, uint32(bS)+20))
	if eA != E {
		av = bS
		aw = eA
		goto dH
	}
	bT = bS
R:
	ax = bT
dI:
	if ax == 0 {
		goto g
	}
	hO = int32(*(*uint8)(unsafe.Add(a, uint32(ax)+8)))
	if hO != 7 {
		goto g
	}
	eB = *(*int32)(unsafe.Add(a, uint32(ax)))
	bU = 8520324
	bV = 9
	eC = 0
	o = 5381
	j = eC
	Z = eC
dJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eD = bV + Z
	if 8 <= uint32(eD) {
		goto dK
	}
	J = bU - Z
	switch eD - 1 {
	case 0:
		goto dL
	case 1:
		eJ = o
		b0 = J
		goto T
	case 2:
		goto dM
	case 3:
		eH = o
		bY = J
		goto U
	case 4:
		goto dN
	case 5:
		eF = o
		bW = J
		goto V
	case 6:
		goto dO
	default:
		b1 = o
	}
dP:
	eM = *(*int32)(unsafe.Add(a, uint32(eB)+16))
	h4 = *(*int32)(unsafe.Add(a, uint32(eB)+12))
	eN = eM + (h4|b1)<<2
dQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	if eO == -1 {
		goto dR
	}
	ay = eO + eM
	h5 = *(*int32)(unsafe.Add(a, uint32(ay)+16))
	if h5 != b1|-2147483648 {
		goto p
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(ay)+20))
	if b2 == 0 {
		goto p
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(b2)+12))
	if h6 != bV {
		goto p
	}
	m.StepsLeft = b - 1
	h7 = Fn6131(m, b2+16, bU, bV)
	a = m.M
	b = m.StepsLeft
	if h7 == 0 {
		az = ay
		goto W
	}
p:
	eN = ay + 12
	goto dQ
ca:
	ei = au + 16
	ej = 8446967
	if ei == ej {
		goto dS
	}
	bF = ei
	bG = ej
	bH = 4
dT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bH == 0 {
		goto dU
	}
	bI = 1
	hz = int32(*(*uint8)(unsafe.Add(a, uint32(bG))))
	hA = int32(*(*uint8)(unsafe.Add(a, uint32(bF))))
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(hA)+uint32(_consts[6]))))
	el = int32(*(*uint8)(unsafe.Add(a, uint32(hz)+uint32(_consts[6]))))
	if ek == el {
		bF = bF + bI
		bG = bG + bI
		bH = bH - bI
		goto dT
	}
	bJ = ek - el
X:
	if bJ == 0 {
		goto m
	}
	em = *(*int32)(unsafe.Add(a, uint32(v)))
	hB = *(*int32)(unsafe.Add(a, uint32(em)+12))
	en = em
	eo = hB
	goto cb
dS:
	bJ = 0
	goto X
dU:
	bJ = 0
	goto X
cc:
	ep = en + 16
	eq = 8418514
	if ep == eq {
		goto dV
	}
	bK = ep
	bL = eq
	bM = 5
dW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bM == 0 {
		goto dX
	}
	bN = 1
	hC = int32(*(*uint8)(unsafe.Add(a, uint32(bL))))
	hD = int32(*(*uint8)(unsafe.Add(a, uint32(bK))))
	er = int32(*(*uint8)(unsafe.Add(a, uint32(hD)+uint32(_consts[6]))))
	es = int32(*(*uint8)(unsafe.Add(a, uint32(hC)+uint32(_consts[6]))))
	if er == es {
		bK = bK + bN
		bL = bL + bN
		bM = bM - bN
		goto dW
	}
	bO = er - es
Y:
	if bO == 0 {
		goto m
	}
	goto cd
dV:
	bO = 0
	goto Y
dX:
	bO = 0
	goto Y
P:
	m.StepsLeft = b - 1
	Fn186(m, v)
	a = m.M
	b = m.StepsLeft
	iq = m.ExcPending
	if iq != 0 {
		goto a
	}
	goto j
g:
	F = *(*int32)(unsafe.Add(a, uint32(v)+12))
	eY = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if eY == 0 {
		goto dY
	}
	b6 = eY
dZ:
	b7 = *(*int32)(unsafe.Add(a, uint32(bE)+16))
	il = *(*int32)(unsafe.Add(a, uint32(bE)+12))
	eZ = *(*int32)(unsafe.Add(a, uint32(b7+(il|b6)<<2)))
	if eZ == -1 {
		goto Z
	}
	b8 = eZ + b7
	e0 = *(*int32)(unsafe.Add(a, uint32(b8)+20))
	if e0 == F {
		ca = b8
		goto aa
	}
	aD = b8
	aE = e0
d0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	im = *(*int32)(unsafe.Add(a, uint32(aD)+16))
	if base.B2i32(aE == 0)|base.B2i32(im != b6) != 0 {
		goto ab
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	in = *(*int32)(unsafe.Add(a, uint32(F)+12))
	if e1 != in {
		goto ab
	}
	m.StepsLeft = b - 1
	io = Fn6131(m, aE+16, F+16, e1)
	a = m.M
	b = m.StepsLeft
	if io == 0 {
		ca = aD
		goto aa
	}
ab:
	e2 = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	if e2 == -1 {
		goto Z
	}
	b9 = e2 + b7
	e3 = *(*int32)(unsafe.Add(a, uint32(b9)+20))
	if e3 != F {
		aD = b9
		aE = e3
		goto d0
	}
	ca = b9
aa:
	e4 = ca
d1:
	m.StepsLeft = b - 1
	Fn186(m, v)
	a = m.M
	b = m.StepsLeft
	ip = m.ExcPending
	if ip != 0 {
		goto a
	}
	if e4 == 0 {
		goto c
	}
	goto j
dD:
	eu = 892
	goto dE
dF:
	m.StepsLeft = b - 1
	hI = Fn4509(m, E)
	a = m.M
	b = m.StepsLeft
	hJ = *(*int32)(unsafe.Add(a, uint32(E)+8))
	bP = hJ
	goto dG
Q:
	ax = 0
	goto dI
d2:
	if az == 0 {
		goto g
	}
	h8 = int32(*(*uint8)(unsafe.Add(a, uint32(az)+8)))
	if h8 != 6 {
		goto g
	}
	eP = et + 16
	eQ = *(*int32)(unsafe.Add(a, uint32(az)))
	aa = *(*int32)(unsafe.Add(a, uint32(eQ)+12))
	m.StepsLeft = b - 1
	x = Fn4609(m, aa&-8+24)
	a = m.M
	b = m.StepsLeft
	h9 = m.ExcPending
	if h9 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = aa
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(x))) = 94489280513
	ab = x + 16
	if aa != 0 {
		goto d3
	}
d4:
	eR = 0
	*(*uint8)(unsafe.Add(a, uint32(ab+aa))) = uint8(eR)
	eS = 58
	m.StepsLeft = b - 1
	eT = Fn6136(m, ab, eS)
	a = m.M
	b = m.StepsLeft
	ia = int32(*(*uint8)(unsafe.Add(a, uint32(eT))))
	if ia == eS {
		goto d5
	}
	aA = eR
d6:
	if aA != 0 {
		goto d7
	}
d8:
	b3 = 0
	eU = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if eU == b3 {
		aB = eP
		aC = b3
		goto q
	}
	b4 = x + 17
	ac = eP
	ad = eU
d9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	if b5 == 0 {
		goto ea
	}
	if ad == b5 {
		goto ac
	}
	m.StepsLeft = b - 1
	ic = Fn6049(m, ad)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	id = Fn6049(m, b5)
	a = m.M
	b = m.StepsLeft
	if ic == id {
		goto ac
	}
	aB = ac
	aC = ad
q:
	m.StepsLeft = b - 1
	ie = Fn6049(m, aC)
	a = m.M
	b = m.StepsLeft
	ig = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	m.StepsLeft = b - 1
	ih = Fn6049(m, ig)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(x))) = 0
	m.StepsLeft = b - 1
	Fn4610(m, x)
	a = m.M
	b = m.StepsLeft
	ii = m.ExcPending
	if ii != 0 {
		goto a
	}
	if ie-ih == 0 {
		goto P
	}
	goto g
dK:
	hP = int32(*(*int8)(unsafe.Add(a, uint32(j)+uint32(_consts[44]))))
	hQ = int32(*(*int8)(unsafe.Add(a, uint32(j)+uint32(_consts[45]))))
	hR = int32(*(*int8)(unsafe.Add(a, uint32(j)+uint32(_consts[46]))))
	hS = int32(*(*int8)(unsafe.Add(a, uint32(j)+uint32(_consts[47]))))
	hT = int32(*(*int8)(unsafe.Add(a, uint32(j)+uint32(_consts[48]))))
	hU = int32(*(*int8)(unsafe.Add(a, uint32(j)+uint32(_consts[49]))))
	hV = int32(*(*int8)(unsafe.Add(a, uint32(j)+uint32(_consts[50]))))
	hW = int32(*(*int8)(unsafe.Add(a, uint32(j)+uint32(_consts[51]))))
	w = 33
	eE = 8
	o = hP + (hQ+(hR+(hS+(hT+(hU+(hV+(hW+o*w)*w)*w)*w)*w)*w)*w)*w
	j = j + eE
	Z = Z - eE
	goto dJ
ad:
	h3 = int32(*(*int8)(unsafe.Add(a, uint32(eL))))
	b1 = h3 + eK*33
	goto dP
T:
	h2 = int32(*(*int8)(unsafe.Add(a, uint32(b0))))
	eK = h2 + eJ*33
	eL = b0 + 1
	goto ad
ae:
	h1 = int32(*(*int8)(unsafe.Add(a, uint32(bZ))))
	eJ = h1 + eI*33
	b0 = bZ + 1
	goto T
U:
	h0 = int32(*(*int8)(unsafe.Add(a, uint32(bY))))
	eI = h0 + eH*33
	bZ = bY + 1
	goto ae
af:
	hZ = int32(*(*int8)(unsafe.Add(a, uint32(bX))))
	eH = hZ + eG*33
	bY = bX + 1
	goto U
V:
	hY = int32(*(*int8)(unsafe.Add(a, uint32(bW))))
	eG = hY + eF*33
	bX = bW + 1
	goto af
dO:
	hX = int32(*(*int8)(unsafe.Add(a, uint32(j)+uint32(_consts[51]))))
	eF = hX + o*33
	bW = bU - Z + 1
	goto V
dL:
	eK = o
	eL = J
	goto ad
dM:
	eI = o
	bZ = J
	goto ae
dN:
	eG = o
	bX = J
	goto af
W:
	goto d2
dR:
	az = 0
	goto W
d3:
	base.MemoryCopy(m, ab, eQ+16, aa)
	goto d4
d5:
	aA = eT
	goto d6
d7:
	ib = 0
	*(*uint8)(unsafe.Add(a, uint32(aA))) = uint8(ib)
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = aA - ab
	goto d8
eb:
	aB = eW
	aC = b3
	goto q
ea:
	aB = ac
	aC = ad
	goto q
ac:
	eV = 1
	eW = ac + eV
	eX = int32(*(*uint8)(unsafe.Add(a, uint32(b4))))
	if eX != 0 {
		b4 = b4 + eV
		ac = eW
		ad = eX
		goto d9
	}
	goto eb
dY:
	m.StepsLeft = b - 1
	ij = Fn4509(m, F)
	a = m.M
	b = m.StepsLeft
	ik = *(*int32)(unsafe.Add(a, uint32(F)+8))
	b6 = ik
	goto dZ
Z:
	e4 = 0
	goto d1
dy:
	e5 = *(*int32)(unsafe.Add(a, uint32(cc)+12))
	cd = e5 + ae
	if l5 != 0 {
		goto ec
	}
	e6 = 948
ed:
	ir = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[36])))
	if uint32(cd) < uint32(ir) {
		e8 = cd
		e9 = e5
		fa = cc
		goto dA
	}
	ce = cd
	goto dz
ec:
	e6 = 812
	goto ed
dB:
	base.MemoryCopy(m, e9+fa+16, cb+16, ae)
	goto dC
aQ:
	aI = f + 1
ee:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(d) <= uint32(aI) {
		goto h
	}
	iy = int32(*(*uint8)(unsafe.Add(a, uint32(aI))))
	ff = aI + 1
	iz = int32(*(*uint8)(unsafe.Add(a, uint32(iy)+uint32(_consts[37]))))
	if iz&32 != 0 {
		aI = ff
		goto ee
	}
	fg = ff - 1
	m.StepsLeft = b - 1
	Fn2216(m, e, f, fg, 0, 32)
	a = m.M
	b = m.StepsLeft
	iA = m.ExcPending
	if iA != 0 {
		goto a
	}
	y = fg
	goto f
ef:
	m.StepsLeft = b - 1
	Fn2216(m, e, f, L, 1, 39)
	a = m.M
	b = m.StepsLeft
	iF = m.ExcPending
	if iF != 0 {
		goto a
	}
	y = L
	goto f
eg:
	ch = fk
	L = f + 2
eh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fm = ch & 255
	if base.B2i32(fm == 39)|base.B2i32(fm == 62) == 0 {
		goto ei
	}
	if uint32(ch&255) <= 39 {
		goto ef
	}
	N = fj
	goto i
ej:
	cg = fi
	K = f + 2
ek:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fl = cg & 255
	if base.B2i32(fl == 34)|base.B2i32(fl == 62) == 0 {
		goto el
	}
	if 34 < uint32(cg&255) {
		N = fh
		goto i
	}
	m.StepsLeft = b - 1
	Fn2216(m, e, f, K, 1, 34)
	a = m.M
	b = m.StepsLeft
	iC = m.ExcPending
	if iC != 0 {
		goto a
	}
	y = K
	goto f
em:
	fj = f + 1
	fk = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if fk == 62 {
		N = fj
		goto i
	}
	goto eg
en:
	fh = f + 1
	fi = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if fi == 62 {
		N = fh
		goto i
	}
	goto ej
aR:
	if uint32(aH) < 35 {
		goto en
	}
	if uint32(aH) < 40 {
		goto em
	}
	goto aS
el:
	if uint32(d) <= uint32(K) {
		goto h
	}
	iB = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	cg = iB
	K = K + 1
	goto ek
ei:
	if uint32(d) <= uint32(L) {
		goto h
	}
	iD = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	ch = iD
	L = L + 1
	goto eh
bm:
	af = d - h
	goto bn
bo:
	if af != 0 {
		goto eo
	}
ep:
	iH = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[36])))
	fs = iH
	goto bp
eo:
	base.MemoryCopy(m, fr+16, h, af)
	goto ep
bq:
	cj = 11248152
	goto br
u:
	fF = fD
	fG = fE
	fH = co
	cp = co
	goto bB
bv:
	fC = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[36])))
	iM = *(*int32)(unsafe.Add(a, uint32(fC)+12))
	fD = 0
	fE = fC + 16
	co = iM
	goto u
bs:
	p = 808
	goto bt
bu:
	ft = *(*int32)(unsafe.Add(a, uint32(ck)+12))
	ag = ft
	fw = ft
	fx = ck
	goto bw
by:
	fB = 812
	goto bz
bC:
	base.MemoryCopy(m, fL+fM+16, fK, cq)
	goto bD
bE:
	fP = 11248148
	goto bF
bG:
	cr = 792
	goto bH
bI:
	iU = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+4)))
	if iU&64 != 0 {
		goto ag
	}
	iV = *(*int32)(unsafe.Add(a, uint32(ai)))
	fQ = iV - 1
	*(*int32)(unsafe.Add(a, uint32(ai))) = fQ
	if fQ != 0 {
		goto ag
	}
	m.StepsLeft = b - 1
	Fn4610(m, ai)
	a = m.M
	b = m.StepsLeft
	iW = m.ExcPending
	if iW != 0 {
		goto a
	}
ag:
	*(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[36]))) = 0
	goto bJ
bK:
	fR = 11248140
	goto bL
bM:
	cs = 848
	goto bN
bO:
	iX = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+4)))
	if iX&64 != 0 {
		goto ah
	}
	iY = *(*int32)(unsafe.Add(a, uint32(aj)))
	fS = iY - 1
	*(*int32)(unsafe.Add(a, uint32(aj))) = fS
	if fS != 0 {
		goto ah
	}
	m.StepsLeft = b - 1
	Fn4610(m, aj)
	a = m.M
	b = m.StepsLeft
	iZ = m.ExcPending
	if iZ != 0 {
		goto a
	}
ah:
	*(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[36]))) = 0
	goto bP
bQ:
	fT = 11248196
	goto bR
bS:
	i4 = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+4)))
	if i4&64 != 0 {
		goto ai
	}
	i5 = *(*int32)(unsafe.Add(a, uint32(ak)))
	fV = i5 - 1
	*(*int32)(unsafe.Add(a, uint32(ak))) = fV
	if fV != 0 {
		goto ai
	}
	m.StepsLeft = b - 1
	Fn4610(m, ak)
	a = m.M
	b = m.StepsLeft
	i6 = m.ExcPending
	if i6 != 0 {
		goto a
	}
ai:
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[36]))) = 0
	goto bT
bU:
	fW = 11248156
	goto bV
}
func Fn2216(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var dc, f, v, gU, gV, dd, gW, de, g, gX, df, dg, dh, gY, gZ, g0 int32
	var g1, di, w, g2, g3, dj, g4, g5, dk, g6, g7, dl, g8, ag, dm, dn int32
	var do, aL, x, y, aM, g9, ha, dp, dq, dr, ah, ai, hb, hc, hd, aN int32
	var aO, he, aP, hf, aQ, hg, hh, aR, ds, hi, c, aS, dt, hj, hk, z int32
	var du, hl, hm, dv, hn, d, ho, aT, A, aU, dw, aV, hp, aW, hq, dx int32
	var hr, dy, dz, dA, dB, hs, ht, aX, hu, B, aY, dC, aZ, hv, a0, hw int32
	var dD, hx, dE, dF, dG, dH, hy, aj, dI, dJ, dK, a1, a2, a3, a4, hz int32
	var hA, dL, dM, a5, dN, hB, dO, dP, dQ, dR, a6, a7, a8, a9, hC, hD int32
	var dS, dT, ba, bb, C, bc, dU, bd, hE, be, hF, dV, hG, dW, dX, dY int32
	var dZ, hH, d0, bf, e, hI, d1, hJ, hK, bg, bh, hL, d2, bi, d3, ak int32
	var al, hM, d4, hN, hO, d5, bj, d6, bk, d7, hP, d8, hQ, d9, hR, bl int32
	var D, bm, ea, bn, hS, bo, hT, eb, hU, ec, ed, ee, ef, hV, hW, eg int32
	var hX, hY, hZ, h0, bp, E, bq, eh, br, h1, bs, h2, ei, h3, ej, ek int32
	var el, em, h4, bt, h5, bu, h6, bv, h7, h8, en, bw, h9, ia, bx, ib int32
	var by, ic, bz, id, ie, eo, bA, ig, ih, bB, F, bC, ep, bD, ii, bE int32
	var ij, eq, ik, er, es, et, eu, il, h, G, im, am, in, an, io, ao int32
	var ip, bF, i, ev, ew, ex, ey, bG, ez, eA, eB, bH, eC, eD, iq, H int32
	var I, bI, eE, bJ, ir, bK, is, eF, it, eG, eH, eI, iu, bL, eJ, bM int32
	var iv, bN, iw, eK, ix, eL, eM, eN, eO, iy, iz, eP, iA, iB, bO, eQ int32
	var bP, iC, bQ, iD, eR, iE, eS, eT, eU, iF, eV, iG, j, J, iH, ap int32
	var iI, aq, iJ, ar, iK, bR, k, eW, eX, eY, eZ, bS, e0, e1, e2, bT int32
	var e3, e4, iL, K, L, bU, e5, bV, iM, bW, iN, e6, iO, e7, e8, e9 int32
	var iP, l, N, iQ, as, iR, at, iS, au, iT, bX, n, fa, fb, fc, fd int32
	var bY, fe, ff, fg, bZ, fh, fi, iU, O, P, b0, fj, b1, iV, b2, iW int32
	var fk, iX, fl, fm, fn, iY, b3, iZ, b4, i0, b5, i1, i2, fo, b6, i3 int32
	var i4, b7, i5, b8, i6, b9, i7, i8, fp, ca, i9, ja, o, Q, jb, av int32
	var jc, aw, jd, ax, je, cb, p, fq, fr, fs, ft, cc, fu, fv, fw, cd int32
	var fx, fy, jf, R, S, ce, fz, cf, jg, cg, jh, fA, ji, fB, fC, fD int32
	var jj, jk, ch, jl, ci, jm, cj, jn, jo, fE, ck, jp, jq, jr, fF, cl int32
	var ay, fG, fH, js, az, fI, cm, cn, fJ, co, jt, cp, ju, fK, jv, fL int32
	var fM, fN, jw, q, T, jx, aA, jy, aB, jz, aC, jA, cq, r, fO, fP int32
	var fQ, fR, cr, fS, fT, fU, cs, fV, fW, jB, U, V, ct, fX, cu, jC int32
	var cv, jD, fY, jE, fZ, f0, f1, jF, cw, jG, cx, jH, cy, jI, jJ, f2 int32
	var cz, jK, jL, s, W, jM, aD, jN, aE, jO, aF, jP, cA, t, f3, f4 int32
	var f5, f6, cB, f7, f8, f9, cC, ga, gb, jQ, X, Y, cD, gc, cE, jR int32
	var cF, jS, gd, jT, ge, gf, gg, jU, aG, cG, gh, cH, jV, cI, jW, gi int32
	var jX, gj, gk, gl, gm, jY, cJ, Z, cK, gn, cL, jZ, cM, j0, gp, j1 int32
	var cN, gq, gr, gs, cO, aa, cP, gt, cQ, j2, cR, j3, gu, j4, cS, gv int32
	var gw, gx, aH, j5, j6, cT, j7, cU, j8, cV, j9, ka, gy, cW, kb, kc int32
	var ab, ac, kd, aI, ke, aJ, kf, aK, kg, cX, u, gz, gA, gB, gC, cY int32
	var gD, gE, gF, cZ, gG, gH, kh, ad, ae, c0, gI, c1, ki, c2, kj, gJ int32
	var kk, gK, gL, gM, kl, km, c3, af, c4, gN, c5, kn, c6, ko, gO, kp int32
	var gP, gQ, gR, gS, kq, c7, c8, kr, c9, ks, da, kt, ku, db, gT, kv int32
	_ = hJ
	dc = l4
	f = l0 + 16
	v = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if v != 0 {
		goto L
	}
M:
	de = l1 + l3
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 0
	g = l2 - (l3<<1 + l1)
	m.StepsLeft = b - 1
	Fn4634(m, f, g)
	a = m.M
	b = m.StepsLeft
	gX = m.ExcPending
	if gX != 0 {
		goto a
	}
	df = 0
	dg = base.B2i32(g == df)
	if dg == df {
		goto N
	}
O:
	gZ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(gZ)+12)) = g
	g0 = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if g0 != 1 {
		goto y
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if g1 != 1 {
		goto y
	}
	di = l0 + 72
	w = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if w != 0 {
		goto P
	}
Q:
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 0
	m.StepsLeft = b - 1
	Fn4634(m, di, g)
	a = m.M
	b = m.StepsLeft
	g5 = m.ExcPending
	if g5 != 0 {
		goto a
	}
	if dg == 0 {
		goto R
	}
S:
	g7 = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	*(*int32)(unsafe.Add(a, uint32(g7)+12)) = g
y:
	dl = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g8 = *(*int32)(unsafe.Add(a, uint32(dl)+12))
	ag = 0
	*(*uint8)(unsafe.Add(a, uint32(dl+g8)+16)) = uint8(ag)
	dm = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	dn = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	do = int32(*(*uint8)(unsafe.Add(a, uint32(dm+16))))
	if do == ag {
		ah = dn
		ai = ag
		goto r
	}
	aL = dm + 17
	x = dn
	y = do
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if aM == 0 {
		goto U
	}
	if y == aM {
		goto z
	}
	m.StepsLeft = b - 1
	g9 = Fn6049(m, y)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	ha = Fn6049(m, aM)
	a = m.M
	b = m.StepsLeft
	if g9 == ha {
		goto z
	}
	ah = x
	ai = y
r:
	m.StepsLeft = b - 1
	hb = Fn6049(m, ai)
	a = m.M
	b = m.StepsLeft
	hc = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	m.StepsLeft = b - 1
	hd = Fn6049(m, hc)
	a = m.M
	b = m.StepsLeft
	if l3 != 0 {
		goto V
	}
W:
	c = l0 + 32
	if hb-hd == 0 {
		goto X
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(f)))
	if c3 == 0 {
		goto s
	}
	af = *(*int32)(unsafe.Add(a, uint32(c3)+12))
	if af == 0 {
		goto s
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(c)))
	if c4 != 0 {
		goto Y
	}
	c6 = af
Z:
	m.StepsLeft = b - 1
	Fn4634(m, c, c6)
	a = m.M
	b = m.StepsLeft
	ko = m.ExcPending
	if ko != 0 {
		goto a
	}
	gO = *(*int32)(unsafe.Add(a, uint32(c)))
	kp = *(*int32)(unsafe.Add(a, uint32(gO)+12))
	gP = c6
	gQ = gO
	gR = kp
aa:
	if af != 0 {
		goto ab
	}
ac:
	kq = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(kq)+12)) = gP
s:
	if l3 != 0 {
		goto ad
	}
ae:
	m.StepsLeft = b
	return
L:
	gU = int32(*(*uint8)(unsafe.Add(a, uint32(v)+4)))
	if gU&64 != 0 {
		goto A
	}
	gV = *(*int32)(unsafe.Add(a, uint32(v)))
	dd = gV - 1
	*(*int32)(unsafe.Add(a, uint32(v))) = dd
	if dd != 0 {
		goto A
	}
	m.StepsLeft = b - 1
	Fn4610(m, v)
	a = m.M
	b = m.StepsLeft
	gW = m.ExcPending
	if gW != 0 {
		goto a
	}
A:
	*(*int32)(unsafe.Add(a, uint32(f))) = 0
	goto M
a:
	m.StepsLeft = b
	return
N:
	dh = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	gY = *(*int32)(unsafe.Add(a, uint32(dh)+12))
	base.MemoryCopy(m, dh+gY+16, de, g)
	goto O
P:
	g2 = int32(*(*uint8)(unsafe.Add(a, uint32(w)+4)))
	if g2&64 != 0 {
		goto B
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(w)))
	dj = g3 - 1
	*(*int32)(unsafe.Add(a, uint32(w))) = dj
	if dj != 0 {
		goto B
	}
	m.StepsLeft = b - 1
	Fn4610(m, w)
	a = m.M
	b = m.StepsLeft
	g4 = m.ExcPending
	if g4 != 0 {
		goto a
	}
B:
	*(*int32)(unsafe.Add(a, uint32(di))) = 0
	goto Q
R:
	dk = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	g6 = *(*int32)(unsafe.Add(a, uint32(dk)+12))
	base.MemoryCopy(m, dk+g6+16, de, g)
	goto S
af:
	ah = dq
	ai = ag
	goto r
U:
	ah = x
	ai = y
	goto r
z:
	dp = 1
	dq = x + dp
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(aL))))
	if dr != 0 {
		aL = aL + dp
		x = dq
		y = dr
		goto T
	}
	goto af
V:
	aN = l0 + 32
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if aO == 0 {
		goto ag
	}
	he = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	aP = he + 1
	hf = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if uint32(aP) < uint32(hf) {
		aR = aP
		ds = aO
		goto ah
	}
	aQ = aP
ai:
	m.StepsLeft = b - 1
	Fn4634(m, aN, aQ)
	a = m.M
	b = m.StepsLeft
	hg = m.ExcPending
	if hg != 0 {
		goto a
	}
	hh = *(*int32)(unsafe.Add(a, uint32(aN)))
	aR = aQ
	ds = hh
ah:
	*(*uint8)(unsafe.Add(a, uint32(aR+ds+15))) = uint8(dc)
	hi = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(hi)+12)) = aR
	goto W
ag:
	aQ = 1
	goto ai
X:
	aS = l0 + 48
	dt = *(*int32)(unsafe.Add(a, _consts[52]))
	hj = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	hk = m.G0
	z = hk - 32
	m.G0 = z
	du = *(*int32)(unsafe.Add(a, uint32(f)))
	hl = *(*int32)(unsafe.Add(a, uint32(du)+12))
	hm = 0
	*(*uint8)(unsafe.Add(a, uint32(du+hl)+16)) = uint8(hm)
	dv = *(*int32)(unsafe.Add(a, uint32(f)))
	hn = *(*int32)(unsafe.Add(a, uint32(dv)+12))
	m.StepsLeft = b - 1
	d = Fn187(m, dv+16, hn)
	a = m.M
	b = m.StepsLeft
	ho = m.ExcPending
	if ho != 0 {
		goto a
	}
	if d == 0 {
		goto aj
	}
	ht = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if ht == 0 {
		goto C
	}
	aX = *(*int32)(unsafe.Add(a, uint32(f)))
	hu = int32(*(*uint8)(unsafe.Add(a, uint32(aX)+16)))
	if hu != 35 {
		goto C
	}
	B = *(*int32)(unsafe.Add(a, uint32(aX)+12))
	if B == 0 {
		goto b
	}
	aY = *(*int32)(unsafe.Add(a, uint32(c)))
	if aY != 0 {
		goto ak
	}
	a0 = B
al:
	m.StepsLeft = b - 1
	Fn4634(m, c, a0)
	a = m.M
	b = m.StepsLeft
	hw = m.ExcPending
	if hw != 0 {
		goto a
	}
	dD = *(*int32)(unsafe.Add(a, uint32(c)))
	hx = *(*int32)(unsafe.Add(a, uint32(dD)+12))
	dE = a0
	dF = dD
	dG = hx
am:
	if B != 0 {
		goto an
	}
ao:
	hy = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(hy)+12)) = dE
b:
	m.StepsLeft = b - 1
	Fn186(m, d)
	a = m.M
	b = m.StepsLeft
	km = m.ExcPending
	if km != 0 {
		goto a
	}
t:
	m.G0 = z + 32
	goto s
aj:
	aT = *(*int32)(unsafe.Add(a, uint32(f)))
	if aT == 0 {
		goto t
	}
	A = *(*int32)(unsafe.Add(a, uint32(aT)+12))
	if A == 0 {
		goto t
	}
	aU = *(*int32)(unsafe.Add(a, uint32(c)))
	if aU != 0 {
		goto ap
	}
	aW = A
aq:
	m.StepsLeft = b - 1
	Fn4634(m, c, aW)
	a = m.M
	b = m.StepsLeft
	hq = m.ExcPending
	if hq != 0 {
		goto a
	}
	dx = *(*int32)(unsafe.Add(a, uint32(c)))
	hr = *(*int32)(unsafe.Add(a, uint32(dx)+12))
	dy = aW
	dz = dx
	dA = hr
ar:
	if A != 0 {
		goto as
	}
at:
	hs = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(hs)+12)) = dy
	goto t
ap:
	dw = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	aV = dw + A
	hp = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if uint32(aV) < uint32(hp) {
		dy = aV
		dz = aU
		dA = dw
		goto ar
	}
	aW = aV
	goto aq
as:
	dB = 16
	base.MemoryCopy(m, dz+dA+dB, aT+dB, A)
	goto at
C:
	aj = *(*int32)(unsafe.Add(a, uint32(d)))
	if aj == 0 {
		goto u
	}
	dI = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	if dI == 4 {
		goto au
	}
	dO = aj
	dP = dI
av:
	if dP == 5 {
		goto aw
	}
ax:
	bb = *(*int32)(unsafe.Add(a, uint32(f)))
	if bb == 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(bb)+12))
	if C == 0 {
		goto b
	}
	bc = *(*int32)(unsafe.Add(a, uint32(c)))
	if bc != 0 {
		goto ay
	}
	be = C
az:
	m.StepsLeft = b - 1
	Fn4634(m, c, be)
	a = m.M
	b = m.StepsLeft
	hF = m.ExcPending
	if hF != 0 {
		goto a
	}
	dV = *(*int32)(unsafe.Add(a, uint32(c)))
	hG = *(*int32)(unsafe.Add(a, uint32(dV)+12))
	dW = be
	dX = dV
	dY = hG
aA:
	if C != 0 {
		goto aB
	}
aC:
	hH = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(hH)+12)) = dW
	goto b
ak:
	dC = *(*int32)(unsafe.Add(a, uint32(aY)+12))
	aZ = dC + B
	hv = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if uint32(aZ) < uint32(hv) {
		dE = aZ
		dF = aY
		dG = dC
		goto am
	}
	a0 = aZ
	goto al
an:
	dH = 16
	base.MemoryCopy(m, dF+dG+dH, aX+dH, B)
	goto ao
u:
	d0 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if d0 == 0 {
		goto v
	}
	if hj != 0 {
		goto aD
	}
	bf = 11248348
aE:
	m.StepsLeft = b - 1
	e = Fn4417(m, d0, 0)
	a = m.M
	b = m.StepsLeft
	hI = m.ExcPending
	if hI != 0 {
		goto a
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if d1 == 0 {
		goto aF
	}
	bg = d1
aG:
	bh = *(*int32)(unsafe.Add(a, uint32(bf)+16))
	hL = *(*int32)(unsafe.Add(a, uint32(bf)+12))
	d2 = *(*int32)(unsafe.Add(a, uint32(bh+(hL|bg)<<2)))
	if d2 == -1 {
		goto D
	}
	bi = d2 + bh
	d3 = *(*int32)(unsafe.Add(a, uint32(bi)+20))
	if d3 == e {
		bk = bi
		goto E
	}
	ak = bi
	al = d3
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hM = *(*int32)(unsafe.Add(a, uint32(ak)+16))
	if base.B2i32(al == 0)|base.B2i32(hM != bg) != 0 {
		goto F
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(al)+12))
	hN = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if d4 != hN {
		goto F
	}
	m.StepsLeft = b - 1
	hO = Fn6131(m, al+16, e+16, d4)
	a = m.M
	b = m.StepsLeft
	if hO == 0 {
		bk = ak
		goto E
	}
F:
	d5 = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	if d5 == -1 {
		goto D
	}
	bj = d5 + bh
	d6 = *(*int32)(unsafe.Add(a, uint32(bj)+20))
	if d6 != e {
		ak = bj
		al = d6
		goto aH
	}
	bk = bj
E:
	d7 = bk
aI:
	hP = *(*int32)(unsafe.Add(a, uint32(e)+4))
	d8 = hP & 64
	if d7 == 0 {
		goto aJ
	}
	if d8 != 0 {
		goto v
	}
	hW = *(*int32)(unsafe.Add(a, uint32(e)))
	eg = hW - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = eg
	if eg != 0 {
		goto v
	}
	m.StepsLeft = b - 1
	Fn4610(m, e)
	a = m.M
	b = m.StepsLeft
	hX = m.ExcPending
	if hX != 0 {
		goto a
	}
v:
	hY = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if hY != 0 {
		goto w
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if hZ != 0 {
		goto w
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if h0 != 0 {
		goto w
	}
	bp = *(*int32)(unsafe.Add(a, uint32(f)))
	if bp == 0 {
		goto G
	}
	E = *(*int32)(unsafe.Add(a, uint32(bp)+12))
	if E == 0 {
		goto G
	}
	bq = *(*int32)(unsafe.Add(a, uint32(c)))
	if bq != 0 {
		goto aK
	}
	bs = E
aL:
	m.StepsLeft = b - 1
	Fn4634(m, c, bs)
	a = m.M
	b = m.StepsLeft
	h2 = m.ExcPending
	if h2 != 0 {
		goto a
	}
	ei = *(*int32)(unsafe.Add(a, uint32(c)))
	h3 = *(*int32)(unsafe.Add(a, uint32(ei)+12))
	ej = bs
	ek = ei
	el = h3
aM:
	if E != 0 {
		goto aN
	}
aO:
	h4 = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(h4)+12)) = ej
G:
	bt = *(*int32)(unsafe.Add(a, uint32(c)))
	if bt == 0 {
		goto aP
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(bt)+12))
	bu = h5 + 1
	h6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if uint32(bu) < uint32(h6) {
		en = bt
		bw = bu
		goto aQ
	}
	bv = bu
aR:
	m.StepsLeft = b - 1
	Fn4634(m, c, bv)
	a = m.M
	b = m.StepsLeft
	h7 = m.ExcPending
	if h7 != 0 {
		goto a
	}
	h8 = *(*int32)(unsafe.Add(a, uint32(c)))
	en = h8
	bw = bv
aQ:
	h9 = 47
	*(*uint8)(unsafe.Add(a, uint32(en+bw+15))) = uint8(h9)
	ia = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(ia)+12)) = bw
	bx = *(*int32)(unsafe.Add(a, uint32(c)))
	if bx == 0 {
		goto aS
	}
	ib = *(*int32)(unsafe.Add(a, uint32(bx)+12))
	by = ib + 1
	ic = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if uint32(by) < uint32(ic) {
		eo = bx
		bA = by
		goto aT
	}
	bz = by
aU:
	m.StepsLeft = b - 1
	Fn4634(m, c, bz)
	a = m.M
	b = m.StepsLeft
	id = m.ExcPending
	if id != 0 {
		goto a
	}
	ie = *(*int32)(unsafe.Add(a, uint32(c)))
	eo = ie
	bA = bz
aT:
	ig = 63
	*(*uint8)(unsafe.Add(a, uint32(eo+bA+15))) = uint8(ig)
	ih = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(ih)+12)) = bA
	bB = *(*int32)(unsafe.Add(a, uint32(aS)))
	if bB == 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(bB)+12))
	if F == 0 {
		goto b
	}
	bC = *(*int32)(unsafe.Add(a, uint32(c)))
	if bC != 0 {
		goto aV
	}
	bE = F
aW:
	m.StepsLeft = b - 1
	Fn4634(m, c, bE)
	a = m.M
	b = m.StepsLeft
	ij = m.ExcPending
	if ij != 0 {
		goto a
	}
	eq = *(*int32)(unsafe.Add(a, uint32(c)))
	ik = *(*int32)(unsafe.Add(a, uint32(eq)+12))
	er = bE
	es = eq
	et = ik
aX:
	if F != 0 {
		goto aY
	}
aZ:
	il = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(il)+12)) = er
	goto b
au:
	dJ = aj + 16
	dK = 8446967
	if dJ == dK {
		goto a0
	}
	a1 = dJ
	a2 = dK
	a3 = 4
a1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if a3 == 0 {
		goto a2
	}
	a4 = 1
	hz = int32(*(*uint8)(unsafe.Add(a, uint32(a2))))
	hA = int32(*(*uint8)(unsafe.Add(a, uint32(a1))))
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(hA)+uint32(_consts[6]))))
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(hz)+uint32(_consts[6]))))
	if dL == dM {
		a1 = a1 + a4
		a2 = a2 + a4
		a3 = a3 - a4
		goto a1
	}
	a5 = dL - dM
H:
	if a5 == 0 {
		goto u
	}
	dN = *(*int32)(unsafe.Add(a, uint32(d)))
	hB = *(*int32)(unsafe.Add(a, uint32(dN)+12))
	dO = dN
	dP = hB
	goto av
a0:
	a5 = 0
	goto H
a2:
	a5 = 0
	goto H
aw:
	dQ = dO + 16
	dR = 8418514
	if dQ == dR {
		goto a3
	}
	a6 = dQ
	a7 = dR
	a8 = 5
a4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if a8 == 0 {
		goto a5
	}
	a9 = 1
	hC = int32(*(*uint8)(unsafe.Add(a, uint32(a7))))
	hD = int32(*(*uint8)(unsafe.Add(a, uint32(a6))))
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(hD)+uint32(_consts[6]))))
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(hC)+uint32(_consts[6]))))
	if dS == dT {
		a6 = a6 + a9
		a7 = a7 + a9
		a8 = a8 - a9
		goto a4
	}
	ba = dS - dT
I:
	if ba == 0 {
		goto u
	}
	goto ax
a3:
	ba = 0
	goto I
a5:
	ba = 0
	goto I
ay:
	dU = *(*int32)(unsafe.Add(a, uint32(bc)+12))
	bd = dU + C
	hE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if uint32(bd) < uint32(hE) {
		dW = bd
		dX = bc
		dY = dU
		goto aA
	}
	be = bd
	goto az
aB:
	dZ = 16
	base.MemoryCopy(m, dX+dY+dZ, bb+dZ, C)
	goto aC
aD:
	bf = 11248212
	goto aE
aF:
	m.StepsLeft = b - 1
	hJ = Fn4509(m, e)
	a = m.M
	b = m.StepsLeft
	hK = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bg = hK
	goto aG
D:
	d7 = 0
	goto aI
aJ:
	if d8 != 0 {
		goto J
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(e)))
	d9 = hQ - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = d9
	if d9 != 0 {
		goto J
	}
	m.StepsLeft = b - 1
	Fn4610(m, e)
	a = m.M
	b = m.StepsLeft
	hR = m.ExcPending
	if hR != 0 {
		goto a
	}
J:
	bl = *(*int32)(unsafe.Add(a, uint32(f)))
	if bl == 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(bl)+12))
	if D == 0 {
		goto b
	}
	bm = *(*int32)(unsafe.Add(a, uint32(c)))
	if bm != 0 {
		goto a6
	}
	bo = D
a7:
	m.StepsLeft = b - 1
	Fn4634(m, c, bo)
	a = m.M
	b = m.StepsLeft
	hT = m.ExcPending
	if hT != 0 {
		goto a
	}
	eb = *(*int32)(unsafe.Add(a, uint32(c)))
	hU = *(*int32)(unsafe.Add(a, uint32(eb)+12))
	ec = bo
	ed = eb
	ee = hU
a8:
	if D != 0 {
		goto a9
	}
ba:
	hV = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(hV)+12)) = ec
	goto b
a6:
	ea = *(*int32)(unsafe.Add(a, uint32(bm)+12))
	bn = ea + D
	hS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if uint32(bn) < uint32(hS) {
		ec = bn
		ed = bm
		ee = ea
		goto a8
	}
	bo = bn
	goto a7
a9:
	ef = 16
	base.MemoryCopy(m, ed+ee+ef, bl+ef, D)
	goto ba
w:
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	if h != 0 {
		goto bb
	}
	eP = *(*int32)(unsafe.Add(a, uint32(f)))
	iA = int32(*(*uint8)(unsafe.Add(a, uint32(eP)+16)))
	if iA != 47 {
		goto K
	}
	iB = int32(*(*uint8)(unsafe.Add(a, uint32(eP)+17)))
	if iB != 47 {
		goto K
	}
	bO = *(*int32)(unsafe.Add(a, uint32(c)))
	if bO == 0 {
		goto bc
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(bO)+12))
	bP = eQ + 2
	iC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if uint32(bP) < uint32(iC) {
		eS = eQ
		eT = bP
		eU = bO
		goto bd
	}
	bQ = bP
be:
	m.StepsLeft = b - 1
	Fn4634(m, c, bQ)
	a = m.M
	b = m.StepsLeft
	iD = m.ExcPending
	if iD != 0 {
		goto a
	}
	eR = *(*int32)(unsafe.Add(a, uint32(c)))
	iE = *(*int32)(unsafe.Add(a, uint32(eR)+12))
	eS = iE
	eT = bQ
	eU = eR
bd:
	iF = 12079
	*(*uint16)(unsafe.Add(a, uint32(eS+eU)+16)) = uint16(iF)
	eV = eT
bf:
	iG = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(iG)+12)) = eV
K:
	j = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if j != 0 {
		goto bg
	}
bh:
	o = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if o != 0 {
		goto bi
	}
bj:
	jk = int32(*(*uint16)(unsafe.Add(a, uint32(d)+16)))
	if jk != 0 {
		goto bk
	}
bl:
	q = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if q != 0 {
		goto bm
	}
bn:
	cw = *(*int32)(unsafe.Add(a, uint32(c)))
	if cw == 0 {
		goto bo
	}
	jG = *(*int32)(unsafe.Add(a, uint32(cw)+12))
	cx = jG + 1
	jH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if uint32(cx) < uint32(jH) {
		f2 = cw
		cz = cx
		goto bp
	}
	cy = cx
bq:
	m.StepsLeft = b - 1
	Fn4634(m, c, cy)
	a = m.M
	b = m.StepsLeft
	jI = m.ExcPending
	if jI != 0 {
		goto a
	}
	jJ = *(*int32)(unsafe.Add(a, uint32(c)))
	f2 = jJ
	cz = cy
bp:
	jK = 63
	*(*uint8)(unsafe.Add(a, uint32(f2+cz+15))) = uint8(jK)
	jL = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(jL)+12)) = cz
	s = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if s != 0 {
		goto br
	}
	cO = *(*int32)(unsafe.Add(a, uint32(aS)))
	if cO == 0 {
		goto c
	}
	aa = *(*int32)(unsafe.Add(a, uint32(cO)+12))
	if aa == 0 {
		goto c
	}
	cP = *(*int32)(unsafe.Add(a, uint32(c)))
	if cP != 0 {
		goto bs
	}
	cR = aa
bt:
	m.StepsLeft = b - 1
	Fn4634(m, c, cR)
	a = m.M
	b = m.StepsLeft
	j3 = m.ExcPending
	if j3 != 0 {
		goto a
	}
	gu = *(*int32)(unsafe.Add(a, uint32(c)))
	j4 = *(*int32)(unsafe.Add(a, uint32(gu)+12))
	cS = cR
	gv = gu
	gw = j4
bu:
	if aa == 0 {
		aH = cS
		goto x
	}
	gx = 16
	base.MemoryCopy(m, gv+gw+gx, cO+gx, aa)
	aH = cS
x:
	j5 = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(j5)+12)) = aH
c:
	j6 = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if j6 == 0 {
		goto b
	}
	cT = *(*int32)(unsafe.Add(a, uint32(c)))
	if cT == 0 {
		goto bv
	}
	j7 = *(*int32)(unsafe.Add(a, uint32(cT)+12))
	cU = j7 + 1
	j8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if uint32(cU) < uint32(j8) {
		gy = cT
		cW = cU
		goto bw
	}
	cV = cU
bx:
	m.StepsLeft = b - 1
	Fn4634(m, c, cV)
	a = m.M
	b = m.StepsLeft
	j9 = m.ExcPending
	if j9 != 0 {
		goto a
	}
	ka = *(*int32)(unsafe.Add(a, uint32(c)))
	gy = ka
	cW = cV
bw:
	kb = 35
	*(*uint8)(unsafe.Add(a, uint32(gy+cW+15))) = uint8(kb)
	kc = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(kc)+12)) = cW
	ab = *(*int32)(unsafe.Add(a, uint32(d)+28))
	ac = ab + 16
	if ac&3 == 0 {
		u = ac
		goto d
	}
	kd = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	if kd == 0 {
		goto by
	}
	aI = ab + 17
	if aI&3 == 0 {
		u = aI
		goto d
	}
	ke = int32(*(*uint8)(unsafe.Add(a, uint32(aI))))
	if ke == 0 {
		ad = aI
		goto e
	}
	aJ = ab + 18
	if aJ&3 == 0 {
		u = aJ
		goto d
	}
	kf = int32(*(*uint8)(unsafe.Add(a, uint32(aJ))))
	if kf == 0 {
		ad = aJ
		goto e
	}
	aK = ab + 19
	if aK&3 == 0 {
		u = aK
		goto d
	}
	kg = int32(*(*uint8)(unsafe.Add(a, uint32(aK))))
	if kg == 0 {
		ad = aK
		goto e
	}
	cX = ab + 20
	if cX&3 != 0 {
		ad = cX
		goto e
	}
	u = cX
d:
	gz = u - 5
	gA = u - 4
bz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gB = 4
	gC = gz + gB
	cY = gA + gB
	gD = *(*int32)(unsafe.Add(a, uint32(cY)))
	gE = -2139062144
	if (16843008-gD|gD)&gE == gE {
		gz = gC
		gA = cY
		goto bz
	}
	gF = gC
	cZ = cY
bA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gG = 1
	gH = gF + gG
	kh = int32(*(*uint8)(unsafe.Add(a, uint32(cZ))))
	if kh != 0 {
		gF = gH
		cZ = cZ + gG
		goto bA
	}
	ad = gH
e:
	ae = ad - ac
bB:
	c0 = *(*int32)(unsafe.Add(a, uint32(c)))
	if c0 != 0 {
		goto bC
	}
	c2 = ae
bD:
	m.StepsLeft = b - 1
	Fn4634(m, c, c2)
	a = m.M
	b = m.StepsLeft
	kj = m.ExcPending
	if kj != 0 {
		goto a
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(c)))
	kk = *(*int32)(unsafe.Add(a, uint32(gJ)+12))
	gK = gJ
	gL = c2
	gM = kk
bE:
	if ae != 0 {
		goto bF
	}
bG:
	kl = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(kl)+12)) = gL
	goto b
aK:
	eh = *(*int32)(unsafe.Add(a, uint32(bq)+12))
	br = eh + E
	h1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if uint32(br) < uint32(h1) {
		ej = br
		ek = bq
		el = eh
		goto aM
	}
	bs = br
	goto aL
aN:
	em = 16
	base.MemoryCopy(m, ek+el+em, bp+em, E)
	goto aO
aP:
	bv = 1
	goto aR
aS:
	bz = 1
	goto aU
aV:
	ep = *(*int32)(unsafe.Add(a, uint32(bC)+12))
	bD = ep + F
	ii = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if uint32(bD) < uint32(ii) {
		er = bD
		es = bC
		et = ep
		goto aX
	}
	bE = bD
	goto aW
aY:
	eu = 16
	base.MemoryCopy(m, es+et+eu, bB+eu, F)
	goto aZ
bb:
	G = h + 16
	if G&3 == 0 {
		i = G
		goto f
	}
	im = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if im == 0 {
		goto bH
	}
	am = h + 17
	if am&3 == 0 {
		i = am
		goto f
	}
	in = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	if in == 0 {
		H = am
		goto g
	}
	an = h + 18
	if an&3 == 0 {
		i = an
		goto f
	}
	io = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	if io == 0 {
		H = an
		goto g
	}
	ao = h + 19
	if ao&3 == 0 {
		i = ao
		goto f
	}
	ip = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	if ip == 0 {
		H = ao
		goto g
	}
	bF = h + 20
	if bF&3 != 0 {
		H = bF
		goto g
	}
	i = bF
f:
	ev = i - 5
	ew = i - 4
bI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ex = 4
	ey = ev + ex
	bG = ew + ex
	ez = *(*int32)(unsafe.Add(a, uint32(bG)))
	eA = -2139062144
	if (16843008-ez|ez)&eA == eA {
		ev = ey
		ew = bG
		goto bI
	}
	eB = ey
	bH = bG
bJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eC = 1
	eD = eB + eC
	iq = int32(*(*uint8)(unsafe.Add(a, uint32(bH))))
	if iq != 0 {
		eB = eD
		bH = bH + eC
		goto bJ
	}
	H = eD
g:
	I = H - G
bK:
	bI = *(*int32)(unsafe.Add(a, uint32(c)))
	if bI != 0 {
		goto bL
	}
	bK = I
bM:
	m.StepsLeft = b - 1
	Fn4634(m, c, bK)
	a = m.M
	b = m.StepsLeft
	is = m.ExcPending
	if is != 0 {
		goto a
	}
	eF = *(*int32)(unsafe.Add(a, uint32(c)))
	it = *(*int32)(unsafe.Add(a, uint32(eF)+12))
	eG = eF
	eH = bK
	eI = it
bN:
	if I != 0 {
		goto bO
	}
bP:
	iu = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(iu)+12)) = eH
	bL = *(*int32)(unsafe.Add(a, uint32(c)))
	if bL == 0 {
		goto bQ
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(bL)+12))
	bM = eJ + 3
	iv = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if uint32(bM) < uint32(iv) {
		eL = eJ
		eM = bM
		eN = bL
		goto bR
	}
	bN = bM
bS:
	m.StepsLeft = b - 1
	Fn4634(m, c, bN)
	a = m.M
	b = m.StepsLeft
	iw = m.ExcPending
	if iw != 0 {
		goto a
	}
	eK = *(*int32)(unsafe.Add(a, uint32(c)))
	ix = *(*int32)(unsafe.Add(a, uint32(eK)+12))
	eL = ix
	eM = bN
	eN = eK
bR:
	eO = eL + eN
	iy = int32(*(*uint8)(unsafe.Add(a, _consts[53])))
	*(*uint8)(unsafe.Add(a, uint32(eO)+18)) = uint8(iy)
	iz = int32(*(*uint16)(unsafe.Add(a, _consts[54])))
	*(*uint16)(unsafe.Add(a, uint32(eO)+16)) = uint16(iz)
	eV = eM
	goto bf
bH:
	I = 0
	goto bK
bL:
	eE = *(*int32)(unsafe.Add(a, uint32(bI)+12))
	bJ = eE + I
	ir = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if uint32(bJ) < uint32(ir) {
		eG = bI
		eH = bJ
		eI = eE
		goto bN
	}
	bK = bJ
	goto bM
bO:
	base.MemoryCopy(m, eG+eI+16, G, I)
	goto bP
bQ:
	bN = 3
	goto bS
bc:
	bQ = 2
	goto be
bg:
	J = j + 16
	if J&3 == 0 {
		k = J
		goto h
	}
	iH = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if iH == 0 {
		goto bT
	}
	ap = j + 17
	if ap&3 == 0 {
		k = ap
		goto h
	}
	iI = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	if iI == 0 {
		K = ap
		goto i
	}
	aq = j + 18
	if aq&3 == 0 {
		k = aq
		goto h
	}
	iJ = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	if iJ == 0 {
		K = aq
		goto i
	}
	ar = j + 19
	if ar&3 == 0 {
		k = ar
		goto h
	}
	iK = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	if iK == 0 {
		K = ar
		goto i
	}
	bR = j + 20
	if bR&3 != 0 {
		K = bR
		goto i
	}
	k = bR
h:
	eW = k - 5
	eX = k - 4
bU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eY = 4
	eZ = eW + eY
	bS = eX + eY
	e0 = *(*int32)(unsafe.Add(a, uint32(bS)))
	e1 = -2139062144
	if (16843008-e0|e0)&e1 == e1 {
		eW = eZ
		eX = bS
		goto bU
	}
	e2 = eZ
	bT = bS
bV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e3 = 1
	e4 = e2 + e3
	iL = int32(*(*uint8)(unsafe.Add(a, uint32(bT))))
	if iL != 0 {
		e2 = e4
		bT = bT + e3
		goto bV
	}
	K = e4
i:
	L = K - J
bW:
	bU = *(*int32)(unsafe.Add(a, uint32(c)))
	if bU != 0 {
		goto bX
	}
	bW = L
bY:
	m.StepsLeft = b - 1
	Fn4634(m, c, bW)
	a = m.M
	b = m.StepsLeft
	iN = m.ExcPending
	if iN != 0 {
		goto a
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(c)))
	iO = *(*int32)(unsafe.Add(a, uint32(e6)+12))
	e7 = e6
	e8 = bW
	e9 = iO
bZ:
	if L != 0 {
		goto b0
	}
b1:
	iP = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(iP)+12)) = e8
	l = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if l != 0 {
		goto b2
	}
b3:
	b7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if b7 == 0 {
		goto b4
	}
	i5 = *(*int32)(unsafe.Add(a, uint32(b7)+12))
	b8 = i5 + 1
	i6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if uint32(b8) < uint32(i6) {
		fp = b7
		ca = b8
		goto b5
	}
	b9 = b8
b6:
	m.StepsLeft = b - 1
	Fn4634(m, c, b9)
	a = m.M
	b = m.StepsLeft
	i7 = m.ExcPending
	if i7 != 0 {
		goto a
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(c)))
	fp = i8
	ca = b9
b5:
	i9 = 64
	*(*uint8)(unsafe.Add(a, uint32(fp+ca+15))) = uint8(i9)
	ja = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(ja)+12)) = ca
	goto bh
bT:
	L = 0
	goto bW
bX:
	e5 = *(*int32)(unsafe.Add(a, uint32(bU)+12))
	bV = e5 + L
	iM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if uint32(bV) < uint32(iM) {
		e7 = bU
		e8 = bV
		e9 = e5
		goto bZ
	}
	bW = bV
	goto bY
b0:
	base.MemoryCopy(m, e7+e9+16, J, L)
	goto b1
b2:
	N = l + 16
	if N&3 == 0 {
		n = N
		goto j
	}
	iQ = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if iQ == 0 {
		goto b7
	}
	as = l + 17
	if as&3 == 0 {
		n = as
		goto j
	}
	iR = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	if iR == 0 {
		O = as
		goto k
	}
	at = l + 18
	if at&3 == 0 {
		n = at
		goto j
	}
	iS = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	if iS == 0 {
		O = at
		goto k
	}
	au = l + 19
	if au&3 == 0 {
		n = au
		goto j
	}
	iT = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	if iT == 0 {
		O = au
		goto k
	}
	bX = l + 20
	if bX&3 != 0 {
		O = bX
		goto k
	}
	n = bX
j:
	fa = n - 5
	fb = n - 4
b8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fc = 4
	fd = fa + fc
	bY = fb + fc
	fe = *(*int32)(unsafe.Add(a, uint32(bY)))
	ff = -2139062144
	if (16843008-fe|fe)&ff == ff {
		fa = fd
		fb = bY
		goto b8
	}
	fg = fd
	bZ = bY
b9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fh = 1
	fi = fg + fh
	iU = int32(*(*uint8)(unsafe.Add(a, uint32(bZ))))
	if iU != 0 {
		fg = fi
		bZ = bZ + fh
		goto b9
	}
	O = fi
k:
	P = O - N
ca:
	b0 = *(*int32)(unsafe.Add(a, uint32(c)))
	if b0 != 0 {
		goto cb
	}
	b2 = P
cc:
	m.StepsLeft = b - 1
	Fn4634(m, c, b2)
	a = m.M
	b = m.StepsLeft
	iW = m.ExcPending
	if iW != 0 {
		goto a
	}
	fk = *(*int32)(unsafe.Add(a, uint32(c)))
	iX = *(*int32)(unsafe.Add(a, uint32(fk)+12))
	fl = fk
	fm = b2
	fn = iX
cd:
	if P != 0 {
		goto ce
	}
cf:
	iY = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(iY)+12)) = fm
	b3 = *(*int32)(unsafe.Add(a, uint32(c)))
	if b3 == 0 {
		goto cg
	}
	iZ = *(*int32)(unsafe.Add(a, uint32(b3)+12))
	b4 = iZ + 1
	i0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if uint32(b4) < uint32(i0) {
		fo = b3
		b6 = b4
		goto ch
	}
	b5 = b4
ci:
	m.StepsLeft = b - 1
	Fn4634(m, c, b5)
	a = m.M
	b = m.StepsLeft
	i1 = m.ExcPending
	if i1 != 0 {
		goto a
	}
	i2 = *(*int32)(unsafe.Add(a, uint32(c)))
	fo = i2
	b6 = b5
ch:
	i3 = 58
	*(*uint8)(unsafe.Add(a, uint32(fo+b6+15))) = uint8(i3)
	i4 = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(i4)+12)) = b6
	goto b3
b7:
	P = 0
	goto ca
cb:
	fj = *(*int32)(unsafe.Add(a, uint32(b0)+12))
	b1 = fj + P
	iV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if uint32(b1) < uint32(iV) {
		fl = b0
		fm = b1
		fn = fj
		goto cd
	}
	b2 = b1
	goto cc
ce:
	base.MemoryCopy(m, fl+fn+16, N, P)
	goto cf
cg:
	b5 = 1
	goto ci
b4:
	b9 = 1
	goto b6
bi:
	Q = o + 16
	if Q&3 == 0 {
		p = Q
		goto l
	}
	jb = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if jb == 0 {
		goto cj
	}
	av = o + 17
	if av&3 == 0 {
		p = av
		goto l
	}
	jc = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	if jc == 0 {
		R = av
		goto m
	}
	aw = o + 18
	if aw&3 == 0 {
		p = aw
		goto l
	}
	jd = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	if jd == 0 {
		R = aw
		goto m
	}
	ax = o + 19
	if ax&3 == 0 {
		p = ax
		goto l
	}
	je = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	if je == 0 {
		R = ax
		goto m
	}
	cb = o + 20
	if cb&3 != 0 {
		R = cb
		goto m
	}
	p = cb
l:
	fq = p - 5
	fr = p - 4
ck:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fs = 4
	ft = fq + fs
	cc = fr + fs
	fu = *(*int32)(unsafe.Add(a, uint32(cc)))
	fv = -2139062144
	if (16843008-fu|fu)&fv == fv {
		fq = ft
		fr = cc
		goto ck
	}
	fw = ft
	cd = cc
cl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fx = 1
	fy = fw + fx
	jf = int32(*(*uint8)(unsafe.Add(a, uint32(cd))))
	if jf != 0 {
		fw = fy
		cd = cd + fx
		goto cl
	}
	R = fy
m:
	S = R - Q
cm:
	ce = *(*int32)(unsafe.Add(a, uint32(c)))
	if ce != 0 {
		goto cn
	}
	cg = S
co:
	m.StepsLeft = b - 1
	Fn4634(m, c, cg)
	a = m.M
	b = m.StepsLeft
	jh = m.ExcPending
	if jh != 0 {
		goto a
	}
	fA = *(*int32)(unsafe.Add(a, uint32(c)))
	ji = *(*int32)(unsafe.Add(a, uint32(fA)+12))
	fB = fA
	fC = cg
	fD = ji
cp:
	if S != 0 {
		goto cq
	}
cr:
	jj = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(jj)+12)) = fC
	goto bj
cj:
	S = 0
	goto cm
cn:
	fz = *(*int32)(unsafe.Add(a, uint32(ce)+12))
	cf = fz + S
	jg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if uint32(cf) < uint32(jg) {
		fB = ce
		fC = cf
		fD = fz
		goto cp
	}
	cg = cf
	goto co
cq:
	base.MemoryCopy(m, fB+fD+16, Q, S)
	goto cr
bk:
	ch = *(*int32)(unsafe.Add(a, uint32(c)))
	if ch == 0 {
		goto cs
	}
	jl = *(*int32)(unsafe.Add(a, uint32(ch)+12))
	ci = jl + 1
	jm = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if uint32(ci) < uint32(jm) {
		fE = ch
		ck = ci
		goto ct
	}
	cj = ci
cu:
	m.StepsLeft = b - 1
	Fn4634(m, c, cj)
	a = m.M
	b = m.StepsLeft
	jn = m.ExcPending
	if jn != 0 {
		goto a
	}
	jo = *(*int32)(unsafe.Add(a, uint32(c)))
	fE = jo
	ck = cj
ct:
	jp = 58
	*(*uint8)(unsafe.Add(a, uint32(fE+ck+15))) = uint8(jp)
	jq = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(jq)+12)) = ck
	jr = int32(*(*uint16)(unsafe.Add(a, uint32(d)+16)))
	fF = 0
	*(*uint8)(unsafe.Add(a, uint32(z)+31)) = uint8(fF)
	cl = fF
	ay = jr
cv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fG = 10
	fH = base.I32_div_u_s(ay, fG)
	js = ay - fH*fG | 48
	*(*uint8)(unsafe.Add(a, uint32(cl+z+30))) = uint8(js)
	az = cl - 1
	if 9 < uint32(ay) {
		cl = az
		ay = fH
		goto cv
	}
	fI = 0
	cm = fI - az
	cn = *(*int32)(unsafe.Add(a, uint32(c)))
	if cn == fI {
		goto cw
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(cn)+12))
	co = fJ - az
	jt = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if uint32(co) < uint32(jt) {
		fL = cn
		fM = co
		fN = fJ
		goto cx
	}
	cp = co
cy:
	m.StepsLeft = b - 1
	Fn4634(m, c, cp)
	a = m.M
	b = m.StepsLeft
	ju = m.ExcPending
	if ju != 0 {
		goto a
	}
	fK = *(*int32)(unsafe.Add(a, uint32(c)))
	jv = *(*int32)(unsafe.Add(a, uint32(fK)+12))
	fL = fK
	fM = cp
	fN = jv
cx:
	if cm != 0 {
		goto cz
	}
cA:
	jw = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(jw)+12)) = fM
	goto bl
cs:
	cj = 1
	goto cu
cw:
	cp = cm
	goto cy
cz:
	base.MemoryCopy(m, fL+fN+16, az+z+31, cm)
	goto cA
bm:
	T = q + 16
	if T&3 == 0 {
		r = T
		goto n
	}
	jx = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if jx == 0 {
		goto cB
	}
	aA = q + 17
	if aA&3 == 0 {
		r = aA
		goto n
	}
	jy = int32(*(*uint8)(unsafe.Add(a, uint32(aA))))
	if jy == 0 {
		U = aA
		goto o
	}
	aB = q + 18
	if aB&3 == 0 {
		r = aB
		goto n
	}
	jz = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	if jz == 0 {
		U = aB
		goto o
	}
	aC = q + 19
	if aC&3 == 0 {
		r = aC
		goto n
	}
	jA = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	if jA == 0 {
		U = aC
		goto o
	}
	cq = q + 20
	if cq&3 != 0 {
		U = cq
		goto o
	}
	r = cq
n:
	fO = r - 5
	fP = r - 4
cC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fQ = 4
	fR = fO + fQ
	cr = fP + fQ
	fS = *(*int32)(unsafe.Add(a, uint32(cr)))
	fT = -2139062144
	if (16843008-fS|fS)&fT == fT {
		fO = fR
		fP = cr
		goto cC
	}
	fU = fR
	cs = cr
cD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fV = 1
	fW = fU + fV
	jB = int32(*(*uint8)(unsafe.Add(a, uint32(cs))))
	if jB != 0 {
		fU = fW
		cs = cs + fV
		goto cD
	}
	U = fW
o:
	V = U - T
cE:
	ct = *(*int32)(unsafe.Add(a, uint32(c)))
	if ct != 0 {
		goto cF
	}
	cv = V
cG:
	m.StepsLeft = b - 1
	Fn4634(m, c, cv)
	a = m.M
	b = m.StepsLeft
	jD = m.ExcPending
	if jD != 0 {
		goto a
	}
	fY = *(*int32)(unsafe.Add(a, uint32(c)))
	jE = *(*int32)(unsafe.Add(a, uint32(fY)+12))
	fZ = fY
	f0 = cv
	f1 = jE
cH:
	if V != 0 {
		goto cI
	}
cJ:
	jF = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(jF)+12)) = f0
	goto bn
cB:
	V = 0
	goto cE
cF:
	fX = *(*int32)(unsafe.Add(a, uint32(ct)+12))
	cu = fX + V
	jC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if uint32(cu) < uint32(jC) {
		fZ = ct
		f0 = cu
		f1 = fX
		goto cH
	}
	cv = cu
	goto cG
cI:
	base.MemoryCopy(m, fZ+f1+16, T, V)
	goto cJ
bo:
	cy = 1
	goto bq
br:
	W = s + 16
	if W&3 == 0 {
		t = W
		goto p
	}
	jM = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	if jM == 0 {
		goto cK
	}
	aD = s + 17
	if aD&3 == 0 {
		t = aD
		goto p
	}
	jN = int32(*(*uint8)(unsafe.Add(a, uint32(aD))))
	if jN == 0 {
		X = aD
		goto q
	}
	aE = s + 18
	if aE&3 == 0 {
		t = aE
		goto p
	}
	jO = int32(*(*uint8)(unsafe.Add(a, uint32(aE))))
	if jO == 0 {
		X = aE
		goto q
	}
	aF = s + 19
	if aF&3 == 0 {
		t = aF
		goto p
	}
	jP = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	if jP == 0 {
		X = aF
		goto q
	}
	cA = s + 20
	if cA&3 != 0 {
		X = cA
		goto q
	}
	t = cA
p:
	f3 = t - 5
	f4 = t - 4
cL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f5 = 4
	f6 = f3 + f5
	cB = f4 + f5
	f7 = *(*int32)(unsafe.Add(a, uint32(cB)))
	f8 = -2139062144
	if (16843008-f7|f7)&f8 == f8 {
		f3 = f6
		f4 = cB
		goto cL
	}
	f9 = f6
	cC = cB
cM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ga = 1
	gb = f9 + ga
	jQ = int32(*(*uint8)(unsafe.Add(a, uint32(cC))))
	if jQ != 0 {
		f9 = gb
		cC = cC + ga
		goto cM
	}
	X = gb
q:
	Y = X - W
cN:
	cD = *(*int32)(unsafe.Add(a, uint32(c)))
	if cD != 0 {
		goto cO
	}
	cF = Y
cP:
	m.StepsLeft = b - 1
	Fn4634(m, c, cF)
	a = m.M
	b = m.StepsLeft
	jS = m.ExcPending
	if jS != 0 {
		goto a
	}
	gd = *(*int32)(unsafe.Add(a, uint32(c)))
	jT = *(*int32)(unsafe.Add(a, uint32(gd)+12))
	ge = gd
	gf = cF
	gg = jT
cQ:
	if Y != 0 {
		goto cR
	}
cS:
	jU = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(jU)+12)) = gf
	aG = *(*int32)(unsafe.Add(a, uint32(dt)+12))
	cG = *(*int32)(unsafe.Add(a, uint32(c)))
	if cG != 0 {
		goto cT
	}
	cI = aG
cU:
	m.StepsLeft = b - 1
	Fn4634(m, c, cI)
	a = m.M
	b = m.StepsLeft
	jW = m.ExcPending
	if jW != 0 {
		goto a
	}
	gi = *(*int32)(unsafe.Add(a, uint32(c)))
	jX = *(*int32)(unsafe.Add(a, uint32(gi)+12))
	gj = gi
	gk = cI
	gl = jX
cV:
	if aG != 0 {
		goto cW
	}
cX:
	jY = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(jY)+12)) = gk
	cJ = *(*int32)(unsafe.Add(a, uint32(aS)))
	if cJ == 0 {
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(cJ)+12))
	if Z == 0 {
		goto c
	}
	cK = *(*int32)(unsafe.Add(a, uint32(c)))
	if cK != 0 {
		goto cY
	}
	cM = Z
cZ:
	m.StepsLeft = b - 1
	Fn4634(m, c, cM)
	a = m.M
	b = m.StepsLeft
	j0 = m.ExcPending
	if j0 != 0 {
		goto a
	}
	gp = *(*int32)(unsafe.Add(a, uint32(c)))
	j1 = *(*int32)(unsafe.Add(a, uint32(gp)+12))
	cN = cM
	gq = gp
	gr = j1
c0:
	if Z == 0 {
		aH = cN
		goto x
	}
	gs = 16
	base.MemoryCopy(m, gq+gr+gs, cJ+gs, Z)
	aH = cN
	goto x
cK:
	Y = 0
	goto cN
cO:
	gc = *(*int32)(unsafe.Add(a, uint32(cD)+12))
	cE = gc + Y
	jR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if uint32(cE) < uint32(jR) {
		ge = cD
		gf = cE
		gg = gc
		goto cQ
	}
	cF = cE
	goto cP
cR:
	base.MemoryCopy(m, ge+gg+16, W, Y)
	goto cS
cT:
	gh = *(*int32)(unsafe.Add(a, uint32(cG)+12))
	cH = gh + aG
	jV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if uint32(cH) < uint32(jV) {
		gj = cG
		gk = cH
		gl = gh
		goto cV
	}
	cI = cH
	goto cU
cW:
	gm = 16
	base.MemoryCopy(m, gj+gl+gm, dt+gm, aG)
	goto cX
cY:
	gn = *(*int32)(unsafe.Add(a, uint32(cK)+12))
	cL = gn + Z
	jZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if uint32(cL) < uint32(jZ) {
		cN = cL
		gq = cK
		gr = gn
		goto c0
	}
	cM = cL
	goto cZ
bs:
	gt = *(*int32)(unsafe.Add(a, uint32(cP)+12))
	cQ = gt + aa
	j2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if uint32(cQ) < uint32(j2) {
		cS = cQ
		gv = cP
		gw = gt
		goto bu
	}
	cR = cQ
	goto bt
bv:
	cV = 1
	goto bx
by:
	ae = 0
	goto bB
bC:
	gI = *(*int32)(unsafe.Add(a, uint32(c0)+12))
	c1 = gI + ae
	ki = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if uint32(c1) < uint32(ki) {
		gK = c0
		gL = c1
		gM = gI
		goto bE
	}
	c2 = c1
	goto bD
bF:
	base.MemoryCopy(m, gK+gM+16, ac, ae)
	goto bG
Y:
	gN = *(*int32)(unsafe.Add(a, uint32(c4)+12))
	c5 = gN + af
	kn = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if uint32(c5) < uint32(kn) {
		gP = c5
		gQ = c4
		gR = gN
		goto aa
	}
	c6 = c5
	goto Z
ab:
	gS = 16
	base.MemoryCopy(m, gQ+gR+gS, c3+gS, af)
	goto ac
ad:
	c7 = l0 + 32
	c8 = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if c8 == 0 {
		goto c1
	}
	kr = *(*int32)(unsafe.Add(a, uint32(c8)+12))
	c9 = kr + 1
	ks = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if uint32(c9) < uint32(ks) {
		db = c9
		gT = c8
		goto c2
	}
	da = c9
c3:
	m.StepsLeft = b - 1
	Fn4634(m, c7, da)
	a = m.M
	b = m.StepsLeft
	kt = m.ExcPending
	if kt != 0 {
		goto a
	}
	ku = *(*int32)(unsafe.Add(a, uint32(c7)))
	db = da
	gT = ku
c2:
	*(*uint8)(unsafe.Add(a, uint32(db+gT+15))) = uint8(dc)
	kv = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(kv)+12)) = db
	goto ae
c1:
	da = 1
	goto c3
}
func Fn2526(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var x, bX, b, aR, aS, n, aT, A, Q, z, h, e, i, f, s, y int32
	var aU, aV, aW, aX, aY, bY, bZ, b0, b1, aZ, ai, b2, b3, a0, a1, b4 int32
	var a2, aj, ak, R, b5, b6, b7, b8, b9, a3, t, u, ca, a4, a5, cb int32
	var B, G, v, cc, a6, a7, H, al, a8, cd, a9, am, ba, S, T, ce int32
	var bb, cf, cg, bc, an, bd, ao, ap, be, ch, ci, I, cj, U, V, bf int32
	var ck, C, cl, J, cm, cn, K, aq, ar, bg, co, bh, as, bi, W, X int32
	var cp, bj, cq, cr, bk, at, bl, au, av, bm, cs, ct, aw, cu, cv, ax int32
	var bn, bo, cw, bp, bq, cx, D, cy, ay, cz, cA, L, br, az, bs, cB int32
	var bt, aA, bu, Y, Z, cC, bv, cD, cE, bw, aB, bx, aC, aD, by, cF int32
	var bz, cG, aa, aE, N, O, bA, cH, bB, cI, cJ, ab, cK, cL, ac, ad int32
	var E, cM, cN, cO, cP, bC, cQ, cR, bD, cS, cT, aF, cU, bE, bF, d int32
	var j, k, o, g, p, P, l, q, aG, bG, cV, r, bH, cW, w, cX int32
	var cY, cZ, c0, c1, c2, c3, c4, ae, bI, c5, aH, c6, bJ, aI, bK, c7 int32
	var bL, aJ, bM, af, ag, c8, bN, c9, da, bO, aK, bP, aL, bQ, aM, db int32
	var dc, F, dd, de, bR, df, dg, bS, dh, di, aN, dj, dk, dl, dm, dn int32
	var do, bT, bU, aO, bV, aP, bW, dp, aQ, dq, dr, ds, dt, du, dv, dw int32
	var dx, dy, dz, dA, ah int32
	var dB int64
	_, _, _ = ca, cQ, cS
	x = 0
	bX = m.G0
	b = bX - 320
	m.G0 = b
	aR = l0 + 40
	aS = l0 + 84
	n = x
	aT = -1
	A = x
	Q = x
	z = x
	h = x
	e = x
	i = x
	f = x
	s = x
	y = x
	aU = x
C:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if aT == 1 {
		goto D
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aV&8 != 0 {
		goto E
	}
	aZ = aV & 128
	ai = 1
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if b2 == 2 {
		goto F
	}
	a0 = aZ
G:
	if a0 == 0 {
		t = ai
		u = 0
		goto e
	}
	a1 = *(*int32)(unsafe.Add(a, _consts[55]))
	if a1 == 0 {
		a3 = ai
		goto j
	}
	b4 = *(*int32)(unsafe.Add(a, _consts[56]))
	if b4 == 0 {
		t = ai
		u = l0
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = A
	a2 = 1
	aj = y & a2
	*(*uint8)(unsafe.Add(a, uint32(b)+287)) = uint8(aj)
	ak = Q & a2
	*(*uint8)(unsafe.Add(a, uint32(b)+319)) = uint8(ak)
	m.StepsLeft = c - 1
	R = m.T0[a1].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, 0)
	a = m.M
	c = m.StepsLeft
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	if R == 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = A
	*(*uint8)(unsafe.Add(a, uint32(b)+287)) = uint8(aj)
	*(*uint8)(unsafe.Add(a, uint32(b)+319)) = uint8(ak)
	b6 = *(*int32)(unsafe.Add(a, _consts[57]))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = 13
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = R
	m.StepsLeft = c - 1
	b7 = Fn4452(m, b6, l2, b+216)
	a = m.M
	c = m.StepsLeft
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	if b7 == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = A
	*(*uint8)(unsafe.Add(a, uint32(b)+287)) = uint8(aj)
	*(*uint8)(unsafe.Add(a, uint32(b)+319)) = uint8(ak)
	m.StepsLeft = c - 1
	Fn2527(m, R, l2)
	a = m.M
	c = m.StepsLeft
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	ah = R
f:
	m.G0 = b + 320
	m.StepsLeft = c
	return ah
d:
	ah = 0
	goto f
I:
	base.Wasm_trap_unreachable()
	for {
	}
J:
	goto I
a:
	do = int32(m.ExcTag)
	dB = int64(m.ExcVals[0])
	m.ExcPending = 0
	if do == 0 {
		goto K
	}
	m.ExcPending = 1
L:
	m.StepsLeft = c
	return 0
k:
	if bG == 0 {
		goto M
	}
	*(*int32)(unsafe.Add(a, _consts[58])) = g
	aN = aG & 1
	if aN == 0 {
		goto N
	}
O:
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = k
	*(*uint8)(unsafe.Add(a, uint32(b)+287)) = uint8(aN)
	dm = P & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+319)) = uint8(dm)
	m.StepsLeft = c - 1
	Fn4536(m)
	a = m.M
	c = m.StepsLeft
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	goto J
D:
	d = n
	j = s
	k = A
	o = z
	g = h
	p = e
	P = Q
	l = i
	q = f
	aG = y
	bG = aU
	goto k
E:
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = A
	aW = 1
	aX = y & aW
	*(*uint8)(unsafe.Add(a, uint32(b)+287)) = uint8(aX)
	aY = Q & aW
	*(*uint8)(unsafe.Add(a, uint32(b)+319)) = uint8(aY)
	bY = *(*int32)(unsafe.Add(a, _consts[57]))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 13
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = l0
	m.StepsLeft = c - 1
	bZ = Fn4452(m, bY, l2, b+184)
	a = m.M
	c = m.StepsLeft
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	if bZ == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = A
	*(*uint8)(unsafe.Add(a, uint32(b)+287)) = uint8(aX)
	*(*uint8)(unsafe.Add(a, uint32(b)+319)) = uint8(aY)
	m.StepsLeft = c - 1
	Fn2527(m, l0, l2)
	a = m.M
	c = m.StepsLeft
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	ah = l0
	goto f
e:
	ca = 11252404
	a4 = *(*int32)(unsafe.Add(a, _consts[59]))
	*(*int32)(unsafe.Add(a, _consts[59])) = 0
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	cb = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	B = a5
	G = 2
	v = z
P:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if B != a5+cb*24 {
		goto Q
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l1)+100))
	ck = *(*int32)(unsafe.Add(a, uint32(l1)+104))
	C = bf
R:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if C != bf+ck*24 {
		goto S
	}
	bp = l0 + 128
	bq = *(*int32)(unsafe.Add(a, uint32(l1)+144))
	cx = *(*int32)(unsafe.Add(a, uint32(l1)+148))
	D = bq
T:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if D == bq+cx*24 {
		goto U
	}
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(D)+8)))
	if cy == 0 {
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(D)))
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(ay)+12)))
	if cz&4 != 0 {
		goto b
	}
	cA = *(*int32)(unsafe.Add(a, uint32(ay)+32))
	if cA&33554431 == 0 {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(D)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = u
	*(*uint8)(unsafe.Add(a, uint32(b)+319)) = uint8(t)
	br = y & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+287)) = uint8(br)
	az = *(*int32)(unsafe.Add(a, uint32(bp)+16))
	bs = *(*int32)(unsafe.Add(a, uint32(L)+8))
	cB = *(*int32)(unsafe.Add(a, uint32(bp)+12))
	bt = *(*int32)(unsafe.Add(a, uint32(az+(bs|cB)<<2)))
	if bt == -1 {
		goto l
	}
	aA = bt + az
	bu = *(*int32)(unsafe.Add(a, uint32(aA)+20))
	if bu == L {
		aC = aA
		goto m
	}
	Y = aA
	Z = bu
V:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	cC = *(*int32)(unsafe.Add(a, uint32(Y)+16))
	if base.B2i32(Z == 0)|base.B2i32(cC != bs) != 0 {
		goto n
	}
	bv = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	cD = *(*int32)(unsafe.Add(a, uint32(L)+12))
	if bv != cD {
		goto n
	}
	m.StepsLeft = c - 1
	cE = Fn6131(m, Z+16, L+16, bv)
	a = m.M
	c = m.StepsLeft
	if cE == 0 {
		aC = Y
		goto m
	}
n:
	bw = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	if bw == -1 {
		goto l
	}
	aB = bw + az
	bx = *(*int32)(unsafe.Add(a, uint32(aB)+20))
	if bx != L {
		Y = aB
		Z = bx
		goto V
	}
	aC = aB
m:
	aD = aC
W:
	if aD == 0 {
		goto b
	}
	by = *(*int32)(unsafe.Add(a, uint32(aD)))
	cF = *(*int32)(unsafe.Add(a, uint32(by)+32))
	if cF&33554431 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = u
	*(*uint8)(unsafe.Add(a, uint32(b)+319)) = uint8(t)
	*(*uint8)(unsafe.Add(a, uint32(b)+287)) = uint8(br)
	m.StepsLeft = c - 1
	bz = Fn2507(m, ay, by)
	a = m.M
	c = m.StepsLeft
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	if bz != 2 {
		aa = bz
		aE = v
		goto g
	}
b:
	D = D + 24
	goto T
F:
	b3 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	a0 = b3 & aZ
	goto G
j:
	t = a3
	u = l0
	goto e
H:
	a3 = 0
	goto j
o:
	bA = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if bA&128 != 0 {
		goto X
	}
	if bA&134217728 == 0 {
		ac = e
		ad = f
		E = l0
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = u
	*(*uint8)(unsafe.Add(a, uint32(b)+319)) = uint8(t)
	cJ = y & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+287)) = uint8(cJ)
	m.StepsLeft = c - 1
	ab = Fn2513(m, l0)
	a = m.M
	c = m.StepsLeft
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	cL = *(*int32)(unsafe.Add(a, uint32(ab)+16))
	*(*int32)(unsafe.Add(a, uint32(ab)+16)) = cL & -134217729
	ac = ab
	ad = f
	E = ab
p:
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = u
	*(*uint8)(unsafe.Add(a, uint32(b)+319)) = uint8(t)
	cM = y & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+287)) = uint8(cM)
	cN = *(*int32)(unsafe.Add(a, _consts[57]))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = 13
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = E
	m.StepsLeft = c - 1
	cO = Fn4452(m, cN, l2, b+248)
	a = m.M
	c = m.StepsLeft
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	if cO == 0 {
		goto d
	}
	bC = 0
	cQ = 11252404
	cR = *(*int32)(unsafe.Add(a, _consts[59]))
	if t != 0 {
		goto Y
	}
	bD = E
Z:
	*(*int32)(unsafe.Add(a, _consts[59])) = bD
	cS = 11252696
	cT = *(*int32)(unsafe.Add(a, _consts[58]))
	aF = b + 16
	*(*int32)(unsafe.Add(a, _consts[58])) = aF
	cU = int32(*(*uint8)(unsafe.Add(a, _consts[60])))
	bE = b + 12
	bF = 0
	if 0|base.B2i32(bE == bF) == bF {
		goto aa
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	*(*int32)(unsafe.Add(a, _consts[59])) = a4
	if aa == -1 {
		goto d
	}
	N = aa
	O = aE
	goto o
ab:
	aa = I
	aE = I
	goto g
Q:
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(B)+8)))
	if cc == 0 {
		U = G
		V = v
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = u
	*(*uint8)(unsafe.Add(a, uint32(b)+319)) = uint8(t)
	a6 = y & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+287)) = uint8(a6)
	a7 = *(*int32)(unsafe.Add(a, uint32(B)))
	H = *(*int32)(unsafe.Add(a, uint32(B)+20))
	al = *(*int32)(unsafe.Add(a, uint32(aR)+16))
	a8 = *(*int32)(unsafe.Add(a, uint32(H)+8))
	cd = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	a9 = *(*int32)(unsafe.Add(a, uint32(al+(a8|cd)<<2)))
	if a9 == -1 {
		goto q
	}
	am = a9 + al
	ba = *(*int32)(unsafe.Add(a, uint32(am)+20))
	if ba == H {
		ao = am
		goto r
	}
	S = am
	T = ba
ac:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ce = *(*int32)(unsafe.Add(a, uint32(S)+16))
	if base.B2i32(T == 0)|base.B2i32(ce != a8) != 0 {
		goto s
	}
	bb = *(*int32)(unsafe.Add(a, uint32(T)+12))
	cf = *(*int32)(unsafe.Add(a, uint32(H)+12))
	if bb != cf {
		goto s
	}
	m.StepsLeft = c - 1
	cg = Fn6131(m, T+16, H+16, bb)
	a = m.M
	c = m.StepsLeft
	if cg == 0 {
		ao = S
		goto r
	}
s:
	bc = *(*int32)(unsafe.Add(a, uint32(S)+12))
	if bc == -1 {
		goto q
	}
	an = bc + al
	bd = *(*int32)(unsafe.Add(a, uint32(an)+20))
	if bd != H {
		S = an
		T = bd
		goto ac
	}
	ao = an
r:
	ap = ao
ad:
	if ap == 0 {
		U = G
		V = v
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = u
	*(*uint8)(unsafe.Add(a, uint32(b)+319)) = uint8(t)
	*(*uint8)(unsafe.Add(a, uint32(b)+287)) = uint8(a6)
	be = *(*int32)(unsafe.Add(a, uint32(ap)))
	ch = *(*int32)(unsafe.Add(a, uint32(be)+12))
	ci = *(*int32)(unsafe.Add(a, uint32(a7)+12))
	m.StepsLeft = c - 1
	I = Fn2499(m, be, ch, a7, ci, l0, 0, 14)
	a = m.M
	c = m.StepsLeft
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	switch I - 1 {
	case 0:
		goto ae
	case 1:
		U = G
		V = I
	default:
		goto ab
	}
h:
	B = B + 24
	G = U
	v = V
	goto P
q:
	ap = 0
	goto ad
ae:
	U = 1
	V = I
	goto h
S:
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(C)+8)))
	if cl == 0 {
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(C)))
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(J)+4)))
	if cm&4 != 0 {
		goto c
	}
	cn = *(*int32)(unsafe.Add(a, uint32(J)+28))
	if cn&33554431 == 0 {
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(C)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = u
	*(*uint8)(unsafe.Add(a, uint32(b)+319)) = uint8(t)
	aq = y & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+287)) = uint8(aq)
	ar = *(*int32)(unsafe.Add(a, uint32(aS)+16))
	bg = *(*int32)(unsafe.Add(a, uint32(K)+8))
	co = *(*int32)(unsafe.Add(a, uint32(aS)+12))
	bh = *(*int32)(unsafe.Add(a, uint32(ar+(bg|co)<<2)))
	if bh == -1 {
		goto t
	}
	as = bh + ar
	bi = *(*int32)(unsafe.Add(a, uint32(as)+20))
	if bi == K {
		au = as
		goto u
	}
	W = as
	X = bi
af:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	cp = *(*int32)(unsafe.Add(a, uint32(W)+16))
	if base.B2i32(X == 0)|base.B2i32(cp != bg) != 0 {
		goto v
	}
	bj = *(*int32)(unsafe.Add(a, uint32(X)+12))
	cq = *(*int32)(unsafe.Add(a, uint32(K)+12))
	if bj != cq {
		goto v
	}
	m.StepsLeft = c - 1
	cr = Fn6131(m, X+16, K+16, bj)
	a = m.M
	c = m.StepsLeft
	if cr == 0 {
		au = W
		goto u
	}
v:
	bk = *(*int32)(unsafe.Add(a, uint32(W)+12))
	if bk == -1 {
		goto t
	}
	at = bk + ar
	bl = *(*int32)(unsafe.Add(a, uint32(at)+20))
	if bl != K {
		W = at
		X = bl
		goto af
	}
	au = at
u:
	av = au
ag:
	if av == 0 {
		goto c
	}
	bm = *(*int32)(unsafe.Add(a, uint32(av)))
	cs = *(*int32)(unsafe.Add(a, uint32(bm)+28))
	if cs&33554431 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = u
	*(*uint8)(unsafe.Add(a, uint32(b)+319)) = uint8(t)
	*(*uint8)(unsafe.Add(a, uint32(b)+287)) = uint8(aq)
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(J)+5)))
	if ct&2 == 0 {
		goto i
	}
	aw = *(*int32)(unsafe.Add(a, uint32(J)+36))
	if aw == 0 {
		goto i
	}
	cu = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	if cu == 0 {
		goto ah
	}
	cv = *(*int32)(unsafe.Add(a, uint32(aw)))
	if cv != 0 {
		goto i
	}
	ax = 2
w:
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = u
	*(*uint8)(unsafe.Add(a, uint32(b)+319)) = uint8(t)
	*(*uint8)(unsafe.Add(a, uint32(b)+287)) = uint8(aq)
	bn = 0
	m.StepsLeft = c - 1
	bo = Fn2502(m, J, bm, ax, bn, bn)
	a = m.M
	c = m.StepsLeft
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	if bo != 2 {
		aa = bo
		aE = v
		goto g
	}
c:
	C = C + 24
	goto R
t:
	av = 0
	goto ag
i:
	ax = 0
	goto w
ah:
	ax = 1
	goto w
U:
	*(*int32)(unsafe.Add(a, _consts[59])) = a4
	N = G
	O = v
	goto o
l:
	aD = 0
	goto W
X:
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = u
	*(*uint8)(unsafe.Add(a, uint32(b)+319)) = uint8(t)
	cH = y & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+287)) = uint8(cH)
	m.StepsLeft = c - 1
	bB = Fn2513(m, l0)
	a = m.M
	c = m.StepsLeft
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	ac = e
	ad = bB
	E = bB
	goto p
Y:
	bD = bC
	goto Z
ai:
	d = E
	j = N
	k = u
	o = O
	g = cT
	p = ac
	P = t
	l = cR
	q = ad
	aG = cU
	bG = bC
	goto k
aa:
	*(*int32)(unsafe.Add(a, uint32(aF)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(aF))) = bE
	goto ai
M:
	cV = *(*int32)(unsafe.Add(a, uint32(d)+320))
	*(*int32)(unsafe.Add(a, _consts[61])) = cV
	r = aG & 1
	if r == 0 {
		goto aj
	}
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = k
	*(*uint8)(unsafe.Add(a, uint32(b)+287)) = uint8(r)
	w = P & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+319)) = uint8(w)
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = j
	m.StepsLeft = c - 1
	Fn2493(m, d, l1, base.B2i32(j == 2))
	a = m.M
	c = m.StepsLeft
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	cY = *(*int32)(unsafe.Add(a, uint32(l1)+268))
	if cY != 0 {
		goto al
	}
am:
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = k
	*(*uint8)(unsafe.Add(a, uint32(b)+287)) = uint8(r)
	*(*uint8)(unsafe.Add(a, uint32(b)+319)) = uint8(w)
	m.StepsLeft = c - 1
	Fn2488(m, d)
	a = m.M
	c = m.StepsLeft
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if c1&83 == 16 {
		goto an
	}
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = k
	*(*uint8)(unsafe.Add(a, uint32(b)+287)) = uint8(r)
	*(*uint8)(unsafe.Add(a, uint32(b)+319)) = uint8(w)
	m.StepsLeft = c - 1
	Fn2509(m, d)
	a = m.M
	c = m.StepsLeft
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = c4 | 8
	*(*int32)(unsafe.Add(a, _consts[58])) = g
	*(*int32)(unsafe.Add(a, _consts[59])) = l
	if w != 0 {
		F = d
		goto x
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d)+176))
	bI = 0
	*(*int32)(unsafe.Add(a, uint32(d)+176)) = bI
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = k
	*(*uint8)(unsafe.Add(a, uint32(b)+287)) = uint8(r)
	*(*uint8)(unsafe.Add(a, uint32(b)+319)) = uint8(w)
	c5 = *(*int32)(unsafe.Add(a, _consts[56]))
	m.StepsLeft = c - 1
	aH = m.T0[c5].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, d, k, l1, bI, ae)
	a = m.M
	c = m.StepsLeft
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	if aH != 0 {
		goto ap
	}
	aM = d
aq:
	if ae == 0 {
		F = aM
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = k
	*(*uint8)(unsafe.Add(a, uint32(b)+287)) = uint8(r)
	*(*uint8)(unsafe.Add(a, uint32(b)+319)) = uint8(w)
	m.StepsLeft = c - 1
	Fn4476(m, ae)
	a = m.M
	c = m.StepsLeft
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = k
	*(*uint8)(unsafe.Add(a, uint32(b)+287)) = uint8(r)
	*(*uint8)(unsafe.Add(a, uint32(b)+319)) = uint8(w)
	m.StepsLeft = c - 1
	Fn4606(m, ae)
	a = m.M
	c = m.StepsLeft
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	F = aM
x:
	if r == 0 {
		goto ar
	}
as:
	bR = *(*int32)(unsafe.Add(a, uint32(F)+4))
	df = int32(*(*uint8)(unsafe.Add(a, uint32(bR)+4)))
	if df&32 == 0 {
		goto y
	}
	dg = *(*int32)(unsafe.Add(a, _consts[62]))
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	if uint32(dg) <= uint32(int32(uint32(bS-1)>>2)) {
		goto y
	}
	dh = *(*int32)(unsafe.Add(a, _consts[63]))
	*(*int32)(unsafe.Add(a, uint32(dh+bS))) = F
y:
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = k
	*(*uint8)(unsafe.Add(a, uint32(b)+287)) = uint8(r)
	*(*uint8)(unsafe.Add(a, uint32(b)+319)) = uint8(w)
	m.StepsLeft = c - 1
	Fn2527(m, F, l2)
	a = m.M
	c = m.StepsLeft
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	ah = F
	goto f
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = k
	*(*uint8)(unsafe.Add(a, uint32(b)+287)) = uint8(r)
	bH = 1
	cW = P & bH
	*(*uint8)(unsafe.Add(a, uint32(b)+319)) = uint8(cW)
	*(*int64)(unsafe.Add(a, _consts[64])) = 0
	*(*uint8)(unsafe.Add(a, _consts[60])) = uint8(bH)
	goto ak
al:
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = k
	*(*uint8)(unsafe.Add(a, uint32(b)+287)) = uint8(r)
	*(*uint8)(unsafe.Add(a, uint32(b)+319)) = uint8(w)
	m.StepsLeft = c - 1
	Fn2497(m, d, l1)
	a = m.M
	c = m.StepsLeft
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	goto am
an:
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = k
	*(*uint8)(unsafe.Add(a, uint32(b)+287)) = uint8(r)
	*(*uint8)(unsafe.Add(a, uint32(b)+319)) = uint8(w)
	m.StepsLeft = c - 1
	Fn2510(m, d)
	a = m.M
	c = m.StepsLeft
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	goto ao
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = k
	*(*uint8)(unsafe.Add(a, uint32(b)+287)) = uint8(r)
	*(*uint8)(unsafe.Add(a, uint32(b)+319)) = uint8(w)
	bJ = *(*int32)(unsafe.Add(a, _consts[57]))
	aI = *(*int32)(unsafe.Add(a, uint32(bJ)+16))
	bK = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	c7 = *(*int32)(unsafe.Add(a, uint32(bJ)+12))
	bL = *(*int32)(unsafe.Add(a, uint32(aI+(bK|c7)<<2)))
	if bL == -1 {
		goto z
	}
	aJ = bL + aI
	bM = *(*int32)(unsafe.Add(a, uint32(aJ)+20))
	if bM == l2 {
		aL = aJ
		goto A
	}
	af = aJ
	ag = bM
at:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(af)+16))
	if base.B2i32(ag == 0)|base.B2i32(c8 != bK) != 0 {
		goto B
	}
	bN = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	c9 = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if bN != c9 {
		goto B
	}
	m.StepsLeft = c - 1
	da = Fn6131(m, ag+16, l2+16, bN)
	a = m.M
	c = m.StepsLeft
	if da == 0 {
		aL = af
		goto A
	}
B:
	bO = *(*int32)(unsafe.Add(a, uint32(af)+12))
	if bO == -1 {
		goto z
	}
	aK = bO + aI
	bP = *(*int32)(unsafe.Add(a, uint32(aK)+20))
	if bP != l2 {
		af = aK
		ag = bP
		goto at
	}
	aL = aK
A:
	bQ = aL
au:
	*(*int32)(unsafe.Add(a, uint32(bQ))) = aH
	aM = aH
	goto aq
z:
	bQ = 0
	goto au
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = k
	*(*uint8)(unsafe.Add(a, uint32(b)+287)) = uint8(r)
	*(*uint8)(unsafe.Add(a, uint32(b)+319)) = uint8(w)
	m.StepsLeft = c - 1
	Fn4549(m)
	a = m.M
	c = m.StepsLeft
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = k
	*(*uint8)(unsafe.Add(a, uint32(b)+287)) = uint8(r)
	*(*uint8)(unsafe.Add(a, uint32(b)+319)) = uint8(w)
	m.StepsLeft = c - 1
	Fn4550(m)
	a = m.M
	c = m.StepsLeft
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	goto as
N:
	dj = 0
	*(*uint8)(unsafe.Add(a, _consts[60])) = uint8(dj)
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = k
	*(*uint8)(unsafe.Add(a, uint32(b)+287)) = uint8(aN)
	dk = P & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+319)) = uint8(dk)
	m.StepsLeft = c - 1
	Fn4550(m)
	a = m.M
	c = m.StepsLeft
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	goto O
K:
	bT = int32(dB)
	m.G0 = b
	bU = *(*int32)(unsafe.Add(a, uint32(bT+4)))
	aO = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = b + 12
	aP = 0
	bW = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	if base.B2i32(bW == aP)|base.B2i32(bV == aP) == aP {
		goto av
	}
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	if aQ != 0 {
		goto ax
	}
	m.StepsLeft = c - 1
	Fn5958(m, aO, bU)
	a = m.M
	c = m.StepsLeft
	dA = m.ExcPending
	if dA != 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
av:
	dp = *(*int32)(unsafe.Add(a, uint32(aO)))
	if dp == bV {
		goto ay
	}
	aQ = 0
az:
	goto aw
ay:
	aQ = bW
	goto az
ax:
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(b)+319)))
	dr = *(*int32)(unsafe.Add(a, uint32(b)+312))
	ds = *(*int32)(unsafe.Add(a, uint32(b)+308))
	dt = *(*int32)(unsafe.Add(a, uint32(b)+304))
	du = *(*int32)(unsafe.Add(a, uint32(b)+300))
	dv = *(*int32)(unsafe.Add(a, uint32(b)+296))
	dw = *(*int32)(unsafe.Add(a, uint32(b)+292))
	dx = *(*int32)(unsafe.Add(a, uint32(b)+288))
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(b)+287)))
	dz = *(*int32)(unsafe.Add(a, uint32(b)+280))
	n = dw
	aT = aQ
	A = dr
	Q = dq
	z = ds
	h = dz
	e = dv
	i = dx
	f = du
	s = dt
	y = dy
	aU = bU
	goto C
}
func Fn2789(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var df, hg, t, hh, hi, u, v, n, c, X, e, f, i, aU, hj, hk int32
	var dg, Y, dh, di, hl, d, aV, hm, aW, hn, aX, ho, hp, aY, dj, hq int32
	var aZ, dk, Z, a0, dl, dm, hr, a1, hs, ht, aa, dn, a2, do, dp, hu int32
	var a3, a4, dq, ab, hv, hw, dr, hx, ds, dt, du, ac, hy, hz, hA, dv int32
	var hB, hC, hD, w, a5, dw, hE, dx, a6, dy, ad, ae, hF, dz, hG, hH int32
	var dA, a7, dB, a8, af, hI, hJ, a9, dC, ba, hK, bb, hL, dD, hM, bc int32
	var dE, dF, dG, dH, hN, x, bd, dI, hO, dJ, be, dK, ag, ah, hP, dL int32
	var hQ, hR, dM, bf, dN, bg, ai, hS, hT, hU, y, dO, aj, bh, dP, bi int32
	var hV, bj, hW, dQ, hX, bk, dR, dS, dT, dU, ak, hY, hZ, h0, dV, h1 int32
	var bl, dW, al, bm, dX, dY, h2, bn, h3, h4, am, dZ, bo, d0, d1, h5 int32
	var bp, bq, d2, z, h6, h7, d3, h8, d4, d5, d6, br, h9, ia, d7, ib int32
	var d8, d9, ea, ic, id, ie, bs, eb, bt, ig, bu, ih, ec, ii, bv, ed int32
	var ee, bw, bx, by, ij, j, ef, ik, il, bz, bA, im, eg, bB, eh, an int32
	var ao, in, ei, io, ip, ej, bC, ek, bD, ap, iq, ir, is, it, bE, el int32
	var bF, iu, bG, iv, em, iw, bH, en, eo, ep, ix, A, B, iy, aq, iz int32
	var ar, iA, as, iB, bI, o, eq, er, es, et, bJ, eu, ev, ew, bK, ex int32
	var ey, iC, C, D, bL, ez, bM, iD, bN, iE, eA, iF, eB, eC, eD, iG int32
	var eE, eF, iH, k, eG, iI, iJ, bO, bP, iK, eH, bQ, eI, at, au, iL int32
	var eJ, iM, iN, eK, bR, eL, bS, av, iO, iP, iQ, iR, bT, eM, bU, iS int32
	var bV, iT, eN, iU, bW, eO, eP, eQ, iV, E, F, iW, aw, iX, ax, iY int32
	var ay, iZ, bX, p, eR, eS, eT, eU, bY, eV, eW, eX, bZ, eY, eZ, i0 int32
	var G, H, b0, e0, b1, i1, b2, i2, e1, i3, e2, e3, e4, i4, e5, e6 int32
	var i5, l, e7, i6, i7, b3, b4, i8, e8, b5, e9, az, aA, i9, fa, ja int32
	var jb, fb, b6, fc, b7, aB, jc, jd, je, fd, jf, b8, fe, b9, jg, ca int32
	var jh, ff, ji, cb, fg, fh, fi, jj, I, J, jk, aC, jl, aD, jm, aE int32
	var jn, cc, q, fj, fk, fl, fm, cd, fn, fo, fp, ce, fq, fr, jo, K int32
	var L, cf, fs, cg, jp, ch, jq, ft, jr, fu, fv, fw, js, ci, cj, ck int32
	var jt, fx, fy, cl, ju, cm, jv, jw, fz, cn, jx, jy, jz, N, co, fA int32
	var jA, fB, cp, fC, aF, aG, jB, fD, jC, jD, fE, cq, fF, cr, aH, jE int32
	var jF, fG, cs, jG, jH, h, fH, ct, jI, jJ, O, fI, fJ, aI, cu, fK int32
	var cv, jK, cw, jL, fL, jM, aJ, fM, fN, fO, fP, cx, jN, jO, fQ, jP int32
	var fR, fS, jQ, jR, jS, fT, jT, P, jU, jV, jW, cy, fU, cz, jX, cA int32
	var jY, fV, jZ, fW, fX, fY, j0, j1, j2, cB, fZ, cC, j3, cD, j4, f0 int32
	var j5, f1, f2, Q, f3, j6, cE, f4, aK, cF, f5, f6, j7, cG, j8, j9 int32
	var aL, f7, cH, f8, f9, ka, cI, cJ, ga, R, kb, kc, gb, kd, gc, gd int32
	var ge, cK, ke, kf, gf, kg, gg, gh, kh, ki, cL, gi, cM, kj, cN, kk int32
	var gj, kl, gk, gl, gm, gn, km, kn, ko, gp, kp, kq, g, kr, cO, gq int32
	var cP, ks, cQ, kt, gr, ku, gs, aM, gt, gu, kv, kw, gv, S, kx, aN int32
	var ky, aO, kz, aP, kA, cR, r, gw, gx, gy, gz, cS, gA, gB, gC, cT int32
	var gD, gE, kB, T, aQ, U, kC, kD, gF, kE, gG, gH, gI, cU, kF, kG int32
	var gJ, kH, gK, gL, gM, kI, kJ, kK, kL, kM, gN, kN, cV, gO, kO, cW int32
	var kP, gP, cX, cY, kQ, cZ, kR, gQ, kS, gR, gS, gT, kT, kU, c0, c1 int32
	var c2, c3, c4, c5, c6, s, kV, c7, kW, c8, kX, kY, gU, V, kZ, gV int32
	var gW, gX, c9, aR, gY, gZ, k0, da, k1, k2, g0, aS, db, g1, g2, k3 int32
	var dc, dd, W, k4, k5, g3, k6, g4, g5, g6, aT, k7, k8, g7, k9, g8 int32
	var g9, ha, la, lb, hb, hc, lc, hd, he, ld, le, de, lf, hf int32
	var lg, lh, li, lj, lk, ll, lm, ln, lo, lp int64
	_, _, _ = ik, iI, i6
	df = 0
	hg = m.G0
	t = hg - 96
	m.G0 = t
	*(*int64)(unsafe.Add(a, uint32(t)+56)) = 0
	hh = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	hi = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	u = l0
	v = l1
	n = hi
	c = t
	X = df
	e = df
	f = t + 95
	i = t + 94
	aU = hh
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aU != 0 {
		goto H
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if v != 0 {
		goto I
	}
	hc = 0
	if s == hc {
		de = hc
		goto J
	}
	lc = *(*int32)(unsafe.Add(a, uint32(s)+12))
	hd = s
	he = lc
K:
	ld = 0
	*(*uint8)(unsafe.Add(a, uint32(hd+he)+16)) = uint8(ld)
	le = *(*int32)(unsafe.Add(a, uint32(c)+56))
	de = le
J:
	lf = *(*int32)(unsafe.Add(a, _consts[11]))
	m.G0 = c + 96
	if de != 0 {
		goto L
	}
	hf = lf
M:
	m.StepsLeft = b
	return hf
H:
	hj = int32(*(*uint8)(unsafe.Add(a, uint32(u)+8)))
	if hj&4 != 0 {
		goto N
	}
	hk = *(*int32)(unsafe.Add(a, uint32(n)+16))
	dg = hk
	Y = X
	dh = n + 24
O:
	di = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if di != 7 {
		goto P
	}
	d = *(*int32)(unsafe.Add(a, uint32(n)))
	aV = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if aV != 0 {
		goto Q
	}
	aX = 1
R:
	m.StepsLeft = b - 1
	Fn4634(m, c+56, aX)
	a = m.M
	b = m.StepsLeft
	ho = m.ExcPending
	if ho != 0 {
		goto a
	}
	hp = *(*int32)(unsafe.Add(a, uint32(c)+56))
	aY = aX
	dj = hp
S:
	hq = 35
	*(*uint8)(unsafe.Add(a, uint32(aY+dj+15))) = uint8(hq)
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(aZ)+12)) = aY
	if e < 0 {
		goto T
	}
	ht = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+95)) = uint8(ht)
	aa = e
	dn = f
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a2 = dn - 1
	do = 10
	dp = base.I32_div_u_s(aa, do)
	hu = aa - dp*do | 48
	*(*uint8)(unsafe.Add(a, uint32(a2))) = uint8(hu)
	if 9 < uint32(aa) {
		aa = dp
		dn = a2
		goto U
	}
	a3 = a2
V:
	a4 = f - a3
	dq = *(*int32)(unsafe.Add(a, uint32(aZ)+12))
	ab = a4 + dq
	hv = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if uint32(hv) <= uint32(ab) {
		goto W
	}
	ds = dq
	dt = aZ
X:
	if a4 != 0 {
		goto Y
	}
Z:
	du = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(du)+12)) = ab
	ac = ab + 1
	hy = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if uint32(hy) <= uint32(ac) {
		goto aa
	}
	dv = du
ab:
	hB = 32
	*(*uint8)(unsafe.Add(a, uint32(dv+ac+15))) = uint8(hB)
	hC = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(hC)+12)) = ac
	hD = *(*int32)(unsafe.Add(a, _consts[41]))
	w = *(*int32)(unsafe.Add(a, uint32(hD)))
	a5 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	dw = *(*int32)(unsafe.Add(a, uint32(w)+8))
	hE = *(*int32)(unsafe.Add(a, uint32(d)+12))
	dx = *(*int32)(unsafe.Add(a, uint32(a5+(dw|hE)<<2)))
	if dx == -1 {
		goto k
	}
	a6 = dx + a5
	dy = *(*int32)(unsafe.Add(a, uint32(a6)+20))
	if dy == w {
		a8 = a6
		goto l
	}
	ad = a6
	ae = dy
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hF = *(*int32)(unsafe.Add(a, uint32(ad)+16))
	if base.B2i32(ae == 0)|base.B2i32(hF != dw) != 0 {
		goto m
	}
	dz = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	hG = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if dz != hG {
		goto m
	}
	m.StepsLeft = b - 1
	hH = Fn6131(m, ae+16, w+16, dz)
	a = m.M
	b = m.StepsLeft
	if hH == 0 {
		a8 = ad
		goto l
	}
m:
	dA = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	if dA == -1 {
		goto k
	}
	a7 = dA + a5
	dB = *(*int32)(unsafe.Add(a, uint32(a7)+20))
	if dB != w {
		ad = a7
		ae = dB
		goto ac
	}
	a8 = a7
l:
	af = a8
ad:
	if af != 0 {
		goto ae
	}
	bs = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if bs == 0 {
		goto af
	}
	eb = *(*int32)(unsafe.Add(a, uint32(bs)+12))
	bt = eb + 21
	ig = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if uint32(bt) < uint32(ig) {
		bv = bs
		ed = bt
		ee = eb
		goto ag
	}
	bu = bt
ah:
	m.StepsLeft = b - 1
	Fn4634(m, c+56, bu)
	a = m.M
	b = m.StepsLeft
	ih = m.ExcPending
	if ih != 0 {
		goto a
	}
	ec = *(*int32)(unsafe.Add(a, uint32(c)+56))
	ii = *(*int32)(unsafe.Add(a, uint32(ec)+12))
	bv = ec
	ed = bu
	ee = ii
ag:
	bw = bv + ee
	li = *(*int64)(unsafe.Add(a, _consts[65]))
	*(*int64)(unsafe.Add(a, uint32(bw)+29)) = li
	lj = *(*int64)(unsafe.Add(a, _consts[66]))
	*(*int64)(unsafe.Add(a, uint32(bw)+24)) = lj
	lk = *(*int64)(unsafe.Add(a, _consts[67]))
	*(*int64)(unsafe.Add(a, uint32(bw)+16)) = lk
	bx = bv
	by = ed
n:
	*(*int32)(unsafe.Add(a, uint32(bx)+12)) = by
	ij = *(*int32)(unsafe.Add(a, _consts[41]))
	j = *(*int32)(unsafe.Add(a, uint32(ij)+12))
	ef = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if ef == 0 {
		goto ai
	}
	bz = ef
aj:
	bA = *(*int32)(unsafe.Add(a, uint32(d)+16))
	im = *(*int32)(unsafe.Add(a, uint32(d)+12))
	eg = *(*int32)(unsafe.Add(a, uint32(bA+(im|bz)<<2)))
	if eg == -1 {
		goto o
	}
	bB = eg + bA
	eh = *(*int32)(unsafe.Add(a, uint32(bB)+20))
	if eh == j {
		bD = bB
		goto p
	}
	an = bB
	ao = eh
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	in = *(*int32)(unsafe.Add(a, uint32(an)+16))
	if base.B2i32(ao == 0)|base.B2i32(in != bz) != 0 {
		goto q
	}
	ei = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	io = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if ei != io {
		goto q
	}
	m.StepsLeft = b - 1
	ip = Fn6131(m, ao+16, j+16, ei)
	a = m.M
	b = m.StepsLeft
	if ip == 0 {
		bD = an
		goto p
	}
q:
	ej = *(*int32)(unsafe.Add(a, uint32(an)+12))
	if ej == -1 {
		goto o
	}
	bC = ej + bA
	ek = *(*int32)(unsafe.Add(a, uint32(bC)+20))
	if ek != j {
		an = bC
		ao = ek
		goto ak
	}
	bD = bC
p:
	ap = bD
al:
	if ap != 0 {
		goto am
	}
an:
	iH = *(*int32)(unsafe.Add(a, _consts[41]))
	k = *(*int32)(unsafe.Add(a, uint32(iH)+20))
	eG = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if eG == 0 {
		goto ao
	}
	bO = eG
ap:
	bP = *(*int32)(unsafe.Add(a, uint32(d)+16))
	iK = *(*int32)(unsafe.Add(a, uint32(d)+12))
	eH = *(*int32)(unsafe.Add(a, uint32(bP+(iK|bO)<<2)))
	if eH == -1 {
		goto r
	}
	bQ = eH + bP
	eI = *(*int32)(unsafe.Add(a, uint32(bQ)+20))
	if eI == k {
		bS = bQ
		goto s
	}
	at = bQ
	au = eI
aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iL = *(*int32)(unsafe.Add(a, uint32(at)+16))
	if base.B2i32(au == 0)|base.B2i32(iL != bO) != 0 {
		goto t
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(au)+12))
	iM = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if eJ != iM {
		goto t
	}
	m.StepsLeft = b - 1
	iN = Fn6131(m, au+16, k+16, eJ)
	a = m.M
	b = m.StepsLeft
	if iN == 0 {
		bS = at
		goto s
	}
t:
	eK = *(*int32)(unsafe.Add(a, uint32(at)+12))
	if eK == -1 {
		goto r
	}
	bR = eK + bP
	eL = *(*int32)(unsafe.Add(a, uint32(bR)+20))
	if eL != k {
		at = bR
		au = eL
		goto aq
	}
	bS = bR
s:
	av = bS
ar:
	if av != 0 {
		goto as
	}
at:
	i5 = *(*int32)(unsafe.Add(a, _consts[41]))
	l = *(*int32)(unsafe.Add(a, uint32(i5)+8))
	e7 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if e7 == 0 {
		goto au
	}
	b3 = e7
av:
	b4 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	i8 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	e8 = *(*int32)(unsafe.Add(a, uint32(b4+(i8|b3)<<2)))
	if e8 == -1 {
		goto u
	}
	b5 = e8 + b4
	e9 = *(*int32)(unsafe.Add(a, uint32(b5)+20))
	if e9 == l {
		b7 = b5
		goto v
	}
	az = b5
	aA = e9
aw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i9 = *(*int32)(unsafe.Add(a, uint32(az)+16))
	if base.B2i32(aA == 0)|base.B2i32(i9 != b3) != 0 {
		goto w
	}
	fa = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	ja = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if fa != ja {
		goto w
	}
	m.StepsLeft = b - 1
	jb = Fn6131(m, aA+16, l+16, fa)
	a = m.M
	b = m.StepsLeft
	if jb == 0 {
		b7 = az
		goto v
	}
w:
	fb = *(*int32)(unsafe.Add(a, uint32(az)+12))
	if fb == -1 {
		goto u
	}
	b6 = fb + b4
	fc = *(*int32)(unsafe.Add(a, uint32(b6)+20))
	if fc != l {
		az = b6
		aA = fc
		goto aw
	}
	b7 = b6
v:
	aB = b7
ax:
	if aB != 0 {
		goto ay
	}
	ck = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if ck == 0 {
		goto az
	}
	jt = *(*int32)(unsafe.Add(a, uint32(ck)+12))
	fx = ck
	fy = jt
aA:
	cl = fy + 1
	ju = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if uint32(cl) < uint32(ju) {
		fz = fx
		cn = cl
		goto aB
	}
	cm = cl
aC:
	m.StepsLeft = b - 1
	Fn4634(m, c+56, cm)
	a = m.M
	b = m.StepsLeft
	jv = m.ExcPending
	if jv != 0 {
		goto a
	}
	jw = *(*int32)(unsafe.Add(a, uint32(c)+56))
	fz = jw
	cn = cm
aB:
	jx = 40
	*(*uint8)(unsafe.Add(a, uint32(fz+cn+15))) = uint8(jx)
	jy = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(jy)+12)) = cn
	jz = *(*int32)(unsafe.Add(a, _consts[41]))
	N = *(*int32)(unsafe.Add(a, uint32(jz)+32))
	co = *(*int32)(unsafe.Add(a, uint32(d)+16))
	fA = *(*int32)(unsafe.Add(a, uint32(N)+8))
	jA = *(*int32)(unsafe.Add(a, uint32(d)+12))
	fB = *(*int32)(unsafe.Add(a, uint32(co+(fA|jA)<<2)))
	if fB == -1 {
		goto x
	}
	cp = fB + co
	fC = *(*int32)(unsafe.Add(a, uint32(cp)+20))
	if fC == N {
		cr = cp
		goto y
	}
	aF = cp
	aG = fC
aD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jB = *(*int32)(unsafe.Add(a, uint32(aF)+16))
	if base.B2i32(aG == 0)|base.B2i32(jB != fA) != 0 {
		goto z
	}
	fD = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	jC = *(*int32)(unsafe.Add(a, uint32(N)+12))
	if fD != jC {
		goto z
	}
	m.StepsLeft = b - 1
	jD = Fn6131(m, aG+16, N+16, fD)
	a = m.M
	b = m.StepsLeft
	if jD == 0 {
		cr = aF
		goto y
	}
z:
	fE = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	if fE == -1 {
		goto x
	}
	cq = fE + co
	fF = *(*int32)(unsafe.Add(a, uint32(cq)+20))
	if fF != N {
		aF = cq
		aG = fF
		goto aD
	}
	cr = cq
y:
	aH = cr
aE:
	if aH == 0 {
		goto A
	}
	jE = int32(*(*uint8)(unsafe.Add(a, uint32(aH)+8)))
	if jE == 7 {
		goto aF
	}
	m.StepsLeft = b - 1
	Fn4545(m, 2, 8393742, 0)
	a = m.M
	b = m.StepsLeft
	kO = m.ExcPending
	if kO != 0 {
		goto a
	}
A:
	cW = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if cW == 0 {
		goto aG
	}
	kP = *(*int32)(unsafe.Add(a, uint32(cW)+12))
	gP = cW
	cX = kP
aH:
	cY = cX + 2
	kQ = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if uint32(cY) < uint32(kQ) {
		gR = gP
		gS = cY
		gT = cX
		goto aI
	}
	cZ = cY
aJ:
	m.StepsLeft = b - 1
	Fn4634(m, c+56, cZ)
	a = m.M
	b = m.StepsLeft
	kR = m.ExcPending
	if kR != 0 {
		goto a
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(c)+56))
	kS = *(*int32)(unsafe.Add(a, uint32(gQ)+12))
	gR = gQ
	gS = cZ
	gT = kS
aI:
	kT = 2601
	*(*uint16)(unsafe.Add(a, uint32(gR+gT)+16)) = uint16(kT)
	kU = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(kU)+12)) = gS
	c0 = u
	c1 = v
	c2 = c
	c3 = e + 1
	c4 = f
	c5 = i
	c6 = Y
B:
	u = c0
	v = c1
	n = dh
	c = c2
	X = c6
	e = c3
	f = c4
	i = c5
	aU = aU - 1
	goto G
N:
	dg = X
	Y = X + 1
	dh = n + 16
	goto O
P:
	if di == 0 {
		c0 = u
		c1 = v
		c2 = c
		c3 = e
		c4 = f
		c5 = i
		c6 = Y
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dg
	m.StepsLeft = b - 1
	Fn4545(m, 2, 8397376, c)
	a = m.M
	b = m.StepsLeft
	hl = m.ExcPending
	if hl == 0 {
		c0 = u
		c1 = v
		c2 = c
		c3 = e
		c4 = f
		c5 = i
		c6 = Y
		goto B
	}
a:
	m.StepsLeft = b
	return 0
Q:
	hm = *(*int32)(unsafe.Add(a, uint32(aV)+12))
	aW = hm + 1
	hn = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if uint32(aW) < uint32(hn) {
		aY = aW
		dj = aV
		goto S
	}
	aX = aW
	goto R
T:
	dk = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+95)) = uint8(dk)
	Z = dk - e
	a0 = i
aK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dl = 10
	dm = base.I32_div_u_s(Z, dl)
	hr = Z - dm*dl | 48
	*(*uint8)(unsafe.Add(a, uint32(a0))) = uint8(hr)
	a1 = a0 - 1
	if 9 < uint32(Z) {
		Z = dm
		a0 = a1
		goto aK
	}
	hs = 45
	*(*uint8)(unsafe.Add(a, uint32(a1))) = uint8(hs)
	a3 = a1
	goto V
W:
	m.StepsLeft = b - 1
	Fn4634(m, c+56, ab)
	a = m.M
	b = m.StepsLeft
	hw = m.ExcPending
	if hw != 0 {
		goto a
	}
	dr = *(*int32)(unsafe.Add(a, uint32(c)+56))
	hx = *(*int32)(unsafe.Add(a, uint32(dr)+12))
	ds = hx
	dt = dr
	goto X
Y:
	base.MemoryCopy(m, ds+dt+16, a3, a4)
	goto Z
aa:
	m.StepsLeft = b - 1
	Fn4634(m, c+56, ac)
	a = m.M
	b = m.StepsLeft
	hz = m.ExcPending
	if hz != 0 {
		goto a
	}
	hA = *(*int32)(unsafe.Add(a, uint32(c)+56))
	dv = hA
	goto ab
k:
	af = 0
	goto ad
ae:
	hI = int32(*(*uint8)(unsafe.Add(a, uint32(af)+8)))
	if hI != 6 {
		goto aL
	}
	dH = 0
	hN = *(*int32)(unsafe.Add(a, _consts[41]))
	x = *(*int32)(unsafe.Add(a, uint32(hN)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(d)+16))
	dI = *(*int32)(unsafe.Add(a, uint32(x)+8))
	hO = *(*int32)(unsafe.Add(a, uint32(d)+12))
	dJ = *(*int32)(unsafe.Add(a, uint32(bd+(dI|hO)<<2)))
	if dJ == -1 {
		goto C
	}
	be = dJ + bd
	dK = *(*int32)(unsafe.Add(a, uint32(be)+20))
	if dK == x {
		bg = be
		goto D
	}
	ag = be
	ah = dK
aM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hP = *(*int32)(unsafe.Add(a, uint32(ag)+16))
	if base.B2i32(ah == 0)|base.B2i32(hP != dI) != 0 {
		goto E
	}
	dL = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	hQ = *(*int32)(unsafe.Add(a, uint32(x)+12))
	if dL != hQ {
		goto E
	}
	m.StepsLeft = b - 1
	hR = Fn6131(m, ah+16, x+16, dL)
	a = m.M
	b = m.StepsLeft
	if hR == 0 {
		bg = ag
		goto D
	}
E:
	dM = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	if dM == -1 {
		goto C
	}
	bf = dM + bd
	dN = *(*int32)(unsafe.Add(a, uint32(bf)+20))
	if dN != x {
		ag = bf
		ah = dN
		goto aM
	}
	bg = bf
D:
	ai = bg
aN:
	if ai == 0 {
		y = dH
		goto F
	}
	hS = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+8)))
	if hS == 4 {
		goto aO
	}
	m.StepsLeft = b - 1
	Fn4545(m, 2, 8403146, 0)
	a = m.M
	b = m.StepsLeft
	hU = m.ExcPending
	if hU != 0 {
		goto a
	}
	y = dH
F:
	dO = *(*int32)(unsafe.Add(a, uint32(af)))
	aj = *(*int32)(unsafe.Add(a, uint32(dO)+12))
	bh = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if bh != 0 {
		goto aP
	}
	bj = aj
aQ:
	m.StepsLeft = b - 1
	Fn4634(m, c+56, bj)
	a = m.M
	b = m.StepsLeft
	hW = m.ExcPending
	if hW != 0 {
		goto a
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(c)+56))
	hX = *(*int32)(unsafe.Add(a, uint32(dQ)+12))
	bk = bj
	dR = dQ
	dS = hX
aR:
	if aj != 0 {
		goto aS
	}
aT:
	dU = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(dU)+12)) = bk
	ak = bk + 1
	hY = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if uint32(hY) <= uint32(ak) {
		goto aU
	}
	dV = dU
aV:
	h1 = 40
	*(*uint8)(unsafe.Add(a, uint32(dV+ak+15))) = uint8(h1)
	bl = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(bl)+12)) = ak
	if y < 0 {
		goto aW
	}
	h4 = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+95)) = uint8(h4)
	am = y
	dZ = f
aX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bo = dZ - 1
	d0 = 10
	d1 = base.I32_div_u_s(am, d0)
	h5 = am - d1*d0 | 48
	*(*uint8)(unsafe.Add(a, uint32(bo))) = uint8(h5)
	if 9 < uint32(am) {
		am = d1
		dZ = bo
		goto aX
	}
	bp = bo
aY:
	bq = f - bp
	d2 = *(*int32)(unsafe.Add(a, uint32(bl)+12))
	z = bq + d2
	h6 = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if uint32(h6) <= uint32(z) {
		goto aZ
	}
	d4 = d2
	d5 = bl
a0:
	if bq != 0 {
		goto a1
	}
a2:
	d6 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(d6)+12)) = z
	br = z + 3
	h9 = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if uint32(h9) <= uint32(br) {
		goto a3
	}
	d8 = d6
	d9 = z
a4:
	ea = d8 + d9
	ic = int32(*(*uint8)(unsafe.Add(a, _consts[68])))
	*(*uint8)(unsafe.Add(a, uint32(ea)+18)) = uint8(ic)
	id = int32(*(*uint16)(unsafe.Add(a, _consts[69])))
	*(*uint16)(unsafe.Add(a, uint32(ea)+16)) = uint16(id)
	ie = *(*int32)(unsafe.Add(a, uint32(c)+56))
	bx = ie
	by = br
	goto n
aL:
	m.StepsLeft = b - 1
	Fn4545(m, 2, 8472418, 0)
	a = m.M
	b = m.StepsLeft
	hJ = m.ExcPending
	if hJ != 0 {
		goto a
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if a9 == 0 {
		goto a5
	}
	dC = *(*int32)(unsafe.Add(a, uint32(a9)+12))
	ba = dC + 16
	hK = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if uint32(ba) < uint32(hK) {
		bc = a9
		dE = ba
		dF = dC
		goto a6
	}
	bb = ba
a7:
	m.StepsLeft = b - 1
	Fn4634(m, c+56, bb)
	a = m.M
	b = m.StepsLeft
	hL = m.ExcPending
	if hL != 0 {
		goto a
	}
	dD = *(*int32)(unsafe.Add(a, uint32(c)+56))
	hM = *(*int32)(unsafe.Add(a, uint32(dD)+12))
	bc = dD
	dE = bb
	dF = hM
a6:
	dG = bc + dF
	lg = *(*int64)(unsafe.Add(a, _consts[70]))
	*(*int64)(unsafe.Add(a, uint32(dG)+24)) = lg
	lh = *(*int64)(unsafe.Add(a, _consts[71]))
	*(*int64)(unsafe.Add(a, uint32(dG)+16)) = lh
	bx = bc
	by = dE
	goto n
a5:
	bb = 16
	goto a7
C:
	ai = 0
	goto aN
aO:
	hT = *(*int32)(unsafe.Add(a, uint32(ai)))
	y = hT
	goto F
aP:
	dP = *(*int32)(unsafe.Add(a, uint32(bh)+12))
	bi = dP + aj
	hV = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if uint32(bi) < uint32(hV) {
		bk = bi
		dR = bh
		dS = dP
		goto aR
	}
	bj = bi
	goto aQ
aS:
	dT = 16
	base.MemoryCopy(m, dR+dS+dT, dO+dT, aj)
	goto aT
aU:
	m.StepsLeft = b - 1
	Fn4634(m, c+56, ak)
	a = m.M
	b = m.StepsLeft
	hZ = m.ExcPending
	if hZ != 0 {
		goto a
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	dV = h0
	goto aV
aW:
	dW = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+95)) = uint8(dW)
	al = dW - y
	bm = i
a8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dX = 10
	dY = base.I32_div_u_s(al, dX)
	h2 = al - dY*dX | 48
	*(*uint8)(unsafe.Add(a, uint32(bm))) = uint8(h2)
	bn = bm - 1
	if 9 < uint32(al) {
		al = dY
		bm = bn
		goto a8
	}
	h3 = 45
	*(*uint8)(unsafe.Add(a, uint32(bn))) = uint8(h3)
	bp = bn
	goto aY
aZ:
	m.StepsLeft = b - 1
	Fn4634(m, c+56, z)
	a = m.M
	b = m.StepsLeft
	h7 = m.ExcPending
	if h7 != 0 {
		goto a
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	h8 = *(*int32)(unsafe.Add(a, uint32(d3)+12))
	d4 = h8
	d5 = d3
	goto a0
a1:
	base.MemoryCopy(m, d4+d5+16, bp, bq)
	goto a2
a3:
	m.StepsLeft = b - 1
	Fn4634(m, c+56, br)
	a = m.M
	b = m.StepsLeft
	ia = m.ExcPending
	if ia != 0 {
		goto a
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	ib = *(*int32)(unsafe.Add(a, uint32(d7)+12))
	d8 = d7
	d9 = ib
	goto a4
af:
	bu = 21
	goto ah
ai:
	m.StepsLeft = b - 1
	ik = Fn4509(m, j)
	a = m.M
	b = m.StepsLeft
	il = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bz = il
	goto aj
o:
	ap = 0
	goto al
am:
	iq = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+8)))
	if iq != 6 {
		goto a9
	}
	A = *(*int32)(unsafe.Add(a, uint32(ap)))
	B = A + 16
	if B&3 == 0 {
		o = B
		goto c
	}
	iy = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if iy == 0 {
		goto ba
	}
	aq = A + 17
	if aq&3 == 0 {
		o = aq
		goto c
	}
	iz = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	if iz == 0 {
		C = aq
		goto d
	}
	ar = A + 18
	if ar&3 == 0 {
		o = ar
		goto c
	}
	iA = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	if iA == 0 {
		C = ar
		goto d
	}
	as = A + 19
	if as&3 == 0 {
		o = as
		goto c
	}
	iB = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	if iB == 0 {
		C = as
		goto d
	}
	bI = A + 20
	if bI&3 != 0 {
		C = bI
		goto d
	}
	o = bI
c:
	eq = o - 5
	er = o - 4
bb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	es = 4
	et = eq + es
	bJ = er + es
	eu = *(*int32)(unsafe.Add(a, uint32(bJ)))
	ev = -2139062144
	if (16843008-eu|eu)&ev == ev {
		eq = et
		er = bJ
		goto bb
	}
	ew = et
	bK = bJ
bc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ex = 1
	ey = ew + ex
	iC = int32(*(*uint8)(unsafe.Add(a, uint32(bK))))
	if iC != 0 {
		ew = ey
		bK = bK + ex
		goto bc
	}
	C = ey
d:
	D = C - B
bd:
	bL = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if bL != 0 {
		goto be
	}
	bN = D
bf:
	m.StepsLeft = b - 1
	Fn4634(m, c+56, bN)
	a = m.M
	b = m.StepsLeft
	iE = m.ExcPending
	if iE != 0 {
		goto a
	}
	eA = *(*int32)(unsafe.Add(a, uint32(c)+56))
	iF = *(*int32)(unsafe.Add(a, uint32(eA)+12))
	eB = bN
	eC = eA
	eD = iF
bg:
	if D != 0 {
		goto bh
	}
bi:
	iG = *(*int32)(unsafe.Add(a, uint32(c)+56))
	eE = iG
	eF = eB
bj:
	*(*int32)(unsafe.Add(a, uint32(eE)+12)) = eF
	goto an
a9:
	ir = *(*int32)(unsafe.Add(a, _consts[41]))
	is = *(*int32)(unsafe.Add(a, uint32(ir)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = is + 16
	m.StepsLeft = b - 1
	Fn4545(m, 2, 8472389, c+48)
	a = m.M
	b = m.StepsLeft
	it = m.ExcPending
	if it != 0 {
		goto a
	}
	bE = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if bE == 0 {
		goto bk
	}
	el = *(*int32)(unsafe.Add(a, uint32(bE)+12))
	bF = el + 9
	iu = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if uint32(bF) < uint32(iu) {
		bH = bE
		en = bF
		eo = el
		goto bl
	}
	bG = bF
bm:
	m.StepsLeft = b - 1
	Fn4634(m, c+56, bG)
	a = m.M
	b = m.StepsLeft
	iv = m.ExcPending
	if iv != 0 {
		goto a
	}
	em = *(*int32)(unsafe.Add(a, uint32(c)+56))
	iw = *(*int32)(unsafe.Add(a, uint32(em)+12))
	bH = em
	en = bG
	eo = iw
bl:
	ep = bH + eo
	ix = int32(*(*uint8)(unsafe.Add(a, _consts[72])))
	*(*uint8)(unsafe.Add(a, uint32(ep)+24)) = uint8(ix)
	ll = *(*int64)(unsafe.Add(a, _consts[73]))
	*(*int64)(unsafe.Add(a, uint32(ep)+16)) = ll
	eE = bH
	eF = en
	goto bj
bk:
	bG = 9
	goto bm
ba:
	D = 0
	goto bd
be:
	ez = *(*int32)(unsafe.Add(a, uint32(bL)+12))
	bM = ez + D
	iD = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if uint32(bM) < uint32(iD) {
		eB = bM
		eC = bL
		eD = ez
		goto bg
	}
	bN = bM
	goto bf
bh:
	base.MemoryCopy(m, eC+eD+16, B, D)
	goto bi
ao:
	m.StepsLeft = b - 1
	iI = Fn4509(m, k)
	a = m.M
	b = m.StepsLeft
	iJ = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bO = iJ
	goto ap
r:
	av = 0
	goto ar
as:
	iO = int32(*(*uint8)(unsafe.Add(a, uint32(av)+8)))
	if iO != 6 {
		goto bn
	}
	E = *(*int32)(unsafe.Add(a, uint32(av)))
	F = E + 16
	if F&3 == 0 {
		p = F
		goto e
	}
	iW = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if iW == 0 {
		goto bo
	}
	aw = E + 17
	if aw&3 == 0 {
		p = aw
		goto e
	}
	iX = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	if iX == 0 {
		G = aw
		goto f
	}
	ax = E + 18
	if ax&3 == 0 {
		p = ax
		goto e
	}
	iY = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	if iY == 0 {
		G = ax
		goto f
	}
	ay = E + 19
	if ay&3 == 0 {
		p = ay
		goto e
	}
	iZ = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	if iZ == 0 {
		G = ay
		goto f
	}
	bX = E + 20
	if bX&3 != 0 {
		G = bX
		goto f
	}
	p = bX
e:
	eR = p - 5
	eS = p - 4
bp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eT = 4
	eU = eR + eT
	bY = eS + eT
	eV = *(*int32)(unsafe.Add(a, uint32(bY)))
	eW = -2139062144
	if (16843008-eV|eV)&eW == eW {
		eR = eU
		eS = bY
		goto bp
	}
	eX = eU
	bZ = bY
bq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eY = 1
	eZ = eX + eY
	i0 = int32(*(*uint8)(unsafe.Add(a, uint32(bZ))))
	if i0 != 0 {
		eX = eZ
		bZ = bZ + eY
		goto bq
	}
	G = eZ
f:
	H = G - F
br:
	b0 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if b0 != 0 {
		goto bs
	}
	b2 = H
bt:
	m.StepsLeft = b - 1
	Fn4634(m, c+56, b2)
	a = m.M
	b = m.StepsLeft
	i2 = m.ExcPending
	if i2 != 0 {
		goto a
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	i3 = *(*int32)(unsafe.Add(a, uint32(e1)+12))
	e2 = b2
	e3 = e1
	e4 = i3
bu:
	if H != 0 {
		goto bv
	}
bw:
	i4 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	e5 = i4
	e6 = e2
bx:
	*(*int32)(unsafe.Add(a, uint32(e5)+12)) = e6
	goto at
bn:
	iP = *(*int32)(unsafe.Add(a, _consts[41]))
	iQ = *(*int32)(unsafe.Add(a, uint32(iP)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = iQ + 16
	m.StepsLeft = b - 1
	Fn4545(m, 2, 8472389, c+32)
	a = m.M
	b = m.StepsLeft
	iR = m.ExcPending
	if iR != 0 {
		goto a
	}
	bT = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if bT == 0 {
		goto by
	}
	eM = *(*int32)(unsafe.Add(a, uint32(bT)+12))
	bU = eM + 9
	iS = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if uint32(bU) < uint32(iS) {
		bW = bT
		eO = bU
		eP = eM
		goto bz
	}
	bV = bU
bA:
	m.StepsLeft = b - 1
	Fn4634(m, c+56, bV)
	a = m.M
	b = m.StepsLeft
	iT = m.ExcPending
	if iT != 0 {
		goto a
	}
	eN = *(*int32)(unsafe.Add(a, uint32(c)+56))
	iU = *(*int32)(unsafe.Add(a, uint32(eN)+12))
	bW = eN
	eO = bV
	eP = iU
bz:
	eQ = bW + eP
	iV = int32(*(*uint8)(unsafe.Add(a, _consts[72])))
	*(*uint8)(unsafe.Add(a, uint32(eQ)+24)) = uint8(iV)
	lm = *(*int64)(unsafe.Add(a, _consts[73]))
	*(*int64)(unsafe.Add(a, uint32(eQ)+16)) = lm
	e5 = bW
	e6 = eO
	goto bx
by:
	bV = 9
	goto bA
bo:
	H = 0
	goto br
bs:
	e0 = *(*int32)(unsafe.Add(a, uint32(b0)+12))
	b1 = e0 + H
	i1 = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if uint32(b1) < uint32(i1) {
		e2 = b1
		e3 = b0
		e4 = e0
		goto bu
	}
	b2 = b1
	goto bt
bv:
	base.MemoryCopy(m, e3+e4+16, F, H)
	goto bw
au:
	m.StepsLeft = b - 1
	i6 = Fn4509(m, l)
	a = m.M
	b = m.StepsLeft
	i7 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	b3 = i7
	goto av
u:
	aB = 0
	goto ax
ay:
	jc = int32(*(*uint8)(unsafe.Add(a, uint32(aB)+8)))
	if jc != 6 {
		goto bB
	}
	I = *(*int32)(unsafe.Add(a, uint32(aB)))
	J = I + 16
	if J&3 == 0 {
		q = J
		goto g
	}
	jk = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if jk == 0 {
		goto bC
	}
	aC = I + 17
	if aC&3 == 0 {
		q = aC
		goto g
	}
	jl = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	if jl == 0 {
		K = aC
		goto h
	}
	aD = I + 18
	if aD&3 == 0 {
		q = aD
		goto g
	}
	jm = int32(*(*uint8)(unsafe.Add(a, uint32(aD))))
	if jm == 0 {
		K = aD
		goto h
	}
	aE = I + 19
	if aE&3 == 0 {
		q = aE
		goto g
	}
	jn = int32(*(*uint8)(unsafe.Add(a, uint32(aE))))
	if jn == 0 {
		K = aE
		goto h
	}
	cc = I + 20
	if cc&3 != 0 {
		K = cc
		goto h
	}
	q = cc
g:
	fj = q - 5
	fk = q - 4
bD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fl = 4
	fm = fj + fl
	cd = fk + fl
	fn = *(*int32)(unsafe.Add(a, uint32(cd)))
	fo = -2139062144
	if (16843008-fn|fn)&fo == fo {
		fj = fm
		fk = cd
		goto bD
	}
	fp = fm
	ce = cd
bE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fq = 1
	fr = fp + fq
	jo = int32(*(*uint8)(unsafe.Add(a, uint32(ce))))
	if jo != 0 {
		fp = fr
		ce = ce + fq
		goto bE
	}
	K = fr
h:
	L = K - J
bF:
	cf = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if cf != 0 {
		goto bG
	}
	ch = L
bH:
	m.StepsLeft = b - 1
	Fn4634(m, c+56, ch)
	a = m.M
	b = m.StepsLeft
	jq = m.ExcPending
	if jq != 0 {
		goto a
	}
	ft = *(*int32)(unsafe.Add(a, uint32(c)+56))
	jr = *(*int32)(unsafe.Add(a, uint32(ft)+12))
	fu = ch
	fv = ft
	fw = jr
bI:
	if L != 0 {
		goto bJ
	}
bK:
	js = *(*int32)(unsafe.Add(a, uint32(c)+56))
	ci = js
	cj = fu
bL:
	*(*int32)(unsafe.Add(a, uint32(ci)+12)) = cj
	fx = ci
	fy = cj
	goto aA
bB:
	jd = *(*int32)(unsafe.Add(a, _consts[41]))
	je = *(*int32)(unsafe.Add(a, uint32(jd)+8))
	fd = 16
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = je + fd
	m.StepsLeft = b - 1
	Fn4545(m, 2, 8472389, c+fd)
	a = m.M
	b = m.StepsLeft
	jf = m.ExcPending
	if jf != 0 {
		goto a
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if b8 == 0 {
		goto bM
	}
	fe = *(*int32)(unsafe.Add(a, uint32(b8)+12))
	b9 = fe + 9
	jg = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if uint32(b9) < uint32(jg) {
		cb = b8
		fg = b9
		fh = fe
		goto bN
	}
	ca = b9
bO:
	m.StepsLeft = b - 1
	Fn4634(m, c+56, ca)
	a = m.M
	b = m.StepsLeft
	jh = m.ExcPending
	if jh != 0 {
		goto a
	}
	ff = *(*int32)(unsafe.Add(a, uint32(c)+56))
	ji = *(*int32)(unsafe.Add(a, uint32(ff)+12))
	cb = ff
	fg = ca
	fh = ji
bN:
	fi = cb + fh
	jj = int32(*(*uint8)(unsafe.Add(a, _consts[72])))
	*(*uint8)(unsafe.Add(a, uint32(fi)+24)) = uint8(jj)
	ln = *(*int64)(unsafe.Add(a, _consts[73]))
	*(*int64)(unsafe.Add(a, uint32(fi)+16)) = ln
	ci = cb
	cj = fg
	goto bL
bM:
	ca = 9
	goto bO
bC:
	L = 0
	goto bF
bG:
	fs = *(*int32)(unsafe.Add(a, uint32(cf)+12))
	cg = fs + L
	jp = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if uint32(cg) < uint32(jp) {
		fu = cg
		fv = cf
		fw = fs
		goto bI
	}
	ch = cg
	goto bH
bJ:
	base.MemoryCopy(m, fv+fw+16, J, L)
	goto bK
az:
	cm = 1
	goto aC
x:
	aH = 0
	goto aE
aF:
	jF = *(*int32)(unsafe.Add(a, uint32(c)+56))
	fG = *(*int32)(unsafe.Add(a, uint32(jF)+12))
	cs = *(*int32)(unsafe.Add(a, uint32(aH)))
	jG = *(*int32)(unsafe.Add(a, uint32(cs)+20))
	jH = *(*int32)(unsafe.Add(a, uint32(cs)+16))
	h = jH
	fH = 0
	ct = jG
bP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ct == 0 {
		goto bQ
	}
	jI = int32(*(*uint8)(unsafe.Add(a, uint32(cs)+8)))
	if jI&4 != 0 {
		goto bR
	}
	jJ = *(*int32)(unsafe.Add(a, uint32(h)+20))
	O = jJ
	fI = h + 24
bS:
	fJ = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if fJ == 0 {
		goto b
	}
	if O != 0 {
		goto bT
	}
	fT = fJ
bU:
	if fT&255 == 10 {
		goto bV
	}
	P = h
bW:
	jU = *(*int32)(unsafe.Add(a, _consts[74]))
	m.StepsLeft = b - 1
	jV = Fn4639(m, c+56, P, jU)
	a = m.M
	b = m.StepsLeft
	jW = m.ExcPending
	if jW != 0 {
		goto a
	}
	if jV == 0 {
		goto bX
	}
	j2 = int32(*(*uint8)(unsafe.Add(a, uint32(P)+8)))
	switch j2 - 7 {
	case 0:
		goto bY
	case 1:
		goto bZ
	case 2:
		goto b0
	default:
	}
b:
	h = fI
	fH = O
	ct = ct - 1
	goto bP
bQ:
	cV = *(*int32)(unsafe.Add(a, uint32(c)+56))
	gO = *(*int32)(unsafe.Add(a, uint32(cV)+12))
	if fG == gO {
		gP = cV
		cX = fG
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(cV)+12)) = gO - 2
	goto A
bR:
	O = fH
	fI = h + 16
	goto bS
bT:
	aI = *(*int32)(unsafe.Add(a, uint32(O)+12))
	cu = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if cu != 0 {
		goto b1
	}
	cw = aI
b2:
	m.StepsLeft = b - 1
	Fn4634(m, c+56, cw)
	a = m.M
	b = m.StepsLeft
	jL = m.ExcPending
	if jL != 0 {
		goto a
	}
	fL = *(*int32)(unsafe.Add(a, uint32(c)+56))
	jM = *(*int32)(unsafe.Add(a, uint32(fL)+12))
	aJ = cw
	fM = fL
	fN = jM
b3:
	if aI != 0 {
		goto b4
	}
b5:
	fP = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(fP)+12)) = aJ
	cx = aJ + 2
	jN = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if uint32(jN) <= uint32(cx) {
		goto b6
	}
	fR = fP
	fS = aJ
b7:
	jQ = 8250
	*(*uint16)(unsafe.Add(a, uint32(fS+fR)+16)) = uint16(jQ)
	jR = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(jR)+12)) = cx
	jS = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	fT = jS
	goto bU
b1:
	fK = *(*int32)(unsafe.Add(a, uint32(cu)+12))
	cv = fK + aI
	jK = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if uint32(cv) < uint32(jK) {
		aJ = cv
		fM = cu
		fN = fK
		goto b3
	}
	cw = cv
	goto b2
b4:
	fO = 16
	base.MemoryCopy(m, fM+fN+fO, O+fO, aI)
	goto b5
b6:
	m.StepsLeft = b - 1
	Fn4634(m, c+56, cx)
	a = m.M
	b = m.StepsLeft
	jO = m.ExcPending
	if jO != 0 {
		goto a
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(c)+56))
	jP = *(*int32)(unsafe.Add(a, uint32(fQ)+12))
	fR = fQ
	fS = jP
	goto b7
bV:
	jT = *(*int32)(unsafe.Add(a, uint32(h)))
	P = jT + 8
	goto bW
bX:
	cy = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if cy == 0 {
		goto b8
	}
	fU = *(*int32)(unsafe.Add(a, uint32(cy)+12))
	cz = fU + 2
	jX = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if uint32(cz) < uint32(jX) {
		fW = cy
		fX = cz
		fY = fU
		goto b9
	}
	cA = cz
ca:
	m.StepsLeft = b - 1
	Fn4634(m, c+56, cA)
	a = m.M
	b = m.StepsLeft
	jY = m.ExcPending
	if jY != 0 {
		goto a
	}
	fV = *(*int32)(unsafe.Add(a, uint32(c)+56))
	jZ = *(*int32)(unsafe.Add(a, uint32(fV)+12))
	fW = fV
	fX = cA
	fY = jZ
b9:
	j0 = 8236
	*(*uint16)(unsafe.Add(a, uint32(fW+fY)+16)) = uint16(j0)
	j1 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(j1)+12)) = fX
	goto b
b8:
	cA = 2
	goto ca
bZ:
	gp = *(*int32)(unsafe.Add(a, uint32(P)))
	kp = *(*int32)(unsafe.Add(a, uint32(gp)+20))
	kq = *(*int32)(unsafe.Add(a, uint32(kp)+68))
	m.StepsLeft = b - 1
	g = m.T0[kq].(func(*base.Module, int32) int32)(m, gp)
	a = m.M
	b = m.StepsLeft
	kr = m.ExcPending
	if kr != 0 {
		goto a
	}
	cO = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if cO == 0 {
		goto cb
	}
	gq = *(*int32)(unsafe.Add(a, uint32(cO)+12))
	cP = gq + 7
	ks = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if uint32(cP) < uint32(ks) {
		gs = cO
		aM = cP
		gt = gq
		goto cc
	}
	cQ = cP
cd:
	m.StepsLeft = b - 1
	Fn4634(m, c+56, cQ)
	a = m.M
	b = m.StepsLeft
	kt = m.ExcPending
	if kt != 0 {
		goto a
	}
	gr = *(*int32)(unsafe.Add(a, uint32(c)+56))
	ku = *(*int32)(unsafe.Add(a, uint32(gr)+12))
	gs = gr
	aM = cQ
	gt = ku
cc:
	gu = gs + gt
	kv = *(*int32)(unsafe.Add(a, _consts[75]))
	*(*int32)(unsafe.Add(a, uint32(gu)+19)) = kv
	kw = *(*int32)(unsafe.Add(a, _consts[76]))
	*(*int32)(unsafe.Add(a, uint32(gu)+16)) = kw
	gv = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(gv)+12)) = aM
	S = g + 16
	if S&3 == 0 {
		r = S
		goto i
	}
	kx = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if kx == 0 {
		goto ce
	}
	aN = g + 17
	if aN&3 == 0 {
		r = aN
		goto i
	}
	ky = int32(*(*uint8)(unsafe.Add(a, uint32(aN))))
	if ky == 0 {
		T = aN
		goto j
	}
	aO = g + 18
	if aO&3 == 0 {
		r = aO
		goto i
	}
	kz = int32(*(*uint8)(unsafe.Add(a, uint32(aO))))
	if kz == 0 {
		T = aO
		goto j
	}
	aP = g + 19
	if aP&3 == 0 {
		r = aP
		goto i
	}
	kA = int32(*(*uint8)(unsafe.Add(a, uint32(aP))))
	if kA == 0 {
		T = aP
		goto j
	}
	cR = g + 20
	if cR&3 != 0 {
		T = cR
		goto j
	}
	r = cR
i:
	gw = r - 5
	gx = r - 4
cf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gy = 4
	gz = gw + gy
	cS = gx + gy
	gA = *(*int32)(unsafe.Add(a, uint32(cS)))
	gB = -2139062144
	if (16843008-gA|gA)&gB == gB {
		gw = gz
		gx = cS
		goto cf
	}
	gC = gz
	cT = cS
cg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gD = 1
	gE = gC + gD
	kB = int32(*(*uint8)(unsafe.Add(a, uint32(cT))))
	if kB != 0 {
		gC = gE
		cT = cT + gD
		goto cg
	}
	T = gE
j:
	aQ = T - S
ch:
	U = aQ + aM
	kC = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if uint32(kC) <= uint32(U) {
		goto ci
	}
	gG = aM
	gH = gv
cj:
	if aQ != 0 {
		goto ck
	}
cl:
	gI = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(gI)+12)) = U
	cU = U + 3
	kF = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if uint32(kF) <= uint32(cU) {
		goto cm
	}
	gK = gI
	gL = U
cn:
	gM = gL + gK
	kI = int32(*(*uint8)(unsafe.Add(a, _consts[77])))
	*(*uint8)(unsafe.Add(a, uint32(gM)+18)) = uint8(kI)
	kJ = int32(*(*uint16)(unsafe.Add(a, _consts[78])))
	*(*uint16)(unsafe.Add(a, uint32(gM)+16)) = uint16(kJ)
	kK = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(kK)+12)) = cU
	kL = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if kL&64 != 0 {
		goto b
	}
	kM = *(*int32)(unsafe.Add(a, uint32(g)))
	gN = kM - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = gN
	if gN != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4610(m, g)
	a = m.M
	b = m.StepsLeft
	kN = m.ExcPending
	if kN != 0 {
		goto a
	}
	goto b
bY:
	cL = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if cL == 0 {
		goto co
	}
	gi = *(*int32)(unsafe.Add(a, uint32(cL)+12))
	cM = gi + 7
	kj = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if uint32(cM) < uint32(kj) {
		gk = cL
		gl = cM
		gm = gi
		goto cp
	}
	cN = cM
cq:
	m.StepsLeft = b - 1
	Fn4634(m, c+56, cN)
	a = m.M
	b = m.StepsLeft
	kk = m.ExcPending
	if kk != 0 {
		goto a
	}
	gj = *(*int32)(unsafe.Add(a, uint32(c)+56))
	kl = *(*int32)(unsafe.Add(a, uint32(gj)+12))
	gk = gj
	gl = cN
	gm = kl
cp:
	gn = gk + gm
	km = *(*int32)(unsafe.Add(a, _consts[79]))
	*(*int32)(unsafe.Add(a, uint32(gn)+19)) = km
	kn = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*int32)(unsafe.Add(a, uint32(gn)+16)) = kn
	ko = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(ko)+12)) = gl
	goto b
b0:
	cB = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if cB == 0 {
		goto cr
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(cB)+12))
	cC = fZ + 13
	j3 = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if uint32(cC) < uint32(j3) {
		f1 = cC
		f2 = fZ
		Q = cB
		goto cs
	}
	cD = cC
ct:
	m.StepsLeft = b - 1
	Fn4634(m, c+56, cD)
	a = m.M
	b = m.StepsLeft
	j4 = m.ExcPending
	if j4 != 0 {
		goto a
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	j5 = *(*int32)(unsafe.Add(a, uint32(f0)+12))
	f1 = cD
	f2 = j5
	Q = f0
cs:
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = f1
	f3 = f2 + Q
	lo = *(*int64)(unsafe.Add(a, _consts[81]))
	*(*int64)(unsafe.Add(a, uint32(f3)+21)) = lo
	lp = *(*int64)(unsafe.Add(a, _consts[82]))
	*(*int64)(unsafe.Add(a, uint32(f3)+16)) = lp
	j6 = *(*int32)(unsafe.Add(a, uint32(P)))
	cE = *(*int32)(unsafe.Add(a, uint32(j6)+8))
	if cE < 0 {
		goto cu
	}
	j9 = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+95)) = uint8(j9)
	aL = cE
	f7 = f
cv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cH = f7 - 1
	f8 = 10
	f9 = base.I32_div_u_s(aL, f8)
	ka = aL - f9*f8 | 48
	*(*uint8)(unsafe.Add(a, uint32(cH))) = uint8(ka)
	if 9 < uint32(aL) {
		aL = f9
		f7 = cH
		goto cv
	}
	cI = cH
cw:
	cJ = f - cI
	ga = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	R = cJ + ga
	kb = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if uint32(kb) <= uint32(R) {
		goto cx
	}
	gc = ga
	gd = Q
cy:
	if cJ != 0 {
		goto cz
	}
cA:
	ge = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(ge)+12)) = R
	cK = R + 2
	ke = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if uint32(ke) <= uint32(cK) {
		goto cB
	}
	gg = ge
	gh = R
cC:
	kh = 8236
	*(*uint16)(unsafe.Add(a, uint32(gg+gh)+16)) = uint16(kh)
	ki = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(ki)+12)) = cK
	goto b
cr:
	cD = 13
	goto ct
cu:
	f4 = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+95)) = uint8(f4)
	aK = f4 - cE
	cF = i
cD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f5 = 10
	f6 = base.I32_div_u_s(aK, f5)
	j7 = aK - f6*f5 | 48
	*(*uint8)(unsafe.Add(a, uint32(cF))) = uint8(j7)
	cG = cF - 1
	if 9 < uint32(aK) {
		aK = f6
		cF = cG
		goto cD
	}
	j8 = 45
	*(*uint8)(unsafe.Add(a, uint32(cG))) = uint8(j8)
	cI = cG
	goto cw
cx:
	m.StepsLeft = b - 1
	Fn4634(m, c+56, R)
	a = m.M
	b = m.StepsLeft
	kc = m.ExcPending
	if kc != 0 {
		goto a
	}
	gb = *(*int32)(unsafe.Add(a, uint32(c)+56))
	kd = *(*int32)(unsafe.Add(a, uint32(gb)+12))
	gc = kd
	gd = gb
	goto cy
cz:
	base.MemoryCopy(m, gc+gd+16, cI, cJ)
	goto cA
cB:
	m.StepsLeft = b - 1
	Fn4634(m, c+56, cK)
	a = m.M
	b = m.StepsLeft
	kf = m.ExcPending
	if kf != 0 {
		goto a
	}
	gf = *(*int32)(unsafe.Add(a, uint32(c)+56))
	kg = *(*int32)(unsafe.Add(a, uint32(gf)+12))
	gg = gf
	gh = kg
	goto cC
co:
	cN = 7
	goto cq
cb:
	cQ = 7
	goto cd
ce:
	aQ = 0
	goto ch
ci:
	m.StepsLeft = b - 1
	Fn4634(m, c+56, U)
	a = m.M
	b = m.StepsLeft
	kD = m.ExcPending
	if kD != 0 {
		goto a
	}
	gF = *(*int32)(unsafe.Add(a, uint32(c)+56))
	kE = *(*int32)(unsafe.Add(a, uint32(gF)+12))
	gG = kE
	gH = gF
	goto cj
ck:
	base.MemoryCopy(m, gG+gH+16, S, aQ)
	goto cl
cm:
	m.StepsLeft = b - 1
	Fn4634(m, c+56, cU)
	a = m.M
	b = m.StepsLeft
	kG = m.ExcPending
	if kG != 0 {
		goto a
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(c)+56))
	kH = *(*int32)(unsafe.Add(a, uint32(gJ)+12))
	gK = gJ
	gL = kH
	goto cn
aG:
	cZ = 2
	goto aJ
I:
	if s == 0 {
		goto cE
	}
	kV = *(*int32)(unsafe.Add(a, uint32(s)+12))
	c7 = kV + 1
	kW = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if uint32(c7) < uint32(kW) {
		gU = s
		V = c7
		goto cF
	}
	c8 = c7
cG:
	m.StepsLeft = b - 1
	Fn4634(m, c+56, c8)
	a = m.M
	b = m.StepsLeft
	kX = m.ExcPending
	if kX != 0 {
		goto a
	}
	kY = *(*int32)(unsafe.Add(a, uint32(c)+56))
	gU = kY
	V = c8
cF:
	kZ = 35
	*(*uint8)(unsafe.Add(a, uint32(gU+V+15))) = uint8(kZ)
	gV = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(gV)+12)) = V
	gW = c + 95
	if e < 0 {
		goto cH
	}
	k2 = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+95)) = uint8(k2)
	g0 = gW
	aS = e
cI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	db = g0 - 1
	g1 = 10
	g2 = base.I32_div_u_s(aS, g1)
	k3 = aS - g2*g1 | 48
	*(*uint8)(unsafe.Add(a, uint32(db))) = uint8(k3)
	if 9 < uint32(aS) {
		g0 = db
		aS = g2
		goto cI
	}
	dc = db
cJ:
	dd = gW - dc
	W = dd + V
	k4 = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if uint32(k4) <= uint32(W) {
		goto cK
	}
	g4 = gV
	g5 = V
cL:
	if dd != 0 {
		goto cM
	}
cN:
	g6 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(g6)+12)) = W
	aT = W + 7
	k7 = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if uint32(k7) <= uint32(aT) {
		goto cO
	}
	g8 = g6
	g9 = W
cP:
	ha = g8 + g9
	la = *(*int32)(unsafe.Add(a, _consts[83]))
	*(*int32)(unsafe.Add(a, uint32(ha)+19)) = la
	lb = *(*int32)(unsafe.Add(a, _consts[84]))
	*(*int32)(unsafe.Add(a, uint32(ha)+16)) = lb
	hb = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(hb)+12)) = aT
	hd = hb
	he = aT
	goto K
cE:
	c8 = 1
	goto cG
cH:
	gX = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+95)) = uint8(gX)
	c9 = c + 94
	aR = gX - e
cQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gY = 10
	gZ = base.I32_div_u_s(aR, gY)
	k0 = aR - gZ*gY | 48
	*(*uint8)(unsafe.Add(a, uint32(c9))) = uint8(k0)
	da = c9 - 1
	if 9 < uint32(aR) {
		c9 = da
		aR = gZ
		goto cQ
	}
	k1 = 45
	*(*uint8)(unsafe.Add(a, uint32(da))) = uint8(k1)
	dc = da
	goto cJ
cK:
	m.StepsLeft = b - 1
	Fn4634(m, c+56, W)
	a = m.M
	b = m.StepsLeft
	k5 = m.ExcPending
	if k5 != 0 {
		goto a
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	k6 = *(*int32)(unsafe.Add(a, uint32(g3)+12))
	g4 = g3
	g5 = k6
	goto cL
cM:
	base.MemoryCopy(m, g4+g5+16, dc, dd)
	goto cN
cO:
	m.StepsLeft = b - 1
	Fn4634(m, c+56, aT)
	a = m.M
	b = m.StepsLeft
	k8 = m.ExcPending
	if k8 != 0 {
		goto a
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	k9 = *(*int32)(unsafe.Add(a, uint32(g7)+12))
	g8 = g7
	g9 = k9
	goto cP
L:
	hf = de
	goto M
}
func Fn2835(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var K, dw, g, ba, aE, w, i, o, x, p, y, bb, dx, dy, bc, dz int32
	var L, N, O, P, Q, R, z, dA, bd, ab, A, dB, be, bf, bg, aF int32
	var bh, dC, bi, dD, bj, dE, dF, ac, aG, B, C, aH, ad, bk, bl, dG int32
	var bm, bn, ae, af, bo, bp, S, bq, h, dH, q, aI, dI, d, br, bs int32
	var dJ, dK, c, D, e, r, E, T, bt, s, bu, ag, dL, U, dM, dN int32
	var dO, dP, dQ, aJ, ah, bv, bw, bx, dR, dS, by, dT, dU, dV, dW, bz int32
	var ai, bA, bB, dX, dY, dZ, bC, d0, d1, d2, bD, bE, bF, bG, bH, bI int32
	var d3, d4, bJ, aj, bK, d5, bL, d6, d7, d8, d9, V, bM, ea, bN, ak int32
	var bO, eb, bP, bQ, ec, ed, bR, l, ee, W, ef, al, eg, am, eh, an int32
	var ei, aK, F, bS, bT, bU, bV, aL, bW, bX, bY, aM, bZ, b0, ej, X int32
	var b1, ek, el, em, en, b2, b3, b4, b5, aN, b6, eo, b7, aO, ep, eq int32
	var er, n, es, ao, et, ap, eu, aq, ev, ar, ew, aP, G, b8, b9, ca int32
	var cb, aQ, cc, cd, ce, aR, cf, cg, ex, Y, ch, ey, ez, eA, ci, cj int32
	var ck, cl, eB, cm, cn, eC, eD, co, as, at, cp, eE, cq, cr, eF, eG int32
	var cs, eH, eI, eJ, eK, ct, cu, eL, cv, cw, cx, cy, cz, eM, aS, cA int32
	var cB, cC, cD, aT, aU, eN, Z, aa, cE, eO, eP, cF, eQ, eR, eS, eT int32
	var eU, eV, cG, cH, cI, eW, cJ, cK, cL, cM, au, eX, cN, j, eY, eZ int32
	var av, e0, cO, cP, aV, aW, cQ, cR, e1, e2, cS, aw, cT, ax, cU, e3 int32
	var e4, cV, cW, e5, cX, aX, e6, e7, e8, e9, cY, ay, fa, fb, fc, cZ int32
	var H, c0, t, fd, fe, ff, u, fg, fh, c1, c2, aY, aZ, c3, c4, fi int32
	var fj, c5, az, c6, aA, c7, fk, c8, fl, c9, da, fm, fn, aB, db, a0 int32
	var dc, fo, dd, fp, fq, fr, de, df, dg, fs, ft, fu, fv, dh, di, fw int32
	var fx, a1, dj, fy, fz, dk, dl, fA, fB, f, I, fC, J, fD, a2, dm int32
	var a3, a4, a5, aC, dn, a6, a7, fE, fF, fG, fH, do, dp, fI, dq, a8 int32
	var fJ, fK, fL, fM, dr, aD, fN, ds, fO, dt, v, a9, fP, du, fQ, fR int32
	var fS, k int32
	var fT, dv float64
	_, _, _, _, _, _ = em, ez, fa, fm, fs, fA
	K = 0
	dw = m.G0
	g = dw - 32
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = l1
	ba = *(*int32)(unsafe.Add(a, _consts[19]))
	aE = l1
	w = K
	i = K
	o = K
	x = K
	p = K
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(aE))))
	switch y - 90 {
	case 0, 7, 8, 10, 12, 14, 18, 20, 21, 22, 24, 25, 32:
		goto M
	case 1, 2, 3, 4, 5, 6, 9, 11, 13, 15, 16, 17, 19, 23, 26, 27, 28, 29, 30, 31, 33:
		goto l
	case 34:
		goto N
	default:
	}
	bb = y - 65
	if base.B2i32(18 < uint32(bb))|base.B2i32(int32(1)<<(uint(bb)%32)&313509 == 0) != 0 {
		goto O
	}
M:
	L = w
	N = i + 1
	O = o
	P = x
	Q = p
g:
	aE = aE + 1
	w = L
	i = N
	o = O
	x = P
	p = Q
	goto L
d:
	m.G0 = g + 32
	m.StepsLeft = b
	return k
P:
	m.StepsLeft = b - 1
	Fn2836(m, 8500849)
	a = m.M
	b = m.StepsLeft
	fS = m.ExcPending
	if fS != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	R = -1
	if x != 0 {
		goto R
	}
	z = i
S:
	dA = base.B2i32(uint32(l0) < uint32(z))
	bd = p & 1
	if bd != 0 {
		goto T
	}
	ab = i
U:
	if base.B2i32(dA == 0)&base.B2i32(uint32(l0) <= uint32(ab)) == 0 {
		goto V
	}
	dF = *(*int32)(unsafe.Add(a, uint32(ba)+28))
	if uint32(l0) <= uint32(dF) {
		goto W
	}
	m.StepsLeft = b - 1
	Fn2836(m, 8471304)
	a = m.M
	b = m.StepsLeft
	fR = m.ExcPending
	if fR != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
X:
	goto Q
Y:
	if p&1 != 0 {
		goto P
	}
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(ba)+27)))
	if dy&8 == 0 {
		goto Z
	}
	m.StepsLeft = b - 1
	Fn6207(m, 8416842)
	a = m.M
	b = m.StepsLeft
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	k = -1
	goto d
l:
	m.StepsLeft = b - 1
	Fn2836(m, 8416735)
	a = m.M
	b = m.StepsLeft
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
O:
	switch y - 42 {
	case 0, 1:
		goto Y
	case 2, 3, 4:
		goto l
	case 5:
		L = w
		N = i
		O = o
		P = x
		Q = p
		goto g
	default:
	}
	if y == 33 {
		L = w
		N = i
		O = o
		P = x
		Q = p
		goto g
	}
	if y == 0 {
		goto X
	}
	goto l
N:
	L = i
	N = i
	O = o
	P = 1
	Q = p
	goto g
a:
	m.StepsLeft = b
	return 0
Z:
	bc = i + base.B2i32(y == 43)
	L = w
	N = bc
	O = bc
	P = x
	Q = 1
	goto g
R:
	z = w
	goto S
T:
	ab = -1
	goto U
V:
	if l3&2 != 0 {
		k = R
		goto d
	}
	m.StepsLeft = b - 1
	A = Fn4098(m)
	a = m.M
	b = m.StepsLeft
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	be = 16
	*(*int32)(unsafe.Add(a, uint32(g+be))) = l0
	*(*int32)(unsafe.Add(a, uint32(g))) = A + be
	if uint32(l0) < uint32(z) {
		goto aa
	}
	bf = 8398604
ab:
	if z == ab {
		goto ac
	}
	bg = bf
ad:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = bg
	if uint32(l0) < uint32(z) {
		goto ae
	}
	aF = ab
af:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = aF
	if aF == 1 {
		goto ag
	}
	bh = 8435482
ah:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = bh
	m.StepsLeft = b - 1
	Fn4554(m, 8459350, g)
	a = m.M
	b = m.StepsLeft
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	bi = *(*int32)(unsafe.Add(a, uint32(A)+4))
	if bi&64 != 0 {
		k = R
		goto d
	}
	dD = *(*int32)(unsafe.Add(a, uint32(A)))
	bj = dD - 1
	*(*int32)(unsafe.Add(a, uint32(A))) = bj
	if bj != 0 {
		k = R
		goto d
	}
	if bi&128 != 0 {
		goto ai
	}
	m.StepsLeft = b - 1
	Fn4610(m, A)
	a = m.M
	b = m.StepsLeft
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	k = R
	goto d
aa:
	bf = 8400869
	goto ab
ac:
	bg = 8391458
	goto ad
ae:
	aF = z
	goto af
ag:
	bh = 8581403
	goto ah
ai:
	m.StepsLeft = b - 1
	Fn6156(m, A)
	a = m.M
	b = m.StepsLeft
	k = R
	goto d
W:
	if bd != 0 {
		goto aj
	}
	ac = o
ak:
	aG = 0
	B = l0
	C = aG
	aH = aG
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if B == 0 {
		k = aG
		goto d
	}
	ad = *(*int32)(unsafe.Add(a, uint32(g)+28))
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	if bk != 124 {
		goto al
	}
	bl = ad + 1
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = bl
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+1)))
	bm = bl
	bn = dG
am:
	if bn&254 == 42 {
		goto an
	}
	S = aH
ao:
	bq = 1
	h = C + bq
	dH = *(*int32)(unsafe.Add(a, _consts[19]))
	q = C<<4 + dH + 48
	aI = 0
	dI = m.G0
	d = dI - 112
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+104)) = aI
	br = g + 28
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(q)+8)))
	if dJ == 10 {
		goto ap
	}
	c = q
aq:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(bs))))
	e = aI
	r = q
	E = bs
	T = aI
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bt = 1
	s = E + bt
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if bu == 33 {
		e = bt
		E = s
		goto f
	}
	if bu == 47 {
		goto ar
	}
	aJ = 8449676
	switch D - 97 {
	case 0:
		goto t
	case 1:
		goto as
	case 2, 4, 6, 8, 9, 10, 12, 16, 19, 20, 21, 22, 23, 24:
		f = aJ
		goto c
	case 3:
		goto at
	case 5:
		goto u
	case 7:
		goto v
	case 11:
		goto au
	case 13:
		goto av
	case 14:
		goto aw
	case 15:
		goto ax
	case 17:
		goto ay
	case 18:
		goto az
	case 25:
		goto aA
	default:
	}
	switch D - 65 {
	case 0:
		goto t
	case 1, 3, 4, 6:
		f = aJ
		goto c
	case 2:
		goto aB
	case 5:
		goto u
	case 7:
		goto v
	default:
	}
	switch D - 79 {
	case 0:
		goto aC
	case 1:
		goto aD
	default:
		f = aJ
	case 4:
		goto aE
	}
c:
	I = -1
	fC = *(*int32)(unsafe.Add(a, _consts[85]))
	if fC != 0 {
		v = I
		goto e
	}
	if l3&2 == 0 {
		goto aF
	}
	ds = *(*int32)(unsafe.Add(a, uint32(d)+104))
	if ds == 0 {
		v = I
		goto e
	}
	m.StepsLeft = b - 1
	Fn4610(m, ds)
	a = m.M
	b = m.StepsLeft
	fO = m.ExcPending
	if fO != 0 {
		goto a
	}
	v = I
e:
	m.G0 = d + 112
	if v != -1 {
		B = B - bq
		C = h
		aH = S
		goto s
	}
	a9 = -1
	if S == 0 {
		k = a9
		goto d
	}
	fP = *(*int32)(unsafe.Add(a, uint32(S)))
	if fP == 0 {
		k = a9
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = 0
	k = a9
	goto d
aj:
	ac = i - o
	goto ak
al:
	bm = ad
	bn = bk
	goto am
aG:
	du = B - ac
	*(*int32)(unsafe.Add(a, uint32(bo))) = du
	fQ = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*int32)(unsafe.Add(a, uint32(af))) = fQ + C<<4 + 48
	B = ac
	C = du + C
	aH = af
	goto s
an:
	ae = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = ae + 4
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = ae + 8
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = bm + 1
	bo = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	if B != ac {
		goto aG
	}
	bp = 0
	*(*int32)(unsafe.Add(a, uint32(af))) = bp
	*(*int32)(unsafe.Add(a, uint32(bo))) = bp
	S = af
	goto ao
ap:
	dK = *(*int32)(unsafe.Add(a, uint32(q)))
	c = dK + 8
	goto aq
ar:
	ag = 1
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if dL != 7 {
		r = c
		E = s
		T = ag
		goto f
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	dM = *(*int32)(unsafe.Add(a, uint32(U)))
	if uint32(dM) < 2 {
		r = c
		E = s
		T = ag
		goto f
	}
	m.StepsLeft = b - 1
	dN = Fn4449(m, U)
	a = m.M
	b = m.StepsLeft
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(c))) = dN
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(U)+4)))
	if dP&64 != 0 {
		r = c
		E = s
		T = ag
		goto f
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(U))) = dQ - 1
	r = c
	E = s
	T = ag
	goto f
b:
	*(*int32)(unsafe.Add(a, uint32(br))) = s
	v = 0
	goto e
w:
	*(*int32)(unsafe.Add(a, uint32(eX))) = dt
	goto b
m:
	dt = c
	goto w
x:
	fy = *(*int32)(unsafe.Add(a, uint32(t)+4))
	fz = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = fz + 16
	dk = 8581403
	if e&1 != 0 {
		goto aH
	}
	dl = dk
aI:
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = dl
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = fy + 16
	m.StepsLeft = b - 1
	fA = Fn4526(m, d+104, 8457958, d+80)
	a = m.M
	b = m.StepsLeft
	fB = m.ExcPending
	if fB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = 0
	f = dk
	goto c
aJ:
	if e&1 != 0 {
		goto aK
	}
	dj = 8472906
aL:
	f = dj
	goto c
aA:
	di = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = di + 4
	fw = *(*int32)(unsafe.Add(a, uint32(di)))
	if e&1 == 0 {
		a1 = r
		goto y
	}
	fx = int32(*(*uint8)(unsafe.Add(a, uint32(r)+8)))
	if fx != 1 {
		a1 = r
		goto y
	}
	a1 = 0
y:
	*(*int32)(unsafe.Add(a, uint32(fw))) = a1
	goto b
u:
	aB = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = aB + 4
	db = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = aB + 8
	a0 = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	dc = 0
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = dc
	if e&1 == dc {
		goto z
	}
	fo = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if fo != 1 {
		goto z
	}
	dd = 0
	*(*int32)(unsafe.Add(a, uint32(db))) = dd
	*(*int32)(unsafe.Add(a, uint32(a0))) = dd
	goto b
aB:
	cZ = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = cZ + 4
	H = *(*int32)(unsafe.Add(a, uint32(cZ)))
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if base.B2i32(c0 == 1)&e != 0 {
		goto aM
	}
	t = *(*int32)(unsafe.Add(a, uint32(H)))
	if c0 == 6 {
		goto A
	}
	m.StepsLeft = b - 1
	fd = Fn4357(m, c)
	a = m.M
	b = m.StepsLeft
	fe = m.ExcPending
	if fe != 0 {
		goto a
	}
	if fd != 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = 0
	f = 8581403
	goto c
aC:
	au = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = au + 4
	eX = *(*int32)(unsafe.Add(a, uint32(au)))
	cN = 8
	*(*int32)(unsafe.Add(a, uint32(l2))) = au + cN
	j = *(*int32)(unsafe.Add(a, uint32(au)+4))
	eY = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if eY == cN {
		goto aN
	}
aO:
	if e&1 != 0 {
		goto aP
	}
	if j != 0 {
		goto aQ
	}
	f = 8409709
	goto c
aw:
	cI = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = cI + 4
	eW = *(*int32)(unsafe.Add(a, uint32(cI)))
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if cJ != 8 {
		goto aR
	}
	cL = c
aS:
	*(*int32)(unsafe.Add(a, uint32(eW))) = cL
	goto b
v:
	cD = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = cD + 4
	aT = *(*int32)(unsafe.Add(a, uint32(cD)))
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if aU == 7 {
		goto aT
	}
	if base.B2i32(D != 72)|base.B2i32(aU != 8) == 0 {
		goto aU
	}
	cG = 1
	if (e^-1|base.B2i32(aU != cG))&cG == 0 {
		goto aV
	}
	if e&1 != 0 {
		goto aW
	}
	cH = 8394175
aX:
	f = cH
	goto c
t:
	cz = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = cz + 4
	eM = *(*int32)(unsafe.Add(a, uint32(cz)))
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if base.B2i32(aS == 7)|base.B2i32(D == 65)&base.B2i32(aS == 8) == 0 {
		goto aY
	}
	cB = c
aZ:
	*(*int32)(unsafe.Add(a, uint32(eM))) = cB
	goto b
ay:
	cu = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = cu + 4
	eL = *(*int32)(unsafe.Add(a, uint32(cu)))
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if cv != 9 {
		goto a0
	}
	cx = c
a1:
	*(*int32)(unsafe.Add(a, uint32(eL))) = cx
	goto b
as:
	as = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = as + 4
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	if e&1 != 0 {
		goto a2
	}
	cq = 0
a3:
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch cr - 2 {
	case 0:
		goto a4
	case 1:
		goto a5
	default:
	}
	cs = 1
	if (e^-1|base.B2i32(cr != cs))&cs == 0 {
		goto a6
	}
	m.StepsLeft = b - 1
	eJ = Fn2819(m, c, at, h)
	a = m.M
	b = m.StepsLeft
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
	if eJ != 0 {
		goto b
	}
	if e&1 != 0 {
		goto a7
	}
	ct = 8463449
a8:
	f = ct
	goto c
aE:
	cj = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = cj + 4
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if cl == 6 {
		goto a9
	}
	cm = 1
	if (e^-1|base.B2i32(cl != cm))&cm != 0 {
		goto ba
	}
	cn = 0
bb:
	*(*int32)(unsafe.Add(a, uint32(ck))) = cn
	goto b
aD:
	b5 = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = b5 + 4
	aN = *(*int32)(unsafe.Add(a, uint32(b5)))
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if b6 == 6 {
		goto bc
	}
	b7 = 1
	if (e^-1|base.B2i32(b6 != b7))&b7 != 0 {
		goto bd
	}
	aO = 0
be:
	*(*int32)(unsafe.Add(a, uint32(aN))) = aO
	n = aO
bf:
	if n == 0 {
		goto b
	}
	es = *(*int32)(unsafe.Add(a, uint32(n)+12))
	ao = n + 16
	if ao&3 == 0 {
		G = ao
		goto h
	}
	et = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	if et == 0 {
		goto bg
	}
	ap = n + 17
	if ap&3 == 0 {
		G = ap
		goto h
	}
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	if eu == 0 {
		Y = ap
		goto i
	}
	aq = n + 18
	if aq&3 == 0 {
		G = aq
		goto h
	}
	ev = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	if ev == 0 {
		Y = aq
		goto i
	}
	ar = n + 19
	if ar&3 == 0 {
		G = ar
		goto h
	}
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	if ew == 0 {
		Y = ar
		goto i
	}
	aP = n + 20
	if aP&3 != 0 {
		Y = aP
		goto i
	}
	G = aP
h:
	b8 = G - 5
	b9 = G - 4
bh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ca = 4
	cb = b8 + ca
	aQ = b9 + ca
	cc = *(*int32)(unsafe.Add(a, uint32(aQ)))
	cd = -2139062144
	if (16843008-cc|cc)&cd == cd {
		b8 = cb
		b9 = aQ
		goto bh
	}
	ce = cb
	aR = aQ
bi:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cf = 1
	cg = ce + cf
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(aR))))
	if ex != 0 {
		ce = cg
		aR = aR + cf
		goto bi
	}
	Y = cg
i:
	ch = Y - ao
bj:
	if es == ch {
		goto b
	}
bk:
	ey = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if ey == 6 {
		goto bl
	}
	if e&1 != 0 {
		goto bm
	}
	ci = 8472906
bn:
	f = ci
	goto c
ax:
	ak = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = ak + 4
	bO = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = ak + 8
	eb = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if bP != 6 {
		goto bo
	}
	bR = c
bp:
	l = *(*int32)(unsafe.Add(a, uint32(bR)))
	if l == 0 {
		goto B
	}
	ee = *(*int32)(unsafe.Add(a, uint32(l)+12))
	W = l + 16
	if W&3 == 0 {
		F = W
		goto j
	}
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	if ef == 0 {
		goto bq
	}
	al = l + 17
	if al&3 == 0 {
		F = al
		goto j
	}
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	if eg == 0 {
		X = al
		goto k
	}
	am = l + 18
	if am&3 == 0 {
		F = am
		goto j
	}
	eh = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	if eh == 0 {
		X = am
		goto k
	}
	an = l + 19
	if an&3 == 0 {
		F = an
		goto j
	}
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	if ei == 0 {
		X = an
		goto k
	}
	aK = l + 20
	if aK&3 != 0 {
		X = aK
		goto k
	}
	F = aK
j:
	bS = F - 5
	bT = F - 4
br:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bU = 4
	bV = bS + bU
	aL = bT + bU
	bW = *(*int32)(unsafe.Add(a, uint32(aL)))
	bX = -2139062144
	if (16843008-bW|bW)&bX == bX {
		bS = bV
		bT = aL
		goto br
	}
	bY = bV
	aM = aL
bs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bZ = 1
	b0 = bY + bZ
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(aM))))
	if ej != 0 {
		bY = b0
		aM = aM + bZ
		goto bs
	}
	X = b0
k:
	b1 = X - W
bt:
	if ee != b1 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(bO))) = W
	ek = *(*int32)(unsafe.Add(a, uint32(l)+12))
	b4 = ek
bu:
	*(*int32)(unsafe.Add(a, uint32(eb))) = b4
	goto b
az:
	aj = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = aj + 4
	bK = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = aj + 8
	d5 = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if bL == 6 {
		goto bv
	}
	if e&base.B2i32(bL == 1) != 0 {
		V = 0
		goto D
	}
	m.StepsLeft = b - 1
	d7 = Fn2829(m, c, d+108, h)
	a = m.M
	b = m.StepsLeft
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	if d7 == 0 {
		goto aJ
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(d)+108))
	V = d9
D:
	if base.B2i32(V == 0)&e != 0 {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = V + 16
	ea = *(*int32)(unsafe.Add(a, uint32(V)+12))
	bN = ea
bx:
	*(*int32)(unsafe.Add(a, uint32(d5))) = bN
	goto b
av:
	bD = *(*int32)(unsafe.Add(a, uint32(l2)))
	bE = 4
	*(*int32)(unsafe.Add(a, uint32(l2))) = bD + bE
	bF = *(*int32)(unsafe.Add(a, uint32(bD)))
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if bG&254 == bE {
		goto by
	}
	bH = 1
	if (e^-1|base.B2i32(bG != bH))&bH != 0 {
		goto bz
	}
	bI = 0
bA:
	*(*int32)(unsafe.Add(a, uint32(bF))) = bI
	goto b
at:
	ai = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = ai + 4
	bA = *(*int32)(unsafe.Add(a, uint32(ai)))
	if e&1 != 0 {
		goto bB
	}
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if dZ == 5 {
		goto E
	}
	bC = 8410742
bC:
	m.StepsLeft = b - 1
	d0 = Fn2825(m, c, bA, h)
	a = m.M
	b = m.StepsLeft
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	if d0 != 0 {
		goto b
	}
	f = bC
	goto c
au:
	ah = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = ah + 4
	bv = *(*int32)(unsafe.Add(a, uint32(ah)))
	if e&1 != 0 {
		goto bD
	}
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if dS == 4 {
		goto F
	}
	by = 8403215
bE:
	m.StepsLeft = b - 1
	dT = Fn2822(m, c, bv, h)
	a = m.M
	b = m.StepsLeft
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	if dT != 0 {
		goto b
	}
	f = by
	goto c
G:
	*(*int32)(unsafe.Add(a, uint32(bv))) = bz
	goto b
bF:
	dW = 1
	*(*uint8)(unsafe.Add(a, uint32(bx))) = uint8(dW)
	bz = bw
	goto G
F:
	dV = *(*int32)(unsafe.Add(a, uint32(c)))
	bz = dV
	goto G
bD:
	*(*int32)(unsafe.Add(a, uint32(l2))) = ah + 8
	bw = 0
	bx = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	*(*uint8)(unsafe.Add(a, uint32(bx))) = uint8(bw)
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch dR - 1 {
	case 0:
		goto bF
	default:
		by = 8403141
		goto bE
	case 3:
		goto F
	}
H:
	*(*float64)(unsafe.Add(a, uint32(bA))) = dv
	goto b
bG:
	d2 = 1
	*(*uint8)(unsafe.Add(a, uint32(bB))) = uint8(d2)
	dv = float64(0)
	goto H
E:
	fT = *(*float64)(unsafe.Add(a, uint32(c)))
	dv = fT
	goto H
bB:
	*(*int32)(unsafe.Add(a, uint32(l2))) = ai + 8
	bB = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	dX = 0
	*(*uint8)(unsafe.Add(a, uint32(bB))) = uint8(dX)
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch dY - 1 {
	case 0:
		goto bG
	default:
		bC = 8410727
		goto bC
	case 4:
		goto E
	}
bz:
	m.StepsLeft = b - 1
	d3 = Fn2826(m, c, bF, h)
	a = m.M
	b = m.StepsLeft
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	if d3 != 0 {
		goto b
	}
	if e&1 != 0 {
		goto bH
	}
	bJ = 8410691
bI:
	f = bJ
	goto c
by:
	bI = c
	goto bA
bH:
	bJ = 8463738
	goto bI
bv:
	d6 = *(*int32)(unsafe.Add(a, uint32(c)))
	V = d6
	goto D
bw:
	bM = 0
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM
	bN = bM
	goto bx
B:
	b3 = 0
	*(*int32)(unsafe.Add(a, uint32(bO))) = b3
	b4 = b3
	goto bu
C:
	el = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if el == 6 {
		goto bJ
	}
	if e&1 != 0 {
		goto bK
	}
	b2 = 8472906
bL:
	f = b2
	goto c
bo:
	if e&base.B2i32(bP == 1) != 0 {
		goto B
	}
	bQ = d + 108
	m.StepsLeft = b - 1
	ec = Fn2829(m, c, bQ, h)
	a = m.M
	b = m.StepsLeft
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	if ec == 0 {
		goto C
	}
	bR = bQ
	goto bp
bq:
	b1 = 0
	goto bt
bJ:
	m.StepsLeft = b - 1
	em = Fn4526(m, d+104, 8422045, 0)
	a = m.M
	b = m.StepsLeft
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	f = 8581403
	goto c
bK:
	b2 = 8471793
	goto bL
bd:
	m.StepsLeft = b - 1
	ep = Fn2829(m, c, aN, h)
	a = m.M
	b = m.StepsLeft
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	if ep == 0 {
		goto bk
	}
	er = *(*int32)(unsafe.Add(a, uint32(aN)))
	n = er
	goto bf
bc:
	eo = *(*int32)(unsafe.Add(a, uint32(c)))
	aO = eo
	goto be
bg:
	ch = 0
	goto bj
bl:
	m.StepsLeft = b - 1
	ez = Fn4526(m, d+104, 8422045, 0)
	a = m.M
	b = m.StepsLeft
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
	f = 8581403
	goto c
bm:
	ci = 8471793
	goto bn
ba:
	m.StepsLeft = b - 1
	eC = Fn2829(m, c, ck, h)
	a = m.M
	b = m.StepsLeft
	eD = m.ExcPending
	if eD != 0 {
		goto a
	}
	if eC != 0 {
		goto b
	}
	if e&1 != 0 {
		goto bM
	}
	co = 8472906
bN:
	f = co
	goto c
a9:
	eB = *(*int32)(unsafe.Add(a, uint32(c)))
	cn = eB
	goto bb
bM:
	co = 8471793
	goto bN
a2:
	*(*int32)(unsafe.Add(a, uint32(l2))) = as + 8
	cp = *(*int32)(unsafe.Add(a, uint32(as)+4))
	eE = 0
	*(*uint8)(unsafe.Add(a, uint32(cp))) = uint8(eE)
	cq = cp
	goto a3
a4:
	eG = 0
	*(*uint8)(unsafe.Add(a, uint32(at))) = uint8(eG)
	goto b
a5:
	eF = 1
	*(*uint8)(unsafe.Add(a, uint32(at))) = uint8(eF)
	goto b
a6:
	eH = 1
	*(*uint8)(unsafe.Add(a, uint32(cq))) = uint8(eH)
	eI = 0
	*(*uint8)(unsafe.Add(a, uint32(at))) = uint8(eI)
	goto b
a7:
	ct = 8463385
	goto a8
bO:
	if e&1 != 0 {
		goto bP
	}
	cy = 8493378
bQ:
	f = cy
	goto c
a0:
	cw = 1
	if (e^-1|base.B2i32(cv != cw))&cw != 0 {
		goto bO
	}
	cx = 0
	goto a1
bP:
	cy = 8464013
	goto bQ
bR:
	if e&1 != 0 {
		goto bS
	}
	cC = 8394175
bT:
	f = cC
	goto c
aY:
	cA = 1
	if (e^-1|base.B2i32(aS != cA))&cA != 0 {
		goto bR
	}
	cB = 0
	goto aZ
bS:
	cC = 8393621
	goto bT
aT:
	eN = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = eN
	goto b
aU:
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	if T == 0 {
		goto n
	}
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+24))
	if aa == 0 {
		goto n
	}
	cE = *(*int32)(unsafe.Add(a, uint32(aa)))
	if uint32(cE) < 2 {
		goto n
	}
	eO = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+4)))
	if eO&64 != 0 {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = cE - 1
	eP = *(*int32)(unsafe.Add(a, uint32(Z)+24))
	cF = eP
bV:
	m.StepsLeft = b - 1
	eQ = Fn4449(m, cF)
	a = m.M
	b = m.StepsLeft
	eR = m.ExcPending
	if eR != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(Z)+24)) = eQ
n:
	eS = *(*int32)(unsafe.Add(a, uint32(Z)+20))
	eT = *(*int32)(unsafe.Add(a, uint32(eS)+56))
	m.StepsLeft = b - 1
	eU = m.T0[eT].(func(*base.Module, int32) int32)(m, Z)
	a = m.M
	b = m.StepsLeft
	eV = m.ExcPending
	if eV != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = eU
	goto b
bU:
	cF = aa
	goto bV
aV:
	*(*int32)(unsafe.Add(a, uint32(aT))) = 0
	goto b
aW:
	cH = 8393621
	goto aX
bW:
	if e&1 != 0 {
		goto bX
	}
	cM = 8409709
bY:
	f = cM
	goto c
aR:
	cK = 1
	if (e^-1|base.B2i32(cJ != cK))&cK != 0 {
		goto bW
	}
	cL = 0
	goto aS
bX:
	cM = 8408555
	goto bY
aN:
	if j == 0 {
		goto m
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(c)))
	av = *(*int32)(unsafe.Add(a, uint32(eZ)+16))
	if av == j {
		goto m
	}
	e0 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	if e0&1 != 0 {
		goto bZ
	}
	cS = av
b0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aw = *(*int32)(unsafe.Add(a, uint32(cS)+8))
	cT = base.B2i32(aw == j)
	if aw == j {
		ax = cT
		goto o
	}
	if aw != 0 {
		cS = aw
		goto b0
	}
	ax = cT
o:
	cU = ax
b1:
	if cU != 0 {
		goto m
	}
	goto aO
bZ:
	cO = *(*int32)(unsafe.Add(a, uint32(av)+268))
	if cO == 0 {
		goto b2
	}
	cP = cO + 1
	aV = 0
b3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aW = cP - 1
	cQ = 0
	cR = base.B2i32(aW != cQ)
	if aW == cQ {
		ax = cR
		goto o
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(av)+284))
	e2 = *(*int32)(unsafe.Add(a, uint32(e1+aV)))
	if e2 != j {
		cP = aW
		aV = aV + 4
		goto b3
	}
	ax = cR
	goto o
b2:
	cU = 0
	goto b1
aQ:
	fc = *(*int32)(unsafe.Add(a, uint32(j)+4))
	f = fc + 16
	goto c
b4:
	e4 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if cV == 10 {
		goto b5
	}
	cX = c
	aX = cV
b6:
	switch aX {
	case 0:
		cY = 8464064
		goto I
	default:
	case 2:
		goto b7
	case 3:
		goto b8
	case 8:
		goto b9
	}
	m.StepsLeft = b - 1
	e9 = Fn2802(m, aX)
	a = m.M
	b = m.StepsLeft
	ay = e9
p:
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = ay
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = e4 + 16
	m.StepsLeft = b - 1
	fa = Fn4526(m, d+104, 8458046, d+48)
	a = m.M
	b = m.StepsLeft
	fb = m.ExcPending
	if fb != 0 {
		goto a
	}
	f = 8581403
	goto c
aP:
	e3 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if e3 == 1 {
		dt = 0
		goto w
	}
	if j != 0 {
		goto b4
	}
	f = 8408555
	goto c
b5:
	cW = *(*int32)(unsafe.Add(a, uint32(c)))
	e5 = int32(*(*uint8)(unsafe.Add(a, uint32(cW)+16)))
	cX = cW + 8
	aX = e5
	goto b6
I:
	ay = cY
	goto p
b8:
	cY = 8477836
	goto I
b7:
	ay = 8481809
	goto p
b9:
	e6 = *(*int32)(unsafe.Add(a, uint32(cX)))
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)+16))
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)+4))
	ay = e8 + 16
	goto p
aM:
	*(*int32)(unsafe.Add(a, uint32(H))) = 0
	goto b
A:
	ff = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	u = Fn4116(m, ff)
	a = m.M
	b = m.StepsLeft
	fg = m.ExcPending
	if fg != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = u
	if t != 0 {
		goto ca
	}
	c8 = u
cb:
	if c8 != 0 {
		goto b
	}
	fl = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = fl + 16
	c9 = 8581403
	if e&1 != 0 {
		goto cc
	}
	da = c9
cd:
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = da
	m.StepsLeft = b - 1
	fm = Fn4526(m, d+104, 8458007, d - -64)
	a = m.M
	b = m.StepsLeft
	fn = m.ExcPending
	if fn != 0 {
		goto a
	}
	f = c9
	goto c
ca:
	if u == 0 {
		goto x
	}
	if t == u {
		goto b
	}
	fh = int32(*(*uint8)(unsafe.Add(a, uint32(t)+16)))
	if fh&1 != 0 {
		goto ce
	}
	c5 = u
cf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	az = *(*int32)(unsafe.Add(a, uint32(c5)+8))
	c6 = base.B2i32(az == t)
	if az == t {
		aA = c6
		goto q
	}
	if az != 0 {
		c5 = az
		goto cf
	}
	aA = c6
q:
	c7 = aA
cg:
	if c7 == 0 {
		goto x
	}
	fk = *(*int32)(unsafe.Add(a, uint32(H)))
	c8 = fk
	goto cb
ce:
	c1 = *(*int32)(unsafe.Add(a, uint32(u)+268))
	if c1 == 0 {
		goto ch
	}
	c2 = c1 + 1
	aY = 0
ci:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aZ = c2 - 1
	c3 = 0
	c4 = base.B2i32(aZ != c3)
	if aZ == c3 {
		aA = c4
		goto q
	}
	fi = *(*int32)(unsafe.Add(a, uint32(u)+284))
	fj = *(*int32)(unsafe.Add(a, uint32(fi+aY)))
	if fj != t {
		c2 = aZ
		aY = aY + 4
		goto ci
	}
	aA = c4
	goto q
ch:
	c7 = 0
	goto cg
cc:
	da = 8464060
	goto cd
z:
	m.StepsLeft = b - 1
	fp = Fn2832(m, c, db, a0, 0, d+108)
	a = m.M
	b = m.StepsLeft
	fq = m.ExcPending
	if fq != 0 {
		goto a
	}
	if fp == 0 {
		goto cj
	}
	de = *(*int32)(unsafe.Add(a, uint32(d)+108))
	if de != 0 {
		goto ck
	}
	if e&1 != 0 {
		goto cl
	}
	dh = 8467558
cm:
	f = dh
	goto c
cj:
	if D != 102 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn2833(m, a0)
	a = m.M
	b = m.StepsLeft
	fr = m.ExcPending
	if fr != 0 {
		goto a
	}
	goto b
ck:
	*(*int32)(unsafe.Add(a, uint32(d)+100)) = de
	df = 8581403
	if e&1 != 0 {
		goto cn
	}
	dg = df
co:
	*(*int32)(unsafe.Add(a, uint32(d)+96)) = dg
	m.StepsLeft = b - 1
	fs = Fn4526(m, d+104, 8435067, d+96)
	a = m.M
	b = m.StepsLeft
	ft = m.ExcPending
	if ft != 0 {
		goto a
	}
	fu = *(*int32)(unsafe.Add(a, uint32(d)+108))
	m.StepsLeft = b - 1
	Fn4610(m, fu)
	a = m.M
	b = m.StepsLeft
	fv = m.ExcPending
	if fv != 0 {
		goto a
	}
	f = df
	goto c
cn:
	dg = 8464060
	goto co
cl:
	dh = 8463980
	goto cm
aK:
	dj = 8471793
	goto aL
aH:
	dl = 8464060
	goto aI
aF:
	J = *(*int32)(unsafe.Add(a, uint32(d)+104))
	fD = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if J|fD == 0 {
		v = I
		goto e
	}
	if J != 0 {
		goto cp
	}
	do = int32(*(*uint8)(unsafe.Add(a, uint32(q)+8)))
	if do == 10 {
		goto cq
	}
	dq = q
	a8 = do
cr:
	switch a8 {
	case 0:
		dr = 8464064
		goto J
	default:
	case 2:
		goto cs
	case 3:
		goto ct
	case 8:
		goto cu
	}
	m.StepsLeft = b - 1
	fM = Fn2802(m, a8)
	a = m.M
	b = m.StepsLeft
	aD = fM
r:
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = aD
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = f
	m.StepsLeft = b - 1
	Fn2809(m, h, 8458123, d+32)
	a = m.M
	b = m.StepsLeft
	fN = m.ExcPending
	if fN != 0 {
		goto a
	}
	v = I
	goto e
cp:
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	dm = int32(*(*uint8)(unsafe.Add(a, _consts[86])))
	if base.B2i32(a2 == 0)|base.B2i32(a2 != dm) != 0 {
		a6 = a2
		a7 = dm
		goto K
	}
	a3 = J + 1
	a4 = 8422046
cv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(a4))))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(a3))))
	if aC == 0 {
		a6 = aC
		a7 = a5
		goto K
	}
	dn = 1
	if aC == a5 {
		a3 = a3 + dn
		a4 = a4 + dn
		goto cv
	}
	a6 = aC
	a7 = a5
K:
	if a6-a7 == 0 {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = J
	m.StepsLeft = b - 1
	Fn2809(m, h, 8435481, d+16)
	a = m.M
	b = m.StepsLeft
	fF = m.ExcPending
	if fF != 0 {
		goto a
	}
cx:
	fG = *(*int32)(unsafe.Add(a, uint32(d)+104))
	m.StepsLeft = b - 1
	Fn4610(m, fG)
	a = m.M
	b = m.StepsLeft
	fH = m.ExcPending
	if fH != 0 {
		goto a
	}
	v = I
	goto e
cw:
	*(*int32)(unsafe.Add(a, uint32(d))) = J
	m.StepsLeft = b - 1
	Fn2810(m, h, 8435481, d)
	a = m.M
	b = m.StepsLeft
	fE = m.ExcPending
	if fE != 0 {
		goto a
	}
	goto cx
cq:
	dp = *(*int32)(unsafe.Add(a, uint32(q)))
	fI = int32(*(*uint8)(unsafe.Add(a, uint32(dp)+16)))
	dq = dp + 8
	a8 = fI
	goto cr
J:
	aD = dr
	goto r
ct:
	dr = 8477836
	goto J
cs:
	aD = 8481809
	goto r
cu:
	fJ = *(*int32)(unsafe.Add(a, uint32(dq)))
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)+16))
	fL = *(*int32)(unsafe.Add(a, uint32(fK)+4))
	aD = fL + 16
	goto r
}
func Fn4336(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(b, uint32(c&15<<2)+uint32(_consts[87])))
	m.StepsLeft = a - 1
	m.T0[d].(func(*base.Module, int32))(m, l0)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn4642(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bO, gQ, bd, c, k, bP, dq, d, dr, ds, i, g, o, r, gR, af int32
	var w, be, aC, aD, dt, aE, gS, du, gT, gU, gV, dv, bQ, gW, bR, gX int32
	var bS, gY, gZ, dw, bT, g0, bU, bV, dx, bW, bX, ag, bY, ah, ai, aj int32
	var ak, al, bZ, bf, bg, bh, bi, dy, dz, dA, dB, dC, g1, dD, bj, b0 int32
	var dE, dF, dG, b1, b2, dH, dI, g2, b3, dJ, dK, dL, bk, b4, b5, b6 int32
	var b7, g3, am, R, dM, dN, dO, dP, dQ, dR, bl, b8, g4, dS, dT, b9 int32
	var ca, dU, dV, g5, dW, dX, dY, aF, aG, aH, aI, aJ, j, e, bm, bn int32
	var x, cb, aK, f, K, p, cc, an, cd, g6, dZ, d0, d1, ce, g7, g8 int32
	var d2, S, ao, g9, h, T, s, aL, cf, ha, hb, d3, hc, d4, cg, ch int32
	var d5, d6, d7, ci, d8, d9, ea, eb, ec, ed, cj, L, aM, ee, ef, ck int32
	var cl, hd, he, eg, cm, eh, ei, hf, hg, ej, aN, hh, hi, ek, el, em int32
	var aO, en, cn, co, hj, hk, eo, cp, ep, eq, hl, hm, er, bo, cq, hn int32
	var es, et, ho, hp, eu, ev, aP, ew, ex, cr, cs, hq, hr, ct, ey, ez int32
	var eA, hs, ht, eB, bp, eC, hu, eD, eE, hv, hw, l, eF, hx, bq, hy int32
	var br, hz, eG, bs, hA, cu, ap, eH, eI, eJ, eK, cv, eL, eM, eN, cw int32
	var eO, eP, hB, aQ, eQ, eR, eS, eT, cx, hC, N, aR, hD, hE, cy, cz int32
	var eU, hF, eV, aq, eW, hG, cA, aS, eX, eY, eZ, hH, hI, e0, cB, hJ int32
	var hK, e1, cC, hL, O, aT, hM, hN, cD, cE, e2, hO, e3, ar, e4, e5 int32
	var e6, hP, cF, aU, e7, e8, aV, e9, hQ, hR, fa, fb, fc, hS, fd, hT int32
	var n, hU, bt, hV, bu, hW, fe, bv, hX, cG, as, ff, fg, fh, fi, cH int32
	var fj, fk, fl, cI, fm, fn, hY, aW, bw, fo, fp, bx, fq, fr, hZ, fs int32
	var h0, h1, h2, ft, fu, h3, h4, fv, h5, by, fw, fx, fy, cJ, cK, h6 int32
	var fz, fA, fB, h7, h8, h9, ia, ib, bz, bA, bB, bC, bD, bE, bF, bG int32
	var cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX, fC, cY, cZ int32
	var c0, c1, c2, c3, fD, ic, y, z, A, B, C, D, E, F, fE, fF int32
	var fG, fH, fI, fJ, fK, fL, fM, G, H, t, at, u, I, v, J, fN int32
	var bH, aX, fO, id, fP, ie, ig, ih, fQ, c4, ii, c5, ij, c6, ik, il int32
	var fR, c7, im, in, c8, fS, fT, c9, P, au, aY, io, fU, ip, iq, ir int32
	var is, da, fV, fW, it, fX, fY, fZ, iu, f0, iv, iw, f1, ix, db, f2 int32
	var f3, f4, iy, f5, av, f6, f7, f8, iz, f9, iA, iB, iC, ga, dc, aZ int32
	var gb, gc, dd, gd, de, iD, df, iE, ge, iF, gf, gg, gh, iG, q, gi int32
	var gj, aw, a0, iH, gk, iI, iJ, iK, iL, gl, dg, gm, iM, iN, gn, gp int32
	var iO, gq, iP, iQ, gr, iR, gs, dh, gt, gu, iS, iT, iU, iV, gv, iW int32
	var U, V, W, X, Y, Z, aa, ab, ac, ad, ae int32
	var iX, iY, iZ, i0, i1, i2, i3, di, Q, gw, gx, gy, bI, gz, i4, i5 int64
	var i6, i7, bJ, dj, gA, i8, i9, ja, jb, a1, dk, gB, ax, dl, a2, a3 int64
	var bK, gC, a4, gD, gE, dm, jc, jd, je, gF, bL, gG, ay, gH, a5, a6 int64
	var az, dn, a7, a8, bM, gI, a9, gJ, gK, do, jf, jg, jh, gL, bN, gM int64
	var aA, gN, ba, bb, gO, dp, gP int64
	var ji, bc, jj, aB float64
	_, _, _ = g6, hE, hN
	bO = 0
	gQ = m.G0
	bd = gQ - 1104
	m.G0 = bd
	c = l0
	k = l1
	bP = l2
	dq = l3
	d = bd
	dr = bO
	ds = bO
	i = l0 + 4
	g = bO
	o = bd + 1093
	r = bd + 16 | 1
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gR = int32(*(*uint8)(unsafe.Add(a, uint32(bP))))
	af = bP
	w = dq
	be = gR
	aC = dr
	aD = ds
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dt = be & 255
	if dt != 37 {
		goto S
	}
	bU = 1
	bV = 0
	dx = 32
	bW = int32(*(*int8)(unsafe.Add(a, uint32(af)+1)))
	if base.B2i32(bW < bV)|base.B2i32(uint32((bW-97)&255) < 26) != 0 {
		goto T
	}
	bX = 0
	ag = af + 2
	bY = bW
	ah = bX
	ai = bX
	aj = bU
	ak = bX
	al = dx
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bZ = bY & 255
	switch bZ - 43 {
	case 0:
		goto V
	case 1, 3, 4:
		goto W
	case 2:
		dy = 0
		dz = ah
		dA = ai
		dB = ak
		dC = al
		goto z
	case 5:
		goto X
	default:
	}
	switch bZ - 32 {
	case 0:
		goto Y
	default:
	case 3:
		goto Z
	}
W:
	dD = base.I32_extend8_s(bY) - 48
	if uint32(dD) <= 9 {
		goto aa
	}
	if bZ != 42 {
		goto ab
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(w)))
	dJ = b3 >> 31
	dK = 0
	if dK <= b3 {
		goto ac
	}
	dL = dK
ad:
	bk = ag
	b4 = w + 4
	b5 = b3 ^ dJ - dJ
	b6 = dL
	b7 = 1
A:
	g3 = int32(*(*uint8)(unsafe.Add(a, uint32(bk))))
	am = bk
	R = b4
	dM = b5
	dN = g3
	dO = b6
	dP = b7
ae:
	if dN&255 != 46 {
		goto af
	}
	dQ = int32(*(*int8)(unsafe.Add(a, uint32(am)+1)))
	dR = dQ - 48
	if uint32(dR) <= 9 {
		goto ag
	}
	dW = 1
	if dQ != 42 {
		goto ah
	}
	dX = *(*int32)(unsafe.Add(a, uint32(R)))
	if dX < 0 {
		goto ai
	}
	dY = dX
aj:
	aF = am + 2
	aG = R + 4
	aH = dW
	aI = dY
h:
	j = aF
	e = aG
	bm = ah
	bn = ai
	x = aH
	cb = dO
	aK = ak
	f = aI
	K = dM
	p = al
	cc = dP
ak:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	switch an - 104 {
	case 0:
		goto al
	case 1, 3, 5, 6, 7:
		h = j
		T = an
		s = bV
		goto B
	case 2:
		goto am
	case 4:
		goto an
	case 8:
		goto ao
	default:
	}
	if an == 122 {
		goto ap
	}
	if an == 116 {
		goto aq
	}
	if an != 76 {
		h = j
		T = an
		s = bV
		goto B
	}
	S = j + 1
	ao = 6
e:
	g9 = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	h = S
	T = g9
	s = ao
B:
	aL = T & 255
	if aL == 0 {
		af = h
		w = e
		be = T
		aC = f
		aD = K
		goto R
	}
	switch aL - 83 {
	case 0:
		goto ar
	case 1, 2, 3, 4, 6, 8, 9, 10, 11, 12, 13, 14, 15, 21, 23, 25, 26, 30, 31, 33, 35, 36:
		goto r
	case 5, 37:
		goto as
	case 7:
		goto at
	case 16:
		goto au
	case 17, 22:
		goto av
	case 18, 19:
		goto C
	case 20, 24:
		goto D
	case 27:
		goto aw
	case 28:
		goto ax
	case 29:
		by = h
		goto s
	case 32:
		goto ay
	case 34:
		goto az
	default:
	}
	switch aL - 69 {
	case 0, 1:
		goto C
	case 2, 3:
		goto D
	default:
	}
	if aL != 37 {
		goto r
	}
	h2 = 37
	*(*uint8)(unsafe.Add(a, uint32(d)+14)) = uint8(h2)
	ft = e
	fu = d + 14
aA:
	y = h
	z = ft
	A = 1
	B = fu
	C = 0
	D = f
	E = 32
	F = g
b:
	fE = y
	fF = z
	fG = A
	fH = B
	fI = C
	fJ = 0
	fK = D
	fL = E
	fM = F
aB:
	*(*int32)(unsafe.Add(a, uint32(d)+1100)) = fG
	G = fE
	H = fF
	t = fH
	at = fI
	u = fJ
	I = fK
	v = fL
	J = fM
f:
	fN = 0
	bH = *(*int32)(unsafe.Add(a, uint32(d)+1100))
	if base.B2i32(cc&base.B2i32(cb == 1) == fN)|base.B2i32(uint32(K) <= uint32(bH)) == fN {
		goto aC
	}
	if k == 0 {
		aZ = bH
		gb = t
		gc = K
		goto E
	}
	av = bH
	f6 = t
	f7 = K
aD:
	f8 = *(*int32)(unsafe.Add(a, uint32(c)))
	if f8 != 0 {
		goto aE
	}
aF:
	m.StepsLeft = b - 1
	Fn4638(m, c, av)
	a = m.M
	b = m.StepsLeft
	iA = m.ExcPending
	if iA != 0 {
		goto a
	}
	iB = *(*int32)(unsafe.Add(a, uint32(c)))
	iC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ga = iB
	dc = iC
aG:
	if av != 0 {
		goto aH
	}
aI:
	*(*int32)(unsafe.Add(a, uint32(i))) = av + dc
	q = f7
aJ:
	gi = 0
	if cc&base.B2i32(cb == gi) == gi {
		goto t
	}
	gj = *(*int32)(unsafe.Add(a, uint32(d)+1100))
	if uint32(q) <= uint32(gj) {
		goto t
	}
	aw = q - gj
	a0 = *(*int32)(unsafe.Add(a, uint32(c)))
	if k != 0 {
		goto aK
	}
	if a0 == 0 {
		goto aL
	}
	gn = *(*int32)(unsafe.Add(a, uint32(a0)+12))
	gp = gn + aw
	iO = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(gp) < uint32(iO) {
		gs = a0
		dh = aw
		gt = gn
		goto aM
	}
	gq = gp
aN:
	m.StepsLeft = b - 1
	Fn4634(m, c, gq)
	a = m.M
	b = m.StepsLeft
	iP = m.ExcPending
	if iP != 0 {
		goto a
	}
	iQ = *(*int32)(unsafe.Add(a, uint32(d)+1100))
	gr = *(*int32)(unsafe.Add(a, uint32(c)))
	iR = *(*int32)(unsafe.Add(a, uint32(gr)+12))
	gs = gr
	dh = q - iQ
	gt = iR
aM:
	if dh != 0 {
		goto aO
	}
aP:
	gu = *(*int32)(unsafe.Add(a, uint32(c)))
	iS = *(*int32)(unsafe.Add(a, uint32(gu)+12))
	iT = *(*int32)(unsafe.Add(a, uint32(d)+1100))
	*(*int32)(unsafe.Add(a, uint32(gu)+12)) = iS + (q - iT)
t:
	if u == 0 {
		U = c
		V = k
		W = G
		X = H
		Y = d
		Z = I
		aa = q
		ab = i
		ac = J
		ad = o
		ae = r
		goto c
	}
	iU = int32(*(*uint8)(unsafe.Add(a, uint32(u)+4)))
	if iU&64 != 0 {
		U = c
		V = k
		W = G
		X = H
		Y = d
		Z = I
		aa = q
		ab = i
		ac = J
		ad = o
		ae = r
		goto c
	}
	iV = *(*int32)(unsafe.Add(a, uint32(u)))
	gv = iV - 1
	*(*int32)(unsafe.Add(a, uint32(u))) = gv
	if gv != 0 {
		U = c
		V = k
		W = G
		X = H
		Y = d
		Z = I
		aa = q
		ab = i
		ac = J
		ad = o
		ae = r
		goto c
	}
	m.StepsLeft = b - 1
	Fn4610(m, u)
	a = m.M
	b = m.StepsLeft
	iW = m.ExcPending
	if iW != 0 {
		goto a
	}
	U = c
	V = k
	W = G
	X = H
	Y = d
	Z = I
	aa = q
	ab = i
	ac = J
	ad = o
	ae = r
c:
	c = U
	k = V
	bP = W + 1
	dq = X
	d = Y
	dr = Z
	ds = aa
	i = ab
	g = ac
	o = ad
	r = ae
	goto Q
u:
	c3 = 1
	fD = c0 - c3
	*(*uint8)(unsafe.Add(a, uint32(fD))) = uint8(cZ)
	ic = *(*int32)(unsafe.Add(a, uint32(d)+1100))
	y = h
	z = cY
	A = ic + c3
	B = fD
	C = c3
	D = c1
	E = p
	F = c2
	goto b
aQ:
	fC = 0
	G = h
	H = cQ
	t = cP
	at = fC
	u = fC
	I = cR
	v = p
	J = cS
	goto f
v:
	cY = cV
	cZ = cT
	c0 = cU
	c1 = cW
	c2 = cX
	goto u
F:
	if cO == 0 {
		goto aQ
	}
	cT = cO
	cU = cP
	cV = cQ
	cW = cR
	cX = cS
	goto v
G:
	G = h
	H = aO
	t = bo
	at = cq
	u = 0
	I = f
	v = p
	J = g
	goto f
w:
	y = h
	z = e + 4
	A = cL
	B = cM
	C = cN
	D = f
	E = 32
	F = g
	goto b
i:
	y = h
	z = bE
	A = bF
	B = bG
	C = 0
	D = f
	E = p
	F = g
	goto b
j:
	cO = bA
	cP = bB
	cQ = bz
	cR = bC
	cS = bD
	goto F
aR:
	cY = aq
	cZ = 43
	c0 = cB
	c1 = f
	c2 = aS
	goto u
r:
	ia = 37
	*(*uint8)(unsafe.Add(a, uint32(d)+14)) = uint8(ia)
	ib = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	*(*uint8)(unsafe.Add(a, uint32(d)+15)) = uint8(ib)
	y = h
	z = e
	A = 2
	B = d + 14
	C = 0
	D = f
	E = 32
	F = g
	goto b
d:
	*(*int32)(unsafe.Add(a, uint32(d))) = aL
	m.StepsLeft = b - 1
	Fn4545(m, 1, 8464487, d)
	a = m.M
	b = m.StepsLeft
	h9 = m.ExcPending
	if h9 != 0 {
		goto a
	}
	goto r
s:
	fw = 4
	fx = e + fw
	gO = int64(*(*uint32)(unsafe.Add(a, uint32(e))))
	dp = gO
	fy = 0
aS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cJ = fy - 1
	cK = cJ + o
	h6 = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(dp)&15)+uint32(_consts[88]))))
	*(*uint8)(unsafe.Add(a, uint32(cK))) = uint8(h6)
	gP = int64(uint64(dp) >> (uint(base.I64_extend_i32_u(fw)) % 64))
	if gP != 0 {
		dp = gP
		fy = cJ
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(d+1100))) = 0 - cJ
	if gO == 0 {
		goto aT
	}
	fA = 2
	fB = cK - fA
	h7 = 30768
	*(*uint16)(unsafe.Add(a, uint32(fB))) = uint16(h7)
	h8 = *(*int32)(unsafe.Add(a, uint32(d)+1100))
	y = by
	z = fx
	A = h8 + fA
	B = fB
	C = 0
	D = f
	E = 32
	F = g
	goto b
T:
	aJ = 0
	j = af + bU
	e = w
	bm = aJ
	bn = aJ
	x = aJ
	cb = bU
	aK = aJ
	f = aC
	K = aD
	p = dx
	cc = aJ
	goto ak
aU:
	m.G0 = d + 1104
	m.StepsLeft = b
	return
S:
	if dt == 0 {
		goto aU
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c)))
	if k != 0 {
		goto aV
	}
	if aE == 0 {
		goto aW
	}
	gW = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	bR = gW + 1
	gX = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(bR) < uint32(gX) {
		dw = aE
		bT = bR
		goto aX
	}
	bS = bR
aY:
	m.StepsLeft = b - 1
	Fn4634(m, c, bS)
	a = m.M
	b = m.StepsLeft
	gY = m.ExcPending
	if gY != 0 {
		goto a
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(c)))
	dw = gZ
	bT = bS
aX:
	*(*uint8)(unsafe.Add(a, uint32(dw+bT+15))) = uint8(be)
	g0 = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(g0)+12)) = bT
	U = c
	V = k
	W = af
	X = w
	Y = d
	Z = aC
	aa = aD
	ab = i
	ac = g
	ad = o
	ae = r
	goto c
aV:
	if aE != 0 {
		goto aZ
	}
a0:
	m.StepsLeft = b - 1
	Fn4638(m, c, 1)
	a = m.M
	b = m.StepsLeft
	gT = m.ExcPending
	if gT != 0 {
		goto a
	}
	gU = *(*int32)(unsafe.Add(a, uint32(c)))
	gV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dv = gU
	bQ = gV
a1:
	*(*int32)(unsafe.Add(a, uint32(i))) = bQ + 1
	*(*uint8)(unsafe.Add(a, uint32(dv+bQ))) = uint8(be)
	U = c
	V = k
	W = af
	X = w
	Y = d
	Z = aC
	aa = aD
	ab = i
	ac = g
	ad = o
	ae = r
	goto c
aZ:
	gS = *(*int32)(unsafe.Add(a, uint32(c)+8))
	du = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if 1 < uint32(gS-du) {
		dv = aE
		bQ = du
		goto a1
	}
	goto a0
a:
	m.StepsLeft = b
	return
aW:
	bS = 1
	goto aY
z:
	g1 = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	ag = ag + 1
	bY = g1
	ah = dz
	ai = dA
	aj = dy
	ak = dB
	al = dC
	goto U
k:
	dy = aj
	dz = bf
	dA = bg
	dB = bh
	dC = bi
	goto z
X:
	bf = ah
	bg = ai
	bh = ak
	bi = 48
	goto k
Y:
	bf = 1
	bg = ai
	bh = ak
	bi = al
	goto k
Z:
	bf = ah
	bg = ai
	bh = 1
	bi = al
	goto k
V:
	bf = ah
	bg = 1
	bh = ak
	bi = al
	goto k
aa:
	bj = ag
	b0 = dD
a2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dE = int32(*(*int8)(unsafe.Add(a, uint32(bj))))
	dF = dE - 48
	if 9 < uint32(dF) {
		goto a3
	}
	dG = bj + 1
	b1 = dF + b0*10
	if b1 < 214748364 {
		bj = dG
		b0 = b1
		goto a2
	}
	b2 = dG
a4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dH = 1
	dI = b2 + dH
	g2 = int32(*(*int8)(unsafe.Add(a, uint32(b2))))
	if uint32(g2-48) < 10 {
		b2 = dI
		goto a4
	}
	bk = dI
	b4 = w
	b5 = b1
	b6 = aj
	b7 = dH
	goto A
a3:
	am = bj
	R = w
	dM = b0
	dN = dE
	dO = aj
	dP = 1
	goto ae
ab:
	bk = ag - 1
	b4 = w
	b5 = aD
	b6 = aj
	b7 = 0
	goto A
ac:
	dL = aj
	goto ad
af:
	aF = am
	aG = R
	aH = 0
	aI = aC
	goto h
ag:
	bl = am + 2
	b8 = dR
a5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g4 = int32(*(*int8)(unsafe.Add(a, uint32(bl))))
	dS = g4 - 48
	if 9 < uint32(dS) {
		goto a6
	}
	dT = bl + 1
	b9 = dS + b8*10
	if b9 < 214748364 {
		bl = dT
		b8 = b9
		goto a5
	}
	ca = dT
a7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dU = 1
	dV = ca + dU
	g5 = int32(*(*int8)(unsafe.Add(a, uint32(ca))))
	if uint32(g5-48) < 10 {
		ca = dV
		goto a7
	}
	aF = dV
	aG = R
	aH = dU
	aI = b9
	goto h
a6:
	aF = bl
	aG = R
	aH = 1
	aI = b8
	goto h
ah:
	aF = am + 1
	aG = R
	aH = dW
	aI = 0
	goto h
ai:
	dY = -1
	goto aj
al:
	g8 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	if g8 == 104 {
		goto a8
	}
	d2 = j + 1
a9:
	S = d2
	ao = 0
	goto e
ao:
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	switch ce - 117 {
	case 0, 3:
		goto H
	case 1, 2:
		by = j
		goto s
	default:
	}
	if ce == 111 {
		goto H
	}
	if ce != 100 {
		by = j
		goto s
	}
H:
	m.StepsLeft = b - 1
	Fn4547(m, 16, 8521362, 0)
	a = m.M
	b = m.StepsLeft
	g7 = m.ExcPending
	if g7 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	S = j + 1
	ao = 2
	goto e
am:
	d1 = 1
	S = j + d1
	ao = d1
	goto e
ap:
	S = j + 1
	ao = 4
	goto e
an:
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	g6 = base.B2i32(cd == 108)
	if cd == 108 {
		goto ba
	}
	dZ = j + 1
bb:
	if cd == 108 {
		goto bc
	}
	d0 = 5
bd:
	S = dZ
	ao = d0
	goto e
ba:
	dZ = j + 2
	goto bb
bc:
	d0 = 3
	goto bd
a8:
	d2 = j + 2
	goto a9
aw:
	h3 = *(*int32)(unsafe.Add(a, uint32(e)))
	if k != 0 {
		goto be
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(c)))
	fv = h4 + 12
bf:
	h5 = *(*int32)(unsafe.Add(a, uint32(fv)))
	*(*int32)(unsafe.Add(a, uint32(h3))) = h5
	U = c
	V = k
	W = h
	X = e + 4
	Y = d
	Z = f
	aa = K
	ab = i
	ac = g
	ad = o
	ae = r
	goto c
au:
	h1 = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*uint8)(unsafe.Add(a, uint32(d)+14)) = uint8(h1)
	ft = e + 4
	fu = d + 14
	goto aA
D:
	if s != 0 {
		goto bg
	}
	e3 = (e + 7) & -8
	jj = *(*float64)(unsafe.Add(a, uint32(e3)))
	ar = e3 + 8
	aB = jj
bh:
	if base.F64_ne(aB, aB) != 0 {
		goto bi
	}
	if base.F64_eq(base.F64_abs(aB), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto bj
	}
	if g == 0 {
		goto bk
	}
	cF = T
	aU = g
bl:
	e7 = 1
	if uint32(f) <= uint32(e7) {
		goto bm
	}
	e8 = f
bn:
	if x != 0 {
		goto bo
	}
	aV = 6
bp:
	e9 = cF & 255
	if base.B2i32(e9 == 72)|base.B2i32(e9 == 107) != 0 {
		goto bq
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(aU)))
	hR = int32(*(*uint8)(unsafe.Add(a, uint32(hQ))))
	fa = hR
br:
	if uint32((cF-71)&255) < 2 {
		goto bs
	}
	fb = 101
bt:
	m.StepsLeft = b - 1
	fc = Fn114(m, aB, aV, base.I32_extend8_s(fa), fb, r)
	a = m.M
	b = m.StepsLeft
	hS = m.ExcPending
	if hS != 0 {
		goto a
	}
	fd = int32(*(*uint8)(unsafe.Add(a, uint32(fc))))
	hT = base.B2i32(fd == 45)
	n = fc + hT
	if n&3 == 0 {
		as = n
		goto l
	}
	hU = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if hU == 0 {
		goto bu
	}
	bt = n + 1
	if bt&3 == 0 {
		as = bt
		goto l
	}
	hV = int32(*(*uint8)(unsafe.Add(a, uint32(bt))))
	if hV == 0 {
		aW = bt
		goto m
	}
	bu = n + 2
	if bu&3 == 0 {
		as = bu
		goto l
	}
	hW = int32(*(*uint8)(unsafe.Add(a, uint32(bu))))
	if hW == 0 {
		aW = bu
		goto m
	}
	fe = 3
	bv = n + fe
	if bv&fe == 0 {
		as = bv
		goto l
	}
	hX = int32(*(*uint8)(unsafe.Add(a, uint32(bv))))
	if hX == 0 {
		aW = bv
		goto m
	}
	cG = n + 4
	if cG&3 != 0 {
		aW = cG
		goto m
	}
	as = cG
l:
	ff = as - 5
	fg = as - 4
bv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fh = 4
	fi = ff + fh
	cH = fg + fh
	fj = *(*int32)(unsafe.Add(a, uint32(cH)))
	fk = -2139062144
	if (16843008-fj|fj)&fk == fk {
		ff = fi
		fg = cH
		goto bv
	}
	fl = fi
	cI = cH
bw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fm = 1
	fn = fl + fm
	hY = int32(*(*uint8)(unsafe.Add(a, uint32(cI))))
	if hY != 0 {
		fl = fn
		cI = cI + fm
		goto bw
	}
	aW = fn
m:
	bw = aW - n
bx:
	*(*int32)(unsafe.Add(a, uint32(d)+1100)) = bw
	if bm&1 != 0 {
		goto by
	}
	fo = 0
bz:
	if bn&1 != 0 {
		goto bA
	}
	fp = fo
bB:
	if fd == 45 {
		goto bC
	}
	bx = fp
bD:
	if aK&1 == 0 {
		bz = ar
		bA = bx
		bB = n
		bC = aV
		bD = aU
		goto j
	}
	fq = 46
	m.StepsLeft = b - 1
	fr = Fn6136(m, n, fq)
	a = m.M
	b = m.StepsLeft
	hZ = int32(*(*uint8)(unsafe.Add(a, uint32(fr))))
	if hZ == fq {
		goto bE
	}
	fs = 0
bF:
	if fs != 0 {
		bz = ar
		bA = bx
		bB = n
		bC = aV
		bD = aU
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(d)+1100)) = bw + 1
	h0 = 46
	*(*uint8)(unsafe.Add(a, uint32(n+bw))) = uint8(h0)
	bz = ar
	bA = bx
	bB = n
	bC = aV
	bD = aU
	goto j
C:
	if s != 0 {
		goto bG
	}
	eV = (e + 7) & -8
	ji = *(*float64)(unsafe.Add(a, uint32(eV)))
	aq = eV + 8
	bc = ji
bH:
	eW = 3
	if base.F64_ne(bc, bc) != 0 {
		goto bI
	}
	if base.F64_eq(base.F64_abs(bc), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto bJ
	}
	if g == 0 {
		goto bK
	}
	cA = T
	aS = g
bL:
	eX = cA & 255
	if eX == 102 {
		goto bM
	}
	eY = cA
bN:
	if x != 0 {
		goto bO
	}
	eZ = 6
bP:
	if eX == 102 {
		goto bQ
	}
	e0 = 46
bR:
	m.StepsLeft = b - 1
	cB = Fn394(m, base.I32_extend8_s(eY), bc, aK&1, eZ, base.I32_extend8_s(e0), d+13, r, d+1100)
	a = m.M
	b = m.StepsLeft
	hJ = m.ExcPending
	if hJ != 0 {
		goto a
	}
	hK = int32(*(*uint8)(unsafe.Add(a, uint32(d)+13)))
	if hK != 0 {
		goto bS
	}
	if bn&1 != 0 {
		goto aR
	}
	if bm&1 != 0 {
		goto bT
	}
	e1 = 0
bU:
	bz = aq
	bA = e1
	bB = cB
	bC = f
	bD = aS
	goto j
ay:
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	if l == 0 {
		goto bV
	}
	if x == 0 {
		goto bW
	}
	eR = 0
	m.StepsLeft = b - 1
	eS = Fn6130(m, l, eR, f)
	a = m.M
	b = m.StepsLeft
	if eS != 0 {
		goto bX
	}
	eT = f
bY:
	cL = eT
	cM = l
	cN = eR
	goto w
as:
	switch s - 1 {
	case 0:
		goto bZ
	case 1:
		goto b0
	case 2:
		goto b1
	default:
	case 5:
		goto d
	}
	i8 = int64(*(*uint32)(unsafe.Add(a, uint32(e))))
	aP = e + 4
	a1 = i8
x:
	if base.I32_extend8_s(T) == 88 {
		goto b2
	}
	ew = 8642528
b3:
	dk = a1
	ex = 0
b4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cr = ex - 1
	cs = cr + o
	hq = int32(*(*uint8)(unsafe.Add(a, uint32(ew+base.I32_wrap_i64(dk)&15))))
	*(*uint8)(unsafe.Add(a, uint32(cs))) = uint8(hq)
	gB = int64(uint64(dk) >> (uint(base.I64_extend_i32_u(int32(4))) % 64))
	if gB != 0 {
		dk = gB
		ex = cr
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(d+1100))) = 0 - cr
	if x == 0 {
		bp = cs
		goto I
	}
	hr = *(*int32)(unsafe.Add(a, uint32(d)+1100))
	ct = cs
	ey = hr
b5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(f) <= uint32(ey) {
		bp = ct
		goto I
	}
	ez = 1
	eA = ct - ez
	hs = 48
	*(*uint8)(unsafe.Add(a, uint32(eA))) = uint8(hs)
	ht = *(*int32)(unsafe.Add(a, uint32(d)+1100))
	eB = ht + ez
	*(*int32)(unsafe.Add(a, uint32(d)+1100)) = eB
	ct = eA
	ey = eB
	goto b5
ax:
	switch s - 1 {
	case 0:
		goto b6
	case 1:
		goto b7
	case 2:
		goto b8
	default:
	case 5:
		goto d
	}
	i4 = int64(*(*uint32)(unsafe.Add(a, uint32(e))))
	aO = e + 4
	bJ = i4
y:
	dj = bJ
	en = 0
b9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cn = en - 1
	co = cn + o
	hj = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(dj)&7)+uint32(_consts[88]))))
	*(*uint8)(unsafe.Add(a, uint32(co))) = uint8(hj)
	gA = int64(uint64(dj) >> (uint(base.I64_extend_i32_u(int32(3))) % 64))
	if gA != 0 {
		dj = gA
		en = cn
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(d+1100))) = 0 - cn
	if x == 0 {
		bo = co
		goto J
	}
	hk = *(*int32)(unsafe.Add(a, uint32(d)+1100))
	eo = hk
	cp = co
ca:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(f) <= uint32(eo) {
		bo = cp
		goto J
	}
	ep = 1
	eq = cp - ep
	hl = 48
	*(*uint8)(unsafe.Add(a, uint32(eq))) = uint8(hl)
	hm = *(*int32)(unsafe.Add(a, uint32(d)+1100))
	er = hm + ep
	*(*int32)(unsafe.Add(a, uint32(d)+1100)) = er
	eo = er
	cp = eq
	goto ca
g:
	if aM != 0 {
		goto cb
	}
	gw = 63
	gx = Q >> (uint(gw) % 64)
	gy = Q ^ gx - gx
	ee = base.I32_wrap_i64(int64(uint64(Q) >> (uint(gw) % 64)))
cc:
	*(*uint8)(unsafe.Add(a, uint32(d+13))) = uint8(ee)
	bI = gy
	ef = 0
cd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ck = ef - 1
	cl = ck + o
	gz = base.I64_div_u_s(bI, int64(10))
	hd = base.I32_wrap_i64(gz*246+bI) + 48
	*(*uint8)(unsafe.Add(a, uint32(cl))) = uint8(hd)
	if 9 < uint64(bI) {
		bI = gz
		ef = ck
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(d+1100))) = 0 - ck
	if x == 0 {
		aN = cl
		goto K
	}
	he = *(*int32)(unsafe.Add(a, uint32(d)+1100))
	eg = he
	cm = cl
ce:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(f) <= uint32(eg) {
		aN = cm
		goto K
	}
	eh = 1
	ei = cm - eh
	hf = 48
	*(*uint8)(unsafe.Add(a, uint32(ei))) = uint8(hf)
	hg = *(*int32)(unsafe.Add(a, uint32(d)+1100))
	ej = hg + eh
	*(*int32)(unsafe.Add(a, uint32(d)+1100)) = ej
	eg = ej
	cm = ei
	goto ce
av:
	switch s - 1 {
	case 0:
		goto cf
	default:
	case 2:
		goto cg
	case 5:
		goto d
	}
	i3 = int64(*(*int32)(unsafe.Add(a, uint32(e))))
	cj = e + 4
	di = i3
L:
	L = cj
	Q = di
	aM = 0
	goto g
az:
	switch s - 1 {
	case 0:
		goto ch
	case 1:
		goto ci
	case 2:
		goto cj
	default:
	case 5:
		goto d
	}
	iX = int64(*(*uint32)(unsafe.Add(a, uint32(e))))
	L = e + 4
	Q = iX
	aM = 1
	goto g
ar:
	d7 = *(*int32)(unsafe.Add(a, uint32(e)))
	ci = *(*int32)(unsafe.Add(a, uint32(d7)+12))
	if uint32(f) < uint32(ci) {
		goto ck
	}
	d8 = ci
cl:
	if x != 0 {
		goto cm
	}
	d9 = ci
cn:
	bE = e + 4
	bF = d9
	bG = d7 + 16
	goto i
at:
	cf = *(*int32)(unsafe.Add(a, uint32(e)))
	ha = int32(*(*uint8)(unsafe.Add(a, uint32(cf)+8)))
	if ha == 6 {
		goto co
	}
	m.StepsLeft = b - 1
	d3 = Fn4361(m, cf)
	a = m.M
	b = m.StepsLeft
	hc = m.ExcPending
	if hc != 0 {
		goto a
	}
	d4 = d3
	cg = d3
cp:
	ch = *(*int32)(unsafe.Add(a, uint32(cg)+12))
	if uint32(f) < uint32(ch) {
		goto cq
	}
	d5 = ch
cr:
	if x != 0 {
		goto cs
	}
	d6 = ch
ct:
	fE = h
	fF = e + 4
	fG = d6
	fH = cg + 16
	fI = 0
	fJ = d4
	fK = f
	fL = p
	fM = g
	goto aB
co:
	hb = *(*int32)(unsafe.Add(a, uint32(cf)))
	d4 = 0
	cg = hb
	goto cp
cq:
	d5 = f
	goto cr
cs:
	d6 = d5
	goto ct
ck:
	d8 = f
	goto cl
cm:
	d9 = d8
	goto cn
ci:
	i0 = int64(*(*int32)(unsafe.Add(a, uint32(e))))
	L = e + 4
	Q = i0
	aM = 1
	goto g
ch:
	eb = (e + 7) & -8
	iZ = *(*int64)(unsafe.Add(a, uint32(eb)))
	L = eb + 8
	Q = iZ
	aM = 1
	goto g
cj:
	ea = (e + 7) & -8
	iY = *(*int64)(unsafe.Add(a, uint32(ea)))
	L = ea + 8
	Q = iY
	aM = 1
	goto g
cf:
	ed = (e + 7) & -8
	i2 = *(*int64)(unsafe.Add(a, uint32(ed)))
	cj = ed + 8
	di = i2
	goto L
cg:
	ec = (e + 7) & -8
	i1 = *(*int64)(unsafe.Add(a, uint32(ec)))
	cj = ec + 8
	di = i1
	goto L
cb:
	gy = Q
	ee = 0
	goto cc
K:
	hh = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if hh == 117 {
		goto cu
	}
	hi = int32(*(*uint8)(unsafe.Add(a, uint32(d)+13)))
	if hi != 0 {
		goto cv
	}
	if bn&1 == 0 {
		goto cw
	}
	cT = 43
	cU = aN
	cV = L
	cW = f
	cX = g
	goto v
cu:
	G = h
	H = L
	t = aN
	at = 0
	u = 0
	I = f
	v = p
	J = g
	goto f
cv:
	cT = 45
	cU = aN
	cV = L
	cW = f
	cX = g
	goto v
cw:
	if bm&1 != 0 {
		goto cx
	}
	ek = 0
cy:
	cO = ek
	cP = aN
	cQ = L
	cR = f
	cS = g
	goto F
cx:
	ek = 32
	goto cy
b7:
	i7 = int64(*(*int32)(unsafe.Add(a, uint32(e))))
	aO = e + 4
	bJ = i7
	goto y
b6:
	em = (e + 7) & -8
	i6 = *(*int64)(unsafe.Add(a, uint32(em)))
	aO = em + 8
	bJ = i6
	goto y
b8:
	el = (e + 7) & -8
	i5 = *(*int64)(unsafe.Add(a, uint32(el)))
	aO = el + 8
	bJ = i5
	goto y
J:
	cq = 0
	if aK&1 == cq {
		goto G
	}
	hn = int32(*(*uint8)(unsafe.Add(a, uint32(bo))))
	if hn == 48 {
		goto G
	}
	es = 1
	et = bo - es
	ho = 48
	*(*uint8)(unsafe.Add(a, uint32(et))) = uint8(ho)
	hp = *(*int32)(unsafe.Add(a, uint32(d)+1100))
	y = h
	z = aO
	A = hp + es
	B = et
	C = cq
	D = f
	E = p
	F = g
	goto b
b0:
	jb = int64(*(*int32)(unsafe.Add(a, uint32(e))))
	aP = e + 4
	a1 = jb
	goto x
bZ:
	ev = (e + 7) & -8
	ja = *(*int64)(unsafe.Add(a, uint32(ev)))
	aP = ev + 8
	a1 = ja
	goto x
b1:
	eu = (e + 7) & -8
	i9 = *(*int64)(unsafe.Add(a, uint32(eu)))
	aP = eu + 8
	a1 = i9
	goto x
b2:
	ew = 8642560
	goto b3
I:
	eC = 0
	if (base.B2i32(a1 == 0)|(aK^-1))&1 == 0 {
		hu = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
		eD = 2
		eE = bp - eD
		hv = 48
		*(*uint8)(unsafe.Add(a, uint32(eE))) = uint8(hv)
		*(*uint8)(unsafe.Add(a, uint32(bp-1))) = uint8(hu)
		hw = *(*int32)(unsafe.Add(a, uint32(d)+1100))
		y = h
		z = aP
		A = hw + eD
		B = eE
		C = eC
		D = f
		E = p
		F = g
		goto b
	}
	G = h
	H = aP
	t = bp
	at = eC
	u = 0
	I = f
	v = p
	J = g
	goto f
bV:
	cL = 6
	cM = 8560737
	cN = 0
	goto w
bW:
	eF = 0
	if l&3 == eF {
		ap = l
		goto n
	}
	hx = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if hx == 0 {
		goto cz
	}
	bq = l + 1
	if bq&3 == 0 {
		ap = bq
		goto n
	}
	hy = int32(*(*uint8)(unsafe.Add(a, uint32(bq))))
	if hy == 0 {
		aQ = bq
		goto o
	}
	br = l + 2
	if br&3 == 0 {
		ap = br
		goto n
	}
	hz = int32(*(*uint8)(unsafe.Add(a, uint32(br))))
	if hz == 0 {
		aQ = br
		goto o
	}
	eG = 3
	bs = l + eG
	if bs&eG == 0 {
		ap = bs
		goto n
	}
	hA = int32(*(*uint8)(unsafe.Add(a, uint32(bs))))
	if hA == 0 {
		aQ = bs
		goto o
	}
	cu = l + 4
	if cu&3 != 0 {
		aQ = cu
		goto o
	}
	ap = cu
n:
	eH = ap - 5
	eI = ap - 4
cA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eJ = 4
	eK = eH + eJ
	cv = eI + eJ
	eL = *(*int32)(unsafe.Add(a, uint32(cv)))
	eM = -2139062144
	if (16843008-eL|eL)&eM == eM {
		eH = eK
		eI = cv
		goto cA
	}
	eN = eK
	cw = cv
cB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eO = 1
	eP = eN + eO
	hB = int32(*(*uint8)(unsafe.Add(a, uint32(cw))))
	if hB != 0 {
		eN = eP
		cw = cw + eO
		goto cB
	}
	aQ = eP
o:
	eQ = aQ - l
cC:
	cL = eQ
	cM = l
	cN = eF
	goto w
cz:
	eQ = 0
	goto cC
bX:
	eT = eS - l
	goto bY
bG:
	if s != 6 {
		goto d
	}
	cx = (e + 15) & -16
	ax = *(*int64)(unsafe.Add(a, uint32(cx)))
	dl = *(*int64)(unsafe.Add(a, uint32(cx)+8))
	hC = m.G0
	N = hC - 32
	m.G0 = N
	a2 = dl & 281474976710655
	a3 = int64(uint64(dl)>>48) & 32767
	aR = base.I32_wrap_i64(a3)
	if uint32(aR-15361) <= 2045 {
		goto cD
	}
	if base.B2i32(ax|a2 == 0)|base.B2i32(a3 != 32767) == 0 {
		goto cE
	}
	if 17406 < uint32(aR) {
		goto cF
	}
	hE = base.B2i32(a3 == 0)
	if a3 == 0 {
		goto cG
	}
	cy = 15361
cH:
	cz = cy - aR
	if 112 < cz {
		goto cI
	}
	if a3 == 0 {
		goto cJ
	}
	dm = a2 | 281474976710656
cK:
	if aR != cy {
		goto cL
	}
	eU = 0
cM:
	m.StepsLeft = b - 1
	Fn6172(m, N, ax, dm, cz)
	a = m.M
	b = m.StepsLeft
	je = *(*int64)(unsafe.Add(a, uint32(N)+8))
	gF = *(*int64)(unsafe.Add(a, uint32(N)))
	bL = je<<4 | int64(uint64(gF)>>60)
	gG = base.I64_extend_i32_u(eU) | gF&1152921504606846975
	if 576460752303423489 <= uint64(gG) {
		goto cN
	}
	if gG != 576460752303423488 {
		ay = bL
		goto M
	}
	ay = bL&1 + bL
M:
	hF = base.B2i32(4503599627370495 < uint64(ay))
	if 4503599627370495 < uint64(ay) {
		goto cO
	}
	gH = ay
cP:
	a5 = gH
	a6 = base.I64_extend_i32_u(hF)
p:
	m.G0 = N + 32
	aq = cx + 16
	bc = base.F64_reinterpret_i64(dl&int64(-9223372036854775807-1) | a6<<52 | a5)
	goto bH
cD:
	bK = a2<<4 | int64(uint64(ax)>>60)
	gC = ax & 1152921504606846975
	if 576460752303423489 <= uint64(gC) {
		goto cQ
	}
	if gC != 576460752303423488 {
		a4 = bK
		goto N
	}
	a4 = bK&1 + bK
N:
	hD = base.B2i32(4503599627370495 < uint64(a4))
	if 4503599627370495 < uint64(a4) {
		goto cR
	}
	gD = a4
cS:
	a5 = gD
	a6 = base.I64_extend_i32_u(hD) + base.I64_extend_i32_u(aR-15360)
	goto p
cQ:
	a4 = bK + 1
	goto N
cR:
	gD = 0
	goto cS
cE:
	a5 = a2<<4 | int64(uint64(ax)>>60) | 2251799813685248
	a6 = 2047
	goto p
cF:
	a5 = 0
	a6 = 2047
	goto p
cG:
	cy = 15360
	goto cH
cI:
	gE = 0
	a5 = gE
	a6 = gE
	goto p
cJ:
	dm = a2
	goto cK
cL:
	m.StepsLeft = b - 1
	Fn6171(m, N+16, ax, dm, 128-cz)
	a = m.M
	b = m.StepsLeft
	jc = *(*int64)(unsafe.Add(a, uint32(N)+16))
	jd = *(*int64)(unsafe.Add(a, uint32(N)+24))
	eU = base.B2i32(jc|jd != 0)
	goto cM
cN:
	ay = bL + 1
	goto M
cO:
	gH = ay ^ 4503599627370496
	goto cP
bI:
	bE = aq
	bF = eW
	bG = 8460668
	goto i
bJ:
	bE = aq
	bF = eW
	bG = 8475189
	goto i
bK:
	hG = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	cA = hG
	aS = 10416756
	goto bL
bM:
	eY = 70
	goto bN
bO:
	eZ = f
	goto bP
bQ:
	hH = *(*int32)(unsafe.Add(a, uint32(aS)))
	hI = int32(*(*uint8)(unsafe.Add(a, uint32(hH))))
	e0 = hI
	goto bR
bS:
	cY = aq
	cZ = 45
	c0 = cB
	c1 = f
	c2 = aS
	goto u
bT:
	e1 = 32
	goto bU
bg:
	if s != 6 {
		goto d
	}
	cC = (e + 15) & -16
	az = *(*int64)(unsafe.Add(a, uint32(cC)))
	dn = *(*int64)(unsafe.Add(a, uint32(cC)+8))
	hL = m.G0
	O = hL - 32
	m.G0 = O
	a7 = dn & 281474976710655
	a8 = int64(uint64(dn)>>48) & 32767
	aT = base.I32_wrap_i64(a8)
	if uint32(aT-15361) <= 2045 {
		goto cT
	}
	if base.B2i32(az|a7 == 0)|base.B2i32(a8 != 32767) == 0 {
		goto cU
	}
	if 17406 < uint32(aT) {
		goto cV
	}
	hN = base.B2i32(a8 == 0)
	if a8 == 0 {
		goto cW
	}
	cD = 15361
cX:
	cE = cD - aT
	if 112 < cE {
		goto cY
	}
	if a8 == 0 {
		goto cZ
	}
	do = a7 | 281474976710656
c0:
	if aT != cD {
		goto c1
	}
	e2 = 0
c2:
	m.StepsLeft = b - 1
	Fn6172(m, O, az, do, cE)
	a = m.M
	b = m.StepsLeft
	jh = *(*int64)(unsafe.Add(a, uint32(O)+8))
	gL = *(*int64)(unsafe.Add(a, uint32(O)))
	bN = jh<<4 | int64(uint64(gL)>>60)
	gM = base.I64_extend_i32_u(e2) | gL&1152921504606846975
	if 576460752303423489 <= uint64(gM) {
		goto c3
	}
	if gM != 576460752303423488 {
		aA = bN
		goto O
	}
	aA = bN&1 + bN
O:
	hO = base.B2i32(4503599627370495 < uint64(aA))
	if 4503599627370495 < uint64(aA) {
		goto c4
	}
	gN = aA
c5:
	ba = gN
	bb = base.I64_extend_i32_u(hO)
q:
	m.G0 = O + 32
	ar = cC + 16
	aB = base.F64_reinterpret_i64(dn&int64(-9223372036854775807-1) | bb<<52 | ba)
	goto bh
cT:
	bM = a7<<4 | int64(uint64(az)>>60)
	gI = az & 1152921504606846975
	if 576460752303423489 <= uint64(gI) {
		goto c6
	}
	if gI != 576460752303423488 {
		a9 = bM
		goto P
	}
	a9 = bM&1 + bM
P:
	hM = base.B2i32(4503599627370495 < uint64(a9))
	if 4503599627370495 < uint64(a9) {
		goto c7
	}
	gJ = a9
c8:
	ba = gJ
	bb = base.I64_extend_i32_u(hM) + base.I64_extend_i32_u(aT-15360)
	goto q
c6:
	a9 = bM + 1
	goto P
c7:
	gJ = 0
	goto c8
cU:
	ba = a7<<4 | int64(uint64(az)>>60) | 2251799813685248
	bb = 2047
	goto q
cV:
	ba = 0
	bb = 2047
	goto q
cW:
	cD = 15360
	goto cX
cY:
	gK = 0
	ba = gK
	bb = gK
	goto q
cZ:
	do = a7
	goto c0
c1:
	m.StepsLeft = b - 1
	Fn6171(m, O+16, az, do, 128-cE)
	a = m.M
	b = m.StepsLeft
	jf = *(*int64)(unsafe.Add(a, uint32(O)+16))
	jg = *(*int64)(unsafe.Add(a, uint32(O)+24))
	e2 = base.B2i32(jf|jg != 0)
	goto c2
c3:
	aA = bN + 1
	goto O
c4:
	gN = aA ^ 4503599627370496
	goto c5
bi:
	y = h
	z = ar
	A = 3
	B = 8527406
	C = 0
	D = f
	E = p
	F = g
	goto b
bj:
	e4 = base.F64_gt(aB, float64(0))
	if e4 != 0 {
		goto c9
	}
	e5 = 8530352
da:
	if e4 != 0 {
		goto db
	}
	e6 = 4
dc:
	bE = ar
	bF = e6
	bG = e5
	goto i
c9:
	e5 = 8530353
	goto da
db:
	e6 = 3
	goto dc
bk:
	hP = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	cF = hP
	aU = 10416756
	goto bl
bm:
	e8 = e7
	goto bn
bo:
	aV = e8
	goto bp
bq:
	fa = 46
	goto br
bs:
	fb = 69
	goto bt
bu:
	bw = 0
	goto bx
by:
	fo = 32
	goto bz
bA:
	fp = 43
	goto bB
bC:
	bx = 45
	goto bD
bE:
	fs = fr
	goto bF
be:
	fv = i
	goto bf
aT:
	fz = 0
	G = by
	H = fx
	t = cK
	at = fz
	u = fz
	I = f
	v = 32
	J = g
	goto f
E:
	dd = *(*int32)(unsafe.Add(a, uint32(c)))
	if dd != 0 {
		goto dd
	}
	df = aZ
de:
	m.StepsLeft = b - 1
	Fn4634(m, c, df)
	a = m.M
	b = m.StepsLeft
	iE = m.ExcPending
	if iE != 0 {
		goto a
	}
	ge = *(*int32)(unsafe.Add(a, uint32(c)))
	iF = *(*int32)(unsafe.Add(a, uint32(ge)+12))
	gf = ge
	gg = df
	gh = iF
df:
	if aZ != 0 {
		goto dg
	}
dh:
	iG = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(iG)+12)) = gg
	q = gc
	goto aJ
aC:
	if at^1|base.B2i32(v != 48) == 0 {
		goto di
	}
	fT = bH
	c9 = t
	P = K
dj:
	au = P - fT
	aY = *(*int32)(unsafe.Add(a, uint32(c)))
	if k != 0 {
		goto dk
	}
	if aY == 0 {
		goto dl
	}
	fY = *(*int32)(unsafe.Add(a, uint32(aY)+12))
	fZ = fY + au
	iu = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(fZ) < uint32(iu) {
		db = au
		f2 = fY
		f3 = aY
		goto dm
	}
	f0 = fZ
dn:
	m.StepsLeft = b - 1
	Fn4634(m, c, f0)
	a = m.M
	b = m.StepsLeft
	iv = m.ExcPending
	if iv != 0 {
		goto a
	}
	iw = *(*int32)(unsafe.Add(a, uint32(d)+1100))
	f1 = *(*int32)(unsafe.Add(a, uint32(c)))
	ix = *(*int32)(unsafe.Add(a, uint32(f1)+12))
	db = P - iw
	f2 = ix
	f3 = f1
dm:
	if db != 0 {
		goto do
	}
dp:
	f4 = *(*int32)(unsafe.Add(a, uint32(c)))
	iy = *(*int32)(unsafe.Add(a, uint32(f4)+12))
	f5 = *(*int32)(unsafe.Add(a, uint32(d)+1100))
	*(*int32)(unsafe.Add(a, uint32(f4)+12)) = iy + (P - f5)
	aZ = f5
	gb = c9
	gc = P
	goto E
di:
	aX = *(*int32)(unsafe.Add(a, uint32(c)))
	fO = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if k != 0 {
		goto dq
	}
	if aX == 0 {
		goto dr
	}
	ii = *(*int32)(unsafe.Add(a, uint32(aX)+12))
	c5 = ii + 1
	ij = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(c5) < uint32(ij) {
		fR = aX
		c7 = c5
		goto ds
	}
	c6 = c5
dt:
	m.StepsLeft = b - 1
	Fn4634(m, c, c6)
	a = m.M
	b = m.StepsLeft
	ik = m.ExcPending
	if ik != 0 {
		goto a
	}
	il = *(*int32)(unsafe.Add(a, uint32(c)))
	fR = il
	c7 = c6
ds:
	*(*uint8)(unsafe.Add(a, uint32(fR+c7+15))) = uint8(fO)
	im = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(im)+12)) = c7
du:
	in = *(*int32)(unsafe.Add(a, uint32(d)+1100))
	c8 = 1
	fS = in - c8
	*(*int32)(unsafe.Add(a, uint32(d)+1100)) = fS
	fT = fS
	c9 = t + c8
	P = K - c8
	goto dj
dq:
	if aX != 0 {
		goto dv
	}
dw:
	m.StepsLeft = b - 1
	Fn4638(m, c, 1)
	a = m.M
	b = m.StepsLeft
	ie = m.ExcPending
	if ie != 0 {
		goto a
	}
	ig = *(*int32)(unsafe.Add(a, uint32(c)))
	ih = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fQ = ig
	c4 = ih
dx:
	*(*int32)(unsafe.Add(a, uint32(i))) = c4 + 1
	*(*uint8)(unsafe.Add(a, uint32(fQ+c4))) = uint8(fO)
	goto du
dv:
	id = *(*int32)(unsafe.Add(a, uint32(c)+8))
	fP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if 1 < uint32(id-fP) {
		fQ = aX
		c4 = fP
		goto dx
	}
	goto dw
dr:
	c6 = 1
	goto dt
dk:
	if aY != 0 {
		goto dy
	}
dz:
	m.StepsLeft = b - 1
	Fn4638(m, c, au)
	a = m.M
	b = m.StepsLeft
	ip = m.ExcPending
	if ip != 0 {
		goto a
	}
	iq = *(*int32)(unsafe.Add(a, uint32(d)+1100))
	ir = *(*int32)(unsafe.Add(a, uint32(c)))
	is = *(*int32)(unsafe.Add(a, uint32(c)+4))
	da = P - iq
	fV = is
	fW = ir
dA:
	if da != 0 {
		goto dB
	}
dC:
	it = *(*int32)(unsafe.Add(a, uint32(i)))
	fX = *(*int32)(unsafe.Add(a, uint32(d)+1100))
	*(*int32)(unsafe.Add(a, uint32(i))) = it + (P - fX)
	av = fX
	f6 = c9
	f7 = P
	goto aD
dy:
	io = *(*int32)(unsafe.Add(a, uint32(c)+8))
	fU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if uint32(au) < uint32(io-fU) {
		da = au
		fV = fU
		fW = aY
		goto dA
	}
	goto dz
dB:
	base.MemoryFill(m, fV+fW, v, da)
	goto dC
dl:
	f0 = au
	goto dn
do:
	base.MemoryFill(m, f2+f3+16, v, db)
	goto dp
aE:
	iz = *(*int32)(unsafe.Add(a, uint32(c)+8))
	f9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if uint32(av) < uint32(iz-f9) {
		ga = f8
		dc = f9
		goto aG
	}
	goto aF
aH:
	base.MemoryCopy(m, ga+dc, f6, av)
	goto aI
dd:
	gd = *(*int32)(unsafe.Add(a, uint32(dd)+12))
	de = gd + aZ
	iD = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(de) < uint32(iD) {
		gf = dd
		gg = de
		gh = gd
		goto df
	}
	df = de
	goto de
dg:
	base.MemoryCopy(m, gf+gh+16, gb, aZ)
	goto dh
aK:
	if a0 != 0 {
		goto dD
	}
dE:
	m.StepsLeft = b - 1
	Fn4638(m, c, aw)
	a = m.M
	b = m.StepsLeft
	iI = m.ExcPending
	if iI != 0 {
		goto a
	}
	iJ = *(*int32)(unsafe.Add(a, uint32(d)+1100))
	iK = *(*int32)(unsafe.Add(a, uint32(c)))
	iL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gl = iK
	dg = q - iJ
	gm = iL
dF:
	if dg != 0 {
		goto dG
	}
dH:
	iM = *(*int32)(unsafe.Add(a, uint32(i)))
	iN = *(*int32)(unsafe.Add(a, uint32(d)+1100))
	*(*int32)(unsafe.Add(a, uint32(i))) = iM + (q - iN)
	goto t
dD:
	iH = *(*int32)(unsafe.Add(a, uint32(c)+8))
	gk = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if uint32(aw) < uint32(iH-gk) {
		gl = a0
		dg = aw
		gm = gk
		goto dF
	}
	goto dE
dG:
	base.MemoryFill(m, gl+gm, v, dg)
	goto dH
aL:
	gq = aw
	goto aN
aO:
	base.MemoryFill(m, gs+gt+16, v, dh)
	goto aP
}
func Fn4983(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, dY, c, C, bt, D, dZ, E, d0, bu, d1, bv, bw, bx, d2, d3 int32
	var d4, F, d5, d6, by, G, bz, H, v, bA, bB, d7, I, d8, d9, bC int32
	var w, J, bD, bE, ea, K, x, L, bF, N, eb, O, ec, bG, ed, bH int32
	var bI, bJ, ee, ef, P, Q, bK, eg, bL, R, eh, bM, S, T, ei, U int32
	var ej, V, bN, ek, el, W, bO, bP, em, en, bQ, bR, h, s, e, d int32
	var bS, eo, bT, y, X, Y, bU, Z, ep, aa, eq, bV, er, bW, bX, bY int32
	var es, z, ab, bZ, ac, et, ad, eu, b0, ev, b1, b2, b3, ew, ex, i int32
	var b4, j, ey, f, b5, ae, ez, af, eA, b6, eB, b7, b8, b9, ca, eC int32
	var eD, eE, cb, ag, eF, ah, eG, cc, eH, cd, ce, cf, cg, eI, eJ, eK int32
	var ai, ch, aj, eL, ak, eM, ci, eN, cj, ck, cl, eO, A, al, cm, am int32
	var eP, an, eQ, cn, eR, co, cp, cq, eS, cr, cs, ct, ao, cu, ap, eT int32
	var aq, eU, cv, eV, ar, cw, cx, t, eW, as, eX, eY, eZ, e0, k, at int32
	var cy, au, e1, av, e2, cz, e3, aw, cA, cB, u, e4, ax, e5, e6, e7 int32
	var e8, cC, g, ay, l, cD, az, e9, aA, fa, cE, fb, cF, cG, cH, cI int32
	var fc, fd, fe, cJ, aB, ff, aC, fg, cK, fh, cL, cM, cN, fi, fj, cO int32
	var aD, fk, aE, fl, cP, fm, cQ, cR, cS, fn, fo, n, fp, aF, fq, aG int32
	var fr, fs, cT, aH, ft, fu, cU, aI, fv, aJ, fw, cV, fx, cW, cX, cY int32
	var fy, fz, aK, cZ, aL, fA, aM, fB, c0, fC, c1, c2, c3, fD, fE, aN int32
	var c4, aO, fF, aP, fG, c5, fH, c6, c7, c8, fI, fJ, aQ, c9, aR, fK int32
	var aS, fL, da, fM, db, dc, dd, fN, fO, aT, de, aU, fP, aV, fQ, df int32
	var fR, dg, dh, di, fS, fT, aW, dj, aX, fU, aY, fV, dk, fW, dl, dm int32
	var dn, fX, fY, o, do, aZ, fZ, a0, f0, dp, f1, dq, dr, ds, dt, f2 int32
	var f3, f4, f5, a1, f6, a2, f7, f8, du, a3, f9, ga, p, dv, a4, gb int32
	var a5, gc, dw, gd, dx, dy, dz, dA, ge, gf, gg, gh, a6, gi, a7, gj int32
	var gk, dB, a8, gl, gm, q, dC, a9, gn, ba, gp, dD, gq, dE, dF, dG int32
	var dH, gr, gs, gt, gu, bb, gv, bc, gw, gx, dI, bd, gy, gz, r, dJ int32
	var be, gA, bf, gB, dK, gC, dL, dM, dN, dO, gD, gE, gF, gG, bg, gH int32
	var bh, gI, gJ, dP, bi, gK, gL, bj, dQ, bk, gM, bl, gN, dR, gO, bm int32
	var dS, dT, bn, gP, gQ, bo, dU, gR, bp, gS, bq, gT, br, gU, gV, dV int32
	var bs, gW, gX, dW int32
	var dX float64
	B = 0
	dY = m.G0
	c = dY - 48
	m.G0 = c
	if l2 == B {
		goto i
	}
	if l3&32 == 0 {
		goto e
	}
	d4 = int32(*(*int8)(unsafe.Add(a, uint32(l1))))
	if 57 < d4 {
		goto e
	}
	F = 0
	m.StepsLeft = b - 1
	d5 = Fn4343(m, l1, l2, c+4, c+8, F, F, F)
	a = m.M
	b = m.StepsLeft
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	switch d5 - 4 {
	case 0:
		goto j
	case 1:
		goto k
	default:
	}
e:
	P = *(*int32)(unsafe.Add(a, uint32(l0)))
	if P == 0 {
		goto l
	}
	Q = *(*int32)(unsafe.Add(a, uint32(P)+12))
	bK = l2 + Q + 2
	eg = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(bK) < uint32(eg) {
		S = P
		T = Q
		goto g
	}
	bL = bK
	R = Q
m:
	m.StepsLeft = b - 1
	Fn4634(m, l0, bL)
	a = m.M
	b = m.StepsLeft
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	bM = *(*int32)(unsafe.Add(a, uint32(l0)))
	if bM != 0 {
		S = bM
		T = R
		goto g
	}
	V = 1
	bN = R
n:
	m.StepsLeft = b - 1
	Fn4634(m, l0, V)
	a = m.M
	b = m.StepsLeft
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	el = *(*int32)(unsafe.Add(a, uint32(l0)))
	W = V
	bO = el
	bP = bN
o:
	em = 34
	*(*uint8)(unsafe.Add(a, uint32(W+bO+15))) = uint8(em)
	en = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(en)+12)) = W
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	bQ = l3 & 256
	bR = l3 & 1
	h = l1
	s = l2
	e = B
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = 0
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(h+e+d))))
	eo = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bS)>>3)&28)+uint32(_consts[89])))
	if int32(uint32(eo)>>(uint(bS)%32))&1 != 0 {
		goto r
	}
	bT = 1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = e + d + bT
	y = d + bT
	if s != y {
		d = y
		goto q
	}
	X = e + y
	Y = *(*int32)(unsafe.Add(a, uint32(l0)))
	if Y != 0 {
		goto s
	}
	aa = X
t:
	m.StepsLeft = b - 1
	Fn4634(m, l0, aa)
	a = m.M
	b = m.StepsLeft
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	bV = *(*int32)(unsafe.Add(a, uint32(l0)))
	er = *(*int32)(unsafe.Add(a, uint32(bV)+12))
	bW = bV
	bX = er
	bY = aa
u:
	if X != 0 {
		goto v
	}
w:
	es = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(es)+12)) = bY
x:
	bp = *(*int32)(unsafe.Add(a, uint32(l0)))
	if bp == 0 {
		goto y
	}
	gS = *(*int32)(unsafe.Add(a, uint32(bp)+12))
	bq = gS + 1
	gT = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(bq) < uint32(gT) {
		dV = bp
		bs = bq
		goto z
	}
	br = bq
A:
	m.StepsLeft = b - 1
	Fn4634(m, l0, br)
	a = m.M
	b = m.StepsLeft
	gU = m.ExcPending
	if gU != 0 {
		goto a
	}
	gV = *(*int32)(unsafe.Add(a, uint32(l0)))
	dV = gV
	bs = br
z:
	gW = 34
	*(*uint8)(unsafe.Add(a, uint32(dV+bs+15))) = uint8(gW)
	gX = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(gX)+12)) = bs
f:
	dW = 0
B:
	m.G0 = c + 48
	m.StepsLeft = b
	return dW
i:
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	if C == 0 {
		goto C
	}
	bt = *(*int32)(unsafe.Add(a, uint32(C)+12))
	D = bt + 2
	dZ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(D) < uint32(dZ) {
		bv = bt
		bw = D
		bx = C
		goto D
	}
	E = D
E:
	m.StepsLeft = b - 1
	Fn4634(m, l0, E)
	a = m.M
	b = m.StepsLeft
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	bu = *(*int32)(unsafe.Add(a, uint32(l0)))
	d1 = *(*int32)(unsafe.Add(a, uint32(bu)+12))
	bv = d1
	bw = E
	bx = bu
D:
	d2 = 8738
	*(*uint16)(unsafe.Add(a, uint32(bv+bx)+16)) = uint16(d2)
	d3 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(d3)+12)) = bw
	goto f
C:
	E = 2
	goto E
a:
	m.StepsLeft = b
	return 0
k:
	dX = *(*float64)(unsafe.Add(a, uint32(c)+8))
	if 9218868437227405311 < uint64(base.I64_reinterpret_f64(dX)&9223372036854775807) {
		goto e
	}
	m.StepsLeft = b - 1
	Fn4984(m, l0, dX, l3)
	a = m.M
	b = m.StepsLeft
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	goto f
j:
	by = c + 47
	G = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if G < 0 {
		goto F
	}
	d9 = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(d9)
	bC = by
	w = G
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J = bC - 1
	bD = 10
	bE = base.I32_div_u_s(w, bD)
	ea = w - bE*bD | 48
	*(*uint8)(unsafe.Add(a, uint32(J))) = uint8(ea)
	if 9 < uint32(w) {
		bC = J
		w = bE
		goto G
	}
	K = J
H:
	x = by - K
	L = *(*int32)(unsafe.Add(a, uint32(l0)))
	if L != 0 {
		goto I
	}
	O = x
J:
	m.StepsLeft = b - 1
	Fn4634(m, l0, O)
	a = m.M
	b = m.StepsLeft
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	bG = *(*int32)(unsafe.Add(a, uint32(l0)))
	ed = *(*int32)(unsafe.Add(a, uint32(bG)+12))
	bH = O
	bI = bG
	bJ = ed
K:
	if x != 0 {
		goto L
	}
M:
	ee = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(ee)+12)) = bH
	goto f
F:
	bz = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(bz)
	H = c + 46
	v = bz - G
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bA = 10
	bB = base.I32_div_u_s(v, bA)
	d7 = v - bB*bA | 48
	*(*uint8)(unsafe.Add(a, uint32(H))) = uint8(d7)
	I = H - 1
	if 9 < uint32(v) {
		H = I
		v = bB
		goto N
	}
	d8 = 45
	*(*uint8)(unsafe.Add(a, uint32(I))) = uint8(d8)
	K = I
	goto H
I:
	bF = *(*int32)(unsafe.Add(a, uint32(L)+12))
	N = bF + x
	eb = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(N) < uint32(eb) {
		bH = N
		bI = L
		bJ = bF
		goto K
	}
	O = N
	goto J
L:
	base.MemoryCopy(m, bI+bJ+16, K, x)
	goto M
g:
	ei = *(*int32)(unsafe.Add(a, uint32(S)+12))
	U = ei + 1
	ej = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(U) < uint32(ej) {
		W = U
		bO = S
		bP = T
		goto o
	}
	V = U
	bN = T
	goto n
l:
	bL = l2 + 2
	R = B
	goto m
r:
	z = e + d
	if z != 0 {
		goto O
	}
	i = h
P:
	b4 = int32(*(*int8)(unsafe.Add(a, uint32(i))))
	if b4 < 0 {
		goto Q
	}
	g = b4 & 255
	switch g - 8 {
	case 0:
		goto R
	case 1:
		goto S
	case 2:
		goto T
	case 3:
		goto c
	case 4:
		goto U
	case 5:
		goto V
	default:
	}
	switch g - 34 {
	case 0:
		goto W
	case 1, 2, 3:
		goto c
	case 4:
		goto X
	case 5:
		goto Y
	default:
	}
	switch g - 60 {
	case 0:
		goto Z
	case 1:
		goto c
	case 2:
		goto aa
	default:
	}
	if g == 47 {
		goto ab
	}
	if g != 92 {
		goto c
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ay != 0 {
		goto ac
	}
	aE = 2
ad:
	m.StepsLeft = b - 1
	Fn4634(m, l0, aE)
	a = m.M
	b = m.StepsLeft
	fl = m.ExcPending
	if fl != 0 {
		goto a
	}
	cP = *(*int32)(unsafe.Add(a, uint32(l0)))
	fm = *(*int32)(unsafe.Add(a, uint32(cP)+12))
	cQ = cP
	cR = aE
	cS = fm
ae:
	fn = 23644
	*(*uint16)(unsafe.Add(a, uint32(cQ+cS)+16)) = uint16(fn)
	fo = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(fo)+12)) = cR
b:
	bo = d ^ -1 + s
	dU = i + 1
af:
	if bo == 0 {
		goto x
	}
	gR = *(*int32)(unsafe.Add(a, uint32(c)+16))
	h = dU
	s = bo
	e = gR
	goto p
s:
	bU = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	Z = bU + e + y
	ep = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(Z) < uint32(ep) {
		bW = Y
		bX = bU
		bY = Z
		goto u
	}
	aa = Z
	goto t
v:
	base.MemoryCopy(m, bW+bX+16, h, X)
	goto w
O:
	ab = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ab != 0 {
		goto ag
	}
	ad = z
ah:
	m.StepsLeft = b - 1
	Fn4634(m, l0, ad)
	a = m.M
	b = m.StepsLeft
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(l0)))
	ev = *(*int32)(unsafe.Add(a, uint32(b0)+12))
	b1 = ad
	b2 = b0
	b3 = ev
ai:
	if z != 0 {
		goto aj
	}
ak:
	ew = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(ew)+12)) = b1
	ex = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	i = h + ex
	goto P
ag:
	bZ = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	ac = e + bZ + d
	et = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(ac) < uint32(et) {
		b1 = ac
		b2 = ab
		b3 = bZ
		goto ai
	}
	ad = ac
	goto ah
aj:
	base.MemoryCopy(m, b2+b3+16, h, z)
	goto ak
Q:
	m.StepsLeft = b - 1
	j = Fn546(m, 0, i, s-d, c+16, c+8)
	a = m.M
	b = m.StepsLeft
	ey = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ey != 0 {
		goto al
	}
	if bQ != 0 {
		goto am
	}
	if uint32(j) < 65536 {
		k = j
		goto h
	}
	cr = j + 16711680
	cs = int32(uint32(cr) >> 10)
	ct = cs&10239 | 55296
	ao = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ao == 0 {
		goto an
	}
	cu = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	ap = cu + 6
	eT = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(ap) < uint32(eT) {
		ar = ao
		cw = ap
		cx = cu
		goto ao
	}
	aq = ap
ap:
	m.StepsLeft = b - 1
	Fn4634(m, l0, aq)
	a = m.M
	b = m.StepsLeft
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
	cv = *(*int32)(unsafe.Add(a, uint32(l0)))
	eV = *(*int32)(unsafe.Add(a, uint32(cv)+12))
	ar = cv
	cw = aq
	cx = eV
ao:
	*(*int32)(unsafe.Add(a, uint32(ar)+12)) = cw
	t = ar + cx
	eW = 30044
	*(*uint16)(unsafe.Add(a, uint32(t)+16)) = uint16(eW)
	as = 15
	eX = int32(*(*uint8)(unsafe.Add(a, uint32(cs&as)+uint32(_consts[90]))))
	*(*uint8)(unsafe.Add(a, uint32(t)+21)) = uint8(eX)
	eY = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ct)>>12))+uint32(_consts[90]))))
	*(*uint8)(unsafe.Add(a, uint32(t)+18)) = uint8(eY)
	eZ = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(cr)>>14)&as)+uint32(_consts[90]))))
	*(*uint8)(unsafe.Add(a, uint32(t)+20)) = uint8(eZ)
	e0 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ct)>>8)&as)+uint32(_consts[90]))))
	*(*uint8)(unsafe.Add(a, uint32(t)+19)) = uint8(e0)
	k = j&1023 | 56320
h:
	at = *(*int32)(unsafe.Add(a, uint32(l0)))
	if at == 0 {
		goto aq
	}
	cy = *(*int32)(unsafe.Add(a, uint32(at)+12))
	au = cy + 6
	e1 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(au) < uint32(e1) {
		aw = at
		cA = au
		cB = cy
		goto ar
	}
	av = au
as:
	m.StepsLeft = b - 1
	Fn4634(m, l0, av)
	a = m.M
	b = m.StepsLeft
	e2 = m.ExcPending
	if e2 != 0 {
		goto a
	}
	cz = *(*int32)(unsafe.Add(a, uint32(l0)))
	e3 = *(*int32)(unsafe.Add(a, uint32(cz)+12))
	aw = cz
	cA = av
	cB = e3
ar:
	*(*int32)(unsafe.Add(a, uint32(aw)+12)) = cA
	u = aw + cB
	e4 = 30044
	*(*uint16)(unsafe.Add(a, uint32(u)+16)) = uint16(e4)
	ax = 15
	e5 = int32(*(*uint8)(unsafe.Add(a, uint32(k&ax)+uint32(_consts[90]))))
	*(*uint8)(unsafe.Add(a, uint32(u)+21)) = uint8(e5)
	e6 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(k)>>12))+uint32(_consts[90]))))
	*(*uint8)(unsafe.Add(a, uint32(u)+18)) = uint8(e6)
	e7 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(k)>>4)&ax)+uint32(_consts[90]))))
	*(*uint8)(unsafe.Add(a, uint32(u)+20)) = uint8(e7)
	e8 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(k)>>8)&ax)+uint32(_consts[90]))))
	*(*uint8)(unsafe.Add(a, uint32(u)+19)) = uint8(e8)
d:
	cC = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	bo = s - cC - d
	dU = i + cC
	goto af
al:
	if l3&1048576 != 0 {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	if l3&2097152 != 0 {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = bP
	*(*int32)(unsafe.Add(a, uint32(l4)+8)) = 5
	if l3&512 != 0 {
		goto au
	}
av:
	dW = -1
	goto B
at:
	if bQ != 0 {
		goto aw
	}
	if f == 0 {
		goto ax
	}
	cb = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ag = cb + 6
	eF = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(ag) < uint32(eF) {
		cd = f
		ce = ag
		cf = cb
		goto ay
	}
	ah = ag
az:
	m.StepsLeft = b - 1
	Fn4634(m, l0, ah)
	a = m.M
	b = m.StepsLeft
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	cc = *(*int32)(unsafe.Add(a, uint32(l0)))
	eH = *(*int32)(unsafe.Add(a, uint32(cc)+12))
	cd = cc
	ce = ah
	cf = eH
ay:
	cg = cd + cf
	eI = int32(*(*uint16)(unsafe.Add(a, _consts[91])))
	*(*uint16)(unsafe.Add(a, uint32(cg)+20)) = uint16(eI)
	eJ = *(*int32)(unsafe.Add(a, _consts[92]))
	*(*int32)(unsafe.Add(a, uint32(cg)+16)) = eJ
	eK = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(eK)+12)) = ce
	goto d
aw:
	if f == 0 {
		goto aA
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ae = b5 + 3
	ez = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(ae) < uint32(ez) {
		b7 = f
		b8 = ae
		b9 = b5
		goto aB
	}
	af = ae
aC:
	m.StepsLeft = b - 1
	Fn4634(m, l0, af)
	a = m.M
	b = m.StepsLeft
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(l0)))
	eB = *(*int32)(unsafe.Add(a, uint32(b6)+12))
	b7 = b6
	b8 = af
	b9 = eB
aB:
	ca = b7 + b9
	eC = int32(*(*uint8)(unsafe.Add(a, _consts[93])))
	*(*uint8)(unsafe.Add(a, uint32(ca)+18)) = uint8(eC)
	eD = int32(*(*uint16)(unsafe.Add(a, _consts[94])))
	*(*uint16)(unsafe.Add(a, uint32(ca)+16)) = uint16(eD)
	eE = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(eE)+12)) = b8
	goto d
aA:
	af = 3
	goto aC
ax:
	ah = 6
	goto az
au:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ai == 0 {
		goto aD
	}
	ch = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	aj = ch + 4
	eL = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(aj) < uint32(eL) {
		cj = ch
		ck = aj
		cl = ai
		goto aE
	}
	ak = aj
aF:
	m.StepsLeft = b - 1
	Fn4634(m, l0, ak)
	a = m.M
	b = m.StepsLeft
	eM = m.ExcPending
	if eM != 0 {
		goto a
	}
	ci = *(*int32)(unsafe.Add(a, uint32(l0)))
	eN = *(*int32)(unsafe.Add(a, uint32(ci)+12))
	cj = eN
	ck = ak
	cl = ci
aE:
	*(*int32)(unsafe.Add(a, uint32(cj+cl)+16)) = 1819047278
	eO = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(eO)+12)) = ck
	goto av
aD:
	ak = 4
	goto aF
am:
	if base.B2i32(l3&2048 == 0)&base.B2i32(4294967293 < uint32(j-8234)) != 0 {
		k = j
		goto h
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+16))
	al = *(*int32)(unsafe.Add(a, uint32(l0)))
	if al != 0 {
		goto aG
	}
	an = A
aH:
	m.StepsLeft = b - 1
	Fn4634(m, l0, an)
	a = m.M
	b = m.StepsLeft
	eQ = m.ExcPending
	if eQ != 0 {
		goto a
	}
	cn = *(*int32)(unsafe.Add(a, uint32(l0)))
	eR = *(*int32)(unsafe.Add(a, uint32(cn)+12))
	co = an
	cp = cn
	cq = eR
aI:
	if A != 0 {
		goto aJ
	}
aK:
	eS = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(eS)+12)) = co
	goto d
aG:
	cm = *(*int32)(unsafe.Add(a, uint32(al)+12))
	am = cm + A
	eP = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(am) < uint32(eP) {
		co = am
		cp = al
		cq = cm
		goto aI
	}
	an = am
	goto aH
aJ:
	base.MemoryCopy(m, cp+cq+16, i, A)
	goto aK
an:
	aq = 6
	goto ap
aq:
	av = 6
	goto as
c:
	bj = *(*int32)(unsafe.Add(a, uint32(l0)))
	if bj == 0 {
		goto aL
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(bj)+12))
	bk = dQ + 6
	gM = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(bk) < uint32(gM) {
		bm = bj
		dS = bk
		dT = dQ
		goto aM
	}
	bl = bk
aN:
	m.StepsLeft = b - 1
	Fn4634(m, l0, bl)
	a = m.M
	b = m.StepsLeft
	gN = m.ExcPending
	if gN != 0 {
		goto a
	}
	dR = *(*int32)(unsafe.Add(a, uint32(l0)))
	gO = *(*int32)(unsafe.Add(a, uint32(dR)+12))
	bm = dR
	dS = bl
	dT = gO
aM:
	*(*int32)(unsafe.Add(a, uint32(bm)+12)) = dS
	bn = bm + dT
	*(*int32)(unsafe.Add(a, uint32(bn)+16)) = 808482140
	gP = int32(*(*uint8)(unsafe.Add(a, uint32(g&15)+uint32(_consts[90]))))
	*(*uint8)(unsafe.Add(a, uint32(bn)+21)) = uint8(gP)
	gQ = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(g)>>4))+uint32(_consts[90]))))
	*(*uint8)(unsafe.Add(a, uint32(bn)+20)) = uint8(gQ)
	goto b
Y:
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	if l3&4 != 0 {
		goto aO
	}
	if r == 0 {
		goto aP
	}
	gG = *(*int32)(unsafe.Add(a, uint32(r)+12))
	bg = gG + 1
	gH = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(bg) < uint32(gH) {
		dP = r
		bi = bg
		goto aQ
	}
	bh = bg
aR:
	m.StepsLeft = b - 1
	Fn4634(m, l0, bh)
	a = m.M
	b = m.StepsLeft
	gI = m.ExcPending
	if gI != 0 {
		goto a
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(l0)))
	dP = gJ
	bi = bh
aQ:
	gK = 39
	*(*uint8)(unsafe.Add(a, uint32(dP+bi+15))) = uint8(gK)
	gL = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(gL)+12)) = bi
	goto b
X:
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	if l3&2 != 0 {
		goto aS
	}
	if q == 0 {
		goto aT
	}
	gu = *(*int32)(unsafe.Add(a, uint32(q)+12))
	bb = gu + 1
	gv = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(bb) < uint32(gv) {
		dI = q
		bd = bb
		goto aU
	}
	bc = bb
aV:
	m.StepsLeft = b - 1
	Fn4634(m, l0, bc)
	a = m.M
	b = m.StepsLeft
	gw = m.ExcPending
	if gw != 0 {
		goto a
	}
	gx = *(*int32)(unsafe.Add(a, uint32(l0)))
	dI = gx
	bd = bc
aU:
	gy = 38
	*(*uint8)(unsafe.Add(a, uint32(dI+bd+15))) = uint8(gy)
	gz = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(gz)+12)) = bd
	goto b
aa:
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	if bR != 0 {
		goto aW
	}
	if p == 0 {
		goto aX
	}
	gh = *(*int32)(unsafe.Add(a, uint32(p)+12))
	a6 = gh + 1
	gi = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(a6) < uint32(gi) {
		dB = p
		a8 = a6
		goto aY
	}
	a7 = a6
aZ:
	m.StepsLeft = b - 1
	Fn4634(m, l0, a7)
	a = m.M
	b = m.StepsLeft
	gj = m.ExcPending
	if gj != 0 {
		goto a
	}
	gk = *(*int32)(unsafe.Add(a, uint32(l0)))
	dB = gk
	a8 = a7
aY:
	gl = 62
	*(*uint8)(unsafe.Add(a, uint32(dB+a8+15))) = uint8(gl)
	gm = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(gm)+12)) = a8
	goto b
Z:
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	if bR != 0 {
		goto a0
	}
	if o == 0 {
		goto a1
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(o)+12))
	a1 = f5 + 1
	f6 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(a1) < uint32(f6) {
		du = o
		a3 = a1
		goto a2
	}
	a2 = a1
a3:
	m.StepsLeft = b - 1
	Fn4634(m, l0, a2)
	a = m.M
	b = m.StepsLeft
	f7 = m.ExcPending
	if f7 != 0 {
		goto a
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(l0)))
	du = f8
	a3 = a2
a2:
	f9 = 60
	*(*uint8)(unsafe.Add(a, uint32(du+a3+15))) = uint8(f9)
	ga = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(ga)+12)) = a3
	goto b
S:
	aW = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aW == 0 {
		goto a4
	}
	dj = *(*int32)(unsafe.Add(a, uint32(aW)+12))
	aX = dj + 2
	fU = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(aX) < uint32(fU) {
		dl = aW
		dm = aX
		dn = dj
		goto a5
	}
	aY = aX
a6:
	m.StepsLeft = b - 1
	Fn4634(m, l0, aY)
	a = m.M
	b = m.StepsLeft
	fV = m.ExcPending
	if fV != 0 {
		goto a
	}
	dk = *(*int32)(unsafe.Add(a, uint32(l0)))
	fW = *(*int32)(unsafe.Add(a, uint32(dk)+12))
	dl = dk
	dm = aY
	dn = fW
a5:
	fX = 29788
	*(*uint16)(unsafe.Add(a, uint32(dl+dn)+16)) = uint16(fX)
	fY = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(fY)+12)) = dm
	goto b
V:
	aT = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aT == 0 {
		goto a7
	}
	de = *(*int32)(unsafe.Add(a, uint32(aT)+12))
	aU = de + 2
	fP = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(aU) < uint32(fP) {
		dg = aT
		dh = aU
		di = de
		goto a8
	}
	aV = aU
a9:
	m.StepsLeft = b - 1
	Fn4634(m, l0, aV)
	a = m.M
	b = m.StepsLeft
	fQ = m.ExcPending
	if fQ != 0 {
		goto a
	}
	df = *(*int32)(unsafe.Add(a, uint32(l0)))
	fR = *(*int32)(unsafe.Add(a, uint32(df)+12))
	dg = df
	dh = aV
	di = fR
a8:
	fS = 29276
	*(*uint16)(unsafe.Add(a, uint32(dg+di)+16)) = uint16(fS)
	fT = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(fT)+12)) = dh
	goto b
T:
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aQ == 0 {
		goto ba
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(aQ)+12))
	aR = c9 + 2
	fK = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(aR) < uint32(fK) {
		db = aQ
		dc = aR
		dd = c9
		goto bb
	}
	aS = aR
bc:
	m.StepsLeft = b - 1
	Fn4634(m, l0, aS)
	a = m.M
	b = m.StepsLeft
	fL = m.ExcPending
	if fL != 0 {
		goto a
	}
	da = *(*int32)(unsafe.Add(a, uint32(l0)))
	fM = *(*int32)(unsafe.Add(a, uint32(da)+12))
	db = da
	dc = aS
	dd = fM
bb:
	fN = 28252
	*(*uint16)(unsafe.Add(a, uint32(db+dd)+16)) = uint16(fN)
	fO = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(fO)+12)) = dc
	goto b
U:
	aN = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aN == 0 {
		goto bd
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(aN)+12))
	aO = c4 + 2
	fF = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(aO) < uint32(fF) {
		c6 = aN
		c7 = aO
		c8 = c4
		goto be
	}
	aP = aO
bf:
	m.StepsLeft = b - 1
	Fn4634(m, l0, aP)
	a = m.M
	b = m.StepsLeft
	fG = m.ExcPending
	if fG != 0 {
		goto a
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(l0)))
	fH = *(*int32)(unsafe.Add(a, uint32(c5)+12))
	c6 = c5
	c7 = aP
	c8 = fH
be:
	fI = 26204
	*(*uint16)(unsafe.Add(a, uint32(c6+c8)+16)) = uint16(fI)
	fJ = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(fJ)+12)) = c7
	goto b
R:
	aK = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aK == 0 {
		goto bg
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	aL = cZ + 2
	fA = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(aL) < uint32(fA) {
		c1 = aK
		c2 = aL
		c3 = cZ
		goto bh
	}
	aM = aL
bi:
	m.StepsLeft = b - 1
	Fn4634(m, l0, aM)
	a = m.M
	b = m.StepsLeft
	fB = m.ExcPending
	if fB != 0 {
		goto a
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(l0)))
	fC = *(*int32)(unsafe.Add(a, uint32(c0)+12))
	c1 = c0
	c2 = aM
	c3 = fC
bh:
	fD = 25180
	*(*uint16)(unsafe.Add(a, uint32(c1+c3)+16)) = uint16(fD)
	fE = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(fE)+12)) = c2
	goto b
ab:
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	if l3&64 != 0 {
		goto bj
	}
	if n == 0 {
		goto bk
	}
	cU = *(*int32)(unsafe.Add(a, uint32(n)+12))
	aI = cU + 2
	fv = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(aI) < uint32(fv) {
		cW = n
		cX = aI
		cY = cU
		goto bl
	}
	aJ = aI
bm:
	m.StepsLeft = b - 1
	Fn4634(m, l0, aJ)
	a = m.M
	b = m.StepsLeft
	fw = m.ExcPending
	if fw != 0 {
		goto a
	}
	cV = *(*int32)(unsafe.Add(a, uint32(l0)))
	fx = *(*int32)(unsafe.Add(a, uint32(cV)+12))
	cW = cV
	cX = aJ
	cY = fx
bl:
	fy = 12124
	*(*uint16)(unsafe.Add(a, uint32(cW+cY)+16)) = uint16(fy)
	fz = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(fz)+12)) = cX
	goto b
ac:
	cO = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	aD = cO + 2
	fk = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(aD) < uint32(fk) {
		cQ = ay
		cR = aD
		cS = cO
		goto ae
	}
	aE = aD
	goto ad
W:
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	if l3&8 != 0 {
		goto bn
	}
	if l == 0 {
		goto bo
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aB = cJ + 2
	ff = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(aB) < uint32(ff) {
		cL = l
		cM = aB
		cN = cJ
		goto bp
	}
	aC = aB
bq:
	m.StepsLeft = b - 1
	Fn4634(m, l0, aC)
	a = m.M
	b = m.StepsLeft
	fg = m.ExcPending
	if fg != 0 {
		goto a
	}
	cK = *(*int32)(unsafe.Add(a, uint32(l0)))
	fh = *(*int32)(unsafe.Add(a, uint32(cK)+12))
	cL = cK
	cM = aC
	cN = fh
bp:
	fi = 8796
	*(*uint16)(unsafe.Add(a, uint32(cL+cN)+16)) = uint16(fi)
	fj = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(fj)+12)) = cM
	goto b
bn:
	if l == 0 {
		goto br
	}
	cD = *(*int32)(unsafe.Add(a, uint32(l)+12))
	az = cD + 6
	e9 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(az) < uint32(e9) {
		cF = l
		cG = az
		cH = cD
		goto bs
	}
	aA = az
bt:
	m.StepsLeft = b - 1
	Fn4634(m, l0, aA)
	a = m.M
	b = m.StepsLeft
	fa = m.ExcPending
	if fa != 0 {
		goto a
	}
	cE = *(*int32)(unsafe.Add(a, uint32(l0)))
	fb = *(*int32)(unsafe.Add(a, uint32(cE)+12))
	cF = cE
	cG = aA
	cH = fb
bs:
	cI = cF + cH
	fc = int32(*(*uint16)(unsafe.Add(a, _consts[95])))
	*(*uint16)(unsafe.Add(a, uint32(cI)+20)) = uint16(fc)
	fd = *(*int32)(unsafe.Add(a, _consts[96]))
	*(*int32)(unsafe.Add(a, uint32(cI)+16)) = fd
	fe = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(fe)+12)) = cG
	goto b
br:
	aA = 6
	goto bt
bo:
	aC = 2
	goto bq
bj:
	if n == 0 {
		goto bu
	}
	fp = *(*int32)(unsafe.Add(a, uint32(n)+12))
	aF = fp + 1
	fq = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(aF) < uint32(fq) {
		cT = n
		aH = aF
		goto bv
	}
	aG = aF
bw:
	m.StepsLeft = b - 1
	Fn4634(m, l0, aG)
	a = m.M
	b = m.StepsLeft
	fr = m.ExcPending
	if fr != 0 {
		goto a
	}
	fs = *(*int32)(unsafe.Add(a, uint32(l0)))
	cT = fs
	aH = aG
bv:
	ft = 47
	*(*uint8)(unsafe.Add(a, uint32(cT+aH+15))) = uint8(ft)
	fu = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(fu)+12)) = aH
	goto b
bu:
	aG = 1
	goto bw
bk:
	aJ = 2
	goto bm
bg:
	aM = 2
	goto bi
bd:
	aP = 2
	goto bf
ba:
	aS = 2
	goto bc
a7:
	aV = 2
	goto a9
a4:
	aY = 2
	goto a6
a0:
	if o == 0 {
		goto bx
	}
	do = *(*int32)(unsafe.Add(a, uint32(o)+12))
	aZ = do + 6
	fZ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(aZ) < uint32(fZ) {
		dq = o
		dr = aZ
		ds = do
		goto by
	}
	a0 = aZ
bz:
	m.StepsLeft = b - 1
	Fn4634(m, l0, a0)
	a = m.M
	b = m.StepsLeft
	f0 = m.ExcPending
	if f0 != 0 {
		goto a
	}
	dp = *(*int32)(unsafe.Add(a, uint32(l0)))
	f1 = *(*int32)(unsafe.Add(a, uint32(dp)+12))
	dq = dp
	dr = a0
	ds = f1
by:
	dt = dq + ds
	f2 = int32(*(*uint16)(unsafe.Add(a, _consts[97])))
	*(*uint16)(unsafe.Add(a, uint32(dt)+20)) = uint16(f2)
	f3 = *(*int32)(unsafe.Add(a, _consts[98]))
	*(*int32)(unsafe.Add(a, uint32(dt)+16)) = f3
	f4 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(f4)+12)) = dr
	goto b
bx:
	a0 = 6
	goto bz
a1:
	a2 = 1
	goto a3
aW:
	if p == 0 {
		goto bA
	}
	dv = *(*int32)(unsafe.Add(a, uint32(p)+12))
	a4 = dv + 6
	gb = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(a4) < uint32(gb) {
		dx = p
		dy = a4
		dz = dv
		goto bB
	}
	a5 = a4
bC:
	m.StepsLeft = b - 1
	Fn4634(m, l0, a5)
	a = m.M
	b = m.StepsLeft
	gc = m.ExcPending
	if gc != 0 {
		goto a
	}
	dw = *(*int32)(unsafe.Add(a, uint32(l0)))
	gd = *(*int32)(unsafe.Add(a, uint32(dw)+12))
	dx = dw
	dy = a5
	dz = gd
bB:
	dA = dx + dz
	ge = int32(*(*uint16)(unsafe.Add(a, _consts[99])))
	*(*uint16)(unsafe.Add(a, uint32(dA)+20)) = uint16(ge)
	gf = *(*int32)(unsafe.Add(a, _consts[100]))
	*(*int32)(unsafe.Add(a, uint32(dA)+16)) = gf
	gg = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(gg)+12)) = dy
	goto b
bA:
	a5 = 6
	goto bC
aX:
	a7 = 1
	goto aZ
aS:
	if q == 0 {
		goto bD
	}
	dC = *(*int32)(unsafe.Add(a, uint32(q)+12))
	a9 = dC + 6
	gn = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(a9) < uint32(gn) {
		dE = q
		dF = a9
		dG = dC
		goto bE
	}
	ba = a9
bF:
	m.StepsLeft = b - 1
	Fn4634(m, l0, ba)
	a = m.M
	b = m.StepsLeft
	gp = m.ExcPending
	if gp != 0 {
		goto a
	}
	dD = *(*int32)(unsafe.Add(a, uint32(l0)))
	gq = *(*int32)(unsafe.Add(a, uint32(dD)+12))
	dE = dD
	dF = ba
	dG = gq
bE:
	dH = dE + dG
	gr = int32(*(*uint16)(unsafe.Add(a, _consts[101])))
	*(*uint16)(unsafe.Add(a, uint32(dH)+20)) = uint16(gr)
	gs = *(*int32)(unsafe.Add(a, _consts[102]))
	*(*int32)(unsafe.Add(a, uint32(dH)+16)) = gs
	gt = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(gt)+12)) = dF
	goto b
bD:
	ba = 6
	goto bF
aT:
	bc = 1
	goto aV
aO:
	if r == 0 {
		goto bG
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(r)+12))
	be = dJ + 6
	gA = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(be) < uint32(gA) {
		dL = r
		dM = be
		dN = dJ
		goto bH
	}
	bf = be
bI:
	m.StepsLeft = b - 1
	Fn4634(m, l0, bf)
	a = m.M
	b = m.StepsLeft
	gB = m.ExcPending
	if gB != 0 {
		goto a
	}
	dK = *(*int32)(unsafe.Add(a, uint32(l0)))
	gC = *(*int32)(unsafe.Add(a, uint32(dK)+12))
	dL = dK
	dM = bf
	dN = gC
bH:
	dO = dL + dN
	gD = int32(*(*uint16)(unsafe.Add(a, _consts[103])))
	*(*uint16)(unsafe.Add(a, uint32(dO)+20)) = uint16(gD)
	gE = *(*int32)(unsafe.Add(a, _consts[104]))
	*(*int32)(unsafe.Add(a, uint32(dO)+16)) = gE
	gF = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(gF)+12)) = dM
	goto b
bG:
	bf = 6
	goto bI
aP:
	bh = 1
	goto aR
aL:
	bl = 6
	goto aN
y:
	br = 1
	goto A
}
func Fn5266(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var dn, b, do, dp, dq, e, bd, dr, ds, be, dt, du, bf, P, bg, Q int32
	var dv, R, dw, bh, dx, S, bi, bj, bk, dy, dz, bl, T, bm, U, dA int32
	var V, dB, bn, dC, W, bo, bp, bq, dD, br, dE, dF, bs, dG, bt, X int32
	var bu, Y, dH, Z, dI, bv, dJ, bw, bx, aa, ab, dK, k, by, dL, d int32
	var dM, bz, ac, dN, ad, dO, bA, dP, bB, bC, bD, bE, ae, dQ, af, dR int32
	var bF, dS, bG, bH, bI, bJ, dT, bK, ag, dU, ah, dV, bL, dW, bM, bN int32
	var bO, bP, ai, dX, aj, dY, bQ, dZ, bR, bS, bT, bU, d0, d1, A, d2 int32
	var bV, d3, bW, d4, ak, bX, al, d5, am, d6, bY, d7, bZ, b0, b1, d8 int32
	var d9, b2, ea, eb, B, an, ec, ed, h, ee, ef, eg, ao, ap, b3, aq int32
	var eh, ar, ei, b4, ej, as, b5, b6, b7, ek, el, b8, at, b9, au, em int32
	var av, en, ca, eo, cb, cc, cd, ep, eq, aw, ax, er, es, ce, cf, et int32
	var ay, eu, az, cg, aA, ev, aB, ew, ch, ex, ci, cj, ck, ey, cl, cm int32
	var cn, co, ez, eA, cp, cq, cr, eB, eC, cs, C, eD, aC, ct, aD, eE int32
	var aE, eF, cu, eG, eH, D, cv, E, F, cw, eI, G, aF, eJ, eK, cx int32
	var eL, cy, cz, cA, eM, eN, cB, q, eO, eP, cC, eQ, cD, eR, eS, H int32
	var l, aG, eT, eU, aH, eV, eW, eX, aI, cE, eY, aJ, r, aK, cF, aL int32
	var eZ, aM, e0, cG, e1, cH, cI, cJ, cK, e2, e3, s, e4, e5, cL, e6 int32
	var cM, e7, e8, I, n, aN, e9, aO, fa, fb, aP, cN, aQ, fc, aR, fd int32
	var cO, fe, aS, cP, cQ, aT, ff, cR, fg, J, cS, fh, t, fi, cT, fj int32
	var fk, u, f, aU, fl, K, fm, cU, cV, cW, cX, aV, cY, aW, v, w int32
	var aX, fn, fo, cZ, c0, c1, L, N, fp, fq, fr, c2, o, fs, c3, c4 int32
	var c5, aY, aZ, a0, a1, ft, fu, c6, c7, a2, a3, fv, a4, fw, a5, fx int32
	var fy, a6, c8, fz, fA, fB, j, c9, fC, a7, x, a8, da, a9, fD, ba int32
	var fE, db, fF, dc, dd, de, df, fG, fH, y, fI, fJ, dg, fK, fL, fM int32
	var dh, fN, fO, bb, fP, fQ, g, i, fR, fS, fT, z, fU, fV, p, fW int32
	var di, dj, dk, dl, fX, fY, bc, fZ, O, f0, dm int32
	var f1, f2, f3, f4, f5, f6, f7, f8 int64
	dn = m.G0
	b = dn - 336
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = 0
	do = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if do != 0 {
		goto u
	}
	dq = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e = *(*int32)(unsafe.Add(a, uint32(dq-16)))
	if e == 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = 8581403
	m.StepsLeft = c - 1
	Fn4637(m, b+320, 8569879, b+304)
	a = m.M
	c = m.StepsLeft
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(e)+76)))
	if bf == 1 {
		goto w
	}
	bl = bf
x:
	if bl&255 == 2 {
		goto y
	}
z:
	br = *(*int32)(unsafe.Add(a, uint32(e)+48))
	dE = *(*int32)(unsafe.Add(a, uint32(e)+84))
	dF = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = dF
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = dE
	if br != 0 {
		goto A
	}
	bs = 8534718
B:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = bs
	m.StepsLeft = c - 1
	Fn4637(m, b+320, 8572382, b+288)
	a = m.M
	c = m.StepsLeft
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	bt = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if bt != 0 {
		goto C
	}
D:
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = 0
	b2 = *(*int32)(unsafe.Add(a, _consts[105]))
	ea = *(*int32)(unsafe.Add(a, uint32(b2)+20))
	eb = *(*int32)(unsafe.Add(a, uint32(b2)+16))
	B = eb
	an = ea * 24
E:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if an != 0 {
		goto F
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+328))
	if C == 0 {
		goto c
	}
	eD = *(*int32)(unsafe.Add(a, uint32(C)+12))
	if eD != 0 {
		goto G
	}
	q = C
H:
	eO = int32(*(*uint8)(unsafe.Add(a, uint32(q)+4)))
	if eO&64 != 0 {
		goto c
	}
	eP = *(*int32)(unsafe.Add(a, uint32(q)))
	cC = eP - 1
	*(*int32)(unsafe.Add(a, uint32(q))) = cC
	if cC != 0 {
		goto c
	}
	m.StepsLeft = c - 1
	Fn4610(m, q)
	a = m.M
	c = m.StepsLeft
	eQ = m.ExcPending
	if eQ != 0 {
		goto a
	}
c:
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = 0
	cD = *(*int32)(unsafe.Add(a, _consts[106]))
	eR = *(*int32)(unsafe.Add(a, uint32(cD)+20))
	eS = *(*int32)(unsafe.Add(a, uint32(cD)+16))
	H = eS
	l = 0
	aG = eR * 24
I:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if aG != 0 {
		goto J
	}
	if l != 0 {
		goto K
	}
L:
	s = *(*int32)(unsafe.Add(a, uint32(b)+328))
	if s == 0 {
		goto d
	}
	e4 = int32(*(*uint8)(unsafe.Add(a, uint32(s)+4)))
	if e4&64 != 0 {
		goto d
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(s)))
	cL = e5 - 1
	*(*int32)(unsafe.Add(a, uint32(s))) = cL
	if cL != 0 {
		goto d
	}
	m.StepsLeft = c - 1
	Fn4610(m, s)
	a = m.M
	c = m.StepsLeft
	e6 = m.ExcPending
	if e6 != 0 {
		goto a
	}
d:
	cM = *(*int32)(unsafe.Add(a, _consts[107]))
	e7 = *(*int32)(unsafe.Add(a, uint32(cM)+20))
	e8 = *(*int32)(unsafe.Add(a, uint32(cM)+16))
	I = e8
	n = 1
	aN = e7 * 24
M:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if aN != 0 {
		goto N
	}
	if n == 0 {
		goto O
	}
P:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 8581403
	m.StepsLeft = c - 1
	t = Fn4528(m, 0, 8570552, b+48)
	a = m.M
	c = m.StepsLeft
	fi = m.ExcPending
	if fi != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = 0
	cT = *(*int32)(unsafe.Add(a, _consts[108]))
	fj = *(*int32)(unsafe.Add(a, uint32(cT)+20))
	fk = *(*int32)(unsafe.Add(a, uint32(cT)+16))
	u = fk
	f = 0
	aU = fj * 24
Q:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if aU != 0 {
		goto R
	}
	if f != 0 {
		goto S
	}
T:
	y = *(*int32)(unsafe.Add(a, uint32(b)+328))
	if y != 0 {
		goto U
	}
V:
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = 0
	fL = int32(*(*uint8)(unsafe.Add(a, uint32(t)+4)))
	if fL&64 != 0 {
		goto i
	}
	fM = *(*int32)(unsafe.Add(a, uint32(t)))
	dh = fM - 1
	*(*int32)(unsafe.Add(a, uint32(t))) = dh
	if dh != 0 {
		goto i
	}
	m.StepsLeft = c - 1
	Fn4610(m, t)
	a = m.M
	c = m.StepsLeft
	fN = m.ExcPending
	if fN != 0 {
		goto a
	}
i:
	*(*int32)(unsafe.Add(a, uint32(b))) = 8581403
	m.StepsLeft = c - 1
	Fn4637(m, b+320, 8570580, b)
	a = m.M
	c = m.StepsLeft
	fO = m.ExcPending
	if fO != 0 {
		goto a
	}
	bb = *(*int32)(unsafe.Add(a, uint32(b)+320))
	if bb != 0 {
		goto W
	}
	fZ = *(*int32)(unsafe.Add(a, _consts[11]))
	O = fZ
j:
	*(*int32)(unsafe.Add(a, uint32(l1))) = O
	f0 = *(*int32)(unsafe.Add(a, uint32(O)+4))
	if f0&64 != 0 {
		goto X
	}
	dm = 262
Y:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = dm
e:
	m.G0 = b + 336
	m.StepsLeft = c
	return
u:
	m.StepsLeft = c - 1
	Fn2805(m)
	a = m.M
	c = m.StepsLeft
	dp = m.ExcPending
	if dp == 0 {
		goto e
	}
a:
	m.StepsLeft = c
	return
v:
	bd = *(*int32)(unsafe.Add(a, _consts[85]))
	if bd != 0 {
		goto Z
	}
aa:
	be = 0
	m.StepsLeft = c - 1
	Fn4551(m, be, 8408976, be)
	a = m.M
	c = m.StepsLeft
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	goto e
Z:
	dr = *(*int32)(unsafe.Add(a, uint32(bd)+16))
	ds = *(*int32)(unsafe.Add(a, _consts[109]))
	if dr == ds {
		goto e
	}
	goto aa
w:
	P = *(*int32)(unsafe.Add(a, uint32(b)+320))
	if P == 0 {
		goto ab
	}
	bg = *(*int32)(unsafe.Add(a, uint32(P)+12))
	Q = bg + 12
	dv = *(*int32)(unsafe.Add(a, uint32(b)+324))
	if uint32(Q) < uint32(dv) {
		S = P
		bi = bg
		bj = Q
		goto ac
	}
	R = Q
ad:
	m.StepsLeft = c - 1
	Fn4634(m, b+320, R)
	a = m.M
	c = m.StepsLeft
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	bh = *(*int32)(unsafe.Add(a, uint32(b)+320))
	dx = *(*int32)(unsafe.Add(a, uint32(bh)+12))
	S = bh
	bi = dx
	bj = R
ac:
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = bj
	bk = S + bi
	dy = *(*int32)(unsafe.Add(a, _consts[110]))
	*(*int32)(unsafe.Add(a, uint32(bk)+24)) = dy
	f1 = *(*int64)(unsafe.Add(a, _consts[111]))
	*(*int64)(unsafe.Add(a, uint32(bk)+16)) = f1
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(e)+76)))
	bl = dz
	goto x
ab:
	R = 12
	goto ad
y:
	T = *(*int32)(unsafe.Add(a, uint32(b)+320))
	if T == 0 {
		goto ae
	}
	bm = *(*int32)(unsafe.Add(a, uint32(T)+12))
	U = bm + 11
	dA = *(*int32)(unsafe.Add(a, uint32(b)+324))
	if uint32(U) < uint32(dA) {
		W = T
		bo = bm
		bp = U
		goto af
	}
	V = U
ag:
	m.StepsLeft = c - 1
	Fn4634(m, b+320, V)
	a = m.M
	c = m.StepsLeft
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	bn = *(*int32)(unsafe.Add(a, uint32(b)+320))
	dC = *(*int32)(unsafe.Add(a, uint32(bn)+12))
	W = bn
	bo = dC
	bp = V
af:
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = bp
	bq = W + bo
	dD = *(*int32)(unsafe.Add(a, _consts[112]))
	*(*int32)(unsafe.Add(a, uint32(bq)+23)) = dD
	f2 = *(*int64)(unsafe.Add(a, _consts[113]))
	*(*int64)(unsafe.Add(a, uint32(bq)+16)) = f2
	goto z
ae:
	V = 11
	goto ag
A:
	bs = br
	goto B
C:
	X = *(*int32)(unsafe.Add(a, uint32(b)+320))
	if X == 0 {
		goto ah
	}
	bu = *(*int32)(unsafe.Add(a, uint32(X)+12))
	Y = bu + 20
	dH = *(*int32)(unsafe.Add(a, uint32(b)+324))
	if uint32(Y) < uint32(dH) {
		bw = bu
		bx = Y
		aa = X
		goto ai
	}
	Z = Y
aj:
	m.StepsLeft = c - 1
	Fn4634(m, b+320, Z)
	a = m.M
	c = m.StepsLeft
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	bv = *(*int32)(unsafe.Add(a, uint32(b)+320))
	dJ = *(*int32)(unsafe.Add(a, uint32(bv)+12))
	bw = dJ
	bx = Z
	aa = bv
ai:
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = bx
	ab = bw + aa
	dK = *(*int32)(unsafe.Add(a, _consts[114]))
	*(*int32)(unsafe.Add(a, uint32(ab)+32)) = dK
	f3 = *(*int64)(unsafe.Add(a, _consts[115]))
	*(*int64)(unsafe.Add(a, uint32(ab)+24)) = f3
	f4 = *(*int64)(unsafe.Add(a, _consts[116]))
	*(*int64)(unsafe.Add(a, uint32(ab)+16)) = f4
	k = bt
ak:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	by = *(*int32)(unsafe.Add(a, uint32(k)))
	if by != 0 {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = 8581403
	m.StepsLeft = c - 1
	Fn4637(m, b+320, 8571613, b+224)
	a = m.M
	c = m.StepsLeft
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	goto D
ah:
	Z = 20
	goto aj
al:
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = by
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = 8581403
	m.StepsLeft = c - 1
	Fn4637(m, b+320, 8563857, b+272)
	a = m.M
	c = m.StepsLeft
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+320))
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(k+12))))
	switch dM - 1 {
	case 0:
		goto am
	case 1:
		goto an
	case 2:
		goto ao
	default:
	}
	if d == 0 {
		goto ap
	}
	bP = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ai = bP + 5
	dX = *(*int32)(unsafe.Add(a, uint32(b)+324))
	if uint32(ai) < uint32(dX) {
		bR = bP
		bS = ai
		bT = d
		goto aq
	}
	aj = ai
ar:
	m.StepsLeft = c - 1
	Fn4634(m, b+320, aj)
	a = m.M
	c = m.StepsLeft
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+320))
	dZ = *(*int32)(unsafe.Add(a, uint32(bQ)+12))
	bR = dZ
	bS = aj
	bT = bQ
aq:
	bU = bR + bT
	d0 = int32(*(*uint8)(unsafe.Add(a, _consts[117])))
	*(*uint8)(unsafe.Add(a, uint32(bU)+20)) = uint8(d0)
	d1 = *(*int32)(unsafe.Add(a, _consts[118]))
	*(*int32)(unsafe.Add(a, uint32(bU)+16)) = d1
	A = bS
f:
	d2 = *(*int32)(unsafe.Add(a, uint32(b)+320))
	*(*int32)(unsafe.Add(a, uint32(d2)+12)) = A
	bV = *(*int32)(unsafe.Add(a, uint32(k+4)))
	if bV != 0 {
		goto as
	}
at:
	bW = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if bW != 0 {
		goto au
	}
av:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+320))
	if ak == 0 {
		goto aw
	}
	bX = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	al = bX + 4
	d5 = *(*int32)(unsafe.Add(a, uint32(b)+324))
	if uint32(al) < uint32(d5) {
		bZ = bX
		b0 = al
		b1 = ak
		goto ax
	}
	am = al
ay:
	m.StepsLeft = c - 1
	Fn4634(m, b+320, am)
	a = m.M
	c = m.StepsLeft
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	bY = *(*int32)(unsafe.Add(a, uint32(b)+320))
	d7 = *(*int32)(unsafe.Add(a, uint32(bY)+12))
	bZ = d7
	b0 = am
	b1 = bY
ax:
	*(*int32)(unsafe.Add(a, uint32(bZ+b1)+16)) = 173875241
	d8 = *(*int32)(unsafe.Add(a, uint32(b)+320))
	*(*int32)(unsafe.Add(a, uint32(d8)+12)) = b0
	k = k + 16
	goto ak
ao:
	if d == 0 {
		goto az
	}
	bK = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ag = bK + 8
	dU = *(*int32)(unsafe.Add(a, uint32(b)+324))
	if uint32(ag) < uint32(dU) {
		bM = bK
		bN = ag
		bO = d
		goto aA
	}
	ah = ag
aB:
	m.StepsLeft = c - 1
	Fn4634(m, b+320, ah)
	a = m.M
	c = m.StepsLeft
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	bL = *(*int32)(unsafe.Add(a, uint32(b)+320))
	dW = *(*int32)(unsafe.Add(a, uint32(bL)+12))
	bM = dW
	bN = ah
	bO = bL
aA:
	*(*int64)(unsafe.Add(a, uint32(bM+bO)+16)) = 7809644653626814543
	A = bN
	goto f
an:
	if d == 0 {
		goto aC
	}
	bE = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ae = bE + 9
	dQ = *(*int32)(unsafe.Add(a, uint32(b)+324))
	if uint32(ae) < uint32(dQ) {
		bG = bE
		bH = ae
		bI = d
		goto aD
	}
	af = ae
aE:
	m.StepsLeft = c - 1
	Fn4634(m, b+320, af)
	a = m.M
	c = m.StepsLeft
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	bF = *(*int32)(unsafe.Add(a, uint32(b)+320))
	dS = *(*int32)(unsafe.Add(a, uint32(bF)+12))
	bG = dS
	bH = af
	bI = bF
aD:
	bJ = bG + bI
	dT = int32(*(*uint8)(unsafe.Add(a, _consts[119])))
	*(*uint8)(unsafe.Add(a, uint32(bJ)+24)) = uint8(dT)
	f5 = *(*int64)(unsafe.Add(a, _consts[120]))
	*(*int64)(unsafe.Add(a, uint32(bJ)+16)) = f5
	A = bH
	goto f
am:
	if d == 0 {
		goto aF
	}
	bz = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ac = bz + 8
	dN = *(*int32)(unsafe.Add(a, uint32(b)+324))
	if uint32(ac) < uint32(dN) {
		bB = bz
		bC = ac
		bD = d
		goto aG
	}
	ad = ac
aH:
	m.StepsLeft = c - 1
	Fn4634(m, b+320, ad)
	a = m.M
	c = m.StepsLeft
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	bA = *(*int32)(unsafe.Add(a, uint32(b)+320))
	dP = *(*int32)(unsafe.Add(a, uint32(bA)+12))
	bB = dP
	bC = ad
	bD = bA
aG:
	*(*int64)(unsafe.Add(a, uint32(bB+bD)+16)) = 7234314173708068178
	A = bC
	goto f
aF:
	ad = 8
	goto aH
aC:
	af = 9
	goto aE
az:
	ah = 8
	goto aB
ap:
	aj = 5
	goto ar
as:
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = bV
	m.StepsLeft = c - 1
	Fn4637(m, b+320, 8435314, b+256)
	a = m.M
	c = m.StepsLeft
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	goto at
au:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = bW
	m.StepsLeft = c - 1
	Fn4637(m, b+320, 8435314, b+240)
	a = m.M
	c = m.StepsLeft
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	goto av
aw:
	am = 4
	goto ay
F:
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(B+8))))
	if ec == 0 {
		goto k
	}
	ed = *(*int32)(unsafe.Add(a, uint32(e)+84))
	h = *(*int32)(unsafe.Add(a, uint32(B)))
	ee = *(*int32)(unsafe.Add(a, uint32(h)+32))
	if ed != ee {
		goto k
	}
	ef = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = 8581403
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = ef + 16
	m.StepsLeft = c - 1
	Fn4637(m, b+328, 8550160, b+208)
	a = m.M
	c = m.StepsLeft
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(h)+36)))
	if ao == 7 {
		goto aI
	}
	if ao&1 != 0 {
		goto aJ
	}
	aw = ao
	ax = 8581403
aK:
	if aw&2 != 0 {
		goto aL
	}
	ce = ax
	cf = aw
aM:
	if cf&4 != 0 {
		goto aN
	}
aO:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+328))
	if ay == 0 {
		goto aP
	}
	eu = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	az = eu
	cg = ay
aQ:
	aA = az + 4
	ev = *(*int32)(unsafe.Add(a, uint32(b)+332))
	if uint32(aA) < uint32(ev) {
		ci = az
		cj = cg
		ck = aA
		goto aR
	}
	aB = aA
aS:
	m.StepsLeft = c - 1
	Fn4634(m, b+328, aB)
	a = m.M
	c = m.StepsLeft
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
	ch = *(*int32)(unsafe.Add(a, uint32(b)+328))
	ex = *(*int32)(unsafe.Add(a, uint32(ch)+12))
	ci = ex
	cj = ch
	ck = aB
aR:
	*(*int32)(unsafe.Add(a, uint32(ci+cj)+16)) = 173875262
	ey = *(*int32)(unsafe.Add(a, uint32(b)+328))
	*(*int32)(unsafe.Add(a, uint32(ey)+12)) = ck
	cl = *(*int32)(unsafe.Add(a, uint32(h)+20))
	cm = 8581403
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cm
	if cl != 0 {
		goto aT
	}
	cn = cm
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cn
	co = b + 328
	m.StepsLeft = c - 1
	Fn4637(m, co, 8580684, b+160)
	a = m.M
	c = m.StepsLeft
	ez = m.ExcPending
	if ez != 0 {
		goto a
	}
	eA = int32(*(*uint8)(unsafe.Add(a, uint32(h)+38)))
	if eA != 0 {
		goto aV
	}
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 8581403
	m.StepsLeft = c - 1
	Fn4637(m, b+328, 8570576, b+128)
	a = m.M
	c = m.StepsLeft
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
k:
	cs = 24
	B = B + cs
	an = an - cs
	goto E
aI:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+328))
	if ap == 0 {
		goto aX
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	aq = b3 + 3
	eh = *(*int32)(unsafe.Add(a, uint32(b)+332))
	if uint32(aq) < uint32(eh) {
		as = aq
		b5 = ap
		b6 = b3
		goto aY
	}
	ar = aq
aZ:
	m.StepsLeft = c - 1
	Fn4634(m, b+328, ar)
	a = m.M
	c = m.StepsLeft
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+328))
	ej = *(*int32)(unsafe.Add(a, uint32(b4)+12))
	as = ar
	b5 = b4
	b6 = ej
aY:
	b7 = b5 + b6
	ek = int32(*(*uint8)(unsafe.Add(a, _consts[121])))
	*(*uint8)(unsafe.Add(a, uint32(b7)+18)) = uint8(ek)
	el = int32(*(*uint16)(unsafe.Add(a, _consts[122])))
	*(*uint16)(unsafe.Add(a, uint32(b7)+16)) = uint16(el)
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+328))
	*(*int32)(unsafe.Add(a, uint32(b8)+12)) = as
	az = as
	cg = b8
	goto aQ
aX:
	ar = 3
	goto aZ
aJ:
	at = *(*int32)(unsafe.Add(a, uint32(b)+328))
	if at == 0 {
		goto a0
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(at)+12))
	au = b9 + 4
	em = *(*int32)(unsafe.Add(a, uint32(b)+332))
	if uint32(au) < uint32(em) {
		cb = at
		cc = au
		cd = b9
		goto a1
	}
	av = au
a2:
	m.StepsLeft = c - 1
	Fn4634(m, b+328, av)
	a = m.M
	c = m.StepsLeft
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	ca = *(*int32)(unsafe.Add(a, uint32(b)+328))
	eo = *(*int32)(unsafe.Add(a, uint32(ca)+12))
	cb = ca
	cc = av
	cd = eo
a1:
	*(*int32)(unsafe.Add(a, uint32(cb+cd)+16)) = 1380275029
	ep = *(*int32)(unsafe.Add(a, uint32(b)+328))
	*(*int32)(unsafe.Add(a, uint32(ep)+12)) = cc
	eq = int32(*(*uint8)(unsafe.Add(a, uint32(h)+36)))
	aw = eq
	ax = 8558091
	goto aK
a0:
	av = 4
	goto a2
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = ax
	m.StepsLeft = c - 1
	Fn4637(m, b+328, 8524609, b+192)
	a = m.M
	c = m.StepsLeft
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	es = int32(*(*uint8)(unsafe.Add(a, uint32(h)+36)))
	ce = 8558091
	cf = es
	goto aM
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = ce
	m.StepsLeft = c - 1
	Fn4637(m, b+328, 8527555, b+176)
	a = m.M
	c = m.StepsLeft
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	goto aO
aP:
	aB = 4
	goto aS
aT:
	cn = cl + 16
	goto aU
aV:
	cp = *(*int32)(unsafe.Add(a, uint32(h)+24))
	cq = 8581403
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cq
	if cp != 0 {
		goto a3
	}
	cr = cq
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cr
	m.StepsLeft = c - 1
	Fn4637(m, co, 8580708, b+144)
	a = m.M
	c = m.StepsLeft
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
	goto aW
a3:
	cr = cp + 16
	goto a4
G:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+320))
	if aC == 0 {
		goto a5
	}
	ct = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	aD = ct + 11
	eE = *(*int32)(unsafe.Add(a, uint32(b)+324))
	if uint32(aD) < uint32(eE) {
		D = C
		cv = ct
		E = aD
		F = aC
		goto a6
	}
	aE = aD
a7:
	m.StepsLeft = c - 1
	Fn4634(m, b+320, aE)
	a = m.M
	c = m.StepsLeft
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
	cu = *(*int32)(unsafe.Add(a, uint32(b)+320))
	eG = *(*int32)(unsafe.Add(a, uint32(cu)+12))
	eH = *(*int32)(unsafe.Add(a, uint32(b)+328))
	D = eH
	cv = eG
	E = aE
	F = cu
a6:
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = E
	cw = cv + F
	eI = *(*int32)(unsafe.Add(a, _consts[123]))
	*(*int32)(unsafe.Add(a, uint32(cw)+23)) = eI
	f6 = *(*int64)(unsafe.Add(a, _consts[124]))
	*(*int64)(unsafe.Add(a, uint32(cw)+16)) = f6
	if D == 0 {
		goto l
	}
	G = *(*int32)(unsafe.Add(a, uint32(D)+12))
	if G == 0 {
		goto l
	}
	aF = G + E
	eJ = *(*int32)(unsafe.Add(a, uint32(b)+324))
	if uint32(eJ) <= uint32(aF) {
		goto a8
	}
	cy = E
	cz = F
a9:
	if G != 0 {
		goto ba
	}
bb:
	eM = *(*int32)(unsafe.Add(a, uint32(b)+320))
	*(*int32)(unsafe.Add(a, uint32(eM)+12)) = aF
l:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 8581403
	m.StepsLeft = c - 1
	Fn4637(m, b+320, 8571613, b+112)
	a = m.M
	c = m.StepsLeft
	eN = m.ExcPending
	if eN != 0 {
		goto a
	}
	cB = *(*int32)(unsafe.Add(a, uint32(b)+328))
	if cB == 0 {
		goto c
	}
	q = cB
	goto H
a5:
	aE = 11
	goto a7
a8:
	m.StepsLeft = c - 1
	Fn4634(m, b+320, aF)
	a = m.M
	c = m.StepsLeft
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
	cx = *(*int32)(unsafe.Add(a, uint32(b)+320))
	eL = *(*int32)(unsafe.Add(a, uint32(cx)+12))
	cy = eL
	cz = cx
	goto a9
ba:
	cA = 16
	base.MemoryCopy(m, cy+cz+cA, D+cA, G)
	goto bb
J:
	eT = int32(*(*uint8)(unsafe.Add(a, uint32(H+8))))
	if eT == 0 {
		aI = l
		goto m
	}
	eU = *(*int32)(unsafe.Add(a, uint32(e)+84))
	aH = *(*int32)(unsafe.Add(a, uint32(H)))
	eV = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	if eU != int32(uint32(eV)>>8) {
		aI = l
		goto m
	}
	eW = *(*int32)(unsafe.Add(a, uint32(aH)+16))
	m.StepsLeft = c - 1
	Fn5267(m, b+328, eW+16, aH, 8570554)
	a = m.M
	c = m.StepsLeft
	eX = m.ExcPending
	if eX != 0 {
		goto a
	}
	aI = l + 1
m:
	cE = 24
	H = H + cE
	l = aI
	aG = aG - cE
	goto I
K:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = l
	m.StepsLeft = c - 1
	Fn4637(m, b+320, 8572196, b+96)
	a = m.M
	c = m.StepsLeft
	eY = m.ExcPending
	if eY != 0 {
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+328))
	if aJ == 0 {
		goto n
	}
	r = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	if r == 0 {
		goto n
	}
	aK = *(*int32)(unsafe.Add(a, uint32(b)+320))
	if aK != 0 {
		goto bc
	}
	aM = r
bd:
	m.StepsLeft = c - 1
	Fn4634(m, b+320, aM)
	a = m.M
	c = m.StepsLeft
	e0 = m.ExcPending
	if e0 != 0 {
		goto a
	}
	cG = *(*int32)(unsafe.Add(a, uint32(b)+320))
	e1 = *(*int32)(unsafe.Add(a, uint32(cG)+12))
	cH = cG
	cI = aM
	cJ = e1
be:
	if r != 0 {
		goto bf
	}
bg:
	e2 = *(*int32)(unsafe.Add(a, uint32(b)+320))
	*(*int32)(unsafe.Add(a, uint32(e2)+12)) = cI
n:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 8581403
	m.StepsLeft = c - 1
	Fn4637(m, b+320, 8571613, b+80)
	a = m.M
	c = m.StepsLeft
	e3 = m.ExcPending
	if e3 != 0 {
		goto a
	}
	goto L
bc:
	cF = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	aL = cF + r
	eZ = *(*int32)(unsafe.Add(a, uint32(b)+324))
	if uint32(aL) < uint32(eZ) {
		cH = aK
		cI = aL
		cJ = cF
		goto be
	}
	aM = aL
	goto bd
bf:
	cK = 16
	base.MemoryCopy(m, cH+cJ+cK, aJ+cK, r)
	goto bg
N:
	e9 = int32(*(*uint8)(unsafe.Add(a, uint32(I+8))))
	if e9 == 0 {
		J = n
		goto g
	}
	aO = *(*int32)(unsafe.Add(a, uint32(I)))
	fa = int32(*(*uint8)(unsafe.Add(a, uint32(aO))))
	if fa != 1 {
		J = n
		goto g
	}
	fb = *(*int32)(unsafe.Add(a, uint32(aO)+56))
	if fb != e {
		J = n
		goto g
	}
	if n != 0 {
		goto bh
	}
bi:
	cR = 0
	m.StepsLeft = c - 1
	Fn5023(m, b+320, aO, cR, 8570554)
	a = m.M
	c = m.StepsLeft
	fg = m.ExcPending
	if fg != 0 {
		goto a
	}
	J = cR
g:
	cS = 24
	I = I + cS
	n = J
	aN = aN - cS
	goto M
bh:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+320))
	if aP == 0 {
		goto bj
	}
	cN = *(*int32)(unsafe.Add(a, uint32(aP)+12))
	aQ = cN + 17
	fc = *(*int32)(unsafe.Add(a, uint32(b)+324))
	if uint32(aQ) < uint32(fc) {
		aS = aP
		cP = aQ
		cQ = cN
		goto bk
	}
	aR = aQ
bl:
	m.StepsLeft = c - 1
	Fn4634(m, b+320, aR)
	a = m.M
	c = m.StepsLeft
	fd = m.ExcPending
	if fd != 0 {
		goto a
	}
	cO = *(*int32)(unsafe.Add(a, uint32(b)+320))
	fe = *(*int32)(unsafe.Add(a, uint32(cO)+12))
	aS = cO
	cP = aR
	cQ = fe
bk:
	*(*int32)(unsafe.Add(a, uint32(aS)+12)) = cP
	aT = aS + cQ
	ff = int32(*(*uint8)(unsafe.Add(a, _consts[125])))
	*(*uint8)(unsafe.Add(a, uint32(aT)+32)) = uint8(ff)
	f7 = *(*int64)(unsafe.Add(a, _consts[126]))
	*(*int64)(unsafe.Add(a, uint32(aT)+24)) = f7
	f8 = *(*int64)(unsafe.Add(a, _consts[127]))
	*(*int64)(unsafe.Add(a, uint32(aT)+16)) = f8
	goto bi
bj:
	aR = 17
	goto bl
O:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 8581403
	m.StepsLeft = c - 1
	Fn4637(m, b+320, 8571613, b - -64)
	a = m.M
	c = m.StepsLeft
	fh = m.ExcPending
	if fh != 0 {
		goto a
	}
	goto P
R:
	fl = int32(*(*uint8)(unsafe.Add(a, uint32(u+8))))
	if fl == 0 {
		j = f
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(u)))
	fm = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if fm != 1 {
		j = f
		goto b
	}
	cU = *(*int32)(unsafe.Add(a, uint32(K)+320))
	if cU == 0 {
		j = f
		goto b
	}
	cV = *(*int32)(unsafe.Add(a, uint32(u+20)))
	cW = *(*int32)(unsafe.Add(a, uint32(cU)+20))
	cX = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aV = 0
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(cW))))
	if cY == aV {
		L = cX
		N = aV
		goto h
	}
	aW = cW + 1
	v = cX
	w = cY
bm:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if aX == 0 {
		goto bn
	}
	if w == aX {
		goto o
	}
	m.StepsLeft = c - 1
	fn = Fn6049(m, w)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	fo = Fn6049(m, aX)
	a = m.M
	c = m.StepsLeft
	if fn == fo {
		goto o
	}
	L = v
	N = w
h:
	m.StepsLeft = c - 1
	fp = Fn6049(m, N)
	a = m.M
	c = m.StepsLeft
	fq = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	m.StepsLeft = c - 1
	fr = Fn6049(m, fq)
	a = m.M
	c = m.StepsLeft
	if fp-fr != 0 {
		j = f
		goto b
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(K)+4))
	o = *(*int32)(unsafe.Add(a, uint32(c2)+12))
	fs = *(*int32)(unsafe.Add(a, uint32(cV)+12))
	if o != fs {
		j = f
		goto b
	}
	c3 = 16
	c4 = c2 + c3
	c5 = cV + c3
	if c4 == c5 {
		goto bo
	}
	aY = c4
	aZ = c5
	a0 = o
bp:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if a0 == 0 {
		goto bq
	}
	a1 = 1
	ft = int32(*(*uint8)(unsafe.Add(a, uint32(aZ))))
	fu = int32(*(*uint8)(unsafe.Add(a, uint32(aY))))
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(fu)+uint32(_consts[6]))))
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(ft)+uint32(_consts[6]))))
	if c6 == c7 {
		aY = aY + a1
		aZ = aZ + a1
		a0 = a0 - a1
		goto bp
	}
	a2 = c6 - c7
p:
	if a2 != 0 {
		j = f
		goto b
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+328))
	if a3 == 0 {
		goto br
	}
	fv = *(*int32)(unsafe.Add(a, uint32(a3)+12))
	a4 = fv + 1
	fw = *(*int32)(unsafe.Add(a, uint32(b)+332))
	if uint32(a4) < uint32(fw) {
		a6 = a4
		c8 = a3
		goto bs
	}
	a5 = a4
bt:
	m.StepsLeft = c - 1
	Fn4634(m, b+328, a5)
	a = m.M
	c = m.StepsLeft
	fx = m.ExcPending
	if fx != 0 {
		goto a
	}
	fy = *(*int32)(unsafe.Add(a, uint32(b)+328))
	a6 = a5
	c8 = fy
bs:
	fz = 10
	*(*uint8)(unsafe.Add(a, uint32(a6+c8+15))) = uint8(fz)
	fA = *(*int32)(unsafe.Add(a, uint32(b)+328))
	*(*int32)(unsafe.Add(a, uint32(fA)+12)) = a6
	m.StepsLeft = c - 1
	Fn5160(m, b+328, K, 0, t+16)
	a = m.M
	c = m.StepsLeft
	fB = m.ExcPending
	if fB != 0 {
		goto a
	}
	j = f + 1
b:
	c9 = 24
	u = u + c9
	f = j
	aU = aU - c9
	goto Q
bu:
	L = c0
	N = aV
	goto h
bn:
	L = v
	N = w
	goto h
o:
	cZ = 1
	c0 = v + cZ
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(aW))))
	if c1 != 0 {
		aW = aW + cZ
		v = c0
		w = c1
		goto bm
	}
	goto bu
bo:
	a2 = 0
	goto p
bq:
	a2 = base.B2i32(uint32(o) < uint32(o)) - base.B2i32(uint32(o) < uint32(o))
	goto p
br:
	a5 = 1
	goto bt
S:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f
	m.StepsLeft = c - 1
	Fn4637(m, b+320, 8388843, b+32)
	a = m.M
	c = m.StepsLeft
	fC = m.ExcPending
	if fC != 0 {
		goto a
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+328))
	if a7 == 0 {
		goto q
	}
	x = *(*int32)(unsafe.Add(a, uint32(a7)+12))
	if x == 0 {
		goto q
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+320))
	if a8 != 0 {
		goto bv
	}
	ba = x
bw:
	m.StepsLeft = c - 1
	Fn4634(m, b+320, ba)
	a = m.M
	c = m.StepsLeft
	fE = m.ExcPending
	if fE != 0 {
		goto a
	}
	db = *(*int32)(unsafe.Add(a, uint32(b)+320))
	fF = *(*int32)(unsafe.Add(a, uint32(db)+12))
	dc = fF
	dd = ba
	de = db
bx:
	if x != 0 {
		goto by
	}
bz:
	fG = *(*int32)(unsafe.Add(a, uint32(b)+320))
	*(*int32)(unsafe.Add(a, uint32(fG)+12)) = dd
q:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 8581403
	m.StepsLeft = c - 1
	Fn4637(m, b+320, 8571613, b+16)
	a = m.M
	c = m.StepsLeft
	fH = m.ExcPending
	if fH != 0 {
		goto a
	}
	goto T
bv:
	da = *(*int32)(unsafe.Add(a, uint32(a8)+12))
	a9 = da + x
	fD = *(*int32)(unsafe.Add(a, uint32(b)+324))
	if uint32(a9) < uint32(fD) {
		dc = da
		dd = a9
		de = a8
		goto bx
	}
	ba = a9
	goto bw
by:
	df = 16
	base.MemoryCopy(m, dc+de+df, a7+df, x)
	goto bz
U:
	fI = int32(*(*uint8)(unsafe.Add(a, uint32(y)+4)))
	if fI&64 != 0 {
		goto r
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(y)))
	dg = fJ - 1
	*(*int32)(unsafe.Add(a, uint32(y))) = dg
	if dg != 0 {
		goto r
	}
	m.StepsLeft = c - 1
	Fn4610(m, y)
	a = m.M
	c = m.StepsLeft
	fK = m.ExcPending
	if fK != 0 {
		goto a
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = 0
	goto V
W:
	fP = *(*int32)(unsafe.Add(a, uint32(bb)+12))
	fQ = 0
	*(*uint8)(unsafe.Add(a, uint32(bb+fP)+16)) = uint8(fQ)
	g = *(*int32)(unsafe.Add(a, uint32(b)+320))
	i = *(*int32)(unsafe.Add(a, uint32(g)+12))
	fR = *(*int32)(unsafe.Add(a, uint32(b)+324))
	if uint32(fR) <= uint32(i) {
		goto bA
	}
	fS = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if fS&64 != 0 {
		goto s
	}
	fT = *(*int32)(unsafe.Add(a, uint32(g)))
	if fT != 1 {
		goto s
	}
	m.StepsLeft = c - 1
	z = Fn4611(m, g, i&-8+24)
	a = m.M
	c = m.StepsLeft
	fU = m.ExcPending
	if fU != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = i
	fV = *(*int32)(unsafe.Add(a, uint32(z)+4))
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = fV & -513
	bc = z
t:
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = i
	O = bc
	goto j
bA:
	O = g
	goto j
s:
	m.StepsLeft = c - 1
	p = Fn4609(m, i&-8+24)
	a = m.M
	c = m.StepsLeft
	fW = m.ExcPending
	if fW != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(p))) = 94489280513
	di = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if uint32(i) < uint32(di) {
		goto bB
	}
	dj = di
bC:
	dk = dj + 1
	if dk != 0 {
		goto bD
	}
bE:
	fX = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if fX&64 != 0 {
		bc = p
		goto t
	}
	fY = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = fY - 1
	bc = p
	goto t
bB:
	dj = i
	goto bC
bD:
	dl = 16
	base.MemoryCopy(m, p+dl, g+dl, dk)
	goto bE
X:
	dm = 6
	goto Y
}
func Fn5904(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ag, bj, c, h, bk, bl, bm, ah, bn, ai, bo, bp, aj, f, bq, br int32
	var bs, A, ak, bt, B, bu, al, am, an, bv, ao, C, D, ap, bw, E int32
	var bx, aq, ar, as, by, F, s, bz, k, G, at, bA, au, bB, av, aw int32
	var H, ax, bC, ay, I, bD, J, K, az, bE, bF, bG, aA, d, bH, t int32
	var bI, u, bJ, aB, v, bK, L, i, aC, aD, aE, aF, N, aG, aH, aI int32
	var O, aJ, aK, bL, l, P, bM, bN, aL, Q, aM, aN, bO, bP, aO, bQ int32
	var bR, bS, n, bT, aP, aQ, bU, aR, R, aS, w, bV, bW, bX, bY, bZ int32
	var b0, b1, aT, S, aU, aV, b2, T, b3, o, b4, b5, b6, g, p, b7 int32
	var U, b8, aW, aX, V, x, W, X, aY, aZ, Y, a0, a1, a2, a3, a4 int32
	var a5, b9, q, ca, a6, cb, a7, cc, Z, aa, cd, ce, y, z, ab, cf int32
	var cg, ch, ci, a8, cj, ac, a9, ba, bb, ck, cl, cm, cn, co, cp, ad int32
	var ae, cq, cr, cs, ct, e, bc, cu, cv, cw, bd, cx, be, cy, cz, j int32
	var r, bf, cA, cB, cC, cD, cE, cF, bg, af, cG, cH, cI, cJ, cK, cL int32
	var bh, cM, bi, cN int32
	_ = cg
	ag = 0
	bj = m.G0
	c = bj - 160
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = ag
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = 8581403
	m.StepsLeft = b - 1
	h = Fn4527(m, ag, l3, l4)
	a = m.M
	b = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	bl = int32(*(*uint8)(unsafe.Add(a, _consts[128])))
	if bl == 1 {
		goto x
	}
	f = h
y:
	bq = int32(*(*uint8)(unsafe.Add(a, _consts[129])))
	if bq == 0 {
		goto z
	}
	br = int32(*(*uint8)(unsafe.Add(a, _consts[130])))
	if br != 0 {
		goto A
	}
	bs = int32(*(*uint8)(unsafe.Add(a, _consts[131])))
	if bs != 0 {
		goto B
	}
	A = *(*int32)(unsafe.Add(a, _consts[19]))
	if A == 0 {
		goto c
	}
	ak = *(*int32)(unsafe.Add(a, uint32(A)+12))
	if ak == 0 {
		goto c
	}
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	if bt == 1 {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	if B == 0 {
		goto c
	}
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(B)+24)))
	if bu != 73 {
		goto c
	}
	al = 8449684
	am = *(*int32)(unsafe.Add(a, uint32(B)+16))
	if base.I32_popcnt(am) != 1 {
		d = al
		goto b
	}
	an = base.I32_ctz(am)
	if 5 <= uint32(an) {
		d = al
		goto b
	}
	bv = *(*int32)(unsafe.Add(a, uint32(an<<2)+uint32(_consts[132])))
	ao = 8581403
	J = bv
	K = ao
	az = ao
C:
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = J
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = az
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = K
	m.StepsLeft = b - 1
	bE = Fn4526(m, c+148, 8559821, c+128)
	a = m.M
	b = m.StepsLeft
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	aL = J
	Q = 1
	aM = K
	aN = bE
D:
	bO = int32(*(*uint8)(unsafe.Add(a, _consts[128])))
	if bO == 1 {
		goto E
	}
	n = 0
F:
	if l0 != 0 {
		goto G
	}
	R = 8581403
H:
	if Q == 0 {
		goto I
	}
	aS = aL - 1
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = aS + 1
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if bV == 95 {
		aS = w
		goto J
	}
	bW = *(*int32)(unsafe.Add(a, uint32(c)+152))
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(bW))))
	if bX == 0 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = w
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = aM
	m.StepsLeft = b - 1
	b0 = Fn4526(m, c+156, 8427422, c+112)
	a = m.M
	b = m.StepsLeft
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	aT = b0
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)+156))
	aU = 95
	m.StepsLeft = b - 1
	aV = Fn6136(m, S, aU)
	a = m.M
	b = m.StepsLeft
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(aV))))
	if b2 == aU {
		goto L
	}
	T = 0
M:
	if T != 0 {
		goto N
	}
	o = S
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(o) < uint32(S+aT) {
		goto P
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(c)+156))
	g = b6
	p = R
l:
	if base.B2i32(g == 0)|(Q^1) != 0 {
		goto f
	}
	b7 = int32(*(*uint8)(unsafe.Add(a, _consts[128])))
	if b7&1 == 0 {
		goto f
	}
	U = *(*int32)(unsafe.Add(a, _consts[133]))
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if b8 == 0 {
		goto f
	}
	aW = 8556274
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if aX == 0 {
		goto Q
	}
	V = g + 1
	x = aW
	W = 6
	X = aX
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aY = 0
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if base.B2i32(W == aY)|(base.B2i32(X != aZ)|base.B2i32(aZ == aY)) != 0 {
		a2 = x
		a3 = X
		goto S
	}
	Y = 1
	a0 = x + Y
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if a1 != 0 {
		V = V + Y
		x = a0
		W = W - Y
		X = a1
		goto R
	}
	a2 = a0
	a3 = 0
S:
	a4 = a2
	a5 = a3
T:
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(a4))))
	if a5-b9 == 0 {
		goto U
	}
	m.StepsLeft = b - 1
	q = Fn4619(m, g)
	a = m.M
	b = m.StepsLeft
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+156))
	if a6 != 0 {
		goto V
	}
W:
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = q
	a7 = 0
	m.StepsLeft = b - 1
	cc = Fn6144(m, q)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Z = Fn6132(m, q, 35, cc+1)
	a = m.M
	b = m.StepsLeft
	if Z == 0 {
		y = a7
		z = p
		goto m
	}
	m.StepsLeft = b - 1
	aa = Fn4619(m, Z)
	a = m.M
	b = m.StepsLeft
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	if aa == 0 {
		y = a7
		z = p
		goto m
	}
	ce = 0
	*(*uint8)(unsafe.Add(a, uint32(Z))) = uint8(ce)
	y = aa
	z = aa
m:
	ab = *(*int32)(unsafe.Add(a, _consts[134]))
	if ab == 0 {
		goto n
	}
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if cf == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = ab
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = q
	m.StepsLeft = b - 1
	cg = Fn4526(m, c+156, 8426928, c+80)
	a = m.M
	b = m.StepsLeft
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4610(m, q)
	a = m.M
	b = m.StepsLeft
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
n:
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+156))
	cj = int32(*(*uint8)(unsafe.Add(a, _consts[128])))
	if cj != 1 {
		goto X
	}
	ac = a8
	a9 = U
	ba = y
	bb = z
Y:
	*(*int32)(unsafe.Add(a, uint32(c+32))) = ac
	*(*int32)(unsafe.Add(a, uint32(c+36))) = f
	ck = *(*int32)(unsafe.Add(a, uint32(c)+148))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ck
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = a9
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ac
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = bb
	m.StepsLeft = b - 1
	cl = Fn4528(m, 0, 8523657, c+16)
	a = m.M
	b = m.StepsLeft
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	ad = ba
	ae = cl
Z:
	if ad == 0 {
		e = ae
		goto o
	}
	m.StepsLeft = b - 1
	Fn4610(m, ad)
	a = m.M
	b = m.StepsLeft
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	e = ae
o:
	if n != 0 {
		goto aa
	}
	cv = *(*int32)(unsafe.Add(a, uint32(c)+148))
	m.StepsLeft = b - 1
	Fn4610(m, cv)
	a = m.M
	b = m.StepsLeft
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
g:
	bd = *(*int32)(unsafe.Add(a, uint32(c)+156))
	if bd != 0 {
		goto ab
	}
ac:
	be = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if be&64 != 0 {
		goto p
	}
	if be&128 != 0 {
		goto ad
	}
	m.StepsLeft = b - 1
	Fn4610(m, f)
	a = m.M
	b = m.StepsLeft
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
p:
	cz = m.G0
	j = cz - 16
	m.G0 = j
	r = j + 12
	if base.I32_popcnt(l2) != 1 {
		goto h
	}
	bf = base.I32_ctz(l2)
	if base.B2i32(14 < uint32(bf))|base.B2i32(int32(1)<<(uint(bf)%32)&30671 == 0) != 0 {
		goto h
	}
	cA = int32(*(*uint8)(unsafe.Add(a, _consts[135])))
	if cA != 0 {
		goto ae
	}
	m.StepsLeft = b - 1
	cD = Fn4096(m)
	a = m.M
	b = m.StepsLeft
	if cD == 0 {
		goto h
	}
	m.StepsLeft = b - 1
	cE = Fn4103(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(r))) = cE
	m.StepsLeft = b - 1
	cF = Fn4104(m)
	a = m.M
	b = m.StepsLeft
	af = cF
q:
	*(*int32)(unsafe.Add(a, uint32(j+8))) = af
	cG = *(*int32)(unsafe.Add(a, uint32(r)))
	if cG == 0 {
		goto af
	}
ag:
	cJ = *(*int32)(unsafe.Add(a, uint32(j)+12))
	cK = *(*int32)(unsafe.Add(a, uint32(j)+8))
	m.StepsLeft = b - 1
	Fn4540(m, l2, cJ, cK, e)
	a = m.M
	b = m.StepsLeft
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	m.G0 = j + 16
	bh = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if bh&64 != 0 {
		goto i
	}
	cM = *(*int32)(unsafe.Add(a, uint32(e)))
	bi = cM - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = bi
	if bi != 0 {
		goto i
	}
	if bh&128 != 0 {
		goto ah
	}
	m.StepsLeft = b - 1
	Fn4610(m, e)
	a = m.M
	b = m.StepsLeft
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
i:
	m.G0 = c + 160
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
x:
	bm = *(*int32)(unsafe.Add(a, uint32(h)+12))
	m.StepsLeft = b - 1
	ah = Fn5905(m, h+16, bm)
	a = m.M
	b = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if ai&64 != 0 {
		goto r
	}
	if ai&128 != 0 {
		goto ai
	}
	m.StepsLeft = b - 1
	Fn4610(m, h)
	a = m.M
	b = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
r:
	bp = *(*int32)(unsafe.Add(a, _consts[11]))
	if ah != 0 {
		goto aj
	}
	aj = bp
ak:
	f = aj
	goto y
ai:
	m.StepsLeft = b - 1
	Fn6156(m, h)
	a = m.M
	b = m.StepsLeft
	goto r
aj:
	aj = ah
	goto ak
b:
	if d&3 == 0 {
		i = d
		goto d
	}
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if bH == 0 {
		goto al
	}
	t = d + 1
	if t&3 == 0 {
		i = t
		goto d
	}
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if bI == 0 {
		l = t
		goto e
	}
	u = d + 2
	if u&3 == 0 {
		i = u
		goto d
	}
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if bJ == 0 {
		l = u
		goto e
	}
	aB = 3
	v = d + aB
	if v&aB == 0 {
		i = v
		goto d
	}
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if bK == 0 {
		l = v
		goto e
	}
	L = d + 4
	if L&3 != 0 {
		l = L
		goto e
	}
	i = L
d:
	aC = i - 5
	aD = i - 4
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aE = 4
	aF = aC + aE
	N = aD + aE
	aG = *(*int32)(unsafe.Add(a, uint32(N)))
	aH = -2139062144
	if (16843008-aG|aG)&aH == aH {
		aC = aF
		aD = N
		goto am
	}
	aI = aF
	O = N
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aJ = 1
	aK = aI + aJ
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if bL != 0 {
		aI = aK
		O = O + aJ
		goto an
	}
	l = aK
e:
	P = l - d
ao:
	m.StepsLeft = b - 1
	bM = Fn4620(m, d, P)
	a = m.M
	b = m.StepsLeft
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+148)) = bM
	aL = d
	Q = 0
	aM = 8581403
	aN = P
	goto D
z:
	d = 8446717
	goto b
A:
	d = 8449836
	goto b
B:
	d = 8446697
	goto b
s:
	bG = int32(*(*uint8)(unsafe.Add(a, _consts[136])))
	if bG&1 != 0 {
		goto ap
	}
	aA = 8449684
aq:
	d = aA
	goto b
c:
	C = 0
	D = *(*int32)(unsafe.Add(a, _consts[19]))
	if D == C {
		F = C
		goto t
	}
	ap = *(*int32)(unsafe.Add(a, uint32(D)+12))
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	if bw == 1 {
		as = ap
		goto u
	}
	m.StepsLeft = b - 1
	E = Fn4095(m, D)
	a = m.M
	b = m.StepsLeft
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	switch bx - 1 {
	case 0:
		as = E
		goto u
	case 1:
		goto ar
	default:
		F = C
	}
t:
	s = F
as:
	if s == 0 {
		goto s
	}
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if bz == 0 {
		goto s
	}
	k = c + 152
	G = *(*int32)(unsafe.Add(a, _consts[19]))
	if G == 0 {
		goto at
	}
	at = *(*int32)(unsafe.Add(a, uint32(G)+12))
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	if bA != 1 {
		goto au
	}
	aw = at
av:
	H = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	if k != 0 {
		goto aw
	}
ax:
	if H == 0 {
		goto j
	}
	bC = *(*int32)(unsafe.Add(a, uint32(H)+4))
	I = bC + 16
v:
	bD = *(*int32)(unsafe.Add(a, uint32(c)+152))
	J = s
	K = I
	az = bD
	goto C
u:
	by = *(*int32)(unsafe.Add(a, uint32(as)+8))
	F = by + 16
	goto t
ar:
	aq = *(*int32)(unsafe.Add(a, uint32(E)+8))
	if aq != 0 {
		goto ay
	}
	ar = 8456567
az:
	s = ar
	goto as
ay:
	ar = aq + 16
	goto az
j:
	I = 8581403
	goto v
w:
	ay = 8581403
	*(*int32)(unsafe.Add(a, uint32(k))) = ay
	I = ay
	goto v
at:
	if k != 0 {
		goto w
	}
	goto j
aA:
	if k == 0 {
		goto j
	}
	goto w
au:
	m.StepsLeft = b - 1
	au = Fn4095(m, G)
	a = m.M
	b = m.StepsLeft
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	av = 1
	if uint32(av) < uint32((bB-av)&255) {
		goto aA
	}
	aw = au
	goto av
aw:
	if H != 0 {
		goto aB
	}
	ax = 8581403
aC:
	*(*int32)(unsafe.Add(a, uint32(k))) = ax
	goto ax
aB:
	ax = 8550478
	goto aC
ap:
	aA = 8449815
	goto aq
al:
	P = 0
	goto ao
E:
	bP = *(*int32)(unsafe.Add(a, uint32(c)+148))
	m.StepsLeft = b - 1
	aO = Fn5905(m, bP, aN)
	a = m.M
	b = m.StepsLeft
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	bR = *(*int32)(unsafe.Add(a, uint32(c)+148))
	m.StepsLeft = b - 1
	Fn4610(m, bR)
	a = m.M
	b = m.StepsLeft
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+148)) = aO + 16
	n = aO
	goto F
G:
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if bT != 35 {
		goto aD
	}
	aP = 35
	m.StepsLeft = b - 1
	aQ = Fn6136(m, l0, aP)
	a = m.M
	b = m.StepsLeft
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(aQ))))
	if bU == aP {
		goto aE
	}
	aR = 0
aF:
	R = aR
	goto H
aD:
	g = l0
	p = 8581403
	goto l
aE:
	aR = aQ
	goto aF
I:
	g = 0
	p = R
	goto l
K:
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = w
	m.StepsLeft = b - 1
	bY = Fn4526(m, c+156, 8427428, c+96)
	a = m.M
	b = m.StepsLeft
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	aT = bY
	goto k
L:
	T = aV
	goto M
N:
	b3 = 45
	*(*uint8)(unsafe.Add(a, uint32(T))) = uint8(b3)
	goto k
P:
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(b4)+uint32(_consts[6]))))
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(b5)
	o = o + 1
	goto O
f:
	cr = *(*int32)(unsafe.Add(a, uint32(c)+148))
	*(*int32)(unsafe.Add(a, uint32(c))) = cr
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = f
	m.StepsLeft = b - 1
	cs = Fn4528(m, 0, 8523634, c)
	a = m.M
	b = m.StepsLeft
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	e = cs
	goto o
X:
	*(*int32)(unsafe.Add(a, uint32(c - -64))) = f
	cn = *(*int32)(unsafe.Add(a, uint32(c)+148))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = cn
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = U
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = a8
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = z
	m.StepsLeft = b - 1
	co = Fn4528(m, 0, 8523641, c+48)
	a = m.M
	b = m.StepsLeft
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	ad = y
	ae = co
	goto Z
Q:
	a4 = aW
	a5 = 0
	goto T
U:
	ac = g
	a9 = 8581403
	ba = 0
	bb = p
	goto Y
V:
	m.StepsLeft = b - 1
	Fn4610(m, a6)
	a = m.M
	b = m.StepsLeft
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	goto W
aa:
	bc = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if bc&64 != 0 {
		goto g
	}
	if bc&128 != 0 {
		goto aG
	}
	m.StepsLeft = b - 1
	Fn4610(m, n)
	a = m.M
	b = m.StepsLeft
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	goto g
aG:
	m.StepsLeft = b - 1
	Fn6156(m, n)
	a = m.M
	b = m.StepsLeft
	goto g
ab:
	m.StepsLeft = b - 1
	Fn4610(m, bd)
	a = m.M
	b = m.StepsLeft
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	goto ac
ad:
	m.StepsLeft = b - 1
	Fn6156(m, f)
	a = m.M
	b = m.StepsLeft
	goto p
h:
	bg = 0
	*(*int32)(unsafe.Add(a, uint32(r))) = bg
	af = bg
	goto q
ae:
	cB = *(*int32)(unsafe.Add(a, _consts[137]))
	*(*int32)(unsafe.Add(a, uint32(r))) = cB
	cC = *(*int32)(unsafe.Add(a, _consts[61]))
	af = cC
	goto q
af:
	cH = *(*int32)(unsafe.Add(a, _consts[41]))
	cI = *(*int32)(unsafe.Add(a, uint32(cH)+40))
	*(*int32)(unsafe.Add(a, uint32(r))) = cI
	goto ag
ah:
	m.StepsLeft = b - 1
	Fn6156(m, e)
	a = m.M
	b = m.StepsLeft
	goto i
}
func Fn5905(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var d, e, b, i, j, f, g, k, l, h int32
	d = 0
	e = 1
	m.StepsLeft = a - 1
	b = Fn555(m, l0, l1, d, 2, d, e, e)
	c = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if b != 0 {
		goto c
	}
b:
	f = 0
	g = 1
	m.StepsLeft = a - 1
	k = Fn555(m, l0, l1, f, 10, f, g, g)
	c = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	h = k
d:
	m.StepsLeft = a
	return h
a:
	m.StepsLeft = a
	return 0
c:
	j = *(*int32)(unsafe.Add(c, uint32(b)+12))
	if j != 0 {
		h = b
		goto d
	}
	goto b
	goto b
}
func Fn5906(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var d, b, e int32
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int32)(unsafe.Add(c, uint32(b)+12)) = l3
	m.StepsLeft = a - 1
	Fn5904(m, l0, 8581403, l1, l2, l3)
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
func Fn5915(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, da, bi, c, bj, r, n, o, q, j, k, i, p, s, db, dc int32
	var dd, ap, de, df, dg, dh, di, bk, dj, x, bl, bm, bn, dk, dl, dm int32
	var aq, bo, bp, ar, bq, dn, do, dp, br, bs, as, bt, at, bu, dq, au int32
	var dr, ds, dt, av, bv, bw, bx, aw, ax, du, by, dv, y, bz, bA, bB int32
	var dw, dx, ay, bC, bD, az, bE, bF, dy, z, bG, bH, bI, dz, dA, dB int32
	var aA, bJ, bK, bL, X, dC, bM, dD, bN, dE, dF, bO, dG, bP, bQ, aB int32
	var aC, dH, t, bR, bS, dI, dJ, dK, dL, dM, dN, dO, dP, bT, bU, bV int32
	var aD, bW, aE, dQ, bX, bY, dR, bZ, b0, aF, b1, aG, b2, dS, aH, dT int32
	var dU, b3, b4, aI, b5, aJ, b6, dV, aK, dW, aL, b7, b8, b9, K, Y int32
	var dX, dY, dZ, d0, d1, d2, d3, d4, d5, aM, ca, cb, cc, Z, A, aa int32
	var d6, d7, d8, d9, ea, eb, cd, aN, ce, cf, cg, B, ab, ac, ad, ec int32
	var ed, ee, ef, ch, eg, C, ci, cj, ck, eh, ei, ej, aO, cl, cm, cn int32
	var ae, ek, el, em, en, eo, co, cp, aP, cq, aQ, cr, ep, aR, eq, er int32
	var cs, aS, ct, cu, e, cv, v, D, E, F, G, H, af, ag, es, et int32
	var aT, eu, ev, cw, ew, ex, ey, aU, cx, cy, l, cz, aV, aW, aX, aY int32
	var aZ, a0, a1, a2, cA, ez, eA, eB, eC, ah, a3, eD, eE, cB, eF, eG int32
	var cC, eH, cD, w, L, cE, eI, cF, eJ, ai, eK, eL, eM, cG, eN, eO int32
	var eP, cH, cI, cJ, eQ, eR, cK, cL, cM, cN, cO, eS, eT, eU, a4, cP int32
	var eV, eW, eX, a5, cQ, cR, g, cS, N, O, P, aj, Q, I, R, ak int32
	var eY, eZ, cT, e0, e1, e2, e3, a6, cU, cV, f, cW, S, T, U, J int32
	var al, V, W, am, e4, cX, e5, e6, e7, cY, e8, e9, fa, cZ, fb, fc int32
	var fd, fe, a7, c0, c1, ff, fg, fh, fi, a8, c2, c3, h, c4, a9, ba int32
	var bb, bc, an, bd, be, ao, c5, fj, fk, fl, fm, fn, fo, fp, d, fq int32
	var c6, c7, bf, c8, bg, c9, fr, bh, fs, ft, fu, fv, fw, fx, fy, fz int32
	var fA int32
	var fB, fC, fD, fE, fF int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = db, dl, ds, dw, dA, dE, d4, ei, ex, eF, eO, eW, e2, fh, fo
	u = 0
	da = m.G0
	bi = da - 1632
	m.G0 = bi
	c = bi
	bj = -1
	r = u
	n = u
	o = u
	q = u
	j = u
	k = u
	i = u
	p = u
	s = u
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	switch bj - 1 {
	case 0:
		h = c
		c4 = r
		a9 = n
		ba = o
		bb = q
		bc = j
		an = k
		bd = i
		be = p
		ao = s
		goto d
	case 1:
		f = c
		cW = r
		S = n
		T = o
		U = q
		J = j
		al = k
		V = i
		W = p
		am = s
		goto e
	case 2:
		g = c
		cS = r
		N = n
		O = o
		P = q
		aj = j
		Q = k
		I = i
		R = p
		ak = s
		goto f
	case 3:
		l = c
		cz = r
		aV = n
		aW = o
		aX = q
		aY = j
		aZ = k
		a0 = i
		a1 = p
		a2 = s
		goto g
	case 4:
		e = c
		cv = r
		v = n
		D = o
		E = q
		F = j
		G = k
		H = p
		af = s
		goto h
	case 5:
		cg = r
		B = o
		ab = q
		ac = p
		ad = s
		goto i
	case 6:
		cc = r
		Z = q
		A = p
		aa = s
		goto j
	case 7:
		b9 = r
		K = q
		Y = s
		goto k
	case 8:
		bx = r
		aw = q
		ax = s
		goto l
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[19])) = 0
	db = 11253181
	dc = int32(*(*uint8)(unsafe.Add(a, _consts[136])))
	dd = dc | 1
	*(*uint8)(unsafe.Add(a, _consts[136])) = uint8(dd)
	ap = int32(*(*uint8)(unsafe.Add(a, _consts[138])))
	de = *(*int32)(unsafe.Add(a, _consts[139]))
	if de != -1 {
		goto y
	}
z:
	dh = int32(*(*uint8)(unsafe.Add(a, _consts[140])))
	if dh == 1 {
		goto A
	}
B:
	ds = 11252696
	dt = *(*int32)(unsafe.Add(a, _consts[58]))
	av = c + 1424
	*(*int32)(unsafe.Add(a, _consts[58])) = av
	bv = c + 12
	bw = 0
	if 0|base.B2i32(bv == bw) == bw {
		goto C
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	m.G0 = h + 1632
	m.StepsLeft = b
	return
a:
	fq = int32(m.ExcTag)
	fF = int64(m.ExcVals[0])
	m.ExcPending = 0
	if fq == 0 {
		goto E
	}
	m.ExcPending = 1
F:
	m.StepsLeft = b
	return
d:
	if c4 == 0 {
		goto G
	}
H:
	*(*int32)(unsafe.Add(a, _consts[58])) = an
	*(*int32)(unsafe.Add(a, uint32(h)+1600)) = an
	*(*int32)(unsafe.Add(a, uint32(h)+1604)) = bc
	*(*int32)(unsafe.Add(a, uint32(h)+1608)) = bd
	*(*int32)(unsafe.Add(a, uint32(h)+1612)) = a9
	*(*int32)(unsafe.Add(a, uint32(h)+1616)) = ba
	*(*int32)(unsafe.Add(a, uint32(h)+1620)) = be
	*(*int32)(unsafe.Add(a, uint32(h)+1624)) = bb
	fm = ao & 1
	*(*uint8)(unsafe.Add(a, uint32(h)+1631)) = uint8(fm)
	fn = *(*int32)(unsafe.Add(a, _consts[141]))
	m.StepsLeft = b - 1
	fo = Fn4622(m, fn)
	a = m.M
	b = m.StepsLeft
	fp = m.ExcPending
	if fp != 0 {
		d = h
		goto a
	}
	goto D
e:
	if cW == 0 {
		goto I
	}
J:
	*(*int32)(unsafe.Add(a, _consts[58])) = J
	fe = *(*int32)(unsafe.Add(a, _consts[142]))
	a7 = fe
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(f)+1600)) = al
	*(*int32)(unsafe.Add(a, uint32(f)+1604)) = J
	*(*int32)(unsafe.Add(a, uint32(f)+1608)) = V
	*(*int32)(unsafe.Add(a, uint32(f)+1612)) = S
	*(*int32)(unsafe.Add(a, uint32(f)+1616)) = T
	*(*int32)(unsafe.Add(a, uint32(f)+1620)) = W
	*(*int32)(unsafe.Add(a, uint32(f)+1624)) = U
	c0 = am & 1
	*(*uint8)(unsafe.Add(a, uint32(f)+1631)) = uint8(c0)
	c1 = *(*int32)(unsafe.Add(a, uint32(a7)+8))
	m.StepsLeft = b - 1
	Fn4610(m, a7)
	a = m.M
	b = m.StepsLeft
	ff = m.ExcPending
	if ff != 0 {
		d = f
		goto a
	}
	if c1 != 0 {
		a7 = c1
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(f)+1604)) = J
	*(*int32)(unsafe.Add(a, uint32(f)+1600)) = al
	*(*int32)(unsafe.Add(a, uint32(f)+1608)) = V
	*(*int32)(unsafe.Add(a, uint32(f)+1612)) = S
	*(*int32)(unsafe.Add(a, uint32(f)+1616)) = T
	*(*int32)(unsafe.Add(a, uint32(f)+1620)) = W
	*(*int32)(unsafe.Add(a, uint32(f)+1624)) = U
	*(*uint8)(unsafe.Add(a, uint32(f)+1631)) = uint8(c0)
	m.StepsLeft = b - 1
	Fn4476(m, 11252288)
	a = m.M
	b = m.StepsLeft
	fg = m.ExcPending
	if fg != 0 {
		d = f
		goto a
	}
	fh = 11252696
	fi = *(*int32)(unsafe.Add(a, _consts[58]))
	a8 = f + 16
	*(*int32)(unsafe.Add(a, _consts[58])) = a8
	c2 = f + 12
	c3 = 0
	if 0|base.B2i32(c2 == c3) == c3 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	if cS == 0 {
		goto M
	}
N:
	*(*int32)(unsafe.Add(a, _consts[58])) = I
	*(*int32)(unsafe.Add(a, uint32(g)+1600)) = Q
	*(*int32)(unsafe.Add(a, uint32(g)+1604)) = aj
	*(*int32)(unsafe.Add(a, uint32(g)+1608)) = I
	*(*int32)(unsafe.Add(a, uint32(g)+1612)) = N
	*(*int32)(unsafe.Add(a, uint32(g)+1616)) = O
	*(*int32)(unsafe.Add(a, uint32(g)+1620)) = R
	*(*int32)(unsafe.Add(a, uint32(g)+1624)) = P
	cT = ak & 1
	*(*uint8)(unsafe.Add(a, uint32(g)+1631)) = uint8(cT)
	m.StepsLeft = b - 1
	Fn2274(m)
	a = m.M
	b = m.StepsLeft
	e0 = m.ExcPending
	if e0 != 0 {
		d = g
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+1604)) = aj
	*(*int32)(unsafe.Add(a, uint32(g)+1600)) = Q
	*(*int32)(unsafe.Add(a, uint32(g)+1608)) = I
	*(*int32)(unsafe.Add(a, uint32(g)+1612)) = N
	*(*int32)(unsafe.Add(a, uint32(g)+1616)) = O
	*(*int32)(unsafe.Add(a, uint32(g)+1620)) = R
	*(*int32)(unsafe.Add(a, uint32(g)+1624)) = P
	*(*uint8)(unsafe.Add(a, uint32(g)+1631)) = uint8(cT)
	m.StepsLeft = b - 1
	Fn181(m)
	a = m.M
	b = m.StepsLeft
	e1 = m.ExcPending
	if e1 != 0 {
		d = g
		goto a
	}
	e2 = 11252696
	e3 = *(*int32)(unsafe.Add(a, _consts[58]))
	a6 = g + 192
	*(*int32)(unsafe.Add(a, _consts[58])) = a6
	cU = g + 12
	cV = 0
	if 0|base.B2i32(cU == cV) == cV {
		goto O
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	if cz == 0 {
		goto P
	}
Q:
	a5 = l + 368
	*(*int32)(unsafe.Add(a, _consts[58])) = a5
	cQ = l + 12
	cR = 0
	if 0|base.B2i32(cQ == cR) == cR {
		goto R
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	if cv != 0 {
		goto m
	}
	ag = 0
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ag == 6 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(e)+1604)) = F
	*(*int32)(unsafe.Add(a, uint32(e)+1600)) = G
	*(*int32)(unsafe.Add(a, uint32(e)+1608)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+1612)) = v
	*(*int32)(unsafe.Add(a, uint32(e)+1616)) = D
	*(*int32)(unsafe.Add(a, uint32(e)+1620)) = H
	*(*int32)(unsafe.Add(a, uint32(e)+1624)) = E
	es = af & 1
	*(*uint8)(unsafe.Add(a, uint32(e)+1631)) = uint8(es)
	m.StepsLeft = b - 1
	Fn4337(m, ag<<4+11257232)
	a = m.M
	b = m.StepsLeft
	et = m.ExcPending
	if et != 0 {
		d = e
		goto a
	}
	ag = ag + 1
	goto S
i:
	if cg == 0 {
		goto T
	}
U:
	*(*int32)(unsafe.Add(a, _consts[58])) = B
	ee = int32(*(*uint8)(unsafe.Add(a, _consts[140])))
	if ee == 1 {
		goto V
	}
	cs = B
W:
	aS = c + 720
	*(*int32)(unsafe.Add(a, _consts[58])) = aS
	ct = c + 12
	cu = 0
	if 0|base.B2i32(ct == cu) == cu {
		goto X
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	if cc == 0 {
		goto Y
	}
Z:
	*(*int32)(unsafe.Add(a, _consts[58])) = A
	d8 = int32(*(*uint8)(unsafe.Add(a, _consts[140])))
	if d8 == 1 {
		goto aa
	}
	cd = A
ab:
	aN = c + 896
	*(*int32)(unsafe.Add(a, _consts[58])) = aN
	ce = c + 12
	cf = 0
	if 0|base.B2i32(ce == cf) == cf {
		goto ac
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	if b9 == 0 {
		goto ad
	}
ae:
	*(*int32)(unsafe.Add(a, _consts[58])) = K
	*(*int32)(unsafe.Add(a, uint32(c)+1600)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+1604)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+1608)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+1612)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+1616)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+1620)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+1624)) = K
	d2 = Y & 1
	*(*uint8)(unsafe.Add(a, uint32(c)+1631)) = uint8(d2)
	m.StepsLeft = b - 1
	Fn87(m, 11257200)
	a = m.M
	b = m.StepsLeft
	d3 = m.ExcPending
	if d3 != 0 {
		d = c
		goto a
	}
	d4 = 11252696
	d5 = *(*int32)(unsafe.Add(a, _consts[58]))
	aM = c + 1072
	*(*int32)(unsafe.Add(a, _consts[58])) = aM
	ca = c + 12
	cb = 0
	if 0|base.B2i32(ca == cb) == cb {
		goto af
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	if bx == 0 {
		goto ag
	}
ah:
	aL = c + 1248
	*(*int32)(unsafe.Add(a, _consts[58])) = aL
	b7 = c + 12
	b8 = 0
	if 0|base.B2i32(b7 == b8) == b8 {
		goto ai
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	*(*int32)(unsafe.Add(a, uint32(c)+1604)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+1600)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+1608)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+1612)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+1616)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+1620)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+1624)) = q
	df = ap & 1
	*(*uint8)(unsafe.Add(a, uint32(c)+1631)) = uint8(df)
	m.StepsLeft = b - 1
	Fn290(m)
	a = m.M
	b = m.StepsLeft
	dg = m.ExcPending
	if dg != 0 {
		d = c
		goto a
	}
	goto z
A:
	*(*int32)(unsafe.Add(a, uint32(c)+1604)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+1600)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+1608)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+1612)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+1616)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+1620)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+1624)) = q
	di = ap & 1
	*(*uint8)(unsafe.Add(a, uint32(c)+1631)) = uint8(di)
	bk = 0
	dj = m.G0
	x = dj - 192
	m.G0 = x
	bl = bk
	bm = bk
	bn = -1
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bn != 1 {
		goto ak
	}
	ar = bm
	bq = bl
al:
	if bq == 0 {
		goto am
	}
an:
	*(*int32)(unsafe.Add(a, _consts[58])) = ar
ao:
	m.G0 = x + 192
	goto B
ak:
	dk = *(*int32)(unsafe.Add(a, _consts[36]))
	if dk == 0 {
		goto ao
	}
	dl = 11252696
	dm = *(*int32)(unsafe.Add(a, _consts[58]))
	aq = x + 16
	*(*int32)(unsafe.Add(a, _consts[58])) = aq
	bo = x + 12
	bp = 0
	if 0|base.B2i32(bo == bp) == bp {
		goto ap
	}
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	ar = dm
	bq = 0
	goto al
ap:
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(aq))) = bo
	goto aq
am:
	dn = *(*int32)(unsafe.Add(a, _consts[36]))
	m.StepsLeft = b - 1
	Fn4481(m, dn, 848)
	a = m.M
	b = m.StepsLeft
	do = m.ExcPending
	if do == 0 {
		goto an
	}
	dp = int32(m.ExcTag)
	fB = int64(m.ExcVals[0])
	m.ExcPending = 0
	if dp != 0 {
		m.ExcPending = 1
		d = c
		goto a
	}
	br = int32(fB)
	m.G0 = x
	bs = *(*int32)(unsafe.Add(a, uint32(br+4)))
	as = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = x + 12
	at = 0
	bu = *(*int32)(unsafe.Add(a, uint32(as)+4))
	if base.B2i32(bu == at)|base.B2i32(bt == at) == at {
		goto ar
	}
	base.Wasm_trap_unreachable()
	for {
	}
as:
	if au == 0 {
		goto at
	}
	bl = bs
	bm = ar
	bn = au
	goto aj
ar:
	dq = *(*int32)(unsafe.Add(a, uint32(as)))
	if dq == bt {
		goto au
	}
	au = 0
av:
	goto as
au:
	au = bu
	goto av
at:
	m.StepsLeft = b - 1
	Fn5958(m, as, bs)
	a = m.M
	b = m.StepsLeft
	dr = m.ExcPending
	if dr != 0 {
		d = c
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	bx = 0
	aw = dt
	ax = ap
	goto l
C:
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = 9
	*(*int32)(unsafe.Add(a, uint32(av))) = bv
	goto aw
ag:
	*(*int32)(unsafe.Add(a, uint32(c)+1604)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+1600)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+1608)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+1612)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+1616)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+1620)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+1624)) = aw
	du = ax & 1
	*(*uint8)(unsafe.Add(a, uint32(c)+1631)) = uint8(du)
	by = 0
	dv = m.G0
	y = dv - 192
	m.G0 = y
	bz = by
	bA = by
	bB = -1
ax:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bB != 1 {
		goto ay
	}
	az = bA
	bE = bz
az:
	if bE == 0 {
		goto aA
	}
aB:
	*(*int32)(unsafe.Add(a, _consts[58])) = az
	m.G0 = y + 192
	goto ah
ay:
	dw = 11252696
	dx = *(*int32)(unsafe.Add(a, _consts[58]))
	ay = y + 16
	*(*int32)(unsafe.Add(a, _consts[58])) = ay
	bC = y + 12
	bD = 0
	if 0|base.B2i32(bC == bD) == bD {
		goto aC
	}
	base.Wasm_trap_unreachable()
	for {
	}
aD:
	az = dx
	bE = 0
	goto az
aC:
	*(*int32)(unsafe.Add(a, uint32(ay)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(ay))) = bC
	goto aD
aA:
	bF = 0
	dy = m.G0
	z = dy - 192
	m.G0 = z
	bG = bF
	bH = -1
	bI = bF
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bH != 1 {
		goto aF
	}
	bL = bG
	X = bI
aG:
	if bL == 0 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, _consts[58])) = X
	bT = *(*int32)(unsafe.Add(a, _consts[143]))
	if bT == 0 {
		goto b
	}
	bU = *(*int32)(unsafe.Add(a, _consts[144]))
	if uint32(bU) < 2 {
		goto b
	}
	bV = 4
	aD = bT + bV
	bW = bU<<2 - bV
aI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	if aE&1 == 0 {
		goto aJ
	}
aK:
	bX = 4
	bY = bW - bX
	if bY != 0 {
		aD = aD + bX
		bW = bY
		goto aI
	}
b:
	*(*int32)(unsafe.Add(a, _consts[58])) = X
	m.G0 = z + 192
	goto aB
n:
	dU = int32(m.ExcTag)
	fD = int64(m.ExcVals[0])
	m.ExcPending = 0
	if dU == 0 {
		goto aL
	}
	m.ExcPending = 1
	d = c
	goto a
aF:
	dz = int32(*(*uint8)(unsafe.Add(a, _consts[145])))
	if dz == 1 {
		goto aM
	}
aN:
	dA = 11252696
	dB = *(*int32)(unsafe.Add(a, _consts[58]))
	aA = z + 16
	*(*int32)(unsafe.Add(a, _consts[58])) = aA
	bJ = z + 12
	bK = 0
	if 0|base.B2i32(bJ == bK) == bK {
		goto aO
	}
	base.Wasm_trap_unreachable()
	for {
	}
aM:
	*(*int32)(unsafe.Add(a, _consts[146])) = 2672
	goto aN
aP:
	bL = 0
	X = dB
	goto aG
aO:
	*(*int32)(unsafe.Add(a, uint32(aA)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(aA))) = bJ
	goto aP
o:
	dR = int32(m.ExcTag)
	fC = int64(m.ExcVals[0])
	m.ExcPending = 0
	if dR == 0 {
		goto aQ
	}
	m.ExcPending = 1
	goto n
aH:
	dC = *(*int32)(unsafe.Add(a, _consts[147]))
	bM = dC
aR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	Fn4483(m, 11252608, 2673)
	a = m.M
	b = m.StepsLeft
	dD = m.ExcPending
	if dD != 0 {
		goto o
	}
	bN = *(*int32)(unsafe.Add(a, _consts[147]))
	if bM != bN {
		bM = bN
		goto aR
	}
	dE = 11253181
	dF = int32(*(*uint8)(unsafe.Add(a, _consts[136])))
	bO = 2
	dG = dF | bO
	*(*uint8)(unsafe.Add(a, _consts[136])) = uint8(dG)
	bP = *(*int32)(unsafe.Add(a, _consts[144]))
	if uint32(bP) < uint32(bO) {
		goto p
	}
	bQ = bP
	aB = 4
	aC = 1
aS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(bQ) <= uint32(aC) {
		goto p
	}
	dH = *(*int32)(unsafe.Add(a, _consts[143]))
	t = *(*int32)(unsafe.Add(a, uint32(dH+aB)))
	if t&1 != 0 {
		goto c
	}
	bR = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if bR&256 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = bR | 256
	bS = *(*int32)(unsafe.Add(a, uint32(t)+20))
	dI = *(*int32)(unsafe.Add(a, uint32(bS)+8))
	if dI == 2 {
		goto aT
	}
aU:
	dL = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = dL + 1
	dM = *(*int32)(unsafe.Add(a, uint32(bS)+8))
	m.StepsLeft = b - 1
	m.T0[dM].(func(*base.Module, int32))(m, t)
	a = m.M
	b = m.StepsLeft
	dN = m.ExcPending
	if dN != 0 {
		goto o
	}
	dO = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = dO - 1
c:
	dP = *(*int32)(unsafe.Add(a, _consts[144]))
	bQ = dP
	aB = aB + 4
	aC = aC + 1
	goto aS
p:
	goto b
aT:
	dJ = *(*int32)(unsafe.Add(a, uint32(t)+16))
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)+188))
	if dK == 0 {
		goto c
	}
	goto aU
aJ:
	dQ = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	*(*int32)(unsafe.Add(a, uint32(aE)+4)) = dQ | 256
	goto aK
aQ:
	bZ = int32(fC)
	m.G0 = z
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ+4)))
	aF = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b1 = z + 12
	aG = 0
	b2 = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	if base.B2i32(b2 == aG)|base.B2i32(b1 == aG) == aG {
		goto aV
	}
	base.Wasm_trap_unreachable()
	for {
	}
aW:
	if aH == 0 {
		goto aX
	}
	bG = b0
	bH = aH
	bI = X
	goto aE
aV:
	dS = *(*int32)(unsafe.Add(a, uint32(aF)))
	if dS == b1 {
		goto aY
	}
	aH = 0
aZ:
	goto aW
aY:
	aH = b2
	goto aZ
aX:
	m.StepsLeft = b - 1
	Fn5958(m, aF, b0)
	a = m.M
	b = m.StepsLeft
	dT = m.ExcPending
	if dT != 0 {
		goto n
	}
	base.Wasm_trap_unreachable()
	for {
	}
aL:
	b3 = int32(fD)
	m.G0 = y
	b4 = *(*int32)(unsafe.Add(a, uint32(b3+4)))
	aI = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = y + 12
	aJ = 0
	b6 = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	if base.B2i32(b6 == aJ)|base.B2i32(b5 == aJ) == aJ {
		goto a0
	}
	base.Wasm_trap_unreachable()
	for {
	}
a1:
	if aK == 0 {
		goto a2
	}
	bz = b4
	bA = az
	bB = aK
	goto ax
a0:
	dV = *(*int32)(unsafe.Add(a, uint32(aI)))
	if dV == b5 {
		goto a3
	}
	aK = 0
a4:
	goto a1
a3:
	aK = b6
	goto a4
a2:
	m.StepsLeft = b - 1
	Fn5958(m, aI, b4)
	a = m.M
	b = m.StepsLeft
	dW = m.ExcPending
	if dW != 0 {
		d = c
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a5:
	b9 = 0
	K = aw
	Y = ax
	goto k
ai:
	*(*int32)(unsafe.Add(a, uint32(aL)+4)) = 8
	*(*int32)(unsafe.Add(a, uint32(aL))) = b7
	goto a5
ad:
	*(*int32)(unsafe.Add(a, uint32(c)+1604)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+1600)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+1608)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+1612)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+1616)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+1620)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+1624)) = K
	dX = Y & 1
	*(*uint8)(unsafe.Add(a, uint32(c)+1631)) = uint8(dX)
	dY = *(*int32)(unsafe.Add(a, _consts[148]))
	if dY == 0 {
		goto q
	}
a6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	dZ = Fn2236(m, 1)
	a = m.M
	b = m.StepsLeft
	d0 = m.ExcPending
	if d0 != 0 {
		d = c
		goto a
	}
	if dZ == 0 {
		goto q
	}
	d1 = *(*int32)(unsafe.Add(a, _consts[148]))
	if d1 != 0 {
		goto a6
	}
q:
	goto ae
a7:
	cc = 0
	Z = K
	A = d5
	aa = Y
	goto j
af:
	*(*int32)(unsafe.Add(a, uint32(aM)+4)) = 7
	*(*int32)(unsafe.Add(a, uint32(aM))) = ca
	goto a7
Y:
	*(*int32)(unsafe.Add(a, uint32(c)+1604)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+1600)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+1608)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+1612)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+1616)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+1620)) = A
	*(*int32)(unsafe.Add(a, uint32(c)+1624)) = Z
	d6 = aa & 1
	*(*uint8)(unsafe.Add(a, uint32(c)+1631)) = uint8(d6)
	d7 = 0
	*(*uint8)(unsafe.Add(a, _consts[149])) = uint8(d7)
	goto Z
aa:
	*(*int32)(unsafe.Add(a, uint32(c)+1604)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+1600)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+1608)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+1612)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+1616)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+1620)) = A
	*(*int32)(unsafe.Add(a, uint32(c)+1624)) = Z
	d9 = aa & 1
	*(*uint8)(unsafe.Add(a, uint32(c)+1631)) = uint8(d9)
	m.StepsLeft = b - 1
	Fn2883(m)
	a = m.M
	b = m.StepsLeft
	ea = m.ExcPending
	if ea != 0 {
		d = c
		goto a
	}
	eb = *(*int32)(unsafe.Add(a, _consts[58]))
	cd = eb
	goto ab
a8:
	cg = 0
	B = cd
	ab = Z
	ac = A
	ad = aa
	goto i
ac:
	*(*int32)(unsafe.Add(a, uint32(aN)+4)) = 6
	*(*int32)(unsafe.Add(a, uint32(aN))) = ce
	goto a8
T:
	*(*int32)(unsafe.Add(a, uint32(c)+1604)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+1600)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+1608)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+1612)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+1616)) = B
	*(*int32)(unsafe.Add(a, uint32(c)+1620)) = ac
	*(*int32)(unsafe.Add(a, uint32(c)+1624)) = ab
	ec = ad & 1
	*(*uint8)(unsafe.Add(a, uint32(c)+1631)) = uint8(ec)
	m.StepsLeft = b - 1
	Fn2226(m)
	a = m.M
	b = m.StepsLeft
	ed = m.ExcPending
	if ed != 0 {
		d = c
		goto a
	}
	goto U
V:
	*(*int32)(unsafe.Add(a, uint32(c)+1604)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+1600)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+1608)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+1612)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+1616)) = B
	*(*int32)(unsafe.Add(a, uint32(c)+1620)) = ac
	*(*int32)(unsafe.Add(a, uint32(c)+1624)) = ab
	ef = ad & 1
	*(*uint8)(unsafe.Add(a, uint32(c)+1631)) = uint8(ef)
	ch = 0
	eg = m.G0
	C = eg - 192
	m.G0 = C
	ci = ch
	cj = ch
	ck = -1
a9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ck != 1 {
		goto ba
	}
	cn = ci
	ae = cj
bb:
	if cn == 0 {
		goto bc
	}
	*(*int32)(unsafe.Add(a, _consts[58])) = ae
bd:
	em = *(*int32)(unsafe.Add(a, _consts[36]))
	m.StepsLeft = b - 1
	Fn4606(m, em)
	a = m.M
	b = m.StepsLeft
	en = m.ExcPending
	if en != 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, _consts[58])) = ae
	*(*int32)(unsafe.Add(a, _consts[36])) = 0
be:
	m.G0 = C + 192
	er = *(*int32)(unsafe.Add(a, _consts[58]))
	cs = er
	goto W
ba:
	eh = *(*int32)(unsafe.Add(a, _consts[36]))
	if eh == 0 {
		goto be
	}
	ei = 11252696
	ej = *(*int32)(unsafe.Add(a, _consts[58]))
	aO = C + 16
	*(*int32)(unsafe.Add(a, _consts[58])) = aO
	cl = C + 12
	cm = 0
	if 0|base.B2i32(cl == cm) == cm {
		goto bf
	}
	base.Wasm_trap_unreachable()
	for {
	}
bg:
	cn = 0
	ae = ej
	goto bb
bf:
	*(*int32)(unsafe.Add(a, uint32(aO)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(aO))) = cl
	goto bg
r:
	eo = int32(m.ExcTag)
	fE = int64(m.ExcVals[0])
	m.ExcPending = 0
	if eo == 0 {
		goto bh
	}
	m.ExcPending = 1
	d = c
	goto a
bc:
	ek = *(*int32)(unsafe.Add(a, _consts[36]))
	m.StepsLeft = b - 1
	Fn4476(m, ek)
	a = m.M
	b = m.StepsLeft
	el = m.ExcPending
	if el != 0 {
		goto r
	}
	goto bd
bh:
	co = int32(fE)
	m.G0 = C
	cp = *(*int32)(unsafe.Add(a, uint32(co+4)))
	aP = *(*int32)(unsafe.Add(a, uint32(co)))
	cq = C + 12
	aQ = 0
	cr = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	if base.B2i32(cr == aQ)|base.B2i32(cq == aQ) == aQ {
		goto bi
	}
	base.Wasm_trap_unreachable()
	for {
	}
bj:
	if aR == 0 {
		goto bk
	}
	ci = cp
	cj = ae
	ck = aR
	goto a9
bi:
	ep = *(*int32)(unsafe.Add(a, uint32(aP)))
	if ep == cq {
		goto bl
	}
	aR = 0
bm:
	goto bj
bl:
	aR = cr
	goto bm
bk:
	m.StepsLeft = b - 1
	Fn5958(m, aP, cp)
	a = m.M
	b = m.StepsLeft
	eq = m.ExcPending
	if eq != 0 {
		d = c
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bn:
	e = c
	cv = 0
	v = cs
	D = B
	E = ab
	F = j
	G = k
	H = ac
	af = ad
	goto h
X:
	*(*int32)(unsafe.Add(a, uint32(aS)+4)) = 5
	*(*int32)(unsafe.Add(a, uint32(aS))) = ct
	goto bn
m:
	*(*int32)(unsafe.Add(a, _consts[58])) = v
	*(*int32)(unsafe.Add(a, uint32(e)+1600)) = G
	*(*int32)(unsafe.Add(a, uint32(e)+1604)) = F
	*(*int32)(unsafe.Add(a, uint32(e)+1608)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+1612)) = v
	*(*int32)(unsafe.Add(a, uint32(e)+1616)) = D
	*(*int32)(unsafe.Add(a, uint32(e)+1620)) = H
	*(*int32)(unsafe.Add(a, uint32(e)+1624)) = E
	aT = af & 1
	*(*uint8)(unsafe.Add(a, uint32(e)+1631)) = uint8(aT)
	m.StepsLeft = b - 1
	Fn4537(m)
	a = m.M
	b = m.StepsLeft
	eu = m.ExcPending
	if eu != 0 {
		d = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+1604)) = F
	*(*int32)(unsafe.Add(a, uint32(e)+1600)) = G
	*(*int32)(unsafe.Add(a, uint32(e)+1608)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+1612)) = v
	*(*int32)(unsafe.Add(a, uint32(e)+1616)) = D
	*(*int32)(unsafe.Add(a, uint32(e)+1620)) = H
	*(*int32)(unsafe.Add(a, uint32(e)+1624)) = E
	*(*uint8)(unsafe.Add(a, uint32(e)+1631)) = uint8(aT)
	m.StepsLeft = b - 1
	Fn5916(m)
	a = m.M
	b = m.StepsLeft
	ev = m.ExcPending
	if ev != 0 {
		d = e
		goto a
	}
	cw = *(*int32)(unsafe.Add(a, _consts[150]))
	if cw != 0 {
		goto bo
	}
bp:
	*(*int64)(unsafe.Add(a, _consts[151])) = -4294967296
	ex = 11252696
	ey = *(*int32)(unsafe.Add(a, _consts[58]))
	aU = e + 544
	*(*int32)(unsafe.Add(a, _consts[58])) = aU
	cx = e + 12
	cy = 0
	if 0|base.B2i32(cx == cy) == cy {
		goto bq
	}
	base.Wasm_trap_unreachable()
	for {
	}
bo:
	*(*int32)(unsafe.Add(a, uint32(e)+1604)) = F
	*(*int32)(unsafe.Add(a, uint32(e)+1600)) = G
	*(*int32)(unsafe.Add(a, uint32(e)+1608)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+1612)) = v
	*(*int32)(unsafe.Add(a, uint32(e)+1616)) = D
	*(*int32)(unsafe.Add(a, uint32(e)+1620)) = H
	*(*int32)(unsafe.Add(a, uint32(e)+1624)) = E
	*(*uint8)(unsafe.Add(a, uint32(e)+1631)) = uint8(aT)
	m.StepsLeft = b - 1
	Fn4610(m, cw)
	a = m.M
	b = m.StepsLeft
	ew = m.ExcPending
	if ew != 0 {
		d = e
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[150])) = 0
	goto bp
br:
	l = e
	cz = 0
	aV = v
	aW = D
	aX = E
	aY = F
	aZ = G
	a0 = ey
	a1 = H
	a2 = af
	goto g
bq:
	*(*int32)(unsafe.Add(a, uint32(aU)+4)) = 4
	*(*int32)(unsafe.Add(a, uint32(aU))) = cx
	goto br
P:
	*(*int32)(unsafe.Add(a, uint32(l)+1604)) = aY
	*(*int32)(unsafe.Add(a, uint32(l)+1600)) = aZ
	*(*int32)(unsafe.Add(a, uint32(l)+1608)) = a0
	*(*int32)(unsafe.Add(a, uint32(l)+1612)) = aV
	*(*int32)(unsafe.Add(a, uint32(l)+1616)) = aW
	*(*int32)(unsafe.Add(a, uint32(l)+1620)) = a1
	*(*int32)(unsafe.Add(a, uint32(l)+1624)) = aX
	cA = 1
	ez = a2 & cA
	*(*uint8)(unsafe.Add(a, uint32(l)+1631)) = uint8(ez)
	eA = int32(*(*uint8)(unsafe.Add(a, _consts[152])))
	if eA == cA {
		goto bs
	}
	eU = *(*int32)(unsafe.Add(a, _consts[153]))
	a4 = eU
bt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cP = *(*int32)(unsafe.Add(a, uint32(a4)))
	if cP == 0 {
		goto s
	}
	eV = *(*int32)(unsafe.Add(a, uint32(cP)+68))
	m.StepsLeft = b - 1
	eW = m.T0[eV].(func(*base.Module) int32)(m)
	a = m.M
	b = m.StepsLeft
	eX = m.ExcPending
	if eX != 0 {
		d = l
		goto a
	}
	a4 = a4 + 4
	goto bt
s:
	goto Q
t:
	*(*int32)(unsafe.Add(a, _consts[154])) = L
	goto s
bs:
	eB = *(*int32)(unsafe.Add(a, _consts[154]))
	eC = *(*int32)(unsafe.Add(a, _consts[155]))
	ah = eC
	a3 = eB * 24
bu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if a3 != 0 {
		goto bv
	}
	eH = *(*int32)(unsafe.Add(a, _consts[155]))
	cD = *(*int32)(unsafe.Add(a, _consts[154]))
	w = eH + cD*24
	L = cD
bw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if L == 0 {
		goto t
	}
	cE = w - 24
	eI = int32(*(*uint8)(unsafe.Add(a, uint32(w-16))))
	if eI == 0 {
		goto u
	}
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	eJ = int32(*(*uint8)(unsafe.Add(a, uint32(cF)+76)))
	if eJ != 2 {
		goto t
	}
	ai = *(*int32)(unsafe.Add(a, uint32(w-4)))
	m.StepsLeft = b - 1
	Fn2881(m, cF)
	a = m.M
	b = m.StepsLeft
	eK = m.ExcPending
	if eK != 0 {
		d = l
		goto a
	}
	eL = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+4)))
	if eL&64 != 0 {
		goto v
	}
	eM = *(*int32)(unsafe.Add(a, uint32(ai)))
	cG = eM - 1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cG
	if cG != 0 {
		goto v
	}
	m.StepsLeft = b - 1
	Fn4610(m, ai)
	a = m.M
	b = m.StepsLeft
	eN = m.ExcPending
	if eN != 0 {
		d = l
		goto a
	}
v:
	eO = 11250920
	eP = *(*int32)(unsafe.Add(a, _consts[156]))
	*(*int32)(unsafe.Add(a, _consts[156])) = eP - 1
	cH = 24
	cI = L*cH - cH
	cJ = *(*int32)(unsafe.Add(a, _consts[155]))
	eQ = *(*int32)(unsafe.Add(a, _consts[157]))
	eR = *(*int32)(unsafe.Add(a, uint32(w-8)))
	cK = cJ + (eQ|eR)<<2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	if cI != cL {
		goto bx
	}
	eT = *(*int32)(unsafe.Add(a, uint32(w-12)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = eT
u:
	w = cE
	L = L - 1
	goto bw
bv:
	eD = int32(*(*uint8)(unsafe.Add(a, uint32(ah+8))))
	if eD == 0 {
		goto w
	}
	eE = *(*int32)(unsafe.Add(a, uint32(ah)))
	cB = *(*int32)(unsafe.Add(a, uint32(eE)+68))
	if cB == 0 {
		goto w
	}
	m.StepsLeft = b - 1
	eF = m.T0[cB].(func(*base.Module) int32)(m)
	a = m.M
	b = m.StepsLeft
	eG = m.ExcPending
	if eG != 0 {
		d = l
		goto a
	}
w:
	cC = 24
	ah = ah + cC
	a3 = a3 - cC
	goto bu
bx:
	cM = cL
by:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cN = cM + cJ
	cO = *(*int32)(unsafe.Add(a, uint32(cN)+12))
	if cO != cI {
		cM = cO
		goto by
	}
	eS = *(*int32)(unsafe.Add(a, uint32(w-12)))
	*(*int32)(unsafe.Add(a, uint32(cN)+12)) = eS
	goto u
bz:
	g = l
	cS = 0
	N = aV
	O = aW
	P = aX
	aj = aY
	Q = aZ
	I = a0
	R = a1
	ak = a2
	goto f
R:
	*(*int32)(unsafe.Add(a, uint32(a5)+4)) = 3
	*(*int32)(unsafe.Add(a, uint32(a5))) = cQ
	goto bz
M:
	*(*int32)(unsafe.Add(a, uint32(g)+1604)) = aj
	*(*int32)(unsafe.Add(a, uint32(g)+1600)) = Q
	*(*int32)(unsafe.Add(a, uint32(g)+1608)) = I
	*(*int32)(unsafe.Add(a, uint32(g)+1612)) = N
	*(*int32)(unsafe.Add(a, uint32(g)+1616)) = O
	*(*int32)(unsafe.Add(a, uint32(g)+1620)) = R
	*(*int32)(unsafe.Add(a, uint32(g)+1624)) = P
	eY = ak & 1
	*(*uint8)(unsafe.Add(a, uint32(g)+1631)) = uint8(eY)
	m.StepsLeft = b - 1
	Fn2273(m)
	a = m.M
	b = m.StepsLeft
	eZ = m.ExcPending
	if eZ != 0 {
		d = g
		goto a
	}
	goto N
bA:
	f = g
	cW = 0
	S = N
	T = O
	U = P
	J = e3
	al = Q
	V = I
	W = R
	am = ak
	goto e
O:
	*(*int32)(unsafe.Add(a, uint32(a6)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(a6))) = cU
	goto bA
I:
	*(*int32)(unsafe.Add(a, uint32(f)+1604)) = J
	*(*int32)(unsafe.Add(a, uint32(f)+1600)) = al
	*(*int32)(unsafe.Add(a, uint32(f)+1608)) = V
	*(*int32)(unsafe.Add(a, uint32(f)+1612)) = S
	*(*int32)(unsafe.Add(a, uint32(f)+1616)) = T
	*(*int32)(unsafe.Add(a, uint32(f)+1620)) = W
	*(*int32)(unsafe.Add(a, uint32(f)+1624)) = U
	e4 = am & 1
	*(*uint8)(unsafe.Add(a, uint32(f)+1631)) = uint8(e4)
	*(*int32)(unsafe.Add(a, _consts[158])) = 0
	cX = *(*int32)(unsafe.Add(a, _consts[159]))
	if cX != 0 {
		goto bB
	}
bC:
	cY = *(*int32)(unsafe.Add(a, _consts[160]))
	if cY != 0 {
		goto bD
	}
bE:
	cZ = *(*int32)(unsafe.Add(a, _consts[161]))
	if cZ != 0 {
		goto bF
	}
bG:
	goto J
bB:
	m.StepsLeft = b - 1
	Fn4476(m, cX)
	a = m.M
	b = m.StepsLeft
	e5 = m.ExcPending
	if e5 != 0 {
		d = f
		goto a
	}
	e6 = *(*int32)(unsafe.Add(a, _consts[159]))
	m.StepsLeft = b - 1
	Fn4610(m, e6)
	a = m.M
	b = m.StepsLeft
	e7 = m.ExcPending
	if e7 != 0 {
		d = f
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[159])) = 0
	goto bC
bD:
	m.StepsLeft = b - 1
	Fn4476(m, cY)
	a = m.M
	b = m.StepsLeft
	e8 = m.ExcPending
	if e8 != 0 {
		d = f
		goto a
	}
	e9 = *(*int32)(unsafe.Add(a, _consts[160]))
	m.StepsLeft = b - 1
	Fn4610(m, e9)
	a = m.M
	b = m.StepsLeft
	fa = m.ExcPending
	if fa != 0 {
		d = f
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[160])) = 0
	goto bE
bF:
	m.StepsLeft = b - 1
	Fn4476(m, cZ)
	a = m.M
	b = m.StepsLeft
	fb = m.ExcPending
	if fb != 0 {
		d = f
		goto a
	}
	fc = *(*int32)(unsafe.Add(a, _consts[161]))
	m.StepsLeft = b - 1
	Fn4610(m, fc)
	a = m.M
	b = m.StepsLeft
	fd = m.ExcPending
	if fd != 0 {
		d = f
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[161])) = 0
	goto bG
bH:
	h = f
	c4 = 0
	a9 = S
	ba = T
	bb = U
	bc = J
	an = fi
	bd = V
	be = W
	ao = am
	goto d
L:
	*(*int32)(unsafe.Add(a, uint32(a8)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(a8))) = c2
	goto bH
G:
	*(*int32)(unsafe.Add(a, uint32(h)+1600)) = an
	*(*int32)(unsafe.Add(a, uint32(h)+1604)) = bc
	*(*int32)(unsafe.Add(a, uint32(h)+1608)) = bd
	*(*int32)(unsafe.Add(a, uint32(h)+1612)) = a9
	*(*int32)(unsafe.Add(a, uint32(h)+1616)) = ba
	*(*int32)(unsafe.Add(a, uint32(h)+1620)) = be
	*(*int32)(unsafe.Add(a, uint32(h)+1624)) = bb
	c5 = 1
	fj = ao & c5
	*(*uint8)(unsafe.Add(a, uint32(h)+1631)) = uint8(fj)
	fk = int32(*(*uint8)(unsafe.Add(a, _consts[145])))
	m.StepsLeft = b - 1
	Fn4624(m, (fk|(ao^-1))&c5, 0)
	a = m.M
	b = m.StepsLeft
	fl = m.ExcPending
	if fl != 0 {
		d = h
		goto a
	}
	goto H
E:
	c6 = int32(fF)
	m.G0 = d
	c7 = *(*int32)(unsafe.Add(a, uint32(c6+4)))
	bf = *(*int32)(unsafe.Add(a, uint32(c6)))
	c8 = d + 12
	bg = 0
	c9 = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	if base.B2i32(c9 == bg)|base.B2i32(c8 == bg) == bg {
		goto bI
	}
	base.Wasm_trap_unreachable()
	for {
	}
bJ:
	if bh != 0 {
		goto bK
	}
	m.StepsLeft = b - 1
	Fn5958(m, bf, c7)
	a = m.M
	b = m.StepsLeft
	fA = m.ExcPending
	if fA != 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
bI:
	fr = *(*int32)(unsafe.Add(a, uint32(bf)))
	if fr == c8 {
		goto bL
	}
	bh = 0
bM:
	goto bJ
bL:
	bh = c9
	goto bM
bK:
	fs = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1631)))
	ft = *(*int32)(unsafe.Add(a, uint32(d)+1624))
	fu = *(*int32)(unsafe.Add(a, uint32(d)+1620))
	fv = *(*int32)(unsafe.Add(a, uint32(d)+1616))
	fw = *(*int32)(unsafe.Add(a, uint32(d)+1612))
	fx = *(*int32)(unsafe.Add(a, uint32(d)+1608))
	fy = *(*int32)(unsafe.Add(a, uint32(d)+1604))
	fz = *(*int32)(unsafe.Add(a, uint32(d)+1600))
	c = d
	bj = bh
	r = c7
	n = fw
	o = fv
	q = ft
	j = fy
	k = fz
	i = fx
	p = fu
	s = fs
	goto x
}
func Fn6061(m *base.Module, l0 float64, l1 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var bj, ex, h, bk, n, bl, aq, bm, g, Q, ey, c, bn, bo, bp, x int32
	var s, k, y, bq, ar, br, bs, R, as, S, bt, ez, eA, T, at, bu int32
	var eB, e, au, bv, z, av, bw, U, V, bx, by, bz, aw, ax, bA, bB int32
	var bC, bD, d, bE, bF, W, X, bG, bH, Y, bI, bJ, bK, bL, bM, bN int32
	var A, B, ay, eC, bO, bP, bQ, bR, eD, az, Z, aA, bS, aa, C, bT int32
	var bU, bV, bW, bX, bY, bZ, b0, aB, b1, aC, b2, b3, b4, b5, b6, ab int32
	var b7, b8, eE, aD, b9, ca, cb, cc, cd, D, t, E, ce, cf, cg, u int32
	var ch, ci, cj, eF, aE, eG, eH, eI, aF, ck, cl, cm, cn, aG, co, cp int32
	var eJ, cq, cr, cs, aH, ct, cu, cv, cw, eK, aI, cx, aJ, eL, aK, aL int32
	var cy, ac, eM, cz, ad, ae, cA, cB, cC, aM, aN, cD, l, cE, cF, cG int32
	var cH, F, cI, cJ, aO, cK, f, i, cL, cM, cN, cO, G, eN, af, ag int32
	var ah, cP, eO, cQ, eP, cR, ai, aj, aP, ak, cS, cT, cU, aQ, p, cV int32
	var al, aR, cW, am, cX, cY, cZ, c0, aS, c1, c2, c3, c4, c5, aT, v int32
	var c6, c7, c8, c9, w, aU, da, db, aV, dc, dd, de, j int32
	var q int64
	var df, dg, dh, di, dj, dk, dl, dm, dn, do, dp, dq, dr, ds, dt, du float64
	var dv, dw, dx, dy, dz, dA, dB, dC, r, an, dD, aW, dE, H, dF, aX float64
	var dG, aY, dH, dI, aZ, a0, a1, dJ, dK, dL, dM, dN, dO, eQ, dP, dQ float64
	var dR, dS, dT, eR, eS, eT, eU, a2, dU, eV, eW, a3, a4, a5, dV, dW float64
	var dX, eX, dY, dZ, eY, a6, a7, d0, eZ, I, d1, d2, J, d3, d4, K float64
	var d5, a8, d6, d7, L, o, d8, d9, e0, e1, e2, e3, a9, ea, e4, e5 float64
	var ba, eb, ec, N, ao, bb, ed, ee, O, bc, ef, bd, eg, eh, ei, e6 float64
	var e7, e8, e9, fa, fb, fc, fd, be, ej, ek, fe, ff, el, bf, em, fg float64
	var en, bg, eo, fh, fi, fj, fk, ep, P, eq, fl, bh, er, fm, fn, fo float64
	var fp, bi, es, et, fq, eu, ap, ev, ew, fr, fs float64
	bj = 0
	ex = m.G0
	h = ex - 48
	m.G0 = h
	q = base.I64_reinterpret_f64(l0)
	bk = base.I32_wrap_i64(int64(uint64(q) >> 32))
	n = bk & 2147483647
	if uint32(n) <= 1074752122 {
		goto t
	}
	if uint32(n) <= 1075594811 {
		goto u
	}
	if 1094263290 < uint32(n) {
		goto v
	}
g:
	r = base.F64_add(base.F64_add(base.F64_mul(l0, float64(0.6366197723675814)), float64(6.755399441055744e+15)), float64(-6.755399441055744e+15))
	an = base.F64_add(l0, base.F64_mul(r, float64(-1.5707963267341256)))
	dD = base.F64_mul(r, float64(6.077100506506192e-11))
	aW = base.F64_sub(an, dD)
	*(*float64)(unsafe.Add(a, uint32(l1))) = aW
	bl = int32(uint32(n) >> 20)
	if bl-base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(aW))>>52))&2047 < 17 {
		aZ = aW
		a0 = an
		a1 = dD
		goto i
	}
	dE = base.F64_mul(r, float64(6.077100506303966e-11))
	H = base.F64_sub(an, dE)
	dF = base.F64_sub(base.F64_mul(r, float64(2.0222662487959506e-21)), base.F64_sub(base.F64_sub(an, H), dE))
	aX = base.F64_sub(H, dF)
	*(*float64)(unsafe.Add(a, uint32(l1))) = aX
	if bl-base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(aX))>>52))&2047 < 50 {
		goto w
	}
	dG = base.F64_mul(r, float64(2.0222662487111665e-21))
	aY = base.F64_sub(H, dG)
	dH = base.F64_sub(base.F64_mul(r, float64(8.4784276603689e-32)), base.F64_sub(base.F64_sub(H, aY), dG))
	dI = base.F64_sub(aY, dH)
	*(*float64)(unsafe.Add(a, uint32(l1))) = dI
	aZ = dI
	a0 = aY
	a1 = dH
i:
	*(*float64)(unsafe.Add(a, uint32(l1)+8)) = base.F64_sub(base.F64_sub(a0, aZ), a1)
	j = base.I32_trunc_sat_f64_s(r)
a:
	m.G0 = h + 48
	m.StepsLeft = b
	return j
v:
	if 2146435072 <= uint32(n) {
		goto x
	}
	dK = base.F64_reinterpret_i64(q&4503599627370495 | 4710765210229538816)
	dL = base.F64_convert_i32_s(base.I32_trunc_sat_f64_s(dK))
	*(*float64)(unsafe.Add(a, uint32(h)+16)) = dL
	dM = float64(1.6777216e+07)
	dN = base.F64_mul(base.F64_sub(dK, dL), dM)
	dO = base.F64_convert_i32_s(base.I32_trunc_sat_f64_s(dN))
	*(*float64)(unsafe.Add(a, uint32(h)+24)) = dO
	*(*float64)(unsafe.Add(a, uint32(h)+32)) = base.F64_mul(base.F64_sub(dN, dO), dM)
	aq = h + 32
	bm = 4
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = bm - 1
	eQ = *(*float64)(unsafe.Add(a, uint32(aq)))
	if base.F64_eq(eQ, float64(0)) != 0 {
		aq = aq - 8
		bm = g
		goto y
	}
	Q = h + 16
	ey = m.G0
	c = ey - 560
	m.G0 = c
	bn = int32(uint32(n)>>20) - 1046
	bo = base.I32_div_s(bn-3, int32(24))
	bp = 0
	if bp < bo {
		goto z
	}
	x = bp
A:
	s = x*-24 + bn
	k = *(*int32)(unsafe.Add(a, _consts[162]))
	y = g - 1
	bq = k + y
	if bq < 0 {
		goto j
	}
	ar = x - y
	if bq != 0 {
		goto B
	}
	at = ar
	bu = bj
C:
	if at < 0 {
		goto D
	}
	eB = *(*int32)(unsafe.Add(a, uint32(at<<2)+uint32(_consts[163])))
	dR = base.F64_convert_i32_s(eB)
E:
	*(*float64)(unsafe.Add(a, uint32(c+320+bu<<3))) = dR
j:
	e = s - 24
	au = 0
	if au < k {
		goto F
	}
	bv = au
G:
	z = au
	av = g<<3 + c + 304
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if g <= 0 {
		goto I
	}
	bw = 0
	dS = float64(0)
	if y != 0 {
		goto J
	}
	dU = dS
	ax = bw
K:
	bA = 3
	eV = *(*float64)(unsafe.Add(a, uint32(Q+ax<<(uint(bA)%32))))
	eW = *(*float64)(unsafe.Add(a, uint32(c+320+(z+y-ax)<<(uint(bA)%32))))
	a3 = base.F64_add(base.F64_mul(eV, eW), dU)
k:
	*(*float64)(unsafe.Add(a, uint32(c+z<<3))) = a3
	if z != bv {
		z = z + 1
		av = av + 8
		goto H
	}
	bB = 48 - s
	bC = c + 476
	bD = 2
	d = k
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bE = d << 3
	a4 = *(*float64)(unsafe.Add(a, uint32(c+bE)))
	if d <= 0 {
		I = a4
		goto l
	}
	bF = 0
	if d == 1 {
		goto M
	}
	a5 = a4
	W = bE + (c - 16)
	X = c + 480
	bG = bF
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dV = float64(5.960464477539063e-08)
	dW = base.F64_convert_i32_s(base.I32_trunc_sat_f64_s(base.F64_mul(a5, dV)))
	dX = float64(-1.6777216e+07)
	*(*int32)(unsafe.Add(a, uint32(X))) = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_mul(dW, dX), a5))
	bH = 8
	eX = *(*float64)(unsafe.Add(a, uint32(W+bH)))
	dY = base.F64_add(eX, dW)
	dZ = base.F64_convert_i32_s(base.I32_trunc_sat_f64_s(base.F64_mul(dY, dV)))
	*(*int32)(unsafe.Add(a, uint32(X+4))) = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_mul(dZ, dX), dY))
	eY = *(*float64)(unsafe.Add(a, uint32(W)))
	a6 = base.F64_add(eY, dZ)
	Y = bG + 2
	if d&2147483646 != Y {
		a5 = a6
		W = W - 16
		X = X + bH
		bG = Y
		goto N
	}
	if d&1 == 0 {
		I = a6
		goto l
	}
	a7 = a6
	bI = Y
	bJ = d - Y
O:
	d0 = base.F64_convert_i32_s(base.I32_trunc_sat_f64_s(base.F64_mul(a7, float64(5.960464477539063e-08))))
	*(*int32)(unsafe.Add(a, uint32(c+480+bI<<2))) = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_mul(d0, float64(-1.6777216e+07)), a7))
	eZ = *(*float64)(unsafe.Add(a, uint32(c+bJ<<3-8)))
	I = base.F64_add(eZ, d0)
l:
	if 1024 <= e {
		goto P
	}
	if -1023 < e {
		J = I
		A = e
		goto b
	}
	d2 = base.F64_mul(I, float64(2.004168360008973e-292))
	if 4294965304 < uint32(e) {
		goto Q
	}
	bM = -2960
	if uint32(e) <= uint32(bM) {
		goto R
	}
	bN = e
S:
	J = base.F64_mul(d2, float64(2.004168360008973e-292))
	A = bN + 1938
b:
	d3 = base.F64_mul(J, base.F64_reinterpret_i64(base.I64_extend_i32_u(A+1023)<<52))
	d4 = base.F64_add(base.F64_mul(base.F64_floor(base.F64_mul(d3, float64(0.125))), float64(-8)), d3)
	B = base.I32_trunc_sat_f64_s(d4)
	K = base.F64_sub(d4, base.F64_convert_i32_s(B))
	ay = 0
	eC = base.B2i32(e <= ay)
	if eC == ay {
		goto T
	}
	if e != 0 {
		goto U
	}
	eD = *(*int32)(unsafe.Add(a, uint32(d<<2+c+476)))
	az = B
	Z = eD >> 23
V:
	if Z <= 0 {
		o = K
		t = Z
		E = az
		goto c
	}
	aA = Z
	bS = az
W:
	if d <= 0 {
		ab = 1
		goto h
	}
	aa = 0
	if d != 1 {
		goto X
	}
	b2 = aa
	b3 = aa
Y:
	b4 = c + 480 + b2<<2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	if b3 != 0 {
		goto Z
	}
	if b5 == 0 {
		ab = 1
		goto h
	}
	b6 = 16777216
aa:
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 - b5
	ab = 0
h:
	if e <= ay {
		goto m
	}
	switch s - 25 {
	case 0:
		b7 = 8388607
		goto n
	case 1:
		goto ab
	default:
	}
m:
	aD = bS + 1
	if aA != 2 {
		o = K
		t = aA
		E = aD
		goto c
	}
	d5 = base.F64_sub(float64(1), K)
	b9 = 2
	if ab != 0 {
		o = d5
		t = b9
		E = aD
		goto c
	}
	a8 = float64(1)
	if 1024 <= e {
		goto ac
	}
	if -1023 < e {
		L = a8
		D = e
		goto d
	}
	d7 = base.F64_mul(a8, float64(2.004168360008973e-292))
	if 4294965304 < uint32(e) {
		goto ad
	}
	cc = -2960
	if uint32(e) <= uint32(cc) {
		goto ae
	}
	cd = e
af:
	L = base.F64_mul(d7, float64(2.004168360008973e-292))
	D = cd + 1938
d:
	o = base.F64_sub(d5, base.F64_mul(L, base.F64_reinterpret_i64(base.I64_extend_i32_u(D+1023)<<52)))
	t = b9
	E = aD
c:
	if base.F64_eq(o, float64(0)) != 0 {
		goto ag
	}
	l = 24 - s
	if 1024 <= l {
		goto ah
	}
	if -1023 < l {
		N = o
		F = l
		goto e
	}
	ec = base.F64_mul(o, float64(2.004168360008973e-292))
	if 4294965304 < uint32(l) {
		goto ai
	}
	cG = -2960
	if uint32(l) <= uint32(cG) {
		goto aj
	}
	cH = l
ak:
	N = base.F64_mul(ec, float64(2.004168360008973e-292))
	F = cH + 1938
e:
	ao = base.F64_mul(N, base.F64_reinterpret_i64(base.I64_extend_i32_u(F+1023)<<52))
	if base.F64_ge(ao, float64(1.6777216e+07)) != 0 {
		goto al
	}
	cJ = base.I32_trunc_sat_f64_s(ao)
	aO = d
	cK = e
am:
	*(*int32)(unsafe.Add(a, uint32(c+480+aO<<2))) = cJ
	f = aO
	i = cK
an:
	if 0 <= f {
		goto ao
	}
ap:
	if f < 0 {
		goto aq
	}
	cZ = 3
	if f&cZ == cZ {
		goto ar
	}
	c0 = 3
	em = float64(0)
	aS = c + 160 + f<<(uint(c0)%32)
	c1 = f
	c2 = (f + 1) & c0
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c3 = 1
	c4 = c1 - c3
	fg = *(*float64)(unsafe.Add(a, uint32(aS)))
	en = base.F64_add(em, fg)
	c5 = c2 - c3
	if c5 != 0 {
		em = en
		aS = aS - 8
		c1 = c4
		c2 = c5
		goto as
	}
	bg = en
	aT = c4
at:
	if uint32(f) < 3 {
		P = bg
		goto o
	}
	eo = bg
	v = aT<<3 + c + 136
	c6 = aT + 1
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fh = *(*float64)(unsafe.Add(a, uint32(v+24)))
	fi = *(*float64)(unsafe.Add(a, uint32(v+16)))
	fj = *(*float64)(unsafe.Add(a, uint32(v+8)))
	fk = *(*float64)(unsafe.Add(a, uint32(v)))
	ep = base.F64_add(base.F64_add(base.F64_add(base.F64_add(eo, fh), fi), fj), fk)
	c7 = c6 - 4
	if c7 != 0 {
		eo = ep
		v = v - 32
		c6 = c7
		goto au
	}
	P = ep
o:
	if t != 0 {
		goto av
	}
	eq = P
aw:
	*(*float64)(unsafe.Add(a, uint32(h))) = eq
	fl = *(*float64)(unsafe.Add(a, uint32(c)+160))
	bh = base.F64_sub(fl, P)
	if f <= 0 {
		ap = bh
		goto p
	}
	c8 = 3
	c9 = f & c8
	if uint32(c8) <= uint32(f-1) {
		goto ax
	}
	es = bh
	db = 1
ay:
	et = es
	aV = c + 160 + db<<3
	dc = c9
az:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fq = *(*float64)(unsafe.Add(a, uint32(aV)))
	eu = base.F64_add(et, fq)
	dd = dc - 1
	if dd != 0 {
		et = eu
		aV = aV + 8
		dc = dd
		goto az
	}
	ap = eu
p:
	if t != 0 {
		goto aA
	}
	ev = ap
aB:
	*(*float64)(unsafe.Add(a, uint32(h)+8)) = ev
	m.G0 = c + 560
	de = E & 7
	ew = *(*float64)(unsafe.Add(a, uint32(h)))
	if q < 0 {
		goto aC
	}
	*(*float64)(unsafe.Add(a, uint32(l1))) = ew
	fs = *(*float64)(unsafe.Add(a, uint32(h)+8))
	*(*float64)(unsafe.Add(a, uint32(l1)+8)) = fs
	j = de
	goto a
t:
	if bk&1048575 == 598523 {
		goto g
	}
	if uint32(n) <= 1073928572 {
		goto aD
	}
	if 0 <= q {
		goto aE
	}
	do = base.F64_add(l0, float64(3.1415926534682512))
	dp = float64(1.2154201013012384e-10)
	dq = base.F64_add(do, dp)
	*(*float64)(unsafe.Add(a, uint32(l1))) = dq
	*(*float64)(unsafe.Add(a, uint32(l1)+8)) = base.F64_add(base.F64_sub(do, dq), dp)
	j = -2
	goto a
aD:
	if !(0 <= q) {
		di = base.F64_add(l0, float64(1.5707963267341256))
		dj = float64(6.077100506506192e-11)
		dk = base.F64_add(di, dj)
		*(*float64)(unsafe.Add(a, uint32(l1))) = dk
		*(*float64)(unsafe.Add(a, uint32(l1)+8)) = base.F64_add(base.F64_sub(di, dk), dj)
		j = -1
		goto a
	}
	df = base.F64_add(l0, float64(-1.5707963267341256))
	dg = float64(-6.077100506506192e-11)
	dh = base.F64_add(df, dg)
	*(*float64)(unsafe.Add(a, uint32(l1))) = dh
	*(*float64)(unsafe.Add(a, uint32(l1)+8)) = base.F64_add(base.F64_sub(df, dh), dg)
	j = 1
	goto a
aE:
	dl = base.F64_add(l0, float64(-3.1415926534682512))
	dm = float64(-1.2154201013012384e-10)
	dn = base.F64_add(dl, dm)
	*(*float64)(unsafe.Add(a, uint32(l1))) = dn
	*(*float64)(unsafe.Add(a, uint32(l1)+8)) = base.F64_add(base.F64_sub(dl, dn), dm)
	j = 2
	goto a
u:
	if uint32(n) <= 1075183036 {
		goto aF
	}
	if n == 1075388923 {
		goto g
	}
	if 0 <= q {
		goto aG
	}
	dA = base.F64_add(l0, float64(6.2831853069365025))
	dB = float64(2.430840202602477e-10)
	dC = base.F64_add(dA, dB)
	*(*float64)(unsafe.Add(a, uint32(l1))) = dC
	*(*float64)(unsafe.Add(a, uint32(l1)+8)) = base.F64_add(base.F64_sub(dA, dC), dB)
	j = -4
	goto a
aF:
	if n == 1074977148 {
		goto g
	}
	if !(0 <= q) {
		du = base.F64_add(l0, float64(4.712388980202377))
		dv = float64(1.8231301519518578e-10)
		dw = base.F64_add(du, dv)
		*(*float64)(unsafe.Add(a, uint32(l1))) = dw
		*(*float64)(unsafe.Add(a, uint32(l1)+8)) = base.F64_add(base.F64_sub(du, dw), dv)
		j = -3
		goto a
	}
	dr = base.F64_add(l0, float64(-4.712388980202377))
	ds = float64(-1.8231301519518578e-10)
	dt = base.F64_add(dr, ds)
	*(*float64)(unsafe.Add(a, uint32(l1))) = dt
	*(*float64)(unsafe.Add(a, uint32(l1)+8)) = base.F64_add(base.F64_sub(dr, dt), ds)
	j = 3
	goto a
aG:
	dx = base.F64_add(l0, float64(-6.2831853069365025))
	dy = float64(-2.430840202602477e-10)
	dz = base.F64_add(dx, dy)
	*(*float64)(unsafe.Add(a, uint32(l1))) = dz
	*(*float64)(unsafe.Add(a, uint32(l1)+8)) = base.F64_add(base.F64_sub(dx, dz), dy)
	j = 4
	goto a
w:
	aZ = aX
	a0 = H
	a1 = dF
	goto i
x:
	dJ = base.F64_sub(l0, l0)
	*(*float64)(unsafe.Add(a, uint32(l1))) = dJ
	*(*float64)(unsafe.Add(a, uint32(l1)+8)) = dJ
	j = 0
	goto a
z:
	x = bo
	goto A
B:
	br = g + k
	bs = 2
	R = c + 320
	as = bj
	S = x<<(uint(bs)%32) - g<<(uint(bs)%32) + 10417080
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bt = ar + as
	if 0 <= bt {
		goto aI
	}
	dP = float64(0)
aJ:
	*(*float64)(unsafe.Add(a, uint32(R))) = dP
	if -1 <= bt {
		goto aK
	}
	dQ = float64(0)
aL:
	*(*float64)(unsafe.Add(a, uint32(R+8))) = dQ
	T = as + 2
	if br&-2 != T {
		R = R + 16
		as = T
		S = S + 8
		goto aH
	}
	if br&1 == 0 {
		goto j
	}
	at = ar + T
	bu = T
	goto C
aI:
	ez = *(*int32)(unsafe.Add(a, uint32(S-4)))
	dP = base.F64_convert_i32_s(ez)
	goto aJ
aK:
	eA = *(*int32)(unsafe.Add(a, uint32(S)))
	dQ = base.F64_convert_i32_s(eA)
	goto aL
D:
	dR = float64(0)
	goto E
F:
	bv = k
	goto G
I:
	a3 = float64(0)
	goto k
J:
	dT = dS
	U = av
	V = Q
	bx = bw
aM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	by = 8
	eR = *(*float64)(unsafe.Add(a, uint32(V+by)))
	eS = *(*float64)(unsafe.Add(a, uint32(U)))
	eT = *(*float64)(unsafe.Add(a, uint32(V)))
	eU = *(*float64)(unsafe.Add(a, uint32(U+by)))
	a2 = base.F64_add(base.F64_mul(eR, eS), base.F64_add(base.F64_mul(eT, eU), dT))
	bz = 16
	aw = bx + 2
	if g&2147483646 != aw {
		dT = a2
		U = U - bz
		V = V + bz
		bx = aw
		goto aM
	}
	if g&1 == 0 {
		a3 = a2
		goto k
	}
	dU = a2
	ax = aw
	goto K
M:
	a7 = a4
	bI = bF
	bJ = d
	goto O
P:
	d1 = base.F64_mul(I, float64(8.98846567431158e+307))
	if uint32(e) < 2047 {
		goto aN
	}
	bK = 3069
	if uint32(bK) <= uint32(e) {
		goto aO
	}
	bL = e
aP:
	J = base.F64_mul(d1, float64(8.98846567431158e+307))
	A = bL - 2046
	goto b
aN:
	J = d1
	A = e - 1023
	goto b
aO:
	bL = bK
	goto aP
Q:
	J = d2
	A = e + 969
	goto b
R:
	bN = bM
	goto S
U:
	if base.F64_ge(K, float64(0.5)) != 0 {
		aA = 2
		bS = B
		goto W
	}
	o = K
	t = 0
	E = B
	goto c
T:
	bO = d<<2 + c + 476
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = bP >> (uint(bB) % 32)
	bR = bP - bQ<<(uint(bB)%32)
	*(*int32)(unsafe.Add(a, uint32(bO))) = bR
	az = bQ + B
	Z = bR >> (uint(47-s) % 32)
	goto V
X:
	C = c + 480
	bT = aa
	bU = aa
aQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bV = *(*int32)(unsafe.Add(a, uint32(C)))
	if bU != 0 {
		goto aR
	}
	if bV == 0 {
		goto aS
	}
	bW = 16777216
aT:
	*(*int32)(unsafe.Add(a, uint32(C))) = bW - bV
	bX = 0
aU:
	bY = C + 4
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	if bX != 0 {
		goto aV
	}
	b0 = 16777215
aW:
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 - bZ
	aB = 1
	b1 = 0
aX:
	aC = bT + 2
	if d&2147483646 != aC {
		C = C + 8
		bT = aC
		bU = aB
		goto aQ
	}
	if d&1 == 0 {
		ab = b1
		goto h
	}
	b2 = aC
	b3 = aB
	goto Y
aS:
	bX = 1
	goto aU
aR:
	bW = 16777215
	goto aT
aY:
	aB = 0
	b1 = 1
	goto aX
aV:
	if bZ == 0 {
		goto aY
	}
	b0 = 16777216
	goto aW
Z:
	b6 = 16777215
	goto aa
n:
	b8 = d<<2 + c + 476
	eE = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = eE & b7
	goto m
ab:
	b7 = 4194303
	goto n
ac:
	d6 = base.F64_mul(a8, float64(8.98846567431158e+307))
	if uint32(e) < 2047 {
		goto aZ
	}
	ca = 3069
	if uint32(ca) <= uint32(e) {
		goto a0
	}
	cb = e
a1:
	L = base.F64_mul(d6, float64(8.98846567431158e+307))
	D = cb - 2046
	goto d
aZ:
	L = d6
	D = e - 1023
	goto d
a0:
	cb = ca
	goto a1
ad:
	L = d7
	D = e + 969
	goto d
ae:
	cd = cc
	goto af
ag:
	if d <= k {
		goto q
	}
	ce = d - k
	cf = ce & 3
	cg = 0
	if uint32(k-d) <= 4294967292 {
		goto a2
	}
	cm = cg
	cn = d
a3:
	aG = bC + cn<<2
	co = cm
	cp = cf
a4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(aG)))
	cq = eJ | co
	cr = cp - 1
	if cr != 0 {
		aG = aG - 4
		co = cq
		cp = cr
		goto a4
	}
	cs = cq
a5:
	if cs == 0 {
		goto q
	}
	aH = d<<2 + c + 476
	ct = d
	cu = e
a6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cv = ct - 1
	cw = cu - 24
	eK = *(*int32)(unsafe.Add(a, uint32(aH)))
	if eK == 0 {
		aH = aH - 4
		ct = cv
		cu = cw
		goto a6
	}
	f = cv
	i = cw
	goto an
q:
	aI = bC + k<<(uint(bD)%32)
	cx = d
a7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aJ = cx + 1
	eL = *(*int32)(unsafe.Add(a, uint32(aI)))
	if eL == 0 {
		aI = aI - 4
		cx = aJ
		goto a7
	}
	aK = d
	aL = c + 312 + (d+g)<<3
a8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cy = aK + g
	ac = aK + 1
	eM = *(*int32)(unsafe.Add(a, uint32(x<<(uint(bD)%32)+10417072+ac<<2)))
	*(*float64)(unsafe.Add(a, uint32(c+320+cy<<3))) = base.F64_convert_i32_s(eM)
	if g <= 0 {
		goto a9
	}
	cz = 0
	d8 = float64(0)
	if y != 0 {
		goto ba
	}
	ea = d8
	aN = cz
bb:
	cD = 3
	e4 = *(*float64)(unsafe.Add(a, uint32(Q+aN<<(uint(cD)%32))))
	e5 = *(*float64)(unsafe.Add(a, uint32(c+320+(cy-aN)<<(uint(cD)%32))))
	ba = base.F64_add(base.F64_mul(e4, e5), ea)
r:
	*(*float64)(unsafe.Add(a, uint32(c+ac<<3))) = ba
	if ac < aJ {
		aK = ac
		aL = aL + 8
		goto a8
	}
	d = aJ
	goto L
a2:
	u = c + 464 + d<<2
	ch = cg
	ci = d
	cj = ce & -4
bc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eF = *(*int32)(unsafe.Add(a, uint32(u)))
	aE = 4
	eG = *(*int32)(unsafe.Add(a, uint32(u+aE)))
	eH = *(*int32)(unsafe.Add(a, uint32(u+8)))
	eI = *(*int32)(unsafe.Add(a, uint32(u+12)))
	aF = eF | (eG | (eH | (eI | ch)))
	ck = ci - aE
	cl = cj - aE
	if cl != 0 {
		u = u - 16
		ch = aF
		ci = ck
		cj = cl
		goto bc
	}
	if cf == 0 {
		cs = aF
		goto a5
	}
	cm = aF
	cn = ck
	goto a3
a9:
	ba = float64(0)
	goto r
ba:
	d9 = d8
	ad = aL
	ae = Q
	cA = cz
bd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cB = 8
	e0 = *(*float64)(unsafe.Add(a, uint32(ae+cB)))
	e1 = *(*float64)(unsafe.Add(a, uint32(ad)))
	e2 = *(*float64)(unsafe.Add(a, uint32(ae)))
	e3 = *(*float64)(unsafe.Add(a, uint32(ad+cB)))
	a9 = base.F64_add(base.F64_mul(e0, e1), base.F64_add(base.F64_mul(e2, e3), d9))
	cC = 16
	aM = cA + 2
	if g&2147483646 != aM {
		d9 = a9
		ad = ad - cC
		ae = ae + cC
		cA = aM
		goto bd
	}
	if g&1 == 0 {
		ba = a9
		goto r
	}
	ea = a9
	aN = aM
	goto bb
ah:
	eb = base.F64_mul(o, float64(8.98846567431158e+307))
	if uint32(l) < 2047 {
		goto be
	}
	cE = 3069
	if uint32(cE) <= uint32(l) {
		goto bf
	}
	cF = l
bg:
	N = base.F64_mul(eb, float64(8.98846567431158e+307))
	F = cF - 2046
	goto e
be:
	N = eb
	F = l - 1023
	goto e
bf:
	cF = cE
	goto bg
ai:
	N = ec
	F = l + 969
	goto e
aj:
	cH = cG
	goto ak
al:
	cI = base.I32_trunc_sat_f64_s(base.F64_mul(ao, float64(5.960464477539063e-08)))
	*(*int32)(unsafe.Add(a, uint32(c+480+d<<2))) = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_mul(base.F64_convert_i32_s(cI), float64(-1.6777216e+07)), ao))
	cJ = cI
	aO = d + 1
	cK = s
	goto am
ao:
	bb = float64(1)
	if 1024 <= i {
		goto bh
	}
	if -1023 < i {
		O = bb
		G = i
		goto f
	}
	ee = base.F64_mul(bb, float64(2.004168360008973e-292))
	if 4294965304 < uint32(i) {
		goto bi
	}
	cN = -2960
	if uint32(i) <= uint32(cN) {
		goto bj
	}
	cO = i
bk:
	O = base.F64_mul(ee, float64(2.004168360008973e-292))
	G = cO + 1938
f:
	bc = base.F64_mul(O, base.F64_reinterpret_i64(base.I64_extend_i32_u(G+1023)<<52))
	if f&1 != 0 {
		goto bl
	}
	eN = *(*int32)(unsafe.Add(a, uint32(c+480+f<<2)))
	*(*float64)(unsafe.Add(a, uint32(c+f<<3))) = base.F64_mul(bc, base.F64_convert_i32_s(eN))
	ef = base.F64_mul(bc, float64(5.960464477539063e-08))
	af = f - 1
bm:
	if f != 0 {
		goto bn
	}
bo:
	ai = f
	aj = c + f<<3
bp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aP = f - ai
	if k < aP {
		goto bq
	}
	ak = aP
br:
	if ak < 0 {
		goto bs
	}
	cS = ak + 1
	cT = 3
	cU = cS & cT
	if uint32(ak) < uint32(cT) {
		goto bt
	}
	aQ = 0
	ei = float64(0)
	p = aQ
	cV = aQ
bu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e6 = *(*float64)(unsafe.Add(a, uint32(p)+uint32(_consts[164])))
	al = p + aj
	e7 = *(*float64)(unsafe.Add(a, uint32(al+24)))
	e8 = *(*float64)(unsafe.Add(a, uint32(p)+uint32(_consts[165])))
	e9 = *(*float64)(unsafe.Add(a, uint32(al+16)))
	fa = *(*float64)(unsafe.Add(a, uint32(p)+uint32(_consts[166])))
	fb = *(*float64)(unsafe.Add(a, uint32(al+8)))
	fc = *(*float64)(unsafe.Add(a, uint32(p)+uint32(_consts[167])))
	fd = *(*float64)(unsafe.Add(a, uint32(al)))
	be = base.F64_add(base.F64_mul(e6, e7), base.F64_add(base.F64_mul(e8, e9), base.F64_add(base.F64_mul(fa, fb), base.F64_add(base.F64_mul(fc, fd), ei))))
	aR = cV - 4
	if aQ-cS&-4 != aR {
		ei = be
		p = p + 32
		cV = aR
		goto bu
	}
	if cU == 0 {
		bf = be
		goto s
	}
	ej = be
	cW = 0 - aR
bv:
	ek = ej
	am = cW << 3
	cX = cU
bw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fe = *(*float64)(unsafe.Add(a, uint32(am)+uint32(_consts[167])))
	ff = *(*float64)(unsafe.Add(a, uint32(am+aj)))
	el = base.F64_add(base.F64_mul(fe, ff), ek)
	cY = cX - 1
	if cY != 0 {
		ek = el
		am = am + 8
		cX = cY
		goto bw
	}
	bf = el
s:
	*(*float64)(unsafe.Add(a, uint32(c+160+aP<<3))) = bf
	if 0 < ai {
		ai = ai - 1
		aj = aj - 8
		goto bp
	}
	goto ap
bh:
	ed = base.F64_mul(bb, float64(8.98846567431158e+307))
	if uint32(i) < 2047 {
		goto bx
	}
	cL = 3069
	if uint32(cL) <= uint32(i) {
		goto by
	}
	cM = i
bz:
	O = base.F64_mul(ed, float64(8.98846567431158e+307))
	G = cM - 2046
	goto f
bx:
	O = ed
	G = i - 1023
	goto f
by:
	cM = cL
	goto bz
bi:
	O = ee
	G = i + 969
	goto f
bj:
	cO = cN
	goto bk
bl:
	ef = bc
	af = f
	goto bm
bn:
	bd = ef
	ag = af<<2 + c + 476
	ah = af<<3 + c - 8
	cP = af + 1
bA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eg = float64(5.960464477539063e-08)
	eh = base.F64_mul(bd, eg)
	eO = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*float64)(unsafe.Add(a, uint32(ah))) = base.F64_mul(eh, base.F64_convert_i32_s(eO))
	cQ = 8
	eP = *(*int32)(unsafe.Add(a, uint32(ag+4)))
	*(*float64)(unsafe.Add(a, uint32(ah+cQ))) = base.F64_mul(bd, base.F64_convert_i32_s(eP))
	cR = cP - 2
	if cR != 0 {
		bd = base.F64_mul(eh, eg)
		ag = ag - cQ
		ah = ah - 16
		cP = cR
		goto bA
	}
	goto bo
bq:
	ak = k
	goto br
bs:
	bf = float64(0)
	goto s
bt:
	ej = float64(0)
	cW = 0
	goto bv
aq:
	P = float64(0)
	goto o
ar:
	bg = float64(0)
	aT = f
	goto at
av:
	eq = base.F64_neg(P)
	goto aw
ax:
	er = bh
	w = c + 192
	aU = 0
bB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fm = *(*float64)(unsafe.Add(a, uint32(w-24)))
	fn = *(*float64)(unsafe.Add(a, uint32(w-16)))
	fo = *(*float64)(unsafe.Add(a, uint32(w-8)))
	fp = *(*float64)(unsafe.Add(a, uint32(w)))
	bi = base.F64_add(base.F64_add(base.F64_add(base.F64_add(er, fm), fn), fo), fp)
	da = aU + 4
	if f&2147483644 != da {
		er = bi
		w = w + 32
		aU = da
		goto bB
	}
	if c9 == 0 {
		ap = bi
		goto p
	}
	es = bi
	db = aU + 5
	goto ay
aA:
	ev = base.F64_neg(ap)
	goto aB
aC:
	*(*float64)(unsafe.Add(a, uint32(l1))) = base.F64_neg(ew)
	fr = *(*float64)(unsafe.Add(a, uint32(h)+8))
	*(*float64)(unsafe.Add(a, uint32(l1)+8)) = base.F64_neg(fr)
	j = 0 - de
	goto a
}
func Fn6115(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var V, dP, az, dQ, b3, s, dR, aA, dS, dT, dU, dV, b4, i, c, d int32
	var K, L, p, q, u, N, W, dW, aZ, b5, b6, dX, a0, b7, b8, a1 int32
	var dY, dZ, d0, d1, a2, b9, ca, cb, d2, a3, d3, a4, cc, cd, d4, a5 int32
	var d5, d6, d7, d8, aB, a6, d9, ea, eb, ec, aC, aD, ed, ee, ef, eg int32
	var ce, eh, a7, ei, ej, f, v, X, a8, cf, cg, ch, ci, cj, ck, cl int32
	var a9, ba, Y, aE, bb, bc, ek, cm, g, h, r, D, Z, bd, el, cn int32
	var co, be, em, cp, cq, O, e, aa, en, P, w, cr, cs, eo, bf, ct int32
	var cu, bg, ep, eq, er, es, bh, cv, cw, cx, et, aF, eu, bi, cy, cz int32
	var cA, ev, ew, ex, ey, cB, cC, ez, bj, bk, aG, eA, cD, cE, cF, cG int32
	var cH, cI, aH, eB, eC, eD, cJ, eE, eF, eG, eH, x, ab, aI, cK, Q int32
	var eI, cL, cM, eJ, bl, E, cN, cO, ac, cP, aJ, cQ, R, eK, cR, ad int32
	var ae, eL, z, af, eM, eN, bm, bn, cS, eO, bo, cT, t, bp, cU, aK int32
	var aL, cV, cW, cX, bq, cY, cZ, c0, br, bs, ag, eP, ah, c1, c2, c3 int32
	var A, bt, ai, bu, eQ, eR, eS, eT, bv, eU, S, c4, aj, aM, bw, bx int32
	var by, c5, c6, c7, eV, c8, eW, c9, da, db, aN, dc, bz, aO, dd, de int32
	var df, dg, F, eX, aP, dh, di, dj, dk, dl, eY, dm, dn, do, T, bA int32
	var aQ, bB, eZ, e0, e1, e2, bC, e3, bD, dp, dq, dr, aR, bE, e4, e5 int32
	var e6, e7, bF, e8, bG, e9, fa, fb, fc, ds, fd, aS, aT, ak, y, B int32
	var dt, du, dv, fe, ff, j, k, l, fg, fh, bH, bI, bJ, bK, bL, bM int32
	var bN, bO, bP, bQ, dw, dx, G, H, I, dy, aU, aV, aW, al, dz, dA int32
	var dB, am, an, ao, ap int32
	var o, bR, fi, fj, bS, fk, fl, bT, fm, fn, bU, aq, fo, ar, fp, fq int64
	var C, n, as, at, bV, dC, J, dD, bW, bX, fr, fs, dE, bY, bZ, dF int64
	var ft, dG, b0, dH, au, av, aX, dI, aw, dJ, dK, b1, fu, fv, fw, dL int64
	var aY, dM, U, dN, ax, ay, fx, fy, dO, fz, b2 int64
	_, _, _, _, _, _, _ = dT, el, em, en, eI, eJ, eN
	V = 0
	dP = m.G0
	az = dP - 16
	m.G0 = az
	*(*int32)(unsafe.Add(a, uint32(az)+12)) = l2
	dQ = m.G0
	b3 = 112
	s = dQ - b3
	m.G0 = s
	base.MemoryFill(m, s, V, b3)
	*(*int32)(unsafe.Add(a, uint32(s)+68)) = l0
	*(*int32)(unsafe.Add(a, uint32(s)+40)) = l0
	*(*int32)(unsafe.Add(a, uint32(s)+28)) = 3810
	dR = m.G0
	aA = dR - 320
	m.G0 = aA
	dS = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if dS == V {
		goto I
	}
J:
	b4 = aA + 32
	i = l1
	c = s
	d = aA
	K = V
	L = V
	p = V
	q = l2
	u = az
	N = b4 | 10
	W = b4 | 1
	o = 0
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	switch dW {
	case 0:
		am = c
		an = d
		ao = p
		ap = u
		goto f
	default:
	case 9, 10, 11, 12, 13, 32:
		goto K
	case 37:
		goto L
	}
M:
	bS = 0
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = bS
	d3 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = base.I64_extend_i32_s(d3 - a4)
	cc = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 1|base.B2i32(base.I64_extend_i32_s(cc-a4) <= bS) != 0 {
		goto N
	}
	cd = a4 + base.I32_wrap_i64(bS)
O:
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = cd
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if d4 == 37 {
		goto p
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d9 = *(*int32)(unsafe.Add(a, uint32(c)+84))
	if a6 != d9 {
		goto P
	}
	m.StepsLeft = b - 1
	eb = Fn6021(m, c)
	a = m.M
	b = m.StepsLeft
	ec = m.ExcPending
	if ec != 0 {
		goto b
	}
	aC = i
	aD = eb
q:
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	if ed != aD {
		goto Q
	}
	ef = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eg = *(*int32)(unsafe.Add(a, uint32(c)+40))
	fl = *(*int64)(unsafe.Add(a, uint32(c)+96))
	i = aC + 1
	o = base.I64_extend_i32_s(ef-eg) + (fl + o)
	goto c
f:
	m.G0 = an + 320
	m.G0 = am + 112
	m.G0 = ap + 16
	m.StepsLeft = b
	return ao
r:
	am = dz
	an = dA
	ao = -1
	ap = dB
	goto f
I:
	m.StepsLeft = b - 1
	dT = Fn6093(m, s)
	a = m.M
	b = m.StepsLeft
	dU = m.ExcPending
	if dU != 0 {
		goto b
	}
	dV = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if dV == 0 {
		dz = s
		dA = aA
		dB = az
		goto r
	}
	goto J
b:
	m.StepsLeft = b
	return 0
h:
	if aW == 0 {
		am = c
		an = d
		ao = al
		ap = u
		goto f
	}
	m.StepsLeft = b - 1
	Fn6156(m, aV)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn6156(m, aU)
	a = m.M
	b = m.StepsLeft
	am = c
	an = d
	ao = al
	ap = u
	goto f
d:
	if p != 0 {
		goto R
	}
	dy = -1
S:
	aU = G
	aV = H
	aW = I
	al = dy
	goto h
s:
	dx = 0
	G = dx
	H = dx
	I = 1
	goto d
t:
	G = A
	H = dw
	I = r
	goto d
T:
	dw = 0
	goto t
l:
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if 9 < uint32((a8-48)&255) {
		goto U
	}
	cf = 0
	cg = X
	ch = a8
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ci = 10
	cj = 255
	ck = 48
	cl = cf*ci + ch&cj - ck
	a9 = cg + 1
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(a9))))
	if uint32((ba-ck)&cj) < uint32(ci) {
		cf = cl
		cg = a9
		ch = ba
		goto V
	}
	Y = cl
	aE = a9
	bb = ba
W:
	if bb&255 != 109 {
		goto X
	}
	bc = 0
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(aE)+1)))
	cm = ek
	g = bc
	h = bc
	r = base.B2i32(f != bc)
	D = aE + 1
Y:
	Z = D + 1
	switch cm&255 - 65 {
	case 0, 2, 4, 5, 6, 18, 23, 26, 32, 34, 35, 36, 37, 38, 40, 45, 46, 47, 50, 52, 55:
		goto Z
	default:
		G = g
		H = h
		I = r
		goto d
	case 11:
		goto aa
	case 39:
		goto ab
	case 41:
		O = 3
		e = Z
		goto e
	case 43:
		goto ac
	case 51, 57:
		goto ad
	}
ae:
	ce = a3 - 48
	if 9 < uint32(ce) {
		goto u
	}
	eh = int32(*(*uint8)(unsafe.Add(a, uint32(i)+2)))
	if eh != 36 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(d)+316)) = q
	if 49 < uint32(a3) {
		goto af
	}
	a7 = q
ag:
	*(*int32)(unsafe.Add(a, uint32(d)+312)) = a7 + 4
	ei = *(*int32)(unsafe.Add(a, uint32(a7)))
	f = ei
	v = q
	X = i + 3
	goto l
ah:
	f = 0
	v = q
	X = i + 2
	goto l
L:
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	switch a3 - 37 {
	case 0:
		goto M
	default:
		goto ae
	case 5:
		goto ah
	}
K:
	aZ = i
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b5 = aZ + 1
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(b5))))
	if base.B2i32(uint32(b6-9) < 5)|base.B2i32(b6 == 32) != 0 {
		aZ = b5
		goto ai
	}
	bR = 0
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = bR
	dX = *(*int32)(unsafe.Add(a, uint32(c)+40))
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = base.I64_extend_i32_s(dX - a0)
	b7 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 1|base.B2i32(base.I64_extend_i32_s(b7-a0) <= bR) != 0 {
		goto aj
	}
	b8 = a0 + base.I32_wrap_i64(bR)
ak:
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = b8
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dY = *(*int32)(unsafe.Add(a, uint32(c)+84))
	if a1 != dY {
		goto am
	}
	m.StepsLeft = b - 1
	d0 = Fn6021(m, c)
	a = m.M
	b = m.StepsLeft
	d1 = m.ExcPending
	if d1 != 0 {
		goto b
	}
	a2 = d0
an:
	if base.B2i32(a2 == 32)|base.B2i32(uint32(a2-9) < 5) != 0 {
		goto al
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fi = *(*int64)(unsafe.Add(a, uint32(c)+88))
	if 0 <= fi {
		goto ao
	}
	cb = b9
ap:
	d2 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	fj = *(*int64)(unsafe.Add(a, uint32(c)+96))
	i = aZ + 1
	o = base.I64_extend_i32_s(cb-d2) + (fj + o)
	goto c
aj:
	b8 = b7
	goto ak
am:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = a1 + 1
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(a1))))
	a2 = dZ
	goto an
ao:
	ca = b9 - 1
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ca
	cb = ca
	goto ap
N:
	cd = cc
	goto O
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d5 = *(*int32)(unsafe.Add(a, uint32(c)+84))
	if a5 != d5 {
		goto aq
	}
	m.StepsLeft = b - 1
	d7 = Fn6021(m, c)
	a = m.M
	b = m.StepsLeft
	d8 = m.ExcPending
	if d8 != 0 {
		goto b
	}
	aB = d7
ar:
	if base.B2i32(aB == 32)|base.B2i32(uint32(aB-9) < 5) != 0 {
		goto p
	}
	aC = i + 1
	aD = aB
	goto q
aq:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = a5 + 1
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(a5))))
	aB = d6
	goto ar
P:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = a6 + 1
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(a6))))
	aC = i
	aD = ea
	goto q
Q:
	fk = *(*int64)(unsafe.Add(a, uint32(c)+88))
	if 0 <= fk {
		goto as
	}
at:
	if base.B2i32(0 <= aD)|p != 0 {
		am = c
		an = d
		ao = p
		ap = u
		goto f
	}
	dz = c
	dA = d
	dB = u
	goto r
as:
	ee = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ee - 1
	goto at
u:
	ej = *(*int32)(unsafe.Add(a, uint32(q)))
	f = ej
	v = q + 4
	X = i + 1
	goto l
af:
	a7 = q + ce<<2 - 4
	goto ag
U:
	Y = 0
	aE = X
	bb = a8
	goto W
X:
	cm = bb
	g = K
	h = L
	r = 0
	D = aE
	goto Y
e:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	en = base.B2i32(aa&47 == 3)
	if aa&47 == 3 {
		goto au
	}
	P = O
av:
	if aa&47 == 3 {
		goto aw
	}
	w = aa
ax:
	switch w - 91 {
	case 0:
		aF = Y
		bU = o
		goto v
	default:
	case 8:
		goto ay
	case 19:
		goto az
	}
	bT = 0
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = bT
	eo = *(*int32)(unsafe.Add(a, uint32(c)+40))
	bf = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = base.I64_extend_i32_s(eo - bf)
	ct = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 1|base.B2i32(base.I64_extend_i32_s(ct-bf) <= bT) != 0 {
		goto aA
	}
	cu = bf + base.I32_wrap_i64(bT)
aB:
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = cu
aC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ep = *(*int32)(unsafe.Add(a, uint32(c)+84))
	if bg != ep {
		goto aD
	}
	m.StepsLeft = b - 1
	er = Fn6021(m, c)
	a = m.M
	b = m.StepsLeft
	es = m.ExcPending
	if es != 0 {
		goto b
	}
	bh = er
aE:
	if base.B2i32(bh == 32)|base.B2i32(uint32(bh-9) < 5) != 0 {
		goto aC
	}
	cv = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fm = *(*int64)(unsafe.Add(a, uint32(c)+88))
	if 0 <= fm {
		goto aF
	}
	cx = cv
aG:
	et = *(*int32)(unsafe.Add(a, uint32(c)+40))
	fn = *(*int64)(unsafe.Add(a, uint32(c)+96))
	aF = Y
	bU = base.I64_extend_i32_s(cx-et) + (fn + o)
v:
	aq = base.I64_extend_i32_s(aF)
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = aq
	eu = *(*int32)(unsafe.Add(a, uint32(c)+40))
	bi = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = base.I64_extend_i32_s(eu - bi)
	cy = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if base.B2i32(aq == 0)|base.B2i32(base.I64_extend_i32_s(cy-bi) <= aq) != 0 {
		goto aH
	}
	cz = bi + base.I32_wrap_i64(aq)
aI:
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = cz
	cA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ev = *(*int32)(unsafe.Add(a, uint32(c)+84))
	if cA != ev {
		goto aJ
	}
	m.StepsLeft = b - 1
	ew = Fn6021(m, c)
	a = m.M
	b = m.StepsLeft
	ex = m.ExcPending
	if ex != 0 {
		goto b
	}
	if ew < 0 {
		G = g
		H = h
		I = r
		goto d
	}
aK:
	fo = *(*int64)(unsafe.Add(a, uint32(c)+88))
	if 0 <= fo {
		goto aL
	}
aM:
	switch w - 65 {
	case 0, 4, 5, 6, 32, 36, 37, 38:
		goto aN
	default:
		j = e
		k = g
		l = h
	case 23, 47, 55:
		aH = 16
		goto i
	case 26, 34, 50:
		goto aO
	case 35, 52:
		goto aP
	case 40:
		goto aQ
	case 46:
		goto aR
	}
a:
	fg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fh = *(*int32)(unsafe.Add(a, uint32(c)+40))
	fz = *(*int64)(unsafe.Add(a, uint32(c)+96))
	bH = c
	bI = d
	bJ = j
	bK = k
	bL = l
	bM = p + base.B2i32(f != 0)
	bN = v
	bO = u
	bP = N
	bQ = W
	b2 = base.I64_extend_i32_s(fg-fh) + (fz + bU)
w:
	i = bJ + 1
	c = bH
	d = bI
	K = bK
	L = bL
	p = bM
	q = bN
	u = bO
	N = bP
	W = bQ
	o = b2
	goto c
Z:
	O = 0
	e = D
	goto e
aa:
	O = 2
	e = Z
	goto e
ad:
	O = 1
	e = Z
	goto e
ac:
	be = int32(*(*uint8)(unsafe.Add(a, uint32(D)+1)))
	em = base.B2i32(be == 108)
	if be == 108 {
		goto aS
	}
	cp = Z
aT:
	if be == 108 {
		goto aU
	}
	cq = 1
aV:
	O = cq
	e = cp
	goto e
ab:
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(D)+1)))
	el = base.B2i32(bd == 104)
	if bd == 104 {
		goto aW
	}
	cn = Z
aX:
	if bd == 104 {
		goto aY
	}
	co = -1
aZ:
	O = co
	e = cn
	goto e
aW:
	cn = D + 2
	goto aX
aY:
	co = -2
	goto aZ
aS:
	cp = D + 2
	goto aT
aU:
	cq = 3
	goto aV
au:
	P = 1
	goto av
az:
	if f == 0 {
		bH = c
		bI = d
		bJ = e
		bK = g
		bL = h
		bM = p
		bN = v
		bO = u
		bP = N
		bQ = W
		b2 = o
		goto w
	}
	switch P + 2 {
	case 0:
		goto a0
	case 1:
		goto a1
	case 2, 3:
		goto a2
	default:
		bH = c
		bI = d
		bJ = e
		bK = g
		bL = h
		bM = p
		bN = v
		bO = u
		bP = N
		bQ = W
		b2 = o
		goto w
	case 5:
		goto a3
	}
ay:
	cr = 1
	if Y <= cr {
		goto a4
	}
	cs = Y
a5:
	aF = cs
	bU = o
	goto v
aw:
	w = aa | 32
	goto ax
a4:
	cs = cr
	goto a5
a3:
	*(*int64)(unsafe.Add(a, uint32(f))) = o
	i = e + 1
	K = g
	L = h
	q = v
	goto c
a2:
	*(*uint32)(unsafe.Add(a, uint32(f))) = uint32(o)
	i = e + 1
	K = g
	L = h
	q = v
	goto c
a1:
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(o)
	i = e + 1
	K = g
	L = h
	q = v
	goto c
a0:
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(o)
	i = e + 1
	K = g
	L = h
	q = v
	goto c
aA:
	cu = ct
	goto aB
aD:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bg + 1
	eq = int32(*(*uint8)(unsafe.Add(a, uint32(bg))))
	bh = eq
	goto aE
aF:
	cw = cv - 1
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = cw
	cx = cw
	goto aG
aH:
	cz = cy
	goto aI
aJ:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = cA + 1
	goto aK
aL:
	ey = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ey - 1
	goto aM
m:
	eP = base.B2i32(w != 99)
	if w != 99 {
		goto a6
	}
	ah = aF + 1
a7:
	if P == 1 {
		goto a8
	}
	if r != 0 {
		goto a9
	}
	if f != 0 {
		goto ba
	}
bb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e9 = *(*int32)(unsafe.Add(a, uint32(c)+84))
	if bG != e9 {
		goto bc
	}
	m.StepsLeft = b - 1
	fb = Fn6021(m, c)
	a = m.M
	b = m.StepsLeft
	fc = m.ExcPending
	if fc != 0 {
		goto b
	}
	ds = fb
bd:
	fd = int32(*(*uint8)(unsafe.Add(a, uint32(ds+d+33))))
	if fd != 0 {
		goto bb
	}
	aS = 0
	aT = aS
	ak = aS
	y = aS
	B = aS
n:
	dt = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fx = *(*int64)(unsafe.Add(a, uint32(c)+88))
	if 0 <= fx {
		goto be
	}
	dv = dt
bf:
	fy = *(*int64)(unsafe.Add(a, uint32(c)+96))
	fe = *(*int32)(unsafe.Add(a, uint32(c)+40))
	dO = fy + base.I64_extend_i32_s(dv-fe)
	if base.B2i32(dO == 0)|base.B2i32(eP|base.B2i32(aq == dO) == 0) != 0 {
		aU = y
		aV = B
		aW = r
		al = p
		goto h
	}
	if r != 0 {
		goto bg
	}
bh:
	if w == 99 {
		j = ag
		k = y
		l = B
		goto a
	}
	if y != 0 {
		goto bi
	}
bj:
	if B == 0 {
		goto bk
	}
	ff = 0
	*(*uint8)(unsafe.Add(a, uint32(ak+B))) = uint8(ff)
	j = ag
	k = y
	l = B
	goto a
x:
	t = cD
	bp = cT
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bp == 0 {
		goto bl
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if aK != 45 {
		goto bm
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(t)+1)))
	if base.B2i32(aL == 0)|base.B2i32(aL == 93) != 0 {
		br = t
		bs = 45
		goto z
	}
	cV = 1
	cW = t + cV
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(t-cV))))
	if uint32(aL) <= uint32(cX) {
		goto bn
	}
	bq = cX
bo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*uint8)(unsafe.Add(a, uint32(bq+W))) = uint8(bo)
	cY = bq + 1
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(cW))))
	if uint32(cY) < uint32(cZ) {
		bq = cY
		goto bo
	}
	c0 = cZ
bp:
	br = cW
	bs = c0
z:
	*(*uint8)(unsafe.Add(a, uint32(d+32+bs)+1)) = uint8(bo)
	t = br
	bp = 0
	goto y
bq:
	bo = base.B2i32(aG == 0)
	cT = 1
	goto x
aN:
	m.StepsLeft = b - 1
	Fn591(m, d, c, P, 0)
	a = m.M
	b = m.StepsLeft
	eE = m.ExcPending
	if eE != 0 {
		goto b
	}
	fq = *(*int64)(unsafe.Add(a, uint32(c)+96))
	eF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eG = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if fq == 0-base.I64_extend_i32_s(eF-eG) {
		aU = g
		aV = h
		aW = r
		al = p
		goto h
	}
	if f == 0 {
		j = e
		k = g
		l = h
		goto a
	}
	C = *(*int64)(unsafe.Add(a, uint32(d)+8))
	n = *(*int64)(unsafe.Add(a, uint32(d)))
	switch P {
	case 0:
		goto br
	case 1:
		goto bs
	case 2:
		goto bt
	default:
		j = e
		k = g
		l = h
		goto a
	}
i:
	m.StepsLeft = b - 1
	ar = Fn6119(m, c, aH, 0, -1)
	a = m.M
	b = m.StepsLeft
	eB = m.ExcPending
	if eB != 0 {
		goto b
	}
	fp = *(*int64)(unsafe.Add(a, uint32(c)+96))
	eC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eD = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if fp == 0-base.I64_extend_i32_s(eC-eD) {
		aU = g
		aV = h
		aW = r
		al = p
		goto h
	}
	cJ = 0
	if base.B2i32(f == cJ)|base.B2i32(w != 112) == cJ {
		goto bu
	}
	if f == 0 {
		j = e
		k = g
		l = h
		goto a
	}
	switch P + 2 {
	case 0:
		goto bv
	case 1:
		goto bw
	case 2, 3:
		goto bx
	default:
		j = e
		k = g
		l = h
		goto a
	case 5:
		goto by
	}
aQ:
	aH = 0
	goto i
aP:
	aH = 10
	goto i
aR:
	aH = 8
	goto i
aO:
	cB = w - 99
	if cB != 16 {
		goto bz
	}
	cC = 0
bA:
	if cC == 0 {
		goto bB
	}
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	aG = base.B2i32(bk == 94)
	base.MemoryFill(m, d+32, aG, int32(257))
	eA = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+32)) = uint8(eA)
	if bk == 94 {
		goto bC
	}
	cD = e + 1
bD:
	if bk == 94 {
		goto bE
	}
	cE = 1
bF:
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(e+cE))))
	if cF != 45 {
		goto bG
	}
	cG = base.B2i32(aG == 0)
	*(*uint8)(unsafe.Add(a, uint32(d)+78)) = uint8(cG)
	cI = cG
bH:
	bo = cI
	cT = 0
	goto x
bz:
	cC = cB
	goto bA
bB:
	base.MemoryFill(m, d+32, int32(255), int32(257))
	ez = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+32)) = uint8(ez)
	if w != 115 {
		ag = e
		goto m
	}
	bj = 0
	*(*int32)(unsafe.Add(a, uint32(N))) = bj
	*(*uint8)(unsafe.Add(a, uint32(N)+4)) = uint8(bj)
	*(*uint8)(unsafe.Add(a, uint32(d)+65)) = uint8(bj)
	ag = e
	goto m
bC:
	cD = e + 2
	goto bD
bI:
	cH = base.B2i32(aG == 0)
	*(*uint8)(unsafe.Add(a, uint32(d)+126)) = uint8(cH)
	cI = cH
	goto bH
bE:
	cE = 2
	goto bF
bG:
	if cF == 93 {
		goto bI
	}
	goto bq
bu:
	*(*uint32)(unsafe.Add(a, uint32(f))) = uint32(ar)
	j = e
	k = g
	l = h
	goto a
by:
	*(*int64)(unsafe.Add(a, uint32(f))) = ar
	j = e
	k = g
	l = h
	goto a
bx:
	*(*uint32)(unsafe.Add(a, uint32(f))) = uint32(ar)
	j = e
	k = g
	l = h
	goto a
bw:
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(ar)
	j = e
	k = g
	l = h
	goto a
bv:
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(ar)
	j = e
	k = g
	l = h
	goto a
bt:
	*(*int64)(unsafe.Add(a, uint32(f))) = n
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = C
	j = e
	k = g
	l = h
	goto a
bs:
	eL = m.G0
	z = eL - 32
	m.G0 = z
	au = C & 281474976710655
	av = int64(uint64(C)>>48) & 32767
	af = base.I32_wrap_i64(av)
	if uint32(af-15361) <= 2045 {
		goto bJ
	}
	if base.B2i32(n|au == 0)|base.B2i32(av != 32767) == 0 {
		goto bK
	}
	if 17406 < uint32(af) {
		goto bL
	}
	eN = base.B2i32(av == 0)
	if av == 0 {
		goto bM
	}
	bm = 15361
bN:
	bn = bm - af
	if 112 < bn {
		goto bO
	}
	if av == 0 {
		goto bP
	}
	b1 = au | 281474976710656
bQ:
	if af != bm {
		goto bR
	}
	cS = 0
bS:
	m.StepsLeft = b - 1
	Fn6172(m, z, n, b1, bn)
	a = m.M
	b = m.StepsLeft
	fw = *(*int64)(unsafe.Add(a, uint32(z)+8))
	dL = *(*int64)(unsafe.Add(a, uint32(z)))
	aY = fw<<4 | int64(uint64(dL)>>60)
	dM = base.I64_extend_i32_u(cS) | dL&1152921504606846975
	if 576460752303423489 <= uint64(dM) {
		goto bT
	}
	if dM != 576460752303423488 {
		U = aY
		goto A
	}
	U = aY&1 + aY
A:
	eO = base.B2i32(4503599627370495 < uint64(U))
	if 4503599627370495 < uint64(U) {
		goto bU
	}
	dN = U
bV:
	ax = dN
	ay = base.I64_extend_i32_u(eO)
j:
	m.G0 = z + 32
	*(*float64)(unsafe.Add(a, uint32(f))) = base.F64_reinterpret_i64(C&int64(-9223372036854775807-1) | ay<<52 | ax)
	j = e
	k = g
	l = h
	goto a
br:
	eH = m.G0
	x = eH - 32
	m.G0 = x
	as = C & 281474976710655
	at = int64(uint64(C)>>48) & 32767
	ab = base.I32_wrap_i64(at)
	if uint32(ab-16257) <= 253 {
		goto bW
	}
	if base.B2i32(n|as == 0)|base.B2i32(at != 32767) == 0 {
		goto bX
	}
	if 16510 < uint32(ab) {
		goto bY
	}
	eJ = base.B2i32(at == 0)
	if at == 0 {
		goto bZ
	}
	bl = 16257
b0:
	E = bl - ab
	if 112 < E {
		goto b1
	}
	if at == 0 {
		goto b2
	}
	J = as | 281474976710656
b3:
	if ab != bl {
		goto b4
	}
	cP = 0
b5:
	if E&64 != 0 {
		goto b6
	}
	if E == 0 {
		bY = n
		bZ = J
		goto B
	}
	dE = base.I64_extend_i32_u(E)
	bY = J<<(uint(base.I64_extend_i32_u(64-E))%64) | int64(uint64(n)>>(uint(dE)%64))
	bZ = int64(uint64(J) >> (uint(dE) % 64))
B:
	*(*int64)(unsafe.Add(a, uint32(x))) = bY
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = bZ
	dF = *(*int64)(unsafe.Add(a, uint32(x)+8))
	aJ = base.I32_wrap_i64(int64(uint64(dF) >> 25))
	ft = *(*int64)(unsafe.Add(a, uint32(x)))
	dG = ft | base.I64_extend_i32_u(cP)
	b0 = dF & 33554431
	dH = 16777216
	if b0 == dH {
		goto b7
	}
	cQ = base.B2i32(uint64(b0) < uint64(dH))
b8:
	if cQ == 0 {
		goto b9
	}
	if dG|(b0^16777216) != 0 {
		R = aJ
		goto C
	}
	R = aJ&1 + aJ
C:
	eK = base.B2i32(8388607 < uint32(R))
	if 8388607 < uint32(R) {
		goto ca
	}
	cR = R
cb:
	ad = cR
	ae = eK
k:
	m.G0 = x + 32
	*(*int32)(unsafe.Add(a, uint32(f))) = base.I32_wrap_i64(int64(uint64(C)>>32))&-2147483648 | ae<<23 | ad
	j = e
	k = g
	l = h
	goto a
bW:
	aI = base.I32_wrap_i64(int64(uint64(as) >> 25))
	bV = C & 33554431
	dC = 16777216
	if bV == dC {
		goto cc
	}
	cK = base.B2i32(uint64(bV) < uint64(dC))
cd:
	if cK == 0 {
		goto ce
	}
	if n|(bV^16777216) != 0 {
		Q = aI
		goto D
	}
	Q = aI&1 + aI
D:
	eI = base.B2i32(8388607 < uint32(Q))
	if 8388607 < uint32(Q) {
		goto cf
	}
	cL = Q
cg:
	if 8388607 < uint32(Q) {
		goto ch
	}
	cM = -16256
ci:
	ad = cL
	ae = cM + ab
	goto k
cc:
	cK = base.B2i32(n == 0)
	goto cd
ce:
	Q = aI + 1
	goto D
cf:
	cL = 0
	goto cg
ch:
	cM = -16255
	goto ci
bX:
	ad = base.I32_wrap_i64(int64(uint64(as)>>25)) | 4194304
	ae = 255
	goto k
bY:
	ad = 0
	ae = 255
	goto k
bZ:
	bl = 16256
	goto b0
b1:
	cN = 0
	ad = cN
	ae = cN
	goto k
b2:
	J = as
	goto b3
b4:
	cO = x + 16
	ac = 128 - E
	if ac&64 != 0 {
		goto cj
	}
	if ac == 0 {
		bW = n
		bX = J
		goto E
	}
	dD = base.I64_extend_i32_u(ac)
	bW = n << (uint(dD) % 64)
	bX = J<<(uint(dD)%64) | int64(uint64(n)>>(uint(base.I64_extend_i32_u(64-ac))%64))
E:
	*(*int64)(unsafe.Add(a, uint32(cO))) = bW
	*(*int64)(unsafe.Add(a, uint32(cO)+8)) = bX
	fr = *(*int64)(unsafe.Add(a, uint32(x)+16))
	fs = *(*int64)(unsafe.Add(a, uint32(x)+24))
	cP = base.B2i32(fr|fs != 0)
	goto b5
cj:
	bW = 0
	bX = n << (uint(base.I64_extend_i32_u(ac+-64)) % 64)
	goto E
b6:
	bY = int64(uint64(J) >> (uint(base.I64_extend_i32_u(E+-64)) % 64))
	bZ = 0
	goto B
b7:
	cQ = base.B2i32(dG == 0)
	goto b8
b9:
	R = aJ + 1
	goto C
ca:
	cR = R ^ 8388608
	goto cb
bJ:
	aX = au<<4 | int64(uint64(n)>>60)
	dI = n & 1152921504606846975
	if 576460752303423489 <= uint64(dI) {
		goto ck
	}
	if dI != 576460752303423488 {
		aw = aX
		goto F
	}
	aw = aX&1 + aX
F:
	eM = base.B2i32(4503599627370495 < uint64(aw))
	if 4503599627370495 < uint64(aw) {
		goto cl
	}
	dJ = aw
cm:
	ax = dJ
	ay = base.I64_extend_i32_u(eM) + base.I64_extend_i32_u(af-15360)
	goto j
ck:
	aw = aX + 1
	goto F
cl:
	dJ = 0
	goto cm
bK:
	ax = au<<4 | int64(uint64(n)>>60) | 2251799813685248
	ay = 2047
	goto j
bL:
	ax = 0
	ay = 2047
	goto j
bM:
	bm = 15360
	goto bN
bO:
	dK = 0
	ax = dK
	ay = dK
	goto j
bP:
	b1 = au
	goto bQ
bR:
	m.StepsLeft = b - 1
	Fn6171(m, z+16, n, b1, 128-bn)
	a = m.M
	b = m.StepsLeft
	fu = *(*int64)(unsafe.Add(a, uint32(z)+16))
	fv = *(*int64)(unsafe.Add(a, uint32(z)+24))
	cS = base.B2i32(fu|fv != 0)
	goto bS
bT:
	U = aY + 1
	goto A
bU:
	dN = U ^ 4503599627370496
	goto bV
bl:
	cU = 1
	t = t + cU
	bp = cU
	goto y
bm:
	if aK == 0 {
		G = g
		H = h
		I = r
		goto d
	}
	if aK != 93 {
		br = t
		bs = aK
		goto z
	}
	ag = t
	goto m
bn:
	c0 = aL
	goto bp
a6:
	ah = 31
	goto a7
a8:
	if r != 0 {
		goto cn
	}
	c2 = f
co:
	*(*int64)(unsafe.Add(a, uint32(d)+304)) = 0
	c3 = 0
	A = c2
	bt = ah
cp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ai = c3
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bu = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eQ = *(*int32)(unsafe.Add(a, uint32(c)+84))
	if bu != eQ {
		goto cq
	}
	m.StepsLeft = b - 1
	eS = Fn6021(m, c)
	a = m.M
	b = m.StepsLeft
	eT = m.ExcPending
	if eT != 0 {
		goto b
	}
	bv = eS
cr:
	eU = int32(*(*uint8)(unsafe.Add(a, uint32(d+bv+33))))
	if eU == 0 {
		goto cs
	}
	*(*uint8)(unsafe.Add(a, uint32(d)+27)) = uint8(bv)
	S = d + 28
	c4 = d + 304
	if c4 != 0 {
		goto ct
	}
	aj = 28037144
cu:
	aM = *(*int32)(unsafe.Add(a, uint32(aj)))
	bw = d + 27
	if bw == 0 {
		goto cv
	}
	if aM == 0 {
		goto cw
	}
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(bw))))
	da = int32(uint32(c9) >> 3)
	if 7 < uint32(da-16|(aM>>26+da)) {
		goto o
	}
	db = aM
	aN = 0
	dc = c9
	bz = d + 28
cx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aO = dc&255 - 128 | db<<6
	if 0 <= aO {
		goto cy
	}
	if aN == 0 {
		dg = aO
		goto H
	}
	dd = 1
	de = int32(*(*int8)(unsafe.Add(a, uint32(bz))))
	if de < -64 {
		db = aO
		aN = aN - dd
		dc = de
		bz = bz + dd
		goto cx
	}
o:
	*(*int32)(unsafe.Add(a, _consts[168])) = 25
	*(*int32)(unsafe.Add(a, uint32(aj))) = 0
	df = -1
cz:
	F = df
g:
	if F == -2 {
		goto G
	}
	if F == -1 {
		goto T
	}
	if A != 0 {
		goto cA
	}
	aP = ai
cB:
	if base.B2i32(r == 0)|base.B2i32(aP != bt) != 0 {
		ai = aP
		goto G
	}
	dh = 1
	di = bt<<(uint(dh)%32) | dh
	m.StepsLeft = b - 1
	dj = Fn6158(m, A, di<<2)
	a = m.M
	b = m.StepsLeft
	if dj != 0 {
		c3 = aP
		A = dj
		bt = di
		goto cp
	}
	G = A
	H = 0
	I = 1
	goto d
cn:
	m.StepsLeft = b - 1
	c1 = Fn6155(m, ah<<2)
	a = m.M
	b = m.StepsLeft
	if c1 == 0 {
		goto s
	}
	c2 = c1
	goto co
cs:
	dk = 0
	dl = d + 304
	if dl != 0 {
		goto cC
	}
	dm = 0
cD:
	if dm == 0 {
		aT = A
		ak = ai
		y = A
		B = dk
		goto n
	}
	dw = dk
	goto t
cq:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bu + 1
	eR = int32(*(*uint8)(unsafe.Add(a, uint32(bu))))
	bv = eR
	goto cr
ct:
	aj = c4
	goto cu
H:
	*(*int32)(unsafe.Add(a, uint32(aj))) = dg
	F = -2
	goto g
cv:
	if aM != 0 {
		goto o
	}
	F = 0
	goto g
cw:
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(bw))))
	by = base.I32_extend8_s(bx)
	if 0 <= by {
		goto cE
	}
	c5 = *(*int32)(unsafe.Add(a, _consts[169]))
	if c5 != 0 {
		goto cF
	}
	c6 = 28034768
	*(*int32)(unsafe.Add(a, _consts[169])) = c6
	c7 = c6
cG:
	eV = *(*int32)(unsafe.Add(a, uint32(c7)))
	if eV == 0 {
		goto cH
	}
	c8 = bx - 194
	if 50 < uint32(c8) {
		goto o
	}
	eW = *(*int32)(unsafe.Add(a, uint32(c8<<2)+uint32(_consts[170])))
	dg = eW
	goto H
cE:
	if S != 0 {
		goto cI
	}
cJ:
	F = base.B2i32(by != 0)
	goto g
cI:
	*(*int32)(unsafe.Add(a, uint32(S))) = bx
	goto cJ
cF:
	c7 = c5
	goto cG
cH:
	if S == 0 {
		df = 1
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = by & 57343
	F = 1
	goto g
cy:
	*(*int32)(unsafe.Add(a, uint32(aj))) = 0
	if S != 0 {
		goto cK
	}
cL:
	F = 1 - aN
	goto g
cK:
	*(*int32)(unsafe.Add(a, uint32(S))) = aO
	goto cL
cA:
	eX = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int32)(unsafe.Add(a, uint32(A+ai<<2))) = eX
	aP = ai + 1
	goto cB
cC:
	eY = *(*int32)(unsafe.Add(a, uint32(dl)))
	dm = eY
	goto cD
a9:
	m.StepsLeft = b - 1
	dn = Fn6155(m, ah)
	a = m.M
	b = m.StepsLeft
	if dn == 0 {
		goto s
	}
	do = 0
	T = dn
	bA = ah
cM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aQ = do
cN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eZ = *(*int32)(unsafe.Add(a, uint32(c)+84))
	if bB != eZ {
		goto cO
	}
	m.StepsLeft = b - 1
	e1 = Fn6021(m, c)
	a = m.M
	b = m.StepsLeft
	e2 = m.ExcPending
	if e2 != 0 {
		goto b
	}
	bC = e1
cP:
	e3 = int32(*(*uint8)(unsafe.Add(a, uint32(d+bC+33))))
	if e3 == 0 {
		goto cQ
	}
	*(*uint8)(unsafe.Add(a, uint32(T+aQ))) = uint8(bC)
	bD = aQ + 1
	if bA != bD {
		aQ = bD
		goto cN
	}
	dp = 1
	dq = bA<<(uint(dp)%32) | dp
	m.StepsLeft = b - 1
	dr = Fn6158(m, T, dq)
	a = m.M
	b = m.StepsLeft
	if dr != 0 {
		do = bD
		T = dr
		bA = dq
		goto cM
	}
	G = 0
	H = T
	I = 1
	goto d
cO:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bB + 1
	e0 = int32(*(*uint8)(unsafe.Add(a, uint32(bB))))
	bC = e0
	goto cP
cQ:
	aT = T
	ak = aQ
	y = 0
	B = T
	goto n
ba:
	aR = 0
cR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e4 = *(*int32)(unsafe.Add(a, uint32(c)+84))
	if bE != e4 {
		goto cS
	}
	m.StepsLeft = b - 1
	e6 = Fn6021(m, c)
	a = m.M
	b = m.StepsLeft
	e7 = m.ExcPending
	if e7 != 0 {
		goto b
	}
	bF = e6
cT:
	e8 = int32(*(*uint8)(unsafe.Add(a, uint32(d+bF+33))))
	if e8 != 0 {
		goto cU
	}
	aT = f
	ak = aR
	y = 0
	B = f
	goto n
cS:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bE + 1
	e5 = int32(*(*uint8)(unsafe.Add(a, uint32(bE))))
	bF = e5
	goto cT
cU:
	*(*uint8)(unsafe.Add(a, uint32(aR+f))) = uint8(bF)
	aR = aR + 1
	goto cR
bc:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bG + 1
	fa = int32(*(*uint8)(unsafe.Add(a, uint32(bG))))
	ds = fa
	goto bd
be:
	du = dt - 1
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = du
	dv = du
	goto bf
bg:
	*(*int32)(unsafe.Add(a, uint32(f))) = aT
	goto bh
bi:
	*(*int32)(unsafe.Add(a, uint32(y+ak<<2))) = 0
	goto bj
bk:
	j = ag
	k = y
	l = 0
	goto a
R:
	dy = p
	goto S
}
