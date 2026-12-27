package p94

import (
	base "github.com/syumai/go-php/internal/internal/wasm2go/base"
	_ "github.com/syumai/go-php/internal/internal/wasm2go/p88"
	"unsafe"
)

func Fn122(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, e, k, l, f, n, o, p, c, q, r, s, g, t, u, v int32
	var d, w, x, h, y, i int32
	var z, A int64
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if j == 0 {
		goto a
	}
	e = 13690504
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[1])) = k
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+57)))
	if l != 0 {
		goto b
	}
c:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+89)))
	if s != 0 {
		goto d
	}
e:
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	y = *(*int32)(unsafe.Add(a, _consts[1]))
	i = (y - h) >> 4
f:
	*(*int32)(unsafe.Add(a, uint32(l2))) = i
	m.StepsLeft = b
	return 0
a:
	*(*int32)(unsafe.Add(a, uint32(l1))) = l0 + 48
	i = 1
	goto f
b:
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	n = *(*int32)(unsafe.Add(a, _consts[2]))
	if f == n {
		goto g
	}
	c = f
h:
	z = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = q
	*(*int64)(unsafe.Add(a, uint32(c))) = z
	r = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = r + 16
	goto c
g:
	m.StepsLeft = b - 1
	Fn4678(m, e)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		p = *(*int32)(unsafe.Add(a, _consts[1]))
		c = p
		goto h
	}
i:
	m.StepsLeft = b
	return 0
d:
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	t = *(*int32)(unsafe.Add(a, _consts[2]))
	if g == t {
		goto j
	}
	d = g
k:
	A = *(*int64)(unsafe.Add(a, uint32(l0)+80))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = w
	*(*int64)(unsafe.Add(a, uint32(d))) = A
	x = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = x + 16
	goto e
j:
	m.StepsLeft = b - 1
	Fn4678(m, e)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto i
	}
	v = *(*int32)(unsafe.Add(a, _consts[1]))
	d = v
	goto k
}
func Fn169(m *base.Module, l0 int32) int32 {
	var a int32
	switch l0 - 1 {
	case 0:
		a = 51
		goto a
	case 1:
		goto c
	case 2:
		goto d
	case 3:
		goto e
	case 4:
		goto f
	case 5:
		goto g
	case 6:
		goto h
	case 7:
		goto b
	case 8:
		goto i
	case 9:
		goto j
	case 10:
		goto k
	case 11:
		goto l
	case 12, 13, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46:
		goto m
	case 14:
		goto n
	case 15:
		goto o
	case 16:
		goto p
	case 17, 47:
		goto q
	case 18:
		goto r
	case 19:
		goto s
	case 20:
		goto t
	default:
	}
	if l0 == 53 {
		goto b
	}
	if l0 == 170 {
		goto u
	}
o:
	return 52
a:
	return a
c:
	a = 70
	goto a
m:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	return 69
k:
	return 68
j:
	return 67
i:
	return 66
u:
	return 65
t:
	return 64
s:
	return 63
r:
	return 62
q:
	return 61
p:
	return 60
b:
	return 59
h:
	return 58
g:
	return 57
f:
	return 56
e:
	return 55
l:
	return 54
d:
	return 53
}
func Fn170(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, o, p, i, j, k, c, l, q, r, s, d, t, f, u, v int32
	var g, w, x, e, y, z, n, A, B int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+27)))
	if o&8 != 0 {
		goto d
	}
	i = 0
e:
	if h != 0 {
		goto f
	}
	j = 0
g:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	l = c + 48
	q = *(*int32)(unsafe.Add(a, uint32(c)+204))
	r = *(*int32)(unsafe.Add(a, uint32(c)+208))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(c)+54)))
	if s&4 == 0 {
		goto h
	}
	m.StepsLeft = b - 1
	d = Fn4999(m)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	base.MemoryCopy(m, d, l, int32(156))
	f = *(*int32)(unsafe.Add(a, uint32(d)+8))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if u&64 != 0 {
		g = d
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = v + 1
	g = d
b:
	m.StepsLeft = b - 1
	Fn3240(m, g, q, r, l1, h, j, i, 0)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn3967(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(k)+8))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if y&64 != 0 {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	n = z - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = n
	if n != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4966(m, e)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
c:
	m.StepsLeft = b - 1
	Fn4966(m, k)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	m.StepsLeft = b
	return
d:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	i = p
	goto e
f:
	j = l0 + 48
	goto g
h:
	g = l
	goto b
a:
	m.StepsLeft = b
	return
}
func Fn189(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, v, e, w, x, f, y, z, A, B, d, C, D, E, F, G int32
	var H, I, J, K, L, g, h, i, N, p, j, k, l, q, r, s int32
	var n, t, o, c int32
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if u != 8 {
		goto b
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if v != 8 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	w = *(*int32)(unsafe.Add(a, uint32(e)+20))
	x = *(*int32)(unsafe.Add(a, uint32(w)+96))
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(f)+20))
	z = *(*int32)(unsafe.Add(a, uint32(y)+96))
	if x == z {
		goto d
	}
b:
	m.StepsLeft = b - 1
	A = Fn4469(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto e
	}
	m.StepsLeft = b
	return A
d:
	d = 1
	C = int32(*(*uint8)(unsafe.Add(a, uint32(e)+54)))
	if C&128 == 0 {
		c = d
		goto a
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(f)+54)))
	if D&128 == 0 {
		c = d
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(e)+204))
	F = *(*int32)(unsafe.Add(a, uint32(f)+204))
	if E != F {
		c = d
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(e)+208))
	H = *(*int32)(unsafe.Add(a, uint32(f)+208))
	if G != H {
		c = d
		goto a
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(e)+48)))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(f)+48)))
	if I != J {
		c = d
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(e)+60))
	L = *(*int32)(unsafe.Add(a, uint32(f)+60))
	if K != L {
		c = d
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)+56))
	h = *(*int32)(unsafe.Add(a, uint32(f)+56))
	if g != h {
		goto f
	}
g:
	c = 0
a:
	m.StepsLeft = b
	return c
e:
	m.StepsLeft = b
	return 0
f:
	i = *(*int32)(unsafe.Add(a, uint32(g)+12))
	N = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if i != N {
		c = d
		goto a
	}
	p = 16
	j = 0
	if i == j {
		o = j
		goto c
	}
	k = g + p
	l = h + p
	q = i
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if r == s {
		goto i
	}
	o = r - s
c:
	if o != 0 {
		c = d
		goto a
	}
	goto g
i:
	n = 1
	t = q - n
	if t != 0 {
		k = k + n
		l = l + n
		q = t
		goto h
	}
	o = j
	goto c
}
func Fn243(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, c, h, i, u, j, e, f, k, l, v, n, o, p, q, w int32
	var r, g, x, s, d, y, z, A, B, C int32
	t = m.G0
	c = t - 16
	m.G0 = c
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 2 <= uint32(h) {
		goto d
	}
	if h == 0 {
		d = 1
		goto a
	}
	e = l0 + 48
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if f == 6 {
		goto e
	}
	k = 1
	if f == k {
		d = f
		goto a
	}
	m.StepsLeft = b - 1
	l = Fn690(m, e, 1)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	if l != 0 {
		g = l
		goto c
	}
	n = 9
	o = e
	p = k
	q = 5
f:
	m.StepsLeft = b - 1
	Fn673(m, n, p, 0, q, o)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
g:
	m.G0 = c + 16
	m.StepsLeft = b
	return
a:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
	y = *(*int32)(unsafe.Add(a, _consts[3]))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	A = *(*int32)(unsafe.Add(a, _consts[4]))
	B = *(*int32)(unsafe.Add(a, uint32(A)+112))
	m.StepsLeft = b - 1
	Fn789(m, y, z, B, c)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	goto g
c:
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	x = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if x&64 != 0 {
		goto h
	}
	s = 262
i:
	d = s
	goto a
e:
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	if r == 0 {
		d = 1
		goto a
	}
	g = r
	goto c
d:
	i = 1
	m.StepsLeft = b - 1
	Fn672(m, 0, i)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u == 0 {
		j = 0
		n = i
		o = j
		p = 0
		q = j
		goto f
	}
b:
	m.StepsLeft = b
	return
h:
	s = 6
	goto i
}
func Fn265(m *base.Module, l0 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var g, d, b, i, j, k, l, n, f, h, e, o, p, q, r int32
	var s, t int64
	_, _ = l, q
	g = 0
	d = m.G0
	b = d + -64
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = i | 8192
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	j = *(*int32)(unsafe.Add(a, _consts[4]))
	k = *(*int32)(unsafe.Add(a, uint32(j)+196))
	s = *(*int64)(unsafe.Add(a, _consts[5]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = s
	m.StepsLeft = c - 1
	l = Fn774(m, l0, k, d+-16, 129, g, d+-48)
	a = m.M
	c = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+308))
	if f != 0 {
		goto c
	}
d:
	m.G0 = b - -64
	m.StepsLeft = c
	return
b:
	m.StepsLeft = c
	return
c:
	h = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	switch f - 13 {
	case 0:
		goto e
	default:
	case 3:
		goto f
	case 5:
		e = 12
		goto a
	}
	e = int32(1) << (uint(f) % 32)
a:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	o = *(*int32)(unsafe.Add(a, _consts[4]))
	p = *(*int32)(unsafe.Add(a, uint32(o)+92))
	t = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = t
	m.StepsLeft = c - 1
	q = Fn774(m, l0, p, d+-32, 129, 0, d+-56)
	a = m.M
	c = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	goto d
f:
	e = 1022
	goto a
e:
	e = 2097152
	goto a
}
func Fn364(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, j, p, d, k, g, l, n, h, c, q, e, r, i, f, s int32
	var t int32
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if o == 1 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, _consts[6]))
	k = *(*int32)(unsafe.Add(a, uint32(d)+4))
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	if 96 <= uint32(k-g) {
		goto c
	}
	l = 112
	n = k - d
	if uint32(n) <= uint32(l) {
		goto d
	}
	h = n
e:
	m.StepsLeft = b - 1
	c = Fn5014(m, h)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
	*(*int32)(unsafe.Add(a, _consts[6])) = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + h
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 112
	e = c + 16
g:
	base.MemoryCopy(m, e, l0, int32(92))
	r = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = r | 33554432
	i = e
h:
	f = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if f == 0 {
		goto a
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if s&64 != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = t + 1
a:
	m.StepsLeft = b
	return i
b:
	m.StepsLeft = b - 1
	j = Fn4964(m, 92)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p == 0 {
		base.MemoryCopy(m, j, l0, int32(92))
		i = j
		goto h
	}
f:
	m.StepsLeft = b
	return 0
c:
	*(*int32)(unsafe.Add(a, uint32(d))) = g + 96
	e = g
	goto g
d:
	h = l
	goto e
}
func Fn474(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, c, j, k, l, n, o, p, q, r, f, s, t, d, u, g int32
	var v, w, x, h, y, z, e, A, B, C int32
	var D, E int64
	_, _, _, _, _ = n, r, v, x, B
	i = m.G0
	c = i - 16
	m.G0 = c
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if j != 0 {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, _consts[7])))
	if l != 0 {
		goto b
	}
c:
	q = *(*int32)(unsafe.Add(a, _consts[9]))
	if q == 0 {
		goto d
	}
	r = 13689824
	f = *(*int32)(unsafe.Add(a, _consts[10]))
	if f <= 0 {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, _consts[11]))
	t = *(*int32)(unsafe.Add(a, _consts[12]))
	d = s + t*(f-1)
f:
	if d != 0 {
		goto g
	}
	g = -1
h:
	*(*int32)(unsafe.Add(a, _consts[13])) = g
	v = 13689824
	w = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, _consts[10])) = w - 1
	x = 13689840
	h = *(*int32)(unsafe.Add(a, _consts[9]))
	if h <= 0 {
		goto i
	}
	y = *(*int32)(unsafe.Add(a, _consts[14]))
	z = *(*int32)(unsafe.Add(a, _consts[15]))
	e = y + z*(h-1)
j:
	E = *(*int64)(unsafe.Add(a, uint32(e)))
	A = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, _consts[7])) = A
	*(*int64)(unsafe.Add(a, _consts[8])) = E
	B = 13689840
	C = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, _consts[9])) = C - 1
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
l:
	m.G0 = c + 16
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b - 1
	Fn671(m)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		goto l
	}
m:
	m.StepsLeft = b
	return
b:
	n = 13689800
	o = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, _consts[7])) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = o
	D = *(*int64)(unsafe.Add(a, _consts[8]))
	*(*int64)(unsafe.Add(a, uint32(c))) = D
	m.StepsLeft = b - 1
	Fn4682(m, c)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto m
	}
	goto c
d:
	*(*int32)(unsafe.Add(a, _consts[7])) = 0
	goto k
e:
	d = 0
	goto f
g:
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	g = u
	goto h
i:
	e = 0
	goto j
}
func Fn594(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, g, e, h, i, c, j, k, f int32
	m.StepsLeft = a - 1
	d = Fn592(m, 128, l0)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	e = int32(*(*uint16)(unsafe.Add(b, uint32(l0))))
	if e == 4 {
		goto c
	}
	if e == 549 {
		goto d
	}
	c = 0
b:
	if c != 0 {
		goto e
	}
	f = d
f:
	m.StepsLeft = a
	return f
a:
	m.StepsLeft = a
	return 0
c:
	c = 1
	goto b
d:
	h = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	i = int32(*(*uint16)(unsafe.Add(b, uint32(h))))
	c = base.B2i32(i == 4)
	goto b
e:
	m.StepsLeft = a - 1
	j = Fn578(m, d)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	f = j
	goto f
}
func Fn601(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, s, f, ag, K, L, g, t, u, N, d, v, h, ah, O, P int32
	var i, w, x, Q, ai, R, y, S, j, z, A, T, aj, U, k, V int32
	var B, W, l, C, D, X, e, E, n, ak, Y, Z, o, F, G, aa int32
	var al, ab, H, ac, p, I, J, ad, am, ae, q, af, r int32
	c = l0
	s = 0
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		f = int32(*(*uint16)(unsafe.Add(b, uint32(c))))
		if f != 3 {
			break
		}
		ag = *(*int32)(unsafe.Add(b, uint32(c)+16))
		c = ag
		s = s + 24
		continue
		break
	}
	switch f + -64 {
	case 0, 1:
		r = 24
	case 2:
		r = 12
	default:
		if f&128 != 0 {
			K = 12
			L = *(*int32)(unsafe.Add(b, uint32(c)+8))
			g = L<<2 + K
			t = L
			u = c + K
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				if t == 0 {
					r = g
					break
				}
				N = *(*int32)(unsafe.Add(b, uint32(u)))
				if N != 0 {
					d = N
					v = 0
					for {
						a--
						if a < 0 {
							a = base.StepsOut(m, a)
						}
						h = int32(*(*uint16)(unsafe.Add(b, uint32(d))))
						if h != 3 {
							break
						}
						ah = *(*int32)(unsafe.Add(b, uint32(d)+16))
						d = ah
						v = v + 24
						continue
						break
					}
					switch h + -64 {
					case 0, 1:
						k = 24
					case 2:
						k = 12
					default:
						if h&128 != 0 {
							O = 12
							P = *(*int32)(unsafe.Add(b, uint32(d)+8))
							i = P<<2 + O
							w = P
							x = d + O
							for {
								a--
								if a < 0 {
									a = base.StepsOut(m, a)
								}
								if w == 0 {
									k = i
									break
								}
								Q = *(*int32)(unsafe.Add(b, uint32(x)))
								if Q != 0 {
									m.StepsLeft = a - 1
									ai = Fn601(m, Q)
									b = m.M
									a = m.StepsLeft
									R = ai + i
								} else {
									R = i
								}
								i = R
								w = w - 1
								x = x + 4
								continue
								break
							}
						} else {
							y = 8
							S = int32(uint32(h) >> (uint(y) % 32))
							j = S<<2 + y
							z = S
							A = d + y
							for {
								a--
								if a < 0 {
									a = base.StepsOut(m, a)
								}
								if z == 0 {
									k = j
									break
								}
								T = *(*int32)(unsafe.Add(b, uint32(A)))
								if T != 0 {
									m.StepsLeft = a - 1
									aj = Fn601(m, T)
									b = m.M
									a = m.StepsLeft
									U = aj + j
								} else {
									U = j
								}
								j = U
								z = z - 1
								A = A + 4
								continue
								break
							}
						}
					}
					V = k + v + g
				} else {
					V = g
				}
				g = V
				t = t - 1
				u = u + 4
				continue
				break
			}
		} else {
			B = 8
			W = int32(uint32(f) >> (uint(B) % 32))
			l = W<<2 + B
			C = W
			D = c + B
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				if C == 0 {
					r = l
					break
				}
				X = *(*int32)(unsafe.Add(b, uint32(D)))
				if X != 0 {
					e = X
					E = 0
					for {
						a--
						if a < 0 {
							a = base.StepsOut(m, a)
						}
						n = int32(*(*uint16)(unsafe.Add(b, uint32(e))))
						if n != 3 {
							break
						}
						ak = *(*int32)(unsafe.Add(b, uint32(e)+16))
						e = ak
						E = E + 24
						continue
						break
					}
					switch n + -64 {
					case 0, 1:
						q = 24
					case 2:
						q = 12
					default:
						if n&128 != 0 {
							Y = 12
							Z = *(*int32)(unsafe.Add(b, uint32(e)+8))
							o = Z<<2 + Y
							F = Z
							G = e + Y
							for {
								a--
								if a < 0 {
									a = base.StepsOut(m, a)
								}
								if F == 0 {
									q = o
									break
								}
								aa = *(*int32)(unsafe.Add(b, uint32(G)))
								if aa != 0 {
									m.StepsLeft = a - 1
									al = Fn601(m, aa)
									b = m.M
									a = m.StepsLeft
									ab = al + o
								} else {
									ab = o
								}
								o = ab
								F = F - 1
								G = G + 4
								continue
								break
							}
						} else {
							H = 8
							ac = int32(uint32(n) >> (uint(H) % 32))
							p = ac<<2 + H
							I = ac
							J = e + H
							for {
								a--
								if a < 0 {
									a = base.StepsOut(m, a)
								}
								if I == 0 {
									q = p
									break
								}
								ad = *(*int32)(unsafe.Add(b, uint32(J)))
								if ad != 0 {
									m.StepsLeft = a - 1
									am = Fn601(m, ad)
									b = m.M
									a = m.StepsLeft
									ae = am + p
								} else {
									ae = p
								}
								p = ae
								I = I - 1
								J = J + 4
								continue
								break
							}
						}
					}
					af = q + E + l
				} else {
					af = l
				}
				l = af
				C = C - 1
				D = D + 4
				continue
				break
			}
		}
	}
	m.StepsLeft = a
	return r + s
}
func Fn606(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, c, d, s, t, j, u, v, k, w, e, f, l, g, x, h int32
	var y, z, n, A, i, o, p, q, B, C int32
	_, _ = s, y
	r = m.G0
	c = r - 16
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	m.StepsLeft = b - 1
	d = Fn18585(m, l0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	s = Fn5047(m, c+8, d, 0)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if d != 0 {
		goto b
	}
c:
	v = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = d
	k = 0
	m.StepsLeft = b - 1
	Fn607(m, c+8, l1, k, k)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	e = Fn18585(m, l2)
	a = m.M
	b = m.StepsLeft
	f = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if f != 0 {
		goto d
	}
	h = e
e:
	m.StepsLeft = b - 1
	y = Fn5047(m, c+8, h, 0)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+8))
	A = *(*int32)(unsafe.Add(a, uint32(n)+12))
	i = h
	o = n
	p = A
f:
	if e != 0 {
		goto g
	}
h:
	q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	B = 0
	*(*uint8)(unsafe.Add(a, uint32(q+i)+16)) = uint8(B)
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = i
	C = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.G0 = c + 16
	m.StepsLeft = b
	return C
a:
	m.StepsLeft = b
	return 0
b:
	j = *(*int32)(unsafe.Add(a, uint32(c)+8))
	u = *(*int32)(unsafe.Add(a, uint32(j)+12))
	base.MemoryCopy(m, j+u+16, l0, d)
	goto c
d:
	l = *(*int32)(unsafe.Add(a, uint32(f)+12))
	g = l + e
	x = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(g) < uint32(x) {
		i = g
		o = f
		p = l
		goto f
	}
	h = g
	goto e
g:
	base.MemoryCopy(m, o+p+16, l2, e)
	goto h
}
func Fn640(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, e, f, g, j, k, l, h, n, o, d, p, i int32
	_ = k
	c = 0
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	e = int32(*(*uint8)(unsafe.Add(b, uint32(l1+c))))
	f = 255
	g = 0
	if base.B2i32(base.B2i32(uint32((e-97)&f) < 26)|base.B2i32(e == 95) == g)&base.B2i32(25 < uint32((e-65)&f)) == g {
		goto c
	}
	if c == 0 {
		goto d
	}
	h = *(*int32)(unsafe.Add(b, _consts[17]))
	if h != 0 {
		goto e
	}
f:
	m.StepsLeft = a - 1
	d = Fn5014(m, c&-8+24)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(d))) = 94489280513
	if c != 0 {
		goto g
	}
h:
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = 262
	*(*int32)(unsafe.Add(b, uint32(l0))) = d
	i = 0
	*(*uint8)(unsafe.Add(b, uint32(d+c+16))) = uint8(i)
	m.StepsLeft = a
	return i
c:
	c = c + 1
	goto b
d:
	j = *(*int32)(unsafe.Add(b, _consts[16]))
	m.StepsLeft = a - 1
	k = Fn507(m, j, 8533620, 0)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		m.StepsLeft = a
		return -1
	}
a:
	m.StepsLeft = a
	return 0
e:
	n = *(*int32)(unsafe.Add(b, _consts[18]))
	m.StepsLeft = a - 1
	m.T0[h].(func(*base.Module, int32, int32, int32, int32, int32, int32))(m, 1, 262, 0, l1, c, n)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto f
g:
	base.MemoryCopy(m, d+16, l1, c)
	goto h
}
func Fn727(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, c, f, g, u, n, v, o, j, w, p, h, x, k, l, q int32
	var r, d, i, y, z, s, e, A, B, C, D, E int32
	_, _ = B, D
	t = m.G0
	c = t - 32
	m.G0 = c
	m.StepsLeft = b - 1
	f = Fn18585(m, l3)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	g = Fn5014(m, f&-8+24)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(g))) = 94489280513
	n = g + 16
	if f != 0 {
		goto e
	}
f:
	v = 0
	*(*uint8)(unsafe.Add(a, uint32(f+n))) = uint8(v)
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 262
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = int32(*(*int8)(unsafe.Add(a, uint32(l1))))
	if 57 < j {
		goto b
	}
	if j <= 47 {
		goto g
	}
h:
	p = c + 28
	h = 0
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	k = base.B2i32(x == 45)
	l = int32(*(*int8)(unsafe.Add(a, uint32(l1+k))))
	if base.B2i32(l == 48)&base.B2i32(2 <= uint32(l2)) != 0 {
		e = h
		goto a
	}
	q = l2 - k
	r = 10
	if base.B2i32(r < q)|base.B2i32(q == r)&base.B2i32(51 <= l) != 0 {
		e = h
		goto a
	}
	d = l - 48
	i = k + 1
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = d
	if l2 == i {
		goto j
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l1+i))))
	s = (z - 48) & 255
	if 9 < uint32(s) {
		e = h
		goto a
	}
	d = d*10 + s
	i = i + 1
	goto i
c:
	m.StepsLeft = b
	return
e:
	base.MemoryCopy(m, n, l3, f)
	goto f
d:
	m.G0 = c + 32
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	D = Fn4579(m, o, l1, l2, c+8)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto c
	}
	goto d
g:
	if j != 45 {
		goto b
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if uint32((w-58)&255) < 246 {
		goto b
	}
	goto h
k:
	if e == 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.StepsLeft = b - 1
	B = Fn4588(m, o, A, c+8)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto c
	}
	goto d
a:
	goto k
j:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if y == 45 {
		goto l
	}
	if d < 0 {
		e = h
		goto a
	}
m:
	e = 1
	goto a
l:
	if d-1 < 0 {
		e = h
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = 0 - d
	goto m
}
func Fn728(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, c, f, t, l, u, n, i, v, o, g, w, j, k, p, q int32
	var d, h, x, y, r, e, z, A, B, C, D int32
	_, _ = A, C
	s = m.G0
	c = s - 32
	m.G0 = c
	m.StepsLeft = b - 1
	f = Fn5014(m, l4&-8+24)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = l4
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	l = f + 16
	if l4 != 0 {
		goto e
	}
f:
	u = 0
	*(*uint8)(unsafe.Add(a, uint32(l4+l))) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 262
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = f
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = int32(*(*int8)(unsafe.Add(a, uint32(l1))))
	if 57 < i {
		goto b
	}
	if i <= 47 {
		goto g
	}
h:
	o = c + 28
	g = 0
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	j = base.B2i32(w == 45)
	k = int32(*(*int8)(unsafe.Add(a, uint32(l1+j))))
	if base.B2i32(k == 48)&base.B2i32(2 <= uint32(l2)) != 0 {
		e = g
		goto a
	}
	p = l2 - j
	q = 10
	if base.B2i32(q < p)|base.B2i32(p == q)&base.B2i32(51 <= k) != 0 {
		e = g
		goto a
	}
	d = k - 48
	h = j + 1
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = d
	if l2 == h {
		goto j
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l1+h))))
	r = (y - 48) & 255
	if 9 < uint32(r) {
		e = g
		goto a
	}
	d = d*10 + r
	h = h + 1
	goto i
c:
	m.StepsLeft = b
	return
e:
	base.MemoryCopy(m, l, l3, l4)
	goto f
d:
	m.G0 = c + 32
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	C = Fn4579(m, n, l1, l2, c+8)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto c
	}
	goto d
g:
	if i != 45 {
		goto b
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if uint32((v-58)&255) < 246 {
		goto b
	}
	goto h
k:
	if e == 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.StepsLeft = b - 1
	A = Fn4588(m, n, z, c+8)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto c
	}
	goto d
a:
	goto k
j:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if x == 45 {
		goto l
	}
	if d < 0 {
		e = g
		goto a
	}
m:
	e = 1
	goto a
l:
	if d-1 < 0 {
		e = g
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = 0 - d
	goto m
}
func Fn892(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, d, c, i, j, e, g, k, r, l, s, t, n, u, v, w int32
	var o, h, x, p, q int32
	f = *(*int32)(unsafe.Add(b, uint32(l1)))
	d = f
a:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	i = 0
	if base.B2i32(c == i)|base.B2i32(c == l2&255) == i {
		goto b
	}
	if c == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	v = Fn5024(m, f, d-f)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto d
	}
	o = d - 1
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	h = o + 1
	x = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if x == l2&255 {
		o = h
		goto e
	}
	p = v
	q = h
f:
	*(*int32)(unsafe.Add(b, uint32(l1))) = q
	m.StepsLeft = a
	return p
b:
	j = d + 1
	if base.B2i32(c != 39)&base.B2i32(c != 34) != 0 {
		d = j
		goto a
	}
	e = j
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	g = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	k = 0
	if base.B2i32(g == k)|base.B2i32(c == g) != k {
		d = e + base.B2i32(g != 0)
		goto a
	}
	if g == 92 {
		goto h
	}
i:
	l = 1
j:
	e = l + e
	goto g
h:
	r = int32(*(*uint8)(unsafe.Add(b, uint32(e)+1)))
	if r == c {
		l = 2
		goto j
	}
	goto i
c:
	m.StepsLeft = a - 1
	s = Fn5023(m, f)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t == 0 {
		n = *(*int32)(unsafe.Add(b, uint32(l1)))
		m.StepsLeft = a - 1
		u = Fn18585(m, n)
		b = m.M
		a = m.StepsLeft
		p = s
		q = u + n
		goto f
	}
d:
	m.StepsLeft = a
	return 0
}
func Fn920(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, e, j, k, l, f, n, c, o, d, g, h, p, q, i int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	switch l2 {
	case 0:
		goto d
	case 1:
		goto e
	case 2:
		goto f
	default:
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(l3))) = o
	return -1
a:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	i = -1
	*(*int32)(unsafe.Add(a, uint32(l3))) = i
	return i
c:
	*(*int32)(unsafe.Add(a, uint32(l3))) = h
	p = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+64)))
	q = p & 65015
	*(*uint16)(unsafe.Add(a, uint32(l0)+64)) = uint16(q)
	return 0
b:
	g = l1 + d
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g
	h = g
	goto c
f:
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	c = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if 0 < l1 {
		d = c
		goto b
	}
	if uint32(c) < uint32(0-l1) {
		goto a
	}
	d = c
	goto b
d:
	if l1 < 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	h = l1
	goto c
e:
	if !(l1 < 0) {
		j = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+64)))
		k = j & 65015
		*(*uint16)(unsafe.Add(a, uint32(l0)+64)) = uint16(k)
		l = *(*int32)(unsafe.Add(a, uint32(b)+4))
		f = l + l1
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = f
		*(*int32)(unsafe.Add(a, uint32(l3))) = f
		return 0
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if uint32(e) < uint32(0-l1) {
		goto a
	}
	d = e
	goto b
}
func Fn932(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, d, e, n, o, p, h, c, q, i, r, j, s, t, u, k int32
	var v, w, x, l, y, z, A, B, C, D, E, F, G, H, I, J int32
	var f int32
	_, _, _ = w, z, F
	g = -1
	if l1 == 4 {
		f = g
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	if e == 0 {
		f = g
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	if n == 13187388 {
		goto c
	}
	if l2 == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	c = Fn3057(m, 0)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if c == 0 {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	u = *(*int32)(unsafe.Add(a, uint32(t)+4))
	k = *(*int32)(unsafe.Add(a, uint32(u)))
	v = *(*int32)(unsafe.Add(a, uint32(k)+12))
	m.StepsLeft = b - 1
	w = Fn3165(m, c, k+16, v)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	y = *(*int32)(unsafe.Add(a, uint32(l)+104))
	m.StepsLeft = b - 1
	z = Fn3154(m, l, 3)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = c
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = l0
	B = int32(*(*uint16)(unsafe.Add(a, uint32(c)+64)))
	C = B | 16
	*(*uint16)(unsafe.Add(a, uint32(c)+64)) = uint16(C)
	D = *(*int32)(unsafe.Add(a, uint32(c)+84))
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = D | 128
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	F = Fn3174(m, E, y, 0)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	I = Fn908(m, H, l1, l2, 1)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	f = I
b:
	m.StepsLeft = b
	return f
c:
	m.StepsLeft = b - 1
	o = Fn908(m, e, l1, l2, 0)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p == 0 {
		m.StepsLeft = b
		return o
	}
a:
	m.StepsLeft = b
	return 0
d:
	if l1|l2 != 0 {
		goto f
	}
	h = 0
g:
	m.StepsLeft = b
	return h
f:
	h = -1
	goto g
e:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if i != 0 {
		goto h
	}
	j = 0
i:
	m.StepsLeft = b - 1
	Fn3092(m, 0, j, 8, 2, 1, 17, 8901860, 0)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	m.StepsLeft = b
	return -1
h:
	r = *(*int32)(unsafe.Add(a, uint32(i)+16))
	j = r
	goto i
}
func Fn940(m *base.Module, l0 int32) int64 {
	a := m.StepsLeft
	b := m.M
	var n, y, z, A, d, o, p, B, q, r, s, c int64
	var t, aa, C, D, E, e, F, G, u, f, H, I, J, ab, K, g int32
	var ac, L, h, N, O, v, i, P, Q, R, ad, S, j, ae, T, k int32
	var U, V, w, l, W, X, Y, af, Z, ag, x int32
	n = 0
	y = 4294967296
	t = *(*int32)(unsafe.Add(b, uint32(l0)))
	aa = int32(*(*uint8)(unsafe.Add(b, uint32(t))))
	switch aa - 43 {
	case 0:
		z = y
		goto c
	default:
		D = t
		A = y
	case 2:
		goto d
	}
e:
	d = -9999999
	E = *(*int32)(unsafe.Add(b, uint32(l0)))
	e = 0
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	F = E + e
	G = int32(*(*uint8)(unsafe.Add(b, uint32(F))))
	if G != 48 {
		goto g
	}
	K = 1
	*(*int32)(unsafe.Add(b, uint32(l0))) = F + K
	e = e + K
	goto f
c:
	C = t + 1
	*(*int32)(unsafe.Add(b, uint32(l0))) = C
	D = C
	A = z
	goto e
d:
	z = -4294967296
	goto c
a:
	m.StepsLeft = a
	return c
h:
	if o == -9999999 {
		c = d
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)))
	ac = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if ac != 58 {
		x = g
		r = n
		s = n
		goto b
	}
	L = g + 1
	*(*int32)(unsafe.Add(b, uint32(l0))) = L
	h = 0
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	N = L + h
	O = int32(*(*uint8)(unsafe.Add(b, uint32(N))))
	if O != 48 {
		goto j
	}
	S = 1
	*(*int32)(unsafe.Add(b, uint32(l0))) = N + S
	h = h + S
	goto i
g:
	u = 0
	f = e
	H = G
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	I = (H - 48) & 255
	if uint32(I) <= 9 {
		goto l
	}
	if f != 0 {
		goto m
	}
	o = -9999999
n:
	goto h
l:
	J = f + (E + 1)
	*(*int32)(unsafe.Add(b, uint32(l0))) = J
	ab = int32(*(*uint8)(unsafe.Add(b, uint32(J))))
	u = u*10 + I
	f = f + 1
	H = ab
	goto k
m:
	o = base.I64_extend_i32_s(u)
	goto n
b:
	if x == D {
		c = d
		goto a
	}
	c = A * (r + o*4294963696 - s) >> 32
	goto a
o:
	if p == -9999999 {
		c = d
		goto a
	}
	B = p * 4294967236
	j = *(*int32)(unsafe.Add(b, uint32(l0)))
	ae = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if ae != 58 {
		x = j
		r = B
		s = n
		goto b
	}
	T = j + 1
	*(*int32)(unsafe.Add(b, uint32(l0))) = T
	k = 0
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	U = T + k
	V = int32(*(*uint8)(unsafe.Add(b, uint32(U))))
	if V != 48 {
		goto q
	}
	Z = 1
	*(*int32)(unsafe.Add(b, uint32(l0))) = U + Z
	k = k + Z
	goto p
j:
	v = 0
	i = h
	P = O
r:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	Q = (P - 48) & 255
	if uint32(Q) <= 9 {
		goto s
	}
	if i != 0 {
		goto t
	}
	p = -9999999
u:
	goto o
s:
	R = i + (g + 2)
	*(*int32)(unsafe.Add(b, uint32(l0))) = R
	ad = int32(*(*uint8)(unsafe.Add(b, uint32(R))))
	v = v*10 + Q
	i = i + 1
	P = ad
	goto r
t:
	p = base.I64_extend_i32_s(v)
	goto u
v:
	if q == -9999999 {
		c = d
		goto a
	}
	ag = *(*int32)(unsafe.Add(b, uint32(l0)))
	x = ag
	r = B
	s = q
	goto b
q:
	w = 0
	l = k
	W = V
w:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	X = (W - 48) & 255
	if uint32(X) <= 9 {
		goto x
	}
	if l != 0 {
		goto y
	}
	q = -9999999
z:
	goto v
x:
	Y = l + (j + 2)
	*(*int32)(unsafe.Add(b, uint32(l0))) = Y
	af = int32(*(*uint8)(unsafe.Add(b, uint32(Y))))
	w = w*10 + X
	l = l + 1
	W = af
	goto w
y:
	q = base.I64_extend_i32_s(w)
	goto z
}
func Fn1010(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, k, l, c, n, i, o, g, p, q, r, e, s, j, t, u int32
	var v, w int32
	var h, x, f int64
	d = *(*int32)(unsafe.Add(a, _consts[19]))
	if d == 0 {
		goto f
	}
	h = base.I64_extend_i32_u(l1)
	x = *(*int64)(unsafe.Add(a, uint32(d-16)))
	if h != x {
		f = h
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(d-8)))
	if k != l2 {
		f = h
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = l + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
d:
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	c = Fn1011(m, l0)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if 9223372035 < uint64(f) {
		goto g
	}
	if 999999999 < uint32(l2) {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l2
	*(*int64)(unsafe.Add(a, uint32(c))) = f
	i = 0
	o = (base.B2i32(l2 != i) | base.B2i32(f != 0)) & 0
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(o)
	g = i
e:
	if g != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	q = Fn1012(m, c)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == -1 {
		goto d
	}
	e = *(*int32)(unsafe.Add(a, _consts[19]))
	if e == 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	j = s - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	if j == 0 {
		goto j
	}
	u = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if u&-1008 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4665(m, e)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
b:
	w = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = w + 1
	*(*int32)(unsafe.Add(a, _consts[19])) = c + 16
	goto d
f:
	f = base.I64_extend_i32_u(l1)
	goto c
a:
	m.StepsLeft = b
	return
g:
	g = 10
	goto e
h:
	g = 11
	goto e
i:
	m.StepsLeft = b - 1
	Fn1007(m, g)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = b
	return
j:
	m.StepsLeft = b - 1
	Fn4404(m, e)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn1037(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var G, i, j, k, H, l, n, o, p, W, X, I, J, q, r, s int32
	var t, K, u, v, w, x, Y, Z, L, N, y, O, e, g, c, h int32
	var z, A, P, B, C, D, E, aa, ab, Q, R, F, S, T, U, d int32
	var ac, ad, f int32
	var V, ae, af float32
	G = 9445536
	i = 8760411
	m.StepsLeft = a - 1
	j = Fn18585(m, i)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	k = Fn18585(m, l0)
	b = m.M
	a = m.StepsLeft
	if i == l0 {
		goto g
	}
	if uint32(j) < uint32(k) {
		goto h
	}
	H = k
i:
	l = i
	n = l0
	o = H
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if o == 0 {
		goto k
	}
	p = 1
	W = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	X = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	I = int32(*(*uint8)(unsafe.Add(b, uint32(X)+uint32(_consts[20]))))
	J = int32(*(*uint8)(unsafe.Add(b, uint32(W)+uint32(_consts[20]))))
	if I == J {
		l = l + p
		n = n + p
		o = o - p
		goto j
	}
	q = I - J
b:
	if q == 0 {
		f = G
		goto a
	}
	r = 8443984
	m.StepsLeft = a - 1
	s = Fn18585(m, r)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	t = Fn18585(m, l0)
	b = m.M
	a = m.StepsLeft
	if r == l0 {
		goto l
	}
	if uint32(s) < uint32(t) {
		goto m
	}
	K = t
n:
	u = r
	v = l0
	w = K
o:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if w == 0 {
		goto p
	}
	x = 1
	Y = int32(*(*uint8)(unsafe.Add(b, uint32(v))))
	Z = int32(*(*uint8)(unsafe.Add(b, uint32(u))))
	L = int32(*(*uint8)(unsafe.Add(b, uint32(Z)+uint32(_consts[20]))))
	N = int32(*(*uint8)(unsafe.Add(b, uint32(Y)+uint32(_consts[20]))))
	if L == N {
		u = u + x
		v = v + x
		w = w - x
		goto o
	}
	y = L - N
c:
	if y == 0 {
		f = G
		goto a
	}
	V = base.F32_convert_i32_s(l1)
	O = 0
	e = O
	g = O
	c = 9425456
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	h = *(*int32)(unsafe.Add(b, uint32(c)))
	if h != 0 {
		goto r
	}
	if e != 0 {
		f = g
		goto a
	}
	d = 9445552
s:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ac = *(*int32)(unsafe.Add(b, uint32(d)))
	if ac == 0 {
		goto t
	}
	af = *(*float32)(unsafe.Add(b, uint32(d+8)))
	if base.F32_eq(V, af) != 0 {
		goto u
	}
d:
	d = d + 16
	goto s
e:
	m.StepsLeft = a
	return c
a:
	m.StepsLeft = a
	return f
g:
	q = 0
	goto b
h:
	H = j
	goto i
k:
	q = j - k
	goto b
l:
	y = 0
	goto c
m:
	K = s
	goto n
p:
	y = s - t
	goto c
r:
	m.StepsLeft = a - 1
	z = Fn18585(m, l0)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	A = Fn18585(m, h)
	b = m.M
	a = m.StepsLeft
	if l0 == h {
		goto v
	}
	if uint32(z) < uint32(A) {
		goto w
	}
	P = A
x:
	B = l0
	C = h
	D = P
y:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if D == 0 {
		goto z
	}
	E = 1
	aa = int32(*(*uint8)(unsafe.Add(b, uint32(C))))
	ab = int32(*(*uint8)(unsafe.Add(b, uint32(B))))
	Q = int32(*(*uint8)(unsafe.Add(b, uint32(ab)+uint32(_consts[20]))))
	R = int32(*(*uint8)(unsafe.Add(b, uint32(aa)+uint32(_consts[20]))))
	if Q == R {
		B = B + E
		C = C + E
		D = D - E
		goto y
	}
	F = Q - R
f:
	if F == 0 {
		goto A
	}
	T = e
	U = g
B:
	e = T
	g = U
	c = c + 16
	goto q
v:
	F = 0
	goto f
w:
	P = z
	goto x
z:
	F = z - A
	goto f
A:
	if base.B2i32(l1 == -1)&base.B2i32(e == 0) != 0 {
		goto e
	}
	ae = *(*float32)(unsafe.Add(b, uint32(c+8)))
	if base.F32_eq(ae, V) != 0 {
		goto e
	}
	if e != 0 {
		goto C
	}
	S = c
D:
	T = 1
	U = S
	goto B
C:
	S = g
	goto D
t:
	f = 0
	goto a
u:
	ad = *(*int32)(unsafe.Add(b, uint32(d+4)))
	if ad == l2 {
		f = d
		goto a
	}
	goto d
	goto d
}
func Fn1102(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, c, i, e, o, p, q, r, s, t, j, u, f, v, g, d int32
	var w, k, x, y, z, A, h, l, B, C, D int32
	n = m.G0
	c = n - 80
	m.G0 = c
	i = *(*int32)(unsafe.Add(a, _consts[21]))
	if i == 0 {
		goto d
	}
	e = i
e:
	m.StepsLeft = b - 1
	Fn1398(m)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = 8744291
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 8427777
	m.StepsLeft = b - 1
	Fn1401(m, 2, c - -64)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = 8877411
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 8575199
	m.StepsLeft = b - 1
	Fn1401(m, 2, c+48)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = r
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 8575531
	m.StepsLeft = b - 1
	Fn1401(m, 2, c+32)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 8655444
	t = *(*int32)(unsafe.Add(a, _consts[22]))
	if t != 0 {
		goto f
	}
	j = 8603760
g:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = j
	m.StepsLeft = b - 1
	Fn1401(m, 2, c+16)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, _consts[23]))
	if f != 0 {
		goto h
	}
i:
	g = *(*int32)(unsafe.Add(a, _consts[24]))
	if g == 0 {
		goto j
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if A != 0 {
		h = g
		goto c
	}
b:
	h = 8828718
c:
	l = h
k:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(c))) = 8667777
	m.StepsLeft = b - 1
	Fn1401(m, 2, c)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn1400(m)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn1454(m, l0)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	m.G0 = c + 80
	m.StepsLeft = b
	return
d:
	e = 9423492
	goto e
a:
	m.StepsLeft = b
	return
f:
	j = 8603294
	goto g
h:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if v != 0 {
		h = f
		goto c
	}
	goto i
j:
	m.StepsLeft = b - 1
	d = Fn4536(m, 13601900, 8667763, 14)
	a = m.M
	b = m.StepsLeft
	if d == 0 {
		goto b
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if w != 6 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	x = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if x == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	y = Fn946(m, k+16, e)
	a = m.M
	b = m.StepsLeft
	if y == 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	l = z + 16
	goto k
}
func Fn1169(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, E, d, s, F, t, G, u, e, c, H, I, f, J, v, w int32
	var j, k, x, y, K, L, z, g, A, h, B, N, l, C, O, n int32
	var o, p, q, r, P, Q, D, R, S int32
	i = 0
	E = m.G0
	d = E - 16
	m.G0 = d
	s = 1
	F = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if F != s {
		goto e
	}
	e = l0 + 48
	c = *(*int32)(unsafe.Add(b, _consts[25]))
	H = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if H == 8 {
		goto f
	}
	l = c
g:
	C = 1
	if l == 0 {
		goto h
	}
	O = *(*int32)(unsafe.Add(b, uint32(l)+4))
	n = C
	o = 3
	p = e
	q = O + 16
	r = 0
d:
	m.StepsLeft = a - 1
	Fn673(m, o, n, q, r, p)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
i:
	m.G0 = d + 16
	m.StepsLeft = a
	return
b:
	Q = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	m.StepsLeft = a - 1
	D = Fn1071(m, Q)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = 776
	*(*int32)(unsafe.Add(b, uint32(d))) = D
	m.StepsLeft = a - 1
	Fn1168(m, d, e)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 776
	*(*int32)(unsafe.Add(b, uint32(l1))) = D
	goto i
e:
	t = 1
	m.StepsLeft = a - 1
	Fn672(m, t, t)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G == 0 {
		u = 0
		n = u
		o = s
		p = i
		q = i
		r = u
		goto d
	}
a:
	m.StepsLeft = a
	return
f:
	if c == 0 {
		goto b
	}
	I = *(*int32)(unsafe.Add(b, uint32(e)))
	f = *(*int32)(unsafe.Add(b, uint32(I)+16))
	if f == c {
		goto b
	}
	J = int32(*(*uint8)(unsafe.Add(b, uint32(c)+16)))
	if J&1 != 0 {
		goto j
	}
	z = f
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	g = *(*int32)(unsafe.Add(b, uint32(z)+8))
	A = base.B2i32(g == c)
	if g == c {
		h = A
		goto c
	}
	if g != 0 {
		z = g
		goto k
	}
	h = A
c:
	B = h
l:
	if B != 0 {
		goto b
	}
	N = *(*int32)(unsafe.Add(b, _consts[25]))
	l = N
	goto g
j:
	v = *(*int32)(unsafe.Add(b, uint32(f)+272))
	if v == 0 {
		goto m
	}
	w = v + 1
	j = 0
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	k = w - 1
	x = 0
	y = base.B2i32(k != x)
	if k == x {
		h = y
		goto c
	}
	K = *(*int32)(unsafe.Add(b, uint32(f)+288))
	L = *(*int32)(unsafe.Add(b, uint32(K+j)))
	if L != c {
		w = k
		j = j + 4
		goto n
	}
	h = y
	goto c
m:
	B = 0
	goto l
h:
	n = C
	o = 9
	p = e
	q = i
	r = 18
	goto d
}
func Fn1178(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, E, d, s, F, t, G, u, e, c, H, I, f, J, v, w int32
	var j, k, x, y, K, L, z, g, A, h, B, N, l, C, O, n int32
	var o, p, q, r, P, Q, D, R, S int32
	i = 0
	E = m.G0
	d = E - 16
	m.G0 = d
	s = 1
	F = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if F != s {
		goto e
	}
	e = l0 + 48
	c = *(*int32)(unsafe.Add(b, _consts[26]))
	H = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if H == 8 {
		goto f
	}
	l = c
g:
	C = 1
	if l == 0 {
		goto h
	}
	O = *(*int32)(unsafe.Add(b, uint32(l)+4))
	n = C
	o = 3
	p = e
	q = O + 16
	r = 0
d:
	m.StepsLeft = a - 1
	Fn673(m, o, n, q, r, p)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
i:
	m.G0 = d + 16
	m.StepsLeft = a
	return
b:
	Q = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	m.StepsLeft = a - 1
	D = Fn1071(m, Q)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = 776
	*(*int32)(unsafe.Add(b, uint32(d))) = D
	m.StepsLeft = a - 1
	Fn1177(m, d, e)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 776
	*(*int32)(unsafe.Add(b, uint32(l1))) = D
	goto i
e:
	t = 1
	m.StepsLeft = a - 1
	Fn672(m, t, t)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G == 0 {
		u = 0
		n = u
		o = s
		p = i
		q = i
		r = u
		goto d
	}
a:
	m.StepsLeft = a
	return
f:
	if c == 0 {
		goto b
	}
	I = *(*int32)(unsafe.Add(b, uint32(e)))
	f = *(*int32)(unsafe.Add(b, uint32(I)+16))
	if f == c {
		goto b
	}
	J = int32(*(*uint8)(unsafe.Add(b, uint32(c)+16)))
	if J&1 != 0 {
		goto j
	}
	z = f
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	g = *(*int32)(unsafe.Add(b, uint32(z)+8))
	A = base.B2i32(g == c)
	if g == c {
		h = A
		goto c
	}
	if g != 0 {
		z = g
		goto k
	}
	h = A
c:
	B = h
l:
	if B != 0 {
		goto b
	}
	N = *(*int32)(unsafe.Add(b, _consts[26]))
	l = N
	goto g
j:
	v = *(*int32)(unsafe.Add(b, uint32(f)+272))
	if v == 0 {
		goto m
	}
	w = v + 1
	j = 0
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	k = w - 1
	x = 0
	y = base.B2i32(k != x)
	if k == x {
		h = y
		goto c
	}
	K = *(*int32)(unsafe.Add(b, uint32(f)+288))
	L = *(*int32)(unsafe.Add(b, uint32(K+j)))
	if L != c {
		w = k
		j = j + 4
		goto n
	}
	h = y
	goto c
m:
	B = 0
	goto l
h:
	n = C
	o = 9
	p = e
	q = i
	r = 18
	goto d
}
func Fn1199(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, s, c, k, t, l, u, d, v, n, o, w, p, e, q, x int32
	var y, g, h, i, j, z, r, A, B, C, D, E, F, G, H, I int32
	_ = F
	f = 0
	s = m.G0
	c = s - 16
	m.G0 = c
	k = 1
	t = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if t != k {
		goto e
	}
	d = l0 + 48
	v = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if v != 6 {
		goto f
	}
	p = *(*int32)(unsafe.Add(b, uint32(d)))
	if p != 0 {
		e = p
		goto c
	}
	r = 0
g:
	A = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	m.StepsLeft = a - 1
	B = Fn1198(m, A-24, r, c+12)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B != 0 {
		goto d
	}
	D = *(*int32)(unsafe.Add(b, uint32(c)+12))
	*(*int32)(unsafe.Add(b, uint32(c))) = D
	E = *(*int32)(unsafe.Add(b, _consts[27]))
	m.StepsLeft = a - 1
	F = Fn528(m, E, 0, 8514633, c)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	Fn4966(m, H)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
d:
	m.G0 = c + 16
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	Fn673(m, g, i, 0, j, h)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto d
e:
	l = 1
	m.StepsLeft = a - 1
	Fn672(m, l, l)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u == 0 {
		g = k
		h = f
		i = f
		j = f
		goto b
	}
a:
	m.StepsLeft = a
	return
c:
	q = 16
	x = *(*int32)(unsafe.Add(b, uint32(e)+12))
	m.StepsLeft = a - 1
	y = Fn18585(m, e+q)
	b = m.M
	a = m.StepsLeft
	if x == y {
		r = e
		goto g
	}
	g = 9
	h = d
	i = 1
	j = q
	goto b
f:
	n = 1
	m.StepsLeft = a - 1
	o = Fn690(m, d, n)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if o != 0 {
		e = o
		goto c
	}
	g = 9
	h = d
	i = n
	j = 16
	goto b
}
func Fn1279(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var a, h, i, e, f, j, k, l, c, d, n, o, p, q, g int32
	a = l2
	switch l1 {
	case 0:
		goto b
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13:
		goto a
	default:
		g = 0
	}
c:
	return g
a:
	*(*uint8)(unsafe.Add(b, uint32(l0))) = uint8(a)
	g = 1
	goto c
b:
	if uint32(a) <= 127 {
		goto a
	}
	if uint32(a) <= 2047 {
		goto d
	}
	if uint32(a) <= 65535 {
		goto e
	}
	c = 63
	d = 128
	n = a&c | d
	*(*uint8)(unsafe.Add(b, uint32(l0)+3)) = uint8(n)
	o = int32(uint32(a)>>18) | 240
	*(*uint8)(unsafe.Add(b, uint32(l0))) = uint8(o)
	p = int32(uint32(a)>>6)&c | d
	*(*uint8)(unsafe.Add(b, uint32(l0)+2)) = uint8(p)
	q = int32(uint32(a)>>12)&c | d
	*(*uint8)(unsafe.Add(b, uint32(l0)+1)) = uint8(q)
	return 4
d:
	h = a&63 | 128
	*(*uint8)(unsafe.Add(b, uint32(l0)+1)) = uint8(h)
	i = int32(uint32(a)>>6) | 192
	*(*uint8)(unsafe.Add(b, uint32(l0))) = uint8(i)
	return 2
e:
	e = 63
	f = 128
	j = a&e | f
	*(*uint8)(unsafe.Add(b, uint32(l0)+2)) = uint8(j)
	k = int32(uint32(a)>>12) | 224
	*(*uint8)(unsafe.Add(b, uint32(l0))) = uint8(k)
	l = int32(uint32(a)>>6)&e | f
	*(*uint8)(unsafe.Add(b, uint32(l0)+1)) = uint8(l)
	return 3
}
func Fn1435(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var c, h, l, n, d, i, e, g, o, f, j, k, p int32
	if l0 == 0 {
		goto c
	}
	c = l0
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	h = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if h != 58 {
		goto e
	}
	l = int32(*(*uint8)(unsafe.Add(b, uint32(c)+1)))
	if l != 47 {
		goto a
	}
	n = int32(*(*uint8)(unsafe.Add(b, uint32(c)+2)))
	if n != 47 {
		goto a
	}
	d = c + 3
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	i = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if i == 0 {
		goto b
	}
	if i == 64 {
		goto g
	}
	d = d + 1
	goto f
c:
	m.StepsLeft = a
	return 8993003
a:
	c = c + 1
	goto d
b:
	m.StepsLeft = a
	return l0
e:
	if h == 0 {
		goto b
	}
	goto a
g:
	e = 3
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	g = c + e
	if base.B2i32(uint32(g) < uint32(d))&base.B2i32(uint32(e-3) <= 2) != 0 {
		goto i
	}
	f = 0
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	j = f + g
	k = int32(*(*uint8)(unsafe.Add(b, uint32(f+d))))
	if k != 0 {
		goto k
	}
	p = 0
	*(*uint8)(unsafe.Add(b, uint32(j))) = uint8(p)
	goto b
i:
	o = 46
	*(*uint8)(unsafe.Add(b, uint32(g))) = uint8(o)
	e = e + 1
	goto h
k:
	*(*uint8)(unsafe.Add(b, uint32(j))) = uint8(k)
	f = f + 1
	goto j
}
func Fn1455(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, u, v, c, w, h, i, x, d, y, j, k, l, n, o, z int32
	var p, q, A, r, s, t, e, f, B, C int32
	_ = B
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if g != 0 {
		goto f
	}
	if l1 != 1 {
		goto b
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+38)))
	if v != 1 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if c == 0 {
		goto c
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if w == 0 {
		goto c
	}
	h = c + 16
	i = *(*int32)(unsafe.Add(a, uint32(c)+12))
	x = *(*int32)(unsafe.Add(a, _consts[28]))
	if x == 0 {
		p = h
		q = i
		goto d
	}
	e = h
	f = i
a:
	m.StepsLeft = b - 1
	B = Fn1311(m, e, f)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto e
	}
	m.StepsLeft = b
	return
f:
	m.StepsLeft = b - 1
	m.T0[g].(func(*base.Module, int32, int32))(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u == 0 {
		m.StepsLeft = b
		return
	}
e:
	m.StepsLeft = b
	return
c:
	r = *(*int32)(unsafe.Add(a, _consts[28]))
	if r != 0 {
		goto g
	}
	s = 15
h:
	if r != 0 {
		goto i
	}
	t = 8836360
j:
	e = t
	f = s
	goto a
d:
	m.StepsLeft = b - 1
	Fn636(m, p, q)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto e
	}
	m.StepsLeft = b
	return
b:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if d != 0 {
		goto k
	}
l:
	j = *(*int32)(unsafe.Add(a, _consts[28]))
	if j != 0 {
		goto m
	}
	k = 15
n:
	if j != 0 {
		goto o
	}
	l = 8836360
p:
	e = l
	f = k
	goto a
q:
	n = d + 16
	o = *(*int32)(unsafe.Add(a, uint32(d)+12))
	z = *(*int32)(unsafe.Add(a, _consts[28]))
	if z != 0 {
		e = n
		f = o
		goto a
	}
	p = n
	q = o
	goto d
k:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if y != 0 {
		goto q
	}
	goto l
m:
	k = 8
	goto n
o:
	l = 8642687
	goto p
g:
	s = 8
	goto h
i:
	t = 8642687
	goto j
}
func Fn1528(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, c, l, n, g, o, p, q, r, s, h, d, t, i, j, f int32
	var u int32
	var v, e, w int64
	k = m.G0
	c = k - 16
	m.G0 = c
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if l != 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	o = *(*int32)(unsafe.Add(a, uint32(g-4)))
	p = *(*int32)(unsafe.Add(a, uint32(g-8)))
	q = *(*int32)(unsafe.Add(a, uint32(p)+4))
	m.StepsLeft = b - 1
	m.T0[q].(func(*base.Module, int32, int32))(m, c, o)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, _consts[29]))
	if s != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	d = Fn5014(m, h&-8+24)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	i = *(*int32)(unsafe.Add(a, uint32(c)+8))
	v = *(*int64)(unsafe.Add(a, uint32(c)))
	j = d + 16
	f = j
	e = 0
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if e == base.I64_extend_i32_u(i)<<3 {
		goto e
	}
	w = int64(uint64(v) >> (uint(e&4294967288) % 64))
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(w)
	f = f + 1
	e = e + 8
	goto d
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	Fn671(m)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		goto a
	}
b:
	m.StepsLeft = b
	return
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	u = 0
	*(*uint8)(unsafe.Add(a, uint32(i+j))) = uint8(u)
	goto a
	goto a
}
func Fn1556(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, w, c, x, o, y, z, A, B, C, p, q, g, r, h, i int32
	var j, D, E, s, F, t int32
	var e, f, k, l, n, G, u, v int64
	d = 0
	e = 0
	w = m.G0
	c = w - 16
	m.G0 = c
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(o)+16))
	m.StepsLeft = b - 1
	Fn3240(m, x, o, y, c, d, d, d, d)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, _consts[29]))
	if A != 0 {
		goto b
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if B == 10 {
		goto c
	}
	p = c
d:
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	g = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if g != 0 {
		goto e
	}
	D = *(*int32)(unsafe.Add(a, _consts[30]))
	m.StepsLeft = b - 1
	Fn4505(m, D, 8625437, 0)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	s = 8
	u = e
f:
	m.StepsLeft = b - 1
	Fn4682(m, c)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	t = s
	v = u
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = t
	*(*int64)(unsafe.Add(a, uint32(l0))) = v
	m.G0 = c + 16
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
b:
	t = 8
	v = e
	goto g
c:
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	p = C + 8
	goto d
e:
	r = 8
	if uint32(r) <= uint32(g) {
		goto h
	}
	h = g
i:
	j = q + 16
	k = e
	n = e
	i = j
	f = k
	l = n
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if f == base.I64_extend_i32_u(h)<<3 {
		s = h
		u = l
		goto f
	}
	G = int64(*(*uint8)(unsafe.Add(a, uint32(i))))
	j = i + 1
	k = f + 8
	n = G<<(uint(f)%64) + l
	i = j
	f = k
	l = n
	goto j
h:
	h = r
	goto i
}
func Fn1730(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, k, s, l, t, n, o, p, q, u, v, c, w, d, x, r int32
	var y, z, A, B, C, e, D, E, F, g, h, i, j, G int32
	f = 0
	k = 1
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if s != k {
		goto d
	}
	n = l0 + 48
	o = 1
	p = 6
	q = 9
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if u == 10 {
		goto e
	}
	c = n
f:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if w != 7 {
		g = c
		h = q
		i = o
		j = p
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	if 2 <= uint32(x) {
		goto g
	}
h:
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	e = C
i:
	D = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if uint32(D) <= 1 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn4625(m, e, l2, 0)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	Fn673(m, h, i, 0, j, g)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	m.StepsLeft = b
	return
d:
	l = 1
	m.StepsLeft = b - 1
	Fn672(m, l, l)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t == 0 {
		g = f
		h = k
		i = f
		j = f
		goto b
	}
a:
	m.StepsLeft = b
	return
e:
	v = *(*int32)(unsafe.Add(a, uint32(n)))
	c = v + 8
	goto f
g:
	m.StepsLeft = b - 1
	r = Fn4568(m, d)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	z = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if z&64 != 0 {
		e = r
		goto i
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = A - 1
	B = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if B != 7 {
		g = c
		h = q
		i = o
		j = p
		goto b
	}
	goto h
j:
	m.StepsLeft = b - 1
	Fn4623(m, e, 152, l2, 0)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn1876(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var q, c, i, j, k, r, l, n, o, s, d, t, u, p, v, w int32
	var e, f, g, h, x, y, z, A, B int32
	var C int64
	_ = A
	q = m.G0
	c = q - 32
	m.G0 = c
	i = 1
	*(*int32)(unsafe.Add(b, uint32(c)+28)) = i
	j = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if uint32(j-3) <= 4294967293 {
		goto d
	}
	n = l0 + 48
	o = 9
	s = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if s != 7 {
		e = i
		f = n
		g = o
		h = 6
		goto c
	}
	if j == 1 {
		goto b
	}
	d = l0 - -64
	t = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	if t == 4 {
		goto e
	}
	p = 2
	m.StepsLeft = a - 1
	v = Fn697(m, d, c+28, p)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v != 0 {
		goto b
	}
	e = p
	f = d
	g = o
	h = 0
c:
	m.StepsLeft = a - 1
	Fn673(m, g, e, 0, h, f)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
f:
	m.G0 = c + 32
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	Fn1807(m, c+20)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(b, uint32(c)+20))
	*(*int64)(unsafe.Add(b, uint32(c)+8)) = C
	z = *(*int32)(unsafe.Add(b, uint32(c)+28))
	m.StepsLeft = a - 1
	A = Fn1875(m, c+8, n, z, l1)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto f
d:
	k = 1
	m.StepsLeft = a - 1
	Fn672(m, k, 2)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r == 0 {
		l = 0
		e = l
		f = 0
		g = k
		h = l
		goto c
	}
a:
	m.StepsLeft = a
	return
e:
	u = *(*int32)(unsafe.Add(b, uint32(d)))
	*(*int32)(unsafe.Add(b, uint32(c)+28)) = u
	goto b
}
func Fn2015(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, t, f, u, g, h, v, w, c, x, y, z, A, i, j, k int32
	var l, n, o, p, B, C, q, D, r, E, F, s, G, d, H int32
	e = 1
	t = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if t != e {
		goto c
	}
	h = l0 + 48
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if v == 9 {
		goto d
	}
e:
	i = *(*int32)(unsafe.Add(a, _consts[29]))
	if i != 0 {
		goto f
	}
	j = 9
g:
	if i != 0 {
		goto h
	}
	k = 14
i:
	l = h
	n = j
	o = k
	p = 1
j:
	m.StepsLeft = b - 1
	Fn673(m, n, p, 0, o, l)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	m.StepsLeft = b
	return
b:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	q = C - 4
	D = *(*int32)(unsafe.Add(a, uint32(q)))
	if D != 0 {
		goto k
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	s = Fn4987(m)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(F)+88))
	*(*int32)(unsafe.Add(a, uint32(s))) = d
	*(*int32)(unsafe.Add(a, uint32(q))) = s
	H = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = H + 1
	m.StepsLeft = b
	return
c:
	f = 1
	m.StepsLeft = b - 1
	Fn672(m, f, f)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u == 0 {
		g = 0
		l = g
		n = e
		o = 0
		p = g
		goto j
	}
a:
	m.StepsLeft = b
	return
d:
	w = *(*int32)(unsafe.Add(a, _consts[31]))
	c = *(*int32)(unsafe.Add(a, uint32(h)))
	x = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if w == x {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, _consts[32]))
	z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if y == z {
		goto b
	}
	m.StepsLeft = b - 1
	Fn679(m, 1, 8701848, 0)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto e
f:
	j = 1
	goto g
h:
	k = 0
	goto i
k:
	r = 0
	m.StepsLeft = b - 1
	Fn4505(m, r, 8727516, r)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	m.StepsLeft = b
	return
}
func Fn2041(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, j, k, f, l, n, o, c, p, q, r, s, g, h, t, u int32
	var v, d, w, i, x int32
	e = 13690504
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[1])) = j
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0-31))))
	if k != 0 {
		goto a
	}
b:
	g = *(*int32)(unsafe.Add(a, uint32(l0-56)))
	if g != 0 {
		goto c
	}
d:
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = i
	x = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(l2))) = (x - i) >> 4
	m.StepsLeft = b
	return 0
a:
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	l = *(*int32)(unsafe.Add(a, _consts[2]))
	if f == l {
		goto e
	}
	c = f
f:
	p = *(*int32)(unsafe.Add(a, uint32(l0-36)))
	q = *(*int32)(unsafe.Add(a, uint32(l0-40)))
	r = *(*int32)(unsafe.Add(a, uint32(l0-32)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(c))) = q
	s = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = s + 16
	goto b
e:
	m.StepsLeft = b - 1
	Fn4678(m, e)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		o = *(*int32)(unsafe.Add(a, _consts[1]))
		c = o
		goto f
	}
g:
	m.StepsLeft = b
	return 0
c:
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	t = *(*int32)(unsafe.Add(a, _consts[2]))
	if h == t {
		goto h
	}
	d = h
i:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(d))) = g + 8
	w = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = w + 16
	goto d
h:
	m.StepsLeft = b - 1
	Fn4678(m, e)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto g
	}
	v = *(*int32)(unsafe.Add(a, _consts[1]))
	d = v
	goto i
}
func Fn2146(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, n, o, i, p, c, q, r, s, t, u, v, w, x, y, z int32
	var A, e, B, C, D, E, f, j, d, g, F, G, H, I, J, K int32
	var k, l, L, N int32
	_, _, _, _ = r, t, H, J
	h = 0
	m.StepsLeft = a - 1
	n = Fn3167(m, l0)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n&255 != 81 {
		goto c
	}
	m.StepsLeft = a - 1
	c = Fn5022(m, 1, 24)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	r = Fn2150(m, l0)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	t = Fn2150(m, l0)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	v = Fn2147(m, l0)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = v
	m.StepsLeft = a - 1
	x = Fn2147(m, l0)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = x
	m.StepsLeft = a - 1
	z = Fn3174(m, l0, 24, 1)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	e = Fn2150(m, l0)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = e
	if e == 0 {
		goto d
	}
	f = e
e:
	if 256 < uint32(f) {
		goto b
	}
	j = f
	d = h
	g = h
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(g) < uint32(j) {
		goto g
	}
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = d
	m.StepsLeft = a
	return c
a:
	m.StepsLeft = a
	return 0
c:
	i = 0
	m.StepsLeft = a - 1
	Fn18325(m, i, 2, 8915305, i)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a - 1
	Fn4966(m, c)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a - 1
	C = Fn3163(m, l0)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C != 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(b, uint32(c)+20))
	f = E
	goto e
g:
	m.StepsLeft = a - 1
	F = Fn3167(m, l0)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	H = Fn3167(m, l0)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	J = Fn3167(m, l0)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	k = F + 1
	if k < d {
		goto h
	}
	l = k
i:
	L = *(*int32)(unsafe.Add(b, uint32(c)+20))
	j = L
	d = l
	g = g + 1
	goto f
h:
	l = d
	goto i
}
func Fn2170(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, h, v, i, c, j, k, w, d, x, y, z, A, B, l int32
	var n, o, p, q, r, s, C, e, t, D, u, E, F int32
	_ = E
	f = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if 2 <= uint32(f) {
		goto f
	}
	c = 0
	if f == c {
		e = c
		goto b
	}
	j = l0 + 48
	k = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if k != 9 {
		goto g
	}
	w = *(*int32)(unsafe.Add(b, _consts[31]))
	d = *(*int32)(unsafe.Add(b, uint32(j)))
	x = *(*int32)(unsafe.Add(b, uint32(d)+12))
	if w != x {
		goto h
	}
i:
	A = *(*int32)(unsafe.Add(b, uint32(d)+16))
	e = A
b:
	m.StepsLeft = a - 1
	t = Fn2167(m, e)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if t == 0 {
		goto c
	}
	u = 0
	m.StepsLeft = a - 1
	E = Fn3174(m, t, u, u)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
c:
	m.StepsLeft = a
	return
d:
	m.StepsLeft = a - 1
	Fn673(m, p, s, 0, q, r)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto c
f:
	g = 1
	h = 0
	m.StepsLeft = a - 1
	Fn672(m, h, g)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v == 0 {
		i = 0
		p = g
		q = h
		r = i
		s = i
		goto d
	}
a:
	m.StepsLeft = a
	return
e:
	l = *(*int32)(unsafe.Add(b, _consts[29]))
	if l != 0 {
		goto j
	}
	n = 9
k:
	if l != 0 {
		goto l
	}
	o = 15
m:
	p = n
	q = o
	r = j
	s = 1
	goto d
g:
	if k != 1 {
		goto e
	}
	e = c
	goto b
n:
	m.StepsLeft = a - 1
	Fn679(m, 1, 8701848, 0)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto e
h:
	y = *(*int32)(unsafe.Add(b, _consts[32]))
	z = *(*int32)(unsafe.Add(b, uint32(d)+12))
	if y != z {
		goto n
	}
	goto i
j:
	n = 1
	goto k
l:
	o = 0
	goto m
}
func Fn2199(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, d, g, k, c, l, e, n, o, p, q, r, s, h, t, u int32
	var i, v, w, x, f, y int32
	var z int64
	j = m.G0
	d = j - 16
	m.G0 = d
	g = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = g | 128
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	c = Fn4990(m)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 51539607552
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	e = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+28)) = uint8(e)
	z = *(*int64)(unsafe.Add(a, _consts[33]))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = z
	n = *(*int32)(unsafe.Add(a, _consts[34]))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = n
	o = *(*int32)(unsafe.Add(a, uint32(k)+8))
	m.StepsLeft = b - 1
	p = Fn3242(m, o, c, d, e, e)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if r&64 != 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	h = s - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	if h != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4966(m, c)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
b:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = u&-129 | g&128
	i = -1
	if p != 0 {
		f = i
		goto c
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if v == 0 {
		f = i
		goto c
	}
	m.StepsLeft = b - 1
	w = Fn4721(m, d)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	f = w - 1
c:
	m.StepsLeft = b - 1
	Fn4682(m, d)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y == 0 {
		m.G0 = d + 16
		m.StepsLeft = b
		return f
	}
a:
	m.StepsLeft = b
	return 0
}
func Fn2245(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, i, j, k, l int64
	var n, o, p, d, q, r, s, t, u, v, c, w, e, f int32
	g = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = g
	h = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = h
	n = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if n != 0 {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
	if t != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	k = *(*int64)(unsafe.Add(a, uint32(l1)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = k
a:
	l = *(*int64)(unsafe.Add(a, uint32(l1)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = l
	f = 1
e:
	m.StepsLeft = b
	return f
c:
	o = 9638752
	p = *(*int32)(unsafe.Add(a, _consts[35]))
	m.StepsLeft = b - 1
	d = m.T0[p].(func(*base.Module, int32, int32) int32)(m, o, 4)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = d
	if d == 0 {
		goto f
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(d))) = s
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = 0
	goto a
b:
	m.StepsLeft = b
	return 0
f:
	m.StepsLeft = b
	return 0
d:
	u = 9638752
	v = *(*int32)(unsafe.Add(a, _consts[35]))
	m.StepsLeft = b - 1
	c = m.T0[v].(func(*base.Module, int32, int32) int32)(m, u, 16)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = c
	if c == 0 {
		f = 0
		goto e
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	i = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = i
	j = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(c))) = j
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = 0
	goto a
}
func Fn2265(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, t, g, h, u, v, w, x, y, i, l, z, A, B, k, n int32
	var d, c, C, D, E, o, f, F, p, G, H, I, J, q, K, r int32
	var L, N, s, e int32
	j = 0
	t = m.G0
	g = t - 16
	m.G0 = g
	if base.B2i32(l0 == j)|base.B2i32(base.B2i32(l1 == j) == base.B2i32(l2 != j)) != 0 {
		e = 2
		goto a
	}
	h = 0
	u = *(*int32)(unsafe.Add(a, _consts[35]))
	if u == h {
		i = h
		goto c
	}
	v = *(*int32)(unsafe.Add(a, _consts[36]))
	if v == 0 {
		i = h
		goto c
	}
	w = *(*int32)(unsafe.Add(a, _consts[37]))
	if w == 0 {
		i = h
		goto c
	}
	x = *(*int32)(unsafe.Add(a, _consts[38]))
	if x == 0 {
		i = h
		goto c
	}
	y = *(*int32)(unsafe.Add(a, _consts[39]))
	i = base.B2i32(y != 0)
c:
	if i != 1 {
		goto i
	}
	if l1 == 0 {
		goto e
	}
	if l0 == 0 {
		goto j
	}
	l = 1
	z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if z != 0 {
		k = l
		goto f
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if A != 0 {
		k = l
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	k = base.B2i32(B != 0)
f:
	n = k
k:
	if n == 0 {
		goto l
	}
	d = 0
	if base.B2i32(l1 == d)|base.B2i32(l2 == d) != 0 {
		f = d
		goto b
	}
	c = l1
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(l2) <= uint32(c) {
		goto n
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	switch C - 33 {
	case 0, 3, 5, 6, 7, 8, 9, 10, 11, 12, 13, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 28, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 62, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 93:
		o = c
		goto g
	default:
		f = d
	case 4:
		goto o
	}
b:
	if f != 0 {
		goto e
	}
	e = 1
a:
	m.G0 = g + 16
	m.StepsLeft = b
	return e
i:
	e = 10
	goto a
e:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if F != 1 {
		goto h
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	G = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if p == G {
		goto h
	}
	H = *(*int32)(unsafe.Add(a, _consts[39]))
	m.StepsLeft = b - 1
	m.T0[H].(func(*base.Module, int32, int32))(m, 9638752, p)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto d
	}
h:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 0
	if l1 == 0 {
		goto p
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if J == 0 {
		goto q
	}
r:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = l1
	r = 8
	m.StepsLeft = b - 1
	L = Fn2238(m, l0+r, g+r)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto d
	}
	if L != 0 {
		goto s
	}
	s = 3
t:
	e = s
	goto a
j:
	n = 0
	goto k
l:
	e = 12
	goto a
n:
	f = 1
	goto b
g:
	c = o + 1
	goto m
o:
	if l2-c < 3 {
		f = d
		goto b
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	switch D - 48 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 17, 18, 19, 20, 21, 22, 49, 50, 51, 52, 53, 54:
	default:
		f = d
		goto b
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	switch E - 48 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 17, 18, 19, 20, 21, 22, 49, 50, 51, 52, 53, 54:
		o = c + 2
		goto g
	default:
		f = d
		goto b
	}
d:
	m.StepsLeft = b
	return 0
p:
	e = 0
	goto a
q:
	m.StepsLeft = b - 1
	q = Fn2261(m, l0)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto d
	}
	if q != 0 {
		e = q
		goto a
	}
	goto r
s:
	s = 0
	goto t
}
func Fn2270(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var K, aj, o, h, p, c, ak, L, N, q, al, O, r, am, s, t int32
	var an, P, ao, i, ap, d, aq, ar, as, at, au, av, aw, ax, u, ay int32
	var Q, R, az, S, v, aA, T, U, w, aB, x, y, aC, V, aD, j int32
	var aE, e, aF, W, aG, aH, aI, aJ, aK, aL, aM, z, aN, X, Y, aO int32
	var Z, A, aP, aa, ab, B, aQ, C, D, aR, ac, aS, k, aT, f, aU int32
	var aV, aW, aX, aY, aZ, a0, a1, E, a2, ad, ae, a3, af, F, a4, ag int32
	var ah, G, a5, H, I, a6, ai, a7, l, a8, n, a9, ba, bb, bc, bd int32
	var be, bf, J, bg, g int32
	K = 0
	aj = m.G0
	o = aj - 16
	m.G0 = o
	h = 1
	if base.B2i32(l0 == K)|base.B2i32(l1 == K)|base.B2i32(uint32(l2) <= uint32(l1)) != 0 {
		g = h
		goto a
	}
	p = 0
	*(*uint8)(unsafe.Add(a, uint32(o)+12)) = uint8(p)
	c = o + 12
	if uint32(l2) <= uint32(l1) {
		i = p
		goto b
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	L = ak - 48
	switch L {
	case 0:
		goto v
	case 1:
		goto w
	case 2:
		goto x
	case 3, 4, 5, 6, 7, 8, 9:
		goto y
	default:
		i = p
	}
b:
	d = i
f:
	if base.B2i32(d == 0)|base.B2i32(uint32(l2) <= uint32(d)) != 0 {
		g = h
		goto a
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if aq != 46 {
		g = h
		goto a
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	switch ar - 1 {
	case 0:
		goto z
	case 1:
		goto A
	case 2:
		goto B
	default:
	}
C:
	ay = 0
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(ay)
	Q = d + 1
	R = 0
	if uint32(l2) <= uint32(Q) {
		j = R
		goto c
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	S = az - 48
	switch S {
	case 0:
		goto D
	case 1:
		goto E
	case 2:
		goto F
	case 3, 4, 5, 6, 7, 8, 9:
		goto G
	default:
		j = R
	}
c:
	e = j
g:
	if base.B2i32(e == 0)|base.B2i32(uint32(l2) <= uint32(e)) != 0 {
		g = h
		goto a
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if aF != 46 {
		g = h
		goto a
	}
	W = 1
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	switch aG - W {
	case 0:
		goto H
	case 1:
		goto I
	case 2:
		goto J
	default:
	}
K:
	aN = 0
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(aN)
	X = e + 1
	Y = 0
	if uint32(l2) <= uint32(X) {
		k = Y
		goto d
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	Z = aO - 48
	switch Z {
	case 0:
		goto L
	case 1:
		goto M
	case 2:
		goto N
	case 3, 4, 5, 6, 7, 8, 9:
		goto O
	default:
		k = Y
	}
d:
	f = k
h:
	if base.B2i32(f == 0)|base.B2i32(uint32(l2) <= uint32(f)) != 0 {
		g = h
		goto a
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if aU != 46 {
		g = h
		goto a
	}
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	switch aV - 1 {
	case 0:
		goto P
	case 1:
		goto Q
	case 2:
		goto R
	default:
	}
S:
	a2 = 0
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(a2)
	ad = f + 1
	ae = 0
	if uint32(l2) <= uint32(ad) {
		l = ae
		goto e
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	af = a3 - 48
	switch af {
	case 0:
		goto T
	case 1:
		goto U
	case 2:
		goto V
	case 3, 4, 5, 6, 7, 8, 9:
		goto W
	default:
		l = ae
	}
e:
	n = l
i:
	if n != l2 {
		g = h
		goto a
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	switch a9 - 1 {
	case 0:
		goto X
	case 1:
		goto Y
	case 2:
		goto Z
	default:
	}
aa:
	bg = 0
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(bg)
	g = 0
a:
	m.G0 = o + 16
	m.StepsLeft = b
	return g
n:
	m.StepsLeft = b - 1
	ap = Fn2272(m, c, l1+2, l2)
	a = m.M
	b = m.StepsLeft
	d = ap
	goto f
y:
	m.StepsLeft = b - 1
	Fn2269(m, c, L&255)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	ao = Fn2272(m, c, l1+1, l2)
	a = m.M
	b = m.StepsLeft
	i = ao
	goto b
ab:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	s = am - 48
	switch s {
	case 0, 1, 2, 3, 4:
		goto ac
	case 5:
		goto ad
	case 6, 7, 8, 9:
		goto ae
	default:
		i = r
		goto b
	}
o:
	d = l2
	goto f
x:
	m.StepsLeft = b - 1
	Fn2269(m, c, 2)
	a = m.M
	b = m.StepsLeft
	r = l1 + 1
	if uint32(r) < uint32(l2) {
		goto ab
	}
	goto o
w:
	N = 1
	m.StepsLeft = b - 1
	Fn2269(m, c, N)
	a = m.M
	b = m.StepsLeft
	q = l1 + N
	if uint32(l2) <= uint32(q) {
		goto o
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	O = (al - 48) & 255
	if 9 < uint32(O) {
		i = q
		goto b
	}
	m.StepsLeft = b - 1
	Fn2269(m, c, O)
	a = m.M
	b = m.StepsLeft
	goto n
v:
	m.StepsLeft = b - 1
	Fn2269(m, c, 0)
	a = m.M
	b = m.StepsLeft
	d = l1 + 1
	goto f
ae:
	m.StepsLeft = b - 1
	Fn2269(m, c, s&255)
	a = m.M
	b = m.StepsLeft
	d = l1 + 2
	goto f
ad:
	m.StepsLeft = b - 1
	Fn2269(m, c, 5)
	a = m.M
	b = m.StepsLeft
	t = l1 + 2
	if uint32(l2) <= uint32(t) {
		i = l2
		goto b
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	P = (an - 48) & 255
	if 5 < uint32(P) {
		i = t
		goto b
	}
	m.StepsLeft = b - 1
	Fn2269(m, c, P)
	a = m.M
	b = m.StepsLeft
	d = l1 + 3
	goto f
ac:
	m.StepsLeft = b - 1
	Fn2269(m, c, s&255)
	a = m.M
	b = m.StepsLeft
	goto n
j:
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(u)
	goto C
B:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	u = av + (aw*10 + ax*100)
	goto j
A:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	u = at + au*10
	goto j
z:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	u = as
	goto j
p:
	m.StepsLeft = b - 1
	aE = Fn2272(m, c, d+3, l2)
	a = m.M
	b = m.StepsLeft
	e = aE
	goto g
G:
	m.StepsLeft = b - 1
	Fn2269(m, c, S&255)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	aD = Fn2272(m, c, d+2, l2)
	a = m.M
	b = m.StepsLeft
	j = aD
	goto c
af:
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	x = aB - 48
	switch x {
	case 0, 1, 2, 3, 4:
		goto ag
	case 5:
		goto ah
	case 6, 7, 8, 9:
		goto ai
	default:
		j = w
		goto c
	}
q:
	e = l2
	goto g
F:
	U = 2
	m.StepsLeft = b - 1
	Fn2269(m, c, U)
	a = m.M
	b = m.StepsLeft
	w = d + U
	if uint32(w) < uint32(l2) {
		goto af
	}
	goto q
E:
	m.StepsLeft = b - 1
	Fn2269(m, c, 1)
	a = m.M
	b = m.StepsLeft
	v = d + 2
	if uint32(l2) <= uint32(v) {
		goto q
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	T = (aA - 48) & 255
	if 9 < uint32(T) {
		j = v
		goto c
	}
	m.StepsLeft = b - 1
	Fn2269(m, c, T)
	a = m.M
	b = m.StepsLeft
	goto p
D:
	m.StepsLeft = b - 1
	Fn2269(m, c, 0)
	a = m.M
	b = m.StepsLeft
	e = d + 2
	goto g
ai:
	m.StepsLeft = b - 1
	Fn2269(m, c, x&255)
	a = m.M
	b = m.StepsLeft
	e = d + 3
	goto g
ah:
	m.StepsLeft = b - 1
	Fn2269(m, c, 5)
	a = m.M
	b = m.StepsLeft
	y = d + 3
	if uint32(l2) <= uint32(y) {
		j = l2
		goto c
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	V = (aC - 48) & 255
	if 5 < uint32(V) {
		j = y
		goto c
	}
	m.StepsLeft = b - 1
	Fn2269(m, c, V)
	a = m.M
	b = m.StepsLeft
	e = d + 4
	goto g
ag:
	m.StepsLeft = b - 1
	Fn2269(m, c, x&255)
	a = m.M
	b = m.StepsLeft
	goto p
k:
	*(*uint8)(unsafe.Add(a, uint32(l0+W))) = uint8(z)
	goto K
J:
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	z = aK + (aL*10 + aM*100)
	goto k
I:
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	z = aI + aJ*10
	goto k
H:
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	z = aH
	goto k
r:
	m.StepsLeft = b - 1
	aT = Fn2272(m, c, e+3, l2)
	a = m.M
	b = m.StepsLeft
	f = aT
	goto h
O:
	m.StepsLeft = b - 1
	Fn2269(m, c, Z&255)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	aS = Fn2272(m, c, e+2, l2)
	a = m.M
	b = m.StepsLeft
	k = aS
	goto d
aj:
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	C = aQ - 48
	switch C {
	case 0, 1, 2, 3, 4:
		goto ak
	case 5:
		goto al
	case 6, 7, 8, 9:
		goto am
	default:
		k = B
		goto d
	}
s:
	f = l2
	goto h
N:
	ab = 2
	m.StepsLeft = b - 1
	Fn2269(m, c, ab)
	a = m.M
	b = m.StepsLeft
	B = e + ab
	if uint32(B) < uint32(l2) {
		goto aj
	}
	goto s
M:
	m.StepsLeft = b - 1
	Fn2269(m, c, 1)
	a = m.M
	b = m.StepsLeft
	A = e + 2
	if uint32(l2) <= uint32(A) {
		goto s
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	aa = (aP - 48) & 255
	if 9 < uint32(aa) {
		k = A
		goto d
	}
	m.StepsLeft = b - 1
	Fn2269(m, c, aa)
	a = m.M
	b = m.StepsLeft
	goto r
L:
	m.StepsLeft = b - 1
	Fn2269(m, c, 0)
	a = m.M
	b = m.StepsLeft
	f = e + 2
	goto h
am:
	m.StepsLeft = b - 1
	Fn2269(m, c, C&255)
	a = m.M
	b = m.StepsLeft
	f = e + 3
	goto h
al:
	m.StepsLeft = b - 1
	Fn2269(m, c, 5)
	a = m.M
	b = m.StepsLeft
	D = e + 3
	if uint32(l2) <= uint32(D) {
		k = l2
		goto d
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	ac = (aR - 48) & 255
	if 5 < uint32(ac) {
		k = D
		goto d
	}
	m.StepsLeft = b - 1
	Fn2269(m, c, ac)
	a = m.M
	b = m.StepsLeft
	f = e + 4
	goto h
ak:
	m.StepsLeft = b - 1
	Fn2269(m, c, C&255)
	a = m.M
	b = m.StepsLeft
	goto r
l:
	*(*uint8)(unsafe.Add(a, uint32(l0+2))) = uint8(E)
	goto S
R:
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	E = aZ + (a0*10 + a1*100)
	goto l
Q:
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	E = aX + aY*10
	goto l
P:
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	E = aW
	goto l
t:
	m.StepsLeft = b - 1
	a8 = Fn2272(m, c, f+3, l2)
	a = m.M
	b = m.StepsLeft
	n = a8
	goto i
W:
	m.StepsLeft = b - 1
	Fn2269(m, c, af&255)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	a7 = Fn2272(m, c, f+2, l2)
	a = m.M
	b = m.StepsLeft
	l = a7
	goto e
an:
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	H = a5 - 48
	switch H {
	case 0, 1, 2, 3, 4:
		goto ao
	case 5:
		goto ap
	case 6, 7, 8, 9:
		goto aq
	default:
		l = G
		goto e
	}
u:
	n = l2
	goto i
V:
	ah = 2
	m.StepsLeft = b - 1
	Fn2269(m, c, ah)
	a = m.M
	b = m.StepsLeft
	G = f + ah
	if uint32(G) < uint32(l2) {
		goto an
	}
	goto u
U:
	m.StepsLeft = b - 1
	Fn2269(m, c, 1)
	a = m.M
	b = m.StepsLeft
	F = f + 2
	if uint32(l2) <= uint32(F) {
		goto u
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	ag = (a4 - 48) & 255
	if 9 < uint32(ag) {
		l = F
		goto e
	}
	m.StepsLeft = b - 1
	Fn2269(m, c, ag)
	a = m.M
	b = m.StepsLeft
	goto t
T:
	m.StepsLeft = b - 1
	Fn2269(m, c, 0)
	a = m.M
	b = m.StepsLeft
	n = f + 2
	goto i
aq:
	m.StepsLeft = b - 1
	Fn2269(m, c, H&255)
	a = m.M
	b = m.StepsLeft
	n = f + 3
	goto i
ap:
	m.StepsLeft = b - 1
	Fn2269(m, c, 5)
	a = m.M
	b = m.StepsLeft
	I = f + 3
	if uint32(l2) <= uint32(I) {
		l = l2
		goto e
	}
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	ai = (a6 - 48) & 255
	if 5 < uint32(ai) {
		l = I
		goto e
	}
	m.StepsLeft = b - 1
	Fn2269(m, c, ai)
	a = m.M
	b = m.StepsLeft
	n = f + 4
	goto i
ao:
	m.StepsLeft = b - 1
	Fn2269(m, c, H&255)
	a = m.M
	b = m.StepsLeft
	goto t
m:
	*(*uint8)(unsafe.Add(a, uint32(l0+3))) = uint8(J)
	goto aa
Z:
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	be = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	J = bd + (be*10 + bf*100)
	goto m
Y:
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	J = bb + bc*10
	goto m
X:
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	J = ba
	goto m
}
func Fn2274(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g, h int32
	if uint32(l2) <= uint32(l1) {
		goto a
	}
	c = l2 - l1
	if c <= 1 {
		goto a
	}
	d = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+1)))
	switch d - 48 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 17, 18, 19, 20, 21, 22, 49, 50, 51, 52, 53, 54:
		goto d
	default:
	}
	m.StepsLeft = a - 1
	Fn2283(m, l0, l1+1)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto b
	}
c:
	m.StepsLeft = a
	return 0
a:
	m.StepsLeft = a - 1
	Fn2283(m, l0, l2)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	goto c
d:
	if c == 2 {
		goto a
	}
	e = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+2)))
	switch e - 48 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 17, 18, 19, 20, 21, 22, 49, 50, 51, 52, 53, 54:
		goto e
	default:
	}
	m.StepsLeft = a - 1
	Fn2283(m, l0, l1+2)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	goto c
e:
	m.StepsLeft = a
	return l1 + 3
b:
	m.StepsLeft = a
	return 0
}
func Fn2289(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var b, f, g, d, h, i, j, e, k, l, n int32
	b = l1
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(l2) <= uint32(b) {
		goto d
	}
	g = int32(*(*uint8)(unsafe.Add(c, uint32(b))))
	switch g - 33 {
	case 0, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 26, 28, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 62, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 93:
		goto e
	default:
	case 25:
		goto f
	case 31:
		goto g
	}
	m.StepsLeft = a - 1
	Fn2283(m, l0, b)
	c = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	m.StepsLeft = a
	return 0
g:
	i = *(*int32)(unsafe.Add(c, uint32(l0)))
	*(*int32)(unsafe.Add(c, uint32(i)+12)) = b
	j = *(*int32)(unsafe.Add(c, uint32(l0)))
	e = b + 1
	*(*int32)(unsafe.Add(c, uint32(j)+16)) = e
	m.StepsLeft = a - 1
	k = Fn2290(m, l0, e, l2)
	c = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a
	return k
d:
	m.StepsLeft = a - 1
	Fn2283(m, l0, l2)
	c = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f == 0 {
		goto b
	}
a:
	m.StepsLeft = a
	return 0
f:
	b = b + 1
	goto c
e:
	m.StepsLeft = a - 1
	d = Fn2287(m, l0, b, l2)
	c = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if d != 0 {
		b = d
		goto c
	}
	goto b
	goto b
}
func Fn2295(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	e := m.M
	var b, f, c, g, d int32
	b = 0
	if base.B2i32(l0 == b)|base.B2i32(uint32(l1) <= uint32(l0)) != 0 {
		d = b
		goto a
	}
	f = int32(*(*uint8)(unsafe.Add(e, uint32(l0))))
	switch f - 65 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57:
		goto b
	default:
		d = b
	}
a:
	m.StepsLeft = a
	return d
b:
	c = l0 + 1
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(l1) <= uint32(c) {
		goto d
	}
	g = int32(*(*uint8)(unsafe.Add(e, uint32(c))))
	switch g - 43 {
	case 0, 2, 3, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79:
		goto e
	default:
		d = b
		goto a
	}
d:
	d = 1
	goto a
e:
	c = c + 1
	goto c
}
func Fn2304(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, r, d, e, s, t, u, v, w, f, k, x, y, z, i, l int32
	var j, g, A, n, B, o, C, D, E, F, p, G, H, I, q, c int32
	h = 0
	r = m.G0
	d = r - 16
	m.G0 = d
	if base.B2i32(l0 == h)|base.B2i32(base.B2i32(l1 == h) == base.B2i32(l2 != h)) != 0 {
		c = 2
		goto a
	}
	e = 0
	s = *(*int32)(unsafe.Add(a, _consts[35]))
	if s == e {
		f = e
		goto b
	}
	t = *(*int32)(unsafe.Add(a, _consts[36]))
	if t == 0 {
		f = e
		goto b
	}
	u = *(*int32)(unsafe.Add(a, _consts[37]))
	if u == 0 {
		f = e
		goto b
	}
	v = *(*int32)(unsafe.Add(a, _consts[38]))
	if v == 0 {
		f = e
		goto b
	}
	w = *(*int32)(unsafe.Add(a, _consts[39]))
	f = base.B2i32(w != 0)
b:
	if f != 1 {
		goto g
	}
	if l1 == 0 {
		goto d
	}
	if l0 == 0 {
		goto h
	}
	k = 1
	x = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if x != 0 {
		i = k
		goto e
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if y != 0 {
		i = k
		goto e
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	i = base.B2i32(z != 0)
e:
	l = i
i:
	if l == 0 {
		goto j
	}
	j = 0
	if base.B2i32(l1 == j)|base.B2i32(l2 == j) == j {
		goto k
	}
l:
	n = 0
m:
	if n != 0 {
		goto d
	}
	c = 1
a:
	m.G0 = d + 16
	m.StepsLeft = b
	return c
g:
	c = 10
	goto a
d:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if B != 1 {
		goto f
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	C = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if o == C {
		goto f
	}
	D = *(*int32)(unsafe.Add(a, _consts[39]))
	m.StepsLeft = b - 1
	m.T0[D].(func(*base.Module, int32, int32))(m, 9638752, o)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto c
	}
f:
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = 0
	if l1 == 0 {
		goto n
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if F == 0 {
		goto o
	}
p:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l1
	m.StepsLeft = b - 1
	H = Fn2238(m, l0+40, d+8)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto c
	}
	if H != 0 {
		goto q
	}
	q = 3
r:
	c = q
	goto a
h:
	l = 0
	goto i
j:
	c = 13
	goto a
k:
	g = l1
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(l2) <= uint32(g) {
		goto t
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if uint32((A-48)&255) < 10 {
		g = g + 1
		goto s
	}
	goto l
t:
	n = 1
	goto m
c:
	m.StepsLeft = b
	return 0
n:
	c = 0
	goto a
o:
	m.StepsLeft = b - 1
	p = Fn2261(m, l0)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto c
	}
	if p != 0 {
		c = p
		goto a
	}
	goto p
q:
	q = 0
	goto r
}
func Fn2323(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var v, c, l, e, i, n, o, w, j, x, y, f, p, k, q, r int32
	var z, d, g, A, s, h, B, t, C, D, E, u int32
	_ = D
	v = m.G0
	c = v - 16
	m.G0 = c
	if l0 < 0 {
		goto a
	}
	y = 0
	*(*uint8)(unsafe.Add(b, uint32(c)+15)) = uint8(y)
	f = l0
	p = c + 15
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	k = p - 1
	q = 10
	r = base.I32_div_u_s(f, q)
	z = f - r*q | 48
	*(*uint8)(unsafe.Add(b, uint32(k))) = uint8(z)
	if 9 < uint32(f) {
		f = r
		p = k
		goto b
	}
	d = k
c:
	g = 0
	m.StepsLeft = a - 1
	A = Fn18585(m, d)
	b = m.M
	a = m.StepsLeft
	s = A + d
	if base.B2i32(d == g)|base.B2i32(s == g) == g {
		goto d
	}
e:
	t = 0
f:
	if t == 0 {
		goto g
	}
	u = g
h:
	m.G0 = c + 16
	m.StepsLeft = a
	return u
a:
	l = 0
	*(*uint8)(unsafe.Add(b, uint32(c)+15)) = uint8(l)
	e = l - l0
	i = c + 14
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	n = 10
	o = base.I32_div_u_s(e, n)
	w = e - o*n | 48
	*(*uint8)(unsafe.Add(b, uint32(i))) = uint8(w)
	j = i - 1
	if 9 < uint32(e) {
		e = o
		i = j
		goto i
	}
	x = 45
	*(*uint8)(unsafe.Add(b, uint32(j))) = uint8(x)
	d = j
	goto c
d:
	h = d
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(s) <= uint32(h) {
		goto k
	}
	B = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if uint32((B-48)&255) < 10 {
		h = h + 1
		goto j
	}
	goto e
k:
	t = 1
	goto f
g:
	*(*int32)(unsafe.Add(b, uint32(c))) = 8428735
	C = *(*int32)(unsafe.Add(b, _consts[40]))
	m.StepsLeft = a - 1
	D = Fn528(m, C, 0, 8739504, c)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E == 0 {
		u = -1
		goto h
	}
	m.StepsLeft = a
	return 0
}
func Fn2405(m *base.Module, l0 int32) int32 {
	e := m.M
	var b, c, d, a int32
	if 194727 < uint32(l0) {
		a = 65535
		goto a
	}
	if uint32(l0) <= 65517 {
		goto c
	}
	if uint32(l0) < 131210 {
		a = 65535
		goto a
	}
	if uint32(l0) < 172369 {
		goto d
	}
	if uint32(l0) < 194708 {
		a = 65535
		goto a
	}
	if l0 == 194727 {
		a = 65535
		goto a
	}
	b = 12958256
	c = -389416
b:
	d = int32(*(*uint16)(unsafe.Add(e, uint32(c+(b+l0<<1)))))
	a = d
a:
	return a & 65535
c:
	if uint32(l0-167) < 939 {
		goto e
	}
	if uint32(l0) < 8211 {
		a = 65535
		goto a
	}
	if uint32(l0) < 40882 {
		goto f
	}
	if uint32(l0) <= 64011 {
		a = 65535
		goto a
	}
	b = 12872912
	c = -128024
	goto b
e:
	b = 12805680
	c = -334
	goto b
f:
	b = 12807568
	c = -16422
	goto b
d:
	b = 12875936
	c = -262420
	goto b
}
func Fn2500(m *base.Module, l0 int32) int32 {
	e := m.StepsLeft
	f := m.M
	var n, c, b, d, s, a, g, h, t, o, p, q, i, r, j, k int32
	var u, l int32
	n = 0
	if base.B2i32(uint32(l0-39419) < 149581)|base.B2i32(1237575 < uint32(l0)) != 0 {
		l = 2097151
		goto b
	}
	if l0 == 7457 {
		l = 59335
		goto b
	}
	c = 207
	b = n
	d = n
a:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	if uint32(c) <= uint32(d) {
		goto d
	}
	a = int32(uint32(c-d)>>1) + d
	g = *(*int32)(unsafe.Add(f, uint32(a<<3)+uint32(_consts[41])))
	if uint32(g) < uint32(l0) {
		goto e
	}
	if uint32(l0) < uint32(g) {
		goto f
	}
	o = a
	p = g
g:
	j = p
	k = o
c:
	u = *(*int32)(unsafe.Add(f, uint32(k<<3)+uint32(_consts[42])))
	l = u + l0 - j
b:
	m.StepsLeft = e
	return l
f:
	q = 0
	i = a - 1
	if i == q {
		c = q
		b = a
		goto a
	}
	r = *(*int32)(unsafe.Add(f, uint32(i<<3)+uint32(_consts[41])))
	if uint32(l0) < uint32(r) {
		c = i
		b = a
		goto a
	}
	j = r
	k = i
	goto c
d:
	s = *(*int32)(unsafe.Add(f, uint32(b<<3)+uint32(_consts[41])))
	o = b
	p = s
	goto g
e:
	h = a + 1
	if uint32(c) <= uint32(h) {
		b = a
		d = h
		goto a
	}
	t = *(*int32)(unsafe.Add(f, uint32(h<<3)+uint32(_consts[41])))
	if uint32(t) <= uint32(l0) {
		b = a
		d = h
		goto a
	}
	j = g
	k = a
	goto c
}
func Fn2725(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, v, c, h, w, i, x, d, j, k, l, y, n, o, p, q int32
	var z, r, e, A, s, t, u, B, C, f, D, E, F, G int32
	_ = F
	g = 0
	v = m.G0
	c = v - 16
	m.G0 = c
	h = 1
	w = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if w != h {
		goto f
	}
	d = l0 + 48
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if j == 6 {
		goto g
	}
	k = 1
	if j == k {
		goto b
	}
	m.StepsLeft = b - 1
	l = Fn690(m, d, 1)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if l != 0 {
		e = l
		goto c
	}
	n = 9
	o = d
	p = k
	q = 5
h:
	m.StepsLeft = b - 1
	Fn673(m, n, p, 0, q, o)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
d:
	m.G0 = c + 16
	m.StepsLeft = b
	return
e:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = t
	u = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	B = *(*int32)(unsafe.Add(a, uint32(u)+20))
	C = *(*int32)(unsafe.Add(a, uint32(B)+12))
	m.StepsLeft = b - 1
	f = m.T0[C].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if f == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	E = *(*int32)(unsafe.Add(a, uint32(f-4)))
	m.StepsLeft = b - 1
	F = Fn2315(m, E, c)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto d
b:
	t = 1
	goto e
c:
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	A = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if A&64 != 0 {
		goto i
	}
	s = 262
j:
	t = s
	goto e
g:
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	if r == 0 {
		goto b
	}
	e = r
	goto c
f:
	i = 1
	m.StepsLeft = b - 1
	Fn672(m, i, i)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x == 0 {
		n = h
		o = g
		p = g
		q = 0
		goto h
	}
a:
	m.StepsLeft = b
	return
i:
	s = 6
	goto j
}
func Fn2879(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, s, c, t, l, u, e, v, w, n, o, x, f, p, y, g int32
	var h, i, j, z, A, B, q, C, D, k, E, F, G, r int32
	d = 0
	s = m.G0
	c = s - 16
	m.G0 = c
	t = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if t != 2 {
		goto e
	}
	e = l0 + 48
	v = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if v == 6 {
		goto f
	}
	n = 1
	m.StepsLeft = a - 1
	o = Fn690(m, e, n)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if o != 0 {
		f = o
		goto b
	}
	g = 4
	h = e
	i = n
	j = 9
c:
	m.StepsLeft = a - 1
	Fn673(m, j, i, 0, g, h)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
d:
	m.G0 = c + 16
	m.StepsLeft = a
	return
g:
	A = *(*int32)(unsafe.Add(b, uint32(f)+12))
	B = *(*int32)(unsafe.Add(b, uint32(p)))
	m.StepsLeft = a - 1
	q = Fn2880(m, B, c+12)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	k = Fn2874(m, f+16, A, q, D, -1)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4966(m, q)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if k == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(b, uint32(l1))) = k
	G = *(*int32)(unsafe.Add(b, uint32(k)+4))
	if G&64 != 0 {
		goto h
	}
	r = 262
i:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = r
	goto d
e:
	l = 2
	m.StepsLeft = a - 1
	Fn672(m, l, l)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u == 0 {
		g = d
		h = d
		i = d
		j = 1
		goto c
	}
a:
	m.StepsLeft = a
	return
b:
	p = l0 - -64
	y = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	if y == 7 {
		goto g
	}
	g = 6
	h = p
	i = 2
	j = 9
	goto c
f:
	w = *(*int32)(unsafe.Add(b, uint32(e)))
	f = w
	goto b
h:
	r = 6
	goto i
}
func Fn2944(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, g, v, o, h, p, q, w, f, r, s, t, u, i, j, k int32
	var l, x, y, d, e, n, z, A, B, C, D, E int32
	c = 0
	g = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if 3 <= uint32(g) {
		goto f
	}
	if g == 0 {
		d = c
		e = c
		goto a
	}
	o = l0 + 48
	h = 7
	p = 9
	q = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if q != h {
		goto g
	}
	w = *(*int32)(unsafe.Add(b, uint32(o)))
	f = w
h:
	r = 2
	s = 0
	if g != r {
		d = s
		e = f
		goto a
	}
	t = l0 - -64
	u = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	if u == 7 {
		goto i
	}
	if u == 1 {
		d = s
		e = f
		goto a
	}
	i = t
	j = p
	k = r
	l = h
c:
	m.StepsLeft = a - 1
	Fn673(m, j, k, 0, l, i)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a - 1
	n = Fn3198(m)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	if e != 0 {
		goto j
	}
k:
	if d != 0 {
		goto l
	}
d:
	E = *(*int32)(unsafe.Add(b, uint32(n)+24))
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 265
	*(*int32)(unsafe.Add(b, uint32(l1))) = E
e:
	m.StepsLeft = a
	return
i:
	y = *(*int32)(unsafe.Add(b, uint32(t)))
	d = y
	e = f
	goto a
f:
	m.StepsLeft = a - 1
	Fn672(m, 0, 2)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v == 0 {
		i = c
		j = 1
		k = c
		l = c
		goto c
	}
b:
	m.StepsLeft = a
	return
g:
	if q == 1 {
		f = 0
		goto h
	}
	i = o
	j = p
	k = 1
	l = h
	goto c
j:
	m.StepsLeft = a - 1
	A = Fn2935(m, n, e)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	if A == -1 {
		goto e
	}
	goto k
l:
	m.StepsLeft = a - 1
	C = Fn2938(m, n, d)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	if C == -1 {
		goto e
	}
	goto d
	goto d
}
func Fn2980(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var I, e, l, J, n, K, h, L, o, p, N, O, q, r, s, t int32
	var P, Q, g, R, S, f, T, U, b, V, u, W, X, Y, v, w int32
	var x int32
	var d, y, i, z, j, A, B, C, D, E, F, G, H, k int64
	I = m.G0
	e = I - 16
	m.G0 = e
	l = 1
	J = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if J != l {
		goto e
	}
	h = l0 + 48
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if L == 4 {
		goto f
	}
	p = 1
	m.StepsLeft = c - 1
	N = Fn697(m, h, e+12, p)
	a = m.M
	c = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N != 0 {
		goto g
	}
	q = p
	r = h
	s = 9
h:
	t = 0
	m.StepsLeft = c - 1
	Fn673(m, s, q, t, t, r)
	a = m.M
	c = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
b:
	m.G0 = e + 16
	m.StepsLeft = c
	return
c:
	if g < 0 {
		goto i
	}
	S = m.G0
	f = S - 16
	m.G0 = f
	d = 0
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(f))) = base.I64_extend_i32_u(g)
	T = 0
	U = m.G0
	b = U - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d
	*(*uint16)(unsafe.Add(a, uint32(b)+104)) = uint16(T)
	V = *(*int32)(unsafe.Add(a, _consts[43]))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = V
	u = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if 999999999 < uint32(u) {
		w = 28
		goto j
	}
	y = *(*int64)(unsafe.Add(a, uint32(f)))
	if y < 0 {
		k = d
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	m.StepsLeft = c - 1
	Fn18394(m, b, y, b+20)
	a = m.M
	c = m.StepsLeft
	W = *(*int32)(unsafe.Add(a, uint32(b)+20))
	i = 0
	z = *(*int64)(unsafe.Add(a, uint32(b)+8))
	j = i - z&1
	if W|base.B2i32(j^z != i)|base.B2i32(j < i) != 0 {
		k = -1
		goto d
	}
	A = -1
	B = *(*int64)(unsafe.Add(a, uint32(b)))
	C = B + base.I64_extend_i32_u(u)
	D = 0
	E = base.I64_extend_i32_u(base.B2i32(uint64(C) < uint64(B))) + j
	F = D - E&1
	if F < D {
		goto k
	}
	G = C
l:
	if F^E != 0 {
		goto m
	}
	H = G
n:
	k = H
d:
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = k
	m.StepsLeft = c - 1
	X = Fn18414(m, b - -64, b+24, 1, b+60)
	a = m.M
	c = m.StepsLeft
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(b)+32)))
	if (X|Y)&65535 != 0 {
		goto o
	}
	v = 0
p:
	w = v
j:
	m.G0 = b + 112
	m.G0 = f + 16
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	if w != 0 {
		goto q
	}
	x = 0
r:
	*(*int32)(unsafe.Add(a, uint32(l1))) = x
	goto b
g:
	Q = *(*int32)(unsafe.Add(a, uint32(e)+12))
	g = Q
	goto c
e:
	n = 1
	m.StepsLeft = c - 1
	Fn672(m, n, n)
	a = m.M
	c = m.StepsLeft
	K = m.ExcPending
	if K == 0 {
		q = 0
		r = 0
		s = l
		goto h
	}
a:
	m.StepsLeft = c
	return
f:
	o = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = o
	g = o
	goto c
i:
	*(*int32)(unsafe.Add(a, uint32(e))) = -1
	m.StepsLeft = c - 1
	Fn680(m, 1, 8417731, e)
	a = m.M
	c = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto b
k:
	G = A
	goto l
m:
	H = A
	goto n
o:
	v = 58
	goto p
q:
	x = g
	goto r
}
func Fn2997(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, c, f, g, i, n, o, d, p, j, q, r, s, t, e, u int32
	var k, v, w, x, y, z int32
	var l int64
	h = 0
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	f = h
	g = h
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	i = *(*int32)(unsafe.Add(b, uint32(c)+20))
	n = *(*int32)(unsafe.Add(b, uint32(c)+24))
	if uint32(n) <= uint32(f) {
		goto e
	}
	m.StepsLeft = a - 1
	Fn4682(m, i+g)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	f = f + 1
	g = g + 16
	goto d
e:
	m.StepsLeft = a - 1
	Fn4966(m, i)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if d == 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(b, uint32(d)))
	j = p - 1
	*(*int32)(unsafe.Add(b, uint32(d))) = j
	if j == 0 {
		goto f
	}
	r = *(*int32)(unsafe.Add(b, uint32(d)+4))
	if r&-1008 != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn4665(m, d)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
c:
	m.StepsLeft = a - 1
	Fn709(m, c)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(b, uint32(c)+16))
	if e == 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(b, uint32(e)))
	k = u - 1
	*(*int32)(unsafe.Add(b, uint32(e))) = k
	if k == 0 {
		goto g
	}
	w = *(*int32)(unsafe.Add(b, uint32(e)+4))
	if w&-1008 != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn4665(m, e)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = 0
	l = 0
	*(*int64)(unsafe.Add(b, uint32(c)+8)) = l
	*(*int64)(unsafe.Add(b, uint32(c))) = l
	m.StepsLeft = a - 1
	Fn4966(m, c)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y == 0 {
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
f:
	m.StepsLeft = a - 1
	Fn4404(m, d)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto c
g:
	m.StepsLeft = a - 1
	Fn4404(m, e)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn3059(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, t, c, u, f, g, h, i, v, w, j, k, x, l, n, y int32
	var z, e, A, o, p, q, r, B, C, D, s, E, F, G int32
	var H int64
	_ = A
	m.StepsLeft = b - 1
	d = Fn3058(m, l0, l1, l2)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto c
	}
	if d == 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(d)+4))
	u = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if u < 0 {
		goto b
	}
	f = 0
	g = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 1|g&16 != 0 {
		goto d
	}
	h = f
e:
	if h == 0 {
		goto f
	}
	n = f
g:
	if n != 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	z = *(*int32)(unsafe.Add(a, uint32(c)+56))
	e = z & 61440
	A = base.B2i32(e == 4096)
	if e == 4096 {
		goto h
	}
	o = 0
i:
	p = 0
	if e != 8192 {
		goto j
	}
	q = p
k:
	if e == 4096 {
		goto l
	}
	r = q
m:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = y&-35 | o | r
b:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if B&32 == 0 {
		goto n
	}
	if l3 != 0 {
		goto o
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	H = Fn18416(m, D)
	a = m.M
	b = m.StepsLeft
	s = base.I32_wrap_i64(H)
	*(*int32)(unsafe.Add(a, uint32(d)+104)) = s
	if s != -1 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, _consts[44]))
	if E != 70 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(d)+84))
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = F | 1
	G = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = G & -33
a:
	m.StepsLeft = b
	return d
c:
	m.StepsLeft = b
	return 0
d:
	h = g & 4
	goto e
f:
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	if i != 0 {
		goto p
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+4))
	j = w
q:
	m.StepsLeft = b - 1
	k = Fn18396(m, j, c+32)
	a = m.M
	b = m.StepsLeft
	x = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if k != 0 {
		goto r
	}
	l = 4
s:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = x&-5 | l
	n = k
	goto g
p:
	m.StepsLeft = b - 1
	v = Fn18538(m, i)
	a = m.M
	b = m.StepsLeft
	j = v
	goto q
r:
	l = 0
	goto s
h:
	o = 2
	goto i
j:
	q = 32
	goto k
l:
	r = p
	goto m
n:
	*(*int32)(unsafe.Add(a, uint32(d)+104)) = -1
	C = *(*int32)(unsafe.Add(a, uint32(d)+84))
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = C | 1
	m.StepsLeft = b
	return d
o:
	*(*int32)(unsafe.Add(a, uint32(d)+104)) = 0
	m.StepsLeft = b
	return d
}
func Fn3115(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, r, e, s, f, g, t, u, c, v, w, x, y, h, i, j int32
	var k, l, n, o, z, p, A, q, B, C, D int32
	d = 1
	r = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if r != d {
		goto c
	}
	g = l0 + 48
	t = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if t == 9 {
		goto d
	}
e:
	h = *(*int32)(unsafe.Add(b, _consts[29]))
	if h != 0 {
		goto f
	}
	i = 14
g:
	if h != 0 {
		goto h
	}
	j = 9
i:
	k = i
	l = j
	n = g
	o = 1
j:
	m.StepsLeft = a - 1
	Fn673(m, l, o, 0, k, n)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	m.StepsLeft = a
	return
b:
	p = *(*int32)(unsafe.Add(b, uint32(c)+16))
	m.StepsLeft = a - 1
	Fn3085(m)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	q = Fn3167(m, p)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn3088(m, p)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if q == -1 {
		goto k
	}
	D = *(*int32)(unsafe.Add(b, uint32(q&255<<2)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 6
	*(*int32)(unsafe.Add(b, uint32(l1))) = D
	m.StepsLeft = a
	return
c:
	e = 1
	m.StepsLeft = a - 1
	Fn672(m, e, e)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s == 0 {
		f = 0
		k = f
		l = d
		n = 0
		o = f
		goto j
	}
a:
	m.StepsLeft = a
	return
d:
	u = *(*int32)(unsafe.Add(b, _consts[31]))
	c = *(*int32)(unsafe.Add(b, uint32(g)))
	v = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if u == v {
		goto b
	}
	w = *(*int32)(unsafe.Add(b, _consts[32]))
	x = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if w == x {
		goto b
	}
	m.StepsLeft = a - 1
	Fn679(m, 1, 8701848, 0)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto e
f:
	i = 0
	goto g
h:
	j = 1
	goto i
k:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	m.StepsLeft = a
	return
}
func Fn3151(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, g, c, h, l, i, n, o, p, d, f, q, e, r, s, t int32
	var u, v, w, j, x int32
	m.StepsLeft = b - 1
	k = Fn18585(m, l0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	g = Fn4536(m, 13689740, l0, k)
	a = m.M
	b = m.StepsLeft
	if g == 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(g)))
	h = *(*int32)(unsafe.Add(a, uint32(c)+12))
	l = *(*int32)(unsafe.Add(a, _consts[32]))
	if h != l {
		goto b
	}
	if l1 != 0 {
		goto c
	}
d:
	m.StepsLeft = b
	return 0
a:
	m.StepsLeft = b
	return 2
b:
	m.StepsLeft = b
	return 1
c:
	i = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(l1))) = i
	n = *(*int32)(unsafe.Add(a, _consts[46]))
	o = *(*int32)(unsafe.Add(a, _consts[47]))
	p = *(*int32)(unsafe.Add(a, _consts[48]))
	d = o
	f = p
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if f != 0 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = t + 1
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	v = Fn82(m, u, h)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto g
	}
	j = v
h:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(x)+88)) = j
	goto d
f:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(d+8))))
	if q == 0 {
		goto i
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	r = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if r == i {
		s = *(*int32)(unsafe.Add(a, uint32(e)))
		*(*int32)(unsafe.Add(a, uint32(e))) = s + 1
		j = e
		goto h
	}
i:
	d = d + (n<<1&8 ^ 24)
	f = f - 1
	goto e
g:
	m.StepsLeft = b
	return 0
}
func Fn3282(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, c, l, n, o, p, q, e, f, r, s, g, t, u, h, v int32
	var d, i, w, j, x int32
	k = m.G0
	c = k - 32
	m.G0 = c
	l = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	o = Fn3283(m, l, n, c+28)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o == -1 {
		goto b
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if q == 1 {
		goto c
	}
	e = 16384
d:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if f != 0 {
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(c))) = u
	h = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = h
	m.StepsLeft = b - 1
	Fn4499(m, e, 8788696, c)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	d = h
f:
	i = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if i&64 != 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	j = w - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	if j != 0 {
		goto b
	}
	if i&128 != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn4966(m, d)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
c:
	e = 8192
	goto d
e:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	s = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = r
	g = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = g
	m.StepsLeft = b - 1
	Fn4499(m, e, 8788661, c+16)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	d = g
	goto f
g:
	m.StepsLeft = b - 1
	Fn18598(m, d)
	a = m.M
	b = m.StepsLeft
	goto b
}
func Fn3328(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, i, j, k, l, d, n, o, c, p, e, f, q, r, s, t int32
	var u, g int32
	h = 0
	*(*uint8)(unsafe.Add(a, _consts[49])) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	i = int32(*(*uint8)(unsafe.Add(a, _consts[50])))
	if i != 1 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn3239(m)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.StepsLeft = b
	return g
a:
	t = *(*int32)(unsafe.Add(a, _consts[54]))
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	g = u | 1
	goto c
d:
	if e == 147 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, _consts[54]))
	s = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(r+s)+8)) = 0
	goto a
f:
	if int32(1)<<(uint(f)%32)&262147 != 0 {
		goto a
	}
	goto d
e:
	j = *(*int32)(unsafe.Add(a, _consts[51]))
	if j != 0 {
		goto g
	}
	d = *(*int32)(unsafe.Add(a, _consts[53]))
	if d == 0 {
		g = l1
		goto c
	}
	m.StepsLeft = b - 1
	m.T0[d].(func(*base.Module, int32))(m, l0)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, _consts[29]))
	if o == 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, _consts[52]))
	if c == 0 {
		goto a
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(c)+27)))
	if p&6 == 0 {
		goto a
	}
	e = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	f = e - 54
	if uint32(f) <= 18 {
		goto f
	}
	goto d
g:
	m.StepsLeft = b - 1
	Fn5043(m)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		*(*int32)(unsafe.Add(a, _consts[52])) = 0
		l = *(*int32)(unsafe.Add(a, uint32(l0)))
		m.StepsLeft = b
		return l
	}
b:
	m.StepsLeft = b
	return 0
}
func Fn3460(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, c, d, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w, e, f float64
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = l0 + g
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = *(*int32)(unsafe.Add(a, uint32(d)+8))
	switch h - 4 {
	case 0:
		goto e
	case 1:
		goto f
	default:
	}
b:
	m.StepsLeft = b - 1
	p = Fn3459(m, l0, l1, d, c)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto g
	}
	m.StepsLeft = b
	return p
c:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+s)+8)) = 3
	m.StepsLeft = b
	return l1 + 28
d:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+r)+8)) = 2
	m.StepsLeft = b
	return l1 + 28
a:
	if base.F64_gt(e, f) != 0 {
		goto c
	}
	goto d
f:
	n = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch n - 4 {
	case 0:
		goto h
	case 1:
		goto i
	default:
		goto b
	}
e:
	i = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch i - 4 {
	case 0:
		goto j
	case 1:
	default:
		goto b
	}
	t = *(*float64)(unsafe.Add(a, uint32(c)))
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	e = t
	f = base.F64_convert_i32_s(l)
	goto a
j:
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if k <= j {
		goto d
	}
	goto c
h:
	w = *(*float64)(unsafe.Add(a, uint32(d)))
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	e = base.F64_convert_i32_s(o)
	f = w
	goto a
i:
	u = *(*float64)(unsafe.Add(a, uint32(c)))
	v = *(*float64)(unsafe.Add(a, uint32(d)))
	e = u
	f = v
	goto a
g:
	m.StepsLeft = b
	return 0
}
func Fn3461(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, c, d, j, k, l, n, o, p, q, r, s, g, t, u, v int32
	var h int32
	var w, x, y, z, e, f float64
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = l0 + i
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = *(*int32)(unsafe.Add(a, uint32(d)+8))
	switch j - 4 {
	case 0:
		goto f
	case 1:
		goto g
	default:
	}
b:
	m.StepsLeft = b - 1
	r = Fn3459(m, l0, l1, d, c)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto c
	}
	h = r
h:
	m.StepsLeft = b
	return h
d:
	m.StepsLeft = b
	return l1 + 56
e:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	t = int32(*(*uint8)(unsafe.Add(a, _consts[49])))
	if t != 1 {
		h = g
		goto h
	}
	m.StepsLeft = b - 1
	u = Fn3328(m, l0, g)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto c
	}
	m.StepsLeft = b
	return u
a:
	if base.F64_gt(e, f) != 0 {
		goto d
	}
	goto e
g:
	p = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch p - 4 {
	case 0:
		goto i
	case 1:
		goto j
	default:
		goto b
	}
f:
	k = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch k - 4 {
	case 0:
		goto k
	case 1:
	default:
		goto b
	}
	w = *(*float64)(unsafe.Add(a, uint32(c)))
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	e = w
	f = base.F64_convert_i32_s(o)
	goto a
k:
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	if n <= l {
		goto e
	}
	goto d
i:
	z = *(*float64)(unsafe.Add(a, uint32(d)))
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	e = base.F64_convert_i32_s(q)
	f = z
	goto a
j:
	x = *(*float64)(unsafe.Add(a, uint32(c)))
	y = *(*float64)(unsafe.Add(a, uint32(d)))
	e = x
	f = y
	goto a
c:
	m.StepsLeft = b
	return 0
}
func Fn3462(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, c, d, j, k, l, n, o, p, q, r, s, g, t, u, v int32
	var h int32
	var w, x, y, z, e, f float64
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = l0 + i
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = *(*int32)(unsafe.Add(a, uint32(d)+8))
	switch j - 4 {
	case 0:
		goto f
	case 1:
		goto g
	default:
	}
b:
	m.StepsLeft = b - 1
	r = Fn3459(m, l0, l1, d, c)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto c
	}
	h = r
h:
	m.StepsLeft = b
	return h
d:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	t = int32(*(*uint8)(unsafe.Add(a, _consts[49])))
	if t != 1 {
		h = g
		goto h
	}
	m.StepsLeft = b - 1
	u = Fn3328(m, l0, g)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto c
	}
	m.StepsLeft = b
	return u
e:
	m.StepsLeft = b
	return l1 + 56
a:
	if base.F64_gt(e, f) != 0 {
		goto d
	}
	goto e
g:
	p = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch p - 4 {
	case 0:
		goto i
	case 1:
		goto j
	default:
		goto b
	}
f:
	k = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch k - 4 {
	case 0:
		goto k
	case 1:
	default:
		goto b
	}
	w = *(*float64)(unsafe.Add(a, uint32(c)))
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	e = w
	f = base.F64_convert_i32_s(o)
	goto a
k:
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	if n <= l {
		goto e
	}
	goto d
i:
	z = *(*float64)(unsafe.Add(a, uint32(d)))
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	e = base.F64_convert_i32_s(q)
	f = z
	goto a
j:
	x = *(*float64)(unsafe.Add(a, uint32(c)))
	y = *(*float64)(unsafe.Add(a, uint32(d)))
	e = x
	f = y
	goto a
c:
	m.StepsLeft = b
	return 0
}
func Fn3463(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, g, d, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w, e, f float64
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + g
	h = *(*int32)(unsafe.Add(a, uint32(d)+8))
	switch h - 4 {
	case 0:
		goto e
	case 1:
		goto f
	default:
	}
b:
	m.StepsLeft = b - 1
	p = Fn3459(m, l0, l1, d, c)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto g
	}
	m.StepsLeft = b
	return p
c:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+s)+8)) = 3
	m.StepsLeft = b
	return l1 + 28
d:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+r)+8)) = 2
	m.StepsLeft = b
	return l1 + 28
a:
	if base.F64_gt(e, f) != 0 {
		goto c
	}
	goto d
f:
	n = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch n - 4 {
	case 0:
		goto h
	case 1:
		goto i
	default:
		goto b
	}
e:
	i = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch i - 4 {
	case 0:
		goto j
	case 1:
	default:
		goto b
	}
	t = *(*float64)(unsafe.Add(a, uint32(c)))
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	e = t
	f = base.F64_convert_i32_s(l)
	goto a
j:
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if k <= j {
		goto d
	}
	goto c
h:
	w = *(*float64)(unsafe.Add(a, uint32(d)))
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	e = base.F64_convert_i32_s(o)
	f = w
	goto a
i:
	u = *(*float64)(unsafe.Add(a, uint32(c)))
	v = *(*float64)(unsafe.Add(a, uint32(d)))
	e = u
	f = v
	goto a
g:
	m.StepsLeft = b
	return 0
}
func Fn3464(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, i, d, j, k, l, n, o, p, q, r, s, g, t, u, v int32
	var h int32
	var w, x, y, z, e, f float64
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + i
	j = *(*int32)(unsafe.Add(a, uint32(d)+8))
	switch j - 4 {
	case 0:
		goto f
	case 1:
		goto g
	default:
	}
b:
	m.StepsLeft = b - 1
	r = Fn3459(m, l0, l1, d, c)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto c
	}
	h = r
h:
	m.StepsLeft = b
	return h
d:
	m.StepsLeft = b
	return l1 + 56
e:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	t = int32(*(*uint8)(unsafe.Add(a, _consts[49])))
	if t != 1 {
		h = g
		goto h
	}
	m.StepsLeft = b - 1
	u = Fn3328(m, l0, g)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto c
	}
	m.StepsLeft = b
	return u
a:
	if base.F64_gt(e, f) != 0 {
		goto d
	}
	goto e
g:
	p = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch p - 4 {
	case 0:
		goto i
	case 1:
		goto j
	default:
		goto b
	}
f:
	k = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch k - 4 {
	case 0:
		goto k
	case 1:
	default:
		goto b
	}
	w = *(*float64)(unsafe.Add(a, uint32(c)))
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	e = w
	f = base.F64_convert_i32_s(o)
	goto a
k:
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	if n <= l {
		goto e
	}
	goto d
i:
	z = *(*float64)(unsafe.Add(a, uint32(d)))
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	e = base.F64_convert_i32_s(q)
	f = z
	goto a
j:
	x = *(*float64)(unsafe.Add(a, uint32(c)))
	y = *(*float64)(unsafe.Add(a, uint32(d)))
	e = x
	f = y
	goto a
c:
	m.StepsLeft = b
	return 0
}
func Fn3465(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, i, d, j, k, l, n, o, p, q, r, s, g, t, u, v int32
	var h int32
	var w, x, y, z, e, f float64
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + i
	j = *(*int32)(unsafe.Add(a, uint32(d)+8))
	switch j - 4 {
	case 0:
		goto f
	case 1:
		goto g
	default:
	}
b:
	m.StepsLeft = b - 1
	r = Fn3459(m, l0, l1, d, c)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto c
	}
	h = r
h:
	m.StepsLeft = b
	return h
d:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	t = int32(*(*uint8)(unsafe.Add(a, _consts[49])))
	if t != 1 {
		h = g
		goto h
	}
	m.StepsLeft = b - 1
	u = Fn3328(m, l0, g)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto c
	}
	m.StepsLeft = b
	return u
e:
	m.StepsLeft = b
	return l1 + 56
a:
	if base.F64_gt(e, f) != 0 {
		goto d
	}
	goto e
g:
	p = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch p - 4 {
	case 0:
		goto i
	case 1:
		goto j
	default:
		goto b
	}
f:
	k = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch k - 4 {
	case 0:
		goto k
	case 1:
	default:
		goto b
	}
	w = *(*float64)(unsafe.Add(a, uint32(c)))
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	e = w
	f = base.F64_convert_i32_s(o)
	goto a
k:
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	if n <= l {
		goto e
	}
	goto d
i:
	z = *(*float64)(unsafe.Add(a, uint32(d)))
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	e = base.F64_convert_i32_s(q)
	f = z
	goto a
j:
	x = *(*float64)(unsafe.Add(a, uint32(c)))
	y = *(*float64)(unsafe.Add(a, uint32(d)))
	e = x
	f = y
	goto a
c:
	m.StepsLeft = b
	return 0
}
func Fn3466(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, c, h, d, i, j, k, l, n, o, p, q, r, s, t int32
	var u, v, w, x, e, f float64
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = l0 + g
	h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + h
	i = *(*int32)(unsafe.Add(a, uint32(d)+8))
	switch i - 4 {
	case 0:
		goto e
	case 1:
		goto f
	default:
	}
b:
	m.StepsLeft = b - 1
	q = Fn3459(m, l0, l1, d, c)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto g
	}
	m.StepsLeft = b
	return q
c:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+t)+8)) = 3
	m.StepsLeft = b
	return l1 + 28
d:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+s)+8)) = 2
	m.StepsLeft = b
	return l1 + 28
a:
	if base.F64_gt(e, f) != 0 {
		goto c
	}
	goto d
f:
	o = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch o - 4 {
	case 0:
		goto h
	case 1:
		goto i
	default:
		goto b
	}
e:
	j = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch j - 4 {
	case 0:
		goto j
	case 1:
	default:
		goto b
	}
	u = *(*float64)(unsafe.Add(a, uint32(c)))
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	e = u
	f = base.F64_convert_i32_s(n)
	goto a
j:
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	if l <= k {
		goto d
	}
	goto c
h:
	x = *(*float64)(unsafe.Add(a, uint32(d)))
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	e = base.F64_convert_i32_s(p)
	f = x
	goto a
i:
	v = *(*float64)(unsafe.Add(a, uint32(c)))
	w = *(*float64)(unsafe.Add(a, uint32(d)))
	e = v
	f = w
	goto a
g:
	m.StepsLeft = b
	return 0
}
func Fn3467(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, c, j, d, k, l, n, o, p, q, r, s, t, g, u, v int32
	var w, h int32
	var x, y, z, A, e, f float64
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = l0 + i
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + j
	k = *(*int32)(unsafe.Add(a, uint32(d)+8))
	switch k - 4 {
	case 0:
		goto f
	case 1:
		goto g
	default:
	}
b:
	m.StepsLeft = b - 1
	s = Fn3459(m, l0, l1, d, c)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto c
	}
	h = s
h:
	m.StepsLeft = b
	return h
d:
	m.StepsLeft = b
	return l1 + 56
e:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	u = int32(*(*uint8)(unsafe.Add(a, _consts[49])))
	if u != 1 {
		h = g
		goto h
	}
	m.StepsLeft = b - 1
	v = Fn3328(m, l0, g)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto c
	}
	m.StepsLeft = b
	return v
a:
	if base.F64_gt(e, f) != 0 {
		goto d
	}
	goto e
g:
	q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch q - 4 {
	case 0:
		goto i
	case 1:
		goto j
	default:
		goto b
	}
f:
	l = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch l - 4 {
	case 0:
		goto k
	case 1:
	default:
		goto b
	}
	x = *(*float64)(unsafe.Add(a, uint32(c)))
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	e = x
	f = base.F64_convert_i32_s(p)
	goto a
k:
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if o <= n {
		goto e
	}
	goto d
i:
	A = *(*float64)(unsafe.Add(a, uint32(d)))
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	e = base.F64_convert_i32_s(r)
	f = A
	goto a
j:
	y = *(*float64)(unsafe.Add(a, uint32(c)))
	z = *(*float64)(unsafe.Add(a, uint32(d)))
	e = y
	f = z
	goto a
c:
	m.StepsLeft = b
	return 0
}
func Fn3468(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, c, j, d, k, l, n, o, p, q, r, s, t, g, u, v int32
	var w, h int32
	var x, y, z, A, e, f float64
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = l0 + i
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + j
	k = *(*int32)(unsafe.Add(a, uint32(d)+8))
	switch k - 4 {
	case 0:
		goto f
	case 1:
		goto g
	default:
	}
b:
	m.StepsLeft = b - 1
	s = Fn3459(m, l0, l1, d, c)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto c
	}
	h = s
h:
	m.StepsLeft = b
	return h
d:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	u = int32(*(*uint8)(unsafe.Add(a, _consts[49])))
	if u != 1 {
		h = g
		goto h
	}
	m.StepsLeft = b - 1
	v = Fn3328(m, l0, g)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto c
	}
	m.StepsLeft = b
	return v
e:
	m.StepsLeft = b
	return l1 + 56
a:
	if base.F64_gt(e, f) != 0 {
		goto d
	}
	goto e
g:
	q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch q - 4 {
	case 0:
		goto i
	case 1:
		goto j
	default:
		goto b
	}
f:
	l = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch l - 4 {
	case 0:
		goto k
	case 1:
	default:
		goto b
	}
	x = *(*float64)(unsafe.Add(a, uint32(c)))
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	e = x
	f = base.F64_convert_i32_s(p)
	goto a
k:
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if o <= n {
		goto e
	}
	goto d
i:
	A = *(*float64)(unsafe.Add(a, uint32(d)))
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	e = base.F64_convert_i32_s(r)
	f = A
	goto a
j:
	y = *(*float64)(unsafe.Add(a, uint32(c)))
	z = *(*float64)(unsafe.Add(a, uint32(d)))
	e = y
	f = z
	goto a
c:
	m.StepsLeft = b
	return 0
}
func Fn3471(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, c, d, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w, e, f float64
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = l0 + g
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = *(*int32)(unsafe.Add(a, uint32(d)+8))
	switch h - 4 {
	case 0:
		goto e
	case 1:
		goto f
	default:
	}
b:
	m.StepsLeft = b - 1
	p = Fn3470(m, l0, l1, d, c)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto g
	}
	m.StepsLeft = b
	return p
c:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+s)+8)) = 3
	m.StepsLeft = b
	return l1 + 28
d:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+r)+8)) = 2
	m.StepsLeft = b
	return l1 + 28
a:
	if base.F64_ge(e, f) != 0 {
		goto c
	}
	goto d
f:
	n = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch n - 4 {
	case 0:
		goto h
	case 1:
		goto i
	default:
		goto b
	}
e:
	i = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch i - 4 {
	case 0:
		goto j
	case 1:
	default:
		goto b
	}
	t = *(*float64)(unsafe.Add(a, uint32(c)))
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	e = t
	f = base.F64_convert_i32_s(l)
	goto a
j:
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if k < j {
		goto d
	}
	goto c
h:
	w = *(*float64)(unsafe.Add(a, uint32(d)))
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	e = base.F64_convert_i32_s(o)
	f = w
	goto a
i:
	u = *(*float64)(unsafe.Add(a, uint32(c)))
	v = *(*float64)(unsafe.Add(a, uint32(d)))
	e = u
	f = v
	goto a
g:
	m.StepsLeft = b
	return 0
}
func Fn3472(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, c, d, j, k, l, n, o, p, q, r, s, g, t, u, v int32
	var h int32
	var w, x, y, z, e, f float64
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = l0 + i
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = *(*int32)(unsafe.Add(a, uint32(d)+8))
	switch j - 4 {
	case 0:
		goto f
	case 1:
		goto g
	default:
	}
b:
	m.StepsLeft = b - 1
	r = Fn3470(m, l0, l1, d, c)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto c
	}
	h = r
h:
	m.StepsLeft = b
	return h
d:
	m.StepsLeft = b
	return l1 + 56
e:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	t = int32(*(*uint8)(unsafe.Add(a, _consts[49])))
	if t != 1 {
		h = g
		goto h
	}
	m.StepsLeft = b - 1
	u = Fn3328(m, l0, g)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto c
	}
	m.StepsLeft = b
	return u
a:
	if base.F64_ge(e, f) != 0 {
		goto d
	}
	goto e
g:
	p = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch p - 4 {
	case 0:
		goto i
	case 1:
		goto j
	default:
		goto b
	}
f:
	k = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch k - 4 {
	case 0:
		goto k
	case 1:
	default:
		goto b
	}
	w = *(*float64)(unsafe.Add(a, uint32(c)))
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	e = w
	f = base.F64_convert_i32_s(o)
	goto a
k:
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	if n < l {
		goto e
	}
	goto d
i:
	z = *(*float64)(unsafe.Add(a, uint32(d)))
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	e = base.F64_convert_i32_s(q)
	f = z
	goto a
j:
	x = *(*float64)(unsafe.Add(a, uint32(c)))
	y = *(*float64)(unsafe.Add(a, uint32(d)))
	e = x
	f = y
	goto a
c:
	m.StepsLeft = b
	return 0
}
func Fn3473(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, c, d, j, k, l, n, o, p, q, r, s, g, t, u, v int32
	var h int32
	var w, x, y, z, e, f float64
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = l0 + i
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = *(*int32)(unsafe.Add(a, uint32(d)+8))
	switch j - 4 {
	case 0:
		goto f
	case 1:
		goto g
	default:
	}
b:
	m.StepsLeft = b - 1
	r = Fn3470(m, l0, l1, d, c)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto c
	}
	h = r
h:
	m.StepsLeft = b
	return h
d:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	t = int32(*(*uint8)(unsafe.Add(a, _consts[49])))
	if t != 1 {
		h = g
		goto h
	}
	m.StepsLeft = b - 1
	u = Fn3328(m, l0, g)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto c
	}
	m.StepsLeft = b
	return u
e:
	m.StepsLeft = b
	return l1 + 56
a:
	if base.F64_ge(e, f) != 0 {
		goto d
	}
	goto e
g:
	p = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch p - 4 {
	case 0:
		goto i
	case 1:
		goto j
	default:
		goto b
	}
f:
	k = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch k - 4 {
	case 0:
		goto k
	case 1:
	default:
		goto b
	}
	w = *(*float64)(unsafe.Add(a, uint32(c)))
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	e = w
	f = base.F64_convert_i32_s(o)
	goto a
k:
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	if n < l {
		goto e
	}
	goto d
i:
	z = *(*float64)(unsafe.Add(a, uint32(d)))
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	e = base.F64_convert_i32_s(q)
	f = z
	goto a
j:
	x = *(*float64)(unsafe.Add(a, uint32(c)))
	y = *(*float64)(unsafe.Add(a, uint32(d)))
	e = x
	f = y
	goto a
c:
	m.StepsLeft = b
	return 0
}
func Fn3474(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, g, d, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w, e, f float64
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + g
	h = *(*int32)(unsafe.Add(a, uint32(d)+8))
	switch h - 4 {
	case 0:
		goto e
	case 1:
		goto f
	default:
	}
b:
	m.StepsLeft = b - 1
	p = Fn3470(m, l0, l1, d, c)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto g
	}
	m.StepsLeft = b
	return p
c:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+s)+8)) = 3
	m.StepsLeft = b
	return l1 + 28
d:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+r)+8)) = 2
	m.StepsLeft = b
	return l1 + 28
a:
	if base.F64_ge(e, f) != 0 {
		goto c
	}
	goto d
f:
	n = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch n - 4 {
	case 0:
		goto h
	case 1:
		goto i
	default:
		goto b
	}
e:
	i = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch i - 4 {
	case 0:
		goto j
	case 1:
	default:
		goto b
	}
	t = *(*float64)(unsafe.Add(a, uint32(c)))
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	e = t
	f = base.F64_convert_i32_s(l)
	goto a
j:
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if k < j {
		goto d
	}
	goto c
h:
	w = *(*float64)(unsafe.Add(a, uint32(d)))
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	e = base.F64_convert_i32_s(o)
	f = w
	goto a
i:
	u = *(*float64)(unsafe.Add(a, uint32(c)))
	v = *(*float64)(unsafe.Add(a, uint32(d)))
	e = u
	f = v
	goto a
g:
	m.StepsLeft = b
	return 0
}
func Fn3475(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, i, d, j, k, l, n, o, p, q, r, s, g, t, u, v int32
	var h int32
	var w, x, y, z, e, f float64
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + i
	j = *(*int32)(unsafe.Add(a, uint32(d)+8))
	switch j - 4 {
	case 0:
		goto f
	case 1:
		goto g
	default:
	}
b:
	m.StepsLeft = b - 1
	r = Fn3470(m, l0, l1, d, c)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto c
	}
	h = r
h:
	m.StepsLeft = b
	return h
d:
	m.StepsLeft = b
	return l1 + 56
e:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	t = int32(*(*uint8)(unsafe.Add(a, _consts[49])))
	if t != 1 {
		h = g
		goto h
	}
	m.StepsLeft = b - 1
	u = Fn3328(m, l0, g)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto c
	}
	m.StepsLeft = b
	return u
a:
	if base.F64_ge(e, f) != 0 {
		goto d
	}
	goto e
g:
	p = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch p - 4 {
	case 0:
		goto i
	case 1:
		goto j
	default:
		goto b
	}
f:
	k = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch k - 4 {
	case 0:
		goto k
	case 1:
	default:
		goto b
	}
	w = *(*float64)(unsafe.Add(a, uint32(c)))
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	e = w
	f = base.F64_convert_i32_s(o)
	goto a
k:
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	if n < l {
		goto e
	}
	goto d
i:
	z = *(*float64)(unsafe.Add(a, uint32(d)))
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	e = base.F64_convert_i32_s(q)
	f = z
	goto a
j:
	x = *(*float64)(unsafe.Add(a, uint32(c)))
	y = *(*float64)(unsafe.Add(a, uint32(d)))
	e = x
	f = y
	goto a
c:
	m.StepsLeft = b
	return 0
}
func Fn3476(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, i, d, j, k, l, n, o, p, q, r, s, g, t, u, v int32
	var h int32
	var w, x, y, z, e, f float64
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + i
	j = *(*int32)(unsafe.Add(a, uint32(d)+8))
	switch j - 4 {
	case 0:
		goto f
	case 1:
		goto g
	default:
	}
b:
	m.StepsLeft = b - 1
	r = Fn3470(m, l0, l1, d, c)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto c
	}
	h = r
h:
	m.StepsLeft = b
	return h
d:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	t = int32(*(*uint8)(unsafe.Add(a, _consts[49])))
	if t != 1 {
		h = g
		goto h
	}
	m.StepsLeft = b - 1
	u = Fn3328(m, l0, g)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto c
	}
	m.StepsLeft = b
	return u
e:
	m.StepsLeft = b
	return l1 + 56
a:
	if base.F64_ge(e, f) != 0 {
		goto d
	}
	goto e
g:
	p = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch p - 4 {
	case 0:
		goto i
	case 1:
		goto j
	default:
		goto b
	}
f:
	k = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch k - 4 {
	case 0:
		goto k
	case 1:
	default:
		goto b
	}
	w = *(*float64)(unsafe.Add(a, uint32(c)))
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	e = w
	f = base.F64_convert_i32_s(o)
	goto a
k:
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	if n < l {
		goto e
	}
	goto d
i:
	z = *(*float64)(unsafe.Add(a, uint32(d)))
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	e = base.F64_convert_i32_s(q)
	f = z
	goto a
j:
	x = *(*float64)(unsafe.Add(a, uint32(c)))
	y = *(*float64)(unsafe.Add(a, uint32(d)))
	e = x
	f = y
	goto a
c:
	m.StepsLeft = b
	return 0
}
func Fn3477(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, c, h, d, i, j, k, l, n, o, p, q, r, s, t int32
	var u, v, w, x, e, f float64
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = l0 + g
	h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + h
	i = *(*int32)(unsafe.Add(a, uint32(d)+8))
	switch i - 4 {
	case 0:
		goto e
	case 1:
		goto f
	default:
	}
b:
	m.StepsLeft = b - 1
	q = Fn3470(m, l0, l1, d, c)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto g
	}
	m.StepsLeft = b
	return q
c:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+t)+8)) = 3
	m.StepsLeft = b
	return l1 + 28
d:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+s)+8)) = 2
	m.StepsLeft = b
	return l1 + 28
a:
	if base.F64_ge(e, f) != 0 {
		goto c
	}
	goto d
f:
	o = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch o - 4 {
	case 0:
		goto h
	case 1:
		goto i
	default:
		goto b
	}
e:
	j = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch j - 4 {
	case 0:
		goto j
	case 1:
	default:
		goto b
	}
	u = *(*float64)(unsafe.Add(a, uint32(c)))
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	e = u
	f = base.F64_convert_i32_s(n)
	goto a
j:
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	if l < k {
		goto d
	}
	goto c
h:
	x = *(*float64)(unsafe.Add(a, uint32(d)))
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	e = base.F64_convert_i32_s(p)
	f = x
	goto a
i:
	v = *(*float64)(unsafe.Add(a, uint32(c)))
	w = *(*float64)(unsafe.Add(a, uint32(d)))
	e = v
	f = w
	goto a
g:
	m.StepsLeft = b
	return 0
}
func Fn3478(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, c, j, d, k, l, n, o, p, q, r, s, t, g, u, v int32
	var w, h int32
	var x, y, z, A, e, f float64
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = l0 + i
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + j
	k = *(*int32)(unsafe.Add(a, uint32(d)+8))
	switch k - 4 {
	case 0:
		goto f
	case 1:
		goto g
	default:
	}
b:
	m.StepsLeft = b - 1
	s = Fn3470(m, l0, l1, d, c)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto c
	}
	h = s
h:
	m.StepsLeft = b
	return h
d:
	m.StepsLeft = b
	return l1 + 56
e:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	u = int32(*(*uint8)(unsafe.Add(a, _consts[49])))
	if u != 1 {
		h = g
		goto h
	}
	m.StepsLeft = b - 1
	v = Fn3328(m, l0, g)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto c
	}
	m.StepsLeft = b
	return v
a:
	if base.F64_ge(e, f) != 0 {
		goto d
	}
	goto e
g:
	q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch q - 4 {
	case 0:
		goto i
	case 1:
		goto j
	default:
		goto b
	}
f:
	l = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch l - 4 {
	case 0:
		goto k
	case 1:
	default:
		goto b
	}
	x = *(*float64)(unsafe.Add(a, uint32(c)))
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	e = x
	f = base.F64_convert_i32_s(p)
	goto a
k:
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if o < n {
		goto e
	}
	goto d
i:
	A = *(*float64)(unsafe.Add(a, uint32(d)))
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	e = base.F64_convert_i32_s(r)
	f = A
	goto a
j:
	y = *(*float64)(unsafe.Add(a, uint32(c)))
	z = *(*float64)(unsafe.Add(a, uint32(d)))
	e = y
	f = z
	goto a
c:
	m.StepsLeft = b
	return 0
}
func Fn3479(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, c, j, d, k, l, n, o, p, q, r, s, t, g, u, v int32
	var w, h int32
	var x, y, z, A, e, f float64
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = l0 + i
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + j
	k = *(*int32)(unsafe.Add(a, uint32(d)+8))
	switch k - 4 {
	case 0:
		goto f
	case 1:
		goto g
	default:
	}
b:
	m.StepsLeft = b - 1
	s = Fn3470(m, l0, l1, d, c)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto c
	}
	h = s
h:
	m.StepsLeft = b
	return h
d:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	u = int32(*(*uint8)(unsafe.Add(a, _consts[49])))
	if u != 1 {
		h = g
		goto h
	}
	m.StepsLeft = b - 1
	v = Fn3328(m, l0, g)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto c
	}
	m.StepsLeft = b
	return v
e:
	m.StepsLeft = b
	return l1 + 56
a:
	if base.F64_ge(e, f) != 0 {
		goto d
	}
	goto e
g:
	q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch q - 4 {
	case 0:
		goto i
	case 1:
		goto j
	default:
		goto b
	}
f:
	l = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch l - 4 {
	case 0:
		goto k
	case 1:
	default:
		goto b
	}
	x = *(*float64)(unsafe.Add(a, uint32(c)))
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	e = x
	f = base.F64_convert_i32_s(p)
	goto a
k:
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if o < n {
		goto e
	}
	goto d
i:
	A = *(*float64)(unsafe.Add(a, uint32(d)))
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	e = base.F64_convert_i32_s(r)
	f = A
	goto a
j:
	y = *(*float64)(unsafe.Add(a, uint32(c)))
	z = *(*float64)(unsafe.Add(a, uint32(d)))
	e = y
	f = z
	goto a
c:
	m.StepsLeft = b
	return 0
}
func Fn3488(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, d, l, c, n, o, g, p, q, r, s, i, t, f, u, e int32
	var v, j, w, x, y, h, z, A int32
	var B, C int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d = l0 + k
	l = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + l
	n = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if n == 0 {
		h = c
		goto b
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if o == 10 {
		goto d
	}
	f = c
e:
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	B = *(*int64)(unsafe.Add(a, uint32(d)+4))
	*(*int64)(unsafe.Add(a, uint32(f)+4)) = B
	e = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = u
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	j = v - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	if j == 0 {
		goto f
	}
	x = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if x&-1008 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4665(m, e)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto c
	}
a:
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return A + 28
b:
	C = *(*int64)(unsafe.Add(a, uint32(d)))
	z = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = z
	*(*int64)(unsafe.Add(a, uint32(h))) = C
	goto a
d:
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	p = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if p != 0 {
		goto g
	}
	i = g + 8
	t = int32(*(*uint8)(unsafe.Add(a, uint32(g)+17)))
	if t == 0 {
		h = i
		goto b
	}
	f = i
	goto e
g:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	r = *(*int32)(unsafe.Add(a, uint32(q)+4))
	m.StepsLeft = b - 1
	Fn3309(m, c, d, 2, int32(uint32(r)>>31))
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s == 0 {
		goto a
	}
c:
	m.StepsLeft = b
	return 0
f:
	m.StepsLeft = b - 1
	Fn4681(m, e)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto c
	}
	goto a
	goto a
}
func Fn3496(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, d, c, j, k, l, n, o, p, q, r, g, s, t, e, u int32
	var v, w, h, x, y, z, f int32
	i = m.G0
	d = i - 16
	m.G0 = d
	c = l1
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	j = int32(*(*uint8)(unsafe.Add(b, uint32(c)+8)))
	switch j - 4 {
	case 0:
		goto g
	default:
	case 2:
		goto h
	case 6:
		goto i
	}
	m.StepsLeft = a - 1
	o = Fn3301(m, l0, c, d+8, l2)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	switch o - 4 {
	case 0:
		goto j
	default:
	case 2:
		goto k
	}
	f = 0
b:
	m.G0 = d + 16
	m.StepsLeft = a
	return f
c:
	u = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+8)))
	if u&4 == 0 {
		goto d
	}
	v = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	if uint32(v) <= uint32(e) {
		goto d
	}
	w = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	h = w + e<<4
	x = int32(*(*uint8)(unsafe.Add(b, uint32(h)+8)))
	if x != 0 {
		f = h
		goto b
	}
d:
	m.StepsLeft = a - 1
	y = Fn4590(m, l0, e)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	f = y
	goto b
e:
	m.StepsLeft = a - 1
	s = Fn4577(m, l0, g)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	f = s
	goto b
i:
	n = *(*int32)(unsafe.Add(b, uint32(c)))
	c = n + 8
	goto f
h:
	l = *(*int32)(unsafe.Add(b, uint32(c)))
	g = l
	goto e
g:
	k = *(*int32)(unsafe.Add(b, uint32(c)))
	e = k
	goto c
j:
	r = *(*int32)(unsafe.Add(b, uint32(d)+8))
	e = r
	goto c
k:
	q = *(*int32)(unsafe.Add(b, uint32(d)+8))
	g = q
	goto e
a:
	m.StepsLeft = a
	return 0
}
func Fn3558(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, j, c, k, o, f, l, p, q, d, r, s, t, u, e, v int32
	var g, w, x, h, n, y, z int32
	_ = t
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + j
	k = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if k != 10 {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	l = f + 8
	p = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if p == 0 {
		d = l
		goto a
	}
	m.StepsLeft = b - 1
	Fn3555(m, f, i, l1, l0)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	e = l
e:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if v == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)))
	w = *(*int32)(unsafe.Add(a, uint32(e)+4))
	x = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	h = l0 + x
	n = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(h))) = g
	if n&65280 == 0 {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = y + 1
c:
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return z + 28
a:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	s = *(*int32)(unsafe.Add(a, uint32(r<<2)+uint32(_consts[55])))
	m.StepsLeft = b - 1
	t = m.T0[s].(func(*base.Module, int32, int32, int32) int32)(m, d, d, i)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	e = d
	goto e
d:
	if k != 0 {
		d = c
		goto a
	}
	m.StepsLeft = b - 1
	Fn3305(m, j, l0)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
		d = c
		goto a
	}
b:
	m.StepsLeft = b
	return 0
}
func Fn3601(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, c, r, s, g, h, i, t, u, j, v, d, w, x, k, y int32
	var z, e, A, l, B, n, C, D, E, f, F, o, G, p, H, I int32
	var J int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + q
	r = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if r == 12 {
		goto d
	}
	g = c
e:
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	i = l0 + h
	t = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if t != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn3305(m, h, l0)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	j = 13689280
g:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	d = l0 + v
	w = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if w == 12 {
		goto h
	}
	k = d
i:
	m.StepsLeft = b - 1
	Fn3599(m, g, j, k, l1, l0)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = l0 + z
	A = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if A == 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	B = *(*int32)(unsafe.Add(a, uint32(l)))
	n = B - 1
	*(*int32)(unsafe.Add(a, uint32(l))) = n
	if n != 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = b - 1
	Fn4681(m, C)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
b:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	f = l0 + E
	F = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	if F == 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	G = *(*int32)(unsafe.Add(a, uint32(o)))
	p = G - 1
	*(*int32)(unsafe.Add(a, uint32(o))) = p
	if p != 0 {
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	m.StepsLeft = b - 1
	Fn4681(m, H)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
c:
	J = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return J + 56
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	g = s
	goto e
f:
	j = i
	goto g
a:
	m.StepsLeft = b
	return 0
h:
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	k = x
	goto i
}
func Fn3779(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, d, c, r, s, g, i, j, t, k, l, u, n, h, v, w int32
	var x, y, o, e, z, A, B, C, D, p, E, F, G, f int32
	var H int64
	q = m.G0
	d = q - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if r == 7 {
		goto e
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if k == 10 {
		goto f
	}
	n = c
	h = k
g:
	switch h {
	case 0:
		o = 8599186
		goto c
	default:
	case 2:
		goto h
	case 3:
		goto i
	case 8:
		goto j
	}
	m.StepsLeft = b - 1
	y = Fn668(m, h)
	a = m.M
	b = m.StepsLeft
	e = y
a:
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	m.StepsLeft = b - 1
	Fn4499(m, 2, 8580802, d)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto d
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+A)+8)) = 0
	B = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+B)+12)) = -1
	C = *(*int32)(unsafe.Add(a, _consts[29]))
	if C != 0 {
		goto k
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	E = int32(*(*uint8)(unsafe.Add(a, _consts[49])))
	if E != 1 {
		f = p
		goto b
	}
	m.StepsLeft = b - 1
	F = Fn3328(m, l0, p)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto d
	}
	f = F
b:
	m.G0 = d + 16
	m.StepsLeft = b
	return f
e:
	H = *(*int64)(unsafe.Add(a, uint32(c)))
	s = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	g = l0 + s
	i = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = i
	*(*int64)(unsafe.Add(a, uint32(g))) = H
	if i&65280 != 0 {
		goto l
	}
m:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 0
	f = l1 + 28
	goto b
l:
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	t = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = t + 1
	goto m
f:
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l)+16)))
	n = l + 8
	h = u
	goto g
c:
	e = o
	goto a
i:
	o = 8641412
	goto c
h:
	e = 8654103
	goto a
j:
	v = *(*int32)(unsafe.Add(a, uint32(n)))
	w = *(*int32)(unsafe.Add(a, uint32(v)+16))
	x = *(*int32)(unsafe.Add(a, uint32(w)+4))
	e = x + 16
	goto a
d:
	m.StepsLeft = b
	return 0
k:
	D = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = D
	goto b
}
func Fn3967(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, d, g, n, h, o, i, c, j, p, q, e, f, r, k, s int32
	var t int64
	if l1 == 0 {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if l != 10 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if d == 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if g == 0 {
		goto a
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if n == 1 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(h)+27)))
	if o != 2 {
		goto a
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(h)+24)))
	if base.B2i32(3 <= uint32(i-129))&base.B2i32(i != 60) != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	if j == 1 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = j - 1
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = *(*int32)(unsafe.Add(a, uint32(e)+8))
	r = *(*int32)(unsafe.Add(a, uint32(e)+12))
	k = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	if k&65280 == 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = s + 1
a:
	m.StepsLeft = b
	return
b:
	t = *(*int64)(unsafe.Add(a, uint32(c)+8))
	p = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = p
	*(*int64)(unsafe.Add(a, uint32(l1))) = t
	m.StepsLeft = b - 1
	Fn5010(m, c)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q == 0 {
		m.StepsLeft = b
		return
	}
	m.StepsLeft = b
	return
}
func Fn4021(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, f, o, p, q, r, c, s, t, u, d, g, v, w, j, k int32
	var x, h, l, y, e, z, i int32
	var A int64
	n = m.G0
	f = n - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	r = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.StepsLeft = b - 1
	c = Fn3324(m, l0+4, p, f+12, q+r)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if c == 0 {
		goto d
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + u
	g = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if g == 0 {
		goto e
	}
	if g&65280 == 0 {
		e = d
		goto b
	}
	if g&255 == 10 {
		goto f
	}
	h = d
g:
	l = *(*int32)(unsafe.Add(a, uint32(h)))
	y = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = y + 1
	e = h
b:
	A = *(*int64)(unsafe.Add(a, uint32(e)))
	z = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = z
	*(*int64)(unsafe.Add(a, uint32(c))) = A
	i = l1 + 28
c:
	m.G0 = f + 16
	m.StepsLeft = b
	return i
a:
	m.StepsLeft = b
	return 0
d:
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = t
	goto c
e:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	m.StepsLeft = b - 1
	Fn3299(m, l0)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = w + 28
	goto c
f:
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	k = j + 8
	x = int32(*(*uint8)(unsafe.Add(a, uint32(j)+17)))
	if x == 0 {
		e = k
		goto b
	}
	h = k
	goto g
}
func Fn4053(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, e, o, c, p, q, r, s, t, u, v, w, x, y, z, A int32
	var f, i, j, B, k, g, C, D, E, F, h, G, H, I, J, K int32
	var d, L, N, O, l int32
	n = m.G0
	e = n - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = l0 + o
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch p {
	case 0:
		goto f
	default:
		f = c
	case 6:
		goto g
	case 7:
		goto h
	case 8:
		goto i
	case 10:
		goto j
	}
k:
	i = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if i == 10 {
		goto l
	}
	k = f
	g = i
m:
	if g == 0 {
		goto n
	}
	if g == 8 {
		goto o
	}
	m.StepsLeft = b - 1
	F = Fn668(m, g)
	a = m.M
	b = m.StepsLeft
	h = F
c:
	*(*int32)(unsafe.Add(a, uint32(e))) = h
	m.StepsLeft = b - 1
	Fn4505(m, 0, 8680201, e)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
d:
	O = *(*int32)(unsafe.Add(a, uint32(l0)))
	l = O
p:
	m.G0 = e + 16
	m.StepsLeft = b
	return l
b:
	if d == 0 {
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = L
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d
	N = *(*int32)(unsafe.Add(a, uint32(l0)))
	l = N + 28
	goto p
g:
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	I = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	J = Fn4051(m, H, I)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	d = J
	goto b
f:
	m.StepsLeft = b - 1
	Fn3298(m, l0)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, _consts[29]))
	if A != 0 {
		goto d
	}
	f = 13689280
	goto k
j:
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	c = y + 8
	goto e
h:
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	v = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	w = Fn4049(m, u, v)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	d = w
	goto b
i:
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	r = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	s = Fn4052(m, q, r)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t == 0 {
		d = s
		goto b
	}
a:
	m.StepsLeft = b
	return 0
l:
	j = *(*int32)(unsafe.Add(a, uint32(f)))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	k = j + 8
	g = B
	goto m
n:
	h = 8599186
	goto c
o:
	C = *(*int32)(unsafe.Add(a, uint32(k)))
	D = *(*int32)(unsafe.Add(a, uint32(C)+16))
	E = *(*int32)(unsafe.Add(a, uint32(D)+4))
	h = E + 16
	goto c
}
func Fn4057(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	a := m.M
	var b, d, F, n, e, G, i, h, f, H, I, o, J, K, p, j int32
	var q, L, r, g, s, t, u, v, w, x, y, z, A, N, O, B int32
	var k, C, D, l, P, Q, E, R int32
	var S int64
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	F = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l0
	n = *(*int32)(unsafe.Add(a, uint32(d)+68))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	e = *(*int32)(unsafe.Add(a, uint32(b)+28))
	G = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(G) < uint32(e) {
		goto c
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	if O&1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = n + e*28
a:
	B = *(*int32)(unsafe.Add(a, uint32(d)+60))
	if uint32(e) < uint32(B) {
		goto d
	}
e:
	l = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if l&1 != 0 {
		goto f
	}
	E = l
g:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = E
	*(*int32)(unsafe.Add(a, _consts[54])) = b
	R = *(*int32)(unsafe.Add(a, uint32(b)))
	m.StepsLeft = c
	return R | 1
c:
	i = *(*int32)(unsafe.Add(a, uint32(b)+28))
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	f = *(*int32)(unsafe.Add(a, uint32(h)+20))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(h)+5)))
	if H&1 == 0 {
		goto h
	}
i:
	o = i << 4
	J = *(*int32)(unsafe.Add(a, uint32(h)+44))
	K = *(*int32)(unsafe.Add(a, uint32(h)+60))
	p = J + K
	if f == p {
		goto j
	}
	g = b + o
	s = 0
	t = f - i
k:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	u = g + (p-f)<<4
	v = 40
	w = g + v
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(u+v))) = x
	y = 32
	S = *(*int64)(unsafe.Add(a, uint32(g+y)))
	*(*int64)(unsafe.Add(a, uint32(u+y))) = S
	*(*int32)(unsafe.Add(a, uint32(w))) = 0
	z = s | x
	A = t + 1
	if A != 0 {
		g = g - 16
		s = z
		t = A
		goto k
	}
	if z&65280 == 0 {
		goto b
	}
l:
	N = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = N | 524288
b:
	goto a
h:
	I = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = I + f*28
	goto i
j:
	j = b + o + 41
	q = f - i
m:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if L != 0 {
		goto l
	}
	r = q + 1
	if r != 0 {
		j = j - 16
		q = r
		goto m
	}
	goto b
d:
	k = e<<4 + b + 56
	C = e - B
n:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = 0
	D = C + 1
	if D != 0 {
		k = k + 16
		C = D
		goto n
	}
	goto e
f:
	P = *(*int32)(unsafe.Add(a, _consts[56]))
	Q = *(*int32)(unsafe.Add(a, uint32(P+l)))
	E = Q
	goto g
}
func Fn4103(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, n, c, o, e, p, f, q, r, s, t, d, g, u, h, v int32
	var i, w, j, k, x, y int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	l = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	n = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = l0 + n
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if o == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	f = p - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = f
	if f != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn4681(m, q)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto c
	}
a:
	s = *(*int32)(unsafe.Add(a, _consts[29]))
	if s != 0 {
		goto d
	}
	d = l & 1
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if g != 18 {
		goto e
	}
	if d != 0 {
		goto f
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	v = int32(*(*uint8)(unsafe.Add(a, _consts[49])))
	if v != 1 {
		j = h
		goto b
	}
	k = h
g:
	m.StepsLeft = b - 1
	x = Fn3328(m, l0, k)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y == 0 {
		m.StepsLeft = b
		return x
	}
c:
	m.StepsLeft = b
	return 0
d:
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return t
b:
	m.StepsLeft = b
	return j
h:
	if d == 0 {
		goto i
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	w = int32(*(*uint8)(unsafe.Add(a, _consts[49])))
	if w == 1 {
		k = i
		goto g
	}
	j = i
	goto b
e:
	if g == 34 {
		goto h
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+u)+8)) = d | 2
	m.StepsLeft = b
	return l1 + 28
f:
	m.StepsLeft = b
	return l1 + 56
i:
	m.StepsLeft = b
	return l1 + 56
}
func Fn4108(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, n, o, f, c, p, q, r, d, s, t, u, g, v, h, i int32
	var w, j, x, k, l, y, z int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	n = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	c = f & 1
	p = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	q = *(*int32)(unsafe.Add(a, uint32(e)+20))
	r = *(*int32)(unsafe.Add(a, uint32(q)+40))
	m.StepsLeft = b - 1
	d = m.T0[r].(func(*base.Module, int32, int32, int32, int32) int32)(m, e, o, c, p+f&-2)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, _consts[29]))
	if t != 0 {
		goto c
	}
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if g != 18 {
		goto d
	}
	if d != c {
		goto e
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	w = int32(*(*uint8)(unsafe.Add(a, _consts[49])))
	if w != 1 {
		k = i
		goto a
	}
	l = i
f:
	m.StepsLeft = b - 1
	y = Fn3328(m, l0, l)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z == 0 {
		m.StepsLeft = b
		return y
	}
b:
	m.StepsLeft = b
	return 0
c:
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return u
a:
	m.StepsLeft = b
	return k
g:
	if d == c {
		goto h
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	x = int32(*(*uint8)(unsafe.Add(a, _consts[49])))
	if x == 1 {
		l = j
		goto f
	}
	k = j
	goto a
d:
	if g == 34 {
		goto g
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if d == c {
		goto i
	}
	h = 3
j:
	*(*int32)(unsafe.Add(a, uint32(l0+v)+8)) = h
	m.StepsLeft = b
	return l1 + 28
i:
	h = 2
	goto j
e:
	m.StepsLeft = b
	return l1 + 56
h:
	m.StepsLeft = b
	return l1 + 56
}
func Fn4148(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var b, j, k, l, n, o, d, e, p, f, q, r, g, h, s, t int32
	var u, i int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(b)+196)))
	if j&2 != 0 {
		goto c
	}
	m.StepsLeft = c - 1
	Fn4682(m, b+56)
	a = m.M
	c = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn4682(m, b+72)
	a = m.M
	c = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 1
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	p = *(*int32)(unsafe.Add(a, uint32(d)+4))
	f = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = e
	if f&65280 != 0 {
		goto d
	}
	g = f
e:
	if g&255 != 4 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+72))
	s = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if h <= s {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = h
b:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if t != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
g:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	m.StepsLeft = c
	return 1
c:
	m.StepsLeft = c - 1
	k = Fn4136(m, l0, l1)
	a = m.M
	c = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		m.StepsLeft = c
		return k
	}
a:
	m.StepsLeft = c
	return 0
d:
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = q + 1
	r = int32(*(*uint8)(unsafe.Add(a, uint32(b)+80)))
	g = r
	goto e
f:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	i = l0 + u
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = i
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 1
	goto g
}
func Fn4165(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, h, e, i, j, k, d, l, n, o, f, p, q, r, g, s int32
	var t, u, v int32
	var w int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(c)+196)))
	if h&2 != 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if l == 7 {
		goto d
	}
	g = 0
	m.StepsLeft = b - 1
	Fn4505(m, g, 8497193, g)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if t&6 == 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+u)+8)) = 0
a:
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return v
c:
	e = 0
	m.StepsLeft = b - 1
	Fn4505(m, e, 8521143, e)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if j&6 == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+k)+8)) = 0
	goto a
b:
	m.StepsLeft = b
	return 0
d:
	w = *(*int64)(unsafe.Add(a, uint32(d)))
	n = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = n
	*(*int64)(unsafe.Add(a, uint32(c)+112)) = w
	o = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if o != 0 {
		goto e
	}
f:
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = 0
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if q != 0 {
		goto g
	}
h:
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	m.StepsLeft = b
	return 1
e:
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = p + 1
	goto f
g:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+r)+8)) = 1
	goto h
}
func Fn4231(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, e, d, n, o, p, q, r, c, s, t, f, u, g, h, v int32
	var i, w, j, k, x, y int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	l = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = l0 + l
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if n == 7 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4225(m, d, e, l0)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	c = 0
d:
	s = *(*int32)(unsafe.Add(a, _consts[29]))
	if s != 0 {
		goto e
	}
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if f != 18 {
		goto f
	}
	if c != 0 {
		goto g
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	v = int32(*(*uint8)(unsafe.Add(a, _consts[49])))
	if v != 1 {
		j = h
		goto b
	}
	k = h
h:
	m.StepsLeft = b - 1
	x = Fn3328(m, l0, k)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	m.StepsLeft = b
	return x
c:
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	p = Fn4224(m, o, e, l0)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q == 0 {
		c = p
		goto d
	}
a:
	m.StepsLeft = b
	return 0
e:
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return t
b:
	m.StepsLeft = b
	return j
i:
	if c == 0 {
		goto j
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	w = int32(*(*uint8)(unsafe.Add(a, _consts[49])))
	if w == 1 {
		k = i
		goto h
	}
	j = i
	goto b
f:
	if f == 34 {
		goto i
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if c != 0 {
		goto k
	}
	g = 2
l:
	*(*int32)(unsafe.Add(a, uint32(l0+u)+8)) = g
	m.StepsLeft = b
	return l1 + 28
k:
	g = 3
	goto l
g:
	m.StepsLeft = b
	return l1 + 56
j:
	m.StepsLeft = b
	return l1 + 56
}
func Fn4235(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, I, c, e, s, d, t, J, K, j, k, L, u, l, v, f int32
	var g, N, w, O, P, x, n, y, o, z, Q, R, S, T, h, U int32
	var V, W, A, X, B, Y, C, D, i, Z, aa, p, q, ab, E, ac int32
	var ad, F, ae, G, af, ag, r int32
	_ = J
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = *(*int32)(unsafe.Add(a, uint32(I)))
	e = l0 + H
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	switch (s<<7 | int32(uint32(s)>>1)) & 255 {
	case 0:
		goto k
	default:
	case 2:
		goto l
	case 3:
		goto m
	case 5:
		goto n
	}
o:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	F = l1 + ad
	ae = int32(*(*uint8)(unsafe.Add(a, _consts[49])))
	if ae != 1 {
		r = F
		goto d
	}
	G = F
p:
	m.StepsLeft = b - 1
	af = Fn3328(m, l0, G)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto e
	}
	r = af
d:
	m.StepsLeft = b
	return r
f:
	if q == 0 {
		goto o
	}
	ab = *(*int32)(unsafe.Add(a, uint32(q)))
	E = l1 + ab
	ac = int32(*(*uint8)(unsafe.Add(a, _consts[49])))
	if ac == 1 {
		G = E
		goto p
	}
	r = E
	goto d
l:
	h = *(*int32)(unsafe.Add(a, uint32(e)))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if U&4 != 0 {
		goto q
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+16))
	Y = *(*int32)(unsafe.Add(a, uint32(c)+12))
	C = B + (Y|h)<<2
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	if D == -1 {
		goto a
	}
	i = D + B
	Z = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if h == Z {
		goto s
	}
g:
	C = i + 12
	goto r
t:
	T = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return T
k:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	m.StepsLeft = b - 1
	Fn3299(m, l0)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto e
	}
	S = *(*int32)(unsafe.Add(a, _consts[29]))
	if S == 0 {
		e = 13689280
		goto c
	}
	goto t
n:
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	e = Q + 8
	goto c
m:
	d = *(*int32)(unsafe.Add(a, uint32(e)))
	t = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if t == 0 {
		goto u
	}
	j = t
v:
	k = *(*int32)(unsafe.Add(a, uint32(c)+16))
	L = *(*int32)(unsafe.Add(a, uint32(c)+12))
	u = *(*int32)(unsafe.Add(a, uint32(k+(L|j)<<2)))
	if u == -1 {
		goto h
	}
	l = u + k
	v = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if v == d {
		o = l
		goto i
	}
	f = l
	g = v
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if base.B2i32(g == 0)|base.B2i32(N != j) != 0 {
		goto j
	}
	w = *(*int32)(unsafe.Add(a, uint32(g)+12))
	O = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if w != O {
		goto j
	}
	m.StepsLeft = b - 1
	P = Fn18572(m, g+16, d+16, w)
	a = m.M
	b = m.StepsLeft
	if P == 0 {
		o = f
		goto i
	}
j:
	x = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if x == -1 {
		goto h
	}
	n = x + k
	y = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if y != d {
		f = n
		g = y
		goto w
	}
	o = n
i:
	z = o
x:
	q = z
	goto f
u:
	m.StepsLeft = b - 1
	J = Fn4520(m, d)
	a = m.M
	b = m.StepsLeft
	K = *(*int32)(unsafe.Add(a, uint32(d)+8))
	j = K
	goto v
h:
	z = 0
	goto x
e:
	m.StepsLeft = b
	return 0
y:
	q = p
	goto f
b:
	goto y
a:
	p = 0
	goto b
q:
	V = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(V) <= uint32(h) {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)+16))
	A = W + h<<4
	X = int32(*(*uint8)(unsafe.Add(a, uint32(A)+8)))
	if X != 0 {
		p = A
		goto b
	}
	goto a
s:
	aa = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if aa == 0 {
		p = i
		goto b
	}
	goto g
	goto g
}
func Fn4424(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, W, A, X, B, C, Y, Z, n, o, aa, D, p, E, g, h int32
	var ab, F, ac, ad, G, q, H, r, s, ae, af, e, i, I, J, t int32
	var u, K, ag, L, c, ah, v, N, j, O, P, w, ai, aj, f, ak int32
	var al, x, Q, R, k, S, T, l, U, y, V, d int32
	_ = Y
	z = 0
	W = m.G0
	A = W - 16
	m.G0 = A
	X = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if X != 0 {
		goto k
	}
l:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if ae != 0 {
		d = z
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if af == 0 {
		d = z
		goto a
	}
	d = -1
a:
	m.G0 = A + 16
	m.StepsLeft = b
	return d
m:
	e = *(*int32)(unsafe.Add(a, uint32(s)))
	i = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if i&14 == 0 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, _consts[57]))
	if I == 0 {
		goto n
	}
	c = I
o:
	ah = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if ah == c {
		goto b
	}
	if i&8 != 0 {
		goto p
	}
q:
	if i&4 != 0 {
		goto r
	}
	al = *(*int32)(unsafe.Add(a, uint32(e)+32))
	x = *(*int32)(unsafe.Add(a, uint32(al)+20))
	if c == 0 {
		goto s
	}
	Q = 1
	if x == c {
		y = Q
		goto d
	}
	R = x
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = *(*int32)(unsafe.Add(a, uint32(R)+8))
	if c != k {
		goto u
	}
	S = 0
v:
	if S != 0 {
		R = k
		goto t
	}
	if k != 0 {
		y = Q
		goto d
	}
	T = c
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = *(*int32)(unsafe.Add(a, uint32(T)+8))
	if l != 0 {
		goto x
	}
	U = 0
y:
	if U != 0 {
		T = l
		goto w
	}
	y = base.B2i32(l != 0)
d:
	V = y
z:
	if V == 0 {
		goto e
	}
b:
	d = e
	goto a
k:
	B = l0 + 88
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if C == 0 {
		goto A
	}
	n = C
B:
	o = *(*int32)(unsafe.Add(a, uint32(B)+16))
	aa = *(*int32)(unsafe.Add(a, uint32(B)+12))
	D = *(*int32)(unsafe.Add(a, uint32(o+(aa|n)<<2)))
	if D == -1 {
		goto f
	}
	p = D + o
	E = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if E == l1 {
		r = p
		goto g
	}
	g = p
	h = E
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ab = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if base.B2i32(h == 0)|base.B2i32(ab != n) != 0 {
		goto h
	}
	F = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if F != ac {
		goto h
	}
	m.StepsLeft = b - 1
	ad = Fn18572(m, h+16, l1+16, F)
	a = m.M
	b = m.StepsLeft
	if ad == 0 {
		r = g
		goto g
	}
h:
	G = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if G == -1 {
		goto f
	}
	q = G + o
	H = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if H != l1 {
		g = q
		h = H
		goto C
	}
	r = q
g:
	s = r
D:
	if s != 0 {
		goto m
	}
	goto l
A:
	m.StepsLeft = b - 1
	Y = Fn4520(m, l1)
	a = m.M
	b = m.StepsLeft
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	n = Z
	goto B
f:
	s = 0
	goto D
e:
	d = -1
	goto a
n:
	J = 13689600
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = *(*int32)(unsafe.Add(a, uint32(J)))
	if t == 0 {
		goto F
	}
	u = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if u != 0 {
		goto G
	}
H:
	J = t + 32
	goto E
I:
	c = L
	goto o
i:
	goto I
F:
	L = 0
	goto i
G:
	K = *(*int32)(unsafe.Add(a, uint32(u)+12))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if K|base.B2i32(ag != 1) != 0 {
		L = K
		goto i
	}
	goto H
p:
	v = 0
	if base.B2i32(c == v)|base.B2i32(c == l0) != 0 {
		f = v
		goto c
	}
	N = l0
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = *(*int32)(unsafe.Add(a, uint32(N)+8))
	if c != j {
		goto K
	}
	O = 0
L:
	if O != 0 {
		N = j
		goto J
	}
	if j == 0 {
		f = v
		goto c
	}
	m.StepsLeft = b - 1
	P = Fn4538(m, c+88, l1)
	a = m.M
	b = m.StepsLeft
	if P == 0 {
		goto j
	}
	w = *(*int32)(unsafe.Add(a, uint32(P)))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(w)+4)))
	if ai&4 == 0 {
		goto j
	}
	aj = *(*int32)(unsafe.Add(a, uint32(w)+20))
	if aj == c {
		f = w
		goto c
	}
j:
	f = 0
c:
	if f != 0 {
		goto M
	}
	if i&1 != 0 {
		goto b
	}
	goto q
K:
	O = j
	goto L
M:
	d = f
	goto a
r:
	ak = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if ak != l0 {
		d = 0
		goto a
	}
	goto e
s:
	V = 0
	goto z
u:
	S = k
	goto v
x:
	U = base.B2i32(x != l)
	goto y
}
func Fn4459(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, g, n, d, o, h, p, q, r, s, e, t, f, u, i, v int32
	var w, c, j, x, k, y, z, A int32
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if l != 1 {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	q = *(*int32)(unsafe.Add(a, uint32(p)+68))
	r = *(*int32)(unsafe.Add(a, uint32(h)+20))
	s = *(*int32)(unsafe.Add(a, uint32(r)+24))
	m.StepsLeft = b - 1
	e = m.T0[s].(func(*base.Module, int32, int32, int32, int32) int32)(m, h, q, l0+48, 0)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	u = *(*int32)(unsafe.Add(a, uint32(e)+4))
	i = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	if i&65280 == 0 {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = v + 1
c:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	c = *(*int32)(unsafe.Add(a, uint32(w)+8))
	j = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if j&64 != 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	k = x - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	if k != 0 {
		goto b
	}
	if j&128 != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn4966(m, c)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
b:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	Fn4457(m, z)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	m.StepsLeft = b
	return
d:
	g = 1
	m.StepsLeft = b - 1
	Fn672(m, g, g)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	d = 0
	m.StepsLeft = b - 1
	Fn673(m, 1, d, d, d, d)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		goto c
	}
a:
	m.StepsLeft = b
	return
e:
	m.StepsLeft = b - 1
	Fn18598(m, c)
	a = m.M
	b = m.StepsLeft
	goto b
}
func Fn4552(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, n, g, o, p, q, r, s, d, t, h, u, v, w, x, e int32
	var i, j, k, f, l int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	n = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+4)))
	if n&128 != 0 {
		goto d
	}
	if c == 8 {
		goto e
	}
	h = c << 5
	if l1 != 0 {
		goto f
	}
	m.StepsLeft = a - 1
	w = Fn5014(m, h)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	e = w
g:
	if e == 0 {
		goto b
	}
	i = e
h:
	j = 0
	k = j - c<<1
	*(*int32)(unsafe.Add(b, uint32(l0)+12)) = k
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = 16
	f = c << 3
	l = i + f
	*(*int32)(unsafe.Add(b, uint32(l0)+16)) = l
	if f == j {
		goto c
	}
	base.MemoryFill(m, l+k<<2, int32(255), f)
c:
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a
	return -1
d:
	m.StepsLeft = a - 1
	g = Fn4964(m, c<<5)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if g != 0 {
		i = g
		goto h
	}
	goto b
a:
	m.StepsLeft = a
	return 0
e:
	if l1 != 0 {
		goto i
	}
	m.StepsLeft = a - 1
	r = Fn5002(m)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	d = r
j:
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+12)) = -16
	t = 16
	*(*uint8)(unsafe.Add(b, uint32(l0)+8)) = uint8(t)
	*(*int32)(unsafe.Add(b, uint32(l0)+16)) = d - -64
	base.MemoryFill(m, d, int32(255), int32(64))
	goto c
i:
	m.StepsLeft = a - 1
	p = Fn5026(m, 256)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	d = p
	goto j
f:
	m.StepsLeft = a - 1
	u = Fn5026(m, h)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	e = u
	goto g
}
func Fn4616(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var g, c, h, o, k, d, i, p, q, e, j, r, s, f, t, l int32
	var n, u int32
	g = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	c = *(*int32)(unsafe.Add(a, uint32(l3)))
	if uint32(c) < uint32(g) {
		goto c
	}
	h = c
d:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = o & 4
	if k != 0 {
		goto e
	}
	e = c
	j = c*24 + 8
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if e == h {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(r+j))))
	if s != 0 {
		f = e
		goto b
	}
	e = e + 1
	j = j + 24
	goto f
c:
	h = g
	goto d
a:
	m.StepsLeft = b
	return 3
b:
	if uint32(g) <= uint32(f) {
		goto a
	}
	if k != 0 {
		goto g
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	l = t + f*24
	n = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if n != 0 {
		goto h
	}
	u = *(*int32)(unsafe.Add(a, uint32(l)+16))
	*(*int32)(unsafe.Add(a, uint32(l2))) = u
i:
	m.StepsLeft = b
	return 2
e:
	d = c
	i = c<<4 | 8
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if d == h {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(p+i))))
	if q != 0 {
		f = d
		goto b
	}
	d = d + 1
	i = i + 16
	goto j
g:
	*(*int32)(unsafe.Add(a, uint32(l2))) = f
	goto i
h:
	*(*int32)(unsafe.Add(a, uint32(l1))) = n
	m.StepsLeft = b
	return 1
}
func Fn4740(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var y, k, d, g, z, A, h, B, C, l, n, o, c, D, p, e int32
	var f, E, q, r, s, i, t, F, u, G, v, j int32
	var w, x float64
	y = m.G0
	k = 16
	d = y - k
	m.G0 = d
	g = l1 + k
	z = int32(*(*int8)(unsafe.Add(b, uint32(l1)+16)))
	if 57 < z {
		goto d
	}
	A = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	h = 0
	m.StepsLeft = a - 1
	B = Fn4688(m, g, A, d+12, d, h, h, h)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	switch B - 4 {
	case 0:
		goto e
	case 1:
		goto f
	default:
	}
d:
	m.StepsLeft = a - 1
	c = Fn4701(m, l0)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	p = c + 16
	e = *(*int32)(unsafe.Add(b, uint32(c)+12))
	f = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	if p == g {
		goto g
	}
	E = base.B2i32(uint32(e) < uint32(f))
	if uint32(e) < uint32(f) {
		goto h
	}
	q = f
i:
	m.StepsLeft = a - 1
	r = Fn18572(m, p, g, q)
	b = m.M
	a = m.StepsLeft
	if r != 0 {
		goto j
	}
	s = base.B2i32(uint32(f) < uint32(e)) - E
k:
	i = s
l:
	t = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if t&64 != 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(b, uint32(c)))
	u = F - 1
	*(*int32)(unsafe.Add(b, uint32(c))) = u
	if u != 0 {
		goto b
	}
	if t&128 != 0 {
		goto m
	}
	m.StepsLeft = a - 1
	Fn4966(m, c)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
b:
	v = 0
	j = base.B2i32(v < i) - base.B2i32(i < v)
c:
	m.G0 = d + 16
	m.StepsLeft = a
	return j
f:
	w = *(*float64)(unsafe.Add(b, uint32(d)))
	x = base.F64_convert_i32_s(l0)
	if base.F64_gt(w, x) != 0 {
		goto n
	}
	n = 1
o:
	if base.F64_ne(w, x) != 0 {
		goto p
	}
	o = 0
q:
	j = o
	goto c
e:
	l = *(*int32)(unsafe.Add(b, uint32(d)+12))
	j = base.B2i32(l < l0) - base.B2i32(l0 < l)
	goto c
a:
	m.StepsLeft = a
	return 0
n:
	n = -1
	goto o
p:
	o = n
	goto q
g:
	i = 0
	goto l
h:
	q = e
	goto i
j:
	s = r
	goto k
m:
	m.StepsLeft = a - 1
	Fn18598(m, c)
	b = m.M
	a = m.StepsLeft
	goto b
}
func Fn4766(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, h, e, i, d, j, k, q, c, r, l, n, o, f, p, s int32
	var t, u, v, w int32
	g = 16
	h = l0 + g
	e = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	i = h + e
	d = g
a:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	j = l0 + d
	if uint32(j) < uint32(i) {
		goto b
	}
	v = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+4)))
	if v&64 == 0 {
		goto c
	}
d:
	m.StepsLeft = a
	return l0
b:
	k = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	q = int32(*(*uint8)(unsafe.Add(b, uint32(k)+uint32(_consts[58]))))
	if k == q {
		d = d + 1
		goto a
	}
	m.StepsLeft = a - 1
	c = Fn5014(m, e&-8+24)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = e
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 0
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = 22
	*(*int32)(unsafe.Add(b, uint32(c))) = 1
	l = 16
	n = c + l
	o = d - l
	if o != 0 {
		goto f
	}
g:
	f = d
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	p = l0 + f
	if uint32(p) < uint32(i) {
		goto i
	}
	u = 0
	*(*uint8)(unsafe.Add(b, uint32(e+n))) = uint8(u)
	m.StepsLeft = a
	return c
e:
	m.StepsLeft = a
	return 0
f:
	base.MemoryCopy(m, n, h, o)
	goto g
i:
	s = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	t = int32(*(*uint8)(unsafe.Add(b, uint32(s)+uint32(_consts[58]))))
	*(*uint8)(unsafe.Add(b, uint32(c+f))) = uint8(t)
	f = f + 1
	goto h
c:
	w = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(l0))) = w + 1
	goto d
}
func Fn4800(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var r, s, f, g, h, i, j, d, t, k, u, l, e, v, n, w int32
	var o, p, x, c, q int32
	if l0 == 0 {
		goto d
	}
	f = 16
	g = l1 + f
	h = l0 + f
	i = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	j = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if l2 != 0 {
		goto e
	}
	m.StepsLeft = a - 1
	e = Fn4534(m, h, j, 8389333, 1, g, i)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if n&64 != 0 {
		c = e
		goto a
	}
	w = *(*int32)(unsafe.Add(b, uint32(l0)))
	o = w - 1
	*(*int32)(unsafe.Add(b, uint32(l0))) = o
	if o != 0 {
		c = e
		goto a
	}
	if n&128 != 0 {
		q = e
		goto c
	}
	p = e
f:
	m.StepsLeft = a - 1
	Fn4966(m, l0)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	c = p
a:
	m.StepsLeft = a
	return c
c:
	m.StepsLeft = a - 1
	Fn18598(m, l0)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return q
d:
	r = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+4)))
	if r&64 != 0 {
		c = l1
		goto a
	}
	s = *(*int32)(unsafe.Add(b, uint32(l1)))
	*(*int32)(unsafe.Add(b, uint32(l1))) = s + 1
	m.StepsLeft = a
	return l1
e:
	m.StepsLeft = a - 1
	d = Fn4534(m, h, j, 8932008, 1, g, i)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if k&64 != 0 {
		c = d
		goto a
	}
	u = *(*int32)(unsafe.Add(b, uint32(l0)))
	l = u - 1
	*(*int32)(unsafe.Add(b, uint32(l0))) = l
	if l != 0 {
		c = d
		goto a
	}
	if k&128 == 0 {
		p = d
		goto f
	}
	q = d
	goto c
b:
	m.StepsLeft = a
	return 0
}
func Fn4816(m *base.Module, l0 int32) {
	b := m.StepsLeft
	a := m.M
	var d, e, f, k, c, g, h, o, p, l, q, n, i, j, r int32
	d = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+3)) = uint8(d)
	*(*uint16)(unsafe.Add(a, uint32(l0)+1)) = uint16(d)
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e == d {
	} else {
		f = 12
		k = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		if uint32(f) <= uint32(k) {
			c = f
		} else {
			c = k
		}
		g = e + 8
		h = d
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			if h != c<<1 {
				o = *(*int32)(unsafe.Add(a, uint32(l0)))
				p = *(*int32)(unsafe.Add(a, uint32(g)))
				l = h + 2
				*(*int32)(unsafe.Add(a, uint32(l0))) = int32(int64(o) | int64(int32(uint32(p)>>19)&192<<(uint(l)%32)))
				g = g + 20
				h = l
				continue
			}
			break
			break
		}
		q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+5)))
		if q&64 == 0 {
		} else {
			n = *(*int32)(unsafe.Add(a, uint32(e+c*20)+8))
			if n&100663296 == 0 {
			} else {
				i = c<<1 + 2
				j = f - c
				for {
					b--
					if b < 0 {
						b = base.StepsOut(m, b)
					}
					if j == 0 {
						break
					}
					r = *(*int32)(unsafe.Add(a, uint32(l0)))
					*(*int32)(unsafe.Add(a, uint32(l0))) = int32(int64(r) | int64(int32(uint32(n)>>19)&192<<(uint(i)%32)))
					i = i + 2
					j = j - 1
					continue
					break
				}
			}
		}
	}
	m.StepsLeft = b
	return
}
func Fn4859(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, c, u, v, w, x, y, z, A, B, C, d, D, E, F, G int32
	var H, j, I, g, h, k, l, n, i, o, p, J, q, f, e, r int32
	var K, L, s, N, O, P, Q int32
	t = m.G0
	c = t - 32
	m.G0 = c
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Fn4850(m, c+8, u)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if w != 1 {
		goto d
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	if x == 6 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn4700(m, c+16)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
d:
	if l3 != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	B = Fn4812(m, l0, 80, c+8, 0)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	d = B
f:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if D != 1 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	F = Fn4805(m, E)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F != 0 {
		q = 2
		goto g
	}
	if l2 != 0 {
		goto b
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if H != 1 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+16))
	I = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if I != 20 {
		goto b
	}
	g = j + 16
	h = 8538155
	k = 20
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if l == n {
		goto i
	}
	p = l - n
j:
	if p != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4499(m, 8192, 8754376, 0)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
b:
	q = 4
g:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = q
	f = int32(*(*uint8)(unsafe.Add(a, uint32(d)+24)))
	if f == 173 {
		goto k
	}
	e = 3
l:
	switch l2 - 1 {
	case 0:
		goto m
	case 1:
		goto n
	case 2:
		goto o
	case 3:
		goto p
	case 4:
		goto q
	default:
	}
	r = 2
	*(*uint8)(unsafe.Add(a, uint32(d)+27)) = uint8(r)
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(r)
c:
	m.G0 = c + 32
	m.StepsLeft = b
	return d
a:
	m.StepsLeft = b
	return 0
e:
	m.StepsLeft = b - 1
	z = Fn4925(m, l0, 80, c+8, 0)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	d = z
	goto f
i:
	i = 1
	o = k - i
	if o != 0 {
		g = g + i
		h = h + i
		k = o
		goto h
	}
	p = 0
	goto j
k:
	e = 1
	goto l
q:
	Q = e*5 + f
	*(*uint8)(unsafe.Add(a, uint32(d)+24)) = uint8(Q)
	goto c
p:
	P = e<<2 + f
	*(*uint8)(unsafe.Add(a, uint32(d)+24)) = uint8(P)
	goto c
o:
	s = 2
	*(*uint8)(unsafe.Add(a, uint32(d)+27)) = uint8(s)
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(s)
	N = int32(*(*uint8)(unsafe.Add(a, uint32(d)+24)))
	O = N + e*3
	*(*uint8)(unsafe.Add(a, uint32(d)+24)) = uint8(O)
	goto c
n:
	L = e<<1 + f
	*(*uint8)(unsafe.Add(a, uint32(d)+24)) = uint8(L)
	goto c
m:
	K = e + f
	*(*uint8)(unsafe.Add(a, uint32(d)+24)) = uint8(K)
	goto c
}
func Fn4895(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, c, e, x, f, d, g, y, q, h, r, z, s, t, i, j int32
	var k, l, A, B, u, v, n, C, D, E, o, p int32
	w = m.G0
	c = w - 16
	m.G0 = c
	e = 1
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if x&e != 0 {
		p = e
		goto a
	}
	if l2 == 0 {
		goto e
	}
	f = 0
	d = e
	g = l2 + 12
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if uint32(y) <= uint32(f) {
		p = d
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(g)))
	h = *(*int32)(unsafe.Add(a, uint32(q)+32))
	if h == 0 {
		o = d
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(q)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = h
	z = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if z != 3 {
		goto c
	}
	s = r + 16
	t = 8451064
	if s == t {
		goto g
	}
	i = s
	j = t
	k = 3
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if k == 0 {
		goto i
	}
	l = 1
	A = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(B)+uint32(_consts[59]))))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(A)+uint32(_consts[59]))))
	if u == v {
		i = i + l
		j = j + l
		k = k - l
		goto h
	}
	n = u - v
d:
	if n != 0 {
		goto c
	}
	C = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	if C == 287 {
		goto j
	}
c:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l1
	m.StepsLeft = b - 1
	Fn4910(m, c+12, c+4)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto k
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if E != 1 {
		o = d
		goto b
	}
j:
	o = 0
b:
	f = f + 1
	d = o
	g = g + 4
	goto f
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return p
e:
	p = 0
	goto a
g:
	n = 0
	goto d
i:
	n = 0
	goto d
k:
	m.StepsLeft = b
	return 0
}
func Fn4909(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, c, l, n, e, f, u, v, w, d, o, x, p, g, h, i int32
	var j, y, z, q, r, k, A, B, C int32
	var D, E, s int64
	t = m.G0
	c = t - 48
	m.G0 = c
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = l + 16
	e = l0 + 4
	f = 0
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	if uint32(f) < uint32(u-1) {
		goto e
	}
	m.G0 = c + 48
	m.StepsLeft = b
	return
f:
	s = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = s
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = s
	m.StepsLeft = b - 1
	A = Fn4797(m, c+16, 0)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = A
	m.StepsLeft = b - 1
	Fn4501(m, 64, 8443815, c)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(e+6))))
	if v&8 != 0 {
		goto g
	}
	d = *(*int32)(unsafe.Add(a, uint32(l)+12))
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	x = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if d != x {
		goto b
	}
	p = o + 16
	if p == n {
		goto h
	}
	g = p
	h = n
	i = d
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if i == 0 {
		goto j
	}
	j = 1
	y = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(z)+uint32(_consts[59]))))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(y)+uint32(_consts[59]))))
	if q == r {
		g = g + j
		h = h + j
		i = i - j
		goto i
	}
	k = q - r
c:
	if k == 0 {
		goto f
	}
b:
	e = e + 8
	f = f + 1
	goto d
g:
	D = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = E
	m.StepsLeft = b - 1
	Fn4907(m, c+32, c+24)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return
h:
	k = 0
	goto c
j:
	k = base.B2i32(uint32(d) < uint32(d)) - base.B2i32(uint32(d) < uint32(d))
	goto c
}
func Fn4910(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, o, p, w, d, x, e, y, z, A, q, B, C, f, g, h int32
	var D, r, i, j, k, s, t, u, l, v, n, E, F int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if c == 0 {
		goto b
	}
	o = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if 1 < uint32((o-513)&65535) {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+8))
	w = int32(*(*uint16)(unsafe.Add(a, uint32(p))))
	if w != 256 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(p)+8))
	x = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	if x != 64 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+12))
	y = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	if y != 64 {
		goto a
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if z != 6 {
		goto a
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if A != 6 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	B = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if B != 4 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if C != 1936287860 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)+8))
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	if f != g {
		goto d
	}
e:
	E = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+4)) = uint8(E)
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b
	return
a:
	if o&64 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn605(m, c, 2819, l1)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto f
	}
	goto b
d:
	h = *(*int32)(unsafe.Add(a, uint32(f)+12))
	D = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if h != D {
		goto a
	}
	r = 16
	i = 0
	if h == i {
		n = i
		goto c
	}
	j = f + r
	k = g + r
	s = h
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if t == u {
		goto h
	}
	n = t - u
c:
	if n != 0 {
		goto a
	}
	goto e
h:
	l = 1
	v = s - l
	if v != 0 {
		j = j + l
		k = k + l
		s = v
		goto g
	}
	n = i
	goto c
f:
	m.StepsLeft = b
	return
}
func Fn5072(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, c, d, n, e, o, p, h, k, i, l, q, f, r, s, j int32
	var t, u int32
	g = 0
	if l1 == g {
		goto d
	}
	if l0 != 0 {
		goto e
	}
	m.StepsLeft = a - 1
	d = Fn18585(m, l1)
	b = m.M
	a = m.StepsLeft
	if d < 0 {
		j = g
		goto a
	}
	n = *(*int32)(unsafe.Add(b, _consts[61]))
	m.StepsLeft = a - 1
	e = m.T0[n].(func(*base.Module, int32) int32)(m, d+1)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	if e == 0 {
		j = g
		goto a
	}
	if d != 0 {
		goto f
	}
g:
	p = 0
	*(*uint8)(unsafe.Add(b, uint32(d+e))) = uint8(p)
	m.StepsLeft = a
	return e
d:
	m.StepsLeft = a
	return l0
c:
	t = *(*int32)(unsafe.Add(b, _consts[60]))
	m.StepsLeft = a - 1
	m.T0[t].(func(*base.Module, int32))(m, l0)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	m.StepsLeft = a
	return 0
a:
	m.StepsLeft = a
	return j
h:
	if c < 0 {
		goto c
	}
	m.StepsLeft = a - 1
	h = Fn18585(m, l0)
	b = m.M
	a = m.StepsLeft
	if c^2147483647 < h {
		goto c
	}
	k = 0
	if k < h {
		goto i
	}
	i = k
j:
	l = i + c
	q = *(*int32)(unsafe.Add(b, _consts[62]))
	m.StepsLeft = a - 1
	f = m.T0[q].(func(*base.Module, int32, int32) int32)(m, l0, l+1)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	if f == 0 {
		goto c
	}
	if c != 0 {
		goto k
	}
l:
	s = 0
	*(*uint8)(unsafe.Add(b, uint32(f+l))) = uint8(s)
	j = f
	goto a
e:
	m.StepsLeft = a - 1
	c = Fn18585(m, l1)
	b = m.M
	a = m.StepsLeft
	if c != 0 {
		goto h
	}
	m.StepsLeft = a
	return l0
b:
	m.StepsLeft = a
	return 0
f:
	base.MemoryCopy(m, e, l1, d)
	goto g
i:
	i = h
	goto j
k:
	base.MemoryCopy(m, f+i, l1, c)
	goto l
}
func Fn5234(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, g, e, n, f, o, p, c, q, r, s, t, u, d, v, h int32
	var w, i, j, k, x, y, z int32
	if l0 == 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if l != 0 {
		goto e
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	m.StepsLeft = b - 1
	c = Fn5437(m, p)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	if c == 0 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = int32(uint32(r)>>15) & 4
	s = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = s
	t = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = t
	u = *(*int32)(unsafe.Add(a, uint32(l0)+364))
	if u == 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+296))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = d
	if d == 0 {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = v + 1
c:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if h == 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(h)+72))
	if w != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if i == 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if j == 0 {
		goto a
	}
	m.StepsLeft = b - 1
	k = Fn5208(m, j)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(y)+72)) = k
	if k != 0 {
		goto a
	}
d:
	m.StepsLeft = b - 1
	Fn6049(m, l0)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return
e:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if g == 0 {
		goto f
	}
	f = g
g:
	*(*int32)(unsafe.Add(a, uint32(f)+92)) = 128
	o = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = o
	goto c
f:
	m.StepsLeft = b - 1
	e = Fn5255(m)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e
	if e == 0 {
		goto d
	}
	f = e
	goto g
b:
	m.StepsLeft = b
	return
	goto c
}
func Fn5265(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, f, c, g, w, h, x, i, j, y, k, l, z, n, A, o int32
	var p, B, q, r, C, d, s, t, u, D, e int32
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+362)))
	if v&8 != 0 {
		goto d
	}
	f = 50000
e:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	g = *(*int32)(unsafe.Add(a, uint32(c)+16))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	switch w - 34 {
	case 0:
		goto f
	default:
		e = 0
	case 5:
		goto g
	}
a:
	m.StepsLeft = b
	return e
d:
	f = 10000000
	goto e
b:
	u = 1
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = s + u
	D = *(*int32)(unsafe.Add(a, uint32(d)+32))
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = D + u
	e = t
	goto a
g:
	n = 1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = g + n
	A = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = A + n
	o = 0
	m.StepsLeft = b - 1
	p = Fn5262(m, l0, 10683308, o, o, f)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	r = *(*int32)(unsafe.Add(a, uint32(q)+16))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if C != 39 {
		e = p
		goto a
	}
	d = q
	s = r
	t = p
	goto b
f:
	h = 1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = g + h
	x = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = x + h
	i = 0
	m.StepsLeft = b - 1
	j = Fn5262(m, l0, 10683300, i, i, f)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	l = *(*int32)(unsafe.Add(a, uint32(k)+16))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if z != 34 {
		e = j
		goto a
	}
	d = k
	s = l
	t = j
	goto b
c:
	m.StepsLeft = b
	return 0
}
func Fn5274(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var j, k, l, u, v, d, e, n, w, c, f, g, h, x, y, o int32
	var z, p, q, r, i, A, B, s, C, t int32
	j = 0
	if l1 == j {
		goto d
	}
	*(*int32)(unsafe.Add(b, uint32(l1))) = 0
	if uint32(l0-32) < 4294967265 {
		goto e
	}
	if l0 != 1 {
		goto f
	}
g:
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a
	return 115
e:
	m.StepsLeft = a
	return 32
f:
	k = l0 * 28
	l = int32(1) << (uint(l0) % 32)
	if l&3671025 == 0 {
		t = k + 10683328
		goto a
	}
	if l&385 != 0 {
		goto h
	}
	u = *(*int32)(unsafe.Add(b, _consts[63]))
	if u == 0 {
		goto i
	}
	v = *(*int32)(unsafe.Add(b, _consts[64]))
	if v <= 0 {
		goto j
	}
	d = *(*int32)(unsafe.Add(b, uint32(k)+uint32(_consts[65])))
	e = 0
	n = j
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	w = *(*int32)(unsafe.Add(b, _consts[63]))
	c = *(*int32)(unsafe.Add(b, uint32(w+e)))
	f = *(*int32)(unsafe.Add(b, uint32(c)))
	if d != f {
		goto l
	}
m:
	r = 0
n:
	i = r
b:
	if i != 0 {
		goto c
	}
	A = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if A == 0 {
		goto c
	}
	B = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if B != 0 {
		t = c
		goto a
	}
c:
	s = n + 1
	C = *(*int32)(unsafe.Add(b, _consts[64]))
	if s < C {
		e = e + 4
		n = s
		goto k
	}
	m.StepsLeft = a
	return 32
a:
	*(*int32)(unsafe.Add(b, uint32(l1))) = t
	goto g
h:
	m.StepsLeft = a
	return 32
i:
	m.StepsLeft = a
	return 32
j:
	m.StepsLeft = a
	return 32
l:
	if d == 0 {
		goto o
	}
	if f == 0 {
		goto p
	}
	g = d
	h = f
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	x = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	y = int32(*(*uint8)(unsafe.Add(b, uint32(x)+uint32(_consts[66]))))
	o = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	z = int32(*(*uint8)(unsafe.Add(b, uint32(o)+uint32(_consts[66]))))
	p = y - z
	if p != 0 {
		r = p
		goto n
	}
	q = 1
	if o != 0 {
		g = g + q
		h = h + q
		goto q
	}
	goto m
o:
	i = -1
	goto b
p:
	i = 1
	goto b
}
func Fn5307(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var W, v, d, w, e, f, g, X, Y, x, Z, y, h, z, A, B int32
	var i, j, k, aa, ab, C, ac, D, l, E, F, G, n, o, p, ad int32
	var ae, H, af, I, q, J, K, r, L, ag, c, N, O, ah, s, P int32
	var Q, ai, aj, t, R, S, T, ak, U, u, al, am, V int32
	W = m.G0
	v = 16
	d = W - v
	m.G0 = d
	*(*int32)(unsafe.Add(b, uint32(l2))) = -1
	w = 8896977
	if base.B2i32(l0 == w)|0 != 0 {
		goto a
	}
	if l0 == 0 {
		goto h
	}
	e = l0
	f = w
	g = 16
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	X = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	Y = int32(*(*uint8)(unsafe.Add(b, uint32(X)+uint32(_consts[66]))))
	x = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	Z = int32(*(*uint8)(unsafe.Add(b, uint32(x)+uint32(_consts[66]))))
	y = Y - Z
	if y != 0 {
		z = y
		goto j
	}
	if g == 0 {
		goto a
	}
	h = 1
	if x != 0 {
		e = e + h
		f = f + h
		g = g - h
		goto i
	}
a:
	z = 0
j:
	A = z
k:
	if A == 0 {
		r = v
		goto b
	}
	B = 8899695
	if base.B2i32(l0 == B)|0 != 0 {
		goto c
	}
	if l0 == 0 {
		goto l
	}
	i = l0
	j = B
	k = 7
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aa = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	ab = int32(*(*uint8)(unsafe.Add(b, uint32(aa)+uint32(_consts[66]))))
	C = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	ac = int32(*(*uint8)(unsafe.Add(b, uint32(C)+uint32(_consts[66]))))
	D = ab - ac
	if D != 0 {
		E = D
		goto n
	}
	if k == 0 {
		goto c
	}
	l = 1
	if C != 0 {
		i = i + l
		j = j + l
		k = k - l
		goto m
	}
c:
	E = 0
n:
	F = E
o:
	if F == 0 {
		r = 7
		goto b
	}
	G = 8897237
	if base.B2i32(l0 == G)|0 != 0 {
		goto d
	}
	if l0 == 0 {
		goto p
	}
	n = l0
	o = G
	p = 5
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ad = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	ae = int32(*(*uint8)(unsafe.Add(b, uint32(ad)+uint32(_consts[66]))))
	H = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	af = int32(*(*uint8)(unsafe.Add(b, uint32(H)+uint32(_consts[66]))))
	I = ae - af
	if I != 0 {
		J = I
		goto r
	}
	if p == 0 {
		goto d
	}
	q = 1
	if H != 0 {
		n = n + q
		o = o + q
		p = p - q
		goto q
	}
d:
	J = 0
r:
	K = J
s:
	if K != 0 {
		c = 0
		goto e
	}
	r = 5
b:
	m.StepsLeft = a - 1
	L = Fn5196(m, r+l0, 0)
	b = m.M
	a = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto f
	}
	if L != 0 {
		c = L
		goto e
	}
	V = 2
t:
	m.G0 = d + 16
	m.StepsLeft = a
	return V
e:
	*(*int32)(unsafe.Add(b, uint32(d))) = 438
	if c != 0 {
		goto u
	}
	N = l0
v:
	if l1 != 0 {
		goto w
	}
	O = 67108864
x:
	ah = m.G0
	s = ah - 16
	m.G0 = s
	m.StepsLeft = a - 1
	P = Fn18422(m, N, s+12, 30490332, 30490336, 1)
	b = m.M
	a = m.StepsLeft
	Q = -1
	if P == Q {
		goto y
	}
	ai = *(*int32)(unsafe.Add(b, _consts[67]))
	m.StepsLeft = a - 1
	aj = Fn18417(m, P, ai, O)
	b = m.M
	a = m.StepsLeft
	t = aj
z:
	m.G0 = s + 16
	if t < 0 {
		goto A
	}
	*(*int32)(unsafe.Add(b, uint32(l2))) = t
	u = 0
g:
	al = *(*int32)(unsafe.Add(b, _consts[60]))
	m.StepsLeft = a - 1
	m.T0[al].(func(*base.Module, int32))(m, c)
	b = m.M
	a = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto f
	}
	V = u
	goto t
h:
	A = -1
	goto k
l:
	F = -1
	goto o
p:
	K = -1
	goto s
f:
	m.StepsLeft = a
	return 0
u:
	N = c
	goto v
w:
	O = 268472320
	goto x
y:
	*(*int32)(unsafe.Add(b, _consts[44])) = 44
	t = Q
	goto z
A:
	R = *(*int32)(unsafe.Add(b, _consts[44]))
	S = R - 28
	if base.B2i32(S == 0)|base.B2i32(S == 16) != 0 {
		u = 1524
		goto g
	}
	T = R - 2
	if uint32(T) <= 73 {
		goto B
	}
	U = 1500
C:
	u = U
	goto g
B:
	ak = *(*int32)(unsafe.Add(b, uint32(T<<2)+uint32(_consts[68])))
	U = ak
	goto C
}
func Fn5366(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, c, j, e, k, l, n, g, d, o, p, q, r, s, t, u int32
	var v, h, w, x, y, f int32
	i = m.G0
	c = i - 16
	m.G0 = c
	if l0 == 0 {
		goto a
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	if j&2 == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l9
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	if e == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	Fn6052(m, e, l1, 23, l2, l3, l4, l5, l6, l7, l8, k)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(e)+84))
	if n == 2 {
		goto f
	}
	g = 0
g:
	f = g
d:
	m.G0 = c + 16
	m.StepsLeft = b
	return f
a:
	f = -1
	goto d
c:
	d = 0
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	r = Fn5523(m, d, o, p, d, l1, 23, l2, l3, d, d, l4, l5, l5, l7, d, l8, q)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	if 0 <= r {
		f = d
		goto d
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	if t&2 != 0 {
		goto h
	}
	h = 0
	w = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn5520(m, h, w, x, 23, h)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	goto a
e:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l9
	goto c
b:
	m.StepsLeft = b
	return 0
f:
	g = -1
	goto g
h:
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn6049(m, u)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn5381(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, c, o, d, e, p, f, g, q, h, i, r, j, s, t, k int32
	var u, v, l, w, x, y, z int32
	n = *(*int32)(unsafe.Add(a, _consts[61]))
	m.StepsLeft = b - 1
	c = m.T0[n].(func(*base.Module, int32) int32)(m, 12)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if c != 0 {
		goto e
	}
f:
	m.StepsLeft = b
	return 0
a:
	m.StepsLeft = b
	return 0
e:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	if d != 0 {
		goto g
	}
h:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if f != 0 {
		goto i
	}
j:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if h == 0 {
		goto k
	}
	m.StepsLeft = b - 1
	i = Fn5058(m, h)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = i
	if i == 0 {
		goto c
	}
	m.StepsLeft = b
	return c
b:
	k = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if k != 0 {
		goto l
	}
m:
	l = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if l != 0 {
		goto n
	}
d:
	y = *(*int32)(unsafe.Add(a, _consts[60]))
	m.StepsLeft = b - 1
	m.T0[y].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto f
g:
	m.StepsLeft = b - 1
	e = Fn5058(m, d)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	if e == 0 {
		goto b
	}
	goto h
c:
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	if j == 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, _consts[60]))
	m.StepsLeft = b - 1
	m.T0[s].(func(*base.Module, int32))(m, j)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto b
i:
	m.StepsLeft = b - 1
	g = Fn5058(m, f)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = g
	if g == 0 {
		goto c
	}
	goto j
k:
	m.StepsLeft = b
	return c
l:
	u = *(*int32)(unsafe.Add(a, _consts[60]))
	m.StepsLeft = b - 1
	m.T0[u].(func(*base.Module, int32))(m, k)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto m
n:
	w = *(*int32)(unsafe.Add(a, _consts[60]))
	m.StepsLeft = b - 1
	m.T0[w].(func(*base.Module, int32))(m, l)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn5410(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, c, k, h, e, l, n, f, o, p, q, r, s, t, u, v int32
	var i, d, j, w, x, y int32
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if g < c {
		goto d
	}
	if c <= 0 {
		goto e
	}
	if 536870911 < uint32(c) {
		goto f
	}
	h = 1
	e = int32(uint32(c+h)>>(uint(h)%32)) + c
g:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	n = *(*int32)(unsafe.Add(a, _consts[62]))
	m.StepsLeft = b - 1
	f = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l, e<<2)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if f != 0 {
		goto h
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	if p&2 == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn6049(m, q)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = b
	return -1
b:
	j = 0
	w = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn5520(m, j, w, x, 23, j)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	m.StepsLeft = b
	return -1
c:
	*(*int32)(unsafe.Add(a, uint32(i+d<<2))) = l1
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = d + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l1
	m.StepsLeft = b
	return d
d:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	i = k
	d = g
	goto c
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = f
	v = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	i = f
	d = v
	goto c
f:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	if s&2 != 0 {
		goto i
	}
	goto b
e:
	e = 4
	goto g
a:
	m.StepsLeft = b
	return 0
i:
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn6049(m, t)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = b
	return -1
}
func Fn5449(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, c, j, f, g, k, l, n, o, e, h, p, q, r, s, t int32
	var u int32
	var d int64
	if l1 != 0 {
		goto d
	}
e:
	m.StepsLeft = b
	return 0
d:
	i = *(*int32)(unsafe.Add(a, _consts[61]))
	m.StepsLeft = b - 1
	c = m.T0[i].(func(*base.Module, int32) int32)(m, 60)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if c != 0 {
		goto f
	}
g:
	goto e
a:
	m.StepsLeft = b
	return 0
f:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(c))) = d
	f = 0
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 7
	if l0 == f {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if g == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	k = Fn5542(m, g, l1, -1)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	e = k
h:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	if e == 0 {
		goto c
	}
	if l2 != 0 {
		goto i
	}
j:
	q = *(*int32)(unsafe.Add(a, _consts[69]))
	if q == 0 {
		goto k
	}
	r = *(*int32)(unsafe.Add(a, _consts[70]))
	if r == 0 {
		goto l
	}
	s = *(*int32)(unsafe.Add(a, _consts[70]))
	m.StepsLeft = b - 1
	m.T0[s].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = b
	return c
b:
	m.StepsLeft = b - 1
	n = Fn5058(m, l1)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	e = n
	goto h
c:
	m.StepsLeft = b - 1
	Fn5431(m, c)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto g
i:
	m.StepsLeft = b - 1
	h = Fn5058(m, l2)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = h
	if h == 0 {
		goto c
	}
	goto j
k:
	m.StepsLeft = b
	return c
l:
	m.StepsLeft = b
	return c
}
func Fn5451(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, c, v, k, w, x, o, l, p, e, q, f, y, r, s, n int32
	var t, g, h, i, z, A, j int32
	var d int64
	if l2 == 0 {
		goto f
	}
	u = *(*int32)(unsafe.Add(a, _consts[61]))
	m.StepsLeft = b - 1
	c = m.T0[u].(func(*base.Module, int32) int32)(m, 60)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto c
	}
	if c != 0 {
		goto g
	}
	k = 13188228
	if l0 != 0 {
		goto h
	}
	g = k
	h = l2
	i = 0
a:
	z = *(*int32)(unsafe.Add(a, uint32(g)))
	m.StepsLeft = b - 1
	m.T0[z].(func(*base.Module, int32))(m, h)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto c
	}
	j = i
b:
	m.StepsLeft = b
	return j
f:
	m.StepsLeft = b
	return 0
h:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if o == 0 {
		goto i
	}
	l = 0
	p = -1
	if l2 == l {
		n = p
		goto d
	}
	e = o
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if e == 0 {
		n = p
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if q != 0 {
		goto k
	}
e:
	s = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if s != 0 {
		e = s
		goto j
	}
	n = 0
d:
	t = n
l:
	if t != 0 {
		j = l
		goto b
	}
	g = k
	h = l2
	i = l
	goto a
m:
	w = *(*int32)(unsafe.Add(a, _consts[69]))
	if w == 0 {
		j = c
		goto b
	}
	x = *(*int32)(unsafe.Add(a, _consts[70]))
	if x == 0 {
		j = c
		goto b
	}
	g = 13691320
	h = c
	i = c
	goto a
c:
	m.StepsLeft = b
	return 0
g:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(c))) = d
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l2
	goto m
i:
	g = k
	h = l2
	i = 0
	goto a
k:
	f = q
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(l2) < uint32(f+20) {
		goto o
	}
	y = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if !(uint32(y) < uint32(l2)) {
		t = 1
		goto l
	}
o:
	r = *(*int32)(unsafe.Add(a, uint32(f)))
	if r != 0 {
		f = r
		goto n
	}
	goto e
	goto e
}
func Fn5461(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, k, l, bX, r, s, g, at, au, av, aw, ax, ay, az, A, aA int32
	var B, aB, aC, C, aD, aE, aF, aG, D, E, F, G, aH, aI, H, aJ int32
	var aK, aL, c, I, aM, bY, aN, bZ, b0, b1, b2, b3, aO, J, K, aP int32
	var b4, n, b5, b6, b7, b8, t, u, h, aQ, aR, aS, aT, aU, aV, aW int32
	var L, aX, N, aY, aZ, O, a0, a1, a2, a3, P, Q, R, S, a4, a5 int32
	var T, a6, a7, a8, d, U, a9, b9, ba, ca, cb, cc, cd, ce, bb, V int32
	var W, bc, cf, o, cg, ch, ci, cj, v, w, i, bd, be, bf, bg, bh int32
	var bi, bj, X, bk, Y, bl, bm, Z, bn, bo, bp, bq, aa, ab, ac, ad int32
	var br, bs, ae, bt, bu, bv, e, af, bw, ck, bx, cl, cm, cn, co, cp int32
	var by, ag, ah, bz, cq, p, cr, cs, ct, cu, x, y, j, bA, bB, bC int32
	var bD, bE, bF, bG, ai, bH, aj, bI, bJ, ak, bK, bL, bM, bN, al, am int32
	var an, ao, bO, bP, ap, bQ, bR, bS, f, aq, bT, cv, bU, cw, cx, cy int32
	var cz, cA, bV, ar, as, bW, cB, q, cC, cD, cE, cF int32
	_, _, _, _ = b7, ci, ct, cE
	z = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if z == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(z)+48))
	l = *(*int32)(unsafe.Add(a, uint32(z)+44))
	bX = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	switch bX - 1 {
	case 0, 1, 2:
		goto u
	case 3, 4:
		goto v
	default:
	}
a:
	m.StepsLeft = b
	return
v:
	if l == 0 {
		goto k
	}
	v = *(*int32)(unsafe.Add(a, uint32(l)+60))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	i = 0
	if base.B2i32(v == i)|base.B2i32(w == i) != 0 {
		p = i
		goto b
	}
	bd = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if bd == 0 {
		p = i
		goto b
	}
	be = *(*int32)(unsafe.Add(a, uint32(v)+16))
	bf = base.I32_rotl(be, int32(15))
	bg = be ^ 15104
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if bh != 0 {
		goto w
	}
	Z = bg
	bn = bf
x:
	bo = *(*int32)(unsafe.Add(a, uint32(v)))
	bp = Z * 81
	bq = 7
	aa = 5
	ab = base.I32_rotl(bp+base.I32_rotl(bn+Z*9, bq)*aa, bq) * aa
	ac = ab ^ bp + base.I32_rotl(ab, int32(14))
	ad = ac ^ ab + base.I32_rotl(ac, int32(26))
	br = ad ^ ac + base.I32_rotl(ad, aa)
	bs = br ^ ad + base.I32_rotl(br, int32(24))
	ae = bd - 1
	bt = bs & ae
	bu = bo + bt*20
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	if bv == 0 {
		p = i
		goto b
	}
	e = bu
	af = 0
	bw = bv
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bw != bs|-2147483648 {
		goto g
	}
	ck = *(*int32)(unsafe.Add(a, uint32(v)+12))
	bx = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if base.B2i32(ck == 0)|base.B2i32(bx != w) != 0 {
		goto l
	}
	cl = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if cl != 0 {
		goto l
	}
	cm = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if cm == 0 {
		goto m
	}
l:
	m.StepsLeft = b - 1
	cn = Fn18578(m, bx, w)
	a = m.M
	b = m.StepsLeft
	if cn != 0 {
		goto g
	}
	co = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if co != 0 {
		goto g
	}
	cp = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if cp == 0 {
		goto m
	}
g:
	by = af + (bt + 1)
	if by&ae != 0 {
		goto z
	}
	ag = bo
A:
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	if ah == 0 {
		p = i
		goto b
	}
	bz = af + 1
	if uint32(bz) <= uint32((by-ah)&ae) {
		e = ag
		af = bz
		bw = ah
		goto y
	}
	p = i
b:
	if p != l0 {
		goto k
	}
	cr = *(*int32)(unsafe.Add(a, uint32(l)+60))
	cs = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	ct = Fn5156(m, cr, cs, 0)
	a = m.M
	b = m.StepsLeft
	cu = m.ExcPending
	if cu != 0 {
		goto f
	}
k:
	if k == 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(k)+60))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	j = 0
	if base.B2i32(x == j)|base.B2i32(y == j) != 0 {
		q = j
		goto c
	}
	bA = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if bA == 0 {
		q = j
		goto c
	}
	bB = *(*int32)(unsafe.Add(a, uint32(x)+16))
	bC = base.I32_rotl(bB, int32(15))
	bD = bB ^ 15104
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if bE != 0 {
		goto B
	}
	ak = bD
	bK = bC
C:
	bL = *(*int32)(unsafe.Add(a, uint32(x)))
	bM = ak * 81
	bN = 7
	al = 5
	am = base.I32_rotl(bM+base.I32_rotl(bK+ak*9, bN)*al, bN) * al
	an = am ^ bM + base.I32_rotl(am, int32(14))
	ao = an ^ am + base.I32_rotl(an, int32(26))
	bO = ao ^ an + base.I32_rotl(ao, al)
	bP = bO ^ ao + base.I32_rotl(bO, int32(24))
	ap = bA - 1
	bQ = bP & ap
	bR = bL + bQ*20
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	if bS == 0 {
		q = j
		goto c
	}
	f = bR
	aq = 0
	bT = bS
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bT != bP|-2147483648 {
		goto h
	}
	cv = *(*int32)(unsafe.Add(a, uint32(x)+12))
	bU = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if base.B2i32(cv == 0)|base.B2i32(bU != y) != 0 {
		goto n
	}
	cw = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if cw != 0 {
		goto n
	}
	cx = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if cx == 0 {
		goto o
	}
n:
	m.StepsLeft = b - 1
	cy = Fn18578(m, bU, y)
	a = m.M
	b = m.StepsLeft
	if cy != 0 {
		goto h
	}
	cz = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if cz != 0 {
		goto h
	}
	cA = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if cA == 0 {
		goto o
	}
h:
	bV = aq + (bQ + 1)
	if bV&ap != 0 {
		goto E
	}
	ar = bL
F:
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	if as == 0 {
		q = j
		goto c
	}
	bW = aq + 1
	if uint32(bW) <= uint32((bV-as)&ap) {
		f = ar
		aq = bW
		bT = as
		goto D
	}
	q = j
c:
	if q != l0 {
		goto a
	}
	cC = *(*int32)(unsafe.Add(a, uint32(k)+60))
	cD = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	cE = Fn5156(m, cC, cD, 0)
	a = m.M
	b = m.StepsLeft
	cF = m.ExcPending
	if cF != 0 {
		goto f
	}
	goto a
u:
	if l == 0 {
		goto p
	}
	r = *(*int32)(unsafe.Add(a, uint32(l)+48))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g = 0
	if base.B2i32(r == g)|base.B2i32(s == g) != 0 {
		n = g
		goto d
	}
	at = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if at == 0 {
		n = g
		goto d
	}
	au = *(*int32)(unsafe.Add(a, uint32(r)+16))
	av = base.I32_rotl(au, int32(15))
	aw = au ^ 15104
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if ax != 0 {
		goto G
	}
	C = aw
	aD = av
H:
	aE = *(*int32)(unsafe.Add(a, uint32(r)))
	aF = C * 81
	aG = 7
	D = 5
	E = base.I32_rotl(aF+base.I32_rotl(aD+C*9, aG)*D, aG) * D
	F = E ^ aF + base.I32_rotl(E, int32(14))
	G = F ^ E + base.I32_rotl(F, int32(26))
	aH = G ^ F + base.I32_rotl(G, D)
	aI = aH ^ G + base.I32_rotl(aH, int32(24))
	H = at - 1
	aJ = aI & H
	aK = aE + aJ*20
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	if aL == 0 {
		n = g
		goto d
	}
	c = aK
	I = 0
	aM = aL
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aM != aI|-2147483648 {
		goto i
	}
	bY = *(*int32)(unsafe.Add(a, uint32(r)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if base.B2i32(bY == 0)|base.B2i32(aN != s) != 0 {
		goto q
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bZ != 0 {
		goto q
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if b0 == 0 {
		goto r
	}
q:
	m.StepsLeft = b - 1
	b1 = Fn18578(m, aN, s)
	a = m.M
	b = m.StepsLeft
	if b1 != 0 {
		goto i
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if b2 != 0 {
		goto i
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if b3 == 0 {
		goto r
	}
i:
	aO = I + (aJ + 1)
	if aO&H != 0 {
		goto J
	}
	J = aE
K:
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	if K == 0 {
		n = g
		goto d
	}
	aP = I + 1
	if uint32(aP) <= uint32((aO-K)&H) {
		c = J
		I = aP
		aM = K
		goto I
	}
	n = g
d:
	if n != l0 {
		goto p
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(l)+48))
	b6 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	b7 = Fn5156(m, b5, b6, 0)
	a = m.M
	b = m.StepsLeft
	b8 = m.ExcPending
	if b8 != 0 {
		goto f
	}
p:
	if k == 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(k)+48))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	h = 0
	if base.B2i32(t == h)|base.B2i32(u == h) != 0 {
		o = h
		goto e
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if aQ == 0 {
		o = h
		goto e
	}
	aR = *(*int32)(unsafe.Add(a, uint32(t)+16))
	aS = base.I32_rotl(aR, int32(15))
	aT = aR ^ 15104
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if aU != 0 {
		goto L
	}
	O = aT
	a0 = aS
M:
	a1 = *(*int32)(unsafe.Add(a, uint32(t)))
	a2 = O * 81
	a3 = 7
	P = 5
	Q = base.I32_rotl(a2+base.I32_rotl(a0+O*9, a3)*P, a3) * P
	R = Q ^ a2 + base.I32_rotl(Q, int32(14))
	S = R ^ Q + base.I32_rotl(R, int32(26))
	a4 = S ^ R + base.I32_rotl(S, P)
	a5 = a4 ^ S + base.I32_rotl(a4, int32(24))
	T = aQ - 1
	a6 = a5 & T
	a7 = a1 + a6*20
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if a8 == 0 {
		o = h
		goto e
	}
	d = a7
	U = 0
	a9 = a8
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if a9 != a5|-2147483648 {
		goto j
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(t)+12))
	ba = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if base.B2i32(b9 == 0)|base.B2i32(ba != u) != 0 {
		goto s
	}
	ca = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ca != 0 {
		goto s
	}
	cb = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if cb == 0 {
		goto t
	}
s:
	m.StepsLeft = b - 1
	cc = Fn18578(m, ba, u)
	a = m.M
	b = m.StepsLeft
	if cc != 0 {
		goto j
	}
	cd = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if cd != 0 {
		goto j
	}
	ce = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if ce == 0 {
		goto t
	}
j:
	bb = U + (a6 + 1)
	if bb&T != 0 {
		goto O
	}
	V = a1
P:
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	if W == 0 {
		o = h
		goto e
	}
	bc = U + 1
	if uint32(bc) <= uint32((bb-W)&T) {
		d = V
		U = bc
		a9 = W
		goto N
	}
	o = h
e:
	if o != l0 {
		goto a
	}
	cg = *(*int32)(unsafe.Add(a, uint32(k)+48))
	ch = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	ci = Fn5156(m, cg, ch, 0)
	a = m.M
	b = m.StepsLeft
	cj = m.ExcPending
	if cj != 0 {
		goto f
	}
	m.StepsLeft = b
	return
G:
	ay = ax
	az = aw
	A = s + 1
	aA = av
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = (az + ay&255) * 9
	aB = base.I32_rotl(B+aA, int32(7)) * 5
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if aC != 0 {
		ay = aC
		az = B
		A = A + 1
		aA = aB
		goto Q
	}
	C = B
	aD = aB
	goto H
R:
	b4 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	n = b4
	goto d
r:
	goto R
J:
	J = c + 20
	goto K
f:
	m.StepsLeft = b
	return
L:
	aV = aU
	aW = aT
	L = u + 1
	aX = aS
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = (aW + aV&255) * 9
	aY = base.I32_rotl(N+aX, int32(7)) * 5
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if aZ != 0 {
		aV = aZ
		aW = N
		L = L + 1
		aX = aY
		goto S
	}
	O = N
	a0 = aY
	goto M
T:
	cf = *(*int32)(unsafe.Add(a, uint32(d)+16))
	o = cf
	goto e
t:
	goto T
O:
	V = d + 20
	goto P
w:
	bi = bh
	bj = bg
	X = w + 1
	bk = bf
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Y = (bj + bi&255) * 9
	bl = base.I32_rotl(Y+bk, int32(7)) * 5
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if bm != 0 {
		bi = bm
		bj = Y
		X = X + 1
		bk = bl
		goto U
	}
	Z = Y
	bn = bl
	goto x
V:
	cq = *(*int32)(unsafe.Add(a, uint32(e)+16))
	p = cq
	goto b
m:
	goto V
z:
	ag = e + 20
	goto A
B:
	bF = bE
	bG = bD
	ai = y + 1
	bH = bC
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aj = (bG + bF&255) * 9
	bI = base.I32_rotl(aj+bH, int32(7)) * 5
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	if bJ != 0 {
		bF = bJ
		bG = aj
		ai = ai + 1
		bH = bI
		goto W
	}
	ak = aj
	bK = bI
	goto C
X:
	cB = *(*int32)(unsafe.Add(a, uint32(f)+16))
	q = cB
	goto c
o:
	goto X
E:
	ar = f + 20
	goto F
}
func Fn5495(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, j, u, k, v, w, x, y, z, A, f, l, c, n, o, p int32
	var d, q, e, B, r, s, g, t, C, h, D, E int32
	if l0 == 0 {
		goto h
	}
	i = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if 11 < uint32(i) {
		goto a
	}
	j = int32(1) << (uint(i) % 32)
	if j&408 == 0 {
		goto i
	}
	if l1 == 0 {
		goto j
	}
	if l2 < 0 {
		goto k
	}
	m.StepsLeft = a - 1
	z = Fn5057(m, l1, l2)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	f = z
l:
	if f != 0 {
		l = f
		goto c
	}
m:
	m.StepsLeft = a
	return
h:
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
c:
	c = *(*int32)(unsafe.Add(b, uint32(l0)+40))
	if base.B2i32(c == 0)|base.B2i32(c == l0+44) != 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	if n == 0 {
		h = c
		goto e
	}
	o = *(*int32)(unsafe.Add(b, uint32(n)+80))
	if o == 0 {
		h = c
		goto e
	}
	p = -1
	if c == 0 {
		g = p
		goto f
	}
	d = o
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if d == 0 {
		g = p
		goto f
	}
	q = *(*int32)(unsafe.Add(b, uint32(d)+16))
	if q != 0 {
		goto o
	}
g:
	s = *(*int32)(unsafe.Add(b, uint32(d)+20))
	if s != 0 {
		d = s
		goto n
	}
	g = 0
f:
	t = g
p:
	if t != 0 {
		goto d
	}
	C = *(*int32)(unsafe.Add(b, uint32(l0)+40))
	h = C
e:
	D = *(*int32)(unsafe.Add(b, _consts[60]))
	m.StepsLeft = a - 1
	m.T0[D].(func(*base.Module, int32))(m, h)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto b
	}
d:
	*(*int32)(unsafe.Add(b, uint32(l0)+44)) = 0
	*(*int32)(unsafe.Add(b, uint32(l0)+40)) = l
	goto a
i:
	if j&2054 == 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	if l2 < 0 {
		goto q
	}
	k = l2
r:
	m.StepsLeft = a - 1
	v = Fn5439(m, u, l0, l1, k)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	if 0 <= v {
		goto a
	}
	goto m
q:
	k = -1
	goto r
b:
	m.StepsLeft = a
	return
j:
	l = 0
	goto c
k:
	m.StepsLeft = a - 1
	x = Fn5058(m, l1)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	f = x
	goto l
o:
	e = q
s:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(c) < uint32(e+20) {
		goto t
	}
	B = *(*int32)(unsafe.Add(b, uint32(e)+4))
	if !(uint32(B) < uint32(c)) {
		t = 1
		goto p
	}
t:
	r = *(*int32)(unsafe.Add(b, uint32(e)))
	if r != 0 {
		e = r
		goto s
	}
	goto g
	goto g
}
func Fn5509(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var k, q, l, b, r, f, g, h, n, s, o, e, p, d, t, u int32
	var v, w, x, y, z, i, j, A int32
	k = 0
	if base.B2i32(l0 == k)|base.B2i32(l1 == k) != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if q != 1 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if l == 0 {
		goto a
	}
	b = l
d:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if r == 0 {
		goto e
	}
f:
	p = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if p != 0 {
		b = p
		goto d
	}
a:
	m.StepsLeft = c
	return
g:
	d = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if d != 0 {
		goto h
	}
i:
	i = *(*int32)(unsafe.Add(a, uint32(b)+28))
	j = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if j != 0 {
		goto j
	}
k:
	if i != 0 {
		goto l
	}
m:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	m.StepsLeft = c - 1
	Fn5435(m, b)
	a = m.M
	c = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto n
	}
	goto a
e:
	f = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if f == l1 {
		goto o
	}
	if f == 0 {
		goto p
	}
	if l1 == 0 {
		goto q
	}
	g = f
	h = l1
r:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if n != s {
		goto s
	}
	o = 1
	if n != 0 {
		g = g + o
		h = h + o
		goto r
	}
	e = 1
b:
	if e != 0 {
		goto g
	}
	goto f
o:
	e = 1
	goto b
p:
	e = 0
	goto b
q:
	e = 0
	goto b
s:
	e = 0
	goto b
h:
	t = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if t == 2 {
		goto t
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if b == w {
		goto u
	}
v:
	y = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if y != b {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = z
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	goto i
t:
	u = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if u != b {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = v
	goto c
u:
	x = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = x
	goto v
j:
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = i
	goto k
l:
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = j
	goto m
n:
	m.StepsLeft = c
	return
}
func Fn5521(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, d, j, k, e, l, n, f, o, p, g, q, r, h, s, t int32
	var c int64
	i = *(*int32)(unsafe.Add(a, _consts[71]))
	if i != 0 {
		goto c
	}
d:
	m.StepsLeft = b
	return
c:
	d = *(*int32)(unsafe.Add(a, _consts[72]))
	if d != 0 {
		goto e
	}
f:
	e = *(*int32)(unsafe.Add(a, _consts[73]))
	if e != 0 {
		goto g
	}
h:
	f = *(*int32)(unsafe.Add(a, _consts[74]))
	if f != 0 {
		goto i
	}
j:
	g = *(*int32)(unsafe.Add(a, _consts[75]))
	if g != 0 {
		goto k
	}
l:
	h = *(*int32)(unsafe.Add(a, _consts[76]))
	if h != 0 {
		goto m
	}
b:
	*(*int32)(unsafe.Add(a, _consts[77])) = 0
	c = 0
	*(*int64)(unsafe.Add(a, _consts[78])) = c
	*(*int64)(unsafe.Add(a, _consts[76])) = c
	*(*int64)(unsafe.Add(a, _consts[74])) = c
	*(*int64)(unsafe.Add(a, _consts[73])) = c
	*(*int64)(unsafe.Add(a, _consts[72])) = c
	*(*int64)(unsafe.Add(a, _consts[79])) = c
	goto d
e:
	j = *(*int32)(unsafe.Add(a, _consts[60]))
	m.StepsLeft = b - 1
	m.T0[j].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		goto f
	}
a:
	m.StepsLeft = b
	return
g:
	l = *(*int32)(unsafe.Add(a, _consts[60]))
	m.StepsLeft = b - 1
	m.T0[l].(func(*base.Module, int32))(m, e)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto h
i:
	o = *(*int32)(unsafe.Add(a, _consts[60]))
	m.StepsLeft = b - 1
	m.T0[o].(func(*base.Module, int32))(m, f)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto j
k:
	q = *(*int32)(unsafe.Add(a, _consts[60]))
	m.StepsLeft = b - 1
	m.T0[q].(func(*base.Module, int32))(m, g)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto l
m:
	s = *(*int32)(unsafe.Add(a, _consts[60]))
	m.StepsLeft = b - 1
	m.T0[s].(func(*base.Module, int32))(m, h)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn5597(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var j, f, g, u, k, l, n, v, w, h, x, c, o, p, d, y int32
	var q, r, s, i, t, e int32
	j = 0
	if l0 == j {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if f == 0 {
		goto a
	}
	if l1 == 0 {
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if w == 18 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if h == 0 {
		c = l1
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(h)+4))
	switch x - 14 {
	case 0:
		goto f
	default:
		e = h
	case 3:
		c = l1
		goto c
	}
b:
	m.StepsLeft = b
	return e
a:
	m.StepsLeft = b
	return 0
e:
	g = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if g == 0 {
		e = j
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(g)+4))
	k = u - 2
	if base.B2i32(k == 0)|base.B2i32(k == 16) != 0 {
		e = j
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(f)))
	if l == g {
		goto g
	}
	n = g
h:
	v = *(*int32)(unsafe.Add(a, uint32(n)+12))
	m.StepsLeft = b
	return v
g:
	n = l
	goto h
c:
	o = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if o == c {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if p != 0 {
		goto i
	}
	r = c
j:
	s = r
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = *(*int32)(unsafe.Add(a, uint32(s)+20))
	if base.B2i32(i == 0)|base.B2i32(i == o) != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if t == 0 {
		s = i
		goto k
	}
	e = t
	goto b
f:
	c = h
	goto c
l:
	e = d
	goto b
i:
	d = p
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)+4))
	switch y - 14 {
	case 0, 3:
		goto n
	default:
		goto l
	}
d:
	r = d
	goto j
n:
	q = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if q != 0 {
		d = q
		goto m
	}
	goto d
	goto d
}
func Fn5604(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.StepsLeft
	a := m.M
	var h, i, l, n, f, o, p, j, q, k, v, b, c, r, s, w int32
	var d, t, x, u, g int32
	if l0 == 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if h == 0 {
		goto a
	}
	if l1 != 0 {
		goto e
	}
	f = *(*int32)(unsafe.Add(a, uint32(h)+4))
	o = *(*int32)(unsafe.Add(a, uint32(f)+4))
	p = o - 2
	if p != 0 {
		goto f
	}
	k = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if k == 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(k)+4))
	b = k
	c = v
b:
	if c == 9 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if r != 0 {
		g = r
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if s == 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(h)))
	d = s
g:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	if d == w {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if t != 0 {
		goto h
	}
d:
	u = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if u != 0 {
		d = u
		goto g
	}
a:
	g = 0
c:
	m.StepsLeft = e
	return g
e:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = i - 2
	if base.B2i32(l == 0)|base.B2i32(l == 16) != 0 {
		b = l1
		c = i
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if n == 0 {
		b = l1
		c = i
		goto b
	}
	g = n
	goto c
f:
	if p != 16 {
		b = f
		c = o
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(f)))
	if j == 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if q != 18 {
		b = j
		c = q
		goto b
	}
	goto a
h:
	x = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if x != 9 {
		g = t
		goto c
	}
	goto d
	goto d
}
func Fn5617(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, e, f, i, j, k, c, l, n, o, g, p, q, r int32
	var d int64
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if h == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(h)+200))
	if e == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if f != 0 {
		*(*int32)(unsafe.Add(a, uint32(f))) = 4
		i = *(*int32)(unsafe.Add(a, uint32(f)+24))
		*(*int32)(unsafe.Add(a, uint32(e)+4)) = i
		*(*int32)(unsafe.Add(a, uint32(f)+24)) = l1
		j = *(*int32)(unsafe.Add(a, uint32(e)+16))
		*(*int32)(unsafe.Add(a, uint32(e)+16)) = j - 1
		m.StepsLeft = b
		return f
	}
b:
	k = *(*int32)(unsafe.Add(a, _consts[61]))
	m.StepsLeft = b - 1
	c = m.T0[k].(func(*base.Module, int32) int32)(m, 48)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if c != 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, _consts[60]))
	m.StepsLeft = b - 1
	m.T0[n].(func(*base.Module, int32))(m, l1)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 15
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if g != 0 {
		goto e
	}
c:
	m.StepsLeft = b
	return 0
a:
	m.StepsLeft = b
	return 0
d:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(c))) = d
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = l1
	*(*int32)(unsafe.Add(a, uint32(c))) = 4
	m.StepsLeft = b
	return c
e:
	p = *(*int32)(unsafe.Add(a, uint32(g)+132))
	q = *(*int32)(unsafe.Add(a, uint32(g)+128))
	m.StepsLeft = b - 1
	Fn5520(m, p, 0, q, 12, g+136)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn5621(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, f, d, j, i, k, l, c, n, g, o, p, q int32
	var e int64
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if h == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(h)+200))
	if f == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if d != 0 {
		*(*int32)(unsafe.Add(a, uint32(d))) = 2
		j = *(*int32)(unsafe.Add(a, uint32(d)+24))
		*(*int32)(unsafe.Add(a, uint32(f)+4)) = j
		i = 0
		*(*int32)(unsafe.Add(a, uint32(d)+24)) = i
		*(*int32)(unsafe.Add(a, uint32(d)+8)) = base.B2i32(l1 != i)
		k = *(*int32)(unsafe.Add(a, uint32(f)+16))
		*(*int32)(unsafe.Add(a, uint32(f)+16)) = k - 1
		m.StepsLeft = b
		return d
	}
a:
	l = *(*int32)(unsafe.Add(a, _consts[61]))
	m.StepsLeft = b - 1
	c = m.T0[l].(func(*base.Module, int32) int32)(m, 48)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	if c != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 15
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if g != 0 {
		goto e
	}
c:
	m.StepsLeft = b
	return 0
b:
	m.StepsLeft = b
	return 0
d:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(c))) = e
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = base.B2i32(l1 != 0)
	*(*int32)(unsafe.Add(a, uint32(c))) = 2
	m.StepsLeft = b
	return c
e:
	o = *(*int32)(unsafe.Add(a, uint32(g)+132))
	p = *(*int32)(unsafe.Add(a, uint32(g)+128))
	m.StepsLeft = b - 1
	Fn5520(m, o, 0, p, 12, g+136)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	goto c
	goto c
}
func Fn5665(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var j, d, k, l, n, o, e, w, p, q, f, x, r, g, y, s int32
	var t, u, h, z, v, i, A, c int32
	if l0 == 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if j == 0 {
		goto a
	}
	if l1 == 0 {
		goto e
	}
	s = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	if uint32(s-3) < 6 {
		goto c
	}
	t = 0
	u = s - 1
	if base.B2i32(u == t)|base.B2i32(u == 19) != 0 {
		goto c
	}
	c = t
b:
	m.StepsLeft = a
	return c
a:
	m.StepsLeft = a
	return 0
e:
	d = *(*int32)(unsafe.Add(b, uint32(j)+4))
	if d == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(b, uint32(d)+4))
	if 13 < uint32(k) {
		goto a
	}
	l = int32(1) << (uint(k) % 32)
	if l&2146 == 0 {
		goto f
	}
	f = *(*int32)(unsafe.Add(b, uint32(d)+12))
	if f == 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(b, uint32(f)+4))
	if x == 1 {
		c = f
		goto b
	}
	r = f
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	g = *(*int32)(unsafe.Add(b, uint32(r)+24))
	if g == 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(b, uint32(g)+4))
	if y != 1 {
		r = g
		goto g
	}
	c = g
	goto b
f:
	n = 0
	if l&8704 == n {
		c = n
		goto b
	}
	if d == 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(b, uint32(d)+12))
	if o == 0 {
		goto d
	}
	e = o
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	w = *(*int32)(unsafe.Add(b, uint32(e)+4))
	if w == 1 {
		goto i
	}
	p = *(*int32)(unsafe.Add(b, uint32(e)+24))
	if p != 0 {
		e = p
		goto h
	}
d:
	q = 0
j:
	m.StepsLeft = a
	return q
i:
	q = e
	goto j
c:
	h = *(*int32)(unsafe.Add(b, uint32(l1)+24))
	if h == 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(b, uint32(h)+4))
	if z == 1 {
		c = h
		goto b
	}
	v = h
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	i = *(*int32)(unsafe.Add(b, uint32(v)+24))
	if i == 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(b, uint32(i)+4))
	if A != 1 {
		v = i
		goto k
	}
	c = i
	goto b
}
func Fn5671(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var o, c, p, e, q, d, r, s, f, j, k, t, u, g, h, v int32
	var w, x, y, l, i, z, A, n int32
	o = *(*int32)(unsafe.Add(b, _consts[61]))
	m.StepsLeft = a - 1
	c = m.T0[o].(func(*base.Module, int32) int32)(m, 44)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = l0
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(c))) = 0
	switch l0 - 5 {
	case 0, 3:
		goto d
	default:
	}
e:
	f = 0
	if l1 == f {
		g = f
		h = f
		goto b
	}
	j = f
	k = l1
f:
	m.StepsLeft = a - 1
	t = Fn5058(m, k)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	g = j
	h = t
b:
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = h
	if g != 0 {
		goto g
	}
h:
	if l2 != 0 {
		goto i
	}
	l = 0
j:
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = l
	if l3 != 0 {
		goto k
	}
	i = l2
l:
	if i != 0 {
		goto m
	}
	n = 0
n:
	*(*int32)(unsafe.Add(b, uint32(c)+40)) = l5
	*(*int64)(unsafe.Add(b, uint32(c)+32)) = 0
	*(*int32)(unsafe.Add(b, uint32(c)+28)) = l4
	*(*int32)(unsafe.Add(b, uint32(c)+24)) = n
	m.StepsLeft = a
	return c
a:
	m.StepsLeft = a
	return 0
c:
	e = 0
	m.StepsLeft = a - 1
	Fn5520(m, e, e, e, 20, e)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = a
	return c
d:
	m.StepsLeft = a - 1
	d = Fn5670(m, l1)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if d == 0 {
		goto e
	}
	s = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if s == 0 {
		g = d
		h = 0
		goto b
	}
	j = d
	k = d
	goto f
g:
	v = *(*int32)(unsafe.Add(b, _consts[60]))
	m.StepsLeft = a - 1
	m.T0[v].(func(*base.Module, int32))(m, g)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto h
i:
	m.StepsLeft = a - 1
	x = Fn5058(m, l2)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	l = x
	goto j
k:
	i = l3
	goto l
m:
	m.StepsLeft = a - 1
	z = Fn5058(m, i)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	n = z
	goto n
}
func Fn5697(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, c, n, o, e, p, q, r, s, f, t, g, h, u, d, v int32
	var w, i, j, k int32
	l = m.G0
	c = l - 16
	m.G0 = c
	if l2 == 2 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = s + 1
	f = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if f != 0 {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, _consts[80]))
	g = t
	h = 13691308
d:
	u = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(c))) = l4
	d = 0
	m.StepsLeft = b - 1
	v = Fn5530(m, f, g, u, l0, l1, 11, l2, 2, d, l4, d, d, d, l3, c)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto e
	}
	if v < 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = l2
	i = 1
	j = 2
	if base.B2i32(uint32(l2-i) < uint32(j))|base.B2i32(uint32(l2-115) < uint32(j)) != 0 {
		k = i
		goto g
	}
	k = base.B2i32(uint32(l2-1500) < 100)
g:
	if k == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 1
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+44)) = 8589934593
	n = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = n + 1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	e = 0
	p = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	m.StepsLeft = b - 1
	Fn5520(m, o, e, p, 11, e)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q == 0 {
		goto a
	}
e:
	m.StepsLeft = b
	return
c:
	g = 0
	h = l0 + 80
	goto d
f:
	*(*int64)(unsafe.Add(a, uint32(l0)+44)) = 8589934593
	goto a
}
func Fn5713(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, f, e, w, x, y, z, A, B, C, j, D, k, E, F, l int32
	var G, H, I, J, n, o, p, q, K, L, r, N, O, P, d, s int32
	var Q, V, R, W, X, Y, Z, aa, S, t, u, T, ab, g, ac, c int32
	var ad, h, ae, af, ag, ah, ai, aj, U, ak, al, am, an int32
	var v int64
	i = 0
	if base.B2i32(l0 == i)|(base.B2i32(l3 == i)|base.B2i32(l2 == i)) != 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, _consts[81]))
	if f == 0 {
		goto c
	}
	e = 0
	if base.B2i32(f == e)|base.B2i32(l0 == e) != 0 {
		g = e
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if w == 0 {
		g = e
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(f)+16))
	y = base.I32_rotl(x, int32(15))
	z = x ^ 15104
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if A != 0 {
		goto h
	}
	l = z
	G = y
i:
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	I = l * 81
	J = 7
	n = 5
	o = base.I32_rotl(I+base.I32_rotl(G+l*9, J)*n, J) * n
	p = o ^ I + base.I32_rotl(o, int32(14))
	q = p ^ o + base.I32_rotl(p, int32(26))
	K = q ^ p + base.I32_rotl(q, n)
	L = K ^ q + base.I32_rotl(K, int32(24))
	r = w - 1
	N = L & r
	O = H + N*20
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	if P == 0 {
		g = e
		goto b
	}
	d = O
	s = 0
	Q = P
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if Q != L|-2147483648 {
		goto d
	}
	V = *(*int32)(unsafe.Add(a, uint32(f)+12))
	R = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if base.B2i32(V == 0)|base.B2i32(R != l0) != 0 {
		goto e
	}
	W = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if W != 0 {
		goto e
	}
	X = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if X == 0 {
		goto f
	}
e:
	m.StepsLeft = b - 1
	Y = Fn18578(m, R, l0)
	a = m.M
	b = m.StepsLeft
	if Y != 0 {
		goto d
	}
	Z = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if Z != 0 {
		goto d
	}
	aa = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if aa == 0 {
		goto f
	}
d:
	S = s + (N + 1)
	if S&r != 0 {
		goto k
	}
	t = H
l:
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	if u == 0 {
		g = e
		goto b
	}
	T = s + 1
	if uint32(T) <= uint32((S-u)&r) {
		d = t
		s = T
		Q = u
		goto j
	}
	g = e
b:
	if g != 0 {
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, _consts[61]))
	m.StepsLeft = b - 1
	c = m.T0[ac].(func(*base.Module, int32) int32)(m, 28)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if c == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 0
	v = 0
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = v
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = v
	*(*int64)(unsafe.Add(a, uint32(c))) = v
	m.StepsLeft = b - 1
	af = Fn5058(m, l0)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = l5
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l4
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l2
	ah = *(*int32)(unsafe.Add(a, _consts[81]))
	m.StepsLeft = b - 1
	ai = Fn5145(m, ah, l0, c)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if 0 <= ai {
		goto c
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	if U != 0 {
		goto n
	}
g:
	am = *(*int32)(unsafe.Add(a, _consts[60]))
	m.StepsLeft = b - 1
	m.T0[am].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
c:
	m.StepsLeft = b
	return
h:
	B = A
	C = z
	j = l0 + 1
	D = y
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = (C + B&255) * 9
	E = base.I32_rotl(k+D, int32(7)) * 5
	F = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if F != 0 {
		B = F
		C = k
		j = j + 1
		D = E
		goto o
	}
	l = k
	G = E
	goto i
p:
	ab = *(*int32)(unsafe.Add(a, uint32(d)+16))
	g = ab
	goto b
f:
	goto p
k:
	t = d + 20
	goto l
a:
	m.StepsLeft = b
	return
m:
	h = 0
	m.StepsLeft = b - 1
	Fn5520(m, h, h, h, 19, h)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	m.StepsLeft = b
	return
n:
	ak = *(*int32)(unsafe.Add(a, _consts[60]))
	m.StepsLeft = b - 1
	m.T0[ak].(func(*base.Module, int32))(m, U)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto g
	goto g
}
func Fn5723(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, t, c, i, u, j, v, w, f, g, k, x, y, l, n, e int32
	var z, A, h, o, B, p, C, D, q, r, s, E int32
	d = 0
	t = m.G0
	c = t - 16
	m.G0 = c
	if l0 != 0 {
		goto b
	}
	f = d
	g = d
	k = 0
c:
	if f|g == 0 {
		goto d
	}
	l = f
	n = k
e:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l5
	*(*int32)(unsafe.Add(a, uint32(c))) = l4
	e = 0
	m.StepsLeft = b - 1
	z = Fn5530(m, g, l, n, e, l1, 18, l2, 2, e, l4, l5, e, e, l3, c)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z < 0 {
		goto f
	}
g:
	m.G0 = c + 16
	m.StepsLeft = b
	return
b:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if i == 0 {
		goto h
	}
	j = d
i:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = v + 1
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = j
	g = i
	k = w
	goto c
h:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = u
	goto i
d:
	x = *(*int32)(unsafe.Add(a, _consts[82]))
	y = *(*int32)(unsafe.Add(a, _consts[80]))
	l = y
	n = x
	goto e
a:
	m.StepsLeft = b
	return
f:
	h = 0
	if l0 != 0 {
		goto j
	}
	q = h
	r = h
	s = d
k:
	m.StepsLeft = b - 1
	Fn5520(m, s, r, q, 18, 0)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto g
j:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if o == 0 {
		goto l
	}
	p = h
m:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = C + 1
	D = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = D
	r = p
	s = o
	goto k
l:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = B
	goto m
}
func Fn5747(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, t, c, i, u, j, v, w, f, g, k, x, y, l, n, e int32
	var z, A, h, o, B, p, C, D, q, r, s, E int32
	d = 0
	t = m.G0
	c = t - 16
	m.G0 = c
	if l0 != 0 {
		goto b
	}
	f = d
	g = d
	k = 0
c:
	if f|g == 0 {
		goto d
	}
	l = f
	n = k
e:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l5
	*(*int32)(unsafe.Add(a, uint32(c))) = l4
	e = 0
	m.StepsLeft = b - 1
	z = Fn5530(m, g, l, n, e, l1, 19, l2, 2, e, l4, l5, e, e, l3, c)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z < 0 {
		goto f
	}
g:
	m.G0 = c + 16
	m.StepsLeft = b
	return
b:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if i == 0 {
		goto h
	}
	j = d
i:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = v + 1
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = j
	g = i
	k = w
	goto c
h:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = u
	goto i
d:
	x = *(*int32)(unsafe.Add(a, _consts[82]))
	y = *(*int32)(unsafe.Add(a, _consts[80]))
	l = y
	n = x
	goto e
a:
	m.StepsLeft = b
	return
f:
	h = 0
	if l0 != 0 {
		goto j
	}
	q = h
	r = h
	s = d
k:
	m.StepsLeft = b - 1
	Fn5520(m, s, r, q, 19, 0)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto g
j:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if o == 0 {
		goto l
	}
	p = h
m:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = C + 1
	D = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = D
	r = p
	s = o
	goto k
l:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = B
	goto m
}
func Fn5751(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, d, q, i, r, s, t, u, c, j, k, v, e, f, w, l int32
	var n, x, o, y, z, A, B, p, g int32
	if l1 != 0 {
		goto c
	}
d:
	m.StepsLeft = b
	return
c:
	if l0 != 0 {
		goto e
	}
f:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if i != 0 {
		goto g
	}
h:
	t = *(*int32)(unsafe.Add(a, _consts[60]))
	m.StepsLeft = b - 1
	m.T0[t].(func(*base.Module, int32))(m, l1)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = b
	return
b:
	j = *(*int32)(unsafe.Add(a, uint32(c)+8))
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	v = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if v <= k {
		goto i
	}
	p = j
	g = k
j:
	*(*int32)(unsafe.Add(a, uint32(c))) = g + 1
	*(*int32)(unsafe.Add(a, uint32(p+g<<2))) = l1
	goto d
e:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if h != 0 {
		c = h
		goto b
	}
	m.StepsLeft = b - 1
	d = Fn5758(m, l0, 40)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = d
	if d != 0 {
		c = d
		goto b
	}
	goto f
a:
	m.StepsLeft = b
	return
g:
	r = *(*int32)(unsafe.Add(a, _consts[60]))
	m.StepsLeft = b - 1
	m.T0[r].(func(*base.Module, int32))(m, i)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto h
i:
	e = 4
	m.StepsLeft = b - 1
	f = Fn5549(m, j, e, c+e, e)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if f != 0 {
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = f
		B = *(*int32)(unsafe.Add(a, uint32(c)))
		p = f
		g = B
		goto j
	}
	l = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if n == l {
		goto k
	}
	o = l
l:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = y + 1
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn5520(m, n, o, z, 19, 0)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	m.StepsLeft = b
	return
k:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	o = x
	goto l
}
func Fn5827(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, h, i, e, q, r, s, j, t, k, u, f, v, l, n, w int32
	var o, x, p, y, g, z, c int32
	d = 0
	if l0 == d {
		c = d
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if h == 0 {
		c = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if i != 0 {
		goto d
	}
	e = h
e:
	q = *(*int32)(unsafe.Add(a, uint32(e)+4))
	switch q - 1 {
	case 0, 1:
		goto f
	default:
		c = d
	case 17:
		goto g
	}
a:
	m.StepsLeft = b
	return c
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 6
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	c = 0
	goto a
f:
	l = *(*int32)(unsafe.Add(a, uint32(e)+36))
	if l == 0 {
		c = d
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if n == 0 {
		c = d
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	m.StepsLeft = b - 1
	o = Fn5542(m, w, n, -1)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	if o != 0 {
		c = o
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if p != 0 {
		goto h
	}
	g = 0
	m.StepsLeft = b - 1
	Fn5520(m, g, g, g, 1, g)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	goto c
g:
	r = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if r == 0 {
		c = d
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	m.StepsLeft = b - 1
	j = Fn5542(m, s, 8482406, -1)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	if j != 0 {
		c = j
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if k != 0 {
		goto i
	}
	f = 0
	m.StepsLeft = b - 1
	Fn5520(m, f, f, f, 1, f)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	goto c
d:
	e = i
	goto e
b:
	m.StepsLeft = b
	return 0
i:
	m.StepsLeft = b - 1
	Fn6049(m, k)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	goto c
h:
	m.StepsLeft = b - 1
	Fn6049(m, p)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	goto c
	goto c
}
func Fn5979(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, f, c, g, h, i, j, k, l, n, o, p, q, r, s, t int32
	var u, v, w, x int32
	var d int64
	e = 0
	if base.B2i32(l0 == e)|base.B2i32(l1 == e) == e {
		goto b
	}
c:
	m.StepsLeft = b
	return 0
b:
	f = *(*int32)(unsafe.Add(a, _consts[61]))
	m.StepsLeft = b - 1
	c = m.T0[f].(func(*base.Module, int32) int32)(m, 44)
	a = m.M
	b = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if c == 0 {
		goto d
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(c))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l3
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	o = *(*int32)(unsafe.Add(a, uint32(n)+16))
	m.StepsLeft = b - 1
	p = Fn5897(m, o+48, 10, c)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if 0 <= p {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2
	r = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = r + 1
	s = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	Fn5520(m, s, t, u, 16, 0)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, _consts[60]))
	m.StepsLeft = b - 1
	m.T0[w].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x == 0 {
		goto c
	}
a:
	m.StepsLeft = b
	return 0
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2
	h = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = h + 1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	Fn5520(m, i, j, k, 16, 0)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = b
	return 0
e:
	m.StepsLeft = b
	return c
}
func Fn5996(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, l, c, n, o, p, e, q, r, s, f, t, g, u, v, w int32
	var h, i, x, j, y, k, z, A, B, C, D int32
	_ = n
	d = 0
	l = m.G0
	c = l - 16
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = d
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = d
	m.StepsLeft = a - 1
	n = Fn5867(m, c+8, l3, d)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(b, uint32(c)+8))
	m.StepsLeft = a - 1
	e = Fn5072(m, p, 8951942)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = e
	m.StepsLeft = a - 1
	r = Fn5867(m, c+12, l4, 0)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	f = Fn5072(m, e, r)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = f
	g = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if g != 0 {
		goto b
	}
	h = f
c:
	m.StepsLeft = a - 1
	i = Fn5072(m, h, 8951703)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = i
	m.StepsLeft = a - 1
	j = Fn5072(m, i, l5)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = j
	m.StepsLeft = a - 1
	k = Fn5072(m, j, 8987272)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = k
	m.StepsLeft = a - 1
	Fn5859(m, l0, 2, l1, l2, 0, k, l6, l7, l8, l9)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(b, uint32(c)+8))
	C = *(*int32)(unsafe.Add(b, _consts[60]))
	m.StepsLeft = a - 1
	m.T0[C].(func(*base.Module, int32))(m, B)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D == 0 {
		m.G0 = c + 16
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
b:
	u = *(*int32)(unsafe.Add(b, _consts[60]))
	m.StepsLeft = a - 1
	m.T0[u].(func(*base.Module, int32))(m, g)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = 0
	w = *(*int32)(unsafe.Add(b, uint32(c)+8))
	h = w
	goto c
}
func Fn6090(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var d, O, P, w, j, k, g, x, y, h, l, z, A, e, n, o int32
	var p, B, C, q, f, D, E, F, G, r, H, I, s, Q, R, i int32
	var S, J, t, K, L, N, u, v, T, U, V, c int32
	_ = S
	d = 0
	O = *(*int32)(unsafe.Add(a, uint32(l0)+312))
	if l1 == O {
		c = d
		goto a
	}
	if l1 != 0 {
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+484))
	N = *(*int32)(unsafe.Add(a, uint32(L)+20))
	if N == 2147483647 {
		c = d
		goto a
	}
	u = N
	v = L
d:
	T = *(*int32)(unsafe.Add(a, uint32(v)+24))
	if u < T {
		c = d
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(v)))
	V = *(*int32)(unsafe.Add(a, uint32(U+u*20)))
	c = V
a:
	m.StepsLeft = b
	return c
c:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+296))
	w = *(*int32)(unsafe.Add(a, uint32(P)+24))
	j = base.I32_rotl(w, int32(15))
	k = w ^ 15104
	g = 0
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = l1 + g
	y = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if y == 0 {
		e = j
		n = k
		goto b
	}
	h = (k + y) * 9
	l = base.I32_rotl(h+j, int32(7)) * 5
	if g == -2 {
		e = l
		n = h
		goto b
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(x+1))))
	if z == 0 {
		e = l
		n = h
		goto b
	}
	A = (h + z) * 9
	j = base.I32_rotl(A+l, int32(7)) * 5
	k = A
	g = g + 2
	goto e
f:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+484))
	f = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if f == 0 {
		c = d
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(q)+12))
	E = (f - 1) & C
	F = D + E<<3
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	if G == 0 {
		c = d
		goto a
	}
	r = F
	H = E
	I = G
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if base.B2i32(s == 2147483647)|base.B2i32(C != I) == 0 {
		goto h
	}
i:
	i = H + 1
	S = base.B2i32(i == f)
	if i == f {
		goto j
	}
	J = i
k:
	if i == f {
		goto l
	}
	t = r + 8
m:
	K = *(*int32)(unsafe.Add(a, uint32(t)))
	if K != 0 {
		r = t
		H = J
		I = K
		goto g
	}
	c = d
	goto a
n:
	o = e ^ n + base.I32_rotl(e, int32(14))
	p = e ^ o + base.I32_rotl(o, int32(26))
	B = p ^ o + base.I32_rotl(p, int32(5))
	C = B ^ p + base.I32_rotl(B, int32(24)) | -2147483648
	goto f
b:
	goto n
h:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	R = *(*int32)(unsafe.Add(a, uint32(Q+s<<3)))
	if R == l1 {
		u = s
		v = q
		goto d
	}
	goto i
j:
	J = 0
	goto k
l:
	t = D
	goto m
}
func Fn6095(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, c, k, e, d, g, f, l, p, q, r, s, t, u, n, h int32
	var o, i, v, w, x int32
	_, _ = s, w
	j = 0
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	k = *(*int32)(unsafe.Add(b, uint32(c)+16))
	e = k
	d = j
	g = k
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	f = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if f == 32 {
		goto a
	}
	if 2 <= uint32((f-9)&255) {
		goto f
	}
	if f != 10 {
		goto a
	}
	l = 1
	*(*int32)(unsafe.Add(b, uint32(c)+32)) = l
	p = *(*int32)(unsafe.Add(b, uint32(c)+28))
	*(*int32)(unsafe.Add(b, uint32(c)+28)) = p + l
g:
	n = d + 1
	if n < d {
		goto h
	}
	h = n
i:
	o = 1
	i = e + o
	v = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if v != 0 {
		e = i
		d = h
		g = g + o
		goto e
	}
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = i
	m.StepsLeft = a - 1
	w = Fn6056(m, l0)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto c
	}
	j = h
	goto d
a:
	u = *(*int32)(unsafe.Add(b, uint32(c)+32))
	*(*int32)(unsafe.Add(b, uint32(c)+32)) = u + 1
	goto g
j:
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = e
	if d < 5 {
		goto b
	}
	q = int32(*(*uint8)(unsafe.Add(b, uint32(c)+52)))
	if q&64 != 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(b, uint32(c)+20))
	if 249 < r-g {
		goto b
	}
	m.StepsLeft = a - 1
	s = Fn6056(m, l0)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto c
	}
b:
	m.StepsLeft = a
	return d
f:
	if f != 13 {
		goto j
	}
	goto a
c:
	m.StepsLeft = a
	return 0
h:
	h = 2147483647
	goto i
}
func Fn6153(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var j, k, l, n, o, p, f, g, c, h, i, q, r, d, s, t int32
	var u, e, v, w, x, y, z, A, B int32
	j = *(*int32)(unsafe.Add(a, uint32(l0)+472))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	l = *(*int32)(unsafe.Add(a, uint32(k)+16))
	n = 1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+204))
	if uint32(o) <= uint32(n) {
		goto b
	}
	p = o
c:
	f = l + p
	g = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if uint32(f) < uint32(g) {
		goto d
	}
	t = j
	u = f
e:
	e = u - l
	v = 0
	if v < e {
		goto f
	}
	w = v
g:
	x = 0
	if x <= e {
		goto h
	}
	y = x
i:
	z = y
	A = w
	B = int32(uint32(e) >> 31)
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+472)) = z
	*(*int32)(unsafe.Add(a, uint32(l0)+204)) = A
	m.StepsLeft = b
	return B
k:
	z = r
	A = 0
	B = 1
	goto j
b:
	p = n
	goto c
d:
	c = j
	h = f
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if c != 0 {
		goto m
	}
	r = 0
	switch i - 34 {
	case 0, 5:
		goto n
	default:
		d = r
	case 28:
		goto k
	}
a:
	s = h + 1
	if uint32(s) < uint32(g) {
		c = d
		h = s
		goto l
	}
	t = d
	u = g
	goto e
m:
	if i != c {
		goto o
	}
	q = 0
p:
	d = q
	goto a
o:
	q = c
	goto p
n:
	d = i
	goto a
f:
	w = e
	goto g
h:
	y = t
	goto i
}
func Fn6164(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var e, b, o, p, g, q, r, h, d, i, s, j, k, l, t, u int32
	var v, n, w, f int32
	e = 0
	if l1 < e {
		f = e
		goto b
	}
	m.StepsLeft = c - 1
	b = Fn6081(m)
	a = m.M
	c = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if b == 0 {
		f = e
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if p != 0 {
		goto d
	}
	d = 1
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = l2 & d
	i = int32(uint32(l2) >> (uint(d) % 32))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = i & d
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = int32(uint32(l2)>>7) & d
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = int32(uint32(l2)>>4) & d
	s = *(*int32)(unsafe.Add(a, uint32(b)+360))
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = s&8087648 | l2&133921791
	j = 8
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = i&6 | int32(uint32(l2)>>24)&j
	k = l2 ^ -1
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = int32(uint32(k)>>12) & d
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = int32(uint32(k)>>(uint(j)%32)) & d
e:
	m.StepsLeft = c - 1
	l = Fn6073(m, b, l0, l1, 2)
	a = m.M
	c = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if l != 0 {
		goto f
	}
	n = 0
g:
	m.StepsLeft = c - 1
	Fn6080(m, b)
	a = m.M
	c = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	f = n
b:
	m.StepsLeft = c
	return f
a:
	m.StepsLeft = c
	return 0
d:
	if b == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = 1
	g = l2 & 256
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = base.B2i32(int32(uint32(g)>>8) == 0)
	q = *(*int32)(unsafe.Add(a, uint32(b)+360))
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = q&6889572 | l2&74000869
	if g != 0 {
		goto i
	}
j:
	if l2&524288 == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if h == 0 {
		goto c
	}
	m.StepsLeft = c - 1
	Fn5539(m, h, 0)
	a = m.M
	c = m.StepsLeft
c:
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = 0
h:
	goto e
i:
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(r)+72)) = 2862
	goto j
f:
	m.StepsLeft = c - 1
	u = Fn6162(m, b, l)
	a = m.M
	c = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	n = u
	goto g
}
func Fn6239(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, g, h, s, t, u, v, d, w, i, x, y, z, j, A, k int32
	var l, c, e, n, f, B, o, C, D, E, F, G, H, I, J, p int32
	var q, K int32
	r = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if r != 0 {
		goto e
	}
f:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if h != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	u = m.T0[g].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	d = u
h:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	i = base.I32_rem_u_s(d, w)
	x = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if uint32(i) < uint32(x) {
		goto i
	}
	j = i
j:
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = A + j<<2
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	if l == 0 {
		goto c
	}
	e = l
	f = k
	c = e
	n = f
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if B != d {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o != 0 {
		goto l
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	I = m.T0[H].(func(*base.Module, int32, int32) int32)(m, G, l1)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I == 0 {
		goto b
	}
d:
	p = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if p != 0 {
		e = p
		f = c + 4
		c = e
		n = f
		goto k
	}
c:
	m.StepsLeft = b
	return 0
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 0
	goto f
g:
	m.StepsLeft = b - 1
	s = m.T0[h].(func(*base.Module, int32, int32) int32)(m, l1, g)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t == 0 {
		d = s
		goto h
	}
a:
	m.StepsLeft = b
	return 0
i:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	z = base.I32_rem_u_s(d, y)
	j = z
	goto j
m:
	q = *(*int32)(unsafe.Add(a, uint32(n)))
	if q == 0 {
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(q)))
	m.StepsLeft = b
	return K
b:
	goto m
l:
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	E = m.T0[o].(func(*base.Module, int32, int32, int32) int32)(m, C, l1, D)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E != 0 {
		goto d
	}
	goto b
	goto b
}
func Fn6626(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var L, aB, c, aC, aD, aE, f, N, j, k, aF, O, aG, l, g, P int32
	var Q, R, n, S, T, o, p, U, V, q, r, W, s, t, X, u int32
	var v, Y, Z, aa, ab, ac, ad, ae, af, aH, w, ag, ah, x, ai, y int32
	var z, aj, A, B, ak, C, D, al, am, h, aI, E, aJ, aK, F, an int32
	var aL, aM, ao, aN, aO, aP, G, aQ, ap, H, d, aq, ar, as, aR, at int32
	var I, au, J, e, av, aS, aT, aw, ax, ay, az, aA, i, K int32
	if l1 != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	L = Fn6420(m, 2)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if L != 0 {
		c = L
		goto c
	}
	F = 0
	an = 524554
h:
	m.StepsLeft = b - 1
	Fn11732(m)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11733(m, 8993003, 0, 8625352)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	ao = 0
	m.StepsLeft = b - 1
	Fn11734(m, 13, an, ao, ao)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if l1 != F {
		goto i
	}
j:
	K = 0
d:
	m.StepsLeft = b
	return K
k:
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	G = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aP == 0 {
		goto l
	}
	ap = 0
	m.StepsLeft = b - 1
	H = Fn6495(m, l0)
	a = m.M
	b = m.StepsLeft
	d = base.I32_div_s(H+7, int32(8))
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if aq == ap {
		goto m
	}
	if uint32(H+14) < 15 {
		goto n
	}
	ar = 1
	as = 0
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	at = 2
	I = as - aR<<(uint(at)%32)
	au = as
	J = d
	e = ap
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	av = 31
	aS = *(*int32)(unsafe.Add(a, uint32(l0)))
	aT = *(*int32)(unsafe.Add(a, uint32(aS+e&-4)))
	aw = 255
	ax = I >> (uint(av) % 32) & int32(uint32(aT)>>(uint(e<<3)%32)) & aw
	ay = ax + au
	*(*uint8)(unsafe.Add(a, uint32(J+(G-ar)))) = uint8(ay)
	az = 1
	aA = J - az
	if aA != 0 {
		I = I + az
		au = base.B2i32(uint32(ay&aw) < uint32(ax))
		J = aA
		e = int32(uint32(e+(ar-aq<<(uint(at)%32)))>>(uint(av)%32)) + e
		goto o
	}
p:
	i = d
b:
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	K = c
	goto d
c:
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if base.B2i32(aC != 0) == 0 {
		goto e
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if aD == 0 {
		goto e
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aE | 258
e:
	f = 0
	N = 1
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	k = j - N
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if aF&4 != 0 {
		goto q
	}
	if j == 0 {
		goto r
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l0)))
	w = *(*int32)(unsafe.Add(a, uint32(aH+k<<2)))
	ag = 0
	ah = 16
	x = int32(uint32(w) >> (uint(ah) % 32))
	if x != 0 {
		goto s
	}
	ai = ag
t:
	if x != 0 {
		goto u
	}
	y = w
v:
	z = int32(uint32(y) >> 8)
	if z != 0 {
		goto w
	}
	aj = 0
x:
	if z != 0 {
		goto y
	}
	A = y
z:
	B = int32(uint32(A) >> 4)
	if B != 0 {
		goto A
	}
	ak = 0
B:
	if B != 0 {
		goto C
	}
	C = A
D:
	D = int32(uint32(C) >> 2)
	if D != 0 {
		goto E
	}
	al = 0
F:
	if D != 0 {
		goto G
	}
	am = C
H:
	h = k<<5 | base.B2i32(w != ag) | ai | aj | ak | al + base.B2i32(1 < uint32(am))
f:
	aI = base.I32_div_s(h+7, int32(8))
	if uint32(h+14) < 15 {
		goto I
	}
	E = aI
J:
	m.StepsLeft = b - 1
	aJ = Fn6415(m, c, f, E)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if aJ != 0 {
		goto k
	}
	F = c
	an = 524301
	goto h
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = 2
	c = l1
	goto c
a:
	m.StepsLeft = b
	return 0
q:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 0 < O {
		goto K
	}
	ae = f
L:
	if j != 0 {
		goto M
	}
	af = 0
N:
	h = af
	goto f
K:
	aG = *(*int32)(unsafe.Add(a, uint32(l0)))
	l = aG
	g = k
	P = f
	Q = O
	R = f
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if g != 0 {
		goto P
	}
	n = -1
Q:
	S = 0
	T = 16
	o = *(*int32)(unsafe.Add(a, uint32(l)))
	p = int32(uint32(o) >> (uint(T) % 32))
	if p != 0 {
		goto R
	}
	U = S
S:
	V = 0
	if p != 0 {
		goto T
	}
	q = o
U:
	r = int32(uint32(q) >> 8)
	if r != 0 {
		goto V
	}
	W = V
W:
	if r != 0 {
		goto X
	}
	s = q
Y:
	t = int32(uint32(s) >> 4)
	if t != 0 {
		goto Z
	}
	X = 0
aa:
	if t != 0 {
		goto ab
	}
	u = s
ac:
	v = int32(uint32(u) >> 2)
	if v != 0 {
		goto ad
	}
	Y = 0
ae:
	if v != 0 {
		goto af
	}
	Z = u
ag:
	if g != 0 {
		goto ah
	}
	aa = U | base.B2i32(o != V) | W | X | Y + base.B2i32(1 < uint32(Z))
ai:
	ab = (n^-1)&32 + P + aa
	ac = 1
	ad = Q - ac
	if ad != 0 {
		l = l + 4
		g = g - ac
		P = ab
		Q = ad
		R = n
		goto O
	}
	ae = ab
	goto L
P:
	n = R
	goto Q
R:
	U = T
	goto S
T:
	q = p
	goto U
V:
	W = 8
	goto W
X:
	s = r
	goto Y
Z:
	X = 4
	goto aa
ab:
	u = t
	goto ac
ad:
	Y = 2
	goto ae
af:
	Z = v
	goto ag
ah:
	aa = S
	goto ai
M:
	af = ae
	goto N
r:
	h = 0
	goto f
s:
	ai = ah
	goto t
u:
	y = x
	goto v
w:
	aj = 8
	goto x
y:
	A = z
	goto z
A:
	ak = 4
	goto B
C:
	C = B
	goto D
E:
	al = 2
	goto F
G:
	am = D
	goto H
I:
	E = N
	goto J
i:
	m.StepsLeft = b - 1
	Fn6418(m, F)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto j
l:
	aQ = 0
	*(*uint8)(unsafe.Add(a, uint32(G))) = uint8(aQ)
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	K = c
	goto d
m:
	if uint32(H+14) < 15 {
		goto aj
	}
	if d == 0 {
		goto p
	}
	base.MemoryFill(m, G, int32(0), d)
	i = d
	goto b
aj:
	i = 0
	goto b
n:
	i = 0
	goto b
}
func Fn6635(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, p, e, q, i, r, d, s, g, j, k, t, u, v, l, w int32
	var x, n, y, h, z, A, o, c int32
	f = 0
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	switch p - 1 {
	case 0, 5:
		goto c
	default:
		c = f
	}
a:
	m.StepsLeft = b
	return c
c:
	e = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if e == 0 {
		c = f
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if q&1 == 0 {
		c = f
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	r = *(*int32)(unsafe.Add(a, uint32(e)+8))
	d = i + r
	s = *(*int32)(unsafe.Add(a, uint32(e)+12))
	g = i + s
	switch l1 + 1 {
	case 0:
	case 1:
		goto d
	case 2:
		goto e
	default:
		c = -1
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	h = y - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = h
	if h != 0 {
		c = h
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(g)))
	m.StepsLeft = b - 1
	Fn11750(m, z)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	o = 0
	*(*int32)(unsafe.Add(a, uint32(g))) = o
	c = o
	goto a
e:
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	n = x + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = n
	m.StepsLeft = b
	return n
d:
	j = 1
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	m.StepsLeft = b - 1
	k = Fn11748(m)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = k
	if k != 0 {
		c = j
		goto a
	}
	m.StepsLeft = b - 1
	Fn11732(m)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn11733(m, 8993003, 0, 8607344)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	l = 0
	m.StepsLeft = b - 1
	Fn11734(m, 13, 524303, l, l)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w == 0 {
		m.StepsLeft = b
		return -1
	}
b:
	m.StepsLeft = b
	return 0
}
func Fn6649(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, n, o, p, f, q, c, g, r, h, i, s, t, u, j int32
	var v, w, k, x, y, z, l int32
	if l2 != 0 {
		goto f
	}
g:
	m.StepsLeft = a - 1
	e = Fn6417(m)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if e != 0 {
		c = e
		goto b
	}
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8608459)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	f = 0
	m.StepsLeft = a - 1
	Fn11734(m, 13, 524301, f, f)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
b:
	g = 0
	m.StepsLeft = a - 1
	Fn6419(m, c, g, g)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	h = c + 8
	m.StepsLeft = a - 1
	i = Fn6582(m, l0, h, l1)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = i
	if i <= 0 {
		goto h
	}
	t = *(*int32)(unsafe.Add(b, uint32(h)))
	if t == 0 {
		goto i
	}
	if l2 == 0 {
		goto c
	}
	u = *(*int32)(unsafe.Add(b, uint32(l2)))
	if u != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(l2))) = c
c:
	l = c
j:
	m.StepsLeft = a
	return l
f:
	d = *(*int32)(unsafe.Add(b, uint32(l2)))
	if d != 0 {
		c = d
		goto b
	}
	goto g
a:
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8608459)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	k = 0
	m.StepsLeft = a - 1
	Fn11734(m, 13, j, k, k)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if l2 != 0 {
		goto k
	}
e:
	m.StepsLeft = a - 1
	Fn6418(m, c)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
h:
	j = 112
	goto d
i:
	j = 524301
	goto d
k:
	y = *(*int32)(unsafe.Add(b, uint32(l2)))
	if y != 0 {
		l = 0
		goto j
	}
	goto e
	goto e
}
func Fn6735(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, A, c, q, d, f, g, r, s, h, i, j, e, t, k, l int32
	var u, v, n, B, C, w, D, E, F, G, x, y, z, H, I, J int32
	var o int32
	p = 0
	A = m.G0
	c = A - 16
	m.G0 = c
	if base.B2i32(l0 == p)|base.B2i32(l1 == p) != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	if q == 0 {
		goto a
	}
	d = l0
	f = q
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if base.B2i32(g == 0)|base.B2i32(g != r) != 0 {
		k = g
		l = r
		goto b
	}
	s = 1
	h = l1 + s
	i = f + s
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	e = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if e == 0 {
		k = e
		l = j
		goto b
	}
	t = 1
	if e == j {
		h = h + t
		i = i + t
		goto g
	}
	k = e
	l = j
b:
	if k-l == 0 {
		goto h
	}
	u = d + 20
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	if v != 0 {
		d = u
		f = v
		goto f
	}
a:
	o = -1
c:
	m.G0 = c + 16
	m.StepsLeft = b
	return o
h:
	n = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = n
	B = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if B == n {
		goto d
	}
	C = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if C == 0 {
		goto d
	}
	w = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = w
	m.StepsLeft = b - 1
	D = Fn6723(m, d, c+8, c+12, c+4, 5)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto e
	}
	if D == 0 {
		o = w
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)+8))
	G = *(*int32)(unsafe.Add(a, uint32(c)+4))
	y = F
	z = G
i:
	H = *(*int32)(unsafe.Add(a, uint32(l2)))
	I = *(*int32)(unsafe.Add(a, uint32(l3)))
	m.StepsLeft = b - 1
	Fn11742(m, H, I, 8993003, 0)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = z
	*(*int32)(unsafe.Add(a, uint32(l2))) = y
	o = 1
	goto c
d:
	x = 0
	y = x
	z = x
	goto i
e:
	m.StepsLeft = b
	return 0
}
func Fn6737(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, A, d, B, C, D, E, F, G, e, r, s, H, I, t, g int32
	var i, j, u, k, l, n, h, v, o, p, w, x, y, J, z, K int32
	var L, N, f, O, q int32
	c = 0
	A = m.G0
	d = A - 32
	m.G0 = d
	if l1 == c {
		goto f
	}
	D = *(*int32)(unsafe.Add(b, uint32(l2)))
	m.StepsLeft = a - 1
	E = Fn6692(m, d+4, l1, D)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E == 0 {
		q = c
		goto c
	}
g:
	G = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if G != 5 {
		f = c
		goto b
	}
	e = l0
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	r = *(*int32)(unsafe.Add(b, uint32(e)+8))
	if r == 0 {
		goto d
	}
	s = *(*int32)(unsafe.Add(b, uint32(e)+12))
	if s == 0 {
		goto d
	}
	m.StepsLeft = a - 1
	H = Fn6699(m, d+4, r, s)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H == 0 {
		f = c
		goto b
	}
d:
	t = *(*int32)(unsafe.Add(b, uint32(e)+20))
	if t != 0 {
		goto i
	}
j:
	y = d + 4
	if l2 == 0 {
		goto k
	}
	J = *(*int32)(unsafe.Add(b, uint32(y)+12))
	*(*int32)(unsafe.Add(b, uint32(l2))) = J
	z = 1
l:
	if z == 0 {
		f = c
		goto b
	}
	m.StepsLeft = a - 1
	K = Fn6696(m, y)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	f = base.B2i32(K != 0)
b:
	m.StepsLeft = a - 1
	Fn6701(m, d+4)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	q = f
c:
	m.G0 = d + 32
	m.StepsLeft = a
	return q
f:
	m.StepsLeft = a - 1
	B = Fn6694(m, d+4)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B != 0 {
		goto g
	}
	q = c
	goto c
a:
	m.StepsLeft = a
	return 0
m:
	f = c
	goto b
n:
	N = *(*int32)(unsafe.Add(b, uint32(g+4)))
	if N == 5 {
		e = g
		goto h
	}
	goto m
i:
	g = e + 20
	i = t
o:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	j = int32(*(*uint8)(unsafe.Add(b, _consts[83])))
	u = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if base.B2i32(j == 0)|base.B2i32(j != u) != 0 {
		o = j
		p = u
		goto e
	}
	k = 8551512
	l = i + 1
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	n = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	h = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	if h == 0 {
		o = h
		p = n
		goto e
	}
	v = 1
	if h == n {
		k = k + v
		l = l + v
		goto p
	}
	o = h
	p = n
e:
	if o-p == 0 {
		goto n
	}
	w = g + 20
	x = *(*int32)(unsafe.Add(b, uint32(w)))
	if x != 0 {
		g = w
		i = x
		goto o
	}
	goto j
k:
	z = 0
	goto l
}
func Fn6779(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, o, c, p, e, h, i, q, j, r, s, t, u, v, w, x int32
	var k, y, l, z, d, A, B, C, D, n, E, F, f int32
	_, _ = B, E
	g = 0
	o = m.G0
	c = o - 16
	m.G0 = c
	if l0 == g {
		goto c
	}
	m.StepsLeft = a - 1
	p = Fn18539(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	e = p
d:
	h = 98
	m.StepsLeft = a - 1
	i = Fn18577(m, l1, h)
	b = m.M
	a = m.StepsLeft
	q = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if q == h {
		goto e
	}
	j = 0
f:
	if e == 0 {
		goto g
	}
	m.StepsLeft = a - 1
	d = Fn6314(m, 13225104)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if d == 0 {
		goto h
	}
	D = *(*int32)(unsafe.Add(b, uint32(d)+28))
	*(*int32)(unsafe.Add(b, uint32(d)+28)) = D & -1
	if j != 0 {
		goto i
	}
	n = 17
j:
	m.StepsLeft = a - 1
	E = Fn6329(m, d, 106, n, e)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	f = d
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return f
c:
	e = 0
	goto d
e:
	j = i
	goto f
g:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8676483)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = l0
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = l1
	t = *(*int32)(unsafe.Add(b, _consts[44]))
	m.StepsLeft = a - 1
	Fn11734(m, 2, t, 8908218, c)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(b, _consts[44]))
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8676483)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if v&-17 == 44 {
		goto k
	}
	l = 0
	m.StepsLeft = a - 1
	Fn11734(m, 32, 524290, l, l)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z == 0 {
		f = g
		goto b
	}
a:
	m.StepsLeft = a
	return 0
k:
	k = 0
	m.StepsLeft = a - 1
	Fn11734(m, 32, 128, k, k)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	f = g
	goto b
h:
	m.StepsLeft = a - 1
	B = Fn18532(m, e)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	f = 0
	goto b
i:
	n = 1
	goto j
}
func Fn6809(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, c, k, g, l, n, o, d, h, p, q, r, s, i, t int32
	var u, v, w, x, y, z, A, B, C, j, D int32
	if l0 == 0 {
		goto e
	}
	e = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	f = 1
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = e - f
	if e <= f {
		goto f
	}
b:
	m.StepsLeft = a
	return
e:
	m.StepsLeft = a
	return
g:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8686966)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	j = 0
	m.StepsLeft = a - 1
	Fn11734(m, 37, 107, j, j)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	m.StepsLeft = a
	return
f:
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	k = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+12)))
	if k&4 != 0 {
		d = c
		goto c
	}
	g = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if g == 0 {
		d = c
		goto c
	}
	m.StepsLeft = a - 1
	l = m.T0[g].(func(*base.Module, int32) int32)(m, l0)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == 0 {
		goto g
	}
	o = *(*int32)(unsafe.Add(b, uint32(l0)))
	d = o
c:
	h = *(*int32)(unsafe.Add(b, uint32(d)+32))
	if h == 0 {
		goto d
	}
	m.StepsLeft = a - 1
	p = m.T0[h].(func(*base.Module, int32) int32)(m, l0)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p != 0 {
		goto d
	}
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8686966)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	i = 0
	m.StepsLeft = a - 1
	Fn11734(m, 37, 102, i, i)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t == 0 {
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
d:
	u = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	Fn6249(m, u)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	m.StepsLeft = a - 1
	Fn11740(m, w, 8993003, 0)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	m.StepsLeft = a - 1
	Fn11740(m, y, 8993003, 0)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11740(m, l0, 8993003, 0)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn6976(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, h, i, j, k, l, n, f, o, p, q, r, s, t, c, u int32
	var v, w, g, x, y, z, A, B, C, D, E, F, d, G int32
	e = 0
	if 1 < uint32(l3) {
		goto b
	}
	h = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	i = *(*int32)(unsafe.Add(b, uint32(h)+4))
	if i == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	k = *(*int32)(unsafe.Add(b, uint32(j)+4))
	if base.B2i32(k == 0) == 0 {
		goto d
	}
b:
	m.StepsLeft = a - 1
	l = Fn6904(m, l0, l1, l2, l3, l4, l5, l6)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = a
	return l
d:
	f = 0
	if base.B2i32(l2 == f)|l3 == f {
		goto e
	}
	if l2|base.B2i32(l3 != 1) == 0 {
		goto f
	}
	m.StepsLeft = a - 1
	c = Fn8050(m, l0)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if c == 0 {
		goto g
	}
	m.StepsLeft = a - 1
	y = Fn6903(m, l0, c, l2, 0, l6)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y == 0 {
		d = e
		goto c
	}
	A = *(*int32)(unsafe.Add(b, uint32(l5)))
	B = *(*int32)(unsafe.Add(b, uint32(l4)))
	m.StepsLeft = a - 1
	C = Fn6903(m, l0, l1, A, B, l6)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C == 0 {
		d = e
		goto c
	}
	m.StepsLeft = a - 1
	E = Fn8068(m, l0, l1, c, l1, l6)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	d = base.B2i32(E != 0)
c:
	m.StepsLeft = a - 1
	Fn8047(m, c)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G == 0 {
		m.StepsLeft = a
		return d
	}
a:
	m.StepsLeft = a
	return 0
e:
	m.StepsLeft = a - 1
	o = Fn6903(m, l0, l1, l2, 0, l6)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = a
	return o
f:
	q = *(*int32)(unsafe.Add(b, uint32(l5)))
	r = *(*int32)(unsafe.Add(b, uint32(l4)))
	m.StepsLeft = a - 1
	s = Fn6903(m, l0, l1, q, r, l6)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = a
	return s
g:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8596300)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	g = 0
	m.StepsLeft = a - 1
	Fn11734(m, 16, 524304, g, g)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
}
func Fn7030(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var n, x, c, o, y, d, z, A, B, C, D, g, h, i, j, p int32
	var q, r, k, s, l, E, F, t, G, H, I, J, u, K, v, L int32
	var e, f, N, O, P, w int32
	n = 0
	x = m.G0
	c = x - 16
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = l3
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = n
	m.StepsLeft = a - 1
	o = Fn6370(m)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = o
	d = -1
	if o != 0 {
		goto d
	}
	w = d
e:
	m.G0 = c + 16
	m.StepsLeft = a
	return w
a:
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a - 1
	z = Fn7005(m, c+12, c+8, l4)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z == 0 {
		e = n
		f = d
		goto b
	}
	B = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	C = Fn7006(m, B, c+4)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if l4 != C {
		e = g
		f = d
		goto b
	}
	h = 0
	if l4 == h {
		l = h
		goto c
	}
	i = l3
	j = g
	p = l4
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	q = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	r = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if q == r {
		goto g
	}
	l = q - r
c:
	if l != 0 {
		e = g
		f = d
		goto b
	}
	E = *(*int32)(unsafe.Add(b, uint32(c)+12))
	F = *(*int32)(unsafe.Add(b, uint32(l5)))
	t = *(*int32)(unsafe.Add(b, uint32(F)+56))
	if t != 0 {
		goto h
	}
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8400526)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	u = 0
	m.StepsLeft = a - 1
	Fn11734(m, 16, 152, u, u)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	v = -1
i:
	L = *(*int32)(unsafe.Add(b, uint32(c)+4))
	e = L
	f = v
b:
	m.StepsLeft = a - 1
	Fn11740(m, e, 8993003, 0)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	Fn7004(m, O)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	w = f
	goto e
g:
	k = 1
	s = p - k
	if s != 0 {
		i = i + k
		j = j + k
		p = s
		goto f
	}
	l = h
	goto c
h:
	m.StepsLeft = a - 1
	G = m.T0[t].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, l2, E, l5)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	v = G
	goto i
}
func Fn7036(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, i, j, c, k, l, n, f, o, d, g, p, q, r, s, t int32
	var u, v, w, x, y, z, A, B, C, D, E, F, G, H, I, e int32
	var J int32
	if l1 == 0 {
		goto d
	}
	h = *(*int32)(unsafe.Add(b, uint32(l0)+40))
	m.StepsLeft = a - 1
	i = Fn6501(m, l1, h)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i != 0 {
		goto d
	}
b:
	m.StepsLeft = a
	return 0
d:
	c = 0
	if l2|l3 == c {
		e = c
		goto c
	}
	k = *(*int32)(unsafe.Add(b, uint32(l0)))
	l = *(*int32)(unsafe.Add(b, uint32(k)+148))
	if l != 0 {
		goto h
	}
	if l2 == 0 {
		goto e
	}
	B = *(*int32)(unsafe.Add(b, uint32(l0)+68))
	m.StepsLeft = a - 1
	C = Fn6501(m, l2, B)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C != 0 {
		goto e
	}
	m.StepsLeft = a - 1
	Fn6431(m, 0)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E == 0 {
		goto b
	}
a:
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a - 1
	Fn6431(m, e)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	m.StepsLeft = a
	return 1
h:
	if l4 != 0 {
		d = c
		g = l4
		goto f
	}
	n = *(*int32)(unsafe.Add(b, uint32(l0)+104))
	m.StepsLeft = a - 1
	f = Fn6427(m, n)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if f != 0 {
		d = f
		g = f
		goto f
	}
	goto b
f:
	if l2 == 0 {
		goto g
	}
	p = *(*int32)(unsafe.Add(b, uint32(l0)+68))
	q = *(*int32)(unsafe.Add(b, uint32(l0)))
	r = *(*int32)(unsafe.Add(b, uint32(q)+148))
	m.StepsLeft = a - 1
	s = m.T0[r].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l2, p, g)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s != 0 {
		goto g
	}
	m.StepsLeft = a - 1
	Fn6431(m, d)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto b
g:
	if l3 == 0 {
		e = d
		goto c
	}
	v = *(*int32)(unsafe.Add(b, uint32(l0)+72))
	w = *(*int32)(unsafe.Add(b, uint32(l0)))
	x = *(*int32)(unsafe.Add(b, uint32(w)+148))
	m.StepsLeft = a - 1
	y = m.T0[x].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l3, v, g)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != 0 {
		e = d
		goto c
	}
	m.StepsLeft = a - 1
	Fn6431(m, d)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto b
e:
	if l3 == 0 {
		e = c
		goto c
	}
	F = *(*int32)(unsafe.Add(b, uint32(l0)+72))
	m.StepsLeft = a - 1
	G = Fn6501(m, l3, F)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G != 0 {
		e = c
		goto c
	}
	m.StepsLeft = a - 1
	Fn6431(m, 0)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn7096(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, l, n, d, o, e, p, q, r, f, s, t, u, g, v, w int32
	var x, h, i, y, j, k int32
	c = 0
	if l4 == c {
		goto c
	}
	e = 0
	*(*int32)(unsafe.Add(b, uint32(l4))) = e
	if l2 == e {
		goto b
	}
	p = *(*int32)(unsafe.Add(b, uint32(l3)+12))
	if p != 0 {
		goto b
	}
	j = 1
d:
	*(*int32)(unsafe.Add(b, uint32(l4))) = j
	k = 1
e:
	m.StepsLeft = a
	return k
c:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8561919)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	d = 0
	m.StepsLeft = a - 1
	Fn11734(m, 15, 786690, d, d)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		m.StepsLeft = a
		return 0
	}
a:
	m.StepsLeft = a
	return 0
b:
	if l4 == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(b, uint32(l4))) = 0
	t = *(*int32)(unsafe.Add(b, uint32(l0)+96))
	u = *(*int32)(unsafe.Add(b, uint32(t)))
	if u == 1 {
		goto g
	}
	h = 0
h:
	i = h
i:
	if i == 0 {
		k = c
		goto e
	}
	y = *(*int32)(unsafe.Add(b, uint32(l4)))
	j = base.B2i32(y == 0)
	goto d
f:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8446889)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	f = 0
	m.StepsLeft = a - 1
	Fn11734(m, 15, 786690, f, f)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	i = 0
	goto i
g:
	g = int32(uint32(l1) >> 3)
	v = *(*int32)(unsafe.Add(b, uint32(l0)+92))
	if uint32(g) < uint32(v) {
		goto j
	}
k:
	h = 1
	goto h
j:
	w = *(*int32)(unsafe.Add(b, uint32(l0)+88))
	x = int32(*(*uint8)(unsafe.Add(b, uint32(w+g))))
	*(*int32)(unsafe.Add(b, uint32(l4))) = int32(uint32(x)>>(uint(l1&7)%32)) & 1
	goto k
}
func Fn7238(m *base.Module, l0 int32) {
	b := m.StepsLeft
	a := m.M
	var x, F, d, e, f, g, y, h, G, H, z, k, aj, l, I, n int32
	var J, K, ak, L, al, N, O, o, A, i, P, Q, B, p, am, q int32
	var R, r, S, T, an, U, ao, V, W, s, C, j, X, Y, D, t int32
	var ap, u, Z, v, aa, ab, aq, ac, ar, ad, ae, w, E, af, c, as int32
	var at, ag, au, ah, av, ai, aw int32
	x = 0
	if l0 == x {
		goto a
	}
	F = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = F
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if d == F {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if e == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	g = x
	y = x
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[84])))
	if h != 0 {
		goto k
	}
	G = 0
l:
	if G == 0 {
		goto m
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if z != 0 {
		goto n
	}
	k = 1
o:
	aj = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if z != aj {
		o = k
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)+4))
	I = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if I < l {
		o = k
		goto b
	}
	if I <= l {
		goto p
	}
q:
	if z != 0 {
		goto r
	}
	O = -1
s:
	o = O
b:
	A = o
f:
	if A != 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[85])))
	if i != 0 {
		goto t
	}
	P = 0
u:
	if P == 0 {
		goto v
	}
	B = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if B != 0 {
		goto w
	}
	p = 1
x:
	am = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if B != am {
		s = p
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)+4))
	R = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if R < q {
		s = p
		goto d
	}
	if R <= q {
		goto y
	}
z:
	if B != 0 {
		goto A
	}
	W = -1
B:
	s = W
d:
	C = s
g:
	if C != 0 {
		goto c
	}
	if f == 0 {
		goto C
	}
	j = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[86])))
	if j != 0 {
		goto D
	}
	X = 0
E:
	if X == 0 {
		goto F
	}
	D = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if D != 0 {
		goto G
	}
	t = 1
H:
	ap = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if D != ap {
		w = t
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(f)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if Z < u {
		w = t
		goto e
	}
	if Z <= u {
		goto I
	}
J:
	if D != 0 {
		goto K
	}
	ae = -1
L:
	w = ae
e:
	E = w
h:
	if E != 0 {
		goto c
	}
	c = y*28 + 13231056
i:
	if c == 0 {
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if as == 0 {
		goto M
	}
N:
	if c == 0 {
		goto O
	}
	au = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ah = au
P:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = ah
	if c == 0 {
		goto Q
	}
	av = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ai = av
R:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = ai
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = aw + 1
a:
	m.StepsLeft = b
	return
C:
	c = g + 13231056
	goto i
S:
	c = 0
	goto i
c:
	af = g + 28
	if af != 392 {
		g = af
		y = y + 1
		goto j
	}
	goto S
k:
	G = d
	goto l
m:
	if d != 0 {
		goto T
	}
	H = base.B2i32(h != 0)
U:
	A = H
	goto f
T:
	H = -1
	goto U
n:
	k = -1
	goto o
p:
	n = l<<2 - 4
	J = l + 1
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K = J - 1
	if K <= 0 {
		goto W
	}
	ak = *(*int32)(unsafe.Add(a, uint32(d)))
	L = *(*int32)(unsafe.Add(a, uint32(ak+n)))
	al = *(*int32)(unsafe.Add(a, uint32(h)))
	N = *(*int32)(unsafe.Add(a, uint32(al+n)))
	if uint32(N) < uint32(L) {
		o = k
		goto b
	}
	if uint32(N) <= uint32(L) {
		n = n - 4
		J = K
		goto V
	}
	goto q
W:
	A = 0
	goto f
r:
	O = 1
	goto s
t:
	P = e
	goto u
v:
	if e != 0 {
		goto X
	}
	Q = base.B2i32(i != 0)
Y:
	C = Q
	goto g
X:
	Q = -1
	goto Y
w:
	p = -1
	goto x
y:
	r = q<<2 - 4
	S = q + 1
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	T = S - 1
	if T <= 0 {
		goto aa
	}
	an = *(*int32)(unsafe.Add(a, uint32(e)))
	U = *(*int32)(unsafe.Add(a, uint32(an+r)))
	ao = *(*int32)(unsafe.Add(a, uint32(i)))
	V = *(*int32)(unsafe.Add(a, uint32(ao+r)))
	if uint32(V) < uint32(U) {
		s = p
		goto d
	}
	if uint32(V) <= uint32(U) {
		r = r - 4
		S = T
		goto Z
	}
	goto z
aa:
	C = 0
	goto g
A:
	W = 1
	goto B
D:
	X = f
	goto E
F:
	if f != 0 {
		goto ab
	}
	Y = base.B2i32(j != 0)
ac:
	E = Y
	goto h
ab:
	Y = -1
	goto ac
G:
	t = -1
	goto H
I:
	v = u<<2 - 4
	aa = u + 1
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ab = aa - 1
	if ab <= 0 {
		goto ae
	}
	aq = *(*int32)(unsafe.Add(a, uint32(f)))
	ac = *(*int32)(unsafe.Add(a, uint32(aq+v)))
	ar = *(*int32)(unsafe.Add(a, uint32(j)))
	ad = *(*int32)(unsafe.Add(a, uint32(ar+v)))
	if uint32(ad) < uint32(ac) {
		w = t
		goto e
	}
	if uint32(ad) <= uint32(ac) {
		v = v - 4
		aa = ab
		goto ad
	}
	goto J
ae:
	E = 0
	goto h
K:
	ae = 1
	goto L
M:
	if c == 0 {
		goto af
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ag = at
ag:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ag
	goto N
af:
	ag = 0
	goto ag
O:
	ah = 0
	goto P
Q:
	ai = 0
	goto R
}
func Fn7275(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, l, f, n, o, p, g, q, r, h, s, t, u, d, i, v int32
	var j, w, x, y, z, k, A, B int32
	var e int64
	m.StepsLeft = a - 1
	c = Fn11737(m, 116, 8993003, 0)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if c != 0 {
		goto b
	}
c:
	m.StepsLeft = a
	return 0
a:
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a - 1
	f = Fn11748(m)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+108)) = f
	if f == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(b, uint32(c)+100)) = l0
	*(*int32)(unsafe.Add(b, uint32(c)+84)) = 1
	h = *(*int32)(unsafe.Add(b, _consts[87]))
	*(*int32)(unsafe.Add(b, uint32(c)+104)) = h
	s = *(*int32)(unsafe.Add(b, uint32(h)+24))
	*(*int32)(unsafe.Add(b, uint32(c)+76)) = s
	m.StepsLeft = a - 1
	t = Fn6274(m, 6, c, c+88)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t != 0 {
		goto e
	}
f:
	m.StepsLeft = a - 1
	Fn7276(m, c)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto c
d:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8556204)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	g = 0
	m.StepsLeft = a - 1
	Fn11734(m, 5, 524303, g, g)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11740(m, c, 8993003, 0)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
e:
	d = c + 8
	e = 0
	*(*int64)(unsafe.Add(b, uint32(d)+40)) = e
	*(*int64)(unsafe.Add(b, uint32(d)+32)) = e
	*(*int64)(unsafe.Add(b, uint32(d)+24)) = e
	*(*int64)(unsafe.Add(b, uint32(d)+48)) = e
	*(*int64)(unsafe.Add(b, uint32(d)+16)) = e
	*(*int64)(unsafe.Add(b, uint32(d)+8)) = e
	*(*int64)(unsafe.Add(b, uint32(d))) = e
	*(*int32)(unsafe.Add(b, uint32(d)+40)) = 3
	i = -1
	*(*int32)(unsafe.Add(b, uint32(d)+32)) = i
	*(*int32)(unsafe.Add(b, uint32(d)+24)) = i
	v = *(*int32)(unsafe.Add(b, uint32(c)+104))
	j = *(*int32)(unsafe.Add(b, uint32(v)+16))
	if j == 0 {
		goto g
	}
	m.StepsLeft = a - 1
	w = m.T0[j].(func(*base.Module, int32) int32)(m, c)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w != 0 {
		goto h
	}
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8556204)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	k = 0
	m.StepsLeft = a - 1
	Fn11734(m, 5, 786693, k, k)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto f
g:
	m.StepsLeft = a
	return c
h:
	m.StepsLeft = a
	return c
}
func Fn7291(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, x, c, r, y, f, z, A, d, s, B, g, k, l, n, t int32
	var u, v, o, w, p, C, D, E, F, h, e, i, G, H, I, J int32
	var K, L, q int32
	j = 0
	x = m.G0
	c = x - 16
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = l2
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = j
	m.StepsLeft = a - 1
	r = Fn11737(m, 8, 8993003, j)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = r
	f = -1
	if r == 0 {
		q = f
		goto c
	}
	m.StepsLeft = a - 1
	z = Fn7005(m, c+12, c+8, l3)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if z == 0 {
		goto e
	}
	m.StepsLeft = a - 1
	s = Fn7006(m, d, c+4)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if l3 != s {
		goto f
	}
	k = 0
	if l3 == k {
		p = k
		goto d
	}
	l = l2
	n = g
	t = l3
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	u = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	v = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	if u == v {
		goto h
	}
	p = u - v
d:
	if p != 0 {
		h = l3
		e = f
		i = g
		goto b
	}
	C = *(*int32)(unsafe.Add(b, uint32(l4)+92))
	D = *(*int32)(unsafe.Add(b, uint32(C)+12))
	m.StepsLeft = a - 1
	E = m.T0[D].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, d, l4)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	h = l3
	e = E
	i = g
b:
	m.StepsLeft = a - 1
	Fn11742(m, i, h, 8993003, 0)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if d == 0 {
		q = e
		goto c
	}
	H = *(*int32)(unsafe.Add(b, uint32(d)))
	m.StepsLeft = a - 1
	Fn6496(m, H)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(b, uint32(d)+4))
	m.StepsLeft = a - 1
	Fn6496(m, J)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11740(m, d, 8993003, 0)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	q = e
c:
	m.G0 = c + 16
	m.StepsLeft = a
	return q
a:
	m.StepsLeft = a
	return 0
e:
	h = -1
	e = f
	i = j
	goto b
f:
	h = s
	e = f
	i = g
	goto b
h:
	o = 1
	w = t - o
	if w != 0 {
		l = l + o
		n = n + o
		t = w
		goto g
	}
	p = k
	goto d
}
func Fn7300(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, l, f, n, o, p, g, q, r, h, s, t, u, d, i, v int32
	var j, w, x, y, z, k, A, B int32
	var e int64
	m.StepsLeft = a - 1
	c = Fn11737(m, 112, 8993003, 0)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if c != 0 {
		goto b
	}
c:
	m.StepsLeft = a
	return 0
a:
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a - 1
	f = Fn11748(m)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+100)) = f
	if f == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(b, uint32(c)+104)) = l0
	*(*int32)(unsafe.Add(b, uint32(c)+80)) = 1
	h = *(*int32)(unsafe.Add(b, _consts[88]))
	*(*int32)(unsafe.Add(b, uint32(c)+92)) = h
	s = *(*int32)(unsafe.Add(b, uint32(h)+32))
	*(*int32)(unsafe.Add(b, uint32(c)+72)) = s & -1025
	m.StepsLeft = a - 1
	t = Fn6273(m, l0, 7, c, c+84)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t != 0 {
		goto e
	}
f:
	m.StepsLeft = a - 1
	Fn7301(m, c)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto c
d:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8556233)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	g = 0
	m.StepsLeft = a - 1
	Fn11734(m, 10, 524303, g, g)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11740(m, c, 8993003, 0)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
e:
	d = c + 8
	e = 0
	*(*int64)(unsafe.Add(b, uint32(d)+40)) = e
	*(*int64)(unsafe.Add(b, uint32(d)+32)) = e
	*(*int64)(unsafe.Add(b, uint32(d)+24)) = e
	*(*int64)(unsafe.Add(b, uint32(d)+48)) = e
	*(*int64)(unsafe.Add(b, uint32(d)+16)) = e
	*(*int64)(unsafe.Add(b, uint32(d)+8)) = e
	*(*int64)(unsafe.Add(b, uint32(d))) = e
	*(*int32)(unsafe.Add(b, uint32(d)+40)) = 3
	i = -1
	*(*int32)(unsafe.Add(b, uint32(d)+32)) = i
	*(*int32)(unsafe.Add(b, uint32(d)+24)) = i
	v = *(*int32)(unsafe.Add(b, uint32(c)+92))
	j = *(*int32)(unsafe.Add(b, uint32(v)+24))
	if j == 0 {
		goto g
	}
	m.StepsLeft = a - 1
	w = m.T0[j].(func(*base.Module, int32) int32)(m, c)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w != 0 {
		goto h
	}
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8556233)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	k = 0
	m.StepsLeft = a - 1
	Fn11734(m, 10, 786693, k, k)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto f
g:
	m.StepsLeft = a
	return c
h:
	m.StepsLeft = a
	return c
}
func Fn7436(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, i, p, j, c, q, k, d, r, s, t, u, v, w, l, x int32
	var y, n, e, f, g, z, A, o, B, C, D, E int32
	if l0 != 0 {
		goto e
	}
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8420326)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	l = 0
	m.StepsLeft = a - 1
	Fn11734(m, 11, 786690, l, l)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn7431(m, 0)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	n = 0
f:
	m.StepsLeft = a
	return n
b:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8420326)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	o = 0
	m.StepsLeft = a - 1
	Fn11734(m, 11, g, o, o)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn7431(m, e)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(b, uint32(l0)))
	if D == 0 {
		goto g
	}
c:
	m.StepsLeft = a
	return 0
e:
	h = *(*int32)(unsafe.Add(b, uint32(l0)))
	if h != 0 {
		c = h
		goto d
	}
	m.StepsLeft = a - 1
	i = Fn6253(m, 0)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if i != 0 {
		c = i
		goto d
	}
	j = 0
	e = j
	f = j
	g = 524303
	goto b
d:
	if c == 0 {
		goto h
	}
	q = *(*int32)(unsafe.Add(b, uint32(c)))
	k = q
i:
	m.StepsLeft = a - 1
	d = Fn6666(m, 13232652, l1)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if d == 0 {
		goto j
	}
	m.StepsLeft = a - 1
	s = Fn6255(m, c, d, k)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s == 0 {
		goto k
	}
	u = *(*int32)(unsafe.Add(b, uint32(l0)))
	if u != 0 {
		n = c
		goto f
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = c
	m.StepsLeft = a
	return c
a:
	m.StepsLeft = a
	return 0
h:
	k = -1
	goto i
j:
	e = 0
	f = c
	g = 524301
	goto b
k:
	e = d
	f = c
	g = 524303
	goto b
g:
	m.StepsLeft = a - 1
	Fn6249(m, f)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn7445(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, o, c, p, q, h, r, i, j, s, t, u, v, e, w, g int32
	var x, y, k, l, z, A, B, C, n, D, E, F, G, H, I, J int32
	var K, f int32
	d = 0
	o = m.G0
	c = o - 96
	m.G0 = c
	if l0 == d {
		goto d
	}
	i = c + 4
	j = c + 8
	if i != 0 {
		goto e
	}
f:
	if j != 0 {
		goto g
	}
h:
	u = *(*int32)(unsafe.Add(b, uint32(c)+4))
	v = *(*int32)(unsafe.Add(b, uint32(c)+8))
	m.StepsLeft = a - 1
	e = Fn8447(m, u, 8889492, v)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if e == 0 {
		f = d
		goto b
	}
	m.StepsLeft = a - 1
	g = Fn6420(m, 4)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if g == 0 {
		goto i
	}
	k = c + 92
	if k != 0 {
		goto j
	}
k:
	B = *(*int32)(unsafe.Add(b, uint32(c)+92))
	C = *(*int32)(unsafe.Add(b, uint32(c)+88))
	n = c + 16
	m.StepsLeft = a - 1
	D = Fn8445(m, B, C, n, c+12, e)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D == 0 {
		goto c
	}
	F = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	G = Fn6576(m, g, n, F)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn8425(m, e)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	f = g
b:
	m.G0 = c + 96
	m.StepsLeft = a
	return f
d:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8616187)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	h = 0
	m.StepsLeft = a - 1
	Fn11734(m, 34, 114, h, h)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r == 0 {
		f = d
		goto b
	}
a:
	m.StepsLeft = a
	return 0
e:
	s = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	*(*int32)(unsafe.Add(b, uint32(i))) = s
	goto f
g:
	t = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	*(*int32)(unsafe.Add(b, uint32(j))) = t
	goto h
i:
	m.StepsLeft = a - 1
	Fn8425(m, e)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	f = d
	goto b
j:
	l = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	z = *(*int32)(unsafe.Add(b, uint32(l)+8))
	*(*int32)(unsafe.Add(b, uint32(k))) = z
	A = *(*int32)(unsafe.Add(b, uint32(l)))
	*(*int32)(unsafe.Add(b, uint32(c+88))) = A
	goto k
c:
	m.StepsLeft = a - 1
	Fn8425(m, e)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6418(m, g)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	f = d
	goto b
}
func Fn7892(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var l, s, t, n, u, f, v, g, w, h, x, o, c, y, p, i int32
	var d, z, q, j, e, A, r, k, B, C, D, E, F, G, H, I int32
	var J, K, L, N int64
	l = 0
	if l0 == l {
		goto h
	}
	s = *(*int32)(unsafe.Add(b, uint32(l0+16)))
	t = *(*int32)(unsafe.Add(b, _consts[89]))
	J = *(*int64)(unsafe.Add(b, uint32(l0)))
	K = *(*int64)(unsafe.Add(b, _consts[90]))
	L = *(*int64)(unsafe.Add(b, _consts[91]))
	N = *(*int64)(unsafe.Add(b, uint32(l0+8)))
	n = base.B2i32(base.I64_extend_i32_u(s^t)|(J^K|(L^N)) == 0)
i:
	if n != 0 {
		goto e
	}
	if l0 == 0 {
		goto j
	}
	u = *(*int32)(unsafe.Add(b, uint32(l0)))
	f = u
k:
	if l0 == 0 {
		goto l
	}
	v = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	g = v
m:
	if l0 == 0 {
		goto n
	}
	w = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	h = w
o:
	if l0 == 0 {
		goto p
	}
	x = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	o = x
q:
	if f != 64 {
		goto r
	}
	i = 0
s:
	if g != 911 {
		goto t
	}
	j = l
u:
	if h != 64 {
		goto v
	}
	k = 0
w:
	if i == 0 {
		goto f
	}
	m.StepsLeft = a - 1
	B = Fn7066(m, l1, l2, 8426843, i)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto d
	}
	if B != 0 {
		goto f
	}
	m.StepsLeft = a
	return 0
e:
	m.StepsLeft = a
	return 1
h:
	n = 1
	goto i
j:
	f = 64
	goto k
l:
	g = 911
	goto m
n:
	h = 64
	goto o
p:
	o = 20
	goto q
r:
	switch f - 672 {
	case 0:
		goto x
	case 1:
		goto y
	case 2:
		goto z
	case 3:
		goto A
	default:
	}
	switch f - 1094 {
	case 0:
		goto B
	case 1:
		goto C
	default:
	}
	if f != 64 {
		p = 0
		goto D
	}
	c = 13247744
a:
	y = *(*int32)(unsafe.Add(b, uint32(c)+4))
	p = y
D:
	i = p
	goto s
C:
	c = 13247792
	goto a
B:
	c = 13247784
	goto a
z:
	c = 13247776
	goto a
y:
	c = 13247768
	goto a
x:
	c = 13247760
	goto a
A:
	c = 13247752
	goto a
t:
	switch g - 672 {
	case 0:
		goto E
	case 1:
		goto F
	case 2:
		goto G
	case 3:
		goto H
	default:
	}
	switch g - 1094 {
	case 0:
		goto I
	case 1:
		goto J
	default:
	}
	if g != 64 {
		q = 0
		goto K
	}
	d = 13247744
b:
	z = *(*int32)(unsafe.Add(b, uint32(d)+4))
	q = z
K:
	j = q
	goto u
J:
	d = 13247792
	goto b
I:
	d = 13247784
	goto b
G:
	d = 13247776
	goto b
F:
	d = 13247768
	goto b
E:
	d = 13247760
	goto b
H:
	d = 13247752
	goto b
v:
	switch h - 672 {
	case 0:
		goto L
	case 1:
		goto M
	case 2:
		goto N
	case 3:
		goto O
	default:
	}
	switch h - 1094 {
	case 0:
		goto P
	case 1:
		goto Q
	default:
	}
	if h != 64 {
		r = 0
		goto R
	}
	e = 13247744
c:
	A = *(*int32)(unsafe.Add(b, uint32(e)+4))
	r = A
R:
	k = r
	goto w
Q:
	e = 13247792
	goto c
P:
	e = 13247784
	goto c
N:
	e = 13247776
	goto c
M:
	e = 13247768
	goto c
L:
	e = 13247760
	goto c
O:
	e = 13247752
	goto c
f:
	if j == 0 {
		goto g
	}
	m.StepsLeft = a - 1
	D = Fn7066(m, l1, l2, 8635095, j)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto d
	}
	if D != 0 {
		goto g
	}
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a
	return 0
g:
	if k == 0 {
		goto S
	}
	m.StepsLeft = a - 1
	F = Fn7066(m, l1, l2, 8426555, k)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto d
	}
	if F == 0 {
		m.StepsLeft = a
		return 0
	}
S:
	m.StepsLeft = a - 1
	H = Fn7065(m, l1, l2, 8585874, o)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto d
	}
	if H != 0 {
		goto e
	}
	m.StepsLeft = a
	return 0
}
func Fn7927(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var a, j, f, k, g, h, d, i, l, e, n, o, c int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+132))
	if a&4 == 0 {
		goto d
	}
	j = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+140)))
	if j&17 == 0 {
		return 0
	}
d:
	if l2 != 0 {
		goto e
	}
	if a&8 == 0 {
		goto b
	}
	l = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+144)))
	if l&64 != 0 {
		goto b
	}
	return 0
a:
	return c
e:
	f = a & 2
	if f == 0 {
		goto f
	}
	k = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+136)))
	if k&4 == 0 {
		return 0
	}
f:
	g = 1
	if a&g != 0 {
		goto g
	}
	h = 8256
	if base.B2i32(a&h == h)|f != 0 {
		c = g
		goto a
	}
	d = 0
	if a&8 == d {
		c = d
		goto a
	}
	i = *(*int32)(unsafe.Add(b, uint32(l1)+144))
	if i&7 == 0 {
		c = d
		goto a
	}
	return int32(uint32(i)>>2) & 1
g:
	return int32(uint32(a)>>4) & 1
b:
	if a&2 != 0 {
		goto h
	}
c:
	c = 1
	goto a
h:
	e = 0
	n = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+136)))
	if n&168 == e {
		c = e
		goto a
	}
	o = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+136)))
	if o&32 == 0 {
		c = e
		goto a
	}
	goto c
	goto c
}
func Fn7933(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, g, n, f, o, h, p, d, q, i, r, s, j, t, k, u int32
	var l, c int32
	e = *(*int32)(unsafe.Add(b, uint32(l1)+132))
	g = e & 2
	if l2 != 0 {
		goto c
	}
	d = 0
	if g == d {
		c = d
		goto a
	}
	q = *(*int32)(unsafe.Add(b, uint32(l1)+136))
	if q&134 != 128 {
		c = d
		goto a
	}
	m.StepsLeft = a - 1
	i = Fn7453(m, l1, 83)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto d
	}
	if i < 0 {
		c = d
		goto a
	}
	s = *(*int32)(unsafe.Add(b, uint32(l1)+56))
	m.StepsLeft = a - 1
	j = Fn7435(m, s, i)
	b = m.M
	a = m.StepsLeft
	if j == 0 {
		goto e
	}
	t = *(*int32)(unsafe.Add(b, uint32(j)+4))
	k = base.B2i32(0 < t)
f:
	if k == 0 {
		c = d
		goto a
	}
	u = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+132)))
	if u&4 == 0 {
		c = d
		goto a
	}
	l = *(*int32)(unsafe.Add(b, uint32(l1)+140))
	if l&8 == 0 {
		c = d
		goto a
	}
	c = base.B2i32(l&257 == 0)
a:
	m.StepsLeft = a
	return c
c:
	if g == 0 {
		goto g
	}
	n = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+136)))
	if n&4 == 0 {
		m.StepsLeft = a
		return 0
	}
g:
	if e&1 != 0 {
		goto h
	}
	f = 8256
	o = base.B2i32(e&f == f)
	if e&f == f {
		goto i
	}
	h = 4
j:
	if g|o != 0 {
		c = h
		goto a
	}
	if e&8 == 0 {
		goto b
	}
	p = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+144)))
	if p&7 == 0 {
		goto b
	}
	m.StepsLeft = a
	return 5
h:
	m.StepsLeft = a
	return int32(uint32(e)>>4) & 1
i:
	h = 3
	goto j
b:
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a
	return 0
e:
	k = 0
	goto f
}
func Fn7961(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, c, o, p, q, i, r, s, t, u, v, j, w, h, d, x int32
	var y, z, A, B, C, D, e, f, E, k, F, l, G, H, I, n int32
	g = 0
	m.StepsLeft = a - 1
	c = Fn6587(m, 13251808)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	s = *(*int32)(unsafe.Add(b, uint32(c)))
	m.StepsLeft = a - 1
	Fn6548(m, s)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	u = Fn6558(m, l1)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = u
	if 0 < l2 {
		goto d
	}
e:
	m.StepsLeft = a - 1
	C = Fn6261(m, l0, c)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C != 0 {
		n = 1
		goto f
	}
	e = 524303
	f = g
b:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	k = 0
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, k, 8548184)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	l = 0
	m.StepsLeft = a - 1
	Fn11734(m, 33, e, l, l)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6418(m, f)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn8024(m, c)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	n = k
f:
	m.StepsLeft = a
	return n
a:
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8548184)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	i = 0
	m.StepsLeft = a - 1
	Fn11734(m, 33, 524301, i, i)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a - 1
	j = Fn6587(m, 13224372)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = j
	h = 524301
	if j == 0 {
		e = h
		f = g
		goto b
	}
	m.StepsLeft = a - 1
	d = Fn6420(m, 2)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if d == 0 {
		e = h
		f = g
		goto b
	}
	m.StepsLeft = a - 1
	y = Fn6624(m, d, l2)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != 0 {
		A = *(*int32)(unsafe.Add(b, uint32(c)+4))
		*(*int32)(unsafe.Add(b, uint32(A)+4)) = d
		B = *(*int32)(unsafe.Add(b, uint32(c)+4))
		*(*int32)(unsafe.Add(b, uint32(B))) = 2
		goto e
	}
	e = h
	f = d
	goto b
}
func Fn8068(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, e, n, o, f, p, q, d, g, h, r, i, j, s, k, t int32
	var u, v, w, l, x, y, z int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	e = *(*int32)(unsafe.Add(b, uint32(c)+84))
	if e == 0 {
		goto d
	}
	q = *(*int32)(unsafe.Add(b, uint32(l1)))
	if c != q {
		goto a
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	if d != 0 {
		goto e
	}
	t = *(*int32)(unsafe.Add(b, uint32(l2)))
	if c != t {
		goto a
	}
	u = *(*int32)(unsafe.Add(b, uint32(l3)))
	if c == u {
		goto c
	}
a:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8749223)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	l = 0
	m.StepsLeft = a - 1
	Fn11734(m, 16, 101, l, l)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8749223)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	f = 0
	m.StepsLeft = a - 1
	Fn11734(m, 16, 786689, f, f)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p == 0 {
		m.StepsLeft = a
		return 0
	}
b:
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a - 1
	y = m.T0[e].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, l1, l2, l3, l4)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	m.StepsLeft = a
	return y
e:
	g = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	if d != g {
		goto f
	}
	h = 0
g:
	if h != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(b, uint32(l2)))
	if c != r {
		goto a
	}
	i = *(*int32)(unsafe.Add(b, uint32(l2)+4))
	if d != i {
		goto h
	}
	j = 0
i:
	if j != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(b, uint32(l3)))
	if c != s {
		goto a
	}
	k = *(*int32)(unsafe.Add(b, uint32(l3)+4))
	if k == 0 {
		goto c
	}
	if k != d {
		goto a
	}
	goto c
f:
	h = g
	goto g
h:
	j = i
	goto i
}
func Fn8082(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, l, c, n, h, o, p, i, q, r, s, j, t, u, v, e int32
	var g, k, w, x, f int32
	d = 0
	l = m.G0
	c = l - 16
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = l1
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = d
	n = *(*int32)(unsafe.Add(b, uint32(l3)))
	h = *(*int32)(unsafe.Add(b, uint32(n)+36))
	if h == d {
		goto c
	}
	if l1 < 0 {
		goto d
	}
	m.StepsLeft = a - 1
	u = m.T0[h].(func(*base.Module, int32, int32, int32, int32) int32)(m, c+8, c+4, l2, l3)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u == 0 {
		f = d
		goto b
	}
	e = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if uint32(e) < uint32(l1) {
		goto e
	}
	g = l1
f:
	k = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if g != 0 {
		goto g
	}
h:
	m.StepsLeft = a - 1
	Fn11742(m, k, e, 8993003, 0)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(b, uint32(c)+12))
	f = x
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return f
c:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8402401)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	i = 0
	m.StepsLeft = a - 1
	Fn11734(m, 16, 152, i, i)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q == 0 {
		f = d
		goto b
	}
a:
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8402401)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	j = 0
	m.StepsLeft = a - 1
	Fn11734(m, 16, 161, j, j)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	f = d
	goto b
e:
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = e
	g = e
	goto f
g:
	base.MemoryCopy(m, l0, k, g)
	goto h
}
func Fn8107(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var n, o, f, p, g, h, q, c, r, e, s, t, u, v, i, w int32
	var x, y, j, z, A, B, C, k, l, D, E, d int32
	m.StepsLeft = a - 1
	n = Fn8097(m, l2, base.B2i32(l1 == 8192))
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n == 0 {
		goto d
	}
	m.StepsLeft = a - 1
	f = Fn8098(m, l0, l2)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if f <= 0 {
		d = f
		goto b
	}
	if l3 != 0 {
		goto e
	}
f:
	*(*int32)(unsafe.Add(b, uint32(l0)+20)) = l1
	m.StepsLeft = a - 1
	D = Fn8099(m, l0, l4)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	d = D
b:
	m.StepsLeft = a
	return d
a:
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a
	return 0
e:
	g = *(*int32)(unsafe.Add(b, uint32(l2)+12))
	h = *(*int32)(unsafe.Add(b, uint32(l3)+12))
	q = *(*int32)(unsafe.Add(b, uint32(l2)+48))
	m.StepsLeft = a - 1
	c = Fn6427(m, q)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if c == 0 {
		goto g
	}
	e = 0
	if base.B2i32(g == e)|base.B2i32(h == e) == e {
		goto h
	}
c:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8485487)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	i = 0
	m.StepsLeft = a - 1
	Fn11734(m, 57, 203, i, i)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6431(m, c)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
g:
	m.StepsLeft = a
	return 0
i:
	m.StepsLeft = a - 1
	Fn6431(m, c)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	j = 0
	m.StepsLeft = a - 1
	z = Fn8097(m, l3, base.B2i32(l1 == 4096))
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z == 0 {
		d = j
		goto b
	}
	B = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	Fn8112(m, B)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	k = 0
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = k
	l = *(*int32)(unsafe.Add(b, uint32(l3)+32))
	*(*int32)(unsafe.Add(b, uint32(l3)+32)) = l + 1
	if base.B2i32(k < l) == 0 {
		d = j
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = l3
	goto f
h:
	m.StepsLeft = a - 1
	s = Fn8061(m, g, h, c)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s == 0 {
		goto i
	}
	goto c
	goto c
}
func Fn8134(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, g, h, i, r, s, j, t, k, f, u, e, v, l, n, o int32
	var w, x, p, y, q, z, A, d int32
	c = 0
	g = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if g == c {
		d = c
		goto b
	}
	h = *(*int32)(unsafe.Add(b, uint32(g)))
	if h == 0 {
		d = c
		goto b
	}
	i = *(*int32)(unsafe.Add(b, uint32(h)+156))
	if i == 0 {
		goto d
	}
	k = 0
	m.StepsLeft = a - 1
	f = m.T0[i].(func(*base.Module, int32, int32, int32) int32)(m, l0, k, k)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if f == 0 {
		d = c
		goto b
	}
	m.StepsLeft = a - 1
	e = Fn11736(m, f, 8993003, 0)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if e == 0 {
		d = c
		goto b
	}
	l = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if l == 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(b, uint32(l)))
	if n == 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(b, uint32(n)+156))
	if o == 0 {
		goto e
	}
	m.StepsLeft = a - 1
	q = m.T0[o].(func(*base.Module, int32, int32, int32) int32)(m, l0, e, f)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if q != 0 {
		goto f
	}
c:
	m.StepsLeft = a - 1
	Fn11740(m, e, 8993003, 0)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a
	return d
d:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8453785)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	j = 0
	m.StepsLeft = a - 1
	Fn11734(m, 16, 786689, j, j)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t == 0 {
		m.StepsLeft = a
		return 0
	}
a:
	m.StepsLeft = a
	return 0
f:
	*(*int32)(unsafe.Add(b, uint32(l1))) = e
	d = q
	goto b
e:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8453785)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	p = 0
	m.StepsLeft = a - 1
	Fn11734(m, 16, 786689, p, p)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn8149(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, k, l, c, n, o, d, p, q, r, e, f, s, g, h, t int32
	var u, i, v, w, x int32
	j = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if j != 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if k != 13231496 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	m.StepsLeft = b - 1
	c = Fn7275(m, l)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = o
	if l1&4 != 0 {
		goto f
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = u
	if l1&3 != 0 {
		goto b
	}
d:
	i = 88
	m.StepsLeft = b - 1
	v = Fn6275(m, 6, c+i, l0+i)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v == 0 {
		goto b
	}
	m.StepsLeft = b
	return c
c:
	m.StepsLeft = b
	return 0
a:
	m.StepsLeft = b
	return 0
b:
	m.StepsLeft = b - 1
	Fn7276(m, c)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto c
f:
	d = 8
	m.StepsLeft = b - 1
	p = Fn7194(m, c+d, l0+d)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p == 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = r
	if l1&2 == 0 {
		goto e
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if e == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	f = Fn6500(m, e)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = f
	if f == 0 {
		goto b
	}
e:
	if l1&1 == 0 {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if g == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	h = Fn6500(m, g)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = h
	if h == 0 {
		goto b
	}
	goto d
	goto d
}
func Fn8367(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, n, o, f, p, q, r, s, t, g, h, u, i, e, j, v int32
	var k, w, l, c int32
	_ = s
	switch l1 - 9 {
	case 0:
		goto d
	case 1:
		goto e
	default:
		c = -2
	}
a:
	m.StepsLeft = a
	return c
e:
	g = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	if g == 0 {
		goto f
	}
	h = 32
	u = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	i = *(*int32)(unsafe.Add(b, uint32(u)))
	switch i - 1034 {
	case 0:
		e = h
		goto b
	case 1:
		goto g
	default:
	}
	if i == 1087 {
		e = h
		goto b
	}
	e = 57
b:
	m.StepsLeft = a - 1
	j = Fn6298(m, g+9, e)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(l3))) = j
	if j == 0 {
		c = 0
		goto a
	}
	k = 32
	w = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	l = *(*int32)(unsafe.Add(b, uint32(w)))
	switch l - 1034 {
	case 0:
		c = k
		goto a
	case 1:
		goto h
	default:
	}
	if l == 1087 {
		c = k
		goto a
	}
	c = 57
	goto a
d:
	d = 0
	n = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(b, uint32(n)))
	m.StepsLeft = a - 1
	f = Fn8354(m, d, l3, l2, o, d, d, d)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto c
	}
	if f == 0 {
		c = d
		goto a
	}
	q = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	r = *(*int32)(unsafe.Add(b, uint32(q)))
	m.StepsLeft = a - 1
	s = Fn8228(m, l0, r, f)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t == 0 {
		m.StepsLeft = a
		return 1
	}
c:
	m.StepsLeft = a
	return 0
f:
	m.StepsLeft = a
	return 0
g:
	e = 56
	goto b
h:
	m.StepsLeft = a
	return 56
}
func Fn8428(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, k, d, l, e, n, o, p, q, r, s, t, u, f, v, g int32
	var w, h, x, i, y, z, A, B, C, j, D, E int32
	m.StepsLeft = a - 1
	c = Fn11737(m, 36, 8993003, 0)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if c != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8410619)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	j = 0
	m.StepsLeft = a - 1
	Fn11734(m, 13, 524294, j, j)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn8405(m, 0)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E == 0 {
		m.StepsLeft = a
		return 0
	}
a:
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a - 1
	d = Fn8406(m, l2, l0, l3)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if d != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	g = 0
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, g, 8410619)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	h = 0
	m.StepsLeft = a - 1
	Fn11734(m, 13, 524294, h, h)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	i = g
d:
	m.StepsLeft = a - 1
	Fn8405(m, i)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn8427(m, c, 0)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11740(m, c, 8993003, 0)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
c:
	if l1 != 0 {
		goto e
	}
f:
	r = int32(*(*uint8)(unsafe.Add(b, uint32(c)+13)))
	if r&4 == 0 {
		goto g
	}
h:
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = d
	u = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if d != 0 {
		goto i
	}
	f = 0
j:
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = u&-1025 | f
	m.StepsLeft = a
	return c
e:
	e = -1
	n = *(*int32)(unsafe.Add(b, uint32(l1)))
	o = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	m.StepsLeft = a - 1
	p = Fn8419(m, d, e, e, 15, n, o)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p <= 0 {
		i = d
		goto d
	}
	goto f
g:
	s = *(*int32)(unsafe.Add(b, uint32(c)+20))
	m.StepsLeft = a - 1
	Fn8405(m, s)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto h
i:
	f = 1024
	goto j
}
func Fn8494(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, y, X, z, Y, k, c, Z, i, A, B, aa, ab, l, C int32
	var r, D, ac, ad, E, e, F, ae, af, n, s, G, ag, ah, H, j int32
	var I, ai, aj, o, J, t, K, ak, L, al, N, O, p, am, an, q int32
	var P, u, Q, ao, d, ap, v, R, S, aq, T, ar, w, U, x, V int32
	var W, as, at, f int32
	g = 0
	h = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if h == 16 {
		f = g
		goto b
	}
	if l1 == 0 {
		goto c
	}
	if 5 <= l1 {
		goto d
	}
	v = l0
	R = l1
	S = 0
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	T = (aq - 48) & 255
	if uint32(T) <= 54 {
		goto f
	}
	w = -1
g:
	if w < 0 {
		f = g
		goto b
	}
	U = 1
	x = base.I32_extend8_s(w) | S<<4
	V = R - U
	if V != 0 {
		v = v + U
		R = V
		S = x
		goto e
	}
	W = 8
	as = x<<(uint(W)%32) | int32(uint32(x&65280)>>(uint(W)%32))
	*(*uint16)(unsafe.Add(a, uint32(l2+h))) = uint16(as)
	at = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	*(*int32)(unsafe.Add(a, uint32(l2)+16)) = at + 2
h:
	f = 1
b:
	m.StepsLeft = b
	return f
c:
	y = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	if y == -1 {
		goto i
	}
	if y != h {
		f = g
		goto b
	}
j:
	X = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	z = 1
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = X + z
	m.StepsLeft = b
	return z
i:
	*(*int32)(unsafe.Add(a, uint32(l2)+20)) = h
	goto j
d:
	if 12 < h {
		f = g
		goto b
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l0+l1))))
	if Y != 0 {
		f = g
		goto b
	}
	k = l2 + h
	c = 0
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	i = l0
	A = c
	B = Z
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	aa = Fn6280(m, base.I32_extend8_s(B))
	a = m.M
	b = m.StepsLeft
	if aa == 0 {
		d = c
		goto a
	}
	ab = int32(*(*int8)(unsafe.Add(a, uint32(i))))
	l = ab + A*10 - 48
	if 255 < uint32(l) {
		d = c
		goto a
	}
	C = i + 1
	r = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	D = 0
	if base.B2i32(r == D)|base.B2i32(r == 46) == D {
		goto l
	}
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(l)
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(i+1))))
	if ac != 46 {
		d = c
		goto a
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(i+2))))
	E = 0
	e = i + 4
	F = ad
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	ae = Fn6280(m, base.I32_extend8_s(F))
	a = m.M
	b = m.StepsLeft
	if ae == 0 {
		d = c
		goto a
	}
	af = int32(*(*int8)(unsafe.Add(a, uint32(e-2))))
	n = af + E*10 - 48
	if 255 < uint32(n) {
		d = c
		goto a
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(e-1))))
	G = 0
	if base.B2i32(s == G)|base.B2i32(s == 46) == G {
		goto n
	}
	*(*uint8)(unsafe.Add(a, uint32(k)+1)) = uint8(n)
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(e-1))))
	if ag != 46 {
		d = c
		goto a
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	H = 0
	j = e
	I = ah
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	ai = Fn6280(m, base.I32_extend8_s(I))
	a = m.M
	b = m.StepsLeft
	if ai == 0 {
		d = c
		goto a
	}
	aj = int32(*(*int8)(unsafe.Add(a, uint32(j))))
	o = aj + H*10 - 48
	if 255 < uint32(o) {
		d = c
		goto a
	}
	J = j + 1
	t = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	K = 0
	if base.B2i32(t == K)|base.B2i32(t == 46) == K {
		goto p
	}
	*(*uint8)(unsafe.Add(a, uint32(k)+2)) = uint8(o)
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(j+1))))
	if ak != 46 {
		d = c
		goto a
	}
	L = j + 2
	al = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	N = 0
	O = al
	p = L
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	am = Fn6280(m, base.I32_extend8_s(O))
	a = m.M
	b = m.StepsLeft
	if am == 0 {
		d = c
		goto a
	}
	an = int32(*(*int8)(unsafe.Add(a, uint32(p))))
	q = an + N*10 - 48
	if 255 < uint32(q) {
		d = c
		goto a
	}
	P = p + 1
	u = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	Q = 0
	if base.B2i32(u == Q)|base.B2i32(u == 46) == Q {
		goto r
	}
	*(*uint8)(unsafe.Add(a, uint32(k)+3)) = uint8(q)
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(p+1))))
	d = base.B2i32(ao == 0)
a:
	if d == 0 {
		f = g
		goto b
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	*(*int32)(unsafe.Add(a, uint32(l2)+16)) = ap + 4
	goto h
l:
	if l != 0 {
		i = C
		A = l
		B = r
		goto k
	}
	d = c
	goto a
n:
	if n != 0 {
		E = n
		e = e + 1
		F = s
		goto m
	}
	d = c
	goto a
p:
	if o != 0 {
		H = o
		j = J
		I = t
		goto o
	}
	d = c
	goto a
r:
	if q != 0 {
		N = q
		O = u
		p = P
		goto q
	}
	d = c
	goto a
f:
	ar = *(*int32)(unsafe.Add(a, uint32(T<<2)+uint32(_consts[92])))
	w = ar
	goto g
}
func Fn8504(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, l, e, n, c, o, p, q, d, g, r, s, t, u, v, w int32
	var h, x, y, z, i, A, B, j, C, k int32
	f = *(*int32)(unsafe.Add(b, _consts[93]))
	if f != 0 {
		goto c
	}
d:
	m.StepsLeft = a
	return
c:
	l = *(*int32)(unsafe.Add(b, _consts[94]))
	if l != 0 {
		goto e
	}
	j = f
f:
	m.StepsLeft = a - 1
	Fn11740(m, j, 8993003, 0)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	k = 0
	*(*int32)(unsafe.Add(b, _consts[94])) = k
	*(*int32)(unsafe.Add(b, _consts[93])) = k
	goto d
e:
	e = 0
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	n = *(*int32)(unsafe.Add(b, _consts[93]))
	c = n + e*12
	o = *(*int32)(unsafe.Add(b, uint32(c)))
	m.StepsLeft = a - 1
	Fn11740(m, o, 8993003, 0)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if q != 0 {
		goto h
	}
b:
	y = *(*int32)(unsafe.Add(b, uint32(c)+4))
	m.StepsLeft = a - 1
	Fn11740(m, y, 8993003, 0)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	i = e + 1
	A = *(*int32)(unsafe.Add(b, _consts[94]))
	if uint32(i) < uint32(A) {
		e = i
		goto g
	}
	B = *(*int32)(unsafe.Add(b, _consts[93]))
	j = B
	goto f
a:
	m.StepsLeft = a
	return
h:
	d = 4
	g = 0
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	r = *(*int32)(unsafe.Add(b, uint32(c)+4))
	s = *(*int32)(unsafe.Add(b, uint32(r+d-4)))
	m.StepsLeft = a - 1
	Fn11740(m, s, 8993003, 0)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(b, uint32(c)+4))
	v = *(*int32)(unsafe.Add(b, uint32(u+d)))
	m.StepsLeft = a - 1
	Fn11740(m, v, 8993003, 0)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	h = g + 1
	x = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if uint32(h) < uint32(x) {
		d = d + 8
		g = h
		goto i
	}
	goto b
	goto b
}
func Fn8567(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, o, c, d, p, i, f, j, q, k, r, s, t, l, h, n int32
	var u, v, w, x, y, z, A, B, C, e int32
	g = 0
	o = m.G0
	c = o - 16
	m.G0 = c
	if l0 == g {
		e = g
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	if d == 0 {
		e = g
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)+68))
	if p != 0 {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)+28))
	m.StepsLeft = b - 1
	B = m.T0[A].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, l2, l3)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	e = B
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return e
c:
	i = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	f = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if f == i {
		e = g
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)+96))
	if j != 0 {
		goto d
	}
	if f != 1 {
		goto e
	}
	h = 0
f:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	if l2 != 0 {
		goto g
	}
	x = *(*int32)(unsafe.Add(a, uint32(d)+92))
	m.StepsLeft = b - 1
	y = m.T0[x].(func(*base.Module, int32, int32, int32, int32) int32)(m, n, l1, c+12, h)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	e = y
	goto a
d:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	if f != 1 {
		goto h
	}
	k = 0
i:
	m.StepsLeft = b - 1
	r = m.T0[j].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, q, l1, c+12, k+l3, l2, l3)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if r != 0 {
		goto j
	}
	l = -1
k:
	e = l
	goto a
h:
	k = f
	goto i
b:
	m.StepsLeft = b
	return 0
j:
	l = t
	goto k
e:
	h = f
	goto f
g:
	u = *(*int32)(unsafe.Add(a, uint32(d)+88))
	m.StepsLeft = b - 1
	v = m.T0[u].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, n, l1, c+12, l3+h, l2, l3)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	e = v
	goto a
}
func Fn8673(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, i, d, j, k, l, e, n, o, f, p, q, r, s, g, t int32
	var u, v, w, h, x, y int32
	m.StepsLeft = a - 1
	c = Fn11737(m, 124, 8993003, 0)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if c != 0 {
		goto b
	}
c:
	m.StepsLeft = a
	return 0
a:
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a - 1
	d = Fn11748(m)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+116)) = d
	if d == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = l0
	*(*int32)(unsafe.Add(b, uint32(c)+88)) = 1
	f = *(*int32)(unsafe.Add(b, _consts[95]))
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = f
	p = *(*int32)(unsafe.Add(b, uint32(f)+36))
	*(*int32)(unsafe.Add(b, uint32(c)+92)) = p & -1025
	m.StepsLeft = a - 1
	q = Fn6274(m, 9, c, c+80)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q != 0 {
		goto e
	}
f:
	m.StepsLeft = a - 1
	Fn8674(m, c)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto c
d:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8556218)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	e = 0
	m.StepsLeft = a - 1
	Fn11734(m, 4, 524303, e, e)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11740(m, c, 8993003, 0)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
e:
	s = *(*int32)(unsafe.Add(b, uint32(c)+12))
	g = *(*int32)(unsafe.Add(b, uint32(s)+28))
	if g == 0 {
		goto g
	}
	m.StepsLeft = a - 1
	t = m.T0[g].(func(*base.Module, int32) int32)(m, c)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t != 0 {
		goto h
	}
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8556218)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	h = 0
	m.StepsLeft = a - 1
	Fn11734(m, 4, 786693, h, h)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto f
g:
	m.StepsLeft = a
	return c
h:
	m.StepsLeft = a
	return c
}
func Fn8730(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, c, k, e, f, l, n, o, p, g, q, r, h, s, t, u int32
	var i, v, w, x, d int32
	j = m.G0
	c = j - 16
	m.G0 = c
	if l1 != 3 {
		d = -2
		goto b
	}
	k = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	e = *(*int32)(unsafe.Add(b, uint32(k)+72))
	if e != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(l3))) = 672
	d = 1
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return d
c:
	f = 0
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = f
	m.StepsLeft = a - 1
	l = Fn7896(m, e, c+8, c+4, c, c+12)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l != 0 {
		goto d
	}
e:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8596757)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	i = 0
	m.StepsLeft = a - 1
	Fn11734(m, 4, 786691, i, i)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	d = f
	goto b
f:
	w = *(*int32)(unsafe.Add(b, uint32(c)+8))
	x = *(*int32)(unsafe.Add(b, uint32(w)))
	*(*int32)(unsafe.Add(b, uint32(l3))) = x
	d = 2
	goto b
a:
	m.StepsLeft = a
	return 0
d:
	o = *(*int32)(unsafe.Add(b, uint32(c)))
	if o < 0 {
		goto g
	}
	p = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if p == 1 {
		goto f
	}
	g = 139
h:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8594653)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	h = 0
	m.StepsLeft = a - 1
	Fn11734(m, 4, g, h, h)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto e
g:
	g = 150
	goto h
}
func Fn8775(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, r, c, s, j, t, k, e, l, n, f, u, v, w, x, y int32
	var g, o, z, A, h, p, q, B, C, D, E, F, G, d int32
	i = 0
	r = m.G0
	c = r - 32
	m.G0 = c
	s = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	if s != 0 {
		goto d
	}
	e = i
e:
	switch l3 {
	case 0:
		g = i
		goto c
	default:
	case 2:
		goto f
	}
	y = *(*int32)(unsafe.Add(b, uint32(l1)+64))
	g = y
c:
	*(*int32)(unsafe.Add(b, uint32(c))) = e
	o = 0
	m.StepsLeft = a - 1
	z = Fn6342(m, l0, 8987627, c)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z <= 0 {
		d = o
		goto b
	}
	h = o
	p = g
	q = 0
g:
	m.StepsLeft = a - 1
	B = Fn7182(m, l0, 8852578, q, l2)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B == 0 {
		d = h
		goto b
	}
	m.StepsLeft = a - 1
	D = Fn7182(m, l0, 8951395, p, l2)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D == 0 {
		d = h
		goto b
	}
	m.StepsLeft = a - 1
	F = Fn7197(m, l0, l1+8, l2)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	d = base.B2i32(F != 0)
b:
	m.G0 = c + 32
	m.StepsLeft = a
	return d
d:
	j = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	if j == 0 {
		goto h
	}
	m.StepsLeft = a - 1
	t = Fn6495(m, j)
	b = m.M
	a = m.StepsLeft
	k = t
i:
	e = k
	goto e
h:
	k = -1
	goto i
f:
	l = *(*int32)(unsafe.Add(b, uint32(l1)+64))
	n = *(*int32)(unsafe.Add(b, uint32(l1)+68))
	if n == 0 {
		g = l
		goto c
	}
	f = 0
	m.StepsLeft = a - 1
	u = Fn6333(m, l0, l2, 128)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u == 0 {
		d = f
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = e
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = 8405614
	m.StepsLeft = a - 1
	w = Fn6342(m, l0, 8987649, c+16)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if 0 < w {
		h = f
		p = l
		q = n
		goto g
	}
	d = f
	goto b
a:
	m.StepsLeft = a
	return 0
}
func Fn8875(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var k, f, w, l, g, n, x, o, p, d, y, z, q, r, s, h int32
	var t, A, u, v, c, B, C, D, E, F, G, i, H, I, j, J int32
	var K, L, N, O, P, Q, R, S, T, e int32
	_, _, _, _ = E, L, P, R
	k = 0
	f = 1
	if l1 == k {
		e = f
		goto b
	}
	w = *(*int32)(unsafe.Add(b, uint32(l1)))
	if w == 0 {
		e = f
		goto b
	}
	if base.B2i32(l1 == 0)|0 != 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(b, uint32(l1)))
	if l == 0 {
		goto c
	}
	g = l1
	n = l
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	x = Fn18578(m, 8498048, n)
	b = m.M
	a = m.StepsLeft
	if x == 0 {
		goto i
	}
	o = g + 20
	p = *(*int32)(unsafe.Add(b, uint32(o)))
	if p != 0 {
		g = o
		n = p
		goto h
	}
c:
	d = 0
j:
	if d != 0 {
		goto k
	}
	q = k
l:
	r = 0
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = r
	if base.B2i32(l1 == r)|0 != 0 {
		goto d
	}
	s = *(*int32)(unsafe.Add(b, uint32(l1)))
	if s == 0 {
		goto d
	}
	h = l1
	t = s
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	A = Fn18578(m, 8535465, t)
	b = m.M
	a = m.StepsLeft
	if A == 0 {
		goto n
	}
	u = h + 20
	v = *(*int32)(unsafe.Add(b, uint32(u)))
	if v != 0 {
		h = u
		t = v
		goto m
	}
d:
	c = 0
o:
	if c == 0 {
		e = f
		goto b
	}
	B = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if B != 4 {
		goto p
	}
	C = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	Fn8529(m, C)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	E = Fn6310(m)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(b, uint32(c)+8))
	m.StepsLeft = a - 1
	i = Fn8554(m, l2, G, q)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = i
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = i
	if i == 0 {
		goto q
	}
e:
	m.StepsLeft = a - 1
	P = Fn6311(m)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
f:
	T = *(*int32)(unsafe.Add(b, uint32(l0)))
	e = base.B2i32(T != 0)
b:
	m.StepsLeft = a
	return e
i:
	d = g
	goto j
k:
	y = *(*int32)(unsafe.Add(b, uint32(d)+4))
	if y == 4 {
		z = *(*int32)(unsafe.Add(b, uint32(d)+8))
		q = z
		goto l
	}
	m.StepsLeft = a
	return 0
n:
	c = h
	goto o
p:
	m.StepsLeft = a
	return 0
a:
	m.StepsLeft = a
	return 0
r:
	m.StepsLeft = a - 1
	R = Fn6313(m)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto f
q:
	I = *(*int32)(unsafe.Add(b, uint32(c)+8))
	m.StepsLeft = a - 1
	j = Fn8015(m, I)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if j == 0 {
		goto g
	}
	K = *(*int32)(unsafe.Add(b, uint32(j)+20))
	if K == 1 {
		goto g
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = j
	m.StepsLeft = a - 1
	L = Fn6311(m)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto f
g:
	O = *(*int32)(unsafe.Add(b, uint32(l0)))
	if O == 0 {
		goto r
	}
	goto e
	goto e
}
func Fn8879(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var k, f, w, l, g, n, x, o, p, d, y, z, q, r, s, h int32
	var t, A, u, v, c, B, C, D, E, F, G, i, H, I, j, J int32
	var K, L, N, O, P, Q, R, S, T, e int32
	_, _, _, _ = C, L, P, R
	k = 0
	f = 1
	if l1 == k {
		e = f
		goto b
	}
	w = *(*int32)(unsafe.Add(b, uint32(l1)))
	if w == 0 {
		e = f
		goto b
	}
	if base.B2i32(l1 == 0)|0 != 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(b, uint32(l1)))
	if l == 0 {
		goto c
	}
	g = l1
	n = l
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	x = Fn18578(m, 8498048, n)
	b = m.M
	a = m.StepsLeft
	if x == 0 {
		goto i
	}
	o = g + 20
	p = *(*int32)(unsafe.Add(b, uint32(o)))
	if p != 0 {
		g = o
		n = p
		goto h
	}
c:
	d = 0
j:
	if d != 0 {
		goto k
	}
	q = k
l:
	r = 0
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = r
	if base.B2i32(l1 == r)|0 != 0 {
		goto d
	}
	s = *(*int32)(unsafe.Add(b, uint32(l1)))
	if s == 0 {
		goto d
	}
	h = l1
	t = s
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	A = Fn18578(m, 8426843, t)
	b = m.M
	a = m.StepsLeft
	if A == 0 {
		goto n
	}
	u = h + 20
	v = *(*int32)(unsafe.Add(b, uint32(u)))
	if v != 0 {
		h = u
		t = v
		goto m
	}
d:
	c = 0
o:
	if c == 0 {
		e = f
		goto b
	}
	B = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if B != 4 {
		goto p
	}
	m.StepsLeft = a - 1
	C = Fn6310(m)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(b, uint32(c)+8))
	F = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	Fn8425(m, F)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	i = Fn8447(m, l2, E, q)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = i
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = i
	if i == 0 {
		goto q
	}
e:
	m.StepsLeft = a - 1
	P = Fn6311(m)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
f:
	T = *(*int32)(unsafe.Add(b, uint32(l0)))
	e = base.B2i32(T != 0)
b:
	m.StepsLeft = a
	return e
i:
	d = g
	goto j
k:
	y = *(*int32)(unsafe.Add(b, uint32(d)+4))
	if y == 4 {
		z = *(*int32)(unsafe.Add(b, uint32(d)+8))
		q = z
		goto l
	}
	m.StepsLeft = a
	return 0
n:
	c = h
	goto o
p:
	m.StepsLeft = a
	return 0
a:
	m.StepsLeft = a
	return 0
r:
	m.StepsLeft = a - 1
	R = Fn6313(m)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto f
q:
	I = *(*int32)(unsafe.Add(b, uint32(c)+8))
	m.StepsLeft = a - 1
	j = Fn8018(m, I)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if j == 0 {
		goto g
	}
	K = *(*int32)(unsafe.Add(b, uint32(j)+16))
	if K == 1 {
		goto g
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = j
	m.StepsLeft = a - 1
	L = Fn6311(m)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto f
g:
	O = *(*int32)(unsafe.Add(b, uint32(l0)))
	if O == 0 {
		goto r
	}
	goto e
	goto e
}
func Fn9049(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, e, r, s, f, t, u, k, c, d, l, j, v, n, w, x int32
	var y, z, A, B, o, C, g, p, D, h, q int32
	var E, F int64
	i = 0
	e = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if e == i {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if r == 0 {
		goto f
	}
c:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if f == 0 {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if t == 0 {
		goto g
	}
d:
	base.MemoryCopy(m, l1, l0, int32(88))
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = 0
	*(*int64)(unsafe.Add(a, uint32(l1)+48)) = 0
	k = 16
	c = l1 + k
	d = l0 + k
	E = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = E
	F = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(c))) = F
	l = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if l != 0 {
		n = l
		goto e
	}
	m.StepsLeft = b - 1
	j = Fn8530(m)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = j
	if j != 0 {
		n = j
		goto e
	}
	q = 0
h:
	m.StepsLeft = b
	return base.B2i32(q != 0)
f:
	s = *(*int32)(unsafe.Add(a, uint32(e)+72))
	*(*int32)(unsafe.Add(a, uint32(e)+72)) = s + 1
	goto c
g:
	u = *(*int32)(unsafe.Add(a, uint32(f)+72))
	*(*int32)(unsafe.Add(a, uint32(f)+72)) = u + 1
	goto d
a:
	m.StepsLeft = b
	return 0
e:
	w = *(*int32)(unsafe.Add(a, uint32(d)+32))
	m.StepsLeft = b - 1
	x = Fn8553(m, n, w)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == 0 {
		h = i
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)+40))
	m.StepsLeft = b - 1
	Fn7015(m, z)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(d)+40))
	m.StepsLeft = b - 1
	o = Fn8649(m, B)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = o
	if o == 0 {
		h = i
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)+36))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = g
	p = 1
	if g == 0 {
		h = p
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = D + 1
	h = p
b:
	q = h
	goto h
}
func Fn9168(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var O, P, Q, R, aE, aF, aG, aH, c, e, S, T, U, f, n, o int32
	var p, V, u, W, v, X, w, x, y, Y, g, aI, l, z, aJ, aK int32
	var Z, aL, aM, A, aN, aa, aO, ab, ac, ad, q, ae, af, ag, ah, r int32
	var i, ai, aj, ak, al, B, h, aP, C, aQ, aR, aS, aT, D, E, F int32
	var G, aU, am, an, ao, s, ap, aq, ar, as, t, j, at, au, av, aw int32
	var H, d, aV, I, aW, aX, aY, aZ, J, K, L, k, a0, a1, N, a2 int32
	var a3, a4, ax, a5, ay, a6, az, aA, a7, a8, aB, a9, ba, aC, bb, bc int32
	var aD int32
	_ = ba
	if l6 != 0 {
		goto g
	}
	O = 4408
h:
	if l6 != 0 {
		goto i
	}
	P = 4406
j:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+80)))
	if Q&1 != 0 {
		goto k
	}
	R = P
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+376)) = R
	aE = Q&253 | l6<<1
	*(*uint8)(unsafe.Add(a, uint32(l0)+80)) = uint8(aE)
	if l3 != 0 {
		goto m
	}
n:
	if l1 != 0 {
		goto o
	}
p:
	m.StepsLeft = b - 1
	bb = Fn9173(m, l0, l5)
	a = m.M
	b = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	aD = bb
q:
	m.StepsLeft = b
	return aD
g:
	O = 4409
	goto h
i:
	P = 4407
	goto j
k:
	R = O
	goto l
m:
	m.StepsLeft = b - 1
	aF = Fn8909(m, l0, l3, l4)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if aF == 0 {
		aD = 0
		goto q
	}
	goto n
a:
	m.StepsLeft = b
	return 0
o:
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if aH == l2 {
		goto r
	}
	m.StepsLeft = b - 1
	Fn11732(m)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11733(m, 8993003, 0, 8445534)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	aB = 0
	m.StepsLeft = b - 1
	Fn11734(m, 57, 105, aB, aB)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	m.StepsLeft = b
	return 0
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = aC
	goto p
s:
	m.StepsLeft = b - 1
	ba = Fn8922(m, l1, e, c)
	a = m.M
	b = m.StepsLeft
	aC = 4199
	goto c
r:
	c = l0 + 128
	e = l2 << 3
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+80)))
	if base.B2i32(S&64 == 0)^int32(uint32(S&2)>>1) != 0 {
		goto s
	}
	T = 0
	if base.B2i32(l1 == T)|base.B2i32(c == T) != 0 {
		goto b
	}
	if base.B2i32(e == 128)|base.B2i32(e == 256)|base.B2i32(e == 192) == 0 {
		goto d
	}
	if e == 128 {
		goto t
	}
	if e == 192 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(c)+240)) = 14
e:
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = 16711935
	n = 8
	o = 24
	p = base.I32_rotr(U&f, n) | base.I32_rotr(U, o)&f
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	V = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	u = base.I32_rotr(V&f, n) | base.I32_rotr(V, o)&f
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = u
	W = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	v = base.I32_rotr(W&f, n) | base.I32_rotr(W, o)&f
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = v
	X = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	w = base.I32_rotr(X&f, n) | base.I32_rotr(X, o)&f
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = w
	if e == 128 {
		goto v
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	q = 16711935
	ae = 8
	af = 24
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = base.I32_rotr(ad&q, ae) | base.I32_rotr(ad, af)&q
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	ah = base.I32_rotr(ag&q, ae) | base.I32_rotr(ag, af)&q
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ah
	if e == 192 {
		goto w
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	s = 16711935
	ap = 8
	aq = 24
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = base.I32_rotr(ao&s, ap) | base.I32_rotr(ao, aq)&s
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	as = base.I32_rotr(ar&s, ap) | base.I32_rotr(ar, aq)&s
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = as
	if e != 256 {
		goto b
	}
	t = -192
	j = as
	at = u
	au = v
	av = p
	aw = w
	H = 10826144
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = t + c
	aV = *(*int32)(unsafe.Add(a, uint32(H)))
	I = 1020
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(j)>>22)&I)+uint32(_consts[99]))))
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(j)>>14)&I)+uint32(_consts[96]))))
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(j)>>6)&I)+uint32(_consts[97]))))
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(j&255<<2)+uint32(_consts[98]))))
	J = aV ^ (aW ^ (aX<<24 ^ av ^ aY<<16 ^ aZ<<8))
	*(*int32)(unsafe.Add(a, uint32(d+224))) = J
	K = at ^ J
	*(*int32)(unsafe.Add(a, uint32(d+228))) = K
	L = K ^ au
	*(*int32)(unsafe.Add(a, uint32(d+232))) = L
	k = L ^ aw
	*(*int32)(unsafe.Add(a, uint32(d+236))) = k
	if t == 0 {
		goto b
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(k&255<<2)+uint32(_consts[99]))))
	a1 = *(*int32)(unsafe.Add(a, uint32(d+208)))
	N = 1020
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(k)>>22)&N)+uint32(_consts[96]))))
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(k)>>14)&N)+uint32(_consts[97]))))
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(k)>>6)&N)+uint32(_consts[98]))))
	ax = a0 ^ (a1 ^ a2<<24 ^ a3<<16 ^ a4<<8)
	*(*int32)(unsafe.Add(a, uint32(d+240))) = ax
	a5 = *(*int32)(unsafe.Add(a, uint32(d+212)))
	ay = a5 ^ ax
	*(*int32)(unsafe.Add(a, uint32(d+244))) = ay
	a6 = *(*int32)(unsafe.Add(a, uint32(d+216)))
	az = a6 ^ ay
	*(*int32)(unsafe.Add(a, uint32(d+248))) = az
	aA = j ^ az
	*(*int32)(unsafe.Add(a, uint32(d+252))) = aA
	t = t + 32
	j = aA
	at = K
	au = L
	av = J
	aw = k
	H = H + 4
	goto x
d:
	aC = 4198
	goto c
b:
	goto d
t:
	*(*int32)(unsafe.Add(a, uint32(c)+240)) = 10
	goto e
u:
	*(*int32)(unsafe.Add(a, uint32(c)+240)) = 12
	goto e
f:
	goto b
v:
	x = 10826144
	y = -160
	Y = p
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = c + y
	aI = *(*int32)(unsafe.Add(a, uint32(x)))
	l = *(*int32)(unsafe.Add(a, uint32(g+172)))
	z = 1020
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(l)>>14)&z)+uint32(_consts[96]))))
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(l)>>6)&z)+uint32(_consts[97]))))
	Z = 16
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(l&255<<2)+uint32(_consts[98]))))
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(l)>>22)&z)+uint32(_consts[99]))))
	A = aI ^ (aJ<<24 ^ Y ^ aK<<(uint(Z)%32) ^ aL<<8 ^ aM)
	*(*int32)(unsafe.Add(a, uint32(g+176))) = A
	aN = *(*int32)(unsafe.Add(a, uint32(g+164)))
	aa = aN ^ A
	*(*int32)(unsafe.Add(a, uint32(g+180))) = aa
	aO = *(*int32)(unsafe.Add(a, uint32(g+168)))
	ab = aO ^ aa
	*(*int32)(unsafe.Add(a, uint32(g+184))) = ab
	*(*int32)(unsafe.Add(a, uint32(g+188))) = l ^ ab
	ac = y + Z
	if ac != 0 {
		x = x + 4
		y = ac
		Y = A
		goto y
	}
	goto f
w:
	r = -168
	i = ah
	ai = u
	aj = v
	ak = p
	al = w
	B = 10826144
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = r + c
	aP = *(*int32)(unsafe.Add(a, uint32(B)))
	C = 1020
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(i)>>22)&C)+uint32(_consts[99]))))
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(i)>>14)&C)+uint32(_consts[96]))))
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(i)>>6)&C)+uint32(_consts[97]))))
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(i&255<<2)+uint32(_consts[98]))))
	D = aP ^ (aQ ^ (aR<<24 ^ ak ^ aS<<16 ^ aT<<8))
	*(*int32)(unsafe.Add(a, uint32(h+192))) = D
	E = ai ^ D
	*(*int32)(unsafe.Add(a, uint32(h+196))) = E
	F = E ^ aj
	*(*int32)(unsafe.Add(a, uint32(h+200))) = F
	G = F ^ al
	*(*int32)(unsafe.Add(a, uint32(h+204))) = G
	if r == 0 {
		goto f
	}
	aU = *(*int32)(unsafe.Add(a, uint32(h+184)))
	am = aU ^ G
	*(*int32)(unsafe.Add(a, uint32(h+208))) = am
	an = i ^ am
	*(*int32)(unsafe.Add(a, uint32(h+212))) = an
	r = r + 24
	i = an
	ai = E
	aj = F
	ak = D
	al = G
	B = B + 4
	goto z
}
func Fn9279(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, d, e, f, c, q, i, j, k, l, n, o, g, r, p, s int32
	h = *(*int32)(unsafe.Add(b, uint32(l0)+512))
	if h == 0 {
		if 1073741824 <= uint32(l3) {
			d = l1
			e = l2
			f = l3
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				c = 1073741824
				q = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+80)))
				i = 1
				m.StepsLeft = a - 1
				Fn9275(m, e, d, c, l0+128, l0+256, l0+384, l0+32, int32(uint32(q)>>(uint(i)%32))&i)
				b = m.M
				a = m.StepsLeft
				j = d + c
				k = e + c
				l = f - c
				if f < c {
					d = j
					e = k
					f = l
					continue
				}
				break
				break
			}
			n = j
			o = k
			g = l
		} else {
			n = l1
			o = l2
			g = l3
		}
		if g != 0 {
			r = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+80)))
			p = 1
			m.StepsLeft = a - 1
			Fn9275(m, o, n, g, l0+128, l0+256, l0+384, l0+32, int32(uint32(r)>>(uint(p)%32))&p)
			b = m.M
			a = m.StepsLeft
		} else {
		}
		m.StepsLeft = a
		return 1
	}
	m.StepsLeft = a - 1
	m.T0[h].(func(*base.Module, int32, int32, int32, int32, int32))(m, l2, l1, l3, l0+128, l0+32)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return 1
}
func Fn9300(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var as, e, at, f, H, I, J, i, j, w, K, L, au, N, av, c int32
	var aw, O, x, y, P, k, Q, ax, ay, R, l, S, T, z, A, U int32
	var n, V, az, W, aA, o, X, Y, Z, p, aa, ab, ac, B, C, g int32
	var ad, ae, af, h, ag, aB, ah, aC, d, aD, q, D, E, ai, r, aj int32
	var aE, aF, ak, s, al, am, F, G, an, t, ao, aG, ap, aH, u, aq int32
	var ar, v, aI int32
	var aJ, aK, aL, aM, aN, aO, aP, aQ int64
	as = m.G0
	e = as - 16
	m.G0 = e
	at = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = at
	if 1073741824 <= uint32(l3) {
		f = l0 + 32
		H = l0 + 384
		I = l0 + 256
		J = l0 + 128
		i = l1
		j = l2
		w = l3
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			K = 1073741824
			L = e + 12
			au = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+80)))
			N = 1
			av = m.G0
			c = av - 16
			m.G0 = c
			aw = *(*int32)(unsafe.Add(a, uint32(L)))
			O = aw & 7
			if int32(uint32(au)>>(uint(N)%32))&N != 0 {
				x = j
				y = i
				P = K
				k = O
				for {
					b--
					if b < 0 {
						b = base.StepsOut(m, b)
					}
					if k == 0 {
						aJ = *(*int64)(unsafe.Add(a, uint32(f)))
						*(*int64)(unsafe.Add(a, uint32(c)+8)) = aJ
						m.StepsLeft = b - 1
						Fn9272(m, c+8, J, I, H)
						a = m.M
						b = m.StepsLeft
						aK = *(*int64)(unsafe.Add(a, uint32(c)+8))
						*(*int64)(unsafe.Add(a, uint32(f))) = aK
					} else {
					}
					Q = f + k
					ax = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
					ay = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
					R = ax ^ ay
					*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(R)
					*(*uint8)(unsafe.Add(a, uint32(Q))) = uint8(R)
					l = 1
					S = (k + l) & 7
					T = P - l
					if T != 0 {
						x = x + l
						y = y + l
						P = T
						k = S
						continue
					}
					break
					break
				}
				Z = S
			} else {
				z = j
				A = i
				U = K
				n = O
				for {
					b--
					if b < 0 {
						b = base.StepsOut(m, b)
					}
					if n == 0 {
						aL = *(*int64)(unsafe.Add(a, uint32(f)))
						*(*int64)(unsafe.Add(a, uint32(c)+8)) = aL
						m.StepsLeft = b - 1
						Fn9272(m, c+8, J, I, H)
						a = m.M
						b = m.StepsLeft
						aM = *(*int64)(unsafe.Add(a, uint32(c)+8))
						*(*int64)(unsafe.Add(a, uint32(f))) = aM
					} else {
					}
					V = f + n
					az = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
					W = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
					*(*uint8)(unsafe.Add(a, uint32(V))) = uint8(W)
					aA = W ^ az
					*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(aA)
					o = 1
					X = (n + o) & 7
					Y = U - o
					if Y != 0 {
						z = z + o
						A = A + o
						U = Y
						n = X
						continue
					}
					break
					break
				}
				Z = X
			}
			*(*int32)(unsafe.Add(a, uint32(L))) = Z
			m.G0 = c + 16
			p = 1073741824
			aa = i + p
			ab = j + p
			ac = w - p
			if w < p {
				i = aa
				j = ab
				w = ac
				continue
			}
			break
			break
		}
		B = aa
		C = ab
		g = ac
	} else {
		B = l1
		C = l2
		g = l3
	}
	if g != 0 {
		ad = l0 + 128
		ae = l0 + 256
		af = l0 + 384
		h = l0 + 32
		ag = e + 12
		aB = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+80)))
		ah = 1
		aC = m.G0
		d = aC - 16
		m.G0 = d
		aD = *(*int32)(unsafe.Add(a, uint32(ag)))
		q = aD & 7
		if int32(uint32(aB)>>(uint(ah)%32))&ah != 0 {
			if g == 0 {
				v = q
			} else {
				D = C
				E = B
				ai = g
				r = q
				for {
					b--
					if b < 0 {
						b = base.StepsOut(m, b)
					}
					if r == 0 {
						aN = *(*int64)(unsafe.Add(a, uint32(h)))
						*(*int64)(unsafe.Add(a, uint32(d)+8)) = aN
						m.StepsLeft = b - 1
						Fn9272(m, d+8, ad, ae, af)
						a = m.M
						b = m.StepsLeft
						aO = *(*int64)(unsafe.Add(a, uint32(d)+8))
						*(*int64)(unsafe.Add(a, uint32(h))) = aO
					} else {
					}
					aj = h + r
					aE = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
					aF = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
					ak = aE ^ aF
					*(*uint8)(unsafe.Add(a, uint32(E))) = uint8(ak)
					*(*uint8)(unsafe.Add(a, uint32(aj))) = uint8(ak)
					s = 1
					al = (r + s) & 7
					am = ai - s
					if am != 0 {
						D = D + s
						E = E + s
						ai = am
						r = al
						continue
					}
					break
					break
				}
				v = al
			}
		} else {
			if g == 0 {
				v = q
			} else {
				F = C
				G = B
				an = g
				t = q
				for {
					b--
					if b < 0 {
						b = base.StepsOut(m, b)
					}
					if t == 0 {
						aP = *(*int64)(unsafe.Add(a, uint32(h)))
						*(*int64)(unsafe.Add(a, uint32(d)+8)) = aP
						m.StepsLeft = b - 1
						Fn9272(m, d+8, ad, ae, af)
						a = m.M
						b = m.StepsLeft
						aQ = *(*int64)(unsafe.Add(a, uint32(d)+8))
						*(*int64)(unsafe.Add(a, uint32(h))) = aQ
					} else {
					}
					ao = h + t
					aG = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
					ap = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
					*(*uint8)(unsafe.Add(a, uint32(ao))) = uint8(ap)
					aH = ap ^ aG
					*(*uint8)(unsafe.Add(a, uint32(G))) = uint8(aH)
					u = 1
					aq = (t + u) & 7
					ar = an - u
					if ar != 0 {
						F = F + u
						G = G + u
						an = ar
						t = aq
						continue
					}
					break
					break
				}
				v = aq
			}
		}
		*(*int32)(unsafe.Add(a, uint32(ag))) = v
		m.G0 = d + 16
	} else {
	}
	aI = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = aI
	m.G0 = e + 16
	m.StepsLeft = b
	return 1
}
func Fn9301(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, o, c, p, f, e, i, q, j, g, d, k, r, s, l, t int32
	var u, v, n int32
	h = 0
	o = m.G0
	c = o - 16
	m.G0 = c
	*(*uint8)(unsafe.Add(b, uint32(c)+14)) = uint8(h)
	p = int32(*(*int8)(unsafe.Add(b, uint32(l0)+80)))
	if p < h {
		f = l3
	} else {
		f = l3 << 3
	}
	if f != 0 {
		e = 0
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			i = int32(uint32(e) >> 3)
			q = int32(*(*uint8)(unsafe.Add(b, uint32(l2+i))))
			j = 7
			g = e & j
			d = 1
			k = 128
			r = (0 - int32(uint32(q)>>(uint(g^j)%32))&d) & k
			*(*uint8)(unsafe.Add(b, uint32(c)+15)) = uint8(r)
			s = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+80)))
			m.StepsLeft = a - 1
			Fn9298(m, c+15, c+14, d, d, l0+128, l0+256, l0+384, l0+32, int32(uint32(s)>>(uint(d)%32))&d)
			b = m.M
			a = m.StepsLeft
			l = l1 + i
			t = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
			u = int32(*(*uint8)(unsafe.Add(b, uint32(c)+14)))
			v = t&(int32(-129)>>(uint(g)%32)) | int32(uint32(u&k)>>(uint(g)%32))
			*(*uint8)(unsafe.Add(b, uint32(l))) = uint8(v)
			n = e + d
			if f != n {
				e = n
				continue
			}
			break
			break
		}
	} else {
	}
	m.G0 = c + 16
	m.StepsLeft = a
	return 1
}
func Fn9469(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e int64
	var f, g, h, i, j, k, l, n, o int32
	base.MemoryFill(m, l0+32, int32(0), int32(88))
	b = *(*int64)(unsafe.Add(a, _consts[100]))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = b
	c = *(*int64)(unsafe.Add(a, _consts[101]))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = c
	d = *(*int64)(unsafe.Add(a, _consts[102]))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	e = *(*int64)(unsafe.Add(a, _consts[103]))
	*(*int64)(unsafe.Add(a, uint32(l0))) = e
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = f
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = g ^ 1779033703
	h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = h ^ -1150833019
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = i ^ 1013904242
	j = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = j ^ -1521486534
	k = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = k ^ 1359893119
	l = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = l ^ -1694144372
	n = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = n ^ 528734635
	o = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = o ^ 1541459225
	return 1
}
func Fn9583(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, d, e, b, f, g, h, i, j, k, l, n, o, p, q, r int32
	var s, t, u, v, w, x, y, z, A, B int32
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3)))
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(c)
	d = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2)))
	*(*uint8)(unsafe.Add(a, uint32(l1)+1)) = uint8(d)
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = 8
	f = int32(uint32(e) >> (uint(b) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l1)+2)) = uint8(f)
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*uint8)(unsafe.Add(a, uint32(l1)+3)) = uint8(g)
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+7)))
	*(*uint8)(unsafe.Add(a, uint32(l1)+4)) = uint8(h)
	i = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+6)))
	*(*uint8)(unsafe.Add(a, uint32(l1)+5)) = uint8(i)
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	k = int32(uint32(j) >> (uint(b) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l1)+6)) = uint8(k)
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint8)(unsafe.Add(a, uint32(l1)+7)) = uint8(l)
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+11)))
	*(*uint8)(unsafe.Add(a, uint32(l1)+8)) = uint8(n)
	o = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+10)))
	*(*uint8)(unsafe.Add(a, uint32(l1)+9)) = uint8(o)
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	q = int32(uint32(p) >> (uint(b) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l1)+10)) = uint8(q)
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(l1)+11)) = uint8(r)
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+15)))
	*(*uint8)(unsafe.Add(a, uint32(l1)+12)) = uint8(s)
	t = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+14)))
	*(*uint8)(unsafe.Add(a, uint32(l1)+13)) = uint8(t)
	u = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	v = int32(uint32(u) >> (uint(b) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l1)+14)) = uint8(v)
	w = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*uint8)(unsafe.Add(a, uint32(l1)+15)) = uint8(w)
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	*(*uint8)(unsafe.Add(a, uint32(l1)+16)) = uint8(x)
	y = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+18)))
	*(*uint8)(unsafe.Add(a, uint32(l1)+17)) = uint8(y)
	z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	A = int32(uint32(z) >> (uint(b) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l1)+18)) = uint8(A)
	B = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*uint8)(unsafe.Add(a, uint32(l1)+19)) = uint8(B)
	return
}
func Fn9599(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, c, r, s, h, t, u, v, i, e, d, j, w, x, k, y int32
	var z, l, A, B, C, D, E, F, G, H, I, f, g, J, n, o int32
	var p int32
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	c = Fn9600(m, q)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if c != 0 {
		goto b
	}
	p = 0
c:
	m.StepsLeft = b
	return p
a:
	m.StepsLeft = b
	return 0
b:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	Fn8427(m, h, 0)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	u = Fn8444(m, h, s)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u != 0 {
		goto d
	}
e:
	A = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	Fn8430(m, A)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn8876(m, c+8)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	Fn6408(m, c+36, D)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.StepsLeft = b - 1
	Fn6408(m, c+708, F)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11740(m, c, 8993003, 0)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	m.StepsLeft = b
	return 0
f:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = I
	f = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = f
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = g
	J = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = J
	if f != 0 {
		goto g
	}
h:
	if g != 0 {
		goto i
	}
j:
	p = c
	goto c
d:
	i = 8
	e = c + i
	d = l0 + i
	j = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if j != 0 {
		goto k
	}
	k = 0
l:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = k
	y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = y
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(e))) = z
	l = 1
m:
	if l != 0 {
		goto f
	}
	goto e
k:
	m.StepsLeft = b - 1
	w = Fn8434(m, j)
	a = m.M
	b = m.StepsLeft
	if w != 0 {
		x = *(*int32)(unsafe.Add(a, uint32(d)+4))
		k = x
		goto l
	}
	l = 0
	goto m
g:
	n = 36
	base.MemoryCopy(m, c+n, l0+n, f)
	goto h
i:
	o = 708
	base.MemoryCopy(m, c+o, l0+o, g)
	goto j
}
func Fn9641(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, k, A, l, f, n, B, o, p, g, q, C, D, E, r, F int32
	var s, G, t, H, I, u, h, v, J, w, x, d, y, z, K, L int32
	var e, i, j int32
	c = 1
	if l1 == 0 {
		j = c
		goto d
	}
	k = *(*int32)(unsafe.Add(b, uint32(l1)))
	A = base.B2i32(k == 0)
	if k == 0 {
		j = c
		goto d
	}
	if A|base.B2i32(l1 == 0) != 0 {
		e = c
		goto b
	}
	if base.B2i32(l1 == 0)|0 != 0 {
		goto e
	}
	l = *(*int32)(unsafe.Add(b, uint32(l1)))
	if l == 0 {
		goto e
	}
	f = l1
	n = l
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	B = Fn18578(m, 8637126, n)
	b = m.M
	a = m.StepsLeft
	if B == 0 {
		goto j
	}
	o = f + 20
	p = *(*int32)(unsafe.Add(b, uint32(o)))
	if p != 0 {
		f = o
		n = p
		goto i
	}
e:
	g = 0
k:
	if g != 0 {
		goto l
	}
m:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto f
	}
	u = *(*int32)(unsafe.Add(b, uint32(l1)))
	if u == 0 {
		goto f
	}
	h = l1
	v = u
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	J = Fn18578(m, 8551511, v)
	b = m.M
	a = m.StepsLeft
	if J == 0 {
		goto o
	}
	w = h + 20
	x = *(*int32)(unsafe.Add(b, uint32(w)))
	if x != 0 {
		h = w
		v = x
		goto n
	}
f:
	d = 0
p:
	if d == 0 {
		e = c
		goto b
	}
	y = *(*int32)(unsafe.Add(b, uint32(l0)+60))
	if y != 0 {
		goto q
	}
g:
	*(*int32)(unsafe.Add(b, uint32(d)+16)) = 0
	i = 1
h:
	j = i
d:
	m.StepsLeft = a
	return j
b:
	i = e
	goto h
c:
	e = 0
	goto b
j:
	g = f
	goto k
l:
	q = *(*int32)(unsafe.Add(b, uint32(l0+8)))
	C = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if C == 1 {
		goto r
	}
	t = -1
s:
	m.StepsLeft = a - 1
	H = Fn6712(m, g, t)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H == 0 {
		goto c
	}
	goto m
r:
	if q == 0 {
		goto t
	}
	m.StepsLeft = a - 1
	s = Fn8576(m, q)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if s <= 0 {
		goto c
	}
	t = s
	goto s
t:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8636488)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	r = 0
	m.StepsLeft = a - 1
	Fn11734(m, 57, 129, r, r)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F == 0 {
		i = 0
		goto h
	}
a:
	m.StepsLeft = a
	return 0
o:
	d = h
	goto p
u:
	m.StepsLeft = a - 1
	K = Fn6727(m, d, y, z)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K != 0 {
		e = c
		goto b
	}
	goto c
q:
	z = *(*int32)(unsafe.Add(b, uint32(l0)+64))
	if z != 0 {
		goto u
	}
	goto g
	goto g
}
func Fn9733(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, c, n, o, p, q, r, s, t, u, v, g, e, d, h, w int32
	var x, i, y, z, j, A, B, C, D, E, F, G, H, k, I int32
	var f int64
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	c = Fn11737(m, 32, 8993003, 0)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if c != 0 {
		goto c
	}
d:
	m.StepsLeft = b
	return 0
a:
	m.StepsLeft = b
	return 0
c:
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	m.StepsLeft = b - 1
	q = Fn8883(m, o, p, c+16, c+20)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	m.StepsLeft = b - 1
	u = Fn8883(m, s, t, c+24, c+28)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u == 0 {
		goto b
	}
	g = 4
	e = c + g
	d = l0 + g
	h = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if h != 0 {
		goto e
	}
	i = 0
f:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = i
	y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = y
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(e))) = z
	j = 1
g:
	if j != 0 {
		m.StepsLeft = b
		return c
	}
b:
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn8873(m, c+4)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+16))
	D = *(*int32)(unsafe.Add(a, uint32(c)+20))
	m.StepsLeft = b - 1
	Fn11742(m, C, D, 8993003, 0)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)+24))
	G = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.StepsLeft = b - 1
	Fn11742(m, F, G, 8993003, 0)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	k = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = k
	f = 0
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(c))) = A
	m.StepsLeft = b - 1
	Fn11740(m, c, 8993003, k)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto d
e:
	m.StepsLeft = b - 1
	w = Fn8534(m, h)
	a = m.M
	b = m.StepsLeft
	if w != 0 {
		x = *(*int32)(unsafe.Add(a, uint32(d)+4))
		i = x
		goto f
	}
	j = 0
	goto g
}
func Fn9790(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, i, j, k, l, n, o, c, p, q, d, r, s, e, t int32
	var u, f, v, w int32
	g = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	m.StepsLeft = b - 1
	Fn8425(m, i)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	m.StepsLeft = b - 1
	Fn6756(m, k)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	m.StepsLeft = b - 1
	Fn11740(m, n, 8993003, 0)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if c != 0 {
		goto c
	}
d:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if d != 0 {
		goto e
	}
f:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if e != 0 {
		goto g
	}
h:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if f != 0 {
		goto i
	}
b:
	base.MemoryFill(m, l0, int32(0), int32(104))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = h
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 19
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = 4294967297
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = 34359738371
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 64
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = g
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
c:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	Fn11742(m, c, p, 8993003, 0)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto d
e:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	m.StepsLeft = b - 1
	Fn11742(m, d, r, 8993003, 0)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto f
g:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	m.StepsLeft = b - 1
	Fn11742(m, e, t, 8993003, 0)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto h
i:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	m.StepsLeft = b - 1
	Fn11742(m, f, v, 8993003, 0)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn9945(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, n, J, h, K, o, L, N, c, t, u, v, w, O, P, p int32
	var d, x, e, y, z, A, q, i, Q, j, B, k, C, D, R, E int32
	var S, F, G, l, r, f, g, H, T, I int32
	s = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	n = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	J = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	m.StepsLeft = b - 1
	h = Fn6427(m, J)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	if h != 0 {
		goto g
	}
	I = 0
h:
	m.StepsLeft = b
	return I
b:
	m.StepsLeft = b
	return 0
g:
	if l2&4 == 0 {
		c = 1
		goto d
	}
	o = 0
	if base.B2i32(s == o)|base.B2i32(n == o) != 0 {
		c = o
		goto d
	}
	m.StepsLeft = b - 1
	L = Fn8061(m, s, n, h)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	c = base.B2i32(L == 0)
d:
	if l2&3 != 0 {
		goto i
	}
	H = c
j:
	m.StepsLeft = b - 1
	Fn6431(m, h)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	I = H
	goto h
i:
	if l2&2 == 0 {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	u = 0
	v = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if base.B2i32(t == u)|base.B2i32(v == u) != 0 {
		goto e
	}
	w = 1
	if c == 0 {
		goto k
	}
	m.StepsLeft = b - 1
	O = Fn8062(m, n, t, v, h)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	f = base.B2i32(O == 0)
	g = w
a:
	H = f & g
	goto j
e:
	p = 0
	if l2&1 == p {
		f = c
		g = p
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	x = 0
	e = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if base.B2i32(d == x)|base.B2i32(e == x) != 0 {
		f = c
		g = p
		goto a
	}
	y = 1
	if c == 0 {
		goto l
	}
	if e != 0 {
		goto m
	}
	z = 0
n:
	if z == 0 {
		goto o
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if q != 0 {
		goto p
	}
	i = 1
q:
	Q = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if q != Q {
		l = i
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)+4))
	B = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if B < j {
		l = i
		goto c
	}
	if B <= j {
		goto r
	}
s:
	if q != 0 {
		goto t
	}
	G = -1
u:
	l = G
c:
	r = l
f:
	f = base.B2i32(r == 0)
	g = y
	goto a
k:
	f = 0
	g = w
	goto a
l:
	f = 0
	g = y
	goto a
m:
	z = d
	goto n
o:
	if d != 0 {
		goto v
	}
	A = base.B2i32(e != 0)
w:
	r = A
	goto f
v:
	A = -1
	goto w
p:
	i = -1
	goto q
r:
	k = j<<2 - 4
	C = j + 1
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = C - 1
	if D <= 0 {
		goto y
	}
	R = *(*int32)(unsafe.Add(a, uint32(d)))
	E = *(*int32)(unsafe.Add(a, uint32(R+k)))
	S = *(*int32)(unsafe.Add(a, uint32(e)))
	F = *(*int32)(unsafe.Add(a, uint32(S+k)))
	if uint32(F) < uint32(E) {
		l = i
		goto c
	}
	if uint32(F) <= uint32(E) {
		k = k - 4
		C = D
		goto x
	}
	goto s
y:
	r = 0
	goto f
t:
	G = 1
	goto u
}
func Fn9980(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var n, c, o, E, p, q, d, F, G, r, e, s, H, t, u, f int32
	var I, J, v, g, w, K, x, y, h, L, N, z, i, A, O, B int32
	var C, j, P, Q, R, S, k, T, U, V, D, W, X, Y, l int32
	if base.B2i32(l1 == 0)|0 != 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(b, uint32(l1)))
	if n == 0 {
		goto c
	}
	c = l1
	o = n
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	E = Fn18578(m, 8468295, o)
	b = m.M
	a = m.StepsLeft
	if E == 0 {
		goto l
	}
	p = c + 20
	q = *(*int32)(unsafe.Add(b, uint32(p)))
	if q != 0 {
		c = p
		o = q
		goto k
	}
c:
	d = 0
m:
	if d == 0 {
		goto n
	}
	m.StepsLeft = a - 1
	F = Fn6706(m, d, l2)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F == 0 {
		m.StepsLeft = a
		return 0
	}
n:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto d
	}
	r = *(*int32)(unsafe.Add(b, uint32(l1)))
	if r == 0 {
		goto d
	}
	e = l1
	s = r
o:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	H = Fn18578(m, 8468195, s)
	b = m.M
	a = m.StepsLeft
	if H == 0 {
		goto p
	}
	t = e + 20
	u = *(*int32)(unsafe.Add(b, uint32(t)))
	if u != 0 {
		e = t
		s = u
		goto o
	}
d:
	f = 0
q:
	if f == 0 {
		goto e
	}
	m.StepsLeft = a - 1
	I = Fn6706(m, f, l3)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I != 0 {
		goto e
	}
	m.StepsLeft = a
	return 0
l:
	d = c
	goto m
a:
	m.StepsLeft = a
	return 0
e:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto f
	}
	v = *(*int32)(unsafe.Add(b, uint32(l1)))
	if v == 0 {
		goto f
	}
	g = l1
	w = v
r:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	K = Fn18578(m, 8636545, w)
	b = m.M
	a = m.StepsLeft
	if K == 0 {
		goto s
	}
	x = g + 20
	y = *(*int32)(unsafe.Add(b, uint32(x)))
	if y != 0 {
		g = x
		w = y
		goto r
	}
f:
	h = 0
t:
	if h == 0 {
		goto g
	}
	m.StepsLeft = a - 1
	L = Fn6706(m, h, l4)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L != 0 {
		goto g
	}
	m.StepsLeft = a
	return 0
p:
	f = e
	goto q
g:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto h
	}
	z = *(*int32)(unsafe.Add(b, uint32(l1)))
	if z == 0 {
		goto h
	}
	i = l1
	A = z
u:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	O = Fn18578(m, 8402738, A)
	b = m.M
	a = m.StepsLeft
	if O == 0 {
		goto v
	}
	B = i + 20
	C = *(*int32)(unsafe.Add(b, uint32(B)))
	if C != 0 {
		i = B
		A = C
		goto u
	}
h:
	j = 0
w:
	if j != 0 {
		goto x
	}
	if l0 != 0 {
		goto b
	}
	m.StepsLeft = a
	return 0
s:
	h = g
	goto t
b:
	k = 0
	T = *(*int32)(unsafe.Add(b, uint32(l0)+72))
	m.StepsLeft = a - 1
	U = Fn7067(m, k, l1, 8766569, l0+9, T)
	b = m.M
	a = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U == 0 {
		l = k
		goto i
	}
	D = *(*int32)(unsafe.Add(b, uint32(l0)+68))
	if D != 0 {
		goto y
	}
j:
	l = 1
i:
	m.StepsLeft = a
	return l
v:
	j = i
	goto w
x:
	P = *(*int32)(unsafe.Add(b, uint32(l0)+76))
	if 1 < uint32(P) {
		goto b
	}
	Q = *(*int32)(unsafe.Add(b, uint32(l0)+72))
	m.StepsLeft = a - 1
	R = Fn6727(m, j, l0+9, Q)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R != 0 {
		goto b
	}
	m.StepsLeft = a
	return 0
y:
	W = *(*int32)(unsafe.Add(b, uint32(l0)+72))
	m.StepsLeft = a - 1
	X = Fn7067(m, 0, l1, 8415747, D, W)
	b = m.M
	a = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X == 0 {
		l = k
		goto i
	}
	goto j
	goto j
}
func Fn10053(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, e, c, f, j, g, k, l, n, o, p, q, r, s, t, u int32
	var v, w, x, h, y, d int32
	i = m.G0
	e = i - 16
	m.G0 = e
	if l1 != 4 {
		h = 0
		goto c
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	f = 0
	*(*int32)(unsafe.Add(b, uint32(l0))) = f
	if c == f {
		d = f
		goto b
	}
	j = *(*int32)(unsafe.Add(b, uint32(c)+144))
	if j != 0 {
		goto e
	}
	g = *(*int32)(unsafe.Add(b, uint32(c)+148))
	k = *(*int32)(unsafe.Add(b, uint32(c)+152))
	if k != 0 {
		goto f
	}
	if g != 0 {
		goto d
	}
	d = c
b:
	m.G0 = e + 16
	m.StepsLeft = a
	return d
c:
	m.StepsLeft = a - 1
	Fn10039(m, h)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	d = 0
	goto b
e:
	d = c
	goto b
d:
	p = *(*int32)(unsafe.Add(b, uint32(c)+4))
	q = *(*int32)(unsafe.Add(b, uint32(p)+48))
	m.StepsLeft = a - 1
	r = Fn10017(m, c, g, q)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r != 0 {
		goto g
	}
	t = *(*int32)(unsafe.Add(b, uint32(c)+4))
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8749707)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(b, uint32(t)))
	*(*int32)(unsafe.Add(b, uint32(e))) = w
	m.StepsLeft = a - 1
	Fn11734(m, 57, 158, 8403390, e)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	h = c
	goto c
f:
	if g != 0 {
		goto h
	}
i:
	m.StepsLeft = a - 1
	n = Fn10042(m, c)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n == 0 {
		h = c
		goto c
	}
	d = c
	goto b
h:
	l = *(*int32)(unsafe.Add(b, uint32(c)+156))
	if l&1 == 0 {
		goto d
	}
	goto i
a:
	m.StepsLeft = a
	return 0
g:
	d = c
	goto b
}
func Fn10097(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, j, k, l, n, o, p, q, r, s, t, u, d, v, w, x int32
	var y, z, e, f, A, B, C, D, g, c, E, F int32
	var h int64
	if l0 != 0 {
		goto c
	}
d:
	m.StepsLeft = b
	return
c:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	Fn8425(m, i)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	Fn8425(m, k)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	Fn8425(m, n)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	m.StepsLeft = b - 1
	Fn8425(m, p)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if r == 0 {
		goto e
	}
f:
	m.StepsLeft = b - 1
	Fn6408(m, l0+56, 64)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if d == 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	w = *(*int32)(unsafe.Add(a, uint32(v)+4))
	m.StepsLeft = b - 1
	Fn6408(m, d, w)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	m.StepsLeft = b - 1
	Fn11740(m, y, 8993003, 0)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
b:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if e != 0 {
		goto g
	}
h:
	m.StepsLeft = b - 1
	Fn11740(m, l0, 8993003, 0)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F == 0 {
		goto d
	}
a:
	m.StepsLeft = b
	return
e:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if s != 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if t == 0 {
		goto b
	}
	goto f
g:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if f != 0 {
		goto i
	}
	g = e
j:
	c = l0 + 32
	m.StepsLeft = b - 1
	Fn11740(m, g, 8993003, 0)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	h = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(c))) = h
	goto h
i:
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	B = *(*int32)(unsafe.Add(a, uint32(A)+40))
	m.StepsLeft = b - 1
	Fn6408(m, f, B<<9|64)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	g = D
	goto j
}
func Fn10102(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, j, k, h, l, f, n, o, g, p, q, r, s, t, u, i int32
	var v, e int32
	var c int64
	d = 0
	if l2 == d {
		e = d
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	if j != 0 {
		e = d
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l2)+120))
	if k != 0 {
		e = d
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l2)))
	l = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if l1 != l {
		e = d
		goto a
	}
	m.StepsLeft = b - 1
	f = Fn8429(m)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	if f == 0 {
		e = d
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(h)+16))
	m.StepsLeft = b - 1
	g = Fn11736(m, o, 8993003, 0)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	if g != 0 {
		goto d
	}
c:
	m.StepsLeft = b - 1
	Fn10094(m, l2)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	i = 0
e:
	m.StepsLeft = b - 1
	Fn8430(m, f)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	e = i
a:
	m.StepsLeft = b
	return e
b:
	m.StepsLeft = b
	return 0
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l2)+44)) = c
	*(*int32)(unsafe.Add(a, uint32(l2)+32)) = g
	*(*int32)(unsafe.Add(a, uint32(l2)+28)) = l2 + 88
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = l2 + 56
	q = *(*int32)(unsafe.Add(a, uint32(l2)))
	r = *(*int32)(unsafe.Add(a, uint32(q)+40))
	*(*int64)(unsafe.Add(a, uint32(l2)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(l2)+64)) = c
	*(*int64)(unsafe.Add(a, uint32(l2)+72)) = c
	*(*int64)(unsafe.Add(a, uint32(l2)+80)) = c
	*(*int64)(unsafe.Add(a, uint32(l2)+88)) = c
	*(*int64)(unsafe.Add(a, uint32(l2)+96)) = c
	*(*int64)(unsafe.Add(a, uint32(l2)+104)) = c
	*(*int64)(unsafe.Add(a, uint32(l2)+112)) = c
	*(*int32)(unsafe.Add(a, uint32(l2)+36)) = g + r<<9
	m.StepsLeft = b - 1
	s = Fn10103(m, l0, f, l2)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	if s != 0 {
		i = 1
		goto e
	}
	goto c
	goto c
}
func Fn10111(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, k, c, g, l, i, n, e, o, p, q, r, s, t, u, v int32
	var w, x, y, h, z, j, A, f int32
	d = 0
	k = m.G0
	c = k - 4096
	m.G0 = c
	if l4 == d {
		f = d
		goto b
	}
	g = 0
	l = *(*int32)(unsafe.Add(b, uint32(l4)+32))
	if base.B2i32(l2 == g)|(base.B2i32(l3 == g)|(base.B2i32(l == g)|base.B2i32(l0 == g))) != 0 {
		f = d
		goto b
	}
	i = *(*int32)(unsafe.Add(b, uint32(l4)))
	n = *(*int32)(unsafe.Add(b, uint32(i)+20))
	if l1 != n {
		f = d
		goto b
	}
	m.StepsLeft = a - 1
	e = Fn8429(m)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if e == 0 {
		f = d
		goto b
	}
	p = *(*int32)(unsafe.Add(b, uint32(i)+32))
	switch p - 1454 {
	case 0:
		goto d
	case 1:
		goto e
	case 2:
		goto f
	default:
	}
g:
	m.StepsLeft = a - 1
	Fn6408(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	j = 0
h:
	m.StepsLeft = a - 1
	Fn8430(m, e)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	f = j
b:
	m.G0 = c + 4096
	m.StepsLeft = a
	return f
a:
	m.StepsLeft = a
	return 0
c:
	if h != 0 {
		j = 1
		goto h
	}
	goto g
f:
	m.StepsLeft = a - 1
	w = Fn10112(m, l0, l2, l3, c, e, l4)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6408(m, c, 4096)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	h = w
	goto c
e:
	m.StepsLeft = a - 1
	t = Fn10112(m, l0, l2, l3, c, e, l4)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6408(m, c, 3072)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	h = t
	goto c
d:
	m.StepsLeft = a - 1
	q = Fn10112(m, l0, l2, l3, c, e, l4)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6408(m, c, 2048)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	h = q
	goto c
}
func Fn10125(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, r, c, e, s, j, g, k, t, l, n, h, u, v, i, w int32
	var x, y, o, z, p, A, B, C, q, D, E, F, G, H, d int32
	f = 0
	r = m.G0
	c = r - 16
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = f
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = f
	e = 1
	if l1 == f {
		d = e
		goto b
	}
	s = *(*int32)(unsafe.Add(b, uint32(l1)))
	if s == 0 {
		d = e
		goto b
	}
	if base.B2i32(l1 == 0)|0 != 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(b, uint32(l1)))
	if j == 0 {
		goto c
	}
	g = l1
	k = j
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	t = Fn18578(m, 8402738, k)
	b = m.M
	a = m.StepsLeft
	if t == 0 {
		goto e
	}
	l = g + 20
	n = *(*int32)(unsafe.Add(b, uint32(l)))
	if n != 0 {
		g = l
		k = n
		goto d
	}
c:
	h = 0
f:
	if h == 0 {
		d = e
		goto b
	}
	m.StepsLeft = a - 1
	u = Fn6740(m, h, c+12, c+8)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u == 1 {
		goto g
	}
h:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	o = 0
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, o, 8485128)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	p = 0
	m.StepsLeft = a - 1
	Fn11734(m, 57, 158, p, p)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	d = o
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return d
e:
	h = g
	goto f
i:
	if i == 0 {
		d = e
		goto b
	}
	B = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	if B != 0 {
		goto j
	}
	F = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	G = Fn10102(m, F, i, l0)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H == 0 {
		d = G
		goto b
	}
a:
	m.StepsLeft = a
	return 0
g:
	i = *(*int32)(unsafe.Add(b, uint32(c)+8))
	w = *(*int32)(unsafe.Add(b, uint32(l0)))
	x = *(*int32)(unsafe.Add(b, uint32(w)+12))
	if i == x {
		goto i
	}
	goto h
j:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	q = 0
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, q, 8485128)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11734(m, 57, 178, 8728684, 0)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	d = q
	goto b
}
func Fn10202(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, j, d, k, l, n, o, f, p, e, q, r, s, t, g, h int32
	var u, v, i, w, x, y, z int32
	m.StepsLeft = a - 1
	c = Fn11737(m, 148, 8993003, 0)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if c != 0 {
		goto d
	}
e:
	m.StepsLeft = a
	return 0
a:
	m.StepsLeft = a
	return 0
d:
	*(*int32)(unsafe.Add(b, uint32(c))) = l0
	m.StepsLeft = a - 1
	d = Fn8429(m)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = d
	if d == 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(b, uint32(l0)+156))
	m.StepsLeft = a - 1
	n = Fn8431(m, d, l, 0)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n != 1 {
		goto b
	}
	f = *(*int32)(unsafe.Add(b, uint32(l0)+160))
	if f == 0 {
		goto f
	}
	p = *(*int32)(unsafe.Add(b, uint32(l0)+156))
	if p == f {
		goto g
	}
	m.StepsLeft = a - 1
	e = Fn8429(m)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = e
	if e == 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(b, uint32(l0)+160))
	m.StepsLeft = a - 1
	s = Fn8431(m, e, r, 0)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s != 1 {
		goto b
	}
h:
	g = *(*int32)(unsafe.Add(b, uint32(l0)+164))
	if g == 0 {
		goto i
	}
	m.StepsLeft = a - 1
	h = Fn8648(m, g)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = h
	if h != 0 {
		m.StepsLeft = a
		return c
	}
b:
	m.StepsLeft = a - 1
	Fn8430(m, d)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if d != i {
		goto j
	}
c:
	x = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	Fn7015(m, x)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11742(m, c, 148, 8993003, 0)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto e
f:
	m.StepsLeft = a
	return c
g:
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = d
	goto h
i:
	m.StepsLeft = a
	return c
j:
	m.StepsLeft = a - 1
	Fn8430(m, i)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn10263(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, p, e, q, P, r, s, f, Q, t, R, S, u, g, v, T int32
	var w, x, h, y, U, V, z, W, X, A, i, B, Y, C, D, j int32
	var Z, aa, ab, E, k, F, ac, G, H, l, ad, ae, af, ag, I, n int32
	var J, ah, K, L, o, N, O, ai, aj, d int32
	c = 0
	if l0 == c {
		d = c
		goto a
	}
	if base.B2i32(l1 == 0)|0 != 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(b, uint32(l1)))
	if p == 0 {
		goto c
	}
	e = l1
	q = p
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	P = Fn18578(m, 8660724, q)
	b = m.M
	a = m.StepsLeft
	if P == 0 {
		goto i
	}
	r = e + 20
	s = *(*int32)(unsafe.Add(b, uint32(r)))
	if s != 0 {
		e = r
		q = s
		goto h
	}
c:
	f = 0
j:
	if f != 0 {
		goto k
	}
l:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto d
	}
	u = *(*int32)(unsafe.Add(b, uint32(l1)))
	if u == 0 {
		goto d
	}
	g = l1
	v = u
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	T = Fn18578(m, 8426529, v)
	b = m.M
	a = m.StepsLeft
	if T == 0 {
		goto n
	}
	w = g + 20
	x = *(*int32)(unsafe.Add(b, uint32(w)))
	if x != 0 {
		g = w
		v = x
		goto m
	}
d:
	h = 0
o:
	if h != 0 {
		goto p
	}
q:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto e
	}
	A = *(*int32)(unsafe.Add(b, uint32(l1)))
	if A == 0 {
		goto e
	}
	i = l1
	B = A
r:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	Y = Fn18578(m, 8585771, B)
	b = m.M
	a = m.StepsLeft
	if Y == 0 {
		goto s
	}
	C = i + 20
	D = *(*int32)(unsafe.Add(b, uint32(C)))
	if D != 0 {
		i = C
		B = D
		goto r
	}
e:
	j = 0
t:
	if j != 0 {
		goto u
	}
v:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto f
	}
	E = *(*int32)(unsafe.Add(b, uint32(l1)))
	if E == 0 {
		goto f
	}
	k = l1
	F = E
w:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	ac = Fn18578(m, 8591157, F)
	b = m.M
	a = m.StepsLeft
	if ac == 0 {
		goto x
	}
	G = k + 20
	H = *(*int32)(unsafe.Add(b, uint32(G)))
	if H != 0 {
		k = G
		F = H
		goto w
	}
f:
	l = 0
y:
	if l != 0 {
		goto z
	}
A:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto g
	}
	I = *(*int32)(unsafe.Add(b, uint32(l1)))
	if I == 0 {
		goto g
	}
	n = l1
	J = I
B:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	ah = Fn18578(m, 8631624, J)
	b = m.M
	a = m.StepsLeft
	if ah == 0 {
		goto C
	}
	K = n + 20
	L = *(*int32)(unsafe.Add(b, uint32(K)))
	if L != 0 {
		n = K
		J = L
		goto B
	}
g:
	o = 0
D:
	if o != 0 {
		goto E
	}
F:
	d = 1
a:
	m.StepsLeft = a
	return d
i:
	f = e
	goto j
k:
	Q = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	switch Q {
	case 0:
		t = 8993003
	case 1:
		goto G
	default:
		d = c
		goto a
	}
H:
	m.StepsLeft = a - 1
	R = Fn6725(m, f, t)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	if R == 0 {
		d = c
		goto a
	}
	goto l
G:
	t = 8888991
	goto H
b:
	m.StepsLeft = a
	return 0
n:
	h = g
	goto o
p:
	y = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	if y != 0 {
		goto I
	}
	z = 8993003
J:
	m.StepsLeft = a - 1
	W = Fn6725(m, h, z)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	if W == 0 {
		d = c
		goto a
	}
	goto q
I:
	m.StepsLeft = a - 1
	U = Fn8574(m, y)
	b = m.M
	a = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	z = U
	goto J
s:
	j = i
	goto t
u:
	Z = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	m.StepsLeft = a - 1
	aa = Fn6712(m, j, Z)
	b = m.M
	a = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	if aa == 0 {
		d = c
		goto a
	}
	goto v
x:
	l = k
	goto y
z:
	ad = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	ae = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	m.StepsLeft = a - 1
	af = Fn6733(m, l, ad, ae)
	b = m.M
	a = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
	if af == 0 {
		d = c
		goto a
	}
	goto A
C:
	o = n
	goto D
E:
	N = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	if N != 0 {
		goto K
	}
	O = 8993003
L:
	m.StepsLeft = a - 1
	ai = Fn6725(m, o, O)
	b = m.M
	a = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto b
	}
	if ai == 0 {
		d = c
		goto a
	}
	goto F
K:
	O = N
	goto L
}
func Fn10300(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, f, g, h, i, j, k, l, n, o, p, q, r, s, t, u int32
	var v, w, x, y, z, A, B, c, C, e int32
	d = 0
	if l0 == d {
		e = d
		goto c
	}
	m.StepsLeft = a - 1
	f = Fn8573(m, l0, 8889492)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if f != 0 {
		c = 13330832
		goto b
	}
	m.StepsLeft = a - 1
	h = Fn8573(m, l0, 8872639)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if h != 0 {
		c = 13330840
		goto b
	}
	m.StepsLeft = a - 1
	j = Fn8573(m, l0, 8864721)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j != 0 {
		c = 13330848
		goto b
	}
	m.StepsLeft = a - 1
	l = Fn8573(m, l0, 8871627)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l != 0 {
		c = 13330856
		goto b
	}
	m.StepsLeft = a - 1
	o = Fn8573(m, l0, 8882074)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o != 0 {
		c = 13330864
		goto b
	}
	m.StepsLeft = a - 1
	q = Fn8573(m, l0, 8872455)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q != 0 {
		c = 13330872
		goto b
	}
	m.StepsLeft = a - 1
	s = Fn8573(m, l0, 8864461)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s != 0 {
		c = 13330880
		goto b
	}
	m.StepsLeft = a - 1
	u = Fn8573(m, l0, 8872630)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u != 0 {
		c = 13330888
		goto b
	}
	m.StepsLeft = a - 1
	w = Fn8573(m, l0, 8864712)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w != 0 {
		c = 13330896
		goto b
	}
	m.StepsLeft = a - 1
	y = Fn8573(m, l0, 8871618)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != 0 {
		c = 13330904
		goto b
	}
	m.StepsLeft = a - 1
	A = Fn8573(m, l0, 8882065)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A == 0 {
		e = d
		goto c
	}
	c = 13330912
b:
	C = *(*int32)(unsafe.Add(b, uint32(c)))
	e = C
c:
	m.StepsLeft = a
	return e
a:
	m.StepsLeft = a
	return 0
}
func Fn10581(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var w, d, i, x, y, g, z, h, A, j, k, B, l, C, n, D int32
	var o, E, F, G, H, I, p, J, K, q, e, r, s, t, f, u int32
	var v, L, N, c int32
	_ = N
	w = m.G0
	d = w - 16
	m.G0 = d
	i = *(*int32)(unsafe.Add(b, uint32(l0)+324))
	if i != 0 {
		h = i
		goto c
	}
	x = *(*int32)(unsafe.Add(b, uint32(l0)))
	y = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	g = Fn8447(m, x, l0+13, y)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+324)) = g
	if g != 0 {
		h = g
		goto c
	}
	c = 0
b:
	m.G0 = d + 16
	m.StepsLeft = a
	return c
c:
	if h == 0 {
		goto d
	}
	A = *(*int32)(unsafe.Add(b, uint32(h)+12))
	j = 1
	k = int32(uint32(A)>>(uint(j)%32)) & j
e:
	if k != 0 {
		goto f
	}
	o = 1
	if l1 == 0 {
		c = o
		goto b
	}
	m.StepsLeft = a - 1
	E = Fn18585(m, l1)
	b = m.M
	a = m.StepsLeft
	if uint32(E) <= 49 {
		goto g
	}
h:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	p = 0
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, p, 8671793)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(d))) = l1
	m.StepsLeft = a - 1
	Fn11734(m, 57, 122, 8504568, d)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K == 0 {
		c = p
		goto b
	}
a:
	m.StepsLeft = a
	return 0
d:
	k = 0
	goto e
f:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	l = 0
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, l, 8671793)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	n = 0
	m.StepsLeft = a - 1
	Fn11734(m, 57, 183, n, n)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	c = l
	goto b
i:
	q = l0 + 13
	e = 0
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	r = q + e
	s = l1 + e
	t = int32(*(*uint8)(unsafe.Add(b, uint32(s))))
	if t == 0 {
		goto k
	}
	*(*uint8)(unsafe.Add(b, uint32(r))) = uint8(t)
	f = e + 1
	if 49 != f {
		e = f
		goto j
	}
	u = q + f
	v = l1 + f
l:
	L = 0
	*(*uint8)(unsafe.Add(b, uint32(u))) = uint8(L)
	m.StepsLeft = a - 1
	N = Fn18585(m, v)
	b = m.M
	a = m.StepsLeft
	c = o
	goto b
g:
	F = *(*int32)(unsafe.Add(b, uint32(l0)+324))
	m.StepsLeft = a - 1
	G = Fn8573(m, F, l1)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G != 0 {
		goto i
	}
	goto h
k:
	u = r
	v = s
	goto l
}
func Fn10628(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, g, h, e, i, k, f, c, l, n, o, p, q, r, s, t int32
	var u, v, w, x, y, z, d int32
	j = m.G0
	g = j - 32
	m.G0 = g
	if l4 == 0 {
		goto e
	}
	h = 0
	if 255 < uint32(l3) {
		d = h
		goto c
	}
	e = l1 + l3 + 2
	if uint32(e) < uint32(l1) {
		d = h
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(l6))) = e
	if 1025 <= uint32(e) {
		goto f
	}
	f = l5
g:
	c = g + 4
	m.StepsLeft = a - 1
	l = Fn6692(m, c, f, e)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	o = Fn6698(m, c, 0, 1)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	q = Fn6698(m, c, base.I64_extend_i32_u(l3), 1)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	s = Fn6699(m, c, l2, l3)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	u = Fn6699(m, c, l0, l1)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	w = Fn6696(m, c)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == 0 {
		goto b
	}
	d = f
c:
	m.G0 = g + 32
	m.StepsLeft = a
	return d
e:
	*(*int32)(unsafe.Add(b, uint32(l6))) = l1
	d = l0
	goto c
f:
	m.StepsLeft = a - 1
	i = Fn11737(m, e, 8993003, 0)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if i == 0 {
		d = h
		goto c
	}
	f = i
	goto g
a:
	m.StepsLeft = a
	return 0
b:
	if l5 != f {
		goto h
	}
d:
	m.StepsLeft = a - 1
	Fn6701(m, g+4)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	d = 0
	goto c
h:
	m.StepsLeft = a - 1
	Fn11740(m, f, 8993003, 0)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn10689(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, t, d, u, i, v, e, w, x, j, f, k, y, l, n, g int32
	var o, p, q, z, A, B, C, r, D, s, E, F, c int32
	h = 0
	t = m.G0
	d = t - 16
	m.G0 = d
	if l0 == h {
		c = h
		goto a
	}
	u = *(*int32)(unsafe.Add(b, uint32(l0)+40))
	if u != 8192 {
		goto c
	}
	i = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	if i == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn6408(m, i, 32)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+36)) = 0
c:
	e = 1
	if l1 == 0 {
		c = e
		goto a
	}
	w = *(*int32)(unsafe.Add(b, uint32(l1)))
	if w == 0 {
		c = e
		goto a
	}
	x = *(*int32)(unsafe.Add(b, uint32(l0)+40))
	if x != 4096 {
		c = e
		goto a
	}
	if base.B2i32(l1 == 0)|0 != 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(b, uint32(l1)))
	if j == 0 {
		goto d
	}
	f = l1
	k = j
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	y = Fn18578(m, 8669184, k)
	b = m.M
	a = m.StepsLeft
	if y == 0 {
		goto g
	}
	l = f + 20
	n = *(*int32)(unsafe.Add(b, uint32(l)))
	if n != 0 {
		f = l
		k = n
		goto f
	}
d:
	g = 0
h:
	if g == 0 {
		c = e
		goto a
	}
	o = l0 + 4
	*(*int32)(unsafe.Add(b, uint32(l0)+36)) = o
	p = 32
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = p
	q = l0 + 36
	m.StepsLeft = a - 1
	z = Fn6724(m, g, q, p, d+12)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	if z == 0 {
		goto e
	}
	B = *(*int32)(unsafe.Add(b, uint32(d)+12))
	if B != 32 {
		goto e
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+44)) = 1
	c = e
a:
	m.G0 = d + 16
	m.StepsLeft = a
	return c
b:
	m.StepsLeft = a
	return 0
g:
	g = f
	goto h
e:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	r = 0
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, r, 8483681)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	s = 0
	m.StepsLeft = a - 1
	Fn11734(m, 57, 154, s, s)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn6408(m, o, 32)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(q))) = 0
	c = r
	goto a
}
func Fn10702(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, l, n, g, d, o, p, h, e, i, j, k, f, q, r, s int32
	var t int32
	c = l0
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	l = *(*int32)(unsafe.Add(b, uint32(c)))
	switch l {
	case 0:
		goto g
	case 1:
		goto h
	default:
	}
	c = c + 8
	goto f
b:
	d = l0
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	o = *(*int32)(unsafe.Add(b, uint32(d)))
	switch o {
	case 0:
		goto j
	default:
	case 10:
		goto k
	}
	d = d + 8
	goto i
g:
	g = 0
	goto b
h:
	n = *(*int32)(unsafe.Add(b, uint32(c+4)))
	g = n
	goto b
c:
	e = l0
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	i = *(*int32)(unsafe.Add(b, uint32(e)))
	if i == 0 {
		goto a
	}
	if i != 40 {
		goto m
	}
	if g == 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(b, uint32(e+4)))
	k = 0
	if base.B2i32(j == k)|base.B2i32(h == k) != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	f = m.T0[g].(func(*base.Module, int32) int32)(m, l1)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto d
	}
	if f == 0 {
		goto e
	}
	m.StepsLeft = a - 1
	r = m.T0[j].(func(*base.Module, int32, int32, int32) int32)(m, f, l2, l3)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto d
	}
	if r == 0 {
		goto e
	}
	m.StepsLeft = a
	return f
j:
	h = 0
	goto c
k:
	p = *(*int32)(unsafe.Add(b, uint32(d+4)))
	h = p
	goto c
a:
	m.StepsLeft = a
	return 0
m:
	e = e + 8
	goto l
e:
	m.StepsLeft = a - 1
	m.T0[h].(func(*base.Module, int32))(m, f)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t == 0 {
		m.StepsLeft = a
		return 0
	}
d:
	m.StepsLeft = a
	return 0
}
func Fn10809(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var D, c, o, E, p, q, f, r, F, s, t, g, u, h, v, G int32
	var w, x, i, y, j, z, H, A, B, k, d, I, J, K, L, N int32
	var O, l, n, P, C, Q, R, S, e int32
	D = m.G0
	c = D - 16
	m.G0 = c
	o = *(*int32)(unsafe.Add(b, uint32(l0)))
	if o == 0 {
		goto h
	}
	E = *(*int32)(unsafe.Add(b, uint32(o)+4))
	p = E
i:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(b, uint32(l1)))
	if q == 0 {
		goto c
	}
	f = l1
	r = q
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	F = Fn18578(m, 8535465, r)
	b = m.M
	a = m.StepsLeft
	if F == 0 {
		goto k
	}
	s = f + 20
	t = *(*int32)(unsafe.Add(b, uint32(s)))
	if t != 0 {
		f = s
		r = t
		goto j
	}
c:
	g = 0
l:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto d
	}
	u = *(*int32)(unsafe.Add(b, uint32(l1)))
	if u == 0 {
		goto d
	}
	h = l1
	v = u
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	G = Fn18578(m, 8498048, v)
	b = m.M
	a = m.StepsLeft
	if G == 0 {
		goto n
	}
	w = h + 20
	x = *(*int32)(unsafe.Add(b, uint32(w)))
	if x != 0 {
		h = w
		v = x
		goto m
	}
d:
	i = 0
o:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto e
	}
	y = *(*int32)(unsafe.Add(b, uint32(l1)))
	if y == 0 {
		goto e
	}
	j = l1
	z = y
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	H = Fn18578(m, 8474649, z)
	b = m.M
	a = m.StepsLeft
	if H == 0 {
		goto q
	}
	A = j + 20
	B = *(*int32)(unsafe.Add(b, uint32(A)))
	if B != 0 {
		j = A
		z = B
		goto p
	}
e:
	k = 0
r:
	if g == 0 {
		goto f
	}
	d = 0
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = d
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = d
	m.StepsLeft = a - 1
	I = Fn6738(m, g, c+12)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I == 0 {
		e = d
		goto b
	}
	if i != 0 {
		goto s
	}
t:
	N = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	m.StepsLeft = a - 1
	Fn8529(m, N)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	l = 0
	*(*int32)(unsafe.Add(b, uint32(l0)+12)) = l
	n = *(*int32)(unsafe.Add(b, uint32(c)+12))
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = base.B2i32(n != l)
	if n == l {
		goto f
	}
	P = *(*int32)(unsafe.Add(b, uint32(c)+8))
	m.StepsLeft = a - 1
	C = Fn8554(m, p, n, P)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+12)) = C
	if C == 0 {
		e = d
		goto b
	}
f:
	if k == 0 {
		goto g
	}
	m.StepsLeft = a - 1
	R = Fn6704(m, k, l0+4)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R != 0 {
		goto g
	}
	e = 0
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return e
h:
	p = 0
	goto i
k:
	g = f
	goto l
n:
	i = h
	goto o
q:
	k = j
	goto r
a:
	m.StepsLeft = a
	return 0
s:
	m.StepsLeft = a - 1
	K = Fn6738(m, i, c+8)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K == 0 {
		e = d
		goto b
	}
	goto t
g:
	e = 1
	goto b
}
func Fn11193(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, p, c, q, i, e, r, s, t, u, j, v, f, w, k, l int32
	var n, d, x, y, o, z, A, B, C, g int32
	h = 0
	p = m.G0
	c = p - 16
	m.G0 = c
	q = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = q
	i = c + 12
	m.StepsLeft = a - 1
	e = Fn7410(m, i, l1, 1)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if e == 0 {
		g = h
		goto b
	}
	s = *(*int32)(unsafe.Add(b, uint32(e)))
	if s != 116 {
		goto e
	}
	m.StepsLeft = a - 1
	f = Fn8230(m, e)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if f == 0 {
		d = 0
		goto c
	}
	k = 0
	l = *(*int32)(unsafe.Add(b, uint32(f)+80))
	*(*int32)(unsafe.Add(b, uint32(f)+80)) = l + 1
	if k < l {
		goto f
	}
	n = k
g:
	d = n
c:
	m.StepsLeft = a - 1
	Fn8226(m, e)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if d == 0 {
		g = h
		goto b
	}
	y = *(*int32)(unsafe.Add(b, uint32(c)+12))
	o = 8
	m.StepsLeft = a - 1
	Fn7186(m, d+o, i, c+o, c+4)
	b = m.M
	a = m.StepsLeft
	z = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if z == 0 {
		goto d
	}
	A = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if A == 0 {
		goto d
	}
	B = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if B != 0 {
		goto h
	}
d:
	m.StepsLeft = a - 1
	Fn7301(m, d)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	g = h
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return g
a:
	m.StepsLeft = a
	return 0
e:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8435406)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	j = 0
	m.StepsLeft = a - 1
	Fn11734(m, 6, 129, j, j)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	d = 0
	goto c
f:
	n = f
	goto g
h:
	*(*int32)(unsafe.Add(b, uint32(l0))) = y
	g = d
	goto b
}
func Fn11456(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, c, l, n, o, p, q, r, s, t, u, g, f, e, h, v int32
	var w, i, x, y, j, z, A, B, C, D, E, F int32
	var G, d int64
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	c = Fn11737(m, 40, 8993003, 0)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if c != 0 {
		goto c
	}
d:
	m.StepsLeft = b
	return 0
a:
	m.StepsLeft = b
	return 0
c:
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	n = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	m.StepsLeft = b - 1
	p = Fn8883(m, n, o, c+24, c+28)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p == 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	m.StepsLeft = b - 1
	t = Fn8883(m, r, s, c+16, c+20)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t == 0 {
		goto b
	}
	g = 4
	f = c + g
	e = l0 + g
	h = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if h != 0 {
		goto e
	}
	i = 0
f:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = i
	x = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = x
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(f))) = y
	j = 1
g:
	if j != 0 {
		G = *(*int64)(unsafe.Add(a, uint32(l0)+32))
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = G
		m.StepsLeft = b
		return c
	}
b:
	m.StepsLeft = b - 1
	Fn8876(m, c+4)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	Fn11740(m, A, 8993003, 0)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+16))
	D = *(*int32)(unsafe.Add(a, uint32(c)+20))
	m.StepsLeft = b - 1
	Fn11742(m, C, D, 8993003, 0)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(c))) = d
	m.StepsLeft = b - 1
	Fn11740(m, c, 8993003, 0)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto d
e:
	m.StepsLeft = b - 1
	v = Fn8434(m, h)
	a = m.M
	b = m.StepsLeft
	if v != 0 {
		w = *(*int32)(unsafe.Add(a, uint32(e)+4))
		i = w
		goto f
	}
	j = 0
	goto g
}
func Fn11571(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aD, g, e, o, p, q, aE, aF, r, K, aG, s, c, aH, L, N int32
	var O, P, Q, R, S, T, U, V, W, X, t, u, Y, h, v, Z int32
	var aa, ab, ac, w, x, y, aI, aJ, aK, i, ad, ae, aL, aM, j, af int32
	var ag, ah, ai, aj, k, aN, aO, z, f, A, ak, aP, B, d, aQ, al int32
	var am, an, ao, ap, aq, ar, as, at, au, av, aw, C, D, ax, l, E int32
	var ay, az, aA, aB, F, G, H, aR, aS, aT, n, I, aC, J, aU, aV int32
	aD = m.G0
	g = aD - 16
	m.G0 = g
	if 1073741824 <= uint32(l3) {
		goto c
	}
	ai = l1
	aj = l2
	k = l3
d:
	if k != 0 {
		goto e
	}
f:
	m.G0 = g + 16
	m.StepsLeft = b
	return 1
c:
	e = l0 + 32
	o = l1
	p = l2
	q = l3
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	aE = Fn8569(m, l0)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = aE
	r = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	K = g + 12
	aG = m.G0
	s = 16
	c = aG - s
	m.G0 = c
	aH = *(*int32)(unsafe.Add(a, uint32(K)))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(e)+7)))
	*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(L)
	N = int32(*(*uint8)(unsafe.Add(a, uint32(e)+6)))
	*(*uint8)(unsafe.Add(a, uint32(c)+14)) = uint8(N)
	O = int32(*(*uint8)(unsafe.Add(a, uint32(e)+5)))
	*(*uint8)(unsafe.Add(a, uint32(c)+13)) = uint8(O)
	P = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(P)
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(e)+3)))
	*(*uint8)(unsafe.Add(a, uint32(c)+11)) = uint8(Q)
	R = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	*(*uint8)(unsafe.Add(a, uint32(c)+10)) = uint8(R)
	S = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	*(*uint8)(unsafe.Add(a, uint32(c)+9)) = uint8(S)
	T = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(T)
	U = 8
	V = 24
	W = P | O<<(uint(U)%32) | N<<(uint(s)%32) | L<<(uint(V)%32)
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = W
	X = T | S<<(uint(U)%32) | R<<(uint(s)%32) | Q<<(uint(V)%32)
	*(*int32)(unsafe.Add(a, uint32(c))) = X
	t = p
	u = o
	Y = 1073741824
	h = aH & 7
	v = 0
	Z = W
	aa = X
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if h == 0 {
		goto i
	}
	w = v
	x = Z
	y = aa
j:
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(c+8+h))))
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	aK = aI ^ aJ
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(aK)
	i = 1
	ad = (h + i) & 7
	ae = Y - i
	if ae != 0 {
		t = t + i
		u = u + i
		Y = ae
		h = ad
		v = w
		Z = x
		aa = y
		goto h
	}
	if w == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(e))) = y
k:
	*(*int32)(unsafe.Add(a, uint32(K))) = ad
	m.G0 = c + 16
	aL = *(*int32)(unsafe.Add(a, uint32(g)+12))
	m.StepsLeft = b - 1
	Fn8570(m, l0, aL)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	j = 1073741824
	af = o + j
	ag = p + j
	ah = q - j
	if q < j {
		o = af
		p = ag
		q = ah
		goto g
	}
	ai = af
	aj = ag
	k = ah
	goto d
a:
	m.StepsLeft = b
	return 0
i:
	m.StepsLeft = b - 1
	Fn9272(m, c, r, r+128, r+256)
	a = m.M
	b = m.StepsLeft
	ab = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ac
	w = v + 1
	x = ab
	y = ac
	goto j
e:
	m.StepsLeft = b - 1
	aN = Fn8569(m, l0)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = aN
	z = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	f = l0 + 32
	A = 8
	ak = g + A
	aP = m.G0
	B = 16
	d = aP - B
	m.G0 = d
	aQ = *(*int32)(unsafe.Add(a, uint32(ak)))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(f)+7)))
	*(*uint8)(unsafe.Add(a, uint32(d)+15)) = uint8(al)
	am = int32(*(*uint8)(unsafe.Add(a, uint32(f)+6)))
	*(*uint8)(unsafe.Add(a, uint32(d)+14)) = uint8(am)
	an = int32(*(*uint8)(unsafe.Add(a, uint32(f)+5)))
	*(*uint8)(unsafe.Add(a, uint32(d)+13)) = uint8(an)
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	*(*uint8)(unsafe.Add(a, uint32(d)+12)) = uint8(ao)
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(f)+3)))
	*(*uint8)(unsafe.Add(a, uint32(d)+11)) = uint8(ap)
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	*(*uint8)(unsafe.Add(a, uint32(d)+10)) = uint8(aq)
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	*(*uint8)(unsafe.Add(a, uint32(d)+9)) = uint8(ar)
	as = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(as)
	at = 24
	au = ao | an<<(uint(A)%32) | am<<(uint(B)%32) | al<<(uint(at)%32)
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = au
	av = as | ar<<(uint(A)%32) | aq<<(uint(B)%32) | ap<<(uint(at)%32)
	*(*int32)(unsafe.Add(a, uint32(d))) = av
	aw = aQ & 7
	if k == 0 {
		J = aw
		goto b
	}
	C = aj
	D = ai
	ax = k
	l = aw
	E = 0
	ay = au
	az = av
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l == 0 {
		goto m
	}
	F = E
	G = ay
	H = az
n:
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(d+8+l))))
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	aT = aR ^ aS
	*(*uint8)(unsafe.Add(a, uint32(D))) = uint8(aT)
	n = 1
	I = (l + n) & 7
	aC = ax - n
	if aC != 0 {
		C = C + n
		D = D + n
		ax = aC
		l = I
		E = F
		ay = G
		az = H
		goto l
	}
	if F == 0 {
		J = I
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(f))) = H
	J = I
b:
	*(*int32)(unsafe.Add(a, uint32(ak))) = J
	m.G0 = d + 16
	aU = *(*int32)(unsafe.Add(a, uint32(g)+8))
	m.StepsLeft = b - 1
	Fn8570(m, l0, aU)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	goto f
m:
	m.StepsLeft = b - 1
	Fn9272(m, d, z, z+128, z+256)
	a = m.M
	b = m.StepsLeft
	aA = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aB
	F = E + 1
	G = aA
	H = aB
	goto n
}
func Fn11603(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, n, c, e, o, f, p, q, i, r, s, j, t, g, k, u int32
	var v, w, x, y, z, l, d, A int32
	h = 0
	n = m.G0
	c = n - 32
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+28)) = h
	if l1 == h {
		d = h
		goto b
	}
	m.StepsLeft = a - 1
	e = Fn8563(m, l0)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if 17 <= uint32(e) {
		goto d
	}
	f = -1
	m.StepsLeft = a - 1
	p = Fn6686(m, l1, c+28, c, e)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p != e {
		d = f
		goto b
	}
	i = *(*int32)(unsafe.Add(b, uint32(c)+28))
	if i == 58 {
		g = 128
		goto c
	}
	if i != 160 {
		goto e
	}
	g = 40
c:
	if e != 0 {
		goto f
	}
g:
	m.StepsLeft = a - 1
	w = Fn8536(m, l0, 3, g, 0)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w <= 0 {
		d = f
		goto b
	}
	m.StepsLeft = a - 1
	y = Fn8549(m, l0, int32(uint32(g)>>3))
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y <= 0 {
		goto h
	}
	l = e
i:
	d = l
b:
	m.G0 = c + 32
	m.StepsLeft = a
	return d
d:
	m.StepsLeft = a - 1
	Fn6638(m, 8904866)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.StepsLeft = a
	return 0
e:
	if i == 120 {
		g = 64
		goto c
	}
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8614663)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	j = 0
	m.StepsLeft = a - 1
	Fn11734(m, 6, 108, j, j)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	d = f
	goto b
f:
	k = 0
	m.StepsLeft = a - 1
	u = Fn8537(m, l0, k, k, c, -1)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u == 0 {
		d = f
		goto b
	}
	goto g
h:
	l = -1
	goto i
}
func Fn11719(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, p, f, c, h, q, i, r, g, j, d, k, s, t, l, n int32
	var u, v, o int32
	m.StepsLeft = b - 1
	e = Fn11720(m)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if e != 0 {
		goto b
	}
c:
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
b:
	f = -64
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c = f + e
	h = c + 384
	q = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if q&1 != 0 {
		goto e
	}
	g = 0
	*(*int32)(unsafe.Add(a, uint32(c+256))) = g
	*(*int32)(unsafe.Add(a, uint32(c+320))) = g
	j = g
f:
	*(*int32)(unsafe.Add(a, uint32(h))) = j
g:
	*(*int32)(unsafe.Add(a, uint32(c+512))) = -1
	d = 0
	*(*int32)(unsafe.Add(a, uint32(c+192))) = d
	*(*int32)(unsafe.Add(a, uint32(c - -64))) = d
	*(*int32)(unsafe.Add(a, uint32(c+128))) = d
	k = c + 448
	s = *(*int32)(unsafe.Add(a, uint32(k)))
	m.StepsLeft = b - 1
	Fn11740(m, s, 8993003, d)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	l = 0
	*(*int32)(unsafe.Add(a, uint32(k))) = l
	n = c + 576
	u = *(*int32)(unsafe.Add(a, uint32(n)))
	m.StepsLeft = b - 1
	Fn11740(m, u, 8993003, l)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = 0
	o = f + 4
	if o != 0 {
		f = o
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(e)+576)) = 0
	goto c
e:
	i = *(*int32)(unsafe.Add(a, uint32(c+256)))
	if i == 0 {
		goto g
	}
	r = 0
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(r)
	j = 1
	goto f
}
func Fn11836(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, l, d, c, n, o, p, h, q, r, s, t, u, v, i, w int32
	var g, x, y, z, A, B, j, k, C, D, f int32
	e = 0
	l = m.G0
	d = l - 16
	m.G0 = d
	if l3 == e {
		f = e
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l3)))
	n = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = n
	o = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(d))) = o
	p = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = p
	h = *(*int32)(unsafe.Add(a, uint32(c)+4))
	q = *(*int32)(unsafe.Add(a, uint32(h)+16))
	r = *(*int32)(unsafe.Add(a, uint32(q)+16))
	m.StepsLeft = b - 1
	s = m.T0[r].(func(*base.Module, int32, int32, int32, int32) int32)(m, 11, c, h, d)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	if s <= 0 {
		f = e
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	v = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	i = Fn6579(m, u, 0, v)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	if i < 0 {
		f = e
		goto a
	}
	m.StepsLeft = b - 1
	g = Fn11736(m, i, 8993003, 0)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = g
	if g == 0 {
		f = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	A = Fn6579(m, y, d+12, z)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+16))
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	if k == 0 {
		f = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = k
	C = *(*int32)(unsafe.Add(a, uint32(c)+20))
	D = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = C + (A - D)
	f = 1
a:
	m.G0 = d + 16
	m.StepsLeft = b
	return f
b:
	m.StepsLeft = b
	return 0
}
func Fn12219(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, d, k, e, f, l, g, n, o, p, q, r, h, i, s, j int32
	var t int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	m.StepsLeft = b - 1
	d = Fn18597(m, c<<1)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = d
	if d == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if k != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	f = Fn18597(m, c)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = f
	if f == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+152)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+144)) = 0
	l = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	g = 8
	n = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	m.StepsLeft = b - 1
	o = Fn12207(m, l0+112, l, g, 31, g, n)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	if o != 0 {
		goto e
	}
	h = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = h
	i = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = i
	s = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if s == h {
		goto f
	}
g:
	m.StepsLeft = b
	return 0
a:
	m.StepsLeft = b - 1
	Fn12217(m, l0, -4, 8395119)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	m.StepsLeft = b
	return -1
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = c
	e = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = e
	m.StepsLeft = b
	return e
d:
	m.StepsLeft = b - 1
	Fn18598(m, d)
	a = m.M
	b = m.StepsLeft
	goto a
b:
	m.StepsLeft = b
	return 0
e:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	m.StepsLeft = b - 1
	Fn18598(m, q)
	a = m.M
	b = m.StepsLeft
	r = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	m.StepsLeft = b - 1
	Fn18598(m, r)
	a = m.M
	b = m.StepsLeft
	goto a
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+128)) = i
	j = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = j
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = j
	goto g
}
func Fn12329(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, o, d, p, c, q, r, j, s, t, k, u, v, w, e, f int32
	var x, l, y, g, z, A, B, h, C, D, n int32
	i = 0
	o = m.G0
	d = o - 16
	m.G0 = d
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	c = Fn12289(m, p, i, i)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	if j != 0 {
		goto c
	}
d:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if k == 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if u == l1^1 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = v + w
	f = k
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if f == 0 {
		goto b
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if x == 0 {
		goto f
	}
	y = *(*int32)(unsafe.Add(a, _consts[104]))
	m.StepsLeft = b - 1
	g = Fn12297(m, c, y)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = A
	m.StepsLeft = b - 1
	Fn12292(m, d+12)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = g
	h = g
g:
	C = *(*int32)(unsafe.Add(a, uint32(h)+4))
	m.StepsLeft = b - 1
	D = Fn12299(m, h, C)
	a = m.M
	b = m.StepsLeft
	n = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if D != 0 {
		goto h
	}
i:
	m.G0 = d + 16
	m.StepsLeft = b
	return n
a:
	m.StepsLeft = b
	return 0
c:
	s = *(*int32)(unsafe.Add(a, uint32(c)+8))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	base.MemoryCopy(m, s, t, j)
	goto d
b:
	h = c
	goto g
f:
	l = 1
	e = e + l
	f = f - l
	goto e
h:
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = 0
	goto i
}
func Fn12341(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, e, d, C, o, f, g, h, p, q, r, i, s, j, t, u int32
	var D, E, v, F, c, G, H, k, l, w, x, y, n, z, A, I int32
	var J, K int32
	B = *(*int32)(unsafe.Add(a, _consts[4]))
	e = *(*int32)(unsafe.Add(a, uint32(B)+92))
	if e != l1 {
		goto d
	}
e:
	t = l0 - 16
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	if u == 0 {
		goto f
	}
	c = u
g:
	*(*int32)(unsafe.Add(a, uint32(l4))) = c
	G = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if G&64 != 0 {
		goto h
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = H + 1
	*(*int32)(unsafe.Add(a, uint32(l4)+8)) = 262
	m.StepsLeft = b
	return l4
a:
	if d != 5 {
		goto b
	}
	k = l1 + 16
	l = 8682460
	w = 5
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if x == y {
		goto j
	}
	A = x - y
k:
	if A != 0 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0-12)))
	*(*int32)(unsafe.Add(a, uint32(l4)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l4))) = I
	m.StepsLeft = b
	return l4
d:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	C = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if d != C {
		goto a
	}
	o = 16
	f = 0
	if d == f {
		j = f
		goto c
	}
	g = l1 + o
	h = e + o
	p = d
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if q == r {
		goto m
	}
	j = q - r
c:
	if j != 0 {
		goto a
	}
	goto e
m:
	i = 1
	s = p - i
	if s != 0 {
		g = g + i
		h = h + i
		p = s
		goto l
	}
	j = f
	goto c
f:
	D = *(*int32)(unsafe.Add(a, uint32(l0-8)))
	E = *(*int32)(unsafe.Add(a, uint32(l0-12)))
	m.StepsLeft = b - 1
	v = Fn12307(m, D, E)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F == 0 {
		*(*int32)(unsafe.Add(a, uint32(t))) = v
		c = v
		goto g
	}
n:
	m.StepsLeft = b
	return 0
h:
	*(*int32)(unsafe.Add(a, uint32(l4)+8)) = 6
	m.StepsLeft = b
	return l4
b:
	m.StepsLeft = b - 1
	J = Fn4434(m, l0, l1, l2, l3, l4)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto n
	}
	m.StepsLeft = b
	return J
j:
	n = 1
	z = w - n
	if z != 0 {
		k = k + n
		l = l + n
		w = z
		goto i
	}
	A = 0
	goto k
}
func Fn12673(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, e, h, i, j, f, k, l, n, g, o, p, c, q, r, s int32
	var t, u, v, w, x, y, z int32
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if d != 0 {
		goto d
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+128)))
	if t != 1 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	w = *(*int32)(unsafe.Add(a, uint32(v)+4))
	m.StepsLeft = b - 1
	Fn12620(m, u, w, 16)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
c:
	m.StepsLeft = b
	return l2
b:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	m.StepsLeft = b - 1
	Fn12620(m, y, l1, 47)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 8186
	m.StepsLeft = b
	return l1
d:
	if d != 62 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 8144
	e = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	h = *(*int32)(unsafe.Add(a, uint32(e)+44))
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = h | 2
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if i&16 == 0 {
		goto e
	}
f:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(f)+44)))
	if k&1 != 0 {
		goto g
	}
	g = f
h:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	c = m.T0[p].(func(*base.Module, int32, int32, int32) int32)(m, l0, g, o)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = c
	if c == 0 {
		goto i
	}
	base.MemoryFill(m, c, int32(0), int32(48))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = s
	m.StepsLeft = b
	return l1 + 1
e:
	m.StepsLeft = b - 1
	Fn12735(m, l0)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		goto f
	}
a:
	m.StepsLeft = b
	return 0
g:
	m.StepsLeft = b - 1
	Fn12736(m, l0)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	g = n
	goto h
i:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if r != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 1
	goto c
}
func Fn12843(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, r, D, c, E, F, s, G, t, h, u, i, j, v, H, w int32
	var e, k, I, l, J, K, n, o, x, y, L, f, N, g, O, P int32
	var Q, z, p, R, q, A, S, B, T, U, V, W, C int32
	d = 0
	if l0 == d {
		c = d
		goto c
	}
	r = *(*int32)(unsafe.Add(b, uint32(l0)))
	if r == 0 {
		c = d
		goto c
	}
	D = *(*int32)(unsafe.Add(b, uint32(r)))
	c = D
c:
	if c == 0 {
		goto f
	}
	F = *(*int32)(unsafe.Add(b, _consts[105]))
	s = *(*int32)(unsafe.Add(b, uint32(c)+36))
	if s == 0 {
		goto g
	}
	m.StepsLeft = a - 1
	G = Fn12416(m, s, F)
	b = m.M
	a = m.StepsLeft
	t = G
h:
	if t != 0 {
		goto i
	}
	k = d
j:
	I = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	l = Fn12841(m, l0, c, I, k)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if l != 0 {
		goto k
	}
	C = -1
l:
	m.StepsLeft = a
	return C
f:
	m.StepsLeft = a - 1
	Fn12438(m, 11, 1)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E == 0 {
		m.StepsLeft = a
		return -1
	}
a:
	m.StepsLeft = a
	return 0
g:
	t = 0
	goto h
i:
	h = *(*int32)(unsafe.Add(b, uint32(c)+8))
	u = 8648804
	if h == u {
		goto m
	}
	if h == 0 {
		goto n
	}
	i = h
	j = u
o:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	v = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	H = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if v != H {
		goto p
	}
	w = 1
	if v != 0 {
		i = i + w
		j = j + w
		goto o
	}
	e = 1
b:
	k = base.B2i32(e != 0)
	goto j
m:
	e = 1
	goto b
n:
	e = 0
	goto b
p:
	e = 0
	goto b
k:
	if k == 0 {
		q = c
		goto d
	}
	K = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(b, uint32(K)+12))
	o = 0
	x = *(*int32)(unsafe.Add(b, uint32(n)+60))
	if x == o {
		f = o
		goto e
	}
	m.StepsLeft = a - 1
	y = Fn4610(m, x, base.I32_rotl(c, int32(29)))
	b = m.M
	a = m.StepsLeft
	if y == 0 {
		f = o
		goto e
	}
	L = *(*int32)(unsafe.Add(b, uint32(y)))
	f = L
e:
	if f == 0 {
		goto q
	}
	z = f
r:
	p = z
s:
	if p != 0 {
		q = p
		goto d
	}
	m.StepsLeft = a - 1
	Fn5431(m, l)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	m.StepsLeft = a
	return -1
d:
	A = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	S = *(*int32)(unsafe.Add(b, uint32(A)+8))
	B = S + 1
	if B != 0 {
		goto t
	}
u:
	m.StepsLeft = a - 1
	Fn13536(m, q)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	V = Fn13103(m, U, l, q, 0)
	b = m.M
	a = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	C = V - 1
	goto l
q:
	N = *(*int32)(unsafe.Add(b, uint32(c)+32))
	m.StepsLeft = a - 1
	g = Fn5453(m, N)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if g == 0 {
		p = 0
		goto s
	}
	*(*int32)(unsafe.Add(b, uint32(g)+20)) = c
	m.StepsLeft = a - 1
	Fn12436(m, n, c)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn12434(m, n, c, g)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	z = g
	goto r
t:
	*(*int32)(unsafe.Add(b, uint32(A)+8)) = B
	goto u
}
func Fn12845(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, i, p, c, q, e, r, s, t, u, v, w, x, j, y, f int32
	var k, z, g, A, h, B, l, C, n, D, E, F, G, H, I, o int32
	var J int32
	d = 0
	if l0 == d {
		c = d
		goto b
	}
	i = *(*int32)(unsafe.Add(b, uint32(l0)))
	if i == 0 {
		c = d
		goto b
	}
	p = *(*int32)(unsafe.Add(b, uint32(i)))
	c = p
b:
	if c == 0 {
		goto e
	}
	e = *(*int32)(unsafe.Add(b, uint32(c)+20))
	if e == 0 {
		goto f
	}
	r = *(*int32)(unsafe.Add(b, uint32(e)+4))
	switch r - 9 {
	case 0, 4:
		goto g
	default:
		f = e
		k = d
	case 2:
		goto h
	}
i:
	z = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	g = Fn12840(m, l0, f, z)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if g == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	B = *(*int32)(unsafe.Add(b, uint32(h)+8))
	l = B + 1
	if l != 0 {
		goto j
	}
	n = h
k:
	D = *(*int32)(unsafe.Add(b, uint32(c)+20))
	m.StepsLeft = a - 1
	E = Fn13103(m, n, g, D, c)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E == 0 {
		goto l
	}
	m.StepsLeft = a - 1
	Fn5470(m, c)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	o = 0
m:
	if k != 0 {
		goto n
	}
d:
	m.StepsLeft = a
	return o
e:
	m.StepsLeft = a - 1
	Fn12438(m, 11, 1)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q == 0 {
		m.StepsLeft = a
		return -1
	}
a:
	m.StepsLeft = a
	return 0
f:
	m.StepsLeft = a
	return 0
c:
	o = -1
	goto m
o:
	m.StepsLeft = a - 1
	Fn12438(m, 11, 1)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	m.StepsLeft = a
	return -1
h:
	t = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	u = *(*int32)(unsafe.Add(b, uint32(t)+12))
	m.StepsLeft = a - 1
	v = Fn12405(m, u+8)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(b, uint32(e)+32))
	m.StepsLeft = a - 1
	j = Fn5450(m, x, v, 8406003, 0)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if j == 0 {
		goto o
	}
	f = j
	k = 1
	goto i
g:
	m.StepsLeft = a - 1
	Fn12438(m, 13, 1)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	m.StepsLeft = a
	return -1
j:
	*(*int32)(unsafe.Add(b, uint32(h)+8)) = l
	C = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	n = C
	goto k
l:
	m.StepsLeft = a - 1
	Fn5431(m, g)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto c
n:
	m.StepsLeft = a - 1
	Fn5431(m, f)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn12919(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, w, c, x, y, l, e, n, z, A, B, C, D, o, E, F int32
	var j, f, G, H, I, p, J, K, g, k, q, r, L, N, i, O int32
	var h, s, P, Q, R, t, u, S, T, U, V, W, X, v int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	w = *(*int32)(unsafe.Add(a, uint32(d)+4))
	m.StepsLeft = b - 1
	c = Fn12927(m, w)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)+4))
	e = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if e != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = c
e:
	A = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = c
	B = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(c))) = 9
	C = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	D = *(*int32)(unsafe.Add(a, uint32(C)+4))
	m.StepsLeft = b - 1
	o = Fn12884(m, l1, c+8, D)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if o == 0 {
		goto f
	}
	v = o
g:
	m.StepsLeft = b
	return v
a:
	m.StepsLeft = b
	return 0
c:
	y = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+160)) = uint8(y)
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = 2
	m.StepsLeft = b
	return 1
d:
	n = *(*int32)(unsafe.Add(a, uint32(e)+40))
	if n != 0 {
		goto h
	}
i:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = e
	z = *(*int32)(unsafe.Add(a, uint32(e)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = z
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = c
	goto e
h:
	*(*int32)(unsafe.Add(a, uint32(n)+44)) = c
	goto i
f:
	F = 11206208
	j = *(*int32)(unsafe.Add(a, uint32(c)+8))
	f = *(*int32)(unsafe.Add(a, uint32(c)+12))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(j+f-1))))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(G)+uint32(_consts[106]))))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(I)+uint32(_consts[106]))))
	J = *(*int32)(unsafe.Add(a, _consts[107]))
	K = base.I32_rem_u_s(H*(p*p)+f, J)
	g = K<<4 + 11206224
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = 0
	q = *(*int32)(unsafe.Add(a, uint32(g)))
	if q == k {
		i = k
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if f == r {
		goto k
	}
	if uint32(f) < uint32(r) {
		i = k
		goto b
	}
l:
	N = *(*int32)(unsafe.Add(a, uint32(g)+12))
	g = F + N<<4
	goto j
m:
	if i != 0 {
		goto n
	}
	h = 0
o:
	if h == 0 {
		goto p
	}
	R = *(*int32)(unsafe.Add(a, uint32(h)+8))
	t = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = t
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = R
	u = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = c
	S = *(*int32)(unsafe.Add(a, uint32(d)+4))
	m.StepsLeft = b - 1
	T = Fn12952(m, l0, l1, h+20, 8318, S)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T == 0 {
		goto q
	}
	m.StepsLeft = b - 1
	Fn12943(m, l0)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	v = t
	goto g
b:
	goto m
k:
	m.StepsLeft = b - 1
	L = Fn2614(m, q, j, f)
	a = m.M
	b = m.StepsLeft
	if L == 0 {
		goto l
	}
	i = g
	goto b
n:
	O = *(*int32)(unsafe.Add(a, uint32(i)+4))
	h = O
	goto o
p:
	s = 12
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = s
	P = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	Q = 1
	*(*uint8)(unsafe.Add(a, uint32(P)+51)) = uint8(Q)
	m.StepsLeft = b
	return s
q:
	V = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+160)) = uint8(V)
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = 2
	W = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	m.StepsLeft = b
	return W
}
func Fn12967(m *base.Module, l0 int32) int32 {
	var b, c, a int32
	if uint32(l0) <= 8256 {
		goto d
	}
	if uint32(l0) < 8304 {
		goto a
	}
	if uint32(l0) <= 55295 {
		goto e
	}
	if uint32(l0) < 63744 {
		goto a
	}
	if uint32(l0) <= 65533 {
		goto f
	}
	if uint32(l0-65536) < 1048576 {
		goto b
	}
a:
	a = 0
c:
	return a
b:
	return 1
d:
	if uint32(l0) <= 246 {
		goto g
	}
	if l0 == 247 {
		goto a
	}
	if uint32(l0) <= 8191 {
		goto h
	}
	if uint32(l0) < 8204 {
		goto a
	}
	if uint32(l0-8255) < 4294967247 {
		goto b
	}
	goto a
g:
	b = 1
	if l0 == 183 {
		a = b
		goto c
	}
	if base.B2i32(l0 == 215)|base.B2i32(uint32(l0) < 192) != 0 {
		goto a
	}
	a = b
	goto c
h:
	if l0 == 894 {
		goto a
	}
	goto b
e:
	c = 1
	if uint32(l0) < 8592 {
		a = c
		goto c
	}
	if base.B2i32(uint32(l0) < 11264)|base.B2i32(4294967279 <= uint32(l0-12289)) != 0 {
		goto a
	}
	a = c
	goto c
f:
	if uint32(l0-65008) < 4294967264 {
		goto b
	}
	goto a
	goto a
}
func Fn13073(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, f, g, h, i, j, k, l, n, o, p, q, r, s, t int32
	var u, v, w, x, y, z, A, B, C, D, E, F, G, H, I, c int32
	d = -1
	switch l0 - 1 {
	case 0:
		goto f
	case 1:
		goto g
	case 2:
		goto h
	case 3:
		goto i
	default:
	}
b:
	c = l3
d:
	m.StepsLeft = a
	return c
e:
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a
	return -2
i:
	A = *(*int32)(unsafe.Add(b, uint32(l1)+20))
	if A == 0 {
		goto e
	}
	B = *(*int32)(unsafe.Add(b, uint32(l1)+32))
	m.StepsLeft = a - 1
	C = Fn13273(m, l3, l2, B)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C == 0 {
		goto j
	}
	E = *(*int32)(unsafe.Add(b, uint32(l2)+4))
	F = *(*int32)(unsafe.Add(b, uint32(l1)+20))
	G = *(*int32)(unsafe.Add(b, uint32(l1)+24))
	m.StepsLeft = a - 1
	H = Fn13103(m, E, l3, F, G)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H == 0 {
		goto c
	}
	goto b
h:
	u = *(*int32)(unsafe.Add(b, uint32(l1)+32))
	m.StepsLeft = a - 1
	v = Fn13273(m, l3, l2, u)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v == 0 {
		c = d
		goto d
	}
	x = *(*int32)(unsafe.Add(b, uint32(l2)+4))
	m.StepsLeft = a - 1
	y = Fn13103(m, x, l3, l1, 0)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y == 0 {
		goto c
	}
	goto b
g:
	n = *(*int32)(unsafe.Add(b, uint32(l1)+32))
	m.StepsLeft = a - 1
	o = Fn13273(m, l3, l2, n)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o == 0 {
		c = d
		goto d
	}
	q = *(*int32)(unsafe.Add(b, uint32(l2)+4))
	r = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	m.StepsLeft = a - 1
	s = Fn13103(m, q, l3, l1, r)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s == 0 {
		goto c
	}
	goto b
f:
	e = *(*int32)(unsafe.Add(b, uint32(l1)+20))
	if e == 0 {
		goto e
	}
	f = *(*int32)(unsafe.Add(b, uint32(l1)+32))
	m.StepsLeft = a - 1
	g = Fn13273(m, l3, l2, f)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g == 0 {
		c = d
		goto d
	}
	i = *(*int32)(unsafe.Add(b, uint32(l2)+4))
	j = *(*int32)(unsafe.Add(b, uint32(l1)+20))
	m.StepsLeft = a - 1
	k = Fn13103(m, i, l3, j, l1)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k != 0 {
		goto b
	}
	goto c
a:
	m.StepsLeft = a
	return 0
j:
	m.StepsLeft = a
	return -1
}
func Fn13153(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, i, o, d, p, j, k, h, c, e, q, l, r, s, t, u int32
	var f, v, n int32
	g = 0
	if l0 == g {
		d = g
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	if i == 0 {
		d = g
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(i)))
	d = o
a:
	if d == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)+4))
	k = 0
	if base.B2i32(18 < uint32(j))|base.B2i32(int32(1)<<(uint(j)%32)&262150 == k) == k {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
e:
	m.StepsLeft = b
	return 0
c:
	m.StepsLeft = b - 1
	Fn12438(m, 11, 1)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p == 0 {
		m.StepsLeft = b
		return -1
	}
f:
	m.StepsLeft = b
	return 0
d:
	h = *(*int32)(unsafe.Add(a, uint32(d)+8))
	m.StepsLeft = b - 1
	c = Fn18585(m, h)
	a = m.M
	b = m.StepsLeft
	if 2 <= uint32(c) {
		goto g
	}
	if c == 0 {
		goto h
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	u = *(*int32)(unsafe.Add(a, uint32(t<<2)+uint32(_consts[45])))
	f = u
b:
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	v = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if v&64 != 0 {
		goto i
	}
	n = 262
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n
	goto e
g:
	m.StepsLeft = b - 1
	e = Fn5017(m, c, 1, 24)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	l = e + 16
	if c != 0 {
		goto k
	}
l:
	r = 0
	*(*uint8)(unsafe.Add(a, uint32(c+l))) = uint8(r)
	f = e
	goto b
k:
	base.MemoryCopy(m, l, h, c)
	goto l
h:
	s = *(*int32)(unsafe.Add(a, _consts[108]))
	f = s
	goto b
i:
	n = 6
	goto j
}
func Fn13279(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, k, c, l, n, o, p, e, q, r, s, t, u, v, i, d int32
	var h, j, w, f, x, y, z, A, B, C int32
	_ = x
	g = 0
	k = m.G0
	c = k - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = g
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 24
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 16
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 28
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c + 20
	m.StepsLeft = b - 1
	n = Fn710(m, l, 8469403, c)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n == -1 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	e = Fn5437(m, p)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if e == 0 {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if s != 0 {
		goto f
	}
g:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = i - 16
	h = 0
	if d == h {
		f = h
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if j == 0 {
		f = h
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(j)))
	f = w
c:
	if f == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	x = Fn6193(m, d)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	z = Fn6194(m, d)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 0
d:
	*(*int32)(unsafe.Add(a, uint32(i-12))) = 0
	m.StepsLeft = b - 1
	Fn6221(m, d, e)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn6219(m, d, e, d)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
e:
	m.StepsLeft = b - 1
	Fn12438(m, 11, 1)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto b
f:
	t = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.StepsLeft = b - 1
	u = Fn5058(m, t)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+60)) = u
	goto g
}
func Fn13284(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, j, c, k, p, x, f, q, r, s, t, y, z, u, v, A int32
	var B, l, g, n, d, C, D, E, F, h, G, o, H, w, e int32
	_ = y
	i = 0
	if l2 == i {
		goto e
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = j - 16
	k = 0
	if c == k {
		f = k
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	if p == 0 {
		f = k
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(p)))
	f = x
c:
	if f == 0 {
		goto f
	}
	q = j - 12
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	s = *(*int32)(unsafe.Add(a, uint32(r)+8))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(r)+24)))
	m.StepsLeft = b - 1
	y = Fn6193(m, c)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(q)))
	v = *(*int32)(unsafe.Add(a, uint32(u)+4))
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = 0
	m.StepsLeft = b - 1
	A = Fn6194(m, c)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A == 0 {
		l = t
		g = s
		n = v
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 0
	l = t
	g = s
	n = v
d:
	d = j - 12
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
	m.StepsLeft = b - 1
	Fn6221(m, c, l2)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = n
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*uint8)(unsafe.Add(a, uint32(E)+24)) = uint8(l)
	m.StepsLeft = b - 1
	Fn6219(m, c, l2, c)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	h = 3
	if g == 0 {
		e = h
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = g
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	if o == 0 {
		e = h
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(o)+8))
	w = H + 1
	if w == 0 {
		e = h
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = w
	e = h
b:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = e
	m.StepsLeft = b
	return
e:
	e = 2
	goto b
f:
	l = 1
	g = i
	n = i
	goto d
a:
	m.StepsLeft = b
	return
}
func Fn13328(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, c, q, e, g, f, h, r, d, s, i, t, u, v, j, k int32
	var w, x, y, z, A, l, B, n, C, o, D, E, F, G, H int32
	p = m.G0
	c = p - 16
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if q == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l2-16)))
	g = *(*int32)(unsafe.Add(a, uint32(e)))
	f = 0
	if g == f {
		d = f
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if h == 0 {
		d = f
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	d = r
d:
	if d == 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if s == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	i = l1 + 16
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = *(*int32)(unsafe.Add(a, uint32(e)+36))
	u = *(*int32)(unsafe.Add(a, uint32(t)+16))
	m.StepsLeft = b - 1
	m.T0[u].(func(*base.Module, int32, int32))(m, e, c)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if j == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	k = Fn5505(m, j, 8719583, 0)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if k != 0 {
		goto e
	}
f:
	z = *(*int32)(unsafe.Add(a, uint32(c)+8))
	A = *(*int32)(unsafe.Add(a, _consts[105]))
	l = *(*int32)(unsafe.Add(a, uint32(z)+36))
	if l == 0 {
		goto g
	}
	m.StepsLeft = b - 1
	B = Fn12416(m, l, A)
	a = m.M
	b = m.StepsLeft
	n = B
h:
	if n == 0 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	o = Fn5505(m, C, 8674312, 0)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if o == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	E = Fn13226(m, o, i)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E == 0 {
		goto c
	}
i:
	G = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = G
	H = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = H
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
e:
	m.StepsLeft = b - 1
	x = Fn13226(m, k, i)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 0 {
		goto i
	}
	goto f
g:
	n = 0
	goto h
}
func Fn13386(m *base.Module, l0 int32) {
	a := m.M
	var f, c, b, g, h, d, i int32
	var e int64
	f = m.G0
	c = f - 16
	m.G0 = c
	b = 10560920
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = b
	g = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(g)
	e = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 4096
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l0 + 96
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if 3 <= uint32(h) {
		*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 3
		*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 8388638
	} else {
	}
	d = 44
	base.MemoryFill(m, l0+d, int32(0), d)
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 4096
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = l0 + 4192
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = b
	i = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if i == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 1
		*(*int32)(unsafe.Add(a, uint32(l0)+48)) = c + 12
	}
	m.G0 = c + 16
	return
}
func Fn13546(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, n, d, o, e, j, k, p, q, c, f, r, s, g, h, l int32
	if l1&524 != 0 {
		goto b
	}
c:
	m.StepsLeft = b
	return
b:
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	n = *(*int32)(unsafe.Add(a, uint32(i)+12))
	m.StepsLeft = b - 1
	d = Fn5014(m, n&-8+24)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	e = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	j = 16
	k = d + j
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = *(*int32)(unsafe.Add(a, uint32(p)+12))
	c = e
	f = 0
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(q) <= uint32(f) {
		goto e
	}
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f+(i+j)))))
	h = 0
	if base.B2i32(l1&8 != e)&base.B2i32(126 < uint32(g))|base.B2i32(base.B2i32(l1&4 == e)|base.B2i32(31 < uint32(g)) == h)|base.B2i32(base.B2i32(l1&512 == e)|base.B2i32(g != 96) == h) == h {
		goto f
	}
	l = c
g:
	c = l
	f = f + 1
	goto d
a:
	m.StepsLeft = b
	return
e:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	r = 0
	*(*uint8)(unsafe.Add(a, uint32(c+k))) = uint8(r)
	m.StepsLeft = b - 1
	Fn4682(m, l0)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	goto c
f:
	*(*uint8)(unsafe.Add(a, uint32(c+k))) = uint8(g)
	l = c + 1
	goto g
}
func Fn13573(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, c, e, w, x, f, g, n, y, h, z, o, p, q, A, i int32
	var r, B, C, s, D, d, E, F, j, G, H, k, t, I, J, u int32
	var K, L, N, O, l int32
	var P int64
	v = m.G0
	c = v - 48
	m.G0 = c
	if l2 != 0 {
		goto f
	}
g:
	f = 0
	g = *(*int32)(unsafe.Add(a, _consts[54]))
	if g == f {
		i = f
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(g)+12))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if y == 1 {
		q = n
		goto c
	}
	m.StepsLeft = b - 1
	h = Fn3224(m, g)
	a = m.M
	b = m.StepsLeft
	z = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	switch z - 1 {
	case 0:
		q = h
		goto c
	case 1:
		goto h
	default:
		i = f
	}
b:
	r = i
i:
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	m.StepsLeft = b - 1
	Fn4507(m, 8608742, c)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4682(m, l0)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	l = 1
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l
	m.G0 = c + 48
	m.StepsLeft = b
	return 0
j:
	s = *(*int32)(unsafe.Add(a, uint32(c)+12))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(s)+6)))
	if D&4 == 0 {
		k = s
		goto e
	}
	m.StepsLeft = b - 1
	d = Fn4999(m)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)+12))
	base.MemoryCopy(m, d, F, int32(156))
	j = *(*int32)(unsafe.Add(a, uint32(d)+8))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if G&64 != 0 {
		k = d
		goto e
	}
	H = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = H + 1
	k = d
e:
	t = 1
	I = *(*int32)(unsafe.Add(a, uint32(c)+24))
	J = *(*int32)(unsafe.Add(a, uint32(c)+20))
	u = 0
	m.StepsLeft = b - 1
	Fn3240(m, k, I, J, c+32, t, l0, u, u)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4682(m, l0)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(c)+40)))
	if N == 0 {
		l = t
		goto d
	}
	P = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(l0))) = P
	O = *(*int32)(unsafe.Add(a, uint32(c)+40))
	l = O
	goto d
f:
	e = 0
	m.StepsLeft = b - 1
	w = Fn772(m, l2, e, 2, e, c+12, e)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w != 0 {
		goto j
	}
	goto g
a:
	m.StepsLeft = b
	return 0
c:
	A = *(*int32)(unsafe.Add(a, uint32(q)+8))
	i = A + 16
	goto b
h:
	o = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if o != 0 {
		goto k
	}
	p = 8578421
l:
	r = p
	goto i
k:
	p = o + 16
	goto l
}
func Fn13930(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, f, t, l, d, n, u, v, g, o, w, h, x, p, i, y int32
	var q, e, r, z, A, j, s, B, k, C int32
	c = 0
	f = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	if f == c {
		h = c
		goto b
	}
	t = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if t == 0 {
		goto d
	}
	l = f
	d = c
	n = 0
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	u = *(*int32)(unsafe.Add(b, uint32(l+d)))
	m.StepsLeft = a - 1
	Fn13604(m, l1, u)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	*(*int32)(unsafe.Add(b, uint32(g+d))) = 0
	o = n + 1
	w = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if uint32(o) < uint32(w) {
		l = g
		d = d + 4
		n = o
		goto e
	}
	h = g
b:
	m.StepsLeft = a - 1
	Fn13604(m, l1, h)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	p = 0
	*(*int32)(unsafe.Add(b, uint32(l0)+16)) = p
	i = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if i == p {
		k = c
		goto c
	}
	y = *(*int32)(unsafe.Add(b, uint32(l0)))
	if y == 0 {
		goto f
	}
	q = 0
	e = 4
	r = i
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	z = *(*int32)(unsafe.Add(b, uint32(e+r)))
	m.StepsLeft = a - 1
	Fn13604(m, l1, z)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	*(*int32)(unsafe.Add(b, uint32(j+e))) = 0
	s = q + 1
	B = *(*int32)(unsafe.Add(b, uint32(l0)))
	if uint32(s) < uint32(B) {
		q = s
		e = e + 8
		r = j
		goto g
	}
	k = j
c:
	m.StepsLeft = a - 1
	Fn13604(m, l1, k)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = 0
	m.StepsLeft = a
	return
d:
	h = f
	goto b
a:
	m.StepsLeft = a
	return
f:
	k = i
	goto c
}
func Fn14135(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var U, e, c, V, f, W, h, j, r, X, Y, s, p, n, Z, aa int32
	var E, t, ab, u, v, ac, F, G, ad, ae, af, w, H, I, ag, ah int32
	var ai, aj, J, K, ak, al, L, k, d, am, g, an, i, l, x, ao int32
	var ap, y, q, o, aq, ar, N, z, as, A, B, at, O, P, au, av int32
	var aw, C, Q, R, ax, ay, S, az, T, aA, aB, D, aC int32
	var aD int64
	U = m.G0
	e = U - 32
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(l3))) = -1
	c = e + 20
	V = m.G0
	f = V - 16
	m.G0 = f
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	W = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	Fn14121(m, l0, W)
	a = m.M
	b = m.StepsLeft
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = h
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(h) < uint32(j) {
		goto n
	}
o:
	m.G0 = f + 16
	ah = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if ah == 3 {
		goto p
	}
q:
	m.G0 = e + 32
	m.StepsLeft = b
	return
n:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if r != 123 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 3
	m.StepsLeft = b - 1
	Y = Fn14123(m, f+12, j)
	a = m.M
	b = m.StepsLeft
	if Y == 0 {
		goto c
	}
a:
	ae = *(*int32)(unsafe.Add(a, uint32(c)+4))
	H = ae
s:
	if H != 0 {
		goto d
	}
	I = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(c))) = I
d:
	ag = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(l0))) = ag
	goto o
e:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = w
	H = w
	goto s
c:
	af = *(*int32)(unsafe.Add(a, uint32(f)+12))
	w = af
	goto e
t:
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if ac == 47 {
		goto u
	}
	F = 1
v:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	m.StepsLeft = b - 1
	Fn14122(m, l0)
	a = m.M
	b = m.StepsLeft
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = G
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if ad == 0 {
		w = G
		goto e
	}
	goto a
w:
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 3
	*(*int32)(unsafe.Add(a, uint32(l0))) = h + 1
	m.StepsLeft = b - 1
	Fn14121(m, l0, j)
	a = m.M
	b = m.StepsLeft
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	if uint32(j) <= uint32(s) {
		v = s
		goto f
	}
	p = s
	n = 1
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if Z != 0 {
		v = p
		goto f
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	switch aa - 91 {
	case 0:
		goto y
	default:
		t = n
	case 2:
		goto z
	}
g:
	m.StepsLeft = b - 1
	Fn14122(m, l0)
	a = m.M
	b = m.StepsLeft
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	Fn14121(m, l0, ab)
	a = m.M
	b = m.StepsLeft
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	if uint32(u) < uint32(j) {
		p = u
		n = t
		goto x
	}
	v = u
f:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = v
	goto a
r:
	if r == 91 {
		goto w
	}
	if r != 40 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 2
	m.StepsLeft = b - 1
	X = Fn14124(m, f+12, j)
	a = m.M
	b = m.StepsLeft
	if X != 0 {
		goto a
	}
	goto c
y:
	t = n + 1
	goto g
z:
	if !(1 < n) {
		E = p + 1
		*(*int32)(unsafe.Add(a, uint32(c)+4)) = E
		*(*int32)(unsafe.Add(a, uint32(f)+12)) = E
		goto d
	}
	t = n - 1
	goto g
u:
	F = 4
	goto v
p:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)))
	aj = *(*int32)(unsafe.Add(a, uint32(e)+20))
	J = 1
	K = aj + J
	*(*int32)(unsafe.Add(a, uint32(l0))) = K
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	al = *(*int32)(unsafe.Add(a, uint32(e)+24))
	L = al - J
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = L
	if uint32(L) <= uint32(K) {
		D = l1
		goto h
	}
	k = l1
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = e + 8
	am = m.G0
	g = am - 16
	m.G0 = g
	*(*int64)(unsafe.Add(a, uint32(d))) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	an = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	Fn14121(m, l0, an)
	a = m.M
	b = m.StepsLeft
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = i
	l = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(i) < uint32(l) {
		goto B
	}
C:
	m.G0 = g + 16
	ay = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if ay == 0 {
		D = k
		goto h
	}
	S = 0
	if base.B2i32(l1 == S)|base.B2i32(uint32(l1+l2*12) <= uint32(k)) == S {
		goto D
	}
E:
	T = k + 12
	aA = *(*int32)(unsafe.Add(a, uint32(l0)))
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(aA) < uint32(aB) {
		k = T
		goto A
	}
	D = T
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ak
	*(*int32)(unsafe.Add(a, uint32(l0))) = ai
	aC = base.I32_div_s(D-l1, int32(12))
	*(*int32)(unsafe.Add(a, uint32(l3))) = aC
	goto q
B:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if x != 123 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = i
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 3
	m.StepsLeft = b - 1
	ap = Fn14123(m, g+12, l)
	a = m.M
	b = m.StepsLeft
	if ap == 0 {
		goto i
	}
b:
	av = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Q = av
G:
	if Q != 0 {
		goto j
	}
	R = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(d))) = R
j:
	ax = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(l0))) = ax
	goto C
k:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = C
	Q = C
	goto G
i:
	aw = *(*int32)(unsafe.Add(a, uint32(g)+12))
	C = aw
	goto k
H:
	*(*int32)(unsafe.Add(a, uint32(d))) = i
	at = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if at == 47 {
		goto I
	}
	O = 1
J:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = O
	m.StepsLeft = b - 1
	Fn14122(m, l0)
	a = m.M
	b = m.StepsLeft
	P = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = P
	au = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if au == 0 {
		C = P
		goto k
	}
	goto b
K:
	*(*int32)(unsafe.Add(a, uint32(d))) = i
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 3
	*(*int32)(unsafe.Add(a, uint32(l0))) = i + 1
	m.StepsLeft = b - 1
	Fn14121(m, l0, l)
	a = m.M
	b = m.StepsLeft
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	if uint32(l) <= uint32(y) {
		B = y
		goto l
	}
	q = y
	o = 1
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if aq != 0 {
		B = q
		goto l
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	switch ar - 91 {
	case 0:
		goto M
	default:
		z = o
	case 2:
		goto N
	}
m:
	m.StepsLeft = b - 1
	Fn14122(m, l0)
	a = m.M
	b = m.StepsLeft
	as = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	Fn14121(m, l0, as)
	a = m.M
	b = m.StepsLeft
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	if uint32(A) < uint32(l) {
		q = A
		o = z
		goto L
	}
	B = A
l:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = B
	goto b
F:
	if x == 91 {
		goto K
	}
	if x != 40 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = i
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 2
	m.StepsLeft = b - 1
	ao = Fn14124(m, g+12, l)
	a = m.M
	b = m.StepsLeft
	if ao != 0 {
		goto b
	}
	goto i
M:
	z = o + 1
	goto m
N:
	if !(1 < o) {
		N = q + 1
		*(*int32)(unsafe.Add(a, uint32(d)+4)) = N
		*(*int32)(unsafe.Add(a, uint32(g)+12)) = N
		goto j
	}
	z = o - 1
	goto m
I:
	O = 4
	goto J
D:
	az = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = az
	aD = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(k))) = aD
	goto E
}
func Fn14152(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, n, o, p, f, q, g, r, s, t, e, u, v, w, h, x int32
	var d, y, z, i, j, k, A, B, C, D, l, E int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(c)+44)))
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.StepsLeft = b - 1
	f = Fn14187(m, c, o, p)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	if f == 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	r = *(*int32)(unsafe.Add(a, uint32(g)))
	if r == 0 {
		*(*int32)(unsafe.Add(a, uint32(g))) = f
		m.StepsLeft = b
		return
	}
c:
	m.StepsLeft = b
	return
a:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	e = *(*int32)(unsafe.Add(a, uint32(c)+12))
	u = int32(*(*uint16)(unsafe.Add(a, uint32(e)+22)))
	v = int32(*(*uint16)(unsafe.Add(a, uint32(e)+58)))
	w = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if uint32(w) < uint32(u+v+1) {
		goto d
	}
e:
	d = *(*int32)(unsafe.Add(a, uint32(c)+20))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+45)))
	if y != 0 {
		goto f
	}
g:
	C = int32(*(*uint16)(unsafe.Add(a, uint32(d)+2)))
	D = C + 1
	*(*uint16)(unsafe.Add(a, uint32(d)+2)) = uint16(D)
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b
	return
h:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	E = *(*int32)(unsafe.Add(a, uint32(l)))
	if E != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = h
	goto c
d:
	m.StepsLeft = b - 1
	h = Fn13608(m, e, 1, 0)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	if h != 0 {
		goto h
	}
	goto e
f:
	z = *(*int32)(unsafe.Add(a, uint32(d)+4))
	i = int32(*(*uint16)(unsafe.Add(a, uint32(d)+2)))
	j = z + i<<3
	k = 10
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = s >> (uint(k) % 32)
	*(*int32)(unsafe.Add(a, uint32(j))) = t >> (uint(k) % 32)
	A = *(*int32)(unsafe.Add(a, uint32(d)+8))
	B = 1
	*(*uint8)(unsafe.Add(a, uint32(i+A))) = uint8(B)
	goto g
}
func Fn14235(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, f, c, g, h, t, u, i, v, j, w, k, l, d, n, o int32
	var x, y, p, z, q, A, B, C int32
	var r, s int64
	e = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if f != 0 {
		goto b
	}
	j = e
c:
	m.StepsLeft = b - 1
	Fn13604(m, l1, j)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 0
	k = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if l != 0 {
		goto d
	}
	q = k
e:
	m.StepsLeft = b - 1
	Fn13604(m, l1, q)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 0
	B = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	Fn13604(m, l1, B)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	m.StepsLeft = b
	return
b:
	c = e
	g = f
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = c + 8
	t = *(*int32)(unsafe.Add(a, uint32(h)))
	m.StepsLeft = b - 1
	Fn13604(m, l1, t)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	r = 0
	*(*int64)(unsafe.Add(a, uint32(h))) = r
	*(*int64)(unsafe.Add(a, uint32(c))) = r
	i = g - 1
	if i != 0 {
		c = c + 16
		g = i
		goto f
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	j = v
	goto c
a:
	m.StepsLeft = b
	return
d:
	d = k
	n = l
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = d + 8
	x = *(*int32)(unsafe.Add(a, uint32(o)))
	m.StepsLeft = b - 1
	Fn13604(m, l1, x)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	s = 0
	*(*int64)(unsafe.Add(a, uint32(o))) = s
	*(*int64)(unsafe.Add(a, uint32(d))) = s
	p = n - 1
	if p != 0 {
		d = d + 16
		n = p
		goto g
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	q = z
	goto e
}
func Fn14332(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, h, f, i, r, s, j, t, k, u, e, l, g, n, v int32
	var w, o, x, p, y, q int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+100))
	d = *(*int32)(unsafe.Add(b, uint32(l0)+372))
	if d != 0 {
		goto b
	}
c:
	e = *(*int32)(unsafe.Add(b, uint32(l0)+380))
	if e != 0 {
		goto d
	}
e:
	q = 0
	*(*int32)(unsafe.Add(b, uint32(l0)+376)) = q
	*(*int64)(unsafe.Add(b, uint32(l0)+364)) = 0
	*(*uint16)(unsafe.Add(b, uint32(l0)+360)) = uint16(q)
	m.StepsLeft = a
	return
b:
	h = *(*int32)(unsafe.Add(b, uint32(l0)+364))
	if h != 0 {
		goto f
	}
	k = d
g:
	m.StepsLeft = a - 1
	Fn13604(m, c, k)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+372)) = 0
	goto c
f:
	f = d
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	i = f + 16
	r = *(*int32)(unsafe.Add(b, uint32(i)))
	m.StepsLeft = a - 1
	Fn13604(m, c, r)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(i))) = 0
	j = f + 20
	if uint32(j) < uint32(d+h*20) {
		f = j
		goto h
	}
	t = *(*int32)(unsafe.Add(b, uint32(l0)+372))
	k = t
	goto g
a:
	m.StepsLeft = a
	return
d:
	l = *(*int32)(unsafe.Add(b, uint32(l0)+376))
	if l != 0 {
		goto i
	}
	p = e
j:
	m.StepsLeft = a - 1
	Fn13604(m, c, p)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+380)) = 0
	goto e
i:
	g = e
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	n = g + 8
	v = *(*int32)(unsafe.Add(b, uint32(n)))
	m.StepsLeft = a - 1
	Fn13604(m, c, v)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(n))) = 0
	o = g + 12
	if uint32(o) < uint32(e+l*12) {
		g = o
		goto k
	}
	x = *(*int32)(unsafe.Add(b, uint32(l0)+380))
	p = x
	goto j
}
func Fn14366(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	a := m.M
	var f, g, j, b, e, k, l, n, o, p, q, r, s, t, d, h int32
	var u, v, i int32
	f = -1
	*(*int32)(unsafe.Add(a, uint32(l2))) = f
	*(*int32)(unsafe.Add(a, uint32(l3))) = f
	g = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+358)))
	if g != 0 {
		goto c
	}
d:
	u = *(*int32)(unsafe.Add(a, uint32(l2)))
	if u < 0 {
		goto e
	}
	i = 1
f:
	m.StepsLeft = c
	return i
c:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+372))
	b = j
	e = 0
g:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	k = int32(*(*uint16)(unsafe.Add(a, uint32(b+6))))
	if k != l1 {
		goto a
	}
	l = int32(*(*uint16)(unsafe.Add(a, uint32(b+8))))
	if l == 0 {
		goto a
	}
	n = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	switch n - 1 {
	case 0:
		goto h
	default:
	case 2:
		goto i
	}
a:
	h = e + 1
	if g != h {
		b = b + 20
		e = h
		goto g
	}
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	goto a
h:
	r = int32(*(*uint16)(unsafe.Add(a, uint32(b+2))))
	if r != 0 {
		goto a
	}
	s = int32(*(*uint16)(unsafe.Add(a, uint32(b+4))))
	if s == 0 {
		d = l3
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)))
	if t != -1 {
		goto a
	}
	d = l3
	goto b
i:
	o = int32(*(*uint16)(unsafe.Add(a, uint32(b+2))))
	if 1 < uint32(o) {
		goto a
	}
	p = int32(*(*uint16)(unsafe.Add(a, uint32(b+4))))
	if p == 1033 {
		d = l2
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(l2)))
	if q == -1 {
		d = l2
		goto b
	}
	goto a
e:
	v = *(*int32)(unsafe.Add(a, uint32(l3)))
	i = base.B2i32(0 <= v)
	goto f
}
func Fn14450(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var x, o, c, j, p, q, k, y, d, r, z, s, e, t, A, f int32
	var l, u, g, v, B, C, w, n, D, E, h, i int32
	x = m.G0
	o = 256
	c = x - o
	m.G0 = c
	base.MemoryFill(m, c, int32(0), o)
	j = l1
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	p = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if p != 0 {
		goto c
	}
	k = 0
	if l0 == k {
		goto d
	}
	d = l0
e:
	r = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if r == 0 {
		h = d
		i = k
		goto a
	}
	z = int32(*(*uint8)(unsafe.Add(b, uint32(r+c))))
	if z != 0 {
		goto f
	}
	f = d
g:
	l = f
	u = 1
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if u&255 == 0 {
		h = l
		i = f
		goto a
	}
	g = l + 1
	v = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	B = int32(*(*uint8)(unsafe.Add(b, uint32(c+v))))
	if B == 0 {
		l = g
		u = v
		goto h
	}
	C = 0
	*(*uint8)(unsafe.Add(b, uint32(g))) = uint8(C)
	w = g
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	n = w + 1
	D = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	E = int32(*(*uint8)(unsafe.Add(b, uint32(c+D))))
	if E != 0 {
		w = n
		goto i
	}
	h = n
	i = f
a:
	*(*int32)(unsafe.Add(b, uint32(l2))) = h
	m.G0 = c + 256
	m.StepsLeft = a
	return i
c:
	q = 1
	*(*uint8)(unsafe.Add(b, uint32(c+p))) = uint8(q)
	j = j + q
	goto b
d:
	y = *(*int32)(unsafe.Add(b, uint32(l2)))
	d = y
	goto e
f:
	s = d
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	e = s + 1
	t = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	A = int32(*(*uint8)(unsafe.Add(b, uint32(c+t))))
	if A != 0 {
		s = e
		goto j
	}
	if t == 0 {
		h = e
		i = k
		goto a
	}
	f = e
	goto g
}
func Fn14459(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.StepsLeft
	b := m.M
	var g, y, i, j, k, a, d, h, e, f, z, A, l, B, n, C int32
	var o, D, p, q, r, s, t, u, v, w, x int32
	g = 0
	y = *(*int32)(unsafe.Add(b, uint32(l0)+uint32(_consts[109])))
	if y == g {
		i = *(*int32)(unsafe.Add(b, uint32(l0)+12))
		j = 0
		if j < i {
			k = i
		} else {
			k = j
		}
		a = l0 + 6200
		d = -1
		h = 1
		e = g
		f = g
		for {
			c--
			if c < 0 {
				c = base.StepsOut(m, c)
			}
			if e == k {
				x = d
				break
			}
			z = *(*int32)(unsafe.Add(b, uint32(a-3112)))
			if z == 0 {
				A = *(*int32)(unsafe.Add(b, uint32(a-5160)))
				l = A - l2
				B = *(*int32)(unsafe.Add(b, uint32(a-6184)))
				n = B - l1
				C = *(*int32)(unsafe.Add(b, uint32(a-4136)))
				o = C - l3
				D = *(*int32)(unsafe.Add(b, uint32(a)))
				p = D - l4
				q = l*l + n*n + o*o + p*p
				r = h | base.B2i32(q < f)
				if r != 0 {
					s = q
				} else {
					s = f
				}
				if r != 0 {
					t = e
				} else {
					t = d
				}
				u = t
				v = 0
				w = s
			} else {
				u = d
				v = h
				w = f
			}
			a = a + 4
			d = u
			h = v
			e = e + 1
			f = w
			continue
			break
		}
	} else {
		x = l2<<8 + l1<<16 + l3 + l4<<24
	}
	m.StepsLeft = c
	return x
}
func Fn14609(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, e, l, f, c, n, o, p, q, d, r, s, t, u, v, g int32
	var h, w, i, x, y, j, z, A int32
	_, _ = s, z
	k = *(*int32)(unsafe.Add(a, uint32(l0)+792))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+804))
	if e != 0 {
		goto d
	}
e:
	if uint32(l1) <= uint32(k) {
		goto f
	}
g:
	m.StepsLeft = b - 1
	s = Fn14607(m, l0, l1, 0)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn14562(m, l0, 8467818)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = b
	return 0
d:
	m.StepsLeft = b - 1
	Fn14546(m, l0, e)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+804)) = 0
		goto e
	}
a:
	m.StepsLeft = b
	return 0
b:
	j = 0
	m.StepsLeft = b - 1
	z = Fn14607(m, l0, j, j)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	m.StepsLeft = b
	return 1
h:
	m.StepsLeft = b - 1
	Fn14600(m, l0, d, l1)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if l1 == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	h = 768
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+391)))
	if w&32 != 0 {
		goto i
	}
	i = base.B2i32(g&2048 == 0)
j:
	if i == 0 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+416))
	m.StepsLeft = b - 1
	y = Fn2123(m, x, d, l1)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+416)) = y
c:
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+808)) = l1
	f = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+800)) = uint8(f)
	c = *(*int32)(unsafe.Add(a, uint32(l0)+388))
	*(*uint8)(unsafe.Add(a, uint32(l0)+799)) = uint8(c)
	n = *(*int32)(unsafe.Add(a, uint32(l0)+216))
	*(*uint8)(unsafe.Add(a, uint32(l0)+812)) = uint8(n)
	o = int32(uint32(c) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(l0)+798)) = uint8(o)
	p = int32(uint32(c) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(l0)+797)) = uint8(p)
	q = int32(uint32(c) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(l0)+796)) = uint8(q)
	if l1 == f {
		goto k
	}
	m.StepsLeft = b - 1
	d = Fn14551(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+804)) = d
	if d != 0 {
		goto h
	}
	goto g
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+804)) = 0
	goto b
i:
	i = base.B2i32(g&h != h)
	goto j
}
func Fn14791(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, n, o, p, d, c, e, f, g, h, i, b, j, q, r, s int32
	var t, u, k int32
	if 2 <= uint32(l1-15) {
		goto b
	}
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	e = 31
	f = base.I32_div_u_s(int32(uint32(c)>>2)&e*255, e)
	if l2 != 0 {
		goto c
	}
	i = f << 16
d:
	b = 31
	j = 255
	q = base.I32_div_u_s(int32(uint32(d|c<<8)>>5)&b*j, b)
	r = base.I32_div_u_s(d&b*j, b)
	return i + q<<8 + r
a:
	return k
e:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	k = s | (t<<8 | u<<16)
	goto a
b:
	if l1 == 24 {
		goto e
	}
	if l1 != 32 {
		k = 0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3)))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	return l | ((n^-1)&254<<23 | o<<16 | p<<8)
c:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	g = 0
	if g <= base.I32_extend8_s(c) {
		goto f
	}
	h = g
g:
	i = f<<16 + h
	goto d
f:
	h = 2130706432
	goto g
}
func Fn14976(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var aB, aC, c, d, f, g, u, h, l, T, i, n, v, aD, w, x int32
	var U, V, y, W, X, Y, z, o, Z, aa, A, p, ab, ac, ad, B int32
	var C, D, E, ae, af, ag, aE, ah, e, ai, j, q, F, aF, G, H int32
	var aj, ak, I, al, am, an, J, r, ao, ap, K, s, aq, ar, as, L int32
	var N, O, P, at, au, av, aG, Q, R, k, S, aw, t, aH, ax, ay int32
	var az, aA int32
	aB = *(*int32)(unsafe.Add(b, uint32(l0)+208))
	if aB != 0 {
		aA = 1
	} else {
		aC = *(*int32)(unsafe.Add(b, uint32(l0)+200))
		c = int32(uint32(aC) >> 3)
		d = l1
		f = 0
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			if uint32(l2) <= uint32(f) {
				aA = 0
				break
			}
			g = *(*int32)(unsafe.Add(b, uint32(l0)+204))
			u = l2 - f
			if g|base.B2i32(uint32(u) < uint32(c)) == 0 {
				h = d
				l = 0 - f
				for {
					a--
					if a < 0 {
						a = base.StepsOut(m, a)
					}
					if uint32(c) <= uint32(l2+l) {
						T = int32(uint32(c) >> 3)
						i = l0
						n = h
						v = T - 1
						for {
							a--
							if a < 0 {
								a = base.StepsOut(m, a)
							}
							if 0 <= v {
								aD = *(*int32)(unsafe.Add(b, uint32(i)))
								w = *(*int32)(unsafe.Add(b, uint32(n)))
								x = 1
								U = 572662306
								V = 3
								y = (int32(uint32(w)>>(uint(x)%32))^w)&U*V ^ w
								W = 2
								X = 202116108
								Y = 5
								z = (int32(uint32(y)>>(uint(W)%32))^y)&X*Y ^ y
								o = 4
								Z = 15728880
								aa = 17
								A = (int32(uint32(z)>>(uint(o)%32))^z)&Z*aa ^ z
								p = 8
								ab = 65280
								ac = 257
								ad = (int32(uint32(A)>>(uint(p)%32))^A)&ab*ac ^ A
								B = *(*int32)(unsafe.Add(b, uint32(n+o)))
								C = (int32(uint32(B)>>(uint(x)%32))^B)&U*V ^ B
								D = (int32(uint32(C)>>(uint(W)%32))^C)&X*Y ^ C
								E = (int32(uint32(D)>>(uint(o)%32))^D)&Z*aa ^ D
								ae = (int32(uint32(E)>>(uint(p)%32))^E)&ab*ac ^ E
								af = 16
								*(*int32)(unsafe.Add(b, uint32(i))) = aD ^ (ad&65535 | ae<<(uint(af)%32))
								ag = i + o
								aE = *(*int32)(unsafe.Add(b, uint32(ag)))
								*(*int32)(unsafe.Add(b, uint32(ag))) = aE ^ (ae&-65536 | int32(uint32(ad)>>(uint(af)%32)))
								i = i + p
								n = n + p
								v = v - x
								continue
							}
							break
							break
						}
						m.StepsLeft = a - 1
						Fn14971(m, l0, T, h+c&-8, 0, c&7)
						b = m.M
						a = m.StepsLeft
						m.StepsLeft = a - 1
						Fn14975(m, l0)
						b = m.M
						a = m.StepsLeft
						h = h + c
						l = l - c
						continue
					}
					break
					break
				}
				d = h
				f = 0 - l
				continue
			}
			ah = c - g
			if uint32(u) < uint32(ah) {
				e = u
			} else {
				e = ah
			}
			if g == 0 {
				ai = int32(uint32(e) >> 3)
				j = l0
				q = d
				F = ai - 1
				for {
					a--
					if a < 0 {
						a = base.StepsOut(m, a)
					}
					if 0 <= F {
						aF = *(*int32)(unsafe.Add(b, uint32(j)))
						G = *(*int32)(unsafe.Add(b, uint32(q)))
						H = 1
						aj = 572662306
						ak = 3
						I = (int32(uint32(G)>>(uint(H)%32))^G)&aj*ak ^ G
						al = 2
						am = 202116108
						an = 5
						J = (int32(uint32(I)>>(uint(al)%32))^I)&am*an ^ I
						r = 4
						ao = 15728880
						ap = 17
						K = (int32(uint32(J)>>(uint(r)%32))^J)&ao*ap ^ J
						s = 8
						aq = 65280
						ar = 257
						as = (int32(uint32(K)>>(uint(s)%32))^K)&aq*ar ^ K
						L = *(*int32)(unsafe.Add(b, uint32(q+r)))
						N = (int32(uint32(L)>>(uint(H)%32))^L)&aj*ak ^ L
						O = (int32(uint32(N)>>(uint(al)%32))^N)&am*an ^ N
						P = (int32(uint32(O)>>(uint(r)%32))^O)&ao*ap ^ O
						at = (int32(uint32(P)>>(uint(s)%32))^P)&aq*ar ^ P
						au = 16
						*(*int32)(unsafe.Add(b, uint32(j))) = aF ^ (as&65535 | at<<(uint(au)%32))
						av = j + r
						aG = *(*int32)(unsafe.Add(b, uint32(av)))
						*(*int32)(unsafe.Add(b, uint32(av))) = aG ^ (at&-65536 | int32(uint32(as)>>(uint(au)%32)))
						j = j + s
						q = q + s
						F = F - H
						continue
					}
					break
					break
				}
				m.StepsLeft = a - 1
				Fn14971(m, l0, ai, d+e&-8, 0, e&7)
				b = m.M
				a = m.StepsLeft
			} else {
				Q = d
				R = int32(uint32(g) >> 3)
				k = e
				S = g & 7
				for {
					a--
					if a < 0 {
						a = base.StepsOut(m, a)
					}
					if k == 0 {
						break
					}
					aw = 8 - S
					if uint32(aw) < uint32(k) {
						t = aw
					} else {
						t = k
					}
					m.StepsLeft = a - 1
					Fn14971(m, l0, R, Q, S, t)
					b = m.M
					a = m.StepsLeft
					Q = Q + t
					R = R + 1
					k = k - t
					S = 0
					continue
					break
				}
			}
			aH = *(*int32)(unsafe.Add(b, uint32(l0)+204))
			ax = aH + e
			*(*int32)(unsafe.Add(b, uint32(l0)+204)) = ax
			ay = d + e
			az = f + e
			if c != ax {
				d = ay
				f = az
				continue
			}
			m.StepsLeft = a - 1
			Fn14975(m, l0)
			b = m.M
			a = m.StepsLeft
			*(*int32)(unsafe.Add(b, uint32(l0)+204)) = 0
			d = ay
			f = az
			continue
			break
		}
	}
	m.StepsLeft = a
	return aA
}
func Fn15028(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, c, t, u, f, d, j, l, n, o, v, k, p, q, r, e int32
	var g, h, w, x, y, z, A int32
	var i, B, C, D, E, F int64
	s = m.G0
	c = s - 32
	m.G0 = c
	i = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = i
	*(*int64)(unsafe.Add(a, uint32(c))) = i
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+72)))
	if t != 0 {
		u = m.G0
		f = u - 32
		m.G0 = f
		d = -32
		j = 0
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			if d != 0 {
				l = 32
				n = *(*int32)(unsafe.Add(a, uint32(l1+73+d+l)))
				*(*int32)(unsafe.Add(a, uint32(d+f+l))) = n
				o = l1 + d - -64
				v = *(*int32)(unsafe.Add(a, uint32(o)))
				k = v + j
				p = n + k
				*(*int32)(unsafe.Add(a, uint32(o))) = p
				if k != 0 {
					q = 0
				} else {
					q = j
				}
				if uint32(p) < uint32(k) {
					r = 1
				} else {
					r = q
				}
				d = d + 4
				j = r
				continue
			}
			break
			break
		}
		m.StepsLeft = b - 1
		Fn15027(m, l1, f)
		a = m.M
		b = m.StepsLeft
		m.G0 = f + 32
	} else {
	}
	B = *(*int64)(unsafe.Add(a, uint32(l1)+64))
	*(*int64)(unsafe.Add(a, uint32(c))) = B
	m.StepsLeft = b - 1
	Fn15027(m, l1, c)
	a = m.M
	b = m.StepsLeft
	C = *(*int64)(unsafe.Add(a, uint32(l1)+56))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l1)+48))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l1)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l1)+32))
	*(*int64)(unsafe.Add(a, uint32(c))) = F
	m.StepsLeft = b - 1
	Fn15027(m, l1, c)
	a = m.M
	b = m.StepsLeft
	e = 0
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		if e != 32 {
			g = l0 + e
			h = l1 + e
			w = *(*int32)(unsafe.Add(a, uint32(h)))
			*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(w)
			x = *(*int32)(unsafe.Add(a, uint32(h)))
			y = int32(uint32(x) >> 8)
			*(*uint8)(unsafe.Add(a, uint32(g+1))) = uint8(y)
			z = int32(*(*uint16)(unsafe.Add(a, uint32(h)+2)))
			*(*uint8)(unsafe.Add(a, uint32(g+2))) = uint8(z)
			A = int32(*(*uint8)(unsafe.Add(a, uint32(h)+3)))
			*(*uint8)(unsafe.Add(a, uint32(g+3))) = uint8(A)
			e = e + 4
			continue
		}
		break
		break
	}
	base.MemoryFill(m, l1, int32(0), int32(112))
	m.G0 = c + 32
	m.StepsLeft = b
	return
}
func Fn15160(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var l, i, c, n, j, d, e, f, g, o, p, q, r, k, h, s int32
	var t, u, v, w int32
	l = m.G0
	i = 2096
	c = l - i
	m.G0 = c
	n = *(*int32)(unsafe.Add(b, _consts[110]))
	j = *(*int32)(unsafe.Add(b, _consts[111]))
	d = c + 48
	e = n * 24
	f = j
	g = j + 20
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if e != 0 {
		goto c
	}
	s = 0
	*(*uint8)(unsafe.Add(b, uint32(d))) = uint8(s)
	m.StepsLeft = a - 1
	Fn1398(m)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = 8744291
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = 8427738
	m.StepsLeft = a - 1
	Fn1401(m, 2, c+16)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = 8495478
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = c + 48
	m.StepsLeft = a - 1
	Fn1401(m, 2, c)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn1400(m)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.G0 = c + 2096
	m.StepsLeft = a
	return
c:
	o = int32(*(*uint8)(unsafe.Add(b, uint32(f)+8)))
	if o != 0 {
		goto d
	}
	k = d
e:
	h = 24
	d = k
	e = e - h
	f = f + h
	g = g + h
	goto b
d:
	p = *(*int32)(unsafe.Add(b, uint32(g)))
	*(*int32)(unsafe.Add(b, uint32(c)+32)) = p + 16
	m.StepsLeft = a - 1
	q = Fn883(m, d, c+i-d, 8946252, c+32)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r == 0 {
		k = q + d
		goto e
	}
a:
	m.StepsLeft = a
	return
}
func Fn15224(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	e := m.StepsLeft
	a := m.M
	var j, k, q, l, n, d, c, b, r, s, t, u, g, o, p, v int32
	var f, h, i, w int32
	j = l2 + l3<<2
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = q & -4
	n = k + l
	d = 0
	for {
		e--
		if e < 0 {
			e = base.StepsOut(m, e)
		}
		c = k + d
		b = l2 + d
		if base.B2i32(uint32(n) <= uint32(c))|base.B2i32(uint32(j) <= uint32(b)) == 0 {
			r = int32(*(*uint8)(unsafe.Add(a, uint32(c+3))))
			s = int32(*(*uint8)(unsafe.Add(a, uint32(c+1))))
			t = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
			u = int32(*(*uint8)(unsafe.Add(a, uint32(c+2))))
			*(*int32)(unsafe.Add(a, uint32(b))) = r | (s<<16 | t<<24 | u<<8)
			d = d + 4
			continue
		}
		break
		break
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	if d != l {
		f = c
		h = b
		i = g
	} else {
		o = 0
		if base.B2i32(g&3 == o)|base.B2i32(uint32(j) <= uint32(b)) == o {
			*(*int32)(unsafe.Add(a, uint32(b))) = -1
			p = *(*int32)(unsafe.Add(a, uint32(l1)))
			v = *(*int32)(unsafe.Add(a, uint32(l0)))
			f = p + v
			h = b + 4
			i = p
		} else {
			f = n
			h = b
			i = g
		}
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = w - f + i
	*(*int32)(unsafe.Add(a, uint32(l0))) = f
	m.StepsLeft = e
	return (h - l2) >> 2
}
func Fn15243(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, f, c, n, i, g, o, j, k, d, e, p, l, q, r, s int32
	var t int32
	h = l3 - (l0 + l1)
	if uint32(l2) < uint32(h) {
		goto a
	}
	f = h
b:
	if 2 <= uint32(f) {
		goto c
	}
d:
	n = *(*int32)(unsafe.Add(b, _consts[108]))
	m.StepsLeft = a
	return n
e:
	i = c + f&-2
	if uint32(l3) < uint32(i) {
		goto f
	}
	g = i
g:
	o = int32(*(*uint8)(unsafe.Add(b, uint32(g-1))))
	if o&252 == 216 {
		goto h
	}
	j = 0
i:
	k = g + j
	d = k - c
	if 2 <= uint32(d) {
		goto j
	}
	if c == k {
		goto k
	}
	s = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	t = *(*int32)(unsafe.Add(b, uint32(s<<2)+uint32(_consts[45])))
	m.StepsLeft = a
	return t
a:
	f = l2
	goto b
c:
	c = l0 + l1&-2
	if 1 < l3-c {
		goto e
	}
	goto d
f:
	g = l3
	goto g
h:
	j = -2
	goto i
j:
	m.StepsLeft = a - 1
	e = Fn5017(m, d, 1, 24)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(b, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(b, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(e))) = 94489280513
	l = e + 16
	if d != 0 {
		goto m
	}
n:
	q = 0
	*(*uint8)(unsafe.Add(b, uint32(d+l))) = uint8(q)
	m.StepsLeft = a
	return e
l:
	m.StepsLeft = a
	return 0
m:
	base.MemoryCopy(m, l, c, d)
	goto n
k:
	r = *(*int32)(unsafe.Add(b, _consts[108]))
	m.StepsLeft = a
	return r
}
func Fn15244(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, f, c, n, j, g, k, o, h, d, e, p, l, q, r, s int32
	var t int32
	i = l3 - (l0 + l1)
	if uint32(l2) < uint32(i) {
		goto a
	}
	f = i
b:
	if 2 <= uint32(f) {
		goto c
	}
d:
	n = *(*int32)(unsafe.Add(b, _consts[108]))
	m.StepsLeft = a
	return n
e:
	j = c + f&-2
	if uint32(l3) < uint32(j) {
		goto f
	}
	g = j
g:
	k = g - 2
	o = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	if o&252 == 216 {
		goto h
	}
	h = g
i:
	d = h - c
	if 2 <= uint32(d) {
		goto j
	}
	if c == h {
		goto k
	}
	s = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	t = *(*int32)(unsafe.Add(b, uint32(s<<2)+uint32(_consts[45])))
	m.StepsLeft = a
	return t
a:
	f = l2
	goto b
c:
	c = l0 + l1&-2
	if 1 < l3-c {
		goto e
	}
	goto d
f:
	g = l3
	goto g
h:
	h = k
	goto i
j:
	m.StepsLeft = a - 1
	e = Fn5017(m, d, 1, 24)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(b, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(b, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(e))) = 94489280513
	l = e + 16
	if d != 0 {
		goto m
	}
n:
	q = 0
	*(*uint8)(unsafe.Add(b, uint32(d+l))) = uint8(q)
	m.StepsLeft = a
	return e
l:
	m.StepsLeft = a
	return 0
m:
	base.MemoryCopy(m, l, c, d)
	goto n
k:
	r = *(*int32)(unsafe.Add(b, _consts[108]))
	m.StepsLeft = a
	return r
}
func Fn15373(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	c := m.M
	var d, f, e, a, g, j, h, k, i int32
	d = l0
	f = int32(*(*uint16)(unsafe.Add(c, uint32(l2))))
	e = d & 64512
	a = l1
	g = base.B2i32(f == 0)
a:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if g == 0 {
		goto b
	}
	if e != 56320 {
		goto c
	}
	*(*int32)(unsafe.Add(c, uint32(a))) = -1
	m.StepsLeft = b
	return a + 4
b:
	if e == 56320 {
		h = 1023
		*(*int32)(unsafe.Add(c, uint32(l1))) = d&h | f&h<<10 + 65536
		k = 0
		*(*uint16)(unsafe.Add(c, uint32(l2))) = uint16(k)
		m.StepsLeft = b
		return l1 + 4
	}
	*(*int32)(unsafe.Add(c, uint32(a))) = -1
	j = 0
	*(*uint16)(unsafe.Add(c, uint32(l2))) = uint16(j)
	a = a + 4
	g = 1
	goto a
d:
	i = a + 4
	if base.B2i32(d == 38)|base.B2i32(94 < uint32((d-32)&65535)) == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(c, uint32(a))) = d
	m.StepsLeft = b
	return i
c:
	if e != 55296 {
		goto d
	}
	*(*uint16)(unsafe.Add(c, uint32(l2))) = uint16(d)
	m.StepsLeft = b
	return a
e:
	*(*int32)(unsafe.Add(c, uint32(a))) = -1
	m.StepsLeft = b
	return i
}
func Fn15628(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var z, A, c, B, C, D, l, E, F, e, G, H, I, n, J, i int32
	var K, L, N, o, O, f, d, P, p, q, j, k, r, s, Q, R int32
	var t, g, u, h, v, w, S, x, T, y int32
	z = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if z != 0 {
		goto d
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	B = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if 1073741824 <= uint32(B) {
		goto e
	}
	l = *(*int32)(unsafe.Add(b, uint32(c)+24))
	if l != 0 {
		e = l
		goto c
	}
	m.StepsLeft = a - 1
	E = Fn4418(m, c)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	e = E
c:
	G = int32(*(*uint8)(unsafe.Add(b, uint32(c-29))))
	if G&1 != 0 {
		goto f
	}
	n = c - 56
	J = *(*int32)(unsafe.Add(b, uint32(e)+24))
	m.StepsLeft = a - 1
	i = Fn4543(m, J+1)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4606(m, i, e, 303)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = int32(*(*uint8)(unsafe.Add(b, uint32(c-47))))
	if N != 0 {
		goto g
	}
h:
	f = *(*int32)(unsafe.Add(b, uint32(c)+16))
	d = *(*int32)(unsafe.Add(b, _consts[112]))
	if f != d {
		goto i
	}
	x = d
j:
	m.StepsLeft = a - 1
	Fn15584(m, x, 8686151, 7, i, n)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	y = i
k:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(b, uint32(l1))) = y
	m.StepsLeft = a
	return
d:
	m.StepsLeft = a - 1
	Fn671(m)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A == 0 {
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
e:
	m.StepsLeft = a - 1
	C = Fn4416(m, c)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	e = C
	goto c
f:
	m.StepsLeft = a - 1
	H = Fn4568(m, e)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	y = H
	goto k
g:
	o = *(*int32)(unsafe.Add(b, uint32(n)))
	O = *(*int32)(unsafe.Add(b, uint32(o)))
	*(*int32)(unsafe.Add(b, uint32(o))) = O + 1
	goto h
i:
	P = int32(*(*uint8)(unsafe.Add(b, uint32(d)+16)))
	if P&1 != 0 {
		goto l
	}
	t = f
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	g = *(*int32)(unsafe.Add(b, uint32(t)+8))
	u = base.B2i32(g == d)
	if g == d {
		h = u
		goto b
	}
	if g != 0 {
		t = g
		goto m
	}
	h = u
b:
	v = h
n:
	if v&1 != 0 {
		goto o
	}
	w = 13708472
p:
	S = *(*int32)(unsafe.Add(b, uint32(w)))
	x = S
	goto j
l:
	p = *(*int32)(unsafe.Add(b, uint32(f)+272))
	if p == 0 {
		goto q
	}
	q = p + 1
	j = 0
r:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	k = q - 1
	r = 0
	s = base.B2i32(k != r)
	if k == r {
		h = s
		goto b
	}
	Q = *(*int32)(unsafe.Add(b, uint32(f)+288))
	R = *(*int32)(unsafe.Add(b, uint32(Q+j)))
	if R != d {
		q = k
		j = j + 4
		goto r
	}
	h = s
	goto b
q:
	v = 0
	goto n
o:
	w = 13708468
	goto p
}
func Fn15683(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, c, k, l, n, o, f, p, g, d, h, q, i, r, e, s int32
	var t, u int32
	j = m.G0
	c = j - 16
	m.G0 = c
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 8
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	m.StepsLeft = b - 1
	n = Fn710(m, l, 8795118, c)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n == -1 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if 6 <= uint32(f) {
		goto d
	}
	g = k - 32
	d = *(*int32)(unsafe.Add(a, uint32(g+f<<2)))
	h = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if h&64 != 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	i = q - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = i
	if i != 0 {
		goto b
	}
	if h&128 != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn4966(m, d)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
b:
	e = *(*int32)(unsafe.Add(a, uint32(c)+8))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if s&64 == 0 {
		goto f
	}
g:
	u = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(g+u<<2))) = e
c:
	m.G0 = c + 16
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	Fn680(m, 1, 8443253, 0)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto c
e:
	m.StepsLeft = b - 1
	Fn18598(m, d)
	a = m.M
	b = m.StepsLeft
	goto b
f:
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = t + 1
	goto g
}
func Fn15766(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, o, p, d, g, q, h, r, s, t, u, i, v, w, c, x int32
	var e, y, j, z, A, f, k, B, C, D, E, l int32
	m.StepsLeft = b - 1
	Fn15701(m, l0)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if o == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4682(m, l0)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	d = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d
	g = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if g == d {
		goto b
	}
	m.StepsLeft = b - 1
	Fn100(m, g)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
b:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	r = *(*int32)(unsafe.Add(a, uint32(h)+64))
	s = *(*int32)(unsafe.Add(a, uint32(r)+4))
	m.StepsLeft = b - 1
	t = m.T0[s].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t == 0 {
		goto c
	}
	l = -1
d:
	m.StepsLeft = b
	return l
a:
	m.StepsLeft = b
	return 0
c:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	v = *(*int32)(unsafe.Add(a, uint32(i)+64))
	w = *(*int32)(unsafe.Add(a, uint32(v)+8))
	m.StepsLeft = b - 1
	c = m.T0[w].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	y = *(*int32)(unsafe.Add(a, uint32(c)+4))
	j = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(l0))) = e
	if j&65280 != 0 {
		goto e
	}
f:
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	f = *(*int32)(unsafe.Add(a, uint32(A)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = f
	k = 0
	B = *(*int32)(unsafe.Add(a, uint32(f)+256))
	m.StepsLeft = b - 1
	C = m.T0[B].(func(*base.Module, int32, int32, int32) int32)(m, f, c, k)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = C
	m.StepsLeft = b - 1
	Fn15699(m, l0)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	l = k
	goto d
e:
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = z + 1
	goto f
}
func Fn15941(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, c, r, x, y, z, A, s, B, e, k, d, l, C, t, g int32
	var n, D, E, h, o, F, G, i, u, j, f, H, p, v, I, q int32
	var J, K int32
	var L int64
	w = m.G0
	c = w - 32
	m.G0 = c
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 28
	m.StepsLeft = b - 1
	y = Fn710(m, x, 8389736, c)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	if y == -1 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, _consts[113]))
	if A != 0 {
		goto f
	}
	e = r + -64
	k = *(*int32)(unsafe.Add(a, uint32(e)+20))
	d = *(*int32)(unsafe.Add(a, uint32(r-16)))
	if uint32(d) < uint32(k) {
		goto g
	}
	l = d
h:
	C = *(*int32)(unsafe.Add(a, uint32(e)+8))
	t = C & 4
	if t != 0 {
		goto i
	}
	h = d
	o = d*24 + 8
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if h == l {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(e)+16))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(F+o))))
	if G != 0 {
		i = h
		goto e
	}
	h = h + 1
	o = o + 24
	goto j
a:
	m.G0 = c + 32
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b
	return
f:
	s = 0
	m.StepsLeft = b - 1
	Fn4505(m, s, 8727081, s)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	goto a
d:
	if j == 0 {
		goto k
	}
	f = *(*int32)(unsafe.Add(a, uint32(j)))
	L = *(*int64)(unsafe.Add(a, uint32(f)+8))
	H = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = H
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = L
	p = *(*int32)(unsafe.Add(a, uint32(c)+28))
	v = *(*int32)(unsafe.Add(a, uint32(p)+8))
	I = *(*int32)(unsafe.Add(a, uint32(p)+4))
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = I
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = v
	if v&65280 != 0 {
		goto l
	}
m:
	m.StepsLeft = b - 1
	Fn4682(m, c+8)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	goto a
g:
	l = k
	goto h
c:
	j = 0
	goto d
e:
	if uint32(k) <= uint32(i) {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if t != 0 {
		goto n
	}
	j = u + i*24
	goto d
i:
	g = d
	n = d<<4 | 8
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if g == l {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(e)+16))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(D+n))))
	if E != 0 {
		i = g
		goto e
	}
	g = g + 1
	n = n + 16
	goto o
n:
	j = u + i<<4
	goto d
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto a
l:
	J = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = J + 1
	goto m
}
func Fn15969(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, w, x, y, c, z, d, A, B, C, j, D, k, E, l, n int32
	var e, F, G, f, H, o, I, J, p, h, q, r, s, K, i, t int32
	var L, g, N, u int32
	var O int64
	_ = I
	if l1 == 0 {
		goto c
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if v != 8 {
		goto c
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0-12))))
	if w&1 == 0 {
		goto g
	}
c:
	m.StepsLeft = b - 1
	x = Fn4447(m, l0, l1, l2, l3)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto d
	}
	m.StepsLeft = b
	return x
g:
	c = l0 + -64
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = *(*int32)(unsafe.Add(a, uint32(z)+8))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if A&4 != 0 {
		goto h
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+16))
	E = *(*int32)(unsafe.Add(a, uint32(c)+12))
	l = k + (E|d)<<2
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	if n == -1 {
		goto a
	}
	e = n + k
	F = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if d == F {
		goto j
	}
k:
	l = e + 12
	goto i
d:
	m.StepsLeft = b
	return 0
e:
	m.StepsLeft = b
	return u
l:
	if f == 0 {
		goto m
	}
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	h = p + 8
	q = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if q&65280 == 0 {
		g = h
		goto f
	}
	if q&255 == 10 {
		goto n
	}
	i = h
o:
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	L = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = L + 1
	g = i
f:
	O = *(*int64)(unsafe.Add(a, uint32(g)))
	N = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = N
	*(*int64)(unsafe.Add(a, uint32(l3))) = O
	u = l3
	goto e
b:
	goto l
a:
	f = 0
	goto b
h:
	B = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(B) <= uint32(d) {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+16))
	j = C + d<<4
	D = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if D != 0 {
		f = j
		goto b
	}
	goto a
j:
	G = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if G == 0 {
		f = e
		goto b
	}
	goto k
m:
	if l2 == 3 {
		u = 13689280
		goto e
	}
	H = *(*int32)(unsafe.Add(a, _consts[114]))
	o = 0
	m.StepsLeft = b - 1
	I = Fn528(m, H, o, 8710383, o)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto d
	}
	m.StepsLeft = b
	return 0
n:
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	s = r + 8
	K = int32(*(*uint8)(unsafe.Add(a, uint32(r)+17)))
	if K == 0 {
		g = s
		goto f
	}
	i = s
	goto o
}
func Fn15977(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var k, d, l, n, o, p, e, f, b, q, i, g, r, j, s, t int32
	var h, u int32
	k = m.G0
	d = k - 16
	m.G0 = d
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(d))) = d + 12
	m.StepsLeft = c - 1
	n = Fn710(m, l, 8389736, d)
	a = m.M
	c = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n != -1 {
		goto b
	}
c:
	m.G0 = d + 16
	m.StepsLeft = c
	return
a:
	m.StepsLeft = c
	return
b:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e = *(*int32)(unsafe.Add(a, uint32(p-24)))
	f = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.StepsLeft = c - 1
	b = Fn4989(m)
	a = m.M
	c = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	r = *(*int32)(unsafe.Add(a, uint32(f)+4))
	j = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	if j&65280 != 0 {
		goto d
	}
	h = i
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	if h != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = b
g:
	*(*int32)(unsafe.Add(a, uint32(e))) = b
	u = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = u + 1
	goto c
d:
	s = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = s + 1
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	h = t
	goto e
f:
	*(*int32)(unsafe.Add(a, uint32(h))) = b
	goto g
}
func Fn16142(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, l, n, o, p, q, h, r, i, j, c, s, t, u, f, d int32
	var v, w, x, y, z, A, k, B, C, g int32
	e = 1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l)+17)))
	if int32(uint32(n)>>(uint(l1)%32))&e != 0 {
		g = e
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if p == 0 {
		g = e
		goto a
	}
	q = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+14)))
	h = 16
	r = q | h
	*(*uint16)(unsafe.Add(a, uint32(l0)+14)) = uint16(r)
	i = l0 + h
	j = 1
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c = *(*int32)(unsafe.Add(a, uint32(i)))
	if c == 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+8))
	t = *(*int32)(unsafe.Add(a, uint32(c)+16))
	u = *(*int32)(unsafe.Add(a, uint32(c)+20))
	f = u
	d = t
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if f == 0 {
		goto b
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(d+8))))
	if v == 0 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	y = *(*int32)(unsafe.Add(a, uint32(x)+20))
	m.StepsLeft = b - 1
	z = m.T0[y].(func(*base.Module, int32, int32, int32) int32)(m, l0, w, l1)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto f
	}
	if z != 0 {
		goto c
	}
	k = 0
g:
	B = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+14)))
	C = B & 65519
	*(*uint16)(unsafe.Add(a, uint32(l0)+14)) = uint16(C)
	g = k
a:
	m.StepsLeft = b
	return g
b:
	if j != 0 {
		i = l0 + 24
		j = 0
		goto d
	}
	k = 1
	goto g
c:
	f = f - 1
	d = d + (s<<1&8 ^ 24)
	goto e
f:
	m.StepsLeft = b
	return 0
}
func Fn16145(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	i := m.M
	var j, k, f, g, e, l, h, o, p, d, b, n, q, c int32
	j = 8467003
	if 1023 < uint32(l1) {
		b = j
		goto a
	}
	k = 15
	f = l1 & k
	if f != 0 {
		goto e
	}
	g = l0 & k
f:
	if f != 0 {
		goto g
	}
	e = l0 & -16
h:
	if e == 0 {
		goto c
	}
	l = 0
	if base.B2i32(e&896 == l)|base.B2i32(g == 8) == l {
		goto i
	}
	if e&512 == 0 {
		goto c
	}
	h = 0
	m.StepsLeft = a - 1
	Fn18325(m, h, 8192, 8732356, h)
	i = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(i, _consts[29]))
	if p != 0 {
		c = h
		goto b
	}
c:
	d = 1
	switch g - d {
	case 0:
		goto j
	case 1, 2, 3, 4, 5, 6, 7, 10, 11:
		c = d
		goto b
	case 8:
		goto k
	case 9:
		goto l
	default:
		b = j
	}
a:
	n = 0
	m.StepsLeft = a - 1
	Fn680(m, l2, b, n)
	i = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto d
	}
	c = n
b:
	m.StepsLeft = a
	return c
e:
	g = f
	goto f
g:
	e = l1 & 1008
	goto h
i:
	b = 8796189
	goto a
d:
	m.StepsLeft = a
	return 0
k:
	if l3 == 0 {
		c = d
		goto b
	}
	b = 8921372
	goto a
j:
	if l3 == 0 {
		c = d
		goto b
	}
	b = 8921311
	goto a
l:
	if l3 != 0 {
		c = d
		goto b
	}
	b = 8921248
	goto a
}
func Fn16160(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var A, c, B, C, d, l, D, E, F, G, H, I, f, J, n, o int32
	var g, e, h, i, p, q, j, r, s, t, u, v, w, K, x, L int32
	var y, N, O, z, k, P int32
	A = m.G0
	c = A - 16
	m.G0 = c
	B = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if B != 0 {
		goto d
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	l = d - 24
	D = *(*int32)(unsafe.Add(b, uint32(l)))
	if D == 0 {
		goto e
	}
	m.StepsLeft = a - 1
	H = Fn4540(m)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(b, uint32(l1))) = H
	f = d - 80
	m.StepsLeft = a - 1
	Fn738(m, l1, f)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	n = 8894989
	o = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	if o == 0 {
		goto f
	}
	g = f + 1
	e = n
	h = 5
	i = o
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	p = 0
	q = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if base.B2i32(h == p)|(base.B2i32(i != q)|base.B2i32(q == p)) != 0 {
		t = e
		u = i
		goto h
	}
	j = 1
	r = e + j
	s = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if s != 0 {
		g = g + j
		e = r
		h = h - j
		i = s
		goto g
	}
	t = r
	u = 0
h:
	v = t
	w = u
i:
	K = int32(*(*uint8)(unsafe.Add(b, uint32(v))))
	if w-K == 0 {
		goto c
	}
	x = *(*int32)(unsafe.Add(b, uint32(l)))
	L = *(*int32)(unsafe.Add(b, uint32(x)))
	y = *(*int32)(unsafe.Add(b, uint32(L)+36))
	if y == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	m.T0[y].(func(*base.Module, int32, int32, int32))(m, x, d-88, l1)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
c:
	O = *(*int32)(unsafe.Add(b, uint32(l1)))
	z = *(*int32)(unsafe.Add(b, uint32(O)+24))
	if 2 < z {
		goto b
	}
	k = z - 3
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if k == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn736(m, l1)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	k = k + 1
	goto j
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return
d:
	m.StepsLeft = a - 1
	Fn671(m)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C == 0 {
		goto b
	}
a:
	m.StepsLeft = a
	return
e:
	E = *(*int32)(unsafe.Add(b, uint32(d)+16))
	F = *(*int32)(unsafe.Add(b, uint32(E)+4))
	*(*int32)(unsafe.Add(b, uint32(c))) = F
	m.StepsLeft = a - 1
	Fn4505(m, 0, 8719778, c)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto b
f:
	v = n
	w = 0
	goto i
}
func Fn16172(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, d, h, y, i, q, z, A, r, B, c, C, D, s, E, F int32
	var t, e, G, H, u, j, v, k, l, n, f, w, o, p, I, J int32
	var g int32
	x = m.G0
	d = x - 16
	m.G0 = d
	if l2 != 0 {
		goto e
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = i - 24
	z = *(*int32)(unsafe.Add(a, uint32(q)))
	if z == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	c = Fn5022(m, 1, 96)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn99(m, c)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 12226520
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = E + 1
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 776
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = F
	t = i - 88
	e = 0
	m.StepsLeft = b - 1
	G = Fn16147(m, t, c+80, e, e, e, e)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G != 0 {
		g = c
		goto b
	}
	u = i - 80
	j = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	v = int32(*(*uint8)(unsafe.Add(a, _consts[115])))
	if base.B2i32(j == 0)|base.B2i32(j != v) != 0 {
		o = j
		p = v
		goto c
	}
	k = u + 1
	l = 8894990
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	f = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if f == 0 {
		o = f
		p = n
		goto c
	}
	w = 1
	if f == n {
		k = k + w
		l = l + w
		goto g
	}
	o = f
	p = n
c:
	if o-p != 0 {
		goto h
	}
d:
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = -1
	g = c
b:
	m.G0 = d + 16
	m.StepsLeft = b
	return g
e:
	h = 0
	m.StepsLeft = b - 1
	Fn4505(m, h, 8703483, h)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y == 0 {
		g = h
		goto b
	}
a:
	m.StepsLeft = b
	return 0
f:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(d))) = A
	r = 0
	m.StepsLeft = b - 1
	Fn4505(m, r, 8719778, d)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	g = r
	goto b
h:
	I = *(*int32)(unsafe.Add(a, uint32(q)))
	m.StepsLeft = b - 1
	Fn16197(m, I, t)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn16183(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var w, d, x, y, c, k, z, A, B, l, C, D, g, n, E, o int32
	var e, f, F, G, p, H, h, i, q, r, s, j, t, u, I, J int32
	var K, L, N, v int32
	_ = L
	w = m.G0
	d = w - 16
	m.G0 = d
	if l1 != 0 {
		goto d
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0-8)))
	k = c + 88
	z = *(*int32)(unsafe.Add(b, uint32(c)+100))
	if 1073741824 <= uint32(z) {
		goto e
	}
	l = *(*int32)(unsafe.Add(b, uint32(c)+112))
	if l != 0 {
		g = l
		goto b
	}
	m.StepsLeft = a - 1
	C = Fn4418(m, k)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	g = C
b:
	m.StepsLeft = a - 1
	n = Fn4568(m, g)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	o = 0
	e = o
	f = o
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	F = *(*int32)(unsafe.Add(b, uint32(c)+32))
	if F <= f {
		v = n
		goto c
	}
	G = *(*int32)(unsafe.Add(b, uint32(c)+28))
	p = *(*int32)(unsafe.Add(b, uint32(G+e)))
	H = *(*int32)(unsafe.Add(b, uint32(p)+12))
	if H == 11 {
		goto g
	}
h:
	m.StepsLeft = a - 1
	Fn16149(m, c, d, f, 0)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(b, uint32(c)+28))
	K = *(*int32)(unsafe.Add(b, uint32(J+e)))
	m.StepsLeft = a - 1
	L = Fn4572(m, n, K, d)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
i:
	e = e + 12
	f = f + 1
	goto f
c:
	m.G0 = d + 16
	m.StepsLeft = a
	return v
d:
	m.StepsLeft = a - 1
	x = Fn4474(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y == 0 {
		v = x
		goto c
	}
a:
	m.StepsLeft = a
	return 0
e:
	m.StepsLeft = a - 1
	A = Fn4416(m, k)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	g = A
	goto b
g:
	h = p + 16
	i = 8626853
	q = 11
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	r = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	s = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if r == s {
		goto k
	}
	u = r - s
l:
	if u == 0 {
		goto i
	}
	goto h
k:
	j = 1
	t = q - j
	if t != 0 {
		h = h + j
		i = i + j
		q = t
		goto j
	}
	u = 0
	goto l
}
func Fn16207(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, d, t, u, l, c, v, w, x, y, z, A, B, n, C, D int32
	var E, o, F, p, G, H, I, J, K, L, f, q, g, h, i, e int32
	var r, j, k, N int32
	_, _ = C, G
	s = m.G0
	d = s - 16
	m.G0 = d
	t = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if t != 0 {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(a, uint32(l-8)))
	v = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if v == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	z = Fn16208(m, c)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z != 0 {
		goto g
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	o = *(*int32)(unsafe.Add(a, uint32(E)+16))
	if o == 0 {
		goto h
	}
	m.StepsLeft = b - 1
	I = m.T0[o].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I != 0 {
		goto i
	}
	f = int32(*(*uint8)(unsafe.Add(a, uint32(c+32))))
	q = int32(*(*uint8)(unsafe.Add(a, _consts[115])))
	if base.B2i32(f == 0)|base.B2i32(f != q) != 0 {
		j = f
		k = q
		goto c
	}
	g = c + 33
	h = 8894990
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	e = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if e == 0 {
		j = e
		k = i
		goto c
	}
	r = 1
	if e == i {
		g = g + r
		h = h + r
		goto j
	}
	j = e
	k = i
c:
	if j-k != 0 {
		goto k
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = d + 16
	m.StepsLeft = b
	return
e:
	m.StepsLeft = b - 1
	Fn671(m)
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
	w = *(*int32)(unsafe.Add(a, uint32(l)+16))
	x = *(*int32)(unsafe.Add(a, uint32(w)+4))
	*(*int32)(unsafe.Add(a, uint32(d))) = x
	m.StepsLeft = b - 1
	Fn4505(m, 0, 8719778, d)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto b
g:
	B = *(*int32)(unsafe.Add(a, _consts[116]))
	n = 0
	m.StepsLeft = b - 1
	C = Fn528(m, B, n, 8564753, n)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto b
h:
	F = *(*int32)(unsafe.Add(a, _consts[116]))
	p = 0
	m.StepsLeft = b - 1
	G = Fn528(m, F, p, 8480855, p)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto b
i:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	L = K | 16
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(L)
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
k:
	m.StepsLeft = b - 1
	Fn16197(m, c, 0)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn16350(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, c, d, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w, x, y int32
	_, _ = t, v
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = e - 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = c
	if c == 0 {
		goto d
	}
e:
	m.StepsLeft = b
	return
d:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if d != 0 {
		goto f
	}
g:
	if l0 == 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+364))
	if uint32(h) <= uint32(l1) {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	if uint32(i) <= uint32(l1) {
		goto h
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	if uint32(l1) < uint32(k) {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	*(*int32)(unsafe.Add(a, uint32(l1))) = l
	*(*int32)(unsafe.Add(a, uint32(l0)+344)) = l1
	m.StepsLeft = b
	return
f:
	f = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.StepsLeft = b - 1
	m.T0[d].(func(*base.Module, int32))(m, f)
	a = m.M
	b = m.StepsLeft
	g = m.ExcPending
	if g == 0 {
		goto g
	}
a:
	m.StepsLeft = b
	return
b:
	p = *(*int32)(unsafe.Add(a, _consts[117]))
	if p != 0 {
		goto i
	}
j:
	x = *(*int32)(unsafe.Add(a, _consts[119]))
	m.StepsLeft = b - 1
	m.T0[x].(func(*base.Module, int32))(m, l1)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto e
c:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+536))
	if n == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn16238(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = b
	return
h:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	*(*int32)(unsafe.Add(a, uint32(l1))) = j
	*(*int32)(unsafe.Add(a, uint32(l0)+352)) = l1
	m.StepsLeft = b
	return
i:
	q = *(*int32)(unsafe.Add(a, _consts[118]))
	m.StepsLeft = b - 1
	r = m.T0[q].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = 13710252
	u = *(*int32)(unsafe.Add(a, _consts[120]))
	*(*int32)(unsafe.Add(a, _consts[120])) = u - r
	v = 13710288
	w = *(*int32)(unsafe.Add(a, _consts[121]))
	*(*int32)(unsafe.Add(a, _consts[121])) = w - 1
	goto j
}
func Fn16351(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, e, f, c, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w, x int32
	_, _ = s, u
	if l0 != 0 {
		goto d
	}
e:
	m.StepsLeft = b
	return
d:
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+17)))
	if d&144 == 0 {
		goto f
	}
g:
	m.StepsLeft = b - 1
	Fn16353(m, l0)
	a = m.M
	b = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
h:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if c == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+364))
	if uint32(g) <= uint32(l0) {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+356))
	if uint32(h) <= uint32(l0) {
		goto i
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+360))
	if uint32(l0) < uint32(j) {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+344))
	*(*int32)(unsafe.Add(a, uint32(l0))) = k
	*(*int32)(unsafe.Add(a, uint32(c)+344)) = l0
	m.StepsLeft = b
	return
f:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if e == 0 {
		goto h
	}
	goto g
a:
	m.StepsLeft = b
	return
b:
	o = *(*int32)(unsafe.Add(a, _consts[117]))
	if o != 0 {
		goto j
	}
k:
	w = *(*int32)(unsafe.Add(a, _consts[119]))
	m.StepsLeft = b - 1
	m.T0[w].(func(*base.Module, int32))(m, l0)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto e
c:
	l = *(*int32)(unsafe.Add(a, uint32(c)+536))
	if l == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn16238(m, c, l0)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = b
	return
i:
	i = *(*int32)(unsafe.Add(a, uint32(c)+352))
	*(*int32)(unsafe.Add(a, uint32(l0))) = i
	*(*int32)(unsafe.Add(a, uint32(c)+352)) = l0
	m.StepsLeft = b
	return
j:
	p = *(*int32)(unsafe.Add(a, _consts[118]))
	m.StepsLeft = b - 1
	q = m.T0[p].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = 13710252
	t = *(*int32)(unsafe.Add(a, _consts[120]))
	*(*int32)(unsafe.Add(a, _consts[120])) = t - q
	u = 13710288
	v = *(*int32)(unsafe.Add(a, _consts[121]))
	*(*int32)(unsafe.Add(a, _consts[121])) = v - 1
	goto k
}
func Fn16354(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, d, n, g, h, o, p, i, q, r, s, t, j, u, e, f int32
	var v, w, k, x, y, z, A, l int32
	c = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+16)))
	if c&18 != 0 {
		goto e
	}
	k = 514
	if c&k != k {
		goto a
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+18)))
	if x != 1 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b
	return y
b:
	m.StepsLeft = b
	return l
e:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c&1024 == 0 {
		e = c
		f = d
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = n + d
	if g <= 0 {
		goto f
	}
	h = g
g:
	m.StepsLeft = b - 1
	o = Fn16296(m, l0, h, 1)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto d
	}
	if o != 0 {
		l = 0
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	if i != 0 {
		goto h
	}
i:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = s + t
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = j
	u = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+16)))
	e = u & -1537
	f = j
c:
	v = e | 16
	*(*uint16)(unsafe.Add(a, uint32(l0)+16)) = uint16(v)
	if f == 0 {
		goto j
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b
	return w
f:
	if c&16 == 0 {
		e = c
		f = d
		goto c
	}
	h = 1
	goto g
d:
	m.StepsLeft = b
	return 0
h:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	base.MemoryFill(m, q+r, int32(0), i)
	goto i
j:
	m.StepsLeft = b
	return 0
a:
	if c&1 != 0 {
		goto k
	}
	m.StepsLeft = b - 1
	z = Fn16251(m, l0, 1)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto d
	}
	l = z
	goto b
k:
	m.StepsLeft = b
	return 0
}
func Fn16383(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, g, p, h, i, q, c, e, r, s, j, t, u, v, d, k int32
	var l, n, w, x, y, o int32
	f = 12233760
	if l0 == 0 {
		c = f
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if g == 0 {
		goto c
	}
	p = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+144)))
	if uint32(p) <= uint32(l1) {
		goto c
	}
	c = g + l1*40
b:
	e = int32(*(*uint16)(unsafe.Add(a, uint32(c)+16)))
	if e&2 == 0 {
		goto d
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(c)+18)))
	if r != 1 {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+12))
	d = s
a:
	if l0 != 0 {
		goto g
	}
h:
	m.StepsLeft = b
	return d
c:
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = 25
	*(*int32)(unsafe.Add(a, uint32(h)+64)) = i
	m.StepsLeft = b - 1
	Fn16303(m, h, i)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q == 0 {
		c = f
		goto b
	}
e:
	m.StepsLeft = b
	return 0
d:
	if e&16 != 0 {
		goto i
	}
	if e&1 != 0 {
		d = 0
		goto a
	}
	m.StepsLeft = b - 1
	u = Fn16357(m, c, 1)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto e
	}
	d = u
	goto a
i:
	j = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if e&1024 == 0 {
		d = j
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	d = t + j
	goto a
g:
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if l == 0 {
		goto j
	}
f:
	m.StepsLeft = b - 1
	x = Fn16294(m, k, l)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto e
	}
	o = x
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = o
	goto h
j:
	n = 0
	w = int32(*(*uint8)(unsafe.Add(a, uint32(k)+83)))
	if w == n {
		o = n
		goto k
	}
	goto f
	goto f
}
func Fn16472(m *base.Module, l0 int32, l1 int64) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, c, e, t, u, f, v, d, g, h, i, j, k, w, x, y int32
	var l, n, z, o int32
	var p, q, A, r int64
	s = m.G0
	c = s - 32
	m.G0 = c
	e = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if 0 < e {
		goto b
	}
	r = l1
c:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+12))
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = *(*int32)(unsafe.Add(a, _consts[122]))
	m.StepsLeft = b - 1
	f = m.T0[u].(func(*base.Module, int32, int64) int32)(m, t, r)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, _consts[44]))
	if 0 <= f {
		goto e
	}
	if d == 27 {
		goto d
	}
e:
	if f == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = d
	g = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	h = *(*int32)(unsafe.Add(a, _consts[123]))
	if h == 0 {
		goto g
	}
	j = h
h:
	if uint32(d) <= 76 {
		goto i
	}
	k = 0
j:
	w = int32(*(*uint16)(unsafe.Add(a, uint32(k<<1)+uint32(_consts[124]))))
	x = *(*int32)(unsafe.Add(a, uint32(j)+20))
	m.StepsLeft = b - 1
	y = Fn18481(m, w+12303128, x)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c+16))) = y
	if g != 0 {
		goto k
	}
	l = 8993003
l:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 8650219
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(c))) = 45897
	n = 1546
	m.StepsLeft = b - 1
	Fn16233(m, n, 8515028, c)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	o = n
m:
	m.G0 = c + 32
	m.StepsLeft = b
	return o
b:
	p = base.I64_extend_i32_u(e)
	q = l1 + p - 1
	A = base.I64_rem_s(q, p)
	r = q - A
	goto c
a:
	m.StepsLeft = b
	return 0
f:
	o = 0
	goto m
g:
	i = 30490640
	*(*int32)(unsafe.Add(a, _consts[123])) = i
	j = i
	goto h
i:
	k = d
	goto j
k:
	l = g
	goto l
}
func Fn16493(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var b, j, g, p, q, k, r, l, s, t, e int32
	var d, n, u, h, o, i, v, f int64
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if j&4 != 0 {
		goto c
	}
	d = l3 + base.I64_extend_i32_s(l2)
	n = *(*int64)(unsafe.Add(a, uint32(b)))
	if n < d {
		goto d
	}
e:
	if l2 != 0 {
		goto f
	}
g:
	e = 0
a:
	m.StepsLeft = c
	return e
c:
	m.StepsLeft = c
	return 778
d:
	u = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if u < d {
		goto h
	}
	f = n
i:
	if l3 <= f {
		goto b
	}
	l = base.I32_wrap_i64(l3 - f)
	if l == 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+24))
	base.MemoryFill(m, s+base.I32_wrap_i64(f), int32(0), l)
b:
	*(*int64)(unsafe.Add(a, uint32(b))) = d
	goto e
h:
	g = 13
	if j&2 == 0 {
		e = g
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if 0 < p {
		e = g
		goto a
	}
	h = *(*int64)(unsafe.Add(a, uint32(b)+16))
	if h < d {
		e = g
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+24))
	o = d << 1
	if o < h {
		goto j
	}
	i = h
k:
	m.StepsLeft = c - 1
	k = Fn16246(m, q, i)
	a = m.M
	c = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto l
	}
	if k == 0 {
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	v = *(*int64)(unsafe.Add(a, uint32(b)))
	f = v
	goto i
j:
	i = o
	goto k
l:
	m.StepsLeft = c
	return 0
m:
	m.StepsLeft = c
	return 3082
f:
	t = *(*int32)(unsafe.Add(a, uint32(b)+24))
	base.MemoryCopy(m, t+base.I32_wrap_i64(l3), l1, l2)
	goto g
}
func Fn16534(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, g, k, h, l, o, c, p, e, q, r, s, t, i, n, u int32
	var d, v, f, w, x, y, z int32
	j = 0
	g = int32(*(*int8)(unsafe.Add(a, uint32(l0)+68)))
	if j <= g {
		goto b
	}
c:
	m.StepsLeft = b
	return
b:
	if g != 0 {
		goto d
	}
e:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	d = *(*int32)(unsafe.Add(a, uint32(u)+72))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(d)+28)))
	if v&32 != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn16289(m, d)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
g:
	z = 255
	*(*uint8)(unsafe.Add(a, uint32(l0)+68)) = uint8(z)
	goto c
d:
	k = g
	h = l0 + 120
	l = j
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = *(*int32)(unsafe.Add(a, uint32(h)))
	c = *(*int32)(unsafe.Add(a, uint32(o)+72))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(c)+28)))
	if p&32 != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn16289(m, c)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+68)))
	i = t
j:
	n = l + 1
	if n < base.I32_extend8_s(i) {
		k = i
		h = h + 4
		l = n
		goto h
	}
	goto e
i:
	e = *(*int32)(unsafe.Add(a, uint32(c)+20))
	q = *(*int32)(unsafe.Add(a, uint32(e)+144))
	*(*int32)(unsafe.Add(a, uint32(e)+144)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = q
	r = *(*int32)(unsafe.Add(a, uint32(e)+128))
	*(*int32)(unsafe.Add(a, uint32(e)+128)) = r - 1
	i = k
	goto j
a:
	m.StepsLeft = b
	return
f:
	f = *(*int32)(unsafe.Add(a, uint32(d)+20))
	w = *(*int32)(unsafe.Add(a, uint32(f)+144))
	*(*int32)(unsafe.Add(a, uint32(f)+144)) = d
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = w
	x = *(*int32)(unsafe.Add(a, uint32(f)+128))
	*(*int32)(unsafe.Add(a, uint32(f)+128)) = x - 1
	goto g
}
func Fn16574(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var d, g, h, i, b, j, k, l, n, o, p, q, r, f, e, s int32
	var t, u int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+17)))
	if g&144 == 0 {
		goto d
	}
e:
	m.StepsLeft = c - 1
	Fn16353(m, l0)
	a = m.M
	c = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
f:
	m.StepsLeft = c - 1
	b = Fn16258(m, d, 32)
	a = m.M
	c = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if b == 0 {
		goto g
	}
	if d == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)+368))
	if uint32(k) <= uint32(b) {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)+356))
	if uint32(l) <= uint32(b) {
		f = 128
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(d)+360))
	if uint32(b) < uint32(n) {
		goto b
	}
	o = int32(*(*uint16)(unsafe.Add(a, uint32(d)+318)))
	f = o
c:
	e = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	s = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+26)) = uint16(s)
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 10744
	t = 4112
	*(*uint16)(unsafe.Add(a, uint32(l0)+16)) = uint16(t)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 32
	u = int32(uint32(f+1048544) >> 4)
	*(*uint16)(unsafe.Add(a, uint32(b)+24)) = uint16(u)
	m.StepsLeft = c
	return e
d:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if h == 0 {
		goto f
	}
	goto e
a:
	m.StepsLeft = c
	return 0
g:
	m.StepsLeft = c
	return 7
b:
	p = *(*int32)(unsafe.Add(a, _consts[118]))
	m.StepsLeft = c - 1
	q = m.T0[p].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	c = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	f = q
	goto c
}
func Fn16613(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, g, c, h, i, j, k, l, n, o, p, q int32
	var r, s, t, u, v, w, x, y, z, e, f int64
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if uint32((d-1)&255) <= 5 {
		goto a
	}
	if d&254 != 8 {
		goto b
	}
	e = base.I64_extend_i32_u(d - 8)
c:
	f = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if e < f {
		goto d
	}
	if f < e {
		goto e
	}
	j = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+20)))
	if 2 <= uint32(j) {
		goto f
	}
	n = 1
	*(*uint8)(unsafe.Add(a, uint32(l2)+26)) = uint8(n)
	o = int32(*(*int8)(unsafe.Add(a, uint32(l2)+22)))
	m.StepsLeft = b
	return o
b:
	m.StepsLeft = b - 1
	p = Fn16586(m, l0, l1, l2, 0)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto g
	}
	m.StepsLeft = b
	return p
a:
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	c = l1 + g&63
	r = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	s = int64(*(*uint8)(unsafe.Add(a, uint32(c))))
	t = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	u = int64(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	v = int64(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	w = int64(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	x = int64(*(*uint8)(unsafe.Add(a, uint32(c)+6)))
	y = int64(*(*uint8)(unsafe.Add(a, uint32(c)+7)))
	z = int64(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[125]))))
	e = (r<<48 | s<<56 | t<<40 | u<<32 | v<<24 | w<<16 | x<<8 + y) >> (uint(z) % 64)
	goto c
d:
	h = int32(*(*int8)(unsafe.Add(a, uint32(l2)+24)))
	m.StepsLeft = b
	return h
e:
	i = int32(*(*int8)(unsafe.Add(a, uint32(l2)+25)))
	m.StepsLeft = b
	return i
f:
	m.StepsLeft = b - 1
	k = Fn16586(m, l0, l1, l2, 1)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		m.StepsLeft = b
		return k
	}
g:
	m.StepsLeft = b
	return 0
}
func Fn16713(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, p, F, q, r, i, s, j, t, G, k, c, d, u, H, I int32
	var f, v, w, J, K, L, N, O, P, l, x, Q, R, S, T, e int32
	var n, g, U, y, z, A, o, V, B, W, X, Y, Z, C, aa, D int32
	var ab, ac, ad, ae, E int32
	_, _ = X, ac
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	p = Fn16700(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto c
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+35)))
	r = 0
	if q|base.B2i32(p <= r) == r {
		goto g
	}
h:
	if l1 == 0 {
		goto d
	}
	if q != 0 {
		goto i
	}
	D = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = D
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	ac = Fn16299(m, ab, 8806922, -1, D, -1)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto c
	}
d:
	m.StepsLeft = b - 1
	Fn16702(m, l0)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto c
	}
	E = 1
j:
	m.StepsLeft = b
	return E
c:
	m.StepsLeft = b
	return 0
g:
	i = p - 1
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = 1
	j = i + s
	t = int32(*(*uint8)(unsafe.Add(a, uint32(i+h+s))))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(t)+uint32(_consts[126]))))
	if G != 0 {
		i = j
		goto k
	}
	if t == 0 {
		goto l
	}
	k = j + h
	c = 0
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = k + c
	u = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	switch u - 9 {
	case 0, 1, 2, 3, 4, 23:
		goto m
	case 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37:
		goto a
	case 38:
		goto n
	default:
	}
	switch u - 194 {
	case 0:
		goto o
	default:
	case 31:
		goto p
	case 32:
		goto q
	case 33:
		goto r
	case 45:
		goto s
	}
a:
	o = c + j
	V = int32(*(*uint8)(unsafe.Add(a, uint32(h+o))))
	if V != 0 {
		goto t
	}
	Z = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+37)) = uint8(Z)
	C = 0
	if C < o {
		E = C
		goto j
	}
	goto h
l:
	m.StepsLeft = b
	return 0
u:
	e = c + 2
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = k + e
	g = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if g != 226 {
		goto w
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(n+1))))
	if U != 128 {
		goto e
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(n+2))))
	if y&254 == 168 {
		goto x
	}
e:
	e = e + 1
	goto v
o:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(d+1))))
	if T != 160 {
		goto a
	}
	c = c + 2
	goto b
p:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(d+1))))
	if R != 154 {
		goto a
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(d+2))))
	if S != 128 {
		goto a
	}
	c = c + 3
	goto b
q:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(d+1))))
	switch P - 128 {
	case 0:
		goto y
	case 1:
		goto z
	default:
		goto a
	}
r:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(d+1))))
	if N != 128 {
		goto a
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(d+2))))
	if O != 128 {
		goto a
	}
	c = c + 3
	goto b
s:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(d+1))))
	if K != 187 {
		goto a
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(d+2))))
	if L != 191 {
		goto a
	}
	c = c + 3
	goto b
n:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(d+1))))
	switch H - 42 {
	case 0:
		goto A
	default:
		goto a
	case 5:
		goto u
	}
m:
	c = c + 1
	goto b
A:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(d+2))))
	if I == 0 {
		goto a
	}
	f = c + 4
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = k + f
	w = int32(*(*uint8)(unsafe.Add(a, uint32(v-1))))
	if w != 47 {
		goto C
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(v-2))))
	if J == 42 {
		c = f
		goto b
	}
D:
	f = f + 1
	goto B
C:
	if w == 0 {
		goto a
	}
	goto D
z:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(d+2))))
	if Q != 159 {
		goto a
	}
	c = c + 3
	goto b
y:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(d+2))))
	if 0 <= base.I32_extend8_s(l) {
		goto a
	}
	if 139 <= uint32(l) {
		goto E
	}
F:
	c = c + 3
	goto b
E:
	x = l - 168
	if base.B2i32(7 < uint32(x))|base.B2i32(int32(1)<<(uint(x)%32)&131 == 0) != 0 {
		goto a
	}
	goto F
f:
	c = A + base.B2i32(z != 0)
	goto b
x:
	z = y
	A = e + 2
	goto f
w:
	if base.B2i32(int32(1)<<(uint(g)%32)&9217 == 0)|base.B2i32(13 < uint32(g)) != 0 {
		goto e
	}
	z = g
	A = e
	goto f
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = o
	if l1 == 0 {
		goto d
	}
	B = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = B
	W = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	X = Fn16299(m, W, 8806922, -1, B, -1)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto c
	}
	goto d
i:
	m.StepsLeft = b - 1
	Fn16364(m, l1)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto c
	}
	goto d
	goto d
}
func Fn16720(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var h, E, g, F, d, s, t, i, u, G, j, H, k, e, v, w int32
	var I, x, y, l, J, K, L, z, A, b, N, O, P, Q, R, S int32
	var T, n, o, p, U, q, V, r, W, f, X, Y, Z, aa int32
	var B, C, D int64
	h = 0
	E = m.G0
	g = E - 16
	m.G0 = g
	F = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d
	if uint32(d) <= uint32(l1) {
		f = h
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(s+l1))))
	i = int32(uint32(t) >> 4)
	if 192 <= uint32(t) {
		goto g
	}
	j = i
	B = 1
h:
	C = base.I64_extend_i32_u(l1) + base.I64_extend_i32_u(j)&255 + B
	if uint64(base.I64_extend_i32_u(d)) < uint64(C) {
		goto i
	}
j:
	f = j
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = F
	X = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	m.StepsLeft = c - 1
	Y = Fn16726(m, l0, l1, f+X)
	a = m.M
	c = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto k
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = Y + aa
	m.G0 = g + 16
	m.StepsLeft = c
	return
l:
	k = g + 12
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	switch i - 13 {
	case 0:
		goto m
	case 1:
		goto n
	default:
	}
	z = l1 + 8
	if uint32(e) <= uint32(z) {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = A + l1
	N = int32(*(*uint8)(unsafe.Add(a, uint32(b+1))))
	if N != 0 {
		goto b
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(b+2))))
	if O != 0 {
		goto b
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(b+3))))
	if P != 0 {
		goto b
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(b+4))))
	if Q != 0 {
		r = 0
		goto d
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b+6))))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(b+5))))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(b+7))))
	n = R<<16 | S<<24 | T<<8
	o = z + A
	p = 9
e:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	q = n | U
	D = base.I64_extend_i32_u(p) + (base.I64_extend_i32_u(q) + base.I64_extend_i32_u(l1))
	if uint64(D) <= uint64(base.I64_extend_i32_u(e)) {
		r = q
		goto d
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if uint64(base.I64_extend_i32_u(e-V)) < uint64(D) {
		goto c
	}
	r = q
d:
	*(*int32)(unsafe.Add(a, uint32(k))) = r
f:
	W = *(*int32)(unsafe.Add(a, uint32(g)+12))
	f = W
	goto a
g:
	if i != 12 {
		goto l
	}
	u = l1 + 1
	if uint32(d) <= uint32(u) {
		f = h
		goto a
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(u+s))))
	j = G
	B = 2
	goto h
i:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if uint64(base.I64_extend_i32_u(d-H)) < uint64(C) {
		f = h
		goto a
	}
	goto j
b:
	*(*int32)(unsafe.Add(a, uint32(k))) = 0
	goto f
c:
	*(*int32)(unsafe.Add(a, uint32(k))) = 0
	goto f
n:
	x = l1 + 4
	if uint32(e) <= uint32(x) {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	l = y + l1
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l+2))))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l+1))))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l+3))))
	n = J<<16 | K<<24 | L<<8
	o = x + y
	p = 5
	goto e
m:
	v = l1 + 2
	if uint32(e) <= uint32(v) {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l1+w+1))))
	n = I << 8
	o = v + w
	p = 3
	goto e
k:
	m.StepsLeft = c
	return
}
func Fn16739(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, e, c, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w int32
	_, _ = r, t
	if l0 != 0 {
		goto d
	}
e:
	m.StepsLeft = b
	return
d:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if 2 <= uint32(d) {
		goto f
	}
	m.StepsLeft = b - 1
	Fn16702(m, l0)
	a = m.M
	b = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+364))
	if uint32(f) <= uint32(l0) {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+356))
	if uint32(g) <= uint32(l0) {
		goto g
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+360))
	if uint32(l0) < uint32(i) {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+344))
	*(*int32)(unsafe.Add(a, uint32(l0))) = j
	*(*int32)(unsafe.Add(a, uint32(c)+344)) = l0
	m.StepsLeft = b
	return
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = d - 1
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
b:
	n = *(*int32)(unsafe.Add(a, _consts[117]))
	if n != 0 {
		goto h
	}
i:
	v = *(*int32)(unsafe.Add(a, _consts[119]))
	m.StepsLeft = b - 1
	m.T0[v].(func(*base.Module, int32))(m, l0)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto e
c:
	k = *(*int32)(unsafe.Add(a, uint32(c)+536))
	if k == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn16238(m, c, l0)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = b
	return
g:
	h = *(*int32)(unsafe.Add(a, uint32(c)+352))
	*(*int32)(unsafe.Add(a, uint32(l0))) = h
	*(*int32)(unsafe.Add(a, uint32(c)+352)) = l0
	m.StepsLeft = b
	return
h:
	o = *(*int32)(unsafe.Add(a, _consts[118]))
	m.StepsLeft = b - 1
	p = m.T0[o].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = 13710252
	s = *(*int32)(unsafe.Add(a, _consts[120]))
	*(*int32)(unsafe.Add(a, _consts[120])) = s - p
	t = 13710288
	u = *(*int32)(unsafe.Add(a, _consts[121]))
	*(*int32)(unsafe.Add(a, _consts[121])) = u - 1
	goto i
}
func Fn16785(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, i, j, k, l, n, o, c, p, q, r, e, s, t, f int32
	var d int64
	_, _ = k, n
	if l1 != 0 {
		goto c
	}
	f = l2
d:
	m.StepsLeft = b
	return f
c:
	if l2 == 0 {
		goto e
	}
	g = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if (g|h)&536870923 != 536870912 {
		goto b
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+242)))
	if 1 < uint32(i) {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	k = Fn16850(m, l0, 10780, l1)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	n = Fn16850(m, l0, 10780, l2)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	c = Fn16258(m, j, 52)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if c == 0 {
		goto f
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(c))) = d
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = d
	q = 65535
	*(*uint16)(unsafe.Add(a, uint32(c)+34)) = uint16(q)
	r = 156
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(r)
	e = 1
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 545261568
	*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(e)
	m.StepsLeft = b
	return c
e:
	m.StepsLeft = b
	return l1
b:
	m.StepsLeft = b - 1
	s = Fn16748(m, l0, 44, l1, l2)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t == 0 {
		f = s
		goto d
	}
a:
	m.StepsLeft = b
	return 0
f:
	m.StepsLeft = b
	return 0
}
func Fn16836(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var h, b, i, j, k, l, n, e, f, g, o, p, q, r int32
	var c int64
	_ = q
	h = m.G0
	b = h - 96
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+76)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+84)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	if l1 != 0 {
		goto c
	}
	f = l2
d:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = f | 65536
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b
	g = b + 60
	m.StepsLeft = d - 1
	o = Fn16819(m, g, l3)
	a = m.M
	d = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o|1 == 0 {
		goto e
	}
b:
	m.G0 = b + 96
	m.StepsLeft = d
	return
c:
	*(*int32)(unsafe.Add(a, uint32(b))) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	j = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	l = *(*int32)(unsafe.Add(a, uint32(k)+16))
	n = *(*int32)(unsafe.Add(a, uint32(l)+28))
	if j == n {
		goto f
	}
	e = l2 | 262144
g:
	f = e
	goto d
f:
	e = l2
	goto g
a:
	m.StepsLeft = d
	return
e:
	m.StepsLeft = d - 1
	q = Fn16818(m, g, 0)
	a = m.M
	d = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn16837(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, o, p, q, r, s, c, i, t, u, e, j, k, v, f, l int32
	var g, w, x, y, z, d, n int32
	_ = x
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if h == 0 {
		goto b
	}
	c = h
c:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	if i == 0 {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	u = *(*int32)(unsafe.Add(a, uint32(t)+16))
	e = u + 12
	j = -1
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = j + 1
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	if i != v {
		e = e + 16
		j = k
		goto e
	}
	f = k
f:
	if c != 0 {
		goto g
	}
h:
	m.StepsLeft = b
	return
b:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if o == 0 {
		goto i
	}
j:
	m.StepsLeft = b - 1
	r = Fn16397(m, l0)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	c = r
	goto c
i:
	p = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+27)))
	q = p | 128
	*(*uint16)(unsafe.Add(a, uint32(l0)+27)) = uint16(q)
	goto j
a:
	m.StepsLeft = b
	return
d:
	f = -32768
	goto f
g:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	g = *(*int32)(unsafe.Add(a, uint32(c)+108))
	w = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if !(w <= g) {
		*(*int32)(unsafe.Add(a, uint32(c)+108)) = g + 1
		z = *(*int32)(unsafe.Add(a, uint32(c)+104))
		d = z + g*20
		n = 0
		*(*int32)(unsafe.Add(a, uint32(d)+16)) = n
		*(*int32)(unsafe.Add(a, uint32(d)+12)) = n
		*(*int32)(unsafe.Add(a, uint32(d)+8)) = f
		*(*int32)(unsafe.Add(a, uint32(d)+4)) = l
		*(*int32)(unsafe.Add(a, uint32(d))) = 148
		goto h
	}
	m.StepsLeft = b - 1
	x = Fn16410(m, c, 148, l, f, 0)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	m.StepsLeft = b
	return
}
func Fn16852(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, r, f, c, F, G, g, s, h, i, j, t, H, I, u, J int32
	var K, v, L, w, x, y, k, d, N, O, l, z, n, o, p, A int32
	var P, Q, B, R, S, C, T, U, V, D, e, E int32
	q = 0
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	if q < r {
		goto f
	}
g:
	m.StepsLeft = b
	return 0
f:
	f = q
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c = l1 + 8 + f*48
	if c == l0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	G = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if F != G {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+4))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if s == 0 {
		goto i
	}
	if g == 0 {
		goto b
	}
	h = g
	i = s
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if j == t {
		goto k
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[127]))))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(t)+uint32(_consts[127]))))
	if H != I {
		goto b
	}
l:
	u = 1
	h = h + u
	i = i + u
	goto j
a:
	E = f + 1
	if E != r {
		f = E
		goto h
	}
	goto g
b:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(c)+13)))
	if J&4 == 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)+44))
	v = *(*int32)(unsafe.Add(a, uint32(K)))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(v)+5)))
	if L&8 == 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(v)+24))
	x = 0
	y = *(*int32)(unsafe.Add(a, uint32(w)))
	if x < y {
		goto m
	}
n:
	e = 0
e:
	if e == 0 {
		goto a
	}
	m.StepsLeft = b
	return 1
i:
	if g != 0 {
		goto b
	}
	m.StepsLeft = b
	return 1
k:
	if j != 0 {
		goto l
	}
	m.StepsLeft = b
	return 1
m:
	k = x
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = w + 8 + k*48
	if d == l0 {
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	O = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if N != O {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)+4))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if z == 0 {
		goto p
	}
	if l == 0 {
		goto d
	}
	n = l
	o = z
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if p == A {
		goto r
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(p)+uint32(_consts[127]))))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(A)+uint32(_consts[127]))))
	if P != Q {
		goto d
	}
s:
	B = 1
	n = n + B
	o = o + B
	goto q
c:
	D = k + 1
	if D != y {
		k = D
		goto o
	}
	goto n
d:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(d)+13)))
	if R&4 == 0 {
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(d)+44))
	C = *(*int32)(unsafe.Add(a, uint32(S)))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(C)+5)))
	if T&8 == 0 {
		goto c
	}
	U = *(*int32)(unsafe.Add(a, uint32(C)+24))
	m.StepsLeft = b - 1
	V = Fn16852(m, l0, U)
	a = m.M
	b = m.StepsLeft
	if V == 0 {
		goto c
	}
	e = 1
	goto e
p:
	if l != 0 {
		goto d
	}
	e = 1
	goto e
r:
	if p != 0 {
		goto s
	}
	e = 1
	goto e
}
func Fn16854(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, c, d, e, h, l, n, o, p, i, f, q, r, s, t, u int32
	var v, w, j, g, x, y, z, A int32
	k = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+5)))
	if k&320 != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	if c == 0 {
		goto a
	}
	d = int32(*(*int16)(unsafe.Add(a, uint32(l1)+34)))
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = *(*int32)(unsafe.Add(a, uint32(e)))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if l != 169 {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if u <= d {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+36))
	w = *(*int32)(unsafe.Add(a, uint32(v+d*24)))
	if w != l1 {
		goto a
	}
	j = 0
	m.StepsLeft = b - 1
	g = Fn16828(m, h, l1, j, j)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	if g == 0 {
		goto a
	}
	m.StepsLeft = b - 1
	y = Fn16850(m, e, 10780, g)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	if y == 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(A+d*24))) = g
a:
	m.StepsLeft = b
	return 0
c:
	n = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if n <= d {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+24))
	p = *(*int32)(unsafe.Add(a, uint32(o+d*20)+4))
	if p != l1 {
		goto a
	}
	i = 0
	m.StepsLeft = b - 1
	f = Fn16828(m, h, l1, i, i)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	if f == 0 {
		goto a
	}
	m.StepsLeft = b - 1
	r = Fn16850(m, e, 10780, f)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	if r == 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(t+d*20)+4)) = f
	m.StepsLeft = b
	return 0
b:
	m.StepsLeft = b
	return 0
}
func Fn16892(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, g, c, h, n, i, o, d, p, q, r, s, j, t, u, e int32
	var v, w, k, x, y, z, A, B, C, f, D int32
	l = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	g = 1
	if l|base.B2i32(uint32(g) < uint32(l1-g)) != 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(h)+83)))
	if n != 0 {
		goto a
	}
	i = l3 * 20
	o = *(*int32)(unsafe.Add(a, uint32(c)+104))
	d = i + o
	p = int32(*(*int8)(unsafe.Add(a, uint32(d)+1)))
	q = *(*int32)(unsafe.Add(a, uint32(d)+16))
	m.StepsLeft = b - 1
	Fn16414(m, h, p, q)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 0
	s = 191
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(s)
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(j)+83)))
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+104))
	e = u + i
	v = int32(*(*uint8)(unsafe.Add(a, uint32(e+20))))
	if v != 192 {
		goto a
	}
	w = int32(*(*int8)(unsafe.Add(a, uint32(e+21))))
	k = e + 36
	x = *(*int32)(unsafe.Add(a, uint32(k)))
	m.StepsLeft = b - 1
	Fn16414(m, j, w, x)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = 0
	z = 191
	*(*uint16)(unsafe.Add(a, uint32(e+20))) = uint16(z)
a:
	if l1 != 2 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(A)+83)))
	if B == 0 {
		goto d
	}
	f = 13710664
e:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 1
	D = 76
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(D)
b:
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b
	return
d:
	C = *(*int32)(unsafe.Add(a, uint32(c)+104))
	f = C + l3*20
	goto e
}
func Fn16896(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var b, d, e, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w, x int32
	_, _ = q, s
	b = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if l0 == 0 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+364))
	if uint32(e) <= uint32(b) {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	if uint32(f) <= uint32(b) {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	if uint32(b) < uint32(h) {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	*(*int32)(unsafe.Add(a, uint32(l0)+344)) = b
a:
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = 0
	w = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+13)))
	x = w & 65531
	*(*uint16)(unsafe.Add(a, uint32(l1)+13)) = uint16(x)
	m.StepsLeft = c
	return d
c:
	l = *(*int32)(unsafe.Add(a, _consts[117]))
	if l != 0 {
		goto f
	}
g:
	u = *(*int32)(unsafe.Add(a, _consts[119]))
	m.StepsLeft = c - 1
	m.T0[u].(func(*base.Module, int32))(m, b)
	a = m.M
	c = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	goto a
d:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+536))
	if j == 0 {
		goto c
	}
	m.StepsLeft = c - 1
	Fn16238(m, l0, b)
	a = m.M
	c = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	goto a
e:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+352)) = b
	goto a
b:
	m.StepsLeft = c
	return 0
f:
	n = *(*int32)(unsafe.Add(a, _consts[118]))
	m.StepsLeft = c - 1
	o = m.T0[n].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	c = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	q = 13710252
	r = *(*int32)(unsafe.Add(a, _consts[120]))
	*(*int32)(unsafe.Add(a, _consts[120])) = r - o
	s = 13710288
	t = *(*int32)(unsafe.Add(a, _consts[121]))
	*(*int32)(unsafe.Add(a, _consts[121])) = t - 1
	goto g
}
func Fn16922(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, i, f, j, k, l, c, n, g, o, p, q, r, d, s, t int32
	var u, v, w, x int32
	var h int64
	_, _, _ = j, p, w
	e = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if i <= e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = e + 1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	c = l + e*20
	h = 0
	*(*int64)(unsafe.Add(a, uint32(c)+1)) = h
	n = 84
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(n)
	*(*int64)(unsafe.Add(a, uint32(c)+9)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
d:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if o <= g {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = g + 1
	r = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	d = r + g*20
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 1
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(d))) = 85
f:
	m.StepsLeft = b - 1
	Fn16944(m, l0, 1)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(t)+83)))
	if u == 0 {
		goto g
	}
b:
	m.StepsLeft = b
	return
c:
	f = 0
	m.StepsLeft = b - 1
	j = Fn16410(m, l0, 84, f, f, f)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		goto d
	}
a:
	m.StepsLeft = b
	return
e:
	m.StepsLeft = b - 1
	p = Fn16410(m, l0, 85, l1, 1, 0)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto f
g:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	m.StepsLeft = b - 1
	w = Fn16363(m, v, l2, -1, 0)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn16923(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, e, f, g, c, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w, x, y, z int32
	_, _, _ = f, u, w
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e = *(*int32)(unsafe.Add(a, uint32(d)+28))
	m.StepsLeft = b - 1
	f = Fn16443(m, e+40, l1+104, 0)
	a = m.M
	b = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if c != 0 {
		goto c
	}
d:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+364))
	if uint32(i) <= uint32(l1) {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	if uint32(j) <= uint32(l1) {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	if uint32(l1) < uint32(l) {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	*(*int32)(unsafe.Add(a, uint32(l1))) = n
	*(*int32)(unsafe.Add(a, uint32(l0)+344)) = l1
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	Fn16416(m, l0, c)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	goto d
b:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+536))
	if o != 0 {
		goto f
	}
	q = *(*int32)(unsafe.Add(a, _consts[117]))
	if q != 0 {
		goto g
	}
h:
	y = *(*int32)(unsafe.Add(a, _consts[119]))
	m.StepsLeft = b - 1
	m.T0[y].(func(*base.Module, int32))(m, l1)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	m.StepsLeft = b
	return
e:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	*(*int32)(unsafe.Add(a, uint32(l1))) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+352)) = l1
	m.StepsLeft = b
	return
f:
	m.StepsLeft = b - 1
	Fn16238(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = b
	return
g:
	r = *(*int32)(unsafe.Add(a, _consts[118]))
	m.StepsLeft = b - 1
	s = m.T0[r].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = 13710252
	v = *(*int32)(unsafe.Add(a, _consts[120]))
	*(*int32)(unsafe.Add(a, _consts[120])) = v - s
	w = 13710288
	x = *(*int32)(unsafe.Add(a, _consts[121]))
	*(*int32)(unsafe.Add(a, _consts[121])) = x - 1
	goto h
}
func Fn16945(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, k, h, l, n, o, d, e, p, q, r, s, i, t, f, u int32
	var j, v, w, x, g int32
	_ = v
	if l1 != 0 {
		goto b
	}
c:
	m.StepsLeft = b
	return
b:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if k <= c {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = c + 1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	d = o + c*20
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(d))) = 118
	e = c
e:
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(p)+83)))
	if q == 0 {
		goto f
	}
g:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if u <= f {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = f + 1
	x = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	g = x + f*20
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(g))) = 4294967381
	goto c
d:
	h = 0
	m.StepsLeft = b - 1
	l = Fn16410(m, l0, 118, h, 1, h)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		e = l
		goto e
	}
a:
	m.StepsLeft = b
	return
f:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if e < 0 {
		goto i
	}
	i = e
j:
	m.StepsLeft = b - 1
	Fn16400(m, l0, r+i*20, l1, 0)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto g
i:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	i = s - 1
	goto j
h:
	j = 1
	m.StepsLeft = b - 1
	v = Fn16410(m, l0, 85, j, j, 0)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.StepsLeft = b
	return
}
func Fn17014(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var o, h, p, u, c, v, e, w, i, g, j, q, k, r, x, d int32
	var y, f, z, l, n, A, B, s, C, t int32
	if l0 == 0 {
		goto f
	}
	o = *(*int32)(unsafe.Add(b, uint32(l0)))
	if o <= 0 {
		goto f
	}
	h = l0 + 8
	p = o
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	u = *(*int32)(unsafe.Add(b, uint32(h)))
	c = u
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	v = *(*int32)(unsafe.Add(b, uint32(c)+4))
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = v | -2147483648
	e = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if uint32(e) <= 138 {
		goto l
	}
	switch e - 158 {
	case 0:
		i = c
		g = l1
		goto g
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14:
		goto c
	case 15:
		goto d
	default:
	}
	if e != 139 {
		goto c
	}
	w = *(*int32)(unsafe.Add(b, uint32(c)+20))
	i = w
	g = l1
g:
	j = *(*int32)(unsafe.Add(b, uint32(i)+20))
	if j == 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(b, uint32(j)))
	if q <= 0 {
		goto a
	}
	k = j + 8
	r = q
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	x = *(*int32)(unsafe.Add(b, uint32(k)))
	d = x
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	y = *(*int32)(unsafe.Add(b, uint32(d)+4))
	*(*int32)(unsafe.Add(b, uint32(d)+4)) = y | -2147483648
	f = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if uint32(f) <= 138 {
		goto o
	}
	switch f - 158 {
	case 0:
		l = d
		n = g
		goto h
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14:
		goto e
	case 15:
		goto b
	default:
	}
	if f != 139 {
		goto e
	}
	z = *(*int32)(unsafe.Add(b, uint32(d)+20))
	l = z
	n = g
h:
	A = *(*int32)(unsafe.Add(b, uint32(l)+20))
	m.StepsLeft = a - 1
	Fn17014(m, A, n)
	b = m.M
	a = m.StepsLeft
i:
	s = r - 1
	if s != 0 {
		k = k + 16
		r = s
		goto m
	}
a:
	t = p - 1
	if t != 0 {
		h = h + 16
		p = t
		goto j
	}
f:
	m.StepsLeft = a
	return
d:
	C = *(*int32)(unsafe.Add(b, uint32(c)+12))
	c = C
	goto k
c:
	if l1 == 0 {
		goto a
	}
	switch e - 169 {
	case 0, 3:
		i = c
		g = 1
		goto g
	default:
		goto a
	}
l:
	if e == 36 {
		goto d
	}
	if e != 114 {
		goto c
	}
	goto d
b:
	B = *(*int32)(unsafe.Add(b, uint32(d)+12))
	d = B
	goto n
e:
	if g == 0 {
		goto i
	}
	switch f - 169 {
	case 0, 3:
		l = d
		n = 1
		goto h
	default:
		goto i
	}
o:
	if f == 36 {
		goto b
	}
	if f != 114 {
		goto e
	}
	goto b
	goto b
}
func Fn17020(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, c, d, n, o, p, g, q, r, e, s, h, t, u, v, w int32
	var i, x, y, j, k, f int32
	l = m.G0
	c = l - 48
	m.G0 = c
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(d)+201)))
	if n != 0 {
		f = 0
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(d)+376))
	p = *(*int32)(unsafe.Add(a, uint32(d)+16))
	g = *(*int32)(unsafe.Add(a, uint32(p+l3<<4)))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+280))
	r = *(*int32)(unsafe.Add(a, uint32(d)+372))
	m.StepsLeft = b - 1
	e = m.T0[r].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, o, 20, l1, l2, g, q)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if e == 1 {
		goto d
	}
	if e&-3 == 0 {
		f = e
		goto b
	}
	m.StepsLeft = b - 1
	Fn16295(m, l0, 8562265, 0)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	j = e
	k = 1
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = k
	f = j
b:
	m.G0 = c + 48
	m.StepsLeft = b
	return f
a:
	m.StepsLeft = b
	return 0
d:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l1
	m.StepsLeft = b - 1
	h = Fn16263(m, 8506370, c+32)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if l3 == 0 {
		goto f
	}
c:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = g
	m.StepsLeft = b - 1
	v = Fn16263(m, 8389728, c+16)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	i = v
g:
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	m.StepsLeft = b - 1
	Fn16295(m, l0, 8726997, c)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	j = 1
	k = 23
	goto e
f:
	u = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if u < 3 {
		i = h
		goto g
	}
	goto c
	goto c
}
func Fn17063(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, I, c, e, k, l, n, o, p, q, J, K, L, r, s, N int32
	var t, f, g, u, O, d, h, v, w, x, y, z, A, P, Q, R int32
	var B, C, S, D, i, T, E, F, U, G, H, V int32
	j = 0
	I = *(*int32)(unsafe.Add(a, uint32(l2)))
	if j < I {
		goto d
	}
e:
	m.StepsLeft = b
	return
d:
	c = l2 + 8
	e = j
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l3 == e {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+16))
	l = int32(*(*uint16)(unsafe.Add(a, uint32(c)+13)))
	if l&128 != 0 {
		goto g
	}
h:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = o + 1
	p = 2
	q = 4
	*(*int32)(unsafe.Add(a, uint32(l1+k<<(uint(p)%32)+q))) = o
	J = *(*int32)(unsafe.Add(a, uint32(c)+16))
	K = *(*int32)(unsafe.Add(a, uint32(l1+J<<(uint(p)%32)+q)))
	L = int32(*(*uint16)(unsafe.Add(a, uint32(c)+13)))
	r = L
	s = K
i:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = s
	if r&4 == 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)+44))
	t = *(*int32)(unsafe.Add(a, uint32(N)))
	if t == 0 {
		goto a
	}
	f = t
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = *(*int32)(unsafe.Add(a, uint32(f)+24))
	u = 0
	O = *(*int32)(unsafe.Add(a, uint32(g)))
	if u < O {
		goto k
	}
l:
	G = *(*int32)(unsafe.Add(a, uint32(f)+44))
	if G != 0 {
		f = G
		goto j
	}
a:
	H = e + 1
	V = *(*int32)(unsafe.Add(a, uint32(l2)))
	if H < V {
		c = c + 48
		e = H
		goto f
	}
	goto e
g:
	n = *(*int32)(unsafe.Add(a, uint32(l1+k<<2+4)))
	if n != 0 {
		r = l
		s = n
		goto i
	}
	goto h
k:
	d = g + 8
	h = u
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if -1 == h {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)+16))
	w = int32(*(*uint16)(unsafe.Add(a, uint32(d)+13)))
	if w&128 != 0 {
		goto n
	}
c:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = y + 1
	z = 2
	A = 4
	*(*int32)(unsafe.Add(a, uint32(l1+v<<(uint(z)%32)+A))) = y
	P = *(*int32)(unsafe.Add(a, uint32(d)+16))
	Q = *(*int32)(unsafe.Add(a, uint32(l1+P<<(uint(z)%32)+A)))
	R = int32(*(*uint16)(unsafe.Add(a, uint32(d)+13)))
	B = R
	C = Q
o:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = C
	if B&4 == 0 {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(d)+44))
	D = *(*int32)(unsafe.Add(a, uint32(S)))
	if D == 0 {
		goto b
	}
	i = D
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	T = *(*int32)(unsafe.Add(a, uint32(i)+24))
	m.StepsLeft = b - 1
	Fn17063(m, l0, l1, T, -1)
	a = m.M
	b = m.StepsLeft
	E = *(*int32)(unsafe.Add(a, uint32(i)+44))
	if E != 0 {
		i = E
		goto p
	}
b:
	F = h + 1
	U = *(*int32)(unsafe.Add(a, uint32(g)))
	if F < U {
		d = d + 48
		h = F
		goto m
	}
	goto l
n:
	x = *(*int32)(unsafe.Add(a, uint32(l1+v<<2+4)))
	if x != 0 {
		B = w
		C = x
		goto o
	}
	goto c
	goto c
}
func Fn17093(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, n, j, o, g, p, q, r, h, s, i, t, u, d, k, e int32
	var v, w, x, y, z, A, B, l, C, f int32
	c = 0
	if l1&64 != 0 {
		f = c
		goto b
	}
	n = *(*int32)(unsafe.Add(b, uint32(l2)))
	j = *(*int32)(unsafe.Add(b, uint32(n)))
	o = int32(*(*uint8)(unsafe.Add(b, uint32(l3))))
	if o == 44 {
		goto d
	}
	i = l3
e:
	t = *(*int32)(unsafe.Add(b, uint32(l2)+12))
	if t <= 0 {
		f = c
		goto b
	}
	u = *(*int32)(unsafe.Add(b, uint32(l2)+24))
	d = u
	k = c
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	e = *(*int32)(unsafe.Add(b, uint32(d)))
	v = int32(*(*uint8)(unsafe.Add(b, uint32(e)+4)))
	if v&1 != 0 {
		goto g
	}
	if l1&32 != 0 {
		goto a
	}
h:
	m.StepsLeft = a - 1
	x = Fn16992(m, j, e, i, l0)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto c
	}
	if x == 0 {
		goto a
	}
	m.StepsLeft = a - 1
	z = Fn16992(m, j, e, i, -1)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto c
	}
	if z != 0 {
		goto a
	}
	B = int32(*(*uint8)(unsafe.Add(b, uint32(d+10))))
	if B&128 != 0 {
		goto a
	}
	f = 1
b:
	m.StepsLeft = a
	return f
d:
	g = l3
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	p = *(*int32)(unsafe.Add(b, uint32(g)+12))
	m.StepsLeft = a - 1
	q = Fn17093(m, l0, l1, l2, p)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto c
	}
	if q == 0 {
		f = c
		goto b
	}
	h = *(*int32)(unsafe.Add(b, uint32(g)+16))
	s = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if s == 44 {
		g = h
		goto i
	}
	i = h
	goto e
c:
	m.StepsLeft = a
	return 0
j:
	m.StepsLeft = a
	return 0
a:
	l = k + 1
	C = *(*int32)(unsafe.Add(b, uint32(l2)+12))
	if l < C {
		d = d + 48
		k = l
		goto f
	}
	goto j
g:
	w = *(*int32)(unsafe.Add(b, uint32(e)+36))
	if w == l0 {
		goto h
	}
	goto a
	goto a
}
func Fn17180(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, l, n, i, o, d, g, p, e, q, r, s int32
	var j, t, h int64
	var u, v, c, k float64
	f = *(*int32)(unsafe.Add(a, uint32(l2)))
	j = int64(*(*uint16)(unsafe.Add(a, uint32(f)+16)))
	if int64(1)<<(uint(j)%64)&1125899907104772 == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn16389(m, f, 0)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = int32(*(*uint16)(unsafe.Add(a, uint32(f)+16)))
	i = n & 63
d:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(i)+uint32(_consts[128]))))
	if 254 <= uint32((o-3)&255) {
		goto e
	}
f:
	m.StepsLeft = b
	return
c:
	i = base.I32_wrap_i64(j & 63)
	goto d
a:
	m.StepsLeft = b
	return
e:
	d = *(*int32)(unsafe.Add(a, uint32(l2)))
	g = int32(*(*uint16)(unsafe.Add(a, uint32(d)+16)))
	if g&8 != 0 {
		goto g
	}
	if g&36 != 0 {
		goto h
	}
	if g&18 == 0 {
		c = float64(0)
		goto b
	}
	m.StepsLeft = b - 1
	v = Fn16250(m, d)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	c = v
b:
	k = float64(0)
	if base.F64_lt(c, k) != 0 {
		goto i
	}
	h = base.I64_extend_i32_u(base.F64_gt(c, k))
j:
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(e)+17)))
	if q&144 != 0 {
		goto k
	}
	s = 4
	*(*uint16)(unsafe.Add(a, uint32(e)+16)) = uint16(s)
	*(*int64)(unsafe.Add(a, uint32(e))) = h
	goto f
g:
	u = *(*float64)(unsafe.Add(a, uint32(d)))
	c = u
	goto b
h:
	t = *(*int64)(unsafe.Add(a, uint32(d)))
	c = base.F64_convert_i64_s(t)
	goto b
i:
	h = -1
	goto j
k:
	m.StepsLeft = b - 1
	Fn16298(m, e, h)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = b
	return
}
func Fn17245(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, c, g, h, i, j, k, l, n, o, p, q, r, s, e, t int32
	var u, v, w, d, x, y, z int32
	_ = u
	f = m.G0
	c = f - 128
	m.G0 = c
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+35)))
	if g != 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if j&16 != 0 {
		goto e
	}
	e = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+40)) = e
	*(*int32)(unsafe.Add(a, uint32(c))) = l0
	t = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+24)) = uint16(t)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 100
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 26
	m.StepsLeft = b - 1
	u = Fn16732(m, l1, e, c)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn16733(m, c, l1, l0)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	x = 74
	*(*uint8)(unsafe.Add(a, uint32(d)+19)) = uint8(x)
	y = int32(*(*uint16)(unsafe.Add(a, uint32(d)+16)))
	z = y | 2048
	*(*uint16)(unsafe.Add(a, uint32(d)+16)) = uint16(z)
b:
	m.G0 = c + 128
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	Fn16364(m, l0)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return
e:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if k == 0 {
		goto c
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+38)))
	if l != 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.StepsLeft = b - 1
	Fn16362(m, l0, n, o, 0, 10717)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 0
	goto b
c:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.StepsLeft = b - 1
	Fn16362(m, l0, q, r, 0, -1)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn17290(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, d, i, l, n, o, p, q, e, r, s, t, u, v, f, g int32
	var w, x, h, y, j, z, k, A, B, C, D, E, F, G, H, I int32
	var J, K, L int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if d&4 != 0 {
		goto d
	}
	if d&2 != 0 {
		e = d
		goto b
	}
	n = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+14)))
	if n&1 == 0 {
		e = d
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	Fn16287(m, o)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	e = q
b:
	r = e & 253
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(r)
	m.StepsLeft = b - 1
	s = Fn17291(m, c)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	switch s - 100 {
	case 0:
		goto e
	case 1:
		goto f
	default:
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	Fn16287(m, I)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	m.StepsLeft = b - 1
	Fn17301(m, K, l0, 8765165, 97)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	m.StepsLeft = b
	return 0
d:
	i = 0
	m.StepsLeft = b - 1
	Fn4505(m, i, 8622643, i)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		m.StepsLeft = b
		return 0
	}
a:
	m.StepsLeft = b
	return 0
f:
	j = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if j == 0 {
		goto g
	}
	z = int32(*(*uint16)(unsafe.Add(a, uint32(j)+144)))
	k = z
h:
	m.StepsLeft = b - 1
	Fn16137(m, l0, k)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = *(*int32)(unsafe.Add(a, uint32(C)+104))
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = D
	E = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	Fn16287(m, E)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	H = G | 2
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(H)
	m.StepsLeft = b
	return 1
e:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	v = u | 1
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(v)
	f = *(*int32)(unsafe.Add(a, uint32(c)+4))
	g = 0
	if f == g {
		h = g
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(f)+120))
	if w == 0 {
		h = g
		goto c
	}
	x = int32(*(*uint16)(unsafe.Add(a, uint32(f)+144)))
	h = x
c:
	m.StepsLeft = b - 1
	Fn16137(m, l0, h)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	m.StepsLeft = b
	return 1
g:
	k = 0
	goto h
}
func Fn17291(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, v, c, d, k, l, n, w, x, y, z, f, o, p, q, e int32
	var A, B, C, D, E, F, G, H, I, r, s, g, t, h, u, J int32
	var i, K int32
	var L int64
	_ = y
	j = 0
	v = m.G0
	c = v - 192
	m.G0 = c
	d = l0 + 8
	k = j
	l = -1
	n = j
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l != 1 {
		goto c
	}
	q = k
	e = n
d:
	if q == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[129])) = e
	F = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	G = F & 251
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(G)
	m.StepsLeft = b - 1
	Fn4490(m)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	x = w | 4
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(x)
	y = 13689536
	z = *(*int32)(unsafe.Add(a, _consts[129]))
	f = c + 16
	*(*int32)(unsafe.Add(a, _consts[129])) = f
	o = c + 12
	p = 0
	if 0|base.B2i32(o == p) == p {
		goto f
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	q = 0
	e = z
	goto d
f:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(f))) = o
	goto g
a:
	I = int32(m.ExcTag)
	L = int64(m.ExcVals[0])
	m.ExcPending = 0
	if I == 0 {
		goto h
	}
	m.ExcPending = 1
i:
	m.StepsLeft = b
	return 0
e:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	B = Fn16286(m, A)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[129])) = e
	D = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	E = D & 251
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(E)
	m.G0 = c + 192
	m.StepsLeft = b
	return B
h:
	r = int32(L)
	m.G0 = c
	s = *(*int32)(unsafe.Add(a, uint32(r+4)))
	g = *(*int32)(unsafe.Add(a, uint32(r)))
	t = c + 12
	h = 0
	u = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if base.B2i32(u == h)|base.B2i32(t == h) == h {
		goto j
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	if i == 0 {
		goto l
	}
	k = s
	l = i
	n = e
	goto b
j:
	J = *(*int32)(unsafe.Add(a, uint32(g)))
	if J == t {
		goto m
	}
	i = 0
n:
	goto k
m:
	i = u
	goto n
l:
	m.StepsLeft = b - 1
	Fn18384(m, g, s)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn17367(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, f, i, j, o, g, c, p, q, r, s, e, t, k, u, d int32
	var v, w, l, x, n, y int32
	h = l2
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	f = h
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if f == 0 {
		goto f
	}
	i = f - 1
	j = i + l1
	o = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if o != 47 {
		f = i
		goto e
	}
	g = j
g:
	if g == 0 {
		goto c
	}
	c = g - l1
	if c == 0 {
		goto c
	}
	p = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+84)))
	if p&128 != 0 {
		goto h
	}
	m.StepsLeft = a - 1
	e = Fn5014(m, c&-8+24)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(e)+12)) = c
	*(*int32)(unsafe.Add(b, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(e))) = 94489280513
	k = e + 16
	if c != 0 {
		goto i
	}
j:
	u = 0
	*(*uint8)(unsafe.Add(b, uint32(c+k))) = uint8(u)
	d = e
k:
	m.StepsLeft = a - 1
	v = Fn4584(m, l0+80, d)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(b, uint32(d)+4))
	if l&64 != 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(b, uint32(d)))
	n = x - 1
	*(*int32)(unsafe.Add(b, uint32(d))) = n
	if n != 0 {
		goto b
	}
	if l&128 != 0 {
		goto l
	}
	m.StepsLeft = a - 1
	Fn4966(m, d)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
b:
	if v != 0 {
		h = c
		goto d
	}
c:
	m.StepsLeft = a
	return
f:
	g = 0
	goto g
h:
	q = *(*int32)(unsafe.Add(b, _consts[130]))
	m.StepsLeft = a - 1
	r = m.T0[q].(func(*base.Module, int32, int32, int32) int32)(m, l1, c, 1)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s == 0 {
		d = r
		goto k
	}
a:
	m.StepsLeft = a
	return
i:
	base.MemoryCopy(m, k, l1, c)
	goto j
l:
	m.StepsLeft = a - 1
	Fn18598(m, d)
	b = m.M
	a = m.StepsLeft
	goto b
}
func Fn17429(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, c, l, n, o, e, p, q, d, r, f, s, t, u, v, g int32
	var w, h, x, i, y, j, z, A int32
	_, _ = s, z
	k = m.G0
	c = k - 16
	m.G0 = c
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	m.StepsLeft = b - 1
	n = Fn710(m, l, 8605104, c)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	if n == -1 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	p = *(*int32)(unsafe.Add(a, uint32(e)+20))
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	d = *(*int32)(unsafe.Add(a, uint32(e-q)))
	if d == 0 {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+12))
	switch u - 1 {
	case 0:
		goto d
	case 1:
		goto e
	case 2:
		goto f
	default:
	}
	y = *(*int32)(unsafe.Add(a, _consts[132]))
	j = 0
	m.StepsLeft = b - 1
	z = Fn528(m, y, j, 8745281, j)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto b
	}
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b
	return
c:
	r = *(*int32)(unsafe.Add(a, _consts[131]))
	f = 0
	m.StepsLeft = b - 1
	s = Fn528(m, r, f, 8455263, f)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	goto a
d:
	x = int32(*(*uint16)(unsafe.Add(a, uint32(d)+236)))
	if x&96 != 0 {
		goto g
	}
	i = 3
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = i
	goto a
f:
	w = int32(*(*uint16)(unsafe.Add(a, uint32(d)+236)))
	if w&32 != 0 {
		goto i
	}
	h = 2
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = h
	goto a
e:
	v = int32(*(*uint16)(unsafe.Add(a, uint32(d)+236)))
	if v&64 != 0 {
		goto k
	}
	g = 2
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = g
	goto a
k:
	g = 3
	goto l
i:
	h = 3
	goto j
g:
	i = 2
	goto h
}
func Fn17442(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, c, l, n, e, o, p, f, d, q, g, r, s, h, t, u int32
	var i, v, w, x, y, z, A, j, B, C, D, E, F int32
	_, _, _, _ = r, v, z, C
	k = m.G0
	c = k - 16
	m.G0 = c
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if l != 0 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	o = *(*int32)(unsafe.Add(a, uint32(e)+20))
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	f = e - p
	d = *(*int32)(unsafe.Add(a, uint32(f)))
	if d == 0 {
		goto d
	}
	h = int32(*(*uint16)(unsafe.Add(a, uint32(d)+236)))
	t = int32(*(*uint8)(unsafe.Add(a, _consts[133])))
	if h&128|base.B2i32(t != 1) == 0 {
		goto e
	}
	x = h & 65519
	*(*uint16)(unsafe.Add(a, uint32(d)+236)) = uint16(x)
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	m.StepsLeft = b - 1
	z = Fn17527(m, y, c+12)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if j == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = j
	B = *(*int32)(unsafe.Add(a, _consts[132]))
	m.StepsLeft = b - 1
	C = Fn528(m, B, 0, 8515931, c)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	Fn4966(m, E)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	Fn671(m)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return
d:
	q = *(*int32)(unsafe.Add(a, _consts[131]))
	g = 0
	m.StepsLeft = b - 1
	r = Fn528(m, q, g, 8455263, g)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto b
e:
	u = *(*int32)(unsafe.Add(a, _consts[114]))
	i = 0
	m.StepsLeft = b - 1
	v = Fn528(m, u, i, 8398834, i)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn17520(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, f, g, l, n, o, p, c, h, i, j, q, r, s, t, d int32
	var u, e, v, w, x, y, z int32
	_ = s
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+237)))
	if k&1 != 0 {
		goto f
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	g = f - 1
	*(*int32)(unsafe.Add(a, uint32(l0)+176)) = g
	if f <= 0 {
		goto g
	}
	if g != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, _consts[135])) = 0
	c = 0
	*(*int32)(unsafe.Add(a, _consts[136])) = c
	h = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	i = base.B2i32(h == c)
	j = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if j == c {
		e = i
		goto c
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+170)))
	if q&240 != 0 {
		goto h
	}
d:
	m.StepsLeft = b - 1
	s = Fn3155(m, j, 3)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	d = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = d
	u = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	e = base.B2i32(base.B2i32(h == d)|u&15728640 != d)
c:
	if e == 0 {
		goto a
	}
	v = int32(*(*uint8)(unsafe.Add(a, _consts[137])))
	if v&1 != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	x = Fn4594(m, 13710932, w)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	if x == 0 {
		goto a
	}
e:
	m.StepsLeft = b - 1
	Fn17518(m, l0)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return
f:
	m.StepsLeft = b
	return
g:
	l = int32(*(*uint8)(unsafe.Add(a, _consts[134])))
	if l != 0 {
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	o = Fn4594(m, 13710932, n)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	if o != 0 {
		goto e
	}
	goto a
b:
	m.StepsLeft = b
	return
h:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if r != 0 {
		e = i
		goto c
	}
	goto d
	goto d
}
func Fn17720(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, l, n, e, c, o, p, q, f, r, s, g, h, t, i, d int32
	var u, v, j int32
	_ = l
	k = *(*int32)(unsafe.Add(a, _consts[138]))
	m.StepsLeft = b - 1
	l = Fn719(m, l3, k)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l3)))
	m.StepsLeft = b - 1
	c = Fn4989(m)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = l2
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if p&64 == 0 {
		goto b
	}
c:
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(e-8))) = 6
	*(*int32)(unsafe.Add(a, uint32(e-16))) = c
	*(*int32)(unsafe.Add(a, uint32(e-12))) = l0
	f = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = l1
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if r&64 != 0 {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = s + 1
	g = 262
e:
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = g
	h = *(*int32)(unsafe.Add(a, uint32(l3)))
	if l2 != 0 {
		goto f
	}
	i = l0
g:
	d = *(*int32)(unsafe.Add(a, uint32(i)+4))
	*(*int32)(unsafe.Add(a, uint32(h)+48)) = d
	u = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if u&64 != 0 {
		goto h
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = v + 1
	j = 262
i:
	*(*int32)(unsafe.Add(a, uint32(h)+56)) = j
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
b:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = q + 1
	goto c
d:
	g = 6
	goto e
f:
	t = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	i = t
	goto g
h:
	j = 6
	goto i
}
func Fn17746(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, H, c, k, I, J, l, K, n, L, o, N, p, g, O, q int32
	var r, d, P, s, t, h, i, u, v, Q, R, w, e, x, f, y int32
	var S, z, A, B, C, T, D, E, F, G, U int32
	j = 0
	H = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(b, uint32(H-16)))
	if c == j {
		goto f
	}
	n = 1
	L = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if L != n {
		goto g
	}
	g = l0 + 48
	O = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if O != 8 {
		goto c
	}
	q = 2
	r = *(*int32)(unsafe.Add(b, uint32(g)))
	d = *(*int32)(unsafe.Add(b, uint32(r)+16))
	if c != d {
		goto h
	}
	z = r
i:
	A = *(*int32)(unsafe.Add(b, uint32(z)+12))
	if 0 <= A {
		goto j
	}
	B = 3
k:
	if uint32(A) <= 1073741823 {
		goto l
	}
	C = B
m:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = C
	m.StepsLeft = a
	return
d:
	m.StepsLeft = a
	return
f:
	k = *(*int32)(unsafe.Add(b, _consts[29]))
	if k != 0 {
		goto n
	}
o:
	l = 0
	m.StepsLeft = a - 1
	Fn4505(m, l, 8455441, l)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	m.StepsLeft = a
	return
n:
	I = *(*int32)(unsafe.Add(b, uint32(k)+16))
	J = *(*int32)(unsafe.Add(b, _consts[139]))
	if I == J {
		goto d
	}
	goto o
a:
	m.StepsLeft = a
	return
e:
	m.StepsLeft = a - 1
	Fn673(m, F, G, D, 0, E)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto d
g:
	o = 1
	m.StepsLeft = a - 1
	Fn672(m, o, o)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	p = 0
	D = p
	E = j
	F = n
	G = p
	goto e
c:
	T = *(*int32)(unsafe.Add(b, uint32(c)+4))
	D = T + 16
	E = g
	F = 3
	G = 1
	goto e
h:
	P = int32(*(*uint8)(unsafe.Add(b, uint32(c)+16)))
	if P&1 != 0 {
		goto p
	}
	w = d
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	e = *(*int32)(unsafe.Add(b, uint32(w)+8))
	x = base.B2i32(e == c)
	if e == c {
		f = x
		goto b
	}
	if e != 0 {
		w = e
		goto q
	}
	f = x
b:
	y = f
r:
	if y == 0 {
		goto c
	}
	S = *(*int32)(unsafe.Add(b, uint32(g)))
	z = S
	goto i
p:
	s = *(*int32)(unsafe.Add(b, uint32(d)+272))
	if s == 0 {
		goto s
	}
	t = s + 1
	h = 0
t:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	i = t - 1
	u = 0
	v = base.B2i32(i != u)
	if i == u {
		f = v
		goto b
	}
	Q = *(*int32)(unsafe.Add(b, uint32(d)+288))
	R = *(*int32)(unsafe.Add(b, uint32(Q+h)))
	if R != c {
		t = i
		h = h + 4
		goto t
	}
	f = v
	goto b
s:
	y = 0
	goto r
j:
	B = q
	goto k
l:
	C = q
	goto m
}
func Fn17750(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, d, j, k, l, c, g, n, o, h, p, q, r, s, e, f int32
	var t, u, v, w, x, y, z, A, B, C int32
	_ = B
	i = m.G0
	d = i - 16
	m.G0 = d
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if j != 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(a, uint32(l-16)))
	if c == 0 {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+272))
	if q != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(l1))) = 10629580
a:
	m.G0 = d + 16
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	Fn671(m)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		goto a
	}
b:
	m.StepsLeft = b
	return
d:
	g = *(*int32)(unsafe.Add(a, _consts[29]))
	if g != 0 {
		goto f
	}
g:
	h = 0
	m.StepsLeft = b - 1
	Fn4505(m, h, 8455441, h)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	goto a
f:
	n = *(*int32)(unsafe.Add(a, uint32(g)+16))
	o = *(*int32)(unsafe.Add(a, _consts[139]))
	if n == o {
		goto a
	}
	goto g
e:
	m.StepsLeft = b - 1
	r = Fn4540(m)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	e = 0
	f = 0
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+272))
	if uint32(t) <= uint32(f) {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+288))
	v = *(*int32)(unsafe.Add(a, uint32(u+e)))
	m.StepsLeft = b - 1
	Fn17561(m, v, d)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(c)+288))
	z = *(*int32)(unsafe.Add(a, uint32(y+e)))
	A = *(*int32)(unsafe.Add(a, uint32(z)+4))
	m.StepsLeft = b - 1
	B = Fn4572(m, x, A, d)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	e = e + 4
	f = f + 1
	goto h
}
func Fn17762(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, q, r, h, i, s, t, j, u, k, e, v, f, l, n, w int32
	var g, c, d, x, o, y, z int32
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if p != 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = *(*int32)(unsafe.Add(a, uint32(r-16)))
	if h == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(h)+4))
	e = k + 16
	v = *(*int32)(unsafe.Add(a, uint32(k)+12))
	f = v
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if f == 0 {
		goto e
	}
	l = f - 1
	n = l + e
	w = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if w != 92 {
		f = l
		goto d
	}
	g = n
f:
	if g != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	z = *(*int32)(unsafe.Add(a, _consts[108]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = z
h:
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	Fn671(m)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q == 0 {
		m.StepsLeft = b
		return
	}
a:
	m.StepsLeft = b
	return
c:
	i = *(*int32)(unsafe.Add(a, _consts[29]))
	if i != 0 {
		goto i
	}
j:
	j = 0
	m.StepsLeft = b - 1
	Fn4505(m, j, 8455441, j)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = b
	return
i:
	s = *(*int32)(unsafe.Add(a, uint32(i)+16))
	t = *(*int32)(unsafe.Add(a, _consts[139]))
	if s == t {
		goto h
	}
	goto j
e:
	g = 0
	goto f
g:
	c = g - e
	m.StepsLeft = b - 1
	d = Fn5014(m, c&-8+24)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	o = d + 16
	if c != 0 {
		goto k
	}
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	y = 0
	*(*uint8)(unsafe.Add(a, uint32(c+o))) = uint8(y)
	m.StepsLeft = b
	return
k:
	base.MemoryCopy(m, o, e, c)
	goto l
}
func Fn17840(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, q, r, h, i, s, t, j, u, v, k, e, w, f, l, n int32
	var x, g, c, d, y, o, z, A int32
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if p != 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = *(*int32)(unsafe.Add(a, uint32(r-16)))
	if h == 0 {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(h)+4))
	k = *(*int32)(unsafe.Add(a, uint32(v)))
	e = k + 16
	w = *(*int32)(unsafe.Add(a, uint32(k)+12))
	f = w
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if f == 0 {
		goto e
	}
	l = f - 1
	n = l + e
	x = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if x != 92 {
		f = l
		goto d
	}
	g = n
f:
	if g != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	A = *(*int32)(unsafe.Add(a, _consts[108]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = A
h:
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	Fn671(m)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q == 0 {
		m.StepsLeft = b
		return
	}
a:
	m.StepsLeft = b
	return
c:
	i = *(*int32)(unsafe.Add(a, _consts[29]))
	if i != 0 {
		goto i
	}
j:
	j = 0
	m.StepsLeft = b - 1
	Fn4505(m, j, 8455441, j)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = b
	return
i:
	s = *(*int32)(unsafe.Add(a, uint32(i)+16))
	t = *(*int32)(unsafe.Add(a, _consts[139]))
	if s == t {
		goto h
	}
	goto j
e:
	g = 0
	goto f
g:
	c = g - e
	m.StepsLeft = b - 1
	d = Fn5014(m, c&-8+24)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	o = d + 16
	if c != 0 {
		goto k
	}
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	z = 0
	*(*uint8)(unsafe.Add(a, uint32(c+o))) = uint8(z)
	m.StepsLeft = b
	return
k:
	base.MemoryCopy(m, o, e, c)
	goto l
}
func Fn17865(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, q, r, h, i, s, t, j, u, k, e, v, f, l, n, w int32
	var g, c, d, x, o, y, z int32
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if p != 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = *(*int32)(unsafe.Add(a, uint32(r-16)))
	if h == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(h)+16))
	e = k + 16
	v = *(*int32)(unsafe.Add(a, uint32(k)+12))
	f = v
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if f == 0 {
		goto e
	}
	l = f - 1
	n = l + e
	w = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if w != 92 {
		f = l
		goto d
	}
	g = n
f:
	if g != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	z = *(*int32)(unsafe.Add(a, _consts[108]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = z
h:
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	Fn671(m)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q == 0 {
		m.StepsLeft = b
		return
	}
a:
	m.StepsLeft = b
	return
c:
	i = *(*int32)(unsafe.Add(a, _consts[29]))
	if i != 0 {
		goto i
	}
j:
	j = 0
	m.StepsLeft = b - 1
	Fn4505(m, j, 8455441, j)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = b
	return
i:
	s = *(*int32)(unsafe.Add(a, uint32(i)+16))
	t = *(*int32)(unsafe.Add(a, _consts[139]))
	if s == t {
		goto h
	}
	goto j
e:
	g = 0
	goto f
g:
	c = g - e
	m.StepsLeft = b - 1
	d = Fn5014(m, c&-8+24)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	o = d + 16
	if c != 0 {
		goto k
	}
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	y = 0
	*(*uint8)(unsafe.Add(a, uint32(c+o))) = uint8(y)
	m.StepsLeft = b
	return
k:
	base.MemoryCopy(m, o, e, c)
	goto l
}
func Fn17911(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, c, i, j, k, l, d, n, e, f, o, p, g, q, r, s int32
	var t, u, v int32
	h = m.G0
	c = h - 16
	m.G0 = c
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = -1
	m.StepsLeft = b - 1
	j = Fn710(m, i, 8605104, c)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j == -1 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, _consts[140]))
	if l != 2 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, _consts[141]))
	if e == 0 {
		goto d
	}
	p = int32(*(*uint8)(unsafe.Add(a, _consts[142])))
	if p == 0 {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+12))
	s = *(*int32)(unsafe.Add(a, uint32(e)+24))
	m.StepsLeft = b - 1
	t = m.T0[s].(func(*base.Module, int32, int32, int32) int32)(m, 13711588, r, c+8)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t == -1 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	v = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = v
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
c:
	d = 0
	m.StepsLeft = b - 1
	Fn4505(m, d, 8638281, d)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto b
d:
	f = 0
	m.StepsLeft = b - 1
	Fn4505(m, f, 8532982, f)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto b
e:
	g = 0
	m.StepsLeft = b - 1
	Fn18325(m, g, 2, 8585281, g)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
}
func Fn17920(m *base.Module) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, t, f, u, v, w, j, c, x, l, g, d, k, h, i, n int32
	var y, o, p, q, r, z, A, s int32
	e = 0
	t = m.G0
	f = t - 256
	m.G0 = f
	u = *(*int32)(unsafe.Add(b, _consts[143]))
	m.StepsLeft = a - 1
	v = Fn1518(m, f, u, 1)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v != -1 {
		goto b
	}
	s = e
c:
	m.G0 = f + 256
	m.StepsLeft = a
	return s
a:
	m.StepsLeft = a
	return 0
b:
	j = *(*int32)(unsafe.Add(b, _consts[143]))
	m.StepsLeft = a - 1
	c = Fn5014(m, j&-8+24)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = j
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(c))) = 94489280513
	l = -1
	g = int32(*(*int8)(unsafe.Add(b, _consts[144])))
	d = e
	k = e
	h = f
	i = e
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	n = c + i
	if i == j {
		A = 0
		*(*uint8)(unsafe.Add(b, uint32(n+16))) = uint8(A)
		s = c
		goto c
	}
	if d < g {
		goto e
	}
	o = d
	p = k
	q = h
f:
	r = p & 65535
	z = int32(*(*uint8)(unsafe.Add(b, uint32(r&int32(int64(l<<(uint(g)%32))^int64(l)))+uint32(_consts[145]))))
	*(*uint8)(unsafe.Add(b, uint32(n+16))) = uint8(z)
	d = o - g
	k = int32(uint32(r) >> (uint(g) % 32))
	h = q
	i = i + 1
	goto d
e:
	y = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	o = d + 8
	p = int32(int64(k) | int64(y<<(uint(d)%32)))
	q = h + 1
	goto f
}
func Fn17943(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, v, c, j, k, l, w, x, e, n, o, p, d, y, z, A int32
	var B, C, D, q, E, F, G, r, s, f, t, g, u, H, h, I int32
	var J int64
	_ = w
	i = 0
	v = m.G0
	c = v - 192
	m.G0 = c
	j = i
	k = -1
	l = i
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if k != 1 {
		goto c
	}
	p = j
	d = l
d:
	if p == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(b, _consts[129])) = d
	m.StepsLeft = a - 1
	Fn17962(m)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4490(m)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	w = 13689536
	x = *(*int32)(unsafe.Add(b, _consts[129]))
	e = c + 16
	*(*int32)(unsafe.Add(b, _consts[129])) = e
	n = c + 12
	o = 0
	if 0|base.B2i32(n == o) == o {
		goto f
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	p = 0
	d = x
	goto d
f:
	*(*int32)(unsafe.Add(b, uint32(e)+4)) = 1
	*(*int32)(unsafe.Add(b, uint32(e))) = n
	goto g
a:
	G = int32(m.ExcTag)
	J = int64(m.ExcVals[0])
	m.ExcPending = 0
	if G == 0 {
		goto h
	}
	m.ExcPending = 1
i:
	m.StepsLeft = a
	return 0
e:
	y = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	z = *(*int32)(unsafe.Add(b, _consts[146]))
	A = *(*int32)(unsafe.Add(b, uint32(z)+8))
	m.StepsLeft = a - 1
	B = m.T0[A].(func(*base.Module, int32, int32) int32)(m, l0+16, y)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B != -1 {
		goto j
	}
	m.StepsLeft = a - 1
	Fn17962(m)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	q = -1
k:
	*(*int32)(unsafe.Add(b, _consts[129])) = d
	m.G0 = c + 192
	m.StepsLeft = a
	return q
j:
	q = 0
	goto k
h:
	r = int32(J)
	m.G0 = c
	s = *(*int32)(unsafe.Add(b, uint32(r+4)))
	f = *(*int32)(unsafe.Add(b, uint32(r)))
	t = c + 12
	g = 0
	u = *(*int32)(unsafe.Add(b, uint32(f)+4))
	if base.B2i32(u == g)|base.B2i32(t == g) == g {
		goto l
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	if h == 0 {
		goto n
	}
	j = s
	k = h
	l = d
	goto b
l:
	H = *(*int32)(unsafe.Add(b, uint32(f)))
	if H == t {
		goto o
	}
	h = 0
p:
	goto m
o:
	h = u
	goto p
n:
	m.StepsLeft = a - 1
	Fn18384(m, f, s)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn17996(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, e, d, k, f, l, n, o, p, q, g, r, h, i, s, c int32
	j = m.G0
	e = 16
	d = j - e
	m.G0 = d
	if l5 != e {
		goto c
	}
	k = int32(*(*uint8)(unsafe.Add(b, _consts[147])))
	if k&1 == 0 {
		goto c
	}
	f = 0
	m.StepsLeft = a - 1
	Fn4505(m, f, 8587671, f)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	c = -1
a:
	m.G0 = d + 16
	m.StepsLeft = a
	return c
c:
	n = *(*int32)(unsafe.Add(b, _consts[140]))
	if n == 2 {
		goto f
	}
	if l5 == 8 {
		goto d
	}
	p = int32(*(*uint8)(unsafe.Add(b, _consts[148])))
	if p&1 == 0 {
		goto d
	}
	m.StepsLeft = a - 1
	Fn17934(m, 8437429)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q == 0 {
		c = -1
		goto a
	}
b:
	m.StepsLeft = a
	return 0
f:
	m.StepsLeft = a - 1
	Fn17936(m, 2, 8638456)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	c = -1
	goto a
d:
	m.StepsLeft = a - 1
	g = Fn18769(m, l1+16, 13592000)
	b = m.M
	a = m.StepsLeft
	if g != 0 {
		goto e
	}
	r = int32(*(*uint8)(unsafe.Add(b, _consts[149])))
	if r&1 == 0 {
		goto e
	}
	h = -1
	if l5 == 8 {
		c = h
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(d))) = l1
	if l5 == 16 {
		goto g
	}
	i = 1
h:
	m.StepsLeft = a - 1
	Fn18325(m, 0, i, 8711470, d)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	c = h
	goto a
e:
	*(*int32)(unsafe.Add(b, _consts[146])) = g
	c = 0
	goto a
g:
	i = 2
	goto h
}
func Fn17998(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, e, d, i, f, j, k, l, n, o, p, q, g, r, s, c int32
	h = m.G0
	e = 16
	d = h - e
	m.G0 = d
	if l5 != e {
		goto c
	}
	i = int32(*(*uint8)(unsafe.Add(b, _consts[147])))
	if i&1 == 0 {
		goto c
	}
	f = 0
	m.StepsLeft = a - 1
	Fn4505(m, f, 8587671, f)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	c = -1
a:
	m.G0 = d + 16
	m.StepsLeft = a
	return c
c:
	k = *(*int32)(unsafe.Add(b, _consts[140]))
	if k == 2 {
		goto f
	}
	if l5 == 8 {
		goto d
	}
	n = int32(*(*uint8)(unsafe.Add(b, _consts[148])))
	if n&1 == 0 {
		goto d
	}
	m.StepsLeft = a - 1
	Fn17934(m, 8437429)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		c = -1
		goto a
	}
b:
	m.StepsLeft = a
	return 0
f:
	m.StepsLeft = a - 1
	Fn17936(m, 2, 8638456)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	c = -1
	goto a
d:
	if l1 == 0 {
		goto e
	}
	p = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	m.StepsLeft = a - 1
	q = Fn18585(m, l1+16)
	b = m.M
	a = m.StepsLeft
	if p == q {
		goto e
	}
	g = -1
	if l5 == 8 {
		c = g
		goto a
	}
	r = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(d))) = r
	m.StepsLeft = a - 1
	Fn18325(m, 0, 2, 8491429, d)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	c = g
	goto a
e:
	*(*int32)(unsafe.Add(b, uint32(l2+l3))) = l1
	c = 0
	goto a
}
func Fn18314(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, s, f, t, g, c, h, u, i, j, k, l, v, w, x, y int32
	var n, z, A, d, B, o, C, p, D, q, E, F, G, r, H, I int32
	_ = F
	e = 1
	s = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if s != e {
		goto b
	}
	c = l0 + 48
	h = 9
	u = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if u == h {
		goto c
	}
	i = 14
	j = h
	k = c
	l = 1
d:
	m.StepsLeft = a - 1
	Fn673(m, j, l, 0, i, k)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	m.StepsLeft = a
	return
c:
	w = *(*int32)(unsafe.Add(b, uint32(c)))
	x = *(*int32)(unsafe.Add(b, _consts[31]))
	y = *(*int32)(unsafe.Add(b, _consts[32]))
	m.StepsLeft = a - 1
	n = Fn83(m, w, 8596055, x, y)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if n != 0 {
		goto e
	}
f:
	m.StepsLeft = a
	return
b:
	f = 1
	m.StepsLeft = a - 1
	Fn672(m, f, f)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t == 0 {
		g = 0
		i = g
		j = e
		k = 0
		l = g
		goto d
	}
a:
	m.StepsLeft = a
	return
e:
	A = *(*int32)(unsafe.Add(b, uint32(n)+88))
	m.StepsLeft = a - 1
	d = Fn5313(m, 11837, 11838, A, 0)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if d == 0 {
		goto g
	}
	p = *(*int32)(unsafe.Add(b, uint32(c)))
	D = *(*int32)(unsafe.Add(b, uint32(p)))
	*(*int32)(unsafe.Add(b, uint32(p))) = D + 1
	m.StepsLeft = a - 1
	q = Fn18226(m, d)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if q == 0 {
		goto h
	}
	m.StepsLeft = a - 1
	Fn18309(m, l0, l1, q, 0)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto f
g:
	o = 0
	m.StepsLeft = a - 1
	Fn4505(m, o, 8536571, o)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	m.StepsLeft = a
	return
h:
	m.StepsLeft = a - 1
	F = Fn5303(m, d)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	r = 0
	m.StepsLeft = a - 1
	Fn4505(m, r, 8529684, r)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	m.StepsLeft = a
	return
}
func Fn18346(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var d, N, O, P, f, g, h, i, ax, ay, Q, R, j, az, k, S int32
	var T, l, n, o, p, aA, aB, U, V, q, aC, r, W, X, s, t int32
	var u, v, aD, aE, Y, Z, w, aF, aa, ab, ac, x, y, z, A, aG int32
	var aH, ad, ae, B, aI, af, ag, C, D, E, F, aJ, aK, ah, ai, G int32
	var H, e, I, aj, ak, al, aL, am, an, ao, ap, aq, J, ar, as, at int32
	var au, aM, av, K, L, aw, c int32
	d = 1
	if l0 == 0 {
		c = d
		goto a
	}
	N = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if N == 2 {
		goto i
	}
	k = N
j:
	if k == 3 {
		goto k
	}
	r = k
l:
	if r == 4 {
		goto m
	}
	aa = r
n:
	if aa != 6 {
		goto b
	}
	ab = l0 + 16
	ac = 8516896
	if ab == ac {
		goto o
	}
	x = ab
	y = ac
	z = 6
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if z == 0 {
		goto q
	}
	A = 1
	aG = int32(*(*uint8)(unsafe.Add(b, uint32(y))))
	aH = int32(*(*uint8)(unsafe.Add(b, uint32(x))))
	ad = int32(*(*uint8)(unsafe.Add(b, uint32(aH)+uint32(_consts[59]))))
	ae = int32(*(*uint8)(unsafe.Add(b, uint32(aG)+uint32(_consts[59]))))
	if ad == ae {
		x = x + A
		y = y + A
		z = z - A
		goto p
	}
	B = ad - ae
c:
	if B == 0 {
		goto r
	}
	aI = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if aI != 6 {
		goto b
	}
	af = l0 + 16
	ag = 8421059
	if af == ag {
		goto s
	}
	C = af
	D = ag
	E = 6
t:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if E == 0 {
		goto u
	}
	F = 1
	aJ = int32(*(*uint8)(unsafe.Add(b, uint32(D))))
	aK = int32(*(*uint8)(unsafe.Add(b, uint32(C))))
	ah = int32(*(*uint8)(unsafe.Add(b, uint32(aK)+uint32(_consts[59]))))
	ai = int32(*(*uint8)(unsafe.Add(b, uint32(aJ)+uint32(_consts[59]))))
	if ah == ai {
		C = C + F
		D = D + F
		E = E - F
		goto t
	}
	G = ah - ai
d:
	if G == 0 {
		c = d
		goto a
	}
b:
	H = l0 + 16
v:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	e = H + 1
	I = int32(*(*int8)(unsafe.Add(b, uint32(H))))
	aj = I & 255
	if base.B2i32(aj == 32)|base.B2i32(4294967290 < uint32(I-14)) != 0 {
		H = e
		goto v
	}
	ak = 1
	switch aj - 43 {
	case 0:
		al = ak
		goto e
	default:
	case 2:
		goto w
	}
	am = e - 1
	an = I
	ao = ak
x:
	ap = 0
	aq = an - 48
	if uint32(aq) <= 9 {
		goto y
	}
	K = ap
z:
	if ao != 0 {
		goto A
	}
	L = K
B:
	if 2 < uint32(L&255) {
		goto C
	}
	aw = L
D:
	c = aw
a:
	m.StepsLeft = a
	return c & 255
i:
	O = l0 + 16
	P = 8577097
	if O == P {
		goto E
	}
	f = O
	g = P
	h = 2
F:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if h == 0 {
		goto G
	}
	i = 1
	ax = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	ay = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	Q = int32(*(*uint8)(unsafe.Add(b, uint32(ay)+uint32(_consts[59]))))
	R = int32(*(*uint8)(unsafe.Add(b, uint32(ax)+uint32(_consts[59]))))
	if Q == R {
		f = f + i
		g = g + i
		h = h - i
		goto F
	}
	j = Q - R
f:
	if j == 0 {
		c = d
		goto a
	}
	az = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	k = az
	goto j
E:
	j = 0
	goto f
G:
	j = 0
	goto f
k:
	S = l0 + 16
	T = 8489871
	if S == T {
		goto H
	}
	l = S
	n = T
	o = 3
I:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if o == 0 {
		goto J
	}
	p = 1
	aA = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	aB = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	U = int32(*(*uint8)(unsafe.Add(b, uint32(aB)+uint32(_consts[59]))))
	V = int32(*(*uint8)(unsafe.Add(b, uint32(aA)+uint32(_consts[59]))))
	if U == V {
		l = l + p
		n = n + p
		o = o - p
		goto I
	}
	q = U - V
g:
	if q == 0 {
		c = d
		goto a
	}
	aC = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	r = aC
	goto l
H:
	q = 0
	goto g
J:
	q = 0
	goto g
m:
	W = l0 + 16
	X = 8641412
	if W == X {
		goto K
	}
	s = W
	t = X
	u = 4
L:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if u == 0 {
		goto M
	}
	v = 1
	aD = int32(*(*uint8)(unsafe.Add(b, uint32(t))))
	aE = int32(*(*uint8)(unsafe.Add(b, uint32(s))))
	Y = int32(*(*uint8)(unsafe.Add(b, uint32(aE)+uint32(_consts[59]))))
	Z = int32(*(*uint8)(unsafe.Add(b, uint32(aD)+uint32(_consts[59]))))
	if Y == Z {
		s = s + v
		t = t + v
		u = u - v
		goto L
	}
	w = Y - Z
h:
	if w == 0 {
		c = d
		goto a
	}
	aF = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	aa = aF
	goto n
K:
	w = 0
	goto h
M:
	w = 0
	goto h
o:
	B = 0
	goto c
q:
	B = 0
	goto c
r:
	c = 2
	goto a
s:
	G = 0
	goto d
u:
	G = 0
	goto d
e:
	aL = int32(*(*int8)(unsafe.Add(b, uint32(e))))
	am = e
	an = aL
	ao = al
	goto x
w:
	al = 0
	goto e
y:
	J = am + 1
	ar = aq
	as = ap
N:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	at = 10
	au = as*at - ar
	aM = int32(*(*int8)(unsafe.Add(b, uint32(J))))
	av = aM - 48
	if uint32(av) < uint32(at) {
		J = J + 1
		ar = av
		as = au
		goto N
	}
	K = au
	goto z
A:
	L = 0 - K
	goto B
C:
	aw = 1
	goto D
}
func Fn18452(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, j, k, d, s, t, u, e, l, c, f, g, n int32
	var o, v, h, p, q, r int64
	i = 0
	o = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	v = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	h = v + base.I64_extend_i32_s(j-k)
	if base.B2i32(base.B2i32(o == 0) == i)&base.B2i32(o <= h) == i {
		goto b
	}
	e = j
	l = k
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = e
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = h + base.I64_extend_i32_s(l-e)
	m.StepsLeft = b
	return -1
d:
	p = h + 1
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	q = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if q == 0 {
		g = f
		goto a
	}
	r = q - p
	if base.I64_extend_i32_s(f-c) <= r {
		g = f
		goto a
	}
	g = c + base.I32_wrap_i64(r)
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = g
	n = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = p + base.I64_extend_i32_s(n-c)
	if uint32(c) <= uint32(n) {
		goto e
	}
f:
	m.StepsLeft = b
	return d
b:
	m.StepsLeft = b - 1
	d = Fn18531(m, l0)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto g
	}
	if 0 <= d {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	e = t
	l = u
	goto c
g:
	m.StepsLeft = b
	return 0
e:
	*(*uint8)(unsafe.Add(a, uint32(c-1))) = uint8(d)
	goto f
}
func Fn18463(m *base.Module, l0 int32) int64 {
	j := m.StepsLeft
	a := m.M
	var z, e, b, aZ, k, l, A, Y, n, Z, B, f, C, D, aa, ab int32
	var ac, E, ad, c, a0, ae, h, i, F, G, af, ag, ah, H, ai, aj int32
	var I, J, K, L, a1, ak, al, a2, o, p, q, r, a3, am, an, a4 int32
	var d, ao, ap, aq, s, ar, a5, t, N, as, a6, u, O, at, a7, v int32
	var au, g, av, aw, P, ax, Q, ay, az, w, a8, R, aA, aB, aC, aD int32
	var aE, x, a9, aF, aG, ba, aH, S int32
	var aI, y, T, aJ, aK, U, aL, bb, bc, bd, aM, aN, aO, be, aP, aQ int64
	var aR, aS, V, aT, W, aU, aV, X, aW, aX, bf, bg, bh, bi, bj, bk int64
	var aY int64
	z = 0
	e = m.G0
	b = e + -64
	m.G0 = b
	aZ = m.G0
	k = aZ - 16
	m.G0 = k
	aI = int64(*(*int32)(unsafe.Add(a, uint32(l0)+20)))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if 12 <= uint32(l) {
		goto f
	}
	B = l
	y = aI
g:
	f = k + 12
	if uint64(y-2) <= 136 {
		goto h
	}
	T = y - 100
	aJ = 400
	aK = base.I64_div_s(T, aJ)
	U = T - aK*aJ
	ad = base.I32_wrap_i64(U)
	if U < 0 {
		goto i
	}
	c = ad
j:
	if c != 0 {
		goto k
	}
	F = z
	G = 1
l:
	if f != 0 {
		H = G
		ai = F
		aj = z
		goto a
	}
	I = G
	J = F
	K = z
b:
	aL = T*31536000 + base.I64_extend_i32_s(K+(J*24+(base.I32_wrap_i64(U>>63)+base.I32_wrap_i64(aK))*97)-I)*86400 + 946771200
m:
	L = *(*int32)(unsafe.Add(a, uint32(B<<2)+uint32(_consts[150])))
	a1 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if a1 != 0 {
		goto n
	}
	ak = L
o:
	if 1 < B {
		goto p
	}
	al = L
q:
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bb = int64(*(*int32)(unsafe.Add(a, uint32(l0)+8)))
	bc = int64(*(*int32)(unsafe.Add(a, uint32(l0)+4)))
	bd = int64(*(*int32)(unsafe.Add(a, uint32(l0))))
	m.G0 = k + 16
	o = e + -16
	p = e + -12
	q = e + -52
	r = e + -8
	if o != 0 {
		goto r
	}
s:
	if p != 0 {
		goto t
	}
u:
	if q != 0 {
		goto v
	}
w:
	if r != 0 {
		goto x
	}
y:
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	am = *(*int32)(unsafe.Add(a, uint32(b)+52))
	an = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if an != a4 {
		goto z
	}
	aM = 0
A:
	if 0 <= an {
		goto B
	}
	aN = 0
C:
	aO = bd + (aL + base.I64_extend_i32_s(al) + base.I64_extend_i32_s(a2-1)*86400 + bb*3600 + bc*60) - (aN + base.I64_extend_i32_s(am))
	if o != 0 {
		goto D
	}
E:
	if p != 0 {
		goto F
	}
G:
	if q != 0 {
		goto H
	}
I:
	if r != 0 {
		goto J
	}
K:
	be = int64(*(*int32)(unsafe.Add(a, uint32(b)+52)))
	aP = aO + be
	d = e + -48
	ao = 0
	ap = -1
	if uint64(aP-67908586878892801) < 18310926899920143615 {
		S = ap
		goto c
	}
	aQ = aP - 951868800
	aR = 86400
	aS = base.I64_div_s(aQ, aR)
	V = aQ - aS*aR
	aT = 63
	W = V>>(uint(aT)%64) + aS
	aU = 146097
	aV = base.I64_div_s(W, aU)
	X = W - aV*aU
	aq = base.I32_wrap_i64(X)
	if X < 0 {
		goto L
	}
	s = aq
M:
	ar = 36524
	a5 = base.I32_div_u_s(s, ar)
	if uint32(s-146096) < uint32(ar) {
		goto N
	}
	t = a5
O:
	N = t*-36524 + s
	as = 1461
	a6 = base.I32_div_s(N, as)
	if uint32(N-36525) < uint32(as) {
		goto P
	}
	u = a6
Q:
	O = u*-1461 + N
	at = 365
	a7 = base.I32_div_s(O, at)
	if uint32(O-1460) < uint32(at) {
		goto R
	}
	v = a7
S:
	au = 31
	g = v*-365 + O
	if au <= g {
		goto T
	}
	az = g
	w = ao
U:
	a8 = base.B2i32(9 < uint32(w))
	aW = (X>>(uint(aT)%64)+aV)*400 + base.I64_extend_i32_s(u<<2+t*100+v) + base.I64_extend_i32_u(a8)
	if uint64(aW-2147483548) < 18446744069414584320 {
		S = ap
		goto c
	}
	R = 0
	aA = 306
	if g < aA {
		goto V
	}
	aB = g - aA
W:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = aB
	aX = base.I64_rem_s(W+3, int64(7))
	aC = base.I32_wrap_i64(aX)
	if aX < 0 {
		goto X
	}
	aD = aC
Y:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = aD
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = az + 1
	aE = base.I32_wrap_i64(V)
	if V < 0 {
		goto Z
	}
	x = aE
aa:
	a9 = base.I32_div_u_s(x, int32(3600))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = a9
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = base.I32_wrap_i64(aW) + 100
	aF = 60
	aG = base.I32_div_u_s(x, aF)
	ba = base.I32_rem_u_s(aG, aF)
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = ba
	if 9 < uint32(w) {
		goto ab
	}
	aH = 2
ac:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aH + w
	*(*int32)(unsafe.Add(a, uint32(d))) = x - aG*60
	S = 0
c:
	if 0 <= S {
		goto ad
	}
	*(*int32)(unsafe.Add(a, _consts[44])) = 61
	aY = -1
ae:
	m.G0 = b - -64
	m.StepsLeft = j
	return aY
f:
	A = 12
	Y = base.I32_div_s(l, A)
	n = l - Y*A
	if n < 0 {
		goto af
	}
	Z = n
ag:
	B = Z
	y = base.I64_extend_i32_s(Y+n>>31) + aI
	goto g
af:
	Z = n + A
	goto ag
h:
	C = base.I32_wrap_i64(y)
	D = (C - 68) >> 2
	if C&3 == 0 {
		goto ah
	}
	if f == 0 {
		E = D
		goto d
	}
	ab = D
	ac = 0
ai:
	*(*int32)(unsafe.Add(a, uint32(f))) = ac
	E = ab
d:
	aL = base.I64_extend_i32_s(C*31536000 + E*86400 + 2087447296)
	goto m
ah:
	aa = D - 1
	if f == 0 {
		E = aa
		goto d
	}
	ab = aa
	ac = 1
	goto ai
a:
	*(*int32)(unsafe.Add(a, uint32(f))) = H
	I = H
	J = ai
	K = aj
	goto b
aj:
	af = int32(uint32(i) >> 2)
	ag = 0
	ah = base.B2i32(i&3 == ag)
	if f == ag {
		I = ah
		J = h
		K = af
		goto b
	}
	H = ah
	ai = h
	aj = af
	goto a
i:
	c = ad + 400
	goto j
k:
	if 200 <= c {
		goto ak
	}
	a0 = base.B2i32(99 < c)
	if 99 < c {
		goto al
	}
	ae = c
am:
	h = a0
	i = ae
e:
	if i != 0 {
		goto aj
	}
	F = h
	G = 0
	goto l
ak:
	if !(300 <= uint32(c)) {
		h = 2
		i = c - 200
		goto e
	}
	h = 3
	i = c - 300
	goto e
al:
	ae = c - 100
	goto am
n:
	ak = L + 86400
	goto o
p:
	al = ak
	goto q
r:
	*(*int32)(unsafe.Add(a, uint32(o))) = 0
	goto s
t:
	*(*int32)(unsafe.Add(a, uint32(p))) = 0
	goto u
v:
	*(*int32)(unsafe.Add(a, uint32(q))) = 0
	goto w
x:
	*(*int32)(unsafe.Add(a, uint32(r))) = 12304854
	goto y
z:
	aM = base.I64_extend_i32_s(a3 - am)
	goto A
B:
	aN = aM
	goto C
D:
	*(*int32)(unsafe.Add(a, uint32(o))) = 0
	goto E
F:
	*(*int32)(unsafe.Add(a, uint32(p))) = 0
	goto G
H:
	*(*int32)(unsafe.Add(a, uint32(q))) = 0
	goto I
J:
	*(*int32)(unsafe.Add(a, uint32(r))) = 12304854
	goto K
L:
	s = aq + 146097
	goto M
N:
	t = 3
	goto O
P:
	u = 24
	goto Q
R:
	v = 3
	goto S
T:
	av = g
	aw = au
	P = ao
an:
	j--
	if j < 0 {
		j = base.StepsOut(m, j)
	}
	ax = P + 1
	Q = av - aw
	ay = int32(*(*int8)(unsafe.Add(a, uint32(P)+uint32(_consts[151]))))
	if ay <= Q {
		av = Q
		aw = ay
		P = ax
		goto an
	}
	az = Q
	w = ax
	goto U
V:
	aB = g + base.B2i32(v == R)&(base.B2i32(t == R)|base.B2i32(u != R)) + 59
	goto W
X:
	aD = aC + 7
	goto Y
Z:
	x = aE + 86400
	goto aa
ab:
	aH = -10
	goto ac
ad:
	bf = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bk
	aY = aO
	goto ae
}
func Fn18542(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, d, j, k, l, x, e, y, z, n, f, c, o, A, B, g int32
	var C, h, p, D, q, r, s, t, u, v, w, E int32
	i = 0
	d = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	j = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if j != 0 {
		goto c
	}
	u = i
	v = 32
d:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = w
	E = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = E | v
	m.StepsLeft = b
	return u
c:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	l = l2 - base.B2i32(k != 0)
	if l != 0 {
		goto e
	}
	n = l2
	f = k
	c = 0
f:
	if base.B2i32(f == 0)|base.B2i32(1 < uint32(n)) != 0 {
		goto g
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = o
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	B = *(*int32)(unsafe.Add(a, uint32(d)+4))
	m.StepsLeft = b - 1
	g = m.T0[B].(func(*base.Module, int32, int32, int32) int32)(m, A, o, f)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if g <= 0 {
		r = g
		s = c
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = h + g
	p = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = h + p
	D = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	*(*uint8)(unsafe.Add(a, uint32(l1+c))) = uint8(D)
	q = c + p
h:
	m.StepsLeft = b
	return q
b:
	if r != 0 {
		goto i
	}
	t = 16
j:
	u = s
	v = t
	goto d
e:
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	e = m.T0[j].(func(*base.Module, int32, int32, int32) int32)(m, x, l1, l)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if e <= 0 {
		r = e
		s = i
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	n = l2 - e
	f = z
	c = e
	goto f
a:
	m.StepsLeft = b
	return 0
g:
	q = c
	goto h
i:
	t = 32
	goto j
}
func Fn18604(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32 {
	var d, e, f, g, h, a int32
	var b, i, c, j int64
	d = 1
	b = l1 & 9223372036854775807
	i = 9223090561878065152
	if b == i {
		goto b
	}
	e = base.B2i32(uint64(i) < uint64(b))
c:
	if e != 0 {
		a = d
		goto a
	}
	c = l3 & 9223372036854775807
	j = 9223090561878065152
	if c == j {
		goto d
	}
	f = base.B2i32(uint64(j) < uint64(c))
e:
	if f != 0 {
		a = d
		goto a
	}
	if l0|l2|(b|c) == 0 {
		goto f
	}
	if 0 <= l1&l3 {
		goto g
	}
	if l1 == l3 {
		goto h
	}
	h = base.B2i32(l3 < l1)
i:
	if h != 0 {
		goto j
	}
	a = base.B2i32(l0^l2|(l1^l3) != 0)
a:
	return a
b:
	e = base.B2i32(l0 != 0)
	goto c
d:
	f = base.B2i32(l2 != 0)
	goto e
f:
	return 0
g:
	if l1 == l3 {
		goto k
	}
	g = base.B2i32(l1 < l3)
l:
	if g != 0 {
		goto m
	}
	return base.B2i32(l0^l2|(l1^l3) != 0)
k:
	g = base.B2i32(uint64(l0) < uint64(l2))
	goto l
m:
	return -1
h:
	h = base.B2i32(uint64(l2) < uint64(l0))
	goto i
j:
	return -1
}
func Fn18671(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, i, j, k, d, l, n, o, c, p, q, r, s, e, t, u int32
	var v, w, x, y, z, A, f, B, g, C int32
	_, _ = q, v
	if l3 != 0 {
		goto c
	}
	if l4&132 != 0 {
		goto d
	}
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, l5)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	f = 0
	m.StepsLeft = a - 1
	Fn11734(m, 57, 524550, f, f)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
b:
	g = 0
	m.StepsLeft = a - 1
	Fn11734(m, 57, 524550, g, g)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, l5)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i == 0 {
		goto b
	}
a:
	m.StepsLeft = a
	return 0
d:
	if l2 == 0 {
		goto e
	}
	n = *(*int32)(unsafe.Add(b, uint32(l2)+76))
	if n&4096 == 0 {
		goto f
	}
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8689444)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto b
e:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8689444)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	d = 0
	m.StepsLeft = a - 1
	Fn11734(m, 57, 786690, d, d)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
f:
	o = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	c = Fn8872(m, o, l1)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if c == 0 {
		goto g
	}
	s = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	e = 0
	m.StepsLeft = a - 1
	t = Fn7161(m, 6007, l0, 8796478, c, l2, s, e, e)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	v = Fn6315(m, c)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.StepsLeft = a
	return base.B2i32(0 < t)
g:
	m.StepsLeft = a - 1
	q = Fn6315(m, c)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
}
func Fn18672(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, i, j, k, d, l, n, o, c, p, q, r, s, e, t, u int32
	var v, w, x, y, z, A, f, B, g, C int32
	_, _ = q, v
	if l3 != 0 {
		goto c
	}
	if l4&132 != 0 {
		goto d
	}
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, l5)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	f = 0
	m.StepsLeft = a - 1
	Fn11734(m, 57, 524550, f, f)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
b:
	g = 0
	m.StepsLeft = a - 1
	Fn11734(m, 57, 524550, g, g)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, l5)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i == 0 {
		goto b
	}
a:
	m.StepsLeft = a
	return 0
d:
	if l2 == 0 {
		goto e
	}
	n = *(*int32)(unsafe.Add(b, uint32(l2)+76))
	if n&4096 != 0 {
		goto f
	}
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8689444)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto b
e:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8689444)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	d = 0
	m.StepsLeft = a - 1
	Fn11734(m, 57, 786690, d, d)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
f:
	o = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	c = Fn8872(m, o, l1)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if c == 0 {
		goto g
	}
	s = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	e = 0
	m.StepsLeft = a - 1
	t = Fn7161(m, 6007, l0, 8796472, c, l2, s, e, e)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	v = Fn6315(m, c)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.StepsLeft = a
	return base.B2i32(0 < t)
g:
	m.StepsLeft = a - 1
	q = Fn6315(m, c)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
}
func Fn18704(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, e, f, i, j, k, l, n, o, p, g, h, d, q, r, s int32
	var t, u, v, w int32
	_ = i
	*(*int32)(unsafe.Add(b, uint32(l0)+76)) = l1
	c = l1
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if c != l2 {
		goto g
	}
	m.StepsLeft = a - 1
	i = Fn12634(m, l0, l2)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
c:
	m.StepsLeft = a
	return l2
h:
	u = *(*int32)(unsafe.Add(b, uint32(e<<2)+uint32(_consts[152])))
	if u == 255 {
		goto i
	}
	c = c + 1
	goto f
b:
	m.StepsLeft = a - 1
	k = Fn12634(m, l0, c)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k != 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(b, uint32(l0)+68))
	o = *(*int32)(unsafe.Add(b, uint32(l0)+64))
	p = *(*int32)(unsafe.Add(b, uint32(l0)+100))
	g = o + p
	if n-g != 6 {
		goto d
	}
	h = 6
	d = 0
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if d != h {
		goto k
	}
l:
	if base.B2i32(uint32(h) <= uint32(d)) == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = l4
	m.StepsLeft = a
	return c
e:
	if e == 62 {
		goto b
	}
	if e != 47 {
		goto h
	}
	goto b
m:
	if int32(1)<<(uint(f)%32)&8388635 != 0 {
		goto b
	}
	goto e
g:
	e = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	f = e - 9
	if uint32(f) <= 23 {
		goto m
	}
	goto e
a:
	m.StepsLeft = a
	return 0
d:
	*(*int32)(unsafe.Add(b, uint32(l0))) = l3
	m.StepsLeft = a
	return c
k:
	q = int32(*(*uint8)(unsafe.Add(b, uint32(g+d))))
	r = int32(*(*uint8)(unsafe.Add(b, uint32(q)+uint32(_consts[106]))))
	s = int32(*(*uint8)(unsafe.Add(b, uint32(d)+uint32(_consts[153]))))
	t = int32(*(*uint8)(unsafe.Add(b, uint32(s)+uint32(_consts[106]))))
	if r == t {
		d = d + 1
		goto j
	}
	goto l
i:
	m.StepsLeft = a - 1
	v = Fn12634(m, l0, c)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = l3
	m.StepsLeft = a
	return c
}
func Fn18731(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var h, b, i, j, k, l, e, d, f, g, n, o, p, q, r, s int32
	var t, u int32
	h = m.G0
	b = h - 16
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	j = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	m.StepsLeft = c - 1
	k = Fn15192(m, l2, b+12, b+8, l1)
	a = m.M
	c = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k != 0 {
		goto b
	}
	e = l0
	d = l1 - 1
c:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if d != -1 {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l2))) = t
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = u
b:
	m.G0 = b + 16
	m.StepsLeft = c
	return
a:
	m.StepsLeft = c
	return
d:
	f = *(*int32)(unsafe.Add(a, uint32(b)+12))
	g = *(*int32)(unsafe.Add(a, uint32(e)))
	if uint32(g) <= uint32(l4) {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = f
	n = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = n
	m.StepsLeft = c - 1
	Fn15439(m, g, l3, l2)
	a = m.M
	c = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p
	q = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = q
	m.StepsLeft = c - 1
	r = Fn15192(m, l2, b+12, b+8, d)
	a = m.M
	c = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r != 0 {
		goto b
	}
f:
	e = e + 4
	d = d - 1
	goto c
e:
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f + 1
	goto f
}
func Fn18832(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var a, o, h, p, i, d, q, j, f, r, k, l, n, e, s, c int32
	var g int32
	a = *(*int32)(unsafe.Add(b, uint32(l0)+132))
	if a&4 != 0 {
		goto e
	}
f:
	if l1 != 0 {
		goto g
	}
	k = 1
	if a&8 == 0 {
		e = k
		goto d
	}
	l = *(*int32)(unsafe.Add(b, uint32(l0)+144))
	if l&32 != 0 {
		e = k
		goto d
	}
	n = int32(uint32(l)>>6) & 2
	if n == 0 {
		goto a
	}
	e = n
d:
	if a&2 == 0 {
		c = e
		goto b
	}
	s = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+136)))
	if s&l2 != 0 {
		c = e
		goto b
	}
a:
	c = 0
b:
	return c
c:
	return g
e:
	o = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+140)))
	if o&4 == 0 {
		goto a
	}
	goto f
g:
	h = a & 2
	if h != 0 {
		goto h
	}
i:
	i = 1
	if a&i == 0 {
		goto j
	}
	if a&16 != 0 {
		g = i
		goto c
	}
	goto a
h:
	p = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+136)))
	if p&4 == 0 {
		goto a
	}
	goto i
j:
	d = 8256
	q = base.B2i32(a&d == d)
	if a&d == d {
		goto k
	}
	j = 4
l:
	if h|q != 0 {
		g = j
		goto c
	}
	f = 0
	if a&8 == f {
		c = f
		goto b
	}
	r = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+144)))
	if r&2 == 0 {
		c = f
		goto b
	}
	g = 5
	goto c
k:
	j = 3
	goto l
}
