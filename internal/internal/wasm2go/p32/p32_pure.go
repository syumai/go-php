package p32

import (
	base "github.com/syumai/go-php/internal/internal/wasm2go/base"
	_ "github.com/syumai/go-php/internal/internal/wasm2go/p31"
	"math"
	"unsafe"
)

func Fn224(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, d, A, g, B, C, D, E, h, f, F, q, i, j, k, G int32
	var r, l, n, o, s, t, u, v, w, p, e, H, I, J, c, K int32
	var L, N, x, O, y, P, Q, R int32
	_ = L
	z = m.G0
	d = z - 16
	m.G0 = d
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if A != 1 {
		goto e
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+300))
	B = *(*int32)(unsafe.Add(a, uint32(g)+8))
	C = *(*int32)(unsafe.Add(a, _consts[0]))
	D = *(*int32)(unsafe.Add(a, uint32(g)+16))
	E = *(*int32)(unsafe.Add(a, uint32(g)+20))
	h = E
	f = D
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if h == 0 {
		goto g
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(f+8))))
	if F == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)))
	i = *(*int32)(unsafe.Add(a, uint32(q)))
	j = *(*int32)(unsafe.Add(a, uint32(C)+4))
	if i == j {
		goto h
	}
	k = *(*int32)(unsafe.Add(a, uint32(i)+12))
	G = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if k != G {
		goto b
	}
	r = 16
	l = 0
	if k == l {
		p = l
		goto d
	}
	n = i + r
	o = j + r
	s = k
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if t != u {
		goto j
	}
	v = 1
	w = s + -1
	if w != 0 {
		n = n + v
		o = o + v
		s = w
		goto i
	}
	p = l
d:
	if p != 0 {
		goto b
	}
h:
	m.StepsLeft = b - 1
	e = Fn5420(m, 12)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = l0
	I = *(*int32)(unsafe.Add(a, uint32(q)+40))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = I
	J = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	c = Fn5184(m, J, 1)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	m.StepsLeft = b - 1
	L = Fn5226(m, 11159452, c, d)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if x&64 != 0 {
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	y = O + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	if y != 0 {
		goto c
	}
	if x&128 == 0 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn7239(m, c)
	a = m.M
	b = m.StepsLeft
c:
	m.G0 = d + 16
	m.StepsLeft = b
	return e
e:
	m.StepsLeft = b - 1
	Fn5345(m, 1, 8480191, 0)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	m.StepsLeft = b - 1
	Fn5416(m, c)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto c
g:
	m.StepsLeft = b - 1
	Fn5345(m, 1, 8415767, 0)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	h = h + -1
	f = f + (B<<1&8 ^ 24)
	goto f
j:
	p = t - u
	goto d
a:
	m.StepsLeft = b
	return 0
}
func Fn381(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, i, I, j, J, K, L, k, N, l, O, n, P, o, Q, R int32
	var S, T, p, U, V, W, q, X, r, Y, s, Z, aa, ab, ac, t int32
	var ad, ae, af, u, ag, v, ah, w, ai, aj, ak, al, x, am, an, ao int32
	var y, ap, z, aq, A, ar, as, at, au, B, av, aw, ax, f, ay, az int32
	var aA, d, g, aB, C, aC, D, E, aD, c, aE, F, aF, aG, e, h int32
	var aH, G, aI int32
	_, _, _, _ = I, J, K, N
	H = 0
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	if i == H {
	} else {
		I = 0
		j = *(*int32)(unsafe.Add(a, _consts[2]))
		*(*int32)(unsafe.Add(a, _consts[2])) = j + i<<1
		m.StepsLeft = b - 1
		J = Fn2989(m, 8440705, 8488539, 11249460, 4)
		a = m.M
		b = m.StepsLeft
		*(*int32)(unsafe.Add(a, _consts[3])) = j
		K = 0
		L = *(*int32)(unsafe.Add(a, _consts[1]))
		k = *(*int32)(unsafe.Add(a, _consts[4]))
		*(*int32)(unsafe.Add(a, _consts[4])) = k + L<<1
		m.StepsLeft = b - 1
		N = Fn2989(m, 8440705, 8488574, 11249464, 4)
		a = m.M
		b = m.StepsLeft
		*(*int32)(unsafe.Add(a, _consts[5])) = k
		l = 11253548
		O = 0
		n = int32(*(*uint8)(unsafe.Add(a, _consts[6])))
		P = int32(*(*uint8)(unsafe.Add(a, uint32(n)+uint32(_consts[7]))))
		o = *(*int32)(unsafe.Add(a, _consts[8]))
		Q = int32(*(*uint8)(unsafe.Add(a, uint32(o+n<<2)+2)))
		if Q&128 == O {
		} else {
			R = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
			S = int32(*(*uint8)(unsafe.Add(a, _consts[10])))
			if uint32(S) <= uint32(R) {
			} else {
				m.StepsLeft = b - 1
				Fn4778(m, l)
				a = m.M
				b = m.StepsLeft
			}
		}
		T = *(*int32)(unsafe.Add(a, _consts[11]))
		p = 2
		U = *(*int32)(unsafe.Add(a, uint32(o+P<<(uint(p)%32))))
		m.StepsLeft = b - 1
		V = Fn4779(m, U, l)
		a = m.M
		b = m.StepsLeft
		W = *(*int32)(unsafe.Add(a, uint32(T+V<<(uint(p)%32))))
		*(*int32)(unsafe.Add(a, _consts[12])) = W
		q = 11253092
		X = 0
		r = int32(*(*uint8)(unsafe.Add(a, _consts[13])))
		Y = int32(*(*uint8)(unsafe.Add(a, uint32(r)+uint32(_consts[7]))))
		s = *(*int32)(unsafe.Add(a, _consts[8]))
		Z = int32(*(*uint8)(unsafe.Add(a, uint32(s+r<<2)+2)))
		if Z&128 == X {
		} else {
			aa = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
			ab = int32(*(*uint8)(unsafe.Add(a, _consts[15])))
			if uint32(ab) <= uint32(aa) {
			} else {
				m.StepsLeft = b - 1
				Fn4778(m, q)
				a = m.M
				b = m.StepsLeft
			}
		}
		ac = *(*int32)(unsafe.Add(a, _consts[11]))
		t = 2
		ad = *(*int32)(unsafe.Add(a, uint32(s+Y<<(uint(t)%32))))
		m.StepsLeft = b - 1
		ae = Fn4779(m, ad, q)
		a = m.M
		b = m.StepsLeft
		af = *(*int32)(unsafe.Add(a, uint32(ac+ae<<(uint(t)%32))))
		*(*int32)(unsafe.Add(a, _consts[16])) = af
		u = 11253120
		ag = 0
		v = int32(*(*uint8)(unsafe.Add(a, _consts[17])))
		ah = int32(*(*uint8)(unsafe.Add(a, uint32(v)+uint32(_consts[7]))))
		w = *(*int32)(unsafe.Add(a, _consts[8]))
		ai = int32(*(*uint8)(unsafe.Add(a, uint32(w+v<<2)+2)))
		if ai&128 == ag {
		} else {
			aj = int32(*(*uint8)(unsafe.Add(a, _consts[18])))
			ak = int32(*(*uint8)(unsafe.Add(a, _consts[19])))
			if uint32(ak) <= uint32(aj) {
			} else {
				m.StepsLeft = b - 1
				Fn4778(m, u)
				a = m.M
				b = m.StepsLeft
			}
		}
		al = *(*int32)(unsafe.Add(a, _consts[11]))
		x = 2
		am = *(*int32)(unsafe.Add(a, uint32(w+ah<<(uint(x)%32))))
		m.StepsLeft = b - 1
		an = Fn4779(m, am, u)
		a = m.M
		b = m.StepsLeft
		ao = *(*int32)(unsafe.Add(a, uint32(al+an<<(uint(x)%32))))
		*(*int32)(unsafe.Add(a, _consts[20])) = ao
		y = 11253148
		ap = 0
		z = int32(*(*uint8)(unsafe.Add(a, _consts[21])))
		aq = int32(*(*uint8)(unsafe.Add(a, uint32(z)+uint32(_consts[7]))))
		A = *(*int32)(unsafe.Add(a, _consts[8]))
		ar = int32(*(*uint8)(unsafe.Add(a, uint32(A+z<<2)+2)))
		if ar&128 == ap {
		} else {
			as = int32(*(*uint8)(unsafe.Add(a, _consts[22])))
			at = int32(*(*uint8)(unsafe.Add(a, _consts[23])))
			if uint32(at) <= uint32(as) {
			} else {
				m.StepsLeft = b - 1
				Fn4778(m, y)
				a = m.M
				b = m.StepsLeft
			}
		}
		au = *(*int32)(unsafe.Add(a, _consts[11]))
		B = 2
		av = *(*int32)(unsafe.Add(a, uint32(A+aq<<(uint(B)%32))))
		m.StepsLeft = b - 1
		aw = Fn4779(m, av, y)
		a = m.M
		b = m.StepsLeft
		ax = *(*int32)(unsafe.Add(a, uint32(au+aw<<(uint(B)%32))))
		*(*int32)(unsafe.Add(a, _consts[24])) = ax
		f = *(*int32)(unsafe.Add(a, _consts[25]))
		ay = *(*int32)(unsafe.Add(a, uint32(f)+8))
		az = *(*int32)(unsafe.Add(a, uint32(f)+16))
		aA = *(*int32)(unsafe.Add(a, uint32(f)+20))
		d = az
		g = aA
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			if g == 0 {
				break
			}
			aB = int32(*(*uint8)(unsafe.Add(a, uint32(d+8))))
			if aB == 0 {
			} else {
				C = *(*int32)(unsafe.Add(a, uint32(d)))
				aC = *(*int32)(unsafe.Add(a, uint32(C)+44))
				*(*int32)(unsafe.Add(a, uint32(C)+44)) = aC + 1
			}
			d = d + (ay<<1&8 ^ 24)
			g = g + -1
			continue
			break
		}
		D = *(*int32)(unsafe.Add(a, _consts[26]))
		E = *(*int32)(unsafe.Add(a, uint32(D)+16))
		aD = *(*int32)(unsafe.Add(a, uint32(D)+20))
		c = E
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			if c == E+aD*24 {
				break
			}
			aE = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
			if aE == 0 {
			} else {
				F = *(*int32)(unsafe.Add(a, uint32(c)))
				aF = *(*int32)(unsafe.Add(a, uint32(F)+60))
				aG = *(*int32)(unsafe.Add(a, uint32(F)+56))
				e = aG
				h = aF * 24
				for {
					b--
					if b < 0 {
						b = base.StepsOut(m, b)
					}
					if h == 0 {
						break
					}
					aH = int32(*(*uint8)(unsafe.Add(a, uint32(e+8))))
					if aH == 0 {
					} else {
						G = *(*int32)(unsafe.Add(a, uint32(e)))
						aI = *(*int32)(unsafe.Add(a, uint32(G)+44))
						*(*int32)(unsafe.Add(a, uint32(G)+44)) = aI + 1
					}
					e = e + 24
					h = h + -24
					continue
					break
				}
			}
			c = c + 24
			continue
			break
		}
	}
	m.StepsLeft = b
	return
}
func Fn464(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, E, F, d, G, e, H, f, I, J, g, o, K, h, p, i int32
	var L, j, N, q, O, r, s, t, u, P, Q, v, R, w, c, k int32
	var x, l, S, n, T, y, U, z, A, B, C, V, W int32
	var X int64
	_ = P
	D = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	if D != 64 {
		goto b
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if E != 6 {
		goto b
	}
	F = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+2)))
	switch F {
	case 0:
		goto d
	default:
	case 2:
		goto e
	}
f:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = *(*int32)(unsafe.Add(a, uint32(w)+12))
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	if k == 0 {
		n = c
		goto g
	}
	x = *(*int32)(unsafe.Add(a, uint32(k)+12))
	l = x + c
	S = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(l) < uint32(S) {
		z = l
		A = k
		B = x
		goto h
	}
	n = l
g:
	m.StepsLeft = b - 1
	Fn5447(m, l0, n)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	U = *(*int32)(unsafe.Add(a, uint32(y)+12))
	z = n
	A = y
	B = U
h:
	if c == 0 {
		goto i
	}
	C = 16
	base.MemoryCopy(m, A+B+C, w+C, c)
i:
	V = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = z
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	Fn451(m, l0, l1, 0, l2)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	m.StepsLeft = b
	return
c:
	R = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = v
	goto f
e:
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	if h != 0 {
		goto j
	}
	j = 10
k:
	m.StepsLeft = b - 1
	Fn5447(m, l0, j)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	O = *(*int32)(unsafe.Add(a, uint32(q)+12))
	r = j
	s = q
	t = O
l:
	u = s + t
	P = 0
	Q = int32(*(*uint16)(unsafe.Add(a, _consts[27])))
	*(*uint16)(unsafe.Add(a, uint32(u)+24)) = uint16(Q)
	X = *(*int64)(unsafe.Add(a, _consts[28]))
	*(*int64)(unsafe.Add(a, uint32(u)+16)) = X
	v = r
	goto c
d:
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	if d != 0 {
		goto m
	}
	f = 1
n:
	m.StepsLeft = b - 1
	Fn5447(m, l0, f)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = f
	o = J
o:
	K = 92
	*(*uint8)(unsafe.Add(a, uint32(o+g+15))) = uint8(K)
	v = g
	goto c
m:
	G = *(*int32)(unsafe.Add(a, uint32(d)+12))
	e = G + 1
	H = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(e) < uint32(H) {
		g = e
		o = d
		goto o
	}
	f = e
	goto n
a:
	m.StepsLeft = b
	return
j:
	p = *(*int32)(unsafe.Add(a, uint32(h)+12))
	i = p + 10
	L = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(i) < uint32(L) {
		r = i
		s = h
		t = p
		goto l
	}
	j = i
	goto k
}
func Fn493(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, d, q, r, h, s, t, u, i, c, v, w, x, y, z, A int32
	var B, C, D, E, F, G, H, I, J, K, L, N, O, P, Q, R int32
	var S, e, T, U, V, j, W, X, f, k, Y, l, n, Z, aa, ab int32
	var g, ac, o, ad int32
	var ae, af, ag, ah, ai, aj, ak int64
	_, _ = s, y
	p = m.G0
	d = p - 160
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+144)) = l0
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if q&64 != 0 {
		h = 6
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = r + 1
	h = 262
c:
	s = 45
	t = int32(*(*uint8)(unsafe.Add(a, _consts[29])))
	u = 1
	*(*uint8)(unsafe.Add(a, _consts[29])) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(d)+152)) = h
	i = 8
	c = d + i
	v = *(*int32)(unsafe.Add(a, _consts[30]))
	*(*int32)(unsafe.Add(a, uint32(c))) = v
	w = *(*int32)(unsafe.Add(a, _consts[31]))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = w
	x = *(*int32)(unsafe.Add(a, _consts[32]))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = x
	y = 20
	z = *(*int32)(unsafe.Add(a, _consts[33]))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = z
	A = *(*int32)(unsafe.Add(a, _consts[34]))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = A
	B = *(*int32)(unsafe.Add(a, _consts[35]))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = B
	ae = *(*int64)(unsafe.Add(a, _consts[36]))
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = ae
	af = *(*int64)(unsafe.Add(a, _consts[37]))
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = af
	m.StepsLeft = b - 1
	Fn91(m, 11164580, 4)
	a = m.M
	b = m.StepsLeft
	ag = *(*int64)(unsafe.Add(a, _consts[38]))
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = ag
	ah = *(*int64)(unsafe.Add(a, _consts[39]))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = ah
	m.StepsLeft = b - 1
	Fn91(m, 11164616, i)
	a = m.M
	b = m.StepsLeft
	C = *(*int32)(unsafe.Add(a, _consts[40]))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = C
	ai = *(*int64)(unsafe.Add(a, _consts[41]))
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = ai
	aj = *(*int64)(unsafe.Add(a, _consts[42]))
	*(*int64)(unsafe.Add(a, uint32(c)+44)) = aj
	m.StepsLeft = b - 1
	Fn312(m, 11164596)
	a = m.M
	b = m.StepsLeft
	D = *(*int32)(unsafe.Add(a, _consts[43]))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = D
	E = 0
	F = *(*int32)(unsafe.Add(a, _consts[44]))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = F
	ak = *(*int64)(unsafe.Add(a, _consts[45]))
	*(*int64)(unsafe.Add(a, uint32(c)+84)) = base.I64_rotl(ak, int64(32))
	G = *(*int32)(unsafe.Add(a, _consts[46]))
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = G
	H = *(*int32)(unsafe.Add(a, _consts[47]))
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = H
	I = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = I
	J = *(*int32)(unsafe.Add(a, _consts[49]))
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = J
	K = *(*int32)(unsafe.Add(a, _consts[50]))
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = K
	L = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = L
	N = *(*int32)(unsafe.Add(a, _consts[52]))
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = N
	O = *(*int32)(unsafe.Add(a, _consts[53]))
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = O
	P = *(*int32)(unsafe.Add(a, _consts[54]))
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = P
	Q = *(*int32)(unsafe.Add(a, _consts[55]))
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = Q
	*(*int32)(unsafe.Add(a, _consts[45])) = E
	R = *(*int32)(unsafe.Add(a, _consts[56]))
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = R
	m.StepsLeft = b - 1
	Fn494(m, d+144, l2)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[55])) = 0
	m.StepsLeft = b - 1
	e = Fn5405(m, 32768)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int32)(unsafe.Add(a, _consts[56])) = e
	*(*int32)(unsafe.Add(a, _consts[43])) = 8
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = e + 32768
	*(*int32)(unsafe.Add(a, uint32(e))) = e + 16
	m.StepsLeft = b - 1
	U = Fn470(m)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, _consts[55]))
	if U == 0 {
		n = j
		goto d
	}
	m.StepsLeft = b - 1
	Fn447(m, j)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, _consts[56]))
	f = X
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = *(*int32)(unsafe.Add(a, uint32(f)+8))
	m.StepsLeft = b - 1
	Fn5416(m, f)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if k != 0 {
		f = k
		goto e
	}
	l = 0
	*(*int32)(unsafe.Add(a, _consts[55])) = l
	n = l
d:
	Z = *(*int32)(unsafe.Add(a, _consts[56]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = Z
	m.StepsLeft = b - 1
	Fn483(m, d+8)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*uint8)(unsafe.Add(a, _consts[29])) = uint8(t)
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(d)+153)))
	if ab == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)+144))
	ac = *(*int32)(unsafe.Add(a, uint32(g)))
	o = ac + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = o
	if o != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn5416(m, g)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
b:
	m.G0 = d + 160
	m.StepsLeft = b
	return n
a:
	m.StepsLeft = b
	return 0
}
func Fn577(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, d, e, k, l, n, o, p, f, g, q, r, s, c, h, t int32
	var u, i, v, w, x, j int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	switch l2 {
	case 0:
		goto b
	case 1:
		goto c
	case 2:
		goto d
	default:
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(l3))) = x
	return -1
a:
	j = -1
	*(*int32)(unsafe.Add(a, uint32(l3))) = j
	return j
d:
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	c = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if l1 < 1 {
		goto e
	}
	h = c + l1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(l3))) = h
	t = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+56)))
	u = t & 65015
	*(*uint16)(unsafe.Add(a, uint32(l0)+56)) = uint16(u)
	return 0
b:
	if -1 < l1 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	g = -1
	*(*int32)(unsafe.Add(a, uint32(l3))) = g
	return g
c:
	if -1 < l1 {
		goto g
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if uint32(0-l1) <= uint32(d) {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	goto a
g:
	n = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+56)))
	o = n & 65015
	*(*uint16)(unsafe.Add(a, uint32(l0)+56)) = uint16(o)
	p = *(*int32)(unsafe.Add(a, uint32(b)+4))
	f = p + l1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(l3))) = f
	return 0
h:
	e = d + l1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(l3))) = e
	k = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+56)))
	l = k & 65015
	*(*uint16)(unsafe.Add(a, uint32(l0)+56)) = uint16(l)
	return 0
f:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(l3))) = l1
	q = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+56)))
	r = q & 65015
	*(*uint16)(unsafe.Add(a, uint32(l0)+56)) = uint16(r)
	return 0
e:
	if !(uint32(0-l1) <= uint32(c)) {
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
		goto a
	}
	i = c + l1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(l3))) = i
	v = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+56)))
	w = v & 65015
	*(*uint16)(unsafe.Add(a, uint32(l0)+56)) = uint16(w)
	return 0
}
func Fn674(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, r, e, f, s, j, t, u, h, c, v, g, w, k, x, y int32
	var z, A, B, l, d, n, o, C, p, q int32
	i = 0
	r = m.G0
	e = r - 16
	m.G0 = e
	m.StepsLeft = a - 1
	f = Fn680(m, l2)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	j = 0
	if l3 == j {
		h = j
		goto c
	}
	m.StepsLeft = a - 1
	t = Fn680(m, l3)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	h = t
c:
	switch l0 + -124 {
	case 0:
		goto d
	case 1:
		c = i
		goto a
	case 2:
		goto e
	default:
	}
	if l0 == 33 {
		goto f
	}
	if l0 == 38 {
		goto g
	}
	if l0 != 94 {
		c = i
		goto a
	}
	c = h ^ f
a:
	v = *(*int32)(unsafe.Add(b, _consts[57]))
	if v == 2 {
		goto h
	}
	*(*int32)(unsafe.Add(b, uint32(e))) = c
	m.StepsLeft = a - 1
	g = Fn7183(m, e+4, 8513758, e)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	k = g&-8 + 24
	x = int32(*(*uint8)(unsafe.Add(b, _consts[58])))
	if x != 1 {
		goto i
	}
	m.StepsLeft = a - 1
	y = Fn5420(m, k)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	l = 150
	d = y
j:
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = g
	n = 0
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = n
	*(*int32)(unsafe.Add(b, uint32(d)+4)) = l
	*(*int32)(unsafe.Add(b, uint32(d))) = 1
	o = d + 16
	if g == n {
		goto k
	}
	base.MemoryCopy(m, o, e+4, g)
k:
	C = 0
	*(*uint8)(unsafe.Add(b, uint32(o+g))) = uint8(C)
	p = 262
	q = d
l:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = p
	*(*int32)(unsafe.Add(b, uint32(l1))) = q
	m.G0 = e + 16
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a
	return
f:
	c = base.B2i32(f == 0)
	goto a
e:
	c = f ^ -1
	goto a
g:
	c = h & f
	goto a
d:
	c = h | f
	goto a
h:
	p = 4
	q = c
	goto l
i:
	m.StepsLeft = a - 1
	A = Fn5415(m, k)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	l = 22
	d = A
	goto j
}
func Fn695(m *base.Module) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c, d, e, f, g, h, i, j, k, l, n, o, p, q, r int32
	var s, t, u, v, w, x, y, z, A, B, C, D, E, F, G, H int32
	var I, J, K, L, M, N, O, P, Q, R, S, T, U, V int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = b, d, f, h, j, l, o, q, s, u, w, y, A, C, E, G
	_, _, _, _, _, _, _ = I, K, M, O, Q, S, U
	m.StepsLeft = a - 1
	b = Fn2725(m, 8570985, 69)
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	d = Fn2725(m, 8571166, 41)
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	f = Fn2725(m, 8570803, 20)
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	h = Fn2725(m, 8571055, 33)
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	j = Fn2725(m, 8571462, 104)
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	l = Fn2725(m, 8570954, 30)
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	o = Fn2725(m, 8570901, 52)
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	q = Fn2725(m, 8570758, 44)
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	s = Fn2725(m, 8570596, 93)
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	u = Fn2725(m, 8570824, 52)
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	w = Fn2725(m, 8571590, 22)
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	y = Fn2725(m, 8571567, 22)
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	A = Fn2725(m, 8571089, 32)
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	C = Fn2725(m, 8571122, 43)
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	E = Fn2725(m, 8570877, 23)
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	G = Fn2725(m, 8571297, 62)
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	I = Fn2725(m, 8571360, 48)
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	K = Fn2725(m, 8571208, 88)
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	M = Fn2725(m, 8571409, 20)
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	O = Fn2725(m, 8571430, 31)
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Q = Fn2725(m, 8570690, 67)
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	S = Fn2725(m, 8388700, 140)
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	U = Fn2725(m, 8571620, 341)
	a = m.StepsLeft
	V = m.ExcPending
	if V == 0 {
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
}
func Fn720(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bb, u, ah, p, bc, v, bd, w, be, ai, x, bf, G, j, aj, ak int32
	var al, am, H, an, ao, ap, I, aq, ar, bg, q, k, as, d, J, r int32
	var f, at, h, bh, bi, bj, bk, bl, bm, bn, bo, l, bp, au, K, bq int32
	var av, L, br, aw, N, bs, ax, O, bt, ay, P, bu, az, aA, bv, Q int32
	var aB, bw, aC, aD, y, bx, R, by, bz, S, aE, bA, aF, c, bB, aG int32
	var aH, z, A, aI, bC, bD, B, bE, C, bF, aJ, D, bG, T, n, aK int32
	var aL, aM, aN, U, aO, aP, aQ, V, aR, aS, bH, s, E, aT, e, W int32
	var t, g, aU, i, bI, bJ, bK, bL, bM, bN, bO, bP, o, bQ, aV, X int32
	var bR, aW, Y, bS, aX, Z, bT, aY, aa, bU, aZ, ab, bV, a0, a1, bW int32
	var ac, a2, bX, a3, a4, F, bY, ad, bZ, b0, ae, a5, a6, b1, b2, b3 int32
	var a7, a8, b4, b5, b6, b7, b8, a9, b9, ca, af, ba, cb, ag int32
	bb = m.G0
	u = bb - 16
	m.G0 = u
	ah = *(*int32)(unsafe.Add(a, _consts[59]))
	if ah != 0 {
		goto y
	}
	p = 11164924
z:
	if l0&3 == 0 {
		j = l0
		goto a
	}
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if bc != 0 {
		goto A
	}
	k = l0 - l0
B:
	as = 0
	d = 5381
	J = as
	r = as
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f = l0 + J
	at = k + r
	if uint32(at) < 8 {
		goto D
	}
	h = 33
	bh = int32(*(*int8)(unsafe.Add(a, uint32(f))))
	bi = int32(*(*int8)(unsafe.Add(a, uint32(f+1))))
	bj = int32(*(*int8)(unsafe.Add(a, uint32(f+2))))
	bk = int32(*(*int8)(unsafe.Add(a, uint32(f+3))))
	bl = int32(*(*int8)(unsafe.Add(a, uint32(f+4))))
	bm = int32(*(*int8)(unsafe.Add(a, uint32(f+5))))
	bn = int32(*(*int8)(unsafe.Add(a, uint32(f+6))))
	bo = int32(*(*int8)(unsafe.Add(a, uint32(f+7))))
	d = (((((((d*h+bh)*h+bi)*h+bj)*h+bk)*h+bl)*h+bm)*h+bn)*h + bo
	J = J + 8
	r = r + -8
	goto C
f:
	m.G0 = u + 16
	m.StepsLeft = b
	return ag
g:
	*(*int32)(unsafe.Add(a, uint32(u))) = l0
	ba = 0
	m.StepsLeft = b - 1
	Fn6840(m, ba, 2, af, u)
	a = m.M
	b = m.StepsLeft
	cb = m.ExcPending
	if cb != 0 {
		goto b
	}
	ag = ba
	goto f
j:
	af = 8565457
	goto g
k:
	m.StepsLeft = b - 1
	Fn5416(m, c)
	a = m.M
	b = m.StepsLeft
	ca = m.ExcPending
	if ca != 0 {
		goto b
	}
	if A != 0 {
		ag = A
		goto f
	}
	if aI == 0 {
		af = aE
		goto g
	}
	goto j
E:
	b7 = *(*int32)(unsafe.Add(a, uint32(S)))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	m.StepsLeft = b - 1
	a9 = m.T0[b8].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, l2)
	a = m.M
	b = m.StepsLeft
	b9 = m.ExcPending
	if b9 != 0 {
		goto b
	}
	if a9 == 0 {
		goto j
	}
	ag = a9
	goto f
y:
	p = ah
	goto z
c:
	k = q - l0
	goto B
a:
	aj = j + -5
	ak = j + -4
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	al = 4
	am = aj + al
	H = ak + al
	an = *(*int32)(unsafe.Add(a, uint32(H)))
	ao = -2139062144
	if (16843008-an|an)&ao == ao {
		aj = am
		ak = H
		goto F
	}
	ap = am
	I = H
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aq = 1
	ar = ap + aq
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if bg != 0 {
		ap = ar
		I = I + aq
		goto G
	}
	q = ar
	goto c
A:
	v = l0 + 1
	if v&3 == 0 {
		j = v
		goto a
	}
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if bd == 0 {
		q = v
		goto c
	}
	w = l0 + 2
	if w&3 == 0 {
		j = w
		goto a
	}
	be = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if be == 0 {
		q = w
		goto c
	}
	ai = 3
	x = l0 + ai
	if x&ai == 0 {
		j = x
		goto a
	}
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if bf == 0 {
		q = x
		goto c
	}
	G = l0 + 4
	if G&3 != 0 {
		q = G
		goto c
	}
	j = G
	goto a
H:
	if S != 0 {
		goto E
	}
	aE = 8565496
	m.StepsLeft = b - 1
	bA = Fn7221(m, l0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	aF = Fn7208(m, l0, 46, bA+1)
	a = m.M
	b = m.StepsLeft
	if aF == 0 {
		af = aE
		goto g
	}
	m.StepsLeft = b - 1
	c = Fn5419(m, 1, k, 3)
	a = m.M
	b = m.StepsLeft
	bB = m.ExcPending
	if bB != 0 {
		goto b
	}
	aG = k + 1
	if aG == 0 {
		goto I
	}
	base.MemoryCopy(m, c, l0, aG)
I:
	aH = 0
	z = c + (aF - l0)
	A = aH
	aI = aH
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if z == 0 {
		goto k
	}
	if A != 0 {
		goto k
	}
	bC = 42
	*(*uint16)(unsafe.Add(a, uint32(z)+1)) = uint16(bC)
	if c&3 == 0 {
		n = c
		goto d
	}
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if bD != 0 {
		goto K
	}
	E = c - c
L:
	aT = 0
	e = 5381
	W = aT
	t = aT
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = c + W
	aU = E + t
	if uint32(aU) < 8 {
		goto N
	}
	i = 33
	bI = int32(*(*int8)(unsafe.Add(a, uint32(g))))
	bJ = int32(*(*int8)(unsafe.Add(a, uint32(g+1))))
	bK = int32(*(*int8)(unsafe.Add(a, uint32(g+2))))
	bL = int32(*(*int8)(unsafe.Add(a, uint32(g+3))))
	bM = int32(*(*int8)(unsafe.Add(a, uint32(g+4))))
	bN = int32(*(*int8)(unsafe.Add(a, uint32(g+5))))
	bO = int32(*(*int8)(unsafe.Add(a, uint32(g+6))))
	bP = int32(*(*int8)(unsafe.Add(a, uint32(g+7))))
	e = (((((((e*i+bI)*i+bJ)*i+bK)*i+bL)*i+bM)*i+bN)*i+bO)*i + bP
	W = W + 8
	t = t + -8
	goto M
D:
	l = l0 - r
	switch at {
	default:
		Q = d
	case 1:
		goto O
	case 2:
		ay = d
		P = l
		goto l
	case 3:
		goto P
	case 4:
		aw = d
		N = l
		goto m
	case 5:
		goto Q
	case 6:
		au = d
		K = l
		goto n
	case 7:
		goto R
	}
S:
	aB = *(*int32)(unsafe.Add(a, uint32(p)+16))
	bw = *(*int32)(unsafe.Add(a, uint32(p)+12))
	aC = aB + (bw|Q)<<2
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	if aD != -1 {
		goto U
	}
	S = 0
V:
	goto H
o:
	bv = int32(*(*int8)(unsafe.Add(a, uint32(aA))))
	Q = az*33 + bv
	goto S
l:
	bu = int32(*(*int8)(unsafe.Add(a, uint32(P))))
	az = ay*33 + bu
	aA = P + 1
	goto o
p:
	bt = int32(*(*int8)(unsafe.Add(a, uint32(O))))
	ay = ax*33 + bt
	P = O + 1
	goto l
m:
	bs = int32(*(*int8)(unsafe.Add(a, uint32(N))))
	ax = aw*33 + bs
	O = N + 1
	goto p
q:
	br = int32(*(*int8)(unsafe.Add(a, uint32(L))))
	aw = av*33 + br
	N = L + 1
	goto m
n:
	bq = int32(*(*int8)(unsafe.Add(a, uint32(K))))
	av = au*33 + bq
	L = K + 1
	goto q
R:
	bp = int32(*(*int8)(unsafe.Add(a, uint32(f))))
	au = d*33 + bp
	K = l0 - r + 1
	goto n
O:
	az = d
	aA = l
	goto o
P:
	ax = d
	O = l
	goto p
Q:
	av = d
	L = l
	goto q
U:
	y = aB + aD
	bx = *(*int32)(unsafe.Add(a, uint32(y)+16))
	if bx != Q|-2147483648 {
		goto h
	}
	R = *(*int32)(unsafe.Add(a, uint32(y)+20))
	if R == 0 {
		goto h
	}
	by = *(*int32)(unsafe.Add(a, uint32(R)+12))
	if by != k {
		goto h
	}
	m.StepsLeft = b - 1
	bz = Fn7207(m, R+16, l0, k)
	a = m.M
	b = m.StepsLeft
	if bz == 0 {
		S = y
		goto V
	}
h:
	aC = y + 12
	goto T
b:
	m.StepsLeft = b
	return 0
r:
	b4 = 0
	*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(b4)
	m.StepsLeft = b - 1
	b5 = Fn7221(m, c)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	b6 = Fn7208(m, c, 46, b5+1)
	a = m.M
	b = m.StepsLeft
	z = b6
	A = a7
	aI = a8
	goto J
W:
	a6 = *(*int32)(unsafe.Add(a, uint32(ae)))
	b1 = *(*int32)(unsafe.Add(a, uint32(a6)))
	m.StepsLeft = b - 1
	b2 = m.T0[b1].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, l2)
	a = m.M
	b = m.StepsLeft
	b3 = m.ExcPending
	if b3 != 0 {
		goto b
	}
	a7 = b2
	a8 = a6
	goto r
e:
	E = s - c
	goto L
d:
	aK = n + -5
	aL = n + -4
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aM = 4
	aN = aK + aM
	U = aL + aM
	aO = *(*int32)(unsafe.Add(a, uint32(U)))
	aP = -2139062144
	if (16843008-aO|aO)&aP == aP {
		aK = aN
		aL = U
		goto X
	}
	aQ = aN
	V = U
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aR = 1
	aS = aQ + aR
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if bH != 0 {
		aQ = aS
		V = V + aR
		goto Y
	}
	s = aS
	goto e
K:
	B = c + 1
	if B&3 == 0 {
		n = B
		goto d
	}
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if bE == 0 {
		s = B
		goto e
	}
	C = c + 2
	if C&3 == 0 {
		n = C
		goto d
	}
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if bF == 0 {
		s = C
		goto e
	}
	aJ = 3
	D = c + aJ
	if D&aJ == 0 {
		n = D
		goto d
	}
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if bG == 0 {
		s = D
		goto e
	}
	T = c + 4
	if T&3 != 0 {
		s = T
		goto e
	}
	n = T
	goto d
Z:
	if ae != 0 {
		goto W
	}
	a5 = 0
	a7 = a5
	a8 = a5
	goto r
N:
	o = c - t
	switch aU {
	default:
		ac = e
	case 1:
		goto aa
	case 2:
		aZ = e
		ab = o
		goto s
	case 3:
		goto ab
	case 4:
		aX = e
		Z = o
		goto t
	case 5:
		goto ac
	case 6:
		aV = e
		X = o
		goto u
	case 7:
		goto ad
	}
ae:
	a2 = *(*int32)(unsafe.Add(a, uint32(p)+16))
	bX = *(*int32)(unsafe.Add(a, uint32(p)+12))
	a3 = a2 + (bX|ac)<<2
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	if a4 != -1 {
		goto ag
	}
	ae = 0
ah:
	goto Z
v:
	bW = int32(*(*int8)(unsafe.Add(a, uint32(a1))))
	ac = a0*33 + bW
	goto ae
s:
	bV = int32(*(*int8)(unsafe.Add(a, uint32(ab))))
	a0 = aZ*33 + bV
	a1 = ab + 1
	goto v
w:
	bU = int32(*(*int8)(unsafe.Add(a, uint32(aa))))
	aZ = aY*33 + bU
	ab = aa + 1
	goto s
t:
	bT = int32(*(*int8)(unsafe.Add(a, uint32(Z))))
	aY = aX*33 + bT
	aa = Z + 1
	goto w
x:
	bS = int32(*(*int8)(unsafe.Add(a, uint32(Y))))
	aX = aW*33 + bS
	Z = Y + 1
	goto t
u:
	bR = int32(*(*int8)(unsafe.Add(a, uint32(X))))
	aW = aV*33 + bR
	Y = X + 1
	goto x
ad:
	bQ = int32(*(*int8)(unsafe.Add(a, uint32(g))))
	aV = e*33 + bQ
	X = c - t + 1
	goto u
aa:
	a0 = e
	a1 = o
	goto v
ab:
	aY = e
	aa = o
	goto w
ac:
	aW = e
	Y = o
	goto x
ag:
	F = a2 + a4
	bY = *(*int32)(unsafe.Add(a, uint32(F)+16))
	if bY != ac|-2147483648 {
		goto i
	}
	ad = *(*int32)(unsafe.Add(a, uint32(F)+20))
	if ad == 0 {
		goto i
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	if bZ != E {
		goto i
	}
	m.StepsLeft = b - 1
	b0 = Fn7207(m, ad+16, c, E)
	a = m.M
	b = m.StepsLeft
	if b0 == 0 {
		ae = F
		goto ah
	}
i:
	a3 = F + 12
	goto af
}
func Fn749(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var D, c, E, F, G, d, H, h, I, i, J, q, j, K, l, e int32
	var r, s, t, u, n, v, w, x, o, y, z, L, f, A, p, N int32
	var k, O, g, P, Q, R, S, T, U, V, W, X, B, Y, Z, aa int32
	var ab, ac, ad, C, ae, af, ag int32
	D = m.G0
	c = D - 80
	m.G0 = c
	E = *(*int32)(unsafe.Add(b, uint32(l0)+44))
	if E != 0 {
		goto f
	}
	F = *(*int32)(unsafe.Add(b, uint32(l0)+48))
	if F == 0 {
		goto g
	}
f:
	G = *(*int32)(unsafe.Add(b, _consts[60]))
	if G != 0 {
		goto h
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	if d&3 == 0 {
		e = d
		goto b
	}
	H = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if H != 0 {
		goto i
	}
	A = d - d
j:
	m.StepsLeft = a - 1
	p = Fn276(m, d, A)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	k = p + 16
	O = *(*int32)(unsafe.Add(b, uint32(p)+12))
	g = k
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(k+O) <= uint32(g) {
		goto l
	}
	P = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	Q = int32(*(*uint8)(unsafe.Add(b, uint32(P)+uint32(_consts[61]))))
	*(*uint8)(unsafe.Add(b, uint32(g))) = uint8(Q)
	g = g + 1
	goto k
c:
	m.G0 = c + 80
	m.StepsLeft = a
	return
g:
	C = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	ae = *(*int32)(unsafe.Add(b, _consts[60]))
	if ae != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = C
	m.StepsLeft = a - 1
	Fn750(m, 8573406, c)
	b = m.M
	a = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto c
e:
	B = *(*int32)(unsafe.Add(b, uint32(l0)+44))
	if B == 0 {
		goto n
	}
	m.StepsLeft = a - 1
	m.T0[B].(func(*base.Module, int32))(m, l0)
	b = m.M
	a = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto c
h:
	m.StepsLeft = a - 1
	Fn751(m)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	*(*int32)(unsafe.Add(b, uint32(c)+64)) = V
	m.StepsLeft = a - 1
	Fn752(m, 1, c+64)
	b = m.M
	a = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn753(m)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto e
d:
	A = f - d
	goto j
b:
	r = e + -5
	s = e + -4
o:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	t = 4
	u = r + t
	n = s + t
	v = *(*int32)(unsafe.Add(b, uint32(n)))
	w = -2139062144
	if (16843008-v|v)&w == w {
		r = u
		s = n
		goto o
	}
	x = u
	o = n
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	y = 1
	z = x + y
	L = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	if L != 0 {
		x = z
		o = o + y
		goto p
	}
	f = z
	goto d
i:
	h = d + 1
	if h&3 == 0 {
		e = h
		goto b
	}
	I = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if I == 0 {
		f = h
		goto d
	}
	i = d + 2
	if i&3 == 0 {
		e = i
		goto b
	}
	J = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if J == 0 {
		f = i
		goto d
	}
	q = 3
	j = d + q
	if j&q == 0 {
		e = j
		goto b
	}
	K = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if K == 0 {
		f = j
		goto d
	}
	l = d + 4
	if l&3 != 0 {
		f = l
		goto d
	}
	e = l
	goto b
a:
	m.StepsLeft = a
	return
l:
	R = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	*(*int32)(unsafe.Add(b, uint32(c)+56)) = R
	*(*int32)(unsafe.Add(b, uint32(c)+52)) = k
	*(*int32)(unsafe.Add(b, uint32(c)+48)) = k
	m.StepsLeft = a - 1
	Fn750(m, 8579798, c+48)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn5416(m, p)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto e
n:
	m.StepsLeft = a - 1
	Fn751(m)
	b = m.M
	a = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(b, uint32(l0)+48))
	*(*int32)(unsafe.Add(b, uint32(c)+36)) = aa
	*(*int32)(unsafe.Add(b, uint32(c)+32)) = 8455536
	m.StepsLeft = a - 1
	Fn754(m, 2, c+32)
	b = m.M
	a = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn753(m)
	b = m.M
	a = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn682(m, l0)
	b = m.M
	a = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto c
m:
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = C
	m.StepsLeft = a - 1
	Fn750(m, 8572855, c+16)
	b = m.M
	a = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn858(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, c, r, e, s, t, u, v, w, f, g, h, i, j, k, l int32
	var n, x, y, z, A, B, C, D int32
	var E, F, G, H, I, J, K, L, N, d, o int64
	var p float64
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0+-8))))
	if q == 0 {
		goto b
	}
	c = l0 + -16
	r = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	switch r + -1 {
	case 0:
		goto d
	default:
	case 3:
		goto e
	case 5:
		goto f
	}
b:
	m.StepsLeft = b - 1
	C = Fn3129(m, l0, l1, l2, l3, l4)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto g
	}
	m.StepsLeft = b
	return C
h:
	*(*int32)(unsafe.Add(a, uint32(l4)+8)) = 2
	m.StepsLeft = b
	return l4
c:
	*(*int32)(unsafe.Add(a, uint32(l4)+8)) = 4
	*(*uint32)(unsafe.Add(a, uint32(l4))) = uint32(o)
	m.StepsLeft = b
	return l4
a:
	if d == -9999999 {
		goto h
	}
	o = d
	goto c
i:
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	N = *(*int64)(unsafe.Add(a, uint32(B)+8))
	d = N
	goto a
j:
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	L = *(*int64)(unsafe.Add(a, uint32(A)+48))
	p = base.F64_div(base.F64_convert_i64_s(L), float64(1e+06))
	if base.F64_ne(p, float64(-1)) != 0 {
		goto k
	}
	o = -1
	goto c
e:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if y != 1937334628 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	K = *(*int64)(unsafe.Add(a, uint32(z)+72))
	d = K
	goto a
f:
	f = l1 + 16
	g = 8401557
	h = 6
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if i != j {
		goto m
	}
	k = 1
	l = h + -1
	if l != 0 {
		f = f + k
		g = g + k
		h = l
		goto l
	}
	n = 0
n:
	if n != 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	J = int64(*(*int32)(unsafe.Add(a, uint32(x)+68)))
	d = J
	goto a
d:
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	switch e + -100 {
	case 0:
		goto o
	case 1, 3, 6, 7, 8:
		goto b
	case 2:
		goto j
	case 4:
		goto p
	case 5:
		goto q
	case 9:
		goto i
	default:
	}
	if e == 115 {
		goto r
	}
	if e != 121 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	E = *(*int64)(unsafe.Add(a, uint32(s)))
	d = E
	goto a
r:
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	I = *(*int64)(unsafe.Add(a, uint32(w)+40))
	d = I
	goto a
q:
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	H = *(*int64)(unsafe.Add(a, uint32(v)+32))
	d = H
	goto a
p:
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	G = *(*int64)(unsafe.Add(a, uint32(u)+24))
	d = G
	goto a
o:
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	F = *(*int64)(unsafe.Add(a, uint32(t)+16))
	d = F
	goto a
m:
	n = i - j
	goto n
k:
	*(*int32)(unsafe.Add(a, uint32(l4)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(l4))) = p
	m.StepsLeft = b
	return l4
g:
	m.StepsLeft = b
	return 0
}
func Fn932(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var Q, c, R, v, S, q, r, T, U, w, V, W, h, X, x, y int32
	var Y, Z, aa, d, ab, z, A, e, ac, i, ad, j, ae, k, af, s int32
	var f, B, C, D, E, t, F, G, H, u, I, J, ag, g, K, l int32
	var n, o, p, ah, L, N, ai, O, P, aj, ak, al, am int32
	Q = m.G0
	c = Q - 16
	m.G0 = c
	R = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if R == 2 {
		goto f
	}
	v = 2
	m.StepsLeft = a - 1
	Fn3420(m, v, v)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	q = 0
	l = 1
	n = q
	o = q
	p = q
d:
	m.StepsLeft = a - 1
	Fn3421(m, l, p, 0, n, o)
	b = m.M
	a = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
g:
	m.G0 = c + 16
	m.StepsLeft = a
	return
e:
	N = 16
	ai = *(*int32)(unsafe.Add(b, uint32(c)+8))
	O = *(*int32)(unsafe.Add(b, _consts[62]))
	if O != 0 {
		P = O
		goto h
	}
	P = 9004296
h:
	m.StepsLeft = a - 1
	aj = Fn804(m, ai+N, d+N, L, c+4, P, 178)
	b = m.M
	a = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = *(*int32)(unsafe.Add(b, uint32(c)+4))
	m.StepsLeft = a - 1
	Fn931(m, l1, aj, al)
	b = m.M
	a = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto g
f:
	r = l0 + 48
	T = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if T != 6 {
		goto i
	}
	U = *(*int32)(unsafe.Add(b, uint32(r)))
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = U
j:
	h = l0 + 64
	X = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	if X != 6 {
		goto k
	}
	x = *(*int32)(unsafe.Add(b, uint32(h)))
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = x
	d = x
l:
	if d != 0 {
		goto m
	}
	ab = *(*int32)(unsafe.Add(b, 12))
	L = ab
	goto e
a:
	m.StepsLeft = a
	return
i:
	w = 1
	m.StepsLeft = a - 1
	V = Fn3453(m, r, c+8, w)
	b = m.M
	a = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V != 0 {
		goto j
	}
	l = 9
	n = 4
	o = r
	p = w
	goto d
k:
	y = 2
	m.StepsLeft = a - 1
	Y = Fn3453(m, h, c+12, y)
	b = m.M
	a = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y == 0 {
		l = 9
		n = 16
		o = h
		p = y
		goto d
	}
	aa = *(*int32)(unsafe.Add(b, uint32(c)+12))
	d = aa
	goto l
m:
	z = 16
	A = *(*int32)(unsafe.Add(b, uint32(d)+12))
	e = d + z
	if e&3 == 0 {
		f = e
		goto b
	}
	ac = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if ac != 0 {
		goto n
	}
	K = e - e
o:
	if A == K {
		L = A
		goto e
	}
	l = 9
	n = z
	o = h
	p = 2
	goto d
c:
	K = g - e
	goto o
b:
	B = f + -5
	C = f + -4
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	D = 4
	E = B + D
	t = C + D
	F = *(*int32)(unsafe.Add(b, uint32(t)))
	G = -2139062144
	if (16843008-F|F)&G == G {
		B = E
		C = t
		goto p
	}
	H = E
	u = t
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	I = 1
	J = H + I
	ag = int32(*(*uint8)(unsafe.Add(b, uint32(u))))
	if ag != 0 {
		H = J
		u = u + I
		goto q
	}
	g = J
	goto c
n:
	i = d + 17
	if i&3 == 0 {
		f = i
		goto b
	}
	ad = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if ad == 0 {
		g = i
		goto c
	}
	j = d + 18
	if j&3 == 0 {
		f = j
		goto b
	}
	ae = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if ae == 0 {
		g = j
		goto c
	}
	k = d + 19
	if k&3 == 0 {
		f = k
		goto b
	}
	af = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	if af == 0 {
		g = k
		goto c
	}
	s = d + 20
	if s&3 != 0 {
		g = s
		goto c
	}
	f = s
	goto b
}
func Fn959(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, c, i, j, v, k, d, w, x, l, y, z, e, A, B, n int32
	var C, D, f, E, F, o, G, H, g, h, p, q, r, s, I, J int32
	var t, K, L, N, O, P int32
	u = m.G0
	c = u - 32
	m.G0 = c
	i = 1
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = i
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if j&-2 == 2 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn3420(m, 2, 3)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	k = 0
	p = i
	q = k
	r = k
e:
	s = 0
	m.StepsLeft = b - 1
	Fn3421(m, p, q, s, s, r)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
f:
	m.G0 = c + 32
	m.StepsLeft = b
	return
b:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	t = Fn842(m, J)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 776
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = t
	L = *(*int32)(unsafe.Add(a, uint32(c)+12))
	N = *(*int32)(unsafe.Add(a, uint32(c)+8))
	O = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	Fn958(m, c+16, L, N, O)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l1))) = t
	goto f
d:
	d = l0 + 48
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if w != 4 {
		goto g
	}
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = x
h:
	e = l0 + 64
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if A != 4 {
		goto i
	}
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = B
j:
	if j == 2 {
		goto b
	}
	f = l0 + 80
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if E != 4 {
		goto k
	}
	F = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = F
	goto b
a:
	m.StepsLeft = b
	return
c:
	p = 9
	q = g
	r = h
	goto e
g:
	l = 1
	m.StepsLeft = b - 1
	y = Fn3446(m, d, c+12, l)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y == 0 {
		g = l
		h = d
		goto c
	}
	goto h
i:
	n = 2
	m.StepsLeft = b - 1
	C = Fn3446(m, e, c+8, n)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C == 0 {
		g = n
		h = e
		goto c
	}
	goto j
k:
	o = 3
	m.StepsLeft = b - 1
	G = Fn3446(m, f, c+4, o)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G != 0 {
		goto b
	}
	g = o
	h = f
	goto c
}
func Fn969(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b := m.M
	var j, k, a, d, f, g, h, l, n, o, p, q, r, s, t, u int32
	var v, w, x, y, i, z, A, B, C, D, e int32
	_, _, _ = n, v, z
	j = 0
	k = m.G0
	a = k - 272
	m.G0 = a
	base.MemoryFill(m, a+48, j, int32(224))
	d = l1 + 16
	*(*int32)(unsafe.Add(b, uint32(a)+36)) = d
	f = *(*int32)(unsafe.Add(b, _consts[62]))
	if f != 0 {
		g = f
		goto d
	}
	g = 9004296
d:
	m.StepsLeft = c - 1
	h = Fn783(m, a+36, a+44, a+48, a+40, g, 178)
	b = m.M
	c = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(a)+104)) = h
	if 4294247296 < uint32(h+-360000) {
		goto e
	}
	if l2 == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(b, uint32(a))) = d
	m.StepsLeft = c - 1
	n = Fn5312(m, l2, 0, 8560041, a)
	b = m.M
	c = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
f:
	p = *(*int32)(unsafe.Add(b, uint32(a)+108))
	m.StepsLeft = c - 1
	Fn5416(m, p)
	b = m.M
	c = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	e = 0
c:
	m.G0 = a + 272
	m.StepsLeft = c
	return e
a:
	m.StepsLeft = c
	return 0
g:
	m.StepsLeft = c - 1
	Fn946(m, l0, a+48)
	b = m.M
	c = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(b, uint32(a)+108))
	m.StepsLeft = c - 1
	Fn5416(m, C)
	b = m.M
	c = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	e = 1
	goto c
h:
	*(*int32)(unsafe.Add(b, uint32(a)+32)) = d
	i = 0
	m.StepsLeft = c - 1
	z = Fn5312(m, l2, i, 8560012, a+32)
	b = m.M
	c = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	e = i
	goto c
e:
	r = *(*int32)(unsafe.Add(b, uint32(a)+44))
	*(*int32)(unsafe.Add(b, uint32(a)+116)) = r
	s = *(*int32)(unsafe.Add(b, uint32(a)+40))
	if s != 0 {
		goto i
	}
	t = *(*int32)(unsafe.Add(b, uint32(a)+36))
	u = int32(*(*uint8)(unsafe.Add(b, uint32(t))))
	if u == 0 {
		goto g
	}
	if l2 == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(b, uint32(a)+16)) = d
	m.StepsLeft = c - 1
	v = Fn5312(m, l2, 0, 8560012, a+16)
	b = m.M
	c = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
j:
	x = *(*int32)(unsafe.Add(b, uint32(a)+108))
	m.StepsLeft = c - 1
	Fn5416(m, x)
	b = m.M
	c = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto b
i:
	if l2 != 0 {
		goto h
	}
	goto b
	goto b
}
func Fn977(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var C, e, k, D, l, E, g, F, n, o, p, q, G, H, f, I int32
	var J, r, K, L, N, h, d, s, O, P, t, c, u, v, i, j int32
	var w, x, y, z, A, B, Q, R int32
	var S int64
	C = m.G0
	e = C - 16
	m.G0 = e
	k = 1
	D = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if D == k {
		goto e
	}
	l = 1
	m.StepsLeft = a - 1
	Fn3420(m, l, l)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	g = 0
	n = k
	o = g
	p = g
	q = g
f:
	m.StepsLeft = a - 1
	Fn3421(m, n, o, 0, q, p)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
d:
	m.G0 = e + 16
	m.StepsLeft = a
	return
g:
	H = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	*(*int32)(unsafe.Add(b, uint32(e)+12)) = H + -24
	f = *(*int32)(unsafe.Add(b, uint32(l0)+48))
	m.StepsLeft = a - 1
	I = Fn972(m, e+12, f)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I != 0 {
		goto h
	}
	r = 0
	m.StepsLeft = a - 1
	Fn5351(m, r, 8409303, r)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto d
e:
	F = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if F == 7 {
		goto g
	}
	n = 9
	o = 1
	p = l0 + 48
	q = 6
	goto f
a:
	m.StepsLeft = a
	return
h:
	L = *(*int32)(unsafe.Add(b, uint32(f)+20))
	N = *(*int32)(unsafe.Add(b, uint32(f)+16))
	h = L
	d = N
	s = 0
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if h == 0 {
		goto d
	}
	O = int32(*(*uint8)(unsafe.Add(b, uint32(f)+8)))
	if O&4 == 0 {
		goto j
	}
	t = d + 16
	c = s
k:
	if c == 0 {
		goto b
	}
	u = int32(*(*uint8)(unsafe.Add(b, uint32(d)+8)))
	if u == 0 {
		goto b
	}
	if u == 10 {
		goto b
	}
	v = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if v == 8 {
		goto l
	}
	if v != 13 {
		goto c
	}
	i = c + 16
	j = 8483235
	w = 13
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	x = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	y = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if x != y {
		goto n
	}
	z = 1
	A = w + -1
	if A != 0 {
		i = i + z
		j = j + z
		w = A
		goto m
	}
	B = 0
o:
	if B != 0 {
		goto c
	}
b:
	h = h + -1
	d = t
	s = c
	goto i
j:
	P = *(*int32)(unsafe.Add(b, uint32(d)+20))
	t = d + 24
	c = P
	goto k
c:
	Q = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	m.StepsLeft = a - 1
	Fn923(m, Q, c, d)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto b
l:
	S = *(*int64)(unsafe.Add(b, uint32(c)+16))
	if S == 7308901816747256180 {
		goto b
	}
	goto c
n:
	B = x - y
	goto o
}
func Fn980(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, j, c, k, l, n, o, e, p, q, r, d, s, t, u, v int32
	var f, g, w, x, y, z, h, A, B, C, D, E int32
	var F, G int64
	i = 0
	j = m.G0
	c = j - 32
	m.G0 = c
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	n = *(*int32)(unsafe.Add(a, _consts[63]))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = n
	o = *(*int32)(unsafe.Add(a, _consts[64]))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 28
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 24
	if l == 8 {
		goto c
	}
	e = i
d:
	m.StepsLeft = b - 1
	p = Fn3463(m, k, e, 8526423, c)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	if p == -1 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+28))
	d = *(*int32)(unsafe.Add(a, uint32(r)))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(d+-24))))
	if s != 0 {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)+16))
	m.StepsLeft = b - 1
	Fn908(m, t)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
a:
	m.G0 = c + 32
	m.StepsLeft = b
	return
c:
	e = l0 + 16
	goto d
b:
	m.StepsLeft = b
	return
e:
	v = *(*int32)(unsafe.Add(a, uint32(c)+24))
	f = *(*int32)(unsafe.Add(a, uint32(v)))
	g = *(*int32)(unsafe.Add(a, uint32(f+-8)))
	if g != 0 {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(f)+16))
	m.StepsLeft = b - 1
	Fn908(m, w)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	goto a
f:
	y = *(*int32)(unsafe.Add(a, uint32(d+-20)))
	switch y + -1 {
	case 0:
		goto g
	case 1:
	case 2:
		goto h
	default:
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(d+-16)))
	E = *(*int32)(unsafe.Add(a, uint32(d+-4)))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = D + E*3600
	goto a
g:
	G = *(*int64)(unsafe.Add(a, uint32(d+-16)))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*uint32)(unsafe.Add(a, uint32(l1))) = uint32(G)
	goto a
h:
	F = *(*int64)(unsafe.Add(a, uint32(g)+176))
	z = *(*int32)(unsafe.Add(a, uint32(d+-16)))
	m.StepsLeft = b - 1
	h = Fn634(m, F, z)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = B
	m.StepsLeft = b - 1
	Fn652(m, h)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn994(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, B, c, g, h, i, C, j, e, D, k, l, E, F, n, o int32
	var G, f, H, I, p, J, K, q, r, s, t, u, v, w, L, x int32
	var N, y, O, P, z, Q, A, R, S, T, U, V, W, X int32
	_, _ = O, W
	d = 0
	B = m.G0
	c = B - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = d
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	h = -3
	if uint32(h) < uint32(g+h) {
		goto e
	}
	i = 1
	m.StepsLeft = b - 1
	Fn3420(m, i, 2)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	j = 0
	t = i
	u = j
	v = d
	w = j
f:
	m.StepsLeft = b - 1
	Fn3421(m, t, v, 0, u, w)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
c:
	m.G0 = c + 16
	m.StepsLeft = b
	return
b:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	N = *(*int32)(unsafe.Add(a, _consts[65]))
	if x != 0 {
		goto g
	}
	y = N
h:
	m.StepsLeft = b - 1
	O = Fn3473(m, l1, y)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = 0
	*(*int32)(unsafe.Add(a, uint32(z+-24))) = Q
	A = z + -32
	R = *(*int32)(unsafe.Add(a, _consts[66]))
	m.StepsLeft = b - 1
	S = Fn995(m, A, R, o+16, G, c+8)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S == 0 {
		goto c
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)+4))
	V = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	W = Fn996(m, A, U, V)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto c
e:
	e = l0 + 48
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if D != 6 {
		goto i
	}
	n = e
j:
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	G = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if g == 1 {
		goto b
	}
	f = l0 + 64
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if H != 4 {
		goto k
	}
	I = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = I
	goto b
a:
	m.StepsLeft = b
	return
d:
	t = 9
	u = q
	v = r
	w = s
	goto f
i:
	k = c + 12
	l = 1
	m.StepsLeft = b - 1
	E = Fn3453(m, e, k, l)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E != 0 {
		n = k
		goto j
	}
	q = 4
	r = l
	s = e
	goto d
k:
	p = 2
	m.StepsLeft = b - 1
	J = Fn3446(m, f, c+4, p)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J != 0 {
		goto b
	}
	q = 0
	r = p
	s = f
	goto d
g:
	y = x
	goto h
}
func Fn1100(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var ak, d, E, al, am, F, h, G, H, r, I, J, K, L, s, l int32
	var N, O, P, t, n, Q, R, u, S, T, o, an, e, f, ao, U int32
	var ap, aq, ar, as, p int32
	var at, V, i, c, W, X, j, Y float64
	var k, v, g, Z, aa, ab, ac, w, ad, ae, af, x, y, z, ag, ah int64
	var A, B, q, C, ai, D, aj int64
	ak = m.G0
	d = ak - 96
	m.G0 = d
	E = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+8)))
	if E == 4 {
		goto i
	}
	if uint32(l1+-37) < 4294967261 {
		goto b
	}
	if E != 5 {
		goto b
	}
	at = *(*float64)(unsafe.Add(b, uint32(l0)))
	V = base.F64_floor(at)
	if base.F64_ne(base.F64_abs(V), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(b, uint32(d))) = l1
	m.StepsLeft = a - 1
	Fn5355(m, 8513431, d)
	b = m.M
	a = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto c
	}
	p = 0
d:
	m.G0 = d + 96
	m.StepsLeft = a
	return p
k:
	aq = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	ar = Fn1099(m, aq, l1)
	b = m.M
	a = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto c
	}
	p = ar
	goto d
j:
	F = 0
	*(*uint8)(unsafe.Add(b, uint32(d)+80)) = uint8(F)
	i = base.F64_convert_i32_u(l1)
	h = d + 79
	G = F
	c = V
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	k = base.I64_reinterpret_f64(i)
	v = k << 1
	if v == 0 {
		goto e
	}
	if base.F64_ne(i, i) != 0 {
		goto e
	}
	g = base.I64_reinterpret_f64(c)
	H = 2047
	r = base.I32_wrap_i64(int64(uint64(g)>>52)) & H
	if r != H {
		goto m
	}
e:
	W = base.F64_mul(c, i)
	j = base.F64_div(W, W)
a:
	an = int32(*(*uint8)(unsafe.Add(b, uint32(base.I32_trunc_sat_f64_s(j))+uint32(_consts[67]))))
	*(*uint8)(unsafe.Add(b, uint32(h))) = uint8(an)
	e = G + 1
	if uint32(h) <= uint32(d+16) {
		goto n
	}
	Y = base.F64_div(c, i)
	if base.F64_ge(base.F64_abs(Y), float64(1)) != 0 {
		h = h + -1
		G = e
		c = Y
		goto l
	}
n:
	m.StepsLeft = a - 1
	f = Fn5415(m, e&-8+24)
	b = m.M
	a = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(f)+12)) = e
	U = 0
	*(*int32)(unsafe.Add(b, uint32(f)+8)) = U
	*(*int64)(unsafe.Add(b, uint32(f))) = 94489280513
	if e == U {
		goto o
	}
	base.MemoryCopy(m, f+16, h+0, e)
o:
	ap = 0
	*(*uint8)(unsafe.Add(b, uint32(f+e+16))) = uint8(ap)
	p = f
	goto d
b:
	am = *(*int32)(unsafe.Add(b, _consts[68]))
	p = am
	goto d
i:
	if 4294967260 < uint32(l1+-37) {
		goto k
	}
	goto b
c:
	m.StepsLeft = a
	return 0
m:
	Z = g << 1
	if uint64(v) < uint64(Z) {
		goto p
	}
	if Z == v {
		goto q
	}
	X = c
r:
	j = X
	goto a
p:
	I = base.I32_wrap_i64(int64(uint64(k)>>52)) & 2047
	if r != 0 {
		goto s
	}
	J = 0
	aa = g << 12
	if aa < 0 {
		s = J
		goto t
	}
	ab = aa
	K = J
u:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	L = K + -1
	ac = ab << 1
	if -1 < ac {
		ab = ac
		K = L
		goto u
	}
	s = L
t:
	w = g << (uint(base.I64_extend_i32_u(1-s)) % 64)
	l = s
v:
	if I != 0 {
		goto w
	}
	N = 0
	ad = k << 12
	if ad < 0 {
		t = N
		goto x
	}
	ae = ad
	O = N
y:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	P = O + -1
	af = ae << 1
	if -1 < af {
		ae = af
		O = P
		goto y
	}
	t = P
x:
	x = k << (uint(base.I64_extend_i32_u(1-t)) % 64)
	n = t
z:
	if l <= n {
		A = w
		u = l
		goto f
	}
	y = w
	Q = l
A:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	z = y - x
	if z < 0 {
		ag = y
		goto g
	}
	if z != 0 {
		ag = z
		goto g
	}
	j = base.F64_mul(c, float64(0))
	goto a
q:
	X = base.F64_mul(c, float64(0))
	goto r
s:
	w = g&4503599627370495 | 4503599627370496
	l = r
	goto v
w:
	x = k&4503599627370495 | 4503599627370496
	n = I
	goto z
f:
	B = A - x
	if B < 0 {
		q = A
		goto h
	}
	if B != 0 {
		q = B
		goto h
	}
	j = base.F64_mul(c, float64(0))
	goto a
B:
	A = ah
	u = n
	goto f
g:
	ah = ag << 1
	R = Q + -1
	if n < R {
		y = ah
		Q = R
		goto A
	}
	goto B
h:
	if 4503599627370495 < uint64(q) {
		D = q
		o = u
		goto C
	}
	C = q
	S = u
D:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	T = S + -1
	ai = C << 1
	if uint64(C) < 2251799813685248 {
		C = ai
		S = T
		goto D
	}
	D = ai
	o = T
C:
	if o < 1 {
		goto E
	}
	aj = D + -4503599627370496 | base.I64_extend_i32_u(o)<<52
F:
	j = base.F64_reinterpret_i64(aj | g&int64(-9223372036854775807-1))
	goto a
E:
	aj = int64(uint64(D) >> (uint(base.I64_extend_i32_u(1-o)) % 64))
	goto F
}
func Fn1147(m *base.Module, l0 int32, l1 int64) {
	o := m.StepsLeft
	a := m.M
	var x, p, y, j, k, c, d, z, e, q, f, E, F, r, G, H int64
	var I, J, K, L, l, s, g, N, O, t, P, Q, R, S, T, u int64
	var h, U, V, v, W, X, Y, Z, aa, ab, n, A, B, C, ac, ad int64
	var ae, af, ag, ah, ai, ax, aj, ay, az, aA, aB, aC, aD, D, aE, i int64
	var ak, al, w, am, an, ao, ap, aq, ar, as, aF int64
	var aG, b, at, au, aH, av, aw int32
	_ = aH
	x = 0
	aG = m.G0
	b = aG - 80
	m.G0 = b
	p = l1
	y = 6364136223846793005
	j = 1442695040888963407
	k = 2549297995355413924
	c = 4865540595714422341
	d = 1
	z = x
	e = x
	q = x
	for {
		o--
		if o < 0 {
			o = base.StepsOut(m, o)
		}
		if p == 0 {
			break
		}
		at = b + 64
		f = 32
		E = int64(uint64(c) >> (uint(f) % 64))
		F = int64(uint64(e) >> (uint(f) % 64))
		r = 4294967295
		G = c & r
		H = e & r
		I = G * H
		J = int64(uint64(I)>>(uint(f)%64)) + G*F
		K = J&r + E*H
		*(*int64)(unsafe.Add(a, uint32(at)+8)) = k*e + q*c + E*F + int64(uint64(J)>>(uint(f)%64)) + int64(uint64(K)>>(uint(f)%64))
		*(*int64)(unsafe.Add(a, uint32(at))) = K<<(uint(f)%64) | I&r
		au = b + 16
		L = 1
		l = p & L
		aH = base.B2i32(l == 0)
		if l == 0 {
			s = L
		} else {
			s = c
		}
		g = 32
		N = int64(uint64(s) >> (uint(g) % 64))
		O = int64(uint64(d) >> (uint(g) % 64))
		t = 4294967295
		P = s & t
		Q = d & t
		R = P * Q
		S = int64(uint64(R)>>(uint(g)%64)) + P*O
		T = S&t + N*Q
		*(*int64)(unsafe.Add(a, uint32(au)+8)) = (0-l)&k*d + z*s + N*O + int64(uint64(S)>>(uint(g)%64)) + int64(uint64(T)>>(uint(g)%64))
		*(*int64)(unsafe.Add(a, uint32(au))) = T<<(uint(g)%64) | R&t
		av = b + 32
		u = c + 1
		h = 32
		U = int64(uint64(u) >> (uint(h) % 64))
		V = int64(uint64(j) >> (uint(h) % 64))
		v = 4294967295
		W = u & v
		X = j & v
		Y = W * X
		Z = int64(uint64(Y)>>(uint(h)%64)) + W*V
		aa = Z&v + U*X
		*(*int64)(unsafe.Add(a, uint32(av)+8)) = (k+base.I64_extend_i32_u(base.B2i32(u == 0)))*j + y*u + U*V + int64(uint64(Z)>>(uint(h)%64)) + int64(uint64(aa)>>(uint(h)%64))
		*(*int64)(unsafe.Add(a, uint32(av))) = aa<<(uint(h)%64) | Y&v
		aw = b + 48
		ab = k * c
		n = 32
		A = int64(uint64(c) >> (uint(n) % 64))
		B = 4294967295
		C = c & B
		ac = C * C
		ad = C * A
		ae = int64(uint64(ac)>>(uint(n)%64)) + ad
		af = ae&B + ad
		*(*int64)(unsafe.Add(a, uint32(aw)+8)) = ab + ab + A*A + int64(uint64(ae)>>(uint(n)%64)) + int64(uint64(af)>>(uint(n)%64))
		*(*int64)(unsafe.Add(a, uint32(aw))) = af<<(uint(n)%64) | ac&B
		ag = *(*int64)(unsafe.Add(a, uint32(b)+64))
		ah = ag + j
		if l == 0 {
			ai = e
		} else {
			ai = ah
		}
		ax = *(*int64)(unsafe.Add(a, uint32(b)+72))
		if l == 0 {
			aj = q
		} else {
			aj = ax + y + base.I64_extend_i32_u(base.B2i32(uint64(ah) < uint64(ag)))
		}
		ay = *(*int64)(unsafe.Add(a, uint32(b)+56))
		az = *(*int64)(unsafe.Add(a, uint32(b)+48))
		aA = *(*int64)(unsafe.Add(a, uint32(b)+24))
		aB = *(*int64)(unsafe.Add(a, uint32(b)+16))
		aC = *(*int64)(unsafe.Add(a, uint32(b)+40))
		aD = *(*int64)(unsafe.Add(a, uint32(b)+32))
		p = int64(uint64(p) >> 1)
		y = aC
		j = aD
		k = ay
		c = az
		d = aB
		z = aA
		e = ai
		q = aj
		continue
		break
	}
	D = *(*int64)(unsafe.Add(a, uint32(l0)))
	aE = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	i = 32
	ak = int64(uint64(d) >> (uint(i) % 64))
	al = int64(uint64(D) >> (uint(i) % 64))
	w = 4294967295
	am = d & w
	an = D & w
	ao = am * an
	ap = int64(uint64(ao)>>(uint(i)%64)) + am*al
	aq = ap&w + ak*an
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = z*D + aE*d + ak*al + int64(uint64(ap)>>(uint(i)%64)) + int64(uint64(aq)>>(uint(i)%64))
	*(*int64)(unsafe.Add(a, uint32(b))) = aq<<(uint(i)%64) | ao&w
	ar = *(*int64)(unsafe.Add(a, uint32(b)))
	as = ar + e
	*(*int64)(unsafe.Add(a, uint32(l0))) = as
	aF = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aF + q + base.I64_extend_i32_u(base.B2i32(uint64(as) < uint64(ar)))
	m.G0 = b + 80
	m.StepsLeft = o
	return
}
func Fn1176(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, w, e, o, p, q, x, r, s, y, z, c, t, A, f, B int32
	var C, D, E, F, G, h, H, u, v, I, J, K, g, L, d, N int32
	var i, j, k, l, O int32
	n = 0
	w = m.G0
	e = w - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = n
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	p = -3
	if uint32(p) < uint32(o+p) {
		goto g
	}
	q = 1
	m.StepsLeft = b - 1
	Fn3420(m, q, 2)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	r = 0
	i = n
	j = r
	k = q
	l = r
c:
	m.StepsLeft = b - 1
	Fn3421(m, k, i, 0, l, j)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto b
	}
h:
	m.G0 = e + 16
	m.StepsLeft = b
	return
g:
	s = l0 + 48
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if y != 10 {
		c = s
		goto i
	}
	z = *(*int32)(unsafe.Add(a, uint32(s)))
	c = z + 8
i:
	t = 9
	A = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if A != 7 {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	if uint32(B) < 2 {
		goto e
	}
	m.StepsLeft = b - 1
	C = Fn5221(m, f)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(c))) = C
	E = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if E&64 != 0 {
		goto e
	}
	F = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = F + -1
	G = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if G != 7 {
		goto d
	}
e:
	if o == 1 {
		g = 0
		goto f
	}
	h = l0 + 64
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if H != 4 {
		goto j
	}
	u = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = u
	g = u
f:
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	switch g&-9 + -1 {
	case 0:
		goto k
	case 1:
		goto l
	default:
	case 4:
		goto m
	case 5:
		goto n
	}
	d = 337
a:
	m.StepsLeft = b - 1
	Fn5277(m, L, 5, d, 0)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N == 0 {
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
		goto h
	}
b:
	m.StepsLeft = b
	return
d:
	i = 1
	j = c
	k = t
	l = 6
	goto c
j:
	v = 2
	m.StepsLeft = b - 1
	I = Fn3446(m, h, e+12, v)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	if I == 0 {
		i = v
		j = h
		k = t
		l = 0
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(e)+12))
	g = K
	goto f
m:
	d = 335
	goto a
n:
	if g&8 == 0 {
		goto o
	}
	d = 331
	goto a
l:
	if g&8 == 0 {
		goto p
	}
	d = 327
	goto a
k:
	d = 325
	goto a
p:
	d = 329
	goto a
o:
	d = 333
	goto a
}
func Fn1192(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, w, e, o, p, q, x, r, s, y, z, c, t, A, f, B int32
	var C, D, E, F, G, h, H, u, v, I, J, K, g, L, d, N int32
	var i, j, k, l, O int32
	n = 0
	w = m.G0
	e = w - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = n
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	p = -3
	if uint32(p) < uint32(o+p) {
		goto g
	}
	q = 1
	m.StepsLeft = b - 1
	Fn3420(m, q, 2)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	r = 0
	i = n
	j = r
	k = q
	l = r
c:
	m.StepsLeft = b - 1
	Fn3421(m, k, i, 0, l, j)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto b
	}
h:
	m.G0 = e + 16
	m.StepsLeft = b
	return
g:
	s = l0 + 48
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if y != 10 {
		c = s
		goto i
	}
	z = *(*int32)(unsafe.Add(a, uint32(s)))
	c = z + 8
i:
	t = 9
	A = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if A != 7 {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	if uint32(B) < 2 {
		goto e
	}
	m.StepsLeft = b - 1
	C = Fn5221(m, f)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(c))) = C
	E = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if E&64 != 0 {
		goto e
	}
	F = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = F + -1
	G = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if G != 7 {
		goto d
	}
e:
	if o == 1 {
		g = 0
		goto f
	}
	h = l0 + 64
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if H != 4 {
		goto j
	}
	u = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = u
	g = u
f:
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	switch g&-9 + -1 {
	case 0:
		goto k
	case 1:
		goto l
	default:
	case 4:
		goto m
	case 5:
		goto n
	}
	d = 338
a:
	m.StepsLeft = b - 1
	Fn5277(m, L, 5, d, 0)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N == 0 {
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
		goto h
	}
b:
	m.StepsLeft = b
	return
d:
	i = 1
	j = c
	k = t
	l = 6
	goto c
j:
	v = 2
	m.StepsLeft = b - 1
	I = Fn3446(m, h, e+12, v)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	if I == 0 {
		i = v
		j = h
		k = t
		l = 0
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(e)+12))
	g = K
	goto f
m:
	d = 336
	goto a
n:
	if g&8 == 0 {
		goto o
	}
	d = 332
	goto a
l:
	if g&8 == 0 {
		goto p
	}
	d = 328
	goto a
k:
	d = 326
	goto a
p:
	d = 330
	goto a
o:
	d = 334
	goto a
}
func Fn1200(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, w, e, o, p, q, x, r, s, y, z, c, t, A, f, B int32
	var C, D, E, F, G, h, H, u, v, I, J, K, g, L, d, N int32
	var i, j, k, l, O int32
	n = 0
	w = m.G0
	e = w - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = n
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	p = -3
	if uint32(p) < uint32(o+p) {
		goto g
	}
	q = 1
	m.StepsLeft = b - 1
	Fn3420(m, q, 2)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	r = 0
	i = n
	j = r
	k = q
	l = r
c:
	m.StepsLeft = b - 1
	Fn3421(m, k, i, 0, l, j)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto b
	}
h:
	m.G0 = e + 16
	m.StepsLeft = b
	return
g:
	s = l0 + 48
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if y != 10 {
		c = s
		goto i
	}
	z = *(*int32)(unsafe.Add(a, uint32(s)))
	c = z + 8
i:
	t = 9
	A = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if A != 7 {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	if uint32(B) < 2 {
		goto e
	}
	m.StepsLeft = b - 1
	C = Fn5221(m, f)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(c))) = C
	E = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if E&64 != 0 {
		goto e
	}
	F = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = F + -1
	G = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if G != 7 {
		goto d
	}
e:
	if o == 1 {
		g = 0
		goto f
	}
	h = l0 + 64
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if H != 4 {
		goto j
	}
	u = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = u
	g = u
f:
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	switch g&-9 + -1 {
	case 0:
		goto k
	case 1:
		goto l
	default:
	case 4:
		goto m
	case 5:
		goto n
	}
	d = 352
a:
	m.StepsLeft = b - 1
	Fn5279(m, L, 5, d, 0)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N == 0 {
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
		goto h
	}
b:
	m.StepsLeft = b
	return
d:
	i = 1
	j = c
	k = t
	l = 6
	goto c
j:
	v = 2
	m.StepsLeft = b - 1
	I = Fn3446(m, h, e+12, v)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	if I == 0 {
		i = v
		j = h
		k = t
		l = 0
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(e)+12))
	g = K
	goto f
m:
	d = 350
	goto a
n:
	if g&8 == 0 {
		goto o
	}
	d = 339
	goto a
l:
	if g&8 == 0 {
		goto p
	}
	d = 344
	goto a
k:
	d = 342
	goto a
p:
	d = 346
	goto a
o:
	d = 340
	goto a
}
func Fn1214(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, w, e, o, p, q, x, r, s, y, z, c, t, A, f, B int32
	var C, D, E, F, G, h, H, u, v, I, J, K, g, L, d, N int32
	var i, j, k, l, O int32
	n = 0
	w = m.G0
	e = w - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = n
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	p = -3
	if uint32(p) < uint32(o+p) {
		goto g
	}
	q = 1
	m.StepsLeft = b - 1
	Fn3420(m, q, 2)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	r = 0
	i = n
	j = r
	k = q
	l = r
c:
	m.StepsLeft = b - 1
	Fn3421(m, k, i, 0, l, j)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto b
	}
h:
	m.G0 = e + 16
	m.StepsLeft = b
	return
g:
	s = l0 + 48
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if y != 10 {
		c = s
		goto i
	}
	z = *(*int32)(unsafe.Add(a, uint32(s)))
	c = z + 8
i:
	t = 9
	A = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if A != 7 {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	if uint32(B) < 2 {
		goto e
	}
	m.StepsLeft = b - 1
	C = Fn5221(m, f)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(c))) = C
	E = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if E&64 != 0 {
		goto e
	}
	F = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = F + -1
	G = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if G != 7 {
		goto d
	}
e:
	if o == 1 {
		g = 0
		goto f
	}
	h = l0 + 64
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if H != 4 {
		goto j
	}
	u = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = u
	g = u
f:
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	switch g&-9 + -1 {
	case 0:
		goto k
	case 1:
		goto l
	default:
	case 4:
		goto m
	case 5:
		goto n
	}
	d = 351
a:
	m.StepsLeft = b - 1
	Fn5279(m, L, 5, d, 0)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N == 0 {
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
		goto h
	}
b:
	m.StepsLeft = b
	return
d:
	i = 1
	j = c
	k = t
	l = 6
	goto c
j:
	v = 2
	m.StepsLeft = b - 1
	I = Fn3446(m, h, e+12, v)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	if I == 0 {
		i = v
		j = h
		k = t
		l = 0
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(e)+12))
	g = K
	goto f
m:
	d = 349
	goto a
n:
	if g&8 == 0 {
		goto o
	}
	d = 347
	goto a
l:
	if g&8 == 0 {
		goto p
	}
	d = 343
	goto a
k:
	d = 341
	goto a
p:
	d = 345
	goto a
o:
	d = 348
	goto a
}
func Fn1215(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, w, e, o, p, q, x, r, s, y, z, c, t, A, f, B int32
	var C, D, E, F, G, h, H, u, v, I, J, K, g, L, d, N int32
	var i, j, k, l, O int32
	n = 0
	w = m.G0
	e = w - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = n
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	p = -3
	if uint32(p) < uint32(o+p) {
		goto g
	}
	q = 1
	m.StepsLeft = b - 1
	Fn3420(m, q, 2)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	r = 0
	i = n
	j = r
	k = q
	l = r
c:
	m.StepsLeft = b - 1
	Fn3421(m, k, i, 0, l, j)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto b
	}
h:
	m.G0 = e + 16
	m.StepsLeft = b
	return
g:
	s = l0 + 48
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if y != 10 {
		c = s
		goto i
	}
	z = *(*int32)(unsafe.Add(a, uint32(s)))
	c = z + 8
i:
	t = 9
	A = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if A != 7 {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	if uint32(B) < 2 {
		goto e
	}
	m.StepsLeft = b - 1
	C = Fn5221(m, f)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(c))) = C
	E = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if E&64 != 0 {
		goto e
	}
	F = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = F + -1
	G = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if G != 7 {
		goto d
	}
e:
	if o == 1 {
		g = 0
		goto f
	}
	h = l0 + 64
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if H != 4 {
		goto j
	}
	u = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = u
	g = u
f:
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	switch g&-9 + -1 {
	case 0:
		goto k
	case 1:
		goto l
	default:
	case 4:
		goto m
	case 5:
		goto n
	}
	d = 352
a:
	m.StepsLeft = b - 1
	Fn5279(m, L, 5, d, 1)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N == 0 {
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
		goto h
	}
b:
	m.StepsLeft = b
	return
d:
	i = 1
	j = c
	k = t
	l = 6
	goto c
j:
	v = 2
	m.StepsLeft = b - 1
	I = Fn3446(m, h, e+12, v)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	if I == 0 {
		i = v
		j = h
		k = t
		l = 0
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(e)+12))
	g = K
	goto f
m:
	d = 350
	goto a
n:
	if g&8 == 0 {
		goto o
	}
	d = 339
	goto a
l:
	if g&8 == 0 {
		goto p
	}
	d = 344
	goto a
k:
	d = 342
	goto a
p:
	d = 346
	goto a
o:
	d = 340
	goto a
}
func Fn1216(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, w, e, o, p, q, x, r, s, y, z, c, t, A, f, B int32
	var C, D, E, F, G, h, H, u, v, I, J, K, g, L, d, N int32
	var i, j, k, l, O int32
	n = 0
	w = m.G0
	e = w - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = n
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	p = -3
	if uint32(p) < uint32(o+p) {
		goto g
	}
	q = 1
	m.StepsLeft = b - 1
	Fn3420(m, q, 2)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	r = 0
	i = n
	j = r
	k = q
	l = r
c:
	m.StepsLeft = b - 1
	Fn3421(m, k, i, 0, l, j)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto b
	}
h:
	m.G0 = e + 16
	m.StepsLeft = b
	return
g:
	s = l0 + 48
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if y != 10 {
		c = s
		goto i
	}
	z = *(*int32)(unsafe.Add(a, uint32(s)))
	c = z + 8
i:
	t = 9
	A = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if A != 7 {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	if uint32(B) < 2 {
		goto e
	}
	m.StepsLeft = b - 1
	C = Fn5221(m, f)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(c))) = C
	E = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if E&64 != 0 {
		goto e
	}
	F = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = F + -1
	G = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if G != 7 {
		goto d
	}
e:
	if o != 1 {
		goto j
	}
	g = 0
f:
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	switch g&-9 + -1 {
	case 0:
		goto k
	case 1:
		goto l
	default:
	case 4:
		goto m
	case 5:
		goto n
	}
	d = 351
a:
	m.StepsLeft = b - 1
	Fn5279(m, L, 5, d, 1)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N == 0 {
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
		goto h
	}
b:
	m.StepsLeft = b
	return
d:
	i = 1
	j = c
	k = t
	l = 6
	goto c
j:
	h = l0 + 64
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if H == 4 {
		u = *(*int32)(unsafe.Add(a, uint32(h)))
		*(*int32)(unsafe.Add(a, uint32(e)+12)) = u
		g = u
		goto f
	}
	v = 2
	m.StepsLeft = b - 1
	I = Fn3446(m, h, e+12, v)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	if I == 0 {
		i = v
		j = h
		k = t
		l = 0
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(e)+12))
	g = K
	goto f
m:
	d = 349
	goto a
n:
	if g&8 == 0 {
		goto o
	}
	d = 347
	goto a
l:
	if g&8 == 0 {
		goto p
	}
	d = 343
	goto a
k:
	d = 341
	goto a
p:
	d = 345
	goto a
o:
	d = 348
	goto a
}
func Fn1271(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var z, d, e, o, A, B, p, i, C, j, k, q, f, D, r, s int32
	var E, t, u, v, F, G, H, I, w, g, J, h, K, L, x, N int32
	var O, P, c, y, l, n, Q, R, S int32
	z = m.G0
	d = z - 16
	m.G0 = d
	e = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if e != 0 {
		goto f
	}
	o = 1
	m.StepsLeft = a - 1
	Fn3420(m, o, -1)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	p = o
g:
	i = 0
	m.StepsLeft = a - 1
	Fn3421(m, p, e, i, i, i)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
b:
	m.G0 = d + 16
	m.StepsLeft = a
	return
h:
	j = 0
	k = l0 + 32
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if e == j {
		goto j
	}
	q = j + 1
	f = k + 16
	D = int32(*(*uint8)(unsafe.Add(b, uint32(k+24))))
	if D == 7 {
		j = q
		k = f
		goto i
	}
	r = int32(*(*uint8)(unsafe.Add(b, uint32(f)+8)))
	if r != 10 {
		t = f
		u = r
		goto k
	}
	s = *(*int32)(unsafe.Add(b, uint32(f)))
	E = int32(*(*uint8)(unsafe.Add(b, uint32(s)+16)))
	t = s + 8
	u = E
k:
	v = u & 255
	switch v {
	case 0:
		w = 8464064
		goto d
	default:
	case 2:
		goto l
	case 3:
		goto m
	case 8:
		goto n
	}
	m.StepsLeft = a - 1
	I = Fn3416(m, v)
	b = m.M
	a = m.StepsLeft
	g = I
c:
	*(*int32)(unsafe.Add(b, uint32(d))) = g
	m.StepsLeft = a - 1
	Fn3432(m, q, 8457245, d)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto b
f:
	B = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+27)))
	if B&8 == 0 {
		goto h
	}
	p = 11
	goto g
a:
	m.StepsLeft = a
	return
j:
	h = *(*int32)(unsafe.Add(b, uint32(l0)+48))
	K = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+57)))
	if K == 0 {
		goto e
	}
	L = int32(*(*uint8)(unsafe.Add(b, uint32(h)+4)))
	if L&192 != 0 {
		goto e
	}
	x = 1
	N = *(*int32)(unsafe.Add(b, uint32(h)))
	if N == x {
		c = h
		y = x
		goto o
	}
e:
	m.StepsLeft = a - 1
	O = Fn5221(m, h)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	c = O
	y = 0
o:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(b, uint32(l1))) = c
	l = e + -1
	n = l0 + 64
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if l == 0 {
		goto q
	}
	Q = *(*int32)(unsafe.Add(b, uint32(n)))
	m.StepsLeft = a - 1
	Fn5262(m, c, Q, 117, 1)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	l = l + -1
	n = n + 16
	goto p
d:
	g = w
	goto c
m:
	w = 8477836
	goto d
l:
	g = 8481809
	goto c
n:
	F = *(*int32)(unsafe.Add(b, uint32(t)))
	G = *(*int32)(unsafe.Add(b, uint32(F)+16))
	H = *(*int32)(unsafe.Add(b, uint32(G)+4))
	g = H + 16
	goto c
q:
	if y == 0 {
		goto b
	}
	S = *(*int32)(unsafe.Add(b, uint32(c)))
	*(*int32)(unsafe.Add(b, uint32(c))) = S + 1
	goto b
}
func Fn1365(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, c, j, u, k, v, g, w, h, x, l, n, y, z, o, p int32
	var q, r, A, B, d, e, C, D, f, E, s, i, F, G, H int32
	var I int64
	_ = G
	t = m.G0
	c = t - 16
	m.G0 = c
	j = 1
	u = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if u == j {
		goto d
	}
	k = 1
	m.StepsLeft = b - 1
	Fn3420(m, k, k)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	g = 0
	o = g
	p = g
	q = j
	r = g
e:
	m.StepsLeft = b - 1
	Fn3421(m, q, o, 0, p, r)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
c:
	e = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if 1 < uint32(e) {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	C = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if C&64 == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	goto b
h:
	B = *(*int32)(unsafe.Add(a, uint32(c)+12))
	d = B
	goto c
d:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = l0 + 48
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if x != 6 {
		goto i
	}
	l = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l
	d = l
	goto c
a:
	m.StepsLeft = b
	return
i:
	n = 1
	m.StepsLeft = b - 1
	y = Fn3453(m, h, c+12, n)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != 0 {
		goto h
	}
	o = n
	p = 4
	q = 9
	r = h
	goto e
f:
	m.StepsLeft = b - 1
	f = Fn5415(m, e&-8+24)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = e
	s = 0
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = s
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	i = f + 16
	if e == s {
		goto j
	}
	base.MemoryCopy(m, i, d+16, e)
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	F = 0
	*(*uint8)(unsafe.Add(a, uint32(i+e))) = uint8(F)
	I = *(*int64)(unsafe.Add(a, uint32(w+-16)))
	*(*int64)(unsafe.Add(a, uint32(c))) = I
	m.StepsLeft = b - 1
	G = Fn1518(m, c, i, e)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto b
g:
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = D + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	goto b
}
func Fn1369(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var q, P, r, Q, l, s, R, t, u, v, w, S, c, T, x, U int32
	var V, f, g, W, X, Y, y, Z, z, aa, A, B, h, ab, ac, d int32
	var ad, C, ae, af, ag, ah, ai, D, aj, ak, al, n, am, an, E, i int32
	var e, ao, F, G, o, p, H, I, ap, aq, J, j, K, k, L, ar int32
	var N, as, O, at, au int32
	_, _, _, _ = U, ae, aj, at
	q = 1
	P = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if P == q {
		goto f
	}
	r = 1
	m.StepsLeft = a - 1
	Fn3420(m, r, r)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	l = 0
	t = l
	u = q
	v = l
	w = l
g:
	m.StepsLeft = a - 1
	Fn3421(m, u, t, 0, w, v)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	m.StepsLeft = a
	return
h:
	c = *(*int32)(unsafe.Add(b, uint32(s)))
	T = *(*int32)(unsafe.Add(b, uint32(c)+24))
	if T == 1 {
		goto i
	}
	x = 0
	m.StepsLeft = a - 1
	U = Fn3385(m, x, 8408852, x)
	b = m.M
	a = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	m.StepsLeft = a
	return
f:
	s = l0 + 48
	R = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if R == 7 {
		goto h
	}
	t = 1
	u = 9
	v = s
	w = 6
	goto g
a:
	m.StepsLeft = a
	return
i:
	f = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	g = 0
	W = int32(*(*uint8)(unsafe.Add(b, uint32(c)+8)))
	if W&4 == g {
		goto j
	}
	X = *(*int32)(unsafe.Add(b, uint32(c)+20))
	if uint32(X) <= uint32(g) {
		goto c
	}
	Y = *(*int32)(unsafe.Add(b, uint32(c)+16))
	y = Y + 0
	Z = int32(*(*uint8)(unsafe.Add(b, uint32(y)+8)))
	if Z != 0 {
		d = y
		goto d
	}
c:
	d = 0
d:
	if d == 0 {
		goto k
	}
	ad = int32(*(*uint8)(unsafe.Add(b, uint32(d)+8)))
	if ad == 7 {
		goto l
	}
k:
	C = 0
	m.StepsLeft = a - 1
	ae = Fn3385(m, C, 8408852, C)
	b = m.M
	a = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	m.StepsLeft = a
	return
l:
	ag = *(*int32)(unsafe.Add(b, uint32(d)))
	m.StepsLeft = a - 1
	Fn3471(m, f, ag)
	b = m.M
	a = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(b, _consts[69]))
	if ai == 0 {
		goto m
	}
	D = 0
	m.StepsLeft = a - 1
	aj = Fn3385(m, D, 8408852, D)
	b = m.M
	a = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	m.StepsLeft = a
	return
j:
	z = *(*int32)(unsafe.Add(b, uint32(c)+16))
	aa = *(*int32)(unsafe.Add(b, uint32(c)+12))
	A = z + (aa|g)<<2
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	B = *(*int32)(unsafe.Add(b, uint32(A)))
	if B == -1 {
		goto c
	}
	h = z + B
	ab = *(*int32)(unsafe.Add(b, uint32(h)+16))
	if ab != g {
		goto o
	}
	ac = *(*int32)(unsafe.Add(b, uint32(h)+20))
	if ac == 0 {
		d = h
		goto d
	}
o:
	A = h + 12
	goto n
m:
	al = *(*int32)(unsafe.Add(b, uint32(f)+16))
	m.StepsLeft = a - 1
	n = Fn3564(m, al, f, 8485304, 6, 1, 0)
	b = m.M
	a = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = int32(*(*uint8)(unsafe.Add(b, uint32(n)+8)))
	if an != 8 {
		goto e
	}
	E = *(*int32)(unsafe.Add(b, uint32(n)))
	i = *(*int32)(unsafe.Add(b, uint32(E)+16))
	e = *(*int32)(unsafe.Add(b, _consts[70]))
	if i == e {
		N = E
		goto p
	}
	ao = int32(*(*uint8)(unsafe.Add(b, uint32(e)+16)))
	if ao&1 == 0 {
		goto q
	}
	F = *(*int32)(unsafe.Add(b, uint32(i)+268))
	if F != 0 {
		goto r
	}
	L = 0
s:
	if L == 0 {
		goto e
	}
	ar = *(*int32)(unsafe.Add(b, uint32(n)))
	N = ar
p:
	m.StepsLeft = a - 1
	Fn1358(m, f+-16, N)
	b = m.M
	a = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	m.StepsLeft = a
	return
e:
	O = 0
	m.StepsLeft = a - 1
	at = Fn3385(m, O, 8408852, O)
	b = m.M
	a = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	m.StepsLeft = a
	return
b:
	L = k
	goto s
q:
	J = i
t:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	j = *(*int32)(unsafe.Add(b, uint32(J)+8))
	K = base.B2i32(j == e)
	if j == e {
		k = K
		goto b
	}
	if j != 0 {
		J = j
		goto t
	}
	k = K
	goto b
r:
	G = F + 1
	o = 0
u:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	p = G + -1
	H = 0
	I = base.B2i32(p != H)
	if p == H {
		k = I
		goto b
	}
	ap = *(*int32)(unsafe.Add(b, uint32(i)+284))
	aq = *(*int32)(unsafe.Add(b, uint32(ap+o)))
	if aq != e {
		G = p
		o = o + 4
		goto u
	}
	k = I
	goto b
}
func Fn1371(m *base.Module, l0 int32, l1 int64) int64 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var k, l, u, e, f, v, g, n, o, w, p, x, d int64
	var y, c, q, r, h, z, A, B, C, s, i, j, D, E, F, G int32
	var t, H, I int32
	k = 0
	y = m.G0
	c = y - 32
	m.G0 = c
	q = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	r = *(*int32)(unsafe.Add(b, uint32(l0)))
	h = 0
	l = k
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	z = *(*int32)(unsafe.Add(b, uint32(r)+4))
	m.StepsLeft = a - 1
	m.T0[z].(func(*base.Module, int32, int32))(m, c+16, q)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(b, _consts[69]))
	if B != 0 {
		d = k
		goto a
	}
	u = *(*int64)(unsafe.Add(b, uint32(c)+16))
	e = u<<(uint(base.I64_extend_i32_u(h<<3))%64) | l
	C = *(*int32)(unsafe.Add(b, uint32(c)+24))
	s = C + h
	if uint32(s) < 8 {
		h = s
		l = e
		goto c
	}
	if l1 != -1 {
		goto d
	}
	d = e
a:
	m.G0 = c + 32
	m.StepsLeft = a
	return d
b:
	m.StepsLeft = a
	return 0
d:
	f = l1 + 1
	if f&l1 == 0 {
		d = e & l1
		goto a
	}
	v = base.I64_rem_u_s(int64(-1), f)
	i = 0
	g = e
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint64(g) <= uint64(-2-v) {
		goto f
	}
	if i == 50 {
		goto g
	}
	n = 0
	o = n
	j = 0
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	D = *(*int32)(unsafe.Add(b, uint32(r)+4))
	m.StepsLeft = a - 1
	m.T0[D].(func(*base.Module, int32, int32))(m, c+16, q)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(b, _consts[69]))
	if F != 0 {
		d = n
		goto a
	}
	w = *(*int64)(unsafe.Add(b, uint32(c)+16))
	p = w<<(uint(base.I64_extend_i32_u(j<<3))%64) | o
	G = *(*int32)(unsafe.Add(b, uint32(c)+24))
	t = G + j
	if 8 <= uint32(t) {
		i = i + 1
		g = p
		goto e
	}
	o = p
	j = t
	goto h
g:
	*(*int32)(unsafe.Add(b, uint32(c))) = 50
	H = *(*int32)(unsafe.Add(b, _consts[71]))
	m.StepsLeft = a - 1
	Fn5351(m, H, 8413147, c)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	d = 0
	goto a
f:
	x = base.I64_rem_u_s(g, f)
	d = x
	goto a
}
func Fn1426(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, H, c, p, q, r, I, s, d, J, K, t, L, N, O, e int32
	var u, v, w, f, g, h, i, P, x, j, k, y, Q, l, R, z int32
	var A, B, S, n, C, T, D, U, E, F, G, V int32
	o = 0
	H = m.G0
	c = H - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = o
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	q = -3
	if uint32(q) < uint32(p+q) {
		goto j
	}
	r = 1
	m.StepsLeft = b - 1
	Fn3420(m, r, 2)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	s = 0
	f = r
	g = o
	h = s
	i = s
d:
	m.StepsLeft = b - 1
	Fn3421(m, f, i, 0, h, g)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
e:
	m.StepsLeft = b - 1
	Fn1425(m, G, F, l1)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto b
k:
	E = *(*int32)(unsafe.Add(a, _consts[68]))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = E
	F = e
	G = E
	goto e
l:
	D = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if D != 0 {
		F = x
		G = D
		goto e
	}
	m.StepsLeft = b - 1
	Fn3432(m, 1, 8456980, 0)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto b
c:
	if e != 0 {
		goto k
	}
	j = 0
	k = *(*int32)(unsafe.Add(a, _consts[72]))
	if k == j {
		n = j
		goto f
	}
	y = *(*int32)(unsafe.Add(a, uint32(k)+12))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if Q == 1 {
		B = y
		goto g
	}
	m.StepsLeft = b - 1
	l = Fn4802(m, k)
	a = m.M
	b = m.StepsLeft
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	switch R + -1 {
	case 0:
		B = l
		goto g
	case 1:
		goto m
	default:
		n = j
	}
f:
	C = n
n:
	*(*int32)(unsafe.Add(a, uint32(c))) = C
	m.StepsLeft = b - 1
	Fn5353(m, 8458913, c)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto b
o:
	x = *(*int32)(unsafe.Add(a, uint32(u)))
	if x != 0 {
		goto l
	}
	goto c
j:
	d = l0 + 48
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	switch J + -6 {
	case 0:
		goto p
	case 1:
		goto q
	default:
	}
	t = 1
	m.StepsLeft = b - 1
	L = Fn3453(m, d, c+12, t)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L != 0 {
		goto h
	}
	f = 9
	g = d
	h = 26
	i = t
	goto d
a:
	m.StepsLeft = b
	return
i:
	if p == 1 {
		goto c
	}
	u = l0 + 64
	v = 7
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if w == v {
		goto o
	}
	if w == 1 {
		goto c
	}
	f = 9
	g = u
	h = v
	i = 2
	goto d
h:
	e = 0
	goto i
p:
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = O
	goto h
q:
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	e = K
	goto i
g:
	S = *(*int32)(unsafe.Add(a, uint32(B)+8))
	n = S + 16
	goto f
m:
	z = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if z != 0 {
		goto r
	}
	A = 8456567
s:
	C = A
	goto n
r:
	A = z + 16
	goto s
}
func Fn1444(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, y, c, i, z, j, d, A, B, k, C, D, e, E, F, l int32
	var G, H, I, f, n, o, J, K, L, g, N, O, P, p, q, r int32
	var s, t, u, v, w, x, Q int32
	h = 0
	y = m.G0
	c = y - 16
	m.G0 = c
	*(*uint8)(unsafe.Add(a, uint32(c)+7)) = uint8(h)
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if i&-2 == 2 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn3420(m, 2, 3)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	j = 0
	u = 1
	v = h
	w = j
	x = j
g:
	m.StepsLeft = b - 1
	Fn3421(m, u, v, 0, w, x)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
h:
	m.G0 = c + 16
	m.StepsLeft = b
	return
f:
	d = l0 + 48
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if A != 6 {
		goto i
	}
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = B
j:
	e = l0 + 64
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if E != 6 {
		goto k
	}
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
l:
	if i != 2 {
		goto m
	}
	g = 0
b:
	N = *(*int32)(unsafe.Add(a, uint32(c)+12))
	O = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	Fn1445(m, l1, N, O, g&1)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P == 0 {
		goto h
	}
a:
	m.StepsLeft = b
	return
c:
	u = 9
	v = r
	w = s
	x = t
	goto g
d:
	r = p
	s = 4
	t = q
	goto c
i:
	k = 1
	m.StepsLeft = b - 1
	C = Fn3453(m, d, c+12, k)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C == 0 {
		p = k
		q = d
		goto d
	}
	goto j
k:
	l = 2
	m.StepsLeft = b - 1
	G = Fn3453(m, e, c+8, l)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G == 0 {
		p = l
		q = e
		goto d
	}
	goto l
m:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	switch I + -2 {
	case 0:
		goto n
	case 1:
		f = 1
		goto e
	default:
	}
	n = 3
	o = l0 + 80
	m.StepsLeft = b - 1
	J = Fn3443(m, o, c+7, n)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J != 0 {
		goto o
	}
	r = n
	s = 2
	t = o
	goto c
e:
	*(*uint8)(unsafe.Add(a, uint32(c)+7)) = uint8(f)
	g = f
	goto b
n:
	f = 0
	goto e
o:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(c)+7)))
	g = L
	goto b
}
func Fn1453(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, y, c, i, z, j, d, A, B, k, C, D, e, E, F, l int32
	var G, H, f, I, n, o, J, K, L, g, N, O, P, p, q, r int32
	var s, t, u, v, w, x, Q int32
	h = 0
	y = m.G0
	c = y - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = h
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if i&-2 == 2 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn3420(m, 2, 3)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	j = 0
	u = 1
	v = j
	w = h
	x = j
f:
	m.StepsLeft = b - 1
	Fn3421(m, u, w, 0, v, x)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
g:
	m.G0 = c + 16
	m.StepsLeft = b
	return
e:
	d = l0 + 48
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if A != 6 {
		goto h
	}
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = B
i:
	e = l0 + 64
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if E != 6 {
		goto j
	}
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
k:
	if i != 2 {
		goto l
	}
	g = 0
b:
	N = *(*int32)(unsafe.Add(a, uint32(c)+12))
	O = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	Fn1454(m, l1, N, O, g)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P == 0 {
		goto g
	}
a:
	m.StepsLeft = b
	return
c:
	u = 9
	v = r
	w = s
	x = t
	goto f
d:
	r = 4
	s = p
	t = q
	goto c
h:
	k = 1
	m.StepsLeft = b - 1
	C = Fn3453(m, d, c+12, k)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C == 0 {
		p = k
		q = d
		goto d
	}
	goto i
j:
	l = 2
	m.StepsLeft = b - 1
	G = Fn3453(m, e, c+8, l)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G == 0 {
		p = l
		q = e
		goto d
	}
	goto k
l:
	f = l0 + 80
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if I == 4 {
		n = *(*int32)(unsafe.Add(a, uint32(f)))
		*(*int32)(unsafe.Add(a, uint32(c)+4)) = n
		g = n
		goto b
	}
	o = 3
	m.StepsLeft = b - 1
	J = Fn3446(m, f, c+4, o)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J == 0 {
		r = 0
		s = o
		t = f
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)+4))
	g = L
	goto b
}
func Fn1463(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var j, i, k, l, w, d, e, n, o, p, q, r, b, x, y, s int32
	var f, z, t, u, A, B, C, D, g, E, v, h int32
	if -1 < l2 {
		goto d
	}
	j = 0
	i = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if uint32(i) < uint32(j-l2) {
		goto e
	}
	k = i + l2
f:
	d = k
	e = i
g:
	if l3 != 0 {
		goto h
	}
	if -1 < l4 {
		goto i
	}
	n = 0
	o = e - d
	if uint32(o) < uint32(n-l4) {
		goto j
	}
	p = o + l4
k:
	b = p
b:
	if b != e {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if x&64 != 0 {
		h = 6
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = y + 1
	h = 262
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = h
	m.StepsLeft = c
	return
d:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if uint32(l2) <= uint32(l) {
		d = l2
		e = l
		goto g
	}
	w = *(*int32)(unsafe.Add(a, _consts[68]))
	*(*int32)(unsafe.Add(a, uint32(l0))) = w
	h = 6
	goto a
e:
	k = j
	goto f
h:
	b = e - d
	goto b
i:
	q = e - d
	if uint32(l4) < uint32(q) {
		goto m
	}
	r = q
n:
	b = r
	goto b
j:
	p = n
	goto k
m:
	r = l4
	goto n
l:
	s = l1 + d + 16
	if uint32(b) < 2 {
		goto o
	}
	m.StepsLeft = c - 1
	f = Fn5415(m, b&-8+24)
	a = m.M
	c = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = b
	t = 0
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = t
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	u = f + 16
	if b == t {
		goto q
	}
	base.MemoryCopy(m, u, s, b)
q:
	A = 0
	*(*uint8)(unsafe.Add(a, uint32(u+b))) = uint8(A)
	g = f
c:
	*(*int32)(unsafe.Add(a, uint32(l0))) = g
	E = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if E&64 != 0 {
		goto r
	}
	v = 262
s:
	h = v
	goto a
o:
	if b != 0 {
		goto t
	}
	B = *(*int32)(unsafe.Add(a, _consts[68]))
	g = B
	goto c
p:
	m.StepsLeft = c
	return
t:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	D = *(*int32)(unsafe.Add(a, uint32(C<<2)+uint32(_consts[73])))
	g = D
	goto c
r:
	v = 6
	goto s
}
func Fn1470(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, f, j, y, k, z, g, h, A, l, n, B, C, o, p, q int32
	var r, D, E, c, d, F, s, t, G, H, e, I, u, v, J, i int32
	var K, w int32
	x = m.G0
	f = x - 16
	m.G0 = f
	j = 1
	y = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if y == j {
		goto d
	}
	k = 1
	m.StepsLeft = b - 1
	Fn3420(m, k, k)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	g = 0
	o = g
	p = g
	q = j
	r = g
e:
	m.StepsLeft = b - 1
	Fn3421(m, q, o, 0, p, r)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
b:
	m.G0 = f + 16
	m.StepsLeft = b
	return
c:
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if d != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	F = *(*int32)(unsafe.Add(a, _consts[68]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = F
	goto b
g:
	E = *(*int32)(unsafe.Add(a, uint32(f)+12))
	c = E
	goto c
d:
	h = l0 + 48
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if A != 6 {
		goto h
	}
	l = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = l
	c = l
	goto c
a:
	m.StepsLeft = b
	return
h:
	n = 1
	m.StepsLeft = b - 1
	B = Fn3453(m, h, f+12, n)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B != 0 {
		goto g
	}
	o = n
	p = 4
	q = 9
	r = h
	goto e
f:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(s)+uint32(_consts[74]))))
	if t != s {
		goto i
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if G&64 != 0 {
		goto j
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = H + 1
j:
	i = c
k:
	*(*int32)(unsafe.Add(a, uint32(l1))) = i
	K = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if K&64 != 0 {
		goto l
	}
	w = 262
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = w
	goto b
i:
	m.StepsLeft = b - 1
	e = Fn5415(m, d&-8+24)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	u = 0
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = u
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	v = e + 16
	if d == u {
		goto n
	}
	base.MemoryCopy(m, v, c+16, d)
n:
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(t)
	J = 0
	*(*uint8)(unsafe.Add(a, uint32(v+d))) = uint8(J)
	i = e
	goto k
l:
	w = 6
	goto m
}
func Fn1485(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, c, y, h, z, e, f, A, B, i, C, D, g, E, F, j int32
	var G, H, k, l, n, o, p, q, I, d, r, J, s, t, K, L int32
	var u, v, N, O, w int32
	x = m.G0
	c = x - 16
	m.G0 = c
	y = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if y == 2 {
		goto e
	}
	h = 2
	m.StepsLeft = b - 1
	Fn3420(m, h, h)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	e = 0
	n = 1
	o = e
	p = e
	q = e
f:
	m.StepsLeft = b - 1
	Fn3421(m, n, p, 0, o, q)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
c:
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	r = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if r != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	J = *(*int32)(unsafe.Add(a, _consts[68]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = J
	goto b
e:
	f = l0 + 48
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if A != 6 {
		goto h
	}
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = B
i:
	g = l0 + 64
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if E != 6 {
		goto j
	}
	F = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	goto c
a:
	m.StepsLeft = b
	return
d:
	n = 9
	o = 4
	p = k
	q = l
	goto f
h:
	i = 1
	m.StepsLeft = b - 1
	C = Fn3453(m, f, c+12, i)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C == 0 {
		k = i
		l = f
		goto d
	}
	goto i
j:
	j = 2
	m.StepsLeft = b - 1
	G = Fn3453(m, g, c+8, j)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G != 0 {
		goto c
	}
	k = j
	l = g
	goto d
g:
	s = *(*int32)(unsafe.Add(a, uint32(c)+8))
	t = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if t != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	K = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if K&64 == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	goto b
k:
	u = 16
	m.StepsLeft = b - 1
	v = Fn1486(m, d+u, r, s+u, t)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = v
	O = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if O&64 != 0 {
		goto m
	}
	w = 262
n:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = w
	goto b
l:
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = L + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	goto b
m:
	w = 6
	goto n
}
func Fn1560(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var F, c, p, q, d, g, r, s, G, h, H, I, e, t, i, u int32
	var v, J, j, f, w, k, x, l, K, n, L, y, N, z, o, A int32
	var B, O, C, D, P, E, Q int32
	F = m.G0
	c = F - 32
	m.G0 = c
	p = c + 31
	if -1 < l2 {
		goto a
	}
	q = 0
	*(*uint8)(unsafe.Add(b, uint32(c)+31)) = uint8(q)
	d = q - l2
	g = c + 30
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	r = 10
	s = base.I32_div_u_s(d, r)
	G = d - s*r | 48
	*(*uint8)(unsafe.Add(b, uint32(g))) = uint8(G)
	h = g + -1
	if 9 < uint32(d) {
		d = s
		g = h
		goto b
	}
	H = 45
	*(*uint8)(unsafe.Add(b, uint32(h))) = uint8(H)
	j = h
c:
	f = p - j
	w = l2 + f + 6
	k = *(*int32)(unsafe.Add(b, uint32(l0)))
	if k == 0 {
		n = w
		goto d
	}
	x = *(*int32)(unsafe.Add(b, uint32(k)+12))
	l = x + w
	K = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if uint32(l) < uint32(K) {
		z = x
		o = k
		A = l
		goto e
	}
	n = l
d:
	m.StepsLeft = a - 1
	Fn5447(m, l0, n)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto f
	}
	y = *(*int32)(unsafe.Add(b, uint32(l0)))
	N = *(*int32)(unsafe.Add(b, uint32(y)+12))
	z = N
	o = y
	A = n
e:
	*(*int32)(unsafe.Add(b, uint32(o)+12)) = A
	B = o + z
	O = 14963
	*(*uint16)(unsafe.Add(b, uint32(B)+16)) = uint16(O)
	C = B + 18
	if f == 0 {
		goto g
	}
	base.MemoryCopy(m, C, j, f)
g:
	D = C + f
	P = 8762
	*(*uint16)(unsafe.Add(b, uint32(D))) = uint16(P)
	E = D + 2
	if l2 == 0 {
		goto h
	}
	base.MemoryCopy(m, E, l1, l2)
h:
	Q = 15138
	*(*uint16)(unsafe.Add(b, uint32(E+l2))) = uint16(Q)
	m.G0 = c + 32
	m.StepsLeft = a
	return
a:
	I = 0
	*(*uint8)(unsafe.Add(b, uint32(c)+31)) = uint8(I)
	e = l2
	t = p
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	i = t + -1
	u = 10
	v = base.I32_div_u_s(e, u)
	J = e - v*u | 48
	*(*uint8)(unsafe.Add(b, uint32(i))) = uint8(J)
	if 9 < uint32(e) {
		e = v
		t = i
		goto i
	}
	j = i
	goto c
f:
	m.StepsLeft = a
	return
}
func Fn1691(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var U, c, t, V, W, K, h, d, u, f, X, e, Y, Z, aa, ab int32
	var L, g, v, i, w, x, y, j, N, k, l, O, n, z, o, A int32
	var B, C, p, P, q, r, Q, D, E, ac, ad, R, S, ae, af, F int32
	var G, H, T, I, J, ag, s int32
	U = m.G0
	c = U - 16
	m.G0 = c
	if l1 == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(b, uint32(l1))) = 0
g:
	t = 0
	m.StepsLeft = a - 1
	V = Fn2944(m, l0, t, t)
	b = m.M
	a = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V != 0 {
		s = t
		goto b
	}
	K = 0
	h = K
	d = K
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	u = 0
	m.StepsLeft = a - 1
	f = Fn2939(m, l0, u, u, u)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if f != 0 {
		goto i
	}
	F = d
	G = h
j:
	H = 0
	T = base.B2i32(G == H) | base.B2i32(F == H)
	if T != 0 {
		goto k
	}
	I = 16
l:
	if l1 == 0 {
		s = I
		goto b
	}
	if T != 0 {
		s = I
		goto b
	}
	m.StepsLeft = a - 1
	J = Fn5424(m, 1, 24)
	b = m.M
	a = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(J)+4)) = F
	*(*int32)(unsafe.Add(b, uint32(J))) = G
	*(*int32)(unsafe.Add(b, uint32(l1))) = J
	s = 16
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return s
a:
	m.StepsLeft = a
	return 0
m:
	m.StepsLeft = a - 1
	Fn5416(m, e)
	b = m.M
	a = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn5416(m, f)
	b = m.M
	a = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	F = R
	G = S
	goto j
i:
	m.StepsLeft = a - 1
	e = Fn5425(m, f)
	b = m.M
	a = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = e
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = c + 12
	m.StepsLeft = a - 1
	Z = Fn7184(m, f, 8513037, c)
	b = m.M
	a = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z != 2 {
		D = h
		E = d
		goto e
	}
	m.StepsLeft = a - 1
	ab = Fn7221(m, e)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	L = Fn7208(m, e, 95, ab+1)
	b = m.M
	a = m.StepsLeft
	if L != 0 {
		goto n
	}
	g = e
o:
	v = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	i = int32(*(*uint8)(unsafe.Add(b, _consts[75])))
	if i == 0 {
		k = v
		l = i
		goto c
	}
	if i != v&255 {
		k = v
		l = i
		goto c
	}
	w = 8469325
	x = g + 1
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	y = int32(*(*uint8)(unsafe.Add(b, uint32(x))))
	j = int32(*(*uint8)(unsafe.Add(b, uint32(w))))
	if j == 0 {
		k = y
		l = j
		goto c
	}
	N = 1
	if j == y&255 {
		w = w + N
		x = x + N
		goto p
	}
	k = y
	l = j
c:
	if l-k&255 != 0 {
		n = h
		goto q
	}
	O = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if d != 0 {
		R = d
		S = O
		goto f
	}
	n = O
q:
	z = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	o = int32(*(*uint8)(unsafe.Add(b, _consts[76])))
	if o == 0 {
		q = z
		r = o
		goto d
	}
	if o != z&255 {
		q = z
		r = o
		goto d
	}
	A = 8406717
	B = g + 1
r:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	C = int32(*(*uint8)(unsafe.Add(b, uint32(B))))
	p = int32(*(*uint8)(unsafe.Add(b, uint32(A))))
	if p == 0 {
		q = C
		r = p
		goto d
	}
	P = 1
	if p == C&255 {
		A = A + P
		B = B + P
		goto r
	}
	q = C
	r = p
d:
	if r-q&255 == 0 {
		goto s
	}
	D = n
	E = d
e:
	m.StepsLeft = a - 1
	Fn5416(m, f)
	b = m.M
	a = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn5416(m, e)
	b = m.M
	a = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	h = D
	d = E
	goto h
f:
	goto m
n:
	g = L + 1
	goto o
s:
	Q = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if n != 0 {
		R = Q
		S = n
		goto f
	}
	D = 0
	E = Q
	goto e
k:
	I = H
	goto l
}
func Fn1748(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var J, d, q, K, r, L, k, l, N, s, O, P, Q, c, R, t int32
	var e, S, h, T, i, U, j, V, n, f, u, v, w, x, o, y int32
	var z, A, p, B, C, W, g, D, E, F, G, H, X, I, Y, Z int32
	J = m.G0
	d = J - 16
	m.G0 = d
	q = 1
	K = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if K == q {
		goto g
	}
	r = 1
	m.StepsLeft = a - 1
	Fn3420(m, r, r)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	k = 0
	E = k
	F = k
	G = q
	H = k
h:
	m.StepsLeft = a - 1
	Fn3421(m, G, E, 0, F, H)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
d:
	m.G0 = d + 16
	m.StepsLeft = a
	return
e:
	if I != 0 {
		goto i
	}
	m.StepsLeft = a - 1
	Fn3436(m, 1)
	b = m.M
	a = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto d
g:
	l = l0 + 48
	N = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if N != 6 {
		goto j
	}
	s = *(*int32)(unsafe.Add(b, uint32(l)))
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = s
	c = s
k:
	if c != 0 {
		goto l
	}
	R = *(*int32)(unsafe.Add(b, 12))
	I = R
	goto e
a:
	m.StepsLeft = a
	return
f:
	E = 1
	F = 16
	G = 9
	H = l
	goto h
j:
	m.StepsLeft = a - 1
	O = Fn3453(m, l, d+12, 1)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O == 0 {
		goto f
	}
	Q = *(*int32)(unsafe.Add(b, uint32(d)+12))
	c = Q
	goto k
l:
	t = *(*int32)(unsafe.Add(b, uint32(c)+12))
	e = c + 16
	if e&3 == 0 {
		f = e
		goto b
	}
	S = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if S != 0 {
		goto m
	}
	D = e - e
n:
	if t == D {
		I = t
		goto e
	}
	goto f
c:
	D = g - e
	goto n
b:
	u = f + -5
	v = f + -4
o:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	w = 4
	x = u + w
	o = v + w
	y = *(*int32)(unsafe.Add(b, uint32(o)))
	z = -2139062144
	if (16843008-y|y)&z == z {
		u = x
		v = o
		goto o
	}
	A = x
	p = o
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	B = 1
	C = A + B
	W = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	if W != 0 {
		A = C
		p = p + B
		goto p
	}
	g = C
	goto c
m:
	h = c + 17
	if h&3 == 0 {
		f = h
		goto b
	}
	T = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if T == 0 {
		g = h
		goto c
	}
	i = c + 18
	if i&3 == 0 {
		f = i
		goto b
	}
	U = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if U == 0 {
		g = i
		goto c
	}
	j = c + 19
	if j&3 == 0 {
		f = j
		goto b
	}
	V = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if V == 0 {
		g = j
		goto c
	}
	n = c + 20
	if n&3 != 0 {
		g = n
		goto c
	}
	f = n
	goto b
i:
	*(*int32)(unsafe.Add(b, _consts[77])) = 52
	*(*int32)(unsafe.Add(b, uint32(d))) = c + 16
	m.StepsLeft = a - 1
	Fn6840(m, 0, 2, 8564180, d)
	b = m.M
	a = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	goto d
}
func Fn1751(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, C, c, D, E, F, d, G, H, p, I, J, K, L, N, q int32
	var O, P, Q, R, r, h, e, s, S, T, i, j, U, t, k, u int32
	var f, g, V, v, W, X, w, l, x, n, y, Y, z, Z, aa, ab int32
	var ac, A, ad, ae, af, B int32
	_, _ = S, ae
	o = 0
	C = m.G0
	c = C - 64
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = o
	D = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = c + 60
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = c + 56
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = c + 52
	m.StepsLeft = b - 1
	E = Fn3462(m, D, 8462898, c+32)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E == -1 {
		goto e
	}
	m.StepsLeft = b - 1
	d = Fn5424(m, 1, 24)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = H
	p = *(*int32)(unsafe.Add(a, uint32(c)+60))
	I = *(*int32)(unsafe.Add(a, uint32(p)+12))
	m.StepsLeft = b - 1
	J = Fn5426(m, p+16, I)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 9205536
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = J
	L = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = L & 1
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = d
	N = *(*int32)(unsafe.Add(a, _consts[78]))
	m.StepsLeft = b - 1
	q = Fn4845(m, d, N)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)+60))
	m.StepsLeft = b - 1
	Q = Fn2958(m, P, d)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = q
	B = 3
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = B
e:
	m.G0 = c + 64
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
f:
	r = *(*int32)(unsafe.Add(a, _consts[79]))
	if r != 0 {
		goto h
	}
	h = 11249224
i:
	e = *(*int32)(unsafe.Add(a, uint32(c)+60))
	s = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if s != 0 {
		i = s
		goto j
	}
	m.StepsLeft = b - 1
	S = Fn5285(m, e)
	a = m.M
	b = m.StepsLeft
	T = *(*int32)(unsafe.Add(a, uint32(e)+8))
	i = T
j:
	j = *(*int32)(unsafe.Add(a, uint32(h)+16))
	U = *(*int32)(unsafe.Add(a, uint32(h)+12))
	t = *(*int32)(unsafe.Add(a, uint32(j+(U|i)<<2)))
	if t == -1 {
		goto c
	}
	k = j + t
	u = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if u == e {
		n = k
		goto d
	}
	f = k
	g = u
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	V = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if V != i {
		goto b
	}
	if g == 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(g)+12))
	W = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if v != W {
		goto b
	}
	m.StepsLeft = b - 1
	X = Fn7207(m, g+16, e+16, v)
	a = m.M
	b = m.StepsLeft
	if X == 0 {
		n = f
		goto d
	}
b:
	w = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if w == -1 {
		goto c
	}
	l = j + w
	x = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if x != e {
		f = l
		g = x
		goto k
	}
	n = l
d:
	y = n
l:
	if y == 0 {
		goto m
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)+60))
	z = 16
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = Y + z
	m.StepsLeft = b - 1
	Fn6840(m, 0, 2, 8557778, c+z)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
n:
	m.StepsLeft = b - 1
	ae = Fn4841(m, q)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	B = 2
	goto g
m:
	aa = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(c)+60))
	A = 16
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ac + A
	*(*int32)(unsafe.Add(a, uint32(c))) = ab + A
	m.StepsLeft = b - 1
	Fn6840(m, 0, 2, 8556158, c)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto n
h:
	h = r
	goto i
c:
	y = 0
	goto l
}
func Fn1763(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, c, i, d, r, h, s, t, u, v, w, x, j, y, f, z int32
	var A, B, C, D, E, F, G, k, l, n, g, o, p, H, e int32
	var I int64
	q = m.G0
	c = q - 32
	m.G0 = c
	if l2 != 4097 {
		e = -1
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	d = Fn5391(m)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 47244640256
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	h = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+27)) = uint8(h)
	I = *(*int64)(unsafe.Add(a, _consts[80]))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = I
	s = *(*int32)(unsafe.Add(a, _consts[81]))
	*(*int32)(unsafe.Add(a, uint32(d)+23)) = s
	t = *(*int32)(unsafe.Add(a, uint32(i)+8))
	m.StepsLeft = b - 1
	u = Fn4820(m, t, d, c+16, h, h)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if w&64 != 0 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	j = x + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	if j != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn5416(m, d)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
c:
	f = -1
	if u != f {
		goto f
	}
	z = *(*int32)(unsafe.Add(a, uint32(i)))
	A = *(*int32)(unsafe.Add(a, uint32(z)+16))
	B = *(*int32)(unsafe.Add(a, uint32(A)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = B + 16
	m.StepsLeft = b - 1
	Fn6840(m, 0, 2, 8568448, c)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	e = f
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return e
a:
	m.StepsLeft = b
	return 0
f:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	switch D {
	case 0:
		e = f
		goto b
	default:
	case 2, 3:
		p = 0
		goto d
	case 6:
		goto e
	}
	m.StepsLeft = b - 1
	E = Fn5117(m, c+16)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn5095(m, c+16)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	e = f
	goto b
d:
	m.StepsLeft = b - 1
	Fn5095(m, c+16)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	e = p
	goto b
e:
	k = *(*int32)(unsafe.Add(a, uint32(c)+16))
	l = *(*int32)(unsafe.Add(a, uint32(k)+12))
	n = 4095
	if uint32(l) < uint32(n) {
		goto g
	}
	g = n
h:
	if g == 0 {
		goto i
	}
	base.MemoryCopy(m, l1, k+16, g)
i:
	o = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+uint32(_consts[82]))) = uint8(o)
	*(*uint8)(unsafe.Add(a, uint32(l1+g))) = uint8(o)
	p = 4097
	goto d
g:
	g = l
	goto h
}
func Fn1787(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var u, bC, n, bD, v, aw, ax, w, bE, x, ay, az, y, bF, z, aA int32
	var aB, aC, A, bG, aD, i, c, d, bH, T, ah, bI, aE, aF, aG, ai int32
	var aj, U, o, p, V, aH, bJ, aI, aJ, B, bK, bL, bM, C, W, aK int32
	var bN, D, aL, aM, E, bO, F, aN, aO, G, bP, H, aP, aQ, I, bQ int32
	var aR, j, e, f, bR, X, ak, bS, aS, aT, aU, al, am, Y, q, r int32
	var Z, aV, bT, aW, J, bU, aX, bV, bW, K, aa, an, aY, aZ, bX, a0 int32
	var a1, a2, a3, ao, a4, a5, a6, a7, bY, a8, ap, a9, bZ, b0, ab, ba int32
	var b1, L, bb, bc, N, b2, O, bd, be, P, b3, Q, bf, bg, bh, R int32
	var b4, bi, k, g, h, b5, ac, aq, b6, bj, bk, bl, ar, as, ad, s int32
	var t, ae, bm, b7, bn, af, S, ag, at, bo, bp, b8, bq, br, bs, bt int32
	var au, bu, bv, bw, bx, b9, by, av, bz, ca, cb, bA, cc, cd, l, bB int32
	u = 0
	bC = m.G0
	n = bC - 32
	m.G0 = n
	if l0&3 == u {
		goto l
	}
	if l1 == 0 {
		goto l
	}
	bD = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if bD != 0 {
		goto x
	}
	o = l0
	p = l1
e:
	V = o
	aH = p
y:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bJ = int32(*(*uint8)(unsafe.Add(b, uint32(V))))
	if bJ != 0 {
		goto z
	}
	aJ = V
A:
	if aJ == 0 {
		goto B
	}
	m.StepsLeft = a - 1
	B = Fn5395(m)
	b = m.M
	a = m.StepsLeft
	bK = m.ExcPending
	if bK != 0 {
		goto f
	}
	*(*int64)(unsafe.Add(b, uint32(B)+8)) = 171798691840
	*(*int64)(unsafe.Add(b, uint32(B))) = 94489280513
	base.MemoryCopy(m, B+16, int32(8422077), int32(40))
	*(*int32)(unsafe.Add(b, uint32(l4))) = B
	bL = 0
	*(*uint8)(unsafe.Add(b, uint32(B)+56)) = uint8(bL)
	l = u
d:
	m.G0 = n + 32
	m.StepsLeft = a
	return l
B:
	if uint32(l1) < 2 {
		goto m
	}
	bM = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if bM&255 != 91 {
		goto m
	}
	C = l0 + 1
	W = l1 + -2
	aK = 0
	if C&3 == aK {
		goto n
	}
	if W == 0 {
		goto n
	}
	bN = int32(*(*uint8)(unsafe.Add(b, uint32(C))))
	if bN != 93 {
		goto C
	}
	q = C
	r = W
g:
	Z = q
	aV = r
D:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bT = int32(*(*uint8)(unsafe.Add(b, uint32(Z))))
	if bT != 93 {
		goto E
	}
	J = Z
F:
	if J == 0 {
		goto G
	}
	bU = int32(*(*uint8)(unsafe.Add(b, uint32(J)+1)))
	if bU == 58 {
		goto H
	}
G:
	if l3 == 0 {
		l = u
		goto d
	}
	*(*int32)(unsafe.Add(b, uint32(n))) = l0
	aX = 0
	m.StepsLeft = a - 1
	bV = Fn5314(m, aX, 8565423, n)
	b = m.M
	a = m.StepsLeft
	bW = m.ExcPending
	if bW != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(b, uint32(l4))) = bV
	l = aX
	goto d
i:
	aJ = 0
	goto A
a:
	if i == 0 {
		goto i
	}
	bH = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if bH == 0 {
		aj = c
		U = d
		goto o
	}
	if uint32(d) < 4 {
		aj = c
		U = d
		goto o
	}
	T = c
	ah = d
I:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bI = *(*int32)(unsafe.Add(b, uint32(T)))
	aE = bI ^ 0
	aF = -2139062144
	if (16843008-aE|aE)&aF != aF {
		o = T
		p = ah
		goto e
	}
	aG = T + 4
	ai = ah + -4
	if 3 < uint32(ai) {
		T = aG
		ah = ai
		goto I
	}
	aj = aG
	U = ai
o:
	if U == 0 {
		goto i
	}
	o = aj
	p = U
	goto e
l:
	i = base.B2i32(l1 != u)
	c = l0
	d = l1
	goto a
x:
	v = l1 + -1
	aw = 0
	ax = base.B2i32(v != aw)
	w = l0 + 1
	if w&3 == aw {
		i = ax
		c = w
		d = v
		goto a
	}
	if v == 0 {
		i = ax
		c = w
		d = v
		goto a
	}
	bE = int32(*(*uint8)(unsafe.Add(b, uint32(w))))
	if bE == 0 {
		o = w
		p = v
		goto e
	}
	x = l1 + -2
	ay = 0
	az = base.B2i32(x != ay)
	y = l0 + 2
	if y&3 == ay {
		i = az
		c = y
		d = x
		goto a
	}
	if x == 0 {
		i = az
		c = y
		d = x
		goto a
	}
	bF = int32(*(*uint8)(unsafe.Add(b, uint32(y))))
	if bF == 0 {
		o = y
		p = x
		goto e
	}
	z = l1 + -3
	aA = 0
	aB = base.B2i32(z != aA)
	aC = 3
	A = l0 + aC
	if A&aC == aA {
		i = aB
		c = A
		d = z
		goto a
	}
	if z == 0 {
		i = aB
		c = A
		d = z
		goto a
	}
	bG = int32(*(*uint8)(unsafe.Add(b, uint32(A))))
	if bG == 0 {
		o = A
		p = z
		goto e
	}
	aD = l1 + -4
	i = base.B2i32(aD != 0)
	c = l0 + 4
	d = aD
	goto a
z:
	aI = aH + -1
	if aI != 0 {
		V = V + 1
		aH = aI
		goto y
	}
	goto i
f:
	m.StepsLeft = a
	return 0
m:
	if l1 == 0 {
		goto p
	}
	ab = l1 + -1
	ba = 0
	if l0&3 == ba {
		goto q
	}
	if ab == 0 {
		goto q
	}
	b1 = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if b1 != 58 {
		goto J
	}
	s = l0
	t = ab
h:
	ae = s
	bm = t
K:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b7 = int32(*(*uint8)(unsafe.Add(b, uint32(ae))))
	if b7 != 58 {
		goto L
	}
	af = ae
M:
	if af == 0 {
		goto p
	}
	S = af + 1
r:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ag = S + 1
	at = int32(*(*int8)(unsafe.Add(b, uint32(S))))
	bo = at & 255
	if bo == 32 {
		S = ag
		goto r
	}
	if 4294967290 < uint32(at+-14) {
		S = ag
		goto r
	}
	switch bo + -43 {
	case 0:
		bp = 1
		goto s
	default:
	case 2:
		goto N
	}
	bq = S + 0
	br = at
	bs = 1
O:
	bt = br + -48
	if 9 < uint32(bt) {
		av = 0
		goto P
	}
	au = bq + 1
	bu = bt
	bv = 0
Q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bw = 10
	bx = bv*bw - bu
	b9 = int32(*(*int8)(unsafe.Add(b, uint32(au))))
	by = b9 + -48
	if uint32(by) < uint32(bw) {
		au = au + 1
		bu = by
		bv = bx
		goto Q
	}
	av = bx
P:
	if bs != 0 {
		goto R
	}
	bz = av
S:
	*(*int32)(unsafe.Add(b, uint32(l2))) = bz
	m.StepsLeft = a - 1
	ca = Fn5426(m, l0, af-l0)
	b = m.M
	a = m.StepsLeft
	cb = m.ExcPending
	if cb != 0 {
		goto f
	}
	l = ca
	goto d
H:
	K = J + 2
t:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aa = K + 1
	an = int32(*(*int8)(unsafe.Add(b, uint32(K))))
	aY = an & 255
	if aY == 32 {
		K = aa
		goto t
	}
	if 4294967290 < uint32(an+-14) {
		K = aa
		goto t
	}
	switch aY + -43 {
	case 0:
		aZ = 1
		goto u
	default:
	case 2:
		goto T
	}
	a0 = K + 0
	a1 = an
	a2 = 1
U:
	a3 = a1 + -48
	if 9 < uint32(a3) {
		ap = 0
		goto V
	}
	ao = a0 + 1
	a4 = a3
	a5 = 0
W:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	a6 = 10
	a7 = a5*a6 - a4
	bY = int32(*(*int8)(unsafe.Add(b, uint32(ao))))
	a8 = bY + -48
	if uint32(a8) < uint32(a6) {
		ao = ao + 1
		a4 = a8
		a5 = a7
		goto W
	}
	ap = a7
V:
	if a2 != 0 {
		goto X
	}
	a9 = ap
Y:
	*(*int32)(unsafe.Add(b, uint32(l2))) = a9
	m.StepsLeft = a - 1
	bZ = Fn5426(m, C, J+(l0^-1))
	b = m.M
	a = m.StepsLeft
	b0 = m.ExcPending
	if b0 != 0 {
		goto f
	}
	l = bZ
	goto d
j:
	J = 0
	goto F
b:
	if j == 0 {
		goto j
	}
	bR = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if bR == 93 {
		am = e
		Y = f
		goto v
	}
	if uint32(f) < 4 {
		am = e
		Y = f
		goto v
	}
	X = e
	ak = f
Z:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bS = *(*int32)(unsafe.Add(b, uint32(X)))
	aS = bS ^ 1566399837
	aT = -2139062144
	if (16843008-aS|aS)&aT != aT {
		q = X
		r = ak
		goto g
	}
	aU = X + 4
	al = ak + -4
	if 3 < uint32(al) {
		X = aU
		ak = al
		goto Z
	}
	am = aU
	Y = al
v:
	if Y == 0 {
		goto j
	}
	q = am
	r = Y
	goto g
n:
	j = base.B2i32(W != aK)
	e = C
	f = W
	goto b
C:
	D = l1 + -3
	aL = 0
	aM = base.B2i32(D != aL)
	E = l0 + 2
	if E&3 == aL {
		j = aM
		e = E
		f = D
		goto b
	}
	if D == 0 {
		j = aM
		e = E
		f = D
		goto b
	}
	bO = int32(*(*uint8)(unsafe.Add(b, uint32(E))))
	if bO == 93 {
		q = E
		r = D
		goto g
	}
	F = l1 + -4
	aN = 0
	aO = base.B2i32(F != aN)
	bB = 3
	G = l0 + bB
	if G&bB == aN {
		j = aO
		e = G
		f = F
		goto b
	}
	if F == 0 {
		j = aO
		e = G
		f = F
		goto b
	}
	bP = int32(*(*uint8)(unsafe.Add(b, uint32(G))))
	if bP == 93 {
		q = G
		r = F
		goto g
	}
	H = l1 + -5
	aP = 0
	aQ = base.B2i32(H != aP)
	I = l0 + 4
	if I&3 == aP {
		j = aQ
		e = I
		f = H
		goto b
	}
	if H == 0 {
		j = aQ
		e = I
		f = H
		goto b
	}
	bQ = int32(*(*uint8)(unsafe.Add(b, uint32(I))))
	if bQ == 93 {
		q = I
		r = H
		goto g
	}
	aR = l1 + -6
	j = base.B2i32(aR != 0)
	e = l0 + 5
	f = aR
	goto b
E:
	aW = aV + -1
	if aW != 0 {
		Z = Z + 1
		aV = aW
		goto D
	}
	goto j
u:
	bX = int32(*(*int8)(unsafe.Add(b, uint32(aa))))
	a0 = aa
	a1 = bX
	a2 = aZ
	goto U
T:
	aZ = 0
	goto u
X:
	a9 = 0 - ap
	goto Y
p:
	if l3 == 0 {
		l = u
		goto d
	}
	*(*int32)(unsafe.Add(b, uint32(n)+16)) = l0
	bA = 0
	m.StepsLeft = a - 1
	cc = Fn5314(m, bA, 8565394, n+16)
	b = m.M
	a = m.StepsLeft
	cd = m.ExcPending
	if cd != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(b, uint32(l4))) = cc
	l = bA
	goto d
k:
	af = 0
	goto M
c:
	if k == 0 {
		goto k
	}
	b5 = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if b5 == 58 {
		as = g
		ad = h
		goto w
	}
	if uint32(h) < 4 {
		as = g
		ad = h
		goto w
	}
	ac = g
	aq = h
aa:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b6 = *(*int32)(unsafe.Add(b, uint32(ac)))
	bj = b6 ^ 976894522
	bk = -2139062144
	if (16843008-bj|bj)&bk != bk {
		s = ac
		t = aq
		goto h
	}
	bl = ac + 4
	ar = aq + -4
	if 3 < uint32(ar) {
		ac = bl
		aq = ar
		goto aa
	}
	as = bl
	ad = ar
w:
	if ad == 0 {
		goto k
	}
	s = as
	t = ad
	goto h
q:
	k = base.B2i32(ab != ba)
	g = l0
	h = ab
	goto c
J:
	L = l1 + -2
	bb = 0
	bc = base.B2i32(L != bb)
	N = l0 + 1
	if N&3 == bb {
		k = bc
		g = N
		h = L
		goto c
	}
	if L == 0 {
		k = bc
		g = N
		h = L
		goto c
	}
	b2 = int32(*(*uint8)(unsafe.Add(b, uint32(N))))
	if b2 == 58 {
		s = N
		t = L
		goto h
	}
	O = l1 + -3
	bd = 0
	be = base.B2i32(O != bd)
	P = l0 + 2
	if P&3 == bd {
		k = be
		g = P
		h = O
		goto c
	}
	if O == 0 {
		k = be
		g = P
		h = O
		goto c
	}
	b3 = int32(*(*uint8)(unsafe.Add(b, uint32(P))))
	if b3 == 58 {
		s = P
		t = O
		goto h
	}
	Q = l1 + -4
	bf = 0
	bg = base.B2i32(Q != bf)
	bh = 3
	R = l0 + bh
	if R&bh == bf {
		k = bg
		g = R
		h = Q
		goto c
	}
	if Q == 0 {
		k = bg
		g = R
		h = Q
		goto c
	}
	b4 = int32(*(*uint8)(unsafe.Add(b, uint32(R))))
	if b4 == 58 {
		s = R
		t = Q
		goto h
	}
	bi = l1 + -5
	k = base.B2i32(bi != 0)
	g = l0 + 4
	h = bi
	goto c
L:
	bn = bm + -1
	if bn != 0 {
		ae = ae + 1
		bm = bn
		goto K
	}
	goto k
s:
	b8 = int32(*(*int8)(unsafe.Add(b, uint32(ag))))
	bq = ag
	br = b8
	bs = bp
	goto O
N:
	bp = 0
	goto s
R:
	bz = 0 - av
	goto S
}
func Fn1790(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var cw, k, d, cx, i, f, aB, Y, aC, cy, aD, C, s, aE, cz, Z int32
	var aF, aG, aH, D, cA, aI, aJ, aa, aK, cB, aL, E, t, aM, cC, ab int32
	var aN, aO, aP, F, cD, aQ, aR, ac, aS, cE, aT, G, u, aU, cF, ad int32
	var aV, aW, aX, H, cG, aY, aZ, ae, a0, cH, a1, I, v, a2, cI, af int32
	var a3, a4, a5, cJ, a6, cK, a7, h, j, ag, l, a8, a9, ba, ah, bb int32
	var bc, bd, ai, cL, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp int32
	var bq, br, J, K, aj, ak, bs, al, bt, bu, bv, n, o, L, q, bw int32
	var am, bx, by, bz, bA, bB, bC, e, cM, bD, cN, bE, cO, bF, cP, bG int32
	var cQ, bH, cR, bI, cS, bJ, cT, cU, bK, bL, bM, g, bN, an, bO, cV int32
	var bP, N, w, bQ, cW, ao, bR, bS, bT, O, cX, bU, bV, ap, bW, cY int32
	var bX, P, x, bY, cZ, aq, bZ, b0, b1, Q, c0, b2, b3, ar, b4, c1 int32
	var b5, R, y, b6, c2, as, b7, b8, b9, S, c3, ca, cb, at, cc, c4 int32
	var cd, T, z, ce, c5, au, cf, cg, ch, c6, b, p, c7, U, c8, V int32
	var c9, ci, W, da, av, r, cj, ck, cl, cm, aw, cn, co, cp, ax, cq int32
	var cr, db, A, cs, B, dc, dd, ct, de, cu, df, cv, dg, dh, ay, di int32
	var az, dj, aA, dk, dl, dm, X int32
	_, _, _, _, _, _, _, _ = cz, cC, cF, cI, cW, cZ, c2, c5
	cw = m.G0
	k = cw - 32
	m.G0 = k
	if l0 != 0 {
		goto o
	}
	X = 0
g:
	m.G0 = k + 32
	m.StepsLeft = c
	return X
o:
	d = k + 28
	cx = m.G0
	i = cx - 16
	switch int32(0) {
	case 0:
		goto p
	case 1:
		goto q
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[77])) = 5
	p = -1
b:
	if p != 0 {
		goto r
	}
	if l0&3 == 0 {
		r = l0
		goto c
	}
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if c7 != 0 {
		goto s
	}
	cs = l0 - l0
t:
	if uint32(cs) < 256 {
		goto u
	}
	*(*int32)(unsafe.Add(a, _consts[77])) = 1
v:
	if l3 == 0 {
		goto w
	}
	B = *(*int32)(unsafe.Add(a, uint32(l3)))
	if B == 0 {
		goto h
	}
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(B)+4)))
	if dc&64 != 0 {
		goto h
	}
	dd = *(*int32)(unsafe.Add(a, uint32(B)))
	ct = dd + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ct
	if ct != 0 {
		goto h
	}
	m.StepsLeft = c - 1
	Fn5416(m, B)
	a = m.M
	c = m.StepsLeft
	de = m.ExcPending
	if de != 0 {
		goto d
	}
h:
	cu = 0
	df = *(*int32)(unsafe.Add(a, _consts[77]))
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = df
	m.StepsLeft = c - 1
	cv = Fn5314(m, cu, 8512615, k+16)
	a = m.M
	c = m.StepsLeft
	dg = m.ExcPending
	if dg != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = cv
	*(*int32)(unsafe.Add(a, uint32(k))) = cv + 16
	m.StepsLeft = c - 1
	Fn6840(m, 0, 2, 8435481, k)
	a = m.M
	c = m.StepsLeft
	dh = m.ExcPending
	if dh != 0 {
		goto d
	}
	X = cu
	goto g
r:
	m.StepsLeft = c - 1
	az = Fn5419(m, 2, 4, 0)
	a = m.M
	c = m.StepsLeft
	dj = m.ExcPending
	if dj != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = az
	m.StepsLeft = c - 1
	aA = Fn5389(m)
	a = m.M
	c = m.StepsLeft
	dk = m.ExcPending
	if dk != 0 {
		goto d
	}
	dl = 1
	*(*uint16)(unsafe.Add(a, uint32(aA))) = uint16(dl)
	*(*int32)(unsafe.Add(a, uint32(az))) = aA
	*(*int32)(unsafe.Add(a, uint32(az)+4)) = 0
	dm = *(*int32)(unsafe.Add(a, uint32(k)+28))
	*(*int32)(unsafe.Add(a, uint32(aA)+4)) = dm
	X = 1
	goto g
a:
	p = b
	goto b
q:
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if a6 != 58 {
		a7 = l0
		goto k
	}
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if cK == 58 {
		goto x
	}
	p = 0
	goto b
p:
	f = 0
	aB = int32(*(*int8)(unsafe.Add(a, uint32(l0))))
	Y = aB + -48
	if 9 < uint32(Y) {
		b = f
		goto a
	}
	aC = int32(*(*int8)(unsafe.Add(a, uint32(l0)+1)))
	if uint32(aC+-48) <= 9 {
		goto y
	}
	aG = Y
	aH = 1
z:
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(aG)
	D = l0 + aH
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if cA != 46 {
		b = f
		goto a
	}
	aI = D + 1
	aJ = int32(*(*int8)(unsafe.Add(a, uint32(aI))))
	aa = aJ + -48
	if 9 < uint32(aa) {
		b = f
		goto a
	}
	aK = int32(*(*int8)(unsafe.Add(a, uint32(D)+2)))
	if uint32(aK+-48) <= 9 {
		goto A
	}
	aO = 1
	aP = aa
B:
	*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(aP)
	F = aI + aO
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if cD != 46 {
		b = f
		goto a
	}
	aQ = F + 1
	aR = int32(*(*int8)(unsafe.Add(a, uint32(aQ))))
	ac = aR + -48
	if 9 < uint32(ac) {
		b = f
		goto a
	}
	aS = int32(*(*int8)(unsafe.Add(a, uint32(F)+2)))
	if uint32(aS+-48) <= 9 {
		goto C
	}
	aW = 1
	aX = ac
D:
	*(*uint8)(unsafe.Add(a, uint32(d)+2)) = uint8(aX)
	H = aQ + aW
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if cG != 46 {
		b = f
		goto a
	}
	aY = H + 1
	aZ = int32(*(*int8)(unsafe.Add(a, uint32(aY))))
	ae = aZ + -48
	if 9 < uint32(ae) {
		b = f
		goto a
	}
	a0 = int32(*(*int8)(unsafe.Add(a, uint32(H)+2)))
	if 9 < uint32(a0+-48) {
		a4 = ae
		a5 = 1
		goto E
	}
	if aZ == 48 {
		b = f
		goto a
	}
	cH = int32(*(*int8)(unsafe.Add(a, uint32(H)+3)))
	a1 = -48
	I = cH + a1
	v = 10
	a2 = ae*v + a0 + a1
	cI = base.B2i32(uint32(I) < uint32(v))
	if uint32(I) < uint32(v) {
		goto F
	}
	af = a2
G:
	if 255 < uint32(af) {
		b = f
		goto a
	}
	if uint32(I) < uint32(v) {
		goto H
	}
	a3 = 2
I:
	a4 = af
	a5 = a3
E:
	*(*uint8)(unsafe.Add(a, uint32(d)+3)) = uint8(a4)
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(aY+a5))))
	p = base.B2i32(cJ == 0)
	goto b
y:
	if aB == 48 {
		b = f
		goto a
	}
	cy = int32(*(*int8)(unsafe.Add(a, uint32(l0)+2)))
	aD = -48
	C = cy + aD
	s = 10
	aE = Y*s + aC + aD
	cz = base.B2i32(uint32(C) < uint32(s))
	if uint32(C) < uint32(s) {
		goto J
	}
	Z = aE
K:
	if 255 < uint32(Z) {
		b = f
		goto a
	}
	if uint32(C) < uint32(s) {
		goto L
	}
	aF = 2
M:
	aG = Z
	aH = aF
	goto z
J:
	Z = C + aE*s
	goto K
L:
	aF = 3
	goto M
A:
	if aJ == 48 {
		b = f
		goto a
	}
	cB = int32(*(*int8)(unsafe.Add(a, uint32(D)+3)))
	aL = -48
	E = cB + aL
	t = 10
	aM = aa*t + aK + aL
	cC = base.B2i32(uint32(E) < uint32(t))
	if uint32(E) < uint32(t) {
		goto N
	}
	ab = aM
O:
	if 255 < uint32(ab) {
		b = f
		goto a
	}
	if uint32(E) < uint32(t) {
		goto P
	}
	aN = 2
Q:
	aO = aN
	aP = ab
	goto B
N:
	ab = E + aM*t
	goto O
P:
	aN = 3
	goto Q
C:
	if aR == 48 {
		b = f
		goto a
	}
	cE = int32(*(*int8)(unsafe.Add(a, uint32(F)+3)))
	aT = -48
	G = cE + aT
	u = 10
	aU = ac*u + aS + aT
	cF = base.B2i32(uint32(G) < uint32(u))
	if uint32(G) < uint32(u) {
		goto R
	}
	ad = aU
S:
	if 255 < uint32(ad) {
		b = f
		goto a
	}
	if uint32(G) < uint32(u) {
		goto T
	}
	aV = 2
U:
	aW = aV
	aX = ad
	goto D
R:
	ad = G + aU*u
	goto S
T:
	aV = 3
	goto U
F:
	af = I + a2*v
	goto G
H:
	a3 = 3
	goto I
k:
	h = 0
	j = a7
	ag = a6
	l = -1
V:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if ag&255 != 58 {
		goto W
	}
	if l < 0 {
		goto X
	}
W:
	a8 = base.I32_extend8_s(ag)
	a9 = a8 + -48
	if uint32(a9) < 10 {
		ah = a9
		goto Y
	}
	ba = a8 | 32
	if 5 < uint32(ba+-97) {
		goto l
	}
	ah = ba + -87
Y:
	bb = int32(*(*int8)(unsafe.Add(a, uint32(j)+1)))
	bc = bb + -48
	if uint32(bc) < 10 {
		bg = bc
		goto m
	}
	bd = bb | 32
	if uint32(bd+-97) <= 5 {
		goto Z
	}
	J = ah
	K = 1
i:
	*(*uint16)(unsafe.Add(a, uint32(i|h&7<<1))) = uint16(J)
	aj = j + K
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	if ak != 0 {
		goto aa
	}
	bs = 1
	if -1 < l {
		n = h
		o = j
		L = bs
		q = l
		goto f
	}
	if h == 7 {
		n = h
		o = j
		L = bs
		q = l
		goto f
	}
	p = 0
	goto b
x:
	a7 = l0 + 1
	goto k
ab:
	g = 0
	bN = int32(*(*int8)(unsafe.Add(a, uint32(o))))
	an = bN + -48
	if 9 < uint32(an) {
		b = g
		goto a
	}
	bO = int32(*(*int8)(unsafe.Add(a, uint32(o)+1)))
	if uint32(bO+-48) <= 9 {
		goto ac
	}
	bS = an
	bT = 1
ad:
	*(*uint8)(unsafe.Add(a, uint32(d)+12)) = uint8(bS)
	O = o + bT
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if cX != 46 {
		b = g
		goto a
	}
	bU = O + 1
	bV = int32(*(*int8)(unsafe.Add(a, uint32(bU))))
	ap = bV + -48
	if 9 < uint32(ap) {
		b = g
		goto a
	}
	bW = int32(*(*int8)(unsafe.Add(a, uint32(O)+2)))
	if uint32(bW+-48) <= 9 {
		goto ae
	}
	b0 = 1
	b1 = ap
af:
	*(*uint8)(unsafe.Add(a, uint32(d)+13)) = uint8(b1)
	Q = bU + b0
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if c0 != 46 {
		b = g
		goto a
	}
	b2 = Q + 1
	b3 = int32(*(*int8)(unsafe.Add(a, uint32(b2))))
	ar = b3 + -48
	if 9 < uint32(ar) {
		b = g
		goto a
	}
	b4 = int32(*(*int8)(unsafe.Add(a, uint32(Q)+2)))
	if uint32(b4+-48) <= 9 {
		goto ag
	}
	b8 = 1
	b9 = ar
ah:
	*(*uint8)(unsafe.Add(a, uint32(d)+14)) = uint8(b9)
	S = b2 + b8
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if c3 != 46 {
		b = g
		goto a
	}
	ca = S + 1
	cb = int32(*(*int8)(unsafe.Add(a, uint32(ca))))
	at = cb + -48
	if 9 < uint32(at) {
		b = g
		goto a
	}
	cc = int32(*(*int8)(unsafe.Add(a, uint32(S)+2)))
	if 9 < uint32(cc+-48) {
		cg = at
		ch = 1
		goto ai
	}
	if cb == 48 {
		b = g
		goto a
	}
	c4 = int32(*(*int8)(unsafe.Add(a, uint32(S)+3)))
	cd = -48
	T = c4 + cd
	z = 10
	ce = at*z + cc + cd
	c5 = base.B2i32(uint32(T) < uint32(z))
	if uint32(T) < uint32(z) {
		goto aj
	}
	au = ce
ak:
	if 255 < uint32(au) {
		b = g
		goto a
	}
	if uint32(T) < uint32(z) {
		goto al
	}
	cf = 2
am:
	cg = au
	ch = cf
ai:
	*(*uint8)(unsafe.Add(a, uint32(d)+15)) = uint8(cg)
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(ca+ch))))
	b = base.B2i32(c6 == 0)
	goto a
n:
	h = h + 1
	j = bL
	ag = bK
	l = bM
	goto V
an:
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+1)))
	bK = cU
	bL = aj + 1
	bM = l
	goto n
f:
	if q < 0 {
		goto j
	}
	bw = 1
	am = i + q<<(uint(bw)%32)
	bx = (n-q)<<(uint(bw)%32) + 2
	if bx == 0 {
		goto ao
	}
	base.MemoryCopy(m, am-n<<1+14, am, bx)
ao:
	if 6 < n {
		goto j
	}
	by = 7 - n
	bz = 1
	if bz < by {
		goto ap
	}
	bA = bz
aq:
	bB = bA << 1
	if bB == 0 {
		goto j
	}
	base.MemoryFill(m, am, int32(0), bB)
j:
	bC = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	e = 8
	cM = bC<<(uint(e)%32) | int32(uint32(bC)>>(uint(e)%32))
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(cM)
	bD = int32(*(*uint16)(unsafe.Add(a, uint32(i)+2)))
	cN = bD<<(uint(e)%32) | int32(uint32(bD)>>(uint(e)%32))
	*(*uint16)(unsafe.Add(a, uint32(d)+2)) = uint16(cN)
	bE = int32(*(*uint16)(unsafe.Add(a, uint32(i)+4)))
	cO = bE<<(uint(e)%32) | int32(uint32(bE)>>(uint(e)%32))
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(cO)
	bF = int32(*(*uint16)(unsafe.Add(a, uint32(i)+6)))
	cP = bF<<(uint(e)%32) | int32(uint32(bF)>>(uint(e)%32))
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(cP)
	bG = int32(*(*uint16)(unsafe.Add(a, uint32(i)+8)))
	cQ = bG<<(uint(e)%32) | int32(uint32(bG)>>(uint(e)%32))
	*(*uint16)(unsafe.Add(a, uint32(d)+8)) = uint16(cQ)
	bH = int32(*(*uint16)(unsafe.Add(a, uint32(i)+10)))
	cR = bH<<(uint(e)%32) | int32(uint32(bH)>>(uint(e)%32))
	*(*uint16)(unsafe.Add(a, uint32(d)+10)) = uint16(cR)
	bI = int32(*(*uint16)(unsafe.Add(a, uint32(i)+12)))
	cS = bI<<(uint(e)%32) | int32(uint32(bI)>>(uint(e)%32))
	*(*uint16)(unsafe.Add(a, uint32(d)+12)) = uint16(cS)
	bJ = int32(*(*uint16)(unsafe.Add(a, uint32(i)+14)))
	cT = bJ<<(uint(e)%32) | int32(uint32(bJ)>>(uint(e)%32))
	*(*uint16)(unsafe.Add(a, uint32(d)+14)) = uint16(cT)
	if L == 0 {
		goto ab
	}
	p = 1
	goto b
m:
	bh = bg + ah<<4
	bi = int32(*(*int8)(unsafe.Add(a, uint32(j)+2)))
	bj = bi + -48
	if uint32(bj) < 10 {
		bl = bj
		goto ar
	}
	bk = bi | 32
	if 5 < uint32(bk+-97) {
		goto as
	}
	bl = bk + -87
ar:
	bm = bl + bh<<4
	bn = int32(*(*int8)(unsafe.Add(a, uint32(j)+3)))
	bo = bn + -48
	if uint32(bo) < 10 {
		bq = bo
		goto at
	}
	bp = bn | 32
	if 5 < uint32(bp+-97) {
		goto au
	}
	bq = bp + -87
at:
	br = 4
	J = bq + bm<<(uint(br)%32)
	K = br
	goto i
Z:
	bg = bd + -87
	goto m
l:
	p = 0
	goto b
X:
	ai = 1
	cL = 0
	*(*uint16)(unsafe.Add(a, uint32(i|h&7<<(uint(ai)%32)))) = uint16(cL)
	be = j + ai
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	if bf == 0 {
		n = h
		o = be
		L = ai
		q = h
		goto f
	}
	if h != 7 {
		bK = bf
		bL = be
		bM = h
		goto n
	}
	goto l
au:
	J = bm
	K = 3
	goto i
as:
	J = bh
	K = 2
	goto i
aa:
	al = 0
	if h == 7 {
		b = al
		goto a
	}
	if ak == 58 {
		goto an
	}
	if ak != 46 {
		b = al
		goto a
	}
	if 5 < uint32(h) {
		goto av
	}
	if l < 0 {
		b = al
		goto a
	}
av:
	bt = 0
	bu = 1
	bv = h + bu
	*(*uint16)(unsafe.Add(a, uint32(i|bv&7<<(uint(bu)%32)))) = uint16(bt)
	n = bv
	o = j
	L = bt
	q = l
	goto f
ap:
	bA = by
	goto aq
ac:
	if bN == 48 {
		b = g
		goto a
	}
	cV = int32(*(*int8)(unsafe.Add(a, uint32(o)+2)))
	bP = -48
	N = cV + bP
	w = 10
	bQ = an*w + bO + bP
	cW = base.B2i32(uint32(N) < uint32(w))
	if uint32(N) < uint32(w) {
		goto aw
	}
	ao = bQ
ax:
	if 255 < uint32(ao) {
		b = g
		goto a
	}
	if uint32(N) < uint32(w) {
		goto ay
	}
	bR = 2
az:
	bS = ao
	bT = bR
	goto ad
aw:
	ao = N + bQ*w
	goto ax
ay:
	bR = 3
	goto az
ae:
	if bV == 48 {
		b = g
		goto a
	}
	cY = int32(*(*int8)(unsafe.Add(a, uint32(O)+3)))
	bX = -48
	P = cY + bX
	x = 10
	bY = ap*x + bW + bX
	cZ = base.B2i32(uint32(P) < uint32(x))
	if uint32(P) < uint32(x) {
		goto aA
	}
	aq = bY
aB:
	if 255 < uint32(aq) {
		b = g
		goto a
	}
	if uint32(P) < uint32(x) {
		goto aC
	}
	bZ = 2
aD:
	b0 = bZ
	b1 = aq
	goto af
aA:
	aq = P + bY*x
	goto aB
aC:
	bZ = 3
	goto aD
ag:
	if b3 == 48 {
		b = g
		goto a
	}
	c1 = int32(*(*int8)(unsafe.Add(a, uint32(Q)+3)))
	b5 = -48
	R = c1 + b5
	y = 10
	b6 = ar*y + b4 + b5
	c2 = base.B2i32(uint32(R) < uint32(y))
	if uint32(R) < uint32(y) {
		goto aE
	}
	as = b6
aF:
	if 255 < uint32(as) {
		b = g
		goto a
	}
	if uint32(R) < uint32(y) {
		goto aG
	}
	b7 = 2
aH:
	b8 = b7
	b9 = as
	goto ah
aE:
	as = R + b6*y
	goto aF
aG:
	b7 = 3
	goto aH
aj:
	au = T + ce*z
	goto ak
al:
	cf = 3
	goto am
u:
	*(*int32)(unsafe.Add(a, _consts[77])) = 52
	goto v
e:
	cs = A - l0
	goto t
c:
	cj = r + -5
	ck = r + -4
aI:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	cl = 4
	cm = cj + cl
	aw = ck + cl
	cn = *(*int32)(unsafe.Add(a, uint32(aw)))
	co = -2139062144
	if (16843008-cn|cn)&co == co {
		cj = cm
		ck = aw
		goto aI
	}
	cp = cm
	ax = aw
aJ:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	cq = 1
	cr = cp + cq
	db = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	if db != 0 {
		cp = cr
		ax = ax + cq
		goto aJ
	}
	A = cr
	goto e
s:
	U = l0 + 1
	if U&3 == 0 {
		r = U
		goto c
	}
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if c8 == 0 {
		A = U
		goto e
	}
	V = l0 + 2
	if V&3 == 0 {
		r = V
		goto c
	}
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if c9 == 0 {
		A = V
		goto e
	}
	ci = 3
	W = l0 + ci
	if W&ci == 0 {
		r = W
		goto c
	}
	da = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	if da == 0 {
		A = W
		goto e
	}
	av = l0 + 4
	if av&3 != 0 {
		A = av
		goto e
	}
	r = av
	goto c
w:
	ay = 0
	m.StepsLeft = c - 1
	Fn6840(m, ay, 2, 8507241, ay)
	a = m.M
	c = m.StepsLeft
	di = m.ExcPending
	if di == 0 {
		X = ay
		goto g
	}
d:
	m.StepsLeft = c
	return 0
}
func Fn1798(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var K, c, q, L, N, r, O, s, t, P, Q, u, R, v, w, S int32
	var T, d, U, V, i, W, j, X, k, Y, l, e, x, y, z, A int32
	var n, B, C, D, o, E, F, Z, g, G, f, h, aa, H, I, ab int32
	var p, J int32
	K = m.G0
	c = K - 288
	m.G0 = c
	if l3 == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	q = Fn5415(m, l1)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = q
	if l1 == 0 {
		goto g
	}
	base.MemoryCopy(m, q, l0, l1)
g:
	*(*int32)(unsafe.Add(a, uint32(l4))) = l1
f:
	if l2 == 0 {
		goto d
	}
	N = int32(*(*uint16)(unsafe.Add(a, uint32(l0))))
	switch N + -1 {
	case 0:
		goto h
	case 1:
		goto i
	case 2:
		goto j
	default:
	}
d:
	m.G0 = c + 288
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
e:
	*(*int32)(unsafe.Add(a, uint32(l2))) = p
	goto d
j:
	d = l0 + 2
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if U != 0 {
		goto k
	}
	f = l1 + -2
l:
	m.StepsLeft = b - 1
	h = Fn5415(m, f&-8+24)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = f
	H = 0
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = H
	*(*int64)(unsafe.Add(a, uint32(h))) = 94489280513
	I = h + 16
	if f == H {
		goto m
	}
	base.MemoryCopy(m, I, d, f)
m:
	ab = 0
	*(*uint8)(unsafe.Add(a, uint32(I+f))) = uint8(ab)
	p = h
	goto e
i:
	m.StepsLeft = b - 1
	u = Fn7051(m, 2, l0+8, c+32, 256)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if u == 0 {
		goto d
	}
	v = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2)))
	w = 8
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = (v<<(uint(w)%32) | int32(uint32(v)>>(uint(w)%32))) & 65535
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = u
	m.StepsLeft = b - 1
	S = Fn5314(m, 0, 8512719, c+16)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	p = S
	goto e
h:
	m.StepsLeft = b - 1
	r = Fn7051(m, 1, l0+4, c+32, 256)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if r == 0 {
		goto d
	}
	s = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2)))
	t = 8
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = (s<<(uint(t)%32) | int32(uint32(s)>>(uint(t)%32))) & 65535
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	m.StepsLeft = b - 1
	P = Fn5314(m, 0, 8512713, c)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	p = P
	goto e
k:
	if d&3 == 0 {
		e = d
		goto b
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if V != 0 {
		goto n
	}
	G = d - d
o:
	f = G
	goto l
c:
	G = g - d
	goto o
b:
	x = e + -5
	y = e + -4
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = 4
	A = x + z
	n = y + z
	B = *(*int32)(unsafe.Add(a, uint32(n)))
	C = -2139062144
	if (16843008-B|B)&C == C {
		x = A
		y = n
		goto p
	}
	D = A
	o = n
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	E = 1
	F = D + E
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if Z != 0 {
		D = F
		o = o + E
		goto q
	}
	g = F
	goto c
n:
	J = 3
	i = l0 + J
	if i&J == 0 {
		e = i
		goto b
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if W == 0 {
		g = i
		goto c
	}
	j = l0 + 4
	if j&3 == 0 {
		e = j
		goto b
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if X == 0 {
		g = j
		goto c
	}
	k = l0 + 5
	if k&3 == 0 {
		e = k
		goto b
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if Y == 0 {
		g = k
		goto c
	}
	l = l0 + 6
	if l&3 != 0 {
		g = l
		goto c
	}
	e = l
	goto b
}
func Fn1876(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, I, v, J, d, K, L, e, N, f, O, w, g, P, h, Q int32
	var x, y, z, A, i, R, j, S, k, T, l, U, n, V, B, C int32
	var D, W, o, X, p, Y, E, q, Z, aa, r, ab, ac, s, ad, t int32
	var ae, F, G, H, c int32
	u = 0
	if uint32(l2) <= uint32(l1) {
		c = u
		goto a
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	v = I + -48
	switch v {
	case 0:
		goto f
	case 1:
		goto g
	case 2:
		goto h
	case 3, 4, 5, 6, 7, 8, 9:
		goto i
	default:
		c = u
	}
a:
	m.StepsLeft = b
	return c
i:
	ac = v & 255
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if 2 < uint32(s) {
		goto j
	}
	ad = s + 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(ad)
	*(*uint8)(unsafe.Add(a, uint32(l0+s)+1)) = uint8(ac)
j:
	t = l1 + 1
	if uint32(l2) <= uint32(t) {
		G = l2
		goto b
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	F = (ae + -48) & 255
	if uint32(F) <= 9 {
		goto k
	}
	H = t
l:
	c = H
	goto a
m:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	k = S + -48
	switch k {
	case 0, 1, 2, 3, 4:
		goto n
	case 5:
		goto o
	case 6, 7, 8, 9:
		goto p
	default:
		c = j
		goto a
	}
c:
	m.StepsLeft = b
	return l2
h:
	A = 2
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if uint32(A) < uint32(i) {
		goto q
	}
	R = i + 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(R)
	*(*uint8)(unsafe.Add(a, uint32(l0+i)+1)) = uint8(A)
q:
	j = l1 + 1
	if uint32(j) < uint32(l2) {
		goto m
	}
	goto c
g:
	L = 1
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if 2 < uint32(e) {
		goto r
	}
	N = e + 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(N)
	*(*uint8)(unsafe.Add(a, uint32(l0+e)+1)) = uint8(L)
r:
	f = l1 + 1
	if uint32(l2) <= uint32(f) {
		goto c
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	w = (O + -48) & 255
	if 9 < uint32(w) {
		c = f
		goto a
	}
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if 2 < uint32(g) {
		goto s
	}
	P = g + 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(P)
	*(*uint8)(unsafe.Add(a, uint32(l0+g)+1)) = uint8(w)
s:
	h = l1 + 2
	if uint32(l2) <= uint32(h) {
		y = l2
		goto d
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	x = (Q + -48) & 255
	if uint32(x) <= 9 {
		goto t
	}
	z = h
u:
	m.StepsLeft = b
	return z
f:
	J = 0
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if 2 < uint32(d) {
		goto v
	}
	K = d + 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(K)
	*(*uint8)(unsafe.Add(a, uint32(l0+d)+1)) = uint8(J)
v:
	m.StepsLeft = b
	return l1 + 1
d:
	z = y
	goto u
t:
	m.StepsLeft = b - 1
	Fn1874(m, l0, x)
	a = m.M
	b = m.StepsLeft
	y = l1 + 3
	goto d
p:
	aa = k & 255
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if 2 < uint32(r) {
		goto w
	}
	ab = r + 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(ab)
	*(*uint8)(unsafe.Add(a, uint32(l0+r)+1)) = uint8(aa)
w:
	m.StepsLeft = b
	return l1 + 2
o:
	W = 5
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if 2 < uint32(o) {
		goto x
	}
	X = o + 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(X)
	*(*uint8)(unsafe.Add(a, uint32(l0+o)+1)) = uint8(W)
x:
	p = l1 + 2
	if uint32(l2) <= uint32(p) {
		c = l2
		goto a
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	E = (Y + -48) & 255
	if 5 < uint32(E) {
		c = p
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if 2 < uint32(q) {
		goto y
	}
	Z = q + 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(Z)
	*(*uint8)(unsafe.Add(a, uint32(l0+q)+1)) = uint8(E)
y:
	m.StepsLeft = b
	return l1 + 3
n:
	T = k & 255
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if 2 < uint32(l) {
		goto z
	}
	U = l + 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(U)
	*(*uint8)(unsafe.Add(a, uint32(l0+l)+1)) = uint8(T)
z:
	n = l1 + 2
	if uint32(l2) <= uint32(n) {
		C = l2
		goto e
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	B = (V + -48) & 255
	if uint32(B) <= 9 {
		goto A
	}
	D = n
B:
	m.StepsLeft = b
	return D
e:
	D = C
	goto B
A:
	m.StepsLeft = b - 1
	Fn1874(m, l0, B)
	a = m.M
	b = m.StepsLeft
	C = l1 + 3
	goto e
b:
	H = G
	goto l
k:
	m.StepsLeft = b - 1
	Fn1874(m, l0, F)
	a = m.M
	b = m.StepsLeft
	G = l1 + 2
	goto b
}
func Fn1937(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, d, v, w, j, k, x, l, c, y, n, h, z, A, B, o int32
	var q, r, C, p, f, D, E, g, F, G, e, H, s, t, I, J int32
	var i int32
	_, _ = x, A
	u = m.G0
	d = u - 16
	m.G0 = d
	if uint32(l1) < 2 {
		j = l0
		goto e
	}
	m.StepsLeft = b - 1
	v = Fn1929(m, l0)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	j = v
e:
	k = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = k
	m.StepsLeft = b - 1
	x = Fn1905(m, k, j, 2147483647, k, d+12)
	a = m.M
	b = m.StepsLeft
	l = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l + 1
	m.StepsLeft = b - 1
	c = Fn5415(m, l&-8+24)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l
	n = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = n
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	h = c + 16
	z = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.StepsLeft = b - 1
	A = Fn1905(m, h, j, z, n, n)
	a = m.M
	b = m.StepsLeft
	if l2 == 0 {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+12))
	o = B
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if o != 0 {
		goto g
	}
	p = 0
h:
	if p == 0 {
		goto c
	}
	f = p - h
	D = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if D&64 != 0 {
		goto d
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	if E != 1 {
		goto d
	}
	m.StepsLeft = b - 1
	g = Fn5417(m, c, f&-8+24)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = f
	G = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = G & -513
	i = g
b:
	m.G0 = d + 16
	m.StepsLeft = b
	return i
a:
	m.StepsLeft = b
	return 0
c:
	i = c
	goto b
i:
	p = r
	goto h
g:
	q = o + -1
	r = q + h
	C = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if C != 35 {
		o = q
		goto f
	}
	goto i
d:
	m.StepsLeft = b - 1
	e = Fn5415(m, f&-8+24)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = f
	s = 0
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = s
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	t = f + 1
	if t == s {
		goto j
	}
	base.MemoryCopy(m, e+16, h, t)
j:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if I&64 != 0 {
		i = e
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = J + -1
	i = e
	goto b
}
func Fn1993(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, k, z, p, A, B, f, e, d, c, g, q, r, C, D, E int32
	var F, G, H, s, I, t, u, v, J, K, L, N, O, l, P, n int32
	var Q, w, o, x, y, R, i, S, h int32
	_, _, _ = D, F, L
	j = (l1 + 3) & -4
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	z = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if z == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	p = Fn1989(m, k, k+4, j, 0)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if p != 0 {
		B = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = B + 1
		m.StepsLeft = b
		return p
	}
d:
	f = 0
	e = j + 4
	if e == f {
		h = f
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = *(*int32)(unsafe.Add(a, uint32(d)))
	g = *(*int32)(unsafe.Add(a, uint32(c)+4))
	q = g + e
	r = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(q) <= uint32(r) {
		o = c
		x = g
		y = q
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if C == -1 {
		h = f
		goto b
	}
	if g != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	D = Fn1968(m, d, c, 0)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	F = Fn1966(m, d, c, e)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = e
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	i = H
f:
	if i == 0 {
		h = f
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = S + 1
	*(*int32)(unsafe.Add(a, uint32(i))) = j
	h = i + 4
b:
	m.StepsLeft = b
	return h
a:
	m.StepsLeft = b
	return 0
c:
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = y
	R = *(*int32)(unsafe.Add(a, uint32(o)))
	i = R + x
	goto f
e:
	s = (r - g) & -4
	if uint32(s) < 5 {
		goto g
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	t = s + -4
	*(*int32)(unsafe.Add(a, uint32(I+g))) = t
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	v = 4
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	K = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	L = Fn1987(m, u, u+v, t, J+K+v)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = O
g:
	m.StepsLeft = b - 1
	l = Fn1965(m, d, e)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l
	if l == 0 {
		h = f
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = c
	n = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(d))) = n
	Q = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = Q + 1
	w = *(*int32)(unsafe.Add(a, uint32(n)+4))
	o = n
	x = w
	y = w + e
	goto c
}
func Fn2058(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, d, u, k, e, l, v, n, o, w, p, f, g, x, q, h int32
	var r, y, s, z, b, c, t, i int32
	if 127 < uint32(l3) {
		goto d
	}
	b = l3
	c = 1
a:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = t + 1
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(b)
	i = c
c:
	return base.I32_extend8_s(i)
b:
	i = 254
	goto c
d:
	if 2047 < uint32(l3) {
		goto e
	}
	j = 2
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(l2) < uint32(d+j) {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = d + 1
	u = int32(uint32(l3)>>6) | 192
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(u)
	b = l3&63 | -128
	c = j
	goto a
e:
	if 65535 < uint32(l3) {
		goto f
	}
	k = 3
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(l2) < uint32(e+k) {
		goto b
	}
	l = 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = e + l
	v = int32(uint32(l3)>>12) | 224
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(v)
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = n + l
	o = 63
	w = int32(uint32(l3)>>6)&o | 128
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(w)
	b = l3&o | -128
	c = k
	goto a
f:
	if !(uint32(l3) <= 1114111) {
		i = 255
		goto c
	}
	p = 4
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(l2) < uint32(f+p) {
		goto b
	}
	g = 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = f + g
	x = int32(uint32(l3)>>18) | 240
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(x)
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = q + g
	h = 63
	r = 128
	y = int32(uint32(l3)>>12)&h | r
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(y)
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = s + g
	z = int32(uint32(l3)>>6)&h | r
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(z)
	b = l3&h | -128
	c = p
	goto a
}
func Fn2175(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, t, o, g, c, d, h, p, i, e, q, j, k, r, b, l int32
	var s, u, f int32
	n = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if n == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = n
	i = t
e:
	*(*int32)(unsafe.Add(a, uint32(l1))) = i + 1
	e = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	q = p & 255
	if uint32(q) < 160 {
		goto f
	}
	j = 193
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = j
	if uint32(e) < 127 {
		goto h
	}
	k = 65
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = k
	r = base.I32_extend8_s(e)
	if r < -3 {
		goto j
	}
	if 62 < uint32((e+-64)&255) {
		goto a
	}
j:
	b = e - k + (q-j)*188
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = b
	if 11103 < uint32(b) {
		goto a
	}
	if 1879 < uint32(b+-8836) {
		goto k
	}
	return b + 48508
b:
	return f
d:
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	g = o + 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	c = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	d = c & 255
	if !(129 <= uint32(d)) {
		return d
	}
	if !(62 < uint32((c+95)&255)) {
		return d + 65216
	}
	h = c & 255
	if uint32(h) < 160 {
		goto c
	}
	if h == 252 {
		goto c
	}
	if h != 224 {
		f = 2097151
		goto b
	}
c:
	if uint32(g) < uint32(l2) {
		p = c
		i = g
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = d
	return 3145727
f:
	j = 129
	goto g
h:
	k = 64
	goto i
a:
	s = 2097151
	if r < 0 {
		f = s
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = u + -1
	f = s
	goto b
k:
	l = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = l
	if l != 2097151 {
		f = l
		goto b
	}
	goto a
	goto a
}
func Fn2177(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var i, j, x, k, l, n, e, f, d, o, p, g, y, h, z, c int32
	var q, r, s, t, u, v, w int32
	i = 0
	j = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if j != 0 {
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(l2)))
	k = 0
	l = x
	n = i
f:
	e = k
	f = l
	d = n
a:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	switch e {
	case 0:
		goto g
	default:
	}
	if l1 == 0 {
		goto h
	}
	g = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = g + 1
	y = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	c = d<<8 | y
	q = g
i:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if r == 0 {
		goto j
	}
	s = c + -56320
	if 1023 < uint32(s) {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	t = r<<10 + s + -56557568
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = t
	m.StepsLeft = b
	return t
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
	k = 1
	l = i
	n = j + -1
	goto f
l:
	e = 1
	d = p
	goto a
m:
	e = 0
	f = v
	goto a
b:
	m.StepsLeft = b
	return w
c:
	w = 3145727
	goto b
g:
	o = f + 1
	*(*int32)(unsafe.Add(a, uint32(l2))) = o
	p = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if uint32(o) < uint32(l3) {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = p + 1
	goto c
h:
	h = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = h + 1
	z = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	c = z<<8 + d
	q = h
	goto i
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = c
	v = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(v) < uint32(l3) {
		goto m
	}
	goto c
d:
	m.StepsLeft = b
	return 2097151
j:
	if c&-2048 != 55296 {
		w = c
		goto b
	}
	u = 56320
	if c&u != u {
		goto n
	}
	goto d
k:
	*(*int32)(unsafe.Add(a, uint32(l2))) = q
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = d + 1
	goto d
}
func Fn2289(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var g, n, b, o, h, i, e, p, j, k, q, r, s, d, t, u int32
	var v, w, x, y, z, f int32
	var A, l, B, C, D, E, F int64
	_ = r
	g = 0
	n = m.G0
	b = n - 48
	m.G0 = b
	*(*uint8)(unsafe.Add(a, uint32(b)+3)) = uint8(g)
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+64)))
	if o != 0 {
		f = g
		goto b
	}
	if l2 != 0 {
		goto e
	}
	h = 0
f:
	if l2 != 0 {
		goto g
	}
	i = b + 3
h:
	if l1 != 0 {
		e = l1
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 0
	e = b + 4
i:
	A = *(*int64)(unsafe.Add(a, uint32(l0)+12))
	l = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = l
	B = *(*int64)(unsafe.Add(a, uint32(l0)+20))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = l
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	j = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = A
	m.StepsLeft = c - 1
	k = Fn2260(m, e, l0, j, i, h, l4, 1)
	a = m.M
	c = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if e != b+4 {
		goto j
	}
	m.StepsLeft = c - 1
	r = Fn2257(m, e, 0)
	a = m.M
	c = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
j:
	d = l0 + 12
	if k == 0 {
		goto k
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	m.StepsLeft = c - 1
	Fn2290(m, d, t)
	a = m.M
	c = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = v
	C = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(d))) = D
	f = k
b:
	m.G0 = b + 48
	m.StepsLeft = c
	return f
e:
	h = l3
	goto f
g:
	i = l2
	goto h
a:
	m.StepsLeft = c
	return 0
k:
	if l4 != 12 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	if w != 0 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = x
	E = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(d))) = F
d:
	f = 0
	goto b
c:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	m.StepsLeft = c - 1
	Fn2290(m, b+24, y)
	a = m.M
	c = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn2310(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, p, c, h, q, r, s, f, d, i, j, t, u, e, v, w int32
	var x, y, z, A, B, C, k, D, E, l, F, G, H, I, J, K int32
	var L, N, O, P, Q, R, S, T, U, n, o int32
	_, _, _ = w, H, T
	g = 0
	p = m.G0
	c = p - 48
	m.G0 = c
	h = *(*int32)(unsafe.Add(a, _consts[84]))
	if h == g {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if q != 0 {
		goto c
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(l0))) = 10170688
	o = g
d:
	m.G0 = c + 48
	m.StepsLeft = b
	return o
c:
	m.StepsLeft = b - 1
	r = Fn5200(m)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l0))) = r
	f = 0
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = *(*int32)(unsafe.Add(a, _consts[84]))
	i = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if i != 0 {
		goto f
	}
	e = 0
g:
	if e == 0 {
		o = f
		goto d
	}
	v = *(*int32)(unsafe.Add(a, _consts[85]))
	m.StepsLeft = b - 1
	w = Fn3473(m, c+32, v)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, _consts[85]))
	z = *(*int32)(unsafe.Add(a, uint32(c)+32))
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = b - 1
	Fn3560(m, y, z, 8398061, 7, A)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(e)+8))
	k = C << 2
	D = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = D
	E = *(*int32)(unsafe.Add(a, _consts[87]))
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[88])))
	m.StepsLeft = b - 1
	F = Fn415(m, E, l)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(c))) = F
	H = 0
	I = *(*int32)(unsafe.Add(a, _consts[85]))
	J = *(*int32)(unsafe.Add(a, uint32(c)+32))
	K = *(*int32)(unsafe.Add(a, _consts[89]))
	L = *(*int32)(unsafe.Add(a, uint32(K)+20))
	m.StepsLeft = b - 1
	Fn3555(m, I, J, L, c)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, _consts[85]))
	P = *(*int32)(unsafe.Add(a, uint32(c)+32))
	m.StepsLeft = b - 1
	Fn3556(m, O, P, 8482488, 7, c+16)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	S = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	T = Fn5240(m, S, c+32)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if R == 3 {
		goto h
	}
	n = f
i:
	f = n
	goto e
a:
	m.StepsLeft = b
	return 0
f:
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = j
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	u = *(*int32)(unsafe.Add(a, uint32(d)+12))
	e = t + u*j
	goto g
h:
	n = l
	goto i
}
func Fn2313(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, d, q, r, s, t, i, j, u, c, v, e, w, x, h, y int32
	var z, f, A, k, l, n, o, B, C, D, g int32
	_, _ = q, s
	p = m.G0
	d = p - 16
	m.G0 = d
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 0
	switch l1 {
	default:
	case 1, 3:
		goto d
	}
	m.StepsLeft = b - 1
	s = Fn2296(m, l0, 741, d+8, l2)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
e:
	i = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if i == 0 {
		goto f
	}
	j = 0
	u = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*uint8)(unsafe.Add(a, uint32(i+u)+16)) = uint8(j)
	c = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if c == j {
		g = j
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)+12))
	e = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(e) < uint32(v) {
		goto g
	}
	g = c
a:
	m.G0 = d + 16
	m.StepsLeft = b
	return g
d:
	m.StepsLeft = b - 1
	q = Fn2300(m, 11246988, l0, 741, d+8, l2)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r == 0 {
		m.StepsLeft = b - 1
		Fn2198(m, 11246988)
		a = m.M
		b = m.StepsLeft
		goto e
	}
b:
	m.StepsLeft = b
	return 0
f:
	D = *(*int32)(unsafe.Add(a, _consts[68]))
	g = D
	goto a
g:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if w&64 != 0 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	if x != 1 {
		goto c
	}
	m.StepsLeft = b - 1
	h = Fn5417(m, c, e&-8+24)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = e
	z = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = z & -513
	g = h
	goto a
c:
	m.StepsLeft = b - 1
	f = Fn5415(m, e&-8+24)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	k = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(e) < uint32(k) {
		goto h
	}
	l = k
i:
	n = l + 1
	if n == 0 {
		goto j
	}
	o = 16
	base.MemoryCopy(m, f+o, c+o, n)
j:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if B&64 != 0 {
		g = f
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = C + -1
	g = f
	goto a
h:
	l = e
	goto i
}
func Fn2384(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var D, E, F, ad, e, f, ae, c, af, p, g, ag, G, H, q, r int32
	var I, J, ah, ai, K, h, L, i, N, aj, s, ak, t, O, al, j int32
	var am, d, an, u, k, ao, P, Q, v, w, R, S, ap, aq, T, l int32
	var U, n, V, ar, o, as, at, x, W, au, X, Y, Z, aa, ab, ac int32
	var y, z, A, B, C, av int32
	D = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	E = -3
	if uint32(E) < uint32(D+E) {
		goto k
	}
	F = 1
	m.StepsLeft = a - 1
	Fn3420(m, F, 2)
	b = m.M
	a = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto d
	}
	e = 0
	y = F
	z = e
	A = e
	B = e
	C = e
e:
	m.StepsLeft = a - 1
	Fn3421(m, y, C, B, A, z)
	b = m.M
	a = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto d
	}
	m.StepsLeft = a
	return
k:
	f = l0 + 48
	ae = 0
	c = *(*int32)(unsafe.Add(b, _consts[90]))
	af = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if af != 8 {
		t = c
		goto f
	}
	p = *(*int32)(unsafe.Add(b, uint32(f)))
	if c == 0 {
		s = p
		goto g
	}
	g = *(*int32)(unsafe.Add(b, uint32(p)+16))
	if g == c {
		s = p
		goto g
	}
	ag = int32(*(*uint8)(unsafe.Add(b, uint32(c)+16)))
	if ag&1 == 0 {
		goto l
	}
	G = *(*int32)(unsafe.Add(b, uint32(g)+268))
	if G != 0 {
		goto m
	}
	N = 0
n:
	if N == 0 {
		goto o
	}
	aj = *(*int32)(unsafe.Add(b, uint32(f)))
	s = aj
g:
	if D != 1 {
		goto p
	}
	o = 0
c:
	m.StepsLeft = a - 1
	Fn2385(m, l0, l1, s+-8, o)
	b = m.M
	a = m.StepsLeft
	as = m.ExcPending
	if as == 0 {
		m.StepsLeft = a
		return
	}
d:
	m.StepsLeft = a
	return
h:
	y = 9
	z = aa
	A = 18
	B = ab
	C = ac
	goto e
i:
	y = 3
	z = X
	A = 0
	B = Y
	C = Z
	goto e
j:
	W = 2
	if x == 0 {
		aa = j
		ab = am
		ac = W
		goto h
	}
	au = *(*int32)(unsafe.Add(b, uint32(x)+4))
	X = j
	Y = au + 16
	Z = W
	goto i
q:
	at = *(*int32)(unsafe.Add(b, _consts[91]))
	x = at
	goto j
p:
	j = l0 + 64
	am = 0
	d = *(*int32)(unsafe.Add(b, _consts[91]))
	an = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	if an != 8 {
		x = d
		goto j
	}
	u = *(*int32)(unsafe.Add(b, uint32(j)))
	if d == 0 {
		o = u
		goto c
	}
	k = *(*int32)(unsafe.Add(b, uint32(u)+16))
	if k == d {
		o = u
		goto c
	}
	ao = int32(*(*uint8)(unsafe.Add(b, uint32(d)+16)))
	if ao&1 == 0 {
		goto r
	}
	P = *(*int32)(unsafe.Add(b, uint32(k)+268))
	if P != 0 {
		goto s
	}
	V = 0
t:
	if V == 0 {
		goto q
	}
	ar = *(*int32)(unsafe.Add(b, uint32(j)))
	o = ar
	goto c
f:
	O = 1
	if t == 0 {
		aa = f
		ab = ae
		ac = O
		goto h
	}
	al = *(*int32)(unsafe.Add(b, uint32(t)+4))
	X = f
	Y = al + 16
	Z = O
	goto i
o:
	ak = *(*int32)(unsafe.Add(b, _consts[90]))
	t = ak
	goto f
a:
	N = i
	goto n
l:
	K = g
u:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	h = *(*int32)(unsafe.Add(b, uint32(K)+8))
	L = base.B2i32(h == c)
	if h == c {
		i = L
		goto a
	}
	if h != 0 {
		K = h
		goto u
	}
	i = L
	goto a
m:
	H = G + 1
	q = 0
v:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	r = H + -1
	I = 0
	J = base.B2i32(r != I)
	if r == I {
		i = J
		goto a
	}
	ah = *(*int32)(unsafe.Add(b, uint32(g)+284))
	ai = *(*int32)(unsafe.Add(b, uint32(ah+q)))
	if ai != c {
		H = r
		q = q + 4
		goto v
	}
	i = J
	goto a
b:
	V = n
	goto t
r:
	T = k
w:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	l = *(*int32)(unsafe.Add(b, uint32(T)+8))
	U = base.B2i32(l == d)
	if l == d {
		n = U
		goto b
	}
	if l != 0 {
		T = l
		goto w
	}
	n = U
	goto b
s:
	Q = P + 1
	v = 0
x:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	w = Q + -1
	R = 0
	S = base.B2i32(w != R)
	if w == R {
		n = S
		goto b
	}
	ap = *(*int32)(unsafe.Add(b, uint32(k)+284))
	aq = *(*int32)(unsafe.Add(b, uint32(ap+v)))
	if aq != d {
		Q = w
		v = v + 4
		goto x
	}
	n = S
	goto b
}
func Fn2401(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var D, E, F, ad, e, f, ae, c, af, p, g, ag, G, H, q, r int32
	var I, J, ah, ai, K, h, L, i, N, aj, s, ak, t, O, al, j int32
	var am, d, an, u, k, ao, P, Q, v, w, R, S, ap, aq, T, l int32
	var U, n, V, ar, o, as, at, x, W, au, X, Y, Z, aa, ab, ac int32
	var y, z, A, B, C, av int32
	D = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	E = -3
	if uint32(E) < uint32(D+E) {
		goto k
	}
	F = 1
	m.StepsLeft = a - 1
	Fn3420(m, F, 2)
	b = m.M
	a = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto d
	}
	e = 0
	y = F
	z = e
	A = e
	B = e
	C = e
e:
	m.StepsLeft = a - 1
	Fn3421(m, y, C, B, A, z)
	b = m.M
	a = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto d
	}
	m.StepsLeft = a
	return
k:
	f = l0 + 48
	ae = 0
	c = *(*int32)(unsafe.Add(b, _consts[92]))
	af = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if af != 8 {
		t = c
		goto f
	}
	p = *(*int32)(unsafe.Add(b, uint32(f)))
	if c == 0 {
		s = p
		goto g
	}
	g = *(*int32)(unsafe.Add(b, uint32(p)+16))
	if g == c {
		s = p
		goto g
	}
	ag = int32(*(*uint8)(unsafe.Add(b, uint32(c)+16)))
	if ag&1 == 0 {
		goto l
	}
	G = *(*int32)(unsafe.Add(b, uint32(g)+268))
	if G != 0 {
		goto m
	}
	N = 0
n:
	if N == 0 {
		goto o
	}
	aj = *(*int32)(unsafe.Add(b, uint32(f)))
	s = aj
g:
	if D != 1 {
		goto p
	}
	o = 0
c:
	m.StepsLeft = a - 1
	Fn2385(m, l0, l1, s+-8, o)
	b = m.M
	a = m.StepsLeft
	as = m.ExcPending
	if as == 0 {
		m.StepsLeft = a
		return
	}
d:
	m.StepsLeft = a
	return
h:
	y = 9
	z = aa
	A = 18
	B = ab
	C = ac
	goto e
i:
	y = 3
	z = X
	A = 0
	B = Y
	C = Z
	goto e
j:
	W = 2
	if x == 0 {
		aa = j
		ab = am
		ac = W
		goto h
	}
	au = *(*int32)(unsafe.Add(b, uint32(x)+4))
	X = j
	Y = au + 16
	Z = W
	goto i
q:
	at = *(*int32)(unsafe.Add(b, _consts[91]))
	x = at
	goto j
p:
	j = l0 + 64
	am = 0
	d = *(*int32)(unsafe.Add(b, _consts[91]))
	an = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	if an != 8 {
		x = d
		goto j
	}
	u = *(*int32)(unsafe.Add(b, uint32(j)))
	if d == 0 {
		o = u
		goto c
	}
	k = *(*int32)(unsafe.Add(b, uint32(u)+16))
	if k == d {
		o = u
		goto c
	}
	ao = int32(*(*uint8)(unsafe.Add(b, uint32(d)+16)))
	if ao&1 == 0 {
		goto r
	}
	P = *(*int32)(unsafe.Add(b, uint32(k)+268))
	if P != 0 {
		goto s
	}
	V = 0
t:
	if V == 0 {
		goto q
	}
	ar = *(*int32)(unsafe.Add(b, uint32(j)))
	o = ar
	goto c
f:
	O = 1
	if t == 0 {
		aa = f
		ab = ae
		ac = O
		goto h
	}
	al = *(*int32)(unsafe.Add(b, uint32(t)+4))
	X = f
	Y = al + 16
	Z = O
	goto i
o:
	ak = *(*int32)(unsafe.Add(b, _consts[92]))
	t = ak
	goto f
a:
	N = i
	goto n
l:
	K = g
u:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	h = *(*int32)(unsafe.Add(b, uint32(K)+8))
	L = base.B2i32(h == c)
	if h == c {
		i = L
		goto a
	}
	if h != 0 {
		K = h
		goto u
	}
	i = L
	goto a
m:
	H = G + 1
	q = 0
v:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	r = H + -1
	I = 0
	J = base.B2i32(r != I)
	if r == I {
		i = J
		goto a
	}
	ah = *(*int32)(unsafe.Add(b, uint32(g)+284))
	ai = *(*int32)(unsafe.Add(b, uint32(ah+q)))
	if ai != c {
		H = r
		q = q + 4
		goto v
	}
	i = J
	goto a
b:
	V = n
	goto t
r:
	T = k
w:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	l = *(*int32)(unsafe.Add(b, uint32(T)+8))
	U = base.B2i32(l == d)
	if l == d {
		n = U
		goto b
	}
	if l != 0 {
		T = l
		goto w
	}
	n = U
	goto b
s:
	Q = P + 1
	v = 0
x:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	w = Q + -1
	R = 0
	S = base.B2i32(w != R)
	if w == R {
		n = S
		goto b
	}
	ap = *(*int32)(unsafe.Add(b, uint32(k)+284))
	aq = *(*int32)(unsafe.Add(b, uint32(ap+v)))
	if aq != d {
		Q = w
		v = v + 4
		goto x
	}
	n = S
	goto b
}
func Fn2452(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var u, R, c, k, v, S, w, T, x, y, z, U, V, l, W, A int32
	var X, Y, Z, d, aa, B, e, ab, h, ac, i, ad, j, ae, n, f int32
	var C, D, E, F, o, G, H, I, p, J, K, af, g, L, q, r int32
	var s, t, ag, N, O, P, Q, ah, ai int32
	u = 0
	R = m.G0
	c = R - 16
	m.G0 = c
	*(*uint8)(unsafe.Add(b, uint32(c)+11)) = uint8(u)
	k = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if uint32(k) < 3 {
		goto k
	}
	v = 0
	m.StepsLeft = a - 1
	Fn3420(m, v, 2)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	w = 0
	q = 1
	r = w
	s = w
	t = v
d:
	m.StepsLeft = a - 1
	Fn3421(m, q, r, 0, s, t)
	b = m.M
	a = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
l:
	m.G0 = c + 16
	m.StepsLeft = a
	return
e:
	ah = int32(*(*uint8)(unsafe.Add(b, uint32(c)+11)))
	m.StepsLeft = a - 1
	Fn2447(m, ah, P, Q)
	b = m.M
	a = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto l
f:
	P = 0
	Q = O
	goto e
g:
	P = d + 16
	Q = N
	goto e
k:
	if k == 0 {
		O = u
		goto f
	}
	T = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	switch T + -2 {
	case 0:
		goto m
	case 1:
		x = 1
		goto h
	default:
	}
	y = 1
	z = l0 + 48
	m.StepsLeft = a - 1
	U = Fn3443(m, z, c+11, y)
	b = m.M
	a = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U != 0 {
		goto i
	}
	q = 9
	r = y
	s = 2
	t = z
	goto d
a:
	m.StepsLeft = a
	return
i:
	if k == 2 {
		goto n
	}
	O = 0
	goto f
h:
	*(*uint8)(unsafe.Add(b, uint32(c)+11)) = uint8(x)
	goto i
m:
	x = 0
	goto h
n:
	l = l0 + 64
	W = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	if W != 6 {
		goto o
	}
	A = *(*int32)(unsafe.Add(b, uint32(l)))
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = A
	d = A
p:
	if d != 0 {
		goto q
	}
	aa = *(*int32)(unsafe.Add(b, 12))
	N = aa
	goto g
j:
	q = 9
	r = 2
	s = 16
	t = l
	goto d
o:
	m.StepsLeft = a - 1
	X = Fn3453(m, l, c+12, 2)
	b = m.M
	a = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X == 0 {
		goto j
	}
	Z = *(*int32)(unsafe.Add(b, uint32(c)+12))
	d = Z
	goto p
q:
	B = *(*int32)(unsafe.Add(b, uint32(d)+12))
	e = d + 16
	if e&3 == 0 {
		f = e
		goto b
	}
	ab = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if ab != 0 {
		goto r
	}
	L = e - e
s:
	if B == L {
		N = B
		goto g
	}
	goto j
c:
	L = g - e
	goto s
b:
	C = f + -5
	D = f + -4
t:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	E = 4
	F = C + E
	o = D + E
	G = *(*int32)(unsafe.Add(b, uint32(o)))
	H = -2139062144
	if (16843008-G|G)&H == H {
		C = F
		D = o
		goto t
	}
	I = F
	p = o
u:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	J = 1
	K = I + J
	af = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	if af != 0 {
		I = K
		p = p + J
		goto u
	}
	g = K
	goto c
r:
	h = d + 17
	if h&3 == 0 {
		f = h
		goto b
	}
	ac = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if ac == 0 {
		g = h
		goto c
	}
	i = d + 18
	if i&3 == 0 {
		f = i
		goto b
	}
	ad = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if ad == 0 {
		g = i
		goto c
	}
	j = d + 19
	if j&3 == 0 {
		f = j
		goto b
	}
	ae = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if ae == 0 {
		g = j
		goto c
	}
	n = d + 20
	if n&3 != 0 {
		g = n
		goto c
	}
	f = n
	goto b
}
func Fn2521(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, D, c, f, l, n, E, o, p, q, F, g, r, s, G, H int32
	var I, J, t, u, v, h, w, K, d, L, N, O, P, Q, x, R int32
	var y, z, e, S, T, i, A, B, j, C, U int32
	_ = O
	k = 0
	D = m.G0
	c = D - 16
	m.G0 = c
	*(*uint8)(unsafe.Add(a, uint32(c)+11)) = uint8(k)
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	l = -4
	if uint32(l) < uint32(f+l) {
		goto e
	}
	n = 1
	m.StepsLeft = b - 1
	Fn3420(m, n, 3)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	o = 0
	B = n
	j = o
	C = o
f:
	m.StepsLeft = b - 1
	Fn3421(m, B, j, 0, j, C)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
g:
	m.G0 = c + 16
	m.StepsLeft = b
	return
e:
	p = l0 + 48
	q = 1
	if f == q {
		z = k
		goto b
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	switch F + -2 {
	case 0:
		goto h
	case 1:
		g = q
		goto c
	default:
	}
	r = 2
	s = l0 + 64
	m.StepsLeft = b - 1
	G = Fn3443(m, s, c+11, r)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G == 0 {
		B = 9
		j = r
		C = s
		goto f
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(c)+11)))
	t = I
	u = J
i:
	v = u & 255
	if uint32(t) < 3 {
		z = v
		goto b
	}
	h = 0
	m.StepsLeft = b - 1
	w = Fn3537(m, p, h, v, c+12, h, h)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	L = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if L == 0 {
		goto j
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	O = Fn3548(m, d, N)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	i = w
d:
	if i != 0 {
		goto k
	}
	A = 2
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = A
	goto g
a:
	m.StepsLeft = b
	return
b:
	e = 0
	m.StepsLeft = b - 1
	S = Fn3537(m, p, e, z, e, e, e)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	i = S
	goto d
c:
	*(*uint8)(unsafe.Add(a, uint32(c)+11)) = uint8(g)
	t = f
	u = g
	goto i
h:
	g = 0
	goto c
j:
	m.StepsLeft = b - 1
	Fn5096(m, d+8)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = x
	R = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if R&64 != 0 {
		goto m
	}
	y = 262
n:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = y
	i = w
	goto d
m:
	y = 6
	goto n
k:
	A = 3
	goto l
}
func Fn2600(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var L, c, t, N, h, O, i, P, u, j, Q, o, d, v, w, x int32
	var y, p, z, A, B, q, C, D, R, f, e, g, S, E, F, T int32
	var G, k, U, l, H, V, n, W, X, r, Y, Z, s, aa, ab, I int32
	var ac, ad, J, ae, K, af, ag int32
	L = m.G0
	c = L - 96
	m.G0 = c
	t = 4
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = t
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	if l3 != 0 {
		goto f
	}
	G = 1
g:
	k = 4
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = l6
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = l5
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = l4
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = G
	U = *(*int32)(unsafe.Add(a, uint32(l0)))
	l = *(*int32)(unsafe.Add(a, uint32(U)+8))
	H = *(*int32)(unsafe.Add(a, uint32(l)))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(H)+6)))
	if V&k == 0 {
		s = H
		goto d
	}
	m.StepsLeft = b - 1
	n = Fn5399(m)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto c
	}
	X = *(*int32)(unsafe.Add(a, uint32(l)))
	base.MemoryCopy(m, n, X, int32(152))
	r = *(*int32)(unsafe.Add(a, uint32(n)+8))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(r)+4)))
	if Y&64 != 0 {
		s = n
		goto d
	}
	Z = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = Z + 1
	s = n
d:
	aa = *(*int32)(unsafe.Add(a, uint32(l)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(l)+8))
	I = 0
	m.StepsLeft = b - 1
	Fn4818(m, s, aa, ab, I, 6, c, I)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto c
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(c)+41)))
	if ad == 0 {
		goto e
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)+32))
	ae = *(*int32)(unsafe.Add(a, uint32(J)))
	K = ae + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = K
	if K != 0 {
		goto e
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)+32))
	m.StepsLeft = b - 1
	Fn5416(m, af)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto c
	}
e:
	m.G0 = c + 96
	m.StepsLeft = b
	return
f:
	if l3&3 == 0 {
		d = l3
		goto a
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l3))))
	if N != 0 {
		goto h
	}
	e = l3 - l3
i:
	m.StepsLeft = b - 1
	g = Fn5415(m, e&-8+24)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = e
	E = 0
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = E
	*(*int64)(unsafe.Add(a, uint32(g))) = 94489280513
	F = g + 16
	if e == E {
		goto j
	}
	base.MemoryCopy(m, F, l3, e)
j:
	T = 0
	*(*uint8)(unsafe.Add(a, uint32(F+e))) = uint8(T)
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = g
	G = 262
	goto g
b:
	e = f - l3
	goto i
a:
	v = d + -5
	w = d + -4
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = 4
	y = v + x
	p = w + x
	z = *(*int32)(unsafe.Add(a, uint32(p)))
	A = -2139062144
	if (16843008-z|z)&A == A {
		v = y
		w = p
		goto k
	}
	B = y
	q = p
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	C = 1
	D = B + C
	R = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if R != 0 {
		B = D
		q = q + C
		goto l
	}
	f = D
	goto b
h:
	h = l3 + 1
	if h&3 == 0 {
		d = h
		goto a
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if O == 0 {
		f = h
		goto b
	}
	i = l3 + 2
	if i&3 == 0 {
		d = i
		goto a
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if P == 0 {
		f = i
		goto b
	}
	u = 3
	j = l3 + u
	if j&u == 0 {
		d = j
		goto a
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if Q == 0 {
		f = j
		goto b
	}
	o = l3 + 4
	if o&3 != 0 {
		f = o
		goto b
	}
	d = o
	goto a
c:
	m.StepsLeft = b
	return
}
func Fn2613(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, c, z, l, A, d, n, B, e, C, D, E, F, G, o, p int32
	var q, r, f, s, H, t, u, I, J, g, h, i, j, K, L, k int32
	var v, N, O, P, Q, w, x int32
	y = m.G0
	c = y - 16
	m.G0 = c
	z = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if z == 2 {
		goto e
	}
	l = 2
	m.StepsLeft = b - 1
	Fn3420(m, l, l)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	d = 0
	g = d
	h = 1
	i = d
	j = d
b:
	m.StepsLeft = b - 1
	Fn3421(m, h, g, 0, i, j)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
f:
	m.G0 = c + 16
	m.StepsLeft = b
	return
c:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = k
	if k != 0 {
		goto g
	}
	v = 0
	m.StepsLeft = b - 1
	N = Fn2933(m, s, 3, v, v)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	w = N
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	if w != 0 {
		goto i
	}
	x = 0
j:
	*(*int32)(unsafe.Add(a, uint32(l1))) = x
	goto f
k:
	L = *(*int32)(unsafe.Add(a, uint32(c)+12))
	k = L
	goto c
e:
	n = l0 + 48
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if B != 9 {
		goto l
	}
	e = *(*int32)(unsafe.Add(a, uint32(n)))
	C = *(*int32)(unsafe.Add(a, uint32(e)+12))
	D = *(*int32)(unsafe.Add(a, _consts[93]))
	if C == D {
		goto d
	}
	E = *(*int32)(unsafe.Add(a, uint32(e)+12))
	F = *(*int32)(unsafe.Add(a, _consts[94]))
	if E == F {
		goto d
	}
	m.StepsLeft = b - 1
	Fn3432(m, 1, 8493292, 0)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
l:
	o = 1
	p = *(*int32)(unsafe.Add(a, _consts[69]))
	if p != 0 {
		goto m
	}
	q = 9
n:
	if p != 0 {
		goto o
	}
	r = 14
p:
	g = o
	h = q
	i = r
	j = n
	goto b
a:
	m.StepsLeft = b
	return
d:
	f = l0 + 64
	s = *(*int32)(unsafe.Add(a, uint32(e)+16))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if H != 4 {
		goto q
	}
	t = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = t
	k = t
	goto c
m:
	q = o
	goto n
o:
	r = 0
	goto p
q:
	u = 2
	m.StepsLeft = b - 1
	I = Fn3446(m, f, c+12, u)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I != 0 {
		goto k
	}
	g = u
	h = 9
	i = 0
	j = f
	goto b
g:
	m.StepsLeft = b - 1
	P = Fn2933(m, s, 3, 2, c+8)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	w = P
	goto h
i:
	x = -1
	goto j
}
func Fn2614(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, c, x, l, y, d, n, z, e, A, B, C, D, E, o, p int32
	var q, r, f, F, G, s, t, H, I, g, h, i, j, J, K, k int32
	var L, u, N, v int32
	w = m.G0
	c = w - 16
	m.G0 = c
	x = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if x == 2 {
		goto f
	}
	l = 2
	m.StepsLeft = b - 1
	Fn3420(m, l, l)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	d = 0
	g = d
	h = d
	i = 1
	j = d
b:
	m.StepsLeft = b - 1
	Fn3421(m, i, g, 0, h, j)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
c:
	m.G0 = c + 16
	m.StepsLeft = b
	return
d:
	if 0 < k {
		goto g
	}
	m.StepsLeft = b - 1
	Fn3433(m, 2, 8555974, 0)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto c
h:
	K = *(*int32)(unsafe.Add(a, uint32(c)+12))
	k = K
	goto d
f:
	n = l0 + 48
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if z != 9 {
		goto i
	}
	e = *(*int32)(unsafe.Add(a, uint32(n)))
	A = *(*int32)(unsafe.Add(a, uint32(e)+12))
	B = *(*int32)(unsafe.Add(a, _consts[93]))
	if A == B {
		goto e
	}
	C = *(*int32)(unsafe.Add(a, uint32(e)+12))
	D = *(*int32)(unsafe.Add(a, _consts[94]))
	if C == D {
		goto e
	}
	m.StepsLeft = b - 1
	Fn3432(m, 1, 8493292, 0)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
i:
	o = 1
	p = *(*int32)(unsafe.Add(a, _consts[69]))
	if p != 0 {
		goto j
	}
	q = 9
k:
	if p != 0 {
		goto l
	}
	r = 14
m:
	g = o
	h = r
	i = q
	j = n
	goto b
a:
	m.StepsLeft = b
	return
e:
	f = l0 + 64
	F = *(*int32)(unsafe.Add(a, uint32(e)+16))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if G != 4 {
		goto n
	}
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = s
	k = s
	goto d
j:
	q = o
	goto k
l:
	r = 0
	goto m
n:
	t = 2
	m.StepsLeft = b - 1
	H = Fn3446(m, f, c+12, t)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H != 0 {
		goto h
	}
	g = t
	h = 0
	i = 9
	j = f
	goto b
g:
	m.StepsLeft = b - 1
	u = Fn2933(m, F, 5, k, 0)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	if 0 < u {
		goto o
	}
	v = -1
p:
	*(*int32)(unsafe.Add(a, uint32(l1))) = v
	goto c
o:
	v = u
	goto p
}
func Fn2615(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, c, A, l, B, d, n, C, e, D, E, F, G, H, o, p int32
	var q, r, f, s, I, t, u, J, K, g, h, i, j, L, N, k int32
	var v, O, P, w, Q, R, x, y int32
	z = m.G0
	c = z - 16
	m.G0 = c
	A = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if A == 2 {
		goto e
	}
	l = 2
	m.StepsLeft = b - 1
	Fn3420(m, l, l)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	d = 0
	g = d
	h = 1
	i = d
	j = d
b:
	m.StepsLeft = b - 1
	Fn3421(m, h, g, 0, i, j)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
f:
	m.G0 = c + 16
	m.StepsLeft = b
	return
c:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = k
	if k != 0 {
		goto g
	}
	v = 0
	m.StepsLeft = b - 1
	O = Fn2933(m, s, 2, v, v)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	x = O
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	if x != 0 {
		goto i
	}
	y = 0
j:
	*(*int32)(unsafe.Add(a, uint32(l1))) = y
	goto f
k:
	N = *(*int32)(unsafe.Add(a, uint32(c)+12))
	k = N
	goto c
e:
	n = l0 + 48
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if C != 9 {
		goto l
	}
	e = *(*int32)(unsafe.Add(a, uint32(n)))
	D = *(*int32)(unsafe.Add(a, uint32(e)+12))
	E = *(*int32)(unsafe.Add(a, _consts[93]))
	if D == E {
		goto d
	}
	F = *(*int32)(unsafe.Add(a, uint32(e)+12))
	G = *(*int32)(unsafe.Add(a, _consts[94]))
	if F == G {
		goto d
	}
	m.StepsLeft = b - 1
	Fn3432(m, 1, 8493292, 0)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
l:
	o = 1
	p = *(*int32)(unsafe.Add(a, _consts[69]))
	if p != 0 {
		goto m
	}
	q = 9
n:
	if p != 0 {
		goto o
	}
	r = 14
p:
	g = o
	h = q
	i = r
	j = n
	goto b
a:
	m.StepsLeft = b
	return
d:
	f = l0 + 64
	s = *(*int32)(unsafe.Add(a, uint32(e)+16))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if I != 4 {
		goto q
	}
	t = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = t
	k = t
	goto c
m:
	q = o
	goto n
o:
	r = 0
	goto p
q:
	u = 2
	m.StepsLeft = b - 1
	J = Fn3446(m, f, c+12, u)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J != 0 {
		goto k
	}
	g = u
	h = 9
	i = 0
	j = f
	goto b
g:
	w = 2
	m.StepsLeft = b - 1
	Q = Fn2933(m, s, w, w, c+8)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	x = Q
	goto h
i:
	y = -1
	goto j
}
func Fn2636(m *base.Module, l0 int32, l1 int32) {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var cu, c, at, cv, au, cw, T, U, cx, av, aw, cy, cz, ax, ay, az int32
	var aA, cA, aB, aC, aD, k, aE, aF, cB, V, aG, aH, cC, aI, aJ, cD int32
	var i, f, aK, W, aL, cE, aM, B, s, aN, cF, X, aO, aP, aQ, C int32
	var cG, aR, aS, Y, aT, cH, aU, D, t, aV, cI, Z, aW, aX, aY, E int32
	var cJ, aZ, a0, aa, a1, cK, a2, F, u, a3, cL, ab, a4, a5, a6, G int32
	var cM, a7, a8, ac, a9, cN, ba, H, v, bb, cO, ad, bc, bd, be, cP int32
	var bf, cQ, bg, h, j, ae, l, bh, bi, bj, af, bk, bl, bm, ag, cR int32
	var bn, bo, bp, bq, br, bs, bt, bu, bv, bw, bx, by, bz, bA, I, J int32
	var ah, ai, bB, aj, bC, bD, bE, n, o, K, q, bF, ak, bG, bH, bI int32
	var bJ, bK, bL, e, cS, bM, cT, bN, cU, bO, cV, bP, cW, bQ, cX, bR int32
	var cY, bS, cZ, c0, bT, bU, bV, g, bW, al, bX, c1, bY, L, w, bZ int32
	var c2, am, b0, b1, b2, N, c3, b3, b4, an, b5, c4, b6, O, x, b7 int32
	var c5, ao, b8, b9, ca, P, c6, cb, cc, ap, cd, c7, ce, Q, y, cf int32
	var c8, aq, cg, ch, ci, R, c9, cj, ck, ar, cl, da, cm, S, z, cn int32
	var db, as, co, cp, cq, dc, b, p, r, A, dd, cr, cs, de int32
	var ct int64
	_, _, _, _, _, _, _, _ = cF, cI, cL, cO, c2, c5, c8, db
	cu = m.G0
	c = cu - 32
	m.G0 = c
	at = 1
	cv = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if cv == at {
		goto m
	}
	au = 1
	m.StepsLeft = d - 1
	Fn3420(m, au, au)
	a = m.M
	d = m.StepsLeft
	cw = m.ExcPending
	if cw != 0 {
		goto c
	}
	T = 0
	ax = T
	ay = at
	az = T
	aA = T
n:
	m.StepsLeft = d - 1
	Fn3421(m, ay, az, 0, ax, aA)
	a = m.M
	d = m.StepsLeft
	cA = m.ExcPending
	if cA != 0 {
		goto c
	}
e:
	m.G0 = c + 32
	m.StepsLeft = d
	return
h:
	ct = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = ct
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ct
	aC = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(aC)
	aD = *(*int32)(unsafe.Add(a, uint32(aB)))
	k = aD + 16
	aE = 58
	m.StepsLeft = d - 1
	aF = Fn7212(m, k, aE)
	a = m.M
	d = m.StepsLeft
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	if cB == aE {
		goto o
	}
	V = aC
p:
	if V == 0 {
		goto q
	}
	aJ = 2
r:
	cD = m.G0
	i = cD - 16
	switch aJ + -1 {
	case 0:
		goto s
	case 1:
		goto t
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[77])) = 5
	p = -1
b:
	if 0 < p {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto e
m:
	U = l0 + 48
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if cx != 6 {
		goto v
	}
	aB = U
	goto h
c:
	m.StepsLeft = d
	return
v:
	av = c + 28
	aw = 1
	m.StepsLeft = d - 1
	cy = Fn3453(m, U, av, aw)
	a = m.M
	d = m.StepsLeft
	cz = m.ExcPending
	if cz != 0 {
		goto c
	}
	if cy != 0 {
		aB = av
		goto h
	}
	ax = 4
	ay = 9
	az = aw
	aA = U
	goto n
w:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto e
q:
	aG = 46
	m.StepsLeft = d - 1
	aH = Fn7212(m, k, aG)
	a = m.M
	d = m.StepsLeft
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
	if cC == aG {
		goto x
	}
	aI = 0
y:
	if aI == 0 {
		goto w
	}
	aJ = 1
	goto r
o:
	V = aF
	goto p
x:
	aI = aH
	goto y
u:
	if V != 0 {
		goto z
	}
	r = 4
A:
	m.StepsLeft = d - 1
	A = Fn5415(m, r&16+24)
	a = m.M
	d = m.StepsLeft
	dd = m.ExcPending
	if dd != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = r
	cr = 0
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = cr
	*(*int64)(unsafe.Add(a, uint32(A))) = 94489280513
	cs = A + 16
	if r == cr {
		goto B
	}
	base.MemoryCopy(m, cs, c, r)
B:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = A
	de = 0
	*(*uint8)(unsafe.Add(a, uint32(cs+r))) = uint8(de)
	goto e
a:
	p = b
	goto b
t:
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if bf != 58 {
		bg = k
		goto i
	}
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	if cQ == 58 {
		goto C
	}
	p = 0
	goto b
s:
	f = 0
	aK = int32(*(*int8)(unsafe.Add(a, uint32(k))))
	W = aK + -48
	if 9 < uint32(W) {
		b = f
		goto a
	}
	aL = int32(*(*int8)(unsafe.Add(a, uint32(k)+1)))
	if uint32(aL+-48) <= 9 {
		goto D
	}
	aP = W
	aQ = 1
E:
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(aP)
	C = k + aQ
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if cG != 46 {
		b = f
		goto a
	}
	aR = C + 1
	aS = int32(*(*int8)(unsafe.Add(a, uint32(aR))))
	Y = aS + -48
	if 9 < uint32(Y) {
		b = f
		goto a
	}
	aT = int32(*(*int8)(unsafe.Add(a, uint32(C)+2)))
	if uint32(aT+-48) <= 9 {
		goto F
	}
	aX = 1
	aY = Y
G:
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(aY)
	E = aR + aX
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if cJ != 46 {
		b = f
		goto a
	}
	aZ = E + 1
	a0 = int32(*(*int8)(unsafe.Add(a, uint32(aZ))))
	aa = a0 + -48
	if 9 < uint32(aa) {
		b = f
		goto a
	}
	a1 = int32(*(*int8)(unsafe.Add(a, uint32(E)+2)))
	if uint32(a1+-48) <= 9 {
		goto H
	}
	a5 = 1
	a6 = aa
I:
	*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(a6)
	G = aZ + a5
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if cM != 46 {
		b = f
		goto a
	}
	a7 = G + 1
	a8 = int32(*(*int8)(unsafe.Add(a, uint32(a7))))
	ac = a8 + -48
	if 9 < uint32(ac) {
		b = f
		goto a
	}
	a9 = int32(*(*int8)(unsafe.Add(a, uint32(G)+2)))
	if 9 < uint32(a9+-48) {
		bd = ac
		be = 1
		goto J
	}
	if a8 == 48 {
		b = f
		goto a
	}
	cN = int32(*(*int8)(unsafe.Add(a, uint32(G)+3)))
	ba = -48
	H = cN + ba
	v = 10
	bb = ac*v + a9 + ba
	cO = base.B2i32(uint32(H) < uint32(v))
	if uint32(H) < uint32(v) {
		goto K
	}
	ad = bb
L:
	if 255 < uint32(ad) {
		b = f
		goto a
	}
	if uint32(H) < uint32(v) {
		goto M
	}
	bc = 2
N:
	bd = ad
	be = bc
J:
	*(*uint8)(unsafe.Add(a, uint32(c)+3)) = uint8(bd)
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(a7+be))))
	p = base.B2i32(cP == 0)
	goto b
D:
	if aK == 48 {
		b = f
		goto a
	}
	cE = int32(*(*int8)(unsafe.Add(a, uint32(k)+2)))
	aM = -48
	B = cE + aM
	s = 10
	aN = W*s + aL + aM
	cF = base.B2i32(uint32(B) < uint32(s))
	if uint32(B) < uint32(s) {
		goto O
	}
	X = aN
P:
	if 255 < uint32(X) {
		b = f
		goto a
	}
	if uint32(B) < uint32(s) {
		goto Q
	}
	aO = 2
R:
	aP = X
	aQ = aO
	goto E
O:
	X = B + aN*s
	goto P
Q:
	aO = 3
	goto R
F:
	if aS == 48 {
		b = f
		goto a
	}
	cH = int32(*(*int8)(unsafe.Add(a, uint32(C)+3)))
	aU = -48
	D = cH + aU
	t = 10
	aV = Y*t + aT + aU
	cI = base.B2i32(uint32(D) < uint32(t))
	if uint32(D) < uint32(t) {
		goto S
	}
	Z = aV
T:
	if 255 < uint32(Z) {
		b = f
		goto a
	}
	if uint32(D) < uint32(t) {
		goto U
	}
	aW = 2
V:
	aX = aW
	aY = Z
	goto G
S:
	Z = D + aV*t
	goto T
U:
	aW = 3
	goto V
H:
	if a0 == 48 {
		b = f
		goto a
	}
	cK = int32(*(*int8)(unsafe.Add(a, uint32(E)+3)))
	a2 = -48
	F = cK + a2
	u = 10
	a3 = aa*u + a1 + a2
	cL = base.B2i32(uint32(F) < uint32(u))
	if uint32(F) < uint32(u) {
		goto W
	}
	ab = a3
X:
	if 255 < uint32(ab) {
		b = f
		goto a
	}
	if uint32(F) < uint32(u) {
		goto Y
	}
	a4 = 2
Z:
	a5 = a4
	a6 = ab
	goto I
W:
	ab = F + a3*u
	goto X
Y:
	a4 = 3
	goto Z
K:
	ad = H + bb*v
	goto L
M:
	bc = 3
	goto N
i:
	h = 0
	j = bg
	ae = bf
	l = -1
aa:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if ae&255 != 58 {
		goto ab
	}
	if l < 0 {
		goto ac
	}
ab:
	bh = base.I32_extend8_s(ae)
	bi = bh + -48
	if uint32(bi) < 10 {
		af = bi
		goto ad
	}
	bj = bh | 32
	if 5 < uint32(bj+-97) {
		goto j
	}
	af = bj + -87
ad:
	bk = int32(*(*int8)(unsafe.Add(a, uint32(j)+1)))
	bl = bk + -48
	if uint32(bl) < 10 {
		bp = bl
		goto k
	}
	bm = bk | 32
	if uint32(bm+-97) <= 5 {
		goto ae
	}
	I = af
	J = 1
f:
	*(*uint16)(unsafe.Add(a, uint32(i|h&7<<1))) = uint16(I)
	ah = j + J
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	if ai != 0 {
		goto af
	}
	bB = 1
	if -1 < l {
		n = h
		o = j
		K = bB
		q = l
		goto d
	}
	if h == 7 {
		n = h
		o = j
		K = bB
		q = l
		goto d
	}
	p = 0
	goto b
C:
	bg = aD + 17
	goto i
ag:
	g = 0
	bW = int32(*(*int8)(unsafe.Add(a, uint32(o))))
	al = bW + -48
	if 9 < uint32(al) {
		b = g
		goto a
	}
	bX = int32(*(*int8)(unsafe.Add(a, uint32(o)+1)))
	if uint32(bX+-48) <= 9 {
		goto ah
	}
	b1 = al
	b2 = 1
ai:
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(b1)
	N = o + b2
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if c3 != 46 {
		b = g
		goto a
	}
	b3 = N + 1
	b4 = int32(*(*int8)(unsafe.Add(a, uint32(b3))))
	an = b4 + -48
	if 9 < uint32(an) {
		b = g
		goto a
	}
	b5 = int32(*(*int8)(unsafe.Add(a, uint32(N)+2)))
	if uint32(b5+-48) <= 9 {
		goto aj
	}
	b9 = 1
	ca = an
ak:
	*(*uint8)(unsafe.Add(a, uint32(c)+13)) = uint8(ca)
	P = b3 + b9
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if c6 != 46 {
		b = g
		goto a
	}
	cb = P + 1
	cc = int32(*(*int8)(unsafe.Add(a, uint32(cb))))
	ap = cc + -48
	if 9 < uint32(ap) {
		b = g
		goto a
	}
	cd = int32(*(*int8)(unsafe.Add(a, uint32(P)+2)))
	if uint32(cd+-48) <= 9 {
		goto al
	}
	ch = 1
	ci = ap
am:
	*(*uint8)(unsafe.Add(a, uint32(c)+14)) = uint8(ci)
	R = cb + ch
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if c9 != 46 {
		b = g
		goto a
	}
	cj = R + 1
	ck = int32(*(*int8)(unsafe.Add(a, uint32(cj))))
	ar = ck + -48
	if 9 < uint32(ar) {
		b = g
		goto a
	}
	cl = int32(*(*int8)(unsafe.Add(a, uint32(R)+2)))
	if 9 < uint32(cl+-48) {
		cp = ar
		cq = 1
		goto an
	}
	if ck == 48 {
		b = g
		goto a
	}
	da = int32(*(*int8)(unsafe.Add(a, uint32(R)+3)))
	cm = -48
	S = da + cm
	z = 10
	cn = ar*z + cl + cm
	db = base.B2i32(uint32(S) < uint32(z))
	if uint32(S) < uint32(z) {
		goto ao
	}
	as = cn
ap:
	if 255 < uint32(as) {
		b = g
		goto a
	}
	if uint32(S) < uint32(z) {
		goto aq
	}
	co = 2
ar:
	cp = as
	cq = co
an:
	*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(cp)
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(cj+cq))))
	b = base.B2i32(dc == 0)
	goto a
l:
	h = h + 1
	j = bU
	ae = bT
	l = bV
	goto aa
as:
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+1)))
	bT = c0
	bU = ah + 1
	bV = l
	goto l
d:
	if q < 0 {
		goto g
	}
	bF = 1
	ak = i + q<<(uint(bF)%32)
	bG = (n-q)<<(uint(bF)%32) + 2
	if bG == 0 {
		goto at
	}
	base.MemoryCopy(m, ak-n<<1+14, ak, bG)
at:
	if 6 < n {
		goto g
	}
	bH = 7 - n
	bI = 1
	if bI < bH {
		goto au
	}
	bJ = bI
av:
	bK = bJ << 1
	if bK == 0 {
		goto g
	}
	base.MemoryFill(m, ak, int32(0), bK)
g:
	bL = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	e = 8
	cS = bL<<(uint(e)%32) | int32(uint32(bL)>>(uint(e)%32))
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(cS)
	bM = int32(*(*uint16)(unsafe.Add(a, uint32(i)+2)))
	cT = bM<<(uint(e)%32) | int32(uint32(bM)>>(uint(e)%32))
	*(*uint16)(unsafe.Add(a, uint32(c)+2)) = uint16(cT)
	bN = int32(*(*uint16)(unsafe.Add(a, uint32(i)+4)))
	cU = bN<<(uint(e)%32) | int32(uint32(bN)>>(uint(e)%32))
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(cU)
	bO = int32(*(*uint16)(unsafe.Add(a, uint32(i)+6)))
	cV = bO<<(uint(e)%32) | int32(uint32(bO)>>(uint(e)%32))
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(cV)
	bP = int32(*(*uint16)(unsafe.Add(a, uint32(i)+8)))
	cW = bP<<(uint(e)%32) | int32(uint32(bP)>>(uint(e)%32))
	*(*uint16)(unsafe.Add(a, uint32(c)+8)) = uint16(cW)
	bQ = int32(*(*uint16)(unsafe.Add(a, uint32(i)+10)))
	cX = bQ<<(uint(e)%32) | int32(uint32(bQ)>>(uint(e)%32))
	*(*uint16)(unsafe.Add(a, uint32(c)+10)) = uint16(cX)
	bR = int32(*(*uint16)(unsafe.Add(a, uint32(i)+12)))
	cY = bR<<(uint(e)%32) | int32(uint32(bR)>>(uint(e)%32))
	*(*uint16)(unsafe.Add(a, uint32(c)+12)) = uint16(cY)
	bS = int32(*(*uint16)(unsafe.Add(a, uint32(i)+14)))
	cZ = bS<<(uint(e)%32) | int32(uint32(bS)>>(uint(e)%32))
	*(*uint16)(unsafe.Add(a, uint32(c)+14)) = uint16(cZ)
	if K == 0 {
		goto ag
	}
	p = 1
	goto b
k:
	bq = bp + af<<4
	br = int32(*(*int8)(unsafe.Add(a, uint32(j)+2)))
	bs = br + -48
	if uint32(bs) < 10 {
		bu = bs
		goto aw
	}
	bt = br | 32
	if 5 < uint32(bt+-97) {
		goto ax
	}
	bu = bt + -87
aw:
	bv = bu + bq<<4
	bw = int32(*(*int8)(unsafe.Add(a, uint32(j)+3)))
	bx = bw + -48
	if uint32(bx) < 10 {
		bz = bx
		goto ay
	}
	by = bw | 32
	if 5 < uint32(by+-97) {
		goto az
	}
	bz = by + -87
ay:
	bA = 4
	I = bz + bv<<(uint(bA)%32)
	J = bA
	goto f
ae:
	bp = bm + -87
	goto k
j:
	p = 0
	goto b
ac:
	ag = 1
	cR = 0
	*(*uint16)(unsafe.Add(a, uint32(i|h&7<<(uint(ag)%32)))) = uint16(cR)
	bn = j + ag
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	if bo == 0 {
		n = h
		o = bn
		K = ag
		q = h
		goto d
	}
	if h != 7 {
		bT = bo
		bU = bn
		bV = h
		goto l
	}
	goto j
az:
	I = bv
	J = 3
	goto f
ax:
	I = bq
	J = 2
	goto f
af:
	aj = 0
	if h == 7 {
		b = aj
		goto a
	}
	if ai == 58 {
		goto as
	}
	if ai != 46 {
		b = aj
		goto a
	}
	if 5 < uint32(h) {
		goto aA
	}
	if l < 0 {
		b = aj
		goto a
	}
aA:
	bC = 0
	bD = 1
	bE = h + bD
	*(*uint16)(unsafe.Add(a, uint32(i|bE&7<<(uint(bD)%32)))) = uint16(bC)
	n = bE
	o = j
	K = bC
	q = l
	goto d
au:
	bJ = bH
	goto av
ah:
	if bW == 48 {
		b = g
		goto a
	}
	c1 = int32(*(*int8)(unsafe.Add(a, uint32(o)+2)))
	bY = -48
	L = c1 + bY
	w = 10
	bZ = al*w + bX + bY
	c2 = base.B2i32(uint32(L) < uint32(w))
	if uint32(L) < uint32(w) {
		goto aB
	}
	am = bZ
aC:
	if 255 < uint32(am) {
		b = g
		goto a
	}
	if uint32(L) < uint32(w) {
		goto aD
	}
	b0 = 2
aE:
	b1 = am
	b2 = b0
	goto ai
aB:
	am = L + bZ*w
	goto aC
aD:
	b0 = 3
	goto aE
aj:
	if b4 == 48 {
		b = g
		goto a
	}
	c4 = int32(*(*int8)(unsafe.Add(a, uint32(N)+3)))
	b6 = -48
	O = c4 + b6
	x = 10
	b7 = an*x + b5 + b6
	c5 = base.B2i32(uint32(O) < uint32(x))
	if uint32(O) < uint32(x) {
		goto aF
	}
	ao = b7
aG:
	if 255 < uint32(ao) {
		b = g
		goto a
	}
	if uint32(O) < uint32(x) {
		goto aH
	}
	b8 = 2
aI:
	b9 = b8
	ca = ao
	goto ak
aF:
	ao = O + b7*x
	goto aG
aH:
	b8 = 3
	goto aI
al:
	if cc == 48 {
		b = g
		goto a
	}
	c7 = int32(*(*int8)(unsafe.Add(a, uint32(P)+3)))
	ce = -48
	Q = c7 + ce
	y = 10
	cf = ap*y + cd + ce
	c8 = base.B2i32(uint32(Q) < uint32(y))
	if uint32(Q) < uint32(y) {
		goto aJ
	}
	aq = cf
aK:
	if 255 < uint32(aq) {
		b = g
		goto a
	}
	if uint32(Q) < uint32(y) {
		goto aL
	}
	cg = 2
aM:
	ch = cg
	ci = aq
	goto am
aJ:
	aq = Q + cf*y
	goto aK
aL:
	cg = 3
	goto aM
ao:
	as = S + cn*z
	goto ap
aq:
	co = 3
	goto ar
z:
	r = 16
	goto A
}
func Fn2667(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var N, d, w, O, x, P, o, i, Q, y, z, R, S, T, e, A int32
	var U, f, V, j, W, k, X, l, Y, p, g, B, C, D, E, q int32
	var F, G, H, r, I, J, Z, h, K, s, t, u, v, aa, ab, ac int32
	var L, n, ad, ae, af, c, ag, ah, ai, aj, ak, al, am, an, ao, ap int32
	var aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF int32
	var aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ int32
	var aR, aS, aT, aU, aV, aW, aX int64
	_, _, _, _, _ = ab, ak, aG, aM, aO
	N = m.G0
	d = N - 192
	m.G0 = d
	w = 1
	O = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if O == w {
		goto g
	}
	x = 1
	m.StepsLeft = b - 1
	Fn3420(m, x, x)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	o = 0
	s = o
	t = w
	u = o
	v = o
e:
	m.StepsLeft = b - 1
	Fn3421(m, t, s, 0, u, v)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
d:
	m.G0 = d + 192
	m.StepsLeft = b
	return
f:
	m.StepsLeft = b - 1
	ab = Fn2741(m)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	L = d + 12
	n = *(*int32)(unsafe.Add(a, uint32(d)+188))
	base.MemoryFill(m, L, int32(0), int32(40))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(n)+4)))
	if ad&64 != 0 {
		goto h
	}
	ae = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = ae + 1
h:
	*(*int32)(unsafe.Add(a, uint32(L)+20)) = n
	af = 52
	c = d + af
	ag = 8
	ah = *(*int32)(unsafe.Add(a, _consts[30]))
	*(*int32)(unsafe.Add(a, uint32(c))) = ah
	ai = *(*int32)(unsafe.Add(a, _consts[31]))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ai
	aj = *(*int32)(unsafe.Add(a, _consts[32]))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aj
	ak = 20
	al = *(*int32)(unsafe.Add(a, _consts[33]))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = al
	am = *(*int32)(unsafe.Add(a, _consts[34]))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = am
	an = *(*int32)(unsafe.Add(a, _consts[35]))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = an
	aR = *(*int64)(unsafe.Add(a, _consts[36]))
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = aR
	aS = *(*int64)(unsafe.Add(a, _consts[37]))
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = aS
	m.StepsLeft = b - 1
	Fn91(m, 11164580, 4)
	a = m.M
	b = m.StepsLeft
	aT = *(*int64)(unsafe.Add(a, _consts[38]))
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = aT
	aU = *(*int64)(unsafe.Add(a, _consts[39]))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = aU
	m.StepsLeft = b - 1
	Fn91(m, 11164616, ag)
	a = m.M
	b = m.StepsLeft
	ao = *(*int32)(unsafe.Add(a, _consts[40]))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = ao
	aV = *(*int64)(unsafe.Add(a, _consts[41]))
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = aV
	aW = *(*int64)(unsafe.Add(a, _consts[42]))
	*(*int64)(unsafe.Add(a, uint32(c)+44)) = aW
	m.StepsLeft = b - 1
	Fn312(m, 11164596)
	a = m.M
	b = m.StepsLeft
	ap = *(*int32)(unsafe.Add(a, _consts[43]))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ap
	aq = 0
	ar = *(*int32)(unsafe.Add(a, _consts[44]))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = ar
	aX = *(*int64)(unsafe.Add(a, _consts[45]))
	*(*int64)(unsafe.Add(a, uint32(c)+84)) = base.I64_rotl(aX, int64(32))
	as = *(*int32)(unsafe.Add(a, _consts[46]))
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = as
	at = *(*int32)(unsafe.Add(a, _consts[47]))
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = at
	au = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = au
	av = *(*int32)(unsafe.Add(a, _consts[49]))
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = av
	aw = *(*int32)(unsafe.Add(a, _consts[50]))
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = aw
	ax = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = ax
	ay = *(*int32)(unsafe.Add(a, _consts[52]))
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = ay
	az = *(*int32)(unsafe.Add(a, _consts[53]))
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = az
	aA = *(*int32)(unsafe.Add(a, _consts[54]))
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = aA
	aB = *(*int32)(unsafe.Add(a, _consts[55]))
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = aB
	*(*int32)(unsafe.Add(a, _consts[45])) = aq
	aC = *(*int32)(unsafe.Add(a, _consts[56]))
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = aC
	m.StepsLeft = b - 1
	aD = Fn490(m, d+12)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if aD != -1 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn483(m, d+52)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aG = Fn2735(m)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn326(m, d+12)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	aJ = *(*int32)(unsafe.Add(a, _consts[68]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = aJ
	goto d
g:
	i = l0 + 48
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if Q != 6 {
		goto j
	}
	y = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(d)+188)) = y
	e = y
k:
	if e == 0 {
		goto f
	}
	A = 16
	U = *(*int32)(unsafe.Add(a, uint32(e)+12))
	f = e + A
	if f&3 == 0 {
		g = f
		goto b
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if V != 0 {
		goto l
	}
	K = f - f
m:
	if U == K {
		goto f
	}
	s = 1
	t = 9
	u = A
	v = i
	goto e
a:
	m.StepsLeft = b
	return
j:
	z = 1
	m.StepsLeft = b - 1
	R = Fn3453(m, i, d+188, z)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R == 0 {
		s = z
		t = 9
		u = 16
		v = i
		goto e
	}
	T = *(*int32)(unsafe.Add(a, uint32(d)+188))
	e = T
	goto k
c:
	K = h - f
	goto m
b:
	B = g + -5
	C = g + -4
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = 4
	E = B + D
	q = C + D
	F = *(*int32)(unsafe.Add(a, uint32(q)))
	G = -2139062144
	if (16843008-F|F)&G == G {
		B = E
		C = q
		goto n
	}
	H = E
	r = q
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = 1
	J = H + I
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if Z != 0 {
		H = J
		r = r + I
		goto o
	}
	h = J
	goto c
l:
	j = e + 17
	if j&3 == 0 {
		g = j
		goto b
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if W == 0 {
		h = j
		goto c
	}
	k = e + 18
	if k&3 == 0 {
		g = k
		goto b
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if X == 0 {
		h = k
		goto c
	}
	l = e + 19
	if l&3 == 0 {
		g = l
		goto b
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if Y == 0 {
		h = l
		goto c
	}
	p = e + 20
	if p&3 != 0 {
		h = p
		goto c
	}
	g = p
	goto b
i:
	m.StepsLeft = b - 1
	Fn478(m)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn483(m, d+52)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aM = Fn2740(m, l1)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aO = Fn2738(m)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn326(m, d+12)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn2783(m *base.Module) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, c, k, f, d, g, l, n, o, p, q, e, r, s, t, u int32
	var v, w, x, h, y, z, A, i, B, C int32
	var D int64
	_, _ = w, B
	j = m.G0
	c = j - 16416
	m.G0 = c
	k = int32(*(*uint8)(unsafe.Add(b, _consts[95])))
	if k != 0 {
		goto g
	}
	f = 300
h:
	d = *(*int32)(unsafe.Add(b, uint32(f)+uint32(_consts[96])))
	if d < 1 {
		goto c
	}
	g = *(*int32)(unsafe.Add(b, _consts[97]))
	if g <= d {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = d
	*(*int32)(unsafe.Add(b, uint32(c))) = g
	m.StepsLeft = a - 1
	Fn6840(m, 0, 2, 8422339, c)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
d:
	m.G0 = c + 16416
	m.StepsLeft = a
	return
c:
	n = *(*int32)(unsafe.Add(b, _consts[98]))
	m.StepsLeft = a - 1
	o = Fn592(m, 0, 16384, n)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, _consts[99])) = o
	q = *(*int32)(unsafe.Add(b, _consts[100]))
	if q == 0 {
		goto d
	}
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	e = Fn2782(m, c+32, 16384)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if e == 0 {
		goto e
	}
	s = *(*int32)(unsafe.Add(b, _consts[99]))
	m.StepsLeft = a - 1
	t = Fn2934(m, s, c+32, e)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t == e {
		goto e
	}
	v = *(*int32)(unsafe.Add(b, _consts[99]))
	m.StepsLeft = a - 1
	w = Fn2946(m, v, 0)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	h = 0
	m.StepsLeft = a - 1
	Fn6840(m, h, 2, 8508239, h)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
b:
	A = *(*int32)(unsafe.Add(b, _consts[99]))
	i = 0
	m.StepsLeft = a - 1
	B = Fn2944(m, A, i, i)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto d
g:
	f = 436
	goto h
a:
	m.StepsLeft = a
	return
e:
	if d < 1 {
		goto f
	}
	D = *(*int64)(unsafe.Add(b, _consts[101]))
	if D <= base.I64_extend_i32_u(d) {
		goto f
	}
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = d
	m.StepsLeft = a - 1
	Fn6840(m, 0, 2, 8422229, c+16)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto b
f:
	if 16384 <= uint32(e) {
		goto i
	}
	goto b
	goto b
}
func Fn2835(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, c, i, o, u, d, k, p, v, j, w, x, y, e, l, q int32
	var z, r, f, A, g, B, C, D, E, F, s, G, H, I, J, K int32
	var L, N, O, P, Q, R, h, S, n, T int32
	t = m.G0
	c = t - 272
	m.G0 = c
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	o = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if o < 0 {
		goto e
	}
	u = m.G0
	d = u - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l1
	m.StepsLeft = b - 1
	k = Fn6959(m, o, d+8, 1, d+4)
	a = m.M
	b = m.StepsLeft
	if k == 0 {
		goto f
	}
	if k == 76 {
		goto g
	}
	p = k
h:
	*(*int32)(unsafe.Add(a, _consts[77])) = p
	j = -1
i:
	m.G0 = d + 16
	if j != -1 {
		f = j
		goto c
	}
	w = *(*int32)(unsafe.Add(a, _consts[77]))
	if w != 27 {
		f = j
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(i)+4))
	y = m.G0
	e = y - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = l1
	m.StepsLeft = b - 1
	l = Fn6959(m, x, e+8, 1, e+4)
	a = m.M
	b = m.StepsLeft
	if l == 0 {
		goto j
	}
	if l == 76 {
		goto k
	}
	q = l
l:
	*(*int32)(unsafe.Add(a, _consts[77])) = q
	r = -1
m:
	m.G0 = e + 16
	f = r
c:
	if -1 < f {
		goto n
	}
	A = 0
	g = *(*int32)(unsafe.Add(a, _consts[77]))
	if g == 6 {
		h = A
		goto a
	}
	if g == 27 {
		goto d
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+77)))
	if B&1 != 0 {
		s = g
		goto o
	}
	m.StepsLeft = b - 1
	C = Fn1803(m, g, c+16, 256)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(c))) = l2
	m.StepsLeft = b - 1
	Fn6840(m, 0, 8, 8433942, c)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, _consts[77]))
	s = F
o:
	if s == 8 {
		goto d
	}
	G = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+56)))
	H = G | 8
	*(*uint16)(unsafe.Add(a, uint32(l0)+56)) = uint16(H)
d:
	h = f
a:
	S = int32(*(*uint8)(unsafe.Add(a, _consts[102])))
	if S != 1 {
		goto p
	}
	n = 0
	m.StepsLeft = b - 1
	Fn2447(m, n, n, n)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto b
	}
p:
	m.G0 = c + 272
	m.StepsLeft = b
	return h
e:
	K = *(*int32)(unsafe.Add(a, uint32(i)))
	m.StepsLeft = b - 1
	L = Fn7172(m, l1, 1, l2, K)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(i)))
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+56)))
	R = int32(uint32(P)>>4)&1<<3&8 | Q&65527
	*(*uint16)(unsafe.Add(a, uint32(l0)+56)) = uint16(R)
	h = L
	goto a
f:
	v = *(*int32)(unsafe.Add(a, uint32(d)+4))
	j = v
	goto i
g:
	p = 8
	goto h
j:
	z = *(*int32)(unsafe.Add(a, uint32(e)+4))
	r = z
	goto m
k:
	q = 8
	goto l
n:
	if f != 0 {
		h = f
		goto a
	}
	I = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+56)))
	J = I | 8
	*(*uint16)(unsafe.Add(a, uint32(l0)+56)) = uint16(J)
	h = 0
	goto a
b:
	m.StepsLeft = b
	return 0
}
func Fn2875(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var B, c, o, d, C, e, p, f, D, g, E, q, r, F, G, s int32
	var h, t, H, u, v, w, x, i, j, k, l, I, J, K, L, N int32
	var y, O, z, n, P, A, Q, R, S, T int32
	B = m.G0
	c = B - 16
	m.G0 = c
	o = 1
	d = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if uint32(o) < uint32(d) {
		goto e
	}
	m.StepsLeft = a - 1
	Fn3420(m, 2, -1)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	e = 0
	i = e
	j = 1
	k = e
	l = e
c:
	m.StepsLeft = a - 1
	Fn3421(m, j, i, 0, l, k)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return
f:
	J = *(*int32)(unsafe.Add(b, uint32(s)))
	K = *(*int32)(unsafe.Add(b, uint32(p)))
	L = *(*int32)(unsafe.Add(b, _consts[93]))
	N = *(*int32)(unsafe.Add(b, _consts[94]))
	m.StepsLeft = a - 1
	y = Fn4846(m, K, 8488655, L, N)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if y == 0 {
		goto b
	}
	z = 0
	m.StepsLeft = a - 1
	n = Fn2939(m, y, z, z, c+8)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if n != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	goto b
e:
	p = l0 + 48
	f = 9
	D = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if D == f {
		goto h
	}
	i = o
	j = f
	k = p
	l = 14
	goto c
a:
	m.StepsLeft = a
	return
h:
	g = l0 + 64
	E = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	if E == 6 {
		s = g
		goto d
	}
	q = c + 12
	r = 2
	m.StepsLeft = a - 1
	F = Fn3453(m, g, q, r)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F != 0 {
		s = q
		goto d
	}
	v = r
	w = f
	x = 4
i:
	i = v
	j = w
	k = g
	l = x
	goto c
d:
	h = d + -2
	t = 0
	H = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+27)))
	if H&8 == t {
		goto f
	}
	if h != 0 {
		goto j
	}
	u = 2
k:
	v = u
	w = 11
	x = t
	goto i
j:
	u = d
	goto k
g:
	if h != 0 {
		goto l
	}
	A = 0
m:
	m.StepsLeft = a - 1
	Q = Fn1118(m, n, J+16, h, A, 0, l1)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn5416(m, n)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if Q != -3 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn3413(m)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto b
l:
	A = l0 + 80
	goto m
}
func Fn2905(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var ae, c, A, af, B, ag, s, t, ah, C, ai, aj, ak, d, al, e int32
	var am, l, an, n, ao, o, ap, u, f, D, E, F, G, v, H, I int32
	var J, w, K, L, aq, i, N, O, P, Q, R, ar, as, at, au, av int32
	var aw, p, ax, q, ay, S, r, az, x, g, T, U, V, W, y, X int32
	var Y, Z, z, aa, ab, aA, j, h, k, aB, ac, ad, aC int32
	ae = m.G0
	c = ae - 4096
	m.G0 = c
	A = 1
	af = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if af == A {
		goto h
	}
	B = 1
	m.StepsLeft = a - 1
	Fn3420(m, B, B)
	b = m.M
	a = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	s = 0
	O = s
	P = s
	Q = A
	R = s
i:
	m.StepsLeft = a - 1
	Fn3421(m, Q, O, 0, P, R)
	b = m.M
	a = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
f:
	m.G0 = c + 4096
	m.StepsLeft = a
	return
g:
	m.StepsLeft = a - 1
	as = Fn269(m, d+16, c)
	b = m.M
	a = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if as == 0 {
		goto j
	}
	m.StepsLeft = a - 1
	au = Fn2813(m, c)
	b = m.M
	a = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if au == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	goto f
h:
	t = l0 + 48
	ah = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if ah != 6 {
		goto l
	}
	C = *(*int32)(unsafe.Add(b, uint32(t)))
	*(*int32)(unsafe.Add(b, uint32(c))) = C
	d = C
m:
	if d == 0 {
		goto g
	}
	al = *(*int32)(unsafe.Add(b, uint32(d)+12))
	e = d + 16
	if e&3 == 0 {
		f = e
		goto b
	}
	am = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if am != 0 {
		goto n
	}
	N = e - e
o:
	if al == N {
		goto g
	}
p:
	O = 1
	P = 16
	Q = 9
	R = t
	goto i
a:
	m.StepsLeft = a
	return
l:
	m.StepsLeft = a - 1
	ai = Fn3453(m, t, c, 1)
	b = m.M
	a = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai == 0 {
		goto p
	}
	ak = *(*int32)(unsafe.Add(b, uint32(c)))
	d = ak
	goto m
c:
	N = i - e
	goto o
b:
	D = f + -5
	E = f + -4
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	F = 4
	G = D + F
	v = E + F
	H = *(*int32)(unsafe.Add(b, uint32(v)))
	I = -2139062144
	if (16843008-H|H)&I == I {
		D = G
		E = v
		goto q
	}
	J = G
	w = v
r:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	K = 1
	L = J + K
	aq = int32(*(*uint8)(unsafe.Add(b, uint32(w))))
	if aq != 0 {
		J = L
		w = w + K
		goto r
	}
	i = L
	goto c
n:
	l = d + 17
	if l&3 == 0 {
		f = l
		goto b
	}
	an = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	if an == 0 {
		i = l
		goto c
	}
	n = d + 18
	if n&3 == 0 {
		f = n
		goto b
	}
	ao = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	if ao == 0 {
		i = n
		goto c
	}
	o = d + 19
	if o&3 == 0 {
		f = o
		goto b
	}
	ap = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	if ap == 0 {
		i = o
		goto c
	}
	u = d + 20
	if u&3 != 0 {
		i = u
		goto c
	}
	f = u
	goto b
j:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	goto f
k:
	if c&3 == 0 {
		g = c
		goto d
	}
	aw = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if aw != 0 {
		goto s
	}
	h = c - c
t:
	m.StepsLeft = a - 1
	k = Fn5415(m, h&-8+24)
	b = m.M
	a = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(k)+12)) = h
	ac = 0
	*(*int32)(unsafe.Add(b, uint32(k)+8)) = ac
	*(*int64)(unsafe.Add(b, uint32(k))) = 94489280513
	ad = k + 16
	if h == ac {
		goto u
	}
	base.MemoryCopy(m, ad, c, h)
u:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(b, uint32(l1))) = k
	aC = 0
	*(*uint8)(unsafe.Add(b, uint32(ad+h))) = uint8(aC)
	goto f
e:
	h = j - c
	goto t
d:
	T = g + -5
	U = g + -4
v:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	V = 4
	W = T + V
	y = U + V
	X = *(*int32)(unsafe.Add(b, uint32(y)))
	Y = -2139062144
	if (16843008-X|X)&Y == Y {
		T = W
		U = y
		goto v
	}
	Z = W
	z = y
w:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aa = 1
	ab = Z + aa
	aA = int32(*(*uint8)(unsafe.Add(b, uint32(z))))
	if aA != 0 {
		Z = ab
		z = z + aa
		goto w
	}
	j = ab
	goto e
s:
	p = c + 1
	if p&3 == 0 {
		g = p
		goto d
	}
	ax = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	if ax == 0 {
		j = p
		goto e
	}
	q = c + 2
	if q&3 == 0 {
		g = q
		goto d
	}
	ay = int32(*(*uint8)(unsafe.Add(b, uint32(q))))
	if ay == 0 {
		j = q
		goto e
	}
	S = 3
	r = c + S
	if r&S == 0 {
		g = r
		goto d
	}
	az = int32(*(*uint8)(unsafe.Add(b, uint32(r))))
	if az == 0 {
		j = r
		goto e
	}
	x = c + 4
	if x&3 != 0 {
		j = x
		goto e
	}
	g = x
	goto d
}
func Fn2985(m *base.Module, l0 int32, l1 int32) {
	f := m.StepsLeft
	a := m.M
	var aq, cI, cJ, cD, c6, cK, b9, cL, cM, c7, c8, c9, da, b, cN, ar int32
	var i, g, cE, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE int32
	var aF, aG, aH, aI, aJ, aK, aL, ca, j, k, cb, l, cc, n, o, p int32
	var q, r, s, t, u, v, w, aM, x, y, cd, z, ce, A, cf, B int32
	var C, D, E, F, G, H, I, J, K, L, aN, cg, cO, aO, aP, ch int32
	var aQ, aR, ci, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4 int32
	var d, cj, a5, ck, a6, cl, a7, cm, a8, a9, ba, bb, bc, bd, be, bf int32
	var bg, bh, cn, cF, cP, cQ, cR, cS, cT, db, cU, cV, cW, cX, cY, dc int32
	var dd, de, df, dg, c, cZ, bi, N, h, cG, bj, bk, bl, bm, bn, bo int32
	var bp, bq, br, bs, bt, bu, bv, bw, bx, by, bz, bA, bB, bC, co, O int32
	var P, cp, Q, cq, R, S, T, U, V, W, X, Y, Z, aa, bD, ab int32
	var ac, cr, ad, cs, ae, ct, af, ag, ah, ai, aj, ak, al, am, an, ao int32
	var ap, bE, cu, c0, bF, bG, cv, bH, bI, cw, bJ, bK, bL, bM, bN, bO int32
	var bP, bQ, bR, bS, bT, bU, bV, e, cx, bW, cy, bX, cz, bY, cA, bZ int32
	var b0, b1, b2, b3, b4, b5, b6, b7, b8, cB, cH, c1, c2, c3, c4, c5 int32
	var dh, di, cC, dj, dk, dl, dm, dn, do, dp, dq, dr, ds, dt, du, dv int32
	var dw, dx, dy, dz, dA int32
	aq = l1 + 24
	cI = *(*int32)(unsafe.Add(a, uint32(l1)))
	cJ = 63
	cD = cI & cJ
	c6 = 128
	*(*uint8)(unsafe.Add(a, uint32(aq+cD))) = uint8(c6)
	cK = cD + 1
	b9 = cD ^ cJ
	if uint32(b9) <= 7 {
		cL = 0
		if b9 == cL {
		} else {
			base.MemoryFill(m, aq+cK, int32(0), b9)
		}
		cM = 64
		c7 = *(*int32)(unsafe.Add(a, uint32(l1)+20))
		c8 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
		c9 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		da = *(*int32)(unsafe.Add(a, uint32(l1)+8))
		b = aq
		cN = cM
		ar = c7
		i = c8
		g = c9
		cE = da
		for {
			f--
			if f < 0 {
				f = base.StepsOut(m, f)
			}
			as = *(*int32)(unsafe.Add(a, uint32(b)))
			*(*int32)(unsafe.Add(a, uint32(l1)+88)) = as
			at = 4
			au = *(*int32)(unsafe.Add(a, uint32(b+at)))
			*(*int32)(unsafe.Add(a, uint32(l1)+92)) = au
			av = *(*int32)(unsafe.Add(a, uint32(b+8)))
			*(*int32)(unsafe.Add(a, uint32(l1)+96)) = av
			aw = 12
			ax = *(*int32)(unsafe.Add(a, uint32(b+aw)))
			*(*int32)(unsafe.Add(a, uint32(l1)+100)) = ax
			ay = 16
			az = *(*int32)(unsafe.Add(a, uint32(b+ay)))
			*(*int32)(unsafe.Add(a, uint32(l1)+104)) = az
			aA = 20
			aB = *(*int32)(unsafe.Add(a, uint32(b+aA)))
			*(*int32)(unsafe.Add(a, uint32(l1)+108)) = aB
			aC = *(*int32)(unsafe.Add(a, uint32(b+24)))
			*(*int32)(unsafe.Add(a, uint32(l1)+112)) = aC
			aD = *(*int32)(unsafe.Add(a, uint32(b+28)))
			*(*int32)(unsafe.Add(a, uint32(l1)+116)) = aD
			aE = *(*int32)(unsafe.Add(a, uint32(b+32)))
			*(*int32)(unsafe.Add(a, uint32(l1)+120)) = aE
			aF = *(*int32)(unsafe.Add(a, uint32(b+36)))
			*(*int32)(unsafe.Add(a, uint32(l1)+124)) = aF
			aG = *(*int32)(unsafe.Add(a, uint32(b+40)))
			*(*int32)(unsafe.Add(a, uint32(l1)+128)) = aG
			aH = *(*int32)(unsafe.Add(a, uint32(b+44)))
			*(*int32)(unsafe.Add(a, uint32(l1)+132)) = aH
			aI = *(*int32)(unsafe.Add(a, uint32(b+48)))
			*(*int32)(unsafe.Add(a, uint32(l1)+136)) = aI
			aJ = *(*int32)(unsafe.Add(a, uint32(b+52)))
			*(*int32)(unsafe.Add(a, uint32(l1)+140)) = aJ
			aK = *(*int32)(unsafe.Add(a, uint32(b+56)))
			*(*int32)(unsafe.Add(a, uint32(l1)+144)) = aK
			aL = *(*int32)(unsafe.Add(a, uint32(b+60)))
			*(*int32)(unsafe.Add(a, uint32(l1)+148)) = aL
			ca = 7
			j = base.I32_rotl(as+(cE+(g&(ar^i)^ar))+-680876936, ca) + g
			k = base.I32_rotl(ar+au+(j&(g^i)^i)+-389564586, aw) + j
			cb = 17
			l = base.I32_rotl(i+av+(k&(j^g)^g)+606105819, cb) + k
			cc = 22
			n = base.I32_rotl(g+ax+(l&(k^j)^j)+-1044525330, cc) + l
			o = base.I32_rotl(j+az+(n&(l^k)^k)+-176418897, ca) + n
			p = base.I32_rotl(k+aB+(o&(n^l)^l)+1200080426, aw) + o
			q = base.I32_rotl(aC+l+(p&(o^n)^n)+-1473231341, cb) + p
			r = base.I32_rotl(n+aD+(q&(p^o)^o)+-45705983, cc) + q
			s = base.I32_rotl(o+aE+(r&(q^p)^p)+1770035416, ca) + r
			t = base.I32_rotl(p+aF+(s&(r^q)^q)+-1958414417, aw) + s
			u = base.I32_rotl(aG+q+(t&(s^r)^r)+-42063, cb) + t
			v = base.I32_rotl(r+aH+(u&(t^s)^s)+-1990404162, cc) + u
			w = base.I32_rotl(aI+s+(v&(u^t)^t)+1804603682, ca) + v
			aM = base.I32_rotl(aJ+t+(w&(v^u)^u)+-40341101, aw) + w
			x = base.I32_rotl(aK+u+(aM&(w^v)^v)+-1502002290, cb) + aM
			y = base.I32_rotl(aL+v+(x&(aM^w)^w)+1236535329, cc) + x
			cd = 5
			z = base.I32_rotl(au+w+((y^x)&aM^x)+-165796510, cd) + y
			ce = 9
			A = base.I32_rotl(aC+aM+((z^y)&x^y)+-1069501632, ce) + z
			cf = 14
			B = base.I32_rotl(aH+x+((A^z)&y^z)+643717713, cf) + A
			C = base.I32_rotl(as+y+((B^A)&z^A)+-373897302, aA) + B
			D = base.I32_rotl(aB+z+((C^B)&A^B)+-701558691, cd) + C
			E = base.I32_rotl(aG+A+((D^C)&B^C)+38016083, ce) + D
			F = base.I32_rotl(aL+B+((E^D)&C^D)+-660478335, cf) + E
			G = base.I32_rotl(az+C+((F^E)&D^E)+-405537848, aA) + F
			H = base.I32_rotl(aF+D+((G^F)&E^F)+568446438, cd) + G
			I = base.I32_rotl(aK+E+((H^G)&F^G)+-1019803690, ce) + H
			J = base.I32_rotl(ax+F+((I^H)&G^H)+-187363961, cf) + I
			K = base.I32_rotl(aE+G+((J^I)&H^I)+1163531501, aA) + J
			L = base.I32_rotl(aJ+H+((K^J)&I^J)+-1444681467, cd) + K
			aN = base.I32_rotl(av+I+((L^K)&J^K)+-51403784, ce) + L
			cg = base.I32_rotl(aD+J+((aN^L)&K^L)+1735328473, cf) + aN
			cO = cg ^ aN
			aO = base.I32_rotl(aI+K+(cO&L^aN)+-1926607734, aA) + cg
			aP = base.I32_rotl(aB+L+(cO^aO)+-378558, at) + aO
			ch = 11
			aQ = base.I32_rotl(aE+aN+(aO^cg^aP)+-2022574463, ch) + aP
			aR = base.I32_rotl(aH+cg+(aP^aO^aQ)+1839030562, ay) + aQ
			ci = 23
			aS = base.I32_rotl(aK+aO+(aQ^aP^aR)+-35309556, ci) + aR
			aT = base.I32_rotl(au+aP+(aR^aQ^aS)+-1530992060, at) + aS
			aU = base.I32_rotl(az+aQ+(aS^aR^aT)+1272893353, ch) + aT
			aV = base.I32_rotl(aD+aR+(aT^aS^aU)+-155497632, ay) + aU
			aW = base.I32_rotl(aG+aS+(aU^aT^aV)+-1094730640, ci) + aV
			aX = base.I32_rotl(aJ+aT+(aV^aU^aW)+681279174, at) + aW
			aY = base.I32_rotl(as+aU+(aW^aV^aX)+-358537222, ch) + aX
			aZ = base.I32_rotl(ax+aV+(aX^aW^aY)+-722521979, ay) + aY
			a0 = base.I32_rotl(aC+aW+(aY^aX^aZ)+76029189, ci) + aZ
			a1 = base.I32_rotl(aF+aX+(aZ^aY^a0)+-640364487, at) + a0
			a2 = base.I32_rotl(aI+aY+(a0^aZ^a1)+-421815835, ch) + a1
			a3 = base.I32_rotl(aL+aZ+(a1^a0^a2)+530742520, ay) + a2
			a4 = base.I32_rotl(av+a0+(a2^a1^a3)+-995338651, ci) + a3
			d = -1
			cj = 6
			a5 = base.I32_rotl(as+a1+(a4|(a2^d)^a3)+-198630844, cj) + a4
			ck = 10
			a6 = base.I32_rotl(aD+a2+(a5|(a3^d)^a4)+1126891415, ck) + a5
			cl = 15
			a7 = base.I32_rotl(aK+a3+(a6|(a4^d)^a5)+-1416354905, cl) + a6
			cm = 21
			a8 = base.I32_rotl(aB+a4+(a7|(a5^d)^a6)+-57434055, cm) + a7
			a9 = base.I32_rotl(aI+a5+(a8|(a6^d)^a7)+1700485571, cj) + a8
			ba = base.I32_rotl(ax+a6+(a9|(a7^d)^a8)+-1894986606, ck) + a9
			bb = base.I32_rotl(aG+a7+(ba|(a8^d)^a9)+-1051523, cl) + ba
			bc = base.I32_rotl(au+a8+(bb|(a9^d)^ba)+-2054922799, cm) + bb
			bd = base.I32_rotl(aE+a9+(bc|(ba^d)^bb)+1873313359, cj) + bc
			be = base.I32_rotl(aL+ba+(bd|(bb^d)^bc)+-30611744, ck) + bd
			bf = base.I32_rotl(aC+bb+(be|(bc^d)^bd)+-1560198380, cl) + be
			bg = base.I32_rotl(aJ+bc+(bf|(bd^d)^be)+1309151649, cm) + bf
			bh = base.I32_rotl(az+bd+(bg|(be^d)^bf)+-145523070, cj) + bg
			cn = base.I32_rotl(aH+be+(bh|(bf^d)^bg)+-1120210379, ck) + bh
			cF = base.I32_rotl(av+bf+(cn|(bg^d)^bh)+718787259, cl) + cn
			cP = cF + g + base.I32_rotl(aF+bg+(cF|(bh^d)^cn)+-343485551, cm)
			cQ = cF + i
			cR = cn + ar
			cS = bh + cE
			cT = cN + -64
			if cT != 0 {
				b = b + 64
				cN = cT
				ar = cR
				i = cQ
				g = cP
				cE = cS
				continue
			}
			break
			break
		}
		*(*int32)(unsafe.Add(a, uint32(l1)+20)) = cR
		*(*int32)(unsafe.Add(a, uint32(l1)+16)) = cQ
		*(*int32)(unsafe.Add(a, uint32(l1)+12)) = cP
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = cS
		db = *(*int32)(unsafe.Add(a, uint32(l1)))
		cU = db
		cV = cM
		cW = cL
	} else {
		cU = cI
		cV = b9
		cW = cK
	}
	cX = cV + -8
	if cX == 0 {
	} else {
		base.MemoryFill(m, aq+cW, int32(0), cX)
	}
	cY = cU << 3
	*(*int32)(unsafe.Add(a, uint32(l1)+80)) = cY
	*(*int32)(unsafe.Add(a, uint32(l1))) = cY
	dc = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = dc
	dd = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	de = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	df = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	dg = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = aq
	cZ = 64
	bi = dd
	N = de
	h = df
	cG = dg
	for {
		f--
		if f < 0 {
			f = base.StepsOut(m, f)
		}
		bj = *(*int32)(unsafe.Add(a, uint32(c)))
		*(*int32)(unsafe.Add(a, uint32(l1)+88)) = bj
		bk = 4
		bl = *(*int32)(unsafe.Add(a, uint32(c+bk)))
		*(*int32)(unsafe.Add(a, uint32(l1)+92)) = bl
		bm = *(*int32)(unsafe.Add(a, uint32(c+8)))
		*(*int32)(unsafe.Add(a, uint32(l1)+96)) = bm
		bn = 12
		bo = *(*int32)(unsafe.Add(a, uint32(c+bn)))
		*(*int32)(unsafe.Add(a, uint32(l1)+100)) = bo
		bp = 16
		bq = *(*int32)(unsafe.Add(a, uint32(c+bp)))
		*(*int32)(unsafe.Add(a, uint32(l1)+104)) = bq
		br = 20
		bs = *(*int32)(unsafe.Add(a, uint32(c+br)))
		*(*int32)(unsafe.Add(a, uint32(l1)+108)) = bs
		bt = *(*int32)(unsafe.Add(a, uint32(c+24)))
		*(*int32)(unsafe.Add(a, uint32(l1)+112)) = bt
		bu = *(*int32)(unsafe.Add(a, uint32(c+28)))
		*(*int32)(unsafe.Add(a, uint32(l1)+116)) = bu
		bv = *(*int32)(unsafe.Add(a, uint32(c+32)))
		*(*int32)(unsafe.Add(a, uint32(l1)+120)) = bv
		bw = *(*int32)(unsafe.Add(a, uint32(c+36)))
		*(*int32)(unsafe.Add(a, uint32(l1)+124)) = bw
		bx = *(*int32)(unsafe.Add(a, uint32(c+40)))
		*(*int32)(unsafe.Add(a, uint32(l1)+128)) = bx
		by = *(*int32)(unsafe.Add(a, uint32(c+44)))
		*(*int32)(unsafe.Add(a, uint32(l1)+132)) = by
		bz = *(*int32)(unsafe.Add(a, uint32(c+48)))
		*(*int32)(unsafe.Add(a, uint32(l1)+136)) = bz
		bA = *(*int32)(unsafe.Add(a, uint32(c+52)))
		*(*int32)(unsafe.Add(a, uint32(l1)+140)) = bA
		bB = *(*int32)(unsafe.Add(a, uint32(c+56)))
		*(*int32)(unsafe.Add(a, uint32(l1)+144)) = bB
		bC = *(*int32)(unsafe.Add(a, uint32(c+60)))
		*(*int32)(unsafe.Add(a, uint32(l1)+148)) = bC
		co = 7
		O = base.I32_rotl(bj+(cG+(h&(bi^N)^bi))+-680876936, co) + h
		P = base.I32_rotl(bi+bl+(O&(h^N)^N)+-389564586, bn) + O
		cp = 17
		Q = base.I32_rotl(N+bm+(P&(O^h)^h)+606105819, cp) + P
		cq = 22
		R = base.I32_rotl(h+bo+(Q&(P^O)^O)+-1044525330, cq) + Q
		S = base.I32_rotl(O+bq+(R&(Q^P)^P)+-176418897, co) + R
		T = base.I32_rotl(P+bs+(S&(R^Q)^Q)+1200080426, bn) + S
		U = base.I32_rotl(bt+Q+(T&(S^R)^R)+-1473231341, cp) + T
		V = base.I32_rotl(R+bu+(U&(T^S)^S)+-45705983, cq) + U
		W = base.I32_rotl(S+bv+(V&(U^T)^T)+1770035416, co) + V
		X = base.I32_rotl(T+bw+(W&(V^U)^U)+-1958414417, bn) + W
		Y = base.I32_rotl(bx+U+(X&(W^V)^V)+-42063, cp) + X
		Z = base.I32_rotl(V+by+(Y&(X^W)^W)+-1990404162, cq) + Y
		aa = base.I32_rotl(bz+W+(Z&(Y^X)^X)+1804603682, co) + Z
		bD = base.I32_rotl(bA+X+(aa&(Z^Y)^Y)+-40341101, bn) + aa
		ab = base.I32_rotl(bB+Y+(bD&(aa^Z)^Z)+-1502002290, cp) + bD
		ac = base.I32_rotl(bC+Z+(ab&(bD^aa)^aa)+1236535329, cq) + ab
		cr = 5
		ad = base.I32_rotl(bl+aa+((ac^ab)&bD^ab)+-165796510, cr) + ac
		cs = 9
		ae = base.I32_rotl(bt+bD+((ad^ac)&ab^ac)+-1069501632, cs) + ad
		ct = 14
		af = base.I32_rotl(by+ab+((ae^ad)&ac^ad)+643717713, ct) + ae
		ag = base.I32_rotl(bj+ac+((af^ae)&ad^ae)+-373897302, br) + af
		ah = base.I32_rotl(bs+ad+((ag^af)&ae^af)+-701558691, cr) + ag
		ai = base.I32_rotl(bx+ae+((ah^ag)&af^ag)+38016083, cs) + ah
		aj = base.I32_rotl(bC+af+((ai^ah)&ag^ah)+-660478335, ct) + ai
		ak = base.I32_rotl(bq+ag+((aj^ai)&ah^ai)+-405537848, br) + aj
		al = base.I32_rotl(bw+ah+((ak^aj)&ai^aj)+568446438, cr) + ak
		am = base.I32_rotl(bB+ai+((al^ak)&aj^ak)+-1019803690, cs) + al
		an = base.I32_rotl(bo+aj+((am^al)&ak^al)+-187363961, ct) + am
		ao = base.I32_rotl(bv+ak+((an^am)&al^am)+1163531501, br) + an
		ap = base.I32_rotl(bA+al+((ao^an)&am^an)+-1444681467, cr) + ao
		bE = base.I32_rotl(bm+am+((ap^ao)&an^ao)+-51403784, cs) + ap
		cu = base.I32_rotl(bu+an+((bE^ap)&ao^ap)+1735328473, ct) + bE
		c0 = cu ^ bE
		bF = base.I32_rotl(bz+ao+(c0&ap^bE)+-1926607734, br) + cu
		bG = base.I32_rotl(bs+ap+(c0^bF)+-378558, bk) + bF
		cv = 11
		bH = base.I32_rotl(bv+bE+(bF^cu^bG)+-2022574463, cv) + bG
		bI = base.I32_rotl(by+cu+(bG^bF^bH)+1839030562, bp) + bH
		cw = 23
		bJ = base.I32_rotl(bB+bF+(bH^bG^bI)+-35309556, cw) + bI
		bK = base.I32_rotl(bl+bG+(bI^bH^bJ)+-1530992060, bk) + bJ
		bL = base.I32_rotl(bq+bH+(bJ^bI^bK)+1272893353, cv) + bK
		bM = base.I32_rotl(bu+bI+(bK^bJ^bL)+-155497632, bp) + bL
		bN = base.I32_rotl(bx+bJ+(bL^bK^bM)+-1094730640, cw) + bM
		bO = base.I32_rotl(bA+bK+(bM^bL^bN)+681279174, bk) + bN
		bP = base.I32_rotl(bj+bL+(bN^bM^bO)+-358537222, cv) + bO
		bQ = base.I32_rotl(bo+bM+(bO^bN^bP)+-722521979, bp) + bP
		bR = base.I32_rotl(bt+bN+(bP^bO^bQ)+76029189, cw) + bQ
		bS = base.I32_rotl(bw+bO+(bQ^bP^bR)+-640364487, bk) + bR
		bT = base.I32_rotl(bz+bP+(bR^bQ^bS)+-421815835, cv) + bS
		bU = base.I32_rotl(bC+bQ+(bS^bR^bT)+530742520, bp) + bT
		bV = base.I32_rotl(bm+bR+(bT^bS^bU)+-995338651, cw) + bU
		e = -1
		cx = 6
		bW = base.I32_rotl(bj+bS+(bV|(bT^e)^bU)+-198630844, cx) + bV
		cy = 10
		bX = base.I32_rotl(bu+bT+(bW|(bU^e)^bV)+1126891415, cy) + bW
		cz = 15
		bY = base.I32_rotl(bB+bU+(bX|(bV^e)^bW)+-1416354905, cz) + bX
		cA = 21
		bZ = base.I32_rotl(bs+bV+(bY|(bW^e)^bX)+-57434055, cA) + bY
		b0 = base.I32_rotl(bz+bW+(bZ|(bX^e)^bY)+1700485571, cx) + bZ
		b1 = base.I32_rotl(bo+bX+(b0|(bY^e)^bZ)+-1894986606, cy) + b0
		b2 = base.I32_rotl(bx+bY+(b1|(bZ^e)^b0)+-1051523, cz) + b1
		b3 = base.I32_rotl(bl+bZ+(b2|(b0^e)^b1)+-2054922799, cA) + b2
		b4 = base.I32_rotl(bv+b0+(b3|(b1^e)^b2)+1873313359, cx) + b3
		b5 = base.I32_rotl(bC+b1+(b4|(b2^e)^b3)+-30611744, cy) + b4
		b6 = base.I32_rotl(bt+b2+(b5|(b3^e)^b4)+-1560198380, cz) + b5
		b7 = base.I32_rotl(bA+b3+(b6|(b4^e)^b5)+1309151649, cA) + b6
		b8 = base.I32_rotl(bq+b4+(b7|(b5^e)^b6)+-145523070, cx) + b7
		cB = base.I32_rotl(by+b5+(b8|(b6^e)^b7)+-1120210379, cy) + b8
		cH = base.I32_rotl(bm+b6+(cB|(b7^e)^b8)+718787259, cz) + cB
		c1 = cH + h + base.I32_rotl(bw+b7+(cH|(b8^e)^cB)+-343485551, cA)
		c2 = cH + N
		c3 = cB + bi
		c4 = b8 + cG
		c5 = cZ + -64
		if c5 != 0 {
			c = c + 64
			cZ = c5
			bi = c3
			N = c2
			h = c1
			cG = c4
			continue
		}
		break
		break
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = c3
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = c2
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = c1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = c4
	dh = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(dh)
	di = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cC = 8
	dj = int32(uint32(di) >> (uint(cC) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(dj)
	dk = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+10)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+2)) = uint8(dk)
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+11)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+3)) = uint8(dl)
	dm = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(dm)
	dn = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	do = int32(uint32(dn) >> (uint(cC) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+5)) = uint8(do)
	dp = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+14)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+6)) = uint8(dp)
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+15)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+7)) = uint8(dq)
	dr = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(dr)
	ds = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	dt = int32(uint32(ds) >> (uint(cC) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+9)) = uint8(dt)
	du = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+18)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+10)) = uint8(du)
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+19)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+11)) = uint8(dv)
	dw = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(dw)
	dx = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	dy = int32(uint32(dx) >> (uint(cC) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+13)) = uint8(dy)
	dz = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+22)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+14)) = uint8(dz)
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+23)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+15)) = uint8(dA)
	base.MemoryFill(m, l1, int32(0), int32(152))
	m.StepsLeft = f
	return
}
func Fn3064(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var L, e, s, c, t, u, N, v, w, x, g, h, i, O, P, y int32
	var z, A, j, Q, R, d, B, C, S, D, E, F, k, l, n, T int32
	var U, G, H, I, o, V, J, f, W, X, Y, Z, aa, ab, p, ac int32
	var q, ad, r, ae, af, K, ag, ah int32
	_, _ = Z, ag
	L = m.G0
	e = L - 16
	m.G0 = e
	s = *(*int32)(unsafe.Add(a, _consts[103]))
	if s == 0 {
		goto a
	}
	if l0 == s {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	t = *(*int32)(unsafe.Add(a, _consts[89]))
	u = *(*int32)(unsafe.Add(a, uint32(t)+256))
	N = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if c != N {
		d = c
		B = t
		goto e
	}
	v = 16
	w = l1 + v
	x = u + v
	if w != x {
		goto f
	}
	j = 0
c:
	if j == 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, _consts[89]))
	R = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	d = R
	B = Q
e:
	C = *(*int32)(unsafe.Add(a, uint32(B)+260))
	S = *(*int32)(unsafe.Add(a, uint32(C)+12))
	if d != S {
		goto g
	}
	D = 16
	E = l1 + D
	F = C + D
	if E != F {
		goto h
	}
	o = 0
d:
	if o == 0 {
		goto a
	}
g:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if V == 1 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, _consts[103]))
	f = *(*int32)(unsafe.Add(a, uint32(J)+176))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if W&128 != 0 {
		goto i
	}
	if f == 0 {
		p = J
		goto j
	}
	m.StepsLeft = b - 1
	Fn5251(m, f)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn5411(m, f)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	Z = 344
	aa = *(*int32)(unsafe.Add(a, _consts[103]))
	*(*int32)(unsafe.Add(a, uint32(aa)+176)) = 0
	ab = *(*int32)(unsafe.Add(a, _consts[103]))
	p = ab
j:
	ac = *(*int32)(unsafe.Add(a, uint32(p)+16))
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = ac & -8388609
	*(*int32)(unsafe.Add(a, _consts[103])) = 0
a:
	m.G0 = e + 16
	m.StepsLeft = b
	return
f:
	g = w
	h = x
	i = c
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if i == 0 {
		goto l
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	y = 1
	z = int32(*(*uint8)(unsafe.Add(a, uint32(P)+uint32(_consts[61]))))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(O)+uint32(_consts[61]))))
	if z == A {
		g = g + y
		h = h + y
		i = i + -1
		goto k
	}
	j = z - A
	goto c
l:
	j = base.B2i32(uint32(c) < uint32(c)) - base.B2i32(uint32(c) < uint32(c))
	goto c
h:
	k = E
	l = F
	n = d
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if n == 0 {
		goto n
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	G = 1
	H = int32(*(*uint8)(unsafe.Add(a, uint32(U)+uint32(_consts[61]))))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(T)+uint32(_consts[61]))))
	if H == I {
		k = k + G
		l = l + G
		n = n + -1
		goto m
	}
	o = H - I
	goto d
n:
	o = base.B2i32(uint32(d) < uint32(d)) - base.B2i32(uint32(d) < uint32(d))
	goto d
i:
	if f != 0 {
		K = f
		goto o
	}
	m.StepsLeft = b - 1
	q = Fn5393(m)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	r = 0
	m.StepsLeft = b - 1
	Fn5199(m, q, r, r, r)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	af = *(*int32)(unsafe.Add(a, _consts[103]))
	*(*int32)(unsafe.Add(a, uint32(af)+176)) = q
	K = q
o:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(e))) = l0
	m.StepsLeft = b - 1
	ag = Fn5225(m, K, l1, e)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah == 0 {
		goto a
	}
b:
	m.StepsLeft = b
	return
}
func Fn3113(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, f, v, h, w, x, y, n, i, j, z, A, g, o, B, p int32
	var C, D, q, c, d, r, E, s, e, F, G, H, I, J, K, L int32
	var t, N, O, u, P, Q, R, S, k int32
	l = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if l != 0 {
		k = l
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	v = *(*int32)(unsafe.Add(a, uint32(f)+20))
	m.StepsLeft = b - 1
	h = Fn5201(m, v)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = h
	x = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if x == 0 {
		k = h
		goto a
	}
	m.StepsLeft = b - 1
	Fn5206(m, h)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	n = 0
	i = n
	j = n
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if z <= j {
		goto d
	}
	A = *(*int32)(unsafe.Add(a, uint32(f)+180))
	g = *(*int32)(unsafe.Add(a, uint32(A+i)))
	if g == 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(g)))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0+o)+8)))
	if B != 0 {
		q = o
		goto f
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	C = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = C | 32
	D = *(*int32)(unsafe.Add(a, uint32(g)))
	q = D
f:
	c = *(*int32)(unsafe.Add(a, uint32(g)+8))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	r = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = r + 1
	E = *(*int32)(unsafe.Add(a, uint32(d)+16))
	s = r * 24
	e = E + s
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 12
	*(*int32)(unsafe.Add(a, uint32(e))) = l0 + q
	F = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if F&64 != 0 {
		goto g
	}
	G = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = G & -17
	H = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if H&64 != 0 {
		goto h
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = I + 1
h:
	J = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if J == 0 {
		K = *(*int32)(unsafe.Add(a, uint32(c)+12))
		m.StepsLeft = b - 1
		L = Fn5286(m, c+16, K)
		a = m.M
		b = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = L
	}
g:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = c
	t = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = t
	N = *(*int32)(unsafe.Add(a, uint32(d)+16))
	O = *(*int32)(unsafe.Add(a, uint32(d)+12))
	u = (t | O) << 2
	P = *(*int32)(unsafe.Add(a, uint32(N+u)))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(Q+u))) = s
	R = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = R + 1
e:
	i = i + 4
	j = j + 1
	goto c
a:
	m.StepsLeft = b
	return k
b:
	m.StepsLeft = b
	return 0
d:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	k = S
	goto a
}
func Fn3124(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, B, c, C, D, E, F, f, d, G, t, u, H, I, l, J int32
	var K, L, v, N, g, O, w, P, Q, x, y, n, h, o, p, q int32
	var i, z, j, k, R, r, S, T, e, A int32
	_ = D
	s = 0
	B = m.G0
	c = B - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = s
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if C != 0 {
		goto f
	}
	if l2 != 0 {
		e = s
		goto a
	}
	m.StepsLeft = b - 1
	D = Fn4906(m, l1, c+12, c+8, c+4)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)+8))
	f = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	d = Fn5415(m, f&-8+24)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = f
	t = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = t
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	u = d + 16
	if f == t {
		goto g
	}
	base.MemoryCopy(m, u, F, f)
g:
	H = 0
	*(*uint8)(unsafe.Add(a, uint32(u+f))) = uint8(H)
	I = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	l = Fn3119(m, I, d, 1)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if K&64 != 0 {
		goto e
	}
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	v = L + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = v
	if v != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn5416(m, d)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto b
	}
e:
	g = -1
	if 4294967293 < uint32(l+g) {
		e = g
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(l)+4))
	w = O & 4
	P = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if Q == 42 {
		goto h
	}
	if w == 0 {
		e = g
		goto a
	}
	x = 17
	y = *(*int32)(unsafe.Add(a, uint32(l)+8))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(y+x))))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l1+x))))
	if h == 0 {
		j = n
		k = h
		goto d
	}
	if h != n&255 {
		j = n
		k = h
		goto d
	}
	A = 18
	o = l1 + A
	p = y + A
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if i == 0 {
		j = q
		k = i
		goto d
	}
	z = 1
	if i == q&255 {
		o = o + z
		p = p + z
		goto i
	}
	j = q
	k = i
d:
	if k-j&255 == 0 {
		goto c
	}
	e = g
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return e
c:
	e = 0
	goto a
f:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	r = Fn3119(m, R, l1, 1)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	switch r + 1 {
	case 0:
		e = r
		goto a
	case 1:
		goto c
	default:
	}
	T = *(*int32)(unsafe.Add(a, uint32(r)+4))
	e = T&1 + -1
	goto a
b:
	m.StepsLeft = b
	return 0
h:
	if w != 0 {
		e = g
		goto a
	}
	goto c
	goto c
}
func Fn3172(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, h, k, i, d, l, n, o, p, q, r, s, t, u, v, f int32
	var w, x, y, g, z, A, B, C, D, E, F, G, H, I, J, K int32
	var e, L, N, c int32
	j = m.G0
	h = j - 16
	m.G0 = h
	switch l1 {
	default:
	case 1:
		goto f
	case 2:
		goto g
	case 3, 4, 5:
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	i = *(*int32)(unsafe.Add(a, uint32(k)+80))
	if i == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	d = m.T0[i].(func(*base.Module, int32, int32) int32)(m, l0, h+12)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	if d == 0 {
		c = d
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if n != 0 {
		c = d
		goto a
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if o&64 != 0 {
		c = d
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = p + 1
	c = d
a:
	m.G0 = h + 16
	m.StepsLeft = b
	return c
c:
	c = 0
	goto a
g:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(C) < 1073741824 {
		goto e
	}
	m.StepsLeft = b - 1
	D = Fn108(m, l0)
	a = m.M
	b = m.StepsLeft
	E = int32(*(*uint8)(unsafe.Add(a, uint32(D)+40)))
	if E&8 == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	F = Fn3116(m, l0)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	e = F
h:
	if e == 0 {
		goto c
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if L&64 != 0 {
		c = e
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = N + 1
	c = e
	goto a
f:
	m.StepsLeft = b - 1
	g = Fn3116(m, l0)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	if g == 0 {
		goto c
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if A&64 != 0 {
		c = g
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = B + 1
	c = g
	goto a
d:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	r = *(*int32)(unsafe.Add(a, uint32(q)+276))
	if r == 0 {
		goto i
	}
	m.StepsLeft = b - 1
	s = Fn338(m, l0)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t == 0 {
		c = s
		goto a
	}
b:
	m.StepsLeft = b
	return 0
i:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	v = *(*int32)(unsafe.Add(a, uint32(u)+56))
	m.StepsLeft = b - 1
	f = m.T0[v].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	if f == 0 {
		goto c
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if x&64 != 0 {
		c = f
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = y + 1
	c = f
	goto a
e:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	I = *(*int32)(unsafe.Add(a, uint32(H)+56))
	m.StepsLeft = b - 1
	J = m.T0[I].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	e = J
	goto h
}
func Fn3281(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, c, i, d, l, n, o, p, q, r, s, t, u, v, w, x int32
	var y, g, z, A, B, j, C, h, D, E, F, e, G int32
	var f int64
	k = m.G0
	c = k - 32
	m.G0 = c
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 1 < uint32(i) {
		goto d
	}
	d = *(*int32)(unsafe.Add(a, _consts[104]))
	if d != 0 {
		goto e
	}
	l = 0
	n = *(*int32)(unsafe.Add(a, _consts[105]))
	m.StepsLeft = b - 1
	Fn5351(m, n, 8444616, l)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	Fn3420(m, 0, 1)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	e = 0
	m.StepsLeft = b - 1
	Fn3421(m, 1, e, e, e, e)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto b
e:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(d)+48)))
	if p&4 == 0 {
		goto f
	}
	q = 0
	r = *(*int32)(unsafe.Add(a, _consts[105]))
	m.StepsLeft = b - 1
	Fn5351(m, r, 8444577, q)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return
f:
	t = 0
	u = *(*int32)(unsafe.Add(a, _consts[106]))
	if u == t {
		goto g
	}
	v = 0
	w = *(*int32)(unsafe.Add(a, _consts[105]))
	m.StepsLeft = b - 1
	Fn5351(m, w, 8397675, v)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto b
g:
	y = *(*int32)(unsafe.Add(a, uint32(d)+184))
	g = 0
	*(*int32)(unsafe.Add(a, uint32(y)+32)) = g
	z = *(*int32)(unsafe.Add(a, _consts[107]))
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = z
	A = *(*int32)(unsafe.Add(a, uint32(d)+104))
	*(*int32)(unsafe.Add(a, uint32(d)+104)) = g
	B = *(*int32)(unsafe.Add(a, _consts[72]))
	*(*int32)(unsafe.Add(a, uint32(d)+180)) = B
	f = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = f
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(c))) = A
	if i == g {
		goto h
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = j
	C = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = C
	h = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = h
	if j&65280 == 0 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = D + 1
c:
	m.StepsLeft = b - 1
	Fn3275(m, c)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 1
	goto c
}
func Fn3282(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, c, h, n, o, p, q, r, d, s, t, u, v, w, x, i int32
	var j, y, z, k, A, g, B, C, D, e, E int32
	var f int64
	l = m.G0
	c = l - 32
	m.G0 = c
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 1 < uint32(h) {
		goto d
	}
	n = 0
	o = *(*int32)(unsafe.Add(a, _consts[106]))
	if o == n {
		goto e
	}
	p = 0
	q = *(*int32)(unsafe.Add(a, _consts[105]))
	m.StepsLeft = b - 1
	Fn5351(m, q, 8397675, p)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	Fn3420(m, 0, 1)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	e = 0
	m.StepsLeft = b - 1
	Fn3421(m, 1, e, e, e, e)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto b
e:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	s = *(*int32)(unsafe.Add(a, uint32(d)+72))
	if s != 2 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)+104))
	if t == 0 {
		goto g
	}
f:
	u = 0
	v = *(*int32)(unsafe.Add(a, _consts[105]))
	m.StepsLeft = b - 1
	Fn5351(m, v, 8508503, u)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return
g:
	x = *(*int32)(unsafe.Add(a, uint32(d)+184))
	i = *(*int32)(unsafe.Add(a, _consts[72]))
	*(*int32)(unsafe.Add(a, uint32(x)+32)) = i
	j = *(*int32)(unsafe.Add(a, _consts[104]))
	if j == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(j)+180)) = i
h:
	y = *(*int32)(unsafe.Add(a, _consts[107]))
	*(*int32)(unsafe.Add(a, uint32(d)+104)) = y
	*(*int32)(unsafe.Add(a, _consts[104])) = d
	f = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = f
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = f
	z = *(*int32)(unsafe.Add(a, uint32(d)+108))
	*(*int32)(unsafe.Add(a, uint32(c))) = z
	if h == 0 {
		goto i
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = k
	A = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = A
	g = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
	if k&65280 == 0 {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = B + 1
c:
	m.StepsLeft = b - 1
	Fn3275(m, c)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 1
	goto c
}
func Fn3291(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, i, c, j, k, l, n, d, o, e, f, p, q, r, s, g int32
	var t, u, v int32
	h = 0
	i = m.G0
	c = i - 336
	m.G0 = c
	base.MemoryFill(m, c+8, h, int32(328))
	j = *(*int32)(unsafe.Add(a, _consts[108]))
	m.StepsLeft = b - 1
	k = m.T0[j].(func(*base.Module, int32, int32, int32) int32)(m, 8444669, 5, 1)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+324)) = 10148752
	*(*int32)(unsafe.Add(a, uint32(c)+244)) = 10147600
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = k
	n = 0
	m.StepsLeft = b - 1
	d = Fn3526(m, c+8, n, 536879136)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[109])) = d
	*(*int32)(unsafe.Add(a, uint32(d)+248)) = 1547
	e = 11249960
	*(*int32)(unsafe.Add(a, uint32(d)+236)) = e
	base.MemoryCopy(m, e, int32(10147600), int32(104))
	f = 0
	*(*int32)(unsafe.Add(a, _consts[110])) = 1548
	*(*int32)(unsafe.Add(a, _consts[111])) = 1549
	*(*int32)(unsafe.Add(a, _consts[112])) = 1550
	*(*int32)(unsafe.Add(a, _consts[113])) = f
	p = *(*int32)(unsafe.Add(a, _consts[114]))
	base.MemoryFill(m, c+8, f, int32(328))
	q = *(*int32)(unsafe.Add(a, _consts[108]))
	m.StepsLeft = b - 1
	r = m.T0[q].(func(*base.Module, int32, int32, int32) int32)(m, 8439297, 10, 1)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+324)) = 10149264
	*(*int32)(unsafe.Add(a, uint32(c)+244)) = 10147600
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = r
	m.StepsLeft = b - 1
	g = Fn3526(m, c+8, p, 32)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t == 0 {
		*(*int32)(unsafe.Add(a, _consts[105])) = g
		u = *(*int32)(unsafe.Add(a, _consts[114]))
		v = *(*int32)(unsafe.Add(a, uint32(u)+248))
		*(*int32)(unsafe.Add(a, uint32(g)+248)) = v
		m.G0 = c + 336
		m.StepsLeft = b
		return
	}
a:
	m.StepsLeft = b
	return
}
func Fn3346(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var R, d, r, S, s, T, j, k, U, t, u, V, W, v, w, x int32
	var y, X, Y, f, Z, aa, z, e, ab, A, B, C, D, ac, E, g int32
	var F, ad, ae, af, ag, ah, c, G, H, ai, aj, l, n, ak, I, o int32
	var J, h, i, al, K, am, an, L, p, N, q, O, ao, ap, P, aq int32
	var Q int32
	_ = ai
	R = m.G0
	d = R - 16
	m.G0 = d
	r = 1
	S = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if S == r {
		goto h
	}
	s = 1
	m.StepsLeft = b - 1
	Fn3420(m, s, s)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	j = 0
	v = j
	w = j
	x = r
	y = j
i:
	m.StepsLeft = b - 1
	Fn3421(m, x, v, 0, w, y)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
j:
	m.G0 = d + 16
	m.StepsLeft = b
	return
c:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	if Z != 92 {
		goto k
	}
	aa = *(*int32)(unsafe.Add(a, uint32(f)+12))
	z = aa + -1
	m.StepsLeft = b - 1
	e = Fn5415(m, z&-8+24)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = z
	A = 0
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = A
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	B = e + 16
	C = *(*int32)(unsafe.Add(a, uint32(d)+12))
	D = C + 17
	ac = *(*int32)(unsafe.Add(a, uint32(C)+12))
	E = ac + -1
	g = A
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	F = D + g
	if uint32(D+E) <= uint32(F) {
		goto m
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+uint32(_consts[61]))))
	*(*uint8)(unsafe.Add(a, uint32(B+g))) = uint8(ae)
	g = g + 1
	goto l
n:
	Y = *(*int32)(unsafe.Add(a, uint32(d)+12))
	f = Y
	goto c
h:
	k = l0 + 48
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if U != 6 {
		goto o
	}
	t = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = t
	f = t
	goto c
a:
	m.StepsLeft = b
	return
o:
	u = 1
	m.StepsLeft = b - 1
	V = Fn3453(m, k, d+12, u)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V != 0 {
		goto n
	}
	v = u
	w = 4
	x = 9
	y = k
	goto i
d:
	G = *(*int32)(unsafe.Add(a, _consts[115]))
	H = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if H != 0 {
		l = H
		goto p
	}
	m.StepsLeft = b - 1
	ai = Fn5285(m, c)
	a = m.M
	b = m.StepsLeft
	aj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	l = aj
p:
	n = *(*int32)(unsafe.Add(a, uint32(G)+16))
	ak = *(*int32)(unsafe.Add(a, uint32(G)+12))
	I = *(*int32)(unsafe.Add(a, uint32(n+(ak|l)<<2)))
	if I == -1 {
		goto e
	}
	o = n + I
	J = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if J == c {
		q = o
		goto f
	}
	h = o
	i = J
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	al = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if al != l {
		goto b
	}
	if i == 0 {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(i)+12))
	am = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if K != am {
		goto b
	}
	m.StepsLeft = b - 1
	an = Fn7207(m, i+16, c+16, K)
	a = m.M
	b = m.StepsLeft
	if an == 0 {
		q = h
		goto f
	}
b:
	L = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if L == -1 {
		goto e
	}
	p = n + L
	N = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if N != c {
		h = p
		i = N
		goto q
	}
	q = p
f:
	O = q
r:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if ao&64 != 0 {
		goto g
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	P = ap + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = P
	if P != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn5416(m, c)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
g:
	if O != 0 {
		goto s
	}
	Q = 2
t:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = Q
	goto j
k:
	m.StepsLeft = b - 1
	ag = Fn5184(m, f, 0)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	c = ag
	goto d
u:
	c = e
	goto d
m:
	af = 0
	*(*uint8)(unsafe.Add(a, uint32(B+E))) = uint8(af)
	goto u
e:
	O = 0
	goto r
s:
	Q = 3
	goto t
}
func Fn3520(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, l, n, o, p, e, f, q, r, c, d, s, g, t, u, v int32
	var w, x, y, h, z, A, B, C, D, E, F, G, H, I, i, J int32
	var K, L, j, N, O, P int32
	_ = B
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+76)))
	if k != 2 {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	m.StepsLeft = b - 1
	Fn4856(m, l)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	m.StepsLeft = b - 1
	Fn235(m, o)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, _consts[116]))
	f = *(*int32)(unsafe.Add(a, uint32(e)+20))
	q = *(*int32)(unsafe.Add(a, uint32(e)+16))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	c = f*24 + q + -24
	d = f
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if d == 0 {
		goto d
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(c+8))))
	if s == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if t != 1 {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(g)+320))
	v = *(*int32)(unsafe.Add(a, uint32(u)+84))
	if v != r {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, _consts[116]))
	m.StepsLeft = b - 1
	Fn5246(m, w, c)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
c:
	c = c + -24
	d = d + -1
	goto g
d:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if y == 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if h == 0 {
		goto h
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+76)))
	A = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	m.StepsLeft = b - 1
	B = m.T0[h].(func(*base.Module, int32, int32) int32)(m, z, A)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if D == 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if E != 0 {
		goto b
	}
h:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+76)))
	if F != 2 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	m.StepsLeft = b - 1
	Fn177(m, G, 2)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
b:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if I == 0 {
		goto e
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if i == 0 {
		goto e
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	m.StepsLeft = b - 1
	m.T0[i].(func(*base.Module, int32))(m, J)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = 0
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+76)))
	if L != 2 {
		goto f
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if j == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn3511(m, j, -1, 0)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, _consts[25]))
	m.StepsLeft = b - 1
	Fn5258(m, O, 1644, l0)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
f:
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
}
func Fn3527(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, d, c, u, v, w, x, f, y, i, z, A, B, C, j, D int32
	var E, F, G, H, e, I, J, K, L, N, O, k, P, l, Q, g int32
	var h, n, o, p, q, r, s, R, S, T int32
	_, _ = A, K
	t = m.G0
	d = t - 16
	m.G0 = d
	m.StepsLeft = b - 1
	c = Fn7236(m, 328)
	a = m.M
	b = m.StepsLeft
	base.MemoryCopy(m, c, l0, int32(328))
	u = 1
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(u)
	m.StepsLeft = b - 1
	Fn4912(m, c, 0)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	Fn5360(m, w)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, _consts[117]))
	*(*int32)(unsafe.Add(a, uint32(c)+320)) = f
	y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l1 | y | 397320
	i = *(*int32)(unsafe.Add(a, uint32(c)+316))
	if i == 0 {
		j = f
		goto c
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(f)+76)))
	m.StepsLeft = b - 1
	A = Fn3508(m, c, i, c+40, z)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, _consts[117]))
	j = C
c:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(j)+76)))
	m.StepsLeft = b - 1
	F = Fn5184(m, D, base.B2i32(E == 1))
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, _consts[118]))
	m.StepsLeft = b - 1
	e = m.T0[H].(func(*base.Module, int32) int32)(m, F)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, _consts[26]))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(d))) = c
	m.StepsLeft = b - 1
	K = Fn5226(m, J, e, d)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if N&64 != 0 {
		goto d
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	k = O + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = k
	if k == 0 {
		m.StepsLeft = b - 1
		Fn7239(m, e)
		a = m.M
		b = m.StepsLeft
	}
d:
	P = *(*int32)(unsafe.Add(a, uint32(c)+220))
	if P == 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if Q != 10 {
		goto e
	}
	g = l + 16
	h = 8490091
	n = 10
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if o != p {
		goto g
	}
	q = 1
	r = n + -1
	if r != 0 {
		g = g + q
		h = h + q
		n = r
		goto f
	}
	s = 0
h:
	if s == 0 {
		goto b
	}
e:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if R&2 != 0 {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, _consts[119]))
	m.StepsLeft = b - 1
	Fn3083(m, c, S)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
b:
	m.G0 = d + 16
	m.StepsLeft = b
	return c
a:
	m.StepsLeft = b
	return 0
g:
	s = o - p
	goto h
}
func Fn3602(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, s, c, t, f, u, j, k, v, w, x, l, y, z, A, B int32
	var n, C, D, E, g, h, F, G, H, I, o, J, K, L, i, N int32
	var O, p, q, P, Q, r, R, e int32
	d = 0
	s = m.G0
	c = s - 32
	m.G0 = c
	t = *(*int32)(unsafe.Add(a, _consts[68]))
	*(*int32)(unsafe.Add(a, uint32(l2))) = t
	if l0 == d {
		e = d
		goto b
	}
	m.StepsLeft = b - 1
	f = Fn217(m, l0, 8504483, 10, 0)
	a = m.M
	b = m.StepsLeft
	if f == 0 {
		e = d
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if u == 0 {
		e = d
		goto b
	}
	j = 0
	k = *(*int32)(unsafe.Add(a, _consts[68]))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = j
	v = *(*int32)(unsafe.Add(a, _consts[120]))
	m.StepsLeft = b - 1
	w = Fn219(m, c+16, v, f, l1, j)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == -1 {
		r = -1
		goto c
	}
	l = 0
	y = *(*int32)(unsafe.Add(a, _consts[120]))
	z = *(*int32)(unsafe.Add(a, uint32(c)+16))
	A = *(*int32)(unsafe.Add(a, _consts[89]))
	B = *(*int32)(unsafe.Add(a, uint32(A)+108))
	m.StepsLeft = b - 1
	n = Fn3563(m, y, z, B, l, l)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if D != 6 {
		g = k
		goto d
	}
	E = *(*int32)(unsafe.Add(a, uint32(n)))
	g = E
d:
	h = 0
	F = *(*int32)(unsafe.Add(a, _consts[120]))
	G = *(*int32)(unsafe.Add(a, uint32(c)+16))
	H = *(*int32)(unsafe.Add(a, _consts[89]))
	I = *(*int32)(unsafe.Add(a, uint32(H)+316))
	m.StepsLeft = b - 1
	o = Fn3563(m, F, G, I, h, h)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	if K != 6 {
		i = k
		goto e
	}
	L = *(*int32)(unsafe.Add(a, uint32(o)))
	i = L
e:
	N = *(*int32)(unsafe.Add(a, uint32(i)+12))
	O = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = i
	if O != 0 {
		goto f
	}
	p = 8581403
g:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = p
	if N != 0 {
		goto h
	}
	q = 8581403
i:
	*(*int32)(unsafe.Add(a, uint32(c))) = q
	m.StepsLeft = b - 1
	P = Fn5315(m, 0, 8523119, c)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = P
	r = h
c:
	m.StepsLeft = b - 1
	Fn5095(m, c+16)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	e = r
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return e
a:
	m.StepsLeft = b
	return 0
f:
	p = 8570457
	goto g
h:
	q = 8569701
	goto i
}
func Fn3635(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, c, r, i, d, e, h, s, j, t, u, v, w, g, k, x int32
	var y, z, A, l, B, n, C, D, E, o, F, G, H, f, I, p int32
	var J, K, L int32
	var N int64
	q = m.G0
	c = q - 16
	m.G0 = c
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if r != 10 {
		d = l1
		e = 0
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = i + 8
	e = i
d:
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	s = *(*int32)(unsafe.Add(a, uint32(d)+4))
	j = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	if j&65280 == 0 {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = t + 1
e:
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	v = Fn3634(m, u, c, l3)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = g + 8
	if v == 0 {
		goto f
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(g)+17)))
	if x == 0 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(l4))) = y
g:
	N = *(*int64)(unsafe.Add(a, uint32(c)+4))
	*(*int64)(unsafe.Add(a, uint32(g)+12)) = N
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = z
c:
	if l2&6 == 0 {
		goto a
	}
	if e == 0 {
		goto h
	}
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	o = E + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = o
	if o != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5095(m, d)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn5410(m, e)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto b
	}
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return k
b:
	m.StepsLeft = b
	return 0
f:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if A == 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	B = *(*int32)(unsafe.Add(a, uint32(l)))
	n = B + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = n
	if n != 0 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn5094(m, C)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	goto c
h:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if H == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	I = *(*int32)(unsafe.Add(a, uint32(f)))
	p = I + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = p
	if p != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn5094(m, f)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	goto a
i:
	K = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if K&-1008 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5072(m, f)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn3736(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, g, h, c, s, t, u, i, j, k, v, w, x, y, z, A int32
	var B, C, D, E, F, l, G, d, H, I, e, J, n, K, o, L int32
	var N, O, p int32
	var f, P, q float64
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = l0 + r
	h = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if h == 3 {
		l = 2
		goto e
	}
	if uint32(h) < 4 {
		l = 3
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	c = g
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch s + -3 {
	case 0:
		goto a
	case 1:
		goto h
	case 2:
		goto i
	case 3:
		goto j
	case 4:
		goto k
	case 5:
		goto l
	case 6:
		goto m
	case 7:
		goto n
	default:
	}
b:
	d = 3
c:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+H)+8)) = d
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = l0 + I
	J = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if J == 0 {
		goto f
	}
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	K = *(*int32)(unsafe.Add(a, uint32(n)))
	o = K + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = o
	if o != 0 {
		goto f
	}
	L = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = b - 1
	Fn5094(m, L)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto d
	}
f:
	O = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = O
o:
	m.StepsLeft = b
	return p + 28
e:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+G)+8)) = l
	p = l1
	goto o
a:
	d = 2
	goto c
k:
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	F = *(*int32)(unsafe.Add(a, uint32(E)+24))
	if F == 0 {
		goto b
	}
	goto a
n:
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	c = D + 8
	goto g
m:
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	C = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if C == 0 {
		goto b
	}
	goto a
l:
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	x = *(*int32)(unsafe.Add(a, uint32(w)+20))
	y = *(*int32)(unsafe.Add(a, uint32(x)+72))
	if y == 50 {
		goto a
	}
	m.StepsLeft = b - 1
	z = Fn5141(m, c)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto d
	}
	if z == 0 {
		goto b
	}
	goto a
j:
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	j = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if 1 < uint32(j) {
		goto a
	}
	k = 3
	if j == 0 {
		d = k
		goto c
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	if v != 48 {
		goto a
	}
	d = k
	goto c
i:
	f = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.F64_eq(f, f) != 0 {
		q = f
		goto p
	}
	m.StepsLeft = b - 1
	Fn5112(m, 18)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto d
	}
	P = *(*float64)(unsafe.Add(a, uint32(c)))
	q = P
p:
	if base.F64_eq(q, float64(0)) != 0 {
		goto b
	}
	goto a
h:
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	if t != 0 {
		goto a
	}
	goto b
d:
	m.StepsLeft = b
	return 0
}
func Fn3737(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, h, e, o, p, q, c, r, s, t, i, j, k, u, v, w int32
	var x, y, z, A, B, C, D, E, d, F, G, f int32
	var g, H, l float64
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = l0 + n
	e = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if e != 3 {
		goto f
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+o)+8)) = 2
	f = l1
e:
	m.StepsLeft = b
	return f + 28
f:
	if 3 < uint32(e) {
		goto g
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+p)+8)) = 3
	if e != 0 {
		f = l1
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	m.StepsLeft = b - 1
	Fn3620(m, l0)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto c
	}
h:
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = G
	goto e
g:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	c = h
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch r + -3 {
	case 0:
		goto a
	case 1:
		goto j
	case 2:
		goto k
	case 3:
		goto l
	case 4:
		goto m
	case 5:
		goto n
	case 6:
		goto o
	case 7:
		goto p
	default:
	}
b:
	d = 3
d:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+F)+8)) = d
	goto h
c:
	m.StepsLeft = b
	return 0
a:
	d = 2
	goto d
m:
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	E = *(*int32)(unsafe.Add(a, uint32(D)+24))
	if E == 0 {
		goto b
	}
	goto a
p:
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	c = C + 8
	goto i
o:
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	B = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if B == 0 {
		goto b
	}
	goto a
n:
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	w = *(*int32)(unsafe.Add(a, uint32(v)+20))
	x = *(*int32)(unsafe.Add(a, uint32(w)+72))
	if x == 50 {
		goto a
	}
	m.StepsLeft = b - 1
	y = Fn5141(m, c)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto c
	}
	if y == 0 {
		goto b
	}
	goto a
l:
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	j = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if 1 < uint32(j) {
		goto a
	}
	k = 3
	if j == 0 {
		d = k
		goto d
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	if u != 48 {
		goto a
	}
	d = k
	goto d
k:
	g = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.F64_eq(g, g) != 0 {
		l = g
		goto q
	}
	m.StepsLeft = b - 1
	Fn5112(m, 18)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto c
	}
	H = *(*float64)(unsafe.Add(a, uint32(c)))
	l = H
q:
	if base.F64_eq(l, float64(0)) != 0 {
		goto b
	}
	goto a
j:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	if s != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn3746(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, h, i, v, j, w, x, y, z, e, c, f, A, k, B, l int32
	var C, D, E, g, F, n, G, o, H, I, J, K, p, L, q, r int32
	var N, s, O, t, u, P, Q int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = l0 + d
	i = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j = l0 + v
	w = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if i == w {
		goto g
	}
	e = d
	c = 0
b:
	f = l0 + e
	A = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	if A == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(f)))
	B = *(*int32)(unsafe.Add(a, uint32(k)))
	l = B + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = l
	if l != 0 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	m.StepsLeft = b - 1
	Fn5094(m, C)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
c:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	g = l0 + E
	F = int32(*(*uint8)(unsafe.Add(a, uint32(g)+9)))
	if F == 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(g)))
	G = *(*int32)(unsafe.Add(a, uint32(n)))
	o = G + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = o
	if o != 0 {
		goto d
	}
	H = *(*int32)(unsafe.Add(a, uint32(g)))
	m.StepsLeft = b - 1
	Fn5094(m, H)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
d:
	J = *(*int32)(unsafe.Add(a, _consts[69]))
	if J == 0 {
		goto h
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return K
g:
	if !(4 <= uint32(i)) {
		e = d
		c = 1
		goto b
	}
	m.StepsLeft = b - 1
	x = Fn5164(m, h, j)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y == 0 {
		z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		e = z
		c = x
		goto b
	}
a:
	m.StepsLeft = b
	return 0
h:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if p == 18 {
		goto i
	}
	if p == 34 {
		goto j
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if c != 0 {
		goto k
	}
	q = 2
l:
	*(*int32)(unsafe.Add(a, uint32(l0+L)+8)) = q
	m.StepsLeft = b
	return l1 + 28
e:
	m.StepsLeft = b - 1
	P = Fn3659(m, l0, u)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	m.StepsLeft = b
	return P
f:
	m.StepsLeft = b
	return t
j:
	if c != 0 {
		goto m
	}
	m.StepsLeft = b
	return l1 + 56
i:
	if c == 0 {
		goto n
	}
	m.StepsLeft = b
	return l1 + 56
k:
	q = 3
	goto l
n:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	N = int32(*(*uint8)(unsafe.Add(a, _consts[121])))
	if N != 1 {
		t = r
		goto f
	}
	u = r
	goto e
m:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	O = int32(*(*uint8)(unsafe.Add(a, _consts[121])))
	if O == 1 {
		u = s
		goto e
	}
	t = s
	goto f
}
func Fn3751(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, e, j, v, w, d, k, f, l, x, y, z, A, c, g, h int32
	var B, n, C, o, D, E, F, G, p, H, q, r, I, s, J, t int32
	var u, K, L int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = l0 + i
	j = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if j == 0 {
		goto g
	}
	if j != 10 {
		d = e
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	d = v + 8
b:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	l = l0 + f
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if k == x {
		goto h
	}
	c = 0
	g = f
c:
	h = l0 + g
	B = int32(*(*uint8)(unsafe.Add(a, uint32(h)+9)))
	if B == 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(h)))
	C = *(*int32)(unsafe.Add(a, uint32(n)))
	o = C + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = o
	if o != 0 {
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(h)))
	m.StepsLeft = b - 1
	Fn5094(m, D)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
d:
	F = *(*int32)(unsafe.Add(a, _consts[69]))
	if F == 0 {
		goto i
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return G
g:
	m.StepsLeft = b - 1
	Fn3627(m, i, l0)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w == 0 {
		d = 11252440
		goto b
	}
a:
	m.StepsLeft = b
	return 0
h:
	if !(4 <= uint32(k)) {
		c = 1
		g = f
		goto c
	}
	m.StepsLeft = b - 1
	y = Fn5164(m, d, l)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = y
	g = A
	goto c
i:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if p == 18 {
		goto j
	}
	if p == 34 {
		goto k
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if c != 0 {
		goto l
	}
	q = 2
m:
	*(*int32)(unsafe.Add(a, uint32(l0+H)+8)) = q
	m.StepsLeft = b
	return l1 + 28
e:
	m.StepsLeft = b - 1
	K = Fn3659(m, l0, u)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	m.StepsLeft = b
	return K
f:
	m.StepsLeft = b
	return t
k:
	if c != 0 {
		goto n
	}
	m.StepsLeft = b
	return l1 + 56
j:
	if c == 0 {
		goto o
	}
	m.StepsLeft = b
	return l1 + 56
l:
	q = 3
	goto m
o:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	I = int32(*(*uint8)(unsafe.Add(a, _consts[121])))
	if I != 1 {
		t = r
		goto f
	}
	u = r
	goto e
n:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	J = int32(*(*uint8)(unsafe.Add(a, _consts[121])))
	if J == 1 {
		u = s
		goto e
	}
	t = s
	goto f
}
func Fn3753(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, f, i, t, u, d, j, g, k, v, w, e, l, x, y, z int32
	var c, A, B, n, C, o, p, D, q, E, r, s, F, G int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = l0 + h
	i = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if i == 0 {
		goto g
	}
	if i != 10 {
		d = f
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(f)))
	d = t + 8
b:
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	g = l0 + j
	k = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if k == 0 {
		goto h
	}
	if k != 10 {
		e = g
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(g)))
	e = v + 8
c:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if l == x {
		goto i
	}
	c = 0
d:
	A = *(*int32)(unsafe.Add(a, _consts[69]))
	if A == 0 {
		goto j
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return B
g:
	m.StepsLeft = b - 1
	Fn3627(m, h, l0)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u == 0 {
		d = 11252440
		goto b
	}
a:
	m.StepsLeft = b
	return 0
h:
	m.StepsLeft = b - 1
	Fn3627(m, j, l0)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	e = 11252440
	goto c
i:
	if !(4 <= uint32(l)) {
		c = 1
		goto d
	}
	m.StepsLeft = b - 1
	y = Fn5164(m, d, e)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	c = y
	goto d
j:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if n == 18 {
		goto k
	}
	if n == 34 {
		goto l
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if c != 0 {
		goto m
	}
	o = 2
n:
	*(*int32)(unsafe.Add(a, uint32(l0+C)+8)) = o
	m.StepsLeft = b
	return l1 + 28
e:
	m.StepsLeft = b - 1
	F = Fn3659(m, l0, s)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	m.StepsLeft = b
	return F
f:
	m.StepsLeft = b
	return r
l:
	if c != 0 {
		goto o
	}
	m.StepsLeft = b
	return l1 + 56
k:
	if c == 0 {
		goto p
	}
	m.StepsLeft = b
	return l1 + 56
m:
	o = 3
	goto n
p:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	D = int32(*(*uint8)(unsafe.Add(a, _consts[121])))
	if D != 1 {
		r = p
		goto f
	}
	s = p
	goto e
o:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	E = int32(*(*uint8)(unsafe.Add(a, _consts[121])))
	if E == 1 {
		s = q
		goto e
	}
	r = q
	goto f
}
func Fn3756(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, h, i, v, j, w, x, y, z, e, c, f, A, k, B, l int32
	var C, D, E, g, F, n, G, o, H, I, J, K, p, L, q, r int32
	var N, s, O, t, u, P, Q int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = l0 + d
	i = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j = l0 + v
	w = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if i == w {
		goto g
	}
	e = d
	c = 1
b:
	f = l0 + e
	A = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	if A == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(f)))
	B = *(*int32)(unsafe.Add(a, uint32(k)))
	l = B + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = l
	if l != 0 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	m.StepsLeft = b - 1
	Fn5094(m, C)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
c:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	g = l0 + E
	F = int32(*(*uint8)(unsafe.Add(a, uint32(g)+9)))
	if F == 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(g)))
	G = *(*int32)(unsafe.Add(a, uint32(n)))
	o = G + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = o
	if o != 0 {
		goto d
	}
	H = *(*int32)(unsafe.Add(a, uint32(g)))
	m.StepsLeft = b - 1
	Fn5094(m, H)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
d:
	J = *(*int32)(unsafe.Add(a, _consts[69]))
	if J == 0 {
		goto h
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return K
g:
	if !(4 <= uint32(i)) {
		e = d
		c = 0
		goto b
	}
	m.StepsLeft = b - 1
	x = Fn5164(m, h, j)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y == 0 {
		z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		e = z
		c = x ^ 1
		goto b
	}
a:
	m.StepsLeft = b
	return 0
h:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if p == 18 {
		goto i
	}
	if p == 34 {
		goto j
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if c != 0 {
		goto k
	}
	q = 2
l:
	*(*int32)(unsafe.Add(a, uint32(l0+L)+8)) = q
	m.StepsLeft = b
	return l1 + 28
e:
	m.StepsLeft = b - 1
	P = Fn3659(m, l0, u)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	m.StepsLeft = b
	return P
f:
	m.StepsLeft = b
	return t
j:
	if c != 0 {
		goto m
	}
	m.StepsLeft = b
	return l1 + 56
i:
	if c == 0 {
		goto n
	}
	m.StepsLeft = b
	return l1 + 56
k:
	q = 3
	goto l
n:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	N = int32(*(*uint8)(unsafe.Add(a, _consts[121])))
	if N != 1 {
		t = r
		goto f
	}
	u = r
	goto e
m:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	O = int32(*(*uint8)(unsafe.Add(a, _consts[121])))
	if O == 1 {
		u = s
		goto e
	}
	t = s
	goto f
}
func Fn3761(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, e, j, v, w, d, k, f, l, x, y, z, A, c, g, h int32
	var B, n, C, o, D, E, F, G, p, H, q, r, I, s, J, t int32
	var u, K, L int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = l0 + i
	j = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if j == 0 {
		goto g
	}
	if j != 10 {
		d = e
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	d = v + 8
b:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	l = l0 + f
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if k == x {
		goto h
	}
	c = 1
	g = f
c:
	h = l0 + g
	B = int32(*(*uint8)(unsafe.Add(a, uint32(h)+9)))
	if B == 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(h)))
	C = *(*int32)(unsafe.Add(a, uint32(n)))
	o = C + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = o
	if o != 0 {
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(h)))
	m.StepsLeft = b - 1
	Fn5094(m, D)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
d:
	F = *(*int32)(unsafe.Add(a, _consts[69]))
	if F == 0 {
		goto i
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return G
g:
	m.StepsLeft = b - 1
	Fn3627(m, i, l0)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w == 0 {
		d = 11252440
		goto b
	}
a:
	m.StepsLeft = b
	return 0
h:
	if !(4 <= uint32(k)) {
		c = 0
		g = f
		goto c
	}
	m.StepsLeft = b - 1
	y = Fn5164(m, d, l)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = y ^ 1
	g = A
	goto c
i:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if p == 18 {
		goto j
	}
	if p == 34 {
		goto k
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if c != 0 {
		goto l
	}
	q = 2
m:
	*(*int32)(unsafe.Add(a, uint32(l0+H)+8)) = q
	m.StepsLeft = b
	return l1 + 28
e:
	m.StepsLeft = b - 1
	K = Fn3659(m, l0, u)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	m.StepsLeft = b
	return K
f:
	m.StepsLeft = b
	return t
k:
	if c != 0 {
		goto n
	}
	m.StepsLeft = b
	return l1 + 56
j:
	if c == 0 {
		goto o
	}
	m.StepsLeft = b
	return l1 + 56
l:
	q = 3
	goto m
o:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	I = int32(*(*uint8)(unsafe.Add(a, _consts[121])))
	if I != 1 {
		t = r
		goto f
	}
	u = r
	goto e
n:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	J = int32(*(*uint8)(unsafe.Add(a, _consts[121])))
	if J == 1 {
		u = s
		goto e
	}
	t = s
	goto f
}
func Fn3763(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, f, i, t, u, d, j, g, k, v, w, e, l, x, y, z int32
	var c, A, B, n, C, o, p, D, q, E, r, s, F, G int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = l0 + h
	i = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if i == 0 {
		goto g
	}
	if i != 10 {
		d = f
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(f)))
	d = t + 8
b:
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	g = l0 + j
	k = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if k == 0 {
		goto h
	}
	if k != 10 {
		e = g
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(g)))
	e = v + 8
c:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if l == x {
		goto i
	}
	c = 1
d:
	A = *(*int32)(unsafe.Add(a, _consts[69]))
	if A == 0 {
		goto j
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return B
g:
	m.StepsLeft = b - 1
	Fn3627(m, h, l0)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u == 0 {
		d = 11252440
		goto b
	}
a:
	m.StepsLeft = b
	return 0
h:
	m.StepsLeft = b - 1
	Fn3627(m, j, l0)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	e = 11252440
	goto c
i:
	if !(4 <= uint32(l)) {
		c = 0
		goto d
	}
	m.StepsLeft = b - 1
	y = Fn5164(m, d, e)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	c = y ^ 1
	goto d
j:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if n == 18 {
		goto k
	}
	if n == 34 {
		goto l
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if c != 0 {
		goto m
	}
	o = 2
n:
	*(*int32)(unsafe.Add(a, uint32(l0+C)+8)) = o
	m.StepsLeft = b
	return l1 + 28
e:
	m.StepsLeft = b - 1
	F = Fn3659(m, l0, s)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	m.StepsLeft = b
	return F
f:
	m.StepsLeft = b
	return r
l:
	if c != 0 {
		goto o
	}
	m.StepsLeft = b
	return l1 + 56
k:
	if c == 0 {
		goto p
	}
	m.StepsLeft = b
	return l1 + 56
m:
	o = 3
	goto n
p:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	D = int32(*(*uint8)(unsafe.Add(a, _consts[121])))
	if D != 1 {
		r = p
		goto f
	}
	s = p
	goto e
o:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	E = int32(*(*uint8)(unsafe.Add(a, _consts[121])))
	if E == 1 {
		s = q
		goto e
	}
	r = q
	goto f
}
func Fn3765(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, r, c, s, t, d, e, u, v, w, f, x, g, y, z, A int32
	var B, h, C, i, D, E, F, G, j, H, k, l, I, n, J, o int32
	var p, K, L int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	q = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if q != 0 {
		c = l2
		goto f
	}
	m.StepsLeft = b - 1
	Fn3620(m, l0)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	c = 11252440
f:
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s != 0 {
		d = l3
		goto g
	}
	m.StepsLeft = b - 1
	Fn3619(m, l0)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	d = 11252440
g:
	m.StepsLeft = b - 1
	e = Fn5157(m, c, d)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if v&6 == 0 {
		goto b
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if w == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	x = *(*int32)(unsafe.Add(a, uint32(f)))
	g = x + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = g
	if g != 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn5094(m, y)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
b:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if A&6 == 0 {
		goto c
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if B == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	C = *(*int32)(unsafe.Add(a, uint32(h)))
	i = C + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = i
	if i != 0 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	Fn5094(m, D)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
c:
	F = *(*int32)(unsafe.Add(a, _consts[69]))
	if F == 0 {
		goto h
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return G
a:
	m.StepsLeft = b
	return 0
h:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if j == 18 {
		goto i
	}
	if j == 34 {
		goto j
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if e != 0 {
		goto k
	}
	k = 3
l:
	*(*int32)(unsafe.Add(a, uint32(l0+H)+8)) = k
	m.StepsLeft = b
	return l1 + 28
d:
	m.StepsLeft = b - 1
	K = Fn3659(m, l0, p)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	m.StepsLeft = b
	return K
e:
	m.StepsLeft = b
	return o
j:
	if e == 0 {
		goto m
	}
	m.StepsLeft = b
	return l1 + 56
i:
	if e != 0 {
		goto n
	}
	m.StepsLeft = b
	return l1 + 56
k:
	k = 2
	goto l
n:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	I = int32(*(*uint8)(unsafe.Add(a, _consts[121])))
	if I != 1 {
		o = l
		goto e
	}
	p = l
	goto d
m:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	J = int32(*(*uint8)(unsafe.Add(a, _consts[121])))
	if J == 1 {
		p = n
		goto d
	}
	o = n
	goto e
}
func Fn3782(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, r, c, s, t, d, e, u, v, w, f, x, g, y, z, A int32
	var B, h, C, i, D, E, F, G, j, H, k, l, I, n, J, o int32
	var p, K, L int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	q = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if q != 0 {
		c = l2
		goto f
	}
	m.StepsLeft = b - 1
	Fn3620(m, l0)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	c = 11252440
f:
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s != 0 {
		d = l3
		goto g
	}
	m.StepsLeft = b - 1
	Fn3619(m, l0)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	d = 11252440
g:
	m.StepsLeft = b - 1
	e = Fn5157(m, c, d)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if v&6 == 0 {
		goto b
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if w == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	x = *(*int32)(unsafe.Add(a, uint32(f)))
	g = x + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = g
	if g != 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn5094(m, y)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
b:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if A&6 == 0 {
		goto c
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if B == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	C = *(*int32)(unsafe.Add(a, uint32(h)))
	i = C + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = i
	if i != 0 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	Fn5094(m, D)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
c:
	F = *(*int32)(unsafe.Add(a, _consts[69]))
	if F == 0 {
		goto h
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return G
a:
	m.StepsLeft = b
	return 0
h:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if j == 18 {
		goto i
	}
	if j == 34 {
		goto j
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if e != 0 {
		goto k
	}
	k = 2
l:
	*(*int32)(unsafe.Add(a, uint32(l0+H)+8)) = k
	m.StepsLeft = b
	return l1 + 28
d:
	m.StepsLeft = b - 1
	K = Fn3659(m, l0, p)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	m.StepsLeft = b
	return K
e:
	m.StepsLeft = b
	return o
j:
	if e != 0 {
		goto m
	}
	m.StepsLeft = b
	return l1 + 56
i:
	if e == 0 {
		goto n
	}
	m.StepsLeft = b
	return l1 + 56
k:
	k = 3
	goto l
n:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	I = int32(*(*uint8)(unsafe.Add(a, _consts[121])))
	if I != 1 {
		o = l
		goto e
	}
	p = l
	goto d
m:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	J = int32(*(*uint8)(unsafe.Add(a, _consts[121])))
	if J == 1 {
		p = n
		goto d
	}
	o = n
	goto e
}
func Fn3799(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, r, c, s, t, d, e, u, v, w, f, x, g, y, z, A int32
	var B, h, C, i, D, E, F, G, j, H, k, l, I, n, J, o int32
	var p, K, L int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	q = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if q != 0 {
		c = l2
		goto f
	}
	m.StepsLeft = b - 1
	Fn3620(m, l0)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	c = 11252440
f:
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s != 0 {
		d = l3
		goto g
	}
	m.StepsLeft = b - 1
	Fn3619(m, l0)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	d = 11252440
g:
	m.StepsLeft = b - 1
	e = Fn5157(m, c, d)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if v&6 == 0 {
		goto b
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if w == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	x = *(*int32)(unsafe.Add(a, uint32(f)))
	g = x + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = g
	if g != 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn5094(m, y)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
b:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if A&6 == 0 {
		goto c
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if B == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	C = *(*int32)(unsafe.Add(a, uint32(h)))
	i = C + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = i
	if i != 0 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	Fn5094(m, D)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
c:
	F = *(*int32)(unsafe.Add(a, _consts[69]))
	if F == 0 {
		goto h
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return G
a:
	m.StepsLeft = b
	return 0
h:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if j == 18 {
		goto i
	}
	if j == 34 {
		goto j
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if e < 0 {
		goto k
	}
	k = 2
l:
	*(*int32)(unsafe.Add(a, uint32(l0+H)+8)) = k
	m.StepsLeft = b
	return l1 + 28
d:
	m.StepsLeft = b - 1
	K = Fn3659(m, l0, p)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	m.StepsLeft = b
	return K
e:
	m.StepsLeft = b
	return o
j:
	if e < 0 {
		goto m
	}
	m.StepsLeft = b
	return l1 + 56
i:
	if -1 < e {
		goto n
	}
	m.StepsLeft = b
	return l1 + 56
k:
	k = 3
	goto l
n:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	I = int32(*(*uint8)(unsafe.Add(a, _consts[121])))
	if I != 1 {
		o = l
		goto e
	}
	p = l
	goto d
m:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	J = int32(*(*uint8)(unsafe.Add(a, _consts[121])))
	if J == 1 {
		p = n
		goto d
	}
	o = n
	goto e
}
func Fn3810(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, r, c, s, t, d, e, u, v, w, f, x, g, y, z, A int32
	var B, h, C, i, D, E, F, G, j, H, k, l, I, n, J, o int32
	var p, K, L int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	q = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if q != 0 {
		c = l2
		goto f
	}
	m.StepsLeft = b - 1
	Fn3620(m, l0)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	c = 11252440
f:
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s != 0 {
		d = l3
		goto g
	}
	m.StepsLeft = b - 1
	Fn3619(m, l0)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	d = 11252440
g:
	m.StepsLeft = b - 1
	e = Fn5157(m, c, d)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if v&6 == 0 {
		goto b
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if w == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	x = *(*int32)(unsafe.Add(a, uint32(f)))
	g = x + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = g
	if g != 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn5094(m, y)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
b:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if A&6 == 0 {
		goto c
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if B == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	C = *(*int32)(unsafe.Add(a, uint32(h)))
	i = C + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = i
	if i != 0 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	Fn5094(m, D)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
c:
	F = *(*int32)(unsafe.Add(a, _consts[69]))
	if F == 0 {
		goto h
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return G
a:
	m.StepsLeft = b
	return 0
h:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if j == 18 {
		goto i
	}
	if j == 34 {
		goto j
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if e < 1 {
		goto k
	}
	k = 2
l:
	*(*int32)(unsafe.Add(a, uint32(l0+H)+8)) = k
	m.StepsLeft = b
	return l1 + 28
d:
	m.StepsLeft = b - 1
	K = Fn3659(m, l0, p)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	m.StepsLeft = b
	return K
e:
	m.StepsLeft = b
	return o
j:
	if e < 1 {
		goto m
	}
	m.StepsLeft = b
	return l1 + 56
i:
	if 0 < e {
		goto n
	}
	m.StepsLeft = b
	return l1 + 56
k:
	k = 3
	goto l
n:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	I = int32(*(*uint8)(unsafe.Add(a, _consts[121])))
	if I != 1 {
		o = l
		goto e
	}
	p = l
	goto d
m:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	J = int32(*(*uint8)(unsafe.Add(a, _consts[121])))
	if J == 1 {
		p = n
		goto d
	}
	o = n
	goto e
}
func Fn3820(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, h, u, v, c, d, w, x, i, y, z, A, B, C, n, D int32
	var e, j, E, o, f, F, G, p, H, I, J, g, k, K, q, L int32
	var N, l, O, r, P, s, Q, R, S int32
	_ = B
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = l0 + t
	u = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if u != 12 {
		c = h
		goto f
	}
	v = *(*int32)(unsafe.Add(a, uint32(h)))
	c = v
f:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if w == 0 {
		g = c
		goto c
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if x != 10 {
		e = c
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	y = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if y == 0 {
		goto g
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	A = *(*int32)(unsafe.Add(a, uint32(z)+4))
	m.StepsLeft = b - 1
	B = Fn3636(m, c, d, 1, int32(uint32(A)>>31))
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto b
	}
a:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = l0 + N
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l)+9)))
	if O == 0 {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(l)))
	P = *(*int32)(unsafe.Add(a, uint32(r)))
	s = P + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = s
	if s != 0 {
		goto e
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l)))
	m.StepsLeft = b - 1
	Fn5094(m, Q)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto b
	}
e:
	S = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return S + 28
c:
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	K = *(*int32)(unsafe.Add(a, uint32(d)+4))
	q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(g))) = k
	if q&65280 == 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = L + 1
	goto a
d:
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	E = *(*int32)(unsafe.Add(a, uint32(d)+4))
	o = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = E
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	if o&65280 == 0 {
		goto h
	}
	F = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = F + 1
h:
	G = *(*int32)(unsafe.Add(a, uint32(f)))
	p = G + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = p
	if p != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn5094(m, f)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	goto a
g:
	n = i + 8
	D = int32(*(*uint8)(unsafe.Add(a, uint32(i)+17)))
	if D == 0 {
		g = n
		goto c
	}
	e = n
	goto d
b:
	m.StepsLeft = b
	return 0
i:
	I = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if I&-1008 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5072(m, f)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn3829(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, t, d, h, u, e, v, w, i, x, y, z, A, B, p, C int32
	var j, D, c, k, E, q, F, g, l, G, H, n, r, I, f, J int32
	var s, K, L, N, O int32
	o = 0
	t = m.G0
	d = t - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = o
	e = l0 + u
	v = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if v == o {
		c = e
		goto b
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if w != 10 {
		j = e
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	x = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if x == 0 {
		goto f
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	z = *(*int32)(unsafe.Add(a, uint32(y)+4))
	m.StepsLeft = b - 1
	A = Fn3635(m, e, h, 1, int32(uint32(z)>>31), d+12)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto c
	}
	g = A
e:
	l = *(*int32)(unsafe.Add(a, uint32(g)))
	G = *(*int32)(unsafe.Add(a, uint32(g)+4))
	H = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	n = l0 + H
	r = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(n))) = l
	if r&65280 == 0 {
		goto g
	}
	I = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = I + 1
g:
	f = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if f == 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(f)))
	s = J + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = s
	if s != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn5094(m, f)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto c
	}
a:
	O = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = d + 16
	m.StepsLeft = b
	return O + 28
b:
	k = *(*int32)(unsafe.Add(a, uint32(h)))
	E = *(*int32)(unsafe.Add(a, uint32(h)+4))
	q = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	if q&65280 == 0 {
		g = c
		goto e
	}
	F = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = F + 1
	g = c
	goto e
d:
	D = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = D
	c = j
	goto b
f:
	p = i + 8
	C = int32(*(*uint8)(unsafe.Add(a, uint32(i)+17)))
	if C == 0 {
		c = p
		goto b
	}
	j = p
	goto d
c:
	m.StepsLeft = b
	return 0
h:
	L = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if L&-1008 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5072(m, f)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto c
	}
	goto a
	goto a
}
func Fn3831(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, v, c, w, x, g, d, y, z, i, A, B, C, j, D, E int32
	var F, G, p, H, k, I, f, q, r, s, h, l, t, J, n, K int32
	var e, L, u, N, O, P, Q int32
	o = 0
	v = m.G0
	c = v - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = o
	g = l0 + x
	d = l0 + w
	y = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if y == o {
		f = d
		goto b
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if z != 10 {
		k = d
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	A = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if A == 0 {
		goto e
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	C = *(*int32)(unsafe.Add(a, uint32(B)+4))
	m.StepsLeft = b - 1
	j = Fn3635(m, d, g, 2, int32(uint32(C)>>31), c+12)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(j)+4))
	F = *(*int32)(unsafe.Add(a, uint32(j)+8))
	G = *(*int32)(unsafe.Add(a, uint32(j)))
	h = G
	l = F
	t = E
f:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	n = l0 + J
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(n))) = h
	if l&65280 == 0 {
		goto g
	}
	K = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = K + 1
g:
	e = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if e == 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(e)))
	u = L + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = u
	if u != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn5094(m, e)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto c
	}
a:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = c + 16
	m.StepsLeft = b
	return Q + 28
b:
	q = *(*int32)(unsafe.Add(a, uint32(g)))
	r = *(*int32)(unsafe.Add(a, uint32(g)+4))
	s = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	h = q
	l = s
	t = r
	goto f
d:
	I = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = I
	f = k
	goto b
e:
	p = i + 8
	H = int32(*(*uint8)(unsafe.Add(a, uint32(i)+17)))
	if H == 0 {
		f = p
		goto b
	}
	k = p
	goto d
c:
	m.StepsLeft = b
	return 0
h:
	O = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if O&-1008 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5072(m, e)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto c
	}
	goto a
	goto a
}
func Fn3892(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, w, x, f, y, z, g, A, B, C, c, k, D, E, d, F int32
	var G, H, l, I, J, n, o, p, K, h, q, L, e, N, r, s int32
	var t, O, i, P, u, Q, v, R, S, T int32
	var U int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	w = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	f = l0 + x
	y = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if y != 6 {
		goto f
	}
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	c = 0
	k = z
g:
	D = *(*int32)(unsafe.Add(a, uint32(j)+20))
	E = *(*int32)(unsafe.Add(a, uint32(D)+24))
	m.StepsLeft = b - 1
	d = m.T0[E].(func(*base.Module, int32, int32, int32, int32) int32)(m, j, k, w, 0)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if G&64 != 0 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	l = H + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	if l != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn5416(m, c)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
b:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if J == 0 {
		goto c
	}
	if d == 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if n&65280 == 0 {
		e = d
		goto d
	}
	if n&255 != 10 {
		h = d
		goto h
	}
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	p = o + 8
	K = int32(*(*uint8)(unsafe.Add(a, uint32(o)+17)))
	if K == 0 {
		e = p
		goto d
	}
	h = p
h:
	q = *(*int32)(unsafe.Add(a, uint32(h)))
	L = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = L + 1
	e = h
d:
	N = *(*int32)(unsafe.Add(a, uint32(e)+8))
	r = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	U = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0+r))) = U
	s = N
	t = r
i:
	*(*int32)(unsafe.Add(a, uint32(l0+t)+8)) = s
c:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	i = l0 + O
	P = int32(*(*uint8)(unsafe.Add(a, uint32(i)+9)))
	if P == 0 {
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(i)))
	Q = *(*int32)(unsafe.Add(a, uint32(u)))
	v = Q + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = v
	if v != 0 {
		goto e
	}
	R = *(*int32)(unsafe.Add(a, uint32(i)))
	m.StepsLeft = b - 1
	Fn5094(m, R)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
e:
	T = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return T + 56
f:
	m.StepsLeft = b - 1
	g = Fn5118(m, f)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if g != 0 {
		c = g
		k = g
		goto g
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if B&6 == 0 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	s = 0
	t = C
	goto i
a:
	m.StepsLeft = b
	return 0
}
func Fn3896(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, x, j, k, l, y, z, f, n, A, g, B, C, D, c, o int32
	var E, F, d, G, H, I, p, J, K, q, r, s, L, h, t, N int32
	var e, O, u, v, w, P int32
	var Q int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	x = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	k = l0 + j
	l = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if l != 0 {
		f = k
		n = l
		goto e
	}
	m.StepsLeft = b - 1
	Fn3627(m, j, l0)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = int32(*(*uint8)(unsafe.Add(a, _consts[122])))
	f = 11252440
	n = z
e:
	if n&255 != 6 {
		goto f
	}
	A = *(*int32)(unsafe.Add(a, uint32(f)))
	c = 0
	o = A
g:
	E = *(*int32)(unsafe.Add(a, uint32(i)+20))
	F = *(*int32)(unsafe.Add(a, uint32(E)+24))
	m.StepsLeft = b - 1
	d = m.T0[F].(func(*base.Module, int32, int32, int32, int32) int32)(m, i, o, x, 0)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if H&64 != 0 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	p = I + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	if p != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn5416(m, c)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
b:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if K == 0 {
		goto c
	}
	if d == 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if q&65280 == 0 {
		e = d
		goto d
	}
	if q&255 != 10 {
		h = d
		goto h
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	s = r + 8
	L = int32(*(*uint8)(unsafe.Add(a, uint32(r)+17)))
	if L == 0 {
		e = s
		goto d
	}
	h = s
h:
	t = *(*int32)(unsafe.Add(a, uint32(h)))
	N = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = N + 1
	e = h
d:
	O = *(*int32)(unsafe.Add(a, uint32(e)+8))
	u = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Q = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0+u))) = Q
	v = u
	w = O
i:
	*(*int32)(unsafe.Add(a, uint32(l0+v)+8)) = w
c:
	P = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return P + 56
a:
	m.StepsLeft = b
	return 0
f:
	m.StepsLeft = b - 1
	g = Fn5118(m, f)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if g != 0 {
		c = g
		o = g
		goto g
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if C&6 == 0 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	v = D
	w = 0
	goto i
}
func Fn3918(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, x, e, l, n, y, f, o, p, g, q, z, A, c, B, C int32
	var D, E, d, F, h, G, H, i, r, I, J, j, K, s, L, t int32
	var N, O, P, k, Q, u, R, v, S, T, U int32
	_ = D
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = l0 + x
	l = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if l != 12 {
		f = e
		o = l
		goto f
	}
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	f = n
	o = y
f:
	p = l0 + w
	if o&255 != 10 {
		c = f
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	q = g + 8
	z = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if z == 0 {
		c = q
		goto b
	}
	m.StepsLeft = b - 1
	Fn3917(m, g, p, l1, l0)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	d = q
g:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if F == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	G = *(*int32)(unsafe.Add(a, uint32(d)+4))
	H = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	i = l0 + H
	r = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(i))) = h
	if r&65280 == 0 {
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = I + 1
c:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j = l0 + J
	K = int32(*(*uint8)(unsafe.Add(a, uint32(j)+9)))
	if K == 0 {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(j)))
	L = *(*int32)(unsafe.Add(a, uint32(s)))
	t = L + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = t
	if t != 0 {
		goto d
	}
	N = *(*int32)(unsafe.Add(a, uint32(j)))
	m.StepsLeft = b - 1
	Fn5094(m, N)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
d:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k = l0 + P
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(k)+9)))
	if Q == 0 {
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(k)))
	R = *(*int32)(unsafe.Add(a, uint32(u)))
	v = R + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = v
	if v != 0 {
		goto e
	}
	S = *(*int32)(unsafe.Add(a, uint32(k)))
	m.StepsLeft = b - 1
	Fn5094(m, S)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
e:
	U = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return U + 28
b:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	C = *(*int32)(unsafe.Add(a, uint32(B<<2)+uint32(_consts[123])))
	m.StepsLeft = b - 1
	D = m.T0[C].(func(*base.Module, int32, int32, int32) int32)(m, c, c, p)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E == 0 {
		d = c
		goto g
	}
a:
	m.StepsLeft = b
	return 0
}
func Fn3928(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var T, d, g, U, V, e, r, s, W, k, D, l, X, t, u, E int32
	var n, h, Y, F, G, Z, H, f, aa, ab, ac, ad, ae, c, I, af int32
	var ag, v, w, ah, J, x, K, o, p, ai, L, aj, ak, N, y, O int32
	var z, A, al, am, i, an, ao, ap, P, aq, Q, ar, R, S, q, as int32
	var at, B, au, C, av, aw, j int32
	_ = af
	T = m.G0
	d = T - 16
	m.G0 = d
	g = l1
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	switch U + -4 {
	case 0:
		goto k
	default:
	case 2:
		goto l
	case 6:
		goto m
	}
	m.StepsLeft = b - 1
	ab = Fn3622(m, l0, g, d, l2)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto d
	}
	switch ab + -4 {
	case 0:
		goto n
	default:
	case 2:
		goto o
	}
	j = 0
b:
	m.G0 = d + 16
	m.StepsLeft = b
	return j
e:
	i = *(*int32)(unsafe.Add(a, uint32(d)+12))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if an&4 == 0 {
		goto p
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(ao) <= uint32(i) {
		C = i
		goto f
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	P = ap + i<<4
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(P)+8)))
	if aq == 0 {
		C = i
		goto f
	}
	j = P
	goto b
c:
	I = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if I != 0 {
		v = I
		goto q
	}
	m.StepsLeft = b - 1
	af = Fn5285(m, c)
	a = m.M
	b = m.StepsLeft
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	v = ag
q:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	J = *(*int32)(unsafe.Add(a, uint32(w+(ah|v)<<2)))
	if J == -1 {
		goto h
	}
	x = w + J
	K = *(*int32)(unsafe.Add(a, uint32(x)+20))
	if K == c {
		z = x
		goto i
	}
	o = x
	p = K
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ai = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if ai != v {
		goto g
	}
	if p == 0 {
		goto g
	}
	L = *(*int32)(unsafe.Add(a, uint32(p)+12))
	aj = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if L != aj {
		goto g
	}
	m.StepsLeft = b - 1
	ak = Fn7207(m, p+16, c+16, L)
	a = m.M
	b = m.StepsLeft
	if ak == 0 {
		z = o
		goto i
	}
g:
	N = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if N == -1 {
		goto h
	}
	y = w + N
	O = *(*int32)(unsafe.Add(a, uint32(y)+20))
	if O != c {
		o = y
		p = O
		goto r
	}
	z = y
i:
	A = z
s:
	if A != 0 {
		j = A
		goto b
	}
	m.StepsLeft = b - 1
	al = Fn3610(m, l0, c)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto d
	}
	j = al
	goto b
m:
	aa = *(*int32)(unsafe.Add(a, uint32(g)))
	g = aa + 8
	goto j
l:
	e = *(*int32)(unsafe.Add(a, uint32(g)))
	r = int32(*(*int8)(unsafe.Add(a, uint32(e)+16)))
	if 57 < r {
		c = e
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if 47 < r {
		goto t
	}
	if r != 45 {
		c = e
		goto c
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(e)+17)))
	if uint32((W+-58)&255) < 246 {
		c = e
		goto c
	}
t:
	k = e + 16
	D = d + 12
	l = 0
	X = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	t = base.B2i32(X == 45)
	u = int32(*(*int8)(unsafe.Add(a, uint32(k+t))))
	if uint32(s) < 2 {
		goto u
	}
	if u == 48 {
		f = l
		goto a
	}
u:
	E = s - t
	if 10 < E {
		f = l
		goto a
	}
	if u < 51 {
		goto v
	}
	if E == 10 {
		f = l
		goto a
	}
v:
	n = t + 1
	h = u + -48
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = h
	if s != n {
		goto x
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if Y != 45 {
		goto y
	}
	F = 0
	if h+-1 < F {
		f = F
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = 0 - h
z:
	f = 1
a:
	if f != 0 {
		goto e
	}
	c = e
	goto c
k:
	V = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = V
	goto e
x:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(k+n))))
	H = (Z + -48) & 255
	if 9 < uint32(H) {
		f = l
		goto a
	}
	n = n + 1
	h = h*10 + H
	goto w
y:
	G = 0
	if h < G {
		f = G
		goto a
	}
	goto z
n:
	ae = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ae
	goto e
o:
	ad = *(*int32)(unsafe.Add(a, uint32(d)))
	c = ad
	goto c
d:
	m.StepsLeft = b
	return 0
h:
	A = 0
	goto s
f:
	m.StepsLeft = b - 1
	av = Fn3608(m, l0, C)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto d
	}
	j = av
	goto b
p:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	R = Q + (ar|i)<<2
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	if S != -1 {
		goto B
	}
	B = 0
C:
	if B != 0 {
		j = B
		goto b
	}
	au = *(*int32)(unsafe.Add(a, uint32(d)+12))
	C = au
	goto f
B:
	q = Q + S
	as = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if as != i {
		goto D
	}
	at = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if at == 0 {
		B = q
		goto C
	}
D:
	R = q + 12
	goto A
}
func Fn4003(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, f, j, q, r, e, s, k, l, t, u, v, d, w, x, y int32
	var z, A, B, n, c, C, g, D, E, h, o, F int32
	var p float64
	_, _ = y, A
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if i == 4 {
		goto f
	}
	if i != 10 {
		d = l0
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = f + 8
	q = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if q == 0 {
		d = j
		goto c
	}
	m.StepsLeft = b - 1
	Fn4785(m, f, 0, l2, l3)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	c = j
a:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+27)))
	if C == 0 {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	D = *(*int32)(unsafe.Add(a, uint32(c)+4))
	E = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	h = l3 + E
	o = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(h))) = g
	if o&65280 == 0 {
		goto d
	}
	F = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = F + 1
d:
	m.StepsLeft = b
	return
e:
	*(*int32)(unsafe.Add(a, uint32(l0))) = n
	c = l0
	goto a
c:
	if l1 == 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn4787(m, l1, d, 0, l2, l3)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	c = d
	goto a
f:
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+24)))
	if s&1 != 0 {
		goto h
	}
	k = e + 1
	if e <= k {
		n = k
		goto e
	}
	p = float64(2.147483648e+09)
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(l0))) = p
	if l1 == 0 {
		c = l0
		goto a
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+28)))
	if t&32 != 0 {
		c = l0
		goto a
	}
	m.StepsLeft = b - 1
	u = Fn4786(m, l1, l2)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 4
		*(*int32)(unsafe.Add(a, uint32(l0))) = u
		c = l0
		goto a
	}
b:
	m.StepsLeft = b
	return
h:
	l = e + -1
	if l < e {
		n = l
		goto e
	}
	p = float64(-2.147483649e+09)
	goto i
g:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+24)))
	if x&1 != 0 {
		goto j
	}
	m.StepsLeft = b - 1
	y = Fn5175(m, d)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	c = d
	goto a
j:
	m.StepsLeft = b - 1
	A = Fn5177(m, d)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	c = d
	goto a
}
func Fn4007(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, i, o, c, p, q, j, k, r, s, t, u, v, w, x int32
	var y, z, A, B, C, D, d, E, F, G, l, H, I, e int32
	var f, J, n float64
	g = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if h == 3 {
		m.StepsLeft = b
		return l1 + 28
	}
	if 3 < uint32(h) {
		goto f
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	o = int32(*(*uint8)(unsafe.Add(a, _consts[121])))
	if o == 1 {
		l = i
		goto d
	}
	e = i
e:
	m.StepsLeft = b
	return e
d:
	m.StepsLeft = b - 1
	H = Fn3659(m, l0, l)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto c
	}
	e = H
	goto e
f:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	c = g
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch p + -3 {
	case 0:
		goto a
	case 1:
		goto h
	case 2:
		goto i
	case 3:
		goto j
	case 4:
		goto k
	case 5:
		goto l
	case 6:
		goto m
	case 7:
		goto n
	default:
	}
b:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d = D
o:
	E = *(*int32)(unsafe.Add(a, _consts[69]))
	if E == 0 {
		goto p
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return F
a:
	d = l1 + 28
	goto o
h:
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	if C != 0 {
		goto a
	}
	goto b
k:
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	B = *(*int32)(unsafe.Add(a, uint32(A)+24))
	if B == 0 {
		goto b
	}
	goto a
n:
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	c = z + 8
	goto g
m:
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	y = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if y != 0 {
		goto a
	}
	goto b
l:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	t = *(*int32)(unsafe.Add(a, uint32(s)+20))
	u = *(*int32)(unsafe.Add(a, uint32(t)+72))
	if u == 50 {
		goto a
	}
	m.StepsLeft = b - 1
	v = Fn5141(m, c)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto c
	}
	if v != 0 {
		goto a
	}
	goto b
j:
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	k = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if 1 < uint32(k) {
		goto a
	}
	if k == 0 {
		goto b
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	if r != 48 {
		goto a
	}
	goto b
i:
	f = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.F64_eq(f, f) != 0 {
		n = f
		goto q
	}
	m.StepsLeft = b - 1
	Fn5112(m, 18)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto c
	}
	J = *(*float64)(unsafe.Add(a, uint32(c)))
	n = J
q:
	if base.F64_ne(n, float64(0)) != 0 {
		goto a
	}
	goto b
c:
	m.StepsLeft = b
	return 0
p:
	G = int32(*(*uint8)(unsafe.Add(a, _consts[121])))
	if G != 1 {
		e = d
		goto e
	}
	l = d
	goto d
}
func Fn4010(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, i, o, c, p, q, j, k, r, s, t, u, v, w, x int32
	var y, z, A, B, C, D, d, E, F, G, l, H, I, e int32
	var f, J, n float64
	g = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if h != 3 {
		goto f
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	o = int32(*(*uint8)(unsafe.Add(a, _consts[121])))
	if o == 1 {
		l = i
		goto d
	}
	e = i
e:
	m.StepsLeft = b
	return e
d:
	m.StepsLeft = b - 1
	H = Fn3659(m, l0, l)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto c
	}
	e = H
	goto e
f:
	if !(3 < uint32(h)) {
		m.StepsLeft = b
		return l1 + 28
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	c = g
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch p + -3 {
	case 0:
		goto a
	case 1:
		goto h
	case 2:
		goto i
	case 3:
		goto j
	case 4:
		goto k
	case 5:
		goto l
	case 6:
		goto m
	case 7:
		goto n
	default:
	}
b:
	d = l1 + 28
o:
	E = *(*int32)(unsafe.Add(a, _consts[69]))
	if E == 0 {
		goto p
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return F
a:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d = D
	goto o
h:
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	if C != 0 {
		goto a
	}
	goto b
k:
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	B = *(*int32)(unsafe.Add(a, uint32(A)+24))
	if B == 0 {
		goto b
	}
	goto a
n:
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	c = z + 8
	goto g
m:
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	y = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if y != 0 {
		goto a
	}
	goto b
l:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	t = *(*int32)(unsafe.Add(a, uint32(s)+20))
	u = *(*int32)(unsafe.Add(a, uint32(t)+72))
	if u == 50 {
		goto a
	}
	m.StepsLeft = b - 1
	v = Fn5141(m, c)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto c
	}
	if v != 0 {
		goto a
	}
	goto b
j:
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	k = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if 1 < uint32(k) {
		goto a
	}
	if k == 0 {
		goto b
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	if r != 48 {
		goto a
	}
	goto b
i:
	f = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.F64_eq(f, f) != 0 {
		n = f
		goto q
	}
	m.StepsLeft = b - 1
	Fn5112(m, 18)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto c
	}
	J = *(*float64)(unsafe.Add(a, uint32(c)))
	n = J
q:
	if base.F64_ne(n, float64(0)) != 0 {
		goto a
	}
	goto b
c:
	m.StepsLeft = b
	return 0
p:
	G = int32(*(*uint8)(unsafe.Add(a, _consts[121])))
	if G != 1 {
		e = d
		goto e
	}
	l = d
	goto d
}
func Fn4032(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, s, h, i, c, t, u, v, j, k, l, w, x, y, z, A int32
	var B, C, D, E, F, G, n, H, d, I, J, e, K, o, L, p int32
	var N, O, P, q int32
	var f, Q, r float64
	g = 3
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = l0 + s
	i = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if i == g {
		n = g
		goto e
	}
	if uint32(i) < 4 {
		n = 2
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	c = h
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch t + -3 {
	case 0:
		goto a
	case 1:
		goto h
	case 2:
		goto i
	case 3:
		goto j
	case 4:
		goto k
	case 5:
		goto l
	case 6:
		goto m
	case 7:
		goto n
	default:
	}
b:
	d = 2
c:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+I)+8)) = d
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = l0 + J
	K = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if K == 0 {
		goto f
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	L = *(*int32)(unsafe.Add(a, uint32(o)))
	p = L + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = p
	if p != 0 {
		goto f
	}
	N = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = b - 1
	Fn5094(m, N)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto d
	}
f:
	P = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = P
o:
	m.StepsLeft = b
	return q + 28
e:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+H)+8)) = n
	q = l1
	goto o
a:
	d = 3
	goto c
k:
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	G = *(*int32)(unsafe.Add(a, uint32(F)+24))
	if G == 0 {
		goto b
	}
	goto a
n:
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	c = E + 8
	goto g
m:
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	D = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if D == 0 {
		goto b
	}
	goto a
l:
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	y = *(*int32)(unsafe.Add(a, uint32(x)+20))
	z = *(*int32)(unsafe.Add(a, uint32(y)+72))
	if z == 50 {
		goto a
	}
	m.StepsLeft = b - 1
	A = Fn5141(m, c)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto d
	}
	if A == 0 {
		goto b
	}
	goto a
j:
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	k = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if 1 < uint32(k) {
		goto a
	}
	l = 2
	if k == 0 {
		d = l
		goto c
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	if w != 48 {
		goto a
	}
	d = l
	goto c
i:
	f = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.F64_eq(f, f) != 0 {
		r = f
		goto p
	}
	m.StepsLeft = b - 1
	Fn5112(m, 18)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto d
	}
	Q = *(*float64)(unsafe.Add(a, uint32(c)))
	r = Q
p:
	if base.F64_eq(r, float64(0)) != 0 {
		goto b
	}
	goto a
h:
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	if u != 0 {
		goto a
	}
	goto b
d:
	m.StepsLeft = b
	return 0
}
func Fn4033(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, h, e, o, p, q, c, r, s, t, i, j, k, u, v, w int32
	var x, y, z, A, B, C, D, E, d, F, G, f int32
	var g, H, l float64
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = l0 + n
	e = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if e != 3 {
		goto f
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+o)+8)) = 3
	f = l1
e:
	m.StepsLeft = b
	return f + 28
f:
	if 3 < uint32(e) {
		goto g
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+p)+8)) = 2
	if e != 0 {
		f = l1
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	m.StepsLeft = b - 1
	Fn3620(m, l0)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto c
	}
h:
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = G
	goto e
g:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	c = h
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch r + -3 {
	case 0:
		goto a
	case 1:
		goto j
	case 2:
		goto k
	case 3:
		goto l
	case 4:
		goto m
	case 5:
		goto n
	case 6:
		goto o
	case 7:
		goto p
	default:
	}
b:
	d = 2
d:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+F)+8)) = d
	goto h
c:
	m.StepsLeft = b
	return 0
a:
	d = 3
	goto d
m:
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	E = *(*int32)(unsafe.Add(a, uint32(D)+24))
	if E == 0 {
		goto b
	}
	goto a
p:
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	c = C + 8
	goto i
o:
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	B = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if B == 0 {
		goto b
	}
	goto a
n:
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	w = *(*int32)(unsafe.Add(a, uint32(v)+20))
	x = *(*int32)(unsafe.Add(a, uint32(w)+72))
	if x == 50 {
		goto a
	}
	m.StepsLeft = b - 1
	y = Fn5141(m, c)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto c
	}
	if y == 0 {
		goto b
	}
	goto a
l:
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	j = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if 1 < uint32(j) {
		goto a
	}
	k = 2
	if j == 0 {
		d = k
		goto d
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	if u != 48 {
		goto a
	}
	d = k
	goto d
k:
	g = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.F64_eq(g, g) != 0 {
		l = g
		goto q
	}
	m.StepsLeft = b - 1
	Fn5112(m, 18)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto c
	}
	H = *(*float64)(unsafe.Add(a, uint32(c)))
	l = H
q:
	if base.F64_eq(l, float64(0)) != 0 {
		goto b
	}
	goto a
j:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	if s != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn4049(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, g, v, o, h, w, x, y, i, j, e, k, p, z, A, B int32
	var d, C, q, r, l, n, f, D, c, s, E, F, G, t, H, I int32
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = l0 + u
	v = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	h = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(g+v<<2))) = h
	w = int32(*(*uint8)(unsafe.Add(a, uint32(o)+9)))
	if w == 0 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = x + 1
c:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	i = y + 1
	j = g
	e = 0
	k = 512
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if i != 0 {
		p = *(*int32)(unsafe.Add(a, uint32(j)))
		z = *(*int32)(unsafe.Add(a, uint32(p)+12))
		A = *(*int32)(unsafe.Add(a, uint32(p)+4))
		i = i + -1
		j = j + 4
		e = z + e
		k = k & A & 512
		goto d
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.StepsLeft = b - 1
	d = Fn5415(m, e&-8+24)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = e
	q = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(d))) = 1
	r = l0 + B
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(r))) = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = k | 22
	l = g
	n = q
	f = d + 16
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if uint32(D) < uint32(n) {
		goto f
	}
	c = *(*int32)(unsafe.Add(a, uint32(l)))
	s = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if s == 0 {
		goto g
	}
	base.MemoryCopy(m, f, c+16, s)
g:
	E = *(*int32)(unsafe.Add(a, uint32(c)+12))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if F&64 != 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	t = G + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = t
	if t != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn5416(m, c)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
b:
	l = l + 4
	n = n + 1
	f = f + E
	goto e
a:
	m.StepsLeft = b
	return 0
f:
	I = 0
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(I)
	m.StepsLeft = b
	return l1 + 28
}
func Fn4052(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, c, G, H, I, n, o, p, q, J, d, g, K, r, s, h int32
	var t, e, f, L, u, N, O, v, i, w, j, k, x, l, P, y int32
	var z, Q, A, R, S, T, B, C, U, V, W, X, Y, D, Z, E int32
	var aa, ab, ac int32
	_, _ = G, Y
	F = m.G0
	c = F - 16
	m.G0 = c
	G = 260
	H = *(*int32)(unsafe.Add(a, _consts[124]))
	I = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	n = l0 + I
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(n))) = H
	o = *(*int32)(unsafe.Add(a, _consts[124]))
	if o&-4438 == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[124])) = o & 4437
	p = *(*int32)(unsafe.Add(a, _consts[125]))
	if p != 0 {
		l = p
		goto f
	}
	q = *(*int32)(unsafe.Add(a, _consts[126]))
	J = *(*int32)(unsafe.Add(a, _consts[89]))
	d = *(*int32)(unsafe.Add(a, uint32(J)+76))
	g = *(*int32)(unsafe.Add(a, uint32(q)+16))
	K = *(*int32)(unsafe.Add(a, uint32(q)+12))
	r = *(*int32)(unsafe.Add(a, uint32(d)+8))
	s = *(*int32)(unsafe.Add(a, uint32(g+(K|r)<<2)))
	if s == -1 {
		goto d
	}
	h = g + s
	t = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if t == d {
		j = h
		goto e
	}
	e = h
	f = t
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	L = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if L != r {
		goto b
	}
	if f == 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(f)+12))
	N = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if u != N {
		goto b
	}
	m.StepsLeft = b - 1
	O = Fn7207(m, f+16, d+16, u)
	a = m.M
	b = m.StepsLeft
	if O == 0 {
		j = e
		goto e
	}
b:
	v = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if v == -1 {
		goto d
	}
	i = g + v
	w = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if w != d {
		e = i
		f = w
		goto g
	}
	j = i
e:
	k = j
h:
	if k == 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, _consts[125])) = x
	l = x
f:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l)+38)))
	if P != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, _consts[127]))
	if y != 0 {
		B = l
		C = y
		goto i
	}
	m.StepsLeft = b - 1
	z = Fn5393(m)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[127])) = z
	A = 0
	m.StepsLeft = b - 1
	Fn5199(m, z, 8, A, A)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto c
	}
	S = *(*int32)(unsafe.Add(a, _consts[125]))
	T = *(*int32)(unsafe.Add(a, _consts[127]))
	B = S
	C = T
i:
	U = *(*int32)(unsafe.Add(a, _consts[89]))
	V = *(*int32)(unsafe.Add(a, uint32(U)+76))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	m.StepsLeft = b - 1
	W = Fn5225(m, C, V, c)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto c
	}
	if W == 0 {
		goto a
	}
	Y = 576
	D = *(*int32)(unsafe.Add(a, _consts[125]))
	Z = *(*int32)(unsafe.Add(a, uint32(D)+20))
	*(*int32)(unsafe.Add(a, uint32(D)+24)) = Z
	E = *(*int32)(unsafe.Add(a, _consts[125]))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(E)+36)))
	*(*uint8)(unsafe.Add(a, uint32(E)+37)) = uint8(aa)
	ab = *(*int32)(unsafe.Add(a, _consts[125]))
	ac = 1
	*(*uint8)(unsafe.Add(a, uint32(ab)+38)) = uint8(ac)
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return l1 + 28
d:
	k = 0
	goto h
c:
	m.StepsLeft = b
	return 0
}
func Fn4080(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, e, v, w, x, y, f, z, A, g, B, j, C, k, D, E int32
	var F, G, h, l, n, H, c, o, p, I, J, d, K, L, q, N int32
	var i, O, r, P, s, Q, R, t int32
	var S int64
	u = m.G0
	e = u - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	y = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.StepsLeft = b - 1
	f = Fn3655(m, l0+4, w, e+12, x+y)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if f != 0 {
		goto d
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = l0 + A
	B = int32(*(*uint8)(unsafe.Add(a, uint32(g)+9)))
	if B == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(g)))
	C = *(*int32)(unsafe.Add(a, uint32(j)))
	k = C + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = k
	if k != 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(g)))
	m.StepsLeft = b - 1
	Fn5094(m, D)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
b:
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	t = F
e:
	m.G0 = e + 16
	m.StepsLeft = b
	return t
d:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = l0 + G
	l = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if l != 12 {
		c = h
		o = l
		goto f
	}
	n = *(*int32)(unsafe.Add(a, uint32(h)))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	c = n
	o = H
f:
	if o&255 != 10 {
		goto g
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	I = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = I + 1
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	q = J
h:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = l0 + N
	O = int32(*(*uint8)(unsafe.Add(a, uint32(i)+9)))
	if O == 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(i)))
	P = *(*int32)(unsafe.Add(a, uint32(r)))
	s = P + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = s
	if s != 0 {
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, uint32(i)))
	m.StepsLeft = b - 1
	Fn5094(m, Q)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
c:
	t = l1 + 28
	goto e
a:
	m.StepsLeft = b
	return 0
g:
	m.StepsLeft = b - 1
	d = Fn5391(m)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(d))) = 111669149698
	S = *(*int64)(unsafe.Add(a, uint32(c)))
	L = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = L
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = S
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	q = d
	goto h
}
func Fn4087(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Y, Z, A, B, C, e, n, aa, D, E, o, F, h, i, ab, G int32
	var ac, ad, H, p, I, q, r, J, f, s, ae, K, L, t, N, j int32
	var k, af, O, ag, ah, P, u, Q, v, w, ai, aj, R, g, ak, x int32
	var al, am, S, an, ao, ap, d, l, aq, T, ar, as, U, V, W, y int32
	var at, z, au, av, c, X, aw int32
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	A = *(*int32)(unsafe.Add(a, uint32(Y+Z)))
	if A != 0 {
		d = A
		goto d
	}
	B = *(*int32)(unsafe.Add(a, _consts[115]))
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	e = *(*int32)(unsafe.Add(a, uint32(C)+16))
	n = *(*int32)(unsafe.Add(a, uint32(B)+16))
	aa = *(*int32)(unsafe.Add(a, uint32(B)+12))
	D = *(*int32)(unsafe.Add(a, uint32(e)+8))
	E = *(*int32)(unsafe.Add(a, uint32(n+(aa|D)<<2)))
	if E == -1 {
		goto e
	}
	o = n + E
	F = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if F == e {
		q = o
		goto f
	}
	h = o
	i = F
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ab = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if ab != D {
		goto a
	}
	if i == 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if G != ac {
		goto a
	}
	m.StepsLeft = b - 1
	ad = Fn7207(m, i+16, e+16, G)
	a = m.M
	b = m.StepsLeft
	if ad == 0 {
		q = h
		goto f
	}
a:
	H = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if H == -1 {
		goto e
	}
	p = n + H
	I = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if I != e {
		h = p
		i = I
		goto k
	}
	q = p
f:
	r = q
l:
	if r != 0 {
		R = r
		goto g
	}
	J = *(*int32)(unsafe.Add(a, _consts[115]))
	f = *(*int32)(unsafe.Add(a, uint32(C)+32))
	s = *(*int32)(unsafe.Add(a, uint32(J)+16))
	ae = *(*int32)(unsafe.Add(a, uint32(J)+12))
	K = *(*int32)(unsafe.Add(a, uint32(f)+8))
	L = *(*int32)(unsafe.Add(a, uint32(s+(ae|K)<<2)))
	if L == -1 {
		goto h
	}
	t = s + L
	N = *(*int32)(unsafe.Add(a, uint32(t)+20))
	if N == f {
		v = t
		goto i
	}
	j = t
	k = N
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	af = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if af != K {
		goto b
	}
	if k == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(k)+12))
	ag = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if O != ag {
		goto b
	}
	m.StepsLeft = b - 1
	ah = Fn7207(m, k+16, f+16, O)
	a = m.M
	b = m.StepsLeft
	if ah == 0 {
		v = j
		goto i
	}
b:
	P = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if P == -1 {
		goto h
	}
	u = s + P
	Q = *(*int32)(unsafe.Add(a, uint32(u)+20))
	if Q != f {
		j = u
		k = Q
		goto m
	}
	v = u
i:
	w = v
n:
	if w != 0 {
		R = w
		goto g
	}
	m.StepsLeft = b - 1
	ai = Fn4055(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto c
	}
	m.StepsLeft = b
	return ai
d:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aq = *(*int32)(unsafe.Add(a, uint32(d)+44))
	T = l + aq + 3
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if ar == 1 {
		W = T
		goto o
	}
	as = *(*int32)(unsafe.Add(a, uint32(d)+56))
	U = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(U) < uint32(l) {
		goto p
	}
	V = l
q:
	W = as + T - V
o:
	y = W << 4
	at = *(*int32)(unsafe.Add(a, _consts[128]))
	z = *(*int32)(unsafe.Add(a, _consts[129]))
	if uint32(y) <= uint32(at-z) {
		goto r
	}
	m.StepsLeft = b - 1
	au = Fn3574(m, y)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto c
	}
	c = au
	X = 262144
s:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = X
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aw
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
	m.StepsLeft = b
	return l1 + 28
g:
	g = *(*int32)(unsafe.Add(a, uint32(R)))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if ak != 2 {
		goto j
	}
	x = *(*int32)(unsafe.Add(a, uint32(g)+36))
	if x&1 == 0 {
		S = x
		goto t
	}
	al = *(*int32)(unsafe.Add(a, _consts[130]))
	am = *(*int32)(unsafe.Add(a, uint32(al+x)))
	S = am
t:
	if S != 0 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn3646(m, g)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto c
	}
j:
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(ao+ap))) = g
	d = g
	goto d
e:
	r = 0
	goto l
h:
	w = 0
	goto n
c:
	m.StepsLeft = b
	return 0
p:
	V = U
	goto q
r:
	*(*int32)(unsafe.Add(a, _consts[129])) = z + y
	c = z
	X = 0
	goto s
}
func Fn4317(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Q, f, y, d, n, R, z, A, o, B, g, h, S, C, T, U int32
	var D, p, E, q, r, F, e, s, V, G, H, t, I, i, j, W int32
	var J, X, Y, K, u, L, v, w, N, c, Z, aa, ab, ac, k, ad int32
	var ae, l, O, P, af, ag, x, ah, ai, aj, ak, al int32
	Q = m.G0
	f = Q - 16
	m.G0 = f
	y = *(*int32)(unsafe.Add(a, _consts[131]))
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	n = *(*int32)(unsafe.Add(a, uint32(y)+16))
	R = *(*int32)(unsafe.Add(a, uint32(y)+12))
	z = *(*int32)(unsafe.Add(a, uint32(d)+8))
	A = *(*int32)(unsafe.Add(a, uint32(n+(R|z)<<2)))
	if A == -1 {
		goto e
	}
	o = n + A
	B = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if B == d {
		q = o
		goto f
	}
	g = o
	h = B
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	S = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if S != z {
		goto a
	}
	if h == 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(h)+12))
	T = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if C != T {
		goto a
	}
	m.StepsLeft = b - 1
	U = Fn7207(m, h+16, d+16, C)
	a = m.M
	b = m.StepsLeft
	if U == 0 {
		q = g
		goto f
	}
a:
	D = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if D == -1 {
		goto e
	}
	p = n + D
	E = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if E != d {
		g = p
		h = E
		goto k
	}
	q = p
f:
	r = q
l:
	if r != 0 {
		N = r
		goto m
	}
	if l1&2048 == 0 {
		goto g
	}
	F = *(*int32)(unsafe.Add(a, _consts[131]))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	s = *(*int32)(unsafe.Add(a, uint32(F)+16))
	V = *(*int32)(unsafe.Add(a, uint32(F)+12))
	G = *(*int32)(unsafe.Add(a, uint32(e)+8))
	H = *(*int32)(unsafe.Add(a, uint32(s+(V|G)<<2)))
	if H == -1 {
		goto h
	}
	t = s + H
	I = *(*int32)(unsafe.Add(a, uint32(t)+20))
	if I == e {
		v = t
		goto i
	}
	i = t
	j = I
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	W = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if W != G {
		goto b
	}
	if j == 0 {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(j)+12))
	X = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if J != X {
		goto b
	}
	m.StepsLeft = b - 1
	Y = Fn7207(m, j+16, e+16, J)
	a = m.M
	b = m.StepsLeft
	if Y == 0 {
		v = i
		goto i
	}
b:
	K = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if K == -1 {
		goto h
	}
	u = s + K
	L = *(*int32)(unsafe.Add(a, uint32(u)+20))
	if L != e {
		i = u
		j = L
		goto n
	}
	v = u
i:
	w = v
o:
	if w == 0 {
		goto g
	}
	N = w
m:
	c = *(*int32)(unsafe.Add(a, uint32(N)))
	if c != 0 {
		goto p
	}
g:
	Z = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(f))) = aa + 16
	m.StepsLeft = b - 1
	Fn5351(m, 0, 8565343, f)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	*(*int32)(unsafe.Add(a, uint32(l3+ac)+8)) = 0
d:
	m.G0 = f + 16
	m.StepsLeft = b
	return
p:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	ad = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	l = l3 + ae
	O = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(l))) = k
	if O&65280 == 0 {
		goto j
	}
	P = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if P&128 == 0 {
		goto q
	}
	if P&15 != 8 {
		goto r
	}
q:
	af = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = af + 1
j:
	x = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if x&4 == 0 {
		goto s
	}
	if x&16 != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = x | 16
	ah = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	Fn3605(m, c, ah)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto c
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aj & -17
	goto d
e:
	r = 0
	goto l
h:
	w = 0
	goto o
c:
	m.StepsLeft = b
	return
r:
	m.StepsLeft = b - 1
	Fn5099(m, l)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto c
	}
	goto j
s:
	ak = *(*int32)(unsafe.Add(a, uint32(l3)+40))
	al = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	*(*int32)(unsafe.Add(a, uint32(ak+al))) = c
	goto d
}
func Fn4405(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, g, u, v, c, j, w, d, k, l, f, n, x, o, y, z int32
	var A, B, p, C, e, D, E, h, F, q, G, H, i, I, r, J int32
	var s, K, L, N int32
	var O int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = l0 + t
	u = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if u != 10 {
		c = g
		goto e
	}
	v = *(*int32)(unsafe.Add(a, uint32(g)))
	c = v + 8
e:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	w = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	d = j + w
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	l = k + -1
	f = *(*int32)(unsafe.Add(a, uint32(j)+12))
	n = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if uint32(l) < uint32(n) {
		o = l
		goto f
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(f)+5)))
	if x&64 == 0 {
		goto b
	}
	o = n
f:
	y = *(*int32)(unsafe.Add(a, uint32(f)+28))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(y+o<<4)+11)))
	if z&2 == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn3614(m, f, k)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if B == 0 {
		goto g
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	C = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = C + 1
g:
	m.StepsLeft = b - 1
	e = Fn5391(m)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(e))) = 111669149697
	O = *(*int64)(unsafe.Add(a, uint32(c)))
	E = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = E
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(d))) = e
c:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = l0 + H
	I = int32(*(*uint8)(unsafe.Add(a, uint32(i)+9)))
	if I == 0 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(i)))
	J = *(*int32)(unsafe.Add(a, uint32(r)))
	s = J + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = s
	if s != 0 {
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(i)))
	m.StepsLeft = b - 1
	Fn5094(m, K)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
d:
	N = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return N + 28
b:
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	F = *(*int32)(unsafe.Add(a, uint32(c)+4))
	q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(d))) = h
	if q&65280 == 0 {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = G + 1
	goto c
a:
	m.StepsLeft = b
	return 0
}
func Fn4437(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var p, b, d, N, O, P, q, r, e, Q, j, h, f, R, S, s int32
	var T, U, t, k, u, V, v, w, g, x, y, z, A, B, C, D int32
	var E, W, X, F, l, G, H, n, Y, Z, I, aa, o, ab, i, ac int32
	var ad, J, ae, K, af, L, ag, ah int32
	var ai int64
	p = 0
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	N = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = N
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if O == p {
		q = p
		goto d
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	q = l0 + P
d:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l0
	r = *(*int32)(unsafe.Add(a, uint32(d)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	e = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Q = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(e) <= uint32(Q) {
		goto e
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+28))
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	f = *(*int32)(unsafe.Add(a, uint32(h)+20))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(h)+5)))
	if R&1 != 0 {
		goto f
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = S + f*28
f:
	s = j << 4
	T = *(*int32)(unsafe.Add(a, uint32(h)+44))
	U = *(*int32)(unsafe.Add(a, uint32(h)+56))
	t = T + U
	if t != f {
		goto g
	}
	k = b + s + 41
	u = f - j
h:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if V != 0 {
		goto c
	}
	v = u + 1
	if v != 0 {
		k = k + -16
		u = v
		goto h
	}
a:
	F = *(*int32)(unsafe.Add(a, uint32(d)+56))
	if uint32(F) <= uint32(e) {
		goto i
	}
	l = e<<4 + b + 56
	G = e - F
j:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = 0
	H = G + 1
	if H != 0 {
		l = l + 16
		G = H
		goto j
	}
i:
	n = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if n&1 == 0 {
		I = n
		goto k
	}
	Y = *(*int32)(unsafe.Add(a, _consts[130]))
	Z = *(*int32)(unsafe.Add(a, uint32(Y+n)))
	I = Z
k:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = I
	*(*int32)(unsafe.Add(a, _consts[72])) = b
	aa = *(*int32)(unsafe.Add(a, uint32(b)))
	o = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(o)+6)))
	if ab&260 != 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(o)+36))
	if i == 0 {
		goto b
	}
	if i&1 == 0 {
		J = i
		goto l
	}
	ac = *(*int32)(unsafe.Add(a, _consts[130]))
	ad = *(*int32)(unsafe.Add(a, uint32(ac+i)))
	J = ad
l:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if ae == 1 {
		goto m
	}
	K = 11164416
n:
	af = *(*int32)(unsafe.Add(a, uint32(K)))
	L = J + af<<2
	ag = *(*int32)(unsafe.Add(a, uint32(L)))
	if ag == 3 {
		goto b
	}
	m.StepsLeft = c - 1
	Fn384(m, b, L)
	a = m.M
	c = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto o
	}
b:
	m.StepsLeft = c
	return aa | 1
e:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	if X&1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = r + e*28
	goto a
c:
	W = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = W | 524288
	goto a
g:
	w = f - j
	g = b + s
	x = 0
p:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	y = g + (t-f)<<4
	z = 40
	A = g + z
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(y+z))) = B
	C = 32
	ai = *(*int64)(unsafe.Add(a, uint32(g+C)))
	*(*int64)(unsafe.Add(a, uint32(y+C))) = ai
	*(*int32)(unsafe.Add(a, uint32(A))) = 0
	D = B | x
	E = w + 1
	if E != 0 {
		w = E
		g = g + -16
		x = D
		goto p
	}
	if D&65280 == 0 {
		goto a
	}
	goto c
m:
	K = 11164420
	goto n
o:
	m.StepsLeft = c
	return 0
}
func Fn4446(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, p, c, e, q, f, r, s, g, t, u, v, d, h, w, x int32
	var i, y, z, A, B, C, D, E, F, G, l, H, I, j, J, n int32
	var K, o, L, N, O int32
	k = 0
	p = m.G0
	c = p - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = k
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	f = l0 + q
	r = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if r != 6 {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	d = k
	h = s
f:
	w = *(*int32)(unsafe.Add(a, uint32(e)+20))
	x = *(*int32)(unsafe.Add(a, uint32(w)+36))
	m.StepsLeft = b - 1
	i = m.T0[x].(func(*base.Module, int32, int32, int32, int32) int32)(m, e, h, 2, c)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if i == 0 {
		goto g
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if z != 15 {
		goto h
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if A == 0 {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+B)+8)) = 1
c:
	if d == 0 {
		goto b
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if F&64 != 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(d)))
	l = G + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = l
	if l != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn5416(m, d)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
b:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j = l0 + I
	J = int32(*(*uint8)(unsafe.Add(a, uint32(j)+9)))
	if J == 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(j)))
	K = *(*int32)(unsafe.Add(a, uint32(n)))
	o = K + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = o
	if o != 0 {
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(j)))
	m.StepsLeft = b - 1
	Fn5094(m, L)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
d:
	O = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = c + 16
	m.StepsLeft = b
	return O + 28
e:
	m.StepsLeft = b - 1
	g = Fn5118(m, f)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if g != 0 {
		d = g
		h = g
		goto f
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if u&6 == 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+v)+8)) = 0
	goto b
a:
	m.StepsLeft = b
	return 0
g:
	m.StepsLeft = b - 1
	Fn4442(m, e, h, c, l1, l0)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto c
h:
	C = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	Fn4003(m, i, C, l1, l0)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn4447(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, c, j, k, l, q, r, e, n, f, s, g, t, u, v, d int32
	var h, w, x, i, y, z, A, B, C, D, E, F, G, o, H, I int32
	p = m.G0
	c = p - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	k = l0 + j
	l = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if l != 0 {
		e = k
		n = l
		goto d
	}
	m.StepsLeft = b - 1
	Fn3627(m, j, l0)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = int32(*(*uint8)(unsafe.Add(a, _consts[122])))
	e = 11252440
	n = r
d:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if n&255 != 6 {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	d = 0
	h = s
f:
	w = *(*int32)(unsafe.Add(a, uint32(f)+20))
	x = *(*int32)(unsafe.Add(a, uint32(w)+36))
	m.StepsLeft = b - 1
	i = m.T0[x].(func(*base.Module, int32, int32, int32, int32) int32)(m, f, h, 2, c)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if i == 0 {
		goto g
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if z != 15 {
		goto h
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if A == 0 {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+B)+8)) = 1
c:
	if d == 0 {
		goto b
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if F&64 != 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(d)))
	o = G + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = o
	if o != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn5416(m, d)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
b:
	I = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = c + 16
	m.StepsLeft = b
	return I + 28
a:
	m.StepsLeft = b
	return 0
e:
	m.StepsLeft = b - 1
	g = Fn5118(m, e)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if g != 0 {
		d = g
		h = g
		goto f
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if u&6 == 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+v)+8)) = 0
	goto b
g:
	m.StepsLeft = b - 1
	Fn4442(m, f, h, c, l1, l0)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto c
h:
	C = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	Fn4003(m, i, C, l1, l0)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn4467(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, e, l, D, E, n, o, F, G, i, H, I, J, c, K, f int32
	var L, p, q, j, k, r, s, N, O, t, g, u, h, v, P, Q int32
	var d, R, S, w, T, x, y, U, z, V, A, B, W, X int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = l0 + C
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	switch l + -8 {
	case 0:
		goto h
	case 1:
		goto b
	case 2:
		goto i
	default:
	}
	if l != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn3620(m, l0)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto c
	}
b:
	d = 0
d:
	R = *(*int32)(unsafe.Add(a, _consts[69]))
	if R == 0 {
		goto j
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return S
i:
	P = *(*int32)(unsafe.Add(a, uint32(e)))
	e = P + 8
	goto g
h:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	E = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	n = *(*int32)(unsafe.Add(a, uint32(D+E)))
	if n != 0 {
		c = n
		goto k
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	F = *(*int32)(unsafe.Add(a, uint32(o)))
	G = *(*int32)(unsafe.Add(a, uint32(o)+16))
	m.StepsLeft = b - 1
	i = Fn4822(m, F, G, 128)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto c
	}
	if i == 0 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	J = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(I+J))) = i
	c = i
k:
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	f = *(*int32)(unsafe.Add(a, uint32(K)+16))
	if f != c {
		goto l
	}
	d = 1
	goto d
c:
	m.StepsLeft = b
	return 0
l:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if L&1 == 0 {
		goto m
	}
	p = *(*int32)(unsafe.Add(a, uint32(f)+268))
	if p != 0 {
		goto n
	}
	v = 0
o:
	d = v
	goto d
a:
	v = h
	goto o
m:
	t = f
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = *(*int32)(unsafe.Add(a, uint32(t)+8))
	u = base.B2i32(g == c)
	if g == c {
		h = u
		goto a
	}
	if g != 0 {
		t = g
		goto p
	}
	h = u
	goto a
n:
	q = p + 1
	j = 0
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = q + -1
	r = 0
	s = base.B2i32(k != r)
	if k == r {
		h = s
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(f)+284))
	O = *(*int32)(unsafe.Add(a, uint32(N+j)))
	if O != c {
		q = k
		j = j + 4
		goto q
	}
	h = s
	goto a
j:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if w == 18 {
		goto r
	}
	if w == 34 {
		goto s
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if d != 0 {
		goto t
	}
	x = 2
u:
	*(*int32)(unsafe.Add(a, uint32(l0+T)+8)) = x
	m.StepsLeft = b
	return l1 + 28
e:
	m.StepsLeft = b - 1
	W = Fn3659(m, l0, B)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto c
	}
	m.StepsLeft = b
	return W
f:
	m.StepsLeft = b
	return A
s:
	if d != 0 {
		goto v
	}
	m.StepsLeft = b
	return l1 + 56
r:
	if d == 0 {
		goto w
	}
	m.StepsLeft = b
	return l1 + 56
t:
	x = 3
	goto u
w:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	U = int32(*(*uint8)(unsafe.Add(a, _consts[121])))
	if U != 1 {
		A = y
		goto f
	}
	B = y
	goto e
v:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	V = int32(*(*uint8)(unsafe.Add(a, _consts[121])))
	if V == 1 {
		B = z
		goto e
	}
	A = z
	goto f
}
func Fn4488(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, i, v, w, e, j, x, f, y, c, k, l, z, n, A int32
	var B, C, D, E, F, o, G, d, H, I, p, J, q, r, K, s int32
	var L, t, u, N, O int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	h = l0 + g
	i = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if i != 0 {
		e = h
		j = i
		goto e
	}
	m.StepsLeft = b - 1
	Fn3627(m, g, l0)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = int32(*(*uint8)(unsafe.Add(a, _consts[122])))
	e = 11252440
	j = w
e:
	if j&255 != 6 {
		goto f
	}
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	c = 0
	k = x
g:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	z = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	n = z & 1
	A = *(*int32)(unsafe.Add(a, uint32(l)+20))
	B = *(*int32)(unsafe.Add(a, uint32(A)+40))
	m.StepsLeft = b - 1
	C = m.T0[B].(func(*base.Module, int32, int32, int32, int32) int32)(m, l, k, n, 0)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if E&64 != 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	o = F + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	if o != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn5416(m, c)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
b:
	d = base.B2i32(n == C)
h:
	H = *(*int32)(unsafe.Add(a, _consts[69]))
	if H == 0 {
		goto i
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return I
a:
	m.StepsLeft = b
	return 0
f:
	m.StepsLeft = b - 1
	f = Fn5118(m, e)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if f == 0 {
		d = 1
		goto h
	}
	c = f
	k = f
	goto g
i:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if p == 18 {
		goto j
	}
	if p == 34 {
		goto k
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if d != 0 {
		goto l
	}
	q = 3
m:
	*(*int32)(unsafe.Add(a, uint32(l0+J)+8)) = q
	m.StepsLeft = b
	return l1 + 28
c:
	m.StepsLeft = b - 1
	N = Fn3659(m, l0, u)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	m.StepsLeft = b
	return N
d:
	m.StepsLeft = b
	return t
k:
	if d == 0 {
		goto n
	}
	m.StepsLeft = b
	return l1 + 56
j:
	if d != 0 {
		goto o
	}
	m.StepsLeft = b
	return l1 + 56
l:
	q = 2
	goto m
o:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	K = int32(*(*uint8)(unsafe.Add(a, _consts[121])))
	if K != 1 {
		t = r
		goto d
	}
	u = r
	goto c
n:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	L = int32(*(*uint8)(unsafe.Add(a, _consts[121])))
	if L == 1 {
		u = s
		goto c
	}
	t = s
	goto d
}
func Fn4520(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, o, p, q, r, s, t, u, v, w, h, x, y, e, z, A int32
	var d, f, B, i, C, D, g, E, j, F, k, G, H, I, l, J int32
	var K, L, n int32
	var N int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c)+196)))
	if o&2 == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	p = Fn4515(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = b
	return p
d:
	m.StepsLeft = b - 1
	Fn5095(m, c+56)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5095(m, c+72)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(t)+5)))
	if u&16 == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn5342(m, 8, 8494328, 0)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
e:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = l0 + w
	N = *(*int64)(unsafe.Add(a, uint32(h)))
	x = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = x
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = N
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	e = l0 + y
	z = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if z != 10 {
		d = e
		goto f
	}
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	d = A + 8
f:
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	B = *(*int32)(unsafe.Add(a, uint32(d)+4))
	i = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = B
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = f
	if i&65280 == 0 {
		goto g
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = C + 1
g:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	g = l0 + D
	E = int32(*(*uint8)(unsafe.Add(a, uint32(g)+9)))
	if E == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(g)))
	F = *(*int32)(unsafe.Add(a, uint32(j)))
	k = F + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = k
	if k != 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(g)))
	m.StepsLeft = b - 1
	Fn5094(m, G)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
b:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(c)+80)))
	if I != 4 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+72))
	J = *(*int32)(unsafe.Add(a, uint32(c)+108))
	if l <= J {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = l
c:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if K == 0 {
		goto h
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	n = l0 + L
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = n
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 1
i:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	m.StepsLeft = b
	return 1
a:
	m.StepsLeft = b
	return 0
h:
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = 0
	goto i
}
func Fn4522(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, q, r, s, t, u, v, w, x, y, h, z, i, j, k, A int32
	var B, e, l, C, d, f, D, g, E, F, n, o, G, H, I, p int32
	var J int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+196)))
	if q&2 == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	r = Fn4515(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	m.StepsLeft = b
	return r
c:
	m.StepsLeft = b - 1
	Fn5095(m, c+56)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5095(m, c+72)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(v)+5)))
	if w&16 == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn5342(m, 8, 8494328, 0)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
d:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = l0 + y
	J = *(*int64)(unsafe.Add(a, uint32(h)))
	z = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = z
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = J
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j = l0 + i
	k = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if k != 0 {
		e = j
		l = k
		goto e
	}
	m.StepsLeft = b - 1
	Fn3627(m, i, l0)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = int32(*(*uint8)(unsafe.Add(a, _consts[122])))
	e = 11252440
	l = B
e:
	if l&255 != 10 {
		d = e
		goto f
	}
	C = *(*int32)(unsafe.Add(a, uint32(e)))
	d = C + 8
f:
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	D = *(*int32)(unsafe.Add(a, uint32(d)+4))
	g = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = D
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = f
	if g&65280 == 0 {
		n = g
		goto g
	}
	E = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = E + 1
	F = int32(*(*uint8)(unsafe.Add(a, uint32(c)+80)))
	n = F
g:
	if n&255 != 4 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+72))
	G = *(*int32)(unsafe.Add(a, uint32(c)+108))
	if o <= G {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = o
b:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if H == 0 {
		goto h
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	p = l0 + I
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = p
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = 1
i:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	m.StepsLeft = b
	return 1
a:
	m.StepsLeft = b
	return 0
h:
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = 0
	goto i
}
func Fn4565(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, c, t, i, u, v, w, x, j, e, y, g, z, A, B, C int32
	var D, E, F, G, k, H, l, d, n, o, p, I, h, q, J, f int32
	var K, r, L, N int32
	var O int64
	_ = D
	s = m.G0
	c = s - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	t = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	i = t & -4
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if u != 1 {
		goto a
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	switch v {
	case 0:
		goto f
	case 1:
		goto d
	default:
	}
a:
	m.StepsLeft = b - 1
	k = Fn3625(m, c+12, i, 0, l1, l0)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	if k != 0 {
		goto g
	}
	l = 11252440
h:
	d = l
c:
	n = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if n&65280 == 0 {
		f = d
		goto e
	}
	if n&255 != 10 {
		h = d
		goto i
	}
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	p = o + 8
	I = int32(*(*uint8)(unsafe.Add(a, uint32(o)+17)))
	if I == 0 {
		f = p
		goto e
	}
	h = p
i:
	q = *(*int32)(unsafe.Add(a, uint32(h)))
	J = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = J + 1
	f = h
e:
	O = *(*int64)(unsafe.Add(a, uint32(f)))
	K = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	r = l0 + K
	L = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = L
	*(*int64)(unsafe.Add(a, uint32(r))) = O
	N = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = c + 16
	m.StepsLeft = b
	return N + 28
d:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	j = x + i
	e = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if e == 0 {
		goto a
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if y != 0 {
		d = e
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(j+8)))
	z = *(*int32)(unsafe.Add(a, uint32(g)+28))
	if z&33554431 == 0 {
		d = e
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(g)+20))
	B = *(*int32)(unsafe.Add(a, uint32(A)+4))
	C = *(*int32)(unsafe.Add(a, uint32(g)+8))
	m.StepsLeft = b - 1
	D = Fn4906(m, C, c+12, c+8, 0)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = B + 16
	F = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = F
	m.StepsLeft = b - 1
	Fn5351(m, 0, 8453426, c)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	d = 11252440
	goto c
f:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 1 < uint32(w&15+-1) {
		goto a
	}
	goto d
b:
	m.StepsLeft = b
	return 0
g:
	l = k
	goto h
}
func Fn4625(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, d, y, z, e, f, g, j, k, A, l, n, B, o, C, D int32
	var E, c, h, i, F, p, G, q, H, I, J, K, r, L, s, t int32
	var N, u, O, v, w, P, Q int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + x
	y = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if y != 10 {
		e = d
		goto f
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	e = z + 8
f:
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	g = l0 + f
	j = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if j != 10 {
		l = g
		n = j
		goto g
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(k)+16)))
	l = k + 8
	n = A
g:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	o = n & 255
	if B == o {
		goto h
	}
	c = 0
	h = f
a:
	i = l0 + h
	F = int32(*(*uint8)(unsafe.Add(a, uint32(i)+9)))
	if F == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(i)))
	G = *(*int32)(unsafe.Add(a, uint32(p)))
	q = G + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = q
	if q != 0 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(i)))
	m.StepsLeft = b - 1
	Fn5094(m, H)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto c
	}
b:
	J = *(*int32)(unsafe.Add(a, _consts[69]))
	if J == 0 {
		goto i
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return K
h:
	if !(4 <= uint32(o)) {
		c = 1
		h = f
		goto a
	}
	m.StepsLeft = b - 1
	C = Fn5164(m, e, l)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D == 0 {
		E = *(*int32)(unsafe.Add(a, uint32(l1)+8))
		c = C
		h = E
		goto a
	}
c:
	m.StepsLeft = b
	return 0
i:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if r == 18 {
		goto j
	}
	if r == 34 {
		goto k
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if c != 0 {
		goto l
	}
	s = 2
m:
	*(*int32)(unsafe.Add(a, uint32(l0+L)+8)) = s
	m.StepsLeft = b
	return l1 + 28
d:
	m.StepsLeft = b - 1
	P = Fn3659(m, l0, w)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto c
	}
	m.StepsLeft = b
	return P
e:
	m.StepsLeft = b
	return v
k:
	if c != 0 {
		goto n
	}
	m.StepsLeft = b
	return l1 + 56
j:
	if c == 0 {
		goto o
	}
	m.StepsLeft = b
	return l1 + 56
l:
	s = 3
	goto m
o:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	N = int32(*(*uint8)(unsafe.Add(a, _consts[121])))
	if N != 1 {
		v = t
		goto e
	}
	w = t
	goto d
n:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	O = int32(*(*uint8)(unsafe.Add(a, _consts[121])))
	if O == 1 {
		w = u
		goto d
	}
	v = u
	goto e
}
func Fn4640(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, j, d, e, f, r, s, g, k, t, u, c, v, w, x, h int32
	var y, l, z, n, A, B, C, D, E, F, G, H, I, i, J, o int32
	var K, p, L, N, O int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	j = l0 + q
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 1
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if e&6 == 0 {
		goto e
	}
	if e != 2 {
		goto f
	}
	c = l0 + d
a:
	v = *(*int32)(unsafe.Add(a, _consts[69]))
	if v == 0 {
		goto g
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if w&6 == 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = l0 + x
	y = int32(*(*uint8)(unsafe.Add(a, uint32(h)+9)))
	if y == 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(h)))
	z = *(*int32)(unsafe.Add(a, uint32(l)))
	n = z + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = n
	if n != 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(h)))
	m.StepsLeft = b - 1
	Fn5094(m, A)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto c
	}
b:
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return C
e:
	if e == 8 {
		goto h
	}
	if e != 1 {
		c = 0
		goto a
	}
	c = d
	goto a
f:
	f = l0 + d
	r = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if r != 10 {
		c = f
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	c = s + 8
	goto a
h:
	g = l0 + d
	k = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if k == 0 {
		goto i
	}
	if k != 10 {
		c = g
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(g)))
	c = t + 8
	goto a
i:
	m.StepsLeft = b - 1
	Fn4129(m, d, l0)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u == 0 {
		c = 11252440
		goto a
	}
c:
	m.StepsLeft = b
	return 0
g:
	D = *(*int32)(unsafe.Add(a, _consts[132]))
	E = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	F = *(*int32)(unsafe.Add(a, uint32(D+E<<2)))
	m.StepsLeft = b - 1
	m.T0[F].(func(*base.Module, int32, int32))(m, j, c)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto c
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if H&6 == 0 {
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = l0 + I
	J = int32(*(*uint8)(unsafe.Add(a, uint32(i)+9)))
	if J == 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(i)))
	K = *(*int32)(unsafe.Add(a, uint32(o)))
	p = K + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = p
	if p != 0 {
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(i)))
	m.StepsLeft = b - 1
	Fn5094(m, L)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto c
	}
d:
	O = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return O + 28
}
func Fn4766(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, B, g, C, n, o, D, p, E, q, F, j, G, d, e, H int32
	var I, J, r, K, s, L, t, u, h, N, O, k, f, v, w, x int32
	var P, l, y, Q, i, R, z, S, T, U, V, W, A int32
	var X int64
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = l0 + B
	C = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	switch C + -7 {
	case 0:
		j = g
		goto b
	default:
		p = g
	case 3:
		goto g
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	E = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if E == 1 {
		goto i
	}
	q = 0
j:
	m.StepsLeft = b - 1
	Fn4169(m, p, c+q, l1, l0)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
c:
	W = *(*int32)(unsafe.Add(a, uint32(l0)))
	A = W
k:
	m.StepsLeft = b
	return A + 28
b:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if G != 4 {
		goto l
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	e = *(*int32)(unsafe.Add(a, uint32(j)))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if H&4 == 0 {
		goto m
	}
	I = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if uint32(I) <= uint32(d) {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(e)+16))
	r = J + d<<4
	K = int32(*(*uint8)(unsafe.Add(a, uint32(r)+8)))
	if K != 0 {
		f = r
		goto e
	}
d:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+U)+8)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	m.StepsLeft = b - 1
	Fn3609(m, d)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto c
g:
	n = *(*int32)(unsafe.Add(a, uint32(g)))
	o = n + 8
	D = int32(*(*uint8)(unsafe.Add(a, uint32(n)+16)))
	if D == 7 {
		j = o
		goto b
	}
	p = o
	goto h
i:
	q = 16
	goto j
a:
	m.StepsLeft = b
	return 0
l:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	m.StepsLeft = b - 1
	Fn4165(m, j, c, 1, l1, l0)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto c
e:
	v = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if v&65280 == 0 {
		i = f
		goto f
	}
	if v&255 != 10 {
		l = f
		goto n
	}
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	x = w + 8
	P = int32(*(*uint8)(unsafe.Add(a, uint32(w)+17)))
	if P == 0 {
		i = x
		goto f
	}
	l = x
n:
	y = *(*int32)(unsafe.Add(a, uint32(l)))
	Q = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = Q + 1
	i = l
f:
	X = *(*int64)(unsafe.Add(a, uint32(i)))
	R = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	z = l0 + R
	S = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = S
	*(*int64)(unsafe.Add(a, uint32(z))) = X
	A = l1
	goto k
m:
	s = *(*int32)(unsafe.Add(a, uint32(e)+16))
	L = *(*int32)(unsafe.Add(a, uint32(e)+12))
	t = s + (L|d)<<2
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	if u != -1 {
		goto p
	}
	k = 0
q:
	if k == 0 {
		goto d
	}
	f = k
	goto e
p:
	h = s + u
	N = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if N != d {
		goto r
	}
	O = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if O == 0 {
		k = h
		goto q
	}
r:
	t = h + 12
	goto o
}
func Fn4767(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, f, B, g, C, n, o, D, p, E, j, F, c, d, G, H int32
	var I, q, J, r, K, s, t, h, L, N, k, e, u, v, w, O int32
	var l, x, P, i, Q, y, R, S, T, U, V, z int32
	var W int64
	A = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	f = l0 + A
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = l0 + B
	C = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	switch C + -7 {
	case 0:
		j = g
		goto b
	default:
		p = g
	case 3:
		goto g
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	m.StepsLeft = b - 1
	Fn4169(m, p, f, l1, l0)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
c:
	V = *(*int32)(unsafe.Add(a, uint32(l0)))
	z = V
i:
	m.StepsLeft = b
	return z + 28
b:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if F != 4 {
		goto j
	}
	c = *(*int32)(unsafe.Add(a, uint32(f)))
	d = *(*int32)(unsafe.Add(a, uint32(j)))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if G&4 == 0 {
		goto k
	}
	H = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(H) <= uint32(c) {
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(d)+16))
	q = I + c<<4
	J = int32(*(*uint8)(unsafe.Add(a, uint32(q)+8)))
	if J != 0 {
		e = q
		goto e
	}
d:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+T)+8)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	m.StepsLeft = b - 1
	Fn3609(m, c)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto c
g:
	n = *(*int32)(unsafe.Add(a, uint32(g)))
	o = n + 8
	D = int32(*(*uint8)(unsafe.Add(a, uint32(n)+16)))
	if D == 7 {
		j = o
		goto b
	}
	p = o
	goto h
a:
	m.StepsLeft = b
	return 0
j:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	m.StepsLeft = b - 1
	Fn4165(m, j, f, 14, l1, l0)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto c
e:
	u = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if u&65280 == 0 {
		i = e
		goto f
	}
	if u&255 != 10 {
		l = e
		goto l
	}
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	w = v + 8
	O = int32(*(*uint8)(unsafe.Add(a, uint32(v)+17)))
	if O == 0 {
		i = w
		goto f
	}
	l = w
l:
	x = *(*int32)(unsafe.Add(a, uint32(l)))
	P = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = P + 1
	i = l
f:
	W = *(*int64)(unsafe.Add(a, uint32(i)))
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	y = l0 + Q
	R = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = R
	*(*int64)(unsafe.Add(a, uint32(y))) = W
	z = l1
	goto i
k:
	r = *(*int32)(unsafe.Add(a, uint32(d)+16))
	K = *(*int32)(unsafe.Add(a, uint32(d)+12))
	s = r + (K|c)<<2
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	if t != -1 {
		goto n
	}
	k = 0
o:
	if k == 0 {
		goto d
	}
	e = k
	goto e
n:
	h = r + t
	L = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if L != c {
		goto p
	}
	N = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if N == 0 {
		k = h
		goto o
	}
p:
	s = h + 12
	goto m
}
func Fn4779(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, l, n, d, o, p, c, q, r, e, s, h, i, t, u, v int32
	var w, j, f, k, x, b int32
	g = 0
	if l0&65536 == g {
		d = g
	} else {
		l = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
		n = *(*int32)(unsafe.Add(a, uint32(l<<2)+uint32(_consts[133])))
		d = n
	}
	if l0&131072 == 0 {
		c = d
	} else {
		o = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
		p = *(*int32)(unsafe.Add(a, uint32(o<<2)+uint32(_consts[133])))
		c = p + d*5
	}
	if uint32(l0) < 262144 {
		b = c
	} else {
		if l0&524288 == 0 {
			if l0&1048576 == 0 {
				if l0&262144 == 0 {
					if l0&16777216 == 0 {
						if l0&2097152 == 0 {
							if l0&33554432 == 0 {
								b = c
							} else {
								x = *(*int32)(unsafe.Add(a, _consts[3]))
								b = c<<1 | base.B2i32(x != -1)
							}
						} else {
							f = c * 3
							k = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
							if k == 34 {
								b = f + 2
							} else {
								if k != 18 {
									b = f
								} else {
									b = f + 1
								}
							}
						}
					} else {
						w = *(*int32)(unsafe.Add(a, uint32(l1)+16))
						j = 1
						b = w&j | c<<(uint(j)%32)
					}
				} else {
					u = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
					v = *(*int32)(unsafe.Add(a, uint32(u<<2)+uint32(_consts[133])))
					b = v + c*5
				}
			} else {
				t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
				b = c<<1 | base.B2i32(uint32(t) < 13)
			}
		} else {
			q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
			r = 0
			e = c<<1 | base.B2i32(q != r)
			s = *(*int32)(unsafe.Add(a, _consts[3]))
			if s != -1 {
				h = e + 2
			} else {
				h = e
			}
			if int32(uint32(l0&33554432)>>25) != 0 {
				i = h
			} else {
				i = e
			}
			b = i
		}
	}
	return b + l0&65535
}
func Fn4886(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	d := m.M
	var g, e, f, h, b, i, j, k, l, n, a int32
	_ = l
	g = m.G0
	e = g - 16
	m.G0 = e
	switch l1 + -321 {
	case 0:
		goto f
	case 1:
		goto g
	case 2:
		a = 32
		goto a
	case 3:
		goto h
	case 4:
		goto i
	case 5:
		goto j
	case 6:
		goto k
	case 7:
		goto l
	case 8:
		goto m
	case 9:
		goto n
	default:
	}
e:
	if 4 <= uint32(l0) {
		goto b
	}
	h = *(*int32)(unsafe.Add(d, uint32(l0<<2)+uint32(_consts[134])))
	b = h
c:
	i = 0
	j = *(*int32)(unsafe.Add(d, _consts[135]))
	*(*int32)(unsafe.Add(d, uint32(e)+4)) = b
	k = *(*int32)(unsafe.Add(d, uint32(l1<<2)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(d, uint32(e))) = k
	m.StepsLeft = c - 1
	l = Fn3405(m, j, 0, 8434029, e)
	d = m.M
	c = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto o
	}
	a = i
a:
	m.G0 = e + 16
	m.StepsLeft = c
	return a
b:
	b = 8466876
	goto c
h:
	f = 4
	if l0 != f {
		a = f
		goto a
	}
	goto b
d:
	b = 8405115
	goto c
k:
	switch l0 {
	case 0, 3:
		a = 4096
		goto a
	case 1:
		b = 8496501
		goto c
	case 2:
		goto d
	default:
		goto b
	}
l:
	switch l0 {
	case 0, 3:
		a = 2048
		goto a
	case 1:
		b = 8496501
		goto c
	case 2:
		goto d
	default:
		goto b
	}
m:
	switch l0 {
	case 0, 3:
		a = 1024
		goto a
	case 1:
		b = 8496501
		goto c
	case 2:
		goto d
	default:
		goto b
	}
f:
	if 2 <= uint32(l0) {
		goto e
	}
	a = 16
	goto a
g:
	if 2 <= uint32(l0) {
		goto e
	}
	a = 64
	goto a
n:
	switch l0 {
	case 0, 3:
		a = 128
		goto a
	case 1:
		b = 8496501
		goto c
	case 2:
		goto d
	default:
		goto b
	}
i:
	if l0 == 4 {
		goto b
	}
	a = 2
	goto a
j:
	if l0 == 4 {
		goto b
	}
	a = 1
	goto a
o:
	m.StepsLeft = c
	return 0
}
func Fn4897(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var U, f, z, A, e, V, W, B, X, Y, C, Z, aa, k, D, d int32
	var E, ab, ac, l, n, ad, F, o, G, g, h, ae, H, af, ag, I int32
	var p, J, q, K, ah, ai, L, aj, ak, r, al, am, an, c, s, N int32
	var ao, ap, t, u, aq, O, v, P, i, j, ar, Q, as, at, R, w int32
	var S, x, T, au, av, aw, ax, ay, az, y int32
	_, _, _, _ = ab, ao, aw, ay
	U = m.G0
	f = U - 16
	m.G0 = f
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, _consts[116]))
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(e)+17)))
	W = *(*int32)(unsafe.Add(a, _consts[137]))
	B = base.B2i32(V&4 == 0) | int32(uint32(W&32768)>>15)
	if B != 1 {
		goto k
	}
	m.StepsLeft = b - 1
	X = Fn5244(m, A, l0, z)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	k = X
d:
	if k != 0 {
		goto l
	}
	D = *(*int32)(unsafe.Add(a, _consts[116]))
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if E != 0 {
		l = E
		goto m
	}
	m.StepsLeft = b - 1
	ab = Fn5285(m, d)
	a = m.M
	b = m.StepsLeft
	ac = *(*int32)(unsafe.Add(a, uint32(d)+8))
	l = ac
m:
	n = *(*int32)(unsafe.Add(a, uint32(D)+16))
	ad = *(*int32)(unsafe.Add(a, uint32(D)+12))
	F = *(*int32)(unsafe.Add(a, uint32(n+(ad|l)<<2)))
	if F == -1 {
		goto e
	}
	o = n + F
	G = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if G == d {
		q = o
		goto f
	}
	g = o
	h = G
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ae = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if ae != l {
		goto b
	}
	if h == 0 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(h)+12))
	af = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if H != af {
		goto b
	}
	m.StepsLeft = b - 1
	ag = Fn7207(m, h+16, d+16, H)
	a = m.M
	b = m.StepsLeft
	if ag == 0 {
		q = g
		goto f
	}
b:
	I = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if I == -1 {
		goto e
	}
	p = n + I
	J = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if J != d {
		g = p
		h = J
		goto n
	}
	q = p
f:
	K = q
o:
	ah = *(*int32)(unsafe.Add(a, uint32(K)))
	m.StepsLeft = b - 1
	Fn3439(m, 64, ah)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
g:
	y = 0
h:
	m.G0 = f + 16
	m.StepsLeft = b
	return y
k:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(f))) = e
	m.StepsLeft = b - 1
	C = Fn5225(m, A, z, f)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if C != 0 {
		goto p
	}
	k = 0
	goto d
a:
	m.StepsLeft = b
	return 0
p:
	aa = *(*int32)(unsafe.Add(a, uint32(C)))
	k = aa
	goto d
l:
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if aj&8 == 0 {
		goto q
	}
	m.StepsLeft = b - 1
	Fn4898(m, e, L)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	y = e
	goto h
e:
	K = 0
	goto o
q:
	m.StepsLeft = b - 1
	r = Fn3089(m, e, l2, L)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if r == 0 {
		goto r
	}
	am = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	Fn4898(m, r, am)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	y = r
	goto h
r:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = *(*int32)(unsafe.Add(a, _consts[116]))
	if B == 0 {
		goto s
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if N != 0 {
		t = N
		goto t
	}
	m.StepsLeft = b - 1
	ao = Fn5285(m, c)
	a = m.M
	b = m.StepsLeft
	ap = *(*int32)(unsafe.Add(a, uint32(c)+8))
	t = ap
t:
	u = *(*int32)(unsafe.Add(a, uint32(s)+16))
	aq = *(*int32)(unsafe.Add(a, uint32(s)+12))
	O = *(*int32)(unsafe.Add(a, uint32(u+(aq|t)<<2)))
	if O == -1 {
		goto i
	}
	v = u + O
	P = *(*int32)(unsafe.Add(a, uint32(v)+20))
	if P == c {
		x = v
		goto j
	}
	i = v
	j = P
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ar = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if ar != t {
		goto c
	}
	if j == 0 {
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, uint32(j)+12))
	as = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if Q != as {
		goto c
	}
	m.StepsLeft = b - 1
	at = Fn7207(m, j+16, c+16, Q)
	a = m.M
	b = m.StepsLeft
	if at == 0 {
		x = i
		goto j
	}
c:
	R = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if R == -1 {
		goto i
	}
	w = u + R
	S = *(*int32)(unsafe.Add(a, uint32(w)+20))
	if S != c {
		i = w
		j = S
		goto u
	}
	x = w
j:
	T = x
v:
	au = *(*int32)(unsafe.Add(a, _consts[116]))
	av = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	aw = Fn5244(m, au, T, av)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto g
s:
	m.StepsLeft = b - 1
	ay = Fn5247(m, s, c)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto g
i:
	T = 0
	goto v
}
func Fn4972(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var r, d, s, g, t, u, v, w, x, y, z, A, B, C, b, D int32
	var i, E, F, j, G, H, I, h, k, l, J, K, L, N, O, n int32
	var o, P, Q, f, e, p, R, S, q, T, U, V, W int32
	r = m.G0
	d = r - 48
	m.G0 = d
	s = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	t = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	m.StepsLeft = c - 1
	u = Fn5049(m, t)
	a = m.M
	c = m.StepsLeft
	if u == 0 {
		goto e
	}
	v = int32(*(*uint16)(unsafe.Add(a, uint32(g)+2)))
	w = v | 32768
	*(*uint16)(unsafe.Add(a, uint32(g)+2)) = uint16(w)
e:
	m.StepsLeft = c - 1
	Fn5035(m, d+24, g, 512)
	a = m.M
	c = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn4960(m, d, s)
	a = m.M
	c = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if l4 == 0 {
		goto f
	}
	m.StepsLeft = c - 1
	z = Fn5046(m, l0, 173, d, 0)
	a = m.M
	c = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	b = z
g:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(b)+25)))
	if D != 1 {
		goto h
	}
	i = *(*int32)(unsafe.Add(a, _consts[138]))
	E = *(*int32)(unsafe.Add(a, uint32(i)+120))
	F = *(*int32)(unsafe.Add(a, uint32(b)+4))
	j = E + F<<4
	G = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if G == 6 {
		h = i
		goto i
	}
	m.StepsLeft = c - 1
	Fn5114(m, j)
	a = m.M
	c = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, _consts[138]))
	h = I
i:
	k = *(*int32)(unsafe.Add(a, uint32(h)+52))
	*(*int32)(unsafe.Add(a, uint32(h)+52)) = k + 12
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = k
h:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(d)+24)))
	if l != 1 {
		goto j
	}
	J = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+26)) = uint8(J)
	K = *(*int32)(unsafe.Add(a, uint32(d)+32))
	m.StepsLeft = c - 1
	L = Fn5004(m, K)
	a = m.M
	c = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = L
	O = int32(*(*uint8)(unsafe.Add(a, uint32(b)+25)))
	if O == 1 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, _consts[138]))
	o = *(*int32)(unsafe.Add(a, uint32(n)+52))
	*(*int32)(unsafe.Add(a, uint32(n)+52)) = o + 4
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = o
c:
	if l3 == 0 {
		goto d
	}
	switch l2 + -1 {
	case 0, 3:
		goto k
	default:
	}
d:
	f = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	if f == 173 {
		goto l
	}
	e = 3
m:
	switch l2 {
	default:
	case 1:
		goto n
	case 2:
		goto o
	case 3:
		goto p
	case 4:
		goto q
	case 5:
		goto r
	}
	p = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+27)) = uint8(p)
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(p)
b:
	m.G0 = d + 48
	m.StepsLeft = c
	return b
a:
	m.StepsLeft = c
	return 0
f:
	m.StepsLeft = c - 1
	B = Fn4918(m, l0, 173, d, 0)
	a = m.M
	c = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	b = B
	goto g
j:
	*(*uint8)(unsafe.Add(a, uint32(b)+26)) = uint8(l)
	P = *(*int32)(unsafe.Add(a, uint32(d)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = P
	goto c
k:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = Q | 1
	goto d
l:
	e = 1
	goto m
r:
	W = e*5 + f
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(W)
	goto b
q:
	V = e<<2 + f
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(V)
	goto b
p:
	q = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+27)) = uint8(q)
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(q)
	T = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	U = T + e*3
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(U)
	goto b
o:
	S = e<<1 + f
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(S)
	goto b
n:
	R = e + f
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(R)
	goto b
}
func Fn5011(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, f, B, C, e, D, E, F, g, h, G, u, i, j, k int32
	var v, w, x, y, z, l, H, I, J, n, o, K, L, N, p, q int32
	var r, O, P, Q, R, S, T, A, s, t, U, V int32
	_, _ = H, R
	c = l1
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if c == 0 {
		goto a
	}
	d = int32(*(*uint16)(unsafe.Add(b, uint32(c))))
	if d != 256 {
		goto f
	}
	f = *(*int32)(unsafe.Add(b, uint32(c)+8))
	B = int32(*(*uint16)(unsafe.Add(b, uint32(f))))
	if B != 64 {
		goto d
	}
	C = int32(*(*uint8)(unsafe.Add(b, uint32(f)+16)))
	if C != 6 {
		goto d
	}
	e = *(*int32)(unsafe.Add(b, uint32(f)+8))
	m.StepsLeft = a - 1
	D = Fn4908(m, e)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	if D != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(b, _consts[89]))
	g = *(*int32)(unsafe.Add(b, uint32(F)+84))
	if e == g {
		goto a
	}
	h = *(*int32)(unsafe.Add(b, uint32(e)+12))
	G = *(*int32)(unsafe.Add(b, uint32(g)+12))
	if h != G {
		goto g
	}
	u = 16
	i = 0
	if h == i {
		l = i
		goto e
	}
	j = e + u
	k = g + u
	v = h
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	w = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	x = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	if w != x {
		goto i
	}
	y = 1
	z = v + -1
	if z != 0 {
		j = j + y
		k = k + y
		v = z
		goto h
	}
	l = i
e:
	if l == 0 {
		goto a
	}
g:
	m.StepsLeft = a - 1
	H = Fn5237(m, l0, e)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto b
	}
a:
	m.StepsLeft = a
	return
j:
	if d&64 != 0 {
		goto a
	}
	A = 8
	s = int32(uint32(d) >> (uint(A) % 32))
	t = c + A
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if s == 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(b, uint32(t)))
	m.StepsLeft = a - 1
	Fn5011(m, l0, U)
	b = m.M
	a = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	s = s + -1
	t = t + 4
	goto k
f:
	if d&128 == 0 {
		goto l
	}
	n = 0
	o = c + 12
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	K = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if uint32(K) <= uint32(n) {
		goto a
	}
	L = *(*int32)(unsafe.Add(b, uint32(o)))
	m.StepsLeft = a - 1
	Fn5011(m, l0, L)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	n = n + 1
	o = o + 4
	goto m
d:
	J = 1
	*(*uint8)(unsafe.Add(b, uint32(l0)+44)) = uint8(J)
	c = f
	goto c
b:
	m.StepsLeft = a
	return
i:
	l = w - x
	goto e
l:
	switch d + -69 {
	case 0:
		goto n
	default:
	case 3:
		goto o
	}
	goto j
o:
	T = *(*int32)(unsafe.Add(b, uint32(c)+32))
	c = T
	goto c
n:
	p = *(*int32)(unsafe.Add(b, uint32(c)+28))
	if p == 0 {
		goto a
	}
	q = 0
	r = p + 12
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	O = *(*int32)(unsafe.Add(b, uint32(p)+8))
	if uint32(O) <= uint32(q) {
		goto a
	}
	P = *(*int32)(unsafe.Add(b, uint32(r)))
	Q = *(*int32)(unsafe.Add(b, uint32(P)+8))
	m.StepsLeft = a - 1
	R = Fn5237(m, l0, Q)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	q = q + 1
	r = r + 4
	goto p
}
func Fn5058(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, u, c, e, v, w, x, g, k, y, l, n, h, i, j, f int32
	var z, A, o, d, B, p, C, D, E, F, G, H, I, J, K, L int32
	var q, r, N, O, P, s, Q, R int32
	_, _ = J, Q
	t = 0
	u = m.G0
	c = u - 80
	m.G0 = c
	e = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	v = *(*int32)(unsafe.Add(a, _consts[139]))
	w = *(*int32)(unsafe.Add(a, uint32(l3)))
	x = *(*int32)(unsafe.Add(a, _consts[132]))
	g = t
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = x + g
	if k != 0 {
		goto d
	}
	l = -1
e:
	n = 0
	h = n
	i = l1 + 12
	j = n
	f = c
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if e != h {
		goto g
	}
	z = *(*int32)(unsafe.Add(a, _consts[138]))
	A = *(*int32)(unsafe.Add(a, uint32(z)+60))
	o = 0
	m.StepsLeft = b - 1
	d = Fn4976(m, l0, (e+-52)&255, o, o)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = v
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = l
	if e == 0 {
		goto b
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	*(*uint8)(unsafe.Add(a, uint32(d)+25)) = uint8(p)
	if p != 1 {
		goto h
	}
	m.StepsLeft = b - 1
	C = Fn4920(m, c|8)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	q = C
i:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = q
	if e == 1 {
		goto b
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	*(*uint8)(unsafe.Add(a, uint32(d)+26)) = uint8(r)
	if r != 1 {
		goto j
	}
	m.StepsLeft = b - 1
	N = Fn4920(m, c+32)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	s = N
k:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = s
	if uint32(e) < 3 {
		goto b
	}
	m.StepsLeft = b - 1
	Q = Fn4996(m, c+48)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
b:
	m.G0 = c + 80
	m.StepsLeft = b
	return A
d:
	y = *(*int32)(unsafe.Add(a, uint32(k)))
	if y == w {
		l = g >> 2
		goto e
	}
	g = g + 4
	goto c
h:
	L = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = L
	goto i
g:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(E) <= uint32(h) {
		goto l
	}
	F = *(*int32)(unsafe.Add(a, uint32(i)))
	m.StepsLeft = b - 1
	Fn4960(m, f, F)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
m:
	h = h + 1
	i = i + 4
	j = j + 16
	f = f + 24
	goto f
a:
	m.StepsLeft = b
	return 0
l:
	H = 1
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(H)
	I = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	m.StepsLeft = b - 1
	J = Fn3570(m, f+8, I+j)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto m
j:
	P = *(*int32)(unsafe.Add(a, uint32(c)+32))
	s = P
	goto k
}
func Fn5118(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, e, d, l, n, o, p, q, r, s, t, u, v, w, x, g int32
	var y, z, A, B, h, C, D, E, F, G, H, I, J, K, i, j int32
	var L, N, f, O, P, c int32
	var Q float64
	k = m.G0
	e = k - 48
	m.G0 = e
	d = l0
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch l {
	default:
	case 3:
		goto d
	case 4:
		goto e
	case 5:
		goto f
	case 6:
		goto g
	case 7:
		goto h
	case 8:
		goto i
	case 9:
		goto j
	case 10:
		goto k
	}
	n = *(*int32)(unsafe.Add(a, _consts[68]))
	c = n
a:
	m.G0 = e + 48
	m.StepsLeft = b
	return c
g:
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if O&64 != 0 {
		c = f
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = P + 1
	c = f
	goto a
k:
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	d = N + 8
	goto c
i:
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	C = *(*int32)(unsafe.Add(a, uint32(h)+20))
	D = *(*int32)(unsafe.Add(a, uint32(C)+72))
	m.StepsLeft = b - 1
	E = m.T0[D].(func(*base.Module, int32, int32, int32) int32)(m, h, e+32, 6)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	if E != 0 {
		goto l
	}
	G = *(*int32)(unsafe.Add(a, uint32(e)+32))
	c = G
	goto a
h:
	g = 0
	m.StepsLeft = b - 1
	Fn5342(m, 2, 8455113, g)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, _consts[69]))
	if z != 0 {
		c = g
		goto a
	}
	A = *(*int32)(unsafe.Add(a, _consts[89]))
	B = *(*int32)(unsafe.Add(a, uint32(A)+204))
	c = B
	goto a
f:
	Q = *(*float64)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	w = Fn5116(m, Q)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	c = w
	goto a
e:
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	u = Fn5115(m, t)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	c = u
	goto a
j:
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	q = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(e))) = q
	m.StepsLeft = b - 1
	r = Fn5314(m, 0, 8512805, e)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	c = r
	goto a
d:
	o = *(*int32)(unsafe.Add(a, _consts[140]))
	c = o
	goto a
b:
	m.StepsLeft = b
	return 0
l:
	H = *(*int32)(unsafe.Add(a, _consts[69]))
	if H != 0 {
		c = 0
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	J = *(*int32)(unsafe.Add(a, uint32(I)+16))
	K = *(*int32)(unsafe.Add(a, uint32(J)+4))
	i = 16
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = K + i
	j = 0
	m.StepsLeft = b - 1
	Fn5351(m, j, 8472027, e+i)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	c = j
	goto a
}
func Fn5123(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, e, c, l, n, o, p, q, r, s, t, u, v, w, x, y int32
	var z, A, h, B, C, D, E, i, F, G, H, I, j, J, g, K int32
	var L, f, N, O, d int32
	var P float64
	k = m.G0
	e = k - 48
	m.G0 = e
	c = l0
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch l {
	default:
	case 3:
		goto e
	case 4:
		goto f
	case 5:
		goto g
	case 6:
		goto h
	case 7:
		goto i
	case 8:
		goto j
	case 9:
		goto k
	case 10:
		goto l
	}
	n = *(*int32)(unsafe.Add(a, _consts[68]))
	d = n
a:
	m.G0 = e + 48
	m.StepsLeft = b
	return d
h:
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if N&64 != 0 {
		d = f
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = O + 1
	d = f
	goto a
l:
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	c = L + 8
	goto d
j:
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	B = *(*int32)(unsafe.Add(a, uint32(h)+20))
	C = *(*int32)(unsafe.Add(a, uint32(B)+72))
	m.StepsLeft = b - 1
	D = m.T0[C].(func(*base.Module, int32, int32, int32) int32)(m, h, e+32, 6)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	if D != 0 {
		goto m
	}
	g = e + 32
c:
	K = *(*int32)(unsafe.Add(a, uint32(g)))
	d = K
	goto a
i:
	m.StepsLeft = b - 1
	Fn5342(m, 2, 8455113, 0)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, _consts[89]))
	A = *(*int32)(unsafe.Add(a, uint32(z)+204))
	d = A
	goto a
g:
	P = *(*float64)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	w = Fn5116(m, P)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	d = w
	goto a
f:
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	u = Fn5115(m, t)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	d = u
	goto a
k:
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	q = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(e))) = q
	m.StepsLeft = b - 1
	r = Fn5314(m, 0, 8512805, e)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	d = r
	goto a
e:
	o = *(*int32)(unsafe.Add(a, _consts[140]))
	d = o
	goto a
b:
	m.StepsLeft = b
	return 0
m:
	i = 11253836
	F = *(*int32)(unsafe.Add(a, _consts[69]))
	if F != 0 {
		g = i
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	H = *(*int32)(unsafe.Add(a, uint32(G)+16))
	I = *(*int32)(unsafe.Add(a, uint32(H)+4))
	j = 16
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = I + j
	m.StepsLeft = b - 1
	Fn5351(m, 0, 8472027, e+j)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	g = i
	goto c
}
func Fn5162(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, c, j, d, k, l, e, f, n, o, p, g, q, r, s, t int32
	var u, v, w, x, y, z, A, h int32
	i = m.G0
	c = i - 16
	m.G0 = c
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	switch j + -1 {
	case 0, 1:
		goto c
	case 2:
		goto d
	default:
		h = l0
	case 5:
		goto e
	case 7:
		goto f
	case 8:
		goto g
	}
h:
	m.G0 = c + 16
	m.StepsLeft = b
	return h
a:
	h = l1
	goto h
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 0
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = *(*int32)(unsafe.Add(a, uint32(g)+20))
	r = *(*int32)(unsafe.Add(a, uint32(q)+72))
	m.StepsLeft = b - 1
	s = m.T0[r].(func(*base.Module, int32, int32, int32) int32)(m, g, l1, 19)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	if s != -1 {
		goto i
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	v = *(*int32)(unsafe.Add(a, uint32(u)+16))
	w = *(*int32)(unsafe.Add(a, uint32(v)+4))
	x = *(*int32)(unsafe.Add(a, _consts[141]))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(c))) = w + 16
	m.StepsLeft = b - 1
	Fn5342(m, 2, 8430646, c)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto b
	}
i:
	z = *(*int32)(unsafe.Add(a, _consts[69]))
	if z != 0 {
		goto j
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if A&254 == 4 {
		goto a
	}
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	goto a
g:
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = p
	goto a
e:
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = int32(*(*int8)(unsafe.Add(a, uint32(d)+16)))
	if 58 <= k {
		goto k
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)+12))
	e = 0
	m.StepsLeft = b - 1
	f = Fn5102(m, d+16, l, l1, l1, 1, e, e)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = f
	if f != 0 {
		goto a
	}
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	goto a
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	goto a
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	goto a
b:
	m.StepsLeft = b
	return 0
}
func Fn5234(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, h, d, e, F, G, H, I, J, K, L, N, O, i, p, P int32
	var j, q, Q, k, r, R, l, s, S, n, t, T, u, v, U, w int32
	var o, x, V, W, X, Y, Z, y, z, aa, A, ab, ac, ad, ae, af int32
	var ag, f, B, C, ah, D, g, ai, aj, ak, al, E, am, an int32
	var ao int64
	c = l1
	h = l2
	d = 5381
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(h) < 8 {
		goto k
	}
	e = 33
	F = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	G = int32(*(*int8)(unsafe.Add(a, uint32(c+1))))
	H = int32(*(*int8)(unsafe.Add(a, uint32(c+2))))
	I = int32(*(*int8)(unsafe.Add(a, uint32(c+3))))
	J = int32(*(*int8)(unsafe.Add(a, uint32(c+4))))
	K = int32(*(*int8)(unsafe.Add(a, uint32(c+5))))
	L = int32(*(*int8)(unsafe.Add(a, uint32(c+6))))
	N = int32(*(*int8)(unsafe.Add(a, uint32(c+7))))
	c = c + 8
	h = h + -8
	d = (((((((d*e+F)*e+G)*e+H)*e+I)*e+J)*e+K)*e+L)*e + N
	goto j
l:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if x&12 == 0 {
		goto b
	}
	if x&8 == 0 {
		goto m
	}
	m.StepsLeft = b - 1
	Fn5206(m, l0)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
c:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	z = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = y + z
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = aa + z
	A = l2&-8 + 24
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if ac&128 == 0 {
		goto n
	}
	m.StepsLeft = b - 1
	ad = Fn5420(m, A)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	f = ad
	B = 150
o:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(f))) = 1
	C = f + 16
	if l2 == 0 {
		goto p
	}
	base.MemoryCopy(m, C, l1, l2)
p:
	ah = 0
	*(*uint8)(unsafe.Add(a, uint32(C+l2))) = uint8(ah)
	D = y * 24
	g = ab + D
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = o
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ai & -17
	ao = *(*int64)(unsafe.Add(a, uint32(l3)))
	aj = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = aj
	*(*int64)(unsafe.Add(a, uint32(g))) = ao
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	al = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	E = (al | o) << 2
	am = *(*int32)(unsafe.Add(a, uint32(ak+E)))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = am
	an = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(an+E))) = D
	m.StepsLeft = b
	return g
k:
	switch h {
	default:
		w = d
	case 1:
		goto q
	case 2:
		n = c
		t = d
		goto d
	case 3:
		goto r
	case 4:
		k = c
		r = d
		goto e
	case 5:
		goto s
	case 6:
		i = c
		p = d
		goto f
	case 7:
		goto t
	}
u:
	o = w | -2147483648
	goto l
g:
	U = int32(*(*int8)(unsafe.Add(a, uint32(u))))
	w = v*33 + U
	goto u
d:
	T = int32(*(*int8)(unsafe.Add(a, uint32(n))))
	u = n + 1
	v = t*33 + T
	goto g
h:
	S = int32(*(*int8)(unsafe.Add(a, uint32(l))))
	n = l + 1
	t = s*33 + S
	goto d
e:
	R = int32(*(*int8)(unsafe.Add(a, uint32(k))))
	l = k + 1
	s = r*33 + R
	goto h
i:
	Q = int32(*(*int8)(unsafe.Add(a, uint32(j))))
	k = j + 1
	r = q*33 + Q
	goto e
f:
	P = int32(*(*int8)(unsafe.Add(a, uint32(i))))
	j = i + 1
	q = p*33 + P
	goto i
t:
	O = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	i = c + 1
	p = d*33 + O
	goto f
q:
	u = c
	v = d
	goto g
r:
	l = c
	s = d
	goto h
s:
	j = c
	q = d
	goto i
b:
	X = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(X) < uint32(Y) {
		goto c
	}
	m.StepsLeft = b - 1
	Fn5229(m, l0)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto c
m:
	m.StepsLeft = b - 1
	Fn5207(m, l0)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return 0
n:
	m.StepsLeft = b - 1
	af = Fn5415(m, A)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	f = af
	B = 22
	goto o
}
func Fn5293(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, f, A, o, B, C, D, g, E, p, F, q, r, h, G, d int32
	var i, H, j, k, l, s, t, u, v, w, n, x, I, y, J, K int32
	var L, N, c, O, P, Q, e int32
	_, _ = E, P
	z = m.G0
	f = z - 16
	m.G0 = f
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if A&64 == 0 {
		goto e
	}
	e = l0
a:
	m.G0 = f + 16
	m.StepsLeft = b
	return e
e:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if o != 0 {
		g = o
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	C = Fn5286(m, l0+16, B)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = C
	D = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g = D
f:
	E = 0
	p = *(*int32)(unsafe.Add(a, _consts[142]))
	F = *(*int32)(unsafe.Add(a, _consts[143]))
	q = p + (F|g)<<2
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	if r == -1 {
		goto h
	}
	h = p + r
	G = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if G != g {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(h)+20))
	i = *(*int32)(unsafe.Add(a, uint32(d)+12))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if i != H {
		goto b
	}
	j = 0
	if i == j {
		n = j
		goto c
	}
	k = d + 16
	l = l0 + 16
	s = i
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if t != u {
		goto j
	}
	v = 1
	w = s + -1
	if w != 0 {
		k = k + v
		l = l + v
		s = w
		goto i
	}
	n = j
c:
	if n == 0 {
		goto k
	}
b:
	q = h + 12
	goto g
h:
	K = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 2 <= uint32(K) {
		goto l
	}
	c = l0
m:
	*(*int32)(unsafe.Add(a, uint32(c))) = 1
	O = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = O | 320
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 6
	*(*int32)(unsafe.Add(a, uint32(f))) = c
	m.StepsLeft = b - 1
	P = Fn5228(m, 11253844, c, f)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto d
	}
	e = c
	goto a
k:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if x&64 != 0 {
		e = d
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)))
	y = I + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = y
	if y != 0 {
		e = d
		goto a
	}
	if x&128 == 0 {
		goto n
	}
	m.StepsLeft = b - 1
	Fn7239(m, l0)
	a = m.M
	b = m.StepsLeft
	e = d
	goto a
j:
	n = t - u
	goto c
n:
	m.StepsLeft = b - 1
	Fn5416(m, l0)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J == 0 {
		e = d
		goto a
	}
d:
	m.StepsLeft = b
	return 0
l:
	m.StepsLeft = b - 1
	L = Fn5295(m, l0, 1)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto d
	}
	c = L
	goto m
}
func Fn5313(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var r, d, s, t, i, u, j, k, l, b, v, e, w, x, h, y int32
	var z, f, A, n, o, p, q, B, C, g int32
	r = m.G0
	d = r - 16
	m.G0 = d
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 0
	s = *(*int32)(unsafe.Add(a, _consts[144]))
	m.StepsLeft = c - 1
	m.T0[s].(func(*base.Module, int32, int32, int32))(m, d+8, l1, l2)
	a = m.M
	c = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if i != 0 {
		goto e
	}
	u = *(*int32)(unsafe.Add(a, _consts[68]))
	g = u
a:
	m.G0 = d + 16
	m.StepsLeft = c
	return g
b:
	m.StepsLeft = c
	return 0
e:
	j = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if l0 == 0 {
		k = j
		goto c
	}
	if uint32(j) <= uint32(l0) {
		k = j
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = l0
	k = l0
c:
	l = 0
	*(*uint8)(unsafe.Add(a, uint32(i+k)+16)) = uint8(l)
	b = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if b == l {
		g = l
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)+12))
	e = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if !(uint32(e) < uint32(v)) {
		g = b
		goto a
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if w&64 != 0 {
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)))
	if x != 1 {
		goto d
	}
	m.StepsLeft = c - 1
	h = Fn5417(m, b, e&-8+24)
	a = m.M
	c = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = e
	z = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = z & -513
	g = h
	goto a
d:
	m.StepsLeft = c - 1
	f = Fn5415(m, e&-8+24)
	a = m.M
	c = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	n = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(e) < uint32(n) {
		goto f
	}
	o = n
g:
	p = o + 1
	if p == 0 {
		goto h
	}
	q = 16
	base.MemoryCopy(m, f+q, b+q, p)
h:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if B&64 != 0 {
		g = f
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = C + -1
	g = f
	goto a
f:
	o = e
	goto g
}
func Fn5350(m *base.Module) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, i, j, e, f, k, q, g, c, l, r, n, s, d, o, t int32
	var p, u, v, w int32
	h = *(*int32)(unsafe.Add(b, _consts[145]))
	if h == 0 {
		goto d
	}
	i = 0
	j = h
	e = i
	f = i
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	k = *(*int32)(unsafe.Add(b, _consts[146]))
	if uint32(f) < uint32(j) {
		goto f
	}
	m.StepsLeft = a - 1
	Fn5416(m, k)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(b, _consts[145])) = 0
d:
	m.StepsLeft = a
	return
f:
	g = *(*int32)(unsafe.Add(b, uint32(k+e)))
	c = *(*int32)(unsafe.Add(b, uint32(g)+8))
	l = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if l&64 != 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(b, uint32(c)))
	n = r + -1
	*(*int32)(unsafe.Add(b, uint32(c))) = n
	if n != 0 {
		goto c
	}
	if l&128 == 0 {
		goto g
	}
	m.StepsLeft = a - 1
	Fn7239(m, c)
	b = m.M
	a = m.StepsLeft
c:
	d = *(*int32)(unsafe.Add(b, uint32(g)+12))
	o = *(*int32)(unsafe.Add(b, uint32(d)+4))
	if o&64 != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(b, uint32(d)))
	p = t + -1
	*(*int32)(unsafe.Add(b, uint32(d))) = p
	if p != 0 {
		goto a
	}
	if o&128 == 0 {
		goto h
	}
	m.StepsLeft = a - 1
	Fn7239(m, d)
	b = m.M
	a = m.StepsLeft
a:
	m.StepsLeft = a - 1
	Fn5416(m, g)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v == 0 {
		w = *(*int32)(unsafe.Add(b, _consts[145]))
		j = w
		e = e + 4
		f = f + 1
		goto e
	}
b:
	m.StepsLeft = a
	return
g:
	m.StepsLeft = a - 1
	Fn5416(m, c)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	goto c
h:
	m.StepsLeft = a - 1
	Fn5416(m, d)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn5455(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var o, c, p, q, r, s, t, u, v, w, x, f, y, z, g, d int32
	var A, i, e int32
	var B, C, D, E, j, h, k, l, n int64
	o = m.G0
	c = o - 192
	m.G0 = c
	p = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if p != 0 {
		goto d
	}
	q = 0
	*(*uint8)(unsafe.Add(b, uint32(c)+139)) = uint8(q)
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	r = int32(*(*uint8)(unsafe.Add(b, uint32(c)+139)))
	if r != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	s = Fn1121(m, c+160, 32, c, 128)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s == -1 {
		goto c
	}
	B = *(*int64)(unsafe.Add(b, uint32(c)+184))
	h = B
f:
	k = *(*int64)(unsafe.Add(b, uint32(c)+176))
	l = *(*int64)(unsafe.Add(b, uint32(c)+168))
	n = *(*int64)(unsafe.Add(b, uint32(c)+160))
	if n != 0 {
		goto b
	}
	if l != 0 {
		goto b
	}
	if k != 0 {
		goto b
	}
	if h == 0 {
		goto e
	}
b:
	f = l0 + 8
	*(*int64)(unsafe.Add(b, uint32(f)+24)) = h
	*(*int64)(unsafe.Add(b, uint32(f)+16)) = k
	*(*int64)(unsafe.Add(b, uint32(f)+8)) = l
	*(*int64)(unsafe.Add(b, uint32(f))) = n
	y = 1
	*(*uint8)(unsafe.Add(b, uint32(l0))) = uint8(y)
d:
	z = *(*int32)(unsafe.Add(b, _consts[147]))
	g = l1
	d = l2
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if d == 0 {
		goto h
	}
	m.StepsLeft = a - 1
	m.T0[z].(func(*base.Module, int32, int32))(m, c, l0+8)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	i = 8
	if uint32(d) < uint32(i) {
		goto i
	}
	e = i
j:
	if e == 0 {
		goto k
	}
	base.MemoryCopy(m, g, c, e)
k:
	g = g + e
	d = d - e
	goto g
c:
	m.StepsLeft = a - 1
	C = Fn1384(m, c+139)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(c)+160)) = C
	m.StepsLeft = a - 1
	D = Fn1384(m, c+139)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(c)+168)) = D
	m.StepsLeft = a - 1
	E = Fn1384(m, c+139)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(c)+176)) = E
	m.StepsLeft = a - 1
	j = Fn1384(m, c+139)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x == 0 {
		*(*int64)(unsafe.Add(b, uint32(c)+184)) = j
		h = j
		goto f
	}
a:
	m.StepsLeft = a
	return
h:
	m.G0 = c + 192
	m.StepsLeft = a
	return
i:
	e = d
	goto j
}
func Fn5533(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var d, o, p, q, r, f, s, b, t, g, u, v, w, x, h, y int32
	var i, z, j, A, B, k, C, D, e, l, E, F, G, H, n, I int32
	var J, K, L int32
	var N int64
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if o != 118 {
		q = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
		r = int32(*(*uint8)(unsafe.Add(a, uint32(d)+6)))
		f = q<<8 | r
	} else {
		p = int32(*(*uint8)(unsafe.Add(a, _consts[148])))
		f = p
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = f
	s = *(*int32)(unsafe.Add(a, uint32(l1)+160))
	if s != 0 {
		b = *(*int32)(unsafe.Add(a, uint32(l1)+152))
		t = *(*int32)(unsafe.Add(a, uint32(l0)+84))
		g = 1
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = int32(uint32(t)>>(uint(g)%32)) + g
		u = *(*int32)(unsafe.Add(a, uint32(l0)+76))
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0 + 80
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = u
		v = *(*int32)(unsafe.Add(a, uint32(l1)+108))
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = v
		w = *(*int32)(unsafe.Add(a, uint32(l0)+56))
		x = *(*int32)(unsafe.Add(a, uint32(l1)+76))
		*(*int32)(unsafe.Add(a, uint32(b)+36)) = w - x
		h = *(*int32)(unsafe.Add(a, uint32(l0)))
		y = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
		i = 8
		z = int32(*(*uint8)(unsafe.Add(a, uint32(h)+2)))
		*(*int32)(unsafe.Add(a, uint32(b)+40)) = y<<(uint(i)%32) | z
		j = *(*int32)(unsafe.Add(a, uint32(l0)))
		A = int32(*(*uint8)(unsafe.Add(a, uint32(j)+3)))
		B = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
		*(*int32)(unsafe.Add(a, uint32(b)+44)) = A<<(uint(i)%32) | B
		k = *(*int32)(unsafe.Add(a, uint32(l0)))
		C = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
		if C != 118 {
			*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
			l = *(*int32)(unsafe.Add(a, uint32(l0)))
			E = int32(*(*uint8)(unsafe.Add(a, uint32(l)+7)))
			F = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
			*(*int32)(unsafe.Add(a, uint32(b)+48)) = E<<8 | F
			G = *(*int32)(unsafe.Add(a, uint32(l0)))
			*(*int32)(unsafe.Add(a, uint32(b)+56)) = G + 10
			H = *(*int32)(unsafe.Add(a, uint32(l2)))
			n = H + -11
		} else {
			D = int32(*(*uint8)(unsafe.Add(a, uint32(k)+5)))
			e = 0
			*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
			*(*int32)(unsafe.Add(a, uint32(b)+48)) = e
			*(*int32)(unsafe.Add(a, uint32(b)+4)) = D
			n = e
		}
		*(*int32)(unsafe.Add(a, uint32(b)+52)) = n
		N = *(*int64)(unsafe.Add(a, uint32(l0)+80))
		*(*int64)(unsafe.Add(a, uint32(l0)+80)) = -1
		I = *(*int32)(unsafe.Add(a, uint32(l1)+156))
		J = *(*int32)(unsafe.Add(a, uint32(l1)+160))
		m.StepsLeft = c - 1
		K = m.T0[J].(func(*base.Module, int32, int32) int32)(m, b, I)
		a = m.M
		c = m.StepsLeft
		L = m.ExcPending
		if L != 0 {
			m.StepsLeft = c
			return 0
		}
		*(*int64)(unsafe.Add(a, uint32(l0)+80)) = N
		*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
		m.StepsLeft = c
		return K
	}
	m.StepsLeft = c
	return 0
}
func Fn5569(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, s, c, l, t, n, i, u, v, o, w, x, p, q, y, j int32
	var z, A, r, B, C, e, f, g, h, D, E, d, F, G, H, I int32
	var J int32
	k = 0
	s = m.G0
	c = s - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = k
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if l&-2 == 2 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn3420(m, 2, 3)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	n = 0
	e = n
	f = k
	g = 1
	h = n
b:
	m.StepsLeft = b - 1
	Fn3421(m, g, f, 0, e, h)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
d:
	m.G0 = c + 16
	m.StepsLeft = b
	return
c:
	E = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	d = Fn5539(m, E)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if d != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto d
e:
	i = l0 + 48
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if u != 6 {
		goto g
	}
	v = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = v
h:
	p = l0 + 64
	q = 9
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if y == 7 {
		goto i
	}
	e = 6
	f = 2
	g = q
	h = p
	goto b
a:
	m.StepsLeft = b
	return
g:
	o = 1
	m.StepsLeft = b - 1
	w = Fn3453(m, i, c+12, o)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w != 0 {
		goto h
	}
	e = 4
	f = o
	g = 9
	h = i
	goto b
i:
	if l == 2 {
		goto c
	}
	j = l0 + 80
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if z == 4 {
		A = *(*int32)(unsafe.Add(a, uint32(j)))
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = A
		goto c
	}
	r = 3
	m.StepsLeft = b - 1
	B = Fn3446(m, j, c+8, r)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B != 0 {
		goto c
	}
	e = 0
	f = r
	g = q
	h = j
	goto b
f:
	G = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = G + 1
	H = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	Fn5570(m, d, p, l1, H)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = J + -1
	goto d
}
func Fn5690(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, e, j, o, p, q, g, k, l, i, n, f, c, d int32
	var r, s, t, u, v, w, x, y, z, A, B, C, D, E, F, G int64
	h = l1 + 104
	e = *(*int32)(unsafe.Add(a, uint32(l1)+96))
	j = h + e
	o = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	p = *(*int32)(unsafe.Add(a, uint32(l1)+100))
	q = o | int32(base.Ui32(int32(128))>>(uint(p&7)%32))
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(q)
	g = l1 + 64
	k = e + 1
	if e < 32 {
		goto c
	}
	if 62 < uint32(e) {
		goto a
	}
	l = 63 - e
	if l == 0 {
		goto a
	}
	base.MemoryFill(m, h+k, int32(0), l)
a:
	m.StepsLeft = b - 1
	Fn5689(m, l1)
	a = m.M
	b = m.StepsLeft
	i = 0
d:
	n = 32 - i
	if n == 0 {
		goto b
	}
	base.MemoryFill(m, h+i, int32(0), n)
b:
	r = *(*int64)(unsafe.Add(a, uint32(g)+24))
	*(*int64)(unsafe.Add(a, uint32(l1)+160)) = r
	s = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(l1)+152)) = s
	t = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(l1)+144)) = t
	u = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(l1)+136)) = u
	m.StepsLeft = b - 1
	Fn5689(m, l1)
	a = m.M
	b = m.StepsLeft
	f = 0
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if f == 64 {
		goto f
	}
	c = l0 + f
	d = l1 + f
	v = int64(*(*uint8)(unsafe.Add(a, uint32(d)+7)))
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(v)
	w = int64(*(*uint16)(unsafe.Add(a, uint32(d)+6)))
	*(*uint8)(unsafe.Add(a, uint32(c+1))) = uint8(w)
	x = *(*int64)(unsafe.Add(a, uint32(d)))
	y = int64(uint64(x) >> 40)
	*(*uint8)(unsafe.Add(a, uint32(c+2))) = uint8(y)
	z = int64(*(*uint32)(unsafe.Add(a, uint32(d)+4)))
	*(*uint8)(unsafe.Add(a, uint32(c+3))) = uint8(z)
	A = *(*int64)(unsafe.Add(a, uint32(d)))
	B = int64(uint64(A) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(c+4))) = uint8(B)
	C = *(*int64)(unsafe.Add(a, uint32(d)))
	D = int64(uint64(C) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(c+5))) = uint8(D)
	E = *(*int64)(unsafe.Add(a, uint32(d)))
	F = int64(uint64(E) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(c+6))) = uint8(F)
	G = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*uint8)(unsafe.Add(a, uint32(c+7))) = uint8(G)
	f = f + 8
	goto e
c:
	if e == 31 {
		goto b
	}
	i = k
	goto d
f:
	base.MemoryFill(m, l1, int32(0), int32(168))
	m.StepsLeft = b
	return
}
func Fn5798(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, c, s, t, D, E, F, d, e, o, G, H, I, J, K, u int32
	var v, L, w, x, N, O, h, i, j, p, k, l, n, q, P, Q int32
	var y, R, z, A, S, f, g, r, T, U, V, W, X, B int32
	C = m.G0
	c = C - 16
	m.G0 = c
	s = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+170)))
	t = 2
	D = int32(uint32(s) >> (uint(t) % 32))
	*(*uint8)(unsafe.Add(a, uint32(c)+7)) = uint8(D)
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+168)))
	F = E<<3&56 | s<<6 | 1
	*(*uint8)(unsafe.Add(a, uint32(c)+6)) = uint8(F)
	d = c + 8
	e = l1 + 32
	o = t
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if o != 0 {
		G = *(*int32)(unsafe.Add(a, uint32(e)))
		*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(G)
		H = *(*int32)(unsafe.Add(a, uint32(e)))
		I = int32(uint32(H) >> 8)
		*(*uint8)(unsafe.Add(a, uint32(d+1))) = uint8(I)
		J = int32(*(*uint16)(unsafe.Add(a, uint32(e)+2)))
		*(*uint8)(unsafe.Add(a, uint32(d+2))) = uint8(J)
		K = int32(*(*uint8)(unsafe.Add(a, uint32(e)+3)))
		*(*uint8)(unsafe.Add(a, uint32(d+3))) = uint8(K)
		u = 4
		d = d + u
		e = e + u
		o = o + -1
		goto c
	}
	v = 118
	L = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	w = int32(uint32(L)>>3) & 127
	if uint32(w) < uint32(v) {
		goto d
	}
	x = 246
e:
	m.StepsLeft = b - 1
	Fn5797(m, l1, 10374768, x-w)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5797(m, l1, c+6, 10)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	i = 16711680
	j = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	p = -16777216
	k = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	l = 65280
	n = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	q = 255
	P = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = h&i | j&p | k&l | n&q + P
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	y = 16
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = Q + ((h&q|j&l)<<(uint(y)%32) | int32(uint32(n&i|k&p)>>(uint(y)%32)))
	R = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	z = 8
	A = 24
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = R + ((h&l|j&i|k&q)<<(uint(z)%32) | int32(uint32(n)>>(uint(A)%32)))
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = S + (j<<(uint(A)%32) | int32(uint32(k&i|h&p|n&l)>>(uint(z)%32)))
	f = l0
	g = l1
	r = 4
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if r == 0 {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(T)
	U = *(*int32)(unsafe.Add(a, uint32(g)))
	V = int32(uint32(U) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(f+1))) = uint8(V)
	W = int32(*(*uint16)(unsafe.Add(a, uint32(g)+2)))
	*(*uint8)(unsafe.Add(a, uint32(f+2))) = uint8(W)
	X = int32(*(*uint8)(unsafe.Add(a, uint32(g)+3)))
	*(*uint8)(unsafe.Add(a, uint32(f+3))) = uint8(X)
	B = 4
	f = f + B
	g = g + B
	r = r + -1
	goto f
d:
	x = v
	goto e
a:
	m.StepsLeft = b
	return
b:
	base.MemoryFill(m, l1, int32(0), int32(176))
	m.G0 = c + 16
	m.StepsLeft = b
	return
	goto b
}
func Fn5802(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, c, s, t, A, B, C, d, e, k, D, E, F, G, H, u int32
	var v, I, w, x, J, K, h, l, i, n, j, o, L, p, q, N int32
	var O, P, Q, f, g, r, R, S, T, U, V, y int32
	z = m.G0
	c = z - 16
	m.G0 = c
	s = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+170)))
	t = 2
	A = int32(uint32(s) >> (uint(t) % 32))
	*(*uint8)(unsafe.Add(a, uint32(c)+7)) = uint8(A)
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+168)))
	C = B<<3&56 | s<<6 | 1
	*(*uint8)(unsafe.Add(a, uint32(c)+6)) = uint8(C)
	d = c + 8
	e = l1 + 32
	k = t
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if k != 0 {
		D = *(*int32)(unsafe.Add(a, uint32(e)))
		*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(D)
		E = *(*int32)(unsafe.Add(a, uint32(e)))
		F = int32(uint32(E) >> 8)
		*(*uint8)(unsafe.Add(a, uint32(d+1))) = uint8(F)
		G = int32(*(*uint16)(unsafe.Add(a, uint32(e)+2)))
		*(*uint8)(unsafe.Add(a, uint32(d+2))) = uint8(G)
		H = int32(*(*uint8)(unsafe.Add(a, uint32(e)+3)))
		*(*uint8)(unsafe.Add(a, uint32(d+3))) = uint8(H)
		u = 4
		d = d + u
		e = e + u
		k = k + -1
		goto c
	}
	v = 118
	I = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	w = int32(uint32(I)>>3) & 127
	if uint32(w) < uint32(v) {
		goto d
	}
	x = 246
e:
	m.StepsLeft = b - 1
	Fn5797(m, l1, 10374768, x-w)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5797(m, l1, c+6, 10)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	l = 520192
	i = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	n = 4032
	j = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	o = 63
	L = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = h&l | i&n | j&o + L
	p = 33030144
	q = -33554432
	N = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = int32(uint32(i&p|h&q|j&l)>>12) + N
	O = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = O + int32(uint32(i&l|h&p|j&n)>>6)
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = P + base.I32_rotl(i&o|h&n|j&q, int32(7))
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = Q + base.I32_rotl(i&q|h&o|j&p, int32(13))
	f = l0
	g = l1
	r = 5
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if r == 0 {
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(R)
	S = *(*int32)(unsafe.Add(a, uint32(g)))
	T = int32(uint32(S) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(f+1))) = uint8(T)
	U = int32(*(*uint16)(unsafe.Add(a, uint32(g)+2)))
	*(*uint8)(unsafe.Add(a, uint32(f+2))) = uint8(U)
	V = int32(*(*uint8)(unsafe.Add(a, uint32(g)+3)))
	*(*uint8)(unsafe.Add(a, uint32(f+3))) = uint8(V)
	y = 4
	f = f + y
	g = g + y
	r = r + -1
	goto f
d:
	x = v
	goto e
a:
	m.StepsLeft = b
	return
b:
	base.MemoryFill(m, l1, int32(0), int32(176))
	m.G0 = c + 16
	m.StepsLeft = b
	return
	goto b
}
func Fn5804(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, c, l, n, B, C, D, d, e, j, E, F, G, H, I, o int32
	var p, J, q, r, K, L, f, s, g, t, N, u, v, O, P, w int32
	var Q, x, R, S, y, h, i, k, T, U, V, W, X, z int32
	A = m.G0
	c = A - 16
	m.G0 = c
	l = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+170)))
	n = 2
	B = int32(uint32(l) >> (uint(n) % 32))
	*(*uint8)(unsafe.Add(a, uint32(c)+7)) = uint8(B)
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+168)))
	D = C<<3&56 | l<<6 | 1
	*(*uint8)(unsafe.Add(a, uint32(c)+6)) = uint8(D)
	d = c + 8
	e = l1 + 32
	j = n
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if j != 0 {
		E = *(*int32)(unsafe.Add(a, uint32(e)))
		*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(E)
		F = *(*int32)(unsafe.Add(a, uint32(e)))
		G = int32(uint32(F) >> 8)
		*(*uint8)(unsafe.Add(a, uint32(d+1))) = uint8(G)
		H = int32(*(*uint16)(unsafe.Add(a, uint32(e)+2)))
		*(*uint8)(unsafe.Add(a, uint32(d+2))) = uint8(H)
		I = int32(*(*uint8)(unsafe.Add(a, uint32(e)+3)))
		*(*uint8)(unsafe.Add(a, uint32(d+3))) = uint8(I)
		o = 4
		d = d + o
		e = e + o
		j = j + -1
		goto c
	}
	p = 118
	J = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	q = int32(uint32(J)>>3) & 127
	if uint32(q) < uint32(p) {
		goto d
	}
	r = 246
e:
	m.StepsLeft = b - 1
	Fn5797(m, l1, 10374768, r-q)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5797(m, l1, c+6, 10)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	s = 31
	g = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	t = 992
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = f&s | g&t + N
	u = 65011712
	v = -67108864
	O = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = int32(uint32(f&u|g&v)>>21) + O
	P = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	w = 2031616
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = P + int32(uint32(f&w|g&u)>>16)
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	x = 64512
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = Q + int32(uint32(f&x|g&w)>>10)
	R = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = R + int32(uint32(f&t|g&x)>>5)
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = 6
	*(*int32)(unsafe.Add(a, uint32(l1))) = S + base.I32_rotl(f&v|g&s, y)
	h = l0
	i = l1
	k = y
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if k == 0 {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(T)
	U = *(*int32)(unsafe.Add(a, uint32(i)))
	V = int32(uint32(U) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(h+1))) = uint8(V)
	W = int32(*(*uint16)(unsafe.Add(a, uint32(i)+2)))
	*(*uint8)(unsafe.Add(a, uint32(h+2))) = uint8(W)
	X = int32(*(*uint8)(unsafe.Add(a, uint32(i)+3)))
	*(*uint8)(unsafe.Add(a, uint32(h+3))) = uint8(X)
	z = 4
	h = h + z
	i = i + z
	k = k + -1
	goto f
d:
	r = p
	goto e
a:
	m.StepsLeft = b
	return
b:
	base.MemoryFill(m, l1, int32(0), int32(176))
	m.G0 = c + 16
	m.StepsLeft = b
	return
	goto b
}
func Fn5843(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, o, c, p, q, r, s, t, g, h, u, v, i, w, x, y int32
	var j, k, z, d, A, e, B, f, C, D, E, F, G, H, I, l int32
	_ = H
	n = 0
	o = m.G0
	c = o - 1056
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+1048)) = n
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	q = *(*int32)(unsafe.Add(a, _consts[149]))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 1052
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 1044
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c + 1048
	m.StepsLeft = b - 1
	r = Fn3462(m, p, 8568146, c)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == -1 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+1052))
	g = *(*int32)(unsafe.Add(a, uint32(t)))
	h = g + -12
	u = *(*int32)(unsafe.Add(a, uint32(h)))
	if u != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn3432(m, 1, 8398069, 0)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
b:
	m.G0 = c + 1056
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
d:
	i = *(*int32)(unsafe.Add(a, uint32(c)+1048))
	if i == 0 {
		goto e
	}
	w = *(*int32)(unsafe.Add(a, _consts[150]))
	m.StepsLeft = b - 1
	x = Fn4848(m, i, 8398149, w)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	d = x
c:
	A = *(*int32)(unsafe.Add(a, uint32(c)+1044))
	m.StepsLeft = b - 1
	e = Fn2969(m, A+16, 8515694, 8, 0, d)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if e == 0 {
		goto f
	}
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	f = Fn2930(m, e, c+16, 1024)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if f < 1 {
		goto h
	}
	D = *(*int32)(unsafe.Add(a, uint32(h)))
	E = *(*int32)(unsafe.Add(a, uint32(g+-16)))
	F = *(*int32)(unsafe.Add(a, uint32(E)+8))
	m.StepsLeft = b - 1
	m.T0[F].(func(*base.Module, int32, int32, int32))(m, D, c+16, f)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto g
e:
	j = *(*int32)(unsafe.Add(a, _consts[151]))
	if j != 0 {
		d = j
		goto c
	}
	m.StepsLeft = b - 1
	k = Fn2973(m)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[151])) = k
	d = k
	goto c
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
h:
	m.StepsLeft = b - 1
	H = Fn2924(m, e, 3)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if f != 0 {
		goto i
	}
	l = 3
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l
	goto b
i:
	l = 2
	goto j
}
func Fn5918(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, p, f, q, i, r, s, j, t, u, v, w, x, c, y, z int32
	var g, A, B, h, C, k, D, E, e, F, l, G, d, H, I, J int32
	var K, L, N, n, O int32
	_ = K
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if o == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn3419(m)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return
d:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	q = *(*int32)(unsafe.Add(a, uint32(f+-16)))
	if q != 0 {
		goto e
	}
	i = *(*int32)(unsafe.Add(a, _consts[69]))
	if i == 0 {
		goto f
	}
	r = *(*int32)(unsafe.Add(a, uint32(i)+16))
	s = *(*int32)(unsafe.Add(a, _consts[152]))
	if r == s {
		goto a
	}
f:
	j = 0
	m.StepsLeft = b - 1
	Fn5351(m, j, 8408976, j)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t == 0 {
		m.StepsLeft = b
		return
	}
b:
	m.StepsLeft = b
	return
e:
	m.StepsLeft = b - 1
	u = Fn5200(m)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = u
	w = int32(*(*uint8)(unsafe.Add(a, uint32(f+-24))))
	if w == 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(f+-32)))
	c = x + 48
	if c == 0 {
		goto a
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if y != 2 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if z == 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+68))
	if g&1 == 0 {
		h = g
		goto g
	}
	A = *(*int32)(unsafe.Add(a, _consts[130]))
	B = *(*int32)(unsafe.Add(a, uint32(A+g)))
	h = B
g:
	if h == 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+4))
	k = 28
	D = *(*int32)(unsafe.Add(a, uint32(c)+20))
	E = *(*int32)(unsafe.Add(a, uint32(c)+64))
	e = C<<17>>31&k + D*k + E + 16
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(e+8))))
	if F != 183 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	if l&6 == 0 {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(h)+16))
	d = G + l&-8
	H = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if H == 0 {
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(d)+20))
	m.StepsLeft = b - 1
	K = Fn5228(m, I, J, d)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if N == 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	O = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = O + 1
c:
	e = e + 28
	goto h
}
func Fn5944(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, d, y, c, z, A, B, C, D, E, F, G, H, I, i, J int32
	var j, K, e, k, l, n, g, L, N, O, f, o, p, q, r, s int32
	var t, P, Q, R, h, u, v, S, w, T, U, V, W int32
	_ = G
	x = m.G0
	d = x - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 1
	y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(a, uint32(y+-32)))
	z = *(*int32)(unsafe.Add(a, uint32(c)+48))
	A = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(d))) = d + 12
	B = *(*int32)(unsafe.Add(a, _consts[72]))
	m.StepsLeft = b - 1
	C = Fn3462(m, A, 8462900, d)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C == -1 {
		goto b
	}
	if z != 0 {
		goto c
	}
	E = 0
	F = *(*int32)(unsafe.Add(a, _consts[152]))
	m.StepsLeft = b - 1
	G = Fn3385(m, F, 8438707, E)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
b:
	m.G0 = d + 16
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
c:
	I = *(*int32)(unsafe.Add(a, uint32(c)+128))
	if I != 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+48))
	J = *(*int32)(unsafe.Add(a, uint32(i)+32))
	q = c
	r = J
	s = i + 32
e:
	t = 0
	*(*int32)(unsafe.Add(a, uint32(s))) = t
	h = q
	u = r
	v = t
f:
	S = *(*int32)(unsafe.Add(a, uint32(h)+48))
	*(*int32)(unsafe.Add(a, _consts[72])) = S
	w = 0
	T = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.StepsLeft = b - 1
	Fn3369(m, l1, w, T, w)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[72])) = B
	V = *(*int32)(unsafe.Add(a, uint32(h)+48))
	*(*int32)(unsafe.Add(a, uint32(V)+32)) = v
	W = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(W)+32)) = u
	goto b
g:
	P = *(*int32)(unsafe.Add(a, uint32(f)+48))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+176)) = 0
	R = *(*int32)(unsafe.Add(a, uint32(f)+48))
	*(*int32)(unsafe.Add(a, uint32(R)+32)) = c + 144
	h = f
	u = p
	v = Q
	goto f
d:
	j = *(*int32)(unsafe.Add(a, uint32(c)+140))
	if j != 0 {
		g = j
		goto h
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)+128))
	e = K
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = *(*int32)(unsafe.Add(a, uint32(e)+128))
	if k != 0 {
		e = k
		goto i
	}
	l = *(*int32)(unsafe.Add(a, uint32(e)+140))
	if l == 0 {
		goto j
	}
	n = 0
	*(*int32)(unsafe.Add(a, uint32(l)+140)) = n
	*(*int32)(unsafe.Add(a, uint32(e)+140)) = n
j:
	*(*int32)(unsafe.Add(a, uint32(e)+140)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = e
	g = e
h:
	L = *(*int32)(unsafe.Add(a, uint32(g)+48))
	if L != 0 {
		f = g
		goto k
	}
	m.StepsLeft = b - 1
	N = Fn3243(m, c)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	f = N
k:
	o = *(*int32)(unsafe.Add(a, uint32(c)+48))
	p = *(*int32)(unsafe.Add(a, uint32(o)+32))
	if c != f {
		goto g
	}
	q = f
	r = p
	s = o + 32
	goto e
}
func Fn5966(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var b, d, o, e, p, q, r, s, f, g, t, u, h, i, j, k int32
	var x, y, z, v, l, A, B, n, C, D int32
	var w int64
	_ = y
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = b & 262143
	if b&4194304 == 0 {
		goto f
	}
	if b&524288 != 0 {
		goto g
	}
	o = 11255600
h:
	h = o
	i = base.B2i32(d != 1022)
	j = 0
	k = 1
c:
	x = *(*int32)(unsafe.Add(a, uint32(h)))
	m.StepsLeft = c - 1
	y = Fn3473(m, l1, x)
	a = m.M
	c = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto d
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = c - 1
	l = Fn5389(m)
	a = m.M
	c = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto d
	}
	B = k & i & (l2 & j)
	*(*uint8)(unsafe.Add(a, uint32(l)+8)) = uint8(B)
	w = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(l))) = w
	*(*int32)(unsafe.Add(a, uint32(v+-16))) = l
	*(*int32)(unsafe.Add(a, uint32(v+-8))) = 5
	if b&16777216 == 0 {
		goto e
	}
	n = base.I32_wrap_i64(w)
	C = int32(*(*uint8)(unsafe.Add(a, uint32(n)+4)))
	if C&64 != 0 {
		goto e
	}
	D = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = D + 1
e:
	m.StepsLeft = c
	return
f:
	e = b & 262141
	if b&25165824 == 0 {
		goto i
	}
	if b&2097152 != 0 {
		goto a
	}
	p = base.B2i32(d != 1022)
	q = base.B2i32(b&25427967 != 2)
	if e == 0 {
		f = p
		g = q
		goto b
	}
	t = p
	u = q
j:
	h = 11255600
	i = t
	j = 0
	k = u
	goto c
g:
	o = 11255604
	goto h
b:
	h = 11255596
	i = f
	j = 1
	k = g
	goto c
k:
	r = base.B2i32(b&262143 != 2)
	s = 1
	if e&(e+-1) != 0 {
		t = s
		u = r
		goto j
	}
	f = s
	g = r
	goto b
a:
	f = base.B2i32(d != 1022)
	g = base.B2i32(b&25427967 != 2)
	goto b
i:
	if e == 12 {
		goto a
	}
	if d != 1022 {
		goto k
	}
	goto a
d:
	m.StepsLeft = c
	return
}
func Fn5995(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, c, D, E, F, G, d, o, H, I, p, J, K, q, L, j int32
	var N, r, e, f, O, s, t, k, l, u, v, P, Q, w, g, x int32
	var h, y, z, A, R, B, i, n, S, T, U, V, W, X, Y, Z int32
	var aa int32
	_ = Z
	C = m.G0
	c = C - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	D = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	m.StepsLeft = b - 1
	E = Fn3462(m, D, 8568159, c)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	if E == -1 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(a, uint32(G+-16)))
	if d != 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, _consts[69]))
	if o == 0 {
		goto f
	}
	H = *(*int32)(unsafe.Add(a, uint32(o)+16))
	I = *(*int32)(unsafe.Add(a, _consts[152]))
	if H == I {
		goto a
	}
f:
	p = 0
	m.StepsLeft = b - 1
	Fn5351(m, p, 8408976, p)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto b
	}
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b
	return
e:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if K&16 == 0 {
		goto g
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.StepsLeft = b - 1
	Fn3037(m, l1, d, q, q, 0)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	goto a
g:
	j = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if j != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn3433(m, 1, 8425388, 0)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	goto a
h:
	r = *(*int32)(unsafe.Add(a, uint32(j)))
	e = *(*int32)(unsafe.Add(a, uint32(r)+16))
	f = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if e == f {
		B = j
		i = r
		n = e
		goto i
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	if O&1 == 0 {
		goto j
	}
	s = *(*int32)(unsafe.Add(a, uint32(e)+268))
	if s != 0 {
		goto k
	}
	y = 0
l:
	if y == 0 {
		goto m
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	R = *(*int32)(unsafe.Add(a, uint32(A)+16))
	B = z
	i = A
	n = R
i:
	S = *(*int32)(unsafe.Add(a, _consts[153]))
	if n != S {
		goto d
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(d)+6)))
	if T&4 == 0 {
		goto d
	}
	U = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = U + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l1))) = i
	goto a
m:
	X = 0
	Y = *(*int32)(unsafe.Add(a, _consts[152]))
	m.StepsLeft = b - 1
	Z = Fn3385(m, Y, 8456713, X)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	goto a
c:
	y = h
	goto l
j:
	w = e
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = *(*int32)(unsafe.Add(a, uint32(w)+8))
	x = base.B2i32(g == f)
	if g == f {
		h = x
		goto c
	}
	if g != 0 {
		w = g
		goto n
	}
	h = x
	goto c
k:
	t = s + 1
	k = 0
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = t + -1
	u = 0
	v = base.B2i32(l != u)
	if l == u {
		h = v
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(e)+284))
	Q = *(*int32)(unsafe.Add(a, uint32(P+k)))
	if Q != f {
		t = l
		k = k + 4
		goto o
	}
	h = v
	goto c
d:
	V = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.StepsLeft = b - 1
	Fn3037(m, l1, d, V, n, B)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn6141(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var r, b, s, t, i, u, v, w, x, j, y, z, k, A, B, C int32
	var D, E, F, l, G, H, I, J, n, K, L, e, N, o, O, f int32
	var d, p, P, g, Q, R, q, S, T, U, V, h int32
	_, _, _, _ = w, C, I, U
	r = m.G0
	b = r - 64
	m.G0 = b
	if l0 != 0 {
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	t = *(*int32)(unsafe.Add(a, uint32(s)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = l4
	i = 16
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1 + i
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + i
	u = 0
	v = *(*int32)(unsafe.Add(a, _consts[152]))
	m.StepsLeft = c - 1
	w = Fn3405(m, v, u, 8428612, b)
	a = m.M
	c = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto b
	}
a:
	h = -1
c:
	m.G0 = b + 64
	m.StepsLeft = c
	return h
f:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if j&16 == 0 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	z = *(*int32)(unsafe.Add(a, uint32(y)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l4
	k = 16
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l1 + k
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = z + k
	A = 0
	B = *(*int32)(unsafe.Add(a, _consts[152]))
	m.StepsLeft = c - 1
	C = Fn3405(m, B, A, 8428525, b+48)
	a = m.M
	c = m.StepsLeft
	D = m.ExcPending
	if D == 0 {
		goto a
	}
b:
	m.StepsLeft = c
	return 0
g:
	if j&512 == 0 {
		goto h
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	F = *(*int32)(unsafe.Add(a, uint32(E)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l4
	l = 16
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l1 + l
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = F + l
	G = 0
	H = *(*int32)(unsafe.Add(a, _consts[152]))
	m.StepsLeft = c - 1
	I = Fn3405(m, H, G, 8428234, b+32)
	a = m.M
	c = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	goto a
h:
	n = 0
	K = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	L = *(*int32)(unsafe.Add(a, uint32(K)+24))
	if L == 1481 {
		h = n
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	N = 0
	o = *(*int32)(unsafe.Add(a, _consts[154]))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if O != 1 {
		goto i
	}
	if e != o {
		g = N
		goto d
	}
i:
	f = e
e:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	d = *(*int32)(unsafe.Add(a, uint32(f)+8))
	p = base.B2i32(d == 0)
	if d == 0 {
		g = p
		goto d
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if P != 1 {
		f = d
		goto e
	}
	if d == o {
		f = d
		goto e
	}
	g = p
d:
	if g != 0 {
		h = n
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l4
	q = 16
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = R + q
	S = 0
	T = *(*int32)(unsafe.Add(a, _consts[152]))
	m.StepsLeft = c - 1
	U = Fn3405(m, T, S, 8429814, b+q)
	a = m.M
	c = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn6143(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, j, u, K, L, v, N, w, O, x, P, e, f, y, c, Q int32
	var R, g, S, z, A, k, l, B, C, T, U, D, h, E, i, F int32
	var V, n, G, W, o, p, q, r, s, X, H, Y, Z, d, aa, ab int32
	var ac, ad, I, ae, af, ag, J int32
	t = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	j = *(*int32)(unsafe.Add(a, uint32(t+-16)))
	if j != 0 {
		goto g
	}
	u = *(*int32)(unsafe.Add(a, _consts[69]))
	if u == 0 {
		goto h
	}
	K = *(*int32)(unsafe.Add(a, uint32(u)+16))
	L = *(*int32)(unsafe.Add(a, _consts[152]))
	if K == L {
		goto c
	}
h:
	v = 0
	m.StepsLeft = b - 1
	Fn5351(m, v, 8408976, v)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto d
	}
	m.StepsLeft = b
	return
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b
	return
g:
	w = 1
	O = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if O == w {
		goto i
	}
	x = 1
	m.StepsLeft = b - 1
	Fn3420(m, x, x)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto d
	}
	e = 0
	o = e
	p = e
	q = e
	r = w
	s = e
f:
	m.StepsLeft = b - 1
	Fn3421(m, r, q, p, o, s)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X == 0 {
		m.StepsLeft = b
		return
	}
d:
	m.StepsLeft = b
	return
b:
	H = *(*int32)(unsafe.Add(a, uint32(j)))
	if H == 0 {
		goto e
	}
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(H)+4)))
	if Y&528 != 0 {
		goto e
	}
	Z = *(*int32)(unsafe.Add(a, uint32(f)))
	d = Z
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aa = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if aa&-1073741824 != 1073741824 {
		goto k
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(d)+15)))
	if ab&64 == 0 {
		I = d
		goto l
	}
	m.StepsLeft = b - 1
	ac = Fn108(m, d)
	a = m.M
	b = m.StepsLeft
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	I = ad
l:
	d = I
	goto j
i:
	f = l0 + 48
	y = t + -12
	c = *(*int32)(unsafe.Add(a, uint32(y)))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if Q != 8 {
		n = c
		goto m
	}
	if c == 0 {
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(f)))
	g = *(*int32)(unsafe.Add(a, uint32(R)+16))
	if g == c {
		goto b
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if S&1 == 0 {
		goto n
	}
	z = *(*int32)(unsafe.Add(a, uint32(g)+268))
	if z != 0 {
		goto o
	}
	F = 0
p:
	if F != 0 {
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(y)))
	n = V
m:
	G = 1
	if n != 0 {
		goto q
	}
	o = 18
	p = 0
	q = G
	r = 9
	s = f
	goto f
a:
	F = i
	goto p
n:
	D = g
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = *(*int32)(unsafe.Add(a, uint32(D)+8))
	E = base.B2i32(h == c)
	if h == c {
		i = E
		goto a
	}
	if h != 0 {
		D = h
		goto r
	}
	i = E
	goto a
o:
	A = z + 1
	k = 0
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = A + -1
	B = 0
	C = base.B2i32(l != B)
	if l == B {
		i = C
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(g)+284))
	U = *(*int32)(unsafe.Add(a, uint32(T+k)))
	if U != c {
		A = l
		k = k + 4
		goto s
	}
	i = C
	goto a
q:
	W = *(*int32)(unsafe.Add(a, uint32(n)+4))
	o = 0
	p = W + 16
	q = G
	r = 3
	s = f
	goto f
k:
	ae = *(*int32)(unsafe.Add(a, uint32(j)))
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = *(*int32)(unsafe.Add(a, uint32(d+af)+12))
	if ag&4 != 0 {
		goto t
	}
	J = 2
u:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = J
	goto c
t:
	J = 3
	goto u
}
func Fn6156(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, V, v, W, d, e, X, c, Y, Z, f, aa, w, x, i, j int32
	var y, z, ab, ac, A, g, B, h, C, ad, k, D, ae, l, n, o int32
	var p, q, af, ag, E, F, ah, ai, G, aj, ak, H, al, r, s, I int32
	var J, K, L, N, O, P, Q, R, S, T, am, U, t int32
	u = 1
	V = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if V == u {
		goto g
	}
	v = 1
	m.StepsLeft = b - 1
	Fn3420(m, v, v)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	d = 0
	l = d
	n = d
	o = u
	p = d
	q = d
d:
	m.StepsLeft = b - 1
	Fn3421(m, o, n, q, l, p)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	m.StepsLeft = b
	return
c:
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	E = *(*int32)(unsafe.Add(a, uint32(ag+-16)))
	if E != 0 {
		goto h
	}
	F = *(*int32)(unsafe.Add(a, _consts[69]))
	if F == 0 {
		goto i
	}
	ah = *(*int32)(unsafe.Add(a, uint32(F)+16))
	ai = *(*int32)(unsafe.Add(a, _consts[152]))
	if ah == ai {
		goto e
	}
i:
	G = 0
	m.StepsLeft = b - 1
	Fn5351(m, G, 8408976, G)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto b
	}
	m.StepsLeft = b
	return
g:
	e = l0 + 48
	X = 0
	c = *(*int32)(unsafe.Add(a, _consts[155]))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if Y != 8 {
		k = c
		goto j
	}
	if c == 0 {
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(e)))
	f = *(*int32)(unsafe.Add(a, uint32(Z)+16))
	if f == c {
		goto c
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if aa&1 == 0 {
		goto k
	}
	w = *(*int32)(unsafe.Add(a, uint32(f)+268))
	if w != 0 {
		goto l
	}
	C = 0
m:
	if C != 0 {
		goto c
	}
	ad = *(*int32)(unsafe.Add(a, _consts[155]))
	k = ad
j:
	D = 1
	if k != 0 {
		goto n
	}
	l = 18
	n = D
	o = 9
	p = e
	q = X
	goto d
b:
	m.StepsLeft = b
	return
a:
	C = h
	goto m
k:
	A = f
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = *(*int32)(unsafe.Add(a, uint32(A)+8))
	B = base.B2i32(g == c)
	if g == c {
		h = B
		goto a
	}
	if g != 0 {
		A = g
		goto o
	}
	h = B
	goto a
l:
	x = w + 1
	i = 0
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = x + -1
	y = 0
	z = base.B2i32(j != y)
	if j == y {
		h = z
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(f)+284))
	ac = *(*int32)(unsafe.Add(a, uint32(ab+i)))
	if ac != c {
		x = j
		i = i + 4
		goto p
	}
	h = z
	goto a
n:
	ae = *(*int32)(unsafe.Add(a, uint32(k)+4))
	l = 0
	n = D
	o = 3
	p = e
	q = ae + 16
	goto d
e:
	m.StepsLeft = b
	return
h:
	ak = *(*int32)(unsafe.Add(a, uint32(e)))
	H = *(*int32)(unsafe.Add(a, uint32(ak)+32))
	al = *(*int32)(unsafe.Add(a, uint32(H)+12))
	if al != 3 {
		P = 1
		goto q
	}
	r = H + 16
	s = 8408171
	I = 3
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if J != K {
		goto s
	}
	L = 1
	N = I + -1
	if N != 0 {
		r = r + L
		s = s + L
		I = N
		goto r
	}
	O = 0
t:
	P = base.B2i32(O != 0)
q:
	Q = 2
	R = *(*int32)(unsafe.Add(a, uint32(E)))
	if R == 0 {
		t = Q
		goto f
	}
	S = *(*int32)(unsafe.Add(a, uint32(R)+36))
	if S == 0 {
		t = Q
		goto f
	}
	T = 2
	am = *(*int32)(unsafe.Add(a, uint32(S+P<<(uint(T)%32))))
	if am != 0 {
		goto u
	}
	U = T
v:
	t = U
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = t
	goto e
s:
	O = J - K
	goto t
u:
	U = 3
	goto v
}
func Fn6165(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, c, p, q, r, h, i, s, t, j, u, v, w, k, x, y int32
	var e, g, z, A, d, B, f, C, l, n, D, E, F, G, H, I int32
	_ = H
	o = m.G0
	c = o - 16
	m.G0 = c
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if p == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn3419(m)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
e:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = *(*int32)(unsafe.Add(a, uint32(r+-16)))
	if h != 0 {
		goto f
	}
	i = *(*int32)(unsafe.Add(a, _consts[69]))
	if i == 0 {
		goto g
	}
	s = *(*int32)(unsafe.Add(a, uint32(i)+16))
	t = *(*int32)(unsafe.Add(a, _consts[152]))
	if s == t {
		goto b
	}
g:
	j = 0
	m.StepsLeft = b - 1
	Fn5351(m, j, 8408976, j)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return
f:
	m.StepsLeft = b - 1
	v = Fn5200(m)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = v
	k = *(*int32)(unsafe.Add(a, _consts[131]))
	x = *(*int32)(unsafe.Add(a, uint32(k)+20))
	y = *(*int32)(unsafe.Add(a, uint32(k)+16))
	e = y
	g = x * 24
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if g == 0 {
		goto b
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(e+8))))
	if z == 0 {
		goto d
	}
	A = *(*int32)(unsafe.Add(a, uint32(h)+84))
	d = *(*int32)(unsafe.Add(a, uint32(e)))
	B = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if A != int32(uint32(B)>>8) {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	C = *(*int32)(unsafe.Add(a, uint32(d)+4))
	l = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	if l&65280 == 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if n&128 == 0 {
		goto i
	}
	if n&15 != 8 {
		goto j
	}
i:
	D = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = D + 1
c:
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(d)+16))
	m.StepsLeft = b - 1
	H = Fn5226(m, F, G, c)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
d:
	e = e + 24
	g = g + -24
	goto h
j:
	m.StepsLeft = b - 1
	Fn5099(m, c)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn6274(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, c, n, o, d, h, p, i, q, r, s, t, u, f, j, v int32
	var w, x, y, z, A, B, C, D, E, F, k, G, e, H, I, g int32
	var J, K, L int32
	_, _, _, _ = r, x, E, K
	l = m.G0
	c = l - 16
	m.G0 = c
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if n == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn3419(m)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
e:
	m.G0 = c + 16
	m.StepsLeft = b
	return
d:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	h = Fn5200(m)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	i = d + -40
	q = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(c))) = q & 16842751
	m.StepsLeft = b - 1
	r = Fn5240(m, h, c)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(i)+3)))
	if t&1 == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
b:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	x = Fn5240(m, w, c)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	z = Fn3115(m, d)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	B = Fn5284(m, z, 1)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	E = Fn5240(m, D, c)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(d+-8)))
	G = *(*int32)(unsafe.Add(a, _consts[156]))
	if k == G {
		g = 1
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(k)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	H = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if H&64 != 0 {
		g = 6
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = I + 1
	g = 262
c:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	K = Fn5240(m, J, c)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L == 0 {
		goto e
	}
a:
	m.StepsLeft = b
	return
f:
	u = *(*int32)(unsafe.Add(a, uint32(d+-60)))
	f = *(*int32)(unsafe.Add(a, uint32(d+-64)))
	j = *(*int32)(unsafe.Add(a, uint32(d+-56)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	if j&65280 == 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = v + 1
	goto b
}
func Fn6397(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, c, A, B, C, g, D, r, E, F, G, H, I, J, K, L int32
	var k, N, s, O, P, l, t, f, n, o, Q, h, u, i, R, p int32
	var q, v, j, e, S, w, x, T, y, d, U, V, W, X, Y int32
	_, _, _ = K, V, X
	z = m.G0
	c = z - 48
	m.G0 = c
	A = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 36
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 40
	m.StepsLeft = b - 1
	B = Fn3462(m, A, 8389025, c+16)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	if B == -1 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	D = *(*int32)(unsafe.Add(a, uint32(g+-48)))
	if D != -1 {
		goto f
	}
	r = 0
	m.StepsLeft = b - 1
	Fn5351(m, r, 8507004, r)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto b
	}
c:
	m.G0 = c + 48
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b
	return
f:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(g+-39))))
	if F&1 != 0 {
		goto g
	}
	G = *(*int32)(unsafe.Add(a, uint32(g)+16))
	H = *(*int32)(unsafe.Add(a, uint32(G)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = H + 16
	I = 0
	J = *(*int32)(unsafe.Add(a, _consts[157]))
	m.StepsLeft = b - 1
	K = Fn3405(m, J, I, 8559127, c)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	goto c
g:
	k = *(*int32)(unsafe.Add(a, uint32(c)+36))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(k)+9)))
	if N == 0 {
		l = k
		goto h
	}
	s = *(*int32)(unsafe.Add(a, uint32(k)))
	O = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = O + 1
	P = *(*int32)(unsafe.Add(a, uint32(c)+36))
	l = P
h:
	t = *(*int32)(unsafe.Add(a, uint32(g+-16)))
	f = *(*int32)(unsafe.Add(a, uint32(c)+40))
	n = int32(*(*int8)(unsafe.Add(a, uint32(f)+16)))
	if 57 < n {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if 47 < n {
		goto i
	}
	if n != 45 {
		goto d
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(f)+17)))
	if uint32((Q+-58)&255) < 246 {
		goto d
	}
i:
	h = f + 16
	u = c + 44
	i = 0
	R = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	p = base.B2i32(R == 45)
	q = int32(*(*int8)(unsafe.Add(a, uint32(h+p))))
	if uint32(o) < 2 {
		goto j
	}
	if q == 48 {
		d = i
		goto a
	}
j:
	v = o - p
	if 10 < v {
		d = i
		goto a
	}
	if q < 51 {
		goto k
	}
	if v == 10 {
		d = i
		goto a
	}
k:
	j = p + 1
	e = q + -48
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = e
	if o != j {
		goto m
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if S != 45 {
		goto n
	}
	w = 0
	if e+-1 < w {
		d = w
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = 0 - e
e:
	d = 1
a:
	if d == 0 {
		goto d
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)+44))
	m.StepsLeft = b - 1
	V = Fn5242(m, t, U, l)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	goto c
d:
	m.StepsLeft = b - 1
	X = Fn5226(m, t, f, l)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	goto c
m:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(h+j))))
	y = (T + -48) & 255
	if 9 < uint32(y) {
		d = i
		goto a
	}
	j = j + 1
	e = e*10 + y
	goto l
n:
	x = 0
	if e < x {
		d = x
		goto a
	}
	goto e
	goto e
}
func Fn6461(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, j, e, r, f, s, t, u, k, c, v, d, w, l, n, x int32
	var y, z, h, A, B, g, C, o, D, E, F, G, i, p, H, I int32
	var J, K, L, N int32
	_ = L
	q = m.G0
	j = 16
	e = q - j
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 1
	r = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	f = l1 + j
	s = *(*int32)(unsafe.Add(a, _consts[151]))
	m.StepsLeft = b - 1
	t = Fn2965(m, f, 8, s)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = t
	k = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if uint32(k) < 2 {
		goto d
	}
	c = k + -1
	v = int32(*(*uint8)(unsafe.Add(a, uint32(f+c))))
	if v != 47 {
		goto d
	}
	m.StepsLeft = b - 1
	d = Fn5415(m, c&-8+24)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	l = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	n = d + 16
	if c == l {
		goto g
	}
	base.MemoryCopy(m, n, f, c)
g:
	x = 0
	*(*uint8)(unsafe.Add(a, uint32(n+c))) = uint8(x)
	h = d
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = h
	A = *(*int32)(unsafe.Add(a, _consts[69]))
	if A != 0 {
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if B == 0 {
		goto f
	}
	g = l0 + 64
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	Fn6463(m, l0)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if r&4096 == 0 {
		goto b
	}
	o = 0
	D = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if D != 46 {
		i = o
		goto c
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if E != 0 {
		goto i
	}
	p = 1
j:
	if p != 0 {
		goto h
	}
b:
	m.G0 = e + 16
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
d:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if y&64 != 0 {
		h = l1
		goto e
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = z + 1
	h = l1
	goto e
f:
	H = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(H)
	I = *(*int32)(unsafe.Add(a, _consts[69]))
	if I != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = f
	J = 0
	K = *(*int32)(unsafe.Add(a, _consts[158]))
	m.StepsLeft = b - 1
	L = Fn3405(m, K, J, 8565288, e)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto b
c:
	p = i
	goto j
i:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if F != 46 {
		i = o
		goto c
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	i = base.B2i32(G == 0)
	goto c
}
func Fn6468(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var l, c, d, n, o, p, q, h, r, s, t, i, u, e, v, w int32
	var x, y, j, z, g, A, B, C, D, E, F, G, H, I, J, k int32
	var K, f, L, N int32
	_, _, _, _ = v, A, I, L
	l = m.G0
	c = l - 48
	m.G0 = c
	d = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	n = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = c + 28
	m.StepsLeft = a - 1
	o = Fn3462(m, n, 8466404, c+16)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o == -1 {
		goto b
	}
	q = *(*int32)(unsafe.Add(b, uint32(d)+uint32(_consts[159])))
	if q != 0 {
		goto d
	}
	h = 0
	m.StepsLeft = a - 1
	Fn5351(m, h, 8499515, h)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
b:
	m.G0 = c + 48
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
d:
	s = *(*int32)(unsafe.Add(b, uint32(d)+uint32(_consts[160])))
	t = *(*int32)(unsafe.Add(b, uint32(c)+28))
	if s <= t {
		goto c
	}
	i = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	u = *(*int32)(unsafe.Add(b, uint32(i)+16))
	e = 0
	m.StepsLeft = a - 1
	v = Fn349(m, i, u, d+-4116, 8498139, 6, e, e, e, e)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	x = *(*int32)(unsafe.Add(b, uint32(d)+uint32(_consts[160])))
	y = *(*int32)(unsafe.Add(b, uint32(c)+28))
	if y <= x {
		goto b
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	z = *(*int32)(unsafe.Add(b, uint32(j)+16))
	g = 0
	m.StepsLeft = a - 1
	A = Fn349(m, j, z, d+-4108, 8499134, 5, c+32, g, g, g)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	C = Fn5140(m, c+32)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn5095(m, c+32)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if C != 0 {
		goto e
	}
	F = *(*int32)(unsafe.Add(b, uint32(c)+28))
	*(*int32)(unsafe.Add(b, uint32(c))) = F
	G = 0
	H = *(*int32)(unsafe.Add(b, _consts[161]))
	m.StepsLeft = a - 1
	I = Fn3405(m, H, G, 8490915, c)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto b
e:
	k = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	K = *(*int32)(unsafe.Add(b, uint32(k)+16))
	f = 0
	m.StepsLeft = a - 1
	L = Fn349(m, k, K, d+-4112, 8398185, 4, f, f, f, f)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn6545(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var d, n, b, e, o, p, q, r, s, t, f, u, g, v, w, x int32
	var h, i, y, z, A, j, B, k, l, C, D, E int32
	d = 0
	n = m.G0
	b = n - 48
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(e+-4059))))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(e+-4060))))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b+16))) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 44
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 36
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 32
	m.StepsLeft = c - 1
	r = Fn3462(m, q, 8522095, b)
	a = m.M
	c = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == -1 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[159])))
	if t != 0 {
		goto e
	}
	f = 0
	m.StepsLeft = c - 1
	Fn5351(m, f, 8499515, f)
	a = m.M
	c = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
b:
	m.G0 = b + 48
	m.StepsLeft = c
	return
a:
	m.StepsLeft = c
	return
e:
	g = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if g == 0 {
		h = p
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if v == 1 {
		goto f
	}
	m.StepsLeft = c - 1
	Fn3433(m, 1, 8441848, 0)
	a = m.M
	c = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto b
c:
	i = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if i == 0 {
		j = o
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if y == 1 {
		goto g
	}
	m.StepsLeft = c - 1
	Fn3433(m, 2, 8441848, 0)
	a = m.M
	c = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto b
f:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	h = x
	goto c
d:
	B = *(*int32)(unsafe.Add(a, uint32(b)+28))
	k = e + -4168
	m.StepsLeft = c - 1
	l = Fn6546(m, B, k, 3)
	a = m.M
	c = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if l == -500 {
		goto b
	}
	m.StepsLeft = c - 1
	D = Fn6547(m, k, base.I32_extend8_s(h), base.I32_extend8_s(j), l, l1, 1)
	a = m.M
	c = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D != -1 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
g:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	j = A
	goto d
}
func Fn6550(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var d, k, b, e, l, n, o, f, p, q, r, g, h, s, t, u int32
	var i, v, j, w, x, y int32
	d = 0
	k = m.G0
	b = k - 48
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b+16))) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 44
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 36
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 32
	m.StepsLeft = c - 1
	n = Fn3462(m, l, 8522095, b)
	a = m.M
	c = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n == -1 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if f != 0 {
		goto c
	}
	g = 44
d:
	h = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if h != 0 {
		goto e
	}
	i = 34
f:
	v = *(*int32)(unsafe.Add(a, uint32(b)+28))
	m.StepsLeft = c - 1
	j = Fn2898(m, v, 3)
	a = m.M
	c = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if j == -500 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if x == 0 {
		goto g
	}
	y = 0
	*(*uint8)(unsafe.Add(a, uint32(e+-4052))) = uint8(y)
g:
	*(*int32)(unsafe.Add(a, uint32(e+-4056))) = j
	*(*uint8)(unsafe.Add(a, uint32(e+-4059))) = uint8(i)
	*(*uint8)(unsafe.Add(a, uint32(e+-4060))) = uint8(g)
b:
	m.G0 = b + 48
	m.StepsLeft = c
	return
a:
	m.StepsLeft = c
	return
c:
	p = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if p == 1 {
		goto h
	}
	m.StepsLeft = c - 1
	Fn3433(m, 1, 8441848, 0)
	a = m.M
	c = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto b
h:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	g = r
	goto d
e:
	s = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if s == 1 {
		goto i
	}
	m.StepsLeft = c - 1
	Fn3433(m, 2, 8441848, 0)
	a = m.M
	c = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto b
i:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	i = u
	goto f
}
func Fn6608(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var aq, d, g, ar, as, at, e, au, av, aw, ax, ay, c, q, az, r int32
	var C, aA, aB, s, D, aC, aD, t, f, E, ad, h, i, F, aE, ae int32
	var u, G, aF, aG, v, H, aH, aI, j, I, J, af, aJ, aK, K, L int32
	var ag, aL, aM, N, aN, ah, aO, o, p, ai, aP, O, P, aj, aQ, aR int32
	var Q, R, ak, aS, aT, S, aU, al, aV, w, aW, x, T, aX, aY, y int32
	var U, aZ, a0, z, k, l, V, a1, am, A, W, a2, a3, B, X, a4 int32
	var a5, n, Y, Z, an, a6, a7, aa, ab, ao, a8, a9, ac, ba, ap, bb int32
	_ = ax
	aq = m.G0
	d = aq - 32
	m.G0 = d
	g = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	ar = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	*(*int32)(unsafe.Add(b, uint32(d)+16)) = d + 28
	m.StepsLeft = a - 1
	as = Fn3462(m, ar, 8466404, d+16)
	b = m.M
	a = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto f
	}
	if as == -1 {
		goto a
	}
	e = *(*int32)(unsafe.Add(b, uint32(d)+28))
	if e < 0 {
		goto q
	}
	au = *(*int32)(unsafe.Add(b, uint32(g+-40)))
	if uint32(e) < uint32(au) {
		goto r
	}
q:
	*(*int32)(unsafe.Add(b, uint32(d))) = e
	av = 0
	aw = *(*int32)(unsafe.Add(b, _consts[161]))
	m.StepsLeft = a - 1
	ax = Fn3405(m, aw, av, 8490915, d)
	b = m.M
	a = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto f
	}
a:
	m.G0 = d + 32
	m.StepsLeft = a
	return
f:
	m.StepsLeft = a
	return
r:
	c = g + -64
	if e != 0 {
		goto s
	}
	q = *(*int32)(unsafe.Add(b, uint32(c)+20))
	az = int32(*(*uint8)(unsafe.Add(b, uint32(c)+8)))
	if az&4 == 0 {
		goto t
	}
	r = 0
	C = 8
u:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if q == r {
		t = q
		goto b
	}
	aA = *(*int32)(unsafe.Add(b, uint32(c)+16))
	aB = int32(*(*uint8)(unsafe.Add(b, uint32(aA+C))))
	if aB == 0 {
		goto v
	}
	t = r
b:
	*(*int32)(unsafe.Add(b, uint32(g+-16))) = t
	*(*int32)(unsafe.Add(b, uint32(g+-20))) = 0
	goto a
s:
	f = g + -20
	E = *(*int32)(unsafe.Add(b, uint32(f)))
	if e <= E {
		goto w
	}
	ad = g + -16
x:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	h = *(*int32)(unsafe.Add(b, uint32(c)+20))
	i = *(*int32)(unsafe.Add(b, uint32(ad)))
	if uint32(i) < uint32(h) {
		goto y
	}
	F = i
z:
	aE = *(*int32)(unsafe.Add(b, uint32(c)+8))
	ae = aE & 4
	if ae == 0 {
		goto A
	}
	u = i
	G = i<<4 | 8
B:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if F == u {
		goto c
	}
	aF = *(*int32)(unsafe.Add(b, uint32(c)+16))
	aG = int32(*(*uint8)(unsafe.Add(b, uint32(aF+G))))
	if aG != 0 {
		j = u
		goto g
	}
	u = u + 1
	G = G + 16
	goto B
t:
	s = 0
	D = 8
C:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if q == s {
		t = q
		goto b
	}
	aC = *(*int32)(unsafe.Add(b, uint32(c)+16))
	aD = int32(*(*uint8)(unsafe.Add(b, uint32(aC+D))))
	if aD == 0 {
		goto D
	}
	t = s
	goto b
v:
	r = r + 1
	C = C + 16
	goto u
D:
	s = s + 1
	D = D + 24
	goto C
w:
	if uint32(E) <= uint32(e) {
		goto a
	}
	o = g + -16
	if uint32(e) < uint32(E-e) {
		goto E
	}
F:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	p = *(*int32)(unsafe.Add(b, uint32(o)))
	ai = *(*int32)(unsafe.Add(b, uint32(c)+20))
	if uint32(ai) <= uint32(p) {
		goto G
	}
	aP = int32(*(*uint8)(unsafe.Add(b, uint32(c)+8)))
	if aP&4 == 0 {
		goto H
	}
	O = p<<4 + -8
	P = p
I:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if P == 0 {
		goto h
	}
	aj = P + -1
	aQ = *(*int32)(unsafe.Add(b, uint32(c)+16))
	aR = int32(*(*uint8)(unsafe.Add(b, uint32(aQ+O))))
	if aR == 0 {
		O = O + -16
		P = aj
		goto I
	}
	S = aj
i:
	*(*int32)(unsafe.Add(b, uint32(o))) = S
G:
	aU = *(*int32)(unsafe.Add(b, uint32(f)))
	al = aU + -1
	*(*int32)(unsafe.Add(b, uint32(f))) = al
	aV = *(*int32)(unsafe.Add(b, uint32(d)+28))
	if aV < al {
		goto F
	}
	goto a
j:
	aN = *(*int32)(unsafe.Add(b, uint32(f)))
	ah = aN + 1
	*(*int32)(unsafe.Add(b, uint32(f))) = ah
	aO = *(*int32)(unsafe.Add(b, uint32(d)+28))
	if ah < aO {
		goto x
	}
	goto a
y:
	F = h
	goto z
c:
	goto j
g:
	if uint32(h) <= uint32(j) {
		goto c
	}
	if ae == 0 {
		goto J
	}
	I = j
	J = j<<4 + 24
K:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if h+-1 == I {
		goto k
	}
	af = I + 1
	aJ = *(*int32)(unsafe.Add(b, uint32(c)+16))
	aK = int32(*(*uint8)(unsafe.Add(b, uint32(aJ+J))))
	if aK == 0 {
		I = af
		J = J + 16
		goto K
	}
	N = af
l:
	*(*int32)(unsafe.Add(b, uint32(ad))) = N
	goto j
A:
	v = i
	H = i*24 + 8
L:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if F == v {
		goto c
	}
	aH = *(*int32)(unsafe.Add(b, uint32(c)+16))
	aI = int32(*(*uint8)(unsafe.Add(b, uint32(aH+H))))
	if aI != 0 {
		j = v
		goto g
	}
	v = v + 1
	H = H + 24
	goto L
k:
	N = h
	goto l
J:
	K = j
	L = j*24 + 32
M:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if h+-1 == K {
		goto k
	}
	ag = K + 1
	aL = *(*int32)(unsafe.Add(b, uint32(c)+16))
	aM = int32(*(*uint8)(unsafe.Add(b, uint32(aL+L))))
	if aM == 0 {
		K = ag
		L = L + 24
		goto M
	}
	N = ag
	goto l
E:
	w = *(*int32)(unsafe.Add(b, uint32(c)+20))
	aW = int32(*(*uint8)(unsafe.Add(b, uint32(c)+8)))
	if aW&4 == 0 {
		goto N
	}
	x = 0
	T = 8
O:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if w == x {
		z = w
		goto d
	}
	aX = *(*int32)(unsafe.Add(b, uint32(c)+16))
	aY = int32(*(*uint8)(unsafe.Add(b, uint32(aX+T))))
	if aY == 0 {
		goto P
	}
	z = x
d:
	*(*int32)(unsafe.Add(b, uint32(o))) = z
	*(*int32)(unsafe.Add(b, uint32(f))) = 0
Q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	k = *(*int32)(unsafe.Add(b, uint32(c)+20))
	l = *(*int32)(unsafe.Add(b, uint32(o)))
	if uint32(l) < uint32(k) {
		goto R
	}
	V = l
S:
	a1 = *(*int32)(unsafe.Add(b, uint32(c)+8))
	am = a1 & 4
	if am == 0 {
		goto T
	}
	A = l
	W = l<<4 | 8
U:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if V == A {
		goto e
	}
	a2 = *(*int32)(unsafe.Add(b, uint32(c)+16))
	a3 = int32(*(*uint8)(unsafe.Add(b, uint32(a2+W))))
	if a3 != 0 {
		n = A
		goto m
	}
	A = A + 1
	W = W + 16
	goto U
h:
	S = ai
	goto i
H:
	Q = p*24 + -16
	R = p
V:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if R == 0 {
		goto h
	}
	ak = R + -1
	aS = *(*int32)(unsafe.Add(b, uint32(c)+16))
	aT = int32(*(*uint8)(unsafe.Add(b, uint32(aS+Q))))
	if aT == 0 {
		Q = Q + -24
		R = ak
		goto V
	}
	S = ak
	goto i
N:
	y = 0
	U = 8
W:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if w == y {
		z = w
		goto d
	}
	aZ = *(*int32)(unsafe.Add(b, uint32(c)+16))
	a0 = int32(*(*uint8)(unsafe.Add(b, uint32(aZ+U))))
	if a0 == 0 {
		goto X
	}
	z = y
	goto d
P:
	x = x + 1
	T = T + 16
	goto O
X:
	y = y + 1
	U = U + 24
	goto W
n:
	ba = *(*int32)(unsafe.Add(b, uint32(f)))
	ap = ba + 1
	*(*int32)(unsafe.Add(b, uint32(f))) = ap
	bb = *(*int32)(unsafe.Add(b, uint32(d)+28))
	if ap < bb {
		goto Q
	}
	goto a
R:
	V = k
	goto S
e:
	goto n
m:
	if uint32(k) <= uint32(n) {
		goto e
	}
	if am == 0 {
		goto Y
	}
	Y = n
	Z = n<<4 + 24
Z:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if k+-1 == Y {
		goto o
	}
	an = Y + 1
	a6 = *(*int32)(unsafe.Add(b, uint32(c)+16))
	a7 = int32(*(*uint8)(unsafe.Add(b, uint32(a6+Z))))
	if a7 == 0 {
		Y = an
		Z = Z + 16
		goto Z
	}
	ac = an
p:
	*(*int32)(unsafe.Add(b, uint32(o))) = ac
	goto n
T:
	B = l
	X = l*24 + 8
aa:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if V == B {
		goto e
	}
	a4 = *(*int32)(unsafe.Add(b, uint32(c)+16))
	a5 = int32(*(*uint8)(unsafe.Add(b, uint32(a4+X))))
	if a5 != 0 {
		n = B
		goto m
	}
	B = B + 1
	X = X + 24
	goto aa
o:
	ac = k
	goto p
Y:
	aa = n
	ab = n*24 + 32
ab:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if k+-1 == aa {
		goto o
	}
	ao = aa + 1
	a8 = *(*int32)(unsafe.Add(b, uint32(c)+16))
	a9 = int32(*(*uint8)(unsafe.Add(b, uint32(a8+ab))))
	if a9 == 0 {
		aa = ao
		ab = ab + 24
		goto ab
	}
	ac = ao
	goto p
}
func Fn6611(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, c, q, r, d, s, t, u, j, v, w, x, y, e, f, g int32
	var z, h, i, A, B, C, k, D, l, E, n, F, G, o, H, I int32
	var J, K, L, N, O, P, Q, R int32
	_, _, _, _ = B, F, I, Q
	p = m.G0
	c = p - 32
	m.G0 = c
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if q == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn3419(m)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return
c:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	s = Fn5200(m)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = s
	u = *(*int32)(unsafe.Add(a, uint32(d+-40)))
	m.StepsLeft = b - 1
	j = Fn5201(m, u<<1)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 775
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = j
	w = *(*int32)(unsafe.Add(a, uint32(d+-56)))
	x = *(*int32)(unsafe.Add(a, uint32(d+-48)))
	y = *(*int32)(unsafe.Add(a, uint32(d+-44)))
	e = x
	f = j
	g = y
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if g == 0 {
		goto e
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(e+8))))
	if z == 0 {
		o = f
		goto f
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)))
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	A = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = A + 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	m.StepsLeft = b - 1
	B = Fn5240(m, f, c)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	k = h + 8
	D = int32(*(*uint8)(unsafe.Add(a, uint32(h)+17)))
	if D == 0 {
		goto g
	}
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	E = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = E + 1
g:
	n = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	F = Fn5240(m, n, k)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	o = n
f:
	e = e + (w<<1&8 ^ 24)
	f = o
	g = g + -1
	goto d
a:
	m.StepsLeft = b
	return
e:
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	I = Fn5240(m, H, c+16)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	K = Fn3115(m, d)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	N = Fn5284(m, K, 1)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 775
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = N
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	Q = Fn5240(m, P, c+16)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn6638(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var am, an, c, ao, F, p, ap, G, H, aq, I, ar, as, J, K, L int32
	var q, at, g, h, N, au, r, O, P, av, Q, aw, R, S, k, T int32
	var l, U, V, W, ax, X, n, s, Y, t, u, e, d, j, Z, f int32
	var ay, az, aA, aB, aC, aD, aE, aF, i, aG, aa, v, aH, ab, w, aI int32
	var ac, x, aJ, ad, y, aK, ae, z, aL, af, ag, aM, A, ah, aN, ai int32
	var aj, o, aO, B, aP, aQ, C, aR, D, aS, aT, aU, E, aV, aW, aX int32
	var ak, aY, aZ, al, a0, a1, a2, a3, a4 int32
	var a5, a6 int64
	am = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	an = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	c = Fn5415(m, (am-int32(uint32(an^-1)>>30)&1)<<4+112)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
	F = 64
	base.MemoryFill(m, c, int32(0), F)
	p = c + F
	m.StepsLeft = b - 1
	Fn3215(m, p, l0)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto b
	}
	G = 0
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if H == G {
		goto d
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if aq&2 == 0 {
		goto e
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if I == 0 {
		goto e
	}
	ar = *(*int32)(unsafe.Add(a, _consts[130]))
	as = *(*int32)(unsafe.Add(a, uint32(ar+I)))
	J = as
q:
	K = c + 96
	L = H << 4
	q = *(*int32)(unsafe.Add(a, uint32(J)))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if at == 1 {
		goto r
	}
	g = q
	h = K
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = 4
	au = *(*int32)(unsafe.Add(a, uint32(g+N)))
	r = *(*int32)(unsafe.Add(a, uint32(g)))
	O = 8
	P = *(*int32)(unsafe.Add(a, uint32(g+O)))
	*(*int32)(unsafe.Add(a, uint32(h+O))) = P
	*(*int32)(unsafe.Add(a, uint32(h+N))) = au
	*(*int32)(unsafe.Add(a, uint32(h))) = r
	if P&65280 == 0 {
		goto t
	}
	av = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = av + 1
t:
	Q = 12
	aw = *(*int32)(unsafe.Add(a, uint32(g+Q)))
	*(*int32)(unsafe.Add(a, uint32(h+Q))) = aw
	R = 16
	S = g + R
	if S != q+L {
		g = S
		h = h + R
		goto s
	}
d:
	W = 0
	m.StepsLeft = b - 1
	Fn5199(m, c, W, 3554, W)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto b
	}
	X = *(*int32)(unsafe.Add(a, _consts[162]))
	n = l0
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if n == 0 {
		goto a
	}
	if n != X {
		goto v
	}
	if l0 == X {
		goto a
	}
	s = 0
	Y = l0 + 40
	t = 8469950
	u = 7
	e = 5381
	d = s
	j = s
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Z = u + j
	if uint32(Z) < 8 {
		goto x
	}
	f = 33
	ay = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[163]))))
	az = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[164]))))
	aA = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[165]))))
	aB = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[166]))))
	aC = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[167]))))
	aD = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[168]))))
	aE = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[169]))))
	aF = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[170]))))
	e = (((((((e*f+ay)*f+az)*f+aA)*f+aB)*f+aC)*f+aD)*f+aE)*f + aF
	d = d + 8
	j = j + -8
	goto w
b:
	m.StepsLeft = b
	return 0
e:
	J = l0 + 28
	goto q
r:
	k = q
	T = L
	l = K
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(l))) = a6
	U = 16
	V = T + -16
	if V != 0 {
		k = k + U
		T = V
		l = l + U
		goto y
	}
	goto d
v:
	a4 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	n = a4
	goto u
a:
	if l1 == 0 {
		goto z
	}
	m.StepsLeft = b - 1
	Fn6595(m, c, l1+-64)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto b
	}
z:
	m.StepsLeft = b
	return p
f:
	aS = *(*int32)(unsafe.Add(a, uint32(D)+12))
	aT = *(*int32)(unsafe.Add(a, _consts[162]))
	if aS != aT {
		goto A
	}
	aU = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if aU != 0 {
		goto g
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+244))
	if E == 0 {
		goto h
	}
	aV = *(*int32)(unsafe.Add(a, uint32(E)))
	if aV != 0 {
		goto B
	}
	aW = *(*int32)(unsafe.Add(a, uint32(E)+4))
	if aW == 0 {
		goto h
	}
B:
	aX = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = aX | 1
h:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+244))
	if ak == 0 {
		goto i
	}
	aY = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	if aY == 0 {
		goto i
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = aZ | 2
i:
	al = *(*int32)(unsafe.Add(a, uint32(l0)+244))
	if al == 0 {
		goto a
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(al)+12))
	if a0 != 0 {
		goto j
	}
	goto a
C:
	if C == 0 {
		D = s
		goto f
	}
	aR = *(*int32)(unsafe.Add(a, uint32(C)))
	D = aR
	goto f
x:
	i = t - j
	switch Z {
	default:
		A = e
	case 1:
		goto D
	case 2:
		ae = e
		z = i
		goto k
	case 3:
		goto E
	case 4:
		ac = e
		x = i
		goto l
	case 5:
		goto F
	case 6:
		aa = e
		v = i
		goto m
	case 7:
		goto G
	}
H:
	ah = *(*int32)(unsafe.Add(a, uint32(Y)+16))
	aN = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	ai = ah + (aN|A)<<2
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	if aj != -1 {
		goto J
	}
	C = 0
K:
	goto C
n:
	aM = int32(*(*int8)(unsafe.Add(a, uint32(ag))))
	A = af*33 + aM
	goto H
k:
	aL = int32(*(*int8)(unsafe.Add(a, uint32(z))))
	af = ae*33 + aL
	ag = z + 1
	goto n
o:
	aK = int32(*(*int8)(unsafe.Add(a, uint32(y))))
	ae = ad*33 + aK
	z = y + 1
	goto k
l:
	aJ = int32(*(*int8)(unsafe.Add(a, uint32(x))))
	ad = ac*33 + aJ
	y = x + 1
	goto o
p:
	aI = int32(*(*int8)(unsafe.Add(a, uint32(w))))
	ac = ab*33 + aI
	x = w + 1
	goto l
m:
	aH = int32(*(*int8)(unsafe.Add(a, uint32(v))))
	ab = aa*33 + aH
	w = v + 1
	goto p
G:
	aG = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[163]))))
	aa = e*33 + aG
	v = t - j + 1
	goto m
D:
	af = e
	ag = i
	goto n
E:
	ad = e
	y = i
	goto o
F:
	ab = e
	w = i
	goto p
J:
	o = ah + aj
	aO = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if aO != A|-2147483648 {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if B == 0 {
		goto c
	}
	aP = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if aP != u {
		goto c
	}
	m.StepsLeft = b - 1
	aQ = Fn7207(m, B+16, t, u)
	a = m.M
	b = m.StepsLeft
	if aQ == 0 {
		C = o
		goto K
	}
c:
	ai = o + 12
	goto I
j:
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = a2 | 4
	goto a
g:
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = a1 | 3
	goto j
A:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = D
	goto g
}
func Fn6658(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, c, t, u, v, w, i, j, x, y, z, A, e, k, B, C int32
	var D, E, F, l, n, o, p, q, f, d, G, g, r, H, h, I int32
	var J, K, L, N, O, P int32
	var Q int64
	s = m.G0
	c = s - 48
	m.G0 = c
	t = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+43)) = uint8(t)
	u = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 36
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 43
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 44
	m.StepsLeft = b - 1
	v = Fn3462(m, u, 8389028, c)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v == -1 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	j = i + -40
	x = int32(*(*uint8)(unsafe.Add(a, uint32(c)+43)))
	if x != 1 {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(j)))
	z = *(*int32)(unsafe.Add(a, uint32(c)+36))
	m.StepsLeft = b - 1
	Fn6642(m, y, z)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
b:
	m.G0 = c + 48
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
d:
	e = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if e < 0 {
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	B = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if e < B {
		goto f
	}
e:
	C = 0
	D = *(*int32)(unsafe.Add(a, _consts[171]))
	m.StepsLeft = b - 1
	Fn3435(m, D, 1, 8490932, C)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto b
f:
	F = *(*int32)(unsafe.Add(a, uint32(i+-28)))
	l = F & 2
	n = 0
	if l != 0 {
		goto g
	}
	o = 4
h:
	if l != 0 {
		goto i
	}
	p = 0
j:
	q = k + p
	f = n
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = *(*int32)(unsafe.Add(a, uint32(q)))
	if d == 0 {
		goto c
	}
	if e <= f {
		goto c
	}
	q = d + o
	f = f + 1
	goto k
l:
	K = *(*int32)(unsafe.Add(a, uint32(c)+36))
	m.StepsLeft = b - 1
	Fn5095(m, K)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = 0
	O = *(*int32)(unsafe.Add(a, _consts[171]))
	m.StepsLeft = b - 1
	Fn3435(m, O, 1, 8407268, N)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto b
m:
	if d == 0 {
		goto l
	}
	Q = *(*int64)(unsafe.Add(a, uint32(d)+8))
	G = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = G
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = Q
	g = *(*int32)(unsafe.Add(a, uint32(c)+36))
	r = *(*int32)(unsafe.Add(a, uint32(g)+8))
	H = *(*int32)(unsafe.Add(a, uint32(g)+4))
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = H
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = r
	if r&65280 == 0 {
		goto n
	}
	I = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = I + 1
n:
	m.StepsLeft = b - 1
	Fn5095(m, c+16)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto b
g:
	o = n
	goto h
i:
	p = 4
	goto j
c:
	goto m
}
func Fn6672(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, c, x, y, z, g, l, f, n, o, A, B, C, D, E, d int32
	var F, G, H, I, p, q, r, s, t, h, e, i, j, J, u, K int32
	var k, L, v, N int32
	w = m.G0
	c = w - 16
	m.G0 = c
	x = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 12
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 8
	m.StepsLeft = b - 1
	y = Fn3462(m, x, 8388985, c)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y == -1 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if g < 0 {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = l + -40
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	o = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if g <= o {
		goto e
	}
d:
	A = 0
	B = *(*int32)(unsafe.Add(a, _consts[171]))
	m.StepsLeft = b - 1
	Fn3435(m, B, 1, 8490932, A)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
e:
	if g != o {
		goto f
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	Fn6642(m, n, D)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto b
f:
	m.StepsLeft = b - 1
	d = Fn5390(m)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(f)))
	H = *(*int32)(unsafe.Add(a, uint32(c)+8))
	I = *(*int32)(unsafe.Add(a, uint32(l+-28)))
	p = I & 2
	q = 0
	if p != 0 {
		goto g
	}
	r = 4
h:
	if p != 0 {
		goto i
	}
	s = 0
j:
	t = G + s
	h = q
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e = *(*int32)(unsafe.Add(a, uint32(t)))
	if e == 0 {
		goto c
	}
	if H <= h {
		goto c
	}
	t = e + r
	h = h + 1
	goto k
l:
	i = *(*int32)(unsafe.Add(a, uint32(c)+12))
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	J = *(*int32)(unsafe.Add(a, uint32(i)+4))
	u = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = J
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = j
	if u&65280 == 0 {
		goto m
	}
	K = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = K + 1
m:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = 1
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	if k != 0 {
		goto n
	}
	L = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(L))) = d
o:
	*(*int32)(unsafe.Add(a, uint32(e))) = d
	v = *(*int32)(unsafe.Add(a, uint32(f)))
	N = *(*int32)(unsafe.Add(a, uint32(v)+8))
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = N + 1
	goto b
g:
	r = q
	goto h
i:
	s = 4
	goto j
c:
	goto l
n:
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = d
	goto o
}
func Fn6673(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, c, n, o, d, p, q, r, s, t, i, u, v, f, w, g int32
	var x, y, z, A, B, C, D, E, e, h, F, G, j, H, I, J int32
	var k, K, L, N int32
	_ = H
	l = m.G0
	c = l - 32
	m.G0 = c
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if n == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn3419(m)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
d:
	m.G0 = c + 32
	m.StepsLeft = b
	return
c:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	p = *(*int32)(unsafe.Add(a, uint32(d+-40)))
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(r) < 1073741824 {
		goto e
	}
	m.StepsLeft = b - 1
	s = Fn121(m, d)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	f = s
b:
	w = *(*int32)(unsafe.Add(a, uint32(f)+24))
	m.StepsLeft = b - 1
	g = Fn5201(m, w+2)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5260(m, g, f, 117)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(d+-28)))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = z
	A = 0
	B = *(*int32)(unsafe.Add(a, _consts[172]))
	m.StepsLeft = b - 1
	Fn6231(m, B, 8421456, 5, g, c+16)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	D = Fn5200(m)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(c))) = D
	e = q
	h = A
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if e == 0 {
		goto g
	}
	F = *(*int32)(unsafe.Add(a, uint32(e)+4))
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	j = e + 8
	m.StepsLeft = b - 1
	H = Fn5242(m, G, h, j)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(e)+17)))
	if J == 0 {
		goto h
	}
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = K + 1
h:
	e = F
	h = h + 1
	goto f
a:
	m.StepsLeft = b
	return
e:
	i = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if i != 0 {
		f = i
		goto b
	}
	m.StepsLeft = b - 1
	u = Fn3113(m, d)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	f = u
	goto b
g:
	L = *(*int32)(unsafe.Add(a, _consts[172]))
	m.StepsLeft = b - 1
	Fn6231(m, L, 8399651, 6, g, c)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	goto d
}
func Fn6737(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, c, t, k, u, d, v, l, e, w, x, n, y, f, z, g int32
	var A, h, B, C, o, p, q, i, j, D, E, r, F, G int32
	s = m.G0
	c = s - 32
	m.G0 = c
	t = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if t == 2 {
		goto d
	}
	k = 2
	m.StepsLeft = b - 1
	Fn3420(m, k, k)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	d = 0
	m.StepsLeft = b - 1
	Fn3421(m, 1, d, d, d, d)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return
d:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e = l + -16
	m.StepsLeft = b - 1
	w = Fn6733(m, e, 1)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w != 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = n
	y = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = y
	f = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	if n&65280 == 0 {
		goto e
	}
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = z + 1
e:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = g
	A = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = A
	h = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = h
	if g&65280 == 0 {
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = B + 1
f:
	C = *(*int32)(unsafe.Add(a, uint32(l+-8)))
	if C != 0 {
		goto c
	}
	o = 3658
	p = g & 255
	if p == 5 {
		goto g
	}
	q = o
h:
	if p == 4 {
		goto i
	}
	i = q
j:
	j = *(*int32)(unsafe.Add(a, uint32(e)))
	D = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if D != 0 {
		goto k
	}
	r = i
l:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = r
c:
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = b - 1
	Fn6734(m, F, c, l0+16)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G == 0 {
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
		goto b
	}
a:
	m.StepsLeft = b
	return
g:
	q = 3660
	goto h
i:
	i = 3659
	goto j
k:
	E = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if i == E {
		goto c
	}
	r = o
	goto l
}
func Fn6798(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, c, o, p, q, r, d, s, t, u, h, v, f, i, w, x int32
	var g, j, y, z, k, e, A, B, C, l int32
	var D int64
	n = m.G0
	c = n - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	m.StepsLeft = b - 1
	p = Fn3462(m, o, 8568840, c)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p == -1 {
		goto c
	}
	r = 0
	d = *(*int32)(unsafe.Add(a, _consts[173]))
	s = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if s == r {
		goto d
	}
	if d == 0 {
		goto b
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if t&64 != 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	h = u + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = h
	if h != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn5416(m, d)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
b:
	f = *(*int32)(unsafe.Add(a, uint32(c)+12))
	i = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if i&64 != 0 {
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = w + 1
e:
	*(*int32)(unsafe.Add(a, _consts[173])) = f
	g = f
	j = i
f:
	if j&64 != 0 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = y + 1
g:
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	z = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if z&64 != 0 {
		goto h
	}
	k = 262
i:
	l = k
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l
c:
	m.G0 = c + 16
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
k:
	m.StepsLeft = b - 1
	e = Fn5391(m)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 38654705664
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	B = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+25)) = uint8(B)
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	D = *(*int64)(unsafe.Add(a, _consts[174]))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = D
	C = int32(*(*uint8)(unsafe.Add(a, _consts[175])))
	*(*uint8)(unsafe.Add(a, uint32(e)+24)) = uint8(C)
	l = 262
	goto j
d:
	if d == 0 {
		goto k
	}
	x = *(*int32)(unsafe.Add(a, uint32(d)+4))
	g = d
	j = x
	goto f
h:
	k = 6
	goto i
}
func Fn6800(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Y, aq, c, i, l, ar, n, A, as, at, o, B, au, av, p, j int32
	var C, d, D, aw, Z, q, E, ax, ay, r, F, az, aA, s, aa, t int32
	var u, ab, aB, v, aC, aD, G, aE, aF, H, aG, ac, I, aH, aI, aJ int32
	var aK, aL, ad, aM, aN, ae, af, ag, aO, aP, J, K, aQ, ah, L, ai int32
	var w, x, aR, aj, aS, aT, ak, N, al, O, P, aU, e, am, f, g int32
	var Q, aV, an, y, R, aW, aX, z, S, aY, aZ, h, T, U, ao, a0 int32
	var a1, V, W, ap, a2, a3, X, k int32
	_ = aO
	Y = 0
	aq = m.G0
	c = aq - 32
	m.G0 = c
	i = *(*int32)(unsafe.Add(a, _consts[176]))
	if i == Y {
		k = Y
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(i)+20))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if ar&4 == 0 {
		goto q
	}
	n = 0
	A = 8
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l == n {
		p = l
		goto b
	}
	as = *(*int32)(unsafe.Add(a, uint32(i)+16))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(as+A))))
	if at == 0 {
		goto s
	}
	p = n
b:
	*(*int32)(unsafe.Add(a, uint32(c+28))) = p
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = *(*int32)(unsafe.Add(a, _consts[176]))
	C = *(*int32)(unsafe.Add(a, uint32(j)+20))
	d = *(*int32)(unsafe.Add(a, uint32(c+28)))
	if uint32(d) < uint32(C) {
		goto u
	}
	D = d
v:
	aw = *(*int32)(unsafe.Add(a, uint32(j)+8))
	Z = aw & 4
	if Z == 0 {
		goto w
	}
	q = d
	E = d<<4 | 8
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if D == q {
		goto c
	}
	ax = *(*int32)(unsafe.Add(a, uint32(j)+16))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(ax+E))))
	if ay != 0 {
		s = q
		goto g
	}
	q = q + 1
	E = E + 16
	goto x
a:
	m.G0 = c + 32
	m.StepsLeft = b
	return k
q:
	o = 0
	B = 8
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l == o {
		p = l
		goto b
	}
	au = *(*int32)(unsafe.Add(a, uint32(i)+16))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(au+B))))
	if av == 0 {
		goto z
	}
	p = o
	goto b
s:
	n = n + 1
	A = A + 16
	goto r
z:
	o = o + 1
	B = B + 24
	goto y
A:
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	ab = *(*int32)(unsafe.Add(a, uint32(u)))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+6)))
	if aB&4 == 0 {
		H = ab
		goto h
	}
	m.StepsLeft = b - 1
	v = Fn5399(m)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto i
	}
	aD = *(*int32)(unsafe.Add(a, uint32(u)))
	base.MemoryCopy(m, v, aD, int32(152))
	G = *(*int32)(unsafe.Add(a, uint32(v)+8))
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(G)+4)))
	if aE&64 != 0 {
		H = v
		goto h
	}
	aF = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(G))) = aF + 1
	H = v
h:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l0
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if aG&64 != 0 {
		goto B
	}
	ac = 262
C:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ac
	I = 0
	aH = *(*int32)(unsafe.Add(a, uint32(u)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(u)+12))
	m.StepsLeft = b - 1
	Fn4818(m, H, aH, aI, I, 1, c+8, I)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto i
	}
	aK = *(*int32)(unsafe.Add(a, _consts[69]))
	if aK != 0 {
		k = I
		goto a
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if aL&32 == 0 {
		goto j
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)))
	aM = *(*int32)(unsafe.Add(a, _consts[177]))
	if uint32(aM) <= uint32(int32(uint32(ad+-1)>>2)) {
		goto j
	}
	aN = *(*int32)(unsafe.Add(a, _consts[130]))
	ae = *(*int32)(unsafe.Add(a, uint32(aN+ad)))
	if ae != 0 {
		k = ae
		goto a
	}
j:
	af = *(*int32)(unsafe.Add(a, _consts[116]))
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ag != 0 {
		J = ag
		goto D
	}
	m.StepsLeft = b - 1
	aO = Fn5285(m, l1)
	a = m.M
	b = m.StepsLeft
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	J = aP
D:
	K = *(*int32)(unsafe.Add(a, uint32(af)+16))
	aQ = *(*int32)(unsafe.Add(a, uint32(af)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(K+(aQ|J)<<2)))
	if ah == -1 {
		goto k
	}
	L = K + ah
	ai = *(*int32)(unsafe.Add(a, uint32(L)+20))
	if ai == l1 {
		O = L
		goto l
	}
	w = L
	x = ai
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aR = *(*int32)(unsafe.Add(a, uint32(w)+16))
	if aR != J {
		goto d
	}
	if x == 0 {
		goto d
	}
	aj = *(*int32)(unsafe.Add(a, uint32(x)+12))
	aS = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if aj != aS {
		goto d
	}
	m.StepsLeft = b - 1
	aT = Fn7207(m, x+16, l1+16, aj)
	a = m.M
	b = m.StepsLeft
	if aT == 0 {
		O = w
		goto l
	}
d:
	ak = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if ak == -1 {
		goto k
	}
	N = K + ak
	al = *(*int32)(unsafe.Add(a, uint32(N)+20))
	if al != l1 {
		w = N
		x = al
		goto E
	}
	O = N
l:
	P = O
F:
	if P == 0 {
		goto G
	}
	aU = *(*int32)(unsafe.Add(a, uint32(P)))
	k = aU
	goto a
e:
	if t != 0 {
		goto A
	}
	k = 0
	goto a
u:
	D = C
	goto v
c:
	t = 0
	goto e
g:
	if uint32(C) <= uint32(s) {
		goto c
	}
	aa = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if Z == 0 {
		goto H
	}
	t = aa + s<<4
	goto e
w:
	r = d
	F = d*24 + 8
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if D == r {
		goto c
	}
	az = *(*int32)(unsafe.Add(a, uint32(j)+16))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(az+F))))
	if aA != 0 {
		s = r
		goto g
	}
	r = r + 1
	F = F + 24
	goto I
H:
	t = aa + s*24
	goto e
i:
	m.StepsLeft = b
	return 0
B:
	ac = 6
	goto C
G:
	e = *(*int32)(unsafe.Add(a, _consts[176]))
	am = c + 28
	f = *(*int32)(unsafe.Add(a, uint32(e)+20))
	g = *(*int32)(unsafe.Add(a, uint32(am)))
	if uint32(g) < uint32(f) {
		goto J
	}
	Q = g
K:
	aV = *(*int32)(unsafe.Add(a, uint32(e)+8))
	an = aV & 4
	if an == 0 {
		goto L
	}
	y = g
	R = g<<4 | 8
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if Q == y {
		goto f
	}
	aW = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(aW+R))))
	if aX != 0 {
		h = y
		goto m
	}
	y = y + 1
	R = R + 16
	goto M
k:
	P = 0
	goto F
n:
	goto t
J:
	Q = f
	goto K
f:
	goto n
m:
	if uint32(f) <= uint32(h) {
		goto f
	}
	if an == 0 {
		goto N
	}
	T = h
	U = h<<4 + 24
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if f+-1 == T {
		goto o
	}
	ao = T + 1
	a0 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(a0+U))))
	if a1 == 0 {
		T = ao
		U = U + 16
		goto O
	}
	X = ao
p:
	*(*int32)(unsafe.Add(a, uint32(am))) = X
	goto n
L:
	z = g
	S = g*24 + 8
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if Q == z {
		goto f
	}
	aY = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(aY+S))))
	if aZ != 0 {
		h = z
		goto m
	}
	z = z + 1
	S = S + 24
	goto P
o:
	X = f
	goto p
N:
	V = h
	W = h*24 + 32
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if f+-1 == V {
		goto o
	}
	ap = V + 1
	a2 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(a2+W))))
	if a3 == 0 {
		V = ap
		W = W + 24
		goto Q
	}
	X = ap
	goto p
}
func Fn6821(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var R, u, v, j, w, x, S, T, k, U, V, y, W, c, X, d int32
	var f, Y, Z, aa, z, ab, A, ac, B, C, g, ad, ae, l, e, n int32
	var af, ag, ah, D, ai, E, aj, F, G, h, ak, al, o, H, I, i int32
	var J, am, p, q, r, K, L, N, O, P, s, t, Q, an, ao, ap int32
	var aq int32
	switch l0 {
	case 0:
		goto j
	case 1:
		goto k
	case 2:
		goto l
	default:
	}
a:
	m.StepsLeft = b
	return
l:
	t = *(*int32)(unsafe.Add(a, _consts[33]))
	Q = *(*int32)(unsafe.Add(a, _consts[35]))
	if t == Q {
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(l5)))
	ao = *(*int32)(unsafe.Add(a, _consts[139]))
	ap = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	m.StepsLeft = b - 1
	Fn6822(m, an, 267, t, Q-t, ao, ap, 0)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto c
	}
	goto a
k:
	k = *(*int32)(unsafe.Add(a, uint32(l5)))
	U = *(*int32)(unsafe.Add(a, uint32(k)+16))
	V = *(*int32)(unsafe.Add(a, uint32(k)+8))
	y = V<<1&8 ^ 24
	W = *(*int32)(unsafe.Add(a, uint32(k)+20))
	c = U + y*(W+-1)
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(c+8))))
	switch X + -7 {
	case 0:
		goto n
	case 1:
		goto o
	default:
	}
b:
	c = c + (0 - y)
	goto m
j:
	if l1 == 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(l5)))
	u = *(*int32)(unsafe.Add(a, _consts[30]))
	if u == 3 {
		goto p
	}
	v = l1
q:
	if l1 == 291 {
		goto r
	}
	j = l1
s:
	if 1 < uint32(u) {
		goto t
	}
	w = j
u:
	if l1 == 59 {
		goto v
	}
	x = j
w:
	S = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	m.StepsLeft = b - 1
	Fn6822(m, R, x, l3, l4, l2, S, 0)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto c
	}
	m.StepsLeft = b
	return
p:
	v = 395
	goto q
r:
	j = v
	goto s
t:
	w = 396
	goto u
v:
	x = w
	goto w
c:
	m.StepsLeft = b
	return
d:
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	am = *(*int32)(unsafe.Add(a, uint32(J)+12))
	if am != l4 {
		goto b
	}
	p = 0
	if l4 == p {
		s = p
		goto e
	}
	q = J + 16
	r = l3
	K = l4
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if L != N {
		goto y
	}
	O = 1
	P = K + -1
	if P != 0 {
		q = q + O
		r = r + O
		K = P
		goto x
	}
	s = p
e:
	if s != 0 {
		goto b
	}
	if i == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(i))) = l1
	m.StepsLeft = b
	return
o:
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	I = H + 48
	i = H + 32
	goto d
n:
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	f = 0
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if Y&4 == f {
		goto z
	}
	Z = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(Z) <= uint32(f) {
		goto f
	}
	aa = *(*int32)(unsafe.Add(a, uint32(d)+16))
	z = aa + 0
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(z)+8)))
	if ab != 0 {
		l = z
		goto g
	}
f:
	l = 0
g:
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	n = 1
	af = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if af&4 == 0 {
		goto A
	}
	ag = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if uint32(ag) <= uint32(n) {
		goto h
	}
	ah = *(*int32)(unsafe.Add(a, uint32(e)+16))
	D = ah + 16
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(D)+8)))
	if ai != 0 {
		o = D
		goto i
	}
h:
	o = 0
i:
	I = o
	i = l
	goto d
z:
	A = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ac = *(*int32)(unsafe.Add(a, uint32(d)+12))
	B = A + (ac|f)<<2
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	if C == -1 {
		goto f
	}
	g = A + C
	ad = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if ad != f {
		goto C
	}
	ae = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if ae == 0 {
		l = g
		goto g
	}
C:
	B = g + 12
	goto B
A:
	E = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aj = *(*int32)(unsafe.Add(a, uint32(e)+12))
	F = E + (aj|n)<<2
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	if G == -1 {
		goto h
	}
	h = E + G
	ak = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if ak != n {
		goto E
	}
	al = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if al == 0 {
		o = h
		goto i
	}
E:
	F = h + 12
	goto D
y:
	s = L - N
	goto e
}
func Fn6836(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, c, x, y, j, k, l, z, h, n, o, A, B, f, p, q int32
	var C, e, D, g, E, F, G, H, I, d, i, r, J, K, s, L int32
	var t, N, u, O, P int32
	var v, Q, R, S int64
	_ = D
	w = m.G0
	c = w - 32
	m.G0 = c
	x = int32(*(*uint8)(unsafe.Add(a, _consts[178])))
	if x != 0 {
		goto b
	}
	y = 1
	*(*uint8)(unsafe.Add(a, _consts[178])) = uint8(y)
	j = *(*int32)(unsafe.Add(a, _consts[179]))
	if j == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, _consts[181]))
	if uint32(k+-1) < 511 {
		goto e
	}
	l = 420
f:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l
	z = m.G0
	h = z - 16
	m.G0 = h
	m.StepsLeft = b - 1
	n = Fn7001(m, j, h+12, 28034728, 28034732, 1)
	a = m.M
	b = m.StepsLeft
	o = -1
	if n != o {
		goto g
	}
	*(*int32)(unsafe.Add(a, _consts[77])) = 44
	f = o
h:
	m.G0 = h + 16
	if f == -1 {
		goto c
	}
	p = c + 24
	q = 0
	C = m.G0
	e = C - 16
	m.G0 = e
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 0
	v = 1000000000
	m.StepsLeft = b - 1
	D = Fn6949(m, q, v, e+8)
	a = m.M
	b = m.StepsLeft
	Q = *(*int64)(unsafe.Add(a, uint32(e)+8))
	R = base.I64_div_u_s(Q, v)
	if p == q {
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(p))) = R
i:
	m.G0 = e + 16
	S = *(*int64)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	g = Fn879(m, 8495925, 13, S, 1)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 8581385
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l0
	*(*int32)(unsafe.Add(a, uint32(c))) = g + 16
	m.StepsLeft = b - 1
	F = Fn5312(m, c+20, 0, 8426900, c)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)+20))
	I = m.G0
	d = I - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = F
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = H
	m.StepsLeft = b - 1
	i = Fn6964(m, f, d+8, 1, d+4)
	a = m.M
	b = m.StepsLeft
	if i == 0 {
		goto j
	}
	if i == 76 {
		goto k
	}
	r = i
l:
	*(*int32)(unsafe.Add(a, _consts[77])) = r
j:
	m.G0 = d + 16
	J = *(*int32)(unsafe.Add(a, uint32(c)+20))
	m.StepsLeft = b - 1
	Fn5416(m, J)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if s&64 != 0 {
		goto d
	}
	if s&128 == 0 {
		goto m
	}
	m.StepsLeft = b - 1
	Fn7239(m, g)
	a = m.M
	b = m.StepsLeft
d:
	m.StepsLeft = b - 1
	Fn7026(m)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	t = Fn6950(m, f)
	a = m.M
	b = m.StepsLeft
	if t != 0 {
		goto n
	}
o:
	N = 0
	*(*uint8)(unsafe.Add(a, _consts[178])) = uint8(N)
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return
c:
	u = *(*int32)(unsafe.Add(a, _consts[180]))
	if u == 0 {
		goto p
	}
	m.StepsLeft = b - 1
	m.T0[u].(func(*base.Module, int32, int32))(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
p:
	P = 0
	*(*uint8)(unsafe.Add(a, _consts[178])) = uint8(P)
	goto b
e:
	l = k
	goto f
g:
	A = *(*int32)(unsafe.Add(a, _consts[182]))
	m.StepsLeft = b - 1
	B = Fn6984(m, n, A, 268439553)
	a = m.M
	b = m.StepsLeft
	f = B
	goto h
a:
	m.StepsLeft = b
	return
k:
	r = 8
	goto l
m:
	m.StepsLeft = b - 1
	Fn5416(m, g)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto d
n:
	*(*int32)(unsafe.Add(a, _consts[77])) = t
	goto o
}
func Fn6881(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var W, e, X, k, Y, A, o, B, l, Z, aa, C, ab, ac, ad, D int32
	var E, ae, F, p, q, G, d, c, h, H, f, af, ag, ah, ai, aj int32
	var ak, al, am, g, an, I, r, ao, J, s, ap, K, t, aq, L, u int32
	var ar, N, v, as, O, P, at, w, Q, au, R, S, n, av, x, aw int32
	var ax, T, ay, U, i, j, az, y, V, aA, aB, z int32
	W = m.G0
	e = W - 32
	m.G0 = e
	if l1 == 0 {
		goto l
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	k = Fn194(m, l1, X)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, _consts[183]))
	if uint32(k) <= uint32(A) {
		l = k
		goto d
	}
	if k == -1 {
		goto m
	}
	D = k
	E = A
n:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(e))) = D
	m.StepsLeft = b - 1
	Fn5342(m, 2, 8559514, e)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
m:
	F = *(*int32)(unsafe.Add(a, _consts[126]))
	p = 8406078
	q = 16
	G = 0
	d = 5381
	c = G
	h = G
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	H = q + h
	if uint32(H) < 8 {
		goto p
	}
	f = 33
	af = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[184]))))
	ag = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[185]))))
	ah = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[186]))))
	ai = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[187]))))
	aj = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[188]))))
	ak = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[189]))))
	al = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[190]))))
	am = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[191]))))
	d = (((((((d*f+af)*f+ag)*f+ah)*f+ai)*f+aj)*f+ak)*f+al)*f + am
	c = c + 8
	h = h + -8
	goto o
b:
	m.G0 = e + 32
	m.StepsLeft = b
	return z
d:
	m.StepsLeft = b - 1
	Z = Fn5428(m, l)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if l5 == 8 {
		goto e
	}
	C = -1
	if Z != C {
		goto e
	}
	ab = *(*int32)(unsafe.Add(a, _consts[192]))
	ac = *(*int32)(unsafe.Add(a, uint32(ab+140)))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = ac
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = l
	m.StepsLeft = b - 1
	Fn5342(m, 2, 8559438, e+16)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	z = C
	goto b
l:
	o = 1073741824
	B = *(*int32)(unsafe.Add(a, _consts[183]))
	if uint32(B) < uint32(o) {
		D = o
		E = B
		goto n
	}
	l = o
	goto d
a:
	m.StepsLeft = b
	return 0
e:
	*(*int32)(unsafe.Add(a, _consts[193])) = l
	z = 0
	goto b
q:
	ay = *(*int32)(unsafe.Add(a, uint32(T)))
	U = *(*int32)(unsafe.Add(a, uint32(ay)+20))
	i = *(*int32)(unsafe.Add(a, uint32(U)+12))
	m.StepsLeft = b - 1
	j = Fn5420(m, i&-8+24)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = i
	y = 0
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = y
	*(*int64)(unsafe.Add(a, uint32(j))) = 644245094401
	V = j + 16
	if i == y {
		goto r
	}
	base.MemoryCopy(m, V, U+16, i)
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = j
	aA = 0
	*(*uint8)(unsafe.Add(a, uint32(V+i))) = uint8(aA)
	aB = *(*int32)(unsafe.Add(a, _consts[183]))
	*(*int32)(unsafe.Add(a, _consts[193])) = aB
	z = y
	goto b
p:
	g = p - h
	switch H {
	default:
		w = d
	case 1:
		goto s
	case 2:
		N = d
		v = g
		goto f
	case 3:
		goto t
	case 4:
		K = d
		t = g
		goto g
	case 5:
		goto u
	case 6:
		I = d
		r = g
		goto h
	case 7:
		goto v
	}
w:
	Q = *(*int32)(unsafe.Add(a, uint32(F)+16))
	au = *(*int32)(unsafe.Add(a, uint32(F)+12))
	R = Q + (au|w)<<2
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	if S != -1 {
		goto y
	}
	T = 0
z:
	goto q
i:
	at = int32(*(*int8)(unsafe.Add(a, uint32(P))))
	w = O*33 + at
	goto w
f:
	as = int32(*(*int8)(unsafe.Add(a, uint32(v))))
	O = N*33 + as
	P = v + 1
	goto i
j:
	ar = int32(*(*int8)(unsafe.Add(a, uint32(u))))
	N = L*33 + ar
	v = u + 1
	goto f
g:
	aq = int32(*(*int8)(unsafe.Add(a, uint32(t))))
	L = K*33 + aq
	u = t + 1
	goto j
k:
	ap = int32(*(*int8)(unsafe.Add(a, uint32(s))))
	K = J*33 + ap
	t = s + 1
	goto g
h:
	ao = int32(*(*int8)(unsafe.Add(a, uint32(r))))
	J = I*33 + ao
	s = r + 1
	goto k
v:
	an = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[184]))))
	I = d*33 + an
	r = p - h + 1
	goto h
s:
	O = d
	P = g
	goto i
t:
	L = d
	u = g
	goto j
u:
	J = d
	s = g
	goto k
y:
	n = Q + S
	av = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if av != w|-2147483648 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if x == 0 {
		goto c
	}
	aw = *(*int32)(unsafe.Add(a, uint32(x)+12))
	if aw != q {
		goto c
	}
	m.StepsLeft = b - 1
	ax = Fn7207(m, x+16, p, q)
	a = m.M
	b = m.StepsLeft
	if ax == 0 {
		T = n
		goto z
	}
c:
	R = n + 12
	goto x
}
func Fn6910(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var x, b, y, z, i, A, B, j, C, e, k, l, n, f, D, o int32
	var p, E, F, g, h, q, G, H, I, r, J, s, t, u, v, w int32
	var d int64
	_ = H
	x = m.G0
	b = x - 288
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = l2
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = l2
	m.StepsLeft = c - 1
	y = Fn6911(m, 0, l1, b+280, b+80, b+240)
	a = m.M
	c = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if 0 <= y {
		goto b
	}
	w = -1
c:
	m.G0 = b + 288
	m.StepsLeft = c
	return w
b:
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = i & -33
	A = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if A != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 80
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	B = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = b
	e = B
e:
	k = -1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = l + k | l
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	if n&8 == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = n | 32
	o = -1
g:
	if o != 0 {
		g = k
		h = e
		goto h
	}
	p = e
i:
	m.StepsLeft = c - 1
	E = Fn6911(m, l0, l1, b+280, b+80, b+240)
	a = m.M
	c = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	g = E
	h = p
h:
	if h == 0 {
		t = g
		goto j
	}
	q = 0
	G = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	m.StepsLeft = c - 1
	H = m.T0[G].(func(*base.Module, int32, int32, int32) int32)(m, l0, q, q)
	a = m.M
	c = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	r = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = r
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = h
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = r
	J = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	if J != 0 {
		goto k
	}
	s = -1
l:
	t = s
j:
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = u | i&32
	if u&32 != 0 {
		goto m
	}
	v = t
n:
	w = v
	goto c
a:
	m.StepsLeft = c
	return 0
d:
	j = 0
	C = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if C != 0 {
		p = j
		goto i
	}
	e = j
	goto e
f:
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = f
	D = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = f + D
	o = 0
	goto g
k:
	s = g
	goto l
m:
	v = -1
	goto n
}
func Fn6930(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var q, b, h, f, r, i, s, g int32
	var c, t, u, v, w, j, d, k, l, n, o, p, x, y, z int64
	q = m.G0
	b = q - 64
	m.G0 = b
	m.StepsLeft = e - 1
	h = Fn6954(m, l0, b)
	a = m.M
	e = m.StepsLeft
	if h == 0 {
		c = 0
		*(*int64)(unsafe.Add(a, uint32(l1)+24)) = c
		t = *(*int64)(unsafe.Add(a, uint32(b)+24))
		*(*int64)(unsafe.Add(a, uint32(l1)+16)) = t
		u = *(*int64)(unsafe.Add(a, uint32(b)+8))
		*(*int64)(unsafe.Add(a, uint32(l1)+8)) = u
		v = *(*int64)(unsafe.Add(a, uint32(b)))
		*(*int64)(unsafe.Add(a, uint32(l1))) = v
		*(*int64)(unsafe.Add(a, uint32(l1)+32)) = c
		*(*int64)(unsafe.Add(a, uint32(l1)+40)) = c
		*(*int64)(unsafe.Add(a, uint32(l1)+56)) = c
		w = *(*int64)(unsafe.Add(a, uint32(b)+32))
		*(*int64)(unsafe.Add(a, uint32(l1)+48)) = w
		*(*int64)(unsafe.Add(a, uint32(l1)+64)) = c
		f = 0
		*(*int32)(unsafe.Add(a, uint32(l1)+100)) = f
		*(*int32)(unsafe.Add(a, uint32(l1)+84)) = f
		j = *(*int64)(unsafe.Add(a, uint32(b)+56))
		d = 1000000000
		k = base.I64_div_u_s(j, d)
		*(*int64)(unsafe.Add(a, uint32(l1)+104)) = k
		l = *(*int64)(unsafe.Add(a, uint32(b)+48))
		n = base.I64_div_u_s(l, d)
		*(*int64)(unsafe.Add(a, uint32(l1)+88)) = n
		o = *(*int64)(unsafe.Add(a, uint32(b)+40))
		p = base.I64_div_u_s(o, d)
		*(*int64)(unsafe.Add(a, uint32(l1)+72)) = p
		x = o - p*d
		*(*uint32)(unsafe.Add(a, uint32(l1)+80)) = uint32(x)
		y = l - n*d
		*(*uint32)(unsafe.Add(a, uint32(l1)+96)) = uint32(y)
		z = j - k*d
		*(*uint32)(unsafe.Add(a, uint32(l1)+112)) = uint32(z)
		*(*int32)(unsafe.Add(a, uint32(l1)+140)) = f
		*(*int64)(unsafe.Add(a, uint32(l1)+132)) = c
		*(*int64)(unsafe.Add(a, uint32(l1)+124)) = c
		*(*int64)(unsafe.Add(a, uint32(l1)+116)) = c
		r = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
		i = (r + -2) & 255
		if 5 < uint32(i) {
			g = f
		} else {
			s = *(*int32)(unsafe.Add(a, uint32(i<<2)+uint32(_consts[194])))
			*(*int32)(unsafe.Add(a, uint32(l1+24))) = s
			g = f
		}
	} else {
		*(*int32)(unsafe.Add(a, _consts[77])) = h
		g = -1
	}
	m.G0 = b + 64
	m.StepsLeft = e
	return g
}
func Fn6992(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var r, b, h, i, f, s, j, t, g int32
	var c, u, v, w, x, k, d, l, n, o, p, q, y, z, A int64
	r = m.G0
	b = r - 64
	m.G0 = b
	h = -1
	m.StepsLeft = e - 1
	i = Fn6966(m, l0, (l3^h)&1, l1, b)
	a = m.M
	e = m.StepsLeft
	if i == 0 {
		c = 0
		*(*int64)(unsafe.Add(a, uint32(l2)+24)) = c
		u = *(*int64)(unsafe.Add(a, uint32(b)+24))
		*(*int64)(unsafe.Add(a, uint32(l2)+16)) = u
		v = *(*int64)(unsafe.Add(a, uint32(b)+8))
		*(*int64)(unsafe.Add(a, uint32(l2)+8)) = v
		w = *(*int64)(unsafe.Add(a, uint32(b)))
		*(*int64)(unsafe.Add(a, uint32(l2))) = w
		*(*int64)(unsafe.Add(a, uint32(l2)+32)) = c
		*(*int64)(unsafe.Add(a, uint32(l2)+40)) = c
		*(*int64)(unsafe.Add(a, uint32(l2)+56)) = c
		x = *(*int64)(unsafe.Add(a, uint32(b)+32))
		*(*int64)(unsafe.Add(a, uint32(l2)+48)) = x
		*(*int64)(unsafe.Add(a, uint32(l2)+64)) = c
		f = 0
		*(*int32)(unsafe.Add(a, uint32(l2)+100)) = f
		*(*int32)(unsafe.Add(a, uint32(l2)+84)) = f
		k = *(*int64)(unsafe.Add(a, uint32(b)+56))
		d = 1000000000
		l = base.I64_div_u_s(k, d)
		*(*int64)(unsafe.Add(a, uint32(l2)+104)) = l
		n = *(*int64)(unsafe.Add(a, uint32(b)+48))
		o = base.I64_div_u_s(n, d)
		*(*int64)(unsafe.Add(a, uint32(l2)+88)) = o
		p = *(*int64)(unsafe.Add(a, uint32(b)+40))
		q = base.I64_div_u_s(p, d)
		*(*int64)(unsafe.Add(a, uint32(l2)+72)) = q
		y = p - q*d
		*(*uint32)(unsafe.Add(a, uint32(l2)+80)) = uint32(y)
		z = n - o*d
		*(*uint32)(unsafe.Add(a, uint32(l2)+96)) = uint32(z)
		A = k - l*d
		*(*uint32)(unsafe.Add(a, uint32(l2)+112)) = uint32(A)
		*(*int32)(unsafe.Add(a, uint32(l2)+140)) = f
		*(*int64)(unsafe.Add(a, uint32(l2)+132)) = c
		*(*int64)(unsafe.Add(a, uint32(l2)+124)) = c
		*(*int64)(unsafe.Add(a, uint32(l2)+116)) = c
		s = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
		j = (s + -2) & 255
		if 5 < uint32(j) {
			g = f
		} else {
			t = *(*int32)(unsafe.Add(a, uint32(j<<2)+uint32(_consts[195])))
			*(*int32)(unsafe.Add(a, uint32(l2+24))) = t
			g = f
		}
	} else {
		*(*int32)(unsafe.Add(a, _consts[77])) = i
		g = h
	}
	m.G0 = b + 64
	m.StepsLeft = e
	return g
}
func Fn7062(m *base.Module, l0 int64, l1 int32) int64 {
	C := m.M
	var d, e, p, q, r, f, s, a, D, t, b, c, g, h, u, v int32
	var w, x, i, y, z, j, k, l int32
	var n, A, B, o int64
	if 136 < uint64(l0+-2) {
		goto e
	}
	d = base.I32_wrap_i64(l0)
	e = (d + -68) >> 2
	if d&3 != 0 {
		goto f
	}
	p = e + -1
	if l1 == 0 {
		f = p
		goto a
	}
	q = p
	r = 1
g:
	*(*int32)(unsafe.Add(C, uint32(l1))) = r
	f = q
a:
	return base.I64_extend_i32_s(d*31536000 + f*86400 + 2087447296)
e:
	n = l0 + -100
	A = 400
	B = base.I64_div_s(n, A)
	o = n - B*A
	s = base.I32_wrap_i64(o)
	if o < 0 {
		goto h
	}
	a = s
i:
	if a != 0 {
		goto j
	}
	g = 1
	h = 0
k:
	u = 0
	if l1 != 0 {
		i = g
		y = h
		z = u
		goto b
	}
	j = g
	k = h
	l = u
c:
	return n*31536000 + base.I64_extend_i32_s(l+(k*24+(base.I32_wrap_i64(o>>63)+base.I32_wrap_i64(B))*97)-j)*86400 + 946771200
f:
	if l1 == 0 {
		f = e
		goto a
	}
	q = e
	r = 0
	goto g
b:
	*(*int32)(unsafe.Add(C, uint32(l1))) = i
	j = i
	k = y
	l = z
	goto c
l:
	v = int32(uint32(b) >> 2)
	w = 0
	x = base.B2i32(b&3 == w)
	if l1 == w {
		j = x
		k = c
		l = v
		goto c
	}
	i = x
	y = c
	z = v
	goto b
j:
	if a < 200 {
		goto m
	}
	if uint32(a) < 300 {
		goto n
	}
	b = a + -300
	c = 3
d:
	if b != 0 {
		goto l
	}
	g = 0
	h = c
	goto k
h:
	a = s + 400
	goto i
m:
	D = base.B2i32(99 < a)
	if 99 < a {
		goto o
	}
	t = a
p:
	b = t
	c = D
	goto d
n:
	b = a + -200
	c = 2
	goto d
o:
	t = a + -100
	goto p
}
func Fn7115(m *base.Module, l0 float64) float64 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, y, h int64
	var c, l, z, n int32
	var A, B, C, o, p, q, D, E, d, i, F, G, H, I, J, j float64
	var r, k, s, e, t, u, v, w, x float64
	_ = z
	f = base.I64_reinterpret_f64(l0)
	c = base.I32_wrap_i64(int64(uint64(f)>>52)) & 2047
	if 63 <= uint32(c+-969) {
		goto a
	}
	l = c
b:
	z = 0
	C = *(*float64)(unsafe.Add(b, _consts[196]))
	o = *(*float64)(unsafe.Add(b, _consts[197]))
	p = base.F64_add(base.F64_mul(l0, C), o)
	q = base.F64_sub(p, o)
	D = *(*float64)(unsafe.Add(b, _consts[198]))
	E = *(*float64)(unsafe.Add(b, _consts[199]))
	d = base.F64_add(base.F64_mul(q, D), base.F64_add(base.F64_mul(q, E), l0))
	i = base.F64_mul(d, d)
	F = *(*float64)(unsafe.Add(b, _consts[200]))
	G = *(*float64)(unsafe.Add(b, _consts[201]))
	H = *(*float64)(unsafe.Add(b, _consts[202]))
	I = *(*float64)(unsafe.Add(b, _consts[203]))
	g = base.I64_reinterpret_f64(p)
	n = base.I32_wrap_i64(g) << 4 & 2032
	J = *(*float64)(unsafe.Add(b, uint32(n)+uint32(_consts[204])))
	j = base.F64_add(base.F64_mul(base.F64_mul(i, i), base.F64_add(base.F64_mul(d, F), G)), base.F64_add(base.F64_mul(i, base.F64_add(base.F64_mul(d, H), I)), base.F64_add(J, d)))
	y = *(*int64)(unsafe.Add(b, uint32(n)+uint32(_consts[205])))
	h = y + g<<45
	if l != 0 {
		goto c
	}
	if g&2147483648 != 0 {
		goto d
	}
	r = base.F64_reinterpret_i64(h + -4544132024016830464)
	w = base.F64_mul(base.F64_add(base.F64_mul(r, j), r), float64(5.486124068793689e+303))
e:
	m.StepsLeft = a
	return w
a:
	if !(969 <= uint32(c)) {
		m.StepsLeft = a
		return float64(1)
	}
	if uint32(c) < 1033 {
		l = 0
		goto b
	}
	if f == -4503599627370496 {
		m.StepsLeft = a
		return float64(0)
	}
	if c == 2047 {
		m.StepsLeft = a
		return base.F64_add(l0, float64(1))
	}
	if !(-1 < f) {
		m.StepsLeft = a - 1
		A = Fn7112(m, 0, float64(1.2882297539194267e-231))
		b = m.M
		a = m.StepsLeft
		m.StepsLeft = a
		return A
	}
	m.StepsLeft = a - 1
	B = Fn7112(m, 0, float64(3.105036184601418e+231))
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return B
c:
	x = base.F64_reinterpret_i64(h)
	m.StepsLeft = a
	return base.F64_add(base.F64_mul(x, j), x)
d:
	k = base.F64_reinterpret_i64(h + 4602678819172646912)
	s = base.F64_mul(k, j)
	e = base.F64_add(s, k)
	if base.F64_lt(e, float64(1)) == 0 {
		v = e
		goto f
	}
	t = float64(1)
	u = base.F64_add(e, t)
	v = base.F64_add(base.F64_add(u, base.F64_add(base.F64_add(s, base.F64_sub(k, e)), base.F64_add(e, base.F64_sub(t, u)))), float64(-1))
f:
	w = base.F64_mul(v, float64(2.2250738585072014e-308))
	goto e
}
func Fn7121(m *base.Module, l0 float64, l1 float64) float64 {
	var d, e, f, a, n, o, b, c, i, p, q, r, s, g, j, t float64
	var h, k, u float64
	var y int32
	var l, v, w, x int64
	_ = y
	d = base.F64_abs(l0)
	e = base.F64_abs(l1)
	y = base.B2i32(uint64(base.I64_reinterpret_f64(d)) < uint64(base.I64_reinterpret_f64(e)))
	if uint64(base.I64_reinterpret_f64(d)) < uint64(base.I64_reinterpret_f64(e)) {
		goto c
	}
	f = e
d:
	l = base.I64_reinterpret_f64(f)
	v = int64(uint64(l) >> 52)
	if v == 2047 {
		u = f
		goto a
	}
	if uint64(base.I64_reinterpret_f64(d)) < uint64(base.I64_reinterpret_f64(e)) {
		goto e
	}
	a = d
f:
	if base.B2i32(l == 0) == 0 {
		goto g
	}
	return a
a:
	return u
c:
	f = d
	goto d
e:
	a = e
	goto f
g:
	w = base.I64_reinterpret_f64(a)
	x = int64(uint64(w) >> 52)
	if x == 2047 {
		return a
	}
	if !(base.I32_wrap_i64(x)-base.I32_wrap_i64(v) < 65) {
		return base.F64_add(d, e)
	}
	if uint64(w) < 6908521828386340864 {
		goto h
	}
	n = float64(1.90109156629516e-211)
	b = base.F64_mul(f, n)
	c = base.F64_mul(a, n)
	i = float64(5.260135901548374e+210)
b:
	p = base.F64_mul(c, c)
	q = base.F64_mul(b, b)
	r = float64(1.34217729e+08)
	s = base.F64_mul(b, r)
	g = base.F64_add(s, base.F64_sub(b, s))
	j = base.F64_sub(b, g)
	t = base.F64_mul(c, r)
	h = base.F64_add(t, base.F64_sub(c, t))
	k = base.F64_sub(c, h)
	u = base.F64_mul(i, base.F64_sqrt(base.F64_add(p, base.F64_add(q, base.F64_add(base.F64_add(base.F64_mul(j, j), base.F64_add(base.F64_mul(base.F64_add(g, g), j), base.F64_sub(base.F64_mul(g, g), q))), base.F64_add(base.F64_mul(k, k), base.F64_add(base.F64_mul(base.F64_add(h, h), k), base.F64_sub(base.F64_mul(h, h), p))))))))
	goto a
h:
	if 2580562586483294207 < uint64(l) {
		b = f
		c = a
		i = float64(1)
		goto b
	}
	o = float64(5.260135901548374e+210)
	b = base.F64_mul(f, o)
	c = base.F64_mul(a, o)
	i = float64(1.90109156629516e-211)
	goto b
}
func Fn7134(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b := m.M
	var p, a, g, h, i, j, d int32
	var k, l, q, r, n, o, s, t, e, f, u, v int64
	p = m.G0
	a = p - 80
	m.G0 = a
	if l3 < 16384 {
		if -16383 < l3 {
			e = l1
			f = l2
			d = l3
		} else {
			m.StepsLeft = c - 1
			Fn7256(m, a+64, l1, l2, 0, 32088147345014784)
			b = m.M
			c = m.StepsLeft
			n = *(*int64)(unsafe.Add(b, uint32(a)+72))
			o = *(*int64)(unsafe.Add(b, uint32(a)+64))
			if uint32(l3) <= 4294934644 {
				m.StepsLeft = c - 1
				Fn7256(m, a+48, o, n, 0, 32088147345014784)
				b = m.M
				c = m.StepsLeft
				i = -48920
				if uint32(i) < uint32(l3) {
					j = l3
				} else {
					j = i
				}
				s = *(*int64)(unsafe.Add(b, uint32(a)+56))
				t = *(*int64)(unsafe.Add(b, uint32(a)+48))
				e = t
				f = s
				d = j + 32538
			} else {
				e = o
				f = n
				d = l3 + 16269
			}
		}
	} else {
		m.StepsLeft = c - 1
		Fn7256(m, a+32, l1, l2, 0, 9222809086901354496)
		b = m.M
		c = m.StepsLeft
		k = *(*int64)(unsafe.Add(b, uint32(a)+40))
		l = *(*int64)(unsafe.Add(b, uint32(a)+32))
		if 32767 <= uint32(l3) {
			m.StepsLeft = c - 1
			Fn7256(m, a+16, l, k, 0, 9222809086901354496)
			b = m.M
			c = m.StepsLeft
			g = 49149
			if uint32(l3) < uint32(g) {
				h = l3
			} else {
				h = g
			}
			q = *(*int64)(unsafe.Add(b, uint32(a)+24))
			r = *(*int64)(unsafe.Add(b, uint32(a)+16))
			e = r
			f = q
			d = h + -32766
		} else {
			e = l
			f = k
			d = l3 + -16383
		}
	}
	m.StepsLeft = c - 1
	Fn7256(m, a, e, f, 0, base.I64_extend_i32_u(d+16383)<<48)
	b = m.M
	c = m.StepsLeft
	u = *(*int64)(unsafe.Add(b, uint32(a)+8))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = u
	v = *(*int64)(unsafe.Add(b, uint32(a)))
	*(*int64)(unsafe.Add(b, uint32(l0))) = v
	m.G0 = a + 80
	m.StepsLeft = c
	return
}
func Fn7141(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, g, h, i, r, j, e, k, l, f, s, n, o, p, t int32
	var q, b int32
	if l1 == 0 {
		return 0
	}
	if l2 == 0 {
		goto a
	}
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	d = base.I32_extend8_s(c)
	if d < 0 {
		goto c
	}
	if l0 == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = c
d:
	return base.B2i32(d != 0)
b:
	return b
a:
	*(*int32)(unsafe.Add(a, _consts[77])) = 25
	b = -1
	goto b
c:
	g = *(*int32)(unsafe.Add(a, _consts[206]))
	if g != 0 {
		i = g
		goto e
	}
	h = 28034768
	*(*int32)(unsafe.Add(a, _consts[206])) = h
	i = h
e:
	r = *(*int32)(unsafe.Add(a, uint32(i)))
	if r != 0 {
		goto f
	}
	if l0 == 0 {
		b = 1
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = d & 57343
	return 1
f:
	j = c + -194
	if 50 < uint32(j) {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(j<<2)+uint32(_consts[207])))
	if 3 < uint32(l2) {
		goto g
	}
	if e<<(uint(l2*6+-6)%32) < 0 {
		goto a
	}
g:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	l = int32(uint32(k) >> 3)
	if 7 < uint32(l+-16|(l+e>>26)) {
		goto a
	}
	f = k + -128 | e<<6
	if f < 0 {
		goto h
	}
	if l0 == 0 {
		b = 2
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = f
	return 2
h:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	n = s + -128
	if 63 < uint32(n) {
		goto a
	}
	o = f << 6
	p = n | o
	if o < 0 {
		goto i
	}
	if l0 == 0 {
		b = 3
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = p
	return 3
i:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	q = t + -128
	if 63 < uint32(q) {
		goto a
	}
	if l0 == 0 {
		b = 4
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = q | p<<6
	return 4
}
func Fn7142(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var a, e, f, g, k, l, n, h, i, o, p, q, c, d, r, s int32
	var t, u, j int32
	a = l1
	if l0 == 0 {
		j = 1
		goto a
	}
	if 127 < uint32(a) {
		goto b
	}
	*(*uint8)(unsafe.Add(b, uint32(l0))) = uint8(a)
	return 1
a:
	return j
b:
	e = *(*int32)(unsafe.Add(b, _consts[206]))
	if e != 0 {
		g = e
		goto c
	}
	f = 28034768
	*(*int32)(unsafe.Add(b, _consts[206])) = f
	g = f
c:
	k = *(*int32)(unsafe.Add(b, uint32(g)))
	if k != 0 {
		goto d
	}
	if a&-128 == 57216 {
		goto e
	}
	*(*int32)(unsafe.Add(b, _consts[77])) = 25
f:
	j = -1
	goto a
d:
	if 2047 < uint32(a) {
		goto g
	}
	l = a&63 | 128
	*(*uint8)(unsafe.Add(b, uint32(l0)+1)) = uint8(l)
	n = int32(uint32(a)>>6) | 192
	*(*uint8)(unsafe.Add(b, uint32(l0))) = uint8(n)
	return 2
e:
	*(*uint8)(unsafe.Add(b, uint32(l0))) = uint8(a)
	return 1
g:
	if uint32(a) < 55296 {
		goto h
	}
	if a&-8192 != 57344 {
		goto i
	}
h:
	h = 63
	i = 128
	o = a&h | i
	*(*uint8)(unsafe.Add(b, uint32(l0)+2)) = uint8(o)
	p = int32(uint32(a)>>12) | 224
	*(*uint8)(unsafe.Add(b, uint32(l0))) = uint8(p)
	q = int32(uint32(a)>>6)&h | i
	*(*uint8)(unsafe.Add(b, uint32(l0)+1)) = uint8(q)
	return 3
i:
	if !(1048575 < uint32(a+-65536)) {
		c = 63
		d = 128
		r = a&c | d
		*(*uint8)(unsafe.Add(b, uint32(l0)+3)) = uint8(r)
		s = int32(uint32(a)>>18) | 240
		*(*uint8)(unsafe.Add(b, uint32(l0))) = uint8(s)
		t = int32(uint32(a)>>6)&c | d
		*(*uint8)(unsafe.Add(b, uint32(l0)+2)) = uint8(t)
		u = int32(uint32(a)>>12)&c | d
		*(*uint8)(unsafe.Add(b, uint32(l0)+1)) = uint8(u)
		return 4
	}
	*(*int32)(unsafe.Add(b, _consts[77])) = 25
	goto f
}
func Fn7158(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, v, w, x, y, e, z, A, B, C, D, f, i, c, g, E int32
	var F, j, G, H, I, J, k, l, K, L, d, n, o, N, O, p int32
	var P, Q, R, S, q, r, T, U, s int32
	var V, t, W, u int64
	_, _, _, _ = H, Q, V, W
	if l0 != 0 {
		goto d
	}
	h = 0
	v = *(*int32)(unsafe.Add(a, _consts[208]))
	if v == h {
		e = h
		goto e
	}
	w = *(*int32)(unsafe.Add(a, _consts[208]))
	m.StepsLeft = b - 1
	x = Fn7158(m, w)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	e = x
e:
	z = 0
	A = *(*int32)(unsafe.Add(a, _consts[209]))
	if A == z {
		f = e
		goto f
	}
	B = *(*int32)(unsafe.Add(a, _consts[209]))
	m.StepsLeft = b - 1
	C = Fn7158(m, B)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	f = C | e
f:
	i = *(*int32)(unsafe.Add(a, _consts[210]))
	if i == 0 {
		o = f
		goto g
	}
	c = i
	g = f
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+20))
	F = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if E == F {
		d = g
		goto b
	}
	j = 0
	G = *(*int32)(unsafe.Add(a, uint32(c)+32))
	m.StepsLeft = b - 1
	H = m.T0[G].(func(*base.Module, int32, int32, int32) int32)(m, c, j, j)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if J != 0 {
		goto i
	}
	d = -1
b:
	n = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if n != 0 {
		c = n
		g = d
		goto h
	}
	o = d
g:
	m.StepsLeft = b
	return o
d:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	O = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if N == O {
		goto c
	}
	p = 0
	P = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	m.StepsLeft = b - 1
	Q = m.T0[P].(func(*base.Module, int32, int32, int32) int32)(m, l0, p, p)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if S != 0 {
		goto c
	}
	m.StepsLeft = b
	return -1
a:
	m.StepsLeft = b
	return 0
i:
	k = *(*int32)(unsafe.Add(a, uint32(c)+4))
	l = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if k == l {
		goto j
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)+36))
	m.StepsLeft = b - 1
	V = m.T0[K].(func(*base.Module, int32, int64, int32) int64)(m, c, base.I64_extend_i32_s(k-l), 1)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
j:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 0
	t = 0
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = t
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = t
	d = g
	goto b
c:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if q == r {
		goto k
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	m.StepsLeft = b - 1
	W = m.T0[T].(func(*base.Module, int32, int64, int32) int64)(m, l0, base.I64_extend_i32_s(q-r), 1)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
k:
	s = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = s
	u = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = u
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = u
	m.StepsLeft = b
	return s
}
func Fn7206(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	e := m.M
	var u, I, h, v, w, i, J, j, x, y, k, K, l, z, A, B int32
	var n, L, C, d, a, b, N, o, r, O, D, E, F, s, t, p int32
	var f, g, q, G, P, H int32
	u = 0
	if l0&3 == u {
		goto d
	}
	if l2 == 0 {
		goto d
	}
	I = int32(*(*uint8)(unsafe.Add(e, uint32(l0))))
	if I != l1&255 {
		goto f
	}
	f = l0
	g = l2
b:
	q = f
	G = g
g:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	P = int32(*(*uint8)(unsafe.Add(e, uint32(q))))
	if P != l1&255 {
		goto h
	}
	m.StepsLeft = c
	return q
c:
	m.StepsLeft = c
	return 0
a:
	if d == 0 {
		goto c
	}
	N = int32(*(*uint8)(unsafe.Add(e, uint32(a))))
	if N == l1&255 {
		t = a
		p = b
		goto e
	}
	if uint32(b) < 4 {
		t = a
		p = b
		goto e
	}
	o = a
	r = b
i:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	O = *(*int32)(unsafe.Add(e, uint32(o)))
	D = O ^ l1&255*16843009
	E = -2139062144
	if (16843008-D|D)&E != E {
		f = o
		g = r
		goto b
	}
	F = o + 4
	s = r + -4
	if 3 < uint32(s) {
		o = F
		r = s
		goto i
	}
	t = F
	p = s
e:
	if p == 0 {
		goto c
	}
	f = t
	g = p
	goto b
d:
	d = base.B2i32(l2 != u)
	a = l0
	b = l2
	goto a
f:
	h = l2 + -1
	v = 0
	w = base.B2i32(h != v)
	i = l0 + 1
	if i&3 == v {
		d = w
		a = i
		b = h
		goto a
	}
	if h == 0 {
		d = w
		a = i
		b = h
		goto a
	}
	J = int32(*(*uint8)(unsafe.Add(e, uint32(i))))
	if J == l1&255 {
		f = i
		g = h
		goto b
	}
	j = l2 + -2
	x = 0
	y = base.B2i32(j != x)
	k = l0 + 2
	if k&3 == x {
		d = y
		a = k
		b = j
		goto a
	}
	if j == 0 {
		d = y
		a = k
		b = j
		goto a
	}
	K = int32(*(*uint8)(unsafe.Add(e, uint32(k))))
	if K == l1&255 {
		f = k
		g = j
		goto b
	}
	l = l2 + -3
	z = 0
	A = base.B2i32(l != z)
	B = 3
	n = l0 + B
	if n&B == z {
		d = A
		a = n
		b = l
		goto a
	}
	if l == 0 {
		d = A
		a = n
		b = l
		goto a
	}
	L = int32(*(*uint8)(unsafe.Add(e, uint32(n))))
	if L == l1&255 {
		f = n
		g = l
		goto b
	}
	C = l2 + -4
	d = base.B2i32(C != 0)
	a = l0 + 4
	b = C
	goto a
h:
	H = G + -1
	if H != 0 {
		q = q + 1
		G = H
		goto g
	}
	goto c
	goto c
}
func Fn7212(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var w, x, V, j, W, k, X, y, l, Y, o, e, z, A, B, C int32
	var p, D, E, F, q, G, H, Z, f, I, g, J, h, K, L, i int32
	var N, d, r, O, s, P, Q, R, t, u, S, v, T, n, U, c int32
	w = l1 & 255
	if w == 0 {
		goto f
	}
	if l0&3 == 0 {
		d = l0
		goto b
	}
	x = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if x != 0 {
		goto g
	}
	m.StepsLeft = a
	return l0
a:
	m.StepsLeft = a
	return c
b:
	r = *(*int32)(unsafe.Add(b, uint32(d)))
	O = -2139062144
	if (16843008-r|r)&O != O {
		v = d
		goto e
	}
	s = d
	P = r
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	Q = P ^ w*16843009
	R = -2139062144
	if (16843008-Q|Q)&R != R {
		v = s
		goto e
	}
	t = s + 4
	u = *(*int32)(unsafe.Add(b, uint32(t)))
	S = -2139062144
	if (16843008-u|u)&S == S {
		s = t
		P = u
		goto h
	}
	v = t
e:
	T = v + -1
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	n = T + 1
	U = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	if U == 0 {
		c = n
		goto a
	}
	if U != l1&255 {
		T = n
		goto i
	}
	c = n
	goto a
j:
	g = l0 + 1
	if g&3 != 0 {
		goto k
	}
	d = g
	goto b
f:
	if l0&3 == 0 {
		e = l0
		goto c
	}
	V = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if V != 0 {
		goto l
	}
	I = l0 - l0
m:
	m.StepsLeft = a
	return l0 + I
g:
	if x != l1&255 {
		goto j
	}
	m.StepsLeft = a
	return l0
d:
	I = f - l0
	goto m
c:
	z = e + -5
	A = e + -4
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	B = 4
	C = z + B
	p = A + B
	D = *(*int32)(unsafe.Add(b, uint32(p)))
	E = -2139062144
	if (16843008-D|D)&E == E {
		z = C
		A = p
		goto n
	}
	F = C
	q = p
o:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	G = 1
	H = F + G
	Z = int32(*(*uint8)(unsafe.Add(b, uint32(q))))
	if Z != 0 {
		F = H
		q = q + G
		goto o
	}
	f = H
	goto d
l:
	j = l0 + 1
	if j&3 == 0 {
		e = j
		goto c
	}
	W = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if W == 0 {
		f = j
		goto d
	}
	k = l0 + 2
	if k&3 == 0 {
		e = k
		goto c
	}
	X = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	if X == 0 {
		f = k
		goto d
	}
	y = 3
	l = l0 + y
	if l&y == 0 {
		e = l
		goto c
	}
	Y = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	if Y == 0 {
		f = l
		goto d
	}
	o = l0 + 4
	if o&3 != 0 {
		f = o
		goto d
	}
	e = o
	goto c
k:
	J = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if J == 0 {
		c = g
		goto a
	}
	if J == l1&255 {
		c = g
		goto a
	}
	h = l0 + 2
	if h&3 == 0 {
		d = h
		goto b
	}
	K = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if K == 0 {
		c = h
		goto a
	}
	if K == l1&255 {
		c = h
		goto a
	}
	L = 3
	i = l0 + L
	if i&L == 0 {
		d = i
		goto b
	}
	N = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if N == 0 {
		c = i
		goto a
	}
	if N == l1&255 {
		c = i
		goto a
	}
	d = l0 + 4
	goto b
}
func Fn7214(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var N, w, x, j, k, y, z, l, n, A, o, p, q, B, C, d int32
	var c, f, D, r, E, F, G, H, s, g, I, e, t, h, u, J int32
	var K, v, L, i int32
	if (l1^l0)&3 == 0 {
		goto d
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	e = l0
	t = l1
	h = N
c:
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(h)
	if h&255 != 0 {
		goto e
	}
	m.StepsLeft = b
	return e
b:
	m.StepsLeft = b
	return i
d:
	if l1&3 == 0 {
		d = l0
		c = l1
		goto a
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(w)
	if w != 0 {
		goto f
	}
	m.StepsLeft = b
	return l0
a:
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	D = -2139062144
	if (16843008-f|f)&D != D {
		e = d
		t = c
		h = f
		goto c
	}
	r = d
	E = c
	F = f
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = F
	G = 4
	H = r + G
	s = E + G
	g = *(*int32)(unsafe.Add(a, uint32(s)))
	I = -2139062144
	if (16843008-g|g)&I == I {
		r = H
		E = s
		F = g
		goto g
	}
	e = H
	t = s
	h = g
	goto c
f:
	x = 1
	j = l0 + x
	k = l1 + x
	if k&3 == 0 {
		d = j
		c = k
		goto a
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(y)
	if y == 0 {
		i = j
		goto b
	}
	z = 2
	l = l0 + z
	n = l1 + z
	if n&3 == 0 {
		d = l
		c = n
		goto a
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(A)
	if A == 0 {
		i = l
		goto b
	}
	o = 3
	p = l0 + o
	q = l1 + o
	if q&o == 0 {
		d = p
		c = q
		goto a
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(B)
	if B == 0 {
		i = p
		goto b
	}
	C = 4
	d = l0 + C
	c = l1 + C
	goto a
e:
	u = t + 1
	J = e
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K = 1
	v = J + K
	L = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(L)
	if L != 0 {
		u = u + K
		J = v
		goto h
	}
	i = v
	goto b
}
func Fn7230(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, j, d, s, ae, c, k, l, t, af, u, v, w, n, x, y int32
	var z, A, B, C, D, ag, E, F, ah, G, H, I, o, J, K, L int32
	var N, O, P, ai, aj, Q, p, q, R, ak, al, S, am, T, U, V int32
	var W, X, Y, Z, f, r, aa, ab, ac, g, h, ad, an, e int32
	i = int32(*(*int8)(unsafe.Add(b, uint32(l1))))
	j = i & 255
	if j == 0 {
		m.StepsLeft = a
		return l0
	}
	d = 0
	m.StepsLeft = a - 1
	s = Fn7212(m, l0, i)
	b = m.M
	a = m.StepsLeft
	ae = int32(*(*uint8)(unsafe.Add(b, uint32(s))))
	if ae == i&255 {
		goto c
	}
	c = d
d:
	if c == 0 {
		e = d
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+1)))
	if k != 0 {
		goto e
	}
	m.StepsLeft = a
	return c
a:
	m.StepsLeft = a
	return e
c:
	c = s
	goto d
e:
	l = int32(*(*uint8)(unsafe.Add(b, uint32(c)+1)))
	if l == 0 {
		e = d
		goto a
	}
	t = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+2)))
	if t != 0 {
		goto f
	}
	af = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	u = 8
	v = af<<(uint(u)%32) | l
	w = j<<(uint(u)%32) | k
	if v != w {
		goto g
	}
	m.StepsLeft = a
	return c
f:
	D = int32(*(*uint8)(unsafe.Add(b, uint32(c)+2)))
	if D == 0 {
		e = d
		goto a
	}
	ag = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+3)))
	if ag != 0 {
		goto h
	}
	E = 8
	F = 16
	ah = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	G = 24
	H = D<<(uint(E)%32) | l<<(uint(F)%32) | ah<<(uint(G)%32)
	I = k<<(uint(F)%32) | j<<(uint(G)%32) | t<<(uint(E)%32)
	if H != I {
		goto i
	}
	m.StepsLeft = a
	return c
g:
	n = c
	x = v
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	y = n + 1
	z = int32(*(*uint8)(unsafe.Add(b, uint32(n+2))))
	A = z & 255
	if A == 0 {
		goto k
	}
	B = x<<8&65280 | A
	if B != w {
		n = y
		x = B
		goto j
	}
k:
	if z&255 != 0 {
		goto l
	}
	C = 0
m:
	m.StepsLeft = a
	return C
l:
	C = y
	goto m
h:
	ai = int32(*(*uint8)(unsafe.Add(b, uint32(c)+3)))
	if ai == 0 {
		e = d
		goto a
	}
	aj = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+4)))
	if aj != 0 {
		goto n
	}
	Q = 0
	p = c + 3
	q = int32(*(*uint8)(unsafe.Add(b, uint32(c)+3)))
	R = base.B2i32(q != Q)
	if q == Q {
		g = p
		h = R
		goto b
	}
	ak = int32(*(*uint8)(unsafe.Add(b, uint32(c)+1)))
	al = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	S = 24
	am = int32(*(*uint8)(unsafe.Add(b, uint32(c)+2)))
	T = 8
	U = ak<<16 | al<<(uint(S)%32) | am<<(uint(T)%32) | q
	V = *(*int32)(unsafe.Add(b, uint32(l1)))
	W = 16711935
	X = base.I32_rotr(V&W, T) | base.I32_rotr(V, S)&W
	if U == X {
		g = p
		h = R
		goto b
	}
	Y = p
	Z = U
o:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	f = Y + 1
	r = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	aa = 0
	ab = base.B2i32(r != aa)
	if r == aa {
		g = f
		h = ab
		goto b
	}
	ac = Z<<8 | r
	if ac != X {
		Y = f
		Z = ac
		goto o
	}
	g = f
	h = ab
b:
	if h != 0 {
		goto p
	}
	ad = 0
q:
	m.StepsLeft = a
	return ad
i:
	o = c
	J = H
r:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	K = o + 1
	L = int32(*(*uint8)(unsafe.Add(b, uint32(o+3))))
	N = L & 255
	if N == 0 {
		goto s
	}
	O = (J | N) << 8
	if O != I {
		o = K
		J = O
		goto r
	}
s:
	if L&255 != 0 {
		goto t
	}
	P = 0
u:
	m.StepsLeft = a
	return P
t:
	P = K
	goto u
n:
	m.StepsLeft = a - 1
	an = Fn7232(m, c, l1)
	b = m.M
	a = m.StepsLeft
	e = an
	goto a
p:
	ad = g + -3
	goto q
}
